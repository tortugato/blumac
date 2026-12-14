package tui

import (
	"slices"
	"testing"

	"github.com/tortugato/blumac/internal/settings"
)

func TestLackingPermissions(t *testing.T) {
	screen := settingsScreen{
		engine: settings.Engine{Checker: settings.Checker{MacOS: "27.2"}},
		settings: []settings.Setting{
			{ID: "plain"},
			{ID: "admin-check", Check: settings.Check{RequiresAdmin: true}},
			{ID: "admin-change", RequiresAdmin: true}, // only its change needs admin, not its check
			{ID: "container", RequiresFullDiskAccess: true},
			{ID: "old-container", RequiresFullDiskAccess: true, MacOS: &settings.VersionRange{Max: "26"}},
		},
	}
	tests := []struct {
		name          string
		have          permissionsCheckedMsg
		admin, access []int
	}{
		{"none", permissionsCheckedMsg{}, []int{1}, []int{3}},
		{"admin only", permissionsCheckedMsg{admin: true}, nil, []int{3}},
		{"access only", permissionsCheckedMsg{access: true}, []int{1}, nil},
		{"both", permissionsCheckedMsg{admin: true, access: true}, nil, nil},
	}
	for _, test := range tests {
		admin, access := screen.lacking(test.have)
		if !slices.Equal(admin, test.admin) || !slices.Equal(access, test.access) {
			t.Errorf("%s: got admin %v, access %v; want %v, %v", test.name, admin, access, test.admin, test.access)
		}
	}
}
