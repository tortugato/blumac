package apps

import (
	"encoding/json"
	"path/filepath"
	"strings"
)

// caskArtifacts reads what a cask installs and how it is removed: the app
// bundle's path and whether installing or removing needs sudo.
func caskArtifacts(artifacts []map[string]json.RawMessage) Status {
	var status Status
	for _, artifact := range artifacts {
		switch {
		case artifact["app"] != nil:
			status.AppPath = appTarget(artifact)
		case artifact["pkg"] != nil || artifact["installer"] != nil:
			status.InstallAdmin = true
		case artifact["uninstall"] != nil:
			status.RemoveAdmin = status.RemoveAdmin || directivesNeedAdmin(artifact["uninstall"])
		case artifact["zap"] != nil:
			status.RemoveAdmin = status.RemoveAdmin || directivesNeedAdmin(artifact["zap"])
		}
	}
	// A package installed with sudo also leaves a receipt that only sudo removes.
	status.RemoveAdmin = status.RemoveAdmin || status.InstallAdmin
	return status
}

// appTarget is where the app bundle goes: brew's "target", or /Applications/<name>.
func appTarget(artifact map[string]json.RawMessage) string {
	var target string
	if json.Unmarshal(artifact["target"], &target) == nil && target != "" {
		return target
	}
	var names []json.RawMessage
	var name string
	if json.Unmarshal(artifact["app"], &names) == nil && len(names) > 0 && json.Unmarshal(names[0], &name) == nil {
		return filepath.Join("/Applications", name)
	}
	return ""
}

// directivesNeedAdmin reports whether uninstall or zap steps run with sudo: system services,
// package receipts, kernel extensions, scripts marked sudo, deleted files (brew always deletes
// with sudo) and folders outside the home folder. Trashed files don't count: brew moves them
// to the Trash without sudo and only warns about any it can't move.
func directivesNeedAdmin(raw json.RawMessage) bool {
	var directives []map[string]json.RawMessage
	if json.Unmarshal(raw, &directives) != nil {
		return true // unknown format: ask for admin rights rather than fail halfway
	}
	for _, directive := range directives {
		for key, value := range directive {
			if needsAdmin(key, value) {
				return true
			}
		}
	}
	return false
}

func needsAdmin(key string, value json.RawMessage) bool {
	switch key {
	case "launchctl", "pkgutil", "kext":
		return true
	case "script", "early_script":
		var script struct {
			Sudo bool `json:"sudo"`
		}
		return json.Unmarshal(value, &script) == nil && script.Sudo
	case "delete":
		return len(stringList(value)) > 0
	case "rmdir":
		for _, path := range stringList(value) {
			if strings.HasPrefix(path, "/") {
				return true
			}
		}
	}
	return false
}

// stringList reads a JSON string or list of strings.
func stringList(raw json.RawMessage) []string {
	var list []string
	if json.Unmarshal(raw, &list) == nil {
		return list
	}
	var single string
	if json.Unmarshal(raw, &single) == nil {
		return []string{single}
	}
	return nil
}
