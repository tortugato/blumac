// Command blumac hardens macOS and sets up a fresh Mac from one terminal UI.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"github.com/tortugato/blumac/internal/cli"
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
	// Subcommands for single settings, e.g. "blumac apply <id>": see cli.Usage.
	if cli.IsCommand(os.Args[1:]) {
		os.Exit(cli.Run(context.Background(), os.Args[1:], os.Stdout, os.Stderr))
	}
	showVersion := flag.Bool("version", false, "print the version and exit")
	dryRun := flag.Bool("dry-run", false, "check settings, but never change anything")
	flag.Usage = func() {
		_, _ = fmt.Fprint(flag.CommandLine.Output(), cli.Usage+"Options of the terminal UI:\n")
		flag.PrintDefaults()
	}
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
