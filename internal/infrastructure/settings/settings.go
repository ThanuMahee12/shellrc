// Package settings is the adapter for shellrc's single user-editable
// configuration file, ~/.shellrc/settings.toml. It owns the TOML schema, the
// first-run default file, and `~`/relative-path resolution — then adapts all of
// that into the application's resolved Config value object (ToConfig), so the
// core never sees a file format or an unexpanded path.
package settings

import (
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/ThanuMahee12/shellrc/internal/application"

	"github.com/BurntSushi/toml"
)

// Settings is the whole settings.toml document.
type Settings struct {
	General GeneralSettings `toml:"general"`
	Store   StoreSettings   `toml:"store"`
	Log     LogSettings     `toml:"log"`
	SSH     SSHSettings     `toml:"ssh"`
}

// GeneralSettings holds top-level behavior.
type GeneralSettings struct {
	DefaultNamespace string `toml:"default_namespace"` // namespace for new hosts
}

// StoreSettings locates the SQLite store.
type StoreSettings struct {
	Database string `toml:"database"` // relative to ~/.shellrc, or absolute
}

// LogSettings controls the rotating JSONL event log.
type LogSettings struct {
	Dir           string `toml:"dir"`            // relative to ~/.shellrc, or absolute
	File          string `toml:"file"`           // active log file name
	Level         string `toml:"level"`          // debug | info | warn | error
	MaxSizeMB     int    `toml:"max_size_mb"`    // rotate threshold
	MaxBackups    int    `toml:"max_backups"`    // 0 = unlimited
	RetentionDays int    `toml:"retention_days"` // drop rotated files older than this
	Compress      bool   `toml:"compress"`       // gzip rotated files
}

// SSHSettings controls where config is written and what defaults hosts inherit.
type SSHSettings struct {
	ConfigDir     string            `toml:"config_dir"`     // dir for <namespace>.config
	UserConfig    string            `toml:"user_config"`    // ~/.ssh/config that Includes them
	ManageInclude bool              `toml:"manage_include"` // auto-maintain the Include line
	Defaults      map[string]string `toml:"defaults"`       // directives applied to every host
}

// Defaults returns the built-in defaults; they MUST match defaultTOML so a
// freshly generated file and an absent file behave identically.
func Defaults() Settings {
	return Settings{
		General: GeneralSettings{DefaultNamespace: "default"},
		Store:   StoreSettings{Database: "shellrc.db"},
		Log: LogSettings{
			Dir: "logs", File: "event_log.jsonl", Level: "info",
			MaxSizeMB: 100, MaxBackups: 0, RetentionDays: 30, Compress: true,
		},
		SSH: SSHSettings{
			ConfigDir: "~/.ssh/.shellrc", UserConfig: "~/.ssh/config",
			ManageInclude: true, Defaults: map[string]string{},
		},
	}
}

// ToConfig resolves this document into the application's Config value object,
// expanding every path against home (program home) and the user's home dir.
func (s Settings) ToConfig(home, settingsPath string) application.Config {
	return application.Config{
		Home:             home,
		SettingsPath:     settingsPath,
		DefaultNamespace: orDefault(s.General.DefaultNamespace, "default"),
		DBPath:           underHome(home, orDefault(s.Store.Database, "shellrc.db")),
		LogDir:           underHome(home, orDefault(s.Log.Dir, "logs")),
		SSHConfigDir:     expandHome(orDefault(s.SSH.ConfigDir, "~/.ssh/.shellrc")),
		UserConfig:       expandHome(orDefault(s.SSH.UserConfig, "~/.ssh/config")),
		IncludeLine:      "Include " + orDefault(s.SSH.ConfigDir, "~/.ssh/.shellrc") + "/*.config",
		ManageInclude:    s.SSH.ManageInclude,
		Defaults:         s.SSH.Defaults,
	}
}

// LogLevel maps the configured level string to a slog.Level (default Info).
func (s Settings) LogLevel() slog.Level {
	switch strings.ToLower(s.Log.Level) {
	case "debug":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

// Load reads settings from path, generating a default file if none exists.
// Missing keys fall back to Defaults(), so partial files are fine.
func Load(path string) (Settings, error) {
	s := Defaults()
	if _, err := os.Stat(path); err != nil {
		if os.IsNotExist(err) {
			if werr := os.WriteFile(path, []byte(defaultTOML), 0o600); werr != nil {
				return s, werr
			}
			return s, nil
		}
		return s, err
	}
	if _, err := toml.DecodeFile(path, &s); err != nil {
		return s, err
	}
	return s, nil
}

func orDefault(v, def string) string {
	if strings.TrimSpace(v) == "" {
		return def
	}
	return v
}

func underHome(home, p string) string {
	if filepath.IsAbs(p) {
		return p
	}
	return filepath.Join(home, p)
}

// expandHome expands a leading ~ to the user's home directory.
func expandHome(p string) string {
	if p == "~" {
		if h, err := os.UserHomeDir(); err == nil {
			return h
		}
		return p
	}
	if strings.HasPrefix(p, "~/") || strings.HasPrefix(p, `~\`) {
		if h, err := os.UserHomeDir(); err == nil {
			return filepath.Join(h, p[2:])
		}
	}
	return p
}

// defaultTOML is the commented file written on first run. Keep its values in
// sync with Defaults().
const defaultTOML = `# shellrc settings (~/.shellrc/settings.toml)
# Generated on first run. Edit values and re-run any shellrc command;
# ` + "`shellrc generate`" + ` re-applies the [ssh] settings below.

[general]
# Namespace used for new hosts when --ns is not given.
default_namespace = "default"

[store]
# SQLite database file. Relative paths are under ~/.shellrc.
database = "shellrc.db"

[log]
# Directory for the active JSONL event log (relative to ~/.shellrc or absolute).
dir = "logs"
file = "event_log.jsonl"
# Minimum level: debug | info | warn | error.
level = "info"
# Rotate once the active log exceeds this many megabytes.
max_size_mb = 100
# Keep at most this many rotated files (0 = unlimited; rely on retention_days).
max_backups = 0
# Delete rotated files older than this many days.
retention_days = 30
# Gzip rotated files (.jsonl.gz).
compress = true

[ssh]
# Directory where generated <namespace>.config files are written.
config_dir = "~/.ssh/.shellrc"
# Your real ssh config that Includes the generated files.
user_config = "~/.ssh/config"
# Keep the Include line in user_config up to date automatically.
manage_include = true

[ssh.defaults]
# SSH directives applied to EVERY generated host unless the host overrides them.
# Enable auth logging (OpenSSH logs how each connection authenticates):
# LogLevel = "VERBOSE"
`
