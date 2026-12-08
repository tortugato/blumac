package tui

import (
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"
)

const (
	tabBarGap    = "   "
	tabSeparator = "│"
)

// header shows the app name and the tab bar, e.g. "blumac dev   1 Settings │ 2 Apps".
func (a app) header() string {
	separator := mutedStyle.Render(tabSeparator)
	return a.brand() + tabBarGap + strings.Join(a.tabLabels(), separator)
}

// brand is the app name and version, plus a badge in dry-run mode.
func (a app) brand() string {
	brand := titleStyle.Render("blumac") + mutedStyle.Render(" "+a.options.Version)
	if a.options.DryRun {
		brand += " " + dryRunStyle.Render("dry run")
	}
	return brand
}

// tabLabels renders one label per tab. Rendering and click detection both use it,
// so the clickable areas always match what is shown.
func (a app) tabLabels() []string {
	labels := make([]string, len(a.tabs))
	for i, tab := range a.tabs {
		label := strconv.Itoa(i+1) + " " + tab.Title()
		if i == a.active {
			labels[i] = activeTabStyle.Render(label)
		} else {
			labels[i] = inactiveTabStyle.Render(label)
		}
	}
	return labels
}

// tabAt returns the index of the tab at screen cell (x, y), or -1 if there is none.
func (a app) tabAt(x, y int) int {
	if y != verticalPadding {
		return -1
	}
	start := horizontalPadding + lipgloss.Width(a.brand()) + len(tabBarGap)
	for i, label := range a.tabLabels() {
		end := start + lipgloss.Width(label)
		if x >= start && x < end {
			return i
		}
		start = end + lipgloss.Width(tabSeparator)
	}
	return -1
}

// divider is a line across the window below the header.
func (a app) divider() string {
	width := max(a.width-2*horizontalPadding, 0)
	return mutedStyle.Render(strings.Repeat("─", width))
}
