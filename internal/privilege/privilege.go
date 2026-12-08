// Package privilege manages admin rights: one sudo login for the settings tabs, kept
// alive while blumac runs. The login happens in a helper process on a pseudo-terminal
// that blumac owns, so sudo asks for Touch ID or the password while blumac keeps the screen.
package privilege

import (
	"context"
	"os/exec"
	"time"
)

// sudoPath is sudo; tests use a stand-in.
var sudoPath = "/usr/bin/sudo"

// keepAliveInterval refreshes the login well within sudo's default timeout of 5 minutes.
const keepAliveInterval = time.Minute

// Active reports whether a sudo login exists, without prompting: the helper's, or else
// one from the terminal blumac runs in.
func Active(ctx context.Context) bool {
	if h := current(); h != nil {
		return h.ask(ctx, request{Op: opRefresh}) == nil
	}
	return exec.CommandContext(ctx, sudoPath, "-n", "-v").Run() == nil
}

// KeepAlive refreshes the sudo login every minute until ctx is done.
func KeepAlive(ctx context.Context) {
	ticker := time.NewTicker(keepAliveInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			Active(ctx)
		}
	}
}

// Wrap returns argv prefixed so that it runs as root without prompting;
// it fails instead if there is no sudo login.
func Wrap(argv []string) []string {
	return append([]string{sudoPath, "-n", "--"}, argv...)
}
