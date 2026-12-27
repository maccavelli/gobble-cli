package acpserver

import (
	"bufio"
	"context"
	"encoding/json/jsontext"
	"fmt"
	"io"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	acp "github.com/maccavelli/acp-go-sdk2"

	"github.com/maccavelli/gobble-cli/compaction"
	"github.com/maccavelli/gobble-cli/jsonx"
	"github.com/maccavelli/gobble-cli/llm"
	"github.com/maccavelli/gobble-cli/llm/llmtest"
	"github.com/maccavelli/gobble-cli/llm/provider"
	"github.com/maccavelli/gobble-cli/session"
	"github.com/maccavelli/gobble-cli/subagent"
)

// P5c's stop paths (0089-MADR T14, MR14, MR15, BR103, BR106, BR107, BR109;
// 0089-PLAN P5c, pass 3a): every path that ends a turn's or a wait's context
// closes the waiting run's stop signal, with its cause, and the wait acts on
// that cause alone. Each leg runs in a synctest bubble: synctest.Wait says
// the bubble is durably blocked, so "the turn stays blocked" is read without
// a deadline of the test's own, and the fake clock reads the bounds.

// TestStopPaths_0089: T14's legs. A root turn waits at T1 on a background
// minion whose tool blocks until its context ends, unless the leg says
// otherwise; each leg asserts, with synctest.Wait and the tree's onStop,
// which signals closed with which cause, that the waiting turn returned, and
// the response and run statuses. cascade_depth2 and halt are P6's (depth 2
// and batches), each waiting on a depth-2 run rather than at T1.
func TestStopPaths_0089(t *testing.T) {
	t.Run("session_cancel", stopSessionCancel)
	t.Run("minion_cancel", stopMinionCancel)
	t.Run("late_cancel", stopLateCancel)
	t.Run("late_cancel_before_claim", stopLateCancelBeforeClaim)
	t.Run("cancel_request", stopCancelRequest)
	t.Run("cancel_request_before_claim", stopCancelRequestBeforeClaim)
	t.Run("session_close", stopSessionClose)
	t.Run("agent_close", stopAgentClose)
	t.Run("input_end", stopInputEnd)
	t.Run("serve_context_ends", stopServeContextEnds)
	t.Run("connection_closed", stopConnectionClosed)
	t.Run("compaction_cancel", stopCompactionCancel)
	t.Run("refused_prompt_then_cancel", stopRefusedPromptThenCancel)
	t.Run("second_prompt_refused", stopSecondPromptRefused)
	t.Run("cancel_between_claim_and_begin", stopCancelBetweenClaimAndBegin)
	t.Run("cancel_request_after_turn", stopCancelRequestAfterTurn)
	t.Run("cancel_request_respelled_id", func(t *testing.T) {
		t.Run("number", func(t *testing.T) { stopCancelRequestRespelled(t, `7`, `7.0`) })
		t.Run("string", func(t *testing.T) { stopCancelRequestRespelled(t, `"a"`, `"\u0061"`) })
	})
	t.Run("serve_joins_watcher", stopServeJoinsWatcher)
	t.Run("root_opened_after_input_end", stopRootOpenedAfterInputEnd)
	t.Run("cascade_depth2", stopCascadeDepth2) // P6: depth 2
	t.Run("halt", stopHaltDepth2)              // P6: depth 2 and batches
}

// depth2Child makes the turn of each minion whose parent is s2 take the
// fixture's hold tool (holdTurns), whatever its id.
func (b *bgFixture) depth2Child() {
	b.a.beforeMinionClaim = func(ms *liveSession) {
		if ms.minion != nil && ms.minion.parent.id == "s2" {
			b.minion(string(ms.id), holdTurns()...)
		}
	}
}

// childOf is s2's one minion's id, read from s2's file.
func (b *bgFixture) childOf(t *testing.T, row string) string {
	t.Helper()
	ms := b.session("s2")
	if ms == nil {
		t.Fatalf("[%s] s2's session is gone", row)
	}
	kids := spawnsOf(ms.log.Entries(), "s2")
	if len(kids) != 1 {
		t.Fatalf("[%s] s2 spawned %d minion(s), want one", row, len(kids))
	}
	return kids[0].Session
}

// stopCascadeDepth2: the root's foreground call starts s2, whose foreground
// call starts a depth-2 run whose tool blocks until its context ends; the
// root's session/cancel closes the turn's signal and both runs' with
// CauseTurn; s2's wait on its child drains and returns, both end cancelled,
// and the turn answers cancelled (T14, MR14; PLT14k).
func stopCascadeDepth2(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		stops := &stopLog{}
		b := newBG(t, "T14", Options{treeHooks: stops.hooks()}, llmtest.ToolCall("c1", "minion", fgArgs), llmtest.Text("after"),
			llmtest.Text("more"))
		b.letTool(t)
		b.minion("s2", llmtest.ToolCall("d1", "minion", fgArgs), llmtest.Text("depth-1 done"))
		b.depth2Child()
		done := b.promptAsync(t, "go")
		waitClosed(t, "T14", b.hold.entered, "the depth-2 run's tool never began")
		synctest.Wait()
		child := b.childOf(t, "T14")
		b.cancelRoot(t, "T14")
		r := answeredNow(t, "T14", done, "the root's turn still waits after session/cancel: the depth-1 run's wait on its child did not drain")
		if r.err != nil || r.resp.StopReason != acp.StopReasonCancelled {
			t.Errorf("[T14] the cancelled turn answered %q, %v; want cancelled", r.resp.StopReason, r.err)
		}
		onlyCause(t, "T14", stops, subagent.CauseTurn, "s1", "s2", child)
		b.endedWith(t, "T14", "s2", statusCancelled)
		if got := endStatuses(b.session("s2").log.Entries(), child); !slices.Equal(got, []string{string(statusCancelled)}) {
			t.Errorf("[T14] s2's file holds the end(s) %q of its child %s, want one, cancelled", got, child)
		}
	})
}

// stopHaltDepth2: the root's reply is [c1 foreground, c2 foreground]; c1's
// s2 waits on its own foreground depth-2 run, whose tool blocks until its
// context ends; c2's minion's model call is held until then, and let go: its
// result fails to append, so the root's batch halts: CauseHalt on s2 and its
// child, none on c2's run, which returned, or on the turn; s2's wait on its
// child drains, both end cancelled, and the turn answers its error (T14, T6,
// MR14; PLT14l).
func stopHaltDepth2(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		stops := &stopLog{}
		st := newRollStore()
		st.failAppend = func(e session.Entry) bool { return e.Message != nil && e.Message.ToolCallID == "c2" }
		b := newBG(t, "T14", Options{Store: st, treeHooks: stops.hooks()},
			replyOf([3]string{"c1", "minion", fgArgs}, [3]string{"c2", "minion", fgArgs}), llmtest.Text("never"))
		b.letTool(t)
		b.minion("s2", llmtest.ToolCall("d1", "minion", fgArgs), llmtest.Text("depth-1 done"))
		var mu sync.Mutex
		var lets []func()
		b.a.beforeMinionClaim = func(ms *liveSession) {
			switch {
			case ms.minion != nil && ms.minion.parent.id == "s2":
				b.minion(string(ms.id), holdTurns()...)
			case ms.id != "s2":
				let := b.minion(string(ms.id), llmtest.Text("second")).holdCall(1)
				mu.Lock()
				lets = append(lets, let)
				mu.Unlock()
			}
		}
		letAll := func() {
			mu.Lock()
			defer mu.Unlock()
			for _, let := range lets {
				let()
			}
		}
		t.Cleanup(letAll)
		done := b.promptAsync(t, "go")
		waitClosed(t, "T14", b.hold.entered, "s2's depth-2 run's tool never began")
		synctest.Wait()
		child := b.childOf(t, "T14")
		if len(stops.all()) != 0 {
			t.Fatalf("[T14] onStop recorded %+v before c2's run was let go, want nothing", stops.all())
		}
		letAll() // c2's run ends; its result's append fails
		synctest.Wait()
		for _, s := range stops.all() {
			if s.cause != subagent.CauseHalt || s.id != "s2" && s.id != child {
				t.Errorf("[T14,T6] onStop recorded %s's stop with cause %v, want CauseHalt on s2 and its child %s alone: %+v",
					s.id, s.cause, child, stops.all())
			}
		}
		for _, id := range []string{"s2", child} {
			if len(causes(stops, id)) == 0 {
				t.Errorf("[T14,T6] onStop recorded no stop of %s, want CauseHalt: %+v", id, stops.all())
			}
		}
		b.endedWith(t, "T14", "s2", statusCancelled)
		if got := endStatuses(b.session("s2").log.Entries(), child); !slices.Equal(got, []string{string(statusCancelled)}) {
			t.Errorf("[T14] s2's file holds the end(s) %q of its child %s, want one, cancelled: the halted depth-1's wait drained", got, child)
		}
		if r := answeredNow(t, "T14", done, "the halted turn never answered"); r.err == nil {
			t.Errorf("[T14,T3] the halted turn answered %q with no error, want the append's failure", r.resp.StopReason)
		}
	})
}

// --- the fixtures ---

// holdAt is a test hook that holds its first caller: entered closes as that
// caller arrives, and it returns once release is called. Later callers, and
// any caller once released, pass at once.
type holdAt struct {
	entered, let chan struct{}
	first, rel   sync.Once
}

func newHoldAt() *holdAt { return &holdAt{entered: make(chan struct{}), let: make(chan struct{})} }

// at is the hook's body.
func (h *holdAt) at() {
	held := false
	h.first.Do(func() { held = true; close(h.entered) })
	if held {
		<-h.let
	}
}

func (h *holdAt) release() { h.rel.Do(func() { close(h.let) }) }

// rootTurns are the root's replies in a leg whose turn waits at T1 on one
// background minion: the call, its text, then a reply for each later model
// call.
func rootTurns() []llmtest.Turn {
	return []llmtest.Turn{bgCall("c1"), llmtest.Text("started"), llmtest.Text("got it"), llmtest.Text("again"), llmtest.Text("more")}
}

// holdTurns are minion s2's replies when its tool is the fixture's hold.
func holdTurns() []llmtest.Turn {
	return []llmtest.Turn{llmtest.ToolCall("h1", "hold", `{}`), llmtest.Text("found")}
}

// letTool is the fixture's hold tool's release, once.
func (b *bgFixture) letTool(t *testing.T) func() {
	var once sync.Once
	release := func() { once.Do(func() { close(b.hold.release) }) }
	t.Cleanup(release)
	return release
}

// waitingOnS2 sends the root's prompt and returns once its turn waits at T1
// on s2, whose tool has begun.
func (b *bgFixture) waitingOnS2(t *testing.T, row string) <-chan promptRes {
	t.Helper()
	b.minion("s2", holdTurns()...)
	done := b.promptAsync(t, "go")
	waitClosed(t, row, b.hold.entered, "s2's tool never began")
	b.waitsFor(t, row, done)
	return done
}

// answeredNow is the prompt's answer once the bubble is durably blocked; a
// prompt not answered by then fails the test with what.
func answeredNow(t *testing.T, row string, done <-chan promptRes, what string) promptRes {
	t.Helper()
	synctest.Wait()
	select {
	case r := <-done:
		return r
	default:
		t.Fatalf("[%s] %s", row, what)
		return promptRes{}
	}
}

// notAnswered fails the test, tagged row, when the prompt has answered once
// the bubble is durably blocked.
func notAnswered(t *testing.T, row string, done <-chan promptRes, what string) {
	t.Helper()
	synctest.Wait()
	select {
	case r := <-done:
		t.Fatalf("[%s] %s: it answered %q, %v", row, what, r.resp.StopReason, r.err)
	default:
	}
}

// causes are the causes onStop recorded for id, in order.
func causes(stops *stopLog, id string) []subagent.Cause {
	var out []subagent.Cause
	for _, s := range stops.all() {
		if s.id == id {
			out = append(out, s.cause)
		}
	}
	return out
}

// onlyCause fails the test, tagged row, unless every stop onStop recorded
// has cause c and each of ids has one.
func onlyCause(t *testing.T, row string, stops *stopLog, c subagent.Cause, ids ...string) {
	t.Helper()
	for _, s := range stops.all() {
		if s.cause != c {
			t.Errorf("[%s] onStop recorded %s's stop with cause %v, want only %v: %+v", row, s.id, s.cause, c, stops.all())
		}
	}
	for _, id := range ids {
		if len(causes(stops, id)) == 0 {
			t.Errorf("[%s] onStop recorded no stop of %s, want its signal closed with %v: %+v", row, id, c, stops.all())
		}
	}
}

// endedWith waits for minion id's run to end and checks its one end entry's
// status in the root's file.
func (b *bgFixture) endedWith(t *testing.T, row, id string, want subagent.Status) {
	t.Helper()
	b.untracked(t, id)
	if n, status := b.endsOf(id); n != 1 || status != string(want) {
		t.Errorf("[%s] the root's file holds %d end(s) of %s, the last %q; want one, %s", row, n, id, status, want)
	}
}

// startHeldRun starts a background run of the hold tool under the root,
// outside any turn, and waits for its tool to begin.
func (b *bgFixture) startHeldRun(t *testing.T, row string) *minionRun {
	t.Helper()
	b.minion("s2", holdTurns()...)
	run, err := (&minionTask{a: b.a, parent: b.root}).Start(context.WithoutCancel(t.Context()), holdJob(), nil)
	if err != nil {
		t.Fatalf("[%s] start s2: %v", row, err)
	}
	waitClosed(t, row, b.hold.entered, "s2's tool never began")
	return run.(*minionRun)
}

// rawPeer is a client that writes raw JSON-RPC to Serve, so a test chooses
// each request's id and sends $/cancel_request as a client spells it. A
// request of the agent's is refused, so nothing waits on this client.
type rawPeer struct {
	t     *testing.T
	wmu   sync.Mutex // one frame at a time
	w     io.WriteCloser
	mu    sync.Mutex
	waits map[string]chan rawAnswer // by requestKey of the id
	next  atomic.Int64
	// served is Serve's return.
	served chan error
}

// rawError is a JSON-RPC error.
type rawError struct {
	Code    int            `json:"code"`
	Message string         `json:"message"`
	Data    jsontext.Value `json:"data"`
}

// rawAnswer is a response: its result or its error.
type rawAnswer struct {
	Result jsontext.Value
	Err    *rawError
}

// stopReason is the answer's result's stopReason, "" for an error.
func (r rawAnswer) stopReason(t *testing.T) acp.StopReason {
	t.Helper()
	if r.Err != nil {
		return ""
	}
	var resp acp.PromptResponse
	if err := jsonx.Unmarshal(r.Result, &resp); err != nil {
		t.Fatalf("a prompt's result %s: %v", r.Result, err)
	}
	return resp.StopReason
}

// servedOpts are Options for Serve with the bgFixture's provider and tools.
func servedOpts(b *bgFixture, opts Options) Options {
	opts.Provider = func(_ *provider.ModelData, sid string, _ llm.Retry) (llm.Provider, error) { return b.probeOf(sid), nil }
	if opts.Tools == nil {
		opts.Tools = append(minionTestTools(), b.hold)
	}
	if opts.Subagents.MaxConcurrent == 0 {
		opts.Subagents.MaxConcurrent = 3
	}
	if opts.Models == nil {
		opts.Models = oneProvider
	}
	if opts.Settings == nil {
		opts.Settings = func(string) SessionSettings { return SessionSettings{Subagents: SubagentSettings{Enabled: true}} }
	}
	if opts.NewID == nil {
		opts.NewID = counterIDs()
	}
	return opts
}

// servedConfig varies newServedBG: Serve's context, an input that is no
// io.Closer, and the hooks set on the Agent before it serves.
type servedConfig struct {
	ctx      context.Context
	noCloser bool
	hooks    func(*Agent)
	// noRoot leaves the root unopened.
	noRoot bool
}

// newServedBG is a bgFixture served through Serve over in-process pipes, with
// a rawPeer as its client, initialized, and its root s1 open unless cfg says
// not. b.c is nil: the client is the rawPeer.
func newServedBG(t *testing.T, row string, opts Options, cfg servedConfig, root ...llmtest.Turn) (*bgFixture, *rawPeer) {
	t.Helper()
	b := &bgFixture{probes: map[string]*probe{}, hold: newHoldTool()}
	opts = servedOpts(b, opts)
	var ag *Agent
	opts.onNew = func(a *Agent) {
		ag = a
		if cfg.hooks != nil {
			cfg.hooks(a)
		}
	}
	ctx := cfg.ctx
	if ctx == nil {
		ctx = context.WithoutCancel(t.Context())
	}
	inR, inW := io.Pipe()
	outR, outW := io.Pipe()
	var in io.Reader = inR
	if cfg.noCloser {
		in = struct{ io.Reader }{inR}
	}
	p := &rawPeer{t: t, w: inW, waits: map[string]chan rawAnswer{}, served: make(chan error, 1)}
	p.next.Store(100)
	b.probes["s1"] = newProbe(root...)
	go func() {
		p.served <- Serve(ctx, in, outW, ServeOptions{Agent: opts})
		outW.Close() //nolint:errcheck,gosec // test pipe
	}()
	go p.read(outR)
	t.Cleanup(func() {
		inW.Close() //nolint:errcheck,gosec // test pipe
		inR.Close() //nolint:errcheck,gosec // test pipe
		<-p.served
	})
	init, err := jsonx.Marshal(acp.InitializeRequest{ProtocolVersion: acp.ProtocolVersionNumber})
	if err != nil {
		t.Fatal(err)
	}
	if a := <-p.call(p.id(), acp.AgentMethodInitialize, string(init)); a.Err != nil {
		t.Fatalf("[%s] initialize: %+v", row, a.Err)
	}
	b.minionFixture = &minionFixture{a: ag, scripts: map[string]*llmtest.Script{}}
	if cfg.noRoot {
		return b, p
	}
	id := p.newSession(t, row)
	b.root = b.session(id)
	return b, p
}

// newSession opens a root session and returns its id.
func (p *rawPeer) newSession(t *testing.T, row string) acp.SessionId {
	t.Helper()
	ns, err := jsonx.Marshal(acp.NewSessionRequest{Cwd: t.TempDir(), McpServers: []acp.McpServer{}})
	if err != nil {
		t.Fatal(err)
	}
	a := <-p.call(p.id(), acp.AgentMethodSessionNew, string(ns))
	if a.Err != nil {
		t.Fatalf("[%s] session/new: %+v", row, a.Err)
	}
	var resp acp.NewSessionResponse
	if err := jsonx.Unmarshal(a.Result, &resp); err != nil {
		t.Fatalf("[%s] session/new's result: %v", row, err)
	}
	return resp.SessionId
}

// id is a fresh request id.
func (p *rawPeer) id() string { return strconv.FormatInt(p.next.Add(1), 10) }

// send writes one frame.
func (p *rawPeer) send(frame string) {
	p.wmu.Lock()
	defer p.wmu.Unlock()
	if _, err := io.WriteString(p.w, frame+"\n"); err != nil {
		p.t.Errorf("rawPeer: write %.60q: %v", frame, err)
	}
}

// call sends request id (raw JSON) and returns where its answer arrives.
func (p *rawPeer) call(id, method, params string) <-chan rawAnswer {
	ch := make(chan rawAnswer, 1)
	p.mu.Lock()
	p.waits[requestKey([]byte(id))] = ch
	p.mu.Unlock()
	p.send(`{"jsonrpc":"2.0","id":` + id + `,"method":"` + method + `","params":` + params + `}`)
	return ch
}

// notify sends a notification.
func (p *rawPeer) notify(method, params string) {
	p.send(`{"jsonrpc":"2.0","method":"` + method + `","params":` + params + `}`)
}

// prompt sends session id the prompt text as request rid.
func (p *rawPeer) prompt(rid string, id acp.SessionId, text string) <-chan rawAnswer {
	return p.call(rid, acp.AgentMethodSessionPrompt, `{"sessionId":`+string(jsonx.Quote(string(id)))+`,"prompt":[{"type":"text","text":`+string(jsonx.Quote(text))+`}]}`)
}

// cancel sends session/cancel of session id.
func (p *rawPeer) cancel(id acp.SessionId) {
	p.notify(acp.AgentMethodSessionCancel, `{"sessionId":`+string(jsonx.Quote(string(id)))+`}`)
}

// cancelRequest sends $/cancel_request naming rid, spelled as given.
func (p *rawPeer) cancelRequest(rid string) {
	p.notify(acp.ProtocolMethodCancelRequest, `{"requestId":`+rid+`}`)
}

func (p *rawPeer) read(r io.Reader) {
	br := bufio.NewReader(r)
	for {
		line, err := br.ReadBytes('\n')
		if len(strings.TrimSpace(string(line))) > 0 {
			p.frame(line)
		}
		if err != nil {
			return
		}
	}
}

func (p *rawPeer) frame(line []byte) {
	var f struct {
		ID     jsontext.Value `json:"id"`
		Method string         `json:"method"`
		Params jsontext.Value `json:"params"`
		Result jsontext.Value `json:"result"`
		Error  *rawError      `json:"error"`
	}
	if jsonx.Unmarshal(line, &f) != nil {
		return
	}
	if f.Method != "" {
		if len(f.ID) > 0 && string(f.ID) != "null" { // the agent's request
			p.answerAgent(f.ID, f.Method, f.Params)
		}
		return
	}
	if len(f.ID) == 0 {
		return
	}
	key := requestKey(f.ID)
	p.mu.Lock()
	ch := p.waits[key]
	delete(p.waits, key)
	p.mu.Unlock()
	if ch != nil {
		ch <- rawAnswer{Result: f.Result, Err: f.Error}
	}
}

// answerAgent answers a request of the agent's: a permission request with its
// first allowing option, as acptest.Client with Allow does; any other is
// refused, so nothing waits on this client.
func (p *rawPeer) answerAgent(id jsontext.Value, method string, params jsontext.Value) {
	if method == acp.ClientMethodSessionRequestPermission {
		var r acp.RequestPermissionRequest
		if jsonx.Unmarshal(params, &r) == nil {
			for _, o := range r.Options {
				if o.Kind == acp.PermissionOptionKindAllowOnce || o.Kind == acp.PermissionOptionKindAllowAlways {
					res, err := jsonx.Marshal(acp.RequestPermissionResponse{Outcome: acp.NewRequestPermissionOutcomeSelected(o.OptionId)})
					if err == nil {
						p.send(`{"jsonrpc":"2.0","id":` + string(id) + `,"result":` + string(res) + `}`)
						return
					}
				}
			}
		}
	}
	p.send(`{"jsonrpc":"2.0","id":` + string(id) + `,"error":{"code":-32601,"message":"not served by this test"}}`)
}

// waitingServed is waitingOnS2 over a rawPeer: the root's prompt sent as rid.
func (b *bgFixture) waitingServed(t *testing.T, row string, p *rawPeer, rid string) <-chan rawAnswer {
	t.Helper()
	b.minion("s2", holdTurns()...)
	done := p.prompt(rid, b.root.id, "go")
	select {
	case <-b.hold.entered:
	case a := <-done:
		t.Fatalf("[%s] the turn ended (%s, %+v) before s2's tool began", row, a.Result, a.Err)
	}
	for b.root.inbox.Waiting() == 0 {
		select {
		case a := <-done:
			t.Fatalf("[%s] the turn ended (%s, %+v) with a minion running, want it waiting", row, a.Result, a.Err)
		default:
		}
		runtime.Gosched()
		time.Sleep(50 * time.Microsecond)
	}
	return done
}

// rawNow is the raw answer once the bubble is durably blocked, or the test's
// failure with what.
func rawNow(t *testing.T, row string, done <-chan rawAnswer, what string) rawAnswer {
	t.Helper()
	synctest.Wait()
	select {
	case a := <-done:
		return a
	default:
		t.Fatalf("[%s] %s", row, what)
		return rawAnswer{}
	}
}

// turnIdle is the root's running turn's idle channel, closed as it releases.
func (b *bgFixture) turnIdle(t *testing.T, row string) chan struct{} {
	t.Helper()
	b.a.mu.Lock()
	defer b.a.mu.Unlock()
	if b.root.idle == nil {
		t.Fatalf("[%s] the root has no running turn", row)
	}
	return b.root.idle
}

// --- the legs ---

// stopSessionCancel: session/cancel of a root closes its turn's signal and
// every run's with CauseTurn; the turn drains and answers cancelled, and the
// run ends cancelled (T14, T4).
func stopSessionCancel(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		stops := &stopLog{}
		b := newBG(t, "T14", Options{treeHooks: stops.hooks()}, rootTurns()...)
		b.letTool(t)
		done := b.waitingOnS2(t, "T14")
		b.cancelRoot(t, "T14")
		r := answeredNow(t, "T14", done, "the root's turn still waits after session/cancel: its signal was not closed")
		if r.err != nil || r.resp.StopReason != acp.StopReasonCancelled {
			t.Errorf("[T14] the cancelled turn answered %q, %v; want cancelled", r.resp.StopReason, r.err)
		}
		onlyCause(t, "T14", stops, subagent.CauseTurn, "s1", "s2")
		b.endedWith(t, "T14", "s2", statusCancelled)
	})
}

// stopMinionCancel: session/cancel of a minion's id closes that run's signal
// alone with CauseUser: the root's turn and its sibling go on, and the turn
// ends once the sibling reports (T14). Its variant deaf_tool: a minion whose
// tool ignores its context, cancelled by the user, turns Stopping and wakes
// the root's T1 wait, which ends end_turn without it; its late report enters
// the next prompt (BR107, T13).
func stopMinionCancel(t *testing.T) {
	// The variant first: a failure of this leg's own bubble ends its function,
	// and the variant still runs.
	t.Run("deaf_tool", stopMinionCancelDeaf)
	synctest.Test(t, func(t *testing.T) {
		stops := &stopLog{}
		call := func(id string) [3]string {
			return [3]string{id, "minion", `{"description":"look","prompt":"the task"}`}
		}
		b := newBG(t, "T14", Options{treeHooks: stops.hooks()}, replyOf(call("c1"), call("c2")), llmtest.Text("started"),
			llmtest.Text("one in"), llmtest.Text("both in"), llmtest.Text("more"))
		b.letTool(t)
		b.minion("s2", holdTurns()...)
		// The sibling's id is the counter's next free one, after a title's may
		// have taken one (secondID): each candidate's model call is held.
		lets := map[string]func(){}
		for _, id := range []string{"s3", "s4", "s5"} {
			lets[id] = b.minion(id, llmtest.Text("sibling")).holdCall(1)
			t.Cleanup(lets[id])
		}
		done := b.promptAsync(t, "go")
		waitClosed(t, "T14", b.hold.entered, "s2's tool never began")
		spin(func() bool { return len(customs[minionSpawn](b.root.log.Entries(), customMinion)) == 2 })
		sib := ""
		for _, sp := range customs[minionSpawn](b.root.log.Entries(), customMinion) {
			if sp.Session != "s2" {
				sib = sp.Session
			}
		}
		if lets[sib] == nil {
			t.Fatalf("[T14] the sibling's id is %q, want one of s3 to s5", sib)
		}
		waitClosed(t, "T14", b.probeOf(sib).reached(1), "the sibling's model call never began")
		letS3 := lets[sib]
		b.waitsFor(t, "T14", done)
		if err := b.c.Client.Cancel(t.Context(), acp.CancelNotification{SessionId: "s2"}); err != nil {
			t.Fatalf("[T14] session/cancel of s2: %v", err)
		}
		synctest.Wait()
		if got := stops.all(); !slices.Equal(got, []stopRecord{{"s2", subagent.CauseUser, true}}) {
			t.Errorf("[T14] onStop recorded %+v, want s2's signal alone closed with CauseUser: the root's turn and s3 untouched", got)
		}
		if n, ok := b.root.runs.Lookup(sib); !ok || n.Stopping {
			t.Errorf("[T14] the sibling %s after s2's cancel: live %v, stopping %v; want it running", sib, ok, n.Stopping)
		}
		notAnswered(t, "T14", done, "the root's turn answered while the sibling still ran")
		b.endedWith(t, "T14", "s2", statusCancelled)
		letS3()
		r := answeredNow(t, "T14", done, "the root's turn never answered once s3 reported")
		if r.err != nil || r.resp.StopReason != acp.StopReasonEndTurn {
			t.Errorf("[T14] the root's turn answered %q, %v; want end_turn", r.resp.StopReason, r.err)
		}
	})
}

// stopMinionCancelDeaf is minion_cancel's variant deaf_tool (BR107).
func stopMinionCancelDeaf(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		stops := &stopLog{}
		b := newBG(t, "BR107", Options{treeHooks: stops.hooks()}, bgCall("c1"), llmtest.Text("started"), llmtest.Text("next turn"),
			llmtest.Text("more"))
		b.hold.deaf = true
		letTool := b.letTool(t)
		done := b.waitingOnS2(t, "BR107")
		if err := b.c.Client.Cancel(t.Context(), acp.CancelNotification{SessionId: "s2"}); err != nil {
			t.Fatalf("[BR107] session/cancel of s2: %v", err)
		}
		r := answeredNow(t, "T13,BR107", done, "the root's turn still waits on a Stopping run after its cancel")
		if r.err != nil || r.resp.StopReason != acp.StopReasonEndTurn {
			t.Errorf("[T13,BR107] the root's turn answered %q, %v; want end_turn", r.resp.StopReason, r.err)
		}
		if n, ok := b.root.runs.Lookup("s2"); !ok || !n.Stopping {
			t.Errorf("[T13,BR107] s2 when the turn answered: live %v, stopping %v; want it Stopping, its deaf tool held", ok, n.Stopping)
		}
		if got := stops.all(); !slices.Equal(got, []stopRecord{{"s2", subagent.CauseUser, true}}) {
			t.Errorf("[T14,BR107] onStop recorded %+v, want s2's signal alone closed with CauseUser", got)
		}
		letTool()
		b.endedWith(t, "BR107", "s2", statusCancelled)
		if _, err := prompt(t, b.c, b.root.id, "next"); err != nil {
			t.Fatalf("[BR107] the next prompt: %v", err)
		}
		if got := reportsIn(b.request(t, "BR107", "s1", 3)); len(got) != 1 || !strings.Contains(got[0], "s2") {
			t.Errorf("[T13,T9,BR107] the next prompt's request holds the report(s) %q, want s2's late report", got)
		}
	})
}

// stopLateCancel: a session/cancel handled while the prompt is held at
// beforeClaim, before its claim: Agent.Cancel stops every run of the root
// with CauseTurn though no turn is claimed, and once let go the prompt
// answers cancelled with no wait left (T14's late cancel).
func stopLateCancel(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		stops := &stopLog{}
		b := newBG(t, "T14", Options{treeHooks: stops.hooks()}, llmtest.Text("never"))
		b.letTool(t)
		hold := newHoldAt()
		t.Cleanup(hold.release)
		b.a.beforeClaim = func(acp.SessionId) { hold.at() }
		run := b.startHeldRun(t, "T14")
		done := b.promptAsync(t, "go")
		waitClosed(t, "T14", hold.entered, "the prompt never reached its claim")
		b.cancelRoot(t, "T14")
		synctest.Wait()
		if got := causes(stops, "s2"); !slices.Equal(got, []subagent.Cause{subagent.CauseTurn}) {
			t.Errorf("[T14] a session/cancel with no turn claimed recorded %v for s2 at onStop, want its signal closed with CauseTurn: the run was left going", got)
		}
		waitClosed(t, "T14", run.Done(), "s2 never ended after the late cancel")
		hold.release()
		r := answeredNow(t, "T14", done, "the prompt cancelled before its claim never answered")
		if r.err != nil || r.resp.StopReason != acp.StopReasonCancelled {
			t.Errorf("[T14] the late-cancelled prompt answered %q, %v; want cancelled", r.resp.StopReason, r.err)
		}
		b.endedWith(t, "T14", "s2", statusCancelled)
		for _, s := range stops.all() {
			if s.cause != subagent.CauseTurn {
				t.Errorf("[T14] onStop recorded %+v, want only CauseTurn: %+v", s, stops.all())
			}
		}
	})
}

// stopLateCancelBeforeClaim: a background run left from an earlier turn (its
// tool ignores its context, and the user's cancel of it let that turn end,
// BR107, so it is Stopping); hook beforeClaim holds a prompt until its
// session/cancel is handled and Agent.Cancel has returned; once let go,
// onStop records CauseTurn on the new turn's signal, the prompt answers
// cancelled, and no wait is left (BR103).
func stopLateCancelBeforeClaim(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		stops := &stopLog{}
		b := newBG(t, "BR103", Options{treeHooks: stops.hooks()}, bgCall("c1"), llmtest.Text("started"), llmtest.Text("never"))
		b.hold.deaf = true
		b.letTool(t)
		hold := newHoldAt()
		t.Cleanup(hold.release)
		var armed atomic.Bool
		b.a.beforeClaim = func(acp.SessionId) {
			if armed.Load() {
				hold.at()
			}
		}
		first := b.waitingOnS2(t, "BR103")
		if err := b.c.Client.Cancel(t.Context(), acp.CancelNotification{SessionId: "s2"}); err != nil {
			t.Fatalf("[BR103] session/cancel of s2: %v", err)
		}
		if r := answeredNow(t, "BR103", first, "the earlier turn never ended after its minion's cancel"); r.resp.StopReason != acp.StopReasonEndTurn {
			t.Fatalf("[BR103] the earlier turn answered %q, %v; want end_turn, s2 left Stopping", r.resp.StopReason, r.err)
		}
		armed.Store(true)
		done := b.promptAsync(t, "go")
		waitClosed(t, "BR103", hold.entered, "the prompt never reached its claim")
		b.cancelRoot(t, "BR103")
		synctest.Wait() // Agent.Cancel has returned: nothing in the bubble can move
		before := len(causes(stops, "s1"))
		hold.release()
		r := answeredNow(t, "T14,BR103", done, "the prompt cancelled before its claim never answered")
		if r.err != nil || r.resp.StopReason != acp.StopReasonCancelled {
			t.Errorf("[T14,BR103] the prompt answered %q, %v; want cancelled", r.resp.StopReason, r.err)
		}
		if got := causes(stops, "s1")[before:]; !slices.Equal(got, []subagent.Cause{subagent.CauseTurn}) {
			t.Errorf("[T14,BR103] onStop recorded %v for the new turn's signal after the claim, want CauseTurn once", got)
		}
	})
}

// stopCancelRequest: the client's $/cancel_request naming the prompt's id,
// while the turn waits, stops it as session/cancel does: CauseTurn on the
// turn and every run, through Serve's observer (T14, MR14's path 5).
func stopCancelRequest(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		stops := &stopLog{}
		b, p := newServedBG(t, "T14", Options{treeHooks: stops.hooks()}, servedConfig{}, rootTurns()...)
		b.letTool(t)
		done := b.waitingServed(t, "T14", p, "5")
		p.cancelRequest("5")
		a := rawNow(t, "T14", done, "the root's turn still waits after $/cancel_request: the observer did not stop it")
		if got := a.stopReason(t); a.Err != nil || got != acp.StopReasonCancelled {
			t.Errorf("[T14] the turn answered %q, %+v; want cancelled", got, a.Err)
		}
		onlyCause(t, "T14", stops, subagent.CauseTurn, "s1", "s2")
		b.endedWith(t, "T14", "s2", statusCancelled)
	})
}

// stopCancelRequestBeforeClaim: hook beforeClaim holds the prompt while its
// $/cancel_request is handled and the observer has run, finding no turn; the
// claim reads its context's cause and closes the new turn's signal, which
// stops the run left going (T14, BR103).
func stopCancelRequestBeforeClaim(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		stops := &stopLog{}
		hold := newHoldAt()
		b, p := newServedBG(t, "T14", Options{treeHooks: stops.hooks()},
			servedConfig{hooks: func(a *Agent) { a.beforeClaim = func(acp.SessionId) { hold.at() } }}, llmtest.Text("never"))
		t.Cleanup(hold.release)
		b.letTool(t)
		b.startHeldRun(t, "T14")
		done := p.prompt("6", b.root.id, "go")
		waitClosed(t, "T14", hold.entered, "the prompt never reached its claim")
		p.cancelRequest("6")
		synctest.Wait()
		if got := stops.all(); len(got) != 0 {
			t.Errorf("[T14] onStop recorded %+v before the claim, want none: the observer finds no turn", got)
		}
		hold.release()
		a := rawNow(t, "T14", done, "the prompt whose $/cancel_request came before its claim never answered: its signal was left open")
		if a.Err == nil && a.stopReason(t) != acp.StopReasonCancelled {
			t.Errorf("[T14] the prompt answered %q, want cancelled", a.stopReason(t))
		}
		onlyCause(t, "T14", stops, subagent.CauseTurn, "s1", "s2")
		b.endedWith(t, "T14", "s2", statusCancelled)
	})
}

// stopSessionClose: session/close while the turn waits; the close held at
// beforeClose until the turn, its context ended by the SDK, waits on its
// signal; once let go, Shutdown closes the turn's signal and the run's with
// CauseClose, the turn returns, and the run ends interrupted (T14, T4).
func stopSessionClose(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		setCloseWait(t, time.Hour)
		stops := &stopLog{}
		b := newBG(t, "T14", Options{treeHooks: stops.hooks()}, rootTurns()...)
		b.letTool(t)
		hold := newHoldAt()
		t.Cleanup(hold.release)
		b.a.beforeClose = func(acp.SessionId) { hold.at() }
		done := b.waitingOnS2(t, "T14")
		closed := b.closeAsync(t)
		waitClosed(t, "T14", hold.entered, "the close never reached closeSessionOn")
		notAnswered(t, "T14", done, "the turn answered on its context's end alone, before the close stopped it")
		if got := stops.all(); len(got) != 0 {
			t.Errorf("[T14,MR1] onStop recorded %+v while the close was held, want none", got)
		}
		hold.release()
		r := answeredNow(t, "T14", done, "the root's turn still waits after session/close: its signal was not closed")
		if r.err == nil && r.resp.StopReason != acp.StopReasonCancelled {
			t.Errorf("[T14] the closed turn answered %q, want cancelled", r.resp.StopReason)
		}
		if err := <-closed; err != nil {
			t.Fatalf("[T14] the close: %v", err)
		}
		onlyCause(t, "T14", stops, subagent.CauseClose, "s1", "s2")
		b.endedWith(t, "T14", "s2", statusInterrupted)
	})
}

// stopAgentClose: Agent.Close, with no Serve, while the turn waits: every
// tree shut with CauseExit, the turn's signal and the run's included; the
// run ends interrupted and the waiting turn returns (T14, T4).
func stopAgentClose(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		stops := &stopLog{}
		b := newBG(t, "T14", Options{treeHooks: stops.hooks()}, rootTurns()...)
		b.letTool(t)
		done := b.waitingOnS2(t, "T14")
		closed := make(chan error, 1)
		go func() { closed <- b.a.Close() }()
		answeredNow(t, "T14", done, "the root's turn still waits after Agent.Close")
		if err := <-closed; err != nil {
			t.Fatalf("[T14] Agent.Close: %v", err)
		}
		onlyCause(t, "T14", stops, subagent.CauseExit, "s1", "s2")
		b.endedWith(t, "T14", "s2", statusInterrupted)
	})
}

// stopInputEnd: the input ends while the turn waits; the watcher is held at
// watcherWoke, so only the input wrapper's endConnection can stop the tree:
// the turn returns before the SDK ends its context, the fake clock less than
// 5 s past the input's end, with CauseExit on its signal and the run's (T14,
// BR109).
func stopInputEnd(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		stops := &stopLog{}
		watcher := newHoldAt()
		b, p := newServedBG(t, "T14", Options{treeHooks: stops.hooks()},
			servedConfig{hooks: func(a *Agent) { a.watcherWoke = watcher.at }}, rootTurns()...)
		t.Cleanup(watcher.release)
		b.letTool(t)
		done := b.waitingServed(t, "T14", p, "5")
		idle := b.turnIdle(t, "T14")
		ended := time.Now()
		p.w.Close() //nolint:errcheck,gosec // the input's end
		synctest.Wait()
		if !chanClosed(idle) {
			t.Fatalf("[T14] the turn had not returned while the watcher was held at watcherWoke")
		}
		if since := time.Since(ended); since >= 5*time.Second {
			t.Errorf("[T14] the turn returned %v after the input's end, want before the SDK's 5 s", since)
		}
		select {
		case <-done:
		default:
		}
		onlyCause(t, "T14", stops, subagent.CauseExit, "s1", "s2")
		watcher.release()
	})
}

// stopServeContextEnds: Serve's context ends, its input never does; the
// watcher wakes on it and stops the tree with CauseExit before ServeAgent's
// 5 s bound (T14).
func stopServeContextEnds(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		stops := &stopLog{}
		ctx, cancel := context.WithCancel(context.WithoutCancel(t.Context()))
		defer cancel()
		b, p := newServedBG(t, "T14", Options{treeHooks: stops.hooks()}, servedConfig{ctx: ctx}, rootTurns()...)
		b.letTool(t)
		b.waitingServed(t, "T14", p, "5")
		idle := b.turnIdle(t, "T14")
		ended := time.Now()
		cancel()
		synctest.Wait()
		if !chanClosed(idle) {
			t.Fatalf("[T14] the turn still waits after Serve's context ended: it holds until ServeAgent's bound")
		}
		if since := time.Since(ended); since >= 5*time.Second {
			t.Errorf("[T14] the turn returned %v after Serve's context ended, want before ServeAgent's 5 s", since)
		}
		onlyCause(t, "T14", stops, subagent.CauseExit, "s1", "s2")
	})
}

// stopConnectionClosed: the agent side's connection closed locally, its
// input one whose Close does not end its Read, so only the watcher, woken on
// the connection's Done, can stop the tree: the turn returns at once, with
// CauseExit (T14, BR109).
func stopConnectionClosed(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		stops := &stopLog{}
		b, p := newServedBG(t, "T14", Options{treeHooks: stops.hooks()}, servedConfig{noCloser: true}, rootTurns()...)
		b.letTool(t)
		b.waitingServed(t, "T14", p, "5")
		idle := b.turnIdle(t, "T14")
		b.a.mu.Lock()
		conn := b.a.outerConn
		b.a.mu.Unlock()
		conn.Connection().Close() //nolint:errcheck,gosec // the local close
		synctest.Wait()
		if !chanClosed(idle) {
			t.Fatalf("[T14] the turn still waits after the connection's local close")
		}
		onlyCause(t, "T14", stops, subagent.CauseExit, "s1", "s2")
	})
}

// stopCompactionCancel: a root with a background minion; _gobble/compact
// held in its summary request; session/cancel follows the late-cancel rule:
// onStop records CauseTurn on the compaction's turn signal and the minion's,
// the compaction answers "Compaction cancelled", and the minion ends
// cancelled (BR106).
func stopCompactionCancel(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		stops := &stopLog{}
		b := newBG(t, "BR106", Options{treeHooks: stops.hooks(), Settings: func(string) SessionSettings {
			return SessionSettings{Subagents: SubagentSettings{Enabled: true}, Compaction: compaction.Settings{KeepRecentTokens: 50}}
		}}, full("r1", 10), full("r2", 10), llmtest.Text("SUMMARY"))
		b.letTool(t)
		for _, text := range []string{p1, p2} {
			if _, err := prompt(t, b.c, b.root.id, text); err != nil {
				t.Fatalf("[BR106] prompt: %v", err)
			}
		}
		b.rootModel().holdCall(3) // the summary request, held until its context ends
		b.startHeldRun(t, "BR106")
		compacted := make(chan error, 1)
		go func() {
			_, err := b.c.Client.CallExtension(context.WithoutCancel(t.Context()), "_gobble/compact", map[string]any{"sessionId": string(b.root.id)})
			compacted <- err
		}()
		waitClosed(t, "BR106", b.rootModel().reached(3), "the compaction's summary request never began")
		b.cancelRoot(t, "BR106")
		synctest.Wait()
		var err error
		select {
		case err = <-compacted:
		default:
			t.Fatal("[BR106] the compaction never answered its cancel")
		}
		if err == nil || !strings.Contains(fmt.Sprint(err), "Compaction cancelled") {
			t.Errorf("[BR106] the compaction answered %v, want Compaction cancelled", err)
		}
		if got := causes(stops, "s2"); !slices.Contains(got, subagent.CauseTurn) {
			t.Errorf("[T14,BR106] onStop recorded no CauseTurn on the minion during the compaction's cancel: %+v", stops.all())
		}
		if got := causes(stops, "s1"); !slices.Contains(got, subagent.CauseTurn) {
			t.Errorf("[T14,BR106] onStop recorded no CauseTurn on the compaction's turn signal: %+v", stops.all())
		}
		b.endedWith(t, "BR106", "s2", statusCancelled)
	})
}

// stopRefusedPromptThenCancel: while the turn waits, a second session/prompt
// on the session is refused "a prompt is already running"; then
// session/cancel closes the first turn's signal with CauseTurn, and the turn
// drains and answers cancelled (T14, MR15).
func stopRefusedPromptThenCancel(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		stops := &stopLog{}
		b, p := newServedBG(t, "T14", Options{treeHooks: stops.hooks()}, servedConfig{}, rootTurns()...)
		b.letTool(t)
		done := b.waitingServed(t, "T14", p, "5")
		second := rawNow(t, "T14", p.prompt("6", b.root.id, "again"), "the second prompt was not answered")
		if second.Err == nil || second.Err.Code != -32600 || !strings.Contains(string(second.Err.Data), "a prompt is already running") {
			t.Fatalf("[T14,MR15] the second prompt answered %s, %+v; want -32600 a prompt is already running", second.Result, second.Err)
		}
		p.cancel(b.root.id)
		a := rawNow(t, "T14,MR15", done, "the first turn still waits after session/cancel: its signal was lost to the refused prompt")
		if got := a.stopReason(t); a.Err != nil || got != acp.StopReasonCancelled {
			t.Errorf("[T14,MR15] the first turn answered %q, %+v; want cancelled", got, a.Err)
		}
		onlyCause(t, "T14,MR15", stops, subagent.CauseTurn, "s1", "s2")
	})
}

// stopSecondPromptRefused: the same refusal, then the minion's tool let go:
// the first turn takes the report and answers end_turn, not cancelled, and
// onStop records no stop (T14, MR15).
func stopSecondPromptRefused(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		stops := &stopLog{}
		b, p := newServedBG(t, "T14", Options{treeHooks: stops.hooks()}, servedConfig{}, rootTurns()...)
		letTool := b.letTool(t)
		done := b.waitingServed(t, "T14", p, "5")
		second := rawNow(t, "T14", p.prompt("6", b.root.id, "again"), "the second prompt was not answered")
		if second.Err == nil || second.Err.Code != -32600 || !strings.Contains(string(second.Err.Data), "a prompt is already running") {
			t.Errorf("[T14,MR15] the second prompt answered %s, %+v; want -32600 a prompt is already running", second.Result, second.Err)
		}
		letTool()
		synctest.Wait()
		if got := stops.all(); len(got) != 0 {
			t.Errorf("[T14,MR15] onStop recorded %+v, want no stop", got)
		}
		// The leg's last step (PLAN P5c, pass 3b, re-run): the root's
		// session/cancel. The first turn, which answered end_turn once its
		// minion reported, is no longer running, so the cancel finds no turn;
		// a turn the second prompt superseded still waits on its open signal
		// (MR1), and the cancel makes it answer cancelled.
		p.cancel(b.root.id)
		a := rawNow(t, "T14,MR15", done, "the first turn never answered once its minion reported")
		if got := a.stopReason(t); a.Err != nil || got != acp.StopReasonEndTurn {
			t.Errorf("[T14,MR15] the first turn answered %q, %+v; want end_turn: the second prompt must not cancel it", got, a.Err)
		}
	})
}

// stopCancelBetweenClaimAndBegin: hook afterClaim, between claimTurn's claim
// and Tree.BeginTurn, holds the prompt while session/cancel is handled; once
// let go, onStop records CauseTurn on the signal BeginTurn made, and the turn
// answers cancelled (T14, MR15).
func stopCancelBetweenClaimAndBegin(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		stops := &stopLog{}
		hold := newHoldAt()
		b, p := newServedBG(t, "T14", Options{treeHooks: stops.hooks()},
			servedConfig{hooks: func(a *Agent) { a.afterClaim = func(acp.SessionId) { hold.at() } }}, llmtest.Text("never"))
		t.Cleanup(hold.release)
		done := p.prompt("5", b.root.id, "go")
		waitClosed(t, "T14", hold.entered, "the prompt never reached afterClaim")
		p.cancel(b.root.id)
		synctest.Wait()
		hold.release()
		a := rawNow(t, "T14,MR15", done, "the prompt never answered")
		if got := a.stopReason(t); a.Err != nil || got != acp.StopReasonCancelled {
			t.Errorf("[T14,MR15] the prompt answered %q, %+v; want cancelled", got, a.Err)
		}
		if got := causes(stops, "s1"); !slices.Equal(got, []subagent.Cause{subagent.CauseTurn}) {
			t.Errorf("[T14,MR15] onStop recorded %v for the root, want the new turn's signal closed with CauseTurn once", got)
		}
	})
}

// stopCancelRequestAfterTurn: a turn ends while its background minion runs
// on (the user cancelled the minion, whose tool ignores its context, so it
// is Stopping, BR107); the client then sends $/cancel_request naming that
// prompt's id: onStop records no stop and the minion goes on to its own end
// (T14, MR15, BR109).
func stopCancelRequestAfterTurn(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		stops := &stopLog{}
		b, p := newServedBG(t, "T14", Options{treeHooks: stops.hooks()}, servedConfig{}, rootTurns()...)
		b.hold.deaf = true
		letTool := b.letTool(t)
		done := b.waitingServed(t, "T14", p, "5")
		p.cancel("s2")
		a := rawNow(t, "T14", done, "the turn never ended after its minion's cancel")
		if got := a.stopReason(t); a.Err != nil || got != acp.StopReasonEndTurn {
			t.Fatalf("[T14] the turn answered %q, %+v; want end_turn, its minion Stopping", got, a.Err)
		}
		before := len(stops.all())
		p.cancelRequest("5")
		synctest.Wait()
		if got := stops.all()[before:]; len(got) != 0 {
			t.Errorf("[T14,MR15] a $/cancel_request after the turn's release recorded CauseTurn at onStop, want no stop: %+v", got)
		}
		if n, ok := b.root.runs.Lookup("s2"); !ok || !n.Stopping {
			t.Errorf("[T14] s2 after the late $/cancel_request: live %v, stopping %v; want it still going", ok, n.Stopping)
		}
		letTool()
		b.endedWith(t, "T14", "s2", statusCancelled)
	})
}

// stopCancelRequestRespelled: the prompt is sent with id rid, and the
// $/cancel_request names cancelID, the same id spelled differently: the SDK
// cancels the prompt and the turn's signal closes with CauseTurn (T14,
// MR15).
func stopCancelRequestRespelled(t *testing.T, rid, cancelID string) {
	synctest.Test(t, func(t *testing.T) {
		stops := &stopLog{}
		b, p := newServedBG(t, "T14", Options{treeHooks: stops.hooks()}, servedConfig{}, rootTurns()...)
		b.letTool(t)
		done := b.waitingServed(t, "T14", p, rid)
		p.cancelRequest(cancelID)
		a := rawNow(t, "T14,MR15", done, "the turn stays blocked after a $/cancel_request that spells its id differently")
		if got := a.stopReason(t); a.Err != nil || got != acp.StopReasonCancelled {
			t.Errorf("[T14,MR15] the turn answered %q, %+v; want cancelled", got, a.Err)
		}
		onlyCause(t, "T14,MR15", stops, subagent.CauseTurn, "s1", "s2")
	})
}

// stopServeJoinsWatcher: the input ends and Serve's context never does; hook
// watcherWoke holds the watcher once it wakes; while it holds,
// beforeAgentClose has not fired and Serve has not returned; once let go,
// both happen, in that order (T14, MR15).
func stopServeJoinsWatcher(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		watcher := newHoldAt()
		var (
			mu    sync.Mutex
			order []string
		)
		note := func(s string) { mu.Lock(); order = append(order, s); mu.Unlock() }
		_, p := newServedBG(t, "T14", Options{}, servedConfig{noRoot: true, hooks: func(a *Agent) {
			a.watcherWoke = watcher.at
			a.beforeAgentClose = func() { note("beforeAgentClose") }
		}})
		t.Cleanup(watcher.release)
		p.w.Close() //nolint:errcheck,gosec // the input's end
		waitClosed(t, "T14", watcher.entered, "the watcher never woke at the input's end")
		synctest.Wait()
		mu.Lock()
		early := slices.Clone(order)
		mu.Unlock()
		if len(early) != 0 {
			t.Errorf("[T14,MR15] %v while the watcher was held at watcherWoke, want Agent.Close not entered", early)
		}
		select {
		case err := <-p.served:
			t.Errorf("[T14,MR15] Serve returned (%v) while the watcher was held", err)
			p.served <- err
		default:
		}
		watcher.release()
		synctest.Wait()
		select {
		case err := <-p.served:
			p.served <- err
			note("served")
		default:
			t.Fatal("[T14,MR15] Serve never returned once the watcher was let go")
		}
		mu.Lock()
		defer mu.Unlock()
		if !slices.Equal(order, []string{"beforeAgentClose", "served"}) {
			t.Errorf("[T14,MR15] %v once the watcher was let go, want beforeAgentClose, then Serve's return", order)
		}
	})
}

// stopRootOpenedAfterInputEnd: hook beforePublish holds a session/new at
// newSessionOn's publish while the test calls Agent.endConnection, as the
// input wrapper does, the pipe left open; once let go, the root is published
// on an ended connection and shut down at once. A prompt sent on it after
// the release begins its turn signal on the closing tree, closed there with
// CauseExit, and its minion call is refused with A7's text (T14, MR15, as
// pass 3a's stop's ruling restates it).
func stopRootOpenedAfterInputEnd(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		hold := newHoldAt()
		b, p := newServedBG(t, "T14", Options{}, servedConfig{noRoot: true, hooks: func(a *Agent) {
			a.beforePublish = func(acp.SessionId) { hold.at() }
		}}, bgCall("c1"), llmtest.Text("refused"))
		t.Cleanup(hold.release)
		ns, err := jsonx.Marshal(acp.NewSessionRequest{Cwd: t.TempDir(), McpServers: []acp.McpServer{}})
		if err != nil {
			t.Fatal(err)
		}
		created := p.call(p.id(), acp.AgentMethodSessionNew, string(ns))
		waitClosed(t, "T14", hold.entered, "session/new never reached its publish")
		b.a.endConnection()
		hold.release()
		a := rawNow(t, "T14", created, "session/new never answered once its publish was let go")
		var resp acp.NewSessionResponse
		if a.Err != nil || jsonx.Unmarshal(a.Result, &resp) != nil {
			t.Fatalf("[T14] session/new answered %s, %+v; want the new root", a.Result, a.Err)
		}
		b.root = b.session(resp.SessionId)
		var sig atomic.Pointer[subagent.StopSignal]
		b.rootModel().onCall(1, func() { sig.Store(b.a.turnSignal(b.root)) })
		rawNow(t, "T14", p.prompt(p.id(), resp.SessionId, "go"), "the prompt on the root opened after the input's end never answered")
		s := sig.Load()
		if s == nil {
			t.Fatal("[T14,MR15] the prompt's turn had no signal at its model call")
		}
		if !chanClosed(s.Stopped()) || s.Cause() != subagent.CauseExit {
			t.Errorf("[T14,MR15] the new turn's signal: closed %v, cause %v; want closed with CauseExit on the closing tree", chanClosed(s.Stopped()), s.Cause())
		}
		var results []string
		for _, m := range b.request(t, "T14", string(resp.SessionId), 2).Messages {
			for _, c := range m.Content {
				if c.Type == llm.ContentToolResult {
					results = append(results, c.Text)
				}
			}
		}
		if len(results) != 1 || !strings.Contains(results[0], string(errSealedParent)) {
			t.Errorf("[T14,MR15,A7] the minion call's result(s) %q, want one refused with A7's text %q", results, errSealedParent)
		}
	})
}
