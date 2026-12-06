package tui

import (
	"context"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/tortugato/blumac/internal/settings"
)

// maxParallelChecks limits how many check commands run at the same time.
const maxParallelChecks = 8

// settingsScreen lists every setting by group with its live status (read-only for now).
type settingsScreen struct {
	settings []settings.Setting
	statuses []settings.Status
	checker  settings.Checker
	scroll   scroller
}

// statusMsg carries the result of one status check.
type statusMsg struct {
	index  int
	status settings.Status
}

func newSettingsScreen(catalog []settings.Setting, checker settings.Checker) screen {
	return settingsScreen{
		settings: catalog,
		statuses: make([]settings.Status, len(catalog)), // all start as Checking
		checker:  checker,
	}
}

func (s settingsScreen) Title() string { return "Settings" }

func (s settingsScreen) Help() string { return "↑↓ scroll" }

// Init runs all status checks in the background, a few at a time.
func (s settingsScreen) Init() tea.Cmd {
	limit := make(chan struct{}, maxParallelChecks)
	cmds := make([]tea.Cmd, len(s.settings))
	for i, setting := range s.settings {
		cmds[i] = func() tea.Msg {
			limit <- struct{}{}
			defer func() { <-limit }()
			return statusMsg{index: i, status: s.checker.Check(context.Background(), setting)}
		}
	}
	return tea.Batch(cmds...)
}

func (s settingsScreen) Update(msg tea.Msg) (screen, tea.Cmd) {
	if msg, ok := msg.(statusMsg); ok {
		s.statuses[msg.index] = msg.status
		return s, nil
	}
	s.scroll = s.scroll.update(msg, len(s.lines()))
	return s, nil
}

func (s settingsScreen) View() string {
	return s.scroll.view(s.lines())
}

// lines renders the summary and the grouped list, one entry per line.
func (s settingsScreen) lines() []string {
	lines := []string{s.summary()}
	group := ""
	for i, setting := range s.settings {
		if setting.Group != group {
			group = setting.Group
			lines = append(lines, "", groupStyle.Render(group))
		}
		lines = append(lines, settingLine(setting, s.statuses[i]))
	}
	return lines
}

// summary counts applied settings per tier, e.g. "Recommended 18/21 · Expert 6/13 · Checks 7/7".
// Optional checks are left out: a failed optional check is not a problem.
func (s settingsScreen) summary() string {
	tiers := []struct{ tier, label string }{
		{settings.TierRecommended, "Recommended"},
		{settings.TierExpert, "Expert"},
		{settings.TierCheckOnly, "Checks"},
	}
	parts := make([]string, 0, len(tiers)+1)
	for _, tier := range tiers {
		applied, total := s.count(tier.tier)
		parts = append(parts, tier.label+" "+strconv.Itoa(applied)+"/"+strconv.Itoa(total))
	}
	if checking := s.checking(); checking > 0 {
		parts = append(parts, "checking "+strconv.Itoa(checking)+"…")
	}
	return mutedStyle.Render(strings.Join(parts, " · "))
}

func (s settingsScreen) count(tier string) (applied, total int) {
	for i, setting := range s.settings {
		if setting.Tier == tier && !setting.Optional {
			total++
			if s.statuses[i].State == settings.Applied {
				applied++
			}
		}
	}
	return applied, total
}

func (s settingsScreen) checking() int {
	count := 0
	for _, status := range s.statuses {
		if status.State == settings.Checking {
			count++
		}
	}
	return count
}

// settingLine renders "  ✓ Title" plus a hint for expert, check-only and unusual states.
func settingLine(setting settings.Setting, status settings.Status) string {
	line := "  " + stateIcon(setting, status.State) + " " + setting.Title
	var hints []string
	switch setting.Tier {
	case settings.TierExpert:
		hints = append(hints, "expert")
	case settings.TierCheckOnly:
		hints = append(hints, "check only")
	}
	if setting.Optional {
		hints = append(hints, "optional")
	}
	switch status.State {
	case settings.Unsupported:
		hints = append(hints, "not available on this macOS")
	case settings.NeedsAdmin:
		hints = append(hints, "needs admin to check")
	}
	if len(hints) > 0 {
		line += mutedStyle.Render(" · " + strings.Join(hints, " · "))
	}
	return line
}

// stateIcon: ✓ applied, ✗ recommended or check-only not met, ○ expert or optional setting not applied.
func stateIcon(setting settings.Setting, state settings.State) string {
	switch state {
	case settings.Applied:
		return appliedStyle.Render("✓")
	case settings.NotApplied:
		if setting.Tier == settings.TierExpert || setting.Optional {
			return mutedStyle.Render("○")
		}
		return notAppliedStyle.Render("✗")
	case settings.Unsupported:
		return mutedStyle.Render("–")
	case settings.NeedsAdmin:
		return mutedStyle.Render("?")
	}
	return mutedStyle.Render("·") // checking
}
