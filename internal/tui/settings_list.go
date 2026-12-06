package tui

import (
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/tortugato/blumac/internal/settings"
)

const (
	// checkboxStart and checkboxEnd are where the checkbox of a row is: after the panel side and the cursor ("│ › ").
	checkboxStart = 4
	checkboxEnd   = 7
	// panelChrome is the width of a panel's sides and their padding ("│ " and " │").
	panelChrome = 4
	// minColumnWidth is the narrowest column; wider windows show the list in two columns.
	minColumnWidth = 60
	columnGap      = 4
)

// cell is one line of a column; setting is -1 for panel borders and dividers.
type cell struct {
	text    string
	setting int
}

// listLine is one line of the list, with one cell per column.
type listLine struct {
	cells []cell
}

// listLines lays out the sections in one column, or in two columns of about
// equal height when the window is wide enough. Sections are never split.
func (s settingsScreen) listLines() []listLine {
	sections := s.sections()
	if s.columnCount() == 1 {
		return sideBySide(stack(sections))
	}
	split := balancedSplit(sections)
	return sideBySide(stack(sections[:split]), stack(sections[split:]))
}

// sections draws one panel per section: the checks first, then one per group.
func (s settingsScreen) sections() [][]cell {
	var sections [][]cell
	for _, indices := range s.sectionIndices() {
		sections = append(sections, s.panel(indices))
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

// panel draws a section as a rounded box: "╭─ Firewall ──── 3/4 ─╮", the rows
// between "│ … │" with a dashed divider before the expert or optional ones, and the bottom border.
func (s settingsScreen) panel(indices []int) []cell {
	width := s.columnWidth()
	inner := width - panelChrome
	first := s.settings[indices[0]]
	title := groupStyle.Render(listHeading(first)) + headingNote(first)
	count := s.countText(indices)
	fill := strings.Repeat("─", max(width-lipgloss.Width(title)-lipgloss.Width(count)-8, 1))
	cells := []cell{{text: mutedStyle.Render("╭─ ") + title + " " + mutedStyle.Render(fill) + " " + count + mutedStyle.Render(" ─╮"), setting: -1}}
	side := mutedStyle.Render("│")
	divided := false
	for _, i := range indices {
		if isExtra(s.settings[i]) && !divided {
			divided = true
			cells = append(cells, cell{text: side + " " + fitWidth(divider(first, inner), inner) + " " + side, setting: -1})
		}
		cells = append(cells, cell{text: side + " " + fitWidth(s.row(i, inner), inner) + " " + side, setting: i})
	}
	return append(cells, cell{text: mutedStyle.Render("╰" + strings.Repeat("─", max(width-2, 0)) + "╯"), setting: -1})
}

// divider separates the main rows of a panel from the expert (or, for checks, optional) ones.
func divider(first settings.Setting, width int) string {
	label := "Expert"
	if first.Tier == settings.TierCheckOnly {
		label = "Optional"
	}
	return "  " + mutedStyle.Render("╌╌ ") + label + " " + mutedStyle.Render(strings.Repeat("╌", max(width-lipgloss.Width(label)-6, 0)))
}

// stack puts the panels of a column directly below each other.
func stack(sections [][]cell) []cell {
	return slices.Concat(sections...)
}

// balancedSplit returns how many sections go into the left column, so that the higher column is as low as possible.
func balancedSplit(sections [][]cell) int {
	best, bestHeight := len(sections), len(stack(sections))
	for split := 1; split < len(sections); split++ {
		if height := max(len(stack(sections[:split])), len(stack(sections[split:]))); height < bestHeight {
			best, bestHeight = split, height
		}
	}
	return best
}

// sideBySide joins columns into lines; a shorter column is filled with empty cells.
func sideBySide(columns ...[]cell) []listLine {
	height := 0
	for _, column := range columns {
		height = max(height, len(column))
	}
	lines := make([]listLine, height)
	for i := range lines {
		cells := make([]cell, len(columns))
		for c, column := range columns {
			cells[c] = cell{setting: -1}
			if i < len(column) {
				cells[c] = column[i]
			}
		}
		lines[i] = listLine{cells: cells}
	}
	return lines
}

func (s settingsScreen) columnCount() int {
	if s.width >= 2*minColumnWidth+columnGap {
		return 2
	}
	return 1
}

func (s settingsScreen) columnWidth() int {
	if s.columnCount() == 2 {
		return (s.width - columnGap) / 2
	}
	return s.width
}

// lineTexts renders the lines; in two columns every cell is cut or padded to the column width.
func (s settingsScreen) lineTexts(lines []listLine) []string {
	texts := make([]string, len(lines))
	for i, line := range lines {
		if len(line.cells) == 1 {
			texts[i] = line.cells[0].text
			continue
		}
		parts := make([]string, len(line.cells))
		for c, cell := range line.cells {
			parts[c] = fitWidth(cell.text, s.columnWidth())
		}
		texts[i] = strings.Join(parts, strings.Repeat(" ", columnGap))
	}
	return texts
}

// fitWidth cuts or pads text to exactly width cells.
func fitWidth(text string, width int) string {
	text = lipgloss.NewStyle().MaxWidth(width).Render(text)
	return text + strings.Repeat(" ", max(width-lipgloss.Width(text), 0))
}

// position returns the line and column of a setting in the list.
func position(lines []listLine, index int) (line, column int) {
	for l, entry := range lines {
		for c, cell := range entry.cells {
			if cell.setting == index {
				return l, c
			}
		}
	}
	return 0, 0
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
		hints = dotSeparator + hint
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
	case settings.NeedsAdmin:
		return "?"
	}
	return mutedStyle.Render("·") // checking
}

// cursorStep is how many settings a navigation key moves the cursor.
func (s settingsScreen) cursorStep(key string) int {
	switch key {
	case "up", "k":
		return -1
	case "down", "j":
		return 1
	case "pgup":
		return -s.list.height
	case "pgdown":
		return s.list.height
	case "home", "g":
		return -len(s.settings)
	case "end", "G":
		return len(s.settings)
	}
	return 0
}

// navigate moves the cursor with a key: ↑↓ through all settings in order, ←→ to the other column.
func (s settingsScreen) navigate(key string) settingsScreen {
	switch key {
	case "left", "h":
		return s.moveColumn(-1)
	case "right", "l":
		return s.moveColumn(1)
	}
	return s.moveCursor(s.cursorStep(key))
}

// moveCursor moves the cursor by step settings and scrolls it into view.
func (s settingsScreen) moveCursor(step int) settingsScreen {
	s.cursor = max(min(s.cursor+step, len(s.settings)-1), 0)
	lines := s.listLines()
	line, _ := position(lines, s.cursor)
	s.list = s.list.follow(line, len(lines))
	return s
}

// moveColumn moves the cursor to the row nearest to it in the column to the left or right.
func (s settingsScreen) moveColumn(direction int) settingsScreen {
	lines := s.listLines()
	line, column := position(lines, s.cursor)
	target := column + direction
	if target < 0 || target >= s.columnCount() {
		return s
	}
	for distance := range len(lines) {
		for _, candidate := range []int{line + distance, line - distance} {
			if candidate >= 0 && candidate < len(lines) && lines[candidate].cells[target].setting >= 0 {
				return s.moveCursor(lines[candidate].cells[target].setting - s.cursor)
			}
		}
	}
	return s
}

// clickRow handles a click on the list: the checkbox selects, a row moves the
// cursor there, and a click on the row under the cursor opens its details.
func (s settingsScreen) clickRow(x, y int) (screen, tea.Cmd) {
	lines := s.listLines()
	line, ok := s.list.lineAt(y, len(lines))
	stride := s.columnWidth() + columnGap
	column, x := x/stride, x%stride
	if !ok || column >= len(lines[line].cells) || x >= s.columnWidth() {
		return s, nil
	}
	index := lines[line].cells[column].setting
	switch {
	case index < 0:
		return s, nil
	case x >= checkboxStart && x < checkboxEnd:
		s.cursor = index
		return s.handleKey("space")
	case index == s.cursor:
		return s.handleKey("enter")
	}
	return s.moveCursor(index - s.cursor), nil
}
