package settings

import (
	"regexp"

	"github.com/tortugato/blumac/catalog"
)

var versionPattern = regexp.MustCompile(`^[0-9]+(\.[0-9]+){0,2}$`)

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
	problems.OneOf(entry, "domain", setting.Domain, "security", "privacy", "preference")
	problems.OneOf(entry, "tier", setting.Tier, TierRecommended, TierExpert, TierCheckOnly)
	// "lowers" is deliberately not allowed: Security > Privacy > Convenience.
	problems.OneOf(entry, "security_impact", setting.SecurityImpact, "raises", "neutral")
	validateMatch(setting.Check.Match, entry, problems)
	validateMacOS(setting.MacOS, entry, problems)
	validateReferences(setting, entry, problems)
	validateCommands(setting, entry, problems)
}

func validateMatch(match Match, entry string, problems *catalog.Problems) {
	problems.OneOf(entry, "check.match.type", match.Type, MatchEquals, MatchContains, MatchNotContains, MatchRegex)
	problems.Require(entry, "check.match.value", match.Value)
	if match.Type == MatchRegex {
		if _, err := regexp.Compile(match.Value); err != nil {
			problems.Add(entry, "check.match.value is not a valid regex: %v", err)
		}
	}
}

func validateMacOS(versions *VersionRange, entry string, problems *catalog.Problems) {
	if versions == nil {
		return
	}
	checkVersion := func(field, version string) {
		if version != "" && !versionPattern.MatchString(version) {
			problems.Add(entry, "%s %q must look like 14 or 14.4", field, version)
		}
	}
	checkVersion("macos.min", versions.Min)
	checkVersion("macos.max", versions.Max)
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
	if setting.Optional && setting.Tier != TierCheckOnly {
		problems.Add(entry, "optional is only for check-only settings (expert settings are optional already)")
	}
	if setting.Tier == TierCheckOnly {
		if setting.Apply != "" || setting.Revert != "" {
			problems.Add(entry, "check-only settings must not define apply or revert")
		}
		problems.Require(entry, "title_not_met", setting.TitleNotMet)
		return
	}
	if setting.TitleNotMet != "" {
		problems.Add(entry, "title_not_met is only for check-only settings (their title is a statement)")
	}
	problems.Require(entry, "apply", setting.Apply)
	problems.Require(entry, "revert", setting.Revert)
}
