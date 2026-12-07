package apps

// Values of the privacy facts (docs/SPEC.md §6).
const (
	TelemetryNone    = "none"
	TelemetryOptIn   = "opt-in"
	TelemetryDefault = "default" // on until the user turns it off

	DataNone  = "none"  // keeps no data of the user's, e.g. a firewall or a no-logs VPN
	DataLocal = "local" // only on the Mac
	DataE2EE  = "e2ee"  // leaves the Mac only end-to-end encrypted
	DataCloud = "cloud" // on the maker's servers, readable by them

	AccountNone      = "none"
	AccountOptional  = "optional"
	AccountAnonymous = "anonymous" // a random account number, no e-mail or phone
	AccountRequired  = "required"
)

// MinPrivacyScore and MaxPrivacyScore bound the score: an app starts at 1, so that
// even the lowest score reads as a score, and every good fact adds 1.
const (
	MinPrivacyScore = 1
	MaxPrivacyScore = 5
)

// Privacy are facts about an app that anyone can check; the score counts the good ones.
type Privacy struct {
	OpenSource *bool  `yaml:"open_source"` // a pointer, so that a missing value is an error, not false
	Telemetry  string `yaml:"telemetry"`
	Data       string `yaml:"data"`
	Account    string `yaml:"account"`
}

// PrivacyFact is one fact of the score, said in a few words.
type PrivacyFact struct {
	Text string
	Good bool
}

// Facts are the privacy facts in the order of the score's dots.
func (privacy Privacy) Facts() []PrivacyFact {
	openSource := privacy.OpenSource != nil && *privacy.OpenSource
	return []PrivacyFact{
		{map[bool]string{true: "open source", false: "closed source"}[openSource], openSource},
		{map[string]string{
			TelemetryNone:    "no telemetry",
			TelemetryOptIn:   "telemetry only if you agree",
			TelemetryDefault: "telemetry on by default",
		}[privacy.Telemetry], privacy.Telemetry != TelemetryDefault},
		{map[string]string{
			DataNone:  "keeps no data of yours",
			DataLocal: "your data stays on your Mac",
			DataE2EE:  "end-to-end encrypted",
			DataCloud: "your data on the maker's servers",
		}[privacy.Data], privacy.Data != DataCloud},
		{map[string]string{
			AccountNone:      "no account",
			AccountOptional:  "account optional",
			AccountAnonymous: "anonymous account",
			AccountRequired:  "needs an account",
		}[privacy.Account], privacy.Account != AccountRequired},
	}
}

// Score is 1 plus the number of good facts, from MinPrivacyScore to MaxPrivacyScore.
func (privacy Privacy) Score() int {
	score := MinPrivacyScore
	for _, fact := range privacy.Facts() {
		if fact.Good {
			score++
		}
	}
	return score
}
