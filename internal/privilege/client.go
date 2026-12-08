package privilege

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"sync"
	"syscall"
	"time"

	"golang.org/x/sys/unix"

	"github.com/tortugato/blumac/internal/pty"
)

// helperEnvironment is all the helper gets; the commands it runs set their own with env -i.
var helperEnvironment = []string{"PATH=/usr/bin:/bin:/usr/sbin:/sbin", "LC_ALL=C", "TERM=dumb"}

// helper is blumac's side of the admin helper process. The helper leads its own session
// on a pseudo-terminal, so sudo's login (tied to that terminal and session) holds for every
// command it runs. Requests go over a private socket pair, never through the terminal.
type helper struct {
	cmd     *exec.Cmd
	master  *os.File // the pseudo-terminal, where sudo asks
	conn    *os.File // blumac's end of the socket pair
	encoder *json.Encoder
	decoder *json.Decoder
	lock    sync.Mutex // one request at a time
	prompts chan Event // sudo's prompts on the terminal
}

// running is the helper of this blumac, or nil.
var running struct {
	sync.Mutex
	helper *helper
}

func current() *helper {
	running.Lock()
	defer running.Unlock()
	return running.helper
}

// ensureHelper starts the helper, unless it runs already. It ends with ctx.
func ensureHelper(ctx context.Context) (*helper, error) {
	running.Lock()
	defer running.Unlock()
	if running.helper == nil {
		h, err := startHelper(ctx)
		if err != nil {
			return nil, err
		}
		running.helper = h
	}
	return running.helper, nil
}

// startHelper runs blumac itself as the helper, in a new pseudo-terminal it leads.
func startHelper(ctx context.Context) (*helper, error) {
	executable, err := os.Executable()
	if err != nil {
		return nil, err
	}
	master, terminal, err := pty.Open()
	if err != nil {
		return nil, err
	}
	defer func() { _ = terminal.Close() }() // the helper keeps its own copy
	local, remote, err := socketPair()
	if err != nil {
		_ = master.Close()
		return nil, err
	}
	defer func() { _ = remote.Close() }()
	cmd := exec.CommandContext(ctx, executable, HelperArg) // #nosec G204 -- blumac's own binary
	cmd.Env = helperEnvironment
	cmd.Stdin, cmd.Stdout, cmd.Stderr = terminal, terminal, terminal
	cmd.ExtraFiles = []*os.File{remote} // helperFD in the helper
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true, Ctty: 0}
	if err := cmd.Start(); err != nil {
		_, _ = master.Close(), local.Close()
		return nil, err
	}
	h := &helper{cmd: cmd, master: master, conn: local, encoder: json.NewEncoder(local),
		decoder: json.NewDecoder(local), prompts: make(chan Event, 4)}
	go h.watchTerminal()
	go h.wait()
	return h, nil
}

// socketPair is a connected pair of sockets that no child inherits unless passed on.
func socketPair() (*os.File, *os.File, error) {
	syscall.ForkLock.RLock() // no fork between creating the sockets and marking them
	defer syscall.ForkLock.RUnlock()
	fds, err := unix.Socketpair(unix.AF_UNIX, unix.SOCK_STREAM, 0)
	if err != nil {
		return nil, nil, err
	}
	unix.CloseOnExec(fds[0])
	unix.CloseOnExec(fds[1])
	return os.NewFile(uintptr(fds[0]), "blumac"), os.NewFile(uintptr(fds[1]), "helper"), nil
}

// watchTerminal passes sudo's prompts on; it ends when the terminal closes.
func (h *helper) watchTerminal() {
	var reader OutputReader
	buffer := make([]byte, 4096)
	for {
		n, err := h.master.Read(buffer)
		for _, event := range reader.Add(string(buffer[:n])) {
			if event.Prompt {
				select {
				case h.prompts <- event:
				default: // nobody logs in: sudo -n never asks
				}
			}
		}
		if err != nil {
			return
		}
	}
}

// wait forgets the helper when it ends, so the next login starts a new one.
func (h *helper) wait() {
	_ = h.cmd.Wait()
	h.close()
}

// stop ends the helper; closing its terminal also ends a sudo still asking there.
func (h *helper) stop() {
	_ = h.cmd.Process.Kill()
	h.close()
}

func (h *helper) close() {
	running.Lock()
	if running.helper == h {
		running.helper = nil
	}
	running.Unlock()
	_, _ = h.master.Close(), h.conn.Close()
}

// do sends a request and waits for the reply, or until ctx is done. The helper gets ctx's
// deadline, so a request that is given up on still ends and keeps the replies in order.
func (h *helper) do(ctx context.Context, req request) (reply, error) {
	if deadline, ok := ctx.Deadline(); ok {
		req.Timeout = max(time.Until(deadline), time.Nanosecond) // never 0, which means no timeout
	}
	type result struct {
		reply reply
		err   error
	}
	done := make(chan result, 1)
	go func() {
		h.lock.Lock()
		defer h.lock.Unlock()
		var r result
		if r.err = h.encoder.Encode(req); r.err == nil {
			r.err = h.decoder.Decode(&r.reply)
		}
		done <- r
	}()
	select {
	case r := <-done:
		return r.reply, r.err
	case <-ctx.Done():
		return reply{}, ctx.Err()
	}
}

// ask sends a request and returns why it failed, or nil.
func (h *helper) ask(ctx context.Context, req request) error {
	r, err := h.do(ctx, req)
	if err != nil {
		return err
	}
	return r.err()
}
