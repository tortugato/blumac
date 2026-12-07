package apps

import (
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/tortugato/blumac/internal/shell"
)

// Update fetches Homebrew's newest package lists; an install run does it once, first.
func (brew Brew) Update(ctx context.Context) error {
	return commandError(brew.Run(ctx, "update", "--quiet"))
}

// AnalyticsOff turns Homebrew's analytics off for good, not only while blumac runs.
func (brew Brew) AnalyticsOff(ctx context.Context) error {
	return commandError(brew.Run(ctx, "analytics", "off"))
}

// maxErrorLines is how many lines of output after brew's "Error:" line an error keeps.
const maxErrorLines = 4

// zapBlockedText is how brew stops --zap at a folder macOS protects, e.g. iCloud's.
const zapBlockedText = "Please enable Full Disk Access"

// ZapBlocked reports whether brew stopped --zap at a folder macOS protects. brew then
// keeps the cask listed as installed, though the app itself is gone.
func ZapBlocked(err error) bool {
	return err != nil && strings.Contains(err.Error(), zapBlockedText)
}

// WithoutZap is the uninstall args without --zap: brew removes the app, not its files in ~/Library.
func WithoutZap(args []string) []string {
	return slices.DeleteFunc(slices.Clone(args), func(arg string) bool { return arg == "--zap" })
}

// commandError explains a failed command in one line: its first "Error:" line with the
// output brew prints after it (e.g. why sudo failed), else the last line it printed,
// else the exit status.
func commandError(result shell.Result) error {
	if result.Err == nil {
		return nil
	}
	lines := strings.Split(strings.TrimSpace(result.Stderr), "\n")
	for i, line := range lines {
		if message, ok := strings.CutPrefix(strings.TrimSpace(line), "Error: "); ok {
			for _, more := range lines[i+1 : min(i+1+maxErrorLines, len(lines))] {
				if more = strings.TrimSpace(more); more != "" {
					message += " " + more
				}
			}
			return errors.New(message)
		}
	}
	if last := strings.TrimSpace(lines[len(lines)-1]); last != "" {
		return errors.New(last)
	}
	return result.Err
}
