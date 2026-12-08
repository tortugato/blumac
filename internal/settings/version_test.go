package settings

import "testing"

func TestVersionRangeSupports(t *testing.T) {
	tests := []struct {
		name     string
		versions *VersionRange
		macOS    string
		want     bool
	}{
		{"no range", nil, "27.2.1", true},
		{"unknown version", &VersionRange{Min: "28"}, "", true},
		{"above min", &VersionRange{Min: "14.0"}, "27.2.1", true},
		{"equal to min", &VersionRange{Min: "14.4"}, "14.4", true},
		{"below min", &VersionRange{Min: "14.4"}, "14.3.1", false},
		{"major-only max includes minors", &VersionRange{Max: "14"}, "14.6.1", true},
		{"above max", &VersionRange{Max: "14"}, "15.0", false},
		{"minor max includes patches", &VersionRange{Max: "14.4"}, "14.4.1", true},
		{"above minor max", &VersionRange{Max: "14.4"}, "14.5", false},
		{"inside range", &VersionRange{Min: "13", Max: "15"}, "14.2", true},
		{"two-digit major", &VersionRange{Min: "9"}, "10.15", true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := test.versions.Supports(test.macOS); got != test.want {
				t.Errorf("Supports(%q) = %v, want %v", test.macOS, got, test.want)
			}
		})
	}
}
