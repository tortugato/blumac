package apps

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestParseInfo(t *testing.T) {
	data := `{
	  "formulae": [
	    {"name": "gh", "disabled": false, "installed": [{"version": "2.80.0"}]},
	    {"name": "old", "disabled": true, "installed": []},
	    {"name": "jq", "disabled": false, "installed": []}
	  ],
	  "casks": [
	    {"token": "firefox", "installed": "150.0", "artifacts": [{"app": ["Firefox.app"], "target": "/Applications/Firefox.app"}]},
	    {"token": "signal", "installed": null, "artifacts": [{"app": ["Signal.app"]}]},
	    {"token": "lulu", "installed": null, "artifacts": [{"app": ["LuLu.app"]}, {"pkg": ["LuLu.pkg"]}]},
	    {"token": "gone", "installed": null, "disabled": true, "artifacts": []}
	  ]
	}`
	// Signal is in /Applications, but not from Homebrew.
	findApp := func(target string) string {
		if strings.HasSuffix(target, "Signal.app") {
			return "/Applications/Signal.app"
		}
		return ""
	}
	got, err := parseInfo([]byte(data), findApp)
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name string
		want Status
	}{
		{"gh", Status{State: Installed, Version: "2.80.0"}},
		{"old", Status{State: Unavailable}},
		{"jq", Status{State: NotInstalled}},
		{"firefox", Status{State: Installed, Version: "150.0", AppPath: "/Applications/Firefox.app"}},
		{"signal", Status{State: InstalledOutside, AppPath: "/Applications/Signal.app"}},
		{"lulu", Status{State: NotInstalled, AppPath: "/Applications/LuLu.app", InstallAdmin: true, RemoveAdmin: true}},
		{"gone", Status{State: Unavailable}},
	}
	for _, test := range tests {
		if got[test.name] != test.want {
			t.Errorf("%s: got %+v, want %+v", test.name, got[test.name], test.want)
		}
	}
	if _, err := parseInfo([]byte("not json"), findApp); err == nil {
		t.Error("parseInfo accepted invalid JSON")
	}
}

func TestCaskArtifactsAdmin(t *testing.T) {
	tests := []struct {
		name                      string
		artifacts                 string
		installAdmin, removeAdmin bool
	}{
		{"app only", `[{"app": ["A.app"]}]`, false, false},
		{"pkg installer", `[{"pkg": ["A.pkg"]}]`, true, true},
		{"installer script", `[{"installer": [{"script": "x"}]}]`, true, true},
		{"system service", `[{"uninstall": [{"launchctl": "com.a.helper"}]}]`, false, true},
		{"package receipt", `[{"uninstall": [{"pkgutil": "com.a"}]}]`, false, true},
		{"sudo script", `[{"uninstall": [{"script": {"executable": "x", "sudo": true}}]}]`, false, true},
		{"script without sudo", `[{"uninstall": [{"script": {"executable": "x"}}]}]`, false, false},
		{"trash in home folder", `[{"zap": [{"trash": ["~/Library/Caches/a"]}]}]`, false, false},
		{"trash outside home folder", `[{"zap": [{"trash": "/Library/Application Support/a"}]}]`, false, false},
		{"delete in home folder", `[{"zap": [{"delete": "~/Library/Caches/a"}]}]`, false, true},
		{"rmdir outside home folder", `[{"zap": [{"rmdir": "/Library/Application Support/a"}]}]`, false, true},
		{"rmdir in home folder", `[{"zap": [{"rmdir": "~/Library/Application Support/a"}]}]`, false, false},
		{"quit only", `[{"uninstall": [{"quit": "com.a"}]}]`, false, false},
		{"unknown format", `[{"uninstall": "odd"}]`, false, true},
	}
	for _, test := range tests {
		var artifacts []map[string]json.RawMessage
		if err := json.Unmarshal([]byte(test.artifacts), &artifacts); err != nil {
			t.Fatalf("%s: %v", test.name, err)
		}
		got := caskArtifacts(artifacts)
		if got.InstallAdmin != test.installAdmin || got.RemoveAdmin != test.removeAdmin {
			t.Errorf("%s: install admin %v, remove admin %v; want %v, %v",
				test.name, got.InstallAdmin, got.RemoveAdmin, test.installAdmin, test.removeAdmin)
		}
	}
}

func TestAppTarget(t *testing.T) {
	tests := []struct{ artifact, want string }{
		{`{"app": ["Firefox.app"], "target": "/Users/x/Applications/Firefox.app"}`, "/Users/x/Applications/Firefox.app"},
		{`{"app": ["Firefox.app"]}`, "/Applications/Firefox.app"},
		{`{"app": []}`, ""},
	}
	for _, test := range tests {
		var artifact map[string]json.RawMessage
		if err := json.Unmarshal([]byte(test.artifact), &artifact); err != nil {
			t.Fatal(err)
		}
		if got := appTarget(artifact); got != test.want {
			t.Errorf("appTarget(%s) = %q, want %q", test.artifact, got, test.want)
		}
	}
}

func TestValidateRejectsTaps(t *testing.T) {
	open := true
	app := App{ID: "x", Name: "X", Cask: "someone/tap/x", Category: "C", Description: "d", PrivacyNote: "n",
		Homepage: "https://x.example/", Privacy: Privacy{&open, TelemetryNone, DataLocal, AccountNone}}
	if err := Validate([]App{app}); err == nil || !strings.Contains(err.Error(), "not a tap") {
		t.Errorf("Validate(%q) = %v, want a tap error", app.Cask, err)
	}
	app.Cask = "x"
	if err := Validate([]App{app}); err != nil {
		t.Errorf("Validate(%q) = %v, want no error", app.Cask, err)
	}
}
