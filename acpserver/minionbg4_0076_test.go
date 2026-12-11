package acpserver

import (
	"log/slog"
	"strings"
	"testing"

	acp "github.com/maccavelli/acp-go-sdk2"

	"github.com/maccavelli/gobble-cli/acpclient/acptest"
	"github.com/maccavelli/gobble-cli/jsonx"
	"github.com/maccavelli/gobble-cli/llm"
	"github.com/maccavelli/gobble-cli/llm/llmtest"
	"github.com/maccavelli/gobble-cli/llm/provider"
	"github.com/maccavelli/gobble-cli/session"
	"github.com/maccavelli/gobble-cli/subagent"
)

// reopenBG is a second Agent over st, its sessions answering from root,
// connected and initialized, its outer client given.
func reopenBG(t *testing.T, row string, st session.Store, logs *syncBuffer, root *probe) (*Agent, *acptest.Conn, *acptest.Client) {
	t.Helper()
	n := 0
	a := New(Options{Store: st, ModelInfo: pricedInfo, Models: oneProvider, Logger: slog.New(slog.NewTextHandler(logs, nil)),
		NewID:    func() string { n++; return "b" + string(rune('0'+n)) },
		Provider: func(*provider.ModelData, string, llm.Retry) (llm.Provider, error) { return root, nil }})
	client := &acptest.Client{Allow: true}
	c := acptest.Connect(t, a, client)
	a.SetConnection(c.Agent)
	t.Cleanup(func() {
		if err := a.Close(); err != nil {
			t.Errorf("[%s] close: %v", row, err)
		}
	})
	if _, err := c.Client.Initialize(t.Context(), acp.InitializeRequest{ProtocolVersion: acp.ProtocolVersionNumber}); err != nil {
		t.Fatalf("[%s] initialize: %v", row, err)
	}
	return a, c, client
}

// undeliveredFirst is a first process over st whose root left a finished
// minion's report, s2's, undelivered: the minion ended while the root ran
// another call, and the turn was cancelled before its next poll. Its Agent is
// closed.
func undeliveredFirst(t *testing.T, row string, st *rollStore) *bgFixture {
	t.Helper()
	b := newBG(t, row, Options{Store: st, Logger: slog.New(slog.DiscardHandler)}, replyOf([3]string{"c1", "minion", `{"description":"look","prompt":"the task"}`},
		[3]string{"h1", "hold", `{}`}), llmtest.Text("never"))
	b.minion("s2", llmtest.Text("found it"))
	done := b.promptAsync(t, "go")
	<-b.hold.entered
	spin(func() bool { return b.root.inbox.Pending() == 1 })
	b.cancelRoot(t, row)
	if r := answered(t, row, done); r.resp.StopReason != acp.StopReasonCancelled {
		t.Fatalf("[%s] the first process's turn ended %q, want cancelled", row, r.resp.StopReason)
	}
	if err := b.a.Close(); err != nil {
		t.Fatalf("[%s] close: %v", row, err)
	}
	return b
}

// countIn is how often marker is in req's messages' text.
func countIn(req *llm.Request, marker string) int {
	return strings.Count(strings.Join(requestTexts(req), "\n"), marker)
}

// bgSpawn is a background run's spawn entry in parent's file.
func bgSpawn(t *testing.T, parent, id, agent string) session.Entry {
	t.Helper()
	e, err := customEntry(customMinion, minionSpawn{Call: "c-" + id, Parent: parent, Session: id, Agent: agent, Provider: "p", Model: "m",
		Description: "look", Background: true})
	if err != nil {
		t.Fatal(err)
	}
	return e
}

// An undelivered report enters the next prompt of a loaded session, once
// (R130, R428).
func persistedDelivered(once bool) func(*testing.T) {
	return func(t *testing.T) {
		st := newRollStore()
		undeliveredFirst(t, "R130", st)
		root := newProbe(llmtest.Text("again"), llmtest.Text("again too"))
		_, c, _ := reopenBG(t, "R130", st, &syncBuffer{}, root)
		loadRoot(t, "R130", c, rootCwd(t, st))
		if _, err := prompt(t, c, "s1", "next"); err != nil {
			t.Fatalf("[R130] prompt: %v", err)
		}
		if got := reportsIn(root.Requests()[0]); len(got) != 1 || !strings.Contains(got[0], "found it") {
			t.Errorf("[R130] the next prompt's first request holds the reports %q, want the minion's", got)
		}
		if !once {
			return
		}
		if _, err := prompt(t, c, "s1", "and again"); err != nil {
			t.Fatalf("[R130] second prompt: %v", err)
		}
		if n := countIn(root.Requests()[1], "found it"); n != 1 {
			t.Errorf("[R130] the second prompt's request holds the report %d time(s), want once: it was delivered", n)
		}
	}
}

// A foreground run writes no report entry: its tool result is its report
// (R413).
func persistedForegroundNoReport(t *testing.T) {
	b := newBG(t, "R413", Options{}, minionCall("c1", ""), llmtest.Text("ok"))
	b.minion("s2", llmtest.Text("found it"))
	if _, err := prompt(t, b.c, b.root.id, "go"); err != nil {
		t.Fatalf("[R413] %v", err)
	}
	if got := b.reports(); len(got) != 0 {
		t.Errorf("[R413] a foreground run wrote %d report entr(ies)", len(got))
	}
	if got := lastToolResult(b.request(t, "R413", "s1", 2)); !strings.Contains(got, "found it") {
		t.Errorf("[R413] the call's result %q, want the report", got)
	}
}

// A background run writes its report before its roll-up and end (R414).
func persistedReportBeforeRollUp(t *testing.T) {
	b := newBG(t, "R414", Options{}, bgCall("c1"), llmtest.Text("ok"), llmtest.Text("done"))
	b.minion("s2", llmtest.Text("found it"))
	if _, err := prompt(t, b.c, b.root.id, "go"); err != nil {
		t.Fatalf("[R414] %v", err)
	}
	at := map[string]int{}
	for i, e := range b.root.log.Entries() {
		switch e.CustomType {
		case customMinion:
			at["spawn"] = i
		case customMinionOpened:
			at["opened"] = i
		case customMinionReport:
			at["report"] = i
		case customMinionEnd:
			at["end"] = i
		default:
			if m, ok := markOf(e); ok && m.Session == "s2" {
				at["rollup"] = i
			}
		}
	}
	if at["spawn"] >= at["opened"] || at["opened"] >= at["report"] || at["report"] >= at["rollup"] || at["rollup"] >= at["end"] {
		t.Errorf("[R414,R415] entries at %v, want the spawn, the opened mark, the report, the roll-up, then the end", at)
	}
}

// A spawn with a report and no end is ended at the next live prompt with the
// report's status, not interrupted (R414).
func persistedReconciledEnd(t *testing.T) {
	st := newRollStore()
	b := newBG(t, "R414", Options{Store: st, Logger: slog.New(slog.DiscardHandler)}, bgCall("c1"), llmtest.Text("ok"), llmtest.Text("done"))
	b.minion("s2", llmtest.Text("found it"))
	st.set(func(e session.Entry) bool { _, ok := markOf(e); return ok }, "") // the roll-up is lost, so no end follows
	if _, err := prompt(t, b.c, b.root.id, "go"); err != nil {
		t.Fatalf("[R414] %v", err)
	}
	if err := b.a.Close(); err != nil {
		t.Fatal(err)
	}
	st.set(nil, "")
	if es := storedEntries(t, st, "s1"); len(unended(es)) != 1 || len(customs[minionReport](es, customMinionReport)) != 1 {
		t.Fatalf("[R414] the first process left %d unended spawn(s) and %d report(s), want 1 and 1", len(unended(es)), len(customs[minionReport](es, customMinionReport)))
	}
	root := newProbe(llmtest.Text("again"))
	_, c, _ := reopenBG(t, "R414", st, &syncBuffer{}, root)
	loadRoot(t, "R414", c, rootCwd(t, st))
	if _, err := prompt(t, c, "s1", "next"); err != nil {
		t.Fatalf("[R414] %v", err)
	}
	es := storedEntries(t, st, "s1")
	ends := customs[minionEnd](es, customMinionEnd)
	if len(ends) != 1 || ends[0].Status != "completed" {
		t.Errorf("[R414] the reconciled ends are %+v, want one, completed: the report's status", ends)
	}
	if n := len(customs[minionReport](es, customMinionReport)); n != 1 {
		t.Errorf("[R414] %d report(s) after the reconciliation, want the one the run wrote", n)
	}
}

// A background minion queued or running when the process ended is ended
// interrupted at the next live prompt, with a report that prompt delivers
// (R415).
func persistedAtExit(running bool) func(*testing.T) {
	return func(t *testing.T) {
		st := newRollStore()
		st.parents = map[string]string{"s2": "s1"}
		b := newBG(t, "R415", Options{Store: st, ModelInfo: pricedInfo, Logger: slog.New(slog.DiscardHandler)}, llmtest.Text("ok"))
		if _, err := prompt(t, b.c, b.root.id, "go"); err != nil { // the root's file is written
			t.Fatalf("[R415] %v", err)
		}
		if running {
			b.minion("s2", llmtest.ToolCall("r1", "read", `{"path":"x"}`), llmtest.Text("part"))
			ms := b.open(t, "R415", b.root, minionJob("read"), "s2")
			if _, err := b.link().conn.Prompt(t.Context(), acp.PromptRequest{SessionId: "s2", Prompt: []acp.ContentBlock{acp.TextBlock("the task")}}); err != nil {
				t.Fatalf("[R415] prompt the minion: %v", err)
			}
			putAll(t, b.root, bgSpawn(t, "s1", "s2", "general"))
			if err := b.a.writeOpened(t.Context(), b.root, ms); err != nil {
				t.Fatal(err)
			}
		} else {
			putAll(t, b.root, bgSpawn(t, "s1", "s2", "general")) // the id chosen, no slot, no session
		}
		if err := b.a.Close(); err != nil {
			t.Fatal(err)
		}
		logs := &syncBuffer{}
		root := newProbe(llmtest.Text("again"))
		_, c, _ := reopenBG(t, "R415", st, logs, root)
		loadRoot(t, "R415", c, rootCwd(t, st))
		if _, err := prompt(t, c, "s1", "next"); err != nil {
			t.Fatalf("[R415] %v", err)
		}
		es := storedEntries(t, st, "s1")
		if ends := customs[minionEnd](es, customMinionEnd); len(ends) != 1 || ends[0].Status != statusInterrupted {
			t.Errorf("[R415] the ends are %+v, want one, interrupted", ends)
		}
		reps := customs[minionReport](es, customMinionReport)
		if len(reps) != 1 || reps[0].Status != statusInterrupted || !strings.Contains(reps[0].Text, "gobble stopped before this minion reported; resume it to restart it.") {
			t.Errorf("[R415] the reports are %+v, want one, interrupted, naming that gobble stopped", reps)
		}
		if got := reportsIn(root.Requests()[0]); len(got) != 1 {
			t.Errorf("[R415] the prompt's first request holds %d report(s), want the interrupted one", len(got))
		}
		if ups := rollUpsOf(es, "s2"); len(ups) != 1 {
			t.Errorf("[R415] %d roll-up(s), want one", len(ups))
		}
		if !running && strings.Contains(logs.String(), "cannot be read") {
			t.Errorf("[R415] a minion that never opened had its file read: %s", logs.String())
		}
	}
}

// The entry that delivers a report names the report's entry, so a minion's
// second report is undelivered though its first was delivered (R422).
func persistedMarkNamesReport(t *testing.T) {
	st := newRollStore()
	b := newBG(t, "R422", Options{Store: st, Logger: slog.New(slog.DiscardHandler)}, llmtest.Text("ok"))
	if _, err := prompt(t, b.c, b.root.id, "go"); err != nil {
		t.Fatal(err)
	}
	put := func(text string) string {
		id, err := b.a.writeReport(t.Context(), b.root, minionReport{Session: "s2", Parent: "s1", Status: "completed", Text: text})
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	putAll(t, b.root, bgSpawn(t, "s1", "s2", "general"))
	first := put("<minion_report session=\"s2\">FIRST-REPORT</minion_report>")
	mark, err := jsonx.Marshal(markMember{MinionReport: &reportMark{Session: "s2", Report: first}})
	if err != nil {
		t.Fatal(err)
	}
	putAll(t, b.root, session.Entry{Type: session.TypeMessage, Message: userEntryMessage(reportMessage("<minion_report session=\"s2\">FIRST-REPORT</minion_report>"), "2026-12-08T10:00:00.000Z"),
		Unknown: mark})
	put("<minion_report session=\"s2\">SECOND-REPORT</minion_report>")
	if err := b.a.Close(); err != nil {
		t.Fatal(err)
	}
	root := newProbe(llmtest.Text("again"))
	_, c, _ := reopenBG(t, "R422", st, &syncBuffer{}, root)
	loadRoot(t, "R422", c, rootCwd(t, st))
	if _, err := prompt(t, c, "s1", "next"); err != nil {
		t.Fatal(err)
	}
	req := root.Requests()[0]
	if first, second := countIn(req, "FIRST-REPORT"), countIn(req, "SECOND-REPORT"); first != 1 || second != 1 {
		t.Errorf("[R422] the request holds the first report %d time(s) and the second %d time(s), want each once: the second is the undelivered one", first, second)
	}
}

// A delivered report is no user text in a load's replay, and no fork target
// (R427).
func persistedReplayAndForks(replay bool) func(*testing.T) {
	return func(t *testing.T) {
		st := newRollStore()
		undeliveredFirst(t, "R427", st)
		root := newProbe(llmtest.Text("again"))
		a, c, _ := reopenBG(t, "R427", st, &syncBuffer{}, root)
		loadRoot(t, "R427", c, rootCwd(t, st))
		if _, err := prompt(t, c, "s1", "next"); err != nil { // delivers it
			t.Fatal(err)
		}
		if !replay {
			res, err := c.Client.CallExtension(t.Context(), "_gobble/get_fork_messages", map[string]any{"sessionId": "s1"})
			if err != nil {
				t.Fatal(err)
			}
			if text := string(mustJSON(t, res)); strings.Contains(text, "minion_report") || !strings.Contains(text, "go") {
				t.Errorf("[R427] the fork targets %s, want the user's prompts and no report", text)
			}
			return
		}
		if err := a.Close(); err != nil {
			t.Fatal(err)
		}
		_, c2, client2 := reopenBG(t, "R427", st, &syncBuffer{}, newProbe(llmtest.Text("x")))
		loadRoot(t, "R427", c2, rootCwd(t, st))
		var users []string
		for _, n := range client2.Updates() {
			if u := n.Update.UserMessageChunk; u != nil && u.Content.Text != nil {
				users = append(users, u.Content.Text.Text)
			}
		}
		if len(users) == 0 || strings.Contains(strings.Join(users, "\n"), "minion_report") {
			t.Errorf("[R427] the replay's user messages %q, want the prompts and no report", users)
		}
	}
}

func mustJSON(t *testing.T, v any) []byte {
	t.Helper()
	b, err := jsonx.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// A report delivered live is delivered once (R428); a slash prompt, which has
// no loop, leaves a loaded report pending (R428).
func persistedLiveHoldDeliveredOnce(t *testing.T) {
	b := newBG(t, "R428", Options{}, bgCall("c1"), errTurn(), llmtest.Text("two"), llmtest.Text("three"))
	release := b.minion("s2", llmtest.Text("found it")).holdCall(1)
	done := b.promptAsync(t, "go")
	b.waitsFor(t, "R428", done)
	release()
	<-done
	for _, text := range []string{"second", "third"} {
		if _, err := prompt(t, b.c, b.root.id, text); err != nil {
			t.Fatalf("[R428] %v", err)
		}
	}
	for call, which := range map[int]string{3: "second", 4: "third"} {
		if n := countIn(b.request(t, "R428", "s1", call), "found it"); n != 1 {
			t.Errorf("[R428] the %s prompt's request holds the report %d time(s), want once: from the inbox, not again from the file", which, n)
		}
	}
}

func persistedSlashKeepsReport(t *testing.T) {
	st := newRollStore()
	undeliveredFirst(t, "R428", st)
	root := newProbe(llmtest.Text("again"))
	a, c, _ := reopenBG(t, "R428", st, &syncBuffer{}, root)
	loadRoot(t, "R428", c, rootCwd(t, st))
	if _, err := prompt(t, c, "s1", "/usage"); err != nil {
		t.Fatal(err)
	}
	a.mu.Lock()
	s := a.sessions["s1"]
	a.mu.Unlock()
	if s.inbox.Pending() != 1 {
		t.Errorf("[R428] %d report(s) pending after a slash prompt, want it kept", s.inbox.Pending())
	}
	if _, err := prompt(t, c, "s1", "next"); err != nil {
		t.Fatal(err)
	}
	if got := reportsIn(root.Requests()[0]); len(got) != 1 {
		t.Errorf("[R428] the next prompt holds %d report(s), want the kept one", len(got))
	}
}

// A report whose append fails is logged and still delivered from memory
// (R423).
func persistedAppendFails(t *testing.T) {
	st := newRollStore()
	logs := &syncBuffer{}
	b := newBG(t, "R423", Options{Store: st, Logger: slog.New(slog.NewTextHandler(logs, nil))}, bgCall("c1"), llmtest.Text("ok"), llmtest.Text("done"))
	b.minion("s2", llmtest.Text("found it"))
	st.set(func(e session.Entry) bool { return e.CustomType == customMinionReport }, "")
	if _, err := prompt(t, b.c, b.root.id, "go"); err != nil {
		t.Fatalf("[R423] %v", err)
	}
	if got := reportsIn(b.request(t, "R423", "s1", 3)); len(got) != 1 || !strings.Contains(got[0], "found it") {
		t.Errorf("[R423] the live turn holds the reports %q, want the minion's from memory", got)
	}
	if n := len(b.reports()); n != 0 {
		t.Errorf("[R423] %d report entr(ies) written though its append fails", n)
	}
	if out := logs.String(); !strings.Contains(out, "its report was not written") || !strings.Contains(out, "session=s2") || !strings.Contains(out, "parent=s1") {
		t.Errorf("[R423] the log %q does not warn naming the minion and its parent", out)
	}
}

// A cancelled minion's report is undelivered when the turn ends and enters
// the session's next prompt, once (R398).
func persistedCancelledNextPrompt(t *testing.T) {
	b := newBG(t, "R398", Options{}, bgCall("c1"), llmtest.Text("ok"), llmtest.Text("next"))
	s2 := b.minion("s2", llmtest.Text("never"))
	s2.holdCall(1)
	done := b.promptAsync(t, "go")
	b.waitsFor(t, "R398", done)
	<-s2.reached(1)
	b.cancelRoot(t, "R398")
	answered(t, "R398", done)
	if _, err := prompt(t, b.c, b.root.id, "next"); err != nil {
		t.Fatal(err)
	}
	if got := reportsIn(b.request(t, "R398", "s1", 3)); len(got) != 1 || !strings.Contains(got[0], `status="cancelled"`) {
		t.Errorf("[R398,R446] the next prompt's first request holds the reports %q, want the cancelled one once", got)
	}
}

// A fork of a session holding an undelivered report delivers none of the
// original's, and the original delivers its own (R399).
func persistedForkCopyNotDelivered(t *testing.T) {
	st := newRollStore()
	b := newBG(t, "R399", Options{Store: st, Logger: slog.New(slog.DiscardHandler)}, bgCall("c1"), llmtest.Text("ok"))
	s2 := b.minion("s2", llmtest.Text("never"))
	s2.holdCall(1)
	done := b.promptAsync(t, "go")
	b.waitsFor(t, "R399", done)
	<-s2.reached(1)
	b.cancelRoot(t, "R399")
	answered(t, "R399", done)
	resp, err := b.c.Client.NewSession(t.Context(), acp.NewSessionRequest{Cwd: b.root.cwd, McpServers: []acp.McpServer{},
		Meta: map[string]any{gobble: map[string]any{"forkFrom": "s1"}}})
	if err != nil {
		t.Fatalf("[R399] fork: %v", err)
	}
	if err := b.a.Close(); err != nil {
		t.Fatal(err)
	}
	root := newProbe(llmtest.Text("fork answers"), llmtest.Text("original answers"))
	_, c, _ := reopenBG(t, "R399", st, &syncBuffer{}, root)
	for _, id := range []acp.SessionId{resp.SessionId, "s1"} {
		if _, err := c.Client.LoadSession(t.Context(), acp.LoadSessionRequest{SessionId: id, Cwd: b.root.cwd, McpServers: []acp.McpServer{}}); err != nil {
			t.Fatalf("[R399] load %s: %v", id, err)
		}
		if _, err := prompt(t, c, id, "next"); err != nil {
			t.Fatalf("[R399] prompt %s: %v", id, err)
		}
	}
	reqs := root.Requests()
	if got := reportsIn(reqs[0]); len(got) != 0 {
		t.Errorf("[R399] the fork's first request holds %d report(s), want none: the copy is history", len(got))
	}
	if got := reportsIn(reqs[1]); len(got) != 1 {
		t.Errorf("[R399] the original's request holds %d report(s), want its own", len(got))
	}
}

func TestMinionReportPersisted_0076(t *testing.T) {
	t.Run("delivered_next_prompt", persistedDelivered(false))
	t.Run("delivered_once", persistedDelivered(true))
	t.Run("foreground_writes_no_report", persistedForegroundNoReport)
	t.Run("report_before_rollup", persistedReportBeforeRollUp)
	t.Run("reconciled_end_takes_report_status", persistedReconciledEnd)
	t.Run("queued_at_exit_reported", persistedAtExit(false))
	t.Run("running_at_exit_reported", persistedAtExit(true))
	t.Run("mark_names_report_entry", persistedMarkNamesReport)
	t.Run("load_replay_no_user_text", persistedReplayAndForks(true))
	t.Run("fork_list_skips_report", persistedReplayAndForks(false))
	t.Run("live_hold_delivered_once", persistedLiveHoldDeliveredOnce)
	t.Run("slash_prompt_keeps_report", persistedSlashKeepsReport)
	t.Run("report_append_fails_delivered_live", persistedAppendFails)
	t.Run("cancelled_next_prompt", persistedCancelledNextPrompt)
	t.Run("fork_copy_not_delivered", persistedForkCopyNotDelivered)
	t.Run("interrupted_report_append_fails", persistedInterruptedReportAppendFails)
}

var _ subagent.Run
