---
status: proposed
date: 2026-11-28
associated-madr: "0074-MADR-leave-room-for-reasoning-in-the-title-cap.md"
---
<!-- markdownlint-disable MD013 MD024 MD033 MD036 MD060 -->

# Implement leaving room for reasoning in the title's output cap

Associated MADR: [0074-MADR-leave-room-for-reasoning-in-the-title-cap.md](0074-MADR-leave-room-for-reasoning-in-the-title-cap.md)

*(2026-11-28: drafted while the MADR is `proposed` with O1, O2 and O3 open. Nothing here runs until the owner rules them, accepts the MADR,
approves this PLAN and says `proceed`. Phase 0 exists only if O1 is ruled option 1; Phase S only if O2 is ruled option 1.)*

*(2026-11-28: the owner ruled O1 option 1, O2 option 1 and O3 option 1 (MADR Amendment 1). Phase S is the separate SDK record, shipping in
`v1.35.0`; this PLAN's Phase 1 builds on that release and adds `TestReasoningForListed_0074` (MADR R18). Phase 0 ran; see the execution record.
The size of `A` is open as MADR R17 / O4.)*

*(2026-11-28: the owner ruled O5 "512 extra, cap 640 (Recommended)" (MADR Amendment 3): `A = 512`, so `128 + A` below is 640 and
`TestTitleCapReasoning_0074/c_between`'s `C` is 384. The MADR is `accepted`; this PLAN stays `proposed` until the owner approves it. It builds in
gobble `v0.12.0` after SDK `v1.35.0`, together with the SDK's none/minimal record.)*

## Goal

gobble `v0.12.0` names a session with a reasoning title model: the title asks `min(128 + A, C)` at the lowest thinking level, in one request,
and a model the catalog says does not reason still asks `min(128, C)`.

## Scope

### In scope

* `acpserver/title.go`: the allowance constant and the cap (MADR R1 to R5, R9).
* `acpserver/title_test.go`, `acpserver/sentlimit_test.go`: the new tests below.
* Docs: `docs/architecture.md:130` ("The title asks `min(128, C)`"), `README.md:61` (session titles), the comment at `acpserver/title.go:191-192`,
  `docs/README.md`'s index rows for this pair.
* If O2 is ruled option 1: `llm/provider/provider.go:836-845` (`reasoningFor`) and the SDK pin, after the SDK record named in Phase S.

### Out of scope

* MADR R15, R16; follow-ups FU1 to FU3 (unless O2 option 1 pulls FU2 and FU3 in).
* Record 0073's parked files: this PLAN starts only after 0073's `v1.35.0` bump is committed by the owner.

## Implementation Steps

### Phase 0 (only if O1 is option 1): measure

1. Add `acpserver/live_title_0074_test.go`, build tag `live`, gated by `GOBBLE_LIVE_0074`; `OPENAI_API_KEY` by name only. It sends the title's
   request (`titlePrompt`, `Levels(info)[0]`, `MaxTokens` 16,384) for each prompt of a fixed set (a one-line prompt, a 2,000-rune prose prompt,
   a 2,000-rune code-and-error prompt; three runs each) and writes one allowlisted line per call to a git-ignored file: model, effort sent,
   status, stop reason, output tokens, reasoning tokens.
2. `A` is the smallest power of two at least twice the largest reasoning count. Record the table and `A` in the MADR (dated amendment) before
   Phase 1.

### Phase S (only if O2 is option 1): the SDK

1. A go-llmprovider-sdk record of its own makes `wire.Ladder` accept `none` and `minimal` where the model's facts list them; it ships in an SDK
   release. gobble's pin moves to it under 0073's successor or this PLAN's deviation entry, as the owner rules.
2. `reasoningFor` takes the model's efforts: `off` is `none` and `minimal` is `minimal` when listed, else as today.

### Phase 1: the cap

1. Re-ground: confirm at HEAD `acpserver/title.go:33`, `:190-197`, `acpserver/outputlimit.go:50-62`, `llm/llm.go:179-182`,
   `llm/provider/model.go:427-429`, `llm/catalog/catalog.go:24-43`; record any drift in the execution record.
2. Red: write the tests below; run `go test ./acpserver -run 'Title.*_0074'` on this Mac (one package). New names take their red from their
   plants.
3. Code: `titleReasoningTokens = A`; in `writeTitle`, `maxTokens := titleMaxTokens`, plus `titleReasoningTokens` when
   `info.ReasoningKnown && info.Reasoning`, then `min(maxTokens, c)` when `c > 0` as now. Comment cites 0074-MADR R1 to R4.
4. Docs step (rows below), then the gates.

### Tests (one per decided row)

| Row | Test | Asserts |
| :--- | :--- | :--- |
| R1, R2, R9 | `TestTitleCapReasoning_0074/reasons` | `Reasoning: true, ReasoningKnown: true`, `C` unknown: `MaxTokens == 128 + A`; `Thinking == catalog.Levels(info)[0]` |
| R2 | `…/reasons_c_large` | `C` 8,192: `128 + A` |
| R3 | `…/not_reasoning` | `ReasoningKnown: true, Reasoning: false`, `C` 8,192: 128 |
| R4 | `…/c_between` | reasoning, `C = 128 + A/2`: `C` |
| R4 | `…/c_below_128` | reasoning, `C` 100: 100 |
| R10 | `…/cut_at_larger_cap` | reasoning; the reply ends `StopMaxTokens`: no name, one `title` usage entry, "cut at its output limit" logged |
| R11 | `TestTitleObservedResent_0074` | reasoning; first reply refused with `Observed` 200: requests `[128 + A, 200]`, the cap saved |
| R12 | `…/empty_answer_not_resent` | reasoning; the reply is an `llm.ErrIncomplete` error: one request, no name, logged |
| R13 | `TestTitleUnderPlan`, `TestTitleGateReadsOnlyWhenATitleIsAsked` | unchanged, run |
| R14 | covered by R1's `Options.ModelInfo` input | |
| existing | `TestTitleCapUnchanged_0071`, `TestTitleCapFromLimits_0071`, `TestTitleCutDiscarded_0071`, `TestTitleCutNotRetried`, `discover_test.go:497`'s case | unchanged and green (their models carry no reasoning fact); if O3 is ruled option 2, the first two are amended under the MADR's named row |

### Plants (each on a scratch clone, one production change, caught only by its row's test)

| Plant | Change | Caught by |
| :--- | :--- | :--- |
| P1 | the allowance dropped | `…/reasons`, `…/reasons_c_large` |
| P2 | the allowance added for every model | `…/not_reasoning` |
| P3 | the `min(·, C)` removed for the reasoning branch | `…/c_between`, `…/c_below_128` |
| P4 | `Thinking` set to `Levels(info)[len-1]` | `…/reasons`'s `Thinking` assertion |
| P5 | the resend sends `128 + A` again instead of `Observed` | `TestTitleObservedResent_0074` |
| P6 | a retry added on `llm.ErrIncomplete` | `…/empty_answer_not_resent` |

gobble has no `tools/plant.py`; each plant is applied by a scratch-directory Python script to a clone outside the tree, and the failing line is
quoted in the execution record.

### Docs rows to produce

* `docs/architecture.md:130` — the title's cap sentence.
* `README.md:61` — titles with a reasoning small model; models.json `reasoning: true` for an unknown one (if O3 option 1).
* `acpserver/title.go:191-192` — the comment.
* `docs/README.md` — this pair's index rows.

## Verification

* Exit criterion per phase: no blocker, every decided row tested, every plant caught.
* Gates: `go test ./acpserver` on this Mac; the full suite through `~/.agents/skills/available-dev-hosts/scripts/run-heavy -- make preflight`
  (or `scripts/run-on-host` on the host `pick-host` prints); `-race` only through `run-heavy`/`run-on-host`; `make check-records`;
  `make markdownlint`; the pre-add check.
* `code-reviewer` reviews the diff before the coordinator stages.

## Rollout and Rollback

Ships in `v0.12.0`, after 0073's `v1.35.0` bump. Rollback is the revert of this change's commit; no stored data changes.

## Execution Record

### Phase 0, pass 1 (2026-11-28)

Run at the coordinator's instruction after the owner ruled O1 "Measure first (Recommended)", before the MADR is `accepted`. It was a
measurement and changed nothing in the tree.

* **Driver:** `<scratch>/gtitle/measure.py` (Python 3 stdlib, raw HTTP; the key from `OPENAI_API_KEY` by name, never printed). It reads
  `titlePrompt` from `acpserver/title.go`. Results: `<scratch>/gtitle/measure-results.jsonl`, allowlisted fields only.
* **Result:** 12 of 12 HTTP 200, `completed`, text present; `reasoning_tokens` 0 in all twelve (ten at `low`, two at `none`); `output_tokens`
  17 to 18. The table is in the MADR's Amendment 1.
* **Deviation 1 (2026-11-28).** Step 1 named a live test in the tree (`acpserver/live_title_0074_test.go`) and three prompt shapes. The
  coordinator's brief replaced it with a scratch driver, one short coding prompt, ten requests at `low` and two at `none` (two more than
  O1's "about ten"). No file was added to the tree.
* **Deviation 2 (2026-11-28).** Step 2's rule gives `A = 1` from a largest count of 0. Stopped: MADR R17 and O4 are open with the owner.
  Phase 1 waits for that ruling and for SDK `v1.35.0` (MADR R18).

### Phase 0, pass 2 (2026-11-28)

After the owner ruled O4 "Measure a bit more, then decide (Recommended)" (MADR Amendment 2).

* **Driver:** `<scratch>/gtitle/measure2.py`, reusing `measure.py`'s request, call and allowlist; three long first messages (prose 1,871
  runes, code 1,487, stack trace 1,544). Results: `<scratch>/gtitle/measure2-results.jsonl`.
* **Result:** 12 of 12 HTTP 200, `completed`, text present. `low` × 10: `reasoning_tokens` 0 in all, `output_tokens` 13 to 18. `medium` × 2:
  `reasoning_tokens` 247 and 52, `output_tokens` 263 and 66. The cause is confirmed (MADR R20).
* **Deviation 3 (2026-11-28).** The rule again gives `A = 1`. Stopped, as the coordinator's brief directs: MADR R17 and O5 are open with the
  owner.
