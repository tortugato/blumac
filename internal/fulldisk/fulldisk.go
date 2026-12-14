// Package fulldisk checks and manages Full Disk Access of the terminal blumac runs in.
// Settings of sandboxed apps (Safari, Mail) live in their containers, which macOS
// opens only to apps with this access; blumac's commands get it from the terminal.
package fulldisk

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/tortugato/blumac/internal/shell"
)

// probe is a file that every Mac has and anyone may read, unless Full Disk Access
// is missing (the user's own TCC.db does not exist on 27).
const probe = "/Library/Application Support/com.apple.TCC/TCC.db"

// settingsURL opens System Settings › Privacy & Security › Full Disk Access.
const settingsURL = "x-apple.systempreferences:com.apple.settings.PrivacySecurity.extension?Privacy_AllFiles"

var (
	// ErrUnknownTerminal means blumac cannot tell which app to take the access from.
	ErrUnknownTerminal = errors.New("unknown terminal app")
	// ErrStillGranted means the access is still there after blumac took it away.
	ErrStillGranted = errors.New("the terminal still has Full Disk Access")
)

// A bundle ID starts with a letter or digit, so tccutil never reads it as an option.
var bundleIDPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9-]*(\.[A-Za-z0-9-]+)+$`)

// granted, reset and settleInterval are replaced in tests.
var (
	granted = Granted
	reset   = func(ctx context.Context, bundleID string) shell.Result {
		return shell.Exec(ctx, []string{"/usr/bin/env", "-i", "/usr/bin/tccutil", "reset", "SystemPolicyAllFiles", bundleID})
	}
	settleInterval = 200 * time.Millisecond
)

// settleTries bounds the wait for macOS to apply a reset (10 × 200 ms).
const settleTries = 10

// Granted reports whether blumac's commands can read files that Full Disk Access
// protects. A new process reads the probe: a running process keeps the answer it got
// first, also after the access is removed (seen on 27), and the commands run as new
// processes too.
func Granted() bool {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return shell.Exec(ctx, []string{"/usr/bin/env", "-i", "/usr/bin/head", "-c1", probe}).Err == nil
}

// Terminal is the app macOS grants the access to: the terminal blumac runs in.
type Terminal struct {
	BundleID string // e.g. "com.apple.Terminal"; empty if unknown
}

// CurrentTerminal reads the bundle ID that macOS passes to the apps it starts;
// it is missing e.g. over SSH.
func CurrentTerminal() Terminal {
	return terminal(os.Getenv("__CFBundleIdentifier"))
}

// terminal keeps only a valid bundle ID.
func terminal(id string) Terminal {
	if !bundleIDPattern.MatchString(id) {
		id = ""
	}
	return Terminal{BundleID: id}
}

// Name is the app name for dialogs: the last part of the bundle ID, e.g. "Terminal" or "kitty".
func (t Terminal) Name() string {
	if t.BundleID == "" {
		return "your terminal"
	}
	return t.BundleID[strings.LastIndex(t.BundleID, ".")+1:]
}

// OpenSettings opens Full Disk Access in System Settings.
func OpenSettings(ctx context.Context) error {
	return shell.Exec(ctx, []string{"/usr/bin/open", settingsURL}).Err
}

// Release takes away the access that blumac asked for, if it was granted, and checks
// that it is gone. Only then does blumac forget that it asked.
func (t Terminal) Release(ctx context.Context) error {
	if !granted() {
		forget()
		return nil
	}
	if t.BundleID == "" {
		return ErrUnknownTerminal
	}
	if result := reset(ctx, t.BundleID); result.Err != nil {
		if result.Stderr != "" {
			return errors.New(result.Stderr)
		}
		return result.Err
	}
	if !settled() { // e.g. macOS granted another app than the one blumac knows
		return ErrStillGranted
	}
	forget()
	return nil
}

// settled waits briefly until the reset applies and reports whether the access is gone.
func settled() bool {
	for range settleTries {
		if !granted() {
			return true
		}
		time.Sleep(settleInterval)
	}
	return !granted()
}

// markerFile notes that blumac asked for the access, so that a later blumac removes
// it even if this one was killed first. It holds only the terminal's bundle ID and
// lives in the user's Caches folder, which survives a restart.
func markerFile() (string, error) {
	dir, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "blumac", "full-disk-access"), nil
}

// Remember notes that blumac asks for the access for t.
func (t Terminal) Remember() error {
	if t.BundleID == "" {
		return ErrUnknownTerminal
	}
	path, err := markerFile()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(t.BundleID), 0o600)
}

// Remembered returns the terminal that an earlier blumac asked the access for and
// did not take it from yet.
func Remembered() (Terminal, bool) {
	path, err := markerFile()
	if err != nil {
		return Terminal{}, false
	}
	content, err := os.ReadFile(path) // #nosec G304 -- fixed path in the user's Caches
	if err != nil || len(content) > 255 {
		return Terminal{}, false
	}
	t := terminal(strings.TrimSpace(string(content)))
	return t, t.BundleID != ""
}

func forget() {
	if path, err := markerFile(); err == nil {
		_ = os.Remove(path)
	}
}
