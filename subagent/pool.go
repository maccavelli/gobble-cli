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
	p.mu.Lock()
	if p.running < p.n && len(p.queue) == 0 {
		p.running++
		p.mu.Unlock()
		return nil
	}
	if len(p.queue) >= p.n {
		p.mu.Unlock()
		return refusef("Minion limit reached: %d running and %d waiting at this level. Use the reports you have, wait for one, or do the task yourself.", p.n, p.n)
	}
	turn := make(chan struct{})
	p.queue = append(p.queue, turn)
	beforeWait := p.beforeWait
	p.mu.Unlock()
	if beforeWait != nil {
		beforeWait()
	}
	select {
	case <-turn:
		if ctx.Err() != nil { // the turn came as ctx ended: give it on
			p.Release()
			return context.Cause(ctx)
		}
		return nil
	case <-ctx.Done():
	}
	p.mu.Lock()
	if i := slices.Index(p.queue, turn); i >= 0 {
		p.queue = slices.Delete(p.queue, i, i+1)
		p.mu.Unlock()
		return context.Cause(ctx)
	}
	p.mu.Unlock()
	p.Release() // a slot was handed over as ctx ended: give it on
	return context.Cause(ctx)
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
