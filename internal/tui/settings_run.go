package tui

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/tortugato/blumac/internal/privilege"
	"github.com/tortugato/blumac/internal/pty"
	"github.com/tortugato/blumac/internal/settings"
	"github.com/tortugato/blumac/internal/undo"
)

// maxListed is how many setting titles a dialog lists before "and N more".
const maxListed = 8

// browseKey opens the Finder file dialog; a ctrl key, so it never ends up in the path being typed.
const browseKey = "ctrl+o"

// change is what a run does to each setting.
type change int

const (
	applyChange change = iota
	revertChange
	turnOffChange // revert, and send settings without a record to the macOS default
	checkChange   // change nothing: check again with the permissions the checks need
)

// run is a sequence of changes in progress, one setting after another.
type run struct {
	change  change
	queue   []int  // setting indices
	next    int    // position in queue of the setting being changed
	backup  string // file to save a backup to before the first change, or ""
	results []runResult
	login   *privilege.Login // sudo logging in, or nil
	access  *accessRun       // Full Disk Access for the queue, or nil if not needed
}

type runResult struct {
	index  int
	result settings.Result
	err    error
}

// Messages of a run, in the order they arrive.
type (
	sudoCheckedMsg  struct{ active bool }
	loginStartedMsg struct {
		login *privilege.Login
		err   error
	}
	loginEventMsg struct{ event privilege.Event }
	backupDoneMsg struct{ err error }
	changeDoneMsg runResult
)

// noAdminRights is the outcome of a run that could not log in with sudo.
const noAdminRights = "No admin rights: nothing was changed."

// startChange opens the dialog that confirms applying or reverting the targets.
func (s settingsScreen) startChange(kind change) (settingsScreen, tea.Cmd) {
	queue := s.changeQueue(kind)
	if len(queue) == 0 && (kind == applyChange || len(s.unrecorded()) == 0) {
		s.notice = map[change]string{applyChange: "Nothing to apply.", revertChange: "Nothing to revert."}[kind]
		return s, nil
	}
	if kind == applyChange {
		s.dialog = s.applyDialog(queue)
	} else {
		s.dialog = s.revertDialog(queue)
	}
	return s, nil
}

// changeQueue is the targets that the change would affect, in list order.
// Revert leaves out settings without a record (see settings.Setting.NeedsRecordToRevert);
// turning off includes them.
func (s settingsScreen) changeQueue(kind change) []int {
	var queue []int
	for _, i := range s.targets() {
		state := s.statuses[i].State
		fits := (kind != applyChange) == (state == settings.Applied)
		if state == settings.NeedsFullDiskAccess && kind != applyChange {
			fits = s.recorded(i) // blumac changed it; the check works again once access is granted
		}
		if fits && state != settings.Checking && (kind != revertChange || !s.needsRecord(i)) {
			queue = append(queue, i)
		}
	}
	return queue
}

// needsRecord reports whether revert needs an undo record for setting i and has none.
func (s settingsScreen) needsRecord(i int) bool {
	return !s.recorded(i) && s.settings[i].NeedsRecordToRevert()
}

// recorded reports whether the undo journal has the state of setting i from before blumac changed it.
func (s settingsScreen) recorded(i int) bool {
	_, recorded := s.engine.Undo.Get(s.settings[i].ID)
	return recorded
}

// unrecorded is the applied targets that revert leaves out for lack of a record.
func (s settingsScreen) unrecorded() []int {
	var unrecorded []int
	for _, i := range s.changeQueue(turnOffChange) {
		if s.needsRecord(i) {
			unrecorded = append(unrecorded, i)
		}
	}
	return unrecorded
}

func (s settingsScreen) applyDialog(queue []int) *dialog {
	d := &dialog{kind: confirmApplyDialog, title: "Apply " + settingCount(len(queue)), queue: queue, body: s.titles(queue)}
	if note := s.adminNote(queue); note != "" {
		d.body = append(d.body, "", note)
	}
	if s.engine.DryRun {
		d.body = append(d.body, "", "Dry run: blumac checks these settings but changes nothing.")
		d.buttons = dialogButtons(button{label: "Check", key: "enter"}, button{label: "Cancel", key: "esc"})
		return d
	}
	d.body = append(d.body, "", "Save a backup of the current state first? With the file you can revert these "+
		"settings later, also after quitting blumac. Without it, revert remembers them only until you quit.")
	d.field, d.label = &textField{value: defaultBackupPath()}, "Backup file"
	d.buttons = dialogButtons(
		button{label: "Save and apply", key: "enter"},
		button{label: "Apply without backup", key: "n"},
		button{label: "Cancel", key: "esc"},
	)
	return d
}

// revertDialog confirms reverting the queue. Settings without a record are listed
// apart: only "Turn off anyway" changes them, after a warning.
func (s settingsScreen) revertDialog(queue []int) *dialog {
	unrecorded := s.unrecorded()
	d := &dialog{kind: confirmRevertDialog, title: "Revert " + settingCount(len(queue)), queue: queue, body: s.titles(queue)}
	switch {
	case len(queue) == 0:
		d.title, d.body = "Turn off "+settingCount(len(unrecorded)), s.titles(unrecorded)
	case len(unrecorded) > 0:
		d.body = append(d.body, "", "No backup, so Revert skips:")
		d.body = append(d.body, s.titles(unrecorded)...)
	}
	if len(unrecorded) > 0 {
		d.turnOff = s.changeQueue(turnOffChange)
		d.body = append(d.body, "", noticeStyle.Render("⚠ No backup:")+" Turn off anyway sets these to the macOS default, which can be less secure.")
	}
	if note := s.adminNote(append(slices.Clone(queue), unrecorded...)); note != "" {
		d.body = append(d.body, "", note)
	}
	var buttons []button
	if len(queue) > 0 {
		buttons = append(buttons, button{label: "Revert", key: "enter"})
	}
	if len(unrecorded) > 0 {
		buttons = append(buttons, button{label: "Turn off anyway", key: "f"})
	}
	if s.engine.DryRun {
		d.body = append(d.body, "", "Dry run: blumac checks these settings but changes nothing.")
	}
	d.buttons = dialogButtons(append(buttons, button{label: "Cancel", key: "esc"})...)
	return d
}

func (s settingsScreen) restoreDialog() *dialog {
	return &dialog{
		kind:  restoreDialog,
		title: "Restore from a backup",
		body: []string{"Load a backup file that blumac saved before applying. The settings in it that are " +
			"applied now get selected, so Revert brings back the state from the backup."},
		field:   &textField{value: "~/", editing: true},
		label:   "Backup file",
		buttons: dialogButtons(button{label: "Load", key: "enter"}, button{label: "Browse", key: browseKey}, button{label: "Cancel", key: "esc"}),
	}
}

// titles lists the settings of a dialog, at most maxListed of them.
func (s settingsScreen) titles(queue []int) []string {
	titles := make([]string, len(queue))
	for n, i := range queue {
		titles[n] = s.settings[i].Title
	}
	return listed(titles, maxListed)
}

func (s settingsScreen) adminNote(queue []int) string {
	if !s.needsAdmin(queue) || s.engine.DryRun {
		return ""
	}
	return "Some of these need admin rights: blumac asks for your password (or Touch ID) once."
}

func (s settingsScreen) needsAdmin(queue []int) bool {
	for _, i := range queue {
		if s.settings[i].RequiresAdmin || s.settings[i].Check.RequiresAdmin {
			return true
		}
	}
	return false
}

// bullet is one entry of a list in a dialog.
// bulletMark starts a list item in a dialog; wrapped lines line up under its text.
var bulletMark = "  " + cursorStyle.Render("•") + " "

// bullet is one list item; text from other programs (errors, file names) is made plain.
func bullet(text string) string {
	return bulletMark + pty.Plain(text)
}

func bullets(texts []string) []string {
	lines := make([]string, len(texts))
	for i, text := range texts {
		lines[i] = bullet(text)
	}
	return lines
}

func settingCount(count int) string {
	return countText(count, "setting")
}

// defaultBackupPath is a new file in the home folder, where macOS asks for no extra access.
func defaultBackupPath() string {
	return "~/blumac-backup-" + time.Now().Format("2006-01-02-150405") + ".json"
}

// expandHome replaces a leading "~" with the home folder.
func expandHome(path string) (string, error) {
	rest, ok := strings.CutPrefix(path, "~")
	if !ok {
		return path, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, rest), nil
}

// shortenHome writes a path inside the home folder with "~", as the path fields show it.
func shortenHome(path string) string {
	home, err := os.UserHomeDir()
	if err != nil {
		return path
	}
	if rest, ok := strings.CutPrefix(path, home+string(filepath.Separator)); ok {
		return "~/" + rest
	}
	return path
}

// beginRun starts the changes: first admin rights if needed, then the backup, then one setting after another.
func (s settingsScreen) beginRun(kind change, queue []int, backup string) (settingsScreen, tea.Cmd) {
	s.dialog = nil
	s.result = ""
	s.run = &run{change: kind, queue: queue, backup: backup}
	if s.engine.DryRun || !s.needsAdmin(queue) {
		return s.afterSudo()
	}
	ctx := s.session
	return s, s.owned(func() tea.Msg { return sudoCheckedMsg{active: privilege.Active(ctx)} })
}

// handleRunMsg moves a run on when one of its steps is done.
func (s settingsScreen) handleRunMsg(msg tea.Msg) (settingsScreen, tea.Cmd) {
	switch msg := msg.(type) {
	case sudoCheckedMsg:
		if msg.active {
			return s.afterSudo()
		}
		return s, s.authenticate()
	case loginStartedMsg:
		if msg.err != nil {
			return s.abortRun(noAdminRights + " " + msg.err.Error())
		}
		s.run.login = msg.login
		return s, s.listen()
	case loginEventMsg:
		return s.loginEvent(msg.event)
	case backupDoneMsg:
		if msg.err != nil {
			return s.abortRun("Backup failed, so nothing was changed: " + msg.err.Error())
		}
		return s.nextChange()
	case changeDoneMsg:
		s.run.results = append(s.run.results, runResult(msg))
		if msg.result.Status.State != settings.Checking {
			s.statuses[msg.index] = msg.result.Status
		}
		s.run.next++
		return s.nextChange()
	}
	return s, nil
}

// authenticate logs in with sudo in the admin helper, where macOS shows the Touch ID
// dialog or sudo asks for the password, while blumac keeps the screen.
func (s settingsScreen) authenticate() tea.Cmd {
	ctx := s.session
	return s.owned(func() tea.Msg {
		login, err := privilege.Authenticate(ctx)
		return loginStartedMsg{login: login, err: err}
	})
}

// listen waits for the next event of the login.
func (s settingsScreen) listen() tea.Cmd {
	events := s.run.login.Events
	return s.owned(func() tea.Msg { return loginEventMsg{event: <-events} })
}

// loginEvent asks for the password when sudo wants it, and goes on when the login ended.
func (s settingsScreen) loginEvent(event privilege.Event) (settingsScreen, tea.Cmd) {
	switch {
	case event.Done:
		s.run.login = nil
		if s.dialog != nil && s.dialog.kind == passwordDialog {
			s.dialog = nil // sudo gave up, e.g. after three wrong passwords
		}
		if event.Err != nil {
			return s.abortRun(noAdminRights)
		}
		return s.afterSudo()
	case event.Prompt:
		s.dialog = passwordPrompt("Some of these settings need admin rights.", event.Retry)
	}
	return s, s.listen()
}

// answerPassword types the password into sudo's prompt; esc cancels the login, which then ends.
func (s settingsScreen) answerPassword(key string) (screen, tea.Cmd) {
	password := s.dialog.field.value
	s.dialog = nil
	if s.run != nil && s.run.login != nil {
		answerPrompt(s.run.login, password, key)
	}
	return s, nil
}

// afterSudo keeps the sudo session alive for the rest of blumac, then gets Full Disk Access if needed.
func (s settingsScreen) afterSudo() (settingsScreen, tea.Cmd) {
	if !s.engine.DryRun && s.needsAdmin(s.run.queue) && !s.permissions.keepingAlive {
		s.permissions.keepingAlive = true
		go privilege.KeepAlive(s.session)
	}
	if !s.engine.DryRun && s.needsFullDiskAccess(s.run.queue) {
		return s.requestAccess()
	}
	return s.startChanges()
}

// startChanges saves the backup if one was asked for, then changes one setting after another.
func (s settingsScreen) startChanges() (settingsScreen, tea.Cmd) {
	if s.run.backup == "" {
		return s.nextChange()
	}
	return s, s.saveBackup()
}

// saveBackup records the current state of the queued settings and writes it to the backup file.
func (s settingsScreen) saveBackup() tea.Cmd {
	engine, ctx, path := s.engine, s.session, s.run.backup
	targets := make([]settings.Setting, len(s.run.queue))
	for n, i := range s.run.queue {
		targets[n] = s.settings[i]
	}
	return s.owned(func() tea.Msg {
		file, err := expandHome(path)
		if err == nil {
			err = engine.Backup(ctx, targets).ExportFile(file)
		}
		return backupDoneMsg{err: err}
	})
}

// nextChange changes the next setting, or reports the outcome when all are done.
func (s settingsScreen) nextChange() (settingsScreen, tea.Cmd) {
	if s.run.next >= len(s.run.queue) {
		return s.finishRun()
	}
	index := s.run.queue[s.run.next]
	engine, ctx, setting, kind := s.engine, s.session, s.settings[index], s.run.change
	return s, s.owned(func() tea.Msg {
		if kind == checkChange {
			return changeDoneMsg{index: index, result: settings.Result{Status: engine.Check(ctx, setting)}}
		}
		change := engine.Apply
		switch kind {
		case revertChange:
			change = engine.Revert
		case turnOffChange:
			change = engine.RevertToDefault
		}
		result, err := change(ctx, setting)
		return changeDoneMsg{index: index, result: result, err: err}
	})
}

func (s settingsScreen) abortRun(reason string) (settingsScreen, tea.Cmd) {
	s.run = nil
	s.notice = reason
	return s, nil
}

// finishRun reports the outcome in one line above the footer; failures also open
// a dialog, because their errors need the room.
func (s settingsScreen) finishRun() (settingsScreen, tea.Cmd) {
	if s.run.change == checkChange {
		s.result = appliedStyle.Bold(true).Render("✓ Checked " + settingCount(len(s.run.results)))
		s.run = nil
		return s, nil
	}
	counts := map[settings.Outcome]int{}
	var failed, unverified []string
	for _, r := range s.run.results {
		title := s.settings[r.index].Title
		switch {
		case r.err != nil:
			failed = append(failed, title+": "+errorText(r.err))
		case r.result.Outcome == settings.Unverified:
			unverified = append(unverified, title)
		}
		if r.err == nil {
			counts[r.result.Outcome]++
		}
	}
	s.result = s.outcomeLine(counts, len(unverified), len(failed))
	s.resultFailed = len(failed) > 0
	if len(failed) > 0 {
		s.dialog = failureDialog(failed, unverified)
	}
	s.run = nil
	return s, nil
}

// outcomeLine is e.g. "✓ Applied 5 · already set 1 · backup saved to ~/blumac-backup-….json".
func (s settingsScreen) outcomeLine(counts map[settings.Outcome]int, unverified, failed int) string {
	verb := map[change]string{applyChange: "Applied", revertChange: "Reverted", turnOffChange: "Turned off"}[s.run.change]
	parts := []string{appliedStyle.Bold(true).Render("✓ " + verb + " " + strconv.Itoa(counts[settings.Changed]))}
	if s.engine.DryRun {
		parts = []string{messageStyle.Render("Dry run: would change " + strconv.Itoa(counts[settings.WouldChange]))}
	}
	if counts[settings.Unchanged] > 0 {
		parts = append(parts, messageStyle.Render("already set "+strconv.Itoa(counts[settings.Unchanged])))
	}
	if unverified > 0 {
		parts = append(parts, noticeStyle.Bold(true).Render(strconv.Itoa(unverified)+" not confirmed yet, may need a restart or new login"))
	}
	if failed > 0 {
		parts = append(parts, notAppliedStyle.Bold(true).Render("✗ "+strconv.Itoa(failed)+" failed"))
	}
	if note := s.backupNote(); note != "" {
		parts = append(parts, messageStyle.Render(note))
	}
	return strings.Join(parts, dotSeparator)
}

func (s settingsScreen) backupNote() string {
	switch {
	case s.engine.DryRun || s.run.change != applyChange:
		return ""
	case s.run.backup != "":
		return "backup saved to " + s.run.backup
	}
	return "no backup file: revert remembers these until you quit"
}

// failureDialog lists what failed and why, and what is not confirmed yet.
func failureDialog(failed, unverified []string) *dialog {
	d := &dialog{kind: summaryDialog, title: "Some changes failed", buttons: dialogButtons(button{label: "OK", key: "enter"})}
	d.body = append(d.body, bullets(failed)...)
	if len(unverified) > 0 {
		d.body = append(d.body, "", noticeStyle.Render("Not confirmed yet")+" (may need a restart or a new login)")
		d.body = append(d.body, bullets(unverified)...)
	}
	return d
}

// errorText explains an error in one line, without the setting ID prefix of the engine.
func errorText(err error) string {
	for _, known := range []error{settings.ErrNeedsAdmin, settings.ErrNeedsFullDiskAccess, settings.ErrUnsupported, settings.ErrStillApplied, settings.ErrNoRecord} {
		if errors.Is(err, known) {
			return known.Error()
		}
	}
	text := err.Error()
	if _, rest, ok := strings.Cut(text, ": "); ok {
		text = rest
	}
	return strings.ReplaceAll(strings.TrimSpace(text), "\n", " ")
}

// restoreBackup loads a backup into the undo journal and selects its applied settings for reverting.
func (s settingsScreen) restoreBackup(path string) settingsScreen {
	file, err := expandHome(strings.TrimSpace(path))
	var journal *undo.Journal
	if err == nil {
		journal, err = undo.ImportFile(file)
	}
	if err != nil {
		s.notice = "Could not load the backup: " + err.Error()
		return s
	}
	s.engine.Undo.Merge(journal)
	selected := map[string]bool{}
	for i, setting := range s.settings {
		state := s.statuses[i].State
		if _, ok := journal.Get(setting.ID); ok && (state == settings.Applied || state == settings.NeedsFullDiskAccess) {
			selected[setting.ID] = true
		}
	}
	s.dialog = nil
	s.selection = selection{preset: presetCustom, custom: selected}
	s.notice = "Loaded " + settingCount(len(journal.Entries())) + " from the backup; " +
		strconv.Itoa(len(selected)) + " applied now and selected. Press r to revert them."
	return s
}
