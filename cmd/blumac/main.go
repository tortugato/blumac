// Command blumac hardens macOS and sets up a fresh Mac from one terminal UI.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/tortugato/blumac/internal/privilege"
	"github.com/tortugato/blumac/internal/tui"
)

// version is set at build time via -ldflags "-X main.version=…".
var version = "dev"

func main() {
	// blumac started by itself to hold the sudo login: see privilege.ServeHelper.
	if len(os.Args) == 2 && os.Args[1] == privilege.HelperArg {
		os.Exit(privilege.ServeHelper())
	}
	showVersion := flag.Bool("version", false, "print the version and exit")
	dryRun := flag.Bool("dry-run", false, "check settings, but never change anything")
	flag.Parse()

	if *showVersion {
		fmt.Println("blumac", version)
		return
	}
	if err := tui.Run(tui.Options{Version: version, DryRun: *dryRun}); err != nil {
		fmt.Fprintln(os.Stderr, "blumac:", err)
		os.Exit(1)
	}
}
