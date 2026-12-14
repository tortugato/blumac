package fulldisk

import (
	"context"
	"errors"
	"testing"

	"github.com/tortugato/blumac/internal/shell"
)

func TestCurrentTerminal(t *testing.T) {
	tests := []struct {
		env, bundleID, name string
	}{
		{"com.apple.Terminal", "com.apple.Terminal", "Terminal"},
		{"net.kovidgoyal.kitty", "net.kovidgoyal.kitty", "kitty"},
		{"", "", "your terminal"},
		{"Terminal", "", "your terminal"},                     // not a bundle ID
		{"com.apple.Terminal; rm -rf ~", "", "your terminal"}, // never reaches tccutil
		{"-x.y", "", "your terminal"},                         // tccutil would read it as an option
	}
	for _, test := range tests {
		t.Setenv("__CFBundleIdentifier", test.env)
		terminal := CurrentTerminal()
		if terminal.BundleID != test.bundleID || terminal.Name() != test.name {
			t.Errorf("%q: got %q / %q, want %q / %q", test.env, terminal.BundleID, terminal.Name(), test.bundleID, test.name)
		}
	}
}

// TestRelease runs Release against a fake TCC: the access is gone only if the reset worked.
func TestRelease(t *testing.T) {
	tests := []struct {
		name         string
		bundleID     string
		before       bool  // access granted before Release
		resetErr     error // tccutil fails
		after        bool  // access still granted after the reset
		want         error
		resets       int
		keepsAMarker bool
	}{
		{"never granted", "com.apple.Terminal", false, nil, false, nil, 0, false},
		{"removed", "com.apple.Terminal", true, nil, false, nil, 1, false},
		{"tccutil fails", "com.apple.Terminal", true, errors.New("exit 1"), true, errors.New("exit 1"), 1, true},
		{"another app has it", "com.apple.Terminal", true, nil, true, ErrStillGranted, 1, true},
		{"unknown terminal", "", true, nil, true, ErrUnknownTerminal, 0, false},
	}
	realGranted, realReset, realInterval := granted, reset, settleInterval
	defer func() { granted, reset, settleInterval = realGranted, realReset, realInterval }()
	settleInterval = 0
	for _, test := range tests {
		t.Setenv("HOME", t.TempDir())
		have, resets := test.before, 0
		granted = func() bool { return have }
		reset = func(context.Context, string) shell.Result {
			resets++
			have = test.after
			return shell.Result{Err: test.resetErr}
		}
		terminal := Terminal{BundleID: test.bundleID}
		_ = terminal.Remember()
		err := terminal.Release(context.Background())
		if (err == nil) != (test.want == nil) || (err != nil && err.Error() != test.want.Error()) {
			t.Errorf("%s: got %v, want %v", test.name, err, test.want)
		}
		if _, marked := Remembered(); resets != test.resets || marked != test.keepsAMarker {
			t.Errorf("%s: %d resets, marker %v; want %d, %v", test.name, resets, marked, test.resets, test.keepsAMarker)
		}
	}
}

func TestRemembered(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	if _, ok := Remembered(); ok {
		t.Fatal("remembered a terminal without a marker")
	}
	if err := (Terminal{BundleID: "com.apple.Terminal"}).Remember(); err != nil {
		t.Fatal(err)
	}
	if terminal, ok := Remembered(); !ok || terminal.BundleID != "com.apple.Terminal" {
		t.Errorf("got %q, %v", terminal.BundleID, ok)
	}
	forget()
	if _, ok := Remembered(); ok {
		t.Error("still remembered after forget")
	}
}
