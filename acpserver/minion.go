package acpserver

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"maps"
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

// minionLink is a root session's minion holder, with no connection: its
// minions, at both depths, are opened and run directly (0089-MADR K3; P3
// keeps 0076's close mechanism on it until P5). It holds the root's one
// minionConn, which every minion's peer carries (BR15, BR16), and the run
// registry. It is made at the root's first minion, only while the root is
// live, and closed with the root, or with the Agent (0076-MADR R331; BR23).
// It keeps each minion session it opened, at both depths, by id, from its
// open until closeMinion, the root's close or the Agent's closes it; those
// sessions are not in the Agent's sessions (0089-MADR BR38). Its root's
// tree, the root's runs, is made with it: each run is a node of it, and the
// client's run set binds a node's id to its run (BR33).
type minionLink struct {
	root    *liveSession
	client  *minionConn                    // the root's minions' client side, which follows each run
	minions map[acp.SessionId]*liveSession // under the Agent's mu
	// ctx is the context of the call that made the holder, without its cancel:
	// the entries of the runs a close ends are written under it (R137).
	ctx context.Context
}

// linkFor is root's holder, made at its first minion with its minionConn,
// whose negotiation is the outer client's files and terminal with
// initializeOn's answer (0089-MADR BR15; 0076-MADR R21's offer). It is made,
// and kept in the links map, only while root is the live session of its
// id: a root that closed meanwhile, or an Agent that closed, gets none, and
// its start fails with nothing written (0076-MADR R331; 0089-MADR BR23).
func (a *Agent) linkFor(ctx context.Context, root *liveSession) (*minionLink, error) {
	a.mu.Lock()
	l := a.links[root.id]
	a.mu.Unlock()
	if l != nil {
		return l, nil
	}
	caps := a.clientOf(root)
	req := acp.InitializeRequest{ProtocolVersion: acp.ProtocolVersionNumber,
		ClientCapabilities: acp.ClientCapabilities{Fs: caps.Fs, Terminal: caps.Terminal}}
	answer, err := a.initializeOn(ctx, &peer{}, req)
	if err != nil {
		return nil, err
	}
	kept := context.WithoutCancel(ctx)
	made := &minionLink{root: root, client: newMinionConn(a, root, acp.Negotiation{Request: req, Response: answer}),
		minions: map[acp.SessionId]*liveSession{}, ctx: kept}
	// The root's tree, one pool per level (O10), made with its holder and its
	// test hooks (0089-MADR BR33, BR35).
	tree := subagent.NewRunTree(kept, subagent.TreeConfig{Root: string(root.id), PerLevel: a.limits.MaxConcurrent,
		MaxDepth: a.limits.MaxDepth, Hooks: a.treeHooks})
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.sessions[root.id] != root {
		return nil, fmt.Errorf("minion: root %s closed", root.id)
	}
	if l := a.links[root.id]; l != nil { // made by another start meanwhile
		return l, nil
	}
	root.runs = tree
	a.links[root.id] = made
	return made, nil
}

// closeLinkBy closes root's holder, if it has one, and its minion sessions
// within the close's one deadline dl, which a session/close shares with its
// wait for the root's own turn (R421): each run's entries written first
// (endRuns, R137), every run the holder still tracks, queued ones included,
// cancelled and waited for within dl, and the entries of those that have not
// ended written, deepest first (R137, R429); then each minion's running turn
// cancelled and waited for, then each session as session/close closes one
// (0076-MADR R331). root is out of the sessions map already, so a minion or
// holder still being made is not published after this sweep. It returns the
// minions' turns that did not release (R337, R365). closeLink, its
// closeWait-bounded form, went with its last caller, an X1 leg (0089-MADR
// BR22).
func (a *Agent) closeLinkBy(ctx context.Context, root *liveSession, dl *deadline) ([]leftTurn, error) {
	a.mu.Lock()
	l := a.links[root.id]
	delete(a.links, root.id)
	var minions []*liveSession
	if l != nil { // its holder's minions, at both depths (0089-MADR BR38)
		minions = slices.Collect(maps.Values(l.minions))
		clear(l.minions)
	}
	earlier := root.leftTurns // left by a minion's close, or its parent's, before this one (R365)
	root.leftTurns = nil
	a.mu.Unlock()
	if l != nil {
		a.endRuns(ctx, l, dl)
	}
	left := slices.Concat(running(earlier), a.endTurns(minions, dl))
	var errs []error
	if l != nil {
		for _, s := range minions {
			l.client.releaseTerminals(ctx, s.id) // R21
		}
	}
	for _, s := range minions {
		errs = append(errs, a.closeLive(s))
	}
	return left, errors.Join(errs...)
}

// closeChildren closes parent's own minions, a closing minion's, as
// closeLinkBy closes a root's: their turns ended, then their sessions
// (0076-MADR R335). Each running turn is kept on the root as its minion
// leaves the map, so a root close during the wait sees it (R365, MADR
// Amendment 36).
func (a *Agent) closeChildren(ctx context.Context, parent *liveSession) error {
	a.mu.Lock()
	root := parent.minion.root
	var kids []*liveSession
	if l := a.links[root.id]; l != nil { // out of its root's holder (0089-MADR BR38)
		for id, m := range l.minions {
			if m.minion.parent == parent {
				kids = append(kids, m)
				delete(l.minions, id)
			}
		}
	}
	root.leftTurns = running(root.leftTurns) // those ended are no longer waited for (R365)
	for _, s := range kids {
		if s.idle != nil {
			root.leftTurns = append(root.leftTurns, leftTurn{s.id, s.idle})
		}
	}
	a.mu.Unlock()
	dl := newDeadline(closeWait)
	defer dl.stop()
	a.endTurns(kids, dl)
	var errs []error
	for _, s := range kids {
		a.releaseMinionTerminals(ctx, s)
		errs = append(errs, a.closeLive(s))
	}
	return errors.Join(errs...)
}

// releaseMinionTerminals releases the client terminals minion s left, through
// its root's holder's minionConn (R21).
func (a *Agent) releaseMinionTerminals(ctx context.Context, s *liveSession) {
	if s.minion == nil {
		return
	}
	a.mu.Lock()
	l := a.links[s.minion.root.id]
	a.mu.Unlock()
	if l != nil {
		l.client.releaseTerminals(ctx, s.id)
	}
}

// descendants are the live minion sessions under s, at any depth: those of
// its root's holder whose chain of parents reaches s (0076-MADR R356;
// 0089-MADR BR38). a.mu is held.
func (a *Agent) descendants(s *liveSession) []*liveSession {
	root := s
	if s.minion != nil {
		root = s.minion.root
	}
	l := a.links[root.id]
	if l == nil {
		return nil
	}
	var out []*liveSession
	for _, m := range l.minions {
		for info := m.minion; info != nil; info = info.parent.minion {
			if info.parent == s {
				out = append(out, m)
				break
			}
		}
	}
	return out
}

// leftTurn is a minion's turn that did not release within closeWait: its
// session, and its idle channel, closed when the turn ends (0076-MADR
// R337, R365).
type leftTurn struct {
	id   acp.SessionId
	idle chan struct{}
}

// endTurns cancels each minion's running turn and waits for it to release,
// within the close's one deadline dl (0076-MADR R421), as session/close
// waits, so the root's close, or the Agent's, neither stalls on a minion's
// turn nor closes its log under it (0076-MADR R331). It returns the turns
// still running, each named in a warning (R337).
func (a *Agent) endTurns(sessions []*liveSession, dl *deadline) []leftTurn {
	var turns []leftTurn
	a.mu.Lock()
	for _, s := range sessions {
		if s.minion != nil && s.cancel != nil {
			s.cancel()
			turns = append(turns, leftTurn{s.id, s.idle})
		}
	}
	a.mu.Unlock()
wait:
	for _, r := range turns {
		select {
		case <-r.idle:
		case <-dl.c:
			break wait
		}
	}
	var left []leftTurn
	for _, r := range turns {
		select {
		case <-r.idle:
		default:
			a.logger.Warn("minion: a closing minion's turn did not release in time; closing its log",
				slog.String("session", string(r.id)), slog.Duration("waited", closeWait))
			left = append(left, r)
		}
	}
	return left
}

// running are the turns among turns that have not ended: one left earlier
// that has since ended keeps no server open (0076-MADR R365, Q113).
func running(turns []leftTurn) []leftTurn {
	var out []leftTurn
	for _, r := range turns {
		select {
		case <-r.idle:
		default:
			out = append(out, r)
		}
	}
	return out
}

// deferredMCP is a closed root's MCP servers, kept open for its minions'
// turns that outlived the root's close; stop ends the wait when the Agent
// closes them first (0076-MADR R365).
type deferredMCP struct {
	l    *liveMCP
	stop chan struct{}
	once sync.Once
}

// deferMCP keeps a closing root's MCP servers open until each turn in left
// has ended, then closes them, each such minion named in a warning, and
// says whether it kept them; with none left, the root's close closes them
// (0076-MADR R365). The Agent's close closes any still waiting.
func (a *Agent) deferMCP(root *liveSession, left []leftTurn) bool {
	if len(left) == 0 || root.mcp == nil || root.mcp.shared {
		return false
	}
	d := &deferredMCP{l: root.mcp, stop: make(chan struct{})}
	a.mu.Lock()
	if a.closed { // the Agent's sweep is over: the root's close closes them
		a.mu.Unlock()
		return false
	}
	if a.deferred == nil {
		a.deferred = map[*deferredMCP]bool{}
	}
	a.deferred[d] = true
	a.mu.Unlock()
	for _, r := range left {
		a.logger.Warn("minion: the root's MCP servers stay open until this minion's turn ends",
			slog.String("session", string(r.id)), slog.String("root", string(root.id)))
	}
	go func() {
		for _, r := range left {
			select {
			case <-r.idle:
			case <-d.stop:
				return
			}
		}
		a.mu.Lock()
		delete(a.deferred, d)
		a.mu.Unlock()
		a.closeDeferred(d)
	}()
	return true
}

// closeDeferred closes d's servers, once, and ends its wait.
func (a *Agent) closeDeferred(d *deferredMCP) {
	d.once.Do(func() {
		close(d.stop)
		a.closeMCP(d.l)
	})
}

// minionRunner is subagent.Runner for one parent session: it starts each
// minion under the parent's root's holder, opened and run directly
// (0089-MADR K3).
type minionRunner struct {
	a      *Agent
	parent *liveSession
}

var _ subagent.Runner = (*minionRunner)(nil)

// Start chooses the minion's session id from the Agent's own source and
// admits its run into its root's tree (R124; 0089-MADR K3, A rows): Phase A,
// on the caller's goroutine, then the run's goroutine, which waits for its
// slot, opens its session directly and runs its turn (B rows). A call whose
// context has already ended is refused with nothing written (A10). The run
// follows the minion's updates until its turn is answered. A foreground
// start writes its spawn under the guard and opens on its run goroutine, so
// an open that fails ends the run failed, not the call (0089-MADR BR19,
// BR32).
func (r *minionRunner) Start(ctx context.Context, job subagent.Job, progress func(tool.Progress)) (subagent.Run, error) {
	if err := ctx.Err(); err != nil {
		return nil, err // A10: before admission, nothing written
	}
	if job.Background {
		return r.startBackground(ctx, job, progress)
	}
	a := r.a
	id := acp.SessionId(a.newID())
	if progress == nil {
		progress = func(tool.Progress) {} // Env.Progress nil drops it
	}
	// The prompt's own context: a cancel ends the request, whether the
	// minion's turn has begun or not, as session/cancel alone would not
	// before it begins (R24).
	promptCtx, stopPrompt := context.WithCancel(context.WithoutCancel(ctx))
	run := &minionRun{id: id, label: job.Spec.Name, progress: progress, done: make(chan struct{}), changing: map[acp.ToolCallId][]string{},
		ctx: promptCtx, parent: r.parent, job: job, kept: make(chan struct{})}
	l, t, err := r.admit(ctx, job, run, stopPrompt)
	if err != nil {
		stopPrompt()
		return nil, err
	}
	limit := closeWait // read here: the goroutine below outlives a test that changes it
	go t.runForeground(promptCtx, stopPrompt, l, limit)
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
// run's cancel is made here.
func (r *minionRunner) admit(ctx context.Context, job subagent.Job, run *minionRun, stopPrompt context.CancelFunc) (*minionLink, *minionTask, error) {
	a := r.a
	root := r.parent
	if root.minion != nil {
		root = root.minion.root
	}
	l, err := a.linkFor(ctx, root)
	if err != nil {
		return nil, nil, err
	}
	parent := "" // the root
	if r.parent.minion != nil {
		parent = string(r.parent.id)
	}
	tree := root.runs
	g, err := tree.Admit(subagent.Admission{Parent: parent, ID: string(run.id), Depth: job.Depth})
	if err != nil {
		return nil, nil, err
	}
	run.cancel = func() {
		run.mu.Lock()
		run.cancelled = true
		run.mu.Unlock()
		l.client.cancelQuestions(run.id) // its questions answered cancelled at once (R127)
		stopPrompt()
	}
	run.mu.Lock()
	run.guard = g
	run.mu.Unlock()
	l.client.track(run)
	if err := a.writeSpawnAt(ctx, r.parent, job, run.id); err != nil {
		l.client.untrack(ctx, run.id)
		g.Drop()
		run.finish()
		return nil, nil, err
	}
	n := g.Commit()
	run.mu.Lock()
	run.guard, run.node = nil, n
	run.mu.Unlock()
	if n == nil {
		l.client.untrack(ctx, run.id)
		run.finish()
		return nil, nil, fmt.Errorf("minion: the start of %s was dropped before its run began", run.id)
	}
	run.started(a, job)
	return l, &minionTask{a: a, run: run, tree: tree, node: n}, nil
}

// runForeground is a foreground run's goroutine, its node's one owner
// (0089-MADR BR32, BR34): its slot, its session's open, its turn on a short
// turn goroutine of its own (BR17), whose panic comes back as the turn's
// result (BR18), then its Ending: the node's move, the roll-up and end
// through the claim's one writer (R416, kept until P5), and the node's End,
// which gives its place back. Past R375's bound the run writes its end and
// closes done while its turn runs on, `stopping` by its mark (R465); its
// node ends, and its place returns, only once that turn has ended, never at
// the bound (BR34). A run whose turn released ends its node before done
// closes, so the next start finds the place free. A panic on the run
// goroutine itself ends it failed "internal error", writing only the entries
// its written set lacks (B14, B30, BR18, BR29).
func (t *minionTask) runForeground(ctx context.Context, stop context.CancelFunc, l *minionLink, limit time.Duration) {
	a, run := t.a, t.run
	quiet := context.WithoutCancel(ctx)
	var ms *liveSession
	nodeEnded := false
	defer stop()
	defer l.client.untrack(quiet, run.id)
	defer func() {
		if v := recover(); v != nil {
			o := t.panicked(v, debug.Stack())
			t.toEnding(subagent.Panicked)
			t.setOutcome(t.endForeground(quiet, ms, o, true))
			if !nodeEnded {
				t.endNode(subagent.Panicked)
			}
			run.finish()
		}
	}()
	// endEarly ends a run that never ran its turn, on in: its slot wait or
	// its open ended it, with a roll-up of nothing (B2, B4, BR32).
	endEarly := func(in subagent.Input, err error) {
		t.toEnding(in)
		t.setOutcome(t.endForeground(quiet, nil, run.outcomeOf(err), false))
		t.endNode(subagent.EndWritten)
		nodeEnded = true
		run.finish()
	}
	if err := t.tree.WaitSlot(ctx, t.node); err != nil {
		endEarly(subagent.Cancelled, err) // a queued run cancelled: it never opens (B2)
		return
	}
	opened, err := a.openMinion(ctx, run.parent, run.job, run.id)
	if err != nil {
		endEarly(t.openInput(), err)
		return
	}
	ms = opened
	t.move(subagent.Opened)
	run.mu.Lock()
	run.session = ms
	run.mu.Unlock()
	claims := a.claimsOf(ms) // the turns it had claimed before this run (R388)
	resp, err := t.foregroundTurn(ctx, ms, run.job.Request.Prompt)
	if _, ok := errors.AsType[*turnPanic](err); ok {
		t.setOutcome(t.failed())
	} else {
		run.settle(resp, err)
	}
	// Its roll-up and end, once its turn has released, before the call's
	// result (R375), by the one writer of its end (R416): a close that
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
	if hook := a.afterForegroundEnd; hook != nil {
		hook(run)
	}
	if released {
		t.endNode(subagent.EndWritten)
		nodeEnded = true
		run.finish()
		return
	}
	run.finish()              // at the bound: the call returns
	a.waitTurn(ms, claims, 0) // tracked, its place and terminals held, until its turn releases (R465, R21; BR34)
	t.endNode(subagent.EndWritten)
	nodeEnded = true
}

// Usable is every model of every usable provider the run offers, each
// with what its catalog row says, the parent's own marked; every one can
// call tools until P8's discovery gives a source (R291, R344).
func (r *minionRunner) Usable(context.Context) []subagent.Choice {
	a, s := r.a, r.parent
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
	return offered{subagent.NewTool(&minionRunner{a: a, parent: s}, &subagent.Registry{}, o)}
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
	outcome   subagent.Outcome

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
