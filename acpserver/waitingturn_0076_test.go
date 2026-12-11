package acpserver_test

import (
	"context"
	"fmt"
	"iter"
	"runtime"
	"sync"
	"testing"
	"time"

	acp "github.com/maccavelli/acp-go-sdk2"

	"github.com/maccavelli/gobble-cli/acpclient/acptest"
	"github.com/maccavelli/gobble-cli/acpserver"
	"github.com/maccavelli/gobble-cli/llm"
	"github.com/maccavelli/gobble-cli/llm/llmtest"
	"github.com/maccavelli/gobble-cli/llm/provider"
	"github.com/maccavelli/gobble-cli/session"
	"github.com/maccavelli/gobble-cli/tool"
	"github.com/maccavelli/gobble-cli/tool/builtin"
)

// endlessModel is a model whose call runs until its context ends: entered
// closes as the call starts, ended as its context ends it.
type endlessModel struct {
	*llmtest.Script
	entered, ended chan struct{}
	once           sync.Once
}

func (m *endlessModel) Stream(ctx context.Context, _ *llm.Request) iter.Seq2[llm.Event, error] {
	return func(yield func(llm.Event, error) bool) {
		m.once.Do(func() { close(m.entered) })
		<-ctx.Done()
		close(m.ended)
		yield(nil, ctx.Err())
	}
}

// Until P11b gives a turn that only waits on its minions a prompt of its own
// (R143), such a turn runs with no input read: session/cancel ends it and its
// tree, the minion cancelled, and the client sends no steer or follow-up
// (0076-MADR R404, on the real in-process Agent, the owner's ruling of
// 2026-12-08, "acpserver test, real Agent (Recommended)").
func TestWaitingTurnInterim_0076(t *testing.T) {
	store := session.NewMemoryStore()
	minion := &endlessModel{Script: llmtest.NewScript(), entered: make(chan struct{}), ended: make(chan struct{})}
	root := llmtest.NewScript(llmtest.ToolCall("c1", "minion", `{"description":"look","prompt":"the task"}`), llmtest.Text("started it"))
	n := 0
	a := acpserver.New(acpserver.Options{Store: store, Tools: []tool.Tool{builtin.Read()},
		NewID: func() string { n++; return fmt.Sprintf("s%d", n) },
		Models: func() acpserver.ModelChoice {
			return acpserver.ModelChoice{Provider: "p", Default: "m", Models: []string{"m"}}
		},
		Settings: func(string) acpserver.SessionSettings {
			return acpserver.SessionSettings{Subagents: acpserver.SubagentSettings{Enabled: true}}
		},
		Provider: func(_ *provider.ModelData, sid string, _ llm.Retry) (llm.Provider, error) {
			if sid == "s1" {
				return root, nil
			}
			return minion, nil
		}})
	acpserver.OfferMinions(a)
	client := &acptest.Client{Allow: true}
	c := acptest.Connect(t, a, client)
	a.SetConnection(c.Agent)
	t.Cleanup(func() { _ = a.Close() }) //nolint:errcheck // the test's own agent, closed at its end
	if _, err := c.Client.Initialize(t.Context(), acp.InitializeRequest{ProtocolVersion: acp.ProtocolVersionNumber}); err != nil {
		t.Fatal(err)
	}
	sess, err := c.Client.NewSession(t.Context(), acp.NewSessionRequest{Cwd: t.TempDir(), McpServers: []acp.McpServer{}})
	if err != nil {
		t.Fatal(err)
	}
	type answer struct {
		resp acp.PromptResponse
		err  error
	}
	done := make(chan answer, 1)
	go func() {
		resp, err := c.Client.Prompt(t.Context(), acp.PromptRequest{SessionId: sess.SessionId, Prompt: []acp.ContentBlock{acp.TextBlock("start a minion")}})
		done <- answer{resp, err}
	}()
	<-minion.entered // the minion runs
	// The root's turn is waiting on it, not still on its way there: the cancel
	// must reach the wait (bounded by the test's deadline, no fixed sleep).
	deadline, ok := t.Deadline()
	if !ok {
		deadline = time.Now().Add(time.Minute)
	}
	for acpserver.WaitingOf(a, sess.SessionId) == 0 {
		if time.Now().After(deadline) {
			t.Fatal("[R404] the root's turn never waited on its minion")
		}
		runtime.Gosched()
	}
	if err := c.Client.Cancel(t.Context(), acp.CancelNotification{SessionId: sess.SessionId}); err != nil {
		t.Fatal(err)
	}
	r := <-done
	if r.err != nil || r.resp.StopReason != acp.StopReasonCancelled {
		t.Fatalf("[R404] the cancelled turn answered %q, %v, want cancelled", r.resp.StopReason, r.err)
	}
	select {
	case <-minion.ended:
	default:
		t.Error("[R404,R446] the response came before the minion's call was cancelled")
	}
	ended := ""
	for _, e := range acpserver.EntriesOf(a, sess.SessionId) {
		if e.CustomType == "gobble.minion_end" {
			ended = string(e.Data)
		}
	}
	if want := `"status":"cancelled"`; ended == "" || !contains(ended, want) {
		t.Errorf("[R404,R446] the minion's end entry is %q, want it %s", ended, want)
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
