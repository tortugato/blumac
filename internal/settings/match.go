package settings

import (
	"regexp"
	"strings"
)

// Matches reports whether the check output satisfies the match.
// Output and value are compared without surrounding whitespace.
func (m Match) Matches(output string) bool {
	output = strings.TrimSpace(output)
	value := strings.TrimSpace(m.Value)
	switch m.Type {
	case MatchEquals:
		return output == value
	case MatchContains:
		return strings.Contains(output, value)
	case MatchNotContains:
		return !strings.Contains(output, value)
	case MatchRegex:
		pattern, err := regexp.Compile(m.Value) // validated when the catalog loads
		return err == nil && pattern.MatchString(output)
	}
	return false
}
