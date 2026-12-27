package subagent

import (
	"cmp"
	"context"
	"embed"
	"fmt"
	"slices"
	"strings"
	"text/template"
	"unicode/utf8"

	"github.com/google/jsonschema-go/jsonschema"

	"github.com/maccavelli/gobble-cli/jsonx"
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
	// Defaults are the asking session's sources below the call and the
	// definition, read at each call, so a model switch counts (R132,
	// R345). Tools are the tools a minion of the definition may have, or
	// R13's refusal (R22, R345). The session fills both; a tool with
	// either nil, or no Runner, runs no minion (R298).
	Defaults func() Defaults
	Tools    func(ctx context.Context, spec Spec) ([]string, error)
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
// A call that passes every check runs a minion over r with o's defaults and
// tools, in the background unless it says background: false (R25, R26, R345); with
// no runner, defaults or tools it is refused, "running a minion is not
// built yet" (R298).
func NewTool(r Runner, reg *Registry, o Options) tool.Tool {
	description, err := describe(reg, o)
	if err != nil {
		panic(fmt.Sprintf("subagent: minion description: %v", err))
	}
	run := func(ctx context.Context, in minionInput, env tool.Env) (tool.Result, error) {
		req := Request(in) // minionInput has Request's fields, in its order
		spec, err := check(reg, req)
		if err != nil {
			return tool.Result{}, err
		}
		if r == nil || o.Defaults == nil || o.Tools == nil {
			return tool.Result{}, refusal("running a minion is not built yet")
		}
		return launch(ctx, r, spec, req, o, env)
	}
	return callTool{tool.New(toolName, description, run,
		tool.WithKind(tool.KindOther),
		tool.WithExposure(tool.ExposureHidden),
		tool.WithSchema(func(s *jsonschema.Schema) {
			s.Properties["isolation"].Enum = []any{"auto", "worktree", "shared"}
			s.Properties["schema"] = &jsonschema.Schema{Type: "object", Description: s.Properties["schema"].Description}
		}),
	)}
}

// callTool is the minion tool: its Run hands its call's id to the job, as
// Job.ParentCall (0076-MADR R371); its calls' subject and title are its
// agent's (R50).
type callTool struct{ tool.Tool }

// callKey is the context key of a minion call's id.
type callKey struct{}

func (t callTool) Run(ctx context.Context, call tool.Call, env tool.Env) (tool.Result, error) {
	return t.Tool.Run(context.WithValue(ctx, callKey{}, call.ID), call, env)
}

// startKey is the context key of a Start's slot: a foreground call that
// finds one starts its run and leaves its wait there, unrun (0089-MADR A11).
type startKey struct{}

// startSlot is where a foreground call's run leaves its wait.
type startSlot struct {
	wait func(context.Context) (tool.Result, error)
}

var _ tool.Starter = callTool{}

// Start is the minion call's start, as a tool.Starter (0089-MADR A11, T6):
// the call's checks, its model and tools, and its run's admission and spawn,
// on the caller's goroutine, by Run's own path; a foreground run's wait is
// runForeground, returned unrun, and a background run's result, or a
// refusal, comes from a wait that returns it at once. A run that started
// is always waited for, even when the call's context ended meanwhile. The
// tool's own halt does nothing: a run is stopped only through its node's
// stop signal, and Run.Cancel decides nothing (0089-MADR MR1, BR95), so a
// runner whose tool halts a foreground run wraps Start (acpserver's offered
// tool, through its Runner).
func (t callTool) Start(ctx context.Context, call tool.Call, env tool.Env) (func(context.Context) (tool.Result, error), func(), error) {
	slot := &startSlot{}
	res, err := t.Run(context.WithValue(ctx, startKey{}, slot), call, env)
	halt := func() {}
	if slot.wait != nil {
		return slot.wait, halt, nil
	}
	if err != nil {
		return nil, nil, err
	}
	return func(context.Context) (tool.Result, error) { return res, nil }, halt, nil
}

func (callTool) Subject(call tool.Call, env tool.Env) tool.Subject { return subject(call, env) }

func (callTool) Describe(call tool.Call, env tool.Env) string { return title(call, env) }

// generalAgent is the agent a call that names none runs (R231).
const generalAgent = "general"

// callAgent is a call's agent and description, general when it names no
// agent; a call whose arguments do not decode names general.
func callAgent(call tool.Call) (agent, description string) {
	var in minionInput
	if err := jsonx.Unmarshal(call.Args, &in); err != nil {
		return generalAgent, "" // its run refuses it
	}
	return cmp.Or(in.Agent, generalAgent), in.Description
}

// subject is what permissions.rules match on a minion call: its agent's
// name, as a command is matched, so minion(explore) and minion(ex*) name
// agents and an "always" saves minion(<agent>) (0076-MADR R50).
func subject(call tool.Call, _ tool.Env) tool.Subject {
	agent, _ := callAgent(call)
	return tool.Subject{Commands: []string{agent}, Saves: []string{agent}}
}

// title is a minion call's title, which its question shows (0076-MADR R50).
func title(call tool.Call, _ tool.Env) string {
	agent, description := callAgent(call)
	return "Start minion " + agent + ": " + description
}

// check is the call's definition, or its refusal: an unknown agent (R12),
// a field not built yet, and a missing prompt (R231).
func check(reg *Registry, req Request) (Spec, error) {
	agent := req.Agent
	if agent == "" {
		agent = generalAgent
	}
	spec, ok := reg.lookup(agent)
	if !ok {
		var names []string
		for _, s := range reg.all() {
			names = append(names, s.Name)
		}
		slices.Sort(names)
		return Spec{}, refusef("Unknown agent %s. Agents: %s.", agent, strings.Join(names, ", "))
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
			return Spec{}, refusef("%s is not built yet", f.name)
		}
	}
	if req.Prompt == "" {
		return Spec{}, refusal("prompt is required unless tasks is true")
	}
	return spec, nil
}

// launch runs a minion call: its model resolved against the usable models
// with the session's defaults, read now (R132), its tools the session's for
// the definition (R22, R13), then started. A background call (the default,
// R25) returns at once with the minion's id; a foreground one (R26) waits.
func launch(ctx context.Context, r Runner, spec Spec, req Request, o Options, env tool.Env) (tool.Result, error) {
	resolved, err := Resolve(req, spec, o.Defaults(), r.Usable(ctx))
	if err != nil {
		return tool.Result{}, err
	}
	tools, err := o.Tools(ctx, spec)
	if err != nil {
		return tool.Result{}, err
	}
	// ParentCall is the call's id (R371, amending R346).
	var parentCall string
	if id, ok := ctx.Value(callKey{}).(string); ok {
		parentCall = id
	}
	job := Job{ParentCall: parentCall, Depth: o.Depth + 1, Spec: spec, Request: req, Model: resolved, Tools: tools, Mode: spec.Mode}
	if req.Background == nil || *req.Background {
		job.Background = true
		job.Report = func(out Outcome) string { return Report(out, spec.Name, refText(resolved.Ref), o.SpecClient) }
		run, err := r.Start(ctx, job, env.Progress)
		if err != nil {
			return tool.Result{}, err
		}
		res := tool.TextResult(startText(run.Session(), spec.Name, req.Description))
		res.Title = req.Description
		res.Summary = "Started minion " + run.Session()
		return res, nil
	}
	run, err := r.Start(ctx, job, env.Progress)
	if err != nil {
		return tool.Result{}, err
	}
	wait := func(ctx context.Context) (tool.Result, error) { return runForeground(ctx, run, resolved, spec, req, o) }
	if slot, ok := ctx.Value(startKey{}).(*startSlot); ok {
		slot.wait = wait // Start's: the batch joins it (0089-MADR A11)
		return tool.Result{}, nil
	}
	return wait(ctx)
}

// startText is a background call's result: the minion's id, which is named
// before the minion has a pool slot (R25, R124).
func startText(id, agent, description string) string {
	return "Started minion " + id + " (" + agent + ": " + description + "). It runs in the background; its report arrives as a message when it ends."
}

// runForeground is a started foreground minion's wait (R26): Run's, after
// the start, and the wait a Start returns (0089-MADR A11). A call whose
// context ends calls the run's Cancel and still waits for Done: acpserver's
// Cancel decides nothing, since a run is stopped only through its node's
// stop signal, which a stop path closes, and its Done then closes by that
// signal's cause, at its bound at the latest (0089-MADR MR1, T5, BR95,
// BR104). The result is its report (R24): titled by the description,
// summarized by its first line, located at the files it changed.
func runForeground(ctx context.Context, run Run, resolved Resolved, spec Spec, req Request, o Options) (tool.Result, error) {
	select {
	case <-run.Done():
	case <-ctx.Done():
		run.Cancel()
		<-run.Done()
	}
	out := run.Outcome()
	text := Report(out, spec.Name, refText(resolved.Ref), o.SpecClient)
	res := tool.TextResult(text)
	res.Title = req.Description
	first, _, _ := strings.Cut(text, "\n")
	res.Summary = cutBytes(first, maxSummary)
	for _, p := range out.Touched {
		res.Locations = append(res.Locations, tool.Location{Path: p})
	}
	return res, nil
}

// maxSummary is a result's summary's bound, in bytes (R24).
const maxSummary = 400

// cutBytes is s cut to at most n bytes on a UTF-8 boundary.
func cutBytes(s string, n int) string {
	if len(s) <= n {
		return s
	}
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n]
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
