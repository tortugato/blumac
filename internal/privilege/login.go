package privilege

import "context"

// Login is sudo logging in inside the helper. Events reports sudo's password prompts
// and then how the login ended; it is closed after the Done event.
type Login struct {
	Events <-chan Event
	helper *helper
}

// Authenticate starts the helper if needed and runs sudo -v there: macOS shows the
// Touch ID dialog, or sudo asks for the password (an Event with Prompt; answer with Answer).
// The helper ends with ctx.
func Authenticate(ctx context.Context) (*Login, error) {
	h, err := ensureHelper(ctx)
	if err != nil {
		return nil, err
	}
	events := make(chan Event, 4)
	go h.login(ctx, events)
	return &Login{Events: events, helper: h}, nil
}

// login runs sudo -v and passes its prompts on until it ends.
func (h *helper) login(ctx context.Context, events chan<- Event) {
	defer close(events)
	h.dropStalePrompts()
	done := make(chan error, 1)
	go func() { done <- h.ask(ctx, request{Op: opLogin}) }()
	for {
		select {
		case event := <-h.prompts:
			events <- event
		case err := <-done:
			events <- Event{Done: true, Err: err}
			return
		}
	}
}

// dropStalePrompts discards prompts seen while no login ran, so a dialog only opens
// when this login's sudo asks.
func (h *helper) dropStalePrompts() {
	for {
		select {
		case <-h.prompts:
		default:
			return
		}
	}
}

// Answer types the password into sudo's prompt.
func (login *Login) Answer(password string) error {
	return TypePassword(login.helper.master, password)
}

// Stop cancels the login: the helper ends, and the next login starts a new one.
func (login *Login) Stop() {
	login.helper.stop()
}

// Output is what an admin command printed and how it ended.
type Output struct {
	Stdout string
	Stderr string
	Err    error
}

// Run runs argv as root with the helper's login, never prompting. ok is false when no
// helper runs; then the caller falls back to sudo -n in blumac's own terminal.
func Run(ctx context.Context, argv []string) (output Output, ok bool) {
	h := current()
	if h == nil {
		return Output{}, false
	}
	r, err := h.do(ctx, request{Op: opRun, Argv: argv})
	if err == nil {
		err = r.err()
	}
	return Output{Stdout: r.Stdout, Stderr: r.Stderr, Err: err}, true
}
