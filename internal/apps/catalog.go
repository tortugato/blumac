// Package apps loads the apps catalog and installs and removes apps with Homebrew.
package apps

import (
	"fmt"

	"github.com/tortugato/blumac/catalog"
)

// App is one catalog entry (schema: docs/SPEC.md §6).
type App struct {
	ID          string  `yaml:"id"`
	Name        string  `yaml:"name"`
	Cask        string  `yaml:"cask"`
	Formula     string  `yaml:"formula"`
	Category    string  `yaml:"category"`
	Recommended bool    `yaml:"recommended"`
	Description string  `yaml:"description"`
	PrivacyNote string  `yaml:"privacy_note"`
	Privacy     Privacy `yaml:"privacy"`
	Homepage    string  `yaml:"homepage"`
}

// IsCask reports whether the app is a Homebrew cask (an app bundle), not a formula.
func (app App) IsCask() bool { return app.Cask != "" }

// Package is the Homebrew name of the cask or formula.
func (app App) Package() string {
	if app.IsCask() {
		return app.Cask
	}
	return app.Formula
}

// kindFlag tells brew whether the package is a cask or a formula.
func (app App) kindFlag() string {
	if app.IsCask() {
		return "--cask"
	}
	return "--formula"
}

// InstallArgs are the brew arguments that install the app.
func (app App) InstallArgs() []string {
	return []string{"install", app.kindFlag(), app.Package()}
}

// UninstallArgs are the brew arguments that remove the app; for a cask, --zap
// also removes the settings and caches that the cask lists.
func (app App) UninstallArgs() []string {
	if app.IsCask() {
		return []string{"uninstall", "--zap", "--cask", app.Cask}
	}
	return []string{"uninstall", "--formula", app.Formula}
}

// PackageURL is the package's page on formulae.brew.sh, which shows where Homebrew downloads it from.
func (app App) PackageURL() string {
	if app.IsCask() {
		return "https://formulae.brew.sh/cask/" + app.Cask
	}
	return "https://formulae.brew.sh/formula/" + app.Formula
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
