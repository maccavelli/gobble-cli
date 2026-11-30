---
status: accepted
date: 2026-11-29
decision-makers: repository owner
consulted: "gobble at `1a2d0e0` (`main`), read-only, with another stream's uncommitted 0076 P1 work in the tree (none of it in a file this record cites); acp-go-sdk2 `v1.38.0` from the module cache; the ACP pages tool-calls, extensibility and prompt-turn, fetched 2026-11-29; magic-cli-remote `5ace3995` and its 0252-REPORT and 0251-MADR Amendment A, read-only; 0252's measurement script, re-run"
informed: magic-cli-remote (its follow-on records R5 and R6)
---
<!-- markdownlint-disable MD013 MD024 MD033 MD036 MD060 -->

# Stream a running tool's output as appends, behind a negotiated `_meta.gobble` capability

Associated PLAN: [0081-PLAN-stream-a-running-tools-output-as-appends.md](0081-PLAN-stream-a-running-tools-output-as-appends.md)

*(2026-11-29: `accepted`, on the owner's ruling, AskUserQuestion, quoted exactly with its label: **"Approve; build alongside 0076 (Recommended)"**. Option text: "Their acpext names ship in 0076 P3's acpext/v0.7.0; their own phases build after the 0076 phases they depend on (P2, P10a)." Every row is decided or out of scope; none is open. Its names ship in 0076 P3's `acpext/v0.7.0` (AD10); its PLAN's phases start as their 0076 dependencies are committed.)*

Companion record: [0082-MADR-declare-the-coalescing-window-and-set-chunk-message-ids.md](0082-MADR-declare-the-coalescing-window-and-set-chunk-message-ids.md)
(0252's G2). Source design: magic-cli-remote `docs/reports/0252-REPORT-jsonl-streams-and-a-canonical-event-schema-across-providers.md`
(cited as "0252", by section), its G1.

## Context and Problem Statement

gobble sends a tool's output only when the tool ends, so a client, and the phone behind magic-cli-remote, shows a spinner for the whole of a
long `go test` or build. This record decides how a running tool's output reaches a client while it runs, without changing a byte for a
client that does not ask for it. *(2026-11-29, Amendment A: restated by AD7: such a client gets ACP's standard snapshots while a local shell call runs, and today's bytes elsewhere.)* Lines are `1a2d0e0`'s; the SDK's are `v1.38.0`'s, the pin 0076 P1 moves gobble to.

### The owner's rulings

AskUserQuestion, 2026-11-29, quoted exactly with their labels:

* On the transport direction (0252): **"A: canonical events, JSONL where it pays (Recommended)"**. Option text: "Amend 0251 for its five
  blockers; then an append-only transcript log, one shared JSONL reader, batched frames, tool output as appends, and two gobble records
  (live tool output, declared coalescing). ~8 small records in 2 repos; WebSocket/relay/deflate unchanged."
* On timing: **"Draft now; ship their names in acpext/v0.7.0 (Recommended)"**. Option text: "One acpext tag instead of two; the records
  are drafted and decided now, built alongside 0076's early phases."

### Findings

* **F1. Output leaves only at the tool's end.** `updates.event` sends `ToolRun` as a bare `in_progress` update
  (`acpserver/prompt.go:111-114`) and the content only on `ToolEnd`, with the terminal status (`:115-136`). The agent has no event between
  them: the sealed set is `agent/event.go:10-11`, `:134-144`, and `runTool` calls `tl.Run` synchronously between `ToolRun` and `ToolEnd`
  (`agent/agent.go:1137-1150`). Calls run one after another (`:1031-1035`).
* **F2. The shell tools already see every byte.** `runShell` (`tool/builtin/shell.go:65-123`) gives the process one `spill` as stdout and
  stderr (`:82-88`); `spill.Write` (`tool/builtin/output.go:48-67`) is called from exec's copy goroutine as the command writes. The result
  is built at the end: CRLF to LF (`shell.go:168`), the tail, the status line (`:165-200`). `bash` and `powershell` both run through it
  (`bash.go:33`, `powershell.go:30`).
* **F3. ACP's standard live path is the client terminal, and Magic does not offer it.** With `tools.bash.useClientTerminal` and a client
  that offers `terminal`, bash runs through `terminal/*` (`shell.go:78-80`, `:211-272`) and the running call carries the terminal's id
  (`prompt.go:157-165`), which the client "displays live output as it's generated" (ACP tool-calls page, fetched 2026-11-29). Magic
  turns `terminal` off for gobble (magic-cli-remote `internal/provider/gobble/gobble.go:42-48`, `:45`), so gobble runs locally and
  confined, and ACP's v2 Preview removes the client terminal methods (0076-PLAN, "Conformance against the v2 Preview", its V3).
* **F4. ACP v1 has no append.** The tool-calls page: "`content` on `tool_call_update` replaces the whole array", and "All fields except
  `toolCallId` are optional in updates. Only the fields being changed need to be included." The schema says "Replace the content
  collection." (acp-go-sdk2 `schema/schema.json:425`); `WithUpdateContent` replaces, and an update without it leaves the collection as it
  was (`helpers.go:994-1004`). `SessionToolCallUpdate` carries `_meta` as `map[string]any` and `content` with `omitzero`
  (`types_gen.go:15258-15267`), so an update holding only `toolCallId` and `_meta` is valid ACP.
* **F5. The SDK's standard producer sends replace-whole snapshots.** `ToolCallStream` (`toolstream.go:22-40`) sends the call's whole state
  at most every 250 ms, its live text bounded to the last 1 MiB (`:13-20`), because "ACP v1 has no update that appends".
* **F6. The cost, verified.** 0252 §3.3's script (`<scratch>/jsonl-streams/measure_tool_stream.py`), re-run unchanged on this Mac
  (`<scratch>/g-g1g2/toolstream-rerun.out`), prints 0252's table to the byte: on a 2,000-line run (147,800 B) at 80 ms, hop 1's
  replace-whole snapshots are 125 frames, 9,467,215 B raw, 1,035,708 B deflated. Its "append delta" row (158,925 B) is the phone's
  canonical line, not hop 1. Measured here on the same lines with ACP's envelope (`<scratch>/g-g1g2/measure_gobble_append.py`, output
  `gobble-append.out`; raw bytes include each frame's LF, so the first row is 9,467,215 + 125):

  | Hop 1 shape, 2,000 lines over 10 s | Frames | Raw | Deflated |
  | :--- | ---: | ---: | ---: |
  | replace-whole, 80 ms (0252's row) | 125 | 9,467,340 | 1,035,708 |
  | replace-whole, 250 ms (the SDK's default, F5) | 40 | 3,080,560 | 336,942 |
  | `_meta.gobble.append`, 80 ms | 125 | 176,050 | 20,989 |
  | `_meta.gobble.append`, 50 ms (gobble's window) | 200 | 191,800 | 22,800 |

  Hop 1 is an uncompressed pipe (0252 §3.3), so raw bytes are what gobble writes and Magic parses: appends at gobble's own window are 16
  times smaller than the SDK's default snapshots and 49 times smaller than 0252's.
* **F7. gobble's extension contract already carries `_meta.gobble` members.** `acpext.MetaKey` is `"gobble"` (`acpext/types.go:5-6`);
  `CapabilitiesMeta` is `initialize`'s `agentCapabilities._meta.gobble` (`:8-13`), built by `Capabilities` (`acpserver/agent.go:525-548`);
  `Initialize` keeps the client's capabilities (`:552-568`, `:559`); a member is attached as `compactreport.go:152-161` does, through
  `jsonx.SetMember` (0039-MADR D15). ACP's extensibility page: "Implementations SHOULD use the `_meta` field in capability objects to
  advertise support". `agent` may not import `acpext` (archtest rule 12, `internal/archtest/check_test.go:251-257`;
  `agent/event.go:111-112`).
* **F8. Nothing of a live stream is persisted today.** The writer records a tool's result at `ToolEnd` (`acpserver/agent.go:1270-1290`);
  `session/load` replays a call in its final state, its first line only (`acpserver/history.go:549-567`); the shell's spill file keeps the
  whole output (`output.go:12-17`, `:19-21`).
* **F9. The line CLI is an ACP client of gobble's own agent** (`internal/cli/agent.go:319-335`) and redraws a call's content on every
  `tool_call_update` (`internal/cli/view.go:150-164`); `acpclient` offers nothing but `session.compaction` (`acpclient/conn.go:57-63`,
  `:160`).
* **F10. 0076's minions.** The internal client advertises exactly the outer client's `fs` and `terminal` capabilities (0076-MADR R21); in
  spec mode a minion's `tool_call_update` is forwarded under its own id (R57, R150), held until its announcement (R125); in fallback the
  parent's `minion` call carries step titles only (0076-MADR, "Minion's work").

## Decision Drivers

* The owner's rulings: tool output as appends, in a gobble record; the names in `acpext/v0.7.0`, built beside 0076's early phases.
* A client that does not ask gets today's bytes, every frame and the session file. *(2026-11-29, Amendment A: restated by AD7.)*
* Standard ACP shapes where they exist (F3, F4); an extension only for what ACP v1 lacks, an append.
* Linear cost on hop 1 (F6), bounded per call, and a command never stalled by its client.
* One place for the text policy (CRLF, split characters, invalid UTF-8, binary), so every consumer sees the same bytes.

## Considered Options

* **A. A negotiated `_meta.gobble` append on standard `tool_call_update`** (0252 §5.5 a).
* **B. ACP's replace-whole snapshots** through acp-go-sdk2's `ToolCallStream`, to every client.
* **C. The client terminal**: Magic offers `terminal/*` and gobble runs bash there.
* **D. A gobble-native wire mode** beside ACP (0252 §5.5 b).

## Decision Outcome

Chosen option: "A", because it is the shape the owner's ruling and 0252 name, it is valid ACP for every client (F4), it costs a
non-offering client nothing, and it is linear on hop 1 (F6), where B is quadratic and C moves gobble's commands into another process. *(2026-11-29, Amendment A: for clients that do not offer A, the owner chose B as well, tail-capped and at 250 ms; O7, AD7.)*

### The decisions

* **D1. Negotiation.** A client offers `clientCapabilities._meta.gobble.toolOutputAppend: true`. gobble then answers
  `agentCapabilities._meta.gobble.toolOutputAppend: true` and streams that connection's sessions. Anything else, absent, `false` or
  malformed, is no offer, and `initialize` succeeds as today. *(2026-11-29, Amendment A: each member decoded on its own, AD8; the offer is per peer, AD9.)*
* **D2. Which tools.** `bash` and `powershell` running locally (F2). A call through the client's terminal sends no append: the terminal is
  its live view (F3). No other tool streams.
* **D3. The source.** `tool.Env` gains `Output func(p []byte)`, nil when nothing takes it; the shell's writer tees into it. The agent sets
  it only when `agent.Config.ToolOutput` is set, runs such a call's `Run` on a goroutine of its own, and yields a new event,
  `agent.ToolOutput{Call, Text, Stopped}`, from the turn's goroutine. With the field unset, `Run` is called as today and `Output` is nil. *(2026-11-29, Amendment A: superseded in part by AD1: the call runs on 0076's runner, every callback goes back to the turn goroutine, and `Output` is tagged `json:"-"`.)*
* **D4. The text policy, in the agent's sink.** CRLF to LF, a CR at a write's end held for the next byte (as `shell.go:168` does to the
  whole); a UTF-8 sequence split across writes held until complete; invalid bytes as U+FFFD (0039-MADR D2); ANSI and other control
  sequences unchanged, as the final content carries them; the first NUL byte stops the call's live output (`stopped: "binary"`); 1 MiB of
  live text per call (`toolOutputLiveMax`, the SDK's own default bound, F5), then `stopped: "limit"`. `Output` copies and never blocks.
* **D5. The frame.** A `session/update` `tool_call_update` with `toolCallId` and `_meta.gobble` alone: `acpext.ToolOutputMeta`, `append`
  the new text and `stopped` on the last live frame when one applies. Appends are coalesced per call with the text's constants, at most
  one per 50 ms and at most 4 KiB, cut on a character (`acpserver/coalesce.go:10-15`); full chunks go at once. *(2026-11-29, Amendment A: each append carries `offset`, AD2.)*
* **D6. Order and the keyframe.** Appends fall between the call's `in_progress` update and its terminal update; pending text is flushed
  before the terminal update and before any other update, the existing rule (`prompt.go:33-35`). The terminal update is today's, status
  and content, so a consumer replaces its live tail with it. *(2026-11-29, Amendment A: except after `stopped: "cancelled"`, AD5.)*
* **D7. Cancel, timeout and errors.** The tree is stopped as today; pending live text is flushed, then the terminal update. *(2026-11-29, Amendment A: on cancel, the `cancelled` marker comes between them, AD5.)* A failed send
  stops every later send, as today (`prompt.go:59-64`). A consumer that stops ranging the turn mid-call: the agent waits for `Run` to
  return and drops the rest. A panic in such a `Run` is re-raised on the turn's goroutine.
* **D8. Persistence and replay.** No entry for live output; the session file is byte-identical with or without the offer; `session/load`
  replays as today (F8); the spill file keeps the whole.
* **D9. Minions (0076).** The internal client offers `toolOutputAppend` when the outer client offered it and `subagents`; spec mode then
  forwards a minion's appends like any `tool_call_update`. Otherwise it does not offer, and 0076's frames stand.
* **D10. The names in `acpext/v0.7.0`** (0076 P3): `ClientCapabilitiesMeta` (`ToolOutputAppend`, and 0082's `Coalesce`),
  `CapabilitiesMeta.ToolOutputAppend`, `ToolOutputMeta` (`Append`, `Stopped`), `ToolOutputStop` with `ToolOutputStopLimit` (`"limit"`)
  and `ToolOutputStopBinary` (`"binary"`). *(2026-11-29, Amendment A: with `ToolOutputStopCancelled` and `ToolOutputMeta.Offset`; the exact tags are AD10's.)* `agent` keeps literals, held equal by an `acpserver` test, as `TestRetryCausesAreAcpexts` does.

### State table

| Row | Condition | Status | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- | :--- |
| O1 | Owner ruling **"A: canonical events, JSONL where it pays (Recommended)"**, option text above | decided | this record is 0252's G1: appends on standard ACP behind a negotiated `_meta.gobble` capability (D1 to D9) | none (scope) | none |
| O2 | Owner ruling **"Draft now; ship their names in acpext/v0.7.0 (Recommended)"** | decided | D10's names land in 0076 P3's `acpext/v0.7.0`, by the 0076 amendment this record proposes; this record's acpserver phase requires that tag | 0076 P3's `TestFramesRoundTrip` frames (amendment) | 0076 P3's PL0081a, PL0081b (amendment) *(2026-11-29, Amendment A: and PL0081c; AD10.)* |
| T1 | The client offers `toolOutputAppend: true` | decided | the answer carries `toolOutputAppend: true`; the session's local shell calls stream (D1) | `TestToolOutputAppend_0081/negotiated` (a golden passing acp-go-sdk2's `ValidateGolden`) | PT1: the answer leaves the member out |
| T2 | No offer: no `_meta`, no `gobble` member | decided | ~~every frame and the session file byte-identical to `1a2d0e0`'s for the same script~~ *(2026-11-29, Amendment A: superseded by row T2a.)* | `TestToolOutputAppend_0081/not_offered` (golden recorded at the base before any code) | PT2: stream whatever the offer |
| T3 | A malformed offer: `toolOutputAppend: "yes"`, `_meta.gobble` a string, unknown members | decided | no offer for that member; `initialize` succeeds; unknown members ignored | `…/malformed_offer` | PT3: a decode error fails `initialize` |
| T4 | `toolOutputAppend: false` | decided | as T2 | `…/offer_false` | PT4: the key's presence counts as an offer |
| T5 | `bash` or `powershell` running locally | decided | each write of stdout or stderr reaches `env.Output` as well as the spill (D2, D3) | `TestShellLiveOutput_0081/local` | PT5: the tee left out of `runShell` |
| T6 | `bash` in the client's terminal (F3) | decided | `Output` never called; the terminal reference as today | `TestShellLiveOutput_0081/client_terminal` (a fake `tool.Terminal`) | PT6: `runTerminal` writes the output to `Output` |
| T7 | Any other tool: built-ins, MCP tools, gobble's own | decided | no append; the result at the end as today | `TestToolOutputAppend_0081/other_tools_silent` (`read` on a large file) | PT7: `read` writes its content to `Output` |
| T8 | An append's frame | decided | `tool_call_update`, `toolCallId` and `_meta.gobble` (`append`, optional `stopped`) only (D5) | `…/negotiated` golden, `ValidateGolden` | PT8: the text sent as `content` |
| T9 | Order around the call | decided | appends only after `in_progress`, all flushed before the terminal update and before any other update (D6) | `…/order` | PT9: the terminal update sent before the flush |
| T10 | The terminal update of a streamed call | decided | equal to T2's terminal update for the same call (D6) | `…/negotiated` against `…/not_offered`'s last tool frame | PT10: the output block left out when streamed |
| T11 | Size and rate of appends | decided | at most 4 KiB of text, cut on a character, at most one per 50 ms but for full chunks (D5) | `TestToolOutputCoalesce_0081` (the coalescer's timer seam; a 64 KiB burst with 3- and 4-byte characters) | PT11: the cut at 4096 bytes, not on a character |
| T12 | A call's live text reaches 1 MiB | decided | the frame that reaches it carries `stopped: "limit"`; no append follows; the result unchanged (D4) | `TestLiveOutput_0081/limit` | PT12: no stop at the bound |
| T13 | The consumer does not pull while the command writes 2 MiB | decided | ~~every `Output` call returns at once; the command ends on time; pending text bounded by T12~~ *(2026-11-29, Amendment A: superseded by row T13a.)* | `TestLiveOutput_0081/never_blocks` | PT13: `Output` sends on an unbuffered channel |
| T14 | CRLF split across writes; a lone CR | decided | `\r\n` sent as `\n`, a trailing CR held for the next write; a lone CR kept (D4) | `TestLiveOutput_0081/crlf_split` | PT14: replace per write, nothing held |
| T15 | A character split across writes; invalid UTF-8 | decided | held until complete; each invalid byte U+FFFD (D4) | `…/split_rune`, `…/invalid_utf8` | PT15: no hold-back |
| T16 | ANSI escapes and other control sequences | decided | unchanged, escaped by the encoder (D4) | `…/ansi_passthrough` | PT16: ESC stripped |
| T17 | A NUL byte in the output | decided | the text before it sent with `stopped: "binary"`; nothing after; the result unchanged (D4) | `…/binary` | PT17: NUL sent as `\u0000` |
| T18 | Cancel or timeout mid-stream | decided | the tree stopped as today; pending text flushed; the terminal update as today (D7) *(2026-11-29, Amendment A: superseded: the cancel half by row T31, the timeout half by row T18a.)* | `TestToolOutputAppend_0081/cancel`, `…/timeout` | PT18: pending text dropped on cancel |
| T19 | A send fails mid-stream (the connection closed) | decided | later sends stop, as today; the tool runs to its end; the turn's error as today (D7) | `…/send_error` | PT19: the append path ignores the kept error |
| T20 | The consumer stops ranging the turn during a streamed call | decided | the agent waits for `Run`, drops the rest, ends the turn; no goroutine outlives it (D7) | `TestLiveOutput_0081/consumer_stops` | PT20: return without waiting |
| T21 | A panic in a streamed call's `Run` | decided | re-raised on the turn's goroutine, as an unstreamed call's panic reaches the consumer today (D7) | `TestLiveOutput_0081/panic` | PT21: the panic recovered and dropped |
| T22 | `agent.Config.ToolOutput` unset | decided | `env.Output` nil; `Run` called on the turn's goroutine as today (D3) | `TestLiveOutput_0081/off` | PT22: `Output` set whatever the field |
| T23 | The session file of a streamed turn | decided | byte-identical to the unstreamed turn's (test clock) (D8) | `TestToolOutputAppend_0081/session_file` | PT23: the writer records each append as a custom entry |
| T24 | `session/load` of a streamed call | decided | equal to the replay of the same unstreamed call (D8) | `…/replay` | PT24: the replay carries the whole result text |
| T25 | A minion's shell call; the outer client offered `subagents` and `toolOutputAppend` | decided | the internal client offers it; the minion's appends forwarded under its id, in order, after its announcement (D9) | `TestMinionToolOutput_0081/spec` | PT25: the internal client offers nothing |
| T26 | A minion in fallback mode, or an outer client that did not offer | decided | ~~the internal client does not offer; 0076's frames unchanged (D9)~~ *(2026-11-29, Amendment A: superseded by row T26a.)* | `…/fallback` | PT26: the offer made whatever the outer client offered |
| T27 | The line CLI (F9) | ~~**open: DN1**~~ *(2026-11-29, Amendment A: ruled, row T27a.)* | per DN1 | per DN1 | per DN1 |
| T28 | Two sessions streaming at once (minions in parallel) | decided | each append names its own call under its own session; each `updates` holds its own coalescers | T25's test with two minions | none: per-session state, no shared code to plant |
| T29 | The stop reasons `agent` spells as literals (archtest rule 12) | decided | literals held equal to `acpext`'s (D10) | `TestToolOutputStopsAreAcpexts_0081` | PT29: `"limit"` spelled `"limited"` in `agent` |
| X1 | Other ACP clients that do not offer the append | ~~**open: DN2**~~ *(2026-11-29, Amendment A: ruled, rows T37 to T40.)* | ~~per DN2; today's bytes until ruled~~ | T2 | T2's |
| X2 | MCP tools' `notifications/progress` | out of scope | progress messages, not output; a follow-up record if a server's progress is wanted live | none | none |
| X3 | The `_meta` key's name (the extensibility page's reverse-DNS SHOULD) | out of scope | gobble's contract keeps `"gobble"` (F7; 0039-MADR D15) | none | none |
| X4 | The phone and Magic's side | out of scope | magic-cli-remote's R5 and R6 (0251-MADR Amendment A) | none | none |
| X5 | An append mode in acp-go-sdk2 (0252's A1) | out of scope | not proposed: the ruling's option text names two repositories | none | none |
| X6 | Gobble's leading-edge first append, and a client-chosen window | out of scope | 0082 decides the window; both are follow-ups there | none | none |

Rows: 37 (O1, O2, T1 to T29, X1 to X6). Open: T27 (DN1), X1 (DN2). *(2026-11-29, Amendment A: 56 live, none open.)* Every other row is decided or out of scope.

### Consequences

* Good, because Magic and the phone get live output from gobble at linear cost (F6), and the final update stays the keyframe.
* Good, because every non-offering client, Zed or gobble's own CLI or an older Magic, gets today's bytes (T2). *(2026-11-29, Amendment A: restated by AD7: snapshots while a local shell call runs.)*
* Good, because the text policy lives in one sink (D4), tested without processes, the same on every host.
* Neutral, because a streamed call's `Run` moves to a goroutine of its own (D3); the unstreamed path is unchanged (T22). *(2026-11-29, Amendment A: on 0076's runner, AD1.)*
* Bad, because a standard client that offers nothing still sees no live output unless it offers terminals (X1, DN2). *(2026-11-29, Amendment A: superseded: AD7 gives it snapshots.)*
* Bad, because the acpserver phase waits for `acpext/v0.7.0` (O2), which the owner tags in 0076 P3.

### Confirmation

The PLAN's phases: every decided row's test, red at its base or from its plant; every plant caught by the plant tool with its row tag;
the gates, `go test -count=1 ./...` on the Windows laptop among them; `code-reviewer` within two passes. The 0076 amendment's frames in
`acpext`'s `TestFramesRoundTrip`.

## Pros and Cons of the Options

### A. A negotiated `_meta.gobble` append

* Good, because every frame is valid ACP v1 (F4), and a client that does not know the member keeps the call's state as ACP defines it.
* Good, because it is linear: 191,800 B for the 2,000-line run at gobble's window (F6).
* Good, because it follows gobble's existing contract (F7) and costs a non-offering client nothing. *(2026-11-29, Amendment A: restated by AD7.)*
* Bad, because it is gobble's own: other agents' clients learn one more member.

### B. ACP's replace-whole snapshots to every client

* Good, because it is ACP's own shape and acp-go-sdk2 already produces it (F5).
* Bad, because it is quadratic in a call's output: 3,080,560 B at the SDK's 250 ms on the same run, 16 times A (F6).
* Bad, because it changes every client's bytes, and the line CLI would redraw the whole content on each snapshot (F9). *(2026-11-29, Amendment A: the owner accepted the change for clients that do not offer A, AD7; the CLI draws only the terminal update, T41.)*

### C. The client terminal

* Good, because it is ACP v1's standard live path, already built in gobble (F3).
* Bad, because the command runs in Magic's process, outside gobble's process tree, spill and confinement, and Magic re-sends the buffer
  whole in each update (0252 F3).
* Bad, because ACP's v2 Preview removes the client terminal methods (F3).

### D. A gobble-native wire mode

* Bad, because gobble would speak two protocols, and the canonical schema would live in two repositories (0252 §5.5 b).

## More Information

### Decisions needed

Three options each, recommended first.

* *(2026-11-29: ruled, option 1; Amendment A, O6.)* **DN1. The line CLI's live output (T27).** (1) Not in this record: the CLI offers nothing, and draws as today; a follow-up record after
  0076 P11a, which rewrites the CLI's buffers. Cost: gobble's own CLI shows no live output yet. (Recommended.) (2) The CLI offers the
  append and draws a live tail, the last 10 lines under the call's header, replaced by the final content at the end. Cost: a CLI phase
  interleaved with 0076 P11a's buffer work, with the pty and conpty probes. (3) The CLI offers it and prints every line as it comes,
  skipping the final output block. Cost: a large output floods scrollback, and the CLI must tell the output block from the summary.
* *(2026-11-29: ruled with an option of the owner's, standard snapshots tail-capped at 250 ms; Amendment A, O7.)* **DN2. Other ACP clients without the offer (X1).** (1) Today's bytes; the client terminal stays the standard live path for clients that
  offer terminals. (Recommended.) (2) A second offer, `_meta.gobble.toolOutputSnapshots`, for ACP's replace-whole snapshots through
  acp-go-sdk2's `ToolCallStream` at 250 ms. Cost: 16 times A's bytes (F6), another mode to test, two more `acpext` names. (3) Snapshots to
  every client that offers no terminal, unasked. Cost: it breaks T2's byte-for-byte rule, and the line CLI redraws each snapshot (F9).

### What magic-cli-remote's R5 and R6 rely on

The offer in `clientCapabilities` (its `gobble.go:42-48`); a `MetaHandler` that sees `tool_call_update`, which `_meta` reaches today only on
`session_info_update`, `compaction_update` and a prompt's result (0252 L6); `ToolOutputMeta` and `ToolOutputStop` from `acpext/v0.7.0`; the
terminal update as the keyframe (D6).

### Evidence index

| Claim | Source |
| :--- | :--- |
| F1 | `acpserver/prompt.go:33-35`, `:111-136`; `agent/event.go:10-11`, `:134-144`; `agent/agent.go:1031-1035`, `:1137-1150` |
| F2 | `tool/builtin/shell.go:65-123`, `:82-88`, `:165-200`, `:168`; `tool/builtin/output.go:48-67`; `bash.go:33`; `powershell.go:30` |
| F3 | `tool/builtin/shell.go:78-80`, `:205`, `:211-272`; `acpserver/prompt.go:157-165`; magic-cli-remote `5ace3995` `internal/provider/gobble/gobble.go:42-48`; 0076-PLAN "Conformance against the v2 Preview" |
| F4 | ACP tool-calls page (2026-11-29); acp-go-sdk2 `v1.38.0` `schema/schema.json:425`, `helpers.go:994-1004`, `types_gen.go:15258-15267` |
| F5 | acp-go-sdk2 `v1.38.0` `toolstream.go:13-40` |
| F6 | `<scratch>/g-g1g2/toolstream-rerun.out`; `<scratch>/g-g1g2/measure_gobble_append.py`, `gobble-append.out` |
| F7 | `acpext/types.go:5-13`; `acpserver/agent.go:525-568`; `acpserver/compactreport.go:152-161`; `internal/archtest/check_test.go:251-257`; ACP extensibility page |
| F8 | `acpserver/agent.go:1270-1290`; `acpserver/history.go:549-567`; `tool/builtin/output.go:12-21` |
| F9 | `internal/cli/agent.go:319-335`; `internal/cli/view.go:150-164`; `acpclient/conn.go:57-63`, `:160` |
| F10 | 0076-MADR R21, R57, R125, R150, "Minion's work" |

## Amendment A, 2026-11-29 (record pass 2)

**Why.** The missing-cases review of this record returned NOT YET; the coordinator relayed it with five owner rulings. Text above that
this amendment changes is annotated in place, not rewritten; where the two differ, this amendment holds.

### The owner's rulings

AskUserQuestion, 2026-11-29, quoted exactly with their labels:

* D3, the tool runner (the review's Blocking race): **"One runner shared with 0076; callbacks go back to the turn (Recommended)"**.
  Option text: "Reuse 0076's concurrent tool runner; every tool callback is handed back to the turn goroutine, so shared state has one
  writer. Race test plus a plant."
* Cancel: **"A 'cancelled' stop marker; the phone keeps its live text (Recommended)"**.
* Lost appends: **"An offset on each append (Recommended)"**.
* DN1, the line CLI: **"Not in this record; after 0076's CLI phase (Recommended)"**.
* DN2, other clients: **"Standard snapshots, tail-capped and coalesced at 250 ms (Recommended)"**. Option text: "Standard ACP
  replace-whole updates during the tool, limited to gobble's kept tail (2,000 lines / 50 KB) and sent at most every 250 ms like the SDK's
  own ToolCallStream; appends stay the negotiated optimisation. Goldens change; the 'byte-identical' rule is restated." The owner chose it
  after asking for the pros and cons on idiom, standards adherence and future-proofing.

### Further findings

* **F11. The race.** With a call's `Run` off the turn goroutine (D3), the client terminal's `created` callback
  (`acpserver/clientterm.go:39-41`) runs on the tool's goroutine and calls `updates.terminal`, which writes `u.terms` and sends
  (`acpserver/prompt.go:157-165`), while the turn goroutine reads and sends too: two writers of `updates`' state.
* **F12. 0076 builds the runner and the callbacks.** `runTools` runs a run of consecutive `Concurrent` calls as one batch, each `ToolEnd`
  on the loop goroutine as it ends (0076-MADR R30, its P7); `tool.Env.Progress` and `agent.Config.Progress` carry a running call's state,
  and `builtin.Tail` bounds text by the tools' kept tail (0076-PLAN P5b): `maxLines` 2,000 and `maxBytes` 50 KiB
  (`tool/builtin/builtin.go:23-24`), the tail kept on whole lines (`tool/builtin/truncate.go:43-78`).
* **F13. Why acp-go-sdk2's `ToolCallStream` is followed as a pattern, not used as a type.** (a) `StartToolCallStream` sends the
  `tool_call` itself (`toolstream.go:101-137`), where gobble's goes out at `ToolStart`, before approval (`acpserver/prompt.go:96-105`).
  (b) Its sender writes from a goroutine of its own (`toolstream.go:22-40`), where gobble's order rule (T9) and first-error rule
  (`prompt.go:59-64`) live with `updates`. (c) Its bound is 1 MiB of bytes; the ruling's is gobble's kept tail. (d) Its `Finish` writes
  the whole state, live text included, where gobble's terminal update is today's content (D6). Its pattern is kept: the call's whole state
  each time, the live text as one text item, the latest state at most every 250 ms.
* **F14. No existing golden carries a tool call.** Of the 26 `.golden` files at `1a2d0e0` outside `docs/`, none holds a `tool_call` frame,
  so the snapshot ruling changes no existing golden; the new ones are this record's, under `acpserver/testdata/tooloutput/`.
* **F15. The offer is per peer after 0076 P2.** `Agent.client` (`acpserver/agent.go:559`) moves into a per-connection `peer` (0076-MADR
  R88, its P2, `TestTwoPeersKeepTheirCapabilities_0076`).
* **F16. `ResumeSession` replays nothing** (`acpserver/agent.go:1528`), and ACP v1 has no catch-up for a client that reconnects mid-tool.

### The amended decisions

* **AD1. One runner; callbacks on the turn goroutine (O3; supersedes D3's "on a goroutine of its own").** A streamed call runs on 0076's
  concurrent tool runner (R30) as a batch of one; if this record's P1 lands before 0076 P7, it builds that runner's single-call path, which
  P7 extends to batches. Every callback a running tool makes, `Env.Output`, 0076's `Env.Progress` and the client terminal's `created`, is
  handed back to the turn goroutine, which alone writes `updates`' state and sends. `Env.Output` is tagged `json:"-"`, as `Env`'s other
  function fields are (`tool/tool.go:148-162`).
* **AD2. `offset` and the gap rule (O5).** Each append carries `offset`: the bytes of live text gobble sent for the call before it, after
  D4's policy, from 0 *(2026-11-29, Amendment C: the UTF-8 bytes of the decoded string, CD6.)*. A stop marker carries the offset where the call stopped. gobble's appends on one connection are contiguous (T36).
  A consumer holding `n` bytes for the call: at `offset == n` it appends; at `offset < n` it drops the append's first `n − offset` bytes,
  a repeat; at `offset > n`, a gap, it keeps what it holds, marks it incomplete, takes no more appends for the call, and lets the terminal
  update replace it (after `cancelled`, it keeps it beside the update, marked incomplete). A gap arises only downstream of gobble.
* **AD3. Held bytes at `Run`'s end, split sequences, UTF-16.** When `Run` returns, the sink flushes what it holds before `ToolEnd`: a held
  CR as a CR, each byte of a held partial character as U+FFFD (T33). An ANSI sequence split across appends passes byte for byte; no
  sequence is held whole (T34). UTF-16LE output, a Windows program's, stops live output as binary at its first NUL (T35).
* **AD4. Redaction's join point.** If live output is ever redacted, the redaction joins at D4's sink, so appends, snapshots and any later
  CLI drawing see the same text (X7).
* **AD5. Cancel (O4; supersedes D7's cancel and T18's cancel half).** Pending text is flushed, then one append with `stopped:
  "cancelled"` (an empty `append` when nothing was pending) *(2026-11-29, Amendment C: always a separate, empty append, CD5.)*, then the terminal update as today. A consumer that saw `cancelled` keeps its
  live text and shows the terminal update's content beside it, not in its place. A timeout keeps T18's rule (T18a).
* **AD6. The line CLI (O6; DN1).** No live output in this record. The CLI draws a call's content once, at its terminal update, as 0076
  R101 and R109 flush a minion's tool call as one whole block; a snapshot draws nothing (T41). Live drawing is a follow-up after 0076 P11a.
* **AD7. Standard snapshots for every client that does not offer appends (O7; supersedes X1).** While a local shell call runs, gobble
  sends ACP replace-whole `tool_call_update`s: `content` one text item holding `builtin.Tail` of the live text; at most one per 250 ms per
  call, the first no earlier than 250 ms after `in_progress`, none when the text has not changed since the last (T37 to T39). Binary output
  or the 1 MiB live bound stops them, the last snapshot standing; *(2026-11-29, Amendment D: the bound no longer stops them: DD1.)* a cancel sends the terminal update as today (T40). A client that offers
  appends gets appends and no snapshot. **The byte rule, restated** (it supersedes every "byte-identical" and "today's bytes" claim above):
  a client that offers nothing gets, compared with the phase's base, the same `initialize`, the same frames outside a running local shell
  call, the same terminal updates and the same session file; inside a running call, the snapshots of T37 to T39. **Goldens that change:**
  none of the existing ones (F14); new goldens under `acpserver/testdata/tooloutput/`. 0082's `messageId` goldens are 0082's.
* **AD8. Each offer member decoded on its own** (T3a; 0082 W3a): a malformed `coalesce` does not void a valid `toolOutputAppend`, nor the
  reverse.
* **AD9. The offer is per peer (F15)** once 0076 P2 has landed: a session streams by the offer of the peer that opened it (T32).
* **AD10. The proposed amendment to 0076 P3, exact,** for the coordinator to carry into 0076; 0082-MADR's Amendment A holds the same text:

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

### Amended and new rows

Superseded rows above are annotated in place: T2, T13, T18, T26, T27, X1 (6). T3 stands, beside T3a.

| Row | Condition | Status | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- | :--- |
| O3 | Owner ruling **"One runner shared with 0076; callbacks go back to the turn (Recommended)"**, option text above | decided | AD1 | T30 | PT30 |
| O4 | Owner ruling **"A 'cancelled' stop marker; the phone keeps its live text (Recommended)"** | decided | AD5 | T31 | PT31 |
| O5 | Owner ruling **"An offset on each append (Recommended)"** | decided | AD2 | T36 | PT36 |
| O6 | Owner ruling on DN1, **"Not in this record; after 0076's CLI phase (Recommended)"** | decided | AD6 | T41 | PT41 |
| O7 | Owner ruling on DN2, **"Standard snapshots, tail-capped and coalesced at 250 ms (Recommended)"**, option text above | decided | AD7 | T37 to T40 | theirs |
| T2a | A client that offers nothing | decided | AD7's restated rule, compared with the phase's base | `TestToolOutputAppend_0081/not_offered` against a golden recorded at the phase's base, the snapshot timer driven by the seam | PT2: appends sent whatever the offer |
| T3a | One offer member malformed beside a valid one (`{"toolOutputAppend":true,"coalesce":"yes"}`, and the reverse) | decided | the valid member holds; the malformed one is no offer (AD8) | `…/malformed_sibling` | PT3a: the whole struct decoded at once |
| T13a | The consumer pulls nothing while the command writes 2 MiB | decided | every `Output` call returns, and the command ends, before the consumer's first pull; no duration is asserted | `TestLiveOutput_0081/never_blocks` | PT13: `Output` sends on an unbuffered channel |
| T18a | A timeout mid-stream | decided | the tree stopped; pending text flushed; the terminal update as today, its content the output's tail and `[stopped after …]`; no stop marker | `…/timeout` | PT18: pending text dropped at the timeout |
| T26a | A minion whose internal client did not offer appends (fallback, or an outer client without the offer) | decided | the minion's snapshots (T37) cross the internal connection; spec mode forwards them as R150 forwards `tool_call_update`; fallback shows step titles only | `TestMinionToolOutput_0081/fallback`, `…/spec_snapshots` | PT26: the offer made whatever the outer client offered |
| T27a | The line CLI (O6) | decided | AD6 | T41 | PT41 |
| T30 | A callback from the runner's goroutine: `Output`, `Progress`, the client terminal's `created` (F11) | decided | run on the turn goroutine; `updates` has one writer (AD1) | `TestToolOutputAppend_0081/client_terminal_race` under `-race` (a client terminal, `Config.ToolOutput` set) | PT30: `created` calls `updates.terminal` on the runner's goroutine |
| T31 | Cancel mid-stream (O4) *(2026-11-29, Amendment C: superseded by T31a.)* | decided | AD5: the flush, the `cancelled` marker, the terminal update as today | `…/cancel_keyframe` | PT31: no stop marker on cancel |
| T32 | Two peers on one `Agent`, one offering appends and one not (after 0076 P2) | decided | each session streams by its own peer's offer (AD9) | `TestToolOutputPerPeer_0081`, modelled on `TestTwoPeersKeepTheirCapabilities_0076` | PT32: the offer kept on the `Agent`, read by both peers |
| T33 | A CR or a partial character held when `Run` returns | decided | flushed before `ToolEnd`: the CR as a CR, each byte of the partial character as U+FFFD (AD3) | `TestLiveOutput_0081/held_at_end` | PT33: the held bytes dropped |
| T34 | An ANSI sequence split across two appends | decided | byte for byte; the appends' concatenation equals the output (AD3) | `…/ansi_split` | PT34: a trailing ESC dropped |
| T35 | UTF-16LE output on Windows | decided | the first NUL stops live output as binary; the result as today (AD3) | `TestShellLiveOutput_0081/utf16le` under g16 on the Windows laptop, and the sink's unit case on every host | PT35: NUL bytes skipped instead of stopping |
| T36 | Each append's `offset` (O5) | decided | AD2: from 0, contiguous, after D4; a stop marker at the stopping offset | `TestToolOutputAppend_0081/offset` | PT36: the offset counted in raw bytes, before D4 |
| T37 | A client without the append offer; a local shell call running (O7) | decided | replace-whole snapshots of `builtin.Tail` of the live text (AD7) | `TestToolOutputSnapshot_0081/tail_capped` (3 MB of output) *(2026-11-29, Amendment C: the tail is the second block, after T37b's summary.)* | PT37: the whole live text sent |
| T38 | The snapshots' rate | decided | at most one per 250 ms per call; the first no earlier than 250 ms after `in_progress`; none when unchanged | `…/rate` (the timer seam) | PT38: the interval at 50 ms |
| T39 | A call that ends within 250 ms | decided | no snapshot; its frames equal the phase's base | `…/fast_call` | PT39: a snapshot at `in_progress` |
| T40 | Binary output, the 1 MiB bound or a cancel, for a snapshot client | ~~decided~~ *(2026-11-29, Amendment C: the 1 MiB bound: **open**, pending the owner's ruling, CD8; binary and cancel: T40a.)* *(2026-11-29, Amendment D: decided: no stop for a snapshot client, rows T40b to T40d.)* | snapshots stop, the last one standing; a cancel's terminal update as today | `…/stops` | PT40: snapshots go on after a NUL |
| T41 | The line CLI receiving snapshots | decided | a call's content drawn only at its terminal update; a snapshot draws nothing; the CLI's goldens unchanged (AD6) | `TestCLIToolSnapshots_0081` (`internal/cli`: a snapshot, then the terminal update; the output equals the terminal-only drawing) | PT41: content drawn on every update |
| X7 | Redaction of live output | out of scope | AD4: if added, at D4's sink | none | none |
| X8 | A client that reconnects mid-tool | out of scope | no catch-up: ACP v1 has none (F16); a load replays the final state (T24) | none | none |

Rows now: 56 live (37 − 6 superseded + 25 above). Open: none. *(2026-11-29, Amendment C: 60 live; T40 open in part.)* The record stays `proposed` until the owner accepts it.

### Further evidence

| Claim | Source |
| :--- | :--- |
| F11 | `acpserver/clientterm.go:39-41`; `acpserver/prompt.go:157-165` |
| F12 | 0076-MADR R30; 0076-PLAN P5b, P7; `tool/builtin/builtin.go:23-24`; `tool/builtin/truncate.go:43-78` |
| F13 | acp-go-sdk2 `v1.38.0` `toolstream.go:22-40`, `:101-137`; `acpserver/prompt.go:59-64`, `:96-105` |
| F14 | the 26 `.golden` files outside `docs/` at `1a2d0e0`, searched for `tool_call`: none |
| F15 | 0076-MADR R88; 0076-PLAN P2 |
| F16 | `acpserver/agent.go:1528` |

## Amendment C, 2026-11-29 (record pass 3)

**Why.** The owner approved record pass 3 ("Approve pass 3, then bring me the plans (Recommended)"); the delta check returned this record
NOT YET with one Blocking finding, the running snapshot's shape, which the owner ruled. Text above that this amendment changes is
annotated in place; where the two differ, this amendment holds.

### The owner's ruling

AskUserQuestion, 2026-11-29, quoted exactly with its label: **"Same shape as the final update (Recommended)"**. Option text: "A summary
block (the latest non-empty line, cut to the summary size) first, then the tail; matches 0008 so the phone shows the newest line."

### Further findings

* **F17. The terminal update's shape.** `resultContent` puts a self-contained summary of at most `maxSummary` (400) bytes first, then the
  diffs or the output (`acpserver/prompt.go:22-27`, `:197-217`), as 0008-MADR D19 item 3 asks from F24: the phone shows a call's title and
  the first 400 or 600 bytes of its first text block.
* **F18. 0008's snapshot rule.** 0008-MADR F23 has every update state its whole current value, so that any one lost update is repaired by
  the next (D19 item 2).
* **F19. Print mode passes updates through.** In `stream-json`, print mode writes each update's params as one line
  (`internal/cli/print.go:53-55`), so a running call's snapshots become lines of its output; the README (`README.md:54-56`) and the
  terminal-mode guide (`docs/guides/terminal-mode.md:211-218`) describe that output.

### The amended decisions

* **CD1. A snapshot has the terminal update's shape (the ruling; amends AD7).** Each running snapshot's `content` is two text blocks: first
  a summary, the live text's last non-empty line cut to `maxSummary` bytes on a character (`cutBytes`, `prompt.go:253-260`); then
  `builtin.Tail` of the live text (T37b).
* **CD2. Appends supersede 0008 F23's snapshot-shaped rule for a client that offers them.** An append states only what is new; `offset`
  (AD2) is the repair for a lost one, and the terminal update stays a whole snapshot, the keyframe. A client that does not offer appends
  keeps F23's rule: each snapshot states the call's whole current state.
* **CD3. No snapshot after the terminal update.** At `ToolEnd` a due snapshot is cancelled and a fired one that has not yet sent is
  dropped, so nothing for the call follows its terminal update (T42).
* **CD4. Print mode's `stream-json` shows snapshots** (F19): `gobble -p --output-format stream-json` prints a running local shell call's
  snapshots as lines, in order, before its terminal update; `text` and `json` output are unchanged (T44). The README and the guide say so.
* **CD5. The `cancelled` marker is an append of its own (clarifies AD5).** Pending text goes out in its own appends first; the marker is a
  separate append with an empty `append`. T31a accepts only that shape.
* **CD6. `offset` counts UTF-8 bytes of the decoded string (clarifies AD2):** the length, in UTF-8, of the `append` values a consumer
  decodes, U+FFFD counted as its three bytes.
* **CD7. A snapshot client loses its live text on cancel.** ACP's replace rule makes the cancelled terminal update replace the last
  snapshot, so the live text is gone from such a client's view; Magic is one until its R6 makes it an append client.
* **CD8. T40 is reopened in part.** *(2026-11-29, Amendment D: ruled; DD1.)* Its 1 MiB bound for a snapshot client waits for the owner's ruling, which follows research on how
  other agents handle it (the coordinator relays it); its binary and cancel halves are T40a, decided.
* **CD9. The 0076 P3 proposal (AD10) gains a plant:** **PL0082b**, `CapabilitiesMeta.Coalesce` without `omitzero`, so every answer that offers nothing carries `"coalesce":null`; the existing answer frame catches it.
* **CD10. The plant tool's fallback**, until go-shared's 0004 lands, is the scratch copy 0076 uses, `<scratch>/g0076/tools-draft/plant.py`.

### Amended and new rows

T31 is superseded by T31a; T37's test checks the tail as the second block; T40 is annotated in place: its bound half open.

| Row | Condition | Status | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- | :--- |
| O8 | Owner ruling **"Same shape as the final update (Recommended)"**, option text above | decided | CD1 | T37b | PT37b |
| T31a | Cancel mid-stream | decided | pending text in its own appends, then a separate append `{"append":"","offset":n,"stopped":"cancelled"}`, then the terminal update as today (CD5) | `TestToolOutputAppend_0081/cancel_keyframe`, which fails on any other shape | PT31: no stop marker on cancel |
| T37b | A running snapshot's content (O8) | decided | two text blocks: the last non-empty line cut to `maxSummary` bytes, then the tail (CD1) | `TestToolOutputSnapshot_0081/summary_first` (output ending in blank lines; a last line over 400 bytes with multibyte characters) | PT37b: the tail sent alone, no summary block |
| T40a | Binary output or a cancel, for a snapshot client | decided | snapshots stop, the last one standing; a cancel's terminal update as today, the live text lost (CD7) | `…/stops` (binary and cancel cases) | PT40: snapshots go on after a NUL |
| T42 | A snapshot due or fired when the call ends | decided | cancelled or dropped; nothing for the call after its terminal update (CD3) | `…/no_late_snapshot` (the timer seam fires as `ToolEnd` arrives) | PT42: the snapshot timer not stopped at `ToolEnd` |
| T44 | Print mode, `-p --output-format stream-json`, during a local shell call over 250 ms | decided | the snapshots appear as lines, in order, before the terminal update; `text` and `json` output unchanged (CD4) | `TestPrintStreamJSONSnapshots_0081` (`internal/cli`, the timer seam) | PT44: print mode drops non-terminal `tool_call_update` lines |

Rows now: 60 live (56 − 1 superseded + 5 above; T40 stays, reopened in part). **Open: T40**, its 1 MiB bound for a snapshot client,
pending the owner's ruling. *(2026-11-29, Amendment D: ruled; none open.)*

### Further evidence

| Claim | Source |
| :--- | :--- |
| F17 | `acpserver/prompt.go:22-27`, `:197-217`, `:253-260`; 0008-MADR F24, D19 item 3 |
| F18 | 0008-MADR F23, D19 item 2 |
| F19 | `internal/cli/print.go:53-55`; `README.md:54-56`; `docs/guides/terminal-mode.md:211-218` |

## Amendment D, 2026-11-29 (record pass 4)

**Why.** T40, the 1 MiB bound for a snapshot client, was left open for research on how other agents limit live output. The owner
commissioned it and ruled. Text above that this amendment changes is annotated in place.

### The owner's ruling

AskUserQuestion, 2026-11-29, on T40, quoted exactly with its label: **"Snapshots: rolling tail; appends: stop at 1 MB, tail comes in the final result (Recommended)"**. Option text: "Snapshot clients keep seeing the latest 2,000 lines / 50 KB (every 250 ms, 'N bytes omitted' marker), memory at the existing 100 KB; append clients stop at 1 MB with `stopped: limit`, and the final update carries the tail."

### Further findings

* **F20. How others limit live output** (the research of 2026-11-29, relayed by the coordinator; its table's directory,
  `<scratch>/live-output-limits/`, was empty when this amendment was written, so the findings are cited as relayed):
  * ACP's terminal `outputByteLimit` truncates from the beginning and keeps the end.
  * pi, kilocode, opencode, gemini-cli and grok keep a rolling tail for their preview views.
  * Stop-and-freeze appears only in append streams: goose at 256 KiB, codex at 10,000 deltas, acp-go-sdk2's `ToolCallStream` at 1 MiB.
  * Update rates run from 68 to 250 ms.
* **F21. gobble's own bounds.** A command's output keeps its last `tailKeep` bytes in memory, `2 * maxBytes`, 100 KiB
  (`tool/builtin/output.go:44-46`); the spill file holds up to `spillCap`, 256 MiB (`:19-21`).

### The amended decisions

* **DD1. Snapshot clients: a rolling tail, no stop at 1 MiB (the ruling; supersedes AD7's "the 1 MiB live bound stops them" and D4's
  1 MiB stop for these clients).** Snapshots go on to the call's end, at most one per 250 ms (T38). Each is CD1's two blocks: the summary
  first, then `builtin.Tail` of the text kept, which begins with a line `[N bytes omitted]` when the head was dropped, `N` the live bytes
  before the block's first byte. The text kept per call is at most `tailKeep`, 100 KiB, the oldest bytes dropped and counted. To do that the
  agent's sink takes a mode: `agent.Config.ToolOutput` becomes `agent.ToolOutputMode` (`ToolOutputOff`, `ToolOutputAppend`,
  `ToolOutputTail`), and `agent.ToolOutput` gains `Omitted int64`; `builtin` exports `TailKeep` (the 100 KiB) so the agent and `acpserver`
  share one constant. Binary output still stops snapshots (T40a).
* **DD2. Append clients: stop at 1 MiB (as D4 and T12), and the terminal update carries the tail.** The append that reaches 1 MiB carries
  `stopped: "limit"`; no append follows; the terminal update is today's, whose content holds the output's tail (`resultContent`), the
  keyframe after the stop (T12a).

### Amended and new rows

T40 is decided in place, by T40b to T40d.

| Row | Condition | Status | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- | :--- |
| O9 | Owner ruling **"Snapshots: rolling tail; appends: stop at 1 MB, tail comes in the final result (Recommended)"**. Option text: "Snapshot clients keep seeing the latest 2,000 lines / 50 KB (every 250 ms, 'N bytes omitted' marker), memory at the existing 100 KB; append clients stop at 1 MB with `stopped: limit`, and the final update carries the tail." | decided | DD1, DD2 | T12a, T40b to T40d | theirs |
| T12a | An append client; a long build writing 3 MiB | decided | appends stop at 1 MiB with `stopped: "limit"`; the terminal update as today, its content the output's tail (DD2) | `TestToolOutputAppend_0081/long_build` | PT12a: the terminal update after a limit stop carries the summary alone |
| T40b | A snapshot client; a long build writing 3 MiB | decided | snapshots go on past 1 MiB to the call's end, at most one per 250 ms, each the summary then the tail (DD1) | `TestToolOutputSnapshot_0081/long_build` (the timer seam ticking through the run) | PT40b: snapshots freeze at 1 MiB |
| T40c | A snapshot whose kept text lost its head | decided | the tail block's first line is `[N bytes omitted]`, `N` the live bytes before the block; no marker when nothing was dropped (DD1) | `…/omitted_marker` (`N` checked against the bytes written) | PT40c: the marker left out |
| T40d | The text kept for a snapshot client's call | decided | at most `TailKeep`, 100 KiB, in the agent's pending text and in `acpserver`'s kept text, the oldest dropped and counted in `Omitted` (DD1) | `TestLiveOutput_0081/tail_mode_bounded` (3 MiB written; the kept length never above `TailKeep`; `Omitted` equals the bytes dropped) | PT40d: the whole text kept |

Rows now: 64 live (60 + O9, T12a, T40b, T40c, T40d; T40 decided in place). **Open: none.** The record stays `proposed` until the owner
accepts it.

### Further evidence

| Claim | Source |
| :--- | :--- |
| F20 | the research of 2026-11-29, relayed by the coordinator |
| F21 | `tool/builtin/output.go:19-21`, `:44-46` |
