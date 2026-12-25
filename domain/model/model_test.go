package model

import "testing"

// TestValidate uses a "table-driven" test: a slice of cases looped over. This is
// the idiomatic Go way to check many inputs with one test function.
func TestValidate(t *testing.T) {
	good := []struct{ keyword, value string }{
		{"Port", "22"},
		{"ServerAliveInterval", "60"},
		{"ConnectTimeout", "0"},
		{"ForwardAgent", "yes"},
		{"ControlMaster", "auto"},
		{"StrictHostKeyChecking", "accept-new"},
		{"SetEnv", "FOO=bar"}, // unknown keyword -> accepted (generic model)
	}
	for _, c := range good {
		if err := Validate(c.keyword, c.value); err != nil {
			t.Errorf("Validate(%q, %q) = %v, want nil", c.keyword, c.value, err)
		}
	}

	bad := []struct{ keyword, value string }{
		{"Port", "abc"},
		{"Port", "70000"},
		{"ServerAliveInterval", "-1"},
		{"ForwardAgent", "maybe"},
		{"ControlMaster", "nope"},
		{"HostName", ""},
	}
	for _, c := range bad {
		if err := Validate(c.keyword, c.value); err == nil {
			t.Errorf("Validate(%q, %q) = nil, want an error", c.keyword, c.value)
		}
	}
}

func TestCatalogHelpers(t *testing.T) {
	if got := Canonical("hostname"); got != "HostName" {
		t.Errorf("Canonical(\"hostname\") = %q, want \"HostName\"", got)
	}
	if !IsRepeatable("IdentityFile") {
		t.Error("IdentityFile should be repeatable")
	}
	if IsRepeatable("Port") {
		t.Error("Port should NOT be repeatable")
	}
	g := Grouped()
	for _, cat := range []string{"connection", "auth", "proxy", "security"} {
		if len(g[cat]) == 0 {
			t.Errorf("Grouped() has no attributes for %q; categories = %v", cat, Categories())
		}
	}
	if len(Search("key")) == 0 {
		t.Error("Search(\"key\") should match IdentityFile / known_hosts")
	}
}

func TestHostMethods(t *testing.T) {
	h := Host{Host: "web1"}

	h.Set("hostname", "10.0.0.5") // lowercase input...
	if got := h.Get("HostName"); got != "10.0.0.5" {
		t.Errorf("Get(\"HostName\") = %q, want \"10.0.0.5\"", got)
	}
	if h.Directives[0].Keyword != "HostName" { // ...stored with canonical casing
		t.Errorf("stored keyword = %q, want \"HostName\"", h.Directives[0].Keyword)
	}

	// Set replaces; it must not create a duplicate.
	h.Set("HostName", "10.0.0.9")
	if len(h.GetAll("HostName")) != 1 {
		t.Errorf("Set should replace, got %d HostName directives", len(h.GetAll("HostName")))
	}

	// Add appends (repeatable key).
	h.Add("IdentityFile", "~/.ssh/a")
	h.Add("IdentityFile", "~/.ssh/b")
	if got := h.GetAll("IdentityFile"); len(got) != 2 {
		t.Errorf("GetAll(\"IdentityFile\") len = %d, want 2", len(got))
	}

	if !h.Unset("IdentityFile") {
		t.Error("Unset(\"IdentityFile\") should report removed = true")
	}
	if len(h.GetAll("IdentityFile")) != 0 {
		t.Error("IdentityFile directives should be gone after Unset")
	}

	if err := h.Validate(); err != nil {
		t.Errorf("Validate() = %v, want nil", err)
	}
}
