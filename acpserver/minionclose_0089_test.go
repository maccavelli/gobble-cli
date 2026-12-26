package acpserver

import (
	"context"
	"fmt"
	"iter"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	acp "github.com/maccavelli/acp-go-sdk2"

	"github.com/maccavelli/gobble-cli/acpclient/acptest"
	"github.com/maccavelli/gobble-cli/jsonx"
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
		for _, at := range []string{"at_before_close", "at_after_remove", "during_wait", "after_wait", "exit_deadline_first"} {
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
	t.Run("close_wait_skipped_at_input_end", closeWaitSkippedAtInputEnd)
	t.Run("minion_step_bounded", func(t *testing.T) {
		t.Run("deaf_terminal_release", closeDeafTerminalRelease)
		t.Run("minion_write_stuck", closeMinionWriteStuck)
	})
	t.Run("release_after_deadline", closeReleaseAfterDeadline)
	t.Run("depth2_before_depth1_rollup", func(t *testing.T) { closeDepth2BeforeRollup(t, false) })
	t.Run("agent_close", func(t *testing.T) { closeDepth2BeforeRollup(t, true) })
	t.Run("release_reads_deadline_only_with_terminals", func(t *testing.T) {
		t.Run("no_terminals_no_read", releaseNoTerminalsNoRead)
	})
	t.Run("report_after_close_reconciled", closeReportAfterCloseReconciled)
	// P5d (0089-MADR BR123, BR124).
	t.Run("release_many_terminals", closeReleaseManyTerminals)
	t.Run("own_release_each_bound", ownReleaseEachBound)
}

// termsPerMinion is how many terminals BR123's and BR124's minion holds.
const termsPerMinion = 3

// closeReleaseManyTerminals: one direct minion holds three terminals on a
// client that never answers a release; the root's session/close, on a
// goroutine, sends all three releases at once, each under its own bound, so
// the client has all three with the fake clock unmoved; the close answers by
// its deadline, and the minion's releases have all ended, at the hook
// afterCloseRelease, no later than closeWait after the close's call
// (0089-MADR BR123, BR114). In a testing/synctest bubble: the bounds are on
// the fake clock.
func closeReleaseManyTerminals(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		setCloseWait(t, 50*time.Millisecond)
		deaf := &deafReleaseClient{never: make(chan struct{})}
		opts := Options{Models: oneProvider,
			Settings: func(string) SessionSettings { return SessionSettings{Subagents: SubagentSettings{Enabled: true}} }}
		f := startMinionsWith(t, "BR123", opts, fsCaps, acp.NewSessionRequest{},
			func(c *acptest.Client) acp.Client { deaf.Client = c; return deaf })
		f.a.offerMinions = true
		t.Cleanup(func() { close(deaf.never) }) // before the connection's cleanup, which waits for its handlers
		released := make(chan time.Time, 1)
		f.a.afterCloseRelease = func(id acp.SessionId) { // set before any close
			if id == "m1" {
				released <- time.Now()
			}
		}
		f.open(t, "BR123", f.root, minionJob("bash"), "m1")
		for range termsPerMinion {
			if _, err := f.rootConn().CreateTerminal(t.Context(), acp.CreateTerminalRequest{SessionId: "m1", Command: "echo"}); err != nil {
				t.Fatalf("[BR123] m1's terminal: %v", err)
			}
		}
		start := time.Now()
		closed := make(chan error, 1)
		go func() {
			_, err := f.c.Client.CloseSession(context.WithoutCancel(t.Context()), acp.CloseSessionRequest{SessionId: f.root.id})
			closed <- err
		}()
		synctest.Wait() // every release sent is held by the client; the clock has not moved
		if n := deaf.asked.Load(); n != termsPerMinion || time.Since(start) != 0 {
			t.Errorf("[BR123,BR114] the client was sent %d of %d terminal release(s) within one closeWait (%v after the close's call)",
				n, termsPerMinion, time.Since(start))
		}
		if err := <-closed; err != nil {
			t.Errorf("[L3,BR123] the root's close answered %v, want success", err)
		}
		if since := time.Since(start); since > closeWait {
			t.Errorf("[L3,BR123] the close answered %v after its call, after its deadline closeWait %v", since, closeWait)
		}
		at := <-released
		if since := at.Sub(start); since > closeWait {
			t.Errorf("[BR123,BR114] m1's releases ended %v after the close's call, want within closeWait %v: they outlived the close by more than one bound",
				since, closeWait)
		}
	})
}

// ownReleaseEachBound: a background run s2 holds three terminals on a client
// that never answers a release, and its turn ends; its own end-of-run
// release, past its node's End, sends all three at once, each with its own
// deadline, so the client has all three with the fake clock unmoved since
// the End, and the run's tail, whose last step is its stop, returns no later
// than closeWait after the End (0089-MADR BR124, BR111). In a
// testing/synctest bubble.
func ownReleaseEachBound(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		setCloseWait(t, 50*time.Millisecond)
		cl := &deafReleaseClient{never: make(chan struct{})}
		b := newBGTerminal(t, "BR124", Options{}, func(c *acptest.Client) acp.Client { cl.Client = c; return cl }, llmtest.Text("ok"))
		t.Cleanup(func() { close(cl.never) }) // before the connection's cleanup, which waits for its handlers
		ended := make(chan time.Time, 1)
		b.a.afterNodeEnd = func(r *minionRun) { // set before the run starts
			if r.id == "s2" {
				ended <- time.Now()
			}
		}
		s2 := b.minion("s2", llmtest.Text("found"))
		let := s2.holdDeaf(1)
		t.Cleanup(let)
		run := b.startRun(t, b.root, 1)
		<-s2.reached(1)
		for range termsPerMinion {
			if _, err := b.rootConn().CreateTerminal(t.Context(), acp.CreateTerminalRequest{SessionId: "s2", Command: "echo"}); err != nil {
				t.Fatalf("[BR124] s2's terminal: %v", err)
			}
		}
		let()
		synctest.Wait() // the run's node has ended and its releases are sent, held by the client
		var endAt time.Time
		select {
		case endAt = <-ended:
		default:
			t.Fatal("[BR124] s2's node never ended after its turn")
		}
		if n := cl.asked.Load(); n != termsPerMinion || time.Since(endAt) != 0 {
			t.Errorf("[BR124,BR111] the client was sent %d of %d terminal release(s) within one closeWait (%v after the node's End)",
				n, termsPerMinion, time.Since(endAt))
		}
		<-run.ctx.Done() // the tail's last step, the run's stop, after its release
		if since := time.Since(endAt); since > closeWait {
			t.Errorf("[BR124,BR111] s2's tail returned %v after its node's End, want within closeWait %v", since, closeWait)
		}
		nodeEnded(t, "BR124", b.root, "s2")
	})
}

// closeReportAfterCloseReconciled: a report after the parent closed (0089-MADR
// T10; PLT10). Only an abandoned run can end then: a background run whose
// tool is deaf to its cancel is abandoned at the close's deadline; let go
// after the close answered, it ends, and every write it makes to the closed
// root is refused by the seal: the root's file holds no end, report or
// roll-up of it. Reloaded, the root's next prompt reconciles it: one end,
// interrupted, and one report, interrupted, which that prompt's request
// carries. In a testing/synctest bubble: the close's deadline is on the fake
// clock, and synctest.Wait says the run's whole tail is over (BR72).
func closeReportAfterCloseReconciled(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		st := newRollStore()
		setCloseWait(t, 50*time.Millisecond)
		b := newBG(t, "T10", Options{Store: st}, llmtest.Text("ok"))
		b.hold.deaf = true
		var letTool sync.Once
		release := func() { letTool.Do(func() { close(b.hold.release) }) }
		t.Cleanup(release)
		b.minion("s2", llmtest.ToolCall("h1", "hold", `{}`), llmtest.Text("late"))
		run, err := (&minionTask{a: b.a, parent: b.root}).Start(t.Context(), holdJob(), nil)
		if err != nil {
			t.Fatalf("[T10] start: %v", err)
		}
		<-b.hold.entered
		closeReturns(t, "T10", b.closeAsync(t), "it waited for the deaf tool past its deadline")
		release()
		<-run.Done()
		synctest.Wait() // the run's whole tail is over: its late writes were made, or refused
		entries := storedEntries(t, st, "s1")
		ends, reports := 0, 0
		for _, e := range customs[minionEnd](entries, customMinionEnd) {
			if e.Session == "s2" {
				ends++
			}
		}
		for _, r := range customs[minionReport](entries, customMinionReport) {
			if r.Session == "s2" {
				reports++
			}
		}
		if rolls := len(rollUpsOf(entries, "s2")); ends != 0 || reports != 0 || rolls != 0 {
			t.Fatalf("[T10,K6] the closed root's file holds %d end(s), %d report(s) and %d roll-up(s) of s2 after its late end, want none: the seal refuses them",
				ends, reports, rolls)
		}
		loadRoot(t, "T10", b.c, rootCwd(t, st))
		if _, err := prompt(t, b.c, "s1", "next"); err != nil {
			t.Fatalf("[T10] the reloaded root's prompt: %v", err)
		}
		entries = storedEntries(t, st, "s1")
		var endStatus []string
		for _, e := range customs[minionEnd](entries, customMinionEnd) {
			if e.Session == "s2" {
				endStatus = append(endStatus, e.Status)
			}
		}
		var reportStatus []string
		for _, r := range customs[minionReport](entries, customMinionReport) {
			if r.Session == "s2" {
				reportStatus = append(reportStatus, r.Status)
			}
		}
		if len(endStatus) != 1 || endStatus[0] != statusInterrupted {
			t.Errorf("[T10] after the reload's prompt the root's file holds the end(s) %q of s2, want one, interrupted", endStatus)
		}
		if len(reportStatus) != 1 || reportStatus[0] != statusInterrupted {
			t.Errorf("[T10] after the reload's prompt the root's file holds the report(s) %q of s2, want one, interrupted", reportStatus)
		}
		reqs := b.rootModel().Requests()
		if len(reqs) == 0 || !strings.Contains(strings.Join(requestTexts(reqs[len(reqs)-1]), "\n"), `session="s2"`) {
			t.Errorf("[T10] the reloaded root's prompt's request does not carry s2's interrupted report")
		}
	})
}

// releaseNoTerminalsNoRead: a conn holding no terminal of the id;
// releaseTerminals runs on a goroutine while the test, with no
// synchronisation between them, writes closeWait through setCloseWait; the
// goroutine is joined on a sync.WaitGroup. Under go test -race there is no
// race report: with no terminals left the release reads no deadline, so a
// run's tail past its node's End reads none either (0089-MADR BR111, BR72).
// Its id's sweep mark is set all the same (R21).
func releaseNoTerminalsNoRead(t *testing.T) {
	c := &minionConn{terminals: map[acp.TerminalId]acp.SessionId{"term-1": "m9"}, swept: map[acp.SessionId]bool{}}
	var wg sync.WaitGroup
	wg.Go(func() { c.releaseTerminals(context.Background(), "m1") })
	setCloseWait(t, 50*time.Millisecond) // the write a deadline read at the release would race (BR111)
	wg.Wait()
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.swept["m1"] {
		t.Error("[BR111,R21] the release with no terminals left did not mark m1 swept")
	}
	if c.terminals["term-1"] != "m9" {
		t.Error("[BR111] the release of m1 took another minion's terminal")
	}
}

// TestAgentClose_0089: Close over every root, live or closing (0089-MADR L6,
// L13, L15, L24, W5).
func TestAgentClose_0089(t *testing.T) {
	t.Run("many_roots_one_deadline", agentCloseManyRoots)
	t.Run("mcp_of_undrained_tree", agentCloseUndrainedMCP)
	t.Run("abandoned_returns_nil", agentCloseAbandonedNil)
	t.Run("mcp_closed_once", agentCloseMCPOnce)
	t.Run("closed_marked_before_shutdown", agentCloseMarkedBeforeShutdown)
	t.Run("after_close_abandoned", afterCloseAbandoned)
	t.Run("closing_roots", func(t *testing.T) {
		t.Run("during_close", closingDuringClose)
		t.Run("after_close", closingAfterClose)
		t.Run("given_over", closingGivenOver)
		t.Run("undrained_stays", closingUndrainedStays)
		t.Run("drained_later", closingDrainedLater)
		t.Run("reload_then_close", closingReloadThenClose)
		t.Run("drain_off_reader", closingDrainOffReader)
	})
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
//
// Both deadlines are set in every leg (BR87): closeWait and exitWait an hour
// where the closes wait for the run, 50 ms in after_wait. The leg
// exit_deadline_first holds the order exitWait's shorter deadline opens:
// closeWait an hour, exitWait 50 ms, a deaf s2; Agent.Close, run during the
// session/close's wait, abandons s2 (Agent.abandoned, its session sealed
// through run.abandon) and closes the root; the session/close, whose
// abandonRest then finds the root's minionConn taken, answers without error
// once s2 is let go; the root's log is closed once.
//
// after_wait runs in a testing/synctest bubble and ends with synctest.Wait(),
// which returns once the run's goroutine is gone, so the run's whole tail is
// over before setCloseWait's restore (0089-MADR BR72's 2026-12-24 note, "Fix
// the two tests in 3b2 (Recommended)").
func closeTwoClosers(t *testing.T, at string) {
	if at == "after_wait" {
		synctest.Test(t, func(t *testing.T) {
			closeTwoClosersAt(t, at)
			synctest.Wait() // the rest of the run's tail, past its node's End (BR72)
		})
		return
	}
	closeTwoClosersAt(t, at)
}

// closeTwoClosersAt is closeTwoClosers' leg at.
func closeTwoClosersAt(t *testing.T, at string) {
	deaf := at == "during_wait" || at == "after_wait" || at == "exit_deadline_first"
	switch at {
	case "after_wait":
		setCloseWait(t, 50*time.Millisecond)
		setExitWait(t, 50*time.Millisecond)
	case "exit_deadline_first":
		setCloseWait(t, time.Hour)
		setExitWait(t, 50*time.Millisecond)
	default:
		setCloseWait(t, time.Hour) // the closes wait for the run; one that waited out the deadline would hang
		setExitWait(t, time.Hour)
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
	case "exit_deadline_first":
		closing = b.closeAsync(t)
		waitStop(t, "L5,BR87", stops, "s2", subagent.CauseClose)
		go closeAgent()
	}
	var c closedAt
	select {
	case c = <-got:
	case <-time.After(defectBound):
		t.Fatalf("[L5] Agent.Close never returned (%s)", at)
	}
	if at == "exit_deadline_first" {
		b.a.mu.Lock()
		abandoned := b.a.abandoned["s2"]
		b.a.mu.Unlock()
		if !abandoned {
			t.Errorf("[L5,BR87] Agent.Close's exitWait passed with s2 deaf, and s2 is not in Agent.abandoned")
		}
		if ms := run.opened(); ms == nil || !ms.sealed.Load() {
			t.Errorf("[L5,BR87] the abandoned s2's session is not sealed at Agent.Close's return, want it sealed through run.abandon")
		}
		release()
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
// it; then its tail is awaited (0089-MADR BR77, RS5, L3, BR72). It runs in a
// testing/synctest bubble and ends with synctest.Wait(), which returns once
// the run's goroutine is gone (BR72's 2026-12-24 note, "Fix the two tests in
// 3b2 (Recommended)").
func closeAbandonedWhileOpening(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		closeAbandonedWhileOpeningIn(t)
		synctest.Wait() // the rest of the run's tail, past its node's End (BR72)
	})
}

// closeAbandonedWhileOpeningIn is closeAbandonedWhileOpening's body.
func closeAbandonedWhileOpeningIn(t *testing.T) {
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
	if !eventually(func() bool { return run.ctx.Err() != nil }) {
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
// interrupted, while both deaf runs still hold Close's one wait (L6). Restated
// by 0089-MADR BR120: held past that deadline, exitWait, each deaf turn is
// named in Close's warning with waited=exitWait, and Close returns nil; then
// the deaf runs are let go and end.
func agentCloseManyRoots(t *testing.T) {
	setCloseWait(t, time.Hour) // a session/close's bound, kept apart from Close's exitWait (BR120)
	m := newKeyedModel()
	var letOnce sync.Once
	release := func() { letOnce.Do(func() { close(m.release) }) }
	t.Cleanup(release)
	logs := &syncBuffer{}
	f := minionRoot(t, "L6", Options{Provider: func(*provider.ModelData, string, llm.Retry) (llm.Provider, error) { return m, nil },
		Logger: slog.New(slog.NewTextHandler(logs, nil))})
	resp, err := f.c.Client.NewSession(t.Context(), acp.NewSessionRequest{Cwd: t.TempDir(), McpServers: []acp.McpServer{}})
	if err != nil {
		t.Fatalf("[L6] the second root: %v", err)
	}
	roots := []*liveSession{f.root, f.session(resp.SessionId)}
	var obeying, deaf []subagent.Run
	for _, root := range roots {
		for _, text := range []string{"deaf: wait", "obey: wait"} {
			run, err := (&minionTask{a: f.a, parent: root}).Start(t.Context(), keyedJob(text), nil)
			if err != nil {
				t.Fatalf("[L6] start %q under %s: %v", text, root.id, err)
			}
			if strings.HasPrefix(text, "obey") {
				obeying = append(obeying, run)
			} else {
				deaf = append(deaf, run)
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
	// Restated by 0089-MADR BR120: the deaf runs stay held past Close's one
	// deadline, exitWait, so Close names each deaf turn in its warning, whose
	// waited is its own bound, exitWait, not a session/close's closeWait (an
	// hour here); Close returns nil (L15: an abandoned run is no error); then
	// the deaf runs are let go.
	select {
	case err := <-closed:
		if err != nil {
			t.Errorf("[L6] Close = %v, want nil", err)
		}
	case <-time.After(defectBound):
		t.Fatal("[L6,BR120] Close never returned at its one deadline with the deaf runs held")
	}
	warned := logLines(logs, "a closing minion's turn did not release in time")
	if len(warned) != 2 {
		t.Errorf("[BR120,R337] %d warning(s) of a closing minion's turn, want 2, one per deaf run: %q", len(warned), warned)
	}
	for _, line := range warned {
		if !strings.Contains(line, " waited="+exitWait.String()) {
			t.Errorf("[BR120] Close's warning logs %q, want waited=%v, Close's own bound (exitWait)", line, exitWait)
		}
	}
	release()
	for _, run := range deaf {
		select {
		case <-run.Done():
		case <-time.After(defectBound):
			t.Fatalf("[L6] the deaf run %s never ended once let go", run.Session())
		}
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

// setExitWait changes exitWait for the test, its restore registered before
// the change (R403, BR79).
func setExitWait(t *testing.T, d time.Duration) {
	t.Helper()
	old := exitWait
	t.Cleanup(func() { exitWait = old })
	exitWait = d
}

// abandonWarnings counts the close's warnings naming minion id abandoned
// (0089-MADR L3, BR88).
func abandonWarnings(logs *syncBuffer, id string) int {
	n := 0
	for _, line := range logLines(logs, "abandoned") {
		if strings.Contains(line, "session="+id+" ") {
			n++
		}
	}
	return n
}

// abandonedIDs are the ids in a's Agent.abandoned, sorted (0089-MADR L3,
// L14, BR100).
func abandonedIDs(a *Agent) []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	out := make([]string, 0, len(a.abandoned))
	for id := range a.abandoned {
		out = append(out, string(id))
	}
	slices.Sort(out)
	return out
}

// closeWaitSkippedAtInputEnd: a session/close's wait holds two runs, s2 and
// s4, each deaf to its stop, s4 started once s2's open is done (BR142); the
// input ends (Agent.endConnection, as the input wrapper calls it): the
// handler answers at once, before exitWait begins, with the root's abandon
// channel open and Agent.abandoned empty (BR100's wired check and PLL22b's
// catch, as restated) and the root's log open. Agent.Close then finishes the
// close within exitWait: s2, let go inside it, writes its own interrupted
// end; s4 is abandoned, with one warning; the root's log is sealed and closed
// once. Both deaf calls are let go and each run's tail waited for before the
// leg returns (BR79). Its variant deaf_root_turn: a root turn deaf to its
// context and no run (BR102).
func closeWaitSkippedAtInputEnd(t *testing.T) {
	t.Run("deaf_root_turn", closeWaitSkippedDeafRootTurn)
	synctest.Test(t, func(t *testing.T) {
		setCloseWait(t, time.Hour)
		setExitWait(t, 1500*time.Millisecond)
		stops := &stopLog{}
		st := newCloseCountStore()
		logs := &syncBuffer{}
		b := newBG(t, "L22", Options{Store: st, treeHooks: stops.hooks(), Logger: slog.New(slog.NewTextHandler(logs, nil))}, llmtest.Text("ok"))
		// The second run starts once s2's open is done, so its id is s4: a
		// minion's open draws one id from the Agent's source, which a start
		// made beside it would race for (0089-MADR BR142).
		s2, s4 := b.minion("s2", llmtest.Text("late")), b.minion("s4", llmtest.Text("late"))
		rel2, rel4 := s2.holdDeaf(1), s4.holdDeaf(1)
		t.Cleanup(rel2)
		t.Cleanup(rel4)
		run2 := b.startRun(t, b.root, 1)
		<-s2.reached(1)
		run4 := b.startRun(t, b.root, 1)
		if got := run4.Session(); got != "s4" {
			t.Fatalf("[L22,BR142] the run started after s2's open is %s, want s4: s2's open drew no id", got)
		}
		<-s4.reached(1)
		closing := b.closeAsync(t)
		waitStop(t, "L22", stops, "s2", subagent.CauseClose)
		synctest.Wait() // the close waits on its runs
		b.a.endConnection()
		synctest.Wait()
		select {
		case err := <-closing:
			if err != nil {
				t.Errorf("[L22] the session/close answered %v at the input's end, want success", err)
			}
		default:
			t.Fatal("[L22] the session/close did not answer at the input's end: its wait reads only its deadline")
		}
		// BR100's wired check and PLL22b's catch, restated onto what a close's
		// mark does ("Restate onto the abandon channel (Recommended)"): the
		// root's abandon channel, which Agent.abandonRest closes, is open and
		// Agent.abandoned is empty.
		if chanClosed(b.root.abandon) {
			t.Error("[L22,BR100] the root's abandon channel is closed at the session/close's return, want open")
		}
		if got := abandonedIDs(b.a); len(got) != 0 {
			t.Errorf("[L22,BR100] Agent.abandoned holds %v at the session/close's return, want none", got)
		}
		if n := st.count(b.root.id); n != 0 {
			t.Errorf("[L22] the session/close closed the root's log %d time(s) at the input's end, want it left to Agent.Close", n)
		}
		start := time.Now()
		closed := make(chan error, 1)
		go func() { closed <- b.a.Close() }()
		synctest.Wait()
		rel2() // inside exitWait
		waitRun(t, "L22", run2)
		var err error
		select {
		case err = <-closed:
		case <-time.After(defectBound):
			t.Fatal("[L22] Agent.Close never returned")
		}
		if err != nil {
			t.Errorf("[L22] Agent.Close = %v, want nil", err)
		}
		if since := time.Since(start); since > exitWait {
			t.Errorf("[L22,L21] Agent.Close returned %v after its call, want within exitWait %v", since, exitWait)
		}
		if n, status := b.endsOf("s2"); n != 1 || status != statusInterrupted {
			t.Errorf("[L22] the root's file holds %d end(s) of s2, the last %q; want its own interrupted end", n, status)
		}
		if n, _ := b.endsOf("s4"); n != 0 {
			t.Errorf("[L22] the root's file holds %d end(s) of the abandoned s4, want none", n)
		}
		b.a.mu.Lock()
		abandoned := b.a.abandoned["s4"]
		b.a.mu.Unlock()
		if !abandoned {
			t.Error("[L22,BR100] s4, deaf past exitWait, is not in Agent.abandoned")
		}
		if n := abandonWarnings(logs, "s4"); n != 1 {
			t.Errorf("[L22,BR100] %d abandonment warning(s) name s4, want one:\n%s", n, logs.String())
		}
		if !b.root.sealed.Load() || st.count(b.root.id) != 1 {
			t.Errorf("[L22] the root after Agent.Close: sealed %v, its log closed %d time(s); want sealed and closed once", b.root.sealed.Load(), st.count(b.root.id))
		}
		rel4()
		waitRun(t, "L22,BR79", run4)
		nodeEnded(t, "L22,BR79", b.root, "s2")
		nodeEnded(t, "L22,BR79", b.root, "s4")
		synctest.Wait() // the rest of each tail, past its node's End: the deferred terminal release reads closeWait (BR79)
	})
}

// closeWaitSkippedDeafRootTurn: a root turn deaf to its context and no run;
// the input ends while the session/close waits on the turn's idle: the
// handler answers before exitWait begins, the root's log still open;
// Agent.Close then closes it once (BR102).
func closeWaitSkippedDeafRootTurn(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		setCloseWait(t, time.Hour)
		setExitWait(t, 1500*time.Millisecond)
		st := newCloseCountStore()
		b := newBG(t, "BR102", Options{Store: st}, llmtest.Text("late"))
		release := b.rootModel().holdDeaf(1)
		t.Cleanup(release)
		done := b.promptAsync(t, "go")
		waitClosed(t, "BR102", b.rootModel().reached(1), "the root's model call never began")
		closing := b.closeAsync(t)
		synctest.Wait() // the close waits on the root turn's idle
		b.a.endConnection()
		synctest.Wait()
		select {
		case err := <-closing:
			if err != nil {
				t.Errorf("[L22,BR102] the session/close answered %v at the input's end, want success", err)
			}
		default:
			t.Fatal("[L22,BR102] the session/close did not answer at the input's end")
		}
		if n := st.count(b.root.id); n != 0 {
			t.Errorf("[L22,BR102] the session/close closed the root's log at the input's end under its live turn (%d close(s)), want it left to Agent.Close", n)
		}
		if err := b.a.Close(); err != nil {
			t.Errorf("[L22,BR102] Agent.Close = %v, want nil", err)
		}
		if n := st.count(b.root.id); n != 1 {
			t.Errorf("[L22,BR102] Agent.Close left the root's log closed %d time(s), want once", n)
		}
		release()
		<-done
	})
}

// afterCloseAbandoned: closeWait 50 ms, exitWait an hour; a session/close
// abandons a deaf s2 and answers; Agent.Close then returns at once, not
// waiting for s2 a second time, with one abandonment warning for s2 in all
// (BR88's wired leg). It runs in a synctest bubble, so the run's whole tail,
// which reads closeWait past its node's End, is waited for before the
// restores (BR79; P5c pass 3b1).
func afterCloseAbandoned(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		setCloseWait(t, 50*time.Millisecond)
		setExitWait(t, time.Hour)
		logs := &syncBuffer{}
		b := newBG(t, "BR88", Options{Logger: slog.New(slog.NewTextHandler(logs, nil))}, llmtest.Text("ok"))
		s2 := b.minion("s2", llmtest.Text("late"))
		// Held until the leg lets it go, not by deafBound's 20 s, which equals
		// defectBound: a second wait for s2 would then end as s2 was let go,
		// and nothing would fail (PLBR88; P5c pass 3b1's test-side fix).
		release := s2.holdDeaf(1)
		t.Cleanup(release)
		run := b.startRun(t, b.root, 1)
		<-s2.reached(1)
		closeReturns(t, "BR88", b.closeAsync(t), "it waited for the deaf run past its deadline")
		closed := make(chan error, 1)
		go func() { closed <- b.a.Close() }()
		select {
		case err := <-closed:
			if err != nil {
				t.Errorf("[BR88,L21] Agent.Close = %v, want nil", err)
			}
		case <-time.After(defectBound):
			release()
			t.Fatal("[BR88,L21] Agent.Close never returned after the session/close abandoned s2")
		}
		if n := abandonWarnings(logs, "s2"); n != 1 {
			t.Errorf("[BR88] %d abandonment warning(s) name s2, want one in all:\n%s", n, logs.String())
		}
		release()
		waitRun(t, "BR88", run)
		nodeEnded(t, "BR88,BR79", b.root, run.Session())
		synctest.Wait() // the rest of the tail, past the node's End
	})
}

// deafReleaseClient is the outer client whose terminal/release never answers
// until the test lets it go; asked counts the releases it was sent. Its
// terminals are numbered, each its own id (acptest.Client gives every
// terminal one id).
type deafReleaseClient struct {
	*acptest.Client
	never chan struct{}
	asked atomic.Int32
	made  atomic.Int32
}

func (c *deafReleaseClient) CreateTerminal(context.Context, acp.CreateTerminalRequest) (acp.CreateTerminalResponse, error) {
	return acp.CreateTerminalResponse{TerminalId: acp.TerminalId(fmt.Sprintf("term-%d", c.made.Add(1)))}, nil
}

func (c *deafReleaseClient) ReleaseTerminal(context.Context, acp.ReleaseTerminalRequest) (acp.ReleaseTerminalResponse, error) {
	c.asked.Add(1)
	<-c.never
	return acp.ReleaseTerminalResponse{}, nil
}

// closeDeafTerminalRelease: two direct minions each left a terminal on a
// client that never answers their releases; the root's session/close releases
// them together, each bounded by the close's one deadline, so it answers by
// that deadline, closeWait after its call on the fake clock (0089-MADR BR91,
// L3).
func closeDeafTerminalRelease(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		setCloseWait(t, 50*time.Millisecond)
		deaf := &deafReleaseClient{never: make(chan struct{})}
		opts := Options{Models: oneProvider,
			Settings: func(string) SessionSettings { return SessionSettings{Subagents: SubagentSettings{Enabled: true}} }}
		f := startMinionsWith(t, "BR91", opts, fsCaps, acp.NewSessionRequest{},
			func(c *acptest.Client) acp.Client { deaf.Client = c; return deaf })
		f.a.offerMinions = true
		t.Cleanup(func() { close(deaf.never) }) // before the connection's cleanup, which waits for its handlers
		// Two minions, one terminal each, so the step's bound shows across
		// minions; each release has its own bound (BR114, BR123).
		for _, id := range []acp.SessionId{"m1", "m2"} {
			f.open(t, "BR91", f.root, minionJob("bash"), id)
			if _, err := f.rootConn().CreateTerminal(t.Context(), acp.CreateTerminalRequest{SessionId: id, Command: "echo"}); err != nil {
				t.Fatalf("[BR91] %s's terminal: %v", id, err)
			}
		}
		start := time.Now()
		if _, err := f.c.Client.CloseSession(t.Context(), acp.CloseSessionRequest{SessionId: f.root.id}); err != nil {
			t.Errorf("[L3,BR91] the root's close answered %v, want success", err)
		}
		if since := time.Since(start); since > closeWait {
			t.Errorf("[L3,BR91] the close answered after its deadline: %v after its call, its deadline closeWait %v", since, closeWait)
		}
		if n := deaf.asked.Load(); n != 2 {
			t.Errorf("[BR91] the client was sent %d terminal release(s), want m1's and m2's", n)
		}
	})
}

// closeReleaseAfterDeadline: a background run s2, deaf, abandoned past the
// root's close's deadline, and a direct minion m1 with no run going, each
// holding a terminal on a client that answers at once; the close reaches its
// step (5) with its deadline past and still sends both releases, off its own
// path under their own bound: the client receives both, and the close answers
// (0089-MADR BR114, BR70, BR91). Its variant client_gone. In a
// testing/synctest bubble: the deadlines are on the fake clock.
func closeReleaseAfterDeadline(t *testing.T) {
	t.Run("client_gone", closeReleaseClientGone)
	synctest.Test(t, func(t *testing.T) {
		b, cl, released, letS2, run := releaseAfterDeadlineSetup(t, 50*time.Millisecond, true)
		synctest.Wait() // every release sent has been answered and has ended
		if n := cl.asked.Load(); n != 2 {
			t.Errorf("[BR70,BR114] the client was sent %d terminal release(s), want 2: s2's, abandoned, and m1's", n)
		}
		for _, id := range []acp.SessionId{"s2", "m1"} {
			if !chanClosed(released[id]) {
				t.Errorf("[BR114] the close's release of %s's terminal never ended", id)
			}
		}
		letS2()
		waitRun(t, "BR114", run)
		nodeEnded(t, "BR114,BR79", b.root, "s2")
		synctest.Wait() // the rest of s2's tail
	})
}

// closeReleaseClientGone: closeReleaseAfterDeadline's variant client_gone:
// the client never answers a release, and closeWait, each release's own
// bound, is an hour; once the client has received both releases the
// connection ends, its input with it: both releases end then, the fake clock
// not moved, so none is left running to its bound (0089-MADR BR114).
func closeReleaseClientGone(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b, cl, released, letS2, run := releaseAfterDeadlineSetup(t, time.Hour, false)
		synctest.Wait() // both releases sent, held by the client
		if n := cl.asked.Load(); n != 2 {
			t.Errorf("[BR70,BR114] the client was sent %d terminal release(s), want 2: s2's, abandoned, and m1's", n)
		}
		start := time.Now()
		if err := b.c.Agent.Connection().Close(); err != nil {
			t.Logf("[BR114] the agent's connection's close: %v", err)
		}
		synctest.Wait()
		for _, id := range []acp.SessionId{"s2", "m1"} {
			if !chanClosed(released[id]) {
				t.Errorf("[BR114] the close's release of %s's terminal is still running after the input ended", id)
			}
		}
		if since := time.Since(start); since != 0 {
			t.Errorf("[BR114] the releases ended %v after the input ended, want at once: at their own bound, not at the input's end", since)
		}
		letS2()
		waitRun(t, "BR114", run)
		nodeEnded(t, "BR114,BR79", b.root, "s2")
		synctest.Wait()
	})
}

// newBGTerminal is newBGWith whose outer client advertises fsCaps, files and
// terminals, so a minion's terminal is made on it (0089-MADR BR114's legs).
func newBGTerminal(t *testing.T, row string, opts Options, wrap func(*acptest.Client) acp.Client, root ...llmtest.Turn) *bgFixture {
	t.Helper()
	b := &bgFixture{probes: map[string]*probe{}, hold: newHoldTool()}
	opts.Provider = func(_ *provider.ModelData, sid string, _ llm.Retry) (llm.Provider, error) { return b.probeOf(sid), nil }
	if opts.Tools == nil {
		opts.Tools = append(minionTestTools(), b.hold)
	}
	if opts.Subagents.MaxConcurrent == 0 {
		opts.Subagents.MaxConcurrent = 3
	}
	if opts.Models == nil {
		opts.Models = oneProvider
	}
	if opts.Settings == nil {
		opts.Settings = func(string) SessionSettings { return SessionSettings{Subagents: SubagentSettings{Enabled: true}} }
	}
	f := startMinionsWith(t, row, opts, fsCaps, acp.NewSessionRequest{}, wrap)
	f.a.offerMinions = true
	b.minionFixture = f
	b.probes[string(b.root.id)] = newProbe(root...)
	return b
}

// releaseAfterDeadlineSetup is release_after_deadline's fixture, in the
// caller's bubble: closeWait wait; a client whose terminal/release answers at
// once when answer is set and never otherwise; s2, a background run whose
// model call is deaf, and m1, a direct minion, each with one terminal; the
// hook afterCloseRelease closing each minion's channel of released; the
// root's close, answered, s2 abandoned at its deadline. letS2 lets s2's call
// go.
func releaseAfterDeadlineSetup(t *testing.T, wait time.Duration, answer bool) (b *bgFixture, cl *deafReleaseClient,
	released map[acp.SessionId]chan struct{}, letS2 func(), run *minionRun,
) {
	t.Helper()
	setCloseWait(t, wait)
	cl = &deafReleaseClient{never: make(chan struct{})}
	if answer {
		close(cl.never)
	}
	b = newBGTerminal(t, "BR114", Options{}, func(c *acptest.Client) acp.Client { cl.Client = c; return cl }, llmtest.Text("ok"))
	if !answer {
		t.Cleanup(func() { close(cl.never) }) // before the connection's cleanup, which waits for its handlers
	}
	released = map[acp.SessionId]chan struct{}{"s2": make(chan struct{}), "m1": make(chan struct{})}
	b.a.afterCloseRelease = func(id acp.SessionId) { // set before any close
		if ch := released[id]; ch != nil {
			close(ch)
		}
	}
	s2 := b.minion("s2", llmtest.Text("late"))
	letS2 = s2.holdDeaf(1)
	t.Cleanup(letS2)
	run = b.startRun(t, b.root, 1)
	<-s2.reached(1)
	b.open(t, "BR114", b.root, minionJob("bash"), "m1")
	for _, id := range []acp.SessionId{"s2", "m1"} {
		if _, err := b.rootConn().CreateTerminal(t.Context(), acp.CreateTerminalRequest{SessionId: id, Command: "echo"}); err != nil {
			t.Fatalf("[BR114] %s's terminal: %v", id, err)
		}
	}
	if err := <-b.closeAsync(t); err != nil {
		t.Fatalf("[BR114] the root's close answered %v, want success", err)
	}
	if _, live := b.root.runs.Lookup("s2"); !live {
		t.Fatal("[BR114] s2's node ended before its call was let go: it was not abandoned past the close's deadline")
	}
	return b, cl, released, letS2, run
}

// closeMinionWriteStuck: a direct minion's write to its own session/jsonl
// file is held inside the file's write, under its log's mutex, through
// jsonltest.SetBeforeWrite; the root's session/close, closeWait 50 ms,
// closes that minion's log by its one deadline (closeOnce with the close's
// at, BR62's CloseBy), so it answers within defectBound while the write is
// still held; once the write is let go, the minion's log closes and its
// writer lock is released (0089-MADR BR91, L3).
func closeMinionWriteStuck(t *testing.T) {
	setCloseWait(t, 50*time.Millisecond)
	st := jsonl.New(t.TempDir(), jsonl.Options{})
	f := minionRoot(t, "BR91", Options{Store: st}, llmtest.Text("ok"))
	f.rootPrompt(t, "BR91") // the root's file is written
	f.open(t, "BR91", f.root, minionJob("read"), "m1")
	entered, release := make(chan struct{}), make(chan struct{})
	var held atomic.Bool
	restore := jsonltest.SetBeforeWrite(func(path string) {
		// m1's file is made at its first write, named "<time>_m1.jsonl".
		if !strings.HasSuffix(filepath.Base(path), "_m1.jsonl") || !held.CompareAndSwap(false, true) {
			return
		}
		close(entered)
		<-release
	})
	t.Cleanup(restore)
	var once sync.Once
	let := func() { once.Do(func() { close(release) }) }
	t.Cleanup(let)
	turned := make(chan struct{})
	go func() {
		defer close(turned)
		_, _ = f.directTurn(context.WithoutCancel(t.Context()), "m1", "again") //nolint:errcheck // its answer is not this leg's
	}()
	waitClosed(t, "BR91", entered, "m1's turn never reached its file's write")
	closed := make(chan error, 1)
	go func() {
		_, err := f.c.Client.CloseSession(context.WithoutCancel(t.Context()), acp.CloseSessionRequest{SessionId: f.root.id})
		closed <- err
	}()
	select {
	case err := <-closed:
		if err != nil {
			t.Errorf("[L3,BR91] the root's close answered %v, want success", err)
		}
	case <-time.After(defectBound):
		let()
		t.Fatalf("[L3,BR91] the close answered after its deadline: no answer within defectBound %v while m1's write was held", defectBound)
	}
	select {
	case <-release:
		t.Fatal("[BR91] m1's write was let go before the close answered")
	default:
	}
	let()
	waitClosed(t, "BR91", turned, "m1's turn never returned once its write was let go")
	if !eventually(func() bool {
		l, err := st.Open(t.Context(), "m1")
		if err != nil {
			return false
		}
		_ = l.Close()
		return true
	}) {
		t.Error("[BR91] m1's log never closed after its held write returned: Store.Open stays refused")
	}
}

// closingEntryOf is root's entry in a's Agent.closingRoots, nil when it has
// none (0089-MADR L26).
func closingEntryOf(a *Agent, root *liveSession) *closingEntry {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.closingRoots[root]
}

// closingDuringClose: Agent.Close while a session/close holds at its hook
// afterRemove, after its step (1) and before its Shutdown: Close reaches the
// root through Agent.closingRoots, so onStop records CauseExit for its run, and
// Close returns with the run ended or abandoned (0089-MADR L26, L5).
func closingDuringClose(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		setCloseWait(t, time.Hour) // the run obeys its stop; a close that waited out a deadline would hang
		setExitWait(t, time.Hour)
		stops := &stopLog{}
		b := newBG(t, "L26", Options{treeHooks: stops.hooks()}, llmtest.Text("ok"))
		s2 := b.minion("s2", llmtest.Text("late"))
		t.Cleanup(s2.holdCall(1))
		run := b.startRun(t, b.root, 1)
		<-s2.reached(1)
		var reached, settled bool
		var closeErr error
		b.a.afterRemove = func(*liveSession) {
			reached = true
			closeErr = b.a.Close()
			b.a.mu.Lock()
			abandoned := b.a.abandoned["s2"]
			b.a.mu.Unlock()
			settled = chanClosed(run.Done()) || abandoned
		}
		closeReturns(t, "L26", b.closeAsync(t), "it waited for a run that obeys its stop")
		if !reached {
			t.Fatal("[L26] the session/close never reached its hook afterRemove")
		}
		if closeErr != nil {
			t.Errorf("[L26] Agent.Close during the session/close = %v, want nil", closeErr)
		}
		if !settled {
			t.Error("[L26] Agent.Close, run at the session/close's hook afterRemove, returned while the root's run s2 goes on: it missed the closing root")
		}
		if stopsOf(stops, "s2", subagent.CauseExit) == 0 {
			t.Errorf("[L26] onStop recorded no CauseExit for s2: Agent.Close did not reach the closing root, stops %+v", stops.all())
		}
		waitRun(t, "L26", run)
		nodeEnded(t, "L26,BR72", b.root, "s2")
		synctest.Wait() // the rest of the tail, past the node's End (BR79)
	})
}

// closingAfterClose: a completed session/close whose tree drained, its run
// ended on its stop, leaves Agent.closingRoots without the root: step (8)
// took its entry out (0089-MADR L26).
func closingAfterClose(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		setCloseWait(t, time.Hour)
		b := newBG(t, "L26", Options{}, llmtest.Text("ok"))
		s2 := b.minion("s2", llmtest.Text("late"))
		t.Cleanup(s2.holdCall(1))
		run := b.startRun(t, b.root, 1)
		<-s2.reached(1)
		closeReturns(t, "L26", b.closeAsync(t), "it waited for a run that obeys its stop")
		if e := closingEntryOf(b.a, b.root); e != nil {
			t.Errorf("[L26] a completed session/close with its tree drained left the root in Agent.closingRoots (%+v), want its entry taken out by step (8)", *e)
		}
		waitRun(t, "L26", run)
		nodeEnded(t, "L26,BR72", b.root, "s2")
		synctest.Wait() // the rest of the tail, past the node's End (BR79)
	})
}

// closingGivenOver: the input ends during a session/close's wait on a deaf
// run: the close answers, given over, and the root stays in
// Agent.closingRoots until Agent.Close takes it (0089-MADR L26, L22).
func closingGivenOver(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		setCloseWait(t, time.Hour)
		setExitWait(t, 1500*time.Millisecond)
		stops := &stopLog{}
		b := newBG(t, "L26", Options{treeHooks: stops.hooks()}, llmtest.Text("ok"))
		s2 := b.minion("s2", llmtest.Text("late"))
		release := s2.holdDeaf(1)
		t.Cleanup(release)
		run := b.startRun(t, b.root, 1)
		<-s2.reached(1)
		closing := b.closeAsync(t)
		waitStop(t, "L26", stops, "s2", subagent.CauseClose)
		synctest.Wait() // the close waits on its run
		b.a.endConnection()
		synctest.Wait()
		select {
		case err := <-closing:
			if err != nil {
				t.Errorf("[L26,L22] the session/close answered %v at the input's end, want success", err)
			}
		default:
			t.Fatal("[L26,L22] the session/close did not answer at the input's end")
		}
		if closingEntryOf(b.a, b.root) == nil {
			t.Error("[L26] the root given over at the input's end is not in Agent.closingRoots, want it kept for Agent.Close")
		}
		if err := b.a.Close(); err != nil {
			t.Errorf("[L26] Agent.Close = %v, want nil", err)
		}
		if closingEntryOf(b.a, b.root) != nil {
			t.Error("[L26] the root is still in Agent.closingRoots after Agent.Close, want the set taken whole")
		}
		if !b.root.sealed.Load() {
			t.Error("[L26] Agent.Close did not close the root given over to it: it is not sealed")
		}
		release()
		waitRun(t, "L26,BR79", run)
		nodeEnded(t, "L26,BR79", b.root, "s2")
		synctest.Wait() // the rest of the tail, past the node's End (BR79)
	})
}

// closingUndrainedStays: a run deaf past the session/close's deadline is
// abandoned; after the close answers the root is still in
// Agent.closingRoots, its tree not drained, and Agent.Close closes its MCP
// servers once (0089-MADR L26, L13).
func closingUndrainedStays(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		setCloseWait(t, 50*time.Millisecond)
		setExitWait(t, time.Hour)
		b := newBG(t, "L26", Options{}, llmtest.Text("ok"))
		mcp := watchMCP(b.a)
		s2 := b.minion("s2", llmtest.Text("late"))
		release := s2.holdDeaf(1)
		t.Cleanup(release)
		run := b.startRun(t, b.root, 1)
		<-s2.reached(1)
		closeReturns(t, "L26", b.closeAsync(t), "it waited for the deaf run past its deadline")
		if closingEntryOf(b.a, b.root) == nil {
			t.Error("[L26] the root whose tree has not drained (s2 abandoned) is not in Agent.closingRoots after its close, want it kept")
		}
		if n := mcp.of(b.root.id); n != 0 {
			t.Errorf("[L26,L13] the root's MCP servers were closed %d time(s) at the close's answer, under an abandoned run; want none", n)
		}
		if err := b.a.Close(); err != nil {
			t.Errorf("[L26] Agent.Close = %v, want nil", err)
		}
		if n := mcp.of(b.root.id); n != 1 {
			t.Errorf("[L26] Agent.Close closed the root's MCP servers %d time(s), want once: it reaches the undrained root", n)
		}
		release()
		waitRun(t, "L26", run)
		nodeEnded(t, "L26,BR72", b.root, "s2")
		synctest.Wait()
		if n := mcp.of(b.root.id); n != 1 {
			t.Errorf("[L26,L24] after s2 ended the root's MCP servers were closed %d time(s), want once", n)
		}
	})
}

// closingDrainedLater: the run abandoned by the session/close is let go after
// the close's answer; its end drains the tree, whose drain hook takes the
// root out of Agent.closingRoots and closes its MCP servers; a later
// Agent.Close does not close them again (0089-MADR L26, L24).
func closingDrainedLater(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		setCloseWait(t, 50*time.Millisecond)
		setExitWait(t, time.Hour)
		drained := make(chan struct{})
		var drainOnce sync.Once
		b := newBG(t, "L26", Options{treeHooks: &subagent.Hooks{OnDrain: func() { drainOnce.Do(func() { close(drained) }) }}},
			llmtest.Text("ok"))
		mcp := watchMCP(b.a)
		s2 := b.minion("s2", llmtest.Text("late"))
		release := s2.holdDeaf(1)
		t.Cleanup(release)
		run := b.startRun(t, b.root, 1)
		<-s2.reached(1)
		closeReturns(t, "L26", b.closeAsync(t), "it waited for the deaf run past its deadline")
		release()
		waitRun(t, "L26", run)
		waitClosed(t, "L26", drained, "the root's tree never drained once its abandoned run ended")
		synctest.Wait() // the drain hook's goroutine has run
		if closingEntryOf(b.a, b.root) != nil {
			t.Error("[L26] the drain hook left the root in Agent.closingRoots after its close's step (8), want it taken out")
		}
		if n := mcp.of(b.root.id); n != 1 {
			t.Errorf("[L26] the drain hook left the root's MCP servers closed %d time(s), want once", n)
		}
		if err := b.a.Close(); err != nil {
			t.Errorf("[L26] Agent.Close = %v, want nil", err)
		}
		if n := mcp.of(b.root.id); n != 1 {
			t.Errorf("[L26,L24] after a later Agent.Close the root's MCP servers were closed %d time(s), want once", n)
		}
	})
}

// closingReloadThenClose: a first session/close held at its hook afterSeal,
// after step (5) has closed the root's log; the root is loaded again, a new
// *liveSession under the same id, and a second close of it is held at its
// hook afterRemove; the first is let go: after its step (8) Agent.closingRoots
// still holds the second close's entry, under its own key, and Agent.Close
// then reaches the reloaded root (0089-MADR L26).
func closingReloadThenClose(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		setCloseWait(t, time.Hour)
		setExitWait(t, time.Hour)
		st := newRollStore()
		b := newBG(t, "L26", Options{Store: st}, llmtest.Text("ok"))
		b.rootPrompt(t, "L26") // the root's file is written
		first := b.root
		var second atomic.Pointer[liveSession]
		sealHeld, letSeal := make(chan struct{}), make(chan struct{})
		removeHeld, letRemove := make(chan struct{}), make(chan struct{})
		var sealOnce, removeOnce, letSealOnce, letRemoveOnce sync.Once
		freeSeal := func() { letSealOnce.Do(func() { close(letSeal) }) }
		freeRemove := func() { letRemoveOnce.Do(func() { close(letRemove) }) }
		t.Cleanup(freeSeal)
		t.Cleanup(freeRemove)
		b.a.afterSeal = func(s *liveSession) {
			if s == first {
				sealOnce.Do(func() { close(sealHeld); <-letSeal })
			}
		}
		b.a.afterRemove = func(s *liveSession) {
			if s2 := second.Load(); s2 != nil && s == s2 {
				removeOnce.Do(func() { close(removeHeld); <-letRemove })
			}
		}
		firstClose := b.closeAsync(t)
		waitClosed(t, "L26", sealHeld, "the first close never reached its hook afterSeal")
		loadRoot(t, "L26", b.c, rootCwd(t, st))
		reloaded := b.session(first.id)
		if reloaded == nil || reloaded == first {
			t.Fatalf("[L26] the root's load gave %p, want a new live session beside the closing %p", reloaded, first)
		}
		second.Store(reloaded)
		secondClose := b.closeAsync(t)
		waitClosed(t, "L26", removeHeld, "the second close never reached its hook afterRemove")
		freeSeal()
		closeReturns(t, "L26", firstClose, "the first close was let go")
		if closingEntryOf(b.a, reloaded) == nil {
			t.Error("[L26] after the first close's step (8) Agent.closingRoots holds no entry for the reloaded root, want the second close's")
		}
		if err := b.a.Close(); err != nil {
			t.Errorf("[L26] Agent.Close = %v, want nil", err)
		}
		if !reloaded.sealed.Load() {
			t.Error("[L26] Agent.Close did not reach the reloaded root: it is not sealed")
		}
		freeRemove()
		closeReturns(t, "L26", secondClose, "the second close was let go")
	})
}

// closingDrainOffReader: a root with no run whose session/close holds at
// its hook afterRemove, after step (1) and before its Shutdown; the input
// then ends, so the input wrapper's Agent.endConnection, on the SDK's reader,
// makes the tree's first Shutdown, which finds no node live and starts the
// drain hook. The tree hook OnDrain holds the drain hook: endConnection
// returns and the SDK reads on to its input's end, so the connection ends
// (its handlers given the SDK's five seconds) and Serve's watcher wakes,
// while OnDrain holds. Once OnDrain is let go the drain hook marks the
// close's entry drained; once the close is let go its step (8) takes the
// entry out and the root's MCP servers are closed once, counted at the hook
// closedMCP, and Serve's own Agent.Close closes them no more (0089-MADR L26,
// MR15).
func closingDrainOffReader(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		setCloseWait(t, time.Hour)
		setExitWait(t, time.Hour)
		drainHeld, letDrain := make(chan struct{}), make(chan struct{})
		removeHeld, letRemove := make(chan struct{}), make(chan struct{})
		woke, letWatcher := make(chan struct{}), make(chan struct{})
		var drainOnce, removeOnce, wokeOnce, letDrainOnce, letRemoveOnce, letWatcherOnce sync.Once
		freeDrain := func() { letDrainOnce.Do(func() { close(letDrain) }) }
		freeRemove := func() { letRemoveOnce.Do(func() { close(letRemove) }) }
		freeWatcher := func() { letWatcherOnce.Do(func() { close(letWatcher) }) }
		var mcp *mcpCount
		hooks := &subagent.Hooks{OnDrain: func() { drainOnce.Do(func() { close(drainHeld); <-letDrain }) }}
		b, p := newServedBG(t, "L26", Options{treeHooks: hooks}, servedConfig{hooks: func(a *Agent) {
			mcp = watchMCP(a)
			a.afterRemove = func(*liveSession) { removeOnce.Do(func() { close(removeHeld); <-letRemove }) }
			// Held, so Serve does not reach its Agent.Close before the leg's
			// checks: Serve joins the watcher first.
			a.watcherWoke = func() { wokeOnce.Do(func() { close(woke); <-letWatcher }) }
		}})
		t.Cleanup(freeWatcher)
		t.Cleanup(freeRemove)
		t.Cleanup(freeDrain)
		root := b.root
		cs, err := jsonx.Marshal(acp.CloseSessionRequest{SessionId: root.id})
		if err != nil {
			t.Fatal(err)
		}
		p.call(p.id(), acp.AgentMethodSessionClose, string(cs))
		waitClosed(t, "L26", removeHeld, "the session/close never reached its hook afterRemove")
		p.w.Close() //nolint:errcheck,gosec // test pipe: the input's end
		waitClosed(t, "L26,MR15", drainHeld, "the input's end never started the root's drain hook")
		time.Sleep(6 * time.Second) // past the SDK's five seconds for running handlers at a clean end
		synctest.Wait()
		if !chanClosed(woke) {
			t.Error("[L26,MR15] the connection never reached its input's end while onDrain held: Agent.endConnection held the SDK's reader")
		}
		if e := closingEntryOf(b.a, root); e == nil || e.drained {
			t.Errorf("[L26] the close's entry while onDrain holds is %+v, want it present and not yet drained", e)
		}
		freeDrain()
		synctest.Wait()
		if e := closingEntryOf(b.a, root); e == nil || !e.drained {
			t.Errorf("[L26,MR15] once onDrain was let go the close's entry is %+v, want it marked drained by the drain hook", e)
		}
		if n := mcp.of(root.id); n != 0 {
			t.Errorf("[L26] the root's MCP servers were closed %d time(s) before its close's step (8), want none", n)
		}
		freeRemove()
		synctest.Wait()
		if e := closingEntryOf(b.a, root); e != nil {
			t.Errorf("[L26] the close's step (8) left its drained entry %+v in Agent.closingRoots, want it taken out", *e)
		}
		if n := mcp.of(root.id); n != 1 {
			t.Errorf("[L26,MR15] the root's MCP servers were closed %d time(s) after its close and its drain, want once", n)
		}
		freeWatcher()
		synctest.Wait()
		if n := mcp.of(root.id); n != 1 {
			t.Errorf("[L26,L24] after Serve's Agent.Close the root's MCP servers were closed %d time(s), want once", n)
		}
	})
}
