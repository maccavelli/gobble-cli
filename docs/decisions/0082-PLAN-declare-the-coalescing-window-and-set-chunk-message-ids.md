---
status: proposed
date: 2026-11-29
associated-madr: "0082-MADR-declare-the-coalescing-window-and-set-chunk-message-ids.md"
---
<!-- markdownlint-disable MD013 MD024 MD033 MD036 MD060 -->

# Implement declaring the coalescing window and setting chunk message ids

Associated MADR: [0082-MADR-declare-the-coalescing-window-and-set-chunk-message-ids.md](0082-MADR-declare-the-coalescing-window-and-set-chunk-message-ids.md)

*(2026-11-29: approved, on the owner's ruling, AskUserQuestion, quoted exactly with its label: **"Approve; build alongside 0076 (Recommended)"**. Option text: "Their acpext names ship in 0076 P3's acpext/v0.7.0; their own phases build after the 0076 phases they depend on (P2, P10a)." The PLAN stays `proposed` until its first phase runs; each phase starts when the phase it waits for is committed: P0, none; P1, 0076 P3 (`acpext/v0.7.0` tagged); P2a, 0076 P1 (the `v1.38.0` pin); P2b, P1 and P2a here; P3, 0081 P3b for W6, and its minion rows wait for 0076 P10a (W7, M11), P10b (M13) and P14 (M14).)*

*(2026-11-29: drafted while the MADR is `proposed` with DN1 open. Nothing here runs until the owner rules it, the MADR is `accepted`, this
PLAN is approved, and the owner says to proceed.)*

## Goal

A client that offers `_meta.gobble.coalesce` learns gobble's window from `initialize`; every chunk gobble sends, live or replayed, carries
ACP's `messageId`, the id of the session entry that records it (under DN1's option 1).

## Scope

### In scope

* `acpserver/agent.go` (the offer, the answer, the writer's reservations), `acpserver/prompt.go` (ids on chunks, the flush at
  `agent.Message`), `acpserver/coalesce.go` (keyed by id; the timer seam, shared with 0081 P3), `acpserver/history.go` (replay ids),
  `acpserver/msgids.go` (new: the reservations of one prompt), and the live-only senders of MADR F8.
* Tests and goldens named in the phases.
* Docs: `acpserver/doc.go:8`, `docs/architecture.md`'s `acpserver` and `acpext` rows, `README.md`'s `acpext` paragraph.

### Out of scope

* MADR X1 to X4; `acpext` itself (0076 P3, by amendment); `docs/README.md`'s index rows (the coordinator's).

## Base and pins

As 0081-PLAN's: gobble-cli `1a2d0e0`, acp-go-sdk2 `v1.38.0` after 0076 P1, `acpext/v0.7.0` for P1 here, magic-cli-remote `5ace3995`
read only.

## Rules for every phase

0081-PLAN's rules hold here word for word: go-shared's claims checker and plant tool from the sibling checkout, or their
scratch copies until its record lands (0076-PLAN's R288); the claims checker over this PLAN with `--repo gobble-cli=. --repo
acp-go-sdk2=<gitrepos>/acp-go-sdk2 --repo magic-cli-remote=<gitrepos>/go/magic-cli-remote`; row tags in brackets (`[W4]`, `[M3]`); plants
in `<scratch>/plants-0082-pN.json`; and 0081-PLAN's gate set, every phase ending with g16, the Windows laptop's
`go test -count=1 ./...` (0076-PLAN's g16).

**Order with 0081.** 0081 P3 and this P1 both touch `coalesce.go`'s timer seam: whichever lands first adds it, and the other uses it.
W6 needs 0081 P3; it is tested in this PLAN's P3.

## Implementation Steps

### P0. Records and rulings

1. Re-ground (g10) at the build's base.
2. Record the owner's ruling on DN1 as row M8, quoted exactly with its label; under option 2, M10 becomes "goldens unchanged" and P2's
   tests gain a not-offered case; under option 3, M9 is struck. *(2026-11-29, Amendment A: DN1's options are re-grounded; see the Amendment.)*

**Gates.** g7, g8, g9, g10. **Exit.** The MADR `accepted`; the PLAN approved. **Size.** XS.

### P1. The offer and the answer

**Needs.** `acpext/v0.7.0` tagged (0076 P3); `go.mod` moved to it if no earlier phase did. *(2026-11-30, gobble-cli 0076-PLAN P3 pass 2, the owner's rulings "Add both to the lists before the tag (Recommended)" and "Recorded exception until P11b (Recommended)": `acpext/v0.7.0` lists `_gobble/cancel_minion` in `Requests()` and `_gobble/turn_waiting` in `Notifications()`. If this phase moves the require, it also excludes each by name, with a comment naming 0076-PLAN's P3 pass-2 amendment: `_gobble/cancel_minion` from `internal/cli`'s `TestAcpextRequestsAreServed` (0076 P10b removes it) and `_gobble/turn_waiting` from `TestAcpextNotificationsAreSent` (0076 P11b removes it).)*

**Files.** `acpserver/agent.go`, `acpserver/coalesce.go`, `acpserver/coalesce_0082_test.go` (new).

**Steps.** `Initialize` decodes `clientCapabilities._meta.gobble` as `acpext.ClientCapabilitiesMeta` (shared with 0081 P3); with
`Coalesce`, the answer's `_meta.gobble` gains `coalesce` as `acpext.CoalesceWindow{Ms: coalesceWait.Milliseconds(), MaxBytes:
coalesceMax}`. *(2026-11-29, Amendment A: `MaxDelayMs`; each member decoded on its own.)*

| Row | Test | Red at the base because | Plant |
| :--- | :--- | :--- | :--- |
| W1 | `TestCoalesceWindow_0082/offered` *(2026-11-29, Amendment A: superseded by W1a.)* | new | PW1: `ms` written as the literal 80 |
| W2 | `…/not_offered`; `TestSession`'s `session.golden` first frame | guard: passes at the base, held by its plant | PW2: the member answered whatever the offer |
| W3 | `…/malformed` (`"yes"`, an object, a string `_meta.gobble`, `false`) *(2026-11-29, Amendment A: superseded by W3a.)* | new | PW3: a decode error fails `initialize` |
| W4 | `…/holds` (timer seam; 1 MiB of 1- to 4-byte characters): every timer `coalesceWait`, every chunk at most `coalesceMax` bytes, valid UTF-8 | passes at the base (today's behaviour, now promised), held by its plant | PW4: the timer armed at twice `coalesceWait` |
| W5 | `…/boundary_flush`: `TextDelta`, `ThinkingDelta`, then each of `ToolStart`, `Retry`, `ToolRun`, `ToolEnd`, `Queued`, `End`; pending text out before each | passes at the base, held by its plant | PW5: `ToolStart` sent without the flush |
| W8 | `go test -count=1 ./internal/cli`: the line CLI's and print mode's `initialize` frames unchanged | guard: passes at the base | none: no code changes there |

**Gates.** g1 (`./acpserver`), g2, g16, g4 (`./acpserver`), g11, g13 (`make check-acpext-deps`), g15. **Docs.** `docs/architecture.md:134`
— fixed (the offer); `README.md:430`, `docs/architecture.md:98-103` — fixed (`CoalesceWindow`). **Exit.** g1, g16 and g11 exit 0.
**Size.** XS.

### P2. Message ids on live chunks *(2026-11-29, Amendment C: split into P2a and P2b.)*

**Files.** `acpserver/msgids.go` (new), `acpserver/prompt.go`, `acpserver/agent.go` (the writer), `acpserver/coalesce.go`, the senders of
MADR F8, `acpserver/msgids_0082_test.go` (new).

**Steps.**

1. `msgIDs` holds one prompt's ids: `model()` reserves at a call's first chunk (`Tree.Reserve`) and returns the same id until `spend()`;
   `queued()` reserves for a queued user message; `live()` returns `live-<n>` from the session's counter; *(2026-11-29, Amendment A: a reserved id each, M12;)* `release()` at the prompt's end
   frees what was never spent. Its reserve and release are seams for M5's test.
2. The coalescer keeps the id of the text it holds and flushes when a new add carries another; `updates.event` flushes both coalescers at
   `agent.Message`; each chunk is sent with `messageId` set.
3. The writer stamps the assistant entry (and `failedEntry`'s) with `spend()`'s id, and the queued user entry with `queued()`'s, through
   `Tree.Next`'s reservation rule.
4. **Goldens (M10):** re-record `session.golden`, `print-stream-json.golden` and `print-stream-json-escapes.golden`; a scratch script
   (`<scratch>/golden_delta_0082.py`) diffs each against its base text and exits 1 on any change but an added `messageId` member.

| Row | Test | Red at the base because | Plant |
| :--- | :--- | :--- | :--- |
| M1 | `TestChunkMessageIDs_0082/one_call`: text and thought chunks share one id, equal to the file's assistant entry id | new | PM1: the writer appends without the reserved id |
| M2 | `…/two_calls` (a call with a tool, then a reply) | new | PM2: the id not reset at `agent.Message` |
| M3 | `…/cut_retry` (`llmtest.Script`: a stream cut after text, then a full reply) | new | PM3: `failedEntry` written with a fresh id |
| M4 | `…/no_span` (synthetic `TextDelta`, `Message`, `TextDelta` through `updates.event` in one window) | new | PM4: no flush at `agent.Message` |
| M5 | `…/release` (the prompt fails between a chunk and its `Message`; the release seam called with the id) *(2026-11-29, Amendment A: superseded by M5a.)* | new | PM5: no release |
| M6 | `…/queued` (a steer during a turn) | new | PM6: the chunk sent without an id |
| M7 | `…/live_only` (`/help`'s reply and the cut line) *(2026-11-29, Amendment A: superseded by M12.)* | new | PM7: the last model id reused |
| M10 | the golden delta script | new | none: a re-record |

**Gates.** g1 (`./acpserver ./internal/cli`), g2, g3, g16, g4 (`./acpserver`), g5, g11, g15. **Docs.** `acpserver/doc.go:8` — fixed
(ids on chunks); `docs/architecture.md:134` — fixed. **Exit.** g1, g3, g16, g11 and the golden delta script exit 0. **Size.** S.

### P3. Replay ids, 0081's appends, minions

**Needs.** 0081 P3 for W6; 0076 P10a for W7 and M11 (these two rows wait in this phase until it lands).

**Files.** `acpserver/history.go`, `acpserver/msgids_0082_test.go`, `acpserver/minion_chunks_0082_test.go` (new).

| Row | Test | Red at the base because | Plant |
| :--- | :--- | :--- | :--- |
| M9 | `TestChunkMessageIDs_0082/replay_matches_live`: a live turn, then `session/load` and `session/resume`; *(2026-11-29, Amendment A: superseded by M9a;)* each replayed chunk's id equals its live one, a compaction summary's its entry's | new | PM9: replay without ids |
| W6 | `TestCoalesceWindow_0082/covers_appends` (0081 negotiated) | new | PW6: the append coalescer given its own 100 ms |
| W7 | `TestMinionChunks_0082/window`: forwarded minion chunks at most `coalesceMax` | new | none: held by PW4 |
| M11 | `…/ids`: forwarded minion chunks carry the minion's entry ids under its session id | new | PM11: the minion client strips `messageId` |

**Gates.** g1 (`./acpserver`), g2, g16, g4, g5, g6, g11, g15. **Docs.** `docs/architecture.md:134` — fixed (replay ids). **Exit.** g6 and
g11 exit 0. **Size.** S.

## Verification

* Per phase: its rows' tests, its plants caught (g11), its gates with host and exit code, its docs rows.
* The whole: g6 on the three hosts at P3's end; the golden delta script at P2.
* The records: g7 to g10, each seen failing on a planted break on a scratch copy before it is trusted.

## Rollout and Rollback

P1 lands after the owner tags `acpext/v0.7.0`. A client that offers nothing keeps `initialize`'s bytes; under DN1's option 1 its chunks
gain `messageId`, which ACP lets any client read or ignore. magic-cli-remote's R6 offers `coalesce` when it ships. Rollback: revert the
phase's commit.

## Amendment A, 2026-11-29 (record pass 2)

The missing-cases review returned NOT YET; its fixes are the MADR's Amendment A (AD1 to AD10, 10 rows). The steps above that it changes
are annotated in place. The plant tool is go-shared's, `python3 <go-shared>/scripts/plant.py --repo . <scratch>/plants-0082-pN.json`, as
0081-PLAN's Amendment A says.

* **P0, step 2:** DN1 is re-grounded (MADR AD8); under option 3, P2 gains print mode's stripping and its test in `internal/cli`.
* **P1:** the answer is `acpext.CoalesceWindow{MaxDelayMs: coalesceWait.Milliseconds(), MaxBytes: coalesceMax}`; each offer member is
  decoded on its own. Its table gains, superseding W1's and W3's rows:

  | Row | Test | Red at the base because | Plant |
  | :--- | :--- | :--- | :--- |
  | W1a | `TestCoalesceWindow_0082/offered`: `{"maxDelayMs":50,"maxBytes":4096}` | new | PW1: `maxDelayMs` written as the literal 80 |
  | W3a | `…/malformed_sibling` (`{"coalesce":true,"toolOutputAppend":"yes"}` answers `coalesce`; the reverse does not), and `"yes"`, an object, a string `_meta.gobble`, `false` | new | PW3: the whole struct decoded at once |
  | W9 | `…/burst` (timer seam): 64 KiB inside one window; sixteen full chunks out before the timer fires; the rest within `maxDelayMs` | passes at the base (today's behaviour, now promised), held by its plant | PW9: full chunks held for the timer |

* **P2:** `msgIDs.live()` reserves an id with `Tree.Reserve` for each live-only message, released with the others at the prompt's end
  (AD3); `release()` runs on every return path of `Prompt` (AD6). Its table gains, superseding M5's and M7's rows:

  | Row | Test | Red at the base because | Plant |
  | :--- | :--- | :--- | :--- |
  | M5a | `TestChunkMessageIDs_0082/release_every_return`: one case per return path (the turn's end, `max_tokens`, a refusal, a cancel, a provider error, an append failure, a send failure); the release seam called with every unspent id | new | PM5: release only on the turn's normal end |
  | M12 | `…/live_only_after_reload`: two live-only messages, a reload of the session, two more; the four ids and every entry id distinct | new | PM12: a per-process counter |
  | M15 | `…/two_items_one_id`: an `llmtest.Script` call with two message items; one id | new | PM15: a new id at a recovered item's text |
  | M16 | `…/no_chunks`: a call with a tool call only; the reserve seam not called; the entry's id fresh | new | PM16: an id reserved at every `agent.Message` |

* **P3:** M9's row is superseded by M9a, `…/replay_matches_live` with `session/load` only, and a `session/resume` case that asserts no
  replay; plant PM9. It gains, each waiting in this phase for its 0076 phase:

  | Row | Test | Red at the base because | Plant |
  | :--- | :--- | :--- | :--- |
  | M13 | `TestChunkMessageIDs_0082/session_message_space` (after 0076 P10b): no chunk id equals a `session_message` id in the session | new | PM13: `session_message` ids from a counter of their own |
  | M14 | `TestMinionChunks_0082/replay_ids` (after 0076 P14): the replayed minion history's ids equal the live forwarded ones | new | PM14: the minion's replay without ids |

## Amendment B, 2026-11-29 (record pass 3)

The owner ruled DN1: **"Always, live and on replay (Recommended)"**. Option text: "Matches sending standard snapshots to every client: standard ACP for everyone. About 22 bytes per chunk; three goldens re-recorded; print mode's stream-json lines gain the field." It is the MADR's M8a; M17 closes Amendment A's AD3 residual (MADR BD2). **Nothing is open in either record
now.**

* **P0, step 2:** done; option 1.
* **P2** files gain `session/tree.go` (an issued set beside `reserved`; `inUse` counts it; `NewEntryID`'s fallback checked against
  `taken`), `session/session.go` (a draw seam for the test), and `session/tree_0082_test.go` (new). Step 4's goldens are named: `acpserver/testdata/session.golden`,
  `internal/cli/testdata/print-stream-json.golden` and `internal/cli/testdata/print-stream-json-escapes.golden`, each re-recorded with
  `messageId` added and nothing else (the golden delta script). **Print mode's change:** `gobble -p --output-format stream-json` lines
  carry each chunk's `messageId`. Its table gains:

  | Row | Test | Red at the base because | Plant |
  | :--- | :--- | :--- | :--- |
  | M8a | `TestChunkMessageIDs_0082/not_offered_ids`: a client that offered nothing gets M1's ids; the golden delta script exits 0 | new | PM8: ids sent only to a client that offered `coalesce` |
  | M17 | `TestTreeNeverReissues_0082`: the draw seamed to return a released id, an entry's id, then a fresh one; only the fresh one is issued; the 32-digit fallback likewise | new | PM17: `Release` drops the id from the issued set |

  Gates add g1 (`./session`). **Docs.** `README.md:56` and `docs/guides/terminal-mode.md:213-218` — fixed (stream-json lines carry
  `messageId`); `session/tree.go`'s `Reserve` and `Release` comments — fixed (an id is never issued twice).

## Amendment C, 2026-11-29 (record pass 3)

* **P2 is split.** **P2a, `session`:** M17 (`session/tree.go`, `session/session.go`, `session/tree_0082_test.go`), gates g1
  (`./session`), g2, g4, g11, g15, g16. **P2b, the ids and the goldens:** M1 to M4, M5a, M6, M8a, M10, M12, M15, M16, with P2's files,
  gates and docs.
* **M12's test** asserts only what BD2 guarantees (MADR CD1): after the reload, the new ids are distinct from each other and from every
  entry id; it does not assert distinctness from live-only ids issued before the reload.
* **The plant tool's fallback** until go-shared's 0004 lands: `<scratch>/g0076/tools-draft/plant.py`, as 0076 uses.

## Evidence index

| Id | Claim | Location | Anchor | Revision | Mark |
| :--- | :--- | :--- | :--- | :--- | :--- |
| E1 | the 50 ms window | `acpserver/coalesce.go:13` | `coalesceWait = 50 * time.Millisecond` | gobble-cli `1a2d0e0` | read |
| E2 | the 4 KiB chunk | `acpserver/coalesce.go:14` | `4 << 10` | gobble-cli `1a2d0e0` | read |
| E3 | the timer at the first text | `acpserver/coalesce.go:50` | `time.AfterFunc(coalesceWait, c.fire)` | gobble-cli `1a2d0e0` | read |
| E4 | chunks sent without an id | `acpserver/prompt.go:54` | `acp.UpdateAgentMessageText(s)` | gobble-cli `1a2d0e0` | read |
| E5 | other updates flush first | `acpserver/prompt.go:33-35` | `anything else flushes both` | gobble-cli `1a2d0e0` | read |
| E6 | reserve an entry's id | `session/tree.go:95` | `func (t *Tree) Reserve() string {` | gobble-cli `1a2d0e0` | read |
| E7 | `Next` keeps a reserved id | `session/tree.go:78` | `if t.reserved[e.ID] {` | gobble-cli `1a2d0e0` | read |
| E8 | the compaction precedent | `acpserver/compact.go:114` | `s.tree.Reserve()` | gobble-cli `1a2d0e0` | read |
| E9 | entry ids are 8 hex | `session/session.go:291` | `8 hex characters` | gobble-cli `1a2d0e0` | read |
| E10 | the writer first | `acpserver/agent.go:966` | `w.event(ev)` | gobble-cli `1a2d0e0` | read |
| E11 | then the updates | `acpserver/agent.go:987` | `out.event(ev, &last)` | gobble-cli `1a2d0e0` | read |
| E12 | the model call's entry | `acpserver/agent.go:1281-1287` | `w.failedEntry(m, ev.Err)` | gobble-cli `1a2d0e0` | read |
| E13 | the queued user entry | `acpserver/agent.go:1279-1280` | `userEntryMessage(ev.Message, ts())` | gobble-cli `1a2d0e0` | read |
| E14 | replay sends assistant chunks | `acpserver/history.go:505-509` | `acp.UpdateAgentMessageText(t)` | gobble-cli `1a2d0e0` | read |
| E15 | a slash command's live reply | `acpserver/commands.go:83` | `UpdateAgentMessageText` | gobble-cli `1a2d0e0` | read |
| E16 | the cut line, live only | `acpserver/agent.go:952` | `acp.UpdateAgentMessageText` | gobble-cli `1a2d0e0` | read |
| E17 | a golden with a chunk | `acpserver/agent_test.go:129` | `session.golden` | gobble-cli `1a2d0e0` | read |
| S1 | `messageId` on the agent's chunk | `types_gen.go:14995` | `MessageId     *MessageId` | acp-go-sdk2 `v1.38.0` | read |
| S2 | the helper leaves it unset | `helpers.go:199-201` | `func UpdateAgentMessageText(text string) SessionUpdate {` | acp-go-sdk2 `v1.38.0` | read |
| M1 | Magic's 80 ms | `internal/provider/acpagent/session.go:49` | `defaultStreamCoalesce = 80 * time.Millisecond` | magic-cli-remote `5ace3995` | read |
| M2 | Magic reads `messageId` | `internal/provider/acpagent/session.go:2016` | `NativeMessageID: messageID(u.AgentMessageChunk.MessageId),` | magic-cli-remote `5ace3995` | read |
| M3 | Magic merges one message's chunks | `internal/chunkbuf/chunkbuf.go:403` | `ev.NativeMessageID == b.tmpl.NativeMessageID` | magic-cli-remote `5ace3995` | read |
| M4 | the phone's 32 ms | `apps/mobile/lib/state/transcripts_notifier.dart:26` | `Duration(milliseconds: 32)` | magic-cli-remote `5ace3995` | read |
| E18 | resume replays nothing (Amendment A, 2026-11-29) | `acpserver/agent.go:1528` | `ResumeSession opens a stored session with no replay.` | gobble-cli `1a2d0e0` | read |
| E19 | text tracked per item (Amendment A) | `llm/provider/provider.go:477` | `if recovered(it, keyed[ev.ItemKey]) {` | gobble-cli `1a2d0e0` | read |
| S3 | an id unique within a session (Amendment A) | `types_gen.go:9058` | `Unique identifier for a message within a session.` | acp-go-sdk2 `v1.38.0` | read |
| E20 | a released id is free again (Amendment B, 2026-11-29) | `session/tree.go:261-266` | `return ok \|\| t.reserved[id]` | gobble-cli `1a2d0e0` | read |
| E21 | the fallback draw is unchecked (Amendment B) | `session/session.go:299` | `return randomHex(16)` | gobble-cli `1a2d0e0` | read |

## Execution record

Nothing executed.
