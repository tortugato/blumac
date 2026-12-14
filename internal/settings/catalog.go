// Package settings loads and validates the settings catalog.
package settings

import (
	"fmt"

	"github.com/tortugato/blumac/catalog"
)

// Tier values: which preset includes a setting. Tweaks (looks and comfort) have
// their own tab and no security preset ever selects them.
const (
	TierRecommended = "recommended"
	TierExpert      = "expert"
	TierCheckOnly   = "check-only"
	TierTweak       = "tweak"
)

// Setting is one catalog entry (schema: docs/SPEC.md §5).
type Setting struct {
	ID             string `yaml:"id"`
	Title          string `yaml:"title"`
	TitleNotMet    string `yaml:"title_not_met"` // check-only: the statement when the check fails, e.g. "FileVault is off"
	Description    string `yaml:"description"`
	Domain         string `yaml:"domain"`
	Tier           string `yaml:"tier"`
	Optional       bool   `yaml:"optional"` // check-only: a failed check is shown as optional, not as a problem
	SecurityImpact string `yaml:"security_impact"`
	Warning        string `yaml:"warning"` // what breaks or what you give up; required when security_impact is lowers
	Group          string `yaml:"-"`       // set from the file's group
	RequiresAdmin  bool   `yaml:"requires_admin"`
	// RequiresFullDiskAccess: check, apply and revert read a sandboxed app's container.
	RequiresFullDiskAccess bool          `yaml:"requires_full_disk_access"`
	MacOS                  *VersionRange `yaml:"macos"`
	Check                  Check         `yaml:"check"`
	Apply                  string        `yaml:"apply"`
	Revert                 string        `yaml:"revert"`
	References             []string      `yaml:"references"`
}

// DisplayTitle is the title that matches the state: a check-only setting says
// what is true, e.g. "FileVault is on" or "FileVault is off".
func (s Setting) DisplayTitle(state State) string {
	if state == NotApplied && s.TitleNotMet != "" {
		return s.TitleNotMet
	}
	return s.Title
}

// LowersSecurity reports whether the setting trades some security for privacy.
// Only expert settings may, with a warning, and no preset ever selects them.
func (s Setting) LowersSecurity() bool {
	return s.SecurityImpact == ImpactLowers
}

// NeedsRecordToRevert reports whether Revert needs the state from before (an undo
// record): security and privacy settings have no safe fixed "before", tweaks go back
// to the macOS default.
func (s Setting) NeedsRecordToRevert() bool {
	return s.Tier != TierTweak
}

// Required reports whether a setting that is not applied counts as a problem:
// recommended settings and checks that are not optional.
func (s Setting) Required() bool {
	return (s.Tier == TierRecommended || s.Tier == TierCheckOnly) && !s.Optional
}

// VersionRange limits a setting to certain macOS versions.
type VersionRange struct {
	Min string `yaml:"min"`
	Max string `yaml:"max"`
}

// Security impact values.
const (
	ImpactRaises  = "raises"
	ImpactNeutral = "neutral"
	ImpactLowers  = "lowers"
)

// Match types: how the check output is compared with Match.Value.
const (
	MatchEquals      = "equals"
	MatchContains    = "contains"
	MatchNotContains = "not_contains"
	MatchRegex       = "regex"
)

// Check reads the current state of a setting. It runs as the user unless
// RequiresAdmin is set (only for state a normal user cannot read).
type Check struct {
	Command       string `yaml:"command"`
	RequiresAdmin bool   `yaml:"requires_admin"`
	Match         Match  `yaml:"match"`
	// Available optionally tells whether this Mac can have the setting at all, e.g.
	// Touch ID hardware; it exits 0 if so. Otherwise the setting is not available.
	Available string `yaml:"available"`
}

// Match compares the check output with the expected value.
type Match struct {
	Type  string `yaml:"type"`
	Value string `yaml:"value"`
}

// groupFile is one catalog file: a group and its settings.
type groupFile struct {
	Group    string    `yaml:"group"`
	Settings []Setting `yaml:"settings"`
}

// LoadEmbedded loads the settings catalog built into blumac.
func LoadEmbedded() ([]Setting, error) {
	files, err := catalog.SettingsFiles()
	if err != nil {
		return nil, fmt.Errorf("read settings catalog: %w", err)
	}
	return Load(files)
}

// Load parses and validates the settings catalog files, in file order.
func Load(files []catalog.File) ([]Setting, error) {
	var settings []Setting
	for _, file := range files {
		var group groupFile
		if err := catalog.Decode(file.Data, &group); err != nil {
			return nil, fmt.Errorf("parse %s: %w", file.Name, err)
		}
		for _, setting := range group.Settings {
			setting.Group = group.Group
			settings = append(settings, setting)
		}
	}
	if err := Validate(settings); err != nil {
		return nil, fmt.Errorf("invalid settings catalog:\n%w", err)
	}
	return settings, nil
}
