// Package term prepares the console for ANSI output.
package term

import "syscall"

const (
	enableProcessedOutput           = 0x0001
	enableVirtualTerminalProcessing = 0x0004
)

var (
	kernel32               = syscall.NewLazyDLL("kernel32.dll")
	procGetConsoleOutputCP = kernel32.NewProc("GetConsoleOutputCP")
	procSetConsoleOutputCP = kernel32.NewProc("SetConsoleOutputCP")
	procSetConsoleMode     = kernel32.NewProc("SetConsoleMode")
)

// Enable switches the console to UTF-8 and virtual-terminal mode so ANSI
// escapes are interpreted instead of printed. It returns a restore function
// and whether the console can render ANSI.
func Enable() (restore func(), ok bool) {
	noop := func() {}

	h, err := syscall.GetStdHandle(syscall.STD_OUTPUT_HANDLE)
	if err != nil {
		return noop, false
	}
	var mode uint32
	if err := syscall.GetConsoleMode(h, &mode); err != nil {
		// stdout is redirected to a pipe or file: no console to configure.
		return noop, false
	}

	oldCP, _, _ := procGetConsoleOutputCP.Call()
	_, _, _ = procSetConsoleOutputCP.Call(65001)

	restore = func() {
		_, _, _ = procSetConsoleMode.Call(uintptr(h), uintptr(mode))
		if oldCP != 0 {
			_, _, _ = procSetConsoleOutputCP.Call(oldCP)
		}
	}

	r, _, _ := procSetConsoleMode.Call(uintptr(h), uintptr(mode|enableProcessedOutput|enableVirtualTerminalProcessing))
	if r == 0 {
		return restore, false
	}
	return restore, true
}
