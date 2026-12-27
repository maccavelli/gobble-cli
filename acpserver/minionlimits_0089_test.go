package acpserver

import (
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	acp "github.com/maccavelli/acp-go-sdk2"

	"github.com/maccavelli/gobble-cli/acpclient/acptest"
	"github.com/maccavelli/gobble-cli/llm"
	"github.com/maccavelli/gobble-cli/llm/llmtest"
	"github.com/maccavelli/gobble-cli/llm/provider"
	"github.com/maccavelli/gobble-cli/mcpclient"
	"github.com/maccavelli/gobble-cli/session"
	"github.com/maccavelli/gobble-cli/subagent"
	"github.com/maccavelli/gobble-cli/tool"
)

// P6's limits through acpserver (0089-PLAN P6): the tool offered behind
// subagents.enabled (K5), depth 2 (A5, BR138), the budget (A6, BR137), and a
// batch's consumer stop and MCP state (T6, DF1, W4). Every wait is on an
// event or a hook; no clock decides a pass.

// fgArgs are a foreground minion call's arguments.
const fgArgs = `{"description":"look","prompt":"the task","background":false}`

// bgArgs are a background minion call's arguments.
const bgArgs = `{"description":"look","prompt":"the task"}`

// minionCallOf is one minion call of a reply, foreground or background.
func minionCallOf(id string, foreground bool) [3]string {
	if foreground {
		return [3]string{id, "minion", fgArgs}
	}
	return [3]string{id, "minion", bgArgs}
}

// spawnsOf are the spawn entries entries hold of parent's own minions.
func spawnsOf(entries []session.Entry, parent string) []minionSpawn {
	var out []minionSpawn
	for _, sp := range customs[minionSpawn](entries, customMinion) {
		if sp.Parent == parent && sp.Session != "" {
			out = append(out, sp)
		}
	}
	return out
}

// spawnedIDs are the ids of parent's minions in entries, foreground or
// background as fg says.
func spawnedIDs(entries []session.Entry, parent string, fg bool) []string {
	var out []string
	for _, sp := range spawnsOf(entries, parent) {
		if sp.Background != fg {
			out = append(out, sp.Session)
		}
	}
	return out
}

// TestMinionOffered_0089: the minion tool is offered behind subagents.enabled,
// whose default is false from P6 (0089-MADR K5, BR140, X3).
func TestMinionOffered_0089(t *testing.T) {
	t.Run("default_off", offeredDefaultOff)
	t.Run("enabled_offers", offeredEnabled)
}

// rootOffered is the names the root's first model call is offered, its
// subagents.* settings set from sub.
func rootOffered(t *testing.T, row string, sub SubagentSettings) []string {
	t.Helper()
	b := newBG(t, row, Options{Settings: func(string) SessionSettings { return SessionSettings{Subagents: sub} }}, llmtest.Text("hi"))
	if _, err := prompt(t, b.c, b.root.id, "go"); err != nil {
		t.Fatalf("[%s] the root's prompt: %v", row, err)
	}
	return offeredNames(t, row, b.request(t, row, string(b.root.id), 1))
}

// offeredDefaultOff: with subagents.* unset (the template's generated
// defaults) the root is offered no minion tool (K5; PLK5a).
func offeredDefaultOff(t *testing.T) {
	if subagentDefaults.Enabled {
		t.Fatalf("[K5] the generated default of subagents.enabled is true, want false")
	}
	if got := rootOffered(t, "K5", subagentDefaults); slices.Contains(got, "minion") {
		t.Errorf("[K5] with subagents.enabled unset the root is offered %q, want no minion", got)
	}
}

// offeredEnabled: subagents.enabled true, as a file that already says so,
// offers the root the minion tool (K5, BR140).
func offeredEnabled(t *testing.T) {
	if got := rootOffered(t, "K5", SubagentSettings{Enabled: true}); !slices.Contains(got, "minion") {
		t.Errorf("[K5,BR140] with subagents.enabled true the root is offered %q, want minion among them", got)
	}
}

// TestMinionDepth_0089: a depth-1 minion is offered minion when maxDepth is 2,
// its root offers it and its definition allows it; never at the limit
// (0089-MADR A5, H10, BR138).
func TestMinionDepth_0089(t *testing.T) {
	t.Run("offered_below_limit", depthOfferedBelowLimit)
	t.Run("withheld_at_limit", depthWithheldAtLimit)
	t.Run("definition_withholds", depthDefinitionWithholds)
	t.Run("root_switch_governs", depthRootSwitchGoverns)
}

// depth1Offered is the names minion s2's first model call is offered, s2
// started by the root's background call with args, on fixture b; s2's call is
// held until the names are read.
func depth1Offered(t *testing.T, row string, b *bgFixture) []string {
	t.Helper()
	s2 := b.minion("s2", llmtest.Text("one"))
	release := s2.holdCall(1)
	t.Cleanup(release)
	done := b.promptAsync(t, "go")
	waitClosed(t, row, s2.reached(1), "s2's first model call never began")
	names := offeredNames(t, row, b.request(t, row, "s2", 1))
	release()
	answered(t, row, done)
	return names
}

// depthOfferedBelowLimit: at maxDepth 2, the default, a general depth-1 is
// offered minion (A5, H10; PLA5).
func depthOfferedBelowLimit(t *testing.T) {
	b := newBG(t, "A5", Options{}, bgCall("c1"), llmtest.Text("started"), llmtest.Text("got it"))
	if got := depth1Offered(t, "A5", b); !slices.Contains(got, "minion") {
		t.Errorf("[A5] at maxDepth 2 the depth-1 minion is offered %q, want minion among them", got)
	}
}

// depthWithheldAtLimit: at maxDepth 1 a depth-1 is offered no minion; at
// maxDepth 2 a depth-2, started through its depth-1 parent's own tool, is
// offered none (A5, H10; 0076-MADR R32).
func depthWithheldAtLimit(t *testing.T) {
	one := newBG(t, "A5", Options{Subagents: SubagentLimits{MaxDepth: 1}}, bgCall("c1"), llmtest.Text("started"),
		llmtest.Text("got it"))
	if got := depth1Offered(t, "A5", one); slices.Contains(got, "minion") {
		t.Errorf("[A5,H10] at maxDepth 1 the depth-1 minion is offered %q, want no minion", got)
	}
	b := newBG(t, "A5", Options{}, bgCall("c1"), llmtest.Text("started"), llmtest.Text("got it"))
	b.minion("s2", bgCall("d1"), llmtest.Text("started"), llmtest.Text("got it"))
	b.fallback = []llmtest.Turn{llmtest.Text("deep")}
	answered(t, "A5", b.promptAsync(t, "go"))
	ms := b.session("s2")
	if ms == nil {
		t.Fatal("[A5] s2's session is gone")
	}
	kids := spawnsOf(ms.log.Entries(), "s2")
	if len(kids) != 1 {
		t.Fatalf("[A5] s2 spawned %d minion(s), want one at depth 2", len(kids))
	}
	if got := offeredNames(t, "A5", b.request(t, "A5", kids[0].Session, 1)); slices.Contains(got, "minion") {
		t.Errorf("[A5,H10] the depth-2 minion %s is offered %q, want no minion", kids[0].Session, got)
	}
}

// depthDefinitionWithholds: the built-in explore names its tools, minion not
// among them, so its depth-1 is offered no minion (BR138; PLBR138).
func depthDefinitionWithholds(t *testing.T) {
	explore := llmtest.ToolCall("c1", "minion", `{"agent":"explore","description":"look","prompt":"the task"}`)
	b := newBG(t, "BR138", Options{}, explore, llmtest.Text("started"), llmtest.Text("got it"))
	if got := depth1Offered(t, "BR138", b); slices.Contains(got, "minion") {
		t.Errorf("[BR138] the explore depth-1 is offered %q, want no minion: its definition names its tools", got)
	}
}

// depthRootSwitchGoverns: the root opens with subagents.enabled true; the
// settings then say false; a depth-1 opened after reads false itself, and is
// offered minion all the same, by its root's switch (BR138).
func depthRootSwitchGoverns(t *testing.T) {
	var enabled atomic.Bool
	enabled.Store(true)
	b := newBG(t, "BR138", Options{Settings: func(string) SessionSettings {
		return SessionSettings{Subagents: SubagentSettings{Enabled: enabled.Load()}}
	}}, bgCall("c1"), llmtest.Text("started"), llmtest.Text("got it"))
	enabled.Store(false) // after the root's start
	s2 := b.minion("s2", llmtest.Text("one"))
	release := s2.holdCall(1)
	t.Cleanup(release)
	done := b.promptAsync(t, "go")
	waitClosed(t, "BR138", s2.reached(1), "s2's first model call never began")
	if ms := b.session("s2"); ms == nil || ms.subagents.Enabled {
		t.Errorf("[BR138] s2 is open %v with its own subagents.enabled true; want it open, reading false", ms != nil)
	}
	if got := offeredNames(t, "BR138", b.request(t, "BR138", "s2", 1)); !slices.Contains(got, "minion") {
		t.Errorf("[BR138] the depth-1 opened after the settings said false is offered %q, want minion: its root's switch governs", got)
	}
	release()
	answered(t, "BR138", done)
}

// TestMinionBudget_0089: subagents.budget, checked at admission from the
// ended runs' and the running runs' spend (0089-MADR A6, H9, BR4, BR137;
// 0076-MADR R152, R377).
func TestMinionBudget_0089(t *testing.T) {
	t.Run("refuses_new", budgetRefusesNew)
	t.Run("running_finish", budgetRunningFinish)
	t.Run("unpriced_counted", budgetUnpricedCounted)
	t.Run("reconciled_counted", budgetReconciledCounted)
	t.Run("depth2_counted_once", budgetDepth2CountedOnce)                // P6 pass 5: A6, BR4
	t.Run("reconciled_once_after_failed_write", budgetReconciledOnce)    // P6 pass 5: BR137
	t.Run("reconciled_at_depth1_turn", budgetReconciledAtDepth1)         // P6 pass 6: BR137, BR4
	t.Run("reconciled_unknown_counts_unpriced", budgetReconciledUnknown) // P6 pass 6: BR137, A6
	t.Run("mixed_pricing_agrees", budgetMixedPricing)                    // P6 pass 6: A6
}

// budgetSettings are subagents.enabled with a budget of $1.
func budgetSettings(string) SessionSettings {
	return SessionSettings{Subagents: SubagentSettings{Enabled: true, Budget: "1"}}
}

// budgetFixture is a root on priced models with a budget of $1.
func budgetFixture(t *testing.T, row string) *bgFixture {
	t.Helper()
	return newBG(t, row, Options{ModelInfo: pricedInfo, Settings: budgetSettings}, llmtest.Text("ok"))
}

// spentDollars2 is a reply that spent $2 at pricedInfo's price.
func spentDollars2(text string) llmtest.Turn { return usageTurn(text, 1_000_000, 0) }

// budgetRefused is R152's refusal at $1 having spent $2.
const budgetRefused = "Minion budget ($1.00) reached: this session's minions have cost $2.00. Do the task yourself."

// budgetRefusesNew: a minion that spent $2 has ended; the next start is
// refused with R152's text and writes nothing (A6; PLA6).
func budgetRefusesNew(t *testing.T) {
	b := budgetFixture(t, "A6")
	b.minion("s2", spentDollars2("costly"))
	waitRun(t, "A6", b.startRun(t, b.root, 1))
	_, err := (&minionTask{a: b.a, parent: b.root}).Start(t.Context(), bgJob(), nil)
	if err == nil || err.Error() != budgetRefused {
		t.Errorf("[A6] the next start: %v, want %q", err, budgetRefused)
	}
	if n := len(spawnsOf(b.root.log.Entries(), string(b.root.id))); n != 1 {
		t.Errorf("[A6] %d spawn entr(ies), want the first alone", n)
	}
}

// budgetRunningFinish: a running minion's spend so far counts, so a start
// while it has spent $2 is refused; the running one finishes (A6, H9).
func budgetRunningFinish(t *testing.T) {
	b := budgetFixture(t, "A6")
	s2 := b.minion("s2", llmtest.Turn{Events: []llm.Event{llm.ToolCallDone{ID: "r1", Name: "read", Args: `{"path":"a"}`},
		llm.Usage{InputTokens: 1_000_000}, llm.Done{StopReason: llm.StopToolUse}}}, llmtest.Text("finished"))
	release := s2.holdCall(2)
	t.Cleanup(release)
	run := b.startRun(t, b.root, 1)
	waitClosed(t, "A6", s2.reached(2), "s2's second model call never began")
	_, err := (&minionTask{a: b.a, parent: b.root}).Start(t.Context(), bgJob(), nil)
	if err == nil || err.Error() != budgetRefused {
		t.Errorf("[A6,H9] a start while a running minion has spent $2: %v, want %q", err, budgetRefused)
	}
	release()
	waitRun(t, "A6", run)
	if o := run.Outcome(); o.Status != "completed" {
		t.Errorf("[A6] the running minion ended %q, want completed: it finishes", o.Status)
	}
}

// budgetUnpricedCounted: a minion on an unpriced model is not in the cost,
// and the refusal says how many there were (A6; 0076-MADR R152, R377).
func budgetUnpricedCounted(t *testing.T) {
	b := budgetFixture(t, "A6")
	b.minion("s2", spentDollars2("free"))
	job := bgJob()
	job.Model = subagent.Resolved{Ref: subagent.Ref{Provider: "p", Model: "m2"}}
	cheap, err := (&minionTask{a: b.a, parent: b.root}).Start(t.Context(), job, nil)
	if err != nil {
		t.Fatalf("[A6] the unpriced minion: %v", err)
	}
	waitRun(t, "A6", cheap)
	b.fallback = []llmtest.Turn{spentDollars2("costly")}
	waitRun(t, "A6", b.startRun(t, b.root, 1))
	_, err = (&minionTask{a: b.a, parent: b.root}).Start(t.Context(), bgJob(), nil)
	const want = "Minion budget ($1.00) reached: this session's minions have cost $2.00, and 1 more ran on an unpriced model, not counted. Do the task yourself."
	if err == nil || err.Error() != want {
		t.Errorf("[A6] the next start: %v, want %q", err, want)
	}
}

// budgetDepth2CountedOnce: budget $1; the root's foreground call starts s2,
// which spends $0.50 itself on a reply that calls a foreground depth-2 child
// spending $0.60, then reads a file. A start while s2's third model call is
// held (its running spend taken after its child's roll-up landed in its
// file), a start after both ended, and the root's first minion call after a
// reload are each refused with the cost $1.10: every run counted once, live
// and reloaded alike. s2's roll-up in the root's file still sums its child's
// (0076 R68) (A6, BR4; PLA6c, PLA6d).
func budgetDepth2CountedOnce(t *testing.T) {
	const want = "Minion budget ($1.00) reached: this session's minions have cost $1.10. Do the task yourself."
	st := newRollStore()
	b := newBG(t, "A6", Options{ModelInfo: pricedInfo, Settings: budgetSettings, Store: st}, fgCall("c1"), llmtest.Text("done"))
	s2 := b.minion("s2", llmtest.Turn{Events: []llm.Event{llm.ToolCallDone{ID: "d1", Name: "minion", Args: fgArgs},
		llm.Usage{InputTokens: 250_000}, llm.Done{StopReason: llm.StopToolUse}}}, // $0.50
		llmtest.ToolCall("r1", "read", `{"path":"a"}`), llmtest.Text("finished"))
	b.fallback = []llmtest.Turn{usageTurn("deep", 300_000, 0)} // the depth-2 child: $0.60
	release := s2.holdCall(3)
	t.Cleanup(release)
	done := b.promptAsync(t, "go")
	waitClosed(t, "A6", s2.reached(3), "s2's third model call never began")
	if _, err := (&minionTask{a: b.a, parent: b.root}).Start(t.Context(), bgJob(), nil); err == nil || err.Error() != want {
		t.Errorf("[A6,BR4] a start while s2 runs, its child ended: %v, want %q", err, want)
	}
	release()
	answered(t, "A6", done)
	if _, err := (&minionTask{a: b.a, parent: b.root}).Start(t.Context(), bgJob(), nil); err == nil || err.Error() != want {
		t.Errorf("[A6,BR4] a start after s2 and its child ended: %v, want %q", err, want)
	}
	rolls := rollUpsOf(b.root.log.Entries(), "s2")
	var costs []float64
	for _, e := range rolls {
		if e.Usage != nil {
			costs = append(costs, e.Usage.Cost.Total)
		}
	}
	// The scripted text and read replies carry a few tokens each, so the
	// cost is read in cents, as R152's refusal writes it.
	if len(costs) != 1 || len(rolls) != 1 || fmt.Sprintf("%.2f", costs[0]) != "1.10" {
		t.Errorf("[A6,R68] the root's file holds %d roll-up(s) of s2 costing %v, want one costing $1.10, its child's included", len(rolls), costs)
	}
	if err := b.a.Close(); err != nil {
		t.Fatalf("[A6] close: %v", err)
	}
	root := llmtest.NewScript(bgCall("c1"), llmtest.Text("refused"), llmtest.Text("more"))
	c := budgetReloaded(t, "A6", st, root)
	if _, err := prompt(t, c, "s1", "next"); err != nil {
		t.Fatalf("[A6] the reloaded root's prompt: %v", err)
	}
	reqs := root.Requests()
	if len(reqs) < 2 {
		t.Fatalf("[A6] the reloaded root made %d model call(s), want the call's and the one after it", len(reqs))
	}
	if got := lastToolResult(reqs[1]); got != want {
		t.Errorf("[A6,BR4] the reloaded root's first minion call answered %q, want %q, the live total", got, want)
	}
}

// crashedSpend leaves in st the files a killed process leaves: a root s1
// whose spawn of s2 has no end, and s2's own file showing $1.50 spent
// (BR137).
func crashedSpend(t *testing.T, row string, st *rollStore) {
	t.Helper()
	f := minionRoot(t, row, Options{ModelInfo: pricedInfo, Store: st, Logger: slog.New(slog.DiscardHandler)}, llmtest.Text("ok"))
	f.mu.Lock()
	f.scripts["s2"] = llmtest.NewScript(usageTurn("part", 750_000, 0)) // $1.50
	f.mu.Unlock()
	f.rootPrompt(t, row)
	job := minionJob("read")
	ms2 := f.open(t, row, f.root, job, "s2")
	if err := f.a.writeSpawn(t.Context(), f.root, job, ms2); err != nil {
		t.Fatalf("[%s] s2's spawn entry: %v", row, err)
	}
	f.prompt(t, row, "s2")
	if err := f.a.Close(); err != nil {
		t.Fatalf("[%s] close: %v", row, err)
	}
}

// budgetReloaded is a second Agent over st with a budget of $1, connected
// and initialized, its root s1 loaded and answering root's turns, any minion
// it starts answering "started anyway".
func budgetReloaded(t *testing.T, row string, st session.Store, root *llmtest.Script) *acptest.Conn {
	t.Helper()
	n := 0
	a := New(Options{Store: st, ModelInfo: pricedInfo, Models: oneProvider, Tools: minionTestTools(), Logger: slog.New(slog.DiscardHandler),
		Settings: budgetSettings, NewID: func() string { n++; return fmt.Sprintf("b%d", n) },
		Provider: func(_ *provider.ModelData, sid string, _ llm.Retry) (llm.Provider, error) {
			if sid == "s1" {
				return root, nil
			}
			return llmtest.NewScript(llmtest.Text("started anyway")), nil
		}})
	c := acptest.Connect(t, a, &acptest.Client{Allow: true})
	a.SetConnection(c.Agent)
	t.Cleanup(func() {
		if err := a.Close(); err != nil {
			t.Errorf("[%s] close: %v", row, err)
		}
	})
	if _, err := c.Client.Initialize(t.Context(), acp.InitializeRequest{ProtocolVersion: acp.ProtocolVersionNumber}); err != nil {
		t.Fatalf("[%s] initialize: %v", row, err)
	}
	loadRoot(t, row, c, rootCwd(t, st))
	return c
}

// reconciledRefused is R152's refusal at $1 having spent the reconciled
// run's $1.50.
const reconciledRefused = "Minion budget ($1.00) reached: this session's minions have cost $1.50. Do the task yourself."

// budgetReconciledCounted: a root file with an unended spawn whose own file
// shows $1.50 spent, the files a killed process leaves; loaded again with a
// budget of $1, the root's first minion call after the reconcile is refused
// with R152's text (BR137; PLBR137).
func budgetReconciledCounted(t *testing.T) {
	st := newRollStore()
	crashedSpend(t, "BR137", st)
	root := llmtest.NewScript(bgCall("c1"), llmtest.Text("refused"), llmtest.Text("more"))
	c := budgetReloaded(t, "BR137", st, root)
	if _, err := prompt(t, c, "s1", "next"); err != nil {
		t.Fatalf("[BR137] the root's prompt: %v", err)
	}
	reqs := root.Requests()
	if len(reqs) < 2 {
		t.Fatalf("[BR137] the root made %d model call(s), want the call's and the one after it", len(reqs))
	}
	if got := lastToolResult(reqs[1]); got != reconciledRefused {
		t.Errorf("[BR137] the root's first minion call after the reconcile answered %q, want %q", got, reconciledRefused)
	}
}

// budgetReconciledOnce: the files of budgetReconciledCounted, loaded again;
// the first prompt's reconcile has its roll-up's write refused, so s2's spawn
// stays unended; the second prompt's reconcile writes it. The root's first
// minion call after it is refused with the cost $1.50: the run is counted
// once, as the root's file holds it, not once for each attempt (BR137, A6,
// BR4; PLBR137c).
func budgetReconciledOnce(t *testing.T) {
	st := newRollStore()
	crashedSpend(t, "BR137", st)
	st.set(func(e session.Entry) bool { _, roll := markOf(e); return roll }, "")
	root := llmtest.NewScript(llmtest.Text("first"), bgCall("c1"), llmtest.Text("refused"), llmtest.Text("more"))
	c := budgetReloaded(t, "BR137", st, root)
	if _, err := prompt(t, c, "s1", "first"); err != nil {
		t.Fatalf("[BR137] the root's first prompt: %v", err)
	}
	if n := len(rollUpsOf(storedEntries(t, st, "s1"), "s2")); n != 0 {
		t.Fatalf("[BR137] the root's file holds %d roll-up(s) of s2 after the refused write, want none", n)
	}
	st.set(nil, "")
	if _, err := prompt(t, c, "s1", "next"); err != nil {
		t.Fatalf("[BR137] the root's second prompt: %v", err)
	}
	if n := len(rollUpsOf(storedEntries(t, st, "s1"), "s2")); n != 1 {
		t.Errorf("[BR137] the root's file holds %d roll-up(s) of s2 after the second prompt, want one", n)
	}
	reqs := root.Requests()
	if len(reqs) < 3 {
		t.Fatalf("[BR137] the root made %d model call(s), want the first prompt's, the call's and the one after it", len(reqs))
	}
	if got := lastToolResult(reqs[2]); got != reconciledRefused {
		t.Errorf("[BR137] the root's first minion call after the second reconcile answered %q, want %q: the run counted once", got, reconciledRefused)
	}
}

// depth1Refused is R152's refusal at $1 having spent the depth-2 run's
// $1.20.
const depth1Refused = "Minion budget ($1.00) reached: this session's minions have cost $1.20. Do the task yourself."

// leftDepth2 leaves in st what a killed process leaves of depth-2 run id
// under minion parent: id's own file showing $1.20 spent, and its spawn in
// parent's file with no roll-up or end after it. No session of id is open in
// this process (BR137).
func leftDepth2(t *testing.T, row string, st session.Store, parent *liveSession, id string) {
	t.Helper()
	ctx := t.Context()
	l, err := st.Create(ctx, session.Header{Type: "session", ID: session.ID(id), Cwd: parent.cwd, ParentSession: string(parent.id),
		Unknown: session.MinionMark})
	if err != nil {
		t.Fatalf("[%s] %s's file: %v", row, id, err)
	}
	spent := session.Entry{Type: session.TypeUsage, ID: "u1", Kind: "turn",
		Usage: &session.Usage{Input: 600_000, TotalTokens: 600_000, Cost: session.Cost{Total: 1.2}}}
	if err := l.Append(ctx, spent); err != nil {
		t.Fatalf("[%s] %s's spend: %v", row, id, err)
	}
	if err := l.Close(); err != nil {
		t.Fatalf("[%s] close %s's file: %v", row, id, err)
	}
	sp, err := customEntry(customMinion, minionSpawn{Call: "d1", Parent: string(parent.id), Session: id, Agent: "general", Provider: "p", Model: "m"})
	if err == nil {
		err = parent.append(ctx, time.Now(), sp)
	}
	if err != nil {
		t.Fatalf("[%s] %s's spawn in %s's file: %v", row, id, parent.id, err)
	}
}

// budgetReconciledAtDepth1: budget $1; minion s2's file holds an unended
// spawn of depth-2 run s9, whose own file shows $1.20 spent and whose session
// is not open, as a restart leaves a roll-up write that failed. s2's turn
// reconciles s9 into s2's file. A start after that turn is refused with the
// cost $1.20: the live tree counts s9 once, though s2's own spend leaves it out
// (A6). Once s2's roll-up is in the root's file, as its end writes it, the
// root's first minion call after a reload is refused with the same cost
// (BR137, BR4; PLBR137d).
func budgetReconciledAtDepth1(t *testing.T) {
	st := newRollStore()
	b := newBG(t, "BR137", Options{ModelInfo: pricedInfo, Settings: budgetSettings, Store: st}, llmtest.Text("ok"))
	b.minion("s2", llmtest.Text("checked"))
	job := minionJob("read")
	ms2 := b.open(t, "BR137", b.root, job, "s2")
	if err := b.a.writeSpawn(t.Context(), b.root, job, ms2); err != nil {
		t.Fatalf("[BR137] s2's spawn entry: %v", err)
	}
	leftDepth2(t, "BR137", st, ms2, "s9")
	if _, err := b.directTurn(t.Context(), "s2", "the task"); err != nil {
		t.Fatalf("[BR137] s2's turn: %v", err)
	}
	if n := len(rollUpsOf(ms2.log.Entries(), "s9")); n != 1 {
		t.Fatalf("[BR137] s2's file holds %d roll-up(s) of s9 after s2's turn, want one", n)
	}
	if _, err := (&minionTask{a: b.a, parent: b.root}).Start(t.Context(), bgJob(), nil); err == nil || err.Error() != depth1Refused {
		t.Errorf("[BR137,BR4] a start after s2's turn reconciled s9: %v, want %q: the live tree counts s9 once", err, depth1Refused)
	}
	if !b.a.writeRollUp(t.Context(), b.root, b.a.runRollUp(b.root, ms2, "general", false), "completed", -1) {
		t.Fatal("[BR137] s2's roll-up was not written into the root's file")
	}
	if err := b.a.Close(); err != nil {
		t.Fatalf("[BR137] close: %v", err)
	}
	root := llmtest.NewScript(bgCall("c1"), llmtest.Text("refused"), llmtest.Text("more"))
	c := budgetReloaded(t, "BR137", st, root)
	if _, err := prompt(t, c, "s1", "next"); err != nil {
		t.Fatalf("[BR137] the reloaded root's prompt: %v", err)
	}
	reqs := root.Requests()
	if len(reqs) < 2 {
		t.Fatalf("[BR137] the reloaded root made %d model call(s), want the call's and the one after it", len(reqs))
	}
	if got := lastToolResult(reqs[1]); got != depth1Refused {
		t.Errorf("[BR137,BR4] the reloaded root's first minion call answered %q, want %q, the live total", got, depth1Refused)
	}
}

// budgetReconciledUnknown: a priced roll-up that sums a child's roll-up of
// unknown cost keeps its cost unknown (0076 R377); the reconcile's spendOf
// counts its known part, its own $0.50, and one unpriced run, the same spend
// a reload's rolledSpend reads from its entry (BR137, A6; PLBR137e).
func budgetReconciledUnknown(t *testing.T) {
	child, _ := rollUp{id: "s3", agent: "general", provider: "p", model: "m2"}.entry()
	own := session.Entry{Type: session.TypeUsage, ID: "u1", Kind: "turn", Usage: &session.Usage{Input: 250_000, Cost: session.Cost{Total: 0.5}}}
	r := rollUp{id: "s2", agent: "general", provider: "p", model: "m", entries: []session.Entry{own, child}, priced: true}
	e, _ := r.entry()
	if _, unknown := usageFlags(e.Usage); !unknown || e.Usage.Cost.Total != 0 {
		t.Fatalf("[R377] the roll-up's costUnknown %v, cost %v; want true, 0", unknown, e.Usage.Cost.Total)
	}
	got := spendOf(r)
	if !near(got.Cost, 0.5) || got.Unpriced != 1 {
		t.Errorf("[BR137,A6] the reconcile's spend of a priced roll-up of unknown cost: $%v with %d unpriced, want $0.50 with 1", got.Cost, got.Unpriced)
	}
	if back := rolledSpend([]session.Entry{e}); !near(back.Cost, got.Cost) || back.Unpriced != got.Unpriced {
		t.Errorf("[BR137,A6] a reload reads its entry as $%v with %d unpriced, the reconcile as $%v with %d: want them equal", back.Cost, back.Unpriced, got.Cost, got.Unpriced)
	}
}

// mixedRefused is R152's refusal at $1 having spent the known $1.20, with one
// run on an unpriced model.
const mixedRefused = "Minion budget ($1.00) reached: this session's minions have cost $1.20, and 1 more ran on an unpriced model, not counted. Do the task yourself."

// mixedCase is one mixed-pricing case: the depth-1's model and its child's
// (pricedInfo prices m at $2 a million input tokens, not m2), the input
// tokens the depth-1 spends on its reply that starts the child and on the one
// after the child ended, and those the child spends. The depth-1's spend
// before the child starts stays under the budget, so the child is admitted.
type mixedCase struct {
	parent, child                 string
	parentIn1, parentIn2, childIn int64
}

// budgetMixedPricing: a depth-1 and its depth-2 child on models of which one
// is priced are counted at the known cost and one unpriced run, live, after
// the end, after a reload and after a reconcile (A6; 0076 R377; PLA6e,
// PLA6f).
func budgetMixedPricing(t *testing.T) {
	t.Run("priced_parent_unpriced_child", func(t *testing.T) { budgetMixed(t, mixedCase{"m", "m2", 100_000, 500_000, 300_000}) })
	t.Run("unpriced_parent_priced_child", func(t *testing.T) { budgetMixed(t, mixedCase{"m2", "m", 100_000, 200_000, 600_000}) })
}

// spendingCall is a reply that calls tool name with args having spent in
// input tokens.
func spendingCall(id, name, args string, in int64) llmtest.Turn {
	return llmtest.Turn{Events: []llm.Event{llm.ToolCallDone{ID: id, Name: name, Args: args}, llm.Usage{InputTokens: in},
		llm.Done{StopReason: llm.StopToolUse}}}
}

// onModel is a foreground minion call's arguments naming model.
func onModel(model string) string {
	return `{"description":"look","prompt":"the task","background":false,"model":"p/` + model + `"}`
}

// budgetMixed: budget $1; the root's foreground call starts s2 on c.parent,
// whose first reply spends c.parentIn1 and calls a foreground depth-2 child
// on c.child that spends c.childIn, and whose second reply spends c.parentIn2
// and reads a file. A start while s2's third model call is held, a start
// after both ended, the root's first minion call after a reload, and the
// root's first minion call after a reconcile of the files a killed process
// leaves of the same runs, are each refused with the cost $1.20 and one
// unpriced run.
func budgetMixed(t *testing.T, c mixedCase) {
	st := newRollStore()
	b := newBG(t, "A6", Options{ModelInfo: pricedInfo, Settings: budgetSettings, Store: st},
		llmtest.ToolCall("c1", "minion", onModel(c.parent)), llmtest.Text("done"))
	s2 := b.minion("s2", spendingCall("d1", "minion", onModel(c.child), c.parentIn1),
		spendingCall("r1", "read", `{"path":"a"}`, c.parentIn2), llmtest.Text("finished"))
	b.fallback = []llmtest.Turn{usageTurn("deep", c.childIn, 0)} // the depth-2 child
	release := s2.holdCall(3)
	t.Cleanup(release)
	done := b.promptAsync(t, "go")
	waitClosed(t, "A6", s2.reached(3), "s2's third model call never began")
	if ms := b.session("s2"); ms == nil {
		t.Fatal("[A6] s2's session is gone")
	} else if kids := spawnsOf(ms.log.Entries(), "s2"); len(kids) != 1 || kids[0].Model != c.child {
		t.Fatalf("[A6] s2 spawned %+v, want one child on %s; its call answered %q", kids, c.child, lastToolResult(b.request(t, "A6", "s2", 2)))
	}
	if _, err := (&minionTask{a: b.a, parent: b.root}).Start(t.Context(), bgJob(), nil); err == nil || err.Error() != mixedRefused {
		t.Errorf("[A6] live, a start while s2 runs, its child ended: %v, want %q", err, mixedRefused)
	}
	release()
	answered(t, "A6", done)
	if _, err := (&minionTask{a: b.a, parent: b.root}).Start(t.Context(), bgJob(), nil); err == nil || err.Error() != mixedRefused {
		t.Errorf("[A6] after the end, a start: %v, want %q", err, mixedRefused)
	}
	if err := b.a.Close(); err != nil {
		t.Fatalf("[A6] close: %v", err)
	}
	reloadedRefusal(t, "after a reload", st)
	crashed := newRollStore()
	crashedMixed(t, crashed, c)
	reloadedRefusal(t, "after a reconcile", crashed)
}

// reloadedRefusal loads root s1 of st again with a budget of $1 and asserts
// that its first minion call, after its prompt's reconcile, is refused with
// mixedRefused.
func reloadedRefusal(t *testing.T, when string, st session.Store) {
	t.Helper()
	root := llmtest.NewScript(bgCall("c1"), llmtest.Text("refused"), llmtest.Text("more"))
	c := budgetReloaded(t, "A6", st, root)
	if _, err := prompt(t, c, "s1", "next"); err != nil {
		t.Fatalf("[A6] %s, the root's prompt: %v", when, err)
	}
	reqs := root.Requests()
	if len(reqs) < 2 {
		t.Fatalf("[A6] %s, the root made %d model call(s), want the call's and the one after it", when, len(reqs))
	}
	if got := lastToolResult(reqs[1]); got != mixedRefused {
		t.Errorf("[A6,R377] %s, the root's first minion call answered %q, want %q, the live total", when, got, mixedRefused)
	}
}

// crashedMixed leaves in st the files a killed process leaves of c's runs: a
// root s1 whose spawn of s2, on c.parent, has no end; s2's own file showing
// its spend of c.parentIn1 and c.parentIn2, and the roll-up and end of its child s3, on
// c.child, that spent c.childIn.
func crashedMixed(t *testing.T, st *rollStore, c mixedCase) {
	t.Helper()
	f := minionRoot(t, "A6", Options{ModelInfo: pricedInfo, Store: st, Logger: slog.New(slog.DiscardHandler)}, llmtest.Text("ok"))
	f.mu.Lock()
	f.scripts["s2"] = llmtest.NewScript(usageTurn("part", c.parentIn1+c.parentIn2, 0))
	f.mu.Unlock()
	f.rootPrompt(t, "A6")
	job := minionJob("read")
	job.Model.Ref.Model = c.parent
	ms2 := f.open(t, "A6", f.root, job, "s2")
	if err := f.a.writeSpawn(t.Context(), f.root, job, ms2); err != nil {
		t.Fatalf("[A6] s2's spawn entry: %v", err)
	}
	f.prompt(t, "A6", "s2")
	childPriced := pricedInfo(nil, "p", c.child).Priced
	spent := session.Usage{Input: c.childIn, TotalTokens: c.childIn}
	if childPriced {
		spent.Cost.Total = float64(c.childIn) * 2 / 1_000_000
	}
	roll, _ := rollUp{id: "s3", agent: "general", provider: "p", model: c.child, priced: childPriced,
		entries: []session.Entry{{Type: session.TypeUsage, ID: "u1", Kind: "turn", Usage: &spent}}}.entry()
	end, err := customEntry(customMinionEnd, minionEnd{Session: "s3", Status: "completed"})
	for _, e := range []session.Entry{roll, end} {
		if err == nil {
			err = ms2.append(t.Context(), time.Now(), e)
		}
	}
	if err != nil {
		t.Fatalf("[A6] s3's roll-up and end in s2's file: %v", err)
	}
	if err := f.a.Close(); err != nil {
		t.Fatalf("[A6] close: %v", err)
	}
}

// TestBatch_0089: a batch of minion calls through acpserver (0089-MADR T6,
// DF5, DF1, W4, MR14).
func TestBatch_0089(t *testing.T) {
	t.Run("consumer_stops", func(t *testing.T) {
		t.Run("halt_order", batchHaltOrder)
		t.Run("minion_halts_its_batch", batchMinionHalts)
	})
	t.Run("mcp_state_changes_mid_batch", batchMCPMidBatch)
}

// haltSeen is one CauseHalt stop the tree's onStop saw, and whether the
// stopped run's held model call had already been ended by its context.
type haltSeen struct {
	id, cause string
	ended     bool
}

// heldMinions makes each minion whose turn is claimed, under parent when set,
// hold its first model call until it is let go, or its context ends: one by
// its id (let, which, called before that minion's claim, lets it go at the
// claim), or all (release). held is minion id's model once its turn is
// claimed, nil before.
func heldMinions(t *testing.T, b *bgFixture, parent string) (let func(id string), release func(), held func(id string) *probe) {
	t.Helper()
	var mu sync.Mutex
	lets := map[string]func(){}
	probes := map[string]*probe{}
	early := map[string]bool{} // let before the claim
	released := false          // after release, a minion claimed later is not held
	b.a.beforeMinionClaim = func(ms *liveSession) {
		if parent != "" && (ms.minion == nil || string(ms.minion.parent.id) != parent) {
			return
		}
		id := string(ms.id)
		p := b.minion(id, llmtest.Text("done"))
		l := p.holdCall(1)
		mu.Lock()
		lets[id], probes[id] = l, p
		late := released || early[id]
		mu.Unlock()
		if late {
			l()
		}
	}
	let = func(id string) {
		mu.Lock()
		l := lets[id]
		if l == nil {
			early[id] = true
		}
		mu.Unlock()
		if l != nil {
			l()
		}
	}
	release = func() {
		mu.Lock()
		defer mu.Unlock()
		released = true
		for _, l := range lets {
			l()
		}
	}
	held = func(id string) *probe {
		mu.Lock()
		defer mu.Unlock()
		return probes[id]
	}
	t.Cleanup(release)
	return let, release, held
}

// spawnOfCall is the id of the minion parent's call started, from entries'
// spawn entries, or "".
func spawnOfCall(entries []session.Entry, parent, call string) string {
	for _, sp := range spawnsOf(entries, parent) {
		if sp.Call == call {
			return sp.Session
		}
	}
	return ""
}

// haltHooks records every stop with its cause, and for a CauseHalt stop
// whether that run's held call had ended; b is read when a stop comes.
func haltHooks(b *atomic.Pointer[bgFixture], mu *sync.Mutex, seen *[]haltSeen) *subagent.Hooks {
	return &subagent.Hooks{OnStop: func(id string, c subagent.Cause, _ bool) {
		ended := false
		if f := b.Load(); f != nil && c == subagent.CauseHalt {
			ended = chanClosed(f.probeOf(id).cancelled(1))
		}
		mu.Lock()
		*seen = append(*seen, haltSeen{id: id, cause: causeLabel(c), ended: ended})
		mu.Unlock()
	}}
}

// batchHaltOrder: the root's reply is [c1 foreground, c2 foreground, c3
// foreground, c4 background], each minion's model call held. c4's result
// appends; once c1's and c2's runs are in their held calls, c3's is let go and
// its result fails to append, so the turn's consumer stops. The halt records
// CauseHalt on c1's and c2's runs, before their contexts end and so before
// their waits return, and on no other run (c3's returned, c4's is background)
// and not on the halting turn; c1's and c2's runs end cancelled; the turn's
// error answers once c4's run ends (T6, DF5, MR14; PLT6).
func batchHaltOrder(t *testing.T) {
	st := newRollStore()
	st.failAppend = func(e session.Entry) bool { return e.Message != nil && e.Message.ToolCallID == "c3" }
	var bp atomic.Pointer[bgFixture]
	var mu sync.Mutex
	var seen []haltSeen
	b := newBG(t, "T6", Options{Store: st, treeHooks: haltHooks(&bp, &mu, &seen)},
		replyOf(minionCallOf("c1", true), minionCallOf("c2", true), minionCallOf("c3", true), minionCallOf("c4", false)),
		llmtest.Text("never"))
	bp.Store(b)
	var waitMu sync.Mutex
	waited := map[string]string{} // each wait's result, by call, at the seam afterMinionWait (T6's report)
	b.a.afterMinionWait = func(call string, res tool.Result) {
		waitMu.Lock()
		waited[call] = res.Text()
		waitMu.Unlock()
	}
	let, release, held := heldMinions(t, b, "")
	done := b.promptAsync(t, "go")
	root := string(b.root.id)
	spin(func() bool { return len(spawnsOf(b.root.log.Entries(), root)) == 4 })
	entries := b.root.log.Entries()
	fgIDs := []string{spawnOfCall(entries, root, "c1"), spawnOfCall(entries, root, "c2")}
	third := spawnOfCall(entries, root, "c3")
	if slices.Contains(fgIDs, "") || third == "" || len(spawnedIDs(entries, root, false)) != 1 {
		t.Fatalf("[T6] the batch's spawns %+v, want c1 to c3 in the foreground and c4 in the background", spawnsOf(entries, root))
	}
	for _, id := range fgIDs {
		spin(func() bool { return held(id) != nil })
		waitClosed(t, "T6", held(id).reached(1), id+"'s model call never began")
	}
	let(third)
	spin(func() bool {
		mu.Lock()
		defer mu.Unlock()
		n := 0
		for _, s := range seen {
			if s.cause == "CauseHalt" {
				n++
			}
		}
		return n >= 2
	})
	mu.Lock()
	got := slices.Clone(seen)
	mu.Unlock()
	for _, s := range got {
		switch {
		case s.cause != "CauseHalt":
			t.Errorf("[T6] onStop recorded %s's stop with cause %s, want CauseHalt alone: %+v", s.id, s.cause, got)
		case !slices.Contains(fgIDs, s.id):
			t.Errorf("[T6] CauseHalt was recorded on %s, which is not a foreground run of the batch (%v): %+v", s.id, fgIDs, got)
		case s.ended:
			t.Errorf("[T6,MR14] %s's held call had ended when its signal closed with CauseHalt, want the stop before its context", s.id)
		}
	}
	for _, id := range fgIDs {
		b.endedWith(t, "T6", id, statusCancelled)
	}
	release()
	if r := <-done; r.err == nil {
		t.Errorf("[T6,T3] the root's prompt answered %q with no error, want the append's failure", r.resp.StopReason)
	}
	// Each halted wait returned before the join, so before the prompt answered.
	waitMu.Lock()
	defer waitMu.Unlock()
	for _, call := range []string{"c1", "c2"} {
		text, ok := waited[call]
		switch {
		case !ok:
			t.Errorf("[T6] %s's wait returned no result at afterMinionWait", call)
		case !strings.Contains(text, `status="cancelled"`) || !strings.Contains(text, haltedLine) || strings.Contains(text, userCancelLine):
			t.Errorf("[T6] %s's halted run's report is %q, want status cancelled with %q, not the user's cancel line", call, text, haltedLine)
		}
	}
}

// haltedLine is T6's status line in a halted run's report; userCancelLine,
// the user's cancel's (0076 R24).
const (
	haltedLine     = "Stopped because the parent's turn ended with an error."
	userCancelLine = "Cancelled by the user."
)

// batchMinionHalts: a depth-1 minion s2, offered minion, replies [d1
// foreground, d2 background], each child's model call held; d2's result fails
// to append in s2's file, so s2's own batch's consumer stops. s2 ends failed
// with its error, not cancelled: its own signal is not closed; its foreground
// child ends cancelled by CauseHalt (T6; PLT6b).
func batchMinionHalts(t *testing.T) {
	st := newRollStore()
	st.failAppend = func(e session.Entry) bool { return e.Message != nil && e.Message.ToolCallID == "d2" }
	var bp atomic.Pointer[bgFixture]
	var mu sync.Mutex
	var seen []haltSeen
	b := newBG(t, "T6", Options{Store: st, treeHooks: haltHooks(&bp, &mu, &seen)}, llmtest.Text("ok"))
	bp.Store(b)
	b.minion("s2", replyOf(minionCallOf("d1", true), minionCallOf("d2", false)), llmtest.Text("never"))
	_, release, _ := heldMinions(t, b, "s2")
	job := bgJob()
	job.Tools, job.ParentCall = []string{"read", "minion"}, ""
	job.Request.Description = "look"
	started, err := (&minionTask{a: b.a, parent: b.root}).Start(t.Context(), job, nil)
	if err != nil {
		t.Fatalf("[T6] start s2: %v", err)
	}
	run := started.(*minionRun)
	spin(func() bool {
		mu.Lock()
		defer mu.Unlock()
		return slices.ContainsFunc(seen, func(s haltSeen) bool { return s.cause == "CauseHalt" })
	})
	release()
	waitRun(t, "T6", run)
	ms := b.session("s2")
	if ms == nil {
		t.Fatal("[T6] s2's session is gone")
	}
	fgIDs := spawnedIDs(ms.log.Entries(), "s2", true)
	if len(fgIDs) != 1 {
		t.Fatalf("[T6] s2 spawned %v in the foreground, want one", fgIDs)
	}
	mu.Lock()
	got := slices.Clone(seen)
	mu.Unlock()
	for _, s := range got {
		if s.cause == "CauseHalt" && s.id != fgIDs[0] {
			t.Errorf("[T6] CauseHalt was recorded on %s, want only s2's foreground child %s: %+v", s.id, fgIDs[0], got)
		}
	}
	if o := run.Outcome(); o.Status != statusFailed || o.Err == nil || o.Err.Error() == errInternal.Error() {
		t.Errorf("[T6] s2, whose own batch's consumer stopped, ended %q (%v), want failed with its error", o.Status, o.Err)
	}
	b.untracked(t, fgIDs[0])
	if got := endStatuses(ms.log.Entries(), fgIDs[0]); !slices.Equal(got, []string{string(statusCancelled)}) {
		t.Errorf("[T6] s2's file holds the end(s) %q of its foreground child %s, want one, cancelled", got, fgIDs[0])
	}
}

// batchMCPMidBatch is DF1's and W4's leg: Phase A, where each minion start
// reads its parent's tools and so the root's MCP state, runs on the loop
// goroutine, one start after another; and an MCP failure that comes after the
// root's turnTools is made visible by the batch, not before it. Run with
// -race -count=50 (DF1, W4; PLDF1).
func batchMCPMidBatch(t *testing.T) {
	t.Run("phase_a_on_loop_goroutine", batchPhaseAOnLoop)
	t.Run("failure_made_visible_in_batch", batchMCPFailureInBatch)
}

// batchPhaseAOnLoop: the root's reply is three background minion calls; the
// first admission into the root's tree is held at the tree's hook
// afterAdmit, inside c1's start. Once the bubble is still, no other call of
// the batch has been admitted: the next start waits for c1's, on the loop
// goroutine (DF1; PLDF1).
func batchPhaseAOnLoop(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		held := make(chan struct{})
		var heldOnce sync.Once
		let := func() { heldOnce.Do(func() { close(held) }) }
		t.Cleanup(let)
		var mu sync.Mutex
		var admitted []string // the runs admitted, in order
		hooks := &subagent.Hooks{AfterAdmit: func(id string) {
			mu.Lock()
			admitted = append(admitted, id)
			first := len(admitted) == 1
			mu.Unlock()
			if first {
				<-held
			}
		}}
		b := newBG(t, "DF1", Options{treeHooks: hooks}, replyOf(minionCallOf("c1", false), minionCallOf("c2", false),
			minionCallOf("c3", false)), llmtest.Text("started"), llmtest.Text("got them"), llmtest.Text("more"), llmtest.Text("again"))
		done := b.promptAsync(t, "go")
		synctest.Wait()
		mu.Lock()
		got := slices.Clone(admitted)
		mu.Unlock()
		if len(got) != 1 {
			t.Errorf("[DF1] while c1's admission was held the batch admitted %q, want one run: Phase A runs on the loop goroutine", got)
		}
		let()
		answered(t, "DF1", done)
		mu.Lock()
		n := len(admitted)
		mu.Unlock()
		if n != 3 {
			t.Errorf("[DF1] the batch admitted %d run(s) in all, want 3", n)
		}
	})
}

// batchMCPFailureInBatch: the root's MCP server, an HTTP endpoint that holds
// its first request until the test lets it go and then refuses it, is still
// connecting when the root's turn reads its tools; while the root's model
// call is held the server fails. No warning of it is logged before the batch;
// the batch's three minion starts, whose tools read the root's MCP state on
// the loop goroutine, make it visible (W4, DF1).
func batchMCPFailureInBatch(t *testing.T) {
	gate := make(chan struct{})
	var gateOnce sync.Once
	let := func() { gateOnce.Do(func() { close(gate) }) }
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		<-gate
		http.Error(w, "the server failed", http.StatusInternalServerError)
	}))
	t.Cleanup(srv.Close)
	t.Cleanup(let) // runs first: the held handler returns before the server closes
	cfg := writeMCP(t, fileServer{name: "fx", Type: "http", URL: srv.URL})
	logs := &syncBuffer{}
	b := newBG(t, "DF1", Options{MCP: MCPOptions{Config: cfg}, Logger: slog.New(slog.NewTextHandler(logs, nil)),
		Settings: func(string) SessionSettings {
			return SessionSettings{MCPStartupWait: time.Nanosecond, Subagents: SubagentSettings{Enabled: true}}
		}},
		replyOf(minionCallOf("c1", false), minionCallOf("c2", false), minionCallOf("c3", false)), llmtest.Text("started"),
		llmtest.Text("got them"), llmtest.Text("more"), llmtest.Text("again"))
	release := b.rootModel().holdCall(1)
	t.Cleanup(release)
	done := b.promptAsync(t, "go")
	waitClosed(t, "DF1", b.rootModel().reached(1), "the root's first model call never began")
	let()
	failed := func() bool {
		for _, s := range b.root.mcp.m.Statuses() {
			if s.Name == "fx" && s.State == mcpclient.StateFailed {
				return true
			}
		}
		return false
	}
	spin(failed)
	if n := len(logLines(logs, "server needs attention")); n != 0 {
		t.Errorf("[W4] %d warning(s) of the failed server before the batch, want none: it failed after the root's turnTools", n)
	}
	release()
	answered(t, "DF1", done)
	if !b.root.mcp.reported["fx"] {
		t.Errorf("[DF1,W4] the root's MCP state does not hold the failed server as reported after the batch")
	}
	if n := len(logLines(logs, "server needs attention")); n == 0 {
		t.Errorf("[W4] no warning of the failed server after the batch, want the batch's starts to make it visible")
	}
}
