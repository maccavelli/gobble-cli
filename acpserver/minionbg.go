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
	"sync"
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
		return s.inbox
	}
	return nil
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

// startBackground is Start for a background job (R25): the id is chosen, the
// run admitted into its root's tree and its spawn entry written under the
// guard at once (R415; 0089-MADR A rows), a call over the level's limit
// refused before anything is written (R140, A3); then the ticket taken
// (R425), and the run's goroutine waits for its slot, opens the session and
// prompts it (R124). The run's context is the parent's turn's, so it ends
// with that turn's cancel or release and never with its call (R408).
func (r *minionRunner) startBackground(ctx context.Context, job subagent.Job, progress func(tool.Progress)) (subagent.Run, error) {
	a, parent := r.a, r.parent
	id := acp.SessionId(a.newID())
	if progress == nil {
		progress = func(tool.Progress) {}
	}
	promptCtx, stopPrompt := context.WithCancel(ctx)
	run := &minionRun{id: id, label: job.Spec.Name, progress: progress, done: make(chan struct{}), changing: map[acp.ToolCallId][]string{},
		background: true, ctx: promptCtx, parent: parent, job: job, inbox: a.inboxOf(parent), kept: make(chan struct{})}
	l, t, err := r.admit(ctx, job, run, stopPrompt)
	if err != nil {
		stopPrompt()
		return nil, err // no ticket is taken, and the call fails (R375, A9)
	}
	// admit took the ticket and held the call, with the spawn mark (BR54).
	a.watchTurn(ctx, parent) // R464: the turn's cancel starts the runs' one closeWait
	go t.runBackground(promptCtx, stopPrompt, l)
	return run, nil
}

// outcomeOf is the end of a run that stopped before its minion's turn did: a
// cancel is cancelled, anything else failed with err.
func (r *minionRun) outcomeOf(err error) subagent.Outcome {
	r.mu.Lock()
	defer r.mu.Unlock()
	o := subagent.Outcome{Session: string(r.id), ToolCalls: r.calls, Touched: append([]string(nil), r.touched...)}
	if r.cancelled || r.ctx.Err() != nil {
		o.Status = statusCancelled
		return o
	}
	o.Status, o.Err = statusFailed, err
	return o
}

// runBackground is a background run's goroutine, its node's one owner: its
// slot, its session, its turn, run inline, then its Ending, which every path
// out of it makes (R425): the node's move into Ending, its end written
// through the claim, and the node's End where its untrack runs, after the
// test hook afterRunEnd, so in R447's window its node is still found, its
// end written (0089-MADR BR45). A panic on it, its turn's included, is
// recovered at its top: the run ends failed "internal error", and its end
// writes only the entries the written set lacks, through the claim
// (0089-MADR B14, B30, BR14, BR18).
func (t *minionTask) runBackground(ctx context.Context, stop context.CancelFunc, l *minionLink) {
	a, run := t.a, t.run
	parent, job := run.parent, run.job
	quiet := context.WithoutCancel(ctx)
	var (
		ms        *liveSession
		o         = subagent.Outcome{Session: string(run.id), Status: statusFailed, Err: errors.New("the minion's run ended before it reported")}
		estimated bool
		in        = subagent.Panicked // the input of its move into Ending, set on each path out
	)
	defer stop()
	defer l.client.untrack(quiet, run.id)
	// The node's End where the untrack runs, after afterRunEnd (BR45).
	defer func() { t.endNode(subagent.EndWritten) }()
	// After the end, before the node's End and the untrack (R447's test hook,
	// nil outside tests).
	defer func() {
		if a.afterRunEnd != nil {
			a.afterRunEnd(run)
		}
	}()
	defer func() {
		if v := recover(); v != nil {
			o, estimated, in = t.panicked(v, debug.Stack()), false, subagent.Panicked
		}
		t.toEnding(in)
		t.endBackground(quiet, ms, o, estimated)
	}()
	if err := t.tree.WaitSlot(ctx, t.node); err != nil {
		o, in = run.outcomeOf(err), subagent.Cancelled // a queued minion's turn was cancelled: it never starts (R402, B2)
		return
	}
	ms, err := a.openMinion(ctx, parent, job, run.id)
	if err == nil {
		err = a.writeOpened(ctx, parent, ms)
		if err == nil {
			t.mark(subagent.WrittenOpened)
		} else {
			err = errors.Join(err, a.closeMinion(quiet, ms)) // 0089-MADR BR21
			ms = nil
		}
	}
	if err != nil {
		o, in = run.outcomeOf(err), t.openInput() // R424
		return
	}
	t.move(subagent.Opened)
	run.mu.Lock()
	run.session = ms
	run.mu.Unlock()
	claims := a.claimsOf(ms)
	// Its turn, claimed through the one entry point and run inline here
	// (0089-MADR BR17); a refused claim runs nothing.
	var resp acp.PromptResponse
	turn, err := a.claimMinionTurn(ctx, ms, job.Request.Prompt)
	if err == nil {
		resp, err = turn()
	}
	if ctx.Err() != nil {
		run.mu.Lock()
		run.cancelled = true // the parent's turn ended it
		run.mu.Unlock()
	}
	run.settle(resp, err)
	// No bound of its own: the claimant of its end, its parent's cancelled
	// response or a close, bounds it by closeWait (R416, R419).
	released := a.waitTurn(ms, claims, 0)
	o, estimated = run.Outcome(), !released
	in = subagent.TurnReturned
	if run.isCancelled() {
		in = subagent.Cancelled
	}
}

// writeOpened appends the entry that says minion ms opened (R415).
func (a *Agent) writeOpened(ctx context.Context, parent, ms *liveSession) error {
	e, err := customEntry(customMinionOpened, minionOpened{Session: string(ms.id), Parent: string(parent.id)})
	if err != nil {
		return err
	}
	return parent.append(context.WithoutCancel(ctx), a.now(), e)
}

// claim takes the right to write the run's end: it is true once, for the
// first of the run's goroutine and an expiry's claimant (R416).
func (r *minionRun) claim() bool { return r.claimed.CompareAndSwap(false, true) }

// finish closes the run's done channel, once.
func (r *minionRun) finish() { r.finishOnce.Do(func() { close(r.done) }) }

// opened says the run's minion session has opened.
func (r *minionRun) opened() *liveSession {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.session
}

// expireRun ends a run still going when its parent's cancelled turn has waited
// closeWait for it: its own tracked runs that have not ended first, deepest
// first, then its claim, report, roll-up so far, estimated, and end
// `interrupted` (R419, R464).
func (a *Agent) expireRun(ctx context.Context, run *minionRun) {
	if ms := run.opened(); ms != nil {
		for _, k := range a.runsOf(ms) {
			a.expireRun(ctx, k)
		}
	}
	a.claimRun(ctx, run, "it did not end in time after its parent's turn was cancelled")
}

// claimRun is a claimant's end of run other than its goroutine's, an expiry's or
// a close's: it takes the claim (false when another writer has it, which the
// caller waits for), marks the run, so that it shows `stopping` while its turn
// runs (R447), and writes its end `interrupted` with its roll-up so far,
// estimated, and for a background run its report (R137, R416, R419). It keeps
// that roll-up's spend on the run, which the run's goroutine reports at its
// node's end (0089-MADR BR50). A foreground run's goroutine closes its call
// itself (R465). The run keeps its place: it returns at its node's End, after
// its turn's real end (0089-MADR BR34, B20). A run whose spawn entry was never
// written, its start failed or not yet done, is no run of its parent's file:
// nothing is claimed or written, and nothing waits for it (0089-MADR BR53,
// A9).
func (a *Agent) claimRun(ctx context.Context, run *minionRun, why string) bool {
	if !run.spawnWritten() {
		return true
	}
	if !run.claim() {
		return false
	}
	run.mark()
	run.mu.Lock()
	o := subagent.Outcome{Session: string(run.id), Status: statusInterrupted, ToolCalls: run.calls, Touched: append([]string(nil), run.touched...)}
	run.mu.Unlock()
	a.logger.WarnContext(ctx, "minion: a claimant ended it before its turn did; ended interrupted", slog.String("why", why),
		slog.String("session", string(run.id)), slog.String("parent", string(run.parent.id)), slog.Duration("waited", closeWait))
	if !run.background {
		run.keepSpend(spendOf(a.rollRun(ctx, run, run.opened(), o, true)))
		return true
	}
	a.settleRun(ctx, run, run.opened(), o, true)
	return true
}

// settleRun writes a background run's end, for the claimant: its report first
// (R414), the call's completion (R91), the roll-up and end (R375), whose spend
// it keeps on the run (0089-MADR BR50), and then the ticket's Finished, once
// (R425): claimRun saw the run's spawn mark, set with its ticket, so the
// ticket is the run's own (BR54).
func (a *Agent) settleRun(ctx context.Context, run *minionRun, ms *liveSession, o subagent.Outcome, estimated bool) {
	text := a.reportRun(ctx, run, o)
	run.keepSpend(spendOf(a.rollRun(ctx, run, ms, o, estimated)))
	run.mu.Lock()
	run.outcome = o // valid once Done is closed
	run.mu.Unlock()
	run.inbox.Finished(run.ticket, reportMessage(text))
	run.finish() // Done closes with nothing outstanding for the run
}

// reportRun writes o's report to the parent's file, makes it known to the
// turn as undelivered, and completes the parent's open call with it; it
// returns the report's text. A report whose append fails is logged and still
// delivered, from memory; after a restart the run reads as R415 says (R423).
func (a *Agent) reportRun(ctx context.Context, run *minionRun, o subagent.Outcome) string {
	text := reportTextOf(run, o)
	a.deliverReport(run, o, text, a.appendReport(ctx, run, o, text))
	return text
}

// reportTextOf is the text of o's report of run.
func reportTextOf(run *minionRun, o subagent.Outcome) string {
	if run.job.Report != nil {
		return run.job.Report(o)
	}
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

// rollRun writes the run's roll-up and end to the parent's file (R375), and
// returns the roll-up.
func (a *Agent) rollRun(ctx context.Context, run *minionRun, ms *liveSession, o subagent.Outcome, estimated bool) rollUp {
	r := a.rollUpOf(run, ms, estimated)
	a.writeRollUp(ctx, run.parent, r, string(o.Status), o.ToolCalls)
	return r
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
// minion). A root with a minion holder takes its gate, as its minions'
// questions do, first come first served; interim, until the schema-driven live
// prompt queue's record supersedes this (0076-MADR R420, Q182).
func (a *Agent) askRoot(ctx context.Context, s *liveSession, conn clientConn, req acp.RequestPermissionRequest) (acp.RequestPermissionResponse, error) {
	if s.minion == nil {
		a.mu.Lock()
		l := a.links[s.id]
		a.mu.Unlock()
		if l != nil {
			if !l.client.gate.acquire(ctx) {
				return acp.RequestPermissionResponse{}, context.Cause(ctx)
			}
			defer l.client.gate.release()
		}
	}
	return conn.RequestPermission(ctx, req)
}

// runsOf are the background runs s started that have not ended, queued ones
// included (R429): those bound in its root's holder whose node its root's
// tree holds (0089-MADR BR33).
func (a *Agent) runsOf(s *liveSession) []*minionRun {
	root := s
	if s.minion != nil {
		root = s.minion.root
	}
	a.mu.Lock()
	l := a.links[root.id]
	a.mu.Unlock()
	if l == nil {
		return nil
	}
	return l.client.runsOf(s, root.runs)
}

// trackedRun is minion id's run, when its root's tree holds its node and its
// root's holder binds the node to a run: queued or running (R429). The tree
// decides whether the id is live: an id it does not hold has no run,
// whatever the binding holds, and a node with no binding, a stand-in, is no
// run (0089-MADR BR33, BR43).
func (a *Agent) trackedRun(root *liveSession, id string) *minionRun {
	a.mu.Lock()
	l := a.links[root.id]
	a.mu.Unlock()
	if l == nil {
		return nil
	}
	if _, ok := root.runs.Lookup(id); !ok {
		return nil
	}
	return l.client.runOf(acp.SessionId(id))
}

// settleTurn is the end of a turn that started minions: it holds the response
// while minions run when the turn ended by error, max_turn_requests, refusal or
// the guard's halt (R98, R418), answering `cancelled` with the held outcome if
// the user cancels meanwhile (R147); and a cancelled response waits for the
// turn's minions, each bounded by closeWait (R419). Its updates are sealed with
// the response (ACP-22).
func (a *Agent) settleTurn(turnCtx context.Context, s *liveSession, out *updates, resp acp.PromptResponse, err error) (acp.PromptResponse, error) {
	defer out.seal()
	defer a.endWatch(s)
	if s.inbox.Outstanding() == 0 {
		return resp, err
	}
	if cancelled := err == nil && resp.StopReason == acp.StopReasonCancelled; cancelled {
		a.awaitRuns(context.WithoutCancel(turnCtx), s)
		return resp, err
	}
	if s.inbox.Drained(turnCtx) {
		return resp, err
	}
	// Cancelled during the hold: the minions end cancelled, and the response
	// is cancelled, holding what the turn had ended with.
	a.awaitRuns(context.WithoutCancel(turnCtx), s)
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

// metaHeld is _meta.gobble's member for a held response cancelled (R147).
const metaHeld = "heldOutcome"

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

// awaitRuns waits for each of s's background runs to end, all within the one
// closeWait of the turn's cancel, which R464's timer counts and whose claim
// ends the runs still going (R419, R421, R464).
func (a *Agent) awaitRuns(ctx context.Context, s *liveSession) {
	runs := a.runsOf(s)
	e := a.watchTurn(ctx, s)
	e.start() // a turn that ended without a cancel of its context starts the deadline here, once
	for _, r := range runs {
		select {
		case <-r.done:
		case <-e.fired:
			return
		}
	}
}

// turnExpiry is the one deadline of a turn's background runs after its cancel:
// closeWait from the end of the turn's context, whether its loop returned or a
// tool of its own holds it, and shared by awaitRuns, which never starts a second
// one (R419, R421, R464). At the deadline it claims each run of the turn still
// going, a run's own tracked runs first; fired closes once those claims are
// written.
type turnExpiry struct {
	a     *Agent
	s     *liveSession
	ctx   context.Context // without the turn's cancel: the claims' entries are written after it
	turn  int             // the session's claimed turns when the expiry was made: it belongs to that turn
	limit time.Duration   // closeWait as it stood when the turn's first run started
	fired chan struct{}

	mu    sync.Mutex
	timer *time.Timer
	watch func() bool // stops the context's watcher
	begun bool
}

// watchTurn is s's running turn's expiry, made with the turn's first background
// run and started when ctx, a context of the turn's, ends. An expiry left by an
// earlier turn is replaced.
func (a *Agent) watchTurn(ctx context.Context, s *liveSession) *turnExpiry {
	a.mu.Lock()
	if e := s.expiry; e != nil && e.turn == s.claims {
		a.mu.Unlock()
		return e
	}
	old := s.expiry
	e := &turnExpiry{a: a, s: s, ctx: context.WithoutCancel(ctx), turn: s.claims, limit: closeWait, fired: make(chan struct{})}
	s.expiry = e
	a.mu.Unlock()
	if old != nil {
		old.stop()
	}
	e.mu.Lock()
	e.watch = context.AfterFunc(ctx, e.start)
	e.mu.Unlock()
	return e
}

// start begins the deadline, once.
func (e *turnExpiry) start() {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.begun {
		return
	}
	e.begun = true
	e.timer = time.AfterFunc(e.limit, e.fire)
}

// fire is the deadline: each run of the turn still going is claimed.
func (e *turnExpiry) fire() {
	for _, r := range e.a.runsOf(e.s) {
		e.a.expireRun(e.ctx, r)
	}
	close(e.fired)
}

// stop ends the watch and the deadline, when the turn is over.
func (e *turnExpiry) stop() {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.watch != nil {
		e.watch()
	}
	if e.timer != nil {
		e.timer.Stop()
	}
	e.begun = true
}

// tracked are every run the root's holder binds whose node tree holds,
// either mode, queued ones included (R429), in id order: a close's set
// (R137). A node with no binding, a stand-in, is no run of it (0089-MADR
// BR33, BR43).
func (c *minionConn) tracked(tree *subagent.Tree) []*minionRun {
	c.mu.Lock()
	out := slices.Collect(maps.Values(c.runs))
	c.mu.Unlock()
	out = slices.DeleteFunc(out, func(r *minionRun) bool {
		_, live := tree.Lookup(string(r.id))
		return !live
	})
	slices.SortFunc(out, func(a, b *minionRun) int { return strings.Compare(string(a.id), string(b.id)) })
	return out
}

// deadline is a close's one closeWait: c closes when it runs out. The root's
// turn's wait and the waits for its minions share it, with no second
// wait racing an equal one (R421).
type deadline struct {
	c chan struct{}
	t *time.Timer
}

func newDeadline(d time.Duration) *deadline {
	dl := &deadline{c: make(chan struct{})}
	dl.t = time.AfterFunc(d, func() { close(dl.c) })
	return dl
}

func (d *deadline) stop() { d.t.Stop() }

// endRuns is the close's side of R137 for holder l, before its minions and
// the parents' logs close, for `session/close` and `Agent.Close` alike (R417):
// every run the holder tracks, queued ones included (R429), is cancelled and
// waited for until dl; each that has not ended is then claimed, deepest first
// (R421), so that its end `interrupted` and its roll-up so far, estimated, are
// in its parent's file, a depth-2 run's before its depth-1 parent's roll-up
// reads that file. The holder is gone from its map by then, so no run of it is
// followed after the claim: a minion's line reads `interrupted`, never
// `stopping`, as it does after a reload in the same process (R447). A
// run whose own goroutine holds the claim is writing its end, and is waited for.
// A foreground run is claimed whether or not its session has opened, since
// its spawn entry is written at its admission (0089-MADR BR32, BR51); a run
// whose spawn entry was never written is not (BR53).
func (a *Agent) endRuns(ctx context.Context, l *minionLink, dl *deadline) {
	runs := l.client.tracked(l.root.runs)
	for _, r := range runs {
		r.Cancel()
	}
	for _, r := range runs {
		select {
		case <-r.done:
		case <-dl.c:
		}
	}
	slices.SortStableFunc(runs, func(x, y *minionRun) int { return y.job.Depth - x.job.Depth })
	for _, r := range runs {
		if chanClosed(r.done) {
			continue // ended
		}
		if !a.claimRun(context.WithoutCancel(ctx), r, "its session closed") {
			<-r.done // its claimant is writing the end
		}
	}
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

// endWatch drops s's expiry as its turn ends.
func (a *Agent) endWatch(s *liveSession) {
	a.mu.Lock()
	e := s.expiry
	s.expiry = nil
	a.mu.Unlock()
	if e != nil {
		e.stop()
	}
}
