// Package subagent is gobble's minions: sub-agents the main agent starts
// through the minion tool, each a gobble session of its own on any
// configured model, which works on one task beside it and reports back
// (0076-MADR).
// Stability: experimental
//
// It is a core package: it imports llm (llm/catalog for thinking levels),
// tool, google/jsonschema-go (the minion tool's schema, as tool.WithSchema
// takes it) and the standard library, and nothing of ACP, MCP or a provider
// SDK. It holds what a minion is and
// how one is chosen, with no engine: a definition (Spec) and a call
// (Request), the model a minion runs on (Resolve, by the call, then the
// definition, then subagents.model, then the parent's), the pools that
// bound how many run at once (Pool, with RS7's held places), the built-in
// agents general and explore, the minion tool's schema and description
// (NewTool), and a report's text (Report). acpserver runs minions as
// in-process tasks, through Runner, with no ACP connection of their own
// (0089-MADR K3).
//
// It also holds the lifecycle core of 0089-MADR, which acpserver runs every
// minion on: a run's states and the pure transition function (State, Input,
// Next), its one stop signal (StopSignal, with its ranked Cause), and Tree,
// one root session's runs behind one fence: Admit with its Guard, Stop,
// Shutdown, BeginTurn and EndTurn, Wait, the budget's check (CheckBudget)
// and the drain hook. The run's owner, which lives in acpserver, makes a
// tree with NewRunTree and a TreeConfig (with test Hooks), moves its run
// with Tree.Move, which also makes a replacement's held place ready or gives
// it back and never ends a run, ends it with Tree.End, which keeps its spend
// in the budget, and reports its spend with Tree.SetSpent, which refuses a
// negative, NaN or infinite one; a place is given back once at most;
// Pool.Waiters is a level's queued count. A run is stopped only through its
// node's signal, never by a context's end; a close abandons a run past its
// one deadline, and a later live prompt reconciles its end from the log.
//
// The minion tool is hidden until the coordinator section is built
// (0076-MADR R142); until the runner lands, a call that passes every check
// is refused, "running a minion is not built yet" (R298).
package subagent
