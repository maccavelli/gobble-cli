package subagent

import "testing"

// TestInbox_0089: the inbox's count of the runs going, in one read under its
// own lock (0089-MADR BR115, T13, BR107).
func TestInbox_0089(t *testing.T) {
	t.Run("going_skips_stopping", inboxGoingSkipsStopping)
}

// inboxGoingSkipsStopping: two runs started, a and b; Wake with a's ticket
// marks a Stopping and wakes the Wait under way: Going counts b alone while
// Outstanding still counts both. a's Finished drops its mark with it, so
// Going still counts b, and b's leaves none. A spent ticket, a zero one and
// one of another Inbox given to Wake mark nothing, and a Wake with no ticket
// marks nothing either.
func inboxGoingSkipsStopping(t *testing.T) {
	in := NewInbox()
	a, b := in.Started("a"), in.Started("b")
	if g, o := in.Going(), in.Outstanding(); g != 2 || o != 2 {
		t.Fatalf("[BR115] after two starts: Going %d, Outstanding %d; want 2 and 2", g, o)
	}
	in.Wake()
	if g := in.Going(); g != 2 {
		t.Errorf("[BR115] a Wake with no ticket left Going %d, want 2: it marks nothing", g)
	}
	if got := in.Wait(t.Context()); got != nil { // spends that Wake
		t.Fatalf("[R426] the Wait after a Wake gave %q, want none", textsOf(got))
	}
	waited := waiting(t.Context(), in)
	blocked(in)
	in.Wake(a)
	if r := <-waited; r.msgs != nil {
		t.Errorf("[BR107] the Wait woken by a's stop gave %q, want none", textsOf(r.msgs))
	}
	if g, o := in.Going(), in.Outstanding(); g != 1 || o != 2 {
		t.Errorf("[BR115,T13] after a's stop: Going %d, Outstanding %d; want 1 (b) and 2", g, o)
	}
	in.Wake(a) // a second mark of the same ticket
	if g := in.Going(); g != 1 {
		t.Errorf("[BR115] a second stop of a left Going %d, want 1", g)
	}
	in.Finished(a, reportOf("a"))
	if g, o := in.Going(), in.Outstanding(); g != 1 || o != 1 {
		t.Errorf("[BR115] after a's Finished: Going %d, Outstanding %d; want 1 (b) and 1: its mark leaves with it", g, o)
	}
	other := NewInbox()
	foreign := other.Started("x")
	in.Wake(a, Ticket{}, foreign) // spent, zero, another Inbox's
	if g := in.Going(); g != 1 {
		t.Errorf("[BR115] a Wake with a spent, a zero and a foreign ticket left Going %d, want 1: none marks b", g)
	}
	if g := other.Going(); g != 1 {
		t.Errorf("[BR115] the other Inbox's Going is %d after its ticket was given to this one's Wake, want 1", g)
	}
	in.Finished(b, reportOf("b"))
	if g, o := in.Going(), in.Outstanding(); g != 0 || o != 0 {
		t.Errorf("[BR115] after b's Finished: Going %d, Outstanding %d; want 0 and 0", g, o)
	}
}
