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

// Helpers are shell functions every catalog script can use (docs/SPEC.md §5):
//
//	defaults_or FALLBACK ARGS...  runs `defaults ARGS`; prints FALLBACK only when the key or
//	                              domain does not exist and fails on any other error, so a
//	                              check never mistakes a failure for the macOS default.
//	previous_line N               prints line N of $BLUMAC_PREVIOUS (the check output before the change).
//	refuse_link PATH              fails if PATH is a symlink or has other hard links, so root never
//	                              writes through a link planted in a folder others can write.
//	restore_pmset KEY...          restores the "<source> <key> <value>" lines in $BLUMAC_PREVIOUS
//	                              for these pmset keys; without a record sets them to 1 (macOS default).
const Helpers = `defaults_or() {
	fallback=$1
	shift
	if value=$(defaults "$@" 2>&1); then
		printf '%s\n' "$value"
		return 0
	fi
	case $value in
	*"Could not find key"* | *"does not exist"* | *"Domain "*" not found"*) printf '%s\n' "$fallback" ;;
	*) printf '%s\n' "$value" >&2; return 1 ;;
	esac
}
previous_line() { printf '%s\n' "${BLUMAC_PREVIOUS:-}" | sed -n "$1p"; }
restore_pmset() {
	if [ -z "${BLUMAC_PREVIOUS:-}" ]; then
		for key; do pmset -a "$key" 1; done
		return 0
	fi
	printf '%s\n' "$BLUMAC_PREVIOUS" | while read -r source key value; do
		case $source in Battery) flag=-b ;; AC) flag=-c ;; UPS) flag=-u ;; *) return 1 ;; esac
		case " $* " in *" $key "*) ;; *) return 1 ;; esac
		case $value in '' | *[!0-9]*) return 1 ;; esac
		pmset "$flag" "$key" "$value"
	done
}
refuse_link() {
	if [ -L "$1" ] || { [ -e "$1" ] && [ "$(stat -f %l "$1")" != 1 ]; }; then
		echo "refusing to write $1: it is a link" >&2
		return 1
	fi
}
`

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

// Run executes the script with /bin/sh -e after the Helpers. Stdin is empty,
// so a command can never wait for input.
func Run(ctx context.Context, command Command) Result {
	if _, err := os.UserHomeDir(); err != nil && !command.AsAdmin {
		return Result{Err: err} // without HOME, a path like $HOME/Library would point elsewhere
	}
	argv := append([]string{"/usr/bin/env", "-i"}, environment(command)...)
	argv = append(argv, "/bin/sh", "-ec", Helpers+command.Script)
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
