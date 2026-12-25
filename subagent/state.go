package subagent

import (
	"fmt"
	"sync"
)

// State is where a run is. Only the run's own goroutine moves it (0089-MADR
// "The run state machine").
type State uint8

// The run's states, in the order a run passes them.
const (
	Admitted            State = iota // a slot is held; the run goroutine is starting
	Queued                           // waiting for its level's slot
	AwaitingPredecessor              // a replacement on a held place: the run it replaces has not ended; no slot is asked (RS6, RS7)
	Opening                          // its session and file are being made
	Running                          // its turn runs
	Ending                           // its children joined, its end being written
	Ended                            // its end written or refused; done closed
)

// Cause is why a run was stopped. It is recorded on the run's StopSignal
// before the signal closes. The highest cause recorded before the run
// enters Ending decides its status; a cause after that is ignored (B21).
// CauseUser and CauseTurn, the user's causes, come only from the agent's
// cancel (session/cancel, _gobble/cancel_minion and a client's
// $/cancel_request); CauseClose and CauseExit only from Shutdown (MR1, MR14).
type Cause uint8

// The causes; rank, not this order, decides which one a signal keeps.
const (
	CauseNone        Cause = iota
	CauseParentEnded       // cancelled: its parent run is ending
	CauseHalt              // cancelled: its parent's turn stopped on its own error (T6)
	CauseUser              // cancelled: session/cancel naming the minion
	CauseTurn              // cancelled: session/cancel or $/cancel_request of its root's turn
	CauseClose             // interrupted: the root's session/close (Shutdown)
	CauseExit              // interrupted: the agent's close, or the connection's end (Shutdown)
)

// Input is what moves a run; Next is the pure transition function. An
// input a state does not take is an error naming both, never a panic.
type Input uint8

// The inputs a run's goroutine feeds Next.
const (
	SlotGranted      Input = iota // its level's pool gave it a slot; refused in AwaitingPredecessor
	PredecessorEnded              // AwaitingPredecessor only: the run it replaces has ended, its done closed (RS6)
	GoroutineRuns                 // Admitted: its goroutine reached Opening's check
	Opened                        // its session and file are made
	OpenFailed
	Cancelled // its StopSignal closed; the cause is on the signal (MR14)
	TurnReturned
	Panicked
	ChildrenJoined // or the tree's abandon channel closed
	EndWritten     // its end entries written or refused
)

// transitions is the run's machine: for each state, the inputs it takes and
// where each leads. A pair not listed is refused.
var transitions = map[State]map[Input]State{
	Admitted:            {GoroutineRuns: Opening, Cancelled: Ending},
	Queued:              {SlotGranted: Opening, Cancelled: Ending},
	AwaitingPredecessor: {PredecessorEnded: Queued, Cancelled: Ending},
	Opening:             {Opened: Running, OpenFailed: Ending, Cancelled: Ending, Panicked: Ending},
	Running:             {TurnReturned: Ending, Cancelled: Ending, Panicked: Ending},
	Ending:              {ChildrenJoined: Ending, EndWritten: Ended, Panicked: Ended},
}

// Next is where s goes on in, or an error naming both when s does not take
// in.
func Next(s State, in Input) (State, error) {
	if to, ok := transitions[s][in]; ok {
		return to, nil
	}
	return s, fmt.Errorf("subagent: a run in state %s does not take input %s", stateName(s), inputName(in))
}

var stateNames = [...]string{"Admitted", "Queued", "AwaitingPredecessor", "Opening", "Running", "Ending", "Ended"}

var inputNames = [...]string{"SlotGranted", "PredecessorEnded", "GoroutineRuns", "Opened", "OpenFailed", "Cancelled",
	"TurnReturned", "Panicked", "ChildrenJoined", "EndWritten"}

var causeNames = [...]string{"none", "parent-ended", "halt", "user", "turn", "close", "exit"}

// stateName, inputName and causeName are the names messages use.
func stateName(s State) string  { return nameOf(stateNames[:], int(s), "state") }
func inputName(in Input) string { return nameOf(inputNames[:], int(in), "input") }
func causeName(c Cause) string  { return nameOf(causeNames[:], int(c), "cause") }

func nameOf(names []string, i int, kind string) string {
	if i < len(names) {
		return names[i]
	}
	return fmt.Sprintf("%s(%d)", kind, i)
}

// rank orders causes for B21: exit over close over the user's three
// (turn, user and halt, which rank together) over parent-ended.
func rank(c Cause) int {
	switch c {
	case CauseParentEnded:
		return 1
	case CauseHalt, CauseUser, CauseTurn:
		return 2
	case CauseClose:
		return 3
	case CauseExit:
		return 4
	default:
		return 0
	}
}

// StopSignal is one run's stop: a channel closed once and the cause
// recorded before it closes (MR14, B32). Its fields are guarded by its own
// mu, a leaf lock: nothing is taken and no I/O is done while it is held,
// and it may be taken under Tree.mu. A minion's node has one for its run;
// the root has one per turn, which BeginTurn makes. The zero value is an
// open signal.
type StopSignal struct {
	mu      sync.Mutex
	cause   Cause
	frozen  bool          // set by the owner at Ending's entry: no later cause is recorded (B21)
	stopped chan struct{} // closed by the first Close; made on first use
}

// Close records c by B21's ranking unless the signal is frozen, then
// closes the channel if it is open: the first close wins for the channel,
// the ranking for the cause. It reports whether this call closed it.
func (s *StopSignal) Close(c Cause) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.frozen && rank(c) > rank(s.cause) {
		s.cause = c
	}
	ch := s.ch()
	if isClosed(ch) {
		return false
	}
	close(ch)
	return true
}

// Stopped is closed once the signal is.
func (s *StopSignal) Stopped() <-chan struct{} {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.ch()
}

// Cause is the cause recorded so far: CauseNone while none is.
func (s *StopSignal) Cause() Cause {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cause
}

// Freeze keeps the cause recorded so far: the run's owner calls it at
// Ending's entry, and later causes are ignored (B21). A later Close still
// closes an open channel.
func (s *StopSignal) Freeze() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.frozen = true
}

// Frozen reports whether the owner has frozen the signal at Ending's entry,
// read under the signal's own lock: a close that marks a run reads it to
// know whether the run's cause is already its final one (0089-MADR BR112).
func (s *StopSignal) Frozen() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.frozen
}

// ch is the signal's channel, made on first use; s.mu is held.
func (s *StopSignal) ch() chan struct{} {
	if s.stopped == nil {
		s.stopped = make(chan struct{})
	}
	return s.stopped
}

// isClosed reports whether ch is closed, without waiting.
func isClosed(ch <-chan struct{}) bool {
	select {
	case <-ch:
		return true
	default:
		return false
	}
}
