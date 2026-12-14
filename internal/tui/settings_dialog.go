package tui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
)

// dialogKey handles a key while a dialog is open: text goes to a field being edited,
// everything else is an action.
func (s settingsScreen) dialogKey(msg tea.KeyPressMsg) (screen, tea.Cmd) {
	key := msg.String()
	if s.editing() && key != "enter" && key != "esc" && key != browseKey {
		return s.dialogInput(msg), nil
	}
	return s.dialogAction(key)
}

// dialogClick handles a click on a dialog button (x, y relative to the tab content).
func (s settingsScreen) dialogClick(click tea.Mouse) (screen, tea.Cmd) {
	if click.Button != tea.MouseLeft {
		return s, nil
	}
	if key := s.dialog.buttonAt(click.X, click.Y-contentTop, s.width); key != "" {
		return s.dialogAction(key)
	}
	return s, nil
}

// dialogInput passes typed or pasted text to the field being edited.
func (s settingsScreen) dialogInput(msg tea.Msg) settingsScreen {
	if s.editing() {
		field := s.dialog.field.update(msg)
		s.dialog = s.dialog.withField(field)
	}
	return s
}

func (s settingsScreen) editing() bool { return s.dialog.editing() }

// Typing reports whether a dialog field is being edited, so app-wide shortcuts stay text.
func (s settingsScreen) Typing() bool { return s.editing() }

// dialogAction runs what a dialog key or button does.
func (s settingsScreen) dialogAction(key string) (screen, tea.Cmd) {
	d := s.dialog
	switch d.kind {
	case confirmApplyDialog:
		return s.applyDialogAction(key)
	case confirmRevertDialog:
		switch {
		case key == "enter" && len(d.queue) > 0:
			return s.beginRun(revertChange, d.queue, "")
		case key == "f" && len(d.turnOff) > 0:
			return s.beginRun(turnOffChange, d.turnOff, "")
		}
	case restoreDialog:
		switch key {
		case "enter":
			return s.restoreBackup(d.field.value), nil
		case browseKey:
			return s, s.owned(chooseFile(s.session))
		}
	case summaryDialog:
		if key != "enter" && key != "esc" {
			return s, nil
		}
	case passwordDialog:
		if key == "enter" || key == "esc" {
			return s.answerPassword(key)
		}
		return s, nil
	case accessDialogKind:
		return s.accessDialogAction(key)
	case permissionsDialogKind:
		return s.permissionsDialogAction(key)
	}
	if key == "esc" || d.kind == summaryDialog {
		s.dialog = nil
	}
	return s, nil
}

// applyDialogAction: enter saves the backup and applies, n applies without one,
// e edits the path (enter or esc ends editing), esc cancels.
func (s settingsScreen) applyDialogAction(key string) (screen, tea.Cmd) {
	d := s.dialog
	switch {
	case s.editing() && (key == "enter" || key == "esc"):
		s.dialog = d.withField(textField{value: d.field.value})
	case key == "e" && d.field != nil:
		s.dialog = d.withField(textField{value: d.field.value, editing: true})
	case key == "n" && d.field != nil:
		return s.beginRun(applyChange, d.queue, "")
	case key == "enter" && d.field == nil: // dry run: nothing to back up
		return s.beginRun(applyChange, d.queue, "")
	case key == "enter" && strings.TrimSpace(d.field.value) == "":
		s.notice = "Enter a file for the backup, or choose Apply without backup."
	case key == "enter":
		return s.beginRun(applyChange, d.queue, strings.TrimSpace(d.field.value))
	case key == "esc":
		s.dialog = nil
	}
	return s, nil
}

// fileChosen puts the file picked in Finder into the path field, for Load to confirm;
// a cancelled picker leaves the dialog as it was.
func (s settingsScreen) fileChosen(msg fileChosenMsg) settingsScreen {
	switch {
	case s.dialog == nil || s.dialog.kind != restoreDialog:
		return s
	case msg.err != nil:
		s.notice = "Could not open the file picker: " + msg.err.Error()
		return s
	case msg.path == "":
		return s
	}
	s.dialog = s.dialog.withField(textField{value: shortenHome(msg.path), editing: true})
	return s
}

// withField returns a copy of the dialog with a new field value.
func (d *dialog) withField(field textField) *dialog {
	updated := *d
	updated.field = &field
	return &updated
}
