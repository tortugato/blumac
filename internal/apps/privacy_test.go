package apps

import (
	"strings"
	"testing"
)

func TestPrivacyScore(t *testing.T) {
	open, closed := true, false
	tests := []struct {
		name    string
		privacy Privacy
		want    int
	}{
		{"all good", Privacy{&open, TelemetryNone, DataLocal, AccountNone}, 5},
		{"opt-in, no data, anonymous", Privacy{&open, TelemetryOptIn, DataNone, AccountAnonymous}, 5},
		{"e2ee with account", Privacy{&open, TelemetryNone, DataE2EE, AccountRequired}, 4},
		{"closed, telemetry, cloud, account", Privacy{&closed, TelemetryDefault, DataCloud, AccountRequired}, 1},
		{"missing open source counts as closed", Privacy{nil, TelemetryNone, DataLocal, AccountOptional}, 4},
	}
	for _, test := range tests {
		if got := test.privacy.Score(); got != test.want {
			t.Errorf("%s: Score() = %d, want %d", test.name, got, test.want)
		}
		if facts := test.privacy.Facts(); len(facts) != MaxPrivacyScore-MinPrivacyScore {
			t.Errorf("%s: %d facts, want %d", test.name, len(facts), MaxPrivacyScore-MinPrivacyScore)
		}
	}
}

func TestValidatePrivacy(t *testing.T) {
	app := App{ID: "x", Name: "X", Cask: "x", Category: "C", Description: "d", PrivacyNote: "n",
		Homepage: "https://x.example/", Privacy: Privacy{Telemetry: "sometimes", Data: DataLocal, Account: AccountNone}}
	err := Validate([]App{app})
	if err == nil {
		t.Fatal("Validate accepted missing and unknown privacy facts")
	}
	for _, want := range []string{"privacy.open_source is required", `privacy.telemetry "sometimes"`} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("Validate error %q does not mention %q", err, want)
		}
	}
}
