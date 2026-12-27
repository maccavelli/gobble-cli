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
	"github.com/maccavelli/gobble-cli/session"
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
	// conn is the root's minionConn the run is bound in, whose binding
	// endNode removes before the node's End (0089-MADR BR71).
	conn *minionConn

	// gaveUp says a panic in the end's writes was recovered, after which they
	// are never entered again (0089-MADR BR29); ending says the node has moved
	// into Ending; spent is the run's roll-up's spend, which the owner reports
	// before the node's End (BR47). All are the run goroutine's alone, the one
	// writer of its end (K6, T11).
	gaveUp, ending bool
	spent          subagent.Spend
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
	if t.run.stopped() {
		return subagent.Cancelled
	}
	return subagent.OpenFailed
}

// endNode is the owner's last step: the run's final spend, its own
// roll-up's, reported, its binding removed (BR71, BR80), then its node's End
// on in, which gives its place back, removes it, cancels its context and
// closes its done (0089-MADR BR3, BR34, BR47). The test hook afterMinionSpend
// runs once the tree has taken the spend, before the End; afterNodeEnd right
// after the End, before the rest of the tail (BR89).
func (t *minionTask) endNode(in subagent.Input) {
	spent := t.spent
	if err := t.tree.SetSpent(t.node, spent); err != nil {
		t.a.logger.Error("minion: its spend was refused", slog.String("session", string(t.run.id)), slog.String("error", err.Error()))
	} else if hook := t.a.afterMinionSpend; hook != nil {
		hook(t.run, spent)
	}
	if t.conn != nil {
		t.conn.untrack(t.run.id) // the binding leaves before the End: an ended run takes no update (BR71, R409)
	}
	if err := t.tree.End(t.node, in); err != nil {
		t.a.logger.Error("minion: its node did not end", slog.String("session", string(t.run.id)), slog.String("error", err.Error()))
	}
	if hook := t.a.afterNodeEnd; hook != nil {
		hook(t.run)
	}
	t.a.mu.Lock()
	delete(t.a.abandoned, t.run.id) // an abandoned run is no longer one once it ends (0089-MADR L14)
	t.a.mu.Unlock()
}

// spendOf is roll-up r's spend, as a reload's rolledSpend reads its entry:
// its cost when known; otherwise, its model not priced or a roll-up it sums
// unknown (R377), its known part and one unpriced run (0076-MADR R152;
// 0089-MADR BR47, BR50, A6, BR137).
func spendOf(r rollUp) subagent.Spend {
	e, _ := r.entry()
	return rolledSpend([]session.Entry{e})
}

// ownEntries are a run's entries without the roll-ups of its own minions,
// the usageKindMinion entries of its file (0089-MADR A6, BR4).
func ownEntries(run []session.Entry) []session.Entry {
	own := make([]session.Entry, 0, len(run))
	for _, e := range run {
		if e.Type == session.TypeUsage && e.Kind == usageKindMinion {
			continue
		}
		own = append(own, e)
	}
	return own
}

// ownSpendOf is the spend of the run roll-up r rolls up for the budget: its
// own usage, without the roll-ups of its own minions (ownEntries), each of
// which its own node's End adds, so the budget counts every run once, as a
// reload's rolledSpend does from the root's file; or one unpriced run when
// its model is not priced (0076-MADR R152; 0089-MADR A6, BR4). The roll-up
// itself still sums its children's (R68).
func ownSpendOf(r rollUp) subagent.Spend {
	run, _ := runEntries(r.entries, r.upTo)
	r.entries, r.upTo = ownEntries(run), ""
	return spendOf(r)
}

// noteSpend keeps roll-up r's own spend for the node's end (0089-MADR BR47,
// A6, BR4).
func (t *minionTask) noteSpend(r rollUp) { t.spent = ownSpendOf(r) }

// noteRunningSpend reports minion ms's own spend so far to its run's node, as
// ownSpendOf counts its roll-up now, after each of its model replies: the budget
// counts a running run's spend under Tree.mu, so a start past the budget is
// refused while the run finishes (0076-MADR R152; 0089-MADR A6, H9). Its
// node's End takes the final spend (endNode). A session no run follows is
// left.
func (a *Agent) noteRunningSpend(ms *liveSession) {
	root := rootOf(ms)
	a.mu.Lock()
	c := root.minionConn
	a.mu.Unlock()
	if c == nil || root.runs == nil {
		return
	}
	run := c.runOf(ms.id)
	if run == nil {
		return
	}
	run.mu.Lock()
	n := run.node
	run.mu.Unlock()
	if n == nil {
		return
	}
	if err := root.runs.SetSpent(n, ownSpendOf(a.runRollUp(run.parent, ms, run.job.Spec.Name, false))); err != nil {
		a.logger.Error("minion: its running spend was refused", slog.String("session", string(ms.id)), slog.String("error", err.Error()))
	}
}

// waitSlot is the owner's wait for its node's slot (Tree.WaitSlot): a run
// that waits Queued shows Queued on its parent's call while it waits, and a
// progress that is not Queued once its slot comes, so the call's last
// progress never says Queued of a running run (0076-MADR R474; 0089-MADR A2,
// H12, BR136). A run cancelled while queued sends nothing more: its end
// completes the call.
func (t *minionTask) waitSlot(ctx context.Context) error {
	n, ok := t.tree.Lookup(string(t.run.id))
	queued := ok && n.State == subagent.Queued
	if queued {
		t.run.queuedProgress(true)
	}
	if err := t.tree.WaitSlot(ctx, t.node); err != nil {
		return err
	}
	if queued {
		t.run.queuedProgress(false)
	}
	return nil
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

// joinChildren is B16's join, on every path a run ends, before its end's
// writes and its node's context's cancel: each live child of the run's
// session ms stopped with CauseParentEnded (Tree.Stop closes its signal and
// its subtree's), then cancelled through its binding, then its node's done
// waited for, or its root's abandon, closed when a close's deadline abandons
// a run (0089-MADR B16, E8, MR15 path 15).
func (t *minionTask) joinChildren(ms *liveSession) {
	if ms == nil || t.conn == nil {
		return
	}
	kids := t.conn.childrenOf(ms)
	for _, k := range kids {
		t.tree.Stop(string(k.id), subagent.CauseParentEnded)
	}
	t.conn.cancelStopped()
	abandon := rootOf(t.run.parent).abandon
	for _, k := range kids {
		k.mu.Lock()
		n := k.node
		k.mu.Unlock()
		if n == nil {
			continue
		}
		select {
		case <-n.Done():
		case <-abandon:
			return
		}
	}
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
// amendment). The report's text, text, is made by the caller before the
// writes are entered (reportTextOf, or plainReport on the tail's guard,
// BR127's 2026-12-26 note) and delivered from memory whatever the writes did
// (B19's rule). Then the ticket's Finished and done, once.
func (t *minionTask) endBackground(ctx context.Context, ms *liveSession, o subagent.Outcome, text string, estimated bool) {
	a, run := t.a, t.run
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
	if hook := a.afterInboxFinished; hook != nil {
		hook(run) // BR115: between the ticket's Finished and the run's done
	}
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
// its own, and returns the channel its answer comes on: a turn deaf to its
// cancel holds that goroutine, not the run's, so the run's wait, which reads
// its node's signal, still returns its call (0089-MADR BR17, T5). A refused
// claim's error comes on the channel at once. A panic on the turn goroutine
// is recovered there, after the turn's claim is released, logged there once
// with its stack, so a panic after the run's cancel is logged too, and
// returned as a *turnPanic (BR18).
func (t *minionTask) foregroundTurn(ctx context.Context, ms *liveSession, prompt string) <-chan turnResult {
	res := make(chan turnResult, 1) // the turn never waits for its run
	turn, err := t.a.claimMinionTurn(ctx, ms, prompt)
	if err != nil {
		res <- turnResult{err: err}
		return res
	}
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
	return res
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
