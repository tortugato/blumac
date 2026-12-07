package tui

import (
	"strconv"

	tea "charm.land/bubbletea/v2"
)

// maxLeftoversListed is how many leftover paths the dialog lists before "and N more".
const maxLeftoversListed = 12

// startAction opens the dialog that confirms installing or removing the targets.
func (s appsScreen) startAction(action appAction) (appsScreen, tea.Cmd) {
	queue := s.actionQueue(action)
	switch {
	case len(queue) == 0:
		s.notice = map[appAction]string{installApps: "Nothing to install.", uninstallApps: "Nothing to uninstall."}[action]
	case !s.hasBrew:
		s.notice = "blumac installs apps with Homebrew: Get Homebrew (h) first."
	default:
		s.dialog = s.actionDialog(action, queue)
	}
	return s, nil
}

// actionDialog lists the apps and says what installing or removing them does.
func (s appsScreen) actionDialog(action appAction, queue []int) *dialog {
	verb := map[appAction]string{installApps: "Install", uninstallApps: "Uninstall"}[action]
	d := &dialog{kind: confirmInstallDialog, title: verb + " " + countText(len(queue), "app"), queue: queue, body: s.appNames(queue)}
	if action == installApps {
		d.body = append(d.body, "", "blumac updates Homebrew's package lists, then installs one app after another. "+
			"Homebrew downloads each app from its maker, checking it against the package's checksum where there is one.")
	} else {
		d.kind = confirmUninstallDialog
		d.body = append(d.body, "", "brew uninstall --zap also removes the settings and data that Homebrew lists for each app. "+
			"Then blumac looks for other leftovers in ~/Library and shows them before it moves anything to the Trash.")
	}
	if s.needsAdmin(action, queue) && !s.dryRun {
		d.body = append(d.body, "", "Some of these need admin rights: blumac installs them together first, and macOS asks once "+
			"for Touch ID or your password.")
	}
	if s.dryRun {
		verb = "Check"
		d.body = append(d.body, "", "Dry run: blumac shows what it would do but changes nothing.")
	}
	d.buttons = dialogButtons(button{label: verb, key: "enter"}, button{label: "Cancel", key: "esc"})
	return d
}

// appNames lists the apps of a dialog, at most maxListed of them.
func (s appsScreen) appNames(queue []int) []string {
	names := make([]string, len(queue))
	for n, i := range queue {
		names[n] = s.apps[i].Name
	}
	return listed(names, maxListed)
}

// listed turns texts into bullets, at most limit of them and then "and N more".
func listed(texts []string, limit int) []string {
	if len(texts) <= limit {
		return bullets(texts)
	}
	return append(bullets(texts[:limit]), "    and "+strconv.Itoa(len(texts)-limit)+" more")
}

// leftoversDialog asks before files that removed apps left in ~/Library go to the Trash.
func (s appsScreen) leftoversDialog() *dialog {
	paths := make([]string, len(s.run.leftovers))
	for i, path := range s.run.leftovers {
		paths[i] = shortenHome(path)
	}
	d := &dialog{kind: leftoversDialog, title: "Move " + countText(len(paths), "leftover") + " to the Trash?"}
	d.body = append([]string{"These files and folders in ~/Library still belong to the removed apps: their names " +
		"match an app's bundle ID or name. Check the list; from the Trash you can put them back.", ""},
		listed(paths, maxLeftoversListed)...)
	d.buttons = dialogButtons(button{label: "Move to Trash", key: "enter"}, button{label: "Keep", key: "esc"})
	if s.dryRun {
		d.title = "Leftovers found"
		d.body = append(d.body, "", "Dry run: after uninstalling, blumac would offer to move these to the Trash; "+
			"brew's --zap removes some of them itself.")
		d.buttons = dialogButtons(button{label: "OK", key: "enter"})
	}
	return d
}

// appsFailureDialog lists what failed and why.
func appsFailureDialog(run *appRun) *dialog {
	d := &dialog{kind: summaryDialog, title: "Some steps failed", buttons: dialogButtons(button{label: "OK", key: "enter"})}
	if run.updateError != "" {
		d.title = "Homebrew could not update"
		d.body = append(d.body, "brew update failed, so blumac used the package lists Homebrew had: "+run.updateError)
	}
	if len(run.failed) > 0 {
		d.title = "Some apps failed"
		d.body = append(paragraph(d.body), bullets(run.failed)...)
	}
	if len(run.trashFailed) > 0 {
		d.body = append(paragraph(d.body), "Some leftovers could not be moved to the Trash. Files of sandboxed apps need "+
			"Full Disk Access for your terminal (System Settings → Privacy & Security).")
		d.body = append(d.body, listed(run.trashFailed, maxLeftoversListed)...)
	}
	return d
}

// paragraph adds a blank line to non-empty dialog text, before the next paragraph starts.
func paragraph(body []string) []string {
	if len(body) == 0 {
		return body
	}
	return append(body, "")
}

// passwordPrompt asks for the admin password when sudo wants it and Touch ID was not used.
func passwordPrompt(retry bool) *dialog {
	d := &dialog{kind: passwordDialog, title: "Admin password", body: []string{
		"Homebrew needs admin rights for this step. Enter the password of your Mac account; " +
			"blumac passes it straight to sudo and does not keep it.",
	}}
	if retry {
		d.body = append(d.body, "", notAppliedStyle.Render("Wrong password, try again."))
	}
	d.field, d.label = &textField{editing: true, masked: true}, "Password"
	d.buttons = dialogButtons(button{label: "OK", key: "enter"}, button{label: "Cancel", key: "esc"})
	return d
}

// dialogInput passes typed or pasted text to the password field.
func (s appsScreen) dialogInput(msg tea.Msg) appsScreen {
	if s.dialog != nil && s.dialog.field != nil && s.dialog.field.editing {
		s.dialog = s.dialog.withField(s.dialog.field.update(msg))
	}
	return s
}

// dialogKey handles a key while a dialog is open.
func (s appsScreen) dialogKey(key string) (appsScreen, tea.Cmd) {
	d := s.dialog
	switch {
	case d.kind == passwordDialog && (key == "enter" || key == "esc"):
		return s.answerPassword(key)
	case d.kind == leftoversDialog && key == "enter" && !s.dryRun:
		return s.moveLeftovers()
	case d.kind == leftoversDialog && (key == "enter" || key == "esc"):
		return s.finishRun()
	case d.kind == confirmInstallDialog && key == "enter":
		return s.beginRun(installApps, d.queue)
	case d.kind == confirmUninstallDialog && key == "enter":
		return s.beginRun(uninstallApps, d.queue)
	case d.kind == getHomebrewDialog && key == "enter":
		return s.beginHomebrew()
	case key == "esc" || (d.kind == summaryDialog && key == "enter"):
		s.dialog = nil
	}
	return s, nil
}

// dialogClick handles a click on a dialog button (x, y relative to the tab content).
func (s appsScreen) dialogClick(click tea.Mouse) (appsScreen, tea.Cmd) {
	if click.Button != tea.MouseLeft {
		return s, nil
	}
	if key := s.dialog.buttonAt(click.X, click.Y-contentTop, s.width); key != "" {
		return s.dialogKey(key)
	}
	return s, nil
}
