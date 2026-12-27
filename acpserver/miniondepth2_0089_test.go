package acpserver

import (
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	acp "github.com/maccavelli/acp-go-sdk2"

	"github.com/maccavelli/gobble-cli/jsonx"
	"github.com/maccavelli/gobble-cli/llm/llmtest"
	"github.com/maccavelli/gobble-cli/session"
	"github.com/maccavelli/gobble-cli/subagent"
)

// TestMinionDepth2_0089: a run's children at depth 2 (0089-MADR B16, MR15, L7).
// P5c pass 3b1 builds parent_ending_joins_children's onStop check (PLB16b,
// MR15's path 13); the rest of B16's leg is pass 3b2's; L7's leg is P6's.
func TestMinionDepth2_0089(t *testing.T) {
	t.Run("parent_ending_joins_children", parentEndingJoinsChildren)
	t.Run("queued_children_cancelled", queuedChildrenCancelled)
}

// queuedChildrenCancelled: on a level of one slot, a foreground depth-1 run
// s2 with two foreground depth-2 children: the first runs, its tool held
// until its context ends; the second waits Queued for the level's slot. s2's
// model call is let go, so s2 ends with a child queued: the queued child ends
// cancelled without opening (no session, no file, no model call), the running
// one ends cancelled, and both ends are in s2's file (0089-MADR L7, B2, B16;
// PLL7).
func queuedChildrenCancelled(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		st := newRollStore()
		b := newBG(t, "L7", Options{Store: st, Subagents: SubagentLimits{MaxConcurrent: 1}}, llmtest.Text("ok"))
		s2 := b.minion("s2", llmtest.Text("depth-1 done"))
		letS2 := s2.holdCall(1)
		t.Cleanup(letS2)
		b.letTool(t)
		parent, err := (&minionTask{a: b.a, parent: b.root}).Start(t.Context(), minionJob("read"), nil)
		if err != nil {
			t.Fatalf("[L7] start s2: %v", err)
		}
		<-s2.reached(1)
		ms := b.session("s2")
		if ms == nil {
			t.Fatal("[L7] s2's session is not open while its call is held")
		}
		b.fallback = holdTurns() // the running child's: its tool is the fixture's hold
		child := func() subagent.Run {
			job := holdJob()
			job.Background, job.Report, job.Depth = false, nil, 2
			run, err := (&minionTask{a: b.a, parent: ms}).Start(t.Context(), job, nil)
			if err != nil {
				t.Fatalf("[L7] start a depth-2 child: %v", err)
			}
			return run
		}
		running := child()
		waitClosed(t, "L7", b.hold.entered, "the first child's tool never began")
		queued := child()
		synctest.Wait()
		if n, ok := b.root.runs.Lookup(queued.Session()); !ok || n.State != subagent.Queued {
			t.Fatalf("[L7] the second child %s is in state %v (held %v), want Queued behind the first", queued.Session(), n.State, ok)
		}
		letS2()
		waitRun(t, "L7", parent)
		waitRun(t, "L7", running)
		waitRun(t, "L7", queued)
		synctest.Wait()
		qid := queued.Session()
		if got := endStatuses(ms.log.Entries(), qid); !slices.Equal(got, []string{string(statusCancelled)}) {
			t.Errorf("[L7,B2] s2's file holds the end(s) %q of its queued child %s, want one, cancelled", got, qid)
		}
		if b.session(acp.SessionId(qid)) != nil {
			t.Errorf("[L7,B2] the queued child %s has a session, want none: it never opens", qid)
		}
		if _, _, _, err := st.Read(t.Context(), session.ID(qid)); err == nil {
			t.Errorf("[L7,B2] the store holds a file of the queued child %s, want none", qid)
		}
		if n := len(b.probeOf(qid).Requests()); n != 0 {
			t.Errorf("[L7,B2] the queued child %s made %d model call(s), want none", qid, n)
		}
		if got := endStatuses(ms.log.Entries(), running.Session()); !slices.Equal(got, []string{string(statusCancelled)}) {
			t.Errorf("[L7,B16] s2's file holds the end(s) %q of its running child %s, want one, cancelled", got, running.Session())
		}
	})
}

// closeDepth2BeforeRollup is TestMinionClose_0089's depth2_before_depth1_rollup
// (agentClose false: the root's session/close) and its twin agent_close
// (Agent.Close), 0089-MADR BR116, L2, E8, B16: a depth-1 background run s2 and
// its depth-2 child, each model call held until its context ends; the root's
// close, its deadline an hour on the fake clock, stops both. The child is held
// at Ending's entry (beforeMinionEnd) until the bubble is durably blocked, so
// s2 has reached its Ending's join by then: s2's join stops the child through
// Tree.Stop with CauseParentEnded (onStop records it), the child's end lands
// in s2's file before s2's roll-up lands in the root's (the append order
// across both files), both end interrupted, and the close answers.
func closeDepth2BeforeRollup(t *testing.T, agentClose bool) {
	synctest.Test(t, func(t *testing.T) {
		setCloseWait(t, time.Hour)
		setExitWait(t, time.Hour)
		var childID atomic.Value // string
		var mu sync.Mutex
		var joinStops int // CauseParentEnded stops of the child, by s2's join
		hooks := &subagent.Hooks{OnStop: func(id string, c subagent.Cause, _ bool) {
			if want, _ := childID.Load().(string); want != "" && id == want && c == subagent.CauseParentEnded {
				mu.Lock()
				joinStops++
				mu.Unlock()
			}
		}}
		st := newRollStore()
		var order []string // "end <id> <status>" and "roll-up <id>", across every file
		st.before = func(e session.Entry) {
			var end minionEnd
			switch {
			case e.CustomType == customMinionEnd && jsonx.Unmarshal(e.Data, &end) == nil:
				mu.Lock()
				order = append(order, "end "+end.Session+" "+end.Status)
				mu.Unlock()
			default:
				if m, ok := markOf(e); ok {
					mu.Lock()
					order = append(order, "roll-up "+m.Session)
					mu.Unlock()
				}
			}
		}
		b := newBG(t, "BR116", Options{Store: st, treeHooks: hooks}, llmtest.Text("ok"))
		s2 := b.minion("s2", llmtest.Text("never"))
		t.Cleanup(s2.holdCall(1))
		childAtEnd, letChild := make(chan struct{}), make(chan struct{})
		var letOnce sync.Once
		letChildGo := func() { letOnce.Do(func() { close(letChild) }) }
		t.Cleanup(letChildGo)
		var childModel atomic.Pointer[probe]
		b.a.afterOpen = func(id acp.SessionId) { // set before any run starts
			if id == "s2" {
				return
			}
			p := b.minion(string(id), llmtest.Text("never"))
			t.Cleanup(p.holdCall(1))
			childModel.Store(p)
			childID.Store(string(id))
		}
		b.a.beforeMinionEnd = func(r *minionRun) {
			if want, _ := childID.Load().(string); want != "" && string(r.id) == want {
				close(childAtEnd)
				<-letChild
			}
		}
		parent := b.startRun(t, b.root, 1)
		<-s2.reached(1)
		ms := b.session("s2")
		if ms == nil {
			t.Fatal("[BR116] s2's session is not open while its call is held")
		}
		child := b.startRun(t, ms, 2)
		spin(func() bool { return childModel.Load() != nil })
		<-childModel.Load().reached(1)
		closed := make(chan error, 1)
		if agentClose {
			go func() { closed <- b.a.Close() }()
		} else {
			closing := b.closeAsync(t)
			go func() { closed <- <-closing }()
		}
		waitClosed(t, "BR116", childAtEnd, "the close never took the child into Ending")
		synctest.Wait() // s2 is in its Ending's join, or past it
		letChildGo()
		if err := <-closed; err != nil {
			t.Errorf("[BR116,L2] the root's close answered %v, want success", err)
		}
		waitRun(t, "BR116", parent)
		waitRun(t, "BR116", child)
		nodeEnded(t, "BR116,BR72", b.root, child.Session())
		nodeEnded(t, "BR116,BR72", b.root, "s2")
		synctest.Wait() // the rest of each tail
		mu.Lock()
		got, stops := append([]string(nil), order...), joinStops
		mu.Unlock()
		if stops == 0 {
			t.Errorf("[B16,MR15] onStop recorded no CauseParentEnded for the child %s at the close: s2's Ending did not stop it through Tree.Stop",
				child.Session())
		}
		childEnd := slices.Index(got, "end "+child.Session()+" "+string(statusInterrupted))
		parentEnd := slices.Index(got, "end s2 "+string(statusInterrupted))
		parentRoll := slices.Index(got, "roll-up s2")
		if childEnd < 0 || parentEnd < 0 {
			t.Errorf("[BR116,L2] the appends ran %q: want the child %s's end and s2's, each interrupted", got, child.Session())
		}
		if childEnd < 0 || parentRoll < 0 || childEnd > parentRoll {
			t.Errorf("[B16,E8] the appends ran %q at the close: want the child %s's end before s2's roll-up, its join before s2's writes",
				got, child.Session())
		}
	})
}

// parentEndingJoinsChildren: a depth-1 run s2 with a depth-2 child whose
// model call is held; s2's call is let go, so s2 ends while its child runs.
// s2's Ending stops the child through Tree.Stop with CauseParentEnded: the
// tree hook onStop records the child's signal closed with CauseParentEnded
// while the child's context has not ended (its held call not yet ended by
// it), then the child ends (0089-MADR B16, MR15 path 13). The child's id is
// drawn at its start, so its model is set at the hook afterOpen, before its
// first call.
func parentEndingJoinsChildren(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var childID atomic.Value // string
		var childModel atomic.Pointer[probe]
		var childRun atomic.Pointer[minionRun]
		var mu sync.Mutex
		var endedAtStop []bool // per CauseParentEnded stop of the child: had its context ended
		hooks := &subagent.Hooks{OnStop: func(id string, c subagent.Cause, _ bool) {
			if want, _ := childID.Load().(string); want == "" || id != want || c != subagent.CauseParentEnded {
				return
			}
			// The child's context: its run's own, which a stop path cancels after
			// the signal closes (MR1, B12), and its held model call's, which the
			// node's context reaches.
			p, run := childModel.Load(), childRun.Load()
			ended := p != nil && chanClosed(p.cancelled(1)) || run != nil && run.ctx.Err() != nil
			mu.Lock()
			endedAtStop = append(endedAtStop, ended)
			mu.Unlock()
		}}
		// The order of the ends and roll-ups appended, across every file, so the
		// child's end is seen to land before s2's roll-up (B16, E8; PLB16).
		st := newRollStore()
		var order []string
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
		b := newBG(t, "B16", Options{Store: st, treeHooks: hooks}, llmtest.Text("ok"))
		// s2's one model call panics once let go: a turn that ends, by error
		// or not, is held while its runs go (T1, R98), and a stop of s2 would
		// cancel its child's context with its own; the panic, recovered by the
		// run (B14, B30), takes s2 into Ending with its child live and its
		// child's context not ended.
		s2 := b.minion("s2", llmtest.Text("never"))
		parentGo := make(chan struct{})
		var letOnce sync.Once
		letParent := func() { letOnce.Do(func() { close(parentGo) }) }
		t.Cleanup(letParent)
		s2.onCall(1, func() {
			<-parentGo
			panic("the parent's model call panics")
		})
		childOpened := make(chan struct{})
		var letChild atomic.Pointer[func()]
		t.Cleanup(func() {
			if let := letChild.Load(); let != nil {
				(*let)()
			}
		})
		b.a.afterOpen = func(id acp.SessionId) {
			if id == "s2" {
				return
			}
			p := b.minion(string(id), llmtest.Text("never"))
			let := p.holdCall(1)
			letChild.Store(&let)
			childModel.Store(p)
			childID.Store(string(id))
			close(childOpened)
		}
		parent := b.startRun(t, b.root, 1)
		<-s2.reached(1)
		ms := b.session("s2")
		if ms == nil {
			t.Fatal("[B16] s2's session is not open while its call is held")
		}
		child := b.startRun(t, ms, 2)
		childRun.Store(child)
		<-childOpened
		<-childModel.Load().reached(1)
		letParent()
		waitRun(t, "B16", parent)
		mu.Lock()
		seen := append([]bool(nil), endedAtStop...)
		mu.Unlock()
		if len(seen) == 0 {
			t.Errorf("[B16,MR15] onStop recorded no CauseParentEnded for the child %s as its parent s2 ended: s2's Ending did not stop it through Tree.Stop",
				child.Session())
		}
		for _, ended := range seen {
			if ended {
				t.Errorf("[B16,MR15] the child %s's signal was closed with CauseParentEnded after its context had ended, want before", child.Session())
			}
		}
		waitRun(t, "B16", child)
		nodeEnded(t, "B16,BR72", b.root, child.Session())
		nodeEnded(t, "B16,BR72", b.root, "s2")
		synctest.Wait() // the rest of each tail
		if !chanClosed(child.Done()) {
			t.Errorf("[B16] s2 ended with its child %s's done open, want it joined", child.Session())
		}
		mu.Lock()
		got := append([]string(nil), order...)
		mu.Unlock()
		childEnd, parentRoll := slices.Index(got, "end "+child.Session()), slices.Index(got, "roll-up s2")
		if childEnd < 0 || parentRoll < 0 || childEnd > parentRoll {
			t.Errorf("[B16,E8] the appends ran %q: want the child %s's end before s2's roll-up, its join before s2's writes",
				got, child.Session())
		}
	})
}
