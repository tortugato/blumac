package apps

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/tortugato/blumac/internal/shell"
)

func TestLeftovers(t *testing.T) {
	library := t.TempDir()
	entries := []string{
		"Application Support/Signal",      // app name
		"Caches/signal",                   // app name, other case
		"Application Support/Signal Beta", // another app's name
		"Preferences/org.whispersystems.signal-desktop.plist",
		"Preferences/ByHost/org.whispersystems.signal-desktop.ShipIt.AAE5.plist", // starts with the bundle ID
		"Group Containers/U68MSDN6DR.org.whispersystems.signal-desktop",          // ends with the bundle ID
		"Preferences/org.whispersystems.signal-desktop.beta.plist",               // bundle ID of another app
		"Preferences/org.whispersystems.signal-desktopx.plist",                   // only shares the start
		"Caches/com.example.other",
		"Documents/Signal", // not a leftover folder
	}
	for _, entry := range entries {
		if err := os.MkdirAll(filepath.Join(library, entry), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	bundle := AppBundle{ID: "org.whispersystems.signal-desktop", Name: "Signal"}
	isApp := func(bundleID string) bool { return bundleID == "org.whispersystems.signal-desktop.beta" }
	var got []string
	for _, path := range Leftovers(library, bundle, isApp) {
		rel, _ := filepath.Rel(library, path)
		got = append(got, rel)
	}
	want := []string{
		"Application Support/Signal",
		"Caches/signal",
		"Group Containers/U68MSDN6DR.org.whispersystems.signal-desktop",
		"Preferences/org.whispersystems.signal-desktop.plist",
		"Preferences/ByHost/org.whispersystems.signal-desktop.ShipIt.AAE5.plist",
	}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("Leftovers =\n%q\nwant\n%q", got, want)
	}
}

func TestOwns(t *testing.T) {
	tests := []struct {
		bundle AppBundle
		name   string
		want   bool
	}{
		{AppBundle{ID: "org.mozilla.firefox", Name: "Firefox"}, "org.mozilla.firefox", true},
		{AppBundle{ID: "org.mozilla.firefox", Name: "Firefox"}, "Firefox", true},
		{AppBundle{ID: "org.mozilla.firefox", Name: "Firefox"}, "org.mozilla", false},
		{AppBundle{ID: "org.mozilla.firefox", Name: "Firefox"}, "Firefox Developer Edition", false},
		{AppBundle{ID: "", Name: "Zed"}, "zed", true},
		{AppBundle{ID: "", Name: "Zed"}, "", false},
		{AppBundle{}, "anything", false},
	}
	for _, test := range tests {
		if got := test.bundle.owns(test.name); got != test.want {
			t.Errorf("%+v.owns(%q) = %v, want %v", test.bundle, test.name, got, test.want)
		}
	}
}

func TestCommandError(t *testing.T) {
	failed := errors.New("exit status 1")
	tests := []struct {
		result shell.Result
		want   string
	}{
		{shell.Result{}, ""},
		{shell.Result{Stderr: "Warning: x\nError: Cask 'y' is unavailable", Err: failed}, "Cask 'y' is unavailable"},
		{shell.Result{Stderr: "Error: Failure while executing; `sudo …` exited with 1. Here's the output:\nsudo: no askpass program\n\n", Err: failed},
			"Failure while executing; `sudo …` exited with 1. Here's the output: sudo: no askpass program"},
		{shell.Result{Stderr: "first\nlast line\n", Err: failed}, "last line"},
		{shell.Result{Err: failed}, "exit status 1"},
	}
	for _, test := range tests {
		got := ""
		if err := commandError(test.result); err != nil {
			got = err.Error()
		}
		if got != test.want {
			t.Errorf("commandError(%q) = %q, want %q", test.result.Stderr, got, test.want)
		}
	}
}

func TestCheckInstaller(t *testing.T) {
	if err := checkInstaller([]byte("#!/bin/bash\necho changed")); err == nil {
		t.Error("checkInstaller accepted a script that does not match the pinned SHA-256")
	}
}

func TestZapBlocked(t *testing.T) {
	tests := []struct {
		err  error
		want bool
	}{
		{nil, false},
		{errors.New("Unable to remove some files. Please enable Full Disk Access for your terminal under System Settings"), true},
		{errors.New("Cask 'zoom' is not installed."), false},
	}
	for _, test := range tests {
		if got := ZapBlocked(test.err); got != test.want {
			t.Errorf("ZapBlocked(%v) = %v, want %v", test.err, got, test.want)
		}
	}
	args := []string{"uninstall", "--zap", "--cask", "zoom"}
	if got := WithoutZap(args); !slices.Equal(got, []string{"uninstall", "--cask", "zoom"}) || len(args) != 4 {
		t.Errorf("WithoutZap = %v (args now %v)", got, args)
	}
}
