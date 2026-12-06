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
)

// dialog is a box in place of the list that asks the user before changes and reports after them.
type dialog struct {
	kind    dialogKind
	title   string
	body    []string   // lines above the field
	field   *textField // a file path, or nil
	label   string     // label of the field
	buttons []button
	queue   []int // the settings the dialog is about
}

// lines renders the dialog content (without its box) for the given width.
func (d dialog) lines(width int) []string {
	lines := []string{cursorStyle.Render(d.title), ""}
	for _, line := range d.body {
		// Wrap without trimming, so indented lines keep their indent.
		lines = append(lines, strings.Split(lipgloss.NewStyle().Width(width).Render(line), "\n")...)
	}
	if d.field != nil {
		lines = append(lines, "", groupStyle.Render(d.label)+"  "+d.field.view()+"  "+d.fieldHint())
	}
	return append(append(lines, ""), strings.Split(renderButtons(d.buttons), "\n")...)
}

// fieldHint says how to edit the field; the restore dialog edits it from the start.
func (d dialog) fieldHint() string {
	switch {
	case d.kind == restoreDialog:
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
