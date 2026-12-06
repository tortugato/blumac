// Package settings loads and validates the settings catalog.
package settings

import (
	"fmt"

	"github.com/tortugato/blumac/catalog"
)

// Tier values: which preset includes a setting.
const (
	TierRecommended = "recommended"
	TierExpert      = "expert"
	TierCheckOnly   = "check-only"
)

// Setting is one catalog entry (schema: docs/SPEC.md §5).
type Setting struct {
	ID             string        `yaml:"id"`
	Title          string        `yaml:"title"`
	TitleNotMet    string        `yaml:"title_not_met"` // check-only: the statement when the check fails, e.g. "FileVault is off"
	Description    string        `yaml:"description"`
	Domain         string        `yaml:"domain"`
	Tier           string        `yaml:"tier"`
	Optional       bool          `yaml:"optional"` // check-only: a failed check is shown as optional, not as a problem
	SecurityImpact string        `yaml:"security_impact"`
	Group          string        `yaml:"-"` // set from the file's group
	RequiresAdmin  bool          `yaml:"requires_admin"`
	MacOS          *VersionRange `yaml:"macos"`
	Check          Check         `yaml:"check"`
	Apply          string        `yaml:"apply"`
	Revert         string        `yaml:"revert"`
	References     []string      `yaml:"references"`
}

// DisplayTitle is the title that matches the state: a check-only setting says
// what is true, e.g. "FileVault is on" or "FileVault is off".
func (s Setting) DisplayTitle(state State) string {
	if state == NotApplied && s.TitleNotMet != "" {
		return s.TitleNotMet
	}
	return s.Title
}

// VersionRange limits a setting to certain macOS versions.
type VersionRange struct {
	Min string `yaml:"min"`
	Max string `yaml:"max"`
}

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
