package agent

import (
	"cmp"
	"context"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"iter"
	"log/slog"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/maccavelli/gobble-cli/jsonx"
	"github.com/maccavelli/gobble-cli/llm"
	"github.com/maccavelli/gobble-cli/permission"
	"github.com/maccavelli/gobble-cli/tool"
)

// DefaultMaxCalls is how many model calls one prompt may make before the
// turn ends with StopMaxTurnRequests.
const DefaultMaxCalls = 100

// Config configures an Agent.
type Config struct {
	Provider llm.Provider
	Tools    []tool.Tool
	// System is the system prompt.
	System string
	// Model overrides the provider's model; empty keeps it.
	Model string
	// Thinking is the thinking level each request asks for (llm's levels);
	// empty asks for none.
	Thinking string
	// Efforts are the effort levels the model's facts list, sent with each
	// request as llm.Request's Efforts (0074-MADR R22).
	Efforts []string
	// Cache asks the service to cache each model call's prompt
	// (0021-MADR D2); CacheNone asks for nothing.
	Cache llm.CacheRetention
	// Policy approves calls to tools that are not read-only. Nil allows
	// every call.
	Policy permission.Policy
	// MaxCalls bounds the model calls of one prompt; zero is
	// DefaultMaxCalls.
	MaxCalls int
	// MaxToolCalls bounds the tool calls of one run, a minion's; zero bounds
	// none. A call past it is refused with R90's text; the run then waits for
	// its Background's work with no model call, and makes one closing call,
	// with its tools declared and tool choice none, whose reply ends the turn
	// with StopMaxTurnRequests, as does a closing call that fails (0089-MADR
	// H5, H3, BR135; 0076-MADR R90, R141).
	MaxToolCalls int
	// Queue gives the turn the messages queued while it runs. Nil queues
	// nothing.
	Queue Queue
	// Search is tool_search, offered as a direct tool while any tool is
	// deferred, loaded or not, after the other direct tools (0012-MADR D9,
	// D19). Nil offers none.
	Search tool.Tool
	// Loaded names deferred tools an earlier prompt loaded, in load order.
	// They are sent as direct tools, after the others and tool_search, where
	// the turn that loaded them sent them (0012-MADR D9, D19).
	Loaded []string
	// Retry is the session's retry settings, of which the turn reads Off
	// and OfflineWait: the provider's own retries are the provider's. Nil
	// takes no wait (0005-PLAN F5-1).
	Retry *llm.Retry
	// RetryAbort, once closed, ends a wait the turn is taking, and the turn
	// with the error that caused it (_gobble/abort_retry). Nil never does.
	RetryAbort <-chan struct{}
	// Compact is asked before each model call whether to compact the
	// session, and, with overflow true, once when a call fails with
	// llm.ErrContextOverflow (0005-PLAN F5-2 decisions 1 to 3). When it
	// compacted, it returns the session after the compaction, and the turn
	// goes on from it; the call after an overflow is sent again once. It
	// returns nil when it did not compact; an overflow it did not compact,
	// with no error, ends the turn with the overflow. Its error ends the
	// turn; a cancelled compaction returns ctx's. Nil never compacts. tools
	// are the tool specs the next request carries, which an estimate of the
	// context counts when no usage measured them (0071-MADR D3, D4).
	Compact func(ctx context.Context, overflow bool, tools jsontext.Value) (*Compacted, error)
	// OutputLimit is asked each model call's output limit with the request
	// built for it, and its Tokens are sent as the request's MaxTokens. The
	// request's MaxTokens is 0, or the room or cap a refusal stated in the
	// turn, which the function returns with llm.BasisRefusal: when the call is
	// sent again after that refusal, and when a later call's own limit, asked
	// first, is larger, which is then held to it (0071-MADR D4, D8 (a), L44). Nil
	// sends no limit, and nothing is sent again.
	OutputLimit func(*llm.Request) llm.OutputLimit
	// Logger receives a model warning, once per kind and model in Warned.
	// Nil discards them (0036-MADR D3).
	Logger *slog.Logger
	// Warned is the session's record of warnings already said. Nil is this
	// Agent's own, which lasts as long as the Agent does. A caller that
	// builds an Agent for each prompt of one session passes the same log.
	Warned *WarningLog
	// SaveRefusal records a learned reasoning refusal. Nil records none
	// (0036-MADR D4).
	SaveRefusal func(llm.ReasoningRefusal)
	// SaveObservation records an output cap a service stated when it refused
	// a call's limit, which the call is sent again at: the error's
	// llm.APIError.Observed, at least 1 and below the limit sent. Nil records
	// none, and the call is still sent again (0071-MADR P19).
	SaveObservation func(llm.LimitObservation)
	// Progress takes a running call's state, such as a minion's steps, for
	// the client's display; nil drops it. The loop binds each call's
	// tool.Env.Progress to it, since a tool.Progress does not name its call
	// (0076-MADR R58).
	Progress func(call tool.Call, p tool.Progress)
	// Background is the turn's background work: its reports are polled
	// with the steering, and a turn that would end while it has work
	// outstanding waits for it (0076-MADR R83). Nil has none (R395).
	Background Background
}

// Compacted is the session after a compaction (Config.Compact): its
// history, which holds the turn so far, and the system prompt a compaction
// rebuilds, which the turn sends from then on (0005-PLAN F5-2 decision 3,
// deviation 1).
type Compacted struct {
	History []llm.Message
	System  string
}

// Queue is Pi's steering and follow-up queues (agent.ts). Each call drains
// by the queue's own mode: the first message, or all of them.
type Queue interface {
	// Steering is polled after the prompt, and after each model reply and
	// its tool results. Its messages enter before the next model call.
	Steering() []llm.Message
	// FollowUps is polled only when the turn would otherwise end.
	FollowUps() []llm.Message
}

// Background is where a turn's background work reports back: messages that
// may still arrive after the turn would otherwise end (0076-MADR Q1, R83).
// When the turn would end with Outstanding above zero, the loop calls Wait
// instead of ending, with no model call, and takes what Wait returns as the
// turn's next messages. Reports taken at a poll are read by the next model
// call, after any compaction that call's turn makes first, never summarised
// by it (R138); the user's steering polled with them is read last (R118).
// A Config with no Background polls nothing and waits for nothing (R395).
type Background interface {
	// Outstanding is the number of background tasks that have not reported.
	Outstanding() int
	// Take removes and returns the reports pending now, in the order they
	// came.
	Take() []llm.Message
	// Wait blocks until a report is pending, a steer or a follow-up has come
	// (the Queue's owner wakes it), no task is outstanding, or ctx ends; it
	// removes and returns the reports pending, none for the last three.
	Wait(ctx context.Context) []llm.Message
	// Restore gives back reports the turn took and ended without reading.
	Restore(reports []llm.Message)
}

// Agent runs turns: model calls and the tool calls they ask for, until the
// model ends its reply. It is safe to run turns of different sessions at
// once; one session's turns run one after another.
//
// Tools are offered by exposure (0012-MADR D7): direct ones are sent with
// every request, deferred ones wait behind tool_search until a call loads
// them, and hidden ones are neither sent nor found. A load is append-only
// and lasts the turn; the caller records it, and passes it back as Loaded,
// which sends the tools in the order the loading turn did (0012-MADR D19).
type Agent struct {
	cfg      Config
	tools    map[string]tool.Tool // the tools a call may name
	direct   []tool.Spec          // the specs sent, in order
	deferred []tool.Tool          // the tools behind tool_search, in Config order
	// deferredSpecs are every deferred tool's spec, loaded or not, in
	// Config order, as Request.Deferred carries them: the adapter sends a
	// loaded one natively when its load survives in the history it sends,
	// and as an ordinary tool otherwise (0012-MADR D16, D17).
	deferredSpecs jsontext.Value
}

// New returns an Agent. It panics if two tools share a name, which is a
// programming error.
func New(cfg Config) *Agent {
	if cfg.MaxCalls <= 0 {
		cfg.MaxCalls = DefaultMaxCalls
	}
	if cfg.Warned == nil {
		cfg.Warned = &WarningLog{}
	}
	a := &Agent{cfg: cfg, tools: map[string]tool.Tool{}}
	byName := map[string]tool.Tool{}
	for _, t := range cfg.Tools {
		name := t.Spec().Name
		if _, dup := byName[name]; dup {
			panic("agent: two tools are named " + name)
		}
		byName[name] = t
	}
	loaded := map[string]bool{}
	for _, n := range cfg.Loaded {
		loaded[n] = true
	}
	deferring := false
	var deferredSpecs []tool.Spec
	for _, t := range cfg.Tools {
		switch s := t.Spec(); s.Exposure {
		case tool.ExposureHidden:
		case tool.ExposureDeferred:
			deferring = true
			deferredSpecs = append(deferredSpecs, s)
			if !loaded[s.Name] {
				a.deferred = append(a.deferred, t)
			}
		default:
			a.offer(t)
		}
	}
	a.deferredSpecs = encodeSpecs(deferredSpecs)
	// tool_search goes before the loaded tools and stays while any tool is
	// deferred, loaded or not, so a load made in a turn keeps its place at
	// the next prompt (0012-MADR D19).
	if deferring && cfg.Search != nil {
		if _, dup := byName[cfg.Search.Spec().Name]; dup {
			panic("agent: two tools are named " + cfg.Search.Spec().Name)
		}
		a.offer(cfg.Search)
	}
	for _, n := range cfg.Loaded {
		if t, ok := byName[n]; ok && t.Spec().Exposure == tool.ExposureDeferred && a.tools[n] == nil {
			a.offer(t)
		}
	}
	return a
}

// Offered names the tools a turn's first request sends, in order: the
// direct ones, then tool_search while any tool is deferred, loaded or not,
// then those Loaded names. A caller names them in its system prompt.
func (a *Agent) Offered() []string {
	out := make([]string, len(a.direct))
	for i, s := range a.direct {
		out[i] = s.Name
	}
	return out
}

// offer makes t a tool the requests send.
func (a *Agent) offer(t tool.Tool) {
	s := t.Spec()
	a.tools[s.Name] = t
	a.direct = append(a.direct, s)
}

// Run runs one prompt over history and yields the turn's events, ending
// with End. A done ctx ends the turn with StopCancelled, not an error; a
// provider failure is yielded as an error and ends the stream.
func (a *Agent) Run(ctx context.Context, env tool.Env, history []llm.Message, prompt llm.Message) iter.Seq2[Event, error] {
	return func(yield func(Event, error) bool) {
		t := &turn{a: a, ctx: ctx, env: env, yield: yield, history: history, added: []llm.Message{prompt}, system: a.cfg.System,
			tools: maps.Clone(a.tools), sent: slices.Clone(a.direct), deferred: slices.Clone(a.deferred)}
		t.specs = encodeSpecs(t.sent)
		t.run(ctx)
	}
}

// turn is one Run's state. Its tools start as the Agent's, and grow by the
// loads its calls make.
type turn struct {
	a        *Agent
	ctx      context.Context
	env      tool.Env
	yield    func(Event, error) bool
	history  []llm.Message
	added    []llm.Message
	system   string // Config.System, until a compaction rebuilds it
	usage    llm.Usage
	stopped  bool // the consumer stopped iterating
	tools    map[string]tool.Tool
	sent     []tool.Spec
	specs    jsontext.Value
	deferred []tool.Tool
	// grantLoad is the permissions family a declined call is loading,
	// which runTools loads after its result (0005-PLAN F6-5 decision 6).
	grantLoad []string
	// repeat is the run of identical calls the turn's last call ended, and
	// last that call's key (0005-PLAN F5-3 decision 1); bad counts the
	// turn's consecutive results whose arguments were refused, badTool the
	// last one's tool (decision 3); halted says a call was stopped, which
	// ends the turn.
	repeat  int
	last    string
	bad     int
	badTool string
	halted  bool
	// limit is the output limit the last call carried, and resendAt the one
	// the next call carries after a refusal its limit caused, or 0
	// (0071-MADR D8 (a)); stated is the least room or cap a refusal stated in
	// the turn, which every later call of the turn asks for at most, or 0
	// (L44).
	limit, resendAt, stated int
	// cuts counts the turn's calls sent again in a row after a cut, back to
	// 0 when a call ends with Done; again says the next call is one, its
	// place carried for its record; same says every resend of the cut call
	// until it ends is that call, which keeps the limit it carried, an
	// offline wait's resend included; cutWait says its wait's End is still to
	// come, at that call's first event (0070-MADR D12, Q8 with Q9).
	cuts    int
	again   bool
	same    bool
	cutWait bool
	// heldReports and heldUser are what the last poll took when it took a
	// background report: they enter after the compaction the next call may
	// make, so no summary holds a report, reports first and the user's words
	// last (0076-MADR R118, R138).
	heldReports, heldUser []llm.Message
	// toolCalls counts the run's tool calls against Config.MaxToolCalls;
	// capped says one was refused for it, and closing that the next model
	// call is the run's closing one, its tools declared with tool choice none
	// (0089-MADR H5).
	toolCalls       int
	capped, closing bool
}

// encodeSpecs is specs as a request carries them, or nil for none.
func encodeSpecs(specs []tool.Spec) jsontext.Value {
	if len(specs) == 0 {
		return nil
	}
	b, err := jsonx.Marshal(specs)
	if err != nil {
		panic(fmt.Sprintf("agent: encode tool specs: %v", err))
	}
	return b
}

// load moves the named deferred tools, each with its whole family, into
// the requests, after the tools already sent, and encodes the specs again
// for the next model call. It returns the names loaded, in that order; a
// name that is not deferred is ignored.
func (t *turn) load(names []string) []string {
	var out []string
	for _, n := range names {
		i := slices.IndexFunc(t.deferred, func(d tool.Tool) bool { return d.Spec().Name == n })
		if i < 0 {
			continue
		}
		family := t.deferred[i].Spec().Family
		var keep []tool.Tool
		for _, d := range t.deferred {
			s := d.Spec()
			if s.Name != n && (family == "" || s.Family != family) {
				keep = append(keep, d)
				continue
			}
			t.tools[s.Name] = d
			t.sent = append(t.sent, s)
			out = append(out, s.Name)
		}
		t.deferred = keep
	}
	if len(out) > 0 {
		t.specs = encodeSpecs(t.sent)
	}
	return out
}

// deferredSpecs are the turn's deferred tools not loaded yet, for
// tool_search (tool.Env.Deferred).
func (t *turn) deferredSpecs() []tool.Spec {
	if len(t.deferred) == 0 {
		return nil
	}
	out := make([]tool.Spec, len(t.deferred))
	for i, d := range t.deferred {
		out[i] = d.Spec()
	}
	return out
}

func (t *turn) emit(ev Event) bool {
	if t.stopped {
		return false
	}
	if !t.yield(ev, nil) {
		t.stopped = true
	}
	return !t.stopped
}

func (t *turn) end(reason StopReason) {
	t.emit(End{StopReason: reason, Messages: t.added, Usage: t.usage})
}

// run is Pi's run loop (agent-loop.ts:173-308): steering is polled after
// the prompt and after each reply and its tool results, and the turn goes
// on while the reply asked for tools or steering came; when it would end,
// follow-ups are polled, and any keep it going.
//
// With a Background (0076-MADR R83), reports are polled with the steering and
// held until after the compaction the next call may make (R138), and a turn
// that would end with background work outstanding waits for it, with no
// model call, unless the reply was a refusal.
func (t *turn) run(ctx context.Context) {
	if !t.hold(t.takeReports(), t.steering()) {
		return
	}
	for calls := 0; ; calls++ {
		if calls == t.a.cfg.MaxCalls {
			t.dropHeld()
			t.end(StopMaxTurnRequests)
			return
		}
		if _, err := t.compact(false); err != nil {
			t.dropHeld()
			t.fail(err)
			return
		}
		if !t.flushHeld() {
			return
		}
		reply, ok := t.next(ctx)
		if !ok {
			return
		}
		msg := reply.message()
		t.added = append(t.added, msg)
		if !t.emit(Message{Message: msg, Usage: reply.usage, StopReason: reply.stop}) {
			return
		}
		if t.ctx.Err() != nil {
			t.added = append(t.added, cancelledResults(reply.calls)...)
			t.end(StopCancelled)
			return
		}
		if len(reply.calls) > 0 {
			results, ok := t.runTools(reply.calls)
			if !ok {
				return
			}
			t.added = append(t.added, results)
			switch {
			case t.ctx.Err() != nil:
				t.end(StopCancelled)
				return
			case t.halted:
				t.end(StopEndTurn)
				return
			case t.bad >= badLimit:
				t.fail(fmt.Errorf("the model sent invalid tool arguments %d times in a row, the last for %s", t.bad, t.badTool))
				return
			case t.capped:
				t.closeAtCap(ctx)
				return
			}
		}
		reports := t.takeReports()
		pending := t.steering()
		idle := len(reply.calls) == 0
		if idle && len(pending) == 0 && len(reports) == 0 {
			pending = t.followUps()
		}
		for idle && len(pending) == 0 && len(reports) == 0 && t.waits(reply) {
			reports = t.a.cfg.Background.Wait(ctx)
			if t.ctx.Err() != nil {
				t.a.cfg.Background.Restore(reports)
				t.end(StopCancelled)
				return
			}
			pending = t.steering()
			if len(pending) == 0 && len(reports) == 0 {
				pending = t.followUps()
			}
		}
		if idle && len(pending) == 0 && len(reports) == 0 {
			// A run may have finished between the poll above and the
			// Outstanding check that ended the loop, or after a wake: its
			// report moved to pending in one step, so a Take now finds it
			// (0076-MADR R83, R411).
			reports = t.takeReports()
		}
		if idle && len(pending) == 0 && len(reports) == 0 {
			switch reply.stop {
			case llm.StopMaxTokens:
				t.end(StopMaxTokens)
			case llm.StopRefusal:
				t.end(StopRefusal)
			default:
				t.end(StopEndTurn)
			}
			return
		}
		if !t.hold(reports, pending) {
			return
		}
	}
}

// takeReports is the background reports pending now, none with no
// Background or once the turn is cancelled.
func (t *turn) takeReports() []llm.Message {
	if t.a.cfg.Background == nil || t.ctx.Err() != nil {
		return nil
	}
	return t.a.cfg.Background.Take()
}

// waits says the turn that reply ended should wait for its background work
// instead of ending: some is outstanding, and the reply was no refusal, which
// ends the turn for the caller to hold (0076-MADR R83, R98, R418).
func (t *turn) waits(r *reply) bool {
	return t.a.cfg.Background != nil && r.stop != llm.StopRefusal && t.a.cfg.Background.Outstanding() > 0
}

// closeAtCap ends a run whose tool call was refused at Config.MaxToolCalls
// (0089-MADR H5, H3, BR135; 0076-MADR R90, R141): it waits, with no model
// call, until none of its background work is outstanding; their reports and
// the steering that came meanwhile then enter one closing call, its tools
// declared with tool choice none, whose reply ends the turn with
// StopMaxTurnRequests. A closing call that fails ends it the same way, its
// failure logged, with no failed message (H3). Tool calls the closing reply
// still asks for are not run and get no result: they leave the message, and
// one log line counts them (BR135). A cancel during the wait ends the turn
// cancelled, the reports it took given back.
func (t *turn) closeAtCap(ctx context.Context) {
	reports := t.takeReports()
	for t.a.cfg.Background != nil && t.a.cfg.Background.Outstanding() > 0 {
		reports = append(reports, t.a.cfg.Background.Wait(ctx)...)
		if t.ctx.Err() != nil {
			t.a.cfg.Background.Restore(reports)
			t.end(StopCancelled)
			return
		}
	}
	reports = append(reports, t.takeReports()...)
	if !t.hold(reports, t.steering()) {
		return
	}
	if _, err := t.compact(false); err != nil {
		t.dropHeld()
		t.fail(err)
		return
	}
	if !t.flushHeld() {
		return
	}
	t.closing = true
	reply, err := t.call(ctx)
	switch {
	case t.stopped:
		return
	case t.ctx.Err() != nil:
		t.end(StopCancelled)
		return
	case err != nil:
		if l := t.a.cfg.Logger; l != nil {
			l.WarnContext(context.WithoutCancel(ctx), "agent: the closing call at the tool-call limit failed; the run ends limited",
				slog.String("error", err.Error()))
		}
		t.end(StopMaxTurnRequests)
		return
	}
	if n := len(reply.calls); n > 0 {
		if l := t.a.cfg.Logger; l != nil {
			l.WarnContext(context.WithoutCancel(ctx), "agent: the closing reply at the tool-call limit asked for tools; none ran",
				slog.Int("calls", n))
		}
		reply.calls = nil
	}
	msg := reply.message()
	t.added = append(t.added, msg)
	if !t.emit(Message{Message: msg, Usage: reply.usage, StopReason: reply.stop}) {
		return
	}
	t.end(StopMaxTurnRequests)
}

// toolCallLimitText is R90's refusal of a call past the run's limit of n.
func toolCallLimitText(n int) string {
	return fmt.Sprintf("Tool-call limit (%d) reached. Write your report now from what you have.", n)
}

// hold takes the messages a poll gave. With no report they enter at once, as
// they always did; with reports they are held, reports first, to enter after
// the next call's compaction (0076-MADR R118, R138).
func (t *turn) hold(reports, user []llm.Message) bool {
	if len(reports) == 0 {
		return t.inject(user)
	}
	t.heldReports = append(t.heldReports, reports...)
	t.heldUser = append(t.heldUser, user...)
	return true
}

// flushHeld enters the held messages, reports first.
func (t *turn) flushHeld() bool {
	if len(t.heldReports) == 0 && len(t.heldUser) == 0 {
		return true
	}
	msgs := slices.Concat(t.heldReports, t.heldUser)
	t.heldReports, t.heldUser = nil, nil
	return t.inject(msgs)
}

// dropHeld is for a turn that ends before it reads what it held: the reports
// go back to the Background for the next turn, and the user's messages, taken
// from their queue, enter the turn's record.
func (t *turn) dropHeld() {
	if len(t.heldReports) > 0 {
		t.a.cfg.Background.Restore(t.heldReports)
		t.heldReports = nil
	}
	if user := t.heldUser; len(user) > 0 {
		t.heldUser = nil
		t.inject(user)
	}
}

func (t *turn) steering() []llm.Message {
	if t.a.cfg.Queue == nil || t.ctx.Err() != nil {
		return nil
	}
	return t.a.cfg.Queue.Steering()
}

func (t *turn) followUps() []llm.Message {
	if t.a.cfg.Queue == nil || t.ctx.Err() != nil {
		return nil
	}
	return t.a.cfg.Queue.FollowUps()
}

// inject adds queued messages to the turn, each reported before the model
// call that reads it.
func (t *turn) inject(msgs []llm.Message) bool {
	for _, m := range msgs {
		t.added = append(t.added, m)
		if !t.emit(Queued{Message: m}) {
			return false
		}
	}
	return true
}

// reply is one model call's answer.
type reply struct {
	text     strings.Builder
	thinking []llm.Content
	pending  strings.Builder // thinking text not yet in a block
	calls    []llm.ToolCallDone
	stop     llm.StopReason
	usage    llm.Usage
	// shown is set once the call has shown text or thinking: it is not sent
	// again, which would show them twice (0031-MADR D3), unless a cut ended
	// it (0070-MADR D12). started is set by every event the provider yields
	// but its own retry's (D12 (a)); kept, once the call is its own failed
	// entry (D4), so it is not written again (D12 (h)).
	shown, started, kept bool
}

func (r *reply) message() llm.Message {
	m := llm.Message{Role: llm.RoleAssistant}
	m.Content = append(m.Content, r.thinking...)
	if r.pending.Len() > 0 {
		m.Content = append(m.Content, llm.Content{Type: llm.ContentThinking, Text: r.pending.String()})
	}
	if r.text.Len() > 0 {
		m.Content = append(m.Content, llm.Content{Type: llm.ContentText, Text: r.text.String()})
	}
	for _, c := range r.calls {
		m.Content = append(m.Content, llm.Content{Type: llm.ContentToolCall, ToolCallID: c.ID, ToolName: c.Name, ToolArgs: c.Args, ProviderData: c.ProviderData})
	}
	return m
}

// The turn's own waits (0005-PLAN F5-1): an empty reply runs again after
// each of emptyDelays, as Kilo's does; the network is probed every
// probeEvery, as Kilo's is.
var (
	emptyDelays = []time.Duration{2 * time.Second, 4 * time.Second}
	probeEvery  = 3 * time.Second
)

var (
	// errEmpty ends a turn whose empty reply's wait was cut short.
	errEmpty = fmt.Errorf("the provider gave an empty reply: %w", llm.ErrEmptyReply)
	// errNoUsableReply ends a turn whose replies were all empty.
	errNoUsableReply = fmt.Errorf("the provider gave no usable reply %d times: %w", len(emptyDelays)+1, llm.ErrEmptyReply)
)

// What a wait's End says when it was cut short.
const (
	retryCancelled = "retry cancelled" // _gobble/abort_retry
	turnCancelled  = "cancelled"       // the turn
)

// waited is how a wait ended.
type waited int

const (
	waitDone waited = iota
	waitCancelled
	waitAborted
	waitExpired
)

// compact asks Config.Compact to compact the session (0005-PLAN F5-2
// decisions 1 to 3). When it did, the turn goes on from the history and
// the system prompt it returns; the history holds the turn so far, so
// added is emptied, and End's Messages are what came after the compaction.
func (t *turn) compact(overflow bool) (bool, error) {
	if t.a.cfg.Compact == nil {
		return false, nil
	}
	c, err := t.a.cfg.Compact(t.ctx, overflow, t.specs)
	if err != nil || c == nil {
		return false, err
	}
	t.history, t.system, t.added = c.History, c.System, nil
	return true, nil
}

// fail ends the turn on err: as cancelled when the turn was, or with err
// yielded.
func (t *turn) fail(err error) {
	if t.ctx.Err() != nil {
		t.end(StopCancelled)
		return
	}
	t.yield(nil, err)
	t.stopped = true
}

// next is call with the waits of 0005-PLAN F5-1 decisions 3 and 4: an
// offline call waits for the provider's host and is sent again, and an
// empty reply runs again twice, neither reaching the history. Each wait is
// reported as Retry events. A call refused for its output limit, in a form
// that states the room or the cap, is sent once more at it, before any
// compaction (0071-MADR D8 (a)). A call over the model's window is
// compacted and sent once more (0005-PLAN F5-2 decision 2). A call an
// accidental failure cut after its reply began is sent again, the same
// request, at most cutRetries times in a row; a cut retry is the same call,
// so the once-only resends above carry over it (0070-MADR D12, Q9). ok is
// false when the turn is over: a failure yielded, the consumer stopped, or
// the turn cancelled in a wait or a compaction. The call a failure ends the
// turn on is emitted first as a failed Message, and an attempt the turn
// replaces after it showed something is kept as one (0070-MADR D2, D4).
func (t *turn) next(ctx context.Context) (*reply, bool) {
	rt := t.a.cfg.Retry
	var cause RetryCause // the wait under way, or none
	var deadline time.Time
	empties := 0
	resent := false    // the call was sent again after an overflow
	capResent := false // the call was sent again after a refusal of its limit
	for {
		r, err := t.call(ctx)
		cause = t.settleCut(cause, r, err)
		at, overflow, observed := t.limitRefused(err)
		switch {
		case t.stopped:
			return r, false
		case err == nil && t.ctx.Err() != nil:
			t.endWait(cause, turnCancelled)
			return r, !t.stopped
		case t.cutRetry(rt, r, err):
			if !t.retryCut(rt, r, err, &cause) {
				return nil, false
			}
			if t.again {
				continue
			}
		case err != nil && (r.shown || r.started && accidental(err)):
			// A call that failed after showing text or thinking is not sent again:
			// what was shown stays, and the turn ends with the error. A completed
			// thinking-only reply is still run again (0031-MADR D3, as amended). A
			// cut not retried, its setting off or its cap reached, ends the turn
			// too (0070-MADR D12 (e), (f)).
		case at > 0 && !capResent:
			capResent, t.resendAt, t.stated = true, at, at
			if observed.Tokens > 0 && t.a.cfg.SaveObservation != nil {
				t.a.cfg.SaveObservation(observed) // the cap the service stated (0071-MADR P19)
			}
			continue
		case at > 0:
			// Refused again: no compaction mends a limit, and the turn ends with
			// the refusal (D8 (c)).
		case overflow && !resent && t.a.cfg.Compact != nil:
			resent = true
			done, cerr := t.compact(true)
			if cerr != nil && t.ctx.Err() != nil {
				t.endWait(cause, turnCancelled)
				t.end(StopCancelled)
				return nil, false
			}
			if done {
				t.same = false // a compacted request asks for its limit again (0071 L11)
				continue
			}
			if cerr != nil {
				err = cerr
			}
		case rt == nil || rt.Off:
		case errors.Is(err, llm.ErrOffline) && t.prober() != nil && rt.OfflineWait > 0:
			if cause != RetryOffline {
				t.endWait(cause, "")
				cause, deadline = RetryOffline, time.Now().Add(rt.OfflineWait)
				if !t.emit(Retry{Phase: RetryStart, Cause: RetryOffline}) {
					return r, false
				}
			}
			w := t.waitOnline(deadline)
			if w == waitDone {
				continue
			}
			if !t.cutShort(w, &cause) {
				return nil, false
			}
		case t.empty(r, err) && empties < len(emptyDelays):
			var s step
			s, err = t.rerunEmpty(r, err, &cause, &empties)
			switch s {
			case stepAgain:
				continue
			case stepOver:
				return nil, false
			}
		case t.empty(r, err):
			err = errNoUsableReply
		}
		if err != nil {
			return t.failOn(r, err, cause)
		}
		t.endWait(cause, "")
		return r, true
	}
}

// step is what next does after a wait: call again, end the turn with the
// error, or stop, the turn being over.
type step int

const (
	stepAgain step = iota
	stepFail
	stepOver
)

// rerunEmpty waits before an empty reply r, failed with err or not, runs
// again: the empty reply's delay, reported as a Retry; once the wait ends,
// a shown reply is replaced, its own failed entry (0070-MADR D4). A cancel
// keeps a shown reply as a cancelled one, aborted, which a reload reads as
// failed (D2, G33), and ends the turn; an abort ends it with the error it
// returns.
func (t *turn) rerunEmpty(r *reply, err error, cause *RetryCause, empties *int) (step, error) {
	if *cause == RetryOffline || *cause == RetryCut {
		t.endWait(*cause, "") // the network is back, or the cut call answered
	}
	*cause = RetryEmptyReply
	d := emptyDelays[*empties]
	*empties++
	if !t.emit(Retry{Phase: RetryStart, Cause: RetryEmptyReply, Attempt: *empties, MaxAttempts: len(emptyDelays), Delay: d}) {
		return stepOver, err
	}
	w := t.sleep(d)
	if w == waitDone {
		if r.shown && !t.replaced(r, cmp.Or(err, errEmpty)) {
			return stepOver, err
		}
		return stepAgain, err
	}
	if w == waitCancelled && r.shown {
		msg := r.message()
		t.added = append(t.added, msg)
		if !t.emit(Message{Message: msg, Usage: r.usage}) {
			return stepOver, err
		}
	}
	if !t.cutShort(w, cause) {
		return stepOver, err
	}
	return stepFail, cmp.Or(err, errEmpty)
}

// failOn ends the turn on r's failure err: the wait under way ends with it,
// and r, unless it is already its own entry, is emitted first as a failed
// Message, empty or not (0070-MADR D2, D12 (h)).
func (t *turn) failOn(r *reply, err error, cause RetryCause) (*reply, bool) {
	t.endWait(cause, err.Error())
	if !r.kept && !t.emit(Message{Message: r.message(), Usage: r.usage, StopReason: r.stop, Err: err}) {
		return r, false
	}
	t.yield(nil, err)
	t.stopped = true
	return r, false
}

// settleCut is the wait under way once the call r sent again after a cut
// has answered: the cut's End came with its first event, or, when it failed
// before any event, ends now with that failure, whatever path the turn takes
// next (0070-MADR D12 (d)). Any other wait is cause unchanged.
func (t *turn) settleCut(cause RetryCause, r *reply, err error) RetryCause {
	if cause != RetryCut {
		return cause
	}
	switch {
	case r.started:
		return ""
	case err != nil:
		t.endWait(cause, err.Error())
		return ""
	}
	return cause
}

// cutRetries bounds the calls sent again in a row after a cut (0070-MADR
// D12 (e)).
const cutRetries = 3

// accidental reports a failure that cuts a call by accident: a dropped
// connection, an idle timeout, a server error in the stream, or the network
// gone (0070-MADR F17).
func accidental(err error) bool {
	return errors.Is(err, llm.ErrUnavailable) || errors.Is(err, llm.ErrOffline)
}

// cutRetry reports whether the call r, failed with err, is sent again after
// a cut: an accidental failure after any event of the call, with retries
// and retry.retryAfterCut on, under the cap (0070-MADR D12 (a)).
func (t *turn) cutRetry(rt *llm.Retry, r *reply, err error) bool {
	return err != nil && r.started && accidental(err) && rt != nil && !rt.Off && rt.AfterCut && t.cuts < cutRetries
}

// retryCut keeps the cut call r as its own failed entry when it showed
// something, reports the wait as a Retry of cause cut, and waits: the
// session's delay, doubled at each cut retry, for a failure of the service,
// and the wait for the network for one of the network (0070-MADR D12 (b)).
// When the wait ends, t.again is set and the same request goes again. A
// cancel ends the turn and it returns false; an abort or an expiry leaves
// t.again unset, for the caller to end the turn with err.
func (t *turn) retryCut(rt *llm.Retry, r *reply, err error, cause *RetryCause) bool {
	t.cuts++
	if r.shown && !t.replaced(r, err) {
		return false
	}
	if *cause != "" {
		t.endWait(*cause, "")
	}
	*cause = RetryCut
	online := errors.Is(err, llm.ErrOffline) && t.prober() != nil && rt.OfflineWait > 0
	d := time.Duration(0)
	if !online {
		d = rt.BaseDelay << (t.cuts - 1)
		if rt.MaxDelay > 0 {
			d = min(d, rt.MaxDelay)
		}
	}
	if !t.emit(Retry{Phase: RetryStart, Cause: RetryCut, Attempt: t.cuts, MaxAttempts: cutRetries, Delay: d}) {
		return false
	}
	var w waited
	if online {
		w = t.waitOnline(time.Now().Add(rt.OfflineWait))
	} else {
		w = t.sleep(d)
	}
	if w == waitDone {
		t.again, t.same, t.cutWait = true, true, true
		return true
	}
	return t.cutShort(w, cause)
}

// replaced keeps r, an attempt the turn replaces after it showed something,
// as its own failed entry, err why it was replaced: emitted as a failed
// Message, and in the turn's messages marked failed, which no request
// carries (0070-MADR D4, D7).
func (t *turn) replaced(r *reply, err error) bool {
	r.kept = true
	m := r.message()
	failed := m
	failed.Origin.Failed = true
	t.added = append(t.added, failed)
	return t.emit(Message{Message: m, Usage: r.usage, StopReason: r.stop, Err: err})
}

// limitRefused reads err as a refusal of the output limit the call carried
// (0071-MADR D8): at is the room or cap it states, when that is at least 1
// and below the limit sent, for the call to be sent again at it; overflow
// reports an overflow of the input, which takes the overflow's path:
// llm.ErrContextOverflow the limit did not cause, or a window form whose
// room is 0 or less. The cap the SDK validated and set as the error's
// llm.APIError.Observed is read first, and returned as observed for the turn
// to save; then the forms of the error's text (0071-MADR P19, P20). A call
// that carried no limit is never read as a refusal of it.
func (t *turn) limitRefused(err error) (at int, overflow bool, observed llm.LimitObservation) {
	if err == nil {
		return 0, false, llm.LimitObservation{}
	}
	if ae, ok := errors.AsType[*llm.APIError](err); ok && t.limit > 0 && ae.Observed.Tokens >= 1 && ae.Observed.Tokens < t.limit {
		return ae.Observed.Tokens, false, ae.Observed
	}
	var r llm.LimitRefusal
	ok := false
	if t.limit > 0 {
		r, ok = llm.ReadLimitRefusal(err, t.limit)
	}
	if ok && r.Tokens >= 1 && r.Tokens < t.limit {
		return r.Tokens, false, llm.LimitObservation{}
	}
	return 0, errors.Is(err, llm.ErrContextOverflow) || (ok && r.Window && r.Tokens <= 0), llm.LimitObservation{}
}

// cutShort ends a wait that w cut short. A cancel ends the turn as
// cancelled, and it returns false. An abort reports the wait's end as
// cancelled and clears *cause; an expiry leaves the end for the caller to
// report with the wait's error. Either returns true for the caller to end
// the turn with that error.
func (t *turn) cutShort(w waited, cause *RetryCause) bool {
	switch w {
	case waitCancelled:
		t.endWait(*cause, turnCancelled)
		t.end(StopCancelled)
		return false
	case waitAborted:
		t.endWait(*cause, retryCancelled)
		*cause = ""
	}
	return true
}

// endWait reports the end of the wait under way, if any: a success when
// why is "".
func (t *turn) endWait(cause RetryCause, why string) {
	if cause == RetryCut {
		t.cutWait = false
	}
	if cause != "" {
		t.emit(Retry{Phase: RetryEnd, Cause: cause, Err: why})
	}
}

// empty reports whether a call's answer had nothing usable: the SDK's
// empty answer, or a reply with no text and no tool calls, reasoning or
// not, that did not stop at max tokens (0005-PLAN F5-1 decision 4), nor as
// a refusal (F5-3 decision 5).
func (t *turn) empty(r *reply, err error) bool {
	if err != nil {
		return errors.Is(err, llm.ErrEmptyReply)
	}
	return r.text.Len() == 0 && len(r.calls) == 0 && r.stop != llm.StopMaxTokens && r.stop != llm.StopRefusal
}

// prober is the provider as an llm.Prober, or nil.
func (t *turn) prober() llm.Prober {
	if p, ok := t.a.cfg.Provider.(llm.Prober); ok {
		return p
	}
	return nil
}

// waitOnline probes the provider's host every probeEvery until it
// answers, the turn is cancelled, the wait is aborted, or deadline passes;
// a probe that would come after deadline is not made.
func (t *turn) waitOnline(deadline time.Time) waited {
	for {
		left := time.Until(deadline)
		if left < probeEvery {
			if w := t.sleep(left); w != waitDone {
				return w
			}
			return waitExpired
		}
		if w := t.sleep(probeEvery); w != waitDone {
			return w
		}
		if probe(t.ctx, t.prober(), t.a.cfg.RetryAbort) == nil {
			return waitDone
		}
	}
}

// probe is one of p's probes, cut short when ctx is done or abort closes.
func probe(ctx context.Context, p llm.Prober, abort <-chan struct{}) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	go func() {
		select {
		case <-abort:
			cancel()
		case <-ctx.Done():
		}
	}()
	return p.Probe(ctx)
}

// sleep waits d, or until the turn is cancelled or the wait aborted.
func (t *turn) sleep(d time.Duration) waited {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-t.ctx.Done():
		return waitCancelled
	case <-t.a.cfg.RetryAbort:
		return waitAborted
	case <-timer.C:
		return waitDone
	}
}

// call makes one model call, yielding its deltas. err is the stream's
// failure, not yet yielded, or nil when the turn was cancelled; a consumer
// that stopped sets t.stopped.
func (t *turn) call(ctx context.Context) (*reply, error) {
	msgs := make([]llm.Message, 0, len(t.history)+len(t.added)+1)
	if t.system != "" {
		msgs = append(msgs, llm.Message{Role: llm.RoleSystem, Content: []llm.Content{{Type: llm.ContentText, Text: t.system}}})
	}
	msgs = append(msgs, t.history...)
	for _, m := range t.added {
		// An attempt the turn replaced is in its messages, for the history,
		// and in no request (0070-MADR D4, D7).
		if !m.Origin.Failed {
			msgs = append(msgs, m)
		}
	}
	req := &llm.Request{Model: t.a.cfg.Model, Messages: msgs, Tools: t.specs, Thinking: t.a.cfg.Thinking, Cache: t.a.cfg.Cache,
		Deferred: t.a.deferredSpecs, Efforts: t.a.cfg.Efforts}
	if s := t.a.cfg.Search; s != nil && len(req.Deferred) > 0 && t.tools[s.Spec().Name] != nil {
		req.Search = s.Spec().Name
	}
	if t.closing {
		// A run's closing call at its tool-call limit keeps its tools declared
		// and asks for none to be called (0089-MADR H5, PR2).
		req.ToolChoice = toolChoiceNone
	}
	if t.again {
		// A call sent again after a cut carries its place in the run of cut
		// retries, for its stream-health record (0070-MADR D17).
		t.again = false
		ctx = llm.WithCutRetry(ctx, t.cuts)
	}
	switch {
	case t.same && t.resendAt == 0:
		// Every resend of a cut call is the cut call's request, its limit
		// included: the limit is not asked again (0070-MADR D12 (b), Q8 with
		// Q9). A refusal's stated limit still takes its place (0071 D8 (a)).
		req.MaxTokens = t.limit
	case t.a.cfg.OutputLimit != nil:
		req.MaxTokens = t.resendAt
		req.MaxTokens = t.a.cfg.OutputLimit(req).Tokens
		if t.stated > 0 && req.MaxTokens > t.stated {
			// A refusal stated a smaller limit earlier in the turn: the cap
			// computed again is held to it, and asked as the refusal's (L44).
			req.MaxTokens = t.stated
			req.MaxTokens = t.a.cfg.OutputLimit(req).Tokens
		}
	}
	t.limit, t.resendAt = req.MaxTokens, 0
	r := &reply{}
	var retrying RetryCause // the provider's retry under way, ended when its events begin
	endRetry := func(why string) {
		if retrying != "" {
			t.emit(Retry{Phase: RetryEnd, Cause: retrying, Err: why})
			retrying = ""
		}
	}
	for ev, err := range t.a.cfg.Provider.Stream(ctx, req) {
		if err != nil {
			if t.ctx.Err() != nil {
				endRetry(turnCancelled)
				return r, nil
			}
			endRetry(err.Error())
			return r, err
		}
		if pr, ok := ev.(llm.ProviderRetry); ok {
			// The provider retries before any event: shown as the turn's own waits
			// are, its cause the failure's class (0031-MADR D4).
			endRetry("")
			retrying = RetryCause(pr.Kind)
			if !t.emit(Retry{Phase: RetryStart, Cause: retrying, Attempt: pr.Attempt, MaxAttempts: pr.MaxAttempts, Delay: pr.Wait,
				RetryAfter: pr.RetryAfter, ServerDirected: pr.ServerDirected, Code: pr.Code, Status: pr.Status}) {
				return r, nil
			}
			continue
		}
		endRetry("")
		r.started = true
		if t.cutWait {
			// The cut call's wait ends at the first event of the call sent
			// again, before the reply starts over (0070-MADR D12 (d)).
			t.cutWait = false
			if !t.emit(Retry{Phase: RetryEnd, Cause: RetryCut}) {
				return r, nil
			}
		}
		switch ev := ev.(type) {
		case llm.TextDelta:
			r.text.WriteString(ev.Text)
			r.shown = r.shown || ev.Text != ""
			if ev.Text != "" && !t.emit(TextDelta{Text: ev.Text}) {
				return r, nil
			}
		case llm.ThinkingDelta:
			r.pending.WriteString(ev.Text)
			if len(ev.ProviderData) > 0 {
				// A delta carrying provider data closes a reasoning block, which
				// is replayed to the provider as it was given.
				r.thinking = append(r.thinking, llm.Content{Type: llm.ContentThinking, Text: r.pending.String(), ProviderData: ev.ProviderData})
				r.pending.Reset()
			}
			r.shown = r.shown || ev.Text != ""
			if ev.Text != "" && !t.emit(ThinkingDelta{Text: ev.Text}) {
				return r, nil
			}
		case llm.ToolCallDone:
			ev.Name = t.repair(ev.Name)
			// The arguments take the form the session file gives back, from
			// here on: the tool, the loop guard and every later request of
			// the turn see what a reload would (0037-MADR D42).
			ev.Args = jsonx.StoredArguments(ev.Args)
			r.calls = append(r.calls, ev)
		case llm.Usage:
			t.usage = addUsage(t.usage, ev)
			r.usage = addUsage(r.usage, ev)
			if !t.emit(Usage{Usage: ev}) {
				return r, nil
			}
		case llm.Warning:
			t.note(ev)
		case llm.Done:
			r.stop = ev.StopReason
			t.cuts, t.same = 0, false // a call that ends ends the run of cut retries (0070-MADR D12 (e))
		}
	}
	endRetry("")
	return r, nil
}

// runTools runs the calls and returns their results as one tool message, in
// call order. Consecutive calls whose tools are tool.Starter are one batch
// (runBatch); any other call runs alone and closes the batch before it
// (0089-MADR A11, BR133). After a cancel, the calls not run get a cancelled
// result, so every call in the history has one.
func (t *turn) runTools(calls []llm.ToolCallDone) (llm.Message, bool) {
	m := llm.Message{Role: llm.RoleTool}
	for i := 0; i < len(calls); {
		if t.ctx.Err() != nil {
			m.Content = append(m.Content, cancelledResults(calls[i:])[0].Content...)
			break
		}
		n := 1
		for t.starts(calls[i]) && i+n < len(calls) && t.starts(calls[i+n]) {
			n++
		}
		var (
			results []ran
			ok      bool
		)
		if t.starts(calls[i]) {
			results, ok = t.runBatch(calls[i : i+n])
		} else {
			var r ran
			r, ok = t.runOne(calls[i])
			results = []ran{r}
		}
		if !ok {
			return m, false
		}
		for k, r := range results {
			if !t.settle(&m, calls[i+k], r, t.halted && k == len(results)-1) {
				return m, false
			}
		}
		if t.halted {
			if rest := cancelledResults(calls[i+len(results):]); len(rest) > 0 {
				m.Content = append(m.Content, rest[0].Content...)
			}
			break
		}
		i += len(results)
	}
	return m, true
}

// starts says c's tool is a tool.Starter, whose consecutive calls are one
// batch (0089-MADR A11, BR133).
func (t *turn) starts(c llm.ToolCallDone) bool {
	_, ok := t.tools[c.Name].(tool.Starter)
	return ok
}

// ran is a call's outcome for the tool message: its result, and the
// permissions family its declined question loads after it (offerGrant).
type ran struct {
	res   tool.Result
	grant []string
}

// runOne runs a call that is no Starter, one after another as every call
// ran before batches: the run's tool-call limit first (0089-MADR H5), then
// the repeated-call question, then the call.
func (t *turn) runOne(c llm.ToolCallDone) (ran, bool) {
	if res, refused, ok := t.overCap(c); refused || !ok {
		return ran{res: res}, ok
	}
	var (
		res tool.Result
		ok  bool
	)
	if t.repeated(c) {
		res, ok = t.stopRepeat(c)
	} else {
		res, ok = t.runTool(c)
	}
	r := ran{res: res, grant: t.grantLoad}
	t.grantLoad = nil
	return r, ok
}

// overCap counts c against Config.MaxToolCalls: a call past it is refused
// with R90's text, its start and end yielded, and the run's closing call
// follows the reply's calls (closeAtCap; 0089-MADR H5, B8).
func (t *turn) overCap(c llm.ToolCallDone) (res tool.Result, refused, ok bool) {
	limit := t.a.cfg.MaxToolCalls
	if limit <= 0 {
		return tool.Result{}, false, true
	}
	t.toolCalls++
	if t.toolCalls <= limit {
		return tool.Result{}, false, true
	}
	t.capped = true
	call := tool.Call{ID: c.ID, Name: c.Name, Args: jsonx.From([]byte(c.Args))}
	var spec tool.Spec
	if tl, known := t.tools[c.Name]; known {
		spec = tl.Spec()
	}
	res = tool.ErrorResult(toolCallLimitText(limit))
	return res, true, t.emit(ToolStart{Call: call, Spec: spec, Title: c.Name}) && t.emit(ToolEnd{Call: call, Result: res})
}

// begun is a batch's call whose Start returned: its wait and halt, and where
// its outcome goes.
type begun struct {
	at   int
	call tool.Call
	spec tool.Spec
	wait func(context.Context) (tool.Result, error)
	halt func()
}

// runBatch runs a batch of Starter calls (0089-MADR A11, A12, T6, BR133,
// BR134). Phase A, on the loop goroutine, in call order: each call's limit,
// its repeated-call question, its start, its permission decision, its
// ToolRun and its Start; a refused start's result is its refusal, and the
// others go on (A12). Then the waits are joined together, each ToolEnd
// yielded as its wait returns, the results kept in call order. A refused
// repeat question ends Phase A: the calls started are still joined, their
// results kept, and the turn ends after the reply (BR134). When the consumer
// stops, in Phase A or the join, each started call's halt is called before
// the waits are joined, and no wait's context is cancelled (T6, MR14). It
// returns the outcomes of the calls it reached, so after a halt or a cancel
// it may return fewer than calls.
func (t *turn) runBatch(calls []llm.ToolCallDone) ([]ran, bool) {
	out := make([]ran, 0, len(calls))
	var live []begun
	ok := true
	for _, c := range calls {
		if t.ctx.Err() != nil {
			break
		}
		if res, refused, k := t.overCap(c); refused || !k {
			out, ok = append(out, ran{res: res}), k
			if !ok {
				break
			}
			continue
		}
		if t.repeated(c) {
			res, run, k := t.askRepeat(c)
			if !k {
				ok = false
				break
			}
			if !run {
				out = append(out, ran{res: res})
				if t.halted {
					break
				}
				continue
			}
		}
		b, res, done, k := t.start(c)
		if !k {
			ok = false
			break
		}
		out = append(out, ran{res: res, grant: t.grantLoad})
		t.grantLoad = nil
		if !done {
			b.at = len(out) - 1
			live = append(live, b)
		}
	}
	return out, t.join(live, out, ok)
}

// start is a Starter call's Phase A: its start, its permission decision,
// its ToolRun, then its Start. done says it ended there, its ToolEnd yielded,
// with res.
func (t *turn) start(c llm.ToolCallDone) (b begun, res tool.Result, done, ok bool) {
	call := tool.Call{ID: c.ID, Name: c.Name, Args: jsonx.From([]byte(c.Args))}
	tl := t.tools[c.Name]
	spec := tl.Spec()
	title := spec.Name
	if d, ok := tl.(tool.Describer); ok {
		title = d.Describe(call, t.env)
	}
	if !t.emit(ToolStart{Call: call, Spec: spec, Title: title}) {
		return begun{}, tool.Result{}, true, false
	}
	env := t.callEnv(call)
	var outside []string
	if cf, ok := tl.(tool.Confined); ok {
		outside = cf.Outside(call, env)
	}
	var subject tool.Subject
	if sj, ok := tl.(tool.Subjecter); ok {
		subject = sj.Subject(call, env)
	}
	if res, denied, grantable := t.approve(call, spec, title, outside, subject); denied {
		if grantable {
			res = t.offerGrant(res)
		}
		return begun{}, res, true, t.emit(ToolEnd{Call: call, Result: res})
	}
	env.AllowOutside = len(outside) > 0
	if !t.emit(ToolRun{Call: call}) {
		return begun{}, tool.Result{}, true, false
	}
	st, isStarter := tl.(tool.Starter)
	if !isStarter { // runTools batches Starter calls alone (starts)
		res = tool.ErrorResult(spec.Name + " cannot start a call")
		return begun{}, res, true, t.emit(ToolEnd{Call: call, Result: res})
	}
	wait, halt, err := st.Start(t.ctx, call, env)
	if err != nil {
		// A refused start's result is its refusal; the batch goes on (A12).
		res = tool.ErrorResult(err.Error())
		if t.ctx.Err() != nil {
			res = tool.ErrorResult(cancelledText)
		}
		return begun{}, res, true, t.emit(ToolEnd{Call: call, Result: res})
	}
	if halt == nil {
		halt = func() {}
	}
	return begun{call: call, spec: spec, wait: wait, halt: halt}, tool.Result{}, false, true
}

// join waits for the started calls together, each wait on a goroutine of
// its own, which yields nothing: each result goes to its outcome, and each
// ToolEnd is yielded on the loop goroutine as its wait returns, since an
// iter.Seq2 yields from its own goroutine only (0089-MADR A11). emitting
// false says the consumer has already stopped. Once it has, each started
// call whose wait has not returned is halted, once, and the waits are still
// joined, with their contexts left as they are (T6, MR14). Every wait has
// returned when join returns.
func (t *turn) join(live []begun, out []ran, emitting bool) bool {
	type end struct {
		k   int
		res tool.Result
	}
	ends := make(chan end, len(live))
	for k, b := range live {
		go func() {
			res, err := b.wait(t.ctx)
			if err != nil {
				res = t.failed(b.spec, err)
			}
			ends <- end{k, res}
		}()
	}
	returned := make([]bool, len(live))
	halted := false
	haltRest := func() {
		if halted {
			return
		}
		halted = true
		for k, b := range live {
			if !returned[k] {
				b.halt()
			}
		}
	}
	if !emitting {
		haltRest()
	}
	for range live {
		e := <-ends
		returned[e.k] = true
		out[live[e.k].at].res = e.res
		if emitting && !t.emit(ToolEnd{Call: live[e.k].call, Result: e.res}) {
			emitting = false
			haltRest()
		}
	}
	return emitting
}

// failed is the result of a call whose Run, Start or wait returned err: the
// cancelled text when the turn was cancelled, else the failure.
func (t *turn) failed(spec tool.Spec, err error) tool.Result {
	if t.ctx.Err() != nil {
		return tool.ErrorResult(cancelledText)
	}
	return tool.ErrorResult(fmt.Sprintf("%s failed: %v", spec.Name, err))
}

// callEnv is the env a call runs with: the turn's, with the deferred tools
// not loaded yet and the call's own progress.
func (t *turn) callEnv(call tool.Call) tool.Env {
	env := t.env
	env.Deferred = t.deferredSpecs()
	if progress := t.a.cfg.Progress; progress != nil {
		env.Progress = func(p tool.Progress) { progress(call, p) }
	}
	return env
}

// settle adds call c's outcome to the tool message m: the count of refused
// arguments, then, for the call a repeat halted, its result alone; else its
// result, the images that follow it (0036-MADR D7, D8), and the loads it
// made, named on it (0012-MADR D16, D18), then the permissions family its
// declined question loads.
func (t *turn) settle(m *llm.Message, c llm.ToolCallDone, r ran, halted bool) bool {
	res := r.res
	if res.BadArguments {
		t.bad, t.badTool = t.bad+1, c.Name
	} else {
		t.bad = 0
	}
	if halted {
		m.Content = append(m.Content, llm.Content{Type: llm.ContentToolResult, ToolCallID: c.ID, ToolName: c.Name, Text: res.Text(), IsError: true})
		return true
	}
	m.Content = append(m.Content, llm.Content{Type: llm.ContentToolResult, ToolCallID: c.ID, ToolName: c.Name, Text: res.Text(), IsError: res.IsError})
	at := len(m.Content) - 1
	// The image follows that call's output (0036-MADR D7, D8).
	if !res.IsError {
		for _, im := range res.Images {
			m.Content = append(m.Content, llm.Content{Type: llm.ContentImage, MediaType: im.MediaType, Data: im.Data})
		}
	}
	// A load is named on the result that made it, and its event names the
	// call, so a later request can replay it (0012-MADR D16, D18).
	loads := func(names []string) bool {
		if len(names) == 0 {
			return true
		}
		m.Content[at].Loads = append(m.Content[at].Loads, names...)
		return t.emit(Loaded{Names: names, CallID: c.ID})
	}
	if len(res.Load) > 0 && !res.IsError && !loads(t.load(res.Load)) {
		return false
	}
	return loads(t.load(r.grant))
}

func (t *turn) runTool(c llm.ToolCallDone) (tool.Result, bool) {
	call := tool.Call{ID: c.ID, Name: c.Name, Args: jsonx.From([]byte(c.Args))}
	tl, known := t.tools[c.Name]
	if !known {
		res := tool.ErrorResult(fmt.Sprintf("there is no tool named %q", c.Name))
		return res, t.emit(ToolStart{Call: call, Title: c.Name}) && t.emit(ToolEnd{Call: call, Result: res})
	}
	// A plain shell file command runs as the native tool, which the rules,
	// limits and journal see (0012-MADR D10).
	var rerouted string
	if r, ok := tl.(tool.Rerouter); ok {
		if nc, ok := r.Reroute(call); ok && t.tools[nc.Name] != nil {
			rerouted = call.Name
			call, tl = nc, t.tools[nc.Name]
		}
	}
	spec := tl.Spec()
	title := spec.Name
	if d, ok := tl.(tool.Describer); ok {
		title = d.Describe(call, t.env)
	}
	if !t.emit(ToolStart{Call: call, Spec: spec, Title: title}) {
		return tool.Result{}, false
	}
	env := t.env
	env.Deferred = t.deferredSpecs()
	if progress := t.a.cfg.Progress; progress != nil {
		env.Progress = func(p tool.Progress) { progress(call, p) }
	}
	env.Rerouted = rerouted
	var outside []string
	if c, ok := tl.(tool.Confined); ok {
		outside = c.Outside(call, env)
	}
	var subject tool.Subject
	if sj, ok := tl.(tool.Subjecter); ok {
		subject = sj.Subject(call, env)
	}
	if res, denied, grantable := t.approve(call, spec, title, outside, subject); denied {
		if grantable {
			res = t.offerGrant(res)
		}
		return res, t.emit(ToolEnd{Call: call, Result: res})
	}
	env.AllowOutside = len(outside) > 0
	if !t.emit(ToolRun{Call: call}) {
		return tool.Result{}, false
	}
	res, err := tl.Run(t.ctx, call, env)
	if err != nil {
		res = tool.ErrorResult(cancelledText)
		if t.ctx.Err() == nil {
			res = tool.ErrorResult(fmt.Sprintf("%s failed: %v", spec.Name, err))
		}
	}
	if rerouted != "" {
		res.Output = tool.TextResult(fmt.Sprintf("%s ran this as gobble's %s tool.\n%s", rerouted, spec.Name, res.Text())).Output
	}
	return res, t.emit(ToolEnd{Call: call, Result: res})
}

// approve asks the policy about every call, with what its rules match: its
// paths or its command, its paths outside the workspace roots, and whether
// its tool is read-only (0005-PLAN F6-2 decisions 3, 4 and 7). It returns
// the result to give the model when the call does not run, and whether the
// person declined a call a grant could cover (F6-5 decision 6). With no
// policy a call runs, and an outside call is refused: there is no one to
// ask.
func (t *turn) approve(call tool.Call, spec tool.Spec, title string, outside []string, subject tool.Subject) (tool.Result, bool, bool) {
	if t.a.cfg.Policy == nil {
		if len(outside) > 0 {
			return tool.ErrorResult(outside[0] + " is outside the workspace (the working directory and the additional directories), and no permission policy can approve it."), true, false
		}
		return tool.Result{}, false, false
	}
	if len(outside) > 0 {
		title += " (outside the workspace)"
	}
	rule := permission.Rule{Tool: spec.Name, Mode: permission.ModeAsk, CallID: call.ID, Title: title, Input: call.Args,
		Outside: outside, ReadOnly: spec.Annotations.ReadOnlyHint}
	switch {
	case len(subject.Paths) > 0:
		rule.Kind, rule.Subjects = permission.SubjectPath, subject.Paths
	case len(subject.Commands) > 0:
		rule.Kind, rule.Subjects, rule.Saves = permission.SubjectCommand, subject.Commands, subject.Saves
	}
	rule.Writes = subject.Writes // the files a shell command writes, for the limits (0037-MADR D3)
	d, err := t.a.cfg.Policy.Decide(t.ctx, rule)
	switch {
	case t.ctx.Err() != nil:
		return tool.ErrorResult(cancelledText), true, false
	case err != nil:
		return tool.ErrorResult(fmt.Sprintf("the permission request failed, so %s did not run: %v", spec.Name, err)), true, false
	case !d.Allow && d.Refusal != "":
		return tool.ErrorResult(d.Refusal), true, false
	case !d.Allow:
		msg := "The user declined this call, so it did not run."
		if d.Reason != "" {
			msg += " " + d.Reason
		}
		return tool.ErrorResult(msg), true, d.Grantable
	}
	return tool.Result{}, false, false
}

// grantNote ends a declined call's result when it loads request_permissions
// (0012-MADR D9; 0005-PLAN F6-5 decision 6).
const grantNote = "request_permissions is now available: call it to ask the user for read or write access to paths, for this turn or this session."

// offerGrant is a declined call's result, ending with grantNote when the
// permissions family is deferred: runTools loads it after the result, as a
// tool_search load is, once.
func (t *turn) offerGrant(res tool.Result) tool.Result {
	i := slices.IndexFunc(t.deferred, func(d tool.Tool) bool { return d.Spec().Family == tool.FamilyPermissions })
	if i < 0 || slices.Contains(t.grantLoad, t.deferred[i].Spec().Name) {
		return res
	}
	t.grantLoad = append(t.grantLoad, t.deferred[i].Spec().Name)
	res.Output = tool.TextResult(res.Text() + " " + grantNote).Output
	return res
}

const cancelledText = "The user cancelled the turn, so this call did not finish."

// The loop's limits (0005-PLAN F5-3): the run of identical calls that asks
// whether the turn may go on (opencode's DOOM_LOOP_THRESHOLD), and the
// consecutive refused arguments that end it (Kilo's
// REPEATED_TOOL_FAILURE_LIMIT).
const (
	repeatLimit = 3
	badLimit    = 3
)

// stoppedText is the result of a repeated call the user stopped.
const stoppedText = "The user stopped this call: the model made the same call 3 times in a row."

// repair is name, or the one tool the turn offers whose name it is but for
// case and surrounding space (Kilo's repair; 0005-PLAN F5-3 decision 2). A
// name that is a tool, or that two tools or none match, is kept.
func (t *turn) repair(name string) string {
	if _, ok := t.tools[name]; ok {
		return name
	}
	want := strings.TrimSpace(name)
	found := ""
	for n := range t.tools {
		if !strings.EqualFold(n, want) {
			continue
		}
		if found != "" {
			return name
		}
		found = n
	}
	return cmp.Or(found, name)
}

// repeated counts c into the turn's run of identical calls, its name and
// arguments, compared as canonical JSON or else as text, equal to the one
// before it; it reports whether the run reached repeatLimit (0005-PLAN
// F5-3 decision 1).
func (t *turn) repeated(c llm.ToolCallDone) bool {
	args := jsontext.Value(c.Args).Clone()
	if args.Canonicalize() != nil {
		args = jsontext.Value(c.Args)
	}
	key := c.Name + "\x00" + string(args)
	if key == t.last {
		t.repeat++
	} else {
		t.last, t.repeat = key, 1
	}
	return t.repeat >= repeatLimit
}

// stopRepeat asks the policy whether a call that ends a run of repeatLimit
// identical calls may go on. Allowed, or with no policy to ask, it runs as
// any call does, and the run starts again. Refused, or when the question
// fails, it does not run, and the turn ends after it (halted).
func (t *turn) stopRepeat(c llm.ToolCallDone) (tool.Result, bool) {
	n := t.repeat
	t.repeat = 0
	if t.a.cfg.Policy == nil {
		return t.runTool(c)
	}
	call := tool.Call{ID: c.ID, Name: c.Name, Args: jsonx.From([]byte(c.Args))}
	title := c.Name
	if tl, ok := t.tools[c.Name]; ok {
		if d, ok := tl.(tool.Describer); ok {
			title = d.Describe(call, t.env)
		}
	}
	d, err := t.a.cfg.Policy.Decide(t.ctx, permission.Rule{Tool: c.Name, Mode: permission.ModeAsk, CallID: c.ID, Title: title,
		Input: call.Args, Repeated: n})
	switch {
	case t.ctx.Err() != nil:
		res := tool.ErrorResult(cancelledText)
		return res, t.emit(ToolStart{Call: call, Title: title}) && t.emit(ToolEnd{Call: call, Result: res})
	case err == nil && d.Allow:
		return t.runTool(c)
	}
	t.halted = true
	res := tool.ErrorResult(stoppedText)
	return res, t.emit(ToolStart{Call: call, Title: title}) && t.emit(ToolEnd{Call: call, Result: res})
}

// askRepeat is stopRepeat's question for a batch's call, which it does not
// run: run says the call goes on to its start. Refused, or when the question
// fails, the call does not run, its events are yielded with res, and the
// turn ends after the reply (halted), the batch's started calls still joined
// (0089-MADR BR134).
func (t *turn) askRepeat(c llm.ToolCallDone) (res tool.Result, run, ok bool) {
	n := t.repeat
	t.repeat = 0
	if t.a.cfg.Policy == nil {
		return tool.Result{}, true, true
	}
	call := tool.Call{ID: c.ID, Name: c.Name, Args: jsonx.From([]byte(c.Args))}
	title := c.Name
	if tl, ok := t.tools[c.Name]; ok {
		if d, ok := tl.(tool.Describer); ok {
			title = d.Describe(call, t.env)
		}
	}
	d, err := t.a.cfg.Policy.Decide(t.ctx, permission.Rule{Tool: c.Name, Mode: permission.ModeAsk, CallID: c.ID, Title: title,
		Input: call.Args, Repeated: n})
	switch {
	case t.ctx.Err() != nil:
		res = tool.ErrorResult(cancelledText)
		return res, false, t.emit(ToolStart{Call: call, Title: title}) && t.emit(ToolEnd{Call: call, Result: res})
	case err == nil && d.Allow:
		return tool.Result{}, true, true
	}
	t.halted = true
	res = tool.ErrorResult(stoppedText)
	return res, false, t.emit(ToolStart{Call: call, Title: title}) && t.emit(ToolEnd{Call: call, Result: res})
}

// toolChoiceNone is llm.Request's ToolChoice for a call whose reply may call
// no tool (0089-MADR H5).
const toolChoiceNone = "none"

// cancelledResults is a tool message answering each call with the
// cancelled result, or nothing when there are no calls.
func cancelledResults(calls []llm.ToolCallDone) []llm.Message {
	if len(calls) == 0 {
		return nil
	}
	m := llm.Message{Role: llm.RoleTool}
	for _, c := range calls {
		m.Content = append(m.Content, llm.Content{Type: llm.ContentToolResult, ToolCallID: c.ID, ToolName: c.Name, Text: cancelledText, IsError: true})
	}
	return []llm.Message{m}
}

func addUsage(a, b llm.Usage) llm.Usage {
	return llm.Usage{
		InputTokens:      a.InputTokens + b.InputTokens,
		OutputTokens:     a.OutputTokens + b.OutputTokens,
		ReasoningTokens:  a.ReasoningTokens + b.ReasoningTokens,
		CacheReadTokens:  a.CacheReadTokens + b.CacheReadTokens,
		CacheWriteTokens: a.CacheWriteTokens + b.CacheWriteTokens,
		Estimated:        a.Estimated || b.Estimated,
	}
}
