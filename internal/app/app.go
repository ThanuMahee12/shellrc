// Package app wires the pieces together: it owns the "assert/ensure" guard that
// guarantees ~/.shellrc exists and settings are loaded before any command runs,
// the first-run `init`, a `status` readout, config generation, and the host
// operations the CLI calls. All configurable locations come from settings.
package app

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/ThanuMahee12/shellrc/internal/logx"
	"github.com/ThanuMahee12/shellrc/internal/model"
	"github.com/ThanuMahee12/shellrc/internal/paths"
	"github.com/ThanuMahee12/shellrc/internal/settings"
	"github.com/ThanuMahee12/shellrc/internal/sshconfig"
	"github.com/ThanuMahee12/shellrc/internal/store"
	"github.com/ThanuMahee12/shellrc/internal/system"
)

// Env is a ready-to-use shellrc environment: the program home exists, settings
// are loaded, the store is open and migrated, and the system info is detected.
type Env struct {
	Home     string // ~/.shellrc (program assets)
	Store    *store.Store
	Sys      system.Info
	Settings settings.Settings
	Version  string
}

// Ensure is the guard run at the start of EVERY command. It self-heals a
// machine: creates ~/.shellrc, loads (generating on first run) settings.toml,
// starts the event log from it, opens/migrates the store, and caches system
// info. Callers must Close the result.
func Ensure(version string) (*Env, error) {
	home, err := paths.Home()
	if err != nil {
		return nil, fmt.Errorf("resolve home: %w", err)
	}
	if err := os.MkdirAll(home, 0o700); err != nil {
		return nil, fmt.Errorf("create %s: %w", home, err)
	}

	cfg, err := settings.Load(paths.Settings(home))
	if err != nil {
		return nil, fmt.Errorf("load settings: %w", err)
	}
	if err := logx.Init(logx.Options{
		Dir:        cfg.LogDir(home),
		FileName:   cfg.Log.File,
		MaxSizeMB:  cfg.Log.MaxSizeMB,
		MaxBackups: cfg.Log.MaxBackups,
		MaxAgeDays: cfg.Log.RetentionDays,
		Compress:   cfg.Log.Compress,
		Level:      cfg.LogLevel(),
	}); err != nil {
		return nil, fmt.Errorf("init event log: %w", err)
	}

	st, err := store.Open(cfg.DBPath(home))
	if err != nil {
		return nil, fmt.Errorf("open store: %w", err)
	}

	sys := system.Detect()
	if err := st.SaveSystem(sys, version); err != nil {
		st.Close()
		return nil, fmt.Errorf("cache system info: %w", err)
	}

	logx.Event("startup", "version", version, "os", sys.OS, "arch", sys.Arch)
	return &Env{Home: home, Store: st, Sys: sys, Settings: cfg, Version: version}, nil
}

// Close releases resources held by the environment and flushes the event log.
func (e *Env) Close() error {
	defer logx.Close()
	if e.Store != nil {
		return e.Store.Close()
	}
	return nil
}

// Init performs the explicit first-run setup: writes current config files and
// (if enabled) wires ~/.ssh/config to Include them.
func (e *Env) Init() error {
	if err := e.Generate(); err != nil {
		return err
	}

	linked := "skipped (manage_include = false)"
	if e.Settings.SSH.ManageInclude {
		added, err := e.wireSSHInclude()
		if err != nil {
			return err
		}
		if added {
			linked = "added Include to " + e.Settings.UserConfig()
		} else {
			linked = e.Settings.UserConfig() + " already includes it"
		}
	}

	fmt.Println("shellrc initialized")
	fmt.Printf("  program home : %s\n", e.Home)
	fmt.Printf("  settings     : %s\n", paths.Settings(e.Home))
	fmt.Printf("  ssh configs  : %s%c<namespace>.config\n", e.Settings.ConfigDir(), os.PathSeparator)
	fmt.Printf("  linked       : %s\n", linked)
	return nil
}

// Generate (re)writes one <namespace>.config per namespace from the store into
// the configured config directory, applying any [ssh.defaults] to each host,
// and removes config files for namespaces that no longer exist.
func (e *Env) Generate() error {
	configDir := e.Settings.ConfigDir()
	if err := os.MkdirAll(configDir, 0o700); err != nil {
		return fmt.Errorf("create %s: %w", configDir, err)
	}

	namespaces, err := e.Store.Namespaces()
	if err != nil {
		return err
	}
	keep := make(map[string]bool, len(namespaces))
	for _, ns := range namespaces {
		hosts, err := e.Store.List(ns)
		if err != nil {
			return err
		}
		hosts = applyDefaults(hosts, e.Settings.SSH.Defaults)
		path := paths.NamespaceConfig(configDir, ns)
		if err := os.WriteFile(path, []byte(sshconfig.RenderNamespace(ns, hosts)), 0o600); err != nil {
			return err
		}
		keep[filepath.Base(path)] = true
	}

	matches, _ := filepath.Glob(filepath.Join(configDir, "*.config"))
	for _, m := range matches {
		if !keep[filepath.Base(m)] {
			if err := os.Remove(m); err != nil {
				return err
			}
		}
	}
	return nil
}

// applyDefaults appends each default directive to every host that does not
// already set that keyword. Keys are applied in sorted order for stable output.
func applyDefaults(hosts []model.Host, defaults map[string]string) []model.Host {
	if len(defaults) == 0 {
		return hosts
	}
	keys := make([]string, 0, len(defaults))
	for k := range defaults {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for i := range hosts {
		for _, k := range keys {
			if hosts[i].Get(k) == "" {
				hosts[i].Directives = append(hosts[i].Directives, model.Directive{Keyword: k, Value: defaults[k]})
			}
		}
	}
	return hosts
}

// --- host operations: each mutates the store, then regenerates config files ---

// SaveHost creates or replaces a host, then regenerates.
func (e *Env) SaveHost(h model.Host) error {
	if err := e.Store.Save(h); err != nil {
		return err
	}
	logx.Event("host.save", "alias", h.Alias, "namespace", h.Namespace, "directives", len(h.Directives))
	return e.Generate()
}

// DeleteHost removes a host, then regenerates. Reports whether one was removed.
func (e *Env) DeleteHost(alias string) (bool, error) {
	ok, err := e.Store.Delete(alias)
	if err != nil || !ok {
		return ok, err
	}
	logx.Event("host.delete", "alias", alias)
	return ok, e.Generate()
}

// MoveHost changes a host's namespace, then regenerates.
func (e *Env) MoveHost(alias, namespace string) (bool, error) {
	ok, err := e.Store.Move(alias, namespace)
	if err != nil || !ok {
		return ok, err
	}
	return ok, e.Generate()
}

// CopyHost duplicates a host under a new alias, then regenerates.
func (e *Env) CopyHost(alias, newAlias, namespace string) error {
	if err := e.Store.Copy(alias, newAlias, namespace); err != nil {
		return err
	}
	return e.Generate()
}

// SetDirective sets any SSH attribute on a host, then regenerates.
func (e *Env) SetDirective(alias, keyword, value string) error {
	if err := e.Store.SetDirective(alias, keyword, value); err != nil {
		return err
	}
	return e.Generate()
}

// UnsetDirective removes an SSH attribute from a host, then regenerates.
func (e *Env) UnsetDirective(alias, keyword string) (bool, error) {
	removed, err := e.Store.UnsetDirective(alias, keyword)
	if err != nil || !removed {
		return removed, err
	}
	return removed, e.Generate()
}

// ImportConfig parses an existing ssh config file and stores its concrete Host
// blocks under the given namespace, then regenerates. Existing hosts are left
// alone unless force is set. Returns how many were imported and skipped.
func (e *Env) ImportConfig(path, namespace string, force bool) (imported, skipped int, err error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, 0, err
	}
	defer f.Close()

	hosts, err := sshconfig.Parse(f)
	if err != nil {
		return 0, 0, err
	}
	for _, h := range hosts {
		if namespace != "" {
			h.Namespace = namespace
		}
		if !force {
			if _, exists, e := e.Store.Get(h.Alias); e != nil {
				return imported, skipped, e
			} else if exists {
				skipped++
				continue
			}
		}
		if e := e.Store.Save(h); e != nil {
			return imported, skipped, e
		}
		imported++
	}
	logx.Event("import", "path", path, "namespace", namespace, "imported", imported, "skipped", skipped)
	if err := e.Generate(); err != nil {
		return imported, skipped, err
	}
	return imported, skipped, nil
}

// wireSSHInclude ensures the user's ssh config contains the glob Include that
// pulls in every namespace file. Returns whether a line was added. Idempotent.
func (e *Env) wireSSHInclude() (bool, error) {
	userCfg := e.Settings.UserConfig()
	if err := os.MkdirAll(filepath.Dir(userCfg), 0o700); err != nil {
		return false, fmt.Errorf("create %s: %w", filepath.Dir(userCfg), err)
	}
	include := e.Settings.IncludeLine()

	existing, err := os.ReadFile(userCfg)
	if err != nil && !os.IsNotExist(err) {
		return false, err
	}
	if strings.Contains(string(existing), include) {
		return false, nil
	}

	block := "# >>> shellrc >>>\n" + include + "\n# <<< shellrc <<<\n"
	content := block
	if len(existing) > 0 {
		content = string(existing)
		if !strings.HasSuffix(content, "\n") {
			content += "\n"
		}
		content += block
	}
	if err := os.WriteFile(userCfg, []byte(content), 0o600); err != nil {
		return false, err
	}
	return true, nil
}

// Status prints where shellrc lives and what it detected.
func (e *Env) Status() error {
	n, err := e.Store.HostCount()
	if err != nil {
		return err
	}

	fmt.Printf("shellrc %s\n", e.Version)
	fmt.Printf("  program home : %s\n", e.Home)
	fmt.Printf("  settings     : %s\n", paths.Settings(e.Home))
	fmt.Printf("  store        : %s\n", e.Settings.DBPath(e.Home))
	fmt.Printf("  logs         : %s\n", e.Settings.LogDir(e.Home))
	fmt.Printf("  ssh configs  : %s\n", e.Settings.ConfigDir())
	fmt.Printf("  os           : %s/%s", e.Sys.OS, e.Sys.Arch)
	if e.Sys.Distro != "" {
		fmt.Printf(" (%s)", e.Sys.Distro)
	}
	fmt.Println()
	fmt.Printf("  hosts        : %d stored\n", n)
	return nil
}
