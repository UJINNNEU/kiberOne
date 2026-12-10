//go:build !windows

package term

// Enable is a no-op on platforms whose terminals already speak ANSI.
func Enable() (func(), bool) { return func() {}, true }
