package llm

import (
	"context"
	"iter"
	"time"

	"encoding/json/jsontext"
)

// Provider is the agent-facing model contract.
// Implementations live outside this phase. Stream yields a sealed Event
// and a terminal error. Cancel the context to stop.
type Provider interface {
	ID() string
	Capabilities() Capabilities
	Stream(ctx context.Context, req *Request) iter.Seq2[Event, error]
}

// Prober is a Provider that can tell whether its service is reachable
// again: Probe connects to the service's host, and returns nil when it
// answers. It sends no request (0005-PLAN F5-1).
type Prober interface {
	Probe(ctx context.Context) error
}

// Retry is a session's retry settings (0005-PLAN F5-1): the provider's
// retries, the wait for the network and an empty reply's further runs.
// Off turns all of them off.
type Retry struct {
	Off bool
	// MaxRetries, BaseDelay and MaxDelay are the provider's retries:
	// how many, the first wait, which doubles, and the longest wait.
	MaxRetries          int
	BaseDelay, MaxDelay time.Duration
	// OfflineWait bounds a turn's wait for the network; zero does not wait.
	OfflineWait time.Duration
	// AfterCut sends a model call cut by a dropped connection, an idle
	// timeout or a server error after its reply began again from the start,
	// at most three times in a row, after BaseDelay doubled at each, up to
	// MaxDelay, or the wait for the network; Off turns it off too
	// (retry.retryAfterCut, 0070-MADR D12).
	AfterCut bool
}

// DefaultRetry is Pi's three retries from two seconds, capped at a minute,
// a five-minute wait for the network, and a call cut after its reply began
// sent again (0070-MADR D12 (f)).
var DefaultRetry = Retry{MaxRetries: 3, BaseDelay: 2 * time.Second, MaxDelay: 60 * time.Second, OfflineWait: 5 * time.Minute,
	AfterCut: true}

// Capabilities says what this process can actually send.
// ImageInput is true when the provider accepts an image (0036-MADR D7).
// NativeStreaming is true where the provider streams natively, which the SDK's retry now passes on (0031-MADR D2).
type Capabilities struct {
	ImageInput      bool `json:"imageInput,omitzero"`
	NativeStreaming bool `json:"nativeStreaming,omitzero"`
}

// CacheRetention asks the model service to cache a request's prompt, and
// for how long (0021-MADR D1). CacheNone asks for nothing; CacheShort is
// the service's short lifetime, five minutes on Anthropic; CacheLong its
// longest, an hour on Anthropic, and CacheShort's where it has one. The
// values are go-llmprovider-sdk's.
type CacheRetention string

// The retentions.
const (
	CacheNone  CacheRetention = ""
	CacheShort CacheRetention = "short"
	CacheLong  CacheRetention = "long"
)

// Request is one model call.
// Tools is a JSON array of tool specs. This package does not interpret it.
type Request struct {
	Model    string         `json:"model,omitzero"`
	Messages []Message      `json:"messages,omitzero"`
	Tools    jsontext.Value `json:"tools,omitzero"`
	// Deferred are the specs of the deferred tools this request may load,
	// loaded or not, in Tools' encoding, and Search is the name in Tools of
	// the search that loads them. Tools stays what a provider without
	// deferral sends: the direct tools, the search, then each loaded tool. A
	// provider that reads neither field sends Tools as before (0012-MADR D16).
	Deferred jsontext.Value `json:"deferred,omitzero"`
	Search   string         `json:"search,omitzero"`
	Thinking string         `json:"thinking,omitzero"`
	// Efforts are the effort levels the model's facts list, its merged
	// Model.Efforts; nil lists no efforts. A provider sends off and
	// minimal as the model's own none and minimal only where they are listed,
	// and as before elsewhere (0074-MADR R18, R22).
	Efforts []string `json:"efforts,omitzero"`
	// Cache asks the service to cache the prompt; CacheNone asks for nothing.
	Cache CacheRetention `json:"cache,omitzero"`
	// MaxTokens caps the reply's tokens, reasoning included; zero is the
	// provider's default (0005-PLAN F5-2). gobble names one on every turn
	// and summary (0071-MADR D1, D6).
	MaxTokens int `json:"maxTokens,omitzero"`
	// ToolChoice is "none" when the reply may call no tool though Tools are
	// declared, as a minion's closing call at its tool-call limit sends them;
	// empty leaves the choice to the model (0089-MADR H5, PR2).
	ToolChoice string `json:"toolChoice,omitzero"`
}

// Role is the author of a message.
type Role string

const (
	// RoleSystem is the system prompt.
	RoleSystem Role = "system"
	// RoleUser is the end user.
	RoleUser Role = "user"
	// RoleAssistant is the model.
	RoleAssistant Role = "assistant"
	// RoleTool is a tool result.
	RoleTool Role = "tool"
)

// Message is one turn in a Request.
type Message struct {
	Role    Role      `json:"role"`
	Content []Content `json:"content,omitzero"`
	// Origin is the provider and model that wrote an assistant message,
	// and whether its turn failed, so a request to another model replays it
	// without that model's data (0025-MADR D2). Zero is unknown.
	Origin Origin `json:"origin,omitzero"`
}

// Origin is where an assistant message came from (0025-MADR D2).
type Origin struct {
	// Provider and Model are gobble's provider id and the model's id.
	Provider string `json:"provider,omitzero"`
	Model    string `json:"model,omitzero"`
	// Failed reports a turn that ended in an error or was aborted, which is
	// not replayed.
	Failed bool `json:"failed,omitzero"`
}

// Content is one block inside a Message. Type is one of the Content*
// constants. An image's MediaType and Data are sent when the provider
// accepts images (0036-MADR D7).
//
// A tool call is a ContentToolCall block in an assistant message: ToolCallID,
// ToolName and ToolArgs (the arguments as JSON text), with any provider
// signature in ProviderData. Its result is a ContentToolResult block in a
// RoleTool message: ToolCallID, the output in Text, and IsError; a result
// that loaded deferred tools names them in Loads, in load order
// (0012-MADR D16).
type Content struct {
	Type         string         `json:"type"`
	Text         string         `json:"text,omitzero"`
	MediaType    string         `json:"mediaType,omitzero"`
	Data         []byte         `json:"data,omitzero"`
	ProviderData jsontext.Value `json:"providerData,omitzero"`
	ToolCallID   string         `json:"toolCallId,omitzero"`
	ToolName     string         `json:"toolName,omitzero"`
	ToolArgs     string         `json:"toolArgs,omitzero"`
	IsError      bool           `json:"isError,omitzero"`
	Loads        []string       `json:"loads,omitzero"`
}

// Content types.
const (
	ContentText       = "text"
	ContentImage      = "image"
	ContentThinking   = "thinking"
	ContentToolCall   = "tool_call"
	ContentToolResult = "tool_result"
)

// Model is a catalog row the facade can name.
// llm/provider fills it from the catalog (0005-PLAN F4-2a).
type Model struct {
	Provider string `json:"provider,omitzero"`
	ID       string `json:"id"`
	Name     string `json:"name,omitzero"`
	// ContextWindow and MaxTokens are the model's window and output cap, in
	// tokens; 0 is unknown.
	ContextWindow int `json:"contextWindow,omitzero"`
	MaxTokens     int `json:"maxTokens,omitzero"`
	// MaxTokensFrom is where MaxTokens came from: models.json's maxTokens
	// (CapUser), Pi's default for a model models.json defines without one
	// (CapAssumed), or the catalog. Zero is CapCatalog when MaxTokens is
	// known (0071-MADR D1).
	MaxTokensFrom CapSource `json:"-"`
	// Input are the modalities the model reads, such as text and image.
	Input []string `json:"input,omitzero"`
	// Reasoning reports whether the model reasons, when ReasoningKnown;
	// Efforts are the effort levels its source lists, in the source's names.
	Reasoning      bool     `json:"reasoning,omitzero"`
	ReasoningKnown bool     `json:"-"`
	Efforts        []string `json:"efforts,omitzero"`
	// LevelMap are the thinking levels models.json turns on (true) or off
	// (false) over Efforts' (0005-PLAN F4-2b).
	LevelMap map[string]bool `json:"levelMap,omitzero"`
	// Cost is the model's price, when Priced.
	Cost   ModelCost `json:"cost,omitzero"`
	Priced bool      `json:"-"`
	// Limits are the model's limits with each one's source, as
	// go-llmprovider-sdk's catalog reads them; MaxTokens is Limits.Output's
	// chosen value and ContextWindow Limits.Window's, else Limits.Input's
	// (0066-MADR D4, as amended 2026-11-25; 0071-MADR P17). Zero when the
	// catalog was not read for them.
	Limits Limits `json:"-"`
}

// Limits are one model's limits on one provider, each with its source
// (0066-MADR D4; 0071-MADR P17).
type Limits struct {
	// Output is the most a call's output-limit field may carry.
	Output LimitFact
	// StreamedOutput is Output for a streamed call, which may differ when a
	// service stated another cap for one; gobble streams, so a turn reads
	// it.
	StreamedOutput LimitFact
	// Window is input plus output; Input the input limit where a source
	// states it apart from the window (Claude, Gemini).
	Window LimitFact
	Input  LimitFact
	// Required reports whether the model's wire requires an output limit.
	Required bool
}

// LimitFact is one limit: the chosen value and its source, and each other
// source's statement in Others, by rank (0066-MADR D4).
type LimitFact struct {
	// Tokens is the chosen value; 0 when not Known.
	Tokens int
	// Known reports whether a source states the limit.
	Known bool
	// Conflicting reports that two sources state different values, or that
	// the output was held to the window or to a cap a service stated.
	Conflicting bool
	// Source names the chosen value's source, as the SDK names it, such as
	// "listing:claude", "models.json" or "models.dev".
	Source string
	// Stale reports that the source was read longer ago than its
	// freshness.
	Stale bool
	// Others are the other sources that state the limit, each as a fact of
	// its own with no Others.
	Others []LimitFact
}

// ModelCost is a model's price, in USD per million tokens: its base rates,
// and the rates for longer inputs, ascending by Above.
type ModelCost struct {
	Input      float64    `json:"input"`
	Output     float64    `json:"output"`
	CacheRead  float64    `json:"cacheRead"`
	CacheWrite float64    `json:"cacheWrite"`
	Tiers      []CostTier `json:"tiers,omitzero"`
}

// CostTier is the price of an input of more than Above tokens.
type CostTier struct {
	Above      int     `json:"above"`
	Input      float64 `json:"input"`
	Output     float64 `json:"output"`
	CacheRead  float64 `json:"cacheRead"`
	CacheWrite float64 `json:"cacheWrite"`
}

// Cost is a currency amount for a turn.
type Cost struct {
	Currency string  `json:"currency,omitzero"`
	Input    float64 `json:"input,omitzero"`
	Output   float64 `json:"output,omitzero"`
	Total    float64 `json:"total,omitzero"`
}
