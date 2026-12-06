// Command blumac hardens macOS and sets up a fresh Mac from one terminal UI.
package main

import (
	"fmt"
	"os"

	"github.com/tortugato/blumac/internal/tui"
)

// version is set at build time via -ldflags "-X main.version=…".
var version = "dev"

func main() {
	if err := tui.Run(version); err != nil {
		fmt.Fprintln(os.Stderr, "blumac:", err)
		os.Exit(1)
	}
}
