package mcpclient

import (
	"context"
	"encoding/json/jsontext"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/maccavelli/gobble-cli/internal/testwait"
	"github.com/maccavelli/gobble-cli/jsonx"
	"github.com/maccavelli/gobble-cli/mcpclient/mcptest"
	"github.com/maccavelli/gobble-cli/tool"
)

func TestMain(m *testing.M) {
	mcptest.ServeStdioIfAsked()
	os.Exit(m.Run())
}

// stdioFixture is the stdio fixture as a server named name, with extra
// environment.
func stdioFixture(t *testing.T, name string, extra ...Pair) Server {
	t.Helper()
	cmd, env := mcptest.StdioServer(t)
	s := Server{Name: name, Command: cmd, Timeout: DefaultTimeout, Enabled: true, Literal: true}
	for k, v := range env {
		s.Env = append(s.Env, Pair{Name: k, Value: v})
	}
	s.Env = append(s.Env, extra...)
	return s
}

func httpFixture(name, url string, headers ...Pair) Server {
	return Server{Name: name, URL: url, Headers: headers, Timeout: DefaultTimeout, Enabled: true}
}

func connectAll(t *testing.T, o Options, servers ...Server) *Manager {
	t.Helper()
	m := Start(t.Context(), servers, o)
	t.Cleanup(func() {
		if err := m.Close(); err != nil {
			t.Logf("close: %v", err)
		}
	})
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	if err := m.Wait(ctx); err != nil {
		t.Fatal(err)
	}
	return m
}

func names(tools []tool.Tool) []string {
	out := make([]string, len(tools))
	for i, tl := range tools {
		out[i] = tl.Spec().Name
	}
	return out
}

func byName(t *testing.T, tools []tool.Tool, name string) tool.Tool {
	t.Helper()
	for _, tl := range tools {
		if tl.Spec().Name == name {
			return tl
		}
	}
	t.Fatalf("no tool %s in %v", name, names(tools))
	return nil
}

func call(t *testing.T, tl tool.Tool, args string) tool.Result {
	t.Helper()
	res, err := tl.Run(t.Context(), tool.Call{ID: "c1", Name: tl.Spec().Name, Args: jsontext.Value(args)}, tool.Env{})
	if err != nil {
		t.Fatal(err)
	}
	return res
}

// A stdio and an HTTP server both connect, and their tools run.
func TestStdioAndHTTP(t *testing.T) {
	m := connectAll(t, Options{Cwd: t.TempDir(), ClientName: "gobble", ClientVersion: "0.0.0-test"},
		stdioFixture(t, "fx"), httpFixture("web", mcptest.HTTPServer(t, "")))
	tools := m.Tools(nil)
	for _, want := range []string{"mcp__fx__echo", "mcp__fx__add", "mcp__fx__sleep", "mcp__fx__dotted_name", "mcp__web__echo"} {
		byName(t, tools, want)
	}
	echo := byName(t, tools, "mcp__fx__echo")
	if !echo.Spec().Annotations.ReadOnlyHint || echo.Spec().Kind != tool.KindOther {
		t.Fatalf("echo spec %+v", echo.Spec())
	}
	if d, ok := echo.(tool.Describer); !ok || d.Describe(tool.Call{}, tool.Env{}) != "fx/echo" {
		t.Fatal("echo is not titled fx/echo")
	}
	if res := call(t, echo, `{"text":"hi"}`); res.IsError || res.Text() != "hi" {
		t.Fatalf("echo = %+v", res)
	}
	if res := call(t, byName(t, tools, "mcp__web__add"), `{"a":2,"b":3}`); res.IsError || res.Text() != "5" {
		t.Fatalf("add = %+v", res)
	}
	if res := call(t, echo, `[1]`); !res.IsError {
		t.Fatalf("array arguments = %+v", res)
	}
	got := m.Tools(func(n string) bool { return n == "mcp__fx__add" })
	if !slices.Equal(names(got), []string{"mcp__fx__add"}) {
		t.Fatalf("allow kept %v", names(got))
	}
	for _, st := range m.Statuses() {
		if st.State != StateConnected || len(st.Tools) != 4 || st.Exposure != "direct" {
			t.Errorf("status %+v", st)
		}
	}
}

// A Manager reports each tool whose schema the rule met (0060-MADR D4): the
// real schema is rewritten, the nullable one flagged, each once however
// often the tools are listed, none for the plain fixture, and only a tool
// the filter offers.
func TestSchemaNotes(t *testing.T) {
	url, _ := mcptest.UnionHTTPServer(t)
	m := connectAll(t, Options{}, httpFixture("fx", url), httpFixture("plain", mcptest.HTTPServer(t, "")))
	var tools []tool.Tool
	for range 3 { // each listing gives the same tools, so nothing is noted twice
		tools = m.Tools(nil)
	}
	wantFlagged := []SchemaNote{{Server: "fx", Tool: mcptest.PickOneTool, Name: "mcp__fx__pick_one"}}
	got := m.FlaggedTools(nil)
	if len(got) != 1 || got[0].Server != wantFlagged[0].Server || got[0].Tool != wantFlagged[0].Tool || got[0].Name != wantFlagged[0].Name ||
		!strings.Contains(got[0].Reason, "its root anyOf has a branch that is not an object") {
		t.Fatalf("flagged %+v, want one: %+v with the reason", got, wantFlagged)
	}
	rewritten := m.RewrittenTools(nil)
	if len(rewritten) != 1 || rewritten[0].Server != "fx" || rewritten[0].Tool != mcptest.ExecutePipelineTool ||
		rewritten[0].Name != "mcp__fx__execute_pipeline" || rewritten[0].Reason != "" {
		t.Fatalf("rewritten %+v, want only fx's execute_pipeline", rewritten)
	}
	for _, n := range append(slices.Clone(got), rewritten...) {
		if n.Server == "plain" {
			t.Errorf("a plain tool was noted: %+v", n)
		}
	}
	// The spec of each: the rewrite, and the nullable shape as given.
	var spec map[string]any
	if err := jsonx.Unmarshal(byName(t, tools, "mcp__fx__execute_pipeline").Spec().InputSchema, &spec); err != nil ||
		!equalJSON(spec, readData(t, "magictools-execute-pipeline.rewritten.json")) {
		t.Fatalf("execute_pipeline's schema: %v\n%v", err, spec)
	}
	var pick map[string]any
	if err := jsonx.Unmarshal(byName(t, tools, "mcp__fx__pick_one").Spec().InputSchema, &pick); err != nil ||
		!equalJSON(pick, decode(t, mcptest.NullableUnionSchema)) {
		t.Fatalf("pick_one's schema: %v\n%v", err, pick)
	}
	// A tool the filter leaves out is not noted: the remedy silences it.
	if n := m.FlaggedTools(func(name string) bool { return name != "mcp__fx__pick_one" }); len(n) != 0 {
		t.Errorf("flagged after the filter left it out: %+v", n)
	}
	if n := m.RewrittenTools(func(name string) bool { return name == "mcp__fx__pick_one" }); len(n) != 0 {
		t.Errorf("rewritten after the filter left it out: %+v", n)
	}
	// A server with no union notes nothing.
	plain := connectAll(t, Options{}, httpFixture("plain", mcptest.HTTPServer(t, "")))
	if f, r := plain.FlaggedTools(nil), plain.RewrittenTools(nil); len(f) != 0 || len(r) != 0 {
		t.Errorf("plain server: flagged %+v, rewritten %+v", f, r)
	}
}

// A call of the rewritten tool reaches the server with its arguments as
// the model gave them: the schema the model reads changed, the call did not.
func TestRewrittenToolIsCalledAsGiven(t *testing.T) {
	url, calls := mcptest.UnionHTTPServer(t)
	m := connectAll(t, Options{}, httpFixture("fx", url))
	const args = `{"target":"/tmp/x","intent":"preview","dry_run":true}`
	if res := call(t, byName(t, m.Tools(nil), "mcp__fx__execute_pipeline"), args); res.IsError || res.Text() != "ran" {
		t.Fatalf("call = %+v", res)
	}
	if got := calls.Args(); len(got) != 1 || got[0] != args {
		t.Fatalf("the server received %q, want %q", got, args)
	}
}

// A call that outlives the server's timeout is an error result naming it.
// The tool sleeps for a day, so only the timeout ends the call; a call that
// ignored it would hang, and the hang guard names it (0095-PLAN P6 step 3).
func TestCallTimeout(t *testing.T) {
	s := stdioFixture(t, "fx")
	s.Timeout = 500 * time.Millisecond
	m := connectAll(t, Options{}, s)
	done := runAsync(t.Context(), byName(t, m.Tools(nil), "mcp__fx__sleep"), `{"ms":86400000}`)
	got := testwait.For(t, "the call's timeout result", done)
	if got.err != nil || !got.r.IsError || got.r.Text() != "MCP tool fx/sleep timed out after 0.5 s" {
		t.Fatalf("sleep = %+v, %v", got.r, got.err)
	}
}

// A bearer header resolves from the environment; unset, the server fails
// with Pi's message; with no Authorization header, a 401 means sign-in.
func TestBearerAndSignIn(t *testing.T) {
	url := mcptest.HTTPServer(t, "sekrit")
	auth := Pair{Name: "Authorization", Value: "Bearer ${FX_TOKEN}"}
	with := connectAll(t, Options{Getenv: func(k string) string { return map[string]string{"FX_TOKEN": "sekrit"}[k] }},
		httpFixture("web", url, auth))
	if st := with.Statuses()[0]; st.State != StateConnected {
		t.Fatalf("with the token: %+v", st)
	}
	without := connectAll(t, Options{Getenv: func(string) string { return "" }}, httpFixture("web", url, auth), httpFixture("open", url))
	sts := without.Statuses()
	if sts[0].State != StateFailed || sts[0].Error != `Failed to resolve MCP server "web" header "Authorization" from environment variable: FX_TOKEN` {
		t.Fatalf("unset token: %+v", sts[0])
	}
	if sts[1].State != StateNeedsAuth || sts[1].Error != `MCP server "open" requires sign-in, which arrives with 0005-PLAN F8 (gobble mcp login)` {
		t.Fatalf("no header: %+v", sts[1])
	}
	if len(without.Tools(nil)) != 0 {
		t.Fatal("servers that did not connect offered tools")
	}
}

// A stdio server that exits shows its stderr in the error.
func TestStderrInTheError(t *testing.T) {
	m := connectAll(t, Options{}, stdioFixture(t, "bad", Pair{Name: mcptest.EnvFail, Value: "boom: no config"}))
	st := m.Statuses()[0]
	if st.State != StateFailed || !strings.Contains(st.Error, "boom: no config") {
		t.Fatalf("status %+v", st)
	}
}

// A disabled server is listed and never started.
func TestDisabled(t *testing.T) {
	marker := t.TempDir() + "/started"
	s := stdioFixture(t, "off", Pair{Name: mcptest.EnvMarker, Value: marker})
	s.Enabled = false
	m := connectAll(t, Options{}, s)
	if st := m.Statuses()[0]; st.State != StateDisabled || st.Enabled {
		t.Fatalf("status %+v", st)
	}
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("a disabled server was started")
	}
}

// HTTP requests carry the User-Agent and the configured headers.
func TestHTTPHeaders(t *testing.T) {
	var (
		mu  sync.Mutex
		uas []string
		xs  []string
	)
	srv := mcptest.NewServer()
	h := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return srv }, nil)
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		uas, xs = append(uas, r.UserAgent()), append(xs, r.Header.Get("X-Team"))
		mu.Unlock()
		h.ServeHTTP(w, r)
	}))
	t.Cleanup(func() { ts.CloseClientConnections(); ts.Close() })
	connectAll(t, Options{UserAgent: "gobble/1.2.3 (test)"}, httpFixture("web", ts.URL, Pair{Name: "X-Team", Value: "blue"}))
	mu.Lock()
	defer mu.Unlock()
	if len(uas) == 0 || uas[0] != "gobble/1.2.3 (test)" || xs[0] != "blue" {
		t.Fatalf("user agents %q, headers %q", uas, xs)
	}
}

// Results convert as Pi converts them.
func TestResultText(t *testing.T) {
	size := int64(2048)
	r := &mcp.CallToolResult{Content: []mcp.Content{
		&mcp.TextContent{Text: "one"},
		&mcp.ImageContent{MIMEType: "image/png", Data: []byte{1}},
		&mcp.AudioContent{MIMEType: "audio/wav", Data: []byte{1}},
		&mcp.ResourceLink{URI: "file:///a.txt", Name: "a", MIMEType: "text/plain", Size: &size, Description: "notes"},
		&mcp.EmbeddedResource{Resource: &mcp.ResourceContents{URI: "file:///b", Text: "embedded"}},
		&mcp.EmbeddedResource{Resource: &mcp.ResourceContents{URI: "file:///c.json", MIMEType: "application/json", Blob: []byte(`{"x":1}`)}},
		&mcp.EmbeddedResource{Resource: &mcp.ResourceContents{URI: "file:///d.bin", Blob: []byte{0}}},
	}}
	want := strings.Join([]string{
		"one", tool.ImageNotSent, "[audio audio/wav omitted]",
		`[Resource file:///a.txt "a" (text/plain, 2.0KB): notes]`, "embedded", `{"x":1}`,
		"[binary resource file:///d.bin (unknown type) omitted]",
	}, "\n")
	if got := resultText(r); got != want {
		t.Fatalf("text\n%s\nwant\n%s", got, want)
	}
	structured := &mcp.CallToolResult{StructuredContent: map[string]any{"b": 1, "a": "x"}}
	if got := resultText(structured); got != "{\n  \"a\": \"x\",\n  \"b\": 1\n}" {
		t.Fatalf("structured %q", got)
	}
}
