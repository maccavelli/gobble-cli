package acpext

// MetaMinion is MinionMeta's member of _meta.gobble.
const MetaMinion = "minion"

// MinionMeta is _meta.gobble.minion: on each subagent_update gobble sends a
// client that advertised subagents, on a question a minion asks a client
// that did not, and on the parent's minion call while the minion waits for
// a slot (gobble-cli 0076-MADR R63, R106, R196, R268). Session is the
// minion's session id; Model is provider/model; Depth is 1 for the main
// agent's minion and 2 for a minion's own; ParentSession is the session that
// started it. Workspace is where it works, when gobble has placed it, and
// Queued is set while it waits for a slot and has not been announced.
type MinionMeta struct {
	Session       string     `json:"session"`
	Agent         string     `json:"agent"`
	Description   string     `json:"description"`
	Model         string     `json:"model"`
	Depth         int        `json:"depth"`
	ParentSession string     `json:"parentSession"`
	Workspace     *Workspace `json:"workspace,omitzero"`
	Queued        bool       `json:"queued,omitzero"`
}

// Workspace is where a minion works: Kind shared or worktree, and a
// worktree's absolute Path and its snapshot Ref, never a branch (gobble-cli
// 0076-MADR R196, R260).
type Workspace struct {
	Kind string `json:"kind"`
	Path string `json:"path,omitzero"`
	Ref  string `json:"ref,omitzero"`
}

// MinionTotals is SessionStats.Minions: the session's finished minion runs,
// each counted once, and their cost, which includes their own minions'.
// Estimated is set when a run's cost was estimated (gobble-cli 0076-MADR
// R68, R70, R225). Cost is the sum of the roll-ups' known costs, as the
// session's cost and usage_update are, and no file is read for it; it can
// differ from the first line of gobble's /usage minions block, which sums the
// block's lines: a minion on a priced model with $0.200 of its own and an
// unpriced child reads "$0.200, cost partly unknown" there, and Cost 0 with
// Estimated true here (0076-MADR R392).
type MinionTotals struct {
	Count     int     `json:"count"`
	Cost      float64 `json:"cost"`
	Estimated bool    `json:"estimated,omitzero"`
}

// HeldOutcome is _meta.gobble.heldOutcome on a prompt response sent
// cancelled while it was held for minions: what the turn had ended with, a
// stop reason or an error (gobble-cli 0076-MADR R147).
type HeldOutcome struct {
	StopReason string     `json:"stopReason,omitzero"`
	Error      *ErrorData `json:"error,omitzero"`
}

// MinionError is _meta.gobble.error on a minion's idle state whose stop
// reason is error. It holds the same code and message as the state's own
// error object, for gobble's own UI (gobble-cli 0076-MADR R149, R287).
type MinionError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// TurnWaiting is MethodTurnWaiting's params: whether a session's turn only
// waits on its minions (gobble-cli 0076-MADR R143).
type TurnWaiting struct {
	SessionID string `json:"sessionId"`
	Waiting   bool   `json:"waiting"`
}

// CancelMinion is MethodCancelMinion's params: cancel Minion, a minion that
// SessionID started, which still waits for a slot and was never announced
// (gobble-cli 0076-MADR R280).
type CancelMinion struct {
	SessionID string `json:"sessionId"`
	Minion    string `json:"minion"`
}
