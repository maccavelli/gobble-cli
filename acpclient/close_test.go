package acpclient_test

import (
	"context"
	"errors"
	"io"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/maccavelli/acp-go-sdk2/agentproc"

	"github.com/maccavelli/gobble-cli/acpclient"
	"github.com/maccavelli/gobble-cli/acpclient/acptest"
	"github.com/maccavelli/gobble-cli/internal/testwait"
)

// handled starts a connection to an agent whose one turn sends a message
// chunk, and a session whose handler runs hold on that chunk; it returns
// the connection once the handler is running. It runs inside a synctest
// bubble, with g made before it (0095-MADR R41 (6)).
func handled(t *testing.T, g *testwait.Guard, hold func()) *acpclient.Conn {
	t.Helper()
	agent := &acptest.ScriptAgent{Turns: []acptest.Turn{{Updates: []string{
		`{"sessionUpdate":"agent_message_chunk","content":{"type":"text","text":"hi"}}`}}}}
	c, err := acpclient.Start(t.Context(), agent.Serve, acpclient.Options{})
	if err != nil {
		t.Fatal(err)
	}
	entered := make(chan struct{})
	var once sync.Once
	s, err := c.NewSession(t.Context(), acptest.Abs("/w"), func(u acpclient.Update) {
		if u.Kind == acpclient.KindAgentText {
			once.Do(func() { close(entered) })
			hold()
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	go func() { _, _ = s.Prompt(context.WithoutCancel(t.Context()), acpclient.Prompt{Text: "hi"}) }() //nolint:errcheck // the turn ends with the connection
	g.For(t, "the session's handler to run", entered)
	return c
}

// Close returns only once the session's update handlers have (0031-MADR
// D5). The handler holds until the test releases it; once every goroutine
// in the bubble is blocked, Close must still be waiting (0095-MADR T5, T1).
func TestCloseWaitsForHandlers(t *testing.T) {
	g := testwait.New(t)
	synctest.Test(t, func(t *testing.T) {
		var finished atomic.Bool
		release := make(chan struct{})
		c := handled(t, g, func() {
			<-release
			finished.Store(true)
		})
		closed := make(chan error, 1)
		go func() { closed <- c.Close() }()
		synctest.Wait()
		select {
		case err := <-closed:
			t.Fatalf("Close returned (%v) while a session update was still being handled", err)
		default:
		}
		close(release)
		if err := g.For(t, "Close after the handler's release", closed); err != nil {
			t.Fatal(err)
		}
		if !finished.Load() {
			t.Fatal("Close returned while a session update was still being handled")
		}
	})
}

// A handler that never returns holds Close no longer than its timeout, and
// Close says so (0031-MADR D5). In a bubble, Close returns at exactly its
// timeout of virtual time (0095-MADR T1).
func TestCloseBoundedWhenAHandlerHangs(t *testing.T) {
	g := testwait.New(t)
	synctest.Test(t, func(t *testing.T) {
		const timeout = 300 * time.Millisecond
		acpclient.SetCloseTimeout(t, timeout)
		release := make(chan struct{})
		t.Cleanup(func() { close(release) })
		c := handled(t, g, func() { <-release })
		start := time.Now()
		closed := make(chan error, 1)
		go func() { closed <- c.Close() }()
		err := g.For(t, "Close with a handler that hangs", closed)
		if err == nil || !strings.Contains(err.Error(), "did not stop") {
			t.Fatalf("Close: %v, want an error saying the handlers did not stop", err)
		}
		if d := time.Since(start); d != timeout {
			t.Fatalf("Close took %v of virtual time, want exactly its timeout of %v", d, timeout)
		}
	})
}

// An agent that answers initialize, then ignores its input's end and its
// context, is abandoned, and Close says so (0035-MADR D12). Close's timeout
// is an hour, so only the abandon, which the test asks for through
// agentproc's Process.Abandon, ends Close's wait; without it the test hangs
// and go test's -timeout names it (0095-MADR R19, R30).
func TestCloseAbandonsAStuckAgent(t *testing.T) {
	acpclient.SetCloseTimeout(t, time.Hour)
	release := make(chan struct{})
	t.Cleanup(func() { close(release) })
	agent := &acptest.ScriptAgent{}
	stuck := func(ctx context.Context, in io.Reader, out io.Writer) error {
		err := agent.Serve(context.WithoutCancel(ctx), in, out)
		<-release
		return err
	}
	c, err := acpclient.Start(t.Context(), stuck, acpclient.Options{})
	if err != nil {
		t.Fatal(err)
	}
	acpclient.AbandonAgent(c)
	err = c.Close()
	if !errors.Is(err, agentproc.ErrAbandoned) {
		t.Fatalf("Close: %v, want an error matching agentproc.ErrAbandoned", err)
	}
}
