package acpserver

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	acp "github.com/maccavelli/acp-go-sdk2"

	"github.com/maccavelli/gobble-cli/acpclient/acptest"
	"github.com/maccavelli/gobble-cli/acpext"
	"github.com/maccavelli/gobble-cli/compaction"
	"github.com/maccavelli/gobble-cli/jsonx"
	"github.com/maccavelli/gobble-cli/llm/llmtest"
	"github.com/maccavelli/gobble-cli/session"
	"github.com/maccavelli/gobble-cli/subagent"
	"github.com/maccavelli/gobble-cli/tool"
)

// A queued background minion's id is named at once, and is the id its session
// later opens with (R124).
func backgroundQueuedStartHasID(t *testing.T) {
	b := newBG(t, "R124", Options{Subagents: SubagentLimits{MaxConcurrent: 1}}, replyOf(
		[3]string{"c1", "minion", `{"description":"first","prompt":"the task"}`}, [3]string{"c2", "minion", `{"description":"second","prompt":"the task"}`}),
		llmtest.Text("ok"), llmtest.Text("final"), llmtest.Text("final too"))
	s2 := b.minion("s2", llmtest.Text("one"))
	release := s2.holdCall(1)
	b.fallback = []llmtest.Turn{llmtest.Text("two")}
	done := b.promptAsync(t, "go")
	<-b.rootModel().reached(2)
	<-s2.reached(1) // s2 has its slot and its session open
	queued := b.secondID(t)
	s4 := b.probeOf(queued)
	got := lastToolResult(b.request(t, "R124", "s1", 2))
	if !strings.Contains(got, "Started minion s2") || !strings.Contains(got, "Started minion "+queued) {
		t.Errorf("[R124] the calls' results %q, want both start texts, the queued one naming its id", got)
	}
	if b.session(acp.SessionId(queued)) != nil || len(s4.Requests()) != 0 {
		t.Error("[R124] the queued minion opened before it had a slot")
	}
	if n := len(customs[minionOpened](b.root.log.Entries(), customMinionOpened)); n != 1 {
		t.Errorf("[R415] %d opened mark(s), want s2's alone: the queued minion's spawn is written at its id and its mark comes with its session", n)
	}
	release()
	answered(t, "R124", done)
	if len(s4.Requests()) != 1 {
		t.Errorf("[R124] the queued minion made %d model call(s), want its session to open with the id named", len(s4.Requests()))
	}
}

// A background run lives past its call's end, and ends with its parent's
// turn's cancel (R408).
func backgroundOutlivesCall(t *testing.T) {
	b := newBG(t, "R408", Options{}, bgCall("c1"), llmtest.Text("ok"))
	s2 := b.minion("s2", llmtest.Text("never"))
	s2.holdCall(1)
	done := b.promptAsync(t, "go")
	<-b.rootModel().reached(2) // the call has ended
	run := b.a.trackedRun(b.root, "s2")
	if run == nil || run.ctx.Err() != nil {
		t.Fatal("[R408] the run's context ended with its call")
	}
	b.waitsFor(t, "R408", done)
	<-s2.reached(1)
	b.cancelRoot(t, "R408")
	answered(t, "R408", done)
	if !closed(s2.cancelled(1)) {
		t.Error("[R408,R446] the parent's cancel did not reach the run before the response")
	}
}

// A run that returns early, here for want of its session's file, still
// finishes its ticket: Outstanding returns to zero and the turn ends (R425).
func backgroundEarlyReturnFinishes(t *testing.T) {
	// The store refuses s2's file: its run's open fails at once (0089-MADR
	// BR16, in place of the link closed for the test).
	b := newBG(t, "R425", Options{Store: refuseCreate{Store: session.NewMemoryStore(), id: "s2"}}, bgCall("c1"), llmtest.Text("ok"),
		llmtest.Text("done"))
	done := b.promptAsync(t, "go")
	b.untracked(t, "s2")
	if n := b.root.inbox.Outstanding(); n != 0 {
		t.Errorf("[R425] Outstanding is %d after the run's goroutine returned early, want 0", n)
	}
	answered(t, "R425", done)
	if rep, ok := b.reportOf("s2"); !ok || rep.Status != "failed" {
		t.Errorf("[R424] the report is %+v, want failed", rep)
	}
}

// refuseCreate is a store that refuses to make session id's file.
type refuseCreate struct {
	session.Store
	id session.ID
}

func (s refuseCreate) Create(ctx context.Context, h session.Header) (session.Log, error) {
	if h.ID == s.id {
		return nil, errors.New("create refused")
	}
	return s.Store.Create(ctx, h)
}

// A background start that fails after the call returned ends failed at once,
// with a report, a zero roll-up and an end (R424).
func backgroundOpenFails(t *testing.T) {
	b := newBG(t, "R424", Options{ModelInfo: pricedInfo}, llmtest.Text("ok"))
	if _, err := prompt(t, b.c, b.root.id, "go"); err != nil { // the root's own turn runs: its out is held
		t.Fatal(err)
	}
	job := minionJob("read")
	job.Model.Ref.Provider = "q" // R327: this run cannot build it
	job.Background = true
	job.Report = func(o subagent.Outcome) string { return subagent.Report(o, "general", "q/m", false) }
	run, err := (&minionTask{a: b.a, parent: b.root}).Start(t.Context(), job, nil)
	if err != nil {
		t.Fatalf("[R424] start: %v", err)
	}
	<-run.Done()
	if o := run.Outcome(); o.Status != "failed" || o.Err == nil || !strings.Contains(o.Err.Error(), "provider q cannot be built") {
		t.Errorf("[R424] the outcome %+v, want failed naming the provider", o)
	}
	if b.root.inbox.Outstanding() != 0 || b.root.inbox.Pending() != 1 {
		t.Errorf("[R424] Outstanding %d, pending %d, want 0 and the report", b.root.inbox.Outstanding(), b.root.inbox.Pending())
	}
	if ends, reports, rolls := b.countsOf("s2"); ends != 1 || reports != 1 || rolls != 1 || b.ends()["s2"] != "failed" {
		t.Errorf("[R424] %d end(s) %v, %d report(s), %d roll-up(s), want one failed end, one report, one roll-up", ends, b.ends(), reports, rolls)
	}
	if opened := customs[minionOpened](b.root.log.Entries(), customMinionOpened); len(opened) != 0 {
		t.Errorf("[R415] %d opened mark(s) for a minion that never opened", len(opened))
	}
	if l := lineOf(usageOf(t, b.minionFixture, b.root), "s2"); !strings.Contains(l, "failed") || strings.Contains(l, "running") {
		t.Errorf("[R424] /usage's line %q, want the minion finished as failed", l)
	}
}

// The root's own questions take the minions' gate, first come first served
// (R420).
func questionRootAndMinionOneGate(t *testing.T) {
	for _, minionFirst := range []bool{true, false} {
		name := "root_first"
		if minionFirst {
			name = "minion_first"
		}
		t.Run(name, func(t *testing.T) {
			oc := &orderClient{first: make(chan struct{}), second: make(chan struct{}), release: make(chan struct{})}
			wrap := func(c *acptest.Client) acp.Client { oc.Client = c; return oc }
			write := func(id string) llmtest.Turn {
				return llmtest.ToolCall("w-"+id, "write", `{"path":"`+id+`.txt","content":"x"}`)
			}
			var b *bgFixture
			if minionFirst {
				b = newBGWith(t, "R420", Options{}, wrap, bgCall("c1"), write("root"), llmtest.Text("ok"), llmtest.Text("final"))
				b.rootModel().onCall(2, func() { <-oc.first }) // the root asks once the minion's question is at the client
				b.minion("s2", write("s2"), llmtest.Text("done"))
			} else {
				b = newBGWith(t, "R420", Options{}, wrap, replyOf([3]string{"c1", "minion", `{"description":"look","prompt":"the task"}`},
					[3]string{"w-root", "write", `{"path":"root.txt","content":"x"}`}), llmtest.Text("ok"), llmtest.Text("final"))
				s2 := b.minion("s2", write("s2"), llmtest.Text("done"))
				release := s2.holdCall(1)
				oc.onFirst = release // the minion asks once the root's question is at the client
			}
			done := b.promptAsync(t, "go")
			<-oc.first
			gate := b.rootConn().gate
			for gate.waiting.Load() == 0 { // the second asker waits at the gate, or reaches the client
				select {
				case <-oc.second:
					t.Fatal("[R420] a second question reached the client while the first was held")
				default:
				}
				runtime.Gosched()
			}
			close(oc.release)
			answered(t, "R420", done)
			if got := oc.order(); len(got) != 2 || (got[0] == "root") == minionFirst {
				t.Errorf("[R420] the questions came as %v, want the first asker's first (the minion's first: %v)", got, minionFirst)
			}
		})
	}
}

// orderClient holds the first question it is asked until release closes, and
// records who asked each: the root, or a minion's session. first closes when
// the first arrives, and second when a second does; onFirst runs as the
// first arrives.
type orderClient struct {
	*acptest.Client
	first, second, release chan struct{}
	onFirst                func()
	n                      atomic.Int32
	mu                     sync.Mutex
	askers                 []string
}

func (c *orderClient) RequestPermission(ctx context.Context, r acp.RequestPermissionRequest) (acp.RequestPermissionResponse, error) {
	who := "root"
	switch {
	case forwardedQuestion(r):
		who = minionSession(r)
	case !strings.HasPrefix(string(r.ToolCall.ToolCallId), "w-"): // the root's other calls are answered, not counted
		return selected(allowOnce), nil
	}
	c.mu.Lock()
	c.askers = append(c.askers, who)
	c.mu.Unlock()
	switch c.n.Add(1) {
	case 1:
		close(c.first)
		if c.onFirst != nil {
			c.onFirst()
		}
		select {
		case <-c.release:
		case <-ctx.Done():
		}
	case 2:
		close(c.second)
	}
	return selected(allowOnce), nil
}

func (c *orderClient) order() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return slices.Clone(c.askers)
}

// statusesOf are the statuses the client was told of tool call id, in order.
func statusesOf(c *acptest.Client, id acp.ToolCallId) []acp.ToolCallStatus {
	var out []acp.ToolCallStatus
	for _, n := range c.Updates() {
		if tc := n.Update.ToolCallUpdate; tc != nil && tc.ToolCallId == id && tc.Status != nil {
			out = append(out, *tc.Status)
		}
	}
	return out
}

// The parent's minion call stays in progress, with its progress, until the
// minion ends, and completes with the report (R91); the report is not echoed
// as user text (R145).
func fallbackBackgroundCallOpen(t *testing.T) {
	b := newBG(t, "R91", Options{}, bgCall("c1"), llmtest.Text("ok"), llmtest.Text("final"))
	release := b.minion("s2", llmtest.Text("found it")).holdCall(1)
	done := b.promptAsync(t, "go")
	b.waitsFor(t, "R91", done)
	if _, err := b.c.Client.ListSessions(t.Context(), acp.ListSessionsRequest{}); err != nil { // what was sent has arrived
		t.Fatal(err)
	}
	if got := statusesOf(b.outer, "c1"); slices.Contains(got, acp.ToolCallStatusCompleted) || slices.Contains(got, acp.ToolCallStatusFailed) {
		t.Errorf("[R91] the minion call's statuses %v while its minion runs, want it still in progress", got)
	}
	release()
	answered(t, "R91", done)
	got := statusesOf(b.outer, "c1")
	if len(got) == 0 || got[len(got)-1] != acp.ToolCallStatusCompleted {
		t.Errorf("[R91] the minion call's statuses %v, want it completed once the minion ended", got)
	}
	var text strings.Builder
	for _, n := range b.outer.Updates() {
		if tc := n.Update.ToolCallUpdate; tc != nil && tc.ToolCallId == "c1" && tc.Status != nil && *tc.Status == acp.ToolCallStatusCompleted {
			for _, c := range tc.Content {
				if c.Content != nil && c.Content.Content.Text != nil {
					text.WriteString(c.Content.Content.Text.Text)
				}
			}
		}
	}
	if !strings.Contains(text.String(), "minion_report") {
		t.Errorf("[R91] the completed call's content %q, want the report", text.String())
	}
}

func fallbackReportNotUserText(t *testing.T) {
	b := newBG(t, "R145", Options{}, bgCall("c1"), llmtest.Text("ok"), llmtest.Text("final"))
	b.minion("s2", llmtest.Text("found it"))
	if _, err := prompt(t, b.c, b.root.id, "go"); err != nil {
		t.Fatal(err)
	}
	for _, n := range b.outer.Updates() {
		if u := n.Update.UserMessageChunk; u != nil && u.Content.Text != nil && strings.Contains(u.Content.Text.Text, "minion_report") {
			t.Errorf("[R145] the report was echoed as a user_message_chunk: %q", u.Content.Text.Text)
		}
	}
}

// A tool result whose append fails ends the turn with the call's progress
// ended: nothing is sent after the response (R401).
func fallbackAppendFailureEndsProgress(t *testing.T) {
	st := newRollStore()
	st.set(func(e session.Entry) bool { return e.Message != nil && e.Message.Role == session.RoleToolResult }, "")
	b := newBG(t, "R401", Options{Store: st, Logger: slog.New(slog.DiscardHandler), Tools: []tool.Tool{stepper{n: 3}}},
		llmtest.ToolCall("c1", "steps", "{}"), llmtest.Text("never"))
	if _, err := prompt(t, b.c, b.root.id, "go"); err == nil {
		t.Fatal("[R401] the prompt succeeded with a result that could not be written")
	}
	if b.root.out == nil || !b.root.out.isSealed() {
		t.Error("[R401] the turn returned before ending its updates")
	}
}

// A compaction keeps the minions list: ids, agents, descriptions and states
// (R28).
func TestMinionCompactionKeepsIDs_0076(t *testing.T) {
	t.Run("ended", compactionKeepsEnded)
	t.Run("running_and_queued", compactionStates)
	t.Run("interrupted", compactionInterrupted)
	t.Run("stopping", compactionStopping)
}

// A run the root's session/cancel stopped while its turn still runs is
// listed stopping, its node Stopping, and cancelled, its end's status, once
// its turn has released (R447, R28; restated by 0089-MADR BR61g: the
// expiry's claim became the root's session/cancel, T4, B12).
func compactionStopping(t *testing.T) {
	setCloseWait(t, 1)
	b := newBG(t, "R447", Options{}, llmtest.Text("ok"))
	s2 := b.minion("s2", llmtest.Text("late"))
	release := s2.holdDeaf(1)
	defer release()
	b.startRun(t, b.root, 1)
	<-s2.reached(1)
	b.cancelRoot(t, "BR61g")
	stopping := func() bool {
		got := b.a.minionLines(b.root)
		return len(got) == 1 && got[0] == "- s2 (general): look [stopping]"
	}
	if !eventually(t, stopping) {
		t.Errorf("["+stopRows+",BR61g] the minions list %q while the stopped run's turn runs, want s2 stopping", b.a.minionLines(b.root))
	}
	release()
	b.untracked(t, "s2")
	if got := b.a.minionLines(b.root); len(got) != 1 || got[0] != "- s2 (general): look [cancelled]" {
		t.Errorf("["+stopRows+",BR61g] the minions list %q after its turn released, want s2 cancelled", got)
	}
}

func compactionKeepsEnded(t *testing.T) {
	opts := Options{Settings: func(string) SessionSettings {
		return SessionSettings{Subagents: SubagentSettings{Enabled: true}, Compaction: compaction.Settings{KeepRecentTokens: 10}}
	}}
	b := newBG(t, "R28", opts, llmtest.Text("hello there"), bgCall("c1"), llmtest.Text("ok"), llmtest.Text("done"),
		llmtest.Text("## Goal\nthe summary of the work so far, in some words"), llmtest.Text("## Goal\nthe turn's own summary, in some words"))
	b.minion("s2", llmtest.Text("found it"))
	for _, text := range []string{"first words", "go"} {
		if _, err := prompt(t, b.c, b.root.id, text); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := b.c.Client.CallExtension(t.Context(), "_gobble/compact", map[string]any{"sessionId": string(b.root.id)}); err != nil {
		t.Fatalf("[R28] compact: %v", err)
	}
	want := "- s2 (general): look [completed]"
	var asked bool
	for _, req := range b.rootModel().Requests()[4:] { // the compaction's own requests
		text := strings.Join(requestTexts(req), "\n")
		asked = asked || strings.Contains(text, "<minions>\n"+want)
	}
	if !asked {
		t.Errorf("[R28] no summary request holds the minions list %q", want)
	}
	var kept bool
	for _, e := range b.root.log.Entries() {
		if e.Summary != "" && strings.Contains(e.Summary, "- s2 (general): look [completed]") {
			kept = true
		}
	}
	if !kept {
		t.Error("[R28] the compaction's summary does not keep the minions list")
	}
}

// Every method and _meta.gobble member in a background run's outer frames is
// one acpext declares (R405).
func TestMinionWireDeclared_0076(t *testing.T) {
	b := newBG(t, "R405", Options{}, bgCall("c1"), errTurn())
	s2 := b.minion("s2", llmtest.Text("never"))
	s2.holdCall(1)
	done := b.promptAsync(t, "go")
	b.waitsFor(t, "R405", done)
	<-s2.reached(1)
	b.ext(t, "R405", "_gobble/follow_up", map[string]any{"message": "later"})
	b.cancelRoot(t, "R405")
	answered(t, "R405", done)
	declared := declaredMembers(t)
	methods := append(acpext.Requests(), acpext.Notifications()...)
	for _, r := range b.c.Recorder.Records() {
		var frame map[string]any
		if err := jsonx.Unmarshal(r.Frame, &frame); err != nil {
			t.Fatal(err)
		}
		if m, _ := frame["method"].(string); strings.HasPrefix(m, "_gobble/") && !slices.Contains(methods, m) {
			t.Errorf("[R405] a frame carries the method %s, which acpext does not declare", m)
		}
		walkMeta(frame, func(member string) {
			if !declared[member] {
				t.Errorf("[R405] a frame carries _meta.gobble.%s, which acpext does not declare", member)
			}
		})
	}
}

// walkMeta calls f with each member of each _meta.gobble object in v.
func walkMeta(v any, f func(member string)) {
	switch v := v.(type) {
	case map[string]any:
		for k, x := range v {
			if m, ok := x.(map[string]any); ok && k == "_meta" {
				if g, ok := m[gobble].(map[string]any); ok {
					for member := range g {
						f(member)
					}
				}
			}
			walkMeta(x, f)
		}
	case []any:
		for _, x := range v {
			walkMeta(x, f)
		}
	}
}

// declaredMembers are the JSON member names acpext's types declare.
func declaredMembers(t *testing.T) map[string]bool {
	t.Helper()
	files, err := filepath.Glob(filepath.Join("..", "acpext", "*.go"))
	if err != nil || len(files) == 0 {
		t.Fatalf("[R405] acpext's sources: %v, %d files", err, len(files))
	}
	tag := regexp.MustCompile("json:\"([A-Za-z0-9_]+)|_meta\\.gobble\\.([A-Za-z0-9_]+)")
	out := map[string]bool{}
	// What gobble sent in _meta.gobble before P6a, which acpext's types hold
	// by the questions' and turns' own shapes: unchanged here.
	for _, m := range []string{"rule", "saves", "title", "cleared", "outputLimit", "repeated", "minion", "queued"} {
		out[m] = true
	}
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range tag.FindAllStringSubmatch(string(b), -1) {
			out[m[1]+m[2]] = true
		}
	}
	return out
}

// A minion's usage line while its run is tracked or left unended by a
// restart, and the stats that leave it out (R391, R430).
func usageExtText(t *testing.T, b *bgFixture) (string, acpext.UsageResult) {
	t.Helper()
	res, err := b.c.Client.CallExtension(t.Context(), "_gobble/usage", map[string]any{"sessionId": string(b.root.id)})
	if err != nil {
		t.Fatal(err)
	}
	var ur acpext.UsageResult
	if err := jsonx.Unmarshal(mustJSON(t, res), &ur); err != nil {
		t.Fatal(err)
	}
	return ur.Text, ur
}

func usageWhileRunning(stats bool) func(*testing.T) {
	return func(t *testing.T) {
		b := newBG(t, "R391", Options{ModelInfo: pricedInfo}, bgCall("c1"), llmtest.Text("ok"), llmtest.Text("done"))
		s2 := b.minion("s2", llmtest.Text("found it"))
		release := s2.holdCall(1)
		done := b.promptAsync(t, "go")
		b.waitsFor(t, "R391", done)
		<-s2.reached(1)
		text, ur := usageExtText(t, b)
		if l := lineOf(blockOf(text), "s2"); !stats && (!strings.HasPrefix(l, "  general s2  p/m  running  $") || !strings.HasSuffix(l, " so far")) {
			t.Errorf("[R391] the running minion's line is %q, want `  general s2  p/m  running  $… so far` in %q", l, text)
		}
		if stats && ur.Stats.Minions != nil {
			t.Errorf("[R391] SessionStats.Minions is %+v while a minion runs, want none: finished runs only", *ur.Stats.Minions)
		}
		release()
		answered(t, "R391", done)
	}
}

func usageQueued(t *testing.T) {
	b := newBG(t, "R430", Options{Subagents: SubagentLimits{MaxConcurrent: 1}}, replyOf(
		[3]string{"c1", "minion", `{"description":"first","prompt":"the task"}`}, [3]string{"c2", "minion", `{"description":"second","prompt":"the task"}`}),
		llmtest.Text("ok"), llmtest.Text("final"), llmtest.Text("final too"))
	s2 := b.minion("s2", llmtest.Text("one"))
	release := s2.holdCall(1)
	done := b.promptAsync(t, "go")
	<-b.rootModel().reached(2)
	<-s2.reached(1)
	text, _ := usageExtText(t, b)
	queued := b.secondID(t)
	if l := lineOf(blockOf(text), queued); l != "  general "+queued+"  p/m  queued" {
		t.Errorf("[R430] the queued minion's line is %q, want `  general %s  p/m  queued` in %q", l, queued, text)
	}
	if l := lineOf(blockOf(text), "s2"); !strings.Contains(l, "running") {
		t.Errorf("[R430] the running minion's line is %q, want running", l)
	}
	release()
	answered(t, "R430", done)
}

func usageAfterRestart(t *testing.T) {
	st := newRollStore()
	b := newBG(t, "R430", Options{Store: st, Logger: slog.New(slog.DiscardHandler)}, llmtest.Text("ok"))
	if _, err := prompt(t, b.c, b.root.id, "go"); err != nil {
		t.Fatal(err)
	}
	putAll(t, b.root, spawnOf(t, "s1", "s2", "general", "p", "m"), spawnOf(t, "s1", "s3", "review", "p", "n"),
		rollOf("review", "s3", "p", "n", 0.2, false, ""), endOf(t, "s3", "completed"))
	if err := b.a.Close(); err != nil {
		t.Fatal(err)
	}
	a, c, _ := reopenBG(t, "R430", st, &syncBuffer{}, newProbe(llmtest.Text("x")))
	loadRoot(t, "R430", c, rootCwd(t, st))
	_ = a
	res, err := c.Client.CallExtension(t.Context(), "_gobble/usage", map[string]any{"sessionId": "s1"})
	if err != nil {
		t.Fatal(err)
	}
	var ur acpext.UsageResult
	if err := jsonx.Unmarshal(mustJSON(t, res), &ur); err != nil {
		t.Fatal(err)
	}
	if l := lineOf(blockOf(ur.Text), "s2"); l != "  general s2  p/m  interrupted (unreconciled)" {
		t.Errorf("[R430] the unended minion's line is %q, want `  general s2  p/m  interrupted (unreconciled)` in %q", l, ur.Text)
	}
}

// The refusals of requests on a minion's session (R431).
func clientLimitsRefused(method string, params map[string]any) func(*testing.T) {
	return func(t *testing.T) {
		f := startMinions(t, "R431", Options{}, acp.ClientCapabilities{}, acp.NewSessionRequest{})
		f.open(t, "R431", f.root, minionJob("read"), "m1")
		params["sessionId"] = "m1"
		_, err := f.c.Client.CallExtension(t.Context(), method, params)
		if code, reason := rpcRefusal(t, "R431", err); code != -32602 || !strings.Contains(reason, "session m1 is a minion: reach it through its parent") {
			t.Errorf("[R431] %s on a minion's session: %d %q, want -32602, reach it through its parent", method, code, reason)
		}
	}
}

func clientLimitsTracked(method string) func(*testing.T) {
	return func(t *testing.T) {
		b := newBG(t, "R431", Options{}, bgCall("c1"), llmtest.Text("ok"), llmtest.Text("final"))
		s2 := b.minion("s2", llmtest.Text("found it"))
		release := s2.holdCall(1)
		done := b.promptAsync(t, "go")
		b.waitsFor(t, "R431", done)
		<-s2.reached(1)
		_, err := b.c.Client.CallExtension(t.Context(), method, map[string]any{"sessionId": "s2", "entryId": "x"})
		if code, reason := rpcRefusal(t, "R431", err); code != -32602 || !strings.Contains(reason, "session s2 is a minion whose run is in progress: fork or clone it after it ends") {
			t.Errorf("[R431] %s of a tracked minion: %d %q, want -32602, in progress", method, code, reason)
		}
		release()
		answered(t, "R431", done)
	}
}

// Once its run has ended, a minion's session is forked and cloned as any
// session is (R431).
func clientLimitsAfterEnd(t *testing.T) {
	b := newBG(t, "R431", Options{}, bgCall("c1"), llmtest.Text("ok"), llmtest.Text("final"))
	b.minion("s2", llmtest.Text("found it"))
	if _, err := prompt(t, b.c, b.root.id, "go"); err != nil {
		t.Fatal(err)
	}
	b.untracked(t, "s2")
	if _, err := b.c.Client.CallExtension(t.Context(), "_gobble/clone", map[string]any{"sessionId": "s2"}); err != nil {
		t.Errorf("[R431] _gobble/clone of the minion after its run ended: %v, want served", err)
	}
	if _, err := b.c.Client.CallExtension(t.Context(), "_gobble/fork", map[string]any{"sessionId": "s2", "entryId": "x"}); err != nil &&
		strings.Contains(err.Error(), "run is in progress") {
		t.Errorf("[R431] _gobble/fork of the minion after its run ended: %v, want it served, not refused as in progress", err)
	}
}

var _ = filepath.Join
