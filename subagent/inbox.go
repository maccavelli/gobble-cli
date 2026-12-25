package subagent

import (
	"context"
	"sync"

	"github.com/maccavelli/gobble-cli/llm"
)

// Inbox holds a session's finished background minions' reports until its
// turn takes them, and counts the minions still running (0076-MADR Q1, R83,
// R411). It is agent.Background's method set, so a turn's loop waits on it
// when it would end with a minion outstanding, and a steer's Wake ends that
// wait. It is safe for use by several goroutines.
type Inbox struct {
	mu   sync.Mutex
	live map[uint64]string // the tickets not finished, to their minion's session
	// stopping are the live tickets whose run a stop made Stopping (Wake's
	// tickets); Finished drops a ticket's mark with it (0089-MADR BR115).
	stopping map[uint64]bool
	next     uint64
	pending  []llm.Message // the reports, in the order the minions ended (R118)
	woken    bool          // a Wake no Wait has consumed yet (R426)
	changed  chan struct{} // closed, and replaced, at every change a waiter may be waiting on
	blocked  int           // goroutines blocked in Wait or Drained
}

// Ticket is one run's claim on its Inbox: Started gives it, and Finished
// spends it once (0076-MADR R425). Its fields are unexported; the zero Ticket
// is spent already.
type Ticket struct {
	in *Inbox
	id uint64
}

// NewInbox is an empty Inbox.
func NewInbox() *Inbox {
	return &Inbox{live: map[uint64]string{}, stopping: map[uint64]bool{}, changed: make(chan struct{})}
}

// signal wakes every waiter, once. b.mu is held.
func (b *Inbox) signal() {
	close(b.changed)
	b.changed = make(chan struct{})
}

// Started records a background minion of session as outstanding and returns
// its ticket.
func (b *Inbox) Started(session string) Ticket {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.next++
	b.live[b.next] = session
	b.signal()
	return Ticket{in: b, id: b.next}
}

// Finished spends t: the minion is no longer outstanding, and report is
// pending for the turn. A zero ticket, one of another Inbox, and one already
// spent are ignored, so Outstanding never goes below zero and a run's report
// is delivered once (0076-MADR R396, R425).
func (b *Inbox) Finished(t Ticket, report llm.Message) {
	if t.in != b {
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if _, ok := b.live[t.id]; !ok {
		return
	}
	delete(b.live, t.id)
	delete(b.stopping, t.id)
	b.pending = append(b.pending, report)
	b.signal()
}

// Push puts reports in the inbox as pending, as a load's undelivered ones are
// (0076-MADR R428).
func (b *Inbox) Push(reports ...llm.Message) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.pending = append(b.pending, reports...)
	b.signal()
}

// Restore puts reports a turn took and did not read back at the front of the
// pending ones.
func (b *Inbox) Restore(reports []llm.Message) {
	if len(reports) == 0 {
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.pending = append(append([]llm.Message(nil), reports...), b.pending...)
	b.signal()
}

// Take removes and returns every pending report, in the order the minions
// ended (0076-MADR R118).
func (b *Inbox) Take() []llm.Message {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := b.pending
	b.pending = nil
	return out
}

// Pending is the number of reports waiting.
func (b *Inbox) Pending() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return len(b.pending)
}

// Waiting is the number of goroutines blocked in Wait or Drained now: a
// turn that waits for its minions, or holds its response, is one. It lets a
// test know a turn has reached its wait without a clock.
func (b *Inbox) Waiting() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.blocked
}

// Outstanding is the number of background minions started and not finished.
func (b *Inbox) Outstanding() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return len(b.live)
}

// Going is the number of background minions started, not finished and not
// Stopping, counted in one read under the Inbox's lock: a turn's end-of-turn
// wait and its held response wait on these only (0089-MADR T1, T3, T13,
// BR115).
func (b *Inbox) Going() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return len(b.live) - len(b.stopping)
}

// Wake makes the Wait under way, or the next, return at once: a steer or a
// follow-up has come (0076-MADR R426), or a stop has made runs Stopping. It
// is sticky: a Wake before the Wait is not lost. Each ticket given is marked
// Stopping first, in the same section, so a waiter woken reads Going without
// it (0089-MADR BR107, BR115); a zero ticket, one of another Inbox, and one
// already spent are ignored.
func (b *Inbox) Wake(stopping ...Ticket) {
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, t := range stopping {
		if _, ok := b.live[t.id]; ok && t.in == b {
			b.stopping[t.id] = true
		}
	}
	b.woken = true
	b.signal()
}

// Wait blocks until a report is pending, a Wake comes, no minion is
// outstanding, or ctx ends, and returns the pending reports, none for the
// last three. It checks all of them before it blocks, so a report that
// finishes between a caller's check and its Wait is not missed (0076-MADR
// R411).
func (b *Inbox) Wait(ctx context.Context) []llm.Message {
	for {
		b.mu.Lock()
		switch {
		case len(b.pending) > 0:
			out := b.pending
			b.pending = nil
			b.mu.Unlock()
			return out
		case len(b.live) == 0:
			b.mu.Unlock()
			return nil
		case b.woken:
			b.woken = false
			b.mu.Unlock()
			return nil
		}
		ch := b.block()
		select {
		case <-ch:
			b.unblock()
		case <-ctx.Done():
			b.unblock()
			return nil
		}
	}
}

// block counts the caller as blocked, and gives the channel its wait is for.
// b.mu is held, and released.
func (b *Inbox) block() chan struct{} {
	b.blocked++
	ch := b.changed
	b.mu.Unlock()
	return ch
}

func (b *Inbox) unblock() {
	b.mu.Lock()
	b.blocked--
	b.mu.Unlock()
}

// Drained blocks until no minion is outstanding, and says so, or until ctx
// ends, and says not. It takes no report: a held turn leaves them for the next
// prompt (0076-MADR R98).
func (b *Inbox) Drained(ctx context.Context) bool {
	for {
		b.mu.Lock()
		if len(b.live) == 0 {
			b.mu.Unlock()
			return true
		}
		ch := b.block()
		select {
		case <-ch:
			b.unblock()
		case <-ctx.Done():
			b.unblock()
			return false
		}
	}
}
