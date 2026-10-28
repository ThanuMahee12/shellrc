package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDashboardOnEmptyHome(t *testing.T) {
	home := t.TempDir()
	var out bytes.Buffer
	renderStatus(&out, readStatus(home))
	text := out.String()
	for _, want := range []string{"shellrc dashboard", "machine      (not set)", "generated    none yet", "does not include shellrc.config"} {
		if !strings.Contains(text, want) {
			t.Fatalf("missing %q in:\n%s", want, text)
		}
	}
}

func TestDashboardReadsGeneratedFilesAndInclude(t *testing.T) {
	home := t.TempDir()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(os.MkdirAll(filepath.Join(home, ".shellrc"), 0o755))
	must(os.MkdirAll(filepath.Join(home, ".ssh"), 0o700))
	must(os.WriteFile(filepath.Join(home, ".shellrc", "cw.config"), []byte("Host x\n"), 0o644))
	must(os.WriteFile(filepath.Join(home, ".shellrc-machine"), []byte("bench-dev\n"), 0o644))
	must(os.WriteFile(filepath.Join(home, ".ssh", "config"), []byte("Include ~/.shellrc/shellrc.config\n"), 0o600))
	var out bytes.Buffer
	renderStatus(&out, readStatus(home))
	text := out.String()
	for _, want := range []string{"machine      bench-dev", "generated    cw.config", "ssh config   "} {
		if !strings.Contains(text, want) {
			t.Fatalf("missing %q in:\n%s", want, text)
		}
	}
	if !strings.Contains(text, "includes shellrc.config") || strings.Contains(text, "does not include") {
		t.Fatalf("include not detected:\n%s", text)
	}
}

func TestIncludeMatchesOnlyShellrcConfig(t *testing.T) {
	if includesShellrc("Include ~/shellrc/ssh/local/*.config\n") {
		t.Fatal("unrelated include matched")
	}
	if !includesShellrc("  include  ~/.shellrc/thanujan/shellrc.config\n") {
		t.Fatal("person include not matched")
	}
}
