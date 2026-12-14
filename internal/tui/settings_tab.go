package tui

import (
	"slices"

	tea "charm.land/bubbletea/v2"

	"github.com/tortugato/blumac/internal/settings"
)

// settingsTab is one tab built on the settings screen: its title, which tiers
// of the catalog it lists and the presets that its preset button cycles through.
type settingsTab struct {
	title   string
	tiers   []string
	presets []preset // the first one is selected at the start
}

var (
	securityTab = settingsTab{
		title:   "Settings",
		tiers:   []string{settings.TierRecommended, settings.TierExpert, settings.TierCheckOnly},
		presets: []preset{presetRecommended, presetExpert, presetNone},
	}
	// Tweaks are about looks and comfort, so nothing is selected until the user picks it.
	tweaksTab = settingsTab{
		title:   "Tweaks",
		tiers:   []string{settings.TierTweak},
		presets: []preset{presetNone, presetAll},
	}
)

// settingsOf returns the catalog entries that the tab lists.
func (tab settingsTab) settingsOf(catalog []settings.Setting) []settings.Setting {
	return slices.DeleteFunc(slices.Clone(catalog), func(setting settings.Setting) bool {
		return !slices.Contains(tab.tiers, setting.Tier)
	})
}

// ownedMsg is the result of a tab's background work. Messages reach every tab,
// so the owner makes sure only the tab that started the work handles it.
type ownedMsg struct {
	owner string
	msg   tea.Msg
}

// owned tags the message of cmd with this tab as its owner.
func (s settingsScreen) owned(cmd func() tea.Msg) tea.Cmd {
	return ownedBy(s.tab.title, cmd)
}

// ownedBy tags the message of cmd with the tab that started it.
func ownedBy(owner string, cmd func() tea.Msg) tea.Cmd {
	return func() tea.Msg { return ownedMsg{owner: owner, msg: cmd()} }
}

// handleOwned handles the results of this tab's background work.
func (s settingsScreen) handleOwned(msg ownedMsg) (screen, tea.Cmd) {
	if msg.owner != s.tab.title {
		return s, nil
	}
	switch inner := msg.msg.(type) {
	case statusMsg:
		s.statuses[inner.index] = inner.status
		return s, nil
	case fileChosenMsg:
		return s.fileChosen(inner), nil
	case accessPollMsg:
		return s.accessPolled(inner)
	case permissionsCheckedMsg:
		return s.permissionsChecked(inner)
	}
	return s.handleRunMsg(msg.msg)
}
