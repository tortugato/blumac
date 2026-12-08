package settings

import (
	"strings"
	"testing"
)

func TestDisplayTitle(t *testing.T) {
	check := Setting{Title: "FileVault is on", TitleNotMet: "FileVault is off"}
	tests := []struct {
		name    string
		setting Setting
		state   State
		want    string
	}{
		{"check met", check, Applied, "FileVault is on"},
		{"check not met", check, NotApplied, "FileVault is off"},
		{"check still running", check, Checking, "FileVault is on"},
		{"check unsupported", check, Unsupported, "FileVault is on"},
		{"setting not applied", Setting{Title: "Enable Application Firewall"}, NotApplied, "Enable Application Firewall"},
	}
	for _, test := range tests {
		if got := test.setting.DisplayTitle(test.state); got != test.want {
			t.Errorf("%s: DisplayTitle = %q, want %q", test.name, got, test.want)
		}
	}
}

func TestRequired(t *testing.T) {
	tests := []struct {
		setting Setting
		want    bool
	}{
		{Setting{Tier: TierRecommended}, true},
		{Setting{Tier: TierCheckOnly}, true},
		{Setting{Tier: TierCheckOnly, Optional: true}, false},
		{Setting{Tier: TierExpert}, false},
		{Setting{Tier: TierTweak}, false},
	}
	for _, test := range tests {
		if got := test.setting.Required(); got != test.want {
			t.Errorf("Required(tier %s, optional %v) = %v, want %v", test.setting.Tier, test.setting.Optional, got, test.want)
		}
	}
}

func TestValidateTitleNotMet(t *testing.T) {
	tests := []struct {
		name    string
		change  func(*Setting)
		problem string // "" means valid
	}{
		{"check with both titles", func(*Setting) {}, ""},
		{"check without title_not_met", func(s *Setting) { s.TitleNotMet = "" }, "title_not_met"},
		{"setting with title_not_met", func(s *Setting) {
			s.Tier, s.Apply, s.Revert = TierRecommended, "apply", "revert"
		}, "title_not_met is only for check-only"},
		{"setting without title_not_met", func(s *Setting) {
			s.Tier, s.Apply, s.Revert, s.TitleNotMet = TierRecommended, "apply", "revert", ""
		}, ""},
	}
	for _, test := range tests {
		setting := validCheck()
		test.change(&setting)
		err := Validate([]Setting{setting})
		switch {
		case test.problem == "" && err != nil:
			t.Errorf("%s: unexpected error %v", test.name, err)
		case test.problem != "" && (err == nil || !strings.Contains(err.Error(), test.problem)):
			t.Errorf("%s: error %v, want one about %q", test.name, err, test.problem)
		}
	}
}

func validCheck() Setting {
	return Setting{
		ID:             "filevault",
		Title:          "FileVault is on",
		TitleNotMet:    "FileVault is off",
		Description:    "Encrypts the disk.",
		Group:          "System protection",
		Domain:         "security",
		Tier:           TierCheckOnly,
		SecurityImpact: "raises",
		Check:          Check{Command: "fdesetup status", Match: Match{Type: MatchContains, Value: "On"}},
		References:     []string{"https://support.apple.com/guide/mac-help/mh11785/mac"},
	}
}

func TestValidateLowers(t *testing.T) {
	tests := []struct {
		name    string
		change  func(*Setting)
		problem string // "" means valid
	}{
		{"expert with a warning", func(s *Setting) { s.Tier, s.Warning = TierExpert, "Find My Mac stops working." }, ""},
		{"expert without a warning", func(s *Setting) { s.Tier = TierExpert }, "warning"},
		{"recommended", func(s *Setting) { s.Tier, s.Warning = TierRecommended, "Find My Mac stops working." }, "only allowed for expert"},
	}
	for _, test := range tests {
		setting := validCheck()
		setting.SecurityImpact, setting.Apply, setting.Revert, setting.TitleNotMet = ImpactLowers, "apply", "revert", ""
		test.change(&setting)
		err := Validate([]Setting{setting})
		switch {
		case test.problem == "" && err != nil:
			t.Errorf("%s: unexpected error %v", test.name, err)
		case test.problem != "" && (err == nil || !strings.Contains(err.Error(), test.problem)):
			t.Errorf("%s: error %v, want one about %q", test.name, err, test.problem)
		}
	}
}
