package settings

import "github.com/tortugato/blumac/catalog"

// Validate checks every entry against the catalog rules and returns all problems found.
func Validate(settings []Setting) error {
	var problems catalog.Problems
	ids := make([]string, len(settings))
	for i, setting := range settings {
		ids[i] = setting.ID
		validateSetting(setting, catalog.EntryLabel(i, setting.ID), &problems)
	}
	problems.CheckIDs(ids)
	return problems.Err()
}

func validateSetting(setting Setting, entry string, problems *catalog.Problems) {
	problems.Require(entry, "title", setting.Title)
	problems.Require(entry, "description", setting.Description)
	problems.Require(entry, "group", setting.Group)
	problems.Require(entry, "check.command", setting.Check.Command)
	problems.Require(entry, "check.match.type", setting.Check.Match.Type)
	problems.OneOf(entry, "domain", setting.Domain, "security", "privacy", "preference")
	problems.OneOf(entry, "tier", setting.Tier, TierRecommended, TierExpert, TierCheckOnly)
	// "lowers" is deliberately not allowed: Security > Privacy > Convenience.
	problems.OneOf(entry, "security_impact", setting.SecurityImpact, "raises", "neutral")
	validateReferences(setting, entry, problems)
	validateCommands(setting, entry, problems)
}

func validateReferences(setting Setting, entry string, problems *catalog.Problems) {
	if len(setting.References) == 0 {
		problems.Add(entry, "needs at least one reference")
	}
	for _, reference := range setting.References {
		problems.RequireHTTPS(entry, "reference", reference)
	}
}

// validateCommands: check-only entries are never changed; all others must be reversible.
func validateCommands(setting Setting, entry string, problems *catalog.Problems) {
	if setting.Tier == TierCheckOnly {
		if setting.Apply != "" || setting.Revert != "" {
			problems.Add(entry, "check-only settings must not define apply or revert")
		}
		return
	}
	problems.Require(entry, "apply", setting.Apply)
	problems.Require(entry, "revert", setting.Revert)
}
