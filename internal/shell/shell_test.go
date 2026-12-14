package shell

import (
	"context"
	"testing"
)

func TestDefaultsOr(t *testing.T) {
	tests := []struct {
		name     string
		defaults string // fake defaults command: what it prints and how it exits
		want     string
		wantErr  bool
	}{
		{"key set", "echo 1", "1", false},
		{"key missing", `echo "Error: Could not find key 'Foo' in domain 'bar'." >&2; return 1`, "0", false},
		{"key missing, older macOS", `echo "The domain/default pair of (bar, Foo) does not exist" >&2; return 1`, "0", false},
		{"domain missing", `echo "Error: Domain 'bar' not found." >&2; return 1`, "0", false},
		{"other error", `echo "Could not read preferences: permission denied" >&2; return 1`, "", true},
	}
	for _, test := range tests {
		script := "defaults() { " + test.defaults + "; }\ndefaults_or 0 read bar Foo"
		result := Run(context.Background(), Command{Script: script})
		if (result.Err != nil) != test.wantErr || result.Output != test.want {
			t.Errorf("%s: output %q, error %v; want %q, error %v", test.name, result.Output, result.Err, test.want, test.wantErr)
		}
	}
}

func TestRefuseLink(t *testing.T) {
	tests := []struct {
		name    string
		setup   string // creates "target" in a temporary folder
		wantErr bool
	}{
		{"regular file", ": > target", false},
		{"missing file", "", false},
		{"symlink", ": > other; ln -s other target", true},
		{"hard link", ": > other; ln other target", true},
	}
	for _, test := range tests {
		script := "cd '" + t.TempDir() + "'\n" + test.setup + "\nrefuse_link target"
		if err := Run(context.Background(), Command{Script: script}).Err; (err != nil) != test.wantErr {
			t.Errorf("%s: error %v, want error %v", test.name, err, test.wantErr)
		}
	}
}

func TestRestorePmset(t *testing.T) {
	tests := []struct {
		name     string
		previous string
		want     string
		wantErr  bool
	}{
		{"no record: macOS default", "", "-a womp 1", false},
		{"each power source", "Battery womp 0\nAC womp 1", "-b womp 0\n-c womp 1", false},
		{"key of another setting", "AC powernap 1", "", true},
		{"unknown power source", "Moon womp 1", "", true},
		{"not a number", "AC womp on", "", true},
	}
	for _, test := range tests {
		result := Run(context.Background(), Command{
			Script: "pmset() { echo \"$*\"; }\nrestore_pmset womp",
			Env:    []string{"BLUMAC_PREVIOUS=" + test.previous},
		})
		if (result.Err != nil) != test.wantErr || (!test.wantErr && result.Output != test.want) {
			t.Errorf("%s: output %q, error %v; want %q, error %v", test.name, result.Output, result.Err, test.want, test.wantErr)
		}
	}
}

func TestPreviousLine(t *testing.T) {
	result := Run(context.Background(), Command{
		Script: "previous_line 2",
		Env:    []string{"BLUMAC_PREVIOUS=first\nsecond"},
	})
	if result.Err != nil || result.Output != "second" {
		t.Errorf("output %q, error %v; want %q", result.Output, result.Err, "second")
	}
}

// TestRunWithoutHome refuses user commands without HOME: "$HOME/Library/…" would point to /Library.
func TestRunWithoutHome(t *testing.T) {
	t.Setenv("HOME", "")
	if result := Run(context.Background(), Command{Script: "echo ok"}); result.Err == nil {
		t.Errorf("ran without HOME: %q", result.Output)
	}
}
