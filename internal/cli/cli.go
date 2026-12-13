// Package cli runs blumac's subcommands for single settings, e.g.
// "blumac apply <id>", without the terminal UI.
package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"slices"

	"github.com/tortugato/blumac/internal/settings"
	"github.com/tortugato/blumac/internal/undo"
)

// Exit codes of the subcommands.
const (
	exitOK     = 0
	exitFailed = 1 // a check does not pass, or a change failed or is not confirmed
	exitUsage  = 2
)

// Usage lists the subcommands; main prints it for -h.
const Usage = `Usage:
  blumac [--dry-run]       start the terminal UI
  blumac list              list all settings with their IDs
  blumac info <id>...      details and current state, like the detail view
  blumac check <id>...     check settings; exits 1 if one is not applied
  blumac apply [--dry-run] [--backup FILE] <id>...
                           apply settings; --backup first saves their state to a new FILE
  blumac revert [--dry-run] [--backup FILE] <id>...
                           revert settings; --backup loads the state saved by apply
Settings that need admin rights work only in the terminal UI for now.

`

var commandNames = []string{"list", "info", "check", "apply", "revert"}

// options are the parsed arguments of a subcommand.
type options struct {
	command string
	ids     []string
	backup  string
	dryRun  bool
}

// IsCommand reports whether args start with a subcommand, so main runs it instead of the UI.
func IsCommand(args []string) bool {
	return len(args) > 0 && slices.Contains(commandNames, args[0])
}

// Run runs the subcommand in args and returns the exit code.
func Run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	errs := printer{stderr}
	opts, err := parse(args)
	if err != nil {
		errs.printf("blumac: %v\n\n%s", err, Usage)
		return exitUsage
	}
	catalog, err := settings.LoadEmbedded()
	if err != nil {
		errs.println("blumac:", err)
		return exitFailed
	}
	if opts.command == "list" {
		list(printer{stdout}, catalog)
		return exitOK
	}
	selected, err := find(catalog, opts.ids)
	if err != nil {
		errs.println("blumac:", err)
		return exitUsage
	}
	engine := settings.Engine{Checker: settings.NewChecker(ctx), Undo: undo.NewJournal(), DryRun: opts.dryRun}
	return runner{out: printer{stdout}, errs: errs, engine: engine}.run(ctx, opts, selected)
}

// parse reads the subcommand, its setting IDs and flags; flags may stand before or after the IDs.
func parse(args []string) (options, error) {
	if !IsCommand(args) {
		return options{}, errors.New("unknown command")
	}
	opts := options{command: args[0]}
	flags := flag.NewFlagSet(opts.command, flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	if opts.command == "apply" || opts.command == "revert" {
		flags.BoolVar(&opts.dryRun, "dry-run", false, "")
		flags.StringVar(&opts.backup, "backup", "", "")
	}
	for rest := args[1:]; ; rest = flags.Args()[1:] {
		if err := flags.Parse(rest); err != nil {
			return options{}, err
		}
		if flags.NArg() == 0 {
			break
		}
		opts.ids = append(opts.ids, flags.Arg(0))
	}
	switch {
	case opts.command == "list" && len(opts.ids) > 0:
		return options{}, errors.New("list takes no setting IDs")
	case opts.command != "list" && len(opts.ids) == 0:
		return options{}, fmt.Errorf("%s needs at least one setting ID (see blumac list)", opts.command)
	}
	return opts, nil
}

// find returns the settings with the given IDs, in the given order.
func find(catalog []settings.Setting, ids []string) ([]settings.Setting, error) {
	selected := make([]settings.Setting, 0, len(ids))
	for _, id := range ids {
		index := slices.IndexFunc(catalog, func(setting settings.Setting) bool { return setting.ID == id })
		if index < 0 {
			return nil, fmt.Errorf("unknown setting %q (see blumac list)", id)
		}
		selected = append(selected, catalog[index])
	}
	return selected, nil
}
