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
// bound how many run at once at each level (Pool, Tree), the built-in
// agents general and explore, the minion tool's schema and description
// (NewTool), and a report's text (Report). acpserver runs minions over an
// in-process ACP connection, through Runner.
//
// The minion tool is hidden until the coordinator section is built
// (0076-MADR R142); until the runner lands, a call that passes every check
// is refused, "running a minion is not built yet" (R298).
package subagent
