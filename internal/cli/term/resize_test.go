package term

import (
	"context"
	"os"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/maccavelli/gobble-cli/internal/testwait"
)

// A change of size is noticed once, a steady size not at all, and changes
// made while one notice waits are coalesced into it (0030-MADR D1).
//
// It runs in a synctest bubble (0095-MADR R16): the poll ticks on the
// bubble's clock, and synctest.Wait follows each change and each sleep, so
// no real time, and no scheduling delay, decides what the poller saw. No
// sleep is a multiple of the 5 ms poll, so no sleep ends on a tick.
func TestPollSizeNotices(t *testing.T) {
	g := testwait.New(t)
	synctest.Test(t, func(t *testing.T) {
		const every = 5 * time.Millisecond
		var mu sync.Mutex
		w, h := 80, 24
		size := func() (int, int) {
			mu.Lock()
			defer mu.Unlock()
			return w, h
		}
		set := func(nw, nh int) {
			mu.Lock()
			w, h = nw, nh
			mu.Unlock()
		}
		var notices <-chan struct{}
		none := func(what string) {
			t.Helper()
			synctest.Wait()
			select {
			case <-notices:
				t.Fatal(what)
			default:
			}
		}
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		notices = pollSize(ctx, size, every)
		if notices == nil {
			t.Fatal("no channel")
		}
		time.Sleep(23 * time.Millisecond) // four polls of a steady size, ending between ticks
		none("noticed a resize while the size stood still")
		set(43, 24)
		time.Sleep(8 * time.Millisecond) // a poll sees it: the notice waits
		synctest.Wait()
		set(60, 30)
		time.Sleep(8 * time.Millisecond) // a poll sees the second change: its notice has no room
		synctest.Wait()
		g.For(t, "a resize notice", notices)
		time.Sleep(23 * time.Millisecond)
		none("two resizes made while a notice waited gave two notices")
	})
}

// A file that is not a terminal is never resized.
func TestWatchResizeNotATerminal(t *testing.T) {
	f, err := os.CreateTemp(t.TempDir(), "out")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close() //nolint:errcheck // test cleanup
	if WatchResize(t.Context(), f) != nil {
		t.Fatal("a regular file has a resize channel")
	}
}
