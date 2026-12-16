---
status: proposed
date: 2026-12-16
associated-madr: "0086-MADR-live-prompt-queue-for-everything-that-asks-the-user.md"
---
<!-- markdownlint-disable MD013 MD024 MD033 MD036 MD060 -->

# Implement the live prompt queue for everything that asks the user

Associated MADR: [0086-MADR-live-prompt-queue-for-everything-that-asks-the-user.md](0086-MADR-live-prompt-queue-for-everything-that-asks-the-user.md)

*(2026-12-08: approved, on the owner's ruling, AskUserQuestion, quoted exactly with its label: **"Accept both (Recommended)"**. The
PLAN stays `proposed` until its first phase runs. Entry gates: P1 after P0; P2 after 0076 P6a and 0085 Phase 2 are committed (and the
0076 R420 pointer note, R10); P3 to P5 after the phase before; P6 after 0076 P10a and P10b and the owner's spec-mode revisit (DD3); P7
after 0076 P11a and P11b and go-tui-lib's record `0032` tagged; Y21 after 0076 P14. Record pass 6 was a failure of the record
(Amendment E).)*

*(2026-12-07: drafted while the MADR is `proposed` with Q1 to Q6 open. Nothing here runs until the owner rules them, the MADR is
`accepted`, this PLAN is approved, and the owner says to proceed. Where a step depends on a ruling, it names the recommended option
and P0 rewrites it to the option ruled.)*

*(2026-12-08: Amendment A, at the end, carries the owner's rulings and the review: P1 gains the generator, P4 the four-choice
decisions, P7 is rewritten as the CLI's cards; Q5 is decided.)*

## Goal

Every prompt gobble raises, at the root or in any minion of its tree, goes through one queue per root: ordered by the MADR's key,
journaled in the root's session file, retried after a process death as Q2 rules, presented one at a time to a plain ACP client and
in batches to a client that offers `_meta.gobble.promptQueue`, with its items described by `acpext/promptqueue.schema.json`.

## Scope

### In scope

* `acpext`: `prompt.go`, `promptqueue.schema.json`, `types.go` (the two `promptQueue` members), `doc.go`, `roundtrip_test.go`,
  `testdata/` (frames and `prompt_order.vectors.json`), `prompt_test.go`.
* `acpserver`: `askqueue.go` (items, order, cap, latch), `askpresent.go` (the presenter, the window, batches, the degraded paths),
  `askjournal.go` (entries, rebuild, re-ask), `askuser.go` (the `ask_user` tool); the askers `question.go`, `modes.go`, `grants.go`,
  `personality.go`, `trust.go`, `minionclient.go` (the gate removed); `agent.go` (a queue per root, close, the offer, the re-ask at the
  next prompt); the tests the phases name.
* `acpclient` and `internal/cli` for Q5's ruled option (P7).
* Docs in the phase that changes them: `acpext/doc.go`, `acpserver/doc.go`, `docs/architecture.md` (`acpext`, `acpserver`,
  `acpclient` rows), `README.md` (the `acpext` paragraph, the tool list), `docs/guides/terminal-mode.md`.

### Out of scope

* The MADR's X1 to X6 and I13; `docs/README.md`'s index rows (the coordinator's); magic-cli-remote (its own record); the 0076 records
  (the coordinator carries the MADR's proposed amendment).

## Base and pins

*(2026-12-16, Amendment F: the base is now `3e16518`; see below. The pins below are the records' as written; at `3e16518` go is 1.27.5 and
go-tui-lib/v2 is v2.12.1.)*

gobble-cli `e34ef07`, read with other builders' uncommitted 0085 Phase 1 and 0076 P6 record work in the tree; acp-go-sdk2 `v1.38.0`;
`acpext/v0.7.0`, then the tag P1 asks for; google/jsonschema-go `v0.4.3`; magic-cli-remote `9ef916f4`, read only.

## Rules for every phase

* **Re-ground first.** Each phase's first step re-reads every MADR line it cites at the phase's base and records moved anchors in its
  execution entry; a moved anchor is noted, a changed meaning is a deviation.
* **Tests red first.** Each row's test is run at the phase's base and seen failing, or, for a guard, seen passing and held by its
  plant. "new" below means the test names something the phase adds, so its red is its plant's.
* **Plants.** One production change each, on a scratch clone, never in the tree, with the plant tool 0076-PLAN uses (go-shared's
  `scripts/plant.py` from the sibling checkout, R288, or its scratch copy until that lands); a plant is caught when at least one test
  fails and every failure names the plant's row. Plant files at `<scratch>/plants-0086-pN.json`.
* **Rows in names.** Every test failure message carries its row tag (`[S4]`, `[N8]`), so a plant's catch is read from the output.
* **Gates.** 0076-PLAN's gate set by name, g1 to g16, with g10 not applicable (no `scripts/check_claims.py`). Heavy runs go through
  `run-heavy` on this Mac or `run-on-host` on the host `pick-host` prints, one at a time per host; every phase ends with g16, the
  Windows laptop's `go test -count=1 ./...` (and `go -C acpext test -count=1 ./...` where the phase touches `acpext`).
* **Exit criterion of every phase:** no blocker; every row of the phase tested; every plant caught. A third build pass of one phase is
  a deviation: stop and ask.
* **Docs in the phase.** A phase that changes behaviour a doc states fixes that doc in the same commit.

## Implementation Steps

### P0. Records and rulings

1. Re-ground every line the MADR cites at the build's base, F1 to F11 and the evidence of E4's removal.
2. Record the owner's rulings on Q1 to Q6 as rows, each quoted exactly with its label; rewrite the steps below that name a
   recommended option where another was ruled; annotate I16, N3 and J7.
3. Hand the coordinator the MADR's proposed 0076 amendment (R86's fallback, R102, Q182) word for word.

**Gates.** g7, g8, g9. **Exit.** The MADR `accepted`; this PLAN approved. **Size.** XS.

### P1. The contract in `acpext`

**Needs.** P0.

**Files.** `acpext/prompt.go` (new), `acpext/promptqueue.schema.json` (new, embedded), `acpext/types.go`, `acpext/doc.go`,
`acpext/prompt_test.go` (new), `acpext/roundtrip_test.go`, `acpext/testdata/` (four frames, `prompt_order.vectors.json`).

**Steps.**

1. The schema, draft 2020-12, with MADR D20's definitions; `PromptQueueSchema()` returns a new copy of the embedded bytes.
2. The flat Go types and words of MADR D21: `MetaPrompt`, `PromptMeta`, `PromptOrigin`, `BatchSlot`, `Question`, `QuestionOption`,
   the kinds, priorities and batching words; `ClientCapabilitiesMeta.PromptQueue` and `CapabilitiesMeta.PromptQueue`, each `omitzero`.
3. The vectors: at least one pair per key member (priority, depth, order, seq) and one per default, each `{a, b, want: -1|0|1}`.
4. The doc section "The prompt queue": the offer, `_meta.gobble.prompt`, batches as hints, the order, the schema, plain clients.

| Row | Test | Red at the base because | Plant |
| :--- | :--- | :--- | :--- |
| S2 *(2026-12-08, Amendment A: superseded by G1 to G4)* | `TestPromptSchemaTypes_0086`: every schema property of `PromptMeta`, `PromptOrigin`, `BatchSlot`, `Question`, `QuestionOption` equals a JSON name of the matching type, both ways (reflect and `encoding/json` only) | new | PS2: `Order` tagged `rank` in Go only |
| S3 | `TestFramesRoundTrip` gains four strict frames: a `session/request_permission` with `_meta.gobble.prompt`, an `elicitation/create` with it, the offer, the answer | new | PS3: `Attempt` given `omitzero` |
| N4 | `TestPromptOrderVectors_0086` (acpext half): the vectors parse into `PromptMeta` pairs, each `want` in {-1, 0, 1}, no pair repeated | new | PN4a: a vector's `want` flipped (caught in P5 by the root half) |
| (schema) | `TestPromptQueueSchema_0086`: the bytes are JSON, `$schema` is draft 2020-12, `$id` as D19, every `$ref` resolves within the file | new | PSx: a `$ref` to a missing definition |
| (fuzz) | `FuzzPromptMeta_0086`: random JSON decoded into `PromptMeta` never panics, and a decoded value re-encodes to JSON that decodes equal | new | none: a fuzz target |

**Gates.** g1 (`go -C acpext test`), g2, g7, g8, g9, g11, g13 (`make check-acpext-deps`), g14 (`FuzzPromptMeta_0086`), g15, g16.
**Docs.** `acpext/doc.go` (the section); `README.md`'s `acpext` paragraph and `docs/architecture.md`'s `acpext` row — fixed.
**Exit.** The gates exit 0; the owner tags `acpext/v0.8.0`, or the next free minor tag (MADR D21). **Size.** S.

### P2. The queue and plain-client presentation

**Needs.** P1's tag; 0076 P6a committed (it builds Q182's interim gate, which this phase removes); 0085 Phase 2 committed (both change
`acpserver/agent.go`'s turn); `go.mod` moved to P1's tag.

**Files.** `acpserver/askqueue.go`, `acpserver/askpresent.go` (new); `question.go`, `modes.go`, `grants.go`, `personality.go`,
`trust.go`, `minionclient.go`, `agent.go`; `acpserver/askqueue_0086_test.go`, `acpserver/askpaths_0086_test.go` (new);
`acpclient/acptest` (a client that records the order of requests and can decline a form with `_meta`); `go.mod`, `go.sum`.

**Steps.**

1. `askQueue` per root: `enqueue(item) (*ask, error)` mints `seq`, checks the cap of 64 (D17), inserts by the key (D5) under its
   mutex; `ask.wait(ctx)` returns the answer or the withdrawal; one settle latch per item (D11, D18). No I/O under the mutex (M4).
2. The presenter: one goroutine per root queue, started with the first item, ended with the root (C11); the 50 ms window when idle
   (D7, a clock seam); for a plain client one item outstanding per root (D9), sent with today's request bytes.
3. Each asker of F1 builds its item and waits on the queue instead of calling the connection; `trust` and `plan_exit` are `alone`;
   every producer's item validates against `#/$defs/Item` (S1). `minionClient` enqueues with the minion's origin and depth, its title
   prefix, call id and `_meta.gobble.minion` as today; `gate` is deleted (O4, R1).
4. Withdrawal by the asker's context (C1, C2), by the root's cancel over its tree (C4), by the minion's cancel (C3); a client failure
   returns to the asker (C8); a selected option not offered refuses (S12).

| Row | Test | Red at the base because | Plant |
| :--- | :--- | :--- | :--- |
| S1 | `TestAskSchema_0086/producers` (each of the six askers of F1, the forwarder among them; `ask_user`'s case in P4) | new | PS1: the forwarder omits `seq` |
| S12 | `TestAskAnswers_0086/unknown_option` | new | PS12: an unknown option taken as `allow_once` |
| S14 | `…/late_answer` | new | PS14: the late "always" saves its rule |
| S15 | `TestAskQueue_0086/cap` | new | PS15: the cap unchecked |
| S16 | `…/root_gone` | guard: passes at the base (R409), held by its plant | PS16: enqueued into the dead root's queue |
| I1 to I5 | `TestAskPaths_0086/root_permission`, `…/plan_exit`, `…/grant`, `…/consent`, `…/trust` (an `acptest` client records the request order with a queued minion item ahead) | red at the base: each sends at once, ahead of the waiting item | PI1 to PI5: each asker sends directly |
| I7, I8 | `…/minion_depth1_foreground`, `…/minion_depth1_background`, `…/minion_depth2` | new | PI7: the forwarder keeps its gate; PI8: depth-2 given depth 1 |
| I9 | `…/plain_client`; `TestSession`'s `session.golden` unchanged | guard, held by its plant | PI9: `_meta.gobble.prompt` sent unasked |
| I11 | `…/line_cli_plain`, `…/print_declines`; `go test ./internal/cli/...` | guard | none |
| I12 | `…/magic_rules` | new | PI12: `_meta` on a plain client's form (P4 adds forms; this phase asserts the permission half) |
| I14 | the `authsignin` suite | guard | none |
| I15 | `…/two_roots` | new | PI15: one queue per connection |
| N1, N2 | `TestAskOrder_0086/key`, `…/defaults` | new | PN1: depth before priority; PN2: every minion `order` 0 |
| N5, N6 | `…/no_preemption`, `…/root_next` | `…/root_next` red at the base (first come, first served) | PN5: the outstanding item withdrawn; PN6: FIFO |
| N7 | `…/window` | new | PN7: no window |
| N10 | `TestAskPaths_0086/plain_one_at_a_time` | new | PN10: two sent |
| A1 | the 0005, 0029 and 0076 permission suites | guard | none |
| A5 | `TestAskAnswers_0086/cancelled` | new | PA5: a cancel taken as a reject with feedback |
| C1 to C4 | `TestAskCancel_0086/queued`, `…/outstanding`, `…/minion_cancel`, `…/root_cancel`; `TestMinionQuestion_0076/late_always_after_cancel` | new; the 0076 test a guard | PC1, PC2, PC4 |
| C8 | `…/outer_error` | guard (R373), held by its plant | PC8: the failure answered `cancelled` |
| C11 | `…/no_goroutine_left` | new | PC11: the presenter never stopped |
| C12 | `…/request_scoped_asker` | new | none: held by PC1 |
| M1 | `TestAskQueue_0086/fan_out` (g4: `-race -count=20`) | new | PM1: the insert outside the mutex |
| M2 | `…/latch` | new | PM2: the latch checked after the release |
| M4 | `…/no_lock_across_io` (a send seam that blocks; a second enqueue completes) | new | PM4: the send under the mutex |
| M5 | `…/two_from_one_session` | new | PM5: a session's second item replaces its first |
| R2, R3 | the 0076 question suites, `…/question_takes_prompt` when built | guard | none |
| R5 | g13 `make archtest` | guard | none |

**Gates.** g1 (`./acpserver ./acpclient/... ./internal/cli/...`), g2, g3, g4 (required, with the `-race -count=20` run above), g5, g6
(`apidiff` sees no exported change), g7, g8, g9, g11, g13 (`make archtest`), g15, g16. **Docs.** `docs/architecture.md`'s `acpserver`
row (the queue replaces the gate) and `acpserver/doc.go` — fixed. **Exit.** The gates exit 0; plants caught. **Size.** L (about 600
lines of Go, 900 of tests).

### P3. The journal, crashes and resume

**Needs.** P2; Q1 and Q2 ruled (written for their first options).

**Files.** `acpserver/askjournal.go` (new); `askqueue.go`, `askpresent.go`, `agent.go` (load, resume, close, the next prompt);
`acpserver/askjournal_0086_test.go`, `acpserver/askcrash_0086_test.go` (new: 0037 D40's re-run-and-kill harness, with kill seams).

**Steps.**

1. `gobble.ask` (the item) through `liveSession.append` before the first send; `gobble.ask_settled` at the settle, before the asker
   resumes (D12, A2); a failed append warns and goes on (C9).
2. `session/close` writes each withdrawn settle before the log closes (C5); `Agent.Close` writes nothing (C6).
3. The rebuild at `session/load` and `session/resume`: entries on the current path, this session's, no settle; the first of
   duplicates; unknown priority as `normal`; an unknown kind or bad data warned and skipped (J4 to J6, S7 to S10).
4. Q2's first option: at the next `session/prompt`, before the first model call, the open root items are presented again with
   `attempt` + 1, the turn waits for them, a `cancelled` answer dismisses one; minion items settle `interrupted` (J8); one note enters
   the model's first request, as 0076's queued messages do.
5. The measurement (MADR "The load"): `BenchmarkAskQueue_0086` and the fan-out latency over 1,000 rounds of nine askers; quote ns/op,
   allocations and p99 in the execution record. A p99 over 1 ms stops the phase.

| Row | Test | Red at the base because | Plant |
| :--- | :--- | :--- | :--- |
| A2 | `TestAskAnswers_0086/settle_before_release` | new | PA2: released first |
| C5 | `TestAskCancel_0086/close` | new | PC5: the log closed first |
| C6 | `…/agent_close_leaves_open` | new | PC6: settles written at `Agent.Close` |
| C7 | `TestAskCrash_0086/killed_open` | new | PC7: `gobble.ask` appended after the send |
| C9 | `…/append_failure` (the store's write seam fails) | new | PC9: the presentation blocked on the failed append |
| J1 to J3 | `TestAskJournal_0086/entries`, `…/minion_in_root_file`, `…/id_is_entry_id` | new | PJ1, PJ2, PJ3 |
| J4 to J6 | `…/rebuild`, `…/fork_copy`, `…/off_path` | new | PJ4, PJ5, PJ6 |
| J7 | `TestAskResume_0086/reask_next_prompt`, `…/note_once`, `…/always_saved`, `…/dismissed` | new | PJ7a: re-asked after the model call; PJ7b: the note sent twice |
| J8 | `…/minion_stale` | new | PJ8: a dead minion's question re-asked |
| J9 | `TestAskCrash_0086/answered_not_recorded`, `…/settled_rule_lost` | new | PJ9: the settle written after the release |
| J10 | `TestAskResume_0086/attempt` | new | PJ10: a new id at re-ask |
| J11, J12 | `TestAskJournal_0086/unwritten_session`, `…/old_version` | guards on the store's rules | PJ12: the append's refusal blocks the prompt |
| J13, J14 | `…/replay_silent`, `…/not_in_history` | guards | PJ13: replayed as agent text; PJ14: the entries made messages |
| J15 | `…/across_compaction` | new | PJ15: the rebuild reads only after the last compaction |
| S7 to S10 | `…/unknown_priority`, `…/unknown_kind`, `…/bad_data`, `…/duplicate_ids`, `…/orphan_settle` | new | PS7 to PS10 |
| M3 | `…/interleave` | new | none: held by R412's PL412 |
| R6 | none: no sync is added (a statement) | | |

**Gates.** g1 (`./acpserver ./session/...`), g2, g3, g4 (required), g5, g6, g7, g8, g9, g11, g15, g16 (the crash test runs on every
host, as 0037 D40's does). **Docs.** `docs/architecture.md`'s `acpserver` row (the journal; resume) and `acpserver/doc.go` — fixed.
**Exit.** The gates exit 0; plants caught; the measurement quoted and within its bound. **Size.** M (about 400 lines of Go, 700 of
tests).

### P4. `ask_user` and questions

**Needs.** P3; Q4 and Q6 ruled (written for their first options).

**Files.** `acpserver/askuser.go` (new), `askpresent.go` (forms and the degraded path), `acpserver/askuser_0086_test.go` (new),
`acpserver/testdata/ask/` (form goldens).

**Steps.**

1. The tool `ask_user`: input `#/$defs/AskUserArgs`, validated by google/jsonschema-go before anything is queued; duplicate question
   ids and option values refused; offered to the root, and to minions per Q6, a minion's priority clamped to its ceiling.
2. Presentation (D10): a form per item to a client with `elicitation.form`, no `_meta` unless the client offered the extension; else
   single-select questions as permission requests, the rest refused to the model; a form refused at run time settles `unsupported`.
3. Answers (D11): one line per question; decline; content checked against the form.

| Row | Test | Red at the base because | Plant |
| :--- | :--- | :--- | :--- |
| I6 | `TestAskPaths_0086/question` | new | none: red at the base (no tool) |
| S1 | `TestAskSchema_0086/producers`, the `ask_user` case | new | PS1b: `questions` omitted from a question item |
| S4 to S6 | `TestAskUser_0086/invalid_args`, `…/duplicate_ids`, `…/two_recommended` | new | PS4, PS5, PS6 |
| S13 | `TestAskAnswers_0086/invalid_form_content` | new | PS13 |
| S17, S18 | `TestAskUser_0086/form_refused`, `…/minion_prefixed` | new | PS17, PS18 |
| N3 | `…/attributes` (`priority`, `order`, `batching` on the call; a minion clamped) | new | PN3: a minion's priority unclamped |
| N12, N13 | `…/form` (golden), `…/degrade` | new | PN12, PN13 |
| A3, A4 | `TestAskAnswers_0086/question_accept`, `…/question_decline` | new | PA3, PA4 |
| I12 | `TestAskPaths_0086/magic_rules`, the form half | new | PI12 |

**Gates.** g1, g2, g3, g4, g5, g6, g7, g8, g9, g11, g14 (`FuzzAskUserArgs_0086`: random arguments never panic and never queue an
invalid item), g15, g16. **Docs.** `README.md`'s tool list and `docs/architecture.md` (the tool) — fixed. **Exit.** As every phase.
**Size.** M (about 450 lines of Go, 650 of tests).

### P5. Offering clients: the member, the window and batches

**Needs.** P4.

**Files.** `acpserver/agent.go` (the offer and answer), `askpresent.go` (batches), `acpserver/askbatch_0086_test.go` (new), the
`minion` tool's `prompts` argument (Q4's first option) in `subagent/tool.go` and its schema.

| Row | Test | Red at the base because | Plant |
| :--- | :--- | :--- | :--- |
| S11 | `TestPromptQueueOffer_0086/offered`, `…/malformed` | new | PS11: the whole struct decoded at once |
| S3 | `TestAskSchema_0086/frames` (gobble's sent frames validate) | new | PS3 (again) |
| I10 | `TestAskPaths_0086/offering_client` | new | PI10: one at a time to an offering client |
| N3 | `TestAskOrder_0086/minion_prompts_argument` | new | PN3b: the `minion` call's `order` ignored |
| N4 | `TestPromptOrderVectors_0086` (root half: gobble's comparator agrees with every vector) | new | PN4: the `seq` tiebreak reversed |
| N8, N9, N11 | `TestAskBatch_0086/formation`, `…/cap_16`, `…/alone`, `…/immutable`, `…/partial`, `…/index_below_size` | new | PN8, PN9, PN11 |

**Gates.** g1, g2, g3, g4, g5, g6, g7, g8, g9, g11, g15, g16. **Docs.** `docs/architecture.md` (the offer) — fixed. **Exit.** As
every phase. **Size.** M (about 300 lines of Go, 500 of tests).

### P6. Spec mode (Q3)

**Needs.** P5; 0076 P10b committed.

**Steps.** Q3's first option: a spec client's items go at once under each minion's id, as R86 says, each with `_meta.gobble.prompt`
when the client offered the extension; the queue still journals and settles them.

| Row | Test | Red at the base because | Plant |
| :--- | :--- | :--- | :--- |
| I16 | `TestAskSpecMode_0086/at_once_with_meta`, `…/journaled` | new | PI16: spec items held to one at a time |

**Gates.** g1, g2, g3, g4, g7, g8, g9, g11, g15, g16. **Docs.** `docs/architecture.md` — fixed. **Size.** S.

### P7. The line CLI (Q5) *(2026-12-08, Amendment A: rewritten there; Q5 decided as cards, AD9)*

**Needs.** P5; 0076 P11a and P11b committed.

**Files.** `acpclient/conn.go` (the offer; `elicitation.form` served), `internal/cli/permission.go` (the batch block), the pseudo-terminal
and pseudo-console tests (a `prompt_batch` case).

**Steps.** Q5's first option: the line CLI offers the extension, draws a batch as one block through `ask`, one item at a time with "the
same for the remaining N", and answers forms (single-select and multi-select through `ask`, "other" through the line editor).

| Row | Test | Red at the base because | Plant |
| :--- | :--- | :--- | :--- |
| Q5 | `TestCLIPromptBatch_0086/one_block`, `…/same_for_rest`, `…/form_answered`; the `prompt_batch` probe case printing `0086 case=prompt_batch result=<pass\|fail>` | new | PQ5a: one block per item; PQ5b: "the same for the remaining" applied to every batch |

**Gates.** g1 (`./acpclient/... ./internal/cli/...`), g2, g3, g4, g7, g8, g9, g11, g12, g15, g16. **Docs.**
`docs/guides/terminal-mode.md` (batches and questions) and `docs/architecture.md`'s `acpclient` row — fixed. **Exit.** The probe case
passes on this Mac, the Linux machine and the Windows laptop, each line quoted. **Size.** M.

### P8. Acceptance

**Needs.** P7.

1. A live run on this Mac: a root with three background minions in the line CLI; a batch drawn; the process killed with a prompt open;
   the session loaded and the prompt re-asked; the transcript's frames kept.
2. The same through magic-cli-remote as a plain client: one prompt at a time, in the queue's order, the phone showing each.
3. The coordinator told that magic-cli-remote's follow-up can start (R7).

**Gates.** g6 on the three hosts. **Exit.** Both runs pass as written; their frames quoted. **Size.** S.

## Verification

* Per phase: its rows' tests, its plants caught (g11), its gates with host and exit code, its docs rows.
* The whole: every decided row of the MADR is tested in exactly one phase (the row map below); g6 on the three hosts at P8.
* The records: g7 to g9, each seen failing on a planted break on a scratch copy before it is trusted.

### Row map

| Phase | Rows |
| :--- | :--- |
| P0 | O1 to O4; Q1 to Q6 recorded |
| P1 | S2, S3 (acpext frames), N4 (vectors parse) |
| P2 | S1 (but `ask_user`), S12, S14 to S16, I1 to I5, I7 to I9, I11, I12 (permission half), I14, I15, N1, N2, N5 to N7, N10, A1, A5, C1 to C4, C8, C11, C12, M1, M2, M4, M5, R1 to R3, R5, R8 |
| P3 | A2, C5 to C7, C9, J1 to J15, S7 to S10, M3, R6 |
| P4 | I6, S1 (`ask_user`), S4 to S6, S13, S17, S18, N3 (`ask_user`), N12, N13, A3, A4, I12 (form half) |
| P5 | S11, S3 (sent frames), I10, N3 (`minion`), N4 (comparator), N8, N9, N11 |
| P6 | I16 |
| P7 | Q5's rows |
| P8 | R7 |
| none | R4 (P1's tag and P2's require), C10 (a statement; A5's test) |

## Rollout and Rollback

P1 ships in an `acpext` tag the owner cuts. P2 changes the order a plain client sees and nothing else on its wire; P5 adds the member
only for a client that offers it. Each phase is one commit; rollback is reverting it, and a file written by P3 holds custom entries an
older gobble keeps verbatim and ignores (`session/session.go:24-25`).

## Amendment A, 2026-12-08 (record pass 2)

The owner's rulings of 2026-12-07 and 2026-12-08 and the first review's findings are the MADR's Amendment A (AD1 to AD14; rows O5 to
O11, Y1 to Y8, W1 to W3, AC1, AC2, G1 to G5, GA1 to GA9, K1 to K14, T1, C13, R9; open B1 to B3, RA4 to RA7, RA9, Q7). The steps above
that it changes are annotated here, not rewritten; where they differ, this amendment holds. Q5 is decided (cards, AD9), so P7 is
rewritten below; Q1 to Q4, Q6, Q7, B1 to B3, RA4 to RA7 and RA9 are still the owner's.

### P0

Step 2 records the rulings of the MADR's open rows as they come; O5 to O11 are recorded already. Step 3 also hands the coordinator the
RA5 amendment to 0076 when it is ruled (its option 1 lands the 0076 amendment before P2).

### P1, amended: the generator and the contract

**Files added.** `scripts/gen_promptq.py` (new), `scripts/test_gen_promptq.py` (new), `Makefile` (`check-promptq-gen`, in `preflight`),
`acpext/prompt_gen.go` and `acpserver/askjournal_gen.go` (generated, new). `acpext/prompt.go` holds only `PromptQueueSchema` and the
embed. S2's test is replaced by the generator's check (G3).

**Steps added.**

1. The generator (MADR AD5): reads the schema, refuses any construct outside the subset by its schema path, writes the two files flat
   with the generated-code header, runs `gofmt` by argument list, and with `--check` exits 1 naming each file that differs. Exit 2 on
   bad usage.
2. `scripts/test_gen_promptq.py`, a harness that prints one `FAIL <case>` line per failure and goes on: cases `emits_flat_types`,
   `header`, `deterministic`, `refuses_unsupported`, `check_detects_drift`, `package_routing`, each on a schema fixture under
   `scripts/testdata/gen_promptq/`.
3. `make check-promptq-gen` runs the harness, then `python3 scripts/gen_promptq.py --check`; `make preflight` runs it.
4. The vectors' acpext half gains a test-only comparator in `acpext/prompt_test.go`, so PN4a is caught in P1.

| Row | Test | Red at the base because | Plant |
| :--- | :--- | :--- | :--- |
| G1 | `test_gen_promptq.py`: `emits_flat_types`, `header`, `deterministic` | new | PG1: a nested struct emitted |
| G2 | `…`: `refuses_unsupported` | new | PG2: an unknown keyword ignored |
| G3 | `…`: `check_detects_drift`; `make check-promptq-gen` | new | PG3: `--check` compares only file names |
| G4 | `…`: `package_routing` | new | PG4: every type written to `acpext` |
| G5 | g13 `make check-acpext-deps` | guard | none: the gate's own plant |
| N4 | `TestPromptOrderVectors_0086` (acpext half, with the test-only comparator) | new | PN4a: a vector's `want` flipped |

**Gates added.** `make check-promptq-gen`, seen failing on PG3's plant and on a hand edit of `acpext/prompt_gen.go` in a scratch copy.

### P2, amended

* **Plants for its guards:** PI11 (I11), PI14 (I14), PA1a to PA1c (A1), PR2 (R2), PR3 (R3), PR5 (R5), as the MADR's smaller fixes name
  them; R9's `TestMinionLifecycle_0076/question_while_held` joins R2's guards, plant PR9.
* **M2 and M4:** PM2a and PM4a here; PM2b and PM4b in P3. M4's test blocks the send seam here and the append seam in P3.
* **I12:** PI12a here (a second request sent while the first is pending).
* **C13** (`TestAskCancel_0086/withdrawn_in_window`, PC13) and **T1** (`TestAskQueue_0086/no_time_settle`, PT1) join P2.
* **AC1** (`TestAskPaths_0086/plain_standard_only`, PAC1) joins P2 for permissions; its decision half is P4's.
* **W1** (the 0029 suites, PW1) and **GA5** (PGA5) join P2.
* **B2, B3, RA5** change this phase when ruled: under B2's option 1 the minion askers enqueue in-process (files `minion.go`,
  `minionsession.go`); under B3's option 1 a saving settle re-runs the engine over waiting items (`rules.go`, `question.go`); under
  RA5's option 1 the phase rewrites `TestMinionQuestion_0076/root_and_minion_one_gate` and PL420 to queue order.

### P3, amended

* PM2b and PM4b; **B1** and **RA4** change this phase when ruled (a closing state keyed on the connection's end before `endTurns`,
  tested by a real disconnect; `gobble.ask` appended at enqueue with `killed_queued_unsent`); **J8** runs at the next live prompt after
  `claimTurn` (MADR AD13), with 0076's R380 test as a guard; **RA9** sets the re-ask's call id, triggers and request-scoped items.

### P4, amended: decisions

* `ask_user` takes exactly three options a question, at most one recommended and it first, and raises one item per question (AD1);
  forms and the no-form path as AD2; `Settled.outcome` gains `other`.

| Row | Test | Red at the base because | Plant |
| :--- | :--- | :--- | :--- |
| Y1 | `TestAskUser_0086/option_count` | new | PY1 |
| Y2 | `…/recommended_first` | new | PY2 |
| Y3 | `…/one_item_per_question` | new | PY3 |
| Y4 | `…/form` (golden) | new | PY4 |
| Y5, Y6 | `…/other_text`, `…/other_empty`, `…/text_with_choice` | new | PY5, PY6 |
| Y7 | `…/no_form_client` | new | PY7 |
| Y8 | `…/other_reserved` | new | PY8 |
| AC1 | `TestAskPaths_0086/plain_standard_only`, the decision half | new | PAC1 |
| AC2 | `TestAskUser_0086/form_is_acp_schema` | new | PAC2 |
| W2, W3 | `TestAskAnswers_0086/reject_reason`, `…/reject_reason_empty`, `…/plain_reject` | new | PW2 |
| I12 | `TestAskPaths_0086/magic_rules`, the form half | new | PI12b |

N12 and N13 are superseded by Y4 and Y7; S6 by Y2. **RA6** and **RA7** change this phase when ruled.

### P5, amended

GA1 (`…/not_offered_no_answer`, PGA1), GA2, GA3, GA4, GA8 and GA9 join P5's table; D21's answer is sent only to a client that offered
it (AD12). PS3b joins S3.

### P7, rewritten: the line CLI's cards (Q5 decided, AD9)

*(2026-12-08: replaces P7's batch-block steps and its Q5 row above.)*

**Needs.** P5; 0076 P11a and P11b committed; go-tui-lib's record `0032` (the card mechanics) built and tagged. This phase moves gobble's
go-tui-lib requirement to that tag, which this record names as its dependency change.

**Files.** `acpclient/conn.go` (the offer; `elicitation.form` served for decisions), `internal/cli/permission.go` and a new
`internal/cli/cards.go` (the cards composed from go-tui-lib's), `internal/cli/cards_0086_test.go` (new, goldens), the pseudo-terminal and
pseudo-console tests (a `prompt_cards` case), `go.mod`, `go.sum`.

**Steps.** The CLI offers `promptQueue`; holds every waiting prompt; shows them one at a time in the key order (the vectors), with the
status line, the headers, the keys, the highlight's start, "Other…" and `why?` fields, the grid and its narrow list, the closing line, the
no-terminal list, Ctrl+C and the withdrawn card, as AD9 says. "Approve all K once" waits for Q7.

| Row | Test | Red at the base because | Plant |
| :--- | :--- | :--- | :--- |
| K1 to K13 | `TestCLIPromptCards_0086/one_at_a_time`, `…/status_line`, `…/header`, `…/keys`, `…/default_highlight`, `…/skip_and_escape`, `…/other_field`, `…/reject_why`, `…/grid`, `…/narrow`, `…/no_tty`, `…/closing_line`, `…/ctrl_c`, `…/withdrawn_while_shown`, `…/offers`, `…/print_mode`; the `prompt_cards` probe case printing `0086 case=prompt_cards result=<pass\|fail>` | new | PK1 to PK13 |
| K14 | none: the entry gate | | |

**Gates.** g1 (`./acpclient/... ./internal/cli/...`), g2, g3, g4, g7, g8, g9, g11, g12, g13 (`make check-libs`), g15, g16. **Docs.**
`docs/guides/terminal-mode.md` (the cards, their keys, "Other…" and `why?`) and `docs/architecture.md`'s `acpclient` and `internal/cli`
rows — fixed. **Exit.** The probe case passes on this Mac, the Linux machine and the Windows laptop, each line quoted. **Size.** M.

### Row map, amended

| Phase | Rows added |
| :--- | :--- |
| P0 | O5 to O11 |
| P1 | G1 to G5; N4's acpext half with PN4a |
| P2 | W1, GA5, AC1 (permissions), C13, T1, R9; the guards' plants |
| P3 | J8 as AD13 |
| P4 | Y1 to Y8, AC1 (decisions), AC2, W2, W3 |
| P5 | GA1 to GA4, GA8, GA9 |
| P7 | K1 to K14 |
| none | GA6 (as W2), GA7 (as Y5); S2, S6, N12, N13 superseded |

## Amendment B, 2026-12-08 (record pass 3)

The owner ruled every open row of Amendment A, and clarified how a minion's permission reaches the user; the MADR's Amendment B
records the labels, the corrections c1 to c3, BD1 to BD10 and their rows. QR1 is ruled "Never (Recommended)" (2026-12-08): only
the deterministic check answers a minion's request without the user. Where this amendment and the
steps above differ, this amendment holds.

### P0

Step 2 records the rulings, done in the MADR; QR1 is recorded when ruled. Step 3 hands the coordinator the R420 pointer note for 0076,
P2's entry gate (R10).

### P1

* The schema: BD1's `prefixItems` (exactly one recommended, first); `Settled.outcome` gains `other`, `by_rule`, `by_root_grant` and
  `expired`; `Question` has no `multiSelect`.
* **Windows:** `make preflight` runs `scripts/gen_promptq.py --check`, so the Windows laptop needs `python3` on its path for g6; the
  phase's execution record names the interpreter it found.

### P2

* **Entry gate added:** the 0076 amendment, a pointer note on R420, committed (R10).
* **Files added:** `acpserver/minion.go` (the internal `initialize` passes the outer capabilities through, M8), `minionclient.go`
  (`CreateElicitation`; reading `_meta.gobble.prompt`; the root's grant check before the enqueue, BD10), the minion's askers (they
  send their item's `_meta.gobble.prompt`), `rules.go` and `question.go` (BD5's re-run after a saving settle).
* **Rows added:** M6 to M17, S19, W4, R10 (`TestMinionQuestion_0076/root_and_minion_one_gate` and PL420 rewritten to queue order).

| Row | Test | Red at the base because | Plant |
| :--- | :--- | :--- | :--- |
| M6 to M10 | `TestAskPaths_0086/minion_item_keeps_kind`, `…/minion_form_forwarded`, `…/minion_plan_exit`, `…/minion_attributes`; `TestMinionLink_0086/capabilities_pass_through` | new | PM6 to PM10 |
| M11 to M17 | `…/minion_via_root`, `…/minion_by_root_grant`, `…/minion_by_root_reject`, `…/minion_beyond_grants`, `…/minion_always_inherited`, `…/current_grants_spawn_mode`, `…/root_bypass_later`, `…/minion_depth2_to_root` | new | PM11 to PM17 |
| S19 | `…/minion_bad_meta` | new | PS19 |
| QR1 | `TestAskPaths_0086/root_model_cannot_answer` | guard: no such path exists at the base, held by its plant | PQR1: a waiting minion item settled from the root's turn |
| W4 | `TestAskAnswers_0086/always_settles_covered_queued`, `…/covered_shown_withdrawn`, `…/reject_always_covers` | new | PW4 |
| R10 | `TestMinionQuestion_0076/root_and_minion_one_gate`, rewritten | red at the base: it holds first come, first served | PL420, rewritten |

### P3

**Rows added:** C14 (`TestAskCrash_0086/real_disconnect_minion_outstanding`, PC14; the closing state keyed on the connection's `Done`,
c1), J16 (`…/killed_queued_unsent`, PJ16), J17 to J19 (`TestAskResume_0086/fresh_call_id`, `…/usage_no_reask`,
`…/request_scoped_expired`, PJ17 to PJ19).

### P4

**Rows added:** Y9 (`TestAskUser_0086/other_in_tool_result`, PY9), Y10 (`TestAskAnswers_0086/one_answer_only`, PY10), Y11
(`…/recommended_required`, PY11), Y12 (`TestMinionTools_0086/no_ask_user`, PY12), Y13 (`…/no_form_client_other`, PY13), RA6
(`…/form_drawable_by_magic`, PRA6), RA7 (`…/siblings_independent`, PRA7). Y7 is superseded by Y13. I12's fixture follows magic's
real table (c2).

### P7

**Rows added:** K9's `…/no_tty_other`; K15 (`…/other_echoed`), K16 (`…/approve_all_alike`, `…/not_alike`, PK16), K17
(`…/grid_partial`, PK17), K18 (`…/non_grid_kinds`, PK18), K19 (`…/escape_then_return`, `…/arrival_while_shown`, PK19a, PK19b); K5's
return path is K19's. `/prompts` joins the slash commands (`internal/cli/slash.go`).

### Row map, Amendment B

| Phase | Rows added |
| :--- | :--- |
| P0 | O12; QR1 recorded |
| P2 | M6 to M17, S19, W4, R10, QR1 |
| P3 | C14, J16, J17 to J19 |
| P4 | Y9 to Y13, RA6, RA7 |
| P7 | K15 to K19, K9's `no_tty_other` |
| none | Y7 superseded; Q1 to Q4, Q6, Q7, B1 to B3, RA4, RA5, RA9 are rulings whose rows are listed |

## Amendment C, 2026-12-08 (record pass 4)

*(2026-12-08: record pass 4, a failure of the record: the fourth pass on this pair. The owner ruled **"Apply, confirm, accept
(Recommended)"**: this amendment is applied, confirmed by a delta check, then accepted on the owner's word.)*

The MADR's Amendment C records NB1, NB3 and the owner's words on minion decisions (BD11 to BD14; rows O13, Y14 to Y18, M18, J20, W5,
C15). Where this amendment and the steps above differ, this amendment holds.

### P2

* **Files added:** `acpserver/grants.go` and `acpserver/permissions.go` (BD13's sweep after `addGrants` and `addRule`).
* **Rows added:** W5 (`TestAskAnswers_0086/grant_settles_covered`, `…/permissions_add_settles_covered`, `…/removal_settles_nothing`,
  PW5); C15 (`TestAskCancel_0086/depth2_parent_cancel`, PC15); J20 (`TestAskJournal_0086/root_grant_journalled`, PJ20), here since
  BD10's check is built here, its reload half re-run in P3.

### P4

* **Files added:** the minion's tool list (`acpserver/minionsession.go`) offers `ask_user`; the minion's `ask_user` sends its form
  across the link (BD4).
* **Rows added:** Y14 (`TestMinionTools_0086/ask_user_offered`, PY14), Y15 (`TestAskPaths_0086/minion_decision_via_root`, PY15), Y16
  (`…/minion_decision_not_by_grant`, PY16), Y17 (`TestAskUser_0086/minion_priority_clamped`, PY17); M7's test becomes
  `TestAskPaths_0086/minion_ask_user_forwarded`, moved here from P2, where M7 keeps the synthetic form. Y12 is superseded by Y14.

### P6

* **Rows added:** M18 (`TestAskSpecMode_0086/minion_by_root_grant`, `…/minion_beyond_grants_at_once`, PM18), Y18
  (`…/minion_decision_at_once`, PY18); I16's spec delivery comes after BD10's check (BD12).

### Row map, Amendment C

| Phase | Rows added |
| :--- | :--- |
| P0 | O13 |
| P2 | W5, C15, J20 |
| P4 | Y14 to Y17; M7's real `ask_user` test |
| P6 | M18, Y18 |
| none | Y12 superseded |

## Amendment D, 2026-12-08 (record pass 5)

*(2026-12-08: record pass 5, a failure of the record: the fifth pass on this pair. The owner ruled **"Apply, confirm, accept
(Recommended)"**: this amendment is applied, confirmed by a delta check, then accepted on the owner's word.)*

The MADR's Amendment D records NC1, NC2, the spec-mode pointer and Y15's wording (DD1 to DD4; rows O14, Y19, K20).

* **P4:** Y19 (`TestAskUser_0086/minion_other_reply_in_chat`, PY19); the root's note and the steer through 0076 R153's path.
* **P6:** before it builds, P6 re-grounds against the owner's spec-mode ruling, to be made when 0076 builds P10a and P10b (DD3);
  BD12, M18 and Y18 are built only as that ruling leaves them.
* **P7:** K20 (`TestCLIPromptCards_0086/card_mapping`, golden, PK20); `internal/cli/permission.go:87` (`permissionQuestion`) changes
  to DD2's Subject, Body and Details.

| Phase | Rows added |
| :--- | :--- |
| P0 | O14 |
| P4 | Y19 |
| P7 | K20 |

## Amendment E, 2026-12-08 (record pass 6)

*(2026-12-08: record pass 6, a failure of the record: the sixth pass on this pair. The owner ruled **"Relay via parent; resume if ended
(Recommended)"** and **"Accept both (Recommended)"**.)*

* **P4:** Y20 (`TestAskUser_0086/minion_other_depth2_relay`, PY20). **Y21** (`TestAskUser_0086/minion_other_ended_resume`, PY21) waits
  in P4 for 0076 P14, its entry gate; if P4 runs first, Y21 is built in its own pass after P14 lands, recorded in the execution record.

| Phase | Rows added |
| :--- | :--- |
| P0 | O15 |
| P4 | Y20; Y21 after 0076 P14 |

## Amendment F, 2026-12-16: base, entry-gate status and files at `3e16518`

*(2026-12-16: an accuracy amendment, no decision changed. The PLAN stays `proposed`; the MADR's Amendment F carries the facts and the
moved citations. Where this amendment and the steps above differ, this amendment holds.)*

**Base.** `3e16518` (`main`). Since `e34ef07`: 0076 P6a `cb50112`, 0076 P6b `fbf1679`, 0085 Phase 2 `4123aa1`, go1.27.5 `b39cbc9`. No Go
file has changed since `fbf1679`. P0's first step re-grounds every cited line from this base, not from `e34ef07`.

**Entry-gate status at `3e16518`.**

| Phase | Gate | Status |
| :--- | :--- | :--- |
| P0 | none (records) | not run |
| P1 | P0 | not met |
| P1 exit | the owner tags `acpext/v0.8.0` (or the next free minor) | not met: the tag is not cut; the latest is `acpext/v0.7.0` |
| P2 | 0076 P6a committed | met (`cb50112`) |
| P2 | 0085 Phase 2 committed | met (`4123aa1`) |
| P2 | P1's tag, `go.mod` moved to it | not met |
| P2 | R10: a committed 0076 pointer note on R420 naming this record | not met: being written, 2026-12-16 (in the 0076 MADR, by another writer) |
| P3 to P5 | the phase before | not met |
| P6 | 0076 P10a and P10b; the owner's spec-mode revisit (DD3) | not met |
| P7 | 0076 P11a and P11b; go-tui-lib `0032` tagged | not met: the `card` package is on go-tui-lib `main`, untagged; the latest tag is `v2.12.1` |
| P4's Y21 | 0076 P14 | not met |

**P2's files.** Add `acpserver/minionbg.go`: `askRoot` (`:525-537`) is where the root's own questions take the minions' gate
(R420's interim), and P2 removes it with the gate. Three askers call it (`question.go:174`, `modes.go:297`, `grants.go:122`); P2 points
them at the queue. `personality.go:117` and `trust.go:105` call the connection directly, as the Files list already assumes.

**P1 and the `acpext` tag.** 0087's Q19 (`/ps`) also needs a next `acpext` minor tag. This PLAN rules no order: the MADR's D21 rule decides it (whoever tags first takes `v0.8.0`), and
[0087-MADR-identify-and-clean-up-stuck-and-orphaned-tool-runs-with-a-registry-and-supervisors.md](0087-MADR-identify-and-clean-up-stuck-and-orphaned-tool-runs-with-a-registry-and-supervisors.md)
R72 only applies it. P1's exit names the tag actually cut and moves P2's `go.mod` to it.

**F3's bound.** If 0076 P7 (batched calls) has landed before P2 builds, F3's bound is re-checked before P2; if it has not, nothing is
re-checked. The MADR's Amendment F says why.

**The critical path.** No phase of this PLAN is on the minion critical path: 0076 needs nothing from it until P2 replaces R420's interim
gate.

## Execution record

Nothing executed.
