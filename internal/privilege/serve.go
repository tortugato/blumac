package privilege

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"syscall"
)

// ServeHelper is the helper process: it runs blumac's sudo commands one after another
// until blumac closes the connection, and returns the exit code. Its controlling terminal
// is blumac's pseudo-terminal, where sudo keeps the login.
func ServeHelper() int {
	syscall.CloseOnExec(helperFD) // sudo and the root commands never inherit the socket to blumac
	conn := os.NewFile(helperFD, "blumac")
	decoder, encoder := json.NewDecoder(conn), json.NewEncoder(conn)
	for {
		var req request
		if err := decoder.Decode(&req); err != nil {
			return 0 // blumac quit
		}
		if err := encoder.Encode(serve(req)); err != nil {
			return 1
		}
	}
}

// serve runs one request with sudo.
func serve(req request) reply {
	ctx := context.Background()
	if req.Timeout != 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, req.Timeout)
		defer cancel()
	}
	switch req.Op {
	case opLogin:
		return runSudo(ctx, true, "-v")
	case opRefresh:
		return runSudo(ctx, false, "-n", "-v")
	case opRun:
		return runSudo(ctx, false, append([]string{"-n", "--"}, req.Argv...)...)
	}
	return reply{Error: "unknown request " + req.Op}
}

// runSudo runs sudo with args: on the terminal to log in, else with empty stdin and its
// output captured.
func runSudo(ctx context.Context, onTerminal bool, args ...string) reply {
	cmd := exec.CommandContext(ctx, sudoPath, args...) // #nosec G204 -- argv comes from blumac over a private socket
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if onTerminal {
		cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	}
	err := cmd.Run()
	r := reply{Stdout: stdout.String(), Stderr: stderr.String()}
	var exitErr *exec.ExitError
	switch {
	case errors.As(err, &exitErr):
		r.Exit = exitErr.ExitCode()
	case err != nil:
		r.Error = err.Error()
	}
	return r
}
