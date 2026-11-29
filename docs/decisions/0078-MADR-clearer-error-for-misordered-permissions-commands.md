---
status: accepted
date: 2026-11-29
decision-makers: repository owner
consulted: "gobble at `04a46c8`"
informed: none
---
<!-- markdownlint-disable MD013 MD024 MD033 MD036 MD060 -->

# Clearer error for misordered permissions commands

Associated PLAN: [0078-PLAN-clearer-error-for-misordered-permissions-commands.md](0078-PLAN-clearer-error-for-misordered-permissions-commands.md)

*(2026-11-29, Amendment 1, record pass 2: the missing-cases review and the owner's rulings on O1, O2, O3 and P4b; the suggested command goes in
a code span, the two keys are joined by a blank line, and a scope followed by `remove` takes the usage reply. No row is open. See "Amendment 1"
at the end. The text above it is unchanged but for dated annotations.)*

*(2026-11-29: accepted. The owner, quoted exactly: **"Approve both and build now (Recommended)"**, the option's text: "One builder, 0078 then
0079 in the gobble tree; tests and plants, review, my gate, staged for your commit; they ship in v0.12.0.")*

## Context and Problem Statement

The owner's report, quoted exactly: "asssess the gobble /permission command implementation, it does not work. /permissions global allow does
nothing. it should full auto mode."

### What gobble does, checked at `04a46c8`

* **F1. The grammar.** `cmdPermissions` (`acpserver/permissions.go:24-37`) splits its arguments on white space and takes four branches: none
  lists the rules (`:27-28`); `remove N` with exactly two words removes one (`:29-30`); a first word of `allow`, `ask` or `deny` with at least one
  more word adds a rule (`:31-32`); anything else prints `permissions.usage` (`:33-34`). A scope word is read only as the **last** word, and
  only when there are at least three words (`addRule`, `:135-137`, against `scopeSession`, `scopeProject`, `scopeGlobal`,
  `acpserver/rules.go:235-237`).
* **F2. The owner's input.** `/permissions global allow` starts with `global`, so it takes the default branch and prints the usage text
  (`personality/builtin/boring/messages.md:317-320`). Nothing is added. The usage text does name the form, but not that the scope goes last,
  and says nothing about full auto.
* **F3. The reverse order is silently wrong too.** `/permissions allow global` has two words, so `:135` does not strip the scope; `ParseSpec`
  (`permission/rules.go:85-110`) accepts `global` as a tool name, and a session rule `allow: global` is added and reported as
  `Added allow: global (session).` No built-in tool is named `session`, `project` or `global`, and an MCP tool's name is
  `mcp__<server>__<tool>` (`mcpclient/name.go:20`), so the rule matches nothing.
* **F4. Full auto exists already, two ways.**
  * **Bypass mode.** `permissions.allowBypass` (`internal/config/keys.go:106`: `KindBool`, default false, `ScopeGlobalOnly`, `ReadSession`)
    offers the `bypass` mode (`acpserver/modes.go:41-46`), "Ask nothing but gobble's own limits; deny rules still refuse." (`:36`). It is read
    when a session starts, so it takes effect in a new session, then `/mode bypass` (or `--mode bypass`). The brief cited `keys.go:99`; at
    `04a46c8` the line is `:106`.
  * **`/permissions allow * global`.** Three words, so the scope is stripped (`:135`) and `ParseSpec` takes `*`. The rule is appended to the
    global file; `match` (`permission/rules.go:241-257`) treats `*` as any tool name, `external_directory` included, and the last matching rule
    over the layers (global, project, store, session) decides, so a project's or the session's own rule still wins. gobble's limits apply after
    the rules either way (`permission/rules.go:325-350`).
* **F5. Who carries the text.** Only `boring` carries `permissions.*` keys: `dry`, `snarky` and `bombastic` have none (0 matches each), on
  purpose: `/permissions`' replies are fact keys every built-in leaves to boring (`personality/builtins_test.go:37-48`, `factKeys`; 0005-PLAN
  F6-2b decision H). `TestBoringIsTodaysText` pins boring's text word for word (`personality/boring_test.go:87-88`, `:129-139`).
* **F6. Tests today.** `TestPermissionsCommand` (`acpserver/answers_test.go:403`) pins `/permissions frob` to the usage text (`:442`) and the
  three add forms (`:438-440`).
* **F7. The docs.** There is no permissions guide. Permissions are documented in `docs/guides/terminal-mode.md`'s "Permissions" section
  (`:108-142`; the command at `:137-139`), its command table (`:84`) and modes (`:89-106`), and in the README's "Permissions, modes and trust"
  (`README.md:127-148`, the command at `:134`, bypass at `:139-141`) and its slash-command table (`:262`). Neither says the scope goes last or
  how to get full auto. `docs/architecture.md:61-66` describes the command and bypass.
* **F8. The command hint** is `[remove N | allow|ask|deny RULE]` (`acpserver/commands.go:48`); 0024-MADR shortened it on purpose
  ([0024-MADR-cli-mode-polish.md](0024-MADR-cli-mode-polish.md), `:61`), and `acpserver/testdata/session.golden:4` and
  `internal/cli/render/commands_test.go:18-55` pin it.

### The owner's ruling

Quoted exactly: **"Docs and a clearer error only"**. No new behaviour: no new command form and no new mode. A misordered form gets a specific
message that names the right form and points full auto to `permissions.allowBypass: true` plus `/mode bypass`, mentioning
`/permissions allow * global`.

## Decision Drivers

* The ruling: a clearer error and docs, nothing else.
* A person who typed the scope first should see their own words in the right order, so the fix is a copy, not a lesson.
* `/permissions`' replies are facts a person acts on: boring's words for every personality (F5).
* No change to a form that works today (F1's three working branches).

## Considered Options

* **A. A specific reply for a scope-first form, with the user's words reordered, followed by a full-auto line.** Two new fact keys.
* **B. Extend `permissions.usage` only** with "the scope goes last" and the full-auto line, for every wrong form.
* **C. Accept a scope-first form** as if written in order.

## Decision Outcome

Chosen option: "A. A specific reply for a scope-first form, with the user's words reordered, followed by a full-auto line", because it is the
ruling's clearer error: the reply names exactly what to type, and the full-auto line answers the report's "it should full auto mode". B
gives every wrong input the same longer text and never shows the user's own words in order. C is new behaviour, which the ruling excludes.

Three cases the ruling does not settle are open (O1 to O3), so the record is `proposed`. *(2026-11-29: the owner ruled all three, see
Amendment 1; the `permissions.misordered` text below is superseded by row P18's.)*

### The replies

Two new keys, boring's text, fact keys left to boring by every built-in personality:

* `permissions.misordered`, placeholders `{effect}`, `{rule}`, `{scope}`:

  ```text
  The scope goes last: /permissions {effect} {rule} {scope}.
  ```

* `permissions.full_auto`, no placeholders:

  ```text
  For full auto, set permissions.allowBypass: true in the global settings (gobble config set permissions.allowBypass true), then /mode bypass in a new session: it asks nothing, but deny rules and gobble's limits still hold. /permissions allow * global instead allows every tool in every project, unless a project's or the session's own rule says otherwise, and within gobble's limits.
  ```

A scope-first reply is `permissions.misordered` then, on the next line, `permissions.full_auto`. `{effect}` is the user's effect word, or
`allow|ask|deny` when the second word is not one; `{rule}` is the words after the effect word joined by single spaces, as `addRule` joins them
(`acpserver/permissions.go:138`), and `RULE` when there are none or when the second word is not an effect (P6 ignores the words after a
non-effect).

### State table

| Row | Condition (input after `/permissions`) | Status | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- | :--- |
| P1 | none | decided | the rules list, unchanged | `TestPermissionsCommand`'s list, unchanged | none (unchanged) |
| P2 | `remove N` | decided | unchanged | `TestPermissionsCommand`'s remove cases, unchanged | none (unchanged) |
| P3 | `allow\|ask\|deny RULE… [session\|project\|global]`, at least one rule word before an optional last scope word; `allow * global` among them | decided | added, unchanged; `allow * global` adds `allow: *` to the global file, and a tool call the defaults would ask is then allowed | `TestPermissionsCommand`'s add cases, unchanged; `TestPermissionsMisordered_0078/allow_star_global` | PP1 |
| P4 | a scope word, then an effect word, then one or more words: `global allow bash(git *)`, `project deny read(.env)`, `session ask x y` | decided | `The scope goes last: /permissions allow bash(git *) global.` then the full-auto line; nothing is added (the list is unchanged) | `…/scope_effect_rule` | PP2 |
| P5 | a scope word, then an effect word, nothing more: `global allow`, `project deny` | decided | `The scope goes last: /permissions allow RULE global.` (`deny RULE project`) then the full-auto line; nothing added | `…/scope_effect` | PP3 |
| P6 | a scope word alone, or followed by a word that is not an effect: `global`, `global frob x`, `project remove 1` | decided | `The scope goes last: /permissions allow\|ask\|deny RULE global.` then the full-auto line; nothing added *(2026-11-29, Amendment 1: `project remove 1`, a scope then `remove`, takes P8's reply instead, row P20; the text is in a code span, row P18)* | `…/scope_only`, `…/scope_unknown` | PP4 |
| P7 | an effect word and a scope word only: `allow global` (F3) | **open (O1)** *(2026-11-29: decided, Amendment 1, row P7a)* | | | |
| P8 | any other wrong form: an unknown first word (`frob`, `auto`, `bypass`), an effect alone (`allow`), `remove` without one number | **open (O2)** for whether the full-auto line follows; the usage text itself is unchanged *(2026-11-29: decided, Amendment 1, row P8a)* | | | |
| P9 | case: `Global allow x`, `ALLOW x` | decided | words match exactly, as `addRule`'s scope test does (`:135`) and the effect branch does (`:31`): these take P8's path, not P4's | `…/case_sensitive` | PP5 |
| P10 | the two new keys | decided | in `personality/keys.go` (`Keys` and the `/permissions` block), boring's `messages.md` after `permissions.usage`, pinned in `todaysText` (`personality/boring_test.go`), and added to `factKeys` (`personality/builtins_test.go:45-48`) so every built-in leaves them to boring; no other personality file gets them | `TestBoringIsTodaysText`, `TestBuiltinsFactsRule` (both with the two keys added) | PP6 |
| P11 | a session speaking `dry` (or `snarky`, `bombastic`) | decided | the same boring text, word for word | `…/dry_speaks_boring` | PP7 |
| P12 | the command the full-auto line names | decided | `gobble config set permissions.allowBypass true` exits 0 and `gobble config get permissions.allowBypass` prints `true`; a session that starts afterwards offers `bypass` (already pinned by `acpserver/modes_rules_test.go:57-75`) | `TestFullAutoCommand_0078` (internal/cli) | PP8 |
| P13 | the command hint (F8) | out of scope | 0024-MADR chose the short hint; the golden and the render test pin it | none | |
| P14 | a scope word in the middle: `allow global bash` | out of scope | unchanged: `ParseSpec` refuses `global bash` ("names no tool"), printed as `permissions.bad` | none | |
| P15 | `/mode bypass` without `permissions.allowBypass` ("Unknown mode \"bypass\"…") | out of scope | follow-up FU1 | none | |
| P16 | docs | decided in part | README `:134` gains the scope-last form and the full-auto pointer; README `:262` and `terminal-mode.md:84` show `allow\|ask\|deny RULE [session\|project\|global]`; `docs/architecture.md:61-62` names the misordered reply; **where the full guide text lives is open (O3)** *(2026-11-29: decided, Amendment 1, row P16a)* | the PLAN's docs rows | |

### Open cases

**O1. `allow global`: an effect and a scope word, no rule (P7, F3).** Today it adds a session rule for a tool named `global`, which matches nothing.

1. **Treat it as a missing rule (Recommended).** Reply `The scope goes last: /permissions allow RULE global.` and the full-auto line; nothing is
   added. Test `…/effect_scope`; plant: the branch removed, so the rule is added again. Cost: an input that today "succeeds" now refuses. A tool
   literally named `global` can still be given a rule with an explicit scope (`/permissions allow global session`). It is an error path, but it
   changes what an existing input does, so it is the owner's call under "no new behaviour".
2. **Keep it as today.** The docs say the rule comes first. Cost: the reverse of the owner's mistake still adds a useless rule and says "Added".
3. **Add the rule and append the misordered line as a warning.** Cost: a rule nobody meant is still added, and the reply is both success and
   error.

**O2. Other wrong forms (P8): does the full-auto line follow the usage text?**

1. **Yes: the usage reply is `permissions.usage` then `permissions.full_auto` (Recommended).** `permissions.usage`'s own text is unchanged, so
   its pin and `answers_test.go:442` stay; `/permissions auto` or `/permissions bypass`, likely attempts at full auto, get the pointer. Test
   `…/usage_has_full_auto`; plant: the second line dropped.
2. **No: only scope-first forms get the pointer.** Cost: `/permissions bypass` still prints only the usage text.
3. **A dedicated reply for a few full-auto words** (`auto`, `bypass`, `yolo`, `all`). Cost: a word list to maintain, and a new key.

**O3. Where the permissions guide text lives (P16, F7).** There is no `docs/guides/permissions.md`.

1. **`terminal-mode.md`'s "Permissions" section is the guide (Recommended).** It gains the three forms with the scope last, the misordered
   reply, and a "Full auto" paragraph (bypass, then `allow *`), and `docs/README.md`'s "I want to…" gains a "run without permission questions"
   row pointing at it. Cost: none new; ACP-client users read a "terminal" guide for a command both use.
2. **A new `docs/guides/permissions.md`**, the section moved there and linked from the README and `terminal-mode.md`. Cost: a new guide, its index
   rows and links; the terminal guide loses a section its readers expect.
3. **Both: a short new guide for rules and full auto, the terminal section kept for the prompt keys.** Cost: two places to keep in step.

### Consequences

* Good, because the owner's input now says exactly what to type, and the report's "full auto" is answered where it was asked.
* Good, because every form that works today works the same (P1 to P3).
* Neutral, because the replies are boring's in every built-in personality, as every `/permissions` reply is.
* Bad, because the full-auto line is long; it is printed only on a wrong form (and, under O2 option 1, with the usage text).

### Confirmation

The PLAN's tests, one per decided row, each with a plant on a scratch clone that its row's test catches; `make check-records`; the docs rows.

## Pros and Cons of the Options

### A. A specific reply, user's words reordered, then the full-auto line

* Good, because the reply is copyable.
* Good, because the usage text and its pins stay.
* Bad, because two new keys.

### B. Extend the usage text only

* Good, because one key changes.
* Bad, because the user's words are never shown in order, and `TestBoringIsTodaysText`'s pin and every usage reply change.

### C. Accept a scope-first form

* Good, because the owner's input would just work.
* Bad, because it is a new command form, which the ruling excludes.

## More Information

* Follow-ups, not built here: **FU1.** `/mode bypass` without `permissions.allowBypass` says only "Unknown mode" (`acpserver/commands.go:566`,
  pinned at `acpserver/modes_rules_test.go:75`); it could name the setting. **FU2.** The hint (F8) cannot show the scope at its current length.
* Records: 0005-PLAN F6-2b decision H (`/permissions`), F6-4 (modes), 0022-MADR D17 (fact keys left to boring),
  [0024-MADR-cli-mode-polish.md](0024-MADR-cli-mode-polish.md) (the hint).

## Amendment 1 (2026-11-29): the owner's rulings and the missing-cases review

The missing-cases review returned NOT YET. The owner's rulings, relayed by the coordinator, quoted exactly:

* O1: **"Treat it as a missing rule (Recommended)"**.
* P4b, a scope word at both ends: **"Drop the trailing scope from the rule (Recommended)"**.
* O2: **"Usage, then the full-auto line (Recommended)"**.
* O3: **"The Permissions section of the terminal-mode guide (Recommended)"**.

### The replies, as amended

`permissions.misordered` puts the suggested command in a code span, so a client that renders Markdown shows a rule's `*` as typed:

```text
The scope goes last: `/permissions {effect} {rule} {scope}`.
```

`permissions.full_auto` is unchanged. Two keys in one reply are joined by a blank line, `\n\n`, and the reply ends `\n` as every
`/permissions` reply does (`acpserver/permissions.go:28-34`). The blank line follows `listRules`, which separates its blocks the same way
(`:58`, `:72`): the catalog joins a key's own lines into one paragraph (boring's two-line `permissions.usage` is pinned as one line,
`personality/boring_test.go:87-88`), and a single `\n` would let a Markdown client run the two keys together.

### Added rows

| Row | Condition (input after `/permissions`) | Status | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- | :--- |
| P4b | a scope word first and a scope word last: `global allow x global`, `global allow x project`, `global allow global` | decided (the owner: "Drop the trailing scope from the rule (Recommended)") | the trailing scope word is dropped from `{rule}` and the leading one is `{scope}`: `` The scope goes last: `/permissions allow x global`. ``; with nothing left, `` `/permissions allow RULE global` ``; then the full-auto line; nothing added | `…/scope_both_ends` | PP9 |
| P7a | `allow global`, an effect and a scope word only (supersedes P7) | decided (the owner: "Treat it as a missing rule (Recommended)") | `` The scope goes last: `/permissions allow RULE global`. ``, a blank line, the full-auto line; nothing is added. A tool named `global` takes a rule with an explicit scope (`/permissions allow global session`) | `…/effect_scope` | PP12 |
| P8a | any other wrong form (supersedes P8) | decided (the owner: "Usage, then the full-auto line (Recommended)") | `permissions.usage`, unchanged, a blank line, the full-auto line | `…/usage_has_full_auto`; `answers_test.go:442` unchanged (it checks a prefix) | PP13 |
| P16a | where the guide text lives (supersedes P16's open part) | decided (the owner: "The Permissions section of the terminal-mode guide (Recommended)") | `docs/guides/terminal-mode.md`'s "Permissions" section gains the forms with the scope last, the misordered reply, and a "Full auto" paragraph; `docs/README.md`'s "I want to…" gains a row pointing at it (the coordinator's file) | the PLAN's docs rows | |
| P17 | a rule with two `*`: `global allow bash(rm * *)` | decided | `` The scope goes last: `/permissions allow bash(rm * *) global`. `` exactly, the stars inside the code span | `…/two_stars` | PP10 |
| P18 | the code span and the join | decided | the amended `permissions.misordered` text above; `\n\n` between keys; `\n` at the end | `TestBoringIsTodaysText` (the amended text); every `_0078` case asserts the whole reply | PP10, PP14 |
| P19 | the trailing scope differs from the leading one (`global allow x project`) | decided (follows P4b's ruling: the trailing word is dropped) | the leading scope is suggested: `` `/permissions allow x global` `` | `…/scope_both_ends` | PP9 |
| P20 | a scope word then `remove`: `global remove 1`, `project remove` (supersedes P6's `project remove 1`) | decided | P8a's reply: the usage text, a blank line, the full-auto line | `…/scope_remove` | PP11 |

No row is open. The record stays `proposed` until the owner accepts it.
