// Package model holds shellrc's core domain entities, kept deliberately generic
// so every SSH attribute is representable without per-keyword code. It is the
// center of the onion: it depends on nothing outward (no store, no CLI, no
// third-party packages) and every other layer builds on it.
package model

import (
	"regexp"
	"strings"
)

// Directive is one SSH config line inside a Host block, e.g.
// {"HostName", "10.0.0.1"} or {"ForwardAgent", "yes"}. Modeling directives
// generically lets shellrc support every ssh_config attribute, in order, with
// repeats (two IdentityFile lines are two directives).
type Directive struct {
	Keyword string
	Value   string
}

// Host is one managed SSH host: its alias, the namespace (output file) it
// belongs to, an optional note, and its ordered directives.
type Host struct {
	ID         int64
	Alias      string
	Namespace  string
	Note       string
	Directives []Directive
}

// Get returns the value of the first directive whose keyword matches (SSH
// keywords are case-insensitive), or "" if absent.
func (h Host) Get(keyword string) string {
	for _, d := range h.Directives {
		if strings.EqualFold(d.Keyword, keyword) {
			return d.Value
		}
	}
	return ""
}

// Set replaces the first directive matching keyword (case-insensitive), or
// appends it if absent. Canonicalizes the keyword's casing when known.
func (h *Host) Set(keyword, value string) {
	keyword = Canonical(keyword)
	for i := range h.Directives {
		if strings.EqualFold(h.Directives[i].Keyword, keyword) {
			h.Directives[i] = Directive{Keyword: keyword, Value: value}
			return
		}
	}
	h.Directives = append(h.Directives, Directive{Keyword: keyword, Value: value})
}

// Unset removes every directive matching keyword. Reports whether any were
// removed.
func (h *Host) Unset(keyword string) bool {
	out := h.Directives[:0]
	removed := false
	for _, d := range h.Directives {
		if strings.EqualFold(d.Keyword, keyword) {
			removed = true
			continue
		}
		out = append(out, d)
	}
	h.Directives = out
	return removed
}

// nameRe is the allowed character set for an alias or namespace: both must be
// safe to use as an ssh host token and (for namespaces) a filename.
var nameRe = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)

// ValidName reports whether s is a safe alias or namespace name.
func ValidName(s string) bool { return nameRe.MatchString(s) }
