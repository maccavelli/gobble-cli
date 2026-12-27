package fsx

import (
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/maccavelli/gobble-cli/internal/testwait"
)

// A second holder of one path waits for the first; a holder of another
// path does not.
func TestLockSerialises(t *testing.T) {
	dir := t.TempDir()
	a, b := filepath.Join(dir, "a.txt"), filepath.Join(dir, "b.txt")
	unlock := Lock(a)

	got := make(chan string, 2)
	var released, early atomic.Bool // early: a was taken before the holder let go
	var wg sync.WaitGroup
	wg.Go(func() {
		u := Lock(a)
		early.Store(!released.Load())
		got <- "a"
		u()
	})
	wg.Go(func() {
		u := Lock(b)
		got <- "b"
		u()
	})
	if s := testwait.For(t, "a lock on another path, which must not wait for this one", got); s != "b" {
		t.Fatalf("%s acquired while a was held", s)
	}
	// The negative claim is checked after a sync point, not after a wait
	// (0095-MADR R2, T4): the map's count for a's key is 2 once the waiter
	// has queued behind the holder, and the check is then non-blocking.
	key := lockKey(a)
	testwait.Until(t, "the second holder of a to queue behind the first", func() bool {
		locksMu.Lock()
		defer locksMu.Unlock()
		l := locks[key]
		return l != nil && l.refs == 2
	})
	select {
	case s := <-got:
		t.Fatalf("%s acquired while a was held", s)
	default:
	}
	released.Store(true)
	unlock()
	if s := testwait.For(t, "the waiter to acquire a after the unlock", got); s != "a" {
		t.Fatalf("got %s, want a after the unlock", s)
	}
	if early.Load() {
		t.Fatal("the waiter took a before the holder let go")
	}
	unlock() // a second call is harmless
	wg.Wait()
	locksMu.Lock()
	n := len(locks)
	locksMu.Unlock()
	if n != 0 {
		t.Fatalf("%d locks left in the map, want none", n)
	}
}
