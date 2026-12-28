//go:build windows

package mcptest

import (
	"os"
	"syscall"
)

// parentWatch returns a function that reports whether the process that
// started this one has died, and a release function that closes the handle
// it holds. Windows does not re-parent a child, so Getppid never changes;
// the function holds a handle on the parent and asks whether it is
// signalled (the process has ended). If the handle cannot be opened, it
// never reports the parent gone, and childLife alone bounds the child.
func parentWatch() (gone func() bool, release func() error) {
	h, err := syscall.OpenProcess(syscall.SYNCHRONIZE, false, uint32(os.Getppid())) //nolint:gosec // G115: a pid is a small positive number
	if err != nil {
		return func() bool { return false }, func() error { return nil }
	}
	gone = func() bool {
		ev, err := syscall.WaitForSingleObject(h, 0)
		return err == nil && ev == syscall.WAIT_OBJECT_0
	}
	release = func() error { return syscall.CloseHandle(h) }
	return gone, release
}
