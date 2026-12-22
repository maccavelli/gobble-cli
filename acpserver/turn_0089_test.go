package acpserver

import (
	"context"
	"reflect"
	"slices"
	"sync"
	"testing"

	acp "github.com/maccavelli/acp-go-sdk2"

	"github.com/maccavelli/gobble-cli/llm"
	"github.com/maccavelli/gobble-cli/llm/llmtest"
	"github.com/maccavelli/gobble-cli/llm/provider"
	"github.com/maccavelli/gobble-cli/permission"
	"github.com/maccavelli/gobble-cli/session/jsonl"
)

// recordingConn has clientConn's 13 methods: it records each call made on it,
// by method name, with the session updates it was sent, and allows every
// permission request it is asked. A test makes it a clientConn at run time
// (asClientConn), never by a compile-time conversion, so a method added to
// clientConn fails CC2's test, not the package's build (0089-MADR BR12).
type recordingConn struct {
	mu      sync.Mutex
	calls   []string
	updates []acp.SessionUpdate
}

func (r *recordingConn) record(method string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.calls = append(r.calls, method)
}

// sent are the calls made on r, Negotiated (a read, not a send) left out.
func (r *recordingConn) sent() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.DeleteFunc(slices.Clone(r.calls), func(m string) bool { return m == "Negotiated" })
}

func (r *recordingConn) sessionUpdates() []acp.SessionUpdate {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.updates)
}

func (r *recordingConn) SessionUpdate(_ context.Context, n acp.SessionNotification) error {
	r.record("SessionUpdate")
	r.mu.Lock()
	r.updates = append(r.updates, n.Update)
	r.mu.Unlock()
	return nil
}

func (r *recordingConn) RequestPermission(_ context.Context, req acp.RequestPermissionRequest) (acp.RequestPermissionResponse, error) {
	r.record("RequestPermission")
	return acp.RequestPermissionResponse{Outcome: acp.NewRequestPermissionOutcomeSelected(req.Options[0].OptionId)}, nil
}

func (r *recordingConn) ReadTextFile(context.Context, acp.ReadTextFileRequest) (acp.ReadTextFileResponse, error) {
	r.record("ReadTextFile")
	return acp.ReadTextFileResponse{}, nil
}

func (r *recordingConn) WriteTextFile(context.Context, acp.WriteTextFileRequest) (acp.WriteTextFileResponse, error) {
	r.record("WriteTextFile")
	return acp.WriteTextFileResponse{}, nil
}

func (r *recordingConn) CreateTerminal(context.Context, acp.CreateTerminalRequest) (acp.CreateTerminalResponse, error) {
	r.record("CreateTerminal")
	return acp.CreateTerminalResponse{}, nil
}

func (r *recordingConn) TerminalOutput(context.Context, acp.TerminalOutputRequest) (acp.TerminalOutputResponse, error) {
	r.record("TerminalOutput")
	return acp.TerminalOutputResponse{}, nil
}

func (r *recordingConn) WaitForTerminalExit(context.Context, acp.WaitForTerminalExitRequest) (acp.WaitForTerminalExitResponse, error) {
	r.record("WaitForTerminalExit")
	return acp.WaitForTerminalExitResponse{}, nil
}

func (r *recordingConn) KillTerminal(context.Context, acp.KillTerminalRequest) (acp.KillTerminalResponse, error) {
	r.record("KillTerminal")
	return acp.KillTerminalResponse{}, nil
}

func (r *recordingConn) ReleaseTerminal(context.Context, acp.ReleaseTerminalRequest) (acp.ReleaseTerminalResponse, error) {
	r.record("ReleaseTerminal")
	return acp.ReleaseTerminalResponse{}, nil
}

func (r *recordingConn) CreateElicitation(context.Context, acp.CreateElicitationRequest) (acp.CreateElicitationResponse, error) {
	r.record("CreateElicitation")
	return acp.CreateElicitationResponse{}, nil
}

func (r *recordingConn) CompleteElicitation(context.Context, acp.CompleteElicitationNotification) error {
	r.record("CompleteElicitation")
	return nil
}

func (r *recordingConn) NotifyExtension(context.Context, string, any) error {
	r.record("NotifyExtension")
	return nil
}

func (r *recordingConn) Negotiated() (acp.Negotiation, bool) {
	r.record("Negotiated")
	return acp.Negotiation{}, false
}

// asClientConn is v as a clientConn, checked at run time; a failure is
// reported under row.
func asClientConn(t *testing.T, row string, v any) clientConn {
	t.Helper()
	cc, ok := v.(clientConn)
	if !ok {
		t.Fatalf("[%s] %T is not a clientConn", row, v)
	}
	return cc
}

// newUnbound is an agent on model p over a store in a temporary directory,
// never bound to a connection.
func newUnbound(t *testing.T, p llm.Provider) *Agent {
	t.Helper()
	ag := New(Options{
		Version:  "1.2.3",
		NewID:    counterIDs(),
		Provider: func(*provider.ModelData, string, llm.Retry) (llm.Provider, error) { return p, nil },
		Models:   func() ModelChoice { return testModels },
		Store:    jsonl.New(t.TempDir(), jsonl.Options{}),
	})
	t.Cleanup(func() {
		if err := ag.Close(); err != nil {
			t.Error(err)
		}
	})
	return ag
}

// openUnbound opens a session in a temporary cwd on ag; a failure is
// reported under row.
func openUnbound(t *testing.T, ag *Agent, row string) *liveSession {
	t.Helper()
	resp, err := ag.NewSession(t.Context(), acp.NewSessionRequest{Cwd: t.TempDir(), McpServers: []acp.McpServer{}})
	if err != nil {
		t.Fatalf("[%s] session/new on an unbound agent: %v", row, err)
	}
	ag.mu.Lock()
	s := ag.sessions[resp.SessionId]
	ag.mu.Unlock()
	if s == nil {
		t.Fatalf("[%s] session %s is not in the agent's sessions", row, resp.SessionId)
	}
	return s
}

// clientConn's method set is exactly the 13 client methods acpserver calls
// on a connection (0089-MADR CC2); *acp.AgentSideConnection satisfying it is
// clientconn.go's compile-time assertion.
func TestClientConnMethods_0089(t *testing.T) {
	want := []string{
		"CompleteElicitation", "CreateElicitation", "CreateTerminal", "KillTerminal", "Negotiated", "NotifyExtension",
		"ReadTextFile", "ReleaseTerminal", "RequestPermission", "SessionUpdate", "TerminalOutput", "WaitForTerminalExit",
		"WriteTextFile",
	}
	typ := reflect.TypeFor[clientConn]()
	got := make([]string, typ.NumMethod())
	for i := range got {
		got[i] = typ.Method(i).Name
	}
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Errorf("[CC2] clientConn's methods are %v (%d), want exactly %v (%d)", got, len(got), want, len(want))
	}
}

// runTurn sends every update, permission request and tool call of its turn
// through the clientConn it is given, never through the session's peer's
// connection (0089-MADR CC3, BR11).
func TestRunTurn_0089(t *testing.T) {
	t.Run("sends_through_given_conn", func(t *testing.T) {
		ag := newUnbound(t, llmtest.NewScript(writeCall(t), llmtest.Text("done")))
		s := openUnbound(t, ag, "CC3")
		peerConn := &recordingConn{}
		ag.mu.Lock()
		s.peer.conn = asClientConn(t, "CC3", peerConn)
		ag.mu.Unlock()
		given := &recordingConn{}
		turnCtx, release, err := ag.claimTurn(t.Context(), s)
		if err != nil {
			t.Fatalf("claimTurn: %v", err)
		}
		resp, err := ag.runTurn(turnCtx, s, acp.PromptRequest{SessionId: s.id, Prompt: []acp.ContentBlock{acp.TextBlock("write it")}}, asClientConn(t, "CC3", given))
		release()
		if err != nil || resp.StopReason != acp.StopReasonEndTurn {
			t.Fatalf("[CC3] runTurn = %+v, %v; want end_turn", resp, err)
		}
		if got := peerConn.sent(); len(got) != 0 {
			t.Errorf("[CC3] the session's peer's connection was sent %v; want nothing: runTurn sends through the conn it is given", got)
		}
		sent := given.sent()
		if !slices.Contains(sent, "RequestPermission") {
			t.Errorf("[CC3] the given conn was sent %v; want the write's permission request among them", sent)
		}
		var toolCall, reply, usage bool
		for _, u := range given.sessionUpdates() {
			switch {
			case u.ToolCall != nil:
				toolCall = true
			case u.AgentMessageChunk != nil && u.AgentMessageChunk.Content.Text != nil && u.AgentMessageChunk.Content.Text.Text == "done":
				reply = true
			case u.UsageUpdate != nil:
				usage = true
			}
		}
		if !toolCall || !reply || !usage {
			t.Errorf("[CC3] the given conn's updates: tool_call %v, the reply \"done\" %v, usage_update %v; want all three", toolCall, reply, usage)
		}
	})
	// A minion's turn is given its own peer's conn, its root's minionConn, so
	// reconcileMinions' roll-up, which sends through Agent.connOf, sends
	// through it too, never the root's connection (0089-MADR BR27, BR15,
	// BR16).
	t.Run("minion_sends_through_its_conn", func(t *testing.T) {
		f := startMinions(t, "BR27", Options{}, acp.ClientCapabilities{}, acp.NewSessionRequest{})
		ms := f.open(t, "BR27", f.root, minionJob("read"), "m1")
		e, err := customEntry(customMinion, minionSpawn{Call: "c9", Parent: "m1", Session: "m2", Agent: "general", Model: "m"})
		if err == nil {
			err = ms.append(t.Context(), f.a.now(), e) // m1's own run, left unended as by a restart
		}
		if err != nil {
			t.Fatalf("[BR27] the minion's spawn entry: %v", err)
		}
		rootConn := &recordingConn{}
		f.a.mu.Lock()
		f.root.peer.conn = asClientConn(t, "BR27", rootConn)
		f.a.mu.Unlock()
		if _, err := f.directTurn(t.Context(), "m1", "go on"); err != nil {
			t.Fatalf("[BR27] the minion's turn: %v", err)
		}
		if n := len(customs[minionEnd](ms.log.Entries(), customMinionEnd)); n != 1 {
			t.Fatalf("[BR27] the minion's unended run was reconciled %d time(s), want once", n)
		}
		if l := f.link(); l == nil || f.a.connOf(ms) != clientConn(l.client) {
			t.Error("[BR27] the minion's conn is not its root's minionConn")
		}
		if got := rootConn.sent(); len(got) != 0 {
			t.Errorf("[BR27] the root's connection was sent %v during the minion's turn; want nothing", got)
		}
	})
}

// With no connection, bind and Agent.connOf hold an untyped nil clientConn,
// so every no-connection branch is taken as it was with the pointer
// (0089-MADR CC4).
func TestClientConn_0089(t *testing.T) {
	t.Run("no_conn_is_nil", func(t *testing.T) {
		ag := newUnbound(t, llmtest.NewScript(llmtest.Text("unused")))
		// First on the bare peer: session/new itself sends its start frames
		// through connOf, so a typed nil there would fail before any check.
		if conn := ag.connOf(&liveSession{peer: ag.outer}); conn != nil {
			t.Fatalf("[CC4] connOf on an unbound peer = %#v, want an untyped nil", conn)
		}
		s := openUnbound(t, ag, "CC4")
		if conn := ag.connOf(s); conn != nil {
			t.Fatalf("[CC4] connOf on an unbound peer's session = %#v, want an untyped nil", conn)
		}
		ag.SetConnection(nil)
		ag.mu.Lock()
		bound := ag.outer.conn
		ag.mu.Unlock()
		if bound != nil {
			t.Fatalf("[CC4] the peer's conn after SetConnection(nil) = %#v, want an untyped nil", bound)
		}
		if conn := ag.connOf(s); conn != nil {
			t.Fatalf("[CC4] connOf after SetConnection(nil) = %#v, want an untyped nil", conn)
		}
		// A notice is dropped: the client offered nothing it could carry.
		ag.queueNotice(s, acp.NoticeSeverityWarning, "a notice", "")
		ag.mu.Lock()
		kept := len(s.notices)
		ag.mu.Unlock()
		if kept != 0 {
			t.Errorf("[CC4] %d notices kept with no connection, want the notice dropped", kept)
		}
		// The start frames go nowhere and fail nothing.
		if err := ag.startFrames(t.Context(), ag.connOf(s), s); err != nil {
			t.Errorf("[CC4] startFrames with no connection: %v, want nil", err)
		}
		// A permission is refused, as today.
		p := &acpPolicy{a: ag, s: s, conn: ag.connOf(s), session: s.id}
		d, err := p.Decide(t.Context(), permission.Rule{CallID: "c1", Title: "write a.txt"})
		if d.Allow || err == nil || err.Error() != "no client connection" {
			t.Errorf("[CC4] a permission with no connection: allow %v, %v; want refused with \"no client connection\"", d.Allow, err)
		}
	})
}
