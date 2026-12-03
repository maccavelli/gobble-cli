package acpserver

import (
	"context"
	"sync"

	acp "github.com/maccavelli/acp-go-sdk2"
)

// minionClient is the acp.Client of a minion link's parent side (0076-MADR
// O5). It follows each running minion's updates for its report and its
// progress (R24, R58), and answers nothing on its behalf: files, terminals
// and permission questions are forwarded in P5d (R21, R46); until then a
// permission question is answered cancelled, which runs nothing, and the
// file and terminal methods are ClientRefusals'.
type minionClient struct {
	acp.ClientRefusals
	mu   sync.Mutex
	runs map[acp.SessionId]*minionRun
}

// track follows run's updates; untrack stops.
func (c *minionClient) track(run *minionRun) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.runs[run.id] = run
}

func (c *minionClient) untrack(id acp.SessionId) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.runs, id)
}

// SessionUpdate takes a minion's update: a tool call starts a step, and
// the text after a run's last tool call is its report (R24, R58). An
// update for a minion no run follows is dropped.
func (c *minionClient) SessionUpdate(_ context.Context, n acp.SessionNotification) error {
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

// RequestPermission answers a minion's permission question cancelled.
func (*minionClient) RequestPermission(context.Context, acp.RequestPermissionRequest) (acp.RequestPermissionResponse, error) {
	return acp.RequestPermissionResponse{Outcome: acp.NewRequestPermissionOutcomeCancelled()}, nil
}

// changing are the tool kinds whose locations are files a minion changed
// (R24's Locations).
var changing = []acp.ToolKind{acp.ToolKindEdit, acp.ToolKindDelete, acp.ToolKindMove}

// maxProgressLines is how many of a minion's steps its progress shows
// (R58).
const maxProgressLines = 5
