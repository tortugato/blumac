package tui

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/tortugato/blumac/internal/pty"
	"github.com/tortugato/blumac/internal/settings"
)

const (
	labelWidth    = 10 // label column of Status, About and Sources
	resultWidth   = 8  // label column of Output, Stderr and Exit inside the check card
	maxProseWidth = 88 // descriptions wrap here at the latest, for easier reading
	cardChrome    = 4  // border and padding of a card, left and right together
	fallbackWidth = 80 // until the window size is known
)

var (
	cardStyle = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.BrightBlack).Padding(0, 1)
	linkStyle = lipgloss.NewStyle().Foreground(lipgloss.Blue).Underline(true)
)

var tierLabels = map[string]string{
	settings.TierRecommended: "Recommended",
	settings.TierExpert:      "Expert",
	settings.TierCheckOnly:   "Check only",
	settings.TierTweak:       "Tweak",
}

var impactLabels = map[string]string{
	settings.ImpactRaises:  "raises security",
	settings.ImpactNeutral: "security neutral",
	settings.ImpactLowers:  noticeStyle.Render("lowers security"),
}

// warningMark flags a setting that lowers security; a plain ⚠ (not the emoji) is one column wide everywhere.
var warningMark = noticeStyle.Render("⚠")

// detailLines renders the setting under the cursor: title and description,
// status and facts in a label column, the commands in cards, then the sources.
func (s settingsScreen) detailLines() []string {
	setting, status := s.settings[s.cursor], s.statuses[s.cursor]
	width := s.contentWidth()
	lines := append([]string{cursorStyle.Render(setting.DisplayTitle(status.State))}, wrapText(setting.Description, min(width, maxProseWidth))...)
	lines = append(lines, warningLines(setting.Warning, min(width, maxProseWidth))...)
	lines = append(lines, "")
	lines = append(lines, labelled("Status", []string{s.statusText()})...)
	lines = append(lines, labelled("About", []string{strings.Join(facts(setting), mutedStyle.Render(" · "))})...)
	lines = append(lines, "")
	lines = append(lines, s.checkCard(setting, status)...)
	if setting.Check.Available != "" {
		lines = append(lines, s.card(cardHeading("Available", "only on Macs where this succeeds"), commandLines(setting.Check.Available, width-cardChrome))...)
	}
	for _, change := range []struct{ name, script string }{{"Apply", setting.Apply}, {"Revert", setting.Revert}} {
		if change.script != "" {
			lines = append(lines, s.card(cardHeading(change.name, sudoNote(setting)), commandLines(change.script, width-cardChrome))...)
		}
	}
	lines = append(lines, "")
	return append(lines, labelled("Sources", links(setting.References, width-labelWidth))...)
}

func (p panelList) contentWidth() int {
	if p.width > 0 {
		return p.width
	}
	return fallbackWidth
}

// statusText colours the whole state, e.g. "✗ Not applied   [x] selected".
func (s settingsScreen) statusText() string {
	setting, status := s.settings[s.cursor], s.statuses[s.cursor]
	labels := map[settings.State]string{
		settings.Checking:    "checking…",
		settings.Applied:     "Applied",
		settings.NotApplied:  "Not applied",
		settings.Unsupported: "Not available on this Mac",
		settings.NeedsAdmin:  "Needs admin to check",
	}
	text := stateIcon(setting, status.State) + " " + labels[status.State]
	switch status.State {
	case settings.Applied:
		text = appliedStyle.Render(text)
	case settings.NotApplied:
		if setting.Required() {
			text = notAppliedStyle.Render(text)
		}
	}
	if s.selection.has(setting, status) {
		text += "   " + cursorStyle.Render("[x] selected")
	}
	return text
}

// warningLines shows the warning in yellow below the description, its lines aligned after the ⚠.
func warningLines(warning string, width int) []string {
	wrapped := wrapText(warning, width-2)
	for i, line := range wrapped {
		prefix := "  "
		if i == 0 {
			prefix = noticeStyle.Render("⚠") + " "
		}
		wrapped[i] = prefix + noticeStyle.Render(line)
	}
	return wrapped
}

// facts lists tier, group, domain, security impact, admin rights and the supported macOS versions.
func facts(setting settings.Setting) []string {
	result := []string{tierLabels[setting.Tier], setting.Group, setting.Domain, impactLabels[setting.SecurityImpact]}
	if setting.Optional {
		result = append(result, "optional")
	}
	if setting.RequiresAdmin {
		result = append(result, "needs admin")
	}
	if versions := macOSRange(setting.MacOS); versions != "" {
		result = append(result, versions)
	}
	return result
}

func macOSRange(versions *settings.VersionRange) string {
	switch {
	case versions == nil:
		return ""
	case versions.Min != "" && versions.Max != "":
		return "macOS " + versions.Min + "–" + versions.Max
	case versions.Min != "":
		return "macOS " + versions.Min + "+"
	case versions.Max != "":
		return "macOS up to " + versions.Max
	}
	return ""
}

// checkCard shows the check command and, below a dashed line, what it returned.
func (s settingsScreen) checkCard(setting settings.Setting, status settings.Status) []string {
	inner := s.contentWidth() - cardChrome
	body := commandLines(setting.Check.Command, inner)
	if result := checkResults(status, inner); len(result) > 0 {
		body = append(body, mutedStyle.Render(strings.Repeat("╌", inner)))
		body = append(body, result...)
	}
	return s.card(cardHeading("Check", describeMatch(setting.Check.Match)), body)
}

// checkResults lists output, stderr and a failed exit, each with a hanging indent.
func checkResults(status settings.Status, width int) []string {
	failure := "Error"
	exit, isExit := strings.CutPrefix(status.Error, "exit status ")
	if isExit {
		failure = "Exit"
	} else {
		exit = status.Error
	}
	var lines []string
	for _, result := range []struct{ label, value string }{
		{"Output", status.Output}, {"Stderr", status.Stderr}, {failure, exit},
	} {
		if result.value == "" {
			continue
		}
		for i, line := range wrapText(pty.Plain(result.value), width-resultWidth) {
			label := strings.Repeat(" ", resultWidth)
			if i == 0 {
				label = lipgloss.NewStyle().Width(resultWidth).Render(result.label)
			}
			lines = append(lines, label+line)
		}
	}
	return lines
}

func describeMatch(match settings.Match) string {
	format := map[string]string{
		settings.MatchEquals:      "passes when the output is %q",
		settings.MatchContains:    "passes when the output contains %q",
		settings.MatchNotContains: "passes when the output does not contain %q",
		settings.MatchRegex:       "passes when the output matches %q",
	}[match.Type]
	return fmt.Sprintf(format, match.Value)
}

func sudoNote(setting settings.Setting) string {
	if setting.RequiresAdmin {
		return "runs with sudo"
	}
	return ""
}

func cardHeading(name, note string) string {
	if note == "" {
		return groupStyle.Render(name)
	}
	return groupStyle.Render(name) + "  " + note
}

// card draws a rounded box across the content width around a heading and its body.
func (s settingsScreen) card(heading string, body []string) []string {
	return card(heading, body, s.contentWidth())
}

// card draws a rounded box of the given width around a heading and its body.
func card(heading string, body []string, width int) []string {
	content := strings.Join(append([]string{heading}, body...), "\n")
	return strings.Split(cardStyle.Width(width).Render(content), "\n")
}

// labelled puts a bold label in front of the first line and aligns the others with it.
func labelled(label string, body []string) []string {
	lines := make([]string, len(body))
	for i, line := range body {
		prefix := strings.Repeat(" ", labelWidth)
		if i == 0 {
			prefix = groupStyle.Width(labelWidth).Render(label)
		}
		lines[i] = prefix + line
	}
	return lines
}

func wrapText(text string, width int) []string {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}
	return strings.Split(lipgloss.NewStyle().Width(width).Render(text), "\n")
}
