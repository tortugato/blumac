package cli

import (
	"bytes"
	"context"
	"slices"
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		args    []string
		want    options
		wantErr bool
	}{
		{[]string{"list"}, options{command: "list"}, false},
		{[]string{"info", "a", "b"}, options{command: "info", ids: []string{"a", "b"}}, false},
		{[]string{"apply", "--backup", "f.json", "a"}, options{command: "apply", ids: []string{"a"}, backup: "f.json"}, false},
		{[]string{"revert", "a", "--backup", "f.json", "--dry-run"}, options{command: "revert", ids: []string{"a"}, backup: "f.json", dryRun: true}, false},
		{[]string{"apply"}, options{}, true},                       // no ID
		{[]string{"list", "a"}, options{}, true},                   // list takes no IDs
		{[]string{"check", "--backup", "f", "a"}, options{}, true}, // --backup only for changes
		{[]string{"frobnicate"}, options{}, true},
	}
	for _, test := range tests {
		got, err := parse(test.args)
		if (err != nil) != test.wantErr {
			t.Errorf("parse(%q) error = %v, want error %v", test.args, err, test.wantErr)
			continue
		}
		if got.command != test.want.command || !slices.Equal(got.ids, test.want.ids) ||
			got.backup != test.want.backup || got.dryRun != test.want.dryRun {
			t.Errorf("parse(%q) = %+v, want %+v", test.args, got, test.want)
		}
	}
}

func TestRunRejectsUnknownSetting(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := Run(context.Background(), []string{"check", "no-such-setting"}, &stdout, &stderr); code != exitUsage {
		t.Errorf("exit code = %d, want %d", code, exitUsage)
	}
	if !strings.Contains(stderr.String(), "unknown setting") {
		t.Errorf("stderr = %q, want it to name the unknown setting", stderr.String())
	}
}

func TestListShowsIDs(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := Run(context.Background(), []string{"list"}, &stdout, &stderr); code != exitOK {
		t.Fatalf("exit code = %d, stderr %q", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "remote-login-disable") {
		t.Errorf("list does not show remote-login-disable:\n%s", stdout.String())
	}
}
