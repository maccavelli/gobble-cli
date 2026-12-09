package acpserver

import (
	"context"
	"errors"
	"fmt"
	"iter"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	acp "github.com/maccavelli/acp-go-sdk2"

	"github.com/maccavelli/gobble-cli/acpclient/acptest"
	"github.com/maccavelli/gobble-cli/jsonx"
	"github.com/maccavelli/gobble-cli/llm"
	"github.com/maccavelli/gobble-cli/llm/llmtest"
	"github.com/maccavelli/gobble-cli/llm/provider"
	"github.com/maccavelli/gobble-cli/session/jsonl"
)

// 0085-MADR S14: a listing that came back unreadable, and a plan session's
// valid empty one, are worded as such, never as a generic failure.
func TestStateOfNamesTheReason_0085(t *testing.T) {
	for _, c := range []struct {
		name   string
		err    error
		state  ProviderState
		reason string
	}{
		{"incomplete", fmt.Errorf("x: %w", llm.ErrIncomplete), StateNotListed, "(unreadable listing)"},
		{"empty", fmt.Errorf("x: %w", provider.ErrListedNone), StateNotListed, "(lists no models)"},
	} {
		t.Run(c.name, func(t *testing.T) {
			state, reason := StateOf("openai", c.err)
			if state != c.state || reason != c.reason {
				t.Fatalf("StateOf = %s %q, want %s %q", state, reason, c.state, c.reason)
			}
		})
	}
	if StateNoListing.Usable() {
		t.Error("`no listing` is usable")
	}
}

// planChoice is the choice internal/cli builds for a ChatGPT plan session
// whose listing failed with nothing kept (its TestPickerPlanSessionFailedListingUnusable_0085):
// state `no listing`, its reason, no models, no known models.
var planChoice = ModelChoice{Provider: "fake", Models: []string{"m1"}, Default: "m1", Providers: []ProviderChoice{
	{ID: "fake", Label: "Fake", State: StateLive, Models: []string{"m1"}, Source: "env: FAKE_API_KEY", Methods: "API key"},
	{ID: "openai", Label: "OpenAI", State: StateNoListing, Reason: "(offline)", Source: "auth.json: sign-in", Methods: "API key; Use your ChatGPT plan with this app"},
}}

// planAgent is an agent over planChoice.
func planAgent(t *testing.T) (*acptest.Conn, *acptest.Client, acp.SessionId) {
	t.Helper()
	client := &acptest.Client{Allow: true}
	ag := New(Options{Version: "1.2.3", Provider: func(*provider.ModelData, string, llm.Retry) (llm.Provider, error) { return llmtest.NewScript(), nil },
		Models: func() ModelChoice { return planChoice }, Store: jsonl.New(t.TempDir(), jsonl.Options{})})
	c := acptest.Connect(t, ag, client)
	ag.SetConnection(c.Agent)
	t.Cleanup(func() {
		if err := ag.Close(); err != nil {
			t.Error(err)
		}
	})
	initialize(t, c.Client)
	return c, client, newSession(t, c, t.TempDir(), nil).SessionId
}

// 0085-MADR S31: /model shows a plan session that is not usable as its
// heading, state and reason, with no model under it.
func TestModelPickerUnusableWithoutKnown_0085(t *testing.T) {
	c, client, id := planAgent(t)
	text, _ := slash(t, c, client, id, "/model")
	if !strings.Contains(text, "**OpenAI** — no listing (offline)") || strings.Contains(text, "openai/") || strings.Contains(text, "Known models") {
		t.Fatalf("/model:\n%s", text)
	}
}

// 0085-MADR S31: /models openai shows the heading and reason without the
// known models.
func TestModelsCommandUnusableWithoutKnown_0085(t *testing.T) {
	c, client, id := planAgent(t)
	text, _ := slash(t, c, client, id, "/models openai")
	if !strings.Contains(text, "**OpenAI** — no listing (offline)") || strings.Contains(text, "Known models, offered once it is usable") {
		t.Fatalf("/models openai:\n%s", text)
	}
}

// 0085-MADR S20 (pass 3): a quota failure through _gobble/compact, which
// answers by promptError, says what to do for a signed-in session, and nothing
// of an API key.
func TestQuotaActionsInCompactReply_0085(t *testing.T) {
	const advice = "Wait for the reset, or use an API key: gobble auth login fake --method api-key"
	for _, c := range []struct{ name, source, want string }{
		{"session", SessionSource, advice},
		{"key", "env: FAKE_API_KEY", ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			refused := llmtest.Turn{Err: &llm.APIError{Status: 429, Provider: "fake", Limit: llm.LimitPlan, Err: fmt.Errorf("%w: refused", llm.ErrQuota)}}
			h := newCompactHarnessWith(t, harnessConfig{caps: offersCompaction, source: c.source}, SessionSettings{}, full("r1", 10), full("r2", 10), refused)
			id := h.session()
			h.mustPrompt(id, p1)
			h.mustPrompt(id, p2)
			_, err := ext(t, h.c, "_gobble/compact", map[string]any{"sessionId": id})
			re, ok := errors.AsType[*acp.RequestError](err)
			if !ok {
				t.Fatalf("err %v, want a JSON-RPC error", err)
			}
			if c.want != "" && !strings.Contains(re.Message, c.want) || c.want == "" && re.Message != "Internal error" {
				t.Errorf("message %q, want it to say %q", re.Message, c.want)
			}
		})
	}
}

// replyAgent is an agent whose run's provider is providerID, its credential
// from source, answering with p.
func replyAgent(t *testing.T, providerID, source string, p llm.Provider) *acptest.Conn {
	t.Helper()
	choice := ModelChoice{Provider: providerID, Models: []string{"m1"}, Default: "m1", Providers: []ProviderChoice{
		{ID: providerID, Label: providerID, State: StateLive, Models: []string{"m1"}, Source: source}}}
	a := New(Options{Version: "1.2.3", Store: jsonl.New(t.TempDir(), jsonl.Options{}), Models: func() ModelChoice { return choice },
		Provider: func(*provider.ModelData, string, llm.Retry) (llm.Provider, error) { return p, nil }})
	c := acptest.Connect(t, a, &acptest.Client{})
	a.SetConnection(c.Agent)
	t.Cleanup(func() {
		if err := a.Close(); err != nil {
			t.Error(err)
		}
	})
	initialize(t, c.Client)
	return c
}

// 0085-MADR S20: the failed prompt's JSON-RPC message says what to do under a
// limit that waits for a reset, or for credit, beside the error data, whose
// text stays the failure's own.
func TestQuotaActionsInReply_0085(t *testing.T) {
	const session, apiKey = SessionSource, "env: SOME_API_KEY"
	const advice = "Wait for the reset, or use an API key: gobble auth login "
	for _, c := range []struct {
		name, provider, source, limit, want string
	}{
		{"openai plan, session", "openai", session, llm.LimitPlan, advice + "openai --method api-key"},
		{"grok daily, session", "grok", session, llm.LimitDaily, advice + "grok --method api-key"},
		{"openai window, session", "openai", session, llm.LimitWindow, advice + "openai --method api-key"},
		{"openai weekly, session", "openai", session, llm.LimitWeekly, advice + "openai --method api-key"},
		{"openai monthly, session", "openai", session, llm.LimitMonthly, advice + "openai --method api-key"},
		{"openai plan, key", "openai", apiKey, llm.LimitPlan, ""},
		{"opencode daily, key", "opencode-go", apiKey, llm.LimitDaily, ""},
		{"credits, key", "kilo", apiKey, llm.LimitCredits, "Add credits, or use another provider"},
		{"free tier, key", "opencode-zen", apiKey, llm.LimitFreeTier, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			refused := &llm.APIError{Status: 429, Provider: c.provider, Limit: c.limit, Err: fmt.Errorf("%w: refused", llm.ErrQuota)}
			conn := replyAgent(t, c.provider, c.source, llmtest.NewScript(llmtest.Turn{Err: refused}))
			id := newSession(t, conn, t.TempDir(), nil).SessionId
			_, err := prompt(t, conn, id, "go")
			re, ok := errors.AsType[*acp.RequestError](err)
			if !ok {
				t.Fatalf("err %v, want a JSON-RPC error", err)
			}
			if has := strings.Contains(re.Message, c.want); c.want != "" && !has || c.want == "" && re.Message != "Internal error" {
				t.Errorf("message %q, want it to say %q", re.Message, c.want)
			}
			b, merr := jsonx.Marshal(re.Data)
			if merr != nil || !strings.Contains(string(b), refused.Error()) {
				t.Errorf("data %s (%v), want the failure's own text", b, merr)
			}
		})
	}
}

// 0085-MADR S34: a quota failure whose limit is a plan, window or daily one
// carries no outputLimitNote, though its call asked for a limit; credits
// keep it.
func TestCreditNoteSkippedForPlanLimits_0085(t *testing.T) {
	const note = "gobble asked for at most 32,000 output tokens (stated); some services hold credit or rate against that number; " +
		"set maxTokens for m1 under modelOverrides in models.json to ask for less"
	for _, c := range []struct{ limit, note string }{
		{llm.LimitPlan, ""}, {llm.LimitWindow, ""}, {llm.LimitDaily, ""}, {llm.LimitWeekly, ""}, {llm.LimitMonthly, ""}, {llm.LimitCredits, note},
	} {
		t.Run(c.limit, func(t *testing.T) {
			refused := &llm.APIError{Status: 429, Provider: "fake", Limit: c.limit, Err: fmt.Errorf("%w: refused", llm.ErrQuota)}
			h := newLimitHarness(t, SessionSettings{}, map[string]llm.Model{"fake/m1": {ContextWindow: 200000, MaxTokens: 32000}}, llmtest.Turn{Err: refused})
			_, err := prompt(t, h.c, h.session(), "hello")
			if err == nil {
				t.Fatal("the turn did not fail")
			}
			_, data := wireData(t, err)
			var d struct {
				OutputLimitNote string `json:"outputLimitNote"`
			}
			if jerr := jsonx.Unmarshal([]byte(data), &d); jerr != nil || d.OutputLimitNote != c.note {
				t.Errorf("outputLimitNote %q (%v), want %q", d.OutputLimitNote, jerr, c.note)
			}
		})
	}
}

// 0085-MADR S34: a rate limit keeps the note, and a quota failure that is no
// *llm.APIError, so states no limit, keeps it too.
func TestCreditNoteKeptForOtherLimits_0085(t *testing.T) {
	lim := llm.OutputLimit{Tokens: 32000, Basis: "stated"}
	for _, c := range []struct {
		name string
		err  error
	}{
		{"rate", &llm.APIError{Status: 429, Limit: llm.LimitRate, Err: fmt.Errorf("%w: slow down", llm.ErrRateLimited)}},
		{"no limit stated", fmt.Errorf("%w: spent", llm.ErrQuota)},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := creditNote(c.err, lim, "m1"); got == "" {
				t.Errorf("creditNote = none, want the note")
			}
		})
	}
}

// 0085-MADR S36: the hour bound is for a quota: a refused key's mark holds
// whatever the clock says.
func TestAuthMarkNotLapsedByTime_0085(t *testing.T) {
	start := time.Date(2026, 12, 8, 7, 0, 0, 0, time.UTC)
	var now atomic.Pointer[time.Time]
	now.Store(&start)
	refused := llmtest.Turn{Err: &llm.APIError{Status: 401, Err: fmt.Errorf("%w: refused", llm.ErrAuth)}}
	conn, client, _, id := markAgent(t, &now, nil, refused)
	if _, err := prompt(t, conn, id, "one"); err == nil {
		t.Fatal("the refused turn answered")
	}
	now.Store(new(start.Add(3 * time.Hour)))
	if text, _ := slash(t, conn, client, id, "/model"); !strings.Contains(text, "**Fake** — key rejected") {
		t.Fatalf("/model three hours on, want the refused key's mark kept:\n%s", text)
	}
}

// markAgent is an agent over multiModels on the agent's clock now, whose
// provider answers turns in order.
func markAgent(t *testing.T, now *atomic.Pointer[time.Time], opts func(*Options), turns ...llmtest.Turn) (*acptest.Conn, *acptest.Client, *Agent, acp.SessionId) {
	t.Helper()
	client := &acptest.Client{Allow: true}
	script := llmtest.NewScript(turns...)
	o := Options{Version: "1.2.3", Provider: func(*provider.ModelData, string, llm.Retry) (llm.Provider, error) { return script, nil },
		Models: func() ModelChoice { return multiModels }, Store: jsonl.New(t.TempDir(), jsonl.Options{}),
		Now: func() time.Time { return *now.Load() }}
	if opts != nil {
		opts(&o)
	}
	ag := New(o)
	conn := acptest.Connect(t, ag, client)
	ag.SetConnection(conn.Agent)
	t.Cleanup(func() {
		if err := ag.Close(); err != nil {
			t.Error(err)
		}
	})
	initialize(t, conn.Client)
	return conn, client, ag, newSession(t, conn, t.TempDir(), nil).SessionId
}

// refuseThenHold answers its first call with a spent quota and every later one
// with text that holds until the turn is cancelled.
type refuseThenHold struct {
	calls   atomic.Int32
	started chan struct{}
}

func (*refuseThenHold) ID() string                     { return "fake" }
func (*refuseThenHold) Capabilities() llm.Capabilities { return llm.Capabilities{} }
func (p *refuseThenHold) Stream(ctx context.Context, req *llm.Request) iter.Seq2[llm.Event, error] {
	if p.calls.Add(1) == 1 {
		return llmtest.NewScript(creditsRefused()).Stream(ctx, req)
	}
	return (&holdAfterText{started: p.started}).Stream(ctx, req)
}

// 0085-MADR S35 (pass 2): a cancelled turn proves nothing of its provider, so
// it leaves the mark; and a call that began before the mark was set leaves it.
func TestQuotaMarkKeptByCancelledOrOlderCall_0085(t *testing.T) {
	start := time.Date(2026, 12, 8, 7, 0, 0, 0, time.UTC)
	t.Run("cancelled turn", func(t *testing.T) {
		var now atomic.Pointer[time.Time]
		now.Store(&start)
		p := &refuseThenHold{started: make(chan struct{})}
		conn, client, _, id := markAgent(t, &now, func(o *Options) {
			o.Provider = func(*provider.ModelData, string, llm.Retry) (llm.Provider, error) { return p, nil }
		})
		if _, err := prompt(t, conn, id, "one"); err == nil {
			t.Fatal("the turn over quota answered")
		}
		if resp, err := promptCancelled(t, conn, id, p.started); err != nil || resp.StopReason != acp.StopReasonCancelled {
			t.Fatalf("the cancelled turn answered %+v, %v", resp, err)
		}
		if text, _ := slash(t, conn, client, id, "/model"); !strings.Contains(text, "**Fake** — quota exhausted") {
			t.Fatalf("/model after a cancelled turn, want the mark kept:\n%s", text)
		}
	})
	t.Run("older call", func(t *testing.T) {
		var now atomic.Pointer[time.Time]
		now.Store(&start)
		_, _, ag, _ := markAgent(t, &now, nil)
		now.Store(new(start.Add(time.Minute)))
		ag.markFailure("fake", creditsRefused().Err) // set at 07:01
		ag.clearMark("fake", start)                  // a call begun at 07:00 succeeded
		if m, ok := ag.marks["fake"]; !ok || m.state != StateQuotaExhausted {
			t.Fatalf("marks %+v, want the mark kept by a call that began before it", ag.marks)
		}
		ag.clearMark("fake", start.Add(2*time.Minute))
		if _, ok := ag.marks["fake"]; ok {
			t.Fatal("a call that began after the mark did not clear it")
		}
	})
}

// creditsRefused is a quota with no stated reset, as a spent balance is.
func creditsRefused() llmtest.Turn {
	return llmtest.Turn{Err: &llm.APIError{Status: 402, Err: fmt.Errorf("%w: top up", llm.ErrQuota), Limit: llm.LimitCredits}}
}

// 0085-MADR S35: the next successful turn of a marked provider clears its
// mark at once; so does a successful title.
func TestQuotaMarkClearedBySuccess_0085(t *testing.T) {
	start := time.Date(2026, 12, 8, 7, 0, 0, 0, time.UTC)
	t.Run("turn", func(t *testing.T) {
		var now atomic.Pointer[time.Time]
		now.Store(&start)
		conn, client, _, id := markAgent(t, &now, nil, creditsRefused(), llmtest.Text("fine"))
		if _, err := prompt(t, conn, id, "one"); err == nil {
			t.Fatal("the turn over quota answered")
		}
		if text, _ := slash(t, conn, client, id, "/model"); !strings.Contains(text, "**Fake** — quota exhausted") {
			t.Fatalf("/model after the refusal:\n%s", text)
		}
		if _, err := prompt(t, conn, id, "two"); err != nil {
			t.Fatal(err)
		}
		if text, _ := slash(t, conn, client, id, "/model"); !strings.Contains(text, "**Fake** — live") {
			t.Fatalf("/model after a successful turn, want the provider offered again:\n%s", text)
		}
	})
	t.Run("title", func(t *testing.T) {
		var now atomic.Pointer[time.Time]
		now.Store(&start)
		small := llmtest.NewScript(llmtest.Text("A title"))
		conn, client, ag, id := markAgent(t, &now, func(o *Options) {
			o.Models = func() ModelChoice {
				c := multiModels
				c.Providers = append(append([]ProviderChoice(nil), c.Providers...), ProviderChoice{ID: "small", Label: "Small", State: StateLive, Models: []string{"s1"}})
				return c
			}
			o.Title = TitleOptions{Provider: func(*provider.ModelData, string, llm.Retry) (llm.Provider, error) { return small, nil }, ProviderID: "small", Model: "s1"}
		}, llmtest.Text("ok"))
		ag.markFailure("small", creditsRefused().Err)
		if text, _ := slash(t, conn, client, id, "/providers"); !strings.Contains(text, "| Small (small) | quota exhausted") {
			t.Fatalf("/providers after the mark:\n%s", text)
		}
		if _, err := prompt(t, conn, id, "name this session"); err != nil {
			t.Fatal(err)
		}
		waitFor(t, func() bool {
			text, _ := slash(t, conn, client, id, "/providers")
			return strings.Contains(text, "| Small (small) | live")
		})
	})
}

// 0085-MADR S36: a quota mark with no reset time lapses one hour after it
// was set, on the agent's clock; an hour less a minute keeps it.
func TestQuotaMarkWithoutResetLapses_0085(t *testing.T) {
	start := time.Date(2026, 12, 8, 7, 0, 0, 0, time.UTC)
	var now atomic.Pointer[time.Time]
	now.Store(&start)
	conn, client, _, id := markAgent(t, &now, nil, creditsRefused())
	if _, err := prompt(t, conn, id, "one"); err == nil {
		t.Fatal("the turn over quota answered")
	}
	now.Store(new(start.Add(59 * time.Minute)))
	if text, _ := slash(t, conn, client, id, "/model"); !strings.Contains(text, "**Fake** — quota exhausted") {
		t.Fatalf("/model at 59 minutes, want the mark kept:\n%s", text)
	}
	now.Store(new(start.Add(60 * time.Minute)))
	if text, _ := slash(t, conn, client, id, "/model"); !strings.Contains(text, "**Fake** — live") {
		t.Fatalf("/model at 60 minutes, want the provider offered again:\n%s", text)
	}
}

// 0085-MADR S42: a nested insufficient_quota stream error, as the SDK now
// classifies it, fails the turn as a credits quota and marks its provider,
// with no reset time, so S36's bound applies.
func TestNestedQuotaMarksProvider_0085(t *testing.T) {
	start := time.Date(2026, 12, 8, 7, 0, 0, 0, time.UTC)
	var now atomic.Pointer[time.Time]
	now.Store(&start)
	nested := llmtest.Turn{Err: &llm.APIError{Status: 0, Provider: "fake", Code: "insufficient_quota", Limit: llm.LimitCredits,
		Err: fmt.Errorf("%w: llmprovider: quota exhausted: openai stream insufficient_quota", llm.ErrQuota)}}
	conn, client, _, id := markAgent(t, &now, nil, nested)
	if _, err := prompt(t, conn, id, "one"); err == nil {
		t.Fatal("the turn answered")
	}
	text, _ := slash(t, conn, client, id, "/model")
	if !strings.Contains(text, "**Fake** — quota exhausted") || strings.Contains(text, "resets") {
		t.Fatalf("/model after the nested quota error, want quota exhausted with no reset:\n%s", text)
	}
}
