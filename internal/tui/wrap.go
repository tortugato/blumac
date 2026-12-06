package tui

import (
	"strings"

	"charm.land/lipgloss/v2"
)

// continuation starts a wrapped part of a command; it is clearly not shell syntax.
const continuation = "  ↪ "

// commandLines renders a script one line per command line; long lines wrap at
// a space, never inside a word.
func commandLines(script string, width int) []string {
	var lines []string
	for _, line := range strings.Split(strings.TrimSpace(script), "\n") {
		for _, part := range wrapCommand(line, width) {
			lines = append(lines, codeStyle.Render(part))
		}
	}
	return lines
}

// wrapCommand splits one command line to fit width. A shell operator at the
// end of a part moves to the next part, so "|| echo 0" stays together.
func wrapCommand(line string, width int) []string {
	var parts []string
	prefix := ""
	indent := len(line) - len(strings.TrimLeft(line, " "))
	for lipgloss.Width(prefix+line) > width {
		limit := min(width-lipgloss.Width(prefix), len(line))
		cut := strings.LastIndex(line[:max(limit+1, 0)], " ") // a space right after a full part counts
		if cut <= indent {
			break // one long word: leave it to the window cut
		}
		head, tail := line[:cut], line[cut+1:]
		if i := strings.LastIndex(head, " "); i > indent && isOperator(head[i+1:]) {
			head, tail = head[:i], head[i+1:]+" "+tail
		}
		parts = append(parts, prefix+head)
		line, indent, prefix = tail, 0, continuation
	}
	return append(parts, prefix+line)
}

func isOperator(word string) bool {
	switch word {
	case "||", "&&", "|", ";":
		return true
	}
	return false
}

// links shows each URL short but keeps the full URL as the click target (OSC 8).
func links(references []string, width int) []string {
	lines := make([]string, len(references))
	for i, reference := range references {
		lines[i] = linkStyle.Hyperlink(reference).Render(shortURL(reference, width))
	}
	return lines
}

// shortURL drops the scheme and, if still too wide, replaces middle path segments with "…".
func shortURL(url string, width int) string {
	short := strings.TrimPrefix(strings.TrimPrefix(url, "https://"), "http://")
	segments := strings.Split(short, "/")
	if lipgloss.Width(short) <= width || len(segments) < 3 {
		return short
	}
	last := segments[len(segments)-1]
	kept := segments[0]
	for _, segment := range segments[1 : len(segments)-1] {
		if lipgloss.Width(kept+"/"+segment+"/…/"+last) > width {
			break
		}
		kept += "/" + segment
	}
	return kept + "/…/" + last
}
