package acpclient_test

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"

	acp "github.com/maccavelli/acp-go-sdk2"

	"github.com/maccavelli/gobble-cli/acpclient"
	"github.com/maccavelli/gobble-cli/acpclient/acptest"
	"github.com/maccavelli/gobble-cli/internal/testwait"
	"github.com/maccavelli/gobble-cli/jsonx"
)

// start runs agent in process and closes the connection when the test ends.
func start(t *testing.T, agent *acptest.ScriptAgent, opts acpclient.Options) *acpclient.Conn {
	t.Helper()
	c, err := acpclient.Start(t.Context(), agent.Serve, opts)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := c.Close(); err != nil {
			t.Error(err)
		}
	})
	return c
}

// collector gathers a session's updates.
type collector struct {
	mu      sync.Mutex
	updates []acpclient.Update
}

func (c *collector) on(u acpclient.Update) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.updates = append(c.updates, u)
}

func (c *collector) all() []acpclient.Update {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]acpclient.Update(nil), c.updates...)
}

func TestTranslate(t *testing.T) {
	agent := &acptest.ScriptAgent{Turns: []acptest.Turn{{Updates: []string{
		`{"sessionUpdate":"agent_message_chunk","content":{"type":"text","text":"hello"}}`,
		`{"sessionUpdate":"agent_thought_chunk","content":{"type":"text","text":"hmm"}}`,
		`{"sessionUpdate":"agent_message_chunk","content":{"type":"image","data":"AA==","mimeType":"image/png"}}`,
		`{"sessionUpdate":"tool_call","toolCallId":"t1","title":"read a.go","status":"pending"}`,
		`{"sessionUpdate":"tool_call_update","toolCallId":"t1","status":"completed","content":[` +
			`{"type":"content","content":{"type":"text","text":"package a"}},` +
			`{"type":"diff","path":` + jsonString(acptest.Abs("/w/a.go")) + `,"oldText":"x","newText":"y"},` +
			`{"type":"terminal","terminalId":"term-1"}]}`,
		`{"sessionUpdate":"plan","entries":[{"content":"step","priority":"high","status":"in_progress"}]}`,
		`{"sessionUpdate":"usage_update","used":1200,"size":200000,"cost":{"amount":0.25,"currency":"USD"}}`,
		`{"sessionUpdate":"available_commands_update","availableCommands":[{"name":"compact","description":"Compact","input":{"hint":"[instructions]"}},{"name":"usage","description":"Usage"}]}`,
		`{"sessionUpdate":"current_mode_update","currentModeId":"plan"}`,
		`{"sessionUpdate":"session_info_update","title":"my session"}`,
		`{"sessionUpdate":"config_option_update","configOptions":[]}`,
		`{"sessionUpdate":"gobble_future_update","x":1}`,
	}}}}
	c := start(t, agent, acpclient.Options{Name: "test", Version: "0.0.0", Params: true})
	var col collector
	s, err := c.NewSession(t.Context(), acptest.Abs("/w"), col.on)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Prompt(t.Context(), acpclient.Prompt{Text: "go"}); err != nil {
		t.Fatal(err)
	}
	got := col.all()
	wantKinds := []acpclient.Kind{acpclient.KindAgentText, acpclient.KindThought, acpclient.KindAgentText, acpclient.KindToolCall,
		acpclient.KindToolCallUpdate, acpclient.KindPlan, acpclient.KindUsage, acpclient.KindCommands, acpclient.KindMode,
		acpclient.KindSessionInfo, acpclient.KindOther, acpclient.KindOther}
	if len(got) != len(wantKinds) {
		t.Fatalf("got %d updates, want %d: %+v", len(got), len(wantKinds), got)
	}
	for i, k := range wantKinds {
		if got[i].Kind != k {
			t.Errorf("update %d: kind %v, want %v", i, got[i].Kind, k)
		}
		if !strings.Contains(string(got[i].Params), `"sessionId":"s1"`) || !strings.Contains(string(got[i].Params), `"sessionUpdate":`) {
			t.Errorf("update %d: params %s lack the session and the kind", i, got[i].Params)
		}
	}
	if cmds := got[7].Commands; len(cmds) != 2 || cmds[0] != (acpclient.Command{Name: "compact", Description: "Compact", Hint: "[instructions]"}) ||
		cmds[1].Name != "usage" || !slices.Equal(s.Commands(), cmds) {
		t.Errorf("commands = %+v, session commands %+v", cmds, s.Commands())
	}
	if got[8].ModeID != "plan" || got[9].Title != "my session" {
		t.Errorf("mode %q, title %q", got[8].ModeID, got[9].Title)
	}
	if got[0].Text != "hello" || got[1].Text != "hmm" || got[2].Block != "image" {
		t.Errorf("chunks = %+v %+v %+v", got[0], got[1], got[2])
	}
	if tc := got[3].Tool; tc.ID != "t1" || tc.Title != "read a.go" || tc.Status != "pending" {
		t.Errorf("tool call = %+v", tc)
	}
	up := got[4].Tool
	if up.Title != "" || up.Status != "completed" || len(up.Content) != 3 || up.Content[0].Text != "package a" ||
		up.Content[1].Diff == nil || *up.Content[1].Diff.OldText != "x" || up.Content[1].Diff.NewText != "y" || up.Content[2].Terminal != "term-1" {
		t.Errorf("tool call update = %+v", up)
	}
	if p := got[5].Plan; len(p) != 1 || p[0] != (acpclient.PlanEntry{Content: "step", Status: "in_progress", Priority: "high"}) {
		t.Errorf("plan = %+v", p)
	}
	if u := got[6].Context; u.Used != 1200 || u.Size != 200000 || u.Cost == nil || u.Cost.Amount != 0.25 || u.Cost.Currency != "USD" {
		t.Errorf("usage = %+v", u)
	}
	// Kind() names every variant, one with no Kind case included (0035-MADR D9).
	for i, want := range map[int]string{0: "agent_message_chunk", 10: "config_option_update", 11: "gobble_future_update"} {
		if got[i].Variant != want {
			t.Errorf("update %d: variant %q, want %q", i, got[i].Variant, want)
		}
	}
	if !strings.Contains(string(got[7].Params), `"available_commands_update"`) {
		t.Errorf("other update's params = %s", got[7].Params)
	}
}

// The same prompt sent by acpclient and by the SDK's own client carries the
// same params (0002-PLAN Phase 2 step 3).
func TestPromptParamsMatchSDKClient(t *testing.T) {
	const want = `{"prompt":[{"text":"hi","type":"text"}],"sessionId":"s1"}`

	ours := &acptest.ScriptAgent{Turns: []acptest.Turn{{}}}
	c := start(t, ours, acpclient.Options{})
	s, err := c.NewSession(t.Context(), acptest.Abs("/w"), func(acpclient.Update) {})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Prompt(t.Context(), acpclient.Prompt{Text: "hi"}); err != nil {
		t.Fatal(err)
	}

	theirs := &acptest.ScriptAgent{Turns: []acptest.Turn{{}}}
	toAgentR, toAgentW := io.Pipe()
	toClientR, toClientW := io.Pipe()
	go func() {
		err := theirs.Serve(t.Context(), toAgentR, toClientW)
		toClientW.CloseWithError(err) //nolint:errcheck,gosec // always nil
	}()
	t.Cleanup(func() { toAgentW.Close() }) //nolint:errcheck,gosec // test cleanup
	sdk := acp.NewClientSideConnection(&acptest.Client{}, toAgentW, toClientR, acp.WithLogger(slog.New(slog.DiscardHandler)))
	if _, err := sdk.Initialize(t.Context(), acp.InitializeRequest{ProtocolVersion: acp.ProtocolVersionNumber}); err != nil {
		t.Fatal(err)
	}
	sess, err := sdk.NewSession(t.Context(), acp.NewSessionRequest{Cwd: acptest.Abs("/w"), McpServers: []acp.McpServer{}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := sdk.Prompt(t.Context(), acp.PromptRequest{SessionId: sess.SessionId, Prompt: []acp.ContentBlock{acp.TextBlock("hi")}}); err != nil {
		t.Fatal(err)
	}

	got, sdkGot := ours.Prompts(), theirs.Prompts()
	if len(got) != 1 || len(sdkGot) != 1 || got[0] != sdkGot[0] || got[0] != want {
		t.Fatalf("acpclient sent %q, the SDK client sent %q; want both %s", got, sdkGot, want)
	}
}

// Context goes first, each its own text block marked for gobble's agent not
// to scan for @path; an empty one is left out; Text follows unmarked
// (0005-PLAN F3-4 deviation 1).
func TestPromptContext(t *testing.T) {
	file := "<file name=\"" + acptest.Abs("/w/a") + "\">\nx\n</file>"
	want := `{"prompt":[{"_meta":{"gobble":{"mentions":false}},"text":"piped","type":"text"},` +
		`{"_meta":{"gobble":{"mentions":false}},"text":` + jsonString(file) + `,"type":"text"},` +
		`{"text":"explain @a","type":"text"}],"sessionId":"s1"}`
	agent := &acptest.ScriptAgent{Turns: []acptest.Turn{{}}}
	c := start(t, agent, acpclient.Options{})
	s, err := c.NewSession(t.Context(), acptest.Abs("/w"), func(acpclient.Update) {})
	if err != nil {
		t.Fatal(err)
	}
	p := acpclient.Prompt{Context: []string{"piped", "", file}, Text: "explain @a"}
	if _, err := s.Prompt(t.Context(), p); err != nil {
		t.Fatal(err)
	}
	if got := agent.Prompts(); len(got) != 1 || got[0] != want {
		t.Fatalf("sent %q\nwant %s", got, want)
	}
}

func TestImagesUnsupported(t *testing.T) {
	agent := &acptest.ScriptAgent{Turns: []acptest.Turn{{}}}
	c := start(t, agent, acpclient.Options{})
	s, err := c.NewSession(t.Context(), acptest.Abs("/w"), func(acpclient.Update) {})
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.Prompt(t.Context(), acpclient.Prompt{Text: "see", Images: []acpclient.Image{{MIME: "image/png", Data: []byte{1}}}})
	if !errors.Is(err, acpclient.ErrImagesUnsupported) {
		t.Fatalf("err = %v, want ErrImagesUnsupported", err)
	}
	if n := len(agent.Prompts()); n != 0 {
		t.Fatalf("%d prompts reached the agent; the image must stop the turn before it is sent", n)
	}

	withImages := &acptest.ScriptAgent{Image: true, Turns: []acptest.Turn{{}}}
	c2 := start(t, withImages, acpclient.Options{})
	s2, err := c2.NewSession(t.Context(), acptest.Abs("/w"), func(acpclient.Update) {})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s2.Prompt(t.Context(), acpclient.Prompt{Images: []acpclient.Image{{MIME: "image/png", Data: []byte{1}}}}); err != nil {
		t.Fatal(err)
	}
	if p := withImages.Prompts(); len(p) != 1 || !strings.Contains(p[0], `"data":"AQ==","mimeType":"image/png","type":"image"`) {
		t.Fatalf("prompts = %q, want one base64 image block", p)
	}
}

func TestCancel(t *testing.T) {
	agent := &acptest.ScriptAgent{Turns: []acptest.Turn{{WaitCancel: true}}}
	c := start(t, agent, acpclient.Options{})
	s, err := c.NewSession(t.Context(), acptest.Abs("/w"), func(acpclient.Update) {})
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan acpclient.Result, 1)
	go func() {
		r, err := s.Prompt(t.Context(), acpclient.Prompt{Text: "wait"})
		if err != nil {
			t.Error(err)
		}
		done <- r
	}()
	waitFor(t, func() bool { return len(agent.Prompts()) == 1 })
	if err := s.Cancel(t.Context()); err != nil {
		t.Fatal(err)
	}
	if r := testwait.For(t, "the turn's end after session/cancel", done); r.StopReason != "cancelled" {
		t.Fatalf("stop reason %q, want cancelled", r.StopReason)
	}
	if err := s.Close(t.Context()); err != nil {
		t.Fatal(err)
	}
	want := []string{"initialize", "session/new", "session/prompt", "session/cancel", "session/close"}
	if got := agent.Methods(); strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("methods %v, want %v", got, want)
	}
}

// A full notification queue pauses the agent instead of dropping: with a
// queue of 1 and the update callback blocked, the prompt waits; released,
// every update arrives, once, in order, and the connection goes on
// (0040-MADR D1, D5). The connection runs over in-memory pipes in a
// synctest bubble: once every goroutine is blocked, the prompt must not
// have returned (0095-MADR T1, R2).
func TestBlockedUpdatesArriveInOrder(t *testing.T) {
	g := testwait.New(t)
	synctest.Test(t, func(t *testing.T) {
		updates := make([]string, 4)
		for i := range updates {
			updates[i] = fmt.Sprintf(`{"sessionUpdate":"agent_message_chunk","content":{"type":"text","text":"u%d"}}`, i)
		}
		agent := &acptest.ScriptAgent{Turns: []acptest.Turn{{Updates: updates}, {}}}
		c := start(t, agent, acpclient.Options{MaxQueued: 1})
		release := make(chan struct{})
		var mu sync.Mutex
		var got []string
		s, err := c.NewSession(t.Context(), acptest.Abs("/w"), func(u acpclient.Update) {
			<-release
			if u.Kind == acpclient.KindAgentText {
				mu.Lock()
				got = append(got, u.Text)
				mu.Unlock()
			}
		})
		if err != nil {
			t.Fatal(err)
		}
		done := make(chan error, 1)
		go func() {
			_, err := s.Prompt(t.Context(), acpclient.Prompt{Text: "flood"})
			done <- err
		}()
		synctest.Wait()
		select {
		case err := <-done:
			t.Fatalf("the prompt returned while its updates were held: %v", err)
		default:
		}
		close(release)
		if err := g.For(t, "the prompt after its updates' release", done); err != nil {
			t.Fatal(err)
		}
		mu.Lock()
		seen := slices.Clone(got)
		mu.Unlock()
		if want := []string{"u0", "u1", "u2", "u3"}; !slices.Equal(seen, want) {
			t.Fatalf("updates %q, want %q, each once, in order", seen, want)
		}
		if _, err := s.Prompt(t.Context(), acpclient.Prompt{Text: "still there"}); err != nil {
			t.Fatalf("the connection did not go on after the pause: %v", err)
		}
	})
}

// An agent that answers initialize with another protocol is refused.
func TestStartRefusesOtherProtocols(t *testing.T) {
	serve := func(_ context.Context, in io.Reader, out io.Writer) error {
		sc := bufio.NewScanner(in)
		if sc.Scan() {
			if _, err := io.WriteString(out, `{"jsonrpc":"2.0","id":1,"result":{"protocolVersion":2,"agentCapabilities":{},"authMethods":[]}}`+"\n"); err != nil {
				return err
			}
		}
		for sc.Scan() {
		}
		return sc.Err()
	}
	_, err := acpclient.Start(t.Context(), serve, acpclient.Options{})
	if err == nil || !strings.Contains(err.Error(), "agent speaks ACP protocol 2, want 1") {
		t.Fatalf("err = %v", err)
	}
}

// Updates sent before the session/new answer reach the new session's
// callback, as Phase 6's available_commands_update will.
func TestUpdatesBeforeNewSessionReturns(t *testing.T) {
	agent := &acptest.ScriptAgent{SessionUpdates: []string{`{"sessionUpdate":"available_commands_update","availableCommands":[]}`}}
	c := start(t, agent, acpclient.Options{Params: true})
	var col collector
	if _, err := c.NewSession(t.Context(), acptest.Abs("/w"), col.on); err != nil {
		t.Fatal(err)
	}
	if got := col.all(); len(got) != 1 || !strings.Contains(string(got[0].Params), "available_commands_update") {
		t.Fatalf("updates = %+v, want the one sent before session/new returned", got)
	}
}

// Without Options.Params, an update is translated and its Params is nil:
// no update is encoded that no one reads (0039-MADR D16; 0039-PLAN
// deviation 11).
func TestParamsOnlyWhenAsked(t *testing.T) {
	agent := &acptest.ScriptAgent{SessionUpdates: []string{`{"sessionUpdate":"available_commands_update","availableCommands":[]}`}}
	c := start(t, agent, acpclient.Options{})
	var col collector
	if _, err := c.NewSession(t.Context(), acptest.Abs("/w"), col.on); err != nil {
		t.Fatal(err)
	}
	if got := col.all(); len(got) != 1 || got[0].Kind != acpclient.KindCommands || got[0].Params != nil {
		t.Fatalf("updates = %+v, want one KindCommands with no params", got)
	}
}

// auth_required (-32000) is ErrAuthRequired; another error is not.
func TestAuthRequired(t *testing.T) {
	agent := &acptest.ScriptAgent{Turns: []acptest.Turn{{ErrCode: -32000, ErrMessage: "Authentication required"}, {ErrCode: -32603, ErrMessage: "boom"}}}
	c := start(t, agent, acpclient.Options{})
	s, err := c.NewSession(t.Context(), acptest.Abs("/w"), func(acpclient.Update) {})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Prompt(t.Context(), acpclient.Prompt{Text: "x"}); !errors.Is(err, acpclient.ErrAuthRequired) {
		t.Fatalf("err = %v, want ErrAuthRequired", err)
	}
	if _, err := s.Prompt(t.Context(), acpclient.Prompt{Text: "x"}); err == nil || errors.Is(err, acpclient.ErrAuthRequired) {
		t.Fatalf("err = %v, want a plain failure", err)
	}
}

func TestAgentInfo(t *testing.T) {
	c := start(t, &acptest.ScriptAgent{Image: true}, acpclient.Options{})
	if a := c.Agent(); a.Name != "script" || a.Version != "0.0.0" || !a.Image || a.LoadSession {
		t.Fatalf("agent = %+v", a)
	}
}

func waitFor(t *testing.T, cond func() bool) {
	t.Helper()
	testwait.Until(t, "waitFor's condition", cond)
}

// refusingAgent answers session/new as the SDK refuses an invalid value:
// -32602, with the detail in data.error.
type refusingAgent struct{ *acptest.ScriptAgent }

func (refusingAgent) NewSession(context.Context, acp.NewSessionRequest) (acp.NewSessionResponse, error) {
	return acp.NewSessionResponse{}, acp.NewInvalidParams(map[string]any{"error": `NewSessionRequest: cwd: "x" is not an absolute path`})
}

func (a refusingAgent) serve(ctx context.Context, in io.Reader, out io.Writer) error {
	conn := acp.NewAgentSideConnection(a, out, in, acp.WithLogger(slog.New(slog.DiscardHandler)))
	select {
	case <-conn.Done():
		return nil
	case <-ctx.Done():
		return context.Cause(ctx)
	}
}

// A -32602 the SDK writes carries its reason in data.error, and gobble's
// error says which value was refused, not "Invalid params" (0019-MADR D9).
func TestInvalidParamsCarriesReason(t *testing.T) {
	a := refusingAgent{&acptest.ScriptAgent{}}
	c, err := acpclient.Start(t.Context(), a.serve, acpclient.Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := c.Close(); err != nil {
			t.Error(err)
		}
	})
	_, err = c.NewSession(t.Context(), acptest.Abs("/w"), func(acpclient.Update) {})
	if !errors.Is(err, acpclient.ErrInvalidSession) || !strings.Contains(err.Error(), `cwd: "x" is not an absolute path`) {
		t.Fatalf("err = %v, want ErrInvalidSession naming the refused cwd", err)
	}
}

// jsonString is s as a JSON string literal, for a path inside raw JSON.
func jsonString(s string) string { return string(jsonx.Quote(s)) }
