package tui

import (
	"context"
	"errors"
	"fmt"
	"io"

	tea "charm.land/bubbletea/v2"

	"github.com/tortugato/blumac/internal/fulldisk"
	"github.com/tortugato/blumac/internal/privilege"
)

// permissions are shared by all tabs for the whole blumac session.
type permissions struct {
	keepingAlive bool               // the sudo login is kept alive
	access       *fulldisk.Terminal // terminal that blumac asked Full Disk Access for, or nil
}

// newPermissions starts with the access that an earlier blumac asked for and could not
// take away (e.g. it was killed), so that this one removes it.
func newPermissions() *permissions {
	p := &permissions{}
	if terminal, ok := fulldisk.Remembered(); ok {
		p.access = &terminal
	}
	return p
}

// askAccess notes that blumac asks for Full Disk Access: from now on, any access the
// terminal gets is blumac's to remove, also if the user turns it on after cancelling.
func (p *permissions) askAccess(terminal fulldisk.Terminal) {
	p.access = &terminal
	_ = terminal.Remember() // an unknown terminal cannot be noted; blumac still tries at quit
}

// releaseAccess removes the Full Disk Access that blumac asked for: when blumac quits,
// and before Homebrew runs, so that no installer script gets it. The sudo login ends
// with the admin helper.
func (p *permissions) releaseAccess(ctx context.Context) error {
	if p.access == nil {
		return nil
	}
	if err := p.access.Release(ctx); err != nil {
		return err
	}
	p.access = nil
	return nil
}

// releaseOnQuit removes the access when blumac quits; if that fails, it says what to do.
func (p *permissions) releaseOnQuit(out io.Writer) {
	switch err := p.releaseAccess(context.Background()); {
	case errors.Is(err, fulldisk.ErrUnknownTerminal):
		_, _ = fmt.Fprintln(out, "blumac: turn off Full Disk Access for your terminal in System Settings › Privacy & Security.")
	case err != nil:
		_, _ = fmt.Fprintln(out, "blumac: could not remove Full Disk Access, turn it off in System Settings › Privacy & Security:", err)
	}
}

// permissionsCheckedMsg says which permissions blumac has at the start.
type permissionsCheckedMsg struct{ admin, access bool }

// checkPermissions finds out at the start whether checks lack a permission.
func (s settingsScreen) checkPermissions() tea.Cmd {
	ctx := s.session
	return s.owned(func() tea.Msg {
		return permissionsCheckedMsg{admin: privilege.Active(ctx), access: fulldisk.Granted()}
	})
}

// permissionsChecked asks for the missing permissions that checks need, unless the
// user is busy with something else already.
func (s settingsScreen) permissionsChecked(msg permissionsCheckedMsg) (screen, tea.Cmd) {
	admin, access := s.lacking(msg)
	if len(admin)+len(access) == 0 || s.dialog != nil || s.run != nil || s.engine.DryRun {
		return s, nil
	}
	s.dialog = permissionsDialog(len(admin), len(access), fulldisk.CurrentTerminal().Name())
	s.dialog.queue = append(admin, access...)
	return s, nil
}

// lacking lists the settings whose check needs admin rights or Full Disk Access that blumac lacks.
func (s settingsScreen) lacking(msg permissionsCheckedMsg) (admin, access []int) {
	for i, setting := range s.settings {
		if !setting.MacOS.Supports(s.engine.Checker.MacOS) {
			continue
		}
		switch {
		case setting.Check.RequiresAdmin && !msg.admin:
			admin = append(admin, i)
		case setting.RequiresFullDiskAccess && !msg.access:
			access = append(access, i)
		}
	}
	return admin, access
}

func permissionsDialog(admin, access int, terminal string) *dialog {
	d := &dialog{kind: permissionsDialogKind, title: "Permissions for checks",
		body: []string{"Some checks can only read their setting with:"}}
	if admin > 0 {
		d.body = append(d.body, bullet("Admin rights, for "+countText(admin, "check")))
	}
	if access > 0 {
		d.body = append(d.body, bullet("Full Disk Access for "+terminal+", for "+countText(access, "check")))
	}
	d.body = append(d.body, "", "blumac removes them again when you quit. If you skip, blumac asks again when you change one of these settings.")
	d.buttons = dialogButtons(button{label: "Grant", key: "enter"}, button{label: "Skip", key: "esc"})
	return d
}

// permissionsDialogAction checks the settings again after getting the permissions: a run
// that changes nothing, but asks for admin rights and Full Disk Access like any other.
func (s settingsScreen) permissionsDialogAction(key string) (screen, tea.Cmd) {
	switch key {
	case "enter":
		return s.beginRun(checkChange, s.dialog.queue, "")
	case "esc":
		s.dialog = nil
	}
	return s, nil
}
