---
status: accepted
date: 2026-11-29
decision-makers: repository owner
consulted: "gobble at `1a2d0e0` (`main`), read-only, with another stream's uncommitted 0076 P1 work in the tree (none of it in a file this record cites); acp-go-sdk2 `v1.38.0` from the module cache; the ACP pages prompt-turn and extensibility, fetched 2026-11-29; magic-cli-remote `5ace3995` and its 0252-REPORT and 0251-MADR Amendment A, read-only"
informed: magic-cli-remote (its follow-on record R6)
---
<!-- markdownlint-disable MD013 MD024 MD033 MD036 MD060 -->

# Declare gobble's coalescing window as a negotiated capability, and set ACP's `messageId` on chunks

Associated PLAN: [0082-PLAN-declare-the-coalescing-window-and-set-chunk-message-ids.md](0082-PLAN-declare-the-coalescing-window-and-set-chunk-message-ids.md)

*(2026-11-29: `accepted`, on the owner's ruling, AskUserQuestion, quoted exactly with its label: **"Approve; build alongside 0076 (Recommended)"**. Option text: "Their acpext names ship in 0076 P3's acpext/v0.7.0; their own phases build after the 0076 phases they depend on (P2, P10a)." Every row is decided or out of scope; none is open. Its names ship in 0076 P3's `acpext/v0.7.0` (AD10); its PLAN's phases start as their 0076 dependencies are committed.)*

Companion record: [0081-MADR-stream-a-running-tools-output-as-appends.md](0081-MADR-stream-a-running-tools-output-as-appends.md)
(0252's G1). Source design: magic-cli-remote `docs/reports/0252-REPORT-jsonl-streams-and-a-canonical-event-schema-across-providers.md`
(cited as "0252", by section), its G2.

## Context and Problem Statement

Three coalescing stages stack on one gobble stream to the phone: gobble's, magic-cli-remote's and the phone's, up to 162 ms on a token in
mid-run (0252 F2). A consumer cannot skip its own stage, because nothing tells it gobble already coalesces, or how. Nor can it join chunks
into messages without guessing: gobble sends no `messageId`. This record decides how gobble declares its window, how it identifies a
chunk's message, and what a client that asks for neither gets. Lines are `1a2d0e0`'s; the SDK's are `v1.38.0`'s.

### The owner's rulings

AskUserQuestion, 2026-11-29, quoted exactly with their labels:

* On the transport direction (0252): **"A: canonical events, JSONL where it pays (Recommended)"**. Option text: "Amend 0251 for its five
  blockers; then an append-only transcript log, one shared JSONL reader, batched frames, tool output as appends, and two gobble records
  (live tool output, declared coalescing). ~8 small records in 2 repos; WebSocket/relay/deflate unchanged."
* On timing: **"Draft now; ship their names in acpext/v0.7.0 (Recommended)"**. Option text: "One acpext tag instead of two; the records
  are drafted and decided now, built alongside 0076's early phases."

### Findings

* **F1. gobble's window.** Text and thoughts are coalesced to at most one chunk per 50 ms of at most 4 KiB (`acpserver/coalesce.go:10-15`),
  cut on a character (`:39-48`); the timer is armed at the first buffered text, so a run's first chunk also waits up to 50 ms (`:49-51`).
  Any other update flushes both first (`acpserver/prompt.go:33-35`, `:82-85`, `:96-145`); `agent.Message`, a model call's end, flushes
  nothing (`:88-145` has no case for it).
* **F2. The other two stages.** magic-cli-remote coalesces gobble's chunks again at 80 ms (`internal/provider/acpagent/session.go:49`),
  the first chunk after a boundary exempt (`internal/chunkbuf/chunkbuf.go:13-14`), and merges only chunks of one native message id
  (`:400-404`). The phone batches at 32 ms (`apps/mobile/lib/state/transcripts_notifier.dart:26`). 50 + 80 + 32 = 162 ms.
* **F3. ACP's `messageId`.** The prompt-turn page (fetched 2026-11-29): "The Agent **MAY** include an opaque, unique `messageId` on message
  chunks." "Chunks with the same `messageId` belong to the same message." "A changed `messageId` indicates a new message." It is in the
  stable schema's `ContentChunk` and on `agent_message_chunk` (acp-go-sdk2 `types_gen.go:14991-14995`); gobble never sets it
  (`acpserver/prompt.go:54-55` send `UpdateAgentMessageText` and `UpdateAgentThoughtText`, which leave it unset, `helpers.go:199-212`).
* **F4. Magic already reads it.** `NativeMessageID` comes from the chunk's `messageId` (magic-cli-remote `acpagent/session.go:2016`,
  `:2028`); a removal by `NativeMessageID` alone removes the whole message (`internal/event/event.go:92-95`).
* **F5. An entry's id can be named before the entry exists.** `Tree.Reserve` hands out an id no entry has; `Tree.Next` keeps it on the
  entry that carries it (`session/tree.go:73-112`), as a compaction's id is named while it runs (`acpserver/compact.go:114`; 0016-MADR D9).
  Entry ids are 8 hex characters, or 32 after 100 collisions (`session/session.go:291-293`).
* **F6. The writer runs before the updates.** For each event the prompt loop calls `w.event` (`acpserver/agent.go:966`), then `out.event`
  (`:987`). The writer appends a queued user message at `agent.Queued` (`:1279`) and a model call's message at `agent.Message`
  (`:1281-1287`, a failed one by `failedEntry`, 0070-MADR), after that call's chunks have gone out.
* **F7. Replay sends chunks too.** `replayMessage` sends a user message, an assistant message (with Pi's `Error:` line), a compaction
  summary and a branch summary as chunks (`acpserver/history.go:479-527`).
* **F8. gobble's own live-only agent messages** are chunks with no entry: a slash command's reply (`acpserver/commands.go:83`), the rules
  (`rules.go:303`), the cut line (`agent.go:952`), the output-limit and observation notes (`outputlimit.go:220`, `observation.go:195`) and
  trust (`trust.go:84`).
* **F9. Three goldens carry chunks:** `acpserver/testdata/session.golden` (one), `internal/cli/testdata/print-stream-json.golden` and
  `print-stream-json-escapes.golden`.
* **F10. `initialize`'s `_meta.gobble`** is `acpext.CapabilitiesMeta` (`acpext/types.go:8-13`, `acpserver/agent.go:525-548`), and the
  client's capabilities are kept at `:559`; ACP's extensibility page has custom capabilities advertised in a capability object's `_meta`.

## Decision Drivers

* The owner's rulings: declared coalescing, in a gobble record; the names in `acpext/v0.7.0`, built beside 0076's early phases.
* A consumer that knows gobble's window can drop its own stage, and join chunks by an id, not by guessing.
* A client that offers nothing gets `initialize`'s bytes unchanged; ACP's own `messageId` is ACP's to send.
* An id that survives a reload: the live chunks and the replayed ones name the same message.

## Considered Options

* **A. A negotiated declaration, and `messageId` as the entry's reserved id.**
* **B. Declare the window in every `initialize` answer**, unasked.
* **C. Drop gobble's coalescer** and leave pacing to each consumer.
* For the id: **A1** the entry's reserved id (in A); **A2** a random id per model call, never persisted; **A3** none.

## Decision Outcome

Chosen option: "A" with "A1", because a negotiated member leaves every other client's `initialize` unchanged, a declared window is a fact a
consumer can act on, and an entry's id is the one identity a live chunk and its replay share (F5, F7).

### The decisions

* **D1. The offer and the answer.** A client offers `clientCapabilities._meta.gobble.coalesce: true`. gobble answers
  `agentCapabilities._meta.gobble.coalesce: {"ms": 50, "maxBytes": 4096}`, from `coalesceWait` and `coalesceMax`. *(2026-11-29, Amendment A: `ms` renamed `maxDelayMs`, AD1.)* Anything else, absent,
  `false` or malformed, is no offer, and the answer is today's.
* **D2. What the window promises.** For every `agent_message_chunk` and `agent_thought_chunk` of the connection's sessions, and every
  0081 append when that is negotiated: no text is held more than `ms` after it was buffered; *(2026-11-29, Amendment A: `maxDelayMs`, an upper bound per session and kind, full chunks exempt; AD1.)* no chunk's text is over `maxBytes` bytes;
  every other update is preceded by the flush of what is pending. gobble's coalescing itself does not change.
* **D3. `messageId` on a model call's chunks.** The text and thought chunks of one model call carry one `messageId`: the id of the
  assistant entry the writer records for that call, reserved with `Tree.Reserve` at the call's first chunk and spent by the writer
  through `Tree.Next`. A failed or replaced call's entry (0070-MADR) keeps the id its chunks carried; the next call reserves a new one.
* **D4. A chunk never spans two messages.** The coalescer is keyed by the `messageId` of what it holds: a different id flushes first, and
  `agent.Message` flushes both coalescers.
* **D5. Other chunks.** A queued user message's live chunk carries its entry's id (the writer reserves it at `agent.Queued`, before it
  appends). gobble's own live-only messages (F8) each carry `live-<n>`, a per-session counter, which no entry id can equal (F5). *(2026-11-29, Amendment A: superseded by AD3: a reserved id each, released at the prompt's end.)* A
  reservation the prompt never spends is released at the prompt's end.
* **D6. Replay.** `session/load` ~~and `session/resume`~~ *(2026-11-29, Amendment A: struck; resume replays nothing, AD2.)* send each replayed chunk with its entry's id, so a live chunk's id equals its
  replay's.
* **D7. Minions (0076).** A minion's chunks are forwarded with the minion session's own ids, under its id; the outer client's declared
  window covers them, since the same coalescer made them. The internal client need not offer `coalesce`.
* **D8. The names in `acpext/v0.7.0`** (0076 P3): `CoalesceWindow{Ms, MaxBytes}` *(2026-11-29, Amendment A: `{MaxDelayMs, MaxBytes}`, AD9.)*, `CapabilitiesMeta.Coalesce *CoalesceWindow`,
  `ClientCapabilitiesMeta.Coalesce bool` (the type is 0081's D10). `messageId` is ACP's field and needs no name.

### State table

| Row | Condition | Status | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- | :--- |
| O1 | Owner ruling **"A: canonical events, JSONL where it pays (Recommended)"**, option text above | decided | this record is 0252's G2 (D1 to D7) | none (scope) | none |
| O2 | Owner ruling **"Draft now; ship their names in acpext/v0.7.0 (Recommended)"** | decided | D8's names land in 0076 P3's `acpext/v0.7.0`, by the amendment 0081 and this record propose; this record's P1 requires the tag | 0076 P3's `TestFramesRoundTrip` frames (amendment) | 0076 P3's PL0082a (amendment) |
| W1 | The client offers `coalesce: true` | decided | the answer carries `coalesce: {"ms": 50, "maxBytes": 4096}`, equal to `coalesceWait` and `coalesceMax` (D1) *(2026-11-29, Amendment A: superseded by row W1a.)* | `TestCoalesceWindow_0082/offered` | PW1: `ms` written as the literal 80 |
| W2 | No offer | decided | `initialize`'s answer byte-identical; `session.golden`'s first frame unchanged (D1) | `…/not_offered`; `TestSession`'s golden | PW2: the member answered whatever the offer |
| W3 | A malformed offer (`"yes"`, an object, a string `_meta.gobble`) or `false` | decided | no offer; `initialize` succeeds (D1) *(2026-11-29, Amendment A: superseded by row W3a.)* | `…/malformed` | PW3: a decode error fails `initialize` |
| W4 | The declared window, over a long reply | decided | the timer armed at `coalesceWait` from a window's first text; every chunk at most `coalesceMax` bytes, valid UTF-8 (D2) | `…/holds` (the coalescer's timer seam; 1 MiB of 1- to 4-byte characters) | PW4: the timer armed at twice `coalesceWait` |
| W5 | Any update other than a chunk | decided | pending text and thoughts flushed before it (D2) | `…/boundary_flush` (a synthetic event sequence through `updates.event`) | PW5: `ToolStart` sent without the flush |
| W6 | 0081 negotiated as well | decided | its appends keep the same window and size (D2) | `…/covers_appends` | PW6: the append coalescer given its own 100 ms |
| W7 | A minion's forwarded chunks (D7) | decided | under the window the outer answer declared; the internal client offers nothing for it | `TestMinionChunks_0082/window` | none: the same coalescer, held by W4's plant |
| W8 | The line CLI and print mode | decided | they offer nothing; their `initialize` frames unchanged | the existing `internal/cli` tests | none: no code changes there |
| M1 | One model call's text and thought chunks | decided | one `messageId`, equal to the id of the assistant entry the file records for that call (D3) | `TestChunkMessageIDs_0082/one_call` | PM1: the writer appends without the reserved id |
| M2 | The next model call, after tool calls | decided | a new id (D3) | `…/two_calls` | PM2: the id not reset at `agent.Message` |
| M3 | A call replaced after it showed text (a cut, an empty reply) or a failed call (0070-MADR) | decided | its failed entry keeps its chunks' id; the next attempt's chunks a new one (D3) | `…/cut_retry` | PM3: `failedEntry` written with a fresh id |
| M4 | Text of two messages inside one window (a synthetic `TextDelta`, `Message`, `TextDelta`) | decided | two chunks, each with its own id (D4) | `…/no_span` | PM4: no flush at `agent.Message` |
| M5 | A reservation the prompt never spends (it ends between a chunk and its `agent.Message`) | decided | released at the prompt's end (D5) *(2026-11-29, Amendment A: superseded by row M5a.)* | `…/release` (reserve and release seams) | PM5: no release |
| M6 | A queued (steered) user message's live chunk | decided | its entry's id (D5) | `…/queued` | PM6: the chunk sent without an id |
| M7 | gobble's own live-only messages (F8) | decided | ~~each a fresh `live-<n>` (D5)~~ *(2026-11-29, Amendment A: superseded by row M12.)* | `…/live_only` (a slash command's reply and the cut line in one session) | PM7: the last model id reused |
| M8 | A client that did not offer `coalesce` | ~~**open: DN1**~~ decided *(2026-11-29, Amendment B: ruled, option 1; row M8a.)* | ~~per DN1;~~ ids to every client, live and on replay (BD1) | M8a's | M8a's |
| M9 | `session/load` and `session/resume` replay *(2026-11-29, Amendment A: superseded by row M9a.)* | decided | each replayed chunk carries its entry's id; a live chunk's id equals its replay's (D6) | `…/replay_matches_live` | PM9: replay without ids |
| M10 | The three goldens that carry chunks (F9) | decided | re-recorded with `messageId` added and no other change, under DN1's option 1 | the phase's golden diff check (only `messageId` members added) | none: a re-record |
| M11 | A minion's forwarded chunks | decided | the minion session's own ids, under its id (D7) | `TestMinionChunks_0082/ids` | PM11: the minion client strips `messageId` |
| X1 | A client asking for a window of its own | out of scope | gobble's window is fixed; a follow-up if a consumer needs another | none | none |
| X2 | A leading-edge first chunk in gobble (as Magic's chunkbuf, F2) | out of scope | a behaviour change for every client; a follow-up, measured after R6 | none | none |
| X3 | Magic skipping its stage for gobble, and the phone's batch | out of scope | magic-cli-remote's R6 | none | none |
| X4 | `messageId` on `user_message_chunk` echoes other than a queued message | out of scope | the prompt itself is not echoed live; replayed ones are M9's | none | none |

Rows: 25 (O1, O2, W1 to W8, M1 to M11, X1 to X4). Open: M8 (DN1). *(2026-11-29, Amendment A: 30 live; open M8.)* Every other row is decided or out of scope.

### Consequences

* Good, because a consumer that reads the answer can drop a whole stage: 80 ms off a token's path through Magic, when R6 does it.
* Good, because a chunk's message is named, live and on replay, by an id already in the session file.
* Neutral, because `agent.Message` now flushes (D4), which today never changes a chunk: a tool call, a retry or a queued message always
  falls between two model calls (F1).
* Bad, because under DN1's option 1 every chunk grows by about 22 bytes (`"messageId":"<8 hex>"`), and three goldens are re-recorded. *(2026-11-29, Amendment A: and print mode's `stream-json` lines change, AD8.)*

### Confirmation

The PLAN's phases: every decided row's test, red at its base or from its plant; every plant caught by the plant tool; the gates, the
Windows laptop's `go test -count=1 ./...` among them; `code-reviewer` within two passes.

## Pros and Cons of the Options

### A. A negotiated declaration, and the entry's reserved id

* Good, because no other client's `initialize` changes (W2), and the id is the file's own (M1, M9).
* Good, because `Tree.Reserve` already serves this pattern (F5).
* Bad, because a chunk's id must be reserved before its entry exists, and released when the prompt never spends it (M5).

### B. Declare the window unasked

* Good, because it needs no offer.
* Bad, because every client's `initialize` answer changes, and goldens with it, for a member only Magic reads.

### C. Drop gobble's coalescer

* Good, because one stage goes for every consumer.
* Bad, because every consumer, the line CLI and Zed included, then gets a frame per token, the envelope 76% of each (0252 §3.1).

### A2. A random id per model call, never persisted

* Bad, because a replay cannot name the live message it replays, and the phone cannot match a reload to its cache.

### A3. No id

* Bad, because a consumer keeps guessing message boundaries from other updates.

## More Information

### Decisions needed

* *(2026-11-29, Amendment A: re-grounded there.)* **DN1. `messageId` for a client that did not offer `coalesce` (M8).** (1) Always: it is ACP's own field, which the prompt-turn page lets
  an agent send, so every client may join by it; the three goldens of F9 gain it (Recommended). (2) Only to a client that offered
  `coalesce`: no golden changes, and no standard client gets the standard field. (3) Only on live chunks, never on replay: cost: a
  client that reloads cannot match what it kept.

### What magic-cli-remote's R6 relies on

The offer in its `clientCapabilities`; `CoalesceWindow` from `acpext/v0.7.0`; D2's promise; `messageId` on every chunk (DN1's option 1) or
on its own connection (option 2), which its `NativeMessageID` already reads (F4).

### Evidence index

| Claim | Source |
| :--- | :--- |
| F1 | `acpserver/coalesce.go:10-15`, `:39-51`; `acpserver/prompt.go:33-35`, `:82-85`, `:88-145` |
| F2 | magic-cli-remote `5ace3995` `internal/provider/acpagent/session.go:49`; `internal/chunkbuf/chunkbuf.go:13-14`, `:400-404`; `apps/mobile/lib/state/transcripts_notifier.dart:26` |
| F3 | ACP prompt-turn page (2026-11-29); acp-go-sdk2 `v1.38.0` `types_gen.go:14991-14995`, `helpers.go:199-212`; `acpserver/prompt.go:54-55` |
| F4 | magic-cli-remote `5ace3995` `internal/provider/acpagent/session.go:2016`, `:2028`; `internal/event/event.go:92-95` |
| F5 | `session/tree.go:73-112`; `acpserver/compact.go:114`; `session/session.go:291-293` |
| F6 | `acpserver/agent.go:966`, `:987`, `:1279`, `:1281-1287` |
| F7 | `acpserver/history.go:479-527` |
| F8 | `acpserver/commands.go:83`; `rules.go:303`; `agent.go:952`; `outputlimit.go:220`; `observation.go:195`; `trust.go:84` |
| F9 | the three goldens, `git grep -l agent_message_chunk` at `1a2d0e0` |
| F10 | `acpext/types.go:8-13`; `acpserver/agent.go:525-559`; ACP extensibility page |

## Amendment A, 2026-11-29 (record pass 2)

**Why.** The missing-cases review of this record returned NOT YET; the coordinator relayed its fixes as mechanical, and the owner's rulings
on 0081 bear on DN1. Text above that this amendment changes is annotated in place, not rewritten; where the two differ, this amendment
holds.

### Further findings

* **F11. `ResumeSession` replays nothing**: "ResumeSession opens a stored session with no replay." (`acpserver/agent.go:1528`). D6's and
  M9's `session/resume` was wrong.
* **F12. A counter is not unique within a session.** `live-<n>` restarts with the process: after a reload the session's next live-only
  message would carry an id an earlier one already carried, where ACP asks for an id "unique" to its message (prompt-turn page) and the
  schema's `MessageId` is "Unique identifier for a message within a session" (acp-go-sdk2 `types_gen.go:9056-9059`).
* **F13. A window bounds delay, not rate.** Full chunks go at once (`acpserver/coalesce.go:39-48`), so a burst sends several in one window;
  `ms` read as a rate would make that non-conformant, and a later adaptive window too.
* **F14. One id space with 0076's messages.** A `session_message` between a parent and a minion carries its own message id in each view
  (0076-MADR R266), replayed from their entries (R146), in the same session's transcript as the chunks.
* **F15. A model call can stream two message items.** gobble's provider tracks text by `ItemKey` and recovers a `MessageItem`'s text no
  delta carried (`llm/provider/provider.go:460-480`); the agent still records one assistant entry per call (F6).
* **F16. The 0081 rulings.** The owner chose ACP's standard snapshots for every client that does not offer appends, with the byte rule
  restated and goldens allowed to change (0081-MADR Amendment A, O7), so a non-offering client's bytes already change with this release.

### The amended decisions

* **AD1. The window's name and promise (supersedes D1's `ms` and D2's first clause).** The answer is
  `coalesce: {"maxDelayMs": 50, "maxBytes": 4096}`. `maxDelayMs` is an upper bound per session and kind (text, thought, 0081 append) on how
  long buffered text waits, full chunks exempt: a burst of full chunks goes at once, several in one window (W9). 0081's snapshots are not
  under the window; they keep their own 250 ms (0081 T38).
* **AD2. No resume replay (supersedes D6's and M9's `session/resume`).** `session/load` replays with ids (M9a); `session/resume` replays
  nothing, as today (F11).
* **AD3. A reserved id per live-only message (supersedes D5's `live-<n>` and M7).** Each live-only message (F8) takes an id from
  `Tree.Reserve`, which no entry and no other reservation holds, released at the end of the prompt that sent it (M12). A released id can be
  drawn again only by `NewEntryID`'s random choice of 8 hex digits (`session/session.go:291-293`), as any new entry's can. *(2026-11-29, Amendment B: superseded: never, BD2 and M17.)*
* **AD4. One id space with 0076 (F14).** `session_message` ids (R266) come from the same session's tree, by `Tree.Reserve` or `Tree.Next`, so
  no chunk's id equals a `session_message`'s within a session (M13); R146's replay of a minion's history carries that minion's entry ids,
  equal to the forwarded live ones (M14).
* **AD5. One id per model call** even when `ItemKey` shows two message items (M15); a call with no chunks takes `Tree.Next`'s fresh id, and
  nothing is reserved for it (M16).
* **AD6. Release on every `Prompt` return path (supersedes M5):** the end of the turn, `max_tokens`, a refusal, a cancel, a provider error,
  an append failure and a send failure (M5a).
* **AD7. Each offer member decoded on its own** (W3a; 0081 AD8).
* **AD8. DN1, re-grounded** against F16: the options below list print mode's `stream-json` output among option 1's costs.
* **AD9. The names (supersedes D8's `CoalesceWindow{Ms, MaxBytes}`):** `CoalesceWindow{MaxDelayMs, MaxBytes}`, in the proposal below.
* **AD10. The proposed amendment to 0076 P3, exact,** for the coordinator to carry into 0076; it is 0081-MADR Amendment A's AD10, word for
  word:

  > P3 also adds, for 0081-MADR D10 and its Amendment A, and 0082-MADR D8 and its Amendment A (the owner's ruling "Draft now; ship their
  > names in acpext/v0.7.0 (Recommended)"), `acpext/stream.go` (new) and two members of `CapabilitiesMeta` in `acpext/types.go`:
  >
  > ```go
  > // ClientCapabilitiesMeta is initialize's clientCapabilities._meta.gobble. Each member is decoded on its own.
  > type ClientCapabilitiesMeta struct {
  >     ToolOutputAppend bool `json:"toolOutputAppend,omitzero"`
  >     Coalesce         bool `json:"coalesce,omitzero"`
  > }
  >
  > // CoalesceWindow is gobble's coalescing window: an upper bound per session and kind, full chunks exempt.
  > type CoalesceWindow struct {
  >     MaxDelayMs int64 `json:"maxDelayMs"`
  >     MaxBytes   int64 `json:"maxBytes"`
  > }
  >
  > // ToolOutputMeta is the _meta.gobble of a tool_call_update that appends a running call's output.
  > type ToolOutputMeta struct {
  >     Append  string         `json:"append"`
  >     Offset  int64          `json:"offset"`
  >     Stopped ToolOutputStop `json:"stopped,omitzero"`
  > }
  >
  > // ToolOutputStop is why a call's live output ended before its terminal update. The set is open.
  > type ToolOutputStop string
  >
  > const (
  >     ToolOutputStopLimit     ToolOutputStop = "limit"
  >     ToolOutputStopBinary    ToolOutputStop = "binary"
  >     ToolOutputStopCancelled ToolOutputStop = "cancelled"
  > )
  >
  > // In CapabilitiesMeta (acpext/types.go), beside Extensions:
  >     ToolOutputAppend bool            `json:"toolOutputAppend,omitzero"`
  >     Coalesce         *CoalesceWindow `json:"coalesce,omitzero"`
  > ```
  >
  > `Append` has no `omitzero`, so a stop marker carries `"append":""` (an empty append with `stopped: "binary"` or `"cancelled"`);
  > `Offset` has none, so the first append carries `"offset":0`. `doc.go` gains a section, "Live tool output, the coalescing window and
  > message ids": the offer, the append frame, 0081's gap rule, its `cancelled` rule and its snapshots for other clients, 0082's window and
  > its `messageId` rule. `TestFramesRoundTrip` gains four frames, each a strict round-trip golden: an `initialize` request with
  > `clientCapabilities._meta.gobble` `{"toolOutputAppend":true,"coalesce":true}`; its answer with `agentCapabilities._meta.gobble`
  > `{"extensions":[…],"toolOutputAppend":true,"coalesce":{"maxDelayMs":50,"maxBytes":4096}}`; a `session/update` `tool_call_update`
  > `{"toolCallId":"call_1","_meta":{"gobble":{"append":"ok\n","offset":0}}}`; and a stop marker
  > `{"toolCallId":"call_1","_meta":{"gobble":{"append":"","offset":3,"stopped":"cancelled"}}}`. Plants: **PL0081a**,
  > `CapabilitiesMeta.ToolOutputAppend` without `omitzero` (the existing answer frame gains `"toolOutputAppend":false`); **PL0081b**,
  > `append` renamed `text`; **PL0081c**, `offset` given `omitzero` (the first append loses `"offset":0`); **PL0082a**, `maxBytes` renamed
  > `max_bytes`. **P5d is no longer `acpext/v0.7.0`'s first use:** 0081 P3a or 0082 P1, whichever lands first, moves gobble's require to
  > `v0.7.0`. **P5b:** `Config.Progress`'s callbacks are handed back to the turn goroutine by the same path as 0081's `Output` (the runner
  > ruling), so `updates` takes no mutex for them. **R21:** the internal client's offer set gains `_meta.gobble.toolOutputAppend` when the
  > outer client offered it and `subagents` (0081 T25 and T26a, built in 0081 P4 after P10a).

### DN1, re-grounded (still open) *(2026-11-29, Amendment B: ruled, option 1; M8a)*

* **DN1. `messageId` for a client that did not offer `coalesce` (M8).** (1) Always, live and on replay: ACP's own field, sent to every
  client as the owner's 0081 ruling sends ACP's standard snapshots to every client (F16). Cost: about 22 bytes a chunk; `session.golden`
  and the two `print-stream-json` goldens re-recorded; `gobble --print --output stream-json` lines gain `messageId`, a change any script
  reading that output sees (`internal/cli/print_test.go:118`, `:136`). (Recommended.) (2) Only to a client that offered `coalesce`. Cost:
  standard clients never get ACP's own field, while they do get 0081's standard snapshots, two rules for one question; no golden changes.
  (3) Always on the ACP wire, but stripped from print mode's `stream-json` output. Cost: print mode's lines stop being the agent's frames
  verbatim, a special case in `internal/cli`; `session.golden` still re-recorded.

### Amended and new rows

Superseded rows above are annotated in place: W1, W3, M5, M7, M9 (5).

| Row | Condition | Status | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- | :--- |
| W1a | The client offers `coalesce: true` | decided | the answer carries `coalesce: {"maxDelayMs": 50, "maxBytes": 4096}`, equal to `coalesceWait` and `coalesceMax` (AD1) | `TestCoalesceWindow_0082/offered` | PW1: `maxDelayMs` written as the literal 80 |
| W3a | One offer member malformed beside a valid one (`{"coalesce":true,"toolOutputAppend":"yes"}`, and the reverse), or `false`, or a string `_meta.gobble` | decided | the valid member holds; the malformed one is no offer; `initialize` succeeds (AD7) | `…/malformed_sibling` | PW3: the whole struct decoded at once |
| W9 | A burst: 64 KiB of text arriving inside one window | decided | sixteen full chunks sent at once, none waiting for the timer; the remainder within `maxDelayMs` (AD1) | `…/burst` (the timer seam) | PW9: full chunks held for the timer |
| M5a | Every `Prompt` return path: the end of the turn, `max_tokens`, a refusal, a cancel, a provider error, an append failure, a send failure | decided | each reservation the prompt did not spend is released (AD6) | `TestChunkMessageIDs_0082/release_every_return` (a table, one case per path; the release seam) | PM5: release only on the turn's normal end |
| M9a | `session/load` replay | decided | each replayed chunk carries its entry's id; a live chunk's id equals its replay's; `session/resume` replays nothing (AD2) | `…/replay_matches_live` | PM9: replay without ids |
| M12 | gobble's own live-only messages, before and after a reload of the session | decided | each a reserved id, released at the prompt's end; across the reload, no two live-only messages and no live-only message and entry share an id (AD3) *(2026-11-29, Amendment C: the test asserts only BD2's guarantee, CD1.)* | `…/live_only_after_reload` (two live-only messages, a reload, two more; seeded ids) | PM12: a per-process counter *(2026-11-29, Amendment B: its outcome rests on BD2, M17.)* |
| M13 | A `session_message` (0076 R266) in a session that also streams chunks | decided | its ids from the same tree; none equals a chunk's (AD4) | `…/session_message_space` (after 0076 P10b) | PM13: `session_message` ids from a counter of their own |
| M14 | 0076 R146's replay of a minion's history | decided | the minion's entry ids, equal to the forwarded live ones (M11) (AD4) | `TestMinionChunks_0082/replay_ids` (after 0076 P14) | PM14: the minion's replay without ids |
| M15 | One model call whose stream carries two message items (`ItemKey`) | decided | one id for the call's chunks (AD5) | `…/two_items_one_id` (an `llmtest.Script` with two message items) | PM15: a new id at a recovered item's text |
| M16 | A model call with no chunks (a tool call only) | decided | no reservation; its entry takes `Tree.Next`'s fresh id (AD5) | `…/no_chunks` (the reserve seam not called) | PM16: an id reserved at every `agent.Message` |

Rows now: 30 live (25 − 5 superseded + 10 above). Open: M8 (DN1). The record stays `proposed`. *(2026-11-29, Amendment B: M8 decided; none open.)*

### Further evidence

| Claim | Source |
| :--- | :--- |
| F11 | `acpserver/agent.go:1528` |
| F12 | acp-go-sdk2 `v1.38.0` `types_gen.go:9056-9059`; ACP prompt-turn page (2026-11-29) |
| F13 | `acpserver/coalesce.go:39-48` |
| F14 | 0076-MADR R266, R146 |
| F15 | `llm/provider/provider.go:460-480` |
| F16 | 0081-MADR Amendment A |

## Amendment B, 2026-11-29 (record pass 3)

**Why.** The owner ruled DN1, and the coordinator asked that the residual of Amendment A's AD3 be closed: a released id could be drawn
again by `NewEntryID`'s random choice.

### The owner's ruling

AskUserQuestion, 2026-11-29, on DN1, quoted exactly with its label: **"Always, live and on replay (Recommended)"**. Option text: "Matches sending standard snapshots to every client: standard ACP for everyone. About 22 bytes per chunk; three goldens re-recorded; print mode's stream-json lines gain the field."

### Further finding

* **F17. What the tree treats as taken.** `Tree.inUse` counts an entry's id and a live reservation (`session/tree.go:261-266`); `Release`
  deletes the reservation (`:108-112`), so a released id is free again. `NewEntryID` draws 8 hex digits up to 100 times against `taken`,
  then returns 32 hex digits without checking them (`session/session.go:293-300`).

### The amended decisions

* **BD1. `messageId` for every client (DN1 ruled; M8 decided).** Every client gets `messageId` on every agent, thought and queued user
  chunk, live and on `session/load` replay, whether or not it offered `coalesce`. Three goldens are re-recorded with the field added and no
  other change: `acpserver/testdata/session.golden`, `internal/cli/testdata/print-stream-json.golden` and
  `internal/cli/testdata/print-stream-json-escapes.golden`. Print mode's output changes: `gobble -p --output-format stream-json` lines
  carry each chunk's `messageId` (`README.md:56`, `docs/guides/terminal-mode.md:213-218`). *(This corrects Amendment A's DN1 text, which
  named the flags `--print --output stream-json`.)*
* **BD2. A reserved id is never issued twice in a session (closes AD3's residual).** The tree keeps every id `Reserve` has handed out,
  spent or released, for its life, and `inUse` counts them, so `NewEntryID` retries past a released id as past an entry's; its 32-digit
  fallback is checked against `taken` too. Across a reload the rebuilt tree knows the file's entry ids; the ids of earlier live-only
  messages are not in the file, and none reaches the client again, since a load replays entries only and live-only messages are never
  replayed (F8, AD2). So no two messages a client holds from one session's replay and its live stream after it share an id (M17, M12). *(2026-11-29, Amendment C: across a reload the residual is about 2^-32 per pair, CD1.)*

### Amended and new rows

M8 is annotated in place: decided. M12's outcome rests on BD2.

| Row | Condition | Status | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- | :--- |
| M8a | Owner ruling **"Always, live and on replay (Recommended)"**. Option text: "Matches sending standard snapshots to every client: standard ACP for everyone. About 22 bytes per chunk; three goldens re-recorded; print mode's stream-json lines gain the field." | decided | BD1: `messageId` on every chunk for every client, live and on replay; the three goldens and print mode's `stream-json` lines as BD1 names | `TestChunkMessageIDs_0082/not_offered_ids` (a client without the `coalesce` offer gets the ids M1 asserts); the golden delta script | PM8: ids sent only to a client that offered `coalesce` |
| M17 | `NewEntryID`'s draw yields an id the tree reserved and released earlier, or an entry's id, including on the 32-digit fallback | decided | the tree retries; no id is issued twice while the tree lives (BD2) *(2026-11-29, Amendment C: across a reload, CD1's residual.)* | `TestTreeNeverReissues_0082` (`session`: the draw seamed to return a released id, then an entry's id, then a fresh one; the fresh one is issued; and the fallback path seamed the same way) | PM17: `Release` drops the id from the issued set |

Rows now: 32 live (30 + M8a and M17; M8 decided in place). **Open: none.** The record stays `proposed` until the owner accepts it.

### Further evidence

| Claim | Source |
| :--- | :--- |
| F17 | `session/tree.go:108-112`, `:261-266`; `session/session.go:293-300` |
| BD1 | `acpserver/agent_test.go:129`; `internal/cli/print_test.go:118`, `:136`; `README.md:56`; `docs/guides/terminal-mode.md:213-218` |

## Amendment C, 2026-11-29 (record pass 3)

**Why.** The owner approved record pass 3; the delta check returned this record APPROVABLE with minors, applied here. Text above that this
amendment changes is annotated in place.

* **CD1. M17's limit, stated.** While a session's tree lives, no id is issued twice (BD2, M17). Across a reload, a new tree knows only the
  file's entry ids, so a live-only id issued after it can equal one issued before it, which the file does not hold: the chance is about
  2^-32 for each such pair (8 hex digits, `session/session.go:293-300`). A client that kept earlier live-only ids, such as a phone cache,
  carries that residual; a client that reloaded holds none of them, since a load replays entries only. M12's test asserts only what BD2
  guarantees: the ids issued after the reload are distinct from each other and from every entry id.
* **CD2. The 0076 P3 proposal (AD10) gains a plant:** **PL0082b**, `CapabilitiesMeta.Coalesce` without `omitzero`, so every answer that offers nothing carries `"coalesce":null`; the existing answer frame catches it.
* **CD3. The plant tool's fallback**, until go-shared's 0004 lands, is the scratch copy 0076 uses, `<scratch>/g0076/tools-draft/plant.py`.

No row is added or opened; M12's and M17's outcomes are annotated in place. Rows stay 32 live. **Open: none.**
