package tui

import (
	"maps"

	"github.com/tortugato/blumac/internal/settings"
)

// preset decides which settings are selected.
type preset int

const (
	presetRecommended preset = iota // recommended settings that are not applied
	presetExpert                    // recommended and expert settings that are not applied
	presetNone                      // nothing
	presetCustom                    // chosen by the user
)

func (p preset) String() string {
	return [...]string{"Recommended", "Expert", "None", "Custom"}[p]
}

// selection is the set of settings to apply or revert. For the presets it follows
// the live status, so settings drop out once they are applied.
type selection struct {
	preset preset
	custom map[string]bool // setting IDs, used by presetCustom
}

// selectable reports whether a setting can be selected: it can change and exists on this macOS.
func selectable(setting settings.Setting, status settings.Status) bool {
	return setting.Tier != settings.TierCheckOnly && status.State != settings.Unsupported
}

// has reports whether a setting is selected.
func (sel selection) has(setting settings.Setting, status settings.Status) bool {
	if !selectable(setting, status) {
		return false
	}
	notApplied := status.State == settings.NotApplied
	switch sel.preset {
	case presetRecommended:
		return notApplied && setting.Tier == settings.TierRecommended
	case presetExpert:
		return notApplied && (setting.Tier == settings.TierRecommended || setting.Tier == settings.TierExpert)
	case presetCustom:
		return sel.custom[setting.ID]
	}
	return false
}

// next switches to the next preset: Recommended → Expert → None → Recommended.
// Custom goes back to Recommended.
func (sel selection) next() selection {
	switch sel.preset {
	case presetRecommended:
		return selection{preset: presetExpert}
	case presetExpert:
		return selection{preset: presetNone}
	}
	return selection{preset: presetRecommended}
}

// toggle selects or unselects one setting; the selection becomes custom.
func (sel selection) toggle(all []settings.Setting, statuses []settings.Status, index int) selection {
	if !selectable(all[index], statuses[index]) {
		return sel
	}
	custom := maps.Clone(sel.custom)
	if sel.preset != presetCustom {
		custom = map[string]bool{}
		for i, setting := range all {
			if sel.has(setting, statuses[i]) {
				custom[setting.ID] = true
			}
		}
	}
	id := all[index].ID
	if custom[id] {
		delete(custom, id)
	} else {
		custom[id] = true
	}
	return selection{preset: presetCustom, custom: custom}
}
