---
status: complete
date: 2026-11-29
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

*(2026-11-28: approved. The owner's "Room for reasoning on reasoning models", relayed by the coordinator as the approval to build, and the
coordinator's go-ahead to execute this PLAN on `main` at `c62ba0b` (SDK `v1.35.0` required). The PLAN is `in-progress`.)*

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

Ships in `v0.12.0`, after 0073's `v1.35.0` bump. Rollback is the revert of this change's commit; ~~no stored data changes~~.

*(2026-11-29: stored data does change. R25 and R26 write session files that an older gobble did not: a `thinking_level_change` entry
naming `default`, from `/thinking default` or ACP's `thought_level`, and a start-level entry in every new session that starts at a level
other than `default`; settings files may name `defaultThinkingLevel: default`. An older gobble reads the unknown level `default` as no
level it names and clamps it to the model's first offered level (`catalog.Clamp` at `c62ba0b`), which is `off` for every model that
offers `off`; it reads a start-level entry as the level it names, which it already offers. A settings file naming `default` is outside an
older gobble's enum for the key. Rolling back leaves these entries and settings in place.)*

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

### Phase 1, pass 1 (2026-11-28): the cap built; R18 stopped

On `main` at `c62ba0b` (SDK `v1.35.0`).

* **Re-ground (step 1).** At HEAD: `acpserver/title.go:33` (`titleMaxTokens = 128`), `:190-197` (`info`, the cap, `Levels(info)[0]`),
  `acpserver/outputlimit.go:50` (`outputCap`), `llm/llm.go:179-183` (`Reasoning`, `ReasoningKnown`, `Efforts`), `llm/provider/model.go:427-429`
  (`FieldReasoning`), `llm/catalog/catalog.go:24-42` (`Levels`): no drift that changes a row. `reasoningFor` is at `llm/provider/provider.go:836-847`.
* **Red (step 2).** `go test -count=1 ./acpserver -run 'Title.*_0074'` before the code, on this Mac: `TestTitleCapReasoning_0074/reasons` and
  `…/reasons_c_large` "the title asked for 128, want 640"; `…/c_between` "the title asked for 128, want 384"; `…/cut_at_larger_cap` and
  `…/empty_answer_not_resent` "title requests asking [128], want one at 640"; `TestTitleObservedResent_0074` "title requests asking [128],
  want 640, then the stated 200". `…/not_reasoning` and `…/c_below_128` pin today's behaviour and take their red from P2 and P3.
* **Code (step 3).** `titleReasoningTokens = 512` beside `titleMaxTokens`; `writeTitle` adds it when `info.ReasoningKnown && info.Reasoning`,
  then `min(·, C)` as before; the comment cites 0074-MADR R1 to R4, R17, R19.
* **Green.** `go test -count=1 ./acpserver` on this Mac: `ok` (44.7 s).
* **Plants**, each one production change to `acpserver/title.go` on a scratch copy (`<scratch>/g0074/plant.py`), the package's `Title` tests run:

| Plant | Change | Failed | Line quoted |
| :--- | :--- | :--- | :--- |
| P1 | the allowance dropped | `…/reasons`, `…/reasons_c_large`, `…/c_between`, `…/cut_at_larger_cap`, `…/empty_answer_not_resent`, `TestTitleObservedResent_0074` (each asserts 640, R17's tests) | "the title asked for 128, want 640" |
| P2 | the allowance for every model | `…/not_reasoning`; `TestTitleCapUnchanged_0071`, `TestTitleCapFromLimits_0071/unknown`, `TestTitleFirstPrompt`, `TestTitleObservedResent_0071` | "the title asked for 640, want 128" |
| P2b | the allowance when `!ReasoningKnown` (R19) | `TestTitleCapFromLimits_0071/unknown`, `TestTitleCapUnchanged_0071`, `TestTitleFirstPrompt`, `TestTitleObservedResent_0071`; not `…/not_reasoning` | "the title asked for 640, want 128" |
| P3 | `min(·, C)` skipped for a reasoning model | `…/c_between`, `…/c_below_128` | "the title asked for 640, want 384" |
| P4 | `Thinking` is `Levels(info)[len-1]` | each reasoning case's level assertion; `TestTitleFirstPrompt` | "the title asked level \"high\", want the lowest, \"off\"" |
| P5 | the resend sends the cap asked again | `TestTitleObservedResent_0074`, `TestTitleObservedResent_0071` | "title requests asking [640 640], want 640, then the stated 200" |
| P6 | one retry on `llm.ErrIncomplete` | `…/empty_answer_not_resent` | "title requests asking [640 640], want one at 640" |

* **R13** (`TestTitleUnderPlan`, `TestTitleGateReadsOnlyWhenATitleIsAsked`) and the existing title tests ran green, unchanged.
* **Deviation 4 (2026-11-28): R18 stopped.** MADR R18 decides "`off` goes out as `none` and `minimal` as `minimal` where the model's facts
  list them; elsewhere as today", and its test wants "`off` on a model not listing `none` sends no reasoning, as today"; Phase S step 2 says
  "`reasoningFor` takes the model's efforts". At HEAD `reasoningFor(level string)` is called from `toRequest(req *llm.Request)`
  (`llm/provider/provider.go:710`), and neither `llm.Request` nor the adapter carries the model's efforts: the SDK provider holds the
  session's document but exposes no facts, and models.json is not handed to it (`provider.go:255-264`). No record decides how the efforts
  reach `reasoningFor`, and every route but one adds an exported field. The coordinator's brief reads R18 as `off` mapped to `EffortNone`
  unconditionally (SDK 0098's GB2), which differs from R18's "elsewhere as today" for a model whose facts list efforts without `none`
  (the SDK then sends the lowest listed, with `WarningEffortDegraded`) and for one with no efforts (the SDK sends `none` as asked). Put to
  the coordinator with three options; R18, its docs (the thinking-level guide, the release note) and the three-host gates wait for the answer.
* **Deviation 4, resolved (2026-11-28).** The coordinator: "my brief was wrong, and the record wins. Build **option 1**: R18 as the owner
  decided it, in the same pass 1 (no new pass)." Recorded as MADR Amendment 4, row R22 (implementation of R18 as decided; the coordinator's
  call, no new ruling). Files added to this phase's scope: `llm/llm.go` (`Request.Efforts`), `agent/agent.go` (`Config.Efforts`),
  `compaction/compaction.go` (`Model.Efforts`), `acpserver/agent.go`, `acpserver/outputlimit.go`, `llm/provider/provider.go`,
  `llm/provider/provider_test.go`, `llm/doc.go`, `docs/guides/choosing-a-model.md`.
* **R18 red.** With the carriers in place and `reasoningFor(level, _ []string)` still mapping as before, `go test -count=1 ./llm/provider
  -run TestReasoning` on this Mac failed on its assertions: `off_none_listed` "reasoningFor(\"off\", [\"none\" …]) = <nil>, want \"none\"";
  `minimal_listed` "= &{Effort:low Budget:0}, want \"minimal\""; `wire_off_none` and `wire_minimal` "body, want `"effort":"none"`" and
  "…`minimal`…". The other mapping cases and `wire_off_unlisted` pin today's behaviour and take their red from Q1 and Q2;
  `TestRequestEfforts_0074` is new plumbing and takes its red from Q6 to Q10.
* **R18 code.** `reasoningFor(level, efforts)`: `off` → `EffortNone` where `efforts` lists `none`; `minimal` → `EffortMinimal` where it
  lists `minimal`; else as before. Green: `./llm/provider -run 'TestReasoning|TestHistoryRoundTrip'` and `./acpserver -run
  'TestRequestEfforts_0074|Title'` `ok`. `TestReasoningLevels`' call gains `nil`; its expectations are unchanged (R22).
* **R18 and R22 plants**, same driver, `go test ./llm/provider` (Q1 to Q5) or `./acpserver` (Q6 to Q10) on the scratch copy:

| Plant | Change | Failed | Line quoted |
| :--- | :--- | :--- | :--- |
| Q1 | `off` always `EffortNone` | `off_none_not_listed`, `off_no_efforts`, `wire_off_unlisted`; `TestReasoningLevels` | "reasoningFor(\"off\", [\"minimal\" …]) = &{Effort:none Budget:0}, want \"\"" |
| Q2 | `minimal` always `EffortMinimal` | `minimal_not_listed`; `TestReasoningLevels`, `TestHistoryRoundTrip` | "minimal thinking = &{Effort:minimal Budget:0}, want low effort" |
| Q3 | `off` with `none` listed sends nothing | `off_none_listed`, `wire_off_none` | "= <nil>, want \"none\"" |
| Q4 | `minimal` listed sent as `low` | `minimal_listed`, `wire_minimal` | "= &{Effort:low Budget:0}, want \"minimal\"" |
| Q5 | `toRequest` passes no efforts | `wire_off_none`, `wire_minimal` | "body, want `"effort":"none"`" |
| Q6 | the agent's request drops `Config.Efforts` | `TestRequestEfforts_0074/turn_and_summary` | "request 0 (2 turns first): efforts [], want the model's …" |
| Q7 | the summary's request drops `Model.Efforts` | `…/turn_and_summary` | "request 2 (2 turns first): efforts [], …" |
| Q8 | the title's request drops `info.Efforts` | `…/title` | "title efforts [], want the model's …" |
| Q9 | the turn's `agent.Config` gets no efforts | `…/turn_and_summary` | "request 0 (2 turns first): efforts [], …" |
| Q10 | `compactionModel` gets no efforts | `…/turn_and_summary` | "request 2 (2 turns first): efforts [], …" |

* **The old "nil `Reasoning` for off".** No gobble test asserts it for a model listing `none`: `TestReasoningLevels` passes no efforts and
  still expects nil for `off` and `low` for `minimal`, which R18 keeps. SDK `v1.35.0` was checked through its `openai` provider with a
  document (`wire_*`): `"effort":"none"` sent (0098-MADR EN1), `"effort":"minimal"` sent (EN11), no `reasoning` field for an unlisted
  `off` (EN3). The `summary` field under `none` (EN18) is not asserted here.
* **Gates (2026-11-28, the final tree of pass 1).**

| Gate | Host | Exit |
| :--- | :--- | :--- |
| `make pre-add-check` over the eleven changed Go files (run-heavy) | this Mac | 0 (gofmt, golangci-lint, govulncheck clean) |
| `go test -count=1 ./...` (run-heavy) | this Mac | 0 (38 packages `ok`) |
| `make check-test-isolation` (run-heavy) | this Mac | 0 (0 files written above the temp roots) |
| `make preflight` (run-heavy) | this Mac | 0 |
| `make preflight race` (run-on-host `--need linux --race`; WSL excluded by pick-host) | the Linux machine | 0 |
| `make preflight` (run-on-host `--need windows`) | the Windows laptop | 0 |
| `make probe-conpty` (run-on-host `--need windows`) | the Windows laptop | 0 (`TestConptyProbe`, `TestConptyGobble`, `TestConptyCases` pass) |
| `make check-records`; `make markdownlint`; denyscan `--changed`; `github-disclosure.py redact` (dry run) | this Mac | 0; 0 (0 issues); 0 (0 hits in 20 files); 0 (would edit 0 files) |

* **Docs (2026-11-28).** `docs/architecture.md:130`, `README.md:61`, `acpserver/title.go`'s cap comment, `docs/guides/models-json.md`
  (the title's cap), `docs/guides/choosing-a-model.md:45` (`off` and `minimal`, and the change from before `v0.12.0`: the user-visible
  note, as gobble's releases use GitHub's generated notes), `llm/doc.go`'s level map, `llm.Request.Efforts`' and `reasoningFor`'s
  comments, `docs/README.md`'s 0074 rows. Every row is tested and every plant caught; the PLAN stays `in-progress` until the review and
  the owner's commit.

### Phase 1, pass 2 (2026-11-29): the review's fixes; R25 stopped

The code review of pass 1 returned FIX REQUIRED; the owner ruled two questions (MADR Amendment 5). Base: pass 1's tree.

* **R23 (models.json `reasoning: false`).** `acpserver/outputlimit.go`'s `effortsOf(info)` gives no efforts when `ReasoningKnown &&
  !Reasoning`; the turn, `compactionModel` and the title use it. Red: plant R1 restores pass 1's `info.Efforts`, and
  `TestRequestEfforts_0074/reasoning_false/turn_and_summary` fails: "request 0 (2 turns first): efforts [\"none\" \"low\" \"medium\" \"high\"],
  want []"; `…/reasoning_false/title` fails the same way. `TestModelsJSONReasoningFalseKeepsEfforts_0074` pins the premise: models.json's
  `reasoning: false` over a document listing efforts keeps the efforts in the merged facts.
* **R24 (review, Important 1).** `acpserver/agent.go`: `cfg.Efforts` is set after `waitTurnDiscovery`, and `agent.New(cfg)` follows it.
  Red: plant R2 (the read moved before the wait, pass 1's order) fails `TestRequestEfforts_0074/after_discovery`: "turn efforts [], want the
  discovered [\"none\" \"low\" \"medium\" \"high\"]".
* **R29 (EN18).** `wire_off_none` also asserts no `summary`, `wire_minimal` `"summary":"auto"`. Plant S1, in a scratch copy of the SDK
  the gobble copy is pointed at by a `go.mod` replace (`if effort != llmprovider.EffortNone` → `if true`), fails `wire_off_none`: "body, want
  `"effort":"none"` and not `"summary"`"; control S0, the copy unplanted, passes.
* **Docs.** `llm/llm.go:89` and `docs/guides/choosing-a-model.md` say "lists no efforts"; the guide names `reasoning: false`, EN20's
  routes (Kilo's `reasoning` route, Together) and EN21's Messages case (Claude lists no `none`, so `off` already sends nothing there).
* **Deviation 5 (2026-11-29): R25 stopped.** The `default` level meets three cases the ruling does not decide (MADR R26 to R28, O6 to O8):
  a saved session with no recorded level, how `default` shows, and the title's level once `default` is first. Put to the coordinator as one
  prompt with three options each. R25's build, its docs (README, the settings reference and template, `llm/doc.go`'s level map, the guide's
  default-level note), the full plant re-run and the gates wait for the answer. Nothing of R25 is in the tree.
* **Deviation 5, resolved (2026-11-29).** The owner ruled O6 "Fallback 'default'; new sessions record their start level (Recommended)",
  O7 "As 'default' where levels are chosen (Recommended)" and O8 "The lowest real level after 'default' (Recommended)"; `default` first is
  the coordinator's call, accepted (MADR Amendment 6). Built within pass 2. Files added to this phase's scope: `llm/catalog/catalog.go`,
  `llm/catalog/resolve.go`, `internal/config/keys.go`, `internal/config/settings.yaml`, `internal/config/testdata/settings.schema.json`
  (regenerated by `go run ./internal/config/genschema`), `internal/cli/flags.go`, `internal/cli/completion.go`, `internal/cli/modelscmd.go`,
  `acpserver/config.go`, `acpserver/history.go`, `acpserver/choice.go`, `acpserver/testdata/session.golden` (`ACPTEST_UPDATE=1`; only the
  `thought_level` record changed: current `default`, a `default` option first).
* **Base moved (2026-11-29).** The owner committed and pushed `12240d6` (a docs rewrite) during this pass; the base is now `12240d6`. That
  commit's README does not carry pass 1's `README.md:61` title edit (no "640" at HEAD): the rewrite moved the line to "Titles." and dropped
  the sentence. Re-applied in the working tree at the new "Titles." bullet; no index or staged content touched.
* **R25 to R28 code.** `catalog.Levels` is `default` then `catalog.ModelLevels` (the model's own, Pi's rule); `Clamp` walks `default`, then
  Pi's order; `isLevel` names `default`. `reasoningFor` sends nothing for `default` (it is in no effort map). `defaultThinkingLevel` defaults
  to `default`; `--thinking` and completion take it. A session whose settings name no level starts at `default`; replay's fallback is
  `default`; a new session (not a fork) that starts elsewhere records a `thinking_level_change`. The `/model` range and `gobble models show`
  use `ModelLevels`; the title asks `ModelLevels(info)[0]`.
* **Existing tests changed by R25 to R28** (each reads the old default `off`, or `Levels` where it meant the model's own; MADR R25 to R28 name
  them): `catalog.TestLevels` (asserts `ModelLevels` and `Levels` = `default` + it), `catalog.TestClamp` (`Clamp(nil, …)` is `default`);
  `internal/config` `TestRenderDocument`, `TestRenderOrigin`, `TestDefaultsEqualCode`; `internal/cli` `TestConfigGet`, `TestConfigGetOrigin`,
  `TestConfigUpdateDryRun` (their `defaultThinkingLevel: off` lines), `TestSessionSettingsReachAgent`, `TestNeverOnlineFirstRun_0072/facts`
  (`ModelLevels`); `acpserver` `TestSession` (golden), `TestCatalogThinkingLevels`, `TestModelAndThinkingCommands`, `TestExtensionReads`,
  `TestCommandsSeeTheMarkers`, `TestConfigOptionsPersist`, `TestNilSettingsIsToday`, `TestResumedKeepsHistoryThinking` (plain now resumes at
  the `minimal` it started at, R26), `TestOverrideNew` (the override's starting `low` is recorded once, R26), `TestOverrideClamp` (its stored
  session is at `default`, the level with no entry), the `storedSession` helper (sets a level unless `default`), and
  `TestTitleCapReasoning_0074`'s level assertion (`ModelLevels(info)[0]`, `off`).
* **New tests:** `catalog.TestDefaultLevel_0074`; `acpserver` `TestDefaultLevel_0074`, `TestResumeLevel_0074`, `TestModelPickerLevels_0074`;
  `TestReasoningForListed_0074/default_none_listed`, `…/default_minimal_listed`, `…/wire_default`. They are new behaviour and take their red
  from plants T1 to T6 and U1 to U5.
* **Plants, all re-run on the final tree** (`<scratch>/g0074/plant.py`; P4's anchor now `ModelLevels(info)[0]`): P1 to P6, P2b, Q1 to Q10,
  R1, R2, S1 caught as before (Q6 and Q9 now also by `…/after_discovery`; S0, the control, passes). New:

| Plant | Change | Failed | Line quoted |
| :--- | :--- | :--- | :--- |
| T1 | `default` sent as `none` where listed | `default_none_listed`, `wire_default` | "reasoningFor(\"default\", [\"none\" …]) = &{Effort:none Budget:0}, want \"\"" |
| T2 | `Levels` without `default` | `catalog.TestLevels`, both `TestDefaultLevel_0074`, `TestResumeLevel_0074`, `TestSession`, … | "unknown: Levels = [\"off\" …], want [\"default\" \"off\" …]" |
| T3 | `defaultThinkingLevel` defaults to `off` | `TestDefaultsEqualCode`, `TestRenderDocument`, `TestSchemaCommitted`, `TestTemplateDefaultsMatch`, … | `render_test.go:70: got:` |
| T4 | a session with no settings level starts at `off` | `acpserver.TestDefaultLevel_0074`, `TestNilSettingsIsToday`, `TestSession`, … | "record 7 differs from the golden" |
| T5 | completion without `default` | `TestThinkingLevelsMatchTheSetting` | "enum [\"default\" …], want thinkingLevels [\"off\" …]" |
| T6 | `isLevel` without `default` | `catalog.TestDefaultLevel_0074` | "isLevel(\"default\") = false, want a model suffix to name it" |
| U1 | replay's fallback `off` | `TestResumeLevel_0074` | "resumed at \"off\", want \"default\"" |
| U2 | the starting level not recorded | `TestOverrideNew`, `TestResumeLevel_0074`, `TestResumedKeepsHistoryThinking` | "entries [], want the starting low recorded once" |
| U3 | `/model`'s range from `Levels` | `TestModelPickerLevels_0074` | "/model's Thinking column, want the model's own range from off and no default" |
| U4 | `gobble models show` from `Levels` | `TestModelsInfo` | `modelscmd_test.go:127: exit 0, stdout:` |
| U5 | the title asks `Levels(info)[0]` | `TestTitleCapReasoning_0074` (each case), `TestTitleFirstPrompt` | "the title asked level \"default\", want the lowest real level" |

* **Docs (pass 2).** `README.md` "Thinking." (`default`, where a session starts) and "Titles." (re-applied); `docs/guides/choosing-a-model.md`
  (`default`, the change of default, resume, the title's level, `reasoning: false`, EN20 and EN21); `internal/config/settings.yaml` and the
  key's doc (the `gobble config` reference); `llm/doc.go`'s level map; `llm/llm.go`'s `Efforts` comment; `reasoningFor`'s comment;
  `docs/README.md`'s 0074 rows.
* **Lint (pass 2).** The first pre-add run failed on goconst: the string `default` three times in `internal/config` (the new enum, and the
  origin label in `merge.go:33` and `render.go:69`). Fixed without a suppression: `internal/config/keys.go` names the level `levelDefault` in a
  `thinkingLevels` slice the key uses for its default and enum; plant T3's anchor follows it and is caught by the same six tests.
* **Gates (2026-11-29, the final tree of pass 2, base `12240d6`).**

| Gate | Host | Exit |
| :--- | :--- | :--- |
| `make pre-add-check` over the 34 changed Go files (run-heavy) | this Mac | 0 (gofmt, golangci-lint, govulncheck clean) |
| `go test -count=1 ./...` (run-heavy) | this Mac | 0 (38 packages `ok`) |
| `make check-test-isolation` (run-heavy) | this Mac | 0 (0 files written above the temp roots) |
| `make preflight` (run-heavy) | this Mac | 0 |
| `make preflight race` (run-on-host `--need linux --race`; WSL excluded by pick-host) | the Linux machine | 0 (50 `ok`, no race) |
| `make preflight` (run-on-host `--need windows`) | the Windows laptop | 0 |
| `make probe-conpty` (run-on-host `--need windows`) | the Windows laptop | 0 (`TestConptyProbe`, `TestConptyGobble`, `TestConptyCases` pass) |
| `make check-records`; `make markdownlint`; denyscan `--changed`; `github-disclosure.py redact` (dry run) | this Mac | see the hand-back |

* Every row is tested and every plant caught; the PLAN stays `in-progress` until the review and the owner's commit.
* Pass 2's `make check-records` exited 2 on one broken link in another stream's untracked
  `docs/decisions/0077-MADR-clean-up-test-temp-folders-and-clear-the-follow-ups.md:11`; this PLAN's and its MADR's links were clean.

### Phase 1, pass 3 (2026-11-29): the delta check's fixes

* **Deviation 6 (2026-11-29): a third pass.** The delta check of pass 2 found one Important and three Minor findings. A third build pass of
  one phase is a deviation; the owner approved it, quoted exactly: **"Approve pass 3, delta check after (Recommended)"**.
* **R30 (Important).** `compactionModel` clamps the session's level to the model's (`acpserver/outputlimit.go`), so `/compact` and an
  automatic compaction on the session's model send a level the model offers. Red, before the fix, on this Mac:
  `TestSummaryLevelClamped_0074/compact` "request 0 (2 summaries first): level \"high\", efforts []; want off and none", and `…/auto` the
  same for its summary. Green after. Plant V1 (the clamp removed) is caught by both. The start level a new session records stays unclamped,
  as the session holds it (MADR R30 says why).
* **Minor.** `docs/guides/choosing-a-model.md:46` names `gobble models info`; its line 59 ("A model models.json marks `reasoning: false` is
  sent no reasoning setting at any level") was re-read and is true with R30: turns, summaries and the title all clamp to `off`, which sends
  nothing with no efforts. `acpserver/config.go:59-61` and `acpserver/agent.go:118-119` now name `default` among the levels. "Rollout and
  Rollback" carries a dated note: stored data changes (`default` entries, start-level entries, `defaultThinkingLevel: default`), and what an
  older gobble makes of them.
* **Plants, all re-run on the final tree:** P1 to P6, P2b, Q1 to Q10, R1, R2, S1, T1 to T6, U1 to U5 and V1 caught; S0, the control, passes.
  R1 is now also caught by `TestSummaryLevelClamped_0074`. V1 makes the clamp a no-op (`Clamp(append(Levels(info), think), think)`), as
  dropping the line leaves `catalog` unused and fails the build. The first run of T4, T5, U1, U2, U4 and U5 hit `go build` cache misses
  ("cannot open file …/build-cache/…", and a `TestGobbleACPBinary` build error in T4) while another stream's heavy gate ran on this Mac;
  each re-run caught its row: U1, U2, U5 and V1 directly, and T4, T5 and U4 through run-heavy, with no cache error.
* **Gates (2026-11-29, the final tree of pass 3, base `12240d6`).**

| Gate | Host | Exit |
| :--- | :--- | :--- |
| `go test -count=1 ./...` (run-heavy) | this Mac | 0 (38 packages `ok`) |
| `make check-test-isolation` (run-heavy) | this Mac | 0 (0 files written above the temp roots) |
| `make preflight` (run-heavy) | this Mac | 0 |
| `make preflight race` (run-on-host `--need linux --race`; WSL excluded) | the Linux machine | preflight passed, then ssh exited 255 during `race`; `make race` re-run alone: 0 (39 `ok`, no race) |
| `make preflight` (run-on-host `--need windows`) | the Windows laptop | 0 |
| `make probe-conpty` (run-on-host `--need windows`) | the Windows laptop | first run: ssh broken pipe (255) before it started; re-run: 0 |
| `check_records.py --check-all` on a copy without the untracked `docs/decisions/0077-*` (another stream's drafts) | this Mac | 0 |
| `make markdownlint`; denyscan `--changed`; `github-disclosure.py redact` (dry run) | this Mac | see the hand-back |

### Shipped (2026-11-29)

* The work is commit `04a46c8`, released in gobble `v0.12.0`, which the owner tagged at `c447458`: the tag's CI run 46307831578 is green, `main`'s CI run 46305586819 is green at `c447458`, and the release is published with 7 assets (five binaries, the SPDX SBOM and `SHA256SUMS`).
* Every decided row is tested and every plant caught (pass 3); every gate exited 0 (pass 3's table, `make race` re-run alone after
  an ssh drop). The coordinator staged the tree and the owner committed it as `04a46c8`. The status is `complete`.
* **The delta check of pass 3 (2026-11-29), relayed by the coordinator: READY.** R30 is fixed: `outputlimit.go:42` clamps the level
  through `catalog.Clamp`, which covers `/compact` (`compact.go:74`) and automatic compaction (`autocompact.go:182`). The stored start
  level, left unclamped, is safe, because every reader of a request clamps it. The minor findings are fixed. Plant V1 is caught by
  `TestSummaryLevelClamped_0074/compact` and `/auto` (`level "high", efforts []; want off and none`). One finding that predates this
  pass, the first turn's clamp before discovery, went to the follow-up list.
