package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// Status is what the dashboard shows. It is read from the machine, never changed.
type Status struct {
	Version     string
	OS, Arch    string
	Home        string
	Label       string   // contents of ~/.shellrc-machine, if present
	ConfigDir   string   // ~/.shellrc
	ConfigFiles []string // generated files that exist in ConfigDir
	SSHConfig   string   // ~/.ssh/config
	SSHIncludes bool     // ~/.ssh/config includes shellrc.config
}

var generated = []string{"cw.config", "personal.config", "shared.config", "shellrc.config"}

// readStatus gathers the status from the home directory. home is a parameter so tests can use a temp dir.
func readStatus(home string) Status {
	s := Status{
		Version:   version,
		OS:        runtime.GOOS,
		Arch:      runtime.GOARCH,
		Home:      home,
		ConfigDir: filepath.Join(home, ".shellrc"),
		SSHConfig: filepath.Join(home, ".ssh", "config"),
	}
	if b, err := os.ReadFile(filepath.Join(home, ".shellrc-machine")); err == nil {
		s.Label = strings.TrimSpace(string(b))
	}
	for _, name := range generated {
		if _, err := os.Stat(filepath.Join(s.ConfigDir, name)); err == nil {
			s.ConfigFiles = append(s.ConfigFiles, name)
		}
	}
	if b, err := os.ReadFile(s.SSHConfig); err == nil {
		s.SSHIncludes = includesShellrc(string(b))
	}
	return s
}

// includesShellrc reports whether an ssh config has an Include line for shellrc.config.
func includesShellrc(text string) bool {
	sc := bufio.NewScanner(strings.NewReader(text))
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) == 2 && strings.EqualFold(fields[0], "include") && strings.HasSuffix(fields[1], "shellrc.config") {
			return true
		}
	}
	return false
}

// ANSI styles. They are only written when the output is a colour-capable terminal.
const (
	ansiReset  = "\x1b[0m"
	ansiBold   = "\x1b[1m"
	ansiDim    = "\x1b[2m"
	ansiCyan   = "\x1b[36m"
	ansiGreen  = "\x1b[32m"
	ansiYellow = "\x1b[33m"
)

type palette struct{ on bool }

func (p palette) paint(code, text string) string {
	if !p.on {
		return text
	}
	return code + text + ansiReset
}

// useColor is true only for a terminal, and only when NO_COLOR is not set.
func useColor(w io.Writer) bool {
	if os.Getenv("NO_COLOR") != "" {
		return false
	}
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	fi, err := f.Stat()
	return err == nil && fi.Mode()&os.ModeCharDevice != 0
}

const rule = "────────────────────────────────────────────────"

// renderStatus writes the dashboard without colour (used by tests and by pipes).
func renderStatus(w io.Writer, s Status) {
	renderStyled(w, s, palette{on: false})
}

func renderStyled(w io.Writer, s Status, p palette) {
	label := s.Label
	if label == "" {
		label = "(not set)"
	}
	fmt.Fprintf(w, "%s %s\n", p.paint(ansiBold+ansiCyan, "◆ shellrc"), p.paint(ansiDim, "v"+s.Version))
	fmt.Fprintln(w, p.paint(ansiDim, rule))

	fmt.Fprintln(w, p.paint(ansiBold, "Machine"))
	fmt.Fprintf(w, "  %-12s %s/%s\n", "platform", s.OS, s.Arch)
	fmt.Fprintf(w, "  %-12s %s\n", "label", label)
	fmt.Fprintln(w)

	fmt.Fprintln(w, p.paint(ansiBold, "Configuration"))
	fmt.Fprintf(w, "  %-12s %s\n", "folder", s.ConfigDir)
	for _, name := range generated {
		mark := tick(p, false)
		note := "missing"
		if contains(s.ConfigFiles, name) {
			mark = tick(p, true)
			note = "generated"
		}
		fmt.Fprintf(w, "  %s %-16s %s\n", mark, name, p.paint(ansiDim, note))
	}
	if len(s.ConfigFiles) == 0 {
		fmt.Fprintln(w, "  "+p.paint(ansiYellow, "nothing generated yet: run generate"))
	}
	fmt.Fprintln(w)

	fmt.Fprintln(w, p.paint(ansiBold, "SSH"))
	if s.SSHIncludes {
		fmt.Fprintf(w, "  %s %s includes shellrc.config\n", tick(p, true), s.SSHConfig)
	} else {
		fmt.Fprintf(w, "  %s %s does not include shellrc.config\n", tick(p, false), s.SSHConfig)
	}
}

func tick(p palette, ok bool) string {
	if ok {
		return p.paint(ansiGreen, "✓")
	}
	return p.paint(ansiYellow, "✗")
}

func contains(list []string, want string) bool {
	for _, item := range list {
		if item == want {
			return true
		}
	}
	return false
}

func runDashboard(stdout, stderr io.Writer) int {
	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Fprintln(stderr, "shellrc: cannot find the home folder:", err)
		return 1
	}
	renderStyled(stdout, readStatus(home), palette{on: useColor(stdout)})
	return 0
}
