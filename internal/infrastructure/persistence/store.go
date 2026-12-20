// Package persistence is the SQLite adapter that implements the domain's
// port.Store: the source of truth for hosts, their ordered directives, and the
// cached system snapshot. The per-namespace ssh config files are generated from
// this store by the application layer. Pure-Go driver (modernc.org/sqlite), no
// cgo, so the binary stays a single cross-compiled file.
package persistence

import (
	"database/sql"
	"fmt"
	"strings"

	"github.com/ThanuMahee12/shellrc/internal/domain/model"
	"github.com/ThanuMahee12/shellrc/internal/domain/port"

	_ "modernc.org/sqlite" // pure-Go driver, registered as "sqlite"
)

// Store is the SQLite-backed implementation of port.Store.
var _ port.Store = (*Store)(nil)

// Store wraps the SQLite database at ~/.shellrc/shellrc.db.
type Store struct {
	db *sql.DB
}

// Open opens (creating if absent) the database at path and migrates its schema.
// The parent directory must already exist. A single connection is used so
// PRAGMA foreign_keys stays in effect for cascade deletes.
func Open(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}
	if _, err := db.Exec(`PRAGMA foreign_keys = ON;`); err != nil {
		db.Close()
		return nil, err
	}
	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate: %w", err)
	}
	return s, nil
}

// Close releases the database handle.
func (s *Store) Close() error { return s.db.Close() }

const schema = `
CREATE TABLE IF NOT EXISTS settings (
  key   TEXT PRIMARY KEY,
  value TEXT NOT NULL
);

-- One SSH host. alias is what you type (ssh <alias>); namespace selects which
-- ~/.ssh/.shellrc/<namespace>.config file it is rendered into.
CREATE TABLE IF NOT EXISTS hosts (
  id         INTEGER PRIMARY KEY AUTOINCREMENT,
  alias      TEXT UNIQUE NOT NULL,
  namespace  TEXT NOT NULL DEFAULT 'default',
  note       TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL DEFAULT (datetime('now')),
  updated_at TEXT NOT NULL DEFAULT (datetime('now'))
);

-- Every SSH directive of a host as an ordered (keyword, value) row. This models
-- ALL ssh_config attributes generically - HostName, User, Port, IdentityFile,
-- ProxyJump, ForwardAgent, LocalForward, and anything else - including repeats.
CREATE TABLE IF NOT EXISTS host_directives (
  id      INTEGER PRIMARY KEY AUTOINCREMENT,
  host_id INTEGER NOT NULL REFERENCES hosts(id) ON DELETE CASCADE,
  seq     INTEGER NOT NULL,
  keyword TEXT NOT NULL,
  value   TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_host_directives_host ON host_directives(host_id, seq);

-- Named host groups + service accounts, for the shortcut layer (phase 2).
CREATE TABLE IF NOT EXISTS groups (
  id   INTEGER PRIMARY KEY AUTOINCREMENT,
  name TEXT UNIQUE NOT NULL,
  kind TEXT,
  note TEXT
);
CREATE TABLE IF NOT EXISTS service_users (
  id       INTEGER PRIMARY KEY AUTOINCREMENT,
  group_id INTEGER NOT NULL REFERENCES groups(id) ON DELETE CASCADE,
  flag     TEXT NOT NULL,
  user     TEXT NOT NULL
);

-- Cached detection of the machine shellrc runs on (single row).
CREATE TABLE IF NOT EXISTS system (
  id         INTEGER PRIMARY KEY CHECK (id = 1),
  os         TEXT, arch TEXT, hostname TEXT, shell TEXT, distro TEXT, version TEXT,
  updated_at TEXT NOT NULL DEFAULT (datetime('now'))
);
`

// migrate runs each schema statement. Splitting keeps it portable across
// drivers that execute only the first statement of a multi-statement Exec.
func (s *Store) migrate() error {
	for _, stmt := range strings.Split(schema, ";") {
		if strings.TrimSpace(stmt) == "" {
			continue
		}
		if _, err := s.db.Exec(stmt); err != nil {
			return err
		}
	}
	return nil
}

// SaveSystem upserts the single cached system-info row.
func (s *Store) SaveSystem(i model.SystemInfo, version string) error {
	_, err := s.db.Exec(`
INSERT INTO system (id, os, arch, hostname, shell, distro, version, updated_at)
VALUES (1, ?, ?, ?, ?, ?, ?, datetime('now'))
ON CONFLICT(id) DO UPDATE SET
  os=excluded.os, arch=excluded.arch, hostname=excluded.hostname,
  shell=excluded.shell, distro=excluded.distro, version=excluded.version,
  updated_at=datetime('now')`,
		i.OS, i.Arch, i.Hostname, i.Shell, i.Distro, version)
	return err
}

// HostCount returns how many hosts are stored.
func (s *Store) HostCount() (int, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM hosts`).Scan(&n)
	return n, err
}
