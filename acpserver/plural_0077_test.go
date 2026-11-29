package acpserver

import (
	"strings"
	"testing"

	"github.com/maccavelli/gobble-cli/acpclient/acptest"
	"github.com/maccavelli/gobble-cli/llm/llmtest"
)

// /model's count and /session's tool line say "1 model", "1 call" and
// "1 result" in the singular, and the plural for none or several
// (0077-MADR P1, P3 to P5).
func TestPluralCounts_0077(t *testing.T) {
	for _, c := range []struct {
		name, got, want string
	}{
		{"one_model", countModels([]pick{{provider: "fake", model: "m1"}}), "1 model"},
		{"two_models", countModels([]pick{{provider: "fake", model: "m1"}, {provider: "fake", model: "m2"}}), "2 models"},
		{"two_providers", countModels([]pick{{provider: "fake", model: "m1"}, {provider: "other", model: "m2"},
			{provider: "other", model: "m3"}}), "3 models from 2 providers"},
		{"one_call", toolsLine(1, 1), "Tools: 1 call, 1 result"},
		{"no_calls", toolsLine(0, 0), "Tools: 0 calls, 0 results"},
		{"two_calls", toolsLine(2, 2), "Tools: 2 calls, 2 results"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if c.got != c.want {
				t.Errorf("got %q, want %q", c.got, c.want)
			}
		})
	}
}

// /session's own text, after a turn with one tool call and its result,
// says "Tools: 1 call, 1 result": cmdContext writes the line through
// toolsLine (0077-MADR P4).
func TestSessionToolsLine_0077(t *testing.T) {
	model := llmtest.NewScript(llmtest.ToolCall("c1", "no_such_tool", "{}"), llmtest.Text("done"))
	c, client := connectWith(t, model, &acptest.Client{})
	id := openSession(t, c, t.TempDir())
	if _, err := prompt(t, c, id, "call a tool"); err != nil {
		t.Fatal(err)
	}
	if text, _ := slash(t, c, client, id, "/session"); !strings.Contains(text, "\nTools: 1 call, 1 result\n") {
		t.Errorf("/session says %q; want the line \"Tools: 1 call, 1 result\"", text)
	}
}
