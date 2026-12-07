package apps

import (
	"context"
	"os"
	"path/filepath"

	"github.com/tortugato/blumac/internal/shell"
)

// brewPaths are where the Homebrew installer puts brew: Apple silicon first, then Intel.
var brewPaths = []string{"/opt/homebrew/bin/brew", "/usr/local/bin/brew"}

// Brew runs the Homebrew command line tool.
type Brew struct {
	path string
}

// FindBrew returns the installed Homebrew, or false if there is none.
func FindBrew() (Brew, bool) {
	for _, path := range brewPaths {
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			return Brew{path: path}, true
		}
	}
	return Brew{}, false
}

// Path is where brew is installed.
func (brew Brew) Path() string { return brew.path }

// Run executes brew with args in a fixed environment and empty stdin. brew asks sudo
// with -A when SUDO_ASKPASS is set: if a step needs admin rights, sudo then fails
// instead of prompting on the terminal, where the prompt would break the screen.
func (brew Brew) Run(ctx context.Context, args ...string) shell.Result {
	argv := append([]string{"/usr/bin/env", "-i"}, brew.environment()...)
	argv = append(append(argv, "SUDO_ASKPASS=/usr/bin/false", brew.path), args...)
	return shell.Exec(ctx, argv)
}

// environment is all that brew gets: env -i drops the rest of the user's environment.
// Settings in Homebrew's own brew.env files still apply.
func (brew Brew) environment() []string {
	bin := filepath.Dir(brew.path)
	env := []string{
		"PATH=" + bin + ":" + filepath.Join(filepath.Dir(bin), "sbin") + ":/usr/bin:/bin:/usr/sbin:/sbin",
		"LANG=en_US.UTF-8",
		"HOMEBREW_NO_ANALYTICS=1",
		"HOMEBREW_NO_AUTO_UPDATE=1", // an install run updates once, explicitly
		"HOMEBREW_NO_ENV_HINTS=1",
		"HOMEBREW_NO_COLOR=1",
		"HOMEBREW_NO_EMOJI=1",
	}
	return append(env, userEnvironment("HOME", "USER", "LOGNAME", "TMPDIR")...)
}

// userEnvironment returns NAME=value for the variables that are set.
func userEnvironment(names ...string) []string {
	var env []string
	for _, name := range names {
		if value, ok := os.LookupEnv(name); ok {
			env = append(env, name+"="+value)
		}
	}
	return env
}
