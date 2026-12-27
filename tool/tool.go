package tool

import (
	"context"
	"encoding/json/jsontext"
	"fmt"

	"github.com/google/jsonschema-go/jsonschema"

	"github.com/maccavelli/gobble-cli/jsonx"
)

// Tool is one callable operation.
type Tool interface {
	Spec() Spec
	Run(ctx context.Context, call Call, env Env) (Result, error)
}

// Spec is the description a model sees.
type Spec struct {
	Name        string         `json:"name"`
	Description string         `json:"description,omitzero"`
	InputSchema jsontext.Value `json:"inputSchema,omitzero"`
	Annotations Annotations    `json:"annotations,omitzero"`
	Kind        Kind           `json:"kind,omitzero"`
	Exposure    Exposure       `json:"exposure,omitzero"`
	// Family groups deferred tools that load together: loading one loads
	// every tool of its family (0012-MADR D8).
	Family string `json:"family,omitzero"`
}

// Annotations carries MCP tool-behavior hints.
type Annotations struct {
	ReadOnlyHint    bool `json:"readOnlyHint,omitzero"`
	DestructiveHint bool `json:"destructiveHint,omitzero"`
	IdempotentHint  bool `json:"idempotentHint,omitzero"`
	OpenWorldHint   bool `json:"openWorldHint,omitzero"`
}

// Kind is the ACP tool kind.
type Kind string

// Tool kinds use the ACP tool-kind names.
const (
	KindRead    Kind = "read"
	KindEdit    Kind = "edit"
	KindDelete  Kind = "delete"
	KindMove    Kind = "move"
	KindSearch  Kind = "search"
	KindExecute Kind = "execute"
	KindThink   Kind = "think"
	KindFetch   Kind = "fetch"
	KindOther   Kind = "other"
)

// Exposure says whether the tool is offered immediately. The empty
// Exposure is direct (0012-MADR D7).
type Exposure string

const (
	// ExposureDirect offers the tool on every turn.
	ExposureDirect Exposure = "direct"
	// ExposureDeferred keeps the tool behind search, and out of the
	// requests, until a call loads it.
	ExposureDeferred Exposure = "deferred"
	// ExposureHidden neither offers the tool nor lets search find it.
	ExposureHidden Exposure = "hidden"
)

// TextFiles is a client's text files, through ACP's fs/read_text_file and
// fs/write_text_file, so a call reads and writes what the client's editor
// holds, unsaved changes included. A path is absolute, and is resolved and
// confined before it is asked for (0005-PLAN F1d-3).
type TextFiles interface {
	ReadTextFile(ctx context.Context, path string) (string, error)
	WriteTextFile(ctx context.Context, path, content string) error
}

// Terminal is a client's terminals, through ACP's terminal/* methods, so a
// command runs where the user can watch it (0005-PLAN F1d-3).
type Terminal interface {
	// Create starts a command and returns its terminal's id.
	Create(ctx context.Context, r TerminalRequest) (string, error)
	// Output is the terminal's output so far, and its exit once it has one.
	Output(ctx context.Context, id string) (TerminalOutput, error)
	// WaitForExit returns when the command exits.
	WaitForExit(ctx context.Context, id string) (TerminalExit, error)
	// Kill stops the command and keeps the terminal.
	Kill(ctx context.Context, id string) error
	// Release frees the terminal.
	Release(ctx context.Context, id string) error
}

// TerminalRequest is a command for a client's terminal. Env is KEY=VALUE
// pairs; OutputByteLimit bounds the output the client keeps, 0 for none.
type TerminalRequest struct {
	Command         string
	Args            []string
	Cwd             string
	Env             []string
	OutputByteLimit int
}

// TerminalOutput is a terminal's output, whether the client cut its start,
// and its exit, nil while the command runs.
type TerminalOutput struct {
	Output    string
	Truncated bool
	Exit      *TerminalExit
}

// TerminalExit is how a command ended: its exit code, or the signal that
// stopped it.
type TerminalExit struct {
	Code   *int
	Signal string
}

// Location is a file a call reads or changes, with a line when one is
// known (1-based; 0 for none), for the client to follow (ACP
// ToolCallLocation).
type Location struct {
	Path string `json:"path"`
	Line int    `json:"line,omitzero"`
}

// Call is one invocation.
type Call struct {
	ID   string         `json:"id,omitzero"`
	Name string         `json:"name"`
	Args jsontext.Value `json:"args,omitzero"`
}

// Env is the per-call context. Cwd is the session's working directory, which
// relative paths resolve against. Roots are the directories file tools may
// use without asking: Cwd first, then the session's additional directories,
// all absolute. AllowOutside is set on a call whose paths outside Roots were
// approved (Confined). Environ is KEY=VALUE pairs a tool's child processes
// get on top of gobble's own environment, such as the session markers
// (0003-MADR). Deferred is the turn's deferred tools that are not loaded
// yet, for tool_search to rank (0005-PLAN F1d-2). Files and Terminal are
// the client's, when it offers them; nil otherwise (0005-PLAN F1d-3).
// Instructions gives the context files below Cwd that a read of path
// brings in, those the session has not had yet; nil gives none (0005-PLAN
// F3-1). Rerouted is the tool a call was rerouted from (Rerouter), such as
// bash for an intercepted mv, set before the call's Subject and Run; ""
// for a call the model made to the tool itself (0037-MADR D1).
type Env struct {
	Cwd          string                          `json:"cwd,omitzero"`
	Roots        []string                        `json:"roots,omitzero"`
	AllowOutside bool                            `json:"allowOutside,omitzero"`
	Environ      []string                        `json:"environ,omitzero"`
	Deferred     []Spec                          `json:"deferred,omitzero"`
	Files        TextFiles                       `json:"-"`
	Terminal     Terminal                        `json:"-"`
	Instructions func(path string) []Instruction `json:"-"`
	Rerouted     string                          `json:"-"`
	// Images says the session's model takes images (0036-MADR D8).
	Images bool `json:"-"`
	// NoAutoResize is images.autoResize off. Zero resizes.
	NoAutoResize bool `json:"-"`
	// Progress takes the running call's latest state, for the client's
	// display only, such as a minion's steps; nil drops it (0076-MADR R58).
	Progress func(Progress) `json:"-"`
}

// Image is one image a tool result carries to the model (0036-MADR D8).
type Image struct {
	MediaType string
	Data      []byte
}

// Progress is a running call's latest state, for the client's display
// only, such as a minion's (0076-MADR "Packages and types", R289).
type Progress struct {
	Title   string   // e.g. "explore: grep 'Retry' agent/"
	Lines   []string // the last few minion steps
	Session string   // the minion's session id, once it exists
	Queued  bool     // waiting for a pool slot
}

// Notes a prepared image leaves when it is not sent (Pi's read and
// image-process, as 0036-MADR D8 rewords the text-only note).
const (
	ImageNotSent  = "[Current model does not support images. The image will be omitted from this request.]"
	ImageTooLarge = "[Image omitted: could not be resized below the inline image size limit.]"
	ImageOmitted  = "[Image omitted: could not be converted to a supported inline image format.]"
)

// Instruction is a context file a read brings in: its path, and its text as
// the model reads it.
type Instruction struct {
	Path, Text string
}

// Result is the tool's reply. Output is what the model sees: a JSON string
// is given to it as text. Title, Summary and Diffs are for the client's
// display: a short phrase, a self-contained summary of at most 400 bytes,
// and the files the call changed (0008-MADR D19 item 3). Plan, when not
// nil, is the task's checklist as the call left it, for the client to show
// as its plan; an empty, non-nil Plan clears it (0005-PLAN F1d-1). Load
// names deferred tools the agent loads before its next model call, with
// their families (0005-PLAN F1d-2). Locations are the files the call
// touched, with lines where it found some (0005-PLAN F1d-3). BadArguments
// says the call's arguments were refused before the tool ran, which the
// agent counts (0005-PLAN F5-3 decision 3).
type Result struct {
	Output    jsontext.Value `json:"output,omitzero"`
	IsError   bool           `json:"isError,omitzero"`
	Title     string         `json:"title,omitzero"`
	Summary   string         `json:"summary,omitzero"`
	Diffs     []Diff         `json:"diffs,omitzero"`
	Plan      []PlanItem     `json:"plan,omitzero"`
	Load      []string       `json:"load,omitzero"`
	Locations []Location     `json:"locations,omitzero"`
	// Instructions are the paths of the context files the result brought
	// in (Env.Instructions).
	Instructions []string `json:"instructions,omitzero"`
	BadArguments bool     `json:"badArguments,omitzero"`
	// Images are the image content of the result, after its text
	// (0036-MADR D8). They are not part of Output.
	Images []Image `json:"-"`
}

// PlanItem is one step of a plan. Status is pending, in_progress or
// completed; Priority is high, medium or low. Both use ACP's plan names.
type PlanItem struct {
	Content  string `json:"content"`
	Status   string `json:"status"`
	Priority string `json:"priority"`
}

// Plan statuses and priorities.
const (
	PlanPending    = "pending"
	PlanInProgress = "in_progress"
	PlanCompleted  = "completed"
	PriorityHigh   = "high"
	PriorityMedium = "medium"
	PriorityLow    = "low"
)

// Diff is one file a call changed. OldText is nil for a new file.
type Diff struct {
	Path    string  `json:"path"`
	OldText *string `json:"oldText,omitzero"`
	NewText string  `json:"newText"`
}

// Text is the output as the model reads it: a JSON string's value, or the
// JSON itself.
func (r Result) Text() string {
	var s string
	if err := jsonx.Unmarshal(r.Output, &s); err == nil {
		return s
	}
	return string(r.Output)
}

// TextResult is a successful result whose output is text.
func TextResult(text string) Result {
	return Result{Output: jsonx.Quote(text)}
}

// ErrorResult is a failed result the model reads as text.
func ErrorResult(text string) Result {
	return Result{Output: jsonx.Quote(text), IsError: true}
}

// BadArgumentsResult is the error result of a call whose arguments were
// refused before the tool ran (0005-PLAN F5-3 decision 3).
func BadArgumentsResult(text string) Result {
	r := ErrorResult(text)
	r.BadArguments = true
	return r
}

// Describer is implemented by a tool that can title a call before it runs,
// such as "read internal/cli/term.go". Clients show the title.
type Describer interface {
	Describe(call Call, env Env) string
}

// Locator is implemented by a tool that can name a call's locations
// before it runs, as Describer names its title; the client shows them
// with the call (0005-PLAN F1d-3).
type Locator interface {
	Locations(call Call, env Env) []Location
}

// Subject is what the permission rules match on a call besides its tool's
// name (0005-PLAN F6-2 decision 3): the absolute paths a file tool names, or
// a shell tool's command line. The zero Subject is the name alone.
type Subject struct {
	Paths []string
	// Commands are a shell call's subjects, one per simple command, and
	// Saves the pattern an "always" answer saves for each, "" for its exact
	// text (0005-PLAN F6-3 decisions 2 and 4).
	Commands, Saves []string
	// Writes are the files a shell call writes, as far as its text names
	// them literally, resolved: its output redirections' files and its
	// writing programs' operands, which gobble's protected-path limit
	// checks whatever the rules say (0037-MADR D3).
	Writes []string
}

// Subjecter is implemented by a tool whose calls the rules match by their
// paths or their command.
type Subjecter interface {
	Subject(call Call, env Env) Subject
}

// FamilyPermissions is request_permissions' family, which a declined call
// a grant could cover loads (0012-MADR D7, D9; 0005-PLAN F6-5).
const FamilyPermissions = "permissions"

// Rerouter is implemented by a tool that hands some calls to another: the
// agent runs such a call as the call Reroute gives, when that tool is
// offered, keeping the call's id (0012-MADR D10).
type Rerouter interface {
	Reroute(call Call) (Call, bool)
}

// Starter is a tool whose call starts work on the loop goroutine, in call
// order, and is waited for afterwards; consecutive Starter calls of one
// reply are waited for together, and any other call closes the batch
// (0076-MADR O6; 0089-MADR A11, BR133). Start runs after the call's start,
// its permission decision and its ToolRun, as Run would. Its err is a start
// refused: the error's text is the call's error result, and the batch's
// other calls go on (A12); as cancelled when ctx is done. A call whose work
// returns at once, such as a background minion's, or whose result is
// decided before any work, such as arguments refused, has a wait that
// returns that result at once. When the batch's consumer stops (T6), the loop calls each started
// call's halt, then joins the waits; it cancels no wait's context (0089-MADR
// MR14). A minion's halt is Tree.Stop(run, CauseHalt) for a foreground run,
// and nothing for a background one.
type Starter interface {
	Start(ctx context.Context, call Call, env Env) (wait func(context.Context) (Result, error), halt func(), err error)
}

// Confined is implemented by a tool whose calls name files. Outside returns
// the paths a call names that lie outside env.Roots. Such a call needs a
// permission decision even when the tool is read-only, and runs with
// env.AllowOutside set only when it is allowed (0005-MADR "Confinement").
type Confined interface {
	Outside(call Call, env Env) []string
}

// Option configures New.
type Option func(*config)

type config struct {
	kind        Kind
	exposure    Exposure
	family      string
	annotations Annotations
	describe    func(Call, Env) string
	outside     func(Call, Env) []string
	locate      func(Call, Env) []Location
	subject     func(Call, Env) Subject
	reroute     func(Call) (Call, bool)
	prepare     func(jsontext.Value) (jsontext.Value, error)
	schema      func(*jsonschema.Schema)
}

// WithOutside sets how a call's paths outside the roots are found
// (Confined). Without it a tool names no paths.
func WithOutside(outside func(call Call, env Env) []string) Option {
	return func(cfg *config) { cfg.outside = outside }
}

// WithLocations sets how a call's locations are named before it runs
// (Locator). Without it a tool names none.
func WithLocations(locate func(call Call, env Env) []Location) Option {
	return func(cfg *config) { cfg.locate = locate }
}

// WithReroute sets which calls the tool hands to another (Rerouter).
// Without it a tool runs every call itself.
func WithReroute(reroute func(call Call) (Call, bool)) Option {
	return func(cfg *config) { cfg.reroute = reroute }
}

// WithSubject sets what the permission rules match on a call (Subjecter).
// Without it a tool is matched by its name alone.
func WithSubject(subject func(call Call, env Env) Subject) Option {
	return func(cfg *config) { cfg.subject = subject }
}

// WithPrepare sets a rewrite of a call's arguments that runs before they
// are validated, for shapes a model sends that the schema does not accept,
// such as Pi's edit repairs. An error's text is what the model reads.
func WithPrepare(prepare func(args jsontext.Value) (jsontext.Value, error)) Option {
	return func(cfg *config) { cfg.prepare = prepare }
}

// WithDescribe sets how a call is titled before it runs (Describer). Without
// it the title is the tool's name.
func WithDescribe(describe func(call Call, env Env) string) Option {
	return func(cfg *config) { cfg.describe = describe }
}

// WithKind sets the ACP kind.
func WithKind(kind Kind) Option {
	return func(cfg *config) { cfg.kind = kind }
}

// WithExposure sets direct, deferred or hidden exposure.
func WithExposure(exposure Exposure) Option {
	return func(cfg *config) { cfg.exposure = exposure }
}

// WithFamily sets the family a deferred tool loads with (0012-MADR D8).
func WithFamily(family string) Option {
	return func(cfg *config) { cfg.family = family }
}

// WithAnnotations sets the MCP hints.
func WithAnnotations(annotations Annotations) Option {
	return func(cfg *config) { cfg.annotations = annotations }
}

// WithSchema adds what struct tags cannot say to the schema a model sees:
// bounds, defaults, enums and minItems (0012-MADR D1, D2). Run does not
// validate against them: the tool's own code enforces what WithSchema
// publishes, in its own words (0012-MADR D2 rule 8).
func WithSchema(adjust func(s *jsonschema.Schema)) Option {
	return func(cfg *config) { cfg.schema = adjust }
}

type generic[In, Out any] struct {
	name        string
	description string
	fn          func(context.Context, In, Env) (Out, error)
	cfg         config
	schema      jsontext.Value
	resolved    *jsonschema.Resolved
}

// Redescribed is t with description in place of its own, so a user's file
// can replace a built-in tool's (0022-MADR D15). A tool New did not build
// is returned as it is.
func Redescribed(t Tool, description string) Tool {
	if r, ok := t.(redescriber); ok {
		return r.withDescription(description)
	}
	return t
}

type redescriber interface{ withDescription(string) Tool }

func (g *generic[In, Out]) withDescription(description string) Tool {
	c := *g
	c.description = description
	return &c
}

func (g *generic[In, Out]) Spec() Spec {
	return Spec{
		Name:        g.name,
		Description: g.description,
		InputSchema: g.schema,
		Annotations: g.cfg.annotations,
		Kind:        g.cfg.kind,
		Exposure:    g.cfg.exposure,
		Family:      g.cfg.family,
	}
}

// Describe titles a call: WithDescribe's function, or the tool's name.
func (g *generic[In, Out]) Describe(call Call, env Env) string {
	if g.cfg.describe != nil {
		return g.cfg.describe(call, env)
	}
	return g.name
}

// Locations is WithLocations' function, or none.
func (g *generic[In, Out]) Locations(call Call, env Env) []Location {
	if g.cfg.locate != nil {
		return g.cfg.locate(call, env)
	}
	return nil
}

// Reroute is WithReroute's function, or none.
func (g *generic[In, Out]) Reroute(call Call) (Call, bool) {
	if g.cfg.reroute != nil {
		return g.cfg.reroute(call)
	}
	return Call{}, false
}

// Subject is WithSubject's function, or the zero Subject.
func (g *generic[In, Out]) Subject(call Call, env Env) Subject {
	if g.cfg.subject != nil {
		return g.cfg.subject(call, env)
	}
	return Subject{}
}

// Outside is WithOutside's function, or no paths.
func (g *generic[In, Out]) Outside(call Call, env Env) []string {
	if g.cfg.outside != nil {
		return g.cfg.outside(call, env)
	}
	return nil
}

// Run validates the arguments against the input schema, decodes them into
// In and calls fn. Arguments the model got wrong, and an error fn returns,
// are an error result the model reads; only a done ctx is an error.
func (g *generic[In, Out]) Run(ctx context.Context, call Call, env Env) (Result, error) {
	args := call.Args
	if len(args) == 0 {
		args = jsontext.Value("{}")
	}
	if g.cfg.prepare != nil {
		prepared, err := g.cfg.prepare(args)
		if err != nil {
			return BadArgumentsResult(err.Error()), nil
		}
		args = prepared
	}
	var instance any
	if err := jsonx.Unmarshal(args, &instance); err != nil {
		return BadArgumentsResult(fmt.Sprintf("%s: the arguments are not JSON: %v", g.name, err)), nil
	}
	if err := g.resolved.Validate(instance); err != nil {
		return BadArgumentsResult(fmt.Sprintf("%s: invalid arguments: %v", g.name, err)), nil
	}
	var in In
	if err := jsonx.Unmarshal(args, &in); err != nil {
		return BadArgumentsResult(fmt.Sprintf("%s: invalid arguments: %v", g.name, err)), nil
	}
	out, err := g.fn(ctx, in, env)
	if ctx.Err() != nil {
		return Result{}, context.Cause(ctx)
	}
	if err != nil {
		return ErrorResult(err.Error()), nil
	}
	return resultOf(out)
}

// resultOf makes the result of a successful call: a Result is used as it
// is, a string is text, and anything else is its JSON.
func resultOf(out any) (Result, error) {
	switch v := out.(type) {
	case Result:
		return v, nil
	case string:
		return TextResult(v), nil
	}
	b, err := jsonx.Marshal(out)
	if err != nil {
		return Result{}, fmt.Errorf("tool: encode output: %w", err)
	}
	return Result{Output: b}, nil
}

// New returns a tool whose input type is In and whose output type is Out.
// The input schema is derived from In with github.com/google/jsonschema-go
// (0004-MADR), so fields tagged omitzero are optional and a jsonschema tag
// is a description. An Out of type Result is returned as is, and a string
// is text. New panics if In has no JSON Schema, which is a programming
// error found by the first test that builds the tool. The schema a model
// sees (Spec.InputSchema) has no null types and carries WithSchema's
// additions; Run validates against the schema derived from In alone, so
// those additions are the tool's own code to enforce.
func New[In, Out any](name, description string, fn func(context.Context, In, Env) (Out, error), opts ...Option) Tool {
	cfg := config{}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	schema, err := jsonschema.For[In](nil)
	if err != nil {
		panic(fmt.Sprintf("tool: %s: input schema: %v", name, err))
	}
	resolved, err := schema.Resolve(nil)
	if err != nil {
		panic(fmt.Sprintf("tool: %s: resolve input schema: %v", name, err))
	}
	published, err := jsonschema.For[In](nil)
	if err != nil {
		panic(fmt.Sprintf("tool: %s: input schema: %v", name, err))
	}
	nonNull(published)
	if cfg.schema != nil {
		cfg.schema(published)
	}
	if _, err := published.Resolve(nil); err != nil {
		panic(fmt.Sprintf("tool: %s: resolve published schema: %v", name, err))
	}
	raw, err := jsonx.Marshal(published)
	if err != nil {
		panic(fmt.Sprintf("tool: %s: encode input schema: %v", name, err))
	}
	return &generic[In, Out]{
		name:        name,
		description: description,
		fn:          fn,
		cfg:         cfg,
		schema:      raw,
		resolved:    resolved,
	}
}

// nonNull drops the "null" that jsonschema-go adds to the type of a slice
// or a pointer, here and in every nested property and item: a model is
// never told an argument may be null (0012-MADR D2 rule 5).
func nonNull(s *jsonschema.Schema) {
	if s == nil {
		return
	}
	if len(s.Types) == 2 && s.Types[0] == "null" {
		s.Type, s.Types = s.Types[1], nil
	}
	for _, p := range s.Properties {
		nonNull(p)
	}
	nonNull(s.Items)
}
