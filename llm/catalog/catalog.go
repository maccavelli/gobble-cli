package catalog

import (
	"slices"

	"github.com/maccavelli/gobble-cli/llm"
)

// levelOff is the level that asks for no reasoning.
const levelOff = "off"

// levelDefault is the level that sends no reasoning setting, so the
// service's default applies, whatever the model lists. Every model offers
// it, first (0074-MADR R25; its place first is the coordinator's call).
const levelDefault = "default"

// levelOrder is Pi's order of thinking levels.
var levelOrder = []string{levelOff, "minimal", "low", "medium", "high", "xhigh", "max"}

// allLevels are every level gobble names, in the order Clamp walks:
// default, then Pi's.
var allLevels = append([]string{levelDefault}, levelOrder...)

// unknownLevels are what a model offers when nothing is known of its
// reasoning: the levels gobble offered before the catalog.
var unknownLevels = levelOrder[:6]

// Levels are the thinking levels a session on m can choose: default, then
// m's own (ModelLevels) (0074-MADR R25, R27).
func Levels(m llm.Model) []string {
	return append([]string{levelDefault}, ModelLevels(m)...)
}

// ModelLevels are the thinking levels m itself offers, by Pi's rule: off
// alone when it does not reason; off to high when it reasons with no effort
// list; with one, off when "none" is in it and each other level it lists. A
// model whose reasoning is unknown offers off to xhigh. When it reasons,
// m.LevelMap then turns levels on or off, in Pi's order (0005-PLAN F4-2b).
// They leave out default, which every model offers: a model's facts show
// these, and its title asks the first (0074-MADR R27, R28).
func ModelLevels(m llm.Model) []string {
	switch {
	case !m.ReasoningKnown:
		return slices.Clone(unknownLevels)
	case !m.Reasoning:
		return []string{levelOff}
	}
	levels := ruleLevels(m)
	if len(m.LevelMap) == 0 {
		return levels
	}
	var out []string
	for _, level := range levelOrder {
		if on, set := m.LevelMap[level]; (set && on) || (!set && slices.Contains(levels, level)) {
			out = append(out, level)
		}
	}
	return out
}

// ruleLevels are a reasoning model's levels by Pi's rule over its efforts.
func ruleLevels(m llm.Model) []string {
	listed := func(level string) bool { return slices.Contains(m.Efforts, level) }
	if !listed("none") && !slices.ContainsFunc(levelOrder[1:], listed) {
		return slices.Clone(levelOrder[:5])
	}
	var out []string
	if listed("none") {
		out = append(out, levelOff)
	}
	for _, level := range levelOrder[1:] {
		if listed(level) {
			out = append(out, level)
		}
	}
	return out
}

// Clamp is level when levels offers it, else Pi's clamp: the next higher
// level offered, else the next lower; a level gobble does not name is the
// first offered, default where Levels gave them (0074-MADR R25).
func Clamp(levels []string, level string) string {
	if slices.Contains(levels, level) {
		return level
	}
	first := levelDefault
	if len(levels) > 0 {
		first = levels[0]
	}
	i := slices.Index(allLevels, level)
	if i < 0 {
		return first
	}
	for _, l := range allLevels[i:] {
		if slices.Contains(levels, l) {
			return l
		}
	}
	for j := i - 1; j >= 0; j-- {
		if slices.Contains(levels, allLevels[j]) {
			return allLevels[j]
		}
	}
	return first
}

// Charge is a turn's cost in USD, by Pi's categories.
type Charge struct {
	Input, Output, CacheRead, CacheWrite, Total float64
}

// Price is the cost of a model call by Pi's rule: each category's tokens at
// its rate per million, the rates of the highest tier whose Above the input,
// cache reads and writes included, exceeds. input is the uncached input. It
// is zero when m has no price.
func Price(m llm.Model, input, output, cacheRead, cacheWrite int64) Charge {
	if !m.Priced {
		return Charge{}
	}
	c := m.Cost
	in, out, read, write := c.Input, c.Output, c.CacheRead, c.CacheWrite
	for _, t := range c.Tiers {
		if input+cacheRead+cacheWrite > int64(t.Above) {
			in, out, read, write = t.Input, t.Output, t.CacheRead, t.CacheWrite
		}
	}
	ch := Charge{Input: in * float64(input) / 1e6, Output: out * float64(output) / 1e6,
		CacheRead: read * float64(cacheRead) / 1e6, CacheWrite: write * float64(cacheWrite) / 1e6}
	ch.Total = ch.Input + ch.Output + ch.CacheRead + ch.CacheWrite
	return ch
}
