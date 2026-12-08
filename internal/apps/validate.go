package apps

import (
	"strings"

	"github.com/tortugato/blumac/catalog"
)

// Validate checks every entry against the catalog rules and returns all problems found.
func Validate(apps []App) error {
	var problems catalog.Problems
	ids := make([]string, len(apps))
	for i, app := range apps {
		ids[i] = app.ID
		validateApp(app, catalog.EntryLabel(i, app.ID), &problems)
	}
	problems.CheckIDs(ids)
	return problems.Err()
}

func validateApp(app App, entry string, problems *catalog.Problems) {
	problems.Require(entry, "name", app.Name)
	problems.Require(entry, "category", app.Category)
	problems.Require(entry, "description", app.Description)
	problems.Require(entry, "privacy_note", app.PrivacyNote)
	problems.RequireHTTPS(entry, "homepage", app.Homepage)
	validatePrivacy(app.Privacy, entry, problems)
	if (app.Cask == "") == (app.Formula == "") {
		problems.Add(entry, "needs exactly one of cask or formula")
	}
	// A "/" names a third-party tap; only Homebrew's own, reviewed repositories are allowed.
	if strings.Contains(app.Package(), "/") {
		problems.Add(entry, "%q must come from Homebrew's own repositories, not a tap", app.Package())
	}
}

// validatePrivacy requires every privacy fact, so the score never rests on a missing one.
func validatePrivacy(privacy Privacy, entry string, problems *catalog.Problems) {
	if privacy.OpenSource == nil {
		problems.Add(entry, "privacy.open_source is required")
	}
	problems.OneOf(entry, "privacy.telemetry", privacy.Telemetry, TelemetryNone, TelemetryOptIn, TelemetryDefault)
	problems.OneOf(entry, "privacy.data", privacy.Data, DataNone, DataLocal, DataE2EE, DataCloud)
	problems.OneOf(entry, "privacy.account", privacy.Account, AccountNone, AccountOptional, AccountAnonymous, AccountRequired)
}
