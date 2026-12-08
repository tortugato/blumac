package settings

import "testing"

func TestMatches(t *testing.T) {
	tests := []struct {
		name   string
		match  Match
		output string
		want   bool
	}{
		{"equals", Match{MatchEquals, "1"}, "1", true},
		{"equals ignores surrounding whitespace", Match{MatchEquals, "1"}, " 1\n", true},
		{"equals is exact", Match{MatchEquals, "1"}, "10", false},
		{"equals multi-line", Match{MatchEquals, "1\n1\n"}, "1\n1", true},
		{"equals multi-line mismatch", Match{MatchEquals, "1\n1"}, "1\n0", false},
		{"equals empty output", Match{MatchEquals, "0"}, "", false},
		{"contains", Match{MatchContains, "status: enabled."}, "System Integrity Protection status: enabled.", true},
		{"contains missing", Match{MatchContains, "status: enabled."}, "System Integrity Protection status: disabled.", false},
		{"not_contains", Match{MatchNotContains, "ENABLED"}, "signed software DISABLED.", true},
		{"not_contains present", Match{MatchNotContains, "ENABLED"}, "signed software ENABLED.", false},
		{"regex", Match{MatchRegex, "State = [12]"}, "Firewall is enabled. (State = 1)", true},
		{"regex no match", Match{MatchRegex, "State = [12]"}, "Firewall is disabled. (State = 0)", false},
		{"regex case-insensitive", Match{MatchRegex, `(?i)\benabled`}, "set to ENABLED.", true},
		{"regex word boundary", Match{MatchRegex, `(?i)\benabled`}, "set to disabled.", false},
		{"invalid regex never matches", Match{MatchRegex, "("}, "(", false},
		{"unknown type never matches", Match{"starts_with", "a"}, "a", false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := test.match.Matches(test.output); got != test.want {
				t.Errorf("Matches(%q) = %v, want %v", test.output, got, test.want)
			}
		})
	}
}
