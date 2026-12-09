package acpserver

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	acp "github.com/maccavelli/acp-go-sdk2"

	"github.com/maccavelli/gobble-cli/acpext"
	"github.com/maccavelli/gobble-cli/compaction"
	"github.com/maccavelli/gobble-cli/jsonx"
	"github.com/maccavelli/gobble-cli/llm"
	"github.com/maccavelli/gobble-cli/llm/llmtest"
	"github.com/maccavelli/gobble-cli/session"
	"github.com/maccavelli/gobble-cli/subagent"
	"github.com/maccavelli/gobble-cli/tool"
)

// ext sends the root an extension method.
func (b *bgFixture) ext(t *testing.T, row, method string, params map[string]any) {
	t.Helper()
	params["sessionId"] = string(b.root.id)
	if _, err := b.c.Client.CallExtension(t.Context(), method, params); err != nil {
		t.Fatalf("[%s] %s: %v", row, method, err)
	}
}

// cancelRoot sends the root session/cancel.
func (b *bgFixture) cancelRoot(t *testing.T, row string) {
	t.Helper()
	if err := b.c.Client.Cancel(t.Context(), acp.CancelNotification{SessionId: b.root.id}); err != nil {
		t.Fatalf("[%s] cancel: %v", row, err)
	}
}

// errBadRequest is a failure no retry takes: an HTTP 400.
var errBadRequest = &llm.APIError{Status: 400, Err: errors.New("scripted bad request")}

func errTurn() llmtest.Turn { return llmtest.Turn{Err: errBadRequest} }

// A report finishing while the parent's turn runs other calls enters at the
// loop's next poll, and the turn needs no wait (R83).
func deliverySteerMidTurn(t *testing.T) {
	b := newBG(t, "R83", Options{}, replyOf([3]string{"c1", "minion", `{"description":"look","prompt":"the task"}`}, [3]string{"h1", "hold", `{}`}), llmtest.Text("after"))
	b.minion("s2", llmtest.Text("found it"))
	done := b.promptAsync(t, "go")
	<-b.hold.entered
	spin(func() bool { return b.root.inbox.Pending() == 1 }) // the minion ended while the turn runs its other call
	close(b.hold.release)
	answered(t, "R83", done)
	req := b.request(t, "R83", "s1", 2)
	if got := lastText(req); !strings.Contains(got, `session="s2"`) || !strings.Contains(got, "found it") {
		t.Errorf("[R83] the request after the poll ends with %q, want s2's report", got)
	}
	if n := len(b.rootModel().Requests()); n != 2 {
		t.Errorf("[R83] the root made %d call(s), want 2: the turn needed no wait", n)
	}
}

// A turn that would end with a minion running waits, with no model call, and
// goes on with the report (R83, R144).
func deliveryTurnWaits(t *testing.T) {
	b := newBG(t, "R83", Options{}, bgCall("c1"), llmtest.Text("ok"), llmtest.Text("final"))
	release := b.minion("s2", llmtest.Text("found it")).holdCall(1)
	done := b.promptAsync(t, "go")
	b.waitsFor(t, "R83", done)
	if n := len(b.rootModel().Requests()); n != 2 {
		t.Errorf("[R83] the root made %d call(s) while it waited, want 2", n)
	}
	release()
	answered(t, "R83", done)
	if reports := reportsIn(b.request(t, "R83", "s1", 3)); len(reports) != 1 || !strings.Contains(reports[0], "found it") {
		t.Errorf("[R144] the request after the wait holds the reports %q, want s2's", reports)
	}
}

// A steer or a follow-up that comes while the turn waits ends the wait: the
// next model call holds it, and the turn waits again (R83, R426).
func deliveryWakes(method string) func(*testing.T) {
	return func(t *testing.T) {
		b := newBG(t, "R426", Options{}, bgCall("c1"), llmtest.Text("ok"), llmtest.Text("noted"), llmtest.Text("final"))
		release := b.minion("s2", llmtest.Text("found it")).holdCall(1)
		done := b.promptAsync(t, "go")
		b.waitsFor(t, "R426", done)
		b.ext(t, "R426", method, map[string]any{"message": "change course"})
		<-b.rootModel().reached(3)
		if got := lastText(b.request(t, "R426", "s1", 3)); got != "change course" {
			t.Errorf("[R426] the call after %s ends with %q, want it", method, got)
		}
		if b.root.inbox.Outstanding() != 1 {
			t.Errorf("[R426] the minion is not outstanding after the wake")
		}
		b.waitsFor(t, "R426", done) // the turn waits again
		release()
		answered(t, "R426", done)
		if reports := reportsIn(b.request(t, "R426", "s1", 4)); len(reports) != 1 {
			t.Errorf("[R426] the last call holds %d report(s), want 1: the turn waited again", len(reports))
		}
	}
}

// A steer that arrives before the loop waits is read, not lost: the turn does
// not end on it (R426).
func deliverySteerBeforeWait(t *testing.T) {
	b := newBG(t, "R426", Options{}, bgCall("c1"), llmtest.Text("ok"), llmtest.Text("noted"), llmtest.Text("final"))
	b.rootModel().onCall(2, func() { b.ext(t, "R426", "_gobble/steer", map[string]any{"message": "change course"}) })
	release := b.minion("s2", llmtest.Text("found it")).holdCall(1)
	done := b.promptAsync(t, "go")
	<-b.rootModel().reached(3)
	if got := lastText(b.request(t, "R426", "s1", 3)); got != "change course" {
		t.Errorf("[R426] the third call ends with %q, want the steer sent during the second", got)
	}
	release()
	answered(t, "R426", done)
}

// A depth-1 minion has an inbox of its own: its turn waits for the minion it
// started and reads its report (R83, step 2).
func deliveryDepth1Inbox(t *testing.T) {
	var b *bgFixture
	spawn := &spawnTool{start: func(ctx context.Context, call tool.Call) error {
		job := minionJob("read")
		job.Depth, job.Background, job.ParentCall = 2, true, call.ID
		job.Spec.Name = "general"
		job.Report = func(o subagent.Outcome) string { return subagent.Report(o, "general", "p/m", false) }
		_, err := (&minionRunner{a: b.a, parent: b.session("s2")}).Start(ctx, job, nil)
		return err
	}}
	b = newBG(t, "R83", Options{Subagents: SubagentLimits{MaxDepth: 2}, Tools: append(minionTestTools(), spawn)},
		minionCall("c1", ""), llmtest.Text("root done"))
	b.minion("s2", llmtest.ToolCall("sp1", "spawn", `{}`), llmtest.Text("waiting"), llmtest.Text("s2 done"))
	b.fallback = []llmtest.Turn{llmtest.Text("grandchild found it")} // whichever id the grandchild gets
	if _, err := prompt(t, b.c, b.root.id, "go"); err != nil {
		t.Fatalf("[R83] the root's prompt: %v", err)
	}
	reports := reportsIn(b.request(t, "R83", "s2", 3))
	if len(reports) != 1 || !strings.Contains(reports[0], "grandchild found it") {
		t.Errorf("[R83] the depth-1 minion's last request holds the reports %q, want its own minion's", reports)
	}
	if got := lastToolResult(b.request(t, "R83", "s1", 2)); !strings.Contains(got, "s2 done") {
		t.Errorf("[R83] the root's call result %q, want the depth-1 minion's report, which came after its own minion's", got)
	}
}

// spawnTool is a tool that starts what start says, for a test that has a
// minion start one.
type spawnTool struct {
	start func(context.Context, tool.Call) error
}

func (*spawnTool) Spec() tool.Spec {
	return tool.Spec{Name: "spawn", InputSchema: []byte(`{"type":"object"}`), Annotations: tool.Annotations{ReadOnlyHint: true}}
}

func (s *spawnTool) Run(ctx context.Context, call tool.Call, _ tool.Env) (tool.Result, error) {
	if err := s.start(ctx, call); err != nil {
		return tool.ErrorResult(err.Error()), nil
	}
	return tool.TextResult("spawned"), nil
}

// Reports pending at a poll enter one model call together, the user's
// steering last (R118).
func deliveryPendingReports(t *testing.T) {
	var calls [][3]string
	for _, id := range []string{"c1", "c2", "c3"} {
		calls = append(calls, [3]string{id, "minion", `{"description":"look","prompt":"the task"}`})
	}
	calls = append(calls, [3]string{"h1", "hold", `{}`})
	b := newBG(t, "R118", Options{}, replyOf(calls...), llmtest.Text("done"))
	for _, id := range []string{"s2", "s3", "s4"} {
		b.minion(id, llmtest.Text("report of "+id))
	}
	done := b.promptAsync(t, "go")
	<-b.hold.entered
	spin(func() bool { return b.root.inbox.Pending() == 3 })
	b.ext(t, "R118", "_gobble/steer", map[string]any{"message": "my last words"})
	close(b.hold.release)
	answered(t, "R118", done)
	req := b.request(t, "R118", "s1", 2)
	if n := len(b.rootModel().Requests()); n != 2 || len(reportsIn(req)) != 3 {
		t.Errorf("[R118] %d call(s), the second holding %d report(s); want one call holding all three", n, len(reportsIn(req)))
	}
	if got := lastText(req); got != "my last words" {
		t.Errorf("[R118] the call ends with %q, want the user's steering last", got)
	}
}

// A report pending when the parent compacts is no part of the summary's input;
// it enters after the compaction (R138).
func deliveryReportDuringCompaction(t *testing.T) {
	long := strings.Repeat("filler words to take up the context. ", 40)
	opts := Options{Settings: func(string) SessionSettings {
		return SessionSettings{Subagents: SubagentSettings{Enabled: true}, Compaction: compaction.Settings{ThresholdTokens: 50, KeepRecentTokens: 10}}
	}}
	b := newBG(t, "R138", opts, replyOf([3]string{"c1", "minion", `{"description":"look","prompt":"the task"}`}, [3]string{"h1", "hold", `{}`}),
		llmtest.Text("## Goal\nthe summary "+long), llmtest.Text("done"))
	b.minion("s2", llmtest.Text("REPORT-MARKER found it"))
	done := b.promptAsync(t, "go")
	<-b.hold.entered
	spin(func() bool { return b.root.inbox.Pending() == 1 })
	close(b.hold.release)
	answered(t, "R138", done)
	reqs := b.rootModel().Requests()
	if len(reqs) != 3 {
		t.Fatalf("[R138] the root made %d call(s), want 3: the turn, the summary, the turn after it", len(reqs))
	}
	if strings.Contains(strings.Join(requestTexts(reqs[1]), "\n"), "REPORT-MARKER") {
		t.Errorf("[R138] the summary's request holds the report")
	}
	if got := reportsIn(reqs[2]); len(got) != 1 || !strings.Contains(got[0], "REPORT-MARKER") {
		t.Errorf("[R138] the call after the compaction holds the reports %q, want the minion's", got)
	}
	// The report's delivering entry is written after the compaction's: the
	// summary's input, the file before the compaction, never held it.
	compacted, delivered := -1, -1
	for i, e := range b.root.log.Entries() {
		if e.Type == session.TypeCompaction {
			compacted = i
		}
		if _, ok := reportMarkOf(e); ok {
			delivered = i
		}
	}
	if compacted < 0 || delivered < compacted {
		t.Errorf("[R138] the compaction is entry %d and the report's delivery entry %d, want the delivery after the compaction", compacted, delivered)
	}
}

// A run's report, roll-up and end are appended whole while its parent's turn
// writes its own entries: its append holds the session's append lock, and the
// file's entries form one chain, each a child of the one before (R412).
func deliveryEntriesInterleave(t *testing.T) {
	st := newRollStore()
	entered, release := make(chan struct{}), make(chan struct{})
	st.mu.Lock()
	st.before = func(e session.Entry) {
		if e.CustomType == customMinionReport {
			close(entered)
			<-release
		}
	}
	st.mu.Unlock()
	b := newBG(t, "R412", Options{Store: st}, replyOf([3]string{"c1", "minion", `{"description":"look","prompt":"the task"}`}, [3]string{"h1", "hold", `{}`}),
		llmtest.Text("done"), llmtest.Text("done again"))
	b.minion("s2", llmtest.Text("found it"))
	done := b.promptAsync(t, "go")
	<-entered // the run's report is being appended: s2's turn has ended
	if b.root.appendMu.TryLock() {
		b.root.appendMu.Unlock()
		t.Error("[R412] the run's append is under way and the session's append lock is free")
	}
	close(release)
	<-b.hold.entered
	close(b.hold.release)
	answered(t, "R412", done)
	entries := b.root.log.Entries()
	for i := 1; i < len(entries); i++ {
		if entries[i].ParentID == nil || *entries[i].ParentID != entries[i-1].ID {
			t.Errorf("[R412] entry %d (%s) is not a child of the one before it: %v", i, entries[i].Type, entries[i].ParentID)
		}
	}
}

// A prompt while the turn waits is refused, and the waiting turn runs on
// (R400).
func deliveryPromptWhileWaiting(t *testing.T) {
	b := newBG(t, "R400", Options{}, bgCall("c1"), llmtest.Text("ok"), llmtest.Text("final"))
	release := b.minion("s2", llmtest.Text("found it")).holdCall(1)
	done := b.promptAsync(t, "go")
	b.waitsFor(t, "R400", done)
	_, err := prompt(t, b.c, b.root.id, "another")
	// G2's refusal as built, an invalid request (-32600): the record's row
	// words it -32602.
	if code, reason := rpcRefusal(t, "R400", err); code != -32600 || !strings.Contains(reason, "a prompt is already running") {
		t.Errorf("[R400] a prompt while the turn waits: %d %q, want -32600, a prompt is already running", code, reason)
	}
	release()
	answered(t, "R400", done)
}

func TestMinionDelivery_0076(t *testing.T) {
	t.Run("steer_mid_turn", deliverySteerMidTurn)
	t.Run("turn_waits", deliveryTurnWaits)
	t.Run("steer_wakes_wait", deliveryWakes("_gobble/steer"))
	t.Run("follow_up_wakes_wait", deliveryWakes("_gobble/follow_up"))
	t.Run("steer_before_wait", deliverySteerBeforeWait)
	t.Run("depth1_inbox", deliveryDepth1Inbox)
	t.Run("depth1_runs", deliveryDepth1Runs)
	t.Run("pending_reports_one_call", deliveryPendingReports)
	t.Run("report_during_compaction", deliveryReportDuringCompaction)
	t.Run("entries_interleave_replay", deliveryEntriesInterleave)
	t.Run("prompt_while_waiting_refused", deliveryPromptWhileWaiting)
}

// A background report is a user-role message holding R24's text, recorded as
// a queued message that carries the report's delivered mark (R27, R422).
func TestMinionReportMessage_0076(t *testing.T) {
	b := newBG(t, "R27", Options{}, bgCall("c1"), llmtest.Text("started"), llmtest.Text("saw it"))
	b.minion("s2", llmtest.Text("found it"))
	if _, err := prompt(t, b.c, b.root.id, "go"); err != nil {
		t.Fatalf("[R27] %v", err)
	}
	req := b.request(t, "R27", "s1", 3)
	last := req.Messages[len(req.Messages)-1]
	if last.Role != llm.RoleUser || !strings.HasPrefix(last.Content[0].Text, "<minion_report ") || !strings.Contains(last.Content[0].Text, "found it") {
		t.Errorf("[R27] the report reaches the model as %s %q, want a user message holding R24's text", last.Role, last.Content[0].Text)
	}
	var marked []reportMark
	for _, e := range b.root.log.Entries() {
		if m, ok := reportMarkOf(e); ok {
			marked = append(marked, m)
		}
	}
	if len(marked) != 1 || marked[0].Session != "s2" || marked[0].Report == "" {
		t.Errorf("[R27,R422] the entries that deliver a report carry the marks %+v, want one naming s2 and its report's entry", marked)
	}
}

var _ = slices.Contains[[]string]
var _ = jsonx.Marshal
var _ = acpext.MetaKey
