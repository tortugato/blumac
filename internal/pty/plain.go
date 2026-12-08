package pty

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// Plain removes terminal escape sequences and control characters (except newline and
// tab) from text another program printed, so it cannot restyle, rewrite or link from
// blumac's screen.
func Plain(text string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r == '\n' || r == '\t':
			return r
		case r < 0x20 || r == 0x7f || (r >= 0x80 && r < 0xa0):
			return -1
		}
		return r
	}, ansi.Strip(text))
}
