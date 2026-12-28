//go:build !windows

package mcptest

import "os"

// parentWatch returns a function that reports whether the process that
// started this one has died: on Unix a dead parent's children are
// re-parented, so Getppid changes.
func parentWatch() func() bool {
	ppid := os.Getppid()
	return func() bool { return os.Getppid() != ppid }
}
