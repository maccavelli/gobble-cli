package acpserver

import (
	"context"
	"errors"
	"fmt"
	"io"
	"iter"
	"log/slog"
	"path/filepath"
	"regexp"
	"sync"
	"testing"
	"time"

	acp "github.com/maccavelli/acp-go-sdk2"
	sdkacptest "github.com/maccavelli/acp-go-sdk2/acptest"
	"github.com/maccavelli/gobble-cli/acpext"

	"github.com/maccavelli/gobble-cli/acpclient/acptest"
	"github.com/maccavelli/gobble-cli/internal/testwait"
	"github.com/maccavelli/gobble-cli/jsonx"
	"github.com/maccavelli/gobble-cli/llm"
	"github.com/maccavelli/gobble-cli/llm/llmtest"
	"github.com/maccavelli/gobble-cli/llm/provider"
	"github.com/maccavelli/gobble-cli/permission"
	"github.com/maccavelli/gobble-cli/session"
	"github.com/maccavelli/gobble-cli/session/jsonl"
	"github.com/maccavelli/gobble-cli/tool"
	"github.com/maccavelli/gobble-cli/tool/builtin"
)

// counterIDs makes s1, s2, … so transcripts are deterministic.
func counterIDs() func() string {
	var mu sync.Mutex // background minions start from calls that run together (0076-MADR R25)
	n := 0
	return func() string {
		mu.Lock()
		defer mu.Unlock()
		n++
		return fmt.Sprintf("s%d", n)
	}
}

func connect(t *testing.T) (*acptest.Conn, *acptest.Client) {
	t.Helper()
	return connectWith(t, llmtest.NewScript(llmtest.Text("hello gobble")), &acptest.Client{})
}

// connectWith joins an agent on model p, with the built-in tools, to client.
func connectWith(t *testing.T, p llm.Provider, client *acptest.Client) (*acptest.Conn, *acptest.Client) {
	t.Helper()
	agent := New(Options{Version: "1.2.3", NewID: counterIDs(), Provider: func(*provider.ModelData, string, llm.Retry) (llm.Provider, error) { return p, nil }})
	c := acptest.Connect(t, agent, client)
	agent.SetConnection(c.Agent)
	return c, client
}

// testAuth is ACP authentication over two test providers, one with a
// login and one with a key alone; only "keyed" has a credential (0005-PLAN
// F4-3c-2 deviation 1).
var testAuth = AuthOptions{
	Providers: func() []acpext.AuthProvider {
		return []acpext.AuthProvider{
			{ID: "grok", Name: "Grok (xAI)", Command: "gobble auth login grok", Login: true},
			{ID: "keyed", Name: "Keyed", Command: "gobble auth login keyed --api-key -"},
		}
	},
	Has: func(id string) bool { return id == "keyed" },
}

func initialize(t *testing.T, c *acp.ClientSideConnection) acp.InitializeResponse {
	t.Helper()
	resp, err := c.Initialize(t.Context(), acp.InitializeRequest{
		ProtocolVersion: acp.ProtocolVersionNumber,
		ClientInfo:      &acp.Implementation{Name: "test", Version: "0.0.0"},
	})
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

// Initialize → NewSession → Prompt → CloseSession through the SDK's client,
// against a golden transcript (0002-PLAN Phase 1 step 4; the scripted model
// of Phase 3 replaced the echo).
func TestSession(t *testing.T) {
	// A fixed tool set: the default adds powershell on Windows, which would
	// change the usage estimate the golden records (0005-PLAN F1b,
	// deviation 1).
	// The prompt names linux and /work on every host, so the size is too
	// (0005-PLAN F3-1 deviation 5; 0019-PLAN P4 deviation 4).
	agent := New(Options{Version: "1.2.3", NewID: counterIDs(), Tools: []tool.Tool{builtin.Read(), builtin.Write(), builtin.Edit(), builtin.Bash()},
		Provider: func(*provider.ModelData, string, llm.Retry) (llm.Provider, error) {
			return llmtest.NewScript(llmtest.Text("hello gobble")), nil
		},
		Prompt: PromptOptions{GOOS: "linux", cwd: "/work"}, Auth: testAuth})
	client := &acptest.Client{}
	c := acptest.Connect(t, agent, client)
	agent.SetConnection(c.Agent)
	resp := initialize(t, c.Client)
	if resp.ProtocolVersion != 1 {
		t.Fatalf("protocol version %d, want 1", resp.ProtocolVersion)
	}
	if resp.AgentInfo == nil || resp.AgentInfo.Name != "gobble" || resp.AgentInfo.Title == nil || *resp.AgentInfo.Title != "gobble" {
		t.Fatalf("agentInfo = %+v, want gobble/gobble", resp.AgentInfo)
	}
	sess, err := c.Client.NewSession(t.Context(), acp.NewSessionRequest{Cwd: acptest.Abs("/work"), McpServers: []acp.McpServer{}})
	if err != nil || sess.SessionId != "s1" {
		t.Fatalf("new session = %+v, %v", sess, err)
	}
	pr, err := c.Client.Prompt(t.Context(), acp.PromptRequest{SessionId: sess.SessionId,
		Prompt: []acp.ContentBlock{acp.TextBlock("hello"), acp.TextBlock("gobble")}})
	if err != nil || pr.StopReason != acp.StopReasonEndTurn {
		t.Fatalf("prompt = %+v, %v", pr, err)
	}
	if _, err := c.Client.CloseSession(t.Context(), acp.CloseSessionRequest{SessionId: sess.SessionId}); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := testwait.Context(t, "the recorder's 13 frames")
	defer cancel()
	if err := c.Recorder.Wait(ctx, 13); err != nil {
		t.Fatal(err)
	}
	// session/new's three frames (0002-PLAN Phase 6), then the reply's
	// chunk and its usage_update.
	updates := client.Updates()
	if len(updates) != 5 || updates[0].Update.AvailableCommandsUpdate == nil || updates[1].Update.CurrentModeUpdate == nil ||
		updates[2].Update.UsageUpdate == nil || updates[3].Update.AgentMessageChunk == nil ||
		updates[3].Update.AgentMessageChunk.Content.Text == nil ||
		updates[3].Update.AgentMessageChunk.Content.Text.Text != "hello gobble" || updates[4].Update.UsageUpdate == nil {
		t.Fatalf("updates = %+v, want the session's frames, the reply's chunk, then usage_update", updates)
	}
	sdkacptest.Golden(t, filepath.Join("testdata", "session.golden"), acptest.HostIndependent(c.Recorder.Records()))
	sdkacptest.ValidateGolden(t, c.Recorder.Records())
}

// The advertised set is exactly what is implemented. A later phase that
// turns a capability on changes this test on purpose (0002-PLAN amendment
// of 2026-10-05). Phase 4 turned on loading, listing and resuming; Phase 5
// turned on MCP over streamable HTTP; 0005-PLAN F1a turned on additional
// directories; 0054-PLAN P2 turned on a client's system prompt, in append
// mode alone.
func TestCapabilitiesAreHonest(t *testing.T) {
	c, _ := connect(t)
	got := initialize(t, c.Client).AgentCapabilities
	switch {
	case got.SessionCapabilities.AdditionalDirectories == nil:
		t.Error("additional directories are implemented (0005-PLAN F1a) and must be advertised")
	case !got.LoadSession:
		t.Error("loadSession is implemented (Phase 4) and must be advertised")
	case got.SessionCapabilities.List == nil, got.SessionCapabilities.Resume == nil:
		t.Error("session list and resume are implemented (Phase 4) and must be advertised")
	case got.SessionCapabilities.Close == nil:
		t.Error("session close is implemented and must be advertised")
	case got.SessionCapabilities.SystemPrompt == nil:
		t.Error("a client's system prompt is honoured in append mode (0054-MADR D7) and must be advertised")
	case got.SessionCapabilities.SystemPrompt.Mode != nil && got.SessionCapabilities.SystemPrompt.Mode.Override != nil:
		t.Error("systemPrompt.mode.override advertised; override is not offered (0054-MADR Q2)")
	//lint:ignore SA1019 acp-go-sdk2 keeps this unstable-schema name under v1 (0035-MADR D6)
	case got.SessionCapabilities.Fork != nil, got.SessionCapabilities.Delete != nil: //nolint:staticcheck // as the lint:ignore above
		t.Error("session fork or delete advertised; neither is implemented")
	case !got.McpCapabilities.Http:
		t.Error("MCP over streamable HTTP is implemented (Phase 5) and must be advertised")
	//lint:ignore SA1019 acp-go-sdk2 keeps this unstable-schema name under v1 (0035-MADR D6)
	case got.McpCapabilities.Sse, got.McpCapabilities.Acp: //nolint:staticcheck // as the lint:ignore above
		t.Error("MCP over SSE or ACP advertised; neither is offered")
	case !got.PromptCapabilities.EmbeddedContext:
		t.Error("resource blocks are read (0005-PLAN F3-4) and embeddedContext must be advertised")
	case got.PromptCapabilities.Audio:
		t.Error("audio advertised; audio stays false")
	case got.PromptCapabilities.Image:
		t.Error("image advertised; this default model does not take images")
	}
	t.Run("a default that takes images", func(t *testing.T) {
		caps := promptCaps(t, []string{"text", "image"}, true, nil)
		if !caps.Image || caps.Audio {
			t.Fatalf("image %v audio %v, want image true and audio false", caps.Image, caps.Audio)
		}
	})
	t.Run("text only", func(t *testing.T) {
		caps := promptCaps(t, []string{"text"}, true, nil)
		if caps.Image || caps.Audio {
			t.Fatalf("image %v audio %v, want both false", caps.Image, caps.Audio)
		}
	})
	t.Run("unknown facts on a provider that takes images", func(t *testing.T) {
		caps := promptCaps(t, nil, true, nil)
		if !caps.Image || caps.Audio {
			t.Fatalf("image %v audio %v, want image true and audio false", caps.Image, caps.Audio)
		}
	})
	t.Run("no credential", func(t *testing.T) {
		caps := promptCaps(t, nil, true, fmt.Errorf("%w: no model credential", llm.ErrAuth))
		if caps.Image || caps.Audio {
			t.Fatalf("image %v audio %v, want both false", caps.Image, caps.Audio)
		}
	})
}

// promptCaps is initialize's prompt capabilities for a default model whose
// facts input is input. images is the provider's ImageInput. provErr, when
// set, is what building the provider returns (0036-MADR D8).
func promptCaps(t *testing.T, input []string, images bool, provErr error) acp.PromptCapabilities {
	t.Helper()
	script := llmtest.NewScript(llmtest.Text("hello")).WithCapabilities(llm.Capabilities{ImageInput: images})
	agent := New(Options{
		Version: "1.2.3", NewID: counterIDs(),
		Provider: func(*provider.ModelData, string, llm.Retry) (llm.Provider, error) {
			if provErr != nil {
				return nil, provErr
			}
			return script, nil
		},
		Models: func() ModelChoice { return ModelChoice{Provider: "openai", Default: "m", Models: []string{"m"}} },
		ModelInfo: func(_ *provider.ModelData, provider, model string) llm.Model {
			return llm.Model{Provider: provider, ID: model, Input: input}
		},
	})
	conn := acptest.Connect(t, agent, &acptest.Client{})
	agent.SetConnection(conn.Agent)
	return initialize(t, conn.Client).AgentCapabilities.PromptCapabilities
}

var semver = regexp.MustCompile(`^(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)(-[0-9A-Za-z.-]+)?(\+[0-9A-Za-z.-]+)?$`)

func TestVersionIsSemVer(t *testing.T) {
	for _, v := range []string{"1.2.3", "0.0.0-dev+4e25c8a01234.dirty"} {
		agent := New(Options{Version: v})
		resp, err := agent.Initialize(t.Context(), acp.InitializeRequest{ProtocolVersion: 1})
		if err != nil || !semver.MatchString(resp.AgentInfo.Version) {
			t.Fatalf("agentInfo.version = %q, %v", resp.AgentInfo.Version, err)
		}
	}
}

func requestCode(t *testing.T, err error) int {
	t.Helper()
	var re *acp.RequestError
	if !errors.As(err, &re) {
		t.Fatalf("err = %v, want a JSON-RPC error", err)
	}
	return re.Code
}

func TestErrors(t *testing.T) {
	c, _ := connect(t)
	initialize(t, c.Client)
	_, err := c.Client.Prompt(t.Context(), acp.PromptRequest{SessionId: "nope", Prompt: []acp.ContentBlock{acp.TextBlock("x")}})
	if code := requestCode(t, err); code != -32602 {
		t.Fatalf("prompt to an unknown session: code %d, want -32602", code)
	}
	_, err = c.Client.CloseSession(t.Context(), acp.CloseSessionRequest{SessionId: "nope"})
	if code := requestCode(t, err); code != -32602 {
		t.Fatalf("close of an unknown session: code %d, want -32602", code)
	}
	_, err = c.Client.SetSessionMode(t.Context(), acp.SetSessionModeRequest{SessionId: "nope", ModeId: "plan"})
	if code := requestCode(t, err); code != -32602 {
		t.Fatalf("session/set_mode on an unknown session: code %d, want -32602 (Phase 6 implements it)", code)
	}
	// The SDK refuses an id the agent did not advertise on both sides
	// (acp-go-sdk2's 0049-MADR S8): the typed client sends nothing, and a
	// raw request is answered -32602, the answer 0005-PLAN F4-3c decision 4
	// records.
	if _, err := c.Client.Authenticate(t.Context(), acp.AuthenticateRequest{MethodId: "x"}); !errors.Is(err, acp.ErrUnadvertisedAuthMethod) {
		t.Fatalf("authenticate with an unknown method: %v, want the SDK's ErrUnadvertisedAuthMethod", err)
	}
	_, err = acp.SendRequest[acp.AuthenticateResponse](c.Client.Connection(), t.Context(), acp.AgentMethodAuthenticate, acp.AuthenticateRequest{MethodId: "x"})
	if code := requestCode(t, err); code != -32602 {
		t.Fatalf("a raw authenticate with an unknown method: code %d, want -32602 (0005-PLAN F4-3c decision 4)", code)
	}
}

func TestDefaultIDsAreUUIDv7(t *testing.T) {
	a := New(Options{Version: "1.0.0"})
	resp, err := a.NewSession(t.Context(), acp.NewSessionRequest{Cwd: "/w"})
	if err != nil || !regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-7[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`).MatchString(string(resp.SessionId)) {
		t.Fatalf("session id %q, %v; want a UUIDv7", resp.SessionId, err)
	}
}

// served runs Serve with opts over pipes, with client on the other end, as
// `gobble acp` serves a client; the connection is initialized.
func served(t *testing.T, opts Options, client acp.Client) *acptest.Conn {
	t.Helper()
	toAgentR, toAgentW := io.Pipe()
	toClientR, toClientW := io.Pipe()
	done := make(chan error, 1)
	go func() {
		done <- Serve(context.WithoutCancel(t.Context()), toAgentR, toClientW, ServeOptions{Agent: opts})
		_ = toClientW.Close() //nolint:errcheck // test pipe
	}()
	cc := acp.NewClientSideConnection(client, toAgentW, toClientR, acp.WithLogger(slog.New(slog.DiscardHandler)))
	t.Cleanup(func() {
		if err := toAgentW.Close(); err != nil {
			t.Error(err)
		}
		waitEvent(t, "Serve's return after its input closed", done)
	})
	initialize(t, cc)
	return &acptest.Conn{Client: cc}
}

// A second prompt during a turn is refused -32600 by gobble, and the first
// turn is not cancelled: Serve passes every prompt to the agent (0016-MADR
// A1).
func TestOverlapRefusesSecond(t *testing.T) {
	model := llmtest.NewScript(writeCall(t), llmtest.Text("a"))
	client := newHoldClient()
	c := served(t, Options{Version: "1.2.3", Provider: func(*provider.ModelData, string, llm.Retry) (llm.Provider, error) { return model, nil },
		Models: func() ModelChoice { return testModels }, Store: jsonl.New(t.TempDir(), jsonl.Options{})}, client)
	id := newSession(t, c, t.TempDir(), nil).SessionId
	done := startPrompt(t, c, id, "go")
	client.waitAsked(t)
	_, err := c.Client.Prompt(t.Context(), acp.PromptRequest{SessionId: id, Prompt: []acp.ContentBlock{acp.TextBlock("again")}})
	if code, text := errText(t, err); code != -32600 || text != "a prompt is already running" {
		t.Errorf("a second prompt: %d %q, want -32600 a prompt is already running", code, text)
	}
	client.answer <- true
	if resp := waitPrompt(t, done); resp.StopReason != acp.StopReasonEndTurn {
		t.Errorf("the first turn stopped %q, want end_turn: the second prompt must not cancel it", resp.StopReason)
	}
}

// slowStop is a model whose stream starts, then blocks until its context
// ends, then, once it has said so on stopping, waits for release before it
// stops: a turn still unwinding when session/close arrives, held by the
// test, not by a sleep (0095-MADR T5).
type slowStop struct{ started, stopping, release chan struct{} }

func newSlowStop() slowStop {
	return slowStop{started: make(chan struct{}, 1), stopping: make(chan struct{}, 1), release: make(chan struct{})}
}

func (slowStop) ID() string                     { return "slow" }
func (slowStop) Capabilities() llm.Capabilities { return llm.Capabilities{} }
func (s slowStop) Stream(ctx context.Context, _ *llm.Request) iter.Seq2[llm.Event, error] {
	return func(yield func(llm.Event, error) bool) {
		s.started <- struct{}{}
		<-ctx.Done()
		s.stopping <- struct{}{}
		<-s.release
		yield(nil, ctx.Err())
	}
}

// session/close during a turn returns after the turn's last entry is
// written: the SDK cancels the turn, and CloseSession waits for it before
// closing the log (0016-MADR A1). closeWait is an hour, so a close that
// waits for it instead of the turn's release hangs, and -timeout names it
// (0095-MADR T2); the turn is held unwinding until the test has seen that
// the close has not answered (T4, T5).
func TestCloseWaitsForTurn(t *testing.T) {
	setCloseWait(t, time.Hour)
	dir := t.TempDir()
	store := jsonl.New(dir, jsonl.Options{})
	model := newSlowStop()
	c, _ := sessionAgent(t, dir, model, &acptest.Client{})
	id := newSession(t, c, t.TempDir(), nil).SessionId
	done := startPrompt(t, c, id, "go")
	testwait.For(t, "the turn's stream to start", model.started)
	closed := make(chan error, 1)
	go func() {
		_, err := c.Client.CloseSession(context.WithoutCancel(t.Context()), acp.CloseSessionRequest{SessionId: id})
		closed <- err
	}()
	testwait.For(t, "session/close to cancel the turn", model.stopping)
	select {
	case err := <-closed:
		t.Fatalf("session/close answered (%v) while its turn was still unwinding", err)
	default:
	}
	close(model.release)
	if err := testwait.For(t, "session/close after the turn's release", closed); err != nil {
		t.Fatalf("session/close: %v", err)
	}
	_, entries, _, err := store.Read(t.Context(), session.ID(id))
	if err != nil {
		t.Fatal(err)
	}
	last := entries[len(entries)-1]
	if last.Message == nil || last.Message.Role != "assistant" || last.Message.StopReason != "aborted" {
		t.Fatalf("the session's last entry after close: %s %+v, want the cancelled turn's aborted assistant message", last.Type, last.Message)
	}
	testwait.For(t, "the cancelled prompt's answer", done)
}

// The SDK's constructor binds the agent before it reads: no request finds
// it unbound (0016-MADR A1).
func TestConnAware(t *testing.T) {
	ag := New(Options{Version: "1.2.3"})
	in, _ := io.Pipe()
	conn := acp.NewAgentSideConnection(ag, io.Discard, in, acp.WithLogger(slog.New(slog.DiscardHandler)))
	t.Cleanup(func() { _ = conn.Close() }) //nolint:errcheck // test connection
	ag.mu.Lock()
	got := ag.outer.conn
	ag.mu.Unlock()
	if got != conn {
		t.Fatalf("the agent's connection after the constructor: %p, want %p", got, conn)
	}
}

// When Serve's context ends it closes the connection, so its input is no
// longer read and its output ends (0016-MADR A1).
func TestServeClosesConnection(t *testing.T) {
	inR, inW := io.Pipe()
	outR, outW := io.Pipe()
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() { done <- Serve(ctx, inR, outW, ServeOptions{Agent: Options{Version: "1.2.3"}}) }()
	cancel()
	if err := testwait.For(t, "Serve's return after its context ended", done); !errors.Is(err, context.Canceled) {
		t.Fatalf("Serve: %v, want context.Canceled", err)
	}
	if _, err := inW.Write([]byte("{}\n")); !errors.Is(err, io.ErrClosedPipe) {
		t.Errorf("a write to Serve's input after it returned: %v, want io.ErrClosedPipe", err)
	}
	if _, err := outR.Read(make([]byte, 1)); err == nil {
		t.Error("Serve's output still open after it returned")
	}
}

// Each of the agent's _meta.gobble writers writes the bytes v1 wrote from
// the map it replaces, whose keys v1 sorted (0039-MADR D15; 0039-PLAN
// deviation 8).
func TestMetaWireBytes(t *testing.T) {
	// metaBytes is meta as the SDK's encoder writes it: gobble's member
	// spliced as encoded.
	metaBytes := func(meta map[string]any, err error) string {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		b, err := jsonx.Marshal(meta)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	q := question{limit: "L", title: "T", saves: []string{"git *"}, always: true, hides: true,
		by: &permission.Spec{Effect: permission.ModeAsk, Tool: "bash", Pattern: "git *", Source: permission.RuleSource{Layer: permission.LayerDefault}}}
	if m, err := (question{}).meta(); m != nil || err != nil {
		t.Fatalf("a question with no marks has _meta %v, %v", m, err)
	}
	steered := &liveSession{queue: newQueue()}
	steered.queue.steer("s")
	for _, tc := range []struct {
		name, got, want string
	}{
		{"question", metaBytes(q.meta()), `{"gobble":{"hides":true,"limit":"L","rule":{"from":"default","rule":"ask: bash(git *)"},"saves":["git *"],"title":"T"}}`},
		{"repeated", metaBytes(question{repeated: 3}.meta()), `{"gobble":{"repeated":3}}`},
		{"cleared", metaBytes(clearedMeta(steered)), `{"gobble":{"cleared":{"followUp":[],"steering":["s"]}}}`},
		{"resumed", metaBytes(resumedMeta(state{name: "n"})), `{"gobble":{"messages":0,"title":"n"}}`},
		{"switchTo", metaBytes(jsonx.SetMember(nil, gobble, switchMeta{SwitchTo: "s2"})), `{"gobble":{"switchTo":"s2"}}`},
	} {
		if tc.got != tc.want {
			t.Errorf("%s _meta %s, want %s", tc.name, tc.got, tc.want)
		}
	}
}
