package subagent

import (
	"context"
	"embed"
	"fmt"
	"slices"
	"strings"
	"text/template"

	"github.com/google/jsonschema-go/jsonschema"

	"github.com/maccavelli/gobble-cli/tool"
)

// toolName is the minion tool's name (O1, R1).
const toolName = "minion"

//go:embed describe/minion.md
var describeFS embed.FS

// Options are what NewTool and NewModelsTool render into their
// descriptions and enforce.
type Options struct {
	MaxConcurrent, MaxToolCalls, MaxDepth, TasksPerMinion int
	Depth                                                 int  // the asking session's: 0 for a root
	CanNest                                               bool // a depth-1 minion's own minion tool, when MaxDepth is 2
	SpecClient                                            bool // the client advertised subagents: R116's last clause
}

// Registry is the loaded definitions, built-ins last. The zero Registry
// holds the built-ins alone; definitions from files come with Load.
type Registry struct {
	specs []Spec
}

// all is the registry's definitions, then each built-in whose name no
// definition took.
func (r *Registry) all() []Spec {
	var out []Spec
	if r != nil {
		out = slices.Clone(r.specs)
	}
	for _, b := range builtins() {
		if !slices.ContainsFunc(out, func(s Spec) bool { return s.Name == b.Name }) {
			out = append(out, b)
		}
	}
	return out
}

// lookup is the definition named name.
func (r *Registry) lookup(name string) (Spec, bool) {
	for _, s := range r.all() {
		if s.Name == name {
			return s, true
		}
	}
	return Spec{}, false
}

// minionInput is the minion tool's arguments (0076-MADR "The minion
// tool", R231; each field built in the phase its row names).
type minionInput struct {
	Agent       string         `json:"agent,omitzero" jsonschema:"The agent to run, from the list below. Omit for general."`
	Description string         `json:"description" jsonschema:"A 3-5 word label shown to the user."`
	Prompt      string         `json:"prompt,omitzero" jsonschema:"The whole task. The minion sees nothing else of this conversation. With tasks, instructions for every task."`
	Model       string         `json:"model,omitzero" jsonschema:"provider/model from any configured provider, or a class: cheap, standard or strong. Omit to use the agent's model, then the setting's, then yours."`
	Thinking    string         `json:"thinking,omitzero" jsonschema:"A thinking level for that model. Omit for the agent's, then the model's default."`
	Background  *bool          `json:"background,omitzero" jsonschema:"Default true: the call returns at once and the report arrives as a message when the minion ends. false waits for the report."`
	Resume      string         `json:"resume,omitzero" jsonschema:"A minion session id this session started. A running minion reads prompt at its next step; an idle one takes it as its next task; an interrupted one restarts."`
	Isolation   string         `json:"isolation,omitzero" jsonschema:"Where a writing minion works: auto (the default) lets gobble choose; worktree, its own git worktree, merged back when it ends or, with tasks, at each task_done; shared, this tree."`
	Paths       []string       `json:"paths,omitzero" jsonschema:"Globs of the files this minion will change. It works in this tree and may write only there."`
	Tasks       bool           `json:"tasks,omitzero" jsonschema:"true: the minion takes the next ready task of your task_plan and pulls the next when it finishes one."`
	Schema      map[string]any `json:"schema,omitzero" jsonschema:"A JSON Schema its report must match. gobble checks it."`
}

// NewTool is the minion tool (R1, R231): its full schema, every field
// present; its description, with reg's agents; hidden until the
// coordinator section is built (R142). A call naming an unknown agent is
// refused listing the agents (R12); a field whose phase has not landed
// refuses the call that uses it; prompt is required unless tasks is true;
// a call that passes every check is refused, "running a minion is not
// built yet", until the runner lands (R298).
func NewTool(_ Runner, reg *Registry, o Options) tool.Tool {
	description, err := describe(reg, o)
	if err != nil {
		panic(fmt.Sprintf("subagent: minion description: %v", err))
	}
	run := func(_ context.Context, in minionInput, _ tool.Env) (tool.Result, error) {
		return tool.Result{}, check(reg, Request(in)) // minionInput has Request's fields, in its order
	}
	return tool.New(toolName, description, run,
		tool.WithKind(tool.KindOther),
		tool.WithExposure(tool.ExposureHidden),
		tool.WithSchema(func(s *jsonschema.Schema) {
			s.Properties["isolation"].Enum = []any{"auto", "worktree", "shared"}
			s.Properties["schema"] = &jsonschema.Schema{Type: "object", Description: s.Properties["schema"].Description}
		}),
	)
}

// check is a call's refusal: an unknown agent (R12), a field not built yet,
// a missing prompt (R231), and, past those, the run itself (R298).
func check(reg *Registry, req Request) error {
	agent := req.Agent
	if agent == "" {
		agent = "general"
	}
	if _, ok := reg.lookup(agent); !ok {
		var names []string
		for _, s := range reg.all() {
			names = append(names, s.Name)
		}
		slices.Sort(names)
		return refusef("Unknown agent %s. Agents: %s.", agent, strings.Join(names, ", "))
	}
	for _, f := range []struct {
		name string
		set  bool
	}{
		{"resume", req.Resume != ""},
		{"isolation", req.Isolation != ""},
		{"paths", len(req.Paths) > 0},
		{"tasks", req.Tasks},
		{"schema", req.Schema != nil},
	} {
		if f.set {
			return refusef("%s is not built yet", f.name)
		}
	}
	if req.Prompt == "" {
		return refusal("prompt is required unless tasks is true")
	}
	return refusal("running a minion is not built yet")
}

// describeData is what describe/minion.md may name. The models, the price
// classes and the search tool come with P8.
type describeData struct {
	MaxConcurrent, MaxWaiting, MaxToolCalls, TasksPerMinion int
	CanNest                                                 bool
	Agents                                                  []agentRow
}

// agentRow is one agent the description lists.
type agentRow struct{ Name, Description, Model string }

// describe is describe/minion.md rendered for reg and o, without its final
// newline. Running and waiting minions are each MaxConcurrent, which
// clamps to one as the setting does (R35, R140).
func describe(reg *Registry, o Options) (string, error) {
	t, err := template.ParseFS(describeFS, "describe/minion.md")
	if err != nil {
		return "", err
	}
	n := max(o.MaxConcurrent, 1)
	d := describeData{
		MaxConcurrent: n, MaxWaiting: n, MaxToolCalls: o.MaxToolCalls, TasksPerMinion: o.TasksPerMinion,
		CanNest: o.CanNest,
	}
	for _, s := range reg.all() {
		d.Agents = append(d.Agents, agentRow{Name: s.Name, Description: s.Description, Model: s.Model})
	}
	var b strings.Builder
	if err := t.Execute(&b, d); err != nil {
		return "", err
	}
	return strings.TrimRight(b.String(), "\n"), nil
}
