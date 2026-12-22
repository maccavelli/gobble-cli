package acpserver

import (
	"context"

	acp "github.com/maccavelli/acp-go-sdk2"
)

// clientConn is the client side a turn talks to: exactly the client methods
// acpserver calls on a connection (0089-MADR CC2). A root's is its peer's
// *acp.AgentSideConnection. A peer with no connection holds an untyped nil
// clientConn, never a typed nil pointer, so each conn == nil check keeps
// its meaning (CC4).
type clientConn interface {
	SessionUpdate(ctx context.Context, params acp.SessionNotification) error
	RequestPermission(ctx context.Context, params acp.RequestPermissionRequest) (acp.RequestPermissionResponse, error)
	ReadTextFile(ctx context.Context, params acp.ReadTextFileRequest) (acp.ReadTextFileResponse, error)
	WriteTextFile(ctx context.Context, params acp.WriteTextFileRequest) (acp.WriteTextFileResponse, error)
	CreateTerminal(ctx context.Context, params acp.CreateTerminalRequest) (acp.CreateTerminalResponse, error)
	TerminalOutput(ctx context.Context, params acp.TerminalOutputRequest) (acp.TerminalOutputResponse, error)
	WaitForTerminalExit(ctx context.Context, params acp.WaitForTerminalExitRequest) (acp.WaitForTerminalExitResponse, error)
	KillTerminal(ctx context.Context, params acp.KillTerminalRequest) (acp.KillTerminalResponse, error)
	ReleaseTerminal(ctx context.Context, params acp.ReleaseTerminalRequest) (acp.ReleaseTerminalResponse, error)
	CreateElicitation(ctx context.Context, params acp.CreateElicitationRequest) (acp.CreateElicitationResponse, error)
	CompleteElicitation(ctx context.Context, params acp.CompleteElicitationNotification) error
	NotifyExtension(ctx context.Context, method string, params any) error
	Negotiated() (acp.Negotiation, bool)
}

var _ clientConn = (*acp.AgentSideConnection)(nil)
