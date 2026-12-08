package tui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
)

// textField is a one-line input, e.g. for a file path.
type textField struct {
	value   string
	editing bool
	masked  bool // a password: shown as dots
}

// update edits the value: typed and pasted text is added, backspace removes
// the last character, ctrl+u clears the field.
func (f textField) update(msg tea.Msg) textField {
	switch msg := msg.(type) {
	case tea.PasteMsg:
		f.value += msg.Content
	case tea.KeyPressMsg:
		switch msg.String() {
		case "backspace":
			if runes := []rune(f.value); len(runes) > 0 {
				f.value = string(runes[:len(runes)-1])
			}
		case "ctrl+u":
			f.value = ""
		default:
			f.value += msg.Text
		}
	}
	return f
}

// view shows the value, with a cursor while editing.
func (f textField) view() string {
	value := f.value
	if f.masked {
		value = strings.Repeat("•", len([]rune(value)))
	}
	if f.editing {
		return value + cursorStyle.Render("▏")
	}
	return value
}
