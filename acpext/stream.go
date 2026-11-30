package acpext

// ClientCapabilitiesMeta is initialize's clientCapabilities._meta.gobble. Each member is decoded on its own.
type ClientCapabilitiesMeta struct {
	ToolOutputAppend bool `json:"toolOutputAppend,omitzero"`
	Coalesce         bool `json:"coalesce,omitzero"`
}

// CoalesceWindow is gobble's coalescing window: an upper bound per session and kind, full chunks exempt.
type CoalesceWindow struct {
	MaxDelayMs int64 `json:"maxDelayMs"`
	MaxBytes   int64 `json:"maxBytes"`
}

// ToolOutputMeta is the _meta.gobble of a tool_call_update that appends a running call's output.
type ToolOutputMeta struct {
	Append  string         `json:"append"`
	Offset  int64          `json:"offset"`
	Stopped ToolOutputStop `json:"stopped,omitzero"`
}

// ToolOutputStop is why a call's live output ended before its terminal update. The set is open.
type ToolOutputStop string

// The stops (gobble-cli 0081-MADR D10).
const (
	ToolOutputStopLimit     ToolOutputStop = "limit"
	ToolOutputStopBinary    ToolOutputStop = "binary"
	ToolOutputStopCancelled ToolOutputStop = "cancelled"
)
