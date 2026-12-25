package acpserver

import (
	"context"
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

// The turn's cancel stops a minion that ignores it: the cancelled turn
// answers after its drain, bounded by closeWait (T4), with no end, report or
// roll-up of the run written (K6: no claimant writes); once the run is let
// go, its own goroutine writes one end, cancelled, one report and one roll-up
// (T11, B12). Restated by 0089-MADR BR97 from R419's expiry, which P5c
// deletes (X5, K6).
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
		t.Errorf("[R419,T4] the response is %q, want cancelled", r.resp.StopReason)
	}
	if ends, reports, rolls := b.countsOf("s2"); ends+reports+rolls != 0 {
		t.Errorf("[R419,K6,BR97] %d end(s), %d report(s), %d roll-up(s) of s2 before its real end, want none", ends, reports, rolls)
	}
	release() // the minion ends for real: its own goroutine writes its end
	b.untracked(t, "s2")
	nodeEnded(t, "R419,BR97", b.root, "s2")
	if ends, reports, rolls := b.countsOf("s2"); ends != 1 || reports != 1 || rolls != 1 {
		t.Errorf("[R419,T11,BR97] %d end(s), %d report(s), %d roll-up(s) after the real end, want one of each", ends, reports, rolls)
	}
	if got := b.ends()["s2"]; got != string(statusCancelled) {
		t.Errorf("[T11,B12,BR97] the minion's end is %q, want cancelled", got)
	}
	if rep, ok := b.reportOf("s2"); !ok || rep.Status != string(statusCancelled) {
		t.Errorf("[T11,B12,BR97] the minion's report is %+v, want one, cancelled", rep)
	}
	if b.root.out.isHeld("c1") {
		t.Error("[R91] the minion's call is still open after the response")
	}
}

// A minion stopped by the root's session/cancel while its deaf turn is held:
// the cancelled turn answers (T4) without waiting for the Stopping run (T13);
// until it is let go the root's file holds no end, report or roll-up of it
// (K6: no claimant writes); once let go its own goroutine writes one end,
// cancelled, one report and one roll-up (T11, B12; R416, R419, R425).
// Restated by 0089-MADR BR93 from the expiry's claim, which P5c deletes.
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
	if n, _ := b.endsOf("s2"); n != 0 {
		t.Errorf("[R419,K6] %d end(s) of s2 before its real end, want none", n)
	}
	release() // the minion ends for real: its own goroutine writes its end
	b.untracked(t, "s2")
	nodeEnded(t, "R419,BR93", b.root, "s2")
	if got := b.ends()["s2"]; got != string(statusCancelled) {
		t.Errorf("[T11,B12,BR93] the minion's end is %q, want cancelled", got)
	}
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
		// The second turn takes two reports as background results: the deaf
		// s2's, late, once it is let go (T13, T2), and the queued minion's
		// (0089-MADR BR61e).
		bgCall("c1"), llmtest.Text("ok"), bgCall("c2"), llmtest.Text("started"), llmtest.Text("final"), llmtest.Text("final"))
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
	if n, ok := b.root.runs.Lookup("s2"); !ok || !n.Stopping {
		t.Errorf("[R419,BR61e,T4] the stopped minion's node: live %v, want Stopping until its real end", ok)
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

// oneEndRows are the rows a run's one end answers to after a claimant wrote it: the
// goroutine's real end writes none (R416, R419), and the run is untracked then (R459).
const oneEndRows = "R416,R419,R459"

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

// BR64's legs (0089-MADR BR64): with no claim at a close (K6) and a run the
// close stops ending interrupted (L2, B13). close_wait_expired_entries (both
// legs) and agent_close_writes_entries are retired with X5 (R137, R417), held
// by L3's TestMinionClose_0089/deaf_tool_abandoned and L6's and L15's
// TestAgentClose_0089 legs; close_deepest_first is retired, its order held by
// E8's depth2_before_depth1_rollup (P5c); close_vs_goroutine_one_end (BR61l)
// and claimant_held (BR61f) are retired with X5's claims.

// A close stops a minion and waits for it: a stop it can obey ends it, with
// its report, roll-up and end in the parent's file before the close answers,
// whatever closeWait (R84, R421). Restated by BR64 (4): the end is
// interrupted (L2, B13).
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
	if _, status := b.endsOf("s2"); status != statusInterrupted {
		t.Errorf("[R84,L2,B13] the end is %q, want interrupted: the close stopped it and waited for it", status)
	}
}

// A close ends a queued run too: it never starts, and its own end is written
// (R429). Restated by BR64 (5): closeWait is 5 s, a bound the queued run's end
// never reaches, since it is written on its stop; its one end, written by its
// own goroutine, is interrupted (K6, L2, DF3); the deaf s2 is abandoned at
// the deadline and its end is not awaited by the close.
//
// 0089-MADR BR113: the close runs in the subtest "close", which sets
// closeWait, makes the checks and, once s2 is let go, waits for both runs'
// tails before its cleanups restore closeWait (BR72's rule). The leg then
// waits for the same tails again on the afterNodeEnd hook's channel, so a
// tail the subtest failed to wait for reads closeWait while the leg still
// runs, and the race detector's report lands inside the leg (BR79's shape).
func lifecycleCloseDropsQueued(t *testing.T) {
	tails := &tailSet{}
	var runs []*minionRun
	t.Run("close", func(t *testing.T) {
		setCloseWait(t, 5*time.Second)
		b := newBG(t, "R429", Options{Subagents: SubagentLimits{MaxConcurrent: 1}}, llmtest.Text("ok"))
		b.a.afterNodeEnd = func(r *minionRun) { tails.ended(r.id) } // set before any run starts
		s2 := b.minion("s2", llmtest.Text("late"))
		b.fallback = []llmtest.Turn{llmtest.Text("must not run")}
		release, _ := deafBound(t, s2, 1)
		runs = append(runs, b.startRun(t, b.root, 1))
		queued := b.startRun(t, b.root, 1)
		runs = append(runs, queued)
		<-s2.reached(1)
		id := queued.Session()
		if b.session(acp.SessionId(id)) != nil {
			t.Fatal("[R429] the queued minion's session is open before it has a slot")
		}
		closing := b.closing(t, "R429")
		b.awaitEnd(t, id, "R429,K6,DF3")
		closing()
		release()
		if n, status := b.endsOf(id); n != 1 || status != statusInterrupted {
			t.Errorf("[R429,K6,DF3] the queued minion has %d end(s), the last %q, want one, interrupted, written by its own goroutine", n, status)
		}
		if n := len(b.probeOf(id).Requests()); n != 0 {
			t.Errorf("[R429] the queued minion made %d model call(s): it started after the close", n)
		}
		for _, run := range runs { // each run's tail, which reads closeWait in its own close (BR72, BR113)
			waitRun(t, "R429,BR113", run)
			nodeEnded(t, "R429,BR113", b.root, run.Session())
		}
	})
	for _, run := range runs {
		<-tails.of(run.id) // no run of the leg outlives it (BR113)
	}
}

// A root closed and loaded again in this process, while its minion's turn runs
// on past the close, gets no second roll-up or end (R406). Restated by BR64
// (7): the deaf s2 is abandoned at the close and the root's file sealed; once
// the close has answered the root's file holds no end of s2 (K6); s2 is then
// released and its run awaited, its late writes refused by the seal (L3); the
// reloaded root's prompt reconciles it, one roll-up and one end of s2.
func lifecycleReloadAfterClose(t *testing.T) {
	st := newRollStore()
	setCloseWait(t, 1)
	b := newBG(t, "R406", Options{Store: st}, llmtest.Text("ok"), llmtest.Text("next"))
	s2 := b.minion("s2", llmtest.Text("late"))
	release, _ := deafBound(t, s2, 1)
	run := b.startRun(t, b.root, 1)
	<-s2.reached(1)
	b.closeRoot(t, "R406")
	if n, _ := b.endsOf("s2"); n != 0 {
		t.Errorf("[R406,K6] the closed root's file holds %d end(s) of the abandoned s2 at the close's answer, want none", n)
	}
	release()
	waitRun(t, "R406", run)
	nodeEnded(t, "R406,BR72", b.root, run.Session()) // the run's tail, which reads closeWait (BR72)
	if n, _ := b.endsOf("s2"); n != 0 {
		t.Errorf("[R406,L3] the closed root's file holds %d end(s) of s2 after its late end, want none: the seal refuses them", n)
	}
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
		t.Errorf("[R406,K6,L3] %d roll-up(s) and %d end(s) of the minion after the reload's prompt, want one of each", rolls, ends)
	}
}

// A minion's update after its run ended is dropped, and its question after its
// root closed is answered cancelled, unsent (R409).
func lifecycleLateUpdateDropped(t *testing.T) {
	b := newBG(t, "R409", Options{}, llmtest.Text("ok"))
	b.minion("s2", llmtest.Text("done"))
	// 0089-MADR BR89: the run held at the hook afterNodeEnd, right after its
	// node's End, so the update meets an ended node every run.
	hold := newHoldAt()
	t.Cleanup(hold.release)
	b.a.afterNodeEnd = func(r *minionRun) {
		if r.id == "s2" {
			hold.at()
		}
	}
	run := b.startRun(t, b.root, 1)
	c := b.rootConn()
	waitClosed(t, "R409,BR89", hold.entered, "the run never reached the hook afterNodeEnd")
	calls := func() int { run.mu.Lock(); defer run.mu.Unlock(); return run.calls }
	before := calls()
	if err := c.SessionUpdate(t.Context(), acp.SessionNotification{SessionId: "s2",
		Update: acp.StartToolCall("late", "late step", acp.WithStartKind(acp.ToolKindRead))}); err != nil {
		t.Fatalf("[R409] the update: %v", err)
	}
	if after := calls(); after != before {
		t.Errorf("[R409] the ended run counted %d tool call(s) after an update, want %d: it is dropped", after, before)
	}
	hold.release()
	waitRun(t, "R409", run)
	b.untracked(t, "s2")
	b.closeRoot(t, "R409")
	resp, err := c.RequestPermission(t.Context(), acp.RequestPermissionRequest{SessionId: "s2",
		ToolCall: acp.ToolCallUpdate{ToolCallId: "w1", Title: new("write")},
		Options:  []acp.PermissionOption{{OptionId: allowOnce, Name: "Allow", Kind: acp.PermissionOptionKindAllowOnce}}})
	if err != nil || resp.Outcome.Cancelled == nil {
		t.Errorf("[R409] a closed root's minion's question: %+v, %v, want cancelled", resp.Outcome, err)
	}
	if n := len(b.outer.Permissions()); n != 0 {
		t.Errorf("[R409] %d question(s) sent for an ended run, want none", n)
	}
}

// A root's prompt reconciles its unended spawns, but skips a minion some link
// tracks, a queued one included, whose session is not open: it gets no end and
// no roll-up from the reconcile (R429). Its close half restated by
// 0089-MADR BR64 (6), as close_drops_queued: closeWait 5 s, the queued run's
// own interrupted end awaited, the abandoned s2's not by the close; the leg
// waits for both runs' tails before it returns (0089-MADR BR113, BR72's rule).
func lifecycleReconcileSkipsTracked(t *testing.T) {
	setCloseWait(t, 5*time.Second)
	b := newBG(t, "R429", Options{Subagents: SubagentLimits{MaxConcurrent: 1}}, llmtest.Text("ok"))
	s2 := b.minion("s2", llmtest.Text("late"))
	b.fallback = []llmtest.Turn{llmtest.Text("must not run")}
	release, _ := deafBound(t, s2, 1)
	first := b.startRun(t, b.root, 1)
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
	b.awaitEnd(t, id, "R429,K6,DF3")
	closing()
	release()
	<-done
	if n, status := b.endsOf(id); n != 1 || status != statusInterrupted {
		t.Errorf("[R429,K6,DF3] the queued minion has %d end(s), the last %q, want one, interrupted, written by its own goroutine", n, status)
	}
	for _, run := range []*minionRun{first, queued} { // each run's tail, which reads closeWait in its own close (BR72, BR113)
		waitRun(t, "R429,BR113", run)
		nodeEnded(t, "R429,BR113", b.root, run.Session())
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
	// expiry_ends_every_stuck_run is retired with R419's claim (0089-MADR BR61h, X5).
	t.Run("cancel_while_held_stop", lifecycleCancelWhileHeldStop)
	t.Run("cleared_holds_no_report", lifecycleClearedHoldsNoReport)
	t.Run("none_after_response", lifecycleNoneAfterResponse)
	t.Run("held_error_marks_first", lifecycleHeldErrorMarksFirst)
	t.Run("append_failure_holds", lifecycleAppendFailureHolds)
	// P6b's close legs as BR64 restates or retires them (0089-MADR BR64,
	// BR61f, BR61l): close_wait_expired_entries, close_vs_goroutine_one_end,
	// agent_close_writes_entries, close_deepest_first and claimant_held are
	// retired.
	t.Run("close_cancels_and_waits", lifecycleCloseCancelsAndWaits)
	t.Run("close_drops_queued", lifecycleCloseDropsQueued)
	t.Run("reload_after_close_no_second_rollup", lifecycleReloadAfterClose)
	t.Run("late_update_dropped", lifecycleLateUpdateDropped)
	t.Run("reconcile_skips_tracked", lifecycleReconcileSkipsTracked)
}

var _ = slices.Contains[[]string]
var _ *acptest.Client
