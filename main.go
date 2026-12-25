// Command shellrc is a cross-platform, OS-aware CLI for managing SSH config and
// (later) shell-operation shortcuts. This file is the program's entry point.
package main

import "fmt"

// Version is the shellrc version. It can be overridden at build time with:
//
//	go build -ldflags "-X main.Version=v0.1.0"
//
// so release builds stamp the real version without editing source.
var Version = "0.1.0-dev"

// main is where every Go executable starts.
func main() {
	fmt.Println("shellrc " + Version)
}
