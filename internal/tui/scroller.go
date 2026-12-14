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

// withHeight sets the number of visible lines.
func (s scroller) withHeight(height int) scroller {
	s.height = max(height, 1)
	return s.clamp()
}

// update scrolls on the mouse wheel; total is the current number of lines.
func (s scroller) update(msg tea.Msg, total int) scroller {
	step := 0
	if wheel, ok := msg.(tea.MouseWheelMsg); ok {
		switch wheel.Mouse().Button {
		case tea.MouseWheelUp:
			step = -wheelStep
		case tea.MouseWheelDown:
			step = wheelStep
		}
	}
	return s.scrollBy(step, total)
}

// scrollBy scrolls by step lines; total is the current number of lines.
func (s scroller) scrollBy(step, total int) scroller {
	s.total = total
	s.offset += step
	return s.clamp()
}

// keyStep is how far a navigation key scrolls.
func (s scroller) keyStep(key string) int {
	switch key {
	case "up", "k":
		return -1
	case "down", "j":
		return 1
	case "pgup":
		return -s.height
	case "pgdown":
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

// markerRows is how many rows a "more" marker takes: the marker and a blank line
// next to the list, unless the view is too low for the gap.
func (s scroller) markerRows() int {
	if s.height < 6 {
		return 1
	}
	return 2
}

// follow scrolls so that line stays visible, with room for the "more"
// markers and for the line above it (e.g. a group header); total is the current number of lines.
func (s scroller) follow(line, total int) scroller {
	s.total = total
	if s.height <= 0 {
		return s
	}
	room := s.markerRows() + 1
	if line-room < s.offset {
		s.offset = line - room
	}
	if line+room > s.offset+s.height {
		s.offset = line + room - s.height
	}
	return s.clamp()
}

// lineAt returns the line shown at row y of the view; rows with a "more" marker have none.
// total is the current number of lines.
func (s scroller) lineAt(y, total int) (int, bool) {
	s = s.scrollBy(0, total)
	if s.height <= 0 || s.total <= s.height {
		return y, y >= 0 && y < s.total
	}
	start := min(s.offset, s.total-s.height)
	rows := s.markerRows()
	onMarker := (y < rows && start > 0) || (y >= s.height-rows && start+s.height < s.total)
	if y < 0 || y >= s.height || onMarker {
		return 0, false
	}
	return start + y, true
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
	rows := s.markerRows()
	if start > 0 {
		clear(visible[:rows])
		visible[0] = "↑ " + strconv.Itoa(start+rows) + " more"
	}
	if below := len(lines) - end; below > 0 {
		clear(visible[len(visible)-rows:])
		visible[len(visible)-1] = "↓ " + strconv.Itoa(below+rows) + " more"
	}
	return strings.Join(visible, "\n")
}
