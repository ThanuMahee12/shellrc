package store

import "strings"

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
// keywords are case-insensitive), or "" if absent. Handy for display columns
// like HostName and User.
func (h Host) Get(keyword string) string {
	for _, d := range h.Directives {
		if strings.EqualFold(d.Keyword, keyword) {
			return d.Value
		}
	}
	return ""
}
