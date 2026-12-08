// Package undo keeps the state of settings from before blumac changed them,
// so they can be reverted. The journal lives in memory for the session; it is
// written to disk only as a backup file the user asks for before applying.
//
// Entries hold only setting IDs, times and the check output from before the
// change, never commands: revert always runs the command from the embedded
// catalog, so an edited export cannot make blumac run anything new.
package undo

import (
	"cmp"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
	"sync"
	"time"
)

const formatVersion = 1

// Entry records the state of one setting before it was changed.
type Entry struct {
	SettingID  string    `json:"setting_id"`
	RecordedAt time.Time `json:"recorded_at"`
	Previous   string    `json:"previous"` // check output before the change
}

// Journal holds the entries in memory. It is safe for concurrent use.
type Journal struct {
	mu      sync.Mutex
	entries map[string]Entry
}

// export is the JSON format of an exported journal.
type export struct {
	Version int     `json:"version"`
	Entries []Entry `json:"entries"`
}

// NewJournal returns an empty journal.
func NewJournal() *Journal {
	return &Journal{entries: map[string]Entry{}}
}

// Record adds or replaces the entry for its setting.
func (j *Journal) Record(entry Entry) {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.entries[entry.SettingID] = entry
}

// Get returns the entry for a setting, if blumac applied it.
func (j *Journal) Get(settingID string) (Entry, bool) {
	j.mu.Lock()
	defer j.mu.Unlock()
	entry, ok := j.entries[settingID]
	return entry, ok
}

// Forget removes the entry for a setting, e.g. after it was reverted.
func (j *Journal) Forget(settingID string) {
	j.mu.Lock()
	defer j.mu.Unlock()
	delete(j.entries, settingID)
}

// Merge adds all entries of other, e.g. from an imported backup.
func (j *Journal) Merge(other *Journal) {
	for _, entry := range other.Entries() {
		j.Record(entry)
	}
}

// Entries returns all entries, oldest first.
func (j *Journal) Entries() []Entry {
	j.mu.Lock()
	defer j.mu.Unlock()
	return slices.SortedFunc(maps.Values(j.entries), func(a, b Entry) int {
		return cmp.Or(a.RecordedAt.Compare(b.RecordedAt), cmp.Compare(a.SettingID, b.SettingID))
	})
}

// ExportFile writes the journal as a backup to a new file that only the user
// can read. It never overwrites an existing file.
func (j *Journal) ExportFile(path string) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600) // #nosec G304 -- path chosen by the user
	if err != nil {
		return fmt.Errorf("create backup: %w", err)
	}
	if err := j.Export(file); err != nil {
		file.Close()    //nolint:errcheck,gosec // the export error is what matters
		os.Remove(path) //nolint:errcheck,gosec // do not leave a broken backup behind
		return fmt.Errorf("write backup: %w", err)
	}
	return file.Close()
}

// ImportFile reads a backup written by ExportFile.
func ImportFile(path string) (*Journal, error) {
	file, err := os.Open(path) // #nosec G304 -- path chosen by the user
	if err != nil {
		return nil, fmt.Errorf("open backup: %w", err)
	}
	defer file.Close() //nolint:errcheck // read-only
	return Import(file)
}

// Export writes the journal as JSON, so a later session can import it.
func (j *Journal) Export(w io.Writer) error {
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(export{Version: formatVersion, Entries: j.Entries()})
}

// Import reads an exported journal.
func Import(r io.Reader) (*Journal, error) {
	decoder := json.NewDecoder(r)
	decoder.DisallowUnknownFields()
	var data export
	if err := decoder.Decode(&data); err != nil {
		return nil, fmt.Errorf("read undo export: %w", err)
	}
	if data.Version != formatVersion {
		return nil, fmt.Errorf("undo export has unknown version %d", data.Version)
	}
	journal := NewJournal()
	for _, entry := range data.Entries {
		if entry.SettingID == "" {
			return nil, fmt.Errorf("undo export has an entry without setting_id")
		}
		journal.Record(entry)
	}
	return journal, nil
}
