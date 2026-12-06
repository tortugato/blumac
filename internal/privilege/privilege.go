// Package privilege manages the sudo session: one password prompt,
// kept alive while blumac runs.
package privilege

import (
	"context"
	"os/exec"
	"time"
)

const (
	sudoPath          = "/usr/bin/sudo"
	keepAliveInterval = time.Minute // sudo's default timeout is 5 minutes
)

// prompt explains why sudo asks; %u is the user name.
const prompt = "blumac needs admin rights to change settings.\nPassword for %u: "

// Authenticate returns the command that asks for the admin password.
// Run it in the foreground (e.g. tea.ExecProcess); Touch ID works if it is
// enabled for sudo.
func Authenticate() *exec.Cmd {
	return exec.Command(sudoPath, "-v", "-p", prompt)
}

// Active reports whether a sudo session exists, without prompting.
func Active(ctx context.Context) bool {
	return exec.CommandContext(ctx, sudoPath, "-n", "-v").Run() == nil
}

// KeepAlive refreshes the sudo session every minute until ctx is done.
func KeepAlive(ctx context.Context) {
	ticker := time.NewTicker(keepAliveInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			_ = exec.CommandContext(ctx, sudoPath, "-n", "-v").Run()
		}
	}
}

// Wrap returns argv prefixed so that it runs as root without prompting;
// it fails instead if there is no sudo session.
func Wrap(argv []string) []string {
	return append([]string{sudoPath, "-n", "--"}, argv...)
}
