package tui

import (
	"cmp"
	"context"
	"slices"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/tortugato/blumac/internal/apps"
)

const appsTitle = "Apps"

// appPresets are the presets of the Apps tab: nothing is selected until the user asks.
var appPresets = []preset{presetNone, presetRecommended}

// appsScreen lists the catalog apps by category with their install status; the
// user selects apps (or the Recommended preset) and opens a detail view per app.
type appsScreen struct {
	apps       []apps.App
	statuses   []apps.Status
	brew       apps.Brew
	hasBrew    bool
	selection  selection
	panelList       // the list; its cursor is an index into apps
	showDetail bool // the detail view of the app under the cursor is open
	detail     scroller
	notice     string // hint above the footer, until the next key or click
	// session ends when blumac quits; it bounds brew.
	session context.Context
}

// appStatusesMsg carries what brew knows about every app.
type appStatusesMsg struct {
	statuses []apps.Status
}

func newAppsScreen(session context.Context, catalog []apps.App) screen {
	brew, hasBrew := apps.FindBrew()
	statuses := make([]apps.Status, len(catalog)) // all start as Checking
	if !hasBrew {
		for i := range statuses {
			statuses[i].State = apps.NoHomebrew
		}
	}
	return appsScreen{
		apps:      categoryOrder(catalog),
		statuses:  statuses,
		brew:      brew,
		hasBrew:   hasBrew,
		selection: selection{preset: appPresets[0]},
		session:   session,
	}
}

// categoryOrder groups the apps by category, in the order the categories first appear.
func categoryOrder(catalog []apps.App) []apps.App {
	categories := map[string]int{}
	for _, app := range catalog {
		if _, ok := categories[app.Category]; !ok {
			categories[app.Category] = len(categories)
		}
	}
	sorted := slices.Clone(catalog)
	slices.SortStableFunc(sorted, func(a, b apps.App) int {
		return cmp.Compare(categories[a.Category], categories[b.Category])
	})
	return sorted
}

func (s appsScreen) Title() string { return appsTitle }

func (s appsScreen) Help() string {
	if s.showDetail {
		return "↑↓ scroll · space select · esc back"
	}
	return s.moveHelp() + " · space select · enter details"
}

func (s appsScreen) Busy() bool { return false }

// Init asks brew for the status of all apps in the background.
func (s appsScreen) Init() tea.Cmd {
	if !s.hasBrew {
		return nil
	}
	brew, ctx, catalog := s.brew, s.session, s.apps
	return ownedBy(appsTitle, func() tea.Msg { return appStatusesMsg{statuses: brew.Statuses(ctx, catalog)} })
}

func (s appsScreen) Update(msg tea.Msg) (screen, tea.Cmd) {
	switch msg := msg.(type) {
	case ownedMsg:
		if statuses, ok := msg.msg.(appStatusesMsg); ok && msg.owner == appsTitle {
			s.statuses = statuses.statuses
		}
		return s, nil
	case tea.WindowSizeMsg:
		s.width = msg.Width
		s.list = s.list.withHeight(msg.Height - contentTop)
		s.detail = s.detail.withHeight(msg.Height - contentTop)
		return s.moveCursor(0), nil // keep the cursor in view
	case tea.KeyPressMsg:
		s.notice = ""
		return s.handleKey(msg.String())
	case tea.MouseClickMsg:
		s.notice = ""
		return s.handleClick(msg.Mouse())
	}
	if s.showDetail {
		s.detail = s.detail.update(msg, len(s.detailLines()))
	} else {
		s.list = s.list.update(msg, len(s.listLines()))
	}
	return s, nil
}

func (s appsScreen) View() string {
	content := s.view(s.listLines())
	if s.showDetail {
		content = s.detail.view(s.detailLines())
	}
	return lipgloss.JoinVertical(lipgloss.Left, s.summary(), renderButtons(s.buttons()), "", content)
}

func (s appsScreen) Message() string {
	if s.notice != "" {
		return messageBar(noticeStyle, noticeStyle.Bold(true).Render(s.notice))
	}
	return ""
}

func (s appsScreen) handleKey(key string) (screen, tea.Cmd) {
	switch key {
	case "space":
		s = s.toggle(s.cursor)
	case "p":
		if !s.showDetail {
			s.selection = s.selection.next(appPresets)
		}
	case "i", "u", "h":
		s.notice = "Installing and removing apps comes in the next step."
	case "enter":
		s.showDetail = true
		s.detail = scroller{height: s.detail.height}
	case "esc":
		s.showDetail = false
	default:
		if s.showDetail {
			s.detail = s.detail.scrollBy(s.detail.keyStep(key), len(s.detailLines()))
		} else {
			s.panelList = s.navigate(key, len(s.apps), s.listLines())
		}
	}
	return s, nil
}

// handleClick handles a left click on a button or a list row (x, y relative to the tab content).
func (s appsScreen) handleClick(click tea.Mouse) (screen, tea.Cmd) {
	if click.Button != tea.MouseLeft {
		return s, nil
	}
	if click.Y >= buttonTop && click.Y < buttonTop+buttonHeight {
		if key := buttonAt(s.buttons(), click.X); key != "" {
			return s.handleKey(key)
		}
		return s, nil
	}
	if s.showDetail {
		return s, nil
	}
	index, hit := s.click(click.X, click.Y-contentTop, s.listLines())
	switch hit {
	case clickedCheckbox:
		s.cursor = index
		return s.handleKey("space")
	case clickedCursorRow:
		return s.handleKey("enter")
	case clickedOtherRow:
		return s.moveCursor(index - s.cursor), nil
	}
	return s, nil
}

// moveCursor moves the cursor by step apps and scrolls it into view.
func (s appsScreen) moveCursor(step int) appsScreen {
	s.panelList = s.panelList.moveCursor(step, len(s.apps), s.listLines())
	return s
}

// appSelectable reports whether an app can be selected: brew can install or remove it.
func appSelectable(status apps.Status) bool {
	return status.State != apps.InstalledOutside && status.State != apps.Unavailable
}

// selected reports whether the app at index is selected. The Recommended preset
// follows the live status, so apps drop out once they are installed.
func (s appsScreen) selected(index int) bool {
	app, status := s.apps[index], s.statuses[index]
	if !appSelectable(status) {
		return false
	}
	switch s.selection.preset {
	case presetRecommended:
		return app.Recommended && (status.State == apps.NotInstalled || status.State == apps.NoHomebrew)
	case presetCustom:
		return s.selection.custom[app.ID]
	}
	return false
}

// toggle selects or unselects one app; the selection becomes custom.
func (s appsScreen) toggle(index int) appsScreen {
	if !appSelectable(s.statuses[index]) {
		return s
	}
	var selected []string
	for i, app := range s.apps {
		if s.selected(i) {
			selected = append(selected, app.ID)
		}
	}
	s.selection = s.selection.toggleID(s.apps[index].ID, selected)
	return s
}

// targets returns the apps that install and uninstall act on: in the detail view the
// app shown, otherwise the selection, or the app under the cursor if nothing is selected.
func (s appsScreen) targets() []int {
	if !s.showDetail {
		var selected []int
		for i := range s.apps {
			if s.selected(i) {
				selected = append(selected, i)
			}
		}
		if len(selected) > 0 {
			return selected
		}
	}
	if appSelectable(s.statuses[s.cursor]) {
		return []int{s.cursor}
	}
	return nil
}
