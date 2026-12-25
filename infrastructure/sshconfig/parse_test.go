package sshconfig

import (
	"strings"
	"testing"
)

// TestParse feeds a sample config through Parse and checks the result. A Go test
// is any function named TestXxx(t *testing.T) in a *_test.go file; run them with
// `go test ./...`. t.Errorf reports a failure but keeps going; t.Fatalf stops.
func TestParse(t *testing.T) {
	// Note: SSH config only treats WHOLE lines starting with # as comments —
	// there are no inline/trailing comments, so we don't use any here.
	cfg := `
# a comment line (should be ignored)
Host web1
    HostName 10.0.0.5
    User deploy
    Port 22

Host *
    ForwardAgent yes

Host db1
    HostName=10.0.0.9
    IdentityFile ~/.ssh/id_a
    IdentityFile ~/.ssh/id_b
`
	hosts, err := Parse(strings.NewReader(cfg))
	if err != nil {
		t.Fatalf("Parse returned an error: %v", err)
	}

	// Host * is skipped, so we expect exactly web1 and db1.
	if len(hosts) != 2 {
		t.Fatalf("got %d hosts, want 2 (web1, db1; Host * skipped)", len(hosts))
	}

	if hosts[0].Host != "web1" {
		t.Errorf("hosts[0].Host = %q, want \"web1\"", hosts[0].Host)
	}
	if got := hosts[0].Get("HostName"); got != "10.0.0.5" {
		t.Errorf("web1 HostName = %q, want \"10.0.0.5\"", got)
	}

	// db1 used the "Key=value" form — splitKV should have handled it.
	if got := hosts[1].Get("HostName"); got != "10.0.0.9" {
		t.Errorf("db1 HostName = %q, want \"10.0.0.9\" (the = form)", got)
	}
	// IdentityFile repeated twice -> GetAll should return both, in order.
	keys := hosts[1].GetAll("IdentityFile")
	if len(keys) != 2 || keys[0] != "~/.ssh/id_a" || keys[1] != "~/.ssh/id_b" {
		t.Errorf("db1 IdentityFile = %v, want [~/.ssh/id_a ~/.ssh/id_b]", keys)
	}
}
