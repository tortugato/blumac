package undo

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var start = time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)

func TestJournal(t *testing.T) {
	journal := NewJournal()
	steps := []struct {
		name string
		run  func()
		want []string // setting IDs, oldest first
	}{
		{"new journal is empty", func() {}, nil},
		{"record adds", func() { journal.Record(Entry{SettingID: "b", RecordedAt: start.Add(time.Minute)}) }, []string{"b"}},
		{"entries are oldest first", func() { journal.Record(Entry{SettingID: "a", RecordedAt: start}) }, []string{"a", "b"}},
		{"record replaces", func() { journal.Record(Entry{SettingID: "a", RecordedAt: start.Add(time.Hour)}) }, []string{"b", "a"}},
		{"forget removes", func() { journal.Forget("b") }, []string{"a"}},
		{"forget unknown is a no-op", func() { journal.Forget("x") }, []string{"a"}},
	}
	for _, step := range steps {
		step.run()
		var got []string
		for _, entry := range journal.Entries() {
			got = append(got, entry.SettingID)
		}
		if strings.Join(got, ",") != strings.Join(step.want, ",") {
			t.Errorf("%s: entries %v, want %v", step.name, got, step.want)
		}
	}
	if _, ok := journal.Get("b"); ok {
		t.Error("Get found a forgotten entry")
	}
	if entry, ok := journal.Get("a"); !ok || !entry.RecordedAt.Equal(start.Add(time.Hour)) {
		t.Errorf("Get(a) = %+v, %v", entry, ok)
	}
}

func TestExportImportRoundTrip(t *testing.T) {
	journal := NewJournal()
	journal.Record(Entry{SettingID: "computer-name-generic", RecordedAt: start, Previous: "Alex's MacBook\nAlexs-MacBook"})
	journal.Record(Entry{SettingID: "guest-account-disable", RecordedAt: start.Add(time.Second), Previous: "1"})

	var buffer bytes.Buffer
	if err := journal.Export(&buffer); err != nil {
		t.Fatal(err)
	}
	imported, err := Import(&buffer)
	if err != nil {
		t.Fatal(err)
	}
	want, got := journal.Entries(), imported.Entries()
	if len(got) != len(want) {
		t.Fatalf("imported %d entries, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i].SettingID != want[i].SettingID || got[i].Previous != want[i].Previous || !got[i].RecordedAt.Equal(want[i].RecordedAt) {
			t.Errorf("entry %d: got %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestImportRejectsBadExports(t *testing.T) {
	tests := []struct {
		name    string
		content string
	}{
		{"not JSON", "{"},
		{"unknown version", `{"version": 2, "entries": []}`},
		{"missing version", `{"entries": []}`},
		{"unknown field", `{"version": 1, "entries": [{"setting_id": "a", "revert": "rm -rf /"}]}`},
		{"entry without id", `{"version": 1, "entries": [{"previous": "1"}]}`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := Import(strings.NewReader(test.content)); err == nil {
				t.Error("Import accepted a bad export")
			}
		})
	}
}

func TestExportFile(t *testing.T) {
	journal := NewJournal()
	journal.Record(Entry{SettingID: "a", RecordedAt: start, Previous: "0"})
	path := filepath.Join(t.TempDir(), "backup.json")

	if err := journal.ExportFile(path); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if mode := info.Mode().Perm(); mode != 0o600 {
		t.Errorf("backup mode %o, want 600", mode)
	}
	if err := journal.ExportFile(path); err == nil {
		t.Error("ExportFile overwrote an existing file")
	}

	imported, err := ImportFile(path)
	if err != nil {
		t.Fatal(err)
	}
	merged := NewJournal()
	merged.Record(Entry{SettingID: "b", RecordedAt: start.Add(time.Minute)})
	merged.Merge(imported)
	if entries := merged.Entries(); len(entries) != 2 || entries[0].SettingID != "a" || entries[0].Previous != "0" {
		t.Errorf("merged entries = %+v", entries)
	}
}
