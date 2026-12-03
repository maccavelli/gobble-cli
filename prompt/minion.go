package prompt

import (
	_ "embed" // the minion preamble
	"strings"
	"text/template"
)

// minionPreamble is the minion preamble's template (0076-MADR R23, R324):
// one paragraph, wrapped in its file, joined to one line here.
//
//go:embed minion_preamble.md
var minionPreamble string

var minionTemplate = template.Must(template.New("minion").Parse(strings.Join(strings.Fields(minionPreamble), " ")))

// MinionOptions are what a minion's system prompt is built from
// (0076-MADR R324).
type MinionOptions struct {
	// MaxToolCalls is the session's subagents.maxToolCalls; CanNest says the
	// minion may start its own: depth 1 with subagents.maxDepth 2.
	MaxToolCalls int
	CanNest      bool
	// Body is the definition's own instructions; "" is none.
	Body string
	// Tools are the minion's tools' names, which the rules depend on; a
	// minion always has one (R328).
	Tools []string
	// ContextFiles are the project's instructions, none under omitContext.
	ContextFiles []File
	// Cwd is the working directory; GOOS the system commands run on.
	Cwd, GOOS string
}

// BuildMinion is a minion's system prompt, its sections in R324's order:
// the minion preamble, the definition's body, the environment (gobble's
// rules for its tools and the system, then the working directory), the
// context files, then the tools. It holds nothing that differs between
// siblings of one agent and model, so they send the same bytes up to their
// first message (0076-MADR R159), and none of SYSTEM.md, APPEND_SYSTEM.md,
// skills, a personality or a client's system prompt.
func BuildMinion(o MinionOptions) []Section {
	var b strings.Builder
	// A strings.Builder does not fail, and the template reads only o's
	// fields, so Execute cannot: an error is a fault in the embedded file.
	if err := minionTemplate.Execute(&b, o); err != nil {
		panic("prompt: the minion preamble: " + err.Error())
	}
	out := []Section{{Name: "preamble", Text: b.String()}}
	if body := strings.TrimSpace(o.Body); body != "" {
		out = append(out, tagged("agent", body))
	}
	out = append(out, tagged("rules", rules(o.Tools, o.GOOS)), tagged("cwd", strings.ReplaceAll(o.Cwd, `\`, "/")))
	if len(o.ContextFiles) > 0 {
		out = append(out, tagged("project_context", renderContext(o.ContextFiles)))
	}
	return append(out, tagged("tools", toolsText(o.Tools, nil)))
}
