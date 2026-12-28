package acpserver

import (
	"context"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"iter"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	acp "github.com/maccavelli/acp-go-sdk2"

	"github.com/maccavelli/gobble-cli/acpclient/acptest"

	"github.com/maccavelli/gobble-cli/internal/testwait"
	"github.com/maccavelli/gobble-cli/llm"
	"github.com/maccavelli/gobble-cli/llm/llmtest"
	"github.com/maccavelli/gobble-cli/llm/provider"
	"github.com/maccavelli/gobble-cli/session"
	"github.com/maccavelli/gobble-cli/subagent"
	"github.com/maccavelli/gobble-cli/tool"
)

// P6a's tests (0076-MADR Amendment 40): background minions, their reports,
// the turn's wait and hold, cancel, and the entries that outlive a process.
// Every wait here is on an event: a channel, or a state read until it holds
// (spin); no test decides pass or fail by a deadline of its own, and a test
// that hangs is the go test timeout's to name.

// probe is a model that records its requests as a Script does, tells a test
// when each call begins, and can hold a call: until released, or, for a deaf
// one, past its context's end. Calls are numbered from 1.
type probe struct {
	*llmtest.Script
	mu    sync.Mutex
	n     int
	hit   map[int]chan struct{} // closed as call n begins
	hold  map[int]chan struct{} // call n waits for this to close
	deaf  map[int]bool          // call n does not stop for its context
	ended map[int]chan struct{} // closed when call n's context ended it
	// before is what runs as call n begins.
	before map[int]func()
}

func newProbe(turns ...llmtest.Turn) *probe {
	return &probe{Script: llmtest.NewScript(turns...), hit: map[int]chan struct{}{}, hold: map[int]chan struct{}{}, deaf: map[int]bool{},
		ended: map[int]chan struct{}{}}
}

// chanOf is m[n], made when there is none. p.mu is held.
func chanOf(m map[int]chan struct{}, n int) chan struct{} {
	if m[n] == nil {
		m[n] = make(chan struct{})
	}
	return m[n]
}

// reached is closed once call n has begun.
func (p *probe) reached(n int) <-chan struct{} {
	p.mu.Lock()
	defer p.mu.Unlock()
	return chanOf(p.hit, n)
}

// cancelled is closed once call n was ended by its context.
func (p *probe) cancelled(n int) <-chan struct{} {
	p.mu.Lock()
	defer p.mu.Unlock()
	return chanOf(p.ended, n)
}

// holdCall makes call n wait until the returned release is called, or its
// context ends. Call it before call n begins.
func (p *probe) holdCall(n int) (release func()) {
	p.mu.Lock()
	ch := chanOf(p.hold, n)
	p.mu.Unlock()
	var once sync.Once
	return func() { once.Do(func() { close(ch) }) }
}

// holdDeaf is holdCall for a call that ignores its context: only release
// ends the wait.
func (p *probe) holdDeaf(n int) (release func()) {
	p.mu.Lock()
	p.deaf[n] = true
	p.mu.Unlock()
	return p.holdCall(n)
}

// onCall makes fn run as call n begins, before the call is held or answered,
// on the goroutine that made it.
func (p *probe) onCall(n int, fn func()) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.before == nil {
		p.before = map[int]func(){}
	}
	p.before[n] = fn
}

func (p *probe) Stream(ctx context.Context, req *llm.Request) iter.Seq2[llm.Event, error] {
	p.mu.Lock()
	p.n++
	n := p.n
	hit, held, deaf, ended, before := chanOf(p.hit, n), p.hold[n], p.deaf[n], chanOf(p.ended, n), p.before[n]
	p.mu.Unlock()
	inner := p.Script.Stream(ctx, req) // records the request
	close(hit)
	if before != nil {
		before()
	}
	var endOnce sync.Once
	markEnded := func() { endOnce.Do(func() { close(ended) }) }
	return func(yield func(llm.Event, error) bool) {
		if held != nil {
			if deaf {
				<-held
			} else {
				select {
				case <-held:
				case <-ctx.Done():
					markEnded()
					yield(nil, ctx.Err())
					return
				}
			}
		}
		for ev, err := range inner {
			if err != nil && ctx.Err() != nil {
				markEnded()
			}
			if !yield(ev, err) {
				return
			}
		}
	}
}

// spin yields until cond holds. It decides nothing by time: a condition that
// never holds is the test's hang, named by go test's own timeout.
func spin(cond func() bool) {
	for !cond() {
		runtime.Gosched()
		time.Sleep(50 * time.Microsecond)
	}
}

// setCloseWait changes closeWait for the test, its restore registered before
// the change (R403).
func setCloseWait(t *testing.T, d time.Duration) {
	t.Helper()
	old := closeWait
	t.Cleanup(func() { closeWait = old })
	closeWait = d
}

// holdTool is a read-only tool that waits until release closes, or its
// context ends; entered closes as it starts.
type holdTool struct {
	entered, release chan struct{}
	once             sync.Once
	// deaf makes the tool ignore its context: only release ends it, as a tool
	// that does not stop at a cancel does (R464).
	deaf bool
}

func newHoldTool() *holdTool {
	return &holdTool{entered: make(chan struct{}), release: make(chan struct{})}
}

func (*holdTool) Spec() tool.Spec {
	return tool.Spec{Name: "hold", InputSchema: jsontext.Value(`{"type":"object"}`), Annotations: tool.Annotations{ReadOnlyHint: true}}
}

func (h *holdTool) Run(ctx context.Context, _ tool.Call, _ tool.Env) (tool.Result, error) {
	h.once.Do(func() { close(h.entered) })
	if h.deaf {
		<-h.release
		return tool.TextResult("held"), nil
	}
	select {
	case <-h.release:
		return tool.TextResult("held"), nil
	case <-ctx.Done():
		return tool.Result{}, ctx.Err()
	}
}

// bgFixture is a minionRoot whose every session's model is a probe.
type bgFixture struct {
	*minionFixture
	mu     sync.Mutex
	probes map[string]*probe
	hold   *holdTool
	// fallback are the turns of a session no probe was set for; none is one
	// "done".
	fallback []llmtest.Turn
}

// newBG is a root whose model turns are root, with the hold tool, on a run
// of limits.MaxConcurrent minions at a time (3 when zero).
func newBG(t *testing.T, row string, opts Options, root ...llmtest.Turn) *bgFixture {
	t.Helper()
	return newBGWith(t, row, opts, nil, root...)
}

// wrapAsk serves the outer connection through ask.
func wrapAsk(ask *askClient) func(*acptest.Client) acp.Client {
	return func(c *acptest.Client) acp.Client { ask.Client = c; return ask }
}

// newBGAsk is newBG whose outer client is served through ask.
func newBGAsk(t *testing.T, row string, opts Options, ask *askClient, root ...llmtest.Turn) *bgFixture {
	t.Helper()
	return newBGWith(t, row, opts, wrapAsk(ask), root...)
}

// newBGWith is newBG whose outer connection serves wrap's client, when set.
func newBGWith(t *testing.T, row string, opts Options, wrap func(*acptest.Client) acp.Client, root ...llmtest.Turn) *bgFixture {
	t.Helper()
	b := &bgFixture{probes: map[string]*probe{}, hold: newHoldTool()}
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
	if opts.Settings == nil { // subagents.enabled set, not taken from R325's defaults
		opts.Settings = func(string) SessionSettings { return SessionSettings{Subagents: SubagentSettings{Enabled: true}} }
	}
	f := startMinionsWith(t, row, opts, acp.ClientCapabilities{}, acp.NewSessionRequest{}, wrap)
	b.minionFixture = f
	b.probes[string(b.root.id)] = newProbe(root...)
	return b
}

// tool0 is a call of the minion tool with id, and progress0 a one-line
// progress, for a test that sends progress itself.
func tool0(id string) tool.Call { return tool.Call{ID: id, Name: "minion"} }

func progress0(line string) tool.Progress { return tool.Progress{Lines: []string{line}} }

// probeOf is session sid's model, a one-reply "done" when the test set none.
func (b *bgFixture) probeOf(sid string) *probe {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.probes[sid] == nil {
		turns := b.fallback
		if turns == nil {
			turns = []llmtest.Turn{llmtest.Text("done")}
		}
		b.probes[sid] = newProbe(turns...)
	}
	return b.probes[sid]
}

// minion sets the turns of minion sid's model, before it starts.
func (b *bgFixture) minion(sid string, turns ...llmtest.Turn) *probe {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.probes[sid] = newProbe(turns...)
	return b.probes[sid]
}

func (b *bgFixture) rootModel() *probe { return b.probeOf(string(b.root.id)) }

// bgCall is a reply that calls the minion tool in the background.
func bgCall(id string) llmtest.Turn {
	return llmtest.ToolCall(id, "minion", `{"description":"look","prompt":"the task"}`)
}

// replyOf is one reply of several calls, each "<id>", "<name>", "<args>".
func replyOf(calls ...[3]string) llmtest.Turn {
	var evs []llm.Event
	for _, c := range calls {
		evs = append(evs, llm.ToolCallDone{ID: c[0], Name: c[1], Args: c[2]})
	}
	return llmtest.Turn{Events: append(evs, llm.Done{StopReason: llm.StopToolUse})}
}

// promptRes is a prompt's answer.
type promptRes struct {
	resp acp.PromptResponse
	err  error
}

// promptAsync sends the root a prompt, answered on the returned channel.
func (b *bgFixture) promptAsync(t *testing.T, text string) <-chan promptRes {
	t.Helper()
	out := make(chan promptRes, 1)
	go func() {
		resp, err := prompt(t, b.c, b.root.id, text)
		out <- promptRes{resp, err}
	}()
	return out
}

// waitsFor spins until the root's turn waits for its minions or holds its
// response, failing the test, tagged row, if the prompt is answered first.
func (b *bgFixture) waitsFor(t *testing.T, row string, done <-chan promptRes) {
	t.Helper()
	for b.root.inbox.Waiting() == 0 {
		select {
		case r := <-done:
			t.Fatalf("[%s] the turn ended (%v, %v) with a minion running, want it waiting", row, r.resp.StopReason, r.err)
		default:
		}
		runtime.Gosched()
		time.Sleep(50 * time.Microsecond)
	}
}

// answered is the prompt's answer, after the test's own steps are over.
func answered(t *testing.T, row string, done <-chan promptRes) promptRes {
	t.Helper()
	r := <-done
	if r.err != nil {
		t.Fatalf("[%s] the root's prompt: %v", row, r.err)
	}
	return r
}

// request is session sid's model call n's request, from 1; it fails the test,
// tagged row, when the model made fewer.
func (b *bgFixture) request(t *testing.T, row, sid string, n int) *llm.Request {
	t.Helper()
	reqs := b.probeOf(sid).Requests()
	if len(reqs) < n {
		t.Fatalf("[%s] %s made %d request(s), want at least %d", row, sid, len(reqs), n)
	}
	return reqs[n-1]
}

// reportsIn are the minion reports in req's messages, as text, in order.
func reportsIn(req *llm.Request) []string {
	var out []string
	for _, m := range req.Messages {
		if m.Role != llm.RoleUser {
			continue
		}
		for _, c := range m.Content {
			if strings.HasPrefix(c.Text, "<minion_report ") {
				out = append(out, c.Text)
			}
		}
	}
	return out
}

// untracked waits until minion id's run is no longer followed: its goroutine
// has ended, its defers run. A run that stays tracked, which only a defect
// leaves, fails the test at the hang guard's deadline (0095-MADR T9).
func (b *bgFixture) untracked(t *testing.T, id string) {
	t.Helper()
	waitCond(t, fmt.Sprintf("[R419,R429,R459] minion %s's run to be untracked after its turn was let go", id), func() bool {
		return b.a.trackedRun(b.root, id) == nil
	})
}

// closeRoot closes the root session, as a client does.
func (b *bgFixture) closeRoot(t *testing.T, row string) {
	t.Helper()
	if _, err := b.c.Client.CloseSession(t.Context(), acp.CloseSessionRequest{SessionId: b.root.id}); err != nil {
		t.Fatalf("[%s] close the root: %v", row, err)
	}
}

// startRun starts a background run of the general agent under parent at depth,
// outside any turn, so that no turn's cancel or expiry reaches it: only a close
// does. Its report completes no call.
func (b *bgFixture) startRun(t *testing.T, parent *liveSession, depth int) *minionRun {
	t.Helper()
	job := bgJob()
	job.Depth, job.ParentCall = depth, ""
	job.Request.Description = "look"
	run, err := (&minionTask{a: b.a, parent: parent}).Start(t.Context(), job, nil)
	if err != nil {
		t.Fatalf("start a run: %v", err)
	}
	return run.(*minionRun)
}

// deafBound is a deaf call whose release is also made by the hang guard, at
// the test's deadline, so that a defect that makes a close wait for it fails
// the test, naming the call, rather than hanging it: the guard never decides
// a passing run (0095-MADR T9). It returns the release, and whether the call
// was let go by the guard.
func deafBound(t *testing.T, p *probe, n int) (release func(), bounded func() bool) {
	t.Helper()
	var hit atomic.Bool
	rel := p.holdDeaf(n)
	ctx, cancel := waitContext(t, fmt.Sprintf("deaf call %d to be let go by its test", n))
	stop := context.AfterFunc(ctx, func() {
		if errors.Is(context.Cause(ctx), testwait.ErrHang) {
			hit.Store(true)
			rel()
		}
	})
	t.Cleanup(func() { stop(); cancel(); rel() })
	return func() { stop(); cancel(); rel() }, hit.Load
}

// endsOf are the ends of minion id in the root's file: how many, and the last
// status.
func (b *bgFixture) endsOf(id string) (n int, status string) {
	for _, e := range customs[minionEnd](b.root.log.Entries(), customMinionEnd) {
		if e.Session == id {
			n++
			status = e.Status
		}
	}
	return n, status
}

// ends are the root's end entries, by minion.
func (b *bgFixture) ends() map[string]string {
	out := map[string]string{}
	for _, e := range customs[minionEnd](b.root.log.Entries(), customMinionEnd) {
		out[e.Session] = e.Status
	}
	return out
}

// reports are the root's report entries.
func (b *bgFixture) reports() []minionReport {
	return customs[minionReport](b.root.log.Entries(), customMinionReport)
}

// A background call returns at once with the minion's id, and its minion runs
// on while the parent's turn goes on (0076-MADR R25).
func backgroundReturnsAtOnce(t *testing.T) {
	b := newBG(t, "R25", Options{}, bgCall("c1"), llmtest.Text("started"), llmtest.Text("got it"))
	s2 := b.minion("s2", llmtest.Text("found"))
	release := s2.holdCall(1)
	done := b.promptAsync(t, "go")
	<-b.rootModel().reached(2) // the call returned while the minion's first call is held
	if got := lastToolResult(b.request(t, "R25", string(b.root.id), 2)); !strings.Contains(got, "Started minion s2") {
		t.Errorf("[R25] the call's result %q, want the start text naming s2", got)
	}
	if n := b.root.inbox.Outstanding(); n != 1 {
		t.Errorf("[R25] %d minion(s) outstanding at the call's end, want s2 running", n)
	}
	b.waitsFor(t, "R83", done)
	release()
	answered(t, "R25", done)
	if got := lastText(b.request(t, "R27", string(b.root.id), 3)); !strings.Contains(got, `session="s2"`) || !strings.Contains(got, "found") {
		t.Errorf("[R25] the third request ends with %q, want s2's report", got)
	}
}

var _ = errors.New
var _ = slices.Contains[[]string]
var _ = session.TypeMessage
var _ subagent.Run
