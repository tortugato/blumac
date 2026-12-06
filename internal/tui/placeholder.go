package tui

import tea "charm.land/bubbletea/v2"

// placeholder stands in for a screen that is not built yet.
type placeholder struct {
	title   string
	message string
}

func (p placeholder) Init() tea.Cmd { return nil }

func (p placeholder) Title() string { return p.title }

func (p placeholder) Help() string { return "" }

func (p placeholder) Busy() bool { return false }

func (p placeholder) Message() string { return "" }

func (p placeholder) Update(tea.Msg) (screen, tea.Cmd) { return p, nil }

func (p placeholder) View() string { return p.message }
