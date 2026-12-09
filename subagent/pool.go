package subagent

import (
	"context"
	"fmt"
	"slices"
	"sync"
)

// Pool admits running minions at one level of one root session (O10; R33,
// R85): at most n run at once, and at most n more wait for a slot, in
// order, each while its context lasts; one more is refused at once (R140).
// Zero clamps to one.
type Pool struct {
	n       int
	mu      sync.Mutex
	running int
	queue   []chan struct{} // the waiters, first first; a closed channel is a slot handed over
	// beforeWait, a test seam, runs after a waiter is queued and before it
	// waits; nil outside tests.
	beforeWait func()
}

// NewPool is a pool of n slots and n waiters; n below one is one.
func NewPool(n int) *Pool {
	return &Pool{n: max(n, 1)}
}

// Acquire takes a slot, waiting for one while ctx lasts. It refuses at once
// when every slot is taken and n others already wait, with R140's text,
// and returns ctx's cause when ctx ends first.
func (p *Pool) Acquire(ctx context.Context) error {
	if ctx.Err() != nil {
		return context.Cause(ctx)
	}
	place, err := p.Admit()
	if err != nil {
		return err
	}
	return place.Wait(ctx)
}

// Place is a spot in a Pool that Admit gave: a slot already, or a place in
// the queue for one. A background minion's call takes its place when it
// starts, so a call over the limit is refused at once (R140), and its run
// waits for the slot on its own goroutine (R124).
type Place struct {
	p    *Pool
	turn chan struct{} // nil when the slot is held already
}

// Admit takes a place in the pool: a slot when one is free and none waits,
// else a place in the queue, and R140's refusal when n others already wait.
// The caller then calls Wait, or Abandon, once.
func (p *Pool) Admit() (*Place, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.running < p.n && len(p.queue) == 0 {
		p.running++
		return &Place{p: p}, nil
	}
	if len(p.queue) >= p.n {
		return nil, refusef("Minion limit reached: %d running and %d waiting at this level. Use the reports you have, wait for one, or do the task yourself.", p.n, p.n)
	}
	turn := make(chan struct{})
	p.queue = append(p.queue, turn)
	return &Place{p: p, turn: turn}, nil
}

// Wait waits for the place's slot while ctx lasts, and returns ctx's cause
// when ctx ends first, the place given back. With a nil error the slot is the
// caller's, to Release on the pool.
func (pl *Place) Wait(ctx context.Context) error {
	p := pl.p
	if pl.turn == nil { // a slot already
		if ctx.Err() != nil {
			p.Release()
			return context.Cause(ctx)
		}
		return nil
	}
	p.mu.Lock()
	beforeWait := p.beforeWait
	p.mu.Unlock()
	if beforeWait != nil {
		beforeWait()
	}
	select {
	case <-pl.turn:
		if ctx.Err() != nil { // the turn came as ctx ended: give it on
			p.Release()
			return context.Cause(ctx)
		}
		return nil
	case <-ctx.Done():
	}
	pl.giveBack()
	return context.Cause(ctx)
}

// giveBack leaves the queue, or gives on the slot the place was handed.
func (pl *Place) giveBack() {
	p := pl.p
	p.mu.Lock()
	if i := slices.Index(p.queue, pl.turn); i >= 0 {
		p.queue = slices.Delete(p.queue, i, i+1)
		p.mu.Unlock()
		return
	}
	p.mu.Unlock()
	p.Release() // a slot was handed over as the wait ended: give it on
}

// Abandon gives the place back without waiting for it: a slot already held is
// released, and a place in the queue leaves it.
func (pl *Place) Abandon() {
	if pl.turn == nil {
		pl.p.Release()
		return
	}
	pl.giveBack()
}

// Release gives back a slot Acquire took, to the first waiter when one
// waits. A Release with no slot taken is a programming error, and panics.
func (p *Pool) Release() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.running == 0 {
		panic(fmt.Sprintf("subagent: Release of a pool of %d with no slot taken", p.n))
	}
	if len(p.queue) == 0 {
		p.running--
		return
	}
	close(p.queue[0])
	p.queue = p.queue[1:]
}

// waiters is how many wait for a slot now.
func (p *Pool) waiters() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.queue)
}

// Tree is one root's pools, one per level (0076-MADR R85, N2), each
// admitting maxConcurrent running and as many waiting (R140).
type Tree struct{ levels [2]*Pool }

// NewTree is a tree whose levels each have a pool of perLevel.
func NewTree(perLevel int) *Tree {
	return &Tree{levels: [2]*Pool{NewPool(perLevel), NewPool(perLevel)}}
}

// For is the pool of depth 1, the root's minions, or 2, theirs. Any other
// depth is a programming error, since the runner refuses depth above 2
// (R32), and panics.
func (t *Tree) For(depth int) *Pool {
	if depth < 1 || depth > len(t.levels) {
		panic(fmt.Sprintf("subagent: no pool for depth %d", depth))
	}
	return t.levels[depth-1]
}
