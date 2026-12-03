package subagent

import (
	"path"
	"slices"
	"strings"
	"testing"
)

// usableFixture is the models a run can build: a parent on claude, a
// model on two providers, and one that cannot call tools.
func usableFixture() []Choice {
	return []Choice{
		{Ref: Ref{"claude", "claude-sonnet-4-5"}, Levels: []string{"default", "low", "high"}, Tools: true, Parent: true},
		{Ref: Ref{"claude", "claude-haiku-4-5"}, Levels: []string{"default", "low"}, Tools: true},
		{Ref: Ref{"openai", "gpt-5.5"}, Levels: []string{"default", "minimal", "low", "medium", "high"}, Tools: true},
		{Ref: Ref{"openai", "gpt-5.5-mini"}, Levels: []string{"default", "low"}, Tools: true},
		{Ref: Ref{"openai", "text-embed"}, Levels: []string{"default"}},
		{Ref: Ref{"openrouter", "gpt-5.5"}, Levels: []string{"default"}, Tools: true},
		{Ref: Ref{"kilo", "openai/gpt-6-nova"}, Levels: []string{"default"}, Tools: true},
		{Ref: Ref{"kilo", "meta-llama/llama-5"}, Levels: []string{"default"}, Tools: true},
		{Ref: Ref{"kilo", "huggingface/foo"}, Levels: []string{"default"}, Tools: true},
		{Ref: Ref{"kilo", "myprov/x"}, Levels: []string{"default"}, Tools: true},
	}
}

// defaultsFixture's States lists every configured provider, usable or not,
// as the caller fills it (R303).
func defaultsFixture() Defaults {
	return Defaults{
		Parent:         Ref{"claude", "claude-sonnet-4-5"},
		ParentThinking: "high",
		States: map[string]string{
			"claude": "live", "openai": "live", "openrouter": "live", "kilo": "live", "gemini": "no credential",
		},
	}
}

func explore(t *testing.T) Spec {
	t.Helper()
	s, ok := (&Registry{}).lookup("explore")
	if !ok {
		t.Fatal("no explore")
	}
	return s
}

// resolveOK is Resolve's result, failing the test, tagged row, on an error.
func resolveOK(t *testing.T, row string, req Request, spec Spec, d Defaults) Resolved {
	t.Helper()
	r, err := Resolve(req, spec, d, usableFixture())
	if err != nil {
		t.Fatalf("[%s] Resolve(%+v): %v", row, req, err)
	}
	return r
}

// refused checks that Resolve refuses with want, tagged row.
func refused(t *testing.T, row string, req Request, spec Spec, d Defaults, want string) {
	t.Helper()
	r, err := Resolve(req, spec, d, usableFixture())
	if err == nil || err.Error() != want {
		t.Errorf("[%s] Resolve(model %q) = %+v, %v; want the refusal %q", row, req.Model, r, err, want)
	}
}

func TestResolve_0076(t *testing.T) {
	d := defaultsFixture()
	t.Run("call_exact", func(t *testing.T) {
		r := resolveOK(t, "R2", Request{Model: "openai/gpt-5.5"}, Spec{}, d)
		if r.Ref != (Ref{"openai", "gpt-5.5"}) || r.Source != "call" {
			t.Errorf("[R2] got %+v, want openai/gpt-5.5 from the call", r)
		}
	})
	t.Run("bare_one", func(t *testing.T) {
		bare := d
		bare.Setting = "claude-haiku-4-5"
		r := resolveOK(t, "R4", Request{}, Spec{}, bare)
		if r.Ref != (Ref{"claude", "claude-haiku-4-5"}) || r.Source != "setting" {
			t.Errorf("[R4] got %+v, want claude/claude-haiku-4-5", r)
		}
	})
	slashNames(t, d)
	t.Run("bare_many", func(t *testing.T) {
		onOpenAI := d
		onOpenAI.Parent = Ref{"openai", "gpt-5.5"}
		refused(t, "R5", Request{Model: "gpt-5.5"}, Spec{}, onOpenAI,
			"Model gpt-5.5 is on several providers: openai/gpt-5.5, openrouter/gpt-5.5. Name one.")
	})
	t.Run("unknown", func(t *testing.T) {
		refused(t, "R6", Request{Model: "gpt-5"}, Spec{}, d,
			"Unknown model gpt-5. Close matches: openai/gpt-5.5, openai/gpt-5.5-mini, openrouter/gpt-5.5. Search with minion_models.")
		refused(t, "R6", Request{Model: "openai/gpt-9"}, Spec{}, d,
			"Unknown model openai/gpt-9. Search with minion_models.")
		refused(t, "R6", Request{Model: "Claude-Haiku"}, Spec{}, d,
			"Unknown model Claude-Haiku. Close matches: claude/claude-haiku-4-5. Search with minion_models.")
		refused(t, "R301", Request{Model: "embed"}, Spec{}, d,
			"Unknown model embed. Search with minion_models.")
	})
	t.Run("unusable", func(t *testing.T) {
		refused(t, "R7", Request{Model: "gemini/gemini-3-pro"}, Spec{}, d,
			"Provider gemini is not usable (no credential). Usable providers: claude, kilo, openai, openrouter.")
		refused(t, "R7", Request{Model: "together/llama-5"}, Spec{}, d,
			"Provider together is not usable (not configured). Usable providers: claude, kilo, openai, openrouter.")
	})
	t.Run("not_allowed", func(t *testing.T) {
		bounded := d
		bounded.Allowed = []string{"claude/*"}
		refused(t, "R8", Request{Model: "openai/gpt-5.5"}, Spec{}, bounded,
			"Model openai/gpt-5.5 is not allowed by subagents.models (claude/*).")
		bounded.Setting = "openai/gpt-5.5"
		if r := resolveOK(t, "R8", Request{}, Spec{Model: "openai/gpt-5.5-mini"}, bounded); r.Source != "parent" {
			t.Errorf("[R8] a definition and a setting outside claude/*: %+v, want both passed over for the parent's", r)
		}
		bounded.Allowed = []string{"openai/gpt-5.5-*"}
		refused(t, "R8", Request{}, Spec{}, bounded,
			"Model claude/claude-sonnet-4-5 is not allowed by subagents.models (openai/gpt-5.5-*).")
	})
	t.Run("not_allowed_slash_id", func(t *testing.T) {
		bounded := d
		bounded.Allowed = []string{"kilo/*"}
		if r := resolveOK(t, "R316", Request{Model: "kilo/huggingface/foo"}, Spec{}, bounded); r.Ref != (Ref{"kilo", "huggingface/foo"}) {
			t.Errorf("[R316] kilo/huggingface/foo under kilo/* = %+v, want it allowed", r)
		}
		bounded.Allowed = []string{"kilo/openai/*"}
		resolveOK(t, "R316", Request{Model: "kilo/openai/gpt-6-nova"}, Spec{}, bounded)
		refused(t, "R316", Request{Model: "kilo/meta-llama/llama-5"}, Spec{}, bounded,
			"Model kilo/meta-llama/llama-5 is not allowed by subagents.models (kilo/openai/*).")
	})
	t.Run("project_allowlist", func(t *testing.T) {
		// The owner's list and a trusted project's: a model must match both
		// (R308, R343).
		both := d
		both.Allowed = []string{"claude/*", "openai/*"}
		both.ProjectAllowed = []string{"openai/*", "kilo/*"}
		if r := resolveOK(t, "R343", Request{Model: "openai/gpt-5.5"}, Spec{}, both); r.Ref != (Ref{"openai", "gpt-5.5"}) {
			t.Errorf("[R343] openai/gpt-5.5 under both lists = %+v, want it allowed", r)
		}
		refused(t, "R343", Request{Model: "claude/claude-haiku-4-5"}, Spec{}, both,
			"Model claude/claude-haiku-4-5 is not allowed by the project's subagents.models (openai/*, kilo/*).")
		refused(t, "R343", Request{Model: "kilo/meta-llama/llama-5"}, Spec{}, both,
			"Model kilo/meta-llama/llama-5 is not allowed by subagents.models (claude/*, openai/*).")
	})
	t.Run("no_tools_model", func(t *testing.T) {
		refused(t, "R9", Request{Model: "openai/text-embed"}, Spec{}, d,
			"openai/text-embed cannot call tools, so it cannot run a minion.")
	})
	t.Run("thinking_clamped", func(t *testing.T) {
		r := resolveOK(t, "R10", Request{Thinking: "medium"}, Spec{}, d)
		if r.Thinking != "high" {
			t.Errorf("[R10] medium on [default low high] = %q, want high", r.Thinking)
		}
	})
	t.Run("precedence_call", func(t *testing.T) {
		withSetting := d
		withSetting.Setting = "openai/gpt-5.5-mini"
		r := resolveOK(t, "R11", Request{Model: "openai/gpt-5.5", Thinking: "low"}, Spec{Model: "claude-haiku-4-5", Thinking: "minimal"}, withSetting)
		if r.Ref != (Ref{"openai", "gpt-5.5"}) || r.Source != "call" || r.Thinking != "low" {
			t.Errorf("[R11] got %+v, want openai/gpt-5.5 at low from the call", r)
		}
	})
	t.Run("precedence_definition", func(t *testing.T) {
		withSetting := d
		withSetting.Setting = "openai/gpt-5.5-mini"
		r := resolveOK(t, "R11", Request{}, Spec{Model: "openai/gpt-5.5", Thinking: "minimal"}, withSetting)
		if r.Ref != (Ref{"openai", "gpt-5.5"}) || r.Source != "definition" || r.Thinking != "minimal" {
			t.Errorf("[R11] got %+v, want openai/gpt-5.5 at minimal from the definition", r)
		}
	})
	t.Run("precedence_setting", func(t *testing.T) {
		withSetting := d
		withSetting.Setting = "openai/gpt-5.5-mini"
		r := resolveOK(t, "R294", Request{}, Spec{Model: "nowhere/model"}, withSetting)
		if r.Ref != (Ref{"openai", "gpt-5.5-mini"}) || r.Source != "setting" {
			t.Errorf("[R294] a definition that cannot be used: %+v, want the setting's openai/gpt-5.5-mini", r)
		}
	})
	t.Run("precedence_parent", func(t *testing.T) {
		r := resolveOK(t, "R11", Request{}, Spec{}, d)
		if r.Ref != d.Parent || r.Source != "parent" || r.Thinking != "high" {
			t.Errorf("[R11] got %+v, want the parent's model at its level", r)
		}
	})
	t.Run("explore_small", func(t *testing.T) {
		small := d
		small.Small = "claude/claude-haiku-4-5"
		r := resolveOK(t, "R292", Request{}, explore(t), small)
		if r.Ref != (Ref{"claude", "claude-haiku-4-5"}) || r.Source != "definition" {
			t.Errorf("[R292] explore with smallModel set: %+v, want smallModel from the definition", r)
		}
		if g := resolveOK(t, "R292", Request{}, Spec{Name: "general"}, small); g.Source != "parent" {
			t.Errorf("[R292] general with smallModel set: %+v, want the parent's", g)
		}
	})
	t.Run("explore_small_unusable", func(t *testing.T) {
		small := d
		small.Small = "gemini/gemini-3-flash"
		r := resolveOK(t, "R292", Request{}, explore(t), small)
		if r.Ref != d.Parent || r.Source != "parent" {
			t.Errorf("[R292] explore with smallModel unusable: %+v, want the parent's", r)
		}
	})
}

// slashNames are R300's cases: a name with a slash after a known provider
// names that provider; after any other prefix it is a bare id.
func slashNames(t *testing.T, d Defaults) {
	t.Run("slash_known_unusable", func(t *testing.T) {
		var noOpenAI []Choice
		for _, c := range usableFixture() {
			if c.Ref.Provider != "openai" {
				noOpenAI = append(noOpenAI, c)
			}
		}
		signedOut := d
		signedOut.States = map[string]string{"openai": "no credential"}
		r, err := Resolve(Request{Model: "openai/gpt-6-nova"}, Spec{}, signedOut, noOpenAI)
		if err == nil && r.Ref.Provider != "openai" {
			t.Fatalf("[R300] openai/gpt-6-nova with openai signed out reached %+v, another provider's model", r)
		}
		want := "Provider openai is not usable (no credential). Usable providers: claude, kilo, openrouter."
		if err == nil || err.Error() != want {
			t.Errorf("[R7] openai/gpt-6-nova with openai signed out = %+v, %v; want the refusal %q", r, err, want)
		}
	})
	t.Run("slash_known_lacks", func(t *testing.T) {
		r, err := Resolve(Request{Model: "openai/gpt-6-nova"}, Spec{}, d, usableFixture())
		if err == nil && r.Ref.Provider != "openai" {
			t.Fatalf("[R300] openai/gpt-6-nova with openai lacking it reached %+v, another provider's model", r)
		}
		want := "Unknown model openai/gpt-6-nova. Close matches: kilo/openai/gpt-6-nova. Search with minion_models."
		if err == nil || err.Error() != want {
			t.Errorf("[R6] openai/gpt-6-nova with openai lacking it = %+v, %v; want the refusal %q", r, err, want)
		}
	})
	t.Run("slash_qualified", func(t *testing.T) {
		qualified := d
		qualified.Setting = "kilo/openai/gpt-6-nova"
		r := resolveOK(t, "R300", Request{}, Spec{}, qualified)
		if r.Ref != (Ref{"kilo", "openai/gpt-6-nova"}) {
			t.Errorf("[R300] kilo/openai/gpt-6-nova = %+v, want kilo's openai/gpt-6-nova", r)
		}
	})
	t.Run("slash_unknown_prefix", func(t *testing.T) {
		bare := d
		bare.Setting = "meta-llama/llama-5"
		r := resolveOK(t, "R300", Request{}, Spec{}, bare)
		if r.Ref != (Ref{"kilo", "meta-llama/llama-5"}) || r.Source != "setting" {
			t.Errorf("[R300] meta-llama/llama-5 = %+v, want kilo's, read as a bare id", r)
		}
	})
	slashProviders(t, d)
}

// slashProviders are the prefixes R300 counts as known: llm/catalog's ids,
// their aliases and other cases (R302), and every configured provider in
// Defaults.States (R303).
func slashProviders(t *testing.T, d Defaults) {
	t.Run("slash_catalog_provider", func(t *testing.T) {
		empty := d
		empty.States = nil
		r, err := Resolve(Request{Model: "huggingface/foo"}, Spec{}, empty, usableFixture())
		if err == nil && r.Ref.Provider != "huggingface" {
			t.Fatalf("[R300] huggingface/foo with huggingface not configured reached %+v, another provider's model", r)
		}
		want := "Provider huggingface is not usable (not configured). Usable providers: claude, kilo, openai, openrouter."
		if err == nil || err.Error() != want {
			t.Errorf("[R7] huggingface/foo = %+v, %v; want the refusal %q", r, err, want)
		}
	})
	t.Run("slash_alias", func(t *testing.T) {
		alias := d
		alias.Setting = "anthropic/claude-haiku-4-5"
		if r := resolveOK(t, "R302", Request{}, Spec{}, alias); r.Ref != (Ref{"claude", "claude-haiku-4-5"}) || r.Source != "setting" {
			t.Errorf("[R302] anthropic/claude-haiku-4-5 = %+v, want claude's from the setting", r)
		}
	})
	t.Run("slash_case", func(t *testing.T) {
		cased := d
		cased.Setting = "OpenAI/gpt-5.5"
		if r := resolveOK(t, "R302", Request{}, Spec{}, cased); r.Ref != (Ref{"openai", "gpt-5.5"}) || r.Source != "setting" {
			t.Errorf("[R302] OpenAI/gpt-5.5 = %+v, want openai's from the setting", r)
		}
	})
	t.Run("slash_custom_provider", func(t *testing.T) {
		custom := d
		custom.States = map[string]string{"gemini": "no credential", "myprov": "no credential"}
		r, err := Resolve(Request{Model: "myprov/x"}, Spec{}, custom, usableFixture())
		if err == nil && r.Ref.Provider != "myprov" {
			t.Fatalf("[R303] myprov/x with myprov not usable reached %+v, another provider's model", r)
		}
		want := "Provider myprov is not usable (no credential). Usable providers: claude, kilo, openai, openrouter."
		if err == nil || err.Error() != want {
			t.Errorf("[R7] myprov/x = %+v, %v; want the refusal %q", r, err, want)
		}
	})
	t.Run("slash_custom_provider_case", func(t *testing.T) {
		custom := d
		custom.States = map[string]string{"gemini": "no credential", "myprov": "no credential"}
		r, err := Resolve(Request{Model: "MyProv/x"}, Spec{}, custom, usableFixture())
		if err == nil && r.Ref.Provider != "myprov" {
			t.Fatalf("[R303] MyProv/x with myprov not usable reached %+v, another provider's model", r)
		}
		if err != nil && strings.HasPrefix(err.Error(), "Provider ") && !strings.HasPrefix(err.Error(), "Provider myprov is not usable (no credential).") {
			t.Fatalf("[R303] MyProv/x's refusal %q does not name myprov and its state", err)
		}
		want := "Provider myprov is not usable (no credential). Usable providers: claude, kilo, openai, openrouter."
		if err == nil || err.Error() != want {
			t.Errorf("[R7] MyProv/x = %+v, %v; want the refusal %q", r, err, want)
		}
	})
}

func FuzzResolve_0076(f *testing.F) {
	for _, seed := range []struct{ model, pattern string }{
		{"openai/gpt-5.5", ""}, {"gpt-5.5", "openai/*"}, {"claude-haiku-4-5", "claude/claude-haiku-*"},
		{"openai/gpt-5.5", "claude/*"}, {"openai/text-embed", ""}, {"/", "["}, {"gemini/x", "*/*"}, {"", ""},
	} {
		f.Add(seed.model, seed.pattern)
	}
	usable := usableFixture()
	f.Fuzz(func(t *testing.T, model, pattern string) {
		d := defaultsFixture()
		if pattern != "" {
			d.Allowed = []string{pattern}
		}
		r, err := Resolve(Request{Model: model}, Spec{Model: model}, d, usable)
		if err != nil {
			return
		}
		i := slices.IndexFunc(usable, func(c Choice) bool { return c.Ref == r.Ref })
		if i < 0 {
			t.Fatalf("[R6] model %q accepted %+v, which is not a usable choice", model, r)
		}
		if !usable[i].Tools {
			t.Fatalf("[R9] model %q accepted %+v, which cannot call tools", model, r)
		}
		if pattern != "" {
			if ok, err := path.Match(pattern, r.Ref.Provider+"/"+r.Ref.Model); err != nil || !ok {
				t.Fatalf("[R8] model %q under %q accepted %+v, which the pattern does not allow", model, pattern, r)
			}
		}
	})
}
