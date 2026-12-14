package tui

import (
	tea "charm.land/bubbletea/v2"

	"github.com/tortugato/blumac/internal/apps"
)

// Messages of Get Homebrew, in the order they arrive.
type (
	installerMsg struct {
		script string
		err    error
	}
	homebrewInstalledMsg struct{ err error }
	analyticsOffMsg      struct{ err error }
)

// homebrewDialog explains what Get Homebrew runs before it runs it.
func (s appsScreen) homebrewDialog() *dialog {
	d := &dialog{kind: getHomebrewDialog, title: "Get Homebrew", body: []string{
		"Homebrew is the package manager that blumac installs apps with.",
		"",
		"blumac downloads Homebrew's official installer (github.com/Homebrew/install at commit " + apps.InstallerCommit[:7] +
			", checked against its SHA-256) and runs it here in the terminal. The installer says what it will do and asks " +
			"for your password and for Return before it starts. Afterwards blumac turns Homebrew's analytics off.",
	}}
	label := "Install Homebrew"
	if s.dryRun {
		label = "OK"
		d.body = append(d.body, "", "Dry run: blumac does not install Homebrew.")
	}
	d.buttons = dialogButtons(button{label: label, key: "enter"}, button{label: "Cancel", key: "esc"})
	return d
}

// beginHomebrew downloads the installer; a dry run stops here.
func (s appsScreen) beginHomebrew() (appsScreen, tea.Cmd) {
	s.dialog = nil
	if s.dryRun {
		s.notice = "Dry run: Homebrew was not installed."
		return s, nil
	}
	s.result = ""
	if err := s.withoutAccess(); err != nil {
		return s, nil
	}
	s.run = &appRun{action: getHomebrew, step: "Downloading the Homebrew installer…"}
	ctx := s.session
	return s, ownedBy(appsTitle, func() tea.Msg {
		script, err := apps.DownloadInstaller(ctx)
		return installerMsg{script: script, err: err}
	})
}

// handleHomebrewMsg moves Get Homebrew on: run the installer in the terminal,
// then turn analytics off and check the apps.
func (s appsScreen) handleHomebrewMsg(msg tea.Msg) (appsScreen, tea.Cmd) {
	switch msg := msg.(type) {
	case installerMsg:
		if msg.err != nil {
			return s.homebrewFailed("Could not get the Homebrew installer: " + msg.err.Error())
		}
		done := func(err error) tea.Msg { return ownedMsg{owner: appsTitle, msg: homebrewInstalledMsg{err: err}} }
		return s, tea.ExecProcess(apps.InstallerCommand(msg.script), done)
	case homebrewInstalledMsg:
		brew, ok := apps.FindBrew()
		if !ok {
			return s.homebrewFailed("Homebrew was not installed.")
		}
		s.brew, s.hasBrew = brew, true
		s.statuses = make([]apps.Status, len(s.apps)) // checking again
		s.run.step = "Turning Homebrew's analytics off…"
		ctx := s.session
		return s, ownedBy(appsTitle, func() tea.Msg { return analyticsOffMsg{err: brew.AnalyticsOff(ctx)} })
	case analyticsOffMsg:
		s.run, s.resultFailed = nil, false
		s.result = appliedStyle.Bold(true).Render("✓ Homebrew installed") + dotSeparator + messageStyle.Render("analytics off")
		if msg.err != nil {
			s.result = appliedStyle.Bold(true).Render("✓ Homebrew installed") + dotSeparator +
				noticeStyle.Bold(true).Render("analytics could not be turned off: "+msg.err.Error())
		}
		return s, s.refresh()
	}
	return s, nil
}

func (s appsScreen) homebrewFailed(reason string) (appsScreen, tea.Cmd) {
	s.run = nil
	s.result, s.resultFailed = notAppliedStyle.Bold(true).Render("✗ "+reason), true
	return s, nil
}

// withoutAccess removes the Full Disk Access that blumac asked for before Homebrew runs
// code from the internet; if that fails, nothing runs.
func (s *appsScreen) withoutAccess() error {
	err := s.permissions.releaseAccess(s.session)
	if err != nil {
		s.notice = "Turn off Full Disk Access for your terminal in System Settings first: blumac could not (" + err.Error() + ")."
	}
	return err
}
