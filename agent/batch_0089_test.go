package agent_test

import (
	"context"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"

	"github.com/maccavelli/gobble-cli/agent"
	"github.com/maccavelli/gobble-cli/llm"
	"github.com/maccavelli/gobble-cli/llm/llmtest"
	"github.com/maccavelli/gobble-cli/permission"
	"github.com/maccavelli/gobble-cli/tool"
)

// trail is an ordered record shared by a batch's tool and the test's
// consumer: "start c1" (ToolStart), "run c1" (ToolRun), "begin c1" (the
// tool's Start), "end c1" (ToolEnd), "halt c1".
type trail struct {
	mu    sync.Mutex
	lines []string
}

func (r *trail) add(s string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.lines = append(r.lines, s)
}

func (r *trail) all() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.lines)
}

func (r *trail) last() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.lines) == 0 {
		return ""
	}
	return r.lines[len(r.lines)-1]
}

// starter is a tool.Starter. Each Start logs "begin <id>" and whether it
// ran right after its own ToolRun; its wait is wait(id, ctx), or returns
// "report <id>" at once; refuse names calls whose Start is refused; halt
// logs "halt <id>" and calls onHalt.
type starter struct {
	name   string
	log    *trail
	wait   func(id string, ctx context.Context) (tool.Result, error)
	refuse map[string]bool
	onHalt func(id string)
	// misplaced are the calls whose Start did not follow their own ToolRun.
	mu        sync.Mutex
	misplaced []string
	waitCtxs  []context.Context
}

func (s *starter) Spec() tool.Spec {
	return tool.Spec{Name: s.name, InputSchema: jsontext.Value(`{"type":"object"}`)}
}

func (*starter) Run(context.Context, tool.Call, tool.Env) (tool.Result, error) {
	return tool.ErrorResult("starter: Run called; the loop must Start a Starter's call"), nil
}

func (s *starter) Start(_ context.Context, call tool.Call, _ tool.Env) (func(context.Context) (tool.Result, error), func(), error) {
	if s.log.last() != "run "+call.ID {
		s.mu.Lock()
		s.misplaced = append(s.misplaced, call.ID)
		s.mu.Unlock()
	}
	s.log.add("begin " + call.ID)
	if s.refuse[call.ID] {
		return nil, nil, errors.New("refused " + call.ID)
	}
	wait := func(ctx context.Context) (tool.Result, error) {
		s.mu.Lock()
		s.waitCtxs = append(s.waitCtxs, ctx)
		s.mu.Unlock()
		if s.wait != nil {
			return s.wait(call.ID, ctx)
		}
		return tool.TextResult("report " + call.ID), nil
	}
	halt := func() {
		s.log.add("halt " + call.ID)
		if s.onHalt != nil {
			s.onHalt(call.ID)
		}
	}
	return wait, halt, nil
}

// batchRun runs one prompt over provider p with tools and policy, logging
// each ToolStart, ToolRun and ToolEnd into log; stop, when it says so for an
// event, stops the iteration there. It returns the End and the yielded
// error.
func batchRun(t *testing.T, cfg agent.Config, log *trail, stop func(agent.Event) bool) (agent.End, error) {
	t.Helper()
	var end agent.End
	for ev, err := range agent.New(cfg).Run(t.Context(), tool.Env{}, nil, user("go")) {
		if err != nil {
			return end, err
		}
		switch e := ev.(type) {
		case agent.ToolStart:
			log.add("start " + e.Call.ID)
		case agent.ToolRun:
			log.add("run " + e.Call.ID)
		case agent.ToolEnd:
			log.add("end " + e.Call.ID)
		case agent.End:
			end = e
		}
		if stop != nil && stop(ev) {
			return end, nil
		}
	}
	return end, nil
}

// before says a comes before b in lines, both present.
func before(lines []string, a, b string) bool {
	i, j := slices.Index(lines, a), slices.Index(lines, b)
	return i >= 0 && j >= 0 && i < j
}

// TestBatch_0089: consecutive Starter calls start in call order on the loop
// goroutine and are waited for together; any other call closes the batch; a
// refused start leaves the others going; a refused repeat question joins the
// started calls; a consumer stop halts the started calls before their waits
// are joined (0089-MADR A11, A12, T6, DF5, BR133, BR134).
func TestBatch_0089(t *testing.T) {
	t.Run("starts_in_order", batchStartsInOrder)
	t.Run("waits_together", batchWaitsTogether)
	t.Run("results_in_call_order", batchResultsInCallOrder)
	t.Run("one_refused", batchOneRefused)
	t.Run("other_call_closes_batch", batchOtherCallClosesBatch)
	t.Run("repeat_refused_joins_started", batchRepeatRefusedJoinsStarted)
	t.Run("consumer_stops", batchConsumerStops)
}

// threeCalls is a reply of three minion calls, c1 to c3.
func threeCalls() llmtest.Turn {
	return calls("minion", "c1", `{"n":1}`, "c2", `{"n":2}`, "c3", `{"n":3}`)
}

// batchStartsInOrder is TestBatch_0089/starts_in_order.
func batchStartsInOrder(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		log := &trail{}
		s := &starter{name: "minion", log: log}
		p := llmtest.NewScript(threeCalls(), llmtest.Text("done"))
		if _, err := batchRun(t, agent.Config{Provider: p, Tools: []tool.Tool{s}}, log, nil); err != nil {
			t.Fatal(err)
		}
		got := log.all()
		want := []string{"start c1", "run c1", "begin c1", "start c2", "run c2", "begin c2", "start c3", "run c3", "begin c3"}
		if len(got) < len(want) || !slices.Equal(got[:len(want)], want) {
			t.Errorf("[A11] the batch ran %q, want each Start right after its own ToolRun, in call order, before any end: %q", got, want)
		}
		if len(s.misplaced) > 0 {
			t.Errorf("[A11] Start of %v did not follow its own ToolRun on the loop goroutine", s.misplaced)
		}
	})
}

// batchWaitsTogether is TestBatch_0089/waits_together.
func batchWaitsTogether(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		// A barrier: each wait returns only once both have been entered, so
		// waits run one after another never return (a durable deadlock in
		// the bubble fails the test).
		var mu sync.Mutex
		entered := 0
		all := make(chan struct{})
		log := &trail{}
		s := &starter{name: "minion", log: log, wait: func(id string, _ context.Context) (tool.Result, error) {
			mu.Lock()
			if entered++; entered == 2 {
				close(all)
			}
			mu.Unlock()
			<-all
			return tool.TextResult("report " + id), nil
		}}
		p := llmtest.NewScript(calls("minion", "c1", `{"n":1}`, "c2", `{"n":2}`), llmtest.Text("done"))
		end, err := batchRun(t, agent.Config{Provider: p, Tools: []tool.Tool{s}}, log, nil)
		if err != nil || end.StopReason != agent.StopEndTurn {
			t.Errorf("[A11] the turn ended %q (%v), want end_turn after both waits returned together", end.StopReason, err)
		}
	})
}

// batchResultsInCallOrder is TestBatch_0089/results_in_call_order.
func batchResultsInCallOrder(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c2done := make(chan struct{})
		log := &trail{}
		s := &starter{name: "minion", log: log, wait: func(id string, _ context.Context) (tool.Result, error) {
			if id == "c1" {
				<-c2done // c1 ends after c2
			} else {
				defer close(c2done)
			}
			return tool.TextResult("report " + id), nil
		}}
		p := llmtest.NewScript(calls("minion", "c1", `{"n":1}`, "c2", `{"n":2}`), llmtest.Text("done"))
		end, err := batchRun(t, agent.Config{Provider: p, Tools: []tool.Tool{s}}, log, nil)
		if err != nil {
			t.Fatal(err)
		}
		if got := log.all(); !before(got, "end c2", "end c1") {
			t.Errorf("[A11] the ends came %q, want c2's ToolEnd first, as each wait returns", got)
		}
		if got := toolResults(end.Messages); !slices.Equal(got, []string{"c1:report c1", "c2:report c2"}) {
			t.Errorf("[A11] the results are %q, want them in call order", got)
		}
	})
}

// batchOneRefused is TestBatch_0089/one_refused.
func batchOneRefused(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		log := &trail{}
		s := &starter{name: "minion", log: log, refuse: map[string]bool{"c2": true}}
		p := llmtest.NewScript(threeCalls(), llmtest.Text("done"))
		end, err := batchRun(t, agent.Config{Provider: p, Tools: []tool.Tool{s}}, log, nil)
		if err != nil {
			t.Fatal(err)
		}
		want := []string{"c1:report c1", "c2:refused c2", "c3:report c3"}
		if got := toolResults(end.Messages); !slices.Equal(got, want) {
			t.Errorf("[A12] the results are %q, want %q: the refused start's result is its refusal, the others go on", got, want)
		}
		if !slices.Contains(log.all(), "begin c3") {
			t.Errorf("[A12] c3 never started after c2's refusal: %q", log.all())
		}
	})
}

// batchOtherCallClosesBatch is TestBatch_0089/other_call_closes_batch.
func batchOtherCallClosesBatch(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		log := &trail{}
		s := &starter{name: "minion", log: log}
		var ran []int
		reply := llmtest.Turn{Events: []llm.Event{
			llm.ToolCallDone{ID: "c1", Name: "minion", Args: `{"n":1}`},
			llm.ToolCallDone{ID: "r1", Name: "read", Args: `{"n":9}`},
			llm.ToolCallDone{ID: "c2", Name: "minion", Args: `{"n":2}`},
			llm.Done{StopReason: llm.StopToolUse},
		}}
		p := llmtest.NewScript(reply, llmtest.Text("done"))
		if _, err := batchRun(t, agent.Config{Provider: p, Tools: []tool.Tool{s, ping("read", &ran)}}, log, nil); err != nil {
			t.Fatal(err)
		}
		got := log.all()
		if !before(got, "end c1", "start r1") {
			t.Errorf("[BR133] the calls ran %q: want read's ToolStart after c1's ToolEnd, the batch joined before the other call", got)
		}
		if !before(got, "end r1", "begin c2") {
			t.Errorf("[BR133] the calls ran %q: want c2 started after read's ToolEnd, a second batch", got)
		}
	})
}

// batchRepeatRefusedJoinsStarted is TestBatch_0089/repeat_refused_joins_started.
func batchRepeatRefusedJoinsStarted(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		log := &trail{}
		s := &starter{name: "minion", log: log}
		same := calls("minion", "c1", `{"n":1}`, "c2", `{"n":1}`, "c3", `{"n":1}`)
		p := llmtest.NewScript(same, llmtest.Text("never"))
		end, err := batchRun(t, agent.Config{Provider: p, Tools: []tool.Tool{s}, Policy: &asker{allow: false}}, log, nil)
		if err != nil {
			t.Fatal(err)
		}
		want := []string{"c1:report c1", "c2:report c2", "c3:The user stopped this call: the model made the same call 3 times in a row."}
		if got := toolResults(end.Messages); !slices.Equal(got, want) {
			t.Errorf("[BR134] the results are %q, want the started calls' reports kept and the third refused: %q", got, want)
		}
		if got := log.all(); slices.ContainsFunc(got, func(l string) bool { return strings.HasPrefix(l, "halt ") }) {
			t.Errorf("[BR134] the refused repeat halted a started call: %q; want them joined", got)
		}
		if end.StopReason != agent.StopEndTurn || p.Remaining() != 1 {
			t.Errorf("[BR134] the turn ended %q with %d turns left, want end_turn after the reply, no further call", end.StopReason, p.Remaining())
		}
	})
}

// batchConsumerStops is TestBatch_0089/consumer_stops.
func batchConsumerStops(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		// Each wait returns only once every started call is halted, so no wait
		// can return before a halt: a join that waited for the waits before
		// halting would leave every goroutine of the bubble durably blocked, and
		// synctest's deadlock detection fails the test. The order T6 states is
		// enforced so, with no assertion of its own. The consumer stops at c3's
		// ToolStart, after c1 and c2 started.
		log := &trail{}
		var mu sync.Mutex
		halted := map[string]chan struct{}{"c1": make(chan struct{}), "c2": make(chan struct{})}
		returned := map[string]bool{}
		s := &starter{name: "minion", log: log}
		s.onHalt = func(id string) {
			mu.Lock()
			ch := halted[id]
			mu.Unlock()
			if ch != nil {
				close(ch)
			}
		}
		s.wait = func(id string, _ context.Context) (tool.Result, error) {
			mu.Lock()
			all := []chan struct{}{halted["c1"], halted["c2"]}
			mu.Unlock()
			for _, ch := range all {
				<-ch
			}
			mu.Lock()
			returned[id] = true
			mu.Unlock()
			return tool.TextResult("report " + id), nil
		}
		p := llmtest.NewScript(threeCalls(), llmtest.Text("never"))
		stopAt := func(ev agent.Event) bool {
			st, ok := ev.(agent.ToolStart)
			return ok && st.Call.ID == "c3"
		}
		if _, err := batchRun(t, agent.Config{Provider: p, Tools: []tool.Tool{s}}, log, stopAt); err != nil {
			t.Fatal(err)
		}
		synctest.Wait() // the loop's join has run to its end
		got := log.all()
		if !slices.Contains(got, "halt c1") || !slices.Contains(got, "halt c2") {
			t.Errorf("[T6,DF5] the consumer stopped and the started calls were not halted: %q", got)
		}
		s.mu.Lock()
		for _, ctx := range s.waitCtxs {
			if ctx.Err() != nil {
				t.Errorf("[T6,MR14] a wait's context was cancelled (%v), want none", context.Cause(ctx))
			}
		}
		s.mu.Unlock()
		mu.Lock()
		if !returned["c1"] || !returned["c2"] {
			t.Errorf("[T6] the waits returned %v, want both joined before the loop returned", returned)
		}
		mu.Unlock()
	})
}

// TestToolCallCap_0089: a call past MaxToolCalls is refused with R90's
// text; the run waits for its own background work with no model call, then
// makes one closing call with its tools declared and tool choice none, and
// ends limited, also when that call fails or answers with tool calls
// (0089-MADR H5, H3, B8, DF6, BR135).
func TestToolCallCap_0089(t *testing.T) {
	limitText := "Tool-call limit (2) reached. Write your report now from what you have."
	pings := calls("read", "c1", `{"n":1}`, "c2", `{"n":2}`, "c3", `{"n":3}`)
	run := func(t *testing.T, p *llmtest.Script, bg agent.Background) (agent.End, []int, error) {
		t.Helper()
		var ran []int
		cfg := agent.Config{Provider: p, Tools: []tool.Tool{ping("read", &ran)}, MaxToolCalls: 2}
		if bg != nil {
			cfg.Background = bg
		}
		end, err := batchRun(t, cfg, &trail{}, nil)
		return end, ran, err
	}
	t.Run("refused_text", func(t *testing.T) {
		end, ran, err := run(t, llmtest.NewScript(pings, llmtest.Text("my report")), nil)
		if err != nil {
			t.Fatal(err)
		}
		if got := toolResults(end.Messages); len(got) != 3 || got[2] != "c3:"+limitText || !slices.Equal(ran, []int{1, 2}) {
			t.Errorf("[H5,B8] results %q, ran %v; want the third refused with R90's text and only two run", got, ran)
		}
		if end.StopReason != agent.StopMaxTurnRequests {
			t.Errorf("[H5,B8] the run ended %q, want max_turn_requests (limited)", end.StopReason)
		}
	})
	t.Run("waits_for_its_minions", func(t *testing.T) {
		p := llmtest.NewScript(pings, llmtest.Text("my report"))
		var requestsAtWait []int
		bg := &fakeBackground{outstanding: 1, waits: [][]llm.Message{{user("<minion_report>late</minion_report>")}}}
		bg.onWait = func() { requestsAtWait = append(requestsAtWait, len(p.Requests())) }
		end, _, err := run(t, p, bg)
		if err != nil || end.StopReason != agent.StopMaxTurnRequests {
			t.Fatalf("[H5] the run ended %q (%v), want limited", end.StopReason, err)
		}
		reqs := p.Requests()
		if !slices.Equal(requestsAtWait, []int{1}) || len(reqs) != 2 {
			t.Fatalf("[H5] model calls at the wait %v, %d in all; want the wait before any further call, then one closing call", requestsAtWait, len(reqs))
		}
		if last := reqs[1].Messages[len(reqs[1].Messages)-1]; !strings.Contains(fmt.Sprint(last.Content), "late") {
			t.Errorf("[H5] the closing call's last message is %+v, want the minion's report", last)
		}
	})
	t.Run("closing_call_tools_declared", func(t *testing.T) {
		p := llmtest.NewScript(pings, llmtest.Text("my report"))
		if _, _, err := run(t, p, nil); err != nil {
			t.Fatal(err)
		}
		reqs := p.Requests()
		if len(reqs) != 2 {
			t.Fatalf("[H5,DF6] %d model calls, want 2", len(reqs))
		}
		if c := reqs[1]; len(c.Tools) == 0 || c.ToolChoice != "none" {
			t.Errorf("[H5,DF6] the closing call carries tools %s with tool choice %q; want its tools declared and tool choice none", c.Tools, c.ToolChoice)
		}
		if reqs[0].ToolChoice != "" {
			t.Errorf("[H5] the first call carries tool choice %q, want none set", reqs[0].ToolChoice)
		}
	})
	t.Run("closing_call_fails", func(t *testing.T) {
		p := llmtest.NewScript(pings, llmtest.Turn{Err: errors.New("the service failed")})
		end, _, err := run(t, p, nil)
		if err != nil || end.StopReason != agent.StopMaxTurnRequests {
			t.Errorf("[H3] the run ended %q with error %v, want limited and no error", end.StopReason, err)
		}
	})
	t.Run("closing_reply_tool_calls_dropped", func(t *testing.T) {
		closing := llmtest.Turn{Events: []llm.Event{
			llm.TextDelta{Text: "my report"},
			llm.ToolCallDone{ID: "c9", Name: "read", Args: `{"n":9}`},
			llm.Done{StopReason: llm.StopToolUse},
		}}
		var ran []int
		log := &trail{}
		cfg := agent.Config{Provider: llmtest.NewScript(pings, closing), Tools: []tool.Tool{ping("read", &ran)}, MaxToolCalls: 2}
		end, err := batchRun(t, cfg, log, nil)
		if err != nil || end.StopReason != agent.StopMaxTurnRequests {
			t.Fatalf("[BR135] the run ended %q (%v), want limited", end.StopReason, err)
		}
		if slices.Contains(log.all(), "start c9") || slices.Contains(ran, 9) {
			t.Errorf("[BR135] the closing reply's tool call ran: %q, ran %v", log.all(), ran)
		}
		last := end.Messages[len(end.Messages)-1]
		if last.Role != llm.RoleAssistant || len(last.Content) != 1 || last.Content[0].Text != "my report" {
			t.Errorf("[BR135] the run's last message is %+v, want the closing reply's text alone, its tool call dropped", last)
		}
	})
}

var _ permission.Policy = (*asker)(nil)
