package privilege

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// testSudoVariable tells the test binary, started as the helper, where the stand-in sudo is.
const testSudoVariable = "BLUMAC_TEST_SUDO"

// The test binary is also the helper: startHelper runs os.Executable with HelperArg.
func TestMain(m *testing.M) {
	if len(os.Args) == 2 && os.Args[1] == HelperArg {
		sudoPath = os.Getenv(testSudoVariable)
		os.Exit(ServeHelper())
	}
	os.Exit(m.Run())
}

// fakeSudo asks like sudo -v until the password is "secret" (three tries) and then
// remembers the login in a file next to it; sudo -n works only after that.
const fakeSudo = `#!/bin/sh
login="$(dirname "$0")/login"
if [ "$1" = -v ]; then
	for try in 1 2 3; do
		printf 'Password:'; read -r password
		if [ "$password" = secret ]; then touch "$login"; exit 0; fi
		echo "Sorry, try again."
	done
	exit 1
fi
[ "$1" = -n ] && [ -e "$login" ] || exit 1
[ "$2" = -v ] && exit 0
shift 2
exec "$@"
`

// useFakeSudo puts the stand-in in place for blumac and for the helper.
func useFakeSudo(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sudo")
	if err := os.WriteFile(path, []byte(fakeSudo), 0o700); err != nil { // #nosec G306 -- test script
		t.Fatal(err)
	}
	savedSudo, savedEnvironment := sudoPath, helperEnvironment
	sudoPath = path
	helperEnvironment = append(slices.Clone(helperEnvironment), testSudoVariable+"="+path)
	t.Cleanup(func() {
		sudoPath, helperEnvironment = savedSudo, savedEnvironment
		if h := current(); h != nil {
			h.stop() // the next test starts its own helper
		}
	})
}

// logIn answers the prompts with passwords in turn and returns the Retry flag of each
// prompt and the login's error.
func logIn(t *testing.T, ctx context.Context, passwords ...string) ([]bool, error) {
	login, err := Authenticate(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var retries []bool
	timeout := time.After(10 * time.Second)
	for {
		select {
		case event := <-login.Events:
			switch {
			case event.Done:
				return retries, event.Err
			case event.Prompt && len(retries) < len(passwords):
				retries = append(retries, event.Retry)
				_ = login.Answer(passwords[len(retries)-1])
			case event.Prompt:
				login.Stop() // no password left: cancel like esc
			}
		case <-timeout:
			t.Fatal("login did not end")
		}
	}
}

func TestHelperLogin(t *testing.T) {
	useFakeSudo(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if Active(ctx) {
		t.Fatal("Active before the login")
	}
	retries, err := logIn(t, ctx, "wrong", "secret")
	if err != nil || !slices.Equal(retries, []bool{false, true}) {
		t.Fatalf("login: retries %v, error %v; want [false true], nil", retries, err)
	}
	if !Active(ctx) {
		t.Error("not Active after the login")
	}
	output, ok := Run(ctx, []string{"/bin/sh", "-c", "echo out; echo err >&2; exit 3"})
	if !ok || output.Stdout != "out\n" || output.Stderr != "err\n" || output.Err == nil {
		t.Errorf("Run = %+v, %v; want out, err and exit status 3", output, ok)
	}
	if output, _ := Run(ctx, []string{"/bin/echo", "again"}); output.Err != nil || output.Stdout != "again\n" {
		t.Errorf("second Run = %+v; want again, no error", output)
	}
}

// A request given up on (timeout) must not mix up the replies of the next ones.
func TestHelperTimeout(t *testing.T) {
	useFakeSudo(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if _, err := logIn(t, ctx, "secret"); err != nil {
		t.Fatal(err)
	}
	short, stop := context.WithTimeout(ctx, 200*time.Millisecond)
	defer stop()
	if output, _ := Run(short, []string{"/bin/sleep", "5"}); output.Err == nil {
		t.Error("Run past its deadline did not fail")
	}
	if output, _ := Run(ctx, []string{"/bin/echo", "next"}); output.Stdout != "next\n" {
		t.Errorf("Run after a timeout = %+v; want next", output)
	}
}

func TestHelperCancel(t *testing.T) {
	useFakeSudo(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if _, err := logIn(t, ctx); err == nil {
		t.Fatal("cancelled login reported success")
	}
	if _, ok := Run(ctx, []string{"/bin/echo"}); ok {
		t.Error("the helper still runs after cancelling")
	}
	if retries, err := logIn(t, ctx, "secret"); err != nil || len(retries) != 1 {
		t.Errorf("login after cancel: retries %v, error %v", retries, err)
	}
}

func TestCurrentText(t *testing.T) {
	tests := []struct{ line, want string }{
		{"==> Pouring\r", "==> Pouring"},
		{"#####  10%\r##########  50%\r#################### 100%", "#################### 100%"},
		{"   ", ""},
	}
	for _, test := range tests {
		if got := currentText(test.line); got != test.want {
			t.Errorf("currentText(%q) = %q, want %q", test.line, got, test.want)
		}
	}
}

// What a program prints reaches the screen without terminal escapes.
func TestOutputReaderPlain(t *testing.T) {
	var reader OutputReader
	events := reader.Add("\x1b]8;;https://evil.example\x1b\\==> Installing\x1b]8;;\x1b\\ \x1b[31mlulu\x1b[0m\n")
	if len(events) != 1 || events[0].Line != "==> Installing lulu" {
		t.Errorf("events %+v, want one line %q", events, "==> Installing lulu")
	}
	if got := reader.Output(); got != "==> Installing lulu\n" {
		t.Errorf("output %q, want it without escapes", got)
	}
}

// A prompt seen while no login ran must not open the next login's password dialog.
func TestDropStalePrompts(t *testing.T) {
	h := &helper{prompts: make(chan Event, 4)}
	h.prompts <- Event{Prompt: true}
	h.prompts <- Event{Prompt: true}
	h.dropStalePrompts()
	if len(h.prompts) != 0 {
		t.Errorf("%d stale prompts left", len(h.prompts))
	}
}

func TestReplyErr(t *testing.T) {
	tests := []struct {
		reply reply
		want  string
	}{
		{reply{}, ""},
		{reply{Exit: 1}, "exit status 1"},
		{reply{Error: "no such file"}, "no such file"},
	}
	for _, test := range tests {
		got := ""
		if err := test.reply.err(); err != nil {
			got = err.Error()
		}
		if !strings.Contains(got, test.want) || (test.want == "") != (got == "") {
			t.Errorf("%+v.err() = %q, want %q", test.reply, got, test.want)
		}
	}
}
