package settings

import (
	"context"
	"testing"
)

func TestCheckAvailable(t *testing.T) {
	tests := []struct {
		name      string
		available string
		want      State
	}{
		{"no condition", "", Applied},
		{"condition met", "true", Applied},
		{"condition not met", "false", Unsupported},
	}
	checker := Checker{}
	for _, test := range tests {
		setting := Setting{Check: Check{
			Command:   "echo 1",
			Match:     Match{Type: MatchEquals, Value: "1"},
			Available: test.available,
		}}
		if got := checker.Check(context.Background(), setting).State; got != test.want {
			t.Errorf("%s: state %v, want %v", test.name, got, test.want)
		}
	}
}
