package tui

import "charm.land/lipgloss/v2"

const (
	verticalPadding   = 1
	horizontalPadding = 2
)

// ANSI colors, so the UI follows the user's terminal theme.
var (
	appStyle         = lipgloss.NewStyle().Padding(verticalPadding, horizontalPadding)
	titleStyle       = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Blue)
	activeTabStyle   = lipgloss.NewStyle().Bold(true).Underline(true).Foreground(lipgloss.BrightBlue).Padding(0, 1)
	inactiveTabStyle = lipgloss.NewStyle().Foreground(lipgloss.BrightBlack).Padding(0, 1)
	mutedStyle       = lipgloss.NewStyle().Foreground(lipgloss.BrightBlack)
	groupStyle       = lipgloss.NewStyle().Bold(true)
	appliedStyle     = lipgloss.NewStyle().Foreground(lipgloss.Green)
	notAppliedStyle  = lipgloss.NewStyle().Foreground(lipgloss.Red)
	dryRunStyle      = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Yellow)
)
