package acptest

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	acp "github.com/maccavelli/acp-go-sdk2"

	"github.com/maccavelli/gobble-cli/internal/testwait"
)

// cleanupTB is a testing.TB whose cleanups the test runs itself, recording
// the errors they report.
type cleanupTB struct {
	testing.TB
	mu       sync.Mutex
	cleanups []func()
	errs     []string
}

func (c *cleanupTB) Helper() {}

func (c *cleanupTB) Cleanup(f func()) { c.cleanups = append(c.cleanups, f) }

func (c *cleanupTB) Errorf(format string, args ...any) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.errs = append(c.errs, fmt.Sprintf(format, args...))
}

func (c *cleanupTB) run() {
	for _, f := range slices.Backward(c.cleanups) {
		f()
	}
}

// hangClient's session/update handler holds until release closes,
// whatever its context says. Notifications are handled off the reader, so
// the connection still sees its input end.
type hangClient struct {
	Client
	entered, release chan struct{}
	once             sync.Once
}

func (c *hangClient) SessionUpdate(context.Context, acp.SessionNotification) error {
	c.once.Do(func() { close(c.entered) })
	<-c.release
	return nil
}

// Connect's cleanup fails a test whose client's handler outlives the
// connection, at its hang deadline (0031-MADR D5; 0095-MADR T9, R41). In a
// synctest bubble that deadline is exactly testwait.BubbleBudget of virtual
// time from the bubble's start (0095-MADR T1, R41 (9)).
func TestCleanupWaitsForHandlers(t *testing.T) {
	if _, ok := t.Deadline(); !ok {
		t.Skip("the cleanup reports at the hang deadline, which -timeout 0 removes")
	}
	g := testwait.New(t)
	synctest.Test(t, func(t *testing.T) {
		agent := &stubAgent{}
		client := &hangClient{entered: make(chan struct{}), release: make(chan struct{})}
		t.Cleanup(func() { close(client.release) })
		fake := &cleanupTB{TB: t}
		c := connectGuarded(fake, g, agent, client)
		agent.conn = c.Agent
		initialize(t, c.Client)
		if _, err := c.Client.NewSession(t.Context(), acp.NewSessionRequest{Cwd: Abs("/work"), McpServers: []acp.McpServer{}}); err != nil {
			t.Fatal(err)
		}
		// The prompt's answer waits for its update to be handled, which holds.
		go func() { //nolint:errcheck // the prompt ends with the connection
			_, _ = c.Client.Prompt(context.WithoutCancel(t.Context()), acp.PromptRequest{SessionId: "s1",
				Prompt: []acp.ContentBlock{acp.TextBlock("hi")}})
		}()
		g.For(t, "the client's update handler to run", client.entered)
		fake.run()
		t.Logf("the cleanup reported %q", fake.errs)
		if len(fake.errs) == 0 {
			t.Fatal("the cleanup passed with the client's update handler still running")
		}
		if !strings.Contains(fake.errs[0], "both connections and their handlers to stop") {
			t.Fatalf("the cleanup reported %q, want the hang guard naming the connections' wait", fake.errs[0])
		}
		if now, want := time.Now(), testwait.Epoch.Add(testwait.BubbleBudget); !now.Equal(want) {
			t.Fatalf("the cleanup reported at %v, want exactly the bubble's hang deadline %v", now, want)
		}
	})
}
