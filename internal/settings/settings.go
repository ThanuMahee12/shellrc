// Package settings manages shellrc's user-editable configuration file,
// ~/.shellrc/settings.toml. It is generated with defaults on first run; every
// command loads it, so edits take effect on the next invocation.
package settings

import (
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

// Settings is the full settings.toml document.
type Settings struct {
	Log LogSettings `toml:"log"`
	SSH SSHSettings `toml:"ssh"`
}

// LogSettings controls the rotating JSONL event log.
type LogSettings struct {
	Dir           string `toml:"dir"`            // relative to ~/.shellrc, or absolute
	File          string `toml:"file"`           // active log file name
	MaxSizeMB     int    `toml:"max_size_mb"`    // rotate threshold
	MaxBackups    int    `toml:"max_backups"`    // 0 = unlimited
	RetentionDays int    `toml:"retention_days"` // drop rotated files older than this
	Compress      bool   `toml:"compress"`       // gzip rotated files
}

// SSHSettings holds optional ssh-config behavior.
type SSHSettings struct {
	// AuthLogLevel, when non-empty, is injected as a default LogLevel into
	// generated hosts so OpenSSH logs how each connection authenticates.
	AuthLogLevel string `toml:"auth_loglevel"`
}

// Defaults returns the built-in defaults; they MUST match defaultTOML so a
// freshly generated file and an absent file behave identically.
func Defaults() Settings {
	return Settings{
		Log: LogSettings{
			Dir:           "logs",
			File:          "event_log.jsonl",
			MaxSizeMB:     100,
			MaxBackups:    0,
			RetentionDays: 30,
			Compress:      true,
		},
		SSH: SSHSettings{AuthLogLevel: ""},
	}
}

// LogDir resolves the configured log directory against the program home.
func (s Settings) LogDir(home string) string {
	d := s.Log.Dir
	if d == "" {
		d = "logs"
	}
	if filepath.IsAbs(d) {
		return d
	}
	return filepath.Join(home, d)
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
			return s, nil // defaults already match the template
		}
		return s, err
	}

	if _, err := toml.DecodeFile(path, &s); err != nil {
		return s, err
	}
	return s, nil
}

// defaultTOML is the commented file written on first run. Keep its values in
// sync with Defaults().
const defaultTOML = `# shellrc settings (~/.shellrc/settings.toml)
# Generated on first run. Edit values and re-run any shellrc command;
# ` + "`shellrc generate`" + ` re-applies the ssh-related settings below.

[log]
# Directory for the active JSONL event log. Relative paths are under ~/.shellrc.
dir = "logs"
# Active log file name.
file = "event_log.jsonl"
# Rotate once the active log exceeds this many megabytes.
max_size_mb = 100
# Keep at most this many rotated files (0 = unlimited; rely on retention_days).
max_backups = 0
# Delete rotated files older than this many days.
retention_days = 30
# Gzip rotated files (.jsonl.gz).
compress = true

[ssh]
# Optional: inject this LogLevel into generated hosts so OpenSSH logs how each
# connection authenticates. Empty = off. Values: INFO, VERBOSE, DEBUG, DEBUG1..3.
auth_loglevel = ""
`
