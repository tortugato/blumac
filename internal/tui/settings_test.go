package tui

import (
	"slices"
	"testing"

	"github.com/tortugato/blumac/internal/settings"
)

func TestListOrder(t *testing.T) {
	catalog := []settings.Setting{
		{ID: "stealth", Group: "Firewall", Tier: settings.TierExpert},
		{ID: "firewall", Group: "Firewall", Tier: settings.TierRecommended},
		{ID: "lockdown", Group: "System protection", Tier: settings.TierCheckOnly, Optional: true},
		{ID: "siri", Group: "Privacy", Tier: settings.TierRecommended},
		{ID: "filevault", Group: "System protection", Tier: settings.TierCheckOnly},
		{ID: "logging", Group: "Firewall", Tier: settings.TierRecommended},
	}
	// Checks first (optional ones last), then the groups in catalog order, expert settings at the end of each.
	want := []string{"filevault", "lockdown", "firewall", "logging", "stealth", "siri"}
	sorted := listOrder(catalog)
	got := make([]string, len(sorted))
	for i, setting := range sorted {
		got[i] = setting.ID
	}
	if !slices.Equal(got, want) {
		t.Errorf("listOrder = %v, want %v", got, want)
	}
	if first := firstChangeable(sorted); sorted[first].ID != "firewall" {
		t.Errorf("cursor starts on %q, want firewall", sorted[first].ID)
	}
}
