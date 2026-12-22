package acpserver

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"runtime/debug"
	"strings"
	"sync"

	acp "github.com/maccavelli/acp-go-sdk2"

	"github.com/maccavelli/gobble-cli/acpext"
	"github.com/maccavelli/gobble-cli/subagent"
)

// A minion opened and run directly, with no wire (0089-MADR K3, P3): its
// turn claimed through claimMinionTurn, a foreground run's turn on a short
// turn goroutine of its own, a panic recovered and logged on the goroutine it
// happens on, and the entries a run's owner writes marked as they land, so a
// recovered run writes only those missing, under one guard that a panic in
// the writes themselves never gets past (B14, B30, BR14, BR17, BR18, BR29).

// writtenEntry is one of the entries a run's owner writes to its parent's
// file (0089-MADR B30, BR14); P4 moves the set onto the tree's node.
type writtenEntry uint8

const (
	writtenOpened writtenEntry = 1 << iota
	writtenReport
	writtenRollUp
	writtenEnd
)

// names are the entries of set w, in the run's order, for a warning.
func (w writtenEntry) names() string {
	var out []string
	for _, e := range []struct {
		w    writtenEntry
		name string
	}{{writtenOpened, "opened"}, {writtenReport, "report"}, {writtenRollUp, "roll-up"}, {writtenEnd, "end"}} {
		if w&e.w != 0 {
			out = append(out, e.name)
		}
	}
	return strings.Join(out, ", ")
}

// errInternal is the error of a run that panicked (0089-MADR B14).
var errInternal = errors.New("internal error")

// minionTask is one run's owner in P3, before the tree is wired: it holds the
// run's written set, which its top-level defer reads (0089-MADR BR14).
type minionTask struct {
	a   *Agent
	run *minionRun

	mu      sync.Mutex
	written writtenEntry

	// owns says this task took the run's end claim (0076-MADR R416), so its
	// top-level recover writes what its normal path left; gaveUp says a panic
	// in the end's writes was recovered, after which they are never entered
	// again (0089-MADR BR29). Both are the run goroutine's alone.
	owns, gaveUp bool
}

// mark records that w landed.
func (t *minionTask) mark(w writtenEntry) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.written |= w
}

// has says w has landed.
func (t *minionTask) has(w writtenEntry) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.written&w != 0
}

// panicAttrs are the log attributes of a recovered panic of the run, with
// its stack; each panic is logged once, by the recover that caught it
// (0089-MADR B14, BR18, BR29).
func (t *minionTask) panicAttrs(v any, stack []byte) []any {
	run := t.run
	return []any{slog.String("session", string(run.id)), slog.String("parent", string(run.parent.id)),
		slog.String("panic", fmt.Sprint(v)), slog.String("stack", string(stack))}
}

// failed is the outcome of a run that panicked: failed "internal error"
// (0089-MADR B14, B30).
func (t *minionTask) failed() subagent.Outcome {
	run := t.run
	run.mu.Lock()
	defer run.mu.Unlock()
	return subagent.Outcome{Session: string(run.id), Status: statusFailed, Err: errInternal, ToolCalls: run.calls,
		Touched: append([]string(nil), run.touched...)}
}

// panicked logs a recovered panic of the run goroutine, once, with its
// stack, and is the run's outcome: failed "internal error" (0089-MADR B14,
// BR18).
func (t *minionTask) panicked(v any, stack []byte) subagent.Outcome {
	t.a.logger.Error("minion: a panic in its run was recovered; it ends failed", t.panicAttrs(v, stack)...)
	return t.failed()
}

// setOutcome makes o the run's outcome.
func (t *minionTask) setOutcome(o subagent.Outcome) {
	t.run.mu.Lock()
	defer t.run.mu.Unlock()
	t.run.outcome = o
}

// claimEnd takes the run's end claim, the one writer of its end (0076-MADR
// R416, kept until P5), or says this task already took it: a claimant that
// wrote the end leaves nothing to write (0089-MADR BR18, BR29).
func (t *minionTask) claimEnd(ctx context.Context) bool {
	if !t.owns {
		t.owns = t.run.claim()
	}
	if !t.owns {
		t.a.logger.WarnContext(ctx, "minion: its end came after an earlier claimant wrote it; dropped",
			slog.String("session", string(t.run.id)), slog.String("parent", string(t.run.parent.id)))
	}
	return t.owns
}

// guardEnd runs write, the run's end writes of the entries in want, under
// one recover (0089-MADR BR29). A panic in them is recovered here, once: its
// value and stack logged once, and a warning naming the entries of want that
// did not land, which the reconcile after this process ends writes
// (0076-MADR R381, R387). The writes are never entered again, so a store that
// keeps panicking is asked once. It says whether the run's end stands as
// written: true when write ran to its end, and when a panic came only after
// every entry of want had landed, as in the parent's usage update that
// writeRollUp sends after the end, which is not one of the end's writes:
// then nothing is missing, no warning is written, and the run keeps the
// status its end entry records (BR29's 2026-12-22 amendment).
func (t *minionTask) guardEnd(ctx context.Context, want writtenEntry, write func()) (ok bool) {
	if t.gaveUp {
		return false
	}
	defer func() {
		if v := recover(); v != nil {
			t.gaveUp = true
			t.mu.Lock()
			missing := want &^ t.written
			t.mu.Unlock()
			if missing == 0 {
				ok = true
				t.a.logger.ErrorContext(ctx, "minion: a panic after its end's writes was recovered; its end stands as written",
					t.panicAttrs(v, debug.Stack())...)
				return
			}
			ok = false
			t.a.logger.ErrorContext(ctx, "minion: a panic in its end's writes was recovered; it ends failed", t.panicAttrs(v, debug.Stack())...)
			t.a.logger.WarnContext(ctx, "minion: its end's writes were stopped by a panic; a live prompt of its parent after this process ends reconciles them",
				slog.String("session", string(t.run.id)), slog.String("parent", string(t.run.parent.id)),
				slog.String("missing", missing.names()))
		}
	}()
	write()
	return true
}

// endForeground writes a foreground run's roll-up and end, through the
// claim's one writer and under the end's guard, each only when the written
// set lacks it; its normal path and its top-level recover both end here
// (0089-MADR B30, BR18, BR29). It returns the run's outcome: o, or failed
// "internal error" when the writes panicked before every entry landed.
func (t *minionTask) endForeground(ctx context.Context, ms *liveSession, o subagent.Outcome, estimated bool) subagent.Outcome {
	a, run := t.a, t.run
	if !t.claimEnd(ctx) {
		return o
	}
	if !t.guardEnd(ctx, writtenRollUp|writtenEnd, func() {
		if !t.has(writtenRollUp) {
			a.writeRollUpThen(ctx, run.parent, a.runRollUp(run.parent, ms, run.job.Spec.Name, estimated), string(o.Status), o.ToolCalls, t.mark)
		}
	}) {
		return t.failed()
	}
	return o
}

// endBackground is a background run's end by its own goroutine, through the
// claim's one writer (0076-MADR R416, kept until P5; 0089-MADR BR18). It
// writes only the entries the written set lacks, in the run's order: the
// opened mark, when the session opened and its mark never landed; the report;
// the roll-up and end (B30, BR14); all under the end's guard, whose warning
// names the opened mark too when the session opened (BR29 and its 2026-12-22
// amendment). The report's text is made first and delivered from memory
// whatever the writes did (B19's rule). Then the ticket's Finished and done,
// once.
func (t *minionTask) endBackground(ctx context.Context, ms *liveSession, o subagent.Outcome, estimated bool) {
	a, run := t.a, t.run
	if !t.claimEnd(ctx) {
		return
	}
	text := reportTextOf(run, o)
	delivered := false
	want := writtenReport | writtenRollUp | writtenEnd
	if ms != nil {
		want |= writtenOpened
	}
	if !t.guardEnd(ctx, want, func() {
		if ms != nil && !t.has(writtenOpened) {
			if a.writeOpened(ctx, run.parent, ms) == nil {
				t.mark(writtenOpened)
			}
		}
		if !t.has(writtenReport) {
			id := a.appendReport(ctx, run, o, text)
			t.mark(writtenReport)
			delivered = true
			a.deliverReport(run, o, text, id)
		}
		if !t.has(writtenRollUp) {
			a.writeRollUpThen(ctx, run.parent, a.rollUpOf(run, ms, estimated), string(o.Status), o.ToolCalls, t.mark)
		}
	}) {
		o = t.failed()
	}
	if !delivered {
		a.deliverReport(run, o, text, "") // its append panicked: from memory (B19)
	}
	t.setOutcome(o) // valid once Done is closed
	run.inbox.Finished(run.ticket, reportMessage(text))
	run.finish() // Done closes with nothing outstanding for the run
}

// turnPanic is a panic on a foreground run's turn goroutine, logged there
// and handed to the run goroutine as the turn's result (0089-MADR BR18).
type turnPanic struct {
	value any
}

func (p *turnPanic) Error() string { return errInternal.Error() }

// turnResult is a turn's answer, or its panic.
type turnResult struct {
	resp acp.PromptResponse
	err  error
}

// foregroundTurn claims minion ms's turn and runs it on a turn goroutine of
// its own, then waits for the first of its answer and ctx's end, the run's
// cancel: a turn deaf to its cancel holds that goroutine, not the run's, so
// R375's bound, which the caller's waitTurn keeps, still ends the run
// (0089-MADR BR17). A panic on the turn goroutine is recovered there, after
// the turn's claim is released, logged there once with its stack, so a panic
// after the run's cancel, whose result no one reads, is logged too, and
// returned as a *turnPanic (BR18).
func (t *minionTask) foregroundTurn(ctx context.Context, ms *liveSession, prompt string) (acp.PromptResponse, error) {
	turn, err := t.a.claimMinionTurn(ctx, ms, prompt)
	if err != nil {
		return acp.PromptResponse{}, err
	}
	res := make(chan turnResult, 1) // the turn never waits for a run past its bound
	go func() {
		defer func() {
			if v := recover(); v != nil {
				t.a.logger.ErrorContext(context.WithoutCancel(ctx), "minion: a panic in its turn was recovered", t.panicAttrs(v, debug.Stack())...)
				res <- turnResult{err: &turnPanic{value: v}}
			}
		}()
		resp, err := turn()
		res <- turnResult{resp: resp, err: err}
	}()
	select {
	case r := <-res:
		return r.resp, r.err
	case <-ctx.Done():
		select {
		case r := <-res: // answered as it was cancelled: the answer stands
			return r.resp, r.err
		default:
			return acp.PromptResponse{}, ctx.Err()
		}
	}
}

// claimMinionTurn claims minion ms's turn for a direct turn on prompt, a
// run's or a test's (0089-MADR BR17, B31). Under the Agent's mu, while ms is
// still the live session of its id and ctx has not ended, it claims as
// claimTurn claims a root's turn; otherwise it claims nothing, runs nothing
// and writes nothing to ms's file, and returns "unknown session" or the
// cancel (0076-MADR R388). The claim is made on the caller's goroutine; the
// returned turn runs runTurn over ms's peer's connection, its root's
// minionConn (BR15, BR16, BR27), and releases the claim when runTurn
// returns, never at the run's end or at R375's bound. The test hook
// beforeMinionClaim runs first, between the open and the claim.
func (a *Agent) claimMinionTurn(ctx context.Context, ms *liveSession, prompt string) (func() (acp.PromptResponse, error), error) {
	if hook := a.beforeMinionClaim; hook != nil {
		hook(ms)
	}
	turnCtx, cancel := context.WithCancel(ctx)
	a.mu.Lock()
	var refused error
	switch {
	case a.sessions[ms.id] != ms:
		refused = invalidParams(ms.id, "unknown session")
	case ctx.Err() != nil:
		refused = context.Cause(ctx)
	case ms.cancel != nil:
		refused = acp.NewInvalidRequest(errData(acpext.ErrorData{SessionID: string(ms.id), Reason: "a prompt is already running"}))
	}
	if refused != nil {
		a.mu.Unlock()
		cancel()
		return nil, refused
	}
	idle := make(chan struct{})
	ms.cancel, ms.idle = cancel, idle
	ms.claims++
	conn := ms.peer.conn
	a.mu.Unlock()
	release := func() {
		a.mu.Lock()
		ms.cancel, ms.idle = nil, nil
		a.mu.Unlock()
		cancel()
		close(idle)
	}
	req := acp.PromptRequest{SessionId: ms.id, Prompt: []acp.ContentBlock{acp.TextBlock(prompt)}}
	return func() (acp.PromptResponse, error) {
		defer release()
		return a.runTurn(turnCtx, ms, req, conn)
	}, nil
}

// closeMinion closes minion ms while its root lives, as the link's
// session/close of it did (0089-MADR BR21): its running turn cancelled first,
// as the SDK cancelled it before the close's handler ran, then closeSessionID's
// steps: out of the sessions map, kept in minionIDs, a running turn kept on
// its root's leftTurns (0076-MADR R365), its terminals released (R21), its log
// closed with the root's shared MCP servers kept, and its own minions closed
// (R335). Its cancel and its removal from the sessions map are one section
// of the Agent's mu, so a claimMinionTurn racing it either claimed first and
// is cancelled here, or comes after and is refused "unknown session"
// (0089-MADR BR30); the test hook afterMinionTaken runs right after that
// section. P5 replaces it with L16's and L23's own close.
func (a *Agent) closeMinion(ctx context.Context, ms *liveSession) error {
	a.mu.Lock()
	if ms.cancel != nil {
		ms.cancel()
	}
	s, idle, ok := a.takeSession(ms.id)
	a.mu.Unlock()
	if hook := a.afterMinionTaken; hook != nil {
		hook(ms)
	}
	if !ok {
		return invalidParams(ms.id, "unknown session")
	}
	return a.closeTaken(ctx, s, idle)
}
