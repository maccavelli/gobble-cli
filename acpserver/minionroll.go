package acpserver

import (
	"cmp"
	"context"
	"encoding/json/jsontext"
	"errors"
	"log/slog"
	"time"

	acp "github.com/maccavelli/acp-go-sdk2"

	"github.com/maccavelli/gobble-cli/jsonx"
	"github.com/maccavelli/gobble-cli/session"
	"github.com/maccavelli/gobble-cli/subagent"
)

// A minion's entries (0076-MADR "Persistence", R64, R374, R375): its own
// first entry and the parent's spawn entry share a custom type; the
// parent's end entry follows the run's roll-up, a usage entry of kind
// minion.
const (
	customMinion      = "gobble.minion"
	customMinionEnd   = "gobble.minion_end"
	usageKindMinion   = "minion"
	statusInterrupted = "interrupted"
)

// minionFirst is a minion's first entry (R64, R374).
type minionFirst struct {
	ParentSession string `json:"parentSession"`
	ParentCall    string `json:"parentCall"`
	Agent         string `json:"agent"`
	Depth         int    `json:"depth"`
	Provider      string `json:"provider"`
	Model         string `json:"model"`
	Background    bool   `json:"background"`
}

// minionSpawn is the parent's entry at a spawn (R64, R375).
type minionSpawn struct {
	Call string `json:"call"`
	// Parent is the session that wrote the entry, so a fork's copy of it is
	// known as a copy (R386).
	Parent   string `json:"parent"`
	Session  string `json:"session"`
	Agent    string `json:"agent"`
	Provider string `json:"provider"`
	Model    string `json:"model"`
	// Description is the call's label, which a compaction's minions list
	// shows (R28); Background says the run reports through the parent's inbox,
	// so a restart that ends it writes it a report (R415).
	Description string `json:"description,omitzero"`
	Background  bool   `json:"background,omitzero"`
}

// minionEnd is the parent's entry at a run's end, after its roll-up (R64,
// R375, R380).
type minionEnd struct {
	Session   string `json:"session"`
	Status    string `json:"status"`
	ToolCalls int    `json:"toolCalls"`
}

// rollMark is a roll-up entry's minion member: the minion, and its last
// entry when it was rolled up, where its next run's usage starts (R225,
// MADR Amendment 38, Q149).
type rollMark struct {
	Session string `json:"session"`
	UpTo    string `json:"upTo,omitzero"`
	// ToolCalls is the run's tool calls, which an end written alone at a
	// restart reads (R387).
	ToolCalls int `json:"toolCalls,omitzero"`
	// Known is the known part of the run's cost when the roll-up's own cost is
	// unknown (R377), as knownCost reckons it: what the live budget counted
	// for the run and its own minions, which a reload's rolledSpend counts
	// (0089-MADR A6, BR137).
	Known float64 `json:"knownCost,omitzero"`
}

// customEntry is a custom entry of type t holding v.
func customEntry(t string, v any) (session.Entry, error) {
	b, err := jsonx.Marshal(v)
	if err != nil {
		return session.Entry{}, err
	}
	return session.Entry{Type: session.TypeCustom, CustomType: t, Data: b}, nil
}

// markOf is e's roll-up mark, when e is a minion's roll-up.
func markOf(e session.Entry) (rollMark, bool) {
	if e.Type != session.TypeUsage || e.Kind != usageKindMinion || len(e.Unknown) == 0 {
		return rollMark{}, false
	}
	var m struct {
		Minion *rollMark `json:"minion"`
	}
	if jsonx.Unmarshal(e.Unknown, &m) != nil || m.Minion == nil {
		return rollMark{}, false
	}
	return *m.Minion, true
}

// lastMark is where minion id's next run starts: the upTo of the last
// roll-up of it in entries, "" when none (R225).
func lastMark(entries []session.Entry, id string) string {
	upTo := ""
	for _, e := range entries {
		if m, ok := markOf(e); ok && m.Session == id {
			upTo = m.UpTo
		}
	}
	return upTo
}

// runEntries are a minion's entries after upTo, and whether upTo was found:
// all of them for a first run, and all of them, not found, when upTo is
// not in the file (R225).
func runEntries(entries []session.Entry, upTo string) ([]session.Entry, bool) {
	if upTo == "" {
		return entries, true
	}
	for i, e := range entries {
		if e.ID == upTo {
			return entries[i+1:], true
		}
	}
	return entries, false
}

// rollUp is one run's roll-up of minion id (agent, on provider and model)
// from its entries: its usage after upTo, whose cost is unknown when the
// model is not priced or a roll-up it sums is unknown, and estimated then,
// when upTo is lost, or when the caller says so (R68, R225, R377, R378).
type rollUp struct {
	id, agent, provider, model string
	entries                    []session.Entry
	upTo                       string
	priced, estimated          bool
	calls                      int // the run's tool calls, recorded in the roll-up's mark (R387)
}

// entry is the roll-up's usage entry, and the run's tool calls.
func (r rollUp) entry() (session.Entry, int) {
	run, found := runEntries(r.entries, r.upTo)
	t := sessionTotals(run)
	unknown := !r.priced || t.costUnknown
	u := session.Usage{Input: t.input, Output: t.output, CacheRead: t.cacheRead, CacheWrite: t.cacheWrite,
		TotalTokens: t.input + t.output + t.cacheRead + t.cacheWrite, Cost: session.Cost{Total: t.cost}}
	switch {
	case unknown:
		u.Cost = session.Cost{}
		u.Unknown = jsontext.Value(`{"estimated":true,"costUnknown":true}`)
	case t.estimated || !found || r.estimated:
		u.Unknown = jsontext.Value(`{"estimated":true}`)
	}
	mark := rollMark{Session: r.id, UpTo: r.upTo, ToolCalls: r.calls}
	if unknown {
		mark.Known = knownCost(run, r.priced)
	}
	if len(r.entries) > 0 {
		mark.UpTo = r.entries[len(r.entries)-1].ID
	}
	b, err := jsonx.Marshal(map[string]rollMark{"minion": mark})
	e := session.Entry{Type: session.TypeUsage, Kind: usageKindMinion, Provider: r.provider, Model: r.model,
		Note: r.agent + " " + r.id, Usage: &u}
	if err == nil {
		e.Unknown = b
	}
	return e, t.toolCalls
}

// knownCost is the known part of the cost of a run whose roll-up's cost is
// unknown (R377), from its entries run: its own usage's cost when its model is
// priced, and each roll-up of its own minions at that roll-up's cost or, when
// that is unknown too, at its own known part. It is what the live budget
// counts for the run and its minions, each at its node's End (0089-MADR A6,
// BR4, BR137).
func knownCost(run []session.Entry, priced bool) float64 {
	var c float64
	if priced {
		c = sessionTotals(ownEntries(run)).cost
	}
	for _, e := range run {
		if e.Type != session.TypeUsage || e.Kind != usageKindMinion || e.Usage == nil {
			continue
		}
		if sessionTotals([]session.Entry{e}).costUnknown {
			m, _ := markOf(e)
			c += m.Known
			continue
		}
		c += e.Usage.Cost.Total
	}
	return c
}

// openSpawn is a spawn entry, and where it is in its parent's entries.
type openSpawn struct {
	minionSpawn
	at int
}

// unended are the minions entries spawned whose last entry of theirs is the
// spawn, with no end after it, in spawn order (R380).
func unended(entries []session.Entry) []openSpawn {
	last := map[string]int{} // a minion's last spawn or end, as its spawn's index, or -1 for an end
	var spawns []openSpawn
	for at, e := range entries {
		if e.Type != session.TypeCustom {
			continue
		}
		switch e.CustomType {
		case customMinion:
			var sp minionSpawn
			if jsonx.Unmarshal(e.Data, &sp) == nil && sp.Session != "" {
				last[sp.Session] = len(spawns)
				spawns = append(spawns, openSpawn{sp, at})
			}
		case customMinionEnd:
			var end minionEnd
			if jsonx.Unmarshal(e.Data, &end) == nil {
				last[end.Session] = -1
			}
		}
	}
	var out []openSpawn
	for i, sp := range spawns {
		if last[sp.Session] == i {
			out = append(out, sp)
		}
	}
	return out
}

// writeRollUp appends a run's roll-up, then its end, to parent's file, and
// sends the parent a fresh usage_update (R69, R375). A failed roll-up is
// logged and not retried, and no end is written; the minion is live in this
// process, which R380 skips, so a live prompt of its parent after the process
// has ended reconciles the run (R381). A failed end is logged, and that
// reconciliation then writes the end alone (R387). It says whether the
// roll-up landed (0089-MADR BR137).
func (a *Agent) writeRollUp(ctx context.Context, parent *liveSession, r rollUp, status string, toolCalls int) bool {
	landed := false
	a.writeRollUpThen(ctx, parent, r, status, toolCalls, func(w subagent.Written) { landed = landed || w == subagent.WrittenRollUp })
	return landed
}

// writeRollUpThen is writeRollUp that calls landed, when it is set, with
// each of the roll-up and the end as it lands, so a run's owner marks them
// in its written set (0089-MADR B30, BR14, BR29). The usage update it sends
// after them is not one of the end's writes: a panic there leaves the end as
// written (BR29's 2026-12-22 amendment).
func (a *Agent) writeRollUpThen(ctx context.Context, parent *liveSession, r rollUp, status string, toolCalls int, landed func(subagent.Written)) {
	_, counted := r.entry()
	if toolCalls < 0 {
		toolCalls = counted
	}
	r.calls = toolCalls
	e, _ := r.entry()
	if err := parent.append(ctx, a.now(), e); err != nil {
		a.logger.WarnContext(ctx, "minion: its roll-up was not written; a live prompt of its parent after this process ends reconciles it",
			slog.String("session", r.id), slog.String("parent", string(parent.id)), slog.String("error", err.Error()))
		return
	}
	if landed != nil {
		landed(subagent.WrittenRollUp)
	}
	if a.writeEnd(ctx, parent, r.id, status, toolCalls) && landed != nil {
		landed(subagent.WrittenEnd)
	}
	out := newUpdates(ctx, a.connOf(parent), parent.id)
	out.send(a.contextUpdate(parent, a.usedOf(parent)))
}

// writeEnd appends minion id's end to parent's file and says whether it
// landed; a failure is logged.
func (a *Agent) writeEnd(ctx context.Context, parent *liveSession, id, status string, toolCalls int) bool {
	end, err := customEntry(customMinionEnd, minionEnd{Session: id, Status: status, ToolCalls: toolCalls})
	if err == nil {
		err = parent.append(ctx, a.now(), end)
	}
	if err != nil {
		a.logger.WarnContext(ctx, "minion: its end was not written", slog.String("session", id),
			slog.String("parent", string(parent.id)), slog.String("error", err.Error()))
		return false
	}
	return true
}

// rolledAfter is the mark of the last roll-up of minion id after entry at,
// when there is one (R387).
func rolledAfter(entries []session.Entry, id string, at int) (rollMark, bool) {
	var found rollMark
	ok := false
	for _, e := range entries[at+1:] {
		if m, is := markOf(e); is && m.Session == id {
			found, ok = m, true
		}
	}
	return found, ok
}

// writeSpawn appends the parent's spawn entry for job's minion ms (R64,
// R375).
func (a *Agent) writeSpawn(ctx context.Context, parent *liveSession, job subagent.Job, ms *liveSession) error {
	model, _ := a.choices(ms)
	e, err := customEntry(customMinion, minionSpawn{Call: job.ParentCall, Parent: string(parent.id), Session: string(ms.id), Agent: job.Spec.Name,
		Provider: a.provOf(ms), Model: model, Description: job.Request.Description})
	if err != nil {
		return err
	}
	return parent.append(context.WithoutCancel(ctx), a.now(), e)
}

// runRollUp is the roll-up of minion ms's run that has just ended, from its
// live log (R375, Q148), after parent's last roll-up of it (R225).
func (a *Agent) runRollUp(parent, ms *liveSession, agent string, estimated bool) rollUp {
	model, _ := a.choices(ms)
	prov := a.provOf(ms)
	return rollUp{id: string(ms.id), agent: agent, provider: prov, model: model, entries: ms.log.Entries(),
		upTo: lastMark(parent.log.Entries(), string(ms.id)), priced: a.modelOf(ms, prov, model).Priced, estimated: estimated}
}

// reconcileMinions rolls up, at s's live prompt, each minion s spawned
// that has no end: the spawn entry must be s's own, its `parent` (another
// session's copy is history, R133, R386, checked before any read) and the
// minion must not be live in this process, nor a run a close abandoned that
// has not yet ended its node (0089-MADR L14, BR128). A spawn with a roll-up
// after it is given its end alone (R387). Otherwise its usage after its last
// roll-up is rolled up from its file, estimated when its own minions have
// not all ended (R378), with an end interrupted; a file missing or unreadable
// gives a roll-up of nothing, its cost unknown (R131, R380). A minion's file
// that holds unended spawns of its own is reconciled first, depth first, so
// the depth-1 roll-up reads their ends (E3, BR129).
func (a *Agent) reconcileMinions(ctx context.Context, s *liveSession) {
	a.reconcileIn(ctx, &reconcileTarget{id: string(s.id), entries: s.log.Entries(), live: s, prompt: s})
}

// reconcileTarget is the file a reconcile writes into: the session of the
// live prompt (live), or a minion's file the reconcile opened, through its
// log and a tree of its entries (0089-MADR E3, BR129). prompt is the live
// session whose prompt runs the reconcile.
type reconcileTarget struct {
	id      string
	entries []session.Entry
	live    *liveSession
	log     session.Log
	tree    *session.Tree
	prompt  *liveSession
}

// append writes e into an opened minion file, stamped as a child of its
// tree's leaf.
func (t *reconcileTarget) append(ctx context.Context, now time.Time, e session.Entry) error {
	e = t.tree.Next(e)
	e.Timestamp = session.Timestamp(now)
	if err := t.log.Append(ctx, e); err != nil {
		return err
	}
	t.tree.Add(e)
	return nil
}

// reconcileIn is reconcileMinions over target t: each unended spawn of t's
// own, as reconcileMinions states it. Into an opened minion file it writes
// only each spawn's roll-up and end (BR129).
func (a *Agent) reconcileIn(ctx context.Context, t *reconcileTarget) {
	reported, opened := reportsAndOpens(t.entries, t.id)
	for _, sp := range unended(t.entries) {
		if sp.Parent != t.id {
			continue
		}
		// A minion whose session is open, or whose run any root's tree holds,
		// queued ones included, is not left unended by a restart (R429;
		// 0089-MADR BR33, BR38); nor is a run a close abandoned, until its
		// node's End takes it out of Agent.abandoned (L14, BR128).
		if ms, queued := a.sessionFor(acp.SessionId(sp.Session)); ms != nil || queued || a.isAbandoned(sp.Session) {
			continue
		}
		// A run that reported before the process ended ends with its report's
		// status, not interrupted (R414).
		report, hasReport := reported[sp.Session]
		status := cmp.Or(report.Status, statusInterrupted)
		if m, ok := rolledAfter(t.entries, sp.Session, sp.at); ok {
			a.endIn(ctx, t, sp.Session, status, m.ToolCalls)
			continue
		}
		r := rollUp{id: sp.Session, agent: sp.Agent, provider: sp.Provider, model: sp.Model, upTo: lastMark(t.entries, sp.Session)}
		switch {
		case sp.Background && !opened[sp.Session]:
			// Queued when the process ended: no session, no file to read, no
			// warning, a roll-up of nothing (R415).
			r.priced = a.modelOf(t.prompt, sp.Provider, sp.Model).Priced
		default:
			_, mine, _, err := a.store.Read(ctx, session.ID(sp.Session))
			if err == nil && len(ownUnended(mine, sp.Session)) > 0 {
				// Its own minions first, into its file (E3); a file another
				// holder has locked leaves this spawn unended until a later
				// live prompt (BR129).
				if !a.reconcileFile(ctx, sp.Session, t.prompt) {
					continue
				}
				_, mine, _, err = a.store.Read(ctx, session.ID(sp.Session))
			}
			if err != nil {
				a.logger.WarnContext(ctx, "minion: an interrupted minion's file cannot be read; its cost is unknown",
					slog.String("session", sp.Session), slog.String("parent", t.id), slog.String("error", err.Error()))
				break
			}
			r.entries = mine
			r.priced = a.modelOf(t.prompt, sp.Provider, sp.Model).Priced
			r.estimated = len(unended(mine)) > 0
		}
		if t.live == nil {
			a.rollUpIn(ctx, t, r, status)
			continue
		}
		if sp.Background && !hasReport {
			a.reportInterrupted(ctx, t.live, sp)
		}
		if !a.writeRollUp(ctx, t.live, r, status, -1) {
			continue
		}
		// Its root's budget counts it from now, before the turn starts, once its
		// roll-up has landed: a write that failed leaves the spawn unended, and
		// a later prompt's reconcile, which writes it again, adds it then, so
		// the tree and the file count it once. A minion's file counts too: a
		// depth-2 run reconciled at its depth-1 parent's turn had no node in
		// this process, since an open session of it is skipped above, and the
		// depth-1's own spend leaves its roll-up out (0089-MADR BR137, A6, BR4,
		// H9).
		if root := rootOf(t.live); root.runs != nil {
			if err := root.runs.AddRolled(spendOf(r)); err != nil {
				a.logger.WarnContext(ctx, "minion: a reconciled roll-up's spend was refused", slog.String("session", sp.Session),
					slog.String("error", err.Error()))
			}
		}
	}
}

// ownUnended are the unended spawns in a minion's entries whose parent is
// the minion, id.
func ownUnended(entries []session.Entry, id string) []openSpawn {
	var out []openSpawn
	for _, sp := range unended(entries) {
		if sp.Parent == id {
			out = append(out, sp)
		}
	}
	return out
}

// reconcileFile reconciles minion id's own unended spawns into its file,
// opened with Store.Open for the writes and closed after them (0089-MADR E3,
// BR129). It says whether the caller may roll id up now: false when another
// holder has the file's writer lock (session.ErrLocked), with a warning
// naming the holder's pid, so id's spawn stays unended until a later live
// prompt; true otherwise, an open that fails for another reason included,
// whose warning leaves id rolled up from what its file holds.
func (a *Agent) reconcileFile(ctx context.Context, id string, prompt *liveSession) bool {
	l, err := a.store.Open(ctx, session.ID(id))
	if err != nil {
		if held, ok := errors.AsType[*session.ErrLocked](err); ok {
			a.logger.WarnContext(ctx, "minion: its file is locked by another holder; it and its minions are reconciled at a later prompt",
				slog.String("session", id), slog.Int("pid", held.PID))
			return false
		}
		a.logger.WarnContext(ctx, "minion: its file cannot be opened; its own minions are not reconciled into it",
			slog.String("session", id), slog.String("error", err.Error()))
		return true
	}
	defer func() {
		if err := l.Close(); err != nil {
			a.logger.WarnContext(ctx, "minion: its file did not close after its reconcile", slog.String("session", id),
				slog.String("error", err.Error()))
		}
	}()
	entries := l.Entries()
	a.reconcileIn(ctx, &reconcileTarget{id: id, entries: entries, log: l, tree: session.NewTree(entries), prompt: prompt})
	return true
}

// isAbandoned says a close's deadline abandoned run id and its node has not
// yet ended (Agent.abandoned; 0089-MADR L14, BR128).
func (a *Agent) isAbandoned(id string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.abandoned[acp.SessionId(id)]
}

// rollUpIn writes roll-up r, then its end with status, into an opened minion
// file: the roll-up before the end (E8); a failed roll-up writes no end
// (R387), as writeRollUp's (0089-MADR E3, BR129).
func (a *Agent) rollUpIn(ctx context.Context, t *reconcileTarget, r rollUp, status string) {
	_, counted := r.entry()
	r.calls = counted
	e, _ := r.entry()
	if err := t.append(ctx, a.now(), e); err != nil {
		a.logger.WarnContext(ctx, "minion: its roll-up was not written; a later live prompt reconciles it",
			slog.String("session", r.id), slog.String("parent", t.id), slog.String("error", err.Error()))
		return
	}
	a.endIn(ctx, t, r.id, status, counted)
}

// endIn writes minion id's end into t: through writeEnd for the live
// session, or into an opened minion file; a failure is logged.
func (a *Agent) endIn(ctx context.Context, t *reconcileTarget, id, status string, toolCalls int) {
	if t.live != nil {
		a.writeEnd(ctx, t.live, id, status, toolCalls)
		return
	}
	end, err := customEntry(customMinionEnd, minionEnd{Session: id, Status: status, ToolCalls: toolCalls})
	if err == nil {
		err = t.append(ctx, a.now(), end)
	}
	if err != nil {
		a.logger.WarnContext(ctx, "minion: its end was not written", slog.String("session", id),
			slog.String("parent", t.id), slog.String("error", err.Error()))
	}
}

// reportsAndOpens are the last report of each of parent's minions in entries,
// and the minions whose session opened (R414, R415).
func reportsAndOpens(entries []session.Entry, parent string) (reported map[string]minionReport, opened map[string]bool) {
	reported, opened = map[string]minionReport{}, map[string]bool{}
	for _, e := range entries {
		if e.Type != session.TypeCustom {
			continue
		}
		switch e.CustomType {
		case customMinionReport:
			var r minionReport
			if jsonx.Unmarshal(e.Data, &r) == nil && r.Parent == parent {
				reported[r.Session] = r
			}
		case customMinionOpened:
			var o minionOpened
			if jsonx.Unmarshal(e.Data, &o) == nil && o.Parent == parent {
				opened[o.Session] = true
			}
		}
	}
	return reported, opened
}

// reportInterrupted writes the report of a background minion a process ended
// before it reported, and makes it pending for s's turn as any report is
// (R415, R428).
func (a *Agent) reportInterrupted(ctx context.Context, s *liveSession, sp openSpawn) {
	out := subagent.Outcome{Session: sp.Session, Status: statusInterrupted, Text: interruptedReport}
	text := subagent.Report(out, sp.Agent, sp.Provider+"/"+sp.Model, false)
	id, err := a.writeReport(ctx, s, minionReport{Session: sp.Session, Parent: string(s.id), Status: statusInterrupted, Text: text})
	if err != nil {
		a.logger.WarnContext(ctx, "minion: its interrupted report was not written; it is delivered from memory",
			slog.String("session", sp.Session), slog.String("parent", string(s.id)), slog.String("error", err.Error()))
	}
	a.noteReport(s, text, sp.Session, id)
	s.inbox.Push(reportMessage(text))
}
