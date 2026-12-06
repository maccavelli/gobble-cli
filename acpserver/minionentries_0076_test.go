package acpserver

import (
	"context"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"iter"
	"log/slog"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	acp "github.com/maccavelli/acp-go-sdk2"

	"github.com/maccavelli/gobble-cli/acpclient/acptest"
	"github.com/maccavelli/gobble-cli/jsonx"
	"github.com/maccavelli/gobble-cli/llm"
	"github.com/maccavelli/gobble-cli/llm/llmtest"
	"github.com/maccavelli/gobble-cli/llm/provider"
	"github.com/maccavelli/gobble-cli/session"
	"github.com/maccavelli/gobble-cli/subagent"
)

// pricedInfo prices every model but m2, at 2 and 10 USD a million input
// and output tokens (0076-PLAN H2).
func pricedInfo(_ *provider.ModelData, prov, model string) llm.Model {
	m := llm.Model{Provider: prov, ID: model}
	if model != "m2" {
		m.Priced, m.Cost = true, llm.ModelCost{Input: 2, Output: 10}
	}
	return m
}

// rollStore is a store whose appends of an entry failAppend accepts fail,
// and whose reads of failRead fail.
type rollStore struct {
	session.Store
	mu         sync.Mutex
	failAppend func(session.Entry) bool
	failRead   session.ID
	failClose  bool
	parents    map[string]string // a minion's id to the header's ParentSession, read at Create
}

func (s *rollStore) set(fail func(session.Entry) bool, read session.ID) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.failAppend, s.failRead = fail, read
}

func (s *rollStore) wrap(l session.Log, err error) (session.Log, error) {
	if err != nil {
		return nil, err
	}
	return &rollLog{Log: l, s: s}, nil
}

// Create stores h, its ParentSession set to what parents names for its id:
// the restart tests give the reconciliation (R131, R380) a header that names
// the parent whatever the minion's own header holds, so R133's field is
// asserted by its own test alone.
func (s *rollStore) Create(ctx context.Context, h session.Header) (session.Log, error) {
	if p, ok := s.parents[string(h.ID)]; ok {
		h.ParentSession = p
	}
	return s.wrap(s.Store.Create(ctx, h))
}

func (s *rollStore) Open(ctx context.Context, id session.ID) (session.Log, error) {
	return s.wrap(s.Store.Open(ctx, id))
}

func (s *rollStore) Read(ctx context.Context, id session.ID) (session.Header, []session.Entry, int, error) {
	s.mu.Lock()
	fail := s.failRead
	s.mu.Unlock()
	if id == fail {
		return session.Header{}, nil, 0, errors.New("unreadable")
	}
	return s.Store.Read(ctx, id)
}

type rollLog struct {
	session.Log
	s *rollStore
}

// Close closes the log, and fails when the store's failClose is set.
func (l *rollLog) Close() error {
	err := l.Log.Close()
	l.s.mu.Lock()
	fail := l.s.failClose
	l.s.mu.Unlock()
	if fail {
		return errors.Join(err, errors.New("close refused"))
	}
	return err
}

// Append refuses a cancelled context, as a store that honours it does.
func (l *rollLog) Append(ctx context.Context, e session.Entry) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	l.s.mu.Lock()
	fail := l.s.failAppend
	l.s.mu.Unlock()
	if fail != nil && fail(e) {
		return errors.New("append refused")
	}
	return l.Log.Append(ctx, e)
}

// rollRoot is minionRoot on pricedInfo over a rollStore, logging to logs.
func rollRoot(t *testing.T, row string, st *rollStore, logs *syncBuffer, root ...llmtest.Turn) *minionFixture {
	t.Helper()
	return minionRoot(t, row, Options{ModelInfo: pricedInfo, Store: st, Logger: slog.New(slog.NewTextHandler(logs, nil))}, root...)
}

// newRollStore is a rollStore over a memory store.
func newRollStore() *rollStore { return &rollStore{Store: session.NewMemoryStore()} }

// usageTurn answers text having spent in and out tokens.
func usageTurn(text string, in, out int64) llmtest.Turn {
	return llmtest.Turn{Events: []llm.Event{llm.TextDelta{Text: text}, llm.Usage{InputTokens: in, OutputTokens: out},
		llm.Done{StopReason: llm.StopEndTurn}}}
}

// customs are entries' custom entries of type typ, their data decoded.
func customs[T any](entries []session.Entry, typ string) []T {
	var out []T
	for _, e := range entries {
		var v T
		if e.Type == session.TypeCustom && e.CustomType == typ && jsonx.Unmarshal(e.Data, &v) == nil {
			out = append(out, v)
		}
	}
	return out
}

// rollUpsOf are entries' roll-ups of minion id.
func rollUpsOf(entries []session.Entry, id string) []session.Entry {
	var out []session.Entry
	for _, e := range entries {
		if m, ok := markOf(e); ok && m.Session == id {
			out = append(out, e)
		}
	}
	return out
}

// ownCost is the cost of entries' messages alone.
func ownCost(entries []session.Entry) float64 {
	var msgs []session.Entry
	for _, e := range entries {
		if e.Type == session.TypeMessage {
			msgs = append(msgs, e)
		}
	}
	return sessionTotals(msgs).cost
}

// usageFlags are a usage's estimated and costUnknown members.
func usageFlags(u *session.Usage) (estimated, unknown bool) {
	var x struct {
		Estimated   bool `json:"estimated"`
		CostUnknown bool `json:"costUnknown"`
	}
	if u != nil && len(u.Unknown) > 0 {
		_ = jsonx.Unmarshal(u.Unknown, &x)
	}
	return x.Estimated, x.CostUnknown
}

// waitRun waits for run to end, failing the test, tagged row, after 10 s.
func waitRun(t *testing.T, row string, run subagent.Run) {
	t.Helper()
	select {
	case <-run.Done():
	case <-time.After(10 * time.Second):
		t.Fatalf("[%s] minion %s never ended", row, run.Session())
	}
}

// runMinion starts job's minion under parent and waits for its end.
func runMinion(t *testing.T, row string, f *minionFixture, parent *liveSession, job subagent.Job) subagent.Run {
	t.Helper()
	run := spawnMinion(t, row, f, parent, job)
	waitRun(t, row, run)
	return run
}

func TestMinionEntries_0076(t *testing.T) {
	st := newRollStore()
	f := rollRoot(t, "R64", st, &syncBuffer{})
	job := minionJob("read")
	job.Spec.Name = "explore"
	run := runMinion(t, "R64", f, f.root, job)
	id := run.Session()
	ms := f.session(acp.SessionId(id))
	first := ms.log.Entries()
	if len(first) == 0 || first[0].CustomType != customMinion {
		t.Fatalf("[R64] the minion's first entry is not %s: %d entries", customMinion, len(first))
	}
	var fe minionFirst
	if err := jsonx.Unmarshal(first[0].Data, &fe); err != nil || fe != (minionFirst{ParentSession: string(f.root.id),
		ParentCall: "call-1", Agent: "explore", Depth: 1, Provider: "p", Model: "m"}) {
		t.Errorf("[R64] the minion's first entry %+v (%v)", fe, err)
	}
	spawns := customs[minionSpawn](f.root.log.Entries(), customMinion)
	if len(spawns) != 1 || spawns[0] != (minionSpawn{Call: "call-1", Parent: string(f.root.id), Session: id, Agent: "explore", Provider: "p", Model: "m"}) {
		t.Errorf("[R64] the parent's spawn entries %+v", spawns)
	}

	t.Run("parent_is_an_id", func(t *testing.T) {
		if got := ms.log.Header().ParentSession; got != string(f.root.id) {
			t.Errorf("[R133] the minion's header names its parent %q, want the id %q", got, f.root.id)
		}
	})

	t.Run("first_entry_first", func(t *testing.T) {
		job := minionJob("read")
		job.Model.Thinking = "high"
		s := f.open(t, "R374", f.root, job, "t1")
		es := s.log.Entries()
		if len(es) < 2 || es[0].CustomType != customMinion || es[1].Type != session.TypeThinkingLevelChange {
			types := make([]string, len(es))
			for i, e := range es {
				types[i] = e.Type + "/" + e.CustomType
			}
			t.Errorf("[R374] the minion's entries begin %v, want %s then thinking_level_change", types, customMinion)
		}
	})

	t.Run("order", entriesOrder)
	t.Run("spawn_append_fails", entriesSpawnAppendFails)
	t.Run("spawn_survives_cancel", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		if err := f.a.writeSpawn(ctx, f.root, minionJob("read"), ms); err != nil {
			t.Errorf("[R375] the spawn entry of a cancelled call: %v, want it written", err)
		}
	})
	t.Run("spawn_append_and_close_fail", func(t *testing.T) {
		st := newRollStore()
		f := rollRoot(t, "R375", st, &syncBuffer{})
		st.set(func(e session.Entry) bool {
			return e.CustomType == customMinion && strings.Contains(string(e.Data), `"call"`)
		}, "")
		st.mu.Lock()
		st.failClose = true
		st.mu.Unlock()
		t.Cleanup(func() {
			st.mu.Lock()
			st.failClose = false
			st.mu.Unlock()
		})
		_, err := (&minionRunner{a: f.a, parent: f.root}).Start(t.Context(), minionJob("read"), nil)
		if err == nil || !strings.Contains(err.Error(), "append refused") || !strings.Contains(err.Error(), "close refused") {
			t.Errorf("[R375] start = %v, want the append's error and the close's", err)
		}
	})
	t.Run("first_entry_append_fails", func(t *testing.T) {
		st := newRollStore()
		f := rollRoot(t, "R374", st, &syncBuffer{})
		st.set(func(e session.Entry) bool {
			return e.CustomType == customMinion && strings.Contains(string(e.Data), `"parentSession"`)
		}, "")
		_, err := (&minionRunner{a: f.a, parent: f.root}).Start(t.Context(), minionJob("read"), nil)
		if err == nil || !strings.Contains(err.Error(), "append refused") {
			t.Errorf("[R374] start with the minion's first entry refused = %v, want the append's error", err)
		}
	})
}

// entriesOrder: through the tool, the root's file holds the call, the
// spawn, the roll-up, the end, then the call's result (R375).
func entriesOrder(t *testing.T) {
	f := rollRoot(t, "R375", newRollStore(), &syncBuffer{}, minionCall("c1", ""), llmtest.Text("ok"))
	f.rootPrompt(t, "R375")
	var got []string
	for _, e := range f.root.log.Entries() {
		switch {
		case e.Type == session.TypeMessage && e.Message.Role == session.RoleAssistant && strings.Contains(string(e.Message.Content), `"c1"`):
			got = append(got, "call")
		case e.Type == session.TypeCustom && e.CustomType == customMinion:
			got = append(got, "spawn")
		case e.Type == session.TypeUsage && e.Kind == usageKindMinion:
			got = append(got, "rollup")
		case e.Type == session.TypeCustom && e.CustomType == customMinionEnd:
			got = append(got, "end")
		case e.Type == session.TypeMessage && e.Message.Role == session.RoleToolResult && e.Message.ToolCallID == "c1":
			got = append(got, "result")
		}
	}
	if want := "call spawn rollup end result"; strings.Join(got, " ") != want {
		t.Errorf("[R375] the root's entries %v, want %s", got, want)
	}
}

// entriesSpawnAppendFails: a refused spawn entry fails the start, closes
// the minion's session and frees its slot (R375).
func entriesSpawnAppendFails(t *testing.T) {
	st := newRollStore()
	f := rollRoot(t, "R375", st, &syncBuffer{})
	st.set(func(e session.Entry) bool {
		return e.CustomType == customMinion && e.Data != nil && strings.Contains(string(e.Data), `"call"`)
	}, "")
	_, err := (&minionRunner{a: f.a, parent: f.root}).Start(t.Context(), minionJob("read"), nil)
	if err == nil || !strings.Contains(err.Error(), "append refused") {
		t.Fatalf("[R375] start = %v, want the append's error", err)
	}
	f.a.mu.Lock()
	open := len(f.a.minionIDs) > 0 && f.a.sessions["s2"] != nil
	f.a.mu.Unlock()
	if open {
		t.Errorf("[R375] the minion's session is still open after its spawn entry failed")
	}
	st.set(nil, "")
	if l := f.link(); l != nil {
		if err := l.pools.For(1).Acquire(t.Context()); err != nil {
			t.Errorf("[R375] the slot was not freed: %v", err)
		} else {
			l.pools.For(1).Release()
		}
	}
}

// heldUsage spends tokens, then waits for its context's end, then for
// release, before it ends.
type heldUsage struct {
	llmtest.Script
	entered, cancelled, release chan struct{}
}

func (h *heldUsage) Stream(ctx context.Context, _ *llm.Request) iter.Seq2[llm.Event, error] {
	return func(yield func(llm.Event, error) bool) {
		close(h.entered)
		if !yield(llm.Usage{InputTokens: 1000, OutputTokens: 100}, nil) {
			return
		}
		<-ctx.Done()
		close(h.cancelled)
		<-h.release
		yield(nil, ctx.Err())
	}
}

// heldAfterTool spends tokens in a first call that reads a file, so that its
// usage is in the minion's log, then holds a second call until its context's
// end and release.
type heldAfterTool struct {
	llmtest.Script
	calls                       atomic.Int32
	entered, cancelled, release chan struct{}
}

func (h *heldAfterTool) Stream(ctx context.Context, _ *llm.Request) iter.Seq2[llm.Event, error] {
	return func(yield func(llm.Event, error) bool) {
		if h.calls.Add(1) == 1 {
			for _, ev := range []llm.Event{llm.Usage{InputTokens: 1000, OutputTokens: 100},
				llm.ToolCallStart{ID: "c1", Name: "read"}, llm.ToolCallDone{ID: "c1", Name: "read", Args: `{"path":"x"}`},
				llm.Done{StopReason: llm.StopToolUse}} {
				if !yield(ev, nil) {
					return
				}
			}
			return
		}
		close(h.entered)
		<-ctx.Done()
		close(h.cancelled)
		<-h.release
		yield(nil, ctx.Err())
	}
}

func TestMinionRollUp_0076(t *testing.T) {
	t.Run("tree", rollUpTree)
	t.Run("unknown", rollUpUnknown)
	t.Run("second_run_delta", rollUpSecondRun)
	t.Run("zero_usage_rolled_up", rollUpZero)
	t.Run("cancel_waits_for_turn", rollUpCancelWaits)
	t.Run("turn_past_closewait", rollUpPastCloseWait)
	t.Run("interrupted_reconciled", rollUpInterrupted)
	t.Run("load_writes_nothing", rollUpLoadWritesNothing)
	t.Run("fork_copy_skipped", rollUpForkCopySkipped)
	t.Run("missing_file", rollUpMissingFile)
	t.Run("nested_interrupted_estimated", rollUpNestedInterrupted)
	t.Run("agent_closed_reconciled", rollUpAgentClosed)
	t.Run("end_failure_logged", rollUpEndFails)
	t.Run("end_counts_given_calls", func(t *testing.T) {
		f := rollRoot(t, "R375", newRollStore(), &syncBuffer{})
		f.a.writeRollUp(t.Context(), f.root, rollUp{id: "s9", agent: "general", priced: true}, "completed", 7)
		if ends := customs[minionEnd](f.root.log.Entries(), customMinionEnd); len(ends) != 1 || ends[0].ToolCalls != 7 {
			t.Errorf("[R375] the end entries %+v, want one counting the 7 tool calls the run made", ends)
		}
	})
	t.Run("interrupted_second_run", rollUpInterruptedSecondRun)
	t.Run("interrupted_unpriced", rollUpInterruptedUnpriced)
	t.Run("fork_copy_unreadable_skipped", rollUpForkCopyUnreadable)
	t.Run("end_lost_reconciled", rollUpEndLost)
	t.Run("turn_never_claimed", rollUpNeverClaimed)
	t.Run("end_counts_runs_calls_when_halted", rollUpHalted)
	t.Run("reconcile_survives_cancelled_request", rollUpCancelledRequest)
}

// rollUpForkCopyUnreadable: a fork's copy of its original's spawn entry is
// skipped before the minion's file is read, so an unreadable file writes no
// roll-up and no warning in the fork (R386, Q163).
func rollUpForkCopyUnreadable(t *testing.T) {
	st := newRollStore()
	interrupted(t, "R386", st)
	st.set(nil, "s2")
	logs := &syncBuffer{}
	_, c := reopened(t, "R386", st, logs)
	resp, err := c.Client.NewSession(t.Context(), acp.NewSessionRequest{Cwd: rootCwd(t, st), McpServers: []acp.McpServer{},
		Meta: map[string]any{gobble: map[string]any{"forkFrom": "s1"}}})
	if err != nil {
		t.Fatalf("[R386] fork: %v", err)
	}
	if _, err := prompt(t, c, resp.SessionId, "next"); err != nil {
		t.Fatalf("[R386] prompt the fork: %v", err)
	}
	if ups := rollUpsOf(storedEntries(t, st, string(resp.SessionId)), "s2"); len(ups) != 0 {
		t.Errorf("[R386,R380] the fork rolled up the original's unreadable minion %d time(s)", len(ups))
	}
	if strings.Contains(logs.String(), "cannot be read") {
		t.Errorf("[R386,R380] the fork warned of the original's minion: %s", logs.String())
	}
}

// rollUpEndLost: a minion whose roll-up was written and whose end was not is
// given its end alone at the next live prompt (R387, Q164).
func rollUpEndLost(t *testing.T) {
	st := newRollStore()
	st.parents = map[string]string{"s2": "s1"}
	f := rollRoot(t, "R387", st, &syncBuffer{}, llmtest.Text("ok"))
	f.mu.Lock()
	f.scripts["s2"] = llmtest.NewScript(llmtest.ToolCall("c1", "read", `{"path":"x"}`), usageTurn("done", 2000, 200))
	f.mu.Unlock()
	f.rootPrompt(t, "R387")
	st.set(func(e session.Entry) bool { return e.CustomType == customMinionEnd }, "")
	run := runMinion(t, "R387", f, f.root, minionJob("read"))
	st.set(nil, "")
	calls := run.Outcome().ToolCalls
	if err := f.a.Close(); err != nil {
		t.Fatalf("[R387] close: %v", err)
	}
	es := storedEntries(t, st, "s1")
	if len(rollUpsOf(es, "s2")) != 1 || len(customs[minionEnd](es, customMinionEnd)) != 0 {
		t.Fatalf("[R387] precondition: %d roll-up(s) and %d end(s) before the restart, want 1 and 0", len(rollUpsOf(es, "s2")),
			len(customs[minionEnd](es, customMinionEnd)))
	}
	_, c := reopened(t, "R387", st, &syncBuffer{})
	loadRoot(t, "R387", c, rootCwd(t, st))
	for range 2 {
		if _, err := prompt(t, c, "s1", "next"); err != nil {
			t.Fatalf("[R387] prompt: %v", err)
		}
	}
	es = storedEntries(t, st, "s1")
	ups, ends := rollUpsOf(es, "s2"), customs[minionEnd](es, customMinionEnd)
	if len(ups) != 1 {
		t.Errorf("[R387,R131] %d roll-up(s) of s2 after the restart, want the one written before it", len(ups))
	}
	if len(ends) != 1 || ends[0].Status != statusInterrupted || ends[0].ToolCalls != calls || calls != 1 {
		t.Errorf("[R387,R131] the end entries %+v; want one interrupted counting the run's %d tool call(s) (want 1)", ends, calls)
	}
}

// rollUpNeverClaimed: a run whose minion claimed no turn is rolled up
// estimated; one whose turn ran and ended is not (R388, Q165).
func rollUpNeverClaimed(t *testing.T) {
	f := rollRoot(t, "R388", newRollStore(), &syncBuffer{})
	ms := f.open(t, "R388", f.root, minionJob("read"), "s2")
	if n := f.a.claimsOf(ms); n != 0 {
		t.Fatalf("[R388] precondition: a minion's session just opened has claimed %d turn(s), want 0 (so Start's count before a run is 0)", n)
	}
	if f.a.waitTurn(ms, 0, closeWait) {
		t.Errorf("[R388] a session that claimed no turn is reported released, so its roll-up would read exact")
	}
	f.prompt(t, "R388", "s2")
	if !f.a.waitTurn(ms, 0, closeWait) {
		t.Errorf("[R388] a session whose turn ran and ended is reported not released")
	}
	if f.a.waitTurn(ms, f.a.claimsOf(ms), closeWait) {
		t.Errorf("[R388] a second run that claimed no turn is reported released")
	}
	run := runMinion(t, "R388", f, f.root, minionJob("read"))
	ups := rollUpsOf(f.root.log.Entries(), run.Session())
	if len(ups) != 1 {
		t.Fatalf("[R388] %d roll-up(s), want 1", len(ups))
	}
	if est, _ := usageFlags(ups[0].Usage); est {
		t.Errorf("[R388] the roll-up of a run whose turn ran and ended is marked estimated")
	}
}

// rollUpHalted: a minion halted at a refused repeated call has made fewer
// calls than its message holds; its end counts the run's (R375, A65).
func rollUpHalted(t *testing.T) {
	f := rollRoot(t, "R375", newRollStore(), &syncBuffer{})
	f.outer.Allow = false
	two := func(id string) llmtest.Turn {
		return llmtest.ToolCall(id, "read", `{"path":"x.txt"}`)
	}
	f.mu.Lock()
	f.scripts["s2"] = llmtest.NewScript(two("c1"), two("c2"), llmtest.Turn{Events: []llm.Event{
		llm.ToolCallStart{ID: "c3", Name: "read"}, llm.ToolCallDone{ID: "c3", Name: "read", Args: `{"path":"x.txt"}`},
		llm.ToolCallStart{ID: "c4", Name: "read"}, llm.ToolCallDone{ID: "c4", Name: "read", Args: `{"path":"y.txt"}`},
		llm.Done{StopReason: llm.StopToolUse}}}, llmtest.Text("done"))
	f.mu.Unlock()
	run := runMinion(t, "R375", f, f.root, minionJob("read"))
	got := run.Outcome().ToolCalls
	counted := sessionTotals(f.session(acp.SessionId(run.Session())).log.Entries()).toolCalls
	if got >= counted {
		t.Fatalf("[R375] precondition: the run made %d call(s) and the minion's entries hold %d; want fewer made", got, counted)
	}
	if ends := customs[minionEnd](f.root.log.Entries(), customMinionEnd); len(ends) != 1 || ends[0].ToolCalls != got {
		t.Errorf("[R375] the end entries %+v, want one counting the run's %d tool calls, not the %d in its entries", ends, got, counted)
	}
}

// rollUpCancelledRequest: the reconciliation writes under a context that a
// cancelled prompt request does not end (R380).
func rollUpCancelledRequest(t *testing.T) {
	st := newRollStore()
	interrupted(t, "R380", st)
	a, c := reopened(t, "R380", st, &syncBuffer{})
	loadRoot(t, "R380", c, rootCwd(t, st))
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, _ = a.Prompt(ctx, acp.PromptRequest{SessionId: "s1", Prompt: []acp.ContentBlock{acp.TextBlock("next")}})
	if ups := rollUpsOf(storedEntries(t, st, "s1"), "s2"); len(ups) != 1 {
		t.Errorf("[R380,R131] %d roll-up(s) of s2 after a prompt whose request was cancelled, want 1", len(ups))
	}
}

// rollUpEndFails: an end that cannot be appended is logged at warn, naming
// the minion; its roll-up stands (R375).
func rollUpEndFails(t *testing.T) {
	st := newRollStore()
	logs := &syncBuffer{}
	f := rollRoot(t, "R375", st, logs, llmtest.Text("ok"))
	f.rootPrompt(t, "R375")
	st.set(func(e session.Entry) bool { return e.CustomType == customMinionEnd }, "")
	run := runMinion(t, "R375", f, f.root, minionJob("read"))
	if !strings.Contains(logs.String(), "end was not written") || !strings.Contains(logs.String(), "session="+run.Session()) {
		t.Errorf("[R375] no warning names the minion whose end failed: %s", logs.String())
	}
	if ups := rollUpsOf(f.root.log.Entries(), run.Session()); len(ups) != 1 {
		t.Errorf("[R375] %d roll-up(s) after the end failed, want 1", len(ups))
	}
}

// rollUpInterruptedSecondRun: a run left unended after an earlier run's
// roll-up is reconciled for its own usage only (R131, R225).
func rollUpInterruptedSecondRun(t *testing.T) {
	st := newRollStore()
	st.parents = map[string]string{"s2": "s1"}
	f := rollRoot(t, "R225", st, &syncBuffer{}, llmtest.Text("ok"))
	f.mu.Lock()
	f.scripts["s2"] = llmtest.NewScript(usageTurn("one", 1000, 100), usageTurn("two", 5000, 500))
	f.mu.Unlock()
	f.rootPrompt(t, "R225")
	ms := f.open(t, "R225", f.root, minionJob("read"), "s2")
	f.prompt(t, "R225", "s2")
	f.a.writeRollUp(t.Context(), f.root, f.a.runRollUp(f.root, ms, "general", false), "completed", 0)
	if err := f.a.writeSpawn(t.Context(), f.root, minionJob("read"), ms); err != nil {
		t.Fatalf("[R225] spawn entry: %v", err)
	}
	f.prompt(t, "R225", "s2")
	if err := f.a.Close(); err != nil {
		t.Fatalf("[R225] close: %v", err)
	}
	_, c := reopened(t, "R225", st, &syncBuffer{})
	loadRoot(t, "R225", c, rootCwd(t, st))
	if _, err := prompt(t, c, "s1", "next"); err != nil {
		t.Fatalf("[R225] prompt: %v", err)
	}
	ups := rollUpsOf(storedEntries(t, st, "s1"), "s2")
	if len(ups) != 2 {
		t.Fatalf("[R225,R131] %d roll-up(s) of s2, want 2", len(ups))
	}
	if ups[1].Usage.Input != 5000 {
		t.Errorf("[R225] the reconciled roll-up holds %v input tokens, want its second run's 5000", ups[1].Usage.Input)
	}
}

// rollUpInterruptedUnpriced: a minion whose spawn entry names a model that is
// not priced is reconciled with its cost unknown (R377, R380).
func rollUpInterruptedUnpriced(t *testing.T) {
	st := newRollStore()
	st.parents = map[string]string{"s2": "s1"}
	f := rollRoot(t, "R377", st, &syncBuffer{}, llmtest.Text("ok"))
	f.mu.Lock()
	f.scripts["s2"] = llmtest.NewScript(usageTurn("part", 2000, 200))
	f.mu.Unlock()
	f.rootPrompt(t, "R377")
	job := minionJob("read")
	job.Model.Ref.Model = "m2"
	ms := f.open(t, "R377", f.root, job, "s2")
	if err := f.a.writeSpawn(t.Context(), f.root, job, ms); err != nil {
		t.Fatalf("[R377] spawn entry: %v", err)
	}
	f.prompt(t, "R377", "s2")
	if err := f.a.Close(); err != nil {
		t.Fatalf("[R377] close: %v", err)
	}
	_, c := reopened(t, "R377", st, &syncBuffer{})
	loadRoot(t, "R377", c, rootCwd(t, st))
	if _, err := prompt(t, c, "s1", "next"); err != nil {
		t.Fatalf("[R377] prompt: %v", err)
	}
	ups := rollUpsOf(storedEntries(t, st, "s1"), "s2")
	if len(ups) != 1 {
		t.Fatalf("[R377,R131] %d roll-up(s), want 1 (the reconciliation's)", len(ups))
	}
	if est, unknown := usageFlags(ups[0].Usage); !est || !unknown || ups[0].Usage.Cost.Total != 0 {
		t.Errorf("[R377] the reconciled roll-up: estimated %v, costUnknown %v, cost %v; want true, true, 0", est, unknown, ups[0].Usage.Cost.Total)
	}
}

// rollUpTree: depth 2 rolls up into depth 1, which rolls up into the root,
// each spend counted once (R68, W37).
func rollUpTree(t *testing.T) {
	f := rollRoot(t, "R68", newRollStore(), &syncBuffer{})
	f.mu.Lock()
	f.scripts["s2"] = llmtest.NewScript(usageTurn("d1", 3000, 300))
	f.scripts["s3"] = llmtest.NewScript(usageTurn("d2", 1000, 100))
	f.mu.Unlock()
	d1 := f.open(t, "R68", f.root, minionJob("read"), "s2")
	job := minionJob("read")
	job.Depth = 2
	runMinion(t, "R68", f, d1, job) // s3, rolled up into s2
	f.prompt(t, "R68", "s2")
	f.a.writeRollUp(t.Context(), f.root, f.a.runRollUp(f.root, d1, "general", false), "completed", 0)
	d2 := f.session("s3")
	own1, own2 := ownCost(d1.log.Entries()), ownCost(d2.log.Entries())
	if own1 == 0 || own2 == 0 {
		t.Fatalf("[R68] the minions spent %v and %v, want both priced", own1, own2)
	}
	ups := rollUpsOf(f.root.log.Entries(), "s2")
	if len(ups) != 1 || !near(ups[0].Usage.Cost.Total, own1+own2) {
		t.Fatalf("[R68] the root's roll-ups of s2 %v, want one of %v (s2 %v and s3 %v, each once)", len(ups), own1+own2, own1, own2)
	}
	if got := sessionTotals(f.root.log.Entries()).cost; !near(got, own1+own2) {
		t.Errorf("[R68] the root's total %v, want %v", got, own1+own2)
	}
}

// rollUpUnknown: a minion on an unpriced model rolls up cost 0, estimated
// and its cost unknown (R377, V4).
func rollUpUnknown(t *testing.T) {
	f := rollRoot(t, "R377", newRollStore(), &syncBuffer{})
	job := minionJob("read")
	job.Model.Ref.Model = "m2"
	run := runMinion(t, "R377", f, f.root, job)
	ups := rollUpsOf(f.root.log.Entries(), run.Session())
	if len(ups) != 1 {
		t.Fatalf("[R377] %d roll-up(s) of the unpriced minion, want 1", len(ups))
	}
	est, unknown := usageFlags(ups[0].Usage)
	if ups[0].Usage.Cost.Total != 0 || !est || !unknown {
		t.Errorf("[R377] the roll-up's cost %v, estimated %v, costUnknown %v; want 0, true, true", ups[0].Usage.Cost.Total, est, unknown)
	}
}

// rollUpSecondRun: a second run of one minion session rolls up that run's
// usage only (R225).
func rollUpSecondRun(t *testing.T) {
	f := rollRoot(t, "R225", newRollStore(), &syncBuffer{})
	f.mu.Lock()
	f.scripts["s2"] = llmtest.NewScript(usageTurn("one", 1000, 100), usageTurn("two", 5000, 500))
	f.mu.Unlock()
	run := runMinion(t, "R225", f, f.root, minionJob("read"))
	ms := f.session(acp.SessionId(run.Session()))
	before := len(ms.log.Entries())
	f.prompt(t, "R225", ms.id) // as resume will
	f.a.writeRollUp(t.Context(), f.root, f.a.runRollUp(f.root, ms, "general", false), "completed", 0)
	ups := rollUpsOf(f.root.log.Entries(), string(ms.id))
	second := ownCost(ms.log.Entries()[before:])
	if len(ups) != 2 || !near(ups[1].Usage.Cost.Total, second) || ups[1].Usage.Input != 5000 {
		got := []float64{}
		for _, u := range ups {
			got = append(got, u.Usage.Cost.Total)
		}
		t.Errorf("[R225] the roll-ups' costs %v, want the second %v (input 5000), its run's alone", got, second)
	}
}

// rollUpZero: a run that spent nothing still rolls up (R382).
func rollUpZero(t *testing.T) {
	f := rollRoot(t, "R382", newRollStore(), &syncBuffer{})
	f.mu.Lock()
	f.scripts["s2"] = llmtest.NewScript(llmtest.Turn{Events: []llm.Event{llm.Done{StopReason: llm.StopEndTurn}}})
	f.mu.Unlock()
	run := runMinion(t, "R382", f, f.root, minionJob("read"))
	ups := rollUpsOf(f.root.log.Entries(), run.Session())
	if len(ups) != 1 || ups[0].Usage.TotalTokens != 0 {
		t.Errorf("[R382] %d roll-up(s) for a run that spent nothing, want one of zero usage", len(ups))
	}
}

// rollUpCancelWaits: a cancelled minion's turn writes its last usage after
// the run's prompt has returned; the roll-up waits for the turn (R375).
func rollUpCancelWaits(t *testing.T) {
	held := &heldUsage{entered: make(chan struct{}), cancelled: make(chan struct{}), release: make(chan struct{})}
	st := newRollStore()
	f := minionRoot(t, "R375", Options{ModelInfo: pricedInfo, Store: st,
		Provider: func(_ *provider.ModelData, sid string, _ llm.Retry) (llm.Provider, error) {
			if sid == "s2" {
				return held, nil
			}
			return llmtest.NewScript(llmtest.Text("ok")), nil
		}})
	run := spawnMinion(t, "R375", f, f.root, minionJob("read"))
	waitClosed(t, "R375", held.entered, "the minion's model call never started")
	run.Cancel()
	waitClosed(t, "R375", held.cancelled, "the minion's model call never saw the cancel")
	select { // the turn has not released, so the run must not end
	case <-run.Done():
		t.Errorf("[R375] the run ended while its minion's cancelled turn had not released")
	case <-time.After(300 * time.Millisecond):
	}
	close(held.release)
	waitRun(t, "R375", run)
	ups := rollUpsOf(f.root.log.Entries(), run.Session())
	if len(ups) != 1 || ups[0].Usage.Input != 1000 {
		in := int64(-1)
		if len(ups) > 0 {
			in = ups[0].Usage.Input
		}
		t.Errorf("[R375] %d roll-up(s), input %d; want one holding the cancelled turn's 1000 input tokens", len(ups), in)
	} else if est, _ := usageFlags(ups[0].Usage); est {
		t.Errorf("[R375] the roll-up of a turn that released within closeWait is marked estimated")
	}
}

// rollUpPastCloseWait: a minion's turn still running at closeWait is rolled
// up as it stands, marked estimated (R375, Q162); a turn that released is not.
func rollUpPastCloseWait(t *testing.T) {
	old := closeWait
	closeWait = 100 * time.Millisecond
	held := &heldAfterTool{entered: make(chan struct{}), cancelled: make(chan struct{}), release: make(chan struct{})}
	f := minionRoot(t, "R375", Options{ModelInfo: pricedInfo, Store: newRollStore(),
		Provider: func(_ *provider.ModelData, sid string, _ llm.Retry) (llm.Provider, error) {
			if sid == "s2" {
				return held, nil
			}
			return llmtest.NewScript(llmtest.Text("ok")), nil
		}})
	// registered after the fixture's, so it runs first: the held turn ends
	// before the Agent closes
	t.Cleanup(func() {
		closeWait = old
		select {
		case <-held.release:
		default:
			close(held.release)
		}
	})
	run := spawnMinion(t, "R375", f, f.root, minionJob("read"))
	waitClosed(t, "R375", held.entered, "the minion's model call never started")
	run.Cancel()
	waitClosed(t, "R375", held.cancelled, "the minion's model call never saw the cancel")
	waitRun(t, "R375", run) // the turn is held, so the run ends at closeWait
	ups := rollUpsOf(f.root.log.Entries(), run.Session())
	if len(ups) != 1 {
		t.Fatalf("[R375] %d roll-up(s) past closeWait, want 1", len(ups))
	}
	if est, unknown := usageFlags(ups[0].Usage); !est || unknown || ups[0].Usage.Input != 1000 {
		t.Errorf("[R375] the roll-up past closeWait: estimated %v, costUnknown %v, input %d; want true, false, 1000 (what was counted)",
			est, unknown, ups[0].Usage.Input)
	}
	// the roll-up of a turn that released is exact
	g := rollRoot(t, "R375", newRollStore(), &syncBuffer{})
	ok := runMinion(t, "R375", g, g.root, minionJob("read"))
	if u := rollUpsOf(g.root.log.Entries(), ok.Session()); len(u) != 1 {
		t.Fatalf("[R375] %d roll-up(s) of a released turn, want 1", len(u))
	} else if est, _ := usageFlags(u[0].Usage); est {
		t.Errorf("[R375,R388] a roll-up of a released turn is marked estimated")
	}
}

// interrupted builds, in a first Agent over st, a root that spawned minion
// s2 (prompted once) and never ended it, and closes that Agent.
func interrupted(t *testing.T, row string, st *rollStore) {
	t.Helper()
	st.parents = map[string]string{"s2": "s1"}
	f := rollRoot(t, row, st, &syncBuffer{}, llmtest.Text("ok"))
	f.mu.Lock()
	f.scripts["s2"] = llmtest.NewScript(llmtest.ToolCall("c1", "read", `{"path":"x"}`), usageTurn("part", 2000, 200))
	f.mu.Unlock()
	f.rootPrompt(t, row)
	ms := f.open(t, row, f.root, minionJob("read"), "s2")
	if err := f.a.writeSpawn(t.Context(), f.root, minionJob("read"), ms); err != nil {
		t.Fatalf("[%s] spawn entry: %v", row, err)
	}
	f.prompt(t, row, "s2")
	if err := f.a.Close(); err != nil {
		t.Fatalf("[%s] close: %v", row, err)
	}
}

// reopened is a second Agent over st, its new ids b1, b2, …, connected
// and initialized, its sessions answering "again".
func reopened(t *testing.T, row string, st session.Store, logs *syncBuffer) (*Agent, *acptest.Conn) {
	t.Helper()
	n := 0
	a := New(Options{Store: st, ModelInfo: pricedInfo, Models: oneProvider, Logger: slog.New(slog.NewTextHandler(logs, nil)),
		NewID: func() string { n++; return fmt.Sprintf("b%d", n) },
		Provider: func(*provider.ModelData, string, llm.Retry) (llm.Provider, error) {
			return llmtest.NewScript(llmtest.Text("again"), llmtest.Text("again")), nil
		}})
	c := acptest.Connect(t, a, &acptest.Client{Allow: true})
	a.SetConnection(c.Agent)
	t.Cleanup(func() {
		if err := a.Close(); err != nil {
			t.Errorf("[%s] close: %v", row, err)
		}
	})
	if _, err := c.Client.Initialize(t.Context(), acp.InitializeRequest{ProtocolVersion: acp.ProtocolVersionNumber}); err != nil {
		t.Fatalf("[%s] initialize: %v", row, err)
	}
	return a, c
}

// loadRoot loads session s1 over c.
func loadRoot(t *testing.T, row string, c *acptest.Conn, cwd string) {
	t.Helper()
	if _, err := c.Client.LoadSession(t.Context(), acp.LoadSessionRequest{SessionId: "s1", Cwd: cwd, McpServers: []acp.McpServer{}}); err != nil {
		t.Fatalf("[%s] load: %v", row, err)
	}
}

// storedEntries are session id's stored entries.
func storedEntries(t *testing.T, st session.Store, id string) []session.Entry {
	t.Helper()
	_, es, _, err := st.Read(t.Context(), session.ID(id))
	if err != nil {
		t.Fatalf("read %s: %v", id, err)
	}
	return es
}

func rootCwd(t *testing.T, st session.Store) string {
	t.Helper()
	h, _, _, err := st.Read(t.Context(), "s1")
	if err != nil {
		t.Fatalf("read s1: %v", err)
	}
	return h.Cwd
}

// rollUpInterrupted: the root's next live prompt rolls up and ends the
// minion a process left unended, once (R131, R380, V5).
func rollUpInterrupted(t *testing.T) {
	st := newRollStore()
	interrupted(t, "R131", st)
	if es := storedEntries(t, st, "s1"); len(unended(es)) != 1 {
		t.Fatalf("[R131] the root's file has %d unended minion(s), want 1", len(unended(es)))
	}
	_, c := reopened(t, "R131", st, &syncBuffer{})
	loadRoot(t, "R131", c, rootCwd(t, st))
	for range 2 {
		if _, err := prompt(t, c, "s1", "next"); err != nil {
			t.Fatalf("[R131] prompt: %v", err)
		}
	}
	es := storedEntries(t, st, "s1")
	ups, ends := rollUpsOf(es, "s2"), customs[minionEnd](es, customMinionEnd)
	want := ownCost(storedEntries(t, st, "s2"))
	if len(ups) != 1 || !near(ups[0].Usage.Cost.Total, want) || len(ends) != 1 || ends[0].Status != statusInterrupted {
		t.Fatalf("[R131] %d roll-up(s), %d end(s) %+v; want one roll-up of %v and one end interrupted", len(ups), len(ends), ends, want)
	}
	if ends[0].ToolCalls != 1 {
		t.Errorf("[R131] the end counts %d tool call(s), want the minion's 1", ends[0].ToolCalls)
	}
}

// rollUpLoadWritesNothing: a load reconciles nothing (R380, a guard).
func rollUpLoadWritesNothing(t *testing.T) {
	st := newRollStore()
	interrupted(t, "R380", st)
	before := len(storedEntries(t, st, "s1"))
	_, c := reopened(t, "R380", st, &syncBuffer{})
	loadRoot(t, "R380", c, rootCwd(t, st))
	if after := len(storedEntries(t, st, "s1")); after != before {
		t.Errorf("[R380] the load wrote %d entries", after-before)
	}
}

// rollUpForkCopySkipped: a fork's copy of the spawn entry is history: the
// fork's prompt rolls up nothing (R380, R133).
func rollUpForkCopySkipped(t *testing.T) {
	st := newRollStore()
	interrupted(t, "R380", st)
	_, c := reopened(t, "R380", st, &syncBuffer{})
	resp, err := c.Client.NewSession(t.Context(), acp.NewSessionRequest{Cwd: rootCwd(t, st), McpServers: []acp.McpServer{},
		Meta: map[string]any{gobble: map[string]any{"forkFrom": "s1"}}})
	if err != nil {
		t.Fatalf("[R380] fork: %v", err)
	}
	if _, err := prompt(t, c, resp.SessionId, "next"); err != nil {
		t.Fatalf("[R380] prompt the fork: %v", err)
	}
	if ups := rollUpsOf(storedEntries(t, st, string(resp.SessionId)), "s2"); len(ups) != 0 {
		t.Errorf("[R380] the fork rolled up the original's minion %d time(s)", len(ups))
	}
}

// rollUpMissingFile: an unreadable minion file gives a zero roll-up, its
// cost unknown, a warning, once (R380).
func rollUpMissingFile(t *testing.T) {
	st := newRollStore()
	interrupted(t, "R380", st)
	st.set(nil, "s2")
	logs := &syncBuffer{}
	_, c := reopened(t, "R380", st, logs)
	loadRoot(t, "R380", c, rootCwd(t, st))
	for range 2 {
		if _, err := prompt(t, c, "s1", "next"); err != nil {
			t.Fatalf("[R380] prompt: %v", err)
		}
	}
	ups := rollUpsOf(storedEntries(t, st, "s1"), "s2")
	if len(ups) != 1 {
		t.Fatalf("[R380,R131,R382] %d roll-up(s) of the unreadable minion, want 1", len(ups))
	}
	if _, unknown := usageFlags(ups[0].Usage); !unknown || ups[0].Usage.TotalTokens != 0 {
		t.Errorf("[R380,R377] the roll-up's tokens %d, costUnknown %v; want 0, true", ups[0].Usage.TotalTokens, unknown)
	}
	if !strings.Contains(logs.String(), "cannot be read") || !strings.Contains(logs.String(), "session=s2") || !strings.Contains(logs.String(), "parent=s1") {
		t.Errorf("[R380] no warning names the unreadable file: %s", logs.String())
	}
}

// rollUpNestedInterrupted: a depth-1 minion whose own minion never ended is
// rolled up as its file stands, estimated, its file untouched (R378).
func rollUpNestedInterrupted(t *testing.T) {
	st := newRollStore()
	st.parents = map[string]string{"s2": "s1", "s3": "s2"}
	f := rollRoot(t, "R378", st, &syncBuffer{}, llmtest.Text("ok"))
	f.rootPrompt(t, "R378")
	d1 := f.open(t, "R378", f.root, minionJob("read"), "s2")
	job := minionJob("read")
	job.Depth = 2
	d2 := f.open(t, "R378", d1, job, "s3")
	for _, w := range []struct{ p, m *liveSession }{{d1, d2}, {f.root, d1}} {
		if err := f.a.writeSpawn(t.Context(), w.p, job, w.m); err != nil {
			t.Fatalf("[R378] spawn: %v", err)
		}
	}
	f.prompt(t, "R378", "s2")
	if err := f.a.Close(); err != nil {
		t.Fatalf("[R378] close: %v", err)
	}
	d1Before := len(storedEntries(t, st, "s2"))
	_, c := reopened(t, "R378", st, &syncBuffer{})
	loadRoot(t, "R378", c, rootCwd(t, st))
	if _, err := prompt(t, c, "s1", "next"); err != nil {
		t.Fatalf("[R378] prompt: %v", err)
	}
	ups := rollUpsOf(storedEntries(t, st, "s1"), "s2")
	if len(ups) != 1 {
		t.Fatalf("[R378,R131] %d roll-up(s) of s2, want 1", len(ups))
	}
	if est, unknown := usageFlags(ups[0].Usage); !est || unknown {
		t.Errorf("[R378] s2's roll-up estimated %v, costUnknown %v; want true, false", est, unknown)
	}
	if after := len(storedEntries(t, st, "s2")); after != d1Before {
		t.Errorf("[R378] the root's prompt wrote %d entries into s2's file", after-d1Before)
	}
}

// rollUpAgentClosed: a roll-up whose append fails is logged and not
// retried; the next process's prompt reconciles it (R381).
func rollUpAgentClosed(t *testing.T) {
	st := newRollStore()
	logs := &syncBuffer{}
	st.parents = map[string]string{"s2": "s1"}
	f := rollRoot(t, "R381", st, logs, llmtest.Text("ok"))
	f.rootPrompt(t, "R381")
	st.set(func(e session.Entry) bool { return e.Type == session.TypeUsage && e.Kind == usageKindMinion }, "")
	run := runMinion(t, "R381", f, f.root, minionJob("read"))
	if !strings.Contains(logs.String(), "roll-up was not written") || !strings.Contains(logs.String(), "session="+run.Session()) {
		t.Errorf("[R381] no warning names the minion whose roll-up failed: %s", logs.String())
	}
	if ends := customs[minionEnd](f.root.log.Entries(), customMinionEnd); len(ends) != 0 {
		t.Errorf("[R381,R375] an end was written after the roll-up failed: %+v", ends)
	}
	st.set(nil, "")
	if err := f.a.Close(); err != nil {
		t.Fatalf("[R381] close: %v", err)
	}
	_, c := reopened(t, "R381", st, &syncBuffer{})
	loadRoot(t, "R381", c, rootCwd(t, st))
	if _, err := prompt(t, c, "s1", "next"); err != nil {
		t.Fatalf("[R381] prompt: %v", err)
	}
	if ups := rollUpsOf(storedEntries(t, st, "s1"), run.Session()); len(ups) != 1 {
		t.Errorf("[R381,R131,R375] %d roll-up(s) after the next prompt, want the reconciled one", len(ups))
	}
}

// usageEntry is a usage entry of kind, holding u, and mark as its minion
// member when it is not nil.
func usageEntry(id, kind string, u session.Usage, mark *rollMark) session.Entry {
	e := session.Entry{Type: session.TypeUsage, ID: id, Kind: kind, Usage: &u}
	if mark != nil {
		e.Unknown, _ = jsonx.Marshal(map[string]rollMark{"minion": *mark})
	}
	return e
}

// callEntry is an assistant message holding one tool call.
func callEntry(id string) session.Entry {
	b, _ := jsonx.Marshal([]session.Block{{Type: session.BlockToolCall, ID: "c-" + id, Name: "read"}})
	return session.Entry{Type: session.TypeMessage, ID: id, Message: &session.Message{Role: session.RoleAssistant, Content: b}}
}

// spent is a usage of 10 input, 5 output, 3 cache read and 2 cache write
// tokens, at cost.
func spent(cost float64) session.Usage {
	return session.Usage{Input: 10, Output: 5, CacheRead: 3, CacheWrite: 2, TotalTokens: 20, Cost: session.Cost{Total: cost}}
}

func TestMinionRollUpUnits_0076(t *testing.T) {
	t.Run("mark", func(t *testing.T) {
		good := usageEntry("e1", usageKindMinion, spent(0), &rollMark{Session: "s2", UpTo: "u1"})
		if m, ok := markOf(good); !ok || m != (rollMark{Session: "s2", UpTo: "u1"}) {
			t.Errorf("[R225] markOf of a minion's roll-up = %+v, %v", m, ok)
		}
		custom := good
		custom.Type = session.TypeCustom
		turn := usageEntry("e2", "turn", spent(0), &rollMark{Session: "s2"})
		noMember := usageEntry("e3", usageKindMinion, spent(0), nil)
		noMember.Unknown = jsontext.Value(`{"estimated":true}`)
		for name, e := range map[string]session.Entry{"not a usage entry": custom, "not a minion's kind": turn, "no minion member": noMember} {
			if m, ok := markOf(e); ok {
				t.Errorf("[R225] markOf of an entry that is %s = %+v, true", name, m)
			}
		}
		var v struct{}
		if jsonx.Unmarshal(nil, &v) == nil {
			t.Errorf("[R225] an empty member reads as JSON, so markOf's empty check is not the only guard")
		}
	})

	t.Run("last_mark", func(t *testing.T) {
		es := []session.Entry{
			usageEntry("a", usageKindMinion, spent(0), &rollMark{Session: "s2", UpTo: "u1"}),
			usageEntry("b", usageKindMinion, spent(0), &rollMark{Session: "s3", UpTo: "u9"}),
			usageEntry("c", usageKindMinion, spent(0), &rollMark{Session: "s2", UpTo: "u5"}),
			usageEntry("d", "turn", spent(0), nil),
		}
		for id, want := range map[string]string{"s2": "u5", "s3": "u9", "s4": ""} {
			if got := lastMark(es, id); got != want {
				t.Errorf("[R225] lastMark of %s = %q, want %q", id, got, want)
			}
		}
	})

	t.Run("run_entries", func(t *testing.T) {
		es := []session.Entry{{ID: "a"}, {ID: "b"}, {ID: "c"}}
		for _, c := range []struct {
			upTo  string
			n     int
			found bool
		}{{"", 3, true}, {"a", 2, true}, {"c", 0, true}, {"zz", 3, false}} {
			if got, found := runEntries(es, c.upTo); len(got) != c.n || found != c.found {
				t.Errorf("[R225] runEntries after %q = %d entries, found %v; want %d, %v", c.upTo, len(got), found, c.n, c.found)
			}
		}
	})

	t.Run("entry_fields", func(t *testing.T) {
		es := []session.Entry{usageEntry("a", "turn", spent(0.5), nil), callEntry("b"), usageEntry("c", "turn", spent(0.5), nil), callEntry("d")}
		e, calls := rollUp{id: "s9", agent: "explore", provider: "p", model: "m", entries: es, priced: true}.entry()
		u := e.Usage
		if u.Input != 20 || u.Output != 10 || u.CacheRead != 6 || u.CacheWrite != 4 || u.TotalTokens != 40 || !near(u.Cost.Total, 1) {
			t.Errorf("[R68] the roll-up's usage %+v, want 20/10/6/4 tokens, 40 in all, cost 1", *u)
		}
		if e.Note != "explore s9" || e.Provider != "p" || e.Model != "m" || calls != 2 {
			t.Errorf("[R68] the roll-up's note %q, provider %q, model %q, tool calls %d; want %q, p, m, 2", e.Note, e.Provider, e.Model, calls, "explore s9")
		}
		if m, _ := markOf(e); m != (rollMark{Session: "s9", UpTo: "d"}) {
			t.Errorf("[R225] the roll-up's mark %+v, want s9 up to d", m)
		}
		if est, unknown := usageFlags(u); est || unknown {
			t.Errorf("[R68] an exact run's roll-up is estimated %v, costUnknown %v", est, unknown)
		}
		after, _ := rollUp{id: "s9", entries: es, upTo: "b", priced: true}.entry()
		if after.Usage.Input != 10 {
			t.Errorf("[R225] a roll-up after b holds %d input tokens, want the entries after it, 10", after.Usage.Input)
		}
	})
}

func TestMinionRollUpFlags_0076(t *testing.T) {
	t.Run("entry_flags", func(t *testing.T) {
		unknownRoll := usageEntry("u", usageKindMinion, session.Usage{Unknown: jsontext.Value(`{"estimated":true,"costUnknown":true}`)}, &rollMark{Session: "x"})
		estRoll := usageEntry("v", usageKindMinion, session.Usage{Unknown: jsontext.Value(`{"estimated":true}`)}, &rollMark{Session: "y"})
		plain := usageEntry("p", "turn", spent(0.5), nil)
		for _, c := range []struct {
			row         string
			r           rollUp
			est, unk    bool
			cost        float64
			description string
		}{
			{"R377", rollUp{entries: []session.Entry{plain}}, true, true, 0, "an unpriced model: cost 0, estimated, unknown"},
			{"R377", rollUp{entries: []session.Entry{plain, unknownRoll}, priced: true}, true, true, 0, "an unknown roll-up in the run"},
			{"R377", rollUp{entries: []session.Entry{plain, estRoll}, priced: true}, true, false, 0.5, "an estimated roll-up in the run"},
			{"R225", rollUp{entries: []session.Entry{plain}, upTo: "gone", priced: true}, true, false, 0.5, "a lost upTo"},
			{"R375", rollUp{entries: []session.Entry{plain}, priced: true, estimated: true}, true, false, 0.5, "the caller's estimate"},
		} {
			e, _ := c.r.entry()
			est, unk := usageFlags(e.Usage)
			if est != c.est || unk != c.unk || !near(e.Usage.Cost.Total, c.cost) {
				t.Errorf("[%s] %s: estimated %v, costUnknown %v, cost %v; want %v, %v, %v", c.row, c.description, est, unk, e.Usage.Cost.Total, c.est, c.unk, c.cost)
			}
		}
	})

	t.Run("unended", func(t *testing.T) {
		spawn := func(s string) session.Entry {
			e, _ := customEntry(customMinion, minionSpawn{Call: "c", Session: s})
			return e
		}
		end := func(s string) session.Entry {
			e, _ := customEntry(customMinionEnd, minionEnd{Session: s, Status: "completed"})
			return e
		}
		notCustom := spawn("s7")
		notCustom.Type = session.TypeMessage
		blank, _ := customEntry(customMinion, minionSpawn{Call: "c"})
		es := []session.Entry{spawn("s2"), spawn("s3"), end("s2"), notCustom, blank, spawn("s4"), end("s4"), spawn("s4")}
		var got []string
		for _, sp := range unended(es) {
			got = append(got, sp.Session)
		}
		if strings.Join(got, " ") != "s3 s4" {
			t.Errorf("[R380] unended minions %v, want s3 and s4 (spawned again after its end), in spawn order", got)
		}
	})

	t.Run("rolled_after", func(t *testing.T) {
		spawn, _ := customEntry(customMinion, minionSpawn{Parent: "s1", Session: "s2"})
		other := usageEntry("o", usageKindMinion, spent(0), &rollMark{Session: "s3", ToolCalls: 9})
		mine := usageEntry("m", usageKindMinion, spent(0), &rollMark{Session: "s2", ToolCalls: 4})
		if m, ok := rolledAfter([]session.Entry{spawn, other}, "s2", 0); ok {
			t.Errorf("[R387] another minion's roll-up %+v is taken for s2's", m)
		}
		if m, ok := rolledAfter([]session.Entry{spawn, other, mine}, "s2", 0); !ok || m.ToolCalls != 4 {
			t.Errorf("[R387] rolledAfter = %+v, %v; want s2's roll-up counting 4 tool calls", m, ok)
		}
		if m, ok := rolledAfter([]session.Entry{mine, spawn}, "s2", 1); ok {
			t.Errorf("[R387] a roll-up before the spawn %+v is taken for one after it", m)
		}
	})

	t.Run("totals_flags", func(t *testing.T) {
		est := session.Usage{Unknown: jsontext.Value(`{"estimated":true,"costUnknown":true}`)}
		exact := spent(1)
		exact.Unknown = jsontext.Value(`{"estimated":false,"costUnknown":false}`)
		tot := sessionTotals([]session.Entry{usageEntry("a", "turn", est, nil), usageEntry("b", "turn", exact, nil)})
		if !tot.estimated || !tot.costUnknown {
			t.Errorf("[R377] totals estimated %v, costUnknown %v after a marked usage and a plain one; want true, true", tot.estimated, tot.costUnknown)
		}
	})
}

// costUpdates are the costs of the usage_updates c's client has had for
// session id, nil for one with none.
func costUpdates(c *acptest.Client, id acp.SessionId) []*float64 {
	var out []*float64
	for _, n := range c.Updates() {
		if n.SessionId == id && n.Update.UsageUpdate != nil {
			var v *float64
			if cost := n.Update.UsageUpdate.Cost; cost != nil {
				v = new(cost.Amount)
			}
			out = append(out, v)
		}
	}
	return out
}

// waitCostUpdates waits for more than n of id's usage_updates.
func waitCostUpdates(t *testing.T, row string, c *acptest.Client, id acp.SessionId, n int) []*float64 {
	t.Helper()
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(5 * time.Millisecond) {
		if ups := costUpdates(c, id); len(ups) > n {
			return ups
		}
	}
	t.Fatalf("[%s] no usage_update after the roll-up", row)
	return nil
}

func TestMinionUsageUpdate_0076(t *testing.T) {
	f := rollRoot(t, "R69", newRollStore(), &syncBuffer{}, usageTurn("ok", 1000, 100))
	f.rootPrompt(t, "R69")
	ups := costUpdates(f.outer, f.root.id)
	if len(ups) == 0 || ups[len(ups)-1] == nil || *ups[len(ups)-1] == 0 {
		t.Fatalf("[R69] the priced root sent no cost before its minion: %v", ups)
	}
	n := len(ups)
	run := runMinion(t, "R69", f, f.root, minionJob("read"))
	ups = waitCostUpdates(t, "R69", f.outer, f.root.id, n)
	want := sessionTotals(f.root.log.Entries()).cost
	minion := rollUpsOf(f.root.log.Entries(), run.Session())
	if len(minion) != 1 || minion[0].Usage.Cost.Total == 0 {
		t.Fatalf("[R69] the minion's roll-up %v, want one, priced", minion)
	}

	t.Run("parent_updated_at_rollup", func(t *testing.T) {
		last := ups[len(ups)-1]
		if last == nil || !near(*last, want) {
			t.Errorf("[R69] the parent's usage_update after the roll-up costs %v, want %v (the minion's once)", last, want)
		}
	})

	t.Run("unpriced_model_sends_no_cost", func(t *testing.T) {
		g := rollRoot(t, "R379", newRollStore(), &syncBuffer{})
		g.root.model = "m2"
		if up := g.a.contextUpdate(g.root, 0); up.UsageUpdate.Cost != nil {
			t.Errorf("[R379] a session on an unpriced model sent cost %v", *up.UsageUpdate.Cost)
		}
	})

	t.Run("unknown_part_omitted", func(t *testing.T) {
		job := minionJob("read")
		job.Model.Ref.Model = "m2"
		n := len(costUpdates(f.outer, f.root.id))
		runMinion(t, "R379", f, f.root, job)
		ups := waitCostUpdates(t, "R379", f.outer, f.root.id, n)
		if last := ups[len(ups)-1]; last != nil {
			t.Errorf("[R379,R377] the parent's cost %v was sent with an unknown part", *last)
		}
	})
}
