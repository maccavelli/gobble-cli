package subagent

import (
	"context"

	"github.com/maccavelli/gobble-cli/llm"
	"github.com/maccavelli/gobble-cli/tool"
)

// Spec is one minion definition: a built-in, or a Markdown file's
// frontmatter and body (0076-MADR "Definitions").
type Spec struct {
	Name, Description string
	Prompt            string   // the body: the minion's own instructions
	Model             string   // "provider/model", a bare id, a Claude alias, "inherit", or ""
	Thinking          string   // a gobble level; Claude's effort maps to it
	Tools             []string // allowlist of tool names; nil = every tool the parent can give
	DisallowedTools   []string // removed first
	Mode              string   // a permission-mode ceiling: "", "plan", "default", "accept-edits"
	OmitContext       bool     // skip AGENTS.md and kin (Claude's omitClaudeMd)
	Source            Source   // built-in, user or project, and the file
	Ignored           []string // frontmatter keys read but not supported, warned once
	Isolation         string   // "auto" (""), "worktree" or "shared" (R168)
	Paths             []string // globs of the files a writing minion changes (R168)

	// small marks the built-in explore, which runs on Defaults.Small when
	// it is set, usable and allowed (R44, R292).
	small bool
}

// Source is where a definition came from (R293). Kind is "built-in",
// "user" or "project"; Path is the definition's file, empty for a
// built-in.
type Source struct {
	Kind, Path string
}

// Request is one minion call's arguments.
type Request struct {
	Agent, Description, Prompt, Model, Thinking string
	Background                                  *bool  // nil is true (O7)
	Resume                                      string // a minion session of this session
	Isolation                                   string // "auto", "worktree" or "shared" (R231)
	Paths                                       []string
	Tasks                                       bool
	Schema                                      map[string]any
}

// Ref names a model on a provider.
type Ref struct{ Provider, Model string }

// Choice is a model the run can build now, with what the listing shows.
// Tools is false for a model that cannot call tools, which can never run
// a minion but is listed so Resolve can say so (R291). Levels are in
// catalog.Levels' order, "default" first, so a minion given no level runs
// at the model's default (R11).
type Choice struct {
	Ref               Ref
	Window, MaxOutput int
	Cost              llm.ModelCost
	Priced            bool
	Levels            []string
	Parent            bool // the asking session's own model
	Tools             bool // the model can call tools
}

// Defaults are the sources below the call and the definition.
type Defaults struct {
	Setting string   // subagents.model
	Allowed []string // subagents.models globs; empty allows every usable model
	// ProjectAllowed are a trusted project's subagents.models, which narrow
	// Allowed and never widen it: a model must match both; empty narrows
	// nothing (R308, R343).
	ProjectAllowed []string
	Parent         Ref // the asking session's provider and model
	ParentThinking string
	// States are every configured provider, usable or not, models.json's
	// own included, by id, each with its state in gobble's words, such as
	// "no credential": R7's refusal quotes it (R290), and each counts as a
	// known provider in a name's prefix (R300, R303). A provider with no
	// choice and no state is not configured.
	States map[string]string
	// Small is smallModel, provider/model, which the built-in explore
	// runs on when it is usable and allowed (R292).
	Small string
}

// Resolved is the minion's model and level, and the source that chose
// it: "call", "definition", "setting" or "parent". A definition's or the
// setting's value that cannot be used falls through silently; the caller
// warns, seeing the source (R294).
type Resolved struct {
	Ref      Ref
	Thinking string
	Source   string
}

// Job is one minion run.
type Job struct {
	Root, Parent, ParentCall string
	Depth                    int // 1 or 2 (O10)
	Spec                     Spec
	Request                  Request
	Model                    Resolved
	Tools                    []string // the resolved tool names
	Mode                     string   // the resolved ceiling
	// Background says the call returns at once: the run's report reaches the
	// parent through its Inbox, as Report builds it, when the minion ends
	// (0076-MADR R25, R413). A foreground job's report is its call's result.
	Background bool
	// Report is the text of an outcome's report, R24's, as the tool frames it
	// for the model; a background run's runner calls it at the run's end.
	Report func(Outcome) string
}

// Status is how a minion ended: "completed", "failed", "cancelled",
// "limited" or "interrupted".
type Status string

// Outcome is a finished minion.
type Outcome struct {
	Session          string
	Status           Status
	Text             string
	Turns, ToolCalls int
	Usage            llm.Usage
	Cost             float64
	CostKnown        bool
	Touched          []string // files its tool calls changed
	Err              error
}

// Run is a started minion.
type Run interface {
	Session() string
	Done() <-chan struct{}
	Outcome() Outcome // valid once Done is closed
	Cancel()
}

// Runner starts minions. acpserver implements it with in-process tasks, one
// owner goroutine per run in its root's Tree, with no wire (0089-MADR K3,
// BR61c); a test runner, an external-ACP runner and an A2A runner can
// implement it later.
type Runner interface {
	// Start starts job's minion. It chooses the minion's session id at once,
	// so a background call can name it before a pool slot is free (R124),
	// admits the run into its root's Tree and writes the parent's spawn entry
	// at that id (R415, 0089-MADR A rows); the run's goroutine takes its slot,
	// opens its session and runs its turn, and a background run's end is its
	// report (R25, R425). A run ends only by its own turn or by a stop path
	// that closes its node's stop signal (Tree.Stop, Tree.Shutdown): no
	// context's end decides it (MR1, MR14). A run whose start fails after
	// Start returned ends failed at once, with a report (R424).
	Start(ctx context.Context, job Job, progress func(tool.Progress)) (Run, error)
	// Usable is every model of every usable provider, those that cannot
	// call tools included, with Tools false (R291).
	Usable(ctx context.Context) []Choice
}
