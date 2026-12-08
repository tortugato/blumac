package tui

import (
	"strconv"
	"strings"

	"github.com/tortugato/blumac/internal/apps"
)

// detailLines renders the app under the cursor: name and description, status, privacy
// and facts in a label column, the brew commands in cards, then the links.
func (s appsScreen) detailLines() []string {
	app, status := s.apps[s.cursor], s.statuses[s.cursor]
	width := s.contentWidth()
	prose := min(width, maxProseWidth)
	lines := append([]string{cursorStyle.Render(app.Name)}, wrapText(app.Description, prose)...)
	lines = append(lines, "")
	lines = append(lines, labelled("Status", []string{s.appStatusText()})...)
	lines = append(lines, labelled("Privacy", append(privacyFacts(app.Privacy), wrapText(app.PrivacyNote, prose-labelWidth)...))...)
	lines = append(lines, labelled("About", []string{strings.Join(appFacts(app), mutedStyle.Render(" · "))})...)
	lines = append(lines, "")
	lines = append(lines, card(cardHeading("Install", adminNote(status.InstallAdmin)),
		commandLines(brewCommand(app.InstallArgs()), width-cardChrome), width)...)
	lines = append(lines, card(cardHeading("Uninstall", adminNote(status.RemoveAdmin)),
		commandLines(brewCommand(app.UninstallArgs()), width-cardChrome), width)...)
	lines = append(lines, "")
	return append(lines, labelled("Links", links([]string{app.Homepage, app.PackageURL()}, width-labelWidth))...)
}

// appStatusText colours the state, e.g. "✓ Installed with Homebrew, version 6.5   [x] selected".
func (s appsScreen) appStatusText() string {
	status := s.statuses[s.cursor]
	text := appStateIcon(status.State) + " " + map[apps.State]string{
		apps.Checking:         "checking…",
		apps.Installed:        "Installed with Homebrew",
		apps.InstalledOutside: "Installed without Homebrew, at " + shortenHome(status.AppPath),
		apps.NotInstalled:     "Not installed",
		apps.Unavailable:      "Not available in Homebrew",
		apps.NoHomebrew:       "Unknown until Homebrew is installed",
	}[status.State]
	if status.Version != "" {
		text += ", version " + status.Version
	}
	if status.State == apps.Installed {
		text = appliedStyle.Render(text)
	}
	if status.Error != "" {
		text += dotSeparator + status.Error
	}
	if s.selected(s.cursor) {
		text += "   " + cursorStyle.Render("[x] selected")
	}
	return text
}

// privacyFacts are the score and the facts it counts, e.g. "▰▰▰▰▱ 4 of 5" and "✓ open source".
func privacyFacts(privacy apps.Privacy) []string {
	lines := []string{privacyDots(privacy) + " " + strconv.Itoa(privacy.Score()) + " of " + strconv.Itoa(apps.MaxPrivacyScore)}
	for _, fact := range privacy.Facts() {
		mark := notAppliedStyle.Render("✗")
		if fact.Good {
			mark = appliedStyle.Render("✓")
		}
		lines = append(lines, mark+" "+fact.Text)
	}
	return lines
}

// appFacts lists category, package and whether the Recommended preset includes the app.
func appFacts(app apps.App) []string {
	kind := "formula "
	if app.IsCask() {
		kind = "cask "
	}
	facts := []string{app.Category, kind + app.Package()}
	if app.Recommended {
		facts = append(facts, "recommended")
	}
	return facts
}

func brewCommand(args []string) string {
	return "brew " + strings.Join(args, " ")
}

func adminNote(admin bool) string {
	if admin {
		return "runs steps with sudo"
	}
	return ""
}
