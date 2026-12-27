package acpserver

import (
	acp "github.com/maccavelli/acp-go-sdk2"

	"github.com/maccavelli/gobble-cli/session"
)

// EntriesOf is live session id's entries.
func EntriesOf(a *Agent, id acp.SessionId) []session.Entry {
	a.mu.Lock()
	s := a.sessions[id]
	a.mu.Unlock()
	return s.log.Entries()
}

// WaitingOf is the number of waits live session id's turn is blocked in on its
// minions: above zero, the turn only waits and a cancel reaches that wait.
func WaitingOf(a *Agent, id acp.SessionId) int {
	a.mu.Lock()
	s := a.sessions[id]
	a.mu.Unlock()
	return s.inbox.Waiting()
}
