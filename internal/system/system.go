// Package system detects the OS/environment details shellrc adapts to and
// caches. The CLI behaves differently per platform (e.g. no rsync or ssh
// multiplexing on Windows), so every run records what it is running on.
package system

import (
	"bufio"
	"os"
	"runtime"
	"strings"
)

// Info is a snapshot of the machine shellrc is running on.
type Info struct {
	OS       string // GOOS: "windows", "linux", "darwin"
	Arch     string // GOARCH: "amd64", "arm64"
	Hostname string
	Shell    string // best-effort: $SHELL, or "powershell"/ComSpec on Windows
	Distro   string // Linux only: PRETTY_NAME from /etc/os-release
}

// Detect probes the current machine. It never fails; unknown fields stay empty.
func Detect() Info {
	info := Info{OS: runtime.GOOS, Arch: runtime.GOARCH}
	if h, err := os.Hostname(); err == nil {
		info.Hostname = h
	}
	info.Shell = detectShell()
	if runtime.GOOS == "linux" {
		info.Distro = linuxDistro()
	}
	return info
}

// IsWindows reports whether shellrc is running on Windows, where rsync and ssh
// ControlMaster multiplexing are unavailable.
func (i Info) IsWindows() bool { return i.OS == "windows" }

func detectShell() string {
	if runtime.GOOS == "windows" {
		if os.Getenv("PSModulePath") != "" {
			return "powershell"
		}
		if c := os.Getenv("ComSpec"); c != "" {
			return c
		}
		return "cmd"
	}
	return os.Getenv("SHELL")
}

func linuxDistro() string {
	f, err := os.Open("/etc/os-release")
	if err != nil {
		return ""
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		if strings.HasPrefix(line, "PRETTY_NAME=") {
			return strings.Trim(strings.TrimPrefix(line, "PRETTY_NAME="), `"`)
		}
	}
	return ""
}
