package tui

import (
	"slices"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/tortugato/blumac/internal/apps"
)

// listLines lays out the apps in panels, one per category.
func (s appsScreen) listLines() []listLine {
	return s.layout(s.panelSections(), s.row)
}

func (s appsScreen) panelSections() []panelSection {
	var sections []panelSection
	for i, app := range s.apps {
		if i == 0 || app.Category != s.apps[i-1].Category {
			sections = append(sections, panelSection{heading: groupStyle.Render(app.Category), dividerAt: -1})
		}
		last := &sections[len(sections)-1]
		last.items = append(last.items, i)
	}
	return sections // no counts: installing every app of a category is not a goal
}

// row renders "› [x] ✓ Name · hint" to fit width, with the privacy score at the right end;
// the name is cut with "…" when needed.
func (s appsScreen) row(index, width int) string {
	cursor := "  "
	if index == s.cursor {
		cursor = cursorStyle.Render("›") + " "
	}
	checkbox := s.checkbox(index) + " "
	hint := ""
	if text := appStateHint(s.statuses[index].State); text != "" {
		hint = dotSeparator + text
	}
	score := " " + privacyDots(s.apps[index].Privacy)
	name := ellipsis(s.apps[index].Name, width-lipgloss.Width(cursor+checkbox+hint+score)-2) // icon and space
	if index == s.cursor {
		name = cursorStyle.Render(name)
	}
	return fitWidth(cursor+checkbox+appStateIcon(s.statuses[index].State)+" "+name+hint, width-lipgloss.Width(score)) + score
}

// privacyDots shows the privacy score as a bar, e.g. ▰▰▰▰▱: green from 4, yellow at 3, red below.
func privacyDots(privacy apps.Privacy) string {
	score := privacy.Score()
	style := appliedStyle
	switch {
	case score <= 2:
		style = notAppliedStyle
	case score == 3:
		style = noticeStyle
	}
	return style.Render(strings.Repeat("▰", score)) + mutedStyle.Render(strings.Repeat("▱", apps.MaxPrivacyScore-score))
}

// checkbox: faint when not selected, blue when selected, empty when brew cannot install or remove the app.
func (s appsScreen) checkbox(index int) string {
	switch {
	case !appSelectable(s.statuses[index]):
		return "   "
	case s.selected(index):
		return cursorStyle.Render("[x]")
	}
	return mutedStyle.Render("[ ]")
}

// appStateIcon: ✓ installed with Homebrew, ✓ (plain) installed without it, ○ not installed.
func appStateIcon(state apps.State) string {
	switch state {
	case apps.Installed:
		return appliedStyle.Render("✓")
	case apps.InstalledOutside:
		return "✓"
	case apps.NotInstalled:
		return "○"
	case apps.Unavailable:
		return mutedStyle.Render("–")
	case apps.NoHomebrew:
		return "?"
	}
	return mutedStyle.Render("·") // checking
}

// appStateHint explains the states in which brew cannot help.
func appStateHint(state apps.State) string {
	switch state {
	case apps.InstalledOutside:
		return "installed without Homebrew"
	case apps.Unavailable:
		return "not available in Homebrew"
	}
	return ""
}

// summary is a legend of the icons, after "Checking which apps are installed…" while brew
// answers, or says that Homebrew is missing.
func (s appsScreen) summary() string {
	if !s.hasBrew {
		return noticeStyle.Render("Homebrew is not installed.") + " blumac installs apps with Homebrew: Get Homebrew (h) sets it up."
	}
	legend := strings.Join([]string{
		appliedStyle.Render("✓") + " installed",
		"✓ installed without Homebrew",
		"○ not installed",
		appliedStyle.Render("▰▰▰▰") + mutedStyle.Render("▱") + " privacy score",
	}, dotSeparator)
	if s.statuses[0].State == apps.Checking { // brew answers for all apps at once
		return beside(mutedStyle.Render("Checking which apps are installed…"), legend, s.width)
	}
	return legend
}

// buttons are the actions above the content; narrow windows get short labels.
func (s appsScreen) buttons() []button {
	buttons := s.buttonsWith(false)
	if lipgloss.Width(renderButtons(buttons)) > s.width {
		buttons = s.buttonsWith(true)
	}
	return buttons
}

func (s appsScreen) buttonsWith(short bool) []button {
	toInstall, toRemove := 0, 0
	for _, i := range s.targets() {
		switch s.statuses[i].State {
		case apps.Installed:
			toRemove++
		case apps.NotInstalled, apps.NoHomebrew:
			toInstall++
		}
	}
	first := button{label: presetLabel(s.selection.preset, short), key: "p", enabled: true}
	last := button{label: "Get Homebrew", key: "h", enabled: !s.hasBrew}
	if s.showDetail {
		first = button{label: "‹ Back", key: "esc", enabled: true}
		last = button{label: s.selectLabel(), key: "space", enabled: appSelectable(s.statuses[s.cursor])}
	}
	buttons := []button{
		first,
		{label: countLabel("Install", toInstall), key: "i", enabled: toInstall > 0},
		{label: countLabel("Uninstall", toRemove), key: "u", enabled: toRemove > 0},
		last,
	}
	for i, width := range s.buttonWidths(short) {
		buttons[i].width = width
		buttons[i].enabled = buttons[i].enabled && s.dialog == nil && s.run == nil
	}
	return buttons
}

// buttonWidths fit the longest label each button can show, so the buttons never change size or move.
func (s appsScreen) buttonWidths(short bool) []int {
	presets := make([]string, 0, len(appPresets)+1)
	for _, p := range slices.Concat(appPresets, []preset{presetCustom}) {
		presets = append(presets, presetLabel(p, short))
	}
	most := len(s.apps)
	return []int{
		max(slotWidth("p", presets...), slotWidth("esc", "‹ Back")),
		slotWidth("i", countLabel("Install", most)),
		slotWidth("u", countLabel("Uninstall", most)),
		max(slotWidth("h", "Get Homebrew"), slotWidth("space", "Select", "Unselect")),
	}
}

func (s appsScreen) selectLabel() string {
	if s.selected(s.cursor) {
		return "Unselect"
	}
	return "Select"
}
