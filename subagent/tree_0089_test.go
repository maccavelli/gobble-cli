package subagent

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
)

// testRoot is the root session's id in these tests.
const testRoot = "root"

// newTestTree is a tree for root testRoot, with c's settings and these
// defaults: 4 per level, depth 2.
func newTestTree(t *testing.T, c TreeConfig) *Tree {
	t.Helper()
	c.Root = testRoot
	if c.PerLevel == 0 {
		c.PerLevel = 4
	}
	if c.MaxDepth == 0 {
		c.MaxDepth = 2
	}
	return NewRunTree(t.Context(), c)
}

// admitted admits a and commits it, failing the test, tagged row, on a
// refusal.
func admitted(t *testing.T, row string, tr *Tree, a Admission) *Node {
	t.Helper()
	g, err := tr.Admit(a)
	if err != nil {
		t.Fatalf("[%s] Admit(%+v): %v", row, a, err)
	}
	n := g.Commit()
	if n == nil {
		t.Fatalf("[%s] Commit of %s returned no node", row, a.ID)
	}
	return n
}

// refusedWith asserts that a is refused with want, and that no node of its
// id is registered.
func refusedWith(t *testing.T, row string, tr *Tree, a Admission, want string) {
	t.Helper()
	g, err := tr.Admit(a)
	if err == nil {
		t.Errorf("[%s] Admit(%+v) admitted, want %q", row, a, want)
		g.Drop()
		return
	}
	if err.Error() != want {
		t.Errorf("[%s] Admit(%+v) = %q, want %q", row, a, err, want)
	}
	if nodeOf(tr, a.ID) != nil {
		t.Errorf("[%s] the refused %s is registered", row, a.ID)
	}
}

// nodeOf is the live node id, or nil.
func nodeOf(tr *Tree, id string) *Node {
	tr.mu.Lock()
	defer tr.mu.Unlock()
	return tr.nodes[id]
}

// stateOf is n's state, read under the tree's lock.
func stateOf(tr *Tree, n *Node) State {
	tr.mu.Lock()
	defer tr.mu.Unlock()
	return n.State
}

// stopEvent is one onStop call.
type stopEvent struct {
	id     string
	cause  Cause
	closed bool
}

// stopLog records onStop's calls; its record runs under Tree.mu.
type stopLog struct {
	mu     sync.Mutex
	events []stopEvent
}

func (l *stopLog) record(id string, c Cause, closed bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.events = append(l.events, stopEvent{id, c, closed})
}

func (l *stopLog) all() []stopEvent {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]stopEvent(nil), l.events...)
}

// closes counts, per signal, the onStop calls that closed it.
func (l *stopLog) closes() map[string]int {
	n := map[string]int{}
	for _, e := range l.all() {
		if e.closed {
			n[e.id]++
		}
	}
	return n
}

// endNode is the owner's end of a run that never opened: cancelled, then its
// end written.
func endNode(t *testing.T, row string, tr *Tree, n *Node) {
	t.Helper()
	if err := tr.Move(n, Cancelled); err != nil {
		t.Fatalf("[%s] %s to Ending: %v", row, n.ID, err)
	}
	if err := tr.End(n, EndWritten); err != nil {
		t.Fatalf("[%s] %s's end: %v", row, n.ID, err)
	}
}

// TestStopSignal_0089 holds B32: one stop signal per run, closed once, its
// cause ranked until the owner freezes it, and every stop path closing
// signals before it cancels any context.
func TestStopSignal_0089(t *testing.T) {
	t.Run("first_close_wins", func(t *testing.T) {
		var s StopSignal
		if isClosed(s.Stopped()) {
			t.Fatalf("[B32] a new signal is closed")
		}
		if !s.Close(CauseTurn) {
			t.Errorf("[B32] the first Close reported no close")
		}
		if s.Close(CauseTurn) || s.Close(CauseExit) {
			t.Errorf("[B32] a later Close reported a close")
		}
		if !isClosed(s.Stopped()) {
			t.Errorf("[B32] Stopped is open after Close")
		}
	})
	t.Run("ranked_cause", func(t *testing.T) {
		var s StopSignal
		s.Close(CauseTurn)
		s.Close(CauseExit)
		if got := s.Cause(); got != CauseExit {
			t.Errorf("[B32] turn then exit: cause %s, want exit", causeName(got))
		}
		var u StopSignal
		u.Close(CauseExit)
		u.Close(CauseTurn)
		if got := u.Cause(); got != CauseExit {
			t.Errorf("[B32] exit then turn: cause %s, want exit", causeName(got))
		}
	})
	t.Run("frozen_at_ending", func(t *testing.T) {
		var s StopSignal
		s.Close(CauseTurn)
		s.Freeze()
		s.Close(CauseExit)
		if got := s.Cause(); got != CauseTurn {
			t.Errorf("[B32] a cause after Freeze was recorded: %s, want turn", causeName(got))
		}
		var open StopSignal
		open.Freeze()
		if !open.Close(CauseExit) || !isClosed(open.Stopped()) {
			t.Errorf("[B32] Close after Freeze did not close an open signal")
		}
		if got := open.Cause(); got != CauseNone {
			t.Errorf("[B32] Close after Freeze recorded %s, want none", causeName(got))
		}
		// The owner freezes its node's signal at Ending's entry.
		tr := newTestTree(t, TreeConfig{})
		n := admitted(t, "B32", tr, Admission{ID: "m1", Depth: 1})
		tr.Stop("m1", CauseUser)
		if err := tr.Move(n, Cancelled); err != nil {
			t.Fatalf("[B32] m1 to Ending: %v", err)
		}
		tr.Shutdown(CauseExit)
		if got := n.stop.Cause(); got != CauseUser {
			t.Errorf("[B32] a Shutdown after Ending's entry recorded %s on the run, want user", causeName(got))
		}
	})
	t.Run("cascade_to_children", cascadeToChildren)
	t.Run("root_stop_closes_turn", func(t *testing.T) {
		tr := newTestTree(t, TreeConfig{})
		turn := tr.BeginTurn()
		m1 := admitted(t, "B32", tr, Admission{ID: "m1", Depth: 1})
		m2 := admitted(t, "B32", tr, Admission{ID: "m2", Parent: "m1", Depth: 2})
		tr.Stop(testRoot, CauseTurn)
		for _, s := range []struct {
			id  string
			sig *StopSignal
		}{{testRoot, turn}, {"m1", m1.stop}, {"m2", m2.stop}} {
			if !isClosed(s.sig.Stopped()) || s.sig.Cause() != CauseTurn {
				t.Errorf("[B32] after Stop of the root: %s's signal closed %v, cause %s, want closed with turn",
					s.id, isClosed(s.sig.Stopped()), causeName(s.sig.Cause()))
			}
		}
		tr.mu.Lock()
		rootStopping, m1Stopping, m2Stopping := tr.root.Stopping, m1.Stopping, m2.Stopping
		tr.mu.Unlock()
		if rootStopping {
			t.Errorf("[B32] Stop of the root marked the root Stopping")
		}
		if !m1Stopping || !m2Stopping {
			t.Errorf("[B32] Stop of the root left a run unmarked: m1 %v, m2 %v", m1Stopping, m2Stopping)
		}
	})
	t.Run("shutdown_closes_first", shutdownClosesFirst)
	t.Run("begin_turn_after_shutdown", func(t *testing.T) {
		tr := newTestTree(t, TreeConfig{})
		tr.Shutdown(CauseClose)
		s := tr.BeginTurn()
		if !isClosed(s.Stopped()) {
			t.Errorf("[B32] BeginTurn on a closing tree returned an open signal")
		}
		if got := s.Cause(); got != CauseClose {
			t.Errorf("[B32] BeginTurn on a closing tree: cause %s, want close", causeName(got))
		}
		tr.EndTurn(s)
		tr.mu.Lock()
		cur := tr.root.stop
		tr.mu.Unlock()
		if cur != nil {
			t.Errorf("[B32] EndTurn left the turn's signal current")
		}
	})
}

// cascadeToChildren stops a depth-1 node with a depth-2 child: both signals
// close with the cause before either context ends.
func cascadeToChildren(t *testing.T) {
	tr := newTestTree(t, TreeConfig{})
	var log stopLog
	var mu sync.Mutex
	var ended []string
	d1 := admitted(t, "B32", tr, Admission{ID: "d1", Depth: 1})
	d2 := admitted(t, "B32", tr, Admission{ID: "d2", Parent: "d1", Depth: 2})
	tr.hooks = &Hooks{OnStop: func(id string, c Cause, closed bool) {
		log.record(id, c, closed)
		for _, n := range []*Node{d1, d2} {
			if n.ctx.Err() != nil {
				mu.Lock()
				ended = append(ended, fmt.Sprintf("%s at %s's stop", n.ID, id))
				mu.Unlock()
			}
		}
	}}
	tr.Stop("d1", CauseUser)
	for _, n := range []*Node{d1, d2} {
		if !isClosed(n.stop.Stopped()) || n.stop.Cause() != CauseUser {
			t.Errorf("[B32] after Stop of d1: %s's signal closed %v, cause %s, want closed with user",
				n.ID, isClosed(n.stop.Stopped()), causeName(n.stop.Cause()))
		}
		if n.ctx.Err() == nil {
			t.Errorf("[B32] after Stop of d1: %s's context is live", n.ID)
		}
	}
	if len(ended) > 0 {
		t.Errorf("[B32] a context ended before its signal closed: %v", ended)
	}
	if got := log.closes(); got["d1"] != 1 || got["d2"] != 1 {
		t.Errorf("[B32] onStop's closes = %v, want d1 and d2 once each", got)
	}
}

// shutdownClosesFirst checks, at each onStop of a Shutdown, that no node's
// context and not the tree's has ended yet.
func shutdownClosesFirst(t *testing.T) {
	tr := newTestTree(t, TreeConfig{})
	m1 := admitted(t, "B32", tr, Admission{ID: "m1", Depth: 1})
	m2 := admitted(t, "B32", tr, Admission{ID: "m2", Parent: "m1", Depth: 2})
	turn := tr.BeginTurn()
	var mu sync.Mutex
	var ended []string
	var stops int
	tr.hooks = &Hooks{OnStop: func(id string, _ Cause, _ bool) {
		mu.Lock()
		defer mu.Unlock()
		stops++
		if tr.ctx.Err() != nil {
			ended = append(ended, "the tree's at "+id)
		}
		for _, n := range []*Node{m1, m2} {
			if n.ctx.Err() != nil {
				ended = append(ended, n.ID+"'s at "+id)
			}
		}
	}}
	tr.Shutdown(CauseClose)
	if stops != 3 {
		t.Errorf("[B32] onStop ran %d times for a turn and two runs, want 3", stops)
	}
	if len(ended) > 0 {
		t.Errorf("[B32] a context ended before Shutdown closed every signal: %v", ended)
	}
	for _, s := range []*StopSignal{turn, m1.stop, m2.stop} {
		if !isClosed(s.Stopped()) || s.Cause() != CauseClose {
			t.Errorf("[B32] after Shutdown a signal is open or not close: %s", causeName(s.Cause()))
		}
	}
	if tr.ctx.Err() == nil || m1.ctx.Err() == nil || m2.ctx.Err() == nil {
		t.Errorf("[B32] after Shutdown a context is live: tree %v, m1 %v, m2 %v", tr.ctx.Err(), m1.ctx.Err(), m2.ctx.Err())
	}
}

// TestAdmit_0089 holds Phase A's admission under the fence (A rows, H9,
// A17, RS7's core leg).
func TestAdmit_0089(t *testing.T) {
	t.Run("slot_free", func(t *testing.T) {
		tr := newTestTree(t, TreeConfig{})
		g, err := tr.Admit(Admission{ID: "m1", Depth: 1})
		if err != nil {
			t.Fatalf("[A1] Admit: %v", err)
		}
		n := nodeOf(tr, "m1")
		if n == nil {
			t.Fatalf("[A1] the admitted m1 is not registered before Commit")
		}
		if s := stateOf(tr, n); s != Admitted {
			t.Errorf("[A1] m1 is %s, want Admitted", stateName(s))
		}
		if r, q := poolCounts(tr.pools[0]); r != 1 || q != 0 {
			t.Errorf("[A1] level 1: %d running, %d queued, want 1 and 0", r, q)
		}
		if got := g.Commit(); got != n {
			t.Errorf("[A1] Commit returned %p, want the registered node %p", got, n)
		}
		if isClosed(n.done) {
			t.Errorf("[A1] the committed node's done is closed")
		}
	})
	t.Run("queued", func(t *testing.T) {
		tr := newTestTree(t, TreeConfig{PerLevel: 1})
		admitted(t, "A2", tr, Admission{ID: "m1", Depth: 1})
		n := admitted(t, "A2", tr, Admission{ID: "m2", Depth: 1})
		if s := stateOf(tr, n); s != Queued {
			t.Errorf("[A2] m2 with every slot taken is %s, want Queued", stateName(s))
		}
		if r, q := poolCounts(tr.pools[0]); r != 1 || q != 1 {
			t.Errorf("[A2] level 1: %d running, %d queued, want 1 and 1", r, q)
		}
	})
	t.Run("queue_full_refused", func(t *testing.T) {
		tr := newTestTree(t, TreeConfig{PerLevel: 1})
		admitted(t, "A3", tr, Admission{ID: "m1", Depth: 1})
		admitted(t, "A3", tr, Admission{ID: "m2", Depth: 1})
		refusedWith(t, "A3", tr, Admission{ID: "m3", Depth: 1},
			"Minion limit reached: 1 running and 1 waiting at this level. Use the reports you have, wait for one, or do the task yourself.")
		if r, q := poolCounts(tr.pools[0]); r != 1 || q != 1 {
			t.Errorf("[A3] level 1 after the refusal: %d running, %d queued, want 1 and 1", r, q)
		}
	})
	t.Run("depth_refused", func(t *testing.T) {
		const want = "Minion depth limit reached. Do the task yourself."
		one := newTestTree(t, TreeConfig{MaxDepth: 1})
		admitted(t, "A5", one, Admission{ID: "m1", Depth: 1})
		refusedWith(t, "A5", one, Admission{ID: "c1", Parent: "m1", Depth: 2}, want)
		two := newTestTree(t, TreeConfig{MaxDepth: 2})
		admitted(t, "A5", two, Admission{ID: "m1", Depth: 1})
		admitted(t, "A5", two, Admission{ID: "c1", Parent: "m1", Depth: 2})
		refusedWith(t, "A5", two, Admission{ID: "g1", Parent: "c1", Depth: 3}, want)
		refusedWith(t, "A5", two, Admission{ID: "z1", Depth: 0}, want)
	})
	t.Run("budget_refused", budgetRefused)
	t.Run("budget_ended_counted", budgetEndedCounted)
	t.Run("closing_refused", func(t *testing.T) {
		tr := newTestTree(t, TreeConfig{})
		tr.Shutdown(CauseClose)
		refusedWith(t, "A7", tr, Admission{ID: "m1", Depth: 1}, "The session is closing; no minion can start.")
		if r, q := poolCounts(tr.pools[0]); r != 0 || q != 0 {
			t.Errorf("[A7] the refused start took a place: %d running, %d queued", r, q)
		}
	})
	t.Run("parent_stopping_refused", func(t *testing.T) {
		const want = "This minion is stopping; it cannot start minions."
		tr := newTestTree(t, TreeConfig{})
		admitted(t, "A8", tr, Admission{ID: "m1", Depth: 1})
		tr.Stop("m1", CauseUser)
		refusedWith(t, "A8", tr, Admission{ID: "c1", Parent: "m1", Depth: 2}, want)
		m2 := admitted(t, "A8", tr, Admission{ID: "m2", Depth: 1})
		for _, in := range []Input{GoroutineRuns, Opened, TurnReturned} { // to Ending: past Running
			if err := tr.Move(m2, in); err != nil {
				t.Fatalf("[A8] m2 on %s: %v", inputName(in), err)
			}
		}
		refusedWith(t, "A8", tr, Admission{ID: "c2", Parent: "m2", Depth: 2}, want)
	})
	t.Run("concurrent_parents", concurrentParents)
	t.Run("budget_concurrent", budgetConcurrent)
	t.Run("drop_after_commit_noop", func(t *testing.T) {
		tr := newTestTree(t, TreeConfig{})
		g, err := tr.Admit(Admission{ID: "m1", Depth: 1})
		if err != nil {
			t.Fatalf("[A17] Admit: %v", err)
		}
		n := g.Commit()
		g.Drop()
		if isClosed(n.done) {
			t.Errorf("[A17] Drop after Commit closed the run's done")
		}
		if nodeOf(tr, "m1") != n {
			t.Errorf("[A17] Drop after Commit removed the node")
		}
		if r, _ := poolCounts(tr.pools[0]); r != 1 {
			t.Errorf("[A17] Drop after Commit freed the place: %d running, want 1", r)
		}
	})
	t.Run("with_predecessor", func(t *testing.T) {
		tr := newTestTree(t, TreeConfig{PerLevel: 1})
		n := admitted(t, "RS7", tr, Admission{ID: "r2", Depth: 1, Predecessor: "r1"})
		if s := stateOf(tr, n); s != AwaitingPredecessor {
			t.Errorf("[RS7] the replacement is %s, want AwaitingPredecessor", stateName(s))
		}
		if r, q := poolCounts(tr.pools[0]); r != 0 || q != 1 {
			t.Errorf("[RS7] level 1 with the replacement held: %d running, %d queued, want 0 and 1", r, q)
		}
		fresh := admitted(t, "RS7", tr, Admission{ID: "m3", Depth: 1})
		if s := stateOf(tr, fresh); s != Admitted {
			t.Errorf("[RS7] a fresh spawn beside the held replacement is %s, want Admitted on the free slot", stateName(s))
		}
	})
}

// concurrentParents admits 50 starts at once from the root and four
// depth-1 parents over full queues, asserting at every hook, and at the end,
// that each level's nodes equal its pool's running plus queued (A14).
func concurrentParents(t *testing.T) {
	tr := newTestTree(t, TreeConfig{PerLevel: 4})
	var parents []*Node
	for i := range 4 {
		parents = append(parents, admitted(t, "A14", tr, Admission{ID: fmt.Sprintf("p%d", i), Depth: 1}))
	}
	var mu sync.Mutex
	var broken []string
	check := func(at string) {
		tr.mu.Lock()
		defer tr.mu.Unlock()
		per := [2]int{}
		for _, n := range tr.nodes {
			per[n.Depth-1]++
		}
		for lvl, p := range tr.pools {
			r, q := poolCounts(p)
			if per[lvl] != r+q {
				mu.Lock()
				broken = append(broken, fmt.Sprintf("%s: level %d has %d nodes, its pool %d running and %d queued", at, lvl+1, per[lvl], r, q))
				mu.Unlock()
			}
			if r > 4 || q > 4 {
				mu.Lock()
				broken = append(broken, fmt.Sprintf("%s: level %d over its limits: %d running, %d queued", at, lvl+1, r, q))
				mu.Unlock()
			}
		}
	}
	tr.hooks = &Hooks{
		AfterAdmit:   func(id string) { check("afterAdmit " + id) },
		BeforeCommit: func(id string) { check("beforeCommit " + id) },
		AfterCommit:  func(id string) { check("afterCommit " + id) },
	}
	start := make(chan struct{})
	var wg sync.WaitGroup
	var admittedIDs sync.Map
	for k := range 50 {
		wg.Go(func() {
			<-start
			a := Admission{ID: fmt.Sprintf("k%d", k), Depth: 1}
			if k%5 != 0 {
				a.Parent, a.Depth = parents[k%4].ID, 2
			}
			g, err := tr.Admit(a)
			if err != nil {
				return
			}
			if _, dup := admittedIDs.LoadOrStore(a.ID, true); dup {
				mu.Lock()
				broken = append(broken, "id "+a.ID+" admitted twice")
				mu.Unlock()
			}
			if k%3 == 0 {
				g.Drop()
				return
			}
			g.Commit()
		})
	}
	close(start)
	wg.Wait()
	check("the end")
	for _, b := range broken {
		t.Errorf("[A14] %s", b)
	}
}

// TestTree_0089 holds the fence (L4), the hooks (W3, MR15's drain_off_lock)
// and Wait's abandonment (the core of L5).
func TestTree_0089(t *testing.T) {
	t.Run("shutdown_fence", shutdownFence)
	t.Run("hooks_table", hooksTable)
	t.Run("wait_abandons", func(t *testing.T) {
		tr := newTestTree(t, TreeConfig{})
		m1 := admitted(t, "L5", tr, Admission{ID: "m1", Depth: 1})
		m2 := admitted(t, "L5", tr, Admission{ID: "m2", Depth: 1})
		snap := tr.Shutdown(CauseClose)
		endNode(t, "L5", tr, m1)
		deadline := make(chan struct{})
		close(deadline)
		// Two closers reach the deadline: the first abandons m2, and the
		// second, under BR88, neither waits for m2 nor returns it again;
		// abandon is closed once (0089-MADR L5, BR98).
		if got := tr.Wait(snap, deadline); len(got) != 1 || got[0] != m2 {
			t.Errorf("[L5] Wait past its deadline abandoned %d nodes, want m2 alone", len(got))
		}
		if got := tr.Wait(snap, deadline); len(got) != 0 {
			t.Errorf("[L5,BR98] a second Wait past its deadline returned %d node(s) again, want none", len(got))
		}
		tr.mu.Lock()
		ab1, ab2 := m1.Abandoned, m2.Abandoned
		tr.mu.Unlock()
		if ab1 || !ab2 {
			t.Errorf("[L5] marks after Wait: m1 %v, m2 %v, want m2 alone", ab1, ab2)
		}
		if !isClosed(tr.abandon) {
			t.Errorf("[L5] abandon is open after a node was abandoned")
		}
	})
}

// shutdownFence races one admitter against Shutdown, many times: every start
// admitted is in the snapshot, and the first refusal is A7's (L4).
func shutdownFence(t *testing.T) {
	for i := range 200 {
		tr := newTestTree(t, TreeConfig{PerLevel: 1 << 20})
		start := make(chan struct{})
		var ids []string
		var refusal error
		var wg sync.WaitGroup
		wg.Go(func() {
			<-start
			for j := 0; ; j++ {
				g, err := tr.Admit(Admission{ID: fmt.Sprintf("m%d", j), Depth: 1})
				if err != nil {
					refusal = err
					return
				}
				g.Commit()
				ids = append(ids, fmt.Sprintf("m%d", j))
			}
		})
		close(start)
		snap := tr.Shutdown(CauseClose)
		wg.Wait()
		in := map[string]bool{}
		for _, n := range snap {
			in[n.ID] = true
		}
		for _, id := range ids {
			if !in[id] {
				t.Fatalf("[L4] run %d: %s was admitted but is not in Shutdown's snapshot of %d", i, id, len(snap))
			}
		}
		if refusal == nil || refusal.Error() != "The session is closing; no minion can start." {
			t.Fatalf("[L4] run %d: the admitter stopped on %v, want A7's refusal", i, refusal)
		}
	}
}

// hookActions are what a leg of the hook table does from inside a hook.
var hookActions = []struct {
	name string
	act  func(tr *Tree)
	want Cause // the run's cause after the action
}{
	{"stop", func(tr *Tree) { tr.Stop("m1", CauseUser) }, CauseUser},
	{"shutdown", func(tr *Tree) { tr.Shutdown(CauseClose) }, CauseClose},
	{"second_shutdown", func(tr *Tree) { tr.Shutdown(CauseClose); tr.Shutdown(CauseExit) }, CauseExit},
}

// hooksTable runs every pause hook of the core with each action inside it:
// each hook runs with Tree.mu free, so the action runs; each signal closes
// once; the run ends with its done closed once (W3).
func hooksTable(t *testing.T) {
	hooks := []struct {
		name string
		set  func(h *Hooks, f func(id string))
	}{
		{"after_admit", func(h *Hooks, f func(string)) { h.AfterAdmit = f }},
		{"before_commit", func(h *Hooks, f func(string)) { h.BeforeCommit = f }},
		{"after_commit", func(h *Hooks, f func(string)) { h.AfterCommit = f }},
	}
	for _, h := range hooks {
		for _, a := range hookActions {
			t.Run(h.name+"/"+a.name, func(t *testing.T) {
				var log stopLog
				drained := make(chan struct{}, 2)
				tr := newTestTree(t, TreeConfig{Drained: func() { drained <- struct{}{} }})
				fired, acted := 0, false
				hk := &Hooks{OnStop: log.record}
				h.set(hk, func(string) {
					fired++
					if !tr.mu.TryLock() {
						t.Errorf("[W3] hook %s ran with Tree.mu held", h.name)
						return
					}
					tr.mu.Unlock()
					a.act(tr)
					acted = true
				})
				tr.hooks = hk
				n := admitted(t, "W3", tr, Admission{ID: "m1", Depth: 1})
				if fired != 1 {
					t.Fatalf("[W3] hook %s fired %d times, want once", h.name, fired)
				}
				if !acted {
					t.Fatalf("[W3] %s did not run from hook %s, which held Tree.mu", a.name, h.name)
				}
				if got := n.stop.Cause(); got != a.want || !isClosed(n.stop.Stopped()) {
					t.Errorf("[W3] %s at %s: m1's signal closed %v, cause %s, want closed with %s",
						a.name, h.name, isClosed(n.stop.Stopped()), causeName(got), causeName(a.want))
				}
				if got := log.closes(); got["m1"] != 1 {
					t.Errorf("[W3] %s at %s: m1's signal closed %d times at onStop, want once", a.name, h.name, got["m1"])
				}
				endNode(t, "W3", tr, n)
				if !isClosed(n.done) {
					t.Errorf("[W3] %s at %s: m1's done is open after its end", a.name, h.name)
				}
				if a.name == "stop" {
					// The tree is not closing: no drain hook was started.
					select {
					case <-drained:
						t.Errorf("[W3] stop at %s: the drain hook ran on a tree that is not closing", h.name)
					default:
					}
					return
				}
				<-drained // started by the last owner's end, once the tree is closing
				select {
				case <-drained:
					t.Errorf("[W3] %s at %s: the drain hook ran twice", a.name, h.name)
				default:
				}
			})
		}
	}
	t.Run("on_stop", onStopLeg)
	t.Run("drain_off_lock", func(t *testing.T) {
		t.Run("first_shutdown", func(t *testing.T) { drainOffLock(t, false) })
		t.Run("last_owner_end", func(t *testing.T) { drainOffLock(t, true) })
	})
}

// onStopLeg stops a run and its child, then shuts the tree down twice: onStop
// records every signal each reaches, and each signal is closed once, by the
// first that reaches it (W3).
func onStopLeg(t *testing.T) {
	var log stopLog
	tr := newTestTree(t, TreeConfig{})
	tr.hooks = &Hooks{OnStop: log.record}
	admitted(t, "W3", tr, Admission{ID: "m1", Depth: 1})
	admitted(t, "W3", tr, Admission{ID: "m2", Parent: "m1", Depth: 2})
	turn := tr.BeginTurn()
	tr.Stop("m1", CauseUser)
	tr.Shutdown(CauseClose)
	tr.Shutdown(CauseExit)
	if got := log.closes(); got["m1"] != 1 || got["m2"] != 1 || got[testRoot] != 1 {
		t.Errorf("[W3] closes per signal at onStop = %v, want m1, m2 and the root's turn once each", got)
	}
	first := map[string]Cause{}
	seen := map[string]int{}
	for _, e := range log.all() {
		seen[e.id]++
		if e.closed {
			first[e.id] = e.cause
		}
	}
	if first["m1"] != CauseUser || first["m2"] != CauseUser || first[testRoot] != CauseClose {
		t.Errorf("[W3] the closing causes = %v, want m1 and m2 user, the root's turn close", first)
	}
	if seen["m1"] != 3 || seen["m2"] != 3 || seen[testRoot] != 2 {
		t.Errorf("[W3] onStop calls per signal = %v, want m1 3, m2 3, the root's turn 2", seen)
	}
	if got := turn.Cause(); got != CauseExit {
		t.Errorf("[W3] the turn's cause after the second Shutdown = %s, want exit", causeName(got))
	}
}

// drainOffLock holds the drain hook at onDrain: Tree.mu is free, and the
// Shutdown, or the last owner's end, that started it has returned (W3,
// MR15).
func drainOffLock(t *testing.T, byEnd bool) {
	synctest.Test(t, func(t *testing.T) {
		entered, release, drained := make(chan struct{}), make(chan struct{}), make(chan struct{})
		var tr *Tree
		lockFree := false
		tr = newTestTree(t, TreeConfig{Drained: func() { close(drained) }})
		tr.hooks = &Hooks{OnDrain: func() {
			if tr.mu.TryLock() {
				lockFree = true
				tr.mu.Unlock()
			}
			close(entered)
			<-release
		}}
		var n *Node
		if byEnd {
			n = admitted(t, "W3", tr, Admission{ID: "m1", Depth: 1})
			tr.Shutdown(CauseClose)
		}
		returned := make(chan struct{})
		go func() {
			defer close(returned)
			if byEnd {
				endNode(t, "W3", tr, n)
				return
			}
			tr.Shutdown(CauseClose)
		}()
		<-entered
		synctest.Wait()
		if !isClosed(returned) {
			t.Errorf("[W3] [MR15] the starter has not returned while onDrain holds")
		}
		if !lockFree {
			t.Errorf("[W3] [MR15] Tree.mu was held at onDrain")
		}
		close(release)
		<-drained
		<-returned
	})
}

// TestTreeAPI_0089 holds BR3: the tree's owner-side API, exported for
// acpserver (the constructor and its config, the hooks, the state moves,
// the end and the spend), and the pool's queued count.
func TestTreeAPI_0089(t *testing.T) {
	t.Run("constructor", treeAPIConstructor)
	t.Run("move", treeAPIMove)
	t.Run("end", treeAPIEnd)
	t.Run("set_spent", treeAPISetSpent)
	t.Run("pool_waiters", poolWaiters)
	t.Run("move_refuses_end", treeAPIMoveRefusesEnd)
	t.Run("end_names_input", treeAPIEndNamesInput)
	t.Run("state_table", treeAPIStateTable)
	t.Run("move_ready", treeAPIMoveReady)
	t.Run("move_cancel_held", treeAPIMoveCancelHeld)
	t.Run("give_back_once", treeAPIGiveBackOnce)
	t.Run("set_spent_refuses", treeAPISetSpentRefuses)
	t.Run("lookup", treeAPILookup)
	t.Run("wait_slot", treeAPIWaitSlot)
	t.Run("written", treeAPIWritten)
	t.Run("node_done", treeAPINodeDone)
	t.Run("node_signal", treeAPINodeSignal)
	t.Run("wait_skips_abandoned", treeAPIWaitSkipsAbandoned)
	t.Run("await_marks_nothing", treeAPIAwaitMarksNothing)
	t.Run("add_rolled", treeAPIAddRolled)
}

// treeAPIAddRolled adds a reconciled roll-up's spend to a tree made with
// none: the next admission's budget check counts it; a spend that is not one
// is refused and leaves the ended runs' spend as it was (0089-MADR BR137).
func treeAPIAddRolled(t *testing.T) {
	const over = "Minion budget ($1.00) reached: this session's minions have cost $1.50. Do the task yourself."
	tr := newTestTree(t, TreeConfig{Budget: 1})
	m0 := admitted(t, "BR137", tr, Admission{ID: "m0", Depth: 1}) // nothing spent yet: admitted
	endNode(t, "BR137", tr, m0)
	if err := tr.AddRolled(Spend{Cost: 1.5}); err != nil {
		t.Fatalf("[BR137] AddRolled($1.50) = %v, want nil", err)
	}
	refusedWith(t, "BR137", tr, Admission{ID: "m1", Depth: 1}, over)
	for _, bad := range []Spend{{Cost: -1}, {Cost: math.NaN()}, {Cost: math.Inf(1)}, {Unpriced: -1}} {
		if err := tr.AddRolled(bad); err == nil {
			t.Errorf("[BR137] AddRolled(%+v) = nil, want it refused", bad)
		}
	}
	refusedWith(t, "BR137", tr, Admission{ID: "m2", Depth: 1}, over) // still $1.50: the refused spends added nothing
}

// treeAPIAwaitMarksNothing awaits a snapshot of a live node and a done one
// with its channel closed: Await returns the live node alone, marks it not
// Abandoned and leaves abandon open; a following Wait past its deadline
// abandons it and returns it (0089-MADR BR100).
func treeAPIAwaitMarksNothing(t *testing.T) {
	tr := NewRunTree(t.Context(), TreeConfig{Root: testRoot, PerLevel: 4, MaxDepth: 2})
	m1 := admitted(t, "BR100", tr, Admission{ID: "m1", Depth: 1})
	m2 := admitted(t, "BR100", tr, Admission{ID: "m2", Depth: 1})
	snap := tr.Shutdown(CauseClose)
	endNode(t, "BR100", tr, m1)
	stop := make(chan struct{})
	close(stop)
	got := tr.Await(snap, stop)
	if len(got) != 1 || got[0] != m2 {
		t.Fatalf("[BR100] Await returned %d node(s), want m2 alone", len(got))
	}
	tr.mu.Lock()
	ab1, ab2 := m1.Abandoned, m2.Abandoned
	tr.mu.Unlock()
	if ab1 || ab2 {
		t.Errorf("[BR100] Await marked a node Abandoned, want none (m1 %v, m2 %v)", ab1, ab2)
	}
	if isClosed(tr.abandon) {
		t.Error("[BR100] Await closed the tree's abandon, want it open")
	}
	if got := tr.Wait(snap, stop); len(got) != 1 || got[0] != m2 {
		t.Errorf("[BR100] a Wait past its deadline after Await abandoned %d node(s), want m2 alone", len(got))
	}
}

// treeAPINodeSignal reads a node's stop signal through Node.Signal: open
// with no cause after the commit, closed with CauseUser by Tree.Stop, another
// node's closed with CauseClose by Tree.Shutdown, the same pointer on every
// call, and nil on a Lookup copy (0089-MADR BR67).
func treeAPINodeSignal(t *testing.T) {
	tr := NewRunTree(t.Context(), TreeConfig{Root: testRoot, PerLevel: 4, MaxDepth: 2})
	m1 := admitted(t, "BR67", tr, Admission{ID: "m1", Depth: 1})
	m2 := admitted(t, "BR67", tr, Admission{ID: "m2", Depth: 1})
	s := m1.Signal()
	if s == nil {
		t.Fatal("[BR67] Node.Signal is nil after the commit")
	}
	if isClosed(s.Stopped()) || s.Cause() != CauseNone {
		t.Fatalf("[BR67] m1's signal after the commit: closed %v, cause %s; want open, none", isClosed(s.Stopped()), causeName(s.Cause()))
	}
	if m1.Signal() != s {
		t.Error("[BR67] two calls of Node.Signal gave two pointers, want the same")
	}
	tr.Stop("m1", CauseUser)
	if !isClosed(m1.Signal().Stopped()) || m1.Signal().Cause() != CauseUser {
		t.Errorf("[BR67] m1's signal after Tree.Stop(m1, CauseUser): closed %v, cause %s; want closed, user",
			isClosed(m1.Signal().Stopped()), causeName(m1.Signal().Cause()))
	}
	tr.Shutdown(CauseClose)
	if !isClosed(m2.Signal().Stopped()) || m2.Signal().Cause() != CauseClose {
		t.Errorf("[BR67] m2's signal after Tree.Shutdown(CauseClose): closed %v, cause %s; want closed, close",
			isClosed(m2.Signal().Stopped()), causeName(m2.Signal().Cause()))
	}
	if c, ok := tr.Lookup("m1"); !ok || c.Signal() != nil {
		t.Errorf("[BR67] a Lookup copy's signal is %v (found %v), want nil", c.Signal(), ok)
	}
}

// treeAPIWaitSkipsAbandoned waits twice on one snapshot: the first Wait,
// its deadline closed, abandons the node; the second, its deadline never
// closing, returns at once and empty (0089-MADR BR88).
func treeAPIWaitSkipsAbandoned(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		tr := NewRunTree(t.Context(), TreeConfig{Root: testRoot, PerLevel: 4, MaxDepth: 2})
		admitted(t, "BR88", tr, Admission{ID: "m1", Depth: 1})
		snap := tr.Shutdown(CauseClose)
		past := make(chan struct{})
		close(past)
		if got := tr.Wait(snap, past); len(got) != 1 || got[0].ID != "m1" {
			t.Fatalf("[BR88] the first Wait past its deadline abandoned %v, want [m1]", got)
		}
		never := make(chan struct{})
		back := make(chan []*Node, 1)
		go func() { back <- tr.Wait(snap, never) }()
		synctest.Wait()
		select {
		case got := <-back:
			if len(got) != 0 {
				t.Errorf("[BR88] a second Wait returned %d node(s) again, want none", len(got))
			}
		default:
			close(never) // let the planted Wait go, so the bubble ends
			<-back
			t.Error("[BR88] a second Wait on an abandoned node waited for its deadline, want at once")
		}
	})
}

// setSpent sets n's spend, failing the test, tagged row, on a refusal.
func setSpent(t *testing.T, row string, tr *Tree, n *Node, s Spend) {
	t.Helper()
	if err := tr.SetSpent(n, s); err != nil {
		t.Fatalf("[%s] SetSpent(%s, %+v): %v", row, n.ID, s, err)
	}
}

// spentOf is n's spend, read under the tree's lock.
func spentOf(tr *Tree, n *Node) Spend {
	tr.mu.Lock()
	defer tr.mu.Unlock()
	return n.spent
}

// treeAPISetSpentRefuses gives Tree.SetSpent a negative, NaN or infinite
// spend: each is refused with an error naming the run, and the spend is
// left as it was (BR9).
func treeAPISetSpentRefuses(t *testing.T) {
	tr := NewRunTree(t.Context(), TreeConfig{Root: testRoot, PerLevel: 4, MaxDepth: 2, Budget: 1})
	m1 := admitted(t, "BR9", tr, Admission{ID: "m1", Depth: 1})
	setSpent(t, "BR9", tr, m1, Spend{Cost: 0.5})
	for _, s := range []Spend{{Cost: -0.01}, {Cost: math.NaN()}, {Cost: math.Inf(1)}, {Cost: math.Inf(-1)}, {Cost: 0.1, Unpriced: -1}} {
		err := tr.SetSpent(m1, s)
		if err == nil {
			t.Errorf("[BR9] SetSpent(%+v) was taken, want an error", s)
		} else if !strings.Contains(err.Error(), "m1") {
			t.Errorf("[BR9] SetSpent(%+v)'s refusal %q does not name the run", s, err)
		}
		if got := spentOf(tr, m1); got != (Spend{Cost: 0.5}) {
			t.Errorf("[BR9] after SetSpent(%+v) m1's spend is %+v, want {Cost:0.5 Unpriced:0}", s, got)
		}
	}
	if g, err := tr.Admit(Admission{ID: "m2", Depth: 1}); err != nil {
		t.Errorf("[BR9] with m1's spend left at $0.50 of $1.00, Admit refused: %v", err)
	} else {
		g.Commit()
	}
}

// moveAll moves n on each input in turn, failing the test on a refusal.
func moveAll(t *testing.T, row string, tr *Tree, n *Node, ins ...Input) {
	t.Helper()
	for _, in := range ins {
		if err := tr.Move(n, in); err != nil {
			t.Fatalf("[%s] %s: Move on %s: %v", row, n.ID, inputName(in), err)
		}
	}
}

// heldNow reports whether pl is a held place, read under its pool's lock.
func heldNow(pl *Place) bool {
	pl.p.mu.Lock()
	defer pl.p.mu.Unlock()
	return pl.held
}

// treeAPIMoveRefusesEnd moves a run to Ending, then asks Tree.Move for the
// two moves into Ended: each is refused, pointing to Tree.End, and the node
// stays registered with its done open and its slot held; End then ends it
// (BR5).
func treeAPIMoveRefusesEnd(t *testing.T) {
	tr := NewRunTree(t.Context(), TreeConfig{Root: testRoot, PerLevel: 1, MaxDepth: 2})
	m1 := admitted(t, "BR5", tr, Admission{ID: "m1", Depth: 1})
	moveAll(t, "BR5", tr, m1, GoroutineRuns, Opened, TurnReturned)
	for _, in := range []Input{EndWritten, Panicked} {
		err := tr.Move(m1, in)
		if err == nil {
			t.Errorf("[BR5] Move(Ending, %s) was taken; only Tree.End makes that move", inputName(in))
			continue
		}
		if !strings.Contains(err.Error(), "Tree.End") {
			t.Errorf("[BR5] Move(Ending, %s)'s refusal %q does not point to Tree.End", inputName(in), err)
		}
	}
	if r, _ := poolCounts(tr.pools[0]); stateOf(tr, m1) != Ending || nodeOf(tr, "m1") != m1 || isClosed(m1.done) || r != 1 {
		t.Errorf("[BR5] after the refused moves m1 is %s, registered %v, done closed %v, level 1 running %d; want Ending, true, false, 1",
			stateName(stateOf(tr, m1)), nodeOf(tr, "m1") == m1, isClosed(m1.done), r)
	}
	if err := tr.End(m1, EndWritten); err != nil {
		t.Errorf("[BR5] End after the refused moves: %v", err)
	}
}

// treeAPIEndNamesInput ends a run in Ending on inputs that do not end it:
// the refusal names the input, not the state; from Running it names the
// state (BR6).
func treeAPIEndNamesInput(t *testing.T) {
	tr := NewRunTree(t.Context(), TreeConfig{Root: testRoot, PerLevel: 4, MaxDepth: 2})
	m1 := admitted(t, "BR6", tr, Admission{ID: "m1", Depth: 1})
	moveAll(t, "BR6", tr, m1, Cancelled)
	for _, in := range []Input{ChildrenJoined, Opened, Cancelled} {
		err := tr.End(m1, in)
		switch {
		case err == nil:
			t.Errorf("[BR6] End(Ending, %s) was taken", inputName(in))
		case !strings.Contains(err.Error(), inputName(in)) || strings.Contains(err.Error(), "cannot end from state"):
			t.Errorf("[BR6] End(Ending, %s)'s refusal %q blames the state, want the input named", inputName(in), err)
		}
	}
	if stateOf(tr, m1) != Ending || nodeOf(tr, "m1") != m1 || isClosed(m1.done) {
		t.Errorf("[BR6] a refused End touched m1")
	}
	m2 := admitted(t, "BR6", tr, Admission{ID: "m2", Depth: 1})
	moveAll(t, "BR6", tr, m2, GoroutineRuns, Opened)
	if err := tr.End(m2, EndWritten); err == nil || !strings.Contains(err.Error(), "Running") {
		t.Errorf("[BR6] End(Running, EndWritten) = %v, want a refusal naming the state Running", err)
	}
}

// nodeIn admits a fresh node and puts it in state s under the tree's lock;
// an AwaitingPredecessor node is admitted as a replacement, on a held place.
func nodeIn(t *testing.T, tr *Tree, id string, s State) *Node {
	t.Helper()
	a := Admission{ID: id, Depth: 1}
	if s == AwaitingPredecessor {
		a.Predecessor = "old-" + id
	}
	n := admitted(t, "BR7", tr, a)
	tr.mu.Lock()
	n.State = s
	tr.mu.Unlock()
	return n
}

// treeAPIStateTable runs all 70 pairs of "The run state machine" through
// the owner's steps, each on a fresh node: Tree.Move takes every listed move
// whose target is not Ended and refuses the rest, the node untouched;
// Tree.End takes the two moves into Ended and refuses the rest, naming the
// input from Ending and the state from any other (BR5, BR6, BR7).
func treeAPIStateTable(t *testing.T) {
	tr := NewRunTree(t.Context(), TreeConfig{Root: testRoot, PerLevel: 1 << 10, MaxDepth: 2})
	pairs := 0
	forEachPair(func(s State, in Input) {
		pairs++
		to, listed := madrOutcome(s, in)
		// Ids carry no state or input name, so an error naming the run cannot
		// pass for one naming the pair.
		moved := nodeIn(t, tr, fmt.Sprintf("m%d", pairs), s)
		err := tr.Move(moved, in)
		switch got := stateOf(tr, moved); {
		case listed && to != Ended:
			if err != nil || got != to {
				t.Errorf("[BR7] Move(%s, %s) = %s, %v; want %s", stateName(s), inputName(in), stateName(got), err, stateName(to))
			}
		case err == nil || got != s:
			t.Errorf("[BR7] Move(%s, %s) = %s, %v; want refused, the node left %s", stateName(s), inputName(in), stateName(got), err, stateName(s))
		case listed && !strings.Contains(err.Error(), "Tree.End"):
			t.Errorf("[BR5] Move(%s, %s)'s refusal %q does not point to Tree.End", stateName(s), inputName(in), err)
		case !listed && (!strings.Contains(err.Error(), stateName(s)) || !strings.Contains(err.Error(), inputName(in))):
			t.Errorf("[BR7] Move(%s, %s)'s refusal %q does not name both", stateName(s), inputName(in), err)
		}
		ended := nodeIn(t, tr, fmt.Sprintf("e%d", pairs), s)
		err = tr.End(ended, in)
		switch got := stateOf(tr, ended); {
		case listed && to == Ended:
			if err != nil || got != Ended || nodeOf(tr, ended.ID) != nil {
				t.Errorf("[BR7] End(%s, %s) = %s, %v, registered %v; want Ended and removed", stateName(s), inputName(in),
					stateName(got), err, nodeOf(tr, ended.ID) != nil)
			}
		case err == nil || got != s || nodeOf(tr, ended.ID) != ended:
			t.Errorf("[BR7] End(%s, %s) = %s, %v; want refused, the node left %s and registered", stateName(s), inputName(in),
				stateName(got), err, stateName(s))
		case s == Ending && !strings.Contains(err.Error(), inputName(in)):
			t.Errorf("[BR6] End(Ending, %s)'s refusal %q does not name the input", inputName(in), err)
		case s != Ending && !strings.Contains(err.Error(), stateName(s)):
			t.Errorf("[BR6] End(%s, %s)'s refusal %q does not name the state", stateName(s), inputName(in), err)
		}
	})
	if pairs != 70 {
		t.Errorf("[BR7] the table saw %d pairs, want 70", pairs)
	}
}

// treeAPIMoveReady moves a replacement on PredecessorEnded: on a free level
// the move grants its held place the slot at once; behind a running run the
// place becomes eligible where it stands and takes the slot at that run's
// end (BR8, RS6, RS7).
func treeAPIMoveReady(t *testing.T) {
	free := NewRunTree(t.Context(), TreeConfig{Root: testRoot, PerLevel: 1, MaxDepth: 2})
	r1 := admitted(t, "BR8", free, Admission{ID: "r1", Depth: 1, Predecessor: "old"})
	moveAll(t, "BR8", free, r1, PredecessorEnded)
	if r, q := poolCounts(free.pools[0]); stateOf(free, r1) != Queued || !granted(r1.place) || r != 1 || q != 0 {
		t.Errorf("[BR8] Move(AwaitingPredecessor, PredecessorEnded) on a free level: %s, granted %v, %d running, %d queued; want Queued, true, 1, 0",
			stateName(stateOf(free, r1)), granted(r1.place), r, q)
	}

	busy := NewRunTree(t.Context(), TreeConfig{Root: testRoot, PerLevel: 1, MaxDepth: 2})
	m1 := admitted(t, "BR8", busy, Admission{ID: "m1", Depth: 1})
	r2 := admitted(t, "BR8", busy, Admission{ID: "r2", Depth: 1, Predecessor: "old"})
	moveAll(t, "BR8", busy, r2, PredecessorEnded)
	if heldNow(r2.place) || granted(r2.place) {
		t.Errorf("[BR8] behind a running m1, r2's place after the move: held %v, granted %v; want eligible and waiting",
			heldNow(r2.place), granted(r2.place))
	}
	endNode(t, "BR8", busy, m1)
	if !granted(r2.place) {
		t.Errorf("[BR8] after m1 ended the readied r2 was not handed its slot")
	}
}

// treeAPIMoveCancelHeld cancels a replacement on its held place: the move
// gives the place back, and the end gives nothing back again (BR8).
func treeAPIMoveCancelHeld(t *testing.T) {
	tr := NewRunTree(t.Context(), TreeConfig{Root: testRoot, PerLevel: 1, MaxDepth: 2})
	r1 := admitted(t, "BR8", tr, Admission{ID: "r1", Depth: 1, Predecessor: "old"})
	tr.Stop("r1", CauseUser)
	moveAll(t, "BR8", tr, r1, Cancelled)
	if w := tr.pools[0].Waiters(); w != 0 {
		t.Errorf("[BR8] after Move(AwaitingPredecessor, Cancelled) %d places are queued, want the held place given back", w)
	}
	if err := tr.End(r1, EndWritten); err != nil {
		t.Fatalf("[BR8] r1's end: %v", err)
	}
	if r, q := poolCounts(tr.pools[0]); r != 0 || q != 0 {
		t.Errorf("[BR8] after r1's end level 1 has %d running and %d queued, want 0 and 0", r, q)
	}
	if m1 := admitted(t, "BR8", tr, Admission{ID: "m1", Depth: 1}); stateOf(tr, m1) != Admitted {
		t.Errorf("[BR8] a start on the emptied level is %s, want Admitted", stateName(stateOf(tr, m1)))
	}
}

// treeAPIGiveBackOnce is the review's probe: a run whose wait for its slot
// ended on its stop gave its place back, and its end gives nothing back
// again, so the level's count stays right (BR8, B2). Queued: a level of 1,
// m1 holding it, m2's wait cancelled; after m2's end m1 is still counted and
// m3 queues. Admitted: a level of 2, a2's wait on its stopped context gives
// its slot back, and a1 is still counted after a2's end.
func treeAPIGiveBackOnce(t *testing.T) {
	tr := NewRunTree(t.Context(), TreeConfig{Root: testRoot, PerLevel: 1, MaxDepth: 2})
	m1 := admitted(t, "BR8", tr, Admission{ID: "m1", Depth: 1})
	m2 := admitted(t, "BR8", tr, Admission{ID: "m2", Depth: 1})
	tr.Stop("m2", CauseUser)
	if err := m2.place.Wait(m2.ctx); err == nil {
		t.Fatalf("[BR8] m2's wait for the slot returned nil after its stop")
	}
	moveAll(t, "BR8", tr, m2, Cancelled)
	if err := tr.End(m2, EndWritten); err != nil {
		t.Fatalf("[BR8] m2's end: %v", err)
	}
	if r, q := poolCounts(tr.pools[0]); r != 1 || q != 0 {
		t.Errorf("[BR8] after m2's wait gave its place back and m2 ended: %d running, %d queued; want 1 (m1's) and 0", r, q)
	}
	if m3 := admitted(t, "BR8", tr, Admission{ID: "m3", Depth: 1}); stateOf(tr, m3) != Queued {
		t.Errorf("[BR8] m3 is %s while m1 (%s) holds the level's one slot, want Queued", stateName(stateOf(tr, m3)), stateName(stateOf(tr, m1)))
	}

	two := NewRunTree(t.Context(), TreeConfig{Root: testRoot, PerLevel: 2, MaxDepth: 2})
	admitted(t, "BR8", two, Admission{ID: "a1", Depth: 1})
	a2 := admitted(t, "BR8", two, Admission{ID: "a2", Depth: 1})
	two.Stop("a2", CauseUser)
	if err := a2.place.Wait(a2.ctx); err == nil {
		t.Fatalf("[BR8] a2's wait on its stopped context returned nil")
	}
	moveAll(t, "BR8", two, a2, Cancelled)
	if err := two.End(a2, EndWritten); err != nil {
		t.Fatalf("[BR8] a2's end: %v", err)
	}
	if r, q := poolCounts(two.pools[0]); r != 1 || q != 0 {
		t.Errorf("[BR8] after a2's wait gave its slot back and a2 ended: %d running, %d queued; want 1 (a1's) and 0", r, q)
	}
}

// treeAPIConstructor makes a tree with every TreeConfig field set and sees
// each act: the root's id, the size of a level, the depth limit, the budget
// over the roll-ups, the hooks, the lifetime and the drain hook.
func treeAPIConstructor(t *testing.T) {
	var seen []string
	drained := make(chan struct{}, 2)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	tr := NewRunTree(ctx, TreeConfig{Root: "r", PerLevel: 1, MaxDepth: 1, Budget: 1, Rolled: Spend{Cost: 0.5},
		Drained: func() { drained <- struct{}{} },
		Hooks:   &Hooks{AfterAdmit: func(id string) { seen = append(seen, id) }}})
	m1 := admitted(t, "BR3", tr, Admission{Parent: "r", ID: "m1", Depth: 1})
	if m1.Parent != "" {
		t.Errorf("[BR3] a start under the root's id %q has parent %q, want the root's \"\"", "r", m1.Parent)
	}
	m2 := admitted(t, "BR3", tr, Admission{ID: "m2", Depth: 1})
	if s := stateOf(tr, m2); s != Queued {
		t.Errorf("[BR3] with PerLevel 1 and its slot taken, m2 is %s, want Queued", stateName(s))
	}
	refusedWith(t, "BR3", tr, Admission{Parent: "m1", ID: "c1", Depth: 2}, "Minion depth limit reached. Do the task yourself.")
	setSpent(t, "BR3", tr, m1, Spend{Cost: 0.5})
	refusedWith(t, "BR3", tr, Admission{ID: "m3", Depth: 1},
		"Minion budget ($1.00) reached: this session's minions have cost $1.00. Do the task yourself.")
	if fmt.Sprint(seen) != "[m1 m2]" {
		t.Errorf("[BR3] Hooks.AfterAdmit saw %v, want [m1 m2]", seen)
	}
	cancel()
	if m1.ctx.Err() == nil {
		t.Errorf("[BR3] the tree's context outlived the context it was made with")
	}
	tr.Shutdown(CauseClose)
	endNode(t, "BR3", tr, m1)
	endNode(t, "BR3", tr, m2)
	<-drained // the drain hook from TreeConfig, started by the last owner's end
	select {
	case <-drained:
		t.Errorf("[BR3] the drain hook ran twice")
	default:
	}
}

// treeAPIMove moves a run through its machine with Tree.Move: a refused
// input is returned and leaves the state, and the signal is frozen at
// Ending's entry (B12's cell through the owner's step).
func treeAPIMove(t *testing.T) {
	tr := NewRunTree(t.Context(), TreeConfig{Root: testRoot, PerLevel: 4, MaxDepth: 2})
	n := admitted(t, "BR3", tr, Admission{ID: "m1", Depth: 1})
	err := tr.Move(n, Opened)
	if err == nil {
		t.Fatalf("[BR3] Move(Admitted, Opened) was taken")
	}
	for _, name := range []string{"Admitted", "Opened"} {
		if !strings.Contains(err.Error(), name) {
			t.Errorf("[BR3] Move's refusal %q does not name %s", err, name)
		}
	}
	if s := stateOf(tr, n); s != Admitted {
		t.Errorf("[BR3] a refused Move left m1 %s, want Admitted", stateName(s))
	}
	for _, in := range []Input{GoroutineRuns, Opened} {
		if err := tr.Move(n, in); err != nil {
			t.Fatalf("[BR3] Move on %s: %v", inputName(in), err)
		}
	}
	if s := stateOf(tr, n); s != Running {
		t.Fatalf("[BR3] after GoroutineRuns and Opened m1 is %s, want Running", stateName(s))
	}
	tr.Stop("m1", CauseUser)
	if err := tr.Move(n, Cancelled); err != nil {
		t.Fatalf("[BR3] Move(Running, Cancelled): %v", err)
	}
	if s := stateOf(tr, n); s != Ending {
		t.Errorf("[BR3] Move(Running, Cancelled) left m1 %s, want Ending", stateName(s))
	}
	tr.Shutdown(CauseExit)
	if got := n.stop.Cause(); got != CauseUser {
		t.Errorf("[BR3] the signal was not frozen at Ending's entry: cause %s after a later Shutdown, want user", causeName(got))
	}
}

// treeAPIEnd ends a run with Tree.End: from Running it is refused and the
// node untouched; from Ending the run is Ended, its slot goes to the queued
// run, the node leaves the tree, its context ends and its done closes.
func treeAPIEnd(t *testing.T) {
	tr := NewRunTree(t.Context(), TreeConfig{Root: testRoot, PerLevel: 1, MaxDepth: 2})
	m1 := admitted(t, "BR3", tr, Admission{ID: "m1", Depth: 1})
	m2 := admitted(t, "BR3", tr, Admission{ID: "m2", Depth: 1})
	for _, in := range []Input{GoroutineRuns, Opened} {
		if err := tr.Move(m1, in); err != nil {
			t.Fatalf("[BR3] Move on %s: %v", inputName(in), err)
		}
	}
	if err := tr.End(m1, EndWritten); err == nil {
		t.Errorf("[BR3] End of a Running run was taken")
	}
	if nodeOf(tr, "m1") != m1 || isClosed(m1.done) || stateOf(tr, m1) != Running {
		t.Errorf("[BR3] a refused End touched m1: registered %v, done closed %v, state %s",
			nodeOf(tr, "m1") == m1, isClosed(m1.done), stateName(stateOf(tr, m1)))
	}
	if err := tr.Move(m1, TurnReturned); err != nil {
		t.Fatalf("[BR3] Move(Running, TurnReturned): %v", err)
	}
	if err := tr.End(m1, EndWritten); err != nil {
		t.Fatalf("[BR3] End from Ending: %v", err)
	}
	if s := stateOf(tr, m1); s != Ended {
		t.Errorf("[BR3] after End m1 is %s, want Ended", stateName(s))
	}
	if nodeOf(tr, "m1") != nil {
		t.Errorf("[BR3] after End m1 is still in the tree")
	}
	if !isClosed(m1.done) || m1.ctx.Err() == nil {
		t.Errorf("[BR3] after End m1's done closed %v, its context ended %v, want both", isClosed(m1.done), m1.ctx.Err() != nil)
	}
	if !granted(m2.place) {
		t.Errorf("[BR3] after End the queued m2 was not handed m1's slot")
	}
	if r, q := poolCounts(tr.pools[0]); r != 1 || q != 0 {
		t.Errorf("[BR3] level 1 after End: %d running, %d queued, want 1 and 0", r, q)
	}
}

// treeAPISetSpent sets a run's spend with Tree.SetSpent: each call replaces
// the last, and the budget reads it.
func treeAPISetSpent(t *testing.T) {
	tr := NewRunTree(t.Context(), TreeConfig{Root: testRoot, PerLevel: 4, MaxDepth: 2, Budget: 1})
	m1 := admitted(t, "BR3", tr, Admission{ID: "m1", Depth: 1})
	setSpent(t, "BR3", tr, m1, Spend{Cost: 0.6})
	setSpent(t, "BR3", tr, m1, Spend{Cost: 0.5}) // $0.50 so far, not $1.10
	if g, err := tr.Admit(Admission{ID: "m2", Depth: 1}); err != nil {
		t.Errorf("[BR3] with m1's spend set to $0.50 of $1.00, Admit refused: %v", err)
	} else {
		g.Commit()
	}
	setSpent(t, "BR3", tr, m1, Spend{Cost: 1})
	refusedWith(t, "BR3", tr, Admission{ID: "m3", Depth: 1},
		"Minion budget ($1.00) reached: this session's minions have cost $1.00. Do the task yourself.")
}

// poolWaiters counts a pool's queued places with Pool.Waiters, held places
// included (RS7).
func poolWaiters(t *testing.T) {
	p := NewPool(2)
	admitOK(t, "BR3", p)
	admitOK(t, "BR3", p)
	if w := p.Waiters(); w != 0 {
		t.Errorf("[BR3] with two slots taken and none queued, Waiters = %d, want 0", w)
	}
	waiter := admitOK(t, "BR3", p)
	held := heldOK(t, "BR3", p)
	if w := p.Waiters(); w != 2 {
		t.Errorf("[BR3] with a waiter and a held place queued, Waiters = %d, want 2", w)
	}
	held.Abandon()
	waiter.Abandon()
	if w := p.Waiters(); w != 0 {
		t.Errorf("[BR3] after both left the queue, Waiters = %d, want 0", w)
	}
}

// treeAPILookup reads nodes with Tree.Lookup: a copy of an admitted node, a
// queued one and a stopped one's mark, a depth-2 node's parent; an unknown id
// and an ended run's id are not found (0089-MADR BR33, L9, L25).
func treeAPILookup(t *testing.T) {
	tr := NewRunTree(t.Context(), TreeConfig{Root: testRoot, PerLevel: 1, MaxDepth: 2})
	m1 := admitted(t, "BR33", tr, Admission{ID: "m1", Depth: 1})
	admitted(t, "BR33", tr, Admission{ID: "m2", Depth: 1})
	moveAll(t, "BR33", tr, m1, GoroutineRuns, Opened)
	admitted(t, "BR33", tr, Admission{Parent: "m1", ID: "c1", Depth: 2})
	for _, want := range []Node{
		{ID: "m1", Depth: 1, State: Running},
		{ID: "m2", Depth: 1, State: Queued},
		{ID: "c1", Parent: "m1", Depth: 2, State: Admitted},
	} {
		got, ok := tr.Lookup(want.ID)
		if !ok || got.ID != want.ID || got.Parent != want.Parent || got.Depth != want.Depth || got.State != want.State || got.Stopping ||
			got.Children != nil {
			t.Errorf("[BR33] Lookup(%s) = %+v, %v; want %+v, true, with no children", want.ID, got, ok, want)
		}
	}
	tr.Stop("m2", CauseUser)
	if got, ok := tr.Lookup("m2"); !ok || !got.Stopping {
		t.Errorf("[BR33] Lookup(m2) after its stop = %+v, %v; want it found, Stopping", got, ok)
	}
	if got, ok := tr.Lookup("nobody"); ok {
		t.Errorf("[BR33] Lookup of an unknown id = %+v, true; want not found", got)
	}
	endNode(t, "BR33", tr, nodeOf(tr, "m2"))
	if got, ok := tr.Lookup("m2"); ok {
		t.Errorf("[BR33] Lookup of an ended run's id = %+v, true; want not found", got)
	}
}

// treeAPIWaitSlot waits with Tree.WaitSlot: an admitted node moves to
// Opening at once; a queued one moves to Opening once its slot is handed
// over; a wait ended by its context returns the cause, gives the place back
// once and leaves the node Queued for the owner's Cancelled (0089-MADR BR33,
// BR8).
func treeAPIWaitSlot(t *testing.T) {
	tr := NewRunTree(t.Context(), TreeConfig{Root: testRoot, PerLevel: 1, MaxDepth: 2})
	m1 := admitted(t, "BR33", tr, Admission{ID: "m1", Depth: 1})
	m2 := admitted(t, "BR33", tr, Admission{ID: "m2", Depth: 1})
	if err := tr.WaitSlot(t.Context(), m1); err != nil || stateOf(tr, m1) != Opening {
		t.Errorf("[BR33] WaitSlot of the admitted m1 = %v, state %s; want nil, Opening", err, stateName(stateOf(tr, m1)))
	}
	moveAll(t, "BR33", tr, m1, Opened, TurnReturned)
	if err := tr.End(m1, EndWritten); err != nil {
		t.Fatalf("[BR33] m1's end: %v", err)
	}
	if err := tr.WaitSlot(t.Context(), m2); err != nil || stateOf(tr, m2) != Opening {
		t.Errorf("[BR33] WaitSlot of the queued m2 after m1's end = %v, state %s; want nil, Opening", err, stateName(stateOf(tr, m2)))
	}
	if r, q := poolCounts(tr.pools[0]); r != 1 || q != 0 {
		t.Errorf("[BR33] m2 holding the slot: %d running, %d queued; want 1 and 0", r, q)
	}

	cut := NewRunTree(t.Context(), TreeConfig{Root: testRoot, PerLevel: 1, MaxDepth: 2})
	admitted(t, "BR33", cut, Admission{ID: "a1", Depth: 1})
	a2 := admitted(t, "BR33", cut, Admission{ID: "a2", Depth: 1})
	why := errors.New("the wait's own cause")
	ctx, cancel := context.WithCancelCause(t.Context())
	cancel(why)
	if err := cut.WaitSlot(ctx, a2); !errors.Is(err, why) {
		t.Errorf("[BR33] a cancelled WaitSlot = %v, want its context's cause %v", err, why)
	}
	if s := stateOf(cut, a2); s != Queued {
		t.Errorf("[BR33] a cancelled WaitSlot left a2 %s, want Queued for the owner's Cancelled", stateName(s))
	}
	if r, q := poolCounts(cut.pools[0]); r != 1 || q != 0 {
		t.Errorf("[BR33] after a2's cancelled wait: %d running, %d queued; want 1 (a1's) and 0", r, q)
	}
	endNode(t, "BR33", cut, a2)
	if r, q := poolCounts(cut.pools[0]); r != 1 || q != 0 {
		t.Errorf("[BR33] after a2's end: %d running, %d queued; want 1 (a1's) and 0, its place given back once", r, q)
	}
}

// treeAPIWritten marks a node's entries with Tree.MarkWritten and reads them
// back with Tree.Written: each mark adds, in any order (0089-MADR BR33,
// BR14, B30).
func treeAPIWritten(t *testing.T) {
	tr := NewRunTree(t.Context(), TreeConfig{Root: testRoot, PerLevel: 4, MaxDepth: 2})
	n := admitted(t, "BR33", tr, Admission{ID: "m1", Depth: 1})
	if w := tr.Written(n); w != 0 {
		t.Errorf("[BR33] a new node's written set = %b, want none", w)
	}
	tr.MarkWritten(n, WrittenReport)
	tr.MarkWritten(n, WrittenOpened)
	if w := tr.Written(n); w != WrittenOpened|WrittenReport {
		t.Errorf("[BR33] after the report, then the opened mark: %b, want both (%b)", w, WrittenOpened|WrittenReport)
	}
	tr.MarkWritten(n, WrittenEnd)
	tr.MarkWritten(n, WrittenRollUp)
	if w, all := tr.Written(n), WrittenOpened|WrittenReport|WrittenRollUp|WrittenEnd; w != all {
		t.Errorf("[BR33] after every mark: %b, want %b", w, all)
	}
}

// treeAPINodeDone reads a node's done with Node.Done: open until the owner's
// End, closed after (0089-MADR BR33, A17).
func treeAPINodeDone(t *testing.T) {
	tr := NewRunTree(t.Context(), TreeConfig{Root: testRoot, PerLevel: 4, MaxDepth: 2})
	n := admitted(t, "BR33", tr, Admission{ID: "m1", Depth: 1})
	done := n.Done()
	if isClosed(done) {
		t.Fatal("[BR33] Node.Done is closed before the run ended")
	}
	endNode(t, "BR33", tr, n)
	if !isClosed(done) {
		t.Error("[BR33] Node.Done is still open after the owner's End")
	}
}
