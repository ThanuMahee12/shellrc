package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// configFile is one generated file the dashboard reports on.
type configFile struct {
	Name      string
	Exists    bool
	Blocks    int       // "Host" blocks in the file
	Generated time.Time // modification time of the file
}

// Status is what the dashboard shows. It is read from the machine, never changed.
type Status struct {
	Version     string
	OS, Arch    string
	Home        string
	Label       string // contents of ~/.shellrc-machine, if present
	ConfigDir   string // ~/.shellrc
	Files       []configFile
	SSHConfig   string // ~/.ssh/config
	SSHIncludes bool   // ~/.ssh/config includes shellrc.config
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
		f := configFile{Name: name}
		path := filepath.Join(s.ConfigDir, name)
		if info, err := os.Stat(path); err == nil {
			f.Exists = true
			f.Generated = info.ModTime()
			if b, err := os.ReadFile(path); err == nil {
				f.Blocks = countHostBlocks(string(b))
			}
		}
		s.Files = append(s.Files, f)
	}
	if b, err := os.ReadFile(s.SSHConfig); err == nil {
		s.SSHIncludes = includesShellrc(string(b))
	}
	return s
}

// countHostBlocks counts the Host lines in a generated config.
func countHostBlocks(text string) int {
	count := 0
	sc := bufio.NewScanner(strings.NewReader(text))
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) > 0 && strings.EqualFold(fields[0], "host") {
			count++
		}
	}
	return count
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

type palette struct {
	on         bool
	skipHeader bool // the TUI draws its own boxed header
}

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

const rule = "────────────────────────────────────────────────────────────────────"

// renderStatus writes the dashboard without colour (used by tests and by pipes).
func renderStatus(w io.Writer, s Status) {
	renderStyled(w, s, palette{on: false})
}

func renderStyled(w io.Writer, s Status, p palette) {
	label := s.Label
	if label == "" {
		label = "(not set)"
	}
	if !p.skipHeader {
		fmt.Fprintf(w, "%s %s   %s\n", p.paint(ansiBold, "◆ shellrc"), p.paint(ansiDim, versionLabel(s.Version)),
			p.paint(ansiDim, s.OS+" · "+s.Arch))
		fmt.Fprintln(w, p.paint(ansiDim, rule))
	}

	fmt.Fprintln(w, p.paint(ansiBold, "MACHINE"))
	fmt.Fprintf(w, "  %-12s %s\n", "label", label)
	fmt.Fprintf(w, "  %-12s %s\n", "folder", s.ConfigDir)
	fmt.Fprintln(w)

	fmt.Fprintln(w, p.paint(ansiBold, "CONFIG"))
	if len(s.Files) > 0 && s.Files[0].Exists {
		fmt.Fprintf(w, "  %s\n", p.paint(ansiDim, "generated "+s.latest().Format("2006-01-02 15:04")))
	} else {
		fmt.Fprintf(w, "  %s\n", p.paint(ansiYellow, "nothing generated yet: run generate"))
	}
	for _, f := range s.Files {
		if !f.Exists {
			fmt.Fprintf(w, "  %s %-18s %s\n", tick(p, false), f.Name, p.paint(ansiDim, "missing"))
			continue
		}
		detail := fmt.Sprintf("%d %s", f.Blocks, plural(f.Blocks, "block", "blocks"))
		if f.Name == "shellrc.config" {
			detail = "includes the files above"
		}
		fmt.Fprintf(w, "  %s %-18s %s\n", tick(p, true), f.Name, p.paint(ansiDim, detail))
	}
	fmt.Fprintln(w)

	fmt.Fprintln(w, p.paint(ansiBold, "SSH"))
	if s.SSHIncludes {
		fmt.Fprintf(w, "  %s %s includes shellrc.config\n", tick(p, true), s.SSHConfig)
	} else {
		fmt.Fprintf(w, "  %s %s does not include shellrc.config\n", tick(p, false), s.SSHConfig)
	}
	fmt.Fprintln(w)

	fmt.Fprintln(w, p.paint(ansiBold, "DATABASE"))
	fmt.Fprintf(w, "  %s %s\n", p.paint(ansiDim, "–"), p.paint(ansiDim, "not connected yet (the Go CLI does not read SQLite yet)"))
	fmt.Fprintln(w)

}

// latest is the most recent generation time among the existing files.
func (s Status) latest() time.Time {
	var newest time.Time
	for _, f := range s.Files {
		if f.Exists && f.Generated.After(newest) {
			newest = f.Generated
		}
	}
	return newest
}

// versionLabel shows "dev" for development builds, and "v<version>" for releases.
func versionLabel(v string) string {
	if v == "dev" {
		return "dev"
	}
	return "v" + v
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

func tick(p palette, ok bool) string {
	if ok {
		return p.paint(ansiGreen, "✓")
	}
	return p.paint(ansiYellow, "✗")
}

// handleKey answers one key from the dashboard. It returns the message to show and whether to quit.
// Keys that need a feature not built yet say so, rather than doing nothing.
func handleKey(key string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(key)) {
	case "q", "quit", "exit":
		return "", true
	case "g", "generate":
		return "generate is not in the Go CLI yet: run registry/scripts/generate_config.sh", false
	case "s", "sync":
		return "sync is not built yet (it needs the Google Sheet source)", false
	case "h", "hosts":
		return "hosts need the database, which the Go CLI does not read yet", false
	case "i", "init":
		return "init is not in the Go CLI yet: run python -m ssh_registry.cli init in the registry folder", false
	case "t", "settings":
		return "settings are not built yet", false
	case "", "?", "help":
		return "keys: [g] generate  [s] sync  [h] hosts  [q] quit", false
	default:
		return fmt.Sprintf("unknown key %q; try g, s, h or q", key), false
	}
}

func runDashboard(stdout, stderr io.Writer) int {
	return runDashboardIO(os.Stdin, stdout, stderr)
}

// runDashboardIO draws the dashboard. On a terminal it runs the interactive Bubble Tea program;
// otherwise it prints the dashboard once.
func runDashboardIO(in io.Reader, stdout, stderr io.Writer) int {
	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Fprintln(stderr, "shellrc: cannot find the home folder:", err)
		return 1
	}
	status := readStatus(home)
	if isTerminal(in) && isTerminal(stdout) {
		if err := runTUI(in, stdout, status); err != nil {
			fmt.Fprintln(stderr, "shellrc:", err)
			return 1
		}
		return 0
	}
	renderStyled(stdout, status, palette{on: useColor(stdout)})
	return 0
}

// isTerminal reports whether v is a console or terminal file.
func isTerminal(v any) bool {
	f, ok := v.(*os.File)
	if !ok {
		return false
	}
	fi, err := f.Stat()
	return err == nil && fi.Mode()&os.ModeCharDevice != 0
}
