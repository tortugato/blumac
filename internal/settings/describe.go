package settings

import (
	"fmt"
	"slices"
)

// TierLabels and ImpactLabels name tiers and security impacts in the UI and the command line.
var (
	TierLabels = map[string]string{
		TierRecommended: "Recommended",
		TierExpert:      "Expert",
		TierCheckOnly:   "Check only",
		TierTweak:       "Tweak",
	}
	ImpactLabels = map[string]string{
		ImpactRaises:  "raises security",
		ImpactNeutral: "security neutral",
		ImpactLowers:  "lowers security",
	}
)

var stateLabels = map[State]string{
	Checking:            "checking…",
	Applied:             "Applied",
	NotApplied:          "Not applied",
	Unsupported:         "Not available on this Mac",
	NeedsAdmin:          "Needs admin to check",
	NeedsFullDiskAccess: "Needs Full Disk Access to check",
}

// Label names the state, e.g. "Applied".
func (s State) Label() string {
	return stateLabels[s]
}

// Facts lists tier, group, domain, security impact, admin rights and the supported macOS versions.
func (s Setting) Facts() []string {
	facts := []string{TierLabels[s.Tier], s.Group, s.Domain, ImpactLabels[s.SecurityImpact]}
	if s.Optional {
		facts = append(facts, "optional")
	}
	if s.RequiresAdmin {
		facts = append(facts, "needs admin")
	}
	if s.RequiresFullDiskAccess {
		facts = append(facts, "needs Full Disk Access")
	}
	if versions := s.MacOS.String(); versions != "" {
		facts = append(facts, versions)
	}
	return slices.DeleteFunc(facts, func(fact string) bool { return fact == "" })
}

// String is the supported range, e.g. "macOS 27+"; empty when all versions are supported.
func (r *VersionRange) String() string {
	switch {
	case r == nil:
		return ""
	case r.Min != "" && r.Max != "":
		return "macOS " + r.Min + "–" + r.Max
	case r.Min != "":
		return "macOS " + r.Min + "+"
	case r.Max != "":
		return "macOS up to " + r.Max
	}
	return ""
}

// Describe says when the check passes, e.g. `passes when the output is "0"`.
func (m Match) Describe() string {
	format := map[string]string{
		MatchEquals:      "passes when the output is %q",
		MatchContains:    "passes when the output contains %q",
		MatchNotContains: "passes when the output does not contain %q",
		MatchRegex:       "passes when the output matches %q",
	}[m.Type]
	return fmt.Sprintf(format, m.Value)
}
