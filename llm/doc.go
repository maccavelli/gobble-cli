// Package llm is the agent-facing model facade.
// Stability: stable
//
// It does not import github.com/maccavelli/go-llmprovider-sdk and it does
// not call a model; llm/provider adapts the SDK to it (0002-PLAN Phase 3).
// Embedders program against this package so an SDK change does not reach them.
//
// Wire structs use encoding/json/v2. Optional fields are tagged omitzero.
//
// # SDK mapping
//
// llm/provider, filled by 0002-PLAN Phase 3, maps the SDK stream onto the
// sealed event set:
//
//	text_delta      → TextDelta
//	reasoning_delta → ThinkingDelta
//	item            → ToolCallDone when the item is a function call;
//	                  TextDelta when it is a message whose item key no
//	                  non-empty text delta carried, so no delta showed its
//	                  text, matched by item and never by text (0073-MADR
//	                  S10, S11, S16)
//	done            → one Warning for each of the response's warnings, then Usage, then Done
//	a retry notice  → ProviderRetry, before the call's first event
//
// The stream is live where the provider streams natively, through the SDK's
// WithStreamRetry (0031-MADR D2). The SDK yields tool calls as complete
// items, with no argument deltas, so ToolCallStart and ToolCallDelta stay in
// the sealed set for a later stream and are not produced yet.
//
// A request's Deferred specs go to the SDK as its deferred tools, after the
// others; its Search tool as the SDK's search; and each name a tool result's
// Loads holds as a ToolLoadItem after that result. The SDK sends them in
// each wire's own form (0012-MADR D16). A request with no Deferred is sent
// as Tools has it.
//
// Sentinel mapping, most specific first because the SDK sentinels overlap:
//
//	ErrQuotaExhausted  → ErrQuota
//	ErrRateLimited     → ErrRateLimited
//	ErrContextOverflow → ErrContextOverflow
//	ErrAuthFailure     → ErrAuth
//
// ErrQuotaExhausted is tested before ErrRateLimited, and ErrContextOverflow
// before ErrInvalidRequest. As of the 2026-10-02 SDK probe, structured
// failures are *APIError, so the adapter does not branch on *RateLimitError
// or *IncompleteError. ErrIncomplete, ErrNotPermitted, ErrUnavailable, and
// ErrUnsupported cover the cases those older types used to signal.
//
// A failure the service reported is an *APIError, which also carries what
// the service said: its provider, code and message, whether a retry can
// succeed, when the limit lifts, which limit it was, the limit's window as
// the service stated it, and the tries made after retries. Kind names any
// error's class without its text (0049-MADR D3, D6, Q9).
//
// Thinking levels map as below; Request.Efforts, the model's listed
// efforts, decides off and minimal (0074-MADR R18, R25):
//
//	default → no reasoning setting (the service's default), whatever is listed
//	off     → none where the model lists none, else no reasoning setting
//	          (the service's default)
//	minimal → minimal where the model lists minimal, else low
//	low     → low
//	medium  → medium
//	high    → high
//	xhigh   → xhigh
//	max     → max    (stepped down by the SDK to the highest the model takes)
//
// Usage carries input, output, reasoning, cache-read, and cache-write counts
// plus Estimated. When the SDK reports any non-zero count, the adapter uses
// that report and leaves a zero component at zero. An all-zero report is
// estimated. Cache-write is the SDK's count, from go-llmprovider-sdk `v1.10.0`.
//
// Request.Cache asks the service to cache the prompt; an agent turn sets it
// and a compaction does not (0021-MADR D2).
package llm
