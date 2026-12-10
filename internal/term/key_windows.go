//go:build windows

package term

import (
	"encoding/binary"
	"errors"
	"syscall"
	"unsafe"
)

const (
	enableLineInput      = 0x0002
	enableEchoInput      = 0x0004
	enableProcessedInput = 0x0001
	enableQuickEdit      = 0x0040
	enableExtendedFlags  = 0x0080
	enableVTInput        = 0x0200
)

var (
	procReadConsoleInputW = kernel32.NewProc("ReadConsoleInputW")
	inputHandle           syscall.Handle
)

// inputRecord mirrors the Windows INPUT_RECORD structure (20 bytes).
type inputRecord struct {
	eventType uint16
	_         uint16
	event     [16]byte
}

// StartInput switches the console to character-at-a-time input and returns a
// restore function.
func StartInput() (func(), error) {
	h, err := syscall.GetStdHandle(syscall.STD_INPUT_HANDLE)
	if err != nil {
		return func() {}, err
	}
	var mode uint32
	if err := syscall.GetConsoleMode(h, &mode); err != nil {
		return func() {}, err
	}

	raw := (mode | enableExtendedFlags) &^
		(enableLineInput | enableEchoInput | enableProcessedInput | enableQuickEdit | enableVTInput)

	r, _, callErr := procSetConsoleMode.Call(uintptr(h), uintptr(raw))
	if r == 0 {
		return func() {}, callErr
	}
	inputHandle = h

	return func() {
		_, _, _ = procSetConsoleMode.Call(uintptr(h), uintptr(mode))
	}, nil
}

// ReadKey blocks until a supported key is pressed.
func ReadKey() (Key, error) {
	if inputHandle == 0 {
		return KeyUnknown, errors.New("term: input not initialised")
	}
	for {
		var rec inputRecord
		var n uint32
		r, _, err := procReadConsoleInputW.Call(
			uintptr(inputHandle),
			uintptr(unsafe.Pointer(&rec)),
			1,
			uintptr(unsafe.Pointer(&n)),
		)
		if r == 0 {
			return KeyUnknown, err
		}
		if n == 0 || rec.eventType != 0x0001 { // KEY_EVENT
			continue
		}
		if binary.LittleEndian.Uint32(rec.event[0:4]) == 0 { // key released
			continue
		}

		vk := binary.LittleEndian.Uint16(rec.event[6:8])
		ch := binary.LittleEndian.Uint16(rec.event[10:12])
		ctrl := binary.LittleEndian.Uint32(rec.event[12:16])

		switch {
		case vk == 0x26: // VK_UP
			return KeyUp, nil
		case vk == 0x28: // VK_DOWN
			return KeyDown, nil
		case vk == 0x0D: // VK_RETURN
			return KeyEnter, nil
		case vk == 0x1B: // VK_ESCAPE
			return KeyEscape, nil
		case ch == 3: // Ctrl+C with processed input disabled
			return KeyCtrlC, nil
		case vk == 0x43 && ctrl&(0x0008|0x0004) != 0: // VK_C + Ctrl
			return KeyCtrlC, nil
		}
	}
}
