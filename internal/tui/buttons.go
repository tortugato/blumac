package tui

import (
	"strings"

	"charm.land/lipgloss/v2"
)

const (
	buttonGap    = " "
	buttonHeight = 3 // a button is a box: top border, label, bottom border
)

// button is a clickable box with a label and the key that does the same. width
// is the text width of its slot, so buttons keep their size when the label changes.
type button struct {
	label   string
	key     string
	enabled bool
	width   int
}

// buttonText is what a button shows inside its box.
func buttonText(label, key string) string {
	return label + " (" + key + ")"
}

// slotWidth is the width a button needs for the longest of its possible labels.
func slotWidth(key string, labels ...string) int {
	width := 0
	for _, label := range labels {
		width = max(width, lipgloss.Width(buttonText(label, key)))
	}
	return width
}

// render draws the button as a rounded box like the detail cards, the text centred in its slot.
func (b button) render() string {
	style := disabledButtonStyle
	if b.enabled {
		style = buttonStyle
	}
	line := strings.Repeat("─", b.width+2)
	text := lipgloss.PlaceHorizontal(b.width, lipgloss.Center, buttonText(b.label, b.key))
	return mutedStyle.Render("╭"+line+"╮") + "\n" +
		mutedStyle.Render("│ ") + style.Render(text) + mutedStyle.Render(" │") + "\n" +
		mutedStyle.Render("╰"+line+"╯")
}

// renderButtons renders a row of buttons.
func renderButtons(buttons []button) string {
	boxes := make([]string, 0, 2*len(buttons))
	for i, b := range buttons {
		if i > 0 {
			boxes = append(boxes, buttonGap)
		}
		boxes = append(boxes, b.render())
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, boxes...)
}

// buttonAt returns the key of the enabled button at column x of the row, or "".
// It measures the same rendering as renderButtons, so clicks match what is shown.
func buttonAt(buttons []button, x int) string {
	start := 0
	for _, b := range buttons {
		end := start + lipgloss.Width(b.render())
		if x >= start && x < end && b.enabled {
			return b.key
		}
		start = end + len(buttonGap)
	}
	return ""
}
