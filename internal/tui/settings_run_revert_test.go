package tui

import (
	"slices"
	"testing"
	"time"

	"github.com/tortugato/blumac/internal/settings"
	"github.com/tortugato/blumac/internal/undo"
)

// Settings without a record are only changed by "Turn off anyway", never by Revert.
func TestRevertDialogTurnOff(t *testing.T) {
	all := []string{"ssh", "guest", "dock"}
	tests := []struct {
		name        string
		selected    []string // setting IDs
		recorded    []string // setting IDs with an undo record
		wantQueue   []int    // what Revert (enter) changes
		wantTurnOff []int    // what Turn off anyway (f) changes
		wantKeys    []string // the dialog's buttons
	}{
		{"all recorded", all, all, []int{0, 1, 2}, nil, []string{"enter", "esc"}},
		{"one security setting without record", all, []string{"ssh", "dock"}, []int{0, 2}, []int{0, 1, 2}, []string{"enter", "f", "esc"}},
		{"no records: the tweak still reverts", all, nil, []int{2}, []int{0, 1, 2}, []string{"enter", "f", "esc"}},
		{"only security settings without record: enter does nothing", []string{"ssh", "guest"}, nil, nil, []int{0, 1}, []string{"f", "esc"}},
	}
	for _, test := range tests {
		journal := undo.NewJournal()
		for _, id := range test.recorded {
			journal.Record(undo.Entry{SettingID: id, RecordedAt: time.Now()})
		}
		s := settingsScreen{
			settings: []settings.Setting{
				{ID: "ssh", Tier: settings.TierRecommended},
				{ID: "guest", Tier: settings.TierRecommended},
				{ID: "dock", Tier: settings.TierTweak},
			},
			statuses:  []settings.Status{{State: settings.Applied}, {State: settings.Applied}, {State: settings.Applied}},
			engine:    settings.Engine{Undo: journal},
			selection: selection{preset: presetCustom, custom: map[string]bool{}},
		}
		for _, id := range test.selected {
			s.selection.custom[id] = true
		}
		s, _ = s.startChange(revertChange)
		d := s.dialog
		if d == nil {
			t.Errorf("%s: no dialog", test.name)
			continue
		}
		var keys []string
		for _, b := range d.buttons {
			keys = append(keys, b.key)
		}
		if !slices.Equal(d.queue, test.wantQueue) || !slices.Equal(d.turnOff, test.wantTurnOff) || !slices.Equal(keys, test.wantKeys) {
			t.Errorf("%s: queue %v, turn off %v, keys %v; want %v, %v, %v",
				test.name, d.queue, d.turnOff, keys, test.wantQueue, test.wantTurnOff, test.wantKeys)
		}
	}
}
