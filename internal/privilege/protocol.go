package privilege

import (
	"errors"
	"strconv"
	"time"
)

// HelperArg is the first argument that starts blumac as the admin helper.
const HelperArg = "__blumac-admin-helper"

// helperFD is where the helper finds its end of the connection to blumac (ExtraFiles[0]).
const helperFD = 3

// What blumac asks the helper to do.
const (
	opLogin   = "login"   // sudo -v on the pseudo-terminal: Touch ID or the password
	opRefresh = "refresh" // sudo -n -v: is the login still valid, and keep it so
	opRun     = "run"     // sudo -n -- argv
)

// request is one line blumac sends to the helper.
type request struct {
	Op      string
	Argv    []string      `json:",omitempty"`
	Timeout time.Duration `json:",omitempty"` // 0: none
}

// reply is the helper's answer to a request.
type reply struct {
	Stdout string
	Stderr string
	Exit   int
	Error  string // sudo could not be started
}

// err explains a failed request, like exec does for a failed command.
func (r reply) err() error {
	switch {
	case r.Error != "":
		return errors.New(r.Error)
	case r.Exit != 0:
		return errors.New("exit status " + strconv.Itoa(r.Exit))
	}
	return nil
}
