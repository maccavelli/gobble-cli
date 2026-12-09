package acpserver

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"

	acp "github.com/maccavelli/acp-go-sdk2"

	"github.com/maccavelli/gobble-cli/acpclient/acptest"
	"github.com/maccavelli/gobble-cli/acpext"
	"github.com/maccavelli/gobble-cli/jsonx"
	"github.com/maccavelli/gobble-cli/llm/llmtest"
	"github.com/maccavelli/gobble-cli/session"
	"github.com/maccavelli/gobble-cli/subagent"
	"github.com/maccavelli/gobble-cli/tool"
)

// The branch audit's probes: each case here is one a branch of P6a's code
// holds, reached by the input that tells it from the branch beside it.

// A cancelled response ends every minion that outlasts closeWait by the
// claim, the later ones after the first, and their goroutines, still blocked
// and tracked, are no longer the session's runs (R419, R429).
func lifecycleExpiryEndsEveryStuckRun(t *testing.T) {
	setCloseWait(t, 1)
	call := func(id string) [3]string {
		return [3]string{id, "minion", `{"description":"look","prompt":"the task"}`}
	}
	b := newBG(t, "R419", Options{}, replyOf(call("c1"), call("c2")), llmtest.Text("ok"))
	first := b.minion("s2", llmtest.Text("late"))
	releaseFirst := first.holdDeaf(1)
	defer releaseFirst()
	other := newProbe(llmtest.Text("late"))
	releaseOther := other.holdDeaf(1)
	defer releaseOther()
	b.mu.Lock()
	b.probes["s3"], b.probes["s4"] = other, other // the second minion's id, whichever the counter gives
	b.mu.Unlock()
	done := b.promptAsync(t, "go")
	<-b.rootModel().reached(2)
	b.waitsFor(t, "R419", done)
	second := b.secondID(t)
	<-first.reached(1)
	<-other.reached(1)
	b.cancelRoot(t, "R419")
	answered(t, "R419", done)
	if got := b.ends(); got["s2"] != statusInterrupted || got[second] != statusInterrupted {
		t.Errorf("[R419] the ends are %v, want both stuck minions interrupted at the expiry", got)
	}
	if runs := b.a.runsOf(b.root); len(runs) != 0 {
		t.Errorf("[R429] %d run(s) of the root after its ends were written, want none", len(runs))
	}
}

// A cancel during the hold of a turn that stopped without an error answers
// with the stop reason it had (R147).
func lifecycleCancelWhileHeldStop(t *testing.T) {
	read := `{"path":"nothing.txt"}`
	b := newBG(t, "R147", Options{}, bgCall("c1"), replyOf([3]string{"a", "read", read}, [3]string{"b", "read", read}, [3]string{"c", "read", read}),
		llmtest.Text("never"))
	b.rootModel().onCall(2, func() { b.outer.Allow = false })
	s2 := b.minion("s2", llmtest.Text("never"))
	s2.holdCall(1)
	done := b.promptAsync(t, "go")
	b.waitsFor(t, "R147", done)
	<-s2.reached(1)
	b.cancelRoot(t, "R147")
	r := answered(t, "R147", done)
	g, _ := jsonx.Member[map[string]any](r.resp.Meta, gobble)
	held, ok := jsonx.Member[acpext.HeldOutcome](g, metaHeld)
	if r.resp.StopReason != acp.StopReasonCancelled || !ok || held.StopReason != "end_turn" || held.Error != nil {
		t.Errorf("[R147] the response %q holds %+v (found %v), want cancelled holding the end_turn the turn had", r.resp.StopReason, held, ok)
	}
}

// A root's question that waits at the gate is withdrawn by the turn's cancel
// (R420).
func questionRootCancelledAtGate(t *testing.T) {
	oc := &orderClient{first: make(chan struct{}), second: make(chan struct{}), release: make(chan struct{})}
	wrap := func(c *acptest.Client) acp.Client { oc.Client = c; return oc }
	write := func(id string) llmtest.Turn {
		return llmtest.ToolCall("w-"+id, "write", `{"path":"`+id+`.txt","content":"x"}`)
	}
	b := newBGWith(t, "R420", Options{}, wrap, bgCall("c1"), write("root"), llmtest.Text("ok"), llmtest.Text("final"))
	b.rootModel().onCall(2, func() { <-oc.first })
	b.minion("s2", write("s2"), llmtest.Text("done"))
	done := b.promptAsync(t, "go")
	<-oc.first // the minion's question is held at the client
	gate := b.link().client.gate
	spin(func() bool { return gate.waiting.Load() > 0 })
	b.cancelRoot(t, "R420")
	close(oc.release)
	answered(t, "R420", done)
	if got := oc.order(); len(got) != 1 {
		t.Errorf("[R420] %d question(s) reached the client, want the minion's alone: the root's was withdrawn at the gate", len(got))
	}
}

// A depth-1 minion's own background minion is one of its runs, listed in its
// usage and its compaction's list while it runs (R429, R430, R28).
func deliveryDepth1Runs(t *testing.T) {
	var b *bgFixture
	var started subagent.Run
	spawn := &spawnTool{start: func(ctx context.Context, call tool.Call) error {
		job := bgJob()
		job.Depth, job.ParentCall = 2, call.ID
		run, err := (&minionRunner{a: b.a, parent: b.session("s2")}).Start(ctx, job, nil)
		started = run
		return err
	}}
	b = newBG(t, "R429", Options{Subagents: SubagentLimits{MaxDepth: 2}, Tools: append(minionTestTools(), spawn)},
		minionCall("c1", ""), llmtest.Text("root done"))
	s2 := b.minion("s2", llmtest.ToolCall("sp1", "spawn", `{}`), llmtest.Text("waiting"), llmtest.Text("s2 done"))
	_ = s2
	grand := newProbe(llmtest.Text("grandchild"))
	release := grand.holdCall(1)
	b.fallback = nil
	b.mu.Lock()
	b.probes["s4"] = grand // the depth-2 minion's id when the counter gives s3 to another session; either is read below
	b.probes["s3"] = grand
	b.mu.Unlock()
	done := b.promptAsync(t, "go")
	<-grand.reached(1)
	s2s := b.session("s2")
	if runs := b.a.runsOf(s2s); len(runs) != 1 || runs[0] != started {
		t.Errorf("[R429] the depth-1 minion's runs are %v, want the one it started", runs)
	}
	lines, tracked := b.a.unfinishedLines(s2s, s2s.log.Entries())
	if !tracked || len(lines) != 1 || !strings.Contains(lines[0], "running") {
		t.Errorf("[R430] the depth-1 minion's unfinished lines %q (tracked %v), want its minion running", lines, tracked)
	}
	if got := b.a.minionLines(s2s); len(got) != 1 || !strings.HasSuffix(got[0], "[running]") {
		t.Errorf("[R28] the depth-1 minion's minions list %q, want its minion running", got)
	}
	release()
	answered(t, "R429", done)
}

// A start outside any turn leaves no call to complete: the run's report is
// delivered all the same (R91).
func backgroundNoTurnNoCall(t *testing.T) {
	b := newBG(t, "R91", Options{}, llmtest.Text("ok"))
	if runs := b.a.runsOf(b.root); len(runs) != 0 { // no link yet
		t.Errorf("[R429] %d run(s) of a root that has started no minion", len(runs))
	}
	run, err := (&minionRunner{a: b.a, parent: b.root}).Start(t.Context(), bgJob(), nil)
	if err != nil {
		t.Fatal(err)
	}
	<-run.Done()
	if b.root.inbox.Pending() != 1 || b.root.inbox.Outstanding() != 0 {
		t.Errorf("[R91] pending %d, outstanding %d, want the report with no turn to answer", b.root.inbox.Pending(), b.root.inbox.Outstanding())
	}
	// An expiry that comes after the run's own end writes nothing more (R416).
	before := len(b.root.log.Entries())
	b.a.expireRun(t.Context(), run.(*minionRun))
	if after := len(b.root.log.Entries()); after != before {
		t.Errorf("[R416] an expiry after the run's end wrote %d entr(ies)", after-before)
	}
}

// A held call completed by its report before its tool's end is completed
// once, and the tool's end adds nothing (R91).
func TestHeldCallOrder_0076(t *testing.T) {
	u := &updates{terms: map[acp.ToolCallId]string{}, calls: map[acp.ToolCallId]*callProgress{}}
	u.hold("c1")
	if !u.isHeld("c1") {
		t.Fatal("[R91] a held call is not held")
	}
	u.completeHeld("c1", tool.TextResult("report")) // before the tool's end
	if u.isHeld("c1") {
		t.Error("[R91] the call is still held after its report completed it")
	}
	if !u.toolEnded("c1") {
		t.Error("[R91] the tool's end after the report was not absorbed")
	}
	if u.toolEnded("c1") {
		t.Error("[R91] a second tool's end was absorbed")
	}
	u.completeHeld("c1", tool.TextResult("again")) // nothing left to complete
	u.completeHeld("never-held", tool.TextResult("x"))
	u.hold("c2")
	if !u.toolEnded("c2") || !u.isHeld("c2") {
		t.Error("[R91] a held call is not kept open past its tool's end")
	}
	u.completeHeld("c2", tool.TextResult("report"))
	if u.isHeld("c2") {
		t.Error("[R91] the call is still held after its report")
	}
	u.fail(errors.New("first"))
	u.fail(errors.New("second"))
	if err := u.failure(); err == nil || err.Error() != "first" {
		t.Errorf("[R91] the updates' failure is %v, want the first", err)
	}
}

// A held outcome names an error as a client reads it: the request error's own
// data, or its text (R147).
func TestHeldOutcomeError_0076(t *testing.T) {
	if d := errorOf(errors.New("plain")); d.Error != "plain" {
		t.Errorf("[R147] a plain error is %+v, want its text", d)
	}
	if d := errorOf(acp.NewInternalError(errData(acpext.ErrorData{Error: "from the data"}))); d.Error != "from the data" {
		t.Errorf("[R147] a request error is %+v, want its data", d)
	}
	if d := errorOf(acp.NewInternalError(nil)); d.Error == "" {
		t.Errorf("[R147] a request error with no data is %+v, want its text", d)
	}
}

// A restart's interrupted report whose append fails is logged, and the prompt
// still reads it (R415, R423).
func persistedInterruptedReportAppendFails(t *testing.T) {
	st := newRollStore()
	st.parents = map[string]string{"s2": "s1"}
	b := newBG(t, "R415", Options{Store: st, Logger: slog.New(slog.DiscardHandler)}, llmtest.Text("ok"))
	if _, err := prompt(t, b.c, b.root.id, "go"); err != nil {
		t.Fatal(err)
	}
	putAll(t, b.root, bgSpawn(t, "s1", "s2", "general"))
	if err := b.a.Close(); err != nil {
		t.Fatal(err)
	}
	st.set(func(e session.Entry) bool { return e.CustomType == customMinionReport }, "")
	logs := &syncBuffer{}
	root := newProbe(llmtest.Text("again"))
	_, c, _ := reopenBG(t, "R415", st, logs, root)
	loadRoot(t, "R415", c, rootCwd(t, st))
	if _, err := prompt(t, c, "s1", "next"); err != nil {
		t.Fatal(err)
	}
	if got := reportsIn(root.Requests()[0]); len(got) != 1 || !strings.Contains(got[0], "gobble stopped before this minion reported") {
		t.Errorf("[R415] the prompt's first request holds the reports %q, want the interrupted one from memory", got)
	}
	if !strings.Contains(logs.String(), "its interrupted report was not written") {
		t.Errorf("[R423] the log %q does not warn that the report was not written", logs.String())
	}
}
