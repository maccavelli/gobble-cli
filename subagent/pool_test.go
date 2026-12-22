package subagent

import (
	"context"
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// waitFor polls cond until it holds or 5 s pass, failing the test, tagged
// row, then.
func waitFor(t *testing.T, row, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("[%s] timed out waiting for %s", row, what)
		}
		time.Sleep(time.Millisecond)
	}
}

// neverAboveN starts eight minions on a pool of four, each holding its slot
// until all eight run or wait, and checks that four ran at once.
func neverAboveN(t *testing.T) {
	p := NewPool(4)
	var running, peak atomic.Int32
	hold := make(chan struct{})
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			if err := p.Acquire(context.Background()); err != nil {
				t.Errorf("[R33] Acquire: %v", err)
				return
			}
			n := running.Add(1)
			for m := peak.Load(); n > m && !peak.CompareAndSwap(m, n); m = peak.Load() {
			}
			<-hold
			running.Add(-1)
			p.Release()
		})
	}
	waitFor(t, "R33", "eight minions running or waiting", func() bool { return int(running.Load())+p.Waiters() == 8 })
	close(hold)
	wg.Wait()
	if got := peak.Load(); got != 4 {
		t.Errorf("[R33] at most %d ran at once, want 4", got)
	}
}

// handOverInOrder queues two waiters on a full pool and checks that a
// release hands the slot to the first.
func handOverInOrder(t *testing.T) {
	p := NewPool(2)
	for range 2 {
		if err := p.Acquire(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	order := make(chan int, 2)
	for i := range 2 {
		go func() {
			if err := p.Acquire(context.Background()); err == nil {
				order <- i
			}
		}()
		waitFor(t, "R33", "the waiter", func() bool { return p.Waiters() == i+1 })
	}
	p.Release()
	if first := <-order; first != 0 {
		t.Errorf("[R33] waiter %d got the slot first, want waiter 0", first)
	}
	p.Release()
	<-order
	p.Release()
	p.Release()
}

// cancelAndTurnTogether makes a waiter's turn and its context's end both
// ready before it waits, many times, so its select may take either:
// Acquire must return the cause, never nil, and leave the slot free.
func cancelAndTurnTogether(t *testing.T) {
	for i := range 200 {
		p := NewPool(1)
		if err := p.Acquire(context.Background()); err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithCancel(context.Background())
		queued, ready := make(chan struct{}), make(chan struct{})
		p.beforeWait = func() { close(queued); <-ready }
		done := make(chan error, 1)
		go func() { done <- p.Acquire(ctx) }()
		select {
		case <-queued:
		case err := <-done:
			t.Fatalf("[R33] run %d: a second Acquire on a full pool of one returned %v without waiting", i, err)
		}
		cancel()
		p.Release() // hands the slot to the waiter
		close(ready)
		if err := <-done; !errors.Is(err, context.Canceled) {
			t.Fatalf("[R33] run %d: Acquire with its turn and its cancel ready together = %v, want context.Canceled", i, err)
		}
		probe, stop := context.WithTimeout(context.Background(), 5*time.Second)
		err := p.Acquire(probe)
		stop()
		if err != nil {
			t.Fatalf("[R33] run %d: the slot was not given on: %v", i, err)
		}
	}
}

func TestPool_0076(t *testing.T) {
	t.Run("never_above_n", neverAboveN)
	t.Run("hand_over_in_order", handOverInOrder)
	t.Run("cancel_and_turn_together", cancelAndTurnTogether)
	t.Run("zero_clamps_to_one", func(t *testing.T) {
		for _, n := range []int{0, -3} {
			p := NewPool(n)
			if err := p.Acquire(context.Background()); err != nil {
				t.Fatalf("[R33] NewPool(%d): the first Acquire: %v", n, err)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
			err := p.Acquire(ctx)
			cancel()
			if !errors.Is(err, context.DeadlineExceeded) {
				t.Errorf("[R33] NewPool(%d): a second Acquire = %v, want it to wait until its deadline", n, err)
			}
		}
	})
	t.Run("cancel_while_waiting", func(t *testing.T) {
		p := NewPool(1)
		if err := p.Acquire(context.Background()); err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithCancel(context.Background())
		done := make(chan error, 1)
		go func() { done <- p.Acquire(ctx) }()
		waitFor(t, "R33", "the waiter", func() bool { return p.Waiters() == 1 })
		cancel()
		if err := <-done; !errors.Is(err, context.Canceled) {
			t.Errorf("[R33] a cancelled waiter's Acquire = %v, want context.Canceled", err)
		}
		if w := p.Waiters(); w != 0 {
			t.Errorf("[R33] %d still waiting after the cancel, want 0", w)
		}
		p.Release()
		if err := p.Acquire(context.Background()); err != nil {
			t.Errorf("[R33] Acquire after the release: %v", err)
		}
	})
	t.Run("waiters_bounded", func(t *testing.T) {
		p := NewPool(2)
		for range 2 {
			if err := p.Acquire(context.Background()); err != nil {
				t.Fatal(err)
			}
		}
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		var wg sync.WaitGroup
		for range 2 {
			wg.Go(func() { _ = p.Acquire(ctx) })
		}
		waitFor(t, "R33", "two waiters", func() bool { return p.Waiters() == 2 })
		timed, stop := context.WithTimeout(context.Background(), 5*time.Second)
		err := p.Acquire(timed)
		stop()
		if err == nil || errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("[R33] a fifth Acquire = %v, want it refused at once", err)
		}
		want := "Minion limit reached: 2 running and 2 waiting at this level. Use the reports you have, wait for one, or do the task yourself."
		if err.Error() != want {
			t.Errorf("[R140] the refusal = %q, want %q", err, want)
		}
		cancel()
		wg.Wait()
	})
}

// A place is admitted, or refused, at once; its wait comes later; an
// abandoned or cancelled one gives its place back (R124, R140).
func TestPoolAdmit_0076(t *testing.T) {
	t.Run("admit_refuses_at_once", func(t *testing.T) {
		p := NewPool(1)
		first, err := p.Admit() // the slot
		if err != nil {
			t.Fatal(err)
		}
		second, err := p.Admit() // the one place in the queue
		if err != nil {
			t.Fatal(err)
		}
		if _, err := p.Admit(); err == nil || !strings.Contains(err.Error(), "Minion limit reached: 1 running and 1 waiting at this level") {
			t.Errorf("[R140] a third place = %v, want R140's refusal at once", err)
		}
		if err := first.Wait(t.Context()); err != nil {
			t.Fatalf("[R124] the held slot's Wait = %v", err)
		}
		done := make(chan error, 1)
		go func() { done <- second.Wait(t.Context()) }()
		p.Release() // the slot goes to the waiting place
		if err := <-done; err != nil {
			t.Fatalf("[R124] the queued place's Wait = %v, want the slot handed over", err)
		}
		p.Release()
	})
	t.Run("abandon_gives_back", func(t *testing.T) {
		p := NewPool(1)
		held, err := p.Admit()
		if err != nil {
			t.Fatal(err)
		}
		queued, err := p.Admit()
		if err != nil {
			t.Fatal(err)
		}
		queued.Abandon() // out of the queue
		held.Abandon()   // its slot given back
		if p.Waiters() != 0 {
			t.Errorf("[R124] %d waiter(s) after the queued place was abandoned", p.Waiters())
		}
		if err := p.Acquire(t.Context()); err != nil {
			t.Errorf("[R124] Acquire after both places were abandoned: %v, want a free slot", err)
		}
	})
	t.Run("wait_after_cancel_gives_back", func(t *testing.T) {
		p := NewPool(1)
		held, err := p.Admit()
		if err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		if err := held.Wait(ctx); !errors.Is(err, context.Canceled) {
			t.Errorf("[R402] Wait on a cancelled context = %v, want its cause", err)
		}
		if err := p.Acquire(t.Context()); err != nil {
			t.Errorf("[R402] the cancelled place kept its slot: %v", err)
		}
	})
}

func TestTree_0076(t *testing.T) {
	tree := NewLevels(1)
	one, two := tree.For(1), tree.For(2)
	if one == two {
		t.Fatal("[R85] depths 1 and 2 share one pool")
	}
	if err := one.Acquire(context.Background()); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := two.Acquire(ctx); err != nil {
		t.Errorf("[R85] depth 2's Acquire with depth 1 full = %v, want a slot of its own", err)
	}
	for _, depth := range []int{0, 3} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("[R85] For(%d) did not panic", depth)
				}
			}()
			tree.For(depth)
		}()
	}
}
