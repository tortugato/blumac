package apps

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/tortugato/blumac/internal/shell"
)

// leftoverFolders are the folders in ~/Library where apps keep settings, caches and data.
var leftoverFolders = []string{
	"Application Scripts",
	"Application Support",
	"Caches",
	"Containers",
	"Cookies",
	"Group Containers",
	"HTTPStorages",
	"LaunchAgents",
	"Logs",
	"Preferences",
	"Preferences/ByHost",
	"Saved Application State",
	"WebKit",
}

// leftoverSuffixes are cut from a file name before it is compared with the app.
var leftoverSuffixes = []string{".plist", ".savedState", ".binarycookies"}

// AppBundle is what identifies an app's files: its bundle ID, e.g. org.mozilla.firefox,
// and the name of its bundle without ".app", e.g. Firefox.
type AppBundle struct {
	ID   string
	Name string
}

// ReadBundle reads the identity of the app bundle at path; read it before the app is removed.
func ReadBundle(ctx context.Context, path string) AppBundle {
	bundle := AppBundle{Name: strings.TrimSuffix(filepath.Base(path), ".app")}
	plist := filepath.Join(path, "Contents", "Info.plist")
	result := shell.Exec(ctx, []string{"/usr/bin/plutil", "-extract", "CFBundleIdentifier", "raw", "-o", "-", plist})
	if result.Err == nil {
		bundle.ID = result.Output
	}
	return bundle
}

// bundleIDPattern matches names that can be a bundle ID, e.g. com.brave.Browser.beta.
var bundleIDPattern = regexp.MustCompile(`^[A-Za-z0-9-]+(\.[A-Za-z0-9-]+)+$`)

// Leftovers lists the entries of the leftover folders in library (the user's ~/Library) that
// belong to the app. A name that only starts or ends with the bundle ID is left out when
// isApp says it is the bundle ID of another app: com.brave.Browser.beta is Brave Beta.
// Folders that cannot be read, e.g. without Full Disk Access, are skipped.
func Leftovers(library string, bundle AppBundle, isApp func(bundleID string) bool) []string {
	var found []string
	for _, folder := range leftoverFolders {
		entries, err := os.ReadDir(filepath.Join(library, folder))
		if err != nil {
			continue
		}
		for _, entry := range entries {
			name := trimLeftoverSuffix(entry.Name())
			if bundle.owns(name) && (name == bundle.ID || !bundleIDPattern.MatchString(name) || !isApp(name)) {
				found = append(found, filepath.Join(library, folder, entry.Name()))
			}
		}
	}
	return found
}

func trimLeftoverSuffix(name string) string {
	for _, suffix := range leftoverSuffixes {
		name = strings.TrimSuffix(name, suffix)
	}
	return name
}

// owns reports whether a file or folder name (without suffix) belongs to the app: it is the
// bundle ID (e.g. org.mozilla.firefox.plist), starts with it (….ShipIt.<UUID>.plist), ends with
// it (a group container <team>.<bundle ID>), or is the app's name (Application Support/Firefox).
func (bundle AppBundle) owns(name string) bool {
	id := bundle.ID
	switch {
	case id != "" && (name == id || strings.HasPrefix(name, id+".") || strings.HasSuffix(name, "."+id)):
		return true
	case bundle.Name != "" && strings.EqualFold(name, bundle.Name):
		return true
	}
	return false
}

// IsApp asks Spotlight whether an app with the bundle ID is on the Mac.
func IsApp(ctx context.Context, bundleID string) bool {
	query := "kMDItemCFBundleIdentifier == '" + bundleID + "'" // bundleIDPattern allows no quotes
	result := shell.Exec(ctx, []string{"/usr/bin/mdfind", query})
	return result.Err == nil && result.Output != ""
}

// MoveToTrash moves a file or folder to the user's Trash, from where it can be put back.
func MoveToTrash(ctx context.Context, path string) error {
	return commandError(shell.Exec(ctx, []string{"/usr/bin/trash", "-s", path}))
}
