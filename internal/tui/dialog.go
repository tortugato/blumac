package tui

import (
	"strings"

	"charm.land/lipgloss/v2"
)

const (
	maxDialogWidth = 84
	dialogChrome   = 2 // border and padding on the left of the dialog content
)

// dialogKind says what a dialog asks for, and so what its keys do.
type dialogKind int

const (
	confirmApplyDialog dialogKind = iota
	confirmRevertDialog
	restoreDialog
	summaryDialog
	confirmInstallDialog
	confirmUninstallDialog
	leftoversDialog
	getHomebrewDialog
	passwordDialog
	accessDialogKind      // asks to turn on Full Disk Access before a run
	permissionsDialogKind // asks at the start for the permissions that checks need
)

// dialog is a box in place of the list that asks the user before changes and reports after them.
type dialog struct {
	kind    dialogKind
	title   string
	body    []string   // lines above the field
	field   *textField // a file path, or nil
	label   string     // label of the field
	buttons []button
	queue   []int // the settings or apps the dialog is about
	turnOff []int // revert dialog: the settings "Turn off anyway" changes, also those without a record
}

// lines renders the dialog content (without its box) for the given width.
// editing reports whether d is open with a field being edited.
func (d *dialog) editing() bool {
	return d != nil && d.field != nil && d.field.editing
}

func (d dialog) lines(width int) []string {
	lines := []string{cursorStyle.Render(d.title), ""}
	for _, line := range d.body {
		lines = append(lines, wrapBodyLine(line, width)...)
	}
	if d.field != nil {
		lines = append(lines, "", groupStyle.Render(d.label)+"  "+d.field.view()+"  "+d.fieldHint())
	}
	return append(append(lines, ""), strings.Split(renderButtons(d.buttons), "\n")...)
}

// wrapBodyLine wraps one line of a dialog without trimming, so indented lines keep
// their indent; a list item continues under its text, not under the bullet.
func wrapBodyLine(line string, width int) []string {
	text, isItem := strings.CutPrefix(line, bulletMark)
	if !isItem {
		return strings.Split(lipgloss.NewStyle().Width(width).Render(line), "\n")
	}
	indent := lipgloss.Width(bulletMark)
	wrapped := strings.Split(lipgloss.NewStyle().Width(max(width-indent, 1)).Render(text), "\n")
	for i := range wrapped {
		prefix := strings.Repeat(" ", indent)
		if i == 0 {
			prefix = bulletMark
		}
		wrapped[i] = prefix + wrapped[i]
	}
	return wrapped
}

// fieldHint says how to edit the field; the restore dialog edits it from the start.
func (d dialog) fieldHint() string {
	switch {
	case d.kind == restoreDialog || d.kind == passwordDialog:
		return ""
	case d.field.editing:
		return renderHelp("enter done")
	}
	return renderHelp("e edit")
}

// view draws the dialog as a rounded box.
func (d dialog) view(width int) string {
	width = min(width, maxDialogWidth)
	return cardStyle.Width(width).Render(strings.Join(d.lines(width-2*dialogChrome), "\n"))
}

// buttonAt returns the key of the dialog button at (x, y), relative to the dialog's top left corner.
func (d dialog) buttonAt(x, y, width int) string {
	width = min(width, maxDialogWidth)
	top := 1 + len(d.lines(width-2*dialogChrome)) - buttonHeight // below the top border
	if y < top || y >= top+buttonHeight {
		return ""
	}
	return buttonAt(d.buttons, x-dialogChrome)
}

// dialogButtons sizes buttons to their own labels.
func dialogButtons(buttons ...button) []button {
	for i := range buttons {
		buttons[i].width = lipgloss.Width(buttonText(buttons[i].label, buttons[i].key))
		buttons[i].enabled = true
	}
	return buttons
}
