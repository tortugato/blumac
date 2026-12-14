package settings

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/tortugato/blumac/internal/shell"
	"github.com/tortugato/blumac/internal/undo"
)

// A security setting blumac never changed has no "before" to return to, so
// Revert must not run its script (which may turn on SSH, guest login, ...).
func TestRevertNeedsUndoRecordForSecuritySettings(t *testing.T) {
	tests := []struct {
		name      string
		tier      string
		hasRecord bool
		toDefault bool // RevertToDefault: the user chose "turn off anyway"
		wantRun   bool
	}{
		{"security setting changed by blumac", TierRecommended, true, false, true},
		{"security setting never changed by blumac", TierRecommended, false, false, false},
		{"expert setting never changed by blumac", TierExpert, false, false, false},
		{"tweak never changed by blumac", TierTweak, false, false, true},
		{"security setting turned off anyway", TierRecommended, false, true, true},
	}
	for _, test := range tests {
		marker := filepath.Join(t.TempDir(), "reverted")
		setting := Setting{
			ID:     "test-setting",
			Tier:   test.tier,
			Check:  Check{Command: "echo on", Match: Match{Type: MatchEquals, Value: "on"}},
			Revert: ": > '" + marker + "'",
		}
		journal := undo.NewJournal()
		if test.hasRecord {
			journal.Record(undo.Entry{SettingID: setting.ID, RecordedAt: time.Now(), Previous: "off"})
		}
		revert := Engine{Undo: journal}.Revert
		if test.toDefault {
			revert = Engine{Undo: journal}.RevertToDefault
		}
		_, _ = revert(context.Background(), setting)
		_, err := os.Stat(marker)
		if ran := err == nil; ran != test.wantRun {
			t.Errorf("%s: revert script ran = %v, want %v", test.name, ran, test.wantRun)
		}
	}
}

// absoluteCommand finds commands called by absolute path, which an empty PATH cannot block.
var absoluteCommand = regexp.MustCompile(`(^|[\s;|(])/(usr|bin|sbin)/`)

// A security check must fail closed: when none of its commands can run, it must
// not report the hardened state. With an empty PATH only shell builtins work.
func TestSecurityChecksFailClosedWithoutTools(t *testing.T) {
	emptyPath := "PATH=" + t.TempDir()
	for _, setting := range embeddedSettings(t) {
		if setting.Tier == TierTweak || absoluteCommand.MatchString(setting.Check.Command) {
			continue
		}
		output, err := exec.Command("/usr/bin/env", "-i", emptyPath, "/bin/sh", "-ec", shell.Helpers+setting.Check.Command).Output() // #nosec G204 -- commands come from the embedded catalog
		trimmed := strings.TrimSpace(string(output))
		if err == nil && setting.Check.Match.Matches(trimmed) {
			t.Errorf("%s: check passes with %q although no command could run", setting.ID, trimmed)
		}
	}
}

// Settings whose check accepts several "not applied" states, e.g. one of two
// keys off or a umask other than 077. Revert must restore the recorded state
// ($BLUMAC_PREVIOUS), not a fixed value that may be weaker than before.
var multiStateSettings = []string{
	"firewall-signed-apps-ask",
	"umask-private-files",
	"diagnostics-sharing-disable",
	"handoff-disable",
	"ds-store-network-usb-off",
	"wake-network-access-disable",
	"power-nap-disable",
	"sleep-network-off",
	"mail-protect-activity",
	"media-sharing-disable",
	"hot-corners-secure",
	"home-folder-private",
}

// usesRecord finds the recorded state in a script: directly or through a shell helper.
var usesRecord = regexp.MustCompile(`BLUMAC_PREVIOUS|previous_line|restore_pmset`)

func TestMultiStateRevertsRestorePreviousState(t *testing.T) {
	byID := map[string]Setting{}
	for _, setting := range embeddedSettings(t) {
		byID[setting.ID] = setting
	}
	for _, id := range multiStateSettings {
		setting, ok := byID[id]
		if !ok {
			t.Errorf("%s: not in the catalog", id)
			continue
		}
		if !usesRecord.MatchString(setting.Revert) {
			t.Errorf("%s: revert ignores the recorded state", id)
		}
	}
}
