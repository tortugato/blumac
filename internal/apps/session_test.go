package apps

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// TestSession runs a shell in place of brew that asks like sudo: wrong password, retry, then success.
func TestSession(t *testing.T) {
	script := `echo "==> Downloading"
printf 'Password:'; read first
echo "Sorry, try again."
printf 'Password:'; read second
echo "==> Installed $second"
exit 3`
	session, err := Brew{path: "/bin/sh"}.Start(context.Background(), "-c", script)
	if err != nil {
		t.Fatal(err)
	}
	var lines []string
	var prompts []bool // Retry of each prompt
	timeout := time.After(10 * time.Second)
	for {
		select {
		case event := <-session.Events:
			switch {
			case event.Prompt:
				prompts = append(prompts, event.Retry)
				if err := session.Answer("secret" + strconv.Itoa(len(prompts))); err != nil {
					t.Fatal(err)
				}
			case event.Done:
				if event.Err == nil || !strings.Contains(event.Err.Error(), "Installed secret2") {
					t.Errorf("Done error = %v, want the last output line", event.Err)
				}
				if !slices.Equal(prompts, []bool{false, true}) {
					t.Errorf("prompts (retry) = %v, want [false true]", prompts)
				}
				want := []string{"==> Downloading", "Sorry, try again.", "==> Installed secret2"}
				if !slices.Equal(lines, want) {
					t.Errorf("lines = %q, want %q", lines, want)
				}
				return
			default:
				lines = append(lines, event.Line)
			}
		case <-timeout:
			t.Fatal("session did not end")
		}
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
