// Package paths resolves the few FIXED filesystem locations shellrc owns. Every
// configurable location (store, logs, ssh config dir, user config) comes from
// the settings package instead, so settings.toml is the single source of truth.
package paths

import (
	"os"
	"path/filepath"
)

// AppDir is the program-home directory name under the user's home (~/.shellrc).
const AppDir = ".shellrc"

// Home returns the program home, ~/.shellrc. It does not create the directory.
func Home() (string, error) {
	h, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(h, AppDir), nil
}

// Settings is the user-editable TOML settings file (~/.shellrc/settings.toml).
// This one location is fixed so the program can find its configuration.
func Settings(home string) string { return filepath.Join(home, "settings.toml") }

// NamespaceConfig is the generated config file for one namespace inside the
// (settings-configured) config directory: <configDir>/<namespace>.config.
func NamespaceConfig(configDir, namespace string) string {
	return filepath.Join(configDir, namespace+".config")
}
