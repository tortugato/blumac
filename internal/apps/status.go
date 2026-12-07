package apps

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// State is whether an app is installed.
type State int

const (
	Checking         State = iota // brew has not answered yet
	Installed                     // installed with Homebrew
	InstalledOutside              // the app is there, but Homebrew did not install it
	NotInstalled
	Unavailable // Homebrew does not offer the package (any more)
	NoHomebrew  // Homebrew is missing, so the state is unknown
)

// Status is what brew knows about an app.
type Status struct {
	State   State
	Version string // installed version
	AppPath string // where a cask puts its app bundle, e.g. /Applications/Firefox.app
	// InstallAdmin and RemoveAdmin: installing or removing runs steps with sudo,
	// e.g. a .pkg installer, a system service or files outside the home folder.
	InstallAdmin bool
	RemoveAdmin  bool
	Error        string
}

// maxParallelLookups limits brew processes when packages are looked up one by one.
const maxParallelLookups = 8

// Statuses looks up all apps with brew, in one call for the casks and one for the formulae.
func (brew Brew) Statuses(ctx context.Context, apps []App) []Status {
	statuses := make([]Status, len(apps))
	for _, cask := range []bool{true, false} {
		var group []int
		for i, app := range apps {
			if app.IsCask() == cask {
				group = append(group, i)
			}
		}
		brew.lookUp(ctx, apps, group, statuses)
	}
	return statuses
}

// lookUp fills in the statuses of the apps at indices. If brew fails for the
// whole group, e.g. because one package was removed, it asks for each one alone.
func (brew Brew) lookUp(ctx context.Context, apps []App, indices []int, statuses []Status) {
	if len(indices) == 0 {
		return
	}
	found, err := brew.info(ctx, apps, indices)
	if err != nil && len(indices) > 1 {
		limit := make(chan struct{}, maxParallelLookups)
		var wait sync.WaitGroup
		for _, i := range indices {
			wait.Go(func() {
				limit <- struct{}{}
				defer func() { <-limit }()
				brew.lookUp(ctx, apps, []int{i}, statuses)
			})
		}
		wait.Wait()
		return
	}
	for _, i := range indices {
		status, ok := found[apps[i].Package()]
		switch {
		case err != nil:
			status = Status{State: Unavailable, Error: err.Error()}
		case !ok:
			status = Status{State: Unavailable}
		}
		statuses[i] = status
	}
}

// info runs brew info for the apps at indices, which are all casks or all formulae.
func (brew Brew) info(ctx context.Context, apps []App, indices []int) (map[string]Status, error) {
	args := []string{"info", "--json=v2", apps[indices[0]].kindFlag()}
	for _, i := range indices {
		args = append(args, apps[i].Package())
	}
	result := brew.Run(ctx, args...)
	if result.Err != nil {
		return nil, errors.New(firstLine(result.Stderr, result.Err))
	}
	return parseInfo([]byte(result.Output), findApp)
}

// findApp looks for an app bundle installed without Homebrew: at the cask's target, or by
// its name in /Applications or ~/Applications (brew reports the default folder for casks it
// has not installed, even when its appdir is another one). It returns the path, or "".
func findApp(target string) string {
	candidates := []string{target, filepath.Join("/Applications", filepath.Base(target))}
	if home, err := os.UserHomeDir(); err == nil {
		candidates = append(candidates, filepath.Join(home, "Applications", filepath.Base(target)))
	}
	for _, path := range candidates {
		if _, err := os.Stat(path); err == nil {
			return path
		}
	}
	return ""
}

func firstLine(text string, fallback error) string {
	if line, _, _ := strings.Cut(strings.TrimSpace(text), "\n"); line != "" {
		return strings.TrimPrefix(line, "Error: ")
	}
	return fallback.Error()
}

// brewInfo is the part of `brew info --json=v2` that blumac reads.
type brewInfo struct {
	Formulae []struct {
		Name      string `json:"name"`
		Disabled  bool   `json:"disabled"`
		Installed []struct {
			Version string `json:"version"`
		} `json:"installed"`
	} `json:"formulae"`
	Casks []struct {
		Token     string                       `json:"token"`
		Disabled  bool                         `json:"disabled"`
		Installed *string                      `json:"installed"`
		Artifacts []map[string]json.RawMessage `json:"artifacts"`
	} `json:"casks"`
}

// parseInfo turns brew's JSON into a status per package name. findApp returns
// where an app bundle that Homebrew did not install is, or "".
func parseInfo(data []byte, findApp func(target string) string) (map[string]Status, error) {
	var info brewInfo
	if err := json.Unmarshal(data, &info); err != nil {
		return nil, err
	}
	statuses := map[string]Status{}
	for _, formula := range info.Formulae {
		status := Status{State: NotInstalled}
		if n := len(formula.Installed); n > 0 {
			status = Status{State: Installed, Version: formula.Installed[n-1].Version}
		} else if formula.Disabled {
			status.State = Unavailable
		}
		statuses[formula.Name] = status
	}
	for _, cask := range info.Casks {
		status := caskArtifacts(cask.Artifacts)
		switch {
		case cask.Installed != nil:
			status.State, status.Version = Installed, *cask.Installed
		case status.AppPath != "" && findApp(status.AppPath) != "":
			status.State, status.AppPath = InstalledOutside, findApp(status.AppPath)
		case cask.Disabled:
			status.State = Unavailable
		default:
			status.State = NotInstalled
		}
		statuses[cask.Token] = status
	}
	return statuses, nil
}
