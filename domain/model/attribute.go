package model

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// ValueKind classifies the shape of value an attribute expects, so shellrc can
// validate it. Like the rest of the catalog it is ADVISORY: unknown keywords
// (and KindAny) accept any value.
type ValueKind int

const (
	KindAny  ValueKind = iota // free-form — accept any value
	KindText                  // non-empty text (e.g. HostName, User)
	KindPath                  // a file path, non-empty (e.g. IdentityFile)
	KindPort                  // an integer 1..65535 (e.g. Port)
	KindYesNo                 // "yes" or "no" (e.g. ForwardAgent)
)

// Attribute describes ONE SSH config keyword: its canonical casing, category,
// the shellrc flag that sets it (if any), whether it may repeat, the kind of
// value it expects, and a one-line help string.
//
// This is an ADVISORY catalog only. shellrc stores ANY keyword through the
// generic directive model (known or not), so the catalog never limits what can
// be saved — it just powers nicer help, correct casing, validation, and the
// "repeat vs replace" decision.
type Attribute struct {
	Keyword    string    // canonical casing, e.g. "HostName"
	Category   string    // "connection" | "auth" | "proxy"
	Flag       string    // shellrc flag, e.g. "--host"; empty if only via --set
	Repeatable bool      // may appear more than once (e.g. IdentityFile)
	Kind       ValueKind // what kind of value it expects (for validation)
	Help       string    // one-line description
}

// Catalog is the advisory list of the common attributes we give extra smarts to.
// It mirrors the "SSH Attributes" wiki page and is intentionally NOT exhaustive —
// new keywords work with no code change via --set.
var Catalog = []Attribute{
	{Keyword: "HostName", Category: "connection", Flag: "--host", Repeatable: false, Kind: KindText, Help: "Real IP or DNS name to connect to"},
	{Keyword: "User", Category: "connection", Flag: "--user", Repeatable: false, Kind: KindText, Help: "Username to log in as (default: local user)"},
	{Keyword: "Port", Category: "connection", Flag: "--port", Repeatable: false, Kind: KindPort, Help: "TCP port (default 22)"},
	{Keyword: "IdentityFile", Category: "auth", Flag: "--key", Repeatable: true, Kind: KindPath, Help: "Private key to authenticate with"},
	{Keyword: "ProxyJump", Category: "proxy", Flag: "--proxy", Repeatable: false, Kind: KindText, Help: "Hop through a bastion / jump host"},
	{Keyword: "ForwardAgent", Category: "proxy", Flag: "", Repeatable: false, Kind: KindYesNo, Help: "Lend your ssh-agent to the remote (trusted hosts only)"},
	{Keyword: "IdentitiesOnly", Category: "auth", Flag: "", Repeatable: false, Kind: KindYesNo, Help: "Offer only the named IdentityFile(s)"},
}

// --- lookup ---

// Lookup returns the catalog entry for a keyword, matched case-insensitively
// (SSH keywords are case-insensitive). The bool reports whether it was found —
// Go's common "comma, ok" idiom.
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
// IdentityFile). Unknown keywords default to false (treated as single-valued).
func IsRepeatable(keyword string) bool {
	if a, ok := Lookup(keyword); ok {
		return a.Repeatable
	}
	return false
}

// --- validation ---

// Validate checks value against this attribute's expected kind. KindAny always
// passes; otherwise it returns a human-readable error describing the problem.
func (a Attribute) Validate(value string) error {
	v := strings.TrimSpace(value)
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
	case KindYesNo:
		switch strings.ToLower(v) {
		case "yes", "no":
		default:
			return fmt.Errorf("%s must be \"yes\" or \"no\", got %q", a.Keyword, value)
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

// ByCategory returns every catalog attribute in a category ("connection",
// "auth", "proxy"), matched case-insensitively.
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
