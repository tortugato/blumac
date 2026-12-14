package tui

import (
	"cmp"
	"context"
	"slices"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/tortugato/blumac/internal/settings"
)

const (
	// maxParallelChecks limits how many check commands run at the same time.
	maxParallelChecks = 8
	// contentTop is the number of fixed lines above the list or detail view:
	// summary, the boxed buttons and a blank line.
	contentTop = 1 + buttonHeight + 1
	// buttonTop is the first line of the buttons.
	buttonTop = 1
)

// settingsScreen lists every setting by group with its live status; the user
// selects settings (or a preset) and opens a detail view per setting.
type settingsScreen struct {
	tab          settingsTab
	settings     []settings.Setting
	statuses     []settings.Status
	engine       settings.Engine
	selection    selection
	panelList         // the list; its cursor is an index into settings
	showDetail   bool // the detail view of the setting under the cursor is open
	detail       scroller
	notice       string  // hint above the footer, until the next key or click
	result       string  // outcome of the last run above the footer, until the next key or click
	resultFailed bool    // a change of the last run failed
	dialog       *dialog // open dialog in place of the list, or nil
	run          *run    // changes in progress, or nil
	// session ends when blumac quits; it bounds checks, changes and the sudo keep-alive.
	session     context.Context
	permissions *permissions // admin rights and Full Disk Access; shared by all tabs and copies of the screen
}

// statusMsg carries the result of one status check.
type statusMsg struct {
	index  int
	status settings.Status
}

func newSettingsScreen(session context.Context, tab settingsTab, catalog []settings.Setting, engine settings.Engine, permissions *permissions) screen {
	sorted := listOrder(tab.settingsOf(catalog))
	return settingsScreen{
		tab:         tab,
		selection:   selection{preset: tab.presets[0]},
		settings:    sorted,
		statuses:    make([]settings.Status, len(sorted)), // all start as Checking
		engine:      engine,
		panelList:   panelList{cursor: firstChangeable(sorted)},
		session:     session,
		permissions: permissions,
	}
}

// firstChangeable is where the cursor starts: the first setting below the checks.
func firstChangeable(sorted []settings.Setting) int {
	return max(slices.IndexFunc(sorted, func(setting settings.Setting) bool { return rank(setting) > 0 }), 0)
}

// listOrder sorts the catalog the way the list shows it: the checks first, then the
// groups in catalog order; inside each, the main settings before expert and optional ones.
func listOrder(catalog []settings.Setting) []settings.Setting {
	groups := map[string]int{}
	for _, setting := range catalog {
		if _, ok := groups[listHeading(setting)]; !ok {
			groups[listHeading(setting)] = len(groups)
		}
	}
	sorted := slices.Clone(catalog)
	slices.SortStableFunc(sorted, func(a, b settings.Setting) int {
		return cmp.Or(
			cmp.Compare(rank(a), rank(b)),
			cmp.Compare(groups[listHeading(a)], groups[listHeading(b)]),
			compareBool(isExtra(a), isExtra(b)),
		)
	})
	return sorted
}

// isExtra reports whether a setting is shown below the Expert or Optional divider.
func isExtra(setting settings.Setting) bool {
	return setting.Tier == settings.TierExpert || setting.Optional
}

func compareBool(a, b bool) int {
	switch {
	case a == b:
		return 0
	case a:
		return 1
	}
	return -1
}

func rank(setting settings.Setting) int {
	if setting.Tier == settings.TierCheckOnly {
		return 0
	}
	return 1
}

func (s settingsScreen) Title() string { return s.tab.title }

func (s settingsScreen) Help() string {
	switch {
	case s.run != nil:
		return "↑↓ move · changes are running, tabs and q work again when they are done"
	case s.dialog != nil:
		return "enter confirm · esc cancel"
	case s.showDetail:
		return "↑↓ scroll · space select · esc back"
	}
	return s.moveHelp() + " · space select · enter details" // the buttons show their own keys
}

// Init runs all status checks in the background, a few at a time. The first tab
// also asks for the permissions that some checks need.
func (s settingsScreen) Init() tea.Cmd {
	checks := s.recheck(func(int) bool { return true })
	if s.tab.title != securityTab.title {
		return checks
	}
	return tea.Batch(checks, s.checkPermissions())
}

// recheck runs the status checks of the settings that match, a few at a time.
func (s settingsScreen) recheck(matches func(i int) bool) tea.Cmd {
	limit := make(chan struct{}, maxParallelChecks)
	var cmds []tea.Cmd
	for i, setting := range s.settings {
		if !matches(i) {
			continue
		}
		cmds = append(cmds, s.owned(func() tea.Msg {
			limit <- struct{}{}
			defer func() { <-limit }()
			return statusMsg{index: i, status: s.engine.Check(s.session, setting)}
		}))
	}
	return tea.Batch(cmds...)
}

func (s settingsScreen) Update(msg tea.Msg) (screen, tea.Cmd) {
	switch msg := msg.(type) {
	case ownedMsg:
		return s.handleOwned(msg)
	case tea.PasteMsg:
		return s.dialogInput(msg), nil
	case tea.WindowSizeMsg:
		s.width = msg.Width
		s.list = s.list.withHeight(msg.Height - contentTop)
		s.detail = s.detail.withHeight(msg.Height - contentTop)
		return s.moveCursor(0), nil // keep the cursor in view
	case tea.KeyPressMsg:
		s.notice = ""
		if s.dialog != nil {
			return s.dialogKey(msg)
		}
		s.result = "" // keep the outcome while closing the failure dialog
		return s.handleKey(msg.String())
	case tea.MouseClickMsg:
		s.notice = ""
		if s.dialog != nil {
			return s.dialogClick(msg.Mouse())
		}
		s.result = ""
		return s.handleClick(msg.Mouse())
	}
	if s.showDetail {
		s.detail = s.detail.update(msg, len(s.detailLines()))
	} else {
		s.list = s.list.update(msg, len(s.listLines()))
	}
	return s, nil
}

func (s settingsScreen) View() string {
	content := s.view(s.listLines())
	switch {
	case s.dialog != nil:
		content = s.dialog.view(s.width)
	case s.showDetail:
		content = s.detail.view(s.detailLines())
	}
	return lipgloss.JoinVertical(lipgloss.Left,
		s.summary(), renderButtons(s.buttons()), "", content)
}

// Message is shown above the footer: the progress of a run, a hint, or the outcome of
// the last run. A coloured bar makes it stand out: yellow, green on success, red on failure.
func (s settingsScreen) Message() string {
	progress := ""
	switch {
	case s.run != nil && s.run.login != nil:
		progress = "Admin rights: confirm with Touch ID or your password…"
	case s.run != nil && s.run.access != nil && s.run.access.waiting:
		progress = "Full Disk Access: turn it on in System Settings…"
	case s.run != nil && s.run.next < len(s.run.queue):
		verb := map[change]string{applyChange: "Applying", revertChange: "Reverting", turnOffChange: "Turning off", checkChange: "Checking"}[s.run.change]
		progress = verb + " " + strconv.Itoa(s.run.next+1) + " of " + strconv.Itoa(len(s.run.queue)) + ": " +
			s.settings[s.run.queue[s.run.next]].Title + "…"
	}
	return statusMessage(progress, s.notice, s.result, s.resultFailed)
}

// statusMessage picks the line above the footer: progress or a hint in yellow, else the
// outcome of the last run in green, or red when something failed.
func statusMessage(progress, notice, result string, failed bool) string {
	switch {
	case progress != "":
		return messageBar(noticeStyle, noticeStyle.Bold(true).Render(progress))
	case notice != "":
		return messageBar(noticeStyle, noticeStyle.Bold(true).Render(notice))
	case result != "" && failed:
		return messageBar(notAppliedStyle, result)
	case result != "":
		return messageBar(appliedStyle, result)
	}
	return ""
}

func messageBar(color lipgloss.Style, text string) string {
	return color.Render("▌") + " " + text
}

// Busy reports whether changes are running; blumac does not quit with q meanwhile.
func (s settingsScreen) Busy() bool { return s.run != nil }

// handleKey handles the keys of both views. While changes run, only moving and scrolling work.
func (s settingsScreen) handleKey(key string) (screen, tea.Cmd) {
	if s.run != nil && slices.Contains([]string{"space", "p", "a", "r", "b"}, key) {
		return s, nil
	}
	switch key {
	case "space":
		s.selection = s.selection.toggle(s.settings, s.statuses, s.cursor)
	case "p":
		if !s.showDetail {
			s.selection = s.selection.next(s.tab.presets)
		}
	case "a", "r", "b":
		return s.action(key)
	case "enter":
		s.showDetail = true
		s.detail = scroller{height: s.detail.height}
	case "esc":
		s.showDetail = false
	default:
		if s.showDetail {
			s.detail = s.detail.scrollBy(s.detail.keyStep(key), len(s.detailLines()))
		} else {
			s.panelList = s.navigate(key, len(s.settings), s.listLines())
		}
	}
	return s, nil
}

// handleClick handles a left click on a button or a list row (x, y relative to the tab content).
func (s settingsScreen) handleClick(click tea.Mouse) (screen, tea.Cmd) {
	if click.Button != tea.MouseLeft {
		return s, nil
	}
	if click.Y >= buttonTop && click.Y < buttonTop+buttonHeight {
		if key := buttonAt(s.buttons(), click.X); key != "" {
			return s.handleKey(key)
		}
		return s, nil
	}
	if !s.showDetail {
		return s.clickRow(click.X, click.Y-contentTop)
	}
	return s, nil
}

// action starts applying, reverting or restoring from a backup.
func (s settingsScreen) action(key string) (screen, tea.Cmd) {
	switch key {
	case "a":
		return s.startChange(applyChange)
	case "r":
		return s.startChange(revertChange)
	}
	s.dialog = s.restoreDialog()
	return s, nil
}

// targets returns the settings that apply and revert act on: in the detail view
// the setting shown, otherwise the selection, or the setting under the cursor if nothing is selected.
func (s settingsScreen) targets() []int {
	if !s.showDetail {
		var selected []int
		for i, setting := range s.settings {
			if s.selection.has(setting, s.statuses[i]) {
				selected = append(selected, i)
			}
		}
		if len(selected) > 0 {
			return selected
		}
	}
	if selectable(s.settings[s.cursor], s.statuses[s.cursor]) {
		return []int{s.cursor}
	}
	return nil
}

// buttons are the actions shown above the content; every button also has a key.
// Narrow windows get short labels, so the row still fits.
func (s settingsScreen) buttons() []button {
	buttons := s.buttonsWith(false)
	if lipgloss.Width(renderButtons(buttons)) > s.width {
		buttons = s.buttonsWith(true)
	}
	return buttons
}

func (s settingsScreen) buttonsWith(short bool) []button {
	toApply, toRevert := 0, 0
	for _, i := range s.targets() {
		switch s.statuses[i].State {
		case settings.Applied:
			toRevert++
		case settings.NotApplied, settings.NeedsAdmin:
			toApply++
		case settings.NeedsFullDiskAccess:
			toApply++
			if s.recorded(i) {
				toRevert++
			}
		}
	}
	first := button{label: presetLabel(s.selection.preset, short), key: "p", enabled: true}
	last := button{label: restoreLabel(short), key: "b", enabled: true}
	if s.showDetail {
		first = button{label: "‹ Back", key: "esc", enabled: true}
		last = button{label: s.selectLabel(), key: "space", enabled: selectable(s.settings[s.cursor], s.statuses[s.cursor])}
	}
	buttons := []button{
		first,
		{label: countLabel("Apply", toApply), key: "a", enabled: toApply > 0},
		{label: countLabel("Revert", toRevert), key: "r", enabled: toRevert > 0},
		last,
	}
	for i, width := range s.buttonWidths(short) {
		buttons[i].width = width
		buttons[i].enabled = buttons[i].enabled && s.dialog == nil && s.run == nil
	}
	return buttons
}

// buttonWidths fit the longest label each button can show, in both views,
// so the buttons never change size or move.
func (s settingsScreen) buttonWidths(short bool) []int {
	presets := make([]string, 0, presetCustom+1)
	for p := range presetCustom + 1 {
		presets = append(presets, presetLabel(p, short))
	}
	most := len(s.settings)
	return []int{
		max(slotWidth("p", presets...), slotWidth("esc", "‹ Back")),
		slotWidth("a", countLabel("Apply", most)),
		slotWidth("r", countLabel("Revert", most)),
		max(slotWidth("b", restoreLabel(short)), slotWidth("space", "Select", "Unselect")),
	}
}

func presetLabel(p preset, short bool) string {
	if short {
		return p.String()
	}
	return "Preset: " + p.String()
}

func restoreLabel(short bool) string {
	if short {
		return "Restore"
	}
	return "Restore backup"
}

func (s settingsScreen) selectLabel() string {
	if s.selection.has(s.settings[s.cursor], s.statuses[s.cursor]) {
		return "Unselect"
	}
	return "Select"
}

// countLabel adds a count to a button label when more than one setting is affected.
func countLabel(label string, count int) string {
	if count > 1 {
		return label + " " + strconv.Itoa(count)
	}
	return label
}

// summary counts applied settings per tier, e.g. "Recommended 18/21 · Expert 6/13 · Checks 7/7",
// with a legend of the state icons when it fits.
func (s settingsScreen) summary() string {
	tiers := []struct{ tier, label string }{
		{settings.TierRecommended, "Recommended"},
		{settings.TierExpert, "Expert"},
		{settings.TierCheckOnly, "Checks"},
		{settings.TierTweak, "Tweaks"},
	}
	parts := make([]string, 0, len(tiers)+1)
	for _, tier := range tiers {
		if indices := s.tierIndices(tier.tier); len(indices) > 0 { // only the tiers of this tab
			parts = append(parts, tier.label+" "+s.countText(indices))
		}
	}
	if checking := s.checking(); checking > 0 {
		parts = append(parts, "checking "+strconv.Itoa(checking)+"…")
	}
	icons := legend(slices.ContainsFunc(s.settings, settings.Setting.Required))
	if slices.ContainsFunc(s.settings, settings.Setting.LowersSecurity) {
		icons += dotSeparator + warningMark + " lowers security"
	}
	return beside(strings.Join(parts, dotSeparator), icons, s.width)
}

func (s settingsScreen) tierIndices(tier string) []int {
	var indices []int
	for i, setting := range s.settings {
		if setting.Tier == tier {
			indices = append(indices, i)
		}
	}
	return indices
}

// countText is "applied/total" without optional settings and those this Mac cannot have:
// green when complete, red when a required setting is missing, plain when only expert ones or tweaks are off.
func (s settingsScreen) countText(indices []int) string {
	applied, total, missing := 0, 0, false
	for _, i := range indices {
		setting := s.settings[i]
		if setting.Optional || s.statuses[i].State == settings.Unsupported {
			continue
		}
		total++
		switch s.statuses[i].State {
		case settings.Applied:
			applied++
		case settings.NotApplied:
			missing = missing || setting.Required()
		}
	}
	text := strconv.Itoa(applied) + "/" + strconv.Itoa(total)
	switch {
	case applied == total:
		return appliedStyle.Render(text)
	case missing:
		return notAppliedStyle.Render(text)
	}
	return text
}

// legend explains the state icons; ✗ only where a tab has required settings.
func legend(required bool) string {
	if !required {
		return appliedStyle.Render("✓") + " applied" + dotSeparator + "○ not applied"
	}
	return strings.Join([]string{
		appliedStyle.Render("✓") + " applied",
		notAppliedStyle.Render("✗") + " not applied",
		"○ optional, not applied",
	}, dotSeparator)
}

// beside puts right after left with a wide gap, or leaves it out when both do not fit.
func beside(left, right string, width int) string {
	const gap = "      "
	if lipgloss.Width(left+gap+right) > width {
		return left
	}
	return left + gap + right
}

func (s settingsScreen) checking() int {
	count := 0
	for _, status := range s.statuses {
		if status.State == settings.Checking {
			count++
		}
	}
	return count
}
