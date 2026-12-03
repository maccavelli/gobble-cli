package acpserver

import (
	"context"

	acp "github.com/maccavelli/acp-go-sdk2"
)

// minionClient is the acp.Client of a minion link's parent side (0076-MADR
// O5). In P5a it takes the minions' frames and answers nothing on their
// behalf: the link's taps record the frames (K23), the report and progress
// are read from them in P5b, and files, terminals and permission questions
// are forwarded in P5d (R21, R46); until then a permission question is
// answered cancelled, which runs nothing, and the file and terminal methods
// are ClientRefusals'.
type minionClient struct {
	acp.ClientRefusals
}

// SessionUpdate takes a minion's update.
func (*minionClient) SessionUpdate(context.Context, acp.SessionNotification) error { return nil }

// RequestPermission answers a minion's permission question cancelled.
func (*minionClient) RequestPermission(context.Context, acp.RequestPermissionRequest) (acp.RequestPermissionResponse, error) {
	return acp.RequestPermissionResponse{Outcome: acp.NewRequestPermissionOutcomeCancelled()}, nil
}
