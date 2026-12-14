package tui

import (
	"slices"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/tortugato/blumac/internal/fulldisk"
)

// accessRun is the request for Full Disk Access during a run whose settings live in app containers.
type accessRun struct {
	terminal fulldisk.Terminal
	waiting  bool // System Settings is open and blumac waits for the access
}

// accessPollMsg says whether the access works now.
type accessPollMsg struct{ granted bool }

const accessPollInterval = time.Second

func (s settingsScreen) needsFullDiskAccess(queue []int) bool {
	for _, i := range queue {
		if s.settings[i].RequiresFullDiskAccess {
			return true
		}
	}
	return false
}

// requestAccess goes on if the terminal has Full Disk Access, else asks to turn it on.
func (s settingsScreen) requestAccess() (settingsScreen, tea.Cmd) {
	if fulldisk.Granted() {
		return s.startChanges()
	}
	s.run.access = &accessRun{terminal: fulldisk.CurrentTerminal()}
	s.dialog = accessDialog(*s.run.access)
	return s, nil
}

// accessDialog asks for the access in three steps; while waiting, it says so.
func accessDialog(access accessRun) *dialog {
	name := access.terminal.Name()
	d := &dialog{kind: accessDialogKind, title: "Full Disk Access for " + name, body: []string{
		"Safari and Mail settings need Full Disk Access. blumac removes it again when you quit.",
		"",
		"1. Press enter: System Settings opens Full Disk Access.",
		"2. Turn on " + name + ".",
		"3. When asked to quit and reopen, click " + noticeStyle.Bold(true).Render("Later") + ".",
	}}
	if !access.waiting {
		d.buttons = dialogButtons(button{label: "Open System Settings", key: "enter"}, button{label: "Cancel", key: "esc"})
		return d
	}
	d.body = append(d.body, "", noticeStyle.Render("Waiting for Full Disk Access…"))
	d.buttons = dialogButtons(button{label: "Open again", key: "o"}, button{label: "Cancel", key: "esc"})
	return d
}

// accessDialogAction opens System Settings and waits for the access; esc ends the run unchanged.
func (s settingsScreen) accessDialogAction(key string) (screen, tea.Cmd) {
	waiting := s.run.access.waiting
	switch {
	case key == "esc":
		s.dialog = nil
		if s.run.change == checkChange {
			return s.abortRun("No Full Disk Access: these checks stay unknown.")
		}
		return s.abortRun("No Full Disk Access: nothing was changed.")
	case key == "enter" && !waiting:
		s.permissions.askAccess(s.run.access.terminal)
		s.run.access.waiting = true
		s.dialog = accessDialog(*s.run.access)
		return s, tea.Batch(s.openAccessSettings(), s.pollAccess())
	case key == "o" && waiting:
		return s, s.openAccessSettings()
	}
	return s, nil
}

func (s settingsScreen) openAccessSettings() tea.Cmd {
	ctx := s.session
	return func() tea.Msg {
		_ = fulldisk.OpenSettings(ctx) // the dialog says where to go, also if this fails
		return nil
	}
}

// pollAccess tests the access again after a second.
func (s settingsScreen) pollAccess() tea.Cmd {
	ctx := s.session
	return s.owned(func() tea.Msg {
		select {
		case <-ctx.Done():
		case <-time.After(accessPollInterval):
		}
		return accessPollMsg{granted: fulldisk.Granted()}
	})
}

// accessPolled goes on once the access works and checks the other settings that need it.
// A cancelled run stops polling; blumac still removes the access if it comes later.
func (s settingsScreen) accessPolled(msg accessPollMsg) (screen, tea.Cmd) {
	if s.run == nil || s.dialog == nil || s.dialog.kind != accessDialogKind {
		return s, nil
	}
	if !msg.granted {
		return s, s.pollAccess()
	}
	s.dialog, s.run.access.waiting = nil, false
	recheck := s.recheck(func(i int) bool {
		return s.settings[i].RequiresFullDiskAccess && !slices.Contains(s.run.queue, i)
	})
	updated, cmd := s.startChanges()
	return updated, tea.Batch(cmd, recheck)
}
