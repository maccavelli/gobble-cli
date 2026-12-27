package config

import (
	"reflect"
	"slices"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"

	"github.com/maccavelli/gobble-cli/jsonx"
)

// minionResolve resolves a global file and a trusted project's file, with
// --set's overrides, as a session's settings are.
func minionResolve(t *testing.T, global, project string, sets ...string) (Resolved, []Diagnostic) {
	t.Helper()
	l := newLayout(t, global, project)
	var ov []Override
	for _, s := range sets {
		o, err := ParseOverride(s)
		if err != nil {
			t.Fatalf("[R307] ParseOverride(%q): %v", s, err)
		}
		ov = append(ov, o)
	}
	return Resolve(Options{ConfigDir: l.config, Cwd: l.project, Trusted: trustAll, Overrides: ov})
}

// minionValue is the value at path, or nil when Settings has no such key.
func minionValue(r Resolved, path string) any {
	v, _ := r.Settings.Value(path)
	return v
}

// hasDiag reports whether a diagnostic reads "<path>: <text>".
func hasDiag(ds []Diagnostic, path, text string) bool {
	return slices.ContainsFunc(ds, func(d Diagnostic) bool { return d.Path == path && d.Text == text })
}

// budgetRefusal is R305's text.
const budgetRefusal = "must be a number of US dollars, such as 5 or 5.50, at least 0"

func TestMinionSettings_0076(t *testing.T) {
	t.Run("new_keys", testMinionNewKeys)
	t.Run("max_depth_3_refused", func(t *testing.T) {
		r, ds := minionResolve(t, "subagents:\n  maxDepth: 3\n", "")
		if v := minionValue(r, "subagents.maxDepth"); v != int64(2) || !hasDiag(ds, "subagents.maxDepth", "must be at most 2") {
			t.Errorf("[R35] maxDepth: 3 gave %v with %v; want it refused, the default 2 kept", v, ds)
		}
	})
	t.Run("max_tool_calls_0_refused", func(t *testing.T) {
		r, ds := minionResolve(t, "subagents:\n  maxToolCalls: 0\n", "")
		if v := minionValue(r, "subagents.maxToolCalls"); v != int64(50) || !hasDiag(ds, "subagents.maxToolCalls", "must be at least 1") {
			t.Errorf("[R135] maxToolCalls: 0 gave %v with %v; want it refused, the default 50 kept", v, ds)
		}
	})
	t.Run("global_only_from_project_refused", func(t *testing.T) {
		testGlobalOnly(t, "R35", map[string]string{"maxConcurrent": "9", "maxDepth": "1"})
	})
	t.Run("global_only_keys", func(t *testing.T) {
		testGlobalOnly(t, "R262", map[string]string{"maxToolCalls": "99", "tasks.max": "99", "tasks.perMinion": "99", "worktree.root": "/elsewhere"})
	})
	t.Run("budget_schema", testBudgetSchema)
	t.Run("budget_grammar", testBudgetGrammar)
	t.Run("list_shape", testListShape)
	t.Run("list_set_flow", testListSetFlow)
	t.Run("list_config_set_refused", func(t *testing.T) {
		for _, p := range []string{"subagents.models", "subagents.worktree.include", "subagents.resources"} {
			err := Check(p, "[openai/*]", LayerGlobal)
			if err == nil || !strings.Contains(err.Error(), "is a list: write it in settings.yaml, or give a run's with --set PATH='[openai/*]'") {
				t.Errorf("[R307] gobble config set %s: %v; want the list refusal", p, err)
			}
		}
	})
	t.Run("list_get_yaml", testListGetYAML)
	t.Run("models_narrowed_not_widened", testModelsNarrowed)
	t.Run("models_slash_ids", testModelsSlashIDs)
	t.Run("model_shape", testModelShape)
	t.Run("pattern_shape", testPatternShape)
	t.Run("list_get_origin", testListGetOrigin)
	t.Run("schema_matches_loader", testSchemaMatchesLoader)
	t.Run("model_space_runes", func(t *testing.T) {
		// R320: the form refuses a rune exactly when unicode.IsSpace does,
		// and the schema's pattern is the same text.
		for r := rune(0); r <= unicode.MaxRune; r++ {
			if r == '/' || !utf8.ValidRune(r) {
				continue
			}
			s := "a" + string(r) + "b"
			if refused := !minionModelText.MatchString(s); refused != unicode.IsSpace(r) {
				t.Errorf("[R320] model %q (U+%04X): refused %v, unicode.IsSpace %v", s, r, refused, unicode.IsSpace(r))
			}
		}
	})
	t.Run("worktree_root_relative_refused", func(t *testing.T) {
		r, ds := minionResolve(t, "subagents:\n  worktree:\n    root: wt\n", "")
		if v := minionValue(r, "subagents.worktree.root"); v != "" || !hasDiag(ds, "subagents.worktree.root", "must be an absolute path, or start with ~") {
			t.Errorf("[R310] worktree.root: wt gave %q with %v; want it refused", v, ds)
		}
		r, ds = minionResolve(t, "subagents:\n  worktree:\n    root: ~/wt\n", "")
		if v := minionValue(r, "subagents.worktree.root"); v != "~/wt" || len(ds) != 0 {
			t.Errorf("[R310] worktree.root: ~/wt gave %q with %v; want it taken", v, ds)
		}
	})
}

// Each key's default, as the MADR's R35 and R230 give it; budget's scope;
// isolation's values.
func testMinionNewKeys(t *testing.T) {
	r, ds := minionResolve(t, "", "")
	want := map[string]any{
		// enabled is false from 0089 P6 (0089-MADR K5).
		"subagents.enabled": false, "subagents.model": "", "subagents.models": []string{},
		"subagents.maxConcurrent": int64(4), "subagents.maxDepth": int64(2), "subagents.maxToolCalls": int64(50),
		"subagents.budget": "0", "subagents.isolation": "auto", "subagents.worktree.root": "",
		"subagents.worktree.include": []string{}, "subagents.worktree.keepDays": int64(7),
		"subagents.lockWaitMs": int64(120000), "subagents.resources": []string{},
		"subagents.tasks.max": int64(40), "subagents.tasks.perMinion": int64(5),
	}
	for path, w := range want {
		row := "R230"
		if path == pathBudget {
			row = "R304" // budget's default is R304's
		}
		if v := minionValue(r, path); !reflect.DeepEqual(v, w) {
			t.Errorf("[%s] %s defaults to %#v, want %#v", row, path, v, w)
		}
	}
	if len(ds) != 0 {
		t.Errorf("[R230] no file gave %v", ds)
	}
	def := minionValue(r, pathBudget)
	r, ds = minionResolve(t, "", "subagents:\n  budget: 5\n")
	if v := minionValue(r, "subagents.budget"); v != def || !hasDiag(ds, "subagents.budget", textGlobalOnly) {
		t.Errorf("[R230] a project's budget gave %v with %v; want it refused, as a global-only key", v, ds)
	}
	r, ds = minionResolve(t, "subagents:\n  isolation: nested\n", "")
	if v := minionValue(r, "subagents.isolation"); v != "auto" || !hasDiag(ds, "subagents.isolation", "must be one of auto, worktree, shared") {
		t.Errorf("[R230] isolation: nested gave %v with %v; want it refused", v, ds)
	}
}

// testGlobalOnly sets each key from a trusted project and wants each
// refused, its default kept, one finding per key.
func testGlobalOnly(t *testing.T, row string, keys map[string]string) {
	t.Helper()
	defaults, _ := minionResolve(t, "", "")
	for key, value := range keys {
		path := "subagents." + key
		parent, leaf, nested := strings.Cut(key, ".")
		text := "subagents:\n  " + key + ": " + value + "\n"
		if nested {
			text = "subagents:\n  " + parent + ":\n    " + leaf + ": " + value + "\n"
		}
		r, ds := minionResolve(t, "", text)
		if v, d := minionValue(r, path), minionValue(defaults, path); v == nil || !reflect.DeepEqual(v, d) || !hasDiag(ds, path, textGlobalOnly) {
			t.Errorf("[%s] %s from a project gave %#v with %v; want it refused, the default %#v kept", row, path, v, ds, d)
		}
	}
}

// The schema takes a number or a string for budget, its default 0.
func testBudgetSchema(t *testing.T) {
	b, err := Schema()
	if err != nil {
		t.Fatalf("[R304] Schema: %v", err)
	}
	var doc struct {
		Properties map[string]struct {
			Properties map[string]map[string]any `json:"properties"`
		} `json:"properties"`
	}
	if err := jsonx.Unmarshal(b, &doc); err != nil {
		t.Fatalf("[R304] the schema is not JSON: %v", err)
	}
	p := doc.Properties["subagents"].Properties["budget"]
	if p == nil || !reflect.DeepEqual(p["type"], []any{"number", "string"}) || p["default"] != float64(0) {
		t.Errorf("[R304] the schema's subagents.budget is %v; want type [number string] and default 0", p)
	}
}

// R305: digits with an optional fraction, from a file, --set and config set.
func testBudgetGrammar(t *testing.T) {
	for _, c := range []struct{ yaml, want string }{{`"5"`, "5"}, {"5.50", "5.50"}, {`"5.50"`, "5.50"}, {"0", "0"}} {
		r, ds := minionResolve(t, "subagents:\n  budget: "+c.yaml+"\n", "")
		if v := minionValue(r, "subagents.budget"); v != c.want || len(ds) != 0 {
			t.Errorf("[R305] budget: %s gave %v with %v; want %q", c.yaml, v, ds, c.want)
		}
	}
	defaults, _ := minionResolve(t, "", "")
	def := minionValue(defaults, pathBudget)
	for _, bad := range []string{"1e3", ".nan", ".inf", `"$5"`, `""`, "-1", `"-1"`} {
		r, ds := minionResolve(t, "subagents:\n  budget: "+bad+"\n", "")
		if v := minionValue(r, "subagents.budget"); v != def || !hasDiag(ds, "subagents.budget", budgetRefusal) {
			t.Errorf("[R305] budget: %s gave %v with %v; want it refused, the default kept", bad, v, ds)
		}
	}
	for _, bad := range []string{"-1", "1e3", "$5", ""} {
		if _, err := ParseOverride("subagents.budget=" + bad); err == nil || !strings.Contains(err.Error(), budgetRefusal) {
			t.Errorf("[R305] --set subagents.budget=%s: %v; want the refusal", bad, err)
		}
		if err := Check("subagents.budget", bad, LayerGlobal); err == nil || !strings.Contains(err.Error(), budgetRefusal) {
			t.Errorf("[R305] gobble config set subagents.budget %q: %v; want the refusal", bad, err)
		}
	}
	if _, err := ParseOverride("subagents.budget=5.50"); err != nil {
		t.Errorf("[R305] --set subagents.budget=5.50: %v", err)
	}
}

// R306: a list key takes a sequence of non-empty strings; else the layer
// below applies.
func testListShape(t *testing.T) {
	for _, c := range []struct{ yaml, text string }{
		{"db", "want a list of strings, have a string"},
		{"{a: b}", "want a list of strings, have a mapping"},
		{"[1]", "item 1: want a non-empty string, have an integer"},
		{`[db, ""]`, "item 2: want a non-empty string, have an empty string"},
		{"[[db]]", "item 1: want a non-empty string, have a sequence"},
	} {
		r, ds := minionResolve(t, "subagents:\n  resources: [cache]\n", "subagents:\n  resources: "+c.yaml+"\n")
		if v := minionValue(r, "subagents.resources"); !reflect.DeepEqual(v, []string{"cache"}) || !hasDiag(ds, "subagents.resources", c.text) {
			t.Errorf("[R306] a project's resources: %s gave %#v with %v; want %q, the global [cache] kept", c.yaml, v, ds, c.text)
		}
	}
}

// R307: --set takes a flow list; an empty value is refused.
func testListSetFlow(t *testing.T) {
	r, ds := minionResolve(t, "subagents:\n  resources: [cache]\n", "", "subagents.resources=[db, queue]")
	if v := minionValue(r, "subagents.resources"); !reflect.DeepEqual(v, []string{"db", "queue"}) || len(ds) != 0 {
		t.Errorf("[R307] --set subagents.resources=[db, queue] gave %#v with %v; want [db queue], replacing the file's", v, ds)
	}
	if _, err := ParseOverride("subagents.resources="); err == nil || !strings.Contains(err.Error(), "want a list of strings, have an empty value") {
		t.Errorf("[R307] --set subagents.resources= : %v; want the empty value refused", err)
	}
	if _, err := ParseOverride("subagents.resources=db"); err == nil || !strings.Contains(err.Error(), "want a list of strings, have a string") {
		t.Errorf("[R306] --set subagents.resources=db: %v; want a scalar refused, as a file's is", err)
	}
}

// R307: config get prints a list as a YAML sequence.
func testListGetYAML(t *testing.T) {
	r, _ := minionResolve(t, "subagents:\n  resources: [db, cache]\n", "")
	if got := string(Render(r, "subagents.resources", false)); got != "- db\n- cache\n" {
		t.Errorf("[R307] get subagents.resources = %q, want a block sequence", got)
	}
	if got := string(Render(r, "subagents.models", false)); got != "[]\n" {
		t.Errorf("[R307] get subagents.models = %q, want []", got)
	}
	if got := string(Render(r, "subagents.worktree", false)); !strings.Contains(got, "include: []\n") {
		t.Errorf("[R307] get subagents.worktree = %q, want include: []", got)
	}
}

// R308: a project's models narrow the owner's list, never widen it.
func testModelsNarrowed(t *testing.T) {
	global := "subagents:\n  models: [openai/*, claude/*]\n"
	r, ds := minionResolve(t, global, "subagents:\n  models: [claude/*, gemini/*]\n")
	if v := minionValue(r, "subagents.models"); !reflect.DeepEqual(v, []string{"openai/*", "claude/*"}) || len(ds) != 0 {
		t.Errorf("[R308] a project's models changed the owner's list to %#v (%v); want [openai/* claude/*]", v, ds)
	}
	r, _ = minionResolve(t, global, "subagents:\n  models: []\n")
	if v := minionValue(r, "subagents.models"); !reflect.DeepEqual(v, []string{"openai/*", "claude/*"}) {
		t.Errorf("[R308] a project's [] changed the owner's list to %#v; want it kept", v)
	}
	r, _ = minionResolve(t, global, "", "subagents.models=[grok/*]")
	if v := minionValue(r, "subagents.models"); !reflect.DeepEqual(v, []string{"grok/*"}) {
		t.Errorf("[R308] --set subagents.models gave %#v; want it to replace the owner's list", v)
	}
	testModelAllowed(t, global)
}

// R309, amended: model is empty, a class, a bare id or provider/id; R317:
// never with whitespace.
func testModelShape(t *testing.T) {
	const text = "must be empty, a class (cheap, standard or strong), a model id, or provider/id"
	for _, value := range []string{`"  "`, `"a b"`, `"openai/gpt 5"`, `"gpt-5.5\t"`} {
		r, ds := minionResolve(t, "subagents:\n  model: "+value+"\n", "")
		if v := minionValue(r, "subagents.model"); v != "" || !hasDiag(ds, "subagents.model", text) {
			t.Errorf("[R317] model: %s gave %q with %v; want it refused", value, v, ds)
		}
	}
	for _, value := range []string{`"a b"`, `"openai/gpt　x"`} {
		r, ds := minionResolve(t, "subagents:\n  model: "+value+"\n", "")
		if v := minionValue(r, "subagents.model"); v != "" || !hasDiag(ds, "subagents.model", text) {
			t.Errorf("[R320] model: %s gave %q with %v; want it refused, a Unicode space", value, v, ds)
		}
	}
	for _, c := range []struct {
		value string
		ok    bool
	}{{"gpt-5.5", true}, {"openai/", false}, {"/x", false}, {"cheap", true}, {"standard", true}, {"strong", true}, {"myprov/x", true}, {`""`, true}} {
		r, ds := minionResolve(t, "subagents:\n  model: "+c.value+"\n", "")
		v := minionValue(r, "subagents.model")
		refused := hasDiag(ds, "subagents.model", text)
		taken := len(ds) == 0 && v == strings.Trim(c.value, `"`)
		if c.ok != taken || (!c.ok && (!refused || v != "")) {
			t.Errorf("[R309] model: %s gave %q with %v; want taken %v", c.value, v, ds, c.ok)
		}
	}
}

// R309: patterns and globs are path.Match patterns.
func testPatternShape(t *testing.T) {
	for _, key := range []string{"models", "worktree.include"} {
		parent, leaf, nested := strings.Cut(key, ".")
		text := "subagents:\n  " + key + ": [ok/*, \"[\"]\n"
		if nested {
			text = "subagents:\n  " + parent + ":\n    " + leaf + ": [ok/*, \"[\"]\n"
		}
		r, ds := minionResolve(t, text, "")
		if v := minionValue(r, "subagents."+key); !reflect.DeepEqual(v, []string{}) || !hasDiag(ds, "subagents."+key, "item 2: [ is not a valid pattern") {
			t.Errorf("[R309] %s: [ok/*, \"[\"] gave %#v with %v; want it refused", key, v, ds)
		}
	}
	// resources are names, not patterns: R309 checks only the two above.
	r, ds := minionResolve(t, "subagents:\n  resources: [db, \"[\"]\n", "")
	if v := minionValue(r, "subagents.resources"); !reflect.DeepEqual(v, []string{"db", "["}) || len(ds) != 0 {
		t.Errorf("[R309] resources: [db, \"[\"] gave %#v with %v; want it taken, a name and no pattern", v, ds)
	}
}

// R316: a trailing /* matches the rest of the id, slashes included.
func testModelsSlashIDs(t *testing.T) {
	for _, c := range []struct {
		pattern, ref string
		want         bool
	}{
		{"kilo/*", "kilo/huggingface/foo", true},
		{"kilo/*", "kilo/x", true},
		{"kilo/*", "openai/x", false},
		{"kilo/openai/*", "kilo/openai/gpt-6-nova", true},
		{"kilo/openai/*", "kilo/meta/x", false},
		{"*/*", "kilo/huggingface/foo", true},
		{"openai/gpt-5.5-*", "openai/gpt-5.5-mini", true},
		{"openai/gpt-5.5-*", "openai/gpt-5.5-mini/x", false},
		{"kilo/*", "kilo", false},
		{"kilo/*", "kilo/", false},
		{"kilo/openai/*", "kilo/openai", false},
	} {
		// The pattern in both lists, so R308's intersection does not decide.
		s := SubagentsSettings{Models: []string{c.pattern}, ProjectModels: []string{c.pattern}}
		if got := s.ModelAllowed(c.ref); got != c.want {
			t.Errorf("[R316] %s against %s: %v, want %v", c.pattern, c.ref, got, c.want)
		}
	}
}

// R315: a list's origin is on each item, as the rules' are.
func testListGetOrigin(t *testing.T) {
	r, _ := minionResolve(t, "subagents:\n  resources: [db, cache]\n", "")
	got := string(Render(r, "subagents", true))
	lines := strings.Split(got, "\n")
	for i, l := range lines {
		trimmed := strings.TrimSpace(l)
		switch {
		case trimmed == "- db" || trimmed == "- cache":
			t.Errorf("[R315] line %d %q has no origin:\n%s", i+1, l, got)
		case strings.HasPrefix(trimmed, "- db #") || strings.HasPrefix(trimmed, "- cache #"):
			if !strings.Contains(l, "settings.yaml:2 (global)") {
				t.Errorf("[R315] line %d %q does not name the global file:\n%s", i+1, l, got)
			}
		case strings.HasPrefix(trimmed, "tasks:") && strings.Contains(l, "#"):
			t.Errorf("[R315] line %d %q carries the list's origin:\n%s", i+1, l, got)
		}
	}
	if !strings.Contains(got, "models: [] # default") {
		t.Errorf("[R315] an empty list's origin is not on its []:\n%s", got)
	}
	if one := string(Render(r, "subagents.resources", true)); !strings.HasPrefix(one, "- db # from ") {
		t.Errorf("[R315] get subagents.resources --origin = %q, want each item's origin", one)
	}
}

// R317: the schema holds the loader's rules for model, list items and
// budget's string.
func testSchemaMatchesLoader(t *testing.T) {
	b, err := Schema()
	if err != nil {
		t.Fatalf("[R317] Schema: %v", err)
	}
	var doc struct {
		Properties map[string]struct {
			Properties map[string]struct {
				Pattern string `json:"pattern"`
				Items   *struct {
					MinLength *int `json:"minLength"`
				} `json:"items"`
				Properties map[string]struct {
					Items *struct {
						MinLength *int `json:"minLength"`
					} `json:"items"`
				} `json:"properties"`
			} `json:"properties"`
		} `json:"properties"`
	}
	if err := jsonx.Unmarshal(b, &doc); err != nil {
		t.Fatalf("[R317] the schema is not JSON: %v", err)
	}
	p := doc.Properties["subagents"].Properties
	if got := p["model"].Pattern; got != minionModelText.String() {
		t.Errorf("[R317] subagents.model's pattern is %q", got)
	}
	if got := p["budget"].Pattern; got != budgetText.String() {
		t.Errorf("[R317] subagents.budget's pattern is %q, want R305's", got)
	}
	for _, key := range []string{"models", "resources"} {
		if it := p[key].Items; it == nil || it.MinLength == nil || *it.MinLength != 1 {
			t.Errorf("[R317] subagents.%s's items have no minLength 1", key)
		}
	}
	if it := p["worktree"].Properties["include"].Items; it == nil || it.MinLength == nil || *it.MinLength != 1 {
		t.Errorf("[R317] subagents.worktree.include's items have no minLength 1")
	}
}
