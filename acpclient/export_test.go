package acpclient

import (
	"testing"
	"time"
)

// SetCloseTimeout makes Close wait at most d for the rest of t.
func SetCloseTimeout(t testing.TB, d time.Duration) {
	old := closeTimeout
	closeTimeout = d
	t.Cleanup(func() { closeTimeout = old })
}

// AbandonAgent ends the abandonment's grace of c's agent at once, through
// agentproc's Process.Abandon (acp-go-sdk2 0067-MADR).
func AbandonAgent(c *Conn) { c.proc.Abandon() }
