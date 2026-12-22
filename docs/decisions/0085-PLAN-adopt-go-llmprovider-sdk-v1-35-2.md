---
status: in-progress
date: 2026-12-22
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

*(2026-12-07, Phase 1 starts. The entry gate held: `git ls-remote --tags` prints `refs/tags/v1.35.2`, and from an empty directory
outside any module `go list -m -json github.com/maccavelli/go-llmprovider-sdk@v1.35.2` exits 0 through the default `GOPROXY` with
`Version` `v1.35.2`. HEAD is `ff555c1`. Status is `in-progress`.)*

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
| 1.2 | S4, S5 | `llm/provider/sdk1352_test.go`: the issue's stream, built in the shape of the SDK's NE1 fixture (the same two events and the same error object; *2026-12-07: built, not copied verbatim*), served by `cannedWire` (`llm/provider/wire_test.go`) through `New` for `openai` | `TestNestedStreamErrorIsQuota_0085`: `errors.Is(err, llm.ErrQuota)`, `ErrorKind` `quota`, not `llm.ErrUnavailable`; `Code`, `Message`, `Retryable` false, `Limit` `plan`. Red at `v1.35.1`: kind `unavailable`, code "" | S4: the `ErrQuotaExhausted` row removed from `sentinels`. S5: the code removed from `planCodes` |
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

### Phase 1, built 2026-12-07 (not committed)

* **Entry gate** held: `git ls-remote --tags` printed `refs/tags/v1.35.2`; from an empty directory outside any module,
  `go list -m -json ...@v1.35.2` exited 0 through the default `GOPROXY`, `Version` `v1.35.2`.
* **Re-ground** (step 1.1), range `ff555c1..e34ef07` (0076 P5e2's commit `e34ef07`, so the 18 staged files were committed and
  `docs/architecture.md` did not hold step 1.9 back): the range touches no `llm/provider` file, no `go.mod`, no `go.sum` and no
  `README.md`, and in `docs/architecture.md` only rows 133 and 144. Every file Phase 1 cites was also unchanged between `c7b3bc3` and
  `ff555c1`. No drift.
* **Steps 1.2 to 1.6** (S4, S5, S6, S8, S9, S40, S41): six tests in `llm/provider/sdk1352_test.go`, each red at `v1.35.1` on its
  assertion (the pin moved back, saved in the scratch directory), green at `v1.35.2`. The streams are built in the shape of the SDK's NE1
  fixture, not copied verbatim (see MADR 2026-12-07 note). S6's red was two requests and one notice of kind `unavailable`, not four and
  three; the MADR carries a dated note.
* **Step 1.7:** `go.mod` and `go.sum` only; `go -C acpext mod tidy -diff` printed nothing, and `acpext/go.mod` does not require the SDK.
* **Step 1.8:** `go test -count=1 ./...` passes with no existing test changed, so MADR S3 did not apply.
* **Step 1.9:** `README.md:495` and `docs/architecture.md:220` name `v1.35.2`; the `llm/provider` row (`docs/architecture.md:126`)
  gains the nested-error clause and says a plan session whose listing succeeds lists its own models, and that the static fallback on a
  failed listing remains until Phase 2 (S12); the `docs/README.md` row of this PLAN reads `in-progress`. No `CHANGELOG.md` (S28, F13).
* **Step 1.10, plants.** go-shared `scripts/plant.py` at `e4deec5`, from a clean clone, `--repo` this tree, through
  `run-heavy`; the plants file is in the scratch directory. **Deviation and ruling.** Run as `packages` plants (`packages`
  `./llm/provider/`, `test` the row's test), five of the six were NOT caught: `plant.py` runs the whole package and fails a plant when any
  failure is not the row's, and an existing test of another row fails on the same change. The owner ruled 2026-12-07: "Ratify command
  plants, full evidence (Recommended)". Those five were re-run as command plants, `go test -count=1 -run '^<row test>$' ./llm/provider/`,
  each with a `want` that is the row test's own assertion text, so a build break or a panic elsewhere cannot count as caught. S5 stays a
  `packages` plant: it was caught as written. Final run: `plants: 6 run, 6 caught, 0 not caught` (`run-heavy` status 0).

| Plant | Form, command | `want` | Other test it broke as a `packages` plant | Row test's failing line (quoted) |
| :--- | :--- | :--- | :--- | :--- |
| S4: the `ErrQuotaExhausted` row removed from `sentinels` | command: `go test -count=1 -run '^TestNestedStreamErrorIsQuota_0085$' ./llm/provider/` | `want llm.ErrQuota, kind quota, not llm.ErrUnavailable` | `TestErrorKindAgreesWithLlmKind` (`errorkind_test.go:97`: a quota sent with HTTP 401: `ErrorKind` "rate_limited", want quota) | `sdk1352_test.go:88: err llm: api status 0: llm: rate limited: llmprovider: quota exhausted: openai stream subscription_sharing_usage_limit_exceeded: ...` |
| S5: the code removed from `planCodes` | `packages` `./llm/provider/`, `test` `TestNestedStreamErrorIsQuota_0085` | `limit "", want "plan"` | none; caught as written | `sdk1352_test.go:95: limit "", want "plan"` |
| S8: `listWith` given a static token of the session's token | command: `go test -count=1 -run '^TestPlanSessionListsLive_0085$' ./llm/provider/` | `want live, source live, no error` | `TestStoredLoginNamedForRefresh/List_named_true` (`login_test.go:465`: List's refresh sent the SDK's User-Agent, want gobble's) | `sdk1352_test.go:183: listing live false source "" err provider: the listing recommended no model, want live, source live, no error` |
| S9: `lookupSource` returns a static token of the session's token | command: `go test -count=1 -run '^TestPlanSessionLookupUsesSession_0085$' ./llm/provider/` | `want the listing's display name` | `TestCompaction_WindowFromLimits_0066/chatgpt_plan` (`discover_test.go:468`: window 1050000, want the plan backend's 272,000) | `sdk1352_test.go:212: name "", want the listing's display name` |
| S40: the `ErrContextOverflow` row removed from `sentinels` | command: `go test -count=1 -run '^TestNestedContextOverflowIsOverflow_0085$' ./llm/provider/` | `want llm.ErrContextOverflow, kind context_overflow, one request` | `TestAgentTurn_KiloWindowFormCompacts_0065` (`cut_test.go:195`: err is `other`, want `llm.ErrContextOverflow`) | `sdk1352_test.go:117: err llm: api status 0: llmprovider: context window exceeded: openai stream context_length_exceeded: ... kind "other" after 1 requests, want llm.ErrContextOverflow, kind context_overflow, one request` |
| S41: `insufficient_quota` removed from `creditsCodes` | command: `go test -count=1 -run '^TestNestedInsufficientQuotaIsCredits_0085$' ./llm/provider/` | `want llm.ErrQuota with limit "credits" after one request` | `TestWireLimits/openai_insufficient_quota` (`limit_test.go:92`: limit "", want "credits") | `sdk1352_test.go:128: err llm: api status 0: llm: quota exhausted: llmprovider: quota exhausted: openai stream insufficient_quota: ... want llm.ErrQuota with limit "credits" after one request` |

The "other test" column is the first failure `plant.py` named for each `packages` run; it reports the first failure that is not the row's, so it
may not be the only one.

* **Gates run, with routing and exit codes** (every one exited 0):

| Gate | Routing | Exit |
| :--- | :--- | :--- |
| `go test -count=1 -run '_0085$' ./llm/provider/`, and `go test -count=1 ./llm/provider/` | this Mac | 0 |
| `go test -count=1 ./...` | `run-heavy`, this Mac (41 packages ok) | 0 |
| `make pre-add-check FILES="llm/provider/sdk1352_test.go"` | `run-heavy`, this Mac | 0 |
| `make check-test-isolation` | `run-heavy`, this Mac | 0 |
| `make preflight` | `run-heavy`, this Mac (darwin) | 0 |
| `make preflight` | `run-on-host --need linux --race`, the Linux machine, natively | 0 |
| `make preflight` | `run-on-host --need windows`, the Windows laptop | 0 |
| `make race` | `run-on-host --need linux --race`, the Linux machine | 0 |
| `python3 scripts/check_records.py --check-all` | this Mac | 0 |
| `npx --yes markdownlint-cli2@0.23.2` | this Mac | 0 |
| disclosure redact preview (coordinator) | the coordinator | "would edit 0 file(s)" |

* **Code review** (the coordinator's): Phase 1's code approved, denyscan 0 hits.

### Phase 2, built 2026-12-08 (not committed)

* **Entry gate** held: 0076 P5e2 is committed (`e34ef07`), so `acpserver/choice.go`, `outputlimit.go`, `agent.go` and `title.go` were free; the
  tree was clean at HEAD `9557a58`. 0076 Q187: this phase's `acpserver/agent.go` change is one line, at the turn's success path
  (`a.clearMark(a.provOf(s))`, the first statement inside `if end, ok := ev.(agent.End); ok`, just before the `max_tokens` cut notice), so it
  sits clear of the places 0076 P6a will edit.
* **Re-ground** (step 2.1) at `9557a58`: F2 (`llm/provider/list.go:141-146`, `ambient.go:166-173`), F3 (`internal/cli/models.go:320`, `:325`,
  `:329` and `:365-370`), F4 (`models.go:279`), F5 (`modelscmd.go:219`), F6 (`internal/cli/choice.go:63-66`, `:113-124`; `acpserver/choice.go:39-45`,
  `:71-95`), F7 (`choice.go:218-255`, `models.go:315-336`), F14 (`acpserver/agent.go:1124`, `choice.go:196-221`, `:288-306`), F15
  (`outputlimit.go:249-272`, `agent.go:1125`, `internal/cli/line.go:400-409`), F16 (`modelflags.go:21-55`, `modelscmd.go:80`), F17 to F20
  (`title.go`, `choice.go:101-108`, `acpserver/choice.go:346-351`, `:471-483`, `credentials.go`): every cited line holds its cited text, at the cited
  line or within a few lines of it in the case of `agent.go`. No drift that changes a decision.
* **Red first.** Every test below was written first, run at the base, and its failing line saved; where a row's test could not be red at the
  base the record says so. Compile failures at the base were the first red (`undefined: errListedNone`, `ListedNone` for
  `planlisting_0085_test.go`; none elsewhere once `StateNoListing` was declared); the assertion reds, quoted from the saved output:
  S12/S13 `planlisting_0085_test.go: listing live false models ["gpt-6-luna" ...] err llm: api status 403 ... want not live, no models and the failure`
  (cases 403, 503, unreadable reply and `listed-none`, the last with `err provider: the listing recommended no model`); the 401 case and the API
  key's listing (S18) are guards that pass at the base. S12/S14 `state "not listed" reason "(HTTP 503)" usable true models ["gpt-6-luna" ...], want no
  listing, "(HTTP 503)", not usable, no models`; S14 `msg="model listing failed; offering the curated static list" ... lack "model listing failed (offline); no
  models offered"`, `StateOf = not listed "(listing failed)", want not listed "(unreadable listing)"`; S16 `openai while listing: state "listing" models [...], want
  listing and none` and `default "gpt-6-luna", want ""`; S15 `a static id gpt-6-luna is listed`; S17/S32 `the plan session was handed the key's kept
  listing ["key-1"]`, `account b was handed account a's kept listing ["a-1"]`, `a session with no account was handed ["n-1"]`; S37 `pickModel =
  {Provider:openai Model:gpt-6.1-sol ...}, want openai/plan-sol-9`; S38 `warnings "Warning: Model \"custom-x\" not found for provider \"openai\". Using
  custom model id.\n", want none`; S20 `message "Internal error", want it to say "Wait for the reset, or use an API key: ..."` and the CLI's
  `stderr ..., want the message, then "Plan usage limit on openai\nWait for the reset ..."`; S34 `outputLimitNote "gobble asked for at most 32,000 output tokens
  ..." want ""` and the CLI's `stderr ... prints the output-limit note`; S35 `/model after a successful turn, want the provider offered again` and the
  title's `condition not met within 5 s`; S36 `/model at 60 minutes, want the provider offered again`.
  **S31 could not be red at the base**: the base's failed plan listing is `not listed`, which is usable, so `withKnown` never reached it. Its red was taken in
  step order, after step 2.3 made the state unusable and before step 2.6 stopped `withKnown`: `openai's known models ["gpt-6-luna" "gpt-5.6-luna" ...]`, want
  none. The two `acpserver` S31 tests (`TestModelPickerUnusableWithoutKnown_0085`, `TestModelsCommandUnusableWithoutKnown_0085`) take a fixture choice
  with no known models and so pass at the base; they are guards, and S31's plant is caught by the `internal/cli` test, not by them. S42's
  `TestNestedQuotaMarksProvider_0085` is a guard too (`markFailure` already marks `llm.ErrQuota`; its red is the old pin, as the row says).
* **Built**, by step: 2.2 `llm/provider/list.go` (`planSession`, `PlanKind`, `ErrListedNone`, `ListedNothing`); 2.3 `acpserver/choice.go` (`StateNoListing`,
  `StateOf`'s two reasons), `internal/cli/choice.go` `listingState(..., plan)`; 2.4 `internal/cli/models.go` `listingWords`, the warning and the Info
  record, stale included; 2.5 the three fallbacks, `choice.go`'s picker, `agent.go`'s default and its warning; 2.6 `withKnown`, `cmdModels`'s comment, 0025-MADR's
  note; 2.7 `modelscmd.go`; 2.8 `catalogPath/readKept/writeKept(id, kind, fp)`, `keptIdentity`, `keptFingerprint`; 2.9 `modelflags.go` `resolveModel`
  and `planListed`, used by `--model` and `models info`; 2.10 `acpserver.QuotaAction`, `internal/cli/limit.go`'s `quotaAction`, `line.go`; 2.11 `creditNote`,
  `acpext/types.go`'s comment, 0071-MADR's note; 2.12 `mark.set`, `mark.lapsed`, `clearMark`, the turn's and the title's clear; 2.13 docs.

* **Plants.** go-shared `scripts/plant.py` at `e4deec5`, from a clean clone, `--repo` this tree, through `run-heavy`, each as a COMMAND plant scoped to the row's own test (owner ruling 2026-12-07). Final run: `plants: 38 run, 38 caught, 0 not caught` (status 0). Four plants first failed as `FAIL ... want ... not in the output` because the planted text broke the build (an unused import or variable), which `want` correctly refuses to count; each was rewritten as a compiling change and the whole file re-run.

| Plant | Form, command | `want` | Row test's failing line (quoted, cut) |
| :--- | :--- | :--- | :--- |
| S12-list-returns-static-for-session (S12) | command: `go test -count=1 -run ^TestPlanSessionFailedListingOffersNothing_0085$ ./llm/provider/` | `want not live, no models and the failure` | `planlisting_0085_test.go:68: listing live false models ["gpt-6-luna" "gpt-5.6-luna" "gpt-4.1-mini" "gpt-5.6-terra" "gpt-6.1-sol" "gpt-6-astra"] err ll` |
| S13-listed-none-as-nothing-listed (S13) | command: `go test -count=1 -run ^TestPlanSessionFailedListingOffersNothing_0085$ ./llm/provider/` | `want ErrListedNone` | `planlisting_0085_test.go:46: err provider: the listing recommended no model, want ErrListedNone` |
| S12-no-listing-made-usable (S12) | command: `go test -count=1 -run ^TestPickerPlanSessionFailedListingUnusable_0085$ ./internal/cli/` | `not usable, no models` | `plansession_0085_test.go:90: openai: state "no listing" reason "(HTTP 503)" usable true models [], want no listing, "(HTTP 503)", not usable, no model` |
| S14-stateof-without-the-two-reasons (S14) | command: `go test -count=1 -run ^TestStateOfNamesTheReason_0085$ ./acpserver/` | `StateOf = not listed` | `plansession_0085_test.go:36: StateOf = not listed "(listing failed)", want not listed "(unreadable listing)"` |
| S14-old-warning-text-restored (S14) | command: `go test -count=1 -run ^TestListingWarningNamesTheReason_0085$ ./internal/cli/` | `no models offered` | `plansession_0085_test.go:141: warnings "time=2026-12-08T15:03:55.213-06:00 level=WARN msg=\"model listing failed; offering the curated static list\" p` |
| S16-static-models-while-listing (S16) | command: `go test -count=1 -run ^TestPickerPlanSessionWhileListing_0085$ ./internal/cli/` | `want listing and none` | `plansession_0085_test.go:178: openai while listing: state "listing" models ["gpt-6-luna" "gpt-5.6-luna" "gpt-4.1-mini" "gpt-5.6-terra" "gpt-6.1-sol" "` |
| S16-run-default-static (S16) | command: `go test -count=1 -run ^TestPickerPlanSessionWhileListing_0085$ ./internal/cli/` | `want ""` | `plansession_0085_test.go:193: default "gpt-6-luna", want ""` |
| S31-known-models-for-session (S31) | command: `go test -count=1 -run ^TestPickerPlanSessionNoKnownModels_0085$ ./internal/cli/` | `want none` | `plansession_0085_test.go:214: openai's known models ["gpt-6-luna" "gpt-5.6-luna" "gpt-4.1-mini" "gpt-5.6-terra" "gpt-6.1-sol" "gpt-6-astra" "gpt-4" "g` |
| S15-known-models-listed-for-session (S15) | command: `go test -count=1 -run ^TestModelsListPlanSessionShowsOnlyThePlan_0085$ ./internal/cli/` | `a static id` | `plansession_0085_test.go:243: a static id gpt-6-luna is listed:` |
| S17-account-dropped-from-fingerprint (S17) | command: `go test -count=1 -run ^TestKeptListingByKindAndAccount_0085$ ./internal/cli/` | `was handed account a's kept listing` | `plansession_0085_test.go:325: account b was handed account a's kept listing ["a-1"]` |
| S17-kind-dropped-from-name-and-fingerprint (S17) | command: `go test -count=1 -run ^TestKeptListingByKindAndAccount_0085$ ./internal/cli/` | `was handed the key's kept listing` | `plansession_0085_test.go:308: the plan session was handed the key's kept listing ["key-1"]` |
| S32-no-account-keyed-by-kind (S32) | command: `go test -count=1 -run ^TestKeptListingByKindAndAccount_0085$ ./internal/cli/` | `a session with no account` | `plansession_0085_test.go:342: a session with no account was handed ["n-1"]` |
| S37-offline-models-for-session (S37) | command: `go test -count=1 -run ^TestPickModelPlanSessionUsesListing_0085$ ./internal/cli/` | `want openai/plan-sol-9` | `plansession_0085_test.go:368: pickModel = {Provider:openai Model:gpt-6.1-sol Thinking:}, <nil>, want openai/plan-sol-9` |
| S38-custom-warning-kept (S38) | command: `go test -count=1 -run ^TestPickModelPlanSessionExactCustomNoWarning_0085$ ./internal/cli/` | `want none` | `plansession_0085_test.go:428: warnings "Warning: Model \"custom-x\" not found for provider \"openai\". Using custom model id.\n", want none` |
| S39-api-key-resolved-against-plan-listing (S39) | command: `go test -count=1 -run ^TestPickModelPlanSessionUsesListing_0085$ ./internal/cli/` | `want a static id with an API key` | `plansession_0085_test.go:403: pickModel = {Provider:openai Model:plan-sol-9 Thinking:}, <nil>, want a static id with an API key` |
| S20-cli-action-line-dropped (S20) | command: `go test -count=1 -run ^TestQuotaActions_0085$ ./internal/cli/` | `want the message, then` | `plansession_0085_test.go:501: stderr "No provider has a credential yet. Sign in to one now? [Y/n]: Warning: no model credential: set one of GEMINI_API` |
| S20-reply-action-dropped (S20) | command: `go test -count=1 -run ^TestQuotaActionsInReply_0085$ ./acpserver/` | `want it to say` | `plansession_0085_test.go:113: message "Internal error", want it to say "Wait for the reset, or use an API key: gobble auth login openai --method api-k` |
| S34-note-for-plan-limit-acpserver (S34) | command: `go test -count=1 -run ^TestCreditNoteSkippedForPlanLimits_0085$ ./acpserver/` | `outputLimitNote` | `plansession_0085_test.go:144: outputLimitNote "gobble asked for at most 32,000 output tokens (stated); some services hold credit or rate against that ` |
| S34-note-for-plan-limit-cli (S34) | command: `go test -count=1 -run ^TestLineShowsNoCreditNoteForPlanLimit_0085$ ./internal/cli/` | `prints the output-limit note` | `plansession_0085_test.go:589: stderr "0s * -------------------- 0% 2.2k/1.1M * $0.0000\nI'm sorry to report that the turn did not go to plan.\nError: ` |
| S35-turn-clear-dropped (S35) | command: `go test -count=1 -run ^TestQuotaMarkClearedBySuccess_0085$ ./acpserver/` | `want the provider offered again` | `plansession_0085_test.go:234: /model after a successful turn, want the provider offered again:` |
| S35-title-clear-dropped (S35) | command: `go test -count=1 -run ^TestQuotaMarkClearedBySuccess_0085$ ./acpserver/` | `condition not met` | `plansession_0085_test.go:256: condition not met within 5 s` |
| S36-lifetime-bound-removed (S36) | command: `go test -count=1 -run ^TestQuotaMarkWithoutResetLapses_0085$ ./acpserver/` | `want the provider offered again` | `plansession_0085_test.go:279: /model at 60 minutes, want the provider offered again:` |
| S36-lapse-applies-to-every-mark (S36) | command: `go test -count=1 -run ^TestAuthMarkNotLapsedByTime_0085$ ./acpserver/` | `want the refused key's mark kept` | `plansession_0085_test.go:183: /model three hours on, want the refused key's mark kept:` |
| S34-note-dropped-for-every-limit (S34) | command: `go test -count=1 -run ^TestCreditNoteKeptForOtherLimits_0085$ ./acpserver/` | `want the note` | `plansession_0085_test.go:164: creditNote = none, want the note` |
| S16-default-model-setting-read-for-plan (S16) | command: `go test -count=1 -run ^TestPickerPlanSessionIgnoresDefaultModelSetting_0085$ ./internal/cli/` | `want no default and no model` | `plansession_0085_test.go:516: model choice {Provider:openai Models:[gpt-6-luna] Default:gpt-6-luna Providers:[{ID:gemini Label:Gemini (Google) State:n` |
| S37-models-json-left-out (S37) | command: `go test -count=1 -run ^TestPickModelPlanSessionKeepsModelsJSON_0085$ ./internal/cli/` | `want models.json's custom-1` | `plansession_0085_test.go:529: pickModel = {Provider:openai Model:custom Thinking:}, <nil>, want models.json's custom-1` |
| S15-line-not-printed-after-rows (S15) | command: `go test -count=1 -run ^TestModelsListPlanSessionLineAfterRows_0085$ ./internal/cli/` | `want claude's rows, then the openai line` | `plansession_0085_test.go:548: stdout "provider  model                       context  max-out  thinking  images\nclaude    claude-fable-5              ` |
| S32-session-kind-fallback-dropped (S32) | command: `go test -count=1 -run ^TestKeptHelpers_0085$ ./internal/cli/` | `want session, no fingerprint` | `plansession_0085_test.go:559: keptIdentity with no login = "" "" false, want session, no fingerprint, not a plan` |
| S17-kind-word-keeps-odd-characters (S17) | command: `go test -count=1 -run ^TestKeptHelpers_0085$ ./internal/cli/` | `want grok____x` | `plansession_0085_test.go:562: keptKindWord = "grok/../x", want grok____x` |
| S37-first-non-empty-takes-empty (S37) | command: `go test -count=1 -run ^TestKeptHelpers_0085$ ./internal/cli/` | `want none` | `plansession_0085_test.go:568: firstNonEmpty of empty lists = [], want none` |
| S12-plan-session-never-recognised (S12) | command: `go test -count=1 -run ^TestPlanSessionFailedListingOffersNothing_0085$ ./llm/provider/` | `want not live, no models and the failure` | `planlisting_0085_test.go:68: listing live false models ["gpt-6-luna" "gpt-5.6-luna" "gpt-4.1-mini" "gpt-5.6-terra" "gpt-6.1-sol" "gpt-6-astra"] err ll` |
| S18-key-empty-listing-not-recognised (S18) | command: `go test -count=1 -run ^TestKeyListingKeepsStaticFallback_0085$ ./llm/provider/` | `want the static models and the key's own empty-listing error` | `planlisting_0085_test.go:85: listing {Models:[gpt-6-luna gpt-5.6-luna gpt-4.1-mini gpt-5.6-terra gpt-6.1-sol gpt-6-astra] Live:false Err:provider: the` |
| S12-plan-kind-never-plan (S12) | command: `go test -count=1 -run ^TestPickerPlanSessionFailedListingUnusable_0085$ ./internal/cli/` | `not usable, no models` | `plansession_0085_test.go:90: openai: state "not listed" reason "(HTTP 503)" usable true models ["gpt-6-luna" "gpt-5.6-luna" "gpt-4.1-mini" "gpt-5.6-te` |
| S16-no-model-warning-repeats (S16) | command: `go test -count=1 -run ^TestPickerPlanSessionWhileListing_0085$ ./internal/cli/` | `say` | `plansession_0085_test.go:199: warnings "time=2026-12-08T15:07:44.901-06:00 level=WARN msg=\"model listing failed (offline); no models offered\" provid` |
| S38-warning-dropped-for-other-providers (S38) | command: `go test -count=1 -run ^TestPickModelPlanSessionKeepsOtherCustomWarning_0085$ ./internal/cli/` | `want Pi's custom-id warning` | `plansession_0085_test.go:444: warnings "", want Pi's custom-id warning` |
| S12-providers-check-reads-session-as-key (S12) | command: `go test -count=1 -run ^TestProvidersCheckPlanSessionNoListing_0085$ ./internal/cli/` | `want openai's state no listing` | `plansession_0085_test.go:457: stdout "provider      name                credential                                                              sign-i` |
| S12-start-reads-session-as-key (S12) | command: `go test -count=1 -run ^TestProvidersCheckPlanSessionNoListing_0085$ ./internal/cli/` | `want no listing (offline)` | `plansession_0085_test.go:465: unusable = "", want no listing (offline)` |
| S42-markfailure-ignores-quota (S42) | command: `go test -count=1 -run ^TestNestedQuotaMarksProvider_0085$ ./acpserver/` | `want quota exhausted with no reset` | `plansession_0085_test.go:298: /model after the nested quota error, want quota exhausted with no reset:` |

* **Branch audit** (new branches, by plant or test): every new branch of `list.go`, `acpserver/choice.go`, `outputlimit.go`, `prompt.go`, `title.go`,
  `agent.go`, `internal/cli/{choice,models,modelflags,modelscmd,agent,limit,line,providerscmd,start}.go` has a test or plant above, but these. Simplified
  after the audit: the turn's clear is unconditional (the PLAN says "ends without error"; a condition on `StopCancelled` had no test), `prompt.go`'s message needs
  no `ErrQuota` test (`Limit` plan, window, daily or credits is a quota's), `modelChoice` sets `def = e.pick.Model` with no provider test (`pick.Model` is set only
  with `pick.Provider`, which `ChooseWith` returns as given, `llm/provider/ambient.go:40-47`), `planSession` has no nil guard (`List` hands a session only when
  `login != nil`, `list.go`), and `planListed` has no credential guard (`chooseWith` fails for a provider with none, `ambient.go:43-44`). Left, with evidence:
  (a) `keptIdentity`'s `store != nil` guard is unreachable when `login` is true: `credentials.go:64-70` reads `auth.json` only when `authPath() != ""`, and
  `logins()` is nil only then (`credentials.go:180-184`); (b) `listWith`'s plan branch with a non-live listing and no error (`errNothingListed`) is the
  base's own defensive default and no fixture of the SDK's yields it, so it has no test; (c) `fallback()`'s plan arm at the `errListingsEnded` site is the same
  closure the error site's test runs, and its `errNoListingKey` site is unreachable for a plan (`login` is true there, so `key == "" && !login` is false,
  `models.go` modelListing). Count: 38 plants, 3 left-with-evidence branches, 0 untested without a reason.
* **Deviations, for the owner's ratification** (none was a stop: each follows from a row's own words, but each changes a test or reads a row):
  1. Three existing tests changed under MADR S3, each asserting what the row replaces: `TestModelChoiceFallsBack` (the old warning text, S14),
     `TestLineSessionOutputLimitNote_0071/with_note` (the action line under the limit line, S20), `TestQuotaMarkLapses/credits` (a quota with no reset keeps
     its mark for the process's life, S36). Needs a MADR amendment naming them.
  2. S20's "the agent's reply text gets the same line": `ErrorData.Error` is pinned byte for byte by `TestErrorData`, `TestPromptQuotaData`,
     `TestCreditRefusalLine_0071` and the `acpext` frames, and `acpext` is unchanged, so the reply's text is the JSON-RPC error's `message`
     ("Internal error: <action>"); the CLI prints the action from the data under the limit line. A different reading (an agent message) would print it twice in the CLI.
  3. `errListedNone` is exported as `provider.ErrListedNone` (with `ListedNothing`, `PlanKind`): `acpserver.StateOf` words it and cannot reach an unexported name.
  4. S31's red and the two `acpserver` S31 tests: see "Red first".
  5. S37/S38: with a plan session and no listing, `openai`'s set holds one placeholder model (`planTombstone`) so the resolver still knows the provider and takes
     `openai/<id>` as given; the resolver's `custom` is unexported in `llm/catalog`, which this PLAN does not list.
* **Files not in the PLAN's list but touched:** `internal/cli/providerscmd.go` and `start.go` (one argument each: `listingState`'s new parameter),
  `acpserver/title.go` (S35's title clear, named by the row), `acpserver/prompt.go` (S20's message) and `acpserver/choice_test.go`, `internal/cli/choice_test.go`,
  `models_test.go`, `limit_test.go` (existing tests, deviation 1 and the new `readKept`/`writeKept`/`catalogFile` signatures).
* **Docs** (step 2.13): `docs/guides/choosing-a-model.md` (the `no listing` state, the plan's picker, `models list` and `--model`, the mark's hour and its clearing),
  `docs/guides/credentials.md` (the plan's own models, the spent limit's line and actions, no note), `docs/architecture.md` (the `llm/provider`, `acpserver` and
  `internal/cli` rows), pointer notes in 0025-MADR and 0071-MADR, `acpext/types.go`'s comment. No `CHANGELOG.md` (S28, F13). `docs/README.md` needs no new row.
* **Gates run, with routing and exit codes** (every one exited 0):

| Gate | Routing | Exit |
| :--- | :--- | :--- |
| `go test -count=1 -run '_0085$'` over `./llm/provider/`, `./internal/cli/`, `./acpserver/` | this Mac | 0 |
| `go test -count=1 ./...` | `run-heavy`, this Mac | 0 |
| `make pre-add-check FILES="<the 23 changed Go files>"` | `run-heavy`, this Mac | 0 |
| `make check-test-isolation` | `run-heavy`, this Mac | 0 |
| `make preflight` | `run-heavy`, this Mac (darwin) | 0 |
| `make preflight` | `run-on-host --need linux --race`, the Linux machine, natively | 0 |
| `make preflight` | `run-on-host --need windows`, the Windows laptop | 0 |
| `make race` | `run-on-host --need linux --race`, the Linux machine | 0 |
| `make check-records`; `make markdownlint` | this Mac | 0; 0 |
| denyscan `--root . --changed` | this Mac | 0 (0 hits) |
| go-shared `plant.py` at `e4deec5`, 38 command plants | `run-heavy`, this Mac | 0 (38 caught) |

* Not committed; the code review is the coordinator's next step.

### Phase 2, pass 2, 2026-12-08 (code review: fix required; not committed)

* **Owner rulings** (quoted; MADR amendment 3 records them): A, "Key advice only for a sign-in (Recommended)"; B, "Ratify by amendment (Recommended)".
  A: `acpserver.QuotaAction(id, limit, session)` offers "use an API key" only for a signed-in session, read from `ProviderChoice.Source` (`acpserver.SessionSource`)
  in the agent and from `credentialWords` in the CLI; plan, window, daily, weekly and monthly limits get no credit-or-rate note. B: the amendment names
  `TestModelChoiceFallsBack` (S14), `TestLineSessionOutputLimitNote_0071/with_note` (S20), `TestQuotaMarkLapses/credits` (S36) and, from A,
  `TestPromptQuotaData`'s weekly case. Tests: `TestQuotaActions_0085` (session and key, grok, weekly, monthly, credits), `TestQuotaActionsInReply_0085`,
  `TestCreditNoteSkippedForPlanLimits_0085` (weekly, monthly) and `TestLineShowsNoCreditNoteForPlanLimit_0085` (a key: no advice).
* **Fixes** (each a test and a plant): (1) `openai/` and `openai/:high` resolved to the placeholder; `resolveModel` now refuses a result whose id is the
  placeholder with Pi's "Model ... not found" error (S38 takes an id as given, and "" is none), `TestPickModelPlanSessionEmptyPattern_0085`. (2) A cancelled
  turn clears no mark (`markAnswered`), `TestQuotaMarkKeptByCancelledOrOlderCall_0085/cancelled turn`. (3) `planListed` runs only when `--provider` or the `x/` prefix
  names openai or none is named (`namedProvider`), `TestPickModelOtherProviderMakesNoListing_0085`. (4) `clearMark(provider, started)` clears only when the call began
  at or after `mark.set`, for the turn (`turnStart`) and the title (`started`), `.../older call`. (5) The stale listing's warning has no `<reason>` since a stale
  Listing carries no error: shipped as "model listing failed; showing the models listed at HH:MM" (`listingWords`, `internal/cli/models.go`), S14's words without
  the reason; recorded as a deviation, amendment 3. (6) 0049-PLAN carries a dated note reversing "a mark with no `resetAt` stays as before" for a quota (S36).
  (7) Files not in the PLAN's list, named: `internal/cli/agent.go` (S16: the plan's default and its warning), `internal/cli/line.go` (S20: the action line),
  `acpserver/errordata_test.go` (ruling A). S13's `errListedNone` is built as `provider.ErrListedNone` (dated note: amendment 3). (8) `choosing-a-model.md` now
  says a success that began after the mark clears that provider's mark, whatever it records, and a cancelled turn clears nothing; `credentials.md` and
  `architecture.md` follow ruling A.
* **Plants** (go-shared `plant.py` at `e4deec5`, `run-heavy`, all command plants): `plants: 48 run, 48 caught, 0 not caught (the first run caught 45 of its 49, one plant was dropped as equivalent, and the three others were rewritten and re-run alone)`. Those new or whose anchor moved this pass:

| Plant | Form, command | `want` | Row test's failing line (quoted, cut) |
| :--- | :--- | :--- | :--- |
| S37-offline-models-for-session (S37) | command: `go test -count=1 -run ^TestPickModelPlanSessionUsesListing_0085$ ./internal/cli/` | `want openai/plan-sol-9` | `plansession_0085_test.go:368: pickModel = {Provider:openai Model:gpt-6.1-sol Thinking:}, <nil>, want openai/plan-sol-9` |
| S20-cli-action-line-dropped (S20) | command: `go test -count=1 -run ^TestQuotaActions_0085$ ./internal/cli/` | `want the message, then` | `plansession_0085_test.go:566: stderr "0s\nError: the provider's own message\nPlan usage limit on openai\n", want the message, then "Plan usa` |
| S20-cli-key-advice-to-keys (S20) | command: `go test -count=1 -run ^TestQuotaActions_0085$ ./internal/cli/` | `gives key advice` | `plansession_0085_test.go:569: stderr "0s\nError: the provider's own message\nPlan usage limit on openai\nWait for the reset, or use an API k` |
| S20-reply-key-advice-to-keys (S20) | command: `go test -count=1 -run ^TestQuotaActionsInReply_0085$ ./acpserver/` | `want it to say` | `plansession_0085_test.go:140: message "Internal error: Wait for the reset, or use an API key: gobble auth login openai --method api-key", wa` |
| S20-reply-source-not-read (S20) | command: `go test -count=1 -run ^TestQuotaActionsInReply_0085$ ./acpserver/` | `want it to say` | `plansession_0085_test.go:140: message "Internal error: Wait for the reset, or use an API key: gobble auth login openai --method api-key", wa` |
| S20-reply-session-not-passed (S20) | command: `go test -count=1 -run ^TestQuotaActionsInReply_0085$ ./acpserver/` | `want it to say` | `plansession_0085_test.go:140: message "Internal error", want it to say "Wait for the reset, or use an API key: gobble auth login openai --me` |
| S20-weekly-monthly-no-action (S20) | command: `go test -count=1 -run ^TestQuotaActionsInReply_0085$ ./acpserver/` | `want it to say` | `plansession_0085_test.go:140: message "Internal error", want it to say "Wait for the reset, or use an API key: gobble auth login openai --me` |
| S34-weekly-monthly-keep-note (S34) | command: `go test -count=1 -run ^TestCreditNoteSkippedForPlanLimits_0085$ ./acpserver/` | `outputLimitNote` | `plansession_0085_test.go:171: outputLimitNote "gobble asked for at most 32,000 output tokens (stated); some services hold credit or rate aga` |
| S38-empty-pattern-resolves (S38) | command: `go test -count=1 -run ^TestPickModelPlanSessionEmptyPattern_0085$ ./internal/cli/` | `want a not-found error` | `plansession_0085_test.go:459: pickModel("openai/") = {Provider:openai Model:  Thinking:}, <nil>, want a not-found error and no model` |
| S37-listing-asked-for-any-provider (S37) | command: `go test -count=1 -run ^TestPickModelOtherProviderMakesNoListing_0085$ ./internal/cli/` | `listings for` | `plansession_0085_test.go:487: 1 listings for {Provider: Model:claude/x Thinking:}, want 0` |
| S37-provider-flag-not-read (S37) | command: `go test -count=1 -run ^TestPickModelOtherProviderMakesNoListing_0085$ ./internal/cli/` | `listings for` | `plansession_0085_test.go:487: 1 listings for {Provider:claude Model:x Thinking:}, want 0` |
| S35-cancelled-turn-clears (S35) | command: `go test -count=1 -run ^TestQuotaMarkKeptByCancelledOrOlderCall_0085$ ./acpserver/` | `want the mark kept` | `plansession_0085_test.go:271: /model after a cancelled turn, want the mark kept:` |
| S35-older-call-clears (S35) | command: `go test -count=1 -run ^TestQuotaMarkKeptByCancelledOrOlderCall_0085$ ./acpserver/` | `want the mark kept by a call` | `plansession_0085_test.go:282: marks map[], want the mark kept by a call that began before it` |
| S35-turn-clear-dropped (S35) | command: `go test -count=1 -run ^TestQuotaMarkClearedBySuccess_0085$ ./acpserver/` | `want the provider offered again` | `plansession_0085_test.go:314: /model after a successful turn, want the provider offered again:` |
| S35-title-clear-dropped (S35) | command: `go test -count=1 -run ^TestQuotaMarkClearedBySuccess_0085$ ./acpserver/` | `condition not met` | `plansession_0085_test.go:336: condition not met within 5 s` |
| S34-note-dropped-for-every-limit (S34) | command: `go test -count=1 -run ^TestCreditNoteKeptForOtherLimits_0085$ ./acpserver/` | `want the note` | `plansession_0085_test.go:190: creditNote = none, want the note` |

* **Branch audit, pass 2:** new branches are `QuotaAction`'s session test (plants `S20-reply-key-advice-to-keys`, `S20-cli-key-advice-to-keys`), `signedIn`'s source test
  and its default (`S20-reply-source-not-read`; the not-found default `return false` has no test: `provOf(s)` is always among `models().providerList()`'s providers, which
  falls back to `Provider` alone, `acpserver/choice.go` `providerList`), `waitsForReset`'s weekly and monthly arms (`S34-weekly-monthly-keep-note`),
  `namedProvider`'s two branches (`S37-listing-asked-for-any-provider`, `S37-provider-flag-not-read`; the id-prefix branch with an unknown prefix returns "" as an
  unnamed provider, the same as before), the placeholder refusal, `markAnswered`'s cancel arm and `clearMark`'s ordering test.
* ~~**One branch removed as equivalent:** `resolveModel`'s `res.Model.Provider == planProvider` conjunct.~~ *(Struck 2026-12-08, pass 3: the claim was wrong. `namedProvider` used `catalog.ProviderID`, which knows only Pi's aliases and the built-ins, so a models.json chat server (`--model local/foo`, `--provider local`) read as unnamed, `plan` became true, a custom `local/foo` lost Pi's warning and waited on openai's listing. The conjunct is restored, and `namedProvider` is now a method that also reads models.json's chat servers. The three plants that first failed on a compile error of their own were rewritten and re-run alone.)*
* **Gates, pass 2** (every one exited 0; the preflights ran on the final tree, which differs from the `go test ./...`, `make race` and check-test-isolation runs only by two comments on
  one line, `//lint:ignore ST1005` and its reason, that the first preflights on Linux, Windows and darwin refused; the first fix was refused too, since the reason must cite a record):

| Gate | Routing | Exit |
| :--- | :--- | :--- |
| `go test -count=1 -run '_0085$'` over `./llm/provider/`, `./internal/cli/`, `./acpserver/` | this Mac | 0 |
| `go test -count=1 ./...` | `run-heavy`, this Mac | 0 |
| `make pre-add-check FILES="<the changed Go files>"` | `run-heavy`, this Mac | 0 |
| `make check-test-isolation` | `run-heavy`, this Mac | 0 |
| `make preflight` | `run-heavy` (darwin); `run-on-host --need linux --race`; `run-on-host --need windows` | 0; 0; 0 |
| `make race` | `run-on-host --need linux --race` | 0 |
| `make check-records`; `make markdownlint`; denyscan `--root . --changed` | this Mac | 0; 0; 0 |
| go-shared `plant.py` at `e4deec5`, 48 command plants | `run-heavy` | 48 caught |

* Not committed; the next step is the coordinator's re-review.

### Phase 2, pass 3, 2026-12-08 (a deviation: the third build pass; owner ruled "Restore + test; fix compact too (Recommended)")

* **Blocker 1.** `res.Model.Provider == planProvider` is back in `resolveModel`, and `(*runEnv).namedProvider` also names a models.json chat server
  (`catalog.ModelsJSON.ChatServers`, matched without case), so `--model local/foo` and `--provider local` ask nothing of openai's listing and keep Pi's warning.
  Test `TestPickModelPlanSessionChatServerNamed_0085` (both forms): the warning stays and openai is listed 0 times. Plants: `S37-chat-server-not-named`
  (caught on the listing count), `S37-provider-flag-not-read`, and `S38-conjunct-and-chat-server-lookup-dropped`, the conjunct removal made with the lookup it
  backs up. The conjunct alone is redundant once the lookup holds (a custom id under `plan` is then always openai's), and its removal alone is not caught; stated
  here, not claimed otherwise.
* **Blocker 2.** `promptError` passed `session=false`. A method `(*Agent).promptErr(id, err)` passes `signedIn(id)` and replaces it at its four callers
  (`agent.go` session start, `compact.go` twice, `extensions.go`'s `_gobble/compact`); `promptError` stays for the unit tests. Test
  `TestQuotaActionsInCompactReply_0085` (session: advice; key: none; the harness gained `harnessConfig.source`). Plant `S20-promptErr-session-not-passed`.
* **Branch audit, pass 3:** `namedProvider`'s chat-server loop (plant), its no-slash `return ""` (every `--model` without a provider, covered by the unnamed case),
  `promptErr` (plant). Nothing left untested.

* **Gates, pass 3** (all exit 0): 51 command plants, 51 caught (the first run caught 49; two plants broke their own build and were rewritten and re-run alone); `go test -count=1 ./...` (`run-heavy`); `make pre-add-check` on the eight changed Go files; `make check-test-isolation`; `make preflight` on darwin (`run-heavy`), Linux (`run-on-host --need linux --race`) and Windows (`run-on-host --need windows`); `make race` (Linux); `make check-records`; `make markdownlint`; denyscan. Not committed.

* **Review and commit, 2026-12-08.** The coordinator's code review of pass 1 found three Important bugs, one row needing a
  ruling and two deviations needing rulings; pass 2 closed them under the owner's rulings in amendment 3. The delta review
  of pass 2 found one blocker (the removed conjunct), closed by pass 3, which a delta confirmation approved with no new
  defect. Before committing, the coordinator ran the new tests 50 times under CI-like scheduling on the Linux host:
  `env GOMAXPROCS=2 go test -race -count=50 -run _0085 ./acpserver/ ./internal/cli/ ./llm/provider/` through
  `run-on-host --need linux --race`, exit 0 (acpserver 93 s, internal/cli 176 s, llm/provider 3 s). Model tiers: the
  build on a mainstream model at medium effort, the reviews on the review agent.

## Amendment, 2026-12-22 (approved 2026-12-22): Phase 3 as specified (MADR S43 to S78)

*(2026-12-22, approved. The owner ruled Q8, "Script Windows too" (MADR S70 to S78), and approved: "Approve; build after folding
in (Recommended)". The MADR's amendment is accepted and **Phase 3 is approved**; this PLAN stays `in-progress`. The build starts
as a separate stream after 0089 P3 commits; until then Phase 3 is not run. The steps below carry the Windows additions, each
marked "Q8". The Windows laptop's self-test and plants are a phase gate by exception (MADR S78); the owner's Windows sign-in bug
is not this phase's subject and gets its own record after the owner's logs arrive.)*

*(Proposed amendment, 2026-12-22, ~~not yet approved~~ since approved. It implements the MADR's proposed amendment of the same date. Once the owner
rules Q6 and Q7 and approves, the steps below replace steps 3.1 to 3.5 where they differ; those steps are then struck, not deleted.
Phases 1 and 2 are committed as `2d2b801` and `4123aa1`. The Rules for every phase hold, with these changes for Phase 3: it
has no heavy run, since the self-test and its plants are single Python processes over temporary directories, so it runs on
this Mac; if a step comes to need a heavy run, it goes through `run-on-host` to one host that `pick-host` chooses, named in the
record. The plants use go-shared's `scripts/plant.py` at the commit the repository's current PLANs pin, read at step 3.0.)*

*(2026-12-22, later: the owner ruled Q6, "Drive gobble acp", and Q7, "Strike it; S15's test pins it (Recommended)" (MADR "Owner
rulings, 2026-12-22"). Steps 3.0, 3.1, 3.2, 3.5 and the exit are restated below for MADR S58 to S68: the prompt goes to
`gobble acp` over standard input and output, the title is waited for with a bound, and S47's print-mode list and S57's
standard-error notice test are superseded. The first draft's text of those cells is struck in place. The amendment stays
`proposed` until the owner approves it.)*

*(2026-12-22, after the delta review of that pass: MADR S45, S49, S53, S60, S61, S63 and S67 restated or noted and S69 added, from F36 and F37. Steps 3.0 to 3.2 gain their re-grounds, cases and plants below, each marked "review".)*

### Phase 3, amended (S25 to S27, S43 to S78)

**Entry gate.** The MADR's amendment of 2026-12-22 accepted ~~with Q6 and Q7 ruled~~ *(Q6 and Q7 ruled 2026-12-22)*; this
amendment approved; the owner's word to start. *(2026-12-22: the amendment is accepted and approved, with Q8 ruled. What is
left is the owner's word to start, and 0089 P3 committed.)*

| Step | Rows | Change | Test, and its red | Plant |
| :--- | :--- | :--- | :--- | :--- |
| 3.0 | all | Re-ground F17, F20 and F21 to F35 at the phase's HEAD, and `auth.Resolver.Credential` (`internal/auth/resolve.go`), which F21 rests on: an environment or `models.json` key serving `openai` while a sign-in is stored is a stop (MADR F21, S43); 0089's builder is changing `acpserver/agent.go`, so `:582` to `:598`, `:1021-1022`, `Initialize` and `NewSession` are read again, by symbol. Read `ConfigGetCmd`'s JSON shape (`internal/cli/config.go`) and fix it in the fake. *(Q6, 2026-12-22)* Also read, and fix in the fake: the JSON of `acp.UpdateSessionTitle` as acp-go-sdk2 writes it (the `sessionUpdate` discriminator and the `title` member); `acpext.RetryNotice`'s session member; which member of `initialize`'s answer advertises `session/close` (MADR S60); the shape of `session/request_permission`'s cancelled outcome; and that `gobble acp` writes the same `<state>/logs/gobble.log` (F24). *(review, 2026-12-22)* Also F36 and F37: `proctree.Prepare`'s own process group for MCP servers and shell tools, `KillGrace` and `WaitDelay`, the `session` attribute of `model call` and of the "title: the session was not named" Warn record, and `ps -A -o pid=,ppid=,pgid=`'s output on macOS and Linux for MADR S67's sweep. A changed text is a stop. *(Q8, 2026-12-22)* Also F38 to F40: that no code path of the script needs a pseudo-terminal; `internal/proctree/tree_windows.go` and `internal/appdirs/dirs.go`'s Windows paths; `config path --json`'s `state` on Windows; whether `GOBBLE_HOME` is honoured on Windows (MADR S69); whether go-shared's `plant.py` runs on the Windows laptop (MADR S78), by `run-on-host --need windows`, else the scratch-clone fallback, and neither working is a stop; and that `py -3` or `python` on the Windows laptop is 3.12 or later | none | none |
| 3.1 | S25 to S27, S43 to S78 | `--self-test` first, in `scripts/check_plan_session.py`: the fake `gobble` written to a temporary directory, one case per row as each row names: `plan`, `env-key-set`, `env-key`, `listing-fail`, `header-changed`, `log-rolled`, `log-junk-line`, `log-absent`, `two-prompt-records`, `title-record`, `title-eligible`, `title-not-eligible`, ~~S50's and S58's cases by Q6's and Q7's rulings,~~ `quota`, `quota-retried`, `quota-notice-only`, `unspent`, `timeout`, `exit-codes`, `marker`, `no-paths`. *(Q6, 2026-12-22)* The fake also serves `acp`: it reads JSON-RPC lines and answers from the case's scenario, and records each method it was sent, in order. `quota`, `quota-retried`, `quota-notice-only`, `unspent`, `title-not-eligible` and `timeout` are restated over ACP (MADR S62 to S64, S61). New cases, one or more per row: `acp-methods` (S59, S60), `quota-no-action` (S62), `title-refused` and `title-never` (S50, S63), `acp-agent-requests` (S65), `acp-fault` with its three inputs (S66), `acp-tree-cleanup` and `acp-signal` (S67, their grandchild in its own process group). *(review, 2026-12-22)* `title-before-answer`, `title-not-named` and `title-other-session` (S63, S49); `self-test-guard` (S69). `plan` also asserts that the listing verdict does not read the ids (S58). *(Q8, 2026-12-22)* Windows cases: `python-version` (S70); `acp-new-group` (S71); `acp-tree-cleanup-win` and `job-fallback` (S72); `acp-signal-win`, `acp-interrupt-win` and `acp-hard-kill-win` (S73); `windows-paths`, and `self-test-guard` with a differently-cased path (S74); `log-no-held-handle` and `log-identity-zero` (S75); `crlf-acp`, `crlf-log`, `crlf-table` and `acp-methods-bytes` (S76); `no-console-read` (S77); `skip-counted` (S78). A platform's other cases print `SKIP <case>: <platform>`, counted | the self-test against a stub that writes `not run` for every verdict: every case prints its `FAIL <case>:` line, exit 1 | none |
| 3.2 | the same | the script: Python 3.12, standard library only, `subprocess` with argument lists and timeouts, no shell; `--gobble PATH` (default `bin/gobble`), `--out FILE` (default `tmp/live-0085/plan-session.json` under the repository root); S43 to ~~S58~~ ~~S68~~ S78 as decided. *(Q6, 2026-12-22)* The ACP client is a small class over the process's pipes: a reader thread that puts each standard-output line on a queue, a second thread that drains standard error into S54's capped buffer, `request(method, params, bound)` that writes one line and blocks on the queue until its answer or the bound, answering S65's requests and keeping S63's and S64's notifications as they pass; and one `finally` that runs S67's ending. No `asyncio`, no new dependency | `--self-test` exit 0 | as S25 to S27 name them (the credential check removed; the listing record ignored; `retries` above 0 accepted; `not reached` reported as `pass`; the title judged when not eligible; a raw line copied) and as S43 to S57 name them (the variable's value written to the result; the prefix test made equality; the prompt run after a failed listing; the header not checked; ~~`--personality boring` dropped;~~ the identity check removed; an absent log read as `inconclusive`; a second record accepted; the unspent title judged `pass`; the timeout removed; every exit 0; ~~the standard-error test removed~~), ~~and S50's and S58's by Q6 and Q7~~ *(Q6, 2026-12-22)* and as S54 and S59 to S67 name them: the ACP error's `providerMessage` copied (S54); `--model` dropped (S59); `session/close` sent before the title's wait (S60); the `session/prompt` bound removed (S61); the action-words test removed, the note test removed (S62); the title's wait removed, the title's bound removed (S63); the notification test removed (S64); requests left unanswered (S65); the junk line skipped, the early end read as the answer (S66); `proc.kill()` in place of the group kill, the SIGTERM handler removed (S67); *(review, 2026-12-22)* the descendant sweep removed (S67); events before the prompt's answer dropped, outcome (c) removed, the `session` match removed (S63, S49); an agent request's id answered as a number (S60); the self-test guard removed (S69); *(Q8, 2026-12-22)* the Python version test removed, the `.exe` default dropped (S70); `CREATE_NEW_PROCESS_GROUP` dropped (S71); the job's kill-on-close flag removed, `Popen.terminate()` alone, the `taskkill` fallback's `/T` dropped (S72); the `SIGBREAK` handler removed, the `KeyboardInterrupt` path not routed into the `finally` (S73); the path split on `/`, the guard compared without `normcase` (S74); a log handle held open (S75); the `\r` strip removed, a pipe opened in text mode (S76); the one-shot standard input inherited (S77); the SKIP line dropped (S78). The script's platform code is one small section per platform (`_start_posix` and `_start_windows`, `_end_tree_posix` and `_end_tree_windows`); the Job object uses `ctypes` and `ctypes.wintypes` from the standard library, with no `pywin32` |
| 3.3 | all | the plants of step 3.2 through `plant.py`, each a command plant, `python3 scripts/check_plan_session.py --self-test`, whose `want` is its case's `FAIL <case>:` text. *(Q8, 2026-12-22)* The POSIX plants run on this Mac. The Windows plants, and the self-test once against the stub and once green, run on the Windows laptop: `~/.agents/skills/available-dev-hosts/scripts/run-on-host --need windows -- python scripts\check_plan_session.py --self-test` (and each plant likewise, `plant.py` or step 3.0's fallback), one run at a time, the host named in the record. This is a phase gate by exception to the Mac-only rule (MADR S78); two light Python processes, not a heavy run | each caught by its own case, on its platform | as above |
| 3.4 | S28 | `docs/guides/developing.md` gains the script's line: it is the owner's, it reads no credential file, and it writes one ignored result file | review | none |
| 3.5 | S55, S68 | The agent builds `go build -o bin/gobble ./cmd/gobble` from the phase's tree and writes the kit, `tmp/live-0085/README.txt`: what the run does; that it spends one small prompt; to close other gobble sessions first (S49); the two commands of step 3.6. *(Q6, 2026-12-22)* Also: that the run starts `gobble acp`, which may start the owner's MCP servers for its session and ends them with it (S67); that it leaves one small saved session under a temporary directory's key, which the script does not delete (S68); ~~and that it runs on macOS or Linux only (S59)~~ *(Q8, 2026-12-22)* and that it runs on macOS, Linux and Windows (S70); that a Windows run ends its tree through a Job object, so closing the console or killing the script ends `gobble acp` too, but then writes no result file (S72, S73); that a Windows owner starts it as `python scripts\check_plan_session.py --gobble bin\gobble.exe` after `bin\gobble.exe auth login openai --method chatgpt-plan` in Windows Terminal or PowerShell (S77); and that `not run` with credential words other than "auth.json: sign-in" is the answer to an unfinished sign-in, not a script fault. The agent runs neither command | none | none |
| 3.6 | S25 to S27 | **The owner's steps, at most two.** Only if `openai` has no plan sign-in: `bin/gobble auth login openai --method chatgpt-plan`. Then `python3 scripts/check_plan_session.py`. *(Q8, 2026-12-22: on Windows, `bin\gobble.exe auth login openai --method chatgpt-plan` and `python scripts\check_plan_session.py`, built with `go build -o bin\gobble.exe .\cmd\gobble`.)* The owner says "done" | the agent reads the result file's fields and nothing else | none |
| 3.7 | S25 to S27, S53 | the verdicts recorded with their date and the script's exit. `not run` and `inconclusive` go back to the owner with their reasons, for one more run at most on the owner's word; `not reached` and `not eligible` ~~and S50's outcome~~ are recorded as such and do not hold the PLAN. *(Q6, 2026-12-22)* A title `fail` from S63's bound goes back to the owner with its reason, as a `fail` does | none | none |
| 3.8 | S56 | the closing comment for #20 drafted to `tmp/live-0085/issue-20-comment.md` and passed through the denyscan and the redact dry run by path; posted only by the owner, or on the owner's word in that turn | the owner's step | none |
| 3.9 | all | gates: `make check-records`, `make markdownlint`, the denyscan and the redact dry run over the changed files; a `code-reviewer` review of the script, which checks S54, S65 and S67 by reading: no credential read, nothing allowed, every exit path through the group kill | each exit 0; no blocker | none |

Exit: no blocker; every case of step 3.1 green and its red recorded; every plant caught; the owner's listing verdict `pass`, the
quota verdict `pass` or `not reached`, the title verdict `pass`, `not eligible` or `not reached` ~~or S50's outcome~~ *(Q6,
2026-12-22: S63 gives no other passing value)*; then this PLAN's status `complete`. *(Q8, 2026-12-22)* The self-test is green and
its plants are caught on this Mac and on the Windows laptop, each host named in the record.
