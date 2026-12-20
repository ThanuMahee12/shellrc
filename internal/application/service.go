// Package application holds shellrc's use cases: init, status, config
// generation, and the host operations the CLI drives. It is the ring just
// outside the domain and depends ONLY on domain/model and domain/port — never
// on a concrete store, ssh_config library, or the filesystem. The composition
// root (infrastructure/bootstrap) injects concrete adapters for those ports.
package application

import (
	"fmt"
	"path/filepath"
	"sort"

	"github.com/ThanuMahee12/shellrc/internal/domain/model"
	"github.com/ThanuMahee12/shellrc/internal/domain/port"
)

// Service wires the injected ports into the use cases. It is constructed by the
// composition root; callers must Close it when done.
type Service struct {
	Store   port.Store
	Render  port.Renderer
	Parser  port.Parser
	Files   port.ConfigFiles
	Log     port.Logger
	Config  Config
	Sys     model.SystemInfo
	Version string

	// OnClose releases infrastructure resources (store handle, log file). It is
	// set by the composition root so teardown stays out of the core.
	OnClose func() error
}

// Close releases resources held by the service.
func (s *Service) Close() error {
	if s.OnClose != nil {
		return s.OnClose()
	}
	return nil
}

// Init performs the explicit first-run setup: writes current config files and
// (if enabled) wires ~/.ssh/config to Include them.
func (s *Service) Init() error {
	if err := s.Generate(); err != nil {
		return err
	}

	linked := "skipped (manage_include = false)"
	if s.Config.ManageInclude {
		added, err := s.Files.EnsureInclude(s.Config.UserConfig, s.Config.IncludeLine)
		if err != nil {
			return err
		}
		if added {
			linked = "added Include to " + s.Config.UserConfig
		} else {
			linked = s.Config.UserConfig + " already includes it"
		}
	}

	fmt.Println("shellrc initialized")
	fmt.Printf("  program home : %s\n", s.Config.Home)
	fmt.Printf("  settings     : %s\n", s.Config.SettingsPath)
	fmt.Printf("  ssh configs  : %s%c<namespace>.config\n", s.Config.SSHConfigDir, filepath.Separator)
	fmt.Printf("  linked       : %s\n", linked)
	return nil
}

// Generate (re)writes one <namespace>.config per namespace from the store,
// applying any [ssh.defaults] to each host, and prunes files for namespaces
// that no longer exist. The actual file I/O is delegated to the ConfigFiles
// port, keeping this method pure orchestration.
func (s *Service) Generate() error {
	namespaces, err := s.Store.Namespaces()
	if err != nil {
		return err
	}
	keep := make(map[string]bool, len(namespaces))
	for _, ns := range namespaces {
		hosts, err := s.Store.List(ns)
		if err != nil {
			return err
		}
		hosts = applyDefaults(hosts, s.Config.Defaults)
		body := s.Render.RenderNamespace(ns, hosts)
		if err := s.Files.WriteNamespace(s.Config.SSHConfigDir, ns, body); err != nil {
			return err
		}
		keep[ns] = true
	}
	return s.Files.PruneNamespaces(s.Config.SSHConfigDir, keep)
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
func (s *Service) SaveHost(h model.Host) error {
	if err := s.Store.Save(h); err != nil {
		return err
	}
	s.Log.Event("host.save", "alias", h.Alias, "namespace", h.Namespace, "directives", len(h.Directives))
	return s.Generate()
}

// DeleteHost removes a host, then regenerates. Reports whether one was removed.
func (s *Service) DeleteHost(alias string) (bool, error) {
	ok, err := s.Store.Delete(alias)
	if err != nil || !ok {
		return ok, err
	}
	s.Log.Event("host.delete", "alias", alias)
	return ok, s.Generate()
}

// MoveHost changes a host's namespace, then regenerates.
func (s *Service) MoveHost(alias, namespace string) (bool, error) {
	ok, err := s.Store.Move(alias, namespace)
	if err != nil || !ok {
		return ok, err
	}
	return ok, s.Generate()
}

// CopyHost duplicates a host under a new alias, then regenerates.
func (s *Service) CopyHost(alias, newAlias, namespace string) error {
	if err := s.Store.Copy(alias, newAlias, namespace); err != nil {
		return err
	}
	return s.Generate()
}

// SetDirective sets any SSH attribute on a host, then regenerates.
func (s *Service) SetDirective(alias, keyword, value string) error {
	if err := s.Store.SetDirective(alias, keyword, value); err != nil {
		return err
	}
	return s.Generate()
}

// UnsetDirective removes an SSH attribute from a host, then regenerates.
func (s *Service) UnsetDirective(alias, keyword string) (bool, error) {
	removed, err := s.Store.UnsetDirective(alias, keyword)
	if err != nil || !removed {
		return removed, err
	}
	return removed, s.Generate()
}

// Hosts lists stored hosts, optionally filtered to one namespace (empty = all).
func (s *Service) Hosts(namespace string) ([]model.Host, error) {
	return s.Store.List(namespace)
}

// Host loads one host by alias.
func (s *Service) Host(alias string) (model.Host, bool, error) {
	return s.Store.Get(alias)
}

// RenderHost renders a single host block (used by `show`).
func (s *Service) RenderHost(h model.Host) string {
	return s.Render.RenderHost(h)
}

// HostCount returns how many hosts are stored.
func (s *Service) HostCount() (int, error) {
	return s.Store.HostCount()
}

// ImportConfig parses an existing ssh config file and stores its concrete Host
// blocks under the given namespace, then regenerates. Existing hosts are left
// alone unless force is set. Returns how many were imported and skipped.
func (s *Service) ImportConfig(path, namespace string, force bool) (imported, skipped int, err error) {
	f, err := s.Files.Open(path)
	if err != nil {
		return 0, 0, err
	}
	defer f.Close()

	hosts, err := s.Parser.Parse(f)
	if err != nil {
		return 0, 0, err
	}
	for _, h := range hosts {
		if namespace != "" {
			h.Namespace = namespace
		}
		if !force {
			if _, exists, e := s.Store.Get(h.Alias); e != nil {
				return imported, skipped, e
			} else if exists {
				skipped++
				continue
			}
		}
		if e := s.Store.Save(h); e != nil {
			return imported, skipped, e
		}
		imported++
	}
	s.Log.Event("import", "path", path, "namespace", namespace, "imported", imported, "skipped", skipped)
	if err := s.Generate(); err != nil {
		return imported, skipped, err
	}
	return imported, skipped, nil
}

// Status prints where shellrc lives and what it detected.
func (s *Service) Status() error {
	n, err := s.Store.HostCount()
	if err != nil {
		return err
	}

	fmt.Printf("shellrc %s\n", s.Version)
	fmt.Printf("  program home : %s\n", s.Config.Home)
	fmt.Printf("  settings     : %s\n", s.Config.SettingsPath)
	fmt.Printf("  store        : %s\n", s.Config.DBPath)
	fmt.Printf("  logs         : %s\n", s.Config.LogDir)
	fmt.Printf("  ssh configs  : %s\n", s.Config.SSHConfigDir)
	fmt.Printf("  os           : %s/%s", s.Sys.OS, s.Sys.Arch)
	if s.Sys.Distro != "" {
		fmt.Printf(" (%s)", s.Sys.Distro)
	}
	fmt.Println()
	fmt.Printf("  hosts        : %d stored\n", n)
	return nil
}
