package privilege

import (
	"io"
	"strings"

	"github.com/tortugato/blumac/internal/pty"
)

const (
	// sudoPrompt is what sudo asks on macOS without -p.
	sudoPrompt = "Password:"
	// sudoRetry is what sudo says after a wrong password, before it asks again.
	sudoRetry = "Sorry, try again."
	// maxOutput bounds the output kept for an error message.
	maxOutput = 64 << 10
)

// Event is one thing that happens on a pseudo-terminal where sudo may ask.
type Event struct {
	Line   string // the line the program is printing now, for progress
	Prompt bool   // sudo asks for the password: answer it
	Retry  bool   // the password before was wrong
	Done   bool
	Err    error // with Done: why it failed, or nil
}

// OutputReader turns what a program prints on a pseudo-terminal into events:
// the current line and sudo's prompts.
type OutputReader struct {
	output  strings.Builder // everything printed, for the error message
	pending string          // the line being printed, not ended yet
	retry   bool            // the last full line was sudo's "Sorry, try again."
}

// Add reads the next chunk of output.
func (reader *OutputReader) Add(text string) []Event {
	if reader.output.Len() < maxOutput {
		reader.output.WriteString(pty.Plain(strings.ReplaceAll(text, "\r\n", "\n")))
	}
	var events []Event
	lines := strings.Split(reader.pending+text, "\n")
	reader.pending = lines[len(lines)-1]
	for _, line := range lines[:len(lines)-1] {
		if line = strings.TrimSpace(pty.Plain(currentText(line))); line != "" {
			reader.retry = line == sudoRetry
			events = append(events, Event{Line: line})
		}
	}
	if strings.HasSuffix(strings.TrimSpace(reader.pending), sudoPrompt) {
		events = append(events, Event{Prompt: true, Retry: reader.retry})
		reader.pending, reader.retry = "", false
	}
	return events
}

// Output is everything read so far, up to maxOutput.
func (reader *OutputReader) Output() string {
	return reader.output.String()
}

// currentText is what a terminal shows for a line: progress bars rewrite it after "\r".
func currentText(line string) string {
	line = strings.TrimRight(line, "\r")
	if i := strings.LastIndex(line, "\r"); i >= 0 {
		line = line[i+1:]
	}
	return strings.TrimSpace(line)
}

// TypePassword answers sudo's prompt on the controlling side of its pseudo-terminal.
func TypePassword(master io.Writer, password string) error {
	_, err := master.Write([]byte(password + "\r"))
	return err
}
