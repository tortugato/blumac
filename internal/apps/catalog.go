// Package apps loads and validates the apps catalog.
package apps

import (
	"fmt"

	"github.com/tortugato/blumac/catalog"
)

// App is one catalog entry (schema: docs/SPEC.md §6).
type App struct {
	ID          string `yaml:"id"`
	Name        string `yaml:"name"`
	Cask        string `yaml:"cask"`
	Formula     string `yaml:"formula"`
	Category    string `yaml:"category"`
	Recommended bool   `yaml:"recommended"`
	Description string `yaml:"description"`
	PrivacyNote string `yaml:"privacy_note"`
	Homepage    string `yaml:"homepage"`
}

// Load parses and validates an apps catalog.
func Load(data []byte) ([]App, error) {
	var apps []App
	if err := catalog.Decode(data, &apps); err != nil {
		return nil, fmt.Errorf("parse apps catalog: %w", err)
	}
	if err := Validate(apps); err != nil {
		return nil, fmt.Errorf("invalid apps catalog:\n%w", err)
	}
	return apps, nil
}
