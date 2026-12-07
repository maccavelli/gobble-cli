---
status: proposed
date: 2026-12-06
associated-madr: "0085-MADR-adopt-go-llmprovider-sdk-v1-35-2.md"
---
<!-- markdownlint-disable MD013 MD024 MD033 MD036 MD060 -->

# Implement adopting go-llmprovider-sdk v1.35.2 for ChatGPT plan sessions

Associated MADR: [0085-MADR-adopt-go-llmprovider-sdk-v1-35-2.md](0085-MADR-adopt-go-llmprovider-sdk-v1-35-2.md)

*(2026-12-06, first draft. Phase 1 waits for the SDK's `v1.35.2` tag. Phase 2 waited for the owner's rulings on Q1 to Q4, and for 0076
P5e2's builder to leave `acpserver/`. Phase 3 is the owner's live run.)*

*(2026-12-06, amendment 1, after the owner's rulings of 2026-12-06 (MADR amendment 1, "Owner rulings"). Phase 1 gains S40 and S41.
Phase 2's steps are rewritten from the rulings: S12 to S17, S20, S31 to S38 and S42; its gate no longer waits for rulings. Phase 3's
script gains the credential assertion, the title's eligibility and the `not reached` verdict (S25 to S27). "Follow-ups" is added. The
PLAN stays `proposed` until the owner approves it.)*

*0085 record pass 3, 2026-12-06: record failure — three fixes from the delta review; fixes only. (The owner's choice: "Fix the three,
confirm, then accept (Recommended)". MADR amendment 2: S13's kind stays `other`; S31 and S34 carry pointer notes to 0025-MADR and
0071-MADR, and S2 the `acpext` comment, in step 2.6 and step 2.11; S39 gains a plant in step 2.9.)*

*(2026-12-06, approved. The owner: "Accept MADR, approve PLAN (Recommended)", after the delta review confirmed pass 3. The
MADR is `accepted`. This PLAN stays `proposed` until Phase 1 starts, then reads `in-progress`. Phase 1 starts when the
`v1.35.2` tag resolves through the proxy; Phase 2 when 0076 P5e2 is committed.)*

## Goal

* `go.mod` requires go-llmprovider-sdk `v1.35.2`, and the boundary tests pin what it fixes: the issue's two, and S6, S9, S40 and S41.
* gobble's own fallbacks, kept listings, marks, notes and model resolution offer a plan session nothing the plan refuses, and say why, as
  the owner ruled.
* The owner confirms both with a plan sign-in, using one script and at most two commands.

## Scope

### In scope

* Phase 1: `go.mod`, `go.sum`; `llm/provider/sdk1352_test.go` (new); `README.md:495`; `docs/architecture.md:126`, `:220`;
  `docs/README.md`, this pair's two rows.
* Phase 2:
  * `llm/provider/list.go` and a test file of its own, `llm/provider/planlisting_0085_test.go`;
  * `internal/cli/models.go`, `modelscmd.go`, `modelflags.go`, `choice.go`, `limit.go`, and `internal/cli/plansession_0085_test.go`;
  * `acpserver/choice.go`, `acpserver/outputlimit.go`, the turn's success path in `acpserver/agent.go`, and
    `acpserver/plansession_0085_test.go`;
  * `docs/guides/choosing-a-model.md`, `docs/guides/credentials.md`, `docs/architecture.md`;
  * *(pass 3)* `acpext/types.go`, the `OutputLimitNote` comment alone (MADR S2, S34); a dated pointer note each in
    `docs/decisions/0025-MADR-provider-choice-and-auth.md` (S31) and
    `docs/decisions/0071-MADR-send-each-turn-the-models-output-cap-and-own-the-limit-policy.md` (S34).
* Phase 3: `scripts/check_plan_session.py` (new); its row in `docs/guides/developing.md`.

### Out of scope

* `acpext/`, but for the one comment above (MADR S2; Q2 and Q4 were ruled without an `acpext` type change); no `acpext` tag.
* A release or tag (S29). A `CHANGELOG.md` (MADR F13). Old `catalog/<id>.json` files (S33).
* The follow-ups listed below.
* Any live run by an agent. Agents run no sign-in, read no `auth.json` or keychain, and read no raw live output, only the script's
  allowlisted result file.

## Rules for every phase

* **Re-ground first.** Each phase starts by reading every line the MADR's facts cite for that phase, at the phase's HEAD. A line that moved
  with its text unchanged is recorded. A changed text is a stop.
* **Red, then green.** A row that changes behaviour has a test that fails on its assertion before the change: at `v1.35.1` for Phase 1's
  rows, with the pin moved back on a scratch copy, never in the tree, and at Phase 2's base for Phase 2's. A guard takes its red from its
  plant.
* **Plants.** Each plant is one production change, made by go-shared's `scripts/plant.py` at `e4deec5`, run from a clean clone of go-shared
  at that commit, against `--repo` this tree. It runs alone and is caught by its own row's test, and its failing line is quoted in the
  execution record. The plants file is kept in the scratch directory, never in the tree.
* **Heavy runs.** `go test ./...`, `make pre-add-check`, `make check-test-isolation` and `make preflight` run one at a time per host:
  `~/.agents/skills/available-dev-hosts/scripts/run-heavy -- <command>` on this Mac, and
  `~/.agents/skills/available-dev-hosts/scripts/run-on-host --need <os> -- <command>` elsewhere. `-race` runs only on the Linux machine,
  through `run-on-host --need linux --race`, never on WSL, and a fallback to this Mac does not count for Linux. A single-package
  `go test` may stay on this Mac.
* **Output.** Long output goes to a scratch file under `<scratch>/g0085/`, and each exit code is captured before any filter.
* **Docs** change in the same phase as the code they describe. A user doc outside the phase's files that the phase makes false is fixed in
  that phase by a dated deviation.
* **Staging.** The agent stages and commits nothing. The coordinator stages; the owner commits and pushes. No stash, checkout, restore,
  reset or clean in the tree, which another builder shares.
* **Stops.** A stop comes with evidence and three options, the recommended first, none a workaround. A stop is any of: a cited line
  changed; a test the rows do not name needs a change (MADR S3 then applies); a plant not caught; a third pass of one phase.

## Implementation Steps

### Phase 1: the pin and the boundary tests (S1, S3 to S9, S18, S28's first part, S30, S40, S41)

**Entry gate (S30).** Both of these hold, or the phase does not start:

* `git ls-remote --tags https://github.com/maccavelli/go-llmprovider-sdk refs/tags/v1.35.2` prints the tag;
* from an empty scratch directory outside any module, `go list -m -json github.com/maccavelli/go-llmprovider-sdk@v1.35.2` exits 0
  through the default `GOPROXY`, and its `Version` reads `v1.35.2`.

| Step | Rows | Change | Test, and its red | Plant |
| :--- | :--- | :--- | :--- | :--- |
| 1.1 | all | Re-ground F1 to F13 at HEAD. Record the other builder's files in `git status --porcelain`. If `docs/architecture.md` is still among them (0076 P5e2 changed it on 2026-12-06), step 1.9's edit to it waits until that work is committed; nothing else here overlaps | none | none |
| 1.2 | S4, S5 | `llm/provider/sdk1352_test.go`: the issue's stream, the SDK's NE1 fixture copied verbatim as a constant, served by `cannedWire` (`llm/provider/wire_test.go`) through `New` for `openai` | `TestNestedStreamErrorIsQuota_0085`: `errors.Is(err, llm.ErrQuota)`, `ErrorKind` `quota`, not `llm.ErrUnavailable`; `Code`, `Message`, `Retryable` false, `Limit` `plan`. Red at `v1.35.1`: kind `unavailable`, code "" | S4: the `ErrQuotaExhausted` row removed from `sentinels`. S5: the code removed from `planCodes` |
| 1.3 | S6 | the same stream through `New` with `Retry: &llm.Retry{MaxRetries: 3, BaseDelay: time.Millisecond, MaxDelay: time.Millisecond}` and a notice hook | `TestNestedStreamQuotaNotRetried_0085`: one request, no notice. Red at `v1.35.1`: four requests, three notices of kind `unavailable` | none in gobble (MADR S6) |
| 1.4 | S8 | the synthetic plan listing as a constant: 12 entries, 10 with `visibility` `list`, `gpt-6.2-sol` first, each with `display_name` and `context_window`; a `chatgpt_plan` `*auth.OAuthSession` built as `internal/auth`'s tests build one, with an account id, an access token valid through the test and no refresh token (step 1.1 re-grounds the constructor); `cannedClient` (`llm/provider/list_test.go`) serving it at `api.openai.com/v1/models`; `o.ModelData` the empty document | `TestPlanSessionListsLive_0085`: `listWith` gives `Live`, `Source` `live`, `Err` nil, `Usable` the 10 in order, `Models[0]` `gpt-6.2-sol`, no hidden slug; one request with the session's bearer. Red at `v1.35.1`: not live, `Models("openai")` | `listWith` given `NewStaticToken` of the session's token |
| 1.5 | S9 | after step 1.4's listing, `ModelInfoWith` with `o.Logins` holding the plan login | `TestPlanSessionLookupUsesSession_0085`: `Name` is the entry's `display_name`. Red at `v1.35.1`: no name | `lookupSource` returns `NewStaticToken` of the session's token |
| 1.6 | S40, S41 | two more nested-error streams through `New` for `openai` with a key: an `error` event nesting `context_length_exceeded`, and one nesting `insufficient_quota`, each followed by `response.failed` with the same object | `TestNestedContextOverflowIsOverflow_0085`: `llm.ErrContextOverflow`, kind `context_overflow`, one request. `TestNestedInsufficientQuotaIsCredits_0085`: `llm.ErrQuota`, `Limit` `credits`, one request. Red at `v1.35.1`: kind `unavailable` for both | S40: the `ErrContextOverflow` row removed from `sentinels`. S41: `insufficient_quota` removed from `creditsCodes` |
| 1.7 | S1 | `go get github.com/maccavelli/go-llmprovider-sdk@v1.35.2`, then `go mod tidy`; `go -C acpext mod tidy -diff` prints nothing | `go build ./...`; steps 1.2 to 1.6 green: `go test -count=1 -run '_0085$' ./llm/provider/` | none |
| 1.8 | S3, S7, S18 | none, unless a test fails: then MADR S3, by an amendment before the change | `run-heavy -- go test -count=1 ./...`; the existing `TestWireStreamFailureDelay`, `TestWireStatedWindow`, `TestListFallsBack`, `TestListFullCatalog` and `TestListServesLastGood` pass unchanged | per S3 |
| 1.9 | S28 | `README.md:495` and `docs/architecture.md:220` name `v1.35.2`. `docs/architecture.md:126`'s `llm/provider` row gains two clauses, citing this MADR: a nested stream error on the Responses wire is classified as `response.failed` is, so a spent plan is `llm.ErrQuota` with a plan limit, not retried, and a nested overflow is `llm.ErrContextOverflow`; and a plan session lists its own models. `docs/README.md` gains this pair's rows | review | none |
| 1.10 | all | the plants: S4, S5, S8, S9, S40 and S41, each through `plant.py` against this tree | each caught by its own row's test alone | as listed |

Exit: the entry gate held; no blocker; S4 to S6, S8, S9, S40 and S41 red first and green; six plants caught; the gates under
"Verification" exit 0.

### Phase 2: gobble's own fallbacks, kept listings, marks, notes and resolution (S12 to S17, S20, S28's second part, S31 to S38, S42)

**Entry gate.** The owner has accepted the MADR and approved this PLAN. 0076 P5e2's changes to `acpserver/` are committed, so this phase's
edits to `acpserver/choice.go`, `outputlimit.go` and `agent.go` do not overlap them. Every test below is written first and seen red at the
phase's base.

| Step | Rows | Change | Test, and its red at the base | Plant |
| :--- | :--- | :--- | :--- | :--- |
| 2.1 | all | Re-ground F2 to F7 and F14 to F20 at HEAD, after 0076 P5e2 lands | none | none |
| 2.2 | S12, S13 | `llm/provider/list.go`: for a session whose `SessionKindOf` is `chatgpt_plan`, a listing that is not live, or live and empty, returns no `Models`. A live empty listing's `Err` is a new sentinel, `errListedNone`, whose `ErrorKind` stays `other` (MADR S13, pass 3); `errNothingListed` stays for an API key | `TestPlanSessionFailedListingOffersNothing_0085` (`llm/provider/planlisting_0085_test.go`), cases 401 after renewal, 403 `subscription_sharing_user_not_eligible`, 503 with nothing kept, unreadable reply, `listed-none` (no models, kind `other`, `errors.Is(err, errListedNone)`). Red: `Models("openai")`; `errNothingListed` for `listed-none` | `Models(id)` returned for a session again; `listed-none` mapped to `errNothingListed` |
| 2.3 | S12, S14 | `acpserver/choice.go`: a new state, `StateNoListing` ("no listing"), not usable; `StateOf` gives `ErrIncomplete` the reason "(unreadable listing)" and `errListedNone` "(lists no models)". `internal/cli/choice.go` `listingState`: a plan session's failed or empty listing whose state would be `not listed` is `no listing` | `TestPickerPlanSessionFailedListingUnusable_0085` (`internal/cli`): the state, its reason, not usable, no models. `TestStateOfNamesTheReason_0085` (`acpserver`). Red: `not listed`, usable, "(listing failed)" | `StateNoListing` made usable; `StateOf` without the two reasons |
| 2.4 | S14 | `internal/cli/models.go`: `listingFailed` replaced by the three messages of MADR S14, chosen by the listing's state: failed (with "no models offered" for a plan session, else "offering the models gobble knows"), empty, and stale with its listing time. The warning and the Info record carry the same words and the kind; neither carries the error's text | `TestListingWarningNamesTheReason_0085` (`internal/cli`), cases failed, empty, stale. Red: "offering the curated static list" | the old text restored |
| 2.5 | S16 | `internal/cli/models.go:320`, `:325`, `:329` and `internal/cli/choice.go:66`: no `Models(id)` for a plan session; `models()` with no live listing and no chosen model gives no default, and the run says so and names `--model` | `TestPickerPlanSessionWhileListing_0085` (`internal/cli`), with a case for the run's default. Red: `Models("openai")` | `provider.Models` restored at `choice.go:66` |
| 2.6 | S31 | `internal/cli/choice.go` `withKnown`: no `Known` for a plan session. `cmdModels`' comment (`acpserver/choice.go:459-462`) says a plan session shows none. `docs/decisions/0025-MADR-provider-choice-and-auth.md` gains a dated pointer note: D5 is narrowed by 0085-MADR S31 | `TestPickerPlanSessionNoKnownModels_0085` (`internal/cli`); `TestModelPickerUnusableWithoutKnown_0085` (`/model`) and `TestModelsCommandUnusableWithoutKnown_0085` (`/models openai`), in `acpserver/plansession_0085_test.go`, each given the `ProviderChoice` that `internal/cli` builds for a failed plan listing (copied from the first test's output as a fixture). Red: the known OpenAI models listed | `withKnown` fills `Known` for a session again |
| 2.7 | S15 | `internal/cli/modelscmd.go:219`: for `openai` with a plan session, rows from the live listing alone; with none, no rows and one line with the state and reason | `TestModelsListPlanSessionShowsOnlyThePlan_0085` (`internal/cli`). Red: static ids in the rows | `KnownModels` used again for a session |
| 2.8 | S17, S32 | `internal/cli/choice.go`: `catalogPath(id, kind, fp)` gives `catalog/<id>.<kind>.<fp>.json`; `fp` is the first 16 hex characters of SHA-256 over the kind, a NUL and the account id or the key; a session with an empty account gets no path, so nothing is read or written. `readKept`, `writeKept` and `modelListing` pass them, from `knownKey` and the loaded login's `SessionKindOf` and `Account()` | `TestKeptListingByKindAndAccount_0085` (`internal/cli`), cases `kind-switch`, `account-switch`, `no-account`; the test also asserts that no file name holds the account id or the key. Red: shown across | the account dropped from `fp`; the kind dropped from the name; a session with no account keyed by its kind |
| 2.9 | S37, S38 | `internal/cli/modelflags.go` and `modelscmd.go:80`: when `openai`'s credential is a plan session, `ResolveModel` runs first over the kept listing of that kind and account (step 2.8), else the run's live listing (`modelListing(sel).get()`, bounded by the SDK's 10 s), then over the static set; an exact `openai/<id>` that matches nothing is taken with no custom-id warning | `TestPickModelPlanSessionUsesListing_0085`, cases `--model`, `models info` and `api-key` (S39: a key, with a plan listing kept on disk, still resolves to the static id); `TestPickModelPlanSessionExactCustomNoWarning_0085` (`internal/cli`). Red: the static id; the warning; `api-key` is a guard, its red its plant | `offlineModels` used for a session again; the warning kept for a session; S39: an API-key credential resolved against the kept plan listing |
| 2.10 | S20 | `internal/cli/limit.go`: an action line under the limit line, MADR S20's words, by limit; the agent's reply text gets the same line | `TestQuotaActions_0085` (`internal/cli`), cases `openai` plan, `grok` daily, credits; `TestQuotaActionsInReply_0085` (`acpserver`). Red: no action line | the action table emptied |
| 2.11 | S34, S2 | `acpserver/outputlimit.go` `creditNote`: "" when the error's `Limit` is plan, window or daily. Doc-only: `acpext.ErrorData.OutputLimitNote`'s comment (`acpext/types.go:419-422`) says the note is never set for a plan, window or daily limit; it ships with the next `acpext` tag, and this PLAN tags nothing. `docs/decisions/0071-MADR-send-each-turn-the-models-output-cap-and-own-the-limit-policy.md` gains a dated pointer note: D8 (d) (`:255`) and L15 (`:364`) are amended by 0085-MADR S34 | `TestCreditNoteSkippedForPlanLimits_0085` (`acpserver`, the ErrorData's `outputLimitNote`), cases plan, window, daily, credits; `TestLineShowsNoCreditNoteForPlanLimit_0085` (`internal/cli`). Red: the note set and printed | `creditOrRate` ignoring the limit |
| 2.12 | S35, S36, S42 | `acpserver/choice.go`: `mark` gains the time it was set; `choice()` drops a mark with no `resetAt` one hour after it was set, on the agent's clock. `acpserver/agent.go`: a turn that ends without error, and a title that succeeds, clear their provider's mark | `TestQuotaMarkClearedBySuccess_0085`; `TestQuotaMarkWithoutResetLapses_0085` (marked at 59 minutes, offered at 60); `TestNestedQuotaMarksProvider_0085` (S41's stream as a turn's failure gives a `quota exhausted` mark with no reset). Red: still marked; still marked at 60; S42's red is S41's at `v1.35.1` | the clear dropped; the bound removed; `markFailure` ignoring `llm.ErrQuota` |
| 2.13 | S28 | `docs/guides/choosing-a-model.md:176-202`: the `no listing` state; a plan session's picker, `models list` and `--model` use the plan's listing, never the known models; the reasons' words; a quota mark's clearing and its hour. `docs/guides/credentials.md:238-248`: the plan's models are its own; a spent plan limit is a terminal quota with its line and actions, and no output-limit note. `docs/architecture.md`: the `internal/cli` and `acpserver` rows | review | none |
| 2.14 | all | the plants of steps 2.2 to 2.12, through `plant.py` | each caught by its own row's test alone | as listed |

Exit: no blocker; every Phase 2 row red first and green; every plant caught; the gates exit 0; a `code-reviewer` review of Phases 1 and 2
finds no blocker.

### Phase 3: the owner's live check (S25 to S27)

| Step | Rows | Change | Test, and its red | Plant |
| :--- | :--- | :--- | :--- | :--- |
| 3.1 | S25 to S27 | `scripts/check_plan_session.py`, Python 3.12, standard library only, every command an argument list, no shell. `--gobble PATH` names the binary and `--out FILE` the result, by default `tmp/live-0085/plan-session.json`. Each command runs with a timeout. **First** `gobble providers --json`: unless `openai`'s `credential` is "auth.json: sign-in", it writes the verdict `not run` with the credential's words and stops (an `OPENAI_API_KEY` wins, F20). **Listing** (S25): `gobble providers --check --json` and `gobble models list --provider openai`. **Prompt** (S26): one prompt in print mode to the first model listed. **Title eligibility** (S26): `smallModel` from `gobble config get smallModel`, the background consent from `gobble auth status --json` (`consents`), and whether the small model is among the listed ids. **Log**: the `model call` and `model listing failed` records that `<state>/logs/gobble.log` gained during the run, `<state>` being the `state` member of `gobble config path --json`. It writes only: `openai`'s credential words, state and reason; the count and ids of `openai`'s rows; whether a listing record for `openai` appeared; each failed call's kind, status and retries, and whether it was the title's; the prompt's exit code; whether stderr held the "Plan usage limit" line, the action line and a retry notice; the title's eligibility. Then the verdicts: listing `pass` or `fail`; quota `pass`, `fail` or `not reached` (the prompt answered, S27); title `pass`, `fail` or `not eligible`. It prints only the result's path and the verdicts | `--self-test`, written first, against a fake `gobble`: a Python script the self-test writes to a temporary directory, with canned outputs and a canned log. Cases: `plan`, `env-key` (`not run`), `listing-fail`, `quota`, `quota-retried` (`fail`), `unspent` (`not reached`), `title-eligible`, `title-not-eligible`, and a marker string in the fake's stderr that must not appear in the result. Red: the script is new, so its red is its plants | the credential check removed; the listing record ignored; `retries` above 0 accepted; `not reached` reported as `pass`; the title judged when not eligible; one raw stderr line copied into the result |
| 3.2 | S28 | `docs/guides/developing.md` gains the script's row, saying it is the owner's and why | review | none |
| 3.3 | S25 to S27 | The agent builds the binary from the phase's tree: `go build -o bin/gobble ./cmd/gobble` (`bin/` is ignored). It writes the owner's kit to `tmp/live-0085/README.txt`: what the run does, that it spends one small prompt, and the two commands below | none | none |
| 3.4 | S25 to S27 | **The owner's steps, at most two.** Only if `openai` has no plan sign-in: `bin/gobble auth login openai --method chatgpt-plan`, in the owner's browser. Then `python3 scripts/check_plan_session.py --gobble bin/gobble`, in a shell with no `OPENAI_API_KEY`. The owner says "done" | the agent reads the result file's fields and nothing else | none |
| 3.5 | S25 to S27 | the verdicts recorded with their date. `not run` goes back to the owner with its credential words; `not reached` and `not eligible` are recorded as such and do not hold the PLAN | none | none |

Exit: the self-test passes and its six plants are caught; the owner's listing verdict is `pass`; the quota verdict is `pass` or
`not reached`; the title verdict is `pass` or `not eligible`.

## Verification

| Gate | Where | Phases |
| --- | --- | --- |
| `go test -count=1 -run '_0085$'` over `./llm/provider/`, and in Phase 2 `./internal/cli/` and `./acpserver/` | this Mac | 1, 2 |
| `run-heavy -- go test -count=1 ./...` | this Mac | 1, 2 |
| `run-heavy -- make pre-add-check FILES="<changed Go files>"` | this Mac | 1, 2 |
| `run-heavy -- make check-test-isolation` | this Mac | 1, 2 |
| `make preflight` through `run-on-host --need darwin`, `--need linux --race` and `--need windows` | this Mac; the Linux machine, natively; the Windows laptop, no fallback | 1, 2 |
| `make race` through `run-on-host --need linux --race` | the Linux machine, never WSL | 1, 2 |
| `python3 scripts/check_plan_session.py --self-test` | this Mac | 3 |
| go-shared `scripts/plant.py` at `e4deec5`, each phase's plants file | this Mac | 1, 2, 3 |
| `make check-records`; `make markdownlint` | this Mac | every phase |
| the disclosure guard's redact dry run over the changed files | this Mac | every phase |
| `code-reviewer` review | — | after Phase 2, and of Phase 3's script |

`make probe-conpty` is not run: no phase changes terminal input or output handling.

Exit for the PLAN: every MADR row decided, each decided row tested or out of scope as stated, every plant caught, every gate exit 0, and the
owner's verdicts recorded.

## Rollout and Rollback

The coordinator stages each phase once its exit holds; the owner commits and pushes. Phase 1 can ship alone. It ends symptoms 1 and 3 for
a listing that works, and symptom 4. Rollback before a release: revert the phase's commit; the pin goes back with it. After a release: the
next release, as `docs/guides/developing.md` "When a release goes wrong" says.

## Follow-ups

From the coordinator's missing-case review of 2026-12-06. None is a row of this record; each needs a record of its own or an amendment
the owner asks for.

* A minion's `Usable` check ignores the parent's quota marks, so a minion may start on a marked provider.
* A minion's background requests under a plan session, and the plan's background consent.
* USD cost shown for calls on subscription sessions, which a plan does not bill by token.
* `models list` names its rows through `ModelInfoContext`, which reads with no login, so a plan model's listing name is not shown.
* A sign-in made by another process during a run is not seen by that run's listing.
* A resumed session whose saved model is a static id the plan refuses.

## Execution record

None yet.
