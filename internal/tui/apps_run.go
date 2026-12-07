package tui

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/tortugato/blumac/internal/apps"
	"github.com/tortugato/blumac/internal/privilege"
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
	queue       []int  // app indices
	next        int    // position in queue of the app being installed or removed
	step        string // progress of a step that is not about one app, e.g. "Updating Homebrew…"
	done        int    // apps installed or removed
	failed      []string
	updateError string   // brew update failed; the installs used the package lists brew had
	leftovers   []string // files in ~/Library that removed apps left behind
	trashed     int
	trashFailed []string
}

// Messages of an apps run, in the order they arrive.
type (
	brewUpdatedMsg struct{ err error }
	appDoneMsg     struct {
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

// beginRun starts installing or removing the queue: first admin rights if needed, then one app after another.
func (s appsScreen) beginRun(action appAction, queue []int) (appsScreen, tea.Cmd) {
	s.dialog, s.result = nil, ""
	s.run = &appRun{action: action, queue: queue}
	if s.dryRun || !s.needsAdmin(action, queue) {
		return s.afterSudo()
	}
	ctx := s.session
	return s, ownedBy(appsTitle, func() tea.Msg { return sudoCheckedMsg{active: privilege.Active(ctx)} })
}

// handleRunMsg moves a run on when one of its steps is done.
func (s appsScreen) handleRunMsg(msg tea.Msg) (appsScreen, tea.Cmd) {
	switch msg := msg.(type) {
	case sudoCheckedMsg:
		if msg.active {
			return s.afterSudo()
		}
		done := func(err error) tea.Msg { return ownedMsg{owner: appsTitle, msg: sudoDoneMsg{err: err}} }
		return s, tea.ExecProcess(privilege.Authenticate(), done)
	case sudoDoneMsg:
		if msg.err != nil {
			s.run, s.notice = nil, "No admin rights: nothing was changed."
			return s, nil
		}
		return s.afterSudo()
	case brewUpdatedMsg:
		if msg.err != nil {
			s.run.updateError = msg.err.Error()
		}
		s.run.step = ""
		return s.nextApp()
	case appDoneMsg:
		return s.appDone(msg)
	case trashDoneMsg:
		s.run.trashed, s.run.trashFailed = msg.moved, msg.failed
		return s.finishRun()
	}
	return s.handleHomebrewMsg(msg)
}

// afterSudo keeps the sudo session alive, then updates Homebrew before installing.
func (s appsScreen) afterSudo() (appsScreen, tea.Cmd) {
	if !s.dryRun && s.needsAdmin(s.run.action, s.run.queue) && !*s.keepingAlive {
		*s.keepingAlive = true
		go privilege.KeepAlive(s.session)
	}
	if s.run.action != installApps || s.dryRun {
		return s.nextApp()
	}
	s.run.step = "Updating Homebrew's package lists…"
	brew, ctx := s.brew, s.session
	return s, ownedBy(appsTitle, func() tea.Msg { return brewUpdatedMsg{err: brew.Update(ctx)} })
}

// nextApp installs or removes the next app, or finishes when all are done.
func (s appsScreen) nextApp() (appsScreen, tea.Cmd) {
	if s.run.next >= len(s.run.queue) {
		return s.appsDone()
	}
	index := s.run.queue[s.run.next]
	brew, ctx, app, status, action, dryRun := s.brew, s.session, s.apps[index], s.statuses[index], s.run.action, s.dryRun
	return s, ownedBy(appsTitle, func() tea.Msg {
		msg := runAppAction(ctx, brew, app, status, action, dryRun)
		msg.index = index
		return msg
	})
}

// runAppAction installs or removes one app; a removed cask's leftovers in ~/Library are
// looked up by the bundle ID, which is read while the app is still there. A dry run
// changes nothing, but still looks up the leftovers.
func runAppAction(ctx context.Context, brew apps.Brew, app apps.App, status apps.Status, action appAction, dryRun bool) appDoneMsg {
	if action == installApps {
		if dryRun {
			return appDoneMsg{}
		}
		return appDoneMsg{err: brew.Install(ctx, app)}
	}
	var bundle apps.AppBundle
	if app.IsCask() && status.AppPath != "" {
		bundle = apps.ReadBundle(ctx, status.AppPath)
	}
	if !dryRun {
		if err := brew.Uninstall(ctx, app); err != nil {
			return appDoneMsg{err: err}
		}
	}
	home, err := os.UserHomeDir()
	if bundle == (apps.AppBundle{}) || err != nil {
		return appDoneMsg{}
	}
	isApp := func(bundleID string) bool { return apps.IsApp(ctx, bundleID) }
	return appDoneMsg{leftovers: apps.Leftovers(filepath.Join(home, "Library"), bundle, isApp)}
}

// appDone records the outcome of one app and moves on to the next.
func (s appsScreen) appDone(msg appDoneMsg) (appsScreen, tea.Cmd) {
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
	s.run.next++
	return s.nextApp()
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
	if failed := len(run.failed) + len(run.trashFailed); failed > 0 {
		parts = append(parts, notAppliedStyle.Bold(true).Render("✗ "+strconv.Itoa(failed)+" failed"))
	}
	return strings.Join(parts, dotSeparator)
}

// progress is the step of a run in progress, e.g. "Installing 2 of 5: Firefox…".
func (s appsScreen) progress() string {
	if s.run.step != "" || s.run.next >= len(s.run.queue) {
		return s.run.step
	}
	verb := map[appAction]string{installApps: "Installing", uninstallApps: "Uninstalling"}[s.run.action]
	return verb + " " + strconv.Itoa(s.run.next+1) + " of " + strconv.Itoa(len(s.run.queue)) + ": " +
		s.apps[s.run.queue[s.run.next]].Name + "…"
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
