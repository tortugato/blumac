package tui

import (
	"slices"
	"strings"

	"charm.land/lipgloss/v2"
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

// cell is one line of a column; item is -1 for panel borders and dividers.
type cell struct {
	text string
	item int
}

// listLine is one line of the list, with one cell per column.
type listLine struct {
	cells []cell
}

// panelSection is one rounded panel of a list: a heading, a count in the top border
// and the rows of its items, with an optional dashed divider before some of them.
type panelSection struct {
	heading      string // rendered, may include a note
	count        string // rendered, e.g. "3/4", or "" for none
	items        []int
	dividerAt    int // position in items where the divider goes, or -1
	dividerLabel string
}

// panelList is a list of items in panels, in one or two columns, with a cursor and scrolling.
// Screens embed it and draw the rows themselves.
type panelList struct {
	cursor int // index of the item under the cursor
	list   scroller
	width  int
}

// layout lays out the sections in one column, or in two columns of about
// equal height when the window is wide enough. Sections are never split.
func (p panelList) layout(sections []panelSection, row func(item, width int) string) []listLine {
	panels := make([][]cell, len(sections))
	for i, section := range sections {
		panels[i] = section.panel(p.columnWidth(), row)
	}
	if p.columnCount() == 1 {
		return sideBySide(stack(panels))
	}
	split := balancedSplit(panels)
	return sideBySide(stack(panels[:split]), stack(panels[split:]))
}

// panel draws a section as a rounded box: "╭─ Firewall ──── 3/4 ─╮", the rows
// between "│ … │" with the divider, and the bottom border.
func (section panelSection) panel(width int, row func(item, width int) string) []cell {
	inner := width - panelChrome
	count := ""
	if section.count != "" {
		count = " " + section.count + " "
	}
	fill := strings.Repeat("─", max(width-lipgloss.Width(section.heading)-lipgloss.Width(count)-6, 1))
	cells := []cell{{text: mutedStyle.Render("╭─ ") + section.heading + " " + mutedStyle.Render(fill) + count + mutedStyle.Render("─╮"), item: -1}}
	side := mutedStyle.Render("│")
	for n, item := range section.items {
		if n == section.dividerAt {
			cells = append(cells, cell{text: side + " " + fitWidth(divider(section.dividerLabel, inner), inner) + " " + side, item: -1})
		}
		cells = append(cells, cell{text: side + " " + fitWidth(row(item, inner), inner) + " " + side, item: item})
	}
	return append(cells, cell{text: mutedStyle.Render("╰" + strings.Repeat("─", max(width-2, 0)) + "╯"), item: -1})
}

// divider separates the main rows of a panel from the others, e.g. the expert settings.
func divider(label string, width int) string {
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
			cells[c] = cell{item: -1}
			if i < len(column) {
				cells[c] = column[i]
			}
		}
		lines[i] = listLine{cells: cells}
	}
	return lines
}

func (p panelList) columnCount() int {
	if p.width >= 2*minColumnWidth+columnGap {
		return 2
	}
	return 1
}

func (p panelList) columnWidth() int {
	if p.columnCount() == 2 {
		return (p.width - columnGap) / 2
	}
	return p.width
}

// moveHelp describes the arrow keys of the list.
func (p panelList) moveHelp() string {
	if p.columnCount() == 2 {
		return "↑↓←→ move"
	}
	return "↑↓ move"
}

// view renders the visible lines; in two columns every cell is cut or padded to the column width.
func (p panelList) view(lines []listLine) string {
	texts := make([]string, len(lines))
	for i, line := range lines {
		if len(line.cells) == 1 {
			texts[i] = line.cells[0].text
			continue
		}
		parts := make([]string, len(line.cells))
		for c, cell := range line.cells {
			parts[c] = fitWidth(cell.text, p.columnWidth())
		}
		texts[i] = strings.Join(parts, strings.Repeat(" ", columnGap))
	}
	return p.list.view(texts)
}

// fitWidth cuts or pads text to exactly width cells.
func fitWidth(text string, width int) string {
	text = lipgloss.NewStyle().MaxWidth(width).Render(text)
	return text + strings.Repeat(" ", max(width-lipgloss.Width(text), 0))
}

// position returns the line and column of an item in the list.
func position(lines []listLine, item int) (line, column int) {
	for l, entry := range lines {
		for c, cell := range entry.cells {
			if cell.item == item {
				return l, c
			}
		}
	}
	return 0, 0
}

// navigate moves the cursor with a key: ↑↓ through all count items in order, ←→ to the other column.
func (p panelList) navigate(key string, count int, lines []listLine) panelList {
	switch key {
	case "left", "h":
		return p.moveColumn(-1, lines)
	case "right", "l":
		return p.moveColumn(1, lines)
	}
	return p.moveCursor(p.cursorStep(key, count), count, lines)
}

// cursorStep is how many items a navigation key moves the cursor.
func (p panelList) cursorStep(key string, count int) int {
	switch key {
	case "up", "k":
		return -1
	case "down", "j":
		return 1
	case "pgup":
		return -p.list.height
	case "pgdown":
		return p.list.height
	case "home", "g":
		return -count
	case "end", "G":
		return count
	}
	return 0
}

// moveCursor moves the cursor by step of count items and scrolls it into view.
func (p panelList) moveCursor(step, count int, lines []listLine) panelList {
	p.cursor = max(min(p.cursor+step, count-1), 0)
	return p.followCursor(lines)
}

// followCursor scrolls the cursor into view.
func (p panelList) followCursor(lines []listLine) panelList {
	line, _ := position(lines, p.cursor)
	p.list = p.list.follow(line, len(lines))
	return p
}

// moveColumn moves the cursor to the row nearest to it in the column to the left or right.
func (p panelList) moveColumn(direction int, lines []listLine) panelList {
	line, column := position(lines, p.cursor)
	target := column + direction
	if target < 0 || target >= p.columnCount() {
		return p
	}
	for distance := range len(lines) {
		for _, candidate := range []int{line + distance, line - distance} {
			if candidate >= 0 && candidate < len(lines) && lines[candidate].cells[target].item >= 0 {
				p.cursor = lines[candidate].cells[target].item
				return p.followCursor(lines)
			}
		}
	}
	return p
}

// rowClick is what a click on the list hit.
type rowClick int

const (
	clickedNothing rowClick = iota
	clickedCheckbox
	clickedCursorRow // the row under the cursor, which opens its details
	clickedOtherRow
)

// click finds the item at (x, y) of the list and what part of its row was hit.
func (p panelList) click(x, y int, lines []listLine) (item int, hit rowClick) {
	line, ok := p.list.lineAt(y, len(lines))
	stride := p.columnWidth() + columnGap
	column, x := x/stride, x%stride
	if !ok || column >= len(lines[line].cells) || x >= p.columnWidth() {
		return -1, clickedNothing
	}
	item = lines[line].cells[column].item
	switch {
	case item < 0:
		return -1, clickedNothing
	case x >= checkboxStart && x < checkboxEnd:
		return item, clickedCheckbox
	case item == p.cursor:
		return item, clickedCursorRow
	}
	return item, clickedOtherRow
}
