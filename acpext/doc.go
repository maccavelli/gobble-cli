// Package acpext is gobble's ACP extension contract: the names and shapes of
// the _gobble/* requests and notifications gobble's agent serves, the
// _meta.gobble member of its initialize answer, the _meta.gobble member of
// an authenticate request, the auth providers and error data a client
// reads, the _meta.gobble members that describe minions, and the offers and
// frames of live tool output and the coalescing window. gobble's own server
// and client use these types, each from the release that builds its record,
// and so may any other client (gobble-cli
// docs/decisions/0042-MADR-acpext-extension-contract-module.md).
//
// The package holds names, types and fixed lists, and no behaviour: no
// connection, handler, encoder or reader. It imports only the standard
// library, so a client gets it and nothing more.
//
// # Calling
//
// A client sends a request with its ACP connection's extension call and
// decodes the result into the method's type. With acp-go-sdk2:
//
//	raw, err := conn.CallExtension(ctx, acpext.MethodClone, acpext.SessionParams{SessionID: id})
//	if err != nil {
//		return err
//	}
//	var res acpext.CloneResult
//	if err := json.Unmarshal(raw, &res); err != nil {
//		return err
//	}
//
// A notification is decoded the same way, into RetryNotice,
// CompactionNotice or PersonalityNotice. The extensions gobble serves are
// listed in initialize's agentCapabilities._meta under MetaKey, which
// acp-go-sdk2 reads with acp.DecodeMeta[acpext.CapabilitiesMeta](meta,
// acpext.MetaKey).
//
// A refused request's JSON-RPC error carries ErrorData as its data. Its
// code is the protocol's: -32602 for bad params or an unknown session,
// -32600 for a writer refused while a prompt runs, and -32000 when a
// provider has no credential. An authenticate request's _meta.gobble is an
// AuthenticateMeta, and the members MetaMethods and MetaStep of _meta.gobble
// carry the auth contract's types, which this package names and does not
// import.
//
// A failed turn, session/prompt's or a compaction's, answers -32000 when the
// provider refused its credential and -32603 otherwise. Its ErrorData says
// what failed as data: Provider and Kind always, and what the provider said
// when it answered, such as Code, ProviderMessage, RetryAfterMs, ResetAt,
// Limit and WindowMinutes, the window's length when the service stated one.
// Error keeps the whole text, as before. Kind is one of the auth contract's
// eighteen ErrorKind words (go-llmprovider-sdk's authcontract package, which
// this package does not import): ErrorKind lists them, and a sign-in's
// failure carries the same vocabulary. A turn refused because a consent is not
// granted answers with Kind not_permitted and Consent, the consent's id. A
// wait longer than gobble's retry cap is not taken and sends no MethodRetry:
// the turn answers at once, with Kind rate_limited, Retryable true and the
// RetryAfterMs the provider asked for. A quota, rate or credit failure of a
// call that asked for an output limit carries OutputLimitNote: the limit
// asked for and how to ask for less, which Error does not repeat.
//
// # Methods
//
// Every request carries the session's id. Its params and result:
//
//	MethodSteer                 MessageParams         QueuedResult
//	MethodFollowUp              MessageParams         QueuedResult
//	MethodClearQueue            SessionParams         ClearedResult
//	MethodSetSteeringMode       ModeParams            {}
//	MethodSetFollowUpMode       ModeParams            {}
//	MethodCompact               CompactParams         CompactResult
//	MethodUsage                 SessionParams         UsageResult
//	MethodSetSessionName        SetSessionNameParams  {}
//	MethodFork                  ForkParams            ForkResult
//	MethodClone                 SessionParams         CloneResult
//	MethodGetState              SessionParams         StateResult
//	MethodGetMessages           SessionParams         MessagesResult
//	MethodGetEntries            GetEntriesParams      EntriesResult
//	MethodGetLastAssistantText  SessionParams         TextResult
//	MethodGetSessionStats       SessionParams         SessionStats
//	MethodGetForkMessages       SessionParams         ForkMessagesResult
//	MethodSetAutoRetry          EnabledParams         {}
//	MethodAbortRetry            SessionParams         {}
//	MethodSetAutoCompaction     EnabledParams         {}
//	MethodSetPersonality        SetPersonalityParams  PersonalityResult
//	MethodCancelMinion          CancelMinion          {}
//
// A result of {} has no type here: the call's result is an empty object.
//
// The notifications, from the agent: MethodRetry with RetryNotice,
// MethodCompaction with CompactionNotice, MethodPersonality with
// PersonalityNotice, and MethodTurnWaiting with TurnWaiting. A session's
// first _gobble/personality comes before
// session/new's answer, so a client delivers it to the session it is
// opening.
//
// # Compaction on the standard updates
//
// A client that offered ACP's session.compaction gets each compaction as the
// protocol's compaction_update, and no MethodCompaction notification. gobble's
// own facts about it ride in the update's _meta under MetaKey, as a
// CompactionMeta, which acp-go-sdk2 reads with
// acp.DecodeMeta[acpext.CompactionMeta](meta, acpext.MetaKey). A client that
// did not offer it gets MethodCompaction as before.
//
// # Minions
//
// A minion is a gobble session of its own that works on one task beside
// the session that started it (gobble-cli 0076-MADR). A client that
// advertised subagents reads MinionMeta under _meta.gobble's MetaMinion
// member on each subagent_update; a client that did not reads it on a
// question a minion asks, and on the parent's minion call while the minion
// waits for a slot, with Queued set. Workspace says where the minion works:
// shared, or a worktree with its path and snapshot ref. SessionStats.Minions
// holds the finished runs' count and cost. A prompt response sent cancelled
// while it was held for minions carries HeldOutcome as
// _meta.gobble.heldOutcome, and a minion's idle state with stop reason
// error carries MinionError as _meta.gobble.error, beside the state's own
// error object. MethodTurnWaiting tells gobble's own client, with
// TurnWaiting, when a turn only waits on its minions, and that client
// cancels a queued, never-announced minion with MethodCancelMinion and
// CancelMinion. Both methods are in Requests and Notifications, so the
// lists describe the whole surface, but gobble's agent serves and sends
// them, and these members, only from the release that builds minions.
//
// # Live tool output, the coalescing window and message ids
//
// A client offers, in initialize's clientCapabilities._meta under MetaKey,
// a ClientCapabilitiesMeta; each member is read on its own, and one that is
// absent, false or malformed is no offer (gobble-cli 0081-MADR,
// 0082-MADR). These names are the contract. gobble's agent answers the
// offers, sends the snapshots to other clients and sets messageId, as this
// section describes, from the release that builds those records; an
// earlier one does none of these.
//
// With toolOutputAppend, gobble answers CapabilitiesMeta.ToolOutputAppend
// and sends a running local shell call's output as tool_call_updates that
// carry only toolCallId and _meta.gobble, a ToolOutputMeta: Append, the new
// text, and Offset, the UTF-8 bytes of live text sent for the call before
// it, from 0. A client holding n bytes appends at offset n, drops the
// repeated bytes of an append below it, and at a gap above it keeps what it
// holds, marked incomplete, and takes no more appends for the call. The
// call's terminal update replaces the live text, but after a stop marker
// whose Stopped is ToolOutputStopCancelled, an empty append, the client
// keeps the live text beside it. ToolOutputStopBinary and
// ToolOutputStopLimit end the live output early; the set is open. A client
// that did not offer appends gets ACP's own replace-whole snapshots of the
// output's tail instead, at most one each 250 ms.
//
// With coalesce, gobble answers CapabilitiesMeta.Coalesce, a
// CoalesceWindow: no text is held more than MaxDelayMs after it was
// buffered, per session and kind, no chunk's text is over MaxBytes, full
// chunks exempt, and every other update is preceded by the flush of what is
// pending. Every client's message and thought chunks carry ACP's
// messageId: one model call's chunks share the id of the entry it is
// recorded as, a chunk never spans two messages, and session/load replays a
// chunk with the id it was sent with live.
//
// # Encoding
//
// The types carry JSON tags only, which encoding/json and
// encoding/json/v2 read alike. A field with omitzero is left out when it is
// its zero value; a pointer field without it is sent as null.
//
// Three fields hold gobble's session-file shapes as raw JSON, which this
// package does not freeze: CompactResult.Details, and the elements of
// MessagesResult.Messages and EntriesResult.Entries.
//
// # Versions
//
// The module is tagged acpext/vX.Y.Z. It stays at v0 until gobble's v1.
// Each change to the contract is a new minor tag, so a client should build
// these types with field names, and should take a member or a value it does
// not know, such as a new RetryCause.
package acpext
