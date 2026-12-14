package tui

import (
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/tortugato/blumac/internal/settings"
)

const (
	tabBarGap    = "   "
	tabSeparator = "│"
)

// header shows the app name and the tab bar, e.g. "blumac dev   1 Settings │ 2 Apps",
// and the macOS version on the right when it fits.
func (a app) header() string {
	separator := mutedStyle.Render(tabSeparator)
	left := a.brand() + tabBarGap + strings.Join(a.tabLabels(), separator)
	right := a.macOSLabel()
	gap := a.width - 2*horizontalPadding - lipgloss.Width(left) - lipgloss.Width(right)
	if right == "" || gap < len(tabBarGap) {
		return left
	}
	return left + strings.Repeat(" ", gap) + right
}

// macOSLabel is this Mac's macOS version, with a warning if blumac was not tested on it.
func (a app) macOSLabel() string {
	switch {
	case a.macOS == "":
		return ""
	case !settings.TestedMacOS.Supports(a.macOS):
		tested := settings.TestedMacOS.Min + "–" + settings.TestedMacOS.Max
		return noticeStyle.Render("macOS " + a.macOS + " · untested, blumac supports " + tested)
	}
	return mutedStyle.Render("macOS " + a.macOS)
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
