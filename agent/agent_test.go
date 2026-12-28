package agent_test

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/maccavelli/gobble-cli/agent"
	"github.com/maccavelli/gobble-cli/internal/testwait"
	"github.com/maccavelli/gobble-cli/llm"
	"github.com/maccavelli/gobble-cli/llm/llmtest"
	"github.com/maccavelli/gobble-cli/permission"
	"github.com/maccavelli/gobble-cli/tool"
	"github.com/maccavelli/gobble-cli/tool/builtin"
)

func user(text string) llm.Message {
	return llm.Message{Role: llm.RoleUser, Content: []llm.Content{{Type: llm.ContentText, Text: text}}}
}

func args(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// collect runs a turn and returns its events and the End.
func collect(ctx context.Context, t *testing.T, a *agent.Agent, env tool.Env, prompt string) ([]agent.Event, agent.End, error) {
	t.Helper()
	var evs []agent.Event
	var end agent.End
	for ev, err := range a.Run(ctx, env, nil, user(prompt)) {
		if err != nil {
			return evs, end, err
		}
		evs = append(evs, ev)
		if e, ok := ev.(agent.End); ok {
			end = e
		}
	}
	return evs, end, nil
}

func TestTextTurn(t *testing.T) {
	s := llmtest.NewScript(llmtest.Text("hello"))
	a := agent.New(agent.Config{Provider: s, Tools: builtin.Tools(), System: "be brief"})
	evs, end, err := collect(t.Context(), t, a, tool.Env{}, "hi")
	if err != nil {
		t.Fatal(err)
	}
	if end.StopReason != agent.StopEndTurn || len(end.Messages) != 2 || end.Messages[1].Content[0].Text != "hello" || end.Usage.OutputTokens != 5 {
		t.Fatalf("end = %+v", end)
	}
	if _, ok := evs[0].(agent.TextDelta); !ok {
		t.Fatalf("first event %T", evs[0])
	}
	req := s.Requests()[0]
	llmtest.AssertSystem(t, req, "be brief")
	llmtest.AssertTools(t, req, builtin.Names()...)
	llmtest.AssertTail(t, req, llm.RoleSystem, llm.RoleUser)
}

// A read call runs, and its result is in the next request.
func TestToolRoundTrip(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "notes.md"), []byte("the secret is 42\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	s := llmtest.NewScript(llmtest.ToolCall("c1", "read", args(t, map[string]string{"path": "notes.md"})), llmtest.Text("it is 42"))
	a := agent.New(agent.Config{Provider: s, Tools: builtin.Tools(), Policy: readOnly{t: t}})
	evs, end, err := collect(t.Context(), t, a, tool.Env{Cwd: dir}, "what is the secret?")
	if err != nil {
		t.Fatal(err)
	}
	var start agent.ToolStart
	var done agent.ToolEnd
	for _, ev := range evs {
		switch ev := ev.(type) {
		case agent.ToolStart:
			start = ev
		case agent.ToolEnd:
			done = ev
		}
	}
	if start.Title != "read notes.md" || done.Result.IsError || !strings.Contains(done.Result.Text(), "the secret is 42") {
		t.Fatalf("start %+v, end %+v", start, done)
	}
	reqs := s.Requests()
	llmtest.AssertTail(t, reqs[1], llm.RoleUser, llm.RoleAssistant, llm.RoleTool)
	result := reqs[1].Messages[len(reqs[1].Messages)-1].Content[0]
	if result.Type != llm.ContentToolResult || result.ToolCallID != "c1" || !strings.Contains(result.Text, "the secret is 42") {
		t.Fatalf("tool result sent = %+v", result)
	}
	call := reqs[1].Messages[len(reqs[1].Messages)-2].Content[0]
	if call.Type != llm.ContentToolCall || call.ToolName != "read" || call.ToolCallID != "c1" {
		t.Fatalf("tool call sent = %+v", call)
	}
	if end.StopReason != agent.StopEndTurn || len(end.Messages) != 4 {
		t.Fatalf("end = %+v", end)
	}
}

// imageTool returns one image after its text.
type imageTool struct{}

func (imageTool) Spec() tool.Spec {
	return tool.Spec{Name: "snap", InputSchema: jsontext.Value(`{"type":"object"}`)}
}

func (imageTool) Run(context.Context, tool.Call, tool.Env) (tool.Result, error) {
	r := tool.TextResult("a picture")
	r.Images = []tool.Image{{MediaType: "image/png", Data: []byte{0x89, 'P', 'N', 'G'}}}
	return r, nil
}

// A tool result's images reach the next request after its output (0036-PLAN P7).
func TestToolResultImage(t *testing.T) {
	s := llmtest.NewScript(llmtest.ToolCall("c1", "snap", "{}"), llmtest.Text("seen"))
	a := agent.New(agent.Config{Provider: s, Tools: []tool.Tool{imageTool{}}})
	if _, _, err := collect(t.Context(), t, a, tool.Env{}, "look"); err != nil {
		t.Fatal(err)
	}
	reqs := s.Requests()
	if len(reqs) < 2 {
		t.Fatalf("%d requests, want the call and the result", len(reqs))
	}
	content := reqs[1].Messages[len(reqs[1].Messages)-1].Content
	if len(content) < 2 || content[0].Type != llm.ContentToolResult || content[0].Text != "a picture" ||
		content[1].Type != llm.ContentImage || content[1].MediaType != "image/png" || !bytes.Equal(content[1].Data, []byte{0x89, 'P', 'N', 'G'}) {
		t.Fatalf("tool message %+v", content)
	}
}

// readOnly allows a call to a read-only tool naming paths only inside the
// workspace, and fails the test if asked about any other: the policy is
// asked about every call, and is told which are read-only (0005-PLAN F6-2
// decision 7).
type readOnly struct{ t *testing.T }

func (d readOnly) Decide(_ context.Context, r permission.Rule) (permission.Decision, error) {
	if !r.ReadOnly || len(r.Outside) != 0 || r.Kind != permission.SubjectPath || len(r.Subjects) == 0 {
		d.t.Errorf("asked about %+v; want a read-only call inside the workspace, with its paths", r)
		return permission.Decision{}, nil
	}
	return permission.Decision{Allow: true}, nil
}

type policy struct {
	allow bool
	rules []permission.Rule
}

func (p *policy) Decide(_ context.Context, r permission.Rule) (permission.Decision, error) {
	p.rules = append(p.rules, r)
	return permission.Decision{Allow: p.allow, Reason: "test"}, nil
}

func TestPolicy(t *testing.T) {
	for _, allow := range []bool{false, true} {
		dir := t.TempDir()
		s := llmtest.NewScript(llmtest.ToolCall("w1", "write", args(t, map[string]string{"path": "a.txt", "content": "x"})), llmtest.Text("ok"))
		p := &policy{allow: allow}
		a := agent.New(agent.Config{Provider: s, Tools: builtin.Tools(), Policy: p})
		if _, _, err := collect(t.Context(), t, a, tool.Env{Cwd: dir}, "write"); err != nil {
			t.Fatal(err)
		}
		_, statErr := os.Stat(filepath.Join(dir, "a.txt"))
		if allow == (statErr != nil) {
			t.Fatalf("allow %v: file exists %v", allow, statErr == nil)
		}
		if len(p.rules) != 1 || p.rules[0].Tool != "write" || p.rules[0].CallID != "w1" || p.rules[0].Title != "write a.txt" ||
			p.rules[0].ReadOnly || p.rules[0].Kind != permission.SubjectPath || !slices.Equal(p.rules[0].Subjects, []string{filepath.Join(dir, "a.txt")}) {
			t.Fatalf("rules = %+v", p.rules)
		}
		sent := s.Requests()[1].Messages
		result := sent[len(sent)-1].Content[0]
		if allow == result.IsError || !allow && !strings.Contains(result.Text, "declined") {
			t.Fatalf("allow %v: result sent %+v", allow, result)
		}
	}
}

type refuse struct{}

func (refuse) Decide(context.Context, permission.Rule) (permission.Decision, error) {
	return permission.Decision{Refusal: "Plan mode is read-only."}, nil
}

// A read of a file outside the workspace roots is asked about although read
// is read-only, with the title saying so, and runs only when allowed. With
// no policy it is refused (0005-MADR "Confinement").
func TestOutsideRoots(t *testing.T) {
	base := t.TempDir()
	work, elsewhere := filepath.Join(base, "work"), filepath.Join(base, "elsewhere")
	for _, d := range []string{work, elsewhere} {
		if err := os.MkdirAll(d, 0o750); err != nil {
			t.Fatal(err)
		}
	}
	secret := filepath.Join(elsewhere, "secret.txt")
	if err := os.WriteFile(secret, []byte("the secret is 42\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	env := tool.Env{Cwd: work, Roots: []string{work}}
	run := func(p permission.Policy) llm.Content {
		t.Helper()
		s := llmtest.NewScript(llmtest.ToolCall("r1", "read", args(t, map[string]string{"path": secret})), llmtest.Text("ok"))
		a := agent.New(agent.Config{Provider: s, Tools: builtin.Tools(), Policy: p})
		if _, _, err := collect(t.Context(), t, a, env, "read it"); err != nil {
			t.Fatal(err)
		}
		sent := s.Requests()[1].Messages
		return sent[len(sent)-1].Content[0]
	}
	for _, allow := range []bool{false, true} {
		p := &policy{allow: allow}
		r := run(p)
		if len(p.rules) != 1 || p.rules[0].Tool != "read" || !strings.HasSuffix(p.rules[0].Title, " (outside the workspace)") ||
			!slices.Equal(p.rules[0].Outside, []string{secret}) || !slices.Equal(p.rules[0].Subjects, []string{secret}) {
			t.Fatalf("allow %v: rules = %+v; want one question about the outside read", allow, p.rules)
		}
		if allow != strings.Contains(r.Text, "the secret is 42") || allow == r.IsError {
			t.Fatalf("allow %v: result sent %+v", allow, r)
		}
	}
	r := run(nil)
	if !r.IsError || !strings.Contains(r.Text, "is outside the workspace") || strings.Contains(r.Text, "the secret is 42") {
		t.Fatalf("no policy: result sent %+v; want a refusal", r)
	}
	// An additional root makes the same file inside: asked as a read-only
	// call inside the workspace, and read.
	env.Roots = append(env.Roots, elsewhere)
	if r := run(readOnly{t: t}); r.IsError || !strings.Contains(r.Text, "the secret is 42") {
		t.Fatalf("inside an additional root: result sent %+v", r)
	}
}

// A shell call's subjects are its simple commands, each with its "always"
// pattern (0005-PLAN F6-3 decisions 2 and 4a); a read-only call with no
// path names the working directory; with no policy every inside call runs
// (0005-PLAN F6-2 decision 3).
func TestPolicySubjects(t *testing.T) {
	dir := t.TempDir()
	s := llmtest.NewScript(
		llmtest.ToolCall("b1", "bash", args(t, map[string]string{"command": "echo hi && git status"})),
		llmtest.ToolCall("f1", "find", args(t, map[string]string{"pattern": "*.go"})),
		llmtest.Text("ok"))
	p := &policy{}
	a := agent.New(agent.Config{Provider: s, Tools: builtin.Tools(), Policy: p})
	if _, _, err := collect(t.Context(), t, a, tool.Env{Cwd: dir}, "go"); err != nil {
		t.Fatal(err)
	}
	if len(p.rules) != 2 {
		t.Fatalf("rules = %+v", p.rules)
	}
	if b := p.rules[0]; b.Tool != "bash" || b.Kind != permission.SubjectCommand || !slices.Equal(b.Subjects, []string{"echo hi", "git status"}) ||
		!slices.Equal(b.Saves, []string{"echo *", "git status *"}) || b.ReadOnly {
		t.Errorf("bash rule = %+v", b)
	}
	if f := p.rules[1]; f.Tool != "find" || f.Kind != permission.SubjectPath || !slices.Equal(f.Subjects, []string{dir}) || !f.ReadOnly {
		t.Errorf("find rule = %+v", f)
	}
	s = llmtest.NewScript(llmtest.ToolCall("w1", "write", args(t, map[string]string{"path": "a.txt", "content": "x"})), llmtest.Text("ok"))
	if _, _, err := collect(t.Context(), t, agent.New(agent.Config{Provider: s, Tools: builtin.Tools()}), tool.Env{Cwd: dir}, "write"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "a.txt")); err != nil {
		t.Fatalf("no policy: the write did not run: %v", err)
	}
}

// A plain shell file command runs as the native tool: its events, its
// policy question and its run are that tool's, and the model reads its
// result after a line naming it, as the answer to its bash call. With the
// native tool not offered, bash runs it (0012-MADR D10; 0005-PLAN F6-3
// decision 9).
func TestShellReroute(t *testing.T) {
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("no bash on PATH")
	}
	dir := t.TempDir()
	write := func() {
		if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write()
	s := llmtest.NewScript(llmtest.ToolCall("b1", "bash", args(t, map[string]string{"command": "rm a.txt"})), llmtest.Text("ok"))
	p := &policy{allow: true}
	evs, _, err := collect(t.Context(), t, agent.New(agent.Config{Provider: s, Tools: builtin.Tools(), Policy: p}), tool.Env{Cwd: dir}, "rm it")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "a.txt")); err == nil {
		t.Fatal("a.txt is still there")
	}
	if len(p.rules) != 1 || p.rules[0].Tool != "delete" || p.rules[0].CallID != "b1" {
		t.Fatalf("rules %+v, want delete's question", p.rules)
	}
	var start agent.ToolStart
	for _, ev := range evs {
		if s, ok := ev.(agent.ToolStart); ok {
			start = s
		}
	}
	if start.Call.Name != "delete" || start.Call.ID != "b1" {
		t.Fatalf("start %+v", start.Call)
	}
	sent := s.Requests()[1].Messages
	if r := sent[len(sent)-1].Content[0]; r.ToolCallID != "b1" || r.ToolName != "bash" || !strings.HasPrefix(r.Text, "bash ran this as gobble's delete tool.\n") {
		t.Fatalf("result %+v", r)
	}
	write()
	without := slices.DeleteFunc(builtin.Tools(), func(tl tool.Tool) bool { return tl.Spec().Name == "delete" })
	s = llmtest.NewScript(llmtest.ToolCall("b1", "bash", args(t, map[string]string{"command": "rm a.txt"})), llmtest.Text("ok"))
	p = &policy{allow: true}
	if _, _, err := collect(t.Context(), t, agent.New(agent.Config{Provider: s, Tools: without, Policy: p}), tool.Env{Cwd: dir}, "rm it"); err != nil {
		t.Fatal(err)
	}
	if len(p.rules) != 1 || p.rules[0].Tool != "bash" {
		t.Fatalf("without delete: rules %+v, want bash's question", p.rules)
	}
}

// A rerouted call's Env names the tool it came from, before its Subject and
// its Run: an intercepted mv into an existing directory is asked about, and
// run, as the path the shell would write. The model's own move keeps to as
// the new path (0037-MADR D1).
func TestReroutedEnv(t *testing.T) {
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("no bash on PATH")
	}
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "d"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "f.txt"), []byte("f"), 0o600); err != nil {
		t.Fatal(err)
	}
	s := llmtest.NewScript(llmtest.ToolCall("b1", "bash", args(t, map[string]string{"command": "mv -f f.txt d"})), llmtest.Text("ok"))
	p := &policy{allow: true}
	if _, _, err := collect(t.Context(), t, agent.New(agent.Config{Provider: s, Tools: builtin.Tools(), Policy: p}), tool.Env{Cwd: dir}, "mv"); err != nil {
		t.Fatal(err)
	}
	want := []string{filepath.Join(dir, "f.txt"), filepath.Join(dir, "d", "f.txt")}
	if len(p.rules) != 1 || p.rules[0].Tool != "move" || !slices.Equal(p.rules[0].Subjects, want) {
		t.Fatalf("rules %+v, want move's question about %q", p.rules, want)
	}
	if _, err := os.Stat(filepath.Join(dir, "d", "f.txt")); err != nil {
		t.Fatalf("the file is not inside d: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "g.txt"), []byte("g"), 0o600); err != nil {
		t.Fatal(err)
	}
	s = llmtest.NewScript(llmtest.ToolCall("m1", "move", args(t, map[string]string{"from": "g.txt", "to": "d"})), llmtest.Text("ok"))
	p = &policy{allow: true}
	if _, _, err := collect(t.Context(), t, agent.New(agent.Config{Provider: s, Tools: builtin.Tools(), Policy: p}), tool.Env{Cwd: dir}, "move"); err != nil {
		t.Fatal(err)
	}
	if want := []string{filepath.Join(dir, "g.txt"), filepath.Join(dir, "d")}; len(p.rules) != 1 || !slices.Equal(p.rules[0].Subjects, want) {
		t.Fatalf("the model's own move: rules %+v, want %q", p.rules, want)
	}
	if _, err := os.Stat(filepath.Join(dir, "g.txt")); err != nil {
		t.Fatalf("the model's own move onto a directory ran: %v", err)
	}
}

// A refusal made without asking is the whole result the model reads.
func TestPolicyRefusal(t *testing.T) {
	dir := t.TempDir()
	s := llmtest.NewScript(llmtest.ToolCall("w1", "write", args(t, map[string]string{"path": "a.txt", "content": "x"})), llmtest.Text("ok"))
	a := agent.New(agent.Config{Provider: s, Tools: builtin.Tools(), Policy: refuse{}})
	if _, _, err := collect(t.Context(), t, a, tool.Env{Cwd: dir}, "write"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "a.txt")); err == nil {
		t.Fatal("a refused write ran")
	}
	sent := s.Requests()[1].Messages
	if r := sent[len(sent)-1].Content[0]; !r.IsError || r.Text != "Plan mode is read-only." {
		t.Fatalf("result %+v", r)
	}
}

func TestUnknownTool(t *testing.T) {
	s := llmtest.NewScript(llmtest.ToolCall("x", "nope", "{}"), llmtest.Text("sorry"))
	a := agent.New(agent.Config{Provider: s})
	if _, _, err := collect(t.Context(), t, a, tool.Env{}, "go"); err != nil {
		t.Fatal(err)
	}
	sent := s.Requests()[1].Messages
	if r := sent[len(sent)-1].Content[0]; !r.IsError || !strings.Contains(r.Text, `no tool named "nope"`) {
		t.Fatalf("result %+v", r)
	}
}

// Cancelling during a running bash ends the turn as cancelled, and every
// call keeps a result. The command waits for a file the test never makes,
// so only the cancel can end it, and a turn that the cancel does not end
// hangs and the hang guard names it (0095-MADR T4, T9).
func TestCancelDuringTool(t *testing.T) {
	s := llmtest.NewScript(llmtest.ToolCall("b1", "bash", args(t, map[string]string{
		"command": ": > started; until [ -e never ]; do sleep 1; done"})))
	a := agent.New(agent.Config{Provider: s, Tools: builtin.Tools()})
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	cwd := t.TempDir()
	type result struct {
		end agent.End
		err error
	}
	done := make(chan result, 1)
	go func() {
		var r result
		for ev, err := range a.Run(ctx, tool.Env{Cwd: cwd}, nil, user("sleep")) {
			if err != nil {
				r.err = err
				break
			}
			if ev, ok := ev.(agent.End); ok {
				r.end = ev
			}
		}
		done <- r
	}()
	testwait.Until(t, "the bash command to start", func() bool {
		_, err := os.Stat(filepath.Join(cwd, "started"))
		return err == nil
	})
	cancel()
	r := testwait.For(t, "the turn's end after the cancel", done)
	if r.err != nil {
		t.Fatal(r.err)
	}
	end := r.end
	if end.StopReason != agent.StopCancelled {
		t.Fatalf("end %+v", end)
	}
	last := end.Messages[len(end.Messages)-1]
	if last.Role != llm.RoleTool || last.Content[0].ToolCallID != "b1" || !last.Content[0].IsError {
		t.Fatalf("last message %+v", last)
	}
}

func TestMaxCalls(t *testing.T) {
	s := llmtest.NewScript(llmtest.ToolCall("1", "read", `{"path":"x"}`), llmtest.ToolCall("2", "read", `{"path":"x"}`), llmtest.Text("never"))
	a := agent.New(agent.Config{Provider: s, Tools: builtin.Tools(), MaxCalls: 2})
	_, end, err := collect(t.Context(), t, a, tool.Env{Cwd: t.TempDir()}, "loop")
	if err != nil || end.StopReason != agent.StopMaxTurnRequests || s.Remaining() != 1 {
		t.Fatalf("end %+v, err %v, remaining %d", end, err, s.Remaining())
	}
}

func TestProviderError(t *testing.T) {
	s := llmtest.NewScript(llmtest.Turn{Err: llm.ErrAuth})
	a := agent.New(agent.Config{Provider: s})
	if _, _, err := collect(t.Context(), t, a, tool.Env{}, "x"); !errors.Is(err, llm.ErrAuth) {
		t.Fatalf("err = %v, want llm.ErrAuth", err)
	}
}

// Reasoning with provider data is kept as its own block, for replay.
func TestThinkingBlocks(t *testing.T) {
	s := llmtest.NewScript(llmtest.Turn{Events: []llm.Event{
		llm.ThinkingDelta{Text: "let me "},
		llm.ThinkingDelta{Text: "think"},
		llm.ThinkingDelta{ProviderData: jsontext.Value(`{"signature":"s"}`)},
		llm.TextDelta{Text: "done"},
		llm.Done{StopReason: llm.StopEndTurn},
	}})
	a := agent.New(agent.Config{Provider: s})
	_, end, err := collect(t.Context(), t, a, tool.Env{}, "x")
	if err != nil {
		t.Fatal(err)
	}
	c := end.Messages[1].Content
	if len(c) != 2 || c[0].Type != llm.ContentThinking || c[0].Text != "let me think" || string(c[0].ProviderData) != `{"signature":"s"}` || c[1].Text != "done" {
		t.Fatalf("assistant content %+v", c)
	}
}

// fakeQueue drains everything at each poll and counts the polls. Run
// yields on the caller's goroutine, so a test fills it from its event loop.
type fakeQueue struct {
	steering, followUps []llm.Message
	polls               int
}

func (q *fakeQueue) Steering() []llm.Message {
	q.polls++
	out := q.steering
	q.steering = nil
	return out
}

func (q *fakeQueue) FollowUps() []llm.Message {
	out := q.followUps
	q.followUps = nil
	return out
}

// lastText is the role and first text of a request's last message.
func lastText(req *llm.Request) (llm.Role, string) {
	m := req.Messages[len(req.Messages)-1]
	if len(m.Content) == 0 {
		return m.Role, ""
	}
	return m.Role, m.Content[0].Text
}

// runQueued runs a turn over q, calling during for each event first.
func runQueued(ctx context.Context, t *testing.T, s *llmtest.Script, q agent.Queue, env tool.Env, during func(agent.Event)) ([]agent.Event, agent.End) {
	t.Helper()
	a := agent.New(agent.Config{Provider: s, Tools: builtin.Tools(), Queue: q})
	var evs []agent.Event
	var end agent.End
	for ev, err := range a.Run(ctx, env, nil, user("go")) {
		if err != nil {
			t.Fatal(err)
		}
		evs = append(evs, ev)
		if during != nil {
			during(ev)
		}
		if e, ok := ev.(agent.End); ok {
			end = e
		}
	}
	return evs, end
}

func readEnv(t *testing.T) tool.Env {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "x"), []byte("x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return tool.Env{Cwd: dir}
}

// A steer queued while a tool runs enters after its result, before the
// next model call, and is reported as Queued first.
func TestSteeringAfterTools(t *testing.T) {
	s := llmtest.NewScript(llmtest.ToolCall("r1", "read", `{"path":"x"}`), llmtest.Text("after"))
	q := &fakeQueue{}
	evs, end := runQueued(t.Context(), t, s, q, readEnv(t), func(ev agent.Event) {
		if _, ok := ev.(agent.ToolRun); ok {
			q.steering = append(q.steering, user("s1"))
		}
	})
	reqs := s.Requests()
	llmtest.AssertTail(t, reqs[1], llm.RoleUser, llm.RoleAssistant, llm.RoleTool, llm.RoleUser)
	if role, text := lastText(reqs[1]); role != llm.RoleUser || text != "s1" {
		t.Fatalf("second request ends with %s %q", role, text)
	}
	var order []string
	for _, ev := range evs {
		switch ev := ev.(type) {
		case agent.ToolEnd:
			order = append(order, "tool end")
		case agent.Queued:
			order = append(order, "queued "+ev.Message.Content[0].Text)
		case agent.Message:
			order = append(order, "message")
		}
	}
	if want := []string{"message", "tool end", "queued s1", "message"}; !slices.Equal(order, want) {
		t.Fatalf("events %v, want %v", order, want)
	}
	if end.StopReason != agent.StopEndTurn || len(end.Messages) != 5 || end.Messages[3].Content[0].Text != "s1" {
		t.Fatalf("end %+v", end)
	}
}

// A steer that arrives during a reply with no tool calls keeps the turn
// going.
func TestSteeringWithoutTools(t *testing.T) {
	s := llmtest.NewScript(llmtest.Text("one"), llmtest.Text("two"))
	q := &fakeQueue{}
	_, end := runQueued(t.Context(), t, s, q, tool.Env{}, func(ev agent.Event) {
		if d, ok := ev.(agent.TextDelta); ok && d.Text == "one" {
			q.steering = append(q.steering, user("more"))
		}
	})
	reqs := s.Requests()
	if len(reqs) != 2 {
		t.Fatalf("%d requests, want 2", len(reqs))
	}
	llmtest.AssertTail(t, reqs[1], llm.RoleUser, llm.RoleAssistant, llm.RoleUser)
	if end.StopReason != agent.StopEndTurn || len(end.Messages) != 4 {
		t.Fatalf("end %+v", end)
	}
}

// A follow-up waits until the turn would end: not after a tool result, but
// after the reply that asks for nothing.
func TestFollowUpWhenTurnEnds(t *testing.T) {
	s := llmtest.NewScript(llmtest.ToolCall("r1", "read", `{"path":"x"}`), llmtest.Text("a"), llmtest.Text("b"))
	q := &fakeQueue{followUps: []llm.Message{user("f")}}
	_, end := runQueued(t.Context(), t, s, q, readEnv(t), nil)
	reqs := s.Requests()
	if len(reqs) != 3 {
		t.Fatalf("%d requests, want 3", len(reqs))
	}
	if role, _ := lastText(reqs[1]); role != llm.RoleTool {
		t.Fatalf("the follow-up entered after the tool result: second request ends with %s", role)
	}
	if role, text := lastText(reqs[2]); role != llm.RoleUser || text != "f" {
		t.Fatalf("third request ends with %s %q", role, text)
	}
	if end.StopReason != agent.StopEndTurn || len(end.Messages) != 6 {
		t.Fatalf("end %+v", end)
	}
}

// A steer queued before the turn enters after the prompt, before the first
// model call.
func TestSteeringAtStart(t *testing.T) {
	s := llmtest.NewScript(llmtest.Text("ok"))
	q := &fakeQueue{steering: []llm.Message{user("early")}}
	runQueued(t.Context(), t, s, q, tool.Env{}, nil)
	req := s.Requests()[0]
	llmtest.AssertTail(t, req, llm.RoleUser, llm.RoleUser)
	if _, text := lastText(req); text != "early" {
		t.Fatalf("first request ends with %q", text)
	}
}

// Nothing is polled once the turn is cancelled.
func TestNoPollAfterCancel(t *testing.T) {
	s := llmtest.NewScript(llmtest.ToolCall("b1", "bash", `{"command":"sleep 30"}`))
	q := &fakeQueue{}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	_, end := runQueued(ctx, t, s, q, tool.Env{Cwd: t.TempDir()}, func(ev agent.Event) {
		if _, ok := ev.(agent.ToolRun); ok {
			q.steering = append(q.steering, user("late"))
			q.followUps = append(q.followUps, user("later"))
			time.AfterFunc(100*time.Millisecond, cancel)
		}
	})
	if end.StopReason != agent.StopCancelled || q.polls != 1 || len(q.steering) != 1 || len(q.followUps) != 1 {
		t.Fatalf("end %s, polls %d, left %d steering and %d follow-ups", end.StopReason, q.polls, len(q.steering), len(q.followUps))
	}
}

// stub is a read-only tool named name with the given exposure and family,
// returning a text result.
func stub(name string, exposure tool.Exposure, family string) tool.Tool {
	return tool.New(name, name+" does a thing.", func(context.Context, struct{}, tool.Env) (string, error) { return name + " ran", nil },
		tool.WithExposure(exposure), tool.WithFamily(family), tool.WithAnnotations(tool.Annotations{ReadOnlyHint: true}))
}

// searchStub is a tool_search that loads load, and records the deferred
// specs each call is given.
func searchStub(load []string, seen *[][]string) tool.Tool {
	return tool.New("tool_search", "Find deferred tools.", func(_ context.Context, _ struct{}, env tool.Env) (tool.Result, error) {
		var names []string
		for _, s := range env.Deferred {
			names = append(names, s.Name)
		}
		*seen = append(*seen, names)
		r := tool.TextResult("loaded")
		r.Load = load
		return r, nil
	}, tool.WithAnnotations(tool.Annotations{ReadOnlyHint: true}))
}

func exposureTools() []tool.Tool {
	return []tool.Tool{
		stub("a", "", ""),
		stub("b", tool.ExposureDeferred, "f"),
		stub("c", tool.ExposureDeferred, "f"),
		stub("d", tool.ExposureDeferred, ""),
		stub("h", tool.ExposureHidden, ""),
	}
}

// Deferred and hidden tools are not sent, and tool_search is offered only
// while something is deferred (0012-MADR D7, D9).
func TestExposureTiers(t *testing.T) {
	var seen [][]string
	s := llmtest.NewScript(llmtest.Text("ok"))
	a := agent.New(agent.Config{Provider: s, Tools: exposureTools(), Search: searchStub(nil, &seen)})
	if _, _, err := collect(t.Context(), t, a, tool.Env{}, "hi"); err != nil {
		t.Fatal(err)
	}
	llmtest.AssertTools(t, s.Requests()[0], "a", "tool_search")

	none := llmtest.NewScript(llmtest.Text("ok"))
	b := agent.New(agent.Config{Provider: none, Tools: []tool.Tool{stub("a", "", ""), stub("h", tool.ExposureHidden, "")}, Search: searchStub(nil, &seen)})
	if _, _, err := collect(t.Context(), t, b, tool.Env{}, "hi"); err != nil {
		t.Fatal(err)
	}
	llmtest.AssertTools(t, none.Requests()[0], "a")
}

// A load adds the tool and its whole family to the next request of the
// same turn, after the tools already sent; tool_search was given the
// deferred tools, hidden ones not among them; a Loaded event follows the
// call's ToolEnd; a later load appends again (0005-PLAN F1d-2).
func TestLoadInTurn(t *testing.T) {
	var seen [][]string
	s := llmtest.NewScript(
		llmtest.ToolCall("s1", "tool_search", `{}`),
		llmtest.ToolCall("b1", "b", `{}`),
		llmtest.Text("done"),
	)
	a := agent.New(agent.Config{Provider: s, Tools: exposureTools(), Search: searchStub([]string{"b", "nope"}, &seen)})
	evs, end, err := collect(t.Context(), t, a, tool.Env{}, "find it")
	if err != nil || end.StopReason != agent.StopEndTurn {
		t.Fatalf("turn: %v, %s", err, end.StopReason)
	}
	reqs := s.Requests()
	llmtest.AssertTools(t, reqs[0], "a", "tool_search")
	llmtest.AssertTools(t, reqs[1], "a", "tool_search", "b", "c")
	llmtest.AssertTools(t, reqs[2], "a", "tool_search", "b", "c")
	if len(seen) != 1 || !slices.Equal(seen[0], []string{"b", "c", "d"}) {
		t.Fatalf("tool_search saw %v; want the deferred b, c and d", seen)
	}
	var order []string
	for _, ev := range evs {
		switch ev := ev.(type) {
		case agent.ToolEnd:
			order = append(order, "end:"+ev.Call.Name)
		case agent.Loaded:
			order = append(order, "loaded:"+strings.Join(ev.Names, ","))
		}
	}
	if got := strings.Join(order, " "); got != "end:tool_search loaded:b,c end:b" {
		t.Fatalf("events %s", got)
	}
	if res := end.Messages[4].Content[0]; res.ToolName != "b" || res.IsError || res.Text != "b ran" {
		t.Fatalf("the loaded tool's call = %+v", res)
	}
}

// Tools loaded by an earlier prompt are sent as direct tools, after the
// others and tool_search, in load order; a hidden tool cannot be called
// (0012-MADR D9, D19).
func TestLoadedFromConfig(t *testing.T) {
	var seen [][]string
	s := llmtest.NewScript(llmtest.ToolCall("h1", "h", `{}`), llmtest.Text("ok"))
	a := agent.New(agent.Config{Provider: s, Tools: exposureTools(), Search: searchStub(nil, &seen), Loaded: []string{"d", "b"}})
	_, end, err := collect(t.Context(), t, a, tool.Env{}, "hi")
	if err != nil {
		t.Fatal(err)
	}
	llmtest.AssertTools(t, s.Requests()[0], "a", "tool_search", "d", "b")
	if res := end.Messages[2].Content[0]; !res.IsError || !strings.Contains(res.Text, `no tool named "h"`) {
		t.Fatalf("a call to the hidden tool = %+v", res)
	}
}

// A load keeps its place at the next prompt: the prompt after a turn that
// loaded b, and with it c, sends the tools that turn's last request sent,
// byte for byte (0012-MADR D19, F23).
func TestToolsStableAcrossPrompts(t *testing.T) {
	var seen [][]string
	first := llmtest.NewScript(llmtest.ToolCall("s1", "tool_search", `{}`), llmtest.Text("done"))
	a := agent.New(agent.Config{Provider: first, Tools: exposureTools(), Search: searchStub([]string{"b"}, &seen)})
	if _, _, err := collect(t.Context(), t, a, tool.Env{}, "find it"); err != nil {
		t.Fatal(err)
	}
	reqs := first.Requests()
	last := reqs[len(reqs)-1]
	llmtest.AssertTools(t, last, "a", "tool_search", "b", "c")

	next := llmtest.NewScript(llmtest.Text("ok"))
	b := agent.New(agent.Config{Provider: next, Tools: exposureTools(), Search: searchStub(nil, &seen), Loaded: []string{"b", "c"}})
	if _, _, err := collect(t.Context(), t, b, tool.Env{}, "again"); err != nil {
		t.Fatal(err)
	}
	if got := next.Requests()[0].Tools; string(got) != string(last.Tools) {
		t.Fatalf("the next prompt's tools\n%s\nwant the last request's\n%s", got, last.Tools)
	}
}

// deferredNames are the names a request's Deferred specs carry.
func deferredNames(t *testing.T, r *llm.Request) []string {
	t.Helper()
	if len(r.Deferred) == 0 {
		return nil
	}
	var specs []tool.Spec
	if err := json.Unmarshal(r.Deferred, &specs); err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, s := range specs {
		out = append(out, s.Name)
	}
	return out
}

// resultFor is the tool result for call id among msgs.
func resultFor(t *testing.T, msgs []llm.Message, id string) llm.Content {
	t.Helper()
	for _, m := range msgs {
		for _, c := range m.Content {
			if c.Type == llm.ContentToolResult && c.ToolCallID == id {
				return c
			}
		}
	}
	t.Fatalf("no result for %s in %+v", id, msgs)
	return llm.Content{}
}

// Every request names the deferred tools, loaded or not, and the search;
// the result that loaded tools names them, families included, and its
// Loaded event its call; Tools is as before; and with nothing deferred,
// neither field is set (0012-MADR D16, D18).
func TestLoadRecordedOnResult(t *testing.T) {
	var seen [][]string
	s := llmtest.NewScript(llmtest.ToolCall("s1", "tool_search", `{}`), llmtest.Text("done"))
	a := agent.New(agent.Config{Provider: s, Tools: exposureTools(), Search: searchStub([]string{"b"}, &seen)})
	evs, _, err := collect(t.Context(), t, a, tool.Env{}, "find it")
	if err != nil {
		t.Fatal(err)
	}
	reqs := s.Requests()
	for i, r := range reqs {
		if got := deferredNames(t, r); !slices.Equal(got, []string{"b", "c", "d"}) || r.Search != "tool_search" {
			t.Fatalf("request %d: Deferred %q, Search %q; want b, c, d and tool_search", i, got, r.Search)
		}
	}
	llmtest.AssertTools(t, reqs[1], "a", "tool_search", "b", "c")
	if res := resultFor(t, reqs[1].Messages, "s1"); !slices.Equal(res.Loads, []string{"b", "c"}) {
		t.Fatalf("the search's result loads %q, want b and c", res.Loads)
	}
	var loaded []agent.Loaded
	for _, ev := range evs {
		if l, ok := ev.(agent.Loaded); ok {
			loaded = append(loaded, l)
		}
	}
	if len(loaded) != 1 || loaded[0].CallID != "s1" || !slices.Equal(loaded[0].Names, []string{"b", "c"}) {
		t.Fatalf("Loaded events %+v, want one for s1 naming b and c", loaded)
	}

	none := llmtest.NewScript(llmtest.Text("ok"))
	b := agent.New(agent.Config{Provider: none, Tools: []tool.Tool{stub("a", "", "")}, Search: searchStub(nil, &seen)})
	if _, _, err := collect(t.Context(), t, b, tool.Env{}, "hi"); err != nil {
		t.Fatal(err)
	}
	if r := none.Requests()[0]; len(r.Deferred) != 0 || r.Search != "" {
		t.Fatalf("nothing deferred: Deferred %s, Search %q", r.Deferred, r.Search)
	}
}

// declineGrantable declines every call, as one a grant could cover.
type declineGrantable struct{}

func (declineGrantable) Decide(context.Context, permission.Rule) (permission.Decision, error) {
	return permission.Decision{Grantable: true}, nil
}

// A declined call that loads the permissions family names the load on its
// own result, and its Loaded event names the call (0012-MADR D16, D18).
func TestGrantLoadRecordedOnResult(t *testing.T) {
	w := tool.New("w", "w writes a thing.", func(context.Context, struct{}, tool.Env) (string, error) { return "wrote", nil })
	tools := []tool.Tool{w, stub("rp", tool.ExposureDeferred, tool.FamilyPermissions)}
	s := llmtest.NewScript(llmtest.ToolCall("w1", "w", `{}`), llmtest.Text("done"))
	var seen [][]string
	a := agent.New(agent.Config{Provider: s, Tools: tools, Policy: declineGrantable{}, Search: searchStub(nil, &seen)})
	evs, end, err := collect(t.Context(), t, a, tool.Env{}, "write it")
	if err != nil {
		t.Fatal(err)
	}
	if res := resultFor(t, end.Messages, "w1"); !res.IsError || !slices.Equal(res.Loads, []string{"rp"}) {
		t.Fatalf("the declined call's result %+v, want an error that loads rp", res)
	}
	i := slices.IndexFunc(evs, func(ev agent.Event) bool { _, ok := ev.(agent.Loaded); return ok })
	if i < 0 || evs[i].(agent.Loaded).CallID != "w1" {
		t.Fatalf("no Loaded event for w1 in %+v", evs)
	}
}

// tool_search stays while a tool is deferred, loaded or not, so a session
// whose every deferred tool has loaded does not lose it (0012-MADR D19).
func TestSearchStaysWhenAllLoaded(t *testing.T) {
	var seen [][]string
	s := llmtest.NewScript(llmtest.Text("ok"))
	a := agent.New(agent.Config{Provider: s, Tools: exposureTools(), Search: searchStub(nil, &seen), Loaded: []string{"b", "c", "d"}})
	if _, _, err := collect(t.Context(), t, a, tool.Env{}, "hi"); err != nil {
		t.Fatal(err)
	}
	llmtest.AssertTools(t, s.Requests()[0], "a", "tool_search", "b", "c", "d")
}

// Every model call of a turn carries the config's cache hint, the tool
// loop's later calls included; with none set, none asks (0021-MADR D2).
func TestCacheOnEveryCall(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "notes.md"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, cache := range []llm.CacheRetention{llm.CacheLong, llm.CacheNone} {
		s := llmtest.NewScript(llmtest.ToolCall("c1", "read", args(t, map[string]string{"path": "notes.md"})), llmtest.Text("done"))
		a := agent.New(agent.Config{Provider: s, Tools: builtin.Tools(), Policy: readOnly{t: t}, Cache: cache})
		if _, _, err := collect(t.Context(), t, a, tool.Env{Cwd: dir}, "read it"); err != nil {
			t.Fatal(err)
		}
		reqs := s.Requests()
		if len(reqs) != 2 || reqs[0].Cache != cache || reqs[1].Cache != cache {
			t.Fatalf("cache %q: %d requests, want 2 each asking %q", cache, len(reqs), cache)
		}
	}
}

// argsSpy is a tool that keeps the arguments it was called with.
type argsSpy struct{ got *string }

func (argsSpy) Spec() tool.Spec {
	return tool.Spec{Name: "spy", Description: "spy keeps its arguments.", InputSchema: jsontext.Value(`{"type":"object"}`)}
}

func (s argsSpy) Run(_ context.Context, c tool.Call, _ tool.Env) (tool.Result, error) {
	*s.got = string(c.Args)
	return tool.TextResult("kept"), nil
}

// A tool call's arguments take the session file's form as they arrive: the
// tool is run with them, and the turn's next request carries them, in that
// form, so the live session sends what a reload sends. Text that is not a
// JSON object reaches both unchanged, except the empty text, which is "{}"
// (0037-MADR D42, D44; Q13).
func TestArgsTakeTheStoresForm(t *testing.T) {
	for _, tc := range []struct{ name, given, want string }{
		{"spaced object", `{"path": "x"}`, `{"path":"x"}`},
		{"invalid", `{"path":`, `{"path":`},
		{"empty", ``, `{}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var ran string
			s := llmtest.NewScript(llmtest.ToolCall("s1", "spy", tc.given), llmtest.Text("done"))
			a := agent.New(agent.Config{Provider: s, Tools: []tool.Tool{argsSpy{got: &ran}}})
			if _, _, err := collect(t.Context(), t, a, tool.Env{}, "go"); err != nil {
				t.Fatal(err)
			}
			if ran != tc.want {
				t.Errorf("the tool ran with %q, want %q", ran, tc.want)
			}
			var sent []string
			for _, m := range s.Requests()[1].Messages {
				for _, c := range m.Content {
					if c.Type == llm.ContentToolCall {
						sent = append(sent, c.ToolArgs)
					}
				}
			}
			if !slices.Equal(sent, []string{tc.want}) {
				t.Errorf("the next request carries the call's arguments %q, want [%q]", sent, tc.want)
			}
		})
	}
}

// A stream that fails after its first delta, with a failure no retry
// takes, ends the turn with its error: the delta has reached the consumer,
// the call's message carries the error, no end follows, and the call is
// not sent again, even with the cut retry on (0005-PLAN F4-1b, made
// executable as F4-1b-1; 0031-MADR D3; 0070-MADR D2, G42, as the owner's
// "Retarget to a non-retried failure (Recommended)").
func TestMidStreamFailure(t *testing.T) {
	refused := &llm.APIError{Status: 400, Err: errors.New("scripted, not retried")}
	s := llmtest.NewScript(llmtest.Turn{Events: []llm.Event{llm.TextDelta{Text: "par"}}, Err: refused},
		llmtest.Text("never"))
	a := agent.New(agent.Config{Provider: s, Retry: &llm.Retry{AfterCut: true}})
	evs, _, err := collect(t.Context(), t, a, tool.Env{}, "hi")
	if !errors.Is(err, refused) {
		t.Fatalf("err %v, want the 400", err)
	}
	var deltas []string
	var kept []agent.Message
	for _, ev := range evs {
		switch e := ev.(type) {
		case agent.TextDelta:
			deltas = append(deltas, e.Text)
		case agent.Message:
			kept = append(kept, e)
		case agent.End:
			t.Errorf("an agent.End after a failed stream: %+v", e)
		}
	}
	if !slices.Equal(deltas, []string{"par"}) {
		t.Errorf("text deltas %q, want [\"par\"]", deltas)
	}
	if len(kept) != 1 || !errors.Is(kept[0].Err, refused) || textOf(kept[0].Message) != "par" {
		t.Errorf("messages %+v, want one carrying the 400 and the text par", kept)
	}
	if n := len(s.Requests()); n != 1 {
		t.Errorf("%d requests, want 1: a call that has shown text is not sent again", n)
	}
}
