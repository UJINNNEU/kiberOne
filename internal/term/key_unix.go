//go:build !windows

package term

import (
	"errors"
	"os"
	"os/exec"
	"syscall"
	"time"
)

var inputFD int

func stty(args ...string) error {
	cmd := exec.Command("stty", args...)
	cmd.Stdin = os.Stdin
	return cmd.Run()
}

// StartInput puts the terminal into raw mode and returns a restore function.
func StartInput() (func(), error) {
	fd := int(os.Stdin.Fd())
	if err := stty("raw", "-echo"); err != nil {
		return func() {}, err
	}
	if err := syscall.SetNonblock(fd, true); err != nil {
		_ = stty("sane")
		return func() {}, err
	}
	inputFD = fd
	restore := func() {
		_ = syscall.SetNonblock(fd, false)
		_ = stty("sane")
	}
	return restore, nil
}

// waitByte reads one byte, optionally giving up after timeout (0 = forever).
func waitByte(timeout time.Duration) (byte, bool) {
	var deadline time.Time
	if timeout > 0 {
		deadline = time.Now().Add(timeout)
	}
	for {
		var b [1]byte
		n, err := syscall.Read(inputFD, b[:])
		if n == 1 {
			return b[0], true
		}
		if err == syscall.EAGAIN || err == syscall.EWOULDBLOCK {
			if timeout > 0 && time.Now().After(deadline) {
				return 0, false
			}
			time.Sleep(2 * time.Millisecond)
			continue
		}
		if err == syscall.EINTR {
			continue
		}
		return 0, false
	}
}

// ReadKey blocks until a supported key is pressed.
func ReadKey() (Key, error) {
	if inputFD == 0 {
		return KeyUnknown, errors.New("term: input not initialised")
	}
	b, ok := waitByte(0)
	if !ok {
		return KeyUnknown, errors.New("term: read failed")
	}
	switch b {
	case 3:
		return KeyCtrlC, nil
	case '\r', '\n':
		return KeyEnter, nil
	case 27:
		b2, ok := waitByte(50 * time.Millisecond)
		if !ok {
			return KeyEscape, nil
		}
		if b2 == '[' || b2 == 'O' {
			b3, ok := waitByte(50 * time.Millisecond)
			if ok {
				switch b3 {
				case 'A':
					return KeyUp, nil
				case 'B':
					return KeyDown, nil
				}
			}
		}
		return KeyEscape, nil
	}
	return KeyUnknown, nil
}
