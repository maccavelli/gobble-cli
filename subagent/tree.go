package subagent

import (
	"cmp"
	"context"
	"fmt"
	"math"
	"slices"
	"sync"
)

// The refusals Admit gives, in the minion tool's words (0089-MADR A5, A7,
// A8; 0076-MADR R32).
const (
	errClosing        = refusal("The session is closing; no minion can start.")
	errParentStopping = refusal("This minion is stopping; it cannot start minions.")
	errDepthLimit     = refusal("Minion depth limit reached. Do the task yourself.")
)

// Spend is cost in US dollars, with the count of runs on unpriced models,
// whose cost is unknown and never counted as zero (0076-MADR R152).
type Spend struct {
	Cost     float64
	Unpriced int
}

// Admission is what Admit needs: the parent's id ("" for the root), the
// new run's id and its depth (1 or 2). Predecessor, when set, is the id of
// the run a replacement waits for (RS6): the node is admitted
// AwaitingPredecessor on a held place (Pool.AdmitHeld, RS7).
type Admission struct {
	Parent, ID  string
	Depth       int
	Predecessor string
}

// Written is the set of a run's entries its owner has written: opened,
// roll-up, end, report. The deferred cleanup writes only those missing
// (MR6). The owner marks each as it lands (Tree.MarkWritten) and reads the
// set back (Tree.Written) (0089-MADR B30, BR14, BR33).
type Written uint8

// The entries of a Written set, in a run's order.
const (
	WrittenOpened Written = 1 << iota // a background run's opened mark (0076-MADR R415)
	WrittenReport                     // a background run's report (R414)
	WrittenRollUp                     // the run's roll-up (R375)
	WrittenEnd                        // the run's end (R375)
)

// Node is one run in a root's tree. Its fields are guarded by Tree.mu,
// but for stop, whose fields its own lock guards.
type Node struct {
	ID, Parent  string // Parent "" is the root session
	Predecessor string // the run a replacement waits for (RS6); "" for none; kept after the move to Queued
	Depth       int
	State       State
	Stopping    bool // marked: admits no child (Stop, Shutdown)
	Abandoned   bool // a closer's deadline passed before done
	Children    []*Node
	stop        *StopSignal   // the run's one stop signal and its cause (MR14)
	done        chan struct{} // closed once, by the owner's end or by Guard.Drop
	ctx         context.Context
	cancel      context.CancelCauseFunc
	place       *Place
	spent       Spend   // running cost so far, for the budget (H9)
	written     Written // the entries its owner has written (B30; BR14's move onto the node, 0089-PLAN P4)
}

// Done is closed once the run has ended: by its owner's End, or by
// Guard.Drop before Commit (0089-MADR BR33).
func (n *Node) Done() <-chan struct{} { return n.done }

// Signal is the node's one stop signal, made at Admit's registration and
// never replaced: the same pointer on every call, read without Tree.mu (its
// own lock guards its fields). A run reads its Stopped channel and its Cause.
// A Lookup copy's is nil (0089-MADR BR67, B12, MR14).
func (n *Node) Signal() *StopSignal { return n.stop }

// stopErr is the cause a stop cancels a context with.
type stopErr struct{ c Cause }

func (e stopErr) Error() string { return "subagent: run stopped: " + causeName(e.c) }

// TreeConfig is what a tree is made with (0089-MADR BR3): its root
// session's id, each level's pool size, subagents.maxDepth,
// subagents.budget (0 is off), the ended runs' roll-ups read from the
// root's file at open (End adds each run ended in this session, BR4), the
// drain hook, and the test hooks (nil outside tests).
type TreeConfig struct {
	Root     string
	PerLevel int
	MaxDepth int
	Budget   float64
	Rolled   Spend
	Drained  func()
	Hooks    *Hooks
}

// Hooks are the core's named pause points, nil outside tests (0089-MADR
// W3, BR3). Each pause hook runs with Tree.mu free: AfterAdmit once Admit
// has registered the node, BeforeCommit and AfterCommit around
// Guard.Commit, and OnDrain at the drain hook's entry, on its own
// goroutine. OnStop records each signal Stop and Shutdown reach, with the
// cause they give it and whether that call closed it; it runs under
// Tree.mu, so it must not call the tree.
type Hooks struct {
	AfterAdmit   func(id string)
	BeforeCommit func(id string)
	AfterCommit  func(id string)
	OnStop       func(id string, c Cause, closed bool)
	OnDrain      func()
}

// Tree is one root session's runs: the fence, the pools per level, the
// index, the budget's spend and the drain hook (0089-MADR "Packages and
// types", "The fence"). Tree.mu is held across no I/O, never with the
// agent's lock, and the drain hook is never called under it, only started
// after it is released.
type Tree struct {
	mu         sync.Mutex
	closing    bool
	closeCause Cause   // the shutdowns' cause, by rank, for a turn begun after them
	snapshot   []*Node // the first Shutdown's
	root       *Node   // the root session: depth 0, never in Next's machine; its stop is
	// the current turn's (BeginTurn), nil between turns
	ctx       context.Context // the root session's lifetime; cancelled only by the first
	cancelCtx context.CancelCauseFunc
	pools     [2]*Pool // level 1 and level 2 (0076-MADR R85)
	nodes     map[string]*Node
	maxDepth  int
	rolled    Spend   // ended runs' roll-ups: read from the root's file at open, plus each run End ends (BR4)
	budget    float64 // subagents.budget; 0 is off
	abandon   chan struct{}
	drained   func() // run once, on a goroutine of its own, when the tree drains once closing
	draining  bool   // the drain hook has been started
	hooks     *Hooks
}

// NewRunTree is a tree for c.Root whose lifetime is ctx's (BR3). It is
// not the two-level pools' NewTree of 0076, which 0089-PLAN P1 renamed
// NewLevels and P4 deleted, the tree holding the pools.
func NewRunTree(ctx context.Context, c TreeConfig) *Tree {
	ctx, cancel := context.WithCancelCause(ctx)
	return &Tree{
		root:      &Node{ID: c.Root, ctx: ctx},
		ctx:       ctx,
		cancelCtx: cancel,
		pools:     [2]*Pool{NewPool(c.PerLevel), NewPool(c.PerLevel)},
		nodes:     map[string]*Node{},
		maxDepth:  c.MaxDepth,
		rolled:    c.Rolled,
		budget:    c.Budget,
		abandon:   make(chan struct{}),
		drained:   c.Drained,
		hooks:     c.Hooks,
	}
}

// Guard is an admitted node before its run goroutine owns it. Commit hands
// the node over; Drop undoes the admission. Its state is guarded by
// Tree.mu.
type Guard struct {
	t       *Tree
	n       *Node
	settled bool // Commit or Drop has run
	kept    bool // Commit ran
}

// Admit is a spawn's admission under the fence (A rows). Under Tree.mu it
// refuses a start on a closing tree (A7), under a parent that is Stopping
// or past Running (A8), past the depth limit (A5) or at the budget (A6,
// H9), then takes a pool place (a slot, a queue place, or R140's refusal,
// A3; a held place for a replacement, RS7) and registers the node. On
// success the caller holds a Guard: Commit hands the node to its run
// goroutine and is called before the go statement that starts it; Drop
// releases the place, removes the node and closes its done, and does
// nothing once Commit has run (A17, MR5).
func (t *Tree) Admit(a Admission) (*Guard, error) {
	n, err := t.register(a)
	if err != nil {
		return nil, err
	}
	if h := t.hooks; h != nil && h.AfterAdmit != nil {
		h.AfterAdmit(n.ID)
	}
	return &Guard{t: t, n: n}, nil
}

// register is Admit's checks and registration, under Tree.mu.
func (t *Tree) register(a Admission) (*Node, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.closing {
		return nil, errClosing
	}
	parent, err := t.parentOf(a.Parent)
	if err != nil {
		return nil, err
	}
	if a.Depth < 1 || a.Depth > len(t.pools) || a.Depth > t.maxDepth {
		return nil, errDepthLimit
	}
	if err := t.checkBudget(); err != nil {
		return nil, err
	}
	if a.ID == "" || a.ID == t.root.ID || t.nodes[a.ID] != nil {
		return nil, fmt.Errorf("subagent: run id %q is taken", a.ID)
	}
	pool := t.pools[a.Depth-1]
	state, place := Queued, (*Place)(nil)
	if a.Predecessor != "" {
		state = AwaitingPredecessor
		place, err = pool.AdmitHeld()
	} else {
		place, err = pool.Admit()
	}
	if err != nil {
		return nil, err
	}
	if place.turn == nil {
		state = Admitted
	}
	parentID := a.Parent
	if parent == t.root {
		parentID = ""
	}
	ctx, cancel := context.WithCancelCause(parent.ctx)
	n := &Node{ID: a.ID, Parent: parentID, Predecessor: a.Predecessor, Depth: a.Depth, State: state,
		stop: &StopSignal{}, done: make(chan struct{}), ctx: ctx, cancel: cancel, place: place}
	t.nodes[a.ID] = n
	parent.Children = append(parent.Children, n)
	return n, nil
}

// parentOf is the parent node of a start, the root for "" or the root's id,
// or A8's refusal when the parent is Stopping, past Running or gone;
// Tree.mu is held.
func (t *Tree) parentOf(id string) (*Node, error) {
	if id == "" || id == t.root.ID {
		return t.root, nil
	}
	p := t.nodes[id]
	if p == nil || p.Stopping || p.State > Running {
		return nil, errParentStopping
	}
	return p, nil
}

// checkBudget is R152's check from in-memory spend: the ended runs'
// roll-ups and every live node's spend so far (H9); Tree.mu is held.
func (t *Tree) checkBudget() error {
	if t.budget <= 0 {
		return nil
	}
	s := t.rolled
	for _, n := range t.nodes {
		s.Cost += n.spent.Cost
		s.Unpriced += n.spent.Unpriced
	}
	return CheckBudget(t.budget, s.Cost, s.Unpriced)
}

// SetSpent records n's running cost so far, for the budget: each call
// replaces the last (H9, BR3). A negative, NaN or infinite cost, or a
// negative unpriced count, is refused with an error and the spend is left
// as it was (BR9).
func (t *Tree) SetSpent(n *Node, s Spend) error {
	if s.Cost < 0 || math.IsNaN(s.Cost) || math.IsInf(s.Cost, 0) || s.Unpriced < 0 {
		return fmt.Errorf("subagent: run %s: spend of $%v with %d unpriced is not a spend", n.ID, s.Cost, s.Unpriced)
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	n.spent = s
	return nil
}

// AddRolled adds s, the spend of a roll-up the reconcile wrote into the
// root's file after the tree was made, to the ended runs' spend the budget
// counts, under Tree.mu, so the next admission's check counts it (0089-MADR
// BR137, A6, H9). A spend that is not one, as SetSpent judges it, is refused
// with an error and the ended runs' spend is left as it was.
func (t *Tree) AddRolled(s Spend) error {
	if s.Cost < 0 || math.IsNaN(s.Cost) || math.IsInf(s.Cost, 0) || s.Unpriced < 0 {
		return fmt.Errorf("subagent: a reconciled spend of $%v with %d unpriced is not a spend", s.Cost, s.Unpriced)
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	t.rolled.Cost += s.Cost
	t.rolled.Unpriced += s.Unpriced
	return nil
}

// Lookup is a copy of live node id, made under Tree.mu: its ID, Parent,
// Depth, State and Stopping mark, its Children and unexported fields left
// zero; false for an id the tree does not hold, an ended run's included
// (0089-MADR BR33, L9, L25).
func (t *Tree) Lookup(id string) (Node, bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	n := t.nodes[id]
	if n == nil {
		return Node{}, false
	}
	return Node{ID: n.ID, Parent: n.Parent, Depth: n.Depth, State: n.State, Stopping: n.Stopping}, true
}

// WaitSlot is the owner's wait for n's place (0089-MADR BR33): an Admitted
// node moves to Opening at once (GoroutineRuns); a Queued one waits for its
// place's slot while ctx lasts, then moves to Opening (SlotGranted). A wait
// that ends on ctx returns ctx's cause, the place given back once (BR8), and
// leaves the node Queued for the owner's Cancelled. From any other state it
// returns an error and leaves the node.
func (t *Tree) WaitSlot(ctx context.Context, n *Node) error {
	t.mu.Lock()
	state, place := n.State, n.place
	t.mu.Unlock()
	switch state {
	case Admitted:
		return t.Move(n, GoroutineRuns)
	case Queued:
		if err := place.Wait(ctx); err != nil {
			return err
		}
		return t.Move(n, SlotGranted)
	}
	return fmt.Errorf("subagent: run %s waits for no slot in state %s", n.ID, stateName(state))
}

// MarkWritten adds w to n's written set, under Tree.mu (0089-MADR B30,
// BR14, BR33).
func (t *Tree) MarkWritten(n *Node, w Written) {
	t.mu.Lock()
	defer t.mu.Unlock()
	n.written |= w
}

// Written is n's written set, read under Tree.mu.
func (t *Tree) Written(n *Node) Written {
	t.mu.Lock()
	defer t.mu.Unlock()
	return n.written
}

// Commit hands the node to its run goroutine and returns it: from here the
// owner ends it, and Drop does nothing. It returns nil once Drop has run.
func (g *Guard) Commit() *Node {
	t := g.t
	if h := t.hooks; h != nil && h.BeforeCommit != nil {
		h.BeforeCommit(g.n.ID)
	}
	t.mu.Lock()
	if g.settled && !g.kept {
		t.mu.Unlock()
		return nil
	}
	g.settled, g.kept = true, true
	t.mu.Unlock()
	if h := t.hooks; h != nil && h.AfterCommit != nil {
		h.AfterCommit(g.n.ID)
	}
	return g.n
}

// Drop undoes the admission before Commit: the place given back, the node
// removed, its context cancelled and its done closed. After Commit, or a
// second time, it does nothing (A17, MR5).
func (g *Guard) Drop() {
	t := g.t
	t.mu.Lock()
	if g.settled {
		t.mu.Unlock()
		return
	}
	g.settled = true
	drain := t.remove(g.n)
	t.mu.Unlock()
	t.finish(g.n, drain)
}

// Move is the owner's step of its node's machine, under Tree.mu: the node
// takes Next's state, and at Ending's entry the run's signal is frozen
// (B21, BR3). It carries out the place effect of 0089-MADR "The run state
// machine" as it moves (BR8): AwaitingPredecessor on PredecessorEnded makes
// the held place ready, and on Cancelled gives it back. An input its state
// does not take leaves it and is returned, and so is a move into Ended,
// which only End makes (BR5).
func (t *Tree) Move(n *Node, in Input) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	to, err := Next(n.State, in)
	if err != nil {
		return err
	}
	if to == Ended {
		return fmt.Errorf("subagent: run %s: Move(%s, %s) would end the run; Tree.End makes that move",
			n.ID, stateName(n.State), inputName(in))
	}
	if n.State == AwaitingPredecessor {
		switch in {
		case PredecessorEnded:
			n.place.Ready()
		case Cancelled:
			n.place.Abandon()
		}
	}
	n.State = to
	if to == Ending {
		n.stop.Freeze()
	}
	return nil
}

// End is the owner's last step, from Ending on in (EndWritten, or Panicked
// in the deferred cleanup): the node Ended, its spend added to the ended
// runs' (BR4), its place given back unless an earlier step gave it back
// (BR8), the node removed, then its context cancelled and its done closed;
// the drain hook started if it was the last once the tree is closing (BR3).
// From Ending on another input the refusal names the input (BR6); from any
// other state it names the state. A refused End leaves the node untouched.
func (t *Tree) End(n *Node, in Input) error {
	t.mu.Lock()
	to, err := Next(n.State, in)
	if err != nil || to != Ended {
		state := n.State
		t.mu.Unlock()
		if state == Ending {
			return fmt.Errorf("subagent: run %s cannot end on input %s; End takes EndWritten or Panicked", n.ID, inputName(in))
		}
		return fmt.Errorf("subagent: run %s cannot end from state %s; it ends from Ending", n.ID, stateName(state))
	}
	n.State = Ended
	t.rolled.Cost += n.spent.Cost
	t.rolled.Unpriced += n.spent.Unpriced
	drain := t.remove(n)
	t.mu.Unlock()
	t.finish(n, drain)
	return nil
}

// remove gives n's place back, unless a failed wait or Move already did
// (Place.Abandon does nothing a second time, BR8), and takes n out of the
// tree and its parent's children; it reports whether the drain hook is to
// be started, n having been the last node of a closing tree. Tree.mu is
// held.
func (t *Tree) remove(n *Node) (drain bool) {
	n.place.Abandon()
	delete(t.nodes, n.ID)
	parent := t.root
	if p := t.nodes[n.Parent]; p != nil {
		parent = p
	}
	parent.Children = slices.DeleteFunc(parent.Children, func(c *Node) bool { return c == n })
	return t.drainDue()
}

// drainDue reports, once, that the tree is closing and has no node left;
// Tree.mu is held.
func (t *Tree) drainDue() bool {
	if !t.closing || len(t.nodes) > 0 || t.draining || t.drained == nil {
		return false
	}
	t.draining = true
	return true
}

// finish ends a removed node outside Tree.mu: its context cancelled, its
// done closed, and the drain hook started when due.
func (t *Tree) finish(n *Node, drain bool) {
	n.cancel(stopErr{CauseNone})
	close(n.done)
	if drain {
		go t.runDrain()
	}
}

// runDrain is the drain hook's goroutine.
func (t *Tree) runDrain() {
	if h := t.hooks; h != nil && h.OnDrain != nil {
		h.OnDrain()
	}
	t.drained()
}

// Stop marks, under Tree.mu, a node and its subtree Stopping, closes the
// node's signal and each descendant's with c (StopSignal.Close: record,
// then close), and only then cancels the node, whose descendants' contexts
// derive from its own. Stop of the root's id closes the current turn's
// signal and every node's, and marks no root (B32, T14). An id the tree
// does not hold is ignored.
func (t *Tree) Stop(id string, c Cause) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if id == t.root.ID {
		if s := t.root.stop; s != nil {
			t.closeSignal(t.root.ID, s, c)
		}
		for _, n := range t.live() {
			n.Stopping = true
			t.closeSignal(n.ID, n.stop, c)
		}
		for _, n := range t.root.Children {
			n.cancel(stopErr{c})
		}
		return
	}
	n := t.nodes[id]
	if n == nil {
		return
	}
	for _, m := range subtree(n) {
		m.Stopping = true
		t.closeSignal(m.ID, m.stop, c)
	}
	n.cancel(stopErr{c})
}

// Shutdown sets, under Tree.mu, closing, closes the root's current turn
// signal and every node's with c, marks every node, then cancels each and
// the tree's ctx, and returns the snapshot to wait on. A second call
// records its cause on each signal by B21's ranking and returns the same
// snapshot. When the first finds no node live it starts the drain hook,
// after releasing Tree.mu (L26, MR15).
func (t *Tree) Shutdown(c Cause) []*Node {
	t.mu.Lock()
	first := !t.closing
	t.closing = true
	if first || rank(c) > rank(t.closeCause) {
		t.closeCause = c
	}
	if s := t.root.stop; s != nil {
		t.closeSignal(t.root.ID, s, c)
	}
	nodes := t.live()
	for _, n := range nodes {
		n.Stopping = true
		t.closeSignal(n.ID, n.stop, c)
	}
	drain := false
	if first {
		for _, n := range nodes {
			n.cancel(stopErr{c})
		}
		t.cancelCtx(stopErr{c})
		t.snapshot = nodes
		drain = t.drainDue()
	}
	snap := slices.Clone(t.snapshot)
	t.mu.Unlock()
	if drain {
		go t.runDrain()
	}
	return snap
}

// BeginTurn makes the root's signal for a new turn; on a closing tree it
// returns a signal already closed with the shutdown's cause. EndTurn
// clears it when it is still the current one. The agent calls BeginTurn
// only after its claim of the turn has succeeded, and EndTurn only from
// that claim's release, so a refused prompt calls neither (MR15).
func (t *Tree) BeginTurn() *StopSignal {
	s := &StopSignal{}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.closing {
		s.Close(t.closeCause)
	}
	t.root.stop = s
	return s
}

// EndTurn clears the root's turn signal s when it is still the current one.
func (t *Tree) EndTurn(s *StopSignal) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.root.stop == s {
		t.root.stop = nil
	}
}

// Wait waits for the snapshot until the deadline; the nodes not done are
// marked Abandoned, abandon is closed once (two closers may both reach a
// deadline, L5), and they are returned. A node an earlier Wait already
// abandoned is skipped: neither waited for nor returned again, so a second
// closer's Wait over the same snapshot returns at once for it (0089-MADR
// BR88).
func (t *Tree) Wait(nodes []*Node, deadline <-chan struct{}) (abandoned []*Node) {
	t.mu.Lock()
	nodes = slices.DeleteFunc(slices.Clone(nodes), func(n *Node) bool { return n.Abandoned })
	t.mu.Unlock()
	for i, n := range nodes {
		select {
		case <-n.done:
		case <-deadline:
			return t.abandonRest(nodes[i:])
		}
	}
	return nil
}

// Await waits for the snapshot's nodes until each is done or until stop
// closes, and returns the nodes not done. Like Wait it skips a node an
// earlier Wait already abandoned; unlike Wait it marks nothing and closes
// nothing, so a later Wait over the same snapshot still waits for the nodes
// it returns and abandons them at its own deadline (0089-MADR BR100).
func (t *Tree) Await(nodes []*Node, stop <-chan struct{}) (pending []*Node) {
	t.mu.Lock()
	nodes = slices.DeleteFunc(slices.Clone(nodes), func(n *Node) bool { return n.Abandoned })
	t.mu.Unlock()
	for i, n := range nodes {
		select {
		case <-n.done:
		case <-stop:
			for _, m := range nodes[i:] {
				if !isClosed(m.done) {
					pending = append(pending, m)
				}
			}
			return pending
		}
	}
	return nil
}

// abandonRest marks the nodes of rest not done Abandoned and closes abandon
// once when any is.
func (t *Tree) abandonRest(rest []*Node) []*Node {
	t.mu.Lock()
	defer t.mu.Unlock()
	var out []*Node
	for _, n := range rest {
		if !isClosed(n.done) {
			n.Abandoned = true
			out = append(out, n)
		}
	}
	if len(out) > 0 && !isClosed(t.abandon) {
		close(t.abandon)
	}
	return out
}

// closeSignal closes s with c and tells onStop; Tree.mu is held.
func (t *Tree) closeSignal(id string, s *StopSignal, c Cause) {
	closed := s.Close(c)
	if h := t.hooks; h != nil && h.OnStop != nil {
		h.OnStop(id, c, closed)
	}
}

// live is every node of the tree, parents before children and siblings in
// id order; Tree.mu is held.
func (t *Tree) live() []*Node {
	var out []*Node
	for _, n := range sortedByID(t.root.Children) {
		out = append(out, subtree(n)...)
	}
	return out
}

// subtree is n and its descendants, parents first.
func subtree(n *Node) []*Node {
	out := []*Node{n}
	for _, c := range sortedByID(n.Children) {
		out = append(out, subtree(c)...)
	}
	return out
}

func sortedByID(ns []*Node) []*Node {
	return slices.SortedFunc(slices.Values(ns), func(a, b *Node) int { return cmp.Compare(a.ID, b.ID) })
}
