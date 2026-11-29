---
status: accepted
date: 2026-11-28
decision-makers: repository owner
consulted: "go-llmprovider-sdk's CHANGELOG.md `[v1.34.0]` (tag `v1.34.0`, commit `bc3a82f`, 2026-11-27) and the records it cites (0088-MADR, 0091-MADR, 0092-MADR, 0094-MADR, each in that repository); gobble's call sites read at `68cc159`; from Amendment 4, its CHANGELOG.md `[v1.35.0]` (tag `v1.35.0`, commit `89b6242`, 2026-11-28) and 0095-MADR, 0096-MADR, 0097-MADR and 0098-MADR there, with gobble read at `31d4624`"
informed: none
---
<!-- markdownlint-disable MD013 MD024 MD033 MD036 MD060 -->

# Adopt go-llmprovider-sdk v1.34.0 and release gobble v0.12.0 against it

Associated PLAN: [0073-PLAN-adopt-go-llmprovider-sdk-v1-34-0.md](0073-PLAN-adopt-go-llmprovider-sdk-v1-34-0.md)

*(2026-11-28, Amendment 4: the adoption target is now go-llmprovider-sdk **`v1.35.0`**, under the owner's "Hold v0.12.0 for SDK v1.35.0"
(S17); `v1.34.0` in the title and above Amendment 4 is the earlier target, kept as history. S16 is decided on `v1.35.0`'s item key and the
record is `accepted` again. See "Amendment 4" at the end.)*

*(2026-11-27, Amendment 2: the owner ruled S10's guard "Match by item, not text"; the SDK's events carry no item identity, so row S16 is open and the record is `proposed` until the owner chooses a way. See "Amendment 2" at the end.)*

*(2026-11-27, Amendment 1, after the code review of pass 1 (FIX REQUIRED): C1, C6 and C7 were stated wrongly and C13 was missing; the owner ruled C7 "Keep up to 3 retries" and C6 "Yes, show recovered text (Recommended)". C4 and C5 were checked. Rows S9 to S15 are added; S4 no longer covers C6. See "Amendment 1" at the end. The text above it is unchanged.)*

## Context and Problem Statement

`go.mod:16` requires go-llmprovider-sdk `v1.33.0`; gobble `v0.11.0` was released at `68cc159` against it. `v1.34.0` is tagged (2026-11-27). The owner's
instruction, quoted exactly:

> "Bump gobble to sdk v1.34.0, then update docs, run gates, green ci, then tag gobble v0.12.0 i want gobble built and released against the current sdk"

This record lists what `v1.34.0` changes, says for each item whether gobble is affected and how, from gobble's code, and decides the pin move. No
item needs a gobble code change; the record exists so the pin move and what it does to gobble's behaviour are one reviewed change.

Facts read at `68cc159` (the PLAN's step 1 re-grounds them at HEAD):

* **F1. One stream path.** gobble reaches the SDK through `llmprovider.Stream` alone (`llm/provider/provider.go:439`, and `record.go`); no
  non-test file calls `Generate` (`git grep -E 'llmprovider\.Generate|\.Generate\(ctx'` finds nothing, while the control
  `git grep llmprovider.Stream` finds both files).
* **F2. Every reasoning delta is thinking.** `provider.go:459-461` maps each `EventReasoningDelta` to `llm.ThinkingDelta{Text}` with no regard to
  where the SDK read it (`llm/doc.go:16`, `reasoning_delta → ThinkingDelta`); `agent/agent.go:992-1003` shows it and keeps it in the turn's thinking.
* **F3. A reasoning item is kept as given.** `provider.go:466-468` turns an `EventItem` `ReasoningItem` into a `ThinkingDelta` carrying its text,
  signature, encrypted content and format (`reasoningData`, `:565`); the history replays it as a `ReasoningItem` (`provider.go:710-716`), and the
  SDK decides per wire what is sent.
* **F4. Cut calls.** gobble yields each response warning as `llm.Warning` (`yieldWarnings`, `provider.go:601`); `stopOf` (`:577`) makes any
  delivered call `StopToolUse`, else `FinishLength` `StopMaxTokens`; `acpserver/cutcall.go:30-32` ends a turn as cut only on a `tool_call_cut`
  warning with `StopMaxTokens` (0071-MADR P29).
* **F5. Error kinds.** `llmprovider.ErrProviderUnavailable` maps to `llm.ErrUnavailable` and `ErrIncomplete` to `llm.ErrIncomplete`
  (`provider.go:832-839`).
* **F6. No Responses opt-in.** gobble registers each models.json Chat Completions server with `chatcompat` from its id and base URL
  (`llm/provider/set.go:9`); no file passes `chatcompat.WithResponses` (`git grep WithResponses` finds nothing).
* **F7. The SDK's test harness.** gobble's tests import `llmprovider/llmtest` as `sdktest` (`llm/provider/*_test.go`) and never read
  `Harness` (`git grep Harness` over those files finds nothing).
* **F8. acpext needs no bump.** `acpext/go.mod` requires nothing; `acpext`'s files name the SDK's `authcontract` in comments only. `v1.34.0`
  requires `authcontract v0.1.0`, the version gobble already pins, and changes nothing under `authcontract/`.
* **F9. Release text.** gobble has no `CHANGELOG.md`; the `release` job (`.github/workflows/ci.yml:196-210`) calls go-selfupdate-lib's
  `publish-selfupdate-release.yml`, which creates the release with `gh release create … --generate-notes`, so v0.12.0's notes are GitHub's,
  generated from the commits since `v0.11.0`.

## Decision Drivers

* The owner's instruction: gobble built and released against the current SDK.
* No gobble behaviour change that no record decides.
* Docs that name the pinned version stay true.

## Considered Options

* Move the pin to `v1.34.0` with no gobble code change, and release `v0.12.0` on it.
* Stay on `v1.33.0`.

## Decision Outcome

Chosen option: "Move the pin to `v1.34.0` with no gobble code change, and release `v0.12.0` on it", because the owner decided it, and each item of
the release either does not reach gobble or reaches it through a mapping gobble already has and a record already decides (table below).

### What v1.34.0 changes, and what it does to gobble

| # | v1.34.0 item (changelog section) | gobble affected? | How, with evidence | Deciding record |
| --- | --- | --- | --- | --- |
| C1 | `response.reasoning_text.delta` yielded as `EventReasoningDelta` on `openai`, `grok`, OpenCode's responses route (Changed) | yes, display only | F2: shown as thinking beside the summary's; none of the three was seen sending it (SDK 0091-MADR ST10, C42), so no current model changes what gobble shows | SDK 0091-MADR ST67; gobble's mapping `llm/doc.go:16` | *(amended 2026-11-27: see Amendment 1)*
| C2 | a reasoning item with an empty summary kept, its text from `reasoning_text`, never sent back (Changed) | yes, the history | F3: such an item now reaches the turn's thinking and the session file; on replay the SDK sends none of it, so the request is unchanged | SDK 0091-MADR ST10, ST67 |
| C3 | streamed `Generate` bounded at 32 MiB, Responses at about 16 MiB (Changed) | no | F1: gobble never calls `Generate`; the bound is in `wire.Collect`, used by `Generate` alone; `Stream` keeps the 16 MiB per-event bound | SDK 0091-MADR ST71, ST72 |
| C4 | a cut answer's last `{}` call on generateContent and an Interaction kept, not named (Changed) | yes, Gemini and OpenCode's google route | F4: the call now arrives, so the turn is `StopToolUse` and runs it, where it ended `max_tokens` with the cut notice | SDK 0088-MADR ST107, ST110; gobble 0071-MADR P29 (the notice needs a dropped call) |
| C5 | Responses: a call announced with no `call_id` and never finished named in `WarningToolCallCut` (Fixed) | yes | F4: the warning now arrives where the call was dropped silently, so the turn ends `max_tokens` with 0071's notice | SDK 0088-MADR ST115, ST116; gobble 0071-MADR P29 |
| C6 | a completed Responses stream missing `output_item.done` filled from the terminal `output` (Fixed) | yes | F2, F3: text, calls and reasoning that were lost now arrive before done; a stream that showed text no longer fails as an empty answer | SDK 0092-MADR D1, D2 | *(amended 2026-11-27: see Amendment 1)*
| C7 | an announced item never delivered: `ErrProviderUnavailable` `item_not_finished`, retried at most once before an event (Fixed) | yes | F5: `llm.ErrUnavailable`, retryable, as any outage; the SDK's retry runs inside gobble's | SDK 0092-MADR ST11 | *(amended 2026-11-27: see Amendment 1)*
| C8 | `ResponsesLimits` minimum 1, was 16 (internal) | no | internal to the SDK; the Responses wire reads no limit-refusal form, so no learned limit is clamped by it | SDK 0088-MADR ST113 |
| C9 | `chatcompat.WithResponses()` (Added) | no | F6: not used; models.json servers stay on Chat Completions | SDK 0091-MADR ST50 to ST72 |
| C10 | `llmtest.Harness.TruncatedCallWhole` (Added) | no | F7 | SDK 0088-MADR ST111 |
| C11 | the SDK's `changelog-check` CI (Changed) | no | the SDK's CI only; no module code | SDK 0094-MADR |
| C12 | `authcontract` | no | F8 | — |

### State table

| Row | Condition | Status | Outcome | Test |
| --- | --- | --- | --- | --- |
| S1 | the pin | decided | `go.mod` requires go-llmprovider-sdk `v1.34.0`; `authcontract` stays `v0.1.0`; `go mod tidy` adds nothing else | `go build ./...`, the gates |
| S2 | `acpext/go.mod` | decided | unchanged (F8); no `acpext/v*` tag | out of scope: no change |
| S3 | an existing gobble test fails at `v1.34.0` because the SDK behaves differently | decided | judged by the SDK record that changed it: a wrong test is changed, a wrong gobble is fixed, each red first with a plant, under an amendment here; a case no record decides stops for the owner | the failing test as amended |
| S4 | C1 to C7 | decided | no gobble code change: each reaches gobble through the mapping F2 to F5 name, which a record already decides | out of scope for a new gobble test: the SDK's named tests pin the change; gobble's mapping tests (`llm/provider/provider_test.go`, `cut_test.go`, `errorkind_test.go`, `acpserver/cutcall_test.go`) pass unchanged | *(amended 2026-11-27: see Amendment 1)*
| S5 | C3, C8 to C12 | out of scope | they do not reach gobble (the table's evidence) | none |
| S6 | docs naming the pin | decided | `README.md:186` and `docs/architecture.md:202` say `v1.34.0`; a test comment that names `v1.33.0` as the version a behaviour was read at stays, being history | the PLAN's docs step |
| S7 | release notes | decided | none written in the tree: F9, GitHub generates them on the tag | none |
| S8 | the release | decided | `v0.12.0` is tagged on `main`'s head after the owner commits and CI is green; the agent tags nothing | CI's `release` job |

### Consequences

* Good, because gobble ships on the SDK that fills a cut Responses stream, names a cut call it dropped silently, and runs a Gemini call that takes no
  arguments.
* Neutral, because a Responses model that ever streams its raw reasoning will show it in gobble's thinking beside the summary (C1).
* Bad, because none: no option is lost.

### Confirmation

The PLAN's gates: `make pre-add-check`, `go test -count=1 ./...`, check-test-isolation, preflight on three hosts with race on the Linux machine,
the conpty test on the Windows laptop, check-records, markdownlint, denyscan and the redact dry run; then CI green on the commit the owner makes.

## Amendment 1 (2026-11-27): the review of pass 1, and two owner rulings

The code review of pass 1 returned FIX REQUIRED: the pin was right, and three rows of the impact table were wrong. The owner's rulings,
relayed by the coordinator, quoted exactly:

* On C7: **"Keep up to 3 retries"**.
* On C6: **"Yes, show recovered text (Recommended)"**.

Facts read at `68cc159` with the bump applied:

* **F10. A broken stream after an event is resent by the turn.** `agent/agent.go:715-717` (`accidental`) counts `llm.ErrUnavailable` as an
  accidental cut, and `cutRetry` (`:722-724`) resends a call that failed so after any event, with `retry.retryAfterCut` on (the default) and
  under `cutRetries = 3` (`:710`); `retryCut` keeps a shown part as its own failed entry and replaces it (0070-MADR D12).
* **F11. gobble shows text from deltas only.** `llm/provider/provider.go:455-458` takes text from `EventTextDelta`; the `EventItem` switch
  (`:462-469`) reads a `FunctionCallItem` and a `ReasoningItem` and ignores a `MessageItem`. The SDK yields a message it took from the
  terminal response as an `EventItem` alone, with no delta (its `terminal_0092_test.go`, `TestTerminalFill_Text_0092`), so at pass 1 such a
  message never reached the user and the turn took the empty-reply path. On every wire the SDK yields a message's `EventItem` after the
  deltas that carried its text, and its `Generate` fallback ~~yields every delta before every item (`stream.go:42-48`)~~ *(corrected 2026-11-27, Amendment 2: yields each message's delta, then its item, one message at a time, `stream.go` `responseEvents`)*.
* **F12. Reasoning text is stored and counted.** A reasoning delta's text goes into the turn's thinking (`agent/agent.go:993`, `:997`), the
  session block's `Thinking` (`acpserver/history.go:126`), compaction's size estimate (`compaction/estimate.go:76-77`) and the compaction
  request (`compaction/serialize.go:182-190`); a reasoning item's own text is stored again in the block's provider data (`history.go:133`).
* **F13. The SDK logs through gobble's logger.** `provider.go:266` passes `Options.Logger` as `llmprovider.WithLogger`; at `v1.34.0` a
  Responses stream that took items from its terminal response writes one Debug line, the provider, the terminal event and the count of each
  item type, never an item's text, id or arguments (SDK 0092-MADR ST20).
* **F14. A `{}` call to a tool that needs arguments is told so.** A built-in tool validates its arguments against its schema and answers
  `BadArgumentsResult` ("invalid arguments"), an error result the model reads (`tool/tool.go:484-502`; `tool/tool_test.go:90`, "missing
  required field", `{}`); an MCP tool sends an object, `{}` included, to its server, whose error result the model reads
  (`mcpclient/tool.go:108-115`).
* **F15. The cut watch reads the warning's kind alone.** `acpserver/cutcall.go:30-32` sets the cut on any `tool_call_cut` warning with
  `StopMaxTokens`, whatever its call id.

The impact table, restated (the rows above stay as written):

| # | Restated impact |
| --- | --- |
| C1 | Not display only. A raw reasoning delta would go everywhere thinking goes (F12): the display, the turn's thinking, the session file, compaction's estimate and its request; a reasoning item whose summary is empty would be stored with its text twice (F12). Today's impact is nil: none of `openai`, `grok` or OpenCode's responses route was seen sending `reasoning_text` (SDK 0091-MADR C42). Behaviour unchanged. |
| C4 | Checked: a last `{}` call on Gemini now runs; a tool that needs arguments answers an error result the model reads (F14). Decided by the existing tool contract. |
| C5 | Checked: the warning reaches the cut watch, which reads its kind alone (F15), so the turn ends `max_tokens` with 0071's notice. |
| C6 | A message taken from the terminal response arrives as an `EventItem` alone, which gobble ignored (F11): the user saw nothing. Under the owner's ruling, gobble shows and stores its text (S10 to S12). |
| C7 | Costly: `item_not_finished` is `llm.ErrUnavailable` after an event, so the turn resends the call up to 3 times, replacing a reply already shown, at most 4 calls in the turn (F10). The owner: "Keep up to 3 retries". Behaviour unchanged; pinned (S9). |
| C13 | New: the SDK's Debug line of items taken from the terminal response reaches gobble's log (F13), at Debug only. `docs/architecture.md`'s `llm/provider` row names it. |

New rows. S4 now covers C1 to C5 and C7 only, and its test list is corrected: `acpserver/cutcall_test.go` does not exist; the cut watch's
tests are `acpserver/outputlimit_test.go`'s.

| Row | Condition | Status | Outcome | Test |
| --- | --- | --- | --- | --- |
| S9 | a Responses stream that shows text, then completes with a call announced and never delivered (C7) | decided: "Keep up to 3 retries" | `llm.ErrUnavailable` naming `item_not_finished`; the turn resends the same call 3 times, then fails with it: 4 requests | `TestItemNotFinishedRetriedByTurn_0073` (red at `v1.33.0`, where the stream succeeds) |
| S10 | a message item arrives, no text delta came since the previous message item, and its text is not in the reply's delta text (C6) | decided: "Yes, show recovered text (Recommended)" | its text is yielded as `llm.TextDelta`, so the ACP `agent_message_chunk` (the interactive view is an ACP client of the same agent, `acpclient/update.go`) and the session's assistant text get it, once; it counts as shown | `TestTerminalMessageShown_0073`; plant: the item ignored again |
| S11 | a message item whose text arrived as deltas: a normal stream's `.done`; a message whose deltas came and whose `.done` did not, taken from the terminal; the `Generate` fallback's ~~items after all deltas~~ *(corrected 2026-11-27, Amendment 2: item after its own delta)* (C6) | decided | not yielded again: the text is shown once | `TestTerminalMessageNotDuplicated_0073`, with a message taken after deltas short of its text; plants: the streamed check dropped, the delta-text check dropped |
| S12 | a message item with empty text, or a role other than assistant | decided | nothing yielded | none through the adapter: the SDK's Responses stream yields neither (a message with no text is its empty answer, and its items are the assistant's); the guard is `recovered`'s first two terms |
| S13 | a message whose deltas stopped short of its text, whose `.done` never came, and after which another message was delivered whole, so its full text is taken last | out of scope | no well-formed stream sends it: a message's deltas carry its whole text before the next item starts; such a reply would show the short part and then the whole | none |
| S14 | the no-`call_id` cut call through the cut watch's inputs (C5) | decided | text, one `tool_call_cut` warning, `max_tokens` | `TestCutCallWithNoCallID_0073` (red at `v1.33.0`, where the call dropped silently) |
| S15 | the SDK's Debug line (C13) | decided | reaches the log at Debug; no gobble code | out of scope for a gobble test: SDK `TestTerminalFill_ProviderLogger_0092` |

Consequences of the amendment: Good, because a reply the SDK recovers from the terminal response is shown; Bad, because C7's resends bill the
call again up to three times, which the owner accepted.

## Amendment 2 (2026-11-27): "Match by item, not text", and the SDK's missing item identity

The delta check of pass 2 found that S10's text guard drops a real recovered message whose text appears inside text streamed earlier: message 1
streamed "Done. One.", message 2 ("One.") came only in the terminal response, and gobble skipped it. The owner's ruling, relayed by the
coordinator, quoted exactly: **"Match by item, not text"**. Track which message items had text deltas, keyed by the item's id where the SDK
gives one, and show any recovered message item that had no deltas, whatever its text.

* **F16. The SDK's events carry no item identity.** `llmprovider.Event` is `{Type, Text, Item, Response}` (`stream.go:28-33`, v1.34.0): a
  text delta carries its text alone, with no item id or output index. `MessageItem` is `{Role, Text}` (`item.go:22-25`): no id. The
  Responses decoder knows each item's id and `output_index` and drops them at the event boundary. So gobble cannot tie a delta to its item,
  and can tell a recovered item from a streamed one only by order or by text.
* **F11's wording, corrected:** the `Generate` fallback (`stream.go`, `responseEvents`) yields each message's delta, then its item, one
  message at a time, not every delta before every item. S11 is corrected the same way.

| Row | Condition | Status | Outcome | Test |
| --- | --- | --- | --- | --- |
| S16 | a recovered message item, no delta of its own, whose text appears in text streamed earlier ("Done. One.", then "One." only in the terminal) | open: the owner's "Match by item, not text" cannot be met as written, because the SDK gives no identity (F16) | under pass 2's guard: skipped (the cost found) | the delta check's probe, as `TestTerminalMessageShown_0073`'s third case, once a way is chosen |

S13 under pass 2's guard is unchanged: the short part is shown, then the whole. Under an order-only guard it would be the same.

## Amendment 3 (2026-11-27): hold for SDK v1.35.0

The owner chose among Amendment 2's resolutions, relayed by the coordinator, quoted exactly: **"Hold v0.12.0 for SDK v1.35.0"**.

| Row | Condition | Status | Outcome | Test |
| --- | --- | --- | --- | --- |
| S17 | the release of gobble `v0.12.0` | decided: "Hold v0.12.0 for SDK v1.35.0" | 0073 waits on a go-llmprovider-sdk release, `v1.35.0`, that carries item identity on text deltas and message items. gobble then bumps to `v1.35.0` instead of `v1.34.0` (S1 is restated then), and the tag follows that pin | the PLAN's pass 3 on that release |
| S16 | as Amendment 2 | open until `v1.35.0` | pass 3 matches by item on `v1.35.0`'s identity | the delta check's probe ("Done. One." streamed, "One." only in the terminal) as the red test; the item-key plant (the key ignored) added; S11's two plants re-pointed to the item guard |

## Amendment 4 (2026-11-28): pass 3 on go-llmprovider-sdk v1.35.0, matched by item key

go-llmprovider-sdk `v1.35.0` is released, tagged on `89b6242` (2026-11-28) with its CI green, as the coordinator relays. It carries
`Event.ItemKey` (SDK 0097-MADR). The owner's rulings already given, quoted exactly, authorise this pass and decide S16: **"Hold v0.12.0
for SDK v1.35.0"** (S17) and **"Match by item, not text"** (Amendment 2). The adoption target is now `v1.35.0`.

Facts read at `31d4624` with pass 2's tree, and in go-llmprovider-sdk at `v1.35.0`:

* **F17. The item key.** `Event.ItemKey` (SDK `llmprovider/stream.go`, the `Event` doc; 0097-MADR D1, D2, IK15): within one stream, on
  every built-in provider and on `Stream`'s `Generate` fallback, each `EventTextDelta` carries the non-empty key of the message item its
  text belongs to, and the `EventItem` of that `MessageItem` carries the same key; two message items carry different keys unless the
  service gave both one id; every other event's key is empty. `WithStreamRetry` passes it on unchanged (IK14). Every gobble provider is
  built by the SDK's registry (`New`, F6), so every stream gobble reads carries it. The Responses decoder yields an empty delta with its
  key (`responses.go:788-790`).
* **F18. gobble asks for no `none` or `minimal` effort.** `reasoningFor` (`llm/provider/provider.go:836`) maps `minimal` to `EffortLow`
  and `""` and `off` to no `Reasoning`; gobble passes no `WithReasoning` and no `Budget` (`git grep 'WithReasoning('` finds only
  `WithReasoningRefusals`). At `v1.35.0` an effort from `low` up never steps down to `minimal` or `none` (`internal/wire/effort.go:17`,
  `effortFloor`), so every effort gobble sends is sent as before, and no gobble request reaches 0098-MADR's `EffortNone` rules.
* **F19. gobble names an output limit on every call.** A turn's call takes `Config.OutputLimit` (`acpserver/agent.go:910`), which is
  `llm.FitOutput`'s, never 0 (`llm/limit.go`, `AssumedMaxTokens` for an unknown cap); a compaction's summary takes `FitOutput`'s
  (`compaction/compaction.go:385`, `summariseFitting`); a title's is `titleMaxTokens`, 128 (`acpserver/title.go:33`).
* **F20. gobble does not read a refused tool schema.** No gobble file names `ErrToolSchemaRefused` or `APIError.Tool`; the sentinel sits
  beneath `ErrInvalidRequest` (SDK `api_error.go:68`), which gobble's `sentinels` do not map either, so the refusal maps to the same
  `llm` error before and after.
* **F21. gobble's sign-in reads no key from the environment, and keeps its own client store.** `llm/provider/signin.go` sets no
  `wizard.Options.AllowEnv`; issued OAuth clients are kept in gobble's `clients.json` (`internal/auth/clients.go:153`), not in the SDK's
  `auth.FileTokenStore`.
* **F22. A per-day quota is read from the SDK's flag.** `limitOf` (`llm/provider/provider.go:1007`) reads `APIError.Limit.PerDay` for
  `llm.LimitDay` (0049-MADR D4, D10).

The impact table C1 to C13, re-checked against `[v1.35.0]`: no row is restated. `v1.35.0` contains `v1.34.0`, and none of its entries
changes what C1 to C13 say; C6's recovered message is now told from a streamed one by its item key (S16), and C5's neighbour, a cut
Responses answer's earlier call, is C16.

| # | v1.35.0 item (changelog section) | gobble affected? | How, with evidence | Deciding record |
| --- | --- | --- | --- | --- |
| C14 | `Event.ItemKey` (Added) | yes | F17: the adapter tells a message item no delta showed by its key, not its text | SDK 0097-MADR D2; gobble S16 |
| C15 | a Messages block the stream never stopped, which the answer keeps, yielded as `EventItem` before `EventDone` (Fixed; 0095-MADR FU01) | yes, `claude` and OpenCode's messages route | a text block's item carries its deltas' key (0097-MADR IK4), so it is not shown again (S11); a thinking block's item is kept and replayed as F3 says; a whole `tool_use` block's call arrives and runs, as C4's does (F14). No measured stream leaves a block unstopped (SDK 0092-MADR FU1) | SDK 0095-MADR FU01; gobble F3, F14, S11 |
| C16 | a Responses answer the limit cut, its last call `incomplete`, no longer drops an earlier whole call that takes no arguments (Fixed; 0095-MADR FU02) | yes | F4: the whole call now arrives, so the turn runs it and goes on, the cut call dropped with its `tool_call_cut` warning logged; F14 for a tool that needs arguments | SDK 0095-MADR FU02; gobble 0071-MADR P9 |
| C17 | Together, Hugging Face and OpenCode's chat route send the model's stated output limit when a request names none (Changed; 0096-MADR) | no | F19: every gobble call names one | SDK 0096-MADR |
| C18 | `EffortNone`, `EffortMinimal`; `none` and `minimal` accepted; a request's `Budget` with no effort not taking `WithReasoning`'s `EffortNone` (Added, Changed; 0098-MADR) | no, today | F18. The budget rule, "a request's budget overrides a default off", reaches only a provider built with `WithReasoning(EffortNone)`, which gobble does not pass, and a request with a `Budget`, which gobble does not send. **Next:** gobble's own mapping of `off` to `EffortNone` and of `minimal` to `EffortMinimal` is 0074-MADR's, not this pass's | SDK 0098-MADR; gobble 0074-MADR |
| C19 | a Gemini Interactions refusal of a tool's schema is `ErrToolSchemaRefused` naming the tool (Changed; 0095-MADR FU11) | no | F20 | — |
| C20 | the wizard notifies of an environment key holding a control character (Changed; 0095-MADR FU08) | no | F21 | — |
| C21 | a Gemini 429 with a per-day violation after the 32nd is `ErrQuotaExhausted`, `PerDay` set (Fixed; 0095-MADR FU13) | yes, Gemini | F22: such a reply is now `llm.ErrQuota` with `llm.LimitDay`, as one with fewer violations already is | gobble 0049-MADR D4, D10 |
| C22 | `auth.FileTokenStore.LoadClient` refuses a client id that is not printable text (Fixed; 0095-MADR FU10) | no | F21 | — |

| Row | Condition | Status | Outcome | Test |
| --- | --- | --- | --- | --- |
| S1 | the pin (restated) | decided: "Hold v0.12.0 for SDK v1.35.0" | `go.mod` requires go-llmprovider-sdk `v1.35.0`; `authcontract` stays `v0.1.0` (`v1.35.0`'s `go.mod` requires it); `go mod tidy` adds nothing else | `go build ./...`, the gates |
| S16 | a recovered message item, no delta of its own, whose text appears in text streamed earlier ("Done. One." streamed for message 1, then "One." only in the terminal) | decided: "Match by item, not text" | each stream attempt keeps the keys of the message items a non-empty text delta carried; a `MessageItem` from the assistant with text is yielded as `llm.TextDelta` when its key is not among them, whatever its text: "One." is shown | `TestTerminalMessageShown_0073`, case `inside_earlier_text` (red under pass 2's guard); plant: the item key ignored, every delta keying one shared key |
| S10 | as Amendment 1, under the item guard | decided | as Amendment 1 | `TestTerminalMessageShown_0073`; plant: the item ignored again |
| S11 | as Amendment 1, under the item guard | decided | a message item whose key a text delta carried is not yielded again | `TestTerminalMessageNotDuplicated_0073`; plants, re-pointed: the key check dropped; only the latest message item's keys remembered |
| S13 | as Amendment 1, under the item guard (restated) | decided | the taken item carries the key its short deltas carried (SDK 0097-MADR IK12), so it is not shown: the short part alone, never the whole after it | `TestTerminalMessageNotDuplicated_0073`, case `short_then_a_later_message` (red under pass 2's guard, which showed "Hel", "Two.", then "Hello") |
| S18 | a message whose only text delta was empty, then its item with text | decided | an empty delta does not mark its key, so the item is shown | `TestTerminalMessageShown_0073`, case `empty_delta_then_terminal`; plant: an empty delta counted |
| S19 | a stream whose events carry no key, `""`: a `Streamer` outside the SDK's built-ins, such as a test's fake through `Wrap` | out of scope | every delta and item share `""`, so after one non-empty delta no message item is yielded, and before one each is; gobble's providers are all built by the SDK's registry (F17) | none: the existing fakes' tests pass unchanged |
| S20 | the SDK's stated exceptions to the key: 0097-MADR IK17 (text that reaches an item with no delta inside a keyed item), IK18 (two items one id; a generateContent part with text and a call), IK23 (a Responses message named by id alone on some events and by `output_index` alone on others, and past 4,096 items any event with an id and no index), IK24 (Responses messages named by neither, delivered out of order or with deltas after a later bare announcement), and two nameless messages whose deltas interleave | out of scope | as the SDK states them: an item may be taken as shown when no delta showed it, or shown when one did; no measured stream sends any of them, and gobble does not work around them | none |
| S17 | the release of gobble `v0.12.0` | decided: "Hold v0.12.0 for SDK v1.35.0" | the hold is met: `v0.12.0` is tagged on the commit the owner makes of this tree, pinned at `v1.35.0`, once CI is green | CI's `release` job |

No row is open: the record is `accepted` again. Consequences of the amendment: Good, because a recovered message is shown whatever its
text, and a message whose deltas came is never shown twice, S13's shape included; Neutral, because the guard trusts the SDK's key, and
the SDK's stated exceptions (S20) are its to close.
