---
status: complete
date: 2026-11-29
associated-madr: "0078-MADR-clearer-error-for-misordered-permissions-commands.md"
---
<!-- markdownlint-disable MD013 MD024 MD033 MD036 MD060 -->

# Implement a clearer error for misordered permissions commands

Associated MADR: [0078-MADR-clearer-error-for-misordered-permissions-commands.md](0078-MADR-clearer-error-for-misordered-permissions-commands.md)

*(2026-11-29: drafted while the MADR is `proposed` with O1, O2 and O3 open. Nothing here runs until the owner rules them, accepts the MADR,
approves this PLAN and says `proceed`. Each open case's test and plant are listed under its options; the chosen one joins Phase 1.)*

*(2026-11-29, record pass 2: the owner ruled O1, O2, O3 and P4b (MADR Amendment 1). "Amendment 1: added steps" at the end joins Phase 1;
where it and the tables above differ, it governs. Still `proposed` until the owner approves it.)*

*(2026-11-29: approved. The owner, quoted exactly: **"Approve both and build now (Recommended)"**, the option's text: "One builder, 0078 then
0079 in the gobble tree; tests and plants, review, my gate, staged for your commit; they ship in v0.12.0." Built on `f49c42c`; the PLAN is
`in-progress`.)*

## Goal

`/permissions global allow bash(git *)` replies `The scope goes last: /permissions allow bash(git *) global.` and a line on how to get full
auto, and the docs say the scope goes last and how full auto works. Every form that works today works the same.

## Scope

### In scope

* `acpserver/permissions.go`: the scope-first branch in `cmdPermissions` (MADR P4 to P6, P9), and P7/P8 as O1 and O2 are ruled.
* `personality/keys.go`, `personality/builtin/boring/messages.md`: `permissions.misordered` and `permissions.full_auto` (P10).
* `personality/boring_test.go` (`todaysText`), `personality/builtins_test.go` (`factKeys`): the two keys added, as row P10 names.
* `acpserver/answers_test.go` (or a new `acpserver/permissions_0078_test.go`), `internal/cli/fullauto_0078_test.go`: the new tests.
* Docs: the rows below.

### Out of scope

* MADR P13 to P15; follow-ups FU1 and FU2.
* Any other personality's message file (F5: they leave fact keys to boring).
* Record 0077's staged work and the uncommitted 0076 files; this PLAN builds after the owner commits them.

## Implementation Steps

### Phase 0: re-ground

1. At the phase's base, confirm each line the MADR cites: `acpserver/permissions.go:24-37`, `:135-138`; `acpserver/rules.go:235-237`;
   `permission/rules.go:85-110`, `:241-257`, `:325-350`; `internal/config/keys.go:106`; `acpserver/modes.go:36`, `:41-46`;
   `personality/builtin/boring/messages.md:317-320`; `personality/keys.go:100-111`, `:156`; `personality/builtins_test.go:37-48`;
   `personality/boring_test.go:87-88`, `:129-139`; `acpserver/answers_test.go:403`, `:438-442`; `acpserver/commands.go:48`, `:566`;
   `README.md:127-148`, `:262`; `docs/guides/terminal-mode.md:84`, `:89-106`, `:108-142`; `docs/architecture.md:58-67`. Record any drift in the
   execution record; a drift that changes a row is a deviation (stop).
2. Confirm `dry`, `snarky` and `bombastic` still carry no `permissions.` key (each `messages.md`, a count that is shown to find boring's 11
   first).

### Phase 1: the reply

1. **Red.** Write the tests below. Run `go test ./acpserver -run 'TestPermissions' -count=1`, `go test ./personality -count=1` and
   `go test ./internal/cli -run TestFullAutoCommand_0078 -count=1` on this Mac (single packages). The `_0078` cases of P4 to P6, P9's
   `case_sensitive` (its "not the misordered text" half), P11 and P12 fail on their assertions at the base (`TestFullAutoCommand_0078` fails
   because boring has no `permissions.full_auto` text to take the command from); P3's `allow_star_global` passes at the base (it pins today's
   behaviour) and takes its red from PP1. Quote each failing line in the execution record.
2. **Code.**
   * `personality/keys.go`: `PermissionsMisordered Key = "permissions.misordered"`, `PermissionsFullAuto Key = "permissions.full_auto"` in the
     `/permissions` block, and in `Keys` after `PermissionsFailed`.
   * `personality/builtin/boring/messages.md`: the two sections, MADR "The replies" word for word, after `permissions.usage`.
   * `acpserver/permissions.go`: a case before `default`: the first word is one of the three scope words → `misordered(t, fields)`, which fills
     `{scope}` with it, `{effect}` with the second word when it is `allow`, `ask` or `deny`, else `allow|ask|deny`, and `{rule}` with the words
     after the effect joined by single spaces, else `RULE`; it says `permissions.misordered`, a newline, `permissions.full_auto`. Words match
     exactly (P9). The doc comment cites 0078-MADR P4 to P6.
   * As O1 and O2 are ruled (their options' tests and plants are in the MADR).
3. **Plants** (table below), each on a scratch clone at the phase's change.
4. **Docs step** (rows below), then the gates.

### Tests (one per decided row)

| Row | Test | Asserts |
| :--- | :--- | :--- |
| P1, P2, P3 | `TestPermissionsCommand` | unchanged and green |
| P3 | `TestPermissionsMisordered_0078/allow_star_global` | with `AddGlobal` set (as `TestPermissionsCommand` sets it): `/permissions allow * global` replies `Added allow: * (settings.yaml:N (global)).`; the global file's rules end with `allow: *`; a session's evaluation of `write` on a workspace path, which asks by default, is `allow` |
| P4 | `…/scope_effect_rule` | `/permissions global allow bash(git *)` replies exactly `The scope goes last: /permissions allow bash(git *) global.\n` + the full-auto line + `\n`; `project deny read(.env)` and `session ask x y` likewise; `/permissions` lists the same rules before and after |
| P5 | `…/scope_effect` | `global allow` → `… /permissions allow RULE global.`; `project deny` → `… /permissions deny RULE project.`; the full-auto line follows; nothing added |
| P6 | `…/scope_only`, `…/scope_unknown` | `global` → `… /permissions allow\|ask\|deny RULE global.`; `global frob x` and `project remove 1` the same with their scope; nothing added |
| P9 | `…/case_sensitive` | `Global allow x` and `ALLOW x` reply what P8 decides (the usage text) and do not contain `The scope goes last` |
| P10 | `TestBoringIsTodaysText`, `TestBuiltinsFactsRule` | the two keys in `todaysText` with the MADR's text; every built-in loads, leaving them to boring (`factKeys`) |
| P11 | `…/dry_speaks_boring` | after `/personality dry`, P4's input replies boring's exact text |
| P12 | `TestFullAutoCommand_0078` (internal/cli) | the command is taken from boring's `permissions.full_auto` text (between `(` and `)`); its arguments after `gobble` exit 0 in a fresh config home; `config get permissions.allowBypass` prints `true` |
| O1 opt 1 | `…/effect_scope` | if ruled: `allow global` replies `… /permissions allow RULE global.` + full-auto; nothing added |
| O2 opt 1 | `…/usage_has_full_auto` | if ruled: `/permissions frob` replies the usage text, a newline, the full-auto line; `answers_test.go:442` unchanged |

### Plants (each on a scratch clone, one production change, caught by its row's test)

| Plant | Change | Caught by |
| :--- | :--- | :--- |
| PP1 | `addRule`'s scope test (`:135`) drops `scopeGlobal` from its list | `…/allow_star_global` (the rule lands in the session) |
| PP2 | the scope-first case removed (falls to usage) | `…/scope_effect_rule` |
| PP3 | `{rule}` left empty instead of `RULE` | `…/scope_effect` |
| PP4 | `{effect}` filled with the second word whatever it is | `…/scope_unknown` (`frob` printed) |
| PP5 | scope words matched with `strings.EqualFold` | `…/case_sensitive` |
| PP6 | boring's `permissions.misordered` says "comes last" | `TestBoringIsTodaysText` |
| PP7 | a `permissions.misordered` variant added to `dry/messages.md` | `…/dry_speaks_boring` |
| PP8 | boring's full-auto command says `permissions.bypass` | `TestFullAutoCommand_0078` (`ExitUsage`, `unknown setting`); `TestBoringIsTodaysText` also fails, being P10's pin of the same text |

gobble has no `tools/plant.py`. Each plant is applied by a Python script in the scratch directory to a scratch clone at the phase's change, one
production change per plant, and the failing line is quoted in the execution record. No plant touches the shared tree.

### Docs rows to produce

* `README.md:134` — "`/permissions` lists, removes and adds rules" gains: the scope goes last (`/permissions allow RULE global`), and full auto
  is `permissions.allowBypass: true` then `/mode bypass` in a new session, or `/permissions allow * global`.
* `README.md:262`, `docs/guides/terminal-mode.md:84` — the command cell shows `[remove N\|allow\|ask\|deny RULE [session\|project\|global]]`.
* `docs/guides/terminal-mode.md:137-139` — the three forms, scope last, the misordered reply; a "Full auto" paragraph (as O3 is ruled).
* `docs/architecture.md:61-62` — "/permissions … adds one to any of the three" gains: a scope written first is answered with the form in order
  and how to get full auto.
* `acpserver/permissions.go:20-23` — the doc comment names the scope-first reply.
* `docs/README.md` — this pair's index rows, and O3 option 1's "I want to…" row (the coordinator).
* Searched before the docs step: `README.md`, `docs/README.md`, `docs/architecture.md`, `docs/guides/`, `personality/builtin/*/messages.md`,
  `acpserver/commands.go`'s descriptions.

## Verification

* Exit criterion: no blocker, every decided row tested, every plant caught, the docs rows returned.
* Single packages on this Mac as in step 1; `make pre-add-check FILES="…"` over the staged Go files.
* Full gates, one heavy run per host at a time: `~/.agents/skills/available-dev-hosts/scripts/run-heavy -- go test -count=1 ./...` on this
  Mac; `scripts/run-on-host --need linux --race -- make preflight race` (the Linux machine, never WSL; a fallback to this Mac does not count);
  `scripts/run-on-host --need windows -- make preflight`.
* `make check-records`, `make markdownlint`, and this pair linted on a scratch copy under the record profile (the repository's globs skip
  records); denyscan and the redact dry run on the staged set.
* `code-reviewer` on the staged code before the owner commits.

## Rollout and Rollback

Ships in the next gobble release. Rollback is reverting the commit: the two keys go with it, and every form that worked before still works.

## Amendment 1: added steps (2026-11-29)

They join Phase 1 and map to MADR Amendment 1's rows.

1. **Code, amended.** `misordered` drops a trailing scope word from the rule words when the first word is a scope (P4b, P19); a scope followed
   by `remove` goes to the usage reply (P20); `allow|ask|deny` followed only by a scope word goes to `misordered` with `{rule}` `RULE` and that
   scope (P7a); the default branch says `permissions.usage`, `\n\n`, `permissions.full_auto`, `\n` (P8a). Every two-key reply joins with `\n\n`
   and ends `\n` (P18). Boring's `permissions.misordered` is the amended text, with the code span.
2. **Tests changed.** Every `_0078` case above asserts the whole reply: `` The scope goes last: `/permissions …`. `` + `\n\n` + the full-auto
   line + `\n`. `…/scope_only` drops `project remove 1` (it moves to `…/scope_remove`).
3. **Tests added.**

   | Row | Test | Asserts |
   | :--- | :--- | :--- |
   | P4b, P19 | `…/scope_both_ends` | `global allow x global` and `global allow x project` → `` `/permissions allow x global` ``; `global allow global` → `` `/permissions allow RULE global` ``; nothing added |
   | P7a | `…/effect_scope` | `allow global` → `` `/permissions allow RULE global` `` + the full-auto line; the list is unchanged (no `allow: global`) |
   | P8a | `…/usage_has_full_auto` | `frob`, `bypass`, `allow`, `remove` → the usage text + `\n\n` + the full-auto line + `\n` |
   | P17 | `…/two_stars` | `global allow bash(rm * *)` → `` The scope goes last: `/permissions allow bash(rm * *) global`. `` |
   | P20 | `…/scope_remove` | `global remove 1`, `project remove` → P8a's reply |

   Red at the base: `effect_scope` (today `Added allow: global (session).`), `usage_has_full_auto` and `scope_remove` (today the usage text
   alone) fail on their assertions; the others fail as P4 to P6 do.
4. **Plants added.**

   | Plant | Change | Caught by |
   | :--- | :--- | :--- |
   | PP9 | the trailing scope word kept in `{rule}` | `…/scope_both_ends` (`allow x global global`) |
   | PP10 | boring's `permissions.misordered` without the backticks | `…/two_stars`; `TestBoringIsTodaysText` also fails (P18's pin of the same text) |
   | PP11 | a scope followed by `remove` sent to `misordered` | `…/scope_remove` |
   | PP12 | P7a's branch removed (the rule is added again) | `…/effect_scope` |
   | PP13 | the default branch says the usage text alone | `…/usage_has_full_auto` |
   | PP14 | the two keys joined by `\n` | `…/scope_effect_rule` (the whole reply) |

5. **Docs rows, as ruled.** `docs/guides/terminal-mode.md:108-142`, the "Permissions" section: the forms with the scope last, the misordered
   reply, and a "Full auto" paragraph (P16a); `docs/README.md`'s "I want to…" row "run without permission questions" → that section (the
   coordinator).

## Execution record

### Build pass 1 (2026-11-29, on `f49c42c`)

* **Phase 0, re-ground.** Every cited line holds at `f49c42c` except the README, which `ed2e699` moved down by two lines: `:134` is now
  `:136` and `:262` is now `:264`. `acpserver/commands.go` changed, but `:48` and `:566` hold. `dry`, `snarky` and `bombastic` carry no
  `permissions.` key; boring has 11.
* **Red** (`go test ./acpserver -run 'TestPermissionsMisordered_0078|TestPermissionsCommand$'`, this Mac): 11 of the 12 `_0078` cases failed on
  their assertions. Quotes: `global allow bash(git *)` got the usage text; `allow global` got `"Added allow: global (session).\n"`, plus
  "a rule was added"; under dry the reply was the usage text. `allow_star_global` passed at the base, as the PLAN expects (it pins today's
  behaviour); PP1 is its red. `TestBoringIsTodaysText` failed with `permissions.misordered: [], want …`.
* **Code.** `acpserver/permissions.go` (`effectWords`, `scopeWords`, the scope-first and effect-plus-scope cases, `misordered`, the usage
  reply plus the full-auto line); `personality/keys.go` (the two keys); boring's `messages.md`; the two keys added to `todaysText` and
  `factKeys` (row P10).
* **Green.** `TestPermissionsMisordered_0078` (12 cases), `TestPermissionsCommand`, `go test ./personality`, `TestFullAutoCommand_0078`.
* **Plants** (scratch clone; `<scratch>/g-perm-mj/plants.py`): PP1 to PP14, all caught, each by its row's case. Examples:
  * PP7: `under dry: "Scope last, please: …"`.
  * PP8: `TestFullAutoCommand_0078`.
  * PP10: `two_stars`. It also fails every other case that asserts the whole reply.
  * PP14: `scope_effect_rule` and every other two-key reply.
* **Docs rows.**
  * `README.md:136-140` — fixed (scope last, the misordered reply, full auto with a link).
  * `README.md:270` — fixed (the scopes in the command cell).
  * `docs/guides/terminal-mode.md:84` — fixed.
  * `docs/guides/terminal-mode.md:141-171` — fixed (the command table, the misordered reply, and a new "Full auto" subsection, row P16a).
  * `docs/architecture.md:64-66` — fixed.
  * `acpserver/permissions.go:29-36` — the doc comment, fixed.
  * `docs/README.md` — the index rows and the "I want to…" row, fixed.
  * Searched: `README.md`, `docs/README.md`, `docs/architecture.md`, `docs/guides/`, `personality/builtin/*/messages.md`,
    `acpserver/commands.go`.

### Deviations

* **D1 (2026-11-29).** `TestFullAutoCommand_0078` cannot fail on its assertion at the base: `personality.PermissionsFullAuto` is new API, so
  at the base the test does not build. It takes its red from PP8 instead (program rule: new API takes its red from its plants). No row
  changes.

### Follow-ups (not built here)

* **FU3 (2026-11-29, from the code review of build pass 1).** A rule containing a backtick, such as ``/permissions global allow bash(echo `x`)``,
  breaks the code span `permissions.misordered` puts the command in: a client that renders Markdown shows the span cut short. No row covers it,
  so it is not built. It is for a later record: a longer fence of backticks around such a rule, or no code span for it.

### Build pass 2 (2026-11-29)

The code review of pass 1 returned FIX REQUIRED; its items were for 0079, plus FU3 above. 0078's code did not change. Every 0078 plant was
re-run against the pass-2 tree: PP1 to PP14 were all caught. The pass-2 gates are in 0079-PLAN's "Build pass 2".

### Gates (pass 1, shared with 0079; the tree held both changes)

| Gate | Host | Exit |
| :--- | :--- | :--- |
| `make pre-add-check FILES=…` (13 Go files) | this Mac | 0: "13 file(s) clean" |
| `run-heavy -- go test -count=1 ./...` | this Mac | 0: 38 `ok`, 0 `FAIL` |
| `run-heavy -- make check-test-isolation` | this Mac | 0: both modules exit 0; "entries left in the temp roots: 0" |
| `run-heavy -- make preflight` | this Mac | 0: "preflight passed" |
| `run-on-host --need linux --race -- make preflight race` | the Linux machine (no fallback) | 0: "preflight passed", no data race |
| `run-on-host --need windows -- make preflight` | the Windows laptop | 0: "preflight passed" |
| `run-on-host --need windows -- make probe-conpty` | the Windows laptop | 0: `TestConptyCases` passed |
| check-records, markdownlint (record profile, 4 files; repository profile, 64 files), denyscan, redact dry run with the new files intent-to-add | scratch clone, this Mac | 0 each; each failed on its plant and passed restored |

### Shipped (2026-11-29)

* The work is commit `4749f8f`, with 0079's, released in gobble `v0.12.0`, which the owner tagged at `c447458`: the tag's CI run 46307831578 is green, `main`'s CI run 46305586819 is green at `c447458`, and the release is published with 7 assets (five binaries, the SPDX SBOM and `SHA256SUMS`).
* Every decided row is tested and every plant caught (PP1 to PP14, re-run on the pass-2 tree); every gate exited 0 (0079-PLAN's
  pass-2 table); the code review's items were 0079's and FU3, recorded and not built. The status is `complete`.
