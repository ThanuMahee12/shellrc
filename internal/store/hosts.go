package store

import (
	"database/sql"
	"fmt"
	"strings"
)

// Save creates or replaces a host (keyed by alias) and its directives in one
// transaction. On update, directives are fully replaced with the supplied set.
func (s *Store) Save(h Host) error {
	if h.Namespace == "" {
		h.Namespace = "default"
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var id int64
	err = tx.QueryRow(`SELECT id FROM hosts WHERE alias = ?`, h.Alias).Scan(&id)
	switch {
	case err == sql.ErrNoRows:
		res, e := tx.Exec(`INSERT INTO hosts (alias, namespace, note) VALUES (?, ?, ?)`,
			h.Alias, h.Namespace, h.Note)
		if e != nil {
			return e
		}
		if id, e = res.LastInsertId(); e != nil {
			return e
		}
	case err != nil:
		return err
	default:
		if _, e := tx.Exec(`UPDATE hosts SET namespace=?, note=?, updated_at=datetime('now') WHERE id=?`,
			h.Namespace, h.Note, id); e != nil {
			return e
		}
		if _, e := tx.Exec(`DELETE FROM host_directives WHERE host_id=?`, id); e != nil {
			return e
		}
	}

	for i, d := range h.Directives {
		if strings.TrimSpace(d.Keyword) == "" {
			continue
		}
		if _, e := tx.Exec(`INSERT INTO host_directives (host_id, seq, keyword, value) VALUES (?, ?, ?, ?)`,
			id, i, d.Keyword, d.Value); e != nil {
			return e
		}
	}
	return tx.Commit()
}

// Get loads one host (with its directives) by alias.
func (s *Store) Get(alias string) (Host, bool, error) {
	var h Host
	err := s.db.QueryRow(`SELECT id, alias, namespace, note FROM hosts WHERE alias = ?`, alias).
		Scan(&h.ID, &h.Alias, &h.Namespace, &h.Note)
	if err == sql.ErrNoRows {
		return Host{}, false, nil
	}
	if err != nil {
		return Host{}, false, err
	}
	ds, err := s.directives(h.ID)
	if err != nil {
		return Host{}, false, err
	}
	h.Directives = ds
	return h, true, nil
}

// List returns hosts, optionally filtered to one namespace (empty = all), each
// with its directives loaded, ordered by namespace then alias.
func (s *Store) List(namespace string) ([]Host, error) {
	q := `SELECT id, alias, namespace, note FROM hosts`
	var args []any
	if namespace != "" {
		q += ` WHERE namespace = ?`
		args = append(args, namespace)
	}
	q += ` ORDER BY namespace, alias`

	rows, err := s.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var hosts []Host
	for rows.Next() {
		var h Host
		if err := rows.Scan(&h.ID, &h.Alias, &h.Namespace, &h.Note); err != nil {
			return nil, err
		}
		hosts = append(hosts, h)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i := range hosts {
		ds, err := s.directives(hosts[i].ID)
		if err != nil {
			return nil, err
		}
		hosts[i].Directives = ds
	}
	return hosts, nil
}

// Delete removes a host (directives cascade). Reports whether one was deleted.
func (s *Store) Delete(alias string) (bool, error) {
	res, err := s.db.Exec(`DELETE FROM hosts WHERE alias = ?`, alias)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// Move changes a host's namespace (which output file it renders into).
func (s *Store) Move(alias, newNamespace string) (bool, error) {
	if newNamespace == "" {
		newNamespace = "default"
	}
	res, err := s.db.Exec(`UPDATE hosts SET namespace=?, updated_at=datetime('now') WHERE alias=?`,
		newNamespace, alias)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// Copy duplicates a host under a new alias (and optionally a new namespace),
// carrying over all directives. Fails if the target alias already exists.
func (s *Store) Copy(alias, newAlias, newNamespace string) error {
	if _, exists, err := s.Get(newAlias); err != nil {
		return err
	} else if exists {
		return fmt.Errorf("host %q already exists", newAlias)
	}
	h, ok, err := s.Get(alias)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("no host named %q", alias)
	}
	h.ID = 0
	h.Alias = newAlias
	if newNamespace != "" {
		h.Namespace = newNamespace
	}
	return s.Save(h)
}

// SetDirective sets keyword to value on a host, replacing the first existing
// occurrence (case-insensitive) or appending if absent. Supports any attribute.
func (s *Store) SetDirective(alias, keyword, value string) error {
	h, ok, err := s.Get(alias)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("no host named %q", alias)
	}
	var out []Directive
	replaced := false
	for _, d := range h.Directives {
		if strings.EqualFold(d.Keyword, keyword) {
			if !replaced {
				out = append(out, Directive{Keyword: keyword, Value: value})
				replaced = true
			}
			continue
		}
		out = append(out, d)
	}
	if !replaced {
		out = append(out, Directive{Keyword: keyword, Value: value})
	}
	h.Directives = out
	return s.Save(h)
}

// UnsetDirective removes every occurrence of keyword from a host. Reports
// whether anything was removed.
func (s *Store) UnsetDirective(alias, keyword string) (bool, error) {
	h, ok, err := s.Get(alias)
	if err != nil {
		return false, err
	}
	if !ok {
		return false, fmt.Errorf("no host named %q", alias)
	}
	var out []Directive
	removed := false
	for _, d := range h.Directives {
		if strings.EqualFold(d.Keyword, keyword) {
			removed = true
			continue
		}
		out = append(out, d)
	}
	if !removed {
		return false, nil
	}
	h.Directives = out
	return true, s.Save(h)
}

// Namespaces lists the distinct namespaces currently in use.
func (s *Store) Namespaces() ([]string, error) {
	rows, err := s.db.Query(`SELECT DISTINCT namespace FROM hosts ORDER BY namespace`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var ns string
		if err := rows.Scan(&ns); err != nil {
			return nil, err
		}
		out = append(out, ns)
	}
	return out, rows.Err()
}

// directives loads a host's ordered directive list.
func (s *Store) directives(hostID int64) ([]Directive, error) {
	rows, err := s.db.Query(`SELECT keyword, value FROM host_directives WHERE host_id=? ORDER BY seq`, hostID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ds []Directive
	for rows.Next() {
		var d Directive
		if err := rows.Scan(&d.Keyword, &d.Value); err != nil {
			return nil, err
		}
		ds = append(ds, d)
	}
	return ds, rows.Err()
}
