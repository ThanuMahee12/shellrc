package model

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// ValueKind classifies the shape of value an attribute expects, so shellrc can
// validate it. Advisory: unknown keywords (and KindAny) accept any value.
type ValueKind int

const (
	KindAny  ValueKind = iota // free-form — accept any value
	KindText                  // non-empty text (e.g. HostName, User)
	KindPath                  // a file path, non-empty (e.g. IdentityFile)
	KindPort                  // an integer 1..65535 (e.g. Port)
	KindInt                   // a non-negative integer (e.g. ServerAliveInterval)
)

// Attribute describes ONE SSH config keyword: canonical casing, category, the
// shellrc flag that sets it (if any), whether it may repeat, the kind of value
// it expects, an optional set of allowed values (Enum), and one-line help.
//
// This is an ADVISORY catalog only. shellrc stores ANY keyword through the
// generic directive model (known or not), so it never limits what can be saved —
// it just powers nicer help, correct casing, validation, and the "repeat vs
// replace" decision.
type Attribute struct {
	Keyword    string    // canonical casing, e.g. "HostName"
	Category   string    // "connection" | "auth" | "proxy" | "security"
	Flag       string    // shellrc flag, e.g. "--host"; empty if only via --set
	Repeatable bool      // may appear more than once (e.g. IdentityFile)
	Kind       ValueKind // what kind of value it expects (ignored if Enum is set)
	Enum       []string  // if set, the value must be one of these (case-insensitive)
	Help       string    // one-line description
}

// Catalog is the advisory list of the common attributes we give extra smarts to.
// It mirrors the "SSH Attributes" wiki page and is intentionally NOT exhaustive —
// new keywords work with no code change via --set.
var Catalog = []Attribute{
	// --- connection ---
	{Keyword: "HostName", Category: "connection", Flag: "--host", Kind: KindText, Help: "Real IP or DNS name to connect to"},
	{Keyword: "User", Category: "connection", Flag: "--user", Kind: KindText, Help: "Username to log in as (default: local user)"},
	{Keyword: "Port", Category: "connection", Flag: "--port", Kind: KindPort, Help: "TCP port (default 22)"},
	{Keyword: "ServerAliveInterval", Category: "connection", Kind: KindInt, Help: "Seconds between keepalive probes on an idle connection (e.g. 60)"},
	{Keyword: "ServerAliveCountMax", Category: "connection", Kind: KindInt, Help: "Drop the connection after this many unanswered keepalives (e.g. 3)"},
	{Keyword: "ConnectTimeout", Category: "connection", Kind: KindInt, Help: "Seconds to wait when first establishing the connection"},
	{Keyword: "ControlMaster", Category: "connection", Enum: []string{"no", "yes", "ask", "auto", "autoask"}, Help: "Reuse one connection for many sessions (multiplexing)"},
	{Keyword: "ControlPath", Category: "connection", Kind: KindPath, Help: "Socket path for the multiplexed master (e.g. ~/.ssh/cm-%r@%h:%p)"},
	{Keyword: "ControlPersist", Category: "connection", Kind: KindAny, Help: "Keep the master open in the background: yes | no | a duration like 10m"},

	// --- auth ---
	{Keyword: "IdentityFile", Category: "auth", Flag: "--key", Repeatable: true, Kind: KindPath, Help: "Private key to authenticate with"},
	{Keyword: "IdentitiesOnly", Category: "auth", Enum: []string{"yes", "no"}, Help: "Offer only the named IdentityFile(s)"},

	// --- proxy ---
	{Keyword: "ProxyJump", Category: "proxy", Flag: "--proxy", Kind: KindText, Help: "Hop through a bastion / jump host"},
	{Keyword: "ForwardAgent", Category: "proxy", Enum: []string{"yes", "no"}, Help: "Lend your ssh-agent to the remote (trusted hosts only)"},

	// --- security ---
	{Keyword: "StrictHostKeyChecking", Category: "security", Enum: []string{"accept-new", "yes", "no", "ask", "off"}, Help: "What to do with unknown or changed host keys"},
	{Keyword: "UserKnownHostsFile", Category: "security", Kind: KindPath, Help: "Path to the known_hosts file"},
}

// --- lookup ---

// Lookup returns the catalog entry for a keyword, matched case-insensitively.
// The bool reports whether it was found — Go's "comma, ok" idiom.
func Lookup(keyword string) (Attribute, bool) {
	for _, a := range Catalog {
		if strings.EqualFold(a.Keyword, keyword) {
			return a, true
		}
	}
	return Attribute{}, false
}

// Canonical returns the catalog's casing for a keyword (e.g. "hostname" ->
// "HostName"), or the input unchanged when the keyword isn't in the catalog.
func Canonical(keyword string) string {
	if a, ok := Lookup(keyword); ok {
		return a.Keyword
	}
	return keyword
}

// IsRepeatable reports whether a keyword may appear multiple times (like
// IdentityFile). Unknown keywords default to false (single-valued).
func IsRepeatable(keyword string) bool {
	if a, ok := Lookup(keyword); ok {
		return a.Repeatable
	}
	return false
}

// --- validation ---

// Validate checks value against this attribute's rules (Enum if present, else
// Kind). KindAny always passes; it returns a human-readable error otherwise.
func (a Attribute) Validate(value string) error {
	v := strings.TrimSpace(value)

	if len(a.Enum) > 0 {
		for _, e := range a.Enum {
			if strings.EqualFold(v, e) {
				return nil
			}
		}
		return fmt.Errorf("%s must be one of [%s], got %q", a.Keyword, strings.Join(a.Enum, " "), value)
	}

	switch a.Kind {
	case KindText, KindPath:
		if v == "" {
			return fmt.Errorf("%s needs a value", a.Keyword)
		}
	case KindPort:
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > 65535 {
			return fmt.Errorf("%s must be a port between 1 and 65535, got %q", a.Keyword, value)
		}
	case KindInt:
		if n, err := strconv.Atoi(v); err != nil || n < 0 {
			return fmt.Errorf("%s must be a non-negative integer, got %q", a.Keyword, value)
		}
	}
	return nil
}

// Validate checks a (keyword, value) pair against the catalog. Unknown keywords
// are accepted (the generic model stores anything) — the catalog is advisory.
func Validate(keyword, value string) error {
	if a, ok := Lookup(keyword); ok {
		return a.Validate(value)
	}
	return nil
}

// --- grouping / filtering ---

// ByCategory returns every catalog attribute in a category, case-insensitively.
func ByCategory(category string) []Attribute {
	var out []Attribute
	for _, a := range Catalog {
		if strings.EqualFold(a.Category, category) {
			out = append(out, a)
		}
	}
	return out
}

// Search returns catalog attributes whose keyword OR help text contains the
// query (case-insensitive substring). An empty query returns the whole catalog.
func Search(query string) []Attribute {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return Catalog
	}
	var out []Attribute
	for _, a := range Catalog {
		if strings.Contains(strings.ToLower(a.Keyword), q) ||
			strings.Contains(strings.ToLower(a.Help), q) {
			out = append(out, a)
		}
	}
	return out
}

// Categories returns the distinct categories in the catalog, sorted.
func Categories() []string {
	seen := make(map[string]bool)
	var out []string
	for _, a := range Catalog {
		if !seen[a.Category] {
			seen[a.Category] = true
			out = append(out, a.Category)
		}
	}
	sort.Strings(out)
	return out
}

// Grouped returns the catalog grouped by category (category -> its attributes).
func Grouped() map[string][]Attribute {
	m := make(map[string][]Attribute)
	for _, a := range Catalog {
		m[a.Category] = append(m[a.Category], a)
	}
	return m
}
