// Package testwait is the tests' hang guard (0095-MADR T9, R41): a wait
// for an event that has no fixed bound of its own, so that no window of
// real time decides a test.
// Stability: internal
//
// A Guard is made by New, which reads the test's own deadline, t.Deadline(),
// which go test -timeout sets. A wait runs until its event comes or until
// that deadline less Grace. When less than Grace is left, as for a test
// after a first hang in the same binary or a wait inside t.Cleanup, it runs
// until the deadline itself, never failing at once. When it fires it writes
// every goroutine's stack to the test log, then fails naming the wait. With
// no deadline (-timeout 0, or a testing.TB without a Deadline method, such
// as *testing.B) it waits without limit.
//
// The package functions For, Until and Context make a Guard and wait in one
// call, for a wait outside a synctest bubble.
//
// Inside a bubble t.Deadline cannot be read (it panics), so New is called
// before synctest.Test and the Guard is passed in; New called on a bubble's
// clock fails the test naming that misuse, and so do the package functions:
//
//	g := testwait.New(t)
//	synctest.Test(t, func(t *testing.T) {
//		reply := g.For(t, "the reply", replies)
//	})
//
// On a bubble's clock the Guard's deadline is Epoch, where every bubble's
// clock starts, plus BubbleBudget, a fixed 10 minutes of virtual time: one
// deadline for every wait in the bubble, counted from its start, whatever
// real time the test had left when New ran or has left at the wait. The
// grace, which keeps the guard ahead of go test's real timeout panic, does
// not apply to it: a wait fires at that deadline exactly, and its failure
// names the bubble's budget. An event that is already there when a wait
// starts is returned whatever the clock says, so once the bubble's clock
// has passed the deadline a wait returns an event that has come and fails
// at once only when none has (0095-MADR R41 (9), amended in P0 pass 4).
// A Guard made with no deadline waits without limit inside a bubble too. The bubble's clock moves only when every
// goroutine in it is durably blocked, so a wait whose event never comes is
// reported, naming the wait, as soon as the bubble blocks, after any earlier
// timer of the code under test. Inside a bubble the guard's deadline does
// not depend on real time; a bubble that never blocks is stopped by go
// test's own -timeout.
//
// For and Until fail with Fatalf, so they are called from the test's own
// goroutine or from t.Cleanup; Context fails with Errorf, from any
// goroutine. Only acptest, mcptest and _test.go files import this package
// (archtest rule 16).
package testwait

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

// Grace is how long before the test's deadline a wait fires, so that its
// failure and its stack dump come before go test's own timeout panic.
const Grace = 5 * time.Second

// BubbleBudget is the virtual time a wait on a synctest bubble's clock
// gets, counted from Epoch: go test's default -timeout. It is fixed, so no
// real time sets a deadline inside a bubble (0095-MADR R41 (9)).
const BubbleBudget = 10 * time.Minute

// PollInterval is how often Until checks its condition.
const PollInterval = 10 * time.Millisecond

// Epoch is where every synctest bubble's clock starts: midnight UTC
// 2000-01-01 (the testing/synctest documentation).
var Epoch = time.Date(2000, time.January, 1, 0, 0, 0, 0, time.UTC)

// ErrHang is the cause of a Context that reached the hang deadline.
var ErrHang = errors.New("testwait: the hang deadline came")

// What set a wait's deadline, as its failure names it: the test's own
// deadline outside a bubble, the fixed virtual budget on a bubble's clock.
var (
	realDeadline   = fmt.Sprintf("go test -timeout less %v", Grace)
	bubbleDeadline = fmt.Sprintf("the synctest bubble's budget, %v of virtual time from its start", BubbleBudget)
)

// clock is the guard's view of time; tests of this package replace it.
type clock struct {
	now    func() time.Time
	bubble func(now time.Time) bool
	timer  func(d time.Duration) (c <-chan time.Time, stop func() bool)
	tick   func(d time.Duration) <-chan time.Time
}

var realClock = clock{
	now:    time.Now,
	bubble: onBubbleClock,
	timer: func(d time.Duration) (<-chan time.Time, func() bool) {
		t := time.NewTimer(d)
		return t.C, t.Stop
	},
	tick: time.After,
}

// onBubbleClock reports whether now, a time.Now reading, was read on a
// synctest bubble's clock. time.Now carries a monotonic clock reading,
// which Time.String shows as a final "m=" field, except inside a bubble,
// where the runtime leaves it out.
func onBubbleClock(now time.Time) bool {
	return !strings.Contains(now.String(), " m=")
}

type deadliner interface {
	Deadline() (time.Time, bool)
}

// Guard is a hang guard holding one test's deadline, read by New outside
// any synctest bubble. Its waits run outside or inside a bubble.
type Guard struct {
	c        clock
	limit    bool      // false: no deadline, so waits have no limit
	deadline time.Time // the real deadline
}

// New reads tb's deadline and returns a Guard for waits outside or inside
// a synctest bubble. Called inside a bubble, where the deadline cannot be
// read, it fails tb naming the misuse.
func New(tb testing.TB) *Guard {
	tb.Helper()
	return newWith(realClock, tb)
}

func newWith(c clock, tb testing.TB) *Guard {
	tb.Helper()
	now := c.now()
	if c.bubble(now) {
		tb.Fatalf("testwait: New called inside a synctest bubble, where the test's deadline cannot be read: make the Guard before synctest.Test and pass it in (0095-MADR R41)")
		return nil
	}
	g := &Guard{c: c}
	d, ok := tb.(deadliner)
	if !ok {
		return g
	}
	deadline, ok := d.Deadline()
	if !ok {
		return g
	}
	g.limit, g.deadline = true, deadline
	return g
}

// after is how long from now a wait lets pass, and false when it waits
// without limit: the deadline less Grace, or the deadline itself when less
// than Grace is left, or zero once it has passed. On a bubble's clock the
// deadline is Epoch plus BubbleBudget, with no grace.
func (g *Guard) after() (time.Duration, bool) {
	d, ok, _ := g.window()
	return d, ok
}

// window is after, and what set the deadline, which a failure names.
func (g *Guard) window() (time.Duration, bool, string) {
	if !g.limit {
		return 0, false, ""
	}
	now := g.c.now()
	if g.c.bubble(now) {
		return max(Epoch.Add(BubbleBudget).Sub(now), 0), true, bubbleDeadline
	}
	left := g.deadline.Sub(now)
	switch {
	case left > Grace:
		return left - Grace, true, realDeadline
	case left > 0:
		return left, true, realDeadline
	default:
		return 0, true, realDeadline
	}
}

// arm starts the guard's timer, and returns what set its deadline; a nil
// channel never fires.
func (g *Guard) arm() (<-chan time.Time, func() bool, string) {
	d, ok, by := g.window()
	if !ok {
		return nil, func() bool { return false }, ""
	}
	fire, stop := g.c.timer(d)
	return fire, stop, by
}

// stacks is every goroutine's stack.
func stacks() []byte {
	buf := make([]byte, 1<<16)
	for {
		n := runtime.Stack(buf, true)
		if n < len(buf) {
			return buf[:n]
		}
		buf = make([]byte, 2*len(buf))
	}
}

func dump(tb testing.TB, what string) {
	tb.Helper()
	tb.Logf("testwait: %s: the hang deadline came; every goroutine's stack:\n%s", what, stacks())
}

// fail writes every goroutine's stack, then fails tb naming the wait and
// by, what set its deadline.
func fail(tb testing.TB, what, by string) {
	tb.Helper()
	dump(tb, what)
	tb.Fatalf("testwait: %s: the awaited event never came before the hang deadline (%s)", what, by)
}

// For waits until ch yields a value, or is closed, and returns what it
// yields (the zero value once closed). At the hang deadline it writes
// every goroutine's stack and fails tb naming what. A value or close that
// is already there is returned first, so a deadline that has passed fails
// the wait only when ch has nothing ready: a select over a ready ch and an
// expired timer would pick one at random.
func (g *Guard) For[T any](tb testing.TB, what string, ch <-chan T) T {
	tb.Helper()
	fire, stop, by := g.arm()
	defer stop()
	select {
	case v := <-ch:
		return v
	default:
	}
	select {
	case v := <-ch:
		return v
	case <-fire:
		fail(tb, what, by)
		var zero T
		return zero
	}
}

// For is New(tb).For(tb, what, ch), for a wait outside a synctest bubble.
func For[T any](tb testing.TB, what string, ch <-chan T) T {
	tb.Helper()
	g := New(tb)
	if g == nil {
		var zero T
		return zero
	}
	return g.For(tb, what, ch)
}

// Until checks cond every PollInterval until it holds. At the hang
// deadline it checks cond once more, and only if it still does not hold
// writes every goroutine's stack and fails tb naming what.
func (g *Guard) Until(tb testing.TB, what string, cond func() bool) {
	tb.Helper()
	fire, stop, by := g.arm()
	defer stop()
	for !cond() {
		select {
		case <-fire:
			if cond() {
				return
			}
			fail(tb, what, by)
			return
		case <-g.c.tick(PollInterval):
		}
	}
}

// Until is New(tb).Until(tb, what, cond), for a wait outside a synctest
// bubble.
func Until(tb testing.TB, what string, cond func() bool) {
	tb.Helper()
	if g := New(tb); g != nil {
		g.Until(tb, what, cond)
	}
}

// Context returns a context for code under test that takes one, which
// ends at the hang deadline with cause ErrHang; it then writes every
// goroutine's stack and marks tb failed naming what. The cancel function,
// which tb's cleanup also calls, ends it without failing. The context
// derives from context.Background, not from tb's, so that it outlives the
// test body and serves a wait inside t.Cleanup. A cancel that has begun
// when the deadline comes wins: the context then ends with
// context.Canceled and fails nothing, never with ErrHang.
func (g *Guard) Context(tb testing.TB, what string) (context.Context, context.CancelFunc) {
	tb.Helper()
	ctx, cancelCause := context.WithCancelCause(context.Background())
	fire, stopTimer, by := g.arm()
	var (
		mu      sync.Mutex
		stopped bool
		once    sync.Once
	)
	done := make(chan struct{})
	go func() {
		select {
		case <-fire:
			mu.Lock()
			if !stopped {
				dump(tb, what)
				tb.Errorf("testwait: %s: the awaited event never came before the hang deadline (%s)", what, by)
				cancelCause(ErrHang)
			}
			mu.Unlock()
		case <-done:
		}
	}()
	cancel := func() {
		mu.Lock()
		stopped = true
		mu.Unlock()
		once.Do(func() {
			stopTimer()
			close(done)
			cancelCause(context.Canceled)
		})
	}
	tb.Cleanup(cancel)
	return ctx, cancel
}

// Context is New(tb).Context(tb, what), for a wait outside a synctest
// bubble. After New fails tb, it returns a context already cancelled.
func Context(tb testing.TB, what string) (context.Context, context.CancelFunc) {
	tb.Helper()
	g := New(tb)
	if g == nil {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		return ctx, cancel
	}
	return g.Context(tb, what)
}
