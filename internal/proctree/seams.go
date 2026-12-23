package proctree

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// The shared bounds (0087-MADR, the pass-5 note): a stopped command's
// grace between SIGTERM and SIGKILL (0005-PLAN F1b, the owner's decision
// 3), and how long a stopped tree's pipes, and the ladder's last wait,
// stay open after it.
const (
	KillGrace = 3 * time.Second
	WaitDelay = 2 * time.Second
)

// Timer is a timer on the clock SetClock sets: C fires once, at its
// time; Stop prevents that and reports whether it did.
type Timer interface {
	C() <-chan time.Time
	Stop() bool
}

// Clock makes the timers of the ladder, of a client terminal's bounds and
// of an MCP server's stop (0087-MADR R54, R9, R11). It is a test seam:
// production runs on the real clock.
type Clock interface {
	NewTimer(d time.Duration) Timer
}

type realClock struct{}

type realTimer struct{ t *time.Timer }

func (realClock) NewTimer(d time.Duration) Timer { return realTimer{time.NewTimer(d)} }
func (r realTimer) C() <-chan time.Time          { return r.t.C }
func (r realTimer) Stop() bool                   { return r.t.Stop() }

var clock atomic.Pointer[Clock]

// NewTimer is a timer of d on the clock set.
func NewTimer(d time.Duration) Timer {
	if c := clock.Load(); c != nil {
		return (*c).NewTimer(d)
	}
	return realClock{}.NewTimer(d)
}

// SetClock makes c the clock of every timer made after it, nil the real
// one, and returns what restores the clock it replaced. Only a test sets
// it, and never in parallel with another test that runs a timer.
func SetClock(c Clock) (restore func()) {
	var p *Clock
	if c != nil {
		p = &c
	}
	old := clock.Swap(p)
	return func() { clock.Store(old) }
}

// FakeClock is a Clock that moves only when a test advances it. Its zero
// value is ready to use.
type FakeClock struct {
	mu     sync.Mutex
	cond   *sync.Cond
	now    time.Duration
	timers []*fakeTimer
}

type fakeTimer struct {
	c       *FakeClock
	at      time.Duration
	ch      chan time.Time
	stopped bool
	fired   bool
}

// NewTimer is a timer that fires once the clock has advanced d.
func (c *FakeClock) NewTimer(d time.Duration) Timer {
	c.mu.Lock()
	defer c.mu.Unlock()
	t := &fakeTimer{c: c, at: c.now + d, ch: make(chan time.Time, 1)}
	if d <= 0 {
		t.fire()
		return t
	}
	c.timers = append(c.timers, t)
	c.wake()
	return t
}

// Advance moves the clock by d and fires every timer then due.
func (c *FakeClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now += d
	c.timers = slices.DeleteFunc(c.timers, func(t *fakeTimer) bool {
		if t.at > c.now {
			return false
		}
		t.fire()
		return true
	})
}

// WaitTimers blocks until at least n timers are pending: made, not yet
// fired and not stopped. A test calls it before Advance, so that the timer
// it means to fire exists.
func (c *FakeClock) WaitTimers(n int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for len(c.timers) < n {
		c.waiter().Wait()
	}
}

func (c *FakeClock) waiter() *sync.Cond {
	if c.cond == nil {
		c.cond = sync.NewCond(&c.mu)
	}
	return c.cond
}

func (c *FakeClock) wake() {
	if c.cond != nil {
		c.cond.Broadcast()
	}
}

func (t *fakeTimer) fire() {
	t.fired = true
	t.ch <- time.Unix(0, 0).Add(t.at)
}

func (t *fakeTimer) C() <-chan time.Time { return t.ch }

func (t *fakeTimer) Stop() bool {
	t.c.mu.Lock()
	defer t.c.mu.Unlock()
	if t.fired || t.stopped {
		return false
	}
	t.stopped = true
	t.c.timers = slices.DeleteFunc(t.c.timers, func(o *fakeTimer) bool { return o == t })
	return true
}

// Event is one step a tree's stop took, for a test's recording hook. Op
// is "group" (a signal to the tree's process group, Pid its id), "leader"
// (a signal to the leader alone, through its process), "recheck" (a
// member re-read at once before a per-member signal), "member" (that
// signal), "grace" (the grace begun after SIGTERM), "wait" (the wait
// begun after SIGKILL; on Windows, after the job is terminated), "exit"
// (the leader's exit seen, unreaped), "reap" (the leader reaped), and on
// Windows "freeze" (the job frozen), "list" (its members listed),
// "snapshot" (a member held, Pid its id) and "job" (the job terminated).
// Sig names the signal of a signal step, such as "SIGTERM".
type Event struct {
	Op  string
	Pid int
	Sig string
}

var hook atomic.Pointer[func(Event)]

// SetHook makes h the recording hook every tree calls at each step, nil
// for none, and returns what restores the hook it replaced. Only a test
// sets it, and h must not block a step it does not mean to hold.
func SetHook(h func(Event)) (restore func()) {
	var p *func(Event)
	if h != nil {
		p = &h
	}
	old := hook.Swap(p)
	return func() { hook.Store(old) }
}

func emit(e Event) {
	if h := hook.Load(); h != nil {
		(*h)(e)
	}
}

// Report is what End did not do, as a value its caller reads (0087-MADR
// R73: the log line is written from P2, where its carrier is). Err is the
// leader's wait error, nil when the reap continues off the call.
// Unsignalled are the members of another user a group signal could not
// reach (R41, R83). NoHandle are the members of a Windows job that could
// not be opened, so End neither waited on them nor ended them by pid (R99).
// ListErr is why the group, a member of it, or a Windows job could not be
// listed (R82, R98, R99). Survivors are the processes that had not exited
// WaitDelay after SIGKILL, or on Windows after the job was terminated (R84,
// R92, R97): the reap goes on off the call.
type Report struct {
	Err         error
	Unsignalled []int
	NoHandle    []int
	ListErr     error
	Survivors   []int
}

// String is the report's text for a result, "" when there is nothing to
// say.
func (r Report) String() string {
	var parts []string
	if len(r.Survivors) > 0 {
		parts = append(parts, "the command's processes "+pids(r.Survivors)+" did not exit after SIGKILL")
	}
	if len(r.Unsignalled) > 0 {
		parts = append(parts, "processes "+pids(r.Unsignalled)+" of another user were not signalled")
	}
	if len(r.NoHandle) > 0 {
		parts = append(parts, "processes "+pids(r.NoHandle)+" could not be opened, so were not waited on")
	}
	if r.ListErr != nil {
		parts = append(parts, fmt.Sprintf("the command's process group could not be listed: %v", r.ListErr))
	}
	return strings.Join(parts, "; ")
}

// addPid adds p to ps once.
func addPid(ps []int, p int) []int {
	if slices.Contains(ps, p) {
		return ps
	}
	return append(ps, p)
}

func pids(ps []int) string {
	s := make([]string, len(ps))
	for i, p := range ps {
		s[i] = strconv.Itoa(p)
	}
	return strings.Join(s, ", ")
}
