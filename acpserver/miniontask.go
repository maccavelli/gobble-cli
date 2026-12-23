package acpserver

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"runtime/debug"
	"strings"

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

// writtenNames are the entries of set w, in the run's order, for a warning.
func writtenNames(w subagent.Written) string {
	var out []string
	for _, e := range []struct {
		w    subagent.Written
		name string
	}{{subagent.WrittenOpened, "opened"}, {subagent.WrittenReport, "report"}, {subagent.WrittenRollUp, "roll-up"}, {subagent.WrittenEnd, "end"}} {
		if w&e.w != 0 {
			out = append(out, e.name)
		}
	}
	return strings.Join(out, ", ")
}

// errInternal is the error of a run that panicked (0089-MADR B14).
var errInternal = errors.New("internal error")

// minionTask is one run's owner: its run goroutine, which alone moves its
// node in its root's tree and ends it (0089-MADR "The run state machine",
// P4). The run's written set is its node's, read and marked through the
// tree (B30, BR14, BR33).
type minionTask struct {
	a *Agent
	// parent is the session whose minion tool the task serves: as the
	// parent's subagent.Runner, the task has no run, and each Start makes
	// the run's own task, its node's owner (0089-MADR BR61c).
	parent *liveSession
	run    *minionRun
	tree   *subagent.Tree
	node   *subagent.Node

	// owns says this task took the run's end claim (0076-MADR R416), so its
	// top-level recover writes what its normal path left; gaveUp says a panic
	// in the end's writes was recovered, after which they are never entered
	// again (0089-MADR BR29); ending says the node has moved into Ending;
	// spent is the run's roll-up's spend, which the owner reports before the
	// node's End (BR47). All are the run goroutine's alone.
	owns, gaveUp, ending bool
	spent                subagent.Spend
}

// mark records in the node's written set that w landed (BR14, BR33).
func (t *minionTask) mark(w subagent.Written) { t.tree.MarkWritten(t.node, w) }

// has says w has landed.
func (t *minionTask) has(w subagent.Written) bool { return t.tree.Written(t.node)&w != 0 }

// move is the owner's step of its node on in; a move the machine refuses is
// logged.
func (t *minionTask) move(in subagent.Input) {
	if err := t.tree.Move(t.node, in); err != nil {
		t.a.logger.Error("minion: its node did not move", slog.String("session", string(t.run.id)), slog.String("error", err.Error()))
	}
}

// toEnding moves the node into Ending on in, once, then runs the test hook
// beforeMinionEnd, before the end's writes (0089-MADR BR37).
func (t *minionTask) toEnding(in subagent.Input) {
	if t.ending {
		return
	}
	t.ending = true
	t.move(in)
	if hook := t.a.beforeMinionEnd; hook != nil {
		hook(t.run)
	}
}

// openInput is the input of an open that failed: Cancelled when the run was
// cancelled, OpenFailed otherwise.
func (t *minionTask) openInput() subagent.Input {
	if t.run.isCancelled() {
		return subagent.Cancelled
	}
	return subagent.OpenFailed
}

// endNode is the owner's last step: the run's final spend reported, then its
// node's End on in, which gives its place back, removes it, cancels its
// context and closes its done (0089-MADR BR3, BR34, BR47). The spend is its
// own roll-up's when its task took the run's claim, and the roll-up's of the
// claimant that took it otherwise, once that claimant has kept it (BR50). The
// test hook afterMinionSpend runs once the tree has taken the spend, before
// the End.
func (t *minionTask) endNode(in subagent.Input) {
	spent := t.spent
	if !t.owns && t.run.claimed.Load() {
		spent = t.run.keptSpend()
	}
	if err := t.tree.SetSpent(t.node, spent); err != nil {
		t.a.logger.Error("minion: its spend was refused", slog.String("session", string(t.run.id)), slog.String("error", err.Error()))
	} else if hook := t.a.afterMinionSpend; hook != nil {
		hook(t.run, spent)
	}
	if err := t.tree.End(t.node, in); err != nil {
		t.a.logger.Error("minion: its node did not end", slog.String("session", string(t.run.id)), slog.String("error", err.Error()))
	}
}

// spendOf is roll-up r's spend: its cost, or one unpriced run when its model
// is not priced (0076-MADR R152; 0089-MADR BR47, BR50).
func spendOf(r rollUp) subagent.Spend {
	if !r.priced {
		return subagent.Spend{Unpriced: 1}
	}
	e, _ := r.entry()
	return subagent.Spend{Cost: e.Usage.Cost.Total}
}

// noteSpend keeps roll-up r's spend for the node's end (0089-MADR BR47).
func (t *minionTask) noteSpend(r rollUp) { t.spent = spendOf(r) }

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
func (t *minionTask) guardEnd(ctx context.Context, want subagent.Written, write func()) (ok bool) {
	if t.gaveUp {
		return false
	}
	defer func() {
		if v := recover(); v != nil {
			t.gaveUp = true
			missing := want &^ t.tree.Written(t.node)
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
				slog.String("missing", writtenNames(missing)))
		}
	}()
	write()
	return true
}

// endForeground writes a foreground run's roll-up and end, through the
// claim's one writer and under the end's guard, each only when the written
// set lacks it; its normal path and its top-level recover both end here
// (0089-MADR B30, BR18, BR29). A run that never opened, its slot wait or its
// open ended, is rolled up as nothing (B2, BR32). It returns the run's
// outcome: o, or failed "internal error" when the writes panicked before
// every entry landed.
func (t *minionTask) endForeground(ctx context.Context, ms *liveSession, o subagent.Outcome, estimated bool) subagent.Outcome {
	a, run := t.a, t.run
	if !t.claimEnd(ctx) {
		return o
	}
	if !t.guardEnd(ctx, subagent.WrittenRollUp|subagent.WrittenEnd, func() {
		if !t.has(subagent.WrittenRollUp) {
			r := a.rollUpOf(run, ms, estimated)
			t.noteSpend(r)
			a.writeRollUpThen(ctx, run.parent, r, string(o.Status), o.ToolCalls, t.mark)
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
	want := subagent.WrittenReport | subagent.WrittenRollUp | subagent.WrittenEnd
	if ms != nil {
		want |= subagent.WrittenOpened
	}
	if !t.guardEnd(ctx, want, func() {
		if ms != nil && !t.has(subagent.WrittenOpened) {
			if a.writeOpened(ctx, run.parent, ms) == nil {
				t.mark(subagent.WrittenOpened)
			}
		}
		if !t.has(subagent.WrittenReport) {
			id := a.appendReport(ctx, run, o, text)
			t.mark(subagent.WrittenReport)
			delivered = true
			a.deliverReport(run, o, text, id)
		}
		if !t.has(subagent.WrittenRollUp) {
			r := a.rollUpOf(run, ms, estimated)
			t.noteSpend(r)
			a.writeRollUpThen(ctx, run.parent, r, string(o.Status), o.ToolCalls, t.mark)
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
	case !a.liveLocked(ms): // its root's holder keeps it until it is closed (0089-MADR BR38)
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
// steps: out of its root's holder, after which its id is unknown (0089-MADR
// BR38, L9), a running turn kept on its root's leftTurns (0076-MADR R365),
// its terminals released (R21), its log closed with the root's shared MCP
// servers kept, and its own minions closed (R335). Its cancel and its
// removal from its root's holder are one section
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
