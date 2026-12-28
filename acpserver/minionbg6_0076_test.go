package acpserver

import (
	"log/slog"
	"strings"
	"testing"

	acp "github.com/maccavelli/acp-go-sdk2"

	"github.com/maccavelli/gobble-cli/acpext"
	"github.com/maccavelli/gobble-cli/compaction"
	"github.com/maccavelli/gobble-cli/jsonx"
	"github.com/maccavelli/gobble-cli/llm/llmtest"
	"github.com/maccavelli/gobble-cli/session"
	"github.com/maccavelli/gobble-cli/subagent"
)

// bgJob is a background job of the general agent on m, whose report is R24's.
func bgJob() subagent.Job {
	job := minionJob("read")
	job.Background = true
	job.Report = func(o subagent.Outcome) string { return subagent.Report(o, "general", "p/m", false) }
	return job
}

// A call over the level's limit is refused at the call, before anything
// starts: no spawn entry, no ticket (R140).
func backgroundLimitRefusedAtCall(t *testing.T) {
	call := func(id string) [3]string {
		return [3]string{id, "minion", `{"description":"look","prompt":"the task"}`}
	}
	b := newBG(t, "R140", Options{Subagents: SubagentLimits{MaxConcurrent: 1}}, replyOf(call("c1"), call("c2"), call("c3")),
		llmtest.Text("ok"), llmtest.Text("final"), llmtest.Text("final too"))
	s2 := b.minion("s2", llmtest.Text("one"))
	release := s2.holdCall(1)
	done := b.promptAsync(t, "go")
	<-b.rootModel().reached(2)
	got := lastToolResult(b.request(t, "R140", "s1", 2))
	if !strings.Contains(got, "Minion limit reached: 1 running and 1 waiting at this level") {
		t.Errorf("[R140] the calls' results %q, want the third refused with the limit's text", got)
	}
	if n := len(customs[minionSpawn](b.root.log.Entries(), customMinion)); n != 2 || b.root.inbox.Outstanding() != 2 {
		t.Errorf("[R140] %d spawn(s) and %d outstanding, want the two minions the level admits", n, b.root.inbox.Outstanding())
	}
	release()
	answered(t, "R140", done)
}

// A start whose root has closed, or whose spawn entry cannot be written, fails
// the call with no ticket and no place kept in the pool (R375, R425).
func backgroundStartFails(t *testing.T) {
	t.Run("root_closed", func(t *testing.T) {
		b := newBG(t, "R331", Options{}, llmtest.Text("ok"))
		if _, err := prompt(t, b.c, b.root.id, "go"); err != nil {
			t.Fatal(err)
		}
		if _, err := b.c.Client.CloseSession(t.Context(), acp.CloseSessionRequest{SessionId: b.root.id}); err != nil {
			t.Fatal(err)
		}
		if _, err := (&minionTask{a: b.a, parent: b.root}).Start(t.Context(), bgJob(), nil); err == nil {
			t.Error("[R331] a background start under a closed root succeeded")
		}
		if b.root.inbox.Outstanding() != 0 {
			t.Errorf("[R425] %d outstanding after a start that failed", b.root.inbox.Outstanding())
		}
	})
	t.Run("spawn_append_fails", func(t *testing.T) {
		st := newRollStore()
		b := newBG(t, "R375", Options{Store: st, Logger: slog.New(slog.DiscardHandler), Subagents: SubagentLimits{MaxConcurrent: 1}}, llmtest.Text("ok"))
		if _, err := prompt(t, b.c, b.root.id, "go"); err != nil {
			t.Fatal(err)
		}
		st.set(func(e session.Entry) bool { return e.CustomType == customMinion }, "")
		r := &minionTask{a: b.a, parent: b.root}
		for range 3 { // a place kept in the pool would refuse the later starts
			if _, err := r.Start(t.Context(), bgJob(), nil); err == nil || strings.Contains(err.Error(), "Minion limit reached") {
				t.Fatalf("[R375] a start whose spawn entry cannot be written gave %v, want its append's error", err)
			}
		}
		if b.root.inbox.Outstanding() != 0 {
			t.Errorf("[R425] %d outstanding: a failed spawn takes no ticket", b.root.inbox.Outstanding())
		}
	})
	// A run whose session opens and whose opened mark cannot be written ends
	// failed, its session closed (R424). Restated by 0089-MADR BR68 (6):
	// "sealed and closed, still in its root's set, readable": its own close at
	// its Ending (L16, L23, BR21) seals and closes it, and BR55 keeps it in its
	// root's liveSession.minions, where _gobble/get_state of its id is served.
	t.Run("opened_append_fails", func(t *testing.T) {
		st := newRollStore()
		b := newBG(t, "R424", Options{Store: st, Logger: slog.New(slog.DiscardHandler)}, llmtest.Text("ok"))
		if _, err := prompt(t, b.c, b.root.id, "go"); err != nil {
			t.Fatal(err)
		}
		st.set(func(e session.Entry) bool { return e.CustomType == customMinionOpened }, "")
		run, err := (&minionTask{a: b.a, parent: b.root}).Start(t.Context(), bgJob(), nil)
		if err != nil {
			t.Fatal(err)
		}
		<-run.Done()
		if o := run.Outcome(); o.Status != "failed" || o.Err == nil {
			t.Errorf("[R424] the outcome %+v, want failed with the append's error", o)
		}
		id := acp.SessionId(run.Session())
		// Its own close runs after its Done, before its node's Tree.End: the
		// node's end is awaited (0089-MADR BR55).
		if !eventually(t, func() bool { _, live := b.root.runs.Lookup(string(id)); return !live }) {
			t.Fatalf("[R424,BR68] the minion %s's node never ended", id)
		}
		b.a.mu.Lock()
		ms := b.root.minions[id]
		b.a.mu.Unlock()
		switch {
		case ms == nil:
			t.Errorf("[R424,BR68] the minion %s is not in its root's set after its opened mark failed, want it kept, readable (BR55)", id)
		case !ms.sealed.Load():
			t.Errorf("[R424,BR68] the minion %s's session is not sealed after its run ended, want its own close to have sealed it", id)
		default:
			if l, ok := ms.log.(*rollLog); !ok || !l.closed.Load() {
				t.Errorf("[R424,BR68] the minion %s's log (%T) is not closed after its run ended, want its own close to have closed it", id, ms.log)
			}
		}
		if _, err := b.c.Client.CallExtension(t.Context(), acpext.MethodGetState, map[string]any{"sessionId": string(id)}); err != nil {
			t.Errorf("[R424,BR68] _gobble/get_state of the ended minion %s: %v, want it served", id, err)
		}
		if b.root.inbox.Outstanding() != 0 || b.root.inbox.Pending() != 1 {
			t.Errorf("[R424] Outstanding %d, pending %d, want 0 and the failed report", b.root.inbox.Outstanding(), b.root.inbox.Pending())
		}
	})
	// A background run's Cancel, which the Run interface offers, ends it
	// cancelled (R84).
	t.Run("run_cancel", func(t *testing.T) {
		b := newBG(t, "R84", Options{}, llmtest.Text("ok"))
		if _, err := prompt(t, b.c, b.root.id, "go"); err != nil {
			t.Fatal(err)
		}
		s2 := b.minion("s2", llmtest.Text("never"))
		s2.holdCall(1)
		run, err := (&minionTask{a: b.a, parent: b.root}).Start(t.Context(), bgJob(), nil)
		if err != nil {
			t.Fatal(err)
		}
		<-s2.reached(1)
		cancelMinion(t, b.a, "R84,BR95", run.Session()) // the user's cancel of the minion (0089-MADR BR95)
		<-run.Done()
		if o := run.Outcome(); o.Status != "cancelled" {
			t.Errorf("[R84] the outcome %+v, want cancelled", o)
		}
	})
}

// A malformed mark on an entry is no mark (R422).
func TestReportMarkOf_0076(t *testing.T) {
	good, err := jsonx.Marshal(markMember{MinionReport: &reportMark{Session: "s2", Report: "r1"}})
	if err != nil {
		t.Fatal(err)
	}
	user := func(unknown string) session.Entry {
		return session.Entry{Type: session.TypeMessage, Unknown: []byte(unknown)}
	}
	if m, ok := reportMarkOf(session.Entry{Type: session.TypeMessage, Unknown: good}); !ok || m.Session != "s2" || m.Report != "r1" {
		t.Errorf("[R422] a well-formed mark read as %+v, %v", m, ok)
	}
	for name, e := range map[string]session.Entry{
		"malformed":     user(`{"minionReport": 3}`),
		"not_json":      user(`{`),
		"no_member":     user(`{"other":1}`),
		"no_unknown":    {Type: session.TypeMessage},
		"not_a_message": {Type: session.TypeCustom, Unknown: good},
	} {
		if m, ok := reportMarkOf(e); ok {
			t.Errorf("[R422] %s read as the mark %+v", name, m)
		}
	}
}

// A compaction's minions list gives each minion's state: ended, running,
// queued, or interrupted by a restart (R28).
func compactionStates(t *testing.T) {
	opts := Options{Subagents: SubagentLimits{MaxConcurrent: 1}, Settings: func(string) SessionSettings {
		return SessionSettings{Subagents: SubagentSettings{Enabled: true}, Compaction: compaction.Settings{ThresholdTokens: 50, KeepRecentTokens: 10}}
	}}
	call := func(id string) [3]string {
		return [3]string{id, "minion", `{"description":"look","prompt":"the task"}`}
	}
	b := newBG(t, "R28", opts, replyOf(call("c1"), call("c2"), [3]string{"h1", "hold", `{}`}),
		llmtest.Text("## Goal\nthe summary of the work so far, in some words, and the rest of what the model gives"), llmtest.Text("ok"),
		llmtest.Text("final"), llmtest.Text("final too"))
	s2 := b.minion("s2", llmtest.Text("one"))
	release := s2.holdCall(1)
	done := b.promptAsync(t, "go")
	<-b.hold.entered
	<-s2.reached(1)
	close(b.hold.release)
	<-b.rootModel().reached(2) // the compaction's request, the call at the top of the loop after the minions started
	queued := b.secondID(t)
	var asked string
	for _, req := range b.rootModel().Requests()[1:2] {
		asked = strings.Join(requestTexts(req), "\n")
	}
	for _, want := range []string{"- s2 (general): look [running]", "- " + queued + " (general): look [queued]"} {
		if !strings.Contains(asked, want) {
			t.Errorf("[R28] the summary's request lacks %q: %q", want, asked)
		}
	}
	release()
	answered(t, "R28", done)
}

// A spawn no link follows and nothing ended, as a restart leaves one, is
// listed interrupted (R28).
func compactionInterrupted(t *testing.T) {
	b := newBG(t, "R28", Options{}, llmtest.Text("ok"))
	if _, err := prompt(t, b.c, b.root.id, "go"); err != nil {
		t.Fatal(err)
	}
	putAll(t, b.root, bgSpawn(t, "s1", "s9", "general"))
	got := b.a.minionLines(b.root)
	if len(got) != 1 || got[0] != "- s9 (general): look [interrupted]" {
		t.Errorf("[R28] the minions list %q, want s9 listed interrupted", got)
	}
}
