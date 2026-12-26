package acpserver

import (
	"fmt"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	acp "github.com/maccavelli/acp-go-sdk2"

	"github.com/maccavelli/gobble-cli/llm/llmtest"
	"github.com/maccavelli/gobble-cli/subagent"
)

// P5c's turn and its runs (0089-MADR T4, T13, MR1, BR90, BR101, BR105;
// 0089-PLAN P5c, pass 3a). A context's end decides nothing: every wait of
// the root's turn reads the turn's stop signal, and acts on the cause
// recorded there. Each leg runs in a synctest bubble.

// TestMinionLifecycle_0089: T4's four triggers, each landing while the run is
// held at hook beforeTurn (beforeMinionClaim), inside its turn (its tool
// held), at afterTurn (afterMinionTurn) and at beforeEnd (beforeMinionEnd,
// Ending's entry, after its signal is frozen); T4's held legs, its bound and
// its hold; T13's new prompt and its held response (BR101).
func TestMinionLifecycle_0089(t *testing.T) {
	t.Run("cancel_by_trigger", func(t *testing.T) {
		for _, tr := range []struct {
			name  string
			fire  func(t *testing.T, b *bgFixture, p *rawPeer) func()
			cause subagent.Cause
		}{
			{"session_cancel", fireSessionCancel, subagent.CauseTurn},
			{"session_close", fireSessionClose, subagent.CauseClose},
			{"connection_dropped", fireConnectionDropped, subagent.CauseExit},
			{"agent_close", fireAgentClose, subagent.CauseExit},
		} {
			t.Run(tr.name, func(t *testing.T) {
				for _, at := range []string{"before_turn", "in_turn", "after_turn", "before_end"} {
					t.Run("at_"+at, func(t *testing.T) { cancelByTrigger(t, at, tr.name == "connection_dropped", tr.fire, tr.cause) })
				}
				if tr.name == "session_close" {
					t.Run("turn_returned_before_remove", closeTurnReturnedBeforeRemove)
				}
			})
		}
		t.Run("session_cancel_held", cancelHeld)
		t.Run("session_close_held", closeHeld)
	})
	t.Run("cancel_bounded", cancelBounded)
	t.Run("cancel_while_held", lifecycleCancelWhileHeld)
	t.Run("new_prompt_ignores_stopping", newPromptIgnoresStopping)
	t.Run("cancel_wait_skipped_at_input_end", cancelWaitSkippedAtInputEnd)
	t.Run("late_end_after_cancel", lateEndAfterCancel)
}

// fireSessionCancel sends the root session/cancel; the returned wait is
// nothing more.
func fireSessionCancel(t *testing.T, b *bgFixture, _ *rawPeer) func() {
	b.cancelRoot(t, "T4")
	return func() {}
}

// fireSessionClose sends the root session/close; the returned wait takes
// its answer.
func fireSessionClose(t *testing.T, b *bgFixture, _ *rawPeer) func() {
	closed := b.closeAsync(t)
	return func() {
		t.Helper()
		if err := <-closed; err != nil {
			t.Errorf("[T4] session/close: %v", err)
		}
	}
}

// fireConnectionDropped ends the served connection's input.
func fireConnectionDropped(_ *testing.T, _ *bgFixture, p *rawPeer) func() {
	p.w.Close() //nolint:errcheck,gosec // the input's end
	return func() {}
}

// fireAgentClose calls Agent.Close, with no Serve; the returned wait takes
// its return.
func fireAgentClose(t *testing.T, b *bgFixture, _ *rawPeer) func() {
	closed := make(chan error, 1)
	go func() { closed <- b.a.Close() }()
	return func() {
		t.Helper()
		if err := <-closed; err != nil {
			t.Errorf("[T4] Agent.Close: %v", err)
		}
	}
}

// cancelByTrigger: the root's turn waits at T1 on s2, held at "at"; fire's
// trigger lands; the stop's cause is the trigger's alone, on the turn's
// signal and s2's (no CauseTurn or CauseUser unless Agent.Cancel ran), the
// turn returns, and s2 ends with the status its cause gives it: cancelled
// for session/cancel, interrupted for a close's or the exit's; at beforeEnd
// a cancel's cause comes after the freeze and s2 ends completed (B21), and a
// close's mark still makes it interrupted (B13, BR86).
func cancelByTrigger(t *testing.T, at string, served bool, fire func(*testing.T, *bgFixture, *rawPeer) func(), cause subagent.Cause) {
	synctest.Test(t, func(t *testing.T) {
		setCloseWait(t, time.Hour)
		stops := &stopLog{}
		hold := newHoldAt()
		t.Cleanup(hold.release)
		hooks := func(a *Agent) {
			switch at {
			case "before_turn":
				a.beforeMinionClaim = func(ms *liveSession) {
					if ms.id == "s2" {
						hold.at()
					}
				}
			case "after_turn":
				a.afterMinionTurn = func(r *minionRun) {
					if r.id == "s2" {
						hold.at()
					}
				}
			case "before_end":
				a.beforeMinionEnd = func(r *minionRun) {
					if r.id == "s2" {
						hold.at()
					}
				}
			}
		}
		var (
			b *bgFixture
			p *rawPeer
		)
		if served {
			b, p = newServedBG(t, "T4", Options{treeHooks: stops.hooks()}, servedConfig{hooks: hooks}, rootTurns()...)
		} else {
			b = newBG(t, "T4", Options{treeHooks: stops.hooks()}, rootTurns()...)
			hooks(b.a)
		}
		letTool := b.letTool(t)
		b.minion("s2", holdTurns()...)
		var done <-chan promptRes
		if served {
			raw := p.prompt("5", b.root.id, "go")
			out := make(chan promptRes, 1)
			go func() { a := <-raw; out <- promptRes{err: rawErr(a)} }()
			done = out
		} else {
			done = b.promptAsync(t, "go")
		}
		if at == "in_turn" {
			waitClosed(t, "T4", b.hold.entered, "s2's tool never began")
		} else {
			if at != "before_turn" {
				letTool() // its turn returns "found" before the hook
			}
			waitClosed(t, "T4", hold.entered, "s2 never reached hook "+at)
		}
		b.waitsFor(t, "T4", done)
		idle := b.turnIdle(t, "T4")
		wait := fire(t, b, p)
		synctest.Wait()
		hold.release()
		synctest.Wait()
		if !chanClosed(idle) {
			t.Fatalf("[T4] the root's turn has not returned after the trigger (stops %+v)", stops.all())
		}
		wait()
		if cause == subagent.CauseTurn {
			r := <-done
			if r.err != nil || r.resp.StopReason != acp.StopReasonCancelled {
				t.Errorf("[T4] the cancelled turn answered %q, %v; want cancelled", r.resp.StopReason, r.err)
			}
		}
		onlyCause(t, "T4", stops, cause, "s1", "s2")
		want := subagent.Status(statusInterrupted)
		switch {
		case cause == subagent.CauseTurn && at == "before_end":
			want = subagent.Status("completed") // the cause came after Ending froze the signal (B21)
		case cause == subagent.CauseTurn:
			want = statusCancelled
		}
		b.endedWith(t, "T4", "s2", want)
	})
}

// rawErr is a raw answer's error, as an error.
func rawErr(a rawAnswer) error {
	if a.Err == nil {
		return nil
	}
	return &acp.RequestError{Code: a.Err.Code, Message: a.Err.Message}
}

// closeTurnReturnedBeforeRemove: the close held at beforeClose, after the SDK
// has ended the root's prompt's context; s2's turn goes on, its context its
// own; the close let go, Shutdown(CauseClose) stops s2 and the close's
// stopRuns cancels its context, so its tool returns on its context's end:
// s2 has one end, interrupted, its status read from its signal's cause, not
// its context's end (MR1, B13, BR90, BR105).
func closeTurnReturnedBeforeRemove(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		setCloseWait(t, time.Hour)
		stops := &stopLog{}
		b := newBG(t, "BR90", Options{treeHooks: stops.hooks()}, rootTurns()...)
		b.letTool(t)
		hold := newHoldAt()
		t.Cleanup(hold.release)
		b.a.beforeClose = func(acp.SessionId) { hold.at() }
		b.waitingOnS2(t, "BR90")
		closed := b.closeAsync(t)
		waitClosed(t, "BR90", hold.entered, "the close never reached closeSessionOn")
		synctest.Wait()
		hold.release()
		synctest.Wait()
		if err := <-closed; err != nil {
			t.Fatalf("[BR90] session/close: %v", err)
		}
		b.untracked(t, "s2")
		if n, status := b.endsOf("s2"); n != 1 || status != string(statusInterrupted) {
			t.Errorf("[MR1,B13] s2 ended %s, want interrupted (one end; %d written)", status, n)
		}
		onlyCause(t, "BR90", stops, subagent.CauseClose, "s1", "s2")
	})
}

// cancelHeld: session/cancel's Agent.Cancel held at beforeCancel, after the
// SDK has cancelled the turn's context: while held, the turn sends no
// response, onStop records no stop and s2 has not ended; let go, the
// session_cancel outcome (T4, MR1).
func cancelHeld(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		stops := &stopLog{}
		b := newBG(t, "T4", Options{treeHooks: stops.hooks()}, rootTurns()...)
		b.letTool(t)
		hold := newHoldAt()
		t.Cleanup(hold.release)
		b.a.beforeCancel = func(acp.SessionId) { hold.at() }
		done := b.waitingOnS2(t, "T4")
		b.cancelRoot(t, "T4")
		waitClosed(t, "T4", hold.entered, "Agent.Cancel was never entered")
		notAnswered(t, "T4", done, "the turn answered on its context's end alone while Agent.Cancel was held")
		heldUnstopped(t, "T4", b, stops)
		hold.release()
		r := answeredNow(t, "T4", done, "the turn never answered once Agent.Cancel was let go")
		if r.err != nil || r.resp.StopReason != acp.StopReasonCancelled {
			t.Errorf("[T4] the turn answered %q, %v; want cancelled", r.resp.StopReason, r.err)
		}
		onlyCause(t, "T4", stops, subagent.CauseTurn, "s1", "s2")
		b.endedWith(t, "T4", "s2", statusCancelled)
	})
}

// heldUnstopped checks, while a trigger is held at its hook, that onStop has
// recorded no stop and s2 has not ended.
func heldUnstopped(t *testing.T, row string, b *bgFixture, stops *stopLog) {
	t.Helper()
	if got := stops.all(); len(got) != 0 {
		t.Errorf("[%s] onStop recorded %+v while the trigger was held, want no stop", row, got)
	}
	if n, ok := b.root.runs.Lookup("s2"); !ok || n.Stopping {
		t.Errorf("[%s] s2 while the trigger was held: live %v, stopping %v; want it running", row, ok, n.Stopping)
	}
	if n, _ := b.endsOf("s2"); n != 0 {
		t.Errorf("[%s] s2 has %d end(s) while the trigger was held, want none", row, n)
	}
}

// closeHeld: session/close's closeSessionOn held at beforeClose, after the
// SDK has cancelled the turn's context: while held, the turn sends no
// response, onStop records no stop and s2 has not ended; let go, the
// session_close outcome (T4, MR1).
func closeHeld(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		setCloseWait(t, time.Hour)
		stops := &stopLog{}
		b := newBG(t, "T4", Options{treeHooks: stops.hooks()}, rootTurns()...)
		b.letTool(t)
		hold := newHoldAt()
		t.Cleanup(hold.release)
		b.a.beforeClose = func(acp.SessionId) { hold.at() }
		done := b.waitingOnS2(t, "T4")
		closed := b.closeAsync(t)
		waitClosed(t, "T4", hold.entered, "closeSessionOn was never entered")
		notAnswered(t, "T4", done, "the turn answered on its context's end alone while the close was held")
		heldUnstopped(t, "T4", b, stops)
		hold.release()
		answeredNow(t, "T4", done, "the turn never answered once the close was let go")
		if err := <-closed; err != nil {
			t.Fatalf("[T4] session/close: %v", err)
		}
		onlyCause(t, "T4", stops, subagent.CauseClose, "s1", "s2")
		b.endedWith(t, "T4", "s2", statusInterrupted)
	})
}

// cancelBounded: session/cancel of a turn waiting on a deaf run: the turn
// drains within closeWait and answers cancelled exactly one closeWait after
// the cancel, the run still Stopping (T4, R419's bound).
func cancelBounded(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		setCloseWait(t, time.Hour)
		b := newBG(t, "T4", Options{}, rootTurns()...)
		b.hold.deaf = true
		b.letTool(t)
		done := b.waitingOnS2(t, "T4")
		start := time.Now()
		b.cancelRoot(t, "T4")
		notAnswered(t, "T4", done, "the turn answered before its drain's bound with its deaf run going")
		time.Sleep(closeWait)
		r := answeredNow(t, "T4", done, "the cancelled turn did not answer at closeWait: its drain has no bound")
		if r.err != nil || r.resp.StopReason != acp.StopReasonCancelled {
			t.Errorf("[T4] the turn answered %q, %v; want cancelled", r.resp.StopReason, r.err)
		}
		if got := time.Since(start); got != closeWait {
			t.Errorf("[T4] the turn answered %v after the cancel, want closeWait (%v)", got, closeWait)
		}
		if n, ok := b.root.runs.Lookup("s2"); !ok || !n.Stopping {
			t.Errorf("[T4,T13] the deaf run at the answer: live %v, stopping %v; want Stopping", ok, n.Stopping)
		}
	})
}

// newPromptIgnoresStopping: a run whose tool ignores its context, stopped by
// session/cancel, stays Stopping; the next prompt's turn ends without waiting
// on it; once let go, its late report enters the prompt after (T13, MR4).
// Its variant held_response: the next turn starts a second run and ends by
// error; the error response is held until the second run ends, not the deaf
// one, whose late report comes after (BR101).
func newPromptIgnoresStopping(t *testing.T) {
	// The variant first: a failure of this leg's own bubble ends its function,
	// and the variant still runs.
	t.Run("held_response", heldResponseIgnoresStopping)
	t.Run("queued_cancelled", queuedCancelledWakes) // P5d (0089-MADR BR126)
	t.Run("stopping_run_ends_first", func(t *testing.T) {
		t.Run("t1_wait", func(t *testing.T) { stoppingRunEndsFirst(t, false) })
		t.Run("held_response", func(t *testing.T) { stoppingRunEndsFirst(t, true) })
	})
	synctest.Test(t, func(t *testing.T) {
		setCloseWait(t, time.Hour)
		b := newBG(t, "T13", Options{}, bgCall("c1"), llmtest.Text("started"), llmtest.Text("second"), llmtest.Text("third"))
		b.hold.deaf = true
		letTool := b.letTool(t)
		stoppedDeaf(t, "T13", b)
		second := b.promptAsync(t, "next")
		r := answeredNow(t, "T13", second, "the next prompt's turn waits on the Stopping run")
		if r.err != nil || r.resp.StopReason != acp.StopReasonEndTurn {
			t.Errorf("[T13] the next turn answered %q, %v; want end_turn", r.resp.StopReason, r.err)
		}
		letTool()
		b.endedWith(t, "T13", "s2", statusCancelled)
		if _, err := prompt(t, b.c, b.root.id, "after"); err != nil {
			t.Fatalf("[T13] the third prompt: %v", err)
		}
		if got := reportsIn(b.request(t, "T13", "s1", 4)); len(got) != 1 || !strings.Contains(got[0], "s2") {
			t.Errorf("[T13,T9] the prompt after holds the report(s) %q, want s2's late report", got)
		}
	})
}

// stoppedDeaf starts the root's first turn on deaf s2, cancels it, and
// returns once the turn has answered cancelled at its drain's bound, s2
// Stopping.
func stoppedDeaf(t *testing.T, row string, b *bgFixture) {
	t.Helper()
	done := b.waitingOnS2(t, row)
	b.cancelRoot(t, row)
	synctest.Wait()
	time.Sleep(closeWait)
	if r := answeredNow(t, row, done, "the cancelled turn never answered"); r.resp.StopReason != acp.StopReasonCancelled {
		t.Fatalf("[%s] the first turn answered %q, %v; want cancelled", row, r.resp.StopReason, r.err)
	}
	if n, ok := b.root.runs.Lookup("s2"); !ok || !n.Stopping {
		t.Fatalf("[%s] s2 after the cancel: live %v, stopping %v; want Stopping, its deaf tool held", row, ok, n.Stopping)
	}
}

// heldResponseIgnoresStopping is new_prompt_ignores_stopping's variant
// held_response (BR101).
func heldResponseIgnoresStopping(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		setCloseWait(t, time.Hour)
		b := newBG(t, "BR101", Options{}, bgCall("c1"), llmtest.Text("started"), bgCall("c2"), errTurn(), llmtest.Text("third"),
			llmtest.Text("more"))
		b.hold.deaf = true
		letTool := b.letTool(t)
		lets := map[string]func(){}
		for _, id := range []string{"s3", "s4", "s5"} {
			lets[id] = b.minion(id, llmtest.Text("second run")).holdCall(1)
			t.Cleanup(lets[id])
		}
		stoppedDeaf(t, "BR101", b)
		second := b.promptAsync(t, "next")
		spin(func() bool { return len(customs[minionSpawn](b.root.log.Entries(), customMinion)) == 2 })
		sid := customs[minionSpawn](b.root.log.Entries(), customMinion)[1].Session
		if lets[sid] == nil {
			t.Fatalf("[BR101] the second run's id is %q, want one of s3 to s5", sid)
		}
		waitClosed(t, "BR101", b.probeOf(sid).reached(1), "the second run's model call never began")
		notAnswered(t, "BR101", second, "the error response was not held while the second run went")
		lets[sid]()
		r := answeredNow(t, "T13,BR101", second, "the error response is still held after the second run ended, waiting on the Stopping run")
		if r.err == nil {
			t.Errorf("[BR101] the next turn answered %q, want its error", r.resp.StopReason)
		}
		if n, ok := b.root.runs.Lookup("s2"); !ok || !n.Stopping {
			t.Errorf("[T13,BR101] s2 at the held response: live %v, stopping %v; want it Stopping", ok, n.Stopping)
		}
		letTool()
		b.endedWith(t, "BR101", "s2", statusCancelled)
		if _, err := prompt(t, b.c, b.root.id, "after"); err != nil {
			t.Fatalf("[BR101] the third prompt: %v", err)
		}
		reqs := b.rootModel().Requests()
		last := reportsIn(reqs[len(reqs)-1])
		found := false
		for _, rep := range last {
			found = found || strings.Contains(rep, `"s2"`) || strings.Contains(rep, "s2")
		}
		if !found {
			t.Errorf("[T13,BR101] the prompt after holds the report(s) %q, want s2's late report", last)
		}
	})
}

// queuedCancelledWakes is new_prompt_ignores_stopping's variant
// queued_cancelled (0089-MADR BR126): one place, held by s2, deaf and
// Stopping after the first turn's cancel; the next prompt starts a second
// background run, queued behind s2, and its turn waits at T1 on it. A
// session/cancel names the queued run: Agent.cancelQueued marks its ticket
// Stopping and wakes the turn at the cancel, so the turn answers while the
// queued run is held at the hook beforeMinionEnd, before its end. Every wait
// is synctest.Wait's.
func queuedCancelledWakes(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		setCloseWait(t, time.Hour)
		b := newBG(t, "BR126", Options{Subagents: SubagentLimits{MaxConcurrent: 1}}, bgCall("c1"), llmtest.Text("started"),
			bgCall("c2"), llmtest.Text("second"), llmtest.Text("third"))
		b.hold.deaf = true
		letTool := b.letTool(t)
		atEnd, letQueued := make(chan struct{}), make(chan struct{})
		var letOnce sync.Once
		letQueuedOn := func() { letOnce.Do(func() { close(letQueued) }) }
		t.Cleanup(letQueuedOn)
		b.a.beforeMinionEnd = func(r *minionRun) { // set before any run starts: holds every run but s2 before its end
			if r.id != "s2" {
				close(atEnd)
				<-letQueued
			}
		}
		stoppedDeaf(t, "BR126", b)
		second := b.promptAsync(t, "next")
		spin(func() bool { return len(customs[minionSpawn](b.root.log.Entries(), customMinion)) == 2 })
		sid := customs[minionSpawn](b.root.log.Entries(), customMinion)[1].Session
		notAnswered(t, "BR126", second, "the turn did not wait at T1 on the queued run "+sid)
		if n, ok := b.root.runs.Lookup(sid); !ok || n.Stopping {
			t.Fatalf("[BR126] %s before its cancel: live %v, stopping %v; want queued and going", sid, ok, ok && n.Stopping)
		}
		if err := b.c.Client.Cancel(t.Context(), acp.CancelNotification{SessionId: acp.SessionId(sid)}); err != nil {
			t.Fatalf("[BR126] cancel %s: %v", sid, err)
		}
		waitClosed(t, "BR126", atEnd, fmt.Sprintf("the queued run %s, cancelled, never reached its end", sid))
		synctest.Wait()
		select {
		case r := <-second:
			if r.err != nil || r.resp.StopReason != acp.StopReasonEndTurn {
				t.Errorf("[T13,BR126] the turn answered %q, %v; want end_turn", r.resp.StopReason, r.err)
			}
		default:
			letQueuedOn()
			t.Fatalf("[T13,BR126] the turn still waits on the stopped queued run %s", sid)
		}
		letQueuedOn()
		b.endedWith(t, "BR126", sid, statusCancelled)
		letTool()
		b.endedWith(t, "BR126", "s2", statusCancelled)
	})
}

// stoppingRunEndsFirst is new_prompt_ignores_stopping's variant
// stopping_run_ends_first (0089-MADR BR115): s2, deaf, is Stopping after the
// first turn's cancel; the next prompt starts a second run and its turn waits
// on it, at T1 (held false: the turn ends end_turn) or holding its response
// (held true: the turn ends by error, T3). s2's tool is let go and s2 is held
// by the hook afterInboxFinished between its ticket's Inbox.Finished and its
// done, so Finished comes before the finish deterministically: the turn still
// waits for the second run, and still does once s2 is let go on; it answers
// only when the second run ends. Every wait is synctest.Wait's.
func stoppingRunEndsFirst(t *testing.T, held bool) {
	synctest.Test(t, func(t *testing.T) {
		setCloseWait(t, time.Hour)
		next := llmtest.Text("second")
		if held {
			next = errTurn()
		}
		b := newBG(t, "BR115", Options{}, bgCall("c1"), llmtest.Text("started"), bgCall("c2"), next,
			llmtest.Text("took a report"), llmtest.Text("took another"), llmtest.Text("third"), llmtest.Text("more"))
		b.hold.deaf = true
		letTool := b.letTool(t)
		lets := map[string]func(){}
		for _, id := range []string{"s3", "s4", "s5"} {
			lets[id] = b.minion(id, llmtest.Text("second run")).holdCall(1)
			t.Cleanup(lets[id])
		}
		atFinished, letS2 := make(chan struct{}), make(chan struct{})
		var letOnce sync.Once
		letS2On := func() { letOnce.Do(func() { close(letS2) }) }
		t.Cleanup(letS2On)
		b.a.afterInboxFinished = func(r *minionRun) { // set before any run starts
			if r.id == "s2" {
				close(atFinished)
				<-letS2
			}
		}
		stoppedDeaf(t, "BR115", b)
		second := b.promptAsync(t, "next")
		spin(func() bool { return len(customs[minionSpawn](b.root.log.Entries(), customMinion)) == 2 })
		sid := customs[minionSpawn](b.root.log.Entries(), customMinion)[1].Session
		if lets[sid] == nil {
			t.Fatalf("[BR115] the second run's id is %q, want one of s3 to s5", sid)
		}
		waitClosed(t, "BR115", b.probeOf(sid).reached(1), "the second run's model call never began")
		notAnswered(t, "T13,BR115", second, "the turn did not wait for the second run")
		letTool()
		waitClosed(t, "BR115", atFinished, "s2, let go, never reached the point between its Inbox.Finished and its done")
		notAnswered(t, "T13,BR115", second, fmt.Sprintf("the turn answered while %s still ran (s2 finished in its inbox, its done open)", sid))
		letS2On()
		notAnswered(t, "T13,BR115", second, fmt.Sprintf("the turn answered while %s still ran (s2 done)", sid))
		lets[sid]()
		r := answeredNow(t, "T13,BR115", second, "the turn still waits once the second run ended")
		if held && r.err == nil {
			t.Errorf("[BR115] the held turn answered %q, want its error", r.resp.StopReason)
		}
		if !held && (r.err != nil || r.resp.StopReason != acp.StopReasonEndTurn) {
			t.Errorf("[BR115] the turn answered %q, %v; want end_turn", r.resp.StopReason, r.err)
		}
		b.endedWith(t, "BR115", "s2", statusCancelled)
	})
}

// cancelWaitSkippedAtInputEnd: a cancelled turn's drain, held by s2's tool,
// deaf to its stop, under a closeWait of an hour; the input ends
// (Agent.endConnection, as the input wrapper calls it): the turn answers
// cancelled at once; Agent.Close, reaching s2 through its root in sessions,
// returns nil within exitWait with s2 abandoned. s2's tool is let go and its
// tail waited for before the leg returns (L22, BR79).
func cancelWaitSkippedAtInputEnd(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		setCloseWait(t, time.Hour)
		setExitWait(t, 1500*time.Millisecond)
		b := newBG(t, "L22", Options{}, rootTurns()...)
		b.hold.deaf = true
		letTool := b.letTool(t)
		done := b.waitingOnS2(t, "L22")
		b.cancelRoot(t, "L22")
		notAnswered(t, "L22", done, "the cancelled turn answered before its drain, s2 still going")
		b.a.endConnection()
		r := answeredNow(t, "L22", done, "the cancelled turn's drain still waits after the input's end: it reads only its bound")
		if r.err != nil || r.resp.StopReason != acp.StopReasonCancelled {
			t.Errorf("[L22] the turn answered %q, %v; want cancelled", r.resp.StopReason, r.err)
		}
		start := time.Now()
		if err := b.a.Close(); err != nil {
			t.Errorf("[L22] Agent.Close = %v, want nil", err)
		}
		if since := time.Since(start); since > exitWait {
			t.Errorf("[L22,L21] Agent.Close returned %v after its call, want within exitWait %v", since, exitWait)
		}
		b.a.mu.Lock()
		abandoned := b.a.abandoned["s2"]
		b.a.mu.Unlock()
		if !abandoned {
			t.Error("[L22] s2, deaf past exitWait, is not in Agent.abandoned after Agent.Close")
		}
		letTool()
		nodeEnded(t, "L22,BR79", b.root, "s2")
		synctest.Wait() // the rest of s2's tail, past its node's End: the deferred terminal release reads closeWait (BR79)
	})
}

// lateEndAfterCancel: a run whose tool is deaf to its stop outlives its
// turn's cancel response (the drain bounded by closeWait); let go, it writes
// its own end, cancelled, into the open parent log, and its report, saying
// it was cancelled by the user, enters the next prompt (T11).
func lateEndAfterCancel(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		setCloseWait(t, 50*time.Millisecond)
		b := newBG(t, "T11", Options{}, rootTurns()...)
		b.hold.deaf = true
		letTool := b.letTool(t)
		done := b.waitingOnS2(t, "T11")
		b.cancelRoot(t, "T11")
		time.Sleep(closeWait) // the drain's bound, on the bubble's clock
		r := answeredNow(t, "T11", done, "the cancelled turn never answered past its drain's bound")
		if r.err != nil || r.resp.StopReason != acp.StopReasonCancelled {
			t.Errorf("[T11] the turn answered %q, %v; want cancelled", r.resp.StopReason, r.err)
		}
		if n, _ := b.endsOf("s2"); n != 0 {
			t.Fatalf("[T11] s2 ended (%d end(s)) before its tool was let go, want it outliving the turn's response", n)
		}
		letTool()
		b.endedWith(t, "T11", "s2", statusCancelled)
		if _, err := prompt(t, b.c, b.root.id, "next"); err != nil {
			t.Fatalf("[T11] the next prompt: %v", err)
		}
		reqs := b.probeOf("s1").Requests()
		got := reportsIn(reqs[len(reqs)-1])
		if len(got) != 1 || !strings.Contains(got[0], `session="s2"`) || !strings.Contains(got[0], "Cancelled by the user.") {
			t.Errorf("[T11] the next prompt's request holds the report(s) %q, want s2's, cancelled by the user", got)
		}
	})
}
