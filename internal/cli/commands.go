package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	"github.com/tortugato/blumac/internal/settings"
	"github.com/tortugato/blumac/internal/undo"
)

// labelWidth is the label column of blumac info.
const labelWidth = 10

// printer writes to stdout or stderr. A failed write there cannot be reported anywhere, so it is ignored.
type printer struct{ w io.Writer }

func (p printer) printf(format string, args ...any) { _, _ = fmt.Fprintf(p.w, format, args...) }
func (p printer) println(args ...any)               { _, _ = fmt.Fprintln(p.w, args...) }

// runner runs one subcommand on the selected settings.
type runner struct {
	out, errs printer
	engine    settings.Engine
}

func (r runner) run(ctx context.Context, opts options, selected []settings.Setting) int {
	switch opts.command {
	case "info":
		return r.info(ctx, selected)
	case "check":
		return r.check(ctx, selected)
	case "apply":
		return r.apply(ctx, selected, opts.backup)
	}
	return r.revert(ctx, selected, opts.backup)
}

// list prints one line per setting: ID, tier and title.
func list(out printer, catalog []settings.Setting) {
	table := tabwriter.NewWriter(out.w, 0, 0, 2, ' ', 0)
	for _, setting := range catalog {
		printer{table}.printf("%s\t%s\t%s\n", setting.ID, settings.TierLabels[setting.Tier], setting.Title)
	}
	table.Flush() //nolint:errcheck,gosec // output to the terminal
}

// info prints what the detail view shows: description, state, facts, commands and sources.
func (r runner) info(ctx context.Context, selected []settings.Setting) int {
	for i, setting := range selected {
		if i > 0 {
			r.out.println()
		}
		status := r.engine.Check(ctx, setting)
		r.out.println(setting.DisplayTitle(status.State))
		r.out.println(setting.Description)
		if setting.Warning != "" {
			r.out.println("⚠ " + setting.Warning)
		}
		r.out.println()
		r.field("Status", statusLine(status))
		r.field("About", strings.Join(setting.Facts(), " · "))
		r.field("Check", setting.Check.Match.Describe()+"\n"+setting.Check.Command)
		r.field("Available", setting.Check.Available)
		r.field("Apply", setting.Apply)
		r.field("Revert", setting.Revert)
		r.field("Sources", strings.Join(setting.References, "\n"))
	}
	return exitOK
}

// field prints a label and a value; further lines of the value align under the first. Empty values are left out.
func (r runner) field(label, value string) {
	value = strings.TrimSpace(value)
	if value == "" {
		return
	}
	for i, line := range strings.Split(value, "\n") {
		if i > 0 {
			label = ""
		}
		r.out.printf("%-*s%s\n", labelWidth, label, line)
	}
}

// check prints the state of each setting; it fails if one is not applied.
func (r runner) check(ctx context.Context, selected []settings.Setting) int {
	code := exitOK
	for _, setting := range selected {
		status := r.engine.Check(ctx, setting)
		r.out.printf("%s: %s\n", setting.ID, statusLine(status))
		if status.State != settings.Applied {
			code = exitFailed
		}
	}
	return code
}

// apply saves the state before to a new backup file if asked, then applies.
func (r runner) apply(ctx context.Context, selected []settings.Setting, backup string) int {
	if backup != "" && !r.engine.DryRun {
		if err := r.engine.Backup(ctx, selected).ExportFile(backup); err != nil {
			r.errs.println("blumac:", err)
			return exitFailed
		}
		r.out.println("saved the state before to", backup)
	}
	return r.change(selected, func(setting settings.Setting) (settings.Result, error) { return r.engine.Apply(ctx, setting) }, "applied")
}

// revert loads the state before from a backup file if given, then reverts.
func (r runner) revert(ctx context.Context, selected []settings.Setting, backup string) int {
	if backup != "" {
		journal, err := undo.ImportFile(backup)
		if err != nil {
			r.errs.println("blumac:", err)
			return exitFailed
		}
		r.engine.Undo.Merge(journal)
	}
	return r.change(selected, func(setting settings.Setting) (settings.Result, error) { return r.engine.Revert(ctx, setting) }, "reverted")
}

// change applies or reverts each setting and prints the outcome; it fails if one fails or is not confirmed.
func (r runner) change(selected []settings.Setting, run func(settings.Setting) (settings.Result, error), done string) int {
	code := exitOK
	for _, setting := range selected {
		result, err := run(setting)
		if err != nil {
			r.errs.printf("%s: %s\n", setting.ID, explain(err))
			code = exitFailed
			continue
		}
		r.out.printf("%s: %s – %s\n", setting.ID, outcomeText(result.Outcome, done), statusLine(result.Status))
		if result.Outcome == settings.Unverified {
			code = exitFailed
		}
	}
	return code
}

// statusLine is the state and what the check printed, e.g. `Applied, output "0"`.
func statusLine(status settings.Status) string {
	parts := []string{status.State.Label()}
	if status.Output != "" {
		parts = append(parts, fmt.Sprintf("output %q", status.Output))
	}
	if status.Stderr != "" {
		parts = append(parts, fmt.Sprintf("stderr %q", status.Stderr))
	}
	if status.Error != "" {
		parts = append(parts, "error: "+status.Error)
	}
	return strings.Join(parts, ", ")
}

func outcomeText(outcome settings.Outcome, done string) string {
	switch outcome {
	case settings.Unchanged:
		return "nothing to do"
	case settings.WouldChange:
		return "would be " + done + " (dry run)"
	case settings.Unverified:
		return "ran, but the check does not confirm it yet"
	}
	return done
}

// explain adds what the user can do on the command line.
func explain(err error) string {
	switch {
	case errors.Is(err, settings.ErrNeedsAdmin):
		return "needs admin rights; the command line cannot ask for the password yet, use the terminal UI"
	case errors.Is(err, settings.ErrNeedsFullDiskAccess):
		return "needs Full Disk Access for this terminal: turn it on in System Settings › Privacy & Security › " +
			"Full Disk Access, or use the terminal UI, which asks for it"
	case errors.Is(err, settings.ErrNoRecord):
		return "no record of the state before blumac changed it: pass the --backup FILE that blumac apply saved"
	}
	return err.Error()
}
