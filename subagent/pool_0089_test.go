package subagent

import "testing"

// poolCounts is a pool's slots taken and its queue's length, held places
// included.
func poolCounts(p *Pool) (running, queued int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.running, len(p.queue)
}

// admitOK takes a place on p, failing the test, tagged row, on a refusal.
func admitOK(t *testing.T, row string, p *Pool) *Place {
	t.Helper()
	pl, err := p.Admit()
	if err != nil {
		t.Fatalf("[%s] Admit: %v", row, err)
	}
	return pl
}

// heldOK takes a held place on p, failing the test, tagged row, on a refusal.
func heldOK(t *testing.T, row string, p *Pool) *Place {
	t.Helper()
	pl, err := p.AdmitHeld()
	if err != nil {
		t.Fatalf("[%s] AdmitHeld: %v", row, err)
	}
	return pl
}

// granted reports whether pl holds a slot: given one by Admit, or handed one.
func granted(pl *Place) bool { return pl.turn == nil || isClosed(pl.turn) }

// TestPool_0089 holds RS7's held place: a queue place that asks no slot
// until it is made ready, counted against the queue's n as any waiter.
func TestPool_0089(t *testing.T) {
	t.Run("held_place", func(t *testing.T) {
		t.Run("admit_skips_held", func(t *testing.T) {
			p := NewPool(1)
			held := heldOK(t, "RS7", p)
			pl := admitOK(t, "RS7", p)
			if !granted(pl) {
				t.Errorf("[RS7] with a held place queued and the slot free, Admit queued its place instead of taking the slot")
			}
			if granted(held) {
				t.Errorf("[RS7] the held place was granted a slot")
			}
		})
		t.Run("release_skips_held", func(t *testing.T) {
			p := NewPool(2)
			first := admitOK(t, "RS7", p)
			admitOK(t, "RS7", p)
			held := heldOK(t, "RS7", p)
			waiter := admitOK(t, "RS7", p)
			if !granted(first) || granted(waiter) {
				t.Fatalf("[RS7] setup: the first place has a slot %v, the waiter %v", granted(first), granted(waiter))
			}
			p.Release()
			if granted(held) {
				t.Errorf("[RS7] Release handed its slot to the held place ahead of the waiter")
			}
			if !granted(waiter) {
				t.Errorf("[RS7] Release did not hand its slot to the eligible waiter")
			}
			if r, q := poolCounts(p); r != 2 || q != 1 {
				t.Errorf("[RS7] after the hand-over: %d running, %d queued, want 2 and 1", r, q)
			}
		})
		t.Run("ready_takes_free_slot", func(t *testing.T) {
			p := NewPool(1)
			admitOK(t, "RS7", p)
			held := heldOK(t, "RS7", p)
			p.Release() // passes over the held place: the slot is freed
			if r, q := poolCounts(p); r != 0 || q != 1 {
				t.Fatalf("[RS7] the slot released past a held place: %d running, %d queued, want 0 and 1", r, q)
			}
			held.Ready()
			if !granted(held) {
				t.Errorf("[RS7] Ready with the slot free and no eligible waiter ahead did not grant the slot")
			}
			if r, q := poolCounts(p); r != 1 || q != 0 {
				t.Errorf("[RS7] after Ready: %d running, %d queued, want 1 and 0", r, q)
			}
		})
		t.Run("held_counts_toward_queue", func(t *testing.T) {
			p := NewPool(2)
			admitOK(t, "RS7", p) // every slot of the level taken first (record pass 4)
			admitOK(t, "RS7", p)
			heldOK(t, "RS7", p)
			heldOK(t, "RS7", p)
			want := "Minion limit reached: 2 running and 2 waiting at this level. Use the reports you have, wait for one, or do the task yourself."
			if _, err := p.Admit(); err == nil || err.Error() != want {
				t.Errorf("[RS7] Admit with every slot taken and n held places queued = %v, want R140's %q", err, want)
			}
			if _, err := p.AdmitHeld(); err == nil || err.Error() != want {
				t.Errorf("[RS7] AdmitHeld with the queue full = %v, want R140's %q", err, want)
			}
		})
		t.Run("abandon_held", func(t *testing.T) {
			p := NewPool(1)
			admitOK(t, "RS7", p)
			held := heldOK(t, "RS7", p)
			held.Abandon()
			if r, q := poolCounts(p); r != 1 || q != 0 {
				t.Errorf("[RS7] after the held place was abandoned: %d running, %d queued, want 1 and 0", r, q)
			}
			// A held place made ready and granted gives its slot back when abandoned.
			p.Release()
			ready := heldOK(t, "RS7", p)
			ready.Ready()
			if !granted(ready) {
				t.Fatalf("[RS7] the ready place was not granted the free slot")
			}
			ready.Abandon()
			if r, q := poolCounts(p); r != 0 || q != 0 {
				t.Errorf("[RS7] after the granted place was abandoned: %d running, %d queued, want 0 and 0", r, q)
			}
		})
	})
}
