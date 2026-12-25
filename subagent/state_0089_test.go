package subagent

import (
	"strings"
	"testing"
)

// nextIs asserts that s takes in to want, tagged row.
func nextIs(t *testing.T, row string, s State, in Input, want State) {
	t.Helper()
	got, err := Next(s, in)
	if err != nil {
		t.Errorf("[%s] Next(%s, %s): %v, want %s", row, stateName(s), inputName(in), err, stateName(want))
		return
	}
	if got != want {
		t.Errorf("[%s] Next(%s, %s) = %s, want %s", row, stateName(s), inputName(in), stateName(got), stateName(want))
	}
}

// nextRefused asserts that s does not take in, with an error naming both.
func nextRefused(t *testing.T, row string, s State, in Input) {
	t.Helper()
	got, err := Next(s, in)
	if err == nil {
		t.Errorf("[%s] Next(%s, %s) = %s, want an error", row, stateName(s), inputName(in), stateName(got))
		return
	}
	for _, name := range []string{stateName(s), inputName(in)} {
		if !strings.Contains(err.Error(), name) {
			t.Errorf("[%s] Next(%s, %s)'s error %q does not name %s", row, stateName(s), inputName(in), err, name)
		}
	}
}

// TestNext_0089 holds the run's machine (0089-MADR "The run state
// machine"): each row's transition, and the causes' ranking on a run's
// stop signal (B21).
func TestNext_0089(t *testing.T) {
	t.Run("queued_slot", func(t *testing.T) {
		nextIs(t, "B1", Queued, SlotGranted, Opening)
	})
	t.Run("queued_cancel", func(t *testing.T) {
		nextIs(t, "B2", Queued, Cancelled, Ending)
	})
	t.Run("opening_ok", func(t *testing.T) {
		nextIs(t, "B3", Opening, Opened, Running)
	})
	t.Run("running_cancel", func(t *testing.T) {
		nextIs(t, "B12", Running, Cancelled, Ending)
		nextIs(t, "B12", Running, TurnReturned, Ending)
	})
	t.Run("ending_joins", func(t *testing.T) {
		// The join keeps the run in Ending, for its writes; only the writes end it.
		nextIs(t, "B16", Ending, ChildrenJoined, Ending)
		nextIs(t, "B16", Ending, EndWritten, Ended)
	})
	t.Run("cause_precedence", causePrecedence)
	t.Run("frozen_reported", frozenReported)
	t.Run("awaiting_predecessor", func(t *testing.T) {
		nextIs(t, "RS6", AwaitingPredecessor, PredecessorEnded, Queued)
		nextRefused(t, "RS6", AwaitingPredecessor, SlotGranted)
		nextIs(t, "RS6", AwaitingPredecessor, Cancelled, Ending)
		nextRefused(t, "RS6", Queued, PredecessorEnded)
	})
	t.Run("table", func(t *testing.T) {
		pairs, moves := 0, 0
		forEachPair(func(s State, in Input) {
			pairs++
			if to, ok := madrOutcome(s, in); ok {
				moves++
				nextIs(t, "BR7", s, in, to)
			} else {
				nextRefused(t, "BR7", s, in)
			}
		})
		if pairs != 70 || moves != 16 {
			t.Errorf("[BR7] the table test saw %d pairs and %d moves, want 70 and 16", pairs, moves)
		}
	})
}

// madrMoves is 0089-MADR "The run state machine", written out from that
// table and not from transitions: each move it lists. Its two named refusals
// (AwaitingPredecessor + SlotGranted, Queued + PredecessorEnded) and every
// pair it does not list are refused (BR7).
var madrMoves = []struct {
	from State
	in   Input
	to   State
}{
	{AwaitingPredecessor, PredecessorEnded, Queued},
	{AwaitingPredecessor, Cancelled, Ending},
	{Queued, SlotGranted, Opening},
	{Queued, Cancelled, Ending},
	{Admitted, GoroutineRuns, Opening},
	{Admitted, Cancelled, Ending},
	{Opening, Opened, Running},
	{Opening, OpenFailed, Ending},
	{Opening, Cancelled, Ending},
	{Opening, Panicked, Ending},
	{Running, TurnReturned, Ending},
	{Running, Cancelled, Ending},
	{Running, Panicked, Ending},
	{Ending, ChildrenJoined, Ending},
	{Ending, Panicked, Ended},
	{Ending, EndWritten, Ended},
}

// madrOutcome is where the MADR's table moves s on in, and whether it lists
// the move.
func madrOutcome(s State, in Input) (State, bool) {
	for _, m := range madrMoves {
		if m.from == s && m.in == in {
			return m.to, true
		}
	}
	return s, false
}

// forEachPair calls f with every state and input: 7 × 10 pairs.
func forEachPair(f func(State, Input)) {
	for s := range State(len(stateNames)) {
		for in := range Input(len(inputNames)) {
			f(s, in)
		}
	}
}

// causePrecedence closes one StopSignal twice per pair: the channel closes at
// the first close, and the cause is the higher ranked, the first among
// equals (B21: exit over close over the user's three over parent-ended).
func causePrecedence(t *testing.T) {
	pairs := []struct{ first, second, want Cause }{
		{CauseTurn, CauseClose, CauseClose},
		{CauseClose, CauseTurn, CauseClose},
		{CauseClose, CauseExit, CauseExit},
		{CauseExit, CauseClose, CauseExit},
		{CauseParentEnded, CauseTurn, CauseTurn},
		{CauseTurn, CauseParentEnded, CauseTurn},
		{CauseHalt, CauseExit, CauseExit},
		{CauseTurn, CauseUser, CauseTurn},
		{CauseUser, CauseHalt, CauseUser},
		{CauseHalt, CauseTurn, CauseHalt},
		{CauseParentEnded, CauseUser, CauseUser},
	}
	for _, p := range pairs {
		var s StopSignal
		if !s.Close(p.first) {
			t.Errorf("[B21] %s then %s: the first Close did not close the signal", causeName(p.first), causeName(p.second))
		}
		if !isClosed(s.Stopped()) {
			t.Errorf("[B21] %s then %s: Stopped is open after the first Close", causeName(p.first), causeName(p.second))
		}
		if s.Close(p.second) {
			t.Errorf("[B21] %s then %s: the second Close closed the signal again", causeName(p.first), causeName(p.second))
		}
		if got := s.Cause(); got != p.want {
			t.Errorf("[B21] %s then %s: cause %s, want %s", causeName(p.first), causeName(p.second), causeName(got), causeName(p.want))
		}
	}
}

// frozenReported: a signal reports its freeze (0089-MADR BR112): a new one
// is not frozen; after Freeze it is, and a later Close still closes the
// channel and keeps the cause recorded before the freeze (B21).
func frozenReported(t *testing.T) {
	var s StopSignal
	if s.Frozen() {
		t.Fatal("[BR112] a new signal reports frozen, want not")
	}
	s.Close(CauseTurn)
	if s.Frozen() {
		t.Error("[BR112] a closed signal reports frozen before Freeze, want not")
	}
	s.Freeze()
	if !s.Frozen() {
		t.Fatal("[BR112] Frozen is false after Freeze, want true")
	}
	var open StopSignal
	open.Freeze()
	if !open.Frozen() {
		t.Error("[BR112] an open signal's Frozen is false after Freeze, want true")
	}
	if !open.Close(CauseClose) || !isClosed(open.Stopped()) {
		t.Error("[BR112,B21] a Close after Freeze did not close the open channel")
	}
	if got := open.Cause(); got != CauseNone {
		t.Errorf("[BR112,B21] a Close after Freeze recorded %s, want none", causeName(got))
	}
}
