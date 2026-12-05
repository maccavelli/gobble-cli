package acpserver

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	"fmt"
	"iter"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	acp "github.com/maccavelli/acp-go-sdk2"

	"github.com/maccavelli/gobble-cli/compaction"
	"github.com/maccavelli/gobble-cli/llm"
	"github.com/maccavelli/gobble-cli/llm/llmtest"
	"github.com/maccavelli/gobble-cli/llm/provider"
	"github.com/maccavelli/gobble-cli/mcpclient/mcptest"
	"github.com/maccavelli/gobble-cli/permission"
	"github.com/maccavelli/gobble-cli/session"
	"github.com/maccavelli/gobble-cli/subagent"
)

// mcpRoot is minionRoot with the agent's mcp.json at cfg, a rule allowing
// the server's echo (so no question of a minion's reaches the root's
// client), the root's turns a minion call, and the first minion's script
// one echo.
func mcpRoot(t *testing.T, row, cfg, server string) *minionFixture {
	t.Helper()
	echo := "mcp__" + server + "__echo"
	f := minionRoot(t, row, Options{MCP: MCPOptions{Config: cfg}, Settings: allowEcho(t, echo)}, minionCall("c1", ""), llmtest.Text("ok"))
	f.mu.Lock()
	f.scripts["s2"] = llmtest.NewScript(llmtest.ToolCall("e1", echo, `{"text":"from the minion"}`), llmtest.Text("echoed"))
	f.mu.Unlock()
	return f
}

// waitRequests waits up to 5 s for session sid's model to have had n
// requests, and returns them.
func waitRequests(t *testing.T, row string, f *minionFixture, sid string, n int) []*llm.Request {
	t.Helper()
	reqs := f.script(sid).Requests()
	for deadline := time.Now().Add(5 * time.Second); len(reqs) < n && time.Now().Before(deadline); reqs = f.script(sid).Requests() {
		time.Sleep(10 * time.Millisecond)
	}
	if len(reqs) < n {
		t.Fatalf("[%s] %s made %d request(s), want %d", row, sid, len(reqs), n)
	}
	return reqs
}

// allowEcho is session settings with subagents enabled and echo allowed.
func allowEcho(t *testing.T, echo string) func(string) SessionSettings {
	t.Helper()
	ss := SessionSettings{Subagents: SubagentSettings{Enabled: true}, Rules: []permission.Spec{rule(t, permission.ModeAllow, echo, 3)}}
	return func(string) SessionSettings { return ss }
}

// The minion's request offers the root's MCP tool, and its call is
// answered: the minion works through its root's server.
func checkMinionEcho(t *testing.T, row string, f *minionFixture, server string) {
	t.Helper()
	// The minion's requests are awaited on their own, not through the
	// call's wait (R26's).
	reqs := waitRequests(t, row, f, "s2", 2)
	if !slices.Contains(offeredNames(t, row, reqs[0]), "mcp__"+server+"__echo") {
		t.Errorf("[%s] the minion was not offered its root's MCP tool: %q", row, offeredNames(t, row, reqs[0]))
	}
	if got := lastText(reqs[1]); got != "from the minion" {
		t.Errorf("[%s] the minion's echo answered %q, want its text", row, got)
	}
}

// A minion uses its root's MCP connections: the minion's session/new starts
// no server, over HTTP and over stdio, and a minion's close leaves its
// root's servers open (0076-MADR R20, R353, R354, R360).
func TestMinionSharesMCP_0076(t *testing.T) {
	t.Run("http", func(t *testing.T) {
		url, sessions := mcptest.CountingHTTPServer(t)
		f := mcpRoot(t, "R360", writeMCP(t, fileServer{name: "web", URL: url}), "web")
		f.rootPrompt(t, "R360")
		checkMinionEcho(t, "R360", f, "web")
		if n := sessions.Load(); n != 1 {
			t.Errorf("[R360] %d MCP sessions opened on the server, want the root's one", n)
		}
	})
	t.Run("stdio", func(t *testing.T) {
		// The server is this test binary, which TestMain lets serve (mcptest.StdioServer).
		starts := filepath.Join(t.TempDir(), "starts")
		f := mcpRoot(t, "R360", writeMCP(t, stdioEntry(t, "fx", map[string]string{mcptest.EnvStarts: starts})), "fx")
		f.rootPrompt(t, "R360")
		checkMinionEcho(t, "R360", f, "fx")
		b, err := os.ReadFile(starts)
		if err != nil {
			t.Fatalf("[R360] %v", err)
		}
		if n := bytes.Count(b, []byte("\n")); n != 1 {
			t.Errorf("[R360] the stdio server started %d time(s), want the root's one", n)
		}
	})
	// The file's invalid entry is the root's note, logged once; a minion
	// over the root's failed server keeps state of its own (R353).
	t.Run("notes_once", func(t *testing.T) {
		logs := &syncBuffer{}
		cfg := writeMCP(t, fileServer{name: "old", Type: "sse", URL: "https://example.com/sse"},
			fileServer{name: "down", URL: "http://127.0.0.1:1/mcp"})
		f := minionRoot(t, "R353", Options{MCP: MCPOptions{Config: cfg, StartupWait: 2 * time.Second},
			Logger: slog.New(slog.NewTextHandler(logs, nil))}, minionCall("c1", ""), llmtest.Text("ok"))
		f.rootPrompt(t, "R353")
		// The minion's own request is awaited, not its report through the
		// call's wait (R26's; R363): its MCP tools, and any notes, come first.
		waitRequests(t, "R353", f, "s2", 1)
		if n := strings.Count(logs.String(), "legacy SSE transport is not supported"); n != 1 {
			t.Errorf("[R353] the root's config error logged %d times, want once:\n%s", n, logs)
		}
	})
	t.Run("minion_close", func(t *testing.T) {
		url, _ := mcptest.CountingHTTPServer(t)
		f := minionRoot(t, "R354", Options{MCP: MCPOptions{Config: writeMCP(t, fileServer{name: "web", URL: url})}},
			minionCall("c1", ""), llmtest.Text("ok"),
			llmtest.ToolCall("e2", "mcp__web__echo", `{"text":"from the root"}`), llmtest.Text("done"))
		f.mu.Lock()
		f.scripts["s2"] = llmtest.NewScript(llmtest.ToolCall("e1", "mcp__web__echo", `{"text":"from the minion"}`), llmtest.Text("echoed"))
		f.mu.Unlock()
		f.rootPrompt(t, "R354")
		f.a.mu.Lock()
		l := f.a.links[f.root.id]
		f.a.mu.Unlock()
		if _, err := l.conn.CloseSession(t.Context(), acp.CloseSessionRequest{SessionId: "s2"}); err != nil {
			t.Fatalf("[R354] closing the minion: %v", err)
		}
		f.rootPrompt(t, "R354")
		reqs := f.script(string(f.root.id)).Requests()
		if got := lastText(reqs[len(reqs)-1]); got != "from the root" {
			t.Errorf("[R354] after its minion closed, the root's echo answered %q, want its text", got)
		}
	})
	// A root closed while its minion's MCP call is under way: the minion's
	// turn ends first (R362). The order is read on the server: when the
	// root's manager ends its MCP session (the client's DELETE), the minion
	// is already out of the sessions map, which closeLink takes it from
	// before it ends its turn; closed first, the root's manager would end
	// the session with the minion still in it, mid-call.
	t.Run("root_close", func(t *testing.T) {
		const sleep = "mcp__web__sleep"
		var (
			fix                        atomic.Pointer[minionFixture]
			called, deleted, liveAtEnd atomic.Bool
		)
		url := mcptest.ObservedHTTPServer(t, func(method, _ string, body []byte) {
			switch {
			case method == http.MethodPost && bytes.Contains(body, []byte(`"name":"sleep"`)):
				called.Store(true)
			case method == http.MethodDelete && !deleted.Swap(true):
				if f := fix.Load(); f != nil {
					liveAtEnd.Store(f.session("s2") != nil)
				}
			}
		})
		f := minionRoot(t, "R362", Options{MCP: MCPOptions{Config: writeMCP(t, fileServer{name: "web", URL: url})}, Settings: allowEcho(t, sleep)})
		fix.Store(f)
		f.mu.Lock()
		f.scripts["s2"] = llmtest.NewScript(llmtest.ToolCall("z1", sleep, `{"ms":5000}`), llmtest.Text("woke"))
		f.mu.Unlock()
		run := spawnMinion(t, "R362", f, f.root, minionJob(sleep))
		for deadline := time.Now().Add(5 * time.Second); !called.Load(); time.Sleep(5 * time.Millisecond) {
			if time.Now().After(deadline) {
				t.Fatal("[R362] the minion's MCP call never reached the server")
			}
		}
		if _, err := f.c.Client.CloseSession(t.Context(), acp.CloseSessionRequest{SessionId: f.root.id}); err != nil {
			t.Fatalf("[R362] closing the root: %v", err)
		}
		waitClosed(t, "R362", run.Done(), "the minion did not end")
		// The order is judged of a minion the root's close did close: that
		// it closes them at all is R331's.
		if closed := f.session("s2") == nil; !deleted.Load() || closed && liveAtEnd.Load() {
			t.Errorf("[R362] the root's MCP session ended (%v) with its minion still open (%v), mid-call", deleted.Load(), liveAtEnd.Load())
		}
	})
	// A minion turn that ignores its cancel outlives the root's close
	// (R337, R340): the root's MCP servers stay open until it ends, then
	// close; never released, the Agent's close closes them (R365).
	t.Run("abandoned_turn", func(t *testing.T) {
		old := closeWait
		closeWait = 100 * time.Millisecond
		t.Cleanup(func() { closeWait = old })
		for _, end := range []abandonEnd{endReleased, endAgentClosed, endLeftEarlier, endLeftEarlierEnded, endAgentClosedMidClose, endLeftDuringClose,
			endLeftDuringParentClose} {
			t.Run(string(end), func(t *testing.T) {
				if end == endLeftDuringClose || end == endLeftDuringParentClose {
					// The root closes inside a minion's close's wait,
					// which is long enough to be sure of it; restored after the
					// fixture's own close.
					closeWait = 2 * time.Second
					t.Cleanup(func() { closeWait = 100 * time.Millisecond })
				}
				abandonedTurn(t, end)
			})
		}
	})
}

// abandonEnd is how abandonedTurn's case goes.
type abandonEnd string

const (
	// endReleased: the root closes, then the turn ends.
	endReleased abandonEnd = "released"
	// endAgentClosed: the root closes, then the Agent closes; the turn never ends.
	endAgentClosed abandonEnd = "agent_closed"
	// endLeftEarlier: the minion's own close leaves the turn running, then
	// the root closes, then the turn ends.
	endLeftEarlier abandonEnd = "left_earlier"
	// endLeftEarlierEnded: the minion's own close leaves the turn running,
	// the turn ends, then the root closes: nothing is left to wait for
	// (Q113).
	endLeftEarlierEnded abandonEnd = "left_earlier_ended"
	// endAgentClosedMidClose: the Agent closes while the root's close is
	// under way, past its minions' sweep; the turn never ends.
	endAgentClosedMidClose abandonEnd = "agent_closed_mid_close"
	// endLeftDuringClose: the root closes while the minion's own close waits
	// for its turn, then the turn ends (MADR Amendment 36, Q134).
	endLeftDuringClose abandonEnd = "left_during_close"
	// endLeftDuringParentClose: the minion is a depth-2 one; the root closes
	// while its parent minion's close waits for its turn, then the turn ends
	// (MADR Amendment 36, Q134's closeChildren).
	endLeftDuringParentClose abandonEnd = "left_during_parent_close"
)

// stayOpen is R365's warning for a root's servers kept for a minion.
const stayOpen = "minion: the root's MCP servers stay open until this minion's turn ends"

// abandonedTurn closes a root while its minion's turn ignores its cancel,
// and checks its MCP servers close only when that turn ends, or when the
// Agent closes (R365). It judges only what the deferred close adds: the
// root's own MCP session's end, counted by its session id, and only once
// the root's close has answered, swept the minion (R331) and named it
// (R337); else it logs that R365 was not judged (Q112).
func abandonedTurn(t *testing.T, end abandonEnd) {
	var (
		started, deletes atomic.Int32
		rootSession      atomic.Value // the first MCP session a request names: the root's
	)
	url := mcptest.ObservedHTTPServer(t, func(method, session string, body []byte) {
		if bytes.Contains(body, []byte(`"method":"initialize"`)) {
			started.Add(1)
		}
		if session != "" {
			rootSession.CompareAndSwap(nil, session)
		}
		if method == http.MethodDelete && session != "" && rootSession.Load() == session {
			deletes.Add(1)
		}
	})
	stuck := &stuckModel{entered: make(chan struct{}), release: make(chan struct{})}
	released := sync.OnceFunc(func() { close(stuck.release) })
	t.Cleanup(released)
	logs := &syncBuffer{}
	// The stuck minion: the root's first, s2, or for a parent's close m1's
	// own, which the counter makes s3.
	stuckID, closing := "s2", acp.SessionId("s2")
	if end == endLeftDuringParentClose {
		stuckID, closing = "s3", "m1"
	}
	f := minionRoot(t, "R365", Options{MCP: MCPOptions{Config: writeMCP(t, fileServer{name: "web", URL: url})},
		Logger: slog.New(slog.NewTextHandler(logs, nil)),
		Provider: func(_ *provider.ModelData, sid string, _ llm.Retry) (llm.Provider, error) {
			if sid == stuckID {
				return stuck, nil
			}
			return llmtest.NewScript(llmtest.Text("done")), nil
		}})
	waitR365(t, "the root's MCP server never started", func() bool { return started.Load() > 0 && rootSession.Load() != nil })
	parent, job := f.root, minionJob("read")
	if end == endLeftDuringParentClose {
		parent = f.open(t, "R365", f.root, minionJob("read"), "m1")
		job.Depth, job.ParentCall = 2, "call-2"
	}
	run := spawnMinion(t, "R365", f, parent, job)
	if run.Session() != stuckID {
		t.Fatalf("[R365] the stuck minion is %s, want %s", run.Session(), stuckID)
	}
	waitClosed(t, "R365", stuck.entered, "the minion's turn never started")
	if end == endLeftDuringClose || end == endLeftDuringParentClose {
		leftDuringClose(t, f, logs, &deletes, released, closing, stuckID)
		return
	}
	if end == endLeftEarlier || end == endLeftEarlierEnded {
		f.a.mu.Lock()
		l := f.a.links[f.root.id]
		f.a.mu.Unlock()
		if _, err := l.conn.CloseSession(t.Context(), acp.CloseSessionRequest{SessionId: "s2"}); err != nil {
			t.Fatalf("[R365] closing the minion: %v", err)
		}
	}
	if end == endLeftEarlierEnded {
		released()
		waitClosed(t, "R365", run.Done(), "the minion's turn never ended")
	}
	named := func() bool { return logLine(logs.String(), "did not release in time", "session=s2") }
	// notJudged logs why R365 was not judged and ends the stuck turn, so
	// the fixture's own close finds no turn to kill (Q112, Q114).
	notJudged := func(why string) {
		t.Log("R365 not judged: " + why)
		released()
		waitClosed(t, "R365", run.Done(), "the minion's turn never ended")
	}
	closed := make(chan error, 1)
	go func() {
		_, err := f.c.Client.CloseSession(t.Context(), acp.CloseSessionRequest{SessionId: f.root.id})
		closed <- err
	}()
	if end == endAgentClosedMidClose {
		// The root's close has swept its minions when it names the one
		// whose turn did not release; the Agent closes before it is done.
		if !eventually(named) {
			<-closed
			notJudged("the root's close never named its minion (R337's)")
			return
		}
		if err := f.a.Close(); err != nil {
			t.Logf("the Agent's close: %v", err) // the abandoned turn's link may answer an error (R337)
		}
	}
	if err := <-closed; err != nil {
		notJudged(fmt.Sprintf("the root's close answered %v (R337's)", err))
		return
	}
	if f.session("s2") != nil || !named() {
		notJudged(fmt.Sprintf("the root's close swept its minion %v, named it %v (R331's, R337's)", f.session("s2") == nil, named()))
		return
	}
	if end == endAgentClosedMidClose {
		waitR365(t, "the root's MCP session never ended, the Agent closed during the root's close",
			func() bool { return deletes.Load() > 0 })
		return
	}
	if end == endLeftEarlierEnded {
		// The turn left earlier has ended: the root's close closes its
		// servers itself, and names no minion it waits for (Q113).
		if n := deletes.Load(); n != 1 || logLine(logs.String(), stayOpen, "session=s2") {
			t.Fatalf("[R365] the root's MCP session ended %d time(s) with its close, a wait for s2 warned %v; want once, no warning",
				n, logLine(logs.String(), stayOpen, "session=s2"))
		}
		return
	}
	// The servers wait: the warning names the minion and its root, and,
	// well past the close, the root's MCP session has not ended.
	waitR365(t, "no warning names the minion the root's servers wait for", func() bool {
		return logLine(logs.String(), stayOpen, "session=s2 root="+string(f.root.id))
	})
	time.Sleep(3 * closeWait)
	if n := deletes.Load(); n != 0 {
		t.Fatalf("[R365] the root's MCP session ended %d time(s) under its minion's abandoned turn", n)
	}
	if end == endAgentClosed {
		if err := f.a.Close(); err != nil {
			t.Logf("the Agent's close: %v", err)
		}
	} else {
		released()
	}
	waitR365(t, "the root's MCP session never ended after "+string(end), func() bool { return deletes.Load() > 0 })
}

// leftDuringClose closes the root while closing's close, the stuck minion's
// own or its parent's, waits for the stuck minion's turn: the turn, kept on
// the root as the minion left the sessions, holds the root's MCP servers
// until it ends (R365's note, MADR Amendment 36, Q134).
func leftDuringClose(t *testing.T, f *minionFixture, logs *syncBuffer, deletes *atomic.Int32, released func(), closing acp.SessionId,
	stuckID string,
) {
	t.Helper()
	l := f.link()
	minionClosed := make(chan error, 1)
	go func() {
		_, err := l.conn.CloseSession(t.Context(), acp.CloseSessionRequest{SessionId: closing})
		minionClosed <- err
	}()
	waitR365(t, "the minion's close never took it out of the sessions", func() bool { return f.session(acp.SessionId(stuckID)) == nil })
	if _, err := f.c.Client.CloseSession(t.Context(), acp.CloseSessionRequest{SessionId: f.root.id}); err != nil {
		t.Fatalf("[R365] closing the root: %v", err)
	}
	waitR365(t, "no warning names the minion the root's servers wait for, its own close under way", func() bool {
		return logLine(logs.String(), stayOpen, "session="+stuckID+" root="+string(f.root.id))
	})
	if n := deletes.Load(); n != 0 {
		t.Fatalf("[R365] the root's MCP session ended %d time(s) under the turn its minion's close left", n)
	}
	released()
	waitR365(t, "the root's MCP session never ended after the turn its minion's close left ended", func() bool { return deletes.Load() > 0 })
	select {
	case err := <-minionClosed: // the root's close may end the link under it
		t.Logf("the minion's close: %v", err)
	case <-time.After(10 * time.Second):
		t.Fatal("[R365] the minion's close never answered")
	}
}

// logLine says one line of logs holds every part.
func logLine(logs string, parts ...string) bool {
	for line := range strings.SplitSeq(logs, "\n") {
		if !slices.ContainsFunc(parts, func(p string) bool { return !strings.Contains(line, p) }) {
			return true
		}
	}
	return false
}

// eventually says whether ok became true within 15 s.
func eventually(ok func() bool) bool {
	for deadline := time.Now().Add(15 * time.Second); time.Now().Before(deadline); time.Sleep(5 * time.Millisecond) {
		if ok() {
			return true
		}
	}
	return false
}

// waitR365 waits up to 15 s for ok, failing the test, tagged R365, with what.
func waitR365(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for deadline := time.Now().Add(15 * time.Second); !ok(); time.Sleep(5 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("[R365] %s", what)
		}
	}
}

// liveDoc is an Options.ModelData whose current document a test sets.
type liveDoc struct {
	cur atomic.Pointer[provider.ModelData]
}

func (d *liveDoc) current() *provider.ModelData { return d.cur.Load() }

// A minion takes its parent's document at spawn; a parent with none takes
// the current one then, and both keep it (0076-MADR R88, R355).
func TestMinionTakesParentDocument_0076(t *testing.T) {
	t.Run("refreshed", func(t *testing.T) {
		docs := &liveDoc{}
		first, second := &provider.ModelData{}, &provider.ModelData{}
		docs.cur.Store(first)
		f := minionRoot(t, "R88", Options{ModelData: docs.current})
		docs.cur.Store(second) // a refresh after the parent began
		run := startMinion(t, "R88", f, minionJob("read"))
		if got := f.session(acp.SessionId(run.Session())).data.Load(); got != first {
			t.Errorf("[R88] the minion's document %p, want its parent's %p, not the current %p", got, first, second)
		}
	})
	t.Run("parent_had_none", func(t *testing.T) {
		docs := &liveDoc{}
		f := minionRoot(t, "R355", Options{ModelData: docs.current})
		doc := &provider.ModelData{}
		docs.cur.Store(doc) // the first download, after the parent began with none
		run := startMinion(t, "R355", f, minionJob("read"))
		minion, parent := f.session(acp.SessionId(run.Session())).data.Load(), f.root.data.Load()
		if minion != doc || parent != doc {
			t.Errorf("[R355] the minion's document %p and its parent's %p, want both the current %p", minion, parent, doc)
		}
	})
}

// startMinion starts job's minion under the root, with no progress sink,
// and waits for its end.
func startMinion(t *testing.T, row string, f *minionFixture, job subagent.Job) subagent.Run {
	t.Helper()
	return startMinionUnder(t, row, f, f.root, job)
}

// startMinionUnder is startMinion under parent.
func startMinionUnder(t *testing.T, row string, f *minionFixture, parent *liveSession, job subagent.Job) subagent.Run {
	t.Helper()
	run := spawnMinion(t, row, f, parent, job)
	waitClosed(t, row, run.Done(), "the minion did not end")
	return run
}

// waitClosed waits up to 10 s for ch to close, failing the test, tagged row,
// with what otherwise.
func waitClosed(t *testing.T, row string, ch <-chan struct{}, what string) {
	t.Helper()
	select {
	case <-ch:
	case <-time.After(10 * time.Second):
		t.Fatalf("[%s] %s", row, what)
	}
}

// spawnMinion starts job's minion under parent and returns at once.
func spawnMinion(t *testing.T, row string, f *minionFixture, parent *liveSession, job subagent.Job) subagent.Run {
	t.Helper()
	run, err := (&minionRunner{a: f.a, parent: parent}).Start(t.Context(), job, nil)
	if err != nil {
		t.Fatalf("[%s] start: %v", row, err)
	}
	return run
}

// waitWaiting waits until session id is in a retry wait.
func waitWaiting(t *testing.T, row string, f *minionFixture, id acp.SessionId) {
	t.Helper()
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(5 * time.Millisecond) {
		f.a.mu.Lock()
		s := f.a.sessions[id]
		waiting := s != nil && s.waiting
		f.a.mu.Unlock()
		if waiting {
			return
		}
	}
	t.Fatalf("[%s] %s never waited to retry", row, id)
}

// downProber is a script whose host never answers a probe: an offline
// call's wait lasts until the session's offline wait ends, or until
// something closes it.
type downProber struct{ *llmtest.Script }

func (downProber) Probe(context.Context) error { return errOffline }

// offlineMinions is an Options.Provider whose sessions ids' first call
// fails offline, behind a downProber, so each waits until an abort or a
// switch ends the wait, never a timer the test races (0076-MADR R364);
// every other session's model replies "done". Each session keeps its one
// provider.
func offlineMinions(ids ...string) func(*provider.ModelData, string, llm.Retry) (llm.Provider, error) {
	var mu sync.Mutex
	made := map[string]llm.Provider{}
	return func(_ *provider.ModelData, sid string, _ llm.Retry) (llm.Provider, error) {
		mu.Lock()
		defer mu.Unlock()
		if p := made[sid]; p != nil {
			return p, nil
		}
		var p llm.Provider = llmtest.NewScript(llmtest.Text("done"))
		if slices.Contains(ids, sid) {
			p = downProber{llmtest.NewScript(llmtest.Turn{Err: errOffline}, llmtest.Text("ok"))}
		}
		made[sid] = p
		return p, nil
	}
}

// retrySettings are session settings with subagents enabled and the
// default retries, whose offline wait is minutes long.
func retrySettings(string) SessionSettings {
	return SessionSettings{Subagents: SubagentSettings{Enabled: true}, Retry: llm.DefaultRetry}
}

// retryOff is session id's retry.Off, read under the agent's lock.
func retryOff(f *minionFixture, id acp.SessionId) bool {
	f.a.mu.Lock()
	defer f.a.mu.Unlock()
	return f.a.sessions[id].retry.Off
}

// A retry wait in a minion: _gobble/abort_retry and _gobble/set_auto_retry
// off on a session reach every live descendant's; on is the session's own;
// a minion takes its parent's live retry settings (0076-MADR R73, R356,
// R358).
func TestMinionAbortRetry_0076(t *testing.T) {
	// An abort reaches only a wait under way: a minion running, not
	// waiting, when its root's abort comes, waits as usual later in its
	// turn, and completes (R73, R356).
	t.Run("abort_only_waiting", func(t *testing.T) {
		gate := &gatedModel{Script: llmtest.NewScript(llmtest.ToolCall("r1", "read", `{"path":"a.txt"}`), reasoningOnly(), llmtest.Text("ok")),
			entered: make(chan struct{}), release: make(chan struct{})}
		f := minionRoot(t, "R73", Options{Provider: func(_ *provider.ModelData, sid string, _ llm.Retry) (llm.Provider, error) {
			if sid == "s2" {
				return gate, nil
			}
			return llmtest.NewScript(llmtest.Text("done")), nil // the root, never prompted here
		}})
		run := spawnMinion(t, "R73", f, f.root, minionJob("read"))
		waitClosed(t, "R73", gate.entered, "the minion's first call never started")
		mustExt(t, f.c, "_gobble/abort_retry", map[string]any{"sessionId": string(f.root.id)})
		close(gate.release)
		waitClosed(t, "R73", run.Done(), "the minion did not end")
		if o := run.Outcome(); o.Status != "completed" {
			t.Errorf("[R73] the minion's outcome %+v, want completed: no wait was under way at its root's abort", o)
		}
	})
	t.Run("abort", func(t *testing.T) {
		// s2 is live after its run; s4 and s6, its own minions at depth 2,
		// wait offline until the abort ends the wait (R364).
		f := minionRoot(t, "R73", Options{Provider: offlineMinions("s4", "s6"), Settings: retrySettings})
		first := startMinion(t, "R73", f, minionJob("read"))
		job := minionJob("read")
		job.Depth = 2
		// The abort comes from the root, then from the depth-1 minion. It is
		// asked of the handler itself: a minion id's _gobble/* from a client
		// is R148's.
		for _, from := range []acp.SessionId{f.root.id, acp.SessionId(first.Session())} {
			run := spawnMinion(t, "R73", f, f.session(acp.SessionId(first.Session())), job)
			waitWaiting(t, "R73", f, acp.SessionId(run.Session()))
			if _, err := f.a.extAbortRetry(t.Context(), jsontext.Value(`{"sessionId":"`+string(from)+`"}`)); err != nil {
				t.Fatalf("[R73] abort_retry on %s: %v", from, err)
			}
			waitClosed(t, "R73", run.Done(), "the minion did not end")
			if o := run.Outcome(); o.Status != "failed" {
				t.Errorf("[R73] the depth-2 minion's outcome %+v, want failed: its wait closed by %s's abort", o, from)
			}
		}
	})
	t.Run("off_reaches_descendants", func(t *testing.T) {
		f := minionRoot(t, "R356", Options{Provider: offlineMinions("s2"), Settings: retrySettings})
		run := spawnMinion(t, "R356", f, f.root, minionJob("read"))
		waitWaiting(t, "R356", f, "s2")
		mustExt(t, f.c, "_gobble/set_auto_retry", map[string]any{"sessionId": string(f.root.id), "enabled": false})
		waitClosed(t, "R356", run.Done(), "the minion did not end")
		if o := run.Outcome(); o.Status != "failed" || !retryOff(f, "s2") {
			t.Errorf("[R356] the minion's outcome %+v, retry off %v; want failed, its wait closed, and retry off", o, retryOff(f, "s2"))
		}
	})
	t.Run("on_is_own", func(t *testing.T) {
		f := minionRoot(t, "R356", Options{})
		run := startMinion(t, "R356", f, minionJob("read"))
		id := acp.SessionId(run.Session())
		mustExt(t, f.c, "_gobble/set_auto_retry", map[string]any{"sessionId": string(f.root.id), "enabled": false})
		mustExt(t, f.c, "_gobble/set_auto_retry", map[string]any{"sessionId": string(f.root.id), "enabled": true})
		if !retryOff(f, id) || retryOff(f, f.root.id) {
			t.Errorf("[R356] after off then on, the minion's retry off %v and the root's %v; want the minion's still off, the root's on",
				retryOff(f, id), retryOff(f, f.root.id))
		}
	})
	t.Run("settings_from_parent", func(t *testing.T) {
		f := minionRoot(t, "R358", Options{})
		mustExt(t, f.c, "_gobble/set_auto_retry", map[string]any{"sessionId": string(f.root.id), "enabled": false})
		run := startMinion(t, "R358", f, minionJob("read"))
		if !retryOff(f, acp.SessionId(run.Session())) {
			t.Error("[R358] the minion of a parent with retry off has retry on, from the settings file")
		}
	})
}

// A minion takes its parent's live compaction settings at spawn (0076-MADR
// R357).
func TestMinionCompactionSettings_0076(t *testing.T) {
	f := minionRoot(t, "R357", Options{})
	mustExt(t, f.c, "_gobble/set_auto_compaction", map[string]any{"sessionId": string(f.root.id), "enabled": false})
	run := startMinion(t, "R357", f, minionJob("read"))
	f.a.mu.Lock()
	off := f.a.sessions[acp.SessionId(run.Session())].autoCompactOff
	f.a.mu.Unlock()
	if !off {
		t.Error("[R357] the minion of a parent with automatic compaction off has it on, from the settings file")
	}
}

// minionModels are m's and m2's facts, given through ModelInfo, which
// ignores the document (0076-MADR R361): m2's window and output limit are
// half m's.
func minionModels(_ *provider.ModelData, prov, model string) llm.Model {
	m := map[string]llm.Model{"m": {ID: "m", ContextWindow: 120000, MaxTokens: 4096},
		"m2": {ID: "m2", ContextWindow: 60000, MaxTokens: 2048}}[model]
	m.Provider = prov
	return m
}

// m2Job is a minion job on p/m2.
func m2Job(tools ...string) subagent.Job {
	j := minionJob(tools...)
	j.Model = subagent.Resolved{Ref: subagent.Ref{Provider: "p", Model: "m2"}}
	return j
}

// A minion compacts at its own model's threshold, not its parent's: a guard
// (0076-MADR R71, R359).
func TestMinionCompacts_0076(t *testing.T) {
	f := minionRoot(t, "R71", Options{ModelInfo: minionModels, Settings: func(string) SessionSettings {
		return SessionSettings{Subagents: SubagentSettings{Enabled: true}, Compaction: compaction.Settings{KeepRecentTokens: 50}}
	}})
	f.mu.Lock()
	// The first turn leaves 70,000 tokens: over m2's threshold, under m's.
	// A compaction needs a turn before the one under way, so the minion's
	// session is prompted again on its link, and compacts first.
	f.scripts["s2"] = llmtest.NewScript(full("first "+p1, 70000), llmtest.Text("SUMMARY"), llmtest.Text("second"))
	f.mu.Unlock()
	run := startMinion(t, "R71", f, m2Job("read"))
	f.a.mu.Lock()
	l := f.a.links[f.root.id]
	f.a.mu.Unlock()
	id := acp.SessionId(run.Session())
	if _, err := l.conn.Prompt(t.Context(), acp.PromptRequest{SessionId: id, Prompt: []acp.ContentBlock{acp.TextBlock("again " + p2)}}); err != nil {
		t.Fatalf("[R71] the minion's second prompt: %v", err)
	}
	// The minion's entries are read from its session, not by _gobble/*
	// from a client, which is R148's.
	var got []string
	f.a.mu.Lock()
	for _, e := range f.a.sessions[id].tree.Path() {
		got = append(got, e.Type)
	}
	f.a.mu.Unlock()
	if !slices.Contains(got, session.TypeCompaction) {
		t.Errorf("[R71] the minion's entries %v, want a compaction at m2's threshold", got)
	}
}

// A minion's request carries its own model's output limit: a guard
// (0076-MADR R72, R359).
func TestMinionOutputLimit_0076(t *testing.T) {
	f := minionRoot(t, "R72", Options{ModelInfo: minionModels})
	run := startMinion(t, "R72", f, m2Job("read"))
	reqs := f.script(run.Session()).Requests()
	if len(reqs) == 0 || reqs[0].MaxTokens != 2048 {
		t.Errorf("[R72] the minion's request limits %v, want m2's 2048", caps(reqs))
	}
}

// A provider refusal in a minion's turn marks the provider for every
// session, the Agent's marks being one: a guard (0076-MADR R88, R359).
func TestMinionSharesLimitMarks_0076(t *testing.T) {
	f := minionRoot(t, "R88", Options{})
	f.mu.Lock()
	f.scripts["s2"] = llmtest.NewScript(llmtest.Turn{Err: &llm.APIError{Status: 401, Message: "bad key", Err: llm.ErrAuth}})
	f.mu.Unlock()
	startMinion(t, "R88", f, minionJob("read"))
	f.a.marksMu.Lock()
	_, marked := f.a.marks["p"]
	f.a.marksMu.Unlock()
	if !marked {
		t.Error("[R88] a minion's refused key left its provider unmarked")
	}
}

// gatedModel is a script whose first call waits for release: entered
// closes when it starts.
type gatedModel struct {
	*llmtest.Script
	entered, release chan struct{}
	once             sync.Once
}

func (g *gatedModel) Stream(ctx context.Context, req *llm.Request) iter.Seq2[llm.Event, error] {
	first := false
	g.once.Do(func() { first = true; close(g.entered) })
	if first {
		select {
		case <-g.release:
		case <-ctx.Done():
		}
	}
	return g.Script.Stream(ctx, req)
}
