package acpserver

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"runtime/debug"
	"slices"
	"strings"
	"time"

	acp "github.com/maccavelli/acp-go-sdk2"

	"github.com/maccavelli/gobble-cli/acpext"
	"github.com/maccavelli/gobble-cli/agent"
	"github.com/maccavelli/gobble-cli/jsonx"
	"github.com/maccavelli/gobble-cli/llm"
	"github.com/maccavelli/gobble-cli/session"
	"github.com/maccavelli/gobble-cli/subagent"
	"github.com/maccavelli/gobble-cli/tool"
)

// Background minions (0076-MADR R25, Amendment 40): a call that returns at
// once, a run on a goroutine of its own whose end is a report, the parent's
// inbox that carries it to the turn, and what the turn does about it: waits,
// holds, or answers a cancel.

// A background run's entries beside R375's: its report, written as the run
// settles and before its roll-up and end (R414), and the entry that says its
// session opened (R415).
const (
	customMinionReport = "gobble.minion_report"
	customMinionOpened = "gobble.minion_opened"
)

// minionReport is a background run's report entry (R130, R414): the minion,
// its parent, its status, and the report's text as R24 frames it.
type minionReport struct {
	Session string `json:"session"`
	Parent  string `json:"parent"`
	Status  string `json:"status"`
	Text    string `json:"text"`
}

// minionOpened is the entry that says a queued run opened its session (R415).
type minionOpened struct {
	Session string `json:"session"`
	Parent  string `json:"parent"`
}

// interruptedReport is the report of a background run a process ended before
// it reported (R415).
const interruptedReport = "gobble stopped before this minion reported; resume it to restart it."

// reportMark is what the entry that delivers a report carries: the minion's
// session and the report entry's id, so a minion that runs again reports
// again undelivered (R422, R427).
type reportMark struct {
	Session string `json:"session"`
	Report  string `json:"report,omitzero"`
}

// markMember is the member of an entry that holds a reportMark.
type markMember struct {
	MinionReport *reportMark `json:"minionReport"`
}

// markOfEntry is e's report mark, when e is the entry that delivered a
// report.
func reportMarkOf(e session.Entry) (reportMark, bool) {
	if e.Type != session.TypeMessage || len(e.Unknown) == 0 {
		return reportMark{}, false
	}
	var m markMember
	if jsonx.Unmarshal(e.Unknown, &m) != nil || m.MinionReport == nil {
		return reportMark{}, false
	}
	return *m.MinionReport, true
}

// reportRef is a report the session has not delivered: its text, the model
// message the turn will read, and where it is in the file.
type reportRef struct {
	text, session, entry string
}

// minionLines are the lines of the minions list a compaction keeps (R28): one
// per minion s spawned on its path, with its agent, description and state, the
// status of its end or, with none, queued, running or interrupted as the
// root's holder tracks it.
func (a *Agent) minionLines(s *liveSession) []string {
	path := s.tree.Path()
	root := s
	if s.minion != nil {
		root = s.minion.root
	}
	ends := map[string]string{}
	for _, e := range path {
		if e.Type == session.TypeCustom && e.CustomType == customMinionEnd {
			var end minionEnd
			if jsonx.Unmarshal(e.Data, &end) == nil {
				ends[end.Session] = end.Status
			}
		}
	}
	var out []string
	for _, e := range path {
		var sp minionSpawn
		if e.Type != session.TypeCustom || e.CustomType != customMinion || jsonx.Unmarshal(e.Data, &sp) != nil || sp.Session == "" || sp.Parent != string(s.id) {
			continue
		}
		state, ended := ends[sp.Session]
		if ended {
			state = a.stateOf(root, sp.Session, state) // R447
		} else {
			switch run := a.trackedRun(root, sp.Session); {
			case run == nil:
				state = statusInterrupted
			case run.opened() == nil:
				state = "queued"
			case a.runStopping(root, run): // its node Stopping, its end not yet written (0089-MADR E6, BR61g)
				state = statusStopping
			default:
				state = "running"
			}
		}
		out = append(out, fmt.Sprintf("- %s (%s): %s [%s]", sp.Session, sp.Agent, sp.Description, state))
	}
	return out
}

// userEntry says e is a user's message a fork may name: a message entry of the
// user's, which is not the entry that delivered a minion's report (R427).
func userEntry(e session.Entry) bool {
	if e.Type != session.TypeMessage || e.Message == nil || e.Message.Role != session.RoleUser {
		return false
	}
	_, report := reportMarkOf(e)
	return !report
}

// reportMessage is a report as the model reads it: a user-role message
// holding R24's text (R27).
func reportMessage(text string) llm.Message {
	return llm.Message{Role: llm.RoleUser, Content: []llm.Content{{Type: llm.ContentText, Text: text}}}
}

// noteReport records that the report with text, of minion id, is entry in
// parent's file (entry is empty when its append failed), so the entry that
// delivers it carries its mark and no client sees it echoed (R145, R422).
func (a *Agent) noteReport(parent *liveSession, text, id, entry string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	parent.reports = append(parent.reports, reportRef{text: text, session: id, entry: entry})
}

// takeRef is the first undelivered report whose text is text, removed.
func (a *Agent) takeRef(s *liveSession, text string) (reportRef, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	for i, r := range s.reports {
		if r.text == text {
			s.reports = append(s.reports[:i:i], s.reports[i+1:]...)
			return r, true
		}
	}
	return reportRef{}, false
}

// seedReports makes the undelivered reports of s's own minions in entries
// pending in its inbox: a load's one source (R428). A report another session
// wrote, as a fork's copy of its original's is, is history (R399), and one
// an entry's mark names is delivered (R422).
func (a *Agent) seedReports(s *liveSession, entries []session.Entry) {
	delivered := map[string]bool{}
	for _, e := range entries {
		if m, ok := reportMarkOf(e); ok && m.Report != "" {
			delivered[m.Report] = true
		}
	}
	var seed []llm.Message
	for _, e := range entries {
		if e.Type != session.TypeCustom || e.CustomType != customMinionReport || delivered[e.ID] {
			continue
		}
		var r minionReport
		if jsonx.Unmarshal(e.Data, &r) != nil || r.Parent != string(s.id) {
			continue
		}
		a.noteReport(s, r.Text, r.Session, e.ID)
		seed = append(seed, reportMessage(r.Text))
	}
	s.inbox.Push(seed...)
}

// inboxOf is s's inbox.
func (a *Agent) inboxOf(s *liveSession) *subagent.Inbox { return s.inbox }

// backgroundOf is the Background of s's turn: its inbox, when the session can
// start minions or has background work or reports pending; none otherwise, so
// a session that starts no minion, and a depth-2 minion, polls and waits for
// nothing (R395).
func (a *Agent) backgroundOf(s *liveSession) agent.Background {
	canStart := s.minion == nil && s.subagents.Enabled && a.offerMinions ||
		s.minion != nil && s.minion.depth == 1 && a.limits.MaxDepth == 2
	if canStart || s.inbox.Outstanding() > 0 || s.inbox.Pending() > 0 {
		return turnBackground{Inbox: s.inbox}
	}
	return nil
}

// turnBackground is a turn's Background: s's inbox, whose Outstanding counts
// only the runs whose node is not Stopping, so a new turn's end-of-turn wait
// (T1) does not wait on runs an earlier cancel stopped; their reports arrive
// later as background results (0089-MADR T13, MR4).
type turnBackground struct {
	*subagent.Inbox
}

// Outstanding is the inbox's runs going: started, not finished and not
// Stopping, in the inbox's one read under its own lock (Inbox.Going), not two
// reads of two sources (0089-MADR BR115).
func (b turnBackground) Outstanding() int {
	return b.Going()
}

// stoppingRuns are s's background runs whose node is Stopping (T13).
func (a *Agent) stoppingRuns(s *liveSession) []*minionRun {
	return slices.DeleteFunc(a.runsOf(s), func(r *minionRun) bool { return !a.runIsStopping(s, r) })
}

// runIsStopping says run's node, in its root's tree, is Stopping.
func (a *Agent) runIsStopping(s *liveSession, run *minionRun) bool {
	n, ok := rootOf(s).runs.Lookup(string(run.id))
	return ok && n.Stopping
}

// rootOf is s's root: s itself, or its minion's root.
func rootOf(s *liveSession) *liveSession {
	if s.minion != nil {
		return s.minion.root
	}
	return s
}

// outOf is the updates of s's running turn, nil with none.
func (a *Agent) outOf(s *liveSession) *updates {
	a.mu.Lock()
	defer a.mu.Unlock()
	return s.out
}

// writeSpawnAt appends parent's spawn entry for job's minion id, written when
// the id is chosen, before the minion has a slot (R415).
func (a *Agent) writeSpawnAt(ctx context.Context, parent *liveSession, job subagent.Job, id acp.SessionId) error {
	e, err := customEntry(customMinion, minionSpawn{Call: job.ParentCall, Parent: string(parent.id), Session: string(id), Agent: job.Spec.Name,
		Description: job.Request.Description, Provider: cmp.Or(job.Model.Ref.Provider, a.models().Provider), Model: job.Model.Ref.Model,
		Background: job.Background})
	if err != nil {
		return err
	}
	return parent.append(context.WithoutCancel(ctx), a.now(), e)
}

// outcomeOf is the end of a run that stopped before its minion's turn did:
// a stop's status read from its signal's cause, interrupted for a close's
// and cancelled for a cancel's (0089-MADR L2, DF3, B12, B13), anything else
// failed with err.
func (r *minionRun) outcomeOf(err error) subagent.Outcome {
	stop := r.stopStatus()
	r.mu.Lock()
	defer r.mu.Unlock()
	o := subagent.Outcome{Session: string(r.id), ToolCalls: r.calls, Touched: append([]string(nil), r.touched...)}
	if stop != "" {
		o.Status = stop
		return o
	}
	o.Status, o.Err = statusFailed, err
	return o
}

// runBackground is a background run's goroutine, its node's one owner: its
// slot, its session, its turn, run inline, then its Ending, which every path
// out of it makes (R425): the node's move into Ending, which freezes its
// signal; its children stopped and joined (0089-MADR B16, E8); its outcome,
// a stop's read from its signal's cause (B12, B13, BR90); its end written by
// its own goroutine, the one writer (K6, T11); its own close (L16, L23); the
// test hook afterEndWritten (BR55); and the node's End, its untrack just
// before it (BR71, BR80), the test hook afterNodeEnd just after (BR89); its
// terminals are released after the End. A run stopped before it opens ends
// without opening (L11, B28). A panic on it, its turn's included, is
// recovered at its top: the run ends failed "internal error", its children
// joined first, and its end writes only the entries the written set lacks
// (B14, B30, BR14, BR18). A panic in that tail itself is recovered by its
// second guard, recoverTail (BR127).
func (t *minionTask) runBackground(ctx context.Context, stop context.CancelFunc, c *minionConn) {
	a, run := t.a, t.run
	parent, job := run.parent, run.job
	quiet := context.WithoutCancel(ctx)
	var (
		ms      *liveSession
		own     *liveSession // the session its own close closes, opened even when its opened mark failed (BR61d (1))
		o       = subagent.Outcome{Session: string(run.id), Status: statusFailed, Err: errors.New("the minion's run ended before it reported")}
		outcome func() subagent.Outcome // the outcome, read once the node is in Ending
		in      = subagent.Panicked     // the input of its move into Ending, set on each path out
	)
	defer stop()
	defer c.releaseTerminals(quiet, run.id) // after the node's End, whose untrack came first (BR71)
	// The node's End, the untrack just before it (BR45, BR71, BR80).
	defer func() { t.endNode(subagent.EndWritten) }()
	defer func() {
		endEntered := false
		defer t.recoverTail(quiet, ms, own, &endEntered) // BR127: a panic in this tail, past the recover below
		if v := recover(); v != nil {
			o, outcome, in = t.panicked(v, debug.Stack()), nil, subagent.Panicked
		}
		t.toEnding(in)
		t.joinChildren(own) // B16: before any end write and the node's context's cancel
		if outcome != nil {
			o = outcome()
		}
		// The job's report text may panic: it is made before the end's writes
		// are entered, so the guard then ends the run through them (BR127's
		// 2026-12-26 note).
		text := reportTextOf(run, o)
		endEntered = true
		t.endBackground(quiet, ms, o, text, false)
		a.ownClose(own)
		if hook := a.afterEndWritten; hook != nil {
			hook(run)
		}
	}()
	if run.stopped() { // stopped while admitted or queued, before its slot's wait (B28)
		outcome, in = func() subagent.Outcome { return run.outcomeOf(context.Cause(ctx)) }, subagent.Cancelled
		return
	}
	if err := t.tree.WaitSlot(ctx, t.node); err != nil {
		outcome, in = func() subagent.Outcome { return run.outcomeOf(err) }, subagent.Cancelled // a queued minion stopped: it never starts (R402, B2)
		return
	}
	if run.stopped() { // stopped before its open, a close's stop among them: it never opens (L11)
		outcome, in = func() subagent.Outcome { return run.outcomeOf(context.Cause(ctx)) }, subagent.Cancelled
		return
	}
	ms, err := a.openMinion(ctx, parent, job, run.id)
	own = ms
	if err == nil {
		if hook := a.afterOpen; hook != nil {
			hook(run.id)
		}
		err = a.writeOpened(ctx, parent, ms)
		if err == nil {
			t.mark(subagent.WrittenOpened)
		} else {
			ms = nil // its own close at its Ending closes it (0089-MADR BR21, BR61d (1))
		}
	}
	if err != nil {
		in = t.openInput()
		outcome = func() subagent.Outcome { return run.outcomeOf(err) } // R424
		return
	}
	t.move(subagent.Opened)
	run.bind(a, ms) // sealed as it binds when a close abandoned it while opening (BR77)
	// Its turn, claimed through the one entry point and run inline here
	// (0089-MADR BR17); a refused claim runs nothing. No bound of its own:
	// it ends when its turn does, its status by its signal's cause (B12,
	// B13); a context's end decides nothing (MR1, BR90).
	var resp acp.PromptResponse
	turn, err := a.claimMinionTurn(ctx, ms, job.Request.Prompt)
	if err == nil {
		resp, err = turn()
	}
	if hook := a.afterMinionTurn; hook != nil {
		hook(run)
	}
	in = subagent.TurnReturned
	if run.stopped() {
		in = subagent.Cancelled
	}
	outcome = func() subagent.Outcome {
		run.settle(resp, err)
		return run.Outcome()
	}
}

// recoverTail is a background run's second guard, deferred first in its
// deferred tail (0089-MADR BR127): a panic in the tail after its top-level
// recover (its join, the outcome's read, the job's report text, the report's
// delivery, its ticket's Finished, its own close, a test hook) is recovered
// here, once, and logged once with its stack, so the process lives (B14).
// When the end's writes had not been entered, the job's report text built
// last before them, the run ends failed "internal error" through them, which
// write only what its written set lacks (B30), its report the plain one,
// since the job's text may be what panicked (BR127's 2026-12-26 note); once
// entered, they stand as written, never a second entry, and the run's ticket
// is finished and its done closed, each once. Then its own close, once.
// endNode, the terminal release and the run's stop, deferred before the
// tail, still run.
func (t *minionTask) recoverTail(ctx context.Context, ms, own *liveSession, endEntered *bool) {
	v := recover()
	if v == nil {
		return
	}
	a, run := t.a, t.run
	if !*endEntered {
		t.toEnding(subagent.Panicked)
		o := t.panicked(v, debug.Stack())
		t.endBackground(ctx, ms, o, plainReport(run, o), false)
	} else {
		a.logger.ErrorContext(ctx, "minion: a panic in its run's tail after its end's writes was recovered; its end stands as written",
			t.panicAttrs(v, debug.Stack())...)
		run.inbox.Finished(run.ticket, reportMessage(plainReport(run, run.Outcome()))) // a spent ticket is ignored
		run.finish()
	}
	a.ownClose(own)
}

// writeOpened appends the entry that says minion ms opened (R415).
func (a *Agent) writeOpened(ctx context.Context, parent, ms *liveSession) error {
	e, err := customEntry(customMinionOpened, minionOpened{Session: string(ms.id), Parent: string(parent.id)})
	if err != nil {
		return err
	}
	return parent.append(context.WithoutCancel(ctx), a.now(), e)
}

// finish closes the run's done channel, once.
func (r *minionRun) finish() { r.finishOnce.Do(func() { close(r.done) }) }

// opened says the run's minion session has opened.
func (r *minionRun) opened() *liveSession {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.session
}

// abandon is a close's mark that its deadline abandoned the run: its bound
// session sealed now, or, not yet bound, as the run binds it (0089-MADR L3,
// RS5, BR77).
func (r *minionRun) abandon() {
	r.mu.Lock()
	r.abandoned = true
	ms := r.session
	r.mu.Unlock()
	if ms != nil {
		ms.sealed.Store(true)
	}
}

// bind binds the run's opened session ms, the test hook beforeBind first; a
// run a close abandoned before its binding seals ms in the same section of
// its lock (0089-MADR BR77).
func (r *minionRun) bind(a *Agent, ms *liveSession) {
	if hook := a.beforeBind; hook != nil {
		hook(r.id)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.session = ms
	if r.abandoned {
		ms.sealed.Store(true)
	}
}

// reportTextOf is the text of o's report of run.
func reportTextOf(run *minionRun, o subagent.Outcome) string {
	if run.job.Report != nil {
		return run.job.Report(o)
	}
	return plainReport(run, o)
}

// plainReport is o's report of run without its job's own text: its session
// and status alone, which a tail's guard gives when the job's text may be
// what panicked (0089-MADR BR127).
func plainReport(run *minionRun, o subagent.Outcome) string {
	return fmt.Sprintf("<minion_report session=%q status=%q>\n</minion_report>", run.id, o.Status)
}

// appendReport writes run's report, text, to the parent's file and returns
// its entry's id; a failed append is logged, and the report is delivered
// from memory all the same (R423).
func (a *Agent) appendReport(ctx context.Context, run *minionRun, o subagent.Outcome, text string) string {
	parent := run.parent
	id, err := a.writeReport(ctx, parent, minionReport{Session: string(run.id), Parent: string(parent.id), Status: string(o.Status), Text: text})
	if err != nil {
		a.logger.WarnContext(ctx, "minion: its report was not written; it is delivered from memory",
			slog.String("session", string(run.id)), slog.String("parent", string(parent.id)), slog.String("error", err.Error()))
	}
	return id
}

// deliverReport makes run's report, text, known to the turn as undelivered,
// its entry id when it was written, and completes the parent's open call with
// it (R91).
func (a *Agent) deliverReport(run *minionRun, o subagent.Outcome, text, id string) {
	a.noteReport(run.parent, text, string(run.id), id)
	run.completeCall(o, text, run.job.Request.Description)
}

// rollUpOf is run's roll-up: the opened session's usage, or a roll-up of
// nothing for a run that never opened (R375).
func (a *Agent) rollUpOf(run *minionRun, ms *liveSession, estimated bool) rollUp {
	parent, job := run.parent, run.job
	if ms != nil {
		return a.runRollUp(parent, ms, job.Spec.Name, estimated)
	}
	prov := cmp.Or(job.Model.Ref.Provider, a.models().Provider)
	return rollUp{id: string(run.id), agent: job.Spec.Name, provider: prov, model: job.Model.Ref.Model,
		priced: a.modelOf(parent, prov, job.Model.Ref.Model).Priced}
}

// writeReport appends a report entry to parent's file and returns its id
// (R414).
func (a *Agent) writeReport(ctx context.Context, parent *liveSession, r minionReport) (string, error) {
	e, err := customEntry(customMinionReport, r)
	if err != nil {
		return "", err
	}
	got, err := parent.appendEntry(ctx, a.now(), e)
	if err != nil {
		return "", err
	}
	return got.ID, nil
}

// completeCall completes the parent's open minion call with the report (R91):
// the call's result is the report, titled by the description, as a foreground
// call's is.
func (r *minionRun) completeCall(o subagent.Outcome, text, description string) {
	if r.out == nil {
		return
	}
	res := tool.TextResult(text)
	res.Title = description
	first, _, _ := strings.Cut(text, "\n")
	res.Summary = cutBytes(first, maxSummary)
	res.IsError = o.Status == statusFailed
	for _, p := range o.Touched {
		res.Locations = append(res.Locations, tool.Location{Path: p})
	}
	r.out.completeHeld(r.callID, res)
}

// askRoot asks conn the question req, which session s itself asks (not a
// minion). A root with a minionConn takes its gate, as its minions'
// questions do, first come first served; interim, until the schema-driven live
// prompt queue's record supersedes this (0076-MADR R420, Q182; 0089-MADR
// BR61a).
func (a *Agent) askRoot(ctx context.Context, s *liveSession, conn clientConn, req acp.RequestPermissionRequest) (acp.RequestPermissionResponse, error) {
	if s.minion == nil {
		a.mu.Lock()
		c := s.minionConn
		a.mu.Unlock()
		if c != nil {
			if !c.gate.acquire(ctx) {
				return acp.RequestPermissionResponse{}, context.Cause(ctx)
			}
			defer c.gate.release()
		}
	}
	return conn.RequestPermission(ctx, req)
}

// runsOf are the background runs s started that have not ended, queued ones
// included (R429): those bound in its root's minionConn whose node its root's
// tree holds (0089-MADR BR33, BR61a).
func (a *Agent) runsOf(s *liveSession) []*minionRun {
	root := s
	if s.minion != nil {
		root = s.minion.root
	}
	a.mu.Lock()
	c := root.minionConn
	a.mu.Unlock()
	if c == nil {
		return nil
	}
	return c.runsOf(s, root.runs)
}

// trackedRun is minion id's run, when its root's tree holds its node and its
// root's minionConn binds the node to a run: queued or running (R429). The
// tree decides whether the id is live: an id it does not hold has no run,
// whatever the binding holds, and a node with no binding, a stand-in, is no
// run (0089-MADR BR33, BR43, BR61a).
func (a *Agent) trackedRun(root *liveSession, id string) *minionRun {
	a.mu.Lock()
	c := root.minionConn
	a.mu.Unlock()
	if c == nil {
		return nil
	}
	if _, ok := root.runs.Lookup(id); !ok {
		return nil
	}
	return c.runOf(acp.SessionId(id))
}

// settleTurn is the end of a turn that started minions (0089-MADR T1, T3,
// T4, T13, MR14). Its one interrupt is the turn's stop signal (turnSignal): a
// context's end decides nothing. A turn that answered cancelled, its context
// ended, waits for that signal, which every path that ends the context closes;
// then a cancel cause drains, waiting for the turn's runs' done within
// closeWait, ended at once by inputEnded (T4, L22), and a close cause returns
// at once. Any other answer is held while runs not Stopping go, when the turn
// ended by error, max_turn_requests, refusal or the guard's halt (R98, R418),
// until they end or the signal closes; a closed signal answers `cancelled`
// with the held outcome (R147), after the same drain for a cancel cause. A
// run Stopping holds nothing (T13). Its updates are sealed with the response
// (ACP-22).
func (a *Agent) settleTurn(ctx context.Context, s *liveSession, out *updates, resp acp.PromptResponse, err error) (acp.PromptResponse, error) {
	defer out.seal()
	runs := a.runsOf(s)
	if len(runs) == 0 {
		return resp, err
	}
	sig := a.turnSignal(s)
	if cancelled := err == nil && resp.StopReason == acp.StopReasonCancelled; cancelled {
		if sig != nil {
			<-sig.Stopped()
			if cancelCause(sig.Cause()) {
				a.drainRuns(runs)
			}
		}
		return resp, err
	}
	if len(runs) == len(a.stoppingRuns(s)) {
		return resp, err
	}
	sigCtx, release := signalContext(ctx, sig)
	drained := a.holdTurn(sigCtx, s, sig)
	release()
	if drained {
		return resp, err
	}
	// The signal closed during the hold: the response is cancelled, holding
	// what the turn had ended with, once a cancel's runs have drained.
	if cancelCause(sig.Cause()) {
		a.drainRuns(a.runsOf(s))
	}
	held := acpext.HeldOutcome{}
	if err != nil {
		held.Error = errorOf(err)
	} else {
		held.StopReason = string(resp.StopReason)
	}
	resp, rerr := withTurnMeta(s, acp.PromptResponse{StopReason: acp.StopReasonCancelled}, true, llm.OutputLimit{})
	if rerr != nil {
		return acp.PromptResponse{}, rerr
	}
	g, _ := jsonx.Member[map[string]any](resp.Meta, gobble)
	g = maps.Clone(g)
	if g == nil {
		g = map[string]any{}
	}
	g[metaHeld] = held
	meta, merr := jsonx.SetMember(maps.Clone(resp.Meta), gobble, g)
	if merr != nil {
		return acp.PromptResponse{}, acp.NewInternalError(errData(acpext.ErrorData{Reason: merr.Error()}))
	}
	resp.Meta = meta
	return resp, nil
}

// holdTurn is settleTurn's hold (0089-MADR T3, T13, BR101): it waits on the
// inbox, under ctx, until turnBackground's count, the runs going (started,
// not finished, not Stopping: Inbox.Going, BR115), is 0, and says so, or
// until ctx ends, and says not. A stop that makes a run Stopping wakes the
// inbox with the run's ticket marked (BR107), so the count is read again.
// The signal is read before the count: a stop closes it before it makes its
// runs Stopping, so a closed signal is never taken for a drain. The reports
// its waits take are put back for the next prompt (R98).
func (a *Agent) holdTurn(ctx context.Context, s *liveSession, sig *subagent.StopSignal) bool {
	bg := turnBackground{Inbox: s.inbox}
	var taken []llm.Message
	defer func() { s.inbox.Restore(taken) }()
	for {
		if ctx.Err() != nil || sig != nil && chanClosed(sig.Stopped()) {
			return false
		}
		if bg.Outstanding() == 0 {
			return true
		}
		taken = append(taken, s.inbox.Wait(ctx)...)
	}
}

// metaHeld is _meta.gobble's member for a held response cancelled (R147).
const metaHeld = "heldOutcome"

// turnSignal is the stop signal of s's running turn: a root's, begun by
// claimTurn (Tree.BeginTurn); a minion's, its run's node's; nil for a
// minion's direct turn with no run (0089-MADR MR14, T4, T5).
func (a *Agent) turnSignal(s *liveSession) *subagent.StopSignal {
	if s.minion == nil {
		a.mu.Lock()
		defer a.mu.Unlock()
		return s.turnBegun
	}
	if run := a.trackedRun(rootOf(s), string(s.id)); run != nil {
		return run.signal()
	}
	return nil
}

// cancelCause says c is a cancel's cause, whose waits drain (CauseUser,
// CauseTurn, CauseHalt, CauseParentEnded), not a close's (CauseClose,
// CauseExit), whose waits return at once (0089-MADR "The stop signal").
func cancelCause(c subagent.Cause) bool {
	return c != subagent.CauseNone && c != subagent.CauseClose && c != subagent.CauseExit
}

// drainRuns is a cancelled turn's drain: it waits for each run's done within
// one closeWait, and ends at once when the connection's input ends (0089-MADR
// T4, L22). It is bounded, and reads no context.
func (a *Agent) drainRuns(runs []*minionRun) {
	dl := newDeadline(closeWait)
	defer dl.stop()
	for _, r := range runs {
		select {
		case <-r.done:
		case <-dl.c:
			return
		case <-a.inputEnded:
			return
		}
	}
}

// signalContext is a context cancelled when sig closes, for the inbox's
// waits, which take a context; release ends its goroutine and returns once it
// has. A nil sig's is never cancelled. It keeps parent's values and never
// ends with parent: a context's end decides nothing (T1, MR1).
func signalContext(parent context.Context, sig *subagent.StopSignal) (ctx context.Context, release func()) {
	ctx, cancel := context.WithCancel(context.WithoutCancel(parent))
	if sig == nil {
		return ctx, cancel
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		select {
		case <-sig.Stopped():
			cancel()
		case <-ctx.Done():
		}
	}()
	return ctx, func() { cancel(); <-done }
}

// errorOf is err as the error data a client reads: its request error's own
// data when it has one.
func errorOf(err error) *acpext.ErrorData {
	if re, ok := errors.AsType[*acp.RequestError](err); ok && re.Data != nil {
		var d acpext.ErrorData
		if b, merr := jsonx.Marshal(re.Data); merr == nil && jsonx.Unmarshal(b, &d) == nil && (d.Error != "" || d.Reason != "") {
			return &d
		}
	}
	return &acpext.ErrorData{Error: err.Error()}
}

// deadline is a close's one closeWait: c closes when it runs out. The root's
// turn's wait and the waits for its minions share it, with no second
// wait racing an equal one (R421).
type deadline struct {
	c  chan struct{}
	t  *time.Timer
	at time.Time // when c closes: a log's bounded close waits until then (0089-MADR BR62)
}

func newDeadline(d time.Duration) *deadline {
	dl := &deadline{c: make(chan struct{}), at: time.Now().Add(d)}
	dl.t = time.AfterFunc(d, func() { close(dl.c) })
	return dl
}

func (d *deadline) stop() { d.t.Stop() }

// awaitBy waits for each of dones to close, until at; one at or before now
// waits for none (0089-MADR BR114: a close waits for its releases only until
// its own deadline).
func awaitBy(dones []<-chan struct{}, at time.Time) {
	if len(dones) == 0 {
		return
	}
	t := time.NewTimer(time.Until(at))
	defer t.Stop()
	for _, done := range dones {
		select {
		case <-done:
		case <-t.C:
			return
		}
	}
}

// eitherDeadline is dl whose channel also closes when end does: a close's
// wait that the connection's input's end ends (0089-MADR L22). release ends
// its goroutine and returns once it has; it does not stop dl.
func eitherDeadline(dl *deadline, end <-chan struct{}) (wait *deadline, release func()) {
	c := make(chan struct{})
	quit := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		select {
		case <-dl.c:
			close(c)
		case <-end:
			close(c)
		case <-quit:
		}
	}()
	return &deadline{c: c, t: dl.t, at: dl.at}, func() { close(quit); <-done }
}

// chanClosed says ch is closed.
func chanClosed(ch <-chan struct{}) bool {
	select {
	case <-ch:
		return true
	default:
		return false
	}
}
