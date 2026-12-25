package acpserver

import (
	"testing"
	"testing/synctest"
	"time"

	acp "github.com/maccavelli/acp-go-sdk2"

	"github.com/maccavelli/gobble-cli/llm/llmtest"
	"github.com/maccavelli/gobble-cli/subagent"
)

// P5c's foreground wait (0089-MADR T5, MR1, MR13, MR14, BR104; 0089-PLAN
// P5c, pass 3a): the root's turn waits in its minion call for a foreground
// run's done, whose one interrupt is the root's turn signal; the call's
// context's end decides nothing. Each leg runs in a synctest bubble.

// TestMinionForeground_0089: T5's wait_by_trigger, four triggers and two held
// legs. The depth-1 wait on a depth-2 run is T14's cascade_depth2, P6's.
func TestMinionForeground_0089(t *testing.T) {
	t.Run("wait_by_trigger", func(t *testing.T) {
		t.Run("session_cancel", func(t *testing.T) { waitByTrigger(t, false, fireSessionCancel, subagent.CauseTurn) })
		t.Run("session_close", func(t *testing.T) { waitByTrigger(t, false, fireSessionClose, subagent.CauseClose) })
		t.Run("connection_dropped", func(t *testing.T) { waitByTrigger(t, true, fireConnectionDropped, subagent.CauseExit) })
		t.Run("agent_close", func(t *testing.T) { waitByTrigger(t, false, fireAgentClose, subagent.CauseExit) })
		t.Run("session_cancel_held", waitCancelHeld)
		t.Run("session_close_held", waitCloseHeld)
	})
}

// fgCall is a reply that calls the minion tool in the foreground.
func fgCall(id string) llmtest.Turn {
	return llmtest.ToolCall(id, "minion", `{"description":"look","prompt":"the task","background":false}`)
}

// fgTurns are the root's replies in a leg whose turn waits in a foreground
// call on s2.
func fgTurns() []llmtest.Turn {
	return []llmtest.Turn{fgCall("c1"), llmtest.Text("after"), llmtest.Text("more")}
}

// waitingInCall sends the root's prompt (raw when p is set) and returns once
// its foreground call waits on s2, whose tool has begun, with s2's run.
func (b *bgFixture) waitingInCall(t *testing.T, row string, p *rawPeer) (<-chan promptRes, *minionRun) {
	t.Helper()
	b.minion("s2", holdTurns()...)
	var done <-chan promptRes
	if p != nil {
		raw := p.prompt("5", b.root.id, "go")
		out := make(chan promptRes, 1)
		go func() { a := <-raw; out <- promptRes{err: rawErr(a)} }()
		done = out
	} else {
		done = b.promptAsync(t, "go")
	}
	waitClosed(t, row, b.hold.entered, "s2's tool never began")
	run := b.rootConn().runOf("s2")
	if run == nil || run.background {
		t.Fatalf("[%s] s2 is not a foreground run bound in the root's holder", row)
	}
	return done, run
}

// waitReturned checks that the foreground wait has returned, once the
// bubble is durably blocked, with the report of status want.
func waitReturned(t *testing.T, row string, run *minionRun, want subagent.Status, what string) {
	t.Helper()
	synctest.Wait()
	if !chanClosed(run.Done()) {
		t.Fatalf("[%s] %s", row, what)
	}
	if o := run.Outcome(); o.Status != want {
		t.Errorf("[%s] the wait returned the report %q (%v), want %s", row, o.Status, o.Err, want)
	}
}

// waitByTrigger: the root's turn waits in a foreground call on s2, whose
// tool blocks until its context ends; fire's trigger lands. A cancel's cause
// drains: the wait returns the cancelled report once s2's turn has returned;
// a close's cause returns at once with the interrupted report. Every stop's
// cause is the trigger's, at onStop, on the turn's signal and s2's (T5, T4,
// BR104).
func waitByTrigger(t *testing.T, served bool, fire func(*testing.T, *bgFixture, *rawPeer) func(), cause subagent.Cause) {
	synctest.Test(t, func(t *testing.T) {
		setCloseWait(t, time.Hour)
		stops := &stopLog{}
		var (
			b *bgFixture
			p *rawPeer
		)
		if served {
			b, p = newServedBG(t, "T5", Options{treeHooks: stops.hooks()}, servedConfig{}, fgTurns()...)
		} else {
			b = newBG(t, "T5", Options{treeHooks: stops.hooks()}, fgTurns()...)
		}
		b.letTool(t)
		done, run := b.waitingInCall(t, "T5", p)
		wait := fire(t, b, p)
		want := subagent.Status(statusInterrupted)
		if cause == subagent.CauseTurn {
			want = statusCancelled
		}
		waitReturned(t, "T5", run, want, "the foreground wait did not return after the trigger")
		wait()
		if cause == subagent.CauseTurn {
			r := answeredNow(t, "T5", done, "the cancelled turn never answered")
			if r.err != nil || r.resp.StopReason != acp.StopReasonCancelled {
				t.Errorf("[T5] the cancelled turn answered %q, %v; want cancelled", r.resp.StopReason, r.err)
			}
		}
		onlyCause(t, "T5", stops, cause, "s1", "s2")
		b.endedWith(t, "T5", "s2", want)
	})
}

// waitCancelHeld: Agent.Cancel held at beforeCancel after the SDK has
// cancelled the turn's context: the wait is still blocked at the hold, no
// stop recorded, s2 not ended; let go, the wait returns the cancelled report
// (T5, MR1).
func waitCancelHeld(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		setCloseWait(t, time.Hour)
		stops := &stopLog{}
		b := newBG(t, "T5", Options{treeHooks: stops.hooks()}, fgTurns()...)
		b.letTool(t)
		hold := newHoldAt()
		t.Cleanup(hold.release)
		b.a.beforeCancel = func(acp.SessionId) { hold.at() }
		done, run := b.waitingInCall(t, "T5", nil)
		b.cancelRoot(t, "T5")
		waitClosed(t, "T5", hold.entered, "Agent.Cancel was never entered")
		synctest.Wait()
		if chanClosed(run.Done()) {
			t.Errorf("[T5] the wait returned (%q) on its call's context's end while Agent.Cancel was held", run.Outcome().Status)
		}
		heldUnstopped(t, "T5", b, stops)
		hold.release()
		waitReturned(t, "T5", run, statusCancelled, "the wait did not return once Agent.Cancel was let go")
		answeredNow(t, "T5", done, "the cancelled turn never answered")
		onlyCause(t, "T5", stops, subagent.CauseTurn, "s1", "s2")
		b.endedWith(t, "T5", "s2", statusCancelled)
	})
}

// waitCloseHeld: closeSessionOn held at beforeClose after the SDK has
// cancelled the turn's context: while held, the wait is blocked, onStop has
// recorded no stop and s2 has not ended; let go, the wait returns the
// interrupted report and s2 ends interrupted (T5, BR104).
func waitCloseHeld(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		setCloseWait(t, time.Hour)
		stops := &stopLog{}
		b := newBG(t, "T5", Options{treeHooks: stops.hooks()}, fgTurns()...)
		b.letTool(t)
		hold := newHoldAt()
		t.Cleanup(hold.release)
		b.a.beforeClose = func(acp.SessionId) { hold.at() }
		_, run := b.waitingInCall(t, "T5", nil)
		closed := b.closeAsync(t)
		waitClosed(t, "T5", hold.entered, "closeSessionOn was never entered")
		synctest.Wait()
		if chanClosed(run.Done()) {
			t.Errorf("[T5] the wait returned (%q) while the close was held", run.Outcome().Status)
		}
		heldUnstopped(t, "T5", b, stops)
		hold.release()
		waitReturned(t, "T5,BR104", run, statusInterrupted, "the wait did not return once the close was let go")
		if err := <-closed; err != nil {
			t.Fatalf("[T5] session/close: %v", err)
		}
		onlyCause(t, "T5", stops, subagent.CauseClose, "s1", "s2")
		b.endedWith(t, "T5", "s2", statusInterrupted)
	})
}
