package acpserver

import (
	"cmp"
	"context"
	"encoding/json/jsontext"
	"log/slog"
	"maps"
	"slices"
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
// reconciliation then writes the end alone (R387).
func (a *Agent) writeRollUp(ctx context.Context, parent *liveSession, r rollUp, status string, toolCalls int) {
	a.writeRollUpThen(ctx, parent, r, status, toolCalls, nil)
}

// writeRollUpThen is writeRollUp that calls landed, when it is set, with
// each of the roll-up and the end as it lands, so a run's owner marks them
// in its written set (0089-MADR B30, BR14, BR29). The usage update it sends
// after them is not one of the end's writes: a panic there leaves the end as
// written (BR29's 2026-12-22 amendment).
func (a *Agent) writeRollUpThen(ctx context.Context, parent *liveSession, r rollUp, status string, toolCalls int, landed func(writtenEntry)) {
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
		landed(writtenRollUp)
	}
	if a.writeEnd(ctx, parent, r.id, status, toolCalls) && landed != nil {
		landed(writtenEnd)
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

// claimsOf is the number of turns s has claimed.
func (a *Agent) claimsOf(s *liveSession) int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return s.claims
}

// waitTurn waits for minion s's turn to release, up to limit (closeWait,
// read by the caller, as the run's goroutine outlives a test that changes
// it), and says whether it did; a turn past the bound is rolled up as it
// stands, estimated, as R137 rolls up a minion past closeWait (R375). A
// session that has claimed no turn since it had claimed `since` of them, a
// cancel having come before its handler claimed one, did not release one
// either (R388). A limit of zero is no bound: a background run's goroutine
// waits for its turn without one, since the claimant of its end, its parent's
// cancelled response or a close, bounds it by closeWait (R416, R419).
func (a *Agent) waitTurn(s *liveSession, since int, limit time.Duration) bool {
	a.mu.Lock()
	idle := s.idle
	claimed := s.claims > since
	a.mu.Unlock()
	if idle == nil {
		return claimed
	}
	if limit <= 0 {
		<-idle
		return true
	}
	t := time.NewTimer(limit)
	defer t.Stop()
	select {
	case <-idle:
		return true
	case <-t.C:
		return false
	}
}

// reconcileMinions rolls up, at s's live prompt, each minion s spawned
// that has no end: the spawn entry must be s's own, its `parent` (another
// session's copy is history, R133, R386, checked before any read) and the
// minion must not be live in this process. A spawn with a roll-up after it
// is given its end alone (R387). Otherwise its usage after its last roll-up
// is rolled up from its file, estimated when its own minions have not all
// ended (R378), with an end interrupted; a file missing or unreadable gives
// a roll-up of nothing, its cost unknown (R131, R380).
func (a *Agent) reconcileMinions(ctx context.Context, s *liveSession) {
	entries := s.log.Entries()
	reported, opened := reportsAndOpens(entries, string(s.id))
	for _, sp := range unended(entries) {
		if sp.Parent != string(s.id) {
			continue
		}
		a.mu.Lock()
		live := a.sessions[acp.SessionId(sp.Session)] != nil
		links := slices.Collect(maps.Values(a.links))
		a.mu.Unlock()
		// A run any holder tracks, queued ones included, is not left unended by a
		// restart (R429).
		live = live || slices.ContainsFunc(links, func(l *minionLink) bool { return l.client.runOf(acp.SessionId(sp.Session)) != nil })
		if live {
			continue
		}
		// A run that reported before the process ended ends with its report's
		// status, not interrupted (R414).
		report, hasReport := reported[sp.Session]
		status := cmp.Or(report.Status, statusInterrupted)
		if m, ok := rolledAfter(entries, sp.Session, sp.at); ok {
			a.writeEnd(ctx, s, sp.Session, status, m.ToolCalls)
			continue
		}
		r := rollUp{id: sp.Session, agent: sp.Agent, provider: sp.Provider, model: sp.Model, upTo: lastMark(entries, sp.Session)}
		switch {
		case sp.Background && !opened[sp.Session]:
			// Queued when the process ended: no session, no file to read, no
			// warning, a roll-up of nothing (R415).
			r.priced = a.modelOf(s, sp.Provider, sp.Model).Priced
		default:
			_, mine, _, err := a.store.Read(ctx, session.ID(sp.Session))
			if err != nil {
				a.logger.WarnContext(ctx, "minion: an interrupted minion's file cannot be read; its cost is unknown",
					slog.String("session", sp.Session), slog.String("parent", string(s.id)), slog.String("error", err.Error()))
				break
			}
			r.entries = mine
			r.priced = a.modelOf(s, sp.Provider, sp.Model).Priced
			r.estimated = len(unended(mine)) > 0
		}
		if sp.Background && !hasReport {
			a.reportInterrupted(ctx, s, sp)
		}
		a.writeRollUp(ctx, s, r, status, -1)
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
