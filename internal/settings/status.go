package settings

import (
	"context"
	"time"

	"github.com/tortugato/blumac/internal/fulldisk"
	"github.com/tortugato/blumac/internal/privilege"
	"github.com/tortugato/blumac/internal/shell"
)

// State is the result of a status check.
type State int

// States of a setting on this Mac.
const (
	Checking            State = iota // check not finished yet
	Applied                          // check matched
	NotApplied                       // check did not match or failed
	Unsupported                      // not available on this Mac: outside the macOS range, or check.available failed
	NeedsAdmin                       // check needs root and there is no sudo session
	NeedsFullDiskAccess              // check reads an app container and the terminal has no Full Disk Access
)

const checkTimeout = 30 * time.Second

// Status is the state of one setting plus what the check printed.
type Status struct {
	State  State
	Output string // trimmed check output; revert gets it as $BLUMAC_PREVIOUS
	Stderr string // what the check wrote to stderr, also when it passed
	Error  string // why the check command failed, e.g. "exit status 1"
}

// Checker runs status checks on this Mac.
type Checker struct {
	MacOS string // product version, e.g. "27.2.1"; empty if unknown
}

// NewChecker detects the macOS version once.
func NewChecker(ctx context.Context) Checker {
	result := shell.Run(ctx, shell.Command{Script: "sw_vers -productVersion"})
	if result.Err != nil {
		return Checker{}
	}
	return Checker{MacOS: result.Output}
}

// Check runs the setting's check command. It only reads state; it never changes anything.
func (c Checker) Check(ctx context.Context, setting Setting) Status {
	if !setting.MacOS.Supports(c.MacOS) {
		return Status{State: Unsupported}
	}
	if setting.Check.RequiresAdmin && !privilege.Active(ctx) {
		return Status{State: NeedsAdmin}
	}
	if setting.RequiresFullDiskAccess && !fulldisk.Granted() {
		return Status{State: NeedsFullDiskAccess}
	}
	ctx, cancel := context.WithTimeout(ctx, checkTimeout)
	defer cancel()
	if !available(ctx, setting.Check) {
		return Status{State: Unsupported}
	}
	result := shell.Run(ctx, shell.Command{Script: setting.Check.Command, AsAdmin: setting.Check.RequiresAdmin})
	status := Status{State: NotApplied, Output: result.Output, Stderr: result.Stderr}
	if result.Err != nil {
		status.Error = result.Err.Error()
		return status
	}
	if setting.Check.Match.Matches(result.Output) {
		status.State = Applied
	}
	return status
}

// available runs the optional check.available command, e.g. whether the Mac has Touch ID.
func available(ctx context.Context, check Check) bool {
	return check.Available == "" || shell.Run(ctx, shell.Command{Script: check.Available}).Err == nil
}
