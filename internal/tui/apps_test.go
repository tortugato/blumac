package tui

import (
	"slices"
	"testing"

	"github.com/tortugato/blumac/internal/apps"
)

// testAppsScreen lists four apps: a recommended one, a plain one, one installed
// without Homebrew and an installed one, with the cursor on the first.
func testAppsScreen(preset preset) appsScreen {
	return appsScreen{
		apps: []apps.App{
			{ID: "lulu", Recommended: true},
			{ID: "vlc"},
			{ID: "bitwarden", Recommended: true},
			{ID: "firefox", Recommended: true},
		},
		statuses: []apps.Status{
			{State: apps.NotInstalled},
			{State: apps.NotInstalled},
			{State: apps.InstalledOutside},
			{State: apps.Installed},
		},
		selection: selection{preset: preset},
		hasBrew:   true,
	}
}

func selectedApps(s appsScreen) []string {
	var ids []string
	for i, app := range s.apps {
		if s.selected(i) {
			ids = append(ids, app.ID)
		}
	}
	return ids
}

func TestAppsSelection(t *testing.T) {
	tests := []struct {
		name   string
		screen appsScreen
		want   []string
	}{
		{"none selects nothing", testAppsScreen(presetNone), nil},
		// Bitwarden is installed outside Homebrew, Firefox is installed already.
		{"recommended picks what is missing", testAppsScreen(presetRecommended), []string{"lulu"}},
		{"toggle adds to the preset", testAppsScreen(presetRecommended).toggle(1), []string{"lulu", "vlc"}},
		{"toggle removes from the preset", testAppsScreen(presetRecommended).toggle(0), nil},
		{"installed outside cannot be selected", testAppsScreen(presetNone).toggle(2), nil},
		{"installed can be selected for uninstall", testAppsScreen(presetNone).toggle(3), []string{"firefox"}},
	}
	for _, test := range tests {
		if got := selectedApps(test.screen); !slices.Equal(got, test.want) {
			t.Errorf("%s: selected %v, want %v", test.name, got, test.want)
		}
	}
	if s := testAppsScreen(presetRecommended).toggle(1); s.selection.preset != presetCustom {
		t.Errorf("toggle left the preset at %v, want custom", s.selection.preset)
	}
}

func TestAppsActionQueue(t *testing.T) {
	mixed := testAppsScreen(presetNone).toggle(0).toggle(3) // lulu (not installed), firefox (installed)
	cursorOnly := testAppsScreen(presetNone)
	cursorOnly.cursor = 1
	outside := testAppsScreen(presetNone)
	outside.cursor = 2
	tests := []struct {
		name   string
		screen appsScreen
		action appAction
		want   []int
	}{
		{"install skips installed", mixed, installApps, []int{0}},
		{"uninstall skips not installed", mixed, uninstallApps, []int{3}},
		{"nothing selected: the app under the cursor", cursorOnly, installApps, []int{1}},
		{"nothing to uninstall under the cursor", cursorOnly, uninstallApps, nil},
		{"installed outside Homebrew is left alone", outside, uninstallApps, nil},
	}
	for _, test := range tests {
		if got := test.screen.actionQueue(test.action); !slices.Equal(got, test.want) {
			t.Errorf("%s: queue %v, want %v", test.name, got, test.want)
		}
	}
}

func TestAppsNeedsAdmin(t *testing.T) {
	s := testAppsScreen(presetNone)
	s.statuses[0].InstallAdmin = true
	s.statuses[3].RemoveAdmin = true
	tests := []struct {
		action appAction
		queue  []int
		want   bool
	}{
		{installApps, []int{0}, true},
		{installApps, []int{1}, false},
		{uninstallApps, []int{3}, true},
		{uninstallApps, []int{0}, false}, // admin to install, not to remove
	}
	for _, test := range tests {
		if got := s.needsAdmin(test.action, test.queue); got != test.want {
			t.Errorf("needsAdmin(%v, %v) = %v, want %v", test.action, test.queue, got, test.want)
		}
	}
}

func TestAdminFirst(t *testing.T) {
	s := testAppsScreen(presetNone)
	s.statuses[1].InstallAdmin = true
	s.statuses[3].RemoveAdmin = true
	tests := []struct {
		action    appAction
		queue     []int
		want      []int
		wantAdmin int
	}{
		{installApps, []int{0, 1}, []int{1, 0}, 1},
		{installApps, []int{0}, []int{0}, 0},
		{uninstallApps, []int{3}, []int{3}, 1},
		{uninstallApps, []int{1, 3}, []int{3, 1}, 1}, // vlc needs admin to install, not to remove
	}
	for _, test := range tests {
		got, admin := s.adminFirst(test.action, test.queue)
		if !slices.Equal(got, test.want) || admin != test.wantAdmin {
			t.Errorf("adminFirst(%v, %v) = %v, %d; want %v, %d", test.action, test.queue, got, admin, test.want, test.wantAdmin)
		}
	}
}
