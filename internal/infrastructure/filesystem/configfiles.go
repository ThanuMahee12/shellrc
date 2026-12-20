// Package filesystem is the adapter that performs the on-disk work for the
// GENERATED ssh config: writing each namespace file, pruning files for
// namespaces that no longer exist, keeping the Include line in the user's ssh
// config, and opening a config for import. It implements port.ConfigFiles, so
// the application layer orchestrates these steps without touching os/filepath.
package filesystem

import (
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/ThanuMahee12/shellrc/internal/domain/port"
)

// ConfigFiles implements port.ConfigFiles against the real filesystem.
var _ port.ConfigFiles = ConfigFiles{}

// ConfigFiles is stateless; the zero value is ready to use.
type ConfigFiles struct{}

// WriteNamespace writes one <namespace>.config file into configDir (creating
// the directory if needed).
func (ConfigFiles) WriteNamespace(configDir, namespace, content string) error {
	if err := os.MkdirAll(configDir, 0o700); err != nil {
		return err
	}
	path := filepath.Join(configDir, namespace+".config")
	return os.WriteFile(path, []byte(content), 0o600)
}

// PruneNamespaces removes every <name>.config in configDir whose namespace is
// not in keep.
func (ConfigFiles) PruneNamespaces(configDir string, keep map[string]bool) error {
	matches, _ := filepath.Glob(filepath.Join(configDir, "*.config"))
	for _, m := range matches {
		ns := strings.TrimSuffix(filepath.Base(m), ".config")
		if !keep[ns] {
			if err := os.Remove(m); err != nil {
				return err
			}
		}
	}
	return nil
}

// EnsureInclude makes sure userConfig contains includeLine, wrapped in shellrc
// markers. Reports whether a line was added. Idempotent.
func (ConfigFiles) EnsureInclude(userConfig, includeLine string) (bool, error) {
	if err := os.MkdirAll(filepath.Dir(userConfig), 0o700); err != nil {
		return false, err
	}

	existing, err := os.ReadFile(userConfig)
	if err != nil && !os.IsNotExist(err) {
		return false, err
	}
	if strings.Contains(string(existing), includeLine) {
		return false, nil
	}

	block := "# >>> shellrc >>>\n" + includeLine + "\n# <<< shellrc <<<\n"
	content := block
	if len(existing) > 0 {
		content = string(existing)
		if !strings.HasSuffix(content, "\n") {
			content += "\n"
		}
		content += block
	}
	if err := os.WriteFile(userConfig, []byte(content), 0o600); err != nil {
		return false, err
	}
	return true, nil
}

// Open opens a file for reading (used to import an existing ssh config).
func (ConfigFiles) Open(path string) (io.ReadCloser, error) {
	return os.Open(path)
}
