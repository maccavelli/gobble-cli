package provider

import (
	"encoding/json/jsontext"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/maccavelli/gobble-cli/jsonx"
	"github.com/maccavelli/gobble-cli/llm"
)

// choiceOf is the JSON text of the first field whose name holds "tool" and
// "choice", or "tool" and "config", at any depth of body, or "" when there
// is none.
func choiceOf(v any) string {
	switch v := v.(type) {
	case map[string]any:
		for k, x := range v {
			l := strings.ToLower(k)
			if strings.Contains(l, "tool") && (strings.Contains(l, "choice") || strings.Contains(l, "config")) {
				b, _ := jsonx.Marshal(x)
				return string(b)
			}
			if got := choiceOf(x); got != "" {
				return got
			}
		}
	case []any:
		for _, x := range v {
			if got := choiceOf(x); got != "" {
				return got
			}
		}
	}
	return ""
}

// toolsIn says body declares tools: a non-empty field named tools at any
// depth.
func toolsIn(v any) bool {
	switch v := v.(type) {
	case map[string]any:
		for k, x := range v {
			if l, ok := x.([]any); ok && strings.EqualFold(k, "tools") && len(l) > 0 {
				return true
			}
			if toolsIn(x) {
				return true
			}
		}
	case []any:
		return slices.ContainsFunc(v, toolsIn)
	}
	return false
}

// A closing call's ToolChoice "none" reaches each wire as tool choice none
// with the tools still declared, or, on a wire that takes no tool choice,
// as no tools; a request without it declares its tools with no such choice
// (0089-MADR H5, PR2, DF6).
func TestToolChoice_0089(t *testing.T) {
	for _, c := range []struct{ id, model string }{
		{"claude", "claude-haiku-5-5"},
		{"openai", "gpt-6-luna"},
		{"gemini", "gemini-3.5-flash-lite"},
		{"grok", "grok-4.6"},
		{"kilo", "anthropic/claude-haiku-5.5"},
	} {
		t.Run(c.id, func(t *testing.T) {
			body := func(choice string) map[string]any {
				w := &wire400{}
				p, err := New(c.id, Options{APIKey: "k", HTTPClient: &http.Client{Transport: w}})
				if err != nil {
					t.Fatal(err)
				}
				req := &llm.Request{Model: c.model, MaxTokens: 1000, ToolChoice: choice, Messages: []llm.Message{text(llm.RoleUser, "hi")},
					Tools: jsontext.Value(`[{"name":"read","description":"read a file","inputSchema":{"type":"object"}}]`)}
				var last error
				for _, err := range p.Stream(t.Context(), req) {
					last = err // the 400 is the test's; only the body matters
				}
				bodies, _ := w.requests()
				if len(bodies) != 1 {
					t.Fatalf("[H5] ToolChoice %q: %d requests, want 1 (the stream's error: %v)", choice, len(bodies), last)
				}
				return bodies[0]
			}
			open := body("")
			if !toolsIn(open) || strings.Contains(strings.ToLower(choiceOf(open)), "none") {
				t.Errorf("[H5] without ToolChoice: tools declared %v, tool choice %q; want the tools and no none", toolsIn(open), choiceOf(open))
			}
			closing := body("none")
			got := strings.ToLower(choiceOf(closing))
			switch {
			case toolsIn(closing) && strings.Contains(got, "none"):
			case !toolsIn(closing) && got == "":
			default:
				t.Errorf("[H5] ToolChoice none: tools declared %v, tool choice %q; want the tools with tool choice none, or no tools", toolsIn(closing), got)
			}
		})
	}
}
