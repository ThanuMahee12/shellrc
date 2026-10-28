// Command shellrc sets up ssh config and shell shortcuts on a machine.
package main

import (
	"fmt"
	"os"
)

// version is set at build time with -ldflags "-X main.version=...".
var version = "dev"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run dispatches one command and returns the process exit code.
func run(args []string, stdout, stderr *os.File) int {
	if len(args) == 0 {
		return runDashboard(stdout, stderr)
	}
	switch args[0] {
	case "version", "--version":
		fmt.Fprintln(stdout, "shellrc", version)
		return 0
	case "dashboard":
		return runDashboard(stdout, stderr)
	case "help", "-h", "--help":
		usage(stdout)
		return 0
	default:
		fmt.Fprintf(stderr, "shellrc: unknown command %q\n", args[0])
		usage(stderr)
		return 2
	}
}

func usage(w *os.File) {
	fmt.Fprintln(w, `usage: shellrc <command>

commands:
  version    print the version
  dashboard  show this machine's shellrc status
  help       print this help

planned (see README.md): init, generate, verify, update`)
}
