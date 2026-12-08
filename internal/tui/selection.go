package tui

import (
	"maps"
	"slices"

	"github.com/tortugato/blumac/internal/settings"
)

// preset decides which settings are selected.
type preset int

const (
	presetRecommended preset = iota // recommended settings that are not applied
	presetExpert                    // recommended and expert settings that are not applied
	presetNone                      // nothing
	presetAll                       // every setting of the tab that is not applied
	presetCustom                    // chosen by the user
)

func (p preset) String() string {
	return [...]string{"Recommended", "Expert", "None", "All", "Custom"}[p]
}

// selection is the set of settings to apply or revert. For the presets it follows
// the live status, so settings drop out once they are applied.
type selection struct {
	preset preset
	custom map[string]bool // setting IDs, used by presetCustom
}

// selectable reports whether a setting can be selected: it can change and is available on this Mac.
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
	case presetExpert: // never a setting that lowers security: those are picked by hand
		return notApplied && (setting.Tier == settings.TierRecommended || setting.Tier == settings.TierExpert) &&
			!setting.LowersSecurity()
	case presetAll:
		return notApplied
	case presetCustom:
		return sel.custom[setting.ID]
	}
	return false
}

// next switches to the preset after the current one in presets, e.g.
// Recommended → Expert → None → Recommended. Custom goes back to the first.
func (sel selection) next(presets []preset) selection {
	current := slices.Index(presets, sel.preset) // -1 for Custom
	return selection{preset: presets[(current+1)%len(presets)]}
}

// toggle selects or unselects one setting; the selection becomes custom.
func (sel selection) toggle(all []settings.Setting, statuses []settings.Status, index int) selection {
	if !selectable(all[index], statuses[index]) {
		return sel
	}
	var selected []string
	for i, setting := range all {
		if sel.has(setting, statuses[i]) {
			selected = append(selected, setting.ID)
		}
	}
	return sel.toggleID(all[index].ID, selected)
}

// toggleID selects or unselects one item by its ID. selected are the IDs selected now:
// they become the custom selection when a preset was active.
func (sel selection) toggleID(id string, selected []string) selection {
	custom := maps.Clone(sel.custom)
	if sel.preset != presetCustom {
		custom = map[string]bool{}
		for _, selectedID := range selected {
			custom[selectedID] = true
		}
	}
	if custom[id] {
		delete(custom, id)
	} else {
		custom[id] = true
	}
	return selection{preset: presetCustom, custom: custom}
}
