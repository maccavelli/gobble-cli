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
// Zero clamps to one. A held place (0089-MADR RS7) waits in the queue,
// counted against its n, but asks no slot until it is made ready: a slot
// goes only to an eligible waiter.
type Pool struct {
	n       int
	mu      sync.Mutex
	running int
	queue   []*Place // the waiters, first first, held places included; a closed turn is a slot handed over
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
	held bool          // a held place: in the queue, asking no slot until Ready; guarded by p.mu
	gone bool          // given back, by Abandon or by a Wait that ended without the slot; guarded by p.mu (0089-MADR BR8)
}

// Admit takes a place in the pool: a slot when one is free and no eligible
// waiter is queued, a held place not counting (RS7), else a place in the
// queue, and R140's refusal when n others already wait. The caller then
// calls Wait, or Abandon, once.
func (p *Pool) Admit() (*Place, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.running < p.n && p.eligible(len(p.queue)) < 0 {
		p.running++
		return &Place{p: p}, nil
	}
	return p.enqueue(false)
}

// AdmitHeld takes a held place (RS7): a place in the queue, counted against
// its n as any waiter (R140's refusal when n already wait, held or not),
// that asks no slot. Ready makes it eligible.
func (p *Pool) AdmitHeld() (*Place, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.enqueue(true)
}

// enqueue queues a place, or refuses with R140's text when n already wait;
// p.mu is held.
func (p *Pool) enqueue(held bool) (*Place, error) {
	if len(p.queue) >= p.n {
		return nil, refusef("Minion limit reached: %d running and %d waiting at this level. Use the reports you have, wait for one, or do the task yourself.", p.n, p.n)
	}
	pl := &Place{p: p, turn: make(chan struct{}), held: held}
	p.queue = append(p.queue, pl)
	return pl, nil
}

// eligible is the index of the first waiter before limit that is not held,
// or -1; p.mu is held.
func (p *Pool) eligible(limit int) int {
	for i, pl := range p.queue[:limit] {
		if !pl.held {
			return i
		}
	}
	return -1
}

// Ready makes a held place eligible where it stands in the queue, and grants
// it a free slot at once when no eligible waiter is ahead of it (RS6, RS7).
// On a place that is not held it does nothing.
func (pl *Place) Ready() {
	p := pl.p
	p.mu.Lock()
	defer p.mu.Unlock()
	if !pl.held || pl.gone {
		return
	}
	pl.held = false
	i := slices.Index(p.queue, pl)
	if i < 0 || p.running >= p.n || p.eligible(i) >= 0 {
		return
	}
	p.queue = slices.Delete(p.queue, i, i+1)
	p.running++
	close(pl.turn)
}

// Wait waits for the place's slot while ctx lasts, and returns ctx's cause
// when ctx ends first, the place given back (and marked so, BR8). With a nil
// error the slot is the caller's, to Release on the pool.
func (pl *Place) Wait(ctx context.Context) error {
	p := pl.p
	if pl.turn == nil { // a slot already
		if ctx.Err() != nil {
			pl.Abandon()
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
			pl.Abandon()
			return context.Cause(ctx)
		}
		return nil
	case <-ctx.Done():
	}
	pl.Abandon()
	return context.Cause(ctx)
}

// Abandon gives the place back without waiting for it: a slot already held,
// or handed over, is released, and a place in the queue leaves it. The place
// is marked given back, and a later Abandon, or one after a Wait that gave
// it back, does nothing, so no slot is released twice (0089-MADR BR8).
func (pl *Place) Abandon() {
	p := pl.p
	p.mu.Lock()
	defer p.mu.Unlock()
	if pl.gone {
		return
	}
	pl.gone = true
	if i := slices.Index(p.queue, pl); i >= 0 {
		p.queue = slices.Delete(p.queue, i, i+1)
		return
	}
	p.releaseLocked() // a slot held, or handed over as the wait ended: give it on
}

// Release gives back a slot Acquire took, to the first eligible waiter in
// queue order, passing over held places (RS7), and frees it when none is
// eligible. A Release with no slot taken is a programming error, and
// panics.
func (p *Pool) Release() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.releaseLocked()
}

// releaseLocked is Release's body; p.mu is held.
func (p *Pool) releaseLocked() {
	if p.running == 0 {
		panic(fmt.Sprintf("subagent: Release of a pool of %d with no slot taken", p.n))
	}
	i := p.eligible(len(p.queue))
	if i < 0 {
		p.running--
		return
	}
	pl := p.queue[i]
	p.queue = slices.Delete(p.queue, i, i+1)
	close(pl.turn)
}

// Waiters is how many places are queued now, held places included (RS7):
// the pool's queued count (0089-MADR BR3).
func (p *Pool) Waiters() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.queue)
}

// Levels is one root's pools, one per level (0076-MADR R85, N2), each
// admitting maxConcurrent running and as many waiting (R140). It was named
// Tree until 0089-PLAN P1 gave that name to the lifecycle tree, which holds
// its own pools; the runner's link uses it until 0089-PLAN P4 wires the
// tree and deletes it.
type Levels struct{ levels [2]*Pool }

// NewLevels is a pair of levels, each with a pool of perLevel.
func NewLevels(perLevel int) *Levels {
	return &Levels{levels: [2]*Pool{NewPool(perLevel), NewPool(perLevel)}}
}

// For is the pool of depth 1, the root's minions, or 2, theirs. Any other
// depth is a programming error, since the runner refuses depth above 2
// (R32), and panics.
func (l *Levels) For(depth int) *Pool {
	if depth < 1 || depth > len(l.levels) {
		panic(fmt.Sprintf("subagent: no pool for depth %d", depth))
	}
	return l.levels[depth-1]
}
