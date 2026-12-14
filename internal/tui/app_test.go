package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// typingTab is a tab that records the keys it gets.
type typingTab struct {
	typing, busy bool
	keys         *[]string
}

func (t typingTab) Init() tea.Cmd   { return nil }
func (t typingTab) Title() string   { return "test" }
func (t typingTab) Help() string    { return "" }
func (t typingTab) Busy() bool      { return t.busy }
func (t typingTab) Typing() bool    { return t.typing }
func (t typingTab) Message() string { return "" }
func (t typingTab) View() string    { return "" }
func (t typingTab) Update(msg tea.Msg) (screen, tea.Cmd) {
	if key, ok := msg.(tea.KeyPressMsg); ok {
		*t.keys = append(*t.keys, key.Text)
	}
	return t, nil
}

func keyPress(text string, code rune) tea.KeyPressMsg {
	return tea.KeyPressMsg{Code: code, Text: text}
}

// A password with q, tab or 1-3 must reach the field, not quit or switch tabs.
func TestTypingKeepsShortcutsAsText(t *testing.T) {
	var keys []string
	first := typingTab{typing: true, busy: true, keys: &keys}
	a := newApp(Options{}, []screen{first, typingTab{keys: new([]string)}})
	for _, key := range []tea.KeyPressMsg{keyPress("q", 'q'), keyPress("1", '1'), keyPress("2", '2'), keyPress("\t", tea.KeyTab)} {
		model, cmd := a.Update(key)
		a = model.(app)
		if cmd != nil {
			t.Errorf("key %q returned a command, want none (e.g. quit)", key.String())
		}
	}
	if a.active != 0 {
		t.Errorf("active tab = %d, want 0: a shortcut switched tabs while typing", a.active)
	}
	if want := []string{"q", "1", "2", "\t"}; len(keys) != len(want) {
		t.Errorf("tab got keys %q, want %q", keys, want)
	}

	// Without a field being edited, the shortcuts work again.
	first.typing, first.busy = false, false
	a = newApp(Options{}, []screen{first, typingTab{keys: new([]string)}})
	model, _ := a.Update(keyPress("2", '2'))
	if model.(app).active != 1 {
		t.Error("2 did not switch to the second tab while not typing")
	}
}

// The header names the macOS version and warns outside the tested range.
func TestMacOSLabel(t *testing.T) {
	tests := []struct {
		macOS    string
		warning  bool
		wantText string
	}{
		{"27.2.1", false, "macOS 27.2.1"},
		{"26.0", false, "macOS 26.0"},
		{"25.6", true, "untested"},
		{"28.0", true, "untested"},
		{"", false, ""},
	}
	for _, test := range tests {
		label := ansi.Strip(app{macOS: test.macOS}.macOSLabel())
		if !strings.Contains(label, test.wantText) || strings.Contains(label, "untested") != test.warning {
			t.Errorf("macOSLabel(%q) = %q, want %q (warning %v)", test.macOS, label, test.wantText, test.warning)
		}
	}
}
