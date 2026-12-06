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
	Description    string        `yaml:"description"`
	Domain         string        `yaml:"domain"`
	Tier           string        `yaml:"tier"`
	SecurityImpact string        `yaml:"security_impact"`
	Group          string        `yaml:"group"`
	RequiresAdmin  bool          `yaml:"requires_admin"`
	MacOS          *VersionRange `yaml:"macos"`
	Check          Check         `yaml:"check"`
	Apply          string        `yaml:"apply"`
	Revert         string        `yaml:"revert"`
	References     []string      `yaml:"references"`
}

// VersionRange limits a setting to certain macOS versions.
type VersionRange struct {
	Min string `yaml:"min"`
	Max string `yaml:"max"`
}

// Check reads the current state of a setting.
type Check struct {
	Command string `yaml:"command"`
	Match   Match  `yaml:"match"`
}

// Match compares the check output with the expected value.
type Match struct {
	Type  string `yaml:"type"`
	Value string `yaml:"value"`
}

// Load parses and validates a settings catalog.
func Load(data []byte) ([]Setting, error) {
	var settings []Setting
	if err := catalog.Decode(data, &settings); err != nil {
		return nil, fmt.Errorf("parse settings catalog: %w", err)
	}
	if err := Validate(settings); err != nil {
		return nil, fmt.Errorf("invalid settings catalog:\n%w", err)
	}
	return settings, nil
}
