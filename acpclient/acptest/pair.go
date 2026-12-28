package acptest

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	acp "github.com/maccavelli/acp-go-sdk2"
	sdkacptest "github.com/maccavelli/acp-go-sdk2/acptest"

	"github.com/maccavelli/gobble-cli/internal/testwait"
)

// Conn is an agent and a client joined by in-memory pipes.
type Conn struct {
	Client *acp.ClientSideConnection
	Agent  *acp.AgentSideConnection
	// Recorder holds the client's side of the wire, as acp-go-sdk2's
	// acptest.ConnectRecorded records it: a Sent record went to the agent,
	// a Received one came from it, in the order the client wrote and read
	// them. acptest.ValidateGolden reads records so (0016-MADR D6).
	Recorder *sdkacptest.Recorder
}

// Pair connects agent to a new default Client and returns the client side
// and the recorder. The pipes close when the test ends.
func Pair(t testing.TB, agent acp.Agent) (*acp.ClientSideConnection, *sdkacptest.Recorder) {
	t.Helper()
	c := Connect(t, agent, &Client{})
	return c.Client, c.Recorder
}

// Connect joins agent and client over two pipes, records every frame on the
// client's side with acp-go-sdk2's acptest.Recorder, and returns both sides.
// An agent that sends notifications needs c.Agent: set it on the agent
// before the first request. The pipes close, and both connections and their
// handlers are awaited, when the test ends; one that never stops fails the
// test at its hang deadline, naming the wait, after every goroutine's stack
// (0031-MADR D5; 0095-MADR T9, R41). Called inside a synctest bubble, where
// the test's deadline cannot be read, the cleanup waits with no limit of its
// own, and synctest reports a bubble blocked for good.
func Connect(t testing.TB, agent acp.Agent, client acp.Client) *Conn {
	t.Helper()
	return connectGuarded(t, guard(t), agent, client)
}

// probe is a testing.TB through which guard asks testwait.New for t's
// guard: New reports a call on a synctest bubble's clock through Fatalf,
// which probe swallows, and returns nil.
type probe struct{ testing.TB }

func (probe) Helper() {}

func (probe) Fatalf(string, ...any) {}

func (p probe) Deadline() (time.Time, bool) {
	if d, ok := p.TB.(interface{ Deadline() (time.Time, bool) }); ok {
		return d.Deadline()
	}
	return time.Time{}, false
}

// guard is t's hang guard, or nil inside a synctest bubble (0095-MADR R41
// (7)).
func guard(t testing.TB) *testwait.Guard {
	return testwait.New(probe{TB: t})
}

// connectGuarded is Connect with its cleanup's hang guard g; a nil g waits
// with no limit.
func connectGuarded(t testing.TB, g *testwait.Guard, agent acp.Agent, client acp.Client) *Conn {
	t.Helper()
	rec := &sdkacptest.Recorder{}
	toAgentR, toAgentW := io.Pipe()
	toClientR, toClientW := io.Pipe()
	quiet := acp.WithLogger(slog.New(slog.DiscardHandler))
	c := &Conn{
		Agent:    acp.NewAgentSideConnection(agent, toClientW, toAgentR, quiet),
		Client:   acp.NewClientSideConnection(client, rec.Writer(toAgentW), rec.Reader(toClientR), quiet),
		Recorder: rec,
	}
	t.Cleanup(func() {
		for _, err := range []error{toAgentW.Close(), toClientW.Close()} {
			if err != nil {
				t.Errorf("acptest: close pipe: %v", err)
			}
		}
		ctx, cancel := context.Background(), context.CancelFunc(func() {})
		if g != nil {
			ctx, cancel = g.Context(t, "acptest: both connections and their handlers to stop after their pipes closed")
		}
		defer cancel()
		for _, conn := range []*acp.Connection{c.Agent.Connection(), c.Client.Connection()} {
			if err := conn.WaitContext(ctx); err != nil && ctx.Err() != nil {
				return // the guard has failed t, naming the wait
			}
		}
	})
	return c
}
