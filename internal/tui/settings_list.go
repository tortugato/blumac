package tui

import (
	"slices"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/tortugato/blumac/internal/settings"
)

// listLines lays out the settings in panels, one per section.
func (s settingsScreen) listLines() []listLine {
	return s.layout(s.panelSections(), s.row)
}

// panelSections makes one panel per section: the checks first, then one per group,
// with the expert (or, for checks, optional) settings below a divider.
func (s settingsScreen) panelSections() []panelSection {
	var sections []panelSection
	for _, indices := range s.sectionIndices() {
		first := s.settings[indices[0]]
		label := "Expert"
		if first.Tier == settings.TierCheckOnly {
			label = "Optional"
		}
		sections = append(sections, panelSection{
			heading:      groupStyle.Render(listHeading(first)) + headingNote(first),
			count:        s.countText(indices),
			items:        indices,
			dividerAt:    slices.IndexFunc(indices, func(i int) bool { return isExtra(s.settings[i]) }),
			dividerLabel: label,
		})
	}
	return sections
}

// sectionIndices groups the settings, which are already in list order, by heading.
func (s settingsScreen) sectionIndices() [][]int {
	var sections [][]int
	for i, setting := range s.settings {
		if i == 0 || listHeading(setting) != listHeading(s.settings[i-1]) {
			sections = append(sections, nil)
		}
		sections[len(sections)-1] = append(sections[len(sections)-1], i)
	}
	return sections
}

// listHeading is the section of a setting: check-only settings share one section.
func listHeading(setting settings.Setting) string {
	if setting.Tier == settings.TierCheckOnly {
		return "Checks"
	}
	return setting.Group
}

func headingNote(setting settings.Setting) string {
	if setting.Tier == settings.TierCheckOnly {
		return "  read-only, change in System Settings"
	}
	return ""
}

// row renders "› [x] ✓ Title · hints" to fit width. Checks have no checkbox, so they
// do not look like unticked settings; the title is cut with "…" when needed.
func (s settingsScreen) row(index, width int) string {
	setting, status := s.settings[index], s.statuses[index]
	cursor := "  "
	if index == s.cursor {
		cursor = cursorStyle.Render("›") + " "
	}
	checkbox := ""
	if setting.Tier != settings.TierCheckOnly {
		checkbox = s.checkbox(index) + " "
	}
	hints := ""
	if hint := stateHint(status); hint != "" {
		hints = dotSeparator + noticeStyle.Render(hint) // needs an action: yellow, like other hints
	}
	if setting.LowersSecurity() {
		hints = " " + warningMark + hints
	}
	room := width - lipgloss.Width(cursor+checkbox+hints) - 2 // icon and space
	title := ellipsis(setting.DisplayTitle(status.State), room)
	if index == s.cursor {
		title = cursorStyle.Render(title)
	}
	return cursor + checkbox + s.rowIcon(index) + " " + title + hints
}

// rowIcon is the state icon, or a yellow marker while the setting is being changed.
func (s settingsScreen) rowIcon(index int) string {
	if s.run != nil && s.run.next < len(s.run.queue) && s.run.queue[s.run.next] == index {
		return noticeStyle.Render("◌")
	}
	return stateIcon(s.settings[index], s.statuses[index].State)
}

// checkbox: faint when not selected (decoration), blue when selected, empty when it cannot be selected.
func (s settingsScreen) checkbox(index int) string {
	setting, status := s.settings[index], s.statuses[index]
	switch {
	case !selectable(setting, status):
		return "   "
	case s.selection.has(setting, status):
		return cursorStyle.Render("[x]")
	}
	return mutedStyle.Render("[ ]")
}

// stateHint explains unusual states; tiers are shown by the panel dividers.
func stateHint(status settings.Status) string {
	switch status.State {
	case settings.Unsupported:
		return "not available on this Mac"
	case settings.NeedsAdmin:
		return "needs admin to check"
	case settings.NeedsFullDiskAccess:
		return "needs Full Disk Access to check"
	}
	return ""
}

// ellipsis cuts text to width, ending with "…".
func ellipsis(text string, width int) string {
	if lipgloss.Width(text) <= width {
		return text
	}
	runes := []rune(text)
	return string(runes[:max(min(width-1, len(runes)), 0)]) + "…"
}

// stateIcon: ✓ applied, ✗ required setting not met, ○ expert, tweak or optional setting not applied.
func stateIcon(setting settings.Setting, state settings.State) string {
	switch state {
	case settings.Applied:
		return appliedStyle.Render("✓")
	case settings.NotApplied:
		if !setting.Required() {
			return "○"
		}
		return notAppliedStyle.Render("✗")
	case settings.Unsupported:
		return mutedStyle.Render("–")
	case settings.NeedsAdmin, settings.NeedsFullDiskAccess:
		return noticeStyle.Render("?")
	}
	return mutedStyle.Render("·") // checking
}

// moveCursor moves the cursor by step settings and scrolls it into view.
func (s settingsScreen) moveCursor(step int) settingsScreen {
	s.panelList = s.panelList.moveCursor(step, len(s.settings), s.listLines())
	return s
}

// clickRow handles a click on the list: the checkbox selects, a row moves the
// cursor there, and a click on the row under the cursor opens its details.
func (s settingsScreen) clickRow(x, y int) (screen, tea.Cmd) {
	index, hit := s.click(x, y, s.listLines())
	switch hit {
	case clickedCheckbox:
		s.cursor = index
		return s.handleKey("space")
	case clickedCursorRow:
		return s.handleKey("enter")
	case clickedOtherRow:
		return s.moveCursor(index - s.cursor), nil
	}
	return s, nil
}
