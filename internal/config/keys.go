package config

import "strings"

// Kind is a key's value type.
type Kind int

// The kinds. Enum, Path and Command are strings with a rule.
const (
	KindString Kind = iota
	KindBool
	KindInt
	KindEnum
	KindPath    // ~ is the home directory; sessionDir must be absolute
	KindCommand // a command line, split as the editor chain splits one
	KindRules   // permission rules, a list joined across layers (0005-PLAN F6-2)
	KindList    // a list of non-empty strings a later layer replaces whole (0076-MADR R306)
)

// Scope says which files may set a key.
type Scope int

// The scopes (0018-MADR D6).
const (
	ScopeAny        Scope = iota
	ScopeGlobalOnly       // never from a project's settings.yaml
)

// Read says when a key is resolved (0018-MADR D16). Zero, in
// Options.Read, is both.
type Read int

// The reads.
const (
	ReadSession Read = 1 + iota // when a session starts, with its project
	ReadProcess                 // once, at process start
)

// Key is one setting: its dotted path, kind, default as the template shows
// it, allowed values, least and greatest value, scope, read, and the
// schema's description. A Max of 0 is no greatest value.
type Key struct {
	Path    string
	Kind    Kind
	Default string
	Enum    []string
	Min     int64
	Max     int64
	Scope   Scope
	Read    Read
	Doc     string
}

// boolTrue and boolFalse are a bool key's values, as the template writes
// them.
const (
	boolTrue  = "true"
	boolFalse = "false"
)

// pathSessionDir is the one path key that must be absolute.
const pathSessionDir = "sessionDir"

// pathSmallModel is the small model, provider/id (0005-PLAN F5-5).
const pathSmallModel = "smallModel"

// The minion keys a check of their own reads (0076-MADR R305, R308 to R310).
const (
	pathBudget          = "subagents.budget"
	pathMinionModel     = "subagents.model"
	pathMinionModels    = "subagents.models"
	pathWorktreeRoot    = "subagents.worktree.root"
	pathWorktreeInclude = "subagents.worktree.include"
)

// queueModes are steeringMode's and followUpMode's values, the default
// first.
var queueModes = []string{"one-at-a-time", "all"}

// levelDefault is the thinking level that sends no reasoning setting, so
// the service decides: defaultThinkingLevel's default (0074-MADR R25).
const levelDefault = "default"

// thinkingLevels are defaultThinkingLevel's values, its default first.
var thinkingLevels = []string{levelDefault, "off", "minimal", "low", "medium", "high", "xhigh", "max"}

// Keys are 0018-MADR D14's thirteen, 0019-MADR D15's defaultProvider,
// 0021-MADR D3's cacheRetention, 0005-PLAN F4-2c's defaultModel, F5-1's
// retry keys, F5-2's compaction keys, F5-5's smallModel, F6-1's
// defaultProjectTrust, F6-2's permissions.rules, 0022-PLAN P3's
// personality keys, 0036-PLAN P7's images.autoResize, 0072-MADR D11's
// two modelData keys and 0076-MADR R35's and R230's fifteen subagents
// keys, in the template's order. Every other part of the package reads them; a key added here
// without its template block, schema or Settings field fails the package's
// tests.
var Keys = []Key{
	{Path: "defaultProvider", Kind: KindEnum, Enum: []string{"", "gemini", "openai", "claude", "grok", "opencode-zen", "opencode-go", "huggingface", "kilo", "together"},
		Read: ReadProcess, Doc: "The provider gobble uses, with its first model; it needs a credential, from any source gobble auth status lists. Empty takes the first provider, in this order, with a credential."},
	{Path: "defaultModel", Kind: KindString, Read: ReadProcess,
		Doc: "The model a new session starts with, of defaultProvider's, its id exactly. Empty takes the provider's first listed model; without defaultProvider it is ignored."},
	{Path: pathSmallModel, Kind: KindString, Scope: ScopeGlobalOnly, Read: ReadProcess,
		Doc: "The model, as provider/id, that names a new session from its first prompt; empty names none. It is sent that prompt."},
	{Path: "cacheRetention", Kind: KindEnum, Default: "short", Enum: []string{"none", "short", "long"},
		Read: ReadSession, Doc: "How long the model service keeps a session's prompt cached: none, short (five minutes on Anthropic's models) or long (an hour)."},
	{Path: "defaultThinkingLevel", Kind: KindEnum, Default: thinkingLevels[0], Enum: thinkingLevels,
		Read: ReadSession, Doc: "The thinking level a new session starts with; default sends no reasoning setting, so the service decides."},
	{Path: "steeringMode", Kind: KindEnum, Default: queueModes[0], Enum: queueModes,
		Read: ReadSession, Doc: "How steering messages queued while a turn runs reach the model: one before each model call, or all at once."},
	{Path: "followUpMode", Kind: KindEnum, Default: queueModes[0], Enum: queueModes,
		Read: ReadSession, Doc: "How follow-up messages queued while a turn runs reach the model: one at a time, or all at once."},
	{Path: pathSessionDir, Kind: KindPath, Scope: ScopeGlobalOnly, Read: ReadProcess,
		Doc: "The directory session files are kept in, flat, as --session-dir keeps them. Empty keeps them in gobble's data directory, by working directory."},
	{Path: "defaultProjectTrust", Kind: KindEnum, Default: "ask", Enum: []string{"ask", "always", "never"}, Scope: ScopeGlobalOnly, Read: ReadProcess,
		Doc: "Whether a project with no saved decision is trusted: ask (gobble's terminal asks; anywhere else it is not trusted), always, or never."},
	{Path: pathPermissionRules, Kind: KindRules, Default: "[]", Read: ReadSession,
		Doc: "The permission rules, in order: each allow, ask or deny of a tool, or of a tool and a pattern in parentheses. The last that matches a call decides; with none, a read-only built-in tool runs and every other call asks."},
	{Path: "permissions.allowBypass", Kind: KindBool, Default: boolFalse, Scope: ScopeGlobalOnly, Read: ReadSession,
		Doc: "Whether the bypass mode is offered, which answers every question but gobble's own limits; a project's file cannot set it."},
	{Path: "personality", Kind: KindString, Default: "dry", Scope: ScopeGlobalOnly, Read: ReadSession,
		Doc: "The personality gobble speaks in: boring (also plain or normal), dry, snarky, bombastic, or one of your own under personalities/ in this directory."},
	{Path: "bombasticAccepted", Kind: KindBool, Default: boolFalse, Scope: ScopeGlobalOnly, Read: ReadSession,
		Doc: "Whether you have agreed to bombastic, which insults you; gobble asks once, and sets this when you agree."},
	{Path: "compaction.enabled", Kind: KindBool, Default: boolTrue, Read: ReadSession,
		Doc: "Whether gobble compacts the conversation on its own: before a model call once it nears the model's window, and once when the model says it is over it."},
	{Path: "compaction.reserveTokens", Kind: KindInt, Default: "16384", Min: 1, Read: ReadSession,
		Doc: "The room, in tokens, kept free in the model's window: the conversation is compacted once it is over the window less this. It also bounds the room a model call has for its reply: each turn and summary asks for the model's output limit, held to the room the window leaves."},
	{Path: "compaction.keepRecentTokens", Kind: KindInt, Default: "20000", Min: 1, Read: ReadSession,
		Doc: "The recent conversation, in tokens, that a compaction keeps word for word."},
	{Path: "compaction.thresholdPercent", Kind: KindInt, Default: "0", Min: 0, Max: 100, Read: ReadSession,
		Doc: "Compacts sooner, once the conversation reaches this percentage of the model's window; 0 is off."},
	{Path: "compaction.thresholdTokens", Kind: KindInt, Default: "0", Min: 0, Read: ReadSession,
		Doc: "Compacts sooner, once the conversation reaches this many tokens, whatever the model's window; 0 is off."},
	{Path: "retry.enabled", Kind: KindBool, Default: boolTrue, Read: ReadSession,
		Doc: "Whether a failed model call is retried: the provider's retries, the wait for the network, and an empty reply's two more runs."},
	{Path: "retry.maxRetries", Kind: KindInt, Default: "3", Min: 0, Read: ReadSession,
		Doc: "How many times the provider retries a failed call."},
	{Path: "retry.baseDelayMs", Kind: KindInt, Default: "2000", Min: 1, Read: ReadSession,
		Doc: "The provider's first wait before a retry, in milliseconds; each later wait doubles."},
	{Path: "retry.maxDelayMs", Kind: KindInt, Default: "60000", Min: 1, Read: ReadSession,
		Doc: "The longest wait before a retry, in milliseconds; a service asking for longer is not retried."},
	{Path: "retry.offlineWaitMs", Kind: KindInt, Default: "300000", Min: 0, Read: ReadSession,
		Doc: "How long, in milliseconds, a turn waits for the network to come back; 0 does not wait, and a call that fails offline before its reply ends the turn. A reply cut offline is still sent again after the retry delay (retry.retryAfterCut)."},
	{Path: "retry.retryAfterCut", Kind: KindBool, Default: boolTrue, Read: ReadSession,
		Doc: "Whether a model call cut by a dropped connection, an idle timeout or a server error after its reply began is sent again from the start, at most 3 times in a row; the cut part stays in the session as a failed attempt."},
	{Path: "subagents.enabled", Kind: KindBool, Default: boolFalse, Read: ReadSession,
		Doc: "Whether the main agent may start minions, sessions of their own on any configured model; true offers the minion tool, false offers none."},
	{Path: pathMinionModel, Kind: KindString, Read: ReadSession,
		Doc: "The provider/model or class (cheap, standard or strong) a minion runs on when neither its call nor its agent names one; empty takes the main agent's."},
	{Path: pathMinionModels, Kind: KindList, Default: "[]", Read: ReadSession,
		Doc: "The provider/model patterns a minion may run on, such as openai/*; empty allows every model gobble can use. A project's list narrows this one, never widens it."},
	{Path: "subagents.maxConcurrent", Kind: KindInt, Default: "4", Min: 0, Scope: ScopeGlobalOnly, Read: ReadProcess,
		Doc: "How many minions run at once at each level, and how many more may wait; 0 is 1."},
	{Path: "subagents.maxDepth", Kind: KindInt, Default: "2", Min: 1, Max: 2, Scope: ScopeGlobalOnly, Read: ReadProcess,
		Doc: "How deep minions nest: 1, the main agent's own, or 2, which lets them start their own."},
	{Path: "subagents.maxToolCalls", Kind: KindInt, Default: "50", Min: 1, Scope: ScopeGlobalOnly, Read: ReadSession,
		Doc: "How many tool calls one task run may make; at the bound the minion writes its report."},
	{Path: pathBudget, Kind: KindString, Default: "0", Scope: ScopeGlobalOnly, Read: ReadSession,
		Doc: "US dollars of minion spend after which this session starts no new minion, such as 5 or 5.50; 0 is off."},
	{Path: "subagents.isolation", Kind: KindEnum, Default: "auto", Enum: []string{"auto", "worktree", "shared"}, Read: ReadSession,
		Doc: "auto gives a writing minion its own git worktree when another writer may run beside it; shared never does. Not built yet: gobble reads it and does nothing with it, and a value other than this default warns once."},
	{Path: pathWorktreeRoot, Kind: KindPath, Scope: ScopeGlobalOnly, Read: ReadSession,
		Doc: "Where minions' worktrees go, an absolute path outside the repository, or one starting with ~; empty is gobble's state directory. Not built yet: gobble reads it and does nothing with it, and a value other than this default warns once."},
	{Path: pathWorktreeInclude, Kind: KindList, Default: "[]", Read: ReadSession,
		Doc: "Globs of ignored files to copy into a minion's worktree, such as .env. Not built yet: gobble reads it and does nothing with it, and a value other than this default warns once."},
	{Path: "subagents.worktree.keepDays", Kind: KindInt, Default: "7", Min: 0, Read: ReadSession,
		Doc: "Days a finished worktree's snapshot is kept. Not built yet: gobble reads it and does nothing with it, and a value other than this default warns once."},
	{Path: "subagents.lockWaitMs", Kind: KindInt, Default: "120000", Min: 0, Read: ReadSession,
		Doc: "How long, in milliseconds, a minion waits for a lockfile, generator or git lock another session holds; 0 refuses at once. Not built yet: gobble reads it and does nothing with it, and a value other than this default warns once."},
	{Path: "subagents.resources", Kind: KindList, Default: "[]", Read: ReadSession,
		Doc: "Names of more locks minions take one at a time, such as a database. Not built yet: gobble reads it and does nothing with it, and a value other than this default warns once."},
	{Path: "subagents.tasks.max", Kind: KindInt, Default: "40", Min: 1, Scope: ScopeGlobalOnly, Read: ReadSession,
		Doc: "The most tasks a session's task board may hold, finished ones included. Not built yet: gobble reads it and does nothing with it, and a value other than this default warns once."},
	{Path: "subagents.tasks.perMinion", Kind: KindInt, Default: "5", Min: 1, Scope: ScopeGlobalOnly, Read: ReadSession,
		Doc: "How many tasks one minion takes before it ends. Not built yet: gobble reads it and does nothing with it, and a value other than this default warns once."},
	{Path: "shellPath", Kind: KindPath, Scope: ScopeGlobalOnly, Read: ReadProcess,
		Doc: "The bash the bash tool runs. Empty finds one: Git's bash on Windows, bash on PATH elsewhere."},
	{Path: "shellCommandPrefix", Kind: KindString, Scope: ScopeGlobalOnly, Read: ReadProcess,
		Doc: "A line run before every bash command, such as \"set -euo pipefail\"."},
	{Path: "tools.bash.useClientTerminal", Kind: KindBool, Default: boolFalse, Read: ReadProcess,
		Doc: "Whether bash runs in the ACP client's terminal when the client offers one."},
	{Path: "tools.bash.maxTimeoutMs", Kind: KindInt, Default: "600000", Min: 1, Read: ReadProcess,
		Doc: "The longest timeout, in milliseconds, a bash command may ask for."},
	{Path: "mcp.startupWaitMs", Kind: KindInt, Default: "10000", Min: 1, Read: ReadSession,
		Doc: "How long, in milliseconds, the first prompt waits for MCP servers to connect."},
	{Path: "mcp.stopGraceMs", Kind: KindInt, Default: "500", Min: 1, Read: ReadSession,
		Doc: "How long, in milliseconds, a stdio MCP server has to exit once its input closes."},
	{Path: "mcp.stopTimeoutMs", Kind: KindInt, Default: "2000", Min: 1, Read: ReadSession,
		Doc: "How long, in milliseconds, after the grace before a stdio MCP server is killed."},
	{Path: "images.autoResize", Kind: KindBool, Default: boolTrue, Read: ReadSession,
		Doc: "Whether an image is resized before it is sent: at most 2000 by 2000 pixels and 4.5 MB of base64, as PNG or JPEG. Off sends an image unchanged when it is within that size, and a note when it is not."},
	{Path: "modelData.refreshHours", Kind: KindInt, Default: "24", Min: 0, Max: 8760, Scope: ScopeGlobalOnly, Read: ReadProcess,
		Doc: "How old, in hours, gobble's copy of models.dev's model data may grow before a model call or a models command downloads it again, in the background; 0 never downloads it on its own, and gobble models refresh still does."},
	{Path: "modelData.warnDays", Kind: KindInt, Default: "7", Min: 0, Max: 3650, Scope: ScopeGlobalOnly, Read: ReadProcess,
		Doc: "How old, in days, the model data may grow before a run warns, once, that it is old; 0 never warns."},
	{Path: "externalEditor", Kind: KindCommand, Read: ReadProcess,
		Doc: "The editor /edit and gobble config edit open. GOBBLE_EDITOR wins over it; it wins over VISUAL and EDITOR."},
}

// KeyOf is the key at path.
func KeyOf(path string) (Key, bool) {
	for _, k := range Keys {
		if k.Path == path {
			return k, true
		}
	}
	return Key{}, false
}

// isGroup reports whether path is a mapping that holds keys, such as
// "tools" or "tools.bash".
func isGroup(path string) bool {
	for _, k := range Keys {
		if strings.HasPrefix(k.Path, path+".") {
			return true
		}
	}
	return false
}
