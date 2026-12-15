// Command shellrc is an interactive, OS-aware CLI for managing SSH configs and
// shortcuts. Program assets live under ~/.shellrc; generated ssh config files
// live under ~/.ssh/.shellrc and are Included by ~/.ssh/config.
package main

import (
	"fmt"
	"os"

	"github.com/ThanuMahee12/shellrc/cmd"
)

// Version is overridden at build time via -ldflags "-X main.Version=...".
var Version = "0.1.0-dev"

func main() {
	if err := cmd.Execute(Version); err != nil {
		fmt.Fprintln(os.Stderr, "shellrc: "+err.Error())
		os.Exit(1)
	}
}
