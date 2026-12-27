package mcpclient

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/maccavelli/gobble-cli/internal/proctree"
	"github.com/maccavelli/gobble-cli/internal/testwait"
	"github.com/maccavelli/gobble-cli/mcpclient/mcptest"
)

// startFixture connects to the stdio fixture in mode (an extra variable
// set to "1", or none) and returns the manager and the pid file.
func startFixture(t *testing.T, mode string) (*Manager, string) {
	t.Helper()
	return startFixtureWith(t, mode, Options{})
}

// startFixtureWith is startFixture with the manager's options.
func startFixtureWith(t *testing.T, mode string, o Options) (*Manager, string) {
	t.Helper()
	pids := filepath.Join(t.TempDir(), "pids")
	extra := []Pair{{Name: mcptest.EnvPIDs, Value: pids}}
	if mode != "" {
		extra = append(extra, Pair{Name: mode, Value: "1"})
	}
	m := Start(t.Context(), []Server{stdioFixture(t, "fx", extra...)}, o)
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	if err := m.Wait(ctx); err != nil {
		t.Fatal(err)
	}
	if st := m.Statuses()[0]; st.State != StateConnected {
		t.Fatalf("fixture %s: %s", st.State, st.Error)
	}
	return m, pids
}

// readPIDs is the server's and its child's pid.
func readPIDs(t *testing.T, path string) (server, child int) {
	t.Helper()
	b, err := os.ReadFile(path) //nolint:gosec // G304: the test's own file
	if err != nil {
		t.Fatal(err)
	}
	f := strings.Fields(string(b))
	if len(f) != 2 {
		t.Fatalf("pid file %q", b)
	}
	server, err = strconv.Atoi(f[0])
	if err == nil {
		child, err = strconv.Atoi(f[1])
	}
	if err != nil {
		t.Fatal(err)
	}
	return server, child
}

// allGone waits until each pid has exited; the hang guard names a pid that
// never does (0095-MADR R15, R18).
func allGone(t *testing.T, pids map[string]int) {
	t.Helper()
	for name, pid := range pids {
		testwait.Until(t, fmt.Sprintf("the %s (pid %d) to exit after Close", name, pid), func() bool { return !alive(pid) })
	}
}

// stopClock is a fake clock for a server's stop that records the duration
// of each timer made on it, so that a test asserts which stop timings the
// stop used, not how long Close took (0095-MADR R18, R24).
type stopClock struct {
	proctree.FakeClock
	mu sync.Mutex
	ds []time.Duration
}

func (c *stopClock) NewTimer(d time.Duration) proctree.Timer {
	c.mu.Lock()
	c.ds = append(c.ds, d)
	c.mu.Unlock()
	return c.FakeClock.NewTimer(d)
}

// timers is the duration of each timer made so far, in order.
func (c *stopClock) timers() []time.Duration {
	c.mu.Lock()
	defer c.mu.Unlock()
	return slices.Clone(c.ds)
}

// pending waits until a timer is pending on c; the hang guard names what.
func (c *stopClock) pending(t *testing.T, what string) {
	t.Helper()
	ready := make(chan struct{})
	go func() {
		c.WaitTimers(1)
		close(ready)
	}()
	testwait.For(t, what, ready)
}

// newStopClock sets a stopClock for the rest of the test. Set it after the
// fixture has started, so that only the stop runs on it.
func newStopClock(t *testing.T) *stopClock {
	t.Helper()
	c := &stopClock{}
	t.Cleanup(proctree.SetClock(c))
	return c
}

// driveStubbornStop drives the stop of a server that ignores stdin's end
// and SIGTERM on c: the StopGrace after stdin closes, then on Unix the
// ladder's grace after SIGTERM, each advanced by exactly the timing given
// once it is the one timer pending, after checking that the stop asked for
// it. The wait after SIGKILL, or after Windows terminates the job, is left
// to the processes' real end.
func driveStubbornStop(t *testing.T, c *stopClock, grace, timeout time.Duration) {
	t.Helper()
	want := []time.Duration{grace}
	if runtime.GOOS != "windows" { // Windows terminates the job: no grace after it
		want = append(want, timeout)
	}
	for i, d := range want {
		c.pending(t, fmt.Sprintf("the stop's timer %d (%v)", i+1, d))
		if got := c.timers(); len(got) != i+1 || got[i] != d {
			t.Fatalf("[R18] the stop's timers are %v, want %v first", got, want)
		}
		c.Advance(d)
	}
}

// checkLaddered checks, on Unix, that the server's group got SIGTERM,
// SIGCONT, then SIGKILL, before its reap.
func checkLaddered(t *testing.T, r *trees, server int) {
	t.Helper()
	if runtime.GOOS == "windows" {
		return
	}
	if evs := of(r.list(), server); !laddered(evs) {
		t.Fatalf("[R18] the stubborn server's group was not laddered: %v", evs)
	}
}

// A server that ignores SIGTERM and stdin's end, and its child that ignores
// SIGTERM, are both gone after Close: SIGKILL to the group on Unix, the job
// on Windows (0002-PLAN Phase 8; 0005-PLAN F8's line). The stop runs on a
// fake clock: Pi's timings are the ones it waits out (0095-MADR R18).
func TestStopStubbornServer(t *testing.T) {
	m, pids := startFixture(t, mcptest.EnvStubborn)
	server, child := readPIDs(t, pids)
	c, r, got := newStopClock(t), recordTrees(t), steps(t)
	closed := make(chan error, 1)
	go func() { closed <- m.Close() }()
	driveStubbornStop(t, c, stdinGrace, closeTimeout)
	if err := testwait.For(t, "Close of the stubborn server", closed); err != nil {
		t.Fatal(err)
	}
	if s := got(); !slices.Equal(s, []string{"close-stdin", "stop-tree"}) {
		t.Fatalf("[R18] the stop's steps %q, want close-stdin then stop-tree", s)
	}
	checkLaddered(t, r, server)
	allGone(t, map[string]int{"server": server, "child": child})
}

// The stop timings are options: a stubborn server, which ignores stdin's
// end and SIGTERM, is stopped after StopGrace (and on Unix StopTimeout),
// not after Pi's 500 ms grace (0018-MADR D17). On Windows the terminate
// closes the job, so the grace alone decides. The stop runs on a fake
// clock: the timers it makes are the options' (0095-MADR R18).
func TestStopGraceOption(t *testing.T) {
	const grace, timeout = 10 * time.Millisecond, 20 * time.Millisecond
	m, pids := startFixtureWith(t, mcptest.EnvStubborn, Options{StopGrace: grace, StopTimeout: timeout})
	server, child := readPIDs(t, pids)
	c, r := newStopClock(t), recordTrees(t)
	closed := make(chan error, 1)
	go func() { closed <- m.Close() }()
	driveStubbornStop(t, c, grace, timeout)
	if err := testwait.For(t, "Close of the stubborn server with the options", closed); err != nil {
		t.Fatal(err)
	}
	checkLaddered(t, r, server)
	allGone(t, map[string]int{"server": server, "child": child})
}

// A server that exits on stdin's end leaves no child running: the group is
// told once the server has exited, or the job is closed.
func TestStopLeavesNoOrphan(t *testing.T) {
	m, pids := startFixture(t, mcptest.EnvOrphan)
	server, child := readPIDs(t, pids)
	start := time.Now()
	if err := m.Close(); err != nil {
		t.Fatal(err)
	}
	t.Logf("Close took %v", time.Since(start))
	allGone(t, map[string]int{"server": server, "child": child})
}

// A server that exits on stdin's end is stopped within the grace, with no
// error: on a fake clock that never moves, Close returns, so the stop never
// waited its grace out (0095-MADR R18).
func TestStopPoliteServer(t *testing.T) {
	m, _ := startFixture(t, "")
	c, got := newStopClock(t), steps(t)
	closed := make(chan error, 1)
	go func() { closed <- m.Close() }()
	if err := testwait.For(t, "Close of the polite server, its grace never passing", closed); err != nil {
		t.Fatal(err)
	}
	if ds := c.timers(); len(ds) == 0 || ds[0] != stdinGrace {
		t.Fatalf("[R18] the stop's timers are %v, want the %v grace first", ds, stdinGrace)
	}
	if s := got(); !slices.Equal(s, []string{"close-stdin", "stop-tree"}) {
		t.Fatalf("[R18] the stop's steps %q, want close-stdin then stop-tree", s)
	}
}

// The stop timings' defaults are internal/config's mcp.stopGraceMs (500)
// and mcp.stopTimeoutMs (2000): a change here, or there, fails one of the
// two tests (0018-PLAN P2 deviation 5).
func TestStopDefaults(t *testing.T) {
	if stdinGrace != 500*time.Millisecond || closeTimeout != 2*time.Second {
		t.Fatalf("stdinGrace %v, closeTimeout %v; internal/config's mcp.stopGraceMs and mcp.stopTimeoutMs say 500ms and 2s", stdinGrace, closeTimeout)
	}
}
