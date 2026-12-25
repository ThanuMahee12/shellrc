// Package model holds shellrc's core domain types. It sits at the CENTER of the
// onion architecture: it depends on nothing but the Go standard library, and
// every other layer (store, CLI, ssh rendering) is built on top of these types.
package model

import (
	"fmt"
	"regexp"
	"strings"
)

// Directive is ONE line inside an SSH host block, e.g. the line "HostName 10.0.0.5"
// becomes Directive{Keyword: "HostName", Value: "10.0.0.5"}.
//
// We model SSH settings as a generic (keyword, value) pair instead of a fixed
// struct with HostName/User/Port fields. Why? Because then ANY ssh_config option
// works — even ones we've never heard of, and repeats like two IdentityFile
// lines — with zero code changes.
type Directive struct {
	Keyword string // the SSH option name, e.g. "HostName", "User", "Port"
	Value   string // its value, e.g. "10.0.0.5", "deploy", "22"
}

// Host is one managed SSH host — the core "object" of the whole program.
type Host struct {
	Host       string      // the "Host" header value (the alias you type): `ssh web1` → Host is "web1"
	Namespace  string      // which generated config file this host belongs to
	Note       string      // optional free-text note about the host
	Directives []Directive // the ordered list of SSH settings for this host
}

// Get returns the value of the FIRST directive whose keyword matches
// (case-insensitive), or "" if the host has no such directive.
//
// Value receiver (h Host): this only READS, so working on a copy is fine.
func (h Host) Get(keyword string) string {
	for _, d := range h.Directives {
		if strings.EqualFold(d.Keyword, keyword) {
			return d.Value
		}
	}
	return ""
}

// GetAll returns EVERY value for a keyword, in order — useful for repeatable
// keys like IdentityFile. Value receiver (read only).
func (h Host) GetAll(keyword string) []string {
	var out []string
	for _, d := range h.Directives {
		if strings.EqualFold(d.Keyword, keyword) {
			out = append(out, d.Value)
		}
	}
	return out
}

// Set replaces the first directive matching keyword, or appends it if absent,
// and canonicalizes the keyword's casing (hostname → HostName). Use this for
// single-valued options (User, Port, HostName, …).
//
// Pointer receiver (h *Host): it MUTATES the host, so it must act on the real
// struct, not a throwaway copy.
func (h *Host) Set(keyword, value string) {
	keyword = Canonical(keyword)
	for i := range h.Directives {
		if strings.EqualFold(h.Directives[i].Keyword, keyword) {
			h.Directives[i].Keyword = keyword // normalize casing in place
			h.Directives[i].Value = value
			return
		}
	}
	h.Directives = append(h.Directives, Directive{Keyword: keyword, Value: value})
}

// Add appends a directive WITHOUT replacing existing ones — for repeatable keys
// like a second IdentityFile. Pointer receiver (mutates).
func (h *Host) Add(keyword, value string) {
	h.Directives = append(h.Directives, Directive{Keyword: Canonical(keyword), Value: value})
}

// Unset removes EVERY directive matching keyword and reports whether any were
// removed. Pointer receiver (mutates).
func (h *Host) Unset(keyword string) bool {
	kept := h.Directives[:0] // reuse the underlying array: filter in place
	removed := false
	for _, d := range h.Directives {
		if strings.EqualFold(d.Keyword, keyword) {
			removed = true
			continue
		}
		kept = append(kept, d)
	}
	h.Directives = kept
	return removed
}

// nameRe is the character set allowed for a host alias or a namespace: it must
// be safe both as an ssh host token and (for namespaces) as a filename.
var nameRe = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)

// ValidName reports whether s is a safe alias or namespace name.
func ValidName(s string) bool { return nameRe.MatchString(s) }

// Validate checks the whole host: the alias and namespace are safe names, and
// every directive's value is valid for its keyword (via the catalog). It returns
// the first problem found, or nil when the host is good.
func (h Host) Validate() error {
	if !ValidName(h.Host) {
		return fmt.Errorf("invalid host alias %q (use letters, digits, . _ -)", h.Host)
	}
	if h.Namespace != "" && !ValidName(h.Namespace) {
		return fmt.Errorf("invalid namespace %q (use letters, digits, . _ -)", h.Namespace)
	}
	for _, d := range h.Directives {
		if err := Validate(d.Keyword, d.Value); err != nil {
			return err
		}
	}
	return nil
}
