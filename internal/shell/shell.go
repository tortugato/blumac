// Package shell runs catalog commands in a fixed, minimal environment.
package shell

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"strings"

	"github.com/tortugato/blumac/internal/privilege"
)

// systemPath contains only system tools, so Homebrew or GNU coreutils
// in the user's PATH cannot change what a command does or prints.
const systemPath = "PATH=/usr/bin:/bin:/usr/sbin:/sbin"

// Command is one catalog command (check, apply or revert).
type Command struct {
	Script  string
	AsAdmin bool     // run as root through the sudo session
	Env     []string // extra KEY=value pairs, e.g. BLUMAC_PREVIOUS
}

// Result is the outcome of a command. Output is the trimmed stdout.
type Result struct {
	Output string
	Stderr string
	Err    error
}

// Run executes the script with /bin/sh -e. Stdin is empty, so a command
// can never wait for input.
func Run(ctx context.Context, command Command) Result {
	argv := append([]string{"/usr/bin/env", "-i"}, environment(command)...)
	argv = append(argv, "/bin/sh", "-ec", command.Script)
	if command.AsAdmin {
		return execAsAdmin(ctx, argv)
	}
	return Exec(ctx, argv)
}

// execAsAdmin runs argv as root with blumac's sudo login (the admin helper's), or with
// sudo -n in blumac's terminal when there is no helper. It never prompts.
func execAsAdmin(ctx context.Context, argv []string) Result {
	output, ok := privilege.Run(ctx, argv)
	if !ok {
		return Exec(ctx, privilege.Wrap(argv))
	}
	return Result{Output: strings.TrimSpace(output.Stdout), Stderr: strings.TrimSpace(output.Stderr), Err: output.Err}
}

// Exec runs argv with empty stdin and returns its trimmed output.
func Exec(ctx context.Context, argv []string) Result {
	cmd := exec.CommandContext(ctx, argv[0], argv[1:]...) // #nosec G204 -- commands come from the embedded catalogs
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	return Result{
		Output: strings.TrimSpace(stdout.String()),
		Stderr: strings.TrimSpace(stderr.String()),
		Err:    err,
	}
}

// environment is the complete environment of a command: env -i drops everything else.
func environment(command Command) []string {
	env := []string{systemPath, "LC_ALL=C"}
	if !command.AsAdmin {
		if home, err := os.UserHomeDir(); err == nil {
			env = append(env, "HOME="+home)
		}
	}
	return append(env, command.Env...)
}
