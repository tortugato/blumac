package tui

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/tortugato/blumac/internal/apps"
)

// appAction is what a run of the Apps tab does.
type appAction int

const (
	installApps appAction = iota
	uninstallApps
	getHomebrew
)

// appRun installs or removes apps one after another, or installs Homebrew.
type appRun struct {
	action      appAction
	queue       []int                  // app indices; the apps that need admin rights come first
	admin       int                    // how many apps at the start of queue need admin rights; they run together in the terminal
	next        int                    // position in queue of the app being installed or removed
	bundles     map[int]apps.AppBundle // identity of each app to remove, read before removing
	session     *apps.Session          // brew running in blumac's pseudo-terminal, or nil
	sessionApp  int                    // the app the session is for, or adminSession
	sessionArgs []string               // what the session runs brew with
	zapBlocked  bool                   // --zap hit a folder macOS protects; apps were removed without it
	output      string                 // the line brew is printing now
	cancelled   bool                   // the user cancelled the password prompt
	step        string                 // progress of a step that is not about one app, e.g. "Updating Homebrew…"
	done        int                    // apps installed or removed
	failed      []string
	updateError string   // brew update failed; the installs used the package lists brew had
	leftovers   []string // files in ~/Library that removed apps left behind
	trashed     int
	trashFailed []string
}

// adminSession marks the session that installs or removes all apps that need admin rights.
const adminSession = -1

// Messages of an apps run, in the order they arrive.
type (
	brewUpdatedMsg    struct{ err error }
	bundlesReadMsg    struct{ bundles map[int]apps.AppBundle }
	sessionStartedMsg struct {
		session *apps.Session
		err     error
	}
	sessionEventMsg struct{ event apps.SessionEvent }
	zapRetryMsg     struct{ indices []int }
	adminResultsMsg struct{ results []appDoneMsg }
	brewDoneMsg     struct {
		index int
		err   error
	}
	appDoneMsg struct {
		index     int
		err       error
		leftovers []string
	}
	trashDoneMsg struct {
		moved  int
		failed []string
	}
)

// actionQueue is the targets that install or uninstall would change, in list order.
func (s appsScreen) actionQueue(action appAction) []int {
	var queue []int
	for _, i := range s.targets() {
		state := s.statuses[i].State
		if (action == installApps && (state == apps.NotInstalled || state == apps.NoHomebrew)) ||
			(action == uninstallApps && state == apps.Installed) {
			queue = append(queue, i)
		}
	}
	return queue
}

// needsAdmin reports whether installing or removing any app of the queue runs steps with sudo.
func (s appsScreen) needsAdmin(action appAction, queue []int) bool {
	for _, i := range queue {
		if (action == installApps && s.statuses[i].InstallAdmin) || (action == uninstallApps && s.statuses[i].RemoveAdmin) {
			return true
		}
	}
	return false
}

// beginRun starts installing or removing the queue: first updating Homebrew (install) or
// reading the bundle IDs (uninstall), then the apps that need admin rights together in
// the terminal, then the others one after another in the background.
func (s appsScreen) beginRun(action appAction, queue []int) (appsScreen, tea.Cmd) {
	s.dialog, s.result = nil, ""
	if err := s.withoutAccess(); err != nil {
		return s, nil
	}
	s.run = &appRun{action: action, queue: queue}
	if !s.dryRun { // a dry run runs no brew, so it needs no terminal
		s.run.queue, s.run.admin = s.adminFirst(action, queue)
	}
	if action == uninstallApps {
		s.run.step = "Reading the apps' bundle IDs…"
		return s, s.readBundles()
	}
	if s.dryRun {
		return s.nextApp()
	}
	s.run.step = "Updating Homebrew's package lists…"
	brew, ctx := s.brew, s.session
	return s, ownedBy(appsTitle, func() tea.Msg { return brewUpdatedMsg{err: brew.Update(ctx)} })
}

// adminFirst moves the apps that need admin rights to the front of the queue and counts them.
func (s appsScreen) adminFirst(action appAction, queue []int) ([]int, int) {
	var admin, others []int
	for _, i := range queue {
		if s.needsAdmin(action, []int{i}) {
			admin = append(admin, i)
		} else {
			others = append(others, i)
		}
	}
	return append(admin, others...), len(admin)
}

// readBundles reads the identity of every cask app to remove, while the apps are still there.
func (s appsScreen) readBundles() tea.Cmd {
	ctx, paths := s.session, map[int]string{}
	for _, i := range s.run.queue {
		if s.apps[i].IsCask() && s.statuses[i].AppPath != "" {
			paths[i] = s.statuses[i].AppPath
		}
	}
	return ownedBy(appsTitle, func() tea.Msg {
		bundles := map[int]apps.AppBundle{}
		for i, path := range paths {
			bundles[i] = apps.ReadBundle(ctx, path)
		}
		return bundlesReadMsg{bundles: bundles}
	})
}

// handleRunMsg moves a run on when one of its steps is done.
func (s appsScreen) handleRunMsg(msg tea.Msg) (appsScreen, tea.Cmd) {
	switch msg := msg.(type) {
	case brewUpdatedMsg:
		if msg.err != nil {
			s.run.updateError = msg.err.Error()
		}
		return s.runAdmin()
	case bundlesReadMsg:
		s.run.bundles = msg.bundles
		return s.runAdmin()
	case sessionStartedMsg:
		if msg.err != nil {
			return s.sessionDone(msg.err)
		}
		s.run.session = msg.session
		return s, s.listen()
	case sessionEventMsg:
		return s.sessionEvent(msg.event)
	case zapRetryMsg:
		return s.removeWithoutZap(msg.indices)
	case adminResultsMsg:
		for _, result := range msg.results {
			s = s.record(result)
		}
		s.run.next, s.run.step = s.run.admin, ""
		return s.nextApp()
	case brewDoneMsg:
		return s.brewDone(msg)
	case appDoneMsg:
		s = s.record(msg)
		s.run.next++
		return s.nextApp()
	case trashDoneMsg:
		s.run.trashed, s.run.trashFailed = msg.moved, msg.failed
		return s.finishRun()
	}
	return s.handleHomebrewMsg(msg)
}

// runAdmin installs or removes all apps that need admin rights in one brew call, so
// macOS asks only once for Touch ID or the password.
func (s appsScreen) runAdmin() (appsScreen, tea.Cmd) {
	s.run.step = ""
	if s.run.admin == 0 {
		return s.nextApp()
	}
	admin := s.run.queue[:s.run.admin]
	names := make([]string, len(admin))
	for n, i := range admin {
		names[n] = s.apps[i].Name
	}
	verb := map[appAction]string{installApps: "Installing", uninstallApps: "Uninstalling"}[s.run.action]
	s.run.step = verb + " " + strings.Join(names, ", ") + " (asks for Touch ID or your password)…"
	return s.startSession(adminSession, s.brewArgs(admin))
}

// brewArgs is the brew command that installs or removes the apps in one call. Apps that
// share a call need admin rights, so they are all casks.
func (s appsScreen) brewArgs(indices []int) []string {
	args := s.apps[indices[0]].InstallArgs()
	if s.run.action == uninstallApps {
		args = s.apps[indices[0]].UninstallArgs()
	}
	for _, i := range indices[1:] {
		args = append(args, s.apps[i].Package())
	}
	return args
}

// startSession runs brew in blumac's own pseudo-terminal, where sudo may ask.
func (s appsScreen) startSession(app int, args []string) (appsScreen, tea.Cmd) {
	s.run.sessionApp, s.run.sessionArgs, s.run.output, s.run.cancelled = app, args, "", false
	brew, ctx := s.brew, s.session
	return s, ownedBy(appsTitle, func() tea.Msg {
		session, err := brew.Start(ctx, args...)
		return sessionStartedMsg{session: session, err: err}
	})
}

// listen waits for the next event of the session.
func (s appsScreen) listen() tea.Cmd {
	events := s.run.session.Events
	return ownedBy(appsTitle, func() tea.Msg { return sessionEventMsg{event: <-events} })
}

// sessionEvent shows brew's progress, asks for the password when sudo wants it,
// and moves on when brew is done.
func (s appsScreen) sessionEvent(event apps.SessionEvent) (appsScreen, tea.Cmd) {
	switch {
	case event.Done:
		s.run.session = nil
		if s.dialog != nil && s.dialog.kind == passwordDialog {
			s.dialog = nil // brew ended while asking, e.g. after three wrong passwords
		}
		return s.sessionDone(event.Err)
	case event.Prompt:
		s.dialog = passwordPrompt("Homebrew needs admin rights for this step.", event.Retry)
	case event.Line != "":
		s.run.output = event.Line
	}
	return s, s.listen()
}

// sessionDone records how brew ended: for the apps that need admin rights, brew is asked
// which of them changed, because one call reports only whether all of them worked.
func (s appsScreen) sessionDone(err error) (appsScreen, tea.Cmd) {
	if err != nil && s.run.cancelled {
		err = errors.New("cancelled at the password prompt")
	}
	s.run.output = ""
	if apps.ZapBlocked(err) && slices.Contains(s.run.sessionArgs, "--zap") {
		return s, s.installedOfSession()
	}
	if s.run.sessionApp == adminSession {
		s.run.step = "Checking the result…"
		return s, s.checkAdmin(err)
	}
	s.run.step = ""
	return s.brewDone(brewDoneMsg{index: s.run.sessionApp, err: err})
}

// installedOfSession asks brew which apps of the session are still installed, so they
// can be removed again without --zap: brew stops a zap at the first folder macOS protects.
func (s appsScreen) installedOfSession() tea.Cmd {
	indices := []int{s.run.sessionApp}
	if s.run.sessionApp == adminSession {
		indices = slices.Clone(s.run.queue[:s.run.admin])
	}
	catalog := make([]apps.App, len(indices))
	for n, i := range indices {
		catalog[n] = s.apps[i]
	}
	brew, ctx := s.brew, s.session
	return ownedBy(appsTitle, func() tea.Msg {
		statuses := brew.Statuses(ctx, catalog)
		var installed []int
		for n, i := range indices {
			if statuses[n].State == apps.Installed {
				installed = append(installed, i)
			}
		}
		return zapRetryMsg{indices: installed}
	})
}

// removeWithoutZap runs the session again for the apps brew still lists, without --zap.
// blumac's leftovers check then offers what it can reach; protected files stay.
func (s appsScreen) removeWithoutZap(indices []int) (appsScreen, tea.Cmd) {
	s.run.zapBlocked = true
	if len(indices) == 0 {
		return s.sessionDone(nil)
	}
	s.run.step = "macOS protects some of the app's folders: removing it without brew's --zap…"
	return s.startSession(s.run.sessionApp, apps.WithoutZap(s.brewArgs(indices)))
}

// answerPassword types the password into sudo's prompt; esc cancels brew instead.
func (s appsScreen) answerPassword(key string) (appsScreen, tea.Cmd) {
	password := s.dialog.field.value
	s.dialog = nil
	if s.run == nil || s.run.session == nil {
		return s, nil
	}
	s.run.cancelled = answerPrompt(s.run.session, password, key)
	return s, nil
}

// checkAdmin asks brew which of the apps from the terminal are installed now, because one
// brew call reports only whether all of them worked; then it looks up the leftovers of removed ones.
func (s appsScreen) checkAdmin(ranError error) tea.Cmd {
	admin := slices.Clone(s.run.queue[:s.run.admin])
	brew, ctx, action, bundles := s.brew, s.session, s.run.action, s.run.bundles
	catalog := make([]apps.App, len(admin))
	for n, i := range admin {
		catalog[n] = s.apps[i]
	}
	return ownedBy(appsTitle, func() tea.Msg {
		statuses := brew.Statuses(ctx, catalog)
		results := make([]appDoneMsg, len(admin))
		for n, i := range admin {
			installed := statuses[n].State == apps.Installed
			results[n] = appDoneMsg{index: i}
			switch {
			case installed != (action == installApps):
				results[n].err = adminError(ranError)
			case action == uninstallApps:
				results[n].leftovers = leftoversOf(ctx, bundles[i])
			}
		}
		return adminResultsMsg{results: results}
	})
}

// adminError explains an app that brew did not install or remove in the terminal.
func adminError(ranError error) error {
	if ranError == nil {
		return errors.New("brew finished, but the app did not change")
	}
	return ranError
}

// nextApp installs or removes the next app, or finishes when all are done. It runs in
// a pseudo-terminal too: if a step needs sudo after all, macOS asks instead of brew failing.
func (s appsScreen) nextApp() (appsScreen, tea.Cmd) {
	if s.run.next >= len(s.run.queue) {
		return s.appsDone()
	}
	index := s.run.queue[s.run.next]
	if s.dryRun {
		return s.brewDone(brewDoneMsg{index: index})
	}
	return s.startSession(index, s.brewArgs([]int{index}))
}

// brewDone looks up the leftovers of a removed app, or records the outcome right away.
func (s appsScreen) brewDone(msg brewDoneMsg) (appsScreen, tea.Cmd) {
	bundle := s.run.bundles[msg.index]
	if msg.err != nil || s.run.action == installApps || bundle == (apps.AppBundle{}) {
		return s.handleRunMsg(appDoneMsg{index: msg.index, err: msg.err})
	}
	ctx := s.session
	return s, ownedBy(appsTitle, func() tea.Msg { return appDoneMsg{index: msg.index, leftovers: leftoversOf(ctx, bundle)} })
}

// leftoversOf finds what a removed app left in ~/Library.
func leftoversOf(ctx context.Context, bundle apps.AppBundle) []string {
	home, err := os.UserHomeDir()
	if bundle == (apps.AppBundle{}) || err != nil {
		return nil
	}
	isApp := func(bundleID string) bool { return apps.IsApp(ctx, bundleID) }
	return apps.Leftovers(filepath.Join(home, "Library"), bundle, isApp)
}

// record notes the outcome of one app.
func (s appsScreen) record(msg appDoneMsg) appsScreen {
	app := s.apps[msg.index]
	switch {
	case msg.err != nil:
		s.run.failed = append(s.run.failed, app.Name+": "+msg.err.Error())
	case s.dryRun:
		s.run.done++
	case s.run.action == installApps:
		s.run.done++
		s.statuses[msg.index].State = apps.Installed
	default:
		s.run.done++
		s.statuses[msg.index].State, s.statuses[msg.index].Version = apps.NotInstalled, ""
	}
	s.run.leftovers = append(s.run.leftovers, msg.leftovers...)
	return s
}

// appsDone asks about the leftovers of removed apps, if there are any, before the run ends.
func (s appsScreen) appsDone() (appsScreen, tea.Cmd) {
	slices.Sort(s.run.leftovers)
	s.run.leftovers = slices.Compact(s.run.leftovers) // apps of one maker can share files
	if len(s.run.leftovers) > 0 {
		s.dialog = s.leftoversDialog()
		return s, nil
	}
	return s.finishRun()
}

// moveLeftovers moves the leftovers to the Trash, one by one, so that one that fails does not stop the others.
func (s appsScreen) moveLeftovers() (appsScreen, tea.Cmd) {
	s.dialog = nil
	s.run.step = "Moving " + countText(len(s.run.leftovers), "leftover") + " to the Trash…"
	ctx, leftovers := s.session, s.run.leftovers
	return s, ownedBy(appsTitle, func() tea.Msg {
		var done trashDoneMsg
		for _, path := range leftovers {
			if err := apps.MoveToTrash(ctx, path); err != nil {
				done.failed = append(done.failed, shortenHome(path)+": "+err.Error())
				continue
			}
			done.moved++
		}
		return done
	})
}

// finishRun reports the outcome in one line above the footer, opens a dialog for
// what failed and checks the status of all apps again.
func (s appsScreen) finishRun() (appsScreen, tea.Cmd) {
	run := s.run
	s.run, s.dialog = nil, nil
	s.result = s.outcomeLine(run)
	s.resultFailed = len(run.failed)+len(run.trashFailed) > 0
	if s.resultFailed || run.updateError != "" {
		s.dialog = appsFailureDialog(run)
	}
	if s.dryRun {
		return s, nil
	}
	return s, s.refresh()
}

// outcomeLine is e.g. "✓ Uninstalled 2 · moved 9 leftovers to the Trash · ✗ 1 failed".
func (s appsScreen) outcomeLine(run *appRun) string {
	verb := map[appAction]string{installApps: "Installed", uninstallApps: "Uninstalled"}[run.action]
	parts := []string{appliedStyle.Bold(true).Render("✓ " + verb + " " + strconv.Itoa(run.done))}
	if s.dryRun {
		verb = map[appAction]string{installApps: "install", uninstallApps: "uninstall"}[run.action]
		parts = []string{messageStyle.Render("Dry run: would " + verb + " " + strconv.Itoa(run.done))}
	}
	if kept := len(run.leftovers) - run.trashed - len(run.trashFailed); kept > 0 && !s.dryRun {
		parts = append(parts, messageStyle.Render("kept "+countText(kept, "leftover")))
	}
	if run.trashed > 0 {
		parts = append(parts, messageStyle.Render("moved "+countText(run.trashed, "leftover")+" to the Trash"))
	}
	if run.zapBlocked {
		parts = append(parts, messageStyle.Render("kept files in folders macOS protects"))
	}
	if failed := len(run.failed) + len(run.trashFailed); failed > 0 {
		parts = append(parts, notAppliedStyle.Bold(true).Render("✗ "+strconv.Itoa(failed)+" failed"))
	}
	return strings.Join(parts, dotSeparator)
}

// progress is the step of a run in progress, e.g. "Installing 2 of 5: Firefox…".
// brew's current output line follows, e.g. "… · ==> Downloading https://…".
func (s appsScreen) progress() string {
	text := s.run.step
	if text == "" && s.run.next < len(s.run.queue) {
		verb := map[appAction]string{installApps: "Installing", uninstallApps: "Uninstalling"}[s.run.action]
		text = verb + " " + strconv.Itoa(s.run.next+1) + " of " + strconv.Itoa(len(s.run.queue)) + ": " +
			s.apps[s.run.queue[s.run.next]].Name + "…"
	}
	if s.run.output != "" {
		text += " · " + s.run.output
	}
	return text
}

// refresh asks brew for the status of all apps in the background.
func (s appsScreen) refresh() tea.Cmd {
	brew, ctx, catalog := s.brew, s.session, s.apps
	return ownedBy(appsTitle, func() tea.Msg { return appStatusesMsg{statuses: brew.Statuses(ctx, catalog)} })
}

// countText is e.g. "1 app" or "3 apps".
func countText(count int, noun string) string {
	if count == 1 {
		return "1 " + noun
	}
	return strconv.Itoa(count) + " " + noun + "s"
}
