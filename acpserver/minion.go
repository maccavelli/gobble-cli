package acpserver

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"time"

	acp "github.com/maccavelli/acp-go-sdk2"
	"github.com/maccavelli/acp-go-sdk2/agentproc"
)

// minionLink is a root session's in-process ACP connection to the same
// Agent, which its minions, at both depths, are opened and run over
// (0076-MADR O5, R18). It is made at the root's first minion and closed with
// the root, or with the Agent (R331). Its minion sessions are those of the
// Agent's sessions whose minionInfo names its root.
type minionLink struct {
	root *liveSession
	proc *agentproc.Process        // the agent side runs in it (K22)
	conn *acp.ClientSideConnection // proc.Conn(): the parent's side
	peer *peer                     // the agent side's peer, internal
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
	l = &minionLink{root: root, peer: &peer{internal: true}}
	run := &agentproc.InProcess{Serve: func(ctx context.Context, in io.Reader, out io.Writer) error {
		return acp.ServeAgent(ctx, &endpoint{a: a, p: l.peer}, in, out, acp.WithLogger(a.logger),
			acp.WithPromptOverlapPolicy(acp.PromptOverlapConcurrent))
	}}
	if a.taps != nil {
		run.InputTap, run.OutputTap = a.taps.in, a.taps.out
	}
	// Start refuses only a nil Serve or client, and neither is.
	proc, err := run.Start(&minionClient{})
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
// each minion's running turn cancelled and waited for, then the in-process
// agent, so no request reaches a closed session, then each session as
// session/close closes one (0076-MADR R331). root is out of the sessions
// map already, so a minion or link still being made is not published after
// this sweep.
func (a *Agent) closeLink(root *liveSession) error {
	a.mu.Lock()
	l := a.links[root.id]
	delete(a.links, root.id)
	minions := a.takeMinions(func(m *minionInfo) bool { return m.root == root })
	a.mu.Unlock()
	a.endTurns(minions)
	var errs []error
	if l != nil {
		errs = append(errs, l.proc.Close())
	}
	for _, s := range minions {
		errs = append(errs, a.closeLive(s))
	}
	return errors.Join(errs...)
}

// closeChildren closes parent's own minions, a closing minion's, as
// closeLink closes a root's: their turns ended, then their sessions
// (0076-MADR R335).
func (a *Agent) closeChildren(parent *liveSession) error {
	a.mu.Lock()
	kids := a.takeMinions(func(m *minionInfo) bool { return m.parent == parent })
	a.mu.Unlock()
	a.endTurns(kids)
	var errs []error
	for _, s := range kids {
		errs = append(errs, a.closeLive(s))
	}
	return errors.Join(errs...)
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

// endTurns cancels each minion's running turn and waits for it to release,
// up to closeWait, as session/close waits. Left to the SDK, a turn running
// when its link's input ends keeps its context for 5 s before the
// connection cancels it, and the in-process agent's close then ends with
// ErrTerminated: the root's close, or the Agent's, would stall and fail
// (0076-MADR R331).
func (a *Agent) endTurns(sessions []*liveSession) {
	type running struct {
		id   acp.SessionId
		idle chan struct{}
	}
	var turns []running
	a.mu.Lock()
	for _, s := range sessions {
		if s.minion != nil && s.cancel != nil {
			s.cancel()
			turns = append(turns, running{s.id, s.idle})
		}
	}
	a.mu.Unlock()
	t := time.NewTimer(closeWait)
	defer t.Stop()
wait:
	for _, r := range turns {
		select {
		case <-r.idle:
		case <-t.C:
			break wait
		}
	}
	// Each minion still running is named (0076-MADR R337).
	for _, r := range turns {
		select {
		case <-r.idle:
		default:
			a.logger.Warn("minion: a closing minion's turn did not release in time; closing its log",
				slog.String("session", string(r.id)), slog.Duration("waited", closeWait))
		}
	}
}
