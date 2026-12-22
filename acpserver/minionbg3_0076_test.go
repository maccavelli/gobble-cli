package acpserver

import (
	"context"
	"log/slog"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	acp "github.com/maccavelli/acp-go-sdk2"

	"github.com/maccavelli/gobble-cli/acpclient/acptest"
	"github.com/maccavelli/gobble-cli/acpext"
	"github.com/maccavelli/gobble-cli/jsonx"
	"github.com/maccavelli/gobble-cli/llm"
	"github.com/maccavelli/gobble-cli/llm/llmtest"
	"github.com/maccavelli/gobble-cli/session"
	"github.com/maccavelli/gobble-cli/subagent"
)

// errAuthBad is a refused key, which marks its provider (0085-MADR S35).
var errAuthBad = &llm.APIError{Status: 401, Message: "bad key", Err: llm.ErrAuth}

// closed says ch is closed now.
func closed(ch <-chan struct{}) bool {
	select {
	case <-ch:
		return true
	default:
		return false
	}
}

// endsOf counts the entries of one kind for minion id in the root's file: its
// ends, its reports and its roll-ups.
func (b *bgFixture) countsOf(id string) (ends, reports, rolls int) {
	entries := b.root.log.Entries()
	for _, e := range customs[minionEnd](entries, customMinionEnd) {
		if e.Session == id {
			ends++
		}
	}
	for _, r := range b.reports() {
		if r.Session == id {
			reports++
		}
	}
	return ends, reports, len(rollUpsOf(entries, id))
}

// secondID is the id of the root's second minion, from its spawn entries: the
// fixture's counter gives it after a title or another session has taken one,
// or not.
func (b *bgFixture) secondID(t *testing.T) string {
	t.Helper()
	spawns := customs[minionSpawn](b.root.log.Entries(), customMinion)
	if len(spawns) < 2 {
		t.Fatalf("the root has %d spawn(s), want two", len(spawns))
	}
	return spawns[1].Session
}

// reportOf is minion id's report in the root's file.
func (b *bgFixture) reportOf(id string) (minionReport, bool) {
	for _, r := range b.reports() {
		if r.Session == id {
			return r, true
		}
	}
	return minionReport{}, false
}

// The parent's cancel cancels its tree: the minion ends cancelled before the
// response, with its report, roll-up and end (R84, R419).
func lifecycleCancelCancelsTree(t *testing.T) {
	b := newBG(t, "R84", Options{}, bgCall("c1"), llmtest.Text("ok"))
	s2 := b.minion("s2", llmtest.Text("never"))
	s2.holdCall(1)
	done := b.promptAsync(t, "go")
	b.waitsFor(t, "R84", done)
	<-s2.reached(1) // the minion's call is under way, held
	b.cancelRoot(t, "R84")
	r := answered(t, "R84", done)
	if r.resp.StopReason != acp.StopReasonCancelled {
		t.Errorf("[R84] the response is %q, want cancelled", r.resp.StopReason)
	}
	if !closed(s2.cancelled(1)) {
		t.Error("[R419,R446] the response came before the minion's model call was cancelled")
	}
	if got := b.ends()["s2"]; got != "cancelled" {
		t.Errorf("[R84,R446] the minion's end is %q, want cancelled", got)
	}
	if ends, reports, rolls := b.countsOf("s2"); ends != 1 || reports != 1 || rolls != 1 {
		t.Errorf("[R84] the minion has %d end(s), %d report(s) and %d roll-up(s), want one of each", ends, reports, rolls)
	}
	if rep, _ := b.reportOf("s2"); rep.Status != "cancelled" {
		t.Errorf("[R398,R446] the report's status is %q, want cancelled", rep.Status)
	}
}

// A turn that ends by an error leaves its minions running: the minion goes on
// to its own end, which the held response waits for (R84, R98).
func lifecycleErrorEndSurvives(t *testing.T) {
	b := newBG(t, "R84", Options{}, bgCall("c1"), errTurn())
	release := b.minion("s2", llmtest.Text("found it")).holdCall(1)
	done := b.promptAsync(t, "go")
	b.waitsFor(t, "R84", done)
	if run := b.a.trackedRun(b.root, "s2"); run == nil || run.ctx.Err() != nil {
		t.Error("[R84] the turn's error cancelled its minion")
	}
	release()
	r := <-done
	if r.err == nil {
		t.Error("[R98] the held response is not the turn's error")
	}
	if got := b.ends()["s2"]; got != "completed" {
		t.Errorf("[R84] the minion's end is %q, want completed: an error end leaves it running", got)
	}
}

// The response of a turn that ended by an error waits for its minions; the
// next prompt's first request holds their reports (R98).
func lifecycleErrorEndHoldsResponse(t *testing.T) {
	b := newBG(t, "R98", Options{}, bgCall("c1"), errTurn(), llmtest.Text("next"))
	release := b.minion("s2", llmtest.Text("found it")).holdCall(1)
	done := b.promptAsync(t, "go")
	b.waitsFor(t, "R98", done)
	release()
	if r := <-done; r.err == nil {
		t.Fatal("[R98] the response is not the turn's error")
	}
	if b.root.inbox.Pending() != 1 {
		t.Errorf("[R98] %d report(s) pending after the held response, want 1", b.root.inbox.Pending())
	}
	if _, err := prompt(t, b.c, b.root.id, "next"); err != nil {
		t.Fatalf("[R98] the next prompt: %v", err)
	}
	if got := reportsIn(b.request(t, "R98", "s1", 3)); len(got) != 1 || !strings.Contains(got[0], "found it") {
		t.Errorf("[R98] the next prompt's first request holds the reports %q, want the minion's", got)
	}
}

// A minion's question is forwarded while its parent's response is held
// (R98).
func lifecycleQuestionWhileHeld(t *testing.T) {
	h := newHoldFirst()
	ask := &askClient{ask: h.ask}
	b := newBGAsk(t, "R98", Options{}, ask, bgCall("c1"), errTurn())
	b.minion("s2", llmtest.ToolCall("w1", "write", `{"path":"s2.txt","content":"x"}`), llmtest.Text("done"))
	done := b.promptAsync(t, "go")
	<-h.first // the minion's question is at the client
	b.waitsFor(t, "R98", done)
	if b.root.inbox.Outstanding() != 1 {
		t.Error("[R98] the minion that asked is not outstanding")
	}
	close(h.release)
	if r := <-done; r.err == nil {
		t.Error("[R98] the held response is not the turn's error")
	}
	if qs := forwardedOf(ask.questions()); len(qs) != 1 || minionSession(qs[0]) != "s2" {
		t.Errorf("[R98] %d question(s) forwarded, want s2's", len(qs))
	}
}

// A cancel during the hold answers cancelled, with the outcome the turn had
// ended with in _meta.gobble.heldOutcome (R147).
func lifecycleCancelWhileHeld(t *testing.T) {
	b := newBG(t, "R147", Options{}, bgCall("c1"), errTurn())
	s2 := b.minion("s2", llmtest.Text("never"))
	s2.holdCall(1)
	done := b.promptAsync(t, "go")
	b.waitsFor(t, "R147", done)
	<-s2.reached(1)
	b.cancelRoot(t, "R147")
	r := answered(t, "R147", done)
	if r.resp.StopReason != acp.StopReasonCancelled {
		t.Errorf("[R147] the response is %q, want cancelled", r.resp.StopReason)
	}
	g, _ := jsonx.Member[map[string]any](r.resp.Meta, gobble)
	held, ok := jsonx.Member[acpext.HeldOutcome](g, metaHeld)
	if !ok || held.Error == nil || !strings.Contains(held.Error.Error, "scripted bad request") {
		t.Errorf("[R147] _meta.gobble.heldOutcome is %+v (found %v), want the turn's error", held, ok)
	}
	if !closed(s2.cancelled(1)) {
		t.Error("[R147,R446] the minion's model call was not cancelled before the response")
	}
}

// A turn that would end at max_tokens waits for its minions, and its cut
// notice goes once, before the report's message; the repeated-call guard's
// halt holds instead (R418).
func lifecycleMaxTokensWaits(t *testing.T) {
	cut := llmtest.Turn{Events: []llm.Event{llm.TextDelta{Text: "Let me read it."},
		llm.Warning{Kind: "tool_call_cut", Model: "m", Detail: "the output limit cut call 1 (read)"},
		llm.Usage{InputTokens: 3, OutputTokens: 2}, llm.Done{StopReason: llm.StopMaxTokens}}}
	b := newBG(t, "R418", Options{}, bgCall("c1"), cut, llmtest.Text("final"))
	release := b.minion("s2", llmtest.Text("found it")).holdCall(1)
	done := b.promptAsync(t, "go")
	b.waitsFor(t, "R418", done)
	release()
	r := answered(t, "R418", done)
	if r.resp.StopReason != acp.StopReasonEndTurn {
		t.Errorf("[R418] the turn ended %q, want end_turn after the wait", r.resp.StopReason)
	}
	chunks := agentChunks(b.outer)
	var notices []int
	for i, c := range chunks {
		if strings.Contains(c, "hit the output limit while writing a tool call") {
			notices = append(notices, i)
		}
	}
	if len(notices) != 1 || chunks[0] != "Let me read it." || chunks[len(chunks)-1] != "final" {
		t.Errorf("[R418] the agent's messages %q, want the reply, the cut notice once, then the turn's last reply", chunks)
	}
}

func lifecycleHaltHolds(t *testing.T) {
	read := `{"path":"nothing.txt"}`
	b := newBG(t, "R418", Options{}, bgCall("c1"), replyOf([3]string{"a", "read", read}, [3]string{"b", "read", read}, [3]string{"c", "read", read}),
		llmtest.Text("never"))
	// The guard's question is refused once the minion has started: the turn halts.
	b.rootModel().onCall(2, func() { b.outer.Allow = false })
	release := b.minion("s2", llmtest.Text("found it")).holdCall(1)
	done := b.promptAsync(t, "go")
	b.waitsFor(t, "R418", done)
	release()
	r := answered(t, "R418", done)
	if r.resp.StopReason != acp.StopReasonEndTurn {
		t.Errorf("[R418] the halted turn ended %q, want end_turn", r.resp.StopReason)
	}
	if n := len(b.rootModel().Requests()); n != 2 {
		t.Errorf("[R418] the root made %d call(s), want 2: a halt holds and makes no call for the report", n)
	}
	if b.root.inbox.Pending() != 1 {
		t.Errorf("[R418] %d report(s) pending, want the minion's, for the next prompt", b.root.inbox.Pending())
	}
}

// The turn's cancel waits for a minion that ignores it, up to closeWait; the
// claim then ends it interrupted, with its report, roll-up so far and end,
// and the call completes with the report (R419, R416).
func lifecycleCancelWaitsBounded(t *testing.T) {
	setCloseWait(t, 1)
	b := newBG(t, "R419", Options{}, bgCall("c1"), llmtest.Text("ok"))
	s2 := b.minion("s2", llmtest.Text("late"))
	release := s2.holdDeaf(1)
	defer release()
	done := b.promptAsync(t, "go")
	b.waitsFor(t, "R419", done)
	<-s2.reached(1)
	b.cancelRoot(t, "R419")
	r := answered(t, "R419", done)
	if r.resp.StopReason != acp.StopReasonCancelled {
		t.Errorf("[R419] the response is %q, want cancelled", r.resp.StopReason)
	}
	if got := b.ends()["s2"]; got != statusInterrupted {
		t.Errorf("[R419] the minion's end is %q, want interrupted at the expiry", got)
	}
	if rep, ok := b.reportOf("s2"); !ok || rep.Status != statusInterrupted {
		t.Errorf("[R419] the minion's report is %+v, want one, interrupted", rep)
	}
	if ups := rollUpsOf(b.root.log.Entries(), "s2"); len(ups) != 1 {
		t.Errorf("[R419] %d roll-up(s), want one so far", len(ups))
	} else if est, _ := usageFlags(ups[0].Usage); !est {
		t.Error("[R137] the roll-up of a minion past the wait is not estimated")
	}
	if b.root.out.isHeld("c1") {
		t.Error("[R91] the minion's call is still open after the response")
	}
}

// A minion's real end after the claim at the expiry is dropped: no second
// report, roll-up or end (R416, R419).
func lifecycleRealEndAfterExpiry(t *testing.T) {
	setCloseWait(t, 1)
	b := newBG(t, "R419", Options{}, bgCall("c1"), llmtest.Text("ok"))
	s2 := b.minion("s2", llmtest.Text("late"))
	release := s2.holdDeaf(1)
	done := b.promptAsync(t, "go")
	b.waitsFor(t, "R419", done)
	<-s2.reached(1)
	b.cancelRoot(t, "R419")
	answered(t, "R419", done)
	release() // the minion ends for real, after its end was written
	b.untracked(t, "s2")
	if ends, reports, rolls := b.countsOf("s2"); ends != 1 || reports != 1 || rolls != 1 {
		t.Errorf("[R419,R416] %d end(s), %d report(s), %d roll-up(s) after the real end, want one of each", ends, reports, rolls)
	}
	if b.root.inbox.Outstanding() != 0 || b.root.inbox.Pending() != 1 {
		t.Errorf("[R425] Outstanding %d, pending %d, want 0 and the one report", b.root.inbox.Outstanding(), b.root.inbox.Pending())
	}
}

// A deaf minion expired by the claim stays tracked until its real end, and
// fork and clone of it stay refused until then (R419, Q197). Restated by
// 0089-MADR BR34: the claim no longer gives its slot back, so with
// MaxConcurrent 1 the next background call's minion waits, queued in the
// tree, with no model call while the expired minion's turn is held, and
// starts once that turn ends.
func lifecycleExpiryFreesSlot(t *testing.T) {
	setCloseWait(t, 1)
	b := newBG(t, "R419", Options{Subagents: SubagentLimits{MaxConcurrent: 1}},
		bgCall("c1"), llmtest.Text("ok"), bgCall("c2"), llmtest.Text("started"), llmtest.Text("final"))
	s2 := b.minion("s2", llmtest.Text("late"))
	release := s2.holdDeaf(1)
	defer release()
	done := b.promptAsync(t, "go")
	b.waitsFor(t, "R419", done)
	<-s2.reached(1)
	b.cancelRoot(t, "R419")
	answered(t, "R419", done)
	if b.a.trackedRun(b.root, "s2") == nil {
		t.Fatal("[R419] the expired minion is no longer tracked while its run goes on")
	}
	for _, method := range []string{"_gobble/fork", "_gobble/clone"} {
		_, err := b.c.Client.CallExtension(t.Context(), method, map[string]any{"sessionId": "s2", "entryId": "x"})
		if code, reason := rpcRefusal(t, "R419", err); code != -32602 || !strings.Contains(reason, "whose run is in progress") {
			t.Errorf("[R419] %s of the expired minion: %d %q, want -32602, in progress", method, code, reason)
		}
	}
	next := b.promptAsync(t, "again")
	var second string
	for end := time.Now().Add(30 * time.Second); second == "" && time.Now().Before(end); {
		if spawns := customs[minionSpawn](b.root.log.Entries(), customMinion); len(spawns) >= 2 {
			second = spawns[1].Session
		}
		runtime.Gosched()
		time.Sleep(50 * time.Microsecond)
	}
	if second == "" {
		t.Fatal("[R419,R464] the next background call wrote no spawn")
	}
	// Its node is queued behind the held turn, whose place returns only at
	// its node's End (BR34): the wait is the pool's, decided by no timer.
	if n, ok := b.root.runs.Lookup(second); !ok || n.State != subagent.Queued {
		t.Errorf("[R419,BR34] the next minion's node %+v (held %v), want it Queued while the expired minion's turn is held", n, ok)
	}
	if got := len(b.probeOf(second).Requests()); got != 0 {
		t.Errorf("[R419,BR34] the next minion made %d model call(s) while the expired minion's turn is held, want none", got)
	}
	release()
	started := false
	for end := time.Now().Add(30 * time.Second); !started && time.Now().Before(end); {
		started = len(b.probeOf(second).Requests()) > 0
		runtime.Gosched()
		time.Sleep(50 * time.Microsecond)
	}
	if !started {
		t.Fatal("[R419,BR34] the next background call did not start once the expired minion's turn ended")
	}
	answered(t, "R419", next)
	b.untracked(t, "s2")
}

// A minion waiting for a slot when its parent's turn is cancelled never
// starts: no model call, an end cancelled and a zero roll-up (R402).
func lifecycleCancelDropsQueued(t *testing.T) {
	b := newBG(t, "R402", Options{Subagents: SubagentLimits{MaxConcurrent: 1}}, replyOf(
		[3]string{"c1", "minion", `{"description":"first","prompt":"the task"}`}, [3]string{"c2", "minion", `{"description":"second","prompt":"the task"}`}),
		llmtest.Text("ok"))
	s2 := b.minion("s2", llmtest.Text("never"))
	s2.holdCall(1)
	b.fallback = []llmtest.Turn{llmtest.Text("must not run")}
	done := b.promptAsync(t, "go")
	<-b.rootModel().reached(2) // both calls returned: the second minion is queued behind s2
	b.waitsFor(t, "R402", done)
	queued := b.secondID(t)
	s3 := b.probeOf(queued)
	if b.session(acp.SessionId(queued)) != nil {
		t.Error("[R124] the queued minion's session is open before it has a slot")
	}
	b.cancelRoot(t, "R402")
	answered(t, "R402", done)
	if n := len(s3.Requests()); n != 0 {
		t.Errorf("[R402] the queued minion made %d model call(s) after its parent's cancel", n)
	}
	if got := b.ends(); got[queued] != "cancelled" || got["s2"] != "cancelled" {
		t.Errorf("[R402,R446] the ends are %v, want both cancelled", got)
	}
	if ends, reports, rolls := b.countsOf(queued); ends != 1 || reports != 1 || rolls != 1 {
		t.Errorf("[R402] the queued minion has %d end(s), %d report(s), %d roll-up(s), want one of each", ends, reports, rolls)
	}
	if ups := rollUpsOf(b.root.log.Entries(), queued); len(ups) == 1 && ups[0].Usage.TotalTokens != 0 {
		t.Errorf("[R402] the queued minion's roll-up counts %d tokens, want none", ups[0].Usage.TotalTokens)
	}
}

// A cancel's _meta.gobble.cleared holds the user's queued text only; the
// reports stay for the next prompt (R397, R398).
func lifecycleClearedHoldsNoReport(t *testing.T) {
	b := newBG(t, "R397", Options{}, replyOf([3]string{"c1", "minion", `{"description":"look","prompt":"the task"}`}, [3]string{"h1", "hold", `{}`}),
		llmtest.Text("never"), llmtest.Text("next"))
	b.minion("s2", llmtest.Text("found it"))
	done := b.promptAsync(t, "go")
	<-b.hold.entered
	spin(func() bool { return b.root.inbox.Pending() == 1 })
	// The follow-up comes while the turn runs a call: nothing reads it before the cancel.
	b.ext(t, "R397", "_gobble/follow_up", map[string]any{"message": "later please"})
	b.cancelRoot(t, "R397")
	r := answered(t, "R397", done)
	g, _ := jsonx.Member[map[string]any](r.resp.Meta, gobble)
	cleared, _ := jsonx.Member[map[string]any](g, "cleared")
	if got, _ := cleared["followUp"].([]any); len(got) != 1 || got[0] != "later please" {
		t.Errorf("[R397] cleared holds %v, want the follow-up only", cleared)
	}
	if b.root.inbox.Pending() != 1 {
		t.Errorf("[R397] %d report(s) pending after the cancel, want the cancelled minion's", b.root.inbox.Pending())
	}
	if _, err := prompt(t, b.c, b.root.id, "next"); err != nil {
		t.Fatalf("[R398] the next prompt: %v", err)
	}
	if got := reportsIn(b.request(t, "R398", "s1", 2)); len(got) != 1 || !strings.Contains(got[0], "found it") {
		t.Errorf("[R398] the next prompt's first request holds the reports %q, want the minion's, once", got)
	}
}

// A turn's updates end with its response: a minion that ends after the claim
// at the expiry sends nothing (ACP-22).
func lifecycleNoneAfterResponse(t *testing.T) {
	setCloseWait(t, 1)
	b := newBG(t, "ACP-22", Options{}, bgCall("c1"), llmtest.Text("ok"), llmtest.Text("second turn"))
	s2 := b.minion("s2", llmtest.Text("late"))
	release := s2.holdDeaf(1)
	done := b.promptAsync(t, "go")
	b.waitsFor(t, "ACP-22", done)
	<-s2.reached(1)
	b.cancelRoot(t, "ACP-22")
	answered(t, "ACP-22", done)
	if !b.root.out.isSealed() {
		t.Error("[ACP-22] the turn's updates are not sealed at its response")
	}
	// Late progress of the minion's call, as its real end brings, goes
	// nowhere: it is sent through the sealed updates.
	before := len(b.outer.Updates())
	b.root.out.progress(tool0("c9"), progress0("late step"))
	release()
	b.untracked(t, "s2")
	if _, err := prompt(t, b.c, b.root.id, "again"); err != nil { // a round trip: what was sent has arrived
		t.Fatalf("[ACP-22] %v", err)
	}
	for _, u := range b.outer.Updates()[before:] {
		if tc := u.Update.ToolCallUpdate; tc != nil && tc.ToolCallId == "c9" {
			t.Errorf("[ACP-22] an update for the call arrived after the response: %+v", tc)
		}
	}
}

// The provider's mark is set at the turn's error, before the hold; neither
// the held response nor its cancel clears it (R407).
func lifecycleHeldErrorMarksFirst(t *testing.T) {
	b := newBG(t, "R407", Options{}, bgCall("c1"), llmtest.Turn{Err: errAuthBad})
	s2 := b.minion("s2", llmtest.Text("never"))
	s2.holdCall(1)
	done := b.promptAsync(t, "go")
	b.waitsFor(t, "R407", done)
	<-s2.reached(1)
	marked := func() bool {
		b.a.marksMu.Lock()
		defer b.a.marksMu.Unlock()
		_, ok := b.a.marks["p"]
		return ok
	}
	if !marked() {
		t.Error("[R407] the turn is held and its provider is not marked yet")
	}
	b.cancelRoot(t, "R407")
	answered(t, "R407", done)
	if !marked() {
		t.Error("[R407] the held response's cancel cleared the provider's mark")
	}
}

// A turn ended by a failed append holds its response as an error end does
// (R98, R423).
func lifecycleAppendFailureHolds(t *testing.T) {
	st := newRollStore()
	st.set(func(e session.Entry) bool {
		return e.Type == session.TypeMessage && e.Message != nil && e.Message.Role == session.RoleToolResult
	}, "")
	b := newBG(t, "R423", Options{Store: st}, bgCall("c1"), llmtest.Text("never"))
	release := b.minion("s2", llmtest.Text("found it")).holdCall(1)
	done := b.promptAsync(t, "go")
	b.waitsFor(t, "R423", done)
	release()
	if r := <-done; r.err == nil {
		t.Error("[R423] the held response is not the append's error")
	}
	if ends, _, _ := b.countsOf("s2"); ends != 1 {
		t.Errorf("[R423] the minion has %d end(s) at the response, want its own", ends)
	}
}

// closeRows are the rows a close's entries answer to: it writes them (R137), as
// a claimant of the run's end (R416), for Agent.Close alike (R417), deepest
// first (R421), over the link's tracked runs (R429).
const closeRows = "R137,R416,R417,R419,R421,R429"

// oneEndRows are the rows a run's one end answers to after a claimant wrote it: the
// goroutine's real end writes none (R416, R419), and the run is untracked then (R459).
const oneEndRows = "R416,R419,R459"

// bothRows are the rows of a run's one end when the close claimed it and the goroutine's real end came after.
const bothRows = closeRows + "," + oneEndRows

// closing sends the root's close on a goroutine of its own and returns what
// waits for its answer, so that a test can let a held call go once the close
// has written its entries: a link whose turn is still held takes 10 s to close.
func (b *bgFixture) closing(t *testing.T, row string) (wait func()) {
	t.Helper()
	done := make(chan error, 1)
	go func() {
		_, err := b.c.Client.CloseSession(context.WithoutCancel(t.Context()), acp.CloseSessionRequest{SessionId: b.root.id})
		done <- err
	}()
	return func() {
		if err := <-done; err != nil {
			t.Errorf("[%s] close the root: %v", row, err)
		}
	}
}

// awaitEnd waits until minion id's end is in the root's file, which a close
// writes before its answer, failing the test, tagged rows, after a bound that
// decides nothing else when it is not.
func (b *bgFixture) awaitEnd(t *testing.T, id, rows string) {
	t.Helper()
	end := time.Now().Add(20 * time.Second)
	spin(func() bool { n, _ := b.endsOf(id); return n >= 1 || time.Now().After(end) })
	if n, _ := b.endsOf(id); n == 0 {
		t.Fatalf("[%s] the close wrote no end of minion %s", rows, id)
	}
}

// closeFixture is a root whose run s2 is held by a deaf model call, started
// outside any turn, so that only a close reaches it, in the mode fg says: a
// foreground run, whose goroutine's bound (R375) is an hour, or a background
// one. The close's own deadline has run out by the time it is sent.
func closeFixture(t *testing.T, row string, opts Options, fg bool) (b *bgFixture, run *minionRun, release func()) {
	t.Helper()
	b = newBG(t, row, opts, llmtest.Text("ok"))
	s2 := b.minion("s2", llmtest.Text("late"))
	release, _ = deafBound(t, s2, 1)
	if fg {
		setCloseWait(t, time.Hour) // the foreground goroutine reads it at its start
		run = spawnMinion(t, row, b.minionFixture, b.root, minionJob("read")).(*minionRun)
	} else {
		run = b.startRun(t, b.root, 1)
	}
	<-s2.reached(1)
	setCloseWait(t, 1)
	return b, run, release
}

// A close ends a minion that has not ended within closeWait: its end
// interrupted and its roll-up so far, estimated, are in the parent's file
// before it closes, and a background run's report too (R137, R417).
func lifecycleCloseWaitExpired(fg bool) func(*testing.T) {
	return func(t *testing.T) {
		b, run, release := closeFixture(t, "R137", Options{}, fg)
		closing := b.closing(t, "R137")
		b.awaitEnd(t, "s2", closeRows)
		release() // let go once the close has claimed the run: the link then closes at once
		closing()
		if n, status := b.endsOf("s2"); n != 1 || status != statusInterrupted {
			t.Errorf("["+closeRows+"] the parent's file holds %d end(s), the last %q, want one, interrupted", n, status)
		}
		ups := rollUpsOf(b.root.log.Entries(), "s2")
		if len(ups) != 1 {
			t.Fatalf("["+closeRows+"] %d roll-up(s), want one so far", len(ups))
		}
		if est, _ := usageFlags(ups[0].Usage); !est {
			t.Error("[" + closeRows + "] the roll-up of a minion the close ended is not estimated")
		}
		wantReports := 1
		if fg {
			wantReports = 0 // R413: a foreground run writes no report
		}
		if got := len(b.reports()); got != wantReports {
			t.Errorf("["+closeRows+"] %d report(s), want %d", got, wantReports)
		}
		release()
		waitRun(t, "R137", run) // a background run's Done closed at the claim; a foreground's when its goroutine returns
	}
}

// The close and the run's own goroutine write one end between them: the
// goroutine's real end, coming after the close claimed the run, writes none
// (R416).
func lifecycleCloseVsGoroutine(fg bool) func(*testing.T) {
	return func(t *testing.T) {
		logs := &syncBuffer{}
		b := newBG(t, "R416", Options{Logger: slog.New(slog.NewTextHandler(logs, nil))}, llmtest.Text("ok"))
		s2 := b.minion("s2", llmtest.Text("late"))
		release, _ := deafBound(t, s2, 1)
		ended := make(chan struct{})
		var once sync.Once
		b.a.afterRunEnd = func(*minionRun) { once.Do(func() { close(ended) }) }
		var run *minionRun
		if fg {
			setCloseWait(t, time.Hour)
			run = spawnMinion(t, "R416", b.minionFixture, b.root, minionJob("read")).(*minionRun)
		} else {
			run = b.startRun(t, b.root, 1)
		}
		<-s2.reached(1)
		setCloseWait(t, 1)
		closing := b.closing(t, "R416")
		b.awaitEnd(t, "s2", closeRows)
		release() // the minion's turn ends for real, after the close's claim
		closing()
		if fg {
			waitRun(t, "R416", run)
		} else {
			<-ended
		}
		wantReports := 1
		if fg {
			wantReports = 0
		}
		if ends, reports, rolls := b.countsOf("s2"); ends != 1 || reports != wantReports || rolls != 1 {
			t.Errorf("["+bothRows+"] %d end(s), %d report(s), %d roll-up(s) after the real end, want 1, %d and 1: the goroutine writes none", ends, reports, rolls, wantReports)
		}
		if _, status := b.endsOf("s2"); status != statusInterrupted {
			t.Errorf("["+bothRows+"] the end is %q, want the close's, interrupted", status)
		}
		// The goroutine that lost the claim says so, once, naming the minion, in either mode.
		const dropped = "its end came after an earlier claimant wrote it"
		var warns int
		for line := range strings.SplitSeq(logs.String(), "\n") {
			if strings.Contains(line, dropped) && strings.Contains(line, "session=s2") {
				warns++
			}
		}
		if warns != 1 {
			t.Errorf("["+bothRows+"] %d warning(s) naming minion s2 for the dropped end, want exactly one (fg=%v): %s", warns, fg, logs.String())
		}
	}
}

// A close cancels a minion and waits for it: a cancel it can obey ends cancelled,
// with its report, roll-up and end in the parent's file before the close
// answers, whatever closeWait (R84, R421).
func lifecycleCloseCancelsAndWaits(t *testing.T) {
	b := newBG(t, "R84", Options{}, llmtest.Text("ok"))
	s2 := b.minion("s2", llmtest.Text("never"))
	s2.holdCall(1)
	b.startRun(t, b.root, 1)
	<-s2.reached(1)
	b.closeRoot(t, "R84")
	if !closed(s2.cancelled(1)) {
		t.Error("[R84] the close answered before the minion's model call was cancelled")
	}
	if ends, reports, rolls := b.countsOf("s2"); ends != 1 || reports != 1 || rolls != 1 {
		t.Errorf("[R84] %d end(s), %d report(s), %d roll-up(s), want one of each", ends, reports, rolls)
	}
	if _, status := b.endsOf("s2"); status != "cancelled" {
		t.Errorf("[R84] the end is %q, want cancelled: the close cancelled it and waited for it", status)
	}
}

// Agent.Close gives a minion still running its end and its estimated roll-up
// before its parent's file closes, as session/close does (R417).
func lifecycleAgentCloseWritesEntries(t *testing.T) {
	st := newRollStore()
	st.afterClose = true // an entry written after its file closed is lost
	setCloseWait(t, 1)
	b := newBG(t, "R417", Options{Store: st, Logger: slog.New(slog.DiscardHandler)}, llmtest.Text("ok"))
	s2 := b.minion("s2", llmtest.Text("late"))
	release, _ := deafBound(t, s2, 1)
	b.startRun(t, b.root, 1)
	<-s2.reached(1)
	closing := make(chan error, 1)
	go func() { closing <- b.a.Close() }()
	end := time.Now().Add(20 * time.Second) // a bound for a defect to fail at, never for a pass
	spin(func() bool {                      // the end is in the store: the entries come before the file closes
		for _, e := range customs[minionEnd](storedEntries(t, st, "s1"), customMinionEnd) {
			if e.Session == "s2" {
				return true
			}
		}
		return time.Now().After(end)
	})
	release()
	if err := <-closing; err != nil {
		t.Logf("["+closeRows+"] the Agent's close: %v", err) // the held turn ends with the link
	}
	entries := storedEntries(t, st, "s1")
	var status string
	for _, e := range customs[minionEnd](entries, customMinionEnd) {
		if e.Session == "s2" {
			status = e.Status
		}
	}
	if status != statusInterrupted {
		t.Errorf("["+closeRows+"] the parent's file holds the end %q for the minion, want interrupted before it closed", status)
	}
	if ups := rollUpsOf(entries, "s2"); len(ups) != 1 {
		t.Errorf("["+closeRows+"] %d roll-up(s) in the parent's file, want one", len(ups))
	}
}

// A depth-2 run's end and roll-up are in its depth-1 parent's file before that
// parent's roll-up reads it: the roll-up of the depth-1 run goes up to the last
// entry of its file (R421).
func lifecycleCloseDeepestFirst(t *testing.T) {
	setCloseWait(t, 1)
	b := newBG(t, "R421", Options{Subagents: SubagentLimits{MaxDepth: 2}}, llmtest.Text("ok"))
	s2 := b.minion("s2", llmtest.Text("late"))
	grand := newProbe(llmtest.Text("later"))
	b.mu.Lock()
	b.probes["s3"], b.probes["s4"] = grand, grand // the depth-2 minion's id, whichever the counter gives
	b.mu.Unlock()
	releaseOne, _ := deafBound(t, s2, 1)
	releaseTwo, _ := deafBound(t, grand, 1)
	b.startRun(t, b.root, 1)
	<-s2.reached(1)
	kid := b.startRun(t, b.session("s2"), 2)
	<-grand.reached(1)
	closing := b.closing(t, "R421")
	b.awaitEnd(t, "s2", closeRows)
	mine := storedEntries(t, b.a.store, "s2") // before the held call is let go, which writes to the file too
	releaseTwo()
	releaseOne()
	closing()
	var kidEnd bool
	for _, e := range customs[minionEnd](mine, customMinionEnd) {
		kidEnd = kidEnd || e.Session == string(kid.id)
	}
	if !kidEnd {
		t.Error("[" + closeRows + "] the depth-1 minion's file holds no end of its own minion")
	}
	ups := rollUpsOf(b.root.log.Entries(), "s2")
	if len(ups) != 1 {
		t.Fatalf("["+closeRows+"] %d roll-up(s) of the depth-1 minion, want one", len(ups))
	}
	m, _ := markOf(ups[0])
	if last := mine[len(mine)-1].ID; m.UpTo != last {
		t.Errorf("["+closeRows+"] the depth-1 roll-up goes up to entry %q, want %q, the last of its file: the depth-2 entries were written after it", m.UpTo, last)
	}
}

// A close ends a queued run too: it never starts, and its end is written
// (R429).
func lifecycleCloseDropsQueued(t *testing.T) {
	setCloseWait(t, 1)
	b := newBG(t, "R429", Options{Subagents: SubagentLimits{MaxConcurrent: 1}}, llmtest.Text("ok"))
	s2 := b.minion("s2", llmtest.Text("late"))
	b.fallback = []llmtest.Turn{llmtest.Text("must not run")}
	release, _ := deafBound(t, s2, 1)
	b.startRun(t, b.root, 1)
	queued := b.startRun(t, b.root, 1)
	<-s2.reached(1)
	id := queued.Session()
	if b.session(acp.SessionId(id)) != nil {
		t.Fatal("[R429] the queued minion's session is open before it has a slot")
	}
	closing := b.closing(t, "R429")
	b.awaitEnd(t, id, closeRows)
	b.awaitEnd(t, "s2", closeRows)
	release()
	closing()
	if n, status := b.endsOf(id); n != 1 || (status != "cancelled" && status != statusInterrupted) {
		t.Errorf("["+closeRows+"] the queued minion has %d end(s), the last %q, want one, written by the close", n, status)
	}
	if n := len(b.probeOf(id).Requests()); n != 0 {
		t.Errorf("[R429] the queued minion made %d model call(s): it started after the close", n)
	}
}

// A root closed and loaded again in this process, while its minion's turn runs
// on past the close, gets no second roll-up or end: the end the close wrote
// makes the reconciliation skip it (R406).
func lifecycleReloadAfterClose(t *testing.T) {
	st := newRollStore()
	setCloseWait(t, 1)
	b := newBG(t, "R406", Options{Store: st}, llmtest.Text("ok"), llmtest.Text("next"))
	s2 := b.minion("s2", llmtest.Text("late"))
	release, _ := deafBound(t, s2, 1)
	b.startRun(t, b.root, 1)
	<-s2.reached(1)
	closing := b.closing(t, "R406")
	b.awaitEnd(t, "s2", closeRows+",R406")
	release()
	closing()
	loadRoot(t, "R406", b.c, rootCwd(t, st))
	if _, err := prompt(t, b.c, "s1", "next"); err != nil {
		t.Fatalf("[R406] the reloaded root's prompt: %v", err)
	}
	entries := storedEntries(t, st, "s1")
	var ends int
	for _, e := range customs[minionEnd](entries, customMinionEnd) {
		if e.Session == "s2" {
			ends++
		}
	}
	if rolls := len(rollUpsOf(entries, "s2")); rolls != 1 || ends != 1 {
		t.Errorf("[R406,R416,R419] %d roll-up(s) and %d end(s) of the minion after the reload's prompt, want one of each", rolls, ends)
	}
}

// A minion's update after its run ended is dropped, and its question after its
// root closed is answered cancelled, unsent (R409).
func lifecycleLateUpdateDropped(t *testing.T) {
	b := newBG(t, "R409", Options{}, llmtest.Text("ok"))
	b.minion("s2", llmtest.Text("done"))
	run := b.startRun(t, b.root, 1)
	waitRun(t, "R409", run)
	b.untracked(t, "s2")
	l := b.link()
	calls := func() int { run.mu.Lock(); defer run.mu.Unlock(); return run.calls }
	before := calls()
	if err := l.client.SessionUpdate(t.Context(), acp.SessionNotification{SessionId: "s2",
		Update: acp.StartToolCall("late", "late step", acp.WithStartKind(acp.ToolKindRead))}); err != nil {
		t.Fatalf("[R409] the update: %v", err)
	}
	if after := calls(); after != before {
		t.Errorf("[R409] the ended run counted %d tool call(s) after an update, want %d: it is dropped", after, before)
	}
	b.closeRoot(t, "R409")
	resp, err := l.client.RequestPermission(t.Context(), acp.RequestPermissionRequest{SessionId: "s2",
		ToolCall: acp.ToolCallUpdate{ToolCallId: "w1", Title: new("write")},
		Options:  []acp.PermissionOption{{OptionId: allowOnce, Name: "Allow", Kind: acp.PermissionOptionKindAllowOnce}}})
	if err != nil || resp.Outcome.Cancelled == nil {
		t.Errorf("[R409] a closed root's minion's question: %+v, %v, want cancelled", resp.Outcome, err)
	}
	if n := len(b.outer.Permissions()); n != 0 {
		t.Errorf("[R409] %d question(s) sent for an ended run, want none", n)
	}
}

// A cancelled turn held by a tool of its own that ignores the cancel has its
// background run claimed closeWait after the cancel, not when the tool returns:
// the run is ended and its line `stopping` while the tool is still held, with no
// settleTurn (R464).
func lifecycleClaimantHeld(t *testing.T) {
	setCloseWait(t, 1)
	b := newBG(t, "R464", Options{Subagents: SubagentLimits{MaxConcurrent: 1}},
		replyOf([3]string{"c1", "minion", `{"description":"look","prompt":"the task"}`}, [3]string{"h1", "hold", `{}`}), llmtest.Text("ok"))
	b.hold.deaf = true
	s2 := b.minion("s2", llmtest.Text("late"))
	releaseRun, bounded := deafBound(t, s2, 1)
	done := b.promptAsync(t, "go")
	<-b.hold.entered
	<-s2.reached(1)
	b.cancelRoot(t, "R464")
	end := time.Now().Add(20 * time.Second)                                              // a bound for a defect to fail at, never for a pass
	spin(func() bool { n, _ := b.endsOf("s2"); return n == 1 || time.Now().After(end) }) // claimed by the timer: the root's tool still holds its turn
	if n, _ := b.endsOf("s2"); n == 0 {
		close(b.hold.release)
		releaseRun()
		<-done
		t.Fatal("[R464] the run was not claimed closeWait after the cancel while the root's own tool holds its turn")
	}
	select {
	case r := <-done:
		t.Fatalf("[R464] the root's prompt was answered (%v, %v) while its tool is held", r.resp.StopReason, r.err)
	default:
	}
	if _, status := b.endsOf("s2"); status != statusInterrupted {
		t.Errorf("[R464] the run's end is %q, want interrupted at the expiry", status)
	}
	if text, _ := usageExtText(t, b); !strings.Contains(lineOf(blockOf(text), "s2"), "stopping") {
		t.Errorf("[R464,R447] _gobble/usage's line for the claimed run is %q, want stopping while the tool is held", lineOf(blockOf(text), "s2"))
	}
	if b.root.inbox.Outstanding() != 0 {
		t.Errorf("[R464] %d run(s) outstanding after the claim, want none", b.root.inbox.Outstanding())
	}
	// Restated by 0089-MADR BR34: the claim no longer frees the slot, so with
	// MaxConcurrent 1 a second minion does not end while the claimed run's
	// turn is held, its node queued in the tree, and ends once it is released.
	b.minion("s3", llmtest.Text("next"))
	second := b.startRun(t, b.root, 1)
	if n, ok := b.root.runs.Lookup(string(second.id)); !ok || n.State != subagent.Queued || chanClosed(second.Done()) {
		t.Errorf("[R464,BR34] the second minion's node %+v (held %v), done %v; want it Queued and not ended while the claimed run's turn is held",
			n, ok, chanClosed(second.Done()))
	}
	if bounded() { // deafBound's own release came first: s2 ended by itself, not by the test's release
		close(b.hold.release)
		<-done
		t.Fatal("[R464,BR34] the claimed run's turn was released by the test's bound, not the test")
	}
	releaseRun()
	select {
	case <-second.Done():
	case <-time.After(20 * time.Second): // a bound for a defect to fail at, never for a pass
		close(b.hold.release)
		<-done
		t.Fatal("[R464,BR34] a second minion did not end once the claimed run's turn ended: its place was never given back")
	}
	close(b.hold.release)
	<-done
}

// A root's prompt reconciles its unended spawns, but skips a minion some link
// tracks, a queued one included, whose session is not open: it gets no end and
// no roll-up from the reconcile (R429).
func lifecycleReconcileSkipsTracked(t *testing.T) {
	setCloseWait(t, 1)
	b := newBG(t, "R429", Options{Subagents: SubagentLimits{MaxConcurrent: 1}}, llmtest.Text("ok"))
	s2 := b.minion("s2", llmtest.Text("late"))
	b.fallback = []llmtest.Turn{llmtest.Text("must not run")}
	release, _ := deafBound(t, s2, 1)
	b.startRun(t, b.root, 1)
	queued := b.startRun(t, b.root, 1)
	<-s2.reached(1)
	id := queued.Session()
	if b.session(acp.SessionId(id)) != nil {
		t.Fatal("[R429] the queued minion's session is open before it has a slot")
	}
	done := b.promptAsync(t, "go")
	<-b.rootModel().reached(1) // the root's prompt has reconciled before its model is called
	if n, _ := b.endsOf(id); n != 0 {
		t.Errorf("[R429] the reconcile ended the tracked, queued minion %s: %d end(s), want none", id, n)
	}
	if ups := rollUpsOf(b.root.log.Entries(), id); len(ups) != 0 {
		t.Errorf("[R429] the reconcile rolled up the tracked, queued minion %s: %d roll-up(s), want none", id, len(ups))
	}
	closing := b.closing(t, "R429")
	b.awaitEnd(t, id, closeRows)
	b.awaitEnd(t, "s2", closeRows)
	release()
	closing()
	<-done
}

func TestMinionLifecycle_0076(t *testing.T) {
	t.Run("cancel_cancels_tree", lifecycleCancelCancelsTree)
	t.Run("error_end_survives", lifecycleErrorEndSurvives)
	t.Run("error_end_holds_response", lifecycleErrorEndHoldsResponse)
	t.Run("question_while_held", lifecycleQuestionWhileHeld)
	t.Run("cancel_while_held", lifecycleCancelWhileHeld)
	t.Run("max_tokens_waits", lifecycleMaxTokensWaits)
	t.Run("halt_holds", lifecycleHaltHolds)
	t.Run("cancel_waits_bounded", lifecycleCancelWaitsBounded)
	t.Run("real_end_after_expiry_dropped", lifecycleRealEndAfterExpiry)
	t.Run("expiry_claim_outstanding_zero", lifecycleRealEndAfterExpiry)
	t.Run("expiry_frees_slot", lifecycleExpiryFreesSlot)
	t.Run("cancel_drops_queued", lifecycleCancelDropsQueued)
	t.Run("expiry_ends_every_stuck_run", lifecycleExpiryEndsEveryStuckRun)
	t.Run("cancel_while_held_stop", lifecycleCancelWhileHeldStop)
	t.Run("cleared_holds_no_report", lifecycleClearedHoldsNoReport)
	t.Run("none_after_response", lifecycleNoneAfterResponse)
	t.Run("held_error_marks_first", lifecycleHeldErrorMarksFirst)
	t.Run("append_failure_holds", lifecycleAppendFailureHolds)
	// P6b's: the close as a claimant, its order, and the turn's own expiry.
	t.Run("close_wait_expired_entries", func(t *testing.T) {
		t.Run("background_deaf", lifecycleCloseWaitExpired(false))
		t.Run("foreground_deaf", lifecycleCloseWaitExpired(true))
	})
	t.Run("close_vs_goroutine_one_end", func(t *testing.T) {
		t.Run("background_deaf", lifecycleCloseVsGoroutine(false))
		t.Run("foreground_deaf", lifecycleCloseVsGoroutine(true))
	})
	t.Run("close_cancels_and_waits", lifecycleCloseCancelsAndWaits)
	t.Run("agent_close_writes_entries", lifecycleAgentCloseWritesEntries)
	t.Run("close_deepest_first", lifecycleCloseDeepestFirst)
	t.Run("close_drops_queued", lifecycleCloseDropsQueued)
	t.Run("reload_after_close_no_second_rollup", lifecycleReloadAfterClose)
	t.Run("late_update_dropped", lifecycleLateUpdateDropped)
	t.Run("claimant_held", lifecycleClaimantHeld)
	t.Run("reconcile_skips_tracked", lifecycleReconcileSkipsTracked)
}

var _ = slices.Contains[[]string]
var _ *acptest.Client
