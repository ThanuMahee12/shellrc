// Package paths resolves the filesystem locations shellrc owns, in one place,
// so the layout is defined exactly once.
//
// Two distinct homes, on purpose:
//
//	~/.shellrc/          the PROGRAM's own assets (the SQLite store/cache).
//	                     shellrc asserts and owns this directory.
//	~/.ssh/.shellrc/     the generated <namespace>.config files, kept inside
//	                     ~/.ssh where SSH config belongs. ~/.ssh/config pulls
//	                     them in with a single glob Include.
package paths

import (
	"os"
	"path/filepath"
)

// AppDir is the program-home directory name under the user's home (~/.shellrc).
// The SQLite store and any program state live here — nothing SSH reads.
const AppDir = ".shellrc"

// ConfigDirName is the directory under ~/.ssh that holds the generated
// per-namespace config files (~/.ssh/.shellrc).
const ConfigDirName = ".shellrc"

// IncludeLine is the single line added to ~/.ssh/config so OpenSSH loads every
// namespace file. OpenSSH accepts ~ and forward slashes on all platforms.
const IncludeLine = "Include ~/.ssh/.shellrc/*.config"

// Home returns the program home, ~/.shellrc (e.g. C:\Users\you\.shellrc). It
// does not create the directory.
func Home() (string, error) {
	h, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(h, AppDir), nil
}

// DB is the SQLite store path inside the program home.
func DB(home string) string { return filepath.Join(home, "shellrc.db") }

// Settings is the user-editable TOML settings file (~/.shellrc/settings.toml).
func Settings(home string) string { return filepath.Join(home, "settings.toml") }

// LogsDir is where shellrc writes its rotating JSONL event log
// (~/.shellrc/logs). Rotated files are gzip'd beside it as
// event_log-<timestamp>.jsonl.gz.
func LogsDir(home string) string { return filepath.Join(home, "logs") }

// SSHDir returns the user's ~/.ssh directory.
func SSHDir() (string, error) {
	h, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(h, ".ssh"), nil
}

// ConfigDir returns ~/.ssh/.shellrc, where the generated namespace config files
// are written. It does not create the directory.
func ConfigDir() (string, error) {
	ssh, err := SSHDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(ssh, ConfigDirName), nil
}

// NamespaceConfig is the generated config file for one namespace:
// ~/.ssh/.shellrc/<namespace>.config.
func NamespaceConfig(configDir, namespace string) string {
	return filepath.Join(configDir, namespace+".config")
}

// UserSSHConfig is the user's real OpenSSH config (~/.ssh/config), which
// Includes the namespace files above.
func UserSSHConfig() (string, error) {
	ssh, err := SSHDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(ssh, "config"), nil
}
