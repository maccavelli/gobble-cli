package acpserver

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	acp "github.com/maccavelli/acp-go-sdk2"

	"github.com/maccavelli/gobble-cli/acpclient/acptest"
	"github.com/maccavelli/gobble-cli/jsonx"
	"github.com/maccavelli/gobble-cli/llm"
	"github.com/maccavelli/gobble-cli/llm/llmtest"
	"github.com/maccavelli/gobble-cli/llm/provider"
	"github.com/maccavelli/gobble-cli/subagent"
)

// P5d2's tests: a minion's questions forwarded to its root's client, one at
// a time, and withdrawn with their minion; its files and terminals reached
// through the root's client (0076-MADR R21, R48, R49, R86, R127, R371 to
// R373). Every client is a fallback client until P10a. Minions start
// through the runner, but for R371, whose subject is the tool's path
// (Q140).

// askClient is the outer client, its forwarded questions, titled
// "[<agent>] …", answered by ask when set; every other question, and every
// other request, is the fixture's acptest.Client's.
type askClient struct {
	*acptest.Client
	ask func(context.Context, acp.RequestPermissionRequest) (acp.RequestPermissionResponse, error)

	mu       sync.Mutex
	asked    []acp.RequestPermissionRequest
	requests []string
}

func (c *askClient) RequestPermission(ctx context.Context, r acp.RequestPermissionRequest) (acp.RequestPermissionResponse, error) {
	if c.ask == nil || !forwardedQuestion(r) {
		return c.Client.RequestPermission(ctx, r)
	}
	c.mu.Lock()
	c.asked = append(c.asked, r)
	c.mu.Unlock()
	return c.ask(ctx, r)
}

// served records a file or terminal request's method and session id.
func (c *askClient) served(method string, id acp.SessionId) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.requests = append(c.requests, method+" "+string(id))
}

// servedRequests are the file and terminal requests served, each "<method>
// <session id>", in order.
func (c *askClient) servedRequests() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return slices.Clone(c.requests)
}

func (c *askClient) ReadTextFile(ctx context.Context, r acp.ReadTextFileRequest) (acp.ReadTextFileResponse, error) {
	c.served("read", r.SessionId)
	return c.Client.ReadTextFile(ctx, r)
}

func (c *askClient) WriteTextFile(ctx context.Context, r acp.WriteTextFileRequest) (acp.WriteTextFileResponse, error) {
	c.served("write", r.SessionId)
	return c.Client.WriteTextFile(ctx, r)
}

func (c *askClient) CreateTerminal(ctx context.Context, r acp.CreateTerminalRequest) (acp.CreateTerminalResponse, error) {
	c.served("create", r.SessionId)
	return c.Client.CreateTerminal(ctx, r)
}

func (c *askClient) TerminalOutput(ctx context.Context, r acp.TerminalOutputRequest) (acp.TerminalOutputResponse, error) {
	c.served("output", r.SessionId)
	return c.Client.TerminalOutput(ctx, r)
}

func (c *askClient) WaitForTerminalExit(ctx context.Context, r acp.WaitForTerminalExitRequest) (acp.WaitForTerminalExitResponse, error) {
	c.served("wait_for_exit", r.SessionId)
	return c.Client.WaitForTerminalExit(ctx, r)
}

func (c *askClient) KillTerminal(ctx context.Context, r acp.KillTerminalRequest) (acp.KillTerminalResponse, error) {
	c.served("kill", r.SessionId)
	return c.Client.KillTerminal(ctx, r)
}

func (c *askClient) ReleaseTerminal(ctx context.Context, r acp.ReleaseTerminalRequest) (acp.ReleaseTerminalResponse, error) {
	c.served("release", r.SessionId)
	return c.Client.ReleaseTerminal(ctx, r)
}

// checkRootIDs fails the test, tagged R21, unless every request ask served
// names the root and each of methods was served.
func (f *minionFixture) checkRootIDs(t *testing.T, ask *askClient, methods ...string) {
	t.Helper()
	got := ask.servedRequests()
	for _, r := range got {
		if method, id, _ := strings.Cut(r, " "); id != string(f.root.id) {
			t.Errorf("[R21] %s forwarded under session %s, want the root's %s", method, id, f.root.id)
		}
	}
	for _, m := range methods {
		if !slices.Contains(got, m+" "+string(f.root.id)) {
			t.Errorf("[R21] no %s forwarded under the root's id; served %q", m, got)
		}
	}
}

// questions are the forwarded questions ask was given, in order.
func (c *askClient) questions() []acp.RequestPermissionRequest {
	c.mu.Lock()
	defer c.mu.Unlock()
	return slices.Clone(c.asked)
}

// forwardedQuestion says r is a minion's, its title "[<agent>] …".
func forwardedQuestion(r acp.RequestPermissionRequest) bool {
	return r.ToolCall.Title != nil && strings.HasPrefix(*r.ToolCall.Title, "[")
}

// forwardedOf are qs' forwarded questions.
func forwardedOf(qs []acp.RequestPermissionRequest) []acp.RequestPermissionRequest {
	var out []acp.RequestPermissionRequest
	for _, q := range qs {
		if forwardedQuestion(q) {
			out = append(out, q)
		}
	}
	return out
}

// askRoot is minionRoot whose outer client offers caps and is served
// through ask, when set, and whose root's model turns are root.
func askRoot(t *testing.T, row string, opts Options, caps acp.ClientCapabilities, ask *askClient, root ...llmtest.Turn) *minionFixture {
	t.Helper()
	if opts.Models == nil {
		opts.Models = oneProvider
	}
	if opts.Settings == nil {
		opts.Settings = func(string) SessionSettings { return SessionSettings{Subagents: SubagentSettings{Enabled: true}} }
	}
	var wrap func(*acptest.Client) acp.Client
	if ask != nil {
		wrap = func(c *acptest.Client) acp.Client { ask.Client = c; return ask }
	}
	f := startMinionsWith(t, row, opts, caps, acp.NewSessionRequest{}, wrap)
	f.mu.Lock()
	f.scripts[string(f.root.id)] = llmtest.NewScript(root...)
	f.mu.Unlock()
	return f
}

// writeScript sets session id's script: one write of <id>.txt, then a reply.
func (f *minionFixture) writeScript(id string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.scripts[id] = llmtest.NewScript(llmtest.ToolCall("w1", "write", `{"path":"`+id+`.txt","content":"x"}`), llmtest.Text("done"))
}

// writeVerdict is what minion id's write got, its run ended: verdictRan,
// minionDeclined, or the result itself.
func (f *minionFixture) writeVerdict(t *testing.T, row, id string) string {
	t.Helper()
	reqs := f.script(id).Requests()
	if len(reqs) < 2 {
		t.Fatalf("[%s] minion %s made %d request(s), want its write's result", row, id, len(reqs))
	}
	got := lastToolResult(reqs[1])
	_, statErr := os.Stat(filepath.Join(f.root.cwd, id+".txt"))
	switch {
	case strings.Contains(got, minionDeclined) && statErr != nil:
		return minionDeclined
	case !strings.Contains(got, "did not run") && statErr == nil:
		return verdictRan
	}
	return got
}

// selected is the answer choosing option id.
func selected(id acp.PermissionOptionId) acp.RequestPermissionResponse {
	return acp.RequestPermissionResponse{Outcome: acp.NewRequestPermissionOutcomeSelected(id)}
}

// metaMember is q's _meta.gobble member key.
func metaMember(q acp.RequestPermissionRequest, key string) any {
	g, _ := jsonx.Member[map[string]any](q.Meta, gobble)
	return g[key]
}

// minionSession is the session q's _meta.gobble.minion names.
func minionSession(q acp.RequestPermissionRequest) string {
	mm, _ := metaMember(q, "minion").(map[string]any)
	s, _ := mm["session"].(string)
	return s
}

// holdFirst is an ask that holds the first forwarded question until release
// closes or the request is withdrawn, closing first when it arrives, and
// allows every other at once; second closes when a second one arrives.
type holdFirst struct {
	first, second, release chan struct{}
	n                      atomic.Int32
}

func newHoldFirst() *holdFirst {
	return &holdFirst{first: make(chan struct{}), second: make(chan struct{}), release: make(chan struct{})}
}

func (h *holdFirst) ask(ctx context.Context, _ acp.RequestPermissionRequest) (acp.RequestPermissionResponse, error) {
	switch h.n.Add(1) {
	case 1:
		close(h.first)
		select {
		case <-h.release:
		case <-ctx.Done():
		}
	case 2:
		close(h.second)
	}
	return selected(allowOnce), nil
}

// secondMinion is the session id of a root's second minion started through
// the runner, as the fixture's counter gives it (the first's is s2).
const secondMinion = "s4"

// spawnSecond starts job's minion under the root as its second, failing the
// test, tagged row, when its id is not secondMinion.
func (f *minionFixture) spawnSecond(t *testing.T, row string, job subagent.Job) subagent.Run {
	t.Helper()
	run := spawnMinion(t, row, f, f.root, job)
	if run.Session() != secondMinion {
		t.Fatalf("[%s] the second minion is %s, want %s", row, run.Session(), secondMinion)
	}
	return run
}

// waitAsked waits for minion id's question to wait at the root's gate,
// behind the question the client holds (0089-MADR BR16: no link's frames to
// read; the gate's waiters, as bg5's R420 leg reads them).
func (f *minionFixture) waitAsked(t *testing.T, row, id string) {
	t.Helper()
	gate := f.rootConn().gate
	waitCond(t, fmt.Sprintf("[%s] minion %s's question to wait at the root's gate", row, id), func() bool { return gate.waiting.Load() != 0 })
}

// A minion's question reaches the root's client, under the root's id and
// the minion call the client saw, both its titles "[<agent>] …", its
// _meta.gobble's other members kept and its minion member set (R48, R371);
// a refusal there is the minion's (R49); a failure there is returned as it
// came (R373); an "always" that cannot be saved is told on the root (R372);
// one question at a time (R86); a cancel withdraws it, and a late answer
// saves nothing (R127).
func TestMinionQuestion_0076(t *testing.T) {
	t.Run("fallback", questionFallback)
	t.Run("print", questionPrint)
	t.Run("outer_error", questionOuterError)
	t.Run("save_failed", questionSaveFailed)
	t.Run("fallback_one_at_a_time", questionOneAtATime)
	t.Run("late_always_after_cancel", questionLateAlways)
	t.Run("queued_never_sent", questionQueuedNeverSent)
	t.Run("after_root_closed", questionAfterRootClosed)
	t.Run("cancel_before_answer", questionCancelBeforeAnswer)
	t.Run("fallback_depth2", questionFallbackDepth2)
	t.Run("root_and_minion_one_gate", questionRootAndMinionOneGate)
	t.Run("root_question_cancelled_at_gate", questionRootCancelledAtGate)
}

// questionFallbackDepth2 asks for a depth-2 minion: its question names the
// call the root's client saw, its depth-1 parent's (R371, Q124).
func questionFallbackDepth2(t *testing.T) {
	f := askRoot(t, "R371", Options{}, acp.ClientCapabilities{}, nil)
	m1 := f.open(t, "R371", f.root, minionJob("read", "write"), "m1") // its call, call-1
	job := minionJob("read", "write")
	job.Depth, job.ParentCall = 2, "call-2"
	f.open(t, "R371", m1, job, "m2")
	if _, err := f.rootConn().RequestPermission(t.Context(), acp.RequestPermissionRequest{SessionId: "m2",
		ToolCall: acp.ToolCallUpdate{ToolCallId: "w1", Title: new("write")},
		Options:  []acp.PermissionOption{{OptionId: allowOnce, Name: "Allow", Kind: acp.PermissionOptionKindAllowOnce}}}); err != nil {
		t.Fatalf("[R371] m2's question: %v", err)
	}
	qs := forwardedOf(f.outer.Permissions())
	if len(qs) != 1 || qs[0].ToolCall.ToolCallId != "call-1" {
		t.Errorf("[R371] %d forwarded question(s), want one naming the root-visible call call-1", len(qs))
		for _, q := range qs {
			t.Logf("tool call %s", q.ToolCall.ToolCallId)
		}
	}
}

// questionCancelBeforeAnswer cancels the minion's questions while the client
// answers "allow everywhere": the cancel came first, so the question is
// answered cancelled, whichever the connection sees first (R127, Q127's
// "resolves once").
func questionCancelBeforeAnswer(t *testing.T) {
	var c *minionConn
	ask := &askClient{ask: func(context.Context, acp.RequestPermissionRequest) (acp.RequestPermissionResponse, error) {
		c.cancelQuestions("m1")
		return selected(allowAlways), nil
	}}
	f := askRoot(t, "R127", Options{}, acp.ClientCapabilities{}, ask)
	f.open(t, "R127", f.root, writeJob(""), "m1")
	c = f.rootConn()
	for range 20 { // each try a race between the answer and the cancel, without the lock's rule
		resp, err := c.RequestPermission(t.Context(), acp.RequestPermissionRequest{SessionId: "m1",
			ToolCall: acp.ToolCallUpdate{ToolCallId: "w1", Title: new("write")},
			Options:  []acp.PermissionOption{{OptionId: allowAlways, Name: "Allow", Kind: acp.PermissionOptionKindAllowAlways}}})
		if err != nil || resp.Outcome.Cancelled == nil {
			t.Fatalf("[R127] a question cancelled before its answer: %+v, %v, want cancelled", resp.Outcome, err)
		}
		c.mu.Lock()
		delete(c.stops, "m1") // the next try's question has its own run
		c.mu.Unlock()
	}
}

// questionFallback starts the minion through the tool, so its call id is the
// root's minion call's (R371).
func questionFallback(t *testing.T) {
	f := askRoot(t, "R48", Options{}, acp.ClientCapabilities{}, nil, minionCall("c7", ""), llmtest.Text("ok"))
	f.writeScript("s2")
	f.rootPrompt(t, "R48")
	qs := forwardedOf(f.outer.Permissions())
	if len(qs) != 1 {
		t.Fatalf("[R48] %d forwarded question(s), want 1", len(qs))
	}
	q := qs[0]
	if q.SessionId != f.root.id {
		t.Errorf("[R48] the question under session %s, want the root's %s", q.SessionId, f.root.id)
	}
	if q.ToolCall.ToolCallId != "c7" {
		t.Errorf("[R371] the question's tool call %q, want the root's minion call c7", q.ToolCall.ToolCallId)
	}
	if title := *q.ToolCall.Title; !strings.HasPrefix(title, "[general] ") || strings.HasPrefix(title, "[general] [") {
		t.Errorf("[R48] the title %q, want \"[general] \" once before the minion's", title)
	}
	if title, _ := metaMember(q, keyTitle).(string); !strings.HasPrefix(title, "[general] ") {
		t.Errorf("[R48] _meta.gobble.title %q, want \"[general] \" first", title)
	}
	if rule, _ := metaMember(q, "rule").(map[string]any); rule["rule"] != "ask: write" {
		t.Errorf("[R48] _meta.gobble.rule %v, want the minion's question's kept", metaMember(q, "rule"))
	}
	mm, _ := metaMember(q, "minion").(map[string]any)
	model, _ := mm["model"].(string)
	if mm["session"] != "s2" || mm["agent"] != "general" || mm["description"] != "look" || mm["depth"] != 1.0 ||
		mm["parentSession"] != string(f.root.id) || !strings.Contains(model, "/") {
		t.Errorf("[R48] _meta.gobble.minion %v, want s2, general, look, depth 1, parent %s, provider/model", mm, f.root.id)
	}
	if got := f.writeVerdict(t, "R48", "s2"); got != verdictRan {
		t.Errorf("[R48] the allowed write %q, want it run", got)
	}
}

// questionPrint refuses as print mode does (cancelled), and as a person
// does (reject_once): the minion's write does not run (R49).
func questionPrint(t *testing.T) {
	for name, answer := range map[string]acp.RequestPermissionResponse{
		"cancelled": {Outcome: acp.NewRequestPermissionOutcomeCancelled()},
		"rejected":  selected(rejectOnce),
	} {
		f := askRoot(t, "R49", Options{}, acp.ClientCapabilities{}, nil)
		f.outer.Answer = func(acp.RequestPermissionRequest) acp.RequestPermissionResponse { return answer }
		f.writeScript("s2")
		startMinion(t, "R49", f, writeJob(""))
		if n := len(forwardedOf(f.outer.Permissions())); n != 1 {
			t.Fatalf("[R49] %s: %d forwarded question(s), want 1", name, n)
		}
		if got := f.writeVerdict(t, "R49", "s2"); got != minionDeclined {
			t.Errorf("[R49] %s at the client: the minion's write %q, want %q", name, got, minionDeclined)
		}
	}
}

// questionOuterError fails the client's request: the minion's write is
// refused as the root's would be (R373).
func questionOuterError(t *testing.T) {
	ask := &askClient{ask: func(context.Context, acp.RequestPermissionRequest) (acp.RequestPermissionResponse, error) {
		return acp.RequestPermissionResponse{}, acp.NewInternalError(jsonx.Strings(map[string]string{"reason": "the client broke"}))
	}}
	f := askRoot(t, "R373", Options{}, acp.ClientCapabilities{}, ask)
	f.writeScript("s2")
	startMinion(t, "R373", f, writeJob(""))
	if n := len(ask.questions()); n != 1 {
		t.Fatalf("[R373] %d forwarded question(s), want 1", n)
	}
	if got := f.writeVerdict(t, "R373", "s2"); !strings.Contains(got, "the permission request failed") || !strings.Contains(got, "the client broke") {
		t.Errorf("[R373] the minion's write %q, want the permission request's failure", got)
	}
}

// questionSaveFailed answers "allow everywhere" where the global file
// cannot be written: the note is the root's, "[general] " first, and not
// in the minion's report (R372).
func questionSaveFailed(t *testing.T) {
	global := &globalFile{fail: errors.New("disk full")}
	f := askRoot(t, "R372", Options{Permissions: PermissionOptions{AddGlobal: global.add}}, acp.ClientCapabilities{}, nil)
	f.outer.Answer = choose(allowAlways, "")
	f.writeScript("s2")
	run := startMinion(t, "R372", f, writeJob(""))
	rootText := func() string {
		var root []acp.SessionNotification
		for _, n := range f.outer.Updates() {
			if n.SessionId == f.root.id {
				root = append(root, n)
			}
		}
		return agentText(root)
	}
	// The note is a notification, recorded on the client's own goroutine.
	told := func() bool {
		text := rootText()
		return strings.Contains(text, "[general] allow: write(") && strings.Contains(text, "was not saved where you chose: disk full")
	}
	if !eventually(t, told) {
		t.Errorf("[R372] the root's session says %q, want the minion's failed save, \"[general] \" first", rootText())
	}
	if o := run.Outcome(); strings.Contains(o.Text, "not saved") {
		t.Errorf("[R372] the minion's report %q holds the failed save", o.Text)
	}
}

// questionOneAtATime holds the first minion's question: the second
// minion's waits at the root's gate until it is answered (R86).
func questionOneAtATime(t *testing.T) {
	h := newHoldFirst()
	ask := &askClient{ask: h.ask}
	f := askRoot(t, "R86", Options{}, acp.ClientCapabilities{}, ask)
	f.writeScript("s2")
	f.writeScript(secondMinion)
	first := spawnMinion(t, "R86", f, f.root, writeJob(""))
	waitClosed(t, "R86", h.first, "the first minion's question never reached the client")
	second := f.spawnSecond(t, "R86", writeJob(""))
	// The second question waits at the gate (the event); it must not have
	// reached the client (0095-MADR T4).
	f.waitAsked(t, "R86", secondMinion)
	select {
	case <-h.second:
		t.Errorf("[R86] the second minion's question reached the client while the first's waits")
	default:
	}
	close(h.release)
	waitClosed(t, "R86", first.Done(), "the first minion did not end")
	waitClosed(t, "R86", second.Done(), "the second minion did not end")
	qs := ask.questions()
	if len(qs) != 2 || minionSession(qs[0]) != "s2" || minionSession(qs[1]) != secondMinion {
		t.Errorf("[R86] %d question(s) at the client, want s2's then %s's", len(qs), secondMinion)
	}
}

// questionLateAlways cancels the minion while its question waits: the
// client sees the request withdrawn, then answers "allow everywhere", which
// saves nothing and runs nothing (R127, Q128). The client's answer is held
// until the request is withdrawn, by nothing else: a withdrawal that never
// comes hangs the test, and the hang guard names it (0095-MADR T5).
func questionLateAlways(t *testing.T) {
	arrived, answered := make(chan struct{}), make(chan struct{})
	var withdrawn atomic.Bool
	ask := &askClient{ask: func(ctx context.Context, _ acp.RequestPermissionRequest) (acp.RequestPermissionResponse, error) {
		defer close(answered)
		close(arrived)
		<-ctx.Done()
		withdrawn.Store(true)
		return selected(allowAlways), nil
	}}
	global := &globalFile{}
	f := askRoot(t, "R127", Options{Permissions: PermissionOptions{AddGlobal: global.add}}, acp.ClientCapabilities{}, ask)
	f.writeScript("s2")
	run := spawnMinion(t, "R127", f, f.root, writeJob(""))
	waitClosed(t, "R127", arrived, "the minion's question never reached the outer client")
	cancelMinion(t, f.a, "R127,BR95", run.Session()) // the user's cancel of the minion (0089-MADR BR95)
	waitClosed(t, "R127", run.Done(), "the cancelled minion did not end")
	waitClosed(t, "R127", answered, "the client never answered")
	if !withdrawn.Load() {
		t.Errorf("[R127] the outer client saw no withdrawal of its question after the minion's cancel")
	}
	// The rules are read once the late answer is on the wire (Q128).
	sentAlways := func() bool {
		for _, r := range f.c.Recorder.Records() {
			if r.Direction == "sent" && strings.Contains(string(r.Frame), `"result"`) && strings.Contains(string(r.Frame), string(allowAlways)) {
				return true
			}
		}
		return false
	}
	if !eventually(t, sentAlways) {
		t.Fatalf("[R127] the client's late answer never reached the wire")
	}
	f.a.mu.Lock()
	layers := slices.Clone(f.root.rules.Layers)
	if m := f.sessionLocked("s2"); m != nil {
		layers = append(layers, m.rules.Layers...)
	}
	f.a.mu.Unlock()
	for _, layer := range layers {
		for _, r := range layer {
			if strings.HasPrefix(r.String(), "allow: write") {
				t.Errorf("[R127] a rule saved after the cancel: %s", r)
			}
		}
	}
	if texts := global.texts(); len(texts) != 0 {
		t.Errorf("[R127] the global file was written after the cancel: %v", texts)
	}
	if _, err := os.Stat(filepath.Join(f.root.cwd, "s2.txt")); err == nil {
		t.Errorf("[R127] the cancelled minion's write ran")
	}
}

// questionQueuedNeverSent cancels a minion whose question waits at the
// root's gate behind another's: it is never sent (R127).
func questionQueuedNeverSent(t *testing.T) {
	h := newHoldFirst()
	ask := &askClient{ask: h.ask}
	f := askRoot(t, "R127", Options{}, acp.ClientCapabilities{}, ask)
	f.writeScript("s2")
	f.writeScript(secondMinion)
	first := spawnMinion(t, "R127", f, f.root, writeJob(""))
	waitClosed(t, "R127", h.first, "the first minion's question never reached the client")
	second := f.spawnSecond(t, "R127", writeJob(""))
	f.waitAsked(t, "R127", secondMinion)
	cancelMinion(t, f.a, "R127,BR95", second.Session()) // the user's cancel of the minion (0089-MADR BR95)
	waitClosed(t, "R127", second.Done(), "the cancelled minion did not end")
	close(h.release)
	waitClosed(t, "R127", first.Done(), "the first minion did not end")
	qs := ask.questions()
	if len(qs) != 1 || minionSession(qs[0]) != "s2" {
		t.Errorf("[R127] %d question(s) at the client, want only s2's: %s's, queued when cancelled, is never sent", len(qs), secondMinion)
	}
	if _, err := os.Stat(filepath.Join(f.root.cwd, secondMinion+".txt")); err == nil {
		t.Errorf("[R127] the cancelled minion's write ran")
	}
}

// questionAfterRootClosed asks for a minion of a closed root: answered
// cancelled, unsent (R127). A guard: at P5d1 every question was.
func questionAfterRootClosed(t *testing.T) {
	f := askRoot(t, "R127", Options{}, acp.ClientCapabilities{}, nil)
	startMinion(t, "R127", f, minionJob("read"))
	c := f.rootConn()
	if _, err := f.c.Client.CloseSession(t.Context(), acp.CloseSessionRequest{SessionId: f.root.id}); err != nil {
		t.Fatalf("[R127] close the root: %v", err)
	}
	resp, err := c.RequestPermission(t.Context(), acp.RequestPermissionRequest{SessionId: "s2",
		ToolCall: acp.ToolCallUpdate{ToolCallId: "w1", Title: new("write")},
		Options:  []acp.PermissionOption{{OptionId: allowOnce, Name: "Allow", Kind: acp.PermissionOptionKindAllowOnce}}})
	if err != nil || resp.Outcome.Cancelled == nil {
		t.Errorf("[R127] a closed root's minion's question: %+v, %v, want cancelled", resp.Outcome, err)
	}
	if n := len(f.outer.Permissions()); n != 0 {
		t.Errorf("[R127] %d question(s) sent for a closed root's minion, want none", n)
	}
}

// fsCaps offers both file methods and a terminal.
var fsCaps = acp.ClientCapabilities{Fs: acp.FileSystemCapabilities{ReadTextFile: true, WriteTextFile: true}, Terminal: true}

// A minion's files and terminals are its root's client's when it offers
// them, each request under the root's id, a terminal/create given the
// minion's cwd; a minion reaches only its own terminals, and those it
// leaves are released (R21; ACP-30).
func TestMinionForwardsFS_0076(t *testing.T) {
	t.Run("fallback", fsFallback)
	t.Run("root_closed", fsRootClosed)
	t.Run("not_advertised", fsNotAdvertised)
	t.Run("terminal_cwd_explicit", fsTerminalCwd)
	t.Run("terminal_foreign_id", fsTerminalForeignID)
	t.Run("terminal_released", fsTerminalReleased)
}

// readScript sets minion s2's script: one read of path, then a reply.
func readScript(t *testing.T, f *minionFixture, path string) {
	t.Helper()
	args, err := jsonx.Marshal(map[string]string{"path": path}) // a Windows path's backslashes escaped
	if err != nil {
		t.Fatal(err)
	}
	f.mu.Lock()
	f.scripts["s2"] = llmtest.NewScript(llmtest.ToolCall("r1", "read", string(args)), llmtest.Text("done"))
	f.mu.Unlock()
}

func fsFallback(t *testing.T) {
	ask := &askClient{}
	f := askRoot(t, "R21", Options{}, fsCaps, ask)
	path, made := filepath.Join(f.root.cwd, "f.txt"), filepath.Join(f.root.cwd, "made.txt")
	// gobble's read stats the file on disk and takes its text from the
	// client, which may hold an unsaved buffer.
	if err := os.WriteFile(path, []byte("the local text"), 0o600); err != nil {
		t.Fatal(err)
	}
	f.outer.Files = map[string]string{path: "the client's text"}
	readArgs, err := jsonx.Marshal(map[string]string{"path": path})
	if err != nil {
		t.Fatal(err)
	}
	writeArgs, err := jsonx.Marshal(map[string]string{"path": made, "content": "y"})
	if err != nil {
		t.Fatal(err)
	}
	f.mu.Lock()
	f.scripts["s2"] = llmtest.NewScript(llmtest.ToolCall("r1", "read", string(readArgs)),
		llmtest.ToolCall("w1", "write", string(writeArgs)), llmtest.Text("done"))
	f.mu.Unlock()
	startMinion(t, "R21", f, minionJob("read", "write"))
	if calls := f.outer.FileCalls(); !slices.Contains(calls, "read "+path) || !slices.Contains(calls, "write "+made) {
		t.Errorf("[R21] the client's file calls %q, want the minion's read and write", calls)
	}
	if got := lastToolResult(f.script("s2").Requests()[1]); !strings.Contains(got, "the client's text") {
		t.Errorf("[R21] the minion read %q, want the client's text", got)
	}
	f.checkRootIDs(t, ask, "read", "write")
}

// With its root closed, a minion's file and terminal requests are
// refused there, and the client is not asked.
func fsRootClosed(t *testing.T) {
	ask := &askClient{}
	f := askRoot(t, "R21", Options{}, fsCaps, ask)
	f.outer.Files = map[string]string{}
	f.outer.Terminals = &acptest.Terminals{Output: "hi"}
	f.open(t, "R21", f.root, minionJob("bash"), "m1")
	c := f.rootConn()
	if _, err := f.c.Client.CloseSession(t.Context(), acp.CloseSessionRequest{SessionId: f.root.id}); err != nil {
		t.Fatalf("[R21] close the root: %v", err)
	}
	_, err := c.ReadTextFile(t.Context(), acp.ReadTextFileRequest{SessionId: "m1", Path: filepath.Join(f.root.cwd, "f.txt")})
	if code, _ := rpcRefusal(t, "R21", err); code != -32602 {
		t.Errorf("[R21] a closed root's minion's read: code %d, want -32602", code)
	}
	_, err = c.CreateTerminal(t.Context(), acp.CreateTerminalRequest{SessionId: "m1", Command: "echo"})
	if code, _ := rpcRefusal(t, "R21", err); code != -32602 {
		t.Errorf("[R21] a closed root's minion's terminal: code %d, want -32602", code)
	}
	if got := ask.servedRequests(); len(got) != 0 {
		t.Errorf("[R21] the client served %q for a closed root's minion, want nothing", got)
	}
}

// A guard: a client that offers nothing is never asked (V2).
func fsNotAdvertised(t *testing.T) {
	f := askRoot(t, "R21", Options{}, acp.ClientCapabilities{}, nil)
	path := filepath.Join(f.root.cwd, "f.txt")
	if err := os.WriteFile(path, []byte("the local text"), 0o600); err != nil {
		t.Fatal(err)
	}
	f.outer.Files = map[string]string{path: "the client's text"}
	readScript(t, f, path)
	startMinion(t, "R21", f, minionJob("read"))
	if calls := f.outer.FileCalls(); len(calls) != 0 {
		t.Errorf("[R21] the client's file calls %q, want none", calls)
	}
	if got := lastToolResult(f.script("s2").Requests()[1]); !strings.Contains(got, "the local text") {
		t.Errorf("[R21] the minion read %q, want the local text", got)
	}
}

func fsTerminalCwd(t *testing.T) {
	f := askRoot(t, "R21", Options{Tools: clientTerminalBash(t)}, fsCaps, nil)
	f.outer.Terminals = &acptest.Terminals{Output: "hi"}
	f.mu.Lock()
	f.scripts["s2"] = llmtest.NewScript(llmtest.ToolCall("b1", "bash", `{"command":"echo hi"}`), llmtest.Text("done"))
	f.mu.Unlock()
	startMinion(t, "R21", f, minionJob("bash"))
	reqs := f.outer.Terminals.Requests()
	if len(reqs) != 1 {
		t.Fatalf("[R21] %d terminal/create request(s), want the minion's one", len(reqs))
	}
	if reqs[0].SessionId != f.root.id || reqs[0].Cwd == nil || *reqs[0].Cwd != f.root.cwd {
		t.Errorf("[R21] terminal/create under %s with cwd %v, want the root's id and the minion's cwd %s",
			reqs[0].SessionId, reqs[0].Cwd, f.root.cwd)
	}
	// gobble's bash names its cwd; a minion's terminal/create that names
	// none is given the minion's (ACP-30, PLM1a).
	m := f.open(t, "R21", f.root, minionJob("bash"), "m1")
	if _, err := f.rootConn().CreateTerminal(t.Context(), acp.CreateTerminalRequest{SessionId: "m1", Command: "echo"}); err != nil {
		t.Fatalf("[R21] m1's terminal: %v", err)
	}
	reqs = f.outer.Terminals.Requests()
	if last := reqs[len(reqs)-1]; last.Cwd == nil || *last.Cwd != m.cwd || !filepath.IsAbs(*last.Cwd) {
		t.Errorf("[R21] a terminal/create naming no cwd forwarded with cwd %v, want the minion's absolute cwd %s", last.Cwd, m.cwd)
	}
}

func fsTerminalForeignID(t *testing.T) {
	ask := &askClient{}
	f := askRoot(t, "R21", Options{}, fsCaps, ask)
	f.outer.Terminals = &acptest.Terminals{Output: "hi"}
	f.open(t, "R21", f.root, minionJob("bash"), "m1")
	f.open(t, "R21", f.root, minionJob("bash"), "m2")
	c := f.rootConn()
	made, err := c.CreateTerminal(t.Context(), acp.CreateTerminalRequest{SessionId: "m1", Command: "echo"})
	if err != nil {
		t.Fatalf("[R21] m1's terminal: %v", err)
	}
	if _, err := c.TerminalOutput(t.Context(), acp.TerminalOutputRequest{SessionId: "m1", TerminalId: made.TerminalId}); err != nil {
		t.Errorf("[R21] m1's own terminal's output: %v", err)
	}
	_, err = c.TerminalOutput(t.Context(), acp.TerminalOutputRequest{SessionId: "m2", TerminalId: made.TerminalId})
	if code, _ := rpcRefusal(t, "R21", err); code != -32602 {
		t.Errorf("[R21] m2 asking for m1's terminal: code %d, want -32602", code)
	}
	if calls := f.outer.Terminals.Calls(); len(calls) != 2 {
		t.Errorf("[R21] the client's terminal calls %q, want m1's create and output alone", calls)
	}
	// m1's own terminal, each method under the root's id.
	if _, err := c.WaitForTerminalExit(t.Context(), acp.WaitForTerminalExitRequest{SessionId: "m1", TerminalId: made.TerminalId}); err != nil {
		t.Errorf("[R21] m1's wait_for_exit: %v", err)
	}
	if _, err := c.KillTerminal(t.Context(), acp.KillTerminalRequest{SessionId: "m1", TerminalId: made.TerminalId}); err != nil {
		t.Errorf("[R21] m1's kill: %v", err)
	}
	if _, err := c.ReleaseTerminal(t.Context(), acp.ReleaseTerminalRequest{SessionId: "m1", TerminalId: made.TerminalId}); err != nil {
		t.Errorf("[R21] m1's release: %v", err)
	}
	f.checkRootIDs(t, ask, "create", "output", "wait_for_exit", "kill", "release")
	// A terminal its minion released is no longer its, so its close
	// releases nothing again: restated by 0089-MADR BR61d (7), the closer is
	// the root's session/close, which releases its minions' terminals.
	if _, err := f.c.Client.CloseSession(t.Context(), acp.CloseSessionRequest{SessionId: f.root.id}); err != nil {
		t.Fatalf("[R21] close the root: %v", err)
	}
	var releases int
	for _, call := range f.outer.Terminals.Calls() {
		if call == "release" {
			releases++
		}
	}
	if releases != 1 {
		t.Errorf("[R21] m1's terminal released %d time(s), want once, by m1", releases)
	}
}

func fsTerminalReleased(t *testing.T) {
	released := func(f *minionFixture) bool { return slices.Contains(f.outer.Terminals.Calls(), "release") }
	// Its own close's part is retired with Agent.closeMinion: a run's end
	// releasing its terminal, the fourth part, holds its outcome (0089-MADR
	// BR61d (7), L16).
	// Its root's close releases a minion's terminal.
	f := askRoot(t, "R21", Options{}, fsCaps, nil)
	f.outer.Terminals = &acptest.Terminals{Output: "hi"}
	f.open(t, "R21", f.root, minionJob("bash"), "m1")
	if _, err := f.rootConn().CreateTerminal(t.Context(), acp.CreateTerminalRequest{SessionId: "m1", Command: "echo"}); err != nil {
		t.Fatalf("[R21] m1's terminal: %v", err)
	}
	if _, err := f.c.Client.CloseSession(t.Context(), acp.CloseSessionRequest{SessionId: f.root.id}); err != nil {
		t.Fatalf("[R21] close the root: %v", err)
	}
	if !released(f) {
		t.Errorf("[R21] the terminal a closed root's minion left: calls %q, want it released", f.outer.Terminals.Calls())
	}
	// One the client makes after its minion's sweep, as a run ends, is
	// released at once: nothing would release it later.
	f = askRoot(t, "R21", Options{}, fsCaps, nil)
	f.outer.Terminals = &acptest.Terminals{Output: "hi"}
	f.open(t, "R21", f.root, minionJob("bash"), "m1")
	f.rootConn().releaseTerminals(t.Context(), "m1")
	if _, err := f.rootConn().CreateTerminal(t.Context(), acp.CreateTerminalRequest{SessionId: "m1", Command: "echo"}); err != nil {
		t.Fatalf("[R21] m1's late terminal: %v", err)
	}
	if calls := f.outer.Terminals.Calls(); !slices.Equal(calls, []string{"create", "release"}) {
		t.Errorf("[R21] a terminal made after its minion's sweep: calls %q, want it created and released", calls)
	}
	// Its run's end releases a minion's terminal.
	held := &heldModel{entered: make(chan struct{}), ended: make(chan struct{})}
	f = askRoot(t, "R21", Options{Provider: func(*provider.ModelData, string, llm.Retry) (llm.Provider, error) { return held, nil }}, fsCaps, nil)
	f.outer.Terminals = &acptest.Terminals{Output: "hi"}
	run := spawnMinion(t, "R21", f, f.root, minionJob("bash"))
	waitClosed(t, "R21", held.entered, "the minion's turn never started")
	if _, err := f.rootConn().CreateTerminal(t.Context(), acp.CreateTerminalRequest{SessionId: acp.SessionId(run.Session()), Command: "echo"}); err != nil {
		t.Fatalf("[R21] the running minion's terminal: %v", err)
	}
	cancelMinion(t, f.a, "R21,BR95", run.Session()) // the user's cancel of the minion (0089-MADR BR95)
	waitClosed(t, "R21", run.Done(), "the cancelled minion did not end")
	if !eventually(t, func() bool { return released(f) }) {
		t.Errorf("[R21] the terminal an ended run left: calls %q, want it released", f.outer.Terminals.Calls())
	}
}
