package acpserver

import (
	"context"
	"errors"
	"log/slog"
	"maps"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	acp "github.com/maccavelli/acp-go-sdk2"

	"github.com/maccavelli/gobble-cli/acpext"
	"github.com/maccavelli/gobble-cli/jsonx"
	"github.com/maccavelli/gobble-cli/subagent"
)

// minionConn is a root's minions' client side: the clientConn every minion
// of the root's turn is run over, directly, with no wire (0089-MADR K3,
// BR15, BR16). It follows each running minion's updates for its report and
// its progress (0076-MADR R24, R58), and forwards what a minion asks of a
// client to its root's: permission questions, one at a time through the
// root's gate, and files and terminals, each under the root's id, as a
// client that did not advertise subagents sees them (R21, R48, R86, R127).
// Its negotiation is the root's request, its files and terminal only, with
// initializeOn's answer, so a minion is offered no notices (BR15); an
// extension notification is dropped and the elicitation methods answer as
// acp.ClientRefusals does (BR24).
type minionConn struct {
	a    *Agent
	root *liveSession
	// negotiation is what Negotiated reports, fixed when the root's
	// minionConn is made (BR15, BR61a).
	negotiation acp.Negotiation
	// ctx is the context of the call that made the conn, without its cancel:
	// the entries of the runs a close ends are written under it (R137;
	// 0089-MADR BR61a, moved off the holder).
	ctx context.Context
	// gate holds the one question forwarded at a time, its waiters served
	// first come first served (R86); the root's own questions take it too
	// (R420).
	gate *askGate

	mu   sync.Mutex
	runs map[acp.SessionId]*minionRun
	// closing says its root's close has stopped its runs (stopRuns).
	closing bool
	// stops are closed when a minion's run is cancelled, answering its
	// questions cancelled (R127).
	stops map[acp.SessionId]chan struct{}
	// terminals are the client terminals each minion made, by id (R21).
	terminals map[acp.TerminalId]acp.SessionId
	// swept are the minions whose terminals were released as their run
	// ended or they closed: a terminal the client makes for one later is
	// released at once (R21).
	swept map[acp.SessionId]bool
}

var _ clientConn = (*minionConn)(nil)

// newMinionConn is root's minions' client side, negotiated as n (BR15).
func newMinionConn(a *Agent, root *liveSession, n acp.Negotiation) *minionConn {
	return &minionConn{a: a, root: root, negotiation: n, gate: newAskGate(), runs: map[acp.SessionId]*minionRun{},
		stops: map[acp.SessionId]chan struct{}{}, terminals: map[acp.TerminalId]acp.SessionId{}, swept: map[acp.SessionId]bool{}}
}

// Negotiated is the root's initialize request, its files and terminal
// only, with initializeOn's answer (0089-MADR BR15).
func (c *minionConn) Negotiated() (acp.Negotiation, bool) { return c.negotiation, true }

// NotifyExtension drops a minion's extension notification, its compaction's
// or its retry's, and returns nil, as the link's client side did: no
// minion's id reaches the root's client (0089-MADR BR24; 0076-MADR R58).
func (*minionConn) NotifyExtension(context.Context, string, any) error { return nil }

// CreateElicitation answers as acp.ClientRefusals does: method-not-found
// (0089-MADR BR24).
func (*minionConn) CreateElicitation(ctx context.Context, r acp.CreateElicitationRequest) (acp.CreateElicitationResponse, error) {
	return acp.ClientRefusals{}.CreateElicitation(ctx, r)
}

// CompleteElicitation answers as acp.ClientRefusals does: a notification,
// dropped with nil (0089-MADR BR24).
func (*minionConn) CompleteElicitation(ctx context.Context, n acp.CompleteElicitationNotification) error {
	return acp.ClientRefusals{}.CompleteElicitation(ctx, n)
}

// askGate is the one question at a time a root's client is asked, served first
// come first served: the minions' questions and, interim, the root's own
// (0076-MADR R86, R420). waiting counts the questions blocked at it.
type askGate struct {
	ch      chan struct{}
	waiting atomic.Int32
}

func newAskGate() *askGate { return &askGate{ch: make(chan struct{}, 1)} }

// acquire takes the gate, waiting its turn, and says whether it did: ctx
// ended first when it did not.
func (g *askGate) acquire(ctx context.Context) bool {
	g.waiting.Add(1)
	defer g.waiting.Add(-1)
	select {
	case g.ch <- struct{}{}:
		return true
	case <-ctx.Done():
		return false
	}
}

func (g *askGate) release() { <-g.ch }

// runsOf are the background runs bound for the root that session s started,
// whose node tree holds and which have not finished, queued ones included
// (R429), in id order (0089-MADR BR33).
func (c *minionConn) runsOf(s *liveSession, tree *subagent.Tree) []*minionRun {
	c.mu.Lock()
	var out []*minionRun
	for _, r := range c.runs {
		if r.background && r.parent == s && !chanClosed(r.done) {
			out = append(out, r)
		}
	}
	c.mu.Unlock()
	out = slices.DeleteFunc(out, func(r *minionRun) bool {
		_, live := tree.Lookup(string(r.id))
		return !live
	})
	slices.SortFunc(out, func(a, b *minionRun) int { return strings.Compare(string(a.id), string(b.id)) })
	return out
}

// runOf is the run bound to minion id's node in the root's holder, nil when
// none is (0089-MADR BR33): the binding, entered before the node's commit
// and left at the run's end. Whether the run is live is its tree's to say
// (Agent.trackedRun).
func (c *minionConn) runOf(id acp.SessionId) *minionRun {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.runs[id]
}

// track follows run's updates, and says whether its root's close has
// already stopped the runs, so the caller stops this one too (0089-MADR L4,
// L11); untrack stops: the run's binding leaves, before its node's End, so a
// run the tree no longer holds takes no update (BR71, R409). The terminals
// its minion left are released after the End (releaseTerminals, R21).
func (c *minionConn) track(run *minionRun) (closing bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.runs[run.id] = run
	return c.closing
}

// stopRuns is a root close's stop of every run bound here, through each
// binding, with the close's cause (stopByClose); from it on, a run bound is
// stopped as it is bound (track). A second call stops each again, which
// does nothing more (0089-MADR L2, L4, L5, L11).
func (c *minionConn) stopRuns() {
	c.mu.Lock()
	c.closing = true
	runs := slices.Collect(maps.Values(c.runs))
	c.mu.Unlock()
	for _, r := range runs {
		r.stopByClose()
	}
}

// childrenOf are the runs bound here whose parent session is s, at either
// depth, foreground or background (0089-MADR B16).
func (c *minionConn) childrenOf(s *liveSession) []*minionRun {
	c.mu.Lock()
	defer c.mu.Unlock()
	var out []*minionRun
	for _, r := range c.runs {
		if r.parent == s {
			out = append(out, r)
		}
	}
	return out
}

// cancelStopped cancels each run bound here whose node's stop signal is
// closed, through its binding: a stop path closes the signals first
// (Tree.Stop), then cancels the runs' contexts (0089-MADR B12, MR14, "The
// stop signal"). A run already cancelled is cancelled again, which does
// nothing more. A background run's parent's inbox is woken with the run's
// ticket marked Stopping, so a turn waiting on it (T1) or holding its
// response re-reads its count, Inbox.Going, which no longer holds the run
// (0089-MADR T13, BR107, BR115).
func (c *minionConn) cancelStopped() {
	c.mu.Lock()
	runs := slices.Collect(maps.Values(c.runs))
	c.mu.Unlock()
	for _, r := range runs {
		if r.stopped() {
			r.cancel()
			if r.background && r.parent != nil && r.parent.inbox != nil {
				r.mu.Lock()
				ticket := r.ticket // set with the spawn mark, under r.mu (BR54)
				r.mu.Unlock()
				r.parent.inbox.Wake(ticket)
			}
		}
	}
}

// markClosed is a root close's mark, made in the section of Agent.mu that
// takes the root out of the sessions map (a session/close's step (1), or
// Close's): closing set, so a run bound later is stopped as it binds, and
// every run bound here marked closed, so a run that meets its root gone
// before stopRuns reaches it ends interrupted (0089-MADR BR86, L4, DF3); a
// run already in Ending with a cause frozen keeps it (BR112). The caller
// holds Agent.mu; the lock order is Agent.mu, then minionConn.mu, then
// minionRun.mu, then the run's signal's leaf lock, and nothing takes Agent.mu
// under either.
func (c *minionConn) markClosed() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.closing = true
	for _, r := range c.runs {
		r.mu.Lock()
		r.markClosedLocked()
		r.mu.Unlock()
	}
}

func (c *minionConn) untrack(id acp.SessionId) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.runs, id)
	delete(c.stops, id)
}

// SessionUpdate takes a minion's update: a tool call starts a step, and
// the text after a run's last tool call is its report (R24, R58). An
// update for a minion no run follows is dropped.
func (c *minionConn) SessionUpdate(_ context.Context, n acp.SessionNotification) error {
	c.mu.Lock()
	run := c.runs[n.SessionId]
	c.mu.Unlock()
	if run == nil {
		return nil
	}
	switch u := n.Update; {
	case u.ToolCall != nil:
		run.step(u.ToolCall.ToolCallId, u.ToolCall.Title, u.ToolCall.Kind, u.ToolCall.Locations)
	case u.ToolCallUpdate != nil && u.ToolCallUpdate.Status != nil &&
		(*u.ToolCallUpdate.Status == acp.ToolCallStatusCompleted || *u.ToolCallUpdate.Status == acp.ToolCallStatusFailed):
		run.ended(u.ToolCallUpdate.ToolCallId, *u.ToolCallUpdate.Status)
	case u.AgentMessageChunk != nil && u.AgentMessageChunk.Content.Text != nil:
		run.say(u.AgentMessageChunk.Content.Text.Text)
	}
	return nil
}

// stopOf is minion id's stop channel.
func (c *minionConn) stopOf(id acp.SessionId) chan struct{} {
	c.mu.Lock()
	defer c.mu.Unlock()
	ch := c.stops[id]
	if ch == nil {
		ch = make(chan struct{})
		c.stops[id] = ch
	}
	return ch
}

// cancelQuestions answers minion id's questions cancelled: those waiting at
// the gate are never sent, and one forwarded is withdrawn (R127).
func (c *minionConn) cancelQuestions(id acp.SessionId) {
	ch := c.stopOf(id)
	c.mu.Lock()
	defer c.mu.Unlock()
	select {
	case <-ch:
	default:
		close(ch)
	}
}

// RequestPermission forwards a minion's question to its root's client: under
// the root's id and the call of the minion tool the client saw, its titles
// prefixed with "[<agent>] " and its _meta.gobble given the minion's
// acpext.MinionMeta, after the questions before it (R48, R86, R371). It
// resolves once, by the first of: the client's answer, which stands with
// whatever it saves; the run's cancel, or the end of the minion's own
// request, which answer it cancelled, withdrawing it from the client or
// never sending it. A question of a minion whose root is no longer live is
// answered cancelled, unsent; a client's failure is the minion's (R127,
// R373).
func (c *minionConn) RequestPermission(ctx context.Context, r acp.RequestPermissionRequest) (acp.RequestPermissionResponse, error) {
	cancelled := acp.RequestPermissionResponse{Outcome: acp.NewRequestPermissionOutcomeCancelled()}
	out, ok := c.forwarded(r)
	if !ok {
		return cancelled, nil
	}
	qctx, cancel := context.WithCancel(ctx)
	defer cancel()
	stop := c.stopOf(r.SessionId)
	go func() {
		select {
		case <-stop:
			cancel()
		case <-qctx.Done():
		}
	}()
	if !c.gate.acquire(qctx) {
		return cancelled, nil
	}
	defer c.gate.release()
	if qctx.Err() != nil {
		return cancelled, nil
	}
	conn := c.a.connOf(c.root)
	if conn == nil {
		return acp.RequestPermissionResponse{}, errors.New("no client connection")
	}
	resp, err := conn.RequestPermission(qctx, out)
	switch {
	case c.stopped(stop):
		return cancelled, nil // the run's cancel came first, whatever the client said
	case err == nil:
		return resp, nil
	case qctx.Err() != nil:
		return cancelled, nil
	}
	return acp.RequestPermissionResponse{}, err
}

// stopped says stop is closed, read under c.mu, where cancelQuestions closes
// it: a question resolves once, by whichever of its answer and its run's
// cancel c.mu sees first (R127, Q127).
func (c *minionConn) stopped(stop chan struct{}) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	select {
	case <-stop:
		return true
	default:
		return false
	}
}

// minionOf is id's session when it is a live minion of the client's live
// root, found in the root's set (0089-MADR BR38, BR61a).
func (c *minionConn) minionOf(id acp.SessionId) *liveSession {
	c.a.mu.Lock()
	defer c.a.mu.Unlock()
	if c.a.sessions[c.root.id] != c.root || c.root.minionConn == nil {
		return nil
	}
	m := c.root.minions[id]
	if m == nil || m.minion == nil || m.minion.root != c.root {
		return nil
	}
	return m
}

// forwarded is r as the root's client gets it, or false when r's minion is
// not a live one of the live root (R48).
func (c *minionConn) forwarded(r acp.RequestPermissionRequest) (acp.RequestPermissionRequest, bool) {
	m := c.minionOf(r.SessionId)
	if m == nil {
		return r, false
	}
	info := m.minion
	prefix := "[" + info.agent + "] "
	out := r
	out.SessionId = c.root.id
	tc := r.ToolCall
	if call := visibleCall(info); call != "" {
		tc.ToolCallId = acp.ToolCallId(call)
	}
	if tc.Title != nil {
		tc.Title = new(prefix + *tc.Title)
	}
	out.ToolCall = tc
	model, _ := c.a.choices(m)
	meta, err := withMinionMeta(r.Meta, prefix, acpext.MinionMeta{Session: string(m.id), Agent: info.agent,
		Description: info.description, Model: c.a.provOf(m) + "/" + model, Depth: info.depth, ParentSession: string(info.parent.id)})
	if err != nil {
		return r, false // unreachable: the members are maps and strings
	}
	out.Meta = meta
	return out, true
}

// visibleCall is the call of the minion tool the root's client saw: a
// depth-2 minion's is its depth-1 parent's (R371).
func visibleCall(info *minionInfo) string {
	if info.depth > 1 && info.parent.minion != nil {
		return info.parent.minion.call
	}
	return info.call
}

// withMinionMeta is meta with _meta.gobble's title prefixed and its minion
// member set to mm, every other member kept (R48).
func withMinionMeta(meta map[string]any, prefix string, mm acpext.MinionMeta) (map[string]any, error) {
	g, _ := jsonx.Member[map[string]any](meta, gobble)
	g = maps.Clone(g)
	if g == nil {
		g = map[string]any{}
	}
	if t, ok := g[keyTitle].(string); ok {
		g[keyTitle] = prefix + t
	}
	g[acpext.MetaMinion] = mm
	return jsonx.SetMember(maps.Clone(meta), gobble, g)
}

// target is the root's connection for a request of minion id, or the
// request's refusal (R21, R131).
func (c *minionConn) target(id acp.SessionId) (clientConn, *liveSession, error) {
	m := c.minionOf(id)
	if m == nil {
		return nil, nil, invalidParams(id, "minion: its root is closed")
	}
	conn := c.a.connOf(c.root)
	if conn == nil {
		return nil, nil, errors.New("no client connection")
	}
	return conn, m, nil
}

// ReadTextFile forwards a minion's read under its root's id (R21).
func (c *minionConn) ReadTextFile(ctx context.Context, r acp.ReadTextFileRequest) (acp.ReadTextFileResponse, error) {
	conn, _, err := c.target(r.SessionId)
	if err != nil {
		return acp.ReadTextFileResponse{}, err
	}
	r.SessionId = c.root.id
	return conn.ReadTextFile(ctx, r)
}

// WriteTextFile forwards a minion's write under its root's id (R21).
func (c *minionConn) WriteTextFile(ctx context.Context, r acp.WriteTextFileRequest) (acp.WriteTextFileResponse, error) {
	conn, _, err := c.target(r.SessionId)
	if err != nil {
		return acp.WriteTextFileResponse{}, err
	}
	r.SessionId = c.root.id
	return conn.WriteTextFile(ctx, r)
}

// CreateTerminal forwards a minion's terminal under its root's id, with the
// minion's absolute cwd when it names none, and keeps it as the minion's
// (R21; ACP-30).
func (c *minionConn) CreateTerminal(ctx context.Context, r acp.CreateTerminalRequest) (acp.CreateTerminalResponse, error) {
	conn, m, err := c.target(r.SessionId)
	if err != nil {
		return acp.CreateTerminalResponse{}, err
	}
	id := r.SessionId
	r.SessionId = c.root.id
	if r.Cwd == nil || *r.Cwd == "" {
		r.Cwd = new(m.cwd)
	}
	resp, err := conn.CreateTerminal(ctx, r)
	if err != nil {
		return resp, err
	}
	c.mu.Lock()
	late := c.swept[id]
	if !late {
		c.terminals[resp.TerminalId] = id
	}
	c.mu.Unlock()
	if late { // made after its minion's sweep: nothing would release it later
		c.release(ctx, id, []acp.TerminalId{resp.TerminalId}, time.Now().Add(closeWait))
	}
	return resp, nil
}

// terminalOf is the root's connection for a request of minion id about its
// own terminal t, or the request's refusal: another session's terminal is
// refused -32602 (R21).
func (c *minionConn) terminalOf(id acp.SessionId, t acp.TerminalId) (clientConn, error) {
	c.mu.Lock()
	owner, ok := c.terminals[t]
	c.mu.Unlock()
	if !ok || owner != id {
		return nil, invalidParams(id, "terminal "+string(t)+" is not this minion's")
	}
	conn, _, err := c.target(id)
	return conn, err
}

// TerminalOutput forwards a minion's request about its terminal.
func (c *minionConn) TerminalOutput(ctx context.Context, r acp.TerminalOutputRequest) (acp.TerminalOutputResponse, error) {
	conn, err := c.terminalOf(r.SessionId, r.TerminalId)
	if err != nil {
		return acp.TerminalOutputResponse{}, err
	}
	r.SessionId = c.root.id
	return conn.TerminalOutput(ctx, r)
}

// WaitForTerminalExit forwards a minion's request about its terminal.
func (c *minionConn) WaitForTerminalExit(ctx context.Context, r acp.WaitForTerminalExitRequest) (acp.WaitForTerminalExitResponse, error) {
	conn, err := c.terminalOf(r.SessionId, r.TerminalId)
	if err != nil {
		return acp.WaitForTerminalExitResponse{}, err
	}
	r.SessionId = c.root.id
	return conn.WaitForTerminalExit(ctx, r)
}

// KillTerminal forwards a minion's request about its terminal.
func (c *minionConn) KillTerminal(ctx context.Context, r acp.KillTerminalRequest) (acp.KillTerminalResponse, error) {
	conn, err := c.terminalOf(r.SessionId, r.TerminalId)
	if err != nil {
		return acp.KillTerminalResponse{}, err
	}
	r.SessionId = c.root.id
	return conn.KillTerminal(ctx, r)
}

// ReleaseTerminal forwards a minion's release of its terminal, which is then
// no longer its.
func (c *minionConn) ReleaseTerminal(ctx context.Context, r acp.ReleaseTerminalRequest) (acp.ReleaseTerminalResponse, error) {
	conn, err := c.terminalOf(r.SessionId, r.TerminalId)
	if err != nil {
		return acp.ReleaseTerminalResponse{}, err
	}
	id := r.SessionId
	r.SessionId = c.root.id
	resp, err := conn.ReleaseTerminal(ctx, r)
	if err == nil {
		c.forget(id, r.TerminalId)
	}
	return resp, err
}

// forget drops t from minion id's terminals.
func (c *minionConn) forget(id acp.SessionId, t acp.TerminalId) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.terminals[t] == id {
		delete(c.terminals, t)
	}
}

// releaseTerminals releases the terminals minion id left, as its run ends or
// it closes; with no outer connection there is nothing to release (R21). A
// cancel of ctx, which a run's cancel or a close may already have made, does
// not stop the release: closeWait bounds each release instead, from its own
// send, read only when terminals are left, so a run with none reads no
// deadline at its tail (0089-MADR BR111). Each release is sent on a goroutine
// of its own and all are waited for, so every one is written and the call
// returns within one closeWait (BR124).
func (c *minionConn) releaseTerminals(ctx context.Context, id acp.SessionId) {
	left := c.sweep(id)
	if len(left) == 0 {
		return // nothing to release: no deadline is read (BR111)
	}
	c.releaseEach(ctx, id, left, closeWait)
}

// sweep marks minion id swept and takes the terminals it left out of the
// map, which it returns (R21).
func (c *minionConn) sweep(id acp.SessionId) []acp.TerminalId {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.swept[id] = true
	var left []acp.TerminalId
	for t, owner := range c.terminals {
		if owner == id {
			left = append(left, t)
			delete(c.terminals, t)
		}
	}
	return left
}

// releaseOffClose is a root close's release of the terminals minion id left
// (0089-MADR BR114, BR70, BR91, BR123): swept on the close's own path, then
// sent off it under the conn's own context, never the close's, whose deadline
// may already be past, each release on a goroutine of its own and bounded by
// wait from its own send (BR111's bound, read by the caller on the close's
// path), so every release is written at once and the senders outlive the
// close by at most wait. The returned channel closes once every release has
// ended, answered, at its bound or at the input's end, after the test hook
// afterCloseRelease. With no terminal left it starts nothing and returns nil.
func (c *minionConn) releaseOffClose(id acp.SessionId, wait time.Duration) <-chan struct{} {
	left := c.sweep(id)
	if len(left) == 0 {
		return nil
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		c.releaseEach(c.ctx, id, left, wait)
		if hook := c.a.afterCloseRelease; hook != nil {
			hook(id)
		}
	}()
	return done
}

// releaseEach sends the release of each of minion id's terminals left on a
// goroutine of its own, under ctx without its cancel, each bounded by wait
// from its own send, and returns once all have ended (0089-MADR BR123,
// BR124): one release the client does not answer holds no other back.
func (c *minionConn) releaseEach(ctx context.Context, id acp.SessionId, left []acp.TerminalId, wait time.Duration) {
	var wg sync.WaitGroup
	for _, t := range left {
		wg.Go(func() { c.release(ctx, id, []acp.TerminalId{t}, time.Now().Add(wait)) })
	}
	wg.Wait()
}

// release releases minion id's terminals left on the root's client, under
// ctx without its cancel, each release bounded by at.
func (c *minionConn) release(ctx context.Context, id acp.SessionId, left []acp.TerminalId, at time.Time) {
	if len(left) == 0 {
		return
	}
	conn := c.a.connOf(c.root)
	if conn == nil {
		return
	}
	ctx, cancel := context.WithDeadline(context.WithoutCancel(ctx), at)
	defer cancel()
	for _, t := range left {
		if _, err := conn.ReleaseTerminal(ctx, acp.ReleaseTerminalRequest{SessionId: c.root.id, TerminalId: t}); err != nil {
			c.a.logger.WarnContext(ctx, "minion: a terminal it left was not released", slog.String("session", string(id)),
				slog.String("terminal", string(t)), slog.String("error", err.Error()))
		}
	}
}

// changing are the tool kinds whose locations are files a minion changed
// (R24's Locations).
var changing = []acp.ToolKind{acp.ToolKindEdit, acp.ToolKindDelete, acp.ToolKindMove}

// maxProgressLines is how many of a minion's steps its progress shows
// (R58).
const maxProgressLines = 5
