package acpserver

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"sync/atomic"

	acp "github.com/maccavelli/acp-go-sdk2"
	"github.com/maccavelli/acp-go-sdk2/agentproc"

	"github.com/maccavelli/gobble-cli/llm/catalog"
	"github.com/maccavelli/gobble-cli/subagent"
	"github.com/maccavelli/gobble-cli/tool"
)

// minionLink is a root session's in-process ACP connection to the same
// Agent, which its minions, at both depths, are opened and run over
// (0076-MADR O5, R18). It is made at the root's first minion and closed with
// the root, or with the Agent (R331). Its minion sessions are those of the
// Agent's sessions whose minionInfo names its root.
type minionLink struct {
	root   *liveSession
	proc   *agentproc.Process        // the agent side runs in it (K22)
	conn   *acp.ClientSideConnection // proc.Conn(): the parent's side
	peer   *peer                     // the agent side's peer, internal
	client *minionClient             // the parent's side's client, which follows each run
	pools  *subagent.Levels          // one pool per level (O10)
	// ctx is the context of the call that made the link, without its cancel: the
	// entries of the runs a close ends are written under it (R137).
	ctx context.Context
}

// minionTaps are where a test copies the links' frames, each way (K23).
type minionTaps struct{ in, out io.Writer }

// linkFor is root's link, made and initialized at its first minion: an
// agentproc.InProcess whose Serve runs acp.ServeAgent over an endpoint with
// an internal peer, prompts passed through as Serve passes them (G32, K31),
// and whose initialize offers exactly the outer client's fs and terminal
// capabilities (R21; forwarding in P5d). One link is made at a time.
func (a *Agent) linkFor(ctx context.Context, root *liveSession) (*minionLink, error) {
	a.linkMu.Lock()
	defer a.linkMu.Unlock()
	a.mu.Lock()
	l := a.links[root.id]
	a.mu.Unlock()
	if l != nil {
		return l, nil
	}
	l = &minionLink{root: root, peer: &peer{internal: true}, client: newMinionClient(a, root),
		pools: subagent.NewLevels(a.limits.MaxConcurrent), ctx: context.WithoutCancel(ctx)}
	run := &agentproc.InProcess{Grace: a.linkGrace, Serve: func(ctx context.Context, in io.Reader, out io.Writer) error {
		return acp.ServeAgent(ctx, &endpoint{a: a, p: l.peer}, in, out, acp.WithLogger(a.logger),
			acp.WithPromptOverlapPolicy(acp.PromptOverlapConcurrent))
	}}
	if a.taps != nil {
		run.InputTap, run.OutputTap = a.taps.in, a.taps.out
	}
	// Start refuses only a nil Serve or client, and neither is.
	proc, err := run.Start(l.client)
	if err != nil {
		return nil, err
	}
	l.proc, l.conn = proc, proc.Conn()
	caps := a.clientOf(root)
	if _, err := l.conn.Initialize(ctx, acp.InitializeRequest{ProtocolVersion: acp.ProtocolVersionNumber,
		ClientCapabilities: acp.ClientCapabilities{Fs: caps.Fs, Terminal: caps.Terminal}}); err != nil {
		return nil, errors.Join(err, proc.Close())
	}
	// A root that closed meanwhile, or an Agent that closed, keeps no link
	// (0076-MADR R331).
	a.mu.Lock()
	if a.sessions[root.id] != root {
		a.mu.Unlock()
		return nil, errors.Join(fmt.Errorf("minion: root %s closed", root.id), proc.Close())
	}
	a.links[root.id] = l
	a.mu.Unlock()
	return l, nil
}

// closeLink closes root's link, if it has one, and its minion sessions:
// each run's entries written first (endRuns, R137), each minion's running turn
// cancelled and waited for, then the in-process
// agent, so no request reaches a closed session, then each session as
// session/close closes one (0076-MADR R331). root is out of the sessions
// map already, so a minion or link still being made is not published after
// this sweep. It returns the minions' turns that did not release
// (R337, R365).
func (a *Agent) closeLink(ctx context.Context, root *liveSession) ([]leftTurn, error) {
	dl := newDeadline(closeWait)
	defer dl.stop()
	return a.closeLinkBy(ctx, root, dl)
}

// closeLinkBy is closeLink within the close's one deadline dl, which a
// session/close shares with its wait for the root's own turn (R421). Before the
// link's agent closes, every run the link still tracks, queued ones included,
// is cancelled and waited for within dl, and the entries of those that have not
// ended are written, deepest first (R137, R429).
func (a *Agent) closeLinkBy(ctx context.Context, root *liveSession, dl *deadline) ([]leftTurn, error) {
	a.mu.Lock()
	l := a.links[root.id]
	delete(a.links, root.id)
	minions := a.takeMinions(func(m *minionInfo) bool { return m.root == root })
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
		errs = append(errs, l.proc.Close())
	}
	for _, s := range minions {
		errs = append(errs, a.closeLive(s))
	}
	return left, errors.Join(errs...)
}

// closeChildren closes parent's own minions, a closing minion's, as
// closeLink closes a root's: their turns ended, then their sessions
// (0076-MADR R335). Each running turn is kept on the root as its minion
// leaves the map, so a root close during the wait sees it (R365, MADR
// Amendment 36).
func (a *Agent) closeChildren(ctx context.Context, parent *liveSession) error {
	a.mu.Lock()
	kids := a.takeMinions(func(m *minionInfo) bool { return m.parent == parent })
	root := parent.minion.root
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
// its root's link (R21).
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

// descendants are the live minion sessions under s, at any depth: those
// whose chain of parents reaches s (0076-MADR R356). a.mu is held.
func (a *Agent) descendants(s *liveSession) []*liveSession {
	var out []*liveSession
	for _, m := range a.sessions {
		for info := m.minion; info != nil; info = info.parent.minion {
			if info.parent == s {
				out = append(out, m)
				break
			}
		}
	}
	return out
}

// takeMinions removes from the sessions map, and returns, every minion
// session whose minionInfo match accepts. a.mu is held.
func (a *Agent) takeMinions(match func(*minionInfo) bool) []*liveSession {
	var out []*liveSession
	for id, s := range a.sessions {
		if s.minion != nil && match(s.minion) {
			out = append(out, s)
			delete(a.sessions, id)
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
// within the close's one deadline dl (0076-MADR R421), as session/close waits. Left to the SDK, a turn running
// when its link's input ends keeps its context for 5 s before the
// connection cancels it, and the in-process agent's close then ends with
// ErrTerminated: the root's close, or the Agent's, would stall and fail
// (0076-MADR R331). It returns the turns still running, each named in a
// warning (R337).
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
// minion over the parent's root's link (0076-MADR O5, R18).
type minionRunner struct {
	a      *Agent
	parent *liveSession
}

var _ subagent.Runner = (*minionRunner)(nil)

// Start chooses the minion's session id from the Agent's own source, then
// waits for its level's pool, opens its session over the link and sends
// its prompt on a goroutine of its own (R124, R18). The run follows the
// minion's updates until the prompt is answered; its slot is then given
// back.
func (r *minionRunner) Start(ctx context.Context, job subagent.Job, progress func(tool.Progress)) (subagent.Run, error) {
	if job.Background {
		return r.startBackground(ctx, job, progress)
	}
	a := r.a
	id := acp.SessionId(a.newID())
	root := r.parent
	if root.minion != nil {
		root = root.minion.root
	}
	l, err := a.linkFor(ctx, root)
	if err != nil {
		return nil, err
	}
	pool := l.pools.For(job.Depth)
	if err := pool.Acquire(ctx); err != nil {
		return nil, err
	}
	if progress == nil {
		progress = func(tool.Progress) {} // Env.Progress nil drops it
	}
	// The prompt's own context: a cancel ends the request, whether the
	// minion's turn has begun or not, as session/cancel alone would not
	// before it begins (R24).
	promptCtx, stopPrompt := context.WithCancel(context.WithoutCancel(ctx))
	run := &minionRun{id: id, label: job.Spec.Name, progress: progress, done: make(chan struct{}), changing: map[acp.ToolCallId][]string{},
		ctx: promptCtx, parent: r.parent, job: job}
	run.cancel = func() {
		run.mu.Lock()
		run.cancelled = true
		run.mu.Unlock()
		l.client.cancelQuestions(id) // its questions answered cancelled at once (R127)
		stopPrompt()
	}
	l.client.track(run)
	ms, err := a.openMinion(ctx, r.parent, job, id)
	if err == nil {
		// The parent's spawn entry, once the session has opened; failing, it
		// closes the session and fails the call (0076-MADR R375).
		if err = a.writeSpawn(ctx, r.parent, job, ms); err != nil {
			_, cerr := l.conn.CloseSession(context.WithoutCancel(ctx), acp.CloseSessionRequest{SessionId: id})
			err = errors.Join(err, cerr)
		}
	}
	if err != nil {
		l.client.untrack(ctx, id)
		pool.Release()
		stopPrompt()
		return nil, err
	}
	run.mu.Lock()
	run.session = ms // after the spawn entry: a close that finds the session finds the entry (R416)
	run.mu.Unlock()
	claims := a.claimsOf(ms) // the turns it had claimed before this run (R388)
	limit := closeWait       // read here: the goroutine below outlives a test that changes it
	go func() {
		slot := true
		giveBack := func() {
			if slot {
				slot = false
				pool.Release()
			}
		}
		defer giveBack()
		defer l.client.untrack(promptCtx, id)
		defer stopPrompt()
		resp, err := l.conn.Prompt(promptCtx, acp.PromptRequest{SessionId: id, Prompt: []acp.ContentBlock{acp.TextBlock(job.Request.Prompt)}})
		run.settle(resp, err)
		// Its roll-up and end, once its turn has released, before the call's
		// result (R375).
		released := a.waitTurn(ms, claims, limit)
		if !released {
			run.mark() // R465: stopping from the bound until its turn's real end
		}
		o := run.Outcome()
		// The one writer of its end (R416): a close that claimed it has written it.
		if run.claim() {
			a.writeRollUp(context.WithoutCancel(promptCtx), r.parent, a.runRollUp(r.parent, ms, job.Spec.Name, !released),
				string(o.Status), o.ToolCalls)
		} else {
			a.logger.WarnContext(promptCtx, "minion: its end came after an earlier claimant wrote it; dropped",
				slog.String("session", string(id)), slog.String("parent", string(r.parent.id)))
		}
		giveBack() // at the bound, not at the turn's end
		run.finish()
		if !released {
			a.waitTurn(ms, claims, 0) // tracked, its terminals held, until its turn releases (R465, R21)
		}
	}()
	return run, nil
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
	// release gives back the run's pool slot, once: the claim of an expiry or
	// the run's goroutine at its end, whichever comes first (R419, Q197).
	release func() // under mu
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
