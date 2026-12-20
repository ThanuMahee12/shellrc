// Package platform detects the OS/environment details shellrc adapts to and
// resolves the few FIXED filesystem locations shellrc owns. Detection is an OS
// concern, so it lives out here in infrastructure; the resulting data type
// (model.SystemInfo) lives in the domain.
package platform

import (
	"bufio"
	"os"
	"runtime"
	"strings"

	"github.com/ThanuMahee12/shellrc/internal/domain/model"
)

// Detect probes the current machine. It never fails; unknown fields stay empty.
func Detect() model.SystemInfo {
	info := model.SystemInfo{OS: runtime.GOOS, Arch: runtime.GOARCH}
	if h, err := os.Hostname(); err == nil {
		info.Hostname = h
	}
	info.Shell = detectShell()
	if runtime.GOOS == "linux" {
		info.Distro = linuxDistro()
	}
	return info
}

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
