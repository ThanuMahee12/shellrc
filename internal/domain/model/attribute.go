package model

import "strings"

// Requirement classifies how necessary an SSH attribute is for a usable host.
type Requirement int

const (
	// Optional: OpenSSH supplies a default when the attribute is omitted.
	Optional Requirement = iota
	// Recommended: needed in practice (HostName, unless the alias itself
	// resolves), though OpenSSH does not strictly require it.
	Recommended
	// Required: structurally required. Only the alias (the Host header) is.
	Required
)

func (r Requirement) String() string {
	switch r {
	case Required:
		return "required"
	case Recommended:
		return "recommended"
	default:
		return "optional"
	}
}

// Attribute describes one SSH config keyword: canonical casing, category,
// requirement, and the shellrc `add` flag that sets it (if any).
type Attribute struct {
	Keyword     string
	Category    string
	Requirement Requirement
	Flag        string // e.g. "--host"; empty if only reachable via --set
	Help        string
}

// Catalog is an ADVISORY list of common attributes used for canonical casing,
// help and the required/optional distinction. It is intentionally NOT
// exhaustive: shellrc stores any keyword, known or not, so new OpenSSH
// keywords work with no code change.
var Catalog = []Attribute{
	{"HostName", "connection", Recommended, "--host", "Real IP or DNS to connect to"},
	{"User", "connection", Optional, "--user", "Login username (default: local user)"},
	{"Port", "connection", Optional, "--port", "TCP port (default 22)"},
	{"IdentityFile", "auth", Optional, "--key", "Private key path"},
	{"ProxyJump", "proxy", Optional, "--proxy", "Jump / bastion host"},
	{"ForwardAgent", "proxy", Optional, "", "Forward the ssh-agent connection"},
	{"IdentitiesOnly", "auth", Optional, "", "Use only the given IdentityFile(s)"},
	{"ServerAliveInterval", "keepalive", Optional, "", "Keepalive probe interval (seconds)"},
	{"StrictHostKeyChecking", "security", Optional, "", "accept-new | yes | no | ask"},
}

// Lookup returns the catalog entry for a keyword (case-insensitive), if known.
func Lookup(keyword string) (Attribute, bool) {
	for _, a := range Catalog {
		if strings.EqualFold(a.Keyword, keyword) {
			return a, true
		}
	}
	return Attribute{}, false
}

// Canonical returns the catalog's casing for a keyword, or the input unchanged
// when the keyword is not in the catalog.
func Canonical(keyword string) string {
	if a, ok := Lookup(keyword); ok {
		return a.Keyword
	}
	return keyword
}
