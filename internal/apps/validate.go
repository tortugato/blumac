package apps

import "github.com/tortugato/blumac/catalog"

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
	if (app.Cask == "") == (app.Formula == "") {
		problems.Add(entry, "needs exactly one of cask or formula")
	}
}
