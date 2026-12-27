//go:build unix

package term

import (
	"syscall"
	"testing"

	"github.com/maccavelli/gobble-cli/internal/testwait"
)

// SIGWINCH is a resize (0030-MADR D1).
func TestWatchResizeSignal(t *testing.T) {
	ch := resizeNotices(t.Context(), nil)
	if ch == nil {
		t.Fatal("no channel")
	}
	if err := syscall.Kill(syscall.Getpid(), syscall.SIGWINCH); err != nil {
		t.Fatal(err)
	}
	// A real signal cannot go into a bubble: the hang guard ends the wait
	// (0095-MADR R15), with no window of real time deciding the test.
	testwait.For(t, "SIGWINCH to be noticed", ch)
}
