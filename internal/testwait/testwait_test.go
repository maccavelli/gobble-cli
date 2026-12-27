package testwait

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

// fakeTB records what the guard does to a test; Deadline is the fake's.
type fakeTB struct {
	testing.TB
	deadline time.Time
	hasDL    bool

	mu        sync.Mutex
	calls     []string // "log: ..." and "fatal: ..." and "error: ..." in order
	failed    bool
	deadlines int // calls of Deadline
}

func newFake(t *testing.T, deadline time.Time, has bool) *fakeTB {
	return &fakeTB{TB: t, deadline: deadline, hasDL: has}
}

func (f *fakeTB) Deadline() (time.Time, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.deadlines++
	return f.deadline, f.hasDL
}

func (f *fakeTB) Helper() {}

func (f *fakeTB) record(kind, format string, args ...any) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, kind+": "+fmt.Sprintf(format, args...))
	if kind != "log" {
		f.failed = true
	}
}

func (f *fakeTB) Logf(format string, args ...any)   { f.record("log", format, args...) }
func (f *fakeTB) Fatalf(format string, args ...any) { f.record("fatal", format, args...) }
func (f *fakeTB) Errorf(format string, args ...any) { f.record("error", format, args...) }

func (f *fakeTB) snapshot() ([]string, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.calls...), f.failed
}

func (f *fakeTB) deadlineCalls() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.deadlines
}

// noDeadline is a testing.TB with no Deadline method, as *testing.B is.
type noDeadline struct{ testing.TB }

// fakeClock fixes now, says whether now is a bubble's, and hands the test
// each timer the guard asks for.
type fakeClock struct {
	mu       sync.Mutex
	now      time.Time
	inBubble bool
	asked    []time.Duration
	fire     chan time.Time
	ticks    chan time.Time
}

func newClock(now time.Time) *fakeClock {
	return &fakeClock{now: now, fire: make(chan time.Time, 1), ticks: make(chan time.Time)}
}

// set moves the fake clock to now, on a bubble's clock or not.
func (f *fakeClock) set(now time.Time, inBubble bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.now, f.inBubble = now, inBubble
}

func (f *fakeClock) clock() clock {
	return clock{
		now: func() time.Time {
			f.mu.Lock()
			defer f.mu.Unlock()
			return f.now
		},
		bubble: func(time.Time) bool {
			f.mu.Lock()
			defer f.mu.Unlock()
			return f.inBubble
		},
		timer: func(d time.Duration) (<-chan time.Time, func() bool) {
			f.mu.Lock()
			f.asked = append(f.asked, d)
			f.mu.Unlock()
			return f.fire, func() bool { return true }
		},
		tick: func(time.Duration) <-chan time.Time { return f.ticks },
	}
}

func (f *fakeClock) timers() []time.Duration {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]time.Duration(nil), f.asked...)
}

var base = time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC)

// guardAt is a Guard made at base on the fake clock, for a test whose
// deadline is base plus left (has false: no deadline).
func guardAt(t *testing.T, fc *fakeClock, left time.Duration, has bool) *Guard {
	t.Helper()
	g := newWith(fc.clock(), newFake(t, base.Add(left), has))
	if g == nil {
		t.Fatal("newWith returned no Guard outside a bubble")
	}
	return g
}

// R41 (2): the deadline less the grace; the deadline itself when less than
// the grace is left; never at once while time is left; no limit without a
// deadline.
func TestAfterFromDeadline(t *testing.T) {
	cases := []struct {
		name  string
		left  time.Duration
		has   bool
		want  time.Duration
		limit bool
	}{
		{"an hour left", time.Hour, true, time.Hour - Grace, true},
		{"just over the grace", Grace + time.Nanosecond, true, time.Nanosecond, true},
		{"exactly the grace: at the deadline", Grace, true, Grace, true},
		{"three seconds left: at the deadline", 3 * time.Second, true, 3 * time.Second, true},
		{"a nanosecond left", time.Nanosecond, true, time.Nanosecond, true},
		{"the deadline now", 0, true, 0, true},
		{"the deadline past", -time.Second, true, 0, true},
		{"-timeout 0", 0, false, 0, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, limit := guardAt(t, newClock(base), tc.left, tc.has).after()
			if got != tc.want || limit != tc.limit {
				t.Fatalf("after = %v, %v; want %v, %v", got, limit, tc.want, tc.limit)
			}
		})
	}
	t.Run("a testing.TB without Deadline", func(t *testing.T) {
		if got, limit := newWith(newClock(base).clock(), noDeadline{t}).after(); limit || got != 0 {
			t.Fatalf("after = %v, %v; want no limit", got, limit)
		}
	})
	t.Run("the real deadline as real time passes", func(t *testing.T) {
		fc := newClock(base)
		g := guardAt(t, fc, time.Hour, true)
		fc.set(base.Add(59*time.Minute), false)
		if got, limit := g.after(); got != time.Minute-Grace || !limit {
			t.Fatalf("after 59m = %v, %v; want %v", got, limit, time.Minute-Grace)
		}
	})
}

// R41 (9), the owner's ruling of 2026-12-27 ("Fixed virtual budget"): on a
// bubble's clock the deadline is Epoch plus BubbleBudget, with no grace; one
// deadline for every wait in the bubble, not a fresh span per wait.
func TestAfterOnBubbleClock(t *testing.T) {
	cases := []struct {
		name    string
		elapsed time.Duration // the bubble's virtual time since Epoch
		want    time.Duration
	}{
		{"at the bubble's start", 0, BubbleBudget},
		{"nine virtual minutes in", 9 * time.Minute, BubbleBudget - 9*time.Minute},
		{"three seconds before: no grace", BubbleBudget - 3*time.Second, 3 * time.Second},
		{"a nanosecond before", BubbleBudget - time.Nanosecond, time.Nanosecond},
		{"at the deadline", BubbleBudget, 0},
		{"past the deadline", 2 * BubbleBudget, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fc := newClock(base)
			g := guardAt(t, fc, time.Hour, true)
			fc.set(Epoch.Add(tc.elapsed), true)
			if got, limit := g.after(); got != tc.want || !limit {
				t.Fatalf("after = %v, %v; want %v, true", got, limit, tc.want)
			}
		})
	}
	t.Run("no deadline: no limit in the bubble", func(t *testing.T) {
		fc := newClock(base)
		g := guardAt(t, fc, 0, false)
		fc.set(Epoch, true)
		if got, limit := g.after(); limit {
			t.Fatalf("after = %v, true; want no limit", got)
		}
	})
}

// R41 (9): the virtual deadline does not depend on real time. However much
// real time passed before New, as after slow earlier tests in the same
// binary, a wait at the bubble's start gets BubbleBudget, and one a minute
// in gets a minute less.
func TestBubbleDeadlineIgnoresRealTime(t *testing.T) {
	for _, left := range []time.Duration{ // real time left at New
		30 * time.Hour, time.Hour, BubbleBudget, time.Minute, Grace, 3 * time.Second, time.Nanosecond, 0, -time.Second,
	} {
		t.Run(fmt.Sprintf("%v left at New", left), func(t *testing.T) {
			fc := newClock(base.Add(time.Hour - left)) // the slow real delay before New
			g := newWith(fc.clock(), newFake(t, base.Add(time.Hour), true))
			if g == nil {
				t.Fatal("newWith returned no Guard outside a bubble")
			}
			fc.set(Epoch, true)
			if got, limit := g.after(); got != BubbleBudget || !limit {
				t.Fatalf("after at the bubble's start = %v, %v; want %v, true", got, limit, BubbleBudget)
			}
			fc.set(Epoch.Add(time.Minute), true)
			if got, limit := g.after(); got != BubbleBudget-time.Minute || !limit {
				t.Fatalf("after a minute in = %v, %v; want %v, true", got, limit, BubbleBudget-time.Minute)
			}
		})
	}
}

// The bubble's clock is told from the real one: a real time.Now outside a
// bubble, and the bubble's, starting at Epoch, inside.
func TestOnBubbleClock(t *testing.T) {
	if onBubbleClock(time.Now()) {
		t.Fatal("time.Now outside a bubble read as a bubble's clock")
	}
	synctest.Test(t, func(t *testing.T) {
		now := time.Now()
		if !now.Equal(Epoch) {
			t.Fatalf("a bubble starts at %v, want Epoch %v", now, Epoch)
		}
		if !onBubbleClock(now) {
			t.Fatal("time.Now inside a bubble not read as a bubble's clock")
		}
	})
}

// R41, the misuse: New, and each package function, called inside a
// bubble fails naming the misuse and never reads the deadline.
func TestNewInBubbleFails(t *testing.T) {
	const misuse = "fatal: testwait: New called inside a synctest bubble, where the test's deadline cannot be read: make the Guard before synctest.Test"
	synctest.Test(t, func(t *testing.T) {
		check := func(name string, f *fakeTB) {
			t.Helper()
			calls, failed := f.snapshot()
			if !failed || len(calls) != 1 || !strings.HasPrefix(calls[0], misuse) {
				t.Errorf("%s in a bubble: calls = %q, want the misuse alone", name, calls)
			}
			if n := f.deadlineCalls(); n != 0 {
				t.Errorf("%s in a bubble read the deadline %d times", name, n)
			}
		}
		f := newFake(t, Epoch.Add(time.Hour), true)
		if g := New(f); g != nil {
			t.Error("New in a bubble returned a Guard")
		}
		check("New", f)

		f = newFake(t, Epoch.Add(time.Hour), true)
		ch := make(chan int, 1)
		ch <- 7
		if got := For(f, "a wait in the bubble", ch); got != 0 {
			t.Errorf("For in a bubble = %d, want 0 after the misuse", got)
		}
		check("For", f)

		f = newFake(t, Epoch.Add(time.Hour), true)
		polled := false
		Until(f, "a wait in the bubble", func() bool { polled = true; return true })
		check("Until", f)
		if polled {
			t.Error("Until in a bubble polled after the misuse")
		}

		f = newFake(t, Epoch.Add(time.Hour), true)
		ctx, cancel := Context(f, "a wait in the bubble")
		defer cancel()
		if ctx.Err() == nil {
			t.Error("Context in a bubble returned a live context after the misuse")
		}
		check("Context", f)
	})
}

// R41: an event that comes returns its value, or the zero value once its
// channel is closed, and fails nothing.
func TestForReturns(t *testing.T) {
	fc := newClock(base)
	f := newFake(t, base.Add(time.Hour), true)
	g := newWith(fc.clock(), f)
	ch := make(chan string, 1)
	ch <- "event"
	if got := g.For(f, "the event", ch); got != "event" {
		t.Fatalf("For = %q, want the event", got)
	}
	closed := make(chan int)
	close(closed)
	if got := g.For(f, "the close", closed); got != 0 {
		t.Fatalf("For on a closed channel = %d, want 0", got)
	}
	if calls, failed := f.snapshot(); failed || len(calls) != 0 {
		t.Fatalf("a wait that ended logged or failed: %q", calls)
	}
	if got := fc.timers(); len(got) != 2 || got[0] != time.Hour-Grace {
		t.Fatalf("timers asked = %v, want two of %v", got, time.Hour-Grace)
	}
	// The real clock, under this test's own deadline.
	ended := make(chan struct{})
	close(ended)
	For(t, "a closed channel on the real clock", ended)
}

// R41 (3): at the hang deadline the guard writes every goroutine's stack,
// then fails naming the wait, in that order.
func TestForFires(t *testing.T) {
	fc := newClock(base)
	fc.fire <- base
	f := newFake(t, base.Add(time.Hour), true)
	newWith(fc.clock(), f).For(f, "the reply that never comes", make(chan struct{}))
	calls, failed := f.snapshot()
	if !failed || len(calls) != 2 {
		t.Fatalf("calls = %q, want a log then a fatal", calls)
	}
	if !strings.HasPrefix(calls[0], "log: testwait: the reply that never comes: the hang deadline came") ||
		!strings.Contains(calls[0], "goroutine ") || !strings.Contains(calls[0], "testwait.TestForFires") {
		t.Fatalf("the log is not a dump naming the wait and its test:\n%.400s", calls[0])
	}
	if !strings.HasPrefix(calls[1], "fatal: testwait: the reply that never comes: the awaited event never came") {
		t.Fatalf("the failure does not name the wait: %q", calls[1])
	}
}

// Until polls until its condition holds, and fails naming the wait at the
// hang deadline.
func TestUntil(t *testing.T) {
	t.Run("holds after polls", func(t *testing.T) {
		fc := newClock(base)
		f := newFake(t, base.Add(time.Hour), true)
		g := newWith(fc.clock(), f)
		n := 0
		done := make(chan struct{})
		go func() {
			defer close(done)
			g.Until(f, "three polls", func() bool { n++; return n == 3 })
		}()
		for range 2 { // two polls, unless Until returned early
			select {
			case fc.ticks <- base:
			case <-done:
			}
		}
		<-done
		if calls, failed := f.snapshot(); failed || n != 3 {
			t.Fatalf("polls = %d, calls %q; want 3 and no failure", n, calls)
		}
	})
	t.Run("never holds", func(t *testing.T) {
		fc := newClock(base)
		fc.fire <- base
		f := newFake(t, base.Add(time.Hour), true)
		newWith(fc.clock(), f).Until(f, "a condition that never holds", func() bool { return false })
		calls, failed := f.snapshot()
		if !failed || len(calls) != 2 || !strings.Contains(calls[1], "a condition that never holds") {
			t.Fatalf("calls = %q, want a dump and a failure naming the wait", calls)
		}
	})
}

// Context ends at the hang deadline with ErrHang, after a dump and a
// failure naming the wait; cancelled first, it fails nothing.
func TestContext(t *testing.T) {
	t.Run("fires", func(t *testing.T) {
		fc := newClock(base)
		f := newFake(t, base.Add(time.Hour), true)
		ctx, cancel := newWith(fc.clock(), f).Context(f, "the connections' stop")
		defer cancel()
		fc.fire <- base
		<-ctx.Done()
		if !errors.Is(context.Cause(ctx), ErrHang) {
			t.Fatalf("cause = %v, want ErrHang", context.Cause(ctx))
		}
		calls, failed := f.snapshot()
		if !failed || len(calls) != 2 || !strings.HasPrefix(calls[1], "error: testwait: the connections' stop:") {
			t.Fatalf("calls = %q, want a dump and an error naming the wait", calls)
		}
	})
	t.Run("cancelled", func(t *testing.T) {
		fc := newClock(base)
		f := newFake(t, base.Add(time.Hour), true)
		ctx, cancel := newWith(fc.clock(), f).Context(f, "a wait that ended")
		cancel()
		<-ctx.Done()
		fc.fire <- base // a timer that fires after the cancel is ignored
		if !errors.Is(context.Cause(ctx), context.Canceled) {
			t.Fatalf("cause = %v, want context.Canceled", context.Cause(ctx))
		}
		if calls, failed := f.snapshot(); failed || len(calls) != 0 {
			t.Fatalf("a cancelled context logged or failed: %q", calls)
		}
	})
}

// panicky is a test whose Deadline panics.
type panicky struct{ testing.TB }

func (panicky) Deadline() (time.Time, bool) { panic("another panic") }

// A panic of Deadline outside a bubble goes on; New swallows nothing.
func TestNewDeadlinePanicGoesOn(t *testing.T) {
	defer func() {
		if r := recover(); r != "another panic" {
			t.Fatalf("recovered %v, want the panic to go on", r)
		}
	}()
	New(panicky{t})
	t.Fatal("New returned from a Deadline that panicked")
}

// madeOutside is a Guard for a test with left of its deadline to go, made
// at base on a fixed clock outside any bubble, whose waits then run on the
// real clock: the bubble's, inside one.
func madeOutside(t *testing.T, f *fakeTB, left time.Duration) *Guard {
	t.Helper()
	made := realClock
	made.now = func() time.Time { return base }
	made.bubble = func(time.Time) bool { return false }
	f.deadline, f.hasDL = base.Add(left), true
	g := newWith(made, f)
	if g == nil {
		t.Fatal("newWith returned no Guard outside a bubble")
	}
	g.c = realClock
	return g
}

// R41, the owner's rulings of 2026-12-27: a Guard made before the bubble
// works inside it, on the fixed virtual budget (R41 (9)). With an hour left
// at New, an event a virtual second before the budget comes first, and a
// wait whose event never comes fires at exactly Epoch plus BubbleBudget,
// with the dump and a failure naming the wait; Until and Context likewise,
// with a minute and with under the grace left at New, as after slow earlier
// tests: the same virtual deadline whatever real time was left.
func TestGuardMadeOutsideWorksInBubble(t *testing.T) {
	t.Run("For", func(t *testing.T) {
		f := newFake(t, time.Time{}, false)
		g := madeOutside(t, f, time.Hour)
		synctest.Test(t, func(t *testing.T) {
			f.TB = t
			ch := make(chan int)
			go func() {
				time.Sleep(BubbleBudget - time.Second)
				ch <- 7
			}()
			if got := g.For(f, "an event before the deadline", ch); got != 7 {
				t.Errorf("For = %d, want 7", got)
			}
			if calls, failed := f.snapshot(); failed || len(calls) != 0 {
				t.Errorf("a wait that ended logged or failed: %q", calls)
			}
			g.For(f, "an event that never comes", make(chan struct{}))
			if at := time.Since(Epoch); at != BubbleBudget {
				t.Errorf("the guard fired at %v of virtual time, want %v", at, BubbleBudget)
			}
			calls, failed := f.snapshot()
			if !failed || len(calls) != 2 ||
				!strings.HasPrefix(calls[0], "log: testwait: an event that never comes: the hang deadline came; every goroutine's stack:") ||
				!strings.HasPrefix(calls[1], "fatal: testwait: an event that never comes: the awaited event never came") {
				t.Errorf("calls = %q, want a dump then a fatal naming the wait", calls)
			}
		})
	})
	for _, left := range []time.Duration{time.Minute, 3 * time.Second} {
		t.Run(fmt.Sprintf("Until, %v left at New", left), func(t *testing.T) {
			f := newFake(t, time.Time{}, false)
			g := madeOutside(t, f, left)
			synctest.Test(t, func(t *testing.T) {
				f.TB = t
				g.Until(f, "a condition that never holds", func() bool { return false })
				if at := time.Since(Epoch); at != BubbleBudget {
					t.Errorf("the guard fired at %v of virtual time, want %v", at, BubbleBudget)
				}
				if calls, failed := f.snapshot(); !failed || len(calls) != 2 || !strings.Contains(calls[1], "a condition that never holds") {
					t.Errorf("calls = %q, want a dump and a failure naming the wait", calls)
				}
			})
		})
	}
	t.Run("Context", func(t *testing.T) {
		f := newFake(t, time.Time{}, false)
		g := madeOutside(t, f, 3*time.Second)
		synctest.Test(t, func(t *testing.T) {
			f.TB = t
			done, stop := g.Context(f, "a stop that ended")
			stop()
			<-done.Done()
			synctest.Wait()
			if !errors.Is(context.Cause(done), context.Canceled) {
				t.Errorf("cause = %v, want context.Canceled", context.Cause(done))
			}
			if calls, failed := f.snapshot(); failed || len(calls) != 0 {
				t.Errorf("a cancelled context logged or failed: %q", calls)
			}
			ctx, cancel := g.Context(f, "the stop in the bubble")
			defer cancel()
			<-ctx.Done()
			if at := time.Since(Epoch); at != BubbleBudget || !errors.Is(context.Cause(ctx), ErrHang) {
				t.Errorf("the context ended at %v with %v, want %v with ErrHang", at, context.Cause(ctx), BubbleBudget)
			}
			synctest.Wait()
			if calls, failed := f.snapshot(); !failed || len(calls) != 2 || !strings.HasPrefix(calls[1], "error: testwait: the stop in the bubble:") {
				t.Errorf("calls = %q, want a dump and an error naming the wait", calls)
			}
			// Made once the bubble's deadline has come, a wait fires at once:
			// no more virtual time passes.
			late, stopLate := g.Context(f, "a wait after the deadline")
			defer stopLate()
			<-late.Done()
			synctest.Wait()
			if at := time.Since(Epoch); at != BubbleBudget || !errors.Is(context.Cause(late), ErrHang) {
				t.Errorf("the late context ended at %v with %v, want at once, %v, with ErrHang", at, context.Cause(late), BubbleBudget)
			}
			if calls, _ := f.snapshot(); len(calls) != 4 || !strings.HasPrefix(calls[3], "error: testwait: a wait after the deadline:") {
				t.Errorf("calls = %q, want a second dump and error naming the late wait", calls)
			}
		})
	})
}

// R41 (9), amended in P0 pass 4 (the owner's ruling "Pass 4: deterministic
// (Recommended)"): once a bubble's clock has passed Epoch plus BubbleBudget,
// a wait whose event is already there returns it on every run, and a wait
// with no event fails at once, with no more virtual time, naming the
// bubble's budget. A select over the ready event and the expired timer
// picked one at random and failed about half the runs.
func TestForReadyPastBudget(t *testing.T) {
	f := newFake(t, time.Time{}, false)
	g := madeOutside(t, f, time.Hour)
	synctest.Test(t, func(t *testing.T) {
		f.TB = t
		time.Sleep(BubbleBudget + time.Minute)
		for i := range 8 {
			ch := make(chan int, 1)
			ch <- i
			if got := g.For(f, "an event already there", ch); got != i {
				t.Errorf("For past the budget = %d, want %d", got, i)
			}
			closed := make(chan int)
			close(closed)
			g.For(f, "a channel already closed", closed)
			g.Until(f, "a condition that already holds", func() bool { return true })
		}
		if calls, failed := f.snapshot(); failed || len(calls) != 0 {
			t.Fatalf("a wait on an event already there failed past the budget: %q", calls)
		}
		g.For(f, "an event that is not there", make(chan struct{}))
		if at := time.Since(Epoch); at != BubbleBudget+time.Minute {
			t.Errorf("the wait with no event failed at %v of virtual time, want at once, %v", at, BubbleBudget+time.Minute)
		}
		calls, failed := f.snapshot()
		if !failed || len(calls) != 2 ||
			!strings.HasPrefix(calls[0], "log: testwait: an event that is not there: the hang deadline came; every goroutine's stack:") ||
			calls[1] != "fatal: testwait: an event that is not there: the awaited event never came before the hang deadline (the synctest bubble's budget, 10m0s of virtual time from its start)" {
			t.Errorf("calls = %q, want a dump then a fatal naming the wait and the bubble's budget", calls)
		}
	})
}

// The same on the real path, with the fake clock: the deadline has passed
// and the guard's timer has fired, yet an event already there is returned
// on every one of 20 waits; and Until, whose condition comes to hold while
// the timer fires, checks it once more and fails nothing. A wait with no
// event fails naming go test's -timeout.
func TestWaitReadyAtDeadline(t *testing.T) {
	t.Run("For", func(t *testing.T) {
		fc := newClock(base)
		fc.fire <- base
		f := newFake(t, base.Add(-time.Second), true)
		g := newWith(fc.clock(), f)
		for i := range 20 {
			ch := make(chan int, 1)
			ch <- i
			if got := g.For(f, "an event already there", ch); got != i {
				t.Fatalf("For at the deadline = %d, want %d", got, i)
			}
		}
		if calls, failed := f.snapshot(); failed || len(calls) != 0 {
			t.Fatalf("a wait on an event already there failed at the deadline: %q", calls)
		}
		g.For(f, "an event that is not there", make(chan struct{}))
		calls, failed := f.snapshot()
		if !failed || len(calls) != 2 ||
			calls[1] != "fatal: testwait: an event that is not there: the awaited event never came before the hang deadline (go test -timeout less 5s)" {
			t.Fatalf("calls = %q, want a dump then a fatal naming the wait and go test's -timeout", calls)
		}
	})
	t.Run("Until", func(t *testing.T) {
		fc := newClock(base)
		fc.fire <- base
		f := newFake(t, base.Add(time.Hour), true)
		n := 0
		newWith(fc.clock(), f).Until(f, "a condition that holds as the timer fires", func() bool { n++; return n > 1 })
		if calls, failed := f.snapshot(); failed || n != 2 {
			t.Fatalf("checks = %d, calls %q; want 2 and no failure", n, calls)
		}
	})
}

// A cancel that has begun when the hang deadline comes wins: the context
// ends with context.Canceled and fails nothing. The fake timer fires inside
// the cancel, after it has marked the context stopped and before it sets
// the cause, and synctest.Wait lets the guard's goroutine handle the fire
// before the cancel goes on.
func TestContextCancelBeforeHang(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		fc := newClock(base)
		c := fc.clock()
		c.timer = func(time.Duration) (<-chan time.Time, func() bool) {
			return fc.fire, func() bool {
				fc.fire <- base
				synctest.Wait()
				return true
			}
		}
		f := newFake(t, base.Add(time.Hour), true)
		ctx, cancel := newWith(c, f).Context(f, "a stop that began first")
		cancel()
		<-ctx.Done()
		if !errors.Is(context.Cause(ctx), context.Canceled) {
			t.Errorf("cause = %v, want context.Canceled", context.Cause(ctx))
		}
		if calls, failed := f.snapshot(); failed || len(calls) != 0 {
			t.Errorf("a context cancelled before the hang logged or failed: %q", calls)
		}
	})
}

// The child cases run in a copy of this test binary, with a real
// *testing.T: what a failing wait prints, what the guard asks for after a
// first hang and inside t.Cleanup, and the guard in and around a bubble.

const childEnv = "TESTWAIT_CHILD"

// fireNow is the real clock with timers that fire at once, recording each
// duration asked for, and now fixed at deadline less left when left > 0.
func fireNow(t *testing.T, left time.Duration) clock {
	c := realClock
	if left > 0 {
		deadline, ok := t.Deadline()
		if !ok {
			t.Fatal("the child has no deadline")
		}
		c.now = func() time.Time { return deadline.Add(-left) }
	}
	c.timer = func(d time.Duration) (<-chan time.Time, func() bool) {
		t.Logf("testwait-child: asked %v", d)
		ch := make(chan time.Time, 1)
		ch <- time.Time{}
		return ch, func() bool { return false }
	}
	return c
}

func TestChild(t *testing.T) {
	switch os.Getenv(childEnv) {
	case "hang":
		newWith(fireNow(t, 0), t).For(t, "the child's event", make(chan struct{}))
		t.Log("testwait-child: returned after a failure")
	case "after-hang-and-cleanup":
		t.Run("first", func(t *testing.T) {
			newWith(fireNow(t, 0), t).For(t, "the first hang", make(chan struct{}))
		})
		t.Run("second", func(t *testing.T) {
			newWith(fireNow(t, 3*time.Second), t).For(t, "the wait after a first hang", make(chan struct{}))
		})
		t.Run("cleanup", func(t *testing.T) {
			t.Cleanup(func() {
				newWith(fireNow(t, 2*time.Second), t).For(t, "the wait in t.Cleanup", make(chan struct{}))
			})
		})
	case "no-timeout":
		c := realClock
		c.timer = func(d time.Duration) (<-chan time.Time, func() bool) {
			t.Fatalf("a timer of %v was asked for under -timeout 0", d)
			return nil, nil
		}
		g := newWith(c, t)
		ch := make(chan struct{})
		close(ch)
		g.For(t, "an event under -timeout 0", ch)
		if d, limit := g.after(); limit {
			t.Fatalf("after = %v under -timeout 0, want no limit", d)
		}
		t.Log("testwait-child: no limit")
	case "bubble-hang":
		g := New(t)
		synctest.Test(t, func(t *testing.T) {
			g.For(t, "the bubble's event", make(chan struct{}))
		})
	case "new-in-bubble":
		synctest.Test(t, func(t *testing.T) {
			New(t)
			t.Log("testwait-child: New returned in the bubble")
		})
	default:
		t.Skip("run by the tests below, in a copy of this binary")
	}
}

func runChild(t *testing.T, mode string, timeout string) (string, error) {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestChild$", "-test.v", "-test.count=1", "-test.timeout="+timeout)
	cmd.Env = append(os.Environ(), childEnv+"="+mode)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func mustOrder(t *testing.T, out string, parts ...string) {
	t.Helper()
	at := 0
	for _, p := range parts {
		i := strings.Index(out[at:], p)
		if i < 0 {
			t.Fatalf("missing %q after byte %d in the child's output:\n%s", p, at, out)
		}
		at += i + len(p)
	}
}

// R41 (2), (3): a wait whose event never comes fails naming the wait,
// with every goroutine's stack (its own wait's frame among them) written
// before the failure, and never by go test's own timeout.
func TestChildHangDumpsThenFails(t *testing.T) {
	out, err := runChild(t, "hang", "1h")
	if err == nil {
		t.Fatalf("the child passed:\n%s", out)
	}
	mustOrder(t, out,
		"testwait-child: asked ",
		"testwait: the child's event: the hang deadline came; every goroutine's stack:",
		"goroutine ", "testwait.TestChild",
		"testwait: the child's event: the awaited event never came",
		"--- FAIL: TestChild")
	if strings.Contains(out, "returned after a failure") || strings.Contains(out, "test timed out") {
		t.Fatalf("the child went on past Fatalf, or go test's timeout fired:\n%s", out)
	}
}

// R41 (2): with less than the grace left, after a first hang in the same
// binary and inside t.Cleanup, the guard waits until the deadline itself,
// not at once, and still fails naming the wait.
func TestChildAfterHangAndCleanup(t *testing.T) {
	out, err := runChild(t, "after-hang-and-cleanup", "1h")
	if err == nil {
		t.Fatalf("the child passed:\n%s", out)
	}
	mustOrder(t, out,
		"testwait: the first hang: the awaited event never came",
		"testwait-child: asked 3s", "testwait: the wait after a first hang: the awaited event never came",
		"testwait-child: asked 2s", "testwait: the wait in t.Cleanup: the hang deadline came",
		"testwait: the wait in t.Cleanup: the awaited event never came")
	for _, sub := range []string{"first", "second", "cleanup"} {
		mustOrder(t, out, "--- FAIL: TestChild/"+sub+" ")
	}
}

// R41: -timeout 0 asks for no timer and waits without limit.
func TestChildNoTimeout(t *testing.T) {
	out, err := runChild(t, "no-timeout", "0")
	if err != nil {
		t.Fatalf("the child failed: %v\n%s", err, out)
	}
	mustOrder(t, out, "testwait-child: no limit", "--- PASS: TestChild")
}

// A Guard made before the bubble, with a real *testing.T, reports a wait
// whose event never comes, naming the wait, as soon as the bubble is
// durably blocked: the guard, not synctest's deadlock check.
func TestChildBubbleHang(t *testing.T) {
	out, err := runChild(t, "bubble-hang", "1h")
	if err == nil {
		t.Fatalf("the child passed:\n%s", out)
	}
	mustOrder(t, out,
		"testwait: the bubble's event: the hang deadline came; every goroutine's stack:",
		"testwait: the bubble's event: the awaited event never came", "--- FAIL: TestChild")
	if strings.Contains(out, "deadlock") || strings.Contains(out, "test timed out") {
		t.Fatalf("synctest's deadlock check or go test's timeout fired before the guard:\n%s", out)
	}
}

// R41, the misuse with a real *testing.T: New inside a bubble fails naming
// the misuse, not with testing's own t.Deadline panic, and does not return.
func TestChildNewInBubble(t *testing.T) {
	out, err := runChild(t, "new-in-bubble", "1h")
	if err == nil {
		t.Fatalf("the child passed:\n%s", out)
	}
	mustOrder(t, out,
		"testwait: New called inside a synctest bubble, where the test's deadline cannot be read: make the Guard before synctest.Test",
		"--- FAIL: TestChild")
	if strings.Contains(out, "t.Deadline called inside synctest bubble") || strings.Contains(out, "New returned in the bubble") {
		t.Fatalf("testing's Deadline panic came, or New returned after the misuse:\n%s", out)
	}
}
