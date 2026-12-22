package acpserver

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"strings"

	acp "github.com/maccavelli/acp-go-sdk2"

	"github.com/maccavelli/gobble-cli/jsonx"
	"github.com/maccavelli/gobble-cli/session"
	"github.com/maccavelli/gobble-cli/subagent"
)

// statusUnknown is the status of a minion whose roll-up has no end after it:
// its end was not written, and the next live prompt of its parent writes it
// (R387).
const statusUnknown = "unknown"

// spend is a sum of costs: the known part, and whether a known and an
// unknown part went into it. A cost is unknown when the model was not priced
// (R377); it is never shown as $0.000 (0076-MADR R383).
type spend struct {
	cost           float64
	known, unknown bool
}

func (p *spend) add(cost float64, unknown bool) {
	if unknown {
		p.unknown = true
		return
	}
	p.cost += cost
	p.known = true
}

// merge adds q's parts to p's.
func (p *spend) merge(q spend) {
	p.cost += q.cost
	p.known = p.known || q.known
	p.unknown = p.unknown || q.unknown
}

func (p spend) String() string {
	switch {
	case p.unknown && !p.known:
		return "cost unknown"
	case p.unknown:
		return fmt.Sprintf("$%.3f, cost partly unknown", p.cost)
	}
	return fmt.Sprintf("$%.3f", p.cost)
}

// rolledRun is one run of a minion, one roll-up of it (R383): its model as
// that roll-up has it (R390), the status of its end (R389), what it cost, its
// own minions' spend included, and, once read from the minion's file, its own
// spend alone (R392).
type rolledRun struct {
	provider, model, status string
	total, own              spend
	upTo                    string // the entry of the minion's file the roll-up went up to
}

// rolledMinion is one minion's runs in a session's entries, in order (R383):
// its line shows the last run's model and status and the runs' own spend
// summed, and its own minions, read from its file, stand under it.
type rolledMinion struct {
	id, agent string
	runs      []*rolledRun
	kids      []*rolledMinion
}

func (m *rolledMinion) last() *rolledRun { return m.runs[len(m.runs)-1] }

// copyGroup is the minions a fork or clone holds that its original
// started, from that session (R385).
type copyGroup struct {
	from string
	by   []*rolledMinion
}

// rolledRuns are a session's minion roll-ups, its own minions in spawn
// order, then the copies of another session's, grouped by the session they
// came from, in the order they were first spawned (R383, R385).
type rolledRuns struct {
	own       []*rolledMinion
	copies    []copyGroup
	runs      int     // the roll-ups: one per run, whichever minion ran (R382)
	cost      float64 // the roll-ups' known costs, for SessionStats.Minions
	estimated bool
}

// rollsOf are entries' minion roll-ups, read in one pass in order: each
// roll-up starts a run of its minion, with the status `unknown`, and an end
// sets the status of that minion's latest run (R389). A minion's spawn entry
// decides its place and whether it is owner's own: a spawn entry another
// session wrote is a fork's copy of it (R386). A minion with no spawn entry
// follows those that have one, and is owner's own.
func rollsOf(entries []session.Entry, owner string) rolledRuns {
	var spawned, rolled []string
	parents := map[string]string{} // a minion to the session that spawned it
	by := map[string]*rolledMinion{}
	var r rolledRuns
	for _, e := range entries {
		switch e.CustomType { // only a custom entry has Data, so only it decodes
		case customMinion:
			var sp minionSpawn
			if jsonx.Unmarshal(e.Data, &sp) != nil {
				continue
			}
			if _, seen := parents[sp.Session]; !seen {
				parents[sp.Session] = sp.Parent
				spawned = append(spawned, sp.Session)
			}
		case customMinionEnd:
			var end minionEnd
			if jsonx.Unmarshal(e.Data, &end) != nil {
				continue
			}
			if m := by[end.Session]; m != nil {
				m.last().status = end.Status
			}
		}
		mark, ok := markOf(e)
		if !ok {
			continue
		}
		t := sessionTotals([]session.Entry{e})
		r.runs++
		r.estimated = r.estimated || t.estimated
		r.cost += t.cost
		m := by[mark.Session]
		if m == nil {
			agent, _ := strings.CutSuffix(e.Note, " "+mark.Session)
			m = &rolledMinion{id: mark.Session, agent: agent}
			by[mark.Session] = m
			rolled = append(rolled, mark.Session)
		}
		run := &rolledRun{provider: e.Provider, model: e.Model, status: statusUnknown, upTo: mark.UpTo}
		run.total.add(t.cost, t.costUnknown)
		run.own = run.total
		m.runs = append(m.runs, run)
	}
	order := spawned
	for _, id := range rolled {
		if _, has := parents[id]; !has {
			order = append(order, id)
		}
	}
	groups := map[string]int{}
	for _, id := range order {
		m := by[id]
		if m == nil { // spawned, not yet rolled up
			continue
		}
		from, has := parents[id]
		if !has || from == owner {
			r.own = append(r.own, m)
			continue
		}
		at, seen := groups[from]
		if !seen {
			at = len(r.copies)
			groups[from] = at
			r.copies = append(r.copies, copyGroup{from: from})
		}
		r.copies[at].by = append(r.copies[at].by, m)
	}
	return r
}

// through are a minion's entries up to and including upTo, its roll-up's
// last entry: all of them when upTo is not among them, as a lost upTo counts
// them all (R225).
func through(entries []session.Entry, upTo string) []session.Entry {
	for i, e := range entries {
		if e.ID == upTo {
			return entries[:i+1]
		}
	}
	return entries
}

// minionEntries are minion id's entries, from its log when it is live in
// this process and from its file otherwise (R384); a file that cannot be read
// gives no entries, and a warning.
func (a *Agent) minionEntries(ctx context.Context, s *liveSession, id string) []session.Entry {
	if ms, _ := a.sessionFor(acp.SessionId(id)); ms != nil { // in its root's holder (0089-MADR BR38)
		return ms.log.Entries()
	}
	_, entries, _, err := a.store.Read(ctx, session.ID(id))
	if err != nil {
		a.logger.WarnContext(ctx, "minion: its file cannot be read; /usage lists no minions of its own under it",
			slog.String("session", id), slog.String("parent", string(s.id)), slog.String("error", err.Error()))
	}
	return entries // a Read that fails returns none
}

// nest reads m's own minions from its entries up to its last roll-up, and,
// when it has any, each run's own spend (R384, R392): what that run's entries
// cost between the roll-ups' marks, without their roll-ups, unknown only when
// the run's model is not priced or those entries carry an unknown cost, so a
// child's unknown cost stays with the child. A minion that has none keeps its
// roll-ups as its own spend.
func (a *Agent) nest(ctx context.Context, s *liveSession, m *rolledMinion) {
	entries := through(a.minionEntries(ctx, s, m.id), m.last().upTo)
	// A minion's file holds its own spawns only: a fork of a minion is no
	// minion (R339), so no copy of another session's is in it.
	m.kids = rollsOf(entries, m.id).own
	if len(m.kids) == 0 {
		return
	}
	from := ""
	for _, run := range m.runs {
		seg, _ := runEntries(through(entries, run.upTo), from)
		from = run.upTo
		var kept []session.Entry
		for _, e := range seg {
			if _, rolled := markOf(e); !rolled {
				kept = append(kept, e)
			}
		}
		t := sessionTotals(kept)
		run.own = spend{}
		run.own.add(t.cost, !a.modelOf(s, run.provider, run.model).Priced || t.costUnknown)
	}
}

// subtotals are the cost of each model across the block's lines, in the order
// the models first appear (R158).
type subtotals struct {
	order []string
	by    map[string]*spend
}

func (m *subtotals) add(provider, model string, p spend) {
	ref := refOf(provider, model)
	if m.by[ref] == nil {
		m.by[ref] = &spend{}
		m.order = append(m.order, ref)
	}
	m.by[ref].merge(p)
}

// write is the minion's line at indent spaces, then its own minions' two
// further in, each run's own spend added to its own model's subtotal (R390).
func (m *rolledMinion) write(b *strings.Builder, indent int, models *subtotals, state func(id, status string) string) {
	var own spend
	for _, run := range m.runs {
		own.merge(run.own)
		models.add(run.provider, run.model, run.own)
	}
	last := m.last()
	fmt.Fprintf(b, "%s%s %s  %s  %s  %s\n", strings.Repeat(" ", indent), m.agent, m.id, refOf(last.provider, last.model), state(m.id, last.status), own)
	for _, k := range m.kids {
		k.write(b, indent+2, models, state)
	}
}

// statusStopping is the state of a run that is stopping (R447; 0089-MADR E6).
const statusStopping = "stopping"

// stateOf is the state minion id's finished line shows: `stopping` while its
// run is stopping (runStopping), else the status of its end (R447;
// 0089-MADR E6). One function serves /usage, _gobble/usage and the
// compaction's minions list.
func (a *Agent) stateOf(root *liveSession, id, status string) string {
	if run := a.trackedRun(root, id); run != nil && a.runStopping(root, run) {
		return statusStopping
	}
	return status
}

// runStopping says run, which its root's tree holds, is stopping, read from
// the tree (0089-MADR E6, BR34, BR45): its node is Stopping; or its node is
// in Ending and its end is not yet written; or its mark is set, by R447's
// claimant or R465's bound. Past its end's write a run shows its end's
// status.
func (a *Agent) runStopping(root *liveSession, run *minionRun) bool {
	if run.marked.Load() {
		return true
	}
	n, ok := root.runs.Lookup(string(run.id))
	if !ok {
		return false
	}
	return n.Stopping || n.State == subagent.Ending && run.endUnwritten(root.runs)
}

// unfinishedLines are the lines of s's own minions that have spawned and not
// rolled up, after the finished ones (R391, R430), and whether any is live,
// queued or running. Both states are decided from the root's tree and its
// holder's runs, not from the file: a run opened is `running`, or `stopping`
// as runStopping reads it, its cost read from its live log so far, one not
// opened is `queued`; a spawn left unended whose run is not live, as a
// restart leaves it, is `interrupted (unreconciled)`
// with no cost. A failed or ended run has its end, so it is no line here
// (R424). None is in the block's first line, its subtotals, or the stats.
func (a *Agent) unfinishedLines(s *liveSession, entries []session.Entry) (lines []string, tracked bool) {
	rolled := map[string]bool{}
	for _, e := range entries {
		if m, ok := markOf(e); ok {
			rolled[m.Session] = true
		}
	}
	root := s
	if s.minion != nil {
		root = s.minion.root
	}
	for _, sp := range unended(entries) {
		if sp.Parent != string(s.id) || rolled[sp.Session] {
			continue
		}
		ref := refOf(sp.Provider, sp.Model)
		head := fmt.Sprintf("  %s %s  %s  ", sp.Agent, sp.Session, ref)
		run := a.trackedRun(root, sp.Session)
		if run == nil {
			lines = append(lines, head+"interrupted (unreconciled)\n")
			continue
		}
		tracked = true
		ms := run.opened()
		if ms == nil {
			lines = append(lines, head+"queued\n")
			continue
		}
		seg, _ := runEntries(ms.log.Entries(), lastMark(entries, sp.Session))
		t := sessionTotals(seg)
		var cost spend
		cost.add(t.cost, !a.modelOf(ms, sp.Provider, sp.Model).Priced || t.costUnknown)
		state := "running"
		if a.runStopping(root, run) { // read from the tree (R447; 0089-MADR E6)
			state = statusStopping
		}
		lines = append(lines, head+state+"  "+cost.String()+" so far\n")
	}
	return lines, tracked
}

// minionBlock is /usage's minions block (0076-MADR R383 to R385, R392): plain
// lines after the cost, with no voice: the runs and the cost of the lines
// below, a line for each finished direct minion in spawn order (R391) with
// its own minions under it, a group "from <original id>:" for a fork's
// copies, then each model's subtotal. A session with no roll-up has no block.
func (a *Agent) minionBlock(ctx context.Context, s *liveSession, entries []session.Entry) string {
	r := rollsOf(entries, string(s.id))
	unfinished, tracked := a.unfinishedLines(s, entries)
	if r.runs == 0 && !tracked {
		return ""
	}
	var b strings.Builder
	models := &subtotals{by: map[string]*spend{}}
	direct := slices.Clone(r.own)
	for _, g := range r.copies {
		direct = append(direct, g.by...)
	}
	for _, m := range direct {
		a.nest(ctx, s, m)
	}
	root := s
	if s.minion != nil {
		root = s.minion.root
	}
	state := func(id, status string) string { return a.stateOf(root, id, status) }
	for _, m := range r.own {
		m.write(&b, 2, models, state)
	}
	for _, g := range r.copies {
		fmt.Fprintf(&b, "  from %s:\n", g.from)
		for _, m := range g.by {
			m.write(&b, 4, models, state)
		}
	}
	for _, l := range unfinished {
		b.WriteString(l)
	}
	var total spend
	for _, ref := range models.order {
		fmt.Fprintf(&b, "  %s: %s\n", ref, models.by[ref])
		total.merge(*models.by[ref])
	}
	return fmt.Sprintf("Minions: %d runs, %s\n", r.runs, total) + b.String()
}
