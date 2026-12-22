package acpserver

import (
	"context"
	"encoding/json/jsontext"

	acp "github.com/maccavelli/acp-go-sdk2"
)

// peer is one ACP connection's state: its connection, and what its client
// offered at initialize (0076-MADR Q6, R88). One Agent serves every peer and
// keeps one sessions map; each live session belongs to the peer that opened
// it, whose connection carries its updates and requests and whose client's
// capabilities decide its file and terminal routing. Whatever else a client
// offers at initialize, in its capabilities or their _meta, is kept here
// beside client, so each session follows its own peer's offer. The Agent's
// mu guards conn and client. conn is an untyped nil with no connection
// (0089-MADR CC4).
type peer struct {
	conn   clientConn
	client acp.ClientCapabilities
}

// endpoint is the acp.Agent one connection serves: the shared Agent, with
// that connection's peer. It implements acp.Agent, acp.AgentLoader,
// acp.AgentConnAware and acp.ExtensionMethodHandler by passing its peer to
// Agent's methods: initialize writes the peer's client, a session it opens
// or loads belongs to the peer, and authenticate asks the peer's client. A
// request naming a session goes to the Agent, which finds the session in
// its one map. *Agent itself serves its outer peer (0076-MADR R88). From
// 0089 P3 no production connection uses it, minions having no wire; it
// stays a seam for a second peer's test (0089-MADR BR26).
type endpoint struct {
	a *Agent
	p *peer
}

var (
	_ acp.Agent                  = (*endpoint)(nil)
	_ acp.AgentLoader            = (*endpoint)(nil)
	_ acp.AgentConnAware         = (*endpoint)(nil)
	_ acp.ExtensionMethodHandler = (*endpoint)(nil)
)

// SetAgentConnection binds the endpoint's peer to its connection.
func (e *endpoint) SetAgentConnection(c *acp.AgentSideConnection) { e.a.bind(e.p, c) }

// Initialize answers the handshake, keeping what this peer's client offers.
func (e *endpoint) Initialize(ctx context.Context, p acp.InitializeRequest) (acp.InitializeResponse, error) {
	return e.a.initializeOn(ctx, e.p, p)
}

// Authenticate is Agent.Authenticate, asking this peer's client.
func (e *endpoint) Authenticate(ctx context.Context, p acp.AuthenticateRequest) (acp.AuthenticateResponse, error) {
	return e.a.authenticateOn(ctx, e.p, p)
}

// NewSession opens a session that belongs to this peer.
func (e *endpoint) NewSession(ctx context.Context, p acp.NewSessionRequest) (acp.NewSessionResponse, error) {
	return e.a.newSessionOn(ctx, e.p, p)
}

// LoadSession loads a session that then belongs to this peer.
func (e *endpoint) LoadSession(ctx context.Context, p acp.LoadSessionRequest) (acp.LoadSessionResponse, error) {
	return e.a.loadSessionOn(ctx, e.p, p)
}

// ResumeSession resumes a session that then belongs to this peer.
func (e *endpoint) ResumeSession(ctx context.Context, p acp.ResumeSessionRequest) (acp.ResumeSessionResponse, error) {
	return e.a.resumeSessionOn(ctx, e.p, p)
}

// Prompt is Agent.Prompt, asked by this peer.
func (e *endpoint) Prompt(ctx context.Context, p acp.PromptRequest) (acp.PromptResponse, error) {
	return e.a.promptOn(ctx, e.p, p)
}

// Cancel is Agent.Cancel.
func (e *endpoint) Cancel(ctx context.Context, p acp.CancelNotification) error {
	return e.a.Cancel(ctx, p)
}

// CloseSession is Agent.CloseSession, asked by this peer.
func (e *endpoint) CloseSession(ctx context.Context, p acp.CloseSessionRequest) (acp.CloseSessionResponse, error) {
	return e.a.closeSessionOn(ctx, e.p, p)
}

// DeleteSession is Agent.DeleteSession.
func (e *endpoint) DeleteSession(ctx context.Context, p acp.DeleteSessionRequest) (acp.DeleteSessionResponse, error) {
	return e.a.DeleteSession(ctx, p)
}

// ListSessions is Agent.ListSessions.
func (e *endpoint) ListSessions(ctx context.Context, p acp.ListSessionsRequest) (acp.ListSessionsResponse, error) {
	return e.a.ListSessions(ctx, p)
}

// Logout is Agent.Logout.
func (e *endpoint) Logout(ctx context.Context, p acp.LogoutRequest) (acp.LogoutResponse, error) {
	return e.a.Logout(ctx, p)
}

// SetSessionConfigOption is Agent.SetSessionConfigOption, asked by this
// peer.
func (e *endpoint) SetSessionConfigOption(ctx context.Context, p acp.SetSessionConfigOptionRequest) (acp.SetSessionConfigOptionResponse, error) {
	return e.a.setConfigOptionOn(ctx, e.p, p)
}

// SetSessionMode is Agent.SetSessionMode, asked by this peer.
func (e *endpoint) SetSessionMode(ctx context.Context, p acp.SetSessionModeRequest) (acp.SetSessionModeResponse, error) {
	return e.a.setModeOn(ctx, e.p, p)
}

// refuseMinion refuses a session/* request naming a minion's id from any
// peer: a client reaches a minion only through its parent (0076-MADR R148,
// R59, R333), and a minion has no wire of its own (0089-MADR K3). A minion
// is found by sessionFor: an opened one in its root's holder, or a run
// with no session yet in a root's tree (L8, L25). nil serves it.
func (a *Agent) refuseMinion(_ *peer, id acp.SessionId) error {
	s, queued := a.sessionFor(id)
	if !queued && (s == nil || s.minion == nil) {
		return nil
	}
	return minionRefusal(id)
}

// HandleExtensionMethod is Agent.HandleExtensionMethod: every _gobble/
// method names its session.
func (e *endpoint) HandleExtensionMethod(ctx context.Context, method string, params jsontext.Value) (any, error) {
	return e.a.HandleExtensionMethod(ctx, method, params)
}

// bind sets peer p's connection; a nil c leaves an untyped nil, never a
// typed nil pointer (0089-MADR CC4).
func (a *Agent) bind(p *peer, c *acp.AgentSideConnection) {
	var cc clientConn
	if c != nil {
		cc = c
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	p.conn = cc
}

// connOf is the connection that carries session s's updates: its peer's,
// nil when it has none.
func (a *Agent) connOf(s *liveSession) clientConn {
	a.mu.Lock()
	defer a.mu.Unlock()
	return s.peer.conn
}

// clientOf is what session s's peer's client offered at initialize.
func (a *Agent) clientOf(s *liveSession) acp.ClientCapabilities {
	a.mu.Lock()
	defer a.mu.Unlock()
	return s.peer.client
}
