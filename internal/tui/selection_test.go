package tui

import (
	"slices"
	"testing"

	"github.com/tortugato/blumac/internal/settings"
)

var (
	recommended = settings.Setting{ID: "firewall", Tier: settings.TierRecommended}
	expert      = settings.Setting{ID: "stealth", Tier: settings.TierExpert}
	checkOnly   = settings.Setting{ID: "filevault", Tier: settings.TierCheckOnly}
	tweak       = settings.Setting{ID: "dock-autohide", Tier: settings.TierTweak}
	lowers      = settings.Setting{ID: "location", Tier: settings.TierExpert, SecurityImpact: settings.ImpactLowers}
)

func status(state settings.State) settings.Status { return settings.Status{State: state} }

func TestSelectionHas(t *testing.T) {
	custom := selection{preset: presetCustom, custom: map[string]bool{"firewall": true, "filevault": true}}
	tests := []struct {
		name      string
		selection selection
		setting   settings.Setting
		state     settings.State
		want      bool
	}{
		{"recommended picks recommended", selection{preset: presetRecommended}, recommended, settings.NotApplied, true},
		{"recommended skips applied", selection{preset: presetRecommended}, recommended, settings.Applied, false},
		{"recommended skips expert", selection{preset: presetRecommended}, expert, settings.NotApplied, false},
		{"expert picks recommended", selection{preset: presetExpert}, recommended, settings.NotApplied, true},
		{"expert picks expert", selection{preset: presetExpert}, expert, settings.NotApplied, true},
		{"expert skips unchecked", selection{preset: presetExpert}, expert, settings.Checking, false},
		{"expert skips lowers security", selection{preset: presetExpert}, lowers, settings.NotApplied, false},
		{"custom picks lowers security", selection{preset: presetCustom, custom: map[string]bool{"location": true}}, lowers, settings.NotApplied, true},
		{"recommended skips tweak", selection{preset: presetRecommended}, tweak, settings.NotApplied, false},
		{"expert skips tweak", selection{preset: presetExpert}, tweak, settings.NotApplied, false},
		{"all picks tweak", selection{preset: presetAll}, tweak, settings.NotApplied, true},
		{"all skips applied", selection{preset: presetAll}, tweak, settings.Applied, false},
		{"none picks nothing", selection{preset: presetNone}, recommended, settings.NotApplied, false},
		{"custom picks listed", custom, recommended, settings.Applied, true},
		{"custom skips unlisted", custom, expert, settings.NotApplied, false},
		{"never a check", custom, checkOnly, settings.NotApplied, false},
		{"never unsupported", selection{preset: presetRecommended}, recommended, settings.Unsupported, false},
	}
	for _, test := range tests {
		if got := test.selection.has(test.setting, status(test.state)); got != test.want {
			t.Errorf("%s: has = %v, want %v", test.name, got, test.want)
		}
	}
}

func TestSelectionNext(t *testing.T) {
	tests := []struct {
		tab        settingsTab
		from, want preset
	}{
		{securityTab, presetRecommended, presetExpert},
		{securityTab, presetExpert, presetNone},
		{securityTab, presetNone, presetRecommended},
		{securityTab, presetCustom, presetRecommended},
		{tweaksTab, presetNone, presetAll},
		{tweaksTab, presetAll, presetNone},
		{tweaksTab, presetCustom, presetNone},
	}
	for _, test := range tests {
		if got := (selection{preset: test.from}).next(test.tab.presets).preset; got != test.want {
			t.Errorf("%s: next after %v = %v, want %v", test.tab.title, test.from, got, test.want)
		}
	}
}

func TestTabSettings(t *testing.T) {
	catalog := []settings.Setting{recommended, tweak, checkOnly, expert}
	tests := []struct {
		tab  settingsTab
		want []string
	}{
		{securityTab, []string{"firewall", "filevault", "stealth"}},
		{tweaksTab, []string{"dock-autohide"}},
	}
	for _, test := range tests {
		var got []string
		for _, setting := range test.tab.settingsOf(catalog) {
			got = append(got, setting.ID)
		}
		if !slices.Equal(got, test.want) {
			t.Errorf("%s lists %v, want %v", test.tab.title, got, test.want)
		}
	}
}

func TestSelectionToggle(t *testing.T) {
	all := []settings.Setting{recommended, expert, checkOnly}
	statuses := []settings.Status{status(settings.NotApplied), status(settings.NotApplied), status(settings.NotApplied)}
	tests := []struct {
		name      string
		selection selection
		index     int
		want      map[string]bool
	}{
		{"adds to a preset as custom", selection{preset: presetRecommended}, 1, map[string]bool{"firewall": true, "stealth": true}},
		{"removes from a preset as custom", selection{preset: presetRecommended}, 0, map[string]bool{}},
		{"removes from custom", selection{preset: presetCustom, custom: map[string]bool{"stealth": true}}, 1, map[string]bool{}},
		{"ignores a check", selection{preset: presetNone}, 2, nil},
	}
	for _, test := range tests {
		got := test.selection.toggle(all, statuses, test.index)
		if test.want == nil {
			if got.preset != test.selection.preset {
				t.Errorf("%s: preset changed to %v", test.name, got.preset)
			}
			continue
		}
		if got.preset != presetCustom || !sameIDs(got.custom, test.want) {
			t.Errorf("%s: got %v %v, want custom %v", test.name, got.preset, got.custom, test.want)
		}
	}
}

func TestToggleKeepsOriginal(t *testing.T) {
	original := selection{preset: presetCustom, custom: map[string]bool{"firewall": true}}
	original.toggle([]settings.Setting{recommended}, []settings.Status{status(settings.NotApplied)}, 0)
	if !original.custom["firewall"] {
		t.Error("toggle changed the selection it was called on")
	}
}

func sameIDs(a, b map[string]bool) bool {
	if len(a) != len(b) {
		return false
	}
	for id := range a {
		if !b[id] {
			return false
		}
	}
	return true
}
