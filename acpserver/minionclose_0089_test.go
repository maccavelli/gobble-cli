package acpserver

import (
	"context"
	"fmt"
	"iter"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	acp "github.com/maccavelli/acp-go-sdk2"

	"github.com/maccavelli/gobble-cli/llm"
	"github.com/maccavelli/gobble-cli/llm/llmtest"
	"github.com/maccavelli/gobble-cli/llm/provider"
	"github.com/maccavelli/gobble-cli/session"
	"github.com/maccavelli/gobble-cli/session/jsonl"
	"github.com/maccavelli/gobble-cli/session/jsonl/jsonltest"
	"github.com/maccavelli/gobble-cli/subagent"
)

// P5b's closes (0089-MADR "Closes and app exit"; 0089-PLAN P5b): a root's
// session/close through Tree.Shutdown with one deadline, its runs abandoned
// past it and sealed out of its log, a minion's own close at its Ending, and
// Close over every root, live or closing. Moved here from
// miniontask_0089_test.go once BR61d retired its BR30 legs. Every wait is on
// an event or a hook; a bound only fails a defect, never decides a pass.

// TestMinionClose_0089: a root's session/close (0089-MADR L rows, K6, W1,
// W3, DF3, G11, BR62). Every leg pauses at a named hook or waits on an
// event (W3).
func TestMinionClose_0089(t *testing.T) {
	t.Run("log_write_stuck_at_deadline", logWriteStuckAtDeadline)
	t.Run("deaf_tool_abandoned", closeDeafToolAbandoned)
	t.Run("idle", closeIdle)
	t.Run("within_deadline", closeWithinDeadline)
	t.Run("spawn_races_close", closeSpawnRaces)
	t.Run("closed_marked_at_remove", closeMarkedAtRemove)
	t.Run("two_closers", func(t *testing.T) {
		for _, at := range []string{"at_before_close", "at_after_remove", "during_wait", "after_wait"} {
			t.Run(at, func(t *testing.T) { closeTwoClosers(t, at) })
		}
	})
	t.Run("close_during_spawn", func(t *testing.T) {
		t.Run("at_after_admit", closeDuringSpawnAdmitted)
		t.Run("at_before_entry_dropped", closeDuringSpawnDropped)
		t.Run("at_after_entry", closeDuringSpawnEntered)
		t.Run("first_minion_after_remove", closeDuringSpawnFirstMinion)
	})
	t.Run("abandoned_while_opening", closeAbandonedWhileOpening)
	t.Run("mcp_after_drain", closeMCPAfterDrain)
	t.Run("root_turn_and_runs_one_deadline", closeRootTurnOneDeadline)
	t.Run("abandoned_run_sends_dropped", closeAbandonedSendsDropped)
	t.Run("open_after_deadline", closeOpenAfterDeadline)
	t.Run("queued_at_close_interrupted", func(t *testing.T) {
		t.Run("queued", closeQueuedInterrupted)
		t.Run("opening", closeOpeningInterrupted)
	})
	t.Run("question_pending_at_close", func(t *testing.T) {
		t.Run("session_close", closeQuestionPending(false))
		t.Run("agent_close", closeQuestionPending(true))
	})
}

// TestAgentClose_0089: Close over every root, live or closing (0089-MADR L6,
// L13, L15, L24, W5).
func TestAgentClose_0089(t *testing.T) {
	t.Run("many_roots_one_deadline", agentCloseManyRoots)
	t.Run("mcp_of_undrained_tree", agentCloseUndrainedMCP)
	t.Run("abandoned_returns_nil", agentCloseAbandonedNil)
	t.Run("mcp_closed_once", agentCloseMCPOnce)
	t.Run("closed_marked_before_shutdown", agentCloseMarkedBeforeShutdown)
}

// logWriteStuckAtDeadline: one of the root's appends is held inside its
// file's write, under the log's mutex, through jsonltest.SetBeforeWrite; a
// session/close with closeWait 50 ms returns while the write is still held,
// one warning naming the root's id; the write let go, the log closes and its
// writer lock is released, so Store.Open of the root's id succeeds
// (0089-MADR BR62, BR63).
func logWriteStuckAtDeadline(t *testing.T) {
	setCloseWait(t, 50*time.Millisecond)
	st := jsonl.New(t.TempDir(), jsonl.Options{})
	logs := &syncBuffer{}
	f := minionRoot(t, "BR62", Options{Store: st, Logger: slog.New(slog.NewTextHandler(logs, nil))},
		llmtest.Text("first"), llmtest.Text("second"))
	f.rootPrompt(t, "BR62") // the root's file is written
	want := filepath.Base(st.PathOf(session.ID(f.root.id)))
	if want == "." || want == "" {
		t.Fatal("[BR62] the root's file has no path after its answered prompt")
	}
	entered, release := make(chan struct{}), make(chan struct{})
	var held atomic.Bool
	restore := jsonltest.SetBeforeWrite(func(path string) {
		if filepath.Base(path) != want || !held.CompareAndSwap(false, true) {
			return
		}
		close(entered)
		<-release
	})
	t.Cleanup(restore)
	var once sync.Once
	let := func() { once.Do(func() { close(release) }) }
	t.Cleanup(let)
	prompted := make(chan struct{})
	go func() {
		defer close(prompted)
		_, _ = f.c.Client.Prompt(context.WithoutCancel(t.Context()), acp.PromptRequest{SessionId: f.root.id,
			Prompt: []acp.ContentBlock{acp.TextBlock("again")}})
	}()
	waitClosed(t, "BR62", entered, "the root's second prompt never reached its file's write")
	closed := make(chan error, 1)
	go func() {
		_, err := f.c.Client.CloseSession(context.WithoutCancel(t.Context()), acp.CloseSessionRequest{SessionId: f.root.id})
		closed <- err
	}()
	select {
	case err := <-closed:
		if err != nil {
			t.Errorf("[BR62] the root's close answered %v, want success", err)
		}
	case <-time.After(defectBound):
		t.Fatal("[BR62] the root's close did not return while its log's write was held")
	}
	select {
	case <-release:
		t.Fatal("[BR62] the write was let go before the close returned")
	default:
	}
	deferred := 0
	for line := range strings.SplitSeq(logs.String(), "\n") {
		if strings.Contains(line, "closes when that write returns") && strings.Contains(line, "session="+string(f.root.id)) {
			deferred++
		}
	}
	if deferred != 1 {
		t.Errorf("[BR62] %d warning(s) of the deferred close name the root %s, want one:\n%s", deferred, f.root.id, logs.String())
	}
	if l, err := st.Open(t.Context(), session.ID(f.root.id)); err == nil {
		_ = l.Close()
		t.Fatal("[BR62] the root's log opened while its write was still held, want its writer lock held")
	}
	let()
	waitClosed(t, "BR62", prompted, "the root's second prompt never returned after its write was let go")
	if !eventually(func() bool {
		l, err := st.Open(t.Context(), session.ID(f.root.id))
		if err != nil {
			return false
		}
		_ = l.Close()
		return true
	}) {
		t.Error("[BR62] the root's log never closed after its held write returned: Store.Open stays refused")
	}
}

// closeCountStore is a memory store that counts each log's closes, by its
// session's id (0089-MADR L5: "each log closed once").
type closeCountStore struct {
	session.Store
	mu     sync.Mutex
	closes map[session.ID]int
}

func newCloseCountStore() *closeCountStore {
	return &closeCountStore{Store: session.NewMemoryStore(), closes: map[session.ID]int{}}
}

func (s *closeCountStore) wrap(id session.ID, l session.Log, err error) (session.Log, error) {
	if err != nil {
		return nil, err
	}
	return &countedLog{Log: l, s: s, id: id}, nil
}

func (s *closeCountStore) Create(ctx context.Context, h session.Header) (session.Log, error) {
	l, err := s.Store.Create(ctx, h)
	return s.wrap(h.ID, l, err)
}

func (s *closeCountStore) Open(ctx context.Context, id session.ID) (session.Log, error) {
	l, err := s.Store.Open(ctx, id)
	return s.wrap(id, l, err)
}

// count is how many times session id's log was closed.
func (s *closeCountStore) count(id acp.SessionId) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.closes[session.ID(id)]
}

type countedLog struct {
	session.Log
	s  *closeCountStore
	id session.ID
}

func (l *countedLog) Close() error {
	l.s.mu.Lock()
	l.s.closes[l.id]++
	l.s.mu.Unlock()
	return l.Log.Close()
}

// mcpCount counts a's closes of each root's MCP servers, at the hook
// closedMCP inside the root's MCP once-guard (0089-MADR L13, L24).
type mcpCount struct {
	mu sync.Mutex
	n  map[acp.SessionId]int
}

func watchMCP(a *Agent) *mcpCount {
	m := &mcpCount{n: map[acp.SessionId]int{}}
	a.closedMCP = func(s *liveSession) {
		m.mu.Lock()
		defer m.mu.Unlock()
		m.n[s.id]++
	}
	return m
}

func (m *mcpCount) of(id acp.SessionId) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.n[id]
}

// warnedAbandoned says logs hold the close's warning naming minion id
// abandoned (0089-MADR L3: "logged by id").
func warnedAbandoned(logs *syncBuffer, id string) bool {
	return logLine(logs.String(), "abandoned", "session="+id)
}

// holdJob is a background job of the general agent with only the hold tool,
// outside any turn.
func holdJob() subagent.Job {
	job := bgJob()
	job.Tools, job.ParentCall = []string{"hold"}, ""
	job.Request.Description = "look"
	return job
}

// closeDeafToolAbandoned: a background run whose tool is deaf to its cancel at
// the close's deadline is abandoned (K6, L3, DF7, RS5, B26): the close returns
// by the deadline while the tool is held, the abandonment logged by the run's
// id; the root's file holds no end of it then; once the tool is let go, the
// abandoned run's own file is unchanged from what it held at the close's
// answer (its own log sealed with the root's) and the root's file still holds
// no end of it (the seal); the reloaded root's prompt reconciles it, one end
// entry for its one spawn.
func closeDeafToolAbandoned(t *testing.T) {
	st := newRollStore()
	logs := &syncBuffer{}
	setCloseWait(t, 50*time.Millisecond)
	b := newBG(t, "L3", Options{Store: st, Logger: slog.New(slog.NewTextHandler(logs, nil))}, llmtest.Text("ok"))
	b.hold.deaf = true
	var letTool sync.Once
	release := func() { letTool.Do(func() { close(b.hold.release) }) }
	t.Cleanup(release)
	b.minion("s2", llmtest.ToolCall("h1", "hold", `{}`), llmtest.Text("late"))
	run, err := (&minionTask{a: b.a, parent: b.root}).Start(t.Context(), holdJob(), nil)
	if err != nil {
		t.Fatalf("[L3] start: %v", err)
	}
	waitClosed(t, "L3", b.hold.entered, "the minion's deaf tool never began")
	ms := b.session("s2")
	if ms == nil {
		t.Fatal("[L3] s2's session is not open while its tool runs")
	}
	closeReturns(t, "L3,K6", b.closeAsync(t), "it waited for the deaf tool past its deadline")
	if !warnedAbandoned(logs, "s2") {
		t.Errorf("[L3] no warning names s2 abandoned by the close:\n%s", logs.String())
	}
	if n, _ := b.endsOf("s2"); n != 0 {
		t.Errorf("[L3,K6] the closed root's file holds %d end(s) of the abandoned s2 at the close's answer, want none", n)
	}
	own := len(ms.log.Entries())
	release()
	waitRun(t, "L3", run)
	if !eventually(func() bool { _, live := b.root.runs.Lookup("s2"); return !live }) {
		t.Fatal("[L3] the abandoned s2's node never ended once its tool was let go")
	}
	if got := len(ms.log.Entries()); got != own {
		t.Errorf("[L3,RS5] the abandoned s2's own file holds %d entries after its tool returned, %d at the close's answer: want it unchanged, sealed",
			got, own)
	}
	if n, _ := b.endsOf("s2"); n != 0 {
		t.Errorf("[L3,K6] the closed root's file holds %d end(s) of s2 after its late end, want none: the seal refuses them", n)
	}
	loadRoot(t, "L3", b.c, rootCwd(t, st))
	if _, err := prompt(t, b.c, "s1", "next"); err != nil {
		t.Fatalf("[L3] the reloaded root's prompt: %v", err)
	}
	entries := storedEntries(t, st, "s1")
	spawns, ends := 0, 0
	for _, sp := range customs[minionSpawn](entries, customMinion) {
		if sp.Session == "s2" {
			spawns++
		}
	}
	for _, e := range customs[minionEnd](entries, customMinionEnd) {
		if e.Session == "s2" {
			ends++
		}
	}
	if spawns != 1 || ends != 1 {
		t.Errorf("[L3,K6] after the reload's prompt the root's file holds %d spawn(s) and %d end(s) of s2, want one end for its one spawn", spawns, ends)
	}
}

// closeIdle: a root with no run closes as today: the close answers, the
// root's log is closed once, its MCP servers closed once, and its tree is shut,
// so a start under it is refused with A7's text (L1).
func closeIdle(t *testing.T) {
	st := newCloseCountStore()
	f := minionRoot(t, "L1", Options{Store: st}, llmtest.Text("ok"))
	mcp := watchMCP(f.a)
	f.rootPrompt(t, "L1")
	if _, err := f.c.Client.CloseSession(t.Context(), acp.CloseSessionRequest{SessionId: f.root.id}); err != nil {
		t.Fatalf("[L1] the idle root's close: %v", err)
	}
	if n := st.count(f.root.id); n != 1 {
		t.Errorf("[L1] the root's log was closed %d time(s), want once", n)
	}
	if !eventually(func() bool { return mcp.of(f.root.id) == 1 }) {
		t.Errorf("[L1] the root's MCP servers were closed %d time(s), want once", mcp.of(f.root.id))
	}
	if g, err := f.root.runs.Admit(subagent.Admission{ID: "probe", Depth: 1}); err == nil {
		g.Drop()
		t.Error("[L1] the closed root's tree admitted a start, want it shut, refusing with A7's text")
	} else if !strings.Contains(err.Error(), "The session is closing; no minion can start.") {
		t.Errorf("[L1] the closed root's tree refused a start with %v, want A7's text", err)
	}
}

// closeWithinDeadline: a run that obeys its stop ends within the close's
// deadline and writes its own end interrupted, with its report and roll-up,
// before the close answers; then the root's log is closed once and its MCP
// servers once (L2). At the hook afterSeal, once the close's step (5) has
// sealed the root and closed its log, the run's node has already ended: the
// close waited for it first (BR82).
func closeWithinDeadline(t *testing.T) {
	setCloseWait(t, time.Hour) // the run ends on its stop; a close that waited out the deadline would hang
	st := newCloseCountStore()
	b := newBG(t, "L2", Options{Store: st}, llmtest.Text("ok"))
	mcp := watchMCP(b.a)
	var sealSeen, liveAtSeal atomic.Bool
	b.a.afterSeal = func(*liveSession) {
		_, live := b.root.runs.Lookup("s2")
		liveAtSeal.Store(live)
		sealSeen.Store(true)
	}
	s2 := b.minion("s2", llmtest.Text("never"))
	t.Cleanup(s2.holdCall(1))
	b.startRun(t, b.root, 1)
	<-s2.reached(1)
	closeReturns(t, "L2", b.closeAsync(t), "it waited for a run that obeys its stop")
	switch {
	case !sealSeen.Load():
		t.Error("[L2,BR82] the close answered without reaching the hook afterSeal")
	case liveAtSeal.Load():
		t.Error("[L2,BR82] the root was sealed and its log closed while its run's node s2 was still live, want the close's wait first")
	}
	if !closed(s2.cancelled(1)) {
		t.Error("[L2] the close answered before the run's model call was cancelled")
	}
	if ends, reports, rolls := b.countsOf("s2"); ends != 1 || reports != 1 || rolls != 1 {
		t.Errorf("[L2] at the close's answer the root's file holds %d end(s), %d report(s), %d roll-up(s) of s2, want one of each", ends, reports, rolls)
	}
	if _, status := b.endsOf("s2"); status != statusInterrupted {
		t.Errorf("[L2] s2's end is %q, want interrupted, written by its own goroutine", status)
	}
	if n := st.count(b.root.id); n != 1 {
		t.Errorf("[L2] the root's log was closed %d time(s) by the close's answer, want once", n)
	}
	if n := mcp.of(b.root.id); n != 1 {
		t.Errorf("[L2] the root's MCP servers were closed %d time(s) by the close's answer, want once", n)
	}
}

// closeSpawnRaces: a minion call racing session/close (L4, DF10, BR1): a start
// admitted before the fence is in the snapshot and waited for, its own end
// written before the close answers; a start that reaches the tree as the
// close shuts it is either refused with A7's text or admitted and waited for,
// never a third case; a start past the fence, made while the close waits and
// before it answers, is refused with A7's text (BR81). The
// tree hook OnStop, which Shutdown runs under Tree.mu, wakes the racing start
// and holds the lock past the mutex's hand-off bound, so a fence set in a
// second section of Shutdown would hand the lock to it (PLL4). Run with
// -race -count=50.
func closeSpawnRaces(t *testing.T) {
	setCloseWait(t, time.Hour) // every admitted run is waited for; a close that waited out the deadline would hang
	admitted, letAdmitted := make(chan struct{}), make(chan struct{})
	racing := make(chan struct{})
	var heldOnce, letOnce, raceOnce sync.Once
	var first atomic.Pointer[string]
	hooks := &subagent.Hooks{
		AfterAdmit: func(id string) {
			if first.CompareAndSwap(nil, &id) {
				heldOnce.Do(func() { close(admitted) })
				<-letAdmitted
			}
		},
		OnStop: func(id string, c subagent.Cause, _ bool) {
			if p := first.Load(); p != nil && id == *p && c == subagent.CauseClose {
				raceOnce.Do(func() {
					close(racing)
					time.Sleep(2 * time.Millisecond) // past sync.Mutex's 1 ms hand-off bound: it decides no result
				})
			}
		},
	}
	b := newBG(t, "L4", Options{treeHooks: hooks}, llmtest.Text("ok"))
	b.fallback = []llmtest.Turn{llmtest.Text("must not run")}
	// The root's minionConn is made first, so the admitted start binds its run
	// (a start that made it after step (1) would be dropped, L11's other case).
	b.open(t, "L4", b.root, minionJob("read"), "m0")
	t.Cleanup(func() { letOnce.Do(func() { close(letAdmitted) }) })
	held := b.startAsyncRun(t, holdJob())
	waitClosed(t, "L4", admitted, "the first start never reached hook AfterAdmit")
	raced := make(chan startResult, 1)
	go func() {
		<-racing
		run, err := (&minionTask{a: b.a, parent: b.root}).Start(context.WithoutCancel(t.Context()), holdJob(), nil)
		raced <- startResult{run, err}
	}()
	closing := b.closeAsync(t)
	waitClosed(t, "L4", racing, "the close's shutdown never stopped the admitted start")
	var rr startResult
	select {
	case rr = <-raced:
	case <-time.After(defectBound):
		t.Fatal("[L4] the racing start never returned")
	}
	// A second racer, started past the fence (the tree hook OnStop has run
	// inside Shutdown) and before the close answers, while the close waits for
	// the held run, so the root is not yet sealed (A13) and only Tree.Admit's
	// closing check can refuse it: refused with A7's text, no node, nothing
	// written (0089-MADR BR73, BR81). The first racer has returned, so no other
	// start draws an id while newID is wrapped.
	var lateID atomic.Value
	draw := b.a.newID
	b.a.newID = func() string { id := draw(); lateID.Store(id); return id }
	late, err := (&minionTask{a: b.a, parent: b.root}).Start(t.Context(), holdJob(), nil)
	switch {
	case err == nil:
		t.Errorf("[L4,A7,BR81] a start past the fence, before the close answered, was admitted, want A7's refusal: its run %s", late.Session())
	case !strings.Contains(err.Error(), "The session is closing; no minion can start."):
		t.Errorf("[L4,A7,BR81] a start past the fence, before the close answered, was refused with %v, want A7's text", err)
	}
	letOnce.Do(func() { close(letAdmitted) })
	closeReturns(t, "L4", closing, "it waited past its deadline")
	r := <-held
	if r.err != nil {
		t.Fatalf("[L4] the start admitted before the fence failed: %v, want its run", r.err)
	}
	if !chanClosed(r.run.Done()) {
		t.Errorf("[L4,DF10] the close answered before the run admitted before its fence ended: it was not waited for")
	}
	if n, status := b.endsOf(r.run.Session()); n != 1 || status != statusInterrupted {
		t.Errorf("[L4] at the close's answer the run admitted before the fence has %d end(s), the last %q; want its own, interrupted", n, status)
	}
	switch {
	case rr.err != nil:
		if !strings.Contains(rr.err.Error(), "The session is closing; no minion can start.") {
			t.Errorf("[L4,A7] the racing start was refused with %v, want A7's text", rr.err)
		}
	case !chanClosed(rr.run.Done()):
		t.Errorf("[L4] the racing start was admitted and its run %s was not waited for by the close: a third case", rr.run.Session())
	}
	if id, ok := lateID.Load().(string); ok {
		if _, live := b.root.runs.Lookup(id); live {
			t.Errorf("[L4,A7,BR81] the start past the fence left a node %s in the root's tree, want none", id)
		}
		for _, sp := range customs[minionSpawn](b.root.log.Entries(), customMinion) {
			if sp.Session == id {
				t.Errorf("[L4,A7,BR81] the root's file holds a spawn of %s, started past the fence, want nothing written", id)
			}
		}
	}
}

// markedStarts are BR86's two starts under one root whose minionConn is
// made: bound, held at the hook afterEntry once its spawn is written, so it
// is bound before the close's step (1); and unbound, held at the tree hook
// AfterAdmit, so it binds after step (1).
type markedStarts struct {
	b                *bgFixture
	bound, unbound   <-chan startResult
	letBound, letAdm func()
}

// newMarkedStarts makes the root, opens a minion so its minionConn exists,
// then starts both runs and returns once each is held at its hook.
func newMarkedStarts(t *testing.T) *markedStarts {
	t.Helper()
	armed := make(chan struct{})
	var admits atomic.Int32
	enteredAdm, letAdm := make(chan struct{}), make(chan struct{})
	enteredBound, letBound := make(chan struct{}), make(chan struct{})
	var admOnce, boundOnce, letAdmOnce, letBoundOnce sync.Once
	m := &markedStarts{
		letBound: func() { letBoundOnce.Do(func() { close(letBound) }) },
		letAdm:   func() { letAdmOnce.Do(func() { close(letAdm) }) },
	}
	t.Cleanup(m.letBound)
	t.Cleanup(m.letAdm)
	hooks := &subagent.Hooks{AfterAdmit: func(string) {
		select {
		case <-armed:
		default:
			return
		}
		if admits.Add(1) == 2 { // the second start: held before it binds
			admOnce.Do(func() { close(enteredAdm); <-letAdm })
		}
	}}
	b := newBG(t, "BR86", Options{treeHooks: hooks}, llmtest.Text("ok"))
	b.fallback = []llmtest.Turn{llmtest.Text("must not run")}
	// The root's minionConn is made first, so each start binds its run.
	b.open(t, "BR86", b.root, minionJob("read"), "m0")
	b.a.afterEntry = func(acp.SessionId) {
		select {
		case <-armed:
		default:
			return
		}
		boundOnce.Do(func() { close(enteredBound); <-letBound })
	}
	close(armed)
	m.b = b
	m.bound = b.startAsyncRun(t, holdJob())
	waitClosed(t, "BR86", enteredBound, "the first start never reached hook afterEntry")
	m.unbound = b.startAsyncRun(t, holdJob())
	waitClosed(t, "BR86", enteredAdm, "the second start never reached hook AfterAdmit")
	return m
}

// letGoAndCheck lets both starts go while the close is held, waits for each
// run to end there, lets the close go through letClose and waits for it
// through closed, then checks each run's one end is its own, interrupted
// (0089-MADR BR86, L4, DF3).
func (m *markedStarts) letGoAndCheck(t *testing.T, letClose func(), closed func()) {
	t.Helper()
	m.letBound()
	m.letAdm()
	runs := map[string]subagent.Run{}
	for _, s := range []struct {
		which string
		ch    <-chan startResult
	}{{"before", m.bound}, {"after", m.unbound}} {
		select {
		case r := <-s.ch:
			if r.err != nil {
				t.Fatalf("[L4,BR86] the start admitted before the fence and bound %s step (1) failed: %v, want its run", s.which, r.err)
			}
			runs[s.which] = r.run
		case <-time.After(defectBound):
			t.Fatalf("[BR86] the start bound %s step (1) never returned once let go", s.which)
		}
	}
	for _, which := range []string{"before", "after"} {
		waitClosed(t, "BR86", runs[which].Done(), "the run bound "+which+" step (1) never ended while the close was held")
	}
	letClose()
	closed()
	for _, which := range []string{"before", "after"} {
		run := runs[which]
		if n, status := m.b.endsOf(run.Session()); n != 1 || status != statusInterrupted {
			t.Errorf("[L4,DF3,BR86] the run bound %s step (1), %s, has %d end(s), the last %q (outcome %+v); want its own, interrupted",
				which, run.Session(), n, status, run.Outcome())
		}
		nodeEnded(t, "BR86,BR72", m.b.root, run.Session()) // each run's tail (BR72)
	}
}

// closeMarkedAtRemove: the root's session/close held at its hook
// afterRemove, after its step (1) took the root out of the sessions map and
// before stopRoot; a run bound before step (1) and one let bind after it,
// each let go there, open after step (1) and are refused (their root is no
// longer live), and each ends interrupted, marked closed by step (1), never
// failed with the open's error (0089-MADR BR86, L4, DF3).
func closeMarkedAtRemove(t *testing.T) {
	setCloseWait(t, time.Hour) // each run ends at once; a close that waited out the deadline would hang
	m := newMarkedStarts(t)
	removed, closeLet := make(chan struct{}), make(chan struct{})
	var removedOnce, closeOnce sync.Once
	letClose := func() { closeOnce.Do(func() { close(closeLet) }) }
	t.Cleanup(letClose)
	m.b.a.afterRemove = func(*liveSession) {
		removedOnce.Do(func() { close(removed) })
		<-closeLet
	}
	closing := m.b.closeAsync(t)
	waitClosed(t, "BR86", removed, "the close never reached hook afterRemove")
	m.letGoAndCheck(t, letClose, func() { closeReturns(t, "BR86", closing, "it waited past its deadline") })
}

// agentCloseMarkedBeforeShutdown: Agent.Close held at the hook
// beforeShutdown, after its section took the roots and before Tree.Shutdown;
// the same two runs, let go there, each end interrupted, marked closed by
// Close's section, never failed (0089-MADR BR86, L4, DF3).
func agentCloseMarkedBeforeShutdown(t *testing.T) {
	setCloseWait(t, time.Hour) // each run ends at once; a Close that waited out the deadline would hang
	m := newMarkedStarts(t)
	held, closeLet := make(chan struct{}), make(chan struct{})
	var heldOnce, closeOnce sync.Once
	letClose := func() { closeOnce.Do(func() { close(closeLet) }) }
	t.Cleanup(letClose)
	m.b.a.beforeShutdown = func(*liveSession) {
		heldOnce.Do(func() { close(held); <-closeLet })
	}
	closed := make(chan error, 1)
	go func() { closed <- m.b.a.Close() }()
	waitClosed(t, "BR86", held, "Close never reached hook beforeShutdown")
	m.letGoAndCheck(t, letClose, func() {
		select {
		case err := <-closed:
			if err != nil {
				t.Errorf("[BR86] Close = %v, want nil", err)
			}
		case <-time.After(defectBound):
			t.Fatal("[BR86] Close never returned once let go")
		}
	})
}

// startResult is a start's answer.
type startResult struct {
	run subagent.Run
	err error
}

// startAsyncRun starts job under the root on a goroutine of its own; its run
// and error arrive on the returned channel.
func (b *bgFixture) startAsyncRun(t *testing.T, job subagent.Job) <-chan startResult {
	t.Helper()
	out := make(chan startResult, 1)
	go func() {
		run, err := (&minionTask{a: b.a, parent: b.root}).Start(context.WithoutCancel(t.Context()), job, nil)
		out <- startResult{run, err}
	}()
	return out
}

// stopsOf are the stops stops recorded for id with cause c.
func stopsOf(stops *stopLog, id string, c subagent.Cause) int {
	n := 0
	for _, s := range stops.all() {
		if s.id == id && s.cause == c {
			n++
		}
	}
	return n
}

// waitStop spins until stops holds a stop of id with cause c, failing the
// test, tagged row, after a bound that decides nothing else.
func waitStop(t *testing.T, row string, stops *stopLog, id string, c subagent.Cause) {
	t.Helper()
	if !eventually(func() bool { return stopsOf(stops, id, c) > 0 }) {
		t.Fatalf("[%s] onStop never recorded %s's stop with cause %v: %+v", row, id, c, stops.all())
	}
}

// closeTwoClosers: Agent.Close during a session/close (L5, W2, DF9, MR13),
// started at closeSessionOn's hook beforeClose, at afterRemove (after its step
// (1), before Shutdown), during the close's wait and after it. In each, once
// Agent.Close returns, the root's run has ended or is abandoned, the root's
// log is closed, and onStop shows the run reached by Agent.Close's
// CauseExit; once both closes have answered, the root's log was closed once.
func closeTwoClosers(t *testing.T, at string) {
	deaf := at == "during_wait" || at == "after_wait"
	if at == "after_wait" {
		setCloseWait(t, 50*time.Millisecond)
	} else {
		setCloseWait(t, time.Hour) // the closes wait for the run; one that waited out the deadline would hang
	}
	stops := &stopLog{}
	st := newCloseCountStore()
	b := newBG(t, "L5", Options{Store: st, treeHooks: stops.hooks()}, llmtest.Text("ok"))
	s2 := b.minion("s2", llmtest.Text("late"))
	var release func()
	if deaf {
		release, _ = deafBound(t, s2, 1)
	} else {
		release = s2.holdCall(1)
		t.Cleanup(release)
	}
	run := b.startRun(t, b.root, 1)
	<-s2.reached(1)
	type closedAt struct {
		err     error
		settled bool // the run ended or is abandoned
		logged  int  // the root's log's closes
	}
	got := make(chan closedAt, 1)
	closeAgent := func() {
		err := b.a.Close()
		b.a.mu.Lock()
		abandoned := b.a.abandoned["s2"]
		b.a.mu.Unlock()
		got <- closedAt{err, chanClosed(run.Done()) || abandoned, st.count(b.root.id)}
	}
	var closing <-chan error
	switch at {
	case "at_before_close":
		b.a.beforeClose = func(acp.SessionId) { closeAgent() }
		closing = b.closeAsync(t)
	case "at_after_remove":
		b.a.afterRemove = func(*liveSession) { closeAgent() }
		closing = b.closeAsync(t)
	case "during_wait":
		closing = b.closeAsync(t)
		waitStop(t, "L5", stops, "s2", subagent.CauseClose)
		go closeAgent()
		waitStop(t, "L5", stops, "s2", subagent.CauseExit)
		release()
	case "after_wait":
		closeReturns(t, "L5", b.closeAsync(t), "it waited for the deaf run past its deadline")
		closeAgent()
	}
	var c closedAt
	select {
	case c = <-got:
	case <-time.After(defectBound):
		t.Fatalf("[L5] Agent.Close never returned (%s)", at)
	}
	if c.err != nil {
		t.Errorf("[L5] Agent.Close (%s) = %v, want nil", at, c.err)
	}
	if !c.settled {
		t.Errorf("[L5] Agent.Close (%s) returned while the root's run s2 goes on, neither ended nor abandoned", at)
	}
	if c.logged < 1 {
		t.Errorf("[L5] Agent.Close (%s) returned with the root's log open", at)
	}
	if stopsOf(stops, "s2", subagent.CauseExit) == 0 {
		t.Errorf("[L5] onStop recorded no CauseExit for s2 (%s): Agent.Close did not reach the root, stops %+v", at, stops.all())
	}
	if closing != nil {
		select {
		case err := <-closing:
			if err != nil && at != "at_before_close" { // Agent.Close took the root first: its id is then unknown
				t.Errorf("[L5] the session/close (%s) answered %v, want success", at, err)
			}
		case <-time.After(defectBound):
			t.Fatalf("[L5] the session/close (%s) never answered", at)
		}
	}
	release()
	waitRun(t, "L5", run)
	nodeEnded(t, "L5,BR72", b.root, run.Session()) // the run's tail, which reads closeWait (BR72)
	if n := st.count(b.root.id); n != 1 {
		t.Errorf("[L5] the root's log was closed %d time(s) by the two closers (%s), want once", n, at)
	}
}

// closeDuringSpawnAdmitted: a start held at the tree hook AfterAdmit as the
// close shuts the tree: its node is in the snapshot; let go once the close
// has stopped it, its spawn is written, and its goroutine sees the cause and
// ends without opening, its own end interrupted, before the close answers
// (L11).
func closeDuringSpawnAdmitted(t *testing.T) {
	setCloseWait(t, time.Hour)
	entered, let := make(chan struct{}), make(chan struct{})
	var once, letOnce sync.Once
	stops := &stopLog{}
	hooks := stops.hooks()
	var id atomic.Value
	hooks.AfterAdmit = func(run string) {
		once.Do(func() {
			id.Store(run)
			close(entered)
			<-let
		})
	}
	b := newBG(t, "L11", Options{treeHooks: hooks}, llmtest.Text("ok"))
	b.fallback = []llmtest.Turn{llmtest.Text("must not run")}
	// The root's minionConn is made first, so the admitted start binds its run
	// (one that made it after step (1) is dropped: at_before_entry_dropped).
	b.open(t, "L11", b.root, minionJob("read"), "m0")
	letGo := func() { letOnce.Do(func() { close(let) }) }
	t.Cleanup(letGo)
	started := b.startAsyncRun(t, holdJob())
	waitClosed(t, "L11", entered, "the start never reached hook AfterAdmit")
	closing := b.closeAsync(t)
	waitStop(t, "L11", stops, id.Load().(string), subagent.CauseClose)
	letGo()
	closeReturns(t, "L11", closing, "it waited past its deadline for the run stopped in its spawn")
	closedDuringSpawn(t, b, started)
}

// closedDuringSpawn asserts the run of started, stopped by a close during its
// spawn, ended without opening, its own end interrupted in the root's file at
// the close's answer (L11).
func closedDuringSpawn(t *testing.T, b *bgFixture, started <-chan startResult) {
	t.Helper()
	r := <-started
	if r.err != nil {
		t.Fatalf("[L11] the start stopped in its spawn failed: %v, want its run", r.err)
	}
	id := r.run.Session()
	if !chanClosed(r.run.Done()) {
		t.Errorf("[L11] the close answered before %s, in its snapshot, ended", id)
	}
	if n, status := b.endsOf(id); n != 1 || status != statusInterrupted {
		t.Errorf("[L11] %s has %d end(s), the last %q, want its own, interrupted", id, n, status)
	}
	if got := len(customs[minionOpened](b.root.log.Entries(), customMinionOpened)); got != 0 {
		t.Errorf("[L11] %d opened mark(s) in the root's file, want none: the run never opens", got)
	}
	if n := len(b.probeOf(id).Requests()); n != 0 {
		t.Errorf("[L11] %s made %d model call(s), want none: it never opens", id, n)
	}
}

// closeDuringSpawnDropped: a start held at the hook beforeEntry as the close
// shuts the tree, its spawn's append then refused: the guard's Drop closes
// the node's done, so the close, its deadline an hour, answers at once, and
// nothing of the run is written (L11, A9).
func closeDuringSpawnDropped(t *testing.T) {
	setCloseWait(t, time.Hour)
	st := newRollStore()
	stops := &stopLog{}
	b := newBG(t, "L11", Options{Store: st, treeHooks: stops.hooks()}, llmtest.Text("ok"))
	entered, let := make(chan struct{}), make(chan struct{})
	var once, letOnce sync.Once
	letGo := func() { letOnce.Do(func() { close(let) }) }
	t.Cleanup(letGo)
	var id atomic.Value
	b.a.beforeEntry = func(run acp.SessionId) {
		once.Do(func() {
			id.Store(string(run))
			close(entered)
			<-let
		})
	}
	st.set(func(e session.Entry) bool {
		return e.CustomType == customMinion && strings.Contains(string(e.Data), `"call"`)
	}, "")
	started := b.startAsync(t, holdJob())
	waitClosed(t, "L11", entered, "the start never reached hook beforeEntry")
	closing := b.closeAsync(t)
	waitStop(t, "L11", stops, id.Load().(string), subagent.CauseClose)
	letGo()
	if err := <-started; err == nil || !strings.Contains(err.Error(), "append refused") {
		t.Errorf("[L11,A9] the start = %v, want the append's error", err)
	}
	closeReturns(t, "L11", closing, "the dropped node's done never closed")
	nothingOf(t, "L11", b, id.Load().(string))
}

// closeDuringSpawnEntered: a start held at the hook afterEntry, its spawn
// written, as the close shuts the tree: let go once the close has stopped it,
// its goroutine sees the cause and ends without opening, its own end
// interrupted, before the close answers (L11).
func closeDuringSpawnEntered(t *testing.T) {
	setCloseWait(t, time.Hour)
	stops := &stopLog{}
	b := newBG(t, "L11", Options{treeHooks: stops.hooks()}, llmtest.Text("ok"))
	b.fallback = []llmtest.Turn{llmtest.Text("must not run")}
	entered, let := make(chan struct{}), make(chan struct{})
	var once, letOnce sync.Once
	letGo := func() { letOnce.Do(func() { close(let) }) }
	t.Cleanup(letGo)
	var id atomic.Value
	b.a.afterEntry = func(run acp.SessionId) {
		once.Do(func() {
			id.Store(string(run))
			close(entered)
			<-let
		})
	}
	started := b.startAsyncRun(t, holdJob())
	waitClosed(t, "L11", entered, "the start never reached hook afterEntry")
	closing := b.closeAsync(t)
	waitStop(t, "L11", stops, id.Load().(string), subagent.CauseClose)
	letGo()
	closeReturns(t, "L11", closing, "it waited past its deadline for the run stopped in its spawn")
	closedDuringSpawn(t, b, started)
}

// closeDuringSpawnFirstMinion: a root with no minion opened, so no
// minionConn; a background start held at the tree hook AfterAdmit, admitted
// before the fence; the root's session/close held at its hook afterRemove,
// after its step (1). Let go, the start's connFor finds its root closed and
// refuses with A7's text: its node dropped (L11), its spawn never written.
// The close, let go, answers (0089-MADR BR76, L4).
func closeDuringSpawnFirstMinion(t *testing.T) {
	setCloseWait(t, time.Hour) // nothing is left to wait for; a close that waited out the deadline would hang
	entered, let := make(chan struct{}), make(chan struct{})
	var once, letOnce sync.Once
	letGo := func() { letOnce.Do(func() { close(let) }) }
	t.Cleanup(letGo)
	var id atomic.Value
	hooks := &subagent.Hooks{AfterAdmit: func(run string) {
		once.Do(func() {
			id.Store(run)
			close(entered)
			<-let
		})
	}}
	b := newBG(t, "BR76", Options{treeHooks: hooks}, llmtest.Text("ok"))
	b.fallback = []llmtest.Turn{llmtest.Text("must not run")}
	b.a.mu.Lock()
	conn := b.root.minionConn
	b.a.mu.Unlock()
	if conn != nil {
		t.Fatal("[BR76] the root has a minionConn before its first minion's start")
	}
	removed, closeLet := make(chan struct{}), make(chan struct{})
	var removedOnce, closeOnce sync.Once
	letClose := func() { closeOnce.Do(func() { close(closeLet) }) }
	t.Cleanup(letClose)
	b.a.afterRemove = func(*liveSession) {
		removedOnce.Do(func() { close(removed) })
		<-closeLet
	}
	started := b.startAsync(t, holdJob())
	waitClosed(t, "BR76", entered, "the start never reached hook AfterAdmit")
	closing := b.closeAsync(t)
	waitClosed(t, "BR76", removed, "the close never reached hook afterRemove")
	letGo()
	select {
	case err := <-started:
		if err == nil || !strings.Contains(err.Error(), "The session is closing; no minion can start.") {
			t.Errorf("[L4,A7,BR76] the first minion's start after step (1) was refused %q, want A7's text", fmt.Sprint(err))
		}
	case <-time.After(defectBound):
		t.Fatal("[BR76] the first minion's start never returned once let go")
	}
	run := id.Load().(string)
	if _, live := b.root.runs.Lookup(run); live {
		t.Errorf("[L11,BR76] the refused start's node %s is still in the root's tree, want it dropped", run)
	}
	for _, sp := range customs[minionSpawn](b.root.log.Entries(), customMinion) {
		if sp.Session == run {
			t.Errorf("[L11,BR76] the root's file holds a spawn of the refused start %s, want nothing written", run)
		}
	}
	letClose()
	closeReturns(t, "BR76", closing, "it waited past its deadline with no run left")
}

// closeAbandonedWhileOpening: a foreground start held at the hook beforeBind,
// its session open and not yet bound; the root's session/close, its
// closeWait past, abandons the run and answers; let go, the run binds its
// session sealed, as the hook beforeMinionClaim, after the binding, reads
// it; then its tail is awaited (0089-MADR BR77, RS5, L3, BR72).
func closeAbandonedWhileOpening(t *testing.T) {
	setCloseWait(t, 50*time.Millisecond)
	b := newBG(t, "BR77", Options{}, llmtest.Text("ok"))
	entered, let := make(chan struct{}), make(chan struct{})
	var once, letOnce sync.Once
	letGo := func() { letOnce.Do(func() { close(let) }) }
	t.Cleanup(letGo)
	b.a.beforeBind = func(acp.SessionId) {
		once.Do(func() {
			close(entered)
			<-let
		})
	}
	claimed := make(chan *liveSession, 1)
	b.a.beforeMinionClaim = func(ms *liveSession) {
		select {
		case claimed <- ms:
		default:
		}
	}
	run := spawnMinion(t, "BR77", b.minionFixture, b.root, minionJob("read"))
	waitClosed(t, "BR77", entered, "the foreground run never reached hook beforeBind")
	closeReturns(t, "BR77,L3", b.closeAsync(t), "it waited for the run held before its binding")
	letGo()
	select {
	case ms := <-claimed:
		if !ms.sealed.Load() {
			t.Error("[BR77,RS5,L3] the abandoned run's own session was bound unsealed")
		}
	case <-time.After(defectBound):
		t.Fatal("[BR77] the abandoned run never reached hook beforeMinionClaim once let go")
	}
	nodeEnded(t, "BR77,BR72", b.root, run.Session()) // the run's tail, which reads closeWait (BR72)
}

// closeMCPAfterDrain: a run abandoned at the close keeps the root's MCP
// servers open past the close's answer; once it ends, the tree's drain hook
// closes them, once (L13).
func closeMCPAfterDrain(t *testing.T) {
	setCloseWait(t, 50*time.Millisecond)
	b := newBG(t, "L13", Options{}, llmtest.Text("ok"))
	mcp := watchMCP(b.a)
	s2 := b.minion("s2", llmtest.Text("late"))
	release, _ := deafBound(t, s2, 1)
	run := b.startRun(t, b.root, 1)
	<-s2.reached(1)
	closeReturns(t, "L13", b.closeAsync(t), "it waited for the deaf run past its deadline")
	if n := mcp.of(b.root.id); n != 0 {
		t.Errorf("[L13] the root's MCP servers were closed %d time(s) at the close's answer, under an abandoned run; want none yet", n)
	}
	release()
	waitRun(t, "L13", run)
	if !eventually(func() bool { return mcp.of(b.root.id) == 1 }) {
		t.Errorf("[L13] once the abandoned run ended the root's MCP servers were closed %d time(s), want once, by the drain hook", mcp.of(b.root.id))
	}
}

// warnHook is a slog handler that calls on with each record before its own
// handler takes it, on the logging goroutine.
type warnHook struct {
	slog.Handler
	on func(slog.Record)
}

func (h warnHook) Handle(ctx context.Context, r slog.Record) error {
	h.on(r)
	return h.Handler.Handle(ctx, r)
}

func (h warnHook) WithAttrs(as []slog.Attr) slog.Handler {
	return warnHook{h.Handler.WithAttrs(as), h.on}
}
func (h warnHook) WithGroup(n string) slog.Handler { return warnHook{h.Handler.WithGroup(n), h.on} }

// closeRootTurnOneDeadline: the root's turn at close, deaf to the SDK's cancel
// in its tool, and a deaf run share the close's one deadline (L18, R421): in a
// synctest bubble, the close answers exactly one closeWait after it began, the
// root's turn named in its warning and the run abandoned.
func closeRootTurnOneDeadline(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		setCloseWait(t, time.Hour)
		logs := &syncBuffer{}
		var turnWarned atomic.Bool
		h := warnHook{Handler: slog.NewTextHandler(logs, nil), on: func(r slog.Record) {
			if strings.HasPrefix(r.Message, "session/close: the running turn did not release in time") {
				turnWarned.Store(true)
			}
		}}
		b := newBG(t, "L18", Options{Logger: slog.New(h)}, replyOf([3]string{"h1", "hold", `{}`}), llmtest.Text("ok"))
		b.hold.deaf = true
		var letTool sync.Once
		releaseTool := func() { letTool.Do(func() { close(b.hold.release) }) }
		t.Cleanup(releaseTool)
		s2 := b.minion("s2", llmtest.Text("late"))
		releaseRun := s2.holdDeaf(1)
		t.Cleanup(releaseRun)
		run := b.startRun(t, b.root, 1)
		<-s2.reached(1)
		done := b.promptAsync(t, "go")
		<-b.hold.entered
		start := time.Now()
		if err := <-b.closeAsync(t); err != nil {
			t.Fatalf("[L18] the root's close: %v", err)
		}
		if elapsed := time.Since(start); elapsed != closeWait {
			t.Errorf("[L18] the close answered %v after it began, want one closeWait (%v) for the root's turn and the runs together", elapsed, closeWait)
		}
		if !turnWarned.Load() {
			t.Error("[L18] no warning named the root's turn, which did not release by the deadline")
		}
		if !warnedAbandoned(logs, "s2") {
			t.Errorf("[L18] no warning names s2 abandoned at the one deadline:\n%s", logs.String())
		}
		releaseTool()
		releaseRun()
		<-done
		<-run.Done()
		synctest.Wait()
	})
}

// closeAbandonedSendsDropped: an abandoned run's update after its root closed
// reaches no client, and its question is answered cancelled without being
// sent, asked under its own ended context and under a live one (L20, R409).
func closeAbandonedSendsDropped(t *testing.T) {
	setCloseWait(t, 50*time.Millisecond)
	b := newBG(t, "L20", Options{}, llmtest.Text("ok"))
	s2 := b.minion("s2", llmtest.Text("late"))
	release, _ := deafBound(t, s2, 1)
	run := b.startRun(t, b.root, 1)
	<-s2.reached(1)
	c := b.rootConn()
	closeReturns(t, "L20", b.closeAsync(t), "it waited for the deaf run past its deadline")
	updates := len(b.outer.Updates())
	if err := c.SessionUpdate(t.Context(), acp.SessionNotification{SessionId: "s2",
		Update: acp.StartToolCall("late", "late step", acp.WithStartKind(acp.ToolKindRead))}); err != nil {
		t.Fatalf("[L20] the abandoned run's update: %v", err)
	}
	q := acp.RequestPermissionRequest{SessionId: "s2", ToolCall: acp.ToolCallUpdate{ToolCallId: "w1", Title: new("write")},
		Options: []acp.PermissionOption{{OptionId: allowOnce, Name: "Allow", Kind: acp.PermissionOptionKindAllowOnce}}}
	for name, ctx := range map[string]context.Context{"its own": run.ctx, "a live": t.Context()} {
		resp, err := c.RequestPermission(ctx, q)
		if err != nil || resp.Outcome.Cancelled == nil {
			t.Errorf("[L20] the abandoned run's question under %s context: %+v, %v, want cancelled", name, resp.Outcome, err)
		}
	}
	if _, err := b.c.Client.ListSessions(t.Context(), acp.ListSessionsRequest{}); err != nil { // what was sent has arrived
		t.Fatal(err)
	}
	if n := len(b.outer.Permissions()); n != 0 {
		t.Errorf("[L20] %d question(s) sent to the client for the abandoned run, want none", n)
	}
	if n := len(b.outer.Updates()); n != updates {
		t.Errorf("[L20] the client got %d update(s) after the root closed, want none", n-updates)
	}
	release()
	waitRun(t, "L20", run)
	nodeEnded(t, "L20,BR72", b.root, run.Session()) // the run's tail, which reads closeWait (BR72)
}

// closeOpenAfterDeadline: a background run held at the hook afterOpen, its
// session open and its opened mark not yet written, past the close's
// deadline: the close answers, the run abandoned and the root sealed; let go,
// its opened mark, roll-up and end are refused by the seal, so the root's file
// holds none of them; the reloaded root's prompt reconciles it with one end
// (W1, DF4, K6).
func closeOpenAfterDeadline(t *testing.T) {
	st := newRollStore()
	setCloseWait(t, 50*time.Millisecond)
	b := newBG(t, "W1", Options{Store: st}, llmtest.Text("ok"))
	entered, let := make(chan struct{}), make(chan struct{})
	var once, letOnce sync.Once
	letGo := func() { letOnce.Do(func() { close(let) }) }
	t.Cleanup(letGo)
	b.a.afterOpen = func(acp.SessionId) {
		once.Do(func() {
			close(entered)
			<-let
		})
	}
	run := b.startRun(t, b.root, 1)
	waitClosed(t, "W1", entered, "the run never reached hook afterOpen")
	closeReturns(t, "W1,K6", b.closeAsync(t), "it waited for the run held after its open")
	letGo()
	waitRun(t, "W1", run)
	if !eventually(func() bool { _, live := b.root.runs.Lookup("s2"); return !live }) {
		t.Fatal("[W1] the run's node never ended once let go")
	}
	opened := 0
	for _, o := range customs[minionOpened](b.root.log.Entries(), customMinionOpened) {
		if o.Session == "s2" {
			opened++
		}
	}
	if ends, reports, rolls := b.countsOf("s2"); opened+ends+rolls != 0 {
		t.Errorf("[W1,DF4] the sealed root's file holds %d opened mark(s), %d end(s), %d report(s), %d roll-up(s) of the run abandoned in its open, "+
			"want no opened mark, end or roll-up", opened, ends, reports, rolls)
	}
	loadRoot(t, "W1", b.c, rootCwd(t, st))
	if _, err := prompt(t, b.c, "s1", "next"); err != nil {
		t.Fatalf("[W1] the reloaded root's prompt: %v", err)
	}
	ends := 0
	for _, e := range customs[minionEnd](storedEntries(t, st, "s1"), customMinionEnd) {
		if e.Session == "s2" {
			ends++
		}
	}
	if ends != 1 {
		t.Errorf("[W1] after the reload's prompt the root's file holds %d end(s) of s2, want the reconcile's one", ends)
	}
}

// closeQueuedInterrupted: a run admitted before the fence and queued behind
// a deaf one ends by the close's cause, interrupted, never failed, and never
// opens (DF3).
func closeQueuedInterrupted(t *testing.T) {
	setCloseWait(t, 50*time.Millisecond)
	b := newBG(t, "DF3", Options{Subagents: SubagentLimits{MaxConcurrent: 1}}, llmtest.Text("ok"))
	s2 := b.minion("s2", llmtest.Text("late"))
	b.fallback = []llmtest.Turn{llmtest.Text("must not run")}
	release, _ := deafBound(t, s2, 1)
	first := b.startRun(t, b.root, 1)
	queued := b.startRun(t, b.root, 1)
	<-s2.reached(1)
	closeReturns(t, "DF3", b.closeAsync(t), "it waited for the deaf run past its deadline")
	waitRun(t, "DF3", queued)
	if o := queued.Outcome(); o.Status != statusInterrupted {
		t.Errorf("[DF3] the queued run's outcome %+v, want interrupted by the close", o)
	}
	if n := len(b.probeOf(queued.Session()).Requests()); n != 0 {
		t.Errorf("[DF3] the queued run made %d model call(s), want none", n)
	}
	release()
	waitRun(t, "DF3", first)
	nodeEnded(t, "DF3,BR72", b.root, queued.Session()) // each run's tail, which reads closeWait (BR72)
	nodeEnded(t, "DF3,BR72", b.root, first.Session())
}

// closeOpeningInterrupted: a background run whose open is held, deaf, as the
// close stops it; let go, its open is refused (its root is no longer live),
// and it ends by the close's cause, interrupted, never failed, its end
// written by its own goroutine before the close answers (DF3).
func closeOpeningInterrupted(t *testing.T) {
	setCloseWait(t, time.Hour)
	st := &openHoldStore{rollStore: newRollStore(), id: "s2", entered: make(chan struct{}), release: make(chan struct{})}
	var letGo sync.Once
	open := func() { letGo.Do(func() { close(st.release) }) }
	t.Cleanup(open)
	stops := &stopLog{}
	b := newBG(t, "DF3", Options{Store: st, treeHooks: stops.hooks()}, llmtest.Text("ok"))
	run := b.startRun(t, b.root, 1)
	waitClosed(t, "DF3", st.entered, "the run's open never began")
	closing := b.closeAsync(t)
	waitStop(t, "DF3", stops, "s2", subagent.CauseClose)
	if !eventually(run.isCancelled) {
		t.Fatal("[DF3] the close never stopped the opening run")
	}
	open()
	closeReturns(t, "DF3", closing, "it waited past its deadline for the opening run")
	if o := run.Outcome(); o.Status != statusInterrupted {
		t.Errorf("[DF3] the opening run's outcome %+v, want interrupted by the close, not its open's error", o)
	}
	if n, status := b.endsOf("s2"); n != 1 || status != statusInterrupted {
		t.Errorf("[DF3] the root's file holds %d end(s) of s2, the last %q, want its own, interrupted", n, status)
	}
}

// closeQuestionPending: a minion's question pending at the client when its
// root closes (session/close) or the app exits (Agent.Close): the run's
// context ends, the question returns cancelled, the run ends interrupted, and
// the client's later "allow always" saves no rule and runs no write (G11).
func closeQuestionPending(agentClose bool) func(*testing.T) {
	return func(t *testing.T) {
		setCloseWait(t, time.Hour) // the close waits for the run; one that waited out the deadline would hang
		asked, answer := make(chan struct{}), make(chan struct{})
		var askedOnce, answerOnce sync.Once
		let := func() { answerOnce.Do(func() { close(answer) }) }
		t.Cleanup(let)
		var cancelledAtClient atomic.Bool
		ask := &askClient{ask: func(ctx context.Context, _ acp.RequestPermissionRequest) (acp.RequestPermissionResponse, error) {
			askedOnce.Do(func() { close(asked) })
			select {
			case <-ctx.Done():
				cancelledAtClient.Store(true)
				<-answer
			case <-answer:
			}
			return selected(allowAlways), nil
		}}
		var saved atomic.Int32
		f := askRoot(t, "G11", Options{SaveSetting: func(string, string) error { saved.Add(1); return nil }},
			acp.ClientCapabilities{}, ask)
		f.writeScript("s2")
		job := writeJob("")
		job.Background, job.ParentCall = true, ""
		job.Report = func(o subagent.Outcome) string { return subagent.Report(o, "general", "p/m", false) }
		run, err := (&minionTask{a: f.a, parent: f.root}).Start(t.Context(), job, nil)
		if err != nil {
			t.Fatalf("[G11] start: %v", err)
		}
		waitClosed(t, "G11", asked, "the minion's question never reached the client")
		closed := make(chan error, 1)
		go func() {
			if agentClose {
				closed <- f.a.Close()
				return
			}
			_, err := f.c.Client.CloseSession(context.WithoutCancel(t.Context()), acp.CloseSessionRequest{SessionId: f.root.id})
			closed <- err
		}()
		select {
		case err := <-closed:
			if err != nil {
				t.Errorf("[G11] the close: %v", err)
			}
		case <-time.After(defectBound):
			t.Fatalf("[G11] the close did not return within %v: the pending question outlived it", defectBound)
		}
		if !chanClosed(run.Done()) {
			t.Error("[G11] the close answered before the run whose question was pending ended")
		}
		if o := run.Outcome(); o.Status != statusInterrupted {
			t.Errorf("[G11] the run's outcome %+v, want interrupted", o)
		}
		let()
		if _, err := f.c.Client.ListSessions(t.Context(), acp.ListSessionsRequest{}); err != nil { // the late answer has arrived
			t.Fatal(err)
		}
		if n := saved.Load(); n != 0 {
			t.Errorf("[G11] %d rule(s) saved from the answer that came after the close, want none", n)
		}
		if _, err := os.Stat(filepath.Join(f.root.cwd, "s2.txt")); err == nil {
			t.Error("[G11] the minion's write ran after the close")
		}
	}
}

// keyedModel is a model whose call reads its request's text: a call whose
// text holds "deaf" waits until release, past its context's end; any other
// waits for its context's end. Each call's text is sent on began.
type keyedModel struct {
	*llmtest.Script
	release chan struct{}
	began   chan string
}

func newKeyedModel() *keyedModel {
	return &keyedModel{Script: llmtest.NewScript(), release: make(chan struct{}), began: make(chan string, 16)}
}

func (m *keyedModel) Stream(ctx context.Context, req *llm.Request) iter.Seq2[llm.Event, error] {
	var b strings.Builder
	for _, msg := range req.Messages {
		if msg.Role == llm.RoleUser {
			for _, c := range msg.Content {
				b.WriteString(c.Text)
			}
		}
	}
	text := b.String()
	m.began <- text
	return func(yield func(llm.Event, error) bool) {
		if strings.Contains(text, "deaf") {
			<-m.release
			if yield(llm.TextDelta{Text: "late"}, nil) {
				yield(llm.Done{StopReason: llm.StopEndTurn}, nil)
			}
			return
		}
		<-ctx.Done()
		yield(nil, ctx.Err())
	}
}

// keyedJob is a background job outside any turn whose prompt is text.
func keyedJob(text string) subagent.Job {
	job := bgJob()
	job.ParentCall = ""
	job.Request.Description, job.Request.Prompt = "look", text
	return job
}

// agentCloseManyRoots: Close over two roots, each with a deaf run and one
// that obeys its stop: every tree is shut at once, so both obeying runs end,
// interrupted, while both deaf runs still hold Close's one wait; let go, Close
// returns nil (L6).
func agentCloseManyRoots(t *testing.T) {
	setCloseWait(t, time.Hour) // Close waits for the deaf runs; one that waited out the deadline would hang
	m := newKeyedModel()
	var letOnce sync.Once
	release := func() { letOnce.Do(func() { close(m.release) }) }
	t.Cleanup(release)
	f := minionRoot(t, "L6", Options{Provider: func(*provider.ModelData, string, llm.Retry) (llm.Provider, error) { return m, nil }})
	resp, err := f.c.Client.NewSession(t.Context(), acp.NewSessionRequest{Cwd: t.TempDir(), McpServers: []acp.McpServer{}})
	if err != nil {
		t.Fatalf("[L6] the second root: %v", err)
	}
	roots := []*liveSession{f.root, f.session(resp.SessionId)}
	var obeying []subagent.Run
	for _, root := range roots {
		for _, text := range []string{"deaf: wait", "obey: wait"} {
			run, err := (&minionTask{a: f.a, parent: root}).Start(t.Context(), keyedJob(text), nil)
			if err != nil {
				t.Fatalf("[L6] start %q under %s: %v", text, root.id, err)
			}
			if strings.HasPrefix(text, "obey") {
				obeying = append(obeying, run)
			}
		}
	}
	for range 4 {
		select {
		case <-m.began:
		case <-time.After(defectBound):
			t.Fatal("[L6] the four runs' model calls never all began")
		}
	}
	closed := make(chan error, 1)
	go func() { closed <- f.a.Close() }()
	for _, run := range obeying {
		select {
		case <-run.Done():
		case <-time.After(defectBound):
			t.Fatalf("[L6] the obeying run %s never ended while the deaf runs held Close: its tree was not shut with the others", run.Session())
		}
		if o := run.Outcome(); o.Status != statusInterrupted {
			t.Errorf("[L6] the obeying run %s ended %+v, want interrupted", run.Session(), o)
		}
	}
	select {
	case err := <-closed:
		t.Fatalf("[L6] Close returned %v while the deaf runs were held, want it waiting within its one deadline", err)
	default:
	}
	release()
	select {
	case err := <-closed:
		if err != nil {
			t.Errorf("[L6] Close = %v, want nil", err)
		}
	case <-time.After(defectBound):
		t.Fatal("[L6] Close never returned once the deaf runs were let go")
	}
}

// agentCloseUndrainedMCP: a root whose session/close abandoned a run stays in
// Agent.closingRoots, its MCP servers open; Close reaches it and closes them,
// once; the drain hook, when the run ends, closes nothing more (L13, L26).
func agentCloseUndrainedMCP(t *testing.T) {
	setCloseWait(t, 50*time.Millisecond)
	drained := make(chan struct{})
	var drainOnce sync.Once
	b := newBG(t, "L13", Options{treeHooks: &subagent.Hooks{OnDrain: func() { drainOnce.Do(func() { close(drained) }) }}}, llmtest.Text("ok"))
	mcp := watchMCP(b.a)
	s2 := b.minion("s2", llmtest.Text("late"))
	release, _ := deafBound(t, s2, 1)
	run := b.startRun(t, b.root, 1)
	<-s2.reached(1)
	closeReturns(t, "L13", b.closeAsync(t), "it waited for the deaf run past its deadline")
	if n := mcp.of(b.root.id); n != 0 {
		t.Errorf("[L13] the root's MCP servers were closed %d time(s) at the session/close's answer, under an abandoned run; want none", n)
	}
	if err := b.a.Close(); err != nil {
		t.Errorf("[L13] Close = %v, want nil", err)
	}
	if n := mcp.of(b.root.id); n != 1 {
		t.Errorf("[L13,L26] Close left the closing root's MCP servers closed %d time(s), want once: it reaches the undrained root", n)
	}
	release()
	waitRun(t, "L13", run)
	waitClosed(t, "L13", drained, "the root's tree never drained once its abandoned run ended")
	if n := mcp.of(b.root.id); n != 1 {
		t.Errorf("[L13,L24] after the drain the root's MCP servers were closed %d time(s), want once", n)
	}
}

// agentCloseAbandonedNil: Close with a run abandoned at its deadline returns
// nil: an abandoned run is logged, not reported as an error (L15, W5).
func agentCloseAbandonedNil(t *testing.T) {
	setCloseWait(t, 50*time.Millisecond)
	logs := &syncBuffer{}
	b := newBG(t, "L15", Options{Logger: slog.New(slog.NewTextHandler(logs, nil))}, llmtest.Text("ok"))
	s2 := b.minion("s2", llmtest.Text("late"))
	release, _ := deafBound(t, s2, 1)
	run := b.startRun(t, b.root, 1)
	<-s2.reached(1)
	if err := b.a.Close(); err != nil {
		t.Errorf("[L15,W5] Close with an abandoned run = %v, want nil: only log-close errors are returned", err)
	}
	if !warnedAbandoned(logs, "s2") {
		t.Errorf("[L15] no warning names s2 abandoned by Close:\n%s", logs.String())
	}
	release()
	waitRun(t, "L15", run)
	nodeEnded(t, "L15,BR72", b.root, run.Session()) // the run's tail, which reads closeWait (BR72)
}

// agentCloseMCPOnce: Close during a session/close's wait, the run then let go:
// the session/close's step (6), Close and the tree's drain hook are all
// reached, and the root's MCP servers are closed once (L24).
func agentCloseMCPOnce(t *testing.T) {
	setCloseWait(t, time.Hour)
	stops := &stopLog{}
	drained := make(chan struct{})
	var drainOnce sync.Once
	hooks := stops.hooks()
	hooks.OnDrain = func() { drainOnce.Do(func() { close(drained) }) }
	b := newBG(t, "L24", Options{treeHooks: hooks}, llmtest.Text("ok"))
	mcp := watchMCP(b.a)
	s2 := b.minion("s2", llmtest.Text("late"))
	release, _ := deafBound(t, s2, 1)
	run := b.startRun(t, b.root, 1)
	<-s2.reached(1)
	closing := b.closeAsync(t)
	waitStop(t, "L24", stops, "s2", subagent.CauseClose)
	agentClosed := make(chan error, 1)
	go func() { agentClosed <- b.a.Close() }()
	waitStop(t, "L24", stops, "s2", subagent.CauseExit)
	release()
	waitRun(t, "L24", run)
	nodeEnded(t, "L24,BR72", b.root, run.Session()) // the run's tail, which reads closeWait (BR72)
	closeReturns(t, "L24", closing, "it never answered once the run ended")
	select {
	case err := <-agentClosed:
		if err != nil {
			t.Errorf("[L24] Close = %v, want nil", err)
		}
	case <-time.After(defectBound):
		t.Fatal("[L24] Close never returned once the run ended")
	}
	waitClosed(t, "L24", drained, "the root's tree never drained")
	if n := mcp.of(b.root.id); n != 1 {
		t.Errorf("[L24] the root's MCP servers were closed %d time(s) by the session/close, Close and the drain hook, want once", n)
	}
}
