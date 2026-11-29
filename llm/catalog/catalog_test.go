package catalog

import (
	"math"
	"slices"
	"testing"

	"github.com/maccavelli/gobble-cli/llm"
)

// ModelLevels follows Pi's rule, and a model of unknown reasoning keeps the
// levels gobble offered before the catalog; Levels puts default before them
// for every model (0074-MADR R25, R27).
func TestLevels(t *testing.T) {
	for _, c := range []struct {
		name string
		m    llm.Model
		want []string
	}{
		{"unknown", llm.Model{}, []string{"off", "minimal", "low", "medium", "high", "xhigh"}},
		{"no reasoning", llm.Model{ReasoningKnown: true}, []string{"off"}},
		{"no efforts", llm.Model{ReasoningKnown: true, Reasoning: true}, []string{"off", "minimal", "low", "medium", "high"}},
		{"none listed", llm.Model{ReasoningKnown: true, Reasoning: true, Efforts: []string{"none", "low", "high"}},
			[]string{"off", "low", "high"}},
		{"none not listed", llm.Model{ReasoningKnown: true, Reasoning: true, Efforts: []string{"low", "medium", "high", "xhigh", "max"}},
			[]string{"low", "medium", "high", "xhigh", "max"}},
		{"no level Pi names", llm.Model{ReasoningKnown: true, Reasoning: true, Efforts: []string{"default"}},
			[]string{"off", "minimal", "low", "medium", "high"}},
		{"a level map", llm.Model{ReasoningKnown: true, Reasoning: true, Efforts: []string{"none", "low", "high"},
			LevelMap: map[string]bool{"max": true, "low": false}}, []string{"off", "high", "max"}},
		{"a level map without reasoning", llm.Model{ReasoningKnown: true, LevelMap: map[string]bool{"high": true}}, []string{"off"}},
	} {
		if got := ModelLevels(c.m); !slices.Equal(got, c.want) {
			t.Errorf("%s: ModelLevels = %q, want %q", c.name, got, c.want)
		}
		if got, want := Levels(c.m), append([]string{"default"}, c.want...); !slices.Equal(got, want) {
			t.Errorf("%s: Levels = %q, want %q", c.name, got, want)
		}
	}
}

// Clamp keeps an offered level, goes up first, then down, and maps a level
// Pi does not name to the first offered.
func TestClamp(t *testing.T) {
	levels := []string{"low", "medium", "high"}
	for _, c := range []struct{ level, want string }{
		{"medium", "medium"}, {"off", "low"}, {"minimal", "low"}, {"xhigh", "high"}, {"max", "high"}, {"turbo", "low"},
	} {
		if got := Clamp(levels, c.level); got != c.want {
			t.Errorf("Clamp(%q) = %q, want %q", c.level, got, c.want)
		}
	}
	if got := Clamp([]string{"low", "high"}, "medium"); got != "high" {
		t.Errorf("Clamp over a gap = %q, want high: up before down", got)
	}
	if got := Clamp(nil, "high"); got != "default" {
		t.Errorf("Clamp(nil) = %q, want default", got)
	}
}

// default is a level every model offers, first: a session at it stays at
// it on any model, a level gobble does not name clamps to it, off still
// clamps upward past it, and a model suffix may name it (0074-MADR R25).
func TestDefaultLevel_0074(t *testing.T) {
	for _, m := range []llm.Model{{}, {ReasoningKnown: true},
		{ReasoningKnown: true, Reasoning: true, Efforts: []string{"low", "high"}}} {
		levels := Levels(m)
		if levels[0] != "default" || slices.Contains(ModelLevels(m), "default") {
			t.Errorf("%+v: Levels %q, ModelLevels %q; want default first in Levels only", m, levels, ModelLevels(m))
		}
		if got := Clamp(levels, "default"); got != "default" {
			t.Errorf("%+v: Clamp(default) = %q", m, got)
		}
		if got := Clamp(levels, "turbo"); got != "default" {
			t.Errorf("%+v: Clamp(turbo) = %q, want default", m, got)
		}
	}
	if got := Clamp(Levels(llm.Model{ReasoningKnown: true, Reasoning: true, Efforts: []string{"low", "high"}}), "off"); got != "low" {
		t.Errorf("Clamp(off) with no off = %q, want low, up first", got)
	}
	if !isLevel("default") {
		t.Error(`isLevel("default") = false, want a model suffix to name it`)
	}
}

// Price charges each category at its rate per million tokens, takes a tier
// once the input with its cache reads and writes passes it, and is zero for
// a model with no price.
func TestPrice(t *testing.T) {
	m := llm.Model{Priced: true, Cost: llm.ModelCost{Input: 3, Output: 15, CacheRead: 0.3, CacheWrite: 3.75,
		Tiers: []llm.CostTier{{Above: 200000, Input: 6, Output: 22.5, CacheRead: 0.6, CacheWrite: 7.5}}}}
	near := func(a, b float64) bool { return math.Abs(a-b) < 1e-9 }
	got := Price(m, 1000, 500, 2000, 400)
	want := Charge{Input: 0.003, Output: 0.0075, CacheRead: 0.0006, CacheWrite: 0.0015, Total: 0.0126}
	if !near(got.Input, want.Input) || !near(got.Output, want.Output) || !near(got.CacheRead, want.CacheRead) ||
		!near(got.CacheWrite, want.CacheWrite) || !near(got.Total, want.Total) {
		t.Errorf("base: Price = %+v, want %+v", got, want)
	}
	if got := Price(m, 150000, 1000, 50000, 1); !near(got.Input, 0.9) || !near(got.Output, 0.0225) {
		t.Errorf("past the tier: Price = %+v, want input 0.9 and output 0.0225", got)
	}
	if got := Price(m, 150000, 1000, 50000, 0); !near(got.Input, 0.45) {
		t.Errorf("at the tier: Price = %+v, want input 0.45", got)
	}
	if got := Price(llm.Model{Cost: m.Cost}, 1000, 500, 0, 0); got != (Charge{}) {
		t.Errorf("unpriced: Price = %+v, want zero", got)
	}
}
