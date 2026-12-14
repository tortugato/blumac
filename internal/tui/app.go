// Package tui implements the full-screen terminal UI.
package tui

import (
	"context"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/tortugato/blumac/catalog"
	"github.com/tortugato/blumac/internal/apps"
	"github.com/tortugato/blumac/internal/settings"
	"github.com/tortugato/blumac/internal/undo"
)

// chromeHeight is the number of lines around the tab content:
// padding (2), header, divider, a blank line, messageGap, the message line and the footer.
const chromeHeight = 2*verticalPadding + 5 + messageGap

// messageGap is the number of blank lines between the tab content and the message line.
const messageGap = 2

// Options are the command-line options of blumac.
type Options struct {
	Version string
	DryRun  bool // check, but never change anything
}

// Run loads the catalogs, starts the terminal UI and blocks until the user quits.
func Run(options Options) error {
	settingsCatalog, err := settings.LoadEmbedded()
	if err != nil {
		return err
	}
	appsCatalog, err := apps.Load(catalog.Apps)
	if err != nil {
		return err
	}
	// The session ends when blumac quits, which stops running checks and the sudo keep-alive.
	session, cancel := context.WithCancel(context.Background())
	defer cancel()
	engine := settings.Engine{
		Checker: settings.NewChecker(session),
		Undo:    undo.NewJournal(),
		DryRun:  options.DryRun,
	}
	permissions := newPermissions() // one sudo keep-alive and Full Disk Access for all tabs
	defer permissions.releaseOnQuit(os.Stderr)
	tabs := []screen{
		newSettingsScreen(session, securityTab, settingsCatalog, engine, permissions),
		newSettingsScreen(session, tweaksTab, settingsCatalog, engine, permissions),
		newAppsScreen(session, appsCatalog, options.DryRun, permissions),
	}
	model := newApp(options, tabs)
	model.macOS = engine.Checker.MacOS
	program := tea.NewProgram(model)
	stop := quitOnSignal(program)
	defer stop()
	_, err = program.Run()
	return err
}

// quitOnSignal ends the program when the terminal window closes (SIGHUP) or blumac is
// asked to stop (SIGTERM, SIGINT), so the deferred cleanup still runs.
func quitOnSignal(program *tea.Program) (stop func()) {
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGHUP, syscall.SIGTERM, syscall.SIGINT)
	done := make(chan struct{})
	go func() {
		select {
		case <-signals:
			program.Quit()
		case <-done:
		}
	}()
	return func() {
		signal.Stop(signals)
		close(done)
	}
}

// screen is the content of one tab.
type screen interface {
	Init() tea.Cmd
	Title() string
	Help() string
	Busy() bool      // work is running that must not be cut off by q
	Typing() bool    // a text field is being edited: keys are text, not shortcuts
	Message() string // one line above the footer, e.g. progress or an outcome
	Update(msg tea.Msg) (screen, tea.Cmd)
	View() string
}

type app struct {
	options Options
	tabs    []screen
	active  int
	width   int
	height  int
	macOS   string // product version of this Mac, e.g. "27.2.1"; empty if unknown
}

func newApp(options Options, tabs []screen) app {
	return app{options: options, tabs: tabs}
}

// Init starts the initial work of every tab, e.g. the status checks.
func (a app) Init() tea.Cmd {
	cmds := make([]tea.Cmd, len(a.tabs))
	for i, tab := range a.tabs {
		cmds[i] = tab.Init()
	}
	return tea.Batch(cmds...)
}

func (a app) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.width, a.height = msg.Width, msg.Height
		return a.resizeTabs(msg), nil
	case tea.KeyPressMsg:
		// While a field is edited (e.g. the password), q, tab and 1-3 are text; only ctrl+c quits.
		if a.tabs[a.active].Typing() && msg.String() != "ctrl+c" {
			return a.updateTab(a.active, msg)
		}
		if updated, cmd, handled := a.handleGlobalKey(msg.String()); handled {
			return updated, cmd
		}
	case tea.MouseClickMsg:
		click := msg.Mouse()
		if tab := a.tabAt(click.X, click.Y); click.Button == tea.MouseLeft && tab >= 0 {
			return a.switchTo(tab), nil
		}
		return a.updateTab(a.active, toContent(click))
	}
	if isInput(msg) {
		return a.updateTab(a.active, msg)
	}
	return a.broadcast(msg)
}

// isInput reports whether msg is keyboard or mouse input, which only the active tab gets.
func isInput(msg tea.Msg) bool {
	switch msg.(type) {
	case tea.KeyPressMsg, tea.KeyReleaseMsg, tea.MouseMsg, tea.PasteMsg:
		return true
	}
	return false
}

// toContent moves a click into the coordinates of the tab content,
// which starts below the padding, header, divider and a blank line.
func toContent(click tea.Mouse) tea.MouseClickMsg {
	click.X -= horizontalPadding
	click.Y -= verticalPadding + 3
	return tea.MouseClickMsg(click)
}

// broadcast passes msg to every tab, so results of background work
// (e.g. finished status checks) reach their tab even when it is not shown.
func (a app) broadcast(msg tea.Msg) (app, tea.Cmd) {
	cmds := make([]tea.Cmd, len(a.tabs))
	for i := range a.tabs {
		a, cmds[i] = a.updateTab(i, msg)
	}
	return a, tea.Batch(cmds...)
}

// updateTab passes msg to one tab.
func (a app) updateTab(index int, msg tea.Msg) (app, tea.Cmd) {
	updated, cmd := a.tabs[index].Update(msg)
	a.tabs[index] = updated
	return a, cmd
}

// resizeTabs tells every tab how much space it has inside the window chrome.
func (a app) resizeTabs(window tea.WindowSizeMsg) app {
	content := tea.WindowSizeMsg{
		Width:  max(window.Width-2*horizontalPadding, 0),
		Height: max(window.Height-chromeHeight, 1),
	}
	a, _ = a.broadcast(content)
	return a
}

// busy reports whether any tab runs work that q must not cut off.
func (a app) busy() bool {
	for _, tab := range a.tabs {
		if tab.Busy() {
			return true
		}
	}
	return false
}

// switchTo shows another tab, unless changes are running: they stay in view until they are done.
func (a app) switchTo(tab int) app {
	if !a.busy() {
		a.active = tab
	}
	return a
}

// handleGlobalKey handles keys that work in every tab.
func (a app) handleGlobalKey(key string) (app, tea.Cmd, bool) {
	switch key {
	case "ctrl+c":
		return a, tea.Quit, true
	case "q":
		if a.busy() {
			return a, nil, true
		}
		return a, tea.Quit, true
	case "tab":
		return a.switchTo((a.active + 1) % len(a.tabs)), nil, true
	case "shift+tab":
		return a.switchTo((a.active - 1 + len(a.tabs)) % len(a.tabs)), nil, true
	}
	// Number keys jump to a tab: 1 = first tab.
	if number, err := strconv.Atoi(key); err == nil && number >= 1 && number <= len(a.tabs) {
		return a.switchTo(number - 1), nil, true
	}
	return a, nil, false
}

func (a app) View() tea.View {
	// Cut lines to the window, so the terminal never wraps them and breaks the layout.
	fit := lipgloss.NewStyle().MaxWidth(max(a.width-2*horizontalPadding, 1))
	// Fill the tab to its full height, so the footer always sits at the bottom of the window.
	tab := fit.Height(max(a.height-chromeHeight, 0)).Render(a.tabs[a.active].View())
	content := lipgloss.JoinVertical(lipgloss.Left,
		a.header(), a.divider(), "", tab, strings.Repeat("\n", messageGap-1), // messageGap blank lines
		fit.Render(a.tabs[a.active].Message()), fit.Render(a.footer()))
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
	return renderHelp(keys)
}

// renderHelp highlights the key of each "key description" entry, e.g. "q quit".
func renderHelp(help string) string {
	entries := strings.Split(help, " · ")
	for i, entry := range entries {
		key, description, _ := strings.Cut(entry, " ")
		entries[i] = keyStyle.Render(key) + " " + description
	}
	return strings.Join(entries, mutedStyle.Render(" · "))
}
