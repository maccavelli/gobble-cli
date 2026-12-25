package acpserver

import (
	"context"
	"errors"
	"io"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	acp "github.com/maccavelli/acp-go-sdk2"
	"github.com/maccavelli/acp-go-sdk2/agentproc"

	"github.com/maccavelli/gobble-cli/acpclient"
	"github.com/maccavelli/gobble-cli/llm/llmtest"
	"github.com/maccavelli/gobble-cli/session/jsonl"
)

// The client's exit with a deaf minion (0089-MADR L21, BR79; restated by
// P5c pass 3b's stop 1, "Restate as an acpserver test (Recommended)"): Serve
// driven through acpclient.Start, which runs it through agentproc.InProcess
// with a Grace of acpclient's closeTimeout / 2, as gobble's CLI does. The
// minion tool is offered through Options.onNew, which only this package's
// tests can set.
//
// Every leg runs in real time, outside a testing/synctest bubble ("Production
// change + real time", L21's and BR79's 2026-12-24 notes), so the abandoned
// run's tail is awaited as a real tail. No wall-clock deadline decides a leg:
// Conn.Close runs on its own goroutine and the leg waits for its result on a
// channel; the checks are on outcomes, never on elapsed time; the deaf call is
// let go through a channel; the run's tail is awaited on the afterNodeEnd
// hook's channel for its id, with no sleep and no polling. The timers that run
// are production's own (exitWait against the runner's grace). A hang is the
// go test -timeout's to name.

// printCloseWait is print mode's bound on its session/close
// (internal/cli/print.go closeWait; 0089-MADR L21).
const printCloseWait = 2 * time.Second

// TestClientExit_0089: Conn.Close with a minion whose tool ignores its
// context returns nil, wrapping none of agentproc.ErrTerminated, ErrKilled or
// ErrAbandoned: Agent.Close's one deadline, exitWait, is shorter than the
// runner's grace (0089-MADR L21, MR2). Each leg lets its deaf call go and
// waits for the run's tail before it returns (BR79, BR111).
func TestClientExit_0089(t *testing.T) {
	t.Run("deaf_minion_closes_clean", func(t *testing.T) { clientExitDeaf(t, false) })
	t.Run("print_mode_close", func(t *testing.T) { clientExitDeaf(t, true) })
}

// clientFixture is a bgFixture served through Serve under acpclient.Start,
// its root opened through the client.
type clientFixture struct {
	*bgFixture
	conn *acpclient.Conn
	sess *acpclient.Session
	// nodeEnds carries the id of each run whose node has ended, sent by the
	// afterNodeEnd hook (BR89) on the run's goroutine.
	nodeEnds chan acp.SessionId
	// tails closes one channel per run id at the same hook, so the leg's
	// outer wait can be made after the exit's own (BR79).
	tails *tailSet
	// closeOnce closes conn once, the leg's close or the cleanup's.
	closeOnce sync.Once
	closeErr  error
}

// close is Conn.Close, once.
func (f *clientFixture) close() error {
	f.closeOnce.Do(func() { f.closeErr = f.conn.Close() })
	return f.closeErr
}

// newClientBG starts Serve under acpclient.Start with opts and the
// bgFixture's provider and tools, the minion tool offered and the hook
// afterNodeEnd set, and opens the root through the client.
func newClientBG(t *testing.T, row string, opts Options) *clientFixture {
	t.Helper()
	b := &bgFixture{probes: map[string]*probe{}, hold: newHoldTool()}
	opts = servedOpts(b, opts)
	nodeEnds := make(chan acp.SessionId, 16)
	tails := &tailSet{}
	var ag atomic.Pointer[Agent]
	opts.onNew = func(a *Agent) {
		a.offerMinions = true
		a.afterNodeEnd = func(r *minionRun) {
			tails.ended(r.id)
			nodeEnds <- r.id
		}
		ag.Store(a)
	}
	serve := func(ctx context.Context, in io.Reader, out io.Writer) error {
		return Serve(ctx, in, out, ServeOptions{Agent: opts})
	}
	conn, err := acpclient.Start(t.Context(), serve, acpclient.Options{Name: "test"})
	if err != nil {
		t.Fatalf("[%s] acpclient.Start: %v", row, err)
	}
	f := &clientFixture{bgFixture: b, conn: conn, nodeEnds: nodeEnds, tails: tails}
	t.Cleanup(func() { _ = f.close() })
	sess, err := conn.NewSession(t.Context(), t.TempDir(), func(acpclient.Update) {})
	if err != nil {
		t.Fatalf("[%s] the root's session/new: %v", row, err)
	}
	f.sess = sess
	b.minionFixture = &minionFixture{a: ag.Load(), scripts: map[string]*llmtest.Script{}}
	b.root = b.session(acp.SessionId(sess.ID()))
	if b.root == nil {
		t.Fatalf("[%s] the root %s is not live after its session/new", row, sess.ID())
	}
	return f
}

// nodeEndOf waits on the afterNodeEnd hook's channel until run id's node has
// ended: with BR111 the node's End is the whole tail of a run that left no
// terminal, so no deadline variable is read after it (BR72, BR79).
func (f *clientFixture) nodeEndOf(id acp.SessionId) {
	for got := range f.nodeEnds {
		if got == id {
			return
		}
	}
}

// tailSet holds one channel per run id, closed once that run's node has
// ended (the afterNodeEnd hook, BR89), so a wait for a run's tail can be made
// more than once.
type tailSet struct {
	mu sync.Mutex
	ch map[acp.SessionId]chan struct{}
}

// of is run id's channel, made on first use.
func (s *tailSet) of(id acp.SessionId) chan struct{} {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.ch == nil {
		s.ch = map[acp.SessionId]chan struct{}{}
	}
	c, ok := s.ch[id]
	if !ok {
		c = make(chan struct{})
		s.ch[id] = c
	}
	return c
}

// ended closes run id's channel; the hook calls it once per run.
func (s *tailSet) ended(id acp.SessionId) { close(s.of(id)) }

// closeAsync is Conn.Close on its own goroutine, its result on the returned
// channel.
func (f *clientFixture) closeAsync() <-chan error {
	out := make(chan error, 1)
	go func() { out <- f.close() }()
	return out
}

// runnerErrs are the runner's errors Conn.Close must not wrap (L21, MR2).
var runnerErrs = []error{agentproc.ErrTerminated, agentproc.ErrKilled, agentproc.ErrAbandoned}

// clientExitDeaf: a background minion of the root whose model call ignores
// its context, on a session/jsonl store in t.TempDir. With printMode the
// client first makes print mode's close, session/close bounded by
// printCloseWait, whose error print mode only warns of; then Conn.Close
// returns nil, wrapping none of the runner's errors. The deaf call is then let
// go and the run's tail waited for, so its own log is closed by its own close
// before t.TempDir's cleanup (BR79, BR72's rule, BR111).
//
// The exit runs in the subtest "exit", which sets the deadlines and waits for
// the run's tail before it returns, so its cleanups, the deadlines' restores
// among them, run after that tail. The leg then waits for the same tail
// again: no run of the leg outlives it, so a tail that the subtest failed to
// wait for reads its deadline while the leg still runs, and the race
// detector's report lands inside the leg ("race detected during execution of
// test"), not after the last test (BR79's plant, P5c pass 3b2's finish,
// "Probe a leg change").
func clientExitDeaf(t *testing.T, printMode bool) {
	var (
		f   *clientFixture
		run *minionRun
	)
	t.Run("exit", func(t *testing.T) {
		// The production deadlines, set so their restore is the test's write
		// that a run's tail must not race (BR79).
		setCloseWait(t, 5*time.Second)
		setExitWait(t, 1500*time.Millisecond)
		st := jsonl.New(t.TempDir(), jsonl.Options{})
		f = newClientBG(t, "L21", Options{Store: st})
		s2 := f.minion("s2", llmtest.Text("late"))
		release := s2.holdDeaf(1)
		t.Cleanup(release)
		run = f.startRun(t, f.root, 1)
		<-s2.reached(1)
		if printMode {
			ctx, cancel := context.WithTimeout(context.WithoutCancel(t.Context()), printCloseWait)
			_ = f.sess.Close(ctx) //nolint:errcheck // print mode only warns of its error
			cancel()
		}
		if err := <-f.closeAsync(); err != nil {
			for _, want := range runnerErrs {
				if errors.Is(err, want) {
					t.Errorf("[L21,MR2] Conn.Close wraps %v", want)
				}
			}
			t.Errorf("[L21,MR2] Conn.Close = %v, want nil: Serve returns inside the runner's first step", err)
		}
		release()
		<-run.Done()
		f.nodeEndOf(run.id) // the run's whole tail, BR111's no-deadline release after it (BR79)
	})
	if f != nil && run != nil {
		<-f.tails.of(run.id) // no run of the leg outlives it (BR79)
	}
}
