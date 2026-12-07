package pty

import "testing"

func TestPlain(t *testing.T) {
	tests := []struct{ name, text, want string }{
		{"plain text", "==> Installing lulu", "==> Installing lulu"},
		{"colour", "\x1b[1;32mok\x1b[0m", "ok"},
		{"hyperlink", "\x1b]8;;https://evil.example\x1b\\click\x1b]8;;\x1b\\", "click"},
		{"window title", "\x1b]0;owned\x07text", "text"},
		{"device control", "\x1bPq#0;2;0;0;0\x1b\\after", "after"},
		{"cursor movement", "a\x1b[2Ab", "ab"},
		{"bell and backspace", "a\x07\x08b", "ab"},
		{"C1 control", "a\u009bb", "ab"},
		{"keeps newline and tab", "a\n\tb", "a\n\tb"},
		{"keeps unicode", "Grüße ✓", "Grüße ✓"},
	}
	for _, test := range tests {
		if got := Plain(test.text); got != test.want {
			t.Errorf("%s: Plain(%q) = %q, want %q", test.name, test.text, got, test.want)
		}
	}
}
