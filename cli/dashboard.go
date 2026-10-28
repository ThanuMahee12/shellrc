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
	ConfigFiles []string // generated files found in ConfigDir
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

// renderStatus writes the dashboard as plain text.
func renderStatus(w io.Writer, s Status) {
	label := s.Label
	if label == "" {
		label = "(not set)"
	}
	fmt.Fprintln(w, "shellrc dashboard")
	fmt.Fprintln(w, strings.Repeat("-", 40))
	fmt.Fprintf(w, "version      %s\n", s.Version)
	fmt.Fprintf(w, "platform     %s/%s\n", s.OS, s.Arch)
	fmt.Fprintf(w, "machine      %s\n", label)
	fmt.Fprintln(w)
	fmt.Fprintf(w, "config dir   %s\n", s.ConfigDir)
	if len(s.ConfigFiles) == 0 {
		fmt.Fprintln(w, "generated    none yet (run generate)")
	} else {
		fmt.Fprintf(w, "generated    %s\n", strings.Join(s.ConfigFiles, ", "))
	}
	fmt.Fprintln(w)
	if s.SSHIncludes {
		fmt.Fprintf(w, "ssh config   %s includes shellrc.config\n", s.SSHConfig)
	} else {
		fmt.Fprintf(w, "ssh config   %s does not include shellrc.config\n", s.SSHConfig)
	}
}

func runDashboard(stdout, stderr io.Writer) int {
	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Fprintln(stderr, "shellrc: cannot find the home folder:", err)
		return 1
	}
	renderStatus(stdout, readStatus(home))
	return 0
}
