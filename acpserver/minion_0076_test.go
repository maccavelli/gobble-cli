package acpserver

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"io"
	"iter"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	acp "github.com/maccavelli/acp-go-sdk2"
	sdkacptest "github.com/maccavelli/acp-go-sdk2/acptest"

	"github.com/maccavelli/gobble-cli/acpclient/acptest"
	"github.com/maccavelli/gobble-cli/internal/testwait"
	"github.com/maccavelli/gobble-cli/jsonx"
	"github.com/maccavelli/gobble-cli/llm"
	"github.com/maccavelli/gobble-cli/llm/llmtest"
	"github.com/maccavelli/gobble-cli/llm/provider"
	"github.com/maccavelli/gobble-cli/permission"
	"github.com/maccavelli/gobble-cli/session"
	"github.com/maccavelli/gobble-cli/session/jsonl"
	"github.com/maccavelli/gobble-cli/subagent"
	"github.com/maccavelli/gobble-cli/tool"
	"github.com/maccavelli/gobble-cli/tool/builtin"
)

// frameLog is a writer a test reads back, such as a logger's: one
// JSON-RPC message, or one log line, a line.
type frameLog struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (f *frameLog) Write(p []byte) (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.buf.Write(p)
}

// wireFrame is one JSON-RPC message.
type wireFrame struct {
	Method string         `json:"method"`
	Params map[string]any `json:"params"`
}

// minionFixture is an Agent with an outer client and a root session, and a
// script per session id.
type minionFixture struct {
	a     *Agent
	c     *acptest.Conn
	outer *acptest.Client // the outer client: its updates and permission requests
	root  *liveSession

	mu      sync.Mutex
	scripts map[string]*llmtest.Script
}

// minionTestTools are the fixture's agent tools.
func minionTestTools() []tool.Tool {
	return []tool.Tool{builtin.Read(), builtin.Write(), builtin.Edit(), builtin.Bash(), builtin.Grep(), builtin.Todo(), builtin.Find()}
}

// startMinions starts an Agent with opts, its Provider and ProviderFor
// answering from the fixture's scripts unless opts sets them, initializes
// an outer client offering caps, and opens the root with root's request
// (its cwd a new directory when empty).
func startMinions(t *testing.T, row string, opts Options, caps acp.ClientCapabilities, root acp.NewSessionRequest) *minionFixture {
	t.Helper()
	return startMinionsWith(t, row, opts, caps, root, nil)
}

// startMinionsWith is startMinions whose outer connection serves wrap's
// client around the fixture's outer client, when wrap is set.
func startMinionsWith(t *testing.T, row string, opts Options, caps acp.ClientCapabilities, root acp.NewSessionRequest,
	wrap func(*acptest.Client) acp.Client,
) *minionFixture {
	t.Helper()
	f := &minionFixture{scripts: map[string]*llmtest.Script{}}
	if opts.NewID == nil {
		opts.NewID = counterIDs()
	}
	if opts.Tools == nil {
		opts.Tools = minionTestTools()
	}
	if opts.Provider == nil {
		opts.Provider = func(_ *provider.ModelData, sid string, _ llm.Retry) (llm.Provider, error) { return f.script(sid), nil }
	}
	f.a = New(opts)
	t.Cleanup(func() {
		if err := f.a.Close(); err != nil {
			t.Errorf("[%s] close: %v", row, err)
		}
	})
	f.outer = &acptest.Client{Allow: true}
	var client acp.Client = f.outer
	if wrap != nil {
		client = wrap(f.outer)
	}
	f.c = connectConcurrent(t, f.a, client)
	f.a.SetConnection(f.c.Agent)
	if _, err := f.c.Client.Initialize(t.Context(), acp.InitializeRequest{ProtocolVersion: acp.ProtocolVersionNumber, ClientCapabilities: caps}); err != nil {
		t.Fatalf("[%s] initialize: %v", row, err)
	}
	if root.Cwd == "" {
		root.Cwd = t.TempDir()
	}
	if root.McpServers == nil {
		root.McpServers = []acp.McpServer{}
	}
	resp, err := f.c.Client.NewSession(t.Context(), root)
	if err != nil {
		t.Fatalf("[%s] the root: %v", row, err)
	}
	f.root = f.session(resp.SessionId)
	return f
}

// connectConcurrent is acptest.Connect whose agent side serves prompts under
// Serve's own overlap policy, acp.PromptOverlapConcurrent, so a second
// prompt on a session whose turn runs is refused by claimTurn, as through
// Serve, rather than superseding the first (0089-MADR BR96, MR15). The pipes
// close, and both connections and their handlers are awaited, when the test
// ends; one that never stops fails the test at its hang deadline, as
// acptest.Connect's (0095-MADR T9).
func connectConcurrent(t *testing.T, agent acp.Agent, client acp.Client) *acptest.Conn {
	t.Helper()
	g := outerGuard(t)
	rec := &sdkacptest.Recorder{}
	toAgentR, toAgentW := io.Pipe()
	toClientR, toClientW := io.Pipe()
	quiet := acp.WithLogger(slog.New(slog.DiscardHandler))
	c := &acptest.Conn{
		Agent:    acp.NewAgentSideConnection(agent, toClientW, toAgentR, quiet, acp.WithPromptOverlapPolicy(acp.PromptOverlapConcurrent)),
		Client:   acp.NewClientSideConnection(client, rec.Writer(toAgentW), rec.Reader(toClientR), quiet),
		Recorder: rec,
	}
	t.Cleanup(func() {
		for _, err := range []error{toAgentW.Close(), toClientW.Close()} {
			if err != nil {
				t.Errorf("connectConcurrent: close pipe: %v", err)
			}
		}
		ctx, cancel := context.Background(), context.CancelFunc(func() {})
		if g != nil {
			ctx, cancel = g.Context(t, "connectConcurrent: both connections and their handlers to stop after their pipes closed")
		}
		defer cancel()
		for _, conn := range []*acp.Connection{c.Agent.Connection(), c.Client.Connection()} {
			if err := conn.WaitContext(ctx); err != nil && ctx.Err() != nil {
				return // the guard has failed t, naming the wait
			}
		}
	})
	return c
}

// script is session sid's script, made with one "done" reply when the test
// set none.
func (f *minionFixture) script(sid string) *llmtest.Script {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.scripts[sid] == nil {
		f.scripts[sid] = llmtest.NewScript(llmtest.Text("done"))
	}
	return f.scripts[sid]
}

// rootConn is the root's minionConn, read under the Agent's mu: nil before
// its first minion and after its close (0089-MADR BR61a, BR61b; it reads
// where the deleted accessor link read the holder's client).
func (f *minionFixture) rootConn() *minionConn {
	f.a.mu.Lock()
	defer f.a.mu.Unlock()
	return f.root.minionConn
}

// holdsMinions is whether the root's liveSession.minions holds a session,
// read under the Agent's mu: where the deleted accessor's `link() != nil`
// was read (0089-MADR BR61b, kept by the owner's ruling of 2026-12-23,
// "Keep f.link()").
func (f *minionFixture) holdsMinions() bool {
	f.a.mu.Lock()
	defer f.a.mu.Unlock()
	return len(f.root.minions) > 0
}

// session is live session id, a root or a minion, found by sessionFor:
// a minion through its root's holder (0089-MADR BR38); nil for a run with no
// session yet and for an unknown id.
func (f *minionFixture) session(id acp.SessionId) *liveSession {
	s, _ := f.a.sessionFor(id)
	return s
}

// sessionLocked is session that id names, a root in the Agent's sessions or
// a minion in its root's set (0089-MADR BR38, BR61a); f.a.mu is held.
func (f *minionFixture) sessionLocked(id acp.SessionId) *liveSession {
	if s := f.a.sessions[id]; s != nil {
		return s
	}
	for _, root := range f.a.sessions {
		if m := root.minions[id]; m != nil {
			return m
		}
	}
	return nil
}

// hidden says session id is a minion's: not in the Agent's sessions, found
// by sessionFor through its root's holder (0089-MADR BR36's reading of
// BR20's and BR22's "hidden").
func (f *minionFixture) hidden(id acp.SessionId) bool {
	f.a.mu.Lock()
	_, root := f.a.sessions[id]
	f.a.mu.Unlock()
	return !root && f.session(id) != nil
}

// standIn gives depth-1 minion m, opened or ended outside a run, a live node
// in its root's tree standing for its run, which a depth-2 start under it
// needs (A8): admitted, committed, waited into Opening and moved to Running.
// It has no run binding. A node of m's still live is waited out first, since
// a run's Done closes before its Tree.End. The node ends at the test's
// cleanup (0089-MADR BR43, BR49).
func (f *minionFixture) standIn(t *testing.T, row string, m *liveSession) {
	t.Helper()
	tree := f.root.runs
	if tree == nil {
		t.Fatalf("[%s] the root has no tree: open a minion first", row)
	}
	waitCond(t, fmt.Sprintf("[%s] %s's run to end its node", row, m.id), func() bool {
		_, live := tree.Lookup(string(m.id))
		return !live
	})
	g, err := tree.Admit(subagent.Admission{ID: string(m.id), Depth: 1})
	if err != nil {
		t.Fatalf("[%s] stand-in for %s: %v", row, m.id, err)
	}
	n := g.Commit()
	if err := tree.WaitSlot(t.Context(), n); err != nil {
		t.Fatalf("[%s] stand-in for %s: %v", row, m.id, err)
	}
	if err := tree.Move(n, subagent.Opened); err != nil {
		t.Fatalf("[%s] stand-in for %s: %v", row, m.id, err)
	}
	// Restated by 0089-MADR BR56: a goroutine waits for the node's stop, by
	// Tree.Shutdown or Tree.Stop, read through the tree's exported API
	// (Tree.Lookup's Stopping mark), and then ends it as an owner would,
	// writing nothing; the cleanup ends it only when the goroutine has not,
	// and joins the goroutine.
	var mu sync.Mutex
	ended := false
	end := func() error {
		mu.Lock()
		defer mu.Unlock()
		if ended {
			return nil
		}
		ended = true
		return errors.Join(tree.Move(n, subagent.Cancelled), tree.End(n, subagent.EndWritten))
	}
	quit, joined := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(joined)
		for {
			if got, live := tree.Lookup(string(m.id)); !live || got.Stopping {
				if live {
					if err := end(); err != nil {
						t.Errorf("[%s] end the stopped stand-in for %s: %v", row, m.id, err)
					}
				}
				return
			}
			select {
			case <-quit:
				return
			case <-time.After(time.Millisecond):
			}
		}
	}()
	t.Cleanup(func() {
		close(quit)
		<-joined
		if err := end(); err != nil {
			t.Errorf("[%s] end the stand-in for %s: %v", row, m.id, err)
		}
	})
}

// open opens job's minion, id, under parent, and fails the test, tagged
// row, when it cannot.
func (f *minionFixture) open(t *testing.T, row string, parent *liveSession, job subagent.Job, id acp.SessionId) *liveSession {
	t.Helper()
	s, err := f.a.openMinion(t.Context(), parent, job, id)
	if err != nil || s == nil {
		t.Fatalf("[%s] open minion %s: %v, %v", row, id, s, err)
	}
	return s
}

// prompt runs a direct turn of minion id on "the task", through the run's
// own entry point (0076-MADR R330; 0089-MADR BR16, BR17), and returns the
// minion's first model request.
func (f *minionFixture) prompt(t *testing.T, row string, id acp.SessionId) *llm.Request {
	t.Helper()
	if _, err := f.directTurn(t.Context(), id, "the task"); err != nil {
		t.Fatalf("[%s] prompt minion %s: %v", row, id, err)
	}
	reqs := f.script(string(id)).Requests()
	if len(reqs) == 0 {
		t.Fatalf("[%s] minion %s made no model request", row, id)
	}
	return reqs[0]
}

// minionJob is a depth-1 job of the general agent on model m with tools.
func minionJob(tools ...string) subagent.Job {
	return subagent.Job{ParentCall: "call-1", Depth: 1, Spec: subagent.Spec{Name: "general", Prompt: "Work carefully."},
		Model: subagent.Resolved{Ref: subagent.Ref{Model: "m"}}, Tools: tools}
}

// systemText is req's system messages' text.
func systemText(req *llm.Request) string {
	var b strings.Builder
	for _, m := range req.Messages {
		if m.Role != llm.RoleSystem {
			continue
		}
		for _, c := range m.Content {
			b.WriteString(c.Text)
		}
	}
	return b.String()
}

// offeredNames are req's tools' names, direct and deferred, sorted.
func offeredNames(t *testing.T, row string, req *llm.Request) []string {
	t.Helper()
	var names []string
	for _, v := range []jsontext.Value{req.Tools, req.Deferred} {
		if len(v) == 0 {
			continue
		}
		var specs []struct {
			Name string `json:"name"`
		}
		if err := jsonx.Unmarshal(v, &specs); err != nil {
			t.Fatalf("[%s] request tools: %v", row, err)
		}
		for _, s := range specs {
			names = append(names, s.Name)
		}
	}
	slices.Sort(names)
	return names
}

// rpcRefusal is err's JSON-RPC code and reason, failing the test, tagged
// row, when err is not a JSON-RPC error.
func rpcRefusal(t *testing.T, row string, err error) (int, string) {
	t.Helper()
	var re *acp.RequestError
	if !errors.As(err, &re) {
		t.Fatalf("[%s] err = %v, want a JSON-RPC error", row, err)
	}
	var data map[string]any
	if b, err := jsonx.Marshal(re.Data); err == nil {
		_ = jsonx.Unmarshal(b, &data) // no data is no reason
	}
	reason, _ := data[keyReason].(string)
	return re.Code, reason
}

// A minion's tools are the parent's offered ones less todo, exit_plan_mode
// and request_permissions, then the definition's disallowedTools, then only
// its tools; its turn offers only those; none left is R13's refusal
// (0076-MADR R22, R13).
func TestMinionTools_0076(t *testing.T) {
	t.Run("offered", func(t *testing.T) {
		hide := permission.Spec{Effect: permission.ModeDeny, Tool: "find", Source: permission.RuleSource{Layer: permission.LayerGlobal}}
		f := startMinions(t, "R22", Options{Settings: func(string) SessionSettings { return SessionSettings{Rules: []permission.Spec{hide}} }},
			acp.ClientCapabilities{}, acp.NewSessionRequest{})
		if _, err := f.c.Client.SetSessionMode(t.Context(), acp.SetSessionModeRequest{SessionId: f.root.id, ModeId: modePlan}); err != nil {
			t.Fatalf("[R22] %v", err)
		}
		spec := subagent.Spec{DisallowedTools: []string{"bash", "read"},
			Tools: []string{"read", "edit", "grep", "todo", exitPlanTool, requestPermissionsTool, "find"}}
		got, err := f.a.minionTools(t.Context(), f.root, spec)
		if err != nil || !slices.Equal(got, []string{"edit", "grep"}) {
			t.Errorf("[R22] tools %q, %v; want [edit grep]", got, err)
		}
	})
	t.Run("prompt_filter", func(t *testing.T) {
		f := startMinions(t, "R22", Options{}, acp.ClientCapabilities{}, acp.NewSessionRequest{})
		f.open(t, "R22", f.root, minionJob("read", "grep"), "m1")
		if got := offeredNames(t, "R22", f.prompt(t, "R22", "m1")); !slices.Equal(got, []string{"grep", "read"}) {
			t.Errorf("[R22] the minion's request offers %q, want [grep read]", got)
		}
	})
	t.Run("none_left", func(t *testing.T) {
		f := startMinions(t, "R13", Options{}, acp.ClientCapabilities{}, acp.NewSessionRequest{})
		// Every offered tool disallowed, so no other rule of R22 decides
		// what is left.
		all := []string{requestPermissionsTool, exitPlanTool}
		for _, tl := range minionTestTools() {
			all = append(all, tl.Spec().Name)
		}
		if got, err := f.a.minionTools(t.Context(), f.root, subagent.Spec{DisallowedTools: all}); !errors.Is(err, errNoTools) {
			t.Errorf("[R13] tools %q, %v; want %q", got, err, errNoTools)
		}
	})
}

// promptFixture is startMinions for the system prompt: a fixed GOOS and cwd
// name, 7 tool calls, maxDepth 2, and an AGENTS.md in the root's cwd.
func promptFixture(t *testing.T, row string, ss SessionSettings, change func(*Options)) *minionFixture {
	t.Helper()
	cwd := t.TempDir()
	if err := os.WriteFile(filepath.Join(cwd, "AGENTS.md"), []byte("Project rule.\n"), 0o600); err != nil {
		t.Fatalf("[%s] %v", row, err)
	}
	ss.Subagents.MaxToolCalls = 7
	o := Options{Prompt: PromptOptions{GOOS: "linux", cwd: "/work"}, Subagents: SubagentLimits{MaxDepth: 2},
		Settings: func(string) SessionSettings { return ss }}
	if change != nil {
		change(&o)
	}
	return startMinions(t, row, o, acp.ClientCapabilities{}, acp.NewSessionRequest{Cwd: cwd})
}

// hostFree is a system prompt with the root's cwd written /work, so a
// golden holds on every host.
func hostFree(text, cwd string) string {
	return strings.ReplaceAll(strings.ReplaceAll(text, cwd, "/work"), `/work\`, "/work/")
}

// checkGolden compares text with the golden file of t's subtest;
// PROMPT_UPDATE=1 writes it.
func checkGolden(t *testing.T, row, text string) {
	t.Helper()
	path := filepath.Join("testdata", "minion", filepath.FromSlash(t.Name())+".golden")
	if os.Getenv("PROMPT_UPDATE") == "1" {
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			t.Fatalf("[%s] %v", row, err)
		}
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatalf("[%s] %v", row, err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("[%s] golden: %v", row, err)
	}
	if text != string(want) {
		t.Errorf("[%s] the minion's system prompt differs from %s:\n%s", row, path, text)
	}
}

// A minion's system prompt is R324's: the preamble, the body, the rules
// and cwd, the context files, the tools; no title, no voice; siblings send
// the same one; the client's system prompt is the root's alone (0076-MADR
// R23, R324, R159, R126).
func TestMinionSystemPrompt_0076(t *testing.T) {
	t.Run("golden", func(t *testing.T) {
		f := promptFixture(t, "R23", SessionSettings{}, nil)
		f.open(t, "R23", f.root, minionJob("read", "grep", "bash"), "m1")
		checkGolden(t, "R23", hostFree(systemText(f.prompt(t, "R23", "m1")), f.root.cwd))
	})
	t.Run("no_system_append_skills", func(t *testing.T) {
		cfg := t.TempDir()
		files := map[string]string{"SYSTEM.md": "CUSTOM-SYSTEM\n", "APPEND_SYSTEM.md": "APPENDED-SYSTEM\n",
			filepath.Join("skills", "demo", "SKILL.md"): "---\nname: demo\ndescription: DEMO-SKILL does a demo.\n---\nDemo.\n"}
		for name, text := range files {
			p := filepath.Join(cfg, name)
			if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
				t.Fatalf("[R324] %v", err)
			}
			if err := os.WriteFile(p, []byte(text), 0o600); err != nil {
				t.Fatalf("[R324] %v", err)
			}
		}
		f := promptFixture(t, "R324", SessionSettings{}, func(o *Options) { o.Prompt.ConfigDir = cfg })
		job := minionJob("read")
		job.Spec.Prompt = "" // the preamble first, whatever R23's order of the body
		f.open(t, "R324", f.root, job, "m1")
		text := systemText(f.prompt(t, "R324", "m1"))
		for _, s := range []string{"CUSTOM-SYSTEM", "APPENDED-SYSTEM", "DEMO-SKILL"} {
			if strings.Contains(text, s) {
				t.Errorf("[R324] the minion's system prompt holds %q:\n%s", s, text)
			}
		}
		if !strings.HasPrefix(text, "You are a minion") {
			t.Errorf("[R324] the minion's system prompt starts %.40q, want the minion preamble", text)
		}
	})
	t.Run("no_title", func(t *testing.T) {
		var mu sync.Mutex
		titles := 0
		f := promptFixture(t, "R23", SessionSettings{}, func(o *Options) {
			o.Title = TitleOptions{ProviderID: "small", Model: "s", Provider: func(*provider.ModelData, string, llm.Retry) (llm.Provider, error) {
				mu.Lock()
				titles++
				mu.Unlock()
				return llmtest.NewScript(llmtest.Text("A title")), nil
			}}
		})
		f.open(t, "R23", f.root, minionJob("read"), "m1")
		f.prompt(t, "R23", "m1")
		if err := f.a.Close(); err != nil { // waits for a title
			t.Fatalf("[R23] %v", err)
		}
		mu.Lock()
		defer mu.Unlock()
		if titles != 0 {
			t.Errorf("[R23] a minion's prompt started %d title(s), want none", titles)
		}
	})
	t.Run("no_voice", func(t *testing.T) {
		f := promptFixture(t, "R23", SessionSettings{Personality: "snarky"}, nil)
		s := f.open(t, "R23", f.root, minionJob("read"), "m1")
		if v := f.a.voice(s); v != nil {
			t.Errorf("[R23] the minion speaks as %s, want no voice", v.Name())
		}
	})
	t.Run("omit_context", func(t *testing.T) {
		f := promptFixture(t, "R23", SessionSettings{}, nil)
		job := minionJob("read")
		job.Spec.OmitContext = true
		f.open(t, "R23", f.root, job, "m1")
		if text := systemText(f.prompt(t, "R23", "m1")); strings.Contains(text, "<project_context>") {
			t.Errorf("[R23] omitContext: the system prompt holds the context files:\n%s", text)
		}
		g := promptFixture(t, "R23", SessionSettings{}, func(o *Options) { o.Prompt.NoContextFiles = true })
		g.open(t, "R324", g.root, minionJob("read"), "m1")
		if text := systemText(g.prompt(t, "R324", "m1")); strings.Contains(text, "<project_context>") {
			t.Errorf("[R324] NoContextFiles: the system prompt holds the context files:\n%s", text)
		}
	})
	t.Run("no_nest", func(t *testing.T) {
		f := promptFixture(t, "R23", SessionSettings{}, func(o *Options) { o.Subagents.MaxDepth = 1 })
		job := minionJob("read")
		job.Spec.Prompt = ""
		f.open(t, "R23", f.root, job, "m1")
		text := systemText(f.prompt(t, "R23", "m1"))
		if strings.Contains(text, "You may start minions") {
			t.Errorf("[R23] maxDepth 1: the preamble lets the minion nest:\n%s", text)
		}
		if strings.Contains(text, "<agent>") {
			t.Errorf("[R324] an empty body gave an <agent> section:\n%s", text)
		}
		g := promptFixture(t, "R23", SessionSettings{}, nil) // maxDepth 2
		m0 := g.open(t, "R23", g.root, minionJob("read"), "m0")
		deep := minionJob("read")
		deep.Depth = 2
		g.open(t, "R23", m0, deep, "m1")
		if text := systemText(g.prompt(t, "R23", "m1")); strings.Contains(text, "You may start minions") {
			t.Errorf("[R23] depth 2: the preamble lets the minion nest:\n%s", text)
		}
	})
	t.Run("siblings_share_prefix", func(t *testing.T) {
		f := promptFixture(t, "R159", SessionSettings{}, nil)
		var texts []string
		for i, id := range []acp.SessionId{"m1", "m2"} {
			job := minionJob("read", "grep")
			job.Request.Description = []string{"first sibling", "second sibling"}[i]
			job.ParentCall = []string{"call-1", "call-2"}[i]
			f.open(t, "R159", f.root, job, id)
			texts = append(texts, systemText(f.prompt(t, "R159", id)))
		}
		if texts[0] != texts[1] {
			t.Errorf("[R159] siblings' system prompts differ:\n%s\n---\n%s", texts[0], texts[1])
		}
	})
	t.Run("no_client_system_prompt", func(t *testing.T) {
		f := promptFixture(t, "R126", SessionSettings{}, nil)
		root := acp.NewSessionRequest{Cwd: t.TempDir(), McpServers: []acp.McpServer{},
			SystemPrompt: &acp.SystemPrompt{Mode: acp.SystemPromptModeAppend, Content: []acp.ContentBlock{acp.TextBlock("CLIENT-PROMPT")}}}
		resp, err := f.c.Client.NewSession(t.Context(), root)
		if err != nil {
			t.Fatalf("[R126] %v", err)
		}
		parent := f.session(resp.SessionId)
		if parent.client.Text == "" {
			t.Fatal("[R126] the fixture's root has no client system prompt")
		}
		s := f.open(t, "R126", parent, minionJob("read"), "m1")
		f.a.mu.Lock()
		client := s.client
		f.a.mu.Unlock()
		if client != (systemPromptData{}) {
			t.Errorf("[R126] the minion took a client system prompt %+v, want none", client)
		}
	})
}

// A minion's cwd and additional directories are its parent's, the root's
// (0076-MADR R126).
func TestMinionDirs_0076(t *testing.T) {
	t.Run("inherits_additional_dirs", func(t *testing.T) {
		dirs := []string{t.TempDir(), t.TempDir()}
		f := startMinions(t, "R126", Options{}, acp.ClientCapabilities{}, acp.NewSessionRequest{AdditionalDirectories: dirs})
		if len(f.root.dirs) != 2 {
			t.Fatalf("[R126] the fixture's root has directories %q, want two", f.root.dirs)
		}
		s := f.open(t, "R126", f.root, minionJob("read"), "m1")
		if s.cwd != f.root.cwd || !slices.Equal(s.dirs, f.root.dirs) {
			t.Errorf("[R126] the minion works in %s with %q, want %s with %q", s.cwd, s.dirs, f.root.cwd, f.root.dirs)
		}
	})
}

// Unset settings and limits take the template's defaults; a zero the loader
// accepts is kept (0076-MADR R325).
func TestMinionDefaults_0076(t *testing.T) {
	t.Run("settings_nil", func(t *testing.T) {
		// subagents.enabled defaults to false from 0089's P6 (0089-MADR K5).
		want := SubagentSettings{Enabled: false, MaxToolCalls: 50, Budget: "0", Isolation: "auto", WorktreeKeepDays: 7,
			LockWait: 120 * time.Second, TasksMax: 40, TasksPerMinion: 5}
		if got := New(Options{}).sessionSettings("/x").Subagents; !subagentSettingsEqual(got, want) {
			t.Errorf("[R325] nil settings give %+v, want %+v", got, want)
		}
	})
	t.Run("zero_fields", func(t *testing.T) {
		a := New(Options{Settings: func(string) SessionSettings {
			return SessionSettings{Subagents: SubagentSettings{Models: []string{"a/*"}}}
		}})
		want := SubagentSettings{Models: []string{"a/*"}, MaxToolCalls: 50, Budget: "0", Isolation: "auto", TasksMax: 40, TasksPerMinion: 5}
		if got := a.sessionSettings("/x").Subagents; !subagentSettingsEqual(got, want) {
			t.Errorf("[R325] zero fields give %+v, want %+v", got, want)
		}
	})
	t.Run("limits", func(t *testing.T) {
		if got := New(Options{}).limits; got != (SubagentLimits{MaxConcurrent: 4, MaxDepth: 2}) {
			t.Errorf("[R325] zero limits give %+v, want 4 and 2", got)
		}
		if got := New(Options{Subagents: SubagentLimits{MaxConcurrent: 1, MaxDepth: 1}}).limits; got != (SubagentLimits{MaxConcurrent: 1, MaxDepth: 1}) {
			t.Errorf("[R325] limits 1 and 1 give %+v", got)
		}
	})
}

func subagentSettingsEqual(a, b SubagentSettings) bool {
	return a.Enabled == b.Enabled && a.Model == b.Model && slices.Equal(a.Models, b.Models) && slices.Equal(a.ProjectModels, b.ProjectModels) &&
		a.MaxToolCalls == b.MaxToolCalls && a.Budget == b.Budget && a.Isolation == b.Isolation && a.WorktreeRoot == b.WorktreeRoot &&
		slices.Equal(a.WorktreeInclude, b.WorktreeInclude) && a.WorktreeKeepDays == b.WorktreeKeepDays && a.LockWait == b.LockWait &&
		slices.Equal(a.Resources, b.Resources) && a.TasksMax == b.TasksMax && a.TasksPerMinion == b.TasksPerMinion
}

// A minion runs on its job's model and level, never the run's override; on
// another provider only when ProviderFor can build it (0076-MADR R326,
// R327).
func TestMinionModel_0076(t *testing.T) {
	models := func() ModelChoice {
		return ModelChoice{Provider: "p", Default: "d", Models: []string{"d", "m", "over"}}
	}
	t.Run("override_root_only", func(t *testing.T) {
		f := startMinions(t, "R326", Options{Models: models, Override: Override{Model: "over", Thinking: "high"}}, acp.ClientCapabilities{}, acp.NewSessionRequest{})
		job := minionJob("read")
		job.Model.Thinking = "low"
		f.open(t, "R326", f.root, job, "m1")
		if req := f.prompt(t, "R326", "m1"); req.Model != "m" || req.Thinking != "low" {
			t.Errorf("[R326] the minion asked %s at %q, want m at low", req.Model, req.Thinking)
		}
	})
	t.Run("no_level_is_default", func(t *testing.T) {
		f := startMinions(t, "R326", Options{Models: models, Override: Override{Thinking: "high"},
			Settings: func(string) SessionSettings { return SessionSettings{Thinking: "medium"} }}, acp.ClientCapabilities{}, acp.NewSessionRequest{})
		s := f.open(t, "R326", f.root, minionJob("read"), "m1")
		if _, think := f.a.choices(s); think != thinkingDefault {
			t.Errorf("[R326] a job with no level runs at %q, want %q", think, thinkingDefault)
		}
	})
	t.Run("no_provider_switch_refused", func(t *testing.T) {
		f := startMinions(t, "R327", Options{Models: models}, acp.ClientCapabilities{}, acp.NewSessionRequest{})
		job := minionJob("read")
		job.Model.Ref.Provider = "q"
		_, err := f.a.openMinion(t.Context(), f.root, job, "m1")
		if code, reason := rpcRefusal(t, "R327", err); code != -32602 || !strings.Contains(reason, "provider q") {
			t.Errorf("[R327] refused %d %q, want -32602 naming provider q", code, reason)
		}
		if f.session("m1") != nil {
			t.Error("[R327] the refused minion's session was made")
		}
	})
	t.Run("own_provider_named", func(t *testing.T) {
		f := startMinions(t, "R327", Options{Models: models}, acp.ClientCapabilities{}, acp.NewSessionRequest{})
		job := minionJob("read")
		job.Model.Ref.Provider = "p"
		if _, err := f.a.openMinion(t.Context(), f.root, job, "m1"); err != nil {
			t.Errorf("[R327] a job naming the run's own provider was refused: %v", err)
		}
	})
	t.Run("provider_switch_built", func(t *testing.T) {
		var mu sync.Mutex
		var built []string
		f := startMinions(t, "R327", Options{Models: models, ProviderFor: func(_ *provider.ModelData, id, sid string, _ llm.Retry) (llm.Provider, error) {
			mu.Lock()
			built = append(built, id+" "+sid)
			mu.Unlock()
			return llmtest.NewScript(llmtest.Text("done")), nil
		}}, acp.ClientCapabilities{}, acp.NewSessionRequest{})
		job := minionJob("read")
		job.Model.Ref.Provider = "q"
		f.open(t, "R327", f.root, job, "m1")
		if _, err := f.directTurn(t.Context(), "m1", "the task"); err != nil {
			t.Fatalf("[R327] prompt: %v", err)
		}
		mu.Lock()
		defer mu.Unlock()
		if !slices.Equal(built, []string{"q m1"}) {
			t.Errorf("[R327] ProviderFor built %q, want [q m1]", built)
		}
	})
}

// The job's fields reach the minion's session, at depth 1 under the root
// and at depth 2 under a minion (0076-MADR R328; 0089-MADR BR20: the open is
// direct, and its wire-input refusals are X1's, BR22).
func TestMinionMeta_0076(t *testing.T) {
	t.Run("fields", func(t *testing.T) {
		f := startMinions(t, "R328", Options{Settings: func(string) SessionSettings {
			return SessionSettings{Subagents: SubagentSettings{MaxToolCalls: 9}}
		}}, acp.ClientCapabilities{}, acp.NewSessionRequest{})
		job := subagent.Job{ParentCall: "call-7", Depth: 1, Mode: "plan", Tools: []string{"read", "grep"},
			Spec:    subagent.Spec{Name: "explore", Prompt: "Look only.", OmitContext: true},
			Request: subagent.Request{Description: "find the bug"}, Model: subagent.Resolved{Ref: subagent.Ref{Model: "m"}, Thinking: "low"}}
		s := f.open(t, "R328", f.root, job, "m1")
		want := minionInfo{root: f.root, parent: f.root, call: "call-7", depth: 1, agent: "explore", description: "find the bug",
			ceiling: "plan", tools: []string{"read", "grep"}, omitContext: true, body: "Look only.", maxToolCalls: 9}
		got := *s.minion
		if got.root != want.root || got.parent != want.parent || got.call != want.call || got.depth != want.depth ||
			got.agent != want.agent || got.description != want.description || got.ceiling != want.ceiling ||
			!slices.Equal(got.tools, want.tools) || got.omitContext != want.omitContext || got.body != want.body || got.maxToolCalls != want.maxToolCalls {
			t.Errorf("[R328] the minion is %+v, want %+v", got, want)
		}
		if model, think := f.a.choices(s); model != "m" || think != "low" || s.id != "m1" {
			t.Errorf("[R328] the minion %s runs %s at %s, want m1 on m at low", s.id, model, think)
		}
	})
	t.Run("parent_is_a_minion", func(t *testing.T) {
		f := startMinions(t, "R328", Options{}, acp.ClientCapabilities{}, acp.NewSessionRequest{})
		m0 := f.open(t, "R328", f.root, minionJob("read"), "m0")
		job := minionJob("read")
		job.Depth = 2
		if s := f.open(t, "R328", m0, job, "m1"); s.minion.root != f.root || s.minion.parent != m0 || s.minion.depth != 2 {
			t.Errorf("[R328] the depth-2 minion's root %s, parent %s, depth %d; want %s, m0, 2", s.minion.root.id, s.minion.parent.id, s.minion.depth, f.root.id)
		}
	})
}

// Closing the root, or the Agent, closes its minion sessions and drops its
// holder (0076-MADR R331; 0089-MADR BR22, BR23: the link's agent and its
// initialize are X1's).
func TestMinionLinkClosed_0076(t *testing.T) {
	t.Run("root_closed", linkClosedRootClosed)
	t.Run("agent_closed", linkClosedAgentClosed)
	t.Run("root_closed_while_opening", linkClosedRootClosedWhileOpening)
	t.Run("turn_ended_before_log", linkClosedTurnEndedBeforeLog)
	t.Run("ordinary_turn_left", linkClosedOrdinaryTurnLeft)
	t.Run("turn_not_released", linkClosedTurnNotReleased)
	// child_opening_as_parent_closes and children_closed (R335) are retired
	// with closeChildren and Agent.closeMinion: their outcome is B16's and
	// A8's (0089-MADR BR61d (6)).
	t.Run("link_after_root_closed", linkClosedLinkAfterRootClosed)
}

func linkClosedRootClosed(t *testing.T) {
	f := startMinions(t, "R331", Options{}, acp.ClientCapabilities{}, acp.NewSessionRequest{})
	f.open(t, "R331", f.root, minionJob("read"), "m1")
	other := f.session(newSession(t, f.c, t.TempDir(), nil).SessionId)
	f.open(t, "R331", other, minionJob("read"), "m2")
	if _, err := f.c.Client.CloseSession(t.Context(), acp.CloseSessionRequest{SessionId: f.root.id}); err != nil {
		t.Fatalf("[R331] %v", err)
	}
	if f.session("m1") != nil {
		t.Errorf("[R331] after the root's close: minion live %v; want gone", f.session("m1") != nil)
	}
	if f.session("m2") == nil {
		t.Error("[R331] another root's minion closed with this root")
	}
}

func linkClosedAgentClosed(t *testing.T) {
	// Both close bounds an hour: a close that does not cancel the minion's
	// turn itself hangs, and -timeout names it (0095-MADR T2).
	setCloseWait(t, time.Hour)
	setExitWait(t, time.Hour)
	held := &heldModel{entered: make(chan struct{}), ended: make(chan struct{})}
	f := startMinions(t, "R331", Options{Provider: func(*provider.ModelData, string, llm.Retry) (llm.Provider, error) { return held, nil }},
		acp.ClientCapabilities{}, acp.NewSessionRequest{})
	f.open(t, "R331", f.root, minionJob("read"), "m1")
	go func() {
		_, _ = f.directTurn(context.WithoutCancel(t.Context()), "m1", "the task")
	}()
	testwait.For(t, "[R331] the minion's turn to enter its model call", held.entered) // a minion turn running as the Agent closes
	err := f.a.Close()
	// Left to the SDK, the turn would be cancelled only after its bound, and
	// the close would fail with ErrTerminated.
	if err != nil {
		t.Fatalf("[R331] the Agent's close gave %v, want nil", err)
	}
	select {
	case <-held.ended:
	default:
		t.Error("[R331] the Agent's close returned with a minion's turn still running")
	}
}

func linkClosedRootClosedWhileOpening(t *testing.T) {
	store := &gateStore{Store: session.NewMemoryStore(), id: "m1", entered: make(chan struct{}), release: make(chan struct{})}
	f := startMinions(t, "R331", Options{Store: store}, acp.ClientCapabilities{}, acp.NewSessionRequest{})
	opened := make(chan error, 1)
	go func() {
		_, err := f.a.openMinion(context.WithoutCancel(t.Context()), f.root, minionJob("read"), "m1")
		opened <- err
	}()
	<-store.entered // m1's open is past its checks, making its file
	closed := make(chan error, 1)
	go func() {
		_, err := f.c.Client.CloseSession(context.WithoutCancel(t.Context()), acp.CloseSessionRequest{SessionId: f.root.id})
		closed <- err
	}()
	// The root leaves the map, then closeLinkBy's sweep takes its minionConn
	// and minions: the held file is released only after both (0089-MADR
	// BR61b: the root's minions set read where the holder was). A sweep that
	// never comes fails here, naming it (0095-MADR T4).
	testwait.Until(t, "[R331] the root to leave the map and its minions to be swept", func() bool {
		return f.session(f.root.id) == nil && !f.holdsMinions()
	})
	close(store.release)
	if err := <-closed; err != nil {
		t.Fatalf("[R331] close the root: %v", err)
	}
	if err := <-opened; err == nil || f.session("m1") != nil {
		t.Errorf("[R331] a minion opened as its root closed: %v, live %v; want refused, gone", err, f.session("m1") != nil)
	}
}

func linkClosedTurnEndedBeforeLog(t *testing.T) {
	// The close's bound an hour: a close that does not cancel its minion's
	// turn itself hangs, and -timeout names it (0095-MADR T2).
	setCloseWait(t, time.Hour)
	held := &heldModel{entered: make(chan struct{}), ended: make(chan struct{})}
	f := startMinions(t, "R331", Options{Provider: func(_ *provider.ModelData, sid string, _ llm.Retry) (llm.Provider, error) {
		return held, nil
	}}, acp.ClientCapabilities{}, acp.NewSessionRequest{})
	f.open(t, "R331", f.root, minionJob("read"), "m1")
	go func() {
		_, _ = f.directTurn(context.WithoutCancel(t.Context()), "m1", "the task")
	}()
	testwait.For(t, "[R331] the minion's turn to enter its model call", held.entered) // only a cancel ends it
	_, err := f.c.Client.CloseSession(t.Context(), acp.CloseSessionRequest{SessionId: f.root.id})
	// Left to the SDK, the turn would be cancelled only after its bound, and
	// the close would fail with ErrTerminated.
	if err != nil {
		t.Fatalf("[R331] the root's close gave %v, want nil", err)
	}
	select {
	case <-held.ended:
	default:
		t.Error("[R331] the root's close answered with its minion's turn still running")
	}
}

func linkClosedOrdinaryTurnLeft(t *testing.T) {
	// The Agent's close ends minions' turns only; an ordinary session's
	// turn is its own connection's to end, as before.
	held := &heldModel{entered: make(chan struct{}), ended: make(chan struct{}), release: make(chan struct{})}
	defer close(held.release) // the turn ends before the connection's
	f := startMinions(t, "R331", Options{Provider: func(*provider.ModelData, string, llm.Retry) (llm.Provider, error) { return held, nil }},
		acp.ClientCapabilities{}, acp.NewSessionRequest{})
	go func() {
		_, _ = f.c.Client.Prompt(context.WithoutCancel(t.Context()), acp.PromptRequest{SessionId: f.root.id, Prompt: []acp.ContentBlock{acp.TextBlock("x")}})
	}()
	<-held.entered
	if err := f.a.Close(); err != nil {
		t.Fatalf("[R331] %v", err)
	}
	select {
	case <-held.ended:
		t.Error("[R331] the Agent's close cancelled an ordinary session's turn")
	default:
	}
}

// linkClosedTurnNotReleased runs in a synctest bubble (0095-MADR T1): the
// close's deadline is virtual, so m2's turn, which heeds its cancel, has
// released before it however the runner schedules it, and m2's end and the
// close's answer are asserted at exact virtual times.
func linkClosedTurnNotReleased(t *testing.T) {
	g := testwait.New(t)
	synctest.Test(t, func(t *testing.T) {
		const wait = 100 * time.Millisecond
		setCloseWait(t, wait)
		stuck := &stuckModel{entered: make(chan struct{}), release: make(chan struct{})}
		defer close(stuck.release)
		logs := &frameLog{}
		// m2's turn heeds its cancel: it is not named.
		heeds := &heldModel{entered: make(chan struct{}), ended: make(chan struct{})}
		f := startMinions(t, "R331", Options{Provider: func(_ *provider.ModelData, sid string, _ llm.Retry) (llm.Provider, error) {
			if sid == "m2" {
				return heeds, nil
			}
			return stuck, nil
		}, Logger: slog.New(slog.NewTextHandler(logs, nil))}, acp.ClientCapabilities{}, acp.NewSessionRequest{})
		f.open(t, "R331", f.root, minionJob("read"), "m1")
		f.open(t, "R331", f.root, minionJob("read"), "m2")
		for _, id := range []acp.SessionId{"m1", "m2"} {
			go func() {
				_, _ = f.directTurn(context.WithoutCancel(t.Context()), id, "x")
			}()
		}
		g.For(t, "[R331] m1's turn, which does not heed its cancel, to start", stuck.entered)
		g.For(t, "[R331] m2's turn to start", heeds.entered)
		start := time.Now()
		closed := make(chan error, 1)
		go func() {
			_, err := f.c.Client.CloseSession(context.WithoutCancel(t.Context()), acp.CloseSessionRequest{SessionId: f.root.id})
			closed <- err
		}()
		// The close happens: the client sees success, at exactly its
		// deadline, and a warning names the minion (R337). A close that
		// waits for ever on m1 fails here, naming the wait.
		if err := g.For(t, "[R331] the root's close with a minion's turn that ignores its cancel", closed); err != nil {
			t.Errorf("[R337] the root's close answered %v, want success", err)
		}
		if took := time.Since(start); took != wait {
			t.Errorf("[R337] the root's close answered after %v of virtual time, want exactly its deadline %v", took, wait)
		}
		// R331's own work came first: the holder is gone and m2's turn, which
		// heeds its cancel, was cancelled at once, with no virtual time gone.
		// R337's warnings are read only then.
		select {
		case <-heeds.ended:
			if !heeds.endedAt.Equal(start) {
				t.Fatalf("[R331] the root's close cancelled its minion m2's turn after %v of virtual time, want at once", heeds.endedAt.Sub(start))
			}
		default:
			t.Fatal("[R331] the root's close did not cancel its minion m2's turn")
		}
		if f.holdsMinions() {
			t.Fatal("[R331] the root's close left its link")
		}
		logs.mu.Lock()
		text := logs.buf.String()
		logs.mu.Unlock()
		if !strings.Contains(text, "did not release in time") || !strings.Contains(text, "session=m1") {
			t.Errorf("[R337] no warning names the overrunning minion m1:\n%s", text)
		}
		if strings.Contains(text, "session=m2") {
			t.Errorf("[R337] a warning names m2, whose turn released:\n%s", text)
		}
	})
}

func linkClosedLinkAfterRootClosed(t *testing.T) {
	f := startMinions(t, "R331", Options{}, acp.ClientCapabilities{}, acp.NewSessionRequest{})
	if _, err := f.c.Client.CloseSession(t.Context(), acp.CloseSessionRequest{SessionId: f.root.id}); err != nil {
		t.Fatalf("[R331] close the root: %v", err)
	}
	// Restated by 0089-MADR BR61b: the closed root's tree, its fence, refuses
	// a minion's start with A7's text, and nothing is written.
	before := len(f.root.log.Entries())
	run, err := (&minionTask{a: f.a, parent: f.root}).Start(t.Context(), minionJob("read"), nil)
	if err == nil || !strings.Contains(err.Error(), "The session is closing; no minion can start.") {
		t.Errorf("[R331,A7] a start under the closed root gave run %v, %v; want A7's refusal", run != nil, err)
	}
	if after := len(f.root.log.Entries()); after != before {
		t.Errorf("[R331,A7] the closed root's file gained %d entr(ies) from the refused start, want none", after-before)
	}
	if f.holdsMinions() {
		t.Error("[R331,A7] the closed root's minions set holds a session from the refused start")
	}
}

// heldModel is a model whose one call waits for its context's end, or for
// release when set: entered closes when the call starts, ended when the
// context ended it.
type heldModel struct {
	llmtest.Script
	entered, ended, release chan struct{}
	once                    sync.Once
	endedAt                 time.Time // set before ended closes
}

func (h *heldModel) Stream(ctx context.Context, _ *llm.Request) iter.Seq2[llm.Event, error] {
	return func(yield func(llm.Event, error) bool) {
		h.once.Do(func() { close(h.entered) })
		select {
		case <-ctx.Done():
			h.endedAt = time.Now()
			close(h.ended)
			yield(nil, ctx.Err())
		case <-h.release:
			yield(nil, errors.New("released"))
		}
	}
}

// stuckModel is a model whose call ignores its context until release
// closes.
type stuckModel struct {
	llmtest.Script
	entered, release chan struct{}
	once             sync.Once
}

func (m *stuckModel) Stream(context.Context, *llm.Request) iter.Seq2[llm.Event, error] {
	return func(yield func(llm.Event, error) bool) {
		m.once.Do(func() { close(m.entered) })
		<-m.release
		yield(nil, errors.New("released"))
	}
}

// gateStore holds the Create of session id until release is closed, having
// closed entered.
type gateStore struct {
	session.Store
	id               session.ID
	entered, release chan struct{}
}

func (g *gateStore) Create(ctx context.Context, h session.Header) (session.Log, error) {
	if h.ID == g.id {
		close(g.entered)
		<-g.release
	}
	return g.Store.Create(ctx, h)
}

// A client names a minion's id only through its parent: the six session/*
// methods gobble serves are refused -32602 and do nothing, and _gobble/* is
// served (0076-MADR R148, R59, R333; the link's own requests are X1's,
// 0089-MADR BR22).
func TestMinionClientLimits_0076(t *testing.T) {
	f := startMinions(t, "R148", Options{}, acp.ClientCapabilities{}, acp.NewSessionRequest{})
	f.open(t, "R148", f.root, minionJob("read"), "m1")
	ctx, c, cwd := t.Context(), f.c.Client, f.root.cwd
	for _, tc := range []struct {
		method string
		call   func() error
	}{
		{"session/prompt", func() error {
			_, err := c.Prompt(ctx, acp.PromptRequest{SessionId: "m1", Prompt: []acp.ContentBlock{acp.TextBlock("x")}})
			return err
		}},
		{"session/load", func() error {
			_, err := c.LoadSession(ctx, acp.LoadSessionRequest{SessionId: "m1", Cwd: cwd, McpServers: []acp.McpServer{}})
			return err
		}},
		{"session/resume", func() error {
			_, err := c.ResumeSession(ctx, acp.ResumeSessionRequest{SessionId: "m1", Cwd: cwd})
			return err
		}},
		{"session/set_mode", func() error {
			_, err := c.SetSessionMode(ctx, acp.SetSessionModeRequest{SessionId: "m1", ModeId: modePlan})
			return err
		}},
		{"session/set_config_option", func() error {
			_, err := c.SetSessionConfigOption(ctx, acp.SetSessionConfigOptionRequest{ValueId: &acp.SetSessionConfigOptionValueId{
				SessionId: "m1", ConfigId: configThinking, Value: "low"}})
			return err
		}},
		{"session/close", func() error {
			_, err := c.CloseSession(ctx, acp.CloseSessionRequest{SessionId: "m1"})
			return err
		}},
	} {
		err := tc.call()
		if err == nil {
			t.Errorf("[R148] %s on a minion's id was served", tc.method)
			continue
		}
		if code, reason := rpcRefusal(t, "R148", err); code != -32602 || !strings.Contains(reason, "is a minion") {
			t.Errorf("[R148] %s on a minion's id: %d %q, want -32602 naming it a minion", tc.method, code, reason)
		}
	}
	s := f.session("m1")
	if s == nil || f.a.modeOf(s) == modePlan {
		t.Errorf("[R148] the refused requests changed the minion: live %v", s != nil)
	}
	if _, err := c.CallExtension(ctx, "_gobble/get_state", map[string]any{"sessionId": "m1"}); err != nil {
		t.Errorf("[R148] _gobble/get_state on a minion's id: %v, want served", err)
	}
	// P6a's refusals of requests on a minion's session (R431).
	t.Run("prompt_refused", func(t *testing.T) {
		_, err := c.Prompt(ctx, acp.PromptRequest{SessionId: "m1", Prompt: []acp.ContentBlock{acp.TextBlock("x")}})
		if code, reason := rpcRefusal(t, "R431", err); code != -32602 || !strings.Contains(reason, "session m1 is a minion: reach it through its parent") {
			t.Errorf("[R431] session/prompt on a minion's session: %d %q, want -32602, reach it through its parent", code, reason)
		}
	})
	t.Run("compact_refused", clientLimitsRefused("_gobble/compact", map[string]any{}))
	t.Run("set_session_name_refused", clientLimitsRefused("_gobble/set_session_name", map[string]any{"name": "x"}))
	t.Run("fork_refused_while_tracked", clientLimitsTracked("_gobble/fork"))
	t.Run("clone_refused_while_tracked", clientLimitsTracked("_gobble/clone"))
	t.Run("fork_after_end_allowed", clientLimitsAfterEnd)
}

// The outer client may fork a minion: the fork is an ordinary session with
// the minion's history, unmarked, which the outer client prompts
// (0076-MADR R339).
func TestMinionFork_0076(t *testing.T) {
	f := startMinions(t, "R339", Options{}, acp.ClientCapabilities{}, acp.NewSessionRequest{})
	f.open(t, "R339", f.root, minionJob("read"), "m1")
	f.prompt(t, "R339", "m1")
	resp, err := f.c.Client.NewSession(t.Context(), acp.NewSessionRequest{Cwd: f.root.cwd, McpServers: []acp.McpServer{},
		Meta: map[string]any{gobble: map[string]any{"forkFrom": "m1"}}})
	if err != nil {
		t.Fatalf("[R339] fork m1: %v", err)
	}
	fork := f.session(resp.SessionId)
	listed := f.hidden(resp.SessionId)
	if fork == nil || fork.minion != nil || listed {
		t.Fatalf("[R339] the fork %s is a minion: live %v, minion %v, hidden %v", resp.SessionId, fork != nil, fork != nil && fork.minion != nil, listed)
	}
	if h, _, _, err := f.a.store.Read(t.Context(), session.ID(resp.SessionId)); err != nil || h.Minion() {
		t.Errorf("[R339] the fork's header is marked a minion's: %v", err)
	}
	if _, err := prompt(t, f.c, resp.SessionId, "go on"); err != nil {
		t.Errorf("[R339] the outer client's prompt to the fork: %v, want served", err)
	}
	t.Run("listed", func(t *testing.T) {
		if got := listIDs(t, "R136", f.c); !slices.Contains(got, resp.SessionId) {
			t.Errorf("[R136] session/list gives %q, want the fork %s of minion m1, which is no minion's file", got, resp.SessionId)
		}
	})
}

// A minion's file is marked, and a later process refuses to load or resume
// it from outside; a file with no mark loads as before (0076-MADR R336).
func TestMinionStoredRefused_0076(t *testing.T) {
	dir := t.TempDir()
	first := startMinions(t, "R336", Options{Store: jsonl.New(dir, jsonl.Options{})}, acp.ClientCapabilities{}, acp.NewSessionRequest{})
	first.open(t, "R336", first.root, minionJob("read"), "m1")
	first.prompt(t, "R336", "m1")
	if _, err := prompt(t, first.c, first.root.id, "hello"); err != nil { // the root's file is written
		t.Fatalf("[R336] prompt the root: %v", err)
	}
	cwd, rootID := first.root.cwd, first.root.id
	if err := first.a.Close(); err != nil {
		t.Fatalf("[R336] close the first Agent: %v", err)
	}
	n := 0
	second := startMinions(t, "R336", Options{Store: jsonl.New(dir, jsonl.Options{}), NewID: func() string { n++; return fmt.Sprintf("t%d", n) }},
		acp.ClientCapabilities{}, acp.NewSessionRequest{})
	c := second.c.Client
	t.Run("marked_refused", func(t *testing.T) {
		_, err := c.LoadSession(t.Context(), acp.LoadSessionRequest{SessionId: "m1", Cwd: cwd, McpServers: []acp.McpServer{}})
		if code, reason := rpcRefusal(t, "R336", err); code != -32602 || !strings.Contains(reason, "is a minion") {
			t.Errorf("[R336] session/load of a stored minion: %d %q, want -32602 naming it a minion", code, reason)
		}
		_, err = c.ResumeSession(t.Context(), acp.ResumeSessionRequest{SessionId: "m1", Cwd: cwd})
		if code, reason := rpcRefusal(t, "R336", err); code != -32602 || !strings.Contains(reason, "is a minion") {
			t.Errorf("[R336] session/resume of a stored minion: %d %q, want -32602 naming it a minion", code, reason)
		}
		if second.session("m1") != nil {
			t.Error("[R336] the refused minion was opened")
		}
	})
	t.Run("unmarked_loads", func(t *testing.T) {
		if _, err := c.LoadSession(t.Context(), acp.LoadSessionRequest{SessionId: rootID, Cwd: cwd, McpServers: []acp.McpServer{}}); err != nil {
			t.Errorf("[R336] session/load of an unmarked file: %v, want it loaded as before", err)
		}
		// A header with other members of its own, gobble's included, is no
		// minion's.
		store := jsonl.New(dir, jsonl.Options{})
		h := session.Header{Type: session.TypeHeader, Version: session.Version, ID: "other", Timestamp: "2026-12-02T10:00:00.000Z", Cwd: cwd,
			Unknown: jsontext.Value(`{"gobble":{"minion":false},"x":1}`)}
		log, err := store.Create(t.Context(), h)
		if err != nil {
			t.Fatalf("[R336] %v", err)
		}
		var e session.Entry
		if err := jsonx.Unmarshal([]byte(`{"type":"message","id":"m0000001","parentId":null,"timestamp":"2026-12-02T10:00:01.000Z","message":{"role":"user","content":"hello","timestamp":1}}`), &e); err != nil {
			t.Fatalf("[R336] %v", err)
		}
		if err := errors.Join(log.Append(t.Context(), e), log.Close()); err != nil {
			t.Fatalf("[R336] %v", err)
		}
		if _, err := c.LoadSession(t.Context(), acp.LoadSessionRequest{SessionId: "other", Cwd: cwd, McpServers: []acp.McpServer{}}); err != nil {
			t.Errorf("[R336] session/load of a file whose header has other members: %v, want it loaded", err)
		}
	})
}

// session/list leaves out every minion session this process opened, live
// or closed (0076-MADR R332).
func TestMinionListHidden_0076(t *testing.T) {
	ids := func(t *testing.T, f *minionFixture) []acp.SessionId {
		t.Helper()
		resp, err := f.c.Client.ListSessions(t.Context(), acp.ListSessionsRequest{})
		if err != nil {
			t.Fatalf("[R332] %v", err)
		}
		var out []acp.SessionId
		for _, s := range resp.Sessions {
			out = append(out, s.SessionId)
		}
		return out
	}
	t.Run("live", func(t *testing.T) {
		f := startMinions(t, "R332", Options{}, acp.ClientCapabilities{}, acp.NewSessionRequest{})
		f.open(t, "R332", f.root, minionJob("read"), "m1")
		if got := ids(t, f); !slices.Equal(got, []acp.SessionId{f.root.id}) {
			t.Errorf("[R332] session/list gives %q, want only the root %s", got, f.root.id)
		}
	})
	// Restated by 0089-MADR BR61d (5): m1 is a background minion whose run
	// ends by itself, closing its own session (L23); an ended minion is in its
	// root's set, never in the sessions map (BR55).
	t.Run("closed", func(t *testing.T) {
		b := newBG(t, "R332", Options{})
		b.minion("s2", llmtest.Text("done"))
		run := b.startRun(t, b.root, 1)
		waitRun(t, "R332", run)
		b.untracked(t, "s2") // its own close has run before its node ended
		if got := ids(t, b.minionFixture); !slices.Equal(got, []acp.SessionId{b.root.id}) {
			t.Errorf("[R332] session/list gives %q, want only the root %s", got, b.root.id)
		}
	})
}
