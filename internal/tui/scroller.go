package tui

import (
	"slices"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
)

const wheelStep = 3

// scroller shows a window of lines that fits the tab's height.
type scroller struct {
	offset int
	height int // 0 until the window size is known: show everything
	total  int // number of lines, to limit scrolling
}

// update scrolls on arrow keys, page keys and the mouse wheel; total is the current number of lines.
func (s scroller) update(msg tea.Msg, total int) scroller {
	s.total = total
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		s.height = msg.Height
	case tea.KeyPressMsg:
		s.offset += s.keyStep(msg.String())
	case tea.MouseWheelMsg:
		switch msg.Mouse().Button {
		case tea.MouseWheelUp:
			s.offset -= wheelStep
		case tea.MouseWheelDown:
			s.offset += wheelStep
		}
	}
	return s.clamp()
}

func (s scroller) keyStep(key string) int {
	switch key {
	case "up", "k":
		return -1
	case "down", "j":
		return 1
	case "pgup":
		return -s.height
	case "pgdown", "space":
		return s.height
	case "home", "g":
		return -s.total
	case "end", "G":
		return s.total
	}
	return 0
}

func (s scroller) clamp() scroller {
	s.offset = max(min(s.offset, s.total-s.height), 0)
	return s
}

// view returns the visible part of lines; the first and last line show
// how many lines are hidden above and below.
func (s scroller) view(lines []string) string {
	if s.height <= 0 || len(lines) <= s.height {
		return strings.Join(lines, "\n")
	}
	start := min(s.offset, len(lines)-s.height)
	end := start + s.height
	visible := slices.Clone(lines[start:end])
	if start > 0 {
		visible[0] = mutedStyle.Render("↑ " + strconv.Itoa(start+1) + " more")
	}
	if below := len(lines) - end; below > 0 {
		visible[len(visible)-1] = mutedStyle.Render("↓ " + strconv.Itoa(below+1) + " more")
	}
	return strings.Join(visible, "\n")
}
