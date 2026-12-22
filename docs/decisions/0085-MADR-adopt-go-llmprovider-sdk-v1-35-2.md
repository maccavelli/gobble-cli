---
status: accepted
date: 2026-12-22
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
  session (`docs/guides/choosing-a-model.md:176-177`). *(2026-12-22, PLAN step 3.0: ~~an environment key wins~~ wrong.
  `auth.Resolver.Credential` (`internal/auth/resolve.go:76-102` at `e33e8ad`) returns auth.json's entry before
  models.json's key and the variable; only the run's `--api-key` comes first. F21 holds, so step 3.0 is no stop.)*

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

## Amendment, 2026-12-22 (accepted 2026-12-22): Phase 3's script contract (S43 to S78)

*(2026-12-22, accepted. The owner ruled Q8, "Script Windows too", and then approved: "Approve; build after folding in
(Recommended)". S70 to S78 are added and S59's "POSIX only" is struck. No row is open. Phase 3 is approved in 0085-PLAN; the
build starts as a separate stream after 0089 P3 commits. The note below, "Proposed amendment ... not yet accepted", is the
history of the first draft.)*

*(Proposed amendment, 2026-12-22, ~~not yet accepted~~ since accepted. From the owner's request of 2026-12-22, quoted: "scope and spec priority item 2,
the docs cleanup and #20 P-3 script. draft the madr/plan for review and approval." Phases 1 and 2 are committed (`2d2b801`,
`4123aa1`); Phase 3, `scripts/check_plan_session.py` and the owner's live run, is not built. S25 to S27 decide what the script
judges, but not its exit codes, its timeouts, how it tells its own log records from another process's, what it does when the
listing fails before the prompt, or what a title cancelled at the run's end means. Read at `da376b9`, the facts below show four
places where S25 to S27, built as written, would judge wrongly. Rows S43 to S58 complete the contract; S50 (Q6) and S58 (Q7) are open. Nothing
above is rewritten; once accepted, these rows govern where they differ from S25 to S27. The record's status is unchanged; this
amendment is `proposed` until the owner rules Q6 and Q7 and accepts it.)*

*(2026-12-22, later: the owner ruled Q6 and Q7, quoted under "Owner rulings, 2026-12-22" below. S50 and S58 are decided.
By Q6 the prompt goes to `gobble acp` over standard input and output, not to print mode: S47 and S57 are superseded by
S60 and S64, S26's two CLI lines are read from the wire by S62, and S45, S51, S52 and S54 carry dated notes. S59 to S68
are added, from facts F30 to F35. No row is open. This amendment stays `proposed` until the owner accepts it.)*

### Facts read at `da376b9`, for Phase 3

* **F21. The sign-in's credential words carry a suffix, and a stored sign-in owns its provider.** `credentialWords` gives a
  stored sign-in "auth.json: sign-in" followed by the login's expiry words (`internal/cli/providerscmd.go:108-109`), so S25's
  "the credential 'auth.json: sign-in'" holds only as a prefix. The row is `statusRow`'s, where auth.json's entry owns its
  provider (`internal/cli/auth.go:601-631`). The listing's key is `knownKey`, which resolves through the same credential
  resolver (`internal/cli/credentials.go:146-167`; `internal/cli/models.go:328-329`), and the guide says an entry "owns it:
  gobble then reads nothing further for that provider" and that an OpenAI key "in the environment or in `models.json` is not
  used while that sign-in is stored" (`docs/guides/credentials.md:16`, `:348`). *(Corrected 2026-12-22 after the missing-case
  review: the first draft read F20, "an environment key wins over a stored sign-in", as true. F20 and the guide disagree; this
  amendment follows the guide and the code path above, and step 3.0 of the PLAN re-grounds `auth.Resolver.Credential`
  (`internal/auth/resolve.go`) before any build. If it shows F20 right, that is a stop, and F20 or the guide gets a dated
  correction by the owner's ruling.)*
* **F22. Print mode cancels the title at its end.** The title starts beside the turn (`acpserver/agent.go:1021-1022`) as a
  background request (`acpserver/title.go:142`). Print mode closes its session when the prompt ends (`internal/cli/print.go:185-189`);
  closing a session closes its title (`acpserver/agent.go:582`, `:589`, `:598`), which cancels it first and then waits
  (`acpserver/title.go:160-175`). A refusal that returns at once can end the run before the title's own refusal: its record then
  reads `outcome` `cancelled`, with no `kind` (`llm/provider/record.go:16-18`, `:159-168`).
* **F23. A successful call leaves no record at the default level.** A `model call` record is Info only when the call failed, was
  cancelled or was retried, and Debug otherwise (`llm/provider/record.go:114-118`); the log's default level is `info`
  (`internal/cli/root.go:21`). Its attributes are `session`, `provider`, `model`, `background`, `retries`, `outcome`, and on an
  error `kind`, `status` and `code` (`record.go:123-165`).
* **F24. The log is JSON lines in one rolling file.** `<state>/logs/gobble.log` (`internal/cli/main.go:516`), written by
  `slog.NewJSONHandler` (`internal/logging/logging.go:59`), rolled by rename at 10 MiB (`internal/logging/rolling.go:23`,
  `:119-128`). `<state>` is `gobble config path --json`'s `state` (`internal/cli/configpath.go:41`). Every gobble process of the
  user writes to it.
* **F25. The listing's record.** Its message begins "model listing failed", with `provider` and `kind` (`internal/cli/models.go:283`,
  `:292-294`, `:367`).
* **F26. `models list` has no JSON form.** Its table's header row is `provider model context max-out thinking images`
  (`internal/cli/modelscmd_test.go:60`; `modelscmd.go:441`), and `--provider` names one provider (`modelscmd.go:31`).
* **F27. The prompt's flags, and the retry notice's words.** `-p`, `--no-session`, `--no-tools`, `--no-context-files`, `--no-skills`,
  `--personality` and `--model` exist (`internal/cli/flags.go:14-58`); print mode declines every tool call
  (`internal/cli/print.go:169-171`). The retry notice is personality text: `boring`'s is "retrying: {cause} (attempt {attempt} of
  {max})" (`personality/builtin/boring/messages.md:16-18`), `dry`'s another (`dry/messages.md:20-21`), and a user's override file
  can replace either.
* **F28. What the title's eligibility reads.** The consent is `chatgpt_plan.background_use` in `auth status --json`'s
  `providers[].consents` (`internal/cli/auth.go:526`, `:588`; `internal/cli/statusplan_test.go:23`); `smallModel` comes from
  `gobble config get smallModel --json` (`internal/cli/config.go:29-33`). The plan's limit line is "Plan usage limit"
  (`internal/cli/limit.go:21`), and its action line, for a sign-in, "Wait for the reset, or use an API key: gobble auth login
  openai --method api-key" (`acpserver/outputlimit.go:296`; amendment 3, ruling A).
* **F29.** `.gitignore` ignores `tmp/` and `bin/`.

*(2026-12-22, for Q6's ruling, read at `da376b9`:)*

* **F30. `gobble acp`'s flags.** `ACPCmd` takes `--login`, `--device`, `--mode` and `ModelFlags` (`--provider`, `--model`,
  `--thinking`) (`internal/cli/acp.go:22-27`); it has no `--no-session`, `--no-tools`, `--no-context-files`, `--no-skills` or
  `--personality`. It serves until standard input closes or a signal arrives (`acp.go:29`).
* **F31. The title on the wire.** A title that succeeds names the session through `setNameLocked`, which appends the name and
  sends `acp.UpdateSessionTitle` (`acpserver/commands.go:621-628`; `acpserver/title.go:254`): a `session/update` whose update
  is `session_info_update` with the title. A title that fails sends nothing to the client: it leaves the Warn record "title:
  the session was not named" (`title.go:151-153`) and its `model call` record (F23).
* **F32. Retry notices reach an ACP client as `_gobble/retry`.** The notification's params are `acpext.RetryNotice`, with
  the session's id (`acpext/methods.go:56-58`; `acpserver/prompt.go:201`). The CLI's "(attempt N of M)" line (F27) is its
  rendering of that notification.
* **F33. A failed turn is the JSON-RPC error of `session/prompt`.** Its data is `acpext.ErrorData`, whose JSON members include
  `kind`, `limit`, `code`, `attempts`, `outputLimitNote`, `error` and `providerMessage` (`acpext/types.go:398-450`); its message
  is "Internal error: <the action>" for a plan limit under a sign-in (0085-PLAN Phase 2, deviation 2; amendment 3, ruling A).
  `error` and `providerMessage` hold the provider's text.
* **F34. Closing a session waits for its title.** `closeTitle` cancels the title and waits up to `closeWait`, 5 s
  (`acpserver/title.go:160-175`; `acpserver/agent.go:47`). `Initialize` makes no network call (`agent.go:643-645`).
* **F35. A session opened over ACP is saved.** "Its file is written with its first message" (`acpserver/agent.go:673-675`),
  under the session's working directory's key.

*(2026-12-22, from the delta review, read at `da376b9`:)*

* **F36. gobble's children are not in its process group.** `proctree.Prepare` starts a command in its own process group
  (`internal/proctree/tree_unix.go:16-21`), and is used for MCP servers (`mcpclient/proc.go:49`) and shell tools
  (`tool/builtin/shell.go:92`). gobble ends them itself: SIGTERM, `KillGrace` 3 s, SIGKILL, then `WaitDelay` 2 s
  (`internal/proctree/seams.go:18-19`). A signal to gobble's own group does not reach them.
* **F37. The session in records and capabilities.** Each `model call` record carries `session` (`llm/provider/record.go:124`),
  the ACP session's id. `initialize`'s answer advertises `session/close` as `agentCapabilities.sessionCapabilities.close`
  (`acpserver/agent.go:629-631`). F26's `models list` header is at `internal/cli/modelscmd.go:275`, not `:441` *(a correction
  of F26's line, 2026-12-22)*.

*(2026-12-22, for Q8's ruling, read at `da376b9`:)*

* **F38. This script has no pseudo-terminal.** S59 and S60 speak JSON-RPC to `gobble acp` over standard input and output pipes;
  the other six commands are one-shot. The pseudo-terminal of 0091-MADR S38 belongs to that record's `check_permission_prompt.py`,
  for the terminal-mode steps; so nothing here is POSIX-bound but the process-group calls of S59 and S67.
* **F39. On Windows gobble ends its tree with a Job object.** `proctree.Prepare` needs nothing on Windows; `Attach` puts a
  started process in a new kill-on-close Job object, and `Kill` terminates it (`internal/proctree/tree_windows.go:17`,
  `:21`, `:33-60`, `:69-73`). A gobble process that ends hard closes its jobs' handles, which ends its MCP servers and tool
  runs. There is no SIGTERM, so no ladder of gobble's own runs on a hard end.
* **F40. Windows paths.** On Windows gobble's configuration is under `%APPDATA%\gobble` and its data, state and cache under
  `%LOCALAPPDATA%\gobble\{data,state,cache}`, and XDG is ignored (`internal/appdirs/dirs.go:45-46`, `:112`). `<state>` in F24 is
  therefore `%LOCALAPPDATA%\gobble\state`, and the log `%LOCALAPPDATA%\gobble\state\logs\gobble.log`.

### State table, Phase 3 (S43 to S78)

"The fake" is the self-test's stand-in `gobble`, a Python script written to a temporary directory with canned outputs, a canned
log and a record of the argument lists it was given. A plant is one change to `scripts/check_plan_session.py` on a scratch
clone, caught by its own self-test case.

| Row | Condition | Status | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- | :--- |
| S43 | `OPENAI_API_KEY` is present in the script's environment *(restated 2026-12-22 after the review; F21)* | decided | not a refusal: a stored sign-in owns `openai` (F21), and S44 judges the credential that serves it. The result records `openaiKeyInEnv: true`; only the name's presence is read, never its value. Step 3.0 finding F20 right is a stop (F21) | `--self-test` case `env-key-set`: the run proceeds, the field is true, the value of the fake's variable is absent from the result | the value written to the result |
| S44 | `providers --json` gives `openai` a `credential` | decided | proceeds only when it begins with "auth.json: sign-in" (F21); otherwise `not run`, the credential's words recorded (they hold no secret), exit 2. This restates S25's first sentence | cases `plan` (a suffix after the words: proceeds) and `env-key` (`env: OPENAI_API_KEY`: `not run`) | the test made an equality |
| S45 | Order, and a failed listing | decided | `providers --json`, `auth status --json`, `config get smallModel --json`, `config path --json`, then the listing (`providers --check --json`, `models list --provider openai`), then the prompt. A listing verdict `fail`, or no `openai` row, ends the run before the prompt: quota and title `not run`, exit 1. *(Q6, 2026-12-22: "the prompt" is S60's `gobble acp` session; the order is unchanged. Review, 2026-12-22: every command runs with S59's temporary directory as its working directory, so `config get smallModel` reads no project's `.gobble/settings.yaml`, as `gobble acp` reads only the global file, F30)* | case `listing-fail`: the fake was given no prompt and no `acp` | the prompt run after a failed listing |
| S46 | The prompt's model | decided | the first data row of `models list --provider openai` whose first column is `openai`. A header row other than F26's: `inconclusive`, exit 2 | cases `plan`; `header-changed` | the header not checked |
| S47 | The prompt | ~~decided~~ superseded by S59 and S60 (Q6, 2026-12-22) | ~~one argument list: `<gobble> -p --no-session --no-tools --no-context-files --no-skills --personality boring --model openai/<model> "Reply with the single word: ok"`, stdin closed, no shell~~ | ~~case `plan`: the fake recorded exactly that list~~ | ~~`--personality boring` dropped~~ |
| S48 | The log's window | decided | before the first command, the script records the log file's size and identity (device and inode); it reads only the bytes after that offset. A file absent at the start (a fresh state directory) is offset 0, its identity taken when it first appears *(review, 2026-12-22)*. A changed identity or a smaller size at the end (a roll, F24): every log-based verdict `inconclusive`, exit 2, "run again". A line that is not JSON is skipped and counted | cases `log-rolled`, `log-junk-line`, `log-absent` | the identity check removed; an absent file read as `inconclusive` |
| S49 | Whose records | decided | the prompt's: message `model call`, `provider` `openai`, `model` the chosen one, `background` false. The title's: `background` true, `provider` and `model` those of `smallModel`. A listing record: message beginning "model listing failed" with `provider` `openai` (F25). More than one record that matches the prompt's, from another gobble process: `inconclusive`, exit 2. The kit asks the owner to close other gobble sessions first. *(Review, 2026-12-22: over ACP the prompt's and the title's records also match on `session`, the ACP session's id (F37), so another process's records are not counted)* | cases `two-prompt-records`, `title-record`; `title-other-session` (S63) | a second matching record accepted; the `session` match removed |
| S50 | The title's record reads `outcome` `cancelled` (F22), or no title record appears while the title is eligible | decided: "Drive gobble acp" (Q6, 2026-12-22) | the script speaks ACP to `gobble acp` (S59 to S61) and keeps the session open after the prompt's answer until the title's outcome or a bound (S63), so print mode's close no longer cancels the title. A `cancelled` title record can then come only from the script's own close after S63's bound; it is counted, never judged | S63's cases | S63's plants |
| S51 | The plan's limit is not spent (S27) | decided | the prompt exits 0 and no failed prompt record appears: quota `not reached`; the title `not reached`, since a successful call leaves no record at `info` (F23). *(Q6, 2026-12-22: over ACP the prompt "exits 0" is `session/prompt` answered with a `stopReason`, and the title's `not reached` needs its `session_info_update` seen, S63)* | case `unspent` | the title judged `pass` with no record |
| S52 | A command that does not end | decided | each gobble command at most 120 s, the prompt 300 s; past it the process is killed, the run's verdicts `inconclusive`, exit 2. *(Q6, 2026-12-22: the ACP waits are S61's, and "killed" is S67's group kill)* | case `timeout`: the fake sleeps | the timeout removed (the case then hangs to the self-test's own bound and fails) |
| S53 | Exit codes | decided | 0: listing `pass`, quota `pass` or `not reached`, title `pass`, `not eligible`, `not reached` ~~or S50's outcome~~ *(review, 2026-12-22: S63 gives no other passing value)*. 1: any verdict `fail`. 2: `not run`, `inconclusive`, a missing binary, a usage error. `--self-test`: one `FAIL <case>: <why>` line per failed case, the run going on; exit 1 if any failed, else 0. *(Phase 3 pass 2, 2026-12-22, after the code review: an error the script does not expect, for example the log renamed between a read's stat and its open, no longer ends the run exit 1 with no result. On the main thread, or on the log's tail thread, whose error ends the wait as a fault, every verdict not yet given is `inconclusive`, named by the error's type alone, never its text (S54); at the run's last read of the log, where a roll can then not be ruled out, every log-based verdict is `inconclusive` as S48's roll. Exit 2, the result written)* | case `exit-codes`; *(pass 2)* `unexpected-error`, three legs: the main thread's read, the tail's, the last read | every exit collapsed to 0; *(pass 2)* each of the three catches removed |
| S54 | What the script reads and writes | decided | reads: the presence of `OPENAI_API_KEY`; the six commands' standard output and error; the log's new bytes. It never opens `auth.json`, a keychain, `settings.yaml` or anything under the configuration directory, and passes no credential. Raw output stays in memory. It writes one file, `tmp/live-0085/plan-session.json` under the repository root (the script's parent's parent; F29), holding only S25 and S26's allowlisted fields, the verdicts and their reasons; never the state path or any path under a home directory. It prints the result's path and the verdicts. *(Q6, 2026-12-22: it also reads `gobble acp`'s standard output, the JSON-RPC stream, in memory, and its standard error into a buffer of at most 64 KiB that is never written; from the wire it keeps only S62's and S63's allowlisted fields, never an error's `message`, `error` or `providerMessage`)* | case `marker`: a marker string in the fake's standard error, standard output, log and ACP error data is absent from the result; case `no-paths`: the fake's state path is absent | one raw standard-error line copied into the result; the ACP error's `providerMessage` copied |
| S55 | Who runs what | decided | an agent runs only `--self-test` and builds `bin/gobble`; it never runs the binary or the script without `--self-test`, and judges S25 to S27 only from the owner's result file | review of the PLAN's execution record | none |
| S56 | Issue #20 | decided | after the owner's verdicts, the agent drafts a closing comment, verdict words and commits only, into `tmp/live-0085/issue-20-comment.md`, and runs the denyscan and the disclosure guard's redact dry run on it by path (`tmp/` is outside the changed-file scans). The owner posts it and closes #20, or says so in that turn for the agent to run `gh issue comment 20 --body-file …` and `gh issue close 20`. A listing `fail` or a quota `fail` keeps #20 open | the owner's step | none |
| S57 | The retry notice (S26) | ~~decided~~ superseded by S64 (Q6, 2026-12-22) | ~~quota `pass` needs both: the prompt record's `retries` 0, and no line on standard error matching `\(attempt \d+ of \d+\)` (boring's words, F27). Either one alone is a `fail`, its reason naming which~~ | ~~cases `quota`, `quota-retried`, `quota-notice-only`~~ | ~~the standard-error test removed~~ |
| S58 | *(review, 2026-12-22)* S25's "no id the plan did not list": nothing the script can read names the plan's own list apart from the listing it is judging | decided: "Strike it; S15's test pins it (Recommended)" (Q7, 2026-12-22) | S25's clause "and no id the plan did not list" is struck from the live check: the listing verdict is `providers --check --json`'s `live` and S49's listing record alone, and the result keeps the count and ids of `openai`'s rows without judging them. A static id among a plan session's rows is pinned by S15's committed test, `TestModelsListPlanSessionShowsOnlyThePlan_0085` (`internal/cli/plansession_0085_test.go`), and its Phase 2 plant, `S15-known-models-listed-for-session` | S15's test; case `plan` asserts the listing verdict ignores the ids | none new (S15's plant) |

**Owner rulings, 2026-12-22** (relayed by the coordinator; each quoted exactly)

| Question | Ruling, quoted | What it decides | Rows |
| :--- | :--- | :--- | :--- |
| Q8 | "Script Windows too" | the script also runs natively on Windows: the same ACP client over pipes (no pseudo-terminal, F38), a Job object for the process tree, Windows-specific rows for interrupts, paths, CRLF and the console sign-in; its tests and plants run on the Windows laptop | S70 to S78; S59's "POSIX only" struck; S67 noted |
| Acceptance | "Approve; build after folding in (Recommended)" | the amendment accepted and Phase 3 approved; the build starts as a separate stream after 0089 P3 commits | the status words; 0085-PLAN |
| Q6 | "Drive gobble acp" | The script speaks JSON-RPC to `gobble acp` over standard input and output and waits, with a bound, for the session's title, so #20's title field is judged live. The client is the minimum that does that; extra cases each have a test against a fake `gobble acp` and a plant; standard library only, no new dependency | S50, S59 to S68; S47 and S57 superseded; S45, S51, S52, S54 noted |
| Q7 | "Strike it; S15's test pins it (Recommended)" | S25's "no id the plan did not list" leaves the live check; S15's test pins it | S58 |

**The ACP client** (Q6). "The fake" is also a stand-in `gobble acp`: the same Python script, which in `acp` mode reads
JSON-RPC lines on its standard input and answers from the case's scenario. Bounds in the self-test are scaled down by an
internal parameter of the self-test, never by a command-line flag.

| Row | Condition | Status | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- | :--- |
| S59 | The ACP process | decided | one argument list, `<gobble> acp --model openai/<model>`, `<model>` S46's; no shell; standard input and output pipes; standard error drained into S54's buffer by a thread, so a full pipe never blocks gobble; the working directory a fresh temporary directory the script makes and removes; the environment inherited unchanged; on POSIX the leader of a new session (S67). ~~On Windows the script runs nothing and ends `not run`, "POSIX only", exit 2: the live check is run on this macOS machine~~ *(Q8, 2026-12-22: struck. On Windows the process is started by S71 and ended by S72 and S73; the script runs natively on macOS, Linux and Windows, S70)* | case `acp-methods`: the fake recorded exactly that list | `--model` dropped from the list |
| S60 | The client's methods, in order | decided | `initialize` with `protocolVersion` 1 and `clientCapabilities` `{fs: {readTextFile: false, writeTextFile: false}, terminal: false}`; an answer whose `protocolVersion` is not 1 is S66's fault. `session/new` with `cwd` S59's directory and `mcpServers` `[]`. `session/prompt` with that `sessionId` and one text block, "Reply with the single word: ok". Then S63's wait. Then `session/close` with the `sessionId`, only when `initialize`'s answer advertises it ~~(F34; step 3.0 reads where)~~ *(review, 2026-12-22: `agentCapabilities.sessionCapabilities.close`, F37)*, and standard input closed. Request ids are integers from 1; an answer is matched by its id; an answer with an unknown id is counted and dropped. The client sends nothing else. *(review, 2026-12-22)* Framing: one JSON object per line; a message with `method` and `id` is a request from the agent (S65), with `method` and no `id` a notification, with `id` and no `method` an answer; an answer to the agent's request echoes its `id` exactly as given, string or number | case `acp-methods`: the fake recorded the four methods in order, `session/close` after the title's record; `acp-agent-requests` (S65) sends one request with a string id | `session/close` sent before S63's wait; an agent request's id answered as a number |
| S61 | Bounded waits | decided | `initialize` 30 s; `session/new` 60 s (it may start the owner's MCP servers and a listing); `session/prompt` 300 s (S52's prompt bound); the title 60 s after the prompt's answer (S63); ~~`session/close` 10 s; the process's exit after standard input closes 10 s, twice gobble's `closeWait` (F34)~~ *(review, 2026-12-22)* `session/close` 20 s and the process's exit after standard input closes 20 s, above gobble's own close: `closeWait` 5 s for the title (F34) plus the MCP ladder's `KillGrace` 3 s and `WaitDelay` 2 s (F36). Each wait is one blocking read of a queue with a timeout, never a polling loop. Past any bound, every verdict not yet given is `inconclusive`, exit 2, and S67's cleanup runs | case `title-never` (S63) runs into the title's bound; case `timeout` (S52) restated: the fake answers no `session/prompt` | the `session/prompt` bound removed: case `timeout` reaches the self-test's own bound and FAILs |
| S62 | The prompt's outcome, read from the wire | decided | an error answer to `session/prompt` is the refusal: quota's wire checks pass when `error.data.kind` is `quota`, `limit` is `plan`, `attempts` is absent or 1, `outputLimitNote` is absent (S34), and the error's message holds "Wait for the reset, or use an API key" (F28, F33). These replace S26's "Plan usage limit" line and action line, which are the CLI's rendering of the same data. Another kind, a limit other than `plan`, `attempts` above 1, a note, or no action words: quota `fail`, the reason naming which. An answer with a `stopReason`: the plan answered, S51. The result keeps `kind`, `limit`, `code`, `attempts`, whether a note was set and whether the action words were present; never `message`, `error` or `providerMessage` (S54) | case `quota` (restated over ACP); case `quota-no-action`: no action words, `fail`. *(Phase 3 pass 2, 2026-12-22, after the code review: each leg of `quota` also asserts the reason, which names that leg's check and no other)* | the action-words test removed; the note test removed; *(Phase 3 pass 2)* a reason naming the wrong check |
| S63 | The title's outcome (S50) | decided | only when the title is eligible (S26); else no wait, `not eligible`. The title runs beside the turn (F22), so an event seen at any time after `session/prompt` is sent counts *(review, 2026-12-22)* *(Phase 3 pass 2, 2026-12-22, after the code review: every read of S48's window during the session puts its records on the wait's queue, whichever thread reads, so a record the quota judge reads after the answer is seen too)*. After the prompt's answer, if none has been seen, the script waits, S61's 60 s, for the first of: (a) a `session/update` for the session whose update is `session_info_update` with a `title` (F31); (b) a `model call` record in S48's window whose `session` is the ACP session's id (F37), with `background` true and `smallModel`'s provider and model (S49), whose `outcome` is ~~not `cancelled`~~ `error` *(2026-12-22, the owner: "Only outcome=error is a failure (Recommended)". A record whose `outcome` is `done`, a call that succeeded, after a retry or not, which gobble logs at Info when it retried (`llm/provider/record.go:116`), is counted in the result as `doneRecords` and never judged, and the wait goes on for the event that follows it; `cancelled` stays S50's count)*; (c) *(review, 2026-12-22)* the Warn record "title: the session was not named" whose `session` is that id (F31): `inconclusive`, "the title was not named" (a cut, empty or unwritten title, after a call that succeeded and so left no Info record, F23), its error text never kept. With the plan spent: (b) with `kind` `quota` and `retries` 0 is `pass`; (b) with another kind or `retries` above 0 is `fail`; (a) is `inconclusive`, "the title was answered while the prompt was refused". With the plan answering (S51): (a) is `not reached`; (b) is `fail`, its kind named. Neither within the bound: `fail`, "no title answer within 60 s", since a slow title is #20's symptom; the refusal is the script's, not a waiver. *(Phase 3 pass 3, 2026-12-22, the owner: "Inconclusive; fix minors, commit (Recommended)". With the plan spent and the title's call having logged only `done` records, a call that succeeded after a retry, so that the refusal the row looks for can no longer come, the bound ends `inconclusive`, "the title's call only succeeded, after a retry, and no refusal came within 60 s", exit 2, not `fail`. With the plan answering, the same silence stays `fail`, since a slow title is #20's symptom.)* | cases `title-refused` (pass), `title-never` (`fail`, the bound reached), `unspent` (restated: the update, `not reached`), `title-not-eligible` (restated: the fake saw `session/close` with no wait); *(review, 2026-12-22)* `title-before-answer` (the update sent before the prompt's answer: `not reached`, no wait), `title-not-named` (only the Warn record: `inconclusive`), `title-other-session` (a matching record with another `session`: ignored, so `title-never`); *(Phase 3 pass 2, 2026-12-22)* `title-record-before-answer` (the refusal record written before the prompt's answer, read once by the tail during the prompt and once, with a tail interval above the bound, by the quota judge's read: `pass` each), `title-done-after-retry` (a `done` record with `retries` 1, then the refusal record: `pass`; with the plan answering, then the update: `not reached`); *(Phase 3 pass 3, 2026-12-22)* `title-done-only` (only a `done` record with `retries` 1: spent, `inconclusive`, exit 2, `doneRecords` 1; answering, `fail`, exit 1) | the wait removed, the session closed at the prompt's answer: `title-refused` then reads no record and FAILs; the bound removed: `title-never` reaches the self-test's own bound and FAILs; *(review)* events before the answer dropped; outcome (c) removed; the `session` match removed; *(Phase 3 pass 2, 2026-12-22)* events before the answer dropped now records too, the quota judge's read not queued, a `done` record judged; *(pass 3)* the done-only title judged `fail` or answered `inconclusive` (two plants) |
| S64 | The retry notice (supersedes S57) | decided | quota `pass` needs both: the prompt record's `retries` 0, and no `_gobble/retry` notification whose `sessionId` is the session's between `session/prompt` and its answer (F32). Either one alone is a `fail`, its reason naming which. The notice is read as data, so no personality's words are needed | cases `quota`, `quota-retried`, `quota-notice-only` (restated: the fake sends one `_gobble/retry` and the record says `retries` 0) | the notification test removed |
| S65 | A request from the agent | decided | `session/request_permission` is answered `{"outcome": {"outcome": "cancelled"}}`: nothing is ever allowed. Any other request (`fs/*`, `terminal/*`, an extension method) is answered with JSON-RPC error -32601. A notification that is neither S63's nor S64's is counted and dropped | case `acp-agent-requests`: the fake sends a permission request and an `fs/read_text_file` request before answering the prompt, and answers the prompt only after both replies arrive | requests left unanswered: the case reaches its bound and FAILs |
| S66 | A fault on the wire | decided | a standard-output line that is not JSON, or a message whose `jsonrpc` is not "2.0"; an `initialize` answer whose `protocolVersion` is not 1; an error answer to `initialize` or `session/new`; gobble's standard output ending before the prompt's answer. Every verdict not yet given: `inconclusive`, exit 2, the reason naming the fault and, for an error answer, its `code` alone | case `acp-fault`, three inputs: a junk line, an early exit, a `session/new` error | the junk line skipped; the early end read as the prompt's answer |
| S67 | Ending the process tree, on every exit path, **on POSIX** *(restated 2026-12-22 after the delta review: gobble's MCP servers and shell tools are not in its process group, F36; Q8, 2026-12-22: Windows is S72 and S73)* | decided | every child the script starts, the S45 commands and `gobble acp`, is the leader of a new session (`start_new_session=True`). One `finally` path ends `gobble acp`: S60's close and standard input's close under S61's bounds. If it is still running: a snapshot of its descendants, `ps -A -o pid=,ppid=,pgid=` as an argument list, walked from the leader's pid to every descendant's process group; then SIGTERM to the leader alone, so gobble's own ladder ends its MCP servers and tool runs (F36), 15 s, then SIGKILL to the leader's group, and `wait`, so the leader is reaped. Then each process group the snapshot found, other than the leader's, that still exists (`os.killpg(pgid, 0)`): SIGTERM, 3 s, SIGKILL. A one-shot command past its bound gets the same sequence. SIGINT and SIGTERM to the script raise into that path; the run then ends exit 2, every verdict not given `inconclusive` "interrupted", and the result is written. *(Phase 3 pass 2, 2026-12-22, after the code review: once the ending has begun, a further SIGINT or SIGTERM, and on Windows SIGBREAK, is ignored until the result is written, so a second Ctrl-C cannot leave the tree running; *(Phase 3 pass 3, 2026-12-22, after the delta review: the handler itself sets `ending` before it raises, so no second interrupt lands between the first one's raise and the `finally` that begins the ending; and an outer `except (Interrupted, KeyboardInterrupt)` around the clauses catches an interrupt raised inside one of them, so the ending, which has run in the `finally`, is followed by the result's write, not by an escape)*; the script installs its own SIGINT handler for that, which also makes SIGINT raise when the shell started it ignored)* The temporary directory is removed last | case `acp-tree-cleanup`: the fake starts a grandchild that calls `os.setpgid(0, 0)`, as `proctree.Prepare` does, and ignores SIGTERM and standard input's close, and the fake itself ignores SIGTERM; after the run the leader's group and the grandchild's group are both gone (`os.killpg(pgid, 0)` raises `ProcessLookupError`); case `acp-signal`: the self-test sends the script SIGTERM during the title's wait: exit 2, both groups gone, the result file present; *(pass 2)* `acp-double-sigint`: SIGINT during the title's wait, a second SIGINT 1 s later, inside the ending: exit 2, the result written, every group gone; *(pass 3)* `acp-except-clause-sigint`: leg `second`, a second SIGINT inside a stalled `except` clause is ignored; leg `inside`, a SIGINT inside the clause of an `Inconclusive` still reaches the ending and the result | `proc.kill()` in place of the leader's sequence; the descendant sweep removed: the grandchild's group survives; the SIGTERM handler removed: no result file; *(pass 2)* a second SIGINT not ignored: no result file, the tree left; *(pass 3)* the handler's `ending = True` removed; the outer `except` narrowed so it no longer catches the interrupt |
| S68 | The session the ACP run saves (F35) | decided | `gobble acp` writes a session file with the prompt and, if it comes, the title, under the temporary directory's key in the owner's sessions directory. The script reads and deletes nothing there (S54); the kit says so (PLAN step 3.5). One small session per run is the cost of driving the real agent | review of the kit | none |
| S69 | *(review, 2026-12-22)* The self-test never reaches a real gobble | decided | under `--self-test` every case passes the fake as `--gobble`; the script refuses any executable outside the self-test's temporary directory (`FAIL <case>: not the fake`), and sets `GOBBLE_HOME` to a temporary directory in every child's environment, so a regression cannot run the agent-built `bin/gobble` live or touch the owner's state (S55) | case `self-test-guard`: a case given `bin/gobble`'s path is refused before any process starts | the guard removed |

**The Windows path** (Q8, 2026-12-22: "Script Windows too"). "The Windows laptop" is the native Windows host that
`run-on-host --need windows` picks; never WSL. A Windows plant is one change to the script, caught by its own case on that host.
The ACP client of S60 to S66 is the same code on every platform; only the rows below differ by platform.

| Row | Condition | Status | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- | :--- |
| S70 | Where the script runs, and what it needs | decided: "Script Windows too" (Q8) | natively on macOS, Linux and Windows, with Python 3.12 or later (`python` or `py -3` on Windows); standard library only, no new dependency. No pseudo-terminal is used anywhere in it (F38), so nothing needs a Windows pseudo-console. On Windows `--gobble` defaults to `bin\gobble.exe`, and a `--gobble` path with no suffix gains `.exe` when that file exists. An older Python: exit 2, "needs Python 3.12", before any process starts. The live check is no longer tied to this macOS machine; the owner runs it where the plan sign-in is | case `python-version` (a fake `sys.version_info` below 3.12: exit 2, no process started); every case of S43 to S69 runs unchanged on the Windows laptop | the version test removed; the `.exe` default dropped |
| S71 | Starting a process on Windows | decided | every child, the S45 commands and `gobble acp`, is started with `creationflags=subprocess.CREATE_NEW_PROCESS_GROUP`, an argument list, no shell, in place of POSIX's `start_new_session=True`. The child thereby has Ctrl-C disabled and no longer receives a console Ctrl-Break aimed at the script's group, so the script alone decides how it ends (S73). Standard input and output are binary pipes (S76); a one-shot command's standard input is `subprocess.DEVNULL` (S77) | case `acp-new-group`: the self-test starts the script as a child in a group of its own and sends it `CTRL_BREAK_EVENT`; the fake `gobble acp` installs a `SIGBREAK` handler that writes a marker file; after the run the marker is absent | `CREATE_NEW_PROCESS_GROUP` dropped: the fake receives the break and the marker is present |
| S72 | Ending the process tree on Windows, on every exit path *(Q8)* | decided: **a Job object through `ctypes` from the standard library**, with `taskkill /T /F` only as the fallback | one Job object per script run: `CreateJobObjectW`, `SetInformationJobObject` with `JobObjectExtendedLimitInformation` and `JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE`, and `AssignProcessToJobObject` for each child directly after `Popen` returns and before the script sends it any byte, so no descendant exists yet to escape it. One `finally` path ends `gobble acp`: S60's close and standard input's close under S61's bounds; if it is still running, `Popen.terminate()` (Windows' `TerminateProcess`: there is no SIGTERM and no ladder, F39), 15 s, then `TerminateJobObject` and the job handle closed, which ends every process still in the job; then the leader is reaped; then the temporary directory is removed, after the job is gone *(Phase 3 pass 3, 2026-12-22: and after the job's processes are gone, see the note below)*, since a held directory fails removal on Windows, and a removal that still fails is recorded `tempDirKept: true`, never an error. *(Phase 3 pass 3, 2026-12-22, owner ruling quoted: "Wait for the job's processes, keep the check (Recommended)". The self-test's `acp-double-break-win` found the run's working directory still present on one Windows laptop, a grandchild having held it when the removal ran, after the job's kill. Fix: after `TerminateJobObject` the script waits, for at most 10 s (`Bounds.job`, S61's family of bounds), until `QueryInformationJobObject` reports no active process in the job, and only then closes the handle. Measured, that count read 0 at once, so the wait alone did not free the directory: a process the job has ended releases its directory handle a moment later. The removal is therefore also tried again every 0.1 s for a bound of its own, also 10 s, on Windows only (POSIX tries once, as before); *(pass 4, 2026-12-22: the wait and the retry each have the 10 s, so the job's wait and the removal's retry together can take 20 s, not 10 s; the two are not made to share one deadline, because the retry is what absorbs the late release of the handle, and a wait that had used up a shared bound would leave it none)* only a removal that fails for that whole bound is `tempDirKept: true`. The case's `cwd` assertion is kept as written.)* *(Phase 3 pass 4, 2026-12-22, owner ruling quoted: "Pass 4: add the hook and tests (Recommended)". The wait was untested: the retry hides any lag under 10 s, so no host could catch it removed, and pass 3's claim that it was "equivalent as measured" is struck. `Job.active()` reads 0 when its query fails: nothing more can be learned, a count read as busy would only run the wait out its bound for nothing, and the removal's retry still covers a handle released late. A test-only seam, reachable only through the self-test's `hooks=` (`job_busy`, `job_query_fails`, `job_trace`), holds the count above 0 for N polls and notes each step of the job; on POSIX it gives the run a stand-in job, so the wait is tested there too. The first Windows run of the new cases found why the count had "read 0 at once": **the query itself failed**, `QueryInformationJobObject` returning `ERROR_BAD_LENGTH` (24) because the script's `JOBOBJECT_BASIC_ACCOUNTING_INFORMATION` lacked its two `ThisPeriodTotal*Time` fields (32 bytes, not 48). So pass 3's wait had never run on Windows, and the pass-3 note "measured, that count read 0" is struck: it was a failed query, not a count. Fixed in pass 4; with the full structure the count reads 1 with a process in the job and 0 right after `TerminateJobObject`; the retry stays as ruled, and whether it is still needed with a working wait was not measured. Plant: a field dropped, caught by `job-wait` on Windows.)* If creating or assigning the job fails (for example a job that forbids nesting): `taskkill /T /F /PID <pid>` as an argument list, the result recording `treeCleanup: "taskkill"`; if that also fails, the verdicts not yet given are `inconclusive` "tree not ended", exit 2. The reason for the job over `taskkill`: it also ends a descendant whose parent already died, and it ends the whole tree when the script itself is killed (S73), where `taskkill` needs a living script | cases `acp-tree-cleanup-win`: the fake's grandchild is started with `CREATE_NEW_PROCESS_GROUP` and ignores `SIGBREAK` and the end of standard input; after the run neither the fake nor the grandchild is in `tasklist /FI "PID eq <pid>" /NH`; `job-fallback`: the self-test makes job creation fail through a seam, and the same assertion holds through `taskkill`, `treeCleanup` being `taskkill`; *(pass 4)* `job-wait` (the count held above 0 for 3 polls: the handle closes, and the removal starts, only after the count read 0), `job-wait-bounded` (the count held above 0 always: the wait gives up at its bound, the result is written), `job-query-fails` (a failed query reads 0: the wait ends at once); all three on every platform | the job's kill-on-close flag removed; `Popen.terminate()` alone with no job step; the `taskkill` fallback's `/T` dropped; *(pass 3)* the bounded wait for the job's processes removed; the removal's retry removed; *(pass 4)* the wait removed (`job-wait`, on both platforms); the wait's deadline removed (`job-wait-bounded`); a failed query read as busy (`job-query-fails`) |
| S73 | Interrupts and abrupt ends on Windows, on every exit path including Ctrl-C *(Q8)* | decided | Ctrl-C raises `KeyboardInterrupt`, and Ctrl-Break and the self-test's `CTRL_BREAK_EVENT` raise a `SIGBREAK` handler's exception; both, and a `SIGTERM` handler, go into S72's `finally`, and the run then ends exit 2, every verdict not yet given `inconclusive` "interrupted", the result written, as S67 says for POSIX. The script's console being closed, or the script killed outright (`TerminateProcess`), runs no Python code; the job's kill-on-close then ends `gobble acp` and every descendant when the script's last job handle closes, and no result file is written, which the kit says | cases `acp-signal-win` (`CTRL_BREAK_EVENT` during the title's wait: exit 2, the result file present, the fake and grandchild gone); `acp-interrupt-win` (`_thread.interrupt_main()` from a timer thread during the wait: the same); `acp-hard-kill-win` (the self-test calls `TerminateProcess` on the script during the wait: the fake and grandchild are gone within 15 s, no result file) | the `SIGBREAK` handler removed: no result file; the `KeyboardInterrupt` path not routed into the `finally`; *(Phase 3 pass 3, 2026-12-22: the handler's `ending` set before the raise removed; and the case `acp-double-break-win` added, a second Ctrl-Break 1.0 s after the first, inside the ending, which still ends exit 2 with the result written, the tree gone and the working directory removed; its plants are the second interrupt not ignored and S72's wait and retry removed; *pass 4, 2026-12-22: the plant `S67-handler-ending-not-set` of the POSIX case `acp-except-clause-sigint` is the one that covers the handler's `self.ending = True`, a line both platforms share; `acp-double-break-win` cannot catch it, because on Windows the second break lands inside the ending, where `run()`'s `finally` has already set `ending`*)*; the kill-on-close flag removed: `acp-hard-kill-win` leaves the fake running |
| S74 | Paths on Windows *(Q8)* | decided | every path is a `pathlib.Path`, never split or joined as text on `/`. The script's temporary directory is under `tempfile.gettempdir()` (`%TEMP%`). It reads no `%APPDATA%` or `%LOCALAPPDATA%` itself: `<state>` is `config path --json`'s `state`, parsed as JSON (so its backslashes and spaces arrive whole), the log being `<state>\logs\gobble.log` (F40). The result file is `tmp\live-0085\plan-session.json` under the repository root, created with `parents=True`. No path under `%LOCALAPPDATA%`, `%APPDATA%` or `%USERPROFILE%` enters the result (S54). S69's refusal compares paths with `os.path.normcase` and `Path.resolve()`, so a case difference or a short name does not defeat it | cases `windows-paths` (the fake's `config path --json` gives `C:\Users\<user>\AppData\Local\gobble\state`, where `<user>` is a user name holding a space; the script reads the log there; the result holds no part of it); `self-test-guard` with a differently-cased path to `bin\gobble.exe`: refused | the path split on `/`; the guard compared without `normcase` *(2026-12-22, the owner: "Record it as equivalent (Recommended)". This plant is equivalent on Windows: `Path.resolve()` already returns an existing path's on-disk case, so with `normcase` removed the swapped-case fake still matches and `bin\gobble.exe` is still refused. The Windows laptop's plant run: `S74-guard-without-normcase`, "nothing failed", 12 of 13 caught; PLAN Phase 3, pass 1)* |
| S75 | Reading the log on Windows *(Q8)* | decided | S48's window is kept, with each read opening the file, reading the new bytes in binary, and closing it, so no handle is held between reads (Go opens the log without delete sharing, so a held handle would stop gobble's roll by rename, F24). The identity is `st_dev` and `st_ino` from `os.stat`, which Python 3.12 fills from the file index on NTFS; an identity that reads zero is compared by size alone, and the result records `identityUnavailable: true` | case `log-no-held-handle`: the fake renames the log between the prompt and the title's wait, and the rename must succeed (a held handle fails it on Windows); case `log-identity-zero` | a handle held open for the run: `log-no-held-handle` FAILs on the Windows laptop |
| S76 | Line endings *(Q8)* | decided | the process's pipes are binary. The script writes each request as UTF-8 plus `\n` only, and flushes; it reads standard output, standard error, the log and the one-shot commands' output as bytes, decodes UTF-8, splits on `\n` and strips one trailing `\r` from each line. `models list`'s header and rows are compared after that strip (S46). The result file is written in binary with `\n` line ends, so it compares byte-equal on every platform | cases `crlf-acp` (the fake writes `\r\n` after each JSON-RPC line); `crlf-log`; `crlf-table` (the header row ends `\r\n`: S46's header test passes); `acp-methods-bytes` (the fake records the raw bytes it received: no `\r`) | the `\r` strip removed (`crlf-table` FAILs); the pipe opened in text mode (`acp-methods-bytes` FAILs on the Windows laptop) |
| S77 | The console, and the sign-in step *(Q8)* | decided | the script never runs `auth login` or any command that prompts, and never lets a child read the owner's console: `gobble acp`'s standard input is the pipe of S71, and every one-shot command's is `DEVNULL`. The owner's own step, for a Windows run, is `bin\gobble.exe auth login openai --method chatgpt-plan` in Windows Terminal or PowerShell, then `python scripts\check_plan_session.py --gobble bin\gobble.exe` in a shell with no `OPENAI_API_KEY`, as S55 and PLAN step 3.6. If the sign-in does not complete, `providers --json` gives `openai` a credential that is not "auth.json: sign-in", and S44 ends the run `not run` with those words, exit 2: that is the script working, not a fault of it. The owner's separate Windows bug, in which choosing the OpenAI browser method returns straight to the provider prompt, is **not this script's subject**; it gets its own record after the owner's logs arrive | case `no-console-read`: the self-test holds the script's own standard input open and idle, and the fake's one-shot command reads its standard input to the end; it must return at once (`DEVNULL`), else the case reaches the bound and FAILs; case `env-key` and case `plan` run on Windows as S44 says | the one-shot standard input inherited |
| S78 | One self-test, by platform, and where each runs *(Q8)* | decided | the cases are one set; a case that exists only for one platform (S67's `acp-tree-cleanup`, `acp-signal` on POSIX; S71 to S77's `-win` and Windows cases on Windows) prints `SKIP <case>: <platform>` on the other, and the summary counts them, so a skipped case is never silent. The first line of a run names the platform. The Windows laptop runs `python scripts\check_plan_session.py --self-test` and every Windows plant through `~/.agents/skills/available-dev-hosts/scripts/run-on-host --need windows`, one run at a time; go-shared's `plant.py` is used there if it runs on Windows, else the same plant edits are applied by a scratch Python script on a scratch clone (PLAN step 3.0 reads which; if neither works it is a stop). The Mac runs the POSIX cases and plants as before. The Windows laptop's run is this phase's gate, an explicit exception to the Mac-only phase gate of the coordinator's `fleet/rulings.md` (2026-12-20), because Q8 asks for a Windows script and only that host can test it; it is two light Python processes, not a heavy run, and the record names the host | case `skip-counted`: on the other platform every `-win` case prints its SKIP and the summary counts it | the SKIP line dropped (a skipped case then passes unseen) |

Counts: 36 rows, S43 to S78. 34 decided, 2 superseded (S47 by S59 and S60; S57 by S64); none open. S44 restates S25's first
sentence; S45 to S78 add to S25 to S27, and S58 strikes one clause of S25. *(2026-12-22, accepted: Q8 ruled, "Script Windows
too"; S70 to S78 added, S59's "POSIX only" struck, S67 noted as POSIX. Before that, 27 rows, S43 to S69, 25 decided.)* *(2026-12-22: after a read-only missing-case review,
F21 and S43 were corrected, S48 and S56 widened, and S58 added. 2026-12-22, later: Q6 and Q7 ruled; S50 and S58 decided;
S59 to S68 added; S47 and S57 superseded. 2026-12-22, after the delta review of that pass: S67 restated for gobble's
children in their own process groups (F36); S63 counts a title event before the prompt's answer, reads the "not named"
Warn record and matches on `session` (F37); S61's close bounds raised to 20 s; S60's framing and S45's working directory
stated; S49 and S53 noted; S69 added.)*

**Owner ruling, 2026-12-22, from Phase 3 pass 1** (quoted: "Inconclusive (Recommended)"). A case no row covered; S51's
`not reached` needs no failed prompt record and nothing said what else.

| Row | Condition | Status | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- | :--- |
| S79 | The prompt is answered with a `stopReason`, but the log also holds a failed call record for it (a turn that resent after a cut) | decided: "Inconclusive (Recommended)" | quota `inconclusive`, "the prompt was answered, but a call record for it failed"; exit 2 | case `answered-failed-record` | the failed record ignored, so the answer reads `not reached` |

Counts: 37 rows, S43 to S79; 35 decided, 2 superseded, none open.

**Owner ruling, 2026-12-22, from the code review of Phase 3 pass 1** (quoted: "Only outcome=error is a failure
(Recommended)"). S63's (b) took any title record whose `outcome` was not `cancelled`. gobble also logs at Info a call that
succeeded after a retry (`llm/provider/record.go:116`), with `outcome` `done` and no `kind` (`:141-168`); a call refused before
the network records `outcome` `error` (`:131-135`). A title that succeeded after a retry would have read as a failed one.

| Question | Ruling, quoted | What it decides | Rows |
| :--- | :--- | :--- | :--- |
| S63 (b), a title record from a retried call | "Only outcome=error is a failure (Recommended)" | a title `model call` record is S63's (b) only when its `outcome` is `error`. One whose `outcome` is `done` is the call's success: counted in the result as `doneRecords`, never judged, and the wait goes on for the event that follows it, (a) the update or (c) the Warn record | S63 amended in place, dated |

**Review fixes, 2026-12-22 (0085-PLAN Phase 3, pass 2).** The code review of pass 1 (FIX REQUIRED) found the script short
of four decided rows. None changes a decision, so each is a dated note on its row: S63 (a record read on the main thread never
reached the title's wait), S67 (a second SIGINT cut the ending short), S53 (an unexpected error ended exit 1 with no result),
S62 (`quota` did not check the reason). Counts are unchanged.

**Owner rulings, 2026-12-22, Phase 3 pass 3** (the delta review of pass 2 said commit, with two minor findings and one open
question; the owner ruled a third pass). Counts are unchanged: each ruling is a dated note on its row.

| Question | Ruling, quoted | What it decides | Rows |
| :--- | :--- | :--- | :--- |
| A title that only ever logged `done`, with the plan spent | "Inconclusive; fix minors, commit (Recommended)" | the title reads `inconclusive` at the bound, not `fail`; the two minors are the sub-millisecond window where a second Ctrl-C could still escape (S67: the handler sets `ending`, and an outer `except` catches an interrupt raised inside a clause), and the missing test of the Windows double interrupt (S73: `acp-double-break-win`) | S63, S67, S73 |
| The Windows working directory still held after the job's kill | "Wait for the job's processes, keep the check (Recommended)" | the script waits, bounded, for the job's processes before removing the directory, and the `cwd` assertion stays | S72, S73 |

**Owner ruling, 2026-12-22, Phase 3 pass 4** (the delta review of pass 3 said FIX REQUIRED on one test gap and three minor items). Counts are unchanged: the ruling is a dated note on S72, S73.

| Question | Ruling, quoted | What it decides | Rows |
| :--- | :--- | :--- | :--- |
| The job's wait is untested, and PLAN pass 3's "equivalent as measured" plant | "Pass 4: add the hook and tests (Recommended)" | a test-only seam holds the job's count above 0 for N polls; cases for the wait, its bound and a failed query (which reads 0); the "equivalent" ruling for `S72-job-wait-removed`, and the owner's earlier confirmation that rested on it, are superseded; the wording "within the same 10 s" becomes "a bound of its own" (worst case 20 s); S73 names the plant that covers the shared handler line | S72, S73 |

### Q8. Should the live-check script also run on Windows? (S59, S70 to S78)

*Ruled 2026-12-22: "Script Windows too". The rows are S70 to S78.* As drafted, S59 ended the script `not run`, "POSIX only", on
Windows, since its process-group and signal calls are POSIX. The owner's separate Windows sign-in bug (choosing the OpenAI
browser method returns straight to the provider prompt) is not this question and not this script's subject; it gets its own
record after the owner's logs arrive.

### Q6. What does a cancelled title mean in the live check? (S50)

*Ruled 2026-12-22: option 2, "Drive gobble acp". Kept as history; the rows are S50 and S59 to S68.*

Print mode ends its session when the prompt fails, and the end cancels a title still waiting on its own refusal (F22). The
title's record can then read `cancelled`, which says nothing about the quota.

1. **Record it as `not judged`, and rest the title on S6 (Recommended).** S6 already pins that the title takes the same adapter,
   and S4 to S6 pin the refusal's kind and its single request. `not judged` does not hold the PLAN, as `not eligible` does not.
   Cost: none in code; the title's fast refusal is never seen live.
2. **Keep the session open until the title's record appears.** The script speaks ACP to `gobble acp` over standard input and
   output itself, sends one prompt, and waits, bounded, for the title before closing. Cost: a small JSON-RPC client in the script,
   about six more self-test cases, a larger review, and a second process shape to keep working.
3. **Drop the title from the live check.** S26's title clause is struck. Cost: the title is judged by S6 alone, and the verdict
   file loses a field the issue asked for (#20, "the title call fails fast the same way").

### Q7. What does "no id the plan did not list" compare against? (S58)

*Ruled 2026-12-22: option 1, "Strike it; S15's test pins it (Recommended)". Kept as history; the row is S58.*

The script sees only the listing it judges, so it has no second list to compare with.

1. **Strike the clause; S15's test pins it (Recommended).** `TestModelsListPlanSessionShowsOnlyThePlan_0085` already fails when a
   static id appears among a plan session's rows. Cost: no live assertion of it.
2. **Compare against gobble's static OpenAI ids.** The script also runs `models list --provider openai` with no credential
   (a scratch home) and fails when a static id the live listing lacks appears. Cost: a seventh command, a scratch home the
   script must build, and a false `fail` when the plan itself lists a static id.
3. **The owner reads the ids.** The result lists them; the owner says whether any is foreign. Cost: an owner judgement at
   every run, outside "at most two commands".
