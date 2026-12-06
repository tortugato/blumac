package tui

import (
	"slices"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
)

func TestWrapBodyLine(t *testing.T) {
	tests := []struct {
		name  string
		line  string
		width int
		want  []string
	}{
		{"short item", bullet("FileVault"), 40, []string{bullet("FileVault")}},
		{"item continues under its text", bullet("Show the path bar: exit status 1"), 24,
			[]string{bullet("Show the path bar:"), "    exit status 1"}},
		{"plain text keeps its indent", "    and 3 more", 40, []string{"    and 3 more"}},
	}
	for _, test := range tests {
		got := wrapBodyLine(test.line, test.width)
		for i := range got {
			got[i] = strings.TrimRight(got[i], " ") // lipgloss pads up to the wrap width
		}
		if !slices.Equal(got, test.want) {
			t.Errorf("%s: wrapBodyLine = %q, want %q", test.name, got, test.want)
		}
		for _, line := range got {
			if lipgloss.Width(line) > test.width {
				t.Errorf("%s: %q is wider than %d", test.name, line, test.width)
			}
		}
	}
}
