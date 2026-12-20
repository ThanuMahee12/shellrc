package platform

import (
	"os"
	"path/filepath"
)

// AppDir is the program-home directory name under the user's home (~/.shellrc).
const AppDir = ".shellrc"

// Home returns the program home, ~/.shellrc. It does not create the directory.
// This one location is fixed so the program can bootstrap itself; every
// configurable path comes from settings instead.
func Home() (string, error) {
	h, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(h, AppDir), nil
}

// SettingsPath is the user-editable TOML settings file (~/.shellrc/settings.toml).
func SettingsPath(home string) string { return filepath.Join(home, "settings.toml") }
