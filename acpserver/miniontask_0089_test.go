package acpserver

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	acp "github.com/maccavelli/acp-go-sdk2"

	"github.com/maccavelli/gobble-cli/acpext"
	"github.com/maccavelli/gobble-cli/compaction"
	"github.com/maccavelli/gobble-cli/internal/testwait"
	"github.com/maccavelli/gobble-cli/jsonx"
	"github.com/maccavelli/gobble-cli/llm"
	"github.com/maccavelli/gobble-cli/llm/llmtest"
	"github.com/maccavelli/gobble-cli/llm/provider"
	"github.com/maccavelli/gobble-cli/mcpclient/mcptest"
	"github.com/maccavelli/gobble-cli/session"
	"github.com/maccavelli/gobble-cli/session/jsonl"
	"github.com/maccavelli/gobble-cli/subagent"
	"github.com/maccavelli/gobble-cli/tool"
)

// 0089 P3's tests: a minion opened and run directly, with no wire
// (0089-MADR K3, B3, B4, B9, B14, B30, B31, A1, A3, A10, G4, BR14 to BR28).
// Every wait is on an event; a bound of the test's own only turns a defect's
// hang into a FAIL naming its row, and decides no passing run.

// defectBound is how long a test waits for an event that only a defect
// withholds; waitClosed's own bound does the same for a channel.
const defectBound = 20 * time.Second

// panicTool is a read-only tool whose Run panics, once release closes when it
// is set.
type panicTool struct {
	entered, release chan struct{}
	once             sync.Once
}

func (*panicTool) Spec() tool.Spec {
	return tool.Spec{Name: "boom", InputSchema: jsontext.Value(`{"type":"object"}`), Annotations: tool.Annotations{ReadOnlyHint: true}}
}

func (p *panicTool) Run(context.Context, tool.Call, tool.Env) (tool.Result, error) {
	if p.entered != nil {
		p.once.Do(func() { close(p.entered) })
	}
	if p.release != nil {
		<-p.release // deaf to its context, as a stuck tool is
	}
	panic("boom")
}

// boomCall is a model turn that calls the panicking tool.
func boomCall() llmtest.Turn { return llmtest.ToolCall("b1", "boom", `{}`) }

// claimsOfID is minion id's claimed turns and whether a turn is claimed now.
func (f *minionFixture) claimsOfID(id acp.SessionId) (n int, claimed bool) {
	s := f.session(id) // through Agent.sessionFor (0089-MADR BR36)
	if s == nil {
		return -1, false
	}
	f.a.mu.Lock()
	defer f.a.mu.Unlock()
	return s.claims, s.cancel != nil
}

// logEntries is session s's entries.
func logEntries(s *liveSession) []session.Entry { return s.log.Entries() }

// estimatedRoll says roll-up entry e is marked estimated.
func estimatedRoll(e session.Entry) bool {
	return e.Usage != nil && strings.Contains(string(e.Usage.Unknown), `"estimated":true`)
}

// TestMinionRunsBesideParent_0089: a background minion's first model call and
// its parent's next one are in flight together (0089-MADR K3, BR25: a guard
// at the base, held by PLK3).
func TestMinionRunsBesideParent_0089(t *testing.T) {
	b := newBG(t, "K3", Options{}, bgCall("c1"), llmtest.Text("started"), llmtest.Text("done"))
	releaseRoot := b.rootModel().holdCall(2)
	s2 := b.minion("s2", llmtest.Text("found"))
	releaseMinion := s2.holdCall(1)
	done := b.promptAsync(t, "go")
	t.Cleanup(func() { releaseRoot(); releaseMinion() })
	waitClosed(t, "K3", b.rootModel().reached(2), "the parent's next model call never began")
	waitClosed(t, "K3", s2.reached(1), "the minion's first model call never began while its parent's next one was in flight")
	releaseMinion()
	releaseRoot()
	answered(t, "K3", done)
}

// TestNoMinionWire_0089: no ACP connection, pipe or agentproc for a minion
// (0089-MADR K3, DF8, BR25).
func TestNoMinionWire_0089(t *testing.T) {
	t.Run("no_outer_frames", func(t *testing.T) { // a guard: the link's frames never reached the outer connection
		f := minionRoot(t, "K3", Options{}, minionCall("c1", ""), llmtest.Text("ok"))
		f.rootPrompt(t, "K3")
		var inits, news int
		for _, raw := range f.c.Recorder.Frames() {
			var fr wireFrame
			if jsonx.Unmarshal(raw, &fr) != nil {
				continue
			}
			switch fr.Method {
			case "initialize":
				inits++
			case "session/new":
				news++
			}
		}
		if inits != 1 || news != 1 {
			t.Errorf("[K3] the outer connection carried %d initialize and %d session/new, want the root's one each", inits, news)
		}
	})
	t.Run("no_agentproc_import", func(t *testing.T) {
		out, err := exec.CommandContext(t.Context(), "go", "list", "-f", `{{join .Imports "\n"}}`, ".").Output()
		if err != nil {
			t.Fatalf("[DF8] go list: %v", err)
		}
		for imp := range strings.SplitSeq(string(out), "\n") {
			if strings.HasSuffix(imp, "/agentproc") {
				t.Errorf("[DF8] acpserver's non-test files import %s: a minion has no process or pipe", imp)
			}
		}
	})
}

// TestMinionTool_0089: fields that are not built are refused, and an outer
// client's _meta.gobble.minion is an unknown member, ignored (0089-MADR K4,
// A4, BR22).
func TestMinionTool_0089(t *testing.T) {
	t.Run("unbuilt_fields_refused", func(t *testing.T) {
		for _, field := range []string{`,"tasks":true`, `,"isolation":"shared"`, `,"paths":["a/**"]`, `,"schema":{"type":"object"}`} {
			f := minionRoot(t, "K4", Options{}, minionCall("c1", field), llmtest.Text("ok"))
			f.rootPrompt(t, "K4")
			reqs := f.script(string(f.root.id)).Requests()
			if got := lastToolResult(reqs[len(reqs)-1]); !strings.Contains(got, "not built yet") {
				t.Errorf("[K4] a minion call with %s answered %q, want it refused as not built yet", field, got)
			}
			if f.session("s2") != nil {
				t.Errorf("[K4] a minion call with %s opened a minion", field)
			}
		}
	})
	t.Run("outer_minion_meta_ignored", func(t *testing.T) {
		f := startMinions(t, "BR22", Options{}, acp.ClientCapabilities{}, acp.NewSessionRequest{})
		resp, err := f.c.Client.NewSession(t.Context(), acp.NewSessionRequest{Cwd: f.root.cwd, McpServers: []acp.McpServer{}, Meta: map[string]any{
			gobble: map[string]any{"minion": map[string]any{"session": "m1", "root": string(f.root.id), "parent": string(f.root.id),
				"depth": 1, "tools": []string{"read"}}}}})
		if err != nil {
			t.Fatalf("[BR22] an outer session/new with _meta.gobble.minion: %v, want an ordinary session", err)
		}
		s := f.session(resp.SessionId)
		hidden := f.hidden(resp.SessionId) // not in Agent.sessions, found by sessionFor (BR36)
		if s == nil || s.minion != nil || hidden || resp.SessionId == "m1" {
			t.Fatalf("[BR22] the session %s: live %v, minion %v, hidden %v; want an ordinary session with its own id",
				resp.SessionId, s != nil, s != nil && s.minion != nil, hidden)
		}
		if h, _, _, err := f.a.store.Read(t.Context(), session.ID(resp.SessionId)); err == nil && h.Minion() {
			t.Error("[BR22] the session's header is marked a minion's")
		}
		if got := listIDs(t, "BR22", f.c); !slices.Contains(got, resp.SessionId) {
			t.Errorf("[BR22] session/list gives %q, want the ordinary session %s listed", got, resp.SessionId)
		}
	})
}

// TestMinionSpawn_0089: the background start text names the minion's id, and
// a call whose context has ended is refused with nothing written (0089-MADR
// A1, A10).
func TestMinionSpawn_0089(t *testing.T) {
	t.Run("background_start_text", func(t *testing.T) {
		b := newBG(t, "A1", Options{}, bgCall("c1"), llmtest.Text("started"), llmtest.Text("done"))
		answered(t, "A1", b.promptAsync(t, "go"))
		if got := lastToolResult(b.request(t, "A1", string(b.root.id), 2)); !strings.Contains(got, "s2") {
			t.Errorf("[A1] the background start text %q does not name the minion s2", got)
		}
	})
	t.Run("ctx_done_refused", func(t *testing.T) {
		for _, background := range []bool{false, true} {
			f := startMinions(t, "A10", Options{}, acp.ClientCapabilities{}, acp.NewSessionRequest{})
			f.open(t, "A10", f.root, minionJob("read"), "m0") // the root's holder exists
			before := len(logEntries(f.root))
			ctx, cancel := context.WithCancel(t.Context())
			cancel()
			job := bgJob()
			job.Background = background
			if run, err := (&minionTask{a: f.a, parent: f.root}).Start(ctx, job, nil); err == nil {
				t.Errorf("[A10] background %v: a start with an ended context gave run %s, want it refused", background, run.Session())
			}
			if after := len(logEntries(f.root)); after != before || f.root.inbox.Outstanding() != 0 {
				t.Errorf("[A10] background %v: a refused start wrote %d entries and left %d outstanding, want none", background,
					after-before, f.root.inbox.Outstanding())
			}
		}
	})
	t.Run("spawn_append_fails", spawnAppendFails)
	t.Run("commit_before_go", func(t *testing.T) {
		t.Run("drop_at_before_commit", spawnDropAtBeforeCommit)
		t.Run("drop_after_commit_noop", spawnDropAfterCommitNoop)
	})
	t.Run("sealed_parent_refused", spawnSealedParentRefused)
}

// spawnSealedParentRefused: a depth-1 parent whose log is sealed, as its own
// close seals it (L16), its node still live (a stand-in, BR56): a depth-2
// start under it is refused with A7's text before admission, nothing written
// to the parent's file, no node in the tree and no session opened (0089-MADR
// A13).
func spawnSealedParentRefused(t *testing.T) {
	f := minionRoot(t, "A13", Options{})
	m1 := f.open(t, "A13", f.root, minionJob("read"), "m1")
	f.standIn(t, "A13", m1)
	m1.sealed.Store(true)
	before := len(m1.log.Entries())
	job := minionJob("read")
	job.Depth = 2
	next := f.a.newID() // the counter's id before the start's
	_, err := (&minionTask{a: f.a, parent: m1}).Start(t.Context(), job, nil)
	if err == nil || err.Error() != "The session is closing; no minion can start." {
		t.Errorf("[A13] a start under the sealed parent gave %v, want A7's refusal", err)
	}
	if got := len(m1.log.Entries()); got != before {
		t.Errorf("[A13] %d entries written to the sealed parent's file, want none", got-before)
	}
	if held := heldIDs(f.root, f.a.newID()); len(held) != 0 {
		t.Errorf("[A13] the tree holds %v after the refused start, want no node of it (after %s)", held, next)
	}
}

// slotFree says root's level 1, of one slot, has it free: a probe admitted
// there takes the slot at once (Admitted, not Queued), and is dropped.
func slotFree(t *testing.T, row string, root *liveSession) bool {
	t.Helper()
	g, err := root.runs.Admit(subagent.Admission{ID: "probe", Depth: 1})
	if err != nil {
		t.Errorf("[%s] a probe admission: %v", row, err)
		return false
	}
	defer g.Drop()
	n, _ := root.runs.Lookup("probe")
	return n.State == subagent.Admitted
}

// spawnAppendFails: the spawn entry's append fails: the guard is dropped, so
// the place is given back and the node removed; the call fails with the
// append's error, and no session opens (0089-MADR A9).
func spawnAppendFails(t *testing.T) {
	for _, background := range []bool{false, true} {
		st := newRollStore()
		// The limit is set before the root opens, so the tree made at its open
		// has one slot at level 1 and slotFree can fail (0089-PLAN P5b, "P5b
		// restores two failing checks" (2), as BR61a's amendment passes hooks).
		f := minionRoot(t, "A9", Options{ModelInfo: pricedInfo, Store: st, Logger: slog.New(slog.NewTextHandler(&syncBuffer{}, nil)),
			Subagents: SubagentLimits{MaxConcurrent: 1}})
		f.open(t, "A9", f.root, minionJob("read"), "m0") // the root's holder; its tree, of one slot, was made at its open
		st.set(func(e session.Entry) bool {
			return e.CustomType == customMinion && strings.Contains(string(e.Data), `"call"`)
		}, "")
		job := minionJob("read")
		job.Background = background
		next := f.a.newID() // the counter's id before the start's
		_, err := (&minionTask{a: f.a, parent: f.root}).Start(t.Context(), job, nil)
		st.set(nil, "")
		if err == nil || !strings.Contains(err.Error(), "append refused") {
			t.Errorf("[A9] background %v: start = %v, want the append's error", background, err)
		}
		if held := heldIDs(f.root, f.a.newID()); len(held) != 0 {
			t.Errorf("[A9] background %v: the tree holds %v after the failed spawn, want no node (after %s)", background, held, next)
		}
		if !slotFree(t, "A9", f.root) {
			t.Errorf("[A9] background %v: the failed spawn's place was not given back", background)
		}
	}
}

// dropOf drops run id's guard, held by its binding until the commit, as a
// test hook does (0089-MADR BR35).
func dropOf(f *minionFixture, id string) {
	r := f.rootConn().runOf(acp.SessionId(id))
	r.mu.Lock()
	g := r.guard
	r.mu.Unlock()
	g.Drop()
}

// spawnDropAtBeforeCommit: the spawn's guard dropped at hook BeforeCommit:
// Commit returns nil, no run goroutine starts, the place is given back and
// the node removed, and Start fails (0089-MADR A17, BR35).
func spawnDropAtBeforeCommit(t *testing.T) {
	// The hooks are passed before the root opens, whose tree takes them then
	// (0089-MADR BR61a's 2026-12-23 amendment); f is set before the start.
	var f *minionFixture
	f = minionRoot(t, "A17", Options{Subagents: SubagentLimits{MaxConcurrent: 1},
		treeHooks: &subagent.Hooks{BeforeCommit: func(id string) { dropOf(f, id) }}})
	run, err := (&minionTask{a: f.a, parent: f.root}).Start(t.Context(), minionJob("read"), nil)
	if err == nil {
		waitClosed(t, "A17", run.Done(), "the run started after its drop never ended")
		t.Fatalf("[A17] Start after a drop at BeforeCommit gave run %s, want it to fail with no run", run.Session())
	}
	if held := heldIDs(f.root, f.a.newID()); len(held) != 0 {
		t.Errorf("[A17] the tree holds %v after the drop, want no node", held)
	}
	if !slotFree(t, "A17", f.root) {
		t.Error("[A17] the dropped start's place was not given back")
	}
	for id, sc := range f.scripts {
		if id != string(f.root.id) && len(sc.Requests()) > 0 {
			t.Errorf("[A17] minion %s made a model call after its drop", id)
		}
	}
}

// spawnDropAfterCommitNoop: at hook AfterCommit the node is committed and a
// Drop does nothing: its node still held, so its place too; the owner then
// ends it once (0089-MADR A17, BR35).
func spawnDropAfterCommitNoop(t *testing.T) {
	// The hooks are passed before the root opens (0089-MADR BR61a's
	// 2026-12-23 amendment); f is set before the start.
	var f *minionFixture
	var held bool
	f = minionRoot(t, "A17", Options{Subagents: SubagentLimits{MaxConcurrent: 1}, treeHooks: &subagent.Hooks{AfterCommit: func(id string) {
		dropOf(f, id)
		_, held = f.root.runs.Lookup(id)
	}}})
	run, err := (&minionTask{a: f.a, parent: f.root}).Start(t.Context(), minionJob("read"), nil)
	if err != nil {
		t.Fatalf("[A17] start: %v", err)
	}
	if !held {
		t.Error("[A17] a Drop after Commit removed the node, want it to do nothing")
	}
	waitClosed(t, "A17", run.Done(), "the committed run never ended")
	if o := run.Outcome(); o.Status != "completed" {
		t.Errorf("[A17] the committed run's outcome %+v, want completed", o)
	}
	if ends := customs[minionEnd](f.root.log.Entries(), customMinionEnd); len(ends) != 1 {
		t.Errorf("[A17] %d end(s) of the committed run, want one", len(ends))
	}
}

// TestMinionPool_0089: a call past the level's running and waiting places is
// refused with nothing written and no inbox ticket (0089-MADR A3, H11, BR25).
func TestMinionPool_0089(t *testing.T) {
	t.Run("queue_full_refused", func(t *testing.T) {
		b := newBG(t, "A3", Options{Subagents: SubagentLimits{MaxConcurrent: 1}}, llmtest.Text("ok"))
		s2 := b.minion("s2", llmtest.Text("found"))
		release := s2.holdCall(1)
		t.Cleanup(release)
		r := &minionTask{a: b.a, parent: b.root}
		for range 2 { // one running, one waiting
			if _, err := r.Start(t.Context(), bgJob(), nil); err != nil {
				t.Fatalf("[A3] start: %v", err)
			}
		}
		spawns, outstanding := len(customs[minionSpawn](b.root.log.Entries(), customMinion)), b.root.inbox.Outstanding()
		if _, err := r.Start(t.Context(), bgJob(), nil); err == nil || !strings.Contains(err.Error(), "Minion limit reached") {
			t.Errorf("[A3] a start past the queue gave %v, want R140's refusal", err)
		}
		if n := len(customs[minionSpawn](b.root.log.Entries(), customMinion)); n != spawns {
			t.Errorf("[A3] the refused start wrote a spawn entry: %d, want %d", n, spawns)
		}
		if n := b.root.inbox.Outstanding(); n != outstanding {
			t.Errorf("[A3] the refused start took an inbox ticket: %d outstanding, want %d", n, outstanding)
		}
		// The wired leg's "no node", moved here from P3 (0089-MADR BR25, BR47):
		// of every id the Agent's counter gave, the tree holds the running and
		// the waiting run's nodes only, none for the refused start's id.
		if held := heldIDs(b.root, b.a.newID()); len(held) != 2 {
			t.Errorf("[A3] the tree holds %v after the refusal, want the two admitted runs' nodes only", held)
		}
	})
	t.Run("slot_held_until_end", poolSlotHeldUntilEnd)
}

// poolSlotHeldUntilEnd: on a level of one slot, s2's slot is held at its
// Ending's entry (the hook beforeMinionEnd, after its node's move into Ending)
// and after its end entries are written (the hook afterEndWritten), and is
// free once its node has ended (0089-MADR B20, BR34; PLB20).
func poolSlotHeldUntilEnd(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := newBG(t, "B20", Options{Subagents: SubagentLimits{MaxConcurrent: 1}})
		var atEnding, atWritten atomic.Int32 // 1: free; 2: held
		read := func(v *atomic.Int32) {
			if slotFree(t, "B20", b.root) {
				v.Store(1)
				return
			}
			v.Store(2)
		}
		b.a.beforeMinionEnd = func(r *minionRun) {
			if r.id == "s2" {
				read(&atEnding)
			}
		}
		b.a.afterEndWritten = func(r *minionRun) {
			if r.id == "s2" {
				read(&atWritten)
			}
		}
		b.minion("s2", llmtest.Text("found"))
		run := b.startRun(t, b.root, 1)
		endedOnce(t, "B20", b, run, "completed")
		if atEnding.Load() != 2 {
			t.Errorf("[B20] s2's slot was free (%d) at its Ending's entry, want held until its end entries are written", atEnding.Load())
		}
		if atWritten.Load() != 2 {
			t.Errorf("[B20] s2's slot was free (%d) once its end entries were written, want held until its node's End", atWritten.Load())
		}
		if !slotFree(t, "B20", b.root) {
			t.Error("[B20] s2's slot is still taken after its node ended")
		}
	})
}

// heldIDs are the ids "s1" up to next, the counter's next id, that root's
// tree holds a node for, each read by Tree.Lookup (0089-MADR BR33).
func heldIDs(root *liveSession, next string) []string {
	n, err := strconv.Atoi(strings.TrimPrefix(next, "s"))
	if err != nil {
		return []string{"bad counter id " + next}
	}
	var out []string
	for i := 1; i <= n; i++ {
		id := "s" + strconv.Itoa(i)
		if _, ok := root.runs.Lookup(id); ok {
			out = append(out, id)
		}
	}
	return out
}

// TestMinionRun_0089 holds the run goroutine's rows that P3 builds or keeps.
func TestMinionRun_0089(t *testing.T) {
	t.Run("opened_entry", runOpenedEntry)
	t.Run("open_fails", func(t *testing.T) {
		t.Run("background", runOpenFails)
		t.Run("foreground", runOpenFailsForeground)
	})
	t.Run("max_calls_limited", runMaxCallsLimited)
	t.Run("panic_recovered", func(t *testing.T) {
		t.Run("foreground_turn", runPanicForeground)
		t.Run("background_turn", runPanicBackground)
		t.Run("foreground_turn_after_cancel", runPanicAfterCancel)
	})
	t.Run("end_write_panics", func(t *testing.T) {
		t.Run("foreground_normal", runEndPanicForeground)
		t.Run("foreground_recover", runEndPanicRecover)
		t.Run("background", runEndPanicBackground)
		t.Run("foreground_reentered", runEndPanicReentered)
		t.Run("background_opened", runEndPanicOpened)
		t.Run("usage_update_after_end", runEndPanicUsageUpdate)
	})
	t.Run("panic_per_step", func(t *testing.T) {
		t.Run("after_opened", runPanicAfterOpened)
		t.Run("claimed_before_panic", runPanicClaimedFirst)
		t.Run("after_end", runPanicAfterEnd)
		t.Run("at_ending_entry_with_live_child", runPanicAtEndingWithChild) // P6 (MR15): it needs depth 2
	})
	t.Run("claims_its_turn", func(t *testing.T) {
		t.Run("outer_cancel_reaches_turn", runOuterCancelReachesTurn)
		t.Run("second_turn_refused", runSecondTurnRefused)
	})
	t.Run("claim_released_at_turn_end", runClaimReleasedAtTurnEnd)
	t.Run("cancel_before_claim", runCancelBeforeClaim)
	t.Run("closed_before_claim", runClosedBeforeClaim)
	t.Run("open_steps", runOpenSteps)
	t.Run("failed_line_names_reason", runFailedLineNamesReason)
	t.Run("own_log_sealed", runOwnLogSealed)
	t.Run("own_close_ends_discovery_and_title", runOwnCloseEndsDiscovery)
	t.Run("own_close_keeps_readable", runOwnCloseKeepsReadable)
	// P5c pass 3b2 (0089-MADR B5, B12, B13, B17 to B19, B21, B23, B28, B29,
	// T12, BR112).
	t.Run("cancel_while_opening", runCancelWhileOpening)
	t.Run("cancel_cancelled", runCancelCancelled)
	t.Run("close_interrupted", runCloseInterrupted)
	t.Run("sealed_parent_refused", runSealedParentRefused)
	t.Run("end_append_fails", runEndAppendFails)
	t.Run("report_append_fails", runReportAppendFails)
	t.Run("turn_cancel_then_close_interrupted", runTurnCancelThenClose(false))
	t.Run("turn_cancel_ending_then_close_cancelled", runTurnCancelThenClose(true))
	t.Run("turn_cancel_remove_then_ending_interrupted", runTurnCancelRemoveThenEnding)
	t.Run("stalled_stream_cancelled", runStalledStreamCancelled)
	t.Run("cancel_before_open", runCancelBeforeOpen)
	t.Run("cancel_after_file", runCancelAfterFile)
	// P5c pass 5b (0089-MADR BR117).
	t.Run("bound_returned_then_close_cancelled", runBoundReturnedThenClose)
	// P5d (0089-MADR BR125, BR127).
	t.Run("bound_returned_then_panic_cancelled", runBoundReturnedThenPanic)
	t.Run("panic_in_background_tail", runPanicInBackgroundTail)
	// P5d pass 3 (0089-MADR BR127's 2026-12-26 note).
	t.Run("panic_in_report_text", runPanicInReportText)
}

// reportPanicValue is the value the job's report text panics with in BR127's
// report leg: words with no space, so a log line carries it unquoted.
const reportPanicValue = "br127-report-panics"

// runPanicInReportText is BR127's second leg: a background run whose job's
// report text (subagent.Job.Report) panics on every call, in its deferred
// tail before its end's writes are entered. The tail's guard recovers it on
// the path whose end's writes had not run: the run ends failed "internal
// error" through B30's writes, one report, one roll-up and one end, each
// failed; its inbox report carries status "failed", never an empty status;
// the job's text is not asked again; and the panic is logged once with its
// stack (0089-MADR BR127, B14, B30).
func runPanicInReportText(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		logs := &syncBuffer{}
		b := newBG(t, "BR127", Options{Logger: slog.New(slog.NewTextHandler(logs, nil))}, llmtest.Text("ok"))
		var asked atomic.Int32
		job := bgJob()
		job.ParentCall = ""
		job.Request.Description = "look"
		job.Report = func(subagent.Outcome) string {
			asked.Add(1)
			panic(reportPanicValue)
		}
		started, err := (&minionTask{a: b.a, parent: b.root}).Start(t.Context(), job, nil)
		if err != nil {
			t.Fatalf("[BR127] start: %v", err)
		}
		run := started.(*minionRun)
		<-run.Done()
		nodeEnded(t, "BR127", b.root, "s2")
		synctest.Wait() // the rest of s2's tail
		if o := run.Outcome(); o.Status != statusFailed || !errors.Is(o.Err, errInternal) {
			t.Errorf("[BR127,B14] the run's outcome is %q (%v), want failed, internal error", o.Status, o.Err)
		}
		if n, status := b.endsOf("s2"); n != 1 || status != string(statusFailed) {
			t.Errorf("[BR127,B30] the root's file holds %d end(s) of s2, the last %q; want one, failed, through B30's writes", n, status)
		}
		if got := reportStatuses(b.root.log.Entries(), "s2"); !slices.Equal(got, []string{string(statusFailed)}) {
			t.Errorf("[BR127,B30] the root's file holds the report(s) %q of s2, want one, failed", got)
		}
		if _, _, rolls := b.countsOf("s2"); rolls != 1 {
			t.Errorf("[BR127,B30] the root's file holds %d roll-up(s) of s2, want one", rolls)
		}
		var texts []string
		for _, m := range b.root.inbox.Take() {
			for _, c := range m.Content {
				texts = append(texts, c.Text)
			}
		}
		want := fmt.Sprintf("<minion_report session=%q status=%q>", "s2", statusFailed)
		if len(texts) != 1 || !strings.HasPrefix(texts[0], want) {
			t.Errorf("[BR127] the root's inbox holds the report(s) %q, want one opening %q", texts, want)
		}
		if n := asked.Load(); n != 1 {
			t.Errorf("[BR127] the job's report text was asked %d time(s), want once: the guard's path gives the plain report", n)
		}
		loggedOnce(t, logs, "panic="+reportPanicValue)
	})
}

// tailPanicValue is the value BR127's tail panics with: words with no space,
// so a log line carries it unquoted.
const tailPanicValue = "br127-tail-panics"

// runBoundReturnedThenPanic is BR125's leg: a foreground s2 whose tool is deaf
// to its context and panics once let go; the root's session/cancel; s2's call
// returns cancelled at the cancel's bound, closeWait; the tool let go, s2's
// turn then panics on its turn goroutine. The run keeps what its call
// returned: one end, cancelled; the panic logged once with its stack, there
// (0089-MADR BR125, B14, BR18, BR117). In a testing/synctest bubble: the
// bound is on the fake clock.
func runBoundReturnedThenPanic(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		setCloseWait(t, time.Hour)
		logs := &syncBuffer{}
		p := &panicTool{entered: make(chan struct{}), release: make(chan struct{})}
		var once sync.Once
		let := func() { once.Do(func() { close(p.release) }) }
		t.Cleanup(let)
		f := minionRoot(t, "BR125", Options{Tools: append(minionTestTools(), p), Logger: slog.New(slog.NewTextHandler(logs, nil))})
		f.mu.Lock()
		f.scripts["s2"] = llmtest.NewScript(boomCall(), llmtest.Text("never"))
		f.mu.Unlock()
		run := spawnMinion(t, "BR125", f, f.root, minionJob("boom"))
		<-p.entered
		cancelRootOf(t, f, "BR125")
		<-run.Done()
		if o := run.Outcome(); o.Status != statusCancelled {
			t.Fatalf("[BR125,T5] the call returned %q at the cancel's bound, want cancelled", o.Status)
		}
		let() // the tool panics now, on the turn goroutine
		nodeEnded(t, "BR125", f.root, "s2")
		synctest.Wait() // the rest of s2's tail
		got := endStatuses(f.root.log.Entries(), "s2")
		if len(got) != 1 || got[0] != string(statusCancelled) {
			t.Errorf("[BR125,B14] the root's file holds the end(s) %q of s2; want one, cancelled: what the call returned at the bound", got)
		}
		loggedOnce(t, logs, "panic=boom")
	})
}

// runPanicInBackgroundTail is BR127's leg: the test hook afterEndWritten
// panics on a background run, in its deferred tail past the top-level
// recover, once its end's writes have landed. The tail's own guard recovers
// it: the test process lives, the run's node ends, its end is the one it
// wrote, and the panic is logged once with its stack (0089-MADR BR127, B14).
// Without the guard the panic ends the test binary.
func runPanicInBackgroundTail(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		logs := &syncBuffer{}
		b := newBG(t, "BR127", Options{Logger: slog.New(slog.NewTextHandler(logs, nil))}, llmtest.Text("ok"))
		b.a.afterEndWritten = func(r *minionRun) { // set before the run starts
			if r.id == "s2" {
				panic(tailPanicValue)
			}
		}
		run := b.startRun(t, b.root, 1)
		<-run.Done()
		nodeEnded(t, "BR127", b.root, "s2")
		synctest.Wait() // the rest of s2's tail
		if n, status := b.endsOf("s2"); n != 1 || status != "completed" {
			t.Errorf("[BR127,B30] the root's file holds %d end(s) of s2, the last %q; want its one, completed, as written", n, status)
		}
		loggedOnce(t, logs, "panic="+tailPanicValue)
	})
}

// runBoundReturnedThenClose is BR117's leg: a foreground s2 whose hold tool is
// deaf; the root's cancel; s2's call returns cancelled at the cancel's bound;
// the root's session/close while s2's turn is still held; the turn let go. The
// run's end is what its call returned at the bound, cancelled, one end: the
// later close's CauseClose and mark do not rewrite it (0089-MADR BR117, T5).
func runBoundReturnedThenClose(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		setCloseWait(t, time.Hour)
		setExitWait(t, time.Hour)
		b := newBG(t, "BR117", Options{}, fgTurns()...)
		b.hold.deaf = true
		let := b.letTool(t)
		done, run := b.waitingInCall(t, "BR117", nil)
		b.cancelRoot(t, "BR117")
		<-run.Done()
		if o := run.Outcome(); o.Status != statusCancelled {
			t.Fatalf("[BR117,T5] the call returned %q at the cancel's bound, want cancelled", o.Status)
		}
		closing := b.closeAsync(t)
		synctest.Wait()
		let()
		closeReturns(t, "BR117", closing, "it never answered once s2 was let go")
		<-done
		synctest.Wait()
		if n, status := b.endsOf("s2"); n != 1 || status != string(statusCancelled) {
			t.Errorf("[BR117,T5] the root's file holds %d end(s) of s2, the last %s; want cancelled, one: what the call returned at the cancel's bound", n, status)
		}
	})
}

// nodeEnded waits until minion id's node has left root's tree: its own close
// has run, which comes after its Done and before its Tree.End (0089-MADR
// BR55).
func nodeEnded(t *testing.T, row string, root *liveSession, id string) {
	t.Helper()
	if !eventually(t, func() bool { _, live := root.runs.Lookup(id); return !live }) {
		t.Fatalf("[%s] %s's node never ended", row, id)
	}
}

// runOwnLogSealed: a background minion that ends by itself is sealed and its
// log closed by its own close at its Ending, after its writes into its
// parent's file; a later append to it is refused (0089-MADR L16).
func runOwnLogSealed(t *testing.T) {
	st := newRollStore()
	b := newBG(t, "L16", Options{Store: st}, llmtest.Text("ok"))
	run := b.startRun(t, b.root, 1)
	waitRun(t, "L16", run)
	nodeEnded(t, "L16", b.root, "s2")
	if n, _ := b.endsOf("s2"); n != 1 {
		t.Fatalf("[L16] the root's file holds %d end(s) of s2, want its one, written before its own close", n)
	}
	b.a.mu.Lock()
	ms := b.root.minions["s2"]
	b.a.mu.Unlock()
	if ms == nil {
		t.Fatal("[L16] the ended minion s2 is not in its root's set")
	}
	if !ms.sealed.Load() {
		t.Error("[L16] the ended minion s2's session is not sealed: its own close never ran")
	}
	if l, ok := ms.log.(*rollLog); !ok || !l.closed.Load() {
		t.Errorf("[L16] the ended minion s2's log (%T) is not closed by its own close", ms.log)
	}
	e, err := customEntry(customMinionOpened, minionOpened{Session: "late", Parent: "s2"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ms.appendEntry(t.Context(), time.Now(), e); err == nil {
		t.Error("[L16] an append to the ended minion's log succeeded, want it refused by its seal")
	}
}

// runOwnCloseEndsDiscovery: a minion's own close at its run's end ends its
// discovery and its title and keeps its root's MCP servers: the root's echo
// after the minion's end is answered (0089-MADR L23).
func runOwnCloseEndsDiscovery(t *testing.T) {
	url, _ := mcptest.CountingHTTPServer(t)
	f := minionRoot(t, "L23", Options{MCP: MCPOptions{Config: writeMCP(t, fileServer{name: "web", URL: url})}},
		minionCall("c1", ""), llmtest.Text("ok"),
		llmtest.ToolCall("e2", "mcp__web__echo", `{"text":"from the root"}`), llmtest.Text("done"))
	f.mu.Lock()
	f.scripts["s2"] = llmtest.NewScript(llmtest.ToolCall("e1", "mcp__web__echo", `{"text":"from the minion"}`), llmtest.Text("echoed"))
	f.mu.Unlock()
	f.rootPrompt(t, "L23") // the foreground minion s2 runs and ends, its own close before the call returns
	ms := f.session("s2")
	if ms == nil {
		t.Fatal("[L23] the ended minion s2 is not reachable")
	}
	f.a.mu.Lock()
	ended, titleDone := ms.disc.ended, ms.titleDone
	f.a.mu.Unlock()
	if !ended {
		t.Error("[L23] the ended minion's discovery is still running: its own close did not end it")
	}
	if titleDone != nil && !chanClosed(titleDone) {
		t.Error("[L23] the ended minion's title job is still running: its own close did not end it")
	}
	if !ms.sealed.Load() {
		t.Error("[L23] the ended minion's session is not sealed")
	}
	f.rootPrompt(t, "L23")
	reqs := f.script(string(f.root.id)).Requests()
	if got := lastText(reqs[len(reqs)-1]); got != "from the root" {
		t.Errorf("[L23] after its minion's own close, the root's echo answered %q, want its text: the root's MCP server was stopped", got)
	}
}

// runOwnCloseKeepsReadable: a background minion that ends by itself stays in
// its root's set, readable: Store.Open of its id succeeds (its writer lock
// released); _gobble/get_state and _gobble/clone of its id are served and
// leave its file's bytes unchanged; after its root's session/close,
// _gobble/get_state of its id is refused "unknown session" (0089-MADR BR55).
func runOwnCloseKeepsReadable(t *testing.T) {
	files := jsonl.New(t.TempDir(), jsonl.Options{})
	b := newBG(t, "BR55", Options{Store: files}, llmtest.Text("ok"))
	run := b.startRun(t, b.root, 1)
	waitRun(t, "BR55", run)
	nodeEnded(t, "BR55", b.root, "s2")
	l, err := files.Open(t.Context(), "s2")
	if err != nil {
		t.Fatalf("[BR55] Store.Open of the ended minion s2: %v, want its writer lock released", err)
	}
	_ = l.Close()
	path := files.PathOf("s2")
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("[BR55] the minion's file: %v", err)
	}
	for _, method := range []string{acpext.MethodGetState, acpext.MethodClone} {
		if _, err := b.c.Client.CallExtension(t.Context(), method, extParams(method, "s2")); err != nil {
			t.Errorf("[BR55] %s of the ended minion s2: %v, want it served", method, err)
		}
	}
	if after, err := os.ReadFile(path); err != nil || !bytes.Equal(after, before) {
		t.Errorf("[BR55] the ended minion's file changed under its reads (%v): %d bytes before, %d after", err, len(before), len(after))
	}
	b.closeRoot(t, "BR55")
	setCleared(t, "BR55,BR61a", b.a, b.root)
	_, err = b.c.Client.CallExtension(t.Context(), acpext.MethodGetState, extParams(acpext.MethodGetState, "s2"))
	if code, reason := rpcRefusal(t, "BR55", err); code != -32602 || !strings.Contains(reason, "unknown session") {
		t.Errorf("[BR55] _gobble/get_state of s2 after its root's close: %d %q, want -32602 unknown session", code, reason)
	}
}

// setCleared checks, under Agent.mu, that the closed root's set of minion
// sessions and its minionConn are gone: the session leaves the set at its
// root's close (0089-MADR BR55, BR61a, BR74).
func setCleared(t *testing.T, tag string, a *Agent, root *liveSession) {
	t.Helper()
	a.mu.Lock()
	n, conn := len(root.minions), root.minionConn
	a.mu.Unlock()
	if n != 0 {
		t.Errorf("[%s] after the root's close its set holds %d minion session(s), want none", tag, n)
	}
	if conn != nil {
		t.Errorf("[%s] after the root's close its minionConn is still set, want nil", tag)
	}
}

// runOpenedEntry: a background run's opened mark follows its session's open
// (B3).
func runOpenedEntry(t *testing.T) {
	st := newRollStore()
	b := newBG(t, "B3", Options{Store: st})
	var openedFirst atomic.Bool
	st.mu.Lock()
	st.before = func(e session.Entry) {
		if e.CustomType == customMinionOpened && b.session("s2") == nil {
			openedFirst.Store(true)
		}
	}
	st.mu.Unlock()
	run := b.startRun(t, b.root, 1)
	waitClosed(t, "B3", run.Done(), "the run never ended")
	if n := len(customs[minionOpened](b.root.log.Entries(), customMinionOpened)); n != 1 || openedFirst.Load() {
		t.Errorf("[B3] %d opened mark(s), written before the session opened %v; want one, after", n, openedFirst.Load())
	}
}

// runOpenFails: a background run whose open fails writes its spawn first,
// ends failed with its report, and closes done, so a close returns at once
// (B4, E7, DF2, BR19).
func runOpenFails(t *testing.T) {
	setCloseWait(t, time.Hour) // a close that waited for this run would hang, not pass
	b := newBG(t, "B4", Options{ModelInfo: pricedInfo})
	job := bgJob()
	job.Model.Ref.Provider = "q" // R327: this run cannot build it
	run, err := (&minionTask{a: b.a, parent: b.root}).Start(t.Context(), job, nil)
	if err != nil {
		t.Fatalf("[B4] start: %v", err)
	}
	waitClosed(t, "B4", run.Done(), "done was never closed after the open failed")
	if o := run.Outcome(); o.Status != statusFailed || o.Err == nil {
		t.Errorf("[B4] the outcome %+v, want failed with the open's error", o)
	}
	entries := b.root.log.Entries()
	spawnAt, endAt := -1, -1
	for i, e := range entries {
		var sp minionSpawn
		var end minionEnd
		switch {
		case e.CustomType == customMinion && jsonx.Unmarshal(e.Data, &sp) == nil && sp.Session == "s2":
			spawnAt = i
		case e.CustomType == customMinionEnd && jsonx.Unmarshal(e.Data, &end) == nil && end.Session == "s2":
			endAt = i
		}
	}
	if spawnAt < 0 || endAt < spawnAt {
		t.Errorf("[E7] the spawn entry at %d, the end at %d; want the spawn first", spawnAt, endAt)
	}
	if ends, reports, rolls := b.countsOf("s2"); ends != 1 || reports != 1 || rolls != 1 || b.ends()["s2"] != "failed" {
		t.Errorf("[B4] %d end(s) %v, %d report(s), %d roll-up(s); want one failed end, one report, one roll-up", ends, b.ends(), reports, rolls)
	}
	b.closeRoot(t, "DF2") // returns at once: the run is done
}

// runOpenFailsForeground: a foreground run whose open fails writes its spawn
// first, under the guard, ends failed with the open's error in its outcome
// and its report, and closes done, so a close returns at once (B4, E7, DF2's
// foreground half, BR19, BR32).
func runOpenFailsForeground(t *testing.T) {
	setCloseWait(t, time.Hour) // a close that waited for this run would hang, not pass
	b := newBG(t, "B4", Options{ModelInfo: pricedInfo})
	job := minionJob("read")
	job.Model.Ref.Provider = "q" // R327: this run cannot build it
	run, err := (&minionTask{a: b.a, parent: b.root}).Start(t.Context(), job, nil)
	if err != nil {
		t.Fatalf("[B4] start: %v, want a run that ends failed (BR32)", err)
	}
	waitClosed(t, "B4", run.Done(), "done was never closed after the open failed")
	o := run.Outcome()
	if o.Status != statusFailed || o.Err == nil {
		t.Errorf("[B4] the outcome %+v, want failed with the open's error", o)
	}
	if report := subagent.Report(o, job.Spec.Name, "q/m", false); o.Err == nil || !strings.Contains(report, o.Err.Error()) {
		t.Errorf("[B4] the report %q does not carry the open's error", report)
	}
	id := run.Session()
	spawnAt, endAt := -1, -1
	for i, e := range b.root.log.Entries() {
		var sp minionSpawn
		var end minionEnd
		switch {
		case e.CustomType == customMinion && jsonx.Unmarshal(e.Data, &sp) == nil && sp.Session == id:
			spawnAt = i
		case e.CustomType == customMinionEnd && jsonx.Unmarshal(e.Data, &end) == nil && end.Session == id:
			endAt = i
		}
	}
	if spawnAt < 0 || endAt < spawnAt {
		t.Errorf("[E7] the spawn entry at %d, the end at %d; want the spawn first", spawnAt, endAt)
	}
	if ends, _, rolls := b.countsOf(id); ends != 1 || rolls != 1 || b.ends()[id] != "failed" {
		t.Errorf("[B4] %d end(s) %v, %d roll-up(s); want one failed end and one roll-up", ends, b.ends(), rolls)
	}
	b.closeRoot(t, "DF2") // returns at once: the run is done
}

// runMaxCallsLimited: a minion that reaches MaxCalls ends limited (B9, H6).
func runMaxCallsLimited(t *testing.T) {
	f := minionRoot(t, "B9", Options{})
	turns := make([]llmtest.Turn, 0, 101)
	for range 101 {
		turns = append(turns, llmtest.ToolCall("r", "read", `{"path":"none.txt"}`))
	}
	f.mu.Lock()
	f.scripts["s2"] = llmtest.NewScript(turns...)
	f.mu.Unlock()
	run := startMinion(t, "B9", f, minionJob("read"))
	if o := run.Outcome(); o.Status != "limited" {
		t.Errorf("[B9] a minion at MaxCalls ended %q, want limited", o.Status)
	}
}

// runPanicForeground: a panic in a foreground minion's turn is recovered on
// its turn goroutine; the run ends failed "internal error", the panic is
// logged once with its stack, and the process lives (B14, BR18).
func runPanicForeground(t *testing.T) {
	logs := &syncBuffer{}
	f := minionRoot(t, "B14", Options{Tools: append(minionTestTools(), &panicTool{}), Logger: slog.New(slog.NewTextHandler(logs, nil))})
	f.mu.Lock()
	f.scripts["s2"] = llmtest.NewScript(boomCall(), llmtest.Text("never"))
	f.mu.Unlock()
	run := startMinion(t, "B14", f, minionJob("boom"))
	if o := run.Outcome(); o.Status != statusFailed || o.Err == nil || o.Err.Error() != "internal error" {
		t.Errorf("[B14] the outcome %+v, want failed internal error", o)
	}
	if n, claimed := f.claimsOfID("s2"); n != 1 || claimed {
		t.Errorf("[BR18] the minion claimed %d turn(s), one still claimed %v; want one, released", n, claimed)
	}
	if n := len(customs[minionEnd](f.root.log.Entries(), customMinionEnd)); n != 1 {
		t.Errorf("[B14] %d end(s), want one", n)
	}
	loggedOnce(t, logs, "panic=boom")
}

// loggedOnce asserts that logs hold exactly one line with the panic value
// want, and that it carries the panic's stack (BR18: "the stack logged once").
func loggedOnce(t *testing.T, logs *syncBuffer, want string) {
	t.Helper()
	if lines := logLines(logs, want); len(lines) != 1 || !strings.Contains(lines[0], "goroutine ") {
		t.Errorf("[BR18] the panic was logged %d time(s), want once with its stack: %q", len(lines), lines)
	}
}

// runPanicBackground: a panic in a background minion's turn, run inline on its
// run goroutine, is recovered there and logged once with its stack (B14,
// BR18).
func runPanicBackground(t *testing.T) {
	logs := &syncBuffer{}
	b := newBG(t, "B14", Options{Tools: append(minionTestTools(), &panicTool{}), Logger: slog.New(slog.NewTextHandler(logs, nil))})
	b.minion("s2", boomCall(), llmtest.Text("never"))
	job := bgJob()
	job.Tools = []string{"boom"}
	run, err := (&minionTask{a: b.a, parent: b.root}).Start(t.Context(), job, nil)
	if err != nil {
		t.Fatalf("[B14] start: %v", err)
	}
	waitClosed(t, "B14", run.Done(), "the run never ended")
	if o := run.Outcome(); o.Status != statusFailed || o.Err == nil || o.Err.Error() != "internal error" {
		t.Errorf("[B14] the outcome %+v, want failed internal error", o)
	}
	if ends, reports, rolls := b.countsOf("s2"); ends != 1 || reports != 1 || rolls != 1 {
		t.Errorf("[B14] %d end(s), %d report(s), %d roll-up(s); want one each", ends, reports, rolls)
	}
	loggedOnce(t, logs, "panic=boom")
}

// runPanicAfterCancel: a deaf tool on a foreground minion's turn panics only
// after the root's session/cancel and the call's cancelled return within
// closeWait (T5), while the run's node stays Stopping: the turn goroutine
// logs the panic's value and stack itself, once (B14, BR18's dated note: the
// review of P3 pass 1; restated by 0089-MADR BR94).
func runPanicAfterCancel(t *testing.T) {
	setCloseWait(t, 50*time.Millisecond)
	logs := &syncBuffer{}
	p := &panicTool{entered: make(chan struct{}), release: make(chan struct{})}
	f := minionRoot(t, "BR18", Options{Tools: append(minionTestTools(), p), Logger: slog.New(slog.NewTextHandler(logs, nil))})
	f.mu.Lock()
	f.scripts["s2"] = llmtest.NewScript(boomCall(), llmtest.Text("never"))
	f.mu.Unlock()
	run := spawnMinion(t, "BR18", f, f.root, minionJob("boom"))
	waitClosed(t, "BR18", p.entered, "the tool never started")
	cancelRootOf(t, f, "BR18,BR94")
	waitClosed(t, "BR18,BR94", run.Done(), "the foreground call did not return within closeWait after the root's cancel")
	close(p.release) // the tool panics now, on the turn goroutine
	testwait.Until(t, "[BR18] the turn goroutine's panic to be logged", func() bool { return len(logLines(logs, "panic=boom")) > 0 })
	if lines := logLines(logs, "panic=boom"); len(lines) != 1 || !strings.Contains(lines[0], "goroutine ") {
		t.Errorf("[BR18] the panic on the turn goroutine after the run's cancel was logged %d time(s), want once with its stack: %q",
			len(lines), lines)
	}
}

// logLines are the lines of logs that contain want.
func logLines(logs *syncBuffer, want string) []string {
	var out []string
	for line := range strings.SplitSeq(logs.String(), "\n") {
		if strings.Contains(line, want) {
			out = append(out, line)
		}
	}
	return out
}

// storePanic is the value the store panics with at a minion's roll-up.
const storePanic = "the store failed at the roll-up"

// rollUpPanics makes st panic at every append of minion id's roll-up, a store
// that keeps panicking, and counts how often the roll-up was asked of it
// (BR29).
func rollUpPanics(st *rollStore, id string) *atomic.Int32 {
	var asked atomic.Int32
	st.mu.Lock()
	st.before = func(e session.Entry) {
		if m, ok := markOf(e); ok && m.Session == id {
			asked.Add(1)
			panic(storePanic)
		}
	}
	st.mu.Unlock()
	return &asked
}

// endPanicked asserts what a store that panics at minion id's roll-up leaves
// once run is done: the run failed "internal error"; the roll-up asked of the
// store once, the end's writes never entered again; no roll-up and no end in
// parent's file; the store's panic logged once with its stack; and one warning
// that names the roll-up and the end as missing (BR29).
func endPanicked(t *testing.T, run subagent.Run, asked *atomic.Int32, logs *syncBuffer, parent *liveSession, id string) {
	t.Helper()
	if o := run.Outcome(); o.Status != statusFailed || o.Err == nil || o.Err.Error() != "internal error" {
		t.Errorf("[BR29] the outcome %+v, want failed internal error", o)
	}
	if n := asked.Load(); n != 1 {
		t.Errorf("[BR29] the roll-up was asked of the store %d time(s), want once: the end's writes are never entered again", n)
	}
	entries := parent.log.Entries()
	ends := 0
	for _, e := range customs[minionEnd](entries, customMinionEnd) {
		if e.Session == id {
			ends++
		}
	}
	if rolls := len(rollUpsOf(entries, id)); rolls != 0 || ends != 0 {
		t.Errorf("[BR29] %d roll-up(s), %d end(s) in the parent's file, want none", rolls, ends)
	}
	if lines := logLines(logs, `panic="`+storePanic+`"`); len(lines) != 1 || !strings.Contains(lines[0], "goroutine ") {
		t.Errorf("[BR29] the store's panic was logged %d time(s), want once with its stack: %q", len(lines), lines)
	}
	if lines := logLines(logs, "its end's writes were stopped by a panic"); len(lines) != 1 || !strings.Contains(lines[0], `missing="roll-up, end"`) {
		t.Errorf("[BR29] %d warning(s) that the end was not written, want one naming the roll-up and the end: %q", len(lines), lines)
	}
}

// runEndPanicForeground: a foreground minion completes, and the store panics
// at every append of its roll-up, after the run's own claim: the guard of the
// end's writes recovers it once and warns (BR29).
func runEndPanicForeground(t *testing.T) {
	st, logs := newRollStore(), &syncBuffer{}
	f := rollRoot(t, "BR29", st, logs)
	asked := rollUpPanics(st, "s2")
	f.mu.Lock()
	f.scripts["s2"] = llmtest.NewScript(llmtest.Text("done"))
	f.mu.Unlock()
	run := startMinion(t, "BR29", f, minionJob("read"))
	endPanicked(t, run, asked, logs, f.root, "s2")
}

// runEndPanicRecover: the run goroutine panics before its claim, and its
// top-level recover's end writes meet a store that keeps panicking: the
// second panic is recovered by the guard, not inside the deferred function,
// and the process lives (BR29).
func runEndPanicRecover(t *testing.T) {
	st, logs := newRollStore(), &syncBuffer{}
	f := rollRoot(t, "BR29", st, logs)
	asked := rollUpPanics(st, "s2")
	f.a.beforeMinionClaim = func(*liveSession) { panic("the claim's hook failed") }
	f.mu.Lock()
	f.scripts["s2"] = llmtest.NewScript(llmtest.Text("never"))
	f.mu.Unlock()
	run := startMinion(t, "BR29", f, minionJob("read"))
	endPanicked(t, run, asked, logs, f.root, "s2")
	if lines := logLines(logs, `panic="the claim's hook failed"`); len(lines) != 1 || !strings.Contains(lines[0], "goroutine ") {
		t.Errorf("[BR29] the run goroutine's panic was logged %d time(s), want once with its stack: %q", len(lines), lines)
	}
}

// runEndPanicBackground: a background minion completes, and the store panics
// at its roll-up inside the run's end: the report is written once and
// delivered, its ticket finished, and the guard recovers the panic (BR29).
func runEndPanicBackground(t *testing.T) {
	st, logs := newRollStore(), &syncBuffer{}
	b := newBG(t, "BR29", Options{Store: st, Logger: slog.New(slog.NewTextHandler(logs, nil))})
	asked := rollUpPanics(st, "s2")
	run := b.startRun(t, b.root, 1)
	waitClosed(t, "BR29", run.Done(), "the run never ended")
	endPanicked(t, run, asked, logs, b.root, "s2")
	if _, reports, _ := b.countsOf("s2"); reports != 1 || b.root.inbox.Outstanding() != 0 {
		t.Errorf("[BR29] %d report(s), %d ticket(s) outstanding; want the report once, its ticket finished", reports,
			b.root.inbox.Outstanding())
	}
}

// runEndPanicReentered: as foreground_normal, the guard of the end's writes
// gives up on the normal path; then a panic after it, at the test hook
// afterEndWritten (0089-MADR BR61o: in place of afterForegroundEnd), reaches
// the top-level recover, which re-enters the end: the store is still asked
// for the roll-up once, since the writes are never entered again (BR29's
// first dated amendment).
func runEndPanicReentered(t *testing.T) {
	st, logs := newRollStore(), &syncBuffer{}
	f := rollRoot(t, "BR29", st, logs)
	asked := rollUpPanics(st, "s2")
	const hookPanic = "the hook after the end failed"
	var hooked atomic.Int32
	f.a.afterEndWritten = func(*minionRun) {
		hooked.Add(1)
		panic(hookPanic)
	}
	f.mu.Lock()
	f.scripts["s2"] = llmtest.NewScript(llmtest.Text("done"))
	f.mu.Unlock()
	run := startMinion(t, "BR29", f, minionJob("read"))
	if n := hooked.Load(); n != 1 {
		t.Fatalf("[BR29] the hook after the normal path's end ran %d time(s), want once", n)
	}
	endPanicked(t, run, asked, logs, f.root, "s2")
	if lines := logLines(logs, `panic="`+hookPanic+`"`); len(lines) != 1 || !strings.Contains(lines[0], "goroutine ") {
		t.Errorf("[BR29] the hook's panic was logged %d time(s), want once with its stack: %q", len(lines), lines)
	}
}

// openedPanic is the value the store panics with at a minion's opened mark.
const openedPanic = "the store failed at the opened mark"

// runEndPanicOpened: a background minion opens, and the store panics at
// every append of its opened mark, on the normal path and again inside the
// end's guard: the one warning names the opened mark with the report, the
// roll-up and the end, the report is delivered from memory and its ticket
// finished (BR29's second dated amendment).
func runEndPanicOpened(t *testing.T) {
	st, logs := newRollStore(), &syncBuffer{}
	b := newBG(t, "BR29", Options{Store: st, Logger: slog.New(slog.NewTextHandler(logs, nil))})
	var asked atomic.Int32
	st.mu.Lock()
	st.before = func(e session.Entry) {
		var m minionOpened
		if e.CustomType == customMinionOpened && jsonx.Unmarshal(e.Data, &m) == nil && m.Session == "s2" {
			asked.Add(1)
			panic(openedPanic)
		}
	}
	st.mu.Unlock()
	run := b.startRun(t, b.root, 1)
	waitClosed(t, "BR29", run.Done(), "the run never ended")
	if o := run.Outcome(); o.Status != statusFailed || o.Err == nil || o.Err.Error() != "internal error" {
		t.Errorf("[BR29] the outcome %+v, want failed internal error", o)
	}
	if n := asked.Load(); n != 2 {
		t.Errorf("[BR29] the opened mark was asked of the store %d time(s), want twice: the normal path, then the guard once", n)
	}
	if lines := logLines(logs, "its end's writes were stopped by a panic"); len(lines) != 1 ||
		!strings.Contains(lines[0], `missing="opened, report, roll-up, end"`) {
		t.Errorf("[BR29] %d warning(s) that the end was not written, want one naming the opened mark, the report, the roll-up and the end: %q",
			len(lines), lines)
	}
	b.a.mu.Lock()
	var refs []reportRef
	for _, r := range b.root.reports {
		if r.session == "s2" {
			refs = append(refs, r)
		}
	}
	b.a.mu.Unlock()
	if ends, reports, rolls := b.countsOf("s2"); ends != 0 || reports != 0 || rolls != 0 || len(refs) != 1 || refs[0].entry != "" ||
		b.root.inbox.Outstanding() != 0 {
		t.Errorf("[BR29] %d end(s), %d report(s), %d roll-up(s) written, %d report(s) delivered %+v, %d ticket(s) outstanding; "+
			"want none written, the report delivered once from memory, its ticket finished", ends, reports, rolls, len(refs), refs,
			b.root.inbox.Outstanding())
	}
}

// updatePanic is the value the catalog panics with at the parent's usage
// update.
const updatePanic = "the catalog failed at the usage update"

// runEndPanicUsageUpdate: a foreground minion completes, and the catalog
// panics at its first lookup after the minion's end entry was appended, inside
// the parent's usage update: every entry the guard wants has landed, so the
// run's outcome is the status its end entry records, the panic is logged once
// and no warning is written (BR29's third dated amendment).
func runEndPanicUsageUpdate(t *testing.T) {
	st, logs := newRollStore(), &syncBuffer{}
	var endSeen, fired atomic.Bool
	st.mu.Lock()
	st.before = func(e session.Entry) {
		var end minionEnd
		if e.CustomType == customMinionEnd && jsonx.Unmarshal(e.Data, &end) == nil && end.Session == "s2" {
			endSeen.Store(true)
		}
	}
	st.mu.Unlock()
	info := func(d *provider.ModelData, prov, model string) llm.Model {
		if endSeen.Load() && fired.CompareAndSwap(false, true) {
			panic(updatePanic)
		}
		return pricedInfo(d, prov, model)
	}
	f := minionRoot(t, "BR29", Options{ModelInfo: info, Store: st, Logger: slog.New(slog.NewTextHandler(logs, nil))})
	f.mu.Lock()
	f.scripts["s2"] = llmtest.NewScript(llmtest.Text("done"))
	f.mu.Unlock()
	run := startMinion(t, "BR29", f, minionJob("read"))
	if !fired.Load() {
		t.Fatal("[BR29] the planted panic never fired")
	}
	o := run.Outcome()
	entries := f.root.log.Entries()
	var ends []string
	for _, e := range customs[minionEnd](entries, customMinionEnd) {
		if e.Session == "s2" {
			ends = append(ends, e.Status)
		}
	}
	if o.Status != "completed" || o.Err != nil || len(ends) != 1 || ends[0] != string(o.Status) || len(rollUpsOf(entries, "s2")) != 1 {
		t.Errorf("[BR29] the outcome %q (%v), end(s) %q, %d roll-up(s); want completed, as the one end entry records, and one roll-up",
			o.Status, o.Err, ends, len(rollUpsOf(entries, "s2")))
	}
	if lines := logLines(logs, `panic="`+updatePanic+`"`); len(lines) != 1 || !strings.Contains(lines[0], "goroutine ") {
		t.Errorf("[BR29] the update's panic was logged %d time(s), want once with its stack: %q", len(lines), lines)
	}
	if lines := logLines(logs, "its end's writes were stopped by a panic"); len(lines) != 0 {
		t.Errorf("[BR29] %d warning(s) that the end was not written, want none: every entry landed: %q", len(lines), lines)
	}
}

// runPanicAfterOpened: a panic after the opened mark landed writes only the
// entries the written set lacks: one opened mark, one report, one roll-up,
// one end (B30, MR6, BR14).
func runPanicAfterOpened(t *testing.T) {
	st := newRollStore()
	b := newBG(t, "B30", Options{Store: st})
	var seen, fired atomic.Bool
	st.mu.Lock()
	st.before = func(e session.Entry) {
		if e.CustomType == customMinionOpened {
			seen.Store(true)
			return
		}
		if seen.Load() && fired.CompareAndSwap(false, true) {
			panic("the store failed after the opened mark")
		}
	}
	st.mu.Unlock()
	run := b.startRun(t, b.root, 1)
	waitClosed(t, "B30", run.Done(), "the run never ended")
	if !fired.Load() {
		t.Fatal("[B30] the planted panic never fired")
	}
	if o := run.Outcome(); o.Status != statusFailed || o.Err == nil || o.Err.Error() != "internal error" {
		t.Errorf("[B30] the outcome %+v, want failed internal error", o)
	}
	opened := len(customs[minionOpened](b.root.log.Entries(), customMinionOpened))
	if ends, reports, rolls := b.countsOf("s2"); opened != 1 || ends != 1 || reports != 1 || rolls != 1 {
		t.Errorf("[B30] %d opened mark(s), %d end(s), %d report(s), %d roll-up(s); want each once", opened, ends, reports, rolls)
	}
}

// runPanicClaimedFirst: restated by 0089-MADR BR61n onto abandonment and the
// seal: the root's close, its closeWait past, abandons the run whose turn is
// held; the turn then panics: the recovered run's end writes are refused by
// the seal (E9, L3), the parent's file holds no end of the run (K6), and the
// panic is logged once (BR18). It waits for the run's Done, not a hook, then
// for its node's End, the run's tail, before it returns (0089-MADR BR113,
// BR72's rule): the own close in that tail reads closeWait.
func runPanicClaimedFirst(t *testing.T) {
	setCloseWait(t, 50*time.Millisecond)
	logs := &syncBuffer{}
	p := &panicTool{entered: make(chan struct{}), release: make(chan struct{})}
	b := newBG(t, "BR61n", Options{Tools: append(minionTestTools(), p), Logger: slog.New(slog.NewTextHandler(logs, nil))})
	b.minion("s2", boomCall(), llmtest.Text("never"))
	job := bgJob()
	job.Tools, job.ParentCall = []string{"boom"}, ""
	run, err := (&minionTask{a: b.a, parent: b.root}).Start(t.Context(), job, nil)
	if err != nil {
		t.Fatalf("[BR61n] start: %v", err)
	}
	waitClosed(t, "BR61n", p.entered, "the tool never started")
	b.closeRoot(t, "BR61n") // the run is abandoned at the deadline; nothing of it is written
	if n, _ := b.endsOf("s2"); n != 0 {
		t.Errorf("[BR61n,K6] %d end(s) of the abandoned run in the parent's file at the close's answer, want none", n)
	}
	close(p.release)
	waitClosed(t, "BR61n", run.Done(), "the panicking run never ended")
	b.untracked(t, "s2")
	nodeEnded(t, "BR61n,BR113", b.root, "s2")
	if n, _ := b.endsOf("s2"); n != 0 {
		t.Errorf("[BR61n,L3,E9] %d end(s) of the recovered run in the closed parent's file, want none: the seal refuses them", n)
	}
	if lines := logLines(logs, `panic=boom`); len(lines) != 1 {
		t.Errorf("[BR61n,BR18] the turn's panic was logged %d time(s), want once: %q", len(lines), lines)
	}
}

// runOuterCancelReachesTurn: the minion's claimed turn is what an outer
// session/cancel naming its id cancels (B31, BR25).
func runOuterCancelReachesTurn(t *testing.T) {
	b := newBG(t, "B31", Options{})
	s2 := b.minion("s2", llmtest.Text("never"))
	release := s2.holdCall(1)
	// Only a defect leaves the call held: the hang guard then fails the test,
	// naming it, and lets the call go so the test can end (0095-MADR T9).
	hang, stop := testwait.Context(t, "[B31] the outer session/cancel to end the minion's held call")
	unhook := context.AfterFunc(hang, release)
	t.Cleanup(func() { unhook(); stop(); release() })
	run := spawnMinion(t, "B31", b.minionFixture, b.root, minionJob("read"))
	waitClosed(t, "B31", s2.reached(1), "the minion's model call never began")
	if err := b.c.Client.Cancel(t.Context(), acp.CancelNotification{SessionId: "s2"}); err != nil {
		t.Fatalf("[B31] session/cancel: %v", err)
	}
	waitClosed(t, "B31", run.Done(), "the run never ended")
	if o := run.Outcome(); o.Status != statusCancelled {
		t.Errorf("[B31] after an outer session/cancel of its id the minion ended %q, want cancelled", o.Status)
	}
}

// runSecondTurnRefused: a second direct turn on a minion whose turn runs is
// refused as a second prompt on a root is (B31, BR25).
func runSecondTurnRefused(t *testing.T) {
	b := newBG(t, "B31", Options{})
	s2 := b.minion("s2", llmtest.Text("done"))
	release := s2.holdCall(1)
	t.Cleanup(release)
	run := spawnMinion(t, "B31", b.minionFixture, b.root, minionJob("read"))
	waitClosed(t, "B31", s2.reached(1), "the minion's model call never began")
	turn, err := b.a.claimMinionTurn(t.Context(), b.session("s2"), "again")
	if turn != nil || err == nil || !strings.Contains(err.Error(), "a prompt is already running") {
		t.Errorf("[B31] a second direct turn while the first runs: claimed %v, %v; want refused, a prompt is already running", turn != nil, err)
	}
	release()
	waitClosed(t, "B31", run.Done(), "the run never ended")
}

// cancelMinion is the user's cancel of minion id, Agent.Cancel naming its id
// (CauseUser, T14's minion_cancel path): the legs that cancelled a run
// through subagent.Run.Cancel, inert from P5c (T5), cancel it so (0089-MADR
// BR95).
func cancelMinion(t *testing.T, a *Agent, row, id string) {
	t.Helper()
	if err := a.Cancel(t.Context(), acp.CancelNotification{SessionId: acp.SessionId(id)}); err != nil {
		t.Fatalf("[%s] session/cancel of minion %s: %v", row, id, err)
	}
}

// cancelRootOf sends f's root session/cancel, as a client does: the root's
// turn and every run it owns are stopped with CauseTurn (0089-MADR T4; BR78,
// BR94).
func cancelRootOf(t *testing.T, f *minionFixture, row string) {
	t.Helper()
	if err := f.c.Client.Cancel(t.Context(), acp.CancelNotification{SessionId: f.root.id}); err != nil {
		t.Fatalf("[%s] session/cancel of the root: %v", row, err)
	}
}

// runClaimReleasedAtTurnEnd: the root's session/cancel stops a foreground
// run whose turn is deaf; its call returns its cancelled report within
// closeWait (T5) while its node stays Stopping (T13); the turn's claim is
// released only when that turn returns (BR17, R465; restated by 0089-MADR
// BR94).
func runClaimReleasedAtTurnEnd(t *testing.T) {
	setCloseWait(t, 50*time.Millisecond)
	b := newBG(t, "BR17", Options{})
	s2 := b.minion("s2", llmtest.Text("late"))
	release, _ := deafBound(t, s2, 1)
	run := spawnMinion(t, "BR17", b.minionFixture, b.root, minionJob("read"))
	waitClosed(t, "BR17", s2.reached(1), "the minion's model call never began")
	b.cancelRoot(t, "BR17,BR94")
	waitClosed(t, "BR17,BR94", run.Done(), "the foreground call did not return within closeWait after the root's cancel")
	if o := run.Outcome(); o.Status != statusCancelled {
		t.Errorf("[BR94,T5] the foreground call returned %q, want cancelled", o.Status)
	}
	ms := b.session("s2")
	b.a.mu.Lock()
	idle := ms.idle
	b.a.mu.Unlock()
	if idle == nil || chanClosed(idle) {
		t.Error("[BR17] the turn's claim was released at the run's end, while its turn still ran")
	}
	if n, ok := b.root.runs.Lookup("s2"); !ok || !n.Stopping {
		t.Error("[BR17,T13] the run past its bound is not followed as stopping while its turn runs")
	}
	release()
	waitClosed(t, "BR17", idle, "the turn's claim was never released after its turn returned")
	b.untracked(t, "s2")
}

// runCancelBeforeClaim: a run cancelled between its open and its claim claims
// no turn and writes nothing to the minion's file; its roll-up is estimated
// (BR17, R388).
func runCancelBeforeClaim(t *testing.T) {
	setCloseWait(t, 50*time.Millisecond)
	b := newBG(t, "BR17", Options{})
	at, proceed := make(chan *liveSession, 1), make(chan struct{})
	b.a.beforeMinionClaim = func(ms *liveSession) { at <- ms; <-proceed }
	run := spawnMinion(t, "BR17", b.minionFixture, b.root, minionJob("read"))
	ms := testwait.For(t, "[BR17] the run to reach its claim", at)
	before := len(logEntries(ms))
	cancelMinion(t, b.a, "BR17,BR95", run.Session()) // the user's cancel of the minion (0089-MADR BR95)
	close(proceed)
	waitClosed(t, "BR17", run.Done(), "the run never ended")
	if n, _ := b.claimsOfID("s2"); n != 0 {
		t.Errorf("[BR17] the cancelled run claimed %d turn(s), want none", n)
	}
	if after := len(logEntries(ms)); after != before {
		t.Errorf("[BR17] the minion's file gained %d entries after the run's cancel, want none", after-before)
	}
	if rolls := rollUpsOf(b.root.log.Entries(), "s2"); len(rolls) != 1 || !estimatedRoll(rolls[0]) {
		t.Errorf("[BR17] the roll-ups %+v, want one, estimated", rolls)
	}
}

// runClosedBeforeClaim: a minion closed between its open and its claim, by
// its root's close: the claim is refused, and nothing is appended to the
// minion's closed log (BR17, PR1). The root's close also cancels the run, so
// the leg holds the context check as well (PLBR17c, moved here by 0089-MADR
// BR61d (10)); its sibling minion_closed is retired with Agent.closeMinion.
func runClosedBeforeClaim(t *testing.T) {
	t.Run("root_closed", func(t *testing.T) {
		// Re-aimed by 0089-MADR BR61d (10)'s 2026-12-23 note ("Re-aim all
		// three"): the hold is let go once the close's stop has reached the
		// run, at the tree hook OnStop, with closeWait an hour, so the claim
		// meets the close's cancel while the minion is still in its root's set
		// (the close waits for the run before its step (5)): the context check
		// alone refuses it.
		setCloseWait(t, time.Hour)
		stops := &stopLog{}
		b := newBG(t, "BR17", Options{treeHooks: stops.hooks()})
		ms, proceed := heldBeforeClaim(t, b)
		run := b.a.trackedRun(b.root, string(ms.id))
		before := len(logEntries(ms))
		closing := b.closeAsync(t)
		waitStop(t, "BR17", stops, string(ms.id), subagent.CauseClose)
		if !eventually(t, func() bool { return run.ctx.Err() != nil }) {
			t.Fatal("[BR17] the close never stopped the run held before its claim")
		}
		b.a.mu.Lock()
		live := b.a.liveLocked(ms)
		b.a.mu.Unlock()
		if !live {
			t.Fatal("[BR17] the minion left its root's set before its run ended, want it there until the close's step (5)")
		}
		close(proceed)
		// Restated by 0089-MADR BR61d (10): no claimant writes (K6); the leg
		// waits for the run's Done.
		waitClosed(t, "BR17", run.Done(), "the run never ended after its root closed")
		closeReturns(t, "BR17", closing, "it waited past its deadline for the run refused its claim")
		if after := len(logEntries(ms)); after != before {
			t.Errorf("[BR17] %d entries appended to the closed minion's log, want none", after-before)
		}
		b.a.mu.Lock()
		n := ms.claims // its claimed turns read directly (0089-MADR BR92)
		b.a.mu.Unlock()
		if n != 0 {
			t.Errorf("[BR17] the closed minion claimed %d turn(s), want none", n)
		}
	})
}

// heldBeforeClaim starts a foreground run of the general agent under the
// root and holds it at hook beforeMinionClaim, after its open; it returns
// the minion and the hold's release.
func heldBeforeClaim(t *testing.T, b *bgFixture) (*liveSession, chan struct{}) {
	t.Helper()
	at, proceed := make(chan *liveSession, 1), make(chan struct{})
	b.a.beforeMinionClaim = func(ms *liveSession) { at <- ms; <-proceed }
	spawnMinion(t, "BR17", b.minionFixture, b.root, minionJob("read"))
	return waitEvent(t, "[BR17] the run to reach its claim", at), proceed
}

// runOpenSteps: the direct open does what the link's session/new did: the
// marked header naming the parent, the first entry, the thinking entry, its
// id hidden, its start frames' use (BR20).
func runOpenSteps(t *testing.T) {
	f := startMinions(t, "BR20", Options{}, acp.ClientCapabilities{}, acp.NewSessionRequest{})
	job := minionJob("read")
	job.Model.Thinking = "low"
	ms := f.open(t, "BR20", f.root, job, "m1")
	h, entries, _, err := f.a.store.Read(t.Context(), "m1")
	if err != nil {
		t.Fatalf("[BR20] read the minion's file: %v", err)
	}
	if !h.Minion() || h.ParentSession != string(f.root.id) {
		t.Errorf("[BR20] the header: marked %v, parent %q; want marked, %s", h.Minion(), h.ParentSession, f.root.id)
	}
	if len(entries) < 2 || entries[0].CustomType != customMinion || entries[1].Type != session.TypeThinkingLevelChange ||
		entries[1].ThinkingLevel != "low" {
		t.Errorf("[BR20] the minion's entries %v, want its first entry then a thinking level of low", entryKinds(entries))
	}
	hidden := f.hidden("m1") // not in Agent.sessions, found by sessionFor (BR36)
	f.a.mu.Lock()
	used, templates := ms.used, ms.templates != nil
	f.a.mu.Unlock()
	if !hidden || used == 0 {
		t.Errorf("[BR20] hidden %v, the context's use %d (templates read %v); want hidden and the start frames' use", hidden, used, templates)
	}
}

// entryKinds are entries' types, a custom one by its custom type.
func entryKinds(entries []session.Entry) []string {
	var out []string
	for _, e := range entries {
		out = append(out, e.Type+":"+e.CustomType)
	}
	return out
}

// runFailedLineNamesReason: a failed minion's report line names its error's
// reason (BR28).
func runFailedLineNamesReason(t *testing.T) {
	f := minionRoot(t, "BR28", Options{})
	f.mu.Lock()
	f.scripts["s2"] = llmtest.NewScript(llmtest.Turn{Err: errBadRequest})
	f.mu.Unlock()
	run := startMinion(t, "BR28", f, minionJob("read"))
	o := run.Outcome()
	if o.Status != statusFailed || o.Err == nil {
		t.Fatalf("[BR28] the outcome %+v, want failed", o)
	}
	if report := subagent.Report(o, "general", "p/m", false); !strings.Contains(report, "scripted bad request") {
		t.Errorf("[BR28] the report's line does not name the error's reason:\n%s", report)
	}
}

// TestMinionInfo_0089: the guard of a minion's job refuses an unknown parent,
// a parent outside its root, a depth other than 1 or 2, and no tools, each
// -32602 with R328's reason and no minion (0089-MADR BR31). It is called
// directly: openMinion derives the root from the parent, so the root's
// refusal is not reachable through it.
func TestMinionInfo_0089(t *testing.T) {
	refused := func(t *testing.T, f *minionFixture, root, parent *liveSession, job subagent.Job, want string) {
		t.Helper()
		info, err := f.a.minionInfoOf(root, parent, job, "m1")
		if info != nil {
			t.Errorf("[BR31] the guard made a minion %+v, want it refused with %q", *info, want)
		}
		if code, reason := rpcRefusal(t, "BR31", err); code != -32602 || !strings.Contains(reason, want) {
			t.Errorf("[BR31] refused %d %q, want -32602 with %q", code, reason, want)
		}
	}
	t.Run("unknown_parent", func(t *testing.T) {
		f := startMinions(t, "BR31", Options{}, acp.ClientCapabilities{}, acp.NewSessionRequest{})
		m0 := f.open(t, "BR31", f.root, minionJob("read"), "m0")
		// Restated by 0089-MADR BR61d (4): m0's root is closed by its
		// session/close first, which takes m0 out of its set (BR55).
		if _, err := f.c.Client.CloseSession(t.Context(), acp.CloseSessionRequest{SessionId: f.root.id}); err != nil {
			t.Fatalf("[BR31] close m0's root: %v", err)
		}
		job := minionJob("read")
		job.Depth = 2
		refused(t, f, f.root, m0, job, "unknown parent session")
	})
	t.Run("not_under_root", func(t *testing.T) {
		t.Run("other_root", func(t *testing.T) {
			f := startMinions(t, "BR31", Options{}, acp.ClientCapabilities{}, acp.NewSessionRequest{})
			other := f.session(newSession(t, f.c, t.TempDir(), nil).SessionId)
			refused(t, f, other, f.root, minionJob("read"), "neither root")
		})
		t.Run("root_is_a_minion", func(t *testing.T) {
			f := startMinions(t, "BR31", Options{}, acp.ClientCapabilities{}, acp.NewSessionRequest{})
			m0 := f.open(t, "BR31", f.root, minionJob("read"), "m0")
			refused(t, f, m0, m0, minionJob("read"), "neither root")
		})
	})
	t.Run("bad_depth", func(t *testing.T) {
		f := startMinions(t, "BR31", Options{}, acp.ClientCapabilities{}, acp.NewSessionRequest{})
		for _, depth := range []int{0, 3} {
			job := minionJob("read")
			job.Depth = depth
			refused(t, f, f.root, f.root, job, "depth must be 1 or 2")
		}
	})
	t.Run("no_tools", func(t *testing.T) {
		f := startMinions(t, "BR31", Options{}, acp.ClientCapabilities{}, acp.NewSessionRequest{})
		refused(t, f, f.root, f.root, minionJob(), "no tools")
	})
}

// TestMinionQuestion_0089: a denied permission fails the minion's tool call
// only; the minion goes on and decides (0089-MADR G4).
func TestMinionQuestion_0089(t *testing.T) {
	t.Run("deny_fails_call_only", func(t *testing.T) {
		ask := &askClient{ask: func(context.Context, acp.RequestPermissionRequest) (acp.RequestPermissionResponse, error) {
			return selected("reject_once"), nil
		}}
		f := askRoot(t, "G4", Options{}, acp.ClientCapabilities{}, ask)
		f.mu.Lock()
		f.scripts["s2"] = llmtest.NewScript(llmtest.ToolCall("w1", "write", `{"path":"s2.txt","content":"x"}`), llmtest.Text("decided"))
		f.mu.Unlock()
		run := startMinion(t, "G4", f, writeJob(""))
		if o := run.Outcome(); o.Status != "completed" || !strings.Contains(o.Text, "decided") {
			t.Errorf("[G4] after a deny the minion ended %q with %q, want completed, its own reply", o.Status, o.Text)
		}
		if n := len(f.script("s2").Requests()); n != 2 {
			t.Errorf("[G4] the minion made %d model request(s) after its denied call, want it to go on to a second", n)
		}
	})
}

// TestMinionConn_0089: the minion's client side (0089-MADR BR15, BR24).
func TestMinionConn_0089(t *testing.T) {
	t.Run("negotiated", func(t *testing.T) {
		caps := acp.ClientCapabilities{Fs: acp.FileSystemCapabilities{ReadTextFile: true, WriteTextFile: true}, Terminal: true,
			Session: offersNotices.Session}
		f := startMinions(t, "BR15", Options{}, caps, acp.NewSessionRequest{})
		ms := f.open(t, "BR15", f.root, minionJob("read"), "m1")
		want := acp.ClientCapabilities{Fs: caps.Fs, Terminal: true}
		f.a.mu.Lock()
		got, conn := ms.peer.client, ms.peer.conn
		f.a.mu.Unlock()
		if !reflect.DeepEqual(got, want) || ms.peer == f.root.peer {
			t.Errorf("[BR15] the minion's peer's client %+v (the root's peer %v), want its own with exactly %+v", got, ms.peer == f.root.peer, want)
		}
		if c := f.rootConn(); c == nil || conn != clientConn(c) {
			t.Error("[BR15] the minion's peer's conn is not its root's minionConn")
		}
		n, ok := conn.Negotiated()
		answer, err := f.a.initializeOn(t.Context(), &peer{}, n.Request)
		if !ok || err != nil || n.Request.ProtocolVersion != acp.ProtocolVersionNumber || !reflect.DeepEqual(n.Request.ClientCapabilities, want) ||
			!reflect.DeepEqual(n.Response, answer) {
			t.Errorf("[BR15] Negotiated %v: request %+v, response %+v; want the root's files and terminal and initializeOn's answer %+v",
				ok, n.Request, n.Response, answer)
		}
		notice := acp.UpdateNotice(acp.NoticeSeverityInfo, "x")
		if f.a.offers(ms, notice) || !f.a.offers(f.root, notice) {
			t.Errorf("[BR15] a notice offered to the minion %v and to the root %v, want false and true", f.a.offers(ms, notice), f.a.offers(f.root, notice))
		}
	})
	t.Run("extension_dropped", func(t *testing.T) {
		f := minionRoot(t, "BR24", Options{ModelInfo: minionModels, Settings: func(string) SessionSettings {
			return SessionSettings{Subagents: SubagentSettings{Enabled: true}, Compaction: compaction.Settings{KeepRecentTokens: 50}}
		}})
		retry := llmtest.Turn{Events: []llm.Event{llm.ProviderRetry{Attempt: 1, MaxAttempts: 3, Kind: "rate_limited"},
			llm.Usage{InputTokens: 70000, OutputTokens: 10}, llm.TextDelta{Text: "first " + p1}, llm.Done{StopReason: llm.StopEndTurn}}}
		f.mu.Lock()
		f.scripts["s2"] = llmtest.NewScript(retry, llmtest.Text("SUMMARY"), llmtest.Text("second"))
		f.mu.Unlock()
		// Restated by 0089-MADR BR68 (4): s2 is opened directly (no run, so no
		// own close seals it); its first direct turn, which retries, answers
		// with no error in place of the run's completed.
		f.open(t, "BR24", f.root, m2Job("read"), "s2")
		if _, err := f.directTurn(t.Context(), "s2", "the task"); err != nil {
			t.Fatalf("[BR24] the minion's first turn, which retried: %v, want an answer", err)
		}
		if _, err := f.directTurn(t.Context(), "s2", "again "+p2); err != nil {
			t.Fatalf("[BR24] the minion's second turn, which compacts: %v", err)
		}
		var kinds []string
		for _, e := range f.session("s2").tree.Path() {
			kinds = append(kinds, e.Type)
		}
		if !slices.Contains(kinds, session.TypeCompaction) {
			t.Fatalf("[BR24] the minion did not compact: %v", kinds)
		}
		for _, n := range f.outer.Notices() {
			if strings.Contains(string(n.Params), `"s2"`) {
				t.Errorf("[BR24] the outer client received %s naming the minion: %s", n.Method, n.Params)
			}
		}
	})
}

// directTurn runs a direct turn on minion id, as a run does: the fixture's
// direct turn, through the run's own entry point (0089-MADR BR16, BR17).
func (f *minionFixture) directTurn(ctx context.Context, id acp.SessionId, text string) (acp.PromptResponse, error) {
	ms := f.session(id)
	if ms == nil {
		return acp.PromptResponse{}, errors.New("minion " + string(id) + " is not live")
	}
	turn, err := f.a.claimMinionTurn(ctx, ms, text)
	if err != nil {
		return acp.PromptResponse{}, err
	}
	return turn()
}

// --- P5c pass 3b2: the run's machine at its stops and at its Ending
// (0089-MADR B5, B12, B13, B17 to B21, B23, B28, B29, B30, T12). Each leg
// runs in a testing/synctest bubble unless it says otherwise: synctest.Wait
// says the bubble is durably blocked, so "the run stays Running" and "done
// closed" are read with no deadline of the test's own, and each leg ends
// with synctest.Wait(), so the run's whole tail is over before its restores
// (BR72). ---

// heldS2 starts minion s2, a background run outside any turn, whose first
// model call is held until its context ends or release is called, and
// returns once that call has begun.
func heldS2(t *testing.T, b *bgFixture) (run *minionRun, release func()) {
	t.Helper()
	s2 := b.minion("s2", llmtest.Text("found"))
	release = s2.holdCall(1)
	t.Cleanup(release)
	run = b.startRun(t, b.root, 1)
	<-s2.reached(1)
	return run, release
}

// endedOnce fails the test, tagged row, unless run's done is closed once the
// bubble is still and the root's file holds one end of id, with status want.
func endedOnce(t *testing.T, row string, b *bgFixture, run subagent.Run, want subagent.Status) {
	t.Helper()
	synctest.Wait()
	if !chanClosed(run.Done()) {
		t.Fatalf("[%s] %s's done is open once the bubble is still, want it closed", row, run.Session())
	}
	if n, status := b.endsOf(run.Session()); n != 1 || status != string(want) {
		t.Errorf("[%s] the root's file holds %d end(s) of %s, the last %q; want one, %s", row, n, run.Session(), status, want)
	}
}

// openedMarks are the opened marks of minion id in the root's file.
func (b *bgFixture) openedMarks(id string) int {
	n := 0
	for _, m := range customs[minionOpened](b.root.log.Entries(), customMinionOpened) {
		if m.Session == id {
			n++
		}
	}
	return n
}

// runCancelCancelled: a running minion stopped with the user's cause,
// CauseUser, ends cancelled, its status read from its signal's cause. In
// in_turn its model call is held and returns on the stop's cancel; in
// after_turn_returned its turn has already answered end_turn, the run held at
// the hook afterMinionTurn, before it reads its stop, when the user's cancel
// lands: its status is still the cause's, cancelled, not its turn's
// (0089-MADR B12, MR1; PLB12).
func runCancelCancelled(t *testing.T) {
	t.Run("in_turn", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			stops := &stopLog{}
			b := newBG(t, "B12", Options{treeHooks: stops.hooks()})
			run, _ := heldS2(t, b)
			cancelMinion(t, b.a, "B12", "s2")
			endedOnce(t, "B12", b, run, statusCancelled)
			if got := causes(stops, "s2"); len(got) == 0 || got[0] != subagent.CauseUser {
				t.Errorf("[B12] onStop recorded %v for s2, want its signal closed with CauseUser", got)
			}
			if o := run.Outcome(); o.Status != statusCancelled {
				t.Errorf("[B12] s2's outcome %+v, want cancelled", o)
			}
		})
	})
	t.Run("after_turn_returned", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			b := newBG(t, "B12", Options{})
			hold := newHoldAt()
			t.Cleanup(hold.release)
			b.a.afterMinionTurn = func(r *minionRun) {
				if r.id == "s2" {
					hold.at()
				}
			}
			b.minion("s2", llmtest.Text("found"))
			run := b.startRun(t, b.root, 1)
			<-hold.entered
			cancelMinion(t, b.a, "B12", "s2")
			hold.release()
			endedOnce(t, "B12", b, run, statusCancelled)
			if o := run.Outcome(); o.Status != statusCancelled {
				t.Errorf("[B12,MR1] s2, stopped with CauseUser after its turn answered end_turn, ended %q, want cancelled: its status is its signal's cause's", o.Status)
			}
		})
	})
}

// runCloseInterrupted: a running minion stopped by its root's session/close
// (CauseClose) or by Agent.Close (CauseExit) ends interrupted, its one end
// written by itself (0089-MADR B13; PLB13).
func runCloseInterrupted(t *testing.T) {
	for _, agentClose := range []bool{false, true} {
		name := "session_close"
		if agentClose {
			name = "agent_close"
		}
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				setCloseWait(t, time.Hour) // the closes wait for the run, which their stop ends
				setExitWait(t, time.Hour)
				stops := &stopLog{}
				b := newBG(t, "B13", Options{treeHooks: stops.hooks()})
				run, _ := heldS2(t, b)
				want := subagent.CauseClose
				if agentClose {
					want = subagent.CauseExit
					if err := b.a.Close(); err != nil {
						t.Errorf("[B13] Agent.Close = %v, want nil", err)
					}
				} else {
					closeReturns(t, "B13", b.closeAsync(t), "it never answered once its run was stopped")
				}
				endedOnce(t, "B13", b, run, statusInterrupted)
				if o := run.Outcome(); o.Status != statusInterrupted {
					t.Errorf("[B13] s2's outcome %+v, want interrupted", o)
				}
				if stopsOf(stops, "s2", want) == 0 {
					t.Errorf("[B13] onStop recorded no %v for s2: %+v", want, stops.all())
				}
			})
		})
	}
}

// runSealedParentRefused: a background run whose parent's log is sealed
// while its model call is held: let go, its Ending's writes into the parent
// are refused and logged, and its done still closes (0089-MADR B17, E9;
// reconcile's end is P5d's E1; PLB17).
func runSealedParentRefused(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		logs := &syncBuffer{}
		b := newBG(t, "B17", Options{Logger: slog.New(slog.NewTextHandler(logs, nil))})
		run, release := heldS2(t, b)
		b.root.sealed.Store(true)
		release()
		synctest.Wait()
		if !chanClosed(run.Done()) {
			t.Fatal("[B17] s2's done is open once the bubble is still, want it closed")
		}
		if ends, reports, rolls := b.countsOf("s2"); ends != 0 || reports != 0 || rolls != 0 {
			t.Errorf("[B17,E9] the sealed parent's file holds %d end(s), %d report(s), %d roll-up(s) of s2, want none: its writes are refused",
				ends, reports, rolls)
		}
		if lines := logLines(logs, "its roll-up was not written"); len(lines) != 1 || !strings.Contains(lines[0], "session=s2") {
			t.Errorf("[B17] %d warning(s) of s2's refused roll-up, want one naming it: %q", len(lines), lines)
		}
	})
}

// isEndOf says entry e is minion id's end.
func isEndOf(e session.Entry, id string) bool {
	var end minionEnd
	return e.CustomType == customMinionEnd && jsonx.Unmarshal(e.Data, &end) == nil && end.Session == id
}

// rollUpOfID says entry e is minion id's roll-up.
func rollUpOfID(e session.Entry, id string) bool {
	m, ok := markOf(e)
	return ok && m.Session == id
}

// runEndAppendFails: a background run's roll-up append fails (roll_up: no
// end is written after it) or its end append fails (end): each failure is
// logged, nothing of the failed kind is in the parent's file, and done still
// closes (0089-MADR B18; PLB18).
func runEndAppendFails(t *testing.T) {
	for _, leg := range []struct {
		name, warn string
		fail       func(session.Entry) bool
	}{
		{"roll_up", "its roll-up was not written", func(e session.Entry) bool { return rollUpOfID(e, "s2") }},
		{"end", "its end was not written", func(e session.Entry) bool { return isEndOf(e, "s2") }},
	} {
		t.Run(leg.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				st, logs := newRollStore(), &syncBuffer{}
				b := newBG(t, "B18", Options{Store: st, Logger: slog.New(slog.NewTextHandler(logs, nil))})
				st.set(leg.fail, "")
				b.minion("s2", llmtest.Text("found"))
				run := b.startRun(t, b.root, 1)
				synctest.Wait()
				if !chanClosed(run.Done()) {
					t.Fatalf("[B18] s2's done is open once the bubble is still after its %s append failed, want it closed", leg.name)
				}
				if ends, _, _ := b.countsOf("s2"); ends != 0 {
					t.Errorf("[B18] the parent's file holds %d end(s) of s2 after its %s append failed, want none", ends, leg.name)
				}
				if lines := logLines(logs, leg.warn); len(lines) != 1 || !strings.Contains(lines[0], "session=s2") {
					t.Errorf("[B18] %d warning(s) %q naming s2, want one: %q", len(lines), leg.warn, lines)
				}
			})
		})
	}
}

// runReportAppendFails: a background minion whose report append fails: the
// report is delivered live, through the inbox, into the turn's next model
// call; a warning names it; its roll-up and end are still written (0089-MADR
// B19, R423; PLB19). It runs in real time, as R423's leg does.
func runReportAppendFails(t *testing.T) {
	st, logs := newRollStore(), &syncBuffer{}
	b := newBG(t, "B19", Options{Store: st, Logger: slog.New(slog.NewTextHandler(logs, nil))}, bgCall("c1"), llmtest.Text("ok"), llmtest.Text("done"))
	b.minion("s2", llmtest.Text("found it"))
	st.set(func(e session.Entry) bool { return e.CustomType == customMinionReport }, "")
	if _, err := prompt(t, b.c, b.root.id, "go"); err != nil {
		t.Fatalf("[B19] %v", err)
	}
	if got := reportsIn(b.request(t, "B19", "s1", 3)); len(got) != 1 || !strings.Contains(got[0], "found it") {
		t.Errorf("[B19] the turn's next request holds the reports %q, want s2's, delivered live", got)
	}
	if lines := logLines(logs, "its report was not written"); len(lines) != 1 || !strings.Contains(lines[0], "session=s2") {
		t.Errorf("[B19] %d warning(s) of s2's unwritten report, want one: %q", len(lines), lines)
	}
	b.untracked(t, "s2")
	if ends, reports, rolls := b.countsOf("s2"); ends != 1 || reports != 0 || rolls != 1 {
		t.Errorf("[B19] %d end(s), %d report(s), %d roll-up(s) of s2, want the end and the roll-up once and no report", ends, reports, rolls)
	}
}

// runTurnCancelThenClose: the root's turn waits at T1 on s2, whose tool
// returns at its context's end; the root's session/cancel stops s2 with
// CauseTurn (from Agent.Cancel); s2 is held at a hook; then the root's
// session/close. When s2 is held before Ending (hook afterMinionTurn), the
// close's CauseClose, ranked above CauseTurn, is recorded and s2 ends
// interrupted; when it is held in Ending (hook beforeMinionEnd, its signal
// frozen with CauseTurn), it keeps its cause through the close's mark and
// ends cancelled (0089-MADR B21, T12, L12, BR112; PLB21, PLBR112a).
func runTurnCancelThenClose(ending bool) func(*testing.T) {
	return func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			setCloseWait(t, time.Hour) // the cancel's drain and the close wait for s2
			setExitWait(t, time.Hour)
			stops := &stopLog{}
			b := newBG(t, "B21", Options{treeHooks: stops.hooks()}, rootTurns()...)
			hold := newHoldAt()
			t.Cleanup(hold.release)
			hook := func(r *minionRun) {
				if r.id == "s2" {
					hold.at()
				}
			}
			if ending {
				b.a.beforeMinionEnd = hook
			} else {
				b.a.afterMinionTurn = hook
			}
			done := b.waitingOnS2(t, "B21")
			b.cancelRoot(t, "B21")
			<-hold.entered
			if got := causes(stops, "s2"); len(got) == 0 || got[0] != subagent.CauseTurn {
				t.Fatalf("[B21,T12] onStop recorded %v for s2 at the cancel, want CauseTurn first", got)
			}
			closing := b.closeAsync(t)
			synctest.Wait() // the close holds on s2's done
			if stopsOf(stops, "s2", subagent.CauseClose) == 0 {
				t.Errorf("[B21,T12] onStop recorded no CauseClose for s2 at the close: %+v", stops.all())
			}
			if !ending {
				// The frozen cause on s2's signal, read through its node before
				// s2 is let go: B21's ranking, which the closed mark's rule (1)
				// hides from the written end (0089-MADR BR118).
				if c := nodeCause(t, b, "s2"); c != subagent.CauseClose {
					t.Errorf("[B21,T12] s2's cause is %s after the close, want CauseClose", causeLabel(c))
				}
			}
			hold.release()
			closeReturns(t, "B21", closing, "it never answered once s2 was let go")
			<-done
			want := subagent.Status(statusInterrupted)
			if ending {
				want = statusCancelled
			}
			synctest.Wait()
			if n, status := b.endsOf("s2"); n != 1 || status != string(want) {
				t.Errorf("[B21,T12] the root's file holds %d end(s) of s2, the last %q; want one, %s", n, status, want)
			}
		})
	}
}

// nodeCause is the cause recorded on minion id's stop signal, read through
// its run's node (minionRun.signal; Tree.Lookup's copy carries no signal)
// (0089-MADR BR118).
func nodeCause(t *testing.T, b *bgFixture, id string) subagent.Cause {
	t.Helper()
	run := b.rootConn().runOf(acp.SessionId(id))
	if run == nil {
		t.Fatalf("[BR118] %s is not a run bound in the root's holder", id)
	}
	sig := run.signal()
	if sig == nil {
		t.Fatalf("[BR118] %s's run has no node", id)
	}
	return sig.Cause()
}

// causeLabel is c's constant's name, for a failure's text.
func causeLabel(c subagent.Cause) string {
	switch c {
	case subagent.CauseNone:
		return "CauseNone"
	case subagent.CauseParentEnded:
		return "CauseParentEnded"
	case subagent.CauseHalt:
		return "CauseHalt"
	case subagent.CauseUser:
		return "CauseUser"
	case subagent.CauseTurn:
		return "CauseTurn"
	case subagent.CauseClose:
		return "CauseClose"
	case subagent.CauseExit:
		return "CauseExit"
	}
	return fmt.Sprintf("Cause(%d)", c)
}

// runTurnCancelRemoveThenEnding: the closed mark first (0089-MADR BR112's
// rule (1), BR86, T12). The root's session/cancel stops s2 with CauseTurn;
// s2 is held at the hook afterMinionTurn, before Ending; the root's
// session/close is held at its hook afterRemove, after step (1) marked s2
// closed and before step (2) records any CauseClose; s2, let go, enters
// Ending with CauseTurn frozen and ends while the close is held: its end is
// interrupted, the mark having come before its Ending. Then the close is let
// go (PLBR112b).
func runTurnCancelRemoveThenEnding(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		setCloseWait(t, time.Hour) // the cancel's drain and the close wait for s2
		setExitWait(t, time.Hour)
		stops := &stopLog{}
		b := newBG(t, "BR112", Options{treeHooks: stops.hooks()}, rootTurns()...)
		hold, closeHold := newHoldAt(), newHoldAt()
		t.Cleanup(hold.release)
		t.Cleanup(closeHold.release)
		b.a.afterMinionTurn = func(r *minionRun) {
			if r.id == "s2" {
				hold.at()
			}
		}
		b.a.afterRemove = func(*liveSession) { closeHold.at() }
		done := b.waitingOnS2(t, "BR112")
		b.cancelRoot(t, "BR112")
		<-hold.entered
		if got := causes(stops, "s2"); len(got) == 0 || got[0] != subagent.CauseTurn {
			t.Fatalf("[BR112,T12] onStop recorded %v for s2 at the cancel, want CauseTurn first", got)
		}
		closing := b.closeAsync(t)
		<-closeHold.entered // step (1) has marked s2 closed
		hold.release()
		synctest.Wait() // s2 has gone through Ending and ended while the close is held
		if n := stopsOf(stops, "s2", subagent.CauseClose); n != 0 {
			t.Fatalf("[BR112] onStop recorded CauseClose for s2 %d time(s) before the close's step (2), want none: the mark alone must decide", n)
		}
		if n, status := b.endsOf("s2"); n != 1 || status != statusInterrupted {
			t.Errorf("[BR112,BR86] the root's file holds %d end(s) of s2, the last %q, while the close is held after its step (1); want one, interrupted: the closed mark came before its Ending", n, status)
		}
		closeHold.release()
		closeReturns(t, "BR112", closing, "it never answered once let go")
		<-done
		synctest.Wait()
		if n, status := b.endsOf("s2"); n != 1 || status != statusInterrupted {
			t.Errorf("[BR112,BR86] the root's file holds %d end(s) of s2, the last %q; want one, interrupted", n, status)
		}
	})
}

// runStalledStreamCancelled: a minion whose model stream stalls, blocking
// until its context ends, stays Running, its done open, with no wall clock
// of its own; the user's cancel ends it, cancelled (0089-MADR B23, OS2;
// PLB23).
func runStalledStreamCancelled(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := newBG(t, "B23", Options{})
		run, _ := heldS2(t, b)
		synctest.Wait()
		if n, ok := b.root.runs.Lookup("s2"); !ok || n.State != subagent.Running || chanClosed(run.Done()) {
			t.Fatalf("[B23] the stalled s2 is in state %v (held %v), done closed %v; want Running, its done open", n.State, ok,
				chanClosed(run.Done()))
		}
		cancelMinion(t, b.a, "B23", "s2")
		endedOnce(t, "B23", b, run, statusCancelled)
	})
}

// runCancelBeforeOpen: a background start held at the tree hook AfterAdmit,
// its node Admitted and its goroutine not yet started; the user's cancel of
// its id closes its signal; let go, the goroutine sees the cause first and
// ends cancelled without opening: no session, no file, no opened mark, no
// model call, a roll-up of nothing and one end (0089-MADR B28, L25; PLB28).
func runCancelBeforeOpen(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		hold := newHoldAt()
		t.Cleanup(hold.release)
		var id atomic.Value // string
		hooks := &subagent.Hooks{AfterAdmit: func(run string) {
			id.Store(run)
			hold.at()
		}}
		st := newRollStore()
		b := newBG(t, "B28", Options{Store: st, treeHooks: hooks})
		b.fallback = []llmtest.Turn{llmtest.Text("must not run")}
		// The root's minionConn is made first: Agent.Cancel finds an admitted
		// run's id only in the tree of a root that has one (sessionFor, L25), and
		// a first minion's start makes it after its admission.
		b.open(t, "B28", b.root, minionJob("read"), "m0")
		job := bgJob()
		job.ParentCall = ""
		started := b.startAsyncRun(t, job)
		<-hold.entered
		mid := id.Load().(string)
		cancelMinion(t, b.a, "B28", mid)
		hold.release()
		r := <-started
		if r.err != nil {
			t.Fatalf("[B28] the start cancelled before its goroutine began failed: %v, want its run", r.err)
		}
		endedOnce(t, "B28", b, r.run, statusCancelled)
		if b.openedMarks(mid) != 0 || len(b.probeOf(mid).Requests()) != 0 {
			t.Errorf("[B28] %s has %d opened mark(s) and made %d model call(s), want none: it never opens", mid, b.openedMarks(mid),
				len(b.probeOf(mid).Requests()))
		}
		if _, _, _, err := st.Read(t.Context(), session.ID(mid)); err == nil {
			t.Errorf("[B28] the store holds a file of %s, want none: it never opens", mid)
		}
		if _, _, rolls := b.countsOf(mid); rolls != 1 {
			t.Errorf("[B28] %d roll-up(s) of %s, want one, of nothing", rolls, mid)
		}
	})
}

// holdOpenStore is a closeCountStore whose Create of id is held at hold, as a
// minion's open makes its file (0089-MADR B5).
type holdOpenStore struct {
	*closeCountStore
	id   session.ID
	hold *holdAt
}

func (s *holdOpenStore) Create(ctx context.Context, h session.Header) (session.Log, error) {
	if h.ID == s.id {
		s.hold.at()
	}
	return s.closeCountStore.Create(ctx, h)
}

// runCancelWhileOpening: s2's open held inside its file's create, its node
// Opening; the user's cancel of s2; let go, the half-made file is closed once
// by the run's own close and rolled up, and the run ends by its cause,
// cancelled, with no model call (0089-MADR B5; PLB5). The record's hook
// beforeOpen is not in the tree (P5b replaced it by afterOpen, W1); the open
// is held in the store's create, as DF3's opening leg holds it.
func runCancelWhileOpening(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		st := &holdOpenStore{closeCountStore: newCloseCountStore(), id: "s2", hold: newHoldAt()}
		t.Cleanup(st.hold.release)
		b := newBG(t, "B5", Options{Store: st})
		b.minion("s2", llmtest.Text("must not run"))
		run := b.startRun(t, b.root, 1)
		<-st.hold.entered
		if n, ok := b.root.runs.Lookup("s2"); !ok || n.State != subagent.Opening {
			t.Fatalf("[B5] s2 is in state %v (held %v) while its file is made, want Opening", n.State, ok)
		}
		cancelMinion(t, b.a, "B5", "s2")
		st.hold.release()
		endedOnce(t, "B5", b, run, statusCancelled)
		if n := st.count("s2"); n != 1 {
			t.Errorf("[B5] s2's half-made file was closed %d time(s) at its end, want once", n)
		}
		if _, _, rolls := b.countsOf("s2"); rolls != 1 {
			t.Errorf("[B5] %d roll-up(s) of s2, want one, of its file", rolls)
		}
		if n := len(b.probeOf("s2").Requests()); n != 0 {
			t.Errorf("[B5] s2 made %d model call(s), want none", n)
		}
	})
}

// runCancelAfterFile: s2 held at the hook afterOpen, its file made and its
// opened mark not yet written; the user's cancel of s2; let go, its file is
// closed once and sealed, rolled up, and the run ends by its cause, cancelled,
// with no model call (0089-MADR B29; PLB29).
func runCancelAfterFile(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		st := newCloseCountStore()
		b := newBG(t, "B29", Options{Store: st})
		hold := newHoldAt()
		t.Cleanup(hold.release)
		b.a.afterOpen = func(id acp.SessionId) {
			if id == "s2" {
				hold.at()
			}
		}
		b.minion("s2", llmtest.Text("must not run"))
		run := b.startRun(t, b.root, 1)
		<-hold.entered
		cancelMinion(t, b.a, "B29", "s2")
		hold.release()
		endedOnce(t, "B29", b, run, statusCancelled)
		if n := st.count("s2"); n != 1 {
			t.Errorf("[B29] s2's file was closed %d time(s) at its end, want once", n)
		}
		if ms := b.session("s2"); ms == nil || !ms.sealed.Load() {
			t.Errorf("[B29] s2's session is not sealed at its end (live %v)", ms != nil)
		}
		if _, _, rolls := b.countsOf("s2"); rolls != 1 {
			t.Errorf("[B29] %d roll-up(s) of s2, want one, of its file", rolls)
		}
		if n := len(b.probeOf("s2").Requests()); n != 0 {
			t.Errorf("[B29] s2 made %d model call(s), want none", n)
		}
	})
}

// runPanicAfterEnd: a foreground minion's end is written, then a panic at the
// hook afterEndWritten reaches its run's top-level recover, which writes only
// the entries its written set lacks: none. The parent's file holds one
// roll-up and one end, and done closes once (0089-MADR B30, MR6; PLB30).
func runPanicAfterEnd(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		st, logs := newRollStore(), &syncBuffer{}
		f := rollRoot(t, "B30", st, logs)
		var hooked atomic.Int32
		f.a.afterEndWritten = func(*minionRun) {
			if hooked.Add(1) == 1 {
				panic("the hook after the end failed")
			}
		}
		f.mu.Lock()
		f.scripts["s2"] = llmtest.NewScript(llmtest.Text("done"))
		f.mu.Unlock()
		run := spawnMinion(t, "B30", f, f.root, minionJob("read"))
		synctest.Wait()
		if !chanClosed(run.Done()) {
			t.Fatal("[B30] s2's done is open once the bubble is still, want it closed")
		}
		entries := f.root.log.Entries()
		ends := 0
		for _, e := range entries {
			if isEndOf(e, "s2") {
				ends++
			}
		}
		if rolls := len(rollUpsOf(entries, "s2")); rolls != 1 || ends != 1 {
			t.Errorf("[B30,MR6] %d roll-up(s), %d end(s) of s2 after the panic past its end, want one of each: the recover writes only what is missing",
				rolls, ends)
		}
	})
}

// runPanicAtEndingWithChild: a foreground depth-1 run s2 with a foreground
// depth-2 child whose tool holds until its context ends; s2's model call is
// let go, and a panic is injected at s2's Ending entry, after the move that
// freezes its signal and before its join (the hook beforeMinionEnd, at the
// point the MADR's B30 names atEnding). s2's top-level recover stops the
// child first: onStop records CauseParentEnded on it while s2's context has
// not ended; the child ends cancelled, its end in s2's file before s2's
// roll-up in the root's; s2 ends failed "internal error", its roll-up and end
// once each, done closed (0089-MADR B30, B16, MR15 path 15; PLB30b).
func runPanicAtEndingWithChild(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var s2Run atomic.Pointer[minionRun]
		var childID atomic.Value // string
		var mu sync.Mutex
		var atStop []bool // per CauseParentEnded stop of the child: had s2's context ended
		hooks := &subagent.Hooks{OnStop: func(id string, c subagent.Cause, _ bool) {
			if want, _ := childID.Load().(string); want == "" || id != want || c != subagent.CauseParentEnded {
				return
			}
			r := s2Run.Load()
			mu.Lock()
			atStop = append(atStop, r != nil && r.ctx.Err() != nil)
			mu.Unlock()
		}}
		st := newRollStore()
		var order []string // "end <id>" and "roll-up <id>", across every file
		st.before = func(e session.Entry) {
			var end minionEnd
			switch {
			case e.CustomType == customMinionEnd && jsonx.Unmarshal(e.Data, &end) == nil:
				mu.Lock()
				order = append(order, "end "+end.Session)
				mu.Unlock()
			default:
				if m, ok := markOf(e); ok {
					mu.Lock()
					order = append(order, "roll-up "+m.Session)
					mu.Unlock()
				}
			}
		}
		b := newBG(t, "B30", Options{Store: st, treeHooks: hooks}, llmtest.Text("ok"))
		b.letTool(t)
		s2 := b.minion("s2", llmtest.Text("depth-1 done"))
		letS2 := s2.holdCall(1)
		t.Cleanup(letS2)
		var fired atomic.Bool
		b.a.beforeMinionEnd = func(r *minionRun) {
			if r.id == "s2" && fired.CompareAndSwap(false, true) {
				panic("a panic at s2's Ending entry")
			}
		}
		started, err := (&minionTask{a: b.a, parent: b.root}).Start(t.Context(), minionJob("read"), nil)
		if err != nil {
			t.Fatalf("[B30] start s2: %v", err)
		}
		run := started.(*minionRun)
		s2Run.Store(run)
		<-s2.reached(1)
		ms := b.session("s2")
		if ms == nil {
			t.Fatal("[B30] s2's session is not open while its call is held")
		}
		b.fallback = holdTurns() // the child's: its tool is the fixture's hold
		job := holdJob()
		job.Background, job.Report, job.Depth = false, nil, 2
		child, err := (&minionTask{a: b.a, parent: ms}).Start(t.Context(), job, nil)
		if err != nil {
			t.Fatalf("[B30] start the depth-2 child: %v", err)
		}
		childID.Store(child.Session())
		waitClosed(t, "B30", b.hold.entered, "the child's tool never began")
		letS2()
		waitClosed(t, "B30", run.Done(), "s2 never ended")
		waitRun(t, "B30", child)
		nodeEnded(t, "B30,BR72", b.root, child.Session())
		nodeEnded(t, "B30,BR72", b.root, "s2")
		synctest.Wait() // the rest of each tail
		if !fired.Load() {
			t.Fatal("[B30] the planted panic at s2's Ending entry never fired")
		}
		mu.Lock()
		stops, got := slices.Clone(atStop), slices.Clone(order)
		mu.Unlock()
		if len(stops) == 0 {
			t.Errorf("[B30,B16,MR15] onStop recorded no CauseParentEnded for the child %s after s2's panic at its Ending entry", child.Session())
		}
		for _, ended := range stops {
			if ended {
				t.Errorf("[B30,MR15] s2's context had ended when its child's signal closed with CauseParentEnded, want the child stopped first")
			}
		}
		if got := endStatuses(ms.log.Entries(), child.Session()); !slices.Equal(got, []string{string(statusCancelled)}) {
			t.Errorf("[B30,B16] s2's file holds the end(s) %q of its child %s, want one, cancelled", got, child.Session())
		}
		childEnd, parentRoll := slices.Index(got, "end "+child.Session()), slices.Index(got, "roll-up s2")
		if childEnd < 0 || parentRoll < 0 || childEnd > parentRoll {
			t.Errorf("[B30,E8] the appends ran %q: want the child %s's end before s2's roll-up", got, child.Session())
		}
		if o := run.Outcome(); o.Status != statusFailed || o.Err == nil || o.Err.Error() != "internal error" {
			t.Errorf("[B30] s2's outcome %+v, want failed internal error", o)
		}
		if ends, _, rolls := b.countsOf("s2"); ends != 1 || rolls != 1 {
			t.Errorf("[B30,MR6] %d end(s) and %d roll-up(s) of s2 in the root's file, want one of each", ends, rolls)
		}
	})
}
