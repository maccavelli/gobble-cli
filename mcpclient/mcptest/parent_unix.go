//go:build !windows

package mcptest

import "os"

// parentWatch returns a function that reports whether the process that
// started this one has died, and a release function, which has nothing to
// free here: on Unix a dead parent's children are re-parented, so Getppid
// changes.
//
// A parent that dies before parentWatch runs is not seen: Getppid already
// names the new parent, which the watch then holds, so it never reports the
// parent gone, and childLife alone bounds the child.
func parentWatch() (gone func() bool, release func() error) {
	ppid := os.Getppid()
	return func() bool { return os.Getppid() != ppid }, func() error { return nil }
}
