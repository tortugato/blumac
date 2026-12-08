package tui

import (
	"bytes"
	"context"
	"errors"
	"os/exec"
	"strings"

	tea "charm.land/bubbletea/v2"
)

// chooseFileScript asks the frontmost app (the terminal) to show the Finder file dialog and prints
// the chosen path. "activate" in osascript itself would also bring it to the front, but costs ~2 s.
const chooseFileScript = `tell application (path to frontmost application as text)
	POSIX path of (choose file with prompt "Choose a blumac backup" of type {"public.json"} default location (path to home folder))
end tell`

// fileChosenMsg carries the file picked in Finder; path is "" when the user cancelled.
type fileChosenMsg struct {
	path string
	err  error
}

// chooseFile shows the Finder file dialog without suspending the TUI.
func chooseFile(ctx context.Context) tea.Cmd {
	return func() tea.Msg {
		var stdout, stderr bytes.Buffer
		cmd := exec.CommandContext(ctx, "/usr/bin/osascript", "-e", chooseFileScript)
		cmd.Stdout, cmd.Stderr = &stdout, &stderr
		if err := cmd.Run(); err != nil {
			if strings.Contains(stderr.String(), "(-128)") { // user cancelled
				return fileChosenMsg{}
			}
			return fileChosenMsg{err: errors.New(firstLine(stderr.String(), err))}
		}
		return fileChosenMsg{path: strings.TrimSpace(stdout.String())}
	}
}

func firstLine(text string, fallback error) string {
	if line, _, _ := strings.Cut(strings.TrimSpace(text), "\n"); line != "" {
		return line
	}
	return fallback.Error()
}
