// Package port declares the interfaces (the "ports" of the onion) that the
// application core depends on. They are defined HERE, in the domain, and
// implemented by the outer infrastructure ring — that inward-pointing
// dependency is the whole point of the architecture: the core never imports a
// database driver, an ssh_config library, or the filesystem; it imports these
// interfaces, and the composition root injects concrete adapters at startup.
package port

import (
	"io"

	"github.com/ThanuMahee12/shellrc/internal/domain/model"
)

// Store is the persistence port: the source of truth for hosts, their ordered
// directives, and the cached system snapshot. Implemented by
// infrastructure/persistence (SQLite).
type Store interface {
	Save(h model.Host) error
	Get(alias string) (model.Host, bool, error)
	List(namespace string) ([]model.Host, error)
	Delete(alias string) (bool, error)
	Move(alias, newNamespace string) (bool, error)
	Copy(alias, newAlias, newNamespace string) error
	SetDirective(alias, keyword, value string) error
	UnsetDirective(alias, keyword string) (bool, error)
	Namespaces() ([]string, error)
	HostCount() (int, error)
	SaveSystem(i model.SystemInfo, version string) error
	Close() error
}

// Renderer serializes hosts into OpenSSH config text. Implemented by
// infrastructure/sshconfig.
type Renderer interface {
	RenderHost(h model.Host) string
	RenderNamespace(namespace string, hosts []model.Host) string
}

// Parser reads an existing OpenSSH config and returns its concrete host blocks.
// Implemented by infrastructure/sshconfig.
type Parser interface {
	Parse(r io.Reader) ([]model.Host, error)
}

// ConfigFiles is the filesystem port for the GENERATED ssh config: writing a
// namespace file, pruning files for namespaces that no longer exist, keeping
// the Include line in the user's ssh config, and opening a config for import.
// Implemented by infrastructure/filesystem.
type ConfigFiles interface {
	WriteNamespace(configDir, namespace, content string) error
	PruneNamespaces(configDir string, keep map[string]bool) error
	EnsureInclude(userConfig, includeLine string) (added bool, err error)
	Open(path string) (io.ReadCloser, error)
}

// Logger is the structured event-log port. Implemented by
// infrastructure/logging.
type Logger interface {
	Event(name string, args ...any)
	Info(msg string, args ...any)
	Warn(msg string, args ...any)
	Error(msg string, args ...any)
}
