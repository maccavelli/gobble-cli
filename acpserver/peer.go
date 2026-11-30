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
// mu guards conn and client.
type peer struct {
	conn     *acp.AgentSideConnection
	client   acp.ClientCapabilities
	internal bool // a minion link's agent side
}

// endpoint is the acp.Agent one connection serves: the shared Agent, with
// that connection's peer. It implements acp.Agent, acp.AgentLoader,
// acp.AgentConnAware and acp.ExtensionMethodHandler by passing its peer to
// Agent's methods: initialize writes the peer's client, a session it opens
// or loads belongs to the peer, and authenticate asks the peer's client. A
// request naming a session goes to the Agent, which finds the session in
// its one map. *Agent itself serves its outer peer (0076-MADR R88).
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

// Prompt is Agent.Prompt.
func (e *endpoint) Prompt(ctx context.Context, p acp.PromptRequest) (acp.PromptResponse, error) {
	return e.a.Prompt(ctx, p)
}

// Cancel is Agent.Cancel.
func (e *endpoint) Cancel(ctx context.Context, p acp.CancelNotification) error {
	return e.a.Cancel(ctx, p)
}

// CloseSession is Agent.CloseSession.
func (e *endpoint) CloseSession(ctx context.Context, p acp.CloseSessionRequest) (acp.CloseSessionResponse, error) {
	return e.a.CloseSession(ctx, p)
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

// SetSessionConfigOption is Agent.SetSessionConfigOption.
func (e *endpoint) SetSessionConfigOption(ctx context.Context, p acp.SetSessionConfigOptionRequest) (acp.SetSessionConfigOptionResponse, error) {
	return e.a.SetSessionConfigOption(ctx, p)
}

// SetSessionMode is Agent.SetSessionMode.
func (e *endpoint) SetSessionMode(ctx context.Context, p acp.SetSessionModeRequest) (acp.SetSessionModeResponse, error) {
	return e.a.SetSessionMode(ctx, p)
}

// HandleExtensionMethod is Agent.HandleExtensionMethod: every _gobble/
// method names its session.
func (e *endpoint) HandleExtensionMethod(ctx context.Context, method string, params jsontext.Value) (any, error) {
	return e.a.HandleExtensionMethod(ctx, method, params)
}

// bind sets peer p's connection.
func (a *Agent) bind(p *peer, c *acp.AgentSideConnection) {
	a.mu.Lock()
	defer a.mu.Unlock()
	p.conn = c
}

// connOf is the connection that carries session s's updates: its peer's.
func (a *Agent) connOf(s *liveSession) *acp.AgentSideConnection {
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
