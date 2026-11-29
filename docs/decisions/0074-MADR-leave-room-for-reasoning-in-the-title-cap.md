---
status: accepted
date: 2026-11-29
decision-makers: repository owner
consulted: "gobble at `68cc159`; go-llmprovider-sdk at `277fc9d` (tag `v1.34.0` and later); models.dev `api.json` fetched 2026-11-28; OpenAI's reasoning guide (developers.openai.com/api/docs/guides/reasoning, read 2026-11-28)"
informed: none
---
<!-- markdownlint-disable MD013 MD024 MD033 MD036 MD060 -->

# Leave room for reasoning in the title's output cap

Associated PLAN: [0074-PLAN-leave-room-for-reasoning-in-the-title-cap.md](0074-PLAN-leave-room-for-reasoning-in-the-title-cap.md)

*(2026-11-28, Amendment 1: the owner ruled O1, O2 and O3; Phase 0's measurement ran; the rule for `A` gives a degenerate value, so row R17 is
open and the record stays `proposed`. See "Amendment 1" at the end. The text above it is unchanged.)*

*(2026-11-28, Amendment 2: the owner ruled O4; the second measurement confirmed the cause (`medium` spent 247 reasoning tokens) and again gave
`A = 1` at `low`; R17 stays open as O5. See "Amendment 2" at the end.)*

*(2026-11-28, Amendment 3: the owner ruled O5 "512 extra, cap 640 (Recommended)"; R17 and M6 (R21) are decided and the record is `accepted`.
See "Amendment 3" at the end.)*

*(2026-11-28, Amendment 4: how R18 reaches `reasoningFor`, row R22, the coordinator's call; no new ruling. See "Amendment 4" at the end.)*

*(2026-11-29, Amendment 5: the code review of pass 1 and two owner rulings, a `default` level (R25) and models.json's `reasoning: false`
(R23); R24 and R29 from the review. R26 to R28 are open, so the record is `proposed` again. See "Amendment 5" at the end.)*

*(2026-11-29, Amendment 6: the owner ruled O6, O7 and O8; R25 to R28 are decided and tested, and the record is `accepted` again. See
"Amendment 6" at the end.)*

*(2026-11-29, Amendment 7: the delta check of pass 2; R30, a summary's level clamped. See "Amendment 7" at the end.)*

## Context and Problem Statement

The owner ran gobble `v0.10.0` with `smallModel: openai/gpt-5.6-luna` (the owner's settings file, line 45; no other key was read) and every new
session logged:

```text
Warning: title: the session was not named (session: …; error: llm: api status 0: llm: incomplete response: llmprovider: empty answer: max_output_tokens: responses: the answer has no content)
```

### The cause, checked at `68cc159`

* **F1. The cap.** The title asks `MaxTokens = min(titleMaxTokens, C)`, `titleMaxTokens = 128` (`acpserver/title.go:33`, `:191-196`), `C` being
  `outputCap(info)`, the streamed output a turn reads (`acpserver/outputlimit.go:50-62`). It has been 128 since the title was added
  (`07cf51d`, 2026-10-19).
* **F2. The level asked.** The request's `Thinking` is `catalog.Levels(info)[0]` (`acpserver/title.go:197`), the lowest level gobble offers for
  the model.
* **F3. The model reasons.** models.dev's row `openai/models/gpt-5.6-luna` (fetched 2026-11-28) states `reasoning: true` and effort values
  `none, low, medium, high, xhigh, max`; output limit 128,000.
* **F4. Reasoning counts against the cap.** OpenAI's reasoning guide: when `max_output_tokens` is reached the response is `incomplete` with
  `reason` `max_output_tokens`, which "might occur before any visible output tokens are produced". The SDK reports that as an empty answer of
  kind `ErrIncomplete` (`llm/provider/provider.go:849-866`'s sentinel table, `:855`), which is the owner's error text.
* **F5. What the lowest level sends — a premise corrected.** For that row `catalog.Levels` gives `off, low, medium, high, xhigh, max`
  (`llm/catalog/catalog.go:24-43`, `:46-62`: "none" listed gives `off`), so the title asks `off`. gobble maps `off` to no reasoning field
  (`llm/provider/provider.go:836-845`, `reasoningFor`), and the SDK's OpenAI provider then leaves `reasoning` out of the body
  (`go-llmprovider-sdk llmprovider/providers/openai/openai.go:548-555`, `:562-579`). OpenAI's guide: "If you omit `reasoning.effort`, GPT-5.6
  defaults to `medium` in both modes." **So the title runs at `medium`, not at the lowest effort.** The SDK cannot send `none` today either:
  `wire.Ladder` (`llmprovider/internal/wire/effort.go:20-33`) knows only `low` to `max`, and an effort outside them is left out of the request.
  The SDK's own capture of the ChatGPT backend (SDK `0012-PLAN-chatgpt-backend.md:760`) shows a request with no reasoning field answered at
  `"effort":"medium"`.
* **F6. No usage was recorded.** The session file of `01a22272-4e9b-71ef-bd6e-aa1c55925930` has no `usage` entry (0 matches of
  `"type":"usage"`; entry types `session`, `message`, `custom`). That is decided behaviour: a call that ends in an error writes none
  (`acpserver/title.go:201-204`; `TestTitleFailure`'s `error` case expects 0 entries). An earlier session (2026-11-20) recorded a successful
  title on the same model: `input 118, output 5`, no `reasoning` count. So no gobble record measures the reasoning a title takes.
* **F7. `minimal` is sent as `low`.** `reasoningFor` maps `minimal` to `llmprovider.EffortLow` (`llm/provider/provider.go:838`), so a model
  whose lowest level is `minimal` (models.dev's `gpt-5-mini`: `minimal, low, medium, high`) is asked `low`.

### The owner's ruling

Quoted exactly: **"Room for reasoning on reasoning models (Recommended)"**. When the title model reasons, the title's cap is raised to leave room
for reasoning, at the lowest thinking level. It stays one request per new session.

## Decision Drivers

* The ruling: room for reasoning, on reasoning models only, at the lowest level, one request.
* The owner conserves tokens: the smallest allowance with evidence it suffices. A cap is a ceiling: a model that reasons little spends little
  under a larger one; a title cut by its cap spends the whole cap and names nothing.
* 0071-MADR's rules stay: V8's `min(·, C)`, P30's "Discard a cut title (Recommended)", P34's single resend at a stated cap, and 0052-MADR D2's
  plan consent.

## Considered Options

* **A. Add an allowance `A` to 128 when the catalog says the title model reasons**: `min(128 + A, C)`.
* **B. A fixed cap `N` for a reasoning title model**: `min(N, C)`.
* **C. Leave the cap and send the lowest effort on the wire** (F5): no allowance.

## Decision Outcome

Chosen option: "A. Add an allowance `A` to 128 when the catalog says the title model reasons", because it is the ruling's shape: the answer keeps
the 128 tokens 0005-PLAN F5-5 sized it for, reasoning gets its own room on top, and a model the catalog says does not reason is unchanged. B
folds the two into one number and loses that the answer's room is 128. C is not the ruling, and needs an SDK change (F5); it is kept as open
case O2, because without it "the lowest thinking level" on GPT-5.6 is `medium`.

The size of `A` (O1), what an unknown model gets (O3) and what the lowest level sends (O2) are open; the record stays `proposed` until the owner
rules them.

### State table

| Row | Condition | Status | Outcome | Test |
| :--- | :--- | :--- | :--- | :--- |
| R1 | How gobble knows the title model reasons | decided | `info.ReasoningKnown && info.Reasoning`, `info` being `a.modelOf(s, titles.ProviderID, titles.Model)` (`acpserver/title.go:190`; the session's document, `acpserver/config.go:48-52`). The flag is `llm.Model.Reasoning` (`llm/llm.go:179-182`), set from the SDK's `catalog.FieldReasoning` (`llm/provider/model.go:427-429`), which models.dev's `reasoning` (SDK `llmprovider/catalog/metadata_document.go:240-241`) and models.json's `reasoning` (`llm/provider/model.go:372-373`) set. Not the levels: `catalog.Levels` gives `off` to `xhigh` both for an unknown model and for one whose levels models.json narrows, so they cannot tell reasoning apart (`llm/catalog/catalog.go:24-31`) | `TestTitleCapReasoning_0074/reasons` |
| R2 | A reasoning title model, `C` unknown (0) or at least `128 + A` | decided | the title asks `128 + A` | `TestTitleCapReasoning_0074/reasons`, `…/reasons_c_large` |
| R3 | A model the catalog says does not reason (`ReasoningKnown`, not `Reasoning`) | decided | `min(128, C)`, unchanged | `TestTitleCapReasoning_0074/not_reasoning` |
| R4 | The cap is never above `C` | decided | a reasoning model with `C < 128 + A` asks `C`; with `C < 128`, `C` (V8 unchanged) | `TestTitleCapReasoning_0074/c_between`, `…/c_below_128` |
| R5 | The allowance's form | decided | added to 128 (option A); `A` is one named constant beside `titleMaxTokens` | the R2 to R4 cases |
| R6 | The allowance's size | **open (O1)** *(2026-11-28: O1 ruled "Measure first (Recommended)"; the size is R17, Amendment 1)* | | |
| R7 | What the lowest level sends on the wire | **open (O2)** *(2026-11-28: decided, Amendment 1, R18)* | | |
| R8 | Reasoning unknown (`!ReasoningKnown`) | **open (O3)** *(2026-11-28: decided, Amendment 1, R19)* | | |
| R9 | The level asked | decided | `catalog.Levels(info)[0]`, unchanged (`acpserver/title.go:197`); the ruling's "at the lowest thinking level" | `TestTitleCapReasoning_0074` asserts `Thinking` is `Levels(info)[0]` in each case |
| R10 | 0071 P30: a title that ends `max_tokens` at the larger cap | decided | discarded, its usage written, as now | `TestTitleCutDiscarded_0071`, unchanged, plus `TestTitleCapReasoning_0074/cut_at_larger_cap` |
| R11 | 0071 P34: the service states a cap below `128 + A` | decided | one resend at the stated cap, learned and saved, as now; the stated cap, not `128 + A`, bounds the resend | `TestTitleObservedResent_0074` (a reasoning model, `Observed` 200: requests `[128 + A, 200]`) |
| R12 | One request per new session (the ruling) | decided | no new retry: a reasoning-exhausted empty answer (`ErrIncomplete`, the owner's error) is logged, the session is unnamed, one request is sent; P34's one resend is the only second request, as now | `TestTitleCutNotRetried`, unchanged, plus `TestTitleCapReasoning_0074/empty_answer_not_resent` |
| R13 | ChatGPT plan consent (0052-MADR D2) | decided | unchanged: the gate runs before any request (`acpserver/title.go:69-75`); the cap does not change whether a request is made | `TestTitleUnderPlan`, `TestTitleGateReadsOnlyWhenATitleIsAsked`, unchanged |
| R14 | models.json sets `reasoning` for the title model | decided | it outranks the document field by field (`llm/provider/model.go:356-373`), so R2 or R3 follows it | `TestTitleCapReasoning_0074` takes `info` from `Options.ModelInfo`, the merged facts; models.json's merge is already tested by its own package |
| R15 | The models.dev data changes during the session | out of scope | a session keeps its document for its life (0072-MADR D12); the title reads it once | none |
| R16 | Turns, compaction | out of scope | their caps are 0071's; only the title changes | none |

### Open cases

**O1. The allowance `A`.** Evidence: no gobble record measures a title's reasoning (F6). The SDK's records measure tiny prompts only: the ChatGPT
backend answered "say one word"-sized prompts with `reasoning_tokens` 0 at `low` and at its default `medium` (SDK
`0012-PLAN-chatgpt-backend.md:728`, `:760`); Claude reported 105 to 177 reasoning tokens on its check prompts (SDK
`0037-PLAN-reasoning-and-cache-read-spellings.md:447`). OpenAI's guide documents no minimum per effort; it recommends "reserving at least 25,000
tokens for reasoning and outputs when you start experimenting". The title's prompt is up to 2,000 runes of the user's message plus a system
prompt, and GPT-5.6 at `medium` spent all 128 on it. No evidence settles a number.

1. **Measure, then set (Recommended).** A live run with the key from the environment, allowlisted counts only: the title's request on
   `openai/gpt-5.6-luna` at the effort O2 decides, over a fixed set of first prompts (short, 2,000 runes, code-heavy), recording
   `reasoning_tokens`; `A` is the smallest power of two at least twice the largest seen. Cost: one live phase before the build, about ten
   requests; the number then has evidence.
2. **`A = 1,024` now** (cap 1,152). Cost: no measurement; whether it suffices at `medium` is unknown, and a cut title spends all 1,152.
3. **`A = 4,096` now** (cap 4,224). Cost: likelier to suffice at `medium`; a runaway reasoning title can spend 4,224 output tokens per session.

**O2. What the lowest level sends (F5, F7).** gobble's `off` for GPT-5.6 sends no field and gets `medium`; `minimal` is sent as `low`.

1. **Send the lowest listed effort (Recommended).** An SDK record makes `wire.Ladder` take `none` and `minimal` where the model's facts list them,
   and gobble maps `off` to `none` and `minimal` to `minimal` when the model lists them. Cost: an SDK release before this build (a v1.36.0, or
   folded into v1.35.0 if not yet tagged) and a gobble bump; turns at `off` on GPT-5.6 change too, from `medium` to `none`, which is what `off`
   says. The title then reasons little or not at all and `A` is a backstop.
2. **Keep the wire as it is.** The title runs at the service's default (`medium` on GPT-5.6) and `A` must cover it. Cost: gobble-only; the
   largest allowance, and "the lowest thinking level" is not what is sent.
3. **The title asks the lowest effort above `none`** (`low`) when the model reasons and its lowest gobble level is `off`. Cost: gobble-only;
   `low` is sent explicitly, bounded below `medium`; still more reasoning than `none`.

**O3. A title model whose reasoning is unknown** (`!ReasoningKnown`: no document row, a gateway with no facts). Today it asks `off`, which sends
no field, so it may reason at its default.

1. **Keep 128 (Recommended).** The ruling names reasoning models; models.json's `reasoning: true` gives such a model the allowance (R14), and the
   README says so. Cost: an unknown model that reasons can still fail as the owner's did, until models.json names it. `TestTitleCapUnchanged_0071`
   and `TestTitleCapFromLimits_0071/unknown` stay as they are.
2. **Give it the allowance.** Cost: a ceiling only, but it changes `TestTitleCapUnchanged_0071` and `TestTitleCapFromLimits_0071/unknown`
   (both want 128 for a model with no reasoning facts), which this record would then name.
3. **Keep 128 and log once per session** that the title model's reasoning is unknown when its title fails empty. Cost: a new log line and its
   test; no token change.

### Consequences

* Good, because a reasoning title model gets room to reason and still answer, in one request.
* Good, because a non-reasoning model, and the cap's ceiling `C`, are unchanged.
* Neutral, because a cut or empty title still names nothing (P30, R12); the larger cap makes that rarer, not impossible.
* Bad, because a reasoning title can spend up to `128 + A` output tokens per new session where it spent 128.

### Confirmation

The PLAN's tests, one per decided row, each with a plant on a scratch clone that only its own row's test catches; `make check-records`.

## Pros and Cons of the Options

### A. Add an allowance to 128

* Good, because the answer's 128 stays and reasoning's room is separate and named.
* Bad, because `A` needs evidence (O1).

### B. A fixed cap `N`

* Good, because one number.
* Bad, because the answer's room is no longer visible in it.

### C. Send the lowest effort, no allowance

* Good, because it spends the fewest tokens where the model takes `none`.
* Bad, because it is not the ruling, needs an SDK change, and a model whose lowest effort is `low` still needs room.

## More Information

* Follow-ups, not built here: **FU1.** A title call that fails writes no usage entry (F6), so tokens spent on a failed title are not in the
  session; `TestTitleFailure` pins it. **FU2.** If O2 is not option 1, every turn at `off` on GPT-5.6 runs at `medium` (F5). **FU3.** `minimal`
  sent as `low` (F7) for turns too.
* Records: 0005-PLAN F5-5 (the title), 0070-MADR D12 (g) (a cut title is not retried), 0071-MADR V8, P30, P34, 0052-MADR D2, 0072-MADR D12, and
  [0073-MADR-adopt-go-llmprovider-sdk-v1-34-0.md](0073-MADR-adopt-go-llmprovider-sdk-v1-34-0.md) (the SDK bump this builds after).

## Amendment 1 (2026-11-28): the owner's rulings and Phase 0's measurement

The owner's rulings, relayed by the coordinator, quoted exactly:

* O1: **"Measure first (Recommended)"**.
* O2: **"Yes, send none/minimal in SDK v1.35.0 (Recommended)"**.
* O3: **"Keep 128; opt in via models.json (Recommended)"**.

### Phase 0's measurement

Raw HTTP to OpenAI's Responses API (`POST /v1/responses`), 2026-11-28, from this Mac, the key from `OPENAI_API_KEY` by name only. Model
`gpt-5.6-luna`; `instructions` the title's `titlePrompt`, read from `acpserver/title.go` at `68cc159`; the input one user message in the title's
`<user_message>` wrapping, a short coding request (a nil-map panic in a cache's LRU eviction, asking for a fix and a regression test);
`max_output_tokens` 16,384, so nothing is cut; `store: false`; one attempt each, no retry. Twelve requests: ten at `low`, two at `none`. That is
two more than O1's "about ten", at the coordinator's instruction, to confirm `none`. Allowlisted fields only.

| Effort | Requests | HTTP | Status | `output_tokens` | `reasoning_tokens` | Text |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| `low` | 10 | 200 × 10 | `completed` × 10 | 17 (× 2), 18 (× 8) | 0 × 10 | yes × 10 |
| `none` | 2 | 200 × 2 | `completed` × 2 | 18 × 2 | 0 × 2 | yes × 2 |

* **M1.** At `low` and at `none` the model spent no reasoning tokens on this prompt and answered in at most 18 output tokens, well inside 128.
* **M2.** `medium`, which the title sends today (F5), was not measured: the brief allowed twelve requests. F5's cause (the omitted effort runs at
  `medium` and spends the 128) rests on OpenAI's guide and the owner's error, not on a measurement here.
* **M3.** One prompt was measured, not the PLAN's set of three shapes (short, 2,000 runes, code-heavy); the coordinator's brief named one short
  coding request.

### Rows

| Row | Condition | Status | Outcome | Test |
| :--- | :--- | :--- | :--- | :--- |
| R17 | The allowance `A` by the owner's rule (the smallest power of two at least twice the largest reasoning count at `low`) | **open** | the largest count is 0, so the rule gives `2^0 = 1`: one token of room, which meets the rule's letter and not the ruling's "room for reasoning". See O4 | |
| R18 | What the lowest level sends (O2) | decided: "Yes, send none/minimal in SDK v1.35.0 (Recommended)" | `off` goes out as `none` and `minimal` as `minimal` where the model's facts list them; elsewhere as today. **Depends on** a go-llmprovider-sdk record, drafted separately, shipping in SDK `v1.35.0`; 0074 builds only on that release. gobble's `reasoningFor` (`llm/provider/provider.go:836-845`) maps to that record's API. FU2 and FU3 are closed by it | `TestReasoningForListed_0074` (`llm/provider`): `off` on a model listing `none` sends `none`; `minimal` listed sends `minimal`; `off` on a model not listing `none` sends no reasoning, as today; each with a plant |
| R19 | Reasoning unknown (O3) | decided: "Keep 128; opt in via models.json (Recommended)" | `min(128, C)`; models.json `reasoning: true` gives the allowance (R14); `README.md` says so | `TestTitleCapFromLimits_0071/unknown`, `TestTitleCapUnchanged_0071`, unchanged; plant: the allowance given when `!ReasoningKnown` |

### O4. The allowance, now that `low` measured 0

1. **Measure the PLAN's three prompt shapes at `low` (Recommended).** Ten more requests: a 2,000-rune prose message and a 2,000-rune
   code-and-error message, five each at `low`, plus two at `medium` to measure F5's cause. If any reasoning count is above 0, the owner's rule
   gives `A`; if all are 0, `A = 0` is put to the owner with the evidence. Cost: twelve more requests and one more owner answer.
2. **`A = 128`.** The answer's own room again, as a floor for reasoning on models whose lowest effort is `low` or above. Cost: no evidence it is
   needed or enough; a ceiling only, so a model that reasons little spends little.
3. **`A = 0` for now.** With R18, gpt-5.6-luna's title goes out at `none` and measured 0 reasoning at `none` and at `low`; the cap stays
   `min(128, C)` and the allowance code is not built. Cost: departs from the ruling's "room for reasoning"; a model whose lowest effort reasons
   more than 110 tokens on a title would still fail as the owner's did.

## Amendment 2 (2026-11-28): O4 ruled; Phase 0's second measurement

The owner's ruling on O4, relayed by the coordinator, quoted exactly: **"Measure a bit more, then decide (Recommended)"**.

### Phase 0's second measurement

Same setup as Amendment 1 (raw HTTP, `gpt-5.6-luna`, the title's `titlePrompt`, `max_output_tokens` 16,384, one attempt each, no retry, the key
from `OPENAI_API_KEY` by name, allowlisted fields only). Three long first messages, each cut to the title's 2,000 runes as `cutRunes` would
(none reached it): a prose task (1,871 runes), a Go race with its code (1,487), a Go panic's stack trace with a request (1,544). Twelve
requests: ten at `low`, two at `medium`.

| Effort | Shape | Requests | HTTP / status | `output_tokens` | `reasoning_tokens` | Text |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| `low` | prose | 3 | 200 / `completed` | 13, 14, 15 | 0, 0, 0 | yes |
| `low` | code | 4 | 200 / `completed` | 15, 15, 15, 17 | 0, 0, 0, 0 | yes |
| `low` | trace | 3 | 200 / `completed` | 17, 18, 18 | 0, 0, 0 | yes |
| `medium` | code | 1 | 200 / `completed` | 263 | 247 | yes |
| `medium` | trace | 1 | 200 / `completed` | 66 | 52 | yes |

* **M4. The cause is confirmed.** At `medium`, the effort the title sends today (F5), the code message spent 247 reasoning tokens and 263 output
  in all: at today's cap of 128 that call ends `max_output_tokens` with no text, the owner's error.
* **M5. `low` does not reason on a title.** Twenty of twenty at `low` (Amendments 1 and 2, four message shapes) spent 0 reasoning tokens and at
  most 18 output tokens.
* **M6. A case R18 does not cover.** A model whose catalog says it reasons but lists no efforts gets `off` to `high`
  (`llm/catalog/catalog.go:46-49`) and asks `off`, which still sends no effort and runs at the service's default, `medium` on GPT-5.6, unless
  the SDK record changes that.

### Rows

| Row | Condition | Status | Outcome | Test |
| :--- | :--- | :--- | :--- | :--- |
| R20 | The cause (F5) | decided (measured) | `medium` spends 52 to 247 reasoning tokens on a title, beyond 128; `low` and `none` spend 0 | M4, M5; no code test |
| R17 | The allowance `A` by the owner's rule | **open** *(2026-11-28: still open)* | the largest count at `low` is 0 in twenty requests, so the rule gives `A = 1` again. See O5 | |

### O5. The allowance, with `low` at 0 and `medium` at 247

1. **`A = 512`, sized from `medium` (Recommended).** The owner's rule applied to the effort a title can still reach (M6, and every title until
   SDK `v1.35.0` ships): twice 247 is 494, so 512, a cap of 640. Cost: a reasoning title can spend up to 640 output tokens where it spent 128;
   with R18 in place, `gpt-5.6-luna` measured 0 reasoning, so in practice it spends about 18.
2. **`A = 0`; no allowance code.** R18 sends `none` or `low`, measured at 0 reasoning in twenty-two of twenty-two. Cost: departs from the
   ruling's "room for reasoning"; M6's models and any model whose lowest effort reasons still fail as the owner's did.
3. **`A = 128`.** A floor of the answer's own room. Cost: no evidence it suffices: 247 at `medium` exceeds `128 + 128`, so M6's case still
   fails on a code message.

## Amendment 3 (2026-11-28): O5 ruled; the record is accepted

The owner's ruling on O5, relayed by the coordinator, quoted exactly: **"512 extra, cap 640 (Recommended)"**.

| Row | Condition | Status | Outcome | Test |
| :--- | :--- | :--- | :--- | :--- |
| R17 | The allowance `A` | decided *(2026-11-28: "512 extra, cap 640 (Recommended)")* | `A = 512` (`titleReasoningTokens`): a reasoning title model asks `min(640, C)`; R2 to R4's `128 + A` is 640 | `TestTitleCapReasoning_0074/reasons` (640), `…/reasons_c_large` (640), `…/c_between` (`C` = 384), `…/c_below_128` (100); `TestTitleObservedResent_0074` (`[640, 200]`) |
| R21 | M6: a model the catalog says reasons, with no efforts listed, which asks `off` and so runs at the service's default (`medium` on GPT-5.6) | decided | covered by R17: the most measured at `medium` was 247 reasoning and 263 output tokens (M4), inside 640 with room of 2.4 times; no further case is open | `TestTitleCapReasoning_0074/reasons` (its `info` lists no efforts); plant P1 (the allowance dropped) |

Every row is now decided or out of scope; the record is `accepted`. The PLAN stays `proposed`: it builds in gobble `v0.12.0`, after SDK
`v1.35.0`, together with the SDK's none/minimal record (R18).

## Amendment 4 (2026-11-28): R18's plumbing

The build found that `reasoningFor` (`llm/provider/provider.go:836-847` at `c62ba0b`) is called from `toRequest(req *llm.Request)` with the
level alone, and that neither `llm.Request` nor the provider adapter carries the model's efforts: the SDK provider holds the session's
document but exposes no facts (0074-PLAN, deviation 4). The coordinator's call, quoted: "Build **option 1**: R18 as the owner decided it".
This is the implementation of R18 as decided; it is the coordinator's call, and no new owner ruling.

| Row | Condition | Status | Outcome | Test |
| :--- | :--- | :--- | :--- | :--- |
| R22 | How the model's efforts reach `reasoningFor` | decided *(2026-11-28: implementation of R18 as decided; the coordinator's call, no new ruling)* | Exported fields added: `llm.Request.Efforts []string`, and its carriers `agent.Config.Efforts` and `compaction.Model.Efforts`. Each caller fills it from the merged facts, `a.modelOf(…).Efforts` (the document's efforts; models.json has no efforts field, and its `reasoning` and `thinkingLevelMap` do not change the list): the turn (`acpserver/agent.go`'s `agent.Config`), the summary (`compactionModel`) and the title. `reasoningFor(level, efforts)`: `off` is `EffortNone` only where `efforts` lists `none`; `minimal` is `EffortMinimal` only where it lists `minimal`; everything else exactly as before, so an unknown model and one listing no efforts keep the service's default (R21). gobble never sends `EffortNone` for an unlisted `none`, so SDK 0098's degraded step-up for `none` (EN9, EN10) and its no-facts send (EN13) are not reached from `off`. `TestReasoningLevels`' call gains the `nil` efforts argument; its expectations are unchanged | `TestReasoningForListed_0074` (seven mapping cases; three through the SDK's `openai` provider with a document: `"effort":"none"`, `"effort":"minimal"`, no `reasoning` field); `TestRequestEfforts_0074/turn_and_summary`, `…/title`; plants Q1 to Q10 in the PLAN |

## Amendment 5 (2026-11-29): the review of pass 1, and two owner rulings

The code review of 0074-PLAN's pass 1 returned FIX REQUIRED. The owner's rulings, relayed by the coordinator from AskUserQuestion on
2026-11-29, quoted exactly with the option text the owner was shown:

* On the default level: **"Add a 'default' level and make it the default (Recommended)"**. Option text: "A new level that sends nothing
  (the service decides), exactly as sessions behave today; 'off' still means really off when you pick it."
* On models.json `reasoning: false`: **"Send nothing, as today (Recommended)"**. Option text: "A model you've said doesn't reason gets no
  reasoning setting at all."

| Row | Condition | Status | Outcome | Test |
| :--- | :--- | :--- | :--- | :--- |
| R23 | models.json `reasoning: false` for a model whose document lists efforts (the merge keeps the document's efforts) | decided *(2026-11-29: "Send nothing, as today (Recommended)")* | the turn, the summary and the title carry no efforts for a model whose facts say it does not reason (`ReasoningKnown && !Reasoning`), so `off`, its only level, sends no reasoning setting | `TestModelsJSONReasoningFalseKeepsEfforts_0074` (`llm/provider`: the merge's premise); `TestRequestEfforts_0074/reasoning_false/turn_and_summary`, `…/reasoning_false/title`; plant R1 |
| R24 | The turn's efforts and its model's discovery (review, Important 1) | decided *(2026-11-29: the review's finding, the coordinator's call)* | the turn reads its efforts after `waitTurnDiscovery`, as it reads image input, so a model whose facts discovery brings is sent them on the first call | `TestRequestEfforts_0074/after_discovery` (a Discover hook that adds efforts); plant R2 (read before the wait) |
| R25 | A level that sends nothing | decided *(2026-11-29: "Add a 'default' level and make it the default (Recommended)")* | a level `default` sends no reasoning setting (a nil `Reasoning`) whatever the model lists; it is `defaultThinkingLevel`'s default and in its enum, `--thinking`'s values and completion; it is offered for every model; it is first in the order, before `off`, so a level gobble does not name clamps to it; `off` stays really off where the model lists `none`. A settings file or a session entry that names `off` keeps `off` | **held** until R26 to R28 are ruled; tests named with the build |
| R26 | A saved session with no thinking-level entry (gobble records none at a session's start), and a new session started at a level other than the replay's fallback | **open (O6)** | | |
| R27 | How `default` shows: chooser lists and a model's facts | **open (O7)** | | |
| R28 | The title's level, R9's "lowest thinking level", once `default` is first among `catalog.Levels` | **open (O8)** | | |
| R29 | The `summary` field under `none` (SDK 0098-MADR EN18; review gap) | decided *(2026-11-29: the coordinator's call, "if it is cheap")* | asserted in gobble's wire test: `off` on a model listing `none` sends no `summary`; `minimal` sends `"summary":"auto"` | `TestReasoningForListed_0074/wire_off_none`, `…/wire_minimal`; plant S1 (in a scratch copy of the SDK, the `summary` kept under `none`) |

### O6. A saved session with no recorded level

gobble writes a `thinking_level_change` entry only when the level changes (`acpserver/config.go:319`, `:328`, `:412`); a new session starts at
`defaultThinkingLevel` with none, and a resumed one replays to `off` when the file has none (`acpserver/history.go:287`). Every session made
before this change that never changed level has no entry and ran with nothing sent, as `default` will send.

1. **The fallback becomes `default`, and a new session records its starting level when it is not `default` (Recommended).** A session with
   no entry resumes at `default`, which sends what it sent when it ran; one that recorded `off` keeps `off`; a session started at
   `defaultThinkingLevel: off` or `high` resumes at that level. Cost: one more entry in a new session that does not start at `default`;
   tests that count a new session's entries may change, and are named in the build.
2. **The fallback becomes `default`; nothing new is recorded.** Cost: a session started at a non-default `defaultThinkingLevel` resumes at
   `default`, as today it resumes at `off` (the existing quirk, carried over).
3. **The fallback stays `off`; a new session always records its starting level.** Cost: an old session with no entry resumes really off on
   a model that lists `none` (GPT-5.6), which it never ran at.

### O7. How `default` shows

1. **Named `default` wherever a level is chosen, left out of a model's facts (Recommended).** `/thinking`, ACP's thought_level, `--thinking`
   and completion list `default` like every level; the model menu's Thinking range and `gobble models`' thinking column keep the model's own
   levels, since every model offers `default`. Cost: none beyond the lists.
2. **As 1, with the label "default (the service decides)"** in ACP's option name and `/thinking`'s list. Cost: the one level whose name
   and value differ.
3. **Shown everywhere**, the model ranges included ("default–xhigh"). Cost: every model's range starts with the same word.

### O8. The title's level

1. **The lowest level after `default` (Recommended).** R9's ruling, "at the lowest thinking level", meant the lowest effort; on GPT-5.6 the
   title still asks `off`, sent as `none`. Cost: none; R9 is annotated.
2. **`default`.** Cost: GPT-5.6's title reasons at `medium` again (M4: up to 247 reasoning tokens, inside 640).
3. **The session's own level.** Cost: a title at the session's effort, up to `max`, which the 640 cap was not sized for.

## Amendment 6 (2026-11-29): O6 to O8 ruled; the record is accepted

The owner's rulings, relayed by the coordinator, quoted exactly:

* O6: **"Fallback 'default'; new sessions record their start level (Recommended)"**.
* O7: **"As 'default' where levels are chosen (Recommended)"**.
* O8: **"The lowest real level after 'default' (Recommended)"**.

The place of `default` first in the order, before `off`, is the coordinator's call, accepted 2026-11-29.

| Row | Condition | Status | Outcome | Test |
| :--- | :--- | :--- | :--- | :--- |
| R25 | A level that sends nothing | decided *(2026-11-29: "Add a 'default' level and make it the default (Recommended)"; its place first, the coordinator's call)* | `default` sends no reasoning setting whatever the model lists (`reasoningFor`); `catalog.Levels` gives `default` then the model's own levels for every model, and `catalog.Clamp` walks `default` first, so a level gobble does not name clamps to it; `defaultThinkingLevel`'s default and the first of its enum, the schema, the settings template, `--thinking`'s enum and completion; a `:default` model suffix parses; a session whose settings name no level starts at it. Existing tests that read the old default `off` now read `default`, each listed in 0074-PLAN pass 2 | `TestReasoningForListed_0074/default_none_listed`, `…/default_minimal_listed`, `…/wire_default`; `catalog.TestLevels`, `catalog.TestDefaultLevel_0074`; `acpserver.TestDefaultLevel_0074`; `TestThinkingLevelsMatchTheSetting`; `internal/config`'s `TestDefaultsEqualCode`, `TestRenderDocument`; plants T1 to T6 |
| R26 | A saved session with no level entry; a new session's starting level | decided *(2026-11-29: "Fallback 'default'; new sessions record their start level (Recommended)")* | a replay with no `thinking_level_change` is at `default`; a new session (not a fork, whose history carries its level) that starts at a level other than `default` records it as a `thinking_level_change`; a recorded `off` resumes at `off` | `TestResumeLevel_0074` (no entry → `default`; recorded `off` → `off`; started at `high` → recorded and resumed at `high`); `TestOverrideNew`, `TestResumedKeepsHistoryThinking` as amended; plants U1, U2 |
| R27 | How `default` shows | decided *(2026-11-29: "As 'default' where levels are chosen (Recommended)")* | named `default`, its value and label alike, wherever a level is chosen: `/thinking`, ACP's `thought_level`, `--thinking`, completion; a model's facts, the `/model` list's Thinking range and `gobble models show`'s thinking line, keep the model's own levels (`catalog.ModelLevels`) | `TestCatalogThinkingLevels`, `TestModelAndThinkingCommands` as amended; `TestModelPickerLevels_0074`; `internal/cli`'s `TestModelsInfo` line `thinking  off, …`; the session golden's `thought_level`; plants U3, U4 |
| R28 | The title's level once `default` is first | decided *(2026-11-29: "The lowest real level after 'default' (Recommended)")* | the title asks `catalog.ModelLevels(info)[0]`, the model's lowest real level; R9's `Levels(info)[0]` reads so from here | `TestTitleCapReasoning_0074` (each case asks `off`); plant U5 |

Every row is decided or out of scope; the record is `accepted`.

## Amendment 7 (2026-11-29): the delta check of pass 2

The delta check of 0074-PLAN's pass 2 found that a summary sent the session's level unclamped: `/compact` (`acpserver/compact.go:73-74`) and
an automatic compaction on the session's own model (`acpserver/autocompact.go:182`) passed `choices(s)`'s level, so with
`defaultThinkingLevel: high` on a model models.json marks `reasoning: false`, `/compact` sent `EffortHigh`, against R23's "no reasoning
setting at all". The fix is the coordinator's call, under the owner's approval of pass 3.

| Row | Condition | Status | Outcome | Test |
| :--- | :--- | :--- | :--- | :--- |
| R30 | A summary's level when the session's level is one its model does not offer | decided *(2026-11-29: the delta check, the coordinator's call)* | `compactionModel` clamps the level to the model's levels (`catalog.Clamp(catalog.Levels(info), think)`), as a turn does (`acpserver/agent.go`'s clamp before the turn) and as `summaryModel` already did for an earlier model; on a `reasoning: false` model a session at `high` sends its summaries at `off`, with no efforts, so nothing is sent. The level a new session records at its start (R26) stays the session's own, unclamped: the session holds its level unclamped in memory and clamps it at each use, its model's discovery may not have run when the session starts, and a resume must hold what the live session held | `TestSummaryLevelClamped_0074/compact`, `…/auto`; plant V1 (the clamp removed) |

*(2026-11-29: R27's "`gobble models show`" is the command `gobble models info`; the test it names, `TestModelsInfo`, is right.)*
