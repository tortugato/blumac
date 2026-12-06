package tui

import (
	"os"
	"testing"
)

func TestShortenHome(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip("no home folder")
	}
	tests := []struct{ path, want string }{
		{home + "/blumac-backup.json", "~/blumac-backup.json"},
		{home + "/Documents/backup.json", "~/Documents/backup.json"},
		{home + "other/backup.json", home + "other/backup.json"}, // a sibling folder, not inside home
		{"/tmp/backup.json", "/tmp/backup.json"},
	}
	for _, test := range tests {
		if got := shortenHome(test.path); got != test.want {
			t.Errorf("shortenHome(%q) = %q, want %q", test.path, got, test.want)
		}
		if back, _ := expandHome(shortenHome(test.path)); back != test.path {
			t.Errorf("expandHome(shortenHome(%q)) = %q, want the path back", test.path, back)
		}
	}
}
