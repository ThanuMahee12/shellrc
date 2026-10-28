package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func capture(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	dir := t.TempDir()
	out, err := os.Create(filepath.Join(dir, "out"))
	if err != nil {
		t.Fatal(err)
	}
	errf, err := os.Create(filepath.Join(dir, "err"))
	if err != nil {
		t.Fatal(err)
	}
	code := run(args, out, errf)
	out.Close()
	errf.Close()
	o, _ := os.ReadFile(out.Name())
	e, _ := os.ReadFile(errf.Name())
	return code, string(o), string(e)
}

func TestVersion(t *testing.T) {
	code, out, _ := capture(t, "version")
	if code != 0 || out != "shellrc dev\n" {
		t.Fatalf("version: code=%d out=%q", code, out)
	}
}

func TestUnknownCommandFails(t *testing.T) {
	code, _, errOut := capture(t, "bogus")
	if code != 2 || errOut == "" {
		t.Fatalf("unknown: code=%d err=%q", code, errOut)
	}
}

func TestNoArgsOpensDashboard(t *testing.T) {
	code, out, _ := capture(t)
	if code != 0 || !strings.Contains(out, "shellrc dashboard") {
		t.Fatalf("no args: code=%d out=%q", code, out)
	}
}

func TestHelpPrintsUsage(t *testing.T) {
	code, out, _ := capture(t, "help")
	if code != 0 || !strings.Contains(out, "usage: shellrc") {
		t.Fatalf("help: code=%d out=%q", code, out)
	}
}
