package acpserver

import (
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	acp "github.com/maccavelli/acp-go-sdk2"

	"github.com/maccavelli/gobble-cli/acpclient/acptest"
	"github.com/maccavelli/gobble-cli/acpext"
	"github.com/maccavelli/gobble-cli/jsonx"
	"github.com/maccavelli/gobble-cli/llm"
	"github.com/maccavelli/gobble-cli/llm/llmtest"
	"github.com/maccavelli/gobble-cli/session"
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
		t.Error("[R419] the response came before the minion's model call was cancelled")
	}
	if got := b.ends()["s2"]; got != "cancelled" {
		t.Errorf("[R84] the minion's end is %q, want cancelled", got)
	}
	if ends, reports, rolls := b.countsOf("s2"); ends != 1 || reports != 1 || rolls != 1 {
		t.Errorf("[R84] the minion has %d end(s), %d report(s) and %d roll-up(s), want one of each", ends, reports, rolls)
	}
	if rep, _ := b.reportOf("s2"); rep.Status != "cancelled" {
		t.Errorf("[R398] the report's status is %q, want cancelled", rep.Status)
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
		t.Error("[R147] the minion's model call was not cancelled before the response")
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
	b.untracked("s2")
	if ends, reports, rolls := b.countsOf("s2"); ends != 1 || reports != 1 || rolls != 1 {
		t.Errorf("[R419] %d end(s), %d report(s), %d roll-up(s) after the real end, want one of each", ends, reports, rolls)
	}
	if b.root.inbox.Outstanding() != 0 || b.root.inbox.Pending() != 1 {
		t.Errorf("[R425] Outstanding %d, pending %d, want 0 and the one report", b.root.inbox.Outstanding(), b.root.inbox.Pending())
	}
}

// A deaf minion expired by the claim gives its slot back at the claim, so the
// next background call starts; it stays tracked until its real end, and fork
// and clone of it stay refused until then (R419, Q197).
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
	started := false
	for end := time.Now().Add(30 * time.Second); !started && time.Now().Before(end); {
		if spawns := customs[minionSpawn](b.root.log.Entries(), customMinion); len(spawns) >= 2 {
			started = len(b.probeOf(spawns[1].Session).Requests()) > 0
		}
		runtime.Gosched()
		time.Sleep(50 * time.Microsecond)
	}
	if !started {
		t.Fatal("[R419] the next background call did not start: the expired minion still holds its slot")
	}
	answered(t, "R419", next)
	release()
	b.untracked("s2")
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
		t.Errorf("[R402] the ends are %v, want both cancelled", got)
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
	b.untracked("s2")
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
}

var _ = slices.Contains[[]string]
var _ *acptest.Client
