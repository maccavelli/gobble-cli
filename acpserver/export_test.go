package acpserver

import (
	acp "github.com/maccavelli/acp-go-sdk2"

	"github.com/maccavelli/gobble-cli/session"
)

// OfferMinions is the tests' own switch: it offers a root's minion tool, which
// production keeps out of every turn until P12 (0076-MADR R341, R404). It is
// visible to this package's external tests only.
func OfferMinions(a *Agent) { a.offerMinions = true }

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
