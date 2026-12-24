package acpserver

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	"errors"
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
	"time"

	acp "github.com/maccavelli/acp-go-sdk2"

	"github.com/maccavelli/gobble-cli/acpext"
	"github.com/maccavelli/gobble-cli/compaction"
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
}

// nodeEnded waits until minion id's node has left root's tree: its own close
// has run, which comes after its Done and before its Tree.End (0089-MADR
// BR55).
func nodeEnded(t *testing.T, row string, root *liveSession, id string) {
	t.Helper()
	if !eventually(func() bool { _, live := root.runs.Lookup(id); return !live }) {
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
// after the run's cancel and R375's bound, when the run no longer reads its
// turn's result: the turn goroutine logs the panic's value and stack itself,
// once (B14, BR18's dated note: the review of P3 pass 1).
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
	run.Cancel()
	waitClosed(t, "BR18", run.Done(), "the run never ended at R375's bound")
	close(p.release) // the tool panics now, on the turn goroutine
	end := time.Now().Add(defectBound)
	spin(func() bool { return len(logLines(logs, "panic=boom")) > 0 || time.Now().After(end) })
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
// panic is logged once (BR18). It waits for the run's Done, not a hook.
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
	timer := time.AfterFunc(defectBound, release) // only a defect leaves the call held this long
	t.Cleanup(func() { timer.Stop(); release() })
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

// runClaimReleasedAtTurnEnd: a foreground run past R375's bound ends while its
// deaf turn runs on; the turn's claim is released only when that turn
// returns, and the run shows stopping until then (BR17, R465).
func runClaimReleasedAtTurnEnd(t *testing.T) {
	setCloseWait(t, 50*time.Millisecond)
	b := newBG(t, "BR17", Options{})
	s2 := b.minion("s2", llmtest.Text("late"))
	release, _ := deafBound(t, s2, 1)
	run := spawnMinion(t, "BR17", b.minionFixture, b.root, minionJob("read"))
	waitClosed(t, "BR17", s2.reached(1), "the minion's model call never began")
	run.Cancel()
	waitClosed(t, "BR17", run.Done(), "the run never ended at R375's bound")
	ms := b.session("s2")
	b.a.mu.Lock()
	idle := ms.idle
	b.a.mu.Unlock()
	if idle == nil || chanClosed(idle) {
		t.Error("[BR17] the turn's claim was released at the run's end, while its turn still ran")
	}
	if mr := b.a.trackedRun(b.root, "s2"); mr == nil || !mr.marked.Load() {
		t.Error("[BR17] the run past its bound is not followed as stopping while its turn runs")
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
	var ms *liveSession
	select {
	case ms = <-at:
	case <-time.After(defectBound):
		t.Fatal("[BR17] the run never reached its claim")
	}
	before := len(logEntries(ms))
	run.Cancel()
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
		if !eventually(run.isCancelled) {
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
		if n := b.a.claimsOf(ms); n != 0 {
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
	select {
	case ms := <-at:
		return ms, proceed
	case <-time.After(defectBound):
		t.Fatal("[BR17] the run never reached its claim")
		return nil, nil
	}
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
