---
status: accepted
date: 2026-12-06
decision-makers: repository owner
consulted: "GitHub issue maccavelli/gobble-cli#20 (open, read 2026-12-06); go-llmprovider-sdk's 0100-MADR-nested-stream-errors-and-session-aware-openai-listing.md and its PLAN, read at `87d3f1b`, and its CHANGELOG.md `[v1.35.2] - 2026-12-06`, the release prep in that repository's working tree, not yet tagged; gobble read at `c7b3bc3`; the coordinator's missing-case review of the first draft, 2026-12-06"
informed: "go-llmprovider-sdk (its 0100-MADR names this record as the one that follows it)"
---
<!-- markdownlint-disable MD013 MD024 MD033 MD036 MD060 -->

# Adopt go-llmprovider-sdk v1.35.2, so a ChatGPT plan session lists its own models and a spent plan is a terminal quota

Associated PLAN: [0085-PLAN-adopt-go-llmprovider-sdk-v1-35-2.md](0085-PLAN-adopt-go-llmprovider-sdk-v1-35-2.md)

*(2026-12-06, first draft. `python3 scripts/check_records.py --next` printed `0085`. Five rows were open, Q1 to Q5, each with three options.)*

*(2026-12-06, amendment 1. The coordinator's missing-case review found four missing cases, two ambiguous rows and one wrong fact. The
owner ruled the same day; the rulings are quoted in "Owner rulings". Every open row is now decided: S12 to S17, S20, S25 to S27 are
restated, and S31 to S42 are added. The impact table's C7 was wrong and is corrected; C9 is added. Facts F14 to F20 are added. No row is
open. The record stays `proposed` until the owner accepts it.)*

*(2026-12-06, amendment 2, from the delta review of amendment 1. The owner chose "Fix the three, confirm, then accept (Recommended)". S13
keeps the kind `other`, since the kinds are a closed list, and its reason carries the difference. S34 and S31 name the records they amend
or narrow (0071-MADR D8 (d), 0025-MADR D5), each to get a dated pointer note at build time. S2 admits one doc-only `acpext` comment.
S39 gains a plant and its test. F14's citation is corrected. Still 42 rows, none open.)*

*(2026-12-07, a note from Phase 1's build; no row changes. S6's red at `v1.35.1` was two requests and one retry notice of kind
`unavailable`, not the four requests and three notices the row predicted; the test's assertion, one request and no notice, fails either
way. The likely cause, not run down: the SDK marks a failure to read a reply as `ErrProviderUnavailable` so that it is retried once
(its 0021-MADR D1, `retryable` in `llmprovider/retry.go`), and the old pin read the nested error as that failure. S4, S5, S40 and S41 are
unaffected.)*

## Context and Problem Statement

Issue #20 reports that a ChatGPT plan sign-in looks broken in gobble `0.12.0`, though the credential is valid:

1. every run warns `model listing failed; offering the curated static list (provider: openai)`, log `kind=other`;
2. `gobble models list` offers the static OpenAI models, which the plan refuses with `model_not_found`;
3. a prompt to a model the plan lists fails as `llm: unavailable`, retried four times, where the wire carried terminal
   `subscription_sharing_usage_limit_exceeded`;
4. the title call retries the same phantom outage.

Both causes are in the SDK, go-llmprovider-sdk#14, fixed by its 0100-MADR and released as `v1.35.2`. The issue asks gobble to adopt that
release (0031-MADR's practice), verify it with a plan sign-in, add two regression tests at the `llm/provider` boundary, and put two
questions to the owner.

`go.mod:16` requires go-llmprovider-sdk `v1.35.1`. `v1.35.2` is not tagged at the time of writing: `git ls-remote --tags` on the SDK's
origin shows `v1.35.1` as the newest, and the release prep, its CHANGELOG section dated 2026-12-06, sits uncommitted in the SDK's tree. The
owner tags it. The PLAN's first phase waits for the tag.

### Facts read at `c7b3bc3`

The PLAN's first step re-grounds them at HEAD. Another builder (0076-PLAN P5e2) is changing `acpserver/` (not `choice.go`, `config.go`,
`outputlimit.go`, `title.go` or `autocompact.go`), `session/`, `docs/architecture.md` and `docs/guides/terminal-mode.md` in the working
tree. No fact below cites a file it has changed, except `docs/architecture.md:126` and `:220`, whose text is the same in the tree as at HEAD,
and `acpserver/agent.go:1124-1125`, read from HEAD.

* **F1. gobble lists through `catalog.List` with the session itself.** `List` uses the stored login as the source when no key is given
  (`llm/provider/list.go:110-118`), and `listWith` hands it to `catalog.List` (`:137`). The sign-in's check lists the new session the same
  way (`llm/provider/signinrun.go:249-250`).
* **F2. gobble has its own static fallback, separate from the SDK's.** A listing that is not live, or that recommends nothing, returns
  `Models(id)`, the curated static list (`llm/provider/ambient.go:166-173`), with `Err` set to the reason, or to `errNothingListed` when the
  SDK gave none (`list.go:18-19`, `:141-146`). `errNothingListed` matches no `llm` sentinel, so `llm.Kind` names it `other`
  (`llm/kind.go:50-57`): the issue's `kind=other`.
* **F3. The run's listing falls back to the static list three more ways.** In `internal/cli/models.go`: when the run's listings have ended
  (`:320`), when a key did not resolve (`:325`), and when `listModels` fails (`:329`). With no live listing, the run's default is the
  selection's own model (`:365-370`).
* **F4. The warning's text claims the static list.** `listingFailed` is "model listing failed; offering the curated static list"
  (`internal/cli/models.go:279`). It is logged at Info for every failed listing (`:331-333`) and warned once per attempt for the run's
  provider (`:272-276`), with `provider.ErrorKind`'s word and never the error's text.
* **F5. `gobble models list` always shows the known models.** `printModels` starts each provider's rows from `KnownModels`, the curated
  list plus the document's tool models (`internal/cli/modelscmd.go:219`; `llm/provider/model.go:268-274`). A live listing's ids are added
  after them (`modelscmd.go:221-227`). So a plan session's rows hold the static ids even when the listing is live.
* **F6. The picker offers the static list as usable.** A failed listing's state is `StateOf`'s (`internal/cli/choice.go:113-124`). Every
  kind but auth, quota, permission and workspace is `not listed`, with "(listing failed)" when nothing more is known
  (`acpserver/choice.go:71-95`). `not listed` counts as usable (`:39-45`), so its static models are offered. A provider whose listing is
  still running shows its kept listing, else `Models(id)` (`internal/cli/choice.go:63-66`). The state and reason reach an ACP client as
  text: the `/model` heading and `/providers` (`acpserver/choice.go:309-318`, `:430-437`).
* **F7. The kept listing is keyed by provider alone.** `catalog/<id>.json` in the cache directory (`internal/cli/choice.go:218-225`) holds
  the last live listing. It is written after any live listing (`models.go:334-336`) and read for up to a day (`choice.go:32`, `:241-255`).
  It is shown while the run's listing runs (`choice.go:63-64`) and handed to the SDK as `WithLastGood` (`models.go:315-316`;
  `list.go:131-133`), whatever credential or account wrote it.
* **F8. Quota is mapped first, and the plan's code names a plan limit.** `sentinels` maps `ErrQuotaExhausted` to `llm.ErrQuota` before the
  other kinds (`llm/provider/provider.go:861-876`). `planCodes` holds `subscription_sharing_usage_limit_exceeded` (`:993-994`), and
  `creditsCodes` holds `insufficient_quota` (`:992`), so `limitOf` names them a plan and a credits limit (`:1003-1023`), as 0049-MADR's
  table already says (`0049-MADR-structured-quota-and-rate-limit-errors-for-acp-clients.md:77`, `:226`). The CLI writes the first "Plan
  usage limit on openai" (`internal/cli/limit.go:20`, `:29-53`).
* **F9. Every call goes through the SDK's retry, and so does the title.** `New` wraps the provider in `llmprovider.WithStreamRetry` unless
  retry is off (`provider.go:282-288`). It retries a failure before the first event by the error's `Retryable()`. The title takes its
  provider from the same `New` (`acpserver/title.go:189`). The turn's own resend after a cut needs an event first and an
  `llm.ErrUnavailable` or `llm.ErrOffline` (`agent/agent.go:723-732`).
* **F10. gobble never hands the SDK a session's token as a key.** `New` passes a login as `WithTokenSource(login)` (`provider.go:246-247`).
  A lookup reads with the login (`llm/provider/model.go:74-76`). `CachedLimits` asks a login nothing and reads its layers alone
  (`model.go:122-135`; 0066-MADR S19). The SDK's hand-off to this record (its 0100-PLAN, "Hand-off to gobble-cli's adoption record") asks
  for exactly that.
* **F11. gobble accepts only the plan's OpenAI session.** For OpenAI, gobble offers no borrowed client (`llm/provider/policy.go:16`, `:88`).
  A stored `chatgpt` (Codex) session is not gobble's (`policy.go:35`; `Accepts`, `:172-175`). So the SDK's Codex rows do not reach gobble.
* **F12. Warnings are logged once.** A response warning such as `effort_degraded` is logged at Warn, once per kind and model
  (`agent/warning.go:40-56`).
* **F13. There is no changelog.** The repository keeps none. The owner ruled "Leave it; the record and release notes cover it
  (Recommended)" (`0083-PLAN-ship-release-archives-holding-gobble.md`, deviation 8). The docs naming the pin are `README.md:495` and
  `docs/architecture.md:220`.
* **F14. A quota mark without a reset time never lifts.** A turn that fails with auth, quota or permission marks its provider
  (`acpserver/agent.go:1124` at HEAD; `acpserver/choice.go:288-306`). A marked provider is not usable: the picker hides its models, and a
  switch to it is refused (`acpserver/config.go:359`). A mark is dropped only when its `resetAt` has passed (`acpserver/choice.go:196-221`),
  or when the credential's generation changes. A quota with no stated reset keeps its mark for the process's life, and no success clears
  it.
* **F15. A quota failure carries a credit-or-rate note.** `creditNote` gives every quota or rate-limit failure a note about the output
  limit asked for (`acpserver/outputlimit.go:249-262`, `creditOrRate` `:264-272`). It rides `acpext.ErrorData.OutputLimitNote`
  (`acpserver/agent.go:1125` at HEAD), and the CLI prints it under the limit line (`internal/cli/line.go:400-409`). For a plan, window or
  daily limit, the number of output tokens asked for has nothing to do with the refusal.
* **F16. `--model` and `models info` resolve against the static set.** `pickModel` and `models info` run `catalog.ResolveModel` over
  `offlineModels`, built from `KnownModels` and models.json (`internal/cli/modelflags.go:21-36`, `:38-55`; `modelscmd.go:80`). A fuzzy
  match (`tryMatch`, `llm/catalog/resolve.go:221-238`) can pick a static id the plan refuses, and a plan slug absent from the static set is
  a custom id, with Pi's warning.
* **F17. A plan session's title is a background request.** It runs only when `smallModel` is set and its provider has a credential
  (`internal/cli/title.go:17-28`), and under a plan session only with the background consent granted (`acpserver/title.go:69-79`).
* **F18. Context overflow takes the compaction path.** The turn reads `llm.ErrContextOverflow` as an overflow of the input
  (`agent/agent.go:786-812`), and automatic compaction pauses the session on it (`acpserver/autocompact.go:62-67`).
* **F19. Known models are shown wherever a provider is unusable.** `withKnown` fills `Known` for any provider that is not usable
  (`internal/cli/choice.go:101-108`). ACP `/model` lists the unusable providers' headings (`acpserver/choice.go:346-351`), and
  `/models <provider>` adds "Known models, offered once it is usable" (`:471-483`).
* **F20. An environment key wins over a stored sign-in.** The run's listing uses the key when one resolves, and the login only when none
  does (`internal/cli/models.go:303-304`). `gobble providers --json` names the credential's source, "auth.json: sign-in" for a stored
  session (`docs/guides/choosing-a-model.md:176-177`).

### What v1.35.2 changes, and what it does to gobble

From the SDK's CHANGELOG `[v1.35.2]` and its 0100-MADR.

| # | v1.35.2 item | gobble affected? | How, with evidence | SDK rows |
| --- | --- | --- | --- | --- |
| C1 | a nested stream `error` event is classified from its object, as `response.failed` is (Fixed) | yes | the plan's spent limit becomes `llm.ErrQuota` with OpenAI's code and message, a plan limit, not retried (F8, F9): S4 to S6. *(Amendment 1: the rule is the reader's, so it holds for every nested code and every credential, not the plan's alone; C9.)* | D1; NE1 to NE11 |
| C2 | `catalog.List`, `LookupModel` and `CachedModel` list a plan session from the platform's `models` array, with no static stand-in (Fixed) | yes | the plan's own models reach gobble (F1). gobble's own fallback (F2, F3, F5, F6) still puts the static list beside them or in their place: S12 to S16, S31 | D2 to D4, D6; SL1 to SL25 |
| C3 | a session's listing states each model's name, window, input and efforts (Fixed) | yes, display | `ModelInfoWith` for a plan model finds the listing's name (F10): S9 | FS1 to FS5 |
| C4 | a session's requests step an unlisted effort to a listed one, with `WarningEffortDegraded` (Changed) | yes, logged | F12: S21 | FS6, FS8 |
| C5 | a ChatGPT session's image refused before the network; Codex session listing | no | F11: S22 | FS7; SL2, SL3 |
| C6 | `LoginChatGPTPlan` revokes a grant refused after the code exchange (Fixed) | yes, no code | the sign-in's error keeps its kind (S23) | PB1 to PB6 |
| C7 | ~~xAI: 402 is quota, 429 a rate limit, `Retry-After` read; a nested Grok stream error classified by xAI's table — no change~~ *(Amendment 1, corrected:)* xAI: a 402 is quota, a 429 a rate limit, `Retry-After` read, each as at `v1.35.1` | no change for these three | guards of today's behaviour; gobble maps a 402 to credits (`provider.go:1015`): S24. A nested Grok stream error does change: C9 | GQ1, GQ3, GQ4 |
| C8 | the SDK's Grok probe, live checks and release tooling | no | the SDK's `tools/` and tests only | D7, D9 |
| C9 | *(Amendment 1.)* the nested-error rule on every provider on the Responses wire: `openai` with a key or a plan session, `grok` (classified by xAI's table, SDK D8), OpenCode's responses route, and `chatcompat` built `WithResponses`, which gobble never builds (0073-MADR F6) | yes | every nested code that was `llm.ErrUnavailable` is now what the same object is in `response.failed`: a nested `context_length_exceeded` is `llm.ErrContextOverflow` and takes the overflow path (F18, S40); a nested `insufficient_quota` on a key is a credits quota (F8, S41) and marks the provider (F14, S42); a nested Grok error is whatever xAI's table says, which is unknown until the SDK's probe capture (its OQ4) | D1, D8; NE9 |

## Decision Drivers

* The issue's symptoms end: a plan session's listing is live and offers only what the plan runs, and a spent plan is a terminal quota with
  OpenAI's message.
* The fixes stay where they are, in the SDK. gobble adds tests, and changes only what it does itself: its own fallback, its warning, its
  kept listing, its marks, its notes and its model resolution.
* No backward-compatibility work (the owner's fleet ruling of 2026-11-12, reaffirmed 2026-12-05). A rule is not kept only because a
  stored file or an old client used it.
* Agents run no sign-in and read no `auth.json`. Any live step with the plan is the owner's, scripted, at most two commands.
* Docs change in the same phase as the code.

## Considered Options

* A. Move the pin to `v1.35.2`, add the boundary tests, and decide gobble's own session-listing behaviour in this record.
* B. Move the pin and add the two tests only.
* C. Work around the SDK in gobble: parse the plan's `/models` and the nested error itself.

## Decision Outcome

Chosen option: "A", because B leaves symptom 2 in place through gobble's own fallback (F2, F5, F6, F16) and leaves `kind=other` for a valid
empty listing (F2). C copies SDK code into gobble, against 0004-MADR's rule that gobble waits for its libraries rather than copying them. It
also cannot reach the stream reader, which is inside the SDK.

### Owner rulings

Each was made on 2026-12-06 and relayed by the coordinator; each is quoted exactly with its label.

| Question | Ruling, quoted | What it decides | Rows |
| :--- | :--- | :--- | :--- |
| Q1, and the review's "S12/S16 ACP view" | "Never static; unusable + reason (Recommended)" | A ChatGPT plan session never falls back to the static menu. With no live listing the provider is unusable, with its reason. No known-models list for a plan session on any surface: the CLI picker, ACP `/model`, `/models openai`, `models list` | S12, S13, S15, S16, S31 |
| Q2 | "Name it in gobble's words (Recommended)" | gobble's own words for each degraded reason (failed, empty, stale with its time), never the provider's text | S14 |
| Q3, and the review's "kept listing crosses accounts" | "Provider + kind + account (Recommended)" | The kept listing is keyed by provider, credential kind and an account fingerprint, as the SDK keys a session's listing (its D6). No migration of old files | S17, S32, S33 |
| Q4, and the review's "credit-or-rate note" | "gobble's actions, no note (Recommended)" | gobble's own action words under the limit line; no credit-or-rate note when the limit is plan, window or daily | S20, S34 |
| The review's "quota mark never lifts" | "Clear on success + max lifetime (Recommended)" | The next successful call to the provider clears its mark; a mark with no reset time has a bounded lifetime, which this record sets (S36) | S35, S36 |
| The review's "`--model` / `models info` resolution" | "Resolve against the listing (Recommended)" | For a plan-session credential, `--model` and `models info` resolve against its kept or live listing first, then an exact custom id with no warning | S37, S38 |
| Q5, and the review's "live script" | "Assert plan; unspent = not reached (Recommended)" | The script asserts that the plan sign-in is `openai`'s credential, judges the title only when it is eligible, and records an unspent limit as "not reached"; the PLAN can then complete | S25 to S27 |

The impact table's C1 and C7 were corrected without a ruling: a wrong fact (C9; rows S40 to S42).

### State table

A plant is one production change on a scratch clone, made through go-shared's `scripts/plant.py` at `e4deec5`. Each is caught by its own
row's test. A guard passes at the base and takes its red from its plant. "Red at `v1.35.1`" means the test fails on its assertion with the
pin moved back, on a scratch copy. "Red at the base" means at Phase 2's base, before its change.

| Row | Condition | Status | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- | :--- |
| S1 | The pin | decided | `go.mod` requires go-llmprovider-sdk `v1.35.2`; `authcontract` stays `v0.1.0`, which the SDK's `go.mod` requires; `go mod tidy` adds only what `v1.35.2` requires | `go build ./...`, the gates | none |
| S2 | `acpext` | out of scope, but one comment *(restated 2026-12-06, pass 3)* | `acpext/go.mod` and every type unchanged. One doc-only edit: `acpext.ErrorData.OutputLimitNote`'s comment (`acpext/types.go:419-422`) no longer says the note is set for every quota, but for a credits quota, a rate limit or Kilo's 503, never for a plan, window or daily limit (S34). The comment ships with the next `acpext` tag; this record tags nothing | review, in the phase that builds S34 | none |
| S3 | An existing gobble test fails at `v1.35.2` because the SDK behaves differently | decided | judged by the SDK row that changed it. A wrong test is changed, a wrong gobble is fixed, each red first with a plant, under a dated amendment here. A case no record decides stops for the owner | the failing test as amended | per amendment |
| S4 | The issue's stream on `openai`: HTTP 200, `event: error` with the error nested under `error`, then `response.failed` with the same object (the SDK's NE1 fixture, the wire capture of go-llmprovider-sdk#14), through `New` | decided | `llm.ErrQuota`, `ErrorKind` `quota`; not `llm.ErrUnavailable`; the `*llm.APIError` carries `Code` `subscription_sharing_usage_limit_exceeded`, OpenAI's `Message`, `Retryable` false | new `TestNestedStreamErrorIsQuota_0085` (`llm/provider/sdk1352_test.go`); red at `v1.35.1`: kind `unavailable`, code "" | the `ErrQuotaExhausted` row removed from `sentinels`: kind `other` |
| S5 | S4's limit | decided | `Limit` is `plan` (F8), so the CLI line reads "Plan usage limit on openai" | `TestNestedStreamErrorIsQuota_0085`, its limit assertion | the code removed from `planCodes`: limit "" |
| S6 | S4 with retries on (`llm.Retry` three retries, millisecond delays); the title, which takes the same adapter (F9) | decided | one HTTP request; no `ProviderRetry` notice; the error returns at once | new `TestNestedStreamQuotaNotRetried_0085`; red at `v1.35.1`: four requests, three notices of kind `unavailable` | none in gobble: the retry is the SDK's `WithStreamRetry`, deciding by `Retryable()` (SDK NE1 pins it). The row's red is the `v1.35.1` pin |
| S7 | A flat stream error, the 0020-MADR F39 form, and a plan limit with a stated window | decided | unchanged | existing `TestWireStreamFailureDelay`, `TestWireStatedWindow` (`llm/provider/limit_test.go`) | none (guard; SDK NE3) |
| S8 | A plan session lists: `GET /v1/models` answers a `models` array with 12 entries, 10 of them visible, `gpt-6.2-sol` first, each with `display_name` and `context_window`. The fixture is synthetic, as the SDK's SL1 is. No document covers the slugs | decided | `listWith` returns `Live` true, `Source` `live`, `Err` nil. `Usable` is the 10 visible slugs in listing order. `Models` starts with `gpt-6.2-sol` and holds no hidden slug. One request, carrying the session's bearer token | new `TestPlanSessionListsLive_0085`; red at `v1.35.1`: `Live` false, `Models("openai")`, kind `other` | `listWith` given `NewStaticToken` of the session's token in place of the session: not live |
| S9 | The SDK's hand-off: gobble lists, looks up and reads limits with the session, never its token as a key | decided | holds at HEAD (F1, F10); no change | new `TestPlanSessionLookupUsesSession_0085`: after S8's listing, `ModelInfoWith` with the plan login gives `gpt-6.2-sol` the entry's `display_name` as its `Name` (SDK FS1, FS5) | `lookupSource` returns `NewStaticToken` of the session's token: no name |
| S10 | The sign-in's listing check with a plan session: a 401 after the SDK's one renewal; a 403 `subscription_sharing_user_not_eligible`; a valid empty listing; an unreadable reply | decided | as today (`signinrun.go:221-261`): only the refusal fails the sign-in and stores nothing; the other three save the session | out of scope for a new test: the predicate is unchanged; S3 governs an existing test that moves | none |
| S11 | A plan listing's transient failure, with the SDK's last good listing of that session | decided | `Live` true, `Source` `stale`; the picker shows "stale" and its age (`internal/cli/choice.go:115-116`) | existing `TestListServesLastGood`; the SDK's SL9 and SL9b pin the session case | none |
| S12 | A plan listing that fails with no last good listing: a 401 after renewal, a 403, a 503, or an unreadable reply (`ErrIncomplete`) | decided: "Never static; unusable + reason (Recommended)" | `listWith` returns no `Models` and the failure as `Err`. The provider's state is the failure's (`key rejected`, `not permitted`) or, for every other kind, a new state, `no listing`, which is not usable; its reason is gobble's words (S14). No model of that provider can be picked or switched to | new `TestPlanSessionFailedListingOffersNothing_0085` (`llm/provider`), a case per failure; new `TestPickerPlanSessionFailedListingUnusable_0085` (`internal/cli`). Red at the base: `Models("openai")`, state `not listed`, usable | `listWith` returns `Models(id)` for a session again; the `no listing` state made usable |
| S13 | A valid plan listing that keeps no model (SDK SL6: `Live` true, `Err` nil, every view empty) | decided: as S12 | no `Models`; `Err` a new sentinel, `errListedNone`. Its `ErrorKind` word stays `other` *(pass 3)*: the kinds are the SDK auth contract's closed list (`llm/kind.go:44-49`, `Kind`'s doc; 0051-MADR D6; `acpext.ErrorKind`'s doc, `acpext/types.go:346-353`), so the reason text carries the difference. State `no listing`, reason "(lists no models)" | `TestPlanSessionFailedListingOffersNothing_0085`, case `listed-none`: no models, kind `other`, `errors.Is(err, errListedNone)`, reason "(lists no models)". Red at the base: `Models("openai")`, `errNothingListed`, reason "(listing failed)" | the listed-none case mapped back to `errNothingListed` |
| S14 | Each degraded reason, in gobble's words: a failed listing, an empty one, a stale one | decided: "Name it in gobble's words (Recommended)" | The warning and its log record say, never with the provider's text: failed, "model listing failed <reason>; no models offered" for a plan session and "...; offering the models gobble knows" otherwise; empty, "the listing lists no models"; stale, "model listing failed <reason>; showing the models listed at HH:MM". `<reason>` is the state's reason words: "(HTTP 403)", "(offline)", "(timed out)", "(unavailable)", and the new "(unreadable listing)" for `ErrIncomplete`. The picker, `/providers` and `/model` show the same state and reason; stale keeps its age | new `TestListingWarningNamesTheReason_0085` (`internal/cli`), cases failed, empty, stale; new `TestStateOfNamesTheReason_0085` (`acpserver`), cases `incomplete`, empty. Red at the base: "offering the curated static list", "(listing failed)" | the old warning text restored; `StateOf` without the two new reasons |
| S15 | `gobble models list` with a plan session | decided: as S12 | `openai`'s rows come from the live listing alone, never `KnownModels`. With no live listing it shows no `openai` rows, and one line naming the state and reason | new `TestModelsListPlanSessionShowsOnlyThePlan_0085` (`internal/cli`). Red at the base: static ids in the rows | `KnownModels` used again for a session |
| S16 | The picker while a plan session's listing runs, nothing kept of that kind and account | decided: as S12 | state `listing`, no models; nothing can be picked from it until the listing answers | new `TestPickerPlanSessionWhileListing_0085` (`internal/cli`). Red at the base: `Models("openai")` | `provider.Models` restored at `internal/cli/choice.go:66` |
| S17 | A kept listing written under one credential and read under another: an API key's, then a plan session's, or the reverse; or one plan account's, then another's | decided: "Provider + kind + account (Recommended)" | the kept file is `catalog/<id>.<kind>.<fp>.json`: `<kind>` is `key` or the session's kind (`SessionKindOf`); `<fp>` is the first 16 hex characters of SHA-256 over the kind, a NUL and the account id (`Account()` of the session) or, for a key, the key. The id and the key are never written. A listing kept under another kind or account is never shown or handed in as `WithLastGood` | new `TestKeptListingByKindAndAccount_0085` (`internal/cli`), cases `kind-switch` and `account-switch`. Red at the base: shown | the account dropped from the fingerprint; the kind dropped from the name |
| S18 | An OpenAI API key's listing | decided | unchanged, its static fallback included | existing `TestListFallsBack`, `TestListFullCatalog` (`llm/provider/list_test.go`) | none (guard) |
| S19 | A Grok session's listing | out of scope | the SDK's D3 covers OpenAI sessions only, and nothing shows that a Grok session refuses the static Grok models; unchanged | none | none |
| S20 | What a quota failure tells the user to do, for OpenAI's plan and Grok | decided: "gobble's actions, no note (Recommended)" | under the limit line, gobble's words: for a plan, window or daily limit, "Wait for the reset, or use an API key: gobble auth login <id> --method api-key"; for credits, "Add credits, or use another provider". The provider's message is shown as it is. The CLI and the ACP reply's text say the same; `acpext` is unchanged | new `TestQuotaActions_0085` (`internal/cli`), cases `openai` plan, `grok` daily, credits; its ACP twin `TestQuotaActionsInReply_0085` (`acpserver`). Red at the base: no action line | the action table emptied |
| S21 | A plan session's request for an effort its listing does not list (SDK FS6) | decided | the SDK sends the nearest listed effort with `effort_degraded`; gobble logs it once (F12); no code | out of scope for a gobble test: SDK FS6 | none |
| S22 | A Codex (`chatgpt`) session: its listing and its image refusal | out of scope | gobble neither offers nor accepts that kind (F11) | none | none |
| S23 | A plan sign-in refused after the code exchange (SDK PB1 to PB4) | decided | the SDK revokes the grant. The error keeps its kind, so `ErrorKind` and the failed sign-in step say what they say today. Its text may add that the grant could not be revoked. No code | out of scope for a gobble test: SDK PB1 to PB4 | none |
| S24 | xAI: HTTP 402, a 429, `Retry-After` | out of scope | no change at `v1.35.2` (C7) | none | none |
| S25 | The owner's live check of the listing, signed in with the plan | decided: "Assert plan; unspent = not reached (Recommended)" | `scripts/check_plan_session.py`, run by the owner, first asserts that `gobble providers --json` gives `openai` the credential "auth.json: sign-in"; any other source (an `OPENAI_API_KEY` wins, F20) ends the run with the verdict `not run` and the source's words. Then its verdict passes when `providers --check --json` gives `openai` the state `live`, no `model listing failed` record for `openai` is logged during the run, and `models list --provider openai` shows the plan's models and no id the plan did not list. It writes allowlisted fields only | the owner's run; the script's `--self-test` against a fake `gobble`, cases `plan`, `env-key`, `listing-fail` | the credential check removed; the listing record ignored; a raw output line written to the result |
| S26 | The owner's live check of one prompt with the plan's limit spent | decided: as S25 | the prompt exits non-zero; its `model call` record has kind `quota` and `retries` 0; the "Plan usage limit" line and the action line are shown and no retry notice. The title's record is judged only when the title is eligible: `smallModel` names `openai`, the background consent is granted, and the small model is listed (F17); otherwise its verdict is `not eligible` | the owner's run; `--self-test`, cases `quota`, `title-eligible`, `title-not-eligible` | `retries` above 0 accepted; the title judged when not eligible |
| S27 | S26 when the plan's limit is not spent at the run | decided: as S25 | the prompt answers; the quota verdict is `not reached`, and S26 rests on S4 to S6, whose stream is the issue's wire capture. The PLAN can complete. The script stays in `scripts/` for a later run | `--self-test`, case `unspent` | `not reached` reported as `pass` |
| S28 | Docs | decided | Phase 1: `README.md:495` and `docs/architecture.md:220` name `v1.35.2`; `docs/architecture.md:126`'s `llm/provider` row says a nested stream error is classified and a plan session lists its own models. Phase 2: the guides the rulings make false (`docs/guides/choosing-a-model.md:176-202`; `docs/guides/credentials.md:238-248`). Phase 3: the script's row in `docs/guides/developing.md`. No `CHANGELOG.md` (F13) | the PLAN's docs steps and review | none |
| S29 | A gobble release | out of scope | the owner's call, after this record; nothing is tagged here | none | none |
| S30 | The SDK's tag | decided | Phase 1 starts only when `v1.35.2` is tagged and resolves through the module proxy outside any module | the PLAN's entry gate | none |
| S31 | The known-models list for a plan session that is not usable, on every surface: the CLI picker (`providerChoices`), ACP `/model`, `/models openai` | decided: "Never static; unusable + reason (Recommended)" | `Known` stays empty for a plan session (F19). This narrows 0025-MADR D5, which `cmdModels` cites (`acpserver/choice.go:459-462`) for showing an unusable provider's known models; 0025-MADR gets a dated pointer note to this row at build time. `/model` shows its heading, state and reason with no models; `/models openai` shows the heading and reason without "Known models, offered once it is usable" | new `TestPickerPlanSessionNoKnownModels_0085` (`internal/cli`); new `TestModelPickerUnusableWithoutKnown_0085` and `TestModelsCommandUnusableWithoutKnown_0085` (`acpserver`), each from a plan session's choice as `internal/cli` builds it. Red at the base: the known OpenAI models listed | `withKnown` fills `Known` for a session again |
| S32 | A session whose account id is empty | decided | no kept listing is read or written for it: without an account, a fingerprint of the rotating token would never match, and the kind alone would cross accounts | `TestKeptListingByKindAndAccount_0085`, case `no-account` | a session with no account keyed by its kind alone |
| S33 | A kept file named `catalog/<id>.json`, written before the change | out of scope | not read, not migrated, not deleted: a compatibility-only case, screened out under the owner's fleet ruling | none | none |
| S34 | The credit-or-rate note on a quota failure whose `Limit` is plan, window or daily | decided: "gobble's actions, no note (Recommended)" | `creditNote` gives "" for those limits, so `acpext.ErrorData.OutputLimitNote` is empty and the CLI prints no note; credits, rate and Kilo's 503 keep it (F15). This amends 0071-MADR D8 (d) (`0071-MADR-send-each-turn-the-models-output-cap-and-own-the-limit-policy.md:255`) and its L15 expectations (`:364`): 0071-MADR gets a dated pointer note to this row at build time. `acpext`'s comment follows (S2) | new `TestCreditNoteSkippedForPlanLimits_0085` (`acpserver`, the ErrorData), cases plan, window, daily, credits; new `TestLineShowsNoCreditNoteForPlanLimit_0085` (`internal/cli`). Red at the base: the note set | `creditOrRate` ignoring the limit |
| S35 | A marked provider whose next call succeeds: a turn of a session still on it, or a title | decided: "Clear on success + max lifetime (Recommended)" | the success clears the provider's mark at once, so the picker offers it again (F14) | new `TestQuotaMarkClearedBySuccess_0085` (`acpserver`). Red at the base: still marked | the clear dropped |
| S36 | A quota mark with no reset time | decided: as S35 | the mark lapses one hour after it was set, unless a success clears it first or a refusal sets it again. The bound is one hour because a stale mark hides a working provider and refuses a switch to it (F14), while a mark that lapses too soon costs one refused request each time it lapses; an hour holds that cost to one request an hour, and a lifted limit is offered again within an hour. A limit that lasts longer, such as a five-hour or weekly window that its error did not state, is marked again by its next refusal | new `TestQuotaMarkWithoutResetLapses_0085` (`acpserver`), on the agent's clock: marked at 59 minutes, offered at 60. Red at the base: marked at 60 | the bound removed |
| S37 | `--model` or `models info` with a plan session as `openai`'s credential, and a pattern that matches a listed slug and a static id | decided: "Resolve against the listing (Recommended)" | resolved against the kept listing of that kind and account (S17), else the run's live listing, bounded by the SDK's 10 s, before the static set: the listed slug wins | new `TestPickModelPlanSessionUsesListing_0085` (`internal/cli`), cases `--model` and `models info`. Red at the base: the static id | `offlineModels` used for a session again |
| S38 | `--model openai/<id>` with a plan session, the id in no listing | decided: as S37 | taken as an exact custom id, with no custom-id warning; the plan answers it as it will | new `TestPickModelPlanSessionExactCustomNoWarning_0085` (`internal/cli`). Red at the base: the warning | the warning kept for a session |
| S39 | `--model` or `models info` with an API key, a plan listing also kept on disk | decided | unchanged: the static set and Pi's rules; the plan listing is never consulted | `TestPickModelPlanSessionUsesListing_0085`, case `api-key` *(pass 3)*: the static id wins with a key | an API-key credential resolved against the kept plan listing |
| S40 | A nested `context_length_exceeded` stream error on `openai` | decided | `llm.ErrContextOverflow`, `ErrorKind` `context_overflow`, so the turn takes the overflow path (F18), not a retry | new `TestNestedContextOverflowIsOverflow_0085` (`llm/provider`); red at `v1.35.1`: kind `unavailable` | the `ErrContextOverflow` row removed from `sentinels` |
| S41 | A nested `insufficient_quota` stream error on `openai` with an API key | decided | `llm.ErrQuota` with `Limit` `credits` (F8), not retried | new `TestNestedInsufficientQuotaIsCredits_0085` (`llm/provider`); red at `v1.35.1`: kind `unavailable` | `insufficient_quota` removed from `creditsCodes` |
| S42 | S41 as a turn's failure | decided | the provider is marked `quota exhausted`, with no reset time, so S36's bound applies | new `TestNestedQuotaMarksProvider_0085` (`acpserver`). Red: S41's red | `markFailure` ignoring `llm.ErrQuota` |

Counts: 42 rows. 36 decided, of which S10, S21 and S23 have no new gobble test, as each states; 6 out of scope (S2, S19, S22, S24,
S29, S33). None open. Amendment 1 restated S12 to S17, S20 and S25 to S27, and added S31 to S42. Amendment 2 restated S2, S13, S31, S34
and S39, and added no row.

### Consequences

* Good, because a plan session's models are the plan's own on every surface, and a spent plan stops at once with OpenAI's words, the plan
  limit's line and what to do, with no phantom retries and no unrelated output-limit note.
* Good, because a quota mark no longer outlives the limit it marks, and a kept listing never crosses credentials or accounts.
* Neutral, because S6 has no gobble plant: the retry decision is the SDK's, and its red is the old pin.
* Bad, because a plan user whose listing fails with nothing kept has no menu until a listing succeeds, though `--model` with an exact id
  still works (S38).
* Bad, because a quota mark without a reset time may lapse while the limit is still spent, costing one refused request an hour (S36).
* Bad, because Phase 2 waits on 0076 P5e2's builder leaving `acpserver/`.

### Confirmation

The PLAN's gates: each decided row's test red first and green after, each plant caught, `go test -count=1 ./...` and `make pre-add-check`
through `run-heavy`, `make preflight` on this Mac, the Linux machine and the Windows laptop, `make race` on the Linux machine, never WSL,
`make check-records`, `make markdownlint`, a `code-reviewer` review with no blocker, and the owner's live verdicts.

## Pros and Cons of the Options

### A. Pin, tests, and gobble's own session-listing behaviour

* Good, because it ends every symptom the issue lists, including those gobble causes itself.
* Bad, because it touches `internal/cli` and `acpserver` beyond the pin.

### B. Pin and tests only

* Good, because it is one small phase.
* Bad, because a failed plan listing still offers the static menu, and `models list` and `--model` still reach the static ids (F2, F5, F16).

### C. Work around the SDK in gobble

* Bad, because it copies the SDK's parsing into gobble, and the nested error is read inside the SDK's stream reader, which gobble cannot
  reach.

## Decisions (ruled 2026-12-06)

The first draft's questions, kept as history. The rulings are in "Owner rulings"; each chose option 1.

### Q1. Should a ChatGPT plan session ever fall back to the static model menu?

1. **Never (Recommended).** Ruled, as "Never static; unusable + reason (Recommended)", widened to every surface by the review.
2. **Only when the session never listed.**
3. **Keep today's fallback for every credential; fix only the warning (Q2).**

### Q2. Should a degraded listing name its reason, to the user and in the ACP reply?

1. **Name it in gobble's words, never the provider's text (Recommended).** Ruled.
2. **In the log only.**
3. **Name it, and add it to ACP data.**

### Q3. Whose kept listing may a plan session see?

1. **Key it by provider and credential kind (Recommended).** Ruled with the account added: "Provider + kind + account (Recommended)".
2. **Delete `catalog/<id>.json` on each sign-in and sign-out of that provider.**
3. **Leave it.**

### Q4. Which actions does a quota failure offer, for OpenAI's plan and Grok?

1. **gobble's own words under the limit line (Recommended).** Ruled, with the credit-or-rate note dropped for plan, window and daily
   limits: "gobble's actions, no note (Recommended)".
2. **The provider's message alone.**
3. **Actions as ACP data.**

### Q5. What if the plan's limit is not spent when the owner runs the live check?

1. **Record "not reached" and complete (Recommended).** Ruled, with the credential and title checks added: "Assert plan; unspent = not
   reached (Recommended)".
2. **Hold the PLAN's completion until a run with the limit spent.**
3. **Drop the live quota step.**

## More Information

* go-llmprovider-sdk's 0100-MADR is the decision this adopts. The SDK record names this one as its follower: it pins `v1.35.2`, adds the
  boundary tests, decides gobble's menu for a failed session listing, and shows the error with actions for both providers.
* Its missing-cases review leaves a caller's `WithLastGood` listing from an API key, handed in for a plan session, to gobble's record. That
  is S17.
* Precedents: `0073-MADR-adopt-go-llmprovider-sdk-v1-34-0.md` (the impact table, S3's rule) and
  `0031-MADR-sdk-current-releases-and-adoption.md` (the adoption practice).
* The review's follow-ups, which are not rows here, are listed in the PLAN's "Follow-ups".
* Follow-up, not a row here: with the SDK's session key (its D6, SL25), `CachedLimits` could read a login's limits safely after a refresh,
  where 0066-MADR S19 reads the layers alone. That is a change of 0066's decision, not of this adoption.

*(2026-12-08, amendment 3, from Phase 2's code review. Two owner rulings, quoted, and the review's fixes. Rows are not rewritten; this
amendment governs where it differs.)*

* **Ruling A, S20 and S34:** "Key advice only for a sign-in (Recommended)". The action "Wait for the reset, or use an API key: gobble auth login <id>
  --method api-key" is offered only when the provider's credential is a signed-in session; a plan, window, daily, weekly or monthly limit reached with
  an API key, or on a provider with no sign-in (OpenCode, Gemini), gets no key advice. Credits keep "Add credits, or use another provider". Weekly and
  monthly limits get the plan wording and, like plan, window and daily, no credit-or-rate note. The credential check is in `acpserver` (`ProviderChoice.Source`
  is `auth.json: sign-in`) for the agent's reply, and `internal/cli` reads the same words for the line it prints.
* **Ruling B, existing tests:** "Ratify by amendment (Recommended)". MADR S3 is applied to four existing tests, each asserting what a row replaces:
  `TestModelChoiceFallsBack` (S14's warning text), `TestLineSessionOutputLimitNote_0071/with_note` (S20's action line under the limit line),
  `TestQuotaMarkLapses/credits` (S36: a quota with no reset lapses after an hour), and, from ruling A, `TestPromptQuotaData`'s weekly case (no note for a
  weekly limit).
* **Review fixes, no ruling:** (1) an empty pattern (`openai/`, `openai/:high`) is refused as not found, not resolved to the placeholder a plan session with
  no listing holds (S38: an id is taken as given, and "" is none). (2) A cancelled turn clears no mark. (3) `--model` or `--provider` naming another provider
  makes no call on openai's plan listing. (4) A success clears a mark only if its call began at or after the mark was set (S35). (5) A stale listing's
  warning has no reason, since the stale Listing carries no error: it reads "model listing failed; showing the models listed at HH:MM", S14's words minus
  `<reason>`. (6) 0049-PLAN gets a dated pointer note for S36. (7) S13's `errListedNone` is built as the exported `provider.ErrListedNone`, because
  `acpserver.StateOf` words it.
