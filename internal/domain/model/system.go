package model

// SystemInfo is a snapshot of the machine shellrc runs on. The data type lives
// in the domain so ports (e.g. the persistence Store) can reference it; the
// act of detecting it (an OS concern) lives in infrastructure/platform.
type SystemInfo struct {
	OS       string // GOOS: "windows", "linux", "darwin"
	Arch     string // GOARCH: "amd64", "arm64"
	Hostname string
	Shell    string // best-effort: $SHELL, or "powershell"/ComSpec on Windows
	Distro   string // Linux only: PRETTY_NAME from /etc/os-release
}

// IsWindows reports whether shellrc is running on Windows, where rsync and ssh
// ControlMaster multiplexing are unavailable.
func (i SystemInfo) IsWindows() bool { return i.OS == "windows" }
