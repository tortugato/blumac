// Package tui implements the full-screen terminal UI.
package tui

import (
	"strconv"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// Run starts the terminal UI and blocks until the user quits.
func Run(version string) error {
	_, err := tea.NewProgram(newApp(version)).Run()
	return err
}

// screen is the content of one tab.
type screen interface {
	Title() string
	Help() string
	Update(msg tea.Msg) (screen, tea.Cmd)
	View() string
}

type app struct {
	version string
	tabs    []screen
	active  int
	width   int
}

func newApp(version string) app {
	return app{version: version, tabs: []screen{newSettingsScreen(), newAppsScreen()}}
}

func (a app) Init() tea.Cmd {
	return nil
}

func (a app) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.width = msg.Width
		return a, nil
	case tea.KeyPressMsg:
		if updated, cmd, handled := a.handleGlobalKey(msg.String()); handled {
			return updated, cmd
		}
	case tea.MouseClickMsg:
		click := msg.Mouse()
		if tab := a.tabAt(click.X, click.Y); click.Button == tea.MouseLeft && tab >= 0 {
			a.active = tab
			return a, nil
		}
	}
	updated, cmd := a.tabs[a.active].Update(msg)
	a.tabs[a.active] = updated
	return a, cmd
}

// handleGlobalKey handles keys that work in every tab.
func (a app) handleGlobalKey(key string) (app, tea.Cmd, bool) {
	switch key {
	case "ctrl+c", "q":
		return a, tea.Quit, true
	case "tab":
		a.active = (a.active + 1) % len(a.tabs)
		return a, nil, true
	case "shift+tab":
		a.active = (a.active - 1 + len(a.tabs)) % len(a.tabs)
		return a, nil, true
	}
	// Number keys jump to a tab: 1 = first tab.
	if number, err := strconv.Atoi(key); err == nil && number >= 1 && number <= len(a.tabs) {
		a.active = number - 1
		return a, nil, true
	}
	return a, nil, false
}

func (a app) View() tea.View {
	content := lipgloss.JoinVertical(lipgloss.Left,
		a.header(), a.divider(), "", a.tabs[a.active].View(), "", a.footer())
	view := tea.NewView(appStyle.Render(content))
	view.AltScreen = true
	view.MouseMode = tea.MouseModeCellMotion
	view.WindowTitle = "blumac"
	return view
}

// footer shows the active tab's keys followed by the global ones.
func (a app) footer() string {
	keys := "tab switch · q quit"
	if help := a.tabs[a.active].Help(); help != "" {
		keys = help + " · " + keys
	}
	return mutedStyle.Render(keys)
}
