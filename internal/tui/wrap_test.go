package tui

import (
	"slices"
	"testing"
)

func TestWrapCommand(t *testing.T) {
	tests := []struct {
		name  string
		line  string
		width int
		want  []string
	}{
		{"fits", "defaults read x", 20, []string{"defaults read x"}},
		{"wraps at a space", "defaults read com.apple.x key", 20,
			[]string{"defaults read", "  ↪ com.apple.x key"}},
		{"operator moves with its command", "defaults read a.b c || echo 0", 23,
			[]string{"defaults read a.b c", "  ↪ || echo 0"}},
		{"one long word stays", "com.apple.very.long.domain", 10, []string{"com.apple.very.long.domain"}},
		{"keeps the indent", "    sudo fdesetup status --extended", 24,
			[]string{"    sudo fdesetup status", "  ↪ --extended"}},
	}
	for _, test := range tests {
		if got := wrapCommand(test.line, test.width); !slices.Equal(got, test.want) {
			t.Errorf("%s: wrapCommand = %q, want %q", test.name, got, test.want)
		}
	}
}

func TestShortURL(t *testing.T) {
	url := "https://support.apple.com/guide/mac-help/turn-on-filevault/mac"
	tests := []struct {
		name  string
		url   string
		width int
		want  string
	}{
		{"drops the scheme", url, 80, "support.apple.com/guide/mac-help/turn-on-filevault/mac"},
		{"shortens the middle", url, 40, "support.apple.com/guide/mac-help/…/mac"},
		{"keeps at least the host", url, 10, "support.apple.com/…/mac"},
		{"short path stays", "http://example.com/a-very-long-page-name", 10, "example.com/a-very-long-page-name"},
	}
	for _, test := range tests {
		if got := shortURL(test.url, test.width); got != test.want {
			t.Errorf("%s: shortURL = %q, want %q", test.name, got, test.want)
		}
	}
}
