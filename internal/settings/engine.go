package settings

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/tortugato/blumac/internal/privilege"
	"github.com/tortugato/blumac/internal/shell"
	"github.com/tortugato/blumac/internal/undo"
)

const changeTimeout = 2 * time.Minute

// Errors that explain why a setting cannot be changed.
var (
	ErrCheckOnly           = errors.New("check-only settings are never changed")
	ErrUnsupported         = errors.New("not available on this Mac")
	ErrNeedsAdmin          = errors.New("needs admin rights: authenticate first")
	ErrNeedsFullDiskAccess = errors.New("needs Full Disk Access for the terminal")
	ErrStillApplied        = errors.New("revert ran, but the check still passes")
	ErrNoRecord            = errors.New("no record of the state before blumac changed it: load a backup to revert")
)

// Outcome says what Apply or Revert did.
type Outcome int

// Outcomes of a change.
const (
	Unchanged   Outcome = iota // already in the wanted state
	Changed                    // command ran and the check confirms it
	WouldChange                // dry run: the command would run
	Unverified                 // command ran, but the check does not confirm it yet (e.g. needs a restart)
)

// Result is the outcome of a change and the status checked afterwards.
type Result struct {
	Outcome Outcome
	Status  Status
}

// Engine checks, applies and reverts settings and records changes in the undo journal.
type Engine struct {
	Checker Checker
	Undo    *undo.Journal // in memory; saved only as a backup the user asks for
	DryRun  bool          // check only; never run apply or revert
}

// Check reads the current state of a setting.
func (e Engine) Check(ctx context.Context, setting Setting) Status {
	return e.Checker.Check(ctx, setting)
}

// Apply changes a setting whose check fails. The undo entry is recorded
// before the command runs, so even a partly applied change can be reverted.
func (e Engine) Apply(ctx context.Context, setting Setting) (Result, error) {
	if setting.Tier == TierCheckOnly {
		return Result{}, ErrCheckOnly
	}
	before := e.Check(ctx, setting)
	if err := changeable(before); err != nil {
		return Result{Status: before}, err
	}
	if before.State == Applied {
		return Result{Outcome: Unchanged, Status: before}, nil
	}
	if e.DryRun {
		return Result{Outcome: WouldChange, Status: before}, nil
	}
	if err := e.requireAdmin(ctx, setting); err != nil {
		return Result{Status: before}, err
	}
	e.Undo.Record(undo.Entry{SettingID: setting.ID, RecordedAt: time.Now(), Previous: before.Output})
	if err := e.run(ctx, setting, setting.Apply, nil); err != nil {
		return Result{Status: before}, fmt.Errorf("apply %s: %w", setting.ID, err)
	}
	return e.verify(ctx, setting, Applied), nil
}

// Backup records the current state of the settings that Apply would change,
// so the user can save it to a file before applying (see undo.Journal.ExportFile).
func (e Engine) Backup(ctx context.Context, settings []Setting) *undo.Journal {
	backup := undo.NewJournal()
	now := time.Now()
	for _, setting := range settings {
		if setting.Tier == TierCheckOnly {
			continue
		}
		if status := e.Check(ctx, setting); status.State == NotApplied {
			backup.Record(undo.Entry{SettingID: setting.ID, RecordedAt: now, Previous: status.Output})
		}
	}
	return backup
}

// Revert brings back the state an applied setting had before blumac changed it,
// with the catalog's revert command and the journal entry's check output in
// $BLUMAC_PREVIOUS. Without an entry only tweaks revert (to the macOS default).
func (e Engine) Revert(ctx context.Context, setting Setting) (Result, error) {
	return e.revert(ctx, setting, false)
}

// RevertToDefault reverts like Revert, but without an entry it also turns off
// security and privacy settings: their revert goes to the macOS default, which
// can be weaker than the state before blumac. The caller warns the user first.
func (e Engine) RevertToDefault(ctx context.Context, setting Setting) (Result, error) {
	return e.revert(ctx, setting, true)
}

func (e Engine) revert(ctx context.Context, setting Setting, withoutRecord bool) (Result, error) {
	if setting.Tier == TierCheckOnly {
		return Result{}, ErrCheckOnly
	}
	before := e.Check(ctx, setting)
	if err := changeable(before); err != nil {
		return Result{Status: before}, err
	}
	if before.State != Applied {
		e.Undo.Forget(setting.ID) // changed back outside blumac
		return Result{Outcome: Unchanged, Status: before}, nil
	}
	entry, recorded := e.Undo.Get(setting.ID)
	if !recorded && !withoutRecord && setting.NeedsRecordToRevert() {
		return Result{Status: before}, ErrNoRecord
	}
	if e.DryRun {
		return Result{Outcome: WouldChange, Status: before}, nil
	}
	if err := e.requireAdmin(ctx, setting); err != nil {
		return Result{Status: before}, err
	}
	previous := []string{"BLUMAC_PREVIOUS=" + entry.Previous}
	if err := e.run(ctx, setting, setting.Revert, previous); err != nil {
		return Result{Status: before}, fmt.Errorf("revert %s: %w", setting.ID, err)
	}
	e.Undo.Forget(setting.ID)
	result := e.verify(ctx, setting, NotApplied)
	if result.Status.State == Applied {
		return result, ErrStillApplied
	}
	return result, nil
}

// changeable rejects states in which a setting cannot be changed.
func changeable(status Status) error {
	switch status.State {
	case Unsupported:
		return ErrUnsupported
	case NeedsAdmin:
		return ErrNeedsAdmin
	case NeedsFullDiskAccess:
		return ErrNeedsFullDiskAccess
	}
	return nil
}

func (e Engine) requireAdmin(ctx context.Context, setting Setting) error {
	if setting.RequiresAdmin && !privilege.Active(ctx) {
		return ErrNeedsAdmin
	}
	return nil
}

// run executes an apply or revert script; stderr explains a failure.
func (e Engine) run(ctx context.Context, setting Setting, script string, env []string) error {
	ctx, cancel := context.WithTimeout(ctx, changeTimeout)
	defer cancel()
	result := shell.Run(ctx, shell.Command{Script: script, AsAdmin: setting.RequiresAdmin, Env: env})
	if result.Err != nil && result.Stderr != "" {
		return fmt.Errorf("%w: %s", result.Err, result.Stderr)
	}
	return result.Err
}

// verify checks again after a change and reports whether the wanted state is confirmed.
func (e Engine) verify(ctx context.Context, setting Setting, wanted State) Result {
	after := e.Check(ctx, setting)
	if after.State == wanted {
		return Result{Outcome: Changed, Status: after}
	}
	return Result{Outcome: Unverified, Status: after}
}
