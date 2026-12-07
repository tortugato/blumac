package apps

import (
	"context"
	"errors"
	"strings"

	"github.com/tortugato/blumac/internal/shell"
)

// Update fetches Homebrew's newest package lists; an install run does it once, first.
func (brew Brew) Update(ctx context.Context) error {
	return commandError(brew.Run(ctx, "update", "--quiet"))
}

// Install installs the app.
func (brew Brew) Install(ctx context.Context, app App) error {
	return commandError(brew.Run(ctx, app.InstallArgs()...))
}

// Uninstall removes the app; for a cask with --zap, see UninstallArgs.
func (brew Brew) Uninstall(ctx context.Context, app App) error {
	return commandError(brew.Run(ctx, app.UninstallArgs()...))
}

// AnalyticsOff turns Homebrew's analytics off for good, not only while blumac runs.
func (brew Brew) AnalyticsOff(ctx context.Context) error {
	return commandError(brew.Run(ctx, "analytics", "off"))
}

// commandError explains a failed command in one line: its first "Error:" line,
// else the last line it printed, else the exit status.
func commandError(result shell.Result) error {
	if result.Err == nil {
		return nil
	}
	lines := strings.Split(strings.TrimSpace(result.Stderr), "\n")
	for _, line := range lines {
		if message, ok := strings.CutPrefix(strings.TrimSpace(line), "Error: "); ok {
			return errors.New(message)
		}
	}
	if last := strings.TrimSpace(lines[len(lines)-1]); last != "" {
		return errors.New(last)
	}
	return result.Err
}
