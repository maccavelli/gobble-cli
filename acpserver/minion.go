package acpserver

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"runtime/debug"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	acp "github.com/maccavelli/acp-go-sdk2"

	"github.com/maccavelli/gobble-cli/llm/catalog"
	"github.com/maccavelli/gobble-cli/subagent"
	"github.com/maccavelli/gobble-cli/tool"
)

// newRunTree is root's tree of minion runs, one pool per level (O10), made
// with the root at its open, before it is published, with the test hooks
// the Agent was made with (0089-MADR BR33, BR35, BR61a). Its lifetime is
// the root's, from the context of the request that opened it. Its drain hook
// is Agent.drained (0089-MADR L13, L26).
func (a *Agent) newRunTree(ctx context.Context, root *liveSession) *subagent.Tree {
	return subagent.NewRunTree(context.WithoutCancel(ctx), subagent.TreeConfig{Root: string(root.id), PerLevel: a.limits.MaxConcurrent,
		MaxDepth: a.limits.MaxDepth, Hooks: a.treeHooks, Drained: func() { a.drained(root) }})
}

// connFor is root's minionConn, made at its first minion's start or open,
// once, under Agent.mu, with the outer client's files and terminal and
// initializeOn's answer as its negotiation (0089-MADR BR15, BR16, BR61a;
// 0076-MADR R21's offer), and the root's set of minion sessions with it. A
// second start meanwhile takes the first's. It is made only while root is
// the live session of its id: a root that closed meanwhile, or an Agent
// that closed, gets none, refused with A7's text (0076-MADR R331; 0089-MADR
// BR23, BR76). Its context is
// the call's that made it, without its cancel: the entries of the runs a
// close ends are written under it (R137).
func (a *Agent) connFor(ctx context.Context, root *liveSession) (*minionConn, error) {
	a.mu.Lock()
	c := root.minionConn
	a.mu.Unlock()
	if c != nil {
		return c, nil
	}
	caps := a.clientOf(root)
	req := acp.InitializeRequest{ProtocolVersion: acp.ProtocolVersionNumber,
		ClientCapabilities: acp.ClientCapabilities{Fs: caps.Fs, Terminal: caps.Terminal}}
	answer, err := a.initializeOn(ctx, &peer{}, req)
	if err != nil {
		return nil, err
	}
	made := newMinionConn(a, root, acp.Negotiation{Request: req, Response: answer})
	made.ctx = context.WithoutCancel(ctx)
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.sessions[root.id] != root {
		return nil, errSealedParent // A7's text, as the fence refuses (0089-MADR BR76, L4, L11)
	}
	if c := root.minionConn; c != nil { // made by another start meanwhile
		return c, nil
	}
	root.minionConn, root.minions = made, map[acp.SessionId]*liveSession{}
	return made, nil
}

// descendants are the live minion sessions under s, at any depth: those of
// its root's set whose chain of parents reaches s (0076-MADR R356;
// 0089-MADR BR38, BR61a). a.mu is held.
func (a *Agent) descendants(s *liveSession) []*liveSession {
	root := s
	if s.minion != nil {
		root = s.minion.root
	}
	var out []*liveSession
	for _, m := range root.minions {
		for info := m.minion; info != nil; info = info.parent.minion {
			if info.parent == s {
				out = append(out, m)
				break
			}
		}
	}
	return out
}

// ownClose is a minion's own close, on its run goroutine at its Ending, after
// its writes into its parent's file: closeLive's steps with its MCP servers
// kept, which are its root's, through the session's once-guard, so its
// discovery and its title end and its log, sealed, closes (0089-MADR L16,
// L23). Its session stays in its root's set, readable, until its root's
// close or Close (BR55). Its terminals are released after its node's End,
// or by its root's close when that comes first (R21, BR70, BR71).
func (a *Agent) ownClose(ms *liveSession) {
	if ms == nil {
		return
	}
	if err := a.closeOnce(ms, true, time.Time{}); err != nil {
		a.logger.Warn("minion: its own close failed", slog.String("session", string(ms.id)), slog.String("error", err.Error()))
	}
}

var _ subagent.Runner = (*minionTask)(nil)

// Start chooses the minion's session id from the Agent's own source and
// admits its run into its root's tree (R124; 0089-MADR K3, A rows): Phase A,
// on the caller's goroutine, then the run's goroutine, which waits for its
// slot, opens its session directly and runs its turn (B rows). The task it
// is called on is the parent's runner (BR61c): each run gets a minionTask of
// its own, its node's owner. A call whose context has already ended is
// refused with nothing written (A10). The run follows the minion's updates
// until its turn is answered. A foreground start writes its spawn under the
// guard and opens on its run goroutine, so an open that fails ends the run
// failed, not the call (0089-MADR BR19, BR32). A background job (R25) is
// started the same way, its run's context the parent's turn's, so it ends
// with that turn's cancel or release and never with its call (R408); the
// ticket is taken (R425) and the call held at admission (BR54), and a call
// over the level's limit is refused before anything is written (R140, A3).
func (t *minionTask) Start(ctx context.Context, job subagent.Job, progress func(tool.Progress)) (subagent.Run, error) {
	if err := ctx.Err(); err != nil {
		return nil, err // A10: before admission, nothing written
	}
	a := t.a
	id := acp.SessionId(a.newID())
	if progress == nil {
		progress = func(tool.Progress) {} // Env.Progress nil drops it
	}
	if job.Background {
		promptCtx, stopPrompt := context.WithCancel(ctx)
		run := &minionRun{id: id, label: job.Spec.Name, progress: progress, done: make(chan struct{}), changing: map[acp.ToolCallId][]string{},
			background: true, ctx: promptCtx, parent: t.parent, job: job, inbox: a.inboxOf(t.parent), kept: make(chan struct{})}
		c, owner, err := t.admit(ctx, job, run, stopPrompt)
		if err != nil {
			stopPrompt()
			return nil, err // no ticket is taken, and the call fails (R375, A9)
		}
		// admit took the ticket and held the call, with the spawn mark (BR54).
		a.watchTurn(ctx, t.parent) // R464: the turn's cancel starts the runs' one closeWait
		go owner.runBackground(promptCtx, stopPrompt, c)
		return run, nil
	}
	// The prompt's own context: a cancel ends the request, whether the
	// minion's turn has begun or not, as session/cancel alone would not
	// before it begins (R24).
	promptCtx, stopPrompt := context.WithCancel(context.WithoutCancel(ctx))
	run := &minionRun{id: id, label: job.Spec.Name, progress: progress, done: make(chan struct{}), changing: map[acp.ToolCallId][]string{},
		ctx: promptCtx, parent: t.parent, job: job, kept: make(chan struct{})}
	c, owner, err := t.admit(ctx, job, run, stopPrompt)
	if err != nil {
		stopPrompt()
		return nil, err
	}
	limit := closeWait // read here: the goroutine below outlives a test that changes it
	go owner.runForeground(promptCtx, stopPrompt, c, limit)
	return run, nil
}

// admit is a start's Phase A (0089-MADR A rows, A9, A17, BR32, BR33, BR35):
// the run admitted into its root's tree under its parent, A3's, A5's, A7's
// and A8's refusals writing nothing; bound to its node's id in its root's
// holder, its guard held by the binding until the commit; its spawn entry
// written under the guard; then the guard committed, and the run's start made
// whole by started, which marks the spawn on the run with a background run's
// ticket and call (BR54), before the caller's go statement. A spawn append
// that fails drops the guard, so the place is given back, the node removed and
// its done closed, and the call fails with the append's error alone (A9). A
// guard dropped before its commit fails the call too, with no run goroutine
// (BR35), its spawn never marked. Either failure closes the run's done, so a
// close that took the run in that window waits for nothing (A9, L11; BR53).
// run's cancel is made here. The root's tree, made at its open, is its fence:
// a closed root's refuses the start with A7's text, nothing written; then the
// root's minionConn is taken, or made at its first minion (0089-MADR BR61a).
func (t *minionTask) admit(ctx context.Context, job subagent.Job, run *minionRun, stopPrompt context.CancelFunc) (*minionConn, *minionTask, error) {
	a := t.a
	root := t.parent
	if root.minion != nil {
		root = root.minion.root
	}
	parent := "" // the root
	if t.parent.minion != nil {
		parent = string(t.parent.id)
	}
	tree := root.runs
	// A parent whose log is sealed starts nothing: refused as a closing tree
	// refuses, before admission, nothing written (0089-MADR A13, A7).
	if t.parent.sealed.Load() {
		return nil, nil, errSealedParent
	}
	g, err := tree.Admit(subagent.Admission{Parent: parent, ID: string(run.id), Depth: job.Depth})
	if err != nil {
		return nil, nil, err
	}
	c, err := a.connFor(ctx, root)
	if err != nil {
		g.Drop()
		return nil, nil, err
	}
	run.cancel = func() {
		run.mu.Lock()
		run.cancelled = true
		run.mu.Unlock()
		c.cancelQuestions(run.id) // its questions answered cancelled at once (R127)
		stopPrompt()
	}
	run.mu.Lock()
	run.guard = g
	run.mu.Unlock()
	if c.track(run) { // bound after its root's close stopped the runs: stopped now (0089-MADR L4, L11)
		run.stopByClose()
	}
	if hook := a.beforeEntry; hook != nil {
		hook(run.id)
	}
	err = a.writeSpawnAt(ctx, t.parent, job, run.id)
	if hook := a.afterEntry; hook != nil {
		hook(run.id)
	}
	if err != nil {
		c.untrack(run.id) // the binding gone before Guard.Drop (BR71)
		c.releaseTerminals(ctx, run.id)
		g.Drop()
		run.finish()
		return nil, nil, err
	}
	n := g.Commit()
	run.mu.Lock()
	run.guard, run.node = nil, n
	run.mu.Unlock()
	if n == nil {
		c.untrack(run.id)
		c.releaseTerminals(ctx, run.id)
		run.finish()
		return nil, nil, fmt.Errorf("minion: the start of %s was dropped before its run began", run.id)
	}
	run.started(a, job)
	return c, &minionTask{a: a, parent: t.parent, run: run, tree: tree, node: n, conn: c}, nil
}

// runForeground is a foreground run's goroutine, its node's one owner
// (0089-MADR BR32, BR34): its slot, its session's open, its turn on a short
// turn goroutine of its own (BR17), whose panic comes back as the turn's
// result (BR18), then its Ending: the node's move, the roll-up and end
// through the claim's one writer (R416, kept until P5c), its own close (L16,
// L23), the test hook afterEndWritten (BR55), and the node's End, which
// gives its place back. Past R375's bound the run writes its end and closes
// done while its turn runs on, `stopping` by its mark (R465); its own close
// and its node's end, which returns its place, come only once that turn has
// ended, never at the bound (BR34). A run whose turn released ends its node
// before done closes, so the next start finds the place free. A run stopped
// before it opens ends without opening (L11). A panic on the run goroutine
// itself ends it failed "internal error", writing only the entries its
// written set lacks (B14, B30, BR18, BR29).
func (t *minionTask) runForeground(ctx context.Context, stop context.CancelFunc, c *minionConn, limit time.Duration) {
	a, run := t.a, t.run
	quiet := context.WithoutCancel(ctx)
	var ms *liveSession
	nodeEnded := false
	defer stop()
	defer c.releaseTerminals(quiet, run.id) // after the node's End, whose untrack came first (BR71)
	defer func() {
		if v := recover(); v != nil {
			o := t.panicked(v, debug.Stack())
			t.toEnding(subagent.Panicked)
			t.setOutcome(t.endForeground(quiet, ms, o, true))
			if !nodeEnded {
				a.ownClose(ms)
				t.endNode(subagent.Panicked)
			}
			run.finish()
		}
	}()
	// ended is the run's tail once its end is written: its own close, the
	// test hook, then its node's End.
	ended := func() {
		a.ownClose(ms)
		if hook := a.afterEndWritten; hook != nil {
			hook(run)
		}
		t.endNode(subagent.EndWritten)
		nodeEnded = true
	}
	// endEarly ends a run that never ran its turn, on in: its slot wait, a
	// stop before its open, or its open ended it, with a roll-up of nothing
	// (B2, B4, BR32, L11).
	endEarly := func(in subagent.Input, err error) {
		t.toEnding(in)
		t.setOutcome(t.endForeground(quiet, nil, run.outcomeOf(err), false))
		ended()
		run.finish()
	}
	if err := t.tree.WaitSlot(ctx, t.node); err != nil {
		endEarly(subagent.Cancelled, err) // a queued run cancelled: it never opens (B2)
		return
	}
	if run.isCancelled() { // stopped before its open, a close's stop among them: it never opens (L11)
		endEarly(subagent.Cancelled, context.Cause(ctx))
		return
	}
	opened, err := a.openMinion(ctx, run.parent, run.job, run.id)
	if err != nil {
		endEarly(t.openInput(), err)
		return
	}
	ms = opened
	t.move(subagent.Opened)
	// Sealed as it binds when a close abandoned it while opening (BR77).
	run.bind(a, ms)
	claims := a.claimsOf(ms) // the turns it had claimed before this run (R388)
	resp, err := t.foregroundTurn(ctx, ms, run.job.Request.Prompt)
	if _, ok := errors.AsType[*turnPanic](err); ok {
		t.setOutcome(t.failed())
	} else {
		run.settle(resp, err)
	}
	// Its roll-up and end, once its turn has released, before the call's
	// result (R375), by the one writer of its end (R416): an expiry that
	// claimed it has written it.
	released := a.waitTurn(ms, claims, limit)
	if !released {
		run.mark() // R465: stopping from the bound until its turn's real end
	}
	in := subagent.TurnReturned
	if run.isCancelled() {
		in = subagent.Cancelled
	}
	t.toEnding(in)
	t.setOutcome(t.endForeground(quiet, ms, run.Outcome(), !released))
	if released {
		ended()
		run.finish()
		return
	}
	run.finish()              // at the bound: the call returns
	a.waitTurn(ms, claims, 0) // tracked, its place and terminals held, until its turn releases (R465, R21; BR34)
	ended()
}

// Usable is every model of every usable provider the run offers, each
// with what its catalog row says, the parent's own marked; every one can
// call tools until P8's discovery gives a source (R291, R344).
func (t *minionTask) Usable(context.Context) []subagent.Choice {
	a, s := t.a, t.parent
	model, _ := a.choices(s)
	provider := a.provOf(s)
	var out []subagent.Choice
	for _, p := range a.models().providerList() {
		if !p.State.Usable() {
			continue
		}
		for _, m := range p.Models {
			info := a.modelOf(s, p.ID, m)
			out = append(out, subagent.Choice{Ref: subagent.Ref{Provider: p.ID, Model: m}, Window: info.ContextWindow,
				MaxOutput: info.MaxTokens, Cost: info.Cost, Priced: info.Priced, Levels: catalog.Levels(info),
				Parent: p.ID == provider && m == model, Tools: true})
		}
	}
	return out
}

// minionDefaults are s's sources below a minion call and its definition,
// read now: its subagents.* settings, its model and level at this spawn
// (R132), every configured provider with its state (R290, R303), and
// smallModel (R292).
func (a *Agent) minionDefaults(s *liveSession) subagent.Defaults {
	model, think := a.choices(s)
	d := subagent.Defaults{Setting: s.subagents.Model, Allowed: s.subagents.Models, ProjectAllowed: s.subagents.ProjectModels,
		Parent: subagent.Ref{Provider: a.provOf(s), Model: model}, ParentThinking: think, States: map[string]string{}}
	for _, p := range a.models().providerList() {
		d.States[p.ID] = string(p.State)
	}
	if a.titles.Model != "" {
		d.Small = a.titles.ProviderID + "/" + a.titles.Model
	}
	return d
}

// withMinionTool is tools with s's minion tool after them when s is a root
// and subagents.enabled, under the test switch until P12 offers it
// (0076-MADR R341, R17).
func (a *Agent) withMinionTool(s *liveSession, tools []tool.Tool) []tool.Tool {
	if a.offerMinions && s.minion == nil && s.subagents.Enabled {
		return append(tools, a.minionTool(s))
	}
	return tools
}

// minionTool is s's minion tool: its runner, its session's defaults and
// tools, read at each call (R345), offered as a direct tool when the
// Agent's test switch is on (R341).
func (a *Agent) minionTool(s *liveSession) tool.Tool {
	o := subagent.Options{MaxConcurrent: a.limits.MaxConcurrent, MaxToolCalls: s.subagents.MaxToolCalls, MaxDepth: a.limits.MaxDepth,
		TasksPerMinion: s.subagents.TasksPerMinion,
		Defaults:       func() subagent.Defaults { return a.minionDefaults(s) },
		Tools:          func(ctx context.Context, spec subagent.Spec) ([]string, error) { return a.minionTools(ctx, s, spec) }}
	return offered{subagent.NewTool(&minionTask{a: a, parent: s}, &subagent.Registry{}, o)}
}

// offered is a hidden tool offered as a direct one: the minion tool under
// the test switch, before P12 offers it (R341, R142).
type offered struct{ tool.Tool }

func (t offered) Spec() tool.Spec {
	s := t.Tool.Spec()
	s.Exposure = tool.ExposureDirect
	return s
}

// Subject and Describe pass on the tool's own: the rules match a minion
// call by its agent, and its question is titled by it (0076-MADR R50).
func (t offered) Subject(call tool.Call, env tool.Env) tool.Subject {
	if s, ok := t.Tool.(tool.Subjecter); ok {
		return s.Subject(call, env)
	}
	return tool.Subject{}
}

func (t offered) Describe(call tool.Call, env tool.Env) string {
	if d, ok := t.Tool.(tool.Describer); ok {
		return d.Describe(call, env)
	}
	return ""
}

// minionRun is a started minion: it follows the minion's updates for its
// report and progress, and ends when its prompt is answered (R24, R58,
// R151).
type minionRun struct {
	id       acp.SessionId
	label    string // the definition's name, its progress's title
	progress func(tool.Progress)
	cancel   func()
	done     chan struct{}

	mu      sync.Mutex
	text    string // after the last tool call
	lines   []string
	calls   int
	touched []string
	// changing are the files each running changing call names, until it
	// ends.
	changing map[acp.ToolCallId][]string
	// cancelled says Cancel was called: an answer cut short by it is the
	// run's cancel, not its failure (R24).
	cancelled bool
	// closed says its root's close stopped it (CauseClose or CauseExit): it
	// ends interrupted, whatever its turn answered (0089-MADR L2, B13, DF3).
	closed  bool
	outcome subagent.Outcome

	// A background run's (0076-MADR R25, R425): its parent, job and inbox
	// ticket, which the run keeps from Start to the claim of its end; the
	// parent's turn's updates and the id of its call, which stays open until
	// the report (R91); and its session, once opened. claimed is set by the
	// one writer of the run's end (R416).
	background bool
	ctx        context.Context // the run's prompt's: a background run's is its parent's turn's, cancelled with it (R408)
	parent     *liveSession
	job        subagent.Job
	inbox      *subagent.Inbox
	ticket     subagent.Ticket
	out        *updates
	callID     acp.ToolCallId
	claimed    atomic.Bool
	// marked says a claimant other than the run's own goroutine wrote its end
	// while its turn may still run, or a foreground run's goroutine passed
	// R375's bound: the run shows `stopping` while it is tracked (R447, R465).
	// The goroutine's own claim never sets it.
	marked     atomic.Bool
	finishOnce sync.Once
	session    *liveSession // under mu; nil until the minion's session opens
	// abandoned says a close's deadline abandoned the run (abandon); under
	// mu, so its session is sealed as it is bound (0089-MADR BR77).
	abandoned bool
	// guard is the run's admission until its commit, which the binding holds
	// so that a test hook can drop it (0089-MADR BR35); under mu, nil after.
	// A run's place returns only at its node's End, never at a claim or at
	// R375's bound (BR34).
	guard *subagent.Guard
	// node is the run's node in its root's tree once committed; under mu.
	node *subagent.Node
	// spawned says the run's spawn entry is in its parent's file and its start
	// is whole, its ticket and call set with it (0089-MADR BR54); a claim
	// writes nothing for a run without it (BR53); under mu.
	spawned bool
	// claimSpend is the spend of the roll-up a claimant other than the run's
	// goroutine wrote, which the goroutine reports at its node's end; under
	// mu, and set once, before kept closes (0089-MADR BR50).
	claimSpend subagent.Spend
	kept       chan struct{}
}

// spawnWritten says the run's spawn entry is in its parent's file
// (0089-MADR BR53).
func (r *minionRun) spawnWritten() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.spawned
}

// started makes the run claimable once its start is whole (0089-MADR BR54):
// a background run's inbox ticket taken (R425) and its parent's call held
// (R91), then those and the mark that its spawn entry is written (BR53) set
// in one section of the run's lock. A claimant reads the mark under that lock
// (spawnWritten) before it reads the ticket or the call, so one that sees the
// mark sees both, and none finishes a zero ticket.
func (r *minionRun) started(a *Agent, job subagent.Job) {
	var (
		ticket subagent.Ticket
		out    *updates
		callID acp.ToolCallId
	)
	if r.background {
		ticket = r.inbox.Started(string(r.id))
		if o := a.outOf(r.parent); o != nil && job.ParentCall != "" {
			out, callID = o, acp.ToolCallId(job.ParentCall)
			out.hold(callID)
		}
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.ticket, r.out, r.callID = ticket, out, callID
	r.spawned = true
}

// keepSpend keeps s, the spend of the roll-up a claimant wrote, for the run's
// node's end, then closes kept; the claimant calls it once (0089-MADR BR50).
func (r *minionRun) keepSpend(s subagent.Spend) {
	r.mu.Lock()
	r.claimSpend = s
	r.mu.Unlock()
	close(r.kept)
}

// keptSpend waits until a claimant has kept its roll-up's spend, and returns
// it (0089-MADR BR50).
func (r *minionRun) keptSpend() subagent.Spend {
	<-r.kept
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.claimSpend
}

// endUnwritten says the run's end is not yet written, read from its node's
// written set in tree (0089-MADR E6, BR45).
func (r *minionRun) endUnwritten(tree *subagent.Tree) bool {
	r.mu.Lock()
	n := r.node
	r.mu.Unlock()
	return n == nil || tree.Written(n)&subagent.WrittenEnd == 0
}

// isCancelled says the run's cancel was called, or its prompt's context has
// ended.
func (r *minionRun) isCancelled() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.cancelled || r.ctx.Err() != nil
}

var _ subagent.Run = (*minionRun)(nil)

// stopByClose is a root close's stop of the run, through its binding: the
// close's cause kept, so the run ends interrupted, then its cancel (0089-MADR
// L2, L11, B13, DF3). Node.Signal, which carries the cause on the node, is
// P5c's (BR67).
func (r *minionRun) stopByClose() {
	r.mu.Lock()
	r.closed = true
	r.mu.Unlock()
	r.Cancel()
}

// errSealedParent is a start's refusal when its parent's log is sealed, in
// A7's words (0089-MADR A13; subagent's refusal of a closing tree).
const errSealedParent = reportLine("The session is closing; no minion can start.")

// mark makes the run `stopping` while it is tracked (R447).
func (r *minionRun) mark() { r.marked.Store(true) }

func (r *minionRun) Session() string           { return string(r.id) }
func (r *minionRun) Done() <-chan struct{}     { return r.done }
func (r *minionRun) Cancel()                   { r.cancel() }
func (r *minionRun) Outcome() subagent.Outcome { r.mu.Lock(); defer r.mu.Unlock(); return r.outcome }

// step is a minion tool call's start: the text so far is no report, the
// call's title is a line of the parent's progress, the last five kept,
// and a changing call's files wait for it to complete (R24, R58).
func (r *minionRun) step(id acp.ToolCallId, title string, kind acp.ToolKind, locs []acp.ToolCallLocation) {
	r.mu.Lock()
	r.text = ""
	r.calls++
	r.lines = append(r.lines, title)
	if len(r.lines) > maxProgressLines {
		r.lines = r.lines[len(r.lines)-maxProgressLines:]
	}
	if slices.Contains(changing, kind) {
		for _, l := range locs {
			r.changing[id] = append(r.changing[id], l.Path)
		}
	}
	p := tool.Progress{Title: r.label, Lines: slices.Clone(r.lines), Session: string(r.id)}
	r.mu.Unlock()
	r.progress(p)
}

// ended is a minion tool call's last status: a completed changing call's
// files are the minion's, once each; a failed or refused one changed none
// (R24).
func (r *minionRun) ended(id acp.ToolCallId, status acp.ToolCallStatus) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if status == acp.ToolCallStatusCompleted {
		for _, p := range r.changing[id] {
			if !slices.Contains(r.touched, p) {
				r.touched = append(r.touched, p)
			}
		}
	}
	delete(r.changing, id)
}

// say adds the minion's reply text.
func (r *minionRun) say(text string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.text += text
}

// The status lines a run's end adds (R151).
const cutAtLimit = "The reply was cut at the model's output limit."

// reportLine is an error that is a report's status line, a sentence as
// R151 words it.
type reportLine string

func (e reportLine) Error() string { return string(e) }

const errRefused = reportLine("The model refused to continue.")

// statusCancelled is a cancelled minion's status (R24).
const statusCancelled subagent.Status = "cancelled"

// statusFailed is a failed minion's status (R24).
const statusFailed subagent.Status = "failed"

// cutReply is a reply cut at the output limit: its text, then the cut line,
// which stands alone when the reply had no text (R349).
func cutReply(text string) string {
	if text = strings.TrimRight(text, "\n"); text == "" {
		return cutAtLimit
	}
	return text + "\n" + cutAtLimit
}

// settle sets the run's outcome from its prompt's answer, mapped as R151
// maps a minion's end to R24's statuses; the run's goroutine closes done
// once its roll-up is written (R375).
func (r *minionRun) settle(resp acp.PromptResponse, err error) {
	r.mu.Lock()
	o := subagent.Outcome{Session: string(r.id), Text: r.text, ToolCalls: r.calls, Touched: slices.Clone(r.touched)}
	switch {
	case r.closed:
		o.Status = statusInterrupted
	case err != nil && r.cancelled:
		o.Status = statusCancelled
	case err != nil:
		o.Status, o.Err = statusFailed, err
	case resp.StopReason == acp.StopReasonMaxTokens:
		o.Status, o.Text = "completed", cutReply(o.Text)
	case resp.StopReason == acp.StopReasonRefusal:
		o.Status, o.Err = statusFailed, errRefused
	case resp.StopReason == acp.StopReasonCancelled:
		o.Status = statusCancelled
	case resp.StopReason == acp.StopReasonMaxTurnRequests:
		o.Status = "limited"
	default:
		o.Status = "completed"
	}
	r.outcome = o
	r.mu.Unlock()
}
