// Package pty opens pseudo-terminals, so programs such as sudo see a terminal that blumac owns.
package pty

import (
	"bytes"
	"os"
	"unsafe"

	"golang.org/x/sys/unix"
)

// columns is the width a program sees, so its output wraps like in a normal window.
const columns = 120

// Open opens a new pseudo-terminal: the controlling side (read what the program
// prints, write what it reads) and the program's side, e.g. /dev/ttys013, without echo.
func Open() (master, terminal *os.File, err error) {
	master, name, err := openMaster()
	if err != nil {
		return nil, nil, err
	}
	terminal, err = os.OpenFile(name, os.O_RDWR|unix.O_NOCTTY, 0) // #nosec G304 -- path from the pty ioctl
	if err != nil {
		_ = master.Close()
		return nil, nil, err
	}
	fd := int(terminal.Fd()) // #nosec G115 -- file descriptors fit in int
	_ = unix.IoctlSetWinsize(fd, unix.TIOCSWINSZ, &unix.Winsize{Row: 40, Col: columns})
	// No echo: what blumac types (a password) never shows up in the output it reads.
	termios, err := unix.IoctlGetTermios(fd, unix.TIOCGETA)
	if err == nil {
		termios.Lflag &^= unix.ECHO
		err = unix.IoctlSetTermios(fd, unix.TIOCSETA, termios)
	}
	if err != nil {
		_, _ = master.Close(), terminal.Close()
		return nil, nil, err
	}
	return master, terminal, nil
}

// openMaster opens the controlling side of a new pseudo-terminal and returns the path of the program's side.
func openMaster() (*os.File, string, error) {
	fd, err := unix.Open("/dev/ptmx", unix.O_RDWR|unix.O_NOCTTY|unix.O_CLOEXEC, 0)
	if err != nil {
		return nil, "", err
	}
	master := os.NewFile(uintptr(fd), "/dev/ptmx")
	if err := unix.IoctlSetInt(fd, unix.TIOCPTYGRANT, 0); err != nil {
		_ = master.Close()
		return nil, "", err
	}
	if err := unix.IoctlSetInt(fd, unix.TIOCPTYUNLK, 0); err != nil {
		_ = master.Close()
		return nil, "", err
	}
	// TIOCPTYGNAME writes the path into a 128-byte buffer; x/sys has no wrapper for it.
	var name [128]byte
	_, _, errno := unix.Syscall(unix.SYS_IOCTL, uintptr(fd), uintptr(unix.TIOCPTYGNAME), uintptr(unsafe.Pointer(&name[0]))) //nolint:staticcheck,gosec // x/sys has no wrapper for TIOCPTYGNAME; the ioctl fills a fixed-size buffer
	if errno != 0 {
		_ = master.Close()
		return nil, "", errno
	}
	return master, string(name[:bytes.IndexByte(name[:], 0)]), nil
}
