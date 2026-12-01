package modelmatch

import "testing"

// R316's rule, which internal/config and subagent share through this
// package (0076-MADR R321).
func TestModelMatch_0076(t *testing.T) {
	for _, c := range []struct {
		pattern, ref string
		want         bool
	}{
		{"kilo/*", "kilo/huggingface/foo", true},
		{"kilo/*", "kilo/x", true},
		{"kilo/*", "kilo", false},
		{"kilo/*", "kilo/", false},
		{"kilo/*", "openai/x", false},
		{"kilo/openai/*", "kilo/openai/gpt-6-nova", true},
		{"kilo/openai/*", "kilo/openai", false},
		{"kilo/openai/*", "kilo/meta/x", false},
		{"*/*", "kilo/huggingface/foo", true},
		{"openai/gpt-5.5-*", "openai/gpt-5.5-mini", true},
		{"openai/gpt-5.5-*", "openai/gpt-5.5-mini/x", false},
		{"[/*", "a/b", false},
		{"[", "[", false},
	} {
		if got := Match(c.pattern, c.ref); got != c.want {
			t.Errorf("[R316] Match(%q, %q) = %v, want %v", c.pattern, c.ref, got, c.want)
		}
	}
}
