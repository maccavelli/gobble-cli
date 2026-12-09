package subagent

import (
	"context"
	"runtime"
	"testing"

	"github.com/maccavelli/gobble-cli/llm"
)

func reportOf(text string) llm.Message {
	return llm.Message{Role: llm.RoleUser, Content: []llm.Content{{Type: llm.ContentText, Text: text}}}
}

func textsOf(msgs []llm.Message) []string {
	var out []string
	for _, m := range msgs {
		out = append(out, m.Content[0].Text)
	}
	return out
}

// blocked yields until a goroutine is blocked in in's Wait or Drained: the
// test then knows the wake it makes next finds a waiter.
func blocked(in *Inbox) {
	for in.Waiting() == 0 {
		runtime.Gosched()
	}
}

// waitResult is what a Wait running on its own goroutine returned.
type waitResult struct{ msgs []llm.Message }

// waiting starts in.Wait(ctx) on a goroutine and returns its result channel,
// and a channel closed once the goroutine has been scheduled to run: the test
// does not depend on the Wait having blocked, only on its answer.
func waiting(ctx context.Context, in *Inbox) <-chan waitResult {
	out := make(chan waitResult, 1)
	go func() { out <- waitResult{in.Wait(ctx)} }()
	return out
}

func TestInbox_0076(t *testing.T) {
	// A report that finishes between the loop's "would end" check and its
	// Wait is not lost: Wait returns it at once, never blocking on its wake
	// channel alone (R411).
	t.Run("finished_before_wait", func(t *testing.T) {
		in := NewInbox()
		tk := in.Started("s2")
		if in.Outstanding() != 1 {
			t.Fatalf("[R411] Outstanding %d after Started, want 1", in.Outstanding())
		}
		in.Finished(tk, reportOf("one"))
		got := in.Wait(t.Context())
		if len(got) != 1 || textsOf(got)[0] != "one" {
			t.Errorf("[R411] Wait after the report finished gave %q, want it at once", textsOf(got))
		}
		// With nothing outstanding and nothing pending, Wait returns at once too.
		if got := in.Wait(t.Context()); got != nil {
			t.Errorf("[R411] Wait with no minion outstanding gave %q, want none", textsOf(got))
		}
	})
	// A ticket finishes once: a second Finished is ignored and Outstanding
	// never goes below zero (R396).
	t.Run("ticket_used_twice", func(t *testing.T) {
		in := NewInbox()
		a, b := in.Started("s2"), in.Started("s3")
		in.Finished(a, reportOf("first"))
		in.Finished(a, reportOf("again"))
		if n := in.Outstanding(); n != 1 {
			t.Errorf("[R396] Outstanding %d after one ticket finished twice, want 1 (the other minion's)", n)
		}
		in.Finished(b, reportOf("second"))
		if n := in.Outstanding(); n != 0 {
			t.Errorf("[R396] Outstanding %d after both finished, want 0", n)
		}
		if got := textsOf(in.Take()); len(got) != 2 || got[0] != "first" || got[1] != "second" {
			t.Errorf("[R396] the reports %q, want each once, in the order the minions ended", got)
		}
	})
	// A run that finishes before Start returns has its ticket already
	// (R425): Outstanding is zero after and its report is pending.
	t.Run("finished_before_start_returns", func(t *testing.T) {
		in := NewInbox()
		start := func() Ticket {
			tk := in.Started("s2")
			in.Finished(tk, reportOf("quick")) // the run ends inside Start
			return tk
		}
		start()
		if in.Outstanding() != 0 || in.Pending() != 1 {
			t.Errorf("[R425] after a run finished inside Start: Outstanding %d, pending %d, want 0 and 1", in.Outstanding(), in.Pending())
		}
	})
	t.Run("zero_ticket_ignored", func(t *testing.T) {
		in, other := NewInbox(), NewInbox()
		foreign := other.Started("x")
		in.Finished(Ticket{}, reportOf("zero"))
		in.Finished(foreign, reportOf("foreign"))
		if in.Pending() != 0 || other.Outstanding() != 1 {
			t.Errorf("[R425] a zero ticket or another inbox's changed this one: pending %d, other outstanding %d", in.Pending(), other.Outstanding())
		}
	})
	// A report wakes a Wait that is blocked; reports pending at a wake come
	// together, in the order the minions ended (R118, R144).
	t.Run("wait_wakes_on_report", func(t *testing.T) {
		in := NewInbox()
		a, b := in.Started("s2"), in.Started("s3")
		in.Finished(a, reportOf("a"))
		in.Finished(b, reportOf("b"))
		got := <-waiting(t.Context(), in)
		if g := textsOf(got.msgs); len(g) != 2 || g[0] != "a" || g[1] != "b" {
			t.Errorf("[R118] Wait gave %q, want both reports in order", g)
		}
		// Blocked first, then woken by a report from another goroutine.
		in = NewInbox()
		tk := in.Started("s4")
		res := waiting(t.Context(), in)
		blocked(in)
		in.Finished(tk, reportOf("late"))
		if g := textsOf((<-res).msgs); len(g) != 1 || g[0] != "late" {
			t.Errorf("[R83] Wait gave %q, want the report that came while it waited", g)
		}
	})
	// A Wake is sticky: one that comes before the Wait ends it at once, and
	// the Wait that follows blocks again (R426).
	t.Run("wake_is_sticky", func(t *testing.T) {
		in := NewInbox()
		tk := in.Started("s2")
		in.Wake() // before any Wait
		if got := in.Wait(t.Context()); got != nil {
			t.Errorf("[R426] Wait after a Wake gave %q, want it to return at once with none", textsOf(got))
		}
		// The wake was consumed: the next Wait blocks until the report.
		res := waiting(t.Context(), in)
		blocked(in)
		in.Finished(tk, reportOf("r"))
		if g := textsOf((<-res).msgs); len(g) != 1 || g[0] != "r" {
			t.Errorf("[R426] the Wait after a consumed wake gave %q, want the report", g)
		}
		// A Wake while blocked ends the Wait too.
		in = NewInbox()
		in.Started("s5")
		res = waiting(t.Context(), in)
		blocked(in)
		in.Wake()
		if got := (<-res).msgs; got != nil {
			t.Errorf("[R426] a Wake while waiting gave %q, want none", textsOf(got))
		}
	})
	// The context ends a Wait.
	t.Run("wait_ends_with_context", func(t *testing.T) {
		in := NewInbox()
		in.Started("s2")
		ctx, cancel := context.WithCancel(t.Context())
		res := waiting(ctx, in)
		blocked(in)
		cancel()
		if got := (<-res).msgs; got != nil {
			t.Errorf("[R83] Wait gave %q after its context ended, want none", textsOf(got))
		}
	})
	// Reports a turn took and did not read go back first; a load's seed is
	// pending as any report is (R428).
	t.Run("restore_and_push", func(t *testing.T) {
		in := NewInbox()
		in.Push(reportOf("seeded"))
		in.Restore(nil) // nothing to give back
		in.Restore([]llm.Message{reportOf("taken")})
		if g := textsOf(in.Take()); len(g) != 2 || g[0] != "taken" || g[1] != "seeded" {
			t.Errorf("[R428] the reports %q, want the restored one first, then the seeded", g)
		}
	})
	// Drained waits for no minion to be outstanding, taking no report.
	t.Run("drained", func(t *testing.T) {
		in := NewInbox()
		tk := in.Started("s2")
		done := make(chan bool, 1)
		go func() { done <- in.Drained(t.Context()) }()
		blocked(in)
		if in.Waiting() != 1 {
			t.Errorf("[R98] Waiting is %d with Drained blocked, want 1", in.Waiting())
		}
		in.Finished(tk, reportOf("kept"))
		if !<-done {
			t.Error("[R98] Drained gave false, want true once no minion is outstanding")
		}
		if in.Pending() != 1 {
			t.Errorf("[R98] Drained took a report: pending %d, want 1", in.Pending())
		}
		in.Started("s3")
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		if in.Drained(ctx) {
			t.Error("[R98] Drained gave true with a minion outstanding and its context ended")
		}
	})
}
