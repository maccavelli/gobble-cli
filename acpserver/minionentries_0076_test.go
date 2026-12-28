package acpserver

import (
	"context"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"iter"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	acp "github.com/maccavelli/acp-go-sdk2"

	"github.com/maccavelli/gobble-cli/acpclient/acptest"
	"github.com/maccavelli/gobble-cli/acpext"
	"github.com/maccavelli/gobble-cli/internal/testwait"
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
	// afterClose makes a log refuse appends once it is closed, as a file store
	// does: an entry written after its file closed is lost (R417).
	afterClose bool
	parents    map[string]string // a minion's id to the header's ParentSession, read at Create
	// before, when set, is called with each entry about to be appended, in
	// the appending goroutine, and may block it (P6a's interleaving test).
	before func(session.Entry)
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
	s      *rollStore
	closed atomic.Bool
}

// Close closes the log, and fails when the store's failClose is set.
func (l *rollLog) Close() error {
	l.closed.Store(true)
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
	fail, before, afterClose := l.s.failAppend, l.s.before, l.s.afterClose
	l.s.mu.Unlock()
	if afterClose && l.closed.Load() {
		return errors.New("append to a closed log")
	}
	if before != nil {
		before(e)
	}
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

// waitRun waits for run to end, through the hang guard, which fails the
// test, tagged row, at its deadline (0095-MADR T9).
func waitRun(t *testing.T, row string, run subagent.Run) {
	t.Helper()
	waitEvent(t, fmt.Sprintf("[%s] minion %s to end", row, run.Session()), run.Done())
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
	// Restated by 0089-MADR BR32: the spawn is written under the guard before
	// any session opens, so R375's spawn failure closes nothing ("and the
	// close's error" retired) and R374's open failure ends the run failed.
	t.Run("spawn_append_and_close_fail", func(t *testing.T) {
		st := newRollStore()
		f := rollRoot(t, "R375", st, &syncBuffer{})
		f.open(t, "R375", f.root, minionJob("read"), "m0") // the root's holder and tree exist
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
		_, err := (&minionTask{a: f.a, parent: f.root}).Start(t.Context(), minionJob("read"), nil)
		if err == nil || !strings.Contains(err.Error(), "append refused") || strings.Contains(err.Error(), "close refused") {
			t.Errorf("[R375] start = %v, want the append's error alone (BR32)", err)
		}
		next := f.a.newID() // the counter's next: the refused start took the one before
		if held := heldIDs(f.root, next); len(held) != 0 {
			t.Errorf("[R375] the tree holds %v after the refused start, its place held (BR32, A9)", held)
		}
		for _, id := range []string{"s1", "s2", "s3", next} {
			if s := f.session(acp.SessionId(id)); s != nil && s.minion != nil && s.id != "m0" {
				t.Errorf("[R375] a session %s was opened for the refused start (BR32)", id)
			}
		}
	})
	t.Run("first_entry_append_fails", func(t *testing.T) {
		st := newRollStore()
		f := rollRoot(t, "R374", st, &syncBuffer{})
		st.set(func(e session.Entry) bool {
			return e.CustomType == customMinion && strings.Contains(string(e.Data), `"parentSession"`)
		}, "")
		run, err := (&minionTask{a: f.a, parent: f.root}).Start(t.Context(), minionJob("read"), nil)
		if err != nil {
			t.Fatalf("[R374] start with the minion's first entry refused = %v, want a run that ends failed (BR32)", err)
		}
		waitClosed(t, "R374", run.Done(), "the run never ended")
		if o := run.Outcome(); o.Status != statusFailed || o.Err == nil || !strings.Contains(o.Err.Error(), "append refused") {
			t.Errorf("[R374] the run's outcome %+v, want failed with the append's error (BR32)", o)
		}
		spawns, ends := 0, map[string]string{}
		for _, e := range f.root.log.Entries() {
			var sp minionSpawn
			var end minionEnd
			switch {
			case e.CustomType == customMinion && jsonx.Unmarshal(e.Data, &sp) == nil && sp.Session == run.Session():
				spawns++
			case e.CustomType == customMinionEnd && jsonx.Unmarshal(e.Data, &end) == nil && end.Session == run.Session():
				ends[end.Session] = end.Status
			}
		}
		if spawns != 1 || len(ends) != 1 || ends[run.Session()] != "failed" {
			t.Errorf("[R374] the parent's file holds %d spawn(s) and ends %v, want one spawn and one failed end (BR32)", spawns, ends)
		}
		if f.session(acp.SessionId(run.Session())) != nil {
			t.Error("[R374] a minion session was left open (BR32)")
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
	_, err := (&minionTask{a: f.a, parent: f.root}).Start(t.Context(), minionJob("read"), nil)
	if err == nil || !strings.Contains(err.Error(), "append refused") {
		t.Fatalf("[R375] start = %v, want the append's error", err)
	}
	if f.session("s2") != nil {
		t.Errorf("[R375] the minion's session is still open after its spawn entry failed")
	}
	st.set(nil, "")
	// The failed start opens no session, so the root's set held none and the
	// block below never ran (0089-PLAN P5b, "P5b restores two failing checks"
	// (1)): a minion opened now puts one in the root's set, so BR61b's reading
	// of the holder, f.holdsMinions(), is kept and the A9 checks run on s2.
	f.open(t, "R375", f.root, minionJob("read"), "m0")
	// The slot, read from the tree (0089-PLAN P4, the Files bullet for
	// l.pools.For): the node removed and its place given back (A9).
	if f.holdsMinions() {
		if _, held := f.root.runs.Lookup("s2"); held {
			t.Errorf("[R375] the slot was not freed: the tree still holds s2's node")
		}
		g, err := f.root.runs.Admit(subagent.Admission{ID: "probe", Depth: 1})
		if err != nil {
			t.Errorf("[R375] the slot was not freed: %v", err)
		} else {
			g.Drop()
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

// releasesServed is how many terminal releases ask's client received.
func releasesServed(ask *askClient) int {
	n := 0
	for _, r := range ask.servedRequests() {
		if strings.HasPrefix(r, "release ") {
			n++
		}
	}
	return n
}

// sweptOf says minion id's terminals were released on its root's minionConn:
// its run ended and untracked, or its session closed (R21; 0089-MADR BR61b).
func sweptOf(c *minionConn, id string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.swept[acp.SessionId(id)]
}

// pastBound is a foreground run whose minion's turn a deaf model call holds
// after the root's session/cancel: the call returns its cancelled report
// within closeWait (T5), while the run's node stays Stopping and tracked until
// its held call returns (T13). release lets the call go (0089-MADR BR78:
// restated from R375's bound, the claimant and the written mark, which P5c
// deletes).
func pastBound(t *testing.T, row string) (b *bgFixture, run *minionRun, release func()) {
	t.Helper()
	return pastBoundWith(t, row, 1, nil)
}

// pastBoundWith is pastBound under a closeWait of wait, its outer client
// served through wrap, advertising terminals, when set (0089-MADR BR114: a
// close's terminal release is bounded by closeWait from its send, so a leg
// that counts the releases a client receives needs a closeWait a release can
// be sent within).
func pastBoundWith(t *testing.T, row string, wait time.Duration, wrap func(*acptest.Client) acp.Client) (b *bgFixture, run *minionRun, release func()) {
	t.Helper()
	setCloseWait(t, wait)
	if wrap != nil {
		b = newBGTerminal(t, row, Options{ModelInfo: pricedInfo}, wrap, llmtest.Text("ok"))
	} else {
		b = newBG(t, row, Options{ModelInfo: pricedInfo}, llmtest.Text("ok"))
	}
	s2 := b.minion("s2", usageTurn("late", 1000, 100))
	release, _ = deafBound(t, s2, 1) // let go by the test's own bound too, never to decide a pass
	run = spawnMinion(t, row, b.minionFixture, b.root, minionJob("read")).(*minionRun)
	<-s2.reached(1)
	cancelRootOf(t, b.minionFixture, row+",BR78")
	waitRun(t, row+",BR78,T5", run) // the call's cancelled return within closeWait; no end written yet
	if n, ok := b.root.runs.Lookup("s2"); !ok || !n.Stopping {
		t.Fatalf("[%s,BR78,T13] the run's node after its call returned: live %v, want Stopping", row, ok)
	}
	return b, run, release
}

// A foreground run whose minion's turn runs on past R375's bound stays tracked
// and shows `stopping`: in _gobble/usage and the minions list, fork and clone of
// it refused, its terminals not released; when its turn releases it is untracked,
// its end's status, cancelled, shows, its terminals are released and fork and
// clone are served (R465, R447, R431, R21).
func rollUpPastCloseWaitStopping(t *testing.T) {
	b, _, release := pastBound(t, "R465")
	text, _ := usageExtText(t, b)
	if l := lineOf(blockOf(text), "s2"); !strings.Contains(l, "  stopping  ") {
		t.Errorf("[R465,R447] _gobble/usage's line for the foreground run past the bound is %q, want stopping", l)
	}
	if got := b.a.minionLines(b.root); len(got) != 1 || !strings.HasSuffix(got[0], "[stopping]") {
		t.Errorf("[R465,R447] the minions list is %q, want the run stopping", got)
	}
	for _, method := range []string{"_gobble/fork", "_gobble/clone"} {
		_, err := b.c.Client.CallExtension(t.Context(), method, map[string]any{"sessionId": "s2", "entryId": "x"})
		if code, reason := rpcRefusal(t, "R465", err); code != -32602 || !strings.Contains(reason, "whose run is in progress") {
			t.Errorf("[R465,R431] %s of the run past the bound: %d %q, want -32602, in progress", method, code, reason)
		}
	}
	if sweptOf(b.rootConn(), "s2") {
		t.Error("[R465,R21] the run's terminals were released at the bound, while its turn may still use them")
	}
	release()
	b.untracked(t, "s2")
	text, _ = usageExtText(t, b)
	if l := lineOf(blockOf(text), "s2"); !strings.Contains(l, "  cancelled  ") {
		t.Errorf("[R465,R447] _gobble/usage's line after the turn released is %q, want cancelled, the end's status", l)
	}
	// The release follows the node's End (0089-MADR BR71): the run's tail is
	// awaited (BR72).
	if !eventually(t, func() bool { return sweptOf(b.rootConn(), "s2") }) {
		t.Error("[R465,R21] the run's terminals were not released when its turn released")
	}
	if _, err := b.c.Client.CallExtension(t.Context(), "_gobble/clone", map[string]any{"sessionId": "s2"}); err != nil {
		t.Errorf("[R465,R431] _gobble/clone of the run after its turn released: %v, want it served", err)
	}
}

// A close while such a run is `stopping` writes no second end for it: its end is
// written, and the close releases its terminals as it closes the minion (R465,
// R429, R416). Restated by 0089-MADR BR70: the close, its deadline past,
// abandons the run, and by its answer, the deaf call still held and the run's
// node still live, it has released the run's terminals itself; then the call
// is let go and the run's tail awaited (BR72). Restated by BR114: the minion
// holds one terminal on a client that counts the releases it receives; the
// close's deadline is past when it reaches its release, which it sends off
// its own path, under its own bound: by the close's answer, or the release's
// end after it (the hook afterCloseRelease), the client has received one
// release.
func rollUpPastCloseWaitCloseOneEnd(t *testing.T) {
	ask := &askClient{}
	b, run, release := pastBoundWith(t, "R465", 50*time.Millisecond, func(c *acptest.Client) acp.Client {
		c.Terminals = &acptest.Terminals{} // the client makes and releases terminals
		ask.Client = c
		return ask
	})
	l := b.rootConn()
	if _, err := l.CreateTerminal(t.Context(), acp.CreateTerminalRequest{SessionId: "s2", Command: "echo"}); err != nil {
		t.Fatalf("[R465,BR114] s2's terminal: %v", err)
	}
	released := make(chan struct{})
	b.a.afterCloseRelease = func(id acp.SessionId) { // set before the close starts
		if id == "s2" {
			close(released)
		}
	}
	b.closing(t, "R465")()
	if !sweptOf(l, "s2") {
		t.Fatal("[R465,R429,BR70] the close answered without releasing the abandoned run's terminals")
	}
	if _, live := b.root.runs.Lookup("s2"); !live {
		t.Error("[R465,R429,BR70] the run's node ended before the call was let go: the release is not the close's")
	}
	waitClosed(t, "R465,BR114", released, "the close's release of s2's terminal never ended")
	if n := releasesServed(ask); n != 1 {
		t.Errorf("[BR70,BR114] the client was sent %d terminal release(s), want 1: s2's, its root's close past its deadline", n)
	}
	release()
	nodeEnded(t, "R465", b.root, run.Session())
	// Restated by 0089-MADR BR78 (2): no claimant writes at the bound (K6), and
	// the run's own end, once its call is let go, is refused by the seal (E9);
	// its one end is reconciled at the next live prompt (L14, P5d's).
	if n, status := b.endsOf("s2"); n != 0 {
		t.Errorf("[R465,K6,E9,BR78] the sealed parent's file holds %d end(s) of the run, the last %q, want none", n, status)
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
	t.Run("past_closewait_stopping", rollUpPastCloseWaitStopping)
	t.Run("past_closewait_close_one_end", rollUpPastCloseWaitCloseOneEnd)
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
	// Its claimed turns read directly, liveSession.claims under Agent.mu
	// (0089-MADR BR92); its three waitTurn checks removed with waitTurn
	// (BR61m).
	f.a.mu.Lock()
	n := ms.claims
	f.a.mu.Unlock()
	if n != 0 {
		t.Fatalf("[R388] precondition: a minion's session just opened has claimed %d turn(s), want 0 (so Start's count before a run is 0)", n)
	}
	f.prompt(t, "R388", "s2")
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
	f.standIn(t, "R68", d1) // its parent's live node in the tree (0089-MADR BR43)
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
// usage only (R225). Restated by 0089-MADR BR68 (1): s2 is opened directly
// (no run, so no own close seals it) and both its turns are direct turns;
// the first turn's roll-up is written by the leg, as the second's is.
func rollUpSecondRun(t *testing.T) {
	f := rollRoot(t, "R225", newRollStore(), &syncBuffer{})
	f.mu.Lock()
	f.scripts["s2"] = llmtest.NewScript(usageTurn("one", 1000, 100), usageTurn("two", 5000, 500))
	f.mu.Unlock()
	ms := f.open(t, "R225", f.root, minionJob("read"), "s2")
	f.prompt(t, "R225", ms.id)
	f.a.writeRollUp(t.Context(), f.root, f.a.runRollUp(f.root, ms, "general", false), "completed", 0)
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
// the run's prompt has returned; the roll-up waits for the turn (R375). It
// runs in a synctest bubble: once every goroutine waits, the turn has not
// released, so the run must not have ended (0095-MADR T1, R2).
func rollUpCancelWaits(t *testing.T) {
	g := testwait.New(t)
	synctest.Test(t, func(t *testing.T) {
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
		g.For(t, "[R375] the minion's model call to start", held.entered)
		cancelMinion(t, f.a, "R375,BR95", run.Session()) // the user's cancel of the minion (0089-MADR BR95)
		g.For(t, "[R375] the minion's model call to see the cancel", held.cancelled)
		synctest.Wait()
		select { // the turn has not released, so the run must not end
		case <-run.Done():
			t.Errorf("[R375] the run ended while its minion's cancelled turn had not released")
		default:
		}
		close(held.release)
		g.For(t, fmt.Sprintf("[R375] minion %s to end", run.Session()), run.Done())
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
	})
}

// rollUpPastCloseWait: a minion's turn still running at closeWait is rolled
// up as it stands, marked estimated (R375, Q162); a turn that released is not.
// Restated by 0089-MADR BR94 (2026-12-24, "Restate to one exact roll-up"):
// the call returns at the bound, and the run's own goroutine writes one exact
// roll-up at its real end (T11, K6).
func rollUpPastCloseWait(t *testing.T) {
	setCloseWait(t, 100*time.Millisecond) // its restore is registered before the change (R403)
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
		select {
		case <-held.release:
		default:
			close(held.release)
		}
	})
	run := spawnMinion(t, "R375", f, f.root, minionJob("read"))
	waitClosed(t, "R375", held.entered, "the minion's model call never started")
	cancelRootOf(t, f, "R375,BR94") // the root's session/cancel (0089-MADR BR94)
	waitClosed(t, "R375", held.cancelled, "the minion's model call never saw the cancel")
	waitRun(t, "R375,BR94,T5", run) // the turn is held: the call returns its cancelled report within closeWait
	if n, ok := f.root.runs.Lookup(run.Session()); !ok || !n.Stopping {
		t.Errorf("[R375,BR94,T13] the run's node after its call returned: live %v, want Stopping until its held call returns", ok)
	}
	// The held turn let go, the run's tail awaited before the test goes on
	// (0089-MADR BR72); the run's own goroutine writes its roll-up (K6, T11).
	select {
	case <-held.release:
	default:
		close(held.release)
	}
	nodeEnded(t, "R375", f.root, run.Session())
	ups := rollUpsOf(f.root.log.Entries(), run.Session())
	if len(ups) != 1 {
		t.Fatalf("[R375] %d roll-up(s) past closeWait, want 1", len(ups))
	}
	// Restated by 0089-MADR BR94's 2026-12-24 ruling: no claimant writes at the
	// bound (X5, K6); the one roll-up is the run's own, written at its real end
	// from its complete log (T11), so it is exact. Only reconcile marks a
	// roll-up estimated (R378).
	if est, unknown := usageFlags(ups[0].Usage); est || unknown || ups[0].Usage.Input != 1000 {
		t.Errorf("[R375,BR94,K6] the roll-up past closeWait: estimated %v, costUnknown %v, input %d; want false, false, 1000 (one exact roll-up at the run's real end)",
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

// rollUpNestedInterrupted: a depth-1 minion whose own minion never ended:
// the root's next live prompt reconciles the depth-2 into the depth-1's file
// first, its roll-up then its end, and rolls the depth-1 up from that file,
// not estimated (R378, restated to E3's outcome by 0089-MADR BR131).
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
	if est, unknown := usageFlags(ups[0].Usage); est || unknown {
		t.Errorf("[R378,E3,BR131] s2's roll-up estimated %v, costUnknown %v; want false, false: s3 reconciled into s2's file first", est, unknown)
	}
	s2File := storedEntries(t, st, "s2")
	if len(s2File) != d1Before+2 {
		t.Fatalf("[R378,E3,BR131] the root's prompt wrote %d entries into s2's file, want 2: s3's roll-up, then its end", len(s2File)-d1Before)
	}
	if m, ok := markOf(s2File[d1Before]); !ok || m.Session != "s3" {
		t.Errorf("[E3,E8,BR131] the first entry the root's prompt wrote into s2's file is not s3's roll-up: %+v", s2File[d1Before])
	}
	if got := endStatuses(s2File[d1Before+1:], "s3"); !slices.Equal(got, oneInterrupted) {
		t.Errorf("[E3,E8,BR131] the second entry the root's prompt wrote into s2's file holds the end(s) %q of s3, want one, interrupted", got)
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
	var ups []*float64
	waitCond(t, fmt.Sprintf("[%s] a usage_update after the roll-up", row), func() bool {
		ups = costUpdates(c, id)
		return len(ups) > n
	})
	return ups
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

// listIDs are the ids session/list gives over c.
func listIDs(t *testing.T, row string, c *acptest.Conn) []acp.SessionId {
	t.Helper()
	resp, err := c.Client.ListSessions(t.Context(), acp.ListSessionsRequest{})
	if err != nil {
		t.Fatalf("[%s] list: %v", row, err)
	}
	var out []acp.SessionId
	for _, s := range resp.Sessions {
		out = append(out, s.SessionId)
	}
	return out
}

// A stored minion's file, which no Agent of this process opened, is left
// out of session/list by its row's parent; a fork of its parent, whose
// header names a source and carries no mark, stays listed (0076-MADR R65,
// R136).
func TestMinionHiddenFromList_0076(t *testing.T) {
	t.Run("stored_minion_hidden", func(t *testing.T) {
		st := newRollStore()
		interrupted(t, "R65", st)
		_, c := reopened(t, "R65", st, &syncBuffer{})
		if got := listIDs(t, "R65", c); !slices.Equal(got, []acp.SessionId{"s1"}) {
			t.Errorf("[R65,R136,R336] a second Agent's session/list gives %q, want only the root s1: minion s2's file is marked, so its summary has a parent", got)
		}
	})
	t.Run("fork_still_listed", func(t *testing.T) {
		st := newRollStore()
		interrupted(t, "R136", st)
		_, c := reopened(t, "R136", st, &syncBuffer{})
		resp, err := c.Client.NewSession(t.Context(), acp.NewSessionRequest{Cwd: rootCwd(t, st), McpServers: []acp.McpServer{},
			Meta: map[string]any{gobble: map[string]any{"forkFrom": "s1"}}})
		if err != nil {
			t.Fatalf("[R136] fork: %v", err)
		}
		got := listIDs(t, "R136", c)
		if !slices.Contains(got, resp.SessionId) || !slices.Contains(got, "s1") {
			t.Errorf("[R136] session/list gives %q, want the root s1 and its fork %s", got, resp.SessionId)
		}
	})
}

// A run's entries in its parent's file, as the runner writes them (R375).

func spawnOf(t *testing.T, parent, id, agent, prov, model string) session.Entry {
	t.Helper()
	e, err := customEntry(customMinion, minionSpawn{Call: "c-" + id, Parent: parent, Session: id, Agent: agent, Provider: prov, Model: model})
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func endOf(t *testing.T, id, status string) session.Entry {
	t.Helper()
	e, err := customEntry(customMinionEnd, minionEnd{Session: id, Status: status})
	if err != nil {
		t.Fatal(err)
	}
	return e
}

// rollOf is minion id's roll-up of cost, or of an unknown cost, taking its
// run to the entry upTo of its file.
func rollOf(agent, id, prov, model string, cost float64, unknown bool, upTo string) session.Entry {
	u := spent(cost)
	if unknown {
		u.Cost = session.Cost{}
		u.Unknown = jsontext.Value(`{"estimated":true,"costUnknown":true}`)
	}
	e := usageEntry("", usageKindMinion, u, &rollMark{Session: id, UpTo: upTo})
	e.Provider, e.Model, e.Note = prov, model, agent+" "+id
	return e
}

// withID is e, its id set.
func withID(id string, e session.Entry) session.Entry {
	e.ID = id
	return e
}

func putAll(t *testing.T, s *liveSession, es ...session.Entry) {
	t.Helper()
	for _, e := range es {
		if err := s.append(t.Context(), time.Now(), e); err != nil {
			t.Fatalf("append: %v", err)
		}
	}
}

// storeMinion writes minion id's file, its entries as given.
func storeMinion(t *testing.T, st session.Store, id string, es ...session.Entry) {
	t.Helper()
	log, err := st.Create(t.Context(), session.Header{Type: session.TypeHeader, Version: session.Version, ID: session.ID(id),
		Timestamp: "2026-12-02T10:00:00.000Z", Cwd: "/w", ParentSession: "s1", Unknown: session.MinionMark})
	if err != nil {
		t.Fatalf("create %s: %v", id, err)
	}
	for _, e := range es {
		if err := log.Append(t.Context(), e); err != nil {
			t.Fatalf("append to %s: %v", id, err)
		}
	}
	if err := log.Close(); err != nil {
		t.Fatalf("close %s: %v", id, err)
	}
}

// blockOf is /usage's minions block: the lines after the cost line that are
// the "Minions:" line or are indented.
func blockOf(text string) []string {
	var out []string
	after := false
	for l := range strings.SplitSeq(text, "\n") {
		switch {
		case !after:
			after = strings.HasPrefix(l, "Cost:")
		case len(out) == 0 && strings.HasPrefix(l, "Minions:"), strings.HasPrefix(l, "  "):
			out = append(out, l)
		default:
			return out
		}
	}
	return out
}

// minionLine is a minion's line in the block, indented by indent spaces.
func minionLine(indent int, agent, id, ref, status, cost string) string {
	return strings.Repeat(" ", indent) + agent + " " + id + "  " + ref + "  " + status + "  " + cost
}

// lineOf is the block's line for minion id, "" when it has none.
func lineOf(block []string, id string) string {
	for _, l := range block {
		if strings.Contains(l, " "+id+"  ") {
			return l
		}
	}
	return ""
}

// wantMinion is a minion's expected line.
type wantMinion struct{ id, line string }

// checkMinions asserts the block lists every minion (R158) and each listed
// minion's line reads as wanted, in the order given (R383), and the model
// lines follow the minions' models as they first appear (R383).
func checkMinions(t *testing.T, block []string, wants ...wantMinion) {
	t.Helper()
	last := -1
	var refs []string
	missing := false
	for _, w := range wants {
		l := lineOf(block, w.id)
		if l == "" {
			t.Errorf("[R158] minion %s has no line in the block %q", w.id, block)
			missing = true
			continue
		}
		if l != w.line {
			t.Errorf("[R383] minion %s's line is %q, want %q", w.id, l, w.line)
		}
		if at := slices.Index(block, l); at < last {
			t.Errorf("[R383] minion %s's line comes before an earlier spawn's: %q", w.id, block)
		} else {
			last = at
		}
		if parts := strings.Split(strings.TrimSpace(l), "  "); len(parts) > 1 && !slices.Contains(refs, parts[1]) {
			refs = append(refs, parts[1])
		}
	}
	var got []string
	for _, l := range modelLines(block) {
		got = append(got, strings.SplitN(strings.TrimSpace(l), ":", 2)[0])
	}
	if len(got) > 0 && !missing && !slices.Equal(got, refs) {
		t.Errorf("[R383] the subtotals are for %q in order, want the models in the order they first appear, %q", got, refs)
	}
}

// checkPlaced asserts minion id's line is indented by indent and ends in
// suffix: where a nested or copied minion stands (tag), not how its line is
// worded.
func checkPlaced(t *testing.T, tag string, block []string, id string, indent int, suffix string) {
	t.Helper()
	l := lineOf(block, id)
	if l == "" {
		missing := tag // a nested or copied minion's line is its row's to give (R384, R385)
		if indent == 2 {
			missing = "R158"
		}
		t.Errorf("[%s] minion %s has no line in the block %q", missing, id, block)
		return
	}
	if got := len(l) - len(strings.TrimLeft(l, " ")); got != indent || !strings.HasSuffix(l, suffix) {
		t.Errorf("[%s] minion %s's line %q is indented %d and ends %q, want %d and ending %q", tag, id, l, got, l[max(0, len(l)-len(suffix)):], indent, suffix)
	}
}

// modelLines are the block's subtotal lines: a model, then a colon and its
// cost.
func modelLines(block []string) []string {
	var out []string
	for _, l := range block {
		if rest, indented := strings.CutPrefix(l, "  "); indented && !strings.HasPrefix(rest, " ") && strings.Contains(rest, ": ") && !strings.Contains(strings.SplitN(rest, ": ", 2)[0], " ") {
			out = append(out, l)
		}
	}
	return out
}

// checkModels asserts the block has subtotals (R158) and that they are the
// wanted lines, in any order (tag).
func checkModels(t *testing.T, block []string, tag string, wants ...string) {
	t.Helper()
	got := modelLines(block)
	if len(got) == 0 {
		t.Errorf("[R158] the block %q has no subtotal per model", block)
		return
	}
	if slices.Sort(got); !slices.Equal(got, slices.Sorted(slices.Values(wants))) {
		t.Errorf("[%s] the subtotals are %q, want %q", tag, got, wants)
	}
}

func usageOf(t *testing.T, f *minionFixture, s *liveSession) []string {
	t.Helper()
	return blockOf(f.a.usageText(t.Context(), s, nil, s.log.Entries()))
}

func TestMinionUsageLine_0076(t *testing.T) {
	t.Run("line", usageLine)
	t.Run("stats", usageStats)
	t.Run("none", usageNone)
	t.Run("breakdown", usageBreakdown)
	t.Run("runs_summed", usageRunsSummed)
	t.Run("unknown", usageUnknown)
	t.Run("no_end", usageNoEnd)
	t.Run("nested", usageNested)
	t.Run("nested_after_upto", usageNestedAfterUpTo)
	t.Run("nested_unreadable", usageNestedUnreadable)
	t.Run("nested_live", usageNestedLive)
	t.Run("nested_own_known", usageNestedOwnKnown)
	t.Run("nested_own_unpriced", usageNestedOwnUnpriced)
	t.Run("nested_own_entries_unknown", usageNestedOwnEntriesUnknown)
	t.Run("nested_two_runs", usageNestedTwoRuns)
	t.Run("end_without_run", usageEndWithoutRun)
	t.Run("no_end_after_second_run", usageNoEndAfterSecondRun)
	t.Run("model_change_between_runs", usageModelChange)
	t.Run("kidless", usageKidless)
	t.Run("no_spawn_entry", usageNoSpawn)
	t.Run("running", usageRunning)
	t.Run("ext_usage_while_running", usageWhileRunning(false))
	t.Run("stats_exclude_running", usageWhileRunning(true))
	t.Run("ext_usage_queued", usageQueued)
	t.Run("ext_usage_after_restart", usageAfterRestart)
	t.Run("malformed_spawn", usageMalformedSpawn)
	t.Run("fork_copies_nested", usageForkCopiesNested)
	t.Run("fork_copies", usageForkCopies)
	t.Run("fork_copies_only", usageForkCopiesOnly)
	// stopping_while_tracked is retired with R447's claimant stopping (0089-MADR BR61j, X5).
	t.Run("own_end_not_stopping", usageOwnEndNotStopping)
}

// stopRows are the rows a stopping run's state and cost answer to: the state (R447), the
// cost of the claim's roll-up (R448), and its one end, the goroutine's real end writing
// none (R416, R419).
const stopRows = "R447,R448,R416,R419"

// A run that ends by itself shows its end's status from the moment its end is
// written, though its untrack comes a moment later (R447).
func usageOwnEndNotStopping(t *testing.T) {
	b := newBG(t, "R447", Options{}, llmtest.Text("ok"))
	b.minion("s2", llmtest.Text("found it"))
	hold, inHook := make(chan struct{}), make(chan struct{})
	var once sync.Once
	// Held at afterEndWritten, in place of afterRunEnd (0089-MADR BR55 (7)).
	b.a.afterEndWritten = func(*minionRun) { once.Do(func() { close(inHook) }); <-hold } // after its end, before its untrack
	var closeHold sync.Once
	defer closeHold.Do(func() { close(hold) })
	b.startRun(t, b.root, 1)
	<-inHook
	if b.a.trackedRun(b.root, "s2") == nil {
		t.Fatal("[R447] the run is untracked in the window between its end and its untrack")
	}
	text, _ := usageExtText(t, b)
	if l := lineOf(blockOf(text), "s2"); !strings.Contains(l, "  completed  ") {
		t.Errorf("[R447] the run that ended by itself shows %q between its end and its untrack, want completed", l)
	}
	if got := b.a.minionLines(b.root); len(got) != 1 || !strings.HasSuffix(got[0], "[completed]") {
		t.Errorf("[R447] the minions list is %q between the run's end and its untrack, want it completed", got)
	}
	closeHold.Do(func() { close(hold) })
	b.untracked(t, "s2")
}

// header asserts the block's first line is want (tag).
func header(t *testing.T, tag string, block []string, want string) {
	t.Helper()
	if len(block) == 0 || block[0] != want {
		t.Errorf("[%s] the minions line is %q, want %q", tag, block, want)
	}
}

// twoRuns puts two finished minions in s's file: explore s2 on p/m at 0.100
// and review s3 on p/n at 0.200, s3 rolled up first.
func twoRuns(t *testing.T, s *liveSession) {
	t.Helper()
	id := string(s.id)
	putAll(t, s, spawnOf(t, id, "s2", "explore", "p", "m"), spawnOf(t, id, "s3", "review", "p", "n"),
		rollOf("review", "s3", "p", "n", 0.2, false, ""), endOf(t, "s3", "failed"),
		rollOf("explore", "s2", "p", "m", 0.1, false, ""), endOf(t, "s2", "completed"))
}

// usageLine: a session with roll-ups has a line with the runs and the tree's
// cost after the cost line (R70).
func usageLine(t *testing.T) {
	f := rollRoot(t, "R70", newRollStore(), &syncBuffer{})
	twoRuns(t, f.root)
	text := f.a.usageText(t.Context(), f.root, nil, f.root.log.Entries())
	header(t, "R70", blockOf(text), "Minions: 2 runs, $0.300")
	if cost, minions := strings.Index(text, "Cost:"), strings.Index(text, "Minions:"); cost < 0 || cost > minions {
		t.Errorf("[R70] the minions line (at %d) is not after the cost line (at %d)", minions, cost)
	}
}

// usageStats: SessionStats.Minions holds the runs, the known cost and the
// estimate from the same entries, through get_session_stats and /usage's
// extension (R70).
func usageStats(t *testing.T) {
	f := rollRoot(t, "R70", newRollStore(), &syncBuffer{})
	if m := f.a.statsOf(f.root, f.root.log.Entries()).Minions; m != nil {
		t.Errorf("[R70] a session with no minions has Minions %+v, want none", *m)
	}
	twoRuns(t, f.root)
	check := func(what string, m *acpext.MinionTotals, count int, cost float64, estimated bool) {
		t.Helper()
		if m == nil || m.Count != count || !near(m.Cost, cost) || m.Estimated != estimated {
			t.Errorf("[R70] %s Minions is %+v, want {%d %v %v}", what, m, count, cost, estimated)
		}
	}
	check("the stats'", f.a.statsOf(f.root, f.root.log.Entries()).Minions, 2, 0.3, false)
	res, err := f.a.extUsage(t.Context(), jsontext.Value(`{"sessionId":"`+string(f.root.id)+`"}`))
	if err != nil {
		t.Fatalf("[R70] extUsage: %v", err)
	}
	ur := res.(acpext.UsageResult)
	check("_gobble/usage's stats'", ur.Stats.Minions, 2, 0.3, false)
	header(t, "R70", blockOf(ur.Text), "Minions: 2 runs, $0.300")
	id := string(f.root.id)
	putAll(t, f.root, spawnOf(t, id, "s4", "x", "p", "m2"), rollOf("x", "s4", "p", "m2", 0, true, ""), endOf(t, "s4", "completed"),
		spawnOf(t, id, "s5", "y", "p", "m"), rollOf("y", "s5", "p", "m", 0.05, false, ""), endOf(t, "s5", "completed"))
	check("with an unknown run, then a known one, the stats'", f.a.statsOf(f.root, f.root.log.Entries()).Minions, 4, 0.35, true)
}

// usageNone: a minion that has not ended has no roll-up, so no block (R383).
func usageNone(t *testing.T) {
	f := rollRoot(t, "R383", newRollStore(), &syncBuffer{})
	putAll(t, f.root, spawnOf(t, string(f.root.id), "s2", "explore", "p", "m"))
	if got := usageOf(t, f, f.root); got != nil {
		t.Errorf("[R383] a session with no roll-up has the block %q, want none", got)
	}
}

// usageBreakdown: a line per direct minion in spawn order, each with its
// model and last status and cost, then a subtotal per model (R383, R158).
func usageBreakdown(t *testing.T) {
	f := rollRoot(t, "R383", newRollStore(), &syncBuffer{})
	twoRuns(t, f.root) // rolled up s3 first, spawned s2 first
	got := usageOf(t, f, f.root)
	checkMinions(t, got,
		wantMinion{"s2", minionLine(2, "explore", "s2", "p/m", "completed", "$0.100")},
		wantMinion{"s3", minionLine(2, "review", "s3", "p/n", "failed", "$0.200")})
	checkModels(t, got, "R158", "  p/m: $0.100", "  p/n: $0.200")
}

// usageRunsSummed: a minion run twice is one line, its runs summed, its
// status the last run's (R383).
func usageRunsSummed(t *testing.T) {
	f := rollRoot(t, "R383", newRollStore(), &syncBuffer{})
	id := string(f.root.id)
	putAll(t, f.root, spawnOf(t, id, "s2", "explore", "p", "m"),
		rollOf("explore", "s2", "p", "m", 0.1, false, ""), endOf(t, "s2", "completed"),
		spawnOf(t, id, "s2", "explore", "p", "m"), // its second run's spawn, as a resume writes it
		rollOf("explore", "s2", "p", "m", 0.05, false, ""), endOf(t, "s2", "cancelled"))
	got := usageOf(t, f, f.root)
	checkMinions(t, got, wantMinion{"s2", minionLine(2, "explore", "s2", "p/m", "cancelled", "$0.150")})
	checkModels(t, got, "R383", "  p/m: $0.150")
}

// usageUnknown: an unknown cost is "cost unknown", never $0.000, and a sum
// with an unknown part shows its known part, labelled (R383, R377).
func usageUnknown(t *testing.T) {
	f := rollRoot(t, "R383", newRollStore(), &syncBuffer{})
	id := string(f.root.id)
	putAll(t, f.root, spawnOf(t, id, "s2", "explore", "p", "m"), spawnOf(t, id, "s3", "review", "p", "m2"), spawnOf(t, id, "s4", "mixed", "p", "m"),
		spawnOf(t, id, "s5", "plain", "p", "m2"), spawnOf(t, id, "s6", "late", "p", "m"),
		rollOf("explore", "s2", "p", "m", 0.1, false, ""), endOf(t, "s2", "completed"),
		rollOf("review", "s3", "p", "m2", 0, true, ""), endOf(t, "s3", "completed"),
		rollOf("mixed", "s4", "p", "m", 0.05, false, ""), endOf(t, "s4", "completed"),
		rollOf("mixed", "s4", "p", "m", 0, true, ""), endOf(t, "s4", "completed"),
		rollOf("plain", "s5", "p", "m2", 0.02, false, ""), endOf(t, "s5", "completed"),
		rollOf("late", "s6", "p", "m", 0, true, ""), endOf(t, "s6", "completed"))
	got := usageOf(t, f, f.root)
	header(t, "R70,R383", got, "Minions: 6 runs, $0.170, cost partly unknown")
	checkMinions(t, got,
		wantMinion{"s2", minionLine(2, "explore", "s2", "p/m", "completed", "$0.100")},
		wantMinion{"s3", minionLine(2, "review", "s3", "p/m2", "completed", "cost unknown")},
		wantMinion{"s4", minionLine(2, "mixed", "s4", "p/m", "completed", "$0.050, cost partly unknown")},
		wantMinion{"s5", minionLine(2, "plain", "s5", "p/m2", "completed", "$0.020")},
		wantMinion{"s6", minionLine(2, "late", "s6", "p/m", "completed", "cost unknown")})
	checkModels(t, got, "R383", "  p/m: $0.150, cost partly unknown", "  p/m2: $0.020, cost partly unknown")
	g := rollRoot(t, "R383", newRollStore(), &syncBuffer{})
	putAll(t, g.root, spawnOf(t, string(g.root.id), "s3", "review", "p", "m2"), rollOf("review", "s3", "p", "m2", 0, true, ""), endOf(t, "s3", "completed"))
	header(t, "R70,R383", usageOf(t, g, g.root), "Minions: 1 runs, cost unknown")
}

// usageNoEnd: a roll-up whose end was not written (R387 reconciles it at a
// live prompt) has the status unknown (R383).
func usageNoEnd(t *testing.T) {
	f := rollRoot(t, "R383", newRollStore(), &syncBuffer{})
	id := string(f.root.id)
	putAll(t, f.root, spawnOf(t, id, "s2", "explore", "p", "m"), rollOf("explore", "s2", "p", "m", 0.1, false, ""))
	checkMinions(t, usageOf(t, f, f.root), wantMinion{"s2", minionLine(2, "explore", "s2", "p/m", "unknown", "$0.100")})
}

// nestedFile is minion s2's file: its own spend n1 of 0.200, its minion s3's
// roll-up of 0.100 and end, which its parent's roll-up of s2 (0.300) goes up
// to, and a run of s4 that ended after it.
func nestedFile(t *testing.T, st session.Store) {
	t.Helper()
	nestedFileWith(t, st, usageEntry("", "turn", spent(0.2), nil), rollOf("review", "s3", "p", "n", 0.1, false, ""))
}

// nestedFileWith is nestedFile whose own spend entry and minion s3's roll-up
// are as given.
func nestedFileWith(t *testing.T, st session.Store, own, kid session.Entry) {
	t.Helper()
	storeMinion(t, st, "s2",
		withID("n1", own),
		withID("n2", spawnOf(t, "s2", "s3", "review", "p", "n")),
		withID("n3", kid),
		withID("n4", endOf(t, "s3", "completed")),
		withID("n5", rollOf("late", "s4", "p", "m", 0.5, false, "")),
		withID("n6", endOf(t, "s4", "completed")))
}

// rootOfNested is a root whose minion s2 rolled up 0.300 to its entry n4.
func rootOfNested(t *testing.T, logs *syncBuffer) (*minionFixture, *rollStore) {
	t.Helper()
	st := newRollStore()
	f := rollRoot(t, "R384", st, logs)
	nestedFile(t, st)
	putAll(t, f.root, spawnOf(t, string(f.root.id), "s2", "explore", "p", "m"),
		rollOf("explore", "s2", "p", "m", 0.3, false, "n4"), endOf(t, "s2", "completed"))
	return f, st
}

// usageNested: a minion with minions of its own shows its own spend, then its
// minions under it, read from its file, so the lines sum to the total and
// each model's subtotal is exact (R384).
func usageNested(t *testing.T) {
	f, _ := rootOfNested(t, &syncBuffer{})
	got := usageOf(t, f, f.root)
	header(t, "R70,R384", got, "Minions: 1 runs, $0.300")
	checkPlaced(t, "R384,R392", got, "s2", 2, "$0.200")
	checkPlaced(t, "R384", got, "s3", 4, "$0.100")
	checkModels(t, got, "R384,R392", "  p/m: $0.200", "  p/n: $0.100")
}

// usageNestedAfterUpTo: a run of s2's own minions after the entry its
// roll-up went up to is not in the roll-up, so not listed (R384).
func usageNestedAfterUpTo(t *testing.T) {
	f, _ := rootOfNested(t, &syncBuffer{})
	if l := lineOf(usageOf(t, f, f.root), "s4"); l != "" {
		t.Errorf("[R384] a minion run after the roll-up's upTo is listed: %q", l)
	}
}

// usageNestedUnreadable: a minion whose file cannot be read shows its
// roll-up's cost and no minions under it, and a warning (R384).
func usageNestedUnreadable(t *testing.T) {
	logs := &syncBuffer{}
	f, st := rootOfNested(t, logs)
	st.set(nil, "s2")
	got := usageOf(t, f, f.root)
	checkPlaced(t, "R384", got, "s2", 2, "$0.300")
	if lineOf(got, "s3") != "" || !strings.Contains(logs.String(), "s2") {
		t.Errorf("[R384] unreadable s2: block %q, log %q; want no nested line and a warning naming s2", got, logs.String())
	}
}

// usageNestedLive: the same through real runs: a depth-2 minion's cost is
// under its live parent's line, read from its log (R384, W37).
func usageNestedLive(t *testing.T) {
	st := newRollStore()
	f := rollRoot(t, "R384", st, &syncBuffer{})
	f.mu.Lock()
	f.scripts["s2"] = llmtest.NewScript(usageTurn("d1", 3000, 300))
	f.scripts["s3"] = llmtest.NewScript(usageTurn("d2", 1000, 100))
	f.mu.Unlock()
	d1 := f.open(t, "R384", f.root, minionJob("read"), "s2")
	if err := f.a.writeSpawn(t.Context(), f.root, minionJob("read"), d1); err != nil {
		t.Fatalf("[R384] spawn entry: %v", err)
	}
	f.standIn(t, "R384", d1) // its parent's live node in the tree (0089-MADR BR43)
	job := minionJob("read")
	job.Depth = 2
	runMinion(t, "R384", f, d1, job)
	f.prompt(t, "R384", "s2")
	f.a.writeRollUp(t.Context(), f.root, f.a.runRollUp(f.root, d1, "general", false), "completed", 0)
	own1, own2 := ownCost(d1.log.Entries()), ownCost(f.session("s3").log.Entries())
	got := usageOf(t, f, f.root)
	checkPlaced(t, "R384,R392", got, "s2", 2, fmt.Sprintf("$%.3f", own1))
	checkPlaced(t, "R384", got, "s3", 4, fmt.Sprintf("$%.3f", own2))
	checkModels(t, got, "R384,R392", fmt.Sprintf("  %s: $%.3f", refOf(f.a.provOf(d1), "m"), own1+own2))
	st.set(nil, "s2") // a live minion is read from its log, not its file
	if again := usageOf(t, f, f.root); !slices.Equal(again, got) {
		t.Errorf("[R384] with s2's file unreadable the block is %q, want the same as from its log, %q", again, got)
	}
}

// unknownRoot is a root whose minion s2, on model m2 of provider p, rolled up
// an unknown cost to its entry n4 of the file nestedFileWith made.
func unknownRoot(t *testing.T, model string, own, kid session.Entry) (*minionFixture, []string) {
	t.Helper()
	st := newRollStore()
	f := rollRoot(t, "R392", st, &syncBuffer{})
	nestedFileWith(t, st, own, kid)
	putAll(t, f.root, spawnOf(t, string(f.root.id), "s2", "explore", "p", model),
		rollOf("explore", "s2", "p", model, 0, true, "n4"), endOf(t, "s2", "completed"))
	return f, usageOf(t, f, f.root)
}

// usageNestedOwnKnown: an unknown cost of a child stays with the child: its
// parent, on a priced model, keeps its own spend, and the block's cost is the
// lines' sum (R392).
func usageNestedOwnKnown(t *testing.T) {
	_, got := unknownRoot(t, "m", usageEntry("", "turn", spent(0.2), nil), rollOf("review", "s3", "p", "m2", 0, true, ""))
	header(t, "R70,R383,R384,R392", got, "Minions: 1 runs, $0.200, cost partly unknown")
	checkPlaced(t, "R384,R392", got, "s2", 2, "$0.200")
	checkPlaced(t, "R384,R392,R383", got, "s3", 4, "cost unknown")
	checkModels(t, got, "R384,R392,R383", "  p/m: $0.200", "  p/m2: cost unknown")
}

// usageNestedOwnUnpriced: a minion on a model that is not priced has an
// unknown own spend, its priced child's cost known (R392).
func usageNestedOwnUnpriced(t *testing.T) {
	_, got := unknownRoot(t, "m2", usageEntry("", "turn", spent(0.2), nil), rollOf("review", "s3", "p", "n", 0.1, false, ""))
	checkPlaced(t, "R384,R392,R383", got, "s2", 2, "cost unknown")
	checkPlaced(t, "R384,R392", got, "s3", 4, "$0.100")
}

// usageNestedOwnEntriesUnknown: an entry of the minion's own whose cost is
// unknown makes its own spend unknown (R392).
func usageNestedOwnEntriesUnknown(t *testing.T) {
	u := spent(0)
	u.Unknown = jsontext.Value(`{"estimated":true,"costUnknown":true}`)
	_, got := unknownRoot(t, "m", usageEntry("", "turn", u, nil), rollOf("review", "s3", "p", "n", 0.1, false, ""))
	checkPlaced(t, "R384,R392,R383", got, "s2", 2, "cost unknown")
	checkPlaced(t, "R384,R392", got, "s3", 4, "$0.100")
}

// usageNoEndAfterSecondRun: a roll-up with no end after it is `unknown`
// whatever an earlier run's end said (R389).
func usageNoEndAfterSecondRun(t *testing.T) {
	f := rollRoot(t, "R389", newRollStore(), &syncBuffer{})
	id := string(f.root.id)
	putAll(t, f.root, spawnOf(t, id, "s2", "explore", "p", "m"), rollOf("explore", "s2", "p", "m", 0.1, false, ""), endOf(t, "s2", "completed"),
		rollOf("explore", "s2", "p", "m", 0.05, false, ""))
	l := lineOf(usageOf(t, f, f.root), "s2")
	if l == "" || strings.Contains(l, "completed") {
		t.Errorf("[R389] minion s2's second run has no end, its line is %q, want its status not the first run's completed", l)
	}
	if !strings.Contains(l, "unknown") {
		t.Errorf("[R389,R383] minion s2's second run has no end, its line is %q, want its status unknown", l)
	}
}

// usageNestedTwoRuns: a minion with minions of its own, run twice, has each
// run's own spend counted once: the second run's entries are those after the
// first roll-up's mark (R384).
func usageNestedTwoRuns(t *testing.T) {
	st := newRollStore()
	f := rollRoot(t, "R384", st, &syncBuffer{})
	storeMinion(t, st, "s2",
		withID("n1", usageEntry("", "turn", spent(0.1), nil)),
		withID("n2", spawnOf(t, "s2", "s3", "review", "p", "n")),
		withID("n3", rollOf("review", "s3", "p", "n", 0.1, false, "")),
		withID("n4", endOf(t, "s3", "completed")),
		withID("n5", usageEntry("", "turn", spent(0.2), nil)))
	putAll(t, f.root, spawnOf(t, string(f.root.id), "s2", "explore", "p", "m"),
		rollOf("explore", "s2", "p", "m", 0.2, false, "n4"), endOf(t, "s2", "completed"),
		rollOf("explore", "s2", "p", "m", 0.2, false, "n5"), endOf(t, "s2", "completed"))
	got := usageOf(t, f, f.root)
	checkPlaced(t, "R384,R383", got, "s2", 2, "$0.300")
	checkPlaced(t, "R384", got, "s3", 4, "$0.100")
	checkModels(t, got, "R384", "  p/m: $0.300", "  p/n: $0.100")
}

// usageEndWithoutRun: an end whose minion has no roll-up names no run, and
// the minion has no line (R391).
func usageEndWithoutRun(t *testing.T) {
	f := rollRoot(t, "R391", newRollStore(), &syncBuffer{})
	id := string(f.root.id)
	putAll(t, f.root, spawnOf(t, id, "s2", "explore", "p", "m"), endOf(t, "s2", "completed"),
		spawnOf(t, id, "s3", "review", "p", "n"), rollOf("review", "s3", "p", "n", 0.2, false, ""), endOf(t, "s3", "completed"))
	got := usageOf(t, f, f.root)
	if l := lineOf(got, "s3"); l == "" {
		t.Errorf("[R158] minion s3 has no line in the block %q", got)
	}
	if l := lineOf(got, "s2"); l != "" {
		t.Errorf("[R391] minion s2, which has an end and no roll-up, has the line %q", l)
	}
}

// usageModelChange: a later run on another model sums under its own model,
// and the line shows the last run's (R390).
func usageModelChange(t *testing.T) {
	f := rollRoot(t, "R390", newRollStore(), &syncBuffer{})
	id := string(f.root.id)
	putAll(t, f.root, spawnOf(t, id, "s2", "explore", "p", "m"), rollOf("explore", "s2", "p", "m", 0.1, false, ""), endOf(t, "s2", "completed"),
		rollOf("explore", "s2", "p", "n", 0.2, false, ""), endOf(t, "s2", "completed"))
	got := usageOf(t, f, f.root)
	if l := lineOf(got, "s2"); !strings.Contains(l, "  p/n  ") {
		t.Errorf("[R390] minion s2's line %q does not show its last run's model p/n", l)
	}
	checkModels(t, got, "R390", "  p/m: $0.100", "  p/n: $0.200")
}

// usageKidless: a minion with no minions of its own keeps its roll-up as its
// own spend, whatever its file holds (R384).
func usageKidless(t *testing.T) {
	st := newRollStore()
	f := rollRoot(t, "R384", st, &syncBuffer{})
	storeMinion(t, st, "s2", withID("n1", usageEntry("", "turn", spent(0.2), nil)))
	putAll(t, f.root, spawnOf(t, string(f.root.id), "s2", "explore", "p", "m"),
		rollOf("explore", "s2", "p", "m", 0.3, false, "n1"), endOf(t, "s2", "completed"))
	checkPlaced(t, "R384", usageOf(t, f, f.root), "s2", 2, "$0.300")
}

// usageNoSpawn: a minion with a roll-up and no spawn entry is the session's
// own, and follows the minions that have one (R383).
func usageNoSpawn(t *testing.T) {
	f := rollRoot(t, "R383", newRollStore(), &syncBuffer{})
	putAll(t, f.root, spawnOf(t, string(f.root.id), "s3", "review", "p", "n"),
		rollOf("explore", "s2", "p", "m", 0.1, false, ""), endOf(t, "s2", "completed"),
		rollOf("review", "s3", "p", "n", 0.2, false, ""), endOf(t, "s3", "completed"))
	checkMinions(t, usageOf(t, f, f.root),
		wantMinion{"s3", minionLine(2, "review", "s3", "p/n", "completed", "$0.200")},
		wantMinion{"s2", minionLine(2, "explore", "s2", "p/m", "completed", "$0.100")})
}

// usageForkCopies: a fork's copied minion entries are listed under
// "from <original id>:", and are in the total (R385).
func usageForkCopies(t *testing.T) {
	f := rollRoot(t, "R385", newRollStore(), &syncBuffer{})
	id := string(f.root.id)
	putAll(t, f.root, spawnOf(t, "s0", "s2", "explore", "p", "m"), rollOf("explore", "s2", "p", "m", 0.1, false, ""), endOf(t, "s2", "completed"),
		spawnOf(t, id, "s3", "review", "p", "n"), rollOf("review", "s3", "p", "n", 0.2, false, ""), endOf(t, "s3", "completed"))
	got := usageOf(t, f, f.root)
	header(t, "R70,R385", got, "Minions: 2 runs, $0.300")
	if from := slices.Index(got, "  from s0:"); from < 0 || from+1 >= len(got) || lineOf(got[from+1:from+2], "s2") == "" {
		t.Errorf("[R385] the block %q has no %q group holding s2's line", got, "from s0:")
	}
	checkPlaced(t, "R385", got, "s2", 4, "$0.100")
	checkPlaced(t, "R385", got, "s3", 2, "$0.200")
	checkModels(t, got, "R385", "  p/m: $0.100", "  p/n: $0.200")
}

// usageMalformedSpawn: a spawn entry that does not decode, its session
// readable, says nothing of the minion: it is the session's own, as one with
// no spawn entry is (R383).
func usageMalformedSpawn(t *testing.T) {
	f := rollRoot(t, "R383", newRollStore(), &syncBuffer{})
	putAll(t, f.root, session.Entry{Type: session.TypeCustom, CustomType: customMinion, Data: jsontext.Value(`{"session":"s2","parent":5}`)},
		rollOf("explore", "s2", "p", "m", 0.1, false, ""), endOf(t, "s2", "completed"))
	checkPlaced(t, "R383", usageOf(t, f, f.root), "s2", 2, "$0.100")
}

// usageRunning: a minion that has not ended has no line beside those that
// have (R383).
func usageRunning(t *testing.T) {
	f := rollRoot(t, "R383", newRollStore(), &syncBuffer{})
	id := string(f.root.id)
	putAll(t, f.root, spawnOf(t, id, "s2", "explore", "p", "m"), spawnOf(t, id, "s3", "review", "p", "n"),
		rollOf("review", "s3", "p", "n", 0.2, false, ""), endOf(t, "s3", "completed"))
	got := usageOf(t, f, f.root)
	checkMinions(t, got, wantMinion{"s3", minionLine(2, "review", "s3", "p/n", "completed", "$0.200")})
	// A spawn with no end that no link follows, as a restart leaves one, has a
	// line with no cost (R391, R430): the block lists it after the finished
	// lines.
	if l, want := lineOf(got, "s2"), "  explore s2  p/m  interrupted (unreconciled)"; l != want {
		t.Errorf("[R391] the minion s2, left unended by a restart, has the line %q, want %q", l, want)
	}
	if at, s3 := slices.Index(got, "  explore s2  p/m  interrupted (unreconciled)"), slices.Index(got, minionLine(2, "review", "s3", "p/n", "completed", "$0.200")); at < s3 {
		t.Errorf("[R391] the unfinished line (at %d) comes before the finished one (at %d), want it after", at, s3)
	}
}

// usageForkCopiesNested: a copied minion's own minions stand under it
// (R385, R384).
func usageForkCopiesNested(t *testing.T) {
	st := newRollStore()
	f := rollRoot(t, "R385", st, &syncBuffer{})
	nestedFile(t, st)
	putAll(t, f.root, spawnOf(t, "s0", "s2", "explore", "p", "m"),
		rollOf("explore", "s2", "p", "m", 0.3, false, "n4"), endOf(t, "s2", "completed"))
	got := usageOf(t, f, f.root)
	checkPlaced(t, "R385,R384", got, "s2", 4, "$0.200")
	checkPlaced(t, "R385,R384", got, "s3", 6, "$0.100")
}

// usageForkCopiesOnly: a fork that has spawned nothing yet lists its copies,
// two from one original under one group (R385).
func usageForkCopiesOnly(t *testing.T) {
	f := rollRoot(t, "R385", newRollStore(), &syncBuffer{})
	putAll(t, f.root, spawnOf(t, "s0", "s2", "explore", "p", "m"), rollOf("explore", "s2", "p", "m", 0.1, false, ""), endOf(t, "s2", "completed"),
		spawnOf(t, "s0", "s3", "review", "p", "n"), rollOf("review", "s3", "p", "n", 0.2, false, ""), endOf(t, "s3", "completed"))
	got := usageOf(t, f, f.root)
	header(t, "R70,R385", got, "Minions: 2 runs, $0.300")
	from := slices.Index(got, "  from s0:")
	if n := strings.Count(strings.Join(got, "\n"), "from s0:"); n != 1 || from < 0 || from+2 >= len(got) ||
		lineOf(got[from+1:from+2], "s2") == "" || lineOf(got[from+2:from+3], "s3") == "" {
		t.Errorf("[R385] the block %q has %d %q groups, want one holding s2's and s3's lines", got, n, "from s0:")
	}
}
