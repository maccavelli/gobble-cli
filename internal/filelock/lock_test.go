package filelock

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"testing/synctest"
	"time"

	"github.com/maccavelli/gobble-cli/internal/testwait"
)

// A second TryLock, through a second open in this process, finds the lock
// held, with this process's pid: flock and LockFileEx lock per open file.
// Releasing it lets the next one in.
func TestTryLockHeld(t *testing.T) {
	path := filepath.Join(t.TempDir(), "x.lock")
	release, err := TryLock(path)
	if err != nil {
		t.Fatal(err)
	}
	_, err = TryLock(path)
	held, ok := errors.AsType[*HeldError](err)
	if !ok || held.PID != os.Getpid() {
		t.Fatalf("second TryLock: %v, want *HeldError with pid %d", err, os.Getpid())
	}
	if err.Error() != "locked by pid "+strconv.Itoa(os.Getpid()) {
		t.Fatalf("message %q", err.Error())
	}
	if err := release(); err != nil {
		t.Fatal(err)
	}
	again, err := TryLock(path)
	if err != nil {
		t.Fatalf("after release: %v", err)
	}
	if err := again(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("the lock file should stay in place: %v", err)
	}
}

// Lock waits for a holder that lets go within its attempts, and gives up
// with *HeldError when the holder keeps it.
//
// It runs in a synctest bubble (0095-MADR R3, R25, T1): flock does not block,
// so the bubble settles, and Lock's retry timer is virtual. Lock runs in a
// goroutine behind the hang guard, which a Lock that never returned would
// trip at the bubble's budget; the context it runs under ends with the test,
// so a failed wait does not leave it spinning in the bubble.
func TestLockRetries(t *testing.T) {
	path := filepath.Join(t.TempDir(), "x.lock")
	g := testwait.New(t)
	synctest.Test(t, func(t *testing.T) {
		release, err := TryLock(path)
		if err != nil {
			t.Fatal(err)
		}
		go func() {
			time.Sleep(30 * time.Millisecond)
			_ = release() //nolint:errcheck // the test's assertion is Lock's success
		}()
		start := time.Now()
		got, err := lockWithin(t, g, path, EditPolicy)
		if err != nil {
			t.Fatalf("Lock after the holder let go: %v", err)
		}
		if took := time.Since(start); took < 30*time.Millisecond {
			t.Errorf("Lock succeeded after %v of virtual time, before the holder let go at 30ms", took)
		}
		short := Policy{First: time.Millisecond, Max: time.Millisecond, Deadline: 3 * time.Millisecond}
		start = time.Now()
		if _, err := lockWithin(t, g, path, short); err == nil {
			t.Fatal("Lock while held: want *HeldError")
		} else if held := new(HeldError); !errors.As(err, &held) {
			t.Fatalf("Lock while held: %v, want *HeldError", err)
		}
		if took := time.Since(start); took != short.Deadline {
			t.Errorf("Lock while held gave up after %v of virtual time, want exactly the %v deadline", took, short.Deadline)
		}
		if err := got(); err != nil {
			t.Fatal(err)
		}
	})
}

// lockWithin is Lock under p, run in a goroutine inside a synctest bubble
// behind g, the hang guard made before the bubble. Its context ends when the
// helper returns, so a Lock that never returned is stopped when the guard
// fails the test.
func lockWithin(t *testing.T, g *testwait.Guard, path string, p Policy) (func() error, error) {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	type result struct {
		release func() error
		err     error
	}
	done := make(chan result, 1)
	go func() {
		release, err := Lock(ctx, path, p)
		done <- result{release, err}
	}()
	r := g.For(t, "Lock to return", done)
	return r.release, r.err
}

// A context that ends while Lock waits ends it with the context's error.
func TestLockContext(t *testing.T) {
	path := filepath.Join(t.TempDir(), "x.lock")
	release, err := TryLock(path)
	if err != nil {
		t.Fatal(err)
	}
	defer release() //nolint:errcheck // cleanup
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := Lock(ctx, path, Policy{First: time.Hour, Max: time.Hour, Deadline: 2 * time.Hour}); !errors.Is(err, context.Canceled) {
		t.Fatalf("Lock with a cancelled context: %v, want context.Canceled", err)
	}
}

// EditPolicy outlasts a holder that keeps the lock past Pi's budget of 10
// tries 20 ms apart, about 200 ms: the failure TestAddConcurrent showed
// once under load, made deterministic (0018-PLAN P7).
//
// It runs in a synctest bubble (0095-MADR R3, T1), as TestLockRetries does.
func TestLockOutlastsPiBudget(t *testing.T) {
	path := filepath.Join(t.TempDir(), "x.lock")
	g := testwait.New(t)
	synctest.Test(t, func(t *testing.T) {
		release, err := TryLock(path)
		if err != nil {
			t.Fatal(err)
		}
		go func() {
			time.Sleep(300 * time.Millisecond)
			_ = release() //nolint:errcheck // the test's assertion is Lock's success
		}()
		start := time.Now()
		got, err := lockWithin(t, g, path, EditPolicy)
		if err != nil {
			t.Fatalf("Lock with EditPolicy while held for 300 ms: %v", err)
		}
		if took := time.Since(start); took < 300*time.Millisecond {
			t.Errorf("Lock succeeded after %v of virtual time, before the holder let go at 300ms", took)
		}
		if err := got(); err != nil {
			t.Fatal(err)
		}
	})
}

// Lock gives up with *HeldError once its deadline has passed, and not
// before it. In a synctest bubble (0095-MADR R3, T1) the last wait is cut to
// end at Deadline, where Lock tries once more, so it gives up at exactly
// Deadline of virtual time, with no slack for a loaded scheduler.
func TestLockDeadline(t *testing.T) {
	path := filepath.Join(t.TempDir(), "x.lock")
	g := testwait.New(t)
	synctest.Test(t, func(t *testing.T) {
		release, err := TryLock(path)
		if err != nil {
			t.Fatal(err)
		}
		defer release() //nolint:errcheck // cleanup
		p := Policy{First: 10 * time.Millisecond, Max: 40 * time.Millisecond, Deadline: 150 * time.Millisecond}
		start := time.Now()
		_, err = lockWithin(t, g, path, p)
		took := time.Since(start)
		if held := new(HeldError); !errors.As(err, &held) {
			t.Fatalf("Lock while held: %v, want *HeldError", err)
		}
		if took != p.Deadline {
			t.Fatalf("Lock gave up after %v of virtual time, want exactly %v", took, p.Deadline)
		}
	})
}

// Each wait but the last is drawn from half to all of its gap, and the
// draws vary; the wait that reaches the deadline is exactly the time left
// (0037-PLAN deviation 9, deviation 10).
func TestLockJitter(t *testing.T) {
	const d, left = 100 * time.Millisecond, time.Second
	seen := map[time.Duration]bool{}
	for range 1000 {
		w := spread(d, left)
		if w < d/2 || w > d {
			t.Fatalf("spread(%v, %v) = %v, want within [%v, %v]", d, left, w, d/2, d)
		}
		seen[w] = true
	}
	if len(seen) < 100 {
		t.Errorf("1000 draws gave %d distinct waits, want them spread", len(seen))
	}
	for _, d := range []time.Duration{left, 2 * left} {
		if w := spread(d, left); w != left {
			t.Errorf("spread(%v, %v) = %v, want exactly %v", d, left, w, left)
		}
	}
}
