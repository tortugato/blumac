package apps

import (
	"context"
	"os"
	"os/exec"
	"syscall"
	"time"

	"github.com/tortugato/blumac/internal/privilege"
	"github.com/tortugato/blumac/internal/pty"
	"github.com/tortugato/blumac/internal/shell"
)

// exitGrace is how long output is still read after brew exits.
const exitGrace = 500 * time.Millisecond

// Session is brew running in a pseudo-terminal that blumac owns. sudo sees a terminal
// there, so it asks for Touch ID (the system dialog) or the password, while blumac keeps
// the screen. Events reports what happens; it is closed after the Done event.
type Session struct {
	Events <-chan SessionEvent
	master *os.File
	cmd    *exec.Cmd
}

// SessionEvent is one thing that happened in a session: brew's current line, sudo's
// prompt (answer with Answer), or the end. brew passes no SUDO_PROMPT through, so sudo
// asks with its usual prompt.
type SessionEvent = privilege.Event

// Start runs brew with args in a new pseudo-terminal. Unlike Run, sudo may ask: brew
// clears any cached sudo login before steps that need admin rights, so it always asks.
func (brew Brew) Start(ctx context.Context, args ...string) (*Session, error) {
	master, terminal, err := pty.Open()
	if err != nil {
		return nil, err
	}
	defer func() { _ = terminal.Close() }()             // the child keeps its own copy
	cmd := exec.CommandContext(ctx, brew.path, args...) // #nosec G204 -- args come from the embedded catalog
	cmd.Env = append(brew.environment(), "TERM=dumb")
	cmd.Stdin, cmd.Stdout, cmd.Stderr = terminal, terminal, terminal
	// A new session with the pseudo-terminal as its controlling terminal, where sudo asks.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true, Ctty: 0}
	if err := cmd.Start(); err != nil {
		_ = master.Close()
		return nil, err
	}
	events := make(chan SessionEvent, 16)
	session := &Session{Events: events, master: master, cmd: cmd}
	go session.watch(events)
	return session, nil
}

// Answer types the password into sudo's prompt.
func (session *Session) Answer(password string) error {
	return privilege.TypePassword(session.master, password)
}

// Stop ends brew, e.g. when the user cancels the password prompt.
func (session *Session) Stop() {
	_ = session.cmd.Process.Kill()
}

// watch reports progress and sudo's prompts while brew runs, then how it ended. Output
// is read for a short grace period after brew exits; then the terminal is closed, in
// case a process brew started still holds it open.
func (session *Session) watch(events chan<- SessionEvent) {
	defer close(events)
	chunks := session.readChunks()
	exited := make(chan error, 1)
	go func() { exited <- session.cmd.Wait() }()
	var reader privilege.OutputReader
	var waitErr error
	var grace <-chan time.Time
	for chunks != nil {
		select {
		case text, ok := <-chunks:
			if !ok {
				chunks = nil
				continue
			}
			for _, event := range reader.Add(text) {
				events <- event
			}
		case waitErr = <-exited:
			exited, grace = nil, time.After(exitGrace)
		case <-grace:
			grace = nil
			_ = session.master.Close() // ends readChunks
		}
	}
	if exited != nil {
		waitErr = <-exited
	}
	_ = session.master.Close()
	events <- SessionEvent{Done: true, Err: commandError(shell.Result{Stderr: reader.Output(), Err: waitErr})}
}

// readChunks reads the terminal until it is closed or no process holds it any more.
func (session *Session) readChunks() <-chan string {
	chunks := make(chan string)
	go func() {
		defer close(chunks)
		buffer := make([]byte, 4096)
		for {
			n, err := session.master.Read(buffer)
			if n > 0 {
				chunks <- string(buffer[:n])
			}
			if err != nil {
				return
			}
		}
	}()
	return chunks
}
