package acpserver

import (
	"bufio"
	"context"
	"encoding/json/jsontext"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	acp "github.com/maccavelli/acp-go-sdk2"

	"github.com/maccavelli/gobble-cli/acpclient/acptest"
	"github.com/maccavelli/gobble-cli/internal/testwait"
	"github.com/maccavelli/gobble-cli/jsonx"
	"github.com/maccavelli/gobble-cli/llm"
	"github.com/maccavelli/gobble-cli/llm/llmtest"
	"github.com/maccavelli/gobble-cli/llm/provider"
	"github.com/maccavelli/gobble-cli/subagent"
	"github.com/maccavelli/gobble-cli/tool"
)

// oneProvider is a run on provider p with models m and m2.
func oneProvider() ModelChoice {
	return ModelChoice{Provider: "p", Default: "m", Models: []string{"m", "m2"}}
}

// minionRoot is startMinions with the minion tool offered (R341), the run
// on oneProvider unless opts says otherwise, and the root's model turns.
func minionRoot(t *testing.T, row string, opts Options, root ...llmtest.Turn) *minionFixture {
	t.Helper()
	if opts.Models == nil {
		opts.Models = oneProvider
	}
	if opts.Settings == nil { // subagents.enabled set, not taken from R325's defaults
		opts.Settings = func(string) SessionSettings { return SessionSettings{Subagents: SubagentSettings{Enabled: true}} }
	}
	f := startMinions(t, row, opts, acp.ClientCapabilities{}, acp.NewSessionRequest{})
	f.mu.Lock()
	f.scripts[string(f.root.id)] = llmtest.NewScript(root...)
	f.mu.Unlock()
	return f
}

// minionCall is a foreground minion call, its arguments' extra members
// after the description, prompt and background.
func minionCall(id, extra string) llmtest.Turn {
	return llmtest.ToolCall(id, "minion", `{"description":"look","prompt":"the task","background":false`+extra+`}`)
}

// lastToolResult is the text of req's last tool result.
func lastToolResult(req *llm.Request) string {
	for _, m := range slices.Backward(req.Messages) {
		if m.Role != llm.RoleTool {
			continue
		}
		var b strings.Builder
		for _, c := range m.Content {
			b.WriteString(c.Text)
		}
		return b.String()
	}
	return ""
}

// rootPrompt prompts the root, failing the test, tagged row, on an error.
func (f *minionFixture) rootPrompt(t *testing.T, row string) {
	t.Helper()
	if _, err := prompt(t, f.c, f.root.id, "go"); err != nil {
		t.Fatalf("[%s] the root's prompt: %v", row, err)
	}
}

// rootRequest is the root's model request n, failing the test when there is
// none.
func (f *minionFixture) rootRequest(t *testing.T, row string, n int) *llm.Request {
	t.Helper()
	reqs := f.script(string(f.root.id)).Requests()
	if len(reqs) <= n {
		t.Fatalf("[%s] the root made %d request(s), want at least %d", row, len(reqs), n+1)
	}
	return reqs[n]
}

// Through the tool: a provider that cannot be used is R7's refusal, its
// state named; one the run cannot build is R327's, no minion made.
func TestMinionProviderRefusals_0076(t *testing.T) {
	t.Run("unusable", func(t *testing.T) {
		models := func() ModelChoice {
			return ModelChoice{Provider: "p", Default: "m", Providers: []ProviderChoice{
				{ID: "p", State: StateLive, Models: []string{"m"}}, {ID: "q", State: StateNoCredential, Models: []string{"m2"}}}}
		}
		f := minionRoot(t, "R7", Options{Models: models}, minionCall("c1", `,"model":"q/m2"`), llmtest.Text("ok"))
		f.rootPrompt(t, "R7")
		if got := lastToolResult(f.rootRequest(t, "R7", 1)); got != "Provider q is not usable (no credential). Usable providers: p." {
			t.Errorf("[R7] the call's result %q, want q refused with its state", got)
		}
	})
	// The runner given a job its session cannot open (R327, no ProviderFor)
	// starts a run that ends failed with R327's reason, and gives its slot
	// back each time (restated by 0089-MADR BR32: the open is on the run's
	// goroutine, after the spawn).
	t.Run("start_refused", func(t *testing.T) {
		f := minionRoot(t, "R327", Options{Subagents: SubagentLimits{MaxConcurrent: 1}})
		job := minionJob("read")
		job.Model.Ref.Provider = "q"
		r := &minionTask{a: f.a, parent: f.root}
		var ids []string
		for range 3 { // a slot held back would leave the next waiting
			ctx, cancel := testwait.Context(t, "[R327] the refused start")
			run, err := r.Start(ctx, job, nil)
			cancel()
			if err != nil {
				t.Fatalf("[R327] start: %v, want a run that ends failed (BR32)", err)
			}
			waitClosed(t, "R327", run.Done(), "the run never ended: its slot was not given back")
			o := run.Outcome()
			if o.Status != statusFailed || o.Err == nil || !strings.Contains(o.Err.Error(), "provider q cannot be built in this run") {
				t.Fatalf("[R327] the run's outcome %+v, want failed with R327's refusal (BR32)", o)
			}
			if report := subagent.Report(o, job.Spec.Name, "q/m", false); !strings.Contains(report, "provider q cannot be built in this run") {
				t.Errorf("[R327] the run's report %q does not carry R327's refusal (BR32)", report)
			}
			ids = append(ids, run.Session())
		}
		ends := map[string]string{}
		spawns := map[string]int{}
		for _, e := range f.root.log.Entries() {
			var sp minionSpawn
			var end minionEnd
			switch {
			case e.CustomType == customMinion && jsonx.Unmarshal(e.Data, &sp) == nil && sp.Session != "":
				spawns[sp.Session]++
			case e.CustomType == customMinionEnd && jsonx.Unmarshal(e.Data, &end) == nil:
				ends[end.Session] = end.Status
			}
		}
		for _, id := range ids {
			if spawns[id] != 1 || ends[id] != "failed" {
				t.Errorf("[R327] run %s: %d spawn(s), end %q; want one spawn and one failed end (BR32)", id, spawns[id], ends[id])
			}
			if f.session(acp.SessionId(id)) != nil {
				t.Errorf("[R327] a minion session %s was left (BR32)", id)
			}
		}
	})
}

// The minion tool is offered only with subagents.enabled (0076-MADR R17).
func TestMinionDisabled_0076(t *testing.T) {
	names := func(enabled bool) []string {
		f := minionRoot(t, "R17", Options{Settings: func(string) SessionSettings {
			return SessionSettings{Subagents: SubagentSettings{Enabled: enabled}}
		}}, llmtest.Text("ok"))
		f.rootPrompt(t, "R17")
		return offeredNames(t, "R17", f.rootRequest(t, "R17", 0))
	}
	if got := names(true); !slices.Contains(got, "minion") {
		t.Errorf("[R17] enabled: the root is offered %q, want minion among them", got)
	}
	if got := names(false); slices.Contains(got, "minion") {
		t.Errorf("[R17] disabled: the root is offered %q, want no minion", got)
	}
}

// A minion with no tools left is refused before it starts (0076-MADR R13).
func TestMinionTool_0076(t *testing.T) {
	t.Run("no_tools", func(t *testing.T) {
		f := minionRoot(t, "R13", Options{Tools: []tool.Tool{}, NoRequestPermissions: true},
			minionCall("c1", ""), llmtest.Text("ok"))
		f.rootPrompt(t, "R13")
		if got := lastToolResult(f.rootRequest(t, "R13", 1)); got != "the minion would run with no tools" {
			t.Errorf("[R13] the call's result %q, want R13's refusal", got)
		}
		if f.session("s2") != nil {
			t.Error("[R13] a minion with no tools was started")
		}
	})
}

// background: false waits for the minion and gives its report as the
// call's result (0076-MADR R26).
func TestMinionBackground_0076(t *testing.T) {
	t.Run("foreground", func(t *testing.T) {
		f := minionRoot(t, "R26", Options{}, minionCall("c1", ""), llmtest.Text("ok"))
		f.mu.Lock()
		f.scripts["s2"] = llmtest.NewScript(llmtest.Text("Found it in a.go:3."))
		f.mu.Unlock()
		f.rootPrompt(t, "R26")
		got := lastToolResult(f.rootRequest(t, "R26", 1))
		if !strings.Contains(got, `session="s2"`) || !strings.Contains(got, `status="completed"`) || !strings.Contains(got, "Found it in a.go:3.") {
			t.Errorf("[R26] the call's result %q, want the finished minion's report", got)
		}
		// A depth-1 minion is offered the minion tool when subagents.maxDepth
		// is 2, its default (0089-MADR A5, BR138, which retire R341's roots
		// only). The minion's request is awaited on its own, not through the
		// call's wait (R26's).
		reqs := awaitRequests(t, "R341", f, "s2")
		if !slices.Contains(offeredNames(t, "A5", reqs[0]), "minion") {
			t.Error("[R341,A5] the depth-1 minion was not offered the minion tool at maxDepth 2")
		}
	})
	t.Run("returns_at_once", backgroundReturnsAtOnce)
	t.Run("queued_start_has_id", backgroundQueuedStartHasID)
	t.Run("outlives_call_not_turn", backgroundOutlivesCall)
	t.Run("goroutine_early_return_finishes", backgroundEarlyReturnFinishes)
	t.Run("open_fails_after_return", backgroundOpenFails)
	t.Run("limit_refused_at_call", backgroundLimitRefusedAtCall)
	t.Run("start_fails", backgroundStartFails)
	t.Run("no_turn_no_call", backgroundNoTurnNoCall)
}

// The repeated-call guard applies to minion: the third identical call asks
// first (0076-MADR R36).
func TestMinionRepeatGuard_0076(t *testing.T) {
	f := minionRoot(t, "R36", Options{}, minionCall("c1", ""), minionCall("c2", ""), minionCall("c3", ""), llmtest.Text("ok"))
	f.rootPrompt(t, "R36")
	// Every minion call may ask, as any tool that is not read-only does;
	// only the third is the guard's, its question marked repeated.
	var repeated []acp.ToolCallId
	for _, p := range f.outer.Permissions() {
		g, _ := p.Meta[gobble].(map[string]any)
		if _, ok := g["repeated"]; ok {
			repeated = append(repeated, p.ToolCall.ToolCallId)
		}
	}
	if !slices.Equal(repeated, []acp.ToolCallId{"c3"}) {
		t.Errorf("[R36] the repeated-call guard asked for %q, want the third identical minion call alone", repeated)
	}
}

// stepper is a tool that reports n steps through its call's progress sink
// while it runs, as a minion's run does, then waits pause and ends: R58's
// wire, apart from how a minion call waits for its run (R347). Its tests run
// it in a synctest bubble, so pause and the progress timer are on the
// bubble's clock (0095-MADR T1).
type stepper struct {
	n     int
	pause time.Duration
}

func (stepper) Spec() tool.Spec {
	return tool.Spec{Name: "steps", InputSchema: jsontext.Value(`{"type":"object"}`), Annotations: tool.Annotations{ReadOnlyHint: true}}
}

func (s stepper) Run(_ context.Context, _ tool.Call, env tool.Env) (tool.Result, error) {
	var lines []string
	for i := range s.n {
		lines = append(lines, "read a"+strconv.Itoa(i)+".txt")
		env.Progress(tool.Progress{Lines: slices.Clone(lines), Session: "m-1"})
	}
	time.Sleep(s.pause)
	return tool.TextResult("stepped"), nil
}

// A fallback client sees a running call's progress as its content, no more
// often than every 250 ms, and nothing under the minion's id (0076-MADR
// R58), over a tool that reports while it runs (R347).
func TestMinionFallback_0076(t *testing.T) {
	run := func(t *testing.T, s stepper) (f *minionFixture, progress []string) {
		t.Helper()
		synctest.Test(t, func(t *testing.T) {
			f = minionRoot(t, "R58", Options{Tools: []tool.Tool{s}}, llmtest.ToolCall("c1", "steps", "{}"), llmtest.Text("ok"))
			f.rootPrompt(t, "R58")
			for _, u := range f.outer.Updates() {
				if tc := u.Update.ToolCallUpdate; tc != nil && tc.ToolCallId == "c1" && tc.Status == nil && len(tc.Content) > 0 &&
					tc.Content[0].Content != nil && tc.Content[0].Content.Content.Text != nil {
					progress = append(progress, tc.Content[0].Content.Content.Text.Text)
				}
			}
		})
		return f, progress
	}
	t.Run("progress", func(t *testing.T) {
		if _, progress := run(t, stepper{n: 1}); len(progress) != 1 || progress[0] != "read a0.txt" {
			t.Errorf("[R58] the call's progress %q, want its one step", progress)
		}
	})
	t.Run("coalesced", func(t *testing.T) {
		// Ten steps at once: sent one by one they would make ten updates.
		if _, progress := run(t, stepper{n: 10}); len(progress) == 0 || len(progress) >= 10 {
			t.Errorf("[R58] ten quick steps gave %d progress update(s), want them coalesced", len(progress))
		}
	})
	// Seven steps at once, then a pause past 250 ms before the call ends:
	// the first goes at once, and the newest held one when its time comes.
	t.Run("held_then_sent", func(t *testing.T) {
		_, progress := run(t, stepper{n: 7, pause: 600 * time.Millisecond})
		if len(progress) != 2 || progress[0] != "read a0.txt" || !strings.HasSuffix(progress[1], "read a6.txt") {
			t.Errorf("[R58] the call's progress %q, want the first step, then the held newest", progress)
		}
	})
	t.Run("no_minion_id_on_wire", func(t *testing.T) {
		f, _ := run(t, stepper{n: 1})
		for _, u := range f.outer.Updates() {
			if u.SessionId != f.root.id {
				t.Errorf("[R58] the fallback client got an update under %s, want only the root's", u.SessionId)
			}
		}
	})
	t.Run("background_call_open", fallbackBackgroundCallOpen)
	t.Run("report_not_user_text", fallbackReportNotUserText)
	t.Run("append_failure_ends_progress", fallbackAppendFailureEndsProgress)
}

// A minion's steps reach its run's progress sink, the last five, each
// naming its step's title (R58, R347).
func TestMinionRunnerProgress_0076(t *testing.T) {
	var turns []llmtest.Turn
	for i := range 7 {
		turns = append(turns, llmtest.ToolCall("r"+strconv.Itoa(i), "read", `{"path":"a`+strconv.Itoa(i)+`.txt"}`))
	}
	f := minionRoot(t, "R58", Options{})
	f.mu.Lock()
	f.scripts["s2"] = llmtest.NewScript(append(turns, llmtest.Text("done"))...)
	f.mu.Unlock()
	var mu sync.Mutex
	var got []tool.Progress
	run, err := (&minionTask{a: f.a, parent: f.root}).Start(t.Context(), minionJob("read"), func(p tool.Progress) {
		mu.Lock()
		defer mu.Unlock()
		got = append(got, p)
	})
	if err != nil {
		t.Fatalf("[R58] start: %v", err)
	}
	<-run.Done()
	mu.Lock()
	defer mu.Unlock()
	if len(got) == 0 || !strings.Contains(strings.Join(got[0].Lines, "\n"), "a0.txt") {
		t.Fatalf("[R58] the run's progress %+v, want its first read's title first", got)
	}
	if last := got[len(got)-1]; len(last.Lines) != maxProgressLines || !strings.Contains(last.Lines[len(last.Lines)-1], "a6.txt") ||
		last.Session != run.Session() {
		t.Errorf("[R58] the run's last progress %+v, want the last five steps, ending at a6.txt, under %s", last, run.Session())
	}
}

// A spawn after a model switch, naming no model, runs on the session's new
// model (0076-MADR R132).
func TestMinionParentSwitch_0076(t *testing.T) {
	f := minionRoot(t, "R132", Options{}, minionCall("c1", ""), llmtest.Text("ok"), minionCall("c2", ""), llmtest.Text("ok again"))
	// A request that never comes fails the wait, naming it, rather than
	// letting the test carry on out of order (0095-MADR T4).
	minionModel := func(id string) string {
		return reqModel(awaitRequests(t, "R132", f, id))
	}
	f.rootPrompt(t, "R132") // the first spawn, on m
	if got := minionModel("s2"); got != "m" {
		t.Fatalf("[R132] the first minion ran on %q, want m", got)
	}
	if _, err := f.c.Client.SetSessionConfigOption(t.Context(), acp.SetSessionConfigOptionRequest{ValueId: &acp.SetSessionConfigOptionValueId{
		SessionId: f.root.id, ConfigId: configModel, Value: "m2"}}); err != nil {
		t.Fatalf("[R132] switch the root's model: %v", err)
	}
	f.rootPrompt(t, "R132") // the second, after the switch
	f.a.mu.Lock()
	var second string
	for id := range f.root.minions { // the root's minions (0089-MADR BR38, BR61b)
		if id != "s2" {
			second = string(id)
		}
	}
	f.a.mu.Unlock()
	if got := minionModel(second); got != "m2" {
		t.Errorf("[R132] the second minion ran on %q, want m2, the session's model at its spawn", got)
	}
}

func reqModel(reqs []*llm.Request) string {
	if len(reqs) == 0 {
		return ""
	}
	return reqs[0].Model
}

// A minion's end maps to R24's statuses as R151 says (0076-MADR R151, R24).
func TestMinionResult_0076(t *testing.T) {
	outcome := func(t *testing.T, row string, turns ...llmtest.Turn) subagent.Outcome {
		t.Helper()
		f := minionRoot(t, row, Options{})
		f.outer.Allow = false // a minion's forwarded question is refused (MADR Amendment 36, R24's note)
		f.mu.Lock()
		f.scripts["s2"] = llmtest.NewScript(turns...)
		f.mu.Unlock()
		r := &minionTask{a: f.a, parent: f.root}
		run, err := r.Start(t.Context(), minionJob("read", "write"), nil) // no progress sink: dropped
		if err != nil {
			t.Fatalf("[%s] start: %v", row, err)
		}
		testwait.For(t, fmt.Sprintf("[%s] the minion's end", row), run.Done())
		return run.Outcome()
	}
	t.Run("completed", func(t *testing.T) {
		if o := outcome(t, "R151", llmtest.Text("all done")); o.Status != "completed" || o.Text != "all done" || o.Session != "s2" {
			t.Errorf("[R151] outcome %+v, want completed with its text", o)
		}
	})
	t.Run("cut_at_output_limit", func(t *testing.T) {
		cut := llmtest.Turn{Events: []llm.Event{llm.TextDelta{Text: "half a re"}, llm.Done{StopReason: llm.StopMaxTokens}}}
		if o := outcome(t, "R151", cut); o.Status != "completed" || !strings.HasSuffix(o.Text, "\n"+cutAtLimit) {
			t.Errorf("[R151] outcome %+v, want completed with the cut line", o)
		}
	})
	// A reply cut before any text is the cut line alone (R349); its status
	// is cut_at_output_limit's (R151).
	t.Run("cut_with_no_text", func(t *testing.T) {
		cut := llmtest.Turn{Events: []llm.Event{llm.Done{StopReason: llm.StopMaxTokens}}}
		if o := outcome(t, "R349", cut); o.Text != cutAtLimit {
			t.Errorf("[R349] text %q, want the cut line alone", o.Text)
		}
	})
	t.Run("refused", func(t *testing.T) {
		refusal := llmtest.Turn{Events: []llm.Event{llm.Done{StopReason: llm.StopRefusal}}}
		if o := outcome(t, "R151", refusal); o.Status != "failed" || o.Err == nil || o.Err.Error() != "The model refused to continue." {
			t.Errorf("[R151] outcome %+v, want failed with the refusal line", o)
		}
	})
	t.Run("failed", func(t *testing.T) {
		if o := outcome(t, "R151", llmtest.Turn{Err: context.DeadlineExceeded}); o.Status != "failed" || o.Err == nil {
			t.Errorf("[R151] outcome %+v, want failed with its error", o)
		}
	})
	// The files a minion's changing calls name are its own (R24).
	t.Run("touched", func(t *testing.T) {
		// In default mode the write asks; the root's client refuses the
		// minion's forwarded question, so it changes nothing.
		if o := outcome(t, "R24", llmtest.ToolCall("w1", "write", `{"path":"made.txt","content":"x"}`), llmtest.Text("tried")); len(o.Touched) != 0 {
			t.Errorf("[R24] a refused write gave touched %q, want none", o.Touched)
		}
		f := minionRoot(t, "R24", Options{Override: Override{Mode: modeAcceptEdits}})
		// The read completes, so only its kind keeps it out of touched.
		if err := os.WriteFile(filepath.Join(f.root.cwd, "other.txt"), []byte("y"), 0o600); err != nil {
			t.Fatal(err)
		}
		f.mu.Lock()
		f.scripts["s2"] = llmtest.NewScript(llmtest.ToolCall("w1", "write", `{"path":"made.txt","content":"x"}`),
			llmtest.ToolCall("r1", "read", `{"path":"other.txt"}`), llmtest.Text("wrote it"))
		f.mu.Unlock()
		// The job names accept-edits itself, so a ceiling read wrongly
		// (R368's PL368a) fails R368 alone (MADR Amendment 36, R24's note).
		job := minionJob("read", "write")
		job.Mode = modeAcceptEdits
		run, err := (&minionTask{a: f.a, parent: f.root}).Start(t.Context(), job, func(tool.Progress) {})
		if err != nil {
			t.Fatalf("[R24] start: %v", err)
		}
		<-run.Done()
		if o := run.Outcome(); len(o.Touched) != 1 || !strings.HasSuffix(o.Touched[0], "made.txt") || o.ToolCalls != 2 {
			t.Errorf("[R24] outcome %+v, want made.txt touched by the write alone, two calls", o)
		}
	})
	t.Run("cancelled", func(t *testing.T) {
		held := &heldModel{entered: make(chan struct{}), ended: make(chan struct{})}
		f := minionRoot(t, "R151", Options{Provider: func(*provider.ModelData, string, llm.Retry) (llm.Provider, error) { return held, nil }})
		r := &minionTask{a: f.a, parent: f.root}
		run, err := r.Start(t.Context(), minionJob("read"), func(tool.Progress) {})
		if err != nil {
			t.Fatalf("[R151] start: %v", err)
		}
		<-held.entered
		cancelMinion(t, f.a, "R151,BR95", run.Session()) // the user's cancel of the minion (0089-MADR BR95)
		<-run.Done()
		if o := run.Outcome(); o.Status != "cancelled" {
			t.Errorf("[R151] outcome %+v, want cancelled", o)
		}
	})
	// A minion's turn cancelled on its own side, by session/cancel, ends with
	// the stop reason cancelled, mapped to cancelled (R151).
	t.Run("cancelled_turn", func(t *testing.T) {
		held := &heldModel{entered: make(chan struct{}), ended: make(chan struct{})}
		f := minionRoot(t, "R151", Options{Provider: func(*provider.ModelData, string, llm.Retry) (llm.Provider, error) { return held, nil }})
		run, err := (&minionTask{a: f.a, parent: f.root}).Start(t.Context(), minionJob("read"), nil)
		if err != nil {
			t.Fatalf("[R151] start: %v", err)
		}
		<-held.entered
		if err := f.a.Cancel(t.Context(), acp.CancelNotification{SessionId: acp.SessionId(run.Session())}); err != nil {
			t.Fatalf("[R151] cancel: %v", err)
		}
		<-run.Done()
		if o := run.Outcome(); o.Status != "cancelled" || o.Err != nil {
			t.Errorf("[R151] outcome %+v, want cancelled with no error", o)
		}
	})
	// A cancel before the minion's turn has begun still ends it: its
	// prompt's request is cancelled, not only its session (R24). A nil
	// progress sink drops its progress.
	t.Run("cancelled_before_turn", func(t *testing.T) {
		held := &heldModel{entered: make(chan struct{}), ended: make(chan struct{})}
		f := minionRoot(t, "R24", Options{Provider: func(*provider.ModelData, string, llm.Retry) (llm.Provider, error) { return held, nil }})
		run, err := (&minionTask{a: f.a, parent: f.root}).Start(t.Context(), minionJob("read"), nil)
		if err != nil {
			t.Fatalf("[R24] start: %v", err)
		}
		cancelMinion(t, f.a, "R24,BR95", run.Session()) // the user's cancel of the minion (0089-MADR BR95)
		testwait.For(t, "[R24] the end of a minion cancelled before its turn", run.Done())
		if o := run.Outcome(); o.Status != "cancelled" {
			t.Errorf("[R24] outcome %+v, want cancelled", o)
		}
		select {
		case <-held.entered:
			testwait.For(t, "[R24] the cancelled minion's model call to end", held.ended)
		default:
		}
	})
}

// A session's minion defaults: its settings, its model now, every
// configured provider with its state, and smallModel (0076-MADR R303,
// R290, R292, R343).
func TestMinionSessionDefaults_0076(t *testing.T) {
	models := func() ModelChoice {
		return ModelChoice{Provider: "p", Default: "m", Providers: []ProviderChoice{
			{ID: "p", State: StateLive, Models: []string{"m"}}, {ID: "q", State: StateNoCredential}}}
	}
	f := minionRoot(t, "R303", Options{Models: models, Title: TitleOptions{ProviderID: "p", Model: "small"},
		Settings: func(string) SessionSettings {
			return SessionSettings{Subagents: SubagentSettings{Enabled: true, Model: "p/m", Models: []string{"p/*"}, ProjectModels: []string{"p/m"}}}
		}})
	d := f.a.minionDefaults(f.root)
	if d.Setting != "p/m" || !slices.Equal(d.Allowed, []string{"p/*"}) || !slices.Equal(d.ProjectAllowed, []string{"p/m"}) {
		t.Errorf("[R343] defaults %+v, want the session's model setting and both lists", d)
	}
	if d.States["p"] != string(StateLive) || d.States["q"] != string(StateNoCredential) || len(d.States) != 2 {
		t.Errorf("[R303] states %v, want every configured provider with its state", d.States)
	}
	if d.Small != "p/small" || d.Parent != (subagent.Ref{Provider: "p", Model: "m"}) {
		t.Errorf("[R292] small %q, parent %+v; want p/small and p's m", d.Small, d.Parent)
	}
	g := minionRoot(t, "R292", Options{})
	if d := g.a.minionDefaults(g.root); d.Small != "" {
		t.Errorf("[R292] no smallModel gave small %q, want none", d.Small)
	}
}

// A fallback client's report frame does not say the user has seen it
// (0076-MADR R116).
func TestMinionReportFraming_0076(t *testing.T) {
	t.Run("fallback", func(t *testing.T) {
		f := minionRoot(t, "R116", Options{}, minionCall("c1", ""), llmtest.Text("ok"))
		f.rootPrompt(t, "R116")
		got := lastToolResult(f.rootRequest(t, "R116", 1))
		// The framing's own words are R24's; R116 decides only the sentence
		// a spec client's frame adds.
		if !strings.Contains(got, "</minion_report>") || strings.Contains(got, "They have seen it in full above.") {
			t.Errorf("[R116] a fallback client's report %q, want it without the seen-in-full sentence", got)
		}
	})
}

// A call's progress that arrives after the call has ended, as a cancelled
// minion's last step can, goes nowhere: no update follows the call's end,
// and a held update's timer, still to fire, finds nothing to send (R58).
func TestMinionProgressAfterEnd_0076(t *testing.T) {
	// In a synctest bubble over in-memory pipes: the held update's timer fires
	// on the bubble's clock, and synctest.Wait lets every send land before the
	// check (0095-MADR T1).
	g := testwait.New(t)
	synctest.Test(t, func(t *testing.T) {
		toClientR, toClientW := io.Pipe()
		toAgentR, toAgentW := io.Pipe()
		t.Cleanup(func() {
			toAgentW.Close()  //nolint:errcheck,gosec // test cleanup
			toClientR.Close() //nolint:errcheck,gosec // test cleanup
		})
		conn := acp.NewAgentSideConnection(&acptest.ScriptAgent{}, toClientW, toAgentR, acp.WithLogger(slog.New(slog.DiscardHandler)))
		t.Cleanup(func() { _ = conn.Close() }) //nolint:errcheck // test connection
		lines := make(chan string, 16)
		go func() {
			r := bufio.NewReader(toClientR)
			for {
				b, err := r.ReadString('\n')
				if err != nil {
					return
				}
				lines <- b
			}
		}()
		// A connection sends no update before initialize has completed.
		if _, err := io.WriteString(toAgentW, `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":1}}`+"\n"); err != nil {
			t.Fatal(err)
		}
		g.For(t, "the answer to initialize", lines)
		u := newUpdates(t.Context(), conn, "s1")
		call := tool.Call{ID: "c1", Name: "minion"}
		u.progress(call, tool.Progress{Lines: []string{"one"}})
		u.progress(call, tool.Progress{Lines: []string{"two"}})
		u.endProgress("c1")
		u.progress(call, tool.Progress{Lines: []string{"three"}})
		time.Sleep(2 * progressEvery) // on the bubble's clock, past the held update's timer
		synctest.Wait()
		var got []string
		for len(lines) > 0 {
			got = append(got, <-lines)
		}
		if len(got) != 1 || !strings.Contains(got[0], `"one"`) {
			t.Errorf("[R58] the updates sent were %q (send error %v), want only the first, before the call's end", got, u.err)
		}
	})
}
