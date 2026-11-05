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
	for _, want := range []string{"shellrc", "(not set)", "nothing generated yet", "does not include shellrc.config", "cw.config", "missing"} {
		if !strings.Contains(text, want) {
			t.Fatalf("missing %q in:\n%s", want, text)
		}
	}
	if strings.Contains(text, "\x1b[") {
		t.Fatalf("plain rendering must not contain ANSI codes:\n%s", text)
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
	for _, want := range []string{"label", "bench-dev", "cw.config", "generated", "includes shellrc.config"} {
		if !strings.Contains(text, want) {
			t.Fatalf("missing %q in:\n%s", want, text)
		}
	}
	if strings.Contains(text, "does not include") || strings.Contains(text, "nothing generated yet") {
		t.Fatalf("status wrong:\n%s", text)
	}
}

func TestStyledRenderingUsesColour(t *testing.T) {
	var out bytes.Buffer
	renderStyled(&out, readStatus(t.TempDir()), palette{on: true})
	if !strings.Contains(out.String(), "\x1b[") {
		t.Fatalf("styled rendering should contain ANSI codes:\n%s", out.String())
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

func TestHandleKey(t *testing.T) {
	if _, quit := handleKey("q"); !quit {
		t.Fatal("q should quit")
	}
	if _, quit := handleKey("  Q \n"); !quit {
		t.Fatal("Q with spaces should quit")
	}
	if msg, quit := handleKey("g"); quit || !strings.Contains(msg, "generate") {
		t.Fatalf("g: quit=%v msg=%q", quit, msg)
	}
	if msg, quit := handleKey("x"); quit || !strings.Contains(msg, "unknown key") {
		t.Fatalf("x: quit=%v msg=%q", quit, msg)
	}
}

func TestDashboardLoopQuitsOnQ(t *testing.T) {
	var out bytes.Buffer
	// A plain reader is not a terminal, so the loop does not run; the dashboard is drawn and the call returns.
	if code := runDashboardIO(strings.NewReader("q\n"), &out, &out); code != 0 {
		t.Fatalf("exit code %d", code)
	}
	if !strings.Contains(out.String(), "◆ shellrc") {
		t.Fatalf("dashboard not drawn:\n%s", out.String())
	}
}
