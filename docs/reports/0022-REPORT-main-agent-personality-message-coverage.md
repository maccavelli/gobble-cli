---
status: observation
date: 2026-12-05
subject: whether every main-agent message follows the configured personality; catalog and session coverage, native and ACP-client consistency, first-class `/personality` behaviour, and the owner's rulings that minions always use the default verbiage and that `boring` is the canonical fallback
examines: "gobble-cli a797809 (clean); personality, acpserver, acpclient, acpext, internal/cli and prompt source and tests; focused tests run 2026-12-05"
---

# REPORT 0022 — Main-agent personality: message coverage, client consistency, and a first-class command

<!-- markdownlint-disable MD013 MD024 MD033 MD036 MD060 -->

This report records findings and recommendations. It decides nothing. It informs a possible amendment of
[0022-MADR-gobble-voice-and-personalities.md](../decisions/0022-MADR-gobble-voice-and-personalities.md) and
[0022-PLAN-gobble-voice-and-personalities.md](../decisions/0022-PLAN-gobble-voice-and-personalities.md).

The owner's requirements and later rulings are:

1. All main-agent messages, of every type and context, are to be grounded in the configured personality, including messages introduced by new features.
2. `/personality` is to be a first-class feature.
3. **Minions are excluded from personality.** They use the default agent language regardless of the main agent's personality. Only main agents use personality settings.
4. **`boring` is the canonical name for the agent's default verbiage and fallback catalog.** A main-agent message missing from the selected personality falls back to `boring`; an unknown message key is a development error, not a fallback.

The minion ruling supersedes the earlier assessment suggestion that minions might inherit the root session's voice. No such inheritance is recommended here.

## 1. Executive summary

The personality foundation is strong: selection, persistence, prompt injection, built-in and user catalogs, trusted-project overlays, consent, and the existing test suite are all substantial. `/personality` is already a real agent-side command with an ACP extension, not a terminal-only shortcut.

The stronger requirement is not met. The current code does not guarantee that every main-agent message uses the configured personality:

- Many responses and notices are emitted directly as strings, bypassing the catalog.
- Several message families are deliberately left on `boring` for every built-in personality.
- The native CLI and external ACP clients receive only a personality name and level, not the resolved catalog. They cannot faithfully reproduce user-defined personalities or trusted-project overlays.
- The agent hard-codes permission text while the native CLI independently voices some of it, so different clients can present different wording for the same session.
- Some deferred messages are rendered before they are sent and can therefore use an old personality after a switch.
- Command descriptions, hints, pre-session authentication, and replay-generated labels sit outside the voice model.

The minion exclusion is already implemented and is correct under the owner's ruling. Minion prompts and start frames do not inherit personality, and a test explicitly checks that a minion has no voice under a `snarky` root.

The recommended architectural response is a typed, deferred message contract rendered against the main session's resolved voice at emission time, plus a resolved-voice snapshot for clients. Minions use `boring` directly and require no personality-related change.

## 2. Method and evidence

The review was read-only until this report was requested. It covered:

- `personality`: catalog parsing, placeholder validation, built-in and user sets, project overlays, voice selection, fallback, variants, and tests;
- `acpserver`: session creation and restore, personality switching, slash commands, model prompts, notices, permission requests, output-limit and discovery messages, replay, authentication, MCP messages, and minion behavior;
- `acpclient` and `acpext`: personality notification payloads and delivery;
- `internal/cli`: local voice resolution, native commands, ambient text, retry and compaction rendering, permission prompts, print mode, and personality management commands;
- `prompt`: main and minion prompt construction;
- the accepted personality and minion records and the user guide.

The examined tree was clean at `a797809` (`feat(acpserver): share root MCP servers with minion sub-agents`).

An initial combined test command reached its 300-second timeout after `personality` and `acpserver` had passed but before `internal/cli` had completed. Each package was then run separately, with these results:

```text
go test ./personality    ok    0.096s
go test ./acpserver      ok    117.313s
go test ./internal/cli   ok    116.338s
```

These passes establish the current contract. They do not establish universal personality coverage; the following sections identify paths outside that contract.

Paths below are repository-relative. Findings are distinguished from recommendations and open decisions.

## 3. Terminology and required resolution rules

The following terms make the owner's rulings precise:

- **Main agent:** a non-minion session and its run-level interactions, including pre-session authentication and startup output.
- **Minion:** a child session opened through the minion machinery. Its messages use the default verbiage, never the root personality.
- **Voice:** the resolved `personality.Voice` for a main session: its selected catalog, the `boring` fallback, its brief, level, and house rules.
- **Default verbiage:** the canonical `boring` wording. It is not an error state or an absence of language.
- **Grounded message:** a message resolved from the selected main personality when it defines the key, otherwise from `boring`. A user-defined personality need only override the keys it wants to change.
- **Unknown key:** a key absent from the canonical registry. It must fail in tests rather than being shown to a user as a raw key.

The resolution table is:

| Context | Message source |
| :--- | :--- |
| Main agent, selected personality defines the key | Selected personality's variant |
| Main agent, selected personality leaves the key out | `boring` default verbiage |
| Minion, any key | `boring` default verbiage |
| Unknown key | Development error caught by tests |
| Main-agent summary of a minion report | Main agent's selected personality or `boring` fallback |
| Minion report or direct minion output | `boring` default verbiage |

Model-generated main-agent replies are grounded through the main prompt's personality brief and fixed house rules. They should not be rewritten after generation merely to force a style; that would risk facts, code, and historical fidelity. Their behavior needs live evaluation in addition to deterministic message tests.

## 4. What is already strong

### 4.1 Catalog and fallback mechanics

`personality` has a clear canonical model:

- `boring/messages.md` is the baseline catalog.
- Other personalities may override a key or fall back to `boring`.
- Placeholder preservation is checked, so a variant cannot drop the facts carried by the default text.
- A nil `*Voice` behaves as `boring` (`personality/doc.go:14-20`).
- `Voice.choices` selects the personality's own variants and otherwise the resolved `boring` catalog (`personality/voice.go:500-507`).
- `Voice.Text` supports message variants and placeholder substitution (`personality/voice.go:399-419`).
- `Voice` is safe for concurrent use and avoids immediate repetition when a key has several variants (`personality/voice.go:56-69`, `:478-497`).

`Set` supports built-ins, user-defined personalities, and overrides of built-ins (`personality/voice.go:122-186`). Trusted projects can overlay message catalogs without replacing a personality's brief (`personality/override.go:91-147`).

This is the right foundation for the owner's fallback rule. It should be preserved rather than replaced with per-feature conditionals.

### 4.2 Selection, switching, and persistence

`/personality` already has the important first-class behavior:

- It is advertised and handled by the agent (`acpserver/commands.go:46`, `:129`).
- With no argument it lists the current personality and available personalities; with a name it switches (`acpserver/personality.go:209-230`).
- `_gobble/set_personality` follows the same switch path (`acpserver/personality.go:270-287`).
- A switch is persisted as a `gobble.personality` custom entry and reported to the client (`acpserver/personality.go:157-178`).
- Restore keeps the saved personality when its name remains available (`acpserver/agent.go:791-821`).
- The model receives the selected brief and fixed house rules (`acpserver/sysprompt.go:107-111`; `prompt/sections.go:151-172`).
- The switch response is rendered in the new voice (`acpserver/personality.go:253-267`).
- Level-5 selection has an explicit consent path and a `dry` fallback when consent is absent (`acpserver/personality.go:105-143`, `:181-197`).
- Only the user switches personality; there is no model tool for changing it.

The setting, run flag, shell completion, user personalities, and `gobble personality list|show|check|path|reset` complete the management surface (`internal/cli/personality.go`, `internal/cli/personalitycmd.go`).

### 4.3 Existing tests

The tests cover:

- canonical `boring` wording and key count (`personality/boring_test.go:134-143`);
- placeholder preservation, deliberate plain-text exceptions, widths, profanity, and borrowed-character guards (`personality/builtins_test.go:121-220`);
- switching to and from every built-in, aliases, persistence, ACP state and notification, prompt patches, and level-5 consent (`acpserver/personality_switch_test.go:135-253`, `:265-346`);
- run settings, flags, user-defined personalities, print fallback, and native CLI updates (`internal/cli/personality_run_test.go`);
- the explicit absence of a minion voice under a `snarky` root (`acpserver/minion_0076_test.go:479-483`).

The gap is not weak testing of the old design. It is that the old design permits ungrounded paths and has no cross-feature emission gate.

## 5. Current coverage by surface

| Surface | Current behavior | Assessment against the requirement |
| :--- | :--- | :--- |
| Main-agent model replies | Main prompt carries the selected brief and house rules | Grounded through the model prompt; requires live behavioral evaluation |
| Main-agent slash replies | Mixed catalog text and direct strings | Partial |
| Command descriptions and hints | Static strings outside the catalog | Not grounded |
| Native ambient and retry text | Uses a voice reconstructed from the global set | Voiced, but can diverge from the session's project-resolved voice |
| ACP permission requests | Agent sends hard-coded titles and options | Not grounded consistently across clients |
| Native permission presentation | Native CLI independently uses catalog labels | Voiced locally, but proves the client inconsistency |
| MCP and prompt notices | Direct title and description strings | Not grounded |
| Deferred discovery/output-limit notes | Rendered when queued, not when emitted | Can use an old personality after a switch |
| Replay | Historical model text is verbatim; replay labels are direct strings | History is correct to preserve; generated labels are ungrounded |
| Pre-session authentication | Forms and prompts are direct strings without a live session | Outside the session-only voice model |
| Minions | No personality brief or notification; default language | Correct under the owner's ruling |
| Machine and model-facing operational text | Deliberately plain | Excluded by the current MADR; changing it requires an explicit decision |

## 6. Findings in detail

### F1. Direct emission bypasses the personality catalog

`cmdTurn.text` is a useful seam, but `cmdTurn.say` accepts any string (`acpserver/commands.go:83`). A feature can therefore produce an ungrounded response simply by formatting and passing a string.

Examples include:

- model selection errors and default persistence:
  - `acpserver/commands.go:382`, `:391`, `:400`, `:444`, `:463-466`;
- provider and model reports:
  - `acpserver/choice.go:449-455`, `:478-483`, `:503`;
- output-limit status:
  - `acpserver/outputlimit.go:339-362`;
- MCP and schema notices:
  - `acpserver/mcp.go:167-191`, `:240`;
- replay labels and errors:
  - `acpserver/history.go:481-484`, `:510-517`, `:528-535`;
- native local command output and errors:
  - `internal/cli/slash.go:100-104`, `:121-123`.

These are not only legacy paths. MCP is a continuing feature area, and minion work demonstrates that new session types can be added with an explicit personality decision. Without an emission gate, each future feature must remember the rule unaided.

**Recommendation:** make the ordinary emission API accept a typed message, not an arbitrary string. Permit free-form content only under an explicit classification such as model-generated, historical, machine, or third-party factual content. Do not ban `fmt.Sprintf` itself; facts still need formatting. Enforce the rule where text becomes an ACP update, notice, permission request, or native session result.

### F2. Some cataloged families are deliberately plain in every personality

`personality/builtins_test.go:33-52` deliberately leaves the following on `boring` for every built-in personality:

- trust replies;
- permissions replies;
- permission-prompt wording;
- the transcript reprint notice.

This is not a missing variant accident. It is an intentional exception in the current design. A requirement that every main-agent message be grounded therefore requires an explicit decision about these exceptions as well as new code.

**Recommendation:** retain only exceptions the owner explicitly approves in the amended record. A new feature must not be added to `leftBoring` merely to avoid writing variants. The canonical `boring` text remains available as fallback for user-defined personalities; it need not be forced for built-in personalities.

### F3. Clients receive a name, not the session's resolved voice

The agent resolves a session's voice using trusted-project overlays (`acpserver/personality.go:63-75`). The native CLI reconstructs its own voice from the global set using only the notification's name:

- `internal/cli/line.go:429-436`;
- `internal/cli/personality.go:52-59`;
- `internal/cli/print.go:109-112`.

The result can be two different voices in one session:

- agent command replies use the project-resolved catalog;
- native spinner, ambient, retry, and permission text uses the global catalog.

The new-session welcome can also be emitted before a new session has supplied its resolved project voice (`internal/cli/line.go:137-155`).

External clients have no way to close this gap. `acpext.PersonalityNotice` contains only `sessionId`, `name`, and `level` (`acpext/types.go:123-129`). A name and level do not describe a user-defined catalog or a project overlay.

**Recommendation:** publish a resolved-voice snapshot, including the canonical name, level, and resolved message variants, with a revision if clients need cache invalidation. Construct native and external client voices from that snapshot, not from the name alone.

A resolved catalog provides the same language, not necessarily the same randomly selected variant. Messages shared by the agent and client, such as permission options, should be rendered by the agent when exact text consistency matters. Client-owned ambient messages can use the snapshot locally. If identical variants are required everywhere, the contract must carry the selected variants or a deterministic selection seed instead.

Because `acpext` is an independently tagged module, this contract change needs its own record and tag before the root module uses it, as `AGENTS.md` requires.

### F4. Permission wording is inconsistent across clients

The agent hard-codes permission titles and option labels in:

- `acpserver/question.go:56-84`;
- `acpserver/grants.go:122-150`;
- `acpserver/modes.go:260-281`;
- `acpserver/trust.go:99-107`;
- `acpserver/personality.go:117-123`.

The native CLI independently substitutes catalog labels (`internal/cli/permission.go:78-136`). Other ACP clients receive the agent's hard-coded strings. The same session can therefore display different wording depending on the client.

**Recommendation:** resolve protocol-shared permission text in the agent against the main session's voice. The native CLI should lay out and sanitize that text, not independently choose a different catalog. Questions that the owner decides must remain plain need an explicit exception in the record; the current MADR's plain-question rule cannot silently coexist with a literal "all messages" requirement.

### F5. Deferred messages can retain an old personality

`acpserver/observation.go:172-195` stores pending notes as strings. `acpserver/outputlimit.go:183-220` does the same for the output-limit note. Rendering happens before the eventual ACP emission.

A personality switch between those steps sends the old voice. This is a live-message issue, not a historical-replay issue.

**Recommendation:** queue a message key and arguments, and resolve them at emission time. Continue to replay historical assistant messages verbatim; only newly generated presentation labels need the current voice.

### F6. Command metadata is outside the voice system

Built-in command descriptions and hints are static strings (`acpserver/commands.go:30-49`). `/help` prints them directly (`acpserver/commands.go:168-178`). Native local commands follow the same pattern (`internal/cli/slash.go:19-30`, `:128-152`).

`/personality` itself advertises a built-in-only hint even though the command accepts user-defined personalities. A personality switch sends the personality notification but not a fresh `available_commands_update` (`acpserver/personality.go:162-178`), so voiced command metadata would become stale without an additional update.

The native line editor completes command names and `@paths`, not personality names (`internal/cli/slash.go:232-270`).

**Recommendation:** give every built-in command message keys for its description, hint, and responses; resolve advertised descriptions with the session voice; resend the command list after a switch. Use `[name]` or a session-derived hint for `/personality`. Argument completion is a useful first-class enhancement but is separable from message correctness.

### F7. Pre-session messages are outside the session-only voice model

Authentication forms and elicitations construct text without a `liveSession`, for example:

- `acpserver/authsignin.go:72-83`;
- `acpserver/authsignin.go:417-475`.

These are main-agent interactions, not minions, so the owner's main-agent requirement covers them. The current voice model cannot reach them because it starts only with a live session.

**Recommendation:** define a run-level fallback voice for startup and pre-session interactions, then replace it with the session's resolved voice when a session opens. Do not create a synthetic minion or session solely to render authentication text.

### F8. Minions already implement the required exclusion

Minion prompts deliberately contain no personality (`prompt/minion.go:35-41`). Minion start frames omit commands and the personality notification (`acpserver/commands.go:742-764`). `acpserver/minion_0076_test.go:479-483` proves no voice under a `snarky` root.

This is exactly the behavior the owner subsequently required. It should not be changed to inherit the root voice.

**Recommendation:** keep the minion prompt and start-frame behavior. Add or retain conformance assertions that a minion receives:

- no root personality brief or message catalog;
- no personality notification;
- no level-5 consent flow;
- no personality switch initiated by the root;
- default-verbiage messages only.

The main agent's summaries of those reports remain main-agent output and use the main personality.

### F9. The requested coverage changes the accepted scope

`0022-MADR` currently excludes several categories from personality:

- D2: permission questions, reference text, machine output, and model-facing text;
- D10: the level-5 consent question is plain;
- D14: tool results, tool errors, compaction prompts, summary bodies, and prompt-update framing stay plain.

A literal "every message of every type" requirement contradicts those decisions. It cannot be implemented honestly as a mere cleanup of missed variants.

The recommended practical scope is:

> Every natural-language, user-facing message generated for a main-agent interaction uses the main session's resolved personality. Minions use `boring`. Machine payloads, operational tool results, code and project content, and verbatim historical messages remain unchanged. Any exception to that main-agent rule is explicit in the amended record.

Whether consent questions and model-facing operational text join the voiced set is a review decision, not something this report decides.

## 7. Recommended target architecture

### 7.1 A typed, deferred message

Introduce a small message value in `personality`:

```go
type Message struct {
    Key  Key
    Args Args
}
```

Its important property is not the struct shape; it is that rendering is deferred until emission. A message created by discovery, MCP, a command, or an output-limit watcher carries meaning and facts, not a prematurely selected voice.

Unknown keys must be loud in tests. The current `Voice.Text` behavior of returning the key text when no variants exist (`personality/voice.go:399-407`) should not become a production fallback. Production may log and safely fall back after validation, but the conformance suite must reject the missing registry entry.

### 7.2 Main-session and run-level speakers

Use two related scopes:

- a **run-level speaker** for pre-session authentication and startup;
- a **main-session speaker** for every live non-minion session.

The main-session speaker owns:

- command replies and descriptions;
- notices;
- permission text;
- deferred notes;
- startup and replay-generated labels;
- native-facing status text where the agent supplies it.

Minions do not need a personality speaker. Their existing default-language behavior is the explicit alternative.

### 7.3 Typed emission boundaries

Change ordinary output helpers to accept messages:

- `cmdTurn.say` accepts `Message` rather than `string`;
- notice titles and descriptions use messages;
- permission titles and options use messages;
- pending notes store messages;
- structured reports use keyed headings, instructions, and error framing, with factual values inserted as data.

The low-level ACP `updates.send` still needs to carry model-generated and structured updates. An architectural test should permit raw text only at designated model, history, machine, and third-party content boundaries.

### 7.4 Resolved-voice snapshots for clients

A resolved snapshot should include enough information to construct the same voice without reading the user's configuration:

- canonical name and level;
- resolved variants for the registered keys, leads, and ambient messages;
- a revision or generation for cache invalidation.

The native CLI and external clients use that snapshot for client-owned UI text. The agent renders shared protocol text itself where exact wording must match.

Review should consider catalog size and cache behavior. Embedding a snapshot in each personality notification is simple and avoids re-entrant requests. A versioned fetch is an alternative if measured payloads warrant it; it needs a lifecycle that does not block notification handling.

### 7.5 Personality-aware command registration

A command definition should include message keys for its description, hint, and replies alongside its handler. The existing advertisement-subset test can then be extended to prove that every advertised command also has a valid description key and complete catalog coverage.

`availableCommands` resolves descriptions for the current main session. A successful personality switch republishes them. Native local commands need the same treatment for help and their own responses.

### 7.6 No personality post-processing of model or historical content

Do not run a second model over every assistant response to enforce style. That would add latency and cost and could alter facts, code, or citations. Continue to ground main-agent output through the prompt and evaluate it live.

Do not rewrite stored assistant text during replay. Personality is not retroactive. Replay-generated framing can use the current voice; the historical body stays exact.

## 8. `/personality` as a first-class feature

The command already meets much of that standard. Completing it requires consistency rather than a second command system:

| Area | Current state | Remaining recommendation |
| :--- | :--- | :--- |
| Discovery | Advertised agent command | Keep |
| Switching | Slash command and ACP extension share one path | Keep |
| Persistence | Custom session entry restored on resume | Keep |
| Model behavior | Brief and house rules reach the main prompt | Keep and evaluate live |
| User control | No model tool changes personality | Keep |
| Custom personalities | Supported, with `boring` fallback | Keep and propagate resolved snapshots |
| Command responses | New voice is used after a switch | Keep |
| Hint | Built-ins only | Use `[name]` or derive from the session set |
| Command metadata | Static descriptions | Resolve and republish in the current voice |
| Name normalization | Slash path can retry lower case; flag and setting differ | Review for one consistent rule |
| Argument completion | Shell completion exists; line-editor argument completion does not | Add through a generic completion mechanism if prioritized |
| Level-5 consent | Plain consent and `dry` fallback | Keep unless the owner explicitly changes D10 |

First-class also means future features treat personality as part of their definition. A new slash command is incomplete when it has only a name and handler; it also needs message keys, variants or an intentional `boring` fallback, resolved-client propagation, and conformance coverage.

## 9. Conformance and test recommendations

### 9.1 Deterministic message conformance

Add a suite whose ordinary assertion is that a message equals one of the selected voice's variants for its key, or the `boring` default when the selected personality deliberately leaves that key out.

Cover at least:

1. every built-in command's description and response classes;
2. every natural-language MCP notice and future reconnect response;
3. trust, permissions, and permission-prompt text after the exception review;
4. retry, compaction, output-limit, and discovery messages;
5. startup and pre-session authentication;
6. replay-generated labels, with historical assistant bodies unchanged;
7. native local command output;
8. deferred messages after a personality switch;
9. resume, fork, and clone, proving new framing uses the current voice and old bodies stay exact;
10. machine and JSON output, proving no personality text leaks into protocol fields.

### 9.2 Cross-client consistency

Use a project override and a user-defined personality to prove:

- the agent uses the selected or project-overridden variant;
- the native CLI uses the same catalog for ambient, retry, and permission text;
- an external ACP client can reconstruct the same catalog from the session contract;
- shared protocol text is identical across clients;
- a personality switch updates the resolved snapshot and advertised command descriptions;
- no fallback to the global catalog occurs when the session uses a project overlay.

### 9.3 Minion exclusion

Under every root personality, including `bombastic`, assert that minions:

- have no root personality brief in their prompts;
- use default-verbiage messages;
- receive no personality notification or command advertisement;
- trigger no level-5 consent flow;
- never alter the root voice;
- leave the main agent's summary of their reports in the main voice.

No minion personality-inheritance test should be added.

### 9.4 Architectural enforcement

Add a production-code gate over emission sites. Direct creation of agent-message text, notices, and permission text is allowed only in the designated speaker adapters or explicit content classifications. A test that merely checks catalog keys while leaving these bypasses legal would not establish the owner's requirement.

New regression checks must be observed failing against a deliberately broken implementation in a scratch copy, following the repository rule. Examples include removing a catalog key, bypassing the speaker, dropping the project snapshot, and accidentally giving a minion the root voice.

### 9.5 Live model evaluation

Deterministic tests cannot prove that a model follows its brief. Extend the live evaluation in [0022-GATES-voice-live-evaluation.md](0022-GATES-voice-live-evaluation.md) to cover:

- main-agent responses under each built-in personality;
- facts preserved under errors and destructive requests;
- user-defined fallback to `boring`;
- no personality in project files, code, comments, commits, or documentation;
- no personality leakage into minion output;
- main-agent summaries of minion reports retaining the main voice.

## 10. Implementation considerations and risks

These are considerations for a later PLAN, not an approved implementation sequence.

- **Blast radius:** command replies, permissions, MCP notices, discovery/output-limit notes, replay, native local commands, and client contracts all need conversion. A central speaker reduces repeated edits but does not remove the inventory work.
- **Compatibility:** `boring` must retain the current default text so existing golden files and machine consumers remain stable.
- **ACP contract:** resolved snapshots require an `acpext` change and tag. Clients that only understand name and level need a defined compatibility path.
- **Payload size:** resolved catalogs are larger than name/level notifications. Measure built-in and user catalogs before choosing inline snapshots versus a versioned fetch.
- **Variant consistency:** a shared catalog does not guarantee identical random variants. Agent-render shared protocol messages; use snapshots for client-owned text unless identical variants are a requirement.
- **Startup ordering:** a new main session's welcome must wait for the resolved session voice if project overlays are to apply.
- **Concurrency:** deferred messages need current-voice resolution at emission, while `Voice` continues to protect variant selection for concurrent use.
- **Token cost:** minions gain no personality tokens under the owner's ruling. Main-agent token cost remains a trade-off already recorded in `0022-MADR` D18.
- **Safety and accuracy:** consent language, model-facing operational text, and historical content need explicit boundaries, not accidental changes caused by a broad string replacement.
- **Test duration:** the focused suites already take about two minutes each for `acpserver` and `internal/cli` on this host. New conformance tests should use narrow fixtures and avoid unnecessary full-session repeats.

## 11. Review questions

1. Does "all main-agent messages" include consent and permission questions, or do the plain-question rules in `0022-MADR` D2 and D10 remain explicit exceptions?
2. Does it include model-facing operational text such as tool results and compaction content? The recommendation is to keep those plain for accuracy and token cost.
3. Is the recommended boundary—verbatim historical bodies, current-voice replay framing—accepted?
4. Should resolved catalogs be inline personality notifications, or fetched by revision after measuring their size?
5. Should command descriptions and hints vary by personality, with `available_commands_update` resent after every switch?
6. Should `/personality` use the generic hint `[name]`, and should name normalization be consistent across slash command, setting, and flag?
7. Which currently deliberate `leftBoring` exceptions remain approved?
8. Is an inline unknown-key failure in tests plus a safe logged fallback in production the desired behavior?

The minion and fallback questions are settled and are not open: **minions always use `boring`; main-agent missing keys fall back to `boring`; unknown keys are development errors.**

## 12. Recommended review outcome

The strongest parts of the current implementation should be retained: the canonical catalog, `boring` fallback, session persistence, main prompt briefs, fixed house rules, user and project customization, consent, and the user-only slash switch.

The review should focus on four architectural gaps:

1. arbitrary strings can bypass the voice at emission;
2. clients do not receive the resolved voice;
3. some messages are rendered too early or deliberately excluded without a current owner decision;
4. command metadata and pre-session interactions are outside the model.

A future MADR/PLAN should define the exact content exceptions, introduce typed deferred messages and main/run speakers, propagate resolved voices, and add an emission gate and cross-client conformance suite. It should leave minion prompt behavior unchanged and require every new feature to include personality message coverage as part of its definition of done.
