package acpserver

import (
	"context"
	"errors"
	"fmt"
	"iter"
	"log/slog"
	"slices"
	"strings"
	"testing"
	"time"

	acp "github.com/maccavelli/acp-go-sdk2"

	"github.com/maccavelli/gobble-cli/acpclient/acptest"
	"github.com/maccavelli/gobble-cli/llm"
	"github.com/maccavelli/gobble-cli/llm/catalog"
	"github.com/maccavelli/gobble-cli/llm/llmtest"
	"github.com/maccavelli/gobble-cli/llm/provider"
	"github.com/maccavelli/gobble-cli/session"
	"github.com/maccavelli/gobble-cli/session/jsonl"
)

// gated is a provider whose streams wait for open, or for their context.
type gated struct {
	llm.Provider
	open chan struct{}
}

func (g gated) Stream(ctx context.Context, req *llm.Request) iter.Seq2[llm.Event, error] {
	return func(yield func(llm.Event, error) bool) {
		select {
		case <-g.open:
		case <-ctx.Done():
			yield(nil, ctx.Err())
			return
		}
		for ev, err := range g.Provider.Stream(ctx, req) {
			if !yield(ev, err) {
				return
			}
		}
	}
}

// titleHarness is an agent whose small model is small, over the store in
// dir.
type titleHarness struct {
	c      *acptest.Conn
	ag     *Agent
	client *acptest.Client
	main   *llmtest.Script
	logs   *syncBuffer
}

func newTitleHarness(t *testing.T, dir string, main *llmtest.Script, small llm.Provider, with ...func(*Options)) *titleHarness {
	t.Helper()
	h := &titleHarness{client: &acptest.Client{}, main: main, logs: &syncBuffer{}}
	var title TitleOptions
	if small != nil {
		title = TitleOptions{Provider: func(*provider.ModelData, string, llm.Retry) (llm.Provider, error) { return small, nil }, ProviderID: "small", Model: "s1"}
	}
	o := Options{Version: "1.2.3", Store: jsonl.New(dir, jsonl.Options{}), Models: func() ModelChoice { return testModels },
		Provider: func(*provider.ModelData, string, llm.Retry) (llm.Provider, error) { return main, nil }, Title: title,
		Logger: slog.New(slog.NewTextHandler(h.logs, nil))}
	for _, f := range with {
		f(&o)
	}
	h.ag = New(o)
	h.c = acptest.Connect(t, h.ag, h.client)
	h.ag.SetConnection(h.c.Agent)
	t.Cleanup(func() {
		if err := h.ag.Close(); err != nil {
			t.Error(err)
		}
	})
	initialize(t, h.c.Client)
	return h
}

// waitFor polls cond until it holds, through the hang guard, which fails
// the test at its deadline (0095-MADR T9).
func waitFor(t *testing.T, cond func() bool) {
	t.Helper()
	waitCond(t, "waitFor's condition", cond)
}

// titled reports whether a session_info_update gave title.
func (h *titleHarness) titled(title string) bool {
	for _, u := range h.client.Updates() {
		if si := u.Update.SessionInfoUpdate; si != nil && si.Title == acp.PatchValue(title) {
			return true
		}
	}
	return false
}

func (h *titleHarness) usageEntries(id acp.SessionId) []session.Entry {
	h.ag.mu.Lock()
	s := h.ag.sessions[id]
	h.ag.mu.Unlock()
	s.appendMu.Lock()
	defer s.appendMu.Unlock()
	var out []session.Entry
	for _, e := range s.tree.Entries() {
		if e.Type == session.TypeUsage {
			out = append(out, e)
		}
	}
	return out
}

// A new session's first prompt names it: the small model is asked, with
// gobble's prompt and the message in its block, at its lowest level and
// a small cap; the reply, cleaned, is the session's name, reported, and
// its usage an entry of its own, counted by /usage. A later prompt asks
// nothing (0005-PLAN F5-5 decisions 4 to 8).
func TestTitleFirstPrompt(t *testing.T) {
	small := llmtest.NewScript(llmtest.Text("<think>hm</think>\n\n  \"Fix the flaky login test.\"  \nmore"))
	h := newTitleHarness(t, t.TempDir(), llmtest.NewScript(llmtest.Text("ok"), llmtest.Text("ok again")), small)
	id := newSession(t, h.c, t.TempDir(), nil).SessionId
	first := "Fix the flaky login test in auth_test.go " + strings.Repeat("x", 2500)
	if _, err := prompt(t, h.c, id, first); err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool { return h.titled("Fix the flaky login test") })
	req := small.Requests()[0]
	llmtest.AssertSystem(t, req, titlePrompt)
	if got := req.Messages[1].Content[0].Text; got != "<user_message>\n"+first[:2000]+"\n</user_message>" ||
		req.Model != "s1" || req.Thinking != "off" || req.MaxTokens != 128 || len(req.Tools) != 0 {
		t.Fatalf("title request %+v", req)
	}
	if es := h.usageEntries(id); len(es) != 1 || es[0].Kind != usageKindTitle || es[0].Provider != "small" || es[0].Model != "s1" ||
		es[0].Usage == nil || es[0].Usage.Input != 10 {
		t.Fatalf("usage entries %+v", es)
	}
	if got := mustExt(t, h.c, "_gobble/get_state", map[string]any{"sessionId": id})["sessionName"]; got != "Fix the flaky login test" {
		t.Fatalf("name %v", got)
	}
	if _, err := prompt(t, h.c, id, "and again"); err != nil {
		t.Fatal(err)
	}
	if usage, _ := slash(t, h.c, h.client, id, "/usage"); !strings.Contains(usage, "Input: 30\n") {
		t.Fatalf("/usage does not count the title's 10 input tokens with the two turns' 20:\n%s", usage)
	}
	if n := len(small.Requests()); n != 1 {
		t.Fatalf("%d title requests, want 1", n)
	}
}

// The title's limit is unchanged by 0071: min(128, C) with C the small
// model's raw cap, never fitted, while the turn asks for its model's cap
// (0071-MADR D7, L20).
func TestTitleCapUnchanged_0071(t *testing.T) {
	small := llmtest.NewScript(llmtest.Text("A title"))
	main := llmtest.NewScript(llmtest.Text("ok"))
	h := newTitleHarness(t, t.TempDir(), main, small, func(o *Options) {
		o.ModelInfo = func(_ *provider.ModelData, provider, model string) llm.Model {
			return llm.Model{Provider: provider, ID: model, ContextWindow: 200000, MaxTokens: 8192}
		}
	})
	id := newSession(t, h.c, t.TempDir(), nil).SessionId
	if _, err := prompt(t, h.c, id, "Name this session"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool { return h.titled("A title") })
	if got := small.Requests()[0].MaxTokens; got != 128 {
		t.Errorf("the title asked for %d, want 128", got)
	}
	if got := main.Requests()[0].MaxTokens; got != 8192 {
		t.Errorf("the turn asked for %d, want the model's 8,192", got)
	}
}

// No title without a small model, for a session named at its start, for a
// resumed session with a conversation, or for a first prompt that is a
// command; the first prompt after such a command names it (decision 4).
func TestTitleNotWanted(t *testing.T) {
	plainDir, plainCwd := t.TempDir(), t.TempDir()
	h := newTitleHarness(t, plainDir, llmtest.NewScript(llmtest.Text("ok")), nil)
	id := newSession(t, h.c, plainCwd, nil).SessionId
	if _, err := prompt(t, h.c, id, "hello"); err != nil {
		t.Fatal(err)
	}
	if h.ag.sessions[id].titleCancel != nil {
		t.Fatal("a title started with no small model")
	}
	if _, err := h.c.Client.CloseSession(t.Context(), acp.CloseSessionRequest{SessionId: id}); err != nil {
		t.Fatal(err)
	}
	// Unnamed, with a conversation, resumed where a small model is set.
	never := llmtest.NewScript(llmtest.Text("Never"))
	h3 := newTitleHarness(t, plainDir, llmtest.NewScript(llmtest.Text("ok")), never)
	if _, err := h3.c.Client.LoadSession(t.Context(), acp.LoadSessionRequest{SessionId: id, Cwd: plainCwd, McpServers: []acp.McpServer{}}); err != nil {
		t.Fatal(err)
	}
	if _, err := prompt(t, h3.c, id, "more"); err != nil {
		t.Fatal(err)
	}
	if h3.ag.sessions[id].titleCancel != nil || len(never.Requests()) != 0 {
		t.Fatal("an unnamed resumed session with a conversation was titled")
	}

	small := llmtest.NewScript(llmtest.Text("Named by the model"))
	dir, cwd := t.TempDir(), t.TempDir()
	h = newTitleHarness(t, dir, llmtest.NewScript(llmtest.Text("ok"), llmtest.Text("ok"), llmtest.Text("ok")), small)
	named := newSession(t, h.c, cwd, map[string]any{"gobble": map[string]any{"name": "Mine"}}).SessionId
	if _, err := prompt(t, h.c, named, "hello"); err != nil {
		t.Fatal(err)
	}
	other := newSession(t, h.c, cwd, nil).SessionId
	if _, err := prompt(t, h.c, other, "/help"); err != nil {
		t.Fatal(err)
	}
	if n := len(small.Requests()); n != 0 {
		t.Fatalf("%d title requests for a named session and a command", n)
	}
	if _, err := prompt(t, h.c, other, "now the work"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool { return h.titled("Named by the model") })
	if _, err := h.c.Client.CloseSession(t.Context(), acp.CloseSessionRequest{SessionId: named}); err != nil {
		t.Fatal(err)
	}
	if _, err := h.c.Client.LoadSession(t.Context(), acp.LoadSessionRequest{SessionId: other, Cwd: cwd, McpServers: []acp.McpServer{}}); err == nil {
		t.Fatal("loading an open session")
	}
	if _, err := h.c.Client.CloseSession(t.Context(), acp.CloseSessionRequest{SessionId: other}); err != nil {
		t.Fatal(err)
	}
	h2 := newTitleHarness(t, dir, llmtest.NewScript(llmtest.Text("ok")), llmtest.NewScript(llmtest.Text("Never")))
	if _, err := h2.c.Client.LoadSession(t.Context(), acp.LoadSessionRequest{SessionId: named, Cwd: cwd, McpServers: []acp.McpServer{}}); err != nil {
		t.Fatal(err)
	}
	if _, err := prompt(t, h2.c, named, "more"); err != nil {
		t.Fatal(err)
	}
	if h2.ag.sessions[named].titleCancel != nil {
		t.Fatal("a resumed session with a conversation was titled")
	}
}

// One title a session: a first turn that fails before writing anything
// leaves the session without a conversation, and with its title failed it
// has no name either; the next prompt does not try again (decision 4).
func TestTitleOnce(t *testing.T) {
	small := llmtest.NewScript(llmtest.Turn{Err: errors.New("the small model failed")}, llmtest.Text("Twice"))
	client := &acptest.Client{}
	ag := New(Options{Version: "1.2.3", Store: jsonl.New(t.TempDir(), jsonl.Options{}), Models: func() ModelChoice { return testModels },
		Provider: func(*provider.ModelData, string, llm.Retry) (llm.Provider, error) {
			return nil, errors.New("no provider")
		},
		Title: TitleOptions{Provider: func(*provider.ModelData, string, llm.Retry) (llm.Provider, error) { return small, nil }, ProviderID: "small", Model: "s1"}})
	c := acptest.Connect(t, ag, client)
	ag.SetConnection(c.Agent)
	t.Cleanup(func() {
		if err := ag.Close(); err != nil {
			t.Error(err)
		}
	})
	initialize(t, c.Client)
	id := newSession(t, c, t.TempDir(), nil).SessionId
	s := ag.sessions[id]
	var first chan struct{}
	for i, text := range []string{"first", "second"} {
		if _, err := prompt(t, c, id, text); err == nil {
			t.Fatalf("%s: the turn did not fail", text)
		}
		ag.mu.Lock()
		done := s.titleDone
		ag.mu.Unlock()
		if i == 0 {
			first = done
		} else if done != first {
			t.Fatal("the second prompt started a second title")
		}
	}
	<-first
	if n := len(small.Requests()); n != 1 {
		t.Fatalf("%d title requests, want 1", n)
	}
}

// A name given while the title runs wins; the turn does not wait for the
// title; and closing the session stops a title still running, writing
// nothing (decisions 4, 7 and 9).
func TestTitleRace(t *testing.T) {
	open := make(chan struct{})
	small := llmtest.NewScript(llmtest.Text("The model's title"))
	h := newTitleHarness(t, t.TempDir(), llmtest.NewScript(llmtest.Text("ok")), gated{Provider: small, open: open})
	id := newSession(t, h.c, t.TempDir(), nil).SessionId
	if _, err := prompt(t, h.c, id, "do the work"); err != nil { // returns while the title waits
		t.Fatal(err)
	}
	if _, err := prompt(t, h.c, id, "/name Mine"); err != nil {
		t.Fatal(err)
	}
	close(open)
	waitFor(t, func() bool { return len(h.usageEntries(id)) == 1 })
	h.ag.closeTitle(h.ag.sessions[id])
	if h.titled("The model's title") || mustExt(t, h.c, "_gobble/get_state", map[string]any{"sessionId": id})["sessionName"] != "Mine" {
		t.Fatal("the title replaced the user's name")
	}

	// closeWait an hour: a close that waits for the title instead of
	// stopping it hangs, and -timeout names it (0095-MADR T2).
	setCloseWait(t, time.Hour)
	never := make(chan struct{})
	h = newTitleHarness(t, t.TempDir(), llmtest.NewScript(llmtest.Text("ok")), gated{Provider: llmtest.NewScript(llmtest.Text("T")), open: never})
	id = newSession(t, h.c, t.TempDir(), nil).SessionId
	if _, err := prompt(t, h.c, id, "do the work"); err != nil {
		t.Fatal(err)
	}
	s := h.ag.sessions[id]
	if _, err := h.c.Client.CloseSession(t.Context(), acp.CloseSessionRequest{SessionId: id}); err != nil {
		t.Fatal(err)
	}
	select {
	case <-s.titleDone:
	default:
		t.Fatal("the title still runs after session/close")
	}
	if h.titled("T") || strings.Contains(h.logs.String(), "was not named") {
		t.Fatalf("closing: logs %q", h.logs.String())
	}
}

// A reply with no title, or a failed call, names nothing and is logged
// (decisions 4 and 6); a failed call that reported tokens writes them as a
// title usage entry, one that reported none writes nothing (0077-MADR U3,
// U4).
func TestTitleFailure(t *testing.T) {
	for _, c := range []struct {
		name  string
		turn  llmtest.Turn
		usage int
		why   string
	}{
		{"empty", llmtest.Text("<think>only thinking</think>\n  \n"), 1, "the small model gave no title"},
		{"error", llmtest.Turn{Err: errors.New("boom")}, 0, "boom"},
		{"error_after_usage", llmtest.Turn{Events: []llm.Event{llm.Usage{InputTokens: 12, OutputTokens: 5}}, Err: errors.New("boom")}, 1, "boom"},
	} {
		t.Run(c.name, func(t *testing.T) {
			h := newTitleHarness(t, t.TempDir(), llmtest.NewScript(llmtest.Text("ok")), llmtest.NewScript(c.turn))
			id := newSession(t, h.c, t.TempDir(), nil).SessionId
			if _, err := prompt(t, h.c, id, "do the work"); err != nil {
				t.Fatal(err)
			}
			waitFor(t, func() bool { return strings.Contains(h.logs.String(), "title: the session was not named") })
			es := h.usageEntries(id)
			if !strings.Contains(h.logs.String(), c.why) || len(es) != c.usage ||
				mustExt(t, h.c, "_gobble/get_state", map[string]any{"sessionId": id})["sessionName"] != nil {
				t.Errorf("logs %q, %d usage entries; want %d", h.logs.String(), len(es), c.usage)
			}
			if c.name == "error_after_usage" && len(es) == 1 && (es[0].Kind != usageKindTitle || es[0].Usage.Input != 12 || es[0].Usage.Output != 5) {
				t.Errorf("entry %+v (usage %+v); want the title's, input 12, output 5", es[0], es[0].Usage)
			}
		})
	}
}

// A reply's first line, without a leading <think> block, quotes, a final
// mark or extra spaces, cut to 60 characters (decision 6).
func TestCleanTitle(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"Fix login test", "Fix login test"},
		{"<think>\nreasoning\n</think>\nFix login test", "Fix login test"},
		{"\n\n  “Fix   login\ttest?”  \nsecond line", "Fix login test"},
		{"'Rename the parser'.", "Rename the parser"},
		{"Wow!!!", "Wow"},
		{strings.Repeat("abcdefghij", 8), strings.Repeat("abcdefghij", 6)},
		{"   \n", ""},
	} {
		if got := cleanTitle(c.in); got != c.want {
			t.Errorf("cleanTitle(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

// A title whose call ends at its output limit is not used, as a cut summary
// is not: its usage is written, the session takes no name, and the failure
// is logged (0071-MADR P30, the owner's "Discard a cut title
// (Recommended)").
func TestTitleCutDiscarded_0071(t *testing.T) {
	small := llmtest.NewScript(llmtest.Turn{Events: []llm.Event{llm.TextDelta{Text: "A cut ti"},
		llm.Usage{InputTokens: 10, OutputTokens: 128}, llm.Done{StopReason: llm.StopMaxTokens}}})
	h := newTitleHarness(t, t.TempDir(), llmtest.NewScript(llmtest.Text("ok")), small)
	id := newSession(t, h.c, t.TempDir(), nil).SessionId
	if _, err := prompt(t, h.c, id, "do the work"); err != nil {
		t.Fatal(err)
	}
	// The title's work has ended once it named the session or logged why not.
	waitFor(t, func() bool {
		return h.titled("A cut ti") || strings.Contains(h.logs.String(), "title: the session was not named")
	})
	if es := h.usageEntries(id); len(es) != 1 || es[0].Kind != usageKindTitle {
		t.Errorf("usage entries %+v, want the title's", es)
	}
	if h.titled("A cut ti") || mustExt(t, h.c, "_gobble/get_state", map[string]any{"sessionId": id})["sessionName"] != nil {
		t.Errorf("the session took the cut title; logs %q", h.logs.String())
	}
	if !strings.Contains(h.logs.String(), "cut at its output limit") {
		t.Errorf("logs %q, want the cut named", h.logs.String())
	}
}

// reasoningTitle is a title harness whose small model's facts are info,
// as Options.ModelInfo merges them, so models.json's reasoning counts as
// the document's (0074-MADR R14).
func reasoningTitle(t *testing.T, info llm.Model, small *llmtest.Script) *titleHarness {
	t.Helper()
	return newTitleHarness(t, t.TempDir(), llmtest.NewScript(llmtest.Text("ok")), small, func(o *Options) {
		o.ModelInfo = func(_ *provider.ModelData, provider, model string) llm.Model {
			m := info
			m.Provider, m.ID = provider, model
			return m
		}
	})
}

// titleNamedOrNot reports that session id's title has named it or logged
// why not.
func (h *titleHarness) titleNamedOrNot(title string) bool {
	return h.titled(title) || strings.Contains(h.logs.String(), "title: the session was not named")
}

// A session started at high on a model models.json says does not reason
// sends its summaries at the model's own level, off, with no efforts, so
// nothing is sent: /compact's and an automatic compaction's summary clamp
// the session's level as its turns do (0074-MADR R23, R30).
func TestSummaryLevelClamped_0074(t *testing.T) {
	reasoningFalse := llm.Model{ContextWindow: 120000, MaxTokens: 4096, ReasoningKnown: true, Efforts: []string{"none", "low", "high"}}
	for _, c := range []struct {
		name    string
		turns   []llmtest.Turn
		prompts []string
	}{
		{"compact", []llmtest.Turn{llmtest.Text(big(100)), llmtest.Text(big(100)), llmtest.Text("S")},
			[]string{"one " + big(100), "two " + big(100), "/compact"}},
		{"auto", []llmtest.Turn{full("r1", 110000), llmtest.Text("SUMMARY"), llmtest.Text("after")}, []string{p1, p2}},
	} {
		t.Run(c.name, func(t *testing.T) {
			h := newLimitHarness(t, SessionSettings{Thinking: "high"}, map[string]llm.Model{"fake/m1": reasoningFalse}, c.turns...)
			id := h.session()
			for _, p := range c.prompts {
				h.mustPrompt(id, p)
			}
			sums := h.summaries()
			if len(sums) == 0 {
				t.Fatal("no summary request")
			}
			for i, r := range append(sums, h.calls()...) {
				if r.Thinking != thinkingOff || len(r.Efforts) != 0 {
					t.Errorf("request %d (%d summaries first): level %q, efforts %q; want off and none", i, len(sums), r.Thinking, r.Efforts)
				}
			}
		})
	}
}

// A turn's, a summary's and a title's request carry the model's efforts as
// the merged facts list them, so the provider can send off and minimal as
// the model's none and minimal only where listed; a model models.json says
// does not reason carries none, so off sends nothing there; the turn reads
// them after its model's discovery (0074-MADR R18, R22 to R24).
func TestRequestEfforts_0074(t *testing.T) {
	efforts := []string{"none", "low", "medium", "high"}
	reasons := llm.Model{ContextWindow: 200000, MaxTokens: 32000, Reasoning: true, ReasoningKnown: true, Efforts: efforts}
	// models.json's reasoning: false over a document listing efforts, as
	// llm/provider's TestModelsJSONReasoningFalseKeepsEfforts_0074 merges it.
	reasoningFalse := reasons
	reasoningFalse.Reasoning = false
	for _, c := range []struct {
		name string
		m    llm.Model
		want []string
	}{
		{"reasons", reasons, efforts},
		{"reasoning_false", reasoningFalse, nil},
	} {
		t.Run(c.name+"/turn_and_summary", func(t *testing.T) {
			h := newLimitHarness(t, SessionSettings{}, map[string]llm.Model{"fake/m1": c.m},
				llmtest.Text(big(100)), llmtest.Text(big(100)), llmtest.Text("S"))
			id := h.session()
			for _, p := range []string{"one " + big(100), "two " + big(100), "/compact"} {
				h.mustPrompt(id, p)
			}
			turns, summaries := h.calls(), h.summaries()
			if len(turns) != 2 || len(summaries) == 0 {
				t.Fatalf("%d turn requests and %d summary requests, want 2 and at least 1", len(turns), len(summaries))
			}
			for i, r := range append(turns, summaries...) {
				if !slices.Equal(r.Efforts, c.want) {
					t.Errorf("request %d (%d turns first): efforts %q, want %q", i, len(turns), r.Efforts, c.want)
				}
			}
		})
		t.Run(c.name+"/title", func(t *testing.T) {
			small := llmtest.NewScript(llmtest.Text("A title"))
			h := reasoningTitle(t, c.m, small)
			id := newSession(t, h.c, t.TempDir(), nil).SessionId
			if _, err := prompt(t, h.c, id, "Name this session"); err != nil {
				t.Fatal(err)
			}
			waitFor(t, func() bool { return h.titleNamedOrNot("A title") })
			if got := small.Requests()[0].Efforts; !slices.Equal(got, c.want) {
				t.Errorf("title efforts %q, want %q", got, c.want)
			}
		})
	}
	// The catalog knows nothing of m1 until its discovery ends; the turn's
	// first request waits for it and carries the efforts it found.
	t.Run("after_discovery", func(t *testing.T) {
		d := &discoverRec{delay: 50 * time.Millisecond}
		var h *limitHarness
		d.then = func(provider, model string) { h.setInfo(provider+"/"+model, reasons) }
		h = newLimitHarnessWith(t, SessionSettings{}, map[string]llm.Model{}, func(o *Options) { o.Discover = d.discover },
			llmtest.Text("ok"))
		h.mustPrompt(h.session(), "hello")
		calls := h.calls()
		if len(calls) != 1 {
			t.Fatalf("%d turn requests, want 1", len(calls))
		}
		if !slices.Equal(calls[0].Efforts, efforts) {
			t.Errorf("turn efforts %q, want the discovered %q", calls[0].Efforts, efforts)
		}
	})
}

// A title model the catalog says reasons asks min(128 + 512, C) at its
// lowest level; one it says does not reason asks min(128, C); the cap is
// never above C. A cut or empty title at the larger cap names nothing and
// is not sent again (0074-MADR R1 to R5, R9, R10, R12, R17, R21).
func TestTitleCapReasoning_0074(t *testing.T) {
	// reasons lists no efforts: M6's model, which asks off (R21).
	reasons := llm.Model{ReasoningKnown: true, Reasoning: true}
	capped := func(m llm.Model, c int) llm.Model {
		m.ContextWindow, m.MaxTokens = 200000, c
		return m
	}
	for _, c := range []struct {
		name string
		info llm.Model
		want int
	}{
		{"reasons", reasons, 640},
		{"reasons_c_large", capped(reasons, 8192), 640},
		{"not_reasoning", capped(llm.Model{ReasoningKnown: true}, 8192), 128},
		{"c_between", capped(reasons, 384), 384},
		{"c_below_128", capped(reasons, 100), 100},
	} {
		t.Run(c.name, func(t *testing.T) {
			small := llmtest.NewScript(llmtest.Text("A title"))
			h := reasoningTitle(t, c.info, small)
			id := newSession(t, h.c, t.TempDir(), nil).SessionId
			if _, err := prompt(t, h.c, id, "Name this session"); err != nil {
				t.Fatal(err)
			}
			waitFor(t, func() bool { return h.titleNamedOrNot("A title") })
			req := small.Requests()[0]
			if req.MaxTokens != c.want {
				t.Errorf("the title asked for %d, want %d", req.MaxTokens, c.want)
			}
			// The lowest real level, after default (R9, R28): off for each.
			if want := catalog.ModelLevels(c.info)[0]; req.Thinking != want || want != "off" {
				t.Errorf("the title asked level %q, want the lowest real level, %q (off)", req.Thinking, want)
			}
		})
	}
	// R10: cut at the larger cap, discarded with its usage written.
	t.Run("cut_at_larger_cap", func(t *testing.T) {
		small := llmtest.NewScript(llmtest.Turn{Events: []llm.Event{llm.TextDelta{Text: "A cut ti"},
			llm.Usage{InputTokens: 10, OutputTokens: 640}, llm.Done{StopReason: llm.StopMaxTokens}}})
		h := reasoningTitle(t, reasons, small)
		id := newSession(t, h.c, t.TempDir(), nil).SessionId
		if _, err := prompt(t, h.c, id, "do the work"); err != nil {
			t.Fatal(err)
		}
		waitFor(t, func() bool { return h.titleNamedOrNot("A cut ti") })
		if got := maxTokensOf(small.Requests()); !slices.Equal(got, []int{640}) {
			t.Errorf("title requests asking %v, want one at 640", got)
		}
		if es := h.usageEntries(id); len(es) != 1 || es[0].Kind != usageKindTitle {
			t.Errorf("usage entries %+v, want the title's", es)
		}
		if h.titled("A cut ti") || !strings.Contains(h.logs.String(), "cut at its output limit") {
			t.Errorf("the cut title was used, or not logged; logs %q", h.logs.String())
		}
	})
	// R12: the owner's error, an empty answer cut by reasoning, is logged
	// and not sent again.
	t.Run("empty_answer_not_resent", func(t *testing.T) {
		empty := fmt.Errorf("%w: %w: max_output_tokens: the answer has no content", llm.ErrIncomplete, llm.ErrEmptyReply)
		small := llmtest.NewScript(llmtest.Turn{Err: empty}, llmtest.Text("A title"))
		h := reasoningTitle(t, reasons, small)
		id := newSession(t, h.c, t.TempDir(), nil).SessionId
		if _, err := prompt(t, h.c, id, "do the work"); err != nil {
			t.Fatal(err)
		}
		waitFor(t, func() bool { return h.titleNamedOrNot("A title") })
		if got := maxTokensOf(small.Requests()); !slices.Equal(got, []int{640}) {
			t.Errorf("title requests asking %v, want one at 640", got)
		}
		if h.titled("A title") || !strings.Contains(h.logs.String(), "the answer has no content") {
			t.Errorf("the session was named, or the empty answer not logged; logs %q", h.logs.String())
		}
	})
}
