---
status: in-progress
date: 2026-12-27
associated-madr: "0089-MADR-minions-as-in-process-tasks-projected-over-acp.md"
---
<!-- markdownlint-disable MD013 MD024 MD033 MD036 MD060 -->

# Implement minions as in-process tasks projected over ACP

Associated MADR: [0089-MADR-minions-as-in-process-tasks-projected-over-acp.md](0089-MADR-minions-as-in-process-tasks-projected-over-acp.md)

Supersedes [0076-PLAN-minion-sub-agents-on-any-model-over-in-process-acp.md](0076-PLAN-minion-sub-agents-on-any-model-over-in-process-acp.md)
from its P7 on; its P0 to P6b are built (`v0.13.0`) and are this PLAN's base.

*(2026-12-21, P0 starts. The owner, quoted: **"resume and focus on: 0089 P0/P5 and 0087 P2–P4 in gobble-cli"**. Approved 2026-12-17
with the MADR's acceptance (MR15). As the 2026-12-19 note below says, the front matter moves from `proposed` to `in-progress` now
that P0 runs. P0 pass 1 is in the execution record; go-shared is pinned at its P3d commit `f415f1c` (the pin's dated note, "Base and
pins").)*

*(2026-12-21, amendment, before P1 pass 2: the owner ruled P1 pass 1's three deviations, written in the MADR as rows BR1 to BR3.
**"Stand-in now, PLL4 in P5 (Recommended)"** (BR1): P1's L4 plant is the stand-in PLL4x, and PLL4 is P5's. **"Move spec.go to P5
(Recommended)"** (BR2): `subagent/spec.go` leaves P1's Files and joins P5's. **"Export them now"** (BR3): P1 exports the tree's
owner-side API and `Pool.Waiters`, tested by `TestTreeAPI_0089` with plants PLBR3a to PLBR3e. P1's and P5's Files, Rows and tables
below carry each with a dated note.)*

*(2026-12-21, amendment, before P1 pass 3: the `code-reviewer` pass (g15) over P1 pass 2 found a blocker (A6: an ended run's spend left
the budget), an important finding (`Tree.Move` into `Ended`), a design gap (the place effects) and three minor ones. The owner ruled,
quoted: **"Pass 3: blocker, Move, minors (Recommended)"**, **"Move performs place effects (Recommended)"** and **"Refuse
negative/NaN/Inf (Recommended)"**, written in the MADR as rows BR4 to BR9. A third build pass of P1 is a record failure under "Passes"
unless ruled; this one is owner-ruled, and its execution entry carries the deviation. P1's Rows and table below gain BR4 to BR9 and A6's
leg; P1's Files are unchanged, since every change is in `subagent/tree.go`, `subagent/pool.go` and P1's tests.)*

*(2026-12-21, amendment, before P2 pass 1's code: P2's first attempt stopped at step 0 before any code, the tree unchanged. The owner
ruled its three findings, quoted: **"Note them read-only (Recommended)"**, **"Scope CC3 to runTurn's sends (Recommended)"** and
**"Plant an extra method (Recommended)"**, written in the MADR as rows BR10 to BR12. P2's Files parenthetical gains
`acpserver/extensions.go`, `acpserver/minionroll.go`, `acpserver/minionsession.go` and `acpserver/title.go`, read and unchanged
(BR10); P2's Rows and table carry CC3's scope (BR11) and PLCC2's new wording (BR12). P2's Files list itself is unchanged.)*

*(2026-12-21, amendment, before P3 pass 1's code: P3's first attempt stopped at step 0 before any code, the tree unchanged. The owner
ruled its three findings, quoted: **"Note them read-only (Recommended)"**, **"On minionTask now, Node in P4 (Recommended)"** and
**"option 1"**, written in the MADR as rows BR13 to BR15. P3's Files parenthetical gains `acpserver/minionbg_0076_test.go`,
`acpserver/minionbg2_0076_test.go`, `acpserver/minionbg6_0076_test.go`, `acpserver/minionbg7_0076_test.go` and `subagent/tool.go`, read
and unchanged (BR13); P3's Rows and table carry B30's written set on `minionTask` (BR14) and the minion's peer and negotiation (BR15).
Two items of that read move to P4, which makes each run a node: the owner's `Tree.SetSpent` with the final spend before `Tree.End`, and
the owner's slot wait; P4's text carries both. P3's Files list itself is unchanged.)*

*(2026-12-21, amendment, before P3 pass 1's code: P3's second attempt stopped at step 0 again, the tree unchanged, and step 0's full
re-scan (the owner's "Full re-scan first") named four more files. The owner approved its Files amendment, quoted: **"Approve as written
(Recommended)"**, written in the MADR as row BR16. P3's Files list gains one last bullet: `acpserver/minionbg4_0076_test.go` rewritten,
assertions kept, and `acpserver/mcp.go`, `acpserver/minionusage.go` and `acpserver/rules.go` read and unchanged; P3's Rows and table
carry BR16.)*

*(2026-12-21, amendment, before P3 pass 1's code: P3 stopped a third time before any code, the tree unchanged. The owner ruled, quoted:
**"Turn on a short goroutine (Recommended)"**, **"Delete them, citing X1 (Recommended)"** and **"Yes, one focused review first
(Recommended)"**; the review found twelve conflicts, F1 to F12, and the owner ruled, quoted: **"Apply all 12 recommended
(Recommended)"**, written in the MADR as rows BR17 to BR28. P3's Goal carries a dated note; its Files gain `acpserver/turn_0089_test.go`
for BR27's leg; its Rows and table gain BR17 to BR28 and amend K3, A1, A3, B4, B14, B31, E7, DF2 and DF8; P4 gains BR19's foreground
half of B4, E7 and DF2. P3 is built next, as pass 1.)*

*(2026-12-22, amendment, before P4 pass 2's code: P4 pass 1 stopped at its step 0 before any code, the tree unchanged, on six cases C1
to C6. The owner ruled, quoted: **"Apply all 6 recommended (Recommended)"**, written in the MADR as rows BR32 to BR37. P4's Files gain
`subagent/tree.go`, `subagent/tree_0089_test.go` and `acpserver/miniontask_0089_test.go`, and a parenthetical of read-only files
(BR33, BR36); its Rows and table gain BR32 to BR37; its note says how each kept leg is restated (BR32, BR34) and where E6's hook and
A17's restated leg sit (BR35, BR37).)*

*(2026-12-22, amendment, before P4 pass 3's code: P4 pass 2 recorded BR32 to BR37, re-ran step 0 and stopped before any code on two
cases, C7 and C8. A third build pass on P4 is a deviation ("Passes"); the owner ruled it, and ruled the cases, quoted: **"Reachable
until closed (Recommended)"**, **"Hybrid: one resolver + scope table (Recommended)"**, **"Accept the 15 as proposed (Recommended)"** and
**"Root-or-minion, refuse after end (Recommended)"**, written in the MADR as rows BR38 to BR42. P4's Files gain
`acpserver/personality.go` (BR39); its Rows and table gain BR38 to BR42 and restate L8's and L9's cells; P5 carries BR38's follow-up,
a ruling on three kept legs before its build.)*

*(2026-12-22, amendment, before P4 pass 4: P4 pass 3 built BR33's tree API and stopped before the `acpserver` build on C9, P4's third
stop, which the owner treats as a failure of the record. The owner ruled, quoted: **"C9 fix + full P4 review (Recommended)"**, written
in the MADR as row BR43: the test helper `minionFixture.standIn` gives the depth-1 parent of four kept `_0076` legs a live node in its
root's tree, assertions kept. P4's Rows and table gain BR43; its Files bullet for the restated legs names the four; P5's note carries
BR43's hand-off. A focused, read-only missing-case review of everything P4 still builds goes to the owner before pass 4.)*

*(2026-12-22, amendment, before P4 pass 4's code: the focused P4 review found C10 to C14 and checked 64 items clean; the owner ruled,
quoted: **"Names-table deletion row (Recommended)"**, **"Narrow 'stopping' (Recommended)"**, **"Wire Tree.Stop now"**, **"Add both as
recommended (Recommended)"**, and R73's premise note as the review wrote it, written in the MADR as rows BR44 to BR49. P4's note, Files,
Rows and table gain them; P5's note carries BR48's hand-off and BR46's move; P5's table cells for B2 and T4 say what moved. A fourth
build pass on P4 is owner-ruled; its execution entry carries the deviation.)*

*(2026-12-17, the coordinator: approved with the MADR's acceptance under the owner's ruling MR15, **"Fix these, my check, then accept (Recommended)"**, after the coordinator's check of record pass 5's six items. Not started: P0 waits for go-shared's P3d commit (Amendment R accepted, go-shared `313ca28`). B16's wired depth-2 leg runs in P6, where depth 2 is built.)*

*(2026-12-19, the status, checked at the coordinator's request during 0087's record pass 8: the front matter's `proposed` and the
index's "approved 2026-12-17" both hold. This repository's PLANs approved with their MADR and not yet started keep `status: proposed`
until their first phase runs: 0081-PLAN and 0082-PLAN, approved 2026-11-29, and 0086-PLAN, approved 2026-12-08, each say "The PLAN stays
`proposed` until its first phase runs". This PLAN was approved on 2026-12-17 (the note above; committed at `1a9ae0f`); it stays
`proposed` and moves to `in-progress` when P0 runs. No other text here changed for it.)*

*(2026-12-17: written `proposed`. Nothing runs until the MADR's open rows OQ1 and OQ2 are ruled, the MADR is `accepted`, this PLAN is
approved, and the owner says `proceed`, `execute the plan` or `do phase N`. OQ2 must be ruled before P0; OQ1 before P11.)*

*(2026-12-17, record pass 2: the owner's rulings on the missing-case review are applied (the MADR's MR1 to MR11). OQ1 and OQ2 are
closed. The old P4 is split into P4, the tree wired and its lookups, and P5, closes, cancel, exit and reconcile; every later phase is one
up (P6 to P14). P0 now waits for go-shared's amendment (MR11) and builds no script here. The Files lists gain the review's gaps. One MADR
row was left open, RS6, which only P13 needs; the pair stays `proposed`, and nothing runs until the MADR is `accepted`, this PLAN is
approved and the owner says `proceed`, `execute the plan` or `do phase N`.)*

*(2026-12-17, record pass 2, follow-up: the owner ruled RS6, "Admit it; queue until the original ends (Recommended)" (the MADR's
MR12). P1 gains its core leg, P13 its wired legs; P13 no longer waits on a ruling. No MADR row is open; both records stay `proposed`
until the coordinator's delta check.)*

*(2026-12-17, record pass 3, a record failure: a third pass over this pair is a failure of the record. The owner was told and ruled,
**"Pass 3: apply all six as recommended (Recommended)"** (the MADR's MR13). Applied: P5's T4 and T5 tests gain held legs and an
`onStop` assertion, with plants PLT4c and PLT5b; P5 gains L26, the closing-roots set, and new plants for L5 and L22; P1 gains RS7, the
pool's held place, and RS6's core test checks the state `AwaitingPredecessor`; `subagent/pool.go` is in P1's and P13's Files; P4's Files
gain four files; P3's goal agrees with P4 on how long the old closes stay; g10 passes `--deleted-at 5cc4f77` (go-shared's proposed
Amendment R, its RD6). Both records stay `proposed` until the coordinator's delta check of these six.)*

*(2026-12-17, record pass 4, a record failure: a fourth pass over this pair is a failure of the record. The owner was told and ruled,
**"One per-run stop signal, then fix all (Recommended)"** (the MADR's MR14). Applied: P1 gains B32, the stop signal (`StopSignal`,
`Tree.BeginTurn`, `Tree.EndTurn`, the cascade), and RS7's leg `held_counts_toward_queue` states its precondition; P5 gains T14's legs
for every stop path but two, its `TestStopPaths_0089`, and L26's legs for undrained roots and a reloaded root, with the hooks
`beforeClaim` and `afterSeal`; T5 gains `session_close_held`; P6 gains T14's `cascade_depth2` and `halt` legs and T6's two legs. Pass 3's
three-signal wait is retired (the MADR keeps its text under dated notes). The follow-ups: P4's Files name `trackedRun`'s callers; and
go-shared's Amendment R, accepted 2026-12-17 *[record pass 5: wrong; it was `proposed` again after its own record pass 3, AR15]*, is
followed: P0 pins its P3d commit, step 0's item 3 runs its Files mode as its AR4 and
C73 write it, P0 step 3's plants pass `--repo self=` and name this PLAN beside the MADR's copy, and every base name in a Files block
became a path entry (its C85). Both records stay `proposed` until the coordinator's delta check.)*

*(2026-12-17, record pass 5, a record failure and the last record pass. The owner was told and ruled, **"Fix these, my check, then
accept (Recommended)"** (the MADR's MR15): the delta check's six fixes after pass 4 and its follow-ups are applied; the coordinator
verifies each listed item, then accepts, with no further reviewer delta check. Applied here: "Rules for every phase" gains the rule for
concurrency windows a build finds; the timing hooks gain `afterClaim`, `beforePublish`, `watcherWoke`, `beforeAgentClose`, `atEnding`
and `onDrain`; P0's Needs and the go-shared pin say Amendment R is `proposed` again after its own pass 3 (AR15); P1's W3 gains the leg
`drain_off_lock` (PLW3a); P5's T14 gains seven legs (PLT14m to PLT14s), L26 the leg `drain_off_reader` (PLL26e), B16 plant PLB16b, and
its Files the new names (`liveSession.turnBegun`, `liveSession.cancelEarly`, `Agent.outerConn`, `requestKey`, `Serve`'s `bound` and
`served`); P6 gains B30's leg `at_ending_entry_with_live_child` (PLB30b). MR15 is in P0's, P1's, P5's and P6's rows. Both records stay
`proposed`; the coordinator verifies, then accepts.)*

## Goal

The main agent can start a minion, a gobble session on any configured provider and model, which runs on its own goroutine beside the
parent, owned by one goroutine from admission to its end entry, inside a per-root tree whose fence makes every close, cancel, exit and
crash have one outcome; within 4 running and 4 waiting per level, depth 2 and 50 tool calls a run; its cost rolled into its parent; shown
to every client as progress on the parent's call and, to a client that advertised `subagents`, as ACP sub-sessions; reachable by users,
opt-in, from P6, and on by default at P14. Every decided row of the MADR is built, tested and held by its plant.

## Scope

### In scope

* The MADR's rows K1 to K11, MR1 to MR15, PR1 to PR5, S1 to S7, A, B, T, L, E, F, G, H, W, DF, CC, M and RS, by phase below.
* Packages: `subagent` (the lifecycle core), `tool` (`Starter`), `agent` (batches of `Starter` calls, `MaxToolCalls`, the closing call),
  `llm` and `llm/provider` (`Request.ToolChoice`), `acpserver` (`clientConn`, `runTurn`, `minionConn`, `minionTask`, the tree's wiring,
  `Agent.Cancel`, `Serve`'s input wrapper, the closes and `exitWait`, `providerGate`), `internal/config` and `internal/cli`
  (`subagents.enabled`'s default, `providerConcurrency`, K9's warnings, the exit test), `acpclient` (read for the exit budget, and P12).
* Tooling: none in this repository. The symbol check and the Files scan are modes of go-shared's `scripts/check_claims.py` (MR11, S2),
  built under go-shared's own record; this PLAN uses them from P0.
* Docs: `docs/architecture.md`, the settings template's comments, `README.md`'s settings section, a new `docs/guides/minions.md` (P14),
  `docs/README.md`'s rows, doc comments.

### Out of scope

* Workspaces and the task engine (K4): worktrees, claims, artifact locks, merge-back, the task board, the report `schema`; a follow-up
  record (the MADR's More Information).
* 0076 R77 to R81's out-of-scope items (hooks, images in a minion's prompt, a wall clock, forks, external-ACP and A2A runners), R110 (the
  TUI), R165 and R166.
* 0086's, 0087's and go-shared's own changes: each is named as a follow-up for its writer ("Follow-ups for other records"); this PLAN
  changes none of those records.

## Base and pins

| Source | Pinned at | Note |
| :--- | :--- | :--- |
| gobble-cli | `5cc4f77` (`main`) | each phase re-grounds at its own base (Rules); 0076's P7 pass 1 is on `wip/0076-p7-pass1` at `938fd19`, reused only as "Reuse from the branch" says |
| acp-go-sdk2 | `v1.38.0` (`0e11912`) | `go.mod` requires it; schema `1.35.0` |
| go-llmprovider-sdk | `v1.35.2` (`71742d6`) | `go.mod` requires it; `llmprovider.ToolChoiceNone` exists there |
| acpext | `v0.7.0` | no new tag in this PLAN unless a phase names one |
| go-shared | `2eef2a7` read; its 0004-MADR Amendment R (MR11), `proposed` again after its own record pass 3 (AR15) and expected to be accepted after its record pass 4, the last (record pass 5: pass 4 wrote "accepted 2026-12-17", which was wrong); *[Coordinator, 2026-12-17, at acceptance: go-shared's Amendment R was accepted after its record pass 4 and committed and pushed as go-shared `313ca28`; P0 reads that status line and pins P3d's commit when it exists.]*; the commit of its P3d, the first holding both modes (its C73), pinned at P0 (record pass 4: not P3c's). *(2026-12-21, P0 pass 1: pinned at **`f415f1c`**, "feat(check_claims): add the Files mode (--files) for 0089 step 0", go-shared's P3d commit, the first holding both modes, on go-shared's `main` over `8c381df` (P3c) and `313ca28`. Amendment R's status line, go-shared `docs/decisions/0004-MADR-house-the-plant-tool.md` line 20 at `f415f1c`, reads: "**Amendment R (2026-12-17) is accepted, 2026-12-17, under the owner's ruling "Fix these, my check, then accept (Recommended)"**", its earlier `proposed` lines struck through. `f415f1c` is local only, not yet pushed to go-shared's remote: under the owner's ruling of 2026-12-21, **"Commit on one host; three hosts at push (Recommended)"**, go-shared's P3d committed after its gate on one host, and its three-host T2 run comes before go-shared's push.)* | `scripts/check_claims.py`'s symbol and Files modes for g10 and step 0, with gopls v0.23.0 (its C87); `scripts/plant.py` for g11 (0076 R288, carried as N22) |
| Go | `go 1.27.5` | `go.mod` |
| reference sources | codex `0e2abb4`, goose `b7ebec5`, opencode `81e0162`, kilocode `7e63841`, pi `7eb1b9f` | read only, for the MADR's evidence |

## Rules for every phase

* **Fresh builder per phase and per pass.** Each phase, and each pass of it, is a new agent with a self-contained brief naming this PLAN,
  the phase, its rows and its Files list. A resumed agent is used only for a short follow-up on what it just handed back.
* **Step 0, re-ground by symbol (MADR S2, S3, S7).** At the phase's base, with go-shared at its pinned commit:
  1. Read the built phases from this PLAN's execution record (each phase whose last pass passed its exit), as `P0,…,Pn`.
  2. Run g10: the symbol mode over both records with `--built` set to that list. Its rules are S7's: a cite inside a history region
     (`<!-- symbols: at <rev> -->` to `<!-- symbols: end -->`) is checked at that commit; outside one, a cite of a name the MADR's names
     table builds in a phase not yet built is skipped and counted, a cite of a name it deletes in a built phase is checked at `5cc4f77`,
     and every other cite is checked at the working tree.
  3. Run the Files mode over every symbol the phase changes, against the phase's Files list:
     `python3 <go-shared>/scripts/check_claims.py --files --symbol <path>:<Symbol>… --against docs/decisions/0089-PLAN-minions-as-in-process-tasks-projected-over-acp.md --phase <Pn>`
     (go-shared AR4, AR13 item 2), with gopls v0.23.0 on `PATH` (its C87). Each `FAIL` line names a file the scan found and the list
     lacks. A base name in a Files block covers only a directory that block names (its C85), so every Files block below names each file
     by its path (record pass 4).
  A `FAIL` line, a cited name that is neither at the working tree nor in the names table, or a file the scan names that the Files list
  lacks, stops the phase before any code: the record is amended and re-approved, not worked around. Line numbers are never re-grounded; a
  cite holds while its symbol exists and means what the row says, which the builder checks by reading it.
* **Red first.** A test of existing behaviour fails at the phase's base on its assertion, never on a compile error. A test of a new name
  takes its red from its plant. A guard (a carried 0076 test) passes at the base and is held by its plant.
* **Row tags.** Every assertion message in a `_0089` test begins with its row in brackets (`[L3]`, `[B21]`). Carried `_0076` tests keep
  their tags.
* **Plants per row, on that row's own test.** One production change each, applied on a scratch clone with go-shared's `plant.py`, never
  in the tree. A plant passes when its own row's test fails; other failing tests are listed in the execution record, never a stop
  (MADR S4). No plant changes a shared path (`endTurns`-like helpers, a pool's release, a run's context) when a transition of
  `subagent.Next` or a single run-goroutine step can carry it.
* **Timing.** Goroutine and timer tests use `testing/synctest` or the tree's named hooks (`afterAdmit`, `beforeEntry`, `afterEntry`,
  `beforeCommit`, `afterCommit`, `beforeOpen`, `afterOpen`, `beforeTurn`, `afterTurn`, `beforeEnd`, `afterEnd`, and `onStop`, which
  records each stop signal `Tree.Stop` and `Tree.Shutdown` close, the root's turn signal included, with its cause) and the `Agent`'s
  test hooks from P5 (`beforeCancel` at `Agent.Cancel`'s entry, `beforeClose` at `closeSessionOn`'s entry, `afterRemove` after its step
  (1), and from record pass 4 `afterSeal` after its step (5) and `beforeClaim` at `claimTurn`'s entry). Record pass 5 (MR15) adds
  `atEnding` (a run's `Ending` entry, after `Freeze`, before the join) and `onDrain` (the drain hook's entry, on its own goroutine) to
  the tree's, and to the `Agent`'s `afterClaim` (between `claimTurn`'s claim and `Tree.BeginTurn`), `beforePublish` (at
  `newSessionOn`'s and `open`'s publish into `Agent.sessions`) and `beforeAgentClose` (at `Agent.Close`'s entry), and `Serve`'s
  `watcherWoke` (the watcher, woken, before it calls `Agent.endConnection`). No sleep decides a result.
  Every test that starts a goroutine or arms a timer runs `-race -count=50` with `GOMAXPROCS=2` on the Linux machine and on this macOS
  machine before its phase's commit (g4).
* **Heavy runs.** Full-module `go test ./...`, any `-race`, fuzz, `make preflight` and the gate scripts run through
  `~/.agents/skills/available-dev-hosts/scripts/run-on-host` (after `pick-host`) or `~/.agents/skills/available-dev-hosts/scripts/run-heavy`,
  one at a time per host. A run that falls back to this macOS machine does not count for another host. Long output goes to a scratch file
  and the exit status is captured before any filter.
* **Passes.** A phase passes in at most two build passes; a third is a record failure: stop and prompt with evidence and three resolutions.
* **Concurrency windows found during a build** (record pass 5, the MADR's MR15, "Fix these, my check, then accept (Recommended)"). A
  window a builder or a reviewer finds during a phase that lies below the records' stated invariants (an interleaving the rows do not
  name, whose every outcome still meets each decided row and each invariant the MADR states, such as "a stop path closes signals before
  any context", "the first close wins", or "`Tree.mu` and `Agent.mu` are never nested") is caught by that phase's red-first race tests
  (`-race -count=50` with `GOMAXPROCS=2`, g4) and recorded as a dated deviation in this PLAN's execution record, with the test that
  holds it. It is not a new record pass. A window that breaks a stated invariant or a decided row is still a stop: stop and prompt, as
  under "Stops".
* **Stops**, each a stop and a prompt: a file outside Files; an existing test, golden or fixture needing a change no row names; an
  exported name this PLAN does not name; a row that cannot be met as written; a lint finding fixable only by a suppression; the same step
  failing twice.
* **Exit criterion of every phase:** no blocker; every row of the phase tested; every plant caught by its row's test; the gates passed and
  recorded with host and exit status; docs rows returned as `path — fixed` or `path — open: <reason>`; `code-reviewer` on the staged diff
  with no open blocker. The coordinator stages; the owner commits.

### The gate set

Numbers kept from 0076-PLAN so that 0087-PLAN's references can be re-pointed one for one; g10 changes meaning.

| # | Gate | Where |
| :--- | :--- | :--- |
| g1 | `go test -count=1 <the phase's packages>` | this macOS machine |
| g2 | `run-heavy -- make pre-add-check FILES="<the phase's Go files>"` (gofmt, golangci-lint, govulncheck) | this macOS machine |
| g3 | `run-on-host -- go test -count=1 ./...` on the host `pick-host` prints | that host |
| g4 | `run-on-host --need linux --race -- go test -race -count=50 -run '<the phase's goroutine tests>' <packages>` with `GOMAXPROCS=2`, the same through `run-heavy` on this macOS machine, then `run-on-host --need linux --race -- make race` at the phase's end | the Linux machine, this macOS machine |
| g5 | `run-heavy -- make check-test-isolation` | this macOS machine |
| g6 | `run-on-host --need darwin -- make preflight`, `--need linux`, `--need windows`, one at a time | the three hosts |
| g7 | `python3 scripts/check_records.py --check-all` and `make markdownlint`, and the changed records linted on a scratch copy with the record excludes removed, only new findings reported | this macOS machine |
| g8 | `python3 -B <go-llmprovider-sdk>/tools/denyscan.py --root . --changed` | this macOS machine |
| g9 | `python3 ~/.global-git-hooks/github-disclosure.py redact`, the dry run | this macOS machine |
| g10 | go-shared's symbol mode over both records (MR11, S2, S7): `python3 <go-shared>/scripts/check_claims.py --symbols --built <the built phases> --deleted-at 5cc4f77 docs/decisions/0089-MADR-minions-as-in-process-tasks-projected-over-acp.md docs/decisions/0089-PLAN-minions-as-in-process-tasks-projected-over-acp.md`, the mode's spelling as go-shared's amendment fixes it (its draft, Amendment R, takes the deletion revision as `--deleted-at REV`, RD6). Record pass 4: checked against the accepted Amendment R; the line is its AR4 grammar, `--symbols RECORD... [--built P0,P1,...] [--deleted-at REV]`, flags before the records, and its C73 text word for word; `--built ''` when no phase is built; both records named, as its C81 needs | this macOS machine |
| g11 | the phase's plants: `python3 <go-shared>/scripts/plant.py <plant file>` on a scratch clone, each judged by S4 | this macOS machine (a `-race` test: the Linux machine) |
| g12 | `run-on-host --need windows -- make probe-conpty`, `run-on-host --need linux -- make probe-pty`, `make probe-pty` | P12 only |
| g13 | `make archtest`, `make check-acpext-deps` | every phase that touches imports |
| g14 | fuzz: `run-heavy -- go test -run '^$' -fuzz '^<Fuzz name>$' -fuzztime 60s <package>` | where a phase names one |
| g15 | `code-reviewer` on the staged diff, at most two passes | this macOS machine |
| g16 | `run-on-host --need windows -- go test -count=1 ./...` at the phase's end, and `go -C acpext test ./...` there when `acpext` changes | the Windows laptop |

## Implementation Steps

### Phases at a glance

| Phase | Delivers | Size | Needs |
| :--- | :--- | :--- | :--- |
| P0 | records re-checked; the five probes; go-shared's modes pinned and run | S | the MADR `accepted`; this PLAN approved; go-shared's 0004-MADR amendment (MR11) accepted, built and committed after `2eef2a7` |
| P1 | the lifecycle core in `subagent`: states, `Next`, `Tree`, the fence, the guard, hooks | M | P0 (and so go-shared's commit) |
| P2 | the turn over `clientConn`: a pure refactor | M | P1 |
| P3 | no wire: a minion opened and run by a direct call; the link deleted | L | P2 |
| P4 | the tree wired: each run a node, admission by `Tree.Admit` and the guard; minion sessions out of `Agent.sessions`, found through the trees | M | P3 |
| P5 | closes, cancel, exit and reconcile rewritten: `Agent.Cancel` the one user cause, `Shutdown`, one deadline per close, `exitWait`, abandonment and seals; claims, expiry, `deferMCP`, `leftTurns` deleted | L | P4 |
| P5a | *(2026-12-23, the split)* the store's refusal after close and bounded close; the holder's members on the root; `minionTask` the `Runner` | M | P4 |
| P5b | *(2026-12-23)* the closes: `Shutdown`, one deadline per close, abandonment and seals, the own close; `closeMinion` deleted | M | P5a |
| P5c | *(2026-12-23)* cancel, the stop paths and exit: `Agent.Cancel`, the stop signal's waits, `Serve`, `exitWait`; expiry and claims deleted | L | P5b |
| P5d | *(2026-12-23)* reconcile, E5's `v0.13.0` file, the `_0076` guards and the docs | S | P5c |
| — | 0086 may build its P2 from here (K8) | — | 0086's own PLAN |
| P6 | batches, depth 2, the tool-call cap, the budget, `Queued`; the tool offered behind `subagents.enabled: false` (K5); K9's warnings | M | P5 |
| P7 | provider cooldown and the optional cap (K7) | S | P6 |
| P8 | models: the short list, `minion_models`, price classes | M | P7 |
| P9 | definitions and `/agents` | M | P8 |
| P10 | offering: the coordinator section and fallback, the description, the CLI's coded heuristics | M | P9 |
| P11 | spec mode, with G2 as it stands (MR3) and `requires_action` (F12) | M | P10; `Agent.Cancel` on a minion id through `Agent.sessionFor` (P4) and `Tree.Stop` (P5), which P10 already includes; not 0086's queue (MR3 keeps the spec path at once) |
| P12 | the line CLI as a spec client | M | P11 |
| P13 | resume, steering, restarts, replay (K10), and the resume of a run still stopping (RS) | M | P12 |
| P14 | acceptance, docs, the live run; `subagents.enabled` defaults to `true` | S | P13 |

### P0. Records, probes and go-shared's modes

**Needs.** The MADR `accepted` and this PLAN approved; go-shared's `docs/decisions/0004-MADR-house-the-plant-tool.md` amended for the two
modes (the MADR's follow-up, MR11), that amendment accepted, and its build committed in go-shared after `2eef2a7`. Until that commit
exists P0 does not start, and so no phase does. Record pass 4: the amendment, go-shared's Amendment R, is accepted (2026-12-17) and is
built in two phases there, P3c (the symbol mode) and P3d (the Files mode); P0 waits for P3d's commit, the first holding both (its C73).
Record pass 5: "is accepted" was wrong. Amendment R is `proposed` again after its own record pass 3 (go-shared
`docs/decisions/0004-MADR-house-the-plant-tool.md`, AR15) and is expected to be accepted after its record pass 4, the last. P0's Needs
are unchanged by that: P0 waits for Amendment R's acceptance and for P3d's commit, and step 1 reads Amendment R's status in go-shared's
MADR before it pins.

**Goal.** The records hold at `5cc4f77` under go-shared's symbol mode; the five probes are recorded; go-shared's commit is pinned.

**Files** (checked by listing `docs/decisions` at `5cc4f77`):

* `docs/decisions/0089-MADR-minions-as-in-process-tasks-projected-over-acp.md`, `docs/decisions/0089-PLAN-minions-as-in-process-tasks-projected-over-acp.md` (status, dated notes, the go-shared pin and the execution record only)
* `docs/README.md` (the 0089 rows' status)

**Steps.**

1. Pin go-shared: read Amendment R's status line in go-shared's `docs/decisions/0004-MADR-house-the-plant-tool.md` and record it,
   stopping unless it reads accepted (record pass 5, MR15); record the commit of its P3d (record pass 4: P3d's, the first holding both modes, not P3c's; its C73 and AR13 item 3),
   and that its self-tests for both modes pass there (`python3 <go-shared>/scripts/check_claims.py --self-test` exit 0, run on this
   macOS machine, which needs `git`, `go` and gopls v0.23.0, its C58b and C87).
2. Run g7, then g10 with `--built ''` (no phase is built), at `5cc4f77`: every cite outside a history region and not a new name passes
   at the working tree, every cite in a region at its commit. Run the Files mode once,
   `--files --symbol acpserver/minion.go:linkFor --against docs/decisions/0089-PLAN-minions-as-in-process-tasks-projected-over-acp.md --phase P3`,
   and the same for P4's `takeMinions` and `refuseMinion` (go-shared C73), to see the mode work on this repository.
3. See S7's markers fail on a scratch copy of the MADR outside every work tree, never in the tree, with `--built P0`. Each run passes
   `--repo self=<the gobble-cli checkout>` (go-shared C82) and names a copy of this PLAN beside the MADR's copy, since the names table's
   phases must be phase headings of a record named in the run and only this PLAN holds `### P0.` to `### P14.` (its C81; a run naming
   the MADR alone fails every names row). (a) The Defects table's cites of `runBatch`, a branch-only name, moved out of their `938fd19`
   region; (b) `CheckBudget` taken out of the names table and cited, with its file `subagent/budget.go` (missing at `5cc4f77`), outside a
   region. Each must give a `FAIL` line; record both. (Seen at record pass 2 with a stand-in for the mode: (a) failed on the three
   `runBatch` cites, (b) on a `Tree.Admit` cite. Record pass 4: (b) names `CheckBudget`, because the names table now has a row for
   `Tree` (go-shared AR13 item 5), and a member `Tree.Admit` with no row of its own follows `Tree`'s row, built in P1, so it would be
   skipped, not failed; `CheckBudget` has no type row to fall back to and is not in `subagent` at `5cc4f77`.)
4. Run the probes on a scratch clone at `5cc4f77`, never in the tree, and record each result: PR1 (append after close: the line and the
   lock), PR2 (the closing call's request body per adapter, captured offline), PR3 (the Files mode over `liveMCP`'s writers), PR4 (0086's
   F3, M5, D17 re-read), PR5 (the CLI's exit timeline with a deaf minion: input end, `Serve`'s return, `Conn.Close`'s error).
5. Record in the execution record that 0087 P1 (`5cc4f77`) is an ancestor of the base (0076 R467) and that `938fd19` is not on `main` (K2).

**Rows.** K1, K2, K8, MR9, MR11, MR15 (its P0 half: the go-shared status, item 6), PR1 to PR5, S1, S2, S3, S4, S6, S7.

| Row | Test | Red at base because | Plant |
| :--- | :--- | :--- | :--- |
| K1 | `python3 scripts/check_records.py --check-all` | a guard: passes once the records exist | none |
| K2 | `git merge-base --is-ancestor 938fd19 main`, exit 1 | a guard | none |
| K8 | none: an order | — | none |
| PR1 to PR5 | the probes' recorded output | — | none |
| S1, S2, MR11 | g10 over both records, exit 0; go-shared's `--self-test` exit 0 at the pinned commit | go-shared's modes do not exist at `2eef2a7` | go-shared's own plants (its record); here, step 3's scratch copy |
| S3 | the Files mode's output against P3's list (step 2) | as S2 | a Files list missing one caller, on a scratch copy |
| S7, MR9 | step 3 | as S2 | a branch-only cite moved out of its region; a new name taken out of the names table (both on a scratch copy) |
| S4, S6 | none: rules | — | none |
| MR15 | step 1 records Amendment R's status line from go-shared's `docs/decisions/0004-MADR-house-the-plant-tool.md` at the commit it pins, and pins only when it reads accepted | a guard: at record pass 5 it reads `proposed`; at acceptance, accepted at go-shared `313ca28` | none: a records fact, read before the pin |

**Gates.** g7, g9, g10. **Docs rows.** `docs/README.md`. **Reuse from the branch.** None. **Exit.** The criterion above, go-shared's commit
pinned, and step 3's failure recorded. **Size.** S.

### P1. The lifecycle core in `subagent`

**Goal.** `subagent` holds the run's states, the pure `Next`, the `Tree` with its fence, `Admit`, the guard, `Stop`, `Shutdown`, `Wait`,
the abandon channel, the drain hook, the budget's spend and the named hooks, tested with a fake runner and no I/O (goose's
`crates/oi-kit-agent/tests/subagent.rs` style).

**Files** (checked by a search at `5cc4f77` for `NewTree`, `.For(` and `subagent.Tree`: `acpserver/minion.go` `minionLink.pools` and
`linkFor`, `acpserver/minionbg.go` `minionRunner.startBackground` and `runBackground`, `subagent/pool_test.go` `TestTree_0076`; `acpserver/minionentries_0076_test.go`
calls `l.pools.For`, which the rename keeps):

* `subagent/state.go` (new), `subagent/tree.go` (new; from record pass 4 it also holds `StopSignal` and `Tree.BeginTurn`,
  `Tree.EndTurn`; from record pass 5 it starts the drain hook on a goroutine of its own after releasing `Tree.mu`, with the hooks
  `atEnding` and `onDrain`; from 2026-12-21, BR3, the owner-side API `NewRunTree`, `TreeConfig`, `Hooks`, `Tree.Move`, `Tree.End`
  and `Tree.SetSpent`), `subagent/budget.go` (from the branch), `subagent/pool.go` (the old `Tree` renamed
  `Levels`, `NewTree` renamed `NewLevels`; queued counts exported *(2026-12-21, BR3: as `Pool.Waiters`)*; the held place of RS7, added at record pass 3: `Pool.AdmitHeld`,
  `Place.Ready`, and `Pool.Admit` and `Pool.Release` passing over held places), ~~`subagent/spec.go` (`Runner`'s doc comment),~~
  *(2026-12-21, BR2, "Move spec.go to P5 (Recommended)": `subagent/spec.go` is P5's)*
  `subagent/doc.go`
* `acpserver/minion.go`, `acpserver/minionbg.go` (the rename's call sites only; they call `Pool.Admit` and `Pool.Release` unchanged in
  signature, and hold no held place)
* `subagent/state_0089_test.go`, `subagent/tree_0089_test.go`, `subagent/budget_0089_test.go`, `subagent/pool_0089_test.go` (new),
  `subagent/pool_test.go` (the rename; from 2026-12-21, BR3, its calls of `Pool.Waiters`)

**Rows.** A1, A2, A3, A5, A6 (core); A7, A8, A14, H9; A17 and MR5 (core); B1, B2, B3, B12, B16, B21 (core); RS6 and MR12 (core:
`AwaitingPredecessor` and `PredecessorEnded`); RS7 (core: the held place); MR13 (its P1 half: RS6, RS7); B32 and MR14 (core: the stop
signal, record pass 4); L4 (core); W3 (core); MR15 (its P1 half: W3's `drain_off_lock`, record pass 5); S5. From 2026-12-21: BR1 (its
P1 half: the stand-in PLL4x), BR2 (its P1 half: `subagent/spec.go` out of P1's Files), BR3. From 2026-12-21, pass 3: BR4 to BR9.

| Row | Test | Red at base because | Plant |
| :--- | :--- | :--- | :--- |
| RS6, MR12 | `TestNext_0089/awaiting_predecessor` (`AwaitingPredecessor` + `PredecessorEnded` is `Queued`; + `SlotGranted` refused; + `Cancelled` is `Ending`; `Queued` + `PredecessorEnded` refused) | `Next` does not exist | PLRS6a |
| RS7 | `TestPool_0089/held_place` (legs `admit_skips_held`, `release_skips_held`, `ready_takes_free_slot`, `held_counts_toward_queue`, `abandon_held`; record pass 4: `held_counts_toward_queue` holds only when every slot of the level is taken, so its setup fills every slot first, then n held places, and asserts the next `Admit` refused with R140's text); `TestAdmit_0089/with_predecessor` | `Pool.AdmitHeld` and `Tree.Admit` do not exist | PLRS7a (`Release` hands its slot to the first queued place, held or not); PLRS7b |
| MR13 | as RS6 and RS7 | as above | as PLRS6a, PLRS7a, PLRS7b |
| B32, MR14 | `TestStopSignal_0089` (legs `first_close_wins`, `ranked_cause`, `frozen_at_ending`, `cascade_to_children`, `root_stop_closes_turn`, `shutdown_closes_first`, `begin_turn_after_shutdown`), in `subagent/tree_0089_test.go` | `StopSignal` and `Tree.BeginTurn` do not exist | PLB32a, PLB32b, PLB32c |
| A17, MR5 | `TestAdmit_0089/drop_after_commit_noop` | `Guard` does not exist | PLA17a |
| A1 | `TestAdmit_0089/slot_free` | `Tree.Admit` does not exist | PLA1 |
| A2 | `TestAdmit_0089/queued` | as above | PLA2 |
| A3 | `TestAdmit_0089/queue_full_refused` | as above | PLA3 |
| A5 | `TestAdmit_0089/depth_refused` | as above | PLA5 |
| A6 | `TestAdmit_0089/budget_refused`; *(2026-12-21, BR4)* `TestAdmit_0089/budget_ended_counted` (leg "ended run still counted") | as above; *(pass 3)* the new leg fails at pass 2's tree: m3 admitted after m1 ends | PLA6; *(BR4)* PLA6b |
| A7 | `TestAdmit_0089/closing_refused` | as above | PLA7 (`Admit` does not check `closing`; replaces pass 1's plant, which this sequential test could not catch) |
| A8 | `TestAdmit_0089/parent_stopping_refused` | as above | PLA8 |
| A14 | `TestAdmit_0089/concurrent_parents` (the count invariant at each hook) | as above | PLA14 (the node left registered when `Pool.Admit` refuses; replaces pass 1's plant, which `Pool.mu` alone defeated) |
| H9 | `TestAdmit_0089/budget_concurrent` | as above | PLH9 |
| B1 | `TestNext_0089/queued_slot` | `Next` does not exist | PLB1 |
| B2 | `TestNext_0089/queued_cancel` | as above | PLB2 |
| B3 | `TestNext_0089/opening_ok` | as above | PLB3 |
| B12 | `TestNext_0089/running_cancel` | as above | PLB12 |
| B16 | `TestNext_0089/ending_joins` | as above | PLB16 |
| B21 | `TestNext_0089/cause_precedence` | as above | PLB21 |
| L4, BR1 | `TestTree_0089/shutdown_fence` (a start admitted before `Shutdown` is in its snapshot; one after is refused; `-race -count=50`) | `Shutdown` does not exist | ~~PLL4~~ *(2026-12-21, BR1, "Stand-in now, PLL4 in P5 (Recommended)": PLL4 moves to P5's wired test)* PLL4x, the stand-in: `Admit` reads `closing` before it takes `Tree.mu`, caught by this leg under `-race` |
| BR3 | `TestTreeAPI_0089` (2026-12-21; legs `constructor`: `NewRunTree` with every `TreeConfig` field set, each seen to act, `Hooks.AfterAdmit` included; `move`: `Tree.Move` through the machine, a refused input returning an error that names both and leaving the state, the signal frozen at `Ending`'s entry; `end`: `Tree.End` from `Ending` gives the place to the queued run, removes the node, cancels its context and closes `done`, and from `Running` is refused with the node untouched; `set_spent`: `Tree.SetSpent` replaces the run's spend, read by the budget; `pool_waiters`: `Pool.Waiters` counts the queued places, held ones included) | `NewRunTree`, `TreeConfig`, `Hooks`, `Tree.Move`, `Tree.End`, `Tree.SetSpent` and `Pool.Waiters` do not exist (a compile red, as for P1's other new names) | PLBR3a (`NewRunTree` drops `TreeConfig.Hooks`), PLBR3b (`Tree.Move` does not freeze the signal at `Ending`'s entry), PLBR3c (`Tree.End` skips the removal, so the node stays registered and keeps its place), PLBR3d (`Tree.SetSpent` adds to the spend), PLBR3e (`Pool.Waiters` counts only places not held) |
| W3 | `TestTree_0089/hooks_table` (every hook × `Stop`, `Shutdown`, a second `Shutdown`; `onStop` records each signal closed and its cause; record pass 4: pass 3's "`Tree.Closing` is closed by the first `Shutdown` only" becomes "each signal is closed once, by the first `Stop` or `Shutdown` that reaches it", since `Tree.Closing` is retired by MR14; record pass 5, MR15: leg `drain_off_lock`, the drain hook held at `onDrain` finds `Tree.mu` free by a `TryLock` through the test's accessor, and the `Shutdown` or the last owner's end that started it has returned) | the hooks do not exist | one plant per leg, each a single transition; PLW3a: `Shutdown` calls the drain hook inline under `Tree.mu` |
| MR15 | as W3's `drain_off_lock` | as W3 | PLW3a |
| BR4 | `TestAdmit_0089/budget_ended_counted` (2026-12-21, pass 3) | at pass 2's tree m3 is admitted after m1, which spent $1.50 of $1.00, ends | PLA6b (`Tree.End` does not add the spend to `rolled`) |
| BR5 | `TestTreeAPI_0089/move_refuses_end`; `TestTreeAPI_0089/state_table` | at pass 2's tree `Tree.Move(Ending, EndWritten)` sets `Ended` | PLBR5 (`Tree.Move` takes a move into `Ended`) |
| BR6 | `TestTreeAPI_0089/end_names_input`; `TestTreeAPI_0089/state_table` | at pass 2's tree the refusal reads "cannot end from state Ending" | PLBR6 (`Tree.End` blames the state for a wrong input) |
| BR7 | `TestNext_0089/table` (70 pairs through `Next`, a guard of pass 2's machine); `TestTreeAPI_0089/state_table` (70 pairs through `Tree.Move` and `Tree.End`) | `table`: a guard, its red from its plants; `state_table`: as BR5 | PLBR7a (`Opening` + `TurnReturned` taken), PLBR7b (`Ending` + `Panicked` dropped) |
| BR8 | `TestTreeAPI_0089/move_ready`, `…/move_cancel_held`, `…/give_back_once` | at pass 2's tree the move does not make the place ready, the held place stays queued after the cancel's move, and a place given back by its wait is given back again at the end | PLBR8a (no `Place.Ready` at the move), PLBR8b (no give-back at the cancel's move), PLBR8c (`Place.Abandon` ignores the given-back mark) |
| BR9 | `TestTreeAPI_0089/set_spent_refuses` | `Tree.SetSpent` returns no error at pass 2's tree (a compile red); its assertion red from its plants | PLBR9a (negative cost), PLBR9b (NaN), PLBR9c (infinite cost) |
| S5 | g4 over the P1 tests | — | none: a rule |

**Gates.** g1, g2, g4, g7, g10, g11, g13, g15, g16. **Docs rows.** `subagent/doc.go`; `docs/architecture.md` (the `subagent` package's
line); *(2026-12-21, BR2)* `subagent/spec.go` — open: moved to P5. **Reuse from the branch.** `subagent/budget.go` `CheckBudget` (its text unchanged); `refuseStart`'s depth check, moved into
`Tree.Admit`. **Exit.** The criterion above. **Size.** M.

### P2. The turn over `clientConn`

**Goal.** A pure refactor: the turn's client methods go through `clientConn`; `promptOn` becomes the session lookup plus `runTurn`; the
outer turn's behaviour and every golden are byte-identical.

**Files** (checked by a search at `5cc4f77` of `acpserver`'s non-test files for `*acp.AgentSideConnection`, 15 files, and for the methods
called on a connection, 13 methods; `acpserver/notice.go` calls `Negotiated` on `connOf`'s result and compiles unchanged;
*(2026-12-21, BR10, "Note them read-only (Recommended)")* `acpserver/extensions.go`, `acpserver/minionroll.go`,
`acpserver/minionsession.go` and `acpserver/title.go` are read and unchanged; they pass `connOf`'s result to `newUpdates`/`turnTools`;
the tests that
name the type, `acpserver/agent_test.go`, `acpserver/authsignin_test.go`, `acpserver/minionrun_0076_test.go`, `acpserver/prompt_test.go` and `acpserver/session_test.go`, build
real connections and pass them, which still compile, so they are read and unchanged):

* `acpserver/clientconn.go` (new: the interface and the compile-time assertion)
* `acpserver/peer.go` (`peer.conn`, `bind`, `connOf`), `acpserver/agent.go` (`promptOn`, `runTurn`, `turnTools`), `acpserver/prompt.go`
  (`updates.conn`, `newUpdates`), `acpserver/authsignin.go`, `acpserver/clientfs.go`, `acpserver/clientterm.go`, `acpserver/commands.go`,
  `acpserver/grants.go`, `acpserver/minionbg.go` (`askRoot`), `acpserver/minionclient.go` (`target`, `terminalOf`), `acpserver/modes.go`,
  `acpserver/personality.go`, `acpserver/question.go`, `acpserver/rules.go`, `acpserver/trust.go`
* `acpserver/turn_0089_test.go` (new)

**Rows.** CC1, CC2, CC3, CC4. From 2026-12-21: BR10, BR11, BR12.

| Row | Test | Red at base because | Plant |
| :--- | :--- | :--- | :--- |
| CC1 | the whole suite and goldens on the three hosts | a guard | PLCC1 |
| CC2, BR12 | the compile-time assertion; `TestClientConnMethods_0089` | `clientConn` does not exist | ~~PLCC2~~ *(2026-12-21, BR12, "Plant an extra method (Recommended)")* PLCC2: an extra method `*acp.AgentSideConnection` also has (`Done`) added to `clientConn`, caught by `TestClientConnMethods_0089`'s exact-set check with `[CC2]` |
| CC3, BR11 | `TestRunTurn_0089/sends_through_given_conn` *(2026-12-21, BR11, "Scope CC3 to runTurn's sends (Recommended)": the test holds `runTurn`'s own sends; `startTitle` and `reconcileMinions` keep `Agent.connOf` until P3/P6)* | `runTurn` does not exist | PLCC3 |
| BR10 | step 0's Files mode over the symbols P2 changes, against the amended Files list | a placement: the first attempt's run named the four files | none |
| CC4 | `TestClientConn_0089/no_conn_is_nil` (in `acpserver/turn_0089_test.go`) | a guard on today's `*acp.AgentSideConnection` nil checks; new on the interface | PLCC4 |

**Gates.** g1, g2, g3, g5, g6, g7, g10, g11, g15, g16. **Docs rows.** `docs/architecture.md` (the turn's path). **Reuse from the branch.**
None. **Exit.** The criterion above, with the suite unchanged on the three hosts. **Size.** M.

### P3. No wire: a minion opened and run directly

**Goal.** A minion's session is made by a direct call (`asMinion`, its file, its first entry, its `liveMCP` over the root's manager) and
its turn runs by `runTurn(ctx, ms, brief, minionConn)` on its run goroutine. The link, its `agentproc.InProcess`, the internal peer, the
`_meta.gobble.minion` path and `minionClient` as an `acp.Client` are deleted. The run registry and the closes keep 0076's mechanism
until P5 replaces them (here and through P4, which reads their set of runs from the tree; record pass 3 aligns this with P4's "one more
phase"), retargeted from the link to a per-root holder without a connection (`minionLink` keeps its name and loses `proc`, `conn` and
`peer`); minion sessions stay in `Agent.sessions` with `minionIDs`, so only the transport changes and the `_0076` suite is the net.

*(2026-12-21, the owner's rulings BR17 to BR28, before pass 1's code. A foreground run's turn runs on a short-lived turn goroutine, and
the run waits for its return or for its cancel plus `closeWait` (R375's bound, R465 kept); every direct turn is claimed through
`Agent.claimMinionTurn`, which checks the minion's liveness and the run's context first, and released when `runTurn` returns (BR17); a
panic on the turn goroutine is recovered there and handed to the run (BR18). A foreground start keeps the base's open-then-spawn order
and its synchronous refusal; B4, E7 and DF2 hold for background runs here and for the foreground in P4 (BR19). The direct open is
`openMinion`, `newSessionOn`'s minion path without the wire, `readMinion`'s checks kept as a guard (BR20); a minion is closed while its
root lives by `Agent.closeMinion` (BR21); the holder is made only for a live root (BR23). X1 is narrowed row by row and its legs deleted
(BR22). `minionConn.NotifyExtension` drops and the elicitation methods answer -32601 (BR24); `endpoint` stays (BR26).)*

*(2026-12-22, before pass 2's code: the code review of pass 1 returned FIX REQUIRED, and the owner ruled its further points, written in
as the MADR's rows BR29 to BR31. A panic on the foreground turn goroutine is logged there, once, so one after the run's cancel is not
lost (BR18's dated note); a run's end writes are panic-safe, recovered once, logged once and never re-entered, on both paths (BR29);
`Agent.closeMinion`'s cancel and removal are one section of `Agent.mu` (BR30); `Agent.minionInfoOf`'s parent, root, depth and tools
refusals each regain a leg (BR31). Every file pass 2 changes is in the Files list below; none joins it.)*

*(2026-12-22, deviation, before pass 3's code: the delta review of pass 2 returned FIX REQUIRED on one test gap (BR29's "never entered
again" had no test) and three small gaps against BR29 and BR18. A third build pass on one phase is a deviation; the owner ruled it,
quoted: **"Pass 3: gap plus the 3 minors (Recommended)"**. The MADR's BR29 carries three dated amendments and BR18 one; the table
below maps each to its leg and plant. The test hook `Agent.afterForegroundEnd` is added to `acpserver/agent.go` and called in
`acpserver/minion.go`, both in the Files list; no file joins it.)*

**Files** (checked by a search at `5cc4f77` for `linkFor`, `taps`, `linkGrace`, `afterRunEnd`, `minionIDs`, `a.links`, `closeLink`,
`minionClient`, `openMinion`, `readMinion`, `minionNewMeta`, `askRoot`, `askGate`, `refuseMinion` and `agentproc`; each file below names
one of them; *(2026-12-21, BR13, "Note them read-only (Recommended)")* `acpserver/minionbg_0076_test.go`,
`acpserver/minionbg2_0076_test.go`, `acpserver/minionbg6_0076_test.go` and `acpserver/minionbg7_0076_test.go`, which build
`&minionRunner{a, parent}` and call its `Start`, and `subagent/tool.go`, which calls `Start` through `subagent.Runner`, are read and
unchanged: P3 keeps `minionRunner{a, parent}` and `Start`'s signature until P5):

* `acpserver/minion.go` (`linkFor`, `minionLink`, `minionRunner.Start`), `acpserver/miniontask.go` (new: the run goroutine and its
  top-level `defer`), `acpserver/minionsession.go` (`openMinion` direct; `readMinion`, `minionNewMeta` deleted),
  `acpserver/minionbg.go` (`startBackground`, `runBackground` over `runTurn`; `askRoot` direct), `acpserver/minionclient.go` moved to
  `acpserver/minionconn.go` (`minionConn`: the forwarding kept; `acp.Client` glue and watcher goroutines dropped),
  `acpserver/agent.go` (`newSessionOn`'s minion branch, `linkMu`, `linkGrace`, `taps` deleted), `acpserver/peer.go` (`peer.internal`,
  `refuseMinion`'s link branch), `acpserver/export_test.go`
* added at record pass 2 (the review's Files gaps, each naming a symbol this phase deletes or changes): `acpserver/question.go`,
  `acpserver/grants.go` (`askRoot`'s callers), `acpserver/modes.go` (`askRoot`; `refuseMinion`), `acpserver/config.go` (`minionMember`,
  the `_meta.gobble.minion` reader, deleted), `acpserver/minionroll.go` (`a.links` and `client.runOf` in its liveness check, retargeted to
  the per-root holder)
* `subagent/report.go` (B22)
* tests: `acpserver/minion_0076_test.go`, `acpserver/minionbg3_0076_test.go`, `acpserver/minionbg5_0076_test.go`, `acpserver/minionentries_0076_test.go`,
  `acpserver/minionrun_0076_test.go`, `acpserver/minionshare_0076_test.go`, `acpserver/minionperm_0076_test.go`, `acpserver/minionask_0076_test.go`, `acpserver/peer_0076_test.go`
  (`peer.internal`) (each names a deleted symbol: rewritten against the new path, assertions kept); `acpserver/miniontask_0089_test.go`
  (new); `subagent/report_test.go`
* *(2026-12-21, BR16, "Approve as written (Recommended)": step 0's full re-scan, the owner's "Full re-scan first". go-shared `f415f1c`'s Files mode
  over 152 symbols, every member of `minionLink`, `minionTaps`, `minionRunner`, `minionRun`, `minionClient`, `askGate`, `minionNewMeta`
  and `minionInfo` and every name this phase deletes, renames or changes, names 31 files: the 27 listed above and the four here. The
  build's step 0 re-runs that set less `minionTaps.in` and `minionTaps.out`, whose one-line struct go-shared's declaration search does not
  read; `git grep` finds them only in `acpserver/minion.go` and `acpserver/minion_0076_test.go`, both listed.)* Rewritten, assertions
  kept: `acpserver/minionbg4_0076_test.go` (`persistedAtExit`'s running leg, near line 198, prompts minion `s2` through
  `b.link().conn.Prompt`, which this phase deletes; it prompts through the same direct path the rewritten `minionFixture` gives
  `acpserver/minion_0076_test.go`'s link prompts). Read and unchanged, since this phase keeps `minionInfo`, `minionRun` and their
  members: `acpserver/mcp.go` (`mcpFor` takes `*minionInfo` and reads `info.root`), `acpserver/rules.go` (reads `s.minion.root` and
  `s.minion.agent`) and `acpserver/minionusage.go` (reads `minionRun.marked` and `minionRun.opened` and calls `trackedRun`, whose
  signature this phase keeps; P4 changes it). `acpserver/minionbg7_0076_test.go` (BR13) also reads `b.link().client.gate`, and
  `acpserver/minionbg5_0076_test.go` the same: `minionLink.client` is the root's one `minionConn`, which keeps `minionClient`'s gate,
  run set, stops and terminals until P4 moves the run set to the tree, and each minion's peer's `conn` is that `minionConn` (BR15), so
  the read compiles unchanged.
* *(2026-12-21, BR27, "Apply all 12 recommended (Recommended)")* `acpserver/turn_0089_test.go` (`TestRunTurn_0089` gains the leg
  `minion_sends_through_its_conn`; P2's legs unchanged)

**Rows.** K3, K4, A1, A3 (wired), A4, A10, A15, A16, B3 (wired), B4, B6, B7, B9, B10, B11, B14, B22, B30 (its `Opening` half), B31,
MR6 (its P3 half), E7, DF2, DF8, F1, G1, G3, G4, G6, G7, G8 (fallback), G9, G10, T1, T2, T3, T7, H6, H11, M8 (its P3 half). A9 moved to
P4 at record pass 2: it needs the wired tree's `Guard.Drop`. From 2026-12-21: BR13, BR14 (its P3 half), BR15, BR16; BR17, BR18, BR19
(its P3 half: B4, E7 and DF2 on the background path), BR20 to BR28. From 2026-12-22: BR29, BR30, BR31; at pass 3, BR29's three dated
amendments and BR18's one.

| Row | Test | Red at base because | Plant |
| :--- | :--- | :--- | :--- |
| K3 | `TestMinionRunsBesideParent_0089`; `TestNoMinionWire_0089` | at the base the minion's frames cross the link *(2026-12-21, BR25: `TestMinionRunsBesideParent_0089` is a guard at the base, a background minion's turn already running beside the parent, held by PLK3; `TestNoMinionWire_0089`'s outer-recorder assertion is a guard, its `go list` import assertion red at the base)* | PLK3 |
| K4 | `TestMinionTool_0089/unbuilt_fields_refused` | a guard | PLK4 |
| A1 | `TestMinionSpawn_0089/background_start_text` | a guard | ~~PLA1~~ *(2026-12-21, BR25: PLA1 needs a node, which P3 does not make; it stays P1's)* PLA1w: the background start text without the id |
| A3 | `TestPoolAdmit_0076/admit_refuses_at_once`; `TestMinionPool_0089/queue_full_refused` *(2026-12-21, BR25: in P3 it asserts no spawn entry and no inbox ticket; "no node" moves to P4)* | a guard on the text; new on nothing written | PLA3 |
| A4 | `TestMinionTool_0076/unknown_agent`; `TestMinionTool_0089/unbuilt_fields_refused` | a guard | PLA4 |
| A10 | `TestMinionSpawn_0089/ctx_done_refused` | new name | PLA10 |
| A15 | `TestMinionBackground_0076/queued_start_has_id` | a guard | as 0076 PLB3 |
| A16 | `TestResolve_0076/unknown`, `…/unusable`, `…/not_allowed`, `…/no_tools_model` | a guard | as 0076 PL6 to PL9 |
| B3 | `TestMinionRun_0089/opened_entry` | a guard on the entry; new on the direct open | PLB3 |
| B4 | `TestMinionRun_0089/open_fails` *(2026-12-21, BR19: the background path in P3; the `foreground` leg in P4)* | at the base `done` is not closed (D2) *(2026-12-21, BR19: on the background path the base already ends `failed` and closes `done`: a guard, held by PLB4)* | PLB4 (background path) |
| B6, B7, B10, B11 | `TestMinionResult_0076/completed`, `…/cut_at_output_limit`, `…/refused`, `…/failed` | a guard | as 0076 |
| B9, H6 | `TestMinionRun_0089/max_calls_limited` | new name: no `_0076` test pins `MaxCalls`' status | PLB9 |
| B14 | `TestMinionRun_0089/panic_recovered` *(2026-12-21, BR18: legs `foreground_turn` and `background_turn`)* | at the base a panic in the handler is not recovered | PLB14 *(2026-12-21, BR18: and PLB14b, no `recover` on the turn goroutine)* |
| B22 | `TestReport_0089/empty_completed` | at the base no line is written | PLB22 |
| B30, MR6, BR14 | `TestMinionRun_0089/panic_per_step`, the leg after the opened entry *(2026-12-21, BR14: the written set is the run's `minionTask`'s in P3, `Node.written` from P4)* | new name | PLB30 |
| B31 | `TestMinionRun_0089/claims_its_turn` *(2026-12-21, BR25: legs `outer_cancel_reaches_turn`, an outer `session/cancel` naming the minion's id ends its turn `cancelled`, and `second_turn_refused`, a second direct turn refused "a prompt is already running")* | a guard: at the base the minion's `session/prompt` over the link claims its turn; the direct call must keep that, held by its plant | PLB31 |
| E7 | `TestMinionRun_0089/open_fails` (the spawn entry and `failed` end asserted) | at the base the spawn follows the open *(2026-12-21, BR19: only for a foreground start, whose half moves to P4; on the background path the spawn already precedes the open: a guard, held by PLE7)* | PLE7 (background path) |
| DF2 | `TestMinionRun_0089/open_fails` (a close returns at once) | D2 *(2026-12-21, BR19: a guard on the background path; the foreground half in P4)* | as B4 |
| DF8 | `TestNoMinionWire_0089` | the link exists (the `go list` import assertion) | ~~as K3~~ *(2026-12-21, BR25: PLK3 cannot fail this test)* PLDF8: the minion opened through an `agentproc.InProcess` again |
| F1 | `TestMinionFallback_0076`, `…/background_call_open` | a guard | as 0076 PL58, PL91 |
| G1, G8 (fallback) | `TestMinionQuestion_0076/fallback`, `…/fallback_one_at_a_time` | a guard | as 0076 PL48, PL86b |
| G3 | `TestMinionSharedRules_0076` | a guard | as 0076 PL47 |
| G4 | `TestMinionQuestion_0089/deny_fails_call_only` | new name | PLG4 |
| G6 | `TestMinionCeiling_0076` | a guard | as 0076 PL46 |
| G7 | `TestMinionQuestion_0076/print` | a guard | as 0076 PL49 |
| G9 | `TestMinionLifecycle_0076/question_while_held` | a guard | as 0076 PL98c |
| G10 | `TestMinionGrants_0076/session_inherited`, `…/turn_not_inherited`, `…/never_past_ceiling` | a guard | as 0076 PLA14a, PLA14b |
| T1 | `TestMinionDelivery_0076/turn_waits` | a guard | as 0076 PL83a |
| T2 | `TestMinionDelivery_0076/steer_mid_turn`, `…/report_during_compaction` | a guard | as 0076 |
| T3 | `TestMinionLifecycle_0076/error_end_holds_response` | a guard | as 0076 PL98a |
| T7 | `TestMinionCompactionKeepsIDs_0076` | a guard | as 0076 PL28 |
| H11 | as A3 | as A3 | as A3 |
| M8 | the `_0076` suite, before and after | a guard | their 0076 plants where re-run |
| BR13 | step 0's Files mode over the symbols P3 changes or deletes, against the amended Files list | a placement: the first attempt's run named the five files | none |
| BR15 | `TestMinionConn_0089/negotiated` (in `acpserver/miniontask_0089_test.go`); the `_0076` forwarding tests (M8) | new name | PLBR15 |
| BR16 | step 0's Files mode over the re-scan's symbol set less `minionTaps.in` and `minionTaps.out`, against the amended Files list; `TestMinionReportPersisted_0076/running_at_exit_reported` (`persistedAtExit(true)`) in `acpserver/minionbg4_0076_test.go`, its assertions kept (M8) | a placement: the re-scan named the four files; the rewritten leg is a guard | none: a placement |
| BR17 | `TestMinionRun_0089/claim_released_at_turn_end`, `…/cancel_before_claim`, `…/closed_before_claim` (in `acpserver/miniontask_0089_test.go`; *(2026-12-21, P3 pass 1: its sub-legs `root_closed` and `minion_closed`, the second PLBR17c's, "P3, pass 1", Deviations)*); the BR16 fixture's turn through `Agent.claimMinionTurn`; `TestMinionRollUp_0076/past_closewait_stopping`, `…/past_closewait_close_one_end`, `…/turn_never_claimed`, unchanged (M8) | new names: `claimMinionTurn` does not exist at the base; the `_0076` legs are guards | PLBR17a, PLBR17b, PLBR17c |
| BR18 | `TestMinionRun_0089/panic_recovered`'s legs `foreground_turn` and `background_turn`; `TestMinionRun_0089/panic_per_step`'s P3 leg and its leg `claimed_before_panic`; *(2026-12-22, the review's finding)* `panic_recovered`'s leg `foreground_turn_after_cancel` | at the base a panic in a minion's turn is not recovered by the run; *(2026-12-22)* at pass 1 a panic on the turn goroutine after the run's cancel is never logged; *(2026-12-22, pass 3)* the counts in `foreground_turn` and `background_turn` are guards at pass 2's tree, their red from PLB14d and PLB14e | PLB14, PLB14b, PLB30c *(2026-12-24, BR83: re-aimed onto `TestMinionLifecycle_0076/real_end_after_expiry_dropped`)*; *(2026-12-22)* PLB14c; *(2026-12-22, pass 3)* PLB14d, PLB14e |
| BR19 | `TestMinionRun_0089/open_fails` (background); `TestMinionProviderRefusals_0076/start_refused`, `TestMinionEntries_0076/first_entry_append_fails`, `…/spawn_append_and_close_fail`, unchanged (M8) | a guard: the base already orders the background spawn first and the foreground open first | PLE7, PLB4 (background path) |
| BR20 | `TestMinionRun_0089/open_steps`; `TestMinionMetaChecked_0076/unknown_mode`, `TestMinionMeta_0076/fields`, `…/parent_is_a_minion`, ported to `openMinion` with the job, assertions kept | `open_steps`: a guard on the link's open, new on the direct one; the ported legs are guards | PLBR20a, PLBR20b, PLBR20c |
| BR21 | `TestMinionSharesMCP_0076/minion_close`, `…/abandoned_turn`'s four legs, `fsTerminalForeignID`'s and `fsTerminalReleased`'s close in `acpserver/minionask_0076_test.go`, `TestMinionListHidden_0076/closed`, `TestMinionLinkClosed_0076`'s `child_opening_as_parent_closes` and `children_closed`, each ported to `Agent.closeMinion`, assertions kept; the read-only `acpserver/minionbg6_0076_test.go` leg `opened_append_fails` | guards: each held at the base by the link's `session/close` | PLBR21 |
| BR22 | `TestMinionTool_0089/outer_minion_meta_ignored`; the deleted legs named in the execution record with X1 | at the base an outer `_meta.gobble.minion` is refused (R19) | PLBR22 |
| BR23 | the read-only `acpserver/minionbg6_0076_test.go` leg `root_closed`; `TestMinionLinkClosed_0076`'s `root_closed_while_opening` and `link_after_root_closed`, ported against the holder, assertions kept | guards: at the base `linkFor` refuses a closed root | PLBR23 *(2026-12-24, BR84: re-aimed onto `TestMinionClose_0089/close_during_spawn/first_minion_after_remove`)* |
| BR24 | `TestMinionConn_0089/extension_dropped`; `TestMinionCompacts_0076`, unchanged | new name: `minionConn` does not exist at the base | PLBR24a, PLBR24b |
| BR25 | as K3, DF8, A1, A3 and B31 above, as amended | as those rows | PLK3, PLDF8, PLA1w, PLA3, PLB31 |
| BR26 | `TestTwoPeersKeepTheirCapabilities_0076`, `internal: true` dropped, assertions kept | a guard | as 0076 PL88a |
| BR27 | `TestRunTurn_0089/minion_sends_through_its_conn` (in `acpserver/turn_0089_test.go`) | new name: no minion's direct turn at the base | PLCC3m |
| BR28 | `TestMinionResult_0076/failed`, unchanged; `TestMinionRun_0089/failed_line_names_reason` | new name | PLBR28 |
| BR29 | `TestMinionRun_0089/end_write_panics`, legs `foreground_normal`, `foreground_recover`, `background` (in `acpserver/miniontask_0089_test.go`); *(2026-12-22, pass 3)* legs `foreground_reentered`, `background_opened`, `usage_update_after_end` | at pass 1: `foreground_normal` on its warning (no end, no warning), `foreground_recover` and `background` by the test process's death (the second panic in a deferred function); *(2026-12-22, pass 3, at pass 2's tree)* `foreground_reentered` a compile red (the hook `afterForegroundEnd` is new), its assertion red from PLBR29e; `background_opened` on its warning (the opened mark not named); `usage_update_after_end` on its outcome (`failed` "internal error") and its warning (nothing missing) | PLBR29a, PLBR29b, PLBR29c, PLBR29d; *(2026-12-22, pass 3)* PLBR29e, PLBR29f, PLBR29g |
| BR30 | `TestMinionClose_0089`, legs `claim_in_close`, `claimed_first_cancelled` (in `acpserver/miniontask_0089_test.go`) | new name (the hook `Agent.afterMinionTaken`), its assertion red from PLBR30a; `claimed_first_cancelled` a guard, held by PLBR30b | PLBR30a, PLBR30b |
| BR31 | `TestMinionInfo_0089`, legs `unknown_parent`, `not_under_root` (`other_root`, `root_is_a_minion`), `bad_depth`, `no_tools` (in `acpserver/miniontask_0089_test.go`) | guards: the refusals exist at pass 1, untested; each held by its plant | PLBR31p, PLBR31r, PLBR31d, PLBR31t |

**Gates.** g1, g2, g3, g4, g5, g6, g7, g10, g11, g13, g15, g16. **Docs rows.** `docs/architecture.md` (the engine: no link);
`acpserver` doc comments that name the link. **Reuse from the branch.** None. **Exit.** The criterion above; the `_0076` suite green with
only the listed test files rewritten. **Size.** L.

### P4. The tree wired: one owner per run, found through the trees

**Goal.** Each run is a node of its root's `subagent.Tree`, admitted by `Tree.Admit` under the guard (`Guard.Commit`, then the `go`
statement: A17) and owned by its run goroutine; `liveSession.runs` holds a root's tree; minion sessions leave `Agent.sessions` for the
tree and every request naming one is found by `Agent.sessionFor`; ids are guarded through the trees (L25); `session/list` omits minions;
the fork and clone refusal and `/usage` read the tree; the two-level `Levels` is deleted. The closes keep P3's mechanism (the per-root
holder, `endRuns`, `endTurns`, the claims) for one more phase, with their set of runs read from the tree instead of `Agent.sessions` and
`minionClient.runs`; P5 replaces them.

*(2026-12-21, carried from P3's step 0 under the owner's rulings BR13 to BR15: three items land here, where each run is a node. (1)
BR14, "On minionTask now, Node in P4 (Recommended)": the run's written set moves from P3's `minionTask` onto `Node.written`. (2) The
owner reports the run's final spend with `Tree.SetSpent` before `Tree.End`, since a `SetSpent` after `End` changes the spend of a node
already removed, which never reaches `rolled` (P1's g15 delta review, "P3's owner reports the final spend before `End`": P3 calls
neither, so it is P4's owner). (3) The owner's wait for its slot, which has no exported route yet (the MADR's names-table notes): P3's
runs keep `subagent.Levels`' `Pool.Acquire` and `Pool.Admit`, so the route, and any name it exports, is P4's, and P4's step 0 names it
against the names table before code.)*

*(2026-12-22, the owner's rulings BR32 to BR37 on pass 1's step 0, quoted: **"Apply all 6 recommended (Recommended)"**. (1) BR32: a
foreground start writes the spawn under the guard and opens on its run goroutine; R327's, R374's and R375's legs are restated as "the
run ends failed" (R375: the append's error alone, no session, the place given back, the node removed). (2) BR33: item (3)'s route is
`Tree.WaitSlot`, and P4 exports `Tree.Lookup`, `Tree.MarkWritten`, `Tree.Written`, the `Written` constants and `Node.Done`, no more;
item (1)'s move goes through `Tree.MarkWritten`. (3) BR34: no claimant and no bound gives a run's slot back early; the place returns at
`Tree.End` after the turn's real end; `lifecycleExpiryFreesSlot` and R464's second-minion assertion are restated, R465's legs kept. (4)
BR35: A17's wired leg is restated to P1's hooks, reached through `Agent.treeHooks`. (5) BR36: the Files amendment below. (6) BR37: E6's
hook is `Agent.beforeMinionEnd`. Restating a kept test is allowed only where one of these rows says so.)*

*(2026-12-22, the owner's rulings BR38 to BR42 on pass 2's step 0, quoted: **"Reachable until closed (Recommended)"**, **"Hybrid: one
resolver + scope table (Recommended)"**, **"Accept the 15 as proposed (Recommended)"** and **"Root-or-minion, refuse after end
(Recommended)"**. (1) BR38: the root's holder keeps each minion session it opened until it is closed; `Agent.sessionFor` finds a
minion through the roots' trees, then through its root's holder; L9's test gains the legs `never_opened` and `closed`, and
`ended_reachable` is new; R431's `clientLimitsAfterEnd`, R459 and R465's clone leg are kept unchanged. (2) BR39: `extSession` takes
the method's name and enforces `extScopes`; `extCompact`'s and `extSetSessionName`'s own minion checks give way to it, with the same
text; `acpserver/personality.go` joins the Files for its call. (3) BR40: the twenty scopes. (4) BR41: the queue group refused by
`refuseEnded` once the minion's run has ended. (5) BR42: L8's table and its plants restated for the five root-only methods. A third
build pass on P4 is owner-ruled; its execution entry carries the deviation.)*

*(2026-12-22, the owner's ruling BR43 on pass 3's stop, quoted: **"C9 fix + full P4 review (Recommended)"**. The setup of
`TestMinionRollUp_0076/tree` (R68), `TestMinionUsageLine_0076/nested_live` (R384),
`TestMinionSharesMCP_0076/abandoned_turn/left_during_parent_close` (R365) and `TestMinionAbortRetry_0076/abort` (R73) is restated, their
assertions kept: before its first depth-2 start each calls `minionFixture.standIn` on its depth-1 parent, which admits, commits and
moves a node for it into `Running` and ends it at the test's cleanup. For R73 the helper waits until `Tree.Lookup` no longer finds the
ended run's id, then admits the stand-in. A node with no run binding is no run of the closes' sweep, `Agent.trackedRun` or
`Agent.runsOf`, and `Agent.sessionFor` finds an opened minion's session through its root's holder. Restating a kept test is allowed
only where a row says so.)*

*(2026-12-22, the owner's rulings BR44 to BR49 on the full P4 review, quoted: **"Names-table deletion row (Recommended)"** (BR44),
**"Narrow 'stopping' (Recommended)"** (BR45), **"Wire Tree.Stop now"** (BR46), **"Add both as recommended (Recommended)"** (BR47,
BR48), and R73's premise note as the review wrote it (BR49). (1) BR44: `minionLink.pools` is deleted with `Levels`, by the names
table's row. (2) BR45: `Agent.stateOf` shows `stopping` only for a `Stopping` node, an `Ending` node whose end is not written, or a
mark; a background run's `Tree.End` runs where its untrack runs, after `afterRunEnd`. (3) BR46: `Agent.Cancel` of an id with a node
and no session calls `Tree.Stop(id, CauseUser)`, then cancels the run through its binding; the run ends with B2's outcome. That is the
whole of the `Tree.Stop` wiring L25 needs: one caller in `acpserver/agent.go`, already listed; no file and no other row moves. (4)
BR47: A3's wired leg asserts no node; the final `Tree.SetSpent` is called before every `Tree.End`, untested until P6. (5) BR48: P5's
note. (6) BR49: R73's leg as BR43 states. No file joins the list.)*

*(2026-12-22, the owner's ruling BR50 to BR53 on the code review of P4 pass 5, quoted: **"Pass 6: both fixes + probe the races
(Recommended)"**. (1) BR50: `claimRun` keeps the spend of the roll-up it writes on the run, and `minionTask.endNode` reports it when
its task did not take the claim; the test hook `Agent.afterMinionSpend` reads the spend `Tree.SetSpent` took, so BR47's final
`Tree.SetSpent` is tested in P4 (BR47's "untested until P6" above is superseded for the claimed paths and a run's own end). (2) BR51:
`endRuns` claims a foreground run that has not opened. (3) BR52: the window between a background run's `Done` and its `Tree.End`,
probed by a deterministic leg, with `TestMinionLifecycle_0076` run 200 times on the Windows laptop. (4) BR53: a close during a failed
spawn, probed by a deterministic leg; fixed only under a decided row. A sixth build pass on P4 is owner-ruled; its execution entry
carries the deviation. No file joins the list: the production changes are in `acpserver/minion.go`, `acpserver/minionbg.go`,
`acpserver/miniontask.go` and `acpserver/agent.go`, and the legs in `acpserver/miniontree_0089_test.go`.)*

*(2026-12-22, the owner's ruling on the delta review of P4 pass 6, quoted: **"Pass 7: test leg + ticket race (Recommended)"**, and on
BR53's authority, **"Accept A9 and L11 (Recommended)"**. (1) BR50's dated note: the legs `background_close_wait` and
`foreground_close_wait` hold the claimant's roll-up append until the run goroutine has reached its end hook and then taken a spend or
parked in its wait for the claimant's; PLBR50-wait deletes that wait. (2) BR54: a background run's ticket and held call are set with
its spawn mark, after `Guard.Commit`, in `minionRun.started`, so no sweep claims a run before its ticket exists; its leg
`TestMinionCloseClaims_0089/start_window`, its plant PLBR54. (3) BR53's authority note. A seventh build pass on P4 is owner-ruled;
its execution entry carries the deviation. No file joins the list: the production change is in `acpserver/minion.go` and
`acpserver/minionbg.go`, and the legs in `acpserver/miniontree_0089_test.go`.)*

**Files** (checked by a search at `5cc4f77` for `a.sessions[`, `minionIDs`, `takeMinions`, `descendants`, `refuseTracked`, `runsOf`,
`trackedRun`, `tracked()`, `stateOf`, `newSessionOn`, `Levels`, `NewTree` and `.For(`; step 0's Files mode over these symbols confirms
it):

* `acpserver/miniontask.go` (admission through `Tree.Admit` and the guard; the node's states), `acpserver/minion.go` (`minionRunner` over
  the tree; the per-root holder's run set from the tree), `acpserver/minionbg.go` (`startBackground`'s admission; `endRuns`' set from the
  tree), `acpserver/agent.go` (`sessionFor`, `liveSession.runs`; `newSessionOn` and `open` guarding ids through the trees; `Cancel` and
  `setConfigOptionOn` through `sessionFor`; `minionIDs` and the minion entries of `sessions` deleted), `acpserver/extensions.go`
  (`extSession`, `descendants`' callers), `acpserver/modes.go` (`setModeOn`'s lookup), `acpserver/minionroll.go` (`reconcileMinions`'
  liveness from the trees), `acpserver/minionusage.go` (`stateOf`, `minionEntries` from the tree), `acpserver/minionsession.go`
  (`refuseTracked` from the tree), `acpserver/peer.go` (`refuseMinion` over `sessionFor`), `acpserver/export_test.go`
* `subagent/pool.go` (`Levels` and `NewLevels` deleted; the tree holds the pools)
* tests: `acpserver/miniontree_0089_test.go` (new); `acpserver/minion_0076_test.go`, `acpserver/minionrun_0076_test.go` (both name
  `minionIDs`, the review's Files gap), `acpserver/minionentries_0076_test.go` (`l.pools.For`), `subagent/pool_test.go` (`TestTree_0076`, the
  `Levels` tests deleted with it); each rewritten against the tree, assertions kept
* added at record pass 3 (the delta check's item 6; each reads a minion's session through `Agent.sessions`, a nil dereference or a vacuous
  pass once minions leave that map): `acpserver/minionconn.go` (`minionOf`, at `5cc4f77` `acpserver/minionclient.go` `minionClient.minionOf`,
  reads `a.sessions[id]` for a minion and goes through `Agent.sessionFor`; the run set `minionClient.runs` and its reader
  `minionClient.runsOf` move to the tree); `acpserver/minionshare_0076_test.go` (`retryOff`, `waitWaiting`, and the reads in
  `TestMinionCompactionSettings_0076` and `TestMinionCompacts_0076`, near lines 653 and 701); `acpserver/minionperm_0076_test.go` (the
  reads in `TestMinionSharedRules_0076` and `TestMinionPlanConsent_0076`, near lines 402 and 484); `acpserver/minionask_0076_test.go`
  (the read in `questionLateAlways`, near line 504). A search at `5cc4f77` for `a.sessions[` and for every range over `Agent.sessions`
  finds no other file that reads a minion's session there: `acpserver/mcp_test.go`, `acpserver/minionbg4_0076_test.go`,
  `acpserver/resume_test.go` (`historyOf`) and `acpserver/toolload_test.go` read roots; `minionFixture.session` (in
  `acpserver/minion_0076_test.go`, listed above) serves the minion reads of `acpserver/minionbg3_0076_test.go`, `acpserver/minionbg5_0076_test.go`,
  `acpserver/minionbg6_0076_test.go`, `acpserver/minionentries_0076_test.go` and `acpserver/minionshare_0076_test.go`, which change with it; `Agent.runsOf` keeps its
  signature, so `acpserver/minionbg7_0076_test.go` compiles unchanged until P5 rewrites it; the other readers (`acpserver/agent.go`,
  `acpserver/extensions.go`, `acpserver/minion.go`, `acpserver/minionroll.go`, `acpserver/minionsession.go`, `acpserver/minionusage.go`, `acpserver/modes.go`, `acpserver/export_test.go`) are already in this
  list
* named at record pass 4 (the delta check's follow-up), read and unchanged here: `trackedRun` (`acpserver/minionbg.go`) keeps its
  signature in this phase and reads its run from the tree, so its test callers `acpserver/minionbg_0076_test.go` and
  `acpserver/minionreleased_0076_test.go` compile unchanged until P5 rewrites them (both are in P5's Files); its other callers,
  `acpserver/minionbg3_0076_test.go`, `acpserver/minionbg5_0076_test.go`, `acpserver/minionentries_0076_test.go`,
  `acpserver/minionsession.go` and `acpserver/minionusage.go`, are already in this list or P3's
* *(2026-12-22, BR33, "Apply all 6 recommended (Recommended)")* `subagent/tree.go` (`Tree.Lookup`, `Tree.WaitSlot`,
  `Tree.MarkWritten`, `Tree.Written`, the `Written` constants, `Node.Done`, the field `Node.written`), `subagent/tree_0089_test.go`
  (`TestTreeAPI_0089`'s legs `lookup`, `wait_slot`, `written`, `node_done`)
* *(2026-12-22, BR36, "Apply all 6 recommended (Recommended)")* `acpserver/miniontask_0089_test.go` (A9's and A17's legs join
  `TestMinionSpawn_0089`, BR19's `foreground` leg joins `TestMinionRun_0089/open_fails`; its `f.a.minionIDs` and minion
  `f.a.sessions[id]` reads rewritten against the tree, assertions kept). Read and unchanged (the step 0 scan's other files):
  `acpserver/autocompact_test.go`, `acpserver/outputlimit_test.go`, `acpserver/personality_switch_test.go`, `acpserver/plan_test.go`,
  `acpserver/sentlimit_test.go`, `acpserver/title_0077_test.go`, `acpserver/title_test.go`, `acpserver/tree_test.go` and
  `acpserver/turn_0089_test.go`, which read roots only; `acpserver/minionbg2_0076_test.go` and `subagent/tool.go`, which call
  `minionRunner.Start`, whose signature P4 keeps (BR13). `liveSession`'s every user is not listed: P4 adds a field only, and step 0
  re-runs the scan without `liveSession`
* *(2026-12-22, BR32 and BR34)* the kept legs restated by ruling, in files already listed: `acpserver/minionrun_0076_test.go`
  (`start_refused`), `acpserver/minionentries_0076_test.go` (`first_entry_append_fails`, `spawn_append_and_close_fail`),
  `acpserver/minionbg3_0076_test.go` (`lifecycleExpiryFreesSlot`, `lifecycleClaimantHeld`'s second-minion assertion)
* *(2026-12-22, BR43)* the setup of four kept legs restated by ruling, assertions kept, in files already listed:
  `acpserver/minionentries_0076_test.go` (`rollUpTree`, `usageNestedLive`), `acpserver/minionshare_0076_test.go` (`abandonedTurn`'s
  `left_during_parent_close` case, `TestMinionAbortRetry_0076`'s `abort` leg); the helper `minionFixture.standIn` in
  `acpserver/minion_0076_test.go`
* *(2026-12-22, BR39, "Hybrid: one resolver + scope table (Recommended)")* `acpserver/personality.go` (`extSetPersonality`'s call of
  `extSession`, which gains the method's name). `TestExtensionScopes_0089` (BR39, BR40) and the client-limits legs of BR38, BR41 and
  BR42 are in `acpserver/miniontree_0089_test.go`, listed above

**Rows.** A9, A17 and MR5 (wired), L8, L9, L25, F8, T8, E6, MR13 (its P4 half: these Files), M8 (its P4 half). *(2026-12-22)* BR32 to
BR37, and BR14's P4 half (the move onto `Node.written`). *(2026-12-22, pass 3)* BR38 to BR42. *(2026-12-22, after pass 3)* BR43.
*(2026-12-22, before pass 4)* BR44 to BR47 and BR49, and A3's wired "no node" (BR47); BR48 is P5's. *(2026-12-22, pass 5, C15)*
BR43's leg `TestMinionStandIn_0089/close_sweeps_no_stand_in`, with PLBR43b restated. *(2026-12-22, pass 6, the code review of
pass 5)* BR50 to BR53. *(2026-12-22, pass 7, the delta review of pass 6)* BR50's wait legs, BR54.
*(2026-12-21, BR19,
"Apply all 12 recommended (Recommended)": B4, E7 and DF2's foreground half lands here with A9 and A17, tested by
`TestMinionRun_0089/open_fails`'s leg `foreground` and held by PLE7 and PLB4 on the foreground path; P4's step 0 re-reads R327's,
R374's and R375's `_0076` legs, whose foreground order this changes, and names their change for a ruling before code.)*

| Row | Test | Red at base because | Plant |
| :--- | :--- | :--- | :--- |
| A9 | `TestMinionSpawn_0089/spawn_append_fails` | at the base the session opens before the spawn entry, and no guard exists | PLA9 |
| A17, MR5 | `TestMinionSpawn_0089/commit_before_go` *(2026-12-22, BR35: legs `drop_at_before_commit` and `drop_after_commit_noop`, through `Agent.treeHooks`)* | the guard is not wired at the base | PLA17b |
| L8 | `TestMinionClientLimits_0089` *(2026-12-22, BR42: its `_gobble/*` legs follow `extScopes`: five refused, fifteen served on a live minion, fork and clone refused "in progress" while it runs)* | a guard on the seven; new on `_gobble/*` through the tree | PLL8a, PLL8b *(2026-12-22, BR42: PLL8b restated, `extSession` refuses every minion id)* |
| L9 | `TestMinionClientLimits_0089/unknown_id` *(2026-12-22, BR38: legs `never_opened` and `closed`)* | new name | PLL9 *(2026-12-22, BR38: restated, `Agent.closeMinion` leaves the minion in its root's holder)* |
| L25 | `TestMinionClientLimits_0089/queued_id` *(2026-12-22, BR46: its `session_cancel` leg as BR46 states)* | at the base a queued minion's id has no session and is unknown to `newSessionOn` | PLL25 *(2026-12-22: and PLBR46)* |
| F8 | `TestMinionHiddenFromList_0076` | a guard (at the base `session/list` filters `minionIDs`) | as 0076 PL65 |
| T8 | `TestMinionFork_0089/refused_while_running` | a guard on the refusal; new on the tree read | PLT8 |
| E6 | `TestMinionUsageLine_0089/stopping_from_tree` *(2026-12-22, BR37: the run held at hook `Agent.beforeMinionEnd`)* *(2026-12-22, BR45: and its leg `end_written_shows_status`)* | at the base `stopping` comes from claims | PLE6 *(2026-12-22: and PLBR45a, PLBR45b)* |
| MR13 | step 0's Files mode over `minionClient.minionOf`, `minionClient.runsOf` and `Agent.sessions`' readers, compared with the Files list above; the four files' `_0076` tests green after the move | a guard | none: a Files fact, checked by the scan |
| M8 | the `_0076` suite, before and after *(2026-12-22: five legs restated by ruling, BR32 and BR34)* | a guard | their 0076 plants where re-run |
| B4, E7, DF2 (foreground), BR19 | `TestMinionRun_0089/open_fails`'s leg `foreground` (the spawn entry, a `failed` end, the report, `done` closed, a close returns at once) | at the base a foreground start opens before its spawn and fails `Start` | PLE7 and PLB4 on the foreground path |
| BR32 | `TestMinionProviderRefusals_0076/start_refused`, `TestMinionEntries_0076/first_entry_append_fails`, `…/spawn_append_and_close_fail`, restated as BR32 states | at the base `Start` refuses synchronously (R327, R374) and R375's error carries the close's | PLE7 and PLB4 (foreground), PLA9 |
| BR33, BR14 | `TestTreeAPI_0089/lookup`, `…/wait_slot`, `…/written`, `…/node_done` (in `subagent/tree_0089_test.go`); BR14's move held by `TestMinionRun_0089/panic_per_step` (PLB30) | new names: each a compile red at the base, its assertion red from its plant | PLBR33a, PLBR33b, PLBR33c, PLBR33d; PLB30 |
| BR34 | `lifecycleExpiryFreesSlot` and `lifecycleClaimantHeld`'s second-minion assertion, restated as BR34 states; R465's legs unchanged | at the base the claim and the bound give the slot back | PLBR34a, PLBR34b |
| BR35 | as A17 | as A17 | PLA17b |
| BR36 | step 0's Files mode over pass 1's symbol set less `acpserver/agent.go:liveSession`, against the amended Files list, exit 0 | a placement | none: a placement |
| BR37 | as E6 | as E6 | PLE6 |
| BR38 | `TestMinionClientLimits_0089/unknown_id` (`never_opened`, `closed`), `…/ended_reachable`; R431's `clientLimitsAfterEnd`, R459 and R465's clone leg, unchanged | at the base the kept legs pass (guards); `ended_reachable` passes at the base (a guard held by PLBR38), the test itself new | PLL9 (restated), PLBR38 |
| BR39 | `TestExtensionScopes_0089/covers_every_method`; the root-only legs of `TestMinionClientLimits_0089` | new names: a compile red at the base; the root-only legs of `_gobble/set_auto_retry`, `_gobble/set_auto_compaction` and `_gobble/set_personality` red at the base, which serves them | PLBR39a, PLBR39b |
| BR40 | `TestExtensionScopes_0089/as_ruled`; `TestMinionClientLimits_0089`'s `_gobble/*` legs | a compile red at the base (`extScopes` is new) | PLBR40 |
| BR41 | `TestMinionClientLimits_0089/queue_after_end` | at the base a steer to an ended minion is queued | PLBR41 |
| BR42 | as L8 | as L8 | PLL8a, PLL8b (restated) |
| BR43 | `TestMinionRollUp_0076/tree`, `TestMinionUsageLine_0076/nested_live`, `TestMinionSharesMCP_0076/abandoned_turn/left_during_parent_close`, `TestMinionAbortRetry_0076/abort`, each calling `minionFixture.standIn` on its depth-1 parent, assertions unchanged *(2026-12-22, pass 5, C15, "Add one test leg (Recommended)": and `TestMinionStandIn_0089/close_sweeps_no_stand_in`, a root closed with a live stand-in and `closeWait` an hour: the close returns at once, no end entry for the stand-in's id)* | once P4 admits through the tree, each fails at its start on A8's refusal without the helper (pass 3's stop report); with it, a guard held by its plants *(2026-12-22, pass 5: the new leg passes at P4's tree, a guard held by PLBR43b; at the base it does not compile, `minionFixture.standIn` being new)* | PLBR43a, PLBR43b *(2026-12-22, pass 5: PLBR43b restated, the close's sweep waits on `Tree.Shutdown`'s snapshot with `Tree.Wait`, caught by the new leg)* |
| A3 (wired), BR47 | `TestMinionPool_0089/queue_full_refused`, which also asserts that `Tree.Lookup` finds no node for the refused id | the leg's "no node" names the tree: a compile red at the base, its assertion red from its plant | PLA3 (run again); PLA14 on the wired leg |
| BR44 | g10 with `--built P0,P1,P2,P3,P4 --deleted-at 5cc4f77` over both records, exit 0, `minionLink.pools` deleted | at the base the field exists; with it deleted and no row, the review's probe gave two `FAIL` lines | PLBR44 (the names-table row removed on a scratch copy of the records) |
| BR45 | `TestMinionUsageLine_0089/stopping_from_tree` and its leg `end_written_shows_status`; R447's `usageOwnEndNotStopping` and `usageStoppingWhileTracked`, unchanged | `TestMinionUsageLine_0089` is new (a compile red at the base); R447's legs are guards | PLBR45a, PLBR45b *(2026-12-24, BR85: this form, `Tree.End` before `afterRunEnd`, retired; P5b's restated PLBR45b holds the window)* |
| BR46 | `TestMinionClientLimits_0089/queued_id`'s leg `session_cancel` | at the base a queued id's `session/cancel` does nothing, and the test's hooks do not exist | PLBR46 |
| BR49 | `TestMinionAbortRetry_0076/abort`, as BR43 | as BR43 | PLBR43a |
| BR50, BR47 | `TestMinionSpend_0089`, legs `own_end`, `background_close`, `background_expiry`, `foreground_close`: the spend `Tree.SetSpent` took, read at hook `Agent.afterMinionSpend`, equals the run's one roll-up's cost, above zero | new names (the test, the hook): a compile red at the pass 5 tree; the claimed legs' assertion red at pass 5's code, which passes a spend of zero *(2026-12-22, pass 7: and the legs `background_close_wait`, `foreground_close_wait`, the claimant's roll-up append held until the run goroutine has taken a spend or parked waiting for the claimant's; guards at pass 6's code, held by PLBR50-wait)* | PLBR50 *(2026-12-22, pass 7: and PLBR50-wait, caught on each of at least 20 runs at `-count=1`)* |
| BR51 | `TestMinionCloseClaims_0089/foreground_opening` | at pass 5's code the close skips the opening foreground run and writes no end | PLBR51 |
| BR52 | `TestMinionEndGap_0089`, legs `start_queued`, `start_refused_queue_full` (the probe's; restated by its dated note if the probe finds otherwise); `TestMinionLifecycle_0076`, 200 runs on the Windows laptop | a probe: what pass 5's code does in the window, recorded *(2026-12-22, pass 6: both legs pass at pass 5's code, which matches C11's design; a guard held by its plant)* | PLBR45b on the two legs *(2026-12-22: run as `PLBR45b-gap`)* *(2026-12-24, BR85: retired; P5b's restated PLBR45b is caught on `TestMinionEndGap_0089`)* |
| BR53 | `TestMinionCloseClaims_0089/spawn_fails_in_close` (legs `background`, `foreground`), `…/spawn_held_past_deadline` | a probe: at pass 5's code the close waits its `closeWait` for the failed spawn, and for a background run writes a report and an end | PLBR53a, PLBR53b |
| BR54 *(2026-12-22, pass 7)* | `TestMinionCloseClaims_0089/start_window` (a background start held at hook `AfterCommit`; the root's close sweeps it; once let go, no ticket outstanding and the run's one report pending) | at pass 6's code the close claims the run in the window and finishes the zero ticket: one ticket stays outstanding, no report pends | PLBR54 |

**Gates.** g1, g2, g3, g4, g5, g6, g7, g10, g11, g13, g15, g16. **Docs rows.** `docs/architecture.md` (the tree, the lookup);
`acpserver` doc comments. **Reuse from the branch.** None. **Exit.** The criterion above; the `_0076` suite green. **Size.** M.

### P5. Closes, cancel, exit and reconcile rewritten

**Goal.** `Agent.Cancel` is the only source of the user's causes (MR1); `session/close` and `Agent.Close` use `Shutdown`, one deadline
per close and `exitWait` at exit (MR2), abandonment and seals, and `Agent.closingRoots`, through which `Agent.Close` reaches a root whose
close is under way or whose tree has not drained (L26); every wait of a run or a turn reads the waiting run's own stop signal as its
only interrupt, and every stop path closes it (MR14: T4, T5, T14; pass 3's "acts only on the first of `userCancel`, `Tree.Closing` and
`inputEnded`" is retired); `Serve` ends every tree with `CauseExit` at the connection's end and tells drains under way; a new prompt
ignores `Stopping` runs (MR4); the run goroutine's `Ending` writes only what is missing after a panic (MR6); a minion's own close runs
`closeLive`'s steps with its MCP servers kept; each root's MCP servers close once; reconcile is recursive and skips abandoned runs;
claims, `turnExpiry`, `endRuns`, `awaitRuns`, `closeLinkBy`, `closeChildren`, `endTurns`, `deferMCP`, `leftTurns` and the per-root holder
are deleted.

**Files** (checked by a search at `5cc4f77` for `endTurns`, `endRuns`, `claimRun`, `claim()`, `turnExpiry`, `watchTurn`, `endWatch`,
`awaitRuns`, `leftTurns`, `deferMCP`, `a.deferred`, `closeChildren`, `waitTurn`, `claimsOf`, `closeMCP`, `closeLiveKeep`, `closeWait`,
`ServeAgent` and `closeTimeout`; each file below names one of them; step 0's Files mode confirms):

* `acpserver/miniontask.go` (`Ending`'s join, writes, `written` and seal; the own close through `Agent.closeLiveKeep`),
  `acpserver/minion.go` (deletions), `acpserver/minionbg.go` (claims, expiry, `endRuns`, `awaitRuns` deleted; `settleTurn` waits on
  the tree; `backgroundOf` reads the tree and skips `Stopping` nodes, T13), `acpserver/minionroll.go` (`reconcileMinions` recursive and
  abandoned-aware; `waitTurn` deleted), `acpserver/minionconn.go` (L20), `acpserver/agent.go` (`Agent.Close` with `exitWait`,
  `closeSessionOn` with its steps (1) to (8), `Cancel` through `Agent.cancelTurn` calling `Tree.Stop`, `claimTurn` calling
  `Tree.BeginTurn` and recording the prompt's request id (`liveSession.turnReq`) and its context's cause, `Agent.observe`,
  `Agent.endConnection`, every wait of the turn and the foreground wait reading the waiting run's signal (T4, T5, T14),
  `liveSession.sealed`, `Agent.abandoned`, `Agent.closingRoots` keyed by `*liveSession` with its two marks (L26), `Agent.inputEnded`, the
  test hooks `beforeCancel`, `beforeClose`, `afterRemove`, `afterSeal` and `beforeClaim`; the fields `links`, `deferred`, `afterRunEnd`
  and `liveSession.leftTurns`, `expiry` deleted; record pass 4 retires pass 3's `liveSession.userCancel` and three-signal wait),
  `acpserver/serve.go` (`Serve`'s input wrapper, the connection's watcher and the observer, all calling into the `Agent`; its
  `acp.PromptOverlapConcurrent` kept), `acpserver/mcp.go` (the drain hook's close; the per-root MCP once-guard)
* named at record pass 5 (MR15), in files already listed: `acpserver/agent.go` (`claimTurn`'s two sections of `Agent.mu` with
  `Tree.BeginTurn` between them, `liveSession.turnBegun`, `liveSession.cancelEarly` set by `Agent.Cancel`, the release clearing
  `turnReq`; `Agent.observe` matching by `requestKey`; `Agent.SetAgentConnection` also storing `Agent.outerConn`; `newSessionOn`'s and
  `open`'s publish reading `inputEnded` and shutting the new root's tree; the hooks `afterClaim`, `beforePublish` and
  `beforeAgentClose`), `acpserver/serve.go` (`bound`, closed at the input wrapper's first `Read`; `served`, closed when `ServeAgent`
  returns; the watcher reading `Agent.outerConn`'s `Done`; `Serve` joining the watcher before `Agent.Close`; the hook `watcherWoke`),
  `acpserver/miniontask.go` (`Ending` and the top-level `defer`: children stopped and joined before the node's context is cancelled);
  `requestKey` lives in `acpserver/agent.go` beside `Agent.observe`
* added by MR2: `acpclient/conn.go` (`Start`, `closeTimeout`: read for the runner's `Grace`; its doc comment names `exitWait`; no
  behaviour change), `internal/cli/print.go` (`closeWait`: read; its doc comment states the server-side wait now ends at the input's
  end; no behaviour change)
* added 2026-12-21 by BR2, "Move spec.go to P5 (Recommended)": `subagent/spec.go` (`Runner`'s doc comment, which loses the link and
  R408 once P3 and this phase have deleted them; step 0's Files mode runs over `subagent/spec.go:Runner` against this list)
* tests: `acpserver/minionclose_0089_test.go`, `acpserver/minionreconcile_0089_test.go`, `acpserver/sealedlog_0089_test.go`,
  `acpserver/minionlifecycle_0089_test.go`, `acpserver/stoppaths_0089_test.go` (record pass 4, T14), ~~`internal/cli/exit_0089_test.go`~~ *(2026-12-24, **"Restate as an acpserver test (Recommended)"**: `acpserver/clientexit_0089_test.go`)*
  (new); `acpserver/minionbg_0076_test.go`,
  `acpserver/minionbg3_0076_test.go`, `acpserver/minionbg5_0076_test.go`, `acpserver/minionbg7_0076_test.go`, `acpserver/minionentries_0076_test.go`,
  `acpserver/minionreleased_0076_test.go`, `acpserver/minionshare_0076_test.go` (each names a deleted symbol: rewritten against the tree's hooks, assertions
  kept)
* added 2026-12-22 by P5 pass 2 (BR55 to BR60): `acpserver/miniontree_0089_test.go` (BR57's legs, each kept, restated or retired as
  that row says; BR59's `start_window_parent_call`; BR60's `spawn_held_past_deadline` legs `background_released` and
  `foreground_released`), `acpserver/minion_0076_test.go` (the helper `minionFixture.standIn` only, BR56), `subagent/doc.go` (its
  package comment, which still names `Levels`, deleted in P4), `session/jsonl/store.go` (`fileLog.closed`, set in `fileLog.Close` and
  read in `fileLog.Append`, BR60), `session/jsonl/fileclosed_0089_test.go` (new, `TestFileLogClosed_0089`, BR60); in files already
  listed: `acpserver/agent.go` (`liveSession.minions`, read by `Agent.sessionFor`, and the test hook `afterEndWritten`, BR55),
  `acpserver/minionreleased_0076_test.go` (R459's leg restated, BR55 item (2)), and a new leg `TestMinionRun_0089/own_close_keeps_readable`
  (BR55). ~~BR61's files are not added: that row is open~~ *(2026-12-22, P5 pass 3: BR61 is decided, BR61p's files below)*
* added 2026-12-22 by P5 pass 3 (BR61a to BR61p, BR62): `acpserver/minionsession.go` (production: `Agent.openMinion` drops `linkFor`
  and reads the root's `liveSession.minionConn` and `liveSession.minions`, BR61a), `acpserver/minionask_0076_test.go` (BR61b; BR61d's
  R21 legs), `acpserver/minionbg2_0076_test.go` and `acpserver/minionbg6_0076_test.go` (BR61c's call only), `acpserver/minionrun_0076_test.go`
  (BR61b, BR61c), `acpserver/miniontask_0089_test.go` (BR61b, BR61c; BR61d's BR30, BR31 and BR17 legs; BR61n, BR61o),
  `acpserver/turn_0089_test.go` (BR61b); `acpserver/minion_0076_test.go` widened from the helper alone to BR61b, BR61c and BR61d (R331,
  R332, R335 legs); in files already listed: `acpserver/agent.go` (`liveSession.minionConn`; every root's `runs` made at its open; the
  step (5) sweep of the root's minions; `CloseBy` called through an unexported interface at step (5) and at `Agent.Close`, BR62),
  `acpserver/minion.go` (`minionTask` as the `subagent.Runner`, BR61c), `acpserver/minionbg3_0076_test.go`,
  `acpserver/minionbg5_0076_test.go`, `acpserver/minionbg7_0076_test.go`, `acpserver/minionentries_0076_test.go`,
  `acpserver/minionreleased_0076_test.go` and `acpserver/minionshare_0076_test.go` (BR61b to BR61m, each leg as its row says),
  `session/jsonl/store.go` (`fileLog.CloseBy`, `ErrCloseDeferred`, the hook `fileLog.beforeWrite`, `fileLog.closed` set before the
  mutex, BR62), `session/jsonl/fileclosed_0089_test.go` (BR62's legs) and `acpserver/minionclose_0089_test.go` (BR62's wired leg)
* added 2026-12-23 by P5 pass 5 (record pass; the owner's ruling "Record pass lists them (Recommended)"), **read and unchanged**, as
  BR10 and BR13 listed them for P2 and P3; each was read at `cfabac2` and its use does not change in P5. Reached through
  `subagent.Runner` from `minionRunner.Start` (BR61c: the tool reads only the interface): `subagent/tool.go`. Reached through
  `subagent/spec.go` `Runner` (its doc comment only changes, BR2): `subagent/run_0076_test.go`. Reached through `Agent.Close`, each a
  caller whose call and assertion do not change (a test's cleanup, or a guard of L15's "returns nil"): `acpserver/autocompact_test.go`,
  `acpserver/cache_test.go`, `acpserver/catalog_test.go`, `acpserver/choice_test.go`, `acpserver/compact_test.go`,
  `acpserver/compaction_summary_test.go`, `acpserver/discover_test.go`, `acpserver/errordata_test.go`, `acpserver/fixtures_test.go`,
  `acpserver/history_test.go`, `acpserver/list_test.go`, `acpserver/mcp_test.go`, `acpserver/minionbg4_0076_test.go` (it also holds
  T9's and E4's guards, `TestMinionReportPersisted_0076`), `acpserver/notices_test.go`, `acpserver/outputlimit_test.go`,
  `acpserver/override_test.go`, `acpserver/peer_0076_test.go`, `acpserver/personality_switch_test.go`, `acpserver/personality_test.go`,
  `acpserver/plansession_0085_test.go`, `acpserver/resume_test.go`, `acpserver/retry_test.go`, `acpserver/routing_test.go`,
  `acpserver/sentlimit_test.go`, `acpserver/session_test.go`, `acpserver/settings_test.go`, `acpserver/switch_test.go`,
  `acpserver/sysprompt_test.go`, `acpserver/systemprompt_test.go`, `acpserver/templates_test.go`, `acpserver/title_test.go`,
  `acpserver/toolload_test.go`, `acpserver/tree_test.go`, `acpserver/trust_test.go`, `acpserver/waitingturn_0076_test.go`,
  `acpserver/warninglog_test.go`. Reached through `Agent.Cancel`: `acpserver/peer.go` (`endpoint.Cancel` forwards to `Agent.Cancel`
  with the same arguments; MR1 changes the method's body, not its signature). Reached through `Agent.openMinion`:
  `acpserver/minionperm_0076_test.go` (it uses none of the names P5 deletes; pass 3's scan). Reached through `Serve`, whose signature
  and `ServeOptions` do not change: `acpserver/serve_test.go` (its three tests are guards of P5c: a broken input's error returned, nil
  at the input's end, a request answered before the input's end, and the context's end answering the prompt cancelled, which T14's
  `serve_context_ends` keeps), `acpserver/agent_test.go`, `acpserver/commands_test.go`, `internal/cli/acp.go`, `internal/cli/agent.go`.
  Reached through `closeTimeout`: `acpclient/export_test.go`. Reached through `internal/cli/print.go` `closeWait`:
  `internal/cli/line.go` and `internal/cli/slash.go` (each bounds the client's `session/close` by the constant; MR2 changes only its
  doc comment). Reached through `fileLog.Append` and `fileLog.Close` (BR60, BR62), each a store caller with no append after a close
  of the same log (a read-only scan, `append_after_close.py`, two hits, both read: a different log variable in
  `session/jsonl/fileaccess_0092_test.go`, and a fresh `Store.Open` in `internal/fsaccess/usable_windows_test.go`):
  `acpserver/commands.go`, `internal/cli/completion_test.go`, `internal/cli/sessions_test.go`,
  `internal/fsaccess/usable_windows_test.go`, `session/jsonl/crash_test.go`, `session/jsonl/fileaccess_0092_test.go`,
  `session/jsonl/fixtures_test.go`, `session/jsonl/literal_0092_test.go`, `session/jsonl/store_test.go`, `session/session_test.go`.
  None of the 58 is found to change; a builder who finds one must change stops under "Stops" ("a file outside Files")
* added 2026-12-23 by P5a pass 4 (the owner's ruling "List them, read and unchanged (Recommended)"), **read and unchanged**, the
  same as the 58 above: nine files outside P5's Files that P5a reads but does not change (P5a pass 3's step 0, `br61p-files.log`).
  Seven test files that call `New`, whose calls are unchanged by `New` copying one more field: `acpserver/answers_test.go`,
  `acpserver/auth_test.go`, `acpserver/authsignin_test.go`, `acpserver/extensions_test.go`, `acpserver/modes_rules_test.go`,
  `acpserver/prompt_test.go`, `acpserver/rules_test.go`. Two readers of `liveSession.runs`, each reading the tree of a root that
  has a minion: `acpserver/extensions.go` (`refuseEnded`) and `acpserver/minionusage.go` (`runStopping`). None of the nine is found
  to change; the list is 58 + 9 = 67 files read and unchanged. A builder who finds one must change stops under "Stops" ("a file
  outside Files")
* added 2026-12-23 by P5 pass 5 (the owner's ruling "Generate it from v0.13.0 (Recommended)"): E5's golden directory
  `acpserver/testdata/minion/TestMinionEntries_0089/v0_13_0_file/` (P5d), and the files of the six tests no row placed:
  `acpserver/minionqueued_0089_test.go` (`TestMinionQueued_0089`), `acpserver/miniondepth2_0089_test.go` (`TestMinionDepth2_0089`),
  `acpserver/minionmcpstop_0089_test.go` (`TestMinionMCPStop_0089`), `acpserver/minionforeground_0089_test.go`
  (`TestMinionForeground_0089`), `acpserver/minioncanceltree_0089_test.go` (`TestMinionCancelEndsToolTree_0089`), all P5c, and
  `acpserver/minionentries_0089_test.go` (`TestMinionEntries_0089`, P5d)
* added 2026-12-23 by BR63 (the owner's ruling "Test-only package, like 0092 (Recommended)"), P5a's: `session/jsonl/internal/seam/seam.go`
  (new: `seam.BeforeWrite`, `seam.SetBeforeWrite`), `session/jsonl/jsonltest/jsonltest.go` and
  `session/jsonl/jsonltest/jsonltest_test.go` (new: `jsonltest.SetBeforeWrite`, `TestSetBeforeWriteRestores`,
  `TestSetBeforeWriteConcurrent`), `internal/archtest/check.go` (`checkRule15`, `jsonlTestPath`), `internal/archtest/check_test.go`
  (rule 15's cases) and `internal/archtest/doc.go` (the rule count and rule 15's line); in files already listed: `session/jsonl/store.go`
  (`fileLog.write` runs the seam's hook after `fileLog.beforeWrite`) and `acpserver/miniontask_0089_test.go` (BR62's wired leg through
  `jsonltest.SetBeforeWrite`)
* added 2026-12-23 by BR67 (the owner's ruling "Confirm (a); add the export now (Recommended)"), P5c's: `subagent/tree.go`
  (`Node.Signal`, beside `Node.Done`) and `subagent/tree_0089_test.go` (`TestTreeAPI_0089/node_signal`)

**Rows.** K6, MR1, MR2, MR4, MR6 (its P5 half), A13, B2, B5, B12, B13, B15, B16, B17, B18, B19, B20, B21, B23, B25, B26, B27, B28, B29,
B30 (its `Ending` half), T4, T5, T9, T10, T11, T12, T13, L1 to L6, L10 to L18, L20 to L24, L26, E1 to E5, E8, E9, E10, MR10 and RS5 (the seal), W1,
W2, W3, W5, DF3, DF4, DF7, DF9, DF10, G11, MR13 (its P5 half: T4, T5, L5, L22, L26), T14 (all legs but `cascade_depth2` and `halt`),
MR14 (its P5 half: T4, T5, T14, L26), MR15 (its P5 half: T14's seven legs, L26's `drain_off_reader`, B16's PLB16b), M8 (its P5 half).
*(2026-12-22, BR38, "Reachable until closed (Recommended)": before P5's build, the owner rules again three kept legs that serve a fork or
clone of a minion after its run ended, `clientLimitsAfterEnd` (R431) in `acpserver/minionbg5_0076_test.go`, R459 in
`acpserver/minionreleased_0076_test.go` and R465's clone leg in `acpserver/minionentries_0076_test.go`: P5's own close (L16, L23) closes
a minion at its end, after which BR38 makes its id unknown. P5's step 0 names them for that ruling before code.)*
*(2026-12-22, BR43, "C9 fix + full P4 review (Recommended)": P5's step 0 also re-reads the four legs whose depth-1 parent
`minionFixture.standIn` gives a stand-in node (R68, R384, R365's `left_during_parent_close`, R73's `abort`): a stand-in has no owner, so
P5's `Shutdown` and `Tree.Wait` would hold a root's close to its deadline and abandon it; P5 names the helper's answer to a stop for a
ruling before code.)*
*(2026-12-22, BR48, "Add both as recommended (Recommended)": P5's step 0 puts four more legs to the owner with BR38's three, each built
on a minion whose run has ended and which is not yet closed, the state P5's own close removes: BR38's
`TestMinionClientLimits_0089/ended_reachable`, BR41's `…/queue_after_end`, L9's `closed` leg's contrast, and R447's `afterRunEnd`
window (`usageOwnEndNotStopping`, whose hook this phase deletes).)*
*(2026-12-22, BR46, "Wire Tree.Stop now": one path of MR1's `Tree.Stop` wiring moved to P4, `Agent.Cancel` calling
`Tree.Stop(id, CauseUser)` for a queued or admitted run's id with no session, then the run's own cancel through its binding (L25's
`session_cancel` leg, PLBR46). P5 keeps the rest: `Agent.cancelTurn`, every wait reading the node's signal (B12, T4, T5, T14),
`TestMinionQueued_0089/cancelled_never_opens` (B2) and T14's `minion_cancel`; P5's step 0 re-reads P4's caller when it builds
`Agent.cancelTurn`.)*
From 2026-12-21: BR1 (its P5 half: PLL4 on L4's wired test), BR2 (its P5 half: `Runner`'s comment).
*(2026-12-22, P5 pass 2, the owner's rulings on pass 1's five cases, quoted: **"Readable until closed (Recommended)"** (Q1, BR55),
**"Test helper ends the node (Recommended)"** (Q2, BR56), **"Record pass first (Recommended)"** (Q3, BR57 and BR58), **"Same leg,
catchable plant (Recommended)"** (Q4, BR59) and **"Store refuses after close (Recommended)"** (Q5, BR60). The BR38 and BR48 notes
above are answered by BR55, the BR43 note by BR56, and the BR54 hand-off (P4, pass 7, "Commit now, leg in P5 (Recommended)") by BR59.
Rows BR55 to BR60 join this phase. BR61 and BR62 are open (the MADR's "Open rows"): the build does not start until the owner rules
them.)*
*(2026-12-22, P5 pass 2, a routing note from the coordinator: gobble 0092's P3 has a ready patch, not applied, that wires its K7c and
K7d into `acpserver/sysprompt.go` `Agent.skills` and `Agent.templates` (the config directory's skills source and prompt directory
marked as config, the templates loaded through 0092's new directory loader), at `<scratch>/gobble-0092-p3a/k7cd-sysprompt-wiring.patch`, made against `2851de8`. The coordinator
routes it; P5 must not conflict with it: P5 changes neither function, and a P5 change anywhere in `acpserver/sysprompt.go` is a
deviation that stops for the coordinator. Likewise `session/jsonl/store.go` holds 0092 P3's uncommitted change to `fileLog.create`,
`fileLog.write` and `Store.Open` (D1's errors); BR60's change touches `fileLog.Append`, `fileLog.Close` and the type only, and is built
on the tree with 0092 P3 committed, or P5 stops.)*
*(2026-12-22, P5 pass 3, the owner's rulings on pass 2's open rows, quoted: **"One more record pass (Recommended)"** (BR61) and
**"Bound it by the deadline (Recommended)"** (BR62); and on pass 2's two additions, **"Accept both; mark proposed until closed
(Recommended)"**. BR61 is decided in rows BR61a to BR61p and BR62 in its row; both join this phase, with the Files bullet above. BR62
adds one line to `fileLog.write`, the hook `fileLog.beforeWrite`, a function 0092 P3 changes: like BR60, it is built on the tree with
0092 P3 committed, or P5 stops. `TestMinionClose_0089`'s BR30 legs retire (BR61d), so that function leaves
`acpserver/miniontask_0089_test.go` and the name is free for this phase's `acpserver/minionclose_0089_test.go`. BR61d's PLBR17c moves
to `TestMinionRun_0089/closed_before_claim/root_closed`; if the build finds it uncatchable there, P5 stops for the owner before its
commit.)*

| Row | Test | Red at base because | Plant |
| :--- | :--- | :--- | :--- |
| K6, L3, DF7, RS5 | `TestMinionClose_0089/deaf_tool_abandoned` | at the base `endRuns` waits unbounded for a claimed run | PLL3a, PLL3b, PLL3c |
| A13 | `TestMinionSpawn_0089/sealed_parent_refused` | no seal at the base | PLA13 |
| B2 | `TestMinionQueued_0089/cancelled_never_opens` *(2026-12-22, BR46: the outcome for a `session/cancel` of a queued id is built in P4 and held there by L25's `session_cancel` leg; this test stays here)* | new name | PLB2 |
| B5 | `TestMinionRun_0089/cancel_while_opening` | new name | PLB5 |
| B12 | `TestMinionRun_0089/cancel_cancelled` | a guard on the status; new on the cause | PLB12 |
| B13 | `TestMinionRun_0089/close_interrupted` | a guard on the status; new on the owner writing it | PLB13 |
| B15 | `TestMinionQuestion_0076/late_always_after_cancel` | a guard | as 0076 PLI4 |
| B16, E8 | `TestMinionDepth2_0089/parent_ending_joins_children` (from record pass 5 asserting at `onStop` each child's `CauseParentEnded` before its context ends); `TestMinionClose_0089/depth2_before_depth1_rollup` | at the base order comes from `endRuns`' sort | PLB16; PLB16b (record pass 5: `Ending` cancels each child's context instead of `Tree.Stop`) |
| B17 | `TestMinionRun_0089/sealed_parent_refused` | no seal at the base | PLB17 |
| B18 | `TestMinionRun_0089/end_append_fails` | new name | PLB18 |
| B19 | `TestMinionRun_0089/report_append_fails` | new name | PLB19 |
| B20 | `TestMinionPool_0089/slot_held_until_end` | at the base the slot is released at a claim | PLB20 |
| B21, T12, L12 | `TestMinionRun_0089/turn_cancel_then_close_interrupted`, `…/turn_cancel_ending_then_close_cancelled` *(2026-12-24, BR112: and `…/turn_cancel_remove_then_ending_interrupted`)* | at the base the first claimant wins | PLB21 *(2026-12-24, BR112: and PLBR112a, PLBR112b)* |
| B23 | `TestMinionRun_0089/stalled_stream_cancelled` | new name | PLB23 |
| B25, L17 | `TestMinionCancelEndsToolTree_0089` on the three hosts | new name | PLB25 |
| B26 | `TestMinionClose_0089/deaf_tool_abandoned` | as L3 | as L3 |
| B27 | `TestMinionMCPStop_0089/shared_server_stopped` | new name | PLB27 |
| B28 | `TestMinionRun_0089/cancel_before_open` | new name | PLB28 |
| B29 | `TestMinionRun_0089/cancel_after_file` | new name | PLB29 |
| B30, MR6 | `TestMinionRun_0089/panic_per_step`, the legs after the roll-up, the end and the report | new legs | PLB30 |
| T4, MR1, MR13 | *(2026-12-22, BR46: MR1's `Agent.Cancel` → `Tree.Stop(id, CauseUser)` for a queued or admitted id moved to P4; the rest stays here)* `TestMinionLifecycle_0089/cancel_by_trigger` (legs `session_cancel`, `session_close`, `connection_dropped`, `agent_close`, each asserting every stop's cause at `onStop`; held legs `session_cancel_held` at hook `beforeCancel` and `session_close_held` at hook `beforeClose`), `…/cancel_bounded`, `…/cancel_while_held` | at the base expiry claims run the cancel, and a close's run can end `cancelled` (the review's case 1) | PLT4a (caught by the `session_close` leg's `onStop` assertion), PLT4b, PLT4c (caught by `session_cancel_held`) |
| T5, MR1, MR13 | `TestMinionForeground_0089/wait_by_trigger` (the same four legs with the `onStop` assertion, and the held legs `session_cancel_held` and, from record pass 4, `session_close_held` at hook `beforeClose`) | new name | PLT5 (caught by `session_close_held` at every scheduling, and by the `session_close` leg's `onStop` assertion when the wait runs before the run's node is removed), PLT5b (caught by `session_cancel_held` and `session_close_held`) |
| T14, MR14 | `TestStopPaths_0089` (in `acpserver/stoppaths_0089_test.go`), legs `session_cancel`, `minion_cancel`, `late_cancel` and `cancel_request_before_claim` (hook `beforeClaim`), `cancel_request`, `session_close`, `agent_close`, `input_end`, `serve_context_ends`, `connection_closed`; each asserts at `onStop` which signals closed with which cause, and that the waiting turn returned; from record pass 5 (MR15) the legs `refused_prompt_then_cancel`, `second_prompt_refused`, `cancel_between_claim_and_begin` (hook `afterClaim`), `cancel_request_after_turn`, `cancel_request_respelled_id`, `serve_joins_watcher` (hooks `watcherWoke`, `beforeAgentClose`) and `root_opened_after_input_end` (hook `beforePublish`), as the MADR's T14 states each | the stop signal does not exist at the base; at the base a `$/cancel_request` on a waiting turn reaches no `Agent` method; of the pass-5 legs, `second_prompt_refused` is a guard (at the base `Serve` passes `PromptOverlapConcurrent`), held by PLT14r | PLT14a to PLT14j, one per leg, each caught on its own leg; PLT14m, PLT14n, PLT14o, PLT14p, PLT14q, PLT14r, PLT14s (record pass 5), each on its own leg |
| T9 | `TestMinionReportPersisted_0076/delivered_next_prompt` | a guard | as 0076 PLI6a |
| T10 | `TestMinionClose_0089/report_after_close_reconciled` | new name | PLT10 |
| T11 | `TestMinionLifecycle_0089/late_end_after_cancel` | at the base the expiry claimant writes it | PLT11 |
| T13, MR4 | `TestMinionLifecycle_0089/new_prompt_ignores_stopping` | at the base the turn waits on every run of its inbox (the review's case 3) | PLT13 |
| L1 | `TestMinionClose_0089/idle` | a guard | PLL1 |
| L2 | `TestMinionClose_0089/within_deadline` *(2026-12-24, BR82: with the check at the hook `afterSeal`)* | a guard on the entries; new on the writer | PLL2 *(2026-12-24, BR82: run `-count=20`)* |
| L4, DF10, BR1 | `TestMinionClose_0089/spawn_races_close` (`-race -count=50`) | R469 and R472's windows at the base | PLL4 *(2026-12-21, BR1, "Stand-in now, PLL4 in P5 (Recommended)": moved here from P1's core leg, which could not catch it and holds the stand-in PLL4x; caught here, where `Shutdown` has hooks)* |
| L5, W2, DF9, MR13 | `TestMinionClose_0089/two_closers` (legs at `beforeClose`, `afterRemove`, during the wait and after it) | new legs | PLL5, PLL5b |
| L6 | `TestAgentClose_0089/many_roots_one_deadline` | new name | PLL6 |
| L10 | `TestMinionReconcile_0089/after_crash` | a guard on the outcome; new on the recursion | PLL10 |
| L11 | `TestMinionClose_0089/close_during_spawn` | Q222's and R472's windows at the base | PLL11 |
| L13 | `TestMinionClose_0089/mcp_after_drain`; `TestAgentClose_0089/mcp_of_undrained_tree` | at the base `deferMCP` waits on left turns | PLL13 |
| L14 | `TestMinionReconcile_0089/abandoned_still_running` | new name | PLL14 |
| L15, W5 | `TestAgentClose_0089/abandoned_returns_nil` | at the base `Agent.Close` can return the ladder's error | PLL15 |
| L16 | `TestMinionRun_0089/own_log_sealed`; `TestMinionForwardsFS_0076` | a guard on the terminals; new on the seal | PLL16 |
| L18 | `TestMinionClose_0089/root_turn_and_runs_one_deadline` | a guard | PLL18 |
| L20 | `TestMinionClose_0089/abandoned_run_sends_dropped` | new name | PLL20 |
| L21, MR2, W5 | ~~`TestCLIExit_0089/deaf_minion_closes_clean`, `…/print_mode_close` (in `internal/cli/exit_0089_test.go`)~~ *(2026-12-24, **"Restate as an acpserver test (Recommended)"**: `TestClientExit_0089/deaf_minion_closes_clean`, `…/print_mode_close` in `acpserver/clientexit_0089_test.go`)* | at the base `Conn.Close` returns an error wrapping `agentproc.ErrKilled` or `ErrAbandoned` with a deaf minion (the review's case 2; PR5 records it) | PLL21 |
| L22, MR2, MR13 | `TestMinionClose_0089/close_wait_skipped_at_input_end` (a deaf run and one released inside `exitWait`; `Agent.Close` finishes the close); `TestMinionLifecycle_0089/cancel_wait_skipped_at_input_end` | new name | PLL22, PLL22b |
| L26, MR13, MR14 | `TestAgentClose_0089/closing_roots` (legs `during_close` at hook `afterRemove`, `after_close`, `given_over`; from record pass 4 `undrained_stays`, `drained_later`, and `reload_then_close` at hooks `afterSeal` and `afterRemove`; from record pass 5 `drain_off_reader` at hooks `afterRemove` and `onDrain`) | `Agent.closingRoots` does not exist | PLL26a, PLL26b, PLL26c, PLL26d, PLL26e |
| MR15 | as T14's seven pass-5 legs, L26's `drain_off_reader` and B16's `onStop` assertion | as those rows | as PLT14m to PLT14s, PLL26e, PLB16b |
| L23 | `TestMinionRun_0089/own_close_ends_discovery_and_title` | at the base a minion's session is closed by the link's `session/close` | PLL23 |
| L24 | `TestAgentClose_0089/mcp_closed_once` | new name | PLL24 |
| E1 | `TestMinionRollUp_0076/interrupted_reconciled` | a guard | as 0076 PLI6b |
| E2 | `TestMinionReconcile_0089/no_file` | a guard on the outcome | PLE2 |
| E3 | `TestMinionReconcile_0089/recursive` | at the base the depth-2 spawn is not reconciled first | PLE3 |
| E4 | `TestMinionReportPersisted_0076/delivered_once` | a guard | as 0076 |
| E5 | `TestMinionEntries_0089/v0_13_0_file` | a guard (a golden file written by `v0.13.0`) | PLE5 |
| E9 | `TestSealedLog_0089/append_after_close_refused` | PR1: at the base the append reopens and writes | PLE9 |
| E10 | `TestMinionRollUp_0076/unknown` | a guard | as 0076 |
| W1, DF4 | `TestMinionClose_0089/open_after_deadline` *(2026-12-23: held at `Agent.afterOpen`)* | the review's case 1 | PLW1 (re-aimed) |
| W3 | the hook table's wired legs in `TestMinionClose_0089` | new legs | each leg's own |
| DF3 | `TestMinionClose_0089/queued_at_close_interrupted` | D3 on the branch; at the base a queued run's open after close | PLDF3 |
| G11 | `TestMinionClose_0089/question_pending_at_close` | new name | PLG11 |
| M8 | the `_0076` suite, before and after | a guard | their 0076 plants where re-run |
| BR55 *(2026-12-22, P5 pass 2)* | `TestMinionRun_0089/own_close_keeps_readable` (new); the seven legs as BR55 lists them: `clientLimitsAfterEnd`, R459's `TestMinionReleased_0076/turn_ends_after_claim` (restated: the run's own end, `cancelled`, no "dropped" warning, clone served), R465's clone leg, `TestMinionClientLimits_0089/ended_reachable`, `…/queue_after_end`, `…/unknown_id/closed` (~~while BR61 is open~~ *2026-12-22, P5 pass 3: closed by its root's `session/close`, BR61d*), R447's `usageOwnEndNotStopping` at hook `afterEndWritten` | new name; at the base an ended minion's session lives in the holder P5 deletes | PLBR55a, PLBR55b; PLBR38 |
| BR56 | `TestMinionStandIn_0089/close_sweeps_no_stand_in`; the four stand-in legs (R68, R384, R365's, R73's), unchanged *(2026-12-22, P5 pass 3: three; R365's retires, BR61d)* | a guard: P4's close never waited for a stand-in; red at P5's close without the helper's goroutine | PLBR43b (restated: the helper's goroutine removed) |
| BR57 | `TestMinionSpend_0089`: `own_end` kept; `background_close`, `foreground_close` restated (BR58); `background_expiry`, `background_close_wait`, `foreground_close_wait` retired. `TestMinionCloseClaims_0089`: `foreground_opening` restated onto W1; `spawn_fails_in_close`, `spawn_held_past_deadline` kept, the stop observed at `OnStop`; `start_window` kept. `TestMinionEndGap_0089`, `TestMinionUsageLine_0089/end_written_shows_status` kept at `afterEndWritten` | guards on the kept legs; the restated close legs as BR58 | PLBR58; PLW1; PLBR53a; PLL3a, PLBR60; PLBR57; PLBR45a, PLBR45b (restated). Retired with the claimant: PLBR50, PLBR50-wait, PLBR51, PLBR53b, PLBR54 |
| BR58 | `TestMinionSpend_0089/background_close`, `…/foreground_close` (restated) | at the base the claimant writes the roll-up and keeps the spend | PLBR58 |
| BR59 | `TestMinionCloseClaims_0089/start_window_parent_call` *(2026-12-23: its R91 check as BR69 states it)* | new name; at the base the claimant may complete the call | PLBR59 |
| BR60 | `TestMinionCloseClaims_0089/spawn_held_past_deadline`, legs `background_released`, `foreground_released`; `TestFileLogClosed_0089` (`session/jsonl/fileclosed_0089_test.go`), legs `written`, `unwritten` | PR1: at the base an append after `fileLog.Close` reopens the file, or makes it with a lock no one releases | PLBR60 |
| BR61a *(2026-12-22, P5 pass 3)* | BR55's `own_close_keeps_readable`; BR15's `TestMinionConn_0089/negotiated`; bg6's `root_closed`; the holder's readers as BR61b | a placement: at the base the members live on `minionLink` | PLBR55a, PLBR55b; PLBR15 |
| BR61b | the ten files' legs that read `f.link()`, assertions unchanged; `TestMinionLinkClosed_0076/link_after_root_closed` restated (refused by the fence with A7's text, nothing written) | guards; the restated leg new on the fence | M8; PLA7 on `link_after_root_closed` |
| BR61c | the 33 `Start` calls on `minionTask`, assertions unchanged | a placement: `minionTask` is not a `subagent.Runner` at the base | none: a placement |
| BR61d | L9's `unknown_id/closed` (closed by the root's `session/close`); BR31's `unknown_parent` (root closed first); R332's `TestMinionListHidden_0076/closed` (a run's own end); R21's `fsTerminalForeignID` (root's close) and `fsTerminalReleased` (first part retired); R354's `minion_close` (call dropped); BR17's `closed_before_claim/root_closed` (waits on `Done`). Retired: BR30's `claim_in_close`, `claimed_first_cancelled`; R335's `children_closed`, `child_opening_as_parent_closes`; R365's four `abandoned_turn` legs; BR17's `minion_closed` | guards; the restated legs new on P5's closes | PLBR55b (as PLL9), PLBR31p, PLA8, PLBR17c (moved; a stop if uncatchable). Retired: PLBR30a, PLBR30b |
| BR61e | `lifecycleExpiryFreesSlot`, restated onto `session/cancel` | at the base the expiry's claim ends the run | PLB20 |
| BR61f, BR61h, BR61j, BR61l | retired: `lifecycleClaimantHeld`, `lifecycleExpiryEndsEveryStuckRun`, `usageStoppingWhileTracked`, `lifecycleCloseVsGoroutine` (X5) | — | — |
| BR61g | `compactionStopping`, restated onto `session/cancel` (`stopping`, then `cancelled`) | at the base the claimant's mark shows `stopping` | PLE6, PLBR45a |
| BR61i | `backgroundNoTurnNoCall`, its last `expireRun` step removed | a guard | M8 |
| BR61k | `releasedNoCallAfterClaim`, restated onto `session/cancel` | at the base the expiry's claim cancels the turn | M8 |
| BR61m | `rollUpNeverClaimed`, its three `waitTurn` checks removed | a guard | M8 |
| BR61n | `TestMinionRun_0089/panic_per_step/claimed_before_panic`, restated onto abandonment and the seal | at the base the close's claim writes the end | PLL3b |
| BR61o | `TestMinionRun_0089/end_write_panics/foreground_reentered` at `afterEndWritten` | a guard: the hook moves | PLBR29e |
| BR61p | step 0's Files mode over the deletion row's names, `Agent.closeMinion`, `Agent.afterMinionTaken`, `Agent.afterForegroundEnd` and `minionFixture.link`, exit 0 against this Files list | a placement | none: a placement |
| BR62 | `TestFileLogClosed_0089/held_past_deadline`, `…/free_closes_at_once`; `TestMinionClose_0089/log_write_stuck_at_deadline`; each `-race -count=50` | at the base `fileLog.Close` waits for the stuck write without bound | PLBR62a, PLBR62b, PLBR62c |
| BR63 *(2026-12-23, P5a pass 2)* | `TestImportRules`' rule 15 cases; `TestSetBeforeWriteRestores`, `TestSetBeforeWriteConcurrent` (`-race -count=50`); BR62's wired leg through `jsonltest.SetBeforeWrite` | new names: no rule 15, no seam and no `jsonltest` at the base | PLBR63a, PLBR63b |
| BR64 *(2026-12-23, P5b's record pass)* | in `TestMinionLifecycle_0076` (`acpserver/minionbg3_0076_test.go`): restated `close_cancels_and_waits` (`interrupted`), `close_drops_queued` and `reconcile_skips_tracked` (`closeWait` 5 s, the queued run's own `interrupted` end awaited, the deaf `s2` abandoned and not awaited), `reload_after_close_no_second_rollup` (no end of `s2` in the closed root's file, then R406's one roll-up and one end after the reload's prompt); retired `close_wait_expired_entries` (both legs), `agent_close_writes_entries`, `close_deepest_first` | at the base the close's claim writes the ends and a close-cancelled run ends `cancelled` | PLBR64a (`close_cancels_and_waits`), PLBR64b (`close_drops_queued`, `reconcile_skips_tracked`), PLL3b (`reload_after_close_no_second_rollup`) |
| BR65 *(2026-12-23, P5b's record pass)* | g10 (`check_claims.py --symbols --built P0,P1,P2,P3,P4,P5a --deleted-at 5cc4f77`, both records) at P5b's step 0; each later sub-phase's step 0 lists the sub-phases committed before it | at `9086ba6` with the names table's `P5`: exit 1, seven `FAIL` lines | none: a placement (the red run is g10's failing input) |
| BR66 | L5's `TestMinionClose_0089/two_closers` (its `afterRemove` leg) and L13's `TestAgentClose_0089/mcp_of_undrained_tree`, in P5b; L26's `TestAgentClose_0089/closing_roots` legs in P5c | `Agent.closingRoots` does not exist | PLL5b, PLL13 (P5b); PLL26a to PLL26e (P5c) |
| BR67 | `TestTreeAPI_0089/node_signal` (in `subagent/tree_0089_test.go`), P5c | new name: a compile red | PLBR67 |
| BR68 *(2026-12-23, P5b record pass 2)* | `TestMinionRollUp_0076/second_run_delta`, `TestMinionPlanConsent_0076/compaction_gated`, `TestMinionCompacts_0076`, `TestMinionConn_0089/extension_dropped` (`s2` opened directly, two direct turns); `TestMinionAbortRetry_0076/abort` (its depth-1 parent opened directly and stood in); `TestMinionBackground_0076/start_fails/opened_append_fails` (sealed and closed, still in its root's set, readable) | guards, restated off an ended run's sealed session | PLBR68a; M8 (legs 2, 3, 5); BR24's own (leg 4); PLBR68b |
| BR69 *(2026-12-23, P5b record pass 3)* | `TestMinionCloseClaims_0089/start_window_parent_call`, its R91 check restated: after `nodeEnded`, `b.a.outOf(b.root)` not nil, `isSealed()` true, `isHeld("c1")` false; the model-call, file-report and inbox checks unchanged; the `ListSessions` round trip, `statusesOf` and final-update text checks removed | at pass 3's tree: red 8 runs in 10 on the client's statuses, the restated check not yet built | PLBR59 (restated: `Agent.deliverReport` completes the call only when `id != ""`) |
| BR70 *(2026-12-24, P5b record pass 4)* | `TestMinionRollUp_0076/past_closewait_close_one_end`, restated: the 20 s spin removed; at the close's answer the run's terminals swept and its node still live; then one end, `cancelled` | at pass 4's tree: 2 runs in 30 failed on this macOS machine and 4 in 30 on the Linux machine, every pass 20.0 s | PLBR70 |
| BR71 *(2026-12-24, P5b record pass 4)* | `TestMinionLifecycle_0076/late_update_dropped`, unchanged | pass 4: one failure under `make race` on the Linux machine; probe P-B2 (50 ms after `Tree.End`): 5 runs in 5 | PLBR71 |
| BR72 *(2026-12-24, P5b record pass 4)* | the legs BR72 names, each waiting for its run's tail (`nodeEnded`; the terminal release when terminals are left); `TestAgentClose_0089` and `TestMinionClose_0089` under `-race -count=50` with `GOMAXPROCS=2` on the Linux machine | pass 4: a data race on `closeWait` in `TestAgentClose_0089` on the Linux machine | PLBR72 |
| BR73 *(2026-12-24, P5b record pass 4)* | `TestMinionClose_0089/spawn_races_close`, a second racer started after the close answered and refused with A7's text *(2026-12-24, BR81: started past the fence and before the close answers)* | a guard: at the base `Tree.Admit` already checks `closing` | PLL4 (re-aimed) |
| BR74 *(2026-12-24, P5b record pass 4)* | `TestMinionRun_0089/own_close_keeps_readable` and `TestMinionClientLimits_0089/unknown_id/closed`, each checking the root's `liveSession.minions` and `liveSession.minionConn` nil after its close | a guard: at pass 4's tree the close clears both | PLBR55b, PLL9 |
| BR75 *(2026-12-24, P5b record pass 4)* | L11's `TestMinionClose_0089/close_during_spawn` and A9's `TestMinionSpawn_0089/spawn_append_fails`, unchanged | — | none: PLBR53a retired (PLL11, PLA9 hold the node) |
| BR76 *(2026-12-24, P5b record pass 4)* | `TestMinionClose_0089/close_during_spawn/first_minion_after_remove` (new) | at pass 4's tree the start is refused "minion: root s1 closed" | PLBR76 |
| BR77 *(2026-12-24, P5b record pass 4)* | `TestMinionClose_0089/abandoned_while_opening` (new) | the hook `Agent.beforeBind` does not exist: a compile red; with it, the session bound unsealed | PLBR77 |
| BR81 *(2026-12-24, P5b record pass 5)* | `TestMinionClose_0089/spawn_races_close`, its late racer restated: started past the fence and before the close answers, refused with A7's text, no node, nothing written; `-race -count=50` | a guard: `Tree.Admit` checks `closing` at pass 5's tree; red on PLL4 (pass 5's probe, 10 of 10) | PLL4 (its mutation unchanged) |
| BR82 *(2026-12-24, P5b record pass 5)* | `TestMinionClose_0089/within_deadline`, with the check at the hook `afterSeal`; `-race -count=50` | a guard: the close waits before its step (5) at pass 5's tree; red on PLL2 (pass 5's probe, 19 of 20) | PLL2 (its mutation unchanged, `-count=20`) |
| BR83 *(2026-12-24, P5b record pass 5)* | `TestMinionLifecycle_0076/real_end_after_expiry_dropped`, unchanged | a guard | PLB30c (re-aimed, its mutation unchanged) |
| BR84 *(2026-12-24, P5b record pass 5)* | `TestMinionClose_0089/close_during_spawn/first_minion_after_remove`, unchanged | a guard | PLBR23 (re-aimed, its mutation unchanged) |
| BR85 *(2026-12-24, P5b record pass 5)* | BR45's and BR52's legs, unchanged | — | none: P4's PLBR45b and PLBR45b-gap retired; P5b's restated PLBR45b holds the window |
| BR86 *(2026-12-24, P5b pass 7)* | `TestMinionClose_0089/closed_marked_at_remove` and `TestAgentClose_0089/closed_marked_before_shutdown` (new), each `-race -count=50` with `GOMAXPROCS=2`; `spawn_races_close` `-race -count=1000` on the Linux machine | at pass 6's tree, with the hook `beforeShutdown` added as an inert seam: each run ends `failed`, "minion: unknown parent session s1" | PLBR86 |
| BR78 *(2026-12-24, P5b record pass 4; P5c)* | `TestMinionRollUp_0076/past_closewait_stopping` and `…/past_closewait_close_one_end`, restated onto T4, T5 and T13's `Stopping` node | at P5c's base the legs call `waitTurn` and `claimsOf`, which P5c deletes | PLBR78; PLBR70 re-run |
| BR79 *(2026-12-24, P5b record pass 4; P5c)* | L21's `TestCLIExit_0089` legs and L22's two legs, each waiting for its run's tail | new legs in P5c | PLBR79 |
| BR80 *(2026-12-24, P5b record pass 4; P5c)* | `TestMinionLifecycle_0076/late_update_dropped`, re-run at P5c's exit | a guard of BR71's order | PLBR71, re-run |

*(2026-12-22, P5 pass 2: each new or restated plant, named in the MADR's row. PLBR55a: the own close takes the session out of
`liveSession.minions`. PLBR55b: the root's close leaves its minions in the set. PLBR57: the run's own end skips `Inbox.Finished` when the
seal refuses its report's append. PLBR58: `noteSpend` taken only once the roll-up's append has landed. PLBR59: the run's own end
completes the held call only when its report's append has landed *(2026-12-23, BR69: caught as `c1` still held on the turn's
updates)*. PLBR60: the closed check removed from `fileLog.Append`. PLBR43b:
the stand-in helper's goroutine removed. PLBR45b: `Tree.End` before `afterEndWritten`. Each is caught on its own leg before P5's
commit, as every plant of this phase.)*
*(2026-12-22, P5 pass 3: BR62's plants, named in the MADR's row. PLBR62a: `CloseBy` waits for `fileLog.mu` without bound. PLBR62b:
the deferred close's goroutine dropped. PLBR62c: `fileLog.Append` reads `fileLog.closed` only under `fileLog.mu`. PLBR17c moves to
`closed_before_claim/root_closed` (BR61d). Retired with `Agent.closeMinion`: PLBR30a, PLBR30b.)*
*(2026-12-23, P5b record pass 2, **"Re-aim all three (Recommended)"** and **"Row BR68: restate them (Recommended)"**: PLW1, re-aimed: `TestMinionClose_0089/open_after_deadline` holds a background run at the test hook `Agent.afterOpen`, run on its goroutine once `Agent.openMinion` has returned its session and before `Agent.writeOpened`, past the close's deadline, so the run is abandoned with its session open and the root sealed at step (5); the mutation: `Agent.writeOpened` appends through `parent.log.Append` directly, past `liveSession.appendEntry`'s seal check; the leg fails on a `gobble.minion_opened` entry of the run in the root's file once the hook is let go. `foreground_opening` writes no opened entry (only a background run does) and is held by PLL3b. PLL23, re-aimed at an MCP that is not shared: a minion's own `liveMCP` is `shared`, so `Agent.closeMCP` skips it with keep or without; the mutation: `Agent.ownClose` also calls `Agent.closeMCP` on its root's `liveMCP` (`ms.minion.root.mcp`, not shared); `TestMinionRun_0089/own_close_ends_discovery_and_title` fails on the root's MCP server, closed by the minion's end. PLBR17c, re-aimed at the context check itself: `Agent.claimMinionTurn` loses its `case ctx.Err() != nil` refusal; `closed_before_claim/root_closed` releases its hold at the tree hook `OnStop` (through `Options.treeHooks`, `closeWait` an hour), so the claim meets the close's cancel while the minion is still in its root's set (the close waits for the run before its step (5)) and the context check alone refuses it; the leg fails on entries appended to the minion's log and a claimed turn. The liveness check keeps no P5b plant: every path that takes a minion out of its root's set stops its run first. PLBR68a and PLBR68b: BR68's row.)*
*(2026-12-24, P5b record pass 4, **"All three as recommended (Recommended)"**, **"All as recommended (Recommended)"** and **"Record C1 now; run pass 5 (Recommended)"**: each new, re-aimed or retired plant, its exact mutation and expected failure in the MADR's row. PLBR70: `closeRoot` skips an abandoned minion before its terminal release (BR70's leg fails at the close's answer). PLBR71: the binding deleted after `Tree.End`, with a 50 ms delay between (R409's leg fails). PLBR72: `agentCloseAbandonedNil`'s tail wait removed, with a 50 ms delay before the own close (a data race under `-race`). PLL4, re-aimed: `Tree.Admit` skips the `closing` check (the late racer admitted). PLBR55b and PLL9: unchanged, caught by BR74's check. PLBR53a: retired (BR75). PLBR76: `connFor` refuses "minion: root %s closed". PLBR77: the binding ignores the abandoned mark. P5c's PLBR78: the cancelled foreground wait unbounded; PLBR79: L21's leg without its tail wait, under `-race`.)*
*(2026-12-24, P5b record pass 5, **"Fix both + check the 4; pass 6 (Recommended)"**: each restated, re-aimed or retired plant, its exact mutation and expected failure in the MADR's row. PLL4, its late racer restated (BR81): "[L4,A7,BR81] a start past the fence, before the close answered, was admitted, want A7's refusal". PLL2, with L2's new check (BR82), run `-count=20`: "[L2,BR82] the root was sealed and its log closed while its run's node s2 was still live". The earlier phases' plants on P5b's changed files: PLB30c re-aimed onto R419's `real_end_after_expiry_dropped` (BR83); PLBR23 re-aimed onto BR76's `first_minion_after_remove` (BR84); P4's PLBR45b and PLBR45b-gap retired (BR85).)*
*(2026-12-24, P5b pass 7, **"Mark closed in step (1) (Recommended)"**: PLBR86, its mutation and expected failure in the MADR's row: the two `minionConn.markClosed` calls, in `Agent.closeSessionID`'s step (1) and in `Agent.Close`'s section, removed; BR86's two legs fail on "[L4,DF3,BR86] … the last \"failed\"".)*

**Gates.** g1, g2, g3, g4, g5, g6, g7, g10, g11, g13, g15, g16. **Docs rows.** `docs/architecture.md` (closes, cancel, exit,
persistence); `acpserver` doc comments; the doc comments of `acpclient/conn.go` `closeTimeout` and `internal/cli/print.go` `closeWait`.
**Reuse from the branch.** None. **Exit.** The criterion above; Q222, D2 to D4, D7, D9 and D10 shown gone by their named tests; the
review's cases 1 to 3 and 5 shown gone by T4, T5, L21, L22, T13 and B30. **Size.** L.

#### The split into P5a to P5d (2026-12-23)

*(2026-12-23, P5 pass 5, a record pass on the owner's ruling, quoted: **"Split into four sub-phases (Recommended)"**. P5's table, Files
and plants above stay the source; each of its 78 rows and each plant name it holds (103 as P5 pass 4's `size.log` counted them; 111
with `PLT14a to PLT14j` read as its ten names) belongs to exactly one sub-phase below, checked by `p5_split_check.py` (the execution
record, P5 pass 5). Each sub-phase is a phase under "Rules for every phase": its own fresh builder, step 0, red first, plants, the two-pass
limit, its exit criterion and its own commit. They are built in the order P5a, P5b, P5c, P5d; each needs the one before committed.)*

* **Step 0 in a sub-phase.** The Files mode runs over the symbols that sub-phase changes, `--phase P5`: P5's Files block above, with its
  read-and-unchanged bullet, is the union the scan is checked against. A sub-phase writes only the files its own **Files** names; a
  write to any other file, P5's included, is "a file outside Files", a stop.
* **Where the ruling's families were read.** The ruling names families; three rows do not sit where its words alone would put them,
  and each is placed by what its test needs at the sub-phase's commit, for the owner to confirm before P5b is briefed. (1) BR61e,
  BR61g, BR61i, BR61k and BR61m go to P5c, not P5b ("BR61d–o"): each restates a `_0076` leg onto the cancel path, or removes a call to
  `expireRun`, `waitTurn` or `claimsOf`, which P5c deletes with the expiry (T4), and BR61e's restated leg needs T13 and B20, both P5c;
  built in P5b, each would fail or not compile there. (2) L10 and L14 go to P5d, not P5b ("L*"): their tests are
  `TestMinionReconcile_0089` legs, and reconcile is P5d's. (3) The table row "BR61f, BR61h, BR61j, BR61l" is one row; it goes to P5b,
  since P5b's close removes `lifecycleCloseVsGoroutine`'s premise (the close's claim); its other three legs, on the expiry P5c deletes,
  retire with it one sub-phase early.

*(2026-12-23, before P5a pass 1: the owner confirmed the split and the three placements above, quoted: **"Confirm, commit, build P5a
(Recommended)"**. BR61e, BR61g, BR61i, BR61k and BR61m are P5c's; L10 and L14 are P5d's; the row "BR61f, BR61h, BR61j, BR61l" stays
P5b's. The split was committed at `05a89e4`; P5a is built next, as pass 1.)*

#### P5a. The store and the holder's placement

**Goal.** `session/jsonl`'s log refuses an append after its close (`fileLog.closed`, BR60), and a close with a deadline waits for a
stuck write only until it (`fileLog.CloseBy`, `ErrCloseDeferred`, `fileLog.beforeWrite`, BR62); the append after the seal is refused
(E9); the holder's members move onto the root (`liveSession.minions`, `liveSession.minionConn`, `liveSession.runs` made at the root's
open, BR61a); `minionLink`, `Agent.linkFor`, `Agent.links` and `minionFixture.link` are deleted and their readers restated (BR61b);
`minionTask` becomes the `subagent.Runner` and `minionRunner` is deleted (BR61c). Behaviour of the closes and the cancel is P4's: the
closes that P5b replaces read the root's members where they read the link.

**Rows** ~~(7)~~ (8, from 2026-12-23, BR63): `E9`; `BR60`; `BR62`; `BR61a`; `BR61b`; `BR61c`; `BR61p`; `BR63`.

BR61a's leg `own_close_keeps_readable` is BR55's and is built in P5b; P5a holds BR61a by `negotiated`, `root_closed` and BR61b's legs.
BR62's wired leg `log_write_stuck_at_deadline` is a leg of the existing `TestMinionClose_0089` in `acpserver/miniontask_0089_test.go`,
the root's log closed by `CloseBy` with `closeWait` where P4's close closes it; P5b moves the function to `acpserver/minionclose_0089_test.go`.
*(2026-12-23, BR63, "Test-only package, like 0092 (Recommended)": the wired leg holds the root's write through
`jsonltest.SetBeforeWrite`, its hook matching the root's file by its path, restored at the leg's cleanup; it reaches no unexported name of
`session/jsonl`. `session/jsonl`'s own legs keep `fileLog.beforeWrite`.)*
*(2026-12-23, BR61a's dated amendment, the owner's ruling on P5a pass 2's stop, quoted: **"Hooks before open + allow pass 3
(Recommended)"**: each root's tree is made at its open with `Agent.treeHooks`, which `New` copies from the unexported
`Options.treeHooks`. The four legs `TestMinionSpawn_0089/commit_before_go/drop_at_before_commit`, `…/drop_after_commit_noop`,
`TestMinionClientLimits_0089/queued_id` and `TestMinionCloseClaims_0089/start_window` pass their hooks in `Options.treeHooks` before
their fixture opens the root, assertions unchanged. Their files, `acpserver/miniontask_0089_test.go` and
`acpserver/miniontree_0089_test.go`, are already in this sub-phase's Files, as are their fixtures' (`minionRoot` in
`acpserver/minionrun_0076_test.go`, `newBG` in `acpserver/minionbg_0076_test.go`) and `acpserver/agent.go` (`Options`, `New`); no
file joins the list. One plant joins, the tenth: `PLBR61a-hooks`, the hooks set after the root opens (the four legs' old setup),
which the four legs must fail.)*

**Plants** ~~(7)~~ (9, from 2026-12-23, BR63): `PLE9`, `PLBR60`, `PLBR62a`, `PLBR62b`, `PLBR62c`, `PLBR15`, `PLA7`, `PLBR63a`
(archtest: `checkRule15` returns no violation), `PLBR63b` (the seam left settable from production code: a production file of
`acpserver` imports `jsonltest`); *(2026-12-23, BR61a's amendment)* (10) `PLBR61a-hooks` (on a scratch clone, each of the four
legs writes its hooks to `Agent.treeHooks` after its fixture opened the root, its P4 setup, in place of `Options.treeHooks`: the tree
made at open never runs them, and each of the four legs must fail).

**Files**: `session/jsonl/store.go`, `session/jsonl/fileclosed_0089_test.go`, `acpserver/sealedlog_0089_test.go`,
`acpserver/agent.go`, `acpserver/minion.go`, `acpserver/minionbg.go`, `acpserver/minionconn.go`, `acpserver/minionsession.go`,
`acpserver/miniontask.go`, `acpserver/minion_0076_test.go`, `acpserver/minionask_0076_test.go`, `acpserver/minionbg_0076_test.go`,
`acpserver/minionbg2_0076_test.go`, `acpserver/minionbg3_0076_test.go`, `acpserver/minionbg5_0076_test.go`,
`acpserver/minionbg6_0076_test.go`, `acpserver/minionbg7_0076_test.go`, `acpserver/minionentries_0076_test.go`,
`acpserver/minionrun_0076_test.go`, `acpserver/minionshare_0076_test.go`, `acpserver/miniontask_0089_test.go`,
`acpserver/miniontree_0089_test.go`, `acpserver/turn_0089_test.go`; *(2026-12-23, BR63)* `session/jsonl/internal/seam/seam.go`,
`session/jsonl/jsonltest/jsonltest.go`, `session/jsonl/jsonltest/jsonltest_test.go`, `internal/archtest/check.go`,
`internal/archtest/check_test.go`, `internal/archtest/doc.go`.

**Exit.** The phase criterion; BR61p's Files mode exit 0 (P5 pass 5 re-ran it against this list, its entry says where); the `_0076` suite green with every assertion
unchanged but `link_after_root_closed`'s. **Leaves working.** Every P4 behaviour; the store's refusal and bounded close; no
`minionLink` or `minionRunner` in the tree. **Commit.** One, at its exit. **Size.** M.

#### P5b. The closes

**Goal.** `session/close` and `Agent.Close` through `Shutdown`, one deadline per close, abandonment and the seal; `closeSessionOn`'s
steps (1) to (8); a minion's own close at its `Ending` (L16, L23) with its MCP servers kept; each root's MCP servers closed once (L24);
the drain hook's close (L13); `Agent.closeMinion` and its hook deleted (BR61d); `endRuns`' close claim, `closeLinkBy`,
`closeChildren`, `endTurns`, `deferMCP`, `leftTurns` and `Agent.deferred` deleted; the stand-in helper (BR56); the spend and the held
call (BR57 to BR59); the test hooks `beforeClose`, `afterRemove`, `afterSeal` and `afterEndWritten`. The cancel path, the expiry and
the turn's waits stay P4's.

**Rows** ~~(28)~~ ~~(31, from 2026-12-23, BR64 to BR66)~~ ~~(32, from 2026-12-23, BR68)~~ ~~(33, from 2026-12-23, BR69)~~ ~~(41, from 2026-12-24, BR70 to BR77)~~ ~~(46, from 2026-12-24, BR81 to BR85)~~ (47, from 2026-12-24, BR86): `K6, L3, DF7, RS5`; `A13`; `L1`; `L2`; `L4, DF10, BR1`; `L5, W2, DF9, MR13`; `L6`; `L11`; `L13`; `L15, W5`; `L16`;
`L18`; `L20`; `L23`; `L24`; `W1, DF4`; `W3`; `DF3`; `G11`; `BR55`; `BR56`; `BR57`; `BR58`; `BR59`; `BR61d`;
`BR61f, BR61h, BR61j, BR61l`; `BR61n`; `BR61o`; `BR64`; `BR65`; `BR66`; `BR68`; `BR69`; `BR70`; `BR71`; `BR72`; `BR73`; `BR74`; `BR75`; `BR76`; `BR77`; `BR81`; `BR82`; `BR83`; `BR84`; `BR85`; `BR86`.

*(2026-12-23, BR64 to BR66, the owner's rulings on P5b pass 1's stop.)* Step 0's g10 runs with `--built P0,P1,P2,P3,P4,P5a` (BR65).
BR64's eight legs in `acpserver/minionbg3_0076_test.go` are retired or restated as that row says; the four retired leave
`TestMinionLifecycle_0076`'s list with their functions, and a helper left with no caller goes with them. P5b builds
`Agent.closingRoots` inside `closeSessionOn`'s steps (1) to (8) (BR66); L26's legs stay P5c's.
*(2026-12-23, the owner's ruling on BR64's window, quoted: **"Accept the window (Recommended)"**: with `close_deepest_first` retired
here, the depth-2-before-depth-1 order of a close has no test between P5b's commit and P5c's; P5c's E8 leg,
`TestMinionClose_0089/depth2_before_depth1_rollup` (B16, E8), restores it, and P5c's exit runs it.)*
*(2026-12-23, the owner's rulings on pass 2's stop, quoted: **"Row BR68: restate them (Recommended)"**, **"R459 to P5c; BR60 in P5b (Recommended)"**, **"Re-aim all three (Recommended)"** and **"Confirm both; run pass 3 (Recommended)"**. BR68's six legs are restated as its row says. BR55 item (2), R459's leg, is P5c's. BR60's legs `background_released` and `foreground_released` are built here, in pass 3, with PLBR60 re-run on them. P5b pass 3 is authorised.)*
*(2026-12-23, the owner's ruling on pass 3's stop, quoted: **"Restate R91 to the turn side; pass 4 (Recommended)"**. BR69 restates BR59's
R91 check in `start_window_parent_call` to the turn side: once the run's node has ended, the root's turn's updates (`b.a.outOf(b.root)`)
are sealed and `isHeld("c1")` is false; the report from memory and R425's counts kept; the client's final update not asserted. PLBR59 is
restated onto that check (`Agent.deliverReport` completes the call only when `id != ""`), not added: plants stay 48. No production code
changes. P5b pass 4 is authorised: the build's remaining steps, the plants, the race repeats and every CI step.)*
*(2026-12-24, the owner's rulings on the full P5b/P5c review after pass 4's stop, quoted: **"All three as recommended (Recommended)"**, **"All as recommended (Recommended)"** and **"Record C1 now; run pass 5 (Recommended)"**. P5b builds BR70 to BR77: the root's close releases every minion's terminals, an abandoned run's included (BR70); a run's binding leaves before its node's `Tree.End` (BR71); a leg that lets a run go waits for its tail, `nodeEnded` (BR72); PLL4 re-aimed (BR73); PLBR55b and PLL9 caught by a check on the root's set (BR74); PLBR53a retired (BR75); `connFor` refuses with A7's text (BR76); an abandoned run seals its session as it binds it, through the test hook `Agent.beforeBind` (BR77). No file joins the Files list. P5b pass 5 is authorised.)*
*(2026-12-24, the owner's ruling on pass 5's stop, quoted: **"Fix both + check the 4; pass 6 (Recommended)"**. P5b holds BR81 to BR85: PLL4's late racer restated to start past the fence and before the close answers (BR81); L2's leg checks at the hook `afterSeal` that the run's node has ended, PLL2 run `-count=20` (BR82); PLB30c and PLBR23 re-aimed (BR83, BR84); P4's PLBR45b and PLBR45b-gap retired (BR85). Plants stay 53 named: PLL4 and PLL2 are restated, not added. No production code changes and no file joins the Files list. P5b pass 6 is authorised: the two test changes, then the plants only.)*
*(2026-12-24, the owner's rulings on pass 6's stop, quoted: ~~**"Mark closed before Shutdown; pass 7 (Recommended)"**~~, superseded on pass 7's stop by **"Mark closed in step (1) (Recommended)"**. P5b holds BR86: the root's bound runs marked closed, and its `minionConn` marked closing, inside step (1)'s `Agent.mu` section and `Agent.Close`'s (`minionConn.markClosed`); the test hook `Agent.beforeShutdown`; two new legs; PLBR86. One production change, at two call sites, in `acpserver/agent.go` and `acpserver/minionconn.go`; no file joins the Files list. P5b pass 7 is authorised: the build, the 1,000-run soak, every plant, the race repeats and the CI steps on the three hosts.)*

**Plants** ~~(44)~~ ~~(46, from 2026-12-23, BR64's `PLBR64a` and `PLBR64b`; BR64's third, `PLL3b`, is already listed)~~ ~~(48, from 2026-12-23, BR68's `PLBR68a` and `PLBR68b`; PLW1, PLL23 and PLBR17c re-aimed, P5's plant notes)~~ ~~(53, from 2026-12-24, BR70 to BR77: `PLBR70`, `PLBR71`, `PLBR72`, `PLBR76` and `PLBR77` added; PLL4 re-aimed; PLBR53a retired, BR75)~~ (54, from 2026-12-24, BR86's `PLBR86` added): `PLBR86`, `PLBR70`, `PLBR71`, `PLBR72`, `PLBR76`, `PLBR77`, `PLBR68a`, `PLBR68b`, `PLBR64a`, `PLBR64b`, `PLL3a`, `PLL3b`, `PLL3c`, `PLA13`, `PLL1`, `PLL2`, `PLL4`, `PLL4x` (named only: P1's stand-in, not re-run),
`PLL5`, `PLL5b`, `PLL6`, `PLL11`, `PLL13`, `PLL15`, `PLL16`, `PLL18`, `PLL20`, `PLL23`, `PLL24`, `PLW1`, `PLDF3`, `PLG11`,
`PLBR55a`, `PLBR55b`, `PLBR38`, `PLBR43b`, `PLBR58`, ~~`PLBR53a`~~, `PLBR57`, `PLBR45a`, `PLBR45b`, `PLBR59`, `PLL9`, `PLBR31p`, `PLA8`,
`PLBR17c`, `PLBR29e`; retired here: `PLBR50`, `PLBR50-wait`, `PLBR51`, `PLBR53b`, `PLBR54`, `PLBR30a`, `PLBR30b`; *(2026-12-24, BR75)* `PLBR53a`.

**PLBR17c's conditional stop** (BR61d (10)), carried here: PLBR17c moves to `TestMinionRun_0089/closed_before_claim/root_closed`; if
the build finds that leg refused by the context check alone, so that PLBR17c cannot fail, P5b stops for the owner with three options
before its commit.

**P5b restores two failing checks** *(2026-12-23, P5a pass 4; the owner's ruling "Keep f.link()", BR61b kept as written)*: (1)
`entriesSpawnAppendFails`' A9 checks (`acpserver/minionentries_0076_test.go`) read the node removed and the place given back only
`if f.holdsMinions()`, BR61b's reading of `f.link() != nil`; the failed start opens no session, so the block never runs and the leg
cannot fail on PLA9 (judged on `TestMinionEntries_0076/spawn_append_fails`, named `PLA9-entries` in P5a pass 4's check, not caught)
until P5b restores a failing check there; the owner's word on how, if it needs a change to BR61b's reading, is asked then. (2) `spawnAppendFails`
(`TestMinionSpawn_0089/spawn_append_fails`, `acpserver/miniontask_0089_test.go`) sets `f.a.limits.MaxConcurrent = 1` after its root
opened, so its tree has the default four slots and its `slotFree` check holds whether or not the place was given back (P5a pass 3's
finding; PLA9 is caught only through its `heldIDs` check). P5b's scope includes making that `slotFree` check able to fail, seen
failing on PLA9, with the limit set before the root opens as BR61a's amendment does for the four hook legs.

**Files**: `acpserver/agent.go`, `acpserver/minion.go`, `acpserver/minionbg.go`, `acpserver/minionconn.go`, `acpserver/miniontask.go`,
`acpserver/mcp.go`, `acpserver/minionclose_0089_test.go` (new: `TestMinionClose_0089` moved from `acpserver/miniontask_0089_test.go`
once BR61d retires its BR30 legs, and `TestAgentClose_0089`), `acpserver/miniontask_0089_test.go`, `acpserver/miniontree_0089_test.go`,
`acpserver/minion_0076_test.go`, `acpserver/minionask_0076_test.go`, `acpserver/minionshare_0076_test.go`,
`acpserver/minionbg3_0076_test.go`, `acpserver/minionbg5_0076_test.go`, `acpserver/minionbg7_0076_test.go`,
`acpserver/minionentries_0076_test.go`, `acpserver/minionreleased_0076_test.go`; *(2026-12-23, BR68)* `acpserver/minionperm_0076_test.go`, `acpserver/minionbg6_0076_test.go`.

**Exit.** The phase criterion; the review's case 1 shown gone by W1; Q222, D2 to D4, D7, D9 and D10 shown gone by their named tests.
**Leaves working.** Every close bounded by its deadline, abandoned runs sealed out of their roots' logs; `session/cancel` and the
turn's waits as at P4, the expiry included. **Commit.** One, at its exit. **Size.** M.

#### P5c. Cancel, the stop paths and exit

**Goal.** `Agent.Cancel` the only source of the user's causes through `Agent.cancelTurn` and `Tree.Stop` (MR1); every wait of a run or
a turn reads the waiting run's stop signal (T4, T5, T14), and every stop path closes it; `claimTurn` with `Tree.BeginTurn`,
`turnReq`, `turnBegun`, `cancelEarly`; `Agent.observe` and `requestKey`; `Agent.endConnection`, `Agent.inputEnded`,
`Agent.closingRoots` (L26) *(2026-12-23, BR66: the set is built in P5b, inside `closeSessionOn`'s steps (1) to (8); P5c holds
L26's legs)* and `exitWait` (MR2, L21, L22); *(2026-12-23, BR67)* `Node.Signal`, the export through which a minion's run reads its
node's stop signal (B12, B13, T4, T5, T14); `Serve`'s input wrapper, watcher, `bound`, `served` and observer, ending
every tree with `CauseExit`; a new prompt ignores `Stopping` runs (`backgroundOf`, `settleTurn`, MR4, T13); `Ending`'s join and its
writes after a panic (MR6, B16, B30); the expiry and the claims deleted (`turnExpiry`, `watchTurn`, `endWatch`, `expireRun`,
`claimRun`, `minionRun.claim`, `claimsOf`, `waitTurn`, `awaitRuns`, `Agent.afterRunEnd`) and the `_0076` legs on them restated
(BR61e, BR61g, BR61i, BR61k, BR61m); the hooks `beforeCancel`, `beforeClaim`, `afterClaim`, `beforePublish`, `beforeAgentClose` and
`watcherWoke`.
*(2026-12-24, P5c's record pass 2: and `Tree.Await` for the close's wait at the input's end (BR100, BR102); `claimTurn`'s cause read before the claim (BR103); the held response on `turnBackground.Outstanding` (BR101); the inbox woken by a stop (BR107); `Agent.observe` by `turnReq` alone (BR109); `minionRun.cancelled` and `minionRun.marked` deleted (BR105, BR108); the legs BR95 to BR98 restate.)*

**Rows** ~~(34)~~ ~~(35, from 2026-12-23, BR67)~~ ~~(38, from 2026-12-24, BR78 to BR80)~~ ~~(46, from 2026-12-24, BR87 to BR94)~~ ~~(62, from 2026-12-24, BR95 to BR110)~~ ~~(63, from 2026-12-24, P5c record pass 4, BR111)~~ ~~(64, from 2026-12-24, P5c pass 3b2's finish, BR112)~~ ~~(65, from 2026-12-24, P5c pass 3c's stop, BR113)~~ (74, from 2026-12-25, P5c pass 5b: BR114 to BR122, ruled after the P5c record review): `B2`; `B5`; `B12`; `B13`; `B15`; `B16, E8`; `B17`; `B18`; `B19`; `B20`; `B21, T12, L12`; `B23`; `B25, L17`; `B26`;
`B27`; `B28`; `B29`; `B30, MR6`; `T4, MR1, MR13`; `T5, MR1, MR13`; `T14, MR14`; `T9`; `T10`; `T11`; `T13, MR4`; `L21, MR2, W5`;
`L22, MR2, MR13`; `L26, MR13, MR14`; `MR15`; `BR61e`; `BR61g`; `BR61i`; `BR61k`; `BR61m`; `BR67`; `BR78`; `BR79`; `BR80`; `BR87`; `BR88`; `BR89`; `BR90`; `BR91`; `BR92`; `BR93`; `BR94`; `BR95`; `BR96`; `BR97`; `BR98`; `BR99`; `BR100`; `BR101`; `BR102`; `BR103`; `BR104`; `BR105`; `BR106`; `BR107`; `BR108`; `BR109`; `BR110`; `BR111`; `BR112`; `BR113`; `BR114`; `BR115`; `BR116`; `BR117`; `BR118`; `BR119`; `BR120`; `BR121`; `BR122`.

B26's test is K6's `deaf_tool_abandoned`, built in P5b; P5c's exit re-runs it. *(2026-12-23, **"R459 to P5c; BR60 in P5b (Recommended)"**: BR55 item (2), R459's restated `TestMinionReleased_0076/turn_ends_after_claim`, is built here beside BR61k; BR55 stays P5b's row.)*
*(2026-12-24, **"Record C1 now; run pass 5 (Recommended)"**: BR78 restates R465's legs `past_closewait_stopping` and `past_closewait_close_one_end` onto T4, T5 and T13's `Stopping` node, since P5c deletes the `waitTurn`, `claimsOf` and written mark they stand on; BR79 holds BR72's rule for `exitWait` and L21's and L22's legs; BR80 keeps BR71's order through B16's join and B30's panic path, with PLBR71 re-run at P5c's exit. Two of the review's P5c items, C2's L5 half and C5, are stops for P5c's record pass (the MADR's "Open rows"): P5c's step 0 does not start until they are ruled.)*
*(2026-12-24, P5c's record pass at `36dbb7f`: seven MADR rows are open, BR87 to BR93 (C2b, C5, PLBR71's delay, the ctx-derived `cancelled` at `acpserver/minionbg.go:330` to `334`, `closeRoot`'s minion step past the deadline, deletions the names table does not list, and the kept expiry legs with PLB30c). Each joins this sub-phase's rows once ruled; P5c's step 0 does not start before. The execution record's "P5c, record pass" holds the evidence.)*
*(2026-12-24, the owner's rulings, quoted: **"Set both deadlines + a leg (Recommended)"** (BR87), **"Wait skips abandoned nodes (Recommended)"** (BR88), **"afterNodeEnd hook (Recommended)"** (BR89), **"P5c's, with a test (Recommended)"** (BR90), **"Bound the whole step (Recommended)"** (BR91), **"Add them to the deletion row (Recommended)"** (BR92), **"Restate onto T4"** (BR93, not the recommended option) and **"Restate onto T5/T13 like BR78 (Recommended)"** (BR94). BR87 to BR94 join the rows, decided; `acpserver/minionconn.go` joins the Files (BR91); 46 rows and 62 plants. No row is open.)*
*(2026-12-24, P5c's record pass 2, the owner's rulings on pass 1's four stops and the full P5c review, quoted: **"Restate onto Agent.Cancel (Recommended)"** (stop 1), **"Fixture uses Concurrent (Recommended)"** (stop 2), **"Restate both (Recommended)"** (stops 3 and 4, with BR34's spelling), **"C1 with a new Tree method"** (C1, not the recommended option; C3 and C4 on their recommended options), **"All three as recommended (Recommended)"** (C2, C5, C8), **"Late-cancel rule, plus a leg (Recommended)"** (C6) and **"All as recommended (Recommended)"** (the deaf `minion_cancel`, `acpserver/minionusage.go`'s dead read, the three dead plants and C7). BR95 to BR110 join the rows, decided; `acpserver/minionrun_0076_test.go`, `acpserver/minionbg6_0076_test.go` (BR95), `acpserver/minion_0076_test.go` (BR96) and `acpserver/minionusage.go` (BR108) join the Files; `acpserver/extensions.go` does not (BR106: the compaction leg needs no seam there); one exported name joins the names table, `subagent`'s `Tree.Await` (BR100); 62 rows and 69 plants. No row is open. The execution record's "P5c, record pass 2" holds the evidence.)*
*(2026-12-24, P5c record pass 4, the owner's rulings on pass 3b1's stop, quoted: **"Production change + real time"** (not the recommended option) and **"Fix the two tests in 3b2 (Recommended)"**. BR111 joins the rows, decided; `PLBR111` joins the plants; `acpserver/minionconn.go` (BR111's production change) is already in the Files; no name joins the names table; 63 rows and 70 plants. No row is open. The execution record's "P5c, record pass 4" holds the assignment: BR111, L21's legs in real time and BR79 go to pass 3b2.)*
*(2026-12-24, P5c pass 3b2's stops, the owner's rulings, quoted: **"Ending run keeps its cause (Recommended)"** (stop 1), **"Probe a leg change"** (stop 2, not the recommended option) and **"Finish within 3b2 (Recommended)"**. BR112 joins the rows, decided; `PLBR112a` to `PLBR112d` join the plants; `subagent/state.go` and `subagent/state_0089_test.go` join the Files (BR112's `StopSignal.Frozen` and its core leg); one exported name joins the names table, `StopSignal.Frozen`; 64 rows and 74 plants. No row is open. The execution record's "P5c, pass 3b2, deviation" holds the rulings and "P5c, pass 3b2, finish" the build.)*
*(2026-12-24, P5c pass 3c's stop, the owner's ruling, quoted: **"Fix the test legs, pass 4 (Recommended)"**: a records pass of one row, then a fourth build pass, P5c pass 4; no fifth pass. BR113 joins the rows, decided; `PLBR113` joins the plants; its legs are in `acpserver/minionbg3_0076_test.go` and `acpserver/miniontask_0089_test.go`, both already in the Files; no name joins the names table; 65 rows and 75 plants. No row is open. The execution record's "P5c, pass 3c, deviation" holds the ruling and "P5c, pass 4" the build.)*
*(2026-12-24, P5c record review, on the owner's choice, quoted: **"Record review first"**: nine draft rows, BR114 to BR122, are `open` in the MADR's "BR, continued. P5c record review (2026-12-24)", and the MADR is `proposed`. **P5c pass 5 waits on the owner's rulings on all nine**; once ruled, they join the Rows, their plants the Plants, and any file they add the Files, in a dated note here. The plant re-runs that section lists (BR70, BR89, BR92, BR97, BR98) need no ruling and are pass 5's. The execution record's "P5c, record review" holds the evidence.)*

**Plants** ~~(54)~~ ~~(55, from 2026-12-23, BR67's `PLBR67`)~~ ~~(57, from 2026-12-24, `PLBR78` and `PLBR79`; `PLBR70` and `PLBR71` re-run, not added)~~ ~~(62, from 2026-12-24: `PLBR87`, `PLBR88`, `PLBR90` and `PLBR91` added; `PLB30c`, B18's, re-aimed onto BR93's restated legs and run here; `PLBR71` restated by BR89, `PLBR17c` re-run by BR92 and `PLBR78` re-run by BR94, not added)~~ ~~(69, from 2026-12-24, P5c's record pass 2: `PLBR95`, `PLBR100`, `PLBR102`, `PLBR103`, `PLBR106`, `PLBR107` and `PLBR108` added; `PLBR90` (BR105) and `PLT14h`, `PLT14j`, `PLT14o` (BR109) re-aimed, not added; `PLI4` (BR95), `PLB30c` (BR97), `PLBR88` (BR98) and `PLT13` (BR101) re-run on the restated legs, not added)~~ ~~(70, from 2026-12-24, P5c record pass 4: `PLBR111` added; `PLBR79` unchanged, its recorded catch held by L21's real-time legs)~~ ~~(74, from 2026-12-24, P5c pass 3b2's finish: `PLBR112a`, `PLBR112b`, `PLBR112c` and `PLBR112d` added)~~ ~~(75, from 2026-12-24, P5c pass 3c's stop: `PLBR113` added)~~ (79, from 2026-12-25, P5c pass 5b: `PLBR114`, `PLBR115`, `PLBR117` and `PLBR120` added; BR116, BR118 and BR121 re-run `PLB16`, `PLB21` and `PLB27`, not added): `PLBR120`, `PLBR117`, `PLBR115`, `PLBR114`, `PLBR113`, `PLBR112a`, `PLBR112b`, `PLBR112c`, `PLBR112d`, `PLBR111`, `PLBR95`, `PLBR100`, `PLBR102`, `PLBR103`, `PLBR106`, `PLBR107`, `PLBR108`, `PLBR87`, `PLBR88`, `PLBR90`, `PLBR91`, `PLB30c`, `PLBR78`, `PLBR79`, `PLBR67`, `PLB2`, `PLB5`, `PLB12`, `PLB13`, `PLI4`, `PLB16`, `PLB16b`, `PLB17`, `PLB18`, `PLB19`, `PLB20`, `PLB21`,
`PLB23`, `PLB25`, `PLB27`, `PLB28`, `PLB29`, `PLB30`, `PLT4a`, `PLT4b`, `PLT4c`, `PLT5`, `PLT5b`, `PLT14a`, `PLT14b`, `PLT14c`,
`PLT14d`, `PLT14e`, `PLT14f`, `PLT14g`, `PLT14h`, `PLT14i`, `PLT14j`, `PLT14m`, `PLT14n`, `PLT14o`, `PLT14p`, `PLT14q`, `PLT14r`,
`PLT14s`, `PLI6a`, `PLT10`, `PLT11`, `PLT13`, `PLL21`, `PLL22`, `PLL22b`, `PLL26a`, `PLL26b`, `PLL26c`, `PLL26d`, `PLL26e`,
`PLE6`, `PLBR46` (named only: P4's, on L25's `session_cancel` leg, re-read when `Agent.cancelTurn` is built).

**Files**: `acpserver/agent.go`, `acpserver/serve.go`, `acpserver/minion.go`, `acpserver/minionbg.go`, `acpserver/minionroll.go`,
`acpserver/miniontask.go`, `acpserver/stoppaths_0089_test.go`, `acpserver/minionlifecycle_0089_test.go`,
`acpserver/minionforeground_0089_test.go`, `acpserver/minionqueued_0089_test.go`, `acpserver/miniondepth2_0089_test.go`,
`acpserver/minionmcpstop_0089_test.go`, `acpserver/minioncanceltree_0089_test.go`, `acpserver/minionclose_0089_test.go`,
`acpserver/miniontask_0089_test.go`, ~~`internal/cli/exit_0089_test.go`~~ *(2026-12-24, **"Restate as an acpserver test (Recommended)"**: `acpserver/clientexit_0089_test.go`)*, `acpserver/minionask_0076_test.go`,
`acpserver/minionbg3_0076_test.go`, `acpserver/minionbg5_0076_test.go`, `acpserver/minionbg7_0076_test.go`,
`acpserver/minionentries_0076_test.go`, `acpserver/minionreleased_0076_test.go`; *(2026-12-23, BR67)* `subagent/tree.go`,
`subagent/tree_0089_test.go`; *(2026-12-24, BR91)* `acpserver/minionconn.go`; *(2026-12-24, P5c's record pass 2: BR95)* `acpserver/minionrun_0076_test.go`, `acpserver/minionbg6_0076_test.go`; *(BR96)* `acpserver/minion_0076_test.go`; *(BR108)* `acpserver/minionusage.go`; *(2026-12-24, BR112)* `subagent/state.go`, `subagent/state_0089_test.go`; *(2026-12-24, P5c pass 3c, **"Build it in 3c (Recommended)"**: B25's Windows half)* `acpserver/minioncanceltree_0089_windows_test.go`; *(2026-12-24, P5c pass 5a's step 0, a file-list correction, not new scope: BR115's inbox file and its core leg's file, which "P5c, deviation: pass 5 split" names as "`subagent`'s inbox file and tests" and this list lacked)* `subagent/inbox.go`, `subagent/inbox_0089_test.go`. *(BR106: `acpserver/extensions.go` does not join: `TestStopPaths_0089/compaction_cancel` holds the compaction through a test-side provider, so it needs no seam there.)*

**The `depth1_inbox` measure.** `TestMinionDelivery_0076/depth1_inbox` (`acpserver/minionbg2_0076_test.go`), a Linux flake before P5
(about 1 run in 50 at `cfabac2`), passes through `settleTurn`, `backgroundOf` and `awaitRuns`, which P5c rewrites or deletes. Its rate
is measured with `-race -count=50` on the Linux machine (`run-on-host --need linux --no-wsl --race`) at P5c's base and again at its
exit, both counts recorded in P5c's execution entry. No row decides it; a rate higher after P5c than before is a stop for the owner.

**Exit.** The phase criterion; the review's cases 1 to 3 and 5 shown gone by T4, T5, L21, L22, T13 and B30. **Leaves working.**
Every stop path, the exit and the cancel as the MADR states them; reconcile as at P4. **Commit.** One, at its exit. **Size.** L
~~(34 rows, 54 plants)~~ ~~(38 rows, 57 plants, 2026-12-24)~~ ~~(46 rows, 62 plants, 2026-12-24)~~ ~~(62 rows, 69 plants, 2026-12-24, P5c's record pass 2)~~ ~~(63 rows, 70 plants, 2026-12-24, P5c record pass 4)~~ ~~(64 rows, 74 plants, 2026-12-24, P5c pass 3b2's finish)~~ ~~(65 rows, 75 plants, 2026-12-24, P5c pass 3c's stop)~~ (74 rows, 79 plants, 2026-12-25, P5c pass 5b).

#### P5d. Reconcile, the `_0076` guards and the docs

**Goal.** `reconcileMinions` recursive and abandoned-aware (L10, L14, E2, E3); a file `v0.13.0` wrote read unchanged (E5); the
`_0076` guards re-run before and after (M8, E1, E4, E10); the docs rows: `docs/architecture.md` (closes, cancel, exit, persistence),
the `acpserver` doc comments, `subagent/doc.go`'s package comment, `subagent/spec.go` `Runner`'s doc comment (BR2), and the doc
comments of `acpclient/conn.go` `closeTimeout` and `internal/cli/print.go` `closeWait` (MR2).

**Rows** ~~(9)~~ ~~(11 decided and 6 open, from 2026-12-25, P5d's record pass)~~ ~~(17, all decided, from 2026-12-25, the owner's rulings)~~ (18, all decided, from 2026-12-25, the owner's ruling on pass 1's stop): `L10`; `L14`; `E1`; `E2`; `E3`; `E4`; `E5`; `E10`; `M8`; `BR123`; `BR124`; ~~open until ruled:~~ `BR125`; `BR126`; `BR127`; `BR128`; `BR129`; `BR130`; `BR131`.

*(2026-12-26, P5d pass 4, on the deadlock P5d's pre-push run met once on the Linux machine, the owner's word, quoted, **"Fourth pass: find and fix it (Recommended)"**: BR142 joins the Rows (19, all decided). BR132 to BR141 belong to P6's record re-ground. The leg `TestMinionClose_0089/close_wait_skipped_at_input_end` is restated (the MADR's BR142). The Plants gain PLBR142a and PLBR142b (19); PLL22 and PLL22b are re-run on the restated leg, not added. The Files are unchanged: `acpserver/minionclose_0089_test.go` is listed already, and no production file changes. No fifth pass: any stop goes back to the owner.)*

*(2026-12-26, P5d pass 3, on pass 2's code review (FIX REQUIRED, two Important findings), the owner's word, quoted, **"gobble P5d pass 3"**: the Rows are unchanged (18, all decided). BR127 gains the leg `TestMinionRun_0089/panic_in_report_text` and BR131 the leg `TestMinionReconcile_0089/recursive/depth1_open_fails`. The Plants gain PLBR127b and PLBR131b (17); PLBR127 is re-run on BR127's new leg, not added. The Files gain `acpserver/miniontask.go`, for `minionTask.endBackground`'s report-text parameter and its doc comment only, a deviation recorded in the execution record's "P5d, pass 3". The review's two open questions are decided by the rows as ruled (the MADR's dated notes on BR127 and BR129). A fourth pass is not authorized.)*

*(2026-12-25, P5d pass 1's stop, ruled **"Restate it to E3's outcome (Recommended)"**: BR131 joins the Rows. 0076's carried leg `TestMinionRollUp_0076/nested_interrupted_estimated` (R378) is restated to E3's reconcile outcome: s2's roll-up not estimated with its cost known, and s3's roll-up then its end, `interrupted`, the only entries the root's prompt adds to s2's file. Its plant is PLE3, re-run, not added. `acpserver/minionentries_0076_test.go` joins the Files for that leg only. A third pass needs the owner's word.)*

**Plants** ~~(6)~~ ~~(8, from 2026-12-25, `PLBR123` and `PLBR124` added; `PLBR111` re-run by BR124, not added; each open row's plant joins when it is ruled)~~ (15, from 2026-12-25, the owner's rulings: `PLBR125`, `PLBR126`, `PLBR127`, `PLBR128`, `PLBR128b`, `PLBR129` and `PLBR130` added; re-run, not added: `PLBR111` (BR124), `PLE3` (BR129, as recorded; *2026-12-25, and BR131's restated leg*) and `PLE5` on BR130's new leg): `PLL10`, `PLL14`, `PLI6b`, `PLE2`, `PLE3`, `PLE5`, `PLBR123`, `PLBR124`, `PLBR125`, `PLBR126`, `PLBR127`, `PLBR128`, `PLBR128b`, `PLBR129`, `PLBR130`.

*(2026-12-25, P5d's record pass, records only, at `e3adbe8`. **P5d builds after the owner's rulings on BR125 to BR130**; once ruled, each joins the Rows, its plant the Plants and any file it adds the Files, in a dated note here, and P5d's step 0 starts. The owner's ruling on P5c's delta review, quoted, **"Commit P5c now; fix them in P5d (Recommended)"**, decides BR123 and BR124 (each release sent concurrently, each with its own bound) and puts (c) and (d) to the owner as BR125 and BR126. P5d's missing-case review added BR127 to BR130. 0087's R107 and R108 are placed on L14 (the MADR's dated note): both are 0087's to build after P5d; L14's leg is R107's base, and `reconcileMinions` is where R108's mark is read. Re-grounded cites, and the code P5c changed that P5d touches, are in the execution record's "P5d, record pass".)*

*(2026-12-25, the owner's rulings on BR125 to BR130, each the recommended option (1), quoted: BR125 **"'cancelled' stands (Recommended)"**, BR126 **"cancelQueued calls cancelStopped (Recommended)"**, BR127 **"Second recover around the tail (Recommended)"**, BR128 **"At the run's node End (Recommended)"**, BR129 **"Open it; if locked, wait for the next prompt (Recommended)"**, BR130 **"Cut a copy after the spawn entry (Recommended)"**. Each row joins the Rows, its plants the Plants and its files the Files, above and below; P5d's step 0 starts. BR128's condition is corrected in the MADR: the removal from `Agent.abandoned` at the node's End, after the own close, is already built in `minionTask.endNode` (`acpserver/miniontask.go`, since `36dbb7f`), so the record pass's "Gone half" below was wrong; BR128 builds L14's leg halves and the plants PLBR128 and PLBR128b on that code, and `acpserver/miniontask.go` does not join the Files for it.)*

*(2026-12-25, the two P5d notes of P5c's record pass 2, resolved here: note (1), `runForeground`'s doc comment, is a docs row, and `subagent/tool.go` joins the Files for that comment only; note (2), the background run's deferred tail, is still unrecovered at `e3adbe8` and is BR127, open.)*

**(a) and (b)'s tests.** BR123's `TestMinionClose_0089/release_many_terminals` and BR124's `TestMinionClose_0089/own_release_each_bound`
are legs in `acpserver/minionclose_0089_test.go`, on its `deafReleaseClient`, each in a `testing/synctest` bubble: each counts the
`ReleaseTerminal` requests the client receives for k = 3 terminals with the fake clock unmoved (within one `closeWait`) and expects 3,
and checks the senders end no later than `closeWait` after the close's call or the run's end. Their plants: PLBR123, the releases
sent one after another (as at `e3adbe8`); PLBR124, one deadline shared by the run's sends (as at `e3adbe8`); each fails on
"the client was sent 1 of 3 terminal release(s) within one closeWait". New goroutine tests: `-race -count=50` with `GOMAXPROCS=2` on
one host before the commit and on the Linux machine before the push.

*(2026-12-24, P5d notes from P5c's record pass 2, the full P5c review's two P5d-only items; neither is a row yet. (1) `subagent/tool.go` `runForeground`'s doc comment says a cancelled call cancels its run, while `run.Cancel()` is inert from P5c (BR95, BR104): P5d's docs rows gain that comment. (2) The deferred tail of `minionTask.runBackground`: pass 1 moved `minionTask.joinChildren` and the outcome's read into the deferred function after `recover()`, so a panic there is not recovered; the review's options, recommended first: keep `settle` on the normal path and only read the outcome in the tail; a second guard around the tail (B30's); leave it. P5d's record pass puts it to the owner if P5c pass 2 leaves the tail so.)*

**E5's golden.** The directory `acpserver/testdata/minion/TestMinionEntries_0089/v0_13_0_file/` holds the two session files `v0.13.0`
wrote, their names kept, and `PROVENANCE.txt` naming the tag, its commit, the fixture, the command and each file's sha256; the lock
files are not committed. It is made in a scratch clone at tag `v0.13.0` (`afec3e0`) by adding one scratch test,
`acpserver/zz_e5golden_scratch_test.go`, that runs `v0.13.0`'s own minion fixture (`startMinions` with `minionRoot`'s settings,
`pricedInfo`, a `session/jsonl` store with `Flat: true` in the directory `GOLDEN_OUT` names, the root's cwd `/home/user/project`, the
root's script `minionCall("c1", "")` then `llmtest.Text("ok")`, `rootPrompt`, `Agent.Close`), then
`GOLDEN_OUT=<dir> go test -count=1 -run '^TestE5Golden_Scratch$' ./acpserver` in that clone. The scratch test is never committed. The
files hold wall-clock timestamps, so each run's bytes differ: the builder commits one run's output and records that run's sha256 values
in `PROVENANCE.txt`. P5 pass 5 made it once to prove it can be made (the execution record). `TestMinionEntries_0089/v0_13_0_file`
copies the directory into the test's temporary directory and reads it through `session/jsonl`.

**Files**: `acpserver/minionroll.go`, `acpserver/minionreconcile_0089_test.go`, `acpserver/minionentries_0089_test.go`,
`acpserver/testdata/minion/TestMinionEntries_0089/v0_13_0_file/`, `acpclient/conn.go`, `internal/cli/print.go`, `subagent/doc.go`,
`subagent/spec.go`, `docs/architecture.md`, and the `acpserver` files P5a to P5c changed, for their doc comments only.
*(2026-12-25, P5d's record pass: `acpserver/minionconn.go` (BR123, BR124: code, not only comments) and
`acpserver/minionclose_0089_test.go` (their legs and BR91's stale comment); `subagent/tool.go`, `runForeground`'s doc comment only. The
open rows name, by option, `acpserver/minion.go` (BR125), `acpserver/agent.go` and `acpserver/minionlifecycle_0089_test.go` (BR126),
`acpserver/minionbg.go` and `acpserver/miniontask_0089_test.go` (BR127, BR128), `acpserver/minionroll.go` (BR128, BR129, already
listed); each joins when ruled.)*
*(2026-12-25, the owner's rulings, each option (1): the Files gain `acpserver/minion.go` (BR125's check), `acpserver/agent.go` (BR126's call), `acpserver/minionlifecycle_0089_test.go` (BR126's leg), `acpserver/minionbg.go` (BR127's guard) and `acpserver/miniontask_0089_test.go` (BR125's and BR127's legs); `acpserver/minionroll.go` (BR129, and L14's skip, which BR128's leg needs) and `acpserver/minionreconcile_0089_test.go` (BR128's and BR129's legs) and `acpserver/minionentries_0089_test.go` (BR130's leg) are listed already. BR128 adds no production file: its removal is built.)*
*(2026-12-25, BR131, **"Restate it to E3's outcome (Recommended)"**: the Files gain `acpserver/minionentries_0076_test.go`, for the leg `TestMinionRollUp_0076/nested_interrupted_estimated` (`rollUpNestedInterrupted`) only; every other leg in that file stays unchanged (M8).)*

**Exit.** The phase criterion; the `_0076` suite green before and after. **Leaves working.** P5 whole, as P5's exit states.
**Commit.** One, at its exit. **Size.** S.

### P6. Batches, depth 2, the cap, the budget and the opt-in

*(2026-12-26, re-ground and review, records only, at `012acda`, on the owner's choice **"P6 records re-ground now (Recommended)"**:
every cite below re-read, held, moved or gone, in the execution record's "P6, re-ground and review (2026-12-26)"; the missing-case
review left ten rows `open` in the MADR, BR132 to BR141, in its section "BR, continued. P6 re-ground and review (2026-12-26)". P6's
Files, Rows, table and plants change only when those rows are ruled: BR132 amends the Files list; each other row, ruled, adds its leg
and plant to the table below. P6 does not build until P5d is pushed and the rows are ruled.)*

*(2026-12-26, the owner ruled BR132 to BR141 (the MADR's rows carry each ruling, quoted). P6's Files, Rows and table below are amended by them; P6 builds after P5d is pushed.)*

*(2026-12-26, Owner rulings (P6 pass 1 step 0), recorded before pass 2 as the execution record's "P6, deviation: Owner rulings on pass 1's step 0 (2026-12-26)": Files gain four files and two read-only callers (the last Files bullet); BR137's row gains `Tree.AddRolled`'s leg and plant; the MADR's names table gains `Tree.AddRolled`.)*

*(2026-12-26, Owner rulings (P6 pass 2 step 0), recorded before pass 3 as the execution record's "P6, deviation: Owner ruling on pass 2's step 0 (2026-12-26)": the 70 files step 0's first scan named join the Files as read and unchanged (the last Files bullet), **"List the 70 as read, unchanged (Recommended)"**.)*

*(2026-12-26, Owner rulings (P6 pass 3's stop), recorded before pass 4 as the execution record's "P6, deviation: Owner rulings on pass 3's stop (2026-12-26)": **"Add it + sweep for others"**, `internal/config/render_test.go` joins the Files and a sweep adds `acpserver/minionqueued_0089_test.go` and ten files read and unchanged (the last Files bullet); **"Accept with a dated note (Recommended)"**, K9's warning legs stay in `internal/cli/minionsettings_0076_test.go`.)*

*(2026-12-26, P6 pass 5, recorded before the pass's code as the execution record's "P6, deviation: the code review of pass 4 and the owner's ruling on T6's sentence (2026-12-26)": **"Authorize the third pass (Recommended)"** authorizes P6's third build pass on the review's double count (A6, BR4, BR137); **"Add report.go, build it now"** adds `subagent/report.go` to the Files (the last Files bullet); A6's, T6's and BR137's rows gain their legs and plants.)*

*(2026-12-27, P6 pass 6, recorded before the pass's code as the execution record's "P6, deviation: the delta review of pass 5 and the owner's ruling on the mixed-pricing gap (2026-12-27)": **"Authorize a fourth pass (Recommended)"** authorizes P6's fourth build pass on the review's zero count and its Minor (A6, BR4, BR137); **"Fix it in the same pass (Recommended)"** makes a reload count a mixed-pricing roll-up as live does; A6's and BR137's rows gain their legs and plants; no file joins the Files.)*

**Goal.** Consecutive `minion` calls start in call order and are waited for together; depth-1 minions get `minion` when `maxDepth` is 2;
the 50-call cap with its closing call; the budget at admission; `Queued` progress; `Agent.offerMinions` deleted and the tool offered when
`subagents.enabled` is `true`, whose default becomes `false`; K9's warnings.

**Files** (checked by a search at `5cc4f77` for `offerMinions`, `OfferMinions`, `runTools`, `runTool`, `approve`, `MaxCalls`,
`llmprovider.Request{`, `Enabled: true` in the generated defaults, and `isolation`, `worktree`, `lockWaitMs`, `resources`, `tasks` in the
settings package; and on the branch for `MaxToolCalls`, `closeAtCap`, `canNest`, `maxToolCallsOf`):

* `tool/tool.go` (`Starter`), `agent/agent.go` (`turn.runTools`: batches of `Starter` calls; `Config.MaxToolCalls`; `closeAtCap`; the
  consumer stop), `llm/llm.go` (`Request.ToolChoice`), `llm/provider/provider.go` (the mapping to `llmprovider.ToolChoiceNone`)
* `subagent/tool.go` (the tool implements `Starter`; `runForeground` becomes the wait), `subagent/describe/minion.md` (its limits line:
  "tool calls a minion", not "a task"), `subagent/testdata/minion_description_root.golden`, `subagent/testdata/minion_description_can_nest.golden`
* `acpserver/minion.go` (`withMinionTool`, `canNest`, `maxToolCallsOf`), `acpserver/miniontask.go` (spend reported to the node),
  `acpserver/minionbg.go` (`backgroundOf`), `acpserver/agent.go` (`offerMinions` deleted; `MaxToolCalls` in `agent.Config`),
  `acpserver/export_test.go`, `acpserver/subagentdefaults_gen.go` (regenerated: `Enabled: false`)
* `internal/config/settings.yaml` (`enabled: false`; "not built" on each K9 key), `internal/config/settings.go`,
  `internal/config/keys.go` (`subagents.enabled`'s `Default`, `boolTrue` today, becomes `boolFalse`; the K9 keys' docs say "not built"),
  `internal/config/testdata/settings.schema.json` (when it records the default), `internal/cli/settings.go` (K9's warning, or
  `internal/config/diag.go`, whichever step 0's scan shows carries settings diagnostics)
* tests: `agent/batch_0089_test.go`, `acpserver/minionlimits_0089_test.go`, `llm/provider/toolchoice_0089_test.go` (new);
  `internal/config/minionsettings_0076_test.go` and `internal/cli/minionsettings_0076_test.go` (both pin the default `true`),
  `acpserver/settings_test.go` (the settings defaults), `acpserver/minion_0076_test.go` (`TestMinionDefaults_0076`, the default);
  `acpserver/minionrun_0076_test.go`, `acpserver/minionbg_0076_test.go`, `acpserver/minionask_0076_test.go`, `acpserver/waitingturn_0076_test.go` (their fixtures set
  `offerMinions`, through `OfferMinions` in `acpserver/waitingturn_0076_test.go`)
* added at record pass 4 (MR14): `acpserver/stoppaths_0089_test.go` (T14's `cascade_depth2` and `halt` legs, which need depth 2 and
  batches); `tool/tool.go`'s `Starter` returns a `halt` beside the wait, which `agent/agent.go`'s consumer stop calls for each started
  call before it joins the waits, cancelling no wait's context, and which the minion tool (`subagent/tool.go`, through its `Runner`,
  `acpserver/miniontask.go`) implements as `Tree.Stop(r, CauseHalt)` on a foreground run (T6; all four files are already in this list)
* added at record pass 5 (MR15): `acpserver/miniontask_0089_test.go` (made in P3), for B30's leg `at_ending_entry_with_live_child`,
  which needs a depth-1 run with a depth-2 child

* added at the rulings of 2026-12-26 (BR132): `acpserver/clientexit_0089_test.go` and `acpserver/minionclose_0089_test.go` (their fixtures set
  `offerMinions`, replaced by the session setting, assertions kept), `acpserver/miniondepth2_0089_test.go` (L7's `queued_children_cancelled`,
  B16's wired leg), `internal/config/minionsettings_0089_test.go` (new: K9's and BR139's legs), `acpserver/minionsession.go`
  (`Agent.minionTools` keeps the name for the definition's filter, BR138; its comment about 0076's P7); `internal/config/merge.go` is not touched (BR139 as is)

* added at the Owner rulings (2026-12-26, P6 pass 1 step 0): `subagent/tree.go` (`Tree.AddRolled`, BR137's one tree method, a
  names-table row), `subagent/tree_0089_test.go` (its leg, `TestTreeAPI_0089/add_rolled`) and `acpserver/minionroll.go`
  (`Agent.reconcileIn` calls `Tree.AddRolled` beside each live roll-up), **"Add the 3 files + a names row (Recommended)"**;
  `acpserver/prompt.go` (`progressUpdate` renders `Queued`; A2, H12, BR136), **"Add prompt.go to P6 (Recommended)"**; read and
  unchanged, `llm/provider/deferral_test.go` and `llm/provider/wire_test.go` (they call `toRequest`, whose signature does not
  change), **"List them as read, unchanged (Recommended)"**

* added at the Owner rulings (2026-12-26, P6 pass 2 step 0), read and unchanged, **"List the 70 as read, unchanged (Recommended)"**, the 70 files the first step 0 scan names (`p2-step0.log`), each by its path; a change to any of them in P6 is a stop. The 55 that use `llm.Request`, to which P6 adds `Request.ToolChoice`: `acpserver/agent_test.go`, `acpserver/autocompact_test.go`, `acpserver/compact_test.go`, `acpserver/compactupdate_test.go`, `acpserver/cutcall.go`, `acpserver/discover_test.go`, `acpserver/extensions_test.go`, `acpserver/failedentry_test.go`, `acpserver/history_test.go`, `acpserver/mcp_test.go`, `acpserver/minionbg4_0076_test.go`, `acpserver/minionentries_0076_test.go`, `acpserver/minionperm_0076_test.go`, `acpserver/minionshare_0076_test.go`, `acpserver/observation.go`, `acpserver/outputlimit.go`, `acpserver/outputlimit_test.go`, `acpserver/plan_test.go`, `acpserver/plansession_0085_test.go`, `acpserver/prompt_test.go`, `acpserver/resume_test.go`, `acpserver/skills_test.go`, `acpserver/sysprompt_test.go`, `acpserver/title.go`, `acpserver/title_0077_test.go`, `acpserver/title_test.go`, `acpserver/toolload_test.go`, `acpserver/trust_test.go`, `compaction/auto_test.go`, `compaction/compaction.go`, `compaction/summary_test.go`, `internal/cli/auth_test.go`, `internal/cli/limit_test.go`, `internal/cli/mcp_test.go`, `internal/cli/modeldatarun.go`, `internal/cli/personality_run_test.go`, `internal/cli/record_test.go`, `internal/cli/sessions_test.go`, `llm/llmtest/assert.go`, `llm/llmtest/assert_test.go`, `llm/llmtest/router_test.go`, `llm/llmtest/script.go`, `llm/llmtest/script_test.go`, `llm/provider/cache_test.go`, `llm/provider/image_test.go`, `llm/provider/login_test.go`, `llm/provider/maxtokens_test.go`, `llm/provider/passback_test.go`, `llm/provider/provider_test.go`, `llm/provider/record.go`, `llm/provider/record_test.go`, `llm/provider/replay_test.go`, `llm/provider/retry_example_test.go`, `llm/provider/strict_test.go`, `llm/provider/warning_test.go`. The 12 that use `agent.Config`, to which P6 adds `Config.MaxToolCalls`: `agent/agent_test.go`, `agent/background_0076_test.go`, `agent/compact_test.go`, `agent/cutretry_test.go`, `agent/keep_test.go`, `agent/loop_test.go`, `agent/outputlimit_test.go`, `agent/retry_test.go`, `agent/warning_test.go`, `llm/provider/rerun_test.go`, `llm/provider/sdk134_test.go`, `mcpclient/stop_0087_z_test.go`. `acpserver/config.go` (reads `subagentDefaults`), `internal/config/resolve.go` (calls `warningAt`) and `subagent/budget_0089_test.go` (uses `TreeConfig`)

* added at the Owner rulings (2026-12-26, P6 pass 3's stop), **"Add it + sweep for others"**: `internal/config/render_test.go` (`TestRenderDocument`'s expected document pins `subagents.enabled: true`; it becomes `false`, K5's default, nothing else). From the sweep that ruling orders (the execution record's "P6, deviation: Owner rulings on pass 3's stop (2026-12-26)"): `acpserver/minionqueued_0089_test.go` (it declares `TestMinionQueued_0089`, which A2's `progress_queued` and BR136's `slot_granted_leaves_queued` and `queued_cancelled_ends` extend); read and unchanged, `acpserver/minionbg2_0076_test.go`, `acpserver/minionbg5_0076_test.go`, `acpserver/minionbg6_0076_test.go`, `acpserver/minionbg7_0076_test.go`, `acpserver/minioncanceltree_0089_test.go`, `acpserver/minioncanceltree_0089_windows_test.go`, `acpserver/minionmcpstop_0089_test.go`, `acpserver/minionreconcile_0089_test.go`, `acpserver/miniontree_0089_test.go` (each calls `minionTask.Start`, whose signature does not change: the halt's slot is read from the call's context) and `acpserver/turn_0089_test.go` (calls `Agent.runTurn`, whose signature does not change). `acpserver/minionrun_0076_test.go`, already listed, also has `TestMinionBackground_0076/foreground`'s assertion restated by A5 and BR138: at `maxDepth` 2, the default, its depth-1 minion is offered `minion`, where R341's offer to roots alone held before P6. **"Accept with a dated note (Recommended)"**: K9's legs stay in `internal/cli/minionsettings_0076_test.go` (above).

* added at the Owner rulings (2026-12-26, P6 pass 4's review), **"Add report.go, build it now"**: `subagent/report.go` (T6's sentence for a halted run, `ErrHalted`). The pass's other changes are in files already listed: `acpserver/miniontask.go`, `acpserver/minionroll.go`, `acpserver/minion.go`, `acpserver/minionbg.go`, `acpserver/agent.go`, `acpserver/minionlimits_0089_test.go`, `agent/batch_0089_test.go`.

**Rows.** K5 (default off), K9, A2, A5, A6, A11, A12, B8, T6, L7, H3, H4, H5, H10, H12, DF1, DF5, DF6, W4, T14 (its `cascade_depth2` and
`halt` legs), MR14 (its P6 half: T6, T14), B30 (its leg with a live child, record pass 5), MR15 (its P6 half: that leg), BR133 to BR140 (each as the MADR's row rules it; BR141 is P10's).

| Row | Test | Red at base because | Plant |
| :--- | :--- | :--- | :--- |
| K5 | `TestMinionOffered_0089/default_off`, `…/enabled_offers` | at the base only tests offer the tool | PLK5a |
| K9 | `TestSubagentSettings_0089/unbuilt_key_warns_once`, `…/default_silent` | no warning at the base | PLK9 |
| A2, H12 | `TestMinionQueued_0089/progress_queued` | `Queued` is never set at the base | PLA2 |
| A5, H10 | `TestMinionDepth_0089/offered_below_limit`, `…/withheld_at_limit` | depth-1 minions get no tool at the base | PLA5 |
| A6 | `TestMinionBudget_0089/refuses_new`, `…/running_finish`, `…/unpriced_counted`; *(2026-12-26, P6 pass 5, BR4)* `…/depth2_counted_once`; *(2026-12-27, P6 pass 6, "Fix it in the same pass (Recommended)")* `…/mixed_pricing_agrees` (cases `priced_parent_unpriced_child` and `unpriced_parent_priced_child`: live, after the end, after a reload and after a reconcile, each refused with the same cost and one unpriced run) | no budget at the base; *(pass 5)* the new leg fails at pass 4's tree: $1.70 counted; *(pass 6)* the new leg fails at pass 5's tree on its reload and its reconcile: no cost counted | PLA6; *(pass 5)* PLA6c, PLA6d; *(pass 6)* PLA6e (`rolledSpend` ignores the known part), PLA6f (the roll-up records no known part) |
| A11 | `TestBatch_0089/starts_in_order`, `…/waits_together`, `…/results_in_call_order` | tools run one after another at the base | PLA11a, PLA11b |
| A12 | `TestBatch_0089/one_refused` | as above | PLA12 |
| B8, H5, DF6 | `TestToolCallCap_0089/refused_text`, `…/waits_for_its_minions`, `…/closing_call_tools_declared` | no cap at the base | PLH5 |
| H3 | `TestToolCallCap_0089/closing_call_fails` | as above | PLH3 |
| T6, DF5 | `TestBatch_0089/consumer_stops` (the stopped runs' cause is `CauseHalt`, MR1; from record pass 4 legs `halt_order` and `minion_halts_its_batch`: the stop before any context, no wait's context cancelled, the halting run not stopped; *(2026-12-26, P6 pass 5)* `halt_order` also reads each halted run's report at `Agent.afterMinionWait`: `status="cancelled"` and "Stopped because the parent's turn ended with an error.") | as A11; *(pass 5)* the report's assertion fails at pass 4's tree with the seam added: the user's cancel line | PLT6, PLT6b; *(pass 5)* PLT6c, PLT6d |
| T14, MR14 | `TestStopPaths_0089/cascade_depth2`, `…/halt` (in `acpserver/stoppaths_0089_test.go`) | no depth 2 and no batches at the base | PLT14k, PLT14l |
| B30, MR15 | `TestMinionRun_0089/panic_per_step`, leg `at_ending_entry_with_live_child` (record pass 5; hook `atEnding`; as the MADR's B30 states it) | no depth 2 at the base | PLB30b |
| L7 | `TestMinionDepth2_0089/queued_children_cancelled` | no depth 2 at the base | PLL7 |
| DF1, W4 | `TestBatch_0089/mcp_state_changes_mid_batch` (`-race -count=50`; the server's failure made visible after the root's `turnTools`) | no batches at the base | PLDF1 |
| H4 | as K9 | as K9 | as K9 |
| BR133 | `TestBatch_0089/other_call_closes_batch` | tools run one after another at the base | PLBR133 |
| BR134 | `TestBatch_0089/repeat_refused_joins_started` | as above | PLBR134 |
| BR135 | `TestToolCallCap_0089/closing_reply_tool_calls_dropped` | no cap at the base | PLBR135 |
| BR136 | `TestMinionQueued_0089/slot_granted_leaves_queued`, `…/queued_cancelled_ends` | `Queued` is never set at the base | PLBR136 |
| BR137 | `TestMinionBudget_0089/reconciled_counted`; *(2026-12-26, Owner rulings (P6 pass 1 step 0))* `TestTreeAPI_0089/add_rolled`; *(2026-12-26, P6 pass 5)* `TestMinionBudget_0089/reconciled_once_after_failed_write`; *(2026-12-27, P6 pass 6)* `…/reconciled_at_depth1_turn` (a depth-2 roll-up reconciled at its depth-1 parent's turn is counted once, live and after a reload), `…/reconciled_unknown_counts_unpriced` (a priced roll-up whose cost is unknown counts its known part and one unpriced run, as `rolledSpend` reads it) | no budget at the base; `Tree.AddRolled` is new (its red from its plant); *(pass 5)* the new leg fails at pass 4's tree: $3.00 counted; *(pass 6)* the two new legs fail at pass 5's tree: the depth-2 run not counted live; no unpriced run counted | PLBR137; PLBR137b (`Tree.AddRolled` a no-op); *(pass 5)* PLBR137c (the spend added whether or not the roll-up landed); *(pass 6)* PLBR137d (a minion's file adds no spend again), PLBR137e (`spendOf` counts no unpriced run for a priced roll-up) |
| BR138 | `TestMinionDepth_0089/definition_withholds`, `…/root_switch_governs` | depth-1 minions get no tool at the base | PLBR138 |
| BR139 | `TestSubagentSettings_0089/project_can_opt_in` (pins the behaviour as it is: a project's `true` and `false` both apply) | passes at the base; a pin | PLBR139 |
| BR140 | as K5's `enabled_offers`; docs rows | as K5 | PLK5a |

0087's `TestEveryKindReturnsAfterCancel_0087` (its R15) stays green and its PL15 caught, since this phase rewrites the loop it observes.

**Gates.** g1, g2, g3, g4, g5, g6, g7, g8, g10, g11, g13, g15, g16. **Docs rows.** the settings template's comments; `README.md`'s
settings section (`subagents.enabled`'s default, and that an existing `enabled: true` now offers minions, BR140) and the release notes (BR140); `docs/architecture.md` (`tool.Starter`). **Reuse from the branch.** `agent/agent.go`
`Config.MaxToolCalls`, `closeAtCap` (the closing call changed to keep the tools and send `ToolChoiceNone`), `prepareCall` and `prepare`
(approval in call order), `toolCallLimitText`; `acpserver/minion.go` `canNest`, `maxToolCallsOf`; the file-reading half of `minionSpend`,
which seeds `Tree.rolled` when a root's tree is made (the budget's spend of ended runs); the depth, cap and budget cases of
`acpserver/minionp7_0076_test.go` and the order and refusal cases of `agent/batch_0076_test.go`, adapted. Not reused: `tool.Concurrent`,
per-call goroutines in `runBatch`, `placeOrder`, the reservation and its four hooks, `acpserver/minionp7b_0076_test.go`. **Exit.** The
criterion above; D1, D5 and D6 shown gone by their tests. **Size.** M.

*(2026-12-26, a note for P7 onward, from [0095-MADR-wall-clock-free-tests.md](0095-MADR-wall-clock-free-tests.md) R38: every new test this stream adds in gobble uses 0095's patterns T1 to T9 and its hang guard, so no real-time window decides it. A site found in this stream's files by 0095's sweep goes back to this stream before ~~the v0.14.0 re-tag~~ *(corrected 2026-12-31: the `v0.15.0` release. v0.14.0 is published and is not re-tagged; [0095-MADR-wall-clock-free-tests.md](0095-MADR-wall-clock-free-tests.md) R35, amended 2026-12-30, the owner's ruling quoted there: "v0.15.0 (Recommended)")*.)*

### P7. Provider cooldown and the optional cap

**Goal.** K7 and MR7: a process-wide `providerGate` keyed by provider id wraps each session's provider stream; a server-directed,
rate-limited `llm.ProviderRetry` passing through it, or a final `llm.ErrRateLimited` with `RetryAfter` or `ResetAt`, sets the provider's
cooldown, which holds every other session's next turn or compaction call to that provider, up to the session's `llm.Retry.MaxDelay`;
`subagents.providerConcurrency` caps minions' concurrent calls per provider. `llm/provider` is not changed, and `acpserver` imports no
go-llmprovider-sdk package (`internal/archtest/check.go` `checkRule4`, g13).

**Files** (checked by a search at `5cc4f77` for `sessionProvider(` and `turnProvider(`: `acpserver/agent.go` `promptOn` and
`sessionProvider`, `acpserver/observation.go` `turnProvider`, `acpserver/compact.go`; the gate wraps at `sessionProvider`'s build, so
`acpserver/observation.go`, `acpserver/autocompact.go` and `acpserver/compact.go` are read and unchanged; for `ProviderRetry` and `ErrRateLimited`, whose readers
`agent/agent.go` and `llm/provider/provider.go` are read and unchanged; and for `maxConcurrent` in the settings package):

* `acpserver/providergate.go` (new: the stream wrapper reading `llm.ProviderRetry` and the final error), `acpserver/agent.go`
  (`sessionProvider` wraps the built provider; `Agent` holds the gate; `SubagentLimits` gains the cap)
* `internal/config/settings.yaml`, `internal/config/settings.go`, `internal/config/keys.go` (global-only), `internal/config/testdata/settings.schema.json`,
  `internal/cli/settings.go` (`subagentLimitsOf`), `acpserver/subagentdefaults_gen.go` (regenerated)
* tests: `acpserver/providergate_0089_test.go` (new); `internal/config/minionsettings_0076_test.go`

**Rows.** K7, MR7, B24, H1, H2, H7, H8.

| Row | Test | Red at base because | Plant |
| :--- | :--- | :--- | :--- |
| H1, K7, MR7 | `TestProviderGate_0089/cooldown_from_retry_event`, `…/cooldown_from_final_error` (synctest); `make archtest` (g13) | no gate at the base | PLH1a, PLH1b |
| H2 | `TestProviderGate_0089/cap_minions_only`; `TestSubagentSettings_0089/provider_concurrency_global_only` | as above | PLH2 |
| H7 | `TestProviderGate_0089/long_wait_not_held` | as above | PLH7 |
| H8 | `TestProviderGate_0089/keyed_by_provider` | as above | PLH8 |
| B24 | `TestMinionRun_0089/rate_limited_retries` | a guard on the retry; new on the gate | PLB24 |

**Gates.** g1, g2, g3, g4, g7, g10, g11, g13, g15, g16. **Docs rows.** the settings template; `README.md`'s settings section.
**Reuse from the branch.** None. **Exit.** The criterion above. **Size.** S.

### P8. Models

**Goal.** M1: the description's short list, `minion_models`, and price classes, as 0076's rows say.

**Files** (checked by a search at `5cc4f77` for `Usable`, `minionDefaults`, `describe(`, `Resolve`, `Choice`; step 0's scan adds the
model-data readers the classes need):

* `subagent/resolve.go` (classes), `subagent/tool.go` (`describe`'s models section), `subagent/describe/minion.md`, `subagent/testdata/*.golden`
* `acpserver/minion.go` (`minionRunner.Usable` or its successor, `minionDefaults`), `acpserver/minionmodels.go` (new: `minion_models`),
  `acpserver/agent.go` (offering `minion_models` beside `minion`)
* tests: `subagent/resolve_test.go`, `subagent/classes_0089_test.go`, `acpserver/minionmodels_0089_test.go` (new)

**Rows.** M1 (0076 R8, R14 to R16, R92, R132, R154 to R157, R273).

| Row | Test | Red at base because | Plant |
| :--- | :--- | :--- | :--- |
| M1 | 0076's `TestModelClasses_0076`, `TestMinionModelsTool_0076`, `TestMinionDescriptionStable_0076`, `TestResolve_0076/class_*`, as `_0089` where changed | not built at the base | 0076's PLA11a to PLA11d, PL14, PL16, PL92, PLI8b |

**Gates.** g1, g2, g3, g7, g10, g11, g15, g16. **Docs rows.** `docs/guides/choosing-a-model.md` (classes); the settings template.
**Reuse from the branch.** None. **Exit.** The criterion above. **Size.** M.

### P9. Definitions and `/agents`

**Goal.** M2: definitions from `.gobble/agents`, `.agents/agents`, `.claude/agents`, project and user, trusted only, symlinks refused,
collisions reported, invalid files skipped with a diagnostic; `/agents` lists definitions and the session's minions, and its dry run;
`isolation` and `paths` warned "not built".

**Files** (checked by a search at `5cc4f77` for `Registry`, `internal/frontmatter`, the `/agents` command's absence in
`acpserver/commands.go`, and the trust check in `acpserver/trust.go`):

* `subagent/registry.go` (new), `subagent/tool.go` (`Registry`'s use), `acpserver/minion.go` (the session's registry snapshot, 0076 R134),
  `acpserver/commands.go` (`/agents`), `acpserver/trust.go` (read only unless the scan says otherwise)
* tests: `subagent/registry_0089_test.go`, `acpserver/agents_0089_test.go` (new)

**Rows.** M2 (0076 R40 to R45, R133, R134, R158's dry run).

| Row | Test | Red at base because | Plant |
| :--- | :--- | :--- | :--- |
| M2 | 0076's `TestLoadDefinitions_0076` family, `TestClaudeDefinitionMap_0076`, `TestBuiltinMinions_0076`, `TestAgentsCommand_0076`; `TestLoadDefinitions_0089/isolation_warned_not_built` | not built at the base | 0076's PL40 to PL45, PLI10, PLA12b; PLM2 |

**Gates.** g1, g2, g3, g7, g10, g11, g14 (a fuzz of the frontmatter reader), g15, g16. **Docs rows.** `README.md` (definitions);
`docs/architecture.md`. **Reuse from the branch.** None. **Exit.** The criterion above. **Size.** M.

### P10. Offering

*(2026-12-26, BR141, ruled "Leave to P10": `subagent/describe/minion.md` still names fields P6 does not build (`paths`, `task_plan`,
`tasks: true`, `schema`, and "tasks a minion" from `subagents.tasks.perMinion`), which `check` refuses "not built yet" (A4). P10 makes the
description say only what is built when `minion` is offered with the coordinator section, and writes
`TestMinionTool_0089/description_names_built_only` or its successor, with the two goldens made again. P6 does no work on it.)*

**Goal.** M3: whenever `minion` is offered, the `<coordinator>` section (from the user's `coordinator-agents` skill's `## gobble`
section) or its built-in fallback is in the main agent's system prompt; the description's guidance; the CLI's coded heuristics.

**Files** (checked by a search at `5cc4f77` for `sysprompt.Section`, `minionSections`, `acpserver/systemprompt.go`, and the CLI's prompt assembly;
step 0's scan completes it):

* `acpserver/sysprompt.go`, `acpserver/systemprompt.go`, `prompt/` (the coordinator section and fallback), `subagent/describe/minion.md`,
  `internal/cli/` (the heuristics, R107; the files step 0 names)
* tests: `acpserver/coordinator_0089_test.go` (new); 0076's `TestCoordinatorSection_0076`, `TestCoordinatorFallback_0076` families

**Rows.** M3.

| Row | Test | Red at base because | Plant |
| :--- | :--- | :--- | :--- |
| M3 | `TestMinionOffered_0089/with_coordinator_section`; 0076's coordinator families | not built at the base | PLM3; 0076's PL121, PLA16a to PLA16d |

The dotfiles skill's section is that repository's (0076 R123); its `BUDGET` and section size are re-checked here (0076's report-owed item).
**Gates.** g1, g2, g3, g7, g10, g11, g15, g16. **Docs rows.** `README.md`. **Reuse from the branch.** None. **Exit.** The criterion
above. **Size.** M.

### P11. Spec mode

**Goal.** M4 and the F rows: a client that advertised `subagents` sees each minion as an ACP sub-session: announced before any traffic,
its updates under its id (0076 R150's list), `idle` with the stop reason at its end, `requires_action` while it waits on a permission
request or a question (F12, MR8), per-minion cancel through `Agent.Cancel` (MR1), `session_message` both ways; its permission requests
under its own id, at once, after the root's grant check (G2, MR3).

**Needs**, as the table says: P10, which includes P4's `Agent.sessionFor` and P5's `Agent.Cancel` and `Tree.Stop`. MR3 keeps the spec
path at once, so 0086's queue is not needed; once 0086 builds, its P6 (after this phase) adds `_meta.gobble.prompt` and BD10's
`by_root_grant` answer to the same path.

**Files** (checked by a search at `5cc4f77` for `initializeOn`, `clientOf`, `ToolSessionRef`, `UpdateSubagent`, `Cancel`, `relayQueued`,
`askRoot` and `MethodCancelMinion`; step 0's scan completes it):

* `acpserver/minionconn.go` (spec forwarding; `requires_action` around a request), `acpserver/prompt.go` (`ToolSessionRef` on the
  parent's call), `acpserver/agent.go` (`initializeOn` reads `ClientCapabilities.Subagents`; `Cancel` on a minion id),
  `acpserver/extensions.go` (`_gobble/cancel_minion` calls `Agent.Cancel`), `acpserver/miniontask.go` (announce at `Opening`, `idle` at
  `Ending`), `acpserver/question.go` and `acpserver/grants.go` (G2: the grant check, then the request under the minion's id)
* tests: `acpserver/minionspec_0089_test.go` (new, with acp-go-sdk2's `acptest` recorder); 0076's `TestMinionSpecMode_0076` family;
  `TestMinionQuestion_0076/spec_parallel`

**Rows.** K11, MR3, MR8, F2, F3, F4, F6, F7, F11, F12, G2, G8 (spec), L19, M4.

| Row | Test | Red at base because | Plant |
| :--- | :--- | :--- | :--- |
| F2 | `TestMinionSpecMode_0089/announce_first` | not built at the base | PLF2 |
| F3 | `TestMinionSpecMode_0089/after_parent_response` | as above | PLF3 |
| F4 | `TestMinionSpecMode_0076/stop_reasons`, `…/error_state` | as above | 0076's PLA7, PLA5 |
| F6 | `TestMinionSpecMode_0089/announce_send_fails` | as above | PLF6 |
| F7 | `TestMinionCancelOne_0076`; `TestMinionSpecMode_0089/cancel_minion_extension` | as above | 0076's PL60; PLF7 |
| F11 | `TestMinionSpecMode_0076/forwarded_kinds` | as above | 0076's PLA6a to PLA6d |
| F12, MR8 | `TestMinionSpecMode_0089/requires_action_while_asking` | as above | PLF12 |
| G2, G8 (spec), MR3 | `TestMinionQuestion_0076/spec_parallel`; `TestMinionQuestion_0089/spec_grant_checked_first` | as above | 0076's PL86a; PLG2 |
| L19 | `TestMinionClose_0089/send_after_peer_gone` | as above | PLL19 |
| M4 | 0076's spec tests, `_0089` where changed | as above | 0076's plants |

magic-cli-remote's 0195-MADR S3 trigger fires here: the coordinator tells its writer. **Gates.** g1, g2, g3, g4, g7, g10, g11, g15,
g16. **Docs rows.** `docs/architecture.md` (the ACP mapping). **Reuse from the branch.** None. **Exit.** The criterion above. **Size.** M.

### P12. The line CLI as a spec client

**Goal.** M5: gobble's line CLI advertises `subagents` (print mode does not), draws each minion as an indented block, reads input while a
turn only waits on minions (`/minions`, `/minion <n>`, `/minion <n> cancel`), and strips control sequences from a minion's text.

**Files** (checked by a search at `5cc4f77` for `handler.SessionUpdate` in `acpclient/conn.go`, the CLI's `ClientCapabilities`, and the
turn-wait notification `_gobble/turn_waiting`; step 0's scan completes it):

* `acpclient/conn.go` (`handler.SessionUpdate` routes child ids), `acpclient/` (capabilities), `internal/cli/` (the files step 0 names:
  rendering, input while waiting)
* tests: `internal/cli/minion_0089_test.go`, `acpclient/minion_0089_test.go` (new); 0076's `TestCLIMinion*_0076` families

**Rows.** F9, F10, M5.

| Row | Test | Red at base because | Plant |
| :--- | :--- | :--- | :--- |
| F9 | `TestCLIMinionFallback_0089` | at the base the CLI never advertises; new on print mode | PLF9 |
| F10, M5 | 0076's `TestCLIMinionBlock_0076`, `TestCLIMinionHeader_0076`, `TestCLIMinionWaitInput_0076`, `TestCLIMinionReprint_0076` families | not built at the base | 0076's PL62, PLI5b, PLI5c, PLI7a to PLI7c, PLA12c |

**Gates.** g1, g2, g3, g6, g7, g10, g11, g12, g15, g16. **Docs rows.** `README.md` (the CLI's minion commands). **Reuse from the
branch.** None. **Exit.** The criterion above. **Size.** M.

### P13. Resume, steering, restarts and replay

**Goal.** M6 and F5: `resume: <id>` of a minion of the asking session: a running one is steered, an idle one takes the prompt as its next
run, an interrupted one restarts with 0076 R139's note; ownership read from the file's `ParentSession`; for an ended minion a new node
admitted under the same id; for a run still stopping (MR10), a replacement under a new id that carries the old history and never runs
beside the original, which is driven to its full stop and cleaned up (RS1 to RS5); the replacement is admitted at once and shows
`Queued` until it has a slot and the original has fully ended (RS6, MR12); replay of a parent's minions at `session/load`, ancestors
first, nothing written.

**Needs.** P12.

**Files** (checked by a search at `5cc4f77` for `resume` in `subagent/tool.go` `check`, `loadSessionOn`, `replayFile`, `seedReports`,
`minionSpawn`, `Store.Read` and `Store.Open`; step 0's scan completes it):

* `subagent/tool.go` (`resume` built); `subagent/tree.go` and `subagent/pool.go` (read, unchanged: `Admission.Predecessor`, the state
  `AwaitingPredecessor`, its transitions and the pool's held place with `Pool.AdmitHeld` and `Place.Ready` land in P1, record pass 3;
  this phase wires them, and a change either needs stops the phase), `acpserver/miniontask.go` (re-admission with
  `Admission.Predecessor`, steering through the inbox's queue; the replacement's wait on the original's `done`, then `PredecessorEnded`
  fed to `Next` and `Place.Ready` called; the "waiting for <old id> to stop" progress),
  `acpserver/minionroll.go` (`minionSpawn` gains `resumedFrom`; reconcile pairs each spawn with its own end), `acpserver/agent.go`
  (`loadSessionOn`'s replay; `Agent.abandoned` read by the resume), `acpserver/minionconn.go` (re-announce after a client's load or
  resume), `acpserver/minionsession.go` (the replacement's file seeded from the old one through `Store.Read`); `session/jsonl/store.go`
  read, unchanged
* tests: `acpserver/minionresume_0089_test.go` (new); `acpserver/minionentries_0089_test.go` (the `v0.13.0` struct leg); 0076's
  `TestMinionResume_0076`, `TestMinionSteer_0076`, `TestMinionReplay_0076` families

**Rows.** K10, MR10, MR12, MR13 (its P13 half: RS6, RS7 wired), F5, M6, RS1 to RS7 (RS5's carry leg; RS6's and RS7's wired legs).

| Row | Test | Red at base because | Plant |
| :--- | :--- | :--- | :--- |
| F5 | `TestMinionReplay_0076`, `…/child_history_replayed` | not built at the base | 0076's PL67, PLA2b |
| M6 | 0076's resume, steer and replay families, `_0089` where changed | as above | 0076's PL66, PLM7, PLM7b, PLM7c, PLA10 |
| RS1, MR10 | `TestMinionResume_0089/still_stopping_never_alongside` | as above | PLRS1 |
| RS2 | `TestMinionResume_0089/new_id_carries_history`; `TestMinionEntries_0089/resumed_from_read_by_v0_13_0_shape` | as above | PLRS2 |
| RS3 | `TestMinionResume_0089/original_tool_tree_stopped` on the three hosts | as above | PLRS3 |
| RS4 | `TestMinionResume_0089/original_cleaned_up` | as above | PLRS4 |
| RS5 | `TestMinionResume_0089/new_id_carries_history`, abandoned leg | as above | PLL3c |
| RS6, MR12, MR13 | `TestMinionResume_0089/queued_until_original_ends`, legs `original_ends` and `original_never_ends` (a tool held until app exit: the replacement stays `AwaitingPredecessor`, shown `Queued`, with no model call and no file; at app exit `Agent.Close` ends the replacement and abandons the original within `exitWait`, and returns nil; the replacement `interrupted`, one end entry; the original reconciled in the next process) | as above | PLRS6b (and PLRS6a, P1's, re-run) |
| RS7, MR13 | `TestMinionResume_0089/queued_until_original_ends`, `original_never_ends` leg (a fresh spawn admitted while the replacement waits takes the free slot and runs) | as above | PLRS7a and PLRS7b, P1's, re-run |

0086's Y21 may build after this phase. **Gates.** g1, g2, g3, g4, g6, g7, g10, g11, g15, g16. **Docs rows.** `README.md`.
**Reuse from the branch.** None. **Exit.** The criterion above. **Size.** M.

### P14. Acceptance

**Goal.** M7 and K5's second half: a live run on two providers; the docs sweep; `subagents.enabled` defaults to `true`.

**Files** (checked against P6's list for the default):

* `internal/config/settings.yaml`, `internal/config/settings.go`, `internal/config/keys.go` (`subagents.enabled`'s `Default` back to
  `boolTrue`), `acpserver/subagentdefaults_gen.go` (regenerated), `internal/config/testdata/settings.schema.json` where it records the
  default
* tests that pin the default (the review's Files gap): `internal/config/minionsettings_0076_test.go`,
  `internal/cli/minionsettings_0076_test.go`, `acpserver/settings_test.go`, `acpserver/minion_0076_test.go` (`TestMinionDefaults_0076`)
* `acpserver/live_0089_test.go` (new, build-tagged live)
* `README.md`, `docs/guides/minions.md` (new), `docs/architecture.md`, `docs/README.md`

**Rows.** K5 (default on), M7.

| Row | Test | Red at base because | Plant |
| :--- | :--- | :--- | :--- |
| K5 | `TestMinionOffered_0089/default_on` | the default is `false` until here | PLK5b |
| M7 | `TestLiveMinion_0089` with two providers' keys read from the environment by name, never read, printed or compared | live | none: a live run |

**Gates.** g1, g2, g3, g6, g7, g9, g10, g15, g16. **Docs rows.** every file above. **Reuse from the branch.** None. **Exit.** The
criterion above and the owner's sign-off. **Size.** S.

## Reuse from the branch

`wip/0076-p7-pass1` at `938fd19`. A builder copies a named piece and re-reads it; nothing is cherry-picked whole.

<!-- symbols: at 938fd19 -->

| Piece on the branch | Phase | How |
| :--- | :--- | :--- |
| `subagent/budget.go` `CheckBudget` | P1 | taken; called from `Tree.Admit` |
| `acpserver/minion.go` `refuseStart`'s depth check | P1 | moved into `Tree.Admit` |
| `acpserver/minion.go` `minionSpend` | P6 | its file-reading half seeds `Tree.rolled`, with the budget |
| `agent/agent.go` `Config.MaxToolCalls`, `closeAtCap`, `toolCallLimitText`, `prepareCall`, `prepare` | P6 | taken; the closing call keeps the tools and sends `ToolChoiceNone` |
| `acpserver/minion.go` `canNest`, `maxToolCallsOf` | P6 | taken |
| `agent/batch_0076_test.go`; `acpserver/minionp7_0076_test.go` (depth, cap, budget cases) | P6 | adapted as `_0089` tests |
| `tool/tool.go` `Concurrent`; `subagent/tool.go` `Concurrent()`; `agent/agent.go` `runBatch`'s per-call goroutines; `acpserver/minion.go` `placeOrder`, `reserveSpawn`, `unreserveSpawn`, `awaitReserved`; the four test hooks; `acpserver/minionp7b_0076_test.go` | none | dropped: `Starter`, admission in call order and the fence replace them |
| the branch's record edits (0076 Amendment 43) and docs edits | none | history only |

<!-- symbols: end -->

## Verification

* Every phase: its tests table run, red at base where stated, green after; its plants caught by their rows' tests; g4 on both hosts for
  goroutine tests; g16 on the Windows laptop.
* After P4: a request naming a minion is served or refused through the trees alone; `Agent.sessions` holds roots only.
* After P5: `go test ./...` on the three hosts; the `_0076` suite green; a `session/close` with a deaf tool returns within `closeWait`
  plus scheduling slack, measured by the test's fake clock, not wall time; gobble's CLI closes with a deaf minion and `Conn.Close`
  returns nil (L21); a close never ends a run `cancelled` (T4's legs); every stop path closes the waiting run's signal and no wait
  returns on a context's end alone (T14's legs; MR14); a refused prompt leaves the running turn's signal alone, a late or respelled
  `$/cancel_request` acts only on a live turn, no MCP server closes on the SDK's reader, and `Serve` returns only after its watcher
  (MR15).
* After P6: a user who sets `subagents.enabled: true` can start minions; `subagents.enabled` unset offers nothing.
* After P14: the live run.
* Records: `python3 scripts/check_records.py --check-all`; markdownlint; g10.

## Rollout and Rollback

* **Rollout.** Nothing is reachable before P6. From P6 the tool is offered only when `subagents.enabled: true` (K5), so a release that
  carries P6 to P13 changes nothing for a user who does not opt in. P14 makes it the default. `subagents.providerConcurrency` defaults to
  0. Settings files that set the K9 keys keep loading, with one warning each.
* **Rollback.** Each phase is one or more commits on `main` with no data migration: entry formats are unchanged (E5) but for P13's
  optional `resumedFrom`, which a `v0.13.0` reader ignores (RS2), so reverting a phase's commits restores the previous engine's reading
  of every file written since. Reverting P3 to P5 restores the link and the claims; reverting P6 hides the tool again. A release carrying
  a reverted phase needs no user action.
* **If a phase stalls** (a record failure), `main` holds the last completed phase, which is self-consistent by its exit criterion.

## Follow-ups for other records

**0086 (live prompt queue).** Its writer amends 0086's records:

* BD4, M6, M7, M8: no link; a minion's item is built and enqueued by a direct call through `minionConn`; attributes are Go values; M8's
  internal `initialize` disappears; `CreateElicitation` is a `minionConn` method.
* F3, M5, D17: re-checked against PR4's reading at P0.
* PLAN gates: 0086's P2, "after 0076 P6a", becomes after 0089 P5 (K8); 0086's P6, "after 0076 P10a and P10b", becomes after 0089 P11;
  0086's P7, "after 0076 P11a and P11b", becomes after 0089 P12; "Y21 after 0076 P14" becomes after 0089 P13.
* DD3's revisit is answered: BD12, M18 and Y18 stand (the owner, 2026-12-17, "As it stands (Recommended)"; the MADR's MR3 and G2), so
  DD3 is annotated and the three rows are unchanged.
* Its references to 0076 rows map as follows (record pass 2 adds R47, R79, R83, R86 and R98, which 0086 also cites).

| 0086 cites 0076 | 0089 row | Note |
| :--- | :--- | :--- |
| R47 | G3 | carried ("always" saved on the root, shared by its minions) |
| R79 | OS2 | carried as out of scope (no wall-clock timeout; 0086 D14 extends the rule to prompts) |
| R83 | T1, T2, N11 | carried |
| R86 | G2, G8, F12, N13 | carried; confirmed for spec mode by MR3 |
| R98 | T3, N12 | carried |
| R102 | M5 | carried |
| R127 | B15 | carried |
| R137 | L3 | retired (X5); a close abandons, never claims |
| R153 | M6 | carried |
| R263 | M5 | carried |
| R369 | L8, N6 | carried |
| R371 | G1 | carried (a forwarded question names the root-visible ancestor's call) |
| R373 | G1, M8 | carried |
| R380 | E1 | carried |
| R399 | M8 (R133) | carried |
| R408 | T4 | retired (X8) |
| R409 | L20 | carried |
| R412 | M8 | carried (`appendMu`, one append at a time) |
| R417 | L6 | retired (X5) |
| R420 | G1, K8 | carried until 0086 P2 |

**0087 (tool-run registry).** Its writer amends 0087's records: R30's anchor becomes "after each tree's `Shutdown` wait (0089 L2, L3),
every scope runs `StopAll`, deepest first"; R19's minion lifecycle is 0089's; R23 holds, a minion's scope made at its run's `Opening`;
R51 annotated with 0089 P6 (only `Starter` calls run together); its PLAN's "after 0076 P15" becomes after 0089 P14; its references to
0076-PLAN's gates become this PLAN's gate set, numbers unchanged but g10; `/ps` listing minions beside their runs is a follow-up of R48;
its P2's `StopAll` joins the full stop of a run still stopping (the MADR's RS3). *(2026-12-19, 0087's record pass 8, the owner:
"After 0089 P5 (Recommended)": 0087's P2 starts once this PLAN's P5 is committed, not after P14; 0087's P2 to P4 run beside this
PLAN's P6 to P13, with disjoint files and serialised commits: each phase of either stream compares its Files with the other's phase
in flight, a file in both is a stop for the owner, and commits land one at a time, each phase re-grounding on the other's last
commit. 0087's P5 and P7 still follow P14, and its P6 is merged into its P3. 0087's R28 now carries RS3, a stopped run's scope
running `StopAll` at its stop signal, and its R30 is re-decided on L6 and L21; 0087-PLAN's rule "Beside 0089" holds the rest.)*

**go-shared (0004-MADR, a new amendment; the MADR's MR11 and S2).** Its writer amends go-shared's
`docs/decisions/0004-MADR-house-the-plant-tool.md` and its PLAN with two modes of `scripts/check_claims.py`, as the MADR's More Information
scopes them (the symbol mode with S7's markers and `--built`; the Files mode over `gopls references`), each with self-tests and plants,
then builds and commits them after `2eef2a7`. This PLAN's P0 pins that commit; until it exists no phase starts. Record pass 4: the
amendment, its Amendment R, is accepted (2026-12-17) *[record pass 5: wrong; it is `proposed` again after its own record pass 3,
AR15, and expected to be accepted after its record pass 4]*; P0 pins its P3d commit, and its AR13 items 3 and 5 to 7 are taken here. One item
goes back to its writer: its C74's consumer run, plant (b), takes `Tree.Admit` out of the names table, and with the new `Tree` row a
member with no row of its own follows `Tree`'s and is skipped before P1, so that plant no longer gives a `FAIL`; this PLAN's P0 step 3
uses `CheckBudget` instead.

**Workspaces and the task engine (K4).** A new pair, numbered when written, after P14: 0076's A9 rulings, W, A15, Q23 to Q27, rows R161
to R163 and R167 to R285, and `0076-REPORT-parallel-minion-workspace-safety.md`, re-grounded against the new engine.

## Execution Record

~~Nothing executed.~~ *(2026-12-21: P0 pass 1 follows the template.)* Each pass of each phase appends an entry in this form.

### Pn, pass k (YYYY-MM-DD)

* **Base.** commit; go-shared's pinned commit; the built phases passed as `--built`; step 0's symbol mode and Files mode output (exit
  status, `SKIP` count, differences).
* **Built.** files changed, matched to the Files list.
* **Rows.** each row: its test, red at base (quoted line), green after.
* **Plants.** each plant: its row, the failing line of its own test quoted; other failures listed.
* **Gates.** each gate: command, host, exit status, log path.
* **Deviations.** dated entries: what was found, the evidence, the owner's resolution, files added to scope.
* **Not done.** what was not done and why.
* **Docs rows.** `path — fixed` or `path — open: <reason>`.
* **Review.** `code-reviewer` verdict and blockers closed.

### P0, pass 1 (2026-12-21)

The owner, 2026-12-21: **"resume and focus on: 0089 P0/P5 and 0087 P2–P4 in gobble-cli"**. Run on this macOS machine; every run
that the rules call heavy went through `run-heavy` there, since P0's steps name this macOS machine. Logs are in the session's scratch
directory, written here as `<scratch>/gobble-0089-p0/`.

* **Base.** gobble-cli `main` at `b79a20f`. The PLAN says "at `5cc4f77`"; the base is re-grounded to `b79a20f`, which differs from
  `5cc4f77` only in records: `git diff --stat 5cc4f77 HEAD -- . ':!docs'` prints nothing, and the two commits on top, `1a9ae0f` and
  `b79a20f`, change only `docs/`. The work tree also holds another record's uncommitted files (0090's pair and its `docs/README.md`
  rows), which this pass did not touch. go-shared pinned at `f415f1c` (step 1). Built phases: none, so `--built ''`.
  * Step 0's symbol mode is step 2's g10 run: exit 0; the first line `check_claims.py: go-shared f415f1c`, with no `dirty` (go-shared
    C73); the MADR 54 of 88 cites pass, 0 skipped, 34 `OTHER`; the PLAN 18 of 21 pass, 3 skipped (`CheckBudget`, built in P1;
    `Config.MaxToolCalls` and `canNest`, built in P6), 0 `OTHER`; no `FAIL` line. The 34 `OTHER` lines are 23 distinct cites of
    acp-go-sdk2 and go-llmprovider-sdk; each was checked by reading (S7) at the pinned `v1.38.0` and `v1.35.2` sources: all 23 are
    declared in the file named (a read-only script over the module cache, seen first to fail on two made-up names).
  * Step 0's Files mode is step 2's three-symbol run below. P0 changes no Go symbol, so it has no Files run of its own.
* **Built.** Records only, all in P0's Files list: this PLAN (status `in-progress`, a dated note at its head, the go-shared pin's
  dated note, this entry) and `docs/README.md` (the 0089 PLAN row's status). The MADR is unchanged.
* **Rows.**
  * **MR15 (its P0 half), step 1.** Amendment R's status line, go-shared `docs/decisions/0004-MADR-house-the-plant-tool.md` line 20 at
    `f415f1c`: "Amendment R (2026-12-17) is accepted, 2026-12-17, under the owner's ruling "Fix these, my check, then accept
    (Recommended)"", its four earlier status sentences struck through. It reads accepted, so the pin went ahead: `f415f1c`, go-shared's
    P3d, the first commit holding both modes, local only (the pin's dated note says why). go-shared's tree was clean there; only its
    ignored files were present. `python3 <go-shared>/scripts/check_claims.py --self-test`, run from go-shared at `f415f1c` through
    `run-heavy` on this macOS machine with git, go and gopls v0.23.0 on `PATH`: exit 0, "self-test: 168 checks, 168 passed, 0 failed"
    over 296 case runs, 257 s (`step1-self-test.log`).
  * **S1, S2, MR11, step 2.** g7 passed before any edit (below). g10 with `--built ''`: exit 0, as under Base.
  * **S3, step 2.** The Files mode, with gopls v0.23.0:
    `--files --symbol acpserver/minion.go:linkFor --against <this PLAN> --phase P3`: exit 0; files `acpserver/minion.go`,
    `acpserver/minion_0076_test.go`, `acpserver/minionbg.go`, `acpserver/minionbg5_0076_test.go` and `acpserver/minionsession.go`;
    "files: 5 files from 1 symbols, 0 not in P3's Files list". `--symbol acpserver/minion.go:takeMinions --symbol
    acpserver/peer.go:refuseMinion --against <this PLAN> --phase P4`: exit 0; files `acpserver/agent.go`, `acpserver/minion.go`,
    `acpserver/modes.go` and `acpserver/peer.go`; "files: 4 files from 2 symbols, 0 not in P4's Files list". go-shared's review of
    P3d left a follow-up: a bare name also matches a method of any type of that name, so a symbol that shares its name with a method
    could miss callers. These three names were checked unaffected, and a text search of `acpserver` for calls of the three names
    finds the same seven files, so neither result is short.
  * **S7, MR9, step 3.** Two scratch copies of the MADR, each beside a copy of this PLAN, in a scratch directory outside every work
    tree (`git rev-parse` there: "not a git repository"); each run
    `--symbols --built P0 --deleted-at 5cc4f77 --repo self=<the gobble-cli checkout>` over both copies. (a) The Defects table's two
    `runBatch` cites (D1 and D5) moved below the `938fd19` region's end: exit 1, one `FAIL` line, "FAIL
    0089-MADR-minions-as-in-process-tasks-projected-over-acp.md: agent/agent.go runBatch (line 168): no symbol runBatch in agent in
    self's working tree" (both cites stand on that one line, and the mode counts them as one: 87 cites, not 88). (b) `CheckBudget`
    taken out of the names table and cited with its file outside a region: exit 1, "FAIL
    0089-MADR-minions-as-in-process-tasks-projected-over-acp.md: subagent/budget.go CheckBudget (line 168): no symbol CheckBudget in
    subagent in self's working tree", and also "FAIL 0089-PLAN-minions-as-in-process-tasks-projected-over-acp.md: subagent/budget.go
    CheckBudget (line 321): no symbol CheckBudget in subagent in self's working tree": the PLAN's cite, a `SKIP` while the names table
    holds the name, fails with it. A control copy, unplanted, in the same place with the same flags: exit 0. Both plants failed as
    step 3 requires (`step3-a.log`, `step3-b.log`, `step3-control.log`).
  * **PR1 to PR5, step 4.** On a scratch clone of gobble-cli at `5cc4f77` (detached), never in the tree; the probe files exist only
    there.
    * **PR1** (a test in package `jsonl`, `pr1.log`). A written log: after `fileLog.Close`, `fileLog.Append` returned nil and wrote its
      line (2 lines, then 3), through a file it opened again without the writer lock: a second taker's `TryLock` of the lock file
      succeeded at once, a second store's `Store.Open` succeeded, and the closed log then appended once more beside that open writer
      (4 lines). An unwritten log: `Close` left no file; a later `Append` of a user message returned nil and created the file again
      (3 lines) with a fresh writer lock, held until `Close` is called a second time. PR1's reading holds: a close does not seal the log, so E9's seal is
      required.
    * **PR2** (`pr2.log`, `pr2-bodies.json`). Each built-in adapter of go-llmprovider-sdk `v1.35.2`, built by its `providers.New`, sent
      one closing call (a history with a tool call and its result, one tool, `ToolChoiceNone`, an output limit) through a transport
      that sent every request to a local test server; nothing left the machine. Claude, `/v1/messages`: tools sent, `tool_choice`
      `{"type":"none"}`. OpenAI, Grok and opencode Zen (`/v1/responses`), opencode Go, Kilo and Together (`/chat/completions`): tools
      sent, `tool_choice` `"none"`. Gemini (`/v1beta/interactions`): tools sent, `generation_config.tool_choice` `"none"`. Hugging
      Face and Ollama: no tools and no `tool_choice`. Kilo's model here took `tool_choice`, so its gated path was not reached; the
      adapter sets `NoToolChoice` per model, from whether the model takes `tool_choice`. No Bedrock adapter is among the ten. PR2's reading
      holds: H3's fallback is required.
    * **PR3** (`pr3.log`). The Files mode over `liveMCP`'s writers at `5cc4f77`, `--symbol` for `acpserver/mcp.go`'s `mcpTools`,
      `reportSchemas`, `mcpFor` and `startMCP`: exit 0, "files: 2 files from 4 symbols", `acpserver/agent.go` and
      `acpserver/mcp.go`. Their callers are `Agent.newSessionOn` (`mcpFor`) and `Agent.open` (`startMCP`), at a session's creation,
      and `Agent.turnTools` (`mcpTools`, which calls `reportSchemas`), in that session's turn; the shared `mcpclient.Manager` takes
      its mutex over `owners` and `tools` in `Manager.listed`. PR3's reading holds.
    * **PR4.** 0086-MADR at `5cc4f77` re-read: F3 (one prompt per session, 9 at the defaults), its Amendment F note on F3 (the premise
      changes when calls are batched), D17 (the cap of 64) and M5 (two open items from one session, "unreachable today"). At
      `5cc4f77` `agent/agent.go` `turn.runTools` runs a turn's calls one after another, so F3's premise holds. Under this record only
      `Starter` calls run together (P6) and a session's own permission decisions stay on its loop goroutine in call order, so F3's one
      prompt per session holds for its own calls, M5 stays unreachable for them, and D17's premise is unchanged; a minion's prompts
      are its own session's (spec) or root-tagged through the root's gate (fallback). PR4's reading holds. 0086's line cite of
      the agent file's lines 1036 to 1039 is stale at `5cc4f77`; that is for 0086's writer, under its follow-up here.
    * **PR5** (`pr5.log`; see Deviations). The CLI's own client path: `acpclient.Start` over a serve function and `acpclient.Conn.Close`,
      as `internal/cli` uses them. A background minion's turn called the read-only tool `hold`, which ignores its context, while the
      root's turn waited for the minion; `Conn.Close` was called with the tool held. From that call: 0 s, the agent's input ended
      (`EOF` at the serve function's reader); 2.5 s, the serve function's context cancelled ("agentproc: agent terminated"); 5.0 s, the
      client's prompt failed ("session/prompt: input ended before a response"); 7.5 s, `Conn.Close` returned "agent: context deadline
      exceeded / agentproc: agent killed: agentproc: in-process agent abandoned", and the SDK's `ServeAgent` returned "the
      connection's handlers still run 5s after the context's end"; then `Agent.Close` waited for the deaf tool, which the probe
      released at 17.5 s, and the serve function returned 2 ms later. PR5's reading holds: the first step does not stop a deaf
      minion, and a wait that reads only its context outlasts the runner; `Conn.Close` returns an error (L21's red) and `Agent.Close`
      waits for the tool (D7). The probe's first run stopped in its own setup: with no permission handler on the client, the
      minion tool's permission request was never answered and the tool was never reached; the run above answers it `allow_once`.
  * **K2, step 5.** `git merge-base --is-ancestor 938fd19 main`: exit 1; `938fd19` is only on `wip/0076-p7-pass1`. 0076 R467:
    `git merge-base --is-ancestor 5cc4f77 b79a20f`: exit 0; `5cc4f77`, "feat(proctree): end tool process trees with a kill ladder"
    (0087 P1), is an ancestor of the base.
  * **K1.** g7's `check_records.py --check-all`, exit 0, below. **K8, S4, S6**: orders and rules, nothing to run.
* **Plants.** None of P0's own (its rows' plants are go-shared's, and step 3's two, above).
* **Gates.**
  * g7, this macOS machine: `python3 scripts/check_records.py --check-all` before any edit, exit 0 (`g7-check-records-pre.log`), and
    after this entry, exit 0 (`g7-check-records-post.log`); `make markdownlint` after it, exit 0, "Linting: 67 files", "0 issues in
    0 files" (`g7-markdownlint.log`); this PLAN linted on scratch copies with the record excludes removed, `HEAD` against the edited
    file: 89 findings before, 116 after, all MD004 (the `*` list markers the records and this template use); the new ones are
    this entry's own list lines, no new rule (`lint-plan/`). `docs/README.md` is linted by `make markdownlint` itself.
  * g10, this macOS machine through `run-heavy`: exit 0 at the base (`g10.log`), and again over the edited records, exit 0, first line
    `check_claims.py: go-shared f415f1c`, the MADR 54 of 88 pass, 0 skipped, 34 `OTHER`, this PLAN 19 of 22 pass, 3 skipped, 0
    `OTHER`: this entry adds one cite, which passes (`g10-post.log`).
  * g9, this macOS machine: `python3 ~/.global-git-hooks/github-disclosure.py redact`, the dry run, exit 0, "redact: would edit 0
    file(s), 0 path(s) need a rename by hand; nothing renamed, staged or committed" (`g9.log`).
* **Deviations.**
  * *(2026-12-21, PR5's method.)* Step 4 names "`gobble -p` with a minion whose tool ignores its context". At `5cc4f77` no build of
    `gobble` can start a minion: the minion tool is offered only when `Agent.offerMinions` is set, which only tests set (0076 R341;
    `Agent.withMinionTool`). So the probe ran the CLI's own client path in a test on the scratch clone: `acpclient.Start` and
    `acpclient.Conn.Close`, as `internal/cli` calls them, over a serve function that is `Serve`'s body with one added line setting
    `offerMinions`. The timeline above is that run's. Resolution: ~~open, for the owner (the hand-back names the options)~~ *ruled
    2026-12-21, owner verbatim "Accept client-path probe (Recommended)": the client-path run is PR5's evidence; P0 exits.* No file was
    added to scope.
* **Not done.** `code-reviewer` on the staged diff: nothing is staged by this pass; the coordinator stages, reviews and commits. No
  test, plant or Go file of gobble-cli changed.
* **Docs rows.** `docs/README.md` — fixed (the 0089 PLAN row's status).
* **Review.** Not run by this pass (above).

### P1, pass 1 (2026-12-21)

The owner, 2026-12-21: **"resume and focus on: 0089 P0/P5 and 0087 P2–P4 in gobble-cli"**. Built and gated on this macOS machine
under the owner's ruling of 2026-12-20 (a phase gates on one host; the three-host, Linux and Windows-native runs come once before a
push); every run the rules call heavy went through `run-heavy` there. Logs are in the session's scratch directory, written here as
`<scratch>/gobble-0089-p1/`.

* **Base.** gobble-cli `main` at `a55786d` (P0's record commit; its code is `5cc4f77`'s, as P0's entry shows). The work tree also
  holds 0090's uncommitted pair and its `docs/README.md` rows, which this pass did not touch. go-shared at `f415f1c`. Built phases:
  P0, so `--built P0`.
  * Step 0's symbol mode: exit 0, first line `check_claims.py: go-shared f415f1c`; the MADR 54 of 88 cites pass, 0 skipped, 34
    `OTHER` (the 23 distinct acp-go-sdk2 and go-llmprovider-sdk cites P0 read); this PLAN 19 of 22 pass, 3 skipped (`CheckBudget`,
    built in P1; `Config.MaxToolCalls` and `canNest`, built in P6), 0 `OTHER`; no `FAIL` line (`step0-g10.log`).
  * Step 0's Files mode, gopls v0.23.0, over the symbols P1 was read to change: `subagent/pool.go`'s `Tree`, `NewTree`, `For`,
    `Admit`, `Release`, `Place`, `Abandon` and `waiters`, and `subagent/spec.go:Runner`: exit 1, "files: 8 files from 9 symbols, 2
    not in P1's Files list", the two `FAIL` lines naming `subagent/run_0076_test.go` and `subagent/tool.go`, each "(from
    subagent/spec.go:Runner)" (`step0-files.log`). This pass changes no part of `Runner` (Deviations, the first). Over the eight
    symbols it changes: exit 0, files `acpserver/minion.go`, `acpserver/minionbg.go`, `acpserver/minionentries_0076_test.go`,
    `subagent/pool.go` and `subagent/pool_test.go`, "files: 5 files from 8 symbols, 0 not in P1's Files list"
    (`step0-files-norunner.log`). The new names have no referrers at the base.
  * The Files block's cites, read at the base: `acpserver/minion.go` `minionLink.pools` and `linkFor` (its `subagent.NewTree`),
    `acpserver/minionbg.go` `minionRunner.startBackground` and `runBackground` (each `l.pools.For`), `subagent/pool_test.go`
    `TestTree_0076`, and `acpserver/minionentries_0076_test.go`'s `l.pools.For`, which the rename keeps. Each holds.
* **Built.** In P1's Files list:
  * `subagent/state.go` (new): `State`, `Cause`, `Input`; `Next`, a table of the machine's cells, an input a state does not take
    being an error naming both; `StopSignal` with `Close`, `Stopped`, `Cause` and `Freeze`, its channel made on first use, so the
    zero value is an open signal.
  * `subagent/tree.go` (new): `Spend`, `Admission`, `Written`, `Node`, `Tree`, `Guard` with `Commit` and `Drop`, `Tree.Admit`,
    `Tree.Stop`, `Tree.Shutdown`, `Tree.BeginTurn`, `Tree.EndTurn` and `Tree.Wait`. The drain hook starts with a `go` statement after
    `Tree.mu` is released; the hooks `afterAdmit`, `beforeCommit`, `afterCommit` and `onDrain` run with `Tree.mu` free, and `onStop`
    runs under it as a recorder of each signal `Stop` and `Shutdown` reach, with the cause given and whether that call closed it.
  * `subagent/budget.go` (new): the branch's `CheckBudget`, its text unchanged (`git show 938fd19:subagent/budget.go`); called from
    `Tree.Admit` with the ended runs' roll-ups and the live nodes' spend. `refuseStart`'s depth check is `Tree.Admit`'s, with its
    text.
  * `subagent/pool.go`: `Tree` renamed `Levels`, `NewTree` renamed `NewLevels`; RS7's held places (`Pool.AdmitHeld`, `Place.Ready`;
    `Pool.Admit` and `Pool.Release` pass over held places; `Place.Abandon` gives one back).
  * `subagent/doc.go`: the package comment (the docs step).
  * `acpserver/minion.go`: `minionLink.pools`' type and `linkFor`'s `subagent.NewLevels`, the rename only. `acpserver/minionbg.go`
    compiles unchanged: its `l.pools.For` is kept by the rename.
  * Tests: `subagent/state_0089_test.go`, `subagent/tree_0089_test.go`, `subagent/budget_0089_test.go` and
    `subagent/pool_0089_test.go` (new); `subagent/pool_test.go` (`TestTree_0076` calls `NewLevels`).
  * Not changed: `subagent/spec.go` (Deviations, the first).
  * Outside the Files list, as P1's docs row: `docs/architecture.md`'s `subagent` row.
* **Rows.** Every P1 test is of a new name: at the base the package's tests do not compile (`red-at-base-all.log`), and each takes
  its assertion's red from its plant (Plants). Quoted from the base: `subagent/state_0089_test.go:11:14: undefined: Next`;
  `subagent/tree_0089_test.go:24:9: undefined: newTree`; `subagent/tree_0089_test.go:127:9: undefined: StopSignal`;
  `subagent/pool_0089_test.go:26:15: p.AdmitHeld undefined (type *Pool has no field or method AdmitHeld)`;
  `subagent/budget_0089_test.go:16:5: tr.spend undefined (type *Tree has no field or method spend)`;
  `subagent/pool_test.go:249:10: undefined: NewLevels`. Green after, every leg (`green-rows-v.log`: 64 passes with the carried pool
  tests, 0 failures; `go test ./subagent/` again green after the lint fixes, `green-subagent-2.log`):
  * RS6, MR12, MR13: `TestNext_0089/awaiting_predecessor`.
  * RS7, MR13: `TestPool_0089/held_place` (`admit_skips_held`, `release_skips_held`, `ready_takes_free_slot`,
    `held_counts_toward_queue` with every slot of the level taken first, `abandon_held`); `TestAdmit_0089/with_predecessor`.
  * B32, MR14: `TestStopSignal_0089` (`first_close_wins`, `ranked_cause`, `frozen_at_ending`, `cascade_to_children`,
    `root_stop_closes_turn`, `shutdown_closes_first`, `begin_turn_after_shutdown`).
  * A17 and MR5 `TestAdmit_0089/drop_after_commit_noop`; A1 `…/slot_free`; A2 `…/queued`; A3 `…/queue_full_refused`; A5
    `…/depth_refused`; A6 `…/budget_refused`; A7 `…/closing_refused`; A8 `…/parent_stopping_refused`; A14 `…/concurrent_parents`
    (50 starts at once from the root and four depth-1 parents over full queues, the count invariant at every hook and at the end);
    H9 `…/budget_concurrent`.
  * B1 `TestNext_0089/queued_slot`; B2 `…/queued_cancel`; B3 `…/opening_ok`; B12 `…/running_cancel`; B16 `…/ending_joins`; B21
    `…/cause_precedence`.
  * L4: `TestTree_0089/shutdown_fence` (200 races of one admitter against `Shutdown` per run). W3 and MR15:
    `TestTree_0089/hooks_table` (each of `afterAdmit`, `beforeCommit` and `afterCommit` × `Stop`, `Shutdown` and a second
    `Shutdown`, run from inside the hook; `on_stop`; `drain_off_lock`, the drain hook started by the first `Shutdown` and by the
    last owner's end, under `testing/synctest`).
  * One leg beyond P1's table: `TestTree_0089/wait_abandons`, tagged `[L5]`, the core of `Tree.Wait` (two closers past one
    deadline: the node not done abandoned, `abandon` closed once). L5's own test stays P5's.
  * S5: g4's leg on this macOS machine, below.
* **Plants.** Each applied on a scratch clone by go-shared's `plant.py` at `f415f1c`, never in the tree, as a command plant running
  only its row's own test (`go test -run '<its leg>'`), caught when that test fails with its row's tag (S4); the edits are in
  `make_plants.py`. Final run, after every test and code change of this pass: 27 run, 27 caught (`g11-plants-final.log`); PLL4 from
  the first run, its plant and test unchanged since (`g11-plants-own.log`):
  * PLRS6a (RS6): `state_0089_test.go:61: [RS6] Next(AwaitingPredecessor, SlotGranted) = Opening, want an error`
  * PLRS7a (RS7): `pool_0089_test.go:62: [RS7] Release handed its slot to the held place ahead of the waiter`
  * PLRS7b (RS7): `tree_0089_test.go:412: [RS7] the replacement is Admitted, want AwaitingPredecessor`
  * PLB32a (B32): `tree_0089_test.go:252: [B32] after Stop of d1: d2's signal closed false, cause none, want closed with user`
  * PLB32b (B32): `tree_0089_test.go:295: [B32] a context ended before Shutdown closed every signal: [the tree's at root m1's at root m2's at root the tree's at m1 m1's at m1 m2's at m1 the tree's at m2 m1's at m2 m2's at m2]`
  * PLB32c (B32): `tree_0089_test.go:215: [B32] BeginTurn on a closing tree returned an open signal`
  * PLA17a (A17): `tree_0089_test.go:399: [A17] Drop after Commit closed the run's done`
  * PLA1 (A1): `tree_0089_test.go:318: [A1] the admitted m1 is not registered before Commit`
  * PLA2 (A2): `tree_0089_test.go:338: [A2] m2 with every slot taken is Admitted, want Queued`
  * PLA3 (A3): `tree_0089_test.go:348: [A3] Admit({Parent: ID:m3 Depth:1 Predecessor:}) admitted, want "Minion limit reached: 1 running and 1 waiting at this level. Use the reports you have, wait for one, or do the task yourself."`
  * PLA5 (A5): `tree_0089_test.go:358: [A5] Admit({Parent:m1 ID:c1 Depth:2 Predecessor:}) admitted, want "Minion depth limit reached. Do the task yourself."`
  * PLA6 (A6): `budget_0089_test.go:19: [A6] Admit({Parent: ID:m3 Depth:1 Predecessor:}) admitted, want "Minion budget ($1.00) reached: this session's minions have cost $1.00. Do the task yourself."`
  * PLA7 (A7): `tree_0089_test.go:369: [A7] Admit({Parent: ID:m1 Depth:1 Predecessor:}) admitted, want "The session is closing; no minion can start."`
  * PLA8 (A8): `tree_0089_test.go:379: [A8] Admit({Parent:m1 ID:c1 Depth:2 Predecessor:}) admitted, want "This minion is stopping; it cannot start minions."`
  * PLA14 (A14): `tree_0089_test.go:491: [A14] afterAdmit k15: level 2 has 9 nodes, its pool 4 running and 4 queued`
  * PLH9 (H9): `WARNING: DATA RACE`
  * PLB1 (B1): `state_0089_test.go:41: [B1] Next(Queued, SlotGranted) = Running, want Opening`
  * PLB2 (B2): `state_0089_test.go:44: [B2] Next(Queued, Cancelled) = Opening, want Ending`
  * PLB3 (B3): `state_0089_test.go:47: [B3] Next(Opening, Opened) = Opening, want Running`
  * PLB12 (B12): `state_0089_test.go:50: [B12] Next(Running, Cancelled) = Running, want Ending`
  * PLB16 (B16): `state_0089_test.go:55: [B16] Next(Ending, ChildrenJoined) = Ended, want Ending`
  * PLB21 (B21): `state_0089_test.go:96: [B21] turn then close: cause turn, want close`
  * PLW3b (W3): `tree_0089_test.go:599: [W3] hook after_admit ran with Tree.mu held`
  * PLW3c (W3): `tree_0089_test.go:599: [W3] hook before_commit ran with Tree.mu held`
  * PLW3d (W3): `tree_0089_test.go:599: [W3] hook after_commit ran with Tree.mu held`
  * PLW3e (W3): `tree_0089_test.go:664: [W3] closes per signal at onStop = map[m1:3 m2:3 root:2], want m1, m2 and the root's turn once each`
  * PLW3a (W3): `tree_0089_test.go:719: [W3] [MR15] the starter has not returned while onDrain holds`
  * **PLL4 not caught** ("closing set after the snapshot": `Shutdown` takes its snapshot in one section of `Tree.mu` and sets
    `closing` in a second): "FAIL PLL4 [L4]: nothing failed". See Deviations, the second.
  * Other failures, from the same plants run over the whole package (`g11-plants-pkg.log`; `plant.py`'s stricter judgement names
    the first failure of another row): PLB32a also fails W3's `on_stop`; PLA1 A14's; PLA3 RS7's `held_counts_toward_queue`; PLA6
    H9's; PLA7 L4's; PLA14 A3's; PLB21 B32's `ranked_cause`; PLL4 W3's `drain_off_lock/first_shutdown`, whose drain hook never
    starts; PLW3b, PLW3c and PLW3d time out in A14's hooks, which take `Tree.mu`. PLB3's listed failure was an untagged
    `t.Fatal(err)` in A8's leg, since tagged `[A8]`.
* **Gates.**
  * g1, this macOS machine through `run-heavy`: `go test -count=1 ./subagent/ ./acpserver/`, exit 0 (`g1.log`); `./subagent/` again
    after the lint fixes, exit 0 (`green-subagent-2.log`; the fixes change no exported name `acpserver` uses).
  * g2, this macOS machine: `run-heavy -- make pre-add-check FILES="<the 11 Go files>"`: first exit 2 on four findings, none needing
    a suppression (`g2.log`: revive's confusing-naming of `Tree.admit` beside `Tree.Admit`, the doc comments of `Tree.Stop` and
    `Tree.Shutdown` not opening with their names, unparam on `Tree.move`'s unused result); fixed (`admit` renamed `register`, the
    two comments reworded, `move` returning only its error); then exit 0, "go-precheck: 11 file(s) clean (gofmt, golangci-lint,
    govulncheck)", "No vulnerabilities found." (`g2-rerun.log`).
  * g4, this macOS machine through `run-heavy`: `env CGO_ENABLED=1 GOMAXPROCS=2 go test -race -count=50 -run
    'TestNext_0089|TestStopSignal_0089|TestAdmit_0089|TestTree_0089|TestPool_0089|TestPool_0076|TestPoolAdmit_0076|TestTree_0076'
    ./subagent/`, exit 0 (`g4-mac-race.log`). The Linux leg and `make race` wait for the pre-push host run (the owner's ruling of
    2026-12-20).
  * g7, this macOS machine: `python3 scripts/check_records.py --check-all` after this entry, exit 0 (`g7-check-records.log`); `make
    markdownlint`, exit 0, "Linting: 67 files", "0 issues in 0 files" (`g7-markdownlint.log`); this PLAN linted on scratch copies
    with the record excludes removed, `HEAD` against the edited file: 116 findings before, 186 after, the 70 new all MD004 (the `*`
    list markers the records and this template use), no new rule (`lint-plan/`, `lint-plan.log`). `docs/README.md` is linted by
    `make markdownlint` itself.
  * g10, this macOS machine through `run-heavy`, over the edited records with `--built P0,P1`: exit 0, first line `check_claims.py: go-shared f415f1c`, the MADR 54 of
    88 pass, 0 skipped, 34 `OTHER`, this PLAN 23 of 25 pass, 2 skipped (`Config.MaxToolCalls` and `canNest`, P6), 0 `OTHER`:
    `CheckBudget`, skipped at step 0, now passes at the working tree (`g10.log`).
  * g11: above.
  * g13, this macOS machine through `run-heavy`: `make archtest check-acpext-deps`, exit 0, `internal/archtest`'s
    test "ok", "check-acpext-deps: ok" (`g13.log`).
  * g15: not run by this pass (Not done). g16: not run, by the owner's ruling of 2026-12-20; the Windows laptop's suite comes in the
    pre-push host run.
* **Deviations.**
  * *(2026-12-21, step 0's Files mode and `Runner`.)* P1's Files list names `subagent/spec.go` for "`Runner`'s doc comment", and
    the MADR's "What happens to the built code" says that comment "loses R408". Run with `subagent/spec.go:Runner`, the Files mode
    gives two `FAIL` lines, `subagent/run_0076_test.go` and `subagent/tool.go`, which name the interface; a doc comment's change
    needs neither to change. And the comment's two claims, that `acpserver` runs minions over an in-process ACP connection and that
    a background run's context is its parent turn's (R408), stay true until P3 deletes the link and P5 the claims, so this pass
    left `subagent/spec.go` unchanged and `Runner` is not among the symbols it changes. Resolution: ~~open, for the owner~~ *ruled
    2026-12-21, owner verbatim "Move spec.go to P5 (Recommended)" (the MADR's BR2): `subagent/spec.go` leaves P1's Files and joins
    P5's.*
  * *(2026-12-21, PLL4 not caught by L4's core test.)* In the core `closing` and the snapshot are set under one lock, so the plant
    must split `Shutdown` into two sections of `Tree.mu`; the window between them is a few instructions with no hook of P1's inside
    it, and `Shutdown` takes the lock again before the admitter it woke can run. `TestTree_0089/shutdown_fence`, 200 races per
    run, did not fail: "FAIL PLL4 [L4]: nothing failed". The test is unchanged since: no deterministic leg of the core can hold an
    `Admit` inside that window without a hook in `Shutdown` that would itself release the lock. A diagnostic plant, not one of
    P1's, `PLL4x` (`Admit` reading `closing` before it takes `Tree.mu`, the race L4's row names for A7's pass-1 plant), was caught
    by the same leg under `-race`: "CAUGHT PLL4x [L4]: WARNING: DATA RACE" (`plants-diag.log`). Resolution: ~~open, for the owner~~
    *ruled 2026-12-21, owner verbatim "Stand-in now, PLL4 in P5 (Recommended)" (the MADR's BR1): PLL4x is P1's L4 plant, PLL4 is
    P5's.*
  * *(2026-12-21, names the core needs that the names table lacks.)* P1 builds every name of the table's P1 row. The core also needs
    the owner's steps, which have no row: the node's state moves (`move`), its end (`end`: place, removal, context, `done`, the drain
    hook), its spend (`spend`), the tree's constructor (`newTree`, since the table deletes `NewTree` in P1) and the hooks
    (`treeHooks`). Exporting them would add names this PLAN does not name (a stop), so they are unexported and used by the core's
    tests; P3 and P4, whose run goroutine lives in `acpserver`, need exported forms, and `acpserver`'s tests need the hooks.
    Likewise P1's Files note "queued counts exported" names no symbol, so none is exported (P6's `Queued` progress needs one). Two
    smaller points: `Node.written` (B30) is not added yet, since an unexported field with no reader fails the `unused` lint, and it
    lands with the owner's writes in P3; and `Next(Running, Cancelled)` is `Ending`, the cell B12's core leg needs, which "The run
    state machine" table does not list (it gives `Running` only `TurnReturned` and `Panicked`). Resolution: ~~open, for the owner~~
    *ruled 2026-12-21, owner verbatim "Export them now" (the MADR's BR3): the names table gains the owner-side API and
    `Pool.Waiters`, the machine table the cell, and P1 pass 2 exports them.*
  * *(2026-12-21, a hook leg that hung, fixed in the pass.)* The first plants run did not catch PLW3b, PLW3c and PLW3d: "want '[W3]'
    not in the output". With a hook under `Tree.mu` the leg rightly skipped its action, then waited for a drain that action would
    have started, so the run hit its 120 s timeout and the test binary dropped the leg's buffered `[W3]` lines. The leg now stops
    with `t.Fatalf` when the action did not run; re-run, all three caught (`g11-plants-own-w3-rerun.log`), and again in the final
    run. No assertion was loosened.
* **Not done.** `code-reviewer` (g15) on the staged diff: nothing is staged by this pass; the coordinator stages, reviews and
  commits. g16, g4's Linux leg and `make race`: the pre-push host run. `subagent/spec.go`'s `Runner` comment (Deviations).
* **Docs rows.** `subagent/doc.go` — fixed (the package comment names the lifecycle core, not yet wired, and `Levels`);
  `docs/architecture.md` — fixed (the `subagent` row: held places, `Levels`, the core); `subagent/spec.go` — open: `Runner`'s
  comment describes the link and R408, true until P3 and P5; `docs/README.md` — fixed (the 0089 PLAN row).
* **Review.** Not run by this pass (above).

### P1, pass 2 (2026-12-21)

The owner's rulings of 2026-12-21 on pass 1's three deviations, quoted: **"Stand-in now, PLL4 in P5 (Recommended)"**, **"Move spec.go
to P5 (Recommended)"** and **"Export them now"**. Each was written into the records before any code (the MADR's rows BR1 to BR3, its
dated notes on L4's plant cell, the names table and "The run state machine"; this PLAN's dated note at its head, P1's and P5's Files,
Rows and tables, and pass 1's three deviations marked ruled). Built and gated on this macOS machine under the owner's ruling of
2026-12-20 (a phase gates on one host); every run the rules call heavy went through `run-heavy` there. Logs are in the session's
scratch directory, written here as `<scratch>/gobble-0089-p1b/`.

* **Base.** gobble-cli `main` at `a55786d`, with pass 1's work uncommitted in the tree, kept; 0090's uncommitted pair and its
  `docs/README.md` rows untouched. go-shared at `f415f1c`. Built phases: P0 (P1's last pass had not passed its exit), so `--built P0`.
  * Step 0's symbol mode, over the amended records: exit 0, first line `check_claims.py: go-shared f415f1c`; the MADR 55 of 89 cites
    pass, 0 skipped, 34 `OTHER` (BR2's cite of `subagent/spec.go` `Runner` is the one new cite, and passes); this PLAN 22 of 25 pass,
    3 skipped (`CheckBudget`, built in P1; `Config.MaxToolCalls` and `canNest`, P6), 0 `OTHER`; no `FAIL` line (`step0-g10.log`).
  * Step 0's Files mode, gopls v0.23.0, over the symbols this pass changes, `subagent/tree.go`'s `NewRunTree`, `TreeConfig`, `Hooks`,
    `Move`, `End` and `SetSpent` and `subagent/pool.go`'s `Waiters`: exit 0, files `subagent/budget_0089_test.go`,
    `subagent/pool.go`, `subagent/pool_test.go`, `subagent/tree.go` and `subagent/tree_0089_test.go`, "files: 5 files from 7
    symbols, 0 not in P1's Files list" (`step0-files.log`). `Runner` is no longer P1's (BR2).
* **Built.** In P1's Files list:
  * `subagent/tree.go`: BR3's exports, and no other name: `treeConfig` is `TreeConfig`, with a field `Hooks`; `treeHooks` is `Hooks`,
    its fields `AfterAdmit`, `BeforeCommit`, `AfterCommit`, `OnStop` and `OnDrain`; `newTree` is `NewRunTree`, which takes the hooks
    from its config; `move`, `end` and `spend` are `Tree.Move`, `Tree.End` and `Tree.SetSpent`. Behaviour unchanged.
  * `subagent/pool.go`: `waiters` is `Pool.Waiters`, the queued count, held places included.
  * `subagent/doc.go`: the package comment names the owner's API (the docs step).
  * Tests: `subagent/tree_0089_test.go` gains `TestTreeAPI_0089`; it, `subagent/budget_0089_test.go` and `subagent/pool_test.go` call
    the exported names (a rename of their calls, by `rename_tests.py`; no assertion changed).
  * Not changed: `subagent/spec.go` (BR2: P5's), `subagent/state.go`, `acpserver/minion.go` (pass 1's rename stands).
  * Outside the Files list, as P1's docs row: `docs/architecture.md`'s `subagent` row.
* **Rows.** Red first for the new names, a compile red as in pass 1: `TestTreeAPI_0089` was written before the exports and failed to
  build, "`subagent/tree_0089_test.go:751:8: undefined: NewRunTree`", "`subagent/tree_0089_test.go:753:13: undefined: Hooks`",
  "`subagent/tree_0089_test.go:888:12: p.Waiters undefined (type *Pool has no field or method Waiters, but does have method waiters)`"
  (`red-api.log`); each leg's assertion red is its plant's (Plants). Green after, every P1 leg (`green-rows-v.log`: 70 passes, pass
  1's 64 with the carried pool tests and `TestTreeAPI_0089`'s 6, 0 failures):
  * Every row of pass 1, unchanged: RS6, MR12, MR13, RS7, B32, MR14, A17, MR5, A1, A2, A3, A5, A6, A7, A8, A14, H9, B1, B2, B3, B12,
    B16, B21, L4, W3, MR15, the `[L5]` leg `wait_abandons`.
  * BR1: L4's `TestTree_0089/shutdown_fence`, with the stand-in PLL4x (Plants).
  * BR3: `TestTreeAPI_0089` (`constructor`, `move`, `end`, `set_spent`, `pool_waiters`); B12's `TestNext_0089/running_cancel` holds the
    machine's new cell.
  * S5: g4, below.
* **Plants.** Applied by go-shared's `plant.py` at `f415f1c` on scratch clones, never in the tree, as command plants running only their
  row's own test, caught when it fails with the row's tag (S4); edits in `make_plants.py`; pass 1's hook plants' anchors follow BR3's
  names. 33 run, 33 caught (`g11-plants-own.log`). Pass 1's 27, each caught again with the same line (shifted by two lines in
  `tree_0089_test.go` for the new imports): PLRS6a, PLRS7a, PLRS7b, PLB32a, PLB32b, PLB32c, PLA17a, PLA1, PLA2, PLA3, PLA5, PLA6, PLA7,
  PLA8, PLA14 ("afterAdmit k36: level 2 has 10 nodes, its pool 4 running and 4 queued"), PLH9 ("WARNING: DATA RACE"), PLB1, PLB2,
  PLB3, PLB12, PLB16, PLB21, PLW3b, PLW3c, PLW3d, PLW3e, PLW3a. New:
  * PLL4x (L4, BR1's stand-in): `CAUGHT PLL4x [L4]: WARNING: DATA RACE`, under `-race` with `GOMAXPROCS=2`.
  * PLBR3a (BR3): `tree_0089_test.go:767: [BR3] Hooks.AfterAdmit saw [], want [m1 m2]`
  * PLBR3b (BR3): `tree_0089_test.go:819: [BR3] the signal was not frozen at Ending's entry: cause exit after a later Shutdown, want user`
  * PLBR3c (BR3): `tree_0089_test.go:852: [BR3] after End m1 is still in the tree`
  * PLBR3d (BR3): `tree_0089_test.go:873: [BR3] with m1's spend set to $0.50 of $1.00, Admit refused: Minion budget ($1.00) reached: this session's minions have cost $1.10. Do the task yourself.`
  * PLBR3e (BR3): `tree_0089_test.go:894: [BR3] with a waiter and a held place queued, Waiters = 1, want 2`
  * PLL4 is no longer P1's (BR1); it is P5's, on `TestMinionClose_0089/spawn_races_close`.
  * Other failures, from the 31 plants not under `-race` run over the whole package (`g11-plants-pkg.log`; `plant.py`'s stricter
    judgement names the first failure of another row, 13 judged caught there, 18 not): PLB32a fails W3's `on_stop`; PLA1 A14's; PLA2
    BR3's `constructor`; PLA3 RS7's `held_counts_toward_queue`; PLA5 BR3's `constructor`; PLA6 H9's; PLA7 L4's; PLA14 A3's; PLB2 BR3's
    `constructor` (its end refused from `Opening`); PLB3 A8's; PLB12 BR3's `move`; PLB21 B32's `ranked_cause`; PLBR3b B32's
    `frozen_at_ending`; PLBR3d A6's; PLW3b, PLW3c and PLW3d time out in A14's hooks, which take `Tree.mu`, as in pass 1; PLBR3c times
    out in `TestTree_0089`, whose hook legs wait for a drain that a node left in the tree never starts.
* **Gates.**
  * g1, this macOS machine through `run-heavy`: `go test -count=1 ./subagent/ ./acpserver/`, exit 0 (`g1.log`).
  * g2, this macOS machine: `run-heavy -- make pre-add-check FILES="<the 11 Go files>"`, exit 0, "go-precheck: 11 file(s) clean
    (gofmt, golangci-lint, govulncheck)", "No vulnerabilities found." (`g2.log`).
  * g4, this macOS machine through `run-heavy`: `env CGO_ENABLED=1 GOMAXPROCS=2 go test -race -count=50 -run
    'TestNext_0089|TestStopSignal_0089|TestAdmit_0089|TestTree_0089|TestPool_0089|TestTreeAPI_0089|TestPool_0076|TestPoolAdmit_0076|TestTree_0076'
    ./subagent/`, exit 0 (`g4-mac-race.log`). The Linux leg and `make race` wait for the pre-push host run (the owner's ruling of
    2026-12-20).
  * g7, this macOS machine: `python3 scripts/check_records.py --check-all`, exit 0 (`g7-check-records.log`); `make markdownlint`,
    exit 0, "Linting: 67 files", "0 issues in 0 files" (`g7-markdownlint.log`); both records linted on scratch copies with the record
    excludes removed, `HEAD` against the edited files (`lint_records.py`, whose parser was first seen to read no finding from this
    markdownlint's output and now stops with a `FAIL` line when it parses none): 205 findings before, 313 after, the 108 new all MD004
    (the `*` list markers the records use; pass 1's and this pass's lines together, since `HEAD` holds neither), no new rule
    (`lint-records.log`). `docs/README.md` is linted by `make markdownlint` itself.
  * g10, this macOS machine through `run-heavy`, over the amended records with `--built P0,P1`: exit 0, first line `check_claims.py:
    go-shared f415f1c`, the MADR 55 of 89 pass, 0 skipped, 34 `OTHER`, this PLAN 23 of 25 pass, 2 skipped (`Config.MaxToolCalls` and
    `canNest`, P6), 0 `OTHER` (`g10.log`); again after this entry was written, exit 0, the MADR as before, this PLAN 24 of 26 pass, 2
    skipped, 0 `OTHER`: this entry's cite of `subagent/spec.go` `Runner` passes (`g10-final.log`).
  * g11: above.
  * g13, this macOS machine through `run-heavy`: `make archtest check-acpext-deps`, exit 0, `internal/archtest` "ok",
    "check-acpext-deps: ok" (`g13.log`).
  * g15: not run by this pass (Not done). g16: not run, by the owner's ruling of 2026-12-20.
* **Deviations.** None in this pass. The three of pass 1 are ruled (their entries above, and the MADR's BR1 to BR3).
* **Not done.** `code-reviewer` (g15) on the staged diff: nothing is staged by this pass; the coordinator stages, reviews and commits.
  g16, g4's Linux leg and `make race`: the pre-push host run. `Node.written` (B30): P3's, as recorded.
* **Docs rows.** `subagent/doc.go` — fixed (the owner's API named); `docs/architecture.md` — fixed (the `subagent` row: the owner's
  API and `Pool.Waiters`); `subagent/spec.go` — open: moved to P5 (BR2); `docs/README.md` — fixed (the 0089 MADR and PLAN rows).
* **Review.** Not run by this pass (above).

### P1, pass 3 (2026-12-21)

The `code-reviewer` pass (g15) over pass 2 found a blocker, an important finding, a design gap and three minor ones, each shown by a
probe on a scratch copy. The owner's rulings of 2026-12-21, quoted: **"Pass 3: blocker, Move, minors (Recommended)"**, **"Move
performs place effects (Recommended)"** and **"Refuse negative/NaN/Inf (Recommended)"**. Each was written into the records before any
code: the MADR's rows BR4 to BR9 (section "BR, continued"), dated notes on A6, B2, H9, BR3, "The run state machine" (its cells and a
paragraph after it), the `Tree` sketch's `rolled` and the names table, and a note at the MADR's head; this PLAN's dated note at its
head, P1's Rows line and table (A6's leg, BR4 to BR9). Logs are in the session's scratch directory, written here as
`<scratch>/gobble-0089-p1c/`. Built on this macOS machine; the heavy gates ran on this macOS machine through `run-heavy` until the
coordinator, at the owner's word, moved them to idle hosts through `run-on-host` (Gates names each run's host).

* **Base.** gobble-cli `main` at `a55786d`, with passes 1 and 2 uncommitted in the tree, kept; 0090's uncommitted pair and its
  `docs/README.md` rows untouched. go-shared at `f415f1c`. Built phases: P0, so `--built P0`.
  * Step 0's symbol mode, run before the records were amended: exit 0, first line `check_claims.py: go-shared f415f1c`; the
    MADR 55 of 89 pass, 0 skipped, 34 `OTHER`; this PLAN 24 of 27 pass, 3 skipped (`CheckBudget`, built in P1; `Config.MaxToolCalls`
    and `canNest`, P6), 0 `OTHER`; no `FAIL` line (`step0-g10.log`).
  * Step 0's Files mode, gopls v0.23.0, over the symbols this pass was read to change, `subagent/tree.go`'s `Move`, `End`, `SetSpent`,
    `remove` and `TreeConfig`, `subagent/pool.go`'s `Place`, `Wait`, `Abandon`, `giveBack`, `Ready` and `Release`, and
    `subagent/state.go`'s `Next`: exit 0, "files: 11 files from 12 symbols, 0 not in P1's Files list" (`step0-files.log`). Again after
    the change, over the same names less `giveBack` (deleted) and `Next` (unchanged), plus `releaseLocked`: exit 0, "files: 9 files
    from 11 symbols, 0 not in P1's Files list" (`files-after.log`).
* **Built.** In P1's Files list, no file added:
  * `subagent/tree.go`: `Tree.End` adds the node's spend to `rolled` under `Tree.mu`, in the section that removes it (BR4); `Tree.Move`
    refuses a move whose target is `Ended`, "subagent: run m1: Move(Ending, EndWritten) would end the run; Tree.End makes that move"
    (BR5), and calls `Place.Ready` on `AwaitingPredecessor` + `PredecessorEnded` and `Place.Abandon` on `AwaitingPredecessor` +
    `Cancelled` (BR8); `Tree.End` from `Ending` on another input refuses with "cannot end on input <input>; End takes EndWritten or
    Panicked", from any other state "cannot end from state <state>; it ends from Ending" (BR6); `Tree.SetSpent(n, s) error` refuses a
    negative, NaN or infinite cost or a negative unpriced count, the spend unchanged (BR9). Doc comments of `TreeConfig`, `rolled`,
    `Move`, `End`, `remove` and `SetSpent` follow.
  * `subagent/pool.go`: `Place.gone`, set under `Pool.mu` when the place is given back; `Place.Abandon` does the give-back in one
    section of `Pool.mu` and does nothing when `gone` is set; `Place.Wait`'s three give-back paths call `Place.Abandon`, and
    `giveBack` is folded into it; `Place.Ready` ignores a place given back; `Pool.Release`'s body is `Pool.releaseLocked`, called with
    `Pool.mu` held (BR8). `Pool.Release`, `Place.Wait` and `Place.Abandon` keep their signatures, so `acpserver/minionbg.go` is
    unchanged.
  * `subagent/doc.go`: the owner's API sentence names BR4, BR5, BR8 and BR9's outcomes (the docs step).
  * Tests: `subagent/state_0089_test.go` gains `TestNext_0089/table` and the MADR's table written out (`madrMoves`, `madrOutcome`,
    `forEachPair`); `subagent/tree_0089_test.go` gains `TestAdmit_0089/budget_ended_counted` and `TestTreeAPI_0089`'s
    `move_refuses_end`, `end_names_input`, `state_table`, `move_ready`, `move_cancel_held`, `give_back_once` and
    `set_spent_refuses`, with helpers `moveAll`, `heldNow`, `nodeIn`, `setSpent` and `spentOf`; `subagent/budget_0089_test.go` gains
    `budgetEndedCounted`. The review's four probe scenarios are legs: its budget probe is `budget_ended_counted`, its wait-then-end
    probe `give_back_once`, its move-into-`Ended` probe `move_refuses_end`, its ready-on-move probe `move_ready`.
  * BR9's signature: of the eleven bare `SetSpent` statements in `subagent/budget_0089_test.go` and `subagent/tree_0089_test.go`, ten
    now call `setSpent`, which fails its test on a refusal, and the one inside `budgetConcurrent`'s goroutine reports with `t.Errorf`
    (`setspent_calls.py`, which counts each file's rewrites before writing). No assertion changed.
  * Outside the Files list, as P1's docs row: `docs/architecture.md`'s `subagent` row.
* **Rows.** Red first, at pass 2's tree with the new tests in place (`red.log`, exit 1), each failing line quoted:
  * BR4 (A6): `budget_0089_test.go:41: [A6] Admit({Parent: ID:m3 Depth:1 Predecessor:}) admitted, want "Minion budget ($1.00)
    reached: this session's minions have cost $1.50. Do the task yourself."`
  * BR5: `tree_0089_test.go:778: [BR5] Move(Ending, EndWritten) was taken; only Tree.End makes that move`
  * BR6: `tree_0089_test.go:807: [BR6] End(Ending, ChildrenJoined)'s refusal "subagent: run m1 cannot end from state Ending" blames
    the state, want the input named`
  * BR7: `TestTreeAPI_0089/state_table`, `tree_0089_test.go:856: [BR7] Move(Ending, EndWritten) = Ended, <nil>; want refused, the node
    left Ending` and `tree_0089_test.go:874: [BR6] End(Ending, ChildrenJoined)'s refusal "subagent: run e59 cannot end from state
    Ending" does not name the input`. `TestNext_0089/table` passed at pass 2's tree: a guard of the machine, its red from PLBR7a and
    PLBR7b.
  * BR8: `tree_0089_test.go:892: [BR8] Move(AwaitingPredecessor, PredecessorEnded) on a free level: Queued, granted false, 0 running,
    1 queued; want Queued, true, 1, 0`; `tree_0089_test.go:918: [BR8] after Move(AwaitingPredecessor, Cancelled) 1 places are queued,
    want the held place given back`; `tree_0089_test.go:950: [BR8] after m2's wait gave its place back and m2 ended: 0 running, 0
    queued; want 1 (m1's) and 0`, and `tree_0089_test.go:953: [BR8] m3 is Admitted while m1 (Admitted) holds the level's one slot,
    want Queued`.
  * BR9: a compile red, as for a new name: `vet: subagent/tree_0089_test.go:755:12: tr.SetSpent(n, s) (no value) used as value`
    (`red-br9.log`); its assertion red from PLBR9a to PLBR9c.
  * The first `state_table` run named its nodes by their pair ("end-Ending+ChildrenJoined"), so a refusal naming the run passed for
    one naming the input and the BR6 cell did not fail; the ids are now `m<k>` and `e<k>`, and the re-run failed as quoted above. No
    assertion was loosened.
  * Green after, every P1 leg: `go test -count=1 -v ./subagent/`, exit 0, 149 `--- PASS` lines, no `--- FAIL` (`green-v.log`), the
    nine new legs among them; again after the lint fix, `go test -count=1 ./subagent/`, exit 0 (`green-subagent-2.log`).
* **Plants.** Applied by go-shared's `plant.py` on scratch clones, never in the tree, as command plants running only their row's own
  test (S4); edits in `make_plants.py`, pass 2's 33 with PLBR3c's anchor moved to the removal alone (pass 3's `End` adds the spend
  between the state and the removal) and 11 new. First run, this macOS machine through `run-heavy`: 44 run, 44 caught
  (`g11-plants-own.log`). After the lint fix (a rename, below), all 44 again through `run-on-host --need any --no-wsl --with-git`, on
  the native Windows laptop, with `plant.py` and the plants file shipped as `--extra` files: 44 run, 44 caught, the two race
  plants by "WARNING: DATA RACE" there too (`g11-plants-own-final.log`; its first line reads `plant.py: go-shared unversioned`,
  since the shipped copy is not in a checkout: it is go-shared's file at `f415f1c`, whose tree was clean). Pass 2's 33 each caught with its row's line; PLBR3c now `tree_0089_test.go:1124: [BR3] after End m1 is still in the tree`.
  New:
  * PLA6b (A6, BR4): `budget_0089_test.go:41: [A6] Admit({Parent: ID:m3 Depth:1 Predecessor:}) admitted, want "Minion budget ($1.00)
    reached: this session's minions have cost $1.50. Do the task yourself."`
  * PLBR5: `tree_0089_test.go:820: [BR5] Move(Ending, EndWritten) was taken; only Tree.End makes that move`
  * PLBR6: `tree_0089_test.go:849: [BR6] End(Ending, ChildrenJoined)'s refusal "subagent: run m1 cannot end from state Ending" blames
    the state, want the input named`
  * PLBR7a: `state_0089_test.go:73: [BR7] Next(Opening, TurnReturned) = Ending, want an error`
  * PLBR7b: `state_0089_test.go:71: [BR7] Next(Ending, Panicked): subagent: a run in state Ending does not take input Panicked, want
    Ended`
  * PLBR8a: `tree_0089_test.go:935: [BR8] Move(AwaitingPredecessor, PredecessorEnded) on a free level: Queued, granted false, 0
    running, 1 queued; want Queued, true, 1, 0`
  * PLBR8b: `tree_0089_test.go:961: [BR8] after Move(AwaitingPredecessor, Cancelled) 1 places are queued, want the held place given
    back`
  * PLBR8c (BR8, B2): `tree_0089_test.go:993: [BR8] after m2's wait gave its place back and m2 ended: 0 running, 0 queued; want 1
    (m1's) and 0`
  * PLBR9a: `tree_0089_test.go:777: [BR9] SetSpent({Cost:-0.01 Unpriced:0}) was taken, want an error`; PLBR9b: `… SetSpent({Cost:NaN
    Unpriced:0}) was taken, want an error`; PLBR9c: `… SetSpent({Cost:+Inf Unpriced:0}) was taken, want an error`
  * Other failures, from the 42 plants not under `-race` run over the whole package (`g11-plants-pkg.log`; `plant.py`'s stricter
    judgement, 18 judged caught there, 24 not): pass 2's list (PLB32a W3's `on_stop`; PLA1 A14's; PLA2 and PLA5 BR3's `constructor`;
    PLA3 RS7's `held_counts_toward_queue`; PLA6 H9's; PLA7 L4's; PLA14 A3's; PLB21 B32's `ranked_cause`; PLBR3b B32's
    `frozen_at_ending`; PLBR3d A6's; PLW3b, PLW3c and PLW3d time out in A14's hooks), and now also: PLRS6a, PLB1, PLB2, PLB3, PLB12
    and PLB16 fail BR7's `TestNext_0089/table`, as every changed cell must; PLRS7b fails BR8's `move_ready` (the replacement is not
    `AwaitingPredecessor`); PLBR3c fails A6's `budget_ended_counted` (the node left in the tree is counted live and ended, $3.00);
    PLBR5 fails BR7's `state_table`; PLBR7b fails BR5's `move_refuses_end`.
* **Gates.**
  * g1, this macOS machine through `run-heavy`: `go test -count=1 ./subagent/ ./acpserver/`, exit 0 (`g1.log`), before the lint fix;
    `./subagent/` again after it, exit 0 (`green-subagent-2.log`; the rename is inside `subagent` and unexported).
  * g2: first on this macOS machine through `run-heavy`, exit 2 on one finding, no suppression needed (`g2.log`: revive's
    confusing-naming, "Method 'release' differs only by capitalization to method 'Release'"); fixed by naming it `releaseLocked`; then
    `run-on-host --need any --no-wsl -- make pre-add-check FILES="<the 11 Go files>"`, on the Linux machine, exit 0, "go-precheck: 11 file(s)
    clean (gofmt, golangci-lint, govulncheck)", "No vulnerabilities found." (`g2-rerun.log`).
  * g4: `env CGO_ENABLED=1 GOMAXPROCS=2 go test -race -count=50 -run
    'TestNext_0089|TestStopSignal_0089|TestAdmit_0089|TestTree_0089|TestPool_0089|TestTreeAPI_0089|TestPool_0076|TestPoolAdmit_0076|TestTree_0076'
    ./subagent/` on this macOS machine through `run-heavy`, exit 0, before the lint fix (`g4-mac-race.log`); after it, through
    `run-on-host --need linux --no-wsl --race`, on the Linux machine, exit 0 (`g4-linux-race.log`). This pass's new legs start no goroutine and
    arm no timer.
  * g7, this macOS machine (light, not queued): `python3 scripts/check_records.py --check-all`, exit 0 (`g7-check-records.log`); `make
    markdownlint`, exit 0, "Linting: 67 files", "0 issues in 0 files" (`g7-markdownlint.log`); both records linted on scratch copies
    with the record excludes removed, `HEAD` against the edited files (pass 2's `lint_records.py`): 205 findings before, 358 after, the
    153 new all MD004 (the `*` list markers the records use; passes 1 to 3 together, since `HEAD` holds none of them), no new rule
    (`lint-records.log`).
  * g10, this macOS machine through `run-heavy` (it reads go-shared's pinned checkout and gopls here), over the amended records with
    `--built P0,P1`: exit 0, first line `check_claims.py: go-shared f415f1c`, the MADR 55 of 89 pass, 0 skipped, 34 `OTHER`, this PLAN
    25 of 27 pass, 2 skipped (`Config.MaxToolCalls` and `canNest`, P6), 0 `OTHER`, no `FAIL` line (`g10.log`).
  * g11: above.
  * g13: `make archtest check-acpext-deps`, on this macOS machine through `run-heavy`, exit 0, before the lint fix (`g13.log`); after
    it, `run-on-host --need any --no-wsl`, on a second Windows laptop, exit 0, `internal/archtest` "ok", "check-acpext-deps: ok"
    (`g13-rerun.log`).
  * g15: not run by this pass (Not done). g16: not run, by the owner's ruling of 2026-12-20.
* **Deviations.**
  * *(2026-12-21, a third build pass of P1.)* "Passes" makes a third build pass a record failure: stop and prompt. The g15 review of
    pass 2 found a blocker (BR4) and five more findings (BR5 to BR9); the coordinator prompted the owner with evidence and
    resolutions, and the owner ruled the third pass, quoted above: **"Pass 3: blocker, Move, minors (Recommended)"**. Resolution:
    third build pass, owner-ruled; the MADR's BR4 to BR9 record the rulings. No file was added to scope.
  * *(2026-12-21, heavy runs moved to idle hosts mid-pass.)* The coordinator relayed the owner's word, "find a queue slot on an idle
    host, there are 4 now": every heavy gate after the lint fix ran through `run-on-host` (g2 and g4 on the Linux machine, g13 on a second Windows laptop,
    the plants' final run on the native Windows laptop), not this macOS machine's queue. Gates run before the word stayed on this macOS
    machine and are recorded as run. The pass's own brief named this macOS machine; the owner's later word governs.
* **Not done.** `code-reviewer` (g15) on the staged diff: nothing is staged by this pass; the coordinator stages, reviews and commits.
  g16, the full three-host run and `make race`: the pre-push host run. The owner's wait for its slot has no exported route yet (the
  names table's dated note): P3's and P4's, which wire the run goroutine.
* **Docs rows.** `subagent/doc.go` — fixed (the owner's API: the move's place effects, an ended run's spend kept, the spend's
  refusal, one give-back); `docs/architecture.md` — fixed (the `subagent` row, the same); `subagent/spec.go` — open: moved to P5
  (BR2); `docs/README.md` — fixed (the 0089 MADR and PLAN rows).
* **Review.** Not run by this pass (above).

*g15 delta review of P1 pass 3, 2026-12-21 (`code-reviewer`): READY, no blocker; BR4 to BR9 hold, the double-release and ended-spend probes re-run clean, the only lock order is `Tree.mu` then `Pool.mu`, and the exported API differs from pass 2 only by `SetSpent`'s error result. Open for P3, not a blocker: a `SetSpent` after `End` changes the spend of a node already removed, which never reaches `rolled`; P3's owner reports the final spend before `End`.*

### P2, pass 1 (2026-12-21)

P2's first attempt stopped at step 0 before any code, the tree unchanged (Deviations). The owner's rulings of 2026-12-21, quoted:
**"Note them read-only (Recommended)"**, **"Scope CC3 to runTurn's sends (Recommended)"** and **"Plant an extra method
(Recommended)"**. Each was written into the records before any code: the MADR's rows BR10 to BR12 (section "BR, continued. The owner's
rulings on P2's step 0"), dated notes on CC2 and CC3 and a note at the MADR's head; this PLAN's dated note at its head, P2's Files
parenthetical, its Rows line and table. Logs are in the session's scratch directory, written here as `<scratch>/gobble-0089-p2b/`. Built
on this macOS machine; step 0 and g10 ran on this macOS machine through `run-heavy` (they read go-shared's pinned checkout and gopls
here); every other heavy gate went through `run-on-host` to the host `pick-host` chose, named under Gates.

* **Base.** gobble-cli `main` at `9bf1c7e` (P1); 0090's uncommitted pair and its `docs/README.md` rows untouched. go-shared at
  `f415f1c`. Built phases: P0 and P1, so `--built P0,P1`.
  * Step 0's symbol mode, over the amended records: exit 0, first line `check_claims.py: go-shared f415f1c`; the MADR 55 of 89 pass,
    0 skipped, 34 `OTHER`; this PLAN 25 of 27 pass, 2 skipped (`Config.MaxToolCalls` and `canNest`, P6), 0 `OTHER`; no `FAIL` line
    (`step0-g10.log`).
  * Step 0's Files mode, gopls v0.23.0, over the 25 symbols P2 changes, each field by its member (`peer.conn`, `updates.conn`,
    `relay.conn`, `clientFiles.conn`, `clientTerminal.conn`, `cmdTurn.conn`, `requestPermissions.conn`, `exitPlan.conn`,
    `acpPolicy.conn`) and each function or method by name (`Agent.bind`, `Agent.connOf`, `Agent.promptOn`, `Agent.turnTools`,
    `newUpdates`, `Agent.signInConn`, `Agent.runCommand`, `Agent.startFrames`, `Agent.askRoot`, `minionClient.target`,
    `minionClient.terminalOf`, `Agent.askInsults`, `Agent.switchPersonality`, `Agent.settleVoice`, `Agent.noteSaveFailed`,
    `Agent.noteTrust`) (`files_mode.py`): exit 0, "files: 23 files from 25 symbols, 0 not in P2's Files list" (`step0-files.log`).
    The first attempt's run of the same list gave four `FAIL` lines, `acpserver/extensions.go`, `acpserver/minionroll.go`,
    `acpserver/minionsession.go` and `acpserver/title.go` "is not in the Files list (from acpserver/peer.go:connOf)", and "23 files
    from 25 symbols, 4 not in P2's Files list"; with BR10's note in the Files parenthetical the four now count as listed, as
    `acpserver/notice.go` and the five named test files already did.
* **Built.** In P2's Files list, no file added; the four BR10 files and `acpserver/notice.go` read and unchanged:
  * `acpserver/clientconn.go` (new): `clientConn`, the 13 methods, and `var _ clientConn = (*acp.AgentSideConnection)(nil)`.
  * `acpserver/peer.go`: `peer.conn` is a `clientConn`; `bind` keeps its `*acp.AgentSideConnection` parameter (the SDK's
    `SetAgentConnection` hands one) and stores an untyped nil for a nil one; `connOf` returns `clientConn` (CC4).
  * `acpserver/agent.go`: `promptOn` is the session lookup, `claimTurn` and `runTurn(turnCtx, s, p, conn)`; `runTurn` is the rest of
    the old body unchanged but for two contexts, `writer.ctx` and `newUpdates`, which read `turnCtx` where they read the request's
    `ctx`: both wrap it in `context.WithoutCancel`, and `turnCtx` is `context.WithCancel(ctx)`, which adds no value a
    `WithoutCancel` context exposes, so what they send is unchanged (CC1). `turnTools` takes `clientConn`.
  * The retype, `*acp.AgentSideConnection` to `clientConn` and nothing else, 21 exact edits each matched once (`retype.py`),
    `turnTools` above among them: `acpserver/prompt.go` (`updates.conn`, `newUpdates`), `acpserver/authsignin.go` (`signInConn`, `relay.conn`),
    `acpserver/clientfs.go`, `acpserver/clientterm.go`, `acpserver/commands.go` (`cmdTurn.conn`, `runCommand`, `startFrames`),
    `acpserver/grants.go`, `acpserver/minionbg.go` (`askRoot`), `acpserver/minionclient.go` (`target`, `terminalOf`),
    `acpserver/modes.go`, `acpserver/personality.go` (`askInsults`, `switchPersonality`, `settleVoice`), `acpserver/question.go`,
    `acpserver/rules.go` (`noteSaveFailed`), `acpserver/trust.go` (`noteTrust`). Left concrete: `Agent.SetConnection`,
    `Agent.SetAgentConnection`, `endpoint.SetAgentConnection` and `bind`, the SDK's side.
  * `acpserver/turn_0089_test.go` (new): `recordingConn`, with the 13 methods, made a `clientConn` at run time by `asClientConn`
    (BR12: a method added to `clientConn` fails CC2's test, not the build); `newUnbound` and `openUnbound`, an agent never bound to
    a connection and a session on it; `TestClientConnMethods_0089`, `TestRunTurn_0089/sends_through_given_conn` (the outer peer
    holds one recording conn, `runTurn` is given another; a write that asks permission, then a reply: the given conn gets the
    question, the `tool_call`, the reply and `usage_update`, the peer's conn no send) and `TestClientConn_0089/no_conn_is_nil`
    (`connOf` on the bare peer and on a session, `SetConnection(nil)`, a notice dropped, start frames with no error, a permission
    refused "no client connection").
  * Outside the Files list, as P2's docs row: `docs/architecture.md`'s `acpserver` row.
* **Rows.** Red first (`red-base-final.log`, the final test file on a scratch clone at `9bf1c7e`):
  * CC2, CC3: a compile red, as for a new name: `acpserver/turn_0089_test.go:121:15: undefined: clientConn` and
    `acpserver/turn_0089_test.go:200:19: ag.runTurn undefined (type *Agent has no field or method runTurn)`; their assertion red from
    PLCC2 and PLCC3.
  * CC4: a guard. The test alone (`cc4_base.py` copies it, with its helpers, verbatim) passes at `9bf1c7e` on the scratch clone,
    where `peer.conn` is still the pointer: exit 0, `--- PASS: TestClientConn_0089/no_conn_is_nil` (`cc4-base.log`); its red from
    PLCC4.
  * CC1: a guard, the suite unchanged (g1, g3); its red from PLCC1.
  * BR10: step 0's Files mode above. BR11: CC3's test as built holds `runTurn`'s own sends; titles are off in it, and the session has
    no minion to reconcile. BR12: PLCC2 below.
  * Green after: `go test -count=1 -v -run '_0089$' ./acpserver/`, exit 0, the five `--- PASS` lines (`green-new.log`).
* **Plants.** Applied by go-shared's `plant.py` (its file at `f415f1c`, shipped as an `--extra`, so its first line reads `plant.py:
  go-shared unversioned`) on scratch clones, never in the tree, as command plants running only their row's own test (S4); edits in
  `make_plants.py`, each anchor checked to occur once. Final run, after the lint fix: 4 run, 4 caught (`g11-plants-final.log`):
  * PLCC1 (CC1, `settleVoice` dropped from `runTurn`): `--- FAIL: TestInsultsQuestion`.
  * PLCC2 (CC2, BR12, `Done() <-chan struct{}` added to `clientConn`): `turn_0089_test.go:180: [CC2] clientConn's methods are
    [CompleteElicitation CreateElicitation CreateTerminal Done KillTerminal Negotiated …] (14), want exactly […] (13)`.
  * PLCC3 (CC3, `newUpdates(turnCtx, a.connOf(s), p.SessionId)`): `turn_0089_test.go:206: [CC3] the session's peer's connection was
    sent [SessionUpdate SessionUpdate SessionUpdate SessionUpdate SessionUpdate]; want nothing: runTurn sends through the conn it is
    given`.
  * PLCC4 (CC4, `connOf` returns `clientConn((*acp.AgentSideConnection)(nil))` with no connection): `turn_0089_test.go:238: [CC4]
    connOf on an unbound peer = (*acp.AgentSideConnection)(nil), want an untyped nil`.
  * Earlier runs: the first (`g11-plants.log`) caught 3 of 4; PLCC4 was not, "want '[CC4]' not in the output": under the plant,
    `session/new` sends its start frames through `connOf`'s typed nil before the test's first check, so the test failed without its
    tag. The leg now checks `connOf` on the bare peer before any session opens, and the helpers' failures carry their row's tag; no
    assertion was loosened. The second run caught 4 of 4 (`g11-plants-2.log`); the third, above, follows g2's lint fix.
* **Gates.**
  * g1, this macOS machine (one package, not queued): `go test -count=1 ./acpserver/`, exit 0, 129 s (`g1-final.log`, after the lint
    fix; `g1.log` before it, exit 0).
  * g2: `run-on-host --need any --no-wsl -- make pre-add-check FILES="<the 17 Go files>"`, on the Linux machine, exit 2 on one finding,
    `acpserver/turn_0089_test.go:25:2: field clientConn is unused (unused)`: the recording conn embedded `clientConn` so that PLCC2
    would compile. Fixed with no suppression, by `asClientConn` (above). Re-run on the native Windows laptop, exit 0, "go-precheck: 17
    file(s) clean (gofmt, golangci-lint, govulncheck)", "No vulnerabilities found." (`g2.log`, `g2-rerun.log`).
  * g3: `run-on-host --need any --no-wsl -- go test -count=1 ./...`, on the Linux machine, exit 0, 41 packages `ok` (`g3.log`), before
    the lint fix, which changed `acpserver/turn_0089_test.go` alone; g1's final run covers it.
  * g5: `run-on-host --need any --no-wsl -- make check-test-isolation`, on the Linux machine, exit 0, "check-test-isolation: ok"
    (`g5.log`), before the lint fix.
  * g7, this macOS machine (light, not queued), after this entry: `python3 scripts/check_records.py --check-all`, exit 0
    (`g7-check-records.log`); `make markdownlint`, exit 0, "Linting: 67 files", "0 issues in 0 files" (`g7-markdownlint.log`); both
    records linted on scratch copies with the record excludes removed, `HEAD` (P1's commit) against the edited files
    (`lint_records.py`): 358 findings before, 395 after, the 37 new all MD004 (the `*` list markers the records use), no new rule
    (`lint-records.log`).
  * g10, this macOS machine through `run-heavy`, after this entry, `--built P0,P1`: exit 0, first line `check_claims.py: go-shared
    f415f1c`, the MADR 55 of 89 pass, 0 skipped, 34 `OTHER`, this PLAN 25 of 27 pass, 2 skipped, 0 `OTHER`, no `FAIL` line
    (`g10.log`).
  * g11: above; runs on the Linux machine, the native Windows laptop and a second Windows laptop.
  * g6, g16: not run, by the owner's ruling of 2026-12-20 (the three-host run before a push). g15: Not done.
  * P2's tests start no goroutine and arm no timer, so g4 is not one of its gates.
* **Deviations.**
  * *(2026-12-21, the first attempt's stop at step 0.)* The Files mode over P2's symbols named four files outside P2's Files list,
    each from `Agent.connOf` (`<scratch>/gobble-0089-p2/step0-files-fields.log`, exit 1); the step 0 read also found that CC3's words
    did not hold for `startTitle` and `reconcileMinions`, and that PLCC2 as worded could only be a compile error. The attempt stopped
    before any code and changed nothing. The owner ruled the three, quoted above: BR10, BR11, BR12. No file was added to P2's Files list;
    four were noted read-only.
* **Not done.** `code-reviewer` (g15) on the staged diff: nothing is staged by this pass; the coordinator stages, reviews and commits.
  g6, g16 and `make race`: the pre-push host run.
* **Docs rows.** `docs/architecture.md` — fixed (the `acpserver` row: `clientConn`, `runTurn`, the untyped nil, BR11's two senders);
  `docs/README.md` — fixed (the 0089 MADR and PLAN rows).
* **Review.** Not run by this pass (above).

*g15 code review of P2, 2026-12-21 (`code-reviewer`): READY, no finding; a behaviour-preserving refactor (the two `ctx` to `turnCtx` edits are seen only through `context.WithoutCancel`; defer order unchanged; no existing test edited; the 13 `clientConn` methods each have a production call site). Follow-ups for P3, not P2 blockers: (1) inside `runTurn` the capability checks still read the session's peer, not the given `cc` (`queueNotice` through `offers` and `connOf(s).Negotiated()` at notice.go:12-16, reached from mcp.go, sysprompt.go:230 and compactreport.go:46/125; the file and terminal checks through `a.clientOf(s)` at agent.go:1151); reads, so CC3 holds, but for P3's direct minion run notices and file/terminal routing would follow the root peer's negotiation; P3's step 0 states whether that is intended; (2) optional: a plant of a typed nil in `bind`, caught by turn_0089_test.go:244-249.*

### P3, pass 1 (2026-12-21)

P3 stopped four times before any code, each tree unchanged (Deviations); the owner ruled each stop, and every ruling was written into
the records before any code: the MADR's rows BR13 to BR16 (section "BR, continued. The owner's rulings on P3's step 0") and BR17 to
BR28 (section "BR, continued. The owner's rulings on P3's design review"), dated notes on B4, B14, B31, E7, DF2, DF8, X1, BR11, the
`runTurn` and `minionConn` bullets and the names table, and this PLAN's head notes, P3's Goal note, Files, Rows and table and P4's
Rows. Logs are in the session's scratch directory, written here as `<scratch>/gobble-0089-p3f/`. Built on this macOS machine; step 0,
g10 and the post-build Files scan ran on this macOS machine through `run-heavy` (they read go-shared's pinned checkout and gopls here);
every other heavy gate went through `run-on-host` to the host `pick-host` chose, named under Gates.

* **Base.** gobble-cli `main` at `da376b9` (code at `15865bc`, P2); 0090's uncommitted pair and its `docs/README.md` rows untouched.
  go-shared at `f415f1c`, gopls v0.23.0. Built phases: P0, P1 and P2, so `--built P0,P1,P2`.
  * g7 after the records' amendment, before any code: `python3 scripts/check_records.py --check-all`, exit 0; `make markdownlint`,
    exit 0, "Linting: 67 files", "0 issues in 0 files"; both records linted on scratch copies with the record excludes removed
    (`lint_records.py`): the MADR 89 findings before and after, none new; this PLAN 306 before, 308 after, the two new both MD004
    (the `*` list markers the record uses, BR16's bullet and BR27's) (`lint-records.log`).
  * Step 0's Files mode over the full re-scan's set less `minionTaps.in` and `minionTaps.out` (BR16; `files_mode.py`, the set read
    from `<scratch>/gobble-0089-p3c/syms.py`): exit 0, "files: 31 files from 150 symbols, 0 not in P3's Files list", 1,016 s
    (`step0-files.log`). The brief's three new helper names were not in that run: `Agent.openMinion`, the direct open, is in the set;
    the turn helper `Agent.claimMinionTurn` and the close helper `Agent.closeMinion` have no declaration at the base, where the mode
    can only FAIL "no declaration", so the same mode ran over them on the built tree (Gates, "post-build Files").
  * Step 0's symbol mode (g10): exit 0, first line `check_claims.py: go-shared f415f1c`; the MADR 62 of 97 pass, 1 skipped
    (`acpserver/miniontask.go` `Agent.closeMinion`, built in P3), 34 `OTHER`; this PLAN 25 of 27 pass, 2 skipped (P6's), 0 `OTHER`; no
    `FAIL` line (`step0-g10.log`).
* **Built.** In P3's Files list, as amended; no file outside it:
  * `acpserver/miniontask.go` (new): `minionTask` with its written set (`writtenOpened`, `writtenReport`, `writtenRollUp`, BR14);
    `claimMinionTurn`, the one entry point of a direct turn: the hook `beforeMinionClaim`, then under `Agent.mu` the minion's
    liveness, the context and the claim, the turn running `runTurn` over the minion's peer's conn and releasing the claim when it
    returns (BR17, B31); `foregroundTurn`, the short turn goroutine with its own `recover`, which hands a panic back as `turnPanic`
    (BR17, BR18); `panicked`, `setOutcome` and `endBackground`, the background run's end through `minionRun.claim`, writing only the
    entries the set lacks (B30, BR14, BR18); `closeMinion`, the direct close (BR21).
  * `acpserver/minionconn.go` (new, from `acpserver/minionclient.go`, deleted): `minionConn`, the forwarding byte-identical
    (`make_minionconn.py`), `acp.ClientRefusals` no longer embedded, `Negotiated` (BR15), `NotifyExtension` dropping with nil and the
    elicitation pair answering as `acp.ClientRefusals` does (BR24), `var _ clientConn = (*minionConn)(nil)`.
  * `acpserver/minion.go`: `minionLink` without `proc`, `conn` and `peer`, its `client` the root's `minionConn`; `minionTaps` deleted;
    `linkFor` makes the holder, with its negotiation from `initializeOn`, only while the root is live (BR23); `closeLinkBy` closes no
    agent; `closeLink` deleted (Deviations); `minionRunner.Start` refuses an ended context first (A10), keeps the foreground order and
    refusal, closing the minion directly on a failed spawn entry (BR19, BR21), and runs the turn through `foregroundTurn` with a
    `recover` at the run goroutine's top (B14, BR18).
  * `acpserver/minionbg.go`: `runBackground` claims through `claimMinionTurn` and runs the turn inline, recovers a panic at its top and
    ends through `endBackground`; the opened mark's failure closes the minion directly (BR21); `endRun` folded into
    `endBackground`; `minionConn.tracked`.
  * `acpserver/minionsession.go`: `metaMinion`, `minionNewMeta` and `readMinion` deleted; their checks the guard of the job (BR20);
    `asMinion` takes the job; `openMinion` opens directly on a peer of the minion's own (BR15, BR20); `minionOpen`.
  * `acpserver/agent.go`: `linkMu`, `taps` and `linkGrace` deleted, `beforeMinionClaim` added; `newSessionOn` is
    `readNewSessionMeta` plus `createSession`, its body, whose minion path the direct open takes (BR20); a client's
    `_meta.gobble.minion` ignored (BR22); `open` refuses every marked file; `closeSessionOn` is the refusal plus `closeSessionID`, its
    body, which `closeMinion` shares (BR21); `Agent.Close` closes no link's agent.
  * `acpserver/peer.go`: `peer.internal` deleted; `refuseMinion` refuses a minion's id from every peer; `endpoint` kept (BR26).
  * `acpserver/config.go`: `minionMember` deleted. `acpserver/minionroll.go` and `acpserver/modes.go`: doc comments only.
  * `subagent/report.go`: the status line "The minion ended without a reply." for a completed minion with no text (B22).
  * Tests, assertions kept but where a row X1 retires is named (Deviations): `acpserver/miniontask_0089_test.go` (new);
    `subagent/report_test.go` (`TestReport_0089`); `acpserver/turn_0089_test.go` (BR27's leg); `acpserver/minion_0076_test.go`,
    `acpserver/minionask_0076_test.go`, `acpserver/minionbg3_0076_test.go`, `acpserver/minionbg4_0076_test.go`,
    `acpserver/minionbg5_0076_test.go`, `acpserver/minionperm_0076_test.go`, `acpserver/minionshare_0076_test.go` and
    `acpserver/peer_0076_test.go` ported (`port_minion_test.py`, `port_other_tests.py`): the link's prompts become the fixture's direct
    turn, `minionFixture.directTurn`, through `claimMinionTurn` (BR16); the link's `session/close` of a minion becomes `closeMinion`
    (BR21); `rawNew`'s R368 leg opens with the job (BR20); `waitAsked` reads the gate's waiters, as bg5's R420 leg does; bg5's closed
    link becomes a store that refuses `s2`'s file; `internal: true` dropped (BR26). Read and unchanged, as listed:
    `acpserver/minionbg_0076_test.go`, `acpserver/minionbg2_0076_test.go`, `acpserver/minionbg6_0076_test.go`,
    `acpserver/minionbg7_0076_test.go`, `acpserver/minionentries_0076_test.go`, `acpserver/minionrun_0076_test.go`,
    `acpserver/export_test.go`, `acpserver/question.go`, `acpserver/grants.go`, `acpserver/mcp.go`, `acpserver/minionusage.go`,
    `acpserver/rules.go`, `subagent/tool.go`.
  * Outside the Files list, as P3's docs rows: `docs/architecture.md`'s `subagent` and `acpserver` rows.
* **Rows.** Red first, the final tests on a scratch clone at `da376b9` (`base_red.py`, `red-base.log`, each leg run alone since a
  panic ends the test binary; the legs that name a new symbol are a compile red there, `red-base-compile.log`):
  * Compile red, as for a new name, their assertion red from their plants: `acpserver/miniontask_0089_test.go:453:19:
    b.a.claimMinionTurn undefined` (B31's `second_turn_refused`, and `directTurn`), `:495:6: b.a.beforeMinionClaim undefined`
    (BR17's `cancel_before_claim`, `closed_before_claim`), `:638:52: cannot convert l.client (variable of type *minionClient) to type
    clientConn: *minionClient does not implement clientConn (missing method Negotiated)` (BR15's `negotiated`; BR24's
    `extension_dropped` through `directTurn`), and `acpserver/turn_0089_test.go:251:62` the same (BR27).
  * Assertion red at the base: B22, `report_test.go:29: [B22] a completed minion with text "" reports … want the status line "The
    minion ended without a reply."`; DF8, `miniontask_0089_test.go:127: [DF8] acpserver's non-test files import
    github.com/maccavelli/acp-go-sdk2/agentproc: a minion has no process or pipe`; BR22, `:156: [BR22] an outer session/new with
    _meta.gobble.minion: {"code":-32602,…"reason":"_meta.gobble.minion is gobble's own: only a minion link opens a minion"}`; A10,
    `:196: [A10] background true: a start with an ended context gave run s3, want it refused` and `:199: … wrote 3 entries and left 1
    outstanding, want none`; B14 and BR18, `panic: boom [recovered, repanicked]` (both `panic_recovered` legs and
    `claimed_before_panic`); B30, `panic: the store failed after the opened mark [recovered, repanicked]`.
  * Guards, passing at the base and held by their plants: K3 (`TestMinionRunsBesideParent_0089`, BR25), K3's outer-recorder
    assertion (`no_outer_frames`), K4 and A4, A1, A3 and H11, B3, B4, E7 and DF2 on the background path (BR19), B9 and H6, B31's
    `outer_cancel_reaches_turn`, BR17's `claim_released_at_turn_end`, BR20's `open_steps`, BR28's `failed_line_names_reason`, G4.
    K4's leg first failed at the base on the test's own inputs (`tasks` as a list where the schema takes a boolean): the inputs were
    corrected to the schema's shapes, as `subagent/tool_test.go`'s R231 legs send them, before the run recorded here; no assertion
    changed.
  * M8 and the rows carried "as 0076": the `_0076` suite, green before (g1 at `15865bc`, P2's) and after (g1, g3 below) with the X1
    legs deleted; their 0076 plants were not re-run (M8, "where re-run").
  * Green after: `go test -count=1 -v -run '_0089$' ./acpserver/ ./subagent/`, exit 0, 112 `--- PASS`, no `--- FAIL`
    (`green-new.log`, after the last change).
* **Plants.** Applied by go-shared's `plant.py` (its file at `f415f1c`, shipped as an `--extra`, so its first line reads `plant.py:
  go-shared unversioned`) on scratch clones, never in the tree, through `run-on-host --need any --no-wsl --with-git` on the native
  Windows laptop, as command plants each running only its row's own leg with `-v` (S4); edits in `make_plants.py`, each anchor checked
  to occur once. 32 run, 32 caught, over two runs (`g11-plants.log`: 30 of 32; `g11-plants-rerun.log`: the other 2):
  * PLK3 (K3, the background turn waits for the parent's turn to release): `[K3] the minion's first model call never began while its
    parent's next one was in flight`.
  * PLDF8 (DF8, `agentproc` imported again by `acpserver/minion.go`): `[DF8] acpserver's non-test files import
    github.com/maccavelli/acp-go-sdk2/agentproc`.
  * PLK4 (K4, `tasks` not refused): `[K4] a minion call with ,"tasks":true answered "<minion_report …`.
  * PLA4 (A4, an unknown agent falls back to general): `tool_test.go:105: [R12] result "running a minion is not built yet" …`.
  * PLA1w (A1, the start text without the id): `[A1] the background start text "Started minion  (general: look). …`.
  * PLA3 (A3, the spawn entry before admission): `[A3] the refused start wrote a spawn entry: 3, want 2`.
  * PLA10 (A10, the ended context not checked): `[A10] background true: a start with an ended context gave run s3, want it refused`.
  * PLB3 (B3, the opened mark before the open): `[B3] 1 opened mark(s), written before the session opened true; want one, after`.
  * PLB4 (B4, `done` left open when the open failed): `[B4] done was never closed after the open failed`.
  * PLE7 (E7, the background spawn written after the open): `[E7] the spawn entry at -1, the end at 2; want the spawn first`.
  * PLB9 (B9, `MaxTurnRequests` mapped to completed): `[B9] a minion at MaxCalls ended "completed", want limited`.
  * PLB14 (B14, no `recover` on the run goroutine) and PLB14b (BR18, none on the turn goroutine): the test binary dies, `panic: boom`.
  * PLB22 (B22, the line omitted): `report_test.go:29: [B22] a completed minion with text "" reports`.
  * PLB30 (B30, BR14, the written set ignored): `[B30] 2 opened mark(s), 1 end(s), 1 report(s), 1 roll-up(s); want each once`.
  * PLB30c (BR18, the deferred writes skip the claim): `[BR18] 2 end(s), the last "failed"; want the close's one interrupted end`.
  * PLB31 (B31, BR25, the claim skipped): `[B31] the run never ended`.
  * PLG4 (G4, a deny cancels the run): `[G4] after a deny the minion ended "cancelled" with "", want completed, its own reply`.
  * PLBR15 (BR15, `Negotiated` the root peer's own): `[BR15] Negotiated true: request {…}`.
  * PLBR17a (BR17, the claim released at the run's end): `[BR17] the turn's claim was released at the run's end, while its turn
    still ran`.
  * PLBR17b (BR17, no context check): `[BR17] the cancelled run claimed 1 turn(s), want none`.
  * PLBR17c (BR17, no liveness check): `[BR17] 3 entries appended to the closed minion's log, want none`.
  * PLBR20a (the thinking entry dropped): `[BR20] the minion's entries [custom:gobble.minion], want its first entry then a thinking level
    of low`; PLBR20b (`startFrames` skipped): `[BR20] hidden true, the context's use 0 …`; PLBR20c (R327's check dropped):
    `minion_0076_test.go:536: [R327] err = <nil>, want a JSON-RPC error`.
  * PLBR21 (BR21, the direct close does nothing): `minionbg6_0076_test.go:101: [R424] the minion's session stays open after its
    opened mark failed`.
  * PLBR22 (BR22, the outer member read as a minion): `[BR22] the session s2: live true, minion true, hidden false; want an ordinary
    session with its own id`.
  * PLBR23 (BR23, the holder made for a closed root): `minionbg6_0076_test.go:60: [R331] a background start under a closed root
    succeeded`.
  * PLBR24a (BR24, `NotifyExtension` errors): `[BR24] the minion that retried ended "failed" (planted), want completed`; PLBR24b
    (forwarded to the root's connection): `[BR24] the outer client received _gobble/retry naming the minion: {"sessionId":"s2",…`.
  * PLCC3m (BR27, the reconciled roll-up's update through the root's connection): `turn_0089_test.go:255: [BR27] the root's
    connection was sent [SessionUpdate] during the minion's turn; want nothing`.
  * PLBR28 (BR28, the line a constant): `[BR28] the report's line does not name the error's reason:`.
  * The first run's two not caught, each fixed with no assertion loosened: PLBR17a, "want '[BR17]' not in the output", was a
    plant that did not compile (its `context.AfterFunc` named `release` before its declaration); re-anchored after it. PLBR17c,
    "nothing failed": in the leg as first written the root's close also cancels the run, so the context check refused the claim
    before the liveness check mattered. The leg `closed_before_claim` now has two sub-legs, `root_closed` (as before) and
    `minion_closed` (the minion closed directly with `closeMinion` while its root lives and its run's context is live, so the
    liveness check alone holds it), which caught PLBR17c in the second run (Deviations).
  * Other failing tests under a plant: none was listed by `plant.py` (each command runs its own leg only).
* **Gates.**
  * g1, this macOS machine (two packages, not queued): `go test -count=1 ./acpserver/ ./subagent/`, exit 0, `acpserver` 65 s
    (`g1-final.log`, after the last change; `g1-first.log` before g2's fix, exit 0).
  * g2: `run-on-host --need any --no-wsl -- make pre-add-check FILES="<the 22 Go files>"`, on the native Windows laptop, exit 2 on
    four findings: `acpserver/agent.go:1967:17: confusing-naming: Method 'closeSession' differs only by capitalization to method
    'CloseSession'` and `acpserver/miniontask_0089_test.go:73:6: … 'entriesOf' … 'EntriesOf'` (revive), `acpserver/minion.go:78:17:
    func (*Agent).closeLink is unused` and `acpserver/minion_0076_test.go:54:20: func (*frameLog).frames is unused` (unused). Fixed
    with no suppression (`lint_fix.py`): `closeSessionID` and `logEntries`; `closeLink` and `frameLog.frames`, each dead once its
    last caller, an X1 leg, was deleted, removed (Deviations). Re-run on the same host, exit 0, "go-precheck: 22 file(s) clean
    (gofmt, golangci-lint, govulncheck)", "No vulnerabilities found." (`g2.log`, `g2-rerun.log`).
  * g3: `run-on-host --need any --no-wsl -- go test -count=1 ./...`, on the native Windows laptop, exit 0, 41 packages `ok`
    (`g3.log`), after g2's fix.
  * g4: `run-on-host --need linux --no-wsl --race -- env GOMAXPROCS=2 go test -race -count=50 -timeout 3600s -run
    '_0089$|^TestMinionLinkClosed_0076$|^TestMinionSharesMCP_0076$|^TestMinionRollUp_0076$' ./acpserver/`, on the Linux machine, exit
    0, `ok … 781.493s`, no `DATA RACE` (`g4-race.log`): the short turn goroutine, the claim and its release, the panic hand-off, the
    direct close and the R375 and R465 legs. It ran before g2's fix, which renamed two functions and removed two dead ones and changed
    no goroutine or lock. Re-run for the reworked leg (Deviations): `-race -count=50 -run
    '^TestMinionRun_0089$/^closed_before_claim$'` with `GOMAXPROCS=2`, on the Linux machine, exit 0, `ok … 8.284s`
    (`g4-race-rerun.log`).
  * g2 for the reworked leg's file: `run-on-host --need any --no-wsl -- make pre-add-check FILES="acpserver/miniontask_0089_test.go"`,
    on the Linux machine, exit 0, "go-precheck: 1 file(s) clean" (`g2-final.log`); g1 re-run after it, exit 0 (`g1-final.log`), and
    the `_0089` run, 112 `--- PASS`, no `--- FAIL` (`green-new.log`).
  * g5: `run-on-host --need any --no-wsl -- make check-test-isolation`, on a second Windows laptop, exit 0, "check-test-isolation: ok"
    (`g5.log`).
  * g7, this macOS machine, after this entry: `python3 scripts/check_records.py --check-all`, exit 0 (`g7-check-records.log`);
    `make markdownlint`, exit 0, "Linting: 67 files", "0 issues in 0 files" (`g7-markdownlint.log`); both records linted on scratch
    copies with the record excludes removed, `HEAD` (`da376b9`) against the edited files (`lint_records.py`): the MADR 89 before and
    after, none new; this PLAN 306 before, 387 after, the 81 new all MD004 (the `*` list markers the records use), no new rule
    (`lint-records.log`). The README patch, applied to a scratch copy, adds no markdownlint finding (`lint_readme.py`).
  * g10, this macOS machine through `run-heavy`, after this entry. With `--built P0,P1,P2`, exit 1 on two `FAIL` lines, each a name
    P3 deletes cited in a record and now gone from the working tree, where S7 checks it until P3 is among the built phases:
    `acpserver/minionclient.go minionClient.minionOf` (P4's Files text) and `acpserver/minionsession.go Agent.readMinion` (BR20's own
    text, this pass's) (`g10.log`). With P3's code built, `--built P0,P1,P2,P3` is the check: exit 1 on the second alone, since the
    names table's row reads `readMinion` and the cite named the member `Agent.readMinion`, which follows no row
    (`g10-built-p3.log`); BR20's text now names `readMinion` with its file in brackets, not as a cite. Re-run, exit 0, first line
    `check_claims.py: go-shared f415f1c`, the MADR 62 of 96 pass, 0 skipped, 34 `OTHER`; this PLAN 26 of 28 pass, 2 skipped (P6's), 0
    `OTHER`; no `FAIL` line (`g10-final.log`). The coordinator's own g10 after its review reads `--built` from this record: P3 is built
    here but not yet passed its exit.
  * g11: above.
  * g13, this macOS machine: `make archtest`, exit 0; `make check-acpext-deps`, exit 0, "check-acpext-deps: ok" (`g13-archtest.log`,
    `g13-acpext.log`).
  * Post-build Files, this macOS machine through `run-heavy`: go-shared's Files mode over the 13 names P3 built
    (`post_build_files.py`: `Agent.claimMinionTurn`, `Agent.closeMinion`, `minionTask` and two of its methods,
    `Agent.beforeMinionClaim`, `Agent.createSession`, `Agent.closeSessionID`, `Agent.openMinion`, `Agent.minionInfoOf`, `minionOpen`,
    `minionConn`, `newMinionConn`) against P3's Files list: exit 0, "files: 11 files from 13 symbols, 0 not in P3's Files list"
    (`post-build-files.log`).
  * g6, g16: not run, by the owner's ruling of 2026-12-20 (the three-host run before a push). g15: not run by this pass (below).
* **Deviations.**
  * *(2026-12-21, the first attempt's stop at step 0.)* The Files mode over P3's symbols named five files outside P3's Files list, each
    from `minionRunner.Start`; the step 0 read found two more points (the written set with no node; the minion's peer and
    negotiation). The attempt stopped before any code and changed nothing. The owner ruled the three, quoted in the MADR's BR13 to
    BR15: "Note them read-only (Recommended)", "On minionTask now, Node in P4 (Recommended)", "option 1". Five files noted read-only;
    none added to the Files list.
  * *(2026-12-21, the second attempt's stop at step 0.)* The owner's "Full re-scan first" ran the Files mode over 152 symbols, which
    named four more files. The attempt stopped before any code. The owner ruled, quoted in BR16: "Approve as written
    (Recommended)". Added to P3's Files: `acpserver/minionbg4_0076_test.go` (rewritten, assertions kept); noted read-only:
    `acpserver/mcp.go`, `acpserver/minionusage.go`, `acpserver/rules.go`.
  * *(2026-12-21, the third attempt's stop at the build's design read.)* A direct `runTurn` returns only when the turn does, so a
    turn deaf to its cancel would hold a foreground run past R375's bound and R465, which M8 keeps; and `_0076` legs pinned what X1
    retires. The attempt stopped before any code. The owner ruled, quoted: "Turn on a short goroutine (Recommended)" and "Delete
    them, citing X1 (Recommended)", and asked for one focused review first, "Yes, one focused review first (Recommended)".
  * *(2026-12-21, the fourth stop, the focused review before the next attempt.)* The review (read-only, at `da376b9`) found twelve
    conflicts between P3's design and still-standing 0076 rulings and tests, F1 to F12, five of which would have stopped or failed
    the build. The owner ruled, quoted: "Apply all 12 recommended (Recommended)", written in as BR17 to BR28. Added to P3's Files:
    `acpserver/turn_0089_test.go` (BR27's leg, which the review names in `TestRunTurn_0089`).
  * *(2026-12-21, records, before code.)* BR24's text said `CompleteElicitation` answers -32601 "as `acp.ClientRefusals` did";
    acp-go-sdk2 `v1.38.0`'s `ClientRefusals.CompleteElicitation` returns nil (a notification). The outcome "as `acp.ClientRefusals`
    did" stands, and `minionConn` delegates both methods to it; BR24 and the `minionConn` bullet carry a dated correction of fact.
  * *(2026-12-21, the legs X1 retires, BR22.)* Deleted, each naming X1: `TestMinionOverACP_0076` (`frames`, `initialize`: R18, R21's
    advertisement), `TestMinionMetaRefusedOutside_0076` (R19), `TestMinionMeta_0076`'s eight `rawNew` refusal legs (R328's wire
    input), `TestMinionStartFrames_0076` (R329), `TestMinionLinkClosed_0076/initialize_failed` (R331's link clause),
    `TestMinionStoredRefused_0076/marked_refused`'s load over a link (R336's served clause), `TestMinionClientLimits_0076`'s link half
    (R369's refusal and R148's served `set_config_option` over the link), and bg3's `close_answers_while_held`
    (`lifecycleCloseAnswersWhileHeld`, R460's only test: R460 is untested until P5's L3 and B26). One assertion each dropped from
    `TestMinionLinkClosed_0076`'s `root_closed` and `agent_closed`, "the link's agent ended" (R331's `Process` clause), every other
    assertion of both kept. With them went the helpers only they used: `frameMethods`, `waitFrames`, `rawNew`, `linkDone`,
    `frameLog.frames` and the fixture's taps.
  * *(2026-12-21, g2.)* `closeLink`, which the names table deletes in P5, lost its last caller with `TestMinionStartFrames_0076` and
    failed `unused`; deleted here, its doc folded into `closeLinkBy`'s, with no suppression; the names table carries a dated note.
    The other three findings were renames and a dead test helper.
  * *(2026-12-21, g11, a leg that could not fail on its own plant.)* PLBR17c (no liveness check) was not caught by
    `closed_before_claim` as first written: the root's close cancels the run as well, so `claimMinionTurn`'s context check refused
    the claim first. The leg was split, with no assertion loosened: `root_closed` keeps the recorded case (BR17's "the root closed at
    that hook"); `minion_closed` closes the minion directly while its root lives, BR21's close, so only the liveness check holds it,
    and asserts the same (no claim, no append) and that the run ends `failed` "unknown session". It is a concurrency window below
    BR17's stated outcome, caught by a red-first test under the PLAN's rule for such windows (MR15), not a new row; both sub-legs ran
    `-race -count=50` (g4's re-run).
  * *(2026-12-21, an index change undone.)* Moving `acpserver/minionclient.go` ran `git rm --cached` once, which staged its
    deletion; it was unstaged at once (`git reset -q HEAD -- acpserver/minionclient.go`) and the file deleted in the working tree
    only. Nothing is staged by this pass.
* **Not done.** `code-reviewer` (g15) on the staged diff: nothing is staged by this pass; the coordinator stages, reviews and commits.
  g6, g16 and `make race`: the pre-push host run. The "as 0076" plants of the guard rows (B6, B7, B10, B11, A15, A16, F1, G1, G3, G6,
  G7, G8, G9, G10, T1, T2, T3, T7): not re-run, their `_0076` tests green (M8). B30's legs past the opened entry, B16's join, and the
  Ending half of B30 are P5's and P6's, as the table places them.
* **Docs rows.** `docs/architecture.md` — fixed (the `subagent` row's `Levels`, the `acpserver` row's minion paragraphs: no link,
  the holder, `openMinion`, `claimMinionTurn` and the short turn goroutine, `minionConn`, `_meta.gobble.minion` ignored); `acpserver`
  doc comments that name the link — fixed (`acpserver/minion.go`, `acpserver/minionbg.go`, `acpserver/minionroll.go`,
  `acpserver/agent.go`, `acpserver/modes.go`, `acpserver/peer.go`, `acpserver/minionsession.go`, `acpserver/minionconn.go`);
  `docs/README.md` — fixed (the 0089 MADR and PLAN rows, as a patch beside 0090's uncommitted rows).
* **Review.** Not run by this pass (above).

### P3, pass 2 (2026-12-22)

The coordinator's `code-reviewer` pass over pass 1 (uncommitted, over `da376b9`) returned FIX REQUIRED (Deviations). Its finding
and the owner's three rulings were written into the records before any code: BR18's dated note, the MADR's rows BR29 to BR31
(section "BR, continued. The owner's rulings on P3's code review"), dated notes on B14, B30 and BR21, a names-table row for
`Agent.afterMinionTaken`, and this PLAN's P3 note, Rows and table. Logs are in `<scratch>/gobble-0089-p3g/`. Built on this macOS
machine; every heavy gate went through `run-on-host` to the host `pick-host` chose, or to the host named.

* **Base.** Pass 1's uncommitted tree over `da376b9`, copied to a scratch directory before any pass-2 edit (`snapshot.py`, `base/`)
  for the red runs. go-shared at `f415f1c`. 0090's, 0091's and 0085's uncommitted records and their `docs/README.md` rows are another
  session's and untouched.
* **Built.** In P3's Files list; no file outside it (go-shared's Files mode over the 17 names pass 2 built or changed,
  `post_build_files.py`: exit 0, "files: 9 files from 17 symbols, 0 not in P3's Files list", `post-build-files.log`):
  * `acpserver/miniontask.go`: the turn goroutine's `recover` logs the panic's value and stack, once, and hands only the value over
    (BR18's note); `writtenEnd` joins the written set; `minionTask.claimEnd` (the task keeps the claim it took), `guardEnd` (one
    `recover` over the end writes: logged once, never re-entered, a warning naming the missing entries), `endForeground` (the normal
    path's and the top-level recover's end) and `endBackground` under the guard, its report text made first and delivered from memory
    whatever the writes did (BR29); `closeMinion` cancels and takes the minion in one section of `Agent.mu`, then the hook
    `afterMinionTaken` (BR30).
  * `acpserver/agent.go`: `closeSessionID` is `takeSession` (the locked step) plus `closeTaken` (its body), which `closeMinion`
    shares; the hook field `afterMinionTaken`.
  * `acpserver/minionroll.go`: `writeRollUpThen`, `writeRollUp` with a callback marking the roll-up and the end as each lands;
    `writeEnd` says whether it landed. `acpserver/minionbg.go`: `reportRun` split into `reportTextOf`, `appendReport` and
    `deliverReport`; `rollUpOf` out of `rollRun`. `acpserver/minion.go`: the foreground goroutine ends through `endForeground` on
    both paths; `closeChildren`'s doc names `closeLinkBy`.
  * Tests in `acpserver/miniontask_0089_test.go`: `TestMinionRun_0089/panic_recovered/foreground_turn_after_cancel` (BR18),
    `…/end_write_panics` with legs `foreground_normal`, `foreground_recover`, `background` (BR29), `TestMinionClose_0089` (BR30),
    `TestMinionInfo_0089` (BR31). The stale `closeLink` comments in `acpserver/minion_0076_test.go` and
    `acpserver/minionshare_0076_test.go` name `closeLinkBy`.
  * Docs row: `docs/architecture.md`'s `acpserver` row (BR18's log, BR29).
* **Rows.** Red first at the base copy (`base_red.py`, `red-base.log`, each leg alone):
  * BR18: `miniontask_0089_test.go:396: [BR18] the panic on the turn goroutine after the run's cancel was logged 0 time(s), want
    once with its stack: []`.
  * BR29: `foreground_normal`, `miniontask_0089_test.go:473: [BR29] 0 warning(s) that the end was not written, want one naming the
    roll-up and the end: []`; `foreground_recover`, the test process dies, `panic: the claim's hook failed [recovered]` then
    `panic: the store failed at the roll-up`; `background`, the test process dies, `panic: the store failed at the roll-up`.
  * BR30: a compile red (`afterMinionTaken` is new); its assertion red from PLBR30a; `claimed_first_cancelled` a guard, held by
    PLBR30b.
  * BR31: the five legs pass at the base (guards: the refusals exist, untested), each held by its plant.
  * Green after the last change: `go test -count=1 -v -run '_0089$' ./acpserver/ ./subagent/`, exit 0, 127 `--- PASS`, no
    `--- FAIL` (`green-new.log`).
* **Plants.** go-shared's `plant.py` (shipped as an `--extra`) on a scratch clone through `run-on-host --with-git`, the 43 plants
  of `make_plants.py`: pass 1's 32, re-anchored where pass 2 moved their lines (PLB14b, PLB30, PLB30c, PLBR21), and pass 2's 11:
  PLB14c (BR18, the turn goroutine logs nothing), PLBR29a (the foreground end writes outside the guard), PLBR29b (the background's),
  PLBR29c (the foreground recover writes as pass 1 did), PLBR29d (no warning), PLBR30a (pass 1's two sections, the hook between),
  PLBR30b (the section's cancel dropped), PLBR31p, PLBR31r, PLBR31d, PLBR31t (each refusal dropped). On the final tree, on the
  native Windows laptop: exit 0, "plants: 43 run, 43 caught, 0 not caught" (`g11-plants.log`; the run after g2's first fix,
  `g11-plants-fix1.log`, on a second Windows laptop, also 43 of 43). Pass 2's own:
  * PLB14c: `[BR18] the panic on the turn goroutine after the run's cancel was logged 0 time(s), want once with its stack: []`.
  * PLBR29a: the test process dies, `panic: the store failed at the roll-up [recovered, repanicked]`; PLBR29b and PLBR29c: the
    test process dies, `panic: the store failed at the roll-up`; PLBR29d: `[BR29] 0 warning(s) that the end was not written, want
    one naming the roll-up and the end: []`.
  * PLBR30a: `[BR30] a claim made as the minion closed: claimed true, <nil>; want refused, unknown session`; PLBR30b: `[BR30] the
    turn claimed before the close was never cancelled`.
  * PLBR31p, PLBR31r, PLBR31d, PLBR31t: `[BR31] the guard made a minion {…}, want it refused with …`.
  * Other failing tests under a plant: none listed (each command runs its own leg only).
* **Gates.**
  * g1, this macOS machine: `go test -count=1 ./acpserver/ ./subagent/`, exit 0 (`g1-final.log`, after the last change).
  * g2: `run-on-host -- make pre-add-check FILES="<the 22 Go files of pass 1's list>"`, on the native Windows laptop, exit 2 twice
    (Deviations; `g2-first.log`, `g2-second.log`), then, after both fixes, on the same host (`--host`), exit 0, "go-precheck: 22
    file(s) clean (gofmt, golangci-lint, govulncheck)", "No vulnerabilities found." (`g2.log`).
  * g3: `run-on-host --need any --no-wsl -- go test -count=1 ./...`, on the native Windows laptop, exit 0, 41 packages `ok`, after
    the last change (`g3.log`; the run before g2's fixes, on this macOS machine, also exit 0, `g3-first.log`).
  * g4: `run-on-host --need linux --no-wsl --race -- env GOMAXPROCS=2 go test -race -count=50 -timeout 3600s -run
    '_0089$|^TestMinionLinkClosed_0076$|^TestMinionSharesMCP_0076$|^TestMinionRollUp_0076$' ./acpserver/`, on the Linux machine,
    exit 0, `ok … 827.303s`, no `DATA RACE` (`g4-race.log`): the new legs, the one-section close, the guarded end writes. It ran
    before g2's two fixes, which change only the shape of three log calls and no goroutine or lock; not repeated (the coordinator's
    ruling).
  * g5: `run-on-host --need any --no-wsl -- make check-test-isolation`, on this macOS machine (`pick-host`'s choice), exit 0,
    "check-test-isolation: ok" (`g5.log`).
  * g7, this macOS machine, after this entry: `python3 scripts/check_records.py --check-all`, exit 0; `make markdownlint`, exit 0,
    "Linting: 67 files", "0 issues in 0 files"; both records linted on scratch copies with the record excludes removed, `HEAD`
    against the edited files (`lint_records.py`): the MADR 89 before and after, none new; this PLAN 306 before, 423 after, the 117
    new all MD004 (the `*` list markers the records use), no new rule; the README
    patch, applied to a scratch copy, adds no markdownlint finding (`lint_readme.py`: before 0, after 0, new 0) (`g7-*.log`,
    `lint-records.log`, `lint-readme.log`).
  * g10, this macOS machine through `run-heavy`, after this entry: `--symbols --built P0,P1,P2,P3 --deleted-at 5cc4f77` over both
    records, exit 0, first line `check_claims.py: go-shared f415f1c`; the MADR 62 of 96 pass, 0 skipped, 34 `OTHER`; this PLAN 26 of
    28 pass, 2 skipped (P6's), 0 `OTHER`; no `FAIL` line (`g10.log`).
  * g13, this macOS machine: `make archtest`, exit 0; `make check-acpext-deps`, exit 0 (`g13-archtest.log`, `g13-acpext.log`).
  * g6, g16, `make race`: the pre-push host run. g15: the coordinator's.
* **Deviations.**
  * *(2026-12-22, the review of pass 1.)* `code-reviewer` returned FIX REQUIRED on one finding against B14 and BR18: a panic on the
    foreground turn goroutine after the run's cancel was dropped unlogged (`foregroundTurn`'s `default:` returned the cancel and no one
    read the result); fixed under BR18's dated note. It also named the stale `closeLink` comments (fixed), and raised three points the
    owner ruled, quoted: "Fix it in P3 pass 2 (Recommended)" (BR29) and "Both in P3 pass 2" (BR30, BR31). Its minor on
    `waitAsked`'s unused `id` (`acpserver/minionask_0076_test.go`) stays a follow-up, not built here.
  * *(2026-12-22, a stale cite in the brief.)* The brief placed `Agent.minionInfoOf`'s refusals at `acpserver/minionsession.go`
    lines 836 to 853; that file has 210 lines, and the refusals are at its lines 74 to 86. The symbol was found by name; line numbers
    are never re-grounded (Rules).
  * *(2026-12-22, g2's first failure.)* On the native Windows laptop, exit 2: `acpserver/miniontask.go:87:19: message should be a
    string literal or a constant (sloglint)`, the helper that took the log message as a parameter. Fixed with no suppression: the
    helper became `minionTask.panicAttrs`, which returns the attributes, and each caller logs its own literal message. PLB14b and
    PLB14c were re-anchored, and the plant run started before the fix was stopped (`g11-plants-stopped.log`).
  * *(2026-12-22, g2's second failure.)* Same host, exit 2: `acpserver/miniontask.go:144:15` and `:248:16`, `ErrorContext should be
    used instead (sloglint)`. The builder stopped under the same-step rule; the coordinator ruled the fix inside this pass, a lint fix
    in P3's Files with no change to scope or rows. Fixed with no suppression: the guard logs through `ErrorContext(ctx, …)` and the
    turn goroutine through `ErrorContext(context.WithoutCancel(ctx), …)`; the run goroutine's own log has no context in scope and
    `sloglint` did not flag it. `WithoutCancel` changes nothing that is logged: the Agent's handlers read no context, and
    `WithoutCancel` keeps the context's values. PLB14b and PLB14c were re-anchored again, and the 43 plants re-run on the final tree.
* **Not done.** `code-reviewer` (g15) on the staged diff: nothing is staged by this pass. The `waitAsked` minor (above).
* **Docs rows.** `docs/architecture.md` — fixed (the `acpserver` row: BR18's log, BR29); `acpserver` doc comments — fixed
  (`closeChildren`, the `minionTask` and `closeMinion` comments); `docs/README.md` — fixed (the 0089 MADR and PLAN rows, as a patch
  beside the other sessions' uncommitted rows).

### P3, pass 3 (2026-12-22)

A third build pass on P3, a deviation the owner ruled before any code. The coordinator's delta review of pass 2 (uncommitted, over
`12112ba`) returned FIX REQUIRED on one test gap: deleting the guard's given-up check (`acpserver/miniontask.go`, `minionTask.guardEnd`'s
`gaveUp` test) failed no test, so BR29's "never entered again" was untested. It named three small gaps: the background guard's wanted
entries omitted the opened mark, so a panic while writing it went unnamed in the warning (BR29); the parent's usage update, sent inside
the guard after the roll-up and the end landed, turned a panic there into a `failed` "internal error" outcome with an empty `missing`
while the parent's file recorded the run's real status (BR29); and the normal-path panic legs captured no log, so a second log of the
same panic failed no test (BR18, "logged once"). Logs are in `<scratch>/gobble-0089-p3h/`. Built on this macOS machine; every heavy
gate went through `run-on-host` to the host `pick-host` chose, or to the host named.

* **Base.** Pass 2's uncommitted tree over `12112ba`, copied to a scratch directory before any pass-3 edit (`snapshot.py`, `base/`)
  for the red runs. go-shared at `f415f1c`. 0090's uncommitted records and the other sessions' `docs/README.md` rows are untouched;
  0091's and 0085's records are committed and untouched.
* **Records first.** The MADR's 2026-12-22 pass-3 amendment paragraph; BR29's three dated amendments and BR18's one (each with its
  leg and plant); a dated line under "BR, continued. The owner's rulings on P3's code review"; the names table's row and note for
  `Agent.afterForegroundEnd`. This PLAN: the P3 deviation note, the Rows line, and the BR18 and BR29 table rows.
* **Built.** In P3's Files list; no file outside it (go-shared's Files mode over the 6 names pass 3 built or changed,
  `post_build_files.py`: exit 0, "files: 15 files from 6 symbols, 0 not in P3's Files list", `post-build-files.log`):
  * `acpserver/miniontask.go`: `guardEnd` decides by what landed. A panic after every wanted entry landed is logged once with its
    stack ("a panic after its end's writes was recovered; its end stands as written"), the guard gives up, no warning is written and
    it reports the end as standing, so the run keeps its end entry's status (BR29 amendment 3, chosen from BR29's own list of the
    end writes, which does not name the usage update, and BR18's note, "the run's end stands as written"). A panic before that is
    handled as pass 2 built it. `endBackground` wants the opened mark too when its session opened (amendment 2).
  * `acpserver/agent.go`: the test hook `afterForegroundEnd`. `acpserver/minion.go`: the foreground goroutine calls it right after
    its normal path's end, before `giveBack`, `run.finish` and the unbounded `waitTurn` (amendment 1's seam).
  * `acpserver/minionroll.go`: `writeRollUpThen`'s doc says the usage update it sends is not one of the end's writes.
  * Tests in `acpserver/miniontask_0089_test.go`: `TestMinionRun_0089/end_write_panics`' legs `foreground_reentered`,
    `background_opened` and `usage_update_after_end` (BR29); `panic_recovered`'s legs `foreground_turn` and `background_turn` log to
    a buffer and count the panic's lines through `loggedOnce` (BR18).
* **Rows.** Red first at the base copy (`base_red.py`, `red-base.log`, each leg alone; `foreground_reentered` left out there, a compile
  red, since `afterForegroundEnd` is new):
  * BR29 `background_opened`: `miniontask_0089_test.go:560: [BR29] 1 warning(s) that the end was not written, want one naming the
    opened mark, the report, the roll-up and the end: [… missing="report, roll-up, end"]`.
  * BR29 `usage_update_after_end`: `miniontask_0089_test.go:622: [BR29] the outcome "failed" (internal error), end(s) ["completed"],
    1 roll-up(s); want completed, as the one end entry records, and one roll-up` and `:629: [BR29] 1 warning(s) that the end was not
    written, want none: every entry landed: [… missing=""]`.
  * BR29 `foreground_reentered`: a compile red at the base; its assertion red from PLBR29e.
  * BR18 `foreground_turn` and `background_turn`: pass at the base (guards: pass 2 logs once); each held by its plant.
  * Green after the last change: `go test -count=1 -v -run '_0089$' ./acpserver/ ./subagent/`, exit 0, 130 `--- PASS`, no
    `--- FAIL` (`green-new.log`).
* **Plants.** go-shared's `plant.py` (shipped as an `--extra`) on a scratch clone through `run-on-host --with-git`, the 48 plants of
  `make_plants.py`: passes 1 and 2's 43, PLBR29b re-anchored on `endBackground`'s `want`, and pass 3's 5. On the native Windows
  laptop: exit 0, "plants: 48 run, 48 caught, 0 not caught" (`g11-plants.log`; the five new ones first on this macOS machine,
  `plants-new.log`, 5 of 5). Pass 3's own:
  * PLB14d (the foreground run goroutine logs the turn's panic again when it reads it): `[BR18] the panic was logged 2 time(s), want
    once with its stack`.
  * PLB14e (the background `recover` logs its panic twice): `[BR18] the panic was logged 2 time(s), want once with its stack`.
  * PLBR29e (the given-up check deleted): `[BR29] the roll-up was asked of the store 2 time(s), want once: the end's writes are never
    entered again`.
  * PLBR29f (the opened mark out of the wanted entries): `[BR29] 1 warning(s) that the end was not written, want one naming the opened
    mark, the report, the roll-up and the end`.
  * PLBR29g (the decision by what landed dropped): `[BR29] the outcome "failed" (internal error), end(s) ["completed"], 1 roll-up(s);
    want completed, as the one end entry records, and one roll-up`.
* **Gates.**
  * g1, this macOS machine: `go test -count=1 ./acpserver/ ./subagent/`, exit 0 (`g1.log`).
  * g2: `run-on-host --need windows -- make pre-add-check FILES="<the 22 Go files of the staging list>"`, on the native Windows laptop,
    exit 0, "go-precheck: 22 file(s) clean (gofmt, golangci-lint, govulncheck)", "No vulnerabilities found." (`g2.log`).
  * g3: `run-on-host --need any --no-wsl -- go test -count=1 ./...`, on a second native Windows laptop (`pick-host`'s choice), exit
    0, 41 packages `ok` (`g3.log`).
  * g4: `run-on-host --need linux --no-wsl --race -- env GOMAXPROCS=2 go test -race -count=50 -timeout 3600s -run
    '_0089$|^TestMinionLinkClosed_0076$|^TestMinionSharesMCP_0076$|^TestMinionRollUp_0076$' ./acpserver/`, on the Linux machine,
    exit 0, `ok … 833.174s`, no `DATA RACE` (`g4-race.log`): the changed turn and end paths, after the last code change.
  * g5: `run-on-host --need any --no-wsl -- make check-test-isolation`, on the second Windows laptop (`pick-host`'s choice), exit 0,
    "check-test-isolation: ok" (`g5.log`).
  * g7, this macOS machine, after this entry: `python3 scripts/check_records.py --check-all`, exit 0; `make markdownlint`, exit 0,
    "Linting: 67 files", "0 issues in 0 files"; both records linted on scratch copies with the record excludes removed, `HEAD`
    against the edited files (`lint_records.py`): the MADR 89 before and after, none new; this PLAN 306 before, 457 after, the 151
    new all MD004 (the `*` list markers the records use), no new rule; the README patch, applied to a scratch copy of `12112ba`'s
    README, adds no markdownlint finding (`lint_readme.py`: before 0, after 0, new 0); `git apply --cached --check`, exit 0
    (`g7-*.log`, `lint-records.log`, `lint-readme.log`).
  * g10, this macOS machine through `run-heavy`, after this entry: `--symbols --built P0,P1,P2,P3 --deleted-at 5cc4f77` over both
    records, exit 0, first line `check_claims.py: go-shared f415f1c`; the MADR 62 of 96 pass, 0 skipped, 34 `OTHER`; this PLAN 26 of
    28 pass, 2 skipped (P6's), 0 `OTHER`; no `FAIL` line (`g10.log`).
  * g13, this macOS machine: `make archtest`, exit 0; `make check-acpext-deps`, exit 0 (`g13-archtest.log`, `g13-acpext.log`).
  * g6, g16, `make race`: the pre-push host run. g15: the coordinator's.
* **Deviations.**
  * *(2026-12-22, a third build pass, owner-ruled.)* The delta review of pass 2 returned FIX REQUIRED (above). A third pass on one
    phase is a deviation; the coordinator prompted the owner with the evidence, and the owner ruled, quoted: **"Pass 3: gap plus the
    3 minors (Recommended)"**. Recorded in the MADR as BR29's three dated amendments and BR18's one before any code.
  * *(2026-12-22, amendment 3's choice.)* The brief offered moving the usage update out of the guard or deciding its outcome. Moving
    it out needs a second `recover` of its own on both paths (on the background path the end runs inside a deferred function, where
    an unguarded panic ends the process), and a panic there on the foreground normal path would still reach the top-level `recover`
    and fail a run whose end says `completed`. Deciding by what landed keeps one guard and makes the warning and the outcome agree
    with the parent's file; it is grounded in BR29's list of the end writes, which omits the update.
* **Not done.** `code-reviewer` (g15) on the staged diff: nothing is staged by this pass. Follow-up, outside the rows: a panic on the
  foreground run goroutine *after* its normal path's end landed in full (no panic in the guard) reaches the top-level `recover`,
  whose `endForeground` writes nothing more and returns `failed` "internal error", while the parent's file keeps the end's status;
  `foreground_reentered` does not cover it, since its guard gave up first. BR18's note ("the run's end stands as written") suggests
  the outcome should follow the file; not built here, for the coordinator to route. The `waitAsked` minor stays a follow-up.
* **Docs rows.** `docs/architecture.md` — checked, no change (its `acpserver` row names BR29's guard, whose shape is unchanged);
  `acpserver` doc comments — fixed (`guardEnd`, `endForeground`, `endBackground`, `writeRollUpThen`, the hook's field);
  `docs/README.md` — fixed (the 0089 MADR and PLAN rows, as a patch against `12112ba` beside the other sessions' uncommitted rows).

### P4, pass 2 (2026-12-22)

Pass 1 stopped at step 0 before any code, at `e33e8ad`, the tree unchanged: g10 exit 0; the Files mode over 39 symbols exit 1, 36
files outside P4's list; and five more cases from the step 0 read, C1 to C6 in all. The owner ruled, quoted: **"Apply all 6
recommended (Recommended)"**. This pass recorded the rulings, re-ran step 0 and stopped again before any code. Logs are in
`<scratch>/gobble-0089-p4b/`. Built on nothing: no Go file was written, nothing is staged.

* **Base.** `main` at `3c1bdfc`; `acpserver/`, `subagent/` and the 0089 records unchanged since `e33e8ad`. go-shared at `f415f1c`,
  gopls v0.23.0. A copy of the tree for red runs (`snapshot.py`, `base/`). 0085's, 0090's, 0091's and the next record's uncommitted
  files and the other sessions' `docs/README.md` rows are untouched.
* **Records first.** The MADR: the 2026-12-22 amendment paragraph; the section "BR, continued. The owner's rulings on P4's step 0"
  with BR32 to BR37, each the step 0 report's recommended option with its test and plant; dated notes on A9, A17, B20, E6, BR14,
  BR19 and M8; the names table's two P4 rows and their note. This PLAN: the top note, P4's note, its Files bullets, its Rows line and
  its table (A17, E6, M8 cells; rows for the foreground B4, E7 and DF2, and BR32 to BR37). Two implementation choices sit in BR33 and
  BR35 beside the report's names: `Tree.Lookup` returns a `Node` value, so no new type; `acpserver` binds a node's id to its run in an
  unexported per-root map gated by the lookup, which A17's restated leg uses to reach the spawn's guard through `Agent.treeHooks`.
* **g7 after recording**, this macOS machine: `python3 scripts/check_records.py --check-all`, exit 0; `make markdownlint`, exit 0,
  "Linting: 68 files", "0 issues in 0 files"; both records linted on scratch copies with the record excludes removed: the MADR 89
  before and after, none new; this PLAN 457 before, 460 after, the 3 new all MD004 (`g7-records-*.log`, `lint-records-step.log`).
* **Step 0, re-run.**
  * Files mode (`files_mode.py`: pass 1's 39 symbols less `acpserver/agent.go:liveSession`, as BR36 says, plus
    `subagent/tree.go:Written` and `subagent/tree.go:Node`, which BR33 changes), this macOS machine through `run-heavy`: exit 1,
    "files: 45 files from 40 symbols, 1 not in P4's Files list": `acpserver/personality.go is not in the Files list (from
    acpserver/extensions.go:extSession)` (`step0-files.log`). The file's `_gobble` handler calls `extSession`, whose body P4 moves
    onto `Agent.sessionFor` and whose signature it keeps; pass 1's scan had named the file under `liveSession` only.
  * g10, this macOS machine through `run-heavy`: `--symbols --built P0,P1,P2,P3 --deleted-at 5cc4f77` over both records, exit 0, first
    line `check_claims.py: go-shared f415f1c`; the MADR 65 of 99 pass, 0 skipped, 34 `OTHER`; this PLAN 26 of 28 pass, 2 skipped
    (P6's); no `FAIL` line (`step0-g10.log`). The P4 names the rulings add are cited outside the built phases and skipped until P4
    is built.
* **Stops**, each before any code, for the coordinator to put to the owner (`stop-report.md`, three options each):
  * *(C7, a row that cannot be met as written.)* L9 makes an ended minion's id "unknown session" (PLL9, "an ended run's node still
    found"), while three kept `_0076` legs that no ruling restates serve `_gobble/clone` or `_gobble/fork` of a minion after its run
    ended: `acpserver/minionbg5_0076_test.go` `clientLimitsAfterEnd` (R431), `acpserver/minionreleased_0076_test.go` (R459, R431)
    and R465's clone leg in `acpserver/minionentries_0076_test.go`, which BR34 keeps. Once minions leave `Agent.sessions` and are
    found through the trees, `Tree.End`'s removal makes one side fail.
  * *(C8, a file outside Files.)* `acpserver/personality.go`, above.
* **Not done.** The build: no test, plant, gate (g1 to g5, g13, g10 with P4 built) or race run. `code-reviewer` (g15).
* **Docs rows.** `docs/README.md` — fixed (the 0089 MADR and PLAN rows, as a patch against `3c1bdfc` beside the other sessions'
  uncommitted rows); `docs/architecture.md` and doc comments — open: no code changed.

### P4, pass 3 (2026-12-22)

* **Deviations.**
  * *(2026-12-22, a third build pass, owner-ruled, recorded before any other step of this pass.)* P4 pass 2 stopped at its step 0
    before any code on C7 and C8 (above). A third build pass on one phase is a deviation under "Passes"; the coordinator put it and the
    cases to the owner, who ruled, quoted: **"Reachable until closed (Recommended)"** (C7), **"Hybrid: one resolver + scope table
    (Recommended)"** (C8), **"Accept the 15 as proposed (Recommended)"** (the fifteen scopes) and **"Root-or-minion, refuse after end
    (Recommended)"** (the queue group). Recorded in the MADR as rows BR38 to BR42, with L8's and L9's dated notes and the names table's
    row, and here as the top note, P4's note, the Files bullet for `acpserver/personality.go`, the Rows line, the L8 and L9 cells and the
    table rows BR38 to BR42, and P5's note on BR38's follow-up. Files added to P4's scope: `acpserver/personality.go`.
* **Base.** `main` at `3c1bdfc`, then `72064a9` (another session committed the 0092 records and their `docs/README.md` rows
  during this pass; no file of P4's changed); `acpserver/` and `subagent/` unchanged since `e33e8ad`; pass 2's uncommitted 0089 records
  kept. go-shared at `f415f1c`, gopls v0.23.0. A copy of the tree for red runs (`snapshot.py`, `base/`). Logs are in
  `<scratch>/gobble-0089-p4c/`.
* **g7 after recording**, this macOS machine: `python3 scripts/check_records.py --check-all`, exit 0; `make markdownlint`, exit 0,
  "Linting: 68 files", "0 issues in 0 files"; both records linted on scratch copies with the record excludes removed, `HEAD` against
  the working copies: the MADR 89 before and after, none new; this PLAN 457 before, 474 after, the 17 new all MD004 (pass 2's 3 and
  this pass's 14) (`g7-records-*.log`, `lint-records-step.log`).
* **Step 0, re-run.**
  * Files mode (`files_mode.py`, pass 2's 40 symbols), this macOS machine through `run-heavy`: exit 0, "files: 45 files from 40
    symbols, 0 not in P4's Files list" (`step0-files.log`).
  * g10, this macOS machine through `run-heavy`: `--symbols --built P0,P1,P2,P3 --deleted-at 5cc4f77` over both records, exit 0,
    first line `check_claims.py: go-shared f415f1c`; the MADR 66 of 100 pass, 0 skipped, 34 `OTHER`; this PLAN 27 of 29 pass, 2
    skipped (P6's); no `FAIL` line (`step0-g10.log`).
* **Built**, in P4's Files list, before the stop: `subagent/tree.go` (BR33: `Tree.Lookup`, `Tree.WaitSlot`, `Tree.MarkWritten`,
  `Tree.Written`, the constants `WrittenOpened`, `WrittenReport`, `WrittenRollUp` and `WrittenEnd`, `Node.Done`, the field
  `Node.written`) and `subagent/tree_0089_test.go` (`TestTreeAPI_0089`'s legs `lookup`, `wait_slot`, `written`, `node_done`). No
  `acpserver` file was changed.
* **Rows.** BR33's four legs: a compile red at the base (`red-br33.log`: `tree_0089_test.go:1193:17: tr.Lookup undefined (type *Tree
  has no field or method Lookup)`), green after: `go test -count=1 -run TestTreeAPI_0089 -v ./subagent/`, the four legs `PASS`; `go
  test -count=1 ./subagent/` and `go vet ./subagent/`, exit 0; `gofmt -l subagent/`, empty.
* **Plants.** go-shared's `plant.py` on scratch clones, this macOS machine (`make_plants_br33.py`, `plants-br33.log`): "plants: 4 run,
  4 caught, 0 not caught":
  * PLBR33a: `[BR33] Lookup(m2) after its stop = {… Stopping:false …}, true; want it found, Stopping`.
  * PLBR33b: `[BR33] WaitSlot of the queued m2 after m1's end = <nil>, state Queued; want nil, Opening`.
  * PLBR33c: `[BR33] after the report, then the opened mark: 1, want both (11)`.
  * PLBR33d: `[BR33] Node.Done is still open after the owner's End`.
* **Stops**, before the `acpserver` build, for the coordinator to put to the owner (`stop-report.md`, three options):
  * *(C9, a row that cannot be met as written against kept tests.)* Each run is admitted through `Tree.Admit` (A9, A17), whose
    parent check (`subagent/tree.go` `Tree.parentOf`, A8, P1) refuses a parent id the tree does not hold with "This minion is
    stopping; it cannot start minions." Four kept `_0076` legs, which no ruling restates, start a depth-2 run through
    `minionRunner.Start` under a depth-1 minion with no live node: `TestMinionRollUp_0076/tree` (R68) and
    `TestMinionUsageLine_0076/nested_live` (R384) in `acpserver/minionentries_0076_test.go`, and
    `TestMinionSharesMCP_0076/abandoned_turn/left_during_parent_close` (R365) in `acpserver/minionshare_0076_test.go`, whose parent
    `openMinion` opened directly; `TestMinionAbortRetry_0076/abort` (R73) in `acpserver/minionshare_0076_test.go`, whose parent is
    a minion whose run has ended. Each fails at its spawn helper's `start` once P4 admits through the tree. Pre-existing in the
    record: at the base, `subagent.Levels`' pools know no parent; found by reading, before the `acpserver` build.
* **Not done.** The `acpserver` build and its tests, red runs and plants; the gates (g1 to g5, g13, g10 with P4 built); the race
  repeat; `code-reviewer` (g15).
* **Docs rows.** `docs/README.md` — fixed (the 0089 MADR and PLAN rows, as a patch against `HEAD`, beside the other sessions'
  uncommitted rows); `docs/architecture.md` and `acpserver` doc comments — open: the `acpserver` build did not run; `subagent`'s doc
  comments — fixed (the new names).
* **Deviation, after the stop** *(2026-12-22, recorded before any further step)*. C9 was P4's third stop; the coordinator reported it
  to the owner as a failure of the record, with the stop report's three options. The owner ruled, quoted: **"C9 fix + full P4 review
  (Recommended)"**. C9 is decided as option 1, written in the MADR as row BR43 (the section "BR, continued. The owner's ruling on P4
  pass 3's stop") with dated notes on A8, M8 and BR38 and a names-table row for `minionFixture.standIn`, and here as the top note, P4's
  note, the Files bullet for the four legs, the Rows line, the table row BR43 and P5's note. R73: a parent whose run has ended cannot be
  reproduced through the tree (A8 refuses it; from P5, B16 and L7 make it unreachable); R73's assertions do not read the parent's run
  state, so its leg takes a stand-in node for the ended minion once the run's node has gone, assertions unchanged; no open case. Files
  added to P4's scope: none (the three test files are listed). Before pass 4, a focused read-only missing-case review of everything P4
  still builds goes to the owner in one prompt. The tree API built in this pass (BR33) stands.

### P4, pass 4 (2026-12-22)

* **Deviations.**
  * *(2026-12-22, a fourth build pass, owner-ruled, recorded before any other step of this pass.)* P4 pass 3 stopped before the
    `acpserver` build on C9 (above); the owner ruled C9's fix and a focused, read-only missing-case review of everything P4 still
    builds before pass 4. That review found five conflicts, C10 to C14, three of which would have stopped this pass, and checked 64
    items clean. A fourth build pass on one phase is a deviation under "Passes"; the owner walked through the five and ruled, quoted:
    **"Names-table deletion row (Recommended)"** (C10), **"Narrow 'stopping' (Recommended)"** (C11), **"Wire Tree.Stop now"** (C12,
    which differs from the review's recommendation), **"Add both as recommended (Recommended)"** (C13, C14), and R73's premise note as
    the review wrote it. Recorded in the MADR as rows BR44 to BR49, with dated notes on A3, B2, E6, L25, MR1 and the names table, and
    here as the top note, P4's note, its Rows line and its table (A3, BR44 to BR47, BR49; the L25 and E6 cells), and P5's note and its
    B2 and T4 cells (BR46's move, BR48's hand-off). Files added to P4's scope: none. C12's scope, as the ruling asked: the `Tree.Stop`
    wiring L25 needs is one caller, `Agent.Cancel` in `acpserver/agent.go`, already listed; the run's own wait is woken by its own
    cancel through its binding, so `Tree.WaitSlot` (BR33) and the P5 rows MR1, B12 and T14 are unchanged beyond the dated notes that
    say what moved.
* **Base.** `main` at `72064a9`, then `f81c306` (another session committed the 0092 records during this pass; no file of
  P4's changed); passes 1 to 3's uncommitted 0089 records and BR33's tree API kept. go-shared at `dc7de41`, a records-only
  commit over the pinned `f415f1c` (`scripts/check_claims.py` and `scripts/plant.py` unchanged between them); gopls v0.23.0.
  A copy of the tree for red runs (`snapshot.py`, `base/`). Logs are in `<scratch>/gobble-0089-p4d/`.
* **g7 after recording**, this macOS machine: `python3 scripts/check_records.py --check-all`, exit 0; `make markdownlint`,
  exit 0, "Linting: 68 files", "0 issues in 0 files"; both records linted on scratch copies with the record excludes
  removed, `HEAD` against the working copies: the MADR 89 before and after, none new; this PLAN 457 before, 494 after, the
  37 new all MD004 (`g7-*.log`, `lint-records.log`).
* **Step 0, re-run against the amended Files.**
  * Files mode (`files_mode.py`, pass 2's 40 symbols), this macOS machine through `run-heavy`: exit 0, "files: 45 files from
    40 symbols, 0 not in P4's Files list" (`step0-files.log`).
  * g10, this macOS machine through `run-heavy`: `--symbols --built P0,P1,P2,P3 --deleted-at 5cc4f77`, exit 0; the MADR 71 of
    105 pass, 34 `OTHER`; this PLAN 28 of 30 pass, 2 skipped (P6's); no `FAIL` line (`step0-g10.log`).
* **Built**, in P4's Files list only: `subagent/pool.go` (`Levels`, `NewLevels`, `Levels.For` deleted), `subagent/pool_test.go`
  (`TestTree_0076` deleted with them), `subagent/tree.go` (a comment); in `acpserver`: `agent.go` (`liveSession.runs`;
  `Agent.sessionFor`, `sessionOrRefusal`, `holders`, `liveLocked`; `Agent.Cancel` with `cancelQueued`, BR46; the id guard in
  `createSession` and `open`; `minionIDs` deleted; `ListSessions`' live loop over roots; `takeSession` and `Agent.Close` over
  the holders; `Agent.treeHooks`, `Agent.beforeMinionEnd`), `minion.go` (`minionLink.minions`, `minionLink.pools` deleted,
  the tree made in `linkFor`; `minionRunner.admit`, Phase A under the guard; `minionTask.runForeground`; `descendants` over
  the holder; `takeMinions` deleted; `minionRun.guard`, `minionRun.node`), `minionbg.go` (`startBackground` through `admit`;
  `minionTask.runBackground` with `Tree.WaitSlot` and the node's `End` after `afterRunEnd`; `claimRun` keeps the place;
  `holdSlot`, `freeSlot` and `minionRun.release` deleted, g2's `unused` finding the review foresaw; `runsOf`, `trackedRun` and
  `tracked` read the tree), `miniontask.go` (the written set on the node, `toEnding`, `endNode` with the final
  `Tree.SetSpent`, `noteSpend`; `claimMinionTurn` against the holder), `minionconn.go`, `minionsession.go`, `minionusage.go`
  (`runStopping`, BR45), `minionroll.go`, `extensions.go` (`extScope`, `extScopes`, `extSession` taking the method,
  `refuseEnded`), `modes.go`, `peer.go`, `personality.go`; tests in the listed files and the new
  `acpserver/miniontree_0089_test.go`. `acpserver/export_test.go`: read, unchanged (its readers name roots).
* **Red at the base** (`base_red.py`, `make_red_legs.py`; `red-compile.log`, `red-legs.log`):
  * the pass's test files put into the base copy do not compile, the first lines: `minion_0076_test.go:147:14:
    f.a.sessionFor undefined (type *Agent has no field or method sessionFor)`, `minion_0076_test.go:158:13: l.minions
    undefined`, `minionbg3_0076_test.go:338:21: b.root.runs undefined (type *liveSession has no field or method runs)`: the red
    of every leg naming the tree, the holder or the hooks (A9, A17, A3's wired leg, L9, L25, BR46, E6, BR45, BR33's legs,
    BR34's and BR43's restated setups), whose assertion reds are their plants' below;
  * the legs that compile at the base, run there word for word: `[L8] err = <nil>, want a JSON-RPC error` (a root-only
    method served on a live minion, BR39, BR42); `[BR41] err = <nil>, want a JSON-RPC error` (the queue group served on an
    ended minion); `[R327] start: {"code":-32602,…"provider q cannot be built in this run…"}, want a run that ends failed
    (BR32)`; `[R374] start with the minion's first entry refused = {"code":-32603,…"append refused"…}, want a run that ends
    failed (BR32)`; `[B4] start: {"code":-32602,…}, want a run that ends failed (BR32)` (the foreground `open_fails` leg).
    The guards pass there: L9's `never_opened` and `closed`, BR38's `ended_reachable`, T8, F8, R447's two legs.
* **Green**, this macOS machine (g1): `go test -count=1 ./acpserver/ ./subagent/`, exit 0 (`g1.log`; again after g2's lint
  fixes, exit 0, `g1b.log`); `go vet`, exit 0; `gofmt -l`, empty.
* **Plants**, go-shared's `plant.py` on scratch clones of the working tree, this macOS machine (`make_plants.py`,
  `plants.json`, `plants.log`, `plants-rerun.json`, `plants-rerun.log`): 30 plants, 29 caught, 1 not caught.
  * Caught on the first run (25): PLA9 (`[A9] background false: the tree holds [s4] after the failed spawn, want no node`),
    PLA17b (`[A17] the run started after its drop never ended`), PLL8a, PLL8b, PLBR39a, PLBR39b, PLBR40, PLBR41, PLL9,
    PLBR38 (`[BR38] the ended minion s2 is not reachable`), PLL25, PLBR46 (`[BR46] onStop recorded [], want only s3's signal
    closed with CauseUser`), PLT8, PLE6 (`[E6] … shows "  general s2  p/m  running  cost unknown so far", want stopping`),
    PLBR45a on `end_written_shows_status` and on R447's `usageOwnEndNotStopping`, PLBR45b (`[R447] the run is untracked in
    the window between its end and its untrack`), PLA3, PLA14 (`[A3] the tree holds [s2 s3 s4] after the refusal, want the
    two admitted runs' nodes only`), PLE7f (`[E7] the spawn entry at -1, the end at 1`), PLB4f, PLBR34a on
    `lifecycleClaimantHeld`, PLBR34b (`[R465,R447] … "cancelled  $0.000", want stopping`), PLB30, PL65.
  * Caught on the re-run (3), after two fixes: PLA9r (R375's restated leg checked the node of `s2`, an id the start never
    took once the leg opened `m0` first; the leg now reads every id the counter gave: `[R375] the tree holds [s3] after the
    refused start`); PLBR34a on `lifecycleExpiryFreesSlot` (its want named the restated assertion's tag, while the leg fails
    first on its kept "tracked" assertion: `[R419] the expired minion is no longer tracked while its run goes on`); PLBR43a
    (R73's leg fails at its spawn under the stand-in, `f.session` finding no session for the depth-1 id: `--- FAIL:
    TestMinionAbortRetry_0076/abort`, a nil session at the leg's own spawn, not the abort's refusal).
  * **Not caught: PLBR43b**, "the closes' sweep takes every node of the root's tree as a run, a stand-in included". Two
    variants on scratch copies: a stub run for each holder minion with a live node and no binding added to
    `minionConn.tracked` (`plants.log`: "nothing failed"; R365's leg closes `m1`, the stand-in's minion, before the root's
    close, so the holder no longer names it), and the sweep waiting on `Tree.Shutdown`'s snapshot with `Tree.Wait` within
    the close's deadline (`plbr43b_probe.json`, `try-PLBR43b-dl.log`: the leg passes, the close only waiting out its
    deadline). In P4 `acpserver` holds no pointer to a node it did not admit, so no production change reaches a stand-in
    but `Tree.Shutdown`'s; none of the four legs, whose assertions BR43 keeps, observes a root's close with a stand-in. A
    stop for the owner (below).
  * PLBR44: on scratch copies of both records outside every work tree, the names-table row removed, g10 with P4 built
    (`--repo self=`, `plant_br44.py`, `plbr44.log`): exit 1, `FAIL … acpserver/minion.go minionLink.pools (line 344): no
    method or field minionLink.pools in acpserver in self's working tree` and the same for line 1408: caught.
* **Gates**, each once, with its host and exit status:
  * g1, this macOS machine: exit 0 (`g1.log`), and after g2's fixes exit 0 (`g1b.log`).
  * g2, `run-on-host --need windows -- make pre-add-check FILES="<the 25 Go files>"`, the Windows laptop: first exit 2, five
    golangci-lint findings, each fixed without a suppression (`g2.log`): `contextcheck` on `linkFor`'s `NewRunTree` (its
    context now the held `context.WithoutCancel(ctx)` the holder keeps), `modernize`'s `maps.Copy` in `Agent.Close`,
    `unconvert` in R374's restated leg, and pass 3's `errorlint` and `perfsprint` in `subagent/tree_0089_test.go`'s
    `wait_slot` leg (`errors.Is`, `errors.New`); then exit 0, "go-precheck: 25 file(s) clean (gofmt, golangci-lint,
    govulncheck)", "No vulnerabilities found." (`g2b.log`).
  * g3, `run-on-host --need any --no-wsl -- go test -count=1 ./...`, on the Windows laptop pick-host chose: exit 0, 42
    packages `ok` (`g3.log`); run on the tree before g2's five one-line fixes, which change no behaviour.
  * g5, `run-on-host --need any --no-wsl -- make check-test-isolation`, the Windows laptop: first exit 2, "FAIL
    github.com/maccavelli/gobble-cli/acpserver TestMinionLifecycle_0076", nothing written above the temp roots and nothing
    left in them (`g5.log`; the script kept no `go test` log, so the failing leg is not known). Probed there:
    `go test -count=5 -run '^TestMinionLifecycle_0076$' ./acpserver/`, exit 0 (`lifecycle-win.log`); the gate re-run on the
    same host with `--keep`, exit 0, "check-test-isolation: ok" (`g5b.log`). One failure in three full runs of that test on
    that host, and 50 under `-race` on the Linux machine passed: recorded, not explained; a follow-up below.
  * g13, this macOS machine: `make archtest`, exit 0; `make check-acpext-deps`, exit 0, "check-acpext-deps: ok"
    (`g13-*.log`).
  * g10, this macOS machine through `run-heavy`: `--symbols --built P0,P1,P2,P3,P4 --deleted-at 5cc4f77` over both records,
    exit 0, first line `check_claims.py: go-shared dc7de41`; the MADR 71 of 105 pass, 34 `OTHER`; this PLAN 28 of 30 pass, 2
    skipped (P6's); no `FAIL` line: `minionLink.pools`'s two cites checked at `5cc4f77` (BR44) (`g10.log`).
  * g7, this macOS machine, after this entry: `python3 scripts/check_records.py --check-all`, exit 0; `make markdownlint`,
    exit 0, "Linting: 68 files", "0 issues in 0 files"; the records on scratch copies, excludes removed: the MADR 89 before
    and after, none new; this PLAN 457 before, 521 after, the 64 new all MD004 (`g7-final-*.log`, `lint-records-final.log`).
* **Race repeat**, `run-on-host --need linux --no-wsl --race -- env GOMAXPROCS=2 go test -race -count=50 -run '^(…the 15
  tests P4 adds or changes…)$' ./acpserver/ ./subagent/`, the Linux machine: exit 0, `acpserver` 1115 s, `subagent` 1 s, no
  `DATA RACE` (`race.log`); run on the tree before g2's fixes.
* **Stop**, for the coordinator to put to the owner, three options each, recommended first: *(C15, a plant the ruled legs
  cannot catch.)* PLBR43b is not caught, and with BR43's four legs' assertions kept no plant of its kind can be: in P4 a
  stand-in node is reachable from production code only through `Tree.Shutdown`'s snapshot, and none of the four legs
  closes a root while a stand-in is live and asserts on that close. (1) *(Recommended)* One `_0089` leg under BR43,
  `TestMinionStandIn_0089/close_sweeps_no_stand_in` in `acpserver/miniontree_0089_test.go`: a root with a live stand-in and
  `closeWait` set to an hour is closed; the close returns at once and writes no end for the stand-in's id; PLBR43b
  restated as "the close's sweep waits on `Tree.Shutdown`'s snapshot with `Tree.Wait`", which holds that close to its hour.
  Cost: one leg, one dated note on BR43, P4's fifth pass (one test and one plant run). (2) Drop PLBR43b: BR43's "no run of
  the closes' sweep" held by construction (the sweep reads the holder's bindings, `minionConn.tracked`) and by PLBR43a, P5's
  step 0 re-reading it with `Shutdown`. Cost: a decided outcome without a plant for one phase. (3) Restate PLBR43b onto
  `Agent.trackedRun` ("a node with no binding taken as a run, marked") and assert on R384's or R68's line. Cost: a kept leg's
  assertion read differently, which BR43 rules out.
* **Not done.** `code-reviewer` (g15) on the staged diff: nothing is staged by this pass. Follow-ups, outside the rows: g5's
  one failure of `TestMinionLifecycle_0076` on the Windows laptop, its leg unknown, to be caught with `--keep` if it recurs;
  `subagent/doc.go`'s package comment still names `Levels` and says `acpserver` does not use the core yet, a file outside
  P4's Files.
* **Docs rows.** `docs/architecture.md` — fixed (the `subagent` row: `Levels` gone, the core wired; the `acpserver` row: the
  holder, `Agent.sessionFor`, the id guard, BR46's cancel, the scope table, the spawn under the guard and BR32's failed
  open, BR34's kept place, E6's `stopping` from the tree, T8); `acpserver` doc comments — fixed (`Agent.sessions`,
  `minionLink`, `Start`, `admit`, `runForeground`, `runBackground`, `claimRun`, `trackedRun`, `runsOf`, `tracked`,
  `stateOf`, `runStopping`, `unfinishedLines`, `extSession`, `extScopes`, `refuseEnded`, `refuseMinion`, `Cancel`,
  `closeMinion`); `subagent/doc.go` — open: outside P4's Files; `docs/README.md` — fixed (the 0089 MADR and PLAN rows, as
  a patch against `HEAD`, beside the other sessions' uncommitted rows).

### P4, pass 5 (2026-12-22)

* **Deviations.**
  * *(2026-12-22, a fifth build pass, owner-ruled, recorded before any other step of this pass.)* P4 pass 4 built every row,
    passed its gates and its race repeat, and caught 29 of its 30 plants; it stopped on C15 (above): PLBR43b, "the closes'
    sweep takes every node of the root's tree as a run, a stand-in included", is not caught, because no leg closes a root
    while a stand-in is live. A fifth build pass on one phase is a deviation under "Passes"; the coordinator put C15 to the
    owner with pass 4's three options, and the owner ruled, quoted: **"Add one test leg (Recommended)"** (option 1).
    Recorded in the MADR as BR43's dated note (its Test and Plant cells) and the top amendment note, and here in P4's Rows
    line and its BR43 table row. The ruling: one leg, `TestMinionStandIn_0089/close_sweeps_no_stand_in` in
    `acpserver/miniontree_0089_test.go` (listed in P4's Files): a root with a live stand-in and `closeWait` set to an hour is
    closed; the close returns at once and writes no end entry for the stand-in's id. PLBR43b is restated as "the close's
    sweep waits on `Tree.Shutdown`'s snapshot with `Tree.Wait`", aimed at this leg. Files added to P4's scope: none. No
    production file changes in this pass.
* **Base.** `main` at `f81c306`, unchanged since pass 4; passes 1 to 4's uncommitted work kept. go-shared at `dc7de41`.
  Step 0 is not re-run: no production file and no symbol changes in this pass, and the one test file is in P4's Files.
  Logs are in `<scratch>/gobble-0089-p4e/`.
* **Built.** `acpserver/miniontree_0089_test.go` only: `TestMinionStandIn_0089` with its leg `close_sweeps_no_stand_in`
  (`closeWait` set to an hour; a root whose depth-1 minion `m1`, opened directly, has a live stand-in from
  `minionFixture.standIn` is closed through `session/close`; the close must answer within the file's `defectBound`, 20 s,
  and the root's file must hold no end entry for `m1`). No other file changed.
* **Rows.** BR43's new leg: at the base its file does not compile (pass 4's `red-compile.log`; the leg names
  `minionFixture.standIn` and `liveSession.runs`, both new in P4), so its red is its plant's. Red under the restated PLBR43b
  (`red-plbr43b.log`): `miniontree_0089_test.go:439: [BR43] the root's close with a live stand-in did not return within 20s
  under a closeWait of 1h0m0s: it waited for the stand-in`. Green at the working tree, this macOS machine:
  `go test -count=1 -run '^TestMinionStandIn_0089$' -v ./acpserver/`, exit 0, `--- PASS: TestMinionStandIn_0089/close_sweeps_no_stand_in (0.01s)`
  (`green-leg.log`); `go vet ./acpserver/`, exit 0; `gofmt -l` on the file, empty.
* **Plants**, go-shared's `plant.py` on scratch clones of the working tree, this macOS machine through `run-heavy`
  (`make_plants.py`: pass 4's set with PLBR43b restated; `plants.json`, `plants.log`): "plants: 29 run, 29 caught, 0 not
  caught", exit 0; with PLBR44 (below), 30 of 30 caught. PLBR43b, restated: `CAUGHT PLBR43b [BR43]:
  miniontree_0089_test.go:439: [BR43] the root's close with a live stand-in did not return within 20s under a closeWait of
  1h0m0s: it waited for the stand-in`. The other 28 failed as in pass 4, PLA9r and PLBR34a as in its re-run, line
  numbers aside (`compare_plants.py`, `compare-plants.log`: "same 28, diff 1", the one PLBR43b).
  * PLBR44, re-run on scratch copies of both records as amended by this pass, outside every work tree, the names-table
    row removed, g10 with P4 built (pass 4's `plant_br44.py`; `plbr44.out`, `plbr44.log`): exit 1, two `FAIL` lines
    naming `minionLink.pools`, at the PLAN's lines 344 and 1409: caught.
* **Gates** this test-only change touches, each once, with its host and exit status:
  * g1, this macOS machine: `go test -count=1 ./acpserver/ ./subagent/`, exit 0, both `ok` (`g1.log`).
  * g3 for `acpserver`, `run-on-host --need windows -- go test -count=1 ./acpserver/`, the Windows laptop: exit 0, `ok`
    in 90 s (`g3-windows.log`).
  * g10, this macOS machine through `run-heavy`: `--symbols --built P0,P1,P2,P3,P4 --deleted-at 5cc4f77` over both
    records as amended by this pass, exit 0, first line `check_claims.py: go-shared dc7de41`; the MADR 71 of 105 pass, 34
    `OTHER`; this PLAN 28 of 30 pass, 2 skipped (P6's); no `FAIL` line (`g10.log`).
  * g7, this macOS machine, after this entry: `python3 scripts/check_records.py --check-all`, exit 0; `make
    markdownlint`, exit 0, "Linting: 68 files", "0 issues in 0 files"; the records on scratch copies, excludes removed:
    the MADR 89 before and after, none new; this PLAN 457 before, 540 after, the 83 new all MD004, as in passes 2 to 4
    (`g7-*.log`, `lint-records.log`).
  * Not run in this pass, outside the gates set for this test-only pass: g2 (the leg is `gofmt`-clean and
    vetted; golangci-lint has not run over it, so the pre-add check before staging still owes it), g5, and g13 (the
    only import added is the standard library's `time`, in a test file).
* **Race repeat**, `run-on-host --need linux --no-wsl --race -- env GOMAXPROCS=2 go test -race -count=50 -run
  '^TestMinionStandIn_0089$' ./acpserver/`, the Linux machine: exit 0, `ok` in 3.9 s, no `DATA RACE` (`race.log`).
* **Follow-ups**, outside the rows, carried from pass 4 and still open:
  * g5's one failure of `TestMinionLifecycle_0076` on the Windows laptop in pass 4, its leg not known (the script kept no
    `go test` log): unexplained; five runs of that test there and the gate's re-run with `--keep` passed, as did 50 under
    `-race` on the Linux machine. To be caught with `--keep` if it recurs.
  * `subagent/doc.go`'s package comment still names `Levels`, deleted in P4, and says `acpserver` does not use the core
    yet; the file is outside P4's Files, so it waits for a phase that lists it or an amendment.
* **Not done.** `code-reviewer` (g15) on the staged diff: nothing is staged by this pass.
* **Docs rows.** `docs/README.md` — fixed (the two 0089 rows, as a patch against `HEAD` carrying passes 2 to 5; the
  working copy holds other sessions' rows); `docs/architecture.md` — fixed in pass 4, no change for a test leg;
  `subagent/doc.go` — open: outside P4's Files (above).

### P4, pass 6 (2026-12-22)

* **Deviations.**
  * *(2026-12-22, a sixth build pass, owner-ruled, recorded before any other step of this pass.)* Pass 5 was built and its lint
    passed on a clean clone; the full code review (g15) over P4's uncommitted diff returned FIX REQUIRED. Important, against
    BR47: a run another claimant ended, an expiry's (R464) or a close's (R137), on either path, reports a spend of zero at its
    node's end, since `claimRun` keeps no spend and the run's own goroutine returns before `minionTask.noteSpend` when its claim
    fails. Minor, against R137: `endRuns` still skips a foreground run whose session has not opened, a clause from before BR32,
    so such a run at the close's deadline is left with a spawn and no end. And two open races: the window between a background
    run's `Done` and its `Tree.End`, and a close during a failed spawn, whose run's `done` the admission's failure paths never
    close. A sixth build pass on one phase is a deviation under "Passes"; the owner ruled, quoted: **"Pass 6: both fixes + probe
    the races (Recommended)"**. Recorded in the MADR as rows BR50 to BR53, with dated notes on BR47 and the names table (one
    row, the test hook `Agent.afterMinionSpend`), and here as P4's note, its Rows line and its table. Files added to P4's scope:
    none.
  * *(2026-12-22, after the probes.)* BR52's probe matched C11's design and is recorded on its row as decided. BR53's probe
    reproduced the window, and its row's dated note names the decided rows that give the outcome, A9 and L11; the ruling's
    brief named R137, E2 and BR42, none of which gives it (BR42 is L8's scope table), so the fix rests on A9 and L11 and the
    coordinator may want to confirm that reading. One case of BR53 stays P5's: a spawn append still running at the close's
    deadline that then succeeds is not claimed, so its run goes on past its root's close (L4 and L11, with the fence).
* **Base.** `main` at `f81c306`, unchanged since pass 4; passes 1 to 5's uncommitted work kept. go-shared at `dc7de41`.
  Step 0 is not re-run: every file changed is in P4's Files, and the one name added, `Agent.afterMinionSpend`, has its
  names-table row. Every gate ran on a scratch clone of `f81c306` holding only P4's files and this pass's README patch;
  the pass 5 code, copied the same way, is the red base. Logs are in `<scratch>/gobble-0089-p4f/`.
* **Built.** `acpserver/agent.go` (the test hook `Agent.afterMinionSpend`); `acpserver/minion.go` (`minionRunner.admit`'s
  spawn-append failure and commit-nil paths close the run's `done`; the spawn marked written; `minionRun`'s `spawned`,
  `claimSpend` and `kept`, with `spawnWritten`, `keepSpend` and `keptSpend`); `acpserver/minionbg.go` (`claimRun` skips a
  run whose spawn is not marked written and keeps its roll-up's spend, through `rollRun`, which now returns the roll-up,
  and `settleRun`; `endRuns`' foreground clause dropped); `acpserver/miniontask.go` (`minionTask.endNode` reports the kept
  spend when its task did not take the claim, waiting until the claimant has kept it, then runs the hook; `spendOf`,
  which `noteSpend` now calls); `acpserver/miniontree_0089_test.go` (`TestMinionSpend_0089`, `TestMinionCloseClaims_0089`,
  `TestMinionEndGap_0089`); `docs/architecture.md` (the `acpserver` row's claim clauses).
* **Probes and red**, this macOS machine, at the pass 5 code (`probe/`, `probe-a-gap2.log`, `red-close-claims.log`):
  * BR52: `TestMinionEndGap_0089`'s two legs pass at the pass 5 code: in the window the start is `Queued`, makes no model
    call and completes once the run's `Tree.End` gives the place back; with the queue full, the start is refused with A3's
    text. Decided as designed (the row's note).
  * BR53: `TestProbeBR53Orphan` (scratch only, never committed), `closeWait` 100 ms: "background=true … start err=append
    refused close took 102ms; root file: 0 spawn(s), 1 end(s) map[s2:interrupted], 1 report(s), 1 roll-up(s)";
    "background=false … close took 101ms; … 0 end(s)". Reproduced.
  * Red of the new legs at the pass 5 code: `[BR51,R137] the close wrote 0 end(s) of the opening foreground run, the last
    "", want one, interrupted`; `spawn_fails_in_close`, both legs: `[BR53] the root's close did not return within 20s
    under a closeWait of 1h0m0s: it waited for the run whose spawn failed`; `spawn_held_past_deadline/background`: the same
    under a closeWait of 1ns (its foreground leg passes there, where the old clause skips the run, and is red under
    PLBR53b once that clause goes). `TestMinionSpend_0089` does not compile at the pass 5 code (the hook is new); its
    assertion red is PLBR50's.
* **Green**, this macOS machine, on the clone: the three new tests, `-v`, every leg `PASS` (`green-new.log`); g1, `go test
  -count=1 ./acpserver/ ./subagent/`, exit 0, `acpserver` 62.7 s, `subagent` 0.6 s (`g1.log`); `go vet`, exit 0;
  `gofmt -l`, empty.
* **Plants**, go-shared's `plant.py` on scratch clones of the clone, this macOS machine through `run-heavy`
  (`make_plants.py`, `plants.json`, `plants.log`): "plants: 34 run, 34 caught, 0 not caught", exit 0. Pass 5's 29, four of
  them restated onto the anchors this pass moved, the same change each (PLA9, PLA9r, PLA3, PLA17b), all caught; and the five
  new: `CAUGHT PLBR50 [BR50]: … s2's node reported a spend of {Cost:0 Unpriced:0} at its end, want its roll-up's
  {Cost:0.003 Unpriced:0}`; `CAUGHT PLBR51 [BR51]: … the close wrote 0 end(s) of the opening foreground run`; `CAUGHT
  PLBR53a [BR53]: … did not return within 20s under a closeWait of 1h0m0s`; `CAUGHT PLBR53b [BR53]: … did not return
  within 20s under a closeWait of 1ns: the spawn's append is held`; `CAUGHT PLBR45b-gap [BR52]` (s2's node gone at hook
  `afterRunEnd`). PLBR44, re-run on scratch copies of both records with the names-table row removed (`plbr44.out`): exit 1,
  two `FAIL` lines naming `minionLink.pools`: caught. 35 of 35.
* **Windows, BR52**: `run-on-host --host <a Windows laptop> -- go test -count=200 -run '^TestMinionLifecycle_0076$'
  ./acpserver/` at the pass 5 code: exit 0, `ok` in 109 s (`lifecycle-win200b.log`); the first try on the other Windows
  laptop never ran, its copy failing on the network (`lifecycle-win200.log`, exit 75). Pass 4's one failure there stays
  unexplained.
* **Gates**, each once, on the clone, with its host and exit status:
  * g1, this macOS machine: exit 0 (above).
  * g2, `run-on-host --need windows -- make pre-add-check FILES="<P4's 25 Go files>"`, a Windows laptop: exit 0,
    "go-precheck: 25 file(s) clean (gofmt, golangci-lint, govulncheck)", "No vulnerabilities found." (`g2.log`).
  * g3, `run-on-host --need any --no-wsl -- go test -count=1 ./...`, a Windows laptop: exit 0, 41 packages `ok`, no `FAIL`
    (`g3.log`).
  * g5, `run-on-host --need any --no-wsl -- make check-test-isolation`, a Windows laptop: exit 0, "check-test-isolation:
    ok" (`g5.log`).
  * g13, this macOS machine: `make archtest` through `run-heavy`, exit 0; `make check-acpext-deps`, exit 0,
    "check-acpext-deps: ok" (`g13-*.log`).
  * g10, this macOS machine through `run-heavy`: `--symbols --built P0,P1,P2,P3,P4 --deleted-at 5cc4f77` over both
    records, exit 0, first line `check_claims.py: go-shared dc7de41`; the MADR 71 of 105 pass, 34 `OTHER`; this PLAN 28 of
    30 pass, 2 skipped (P6's); no `FAIL` line (`g10.log`).
  * g7, this macOS machine, after this entry, on the clone: `python3 scripts/check_records.py --check-all`, exit 0; `make
    markdownlint`, exit 0, "Linting: 67 files", "0 issues in 0 files"; the records on scratch copies, excludes removed: the
    MADR 89 before and after, none new; this PLAN 457 before, 563 after, the 106 new all MD004, as in passes 2 to 5
    (`g7-final-*.log`, `lint-records-final.log`). g10 re-run after the entry: exit 0, the same counts (`g10-final.log`).
* **Race repeat**, `run-on-host --need linux --no-wsl --race -- env GOMAXPROCS=2 go test -race -count=50 -run
  '^(TestMinionSpend_0089|TestMinionCloseClaims_0089|TestMinionEndGap_0089|TestMinionSpawn_0089|TestMinionLifecycle_0076|TestMinionUsageLine_0076|TestMinionUsageLine_0089|TestMinionEntries_0076|TestMinionStandIn_0089)$'
  ./acpserver/`, the Linux machine: exit 0, `ok` in 304 s, no `DATA RACE` (`race.log`).
* **Not done.** `code-reviewer` (g15) over this pass's delta: nothing is staged by this pass. Follow-ups, outside the rows:
  BR53's in-flight spawn that succeeds after its close (P5, above); `subagent/doc.go`'s package comment, still outside P4's
  Files.
* **Docs rows.** `docs/architecture.md` — fixed (the expiry clause: the claim's spend; the close clause: an opening
  foreground run claimed, a failed spawn not); `docs/README.md` — fixed (the two 0089 rows, as a patch against `HEAD`
  carrying passes 2 to 6); `subagent/doc.go` — open: outside P4's Files.

### P4, pass 7 (2026-12-22)

* **Deviations.**
  * *(2026-12-22, a seventh build pass, owner-ruled, recorded before any other step of this pass.)* The delta review of pass 6
    (g15) returned FIX REQUIRED on one test gap: `<-r.kept` in `minionRun.keptSpend` (`acpserver/minion.go`), BR50's wait for the
    claimant's spend, is exercised only by chance; the review's mutant, the wait deleted, failed 13 of 90 runs of
    `TestMinionSpend_0089`. It confirmed that A9 and L11 decide BR53, and named a pre-existing window that pass 6 narrowed: a
    background run's ticket is set in `startBackground` (`acpserver/minionbg.go`) after `minionRunner.admit` returns, while `admit`
    marks the spawn written before `Guard.Commit`, so a sweep that claims the run at its deadline in that window reads the ticket in
    `settleRun` unordered with its write and calls `Finished` on a zero ticket. A seventh build pass on one phase is a deviation
    under "Passes"; the owner ruled, quoted: **"Pass 7: test leg + ticket race (Recommended)"**, and on the authority for BR53,
    **"Accept A9 and L11 (Recommended)"**. Recorded in the MADR as BR50's dated note, row BR54 (decided by 0076-MADR R425) and
    BR53's dated note, and here as P4's note, its Rows line and its table. Files added to P4's scope: none.
  * *(2026-12-22, the fix's form.)* The ruling offered two fixes for BR54: the ticket set before the run is claimable, or the
    claim reading it under the lock that sets it. The second alone leaves a claimant that comes first finishing a zero ticket,
    and the parent's held call (`run.out`, `run.callID`) is set in the same window with the same race, so the first is built:
    `minionRun.started` takes the ticket, holds the call and sets both with the spawn mark in one section of the run's lock,
    after `Guard.Commit`. The mark therefore moves from before the commit to after it; BR53's dated note says what that means
    for its P5 case. A dropped commit (BR35) is never marked, so it needs no ticket undone.
* **Base.** `main` at `3ca4bf8` (0085 Phase 3 landed since pass 6's `f81c306`); passes 1 to 6's uncommitted work kept.
  go-shared at `dc7de41`. Step 0 is not re-run: every file changed is in P4's Files, and the one name added,
  `minionRun.started`, is unexported (the names table's dated note). Every gate ran on a scratch clone of `3ca4bf8` holding
  only P4's files and this pass's README patch, remade against `3ca4bf8`; pass 6's code, kept beside it, is the red base. Logs
  are in `<scratch>/gobble-0089-p4g/`. During the pass another session's commit moved `main` to `214b5a2` (0092 P1: the file
  access package and the 0092 records); it changes no P4 path and not the README, and the README patch checks clean against it.
* **Built.** `acpserver/minion.go` (`minionRunner.admit` no longer marks the spawn before `Guard.Commit`; it calls
  `minionRun.started` once the commit returns the node; `started`, after the type, per gocritic's `typeDefFirst`);
  `acpserver/minionbg.go` (`startBackground` no longer takes the ticket or holds the call; `settleRun`'s comment);
  `acpserver/miniontree_0089_test.go` (`TestMinionSpend_0089`'s legs `background_close_wait` and `foreground_close_wait`,
  with `rollHold`, `holdRollUp`, `spendLog.taken` and `parkedInKeptSpend`; `TestMinionCloseClaims_0089/start_window`);
  `docs/architecture.md` (the close clause: a run whose start has not finished is not claimed).
* **Red**, this macOS machine, the new legs at pass 6's code (`red-p6.log`): `start_window` fails, `[BR54,R425] once the run
  ended the root's inbox has 1 ticket(s) outstanding and 0 report(s) pending; want none outstanding and the run's one report
  pending`. `background_close_wait` and `foreground_close_wait` pass there, guards: pass 6 built the wait; their red is
  PLBR50-wait's (below).
* **Green**, this macOS machine (`green-new.log`, on the working tree; `g1.log`, on the clone): every leg of
  `TestMinionSpend_0089` and `TestMinionCloseClaims_0089` `PASS`; g1, `go test -count=1 ./acpserver/ ./subagent/`, exit 0,
  `acpserver` 61.5 s, `subagent` 0.5 s; `go vet`, exit 0; `gofmt -l`, empty.
* **PLBR50-wait's catch rate**, this macOS machine (`catch_rate.py`, `plbr50wait-rate.log`): the plant applied to a scratch
  copy of the clone, then 25 separate runs of `go test -count=1 -run '^TestMinionSpend_0089$' ./acpserver/`, each counted
  caught only when both `background_close_wait` and `foreground_close_wait` are among its `--- FAIL:` lines: 25 of 25 caught,
  each `[BR50,R137] s2's node reported a spend of {Cost:0 Unpriced:0} at its end, want its roll-up's {Cost:0.003 Unpriced:0}`.
  The two older close legs failed in 17 of the 25, as the review's 13 of 90 showed them to be chance. The copy was made before
  `started` moved below the type, a move of text only.
* **Plants**, go-shared's `plant.py` on scratch clones of the clone, this macOS machine through `run-heavy` (`make_plants.py`,
  `plants.json`, `plants.log`): "plants: 36 run, 36 caught, 0 not caught", exit 0. Pass 6's 34, two restated onto the anchor
  this pass moved, the same change each (PLA17b and PLBR53a: `run.started(a, job)` kept before admit's return), all caught;
  and the two new: `CAUGHT PLBR50-wait [BR50]: miniontree_0089_test.go:1002: [BR50,R137] s2's node reported a spend of
  {Cost:0 Unpriced:0} at its end, want its roll-up's {Cost:0.003 Unpriced:0}`; `CAUGHT PLBR54 [BR54]:
  miniontree_0089_test.go:1047: [BR54,R425] once the run ended the root's inbox has 1 ticket(s) outstanding and 0 report(s)
  pending; want none outstanding and the run's one report pending`. PLBR44, re-run on scratch copies of both records with the
  names-table row removed, outside every work tree (pass 4's `plant_br44.py`; `plbr44.out`): exit 1, two `FAIL` lines naming
  `minionLink.pools`, at the PLAN's lines 344 and 1434: caught. 37 of 37.
* **Gates**, each once, on the clone, with its host and exit status:
  * g1, this macOS machine: exit 0 (above).
  * g2, `run-on-host --need windows -- make pre-add-check FILES="<P4's 25 Go files>"`, a Windows laptop: the first run exited
    2 on one finding, `acpserver\minion.go:621:1: typeDefFirst: definition of type 'minionRun' should appear before its
    methods (gocritic)`, `started` having been placed above the type (`g2-first.log`); `started` moved below it, the re-run
    exit 0, "go-precheck: 25 file(s) clean (gofmt, golangci-lint, govulncheck)", "No vulnerabilities found." (`g2.log`).
  * g3, `run-on-host --need any --no-wsl -- go test -count=1 ./...`, a Windows laptop: exit 0, 41 packages `ok`, no `FAIL`
    (`g3.log`; an earlier run before the move, the other Windows laptop, the same, `g3-premove.log`).
  * g5, `run-on-host --need any --no-wsl -- make check-test-isolation`, a Windows laptop: exit 0, "check-test-isolation:
    ok" (`g5.log`).
  * g13, `run-on-host --need any --no-wsl -- make archtest`, the Linux machine: exit 0, `ok .../internal/archtest`
    (`g13-archtest.log`); `make check-acpext-deps` on this macOS machine: exit 0, "check-acpext-deps: ok" (`g13-acpext.log`).
  * g10, this macOS machine through `run-heavy`: `--symbols --built P0,P1,P2,P3,P4 --deleted-at 5cc4f77` over both records,
    exit 0, first line `check_claims.py: go-shared dc7de41`; the MADR 71 of 105 pass, 34 `OTHER`; this PLAN 28 of 30 pass, 2
    skipped (P6's); no `FAIL` line (`g10.log`).
  * g7, this macOS machine, after this entry, on the clone: `python3 scripts/check_records.py --check-all` and `make
    markdownlint`, and the records on scratch copies, excludes removed, only new findings reported (`g7-final-*.log`,
    `lint-records-final.log`); g10 re-run after the entry (`g10-final.log`). Their results are in the hand-back, since this
    entry cannot hold the result of a lint of itself.
* **Race repeat**, `GOMAXPROCS=2 go test -race -count=50 -run
  '^(TestMinionSpend_0089|TestMinionCloseClaims_0089|TestMinionSpawn_0089)$' ./acpserver/` on the clone: the Linux machine,
  `run-on-host --need linux --no-wsl --race`, exit 0, `ok` in 48.3 s, no `DATA RACE` (`race-linux.log`; a first run before
  `started` moved, the same, `race-linux-first.log`); this macOS machine through `run-heavy`, exit 0, `ok` in 26.9 s, no
  `DATA RACE` (`race-mac.log`).
* **Not done.** `code-reviewer` (g15) over this pass's delta: nothing is staged by this pass. Follow-ups, outside the rows:
  BR54's leg asserts the ticket; the parent's held call, moved into `started` with it, has no leg of its own in the window
  (a start held there inside a turn); BR53's P5 case, now with the window BR54 adds; `subagent/doc.go`'s package comment,
  still outside P4's Files.
* **Docs rows.** `docs/architecture.md` — fixed (the close clause: a run whose start has not finished is not claimed);
  `docs/README.md` — fixed (the two 0089 rows, as a patch against `HEAD` `3ca4bf8` carrying passes 2 to 7);
  `subagent/doc.go` — open: outside P4's Files.
* **g15 over pass 7 (2026-12-22): PASS WITH NOTES, commit.** One Important test gap: BR54's leg uses `jobOf(true)`,
  which sets `ParentCall` empty, so the held-call branch of `started` never runs there; a scratch plant setting
  `out`/`callID` after the spawn mark was not caught. **Owner ruling, 2026-12-22, verbatim: "Commit now, leg in P5
  (Recommended)".** P4 commits at pass 7; P5's first task is a `start_window` variant with a running parent turn and
  `ParentCall` set, asserting the call completes with the report, plus its plant (the call set after the mark). One
  Minor, not taken: the stack match in `waitClosed` is not run-scoped; no acpserver test runs in parallel, so a false
  hit is not reachable today. *(2026-12-22, P5 pass 2: that plant cannot be caught; the variant is BR59's, with PLBR59.)*

### P5, pass 1 (2026-12-22)

Step (A) only, read-only: P5's re-ground and a missing-case review at `2851de8` (P4 at `5589366`). Logs are in
`<scratch>/gobble-0089-p5a/` (`reground.log`, `report.txt`). Nothing written in the repository, nothing staged.

* **Re-ground** (a scratch script, `reground.py`): P5's section read; every production file it lists present; every symbol it deletes still
  present and every symbol it adds absent, as expected; the tree P5 builds on present (`subagent/tree.go` `Tree.Shutdown`,
  `Tree.Wait`, `Tree.Stop`, `Tree.BeginTurn`, `Hooks`).
* **Stops**, five, before any code (`report.txt`, three options each): Q1, the seven legs on "an ended minion not yet closed" (BR38,
  BR48); Q2, the stand-in's answer to a stop (BR43); Q3, P4's claim-path legs and plants against P5's deletions, and the spend of an
  abandoned run; Q4, BR54's held-call plant, uncatchable as ruled (the review's form passed the whole `acpserver` suite, `q5b.log`);
  Q5, an append in flight past the seal at the close's deadline (`session/jsonl/store.go` `fileLog.Close` against `fileLog.write`).
* **Not done.** Step (B), the build: no code, test, plant or gate.

### P5, pass 2 (2026-12-22)

A record pass, before any code, as the owner's Q3 ruling says. The owner ruled pass 1's five cases, quoted: **"Readable until closed
(Recommended)"**, **"Test helper ends the node (Recommended)"**, **"Record pass first (Recommended)"**, **"Same leg, catchable plant
(Recommended)"** and **"Store refuses after close (Recommended)"**. Logs and the staging list are in `<scratch>/gobble-0089-p5b/`.
No Go file was written; nothing is staged.

* **Base.** `main` at `2851de8`. Another session's uncommitted 0092 P3 work (`internal/**`, `session/jsonl/store.go` and the other
  files it lists, the 0092 records), the 0090 records and `docs/README.md` are untouched.
* **Records.** The MADR: the amendment paragraph; the section "BR, continued. The owner's rulings on P5's step 0" with BR55 to BR60,
  decided, and BR61 and BR62, open; dated notes on L16, L23, E9, BR38, BR43, BR48, BR50, BR51, BR53 and BR54; the names table's two
  rows (`Agent.afterEndWritten`; `fileLog.closed`), `liveSession.minions` on P5's row, and their note; "Open rows" with BR61's and
  BR62's options. This PLAN: P5's Files bullet, its two notes (the rulings; the 0092 routing note), six table rows and the plants
  note, the BR54 note above.
* **Missing-case check over P5 as amended** (read-only; `scan_deleted.py`, a name scan of every Go file for the names P5 deletes):
  two open rows. BR61: eight files outside P5's Files use a name P5 deletes (`acpserver/minionsession.go` among them, a production
  file), `Agent.closeMinion` is called by kept legs in six files and by production's open-failure path, and kept `_0076` legs in P5's
  Files rest on the expiry claim. BR62: `fileLog.Close` takes the mutex a stuck write holds, so the close's log close can outlast its
  deadline. BR55 also moves the holder's map onto the root (`liveSession.minions`), a consequence of the ruling that the coordinator
  may put to the owner with BR61.
* **Gates.** `make check-records` and markdownlint over scratch copies of both records; their results are in the hand-back, since
  this entry cannot hold the result of a lint of itself.
* **Not done.** The build. P5 waits for the owner's ruling on BR61 and BR62.

### P5, pass 3 (2026-12-22)

A record pass, before any code: BR61's, as the owner ruled. The owner's rulings, quoted: **"Accept both; mark proposed until closed
(Recommended)"** (pass 2's two additions), **"One more record pass (Recommended)"** (BR61) and **"Bound it by the deadline
(Recommended)"** (BR62). Logs, scripts and the staging list are in `<scratch>/gobble-0089-p5c/` (`scan.log`, `scan_deleted.py`) and
`<scratch>/gobble-0089-p5b/` (`staging-list.txt`). No Go file was written; nothing is staged.

* **Base.** `main` at `2851de8`, read from an archive of `HEAD` in the scratch directory. The other session's uncommitted 0092 P3 work,
  the 0090 records and `docs/README.md` are untouched.
* **Status.** The MADR was set `proposed` with a dated note on the first ruling, then back to `accepted`, dated 2026-12-22, once BR61
  and BR62 were decided and this pass's missing-case check left no row open.
* **Scan** (`scan_deleted.py`, read-only, every Go file at `2851de8`): each name the names table's P5 deletion row lists, `closeMinion`,
  `afterMinionTaken`, `afterForegroundEnd`, the fields `afterRunEnd` and `expiry`, `spawnWritten`, `keptSpend`, `keepSpend`, `stopOf`,
  the holder's helpers, and the fixture's accessor `.link()`; control `minionTask` = 22 (an empty tree: 0, exit 1, the scan's failing
  input). Seven `acpserver` files outside P5's Files: `minionsession.go` (production), `minionask_0076_test.go`,
  `minionbg2_0076_test.go`, `minionbg6_0076_test.go`, `minionrun_0076_test.go`, `miniontask_0089_test.go`, `turn_0089_test.go`. Pass
  2's count of eight included `acpserver/minion_0076_test.go`, which P5's Files already named for the helper; its "six files" calling
  `Agent.closeMinion` are five, with thirteen test calls (a count of `closeMinion(` per file). Every other hit is a generic word
  (`deferred`, `links`, `expiry`, `stopOf`) in prose or another package's own symbol, each read.
* **Records.** The MADR: the status line and two head notes; the section "BR, continued. The owner's rulings on P5 pass 2's open
  rows" with BR61a to BR61p; BR61 and BR62 decided in place; dated notes on L9, BR55, BR56, BR60, the `minionTask` and `liveSession`
  bullets, "Open rows" and the names table (four `session/jsonl` names, `liveSession.minionConn`, rows for `minionFixture.link` and
  `minionRunner.admit`, and their note). This PLAN: P5's Files bullet, its pass 3 note, the table rows BR61a to BR61p and BR62, and the
  plants note.
* **Missing-case check over P5 as amended** (read-only, against the new rows): two cases, both inside the new rows and fixed there:
  BR61a first had the root's close close every minion session at its step (5), an abandoned one under its still-running run included
  (against RS4 and L16), now closed by that run's `Ending`; and BR62 first read `fileLog.closed` only under the mutex, so an append
  begun after a deferred close could win the mutex once the stuck write returned, now refused before it waits (PLBR62c). One
  conditional stop is recorded for the build: PLBR17c on `root_closed` (BR61d (10)). No open row.
* **Gates.** `make check-records` and markdownlint over a scratch copy of `HEAD` with both records dropped in; their results are in the
  hand-back, since this entry cannot hold the result of a lint of itself.
* **Not done.** The build.

### P5, pass 4 (2026-12-23)

The build, step (B), on the owner's ruling, quoted: **"Confirm all, commit, build P5 (Recommended)"** (`closeMinion` deleted
outright, its callers restated or retired per row; `liveSession.minionConn`; `ErrCloseDeferred` the only new exported name;
`minionTask` the `Runner`, BR61c). Stopped at step 0, before any code, under "Rules for every phase": "A `FAIL` line, a cited name
that is neither at the working tree nor in the names table, or a file the scan names that the Files list lacks, stops the phase
before any code: the record is amended and re-approved, not worked around", and under "Stops": "a file outside Files; … a row that
cannot be met as written". No Go file, test, plant or gate was written or run against code; nothing is staged. Logs and scripts are
in `<scratch>/gobble-0089-p5d/`.

* **Base.** `main` at `cfabac2` (0092 P3 at `fb4300e`, 0087 P1b at `cfabac2`). The other session's `docs/README.md` edits and the
  untracked 0090 pair are untouched.
* **Re-ground** (read-only). `session/jsonl/store.go` at `cfabac2`: 0092 P3 changed `fileLog.create` and `fileLog.write`'s errors
  only; `fileLog`'s fields, `fileLog.Append`, `fileLog.Close` and `fileLog.write`'s shape are as BR60 and BR62 assume. In
  `acpserver`, 0092 P3 changed only `acpserver/sysprompt.go` and a new test; 0087 P1b changed no P5 path. Pass 3's name scan
  re-run at `cfabac2` (`scan_deleted.py`, `scan-cfabac2.log`): the same files hold the deleted names as at `2851de8`; control
  `minionTask` = 22.
* **BR61p's test, as the row writes it** (`files_mode_br61p.py`, `files-mode-br61p.log`): go-shared's Files mode (`dc7de41`,
  gopls v0.23.0) over the deletion row's names, `Agent.closeMinion`, `Agent.afterMinionTaken`, `Agent.afterForegroundEnd` and
  `minionFixture.link`, against P5's Files: exit 1, "files: 22 files from 24 symbols, 1 not in P5's Files list", one line,
  `FAIL …: P5: subagent/tool.go is not in the Files list (from acpserver/minion.go:minionRunner.Start)`. gopls reaches
  `subagent/tool.go` through the `subagent.Runner` interface; BR61c says the file is unchanged, but no Files bullet names it, so
  BR61p's outcome, "exit 0", is not met at the base.
* **Step 0 item 3, over the symbols P5 changes in behaviour** (`files_mode.py`, `files-mode.log`; 36 symbols, among them
  `Agent.Close`, `Agent.Cancel`, `Serve`, `fileLog.Append`, `fileLog.Close`, `closeTimeout`, `closeWait` and `Runner`): exit 1,
  "84 files from 36 symbols, 58 not in P5's Files list". Most are callers whose call does not change (40 `acpserver` tests calling
  `Agent.Close`); among them `acpserver/peer.go` (`Agent.Cancel`), `internal/cli/line.go` and `internal/cli/slash.go` (`closeWait`),
  `acpserver/serve_test.go` (`Serve`) and `subagent/tool.go`. No row says which are read and unchanged, as BR10 and BR13 did for P2
  and P3.
* **A file outside Files** (`find_golden.py`): E5's `TestMinionEntries_0089/v0_13_0_file` reads "a golden file written by
  `v0.13.0`". No such file exists under `acpserver/testdata/`, and neither record names its path or how it is made. Six test
  functions P5's table names have no file named for them: `TestMinionQueued_0089`, `TestMinionDepth2_0089`,
  `TestMinionMCPStop_0089`, `TestMinionForeground_0089`, `TestMinionEntries_0089` and `TestMinionCancelEndsToolTree_0089`.
* **The phase's size** (`size_p5.py`, `size.log`): 78 table rows, 103 plant names (some retired or carried from 0076), 31 test
  functions, 37 Go paths of which 22 are tests and 10 are `_0089` tests. P4, size M, took seven passes.
* **PLBR17c's conditional stop** (BR61d (10)): not reached; no code was built.
* **`TestMinionDelivery_0076/depth1_inbox`** (`acpserver/minionbg2_0076_test.go`): no P5 row names it; BR61c changes only its
  `Start` call. P5 rewrites `settleTurn`, `backgroundOf` and `awaitRuns`, which its depth-1 wait passes through. Not touched; a
  follow-up.
* **Not done.** The build: no code, test, plant or gate. The three cases above go to the owner.

### P5, pass 5 (2026-12-23)

A record pass, before any code, on the owner's rulings on pass 4's three cases, quoted: **"Record pass lists them (Recommended)"**,
**"Generate it from v0.13.0 (Recommended)"** and **"Split into four sub-phases (Recommended)"**. No Go file was written in the
repository; nothing is staged. Logs and scripts are in `<scratch>/gobble-0089-p5e/`.

* **Base.** `main` at `cfabac2`. The other session's `docs/README.md` edits and the untracked 0090 pair are untouched; this pass's
  index row is a patch, not an edit.
* **Files list** (ruling 1). P5's Files gains the bullet "added 2026-12-23 by P5 pass 5": `subagent/tool.go` and the 57 other files
  of pass 4's `files-mode.log`, each read and unchanged, grouped by the symbol that reaches it. The four named for a hard look:
  `acpserver/peer.go` forwards `endpoint.Cancel` to `Agent.Cancel` unchanged; `internal/cli/line.go` and `internal/cli/slash.go` bound
  the client's `session/close` by `closeWait`, whose doc comment alone changes; `acpserver/serve_test.go`'s three tests are guards of
  P5c. The store's callers were scanned for an append after a close of the same log (`append_after_close.py`, two hits, both a
  different log, read). None of the 58 is found to change. BR61p's Files mode re-run against the amended list
  (`files-mode-br61p-pass5.log`, the command of pass 4's `files_mode_br61p.py`) and pass 4's wider run over 36 symbols
  (`files-mode-wide-pass5.log`): their exits are in the hand-back, run after this entry was written.
* **E5's golden** (ruling 2), made once to prove it can be: a scratch clone at tag `v0.13.0` (`afec3e0`), one scratch test,
  `acpserver/zz_e5golden_scratch_test.go`, as P5d's "E5's golden" states it, and `make_e5_golden.py`, which runs
  `GOLDEN_OUT=<dir> go test -count=1 -run '^TestE5Golden_Scratch$' ./acpserver` in the clone: exit 0, `ok` in 3.0 s
  (`e5golden.log`). Written: the root's `2026-12-23T15-30-41-140Z_s1.jsonl`, 3467 bytes, sha256
  `e261df840656060bd10467a456089e6effc358860eba52030f9b67671cd0805b` (a header with cwd `/home/user/project`, the prompt entry, the
  `gobble.minion` spawn, a usage roll-up, the `gobble.minion_end` end and four messages), and the minion's
  `2026-12-23T15-30-42-624Z_s2.jsonl`, 2381 bytes, sha256 `589c6e321acea95a5c8de6da0c287c5c1f30a3f4499a092ea3eb7607a0416dbf`; two
  `.lock` files, not part of the golden. No host name, account name or machine path in either file. Not added to the tree: P5d adds
  its own run's output.
* **Split** (ruling 3): "The split into P5a to P5d" under P5, and four rows in "Phases at a glance". `p5_split_check.py` reads P5's
  table and plant names (ranges expanded) and each sub-phase's **Rows** and **Plants**: exit 0, "source: 78 rows, 111 plant names",
  P5a 7 rows and 7 plants, P5b 28 and 44, P5c 34 and 54, P5d 9 and 6 (`split-green.log`). Seen failing on a scratch copy with row A13
  and plant PLA13 doubled into P5a (`plant_duplicate.py`): exit 1, `FAIL row 'A13': doubled, in P5a, P5b` and
  `FAIL plant 'PLA13': doubled, in P5a, P5b` (`split-red.log`). Three placements depart from the ruling's family words, each for
  what its test needs at its sub-phase's commit, and go to the owner before P5b is briefed: BR61e, BR61g, BR61i, BR61k and BR61m in
  P5c; L10 and L14 in P5d; the one row "BR61f, BR61h, BR61j, BR61l" in P5b.
* **PLBR17c's conditional stop** moves with BR61d to P5b.
* **Follow-up.** `TestMinionDelivery_0076/depth1_inbox` (`acpserver/minionbg2_0076_test.go`), a Linux flake before P5 (about 1 run
  in 50 at `cfabac2`): its rate is measured with `-race -count=50` on the Linux machine at P5c's base and at its exit, since P5c
  rewrites `settleTurn` and `backgroundOf` and deletes `awaitRuns` (P5c's "The `depth1_inbox` measure").
* **Gates.** `make check-records` and markdownlint over a scratch copy of `HEAD` with both records dropped in; their results are in the
  hand-back, since this entry cannot hold the result of a lint of itself.
* **Not done.** The build.

### P5a, pass 1 (2026-12-23)

The build of P5a, on the owner's ruling, quoted: **"Confirm, commit, build P5a (Recommended)"**, which also confirms the split's three
placements (the dated note under "The split into P5a to P5d"). Stopped before any code, under "Stops": "a row that cannot be met as
written" and "an exported name this PLAN does not name". No Go file, test, plant or gate was written or run against code; nothing is
staged. Logs and scripts are in `<scratch>/gobble-0089-p5a-build/`.

* **Base.** `main` at `05a89e4`; no Go file changed since `cfabac2` (`git diff --stat cfabac2 05a89e4`: the two records and
  `docs/README.md` only), so P5 pass 5's Files-mode runs, both exit 0, hold for the code. The other session's `docs/README.md` edits and
  the untracked 0090 pair are untouched.
* **Record.** The dated note recording the owner's confirmation of the split and its three placements, quoted.
* **Re-ground** (read-only). `session/jsonl/store.go`: `fileLog`'s fields, `fileLog.Append` (it takes `fileLog.mu`, encodes, then calls
  `fileLog.write`), `fileLog.write` and `fileLog.Close` are as BR60 and BR62 assume. BR61c's 33 `minionRunner{` calls are in the ten
  test files it names, and the ten test files that hold a `.link()` call (BR61b's ten, the accessor's own file among them) are all in
  P5a's Files.
* **The stop: BR62's wired leg.** `TestMinionClose_0089/log_write_stuck_at_deadline` holds "one of [the root's] appends … at
  `fileLog.beforeWrite`", from an `acpserver` test. The hook is an unexported field of `session/jsonl`'s unexported `fileLog`, which no
  `acpserver` test can set. No other route exists without a name the names table lacks (`hold_route.py`, `hold-route.log`):
  `session/jsonl`'s production files export only `Store`, `Options`, `New`, `EncodeCwd`, `FileName` and `Store`'s and `fileLog`'s
  `session.Log` methods, none of which runs a caller's code under `fileLog.mu`; `session.Entry`'s 27 members are strings, pointers and
  `jsontext.Value`, so no entry's encoding can be held under `fileLog.mu`; and the names table gives `session/jsonl` one exported name,
  `ErrCloseDeferred` (the MADR's 2026-12-22 note on BR61 and BR62: "One exported name is added"). The `session/jsonl` legs
  (`held_past_deadline`, `free_closes_at_once`) reach the hook from inside the package and are not affected. The case goes to the owner
  with three resolutions.
* **A placement for the build, not a case.** BR61a sends "the claimant's context … with the claimant"; the claimant (`endRuns`,
  `claimRun`, `expireRun`) lives until P5b and P5c delete it, and `Agent.Close` reads it from `minionLink.ctx`. In P5a it moves to an
  unexported member of the root's `minionConn`, made by the same call that made the holder (R137 unchanged), and goes with the
  claimant. It is recorded here so that the next pass builds it so.
* **Not run.** Step 0's g10 and Files mode (`step0.py`) and the `depth1_inbox` base run (`-race -count=50` with `GOMAXPROCS=2` on the
  Linux machine) were queued, then cancelled while still waiting, before either started (`step0.log`: "nothing run", exit 130;
  `depth1-inbox-linux.log`: still queued at position 6), since the pass stopped before code and has no exit at which to measure.
* **Not done.** The build: no code, test, plant or gate. PLBR17c's conditional stop is P5b's.

### P5a, pass 2 (2026-12-23)

The build of P5a, on the owner's ruling on pass 1's stop, quoted: **"Test-only package, like 0092 (Recommended)"**. Stopped during the
build, before any `acpserver` change, under "Stops": "an existing test, golden or fixture needing a change no row names" (BR61a's
placement of the root's tree). Nothing is staged or committed. Logs, plants and probes are in `<scratch>/gobble-0089-p5a-build/p2/`.

* **Deviation (2026-12-23), recorded before code.** Pass 1's stop: BR62's wired leg could not reach `fileLog.beforeWrite`. The owner's
  ruling is the MADR's row BR63 and its dated names-table note: `session/jsonl/internal/seam` (`seam.BeforeWrite`,
  `seam.SetBeforeWrite`, under one `sync.RWMutex`), `session/jsonl/jsonltest` (`jsonltest.SetBeforeWrite`) and archtest rule 15
  (`checkRule15`, `jsonlTestPath`). P5a's Rows gain BR63 (8), its Plants PLBR63a and PLBR63b (9), its Files the six paths of the dated
  P5 Files bullet, and BR62's wired leg is restated to hold the root's write through `jsonltest.SetBeforeWrite` (P5a's dated note; the
  MADR's BR62 row, struck through and annotated). P5's table gains BR63's row. The option's "one names-table row" is three rows, one per
  package, since the table's Package cell names one package (`check_claims.py`: "the Package cell … is not one code span").
* **Built, uncommitted** (each file in P5a's Files): `session/jsonl/store.go` (`ErrCloseDeferred`; the unexported `errLogClosed`;
  `fileLog.closed`, an `atomic.Bool` set by `Close` and `CloseBy` before either waits for `fileLog.mu`; `fileLog.Append` reading it
  before and after it takes `fileLog.mu`; `fileLog.beforeWrite` then the seam's hook at `fileLog.write`'s entry; `fileLog.CloseBy`
  over `TryLock`, a goroutine and an `atomic.Int32` that decides whether the caller or `late` reports the close; `Close`'s body moved
  to `closeLocked`), `session/jsonl/fileclosed_0089_test.go` (`TestFileLogClosed_0089`, legs `written`, `unwritten`,
  `held_past_deadline`, `free_closes_at_once`; the assertion "an append after `CloseBy` is refused at once" is tagged `[BR62,BR60]`, since
  it holds BR60's refusal and BR62's read before the mutex), `session/jsonl/internal/seam/seam.go`,
  `session/jsonl/jsonltest/jsonltest.go`, `session/jsonl/jsonltest/jsonltest_test.go` (`TestSetBeforeWriteRestores`,
  `TestSetBeforeWriteConcurrent`), `internal/archtest/check.go`, `internal/archtest/check_test.go` (four rule 15 cases) and
  `internal/archtest/doc.go`. Not built: `acpserver` (E9, BR61a to BR61c, BR62's wired leg), and so BR61p's Files mode.
* **Checks on what was built** (this macOS machine): `go test -count=1 ./session/jsonl/...` exit 0 (`g1-jsonl.log`); `TestImportRules`
  exit 0 (`archtest-1.log`); `go build ./...` and `go vet` over both packages exit 0; `scripts/go-precheck.sh` over the eight Go
  files, gofmt and golangci-lint, exit 0 (`precheck.log`); `run-heavy -- env GOMAXPROCS=2 go test -race -count=50 -run
  'TestFileLogClosed_0089|TestSetBeforeWrite' ./session/jsonl/...` exit 0 (`race50-darwin-jsonl.log`; the Linux run waits for the
  exit). Plants through go-shared's `plant.py` (`dc7de41`), each on its own scratch clone (`plants-store-archtest.json`,
  `plants-store-archtest-2.log`, `plants-plbr63a-3.log`): **6 of 6 caught.** PLBR60: "[BR60] an append after Close was taken; want
  refused". PLBR62a: "[BR62] CloseBy did not return while the write was held". PLBR62b (the deferred goroutine returns at once; its
  first form, `_ = func`, did not compile and is not counted): "[BR62] late never ran after the write was let go". PLBR62c: "[BR62,BR60]
  an append after CloseBy waited behind the held write; want refused at once". PLBR63a (judged on `TestImportRules`, since it fails
  two rule 15 cases): "missing "acpserver imports …/session/jsonl/jsonltest"". PLBR63b: "unexpected edge" in `rule 15 module`. The
  first run named each test with a trailing `$`, which `plant.py` reads as part of the name; that run (`plants-store-archtest.log`) is
  not counted. Not run: PLE9, PLBR15, PLA7 (in `acpserver`).
* **The stop: BR61a's tree made at the root's open.** BR61a: "the root's tree, `liveSession.runs`, is made with the root at its open".
  The tree takes its hooks when it is made (`subagent.NewRunTree`'s `TreeConfig.Hooks`, from `Agent.treeHooks`, BR35), and four kept
  legs set `Agent.treeHooks` after their fixture has opened the root and before the first minion, where P4's `linkFor` made the tree:
  `TestMinionSpawn_0089/commit_before_go/drop_at_before_commit` and `…/drop_after_commit_noop` (`acpserver/miniontask_0089_test.go`,
  after `minionRoot`), `TestMinionClientLimits_0089/queued_id` and `TestMinionCloseClaims_0089/start_window`
  (`acpserver/miniontree_0089_test.go`, after `newBG`). A probe on a scratch clone of `05a89e4`, the root's tree made in
  `createSession` before its publish and `linkFor` keeping it (`probe_tree_at_open.py`, `probe-tree-at-open.log`), fails all four:
  "[A17] Start after a drop at BeforeCommit gave run s2, want it to fail with no run"; "[A17] a Drop after Commit removed the node, want
  it to do nothing"; `queued_id/session_cancel` fails; "[BR54] the start never reached hook AfterCommit" (after 10 s). The same four at
  `05a89e4` unpatched pass (`probe-tree-at-open-control.log`, exit 0). No row names a change to these legs, and a hook read at each call
  through the Agent would race the legs' own writes of `Agent.treeHooks` (`miniontask_0089_test.go` sets it to nil after `Start`
  returns, while the run goroutine reads hooks). The case goes to the owner with three resolutions.
* **Probed, not a case.** E9's seal set at every log close (`closeLiveKeep`) and checked in `liveSession.appendEntry`, with the root's
  tree shut at its `session/close` (`CauseClose`) and at `Agent.Close` (`CauseExit`), which BR61a's fence needs once `linkFor` goes:
  `go test -count=1 ./acpserver/` on the scratch clone with both, exit 0 in 64 s (`probe_seal_fence.py`, `probe-seal-fence.log`). The
  next pass builds them so: the shutdown is the fence's close where P4's `linkFor` refused a closed root, and P5b's `Shutdown` wiring
  replaces it.
* **Not run.** The CI steps (`make check-test-isolation`, `make race`, `make archtest`, `go mod tidy -diff`, the acpext tests, `make
  preflight` on this macOS machine and the Windows laptop, `go test ./...` there), step 0's g10 and Files mode, and the `depth1_inbox`
  count at P5a's exit: the pass stopped before P5a's exit.
* **Record gates** (g7, before this bullet was written): `python3 scripts/check_records.py --check-all` exit 0; `make markdownlint` exit 0
  (0 issues, the records excluded by its globs); both records linted on a scratch copy without the excludes against their `HEAD` text
  (`lint_records.py`, `lint-records.log`): 15 new findings, each MD004 on a `*` list item, the records' own list style (MADR v4), as
  the 711 at `HEAD` are.
* **Passes.** This is P5a's second build pass; a third is a record failure under "Passes" and needs the owner's word with the ruling.

### P5a, pass 3 (2026-12-23)

The build of P5a's rest, on the owner's ruling on pass 2's stop, quoted: **"Hooks before open + allow pass 3 (Recommended)"**. Pass 2's
work (BR60, BR62's store legs, BR63, the seam, `jsonltest`, archtest rule 15) is uncommitted in the tree and is built on, never
reverted. Nothing is staged or committed. Logs, plants and probes are in `<scratch>/gobble-0089-p5a-build/p3/`.

* **Deviation (2026-12-23), recorded before code: a third build pass, by the owner's word.** "Passes" makes a third build pass of
  one phase a record failure that stops for the owner; the owner allowed this one with the ruling above, whose option read: "Amend
  BR61a: the four tests pass their hooks before the root opens, through an unexported Options field; their assertions are unchanged.
  One record amendment and four tests' setup, then P5a pass 3." The MADR's BR61a row carries the dated amendment, and its names table
  a row for `Options.treeHooks` and `minionConn.ctx` with a dated note; P5a's section carries the dated note and the plant
  `PLBR61a-hooks`. No file joins P5a's Files: the four legs' files, their fixtures' and `acpserver/agent.go` are listed already.
* **Step 0** (this macOS machine, through `run-heavy`, before code; `step0.py`, `step0.log`, `step0b.py`, `step0b.log`,
  `br61p-files.log`). g10, `--built P0,P1,P2,P3,P4`: exit 0 (MADR 99 of 133 pass, 34 other, each a cite into another
  repository; PLAN 36 of 38 pass, 2 skipped as P6's). BR61p's Files mode over `Agent.closeMinion`, `Agent.afterMinionTaken`,
  `Agent.afterForegroundEnd` and `minionFixture.link`: exit 0, "15 files from 4 symbols, 0 not in P5's Files list". The Files mode
  over the wider set this pass changes (24 member symbols) named 9 files outside P5's Files, each a reader whose code and behaviour
  this pass does not change: 7 test files that call `New` (`acpserver/answers_test.go`, `auth_test.go`, `authsignin_test.go`,
  `extensions_test.go`, `modes_rules_test.go`, `prompt_test.go`, `rules_test.go`), whose calls are unchanged by `New` copying one
  more field, and 2 readers of `liveSession.runs` (`acpserver/extensions.go` `refuseEnded`, `acpserver/minionusage.go`
  `runStopping`), each of which reads the tree of a root that has a minion, which had a tree at P4 as it has one now. None was
  written. Listing them as read and unchanged, as P5 pass 5's ruling "Record pass lists them (Recommended)" did for 58 such files,
  needs the owner's word: see the hand-back. The type-level symbols (`liveSession`, `Options`) are left out of the run, as BR36 left
  `liveSession` out of P4's.
* **Built** (each file in P5a's Files): E9's seal (`liveSession.sealed`, an `atomic.Bool` set by `Agent.closeLiveBy` before the log
  closes, without waiting for `appendMu`; `liveSession.appendEntry` refuses under `appendMu` once it is set, before the log).
  BR61a: `Options.treeHooks`, copied by `New` into `Agent.treeHooks`; every root's tree made by `Agent.newRunTree` at its open
  (`createSession`'s root path and `open`, before the publish); `liveSession.minionConn` and `liveSession.minions` made once, under
  `Agent.mu`, by `Agent.connFor` (`linkFor`'s negotiation and liveness check; the claimant's context as `minionConn.ctx`), taken
  with each other by the root's close (`closeLinkBy`) and by `Agent.Close`; the root's tree shut, its fence, at the start of
  `closeTaken` (`CauseClose`) and in `Agent.Close` (`CauseExit`), so a start under a closed root is refused by `Tree.Admit` with A7's
  text; `Agent.links`, `minionLink` and `linkFor` deleted, each reader (`sessionFor`, `cancelQueued` through `Agent.holders`,
  `liveLocked`, `takeSession`, `descendants`, `closeChildren`, `releaseMinionTerminals`, `askRoot`, `runsOf`, `trackedRun`,
  `endRuns`, `minionConn.minionOf`, `openMinion`) reading the root's members. BR61b: `minionFixture.link` deleted; each
  `f.link().client` reads the root's `minionConn` through a new test helper, `minionFixture.rootConn` (under `Agent.mu`), and
  `sweptOf` takes the conn; `link_after_root_closed` restated, its assertions tagged `[R331,A7]`. BR61c: `minionTask` is the
  `subagent.Runner` (a `parent` field; `Start`, with `startBackground`'s body as its background path, `admit` and `Usable` its
  methods); `minionRunner` deleted; the 33 test calls (`br61c_calls.py`: 33) and the tool's offer become `&minionTask{a, parent}`.
  BR62's wiring: `closeTaken` closes a root's log through `Agent.closeLogBy`, which calls `CloseBy` through the unexported
  `logCloserBy` with the close's deadline (`deadline.at`); `ErrCloseDeferred` logs one warning naming the session and is no close
  error, and `late`'s error, when not nil, is logged. The four legs pass their hooks in `Options.treeHooks` before their root opens;
  `spawnDropAtBeforeCommit`'s `f.a.treeHooks = nil` after its start, which no longer reached the tree, is removed.
* **Deviation (2026-12-23): BR61b's reading of `f.link() != nil`.** *(Reverted in pass 4, on the owner's ruling "Keep f.link()"; see
  "P5a, pass 4".)* BR61b reads it as "whether the root's `liveSession.minions` holds
  a session". In `entriesSpawnAppendFails` (`acpserver/minionentries_0076_test.go`) the start fails before any session opens, so that
  reading skips the block that checks the node removed and the place given back, which would leave the leg's A9 checks vacuous.
  Each `f.link() != nil` reads `f.rootConn() != nil` instead, "a holder made, and not yet swept", BR61b's own gloss: the conn is made
  where P4 made the holder and taken where P4 swept it, so every leg's check runs as at P4. Recorded for the owner's confirmation.
* **Finding, not fixed: a fifth leg set its tree's limit after its root opened.** `spawnAppendFails`
  (`TestMinionSpawn_0089/spawn_append_fails`, `acpserver/miniontask_0089_test.go`) sets `f.a.limits.MaxConcurrent = 1` after
  `rollRoot` opened the root; with the tree made at open its pool has the default four slots, so its `slotFree` check holds whether
  or not the failed spawn's place was given back. The leg's row's plant, PLA9 (`Guard.Drop` skipped), is still caught by the leg's
  `heldIDs` check (plants, below). The leg is unchanged: no row names a change to it.
* **Red, then green** (this macOS machine, `go test -count=1`): E9, `TestSealedLog_0089/append_after_close_refused`, red at the base
  on its assertions (`red-e9.log`: "[E9] an append after the close succeeded, want it refused", "[E9] 1 append(s) reached the
  closed log, want none", "[E9] the session's tree gained 1 entr(ies) after its close, want none"), green after. BR62's wired leg,
  `TestMinionClose_0089/log_write_stuck_at_deadline`, red at the base (`red-br62-wired.log`: "[BR62] the root's close did not
  return while its log's write was held", after 20 s), green after. BR61a, BR61b and BR61c are placements, green after with their
  assertions unchanged (BR61b's `link_after_root_closed` restated), held by their plants. BR63 and BR60's and BR62's store legs are
  pass 2's, still green. `go test -count=1 ./acpserver/ ./session/... ./internal/archtest/`: exit 0 (`g1.log`; `acpserver` 62.6 s).
  `scripts/go-precheck.sh` over the 29 Go files, through `run-heavy`: exit 0 after `gofmt -w` of two files (`precheck.log`,
  `precheck-2.log`).
* **Plants** (go-shared's `plant.py` at `dc7de41`, each on its own scratch clone, this macOS machine through `run-heavy`;
  `make_plants.py`, `plants.json`, `plants-darwin.log`): 9 of 10 judged caught. PLE9: "[E9] an append after the close succeeded,
  want it refused". PLBR15: "[BR15] Negotiated true: request {…}". PLA7: "[R331,A7] a start under the closed root gave run false,
  minion: root s1 closed; want A7's refusal". PLBR61a-hooks-a: "[A17] Start after a drop at BeforeCommit gave run s2, want it to
  fail with no run"; -b: "[A17] a Drop after Commit removed the node, want it to do nothing"; -c: "[BR46] onStop recorded [], want
  only s3's signal closed with CauseUser"; -d: "[BR54] the start never reached hook AfterCommit". PLBR62a on the wired leg: "[BR62]
  the root's close did not return while its log's write was held"; PLBR62b on the wired leg: "[BR62] the root's log never closed
  after its held write returned: Store.Open stays refused". PLA9, the finding's check, was judged not caught only because
  `plant.py`'s selection also ran `TestMinionEntries_0076/spawn_append_fails`, which failed under it with "[R375] the slot was not
  freed: the tree still holds s2's node"; run leg by leg on a scratch clone (`pla9_check.py`, `pla9-check.log`), its own leg fails,
  "[A9] background false: the tree holds [s4] after the failed spawn, want no node", and so does the R375 leg, whose block BR61b's
  deviation above keeps live. Pass 2's six plants (PLBR60, PLBR62a to c, PLBR63a, PLBR63b) were not re-run: their files are
  unchanged by this pass but for `acpserver/agent.go`'s imports, PLBR63b's anchor.
* **Race repeats**, `GOMAXPROCS=2 go test -race -count=50` over the wired leg, E9's leg, the four legs and `link_after_root_closed`
  in `acpserver`, and `TestFileLogClosed_0089` and `TestSetBeforeWrite*` in `session/jsonl/...` (`race50.py`;
  `race50-selection.log` lists the six `acpserver` legs the pattern selects): this macOS machine, the gate tree, exit 0 and exit 0
  (`race50-darwin.log`); the Linux machine, the working tree, exit 0 and exit 0 (`race50-linux-2.log`).
* **`depth1_inbox` base rate** at P5a's code, the Linux machine, gate tree: `GOMAXPROCS=2 go test -race -count=50 -run
  TestMinionDelivery_0076/depth1_inbox ./acpserver/`: 0 failed, 50 passed (`depth1.py`, `depth1-linux-2.log`). Recorded, not fixed.
* **CI steps** on the gate tree (a `git clone --shared` of `05a89e4` with only P5a's 31 paths laid over it, `make_gatetree.py`;
  `ci_steps.py`): this macOS machine, `make preflight`: exit 0 (`ci-darwin.log`). The Windows laptop: the pwsh `make` check, `go
  test -count=1 ./...`, `go -C acpext test ./...` and `make preflight`: each exit 0 (`ci-windows-2.log`; the first dispatch,
  `ci-windows.log`, never ran: a one-word command, exit 127). The Linux machine (`ci-linux-2.log`): `make race`, `make archtest`, `go
  mod tidy -diff` for both modules and the `acpext` tests, each exit 0; `make check-test-isolation` exit 2, one failure,
  `TestMinionLifecycle_0076/claimant_held`: "[R464] 1 run(s) outstanding after the claim, want none" (`minionbg3_0076_test.go:869`).
* **Finding, pre-existing, not fixed: `claimant_held` fails now and then at `HEAD`.** `GOMAXPROCS=2 go test -count=200` of the leg on
  this macOS machine (`claimant_rate.py`, `claimant-rate.log`): at `05a89e4`, 1 failed of 200, with the same message; at P5a's gate
  tree, 0 of 200. The leg reads the inbox's outstanding count as soon as the claimed run's end is in the file, before the claim has
  finished its ticket; it is `lifecycleClaimantHeld`, which BR61f retires in P5b with the claimant. No row of P5a names it, and
  `make check-test-isolation` on the Linux machine is red on it until P5b or a ruling.
* **Not run.** Pass 2's six plants again; g3's full-module run on a host of its own (the Windows laptop's `go test ./...` and the
  Linux machine's `make race` and `make check-test-isolation` ran the module); g15, the code review, which is the coordinator's;
  the Linux `-race -count=50` on the gate tree rather than the working tree, which differs from it only in another session's
  `tool/builtin/shell_0087_unix_test.go` and records.
* **Passes.** This is P5a's third build pass, by the owner's word. Its exit waits on the owner for three points: listing the nine
  read-only files step 0's wider scan named; BR61b's `f.link() != nil` read as the root's `minionConn` (the deviation above); and the
  pre-existing `claimant_held` flake that keeps `make check-test-isolation` red on the Linux machine.

### P5a, pass 4 (2026-12-23)

A small pass applying the owner's rulings on pass 3's three points. Pass 3's work is uncommitted in the tree and is built on; only
what ruling 2 names is reverted. Nothing is staged or committed. Logs and plants are in `<scratch>/gobble-0089-p5a-build/p4/`.

* **Deviation (2026-12-23), recorded before code: pass 4, a fourth build pass of P5a, by the owner's word.** The rulings, quoted:
  (1) **"List them, read and unchanged (Recommended)"**: the nine files outside P5's Files that P5a reads but does not change join
  P5's Files as read and unchanged, as the 58 did. (2) **"Keep f.link()"**, not the recommended option: BR61b stays as written;
  pass 3's `rootConn() != nil` reading is reverted to `f.link() != nil`'s BR61b reading, and `entriesSpawnAppendFails`' A9 checks
  are accepted as vacuous until P5b, recorded as a dated note on BR61b and on P5b's scope. (3) Point 3 (`spawnAppendFails` sets its
  limit after its root opens, so its `slotFree` check is vacuous; PLA9 is still caught through `heldIDs`) was not ruled, and is
  recorded as a note for P5b beside point 2.
* **Records.** P5's Files: the nine files added (the PLAN's list, "added 2026-12-23 by P5a pass 4"); the count is 58 + 9 = 67 files
  read and unchanged, and the MADR's amendment of P5 pass 5 carries the dated note. BR61b's row carries the dated note of ruling 2
  and of point 3. P5b carries "P5b restores two failing checks". Pass 3's deviation above is annotated as reverted. No row, plant or
  state-table outcome changes: P5a's rows stay at 8 and its plants at 10.
* **Code** (`acpserver/minion_0076_test.go`, `acpserver/minionentries_0076_test.go`; no production file). `f.link()` no longer
  exists, so BR61b's reading is `minionFixture.holdsMinions` (new, under `Agent.mu`: `len(f.root.minions) > 0`, "the root's
  `liveSession.minions` holds a session"); the four `f.rootConn() != nil` reads that pass 3 had put where `f.link() != nil` stood
  read it (`minion_0076_test.go`: the wait in `linkClosedRootClosedWhileOpening`, the "left its link" check, and the refused-start
  check in `link_after_root_closed`; `minionentries_0076_test.go`: `entriesSpawnAppendFails`' A9 block). Every `f.rootConn().client`
  read stays: that is the `client` read, BR61b's other half. No assertion is loosened beyond ruling 2.
* **The A9 checks in `entriesSpawnAppendFails` are now vacuous**, shown on a scratch clone with PLA9 (`Guard.Drop` skipped on the
  spawn-append failure path; `pla9_check.py`, `pla9-check.log`, this macOS machine through `run-heavy`): `^TestMinionEntries_0076$/
  ^spawn_append_fails$` exit 0 (not caught: the failed start opens no session, so `holdsMinions` is false and the block is skipped);
  `TestMinionSpawn_0089/spawn_append_fails` exit 1, "[A9] background false: the tree holds [s4] after the failed spawn, want no
  node (after s3)" (and the same for background true); `TestMinionEntries_0076/spawn_append_and_close_fail` exit 1, "[R375] the
  tree holds [s3] after the refused start, its place held (BR32, A9)". PLA9 is therefore still caught by two other legs: the
  `heldIDs` check of `spawnAppendFails` (pass 3's finding, confirmed) and `spawn_append_and_close_fail`, which pass 3 did not name.
  A9 stays held; only that one leg's A9 block cannot fail.
* **Tests** (this macOS machine, `run-heavy`, `go test -count=1 ./acpserver/ ./session/... ./internal/archtest/`): exit 0
  (`tests-darwin.log`; `acpserver` 62.2 s). The Linux machine, `go test -count=1 ./acpserver/` through `run-on-host --need linux --no-wsl`: exit 0, `acpserver` 71.8 s (`tests-linux.log`).
* **Plants** (go-shared's `plant.py` at `dc7de41`, this macOS machine, `plants-p4.json`, `plants-darwin.log`): PLA7 on
  `link_after_root_closed` (BR61b's restated leg): caught, "[R331,A7] a start under the closed root gave run false, minion: root s1
  closed; want A7's refusal". PLA9 on `TestMinionSpawn_0089/spawn_append_fails` and `PLA9-entries` on the entries leg: judged "a
  failure names another row" by `plant.py`'s package-wide selection (`spawn_append_and_close_fail` fails, [R375]); the leg-by-leg
  run above is the record of what each leg does: `PLA9-entries` is **not caught by its own leg, as ruling 2 accepts**. PLBR61a-hooks
  and the others were not re-run: their files and anchors are unchanged but for the two test files here, which none of them touches.
* **Files mode** (`files4.py`, `br61p-files.log`, `--phase P5` over the 15 member symbols of pass 3 that still exist, the deleted
  ones, `Agent.links`, `minionLink`, `Agent.linkFor`, `minionRunner`, `minionFixture.link`, no longer scannable): exit 0, "81 files
  from 15 symbols, 0 not in P5's Files list". The wider run over pass 3's list (`files-mode.log`, 118 files from 25 symbols, 29 not in
  the list) names none of the nine; its 29 are the type-level symbols `liveSession` and `Options` reaching other readers, which pass 3
  left out of the run as BR36 left `liveSession` out of P4's.
* **Gates** (the gate tree, `git clone --shared` of `967d916` with the 31 paths laid over it): `make pre-add-check` exit 0
  (`precheck.log`); `make check-records` exit 0, "rows=164 fail=0 skipped=16" (`gate-check-records.log`; in the working tree it
  exits 2 on other sessions' records, 15 FAIL lines for records 0002 to 0092 outside 0089, none touched here); `make markdownlint`
  exit 0, "0 issues in 0 files" (`gate-markdownlint.log`). `gofmt -l acpserver` clean; `go vet ./acpserver` clean.
* **Not run.** The race repeats (no goroutine or timer test is new; the two test files changed read a field under `Agent.mu`); the
  Windows laptop; the rest of pass 3's gates, unchanged by a two-file test change.
* **Passes.** This is P5a's fourth build pass, by the owner's word. Its remaining open item is pass 3's pre-existing `claimant_held`
  flake that keeps `make check-test-isolation` red on the Linux machine until P5b or a ruling.

### P5b, pass 1 (2026-12-23)

The build of P5b, on the owner's word, quoted: **"Re-ground, read the pause point. Assess the ledger and resume all work"**, after
P5a's commit at `9086ba6` under **"Confirm, commit, build P5a (Recommended)"**. Stopped at step 0, before any code, under "Rules for
every phase": "A `FAIL` line, a cited name that is neither at the working tree nor in the names table, or a file the scan names that
the Files list lacks, stops the phase before any code: the record is amended and re-approved, not worked around", and under "Stops":
"an existing test, golden or fixture needing a change no row names". No file of the repository but this entry was written; nothing
is staged. Logs, the probe and its diff are in `<scratch>/gobble-0089-p5b-build/`.

* **Base.** `main` at `9086ba6`. The other session's `docs/README.md` edits and the untracked 0090 pair are untouched.
* **Step 0, item 3 (the Files mode)**, over the 25 symbols P5b changes (`step0.py`, `step0.log`; this macOS machine through
  `run-heavy`, go-shared `dc7de41`, gopls v0.23.0): exit 0, "53 files from 25 symbols, 0 not in P5's Files list".
* **Step 0, item 2 (g10): `FAIL` lines.** `--built P0,P1,P2,P3,P4` (`step0.log`): exit 1, seven `FAIL` lines, each a name P5a deleted
  and the records still cite outside a history region: the names row `minionRunner.admit` (MADR line 1176), `minionRunner.Start`
  (MADR lines 1642, 1710), `Agent.linkFor` (MADR lines 1651, 1672) and `minionRunner.startBackground` (PLAN lines 349, 1745). The
  names table gives each the deletion phase `P5`, which `--built` cannot list while P5b to P5d are unbuilt. With `--built
  P0,P1,P2,P3,P4,P5` (`g10-built-p5.log`): exit 1, fifteen `FAIL` lines, the thirteen names P5b to P5d build (`Agent.afterEndWritten`,
  `Agent.closingRoots`, `Agent.inputEnded`, `exitWait` and the others of P5's row) and `Agent.linkFor` twice, a cite the table's bare
  `linkFor` does not cover, so it follows `Agent`'s row. The symbol mode reads sub-phases (its `PHASE_RE` is `P\d+[a-z]?`, and a
  `#### P5a.` heading is a phase heading), so the cure is in the records.
* **A missing case: eight kept `_0076` legs contradict P5b's close, and no row names them.** A probe on a scratch clone of `9086ba6`
  (`probe-k6.diff`): `Agent.endRuns` claims nothing (K6: a run past the deadline is abandoned) and a run the close cancels ends
  `interrupted` (L2), nothing else changed; `go test -count=1 ./acpserver/` on this macOS machine: exit 1 (`probe-k6.log`). Its
  failures in legs a P5b row names, as that row says: `close_vs_goroutine_one_end` (BR61l), `panic_per_step/claimed_before_panic`
  (BR61n), `closed_before_claim/root_closed` (BR61d (10)), `TestMinionCloseClaims_0089/foreground_opening` and
  `TestMinionSpend_0089`'s four close legs (BR57, BR58). Its failures in legs no row names, all in
  `acpserver/minionbg3_0076_test.go` (`TestMinionLifecycle_0076`): `close_wait_expired_entries/background_deaf` and
  `…/foreground_deaf` (R137, R417: "the close wrote no end of minion s2"), `agent_close_writes_entries` (R417: "the parent's file holds
  the end "" for the minion, want interrupted before it closed"), `close_deepest_first` (R421), `close_drops_queued` and
  `reconcile_skips_tracked` (R429: each awaits a close-written end, the queued run's under a 1 ns `closeWait`),
  `reload_after_close_no_second_rollup` (R406), each "the close wrote no end", and `close_cancels_and_waits` (R84: "the end is
  "interrupted", want cancelled", against L2's "each writes `interrupted` itself"). X5 retires R137, R416, R417 and R419's claim, but
  no row retires or restates these legs, as BR57 and BR61 do theirs; the BR61 scan matched deleted names, and these legs call none.
  The case goes to the owner with three options.
* **Readings for the same prompt, not built.** (1) `closeSessionOn`'s steps (1) to (8), in P5b's Goal, include `Agent.closingRoots`,
  which L5's PLL5b and L13's `mcp_of_undrained_tree` need, while L26 and its legs are P5c's: read as P5b building the set inside steps
  (1) to (8) and P5c holding L26's legs, step (3)'s `inputEnded` half staying P5c's. (2) `acpserver` has no exported way to read a
  node's stop signal or to derive a run's context from its node's (`Node.stop`, `Node.ctx` unexported; the names table names no
  accessor): P5b would carry a close's cause to its runs through their binding, as BR46 does, and P5c's B12, B13 and MR14 ("a minion's
  claimed turn reads its node's signal") need an export no row names.
* **PLBR17c's conditional stop** (BR61d (10)), quoted: "if the build finds that leg refused by the context check alone, so that
  PLBR17c cannot fail, P5b stops for the owner with three options before its commit": not reached; no code was built.
* **Not run.** The build: no code, test, plant or gate; the two restored checks (`entriesSpawnAppendFails`' A9 block,
  `spawnAppendFails`' `slotFree`); `claimant_held`'s retirement (BR61f) and `make check-test-isolation`; the `depth1_inbox` count; the
  race repeats; the CI steps.
* **Passes.** This is P5b's first build pass; it stopped before code.

### P5b, record pass (2026-12-23)

A record pass before P5b's code, on pass 1's stop. No code, test or plant was written; only the two records changed. Nothing is
staged. Logs, the probe and the gate runs are in `<scratch>/gobble-0089-recpass/`.

* **Deviation (2026-12-23), recorded before code.** The owner's rulings, quoted: (1) **"Move P5 rows onto P5a-P5d now
  (Recommended)"**: every P5 row of the names table is assigned to its sub-phase and `Agent.linkFor` is added (BR65); (2) **"Record
  pass: row BR64 (Recommended)"**: a fuller probe first, then row BR64 naming each kept leg P5b's close contradicts, retired or
  restated with its reason, its test and its plant; (3) **"Confirm (a); add the export now (Recommended)"**: (a) P5b builds
  `Agent.closingRoots` inside its close steps (1) to (8) and L26's legs stay P5c's (BR66); (b) the export through which `acpserver`
  reads a node's stop signal is named now, a names-table row assigned to P5c with its test (BR67).
* **g10, red then green** (go-shared's `check_claims.py` at `dc7de41`, `--symbols --built P0,P1,P2,P3,P4,P5a --deleted-at 5cc4f77`
  over both records, on a scratch clone of `9086ba6` with only the two records laid over it). Before the edit (`red-g10.log`): exit 1,
  seven `FAIL` lines: the names row `minionRunner.admit` (MADR line 1176), `acpserver/minion.go` `minionRunner.Start` (MADR lines 1642,
  1710), `acpserver/minion.go` `Agent.linkFor` (MADR lines 1651, 1672) and `acpserver/minionbg.go` `minionRunner.startBackground`
  (PLAN lines 349, 1745). After the names table's move (`mid-g10.log`): exit 0, MADR "99 of 133 pass, 0 skipped, 34 other", PLAN "38
  of 40 pass, 2 skipped" (P6's two names, not built).
* **The names table's moves** (BR65; the MADR's dated note lists each name). P5a: the `session/jsonl`, seam, `jsonltest` and
  archtest rows, BR61a's amendment row, `liveSession.minionConn`, `liveSession.minions`, `liveSession.sealed` (each present at
  `9086ba6`; `liveSession.sealed` absent at `9086ba6^`); deleted: `minionFixture.link`,
  `minionRunner.admit`, `linkFor`, `Agent.linkFor`, `minionLink`, `minionRunner`, `minionRunner.Start`,
  `minionRunner.startBackground`, `Agent.links`, and `closeLink` and `runBackground`, already gone before P5a. P5b: `Agent.closeMinion`,
  `Agent.afterMinionTaken`, `Agent.afterForegroundEnd` (deleted), `Agent.afterEndWritten`, `Agent.abandoned`, `Agent.closingRoots`
  (built), `closeLinkBy`, `closeChildren`, `endTurns`, `deferMCP`, `endRuns`, `Agent.deferred`, `liveSession.leftTurns` (deleted).
  P5c: the ten turn, cancel and exit names (built), `Node.Signal` (built, BR67), and `minionRun.claim`, `claimRun`, `expireRun`,
  `turnExpiry`, `awaitRuns`, `waitTurn` (deleted). ~~`askGate` keeps `P5`: open (the MADR's "Open rows").~~
* **Deviation (2026-12-23), the owner's rulings on this pass's two open points, quoted:** **"Keep it (Recommended)"**: `askGate`
  leaves P5's deletion row; the root keeps its question gate, per G1, and no P5 row of the names table is left. **"Accept the window
  (Recommended)"**: `close_deepest_first`'s order has no guard between P5b's commit and P5c's; P5c's E8 test restores it (P5b's
  dated note). No row, plant or count changes.
* **The fuller probe** (BR64). Pass 1's `probe-k6.diff` (`Agent.endRuns` claims nothing, K6; a run the close cancels ends
  `interrupted`, L2) on a scratch clone of `9086ba6`, run over the whole module, `go test -count=1 ./...`, on one macOS machine
  `pick-host` chose through `run-on-host --need any --no-wsl` (`fullprobe.py`, `fullprobe.log`): exit 1, every failing test in
  `acpserver` (322 s); every other package `ok`, `internal/cli` and `llm/provider` included. The failing legs are pass 1's exactly: the
  eight BR64 names, and the legs P5b's rows already name (`close_vs_goroutine_one_end` both legs, BR61l;
  `panic_per_step/claimed_before_panic`, BR61n; `closed_before_claim/root_closed`, BR61d (10);
  `TestMinionCloseClaims_0089/foreground_opening` and `TestMinionSpend_0089`'s four close legs, BR57 and BR58). No other leg fails.
* **BR64**, in the MADR: retired `close_wait_expired_entries/background_deaf`, `…/foreground_deaf`, `agent_close_writes_entries`
  (X5; held by L3, L6, L15) and `close_deepest_first` (E8, P5c); restated `close_cancels_and_waits` (`interrupted`, L2, B13),
  `close_drops_queued` and `reconcile_skips_tracked` (`closeWait` 5 s, the queued run's own `interrupted` end, `s2` abandoned and not
  awaited) and `reload_after_close_no_second_rollup` (no end of `s2` in the sealed root's file, then R406's one roll-up and one end).
  Plants: `PLBR64a`, `PLBR64b`, and `PLL3b` on the reload leg.
* **BR66 and BR67**, in the MADR. `Node.Signal` (`subagent/tree.go`, `func (n *Node) Signal() *StopSignal`, beside `Node.Done`): its
  test `TestTreeAPI_0089/node_signal`, its plant `PLBR67`; `subagent/tree.go` and `subagent/tree_0089_test.go` join P5's and P5c's Files.
* **Recount.** P5b: rows 28 → 31 (BR64, BR65, BR66), plants 44 → 46 (`PLBR64a`, `PLBR64b`). P5c: rows 34 → 35 (BR67), plants
  54 → 55 (`PLBR67`). P5a and P5d unchanged. The MADR's state table gains four rows, each decided by the rulings quoted; the record
  stays `accepted`. ~~One names-table placement is open, `askGate`'s, with three options in "Open rows"; it does not block P5b's step 0,
  since g10 checks a `P5` deletion at the working tree, where `askGate` exists.~~ *(2026-12-23: closed, "Keep it (Recommended)", the
  deviation above; nothing is open.)*
* **Gates** (the same scratch clone with the two records laid over it): g10 exit 0; `make check-records` exit 0; `make markdownlint`
  exit 0 (`final-*.log`); after the two rulings above, the same three again, each exit 0 (`ruled-*.log`).
* **Not run.** The build of P5b; its pass 2 is next, its second and last build pass.

### P5b, pass 2 (2026-12-23)

The build of P5b, on the owner's rulings quoted in "P5b, record pass": **"Move P5 rows onto P5a-P5d now (Recommended)"**, **"Record
pass: row BR64 (Recommended)"**, **"Confirm (a); add the export now (Recommended)"**, **"Keep it (Recommended)"** and **"Accept the
window (Recommended)"**. Stopped during the build under "Stops", quoted: "an existing test, golden or fixture needing a change no row
names". Nothing is staged or committed. Logs and scripts are in `<scratch>/gobble-0089-p5b-build/p2/`.

* **Step 0** (`step0.py`, `step0.log`; run directly on this macOS machine, the queue's slot held by another session's gate run): g10,
  `--built P0,P1,P2,P3,P4,P5a` (BR65): exit 0, MADR "99 of 133 pass, 0 skipped, 34 other", PLAN "41 of 43 pass, 2 skipped". Files
  mode over the 25 symbols P5b changes, `--phase P5`: exit 0, "53 files from 25 symbols, 0 not in P5's Files list".
* **Built, uncommitted** (each file in P5b's Files, but the new `acpserver/minionclose_0089_test.go`, which is): `closeSessionOn`'s
  steps (1) to (8) in `Agent.closeSessionID` (the root out of `Agent.sessions` and into `Agent.closingRoots` in one section, BR66;
  `stopRoot`: `Tree.Shutdown(CauseClose)`, then each bound run stopped through `minionConn.stopRuns` with the close's cause, so it ends
  `interrupted`, L2, B13, DF3, and a run bound after it is stopped as it is bound, L4, L11; one deadline for the root's idle and the
  snapshot, `Tree.Wait`; `abandonRest`: logged by id, `Agent.abandoned`, each abandoned run's own log sealed, L3, RS5; `closeRoot`:
  the minions and the root's log closed once, `liveSession.closeOnce`, L5; `closeRootMCP` through `liveSession.mcpOnce`, L24, now when
  the snapshot drained, else by the drain hook `Agent.drained`, L13; step (8)'s compare-and-delete, L26); `Agent.Close` over the live
  and closing roots, every tree shut at once with `CauseExit` and one deadline for all (L6; its value stays `closeWait` until P5c's
  `exitWait`, L21); a minion's own close at its `Ending`, `Agent.ownClose` (L16, L23), then the hook `afterEndWritten` (BR55), on both
  run paths; a run stopped before its open ends without opening (L11); a sealed parent refused with A7's text (A13); the hooks
  `beforeClose`, `afterRemove`, `afterSeal`, `beforeEntry`, `afterEntry`, `beforeOpen` and `closedMCP`. Deleted: `Agent.closeMinion`,
  `afterMinionTaken`, `afterForegroundEnd`, `closeLinkBy`, `closeChildren`, `endTurns`, `deferMCP`, `closeDeferred`, `endRuns`,
  `Agent.deferred`, `liveSession.leftTurns`. Tests: BR61d's (2), (3), (4), (5), (6), (7), (8), (10) restated or retired as the row says;
  BR61f, BR61h, BR61j, BR61l retired; BR61n and BR61o restated; BR64's eight legs; BR57's spend and close-claims legs (BR58's
  `spendAbandonedByClose`, `foreground_opening` onto W1, `spawn_fails_in_close` at `OnStop`, the end-gap and `end_written_shows_status`
  legs at `afterEndWritten`); BR56's stand-in goroutine; BR55 (7) at `afterEndWritten`; `TestMinionClose_0089` moved to
  `acpserver/minionclose_0089_test.go` with its one kept leg, `log_write_stuck_at_deadline`.
* **Readings, recorded for the owner's confirmation with the stop.** (1) R331's and R337's kept legs (`TestMinionLinkClosed_0076`'s
  `agent_closed`, `turn_ended_before_log`, `turn_not_released`) end a directly claimed minion turn at a root's close; with `endTurns`
  deleted they failed (`t1.log`), so the close cancels each minion's claimed turn and waits for it within its one deadline,
  `Agent.cancelMinionTurns` and `awaitMinionTurns`, under M8; green after (`t2.log`). (2) `TestMinionSharesMCP_0076/abandoned_turn`:
  BR61d (9) retires four of its seven legs; the other three (`released`, `agent_closed`, `agent_closed_mid_close`) also hold R365's
  deferred servers and its warning, retired by X6, and are retired with them.
* **The appendMu question** (the P5a reviewer's): decided by the rows and built. K6 and X5 leave a close no write of its own: with
  `endRuns` deleted, `closeSessionID` and `Agent.Close` call no append, so no close waits on `appendMu`; the seal is set without it
  (E9), and the log's close waits for a stuck write only until the deadline (BR62).
* **The stop: a missing case.** L16's and L23's own close seals and closes a minion's log at its run's end (BR55: readable, "write
  nothing"), and six kept legs write to an ended run's minion; no row names them. `go test -count=1 ./acpserver/` (this macOS
  machine, `t3.log`, after BR56's helper; `gofmt -l` clean): exit 1, these six legs and no other: `TestMinionRollUp_0076/second_run_delta` (R225), `TestMinionPlanConsent_0076/compaction_gated` (R93),
  `TestMinionCompacts_0076` (R71) and `TestMinionConn_0089/extension_dropped` (BR24) each fail on a second direct turn, "session s2 is
  closed: the entry was not written"; `TestMinionAbortRetry_0076/abort` (R73, one of BR56's stand-in legs, "setup and assertions
  unchanged") fails on its depth-2 start under the ended, sealed parent, "The session is closing; no minion can start." (A13; without
  A13 the spawn's append is refused by the seal, A9); `TestMinionBackground_0076/start_fails/opened_append_fails` (R424, BR61d (1):
  "unchanged") fails on "the minion's session stays open", since BR55 keeps the closed session in its root's set. The record pass's
  probe applied K6 and L2 only, not the own close, so it did not reach them. The case goes to the owner with three options.
* **Exit blockers foreseen, not reached** (each for the same prompt): (a) BR55 item (2), R459's restated
  `TestMinionReleased_0076/turn_ends_after_claim`, needs the expiry gone (P5c): in P5b the turn's expiry still claims the run, so the
  leg is kept unchanged, as its sibling BR61k went to P5c; (b) PLBR17c (BR61d (10)): the root's close stops the run, so
  `closed_before_claim/root_closed` is refused by the context check as well as the liveness check, and PLBR17c cannot fail there, the
  recorded conditional stop; (c) PLL23, "closeLive without keep", cannot fail: a minion's `liveMCP` is `shared`, so `closeMCP` skips
  it with keep or without; (d) PLW1, "the opened entry appended past the seal", cannot fail on `open_after_deadline` or
  `foreground_opening`: an open released after the root's step (1) is refused at its publish (`minionInfoOf`, `createSession`), so no
  opened entry is attempted; (e) BR60's `spawn_held_past_deadline` legs `background_released` and `foreground_released`, which BR57
  says extend that leg, were not built in P5a.
* **Not done.** The new legs of K6/L3, A13, L1, L2, L4, L5, L6, L11, L13, L15, L16, L18, L20, L23, L24, W1, W3, DF3, G11, BR55's
  `own_close_keeps_readable`, BR59's `start_window_parent_call`; the two restored checks (`entriesSpawnAppendFails`' A9 block,
  `spawnAppendFails`' `slotFree`); the plants; `make check-test-isolation` (BR61f's retirement of `claimant_held` is in the tree, not
  yet run on the Linux machine); the `depth1_inbox` count; the race repeats; the CI steps; the gates.
* **Passes.** This is P5b's second build pass; a third is a record failure under "Passes" and needs the owner's word with the ruling.

### P5b, record pass 2 (2026-12-23)

A record pass on pass 2's stop, before pass 3. Only the two records changed; no code, test or plant was written, and pass 2's uncommitted code is untouched. Nothing is staged. Scripts and logs are in `<scratch>/gobble-0089-p5b-rec2/`.

* **Deviation (2026-12-23), the owner's rulings, quoted.** (1) **"Row BR68: restate them (Recommended)"**: row BR68 restates the six legs (the MADR's row). (2) **"R459 to P5c; BR60 in P5b (Recommended)"**: BR55 item (2), R459's leg, moves to P5c beside BR61k; BR60's `background_released` and `foreground_released` legs are built in P5b pass 3, extending `spawn_held_past_deadline` as BR57 says. (3) **"Re-aim all three (Recommended)"**: PLW1 holds at `Agent.afterOpen`, PLL23 targets the root's MCP, which is not shared, and PLBR17c targets the context check (P5's plant notes). (4) **"Confirm both; run pass 3 (Recommended)"**.
* **PLBR17c's conditional stop** (BR61d (10)): fired in pass 2 (the close cancels the run, so the context check refuses `root_closed` as well as the liveness check) and resolved by **"Re-aim all three (Recommended)"**: the plant and the leg's release point are re-aimed.
* **Readings confirmed** under **"Confirm both; run pass 3 (Recommended)"**: (i) the close cancels minion turns and waits for them within its one deadline, kept under M8 for R331 and R337; (ii) `TestMinionSharesMCP_0076/abandoned_turn`'s `released`, `agent_closed` and `agent_closed_mid_close` retire under X6.
* **Pass 3 authorised**, quoted: **"Confirm both; run pass 3 (Recommended)"**. Under "Passes" it is P5b's third build pass, run on the owner's word.
* **Recount.** P5b: rows 31 → 32 (BR68), plants 46 → 48 (`PLBR68a`, `PLBR68b`); PLW1, PLL23 and PLBR17c re-aimed, not added. BR60 stays P5a's row; its two legs are built in P5b and PLBR60 is re-run on them, not counted again. P5c: rows 35 and plants 55, unchanged; R459's leg joins it as BR55's item (2), a leg of a P5b row. P5b's Files gain `acpserver/minionperm_0076_test.go` and `acpserver/minionbg6_0076_test.go` (BR68). The MADR's state table gains one row, decided by the ruling quoted; the record stays `accepted`.
* **Gates** (a scratch clone of HEAD with only the two records laid over it): g10 `--built P0,P1,P2,P3,P4,P5a`, `make check-records` and `make markdownlint`, each exit 0 (`gate-*.log`).

### P5b, pass 3 (2026-12-23)

The third build pass of P5b, on the owner's word quoted in "P5b, record pass 2": **"Confirm both; run pass 3 (Recommended)"**, with **"Row BR68: restate them (Recommended)"**, **"R459 to P5c; BR60 in P5b (Recommended)"** and **"Re-aim all three (Recommended)"**. Built on pass 2's uncommitted code, which is kept. Stopped under "Stops", quoted: "a row that cannot be met as written" (BR59). Nothing is staged or committed. Logs are in `<scratch>/gobble-0089-p5b-build/p3/`.

* **Built, uncommitted** (every file in P5b's Files; no other file written). BR68's six legs, restated as the row says (`br68.log`, three runs, green): `second_run_delta` (`s2` opened directly, both turns direct, the first roll-up written by the leg); `compaction_gated` and `TestMinionCompacts_0076` (`s2` opened directly, two direct turns); `extension_dropped` (the first direct turn answers with no error); `abort` (`m1` opened directly and stood in; the depth-2 runs take `s3` and `s5`, since each session's open takes one id from the counter in `createSession` and each start one more); `opened_append_fails` (sealed, its log closed, still in its root's set, `_gobble/get_state` served; the leg awaits the node's end, since the own close runs after `Done`). BR60's legs `background_released` and `foreground_released` (`br60.log`): the root on a `session/jsonl` store, the spawn's append held in a `session.Log` wrapper after the seal's check; the start fails with "the log is closed", the root's file's bytes unchanged, `Store.Open` of the root succeeds. W1's hook: `Agent.afterOpen`, on a background run's goroutine after `openMinion` and before `writeOpened`, replaces pass 2's `beforeOpen` (`acpserver/agent.go`, `acpserver/minionbg.go`; the foreground run calls neither).
* **The two restored checks** (`restored.log`, green): (1) `entriesSpawnAppendFails` opens `m0` after the failed start, so `f.holdsMinions()`, BR61b's reading of the holder, is kept and the A9 block runs on `s2`; (2) `spawnAppendFails` passes `Subagents.MaxConcurrent: 1` in `Options` before the root opens, so the tree made at its open has one slot and `slotFree` can fail. Neither is yet seen failing on PLA9 (not done, below).
* **New legs** (`rep10.log`, each `-count=10` on this macOS machine, all 10 of 10 green but BR59's): `TestMinionClose_0089` `deaf_tool_abandoned`, `idle`, `within_deadline`, `spawn_races_close` (the tree hook `OnStop` wakes a racing start and holds `Tree.mu` 2 ms, past `sync.Mutex`'s hand-off bound, so a fence set in a second section of `Shutdown` hands the lock to it; the sleep decides no result), `two_closers` (`at_before_close`, `at_after_remove`, `during_wait`, `after_wait`), `close_during_spawn` (`at_after_admit`, `at_before_entry_dropped`, `at_after_entry`), `mcp_after_drain`, `root_turn_and_runs_one_deadline` (in a `testing/synctest` bubble: the close answers exactly one `closeWait` after it began), `abandoned_run_sends_dropped`, `open_after_deadline` (at `Agent.afterOpen`), `queued_at_close_interrupted` (`queued`, `opening`), `question_pending_at_close` (`session_close`, `agent_close`); `TestAgentClose_0089` `many_roots_one_deadline`, `mcp_of_undrained_tree`, `abandoned_returns_nil`, `mcp_closed_once`; `TestMinionSpawn_0089/sealed_parent_refused`; `TestMinionRun_0089` `own_log_sealed`, `own_close_ends_discovery_and_title`, `own_close_keeps_readable`; `closed_before_claim/root_closed` re-aimed (its hold let go once `OnStop` shows the close's stop of the run and the run is cancelled, `closeWait` an hour, the minion still in its root's set); `TestMinionCloseClaims_0089/start_window_parent_call`. `go vet ./acpserver` exit 0; `gofmt -l acpserver` empty.
* **The stop: BR59 cannot be met as written.** `TestMinionCloseClaims_0089/start_window_parent_call`, as the row states it, fails 8 runs in 10 (`rep10.log`): "[BR59,R91] the minion call's statuses [in_progress], want it completed by the run's own end". A debug run (`br59d.log`) read the root turn's updates once the run's node had ended: `isHeld("c1")` false, `isSealed()` true, no send error. The run's own end did complete the held call (`completeHeld` ran, which PLBR59 would prevent), but the root's turn had answered first, so its final update was dropped (ACP-22: nothing after the response). The root's close cancels the root's turn through the SDK (L18); with the run's start held at `AfterCommit`, before `minionRun.started` takes its ticket, and the root's `minionConn` taken at the close's step (5), the cancelled turn's `settleTurn` finds no run to wait for (`awaitRuns` reads `runsOf`, which reads the taken conn) and answers; a second call of the same reply, to the hold tool, is never run after the cancel (the debug run's hold never began). Whether the client sees the update is a race the run wins 2 times in 10. P5c's `settleTurn` reads the tree and skips `Stopping` nodes (T13), so P5c does not make it reachable. Three resolutions go to the owner: (1) recommended, a record pass restating BR59's R91 observation to what the run's own end controls: the held call completed on the turn's updates (`updates.isHeld` false once the run's node has ended), the report delivered from memory and its ticket finished (R425 unchanged), and a dated note that the client cannot see the final update once the close has answered the cancelled turn; PLBR59 is caught there (the call left held); cost: one record pass and one leg's assertion, then a fourth build pass for the gates; (2) make the client-visible update reachable: a cancelled turn's `settleTurn` waits, within the close's deadline, for a run its root's close stopped while it is bound to the turn's call; cost: a change to the cancel path P5c owns, a new row and its plants; (3) retire BR59's R91 half for a close-stopped run (its report reaches the parent at the next prompt from the inbox, B19, R425), keeping the leg's L11, B19 and R425 halves; cost: a record pass, and R91's completion in this window has no test. Doing nothing: the `acpserver` package stays red on this leg, and P5b cannot pass its exit.
* **The liveness reading, proven by reading** (record pass 2's open reading: "every path that takes a minion out of its root's set stops its run first"). The one write that takes minions out of a root's set is `closeRoot`'s (`acpserver/agent.go:776`, `s.minionConn, s.minions = nil, nil`); the set is otherwise only made (`acpserver/minion.go:65`) and added to (`acpserver/agent.go:1094`). `closeRoot` has two callers, each after `stopRoot` on the same goroutine: `closeSessionID` (`stopRoot` at `acpserver/agent.go:2389`, `closeRoot` at `:2407`) and `Agent.Close` (`:642`, then `:653`). `stopRoot` calls `minionConn.stopRuns` (`:688`), which sets `closing` and stops every bound run (`acpserver/minionconn.go:161`, `:165`, `stopByClose`: `Cancel`, whose `run.cancel` calls `stopPrompt`, `acpserver/minion.go:205`); a run bound after it is stopped as it is bound (`acpserver/minionconn.go:152`, `acpserver/minion.go:210`-`211`). `claimMinionTurn` has two production callers, each passing its run's own context (`acpserver/minionbg.go:327`, `acpserver/miniontask.go:318`), and refuses a cancelled context under `Agent.mu` (`acpserver/miniontask.go:366`) right after the liveness check (`:364`). So a claim that finds its minion out of its root's set reads, under `Agent.mu` taken after `closeRoot`'s section, a context already cancelled: the context check refuses it whether or not the liveness check is there, and no production path reaches the liveness check alone. The reading holds; it adds no plant.
* **Not done** (the stop ends the pass): the red runs at `916ccb0`, the 48 plants and the earlier phases' plants (go-shared's `plant.py` stops on a red baseline, and the package is red on BR59's leg), the two restored checks seen failing on PLA9, `make check-test-isolation` (BR61f's retirement of `claimant_held`), the `depth1_inbox` count, the race repeats, the CI steps on the three hosts, `make pre-add-check`, `make check-records` and `make markdownlint`.
* **Passes.** This is P5b's third build pass, run on the owner's word; a fourth needs the owner's word with the ruling on BR59.

### P5b, record pass 3 (2026-12-23)

A record pass on pass 3's stop, before pass 4. Only the two records changed; no code, test or plant was written, and passes 2 and 3's
uncommitted code is untouched. Nothing is staged. Scripts and logs are in `<scratch>/gobble-0089-br59rec/`.

* **Deviation (2026-12-23), the owner's ruling, quoted: "Restate R91 to the turn side; pass 4 (Recommended)".** Its option read: "A
  record pass restating R91's check to the completion the turn itself makes (the call is no longer held, the report comes from memory,
  R425 kept); PLBR59 is caught there. Then a 4th pass runs the plants, race repeats and every CI step." Row BR69 records it in the
  MADR; BR59's row and PLBR59 carry dated notes; P5's table gains BR69's row.
* **What was found** (pass 3's `br59d.log`, read at the working tree over `916ccb0`). The root's turn, cancelled by the SDK at the
  close (L18), answers before the run's own end: with the start held at `AfterCommit`, `minionRun.started` has taken no ticket, so the
  turn's `settleTurn` reads `s.inbox.Outstanding()` as zero, returns at once and seals its updates; the root's `minionConn` is taken
  at the close's step (5) besides, so `awaitRuns` would find no run. The run, let go after the close answered, holds `c1` on the sealed
  updates and its own end completes it there (`isHeld("c1")` false), but `updates.sendLocked` sends nothing after the seal: no
  completion update reaches the client, except in the 2 runs in 10 where the run's end comes first. P5c's `settleTurn` does not change
  this: at a `session/close` T4 decides "the turn stops and waits for no run", and T13's wait counts only nodes not `Stopping`, which
  the close's `Shutdown(CauseClose)` has made every run.
* **The restated check** (BR69's test cell). In `closeClaimsStartWindowParentCall` (`acpserver/miniontree_0089_test.go`), after
  `nodeEnded(t, "BR59", b.root, "s2")`: the model-call count (L11), the root file's report count (delivered from memory) and the
  inbox's counts (R425: none outstanding, one pending) unchanged; the `ListSessions` round trip, the `statusesOf(b.outer, "c1")` check
  and the final-update text check removed; added, `out := b.a.outOf(b.root)`, failing the leg on `out == nil`, on `!out.isSealed()`
  ("[BR59,ACP-22] …") and on `out.isHeld("c1")` ("[BR59,R91] the minion call c1 is still held on the turn's updates once the run's
  node has ended, want it completed by the run's own end"). `minionTask.endBackground` calls `deliverReport`, then `Inbox.Finished`
  and `minionRun.finish`, before `endNode`'s `Tree.End`, so a node seen ended has completed the call.
* **PLBR59, restated** (BR69's plant cell): in `Agent.deliverReport` (`acpserver/minionbg.go`), `run.completeCall(…)` runs only when
  `id != ""`; the seal refuses the report's append, `appendReport` returns `""`, and `c1` stays held: the leg fails on "[BR59,R91] the
  minion call c1 is still held …" in every run, whichever of the turn's answer and the run's end comes first, since nothing else
  completes the call (no close claims, K6; `closeWait` is an hour before the let-go; `settleTurn` waited for no run). Reasoned from the
  code in the tree; pass 4 sees it fail on a scratch copy.
* **Pass 4 authorised**, quoted: **"Restate R91 to the turn side; pass 4 (Recommended)"**. Under "Passes" it is P5b's fourth build
  pass, run on the owner's word. Its scope: build BR69's check, then pass 3's "Not done" list: the red runs at `916ccb0`, the 48 plants
  and the earlier phases' plants, the two restored checks seen failing on PLA9, `make check-test-isolation`, the `depth1_inbox` count,
  the race repeats, the CI steps on the three hosts, `make pre-add-check`, `make check-records` and `make markdownlint`.
* **Recount.** P5b: rows 32 → 33 (BR69); plants 48, unchanged (PLBR59 restated, not added); Files unchanged. P5a, P5c and P5d
  unchanged. The MADR's state table gains one row, decided by the ruling quoted; the record stays `accepted`.
* **Gates** (a scratch clone of `916ccb0` with only the two records laid over it, `gate.py`): g10 `--built P0,P1,P2,P3,P4,P5a`,
  `make check-records` and `make markdownlint`, each exit 0 (`gate-*.log`).

### P5b, pass 4 (2026-12-23)

The fourth build pass of P5b, on the owner's word quoted in "P5b, record pass 3": **"Restate R91 to the turn side; pass 4
(Recommended)"**. Built on passes 2 and 3's uncommitted code, which is kept. Stopped under "Stops", quoted: "an existing test,
golden or fixture needing a change no row names", and on plants the record names that cannot fail as written. Nothing is staged or
committed. Logs, plants files and scripts are in `<scratch>/gobble-0089-p5b-build/p4/`.

* **BR69, built.** `closeClaimsStartWindowParentCall` (`acpserver/miniontree_0089_test.go`): after `nodeEnded`, `out :=
  b.a.outOf(b.root)`, the leg failing on `out == nil`, on `!out.isSealed()` ("[BR59,ACP-22] …") and on `out.isHeld("c1")` ("[BR59,R91]
  the minion call c1 is still held on the turn's updates once the run's node has ended, want it completed by the run's own end"); the
  `ListSessions` round trip, the `statusesOf` check and the final-update text check removed; the model-call, file-report and inbox
  checks unchanged; its comment restated. The leg `-count=20`: exit 0 (`br69-20.log`). `go test -count=10 -timeout 4800s
  ./acpserver` on this macOS machine through `run-heavy`: exit 0, 841 s (`acp-count10-darwin-2.log`; the first try,
  `acp-count10-darwin.log`, hit `go test`'s default ten-minute limit with no test failed, and is not counted).
* **PLBR59, seen failing** on a scratch copy of the gate tree (`plbr59_repeat.py`): `-count=10 -v`, exit 1, 10 runs failed of 10,
  each on "[BR59,R91] the minion call c1 is still held …" (`plbr59-repeat.log`); and in go-shared's `plant.py`, caught on its leg.
* **Red at `9086ba6`, then green** (`red_green.py`, 45 legs, one `go test` each). Red: a scratch clone of `9086ba6` with P5b's test
  files laid over it does not compile (eight test seams undefined, `red-compile.log`); with the eight added as inert fields, never
  read or called (`inert_seams.py`), 32 legs fail on their assertions, covering 26 rows: K6/L3, A13, L1, L2, L4, L5, L6, L11, L13, L15,
  L16, L18, L23, L24, W1, DF3, G11, BR55, BR57, BR58, BR61d (`closed_before_claim/root_closed`), BR61n, BR61o, BR64 (four legs),
  BR66, BR68 (`opened_append_fails`) (`red.log`). Thirteen legs pass at `9086ba6`, guards as their rows say: L20, BR56, BR57's
  kept `spawn_fails_in_close`, `spawn_held_past_deadline` (BR60's legs) and `start_window`, BR59/BR69 (at the base the claimant
  completes the call), BR61d's L9, BR31 and R332 restatements, and BR68's five second-turn and abort legs. Green: all 45 on the gate
  tree, exit 0 (`green.log`).
* **The two restored checks, seen failing on PLA9** (`probe-pla9.log`): `spawnAppendFails` fails on "[A9] background false: the
  failed spawn's place was not given back" (its `slotFree` check, line 284) as well as on `heldIDs`; `entriesSpawnAppendFails`
  fails on "[R375] the slot was not freed: the tree still holds s2's node" (its A9 block, run on `s2`). Both caught in `plant.py`.
* **Plants** (go-shared's `plant.py` at `dc7de41`, command plants on each plant's own leg, want its own FAIL line or row tag; this
  macOS machine through `run-heavy`; `make_plants.py`, `plants.json`, `plants-darwin.log`; `make_round2.py`,
  `plants-round2.json`, `plants-round2-darwin.log`; `probe_plant.py`, `probe/`). **P5b's own: 36 of 40 caught.** Of the 48 named,
  PLL4x is named only and the seven retired are not run; PLBR45b is run restated (`Tree.End` before `afterEndWritten`) on three legs,
  PLL3b on three. PLL11 fails its leg on "[L11] the root's close did not return …", then the binary times out in the leg's cleanup,
  so the line shows only with `-v` (`probe/PLL11.log`); PLL20 is re-aimed to its record text, "the question sent to the client"
  (its two guards, the liveness refusal and the run's stop, each bypassed), caught in round 2. **Not caught: PLL4, PLBR55b, PLL9,
  PLBR53a** (the stop below). **The earlier phases' plants on changed files: 34 of 38 caught** (37 whose anchors apply, and PLB3
  re-aimed past P5b's open path; PLBR29b's text named `writtenEntry`, renamed before P5b, run with today's `subagent.Written`; PLB4f
  as PLL11, `probe/PLB4f.log`; PLBR21's mutation, `closeMinion` deleted, is PLBR68b's). Not caught: PLB30c (its leg's premise, the
  close's claim, retired by BR61n), PLBR23 (`connFor`'s root check; P5a's fence refuses first, at `Tree.Admit`), PLBR45b and
  PLBR45b-gap on `afterRunEnd` (their legs moved to `afterEndWritten`; the restated PLBR45b is caught on both). Not run: eight
  retired with the claimant (PLBR50, PLBR50-wait, PLBR51, PLBR53b, PLBR54, PLBR30a, PLBR30b, PLBR34a-R464), and 14 whose anchors
  were gone at `9086ba6` (`anchors_at.py`; five more gone there, PLBR17c, PLBR38, PLBR43b, PLBR53a and PLL9, are P5b's own and run as
  defined here).
* **`claimant_held`** is gone (BR61f); `make check-test-isolation` on the Linux machine: exit 2 in the first run, on
  `TestMinionRollUp_0076/past_closewait_close_one_end` (the stop below), exit 0 in the second (`linux.log`, `linux-2.log`).
* **`depth1_inbox`**, the Linux machine, `GOMAXPROCS=2 go test -race -count=50`: 0 failed, 50 passed (`linux-2.log`).
* **Race repeats**, `GOMAXPROCS=2 go test -race -count=50` over `TestMinionClose_0089`, `TestAgentClose_0089`,
  `TestMinionCloseClaims_0089`, `TestMinionSpawn_0089/sealed_parent_refused`, `TestMinionRun_0089`'s own-close and
  `closed_before_claim` legs and `TestMinionStandIn_0089` (`host_steps.py`): this macOS machine, six of six exit 0 (`darwin.log`);
  the Linux machine, five exit 0 and `TestAgentClose_0089` exit 1: a data race between `setCloseWait`'s cleanup and the abandoned
  run's own close (`Agent.endDiscovery` reading `closeWait`), since `agentCloseAbandonedNil` returns at the run's `Done`, before its
  goroutine's own close and node end (`linux-2.log`).
* **Lint, fixed in this pass** (the Windows laptop's first `make preflight`, `windows.log`: golangci-lint, four issues in P5b's
  files): `closeRoot` releases a minion's terminals under its `minionConn`'s own context (`c.ctx`, no cancel) in place of
  `context.Background()` (contextcheck, twice); `l.Close()` for `l.Log.Close()` in `heldSpawnLog.CloseBy` (QF1008); a trailing
  blank line in `TestMinionLifecycle_0076` (whitespace). `golangci-lint run ./acpserver/...` 0 issues.
* **CI steps** (`host_steps.py` in a gate tree, a `git clone --shared` of `372c5e5` with P5b's paths laid over it,
  `make_gatetree.py`). The Windows laptop (`windows-2.log`): the pwsh `make` check, `go test -count=1 ./...`, `go -C acpext test` and
  `make preflight`, each exit 0. This macOS machine (`darwin.log`): `make preflight` exit 0. The Linux machine (`linux-2.log`, the
  first run's connection dropped during `make race`): `make check-test-isolation` exit 0, `make archtest` exit 0, `go mod tidy
  -diff` for both modules exit 0, the `acpext` tests exit 0; `make race` exit 2, on `TestMinionLifecycle_0076/late_update_dropped`:
  "[R409] the ended run counted 1 tool call(s) after an update, want 0: it is dropped". The Linux runs were on the gate tree before
  the lint fix (one context argument and two test-format lines differ).
* **The stop: two kept legs contradict P5b's close and own close, and no row names them.** (1) `TestMinionRollUp_0076/
  past_closewait_close_one_end` (R465, R429: "the close releases its terminals as it closes the minion"): a foreground run past
  R375's bound, its turn deaf, is abandoned at the close (K6), and `closeRoot` skips an abandoned run's minion (L16, RS4), so the
  close releases no terminal; the leg passes only when `deafBound`'s own 20 s bound lets the call go as its 20 s spin ends: on the
  tree each pass takes 20.0 s (`pastclose-tree-v.log`), and it fails 2 runs in 30 on this macOS machine (`pastclose-darwin.log`) and
  4 in 30 on the Linux machine (`linux-2.log`); at `9086ba6`, 30 of 30 pass at 0.00 s (`pastclose-base.log`). (2)
  `TestMinionLifecycle_0076/late_update_dropped` (R409): the own close, run after `Done` and before the untrack, widens the window in
  which an ended run is still tracked, and the leg fails once under `make race` on the Linux machine. With them, the Linux race on
  `agentCloseAbandonedNil` above (a leg of this phase returning before its run's goroutine ends).
* **The stop: four plants cannot fail as written.** PLL4 ("`closing` set after the snapshot", in a second section of `Shutdown`):
  `spawn_races_close -race -count=50` passes; a racing start admitted after the snapshot never opens and has ended by the close's
  answer, so the leg's "third case" check cannot see it. PLBR55b and PLL9 ("the root's close leaves its minions in the set"): the root
  left `Agent.sessions` at step (1), and `Agent.sessionFor` reads only live roots, so the set is unreachable and both legs pass.
  PLBR53a ("the failure paths leave `done` open"): no close waits on a run's `done` since `endRuns` is deleted; the tree's `Wait`
  reads the node's, which `Guard.Drop` closes.
* **Gates** (a second gate tree, `372c5e5` with P5b's 17 paths, this entry included, through `run-heavy`; `gates.py`,
  `gates.log`): `make pre-add-check` over the 16 Go files exit 0 (gofmt, golangci-lint, govulncheck clean); `make
  check-records` exit 0, "rows=164 fail=0 skipped=16"; `make markdownlint` exit 0.
* **Not run.** g10 and the Files mode (unchanged names since pass 2's step 0); g15, the review, which is the coordinator's.
* **Passes.** This is P5b's fourth build pass, the last the owner authorised; a fifth needs the owner's word with the ruling.

### P5b, record pass 4 (2026-12-24)

A record pass on pass 4's stop and on the full P5b/P5c review that followed it, before pass 5. Only the two records changed; no code,
test or plant was written, and passes 2 to 4's uncommitted code is untouched. Nothing is staged. The review is
`<scratch>/gobble-0089-review/review.md`; this pass's scripts and logs are in `<scratch>/rec0089/`.

* **Deviation (2026-12-24), the owner's rulings, quoted.** (1) **"All three as recommended (Recommended)"**: B1, the root's close
  releases every minion's terminals, an abandoned run's included, only the session close left to the run's own `Ending` (BR70; the
  conflict between BR61a, L16, RS4 and R429 resolved; `past_closewait_close_one_end` restated off `deafBound`'s 20 s); B2, the run's
  binding removed before `Tree.End`, so `SessionUpdate` never reaches an ended run (BR71; R409's `late_update_dropped`); B3, a test
  rule: a leg waits for its run's tail, `nodeEnded`, before it returns (BR72, the legs named there, among them
  `agentCloseAbandonedNil` and the review's lines 822, 899 and 1157 of `acpserver/minionclose_0089_test.go`). (2) **"All as recommended
  (Recommended)"**: PLL4 re-aimed to "`Tree.Admit` skips `closing`", with a racer after the close answers (BR73); PLBR55b and PLL9
  caught by a check that the root's `liveSession.minions` and `liveSession.minionConn` are nil after its close (BR74); PLBR53a retired,
  PLL11 holding the node's `done` (BR75); M1, a first-minion start whose `connFor` runs after step (1) refused with A7's text (BR76);
  M2, the log sealed on abandonment while opening (BR77). Each has its test and its plant, with the exact mutation and the expected
  failure, in its MADR row and in P5's table. (3) **"Record C1 now; run pass 5 (Recommended)"**: BR78 restates R465's legs for P5c;
  the review's other P5c items are placed below; P5b pass 5 is authorised.
* **The review's evidence** (read-only, every probe on a scratch copy of the tree, never applied to the repository):
  `go test ./acpserver -count=3 -timeout 3600s -v`, exit 0, `past_closewait_close_one_end` 20.00 s, 20.00 s and 20.02 s; probe P-B1,
  the terminal release before the abandoned skip in `closeRoot`, the close and `Agent.Close` legs `-count=10`, exit 0; P-B1b, the same
  change, `past_closewait_close_one_end -count=30 -v`, exit 0, 30 of 30 at 0.0x s; P-B2, a 50 ms delay after `Tree.End` before the
  deferred untrack, `late_update_dropped -count=5`, exit 1, 5 of 5 on "[R409] the ended run counted 1 tool call(s) after an update,
  want 0: it is dropped".
* **BR72's legs** (`waitrun_scan.py`, read-only over pass 4's tree: each test function in `acpserver/minionclose_0089_test.go`,
  `acpserver/miniontask_0089_test.go`, `acpserver/miniontree_0089_test.go`, `acpserver/minionbg3_0076_test.go` and
  `acpserver/minionentries_0076_test.go` that calls `waitRun`, with whether it sets `closeWait` and waits for a node end after its
  last `waitRun`): the three the review named, and eight more that set `closeWait` and return with no node-end wait, each named in
  BR72's row. `closeDeafToolAbandoned`, `closeOpenAfterDeadline`, `closeMCPAfterDrain` and `agentCloseUndrainedMCP` already wait for
  the node's end or the drain; `runOwnLogSealed` and `runOwnCloseKeepsReadable` call `nodeEnded`.
* **The review's P5c items, placed.** C1: BR78 (decided, P5c). C2: its race half, BR72's rule for `exitWait`, BR79 (decided, P5c);
  its L5 half, `two_closers` under the shorter `exitWait`, a stop for P5c's record pass (the MADR's "Open rows", C2b). C3: BR79
  (decided by BR72's rule, P5c). C4: BR80 (decided by BR71, P5c). C5: a stop for P5c's record pass ("Open rows"). C6: no row: BR69
  already decides that P5c's `settleTurn` does not change `start_window_parent_call`, and BR71 with BR80 holds the order the B2
  window passes through. P5c's step 0 does not start until C2b and C5 are ruled.
* **Follow-ups, not pulled in** (the review's M3 to M5; each needs the owner's word to enter P5b): M3, a minion's log closed by its
  root's close is unbounded (`closeOnce` with no deadline), reachable only through directly opened minions in tests; M4, a leg's own
  20 s defect bound equal to `deafBound`'s, cured for BR70's leg by its restatement, any other such leg unchanged; M5, PLL11's catch
  hangs the test binary in the leg's cleanup, so its `FAIL` line shows only with `-v` (pass 4's `probe/PLL11.log`).
* **Pass 5 authorised**, quoted: **"Record C1 now; run pass 5 (Recommended)"**. Under "Passes" it is P5b's fifth build pass, run on
  the owner's word. Its scope: build BR70 to BR77 on passes 2 to 4's uncommitted code, then pass 4's gates again: the red runs, P5b's
  plants (44 run) and the earlier phases' on changed files, the two restored checks, `make check-test-isolation`, the `depth1_inbox`
  count, the race repeats (`-race -count=50`, `GOMAXPROCS=2`, on this macOS machine and the Linux machine, `TestAgentClose_0089`
  among them), the CI steps on the three hosts, `make pre-add-check`, `make check-records` and `make markdownlint`.
* **Recount.** P5b: rows 33 → 41 (BR70 to BR77); plants 48 → 53 named (`PLBR70`, `PLBR71`, `PLBR72`, `PLBR76`, `PLBR77` added;
  PLL4 re-aimed, not added; PLBR55b and PLL9 unchanged, caught by BR74's check; PLBR53a moved to the retired list): 45 active
  names, of which PLL4x is named only, so 44 are run, and 8 retired; Files unchanged. P5c: rows 35 → 38 (BR78 to BR80); plants
  55 → 57 (`PLBR78`, `PLBR79`; PLBR70 and PLBR71 re-run, not added). P5a and P5d unchanged. The MADR's state table gains eleven rows,
  each decided by a ruling quoted, and fifteen dated notes on BR61a, L16, RS4, L20, BR33, L4 (two), L9, BR55, L11, L3, RS5, BR53, A9
  and BR57; the names table gains `Agent.beforeBind` (P5b). Every P5b row is decided; the record stays `accepted`. The two P5c stops
  are not state-table rows.
* **Gates** (a scratch clone of `372c5e5` with only the two records laid over it, `gate.py`): g10 `--built P0,P1,P2,P3,P4,P5a`, exit 0, MADR "99 of 133 pass, 0 skipped, 34 other", PLAN "41 of 43 pass, 2 skipped"; `make check-records`
  exit 0; `make markdownlint` exit 0 (`gate-*.log`).

### P5b, pass 5 (2026-12-24)

The fifth build pass of P5b, on the owner's word quoted in "P5b, record pass 4": **"Record C1 now; run pass 5 (Recommended)"**.
Built BR70 to BR77 on passes 2 to 4's uncommitted code, which is kept. Stopped under "Stops" on two plants that cannot be caught as
the record words them (below). Nothing is staged or committed. Scripts and logs are in `<scratch>/gobble-0089-p5b-build/p5/`.

* **Built.** BR70: `closeRoot` releases each minion's terminals before it skips an abandoned, still-going one. BR71: `minionConn.untrack`
  deletes only the binding (`runs`, `stops`) and is called by `minionTask.endNode` just before `Tree.End`, through the new field
  `minionTask.conn`; the deferred step on both run paths is `releaseTerminals`, after the End; a start's failure paths untrack, then
  release, before `Guard.Drop`. BR72: the legs it names wait for `nodeEnded` after their last `waitRun` (`closeAbandonedSendsDropped`,
  `closeQueuedInterrupted` for both runs, `agentCloseAbandonedNil`, `closeTwoClosers`, `agentCloseMCPOnce`,
  `closeClaimsForegroundOpening`, `spendAbandonedByClose`, `closeClaimsStartWindow`, `lifecycleReloadAfterClose`, `rollUpPastCloseWait`,
  which now lets its held turn go first, and `rollUpPastCloseWaitCloseOneEnd`); `rollUpPastCloseWaitStopping` waits for its terminal
  release, which follows the End, with `eventually` on `sweptOf`. BR70's leg restated as its row says (the 20 s spin removed; at the
  close's answer `sweptOf` and the node still live; then `nodeEnded`). BR73: `closeSpawnRaces`' start after the close is restated to the
  row's messages, with no node and no spawn of its id. BR74: `setCleared` (`acpserver/miniontask_0089_test.go`) in `runOwnCloseKeepsReadable`
  and `clientLimitsClosed`. BR75: no code. BR76: `connFor` refuses with `errSealedParent`; new leg `close_during_spawn/first_minion_after_remove`.
  BR77: `minionRun.abandon` (the mark under `run.mu`, called by `abandonRest`) and `minionRun.bind` (the hook `Agent.beforeBind`, then the
  binding, sealed in the same section when marked) on both run paths; field `minionRun.abandoned`; new leg `abandoned_while_opening`.
  `golangci-lint run ./acpserver/...`: 0 issues. `go test -count=1 ./acpserver`: exit 0, 67 s.
* **Red at pass 4's tree, then green** (`tools/red_green5.py`; a gate tree of pass 4's tree, `base4`, with pass 5's test files laid
  over it and `beforeBind` added as an inert seam where the row's leg needs it; `rg/*.log`). BR70: red, `-count=5`, 5 of 5 on "[R465,R429,BR70]
  the close answered without releasing the abandoned run's terminals"; green, `-count=30`, 30 of 30. BR71 (probe P-B2, 50 ms after
  `Tree.End`): red 5 of 5 on "[R409] the ended run counted 1 tool call(s) after an update, want 0"; green with the same delay 5 of 5, and
  `-count=30` 30 of 30 (`BR71-probe30.log`). BR72 (50 ms after the run's `Done`, before its own close; `-race -count=5` of
  `abandoned_returns_nil`): red, pass 4's leg, exit 1, "WARNING: DATA RACE" (`setCloseWait`'s cleanup against the run's tail), reported
  as "Found 1 data race(s)" after the leg's PASS lines, not as the row's "race detected during execution of test", since the leg had
  already returned; green with the rule's wait, exit 0. BR73, BR74: guards, pass at both trees (5 and 3 runs). BR76: red 3 of 3 on
  "[L4,A7,BR76] the first minion's start after step (1) was refused \"minion: root s1 closed\""; green 20 of 20. BR77: red 3 of 3 on
  "[BR77,RS5,L3] the abandoned run's own session was bound unsealed"; green 20 of 20.
* **The two legs.** `past_closewait_close_one_end -count=30 -v`: this macOS machine 30 of 30, each 0.01 s; the Linux machine 30 of 30,
  27 at 0.01 s and 3 at 0.02 s. `late_update_dropped -count=30 -v`: 30 of 30 on each, 0.01 s.
* **Plants** (go-shared's `plant.py` at `dc7de41`, this macOS machine through `run-heavy`; `tools/make_plants5.py`, `plants5.json`,
  `plants5-darwin.log`): 86 run, 78 caught. **P5b's own, by name: 41 of 44 caught** (48 entries: PLL3b on three legs, PLBR45b on three).
  PLBR70, PLBR71, PLBR72 (`-race -count=5`, "WARNING: DATA RACE"), PLBR76, PLBR77 caught; PLBR55b and PLL9 caught by BR74's check; PLL3c
  re-anchored on `abandonRest`'s call of `run.abandon` (its seal moved there, BR77) and caught. Not caught: PLL11 (its leg fails on "[L11]
  the root's close did not return within 20s", then the binary times out in the leg's cleanup, so the line shows only with `-v`,
  `probe/PLL11.log`; the review's M5, a follow-up), and PLL4 and PLL2 (the stop below). **The earlier phases' plants on changed files: 33
  of 38 caught**, 34 with PLB4f's catch under `-v` (as PLL11, `probe/PLB4f.log`); PLA9, PLA9-entries, PLBR23, PLBR45b and PLBR45b-gap
  re-anchored on pass 5's moved text, their mutations unchanged. Not caught, as at pass 4 and for its reasons: PLB30c, PLBR23, PLBR45b,
  PLBR45b-gap. PLBR23's mutation is caught by BR76's new leg, 20 of 20 (`probe-alt/`), which is not its named leg.
* **Race repeats**, `GOMAXPROCS=2 go test -race -count=50` (`tools/host_steps5.py`): `TestMinionClose_0089`, `TestAgentClose_0089`,
  `TestMinionCloseClaims_0089`, `TestMinionSpend_0089`'s close legs, `TestMinionLifecycle_0076`'s reload and late-update legs,
  `TestMinionRollUp_0076`'s three past-closeWait legs, `TestMinionSpawn_0089/sealed_parent_refused`, `TestMinionRun_0089`'s own-close
  and `closed_before_claim` legs, `TestMinionClientLimits_0089/unknown_id/closed` and `TestMinionStandIn_0089`: ten of ten exit 0 on this
  macOS machine (`darwin.log`) and on the Linux machine (`linux.log`).
* **`make check-test-isolation`**, the Linux machine: exit 0. **`depth1_inbox`**, the Linux machine, `GOMAXPROCS=2 go test -race
  -count=50`: 50 passed, 0 failed.
* **CI steps** (a gate tree, `work5`, a `git clone --shared` of `3ccbbb0` with P5b's paths laid over it). The Linux machine
  (`linux.log`): `make race`, `make archtest`, `go mod tidy -diff` for both modules and the `acpext` tests, each exit 0. This macOS
  machine (`darwin.log`): `make preflight` exit 0. The Windows laptop (`windows.log`): the pwsh `make` check, `go test -count=1 ./...`, `go -C acpext test` and
  `make preflight`, each exit 0.
* **The stop: two P5b plants cannot be caught as the record words them.** (1) **PLL4, re-aimed (BR73)**: `Tree.Admit` without its
  `closing` check. A start made once the close has answered never reaches `Tree.Admit`: its parent, the root, is sealed at step (5),
  and `minionTask.admit`'s A13 check refuses it first, with the same A7 text. `plant.py`: "nothing failed" (`-count=3`); under `-v` one
  run in three failed on the old racer's "a third case" (`probe/PLL4.log`), by chance. A probe (`tools/probe_pll4.py`, `probe-pll4/`)
  that starts the late racer past the fence but before the close answers (after the tree hook `OnStop` has run inside `Shutdown`, while
  the close waits for the held run, so the root is not sealed): clean 10 of 10 pass, planted 10 of 10 fail. PLL4's mutation judged on
  L1's `closeIdle`, which calls `Tree.Admit` on the closed tree directly: clean 20 of 20 pass, planted 20 of 20 fail (`probe-alt/`). (2)
  **PLL2** (the root closed before the close's wait), not named in the review: on `within_deadline` the obeying run's writes usually
  land before the planted close seals the root, so the leg fails 1 run in 20 on pass 5's tree and 1 in 20 on pass 4's (`probe20/`,
  `probe20b/`); pass 4's catch was by chance. A probe check at the hook `afterSeal` that the run's node has already ended: clean 20 of 20
  pass, planted 19 of 20 fail (`probe-alt/`).
* **Not run.** g10 and the Files mode (no name of the names table changed; `minionTask.conn`, `minionRun.abandoned`,
  `minionRun.abandon` and `minionRun.bind` are new unexported names the table does not list, like pass 4's helpers); g15, the review,
  which is the coordinator's.
* **Gates** (a gate tree of `3ccbbb0` with P5b's 18 paths, this entry included, through `run-heavy`; `tools/gates.py`, `gates.log`,
  `gates-2.log`): `make pre-add-check` over the 16 Go files exit 0 (gofmt, golangci-lint, govulncheck clean); `make check-records`
  exit 0, "rows=164 fail=0 skipped=16"; `make markdownlint` exit 0.
* **Passes.** This is P5b's fifth build pass, the last the owner authorised; a sixth needs the owner's word with the ruling on the stop.

### P5b, record pass 5 (2026-12-24)

A record pass on pass 5's stop, before pass 6. Only the two records changed; no code, test or plant of the tree was written, and
passes 2 to 5's uncommitted code is untouched. Nothing is staged. Scripts and logs are in `<scratch>/gobble-0089-p5b-build/p6/`.

* **Deviation (2026-12-24), the owner's ruling, quoted:** **"Fix both + check the 4; pass 6 (Recommended)"**, on the option that read: "PLL4: start the late racer after the fence but before the close answers (probe 10/10 clean, 10/10 caught). PLL2: add a check at the afterSeal hook that the node has ended (19/20 caught planted, 20/20 clean). A small record pass also diagnoses the 4 earlier plants and re-aims or retires each with a reason. Then pass 6 runs only the plants, then commit."
  In the MADR, as rows decided by those words: BR81 (PLL4's late racer restated to start past the fence and before the close
  answers), BR82 (L2's leg checks at the hook `afterSeal` that the run's node has ended; PLL2 run `-count=20`), BR83 (PLB30c
  re-aimed), BR84 (PLBR23 re-aimed), BR85 (P4's PLBR45b and PLBR45b-gap retired). Each row gives its test, the exact mutation and
  the expected failure; P5's table carries the same.
* **The four plants, diagnosed** (`tools/diag_plants.py`, `diag.log`, `diag-out/`): each plant's mutation, from pass 5's
  `plants5.json`, on its own copy of a gate tree of `3ccbbb0` with P5b's paths laid over it, then `go test -count=1 -v ./acpserver/`
  once, through `run-heavy` on this macOS machine; the clean copy first: exit 0, no failing leg. (1) **PLB30c** (`minionTask.endBackground`,
  `acpserver/miniontask.go:265`, ignores `claimEnd`'s answer): exit 1; `TestMinionLifecycle_0076/real_end_after_expiry_dropped` and
  `…/expiry_claim_outstanding_zero` (both `lifecycleRealEndAfterExpiry`) fail on "[R419,R416] 2 end(s), 2 report(s), 2 roll-up(s)
  after the real end, want one of each" (`acpserver/minionbg3_0076_test.go:288`), and `TestMinionCompactionKeepsIDs_0076/stopping`
  and `TestMinionReleased_0076/turn_ends_after_claim` fail too. Its named leg, `panic_per_step/claimed_before_panic`
  (`acpserver/miniontask_0089_test.go:1048`), passes: BR61n restated it onto abandonment and the seal, so no claimant writes first,
  and the seal refuses the run's writes either way. The claim is live through the expiry (`acpserver/minionbg.go:401` to `441`):
  re-aimed onto the expiry leg (BR83). (2) **PLBR23** (`Agent.connFor`'s root check skipped, `acpserver/minion.go:60`): exit 1; only
  `TestMinionClose_0089/close_during_spawn/first_minion_after_remove` fails. bg6's `root_closed` passes because P5a's fence refuses its
  start at `Tree.Admit` first: re-aimed onto BR76's leg (BR84). (3) **PLBR45b**, whose mutation PLBR45b-gap shares (`Tree.End` before
  the hook `afterRunEnd`, `acpserver/minionbg.go:276` to `283`): exit 0, no leg fails; no test file assigns `afterRunEnd` (a search of
  every Go file: the declaration at `acpserver/agent.go:360`, its call and comments only), so the reorder is around a nil hook:
  retired, the window held by P5b's restated PLBR45b, caught at pass 5 on its three legs (BR85). No plant shows a behaviour no row
  covers.
* **The names table** gains `minionTask.conn`, `minionRun.abandon`, `minionRun.bind` and `minionRun.abandoned` on a P5b row (built
  by pass 5 for BR71 and BR77; each present in the tree: `acpserver/miniontask.go:56`, `acpserver/minionbg.go:372` and `385`,
  `acpserver/minion.go:476`).
* **Follow-up, not pulled in.** The test hook `Agent.afterRunEnd` is set by no test since BR55 moved R447's legs to
  `afterEndWritten`; removing it is a names change no row makes.
* **Pass 6 authorised**, quoted: **"Fix both + check the 4; pass 6 (Recommended)"**. Under "Passes" it is P5b's sixth build pass, run on the owner's word. Its
  scope: BR81's and BR82's test changes, each seen red on its plant and green on the tree; every P5b plant and the earlier phases'
  plants on changed files, on this macOS machine through `run-heavy`, PLL2 at `-count=20`; `go test ./acpserver -count=3` and
  `GOMAXPROCS=2 go test -race -count=50` of each changed test on the Linux machine and this macOS machine; `make pre-add-check`,
  `make check-records` and `make markdownlint` on a scratch clone with P5b's paths. Pass 5's CI steps stand: the change is
  test-only.
* **Recount.** P5b: rows 41 → 46 (BR81 to BR85); plants 53 named, unchanged (PLL4 and PLL2 restated, not added); the earlier
  phases' plants on changed files: 38 → 36 run (PLB30c and PLBR23 re-aimed; P4's PLBR45b and PLBR45b-gap retired); Files unchanged.
  P5a, P5c and P5d unchanged. The MADR gains five rows, each decided by the ruling quoted, a top amendment note, dated notes on L2,
  L4, BR18, BR23, BR45, BR52 and BR73, and one names-table row. Every P5b row is decided; the record stays `accepted`.
* **Gates** (a scratch clone of `3ccbbb0` with only the two records laid over it, `tools/rec_gate.py`, `recgate/gate-*.log`): g10
  `--built P0,P1,P2,P3,P4,P5a`, exit 0, MADR "100 of 134 pass, 0 skipped, 34 other", PLAN "41 of 43 pass, 2 skipped"; `make
  check-records` exit 0, "rows=164 fail=0 skipped=16"; `make markdownlint` exit 0, "0 issues in 0 files".

### P5b, pass 6 (2026-12-24)

The sixth build pass of P5b, on the owner's word quoted in "P5b, record pass 5": **"Fix both + check the 4; pass 6
(Recommended)"**. Built BR81's and BR82's test changes on passes 2 to 5's uncommitted code, which is kept; no production code
changed. Every plant is caught. Stopped under "Stops" on a kept L4 check that fails, rarely, on the Linux machine, at pass 5's tree as
at this one (below). Nothing is staged or committed. Scripts and logs are in `<scratch>/gobble-0089-p5b-build/p6/`.

* **Built**, in `acpserver/minionclose_0089_test.go` only (`tools/apply_tests.py`). BR81: in `closeSpawnRaces` the first racer's
  answer is read once `racing` has closed; then the late racer starts, past the fence and before the close answers, and its three
  checks run there, tagged `[L4,A7,BR81]`; then `letAdmitted` is closed, and the close's answer, the held run's checks and the first
  racer's checks follow, unchanged. BR82: `closeWithinDeadline` sets the hook `afterSeal`, which records whether `s2`'s node is still
  in the root's tree, and fails on "[L2,BR82] the close answered without reaching the hook afterSeal" and on "[L2,BR82] the root was
  sealed and its log closed while its run's node s2 was still live, want the close's wait first". The doc comments of both say so.
  `gofmt -l` clean; `go vet ./acpserver/` exit 0.
* **Red, then green** (`tools/red_green6.py`, a gate tree `work6`, a `git clone --shared` of `3ccbbb0` with P5b's paths, through
  `run-heavy` on this macOS machine; `rg.log`, `rg/`). BR81: clean, `-count=10`, 10 of 10 pass; with PLL4's mutation, 10 of 10 fail
  on "[L4,A7,BR81] a start past the fence, before the close answered, was admitted, want A7's refusal". BR82: clean, `-count=20`, 20
  of 20 pass; with PLL2's mutation, 19 of 20 fail on "[L2,BR82] the root was sealed and its log closed while its run's node s2 was
  still live".
* **Plants** (go-shared's `plant.py` at `dc7de41`, this macOS machine through `run-heavy`; `tools/make_plants6.py`, `plants6.json`,
  `plants6-darwin.log`): **84 run, 84 caught**, exit 0. P5b's own, by name: **44 of 44** (48 entries: PLL3b on three legs, the
  restated PLBR45b on three). PLL4 caught on "[L4,A7,BR81] … was admitted, want A7's refusal: its run s5"; PLL2, `-count=20`, caught
  on "[L2,BR82] the root was sealed and its log closed while its run's node s2 was still live, want the close's wait first"; PLL11,
  run with `-v` so the line printed before its cleanup hangs reaches the output (the review's M5 stays a follow-up), caught on "[L11]
  the root's close did not return within 20s …". The earlier phases' plants on changed files: **36 of 36** (pass 5's 38, less P4's
  PLBR45b and PLBR45b-gap, retired by BR85): PLB30c caught on its re-aimed leg, "[R419,R416] 2 end(s), 2 report(s), 2 roll-up(s)
  after the real end, want one of each"; PLBR23 on BR76's leg, "[L4,A7,BR76] the first minion's start after step (1) was refused
  `"<nil>"`, want A7's text"; PLB4f, with `-v` as PLL11, on "[B4] done was never closed after the open failed".
* **Suite and race repeats** (`tools/host_steps6.py` in `work6`). This macOS machine, through `run-heavy` (`darwin.log`): `go test
  -count=3 ./acpserver/` exit 0, 194 s; `GOMAXPROCS=2 go test -race -count=50` of `spawn_races_close` and `within_deadline` exit 0,
  100 leg passes. The Linux machine, `run-on-host` pinned to it with `--no-wsl --race`: first run (`linux.log`), `-count=3` exit 0, 209 s,
  and the race step exit 1, one `spawn_races_close` run of 50 failed, its assertion line dropped by the step's own filter (fixed
  since); second run (`linux-2.log`), `-count=3` exit 0, 209 s, and the race step exit 0, 100 leg passes.
* **The stop: a kept L4 check fails rarely on the Linux machine, at pass 5's tree as at this one.** Hunting the first run's failure,
  `GOMAXPROCS=2 go test -race -count=1000 -v` of the two legs on the Linux machine (`work6/diag_race.py`): at this pass's tree 999 of
  1000 pass, one fails (`linux-diagrace3.log`); at pass 5's unchanged tree, 997 of 1000 pass, three fail (`linux-diagrace-p5.log`);
  each failure is the kept check "[L4] at the close's answer the run admitted before the fence has 1 end(s), the last `"failed"`;
  want its own, interrupted" (line 466 here, 429 at pass 5). Two earlier runs of 200 each passed (`linux-diagrace.log`,
  `linux-diagrace2.log`). Read from the code: `Agent.stopRoot` (`acpserver/agent.go:685`) calls `Tree.Shutdown`, which closes every
  run's stop signal, and only then `minionConn.stopRuns`, which marks each bound run `closed` (`minionRun.stopByClose`,
  `acpserver/minion.go:569`); a run bound before `stopRuns` (its `track` saw no `closing`, `acpserver/minion.go:211`) whose goroutine
  meets its stopped node in that window reads `minionRun.outcomeOf` (`acpserver/minionbg.go:234`) with `closed` not yet set and its
  prompt's context live, so it ends `failed` with the stop's error, not `interrupted` as L2, L4, B13 and DF3 decide. The leg's held
  start, let go near the close's step (2), lands in that window rarely. This is production behaviour against decided rows, not a test
  defect; no test was loosened, and the fix is outside a plants-only pass.
* **Gates** (a gate tree of `3ccbbb0` with P5b's 18 paths, this entry included, through `run-heavy`; `tools/gates6.py`,
  `gates6.log`): `make pre-add-check` over the 16 Go files exit 0 (gofmt, golangci-lint, govulncheck clean); `make check-records`
  exit 0, "rows=164 fail=0 skipped=16"; `make markdownlint` exit 0.
* **Not run.** Pass 5's CI steps stand: this pass changed one test file and no production code. g10 and the Files mode (record pass
  5 ran g10; no file joins Files); g15, the review, which is the coordinator's.
* **Passes.** This is P5b's sixth build pass, the last the owner authorised; the fix for the stop, and a seventh pass, need the owner's
  word.

### P5b, pass 7 (2026-12-24)

The seventh build pass of P5b, on the owner's words quoted below. Built BR86 on passes 2 to 6's uncommitted code, which is kept.
Nothing is staged or committed. Scripts and logs are in `<scratch>/gobble-0089-p5b-build/p7/`.

* **Deviation (2026-12-24), the owner's rulings, quoted.** On pass 6's stop: ~~**"Mark closed before Shutdown; pass 7
  (Recommended)"**~~, on the option that read: "A row: bound runs are marked closed before Tree.Shutdown, with a test hook between the
  two steps, a deterministic leg that fails today and a plant. One production change; pass 7 re-runs make preflight on the Mac and make
  race on Linux, then P5b commits." Pass 7 stopped before writing anything: a probe (`probe/probe_step1_test.go`, on a scratch copy of
  pass 6's tree; never in the repository) held the root's `session/close` at the hook `afterRemove`, after step (1) and before
  `stopRoot`, and let go a start held at the tree hook `AfterAdmit`: the run's open was refused, "minion: unknown parent session s1",
  and it ended `failed`, 5 of 5 (`probe/step1.log`); with `stopRuns` moved before `Tree.Shutdown`, still 5 of 5 (`probe/step1-reordered.log`).
  The window opens at step (1), which takes the root out of `Agent.sessions`, so the first ruling's fix would have passed the soak and
  left the defect. The owner ruled again, quoted: **"Mark closed in step (1) (Recommended)"**, on the option that read: "Bound runs are
  marked closed inside step (1)'s own Agent.mu section (and Close's), before the root leaves the map; cancel and Tree.Shutdown follow at
  step (2). Two deterministic legs (held after removal; held at the new hook), a plant, and a lock-order check. Still one production
  change, at two call sites." It supersedes the first. The MADR gains BR86 and dated notes (its amendment at the top); P5's table and
  P5b's Rows and Plants carry BR86 and PLBR86. No file joins P5b's Files.
* **Record gates, before the code** (a scratch clone of `3ccbbb0` with only the two records laid over it, `tools/rec_gate.py`,
  `recgate/gate-*.log`): g10 `--built P0,P1,P2,P3,P4,P5a`, exit 0, MADR "100 of 134 pass, 0 skipped, 34 other", PLAN "41 of 43 pass,
  2 skipped"; `make check-records` exit 0, "rows=164 fail=0 skipped=16"; `make markdownlint` exit 0, "0 issues in 0 files".
* **Built.** `acpserver/minionconn.go`: `minionConn.markClosed` sets `closing` and marks each bound run `closed`, under
  `minionConn.mu` then each `minionRun.mu`. `acpserver/agent.go`: `Agent.closeSessionID` calls it in step (1)'s `Agent.mu` section,
  once the root is taken out of `sessions`; `Agent.Close` calls it for each root it takes, in its section; the test hook
  `Agent.beforeShutdown` runs at `stopRoot`'s entry, before `Tree.Shutdown`; `stopRoot`'s order is otherwise unchanged; doc comments
  say so. `acpserver/minionclose_0089_test.go`: the helper `newMarkedStarts` (a minion opened first so the root has its `minionConn`;
  start A held at the hook `afterEntry`, bound; start B held at the tree hook `AfterAdmit`, not yet bound) and `letGoAndCheck`; the legs
  `TestMinionClose_0089/closed_marked_at_remove` (`session/close` held at `afterRemove`) and
  `TestAgentClose_0089/closed_marked_before_shutdown` (`Agent.Close` held at `beforeShutdown`). `gofmt -l` clean; `go vet ./acpserver/`
  exit 0.
* **The lock-order check** (`tools/lock_regions.py`, `lock-regions.log`; read-only over the tree): every region of `acpserver`'s
  production files that holds `minionConn.mu` (13 regions, all in `acpserver/minionconn.go`) or `minionRun.mu` (24, in
  `acpserver/minion.go`, `acpserver/minionbg.go` and `acpserver/miniontask.go`), from its `Lock` to its `Unlock` or the function's end,
  listed with its body, and each body line that takes a lock flagged: 0 flagged. Each body was then read: none calls a function
  that takes a lock, does I/O or blocks (map and field work, a non-blocking `select`, `ctx.Err`, `sealed.Store`); `stopRuns` releases
  `minionConn.mu` before `stopByClose`. So `Agent.mu` → `minionConn.mu` → `minionRun.mu`, taken only in `markClosed`, cannot invert.
  The repository has no lock-order test or vet check to extend, so none was added.
* **Red at pass 6's tree, then green, and the plant** (`tools/red_green7.py`, `rg.log`, `rg/`; on copies, never the repository). Red: pass
  6's tree (`base6`) with pass 7's test file laid over it and `beforeShutdown` added as an inert seam before `Tree.Shutdown`,
  `-count=5`: `closed_marked_at_remove` 5 of 5 fail, `closed_marked_before_shutdown` 5 of 5 fail, each run on "[L4,DF3,BR86] the run bound
  before step (1), s3, has 1 end(s), the last \"failed\"" and the same for `s4`, bound after step (1), with the open's error "minion:
  unknown parent session s1". Green, pass 7's tree, `-count=20`: 20 of 20 on each. PLBR86 (both `markClosed` calls removed),
  `-count=5`: 5 of 5 fail on each, the same text.
* **The 1,000-run soak**, the Linux machine (`run-on-host --host` pinned to it, `--no-wsl --race`; `work7/host_steps7.py`,
  `linux.log`): `GOMAXPROCS=2 go test -race -count=1000 -v` of `spawn_races_close`: 1000 pass, 0 fail, exit 0. Pass 6 saw 1 to 3
  failures per 1,000.
* **Plants** (go-shared's `plant.py` at `dc7de41`, this macOS machine through `run-heavy`; `tools/make_plants7.py`, `plants7.json`,
  `plants7-darwin.log`): **86 run, 86 caught**, exit 0: pass 6's 84 entries (P5b's 44 by name, the earlier phases' 36 on changed files),
  every anchor still found once, and PLBR86 on its two legs, `PLBR86-remove` and `PLBR86-close`, each caught on "[L4,DF3,BR86] the run
  bound before step (1), s3, has 1 end(s), the last \"failed\"". P5b's own by name: 45 of 45.
* **Suite and race repeats** (`host_steps7.py` in `work7`, a `git clone --shared` of `3ccbbb0` with P5b's paths). This macOS machine,
  through `run-heavy` (`darwin.log`): `go test -count=3 ./acpserver/` exit 0, 195 s; `GOMAXPROCS=2 go test -race -count=50 -v` of
  `closed_marked_at_remove`, 50 of 50, exit 0, and of `TestAgentClose_0089`, 50 of 50 (`closed_marked_before_shutdown` 50 of 50), exit
  0. The Linux machine (`linux.log`): `-count=3` exit 0, 212 s; the same two race steps, 50 of 50 each, exit 0.
* **CI steps, production having changed.** This macOS machine: `make preflight` exit 0 (`darwin.log`). The Linux machine: `make race`,
  `make check-test-isolation` and `make archtest`, each exit 0 (`linux.log`). The Windows laptop (`run-on-host --host` pinned to it,
  `windows.log`): `make preflight` exit 0; `go test -count=1 ./...` exit 0, 44 packages ok.
* **Host note.** The Linux steps waited 124 s in the Linux machine's queue behind another repository's mutation run, until the owner's
  ruling moved that run to another host.
* **Gates** (a gate tree of `3ccbbb0` with P5b's 18 paths, this entry included, through `run-heavy`; `tools/gates7.py`,
  `gates7.log`): `make pre-add-check` over the 16 Go files exit 0 (gofmt, golangci-lint, govulncheck clean); `make check-records`
  exit 0, "rows=164 fail=0 skipped=16"; `make markdownlint` exit 0.
* **Not run.** g15, the review, which is the coordinator's.
* **Passes.** This is P5b's seventh build pass, on the owner's word. Every P5b row is decided and tested, and every plant is caught;
  P5b is ready for the coordinator's review and commit.

### P5c, record pass (2026-12-24)

A record pass before P5c's build, records only: no Go code, nothing staged. HEAD `36dbb7f` (P5b committed); every probe on a scratch
clone of HEAD.

* **Re-grounding.** P5c's 38 rows were read at HEAD. They cite no file line of their own; each name they cite exists at HEAD, is one
  the names table gives P5c to build, an SDK name, a leg name or struck text. BR83's cites hold. Moved: BR86's `Agent.closeSessionID`
  (`acpserver/agent.go:2377`, now line 2384) and `Agent.stopRoot` (line 685, now 697); BR85's `afterRunEnd` declaration (line 360, now
  364). Each carries a dated note in its row.
* **Baseline.** `go test ./acpserver -count=1` on the scratch clone: exit 0, 72.25 s.
* **Uses of what P5c deletes, at HEAD.** Production: `claimsOf` and `waitTurn` in `runForeground` (`acpserver/minion.go:311`, `321`,
  `337`) and `runBackground` (`acpserver/minionbg.go:322`, `338`); `run.mark` (`acpserver/minion.go:323`), read by `runStopping`
  (`acpserver/minionusage.go:282`); `minionRun.claim` (`acpserver/minionbg.go:357`, `426`; `acpserver/miniontask.go:185`); the expiry
  (`acpserver/minionbg.go:397` to `440`, `665` to `790`). Tests: `expireRun` in `compactionStopping` (BR61g) and
  `backgroundNoTurnNoCall` (BR61i); `claimsOf` and `waitTurn` in `rollUpNeverClaimed` (BR61m); `claimsOf` in `runClosedBeforeClaim`
  (no row, BR92); `runsOf` in `deliveryDepth1Runs` and `backgroundNoTurnNoCall` (kept: `runsOf` is not deleted).
* **Missing cases.** Seven MADR rows, open: BR87 (C2b), BR88 (C5; `Tree.Wait` does not skip an abandoned node at HEAD,
  `subagent/tree.go:562` to `571`), BR89 (PLBR71's delay), BR90 (`acpserver/minionbg.go:330` to `334`), BR91 (`closeRoot`'s minion step,
  `acpserver/agent.go:801` to `809`), BR92 (names-table deletions) and BR93 (`lifecycleRealEndAfterExpiry`'s two legs and PLB30c).
  The MADR is `proposed` until they are ruled.
* **The R375 bound** *(the owner, quoted: **"Finish the probe, then a row (Recommended)"**)*. Probe P-R375, `waitTurn` with no bound
  in `runForeground`, `go test ./acpserver -count=1` to its end: exit 1, exactly five legs fail (`turn_past_closewait`,
  `past_closewait_stopping`, `past_closewait_close_one_end`, `panic_recovered/foreground_turn_after_cancel`,
  `claim_released_at_turn_end`). BR78 holds two; BR94, open, holds the other three.
* **Gates** *(the owner, quoted: **"Fix both in this record pass (Recommended)"**)*. g10 at HEAD's own records with `--built` through
  P5b gave seven FAIL lines, cites of test functions P5b retired; they are marked "until P5b retired it". The README's 0089-MADR
  status becomes `proposed` through a patch against HEAD, applied by the coordinator, since the working tree's `docs/README.md` holds
  other edits. On a scratch clone of `36dbb7f` with the two records and that patch: g10 with `--built P0,P1,P2,P3,P4,P5a,P5b`,
  `make check-records` and `make markdownlint` (the hand-back gives the exits).
* **Deviation (2026-12-24): the owner's rulings on BR87 to BR94**, each brought separately, quoted: **"Set both deadlines + a leg (Recommended)"** (BR87), **"Wait skips abandoned nodes (Recommended)"** (BR88), **"afterNodeEnd hook (Recommended)"** (BR89), **"P5c's, with a test (Recommended)"** (BR90), **"Bound the whole step (Recommended)"** (BR91), **"Add them to the deletion row (Recommended)"** (BR92), **"Restate onto T4"** (BR93, not the recommended option) and **"Restate onto T5/T13 like BR78 (Recommended)"** (BR94). Each MADR row is decided with its outcome, test and plant; BR93's plant PLB30c is re-aimed at a second writer of the end at the cancelled turn's end (the expiry's writes without a claim), caught on both restated legs; BR94 restates its three legs onto T5 and T13 with PLBR78 re-run. P5c's section now counts 46 rows and 62 plants, and `acpserver/minionconn.go` joins its Files. The names table gains five P5c deletions and the hook `Agent.afterNodeEnd`. The MADR is `accepted` again, no row open; the README's 0089-MADR row reads `accepted` through the coordinator's patch.

### P5c, pass 1 (2026-12-24)

The first build pass of P5c, on the owner's rulings BR87 to BR94 (P5c's record pass, above). HEAD `3459f19`. Nothing is staged or
committed. Scripts and logs are in `<scratch>/gobble-0089-p5c-build/`. The pass **stopped** under "Rules for every phase", whose stop
rule reads: "**Stops**, each a stop and a prompt: a file outside Files; an existing test, golden or fixture needing a change no row
names; an exported name this PLAN does not name; a row that cannot be met as written; a lint finding fixable only by a suppression; the
same step failing twice." Four of its stops are below, each for the owner with three options.

* **Step 0** (`tools/step0.py`, `step0.log`; this macOS machine, go-shared at `dc7de41`, gopls v0.23.0). g10, `--built
  P0,P1,P2,P3,P4,P5a,P5b --deleted-at 5cc4f77`, both records: exit 0, MADR "92 of 127 pass, 1 skipped, 34 other", PLAN "40 of 43 pass, 3
  skipped". The Files mode over the 32 symbols P5c changes or deletes, `--phase P5` (the split's rule): exit 0, "63 files from 32
  symbols, 0 not in P5's Files list". The same scan with `--phase P5c`, a diagnostic only, names 48 files outside P5c's own list, each
  one of P5's 67 read-and-unchanged files (among them `acpserver/minionusage.go`, `acpserver/extensions.go`, `acpserver/peer.go`,
  `acpserver/minionrun_0076_test.go` and `acpserver/minion_0076_test.go`); the build writes none of them. Re-grounding: every P5c cite
  read at HEAD holds as the record pass left it.
* **Built** (every file in P5c's Files). `subagent/tree.go`: `Node.Signal` (BR67); `Tree.Wait` skips a node an earlier `Wait`
  abandoned (BR88). `acpserver`: `exitWait` (1.5 s) and `Agent.Close` on it, with the hook `beforeAgentClose` (L21, MR2); `claimTurn` in
  two sections of `Agent.mu` with `Tree.BeginTurn` between them, `liveSession.turnReq` (by `requestKey`), `liveSession.turnBegun`,
  `liveSession.cancelEarly`, the hooks `beforeClaim` and `afterClaim`, and the release's `EndTurn` (T14, MR15); `Agent.Cancel` through
  `Agent.cancelTurn` (`Tree.Stop(root, CauseTurn)`, then each stopped run cancelled through its binding, `minionConn.cancelStopped`) for a
  root, and `Tree.Stop(id, CauseUser)` for a minion, with the hook `beforeCancel` (MR1, T4); `Agent.observe` and `requestKey`;
  `Agent.endConnection`, `Agent.inputEnded`, `Agent.outerConn`; `Serve`'s input wrapper, watcher (hook `watcherWoke`), `bound`,
  `served` and observer, the watcher joined before `Agent.Close`; the publish of a root after the input's end shut down at once (hook
  `beforePublish`); a session/close's wait ended by `inputEnded`, after which it stops at its step (3) (L22); `closeRoot`'s minion step
  bounded by the close's deadline (BR91); a run's status read from its node's signal's cause, never its context (B12, B13, BR90), its
  prompt context no longer the parent call's; `minionRun.Cancel` inert, as T5 needs (see stop 1); a foreground run's call answered by
  its signal (`minionTask.awaitTurn`: at once for a close's cause, within `closeWait` or at `inputEnded` for a cancel's, else at the
  bound with the node `Stopping` until its turn returns and writes its own end, BR78, BR94); `settleTurn` on the turn's signal, with a
  cancel's drain (`drainRuns`) and T13's `turnBackground`; B16's join at `Ending` and on B30's panic path (`minionTask.joinChildren`, a
  root's `abandon`); the hook `afterNodeEnd` after `Tree.End` (BR89); the minions list shows a `Stopping` run `stopping` (BR61g, E6).
  Deleted, the names table's P5c row in full: `minionRun.claim`, `claimRun`, `expireRun`, `turnExpiry`, `awaitRuns`, `waitTurn`,
  `watchTurn`, `endWatch`, `claimsOf`, `minionRun.mark`, `Agent.afterRunEnd`; with them the claimant's helpers no row names that had no
  caller left (`settleRun`, `reportRun`, `rollRun`, `minionRun.keepSpend`, `keptSpend`, `claimSpend`, `kept`, `claimed`,
  `minionTask.claimEnd`, `owns`). Restated as their rows say: BR61g (`compactionStopping`), BR61i (`backgroundNoTurnNoCall`), BR61m and
  BR92 (`rollUpNeverClaimed`, `runClosedBeforeClaim`, `liveSession.claims` read under `Agent.mu`); two `run.isCancelled` reads in kept
  legs (`closeOpeningInterrupted`, `runClosedBeforeClaim`) read the run's context's end, their meaning. `gofmt -l` clean; `go vet
  ./acpserver/ ./subagent/` exit 0.
* **Rows red to green: 2 of 46 whole** (BR67's `node_signal`; BR88's core `wait_skips_abandoned`, its wired leg not built), and the
  restated legs of BR61g, BR61i, BR61m and BR92 green. Not built: every other row's new leg (T4, T5, T14's 17 legs, L21, L22, L26,
  B2 to B30, T9 to T13, MR15), BR78's, BR93's and BR94's restatements, BR61e's and BR61k's, R459's, BR87's five `two_closers` legs,
  BR89's restated `late_update_dropped`, BR90's variant and BR91's two legs.
* **Plants: 2 run, 2 caught** (`plants-core.json`, `plants-core.log`; go-shared's `plant.py`, this macOS machine): PLBR67, caught on
  "--- FAIL: TestTreeAPI_0089/node_signal"; PLBR88's core half, caught on "[BR88] a second Wait on an abandoned node waited for its
  deadline, want at once". The other 60 and the earlier phases' plants on changed files: not run.
* **What the suite shows** (`acpserver.test` built once; `tools/per_test.py` ran each of its 490 top-level tests alone, 90 s each,
  `per-test.log`; `go test ./subagent/`). Ten `acpserver` tests fail or hang. Row-named, awaiting their restatement: `expiry_frees_slot`
  (BR61e), `turn_past_closewait`, `past_closewait_stopping`, `past_closewait_close_one_end`, `foreground_turn_after_cancel`,
  `claim_released_at_turn_end` (BR78, BR94), `turn_ends_after_claim` (R459, BR55 item (2)). Named by no row: stops 1 to 3. In
  `subagent`, one: stop 4. `TestServeClosesConnection` failed once on the input wrapper, which did not pass the SDK's close to the pipe;
  the wrapper's `Close` fixed it (a guard caught a pass-1 defect, not a stop).
* **Stop 1: legs that cancel a run through `subagent.Run.Cancel`.** T5 (MR1, MR14) has the call's context's end decide nothing, and
  `subagent/tool.go` `runForeground` (read and unchanged) calls `run.Cancel()` at that end, then waits for `run.Done()`; so
  `minionRun.Cancel` cannot stop the run, or T5's `session_cancel_held` and `session_close_held` legs see the run end while
  `Agent.Cancel` or `closeSessionOn` is held (PLT5's and PLT5b's behaviour). Eight kept legs no row restates cancel a run with
  `run.Cancel()` as the user's cancel of a minion and fail or hang: `TestMinionQuestion_0076/late_always_after_cancel` (B15's guard) and
  `…/queued_never_sent`, `TestMinionForwardsFS_0076/terminal_released` (`acpserver/minionask_0076_test.go`);
  `TestMinionRollUp_0076/cancel_waits_for_turn` (`acpserver/minionentries_0076_test.go`); `TestMinionRun_0089/cancel_before_claim`;
  `TestMinionBackground_0076/start_fails/run_cancel` (`acpserver/minionbg6_0076_test.go`, outside P5c's Files); and
  `TestMinionResult_0076/cancelled` and `…/cancelled_before_turn` (`acpserver/minionrun_0076_test.go`, outside P5c's Files). Options: (a, recommended) restate the
  eight onto `Agent.Cancel` naming the minion's id (`CauseUser`, T14's `minion_cancel` path), assertions unchanged, `minionRun.Cancel`
  inert as built; the two files join P5c's Files; B15 a dated note; cost: a record pass and eight small test edits. (b) keep
  `minionRun.Cancel` effective and amend T5: the call's end cancels the minion's turn, its done and status still by its signal, the
  held legs' "the run has not ended" restated and PLT5, PLT5b re-aimed; cost: a record pass reopening MR1's rule for foreground calls.
  (c) change the tool's foreground wait to cancel nothing at its context's end (`subagent/tool.go` joins the Files; R24's "a cancelled
  call cancels it" retired), `minionRun.Cancel` left effective for direct callers; cost: a record pass and a `subagent` change.
  Doing nothing: P5c cannot pass, its suite red on eight legs.
* **Stop 2: the test fixture's prompt-overlap policy.** `startMinionsWith` (`acpserver/minion_0076_test.go`, outside P5c's Files)
  serves the agent with the SDK's default, `PromptOverlapSupersede`, not `Serve`'s `PromptOverlapConcurrent`; so a second prompt
  supersedes the first (path 4 of "The stop signal", which MR15 calls unreachable through `Serve`), whose context ends with no `Agent`
  method called; its signal never closes, and `settleTurn` waits for it: `TestMinionDelivery_0076/prompt_while_waiting_refused`
  (`acpserver/minionbg2_0076_test.go`, outside P5c's Files) hangs. Options: (a, recommended) the fixture passes
  `acp.WithPromptOverlapPolicy(acp.PromptOverlapConcurrent)`, as `Serve` does; `acpserver/minion_0076_test.go` joins P5c's Files;
  the leg unchanged (the second prompt refused by `claimTurn`); cost: a record note and one line. (b) production reads a superseded
  turn's cause (it wraps `acp.ErrPromptCancelled` and is not it) as `CauseTurn` in `claimTurn`'s or `settleTurn`'s context read, a
  second decision from a context's cause beside `$/cancel_request`'s; cost: MR1 and T14 amended. (c) restate the leg over `Serve`;
  cost: a record row and a new fixture. Doing nothing: the leg hangs the package's suite.
* **Stop 3: an expiry leg no row names.** `TestMinionLifecycle_0076/cancel_waits_bounded` (`lifecycleCancelWaitsBounded`,
  `acpserver/minionbg3_0076_test.go`, R419) asserts the expiry's `interrupted` end, report and estimated roll-up at the cancel's bound,
  which P5c deletes (X5, K6); BR61e, BR61f/h/j/l and BR93 name the other expiry legs, not this one. It fails ("the minion's end is "",
  want interrupted at the expiry"). Options: (a, recommended) restate onto T4 and T11, as BR93 restates its siblings: the cancelled
  turn answers after its drain with no end written; once let go, one end `cancelled`, one report and one roll-up, by the run's own
  goroutine; cost: a record row, one leg. (b) retire it with the expiry, as BR61f; cost: a record row, R419's bound left unasserted. (c)
  keep its assertions with a writer at the bound; cost: K6 reversed. Doing nothing: the leg stays red.
* **Stop 4: L5's core leg against BR88.** `TestTree_0089/wait_abandons` (`subagent/tree_0089_test.go`, P1, L5) has two closers each
  get the abandoned `m2` back from `Wait`; BR88 rules that a second `Wait` "neither waits on its done nor returns it again". It fails
  ("[L5] Wait past its deadline abandoned 0 nodes, want m2 alone", the second call). Options: (a, recommended) restate the leg's
  second call to expect none, BR88's rule, its marks and `abandon` checks unchanged; L5 and BR88 dated notes; cost: a record note, one
  assertion. (b) `Wait` returns an already-abandoned node again without waiting, and `Agent.abandonRest` skips a run already in
  `Agent.abandoned`, so BR88's one warning holds; cost: BR88's wording amended. (c) leave L5 and drop BR88's "nor returns it again";
  cost: two warnings per run at `Agent.Close` after a close, against BR88. Doing nothing: `go test ./subagent/` is red.
* **A record item for the record pass.** g10 with `--built` through P5c (`g10-p5c.log`) exits 1 on one cite: BR34 names
  `Agent.claimRun`, and the names table's deletion row spells it `claimRun`, so the deleted method is checked at the working tree. The
  row's spelling, or the cite's, is the record pass's to fix before P5c's exit.
* **A follow-up, not a stop.** `minionRun.marked` stays: `runStopping` (`acpserver/minionusage.go`, read and unchanged) reads it, and
  with BR92's `mark` deleted nothing sets it, so that read is dead. Removing it writes a file outside P5c's Files.
* **Not run**, the pass having stopped: the race repeats, the soak, the CI steps on the three hosts, the pre-add check, check-records
  and markdownlint on a gate tree, g15.
* **Passes.** This is P5c's first build pass. The tree holds its uncommitted code, kept for pass 2.

### P5c, record pass 2 (2026-12-24)

A record pass after P5c pass 1's stops and the full P5c review, records only: no Go code, nothing staged. HEAD `3459f19`; P5c pass
1's code stays uncommitted in the tree, untouched. Scripts and logs are in `<scratch>/gobble-0089-p5c-rec2/`; the review's in
`<scratch>/gobble-0089-p5c-review/`.

* **The review** (read-only, every run on a scratch copy of the tree, `.git` included). `go test ./acpserver -count=1 -timeout 20m -v`
  hung at `TestMinionDelivery_0076/prompt_while_waiting_refused` (stop 2): the log's last line unchanged across two reads eight
  minutes apart, the command bounded by its own `-timeout`. The same with the three hanging tests skipped: exit 1, 163.5 s, 13 leaf
  FAILs in 6 tests, each held by a ruling or a row (BR61e, BR78, BR94, R459, stops 1 and 3). The three tests alone, their hung legs
  skipped: exit 0, 28 PASS. `go test ./internal/cli/...`: exit 0. Kept legs the built code contradicts and no row or ruling covers:
  none. It found three code defects against decided rows (C1, C3, C4), record items (C2, C5 to C8), three plants that cannot fail
  (PLT14h, PLT14j, PLT14o), one undecided input (a deaf minion's cancel while the root's turn waits on it), one dead read outside the
  Files (`acpserver/minionusage.go` `Agent.runStopping`), and two P5d-only items.
* **Deviation (2026-12-24): the owner's rulings**, each quoted: **"Restate onto Agent.Cancel (Recommended)"** (stop 1, BR95),
  **"Fixture uses Concurrent (Recommended)"** (stop 2, BR96), **"Restate both (Recommended)"** (stops 3 and 4 and BR34's spelling:
  BR97, BR98, BR99), **"C1 with a new Tree method"** (C1, the review's option 2, not the recommended one, BR100; C3 and C4 on their
  recommended options, BR101 and BR102), **"All three as recommended (Recommended)"** (C2, C5, C8: BR103, BR104, BR105), **"Late-cancel
  rule, plus a leg (Recommended)"** (C6, BR106) and **"All as recommended (Recommended)"** (the deaf minion's cancel, BR107;
  `Agent.runStopping`'s dead read, BR108; the three dead plants, BR109; C7, BR110). Each MADR row is decided with its outcome, test
  and plant; B15, T5, T13, T14, L5, L22, MR1, BR34, BR88 and BR90 carry dated notes.
* **The new `Tree` method.** `Tree.Await` (`subagent`, P5c): it waits for a snapshot's `done`s until a channel closes, skips a node
  already `Abandoned`, marks nothing and closes nothing, and returns the nodes not done. A `session/close`'s wait uses it until the
  first of its deadline and `inputEnded`; `Tree.Wait`, which marks, is called only when the close's own deadline fires first (BR100).
  BR88 is unchanged.
* **Files.** Joining P5c: `acpserver/minionrun_0076_test.go` and `acpserver/minionbg6_0076_test.go` (BR95),
  `acpserver/minion_0076_test.go` (BR96), `acpserver/minionusage.go` (BR108). Not joining: `acpserver/extensions.go` (BR106): the
  compaction leg holds the compaction in its summary request through a test-side provider in `acpserver/stoppaths_0089_test.go`, as
  `holdSummary` in `acpserver/compactupdate_test.go` does, so it needs no seam there. `subagent/tool.go` stays unchanged (BR104).
* **Names (BR110).** Read from the working tree's names against `3459f19` (`names_diff.py`, funcs, methods, struct fields and
  package-level names of `acpserver` and `subagent`) and pass 1's entry. Built, 30, unlisted until now: the test hooks
  `Agent.beforeCancel`, `Agent.beforeClaim`, `Agent.afterClaim`, `Agent.beforePublish`, `Agent.beforeAgentClose`, `Agent.watcherWoke`;
  `Options.onNew`, `Agent.endOnce`, `Agent.connectionDone`, `Agent.watch`, `endingReader`, `eitherDeadline`, `Agent.drainRuns`,
  `signalContext`, `cancelCause`, `Agent.turnSignal`, `turnBackground`, `Agent.stoppingRuns`, `Agent.runIsStopping`, `rootOf`,
  `minionConn.childrenOf`, `minionConn.cancelStopped`, `minionConn.releaseTerminalsBy`, `minionTask.joinChildren`,
  `minionTask.awaitTurn`, `minionRun.signal`, `minionRun.stopped`, `minionRun.stopStatus`, `liveSession.abandon`,
  `liveSession.abandonOnce`. Deleted, 13, unlisted until now, with the phase that built each (by `git log -G` from `5cc4f77`): at
  `5cc4f77`, `settleRun`, `reportRun`, `rollRun`, `minionRun.claimed`, `liveSession.expiry`; P4 (`5589366`), `minionRun.isCancelled`,
  `minionRun.spawnWritten`, `minionRun.keepSpend`, `minionRun.keptSpend`, `minionRun.claimSpend`, `minionRun.kept`; P3 (`e33e8ad`),
  `minionTask.claimEnd`, `minionTask.owns`. Pass 2 deletes two more, both at `5cc4f77`: `minionRun.cancelled` (BR105) and
  `minionRun.marked` (BR108). Joining the build rows: `Tree.Await` (BR100).
* **Recount.** P5c: 62 rows (46, and BR95 to BR110) and 69 plants (62, and PLBR95, PLBR100, PLBR102, PLBR103, PLBR106, PLBR107,
  PLBR108; PLBR90, PLT14h, PLT14j and PLT14o re-aimed; PLI4, PLB30c, PLBR88 and PLT13 re-run on restated legs). No row is open; the
  MADR stays `accepted`.
* **P5d notes.** The review's two P5d-only items, `subagent/tool.go` `runForeground`'s doc comment and the unrecovered deferred tail of
  `minionTask.runBackground`, are noted under P5d; neither is a row.
* **Gates** (this macOS machine; go-shared's `check_claims.py` at `dc7de41`). On a fresh clone of `3459f19` with only the two records
  and the README patch (the 0089-MADR row's status note, applied by the coordinator, since the working tree's `docs/README.md` holds
  other edits): g10 `--built P0,P1,P2,P3,P4,P5a,P5b --deleted-at 5cc4f77`, exit 0, MADR "95 of 130 pass, 1 skipped, 34 other", PLAN
  "44 of 47 pass, 3 skipped"; `make check-records`, exit 0 ("rows=164 fail=0 skipped=16"); `make markdownlint`, exit 0; the two
  records linted with the record excludes removed, against `3459f19`'s: no new finding but MD004 (the records' `*` list markers, the
  MADR format's), 867 to 889. On a scratch copy of the working tree (pass 1's code and these records): g10 `--built
  P0,P1,P2,P3,P4,P5a,P5b,P5c --deleted-at 5cc4f77`, exit 1 on one FAIL line, the names row's `Tree.Await`, which pass 2 builds; BR34's
  cite passes.
* **Passes.** P5c pass 2 is P5c's second and last build pass under "Passes"; a third is a record failure.

### P5c, pass 2 (2026-12-24)

The second build pass of P5c, on the owner's rulings of P5c's record pass 2, quoted: **"Commit records; run pass 2
(Recommended)"**, and the two readings **"Confirm: skip abandoned (Recommended)"** (`Tree.Await` skips a node already
`Abandoned`, as `Tree.Wait` does) and **"Confirm (Recommended)"** (production drops `Agent.observe`'s `r.cancel != nil`
guard; PLT14o's mutation stays as written). HEAD `69f3c29`, pass 1's code uncommitted in the tree and built on, never
reverted. Nothing is staged or committed. Scripts and logs are in `<scratch>/gobble-0089-p5c-p2/`. The pass **stopped** at
one row that cannot be met as written (below); the rest of P5c's build is listed under "Not done".

* **Built, code** (every path in P5c's Files).
  * `subagent/tree.go`: `Tree.Await` (BR100), which waits for a snapshot's `done`s until a channel closes, skips a node
    already `Abandoned`, marks nothing, closes nothing and returns the nodes not done.
  * `acpserver/agent.go`: `Agent.closeSessionID` waits with `Tree.Await` until the first of its deadline and `inputEnded`
    (BR100). When the input's end, not its own deadline, ended the wait with the root's turn (`idle`), a minion's turn or a
    run still going, it stops after its step (3): nothing marked, its root left in `Agent.closingRoots` (L22, BR102).
    Otherwise it calls `Tree.Wait` over its snapshot with its own deadline, then `abandonRest` and steps (5) to (8).
    `Agent.awaitMinionTurns` is split into `waitMinionTurns` and `Agent.warnMinionTurns`, with `minionTurnsReleased`, so
    a close given over at the input's end logs no "did not release in time" warning. `claimTurn` reads its context's
    cause once, before the claim, in the claim's own section of `Agent.mu` (BR103): `acp.ErrPromptCancelled` or
    `context.Canceled` closes the new turn's signal through `Agent.cancelTurn` once `Tree.BeginTurn` has made it. The
    SDK records the cause on the context before it calls `Agent.Cancel` (`agent_gen.go`, the cancel case) and before the
    observer runs (`connection.go:1918`, `handleCancelRequest` before `observe`), so a cancel after that section finds
    the claim and reaches the turn through `cancelEarly` or its signal, and PLT14n stays live. `Agent.observe` matches
    by `turnReq` alone (BR109).
  * `acpserver/minionbg.go`: `settleTurn`'s held path waits through `Agent.holdTurn` (BR101). It reads the turn's signal
    first, then `turnBackground.Outstanding`, and waits on `Inbox.Wait` under the signal. `Inbox.Wait` takes pending
    reports, so the reports its waits take are restored for the next prompt (R98) on return. Reading the signal before
    the count is needed because a root's cancel closes the signal before it makes the runs `Stopping`; with the count
    first, pass 2's first form answered R147's held legs `cancelled` without `_meta.gobble.heldOutcome`
    (`cancel_while_held`, `cancel_while_held_stop`; `suite1.log`), fixed before the next run.
  * `acpserver/minionconn.go`: `minionConn.cancelStopped` wakes a stopped background run's parent's inbox (BR107).
  * `acpserver/minion.go`: `minionRun.cancelled` deleted, with its write in the run's cancel (BR105).
    `minionRun.marked` deleted (BR108).
  * `acpserver/minionusage.go`: `Agent.runStopping` reads the node alone, its dead read of `marked` and its doc comment's
    "or its mark is set" gone (BR108).
* **Built, tests.**
  * `subagent/tree_0089_test.go`: `TestTreeAPI_0089/await_marks_nothing` (BR100's core leg). `TestTree_0089/wait_abandons`
    restated: its second `Wait` expects none (BR98).
  * `acpserver/minion_0076_test.go`: the fixture serves its agent through `connectConcurrent`, `acptest.Connect`'s pipes
    with `acp.WithPromptOverlapPolicy(acp.PromptOverlapConcurrent)` (BR96). `acpclient/acptest` takes no options and is
    outside the Files, so the fixture builds the pair itself, with the same cleanup and recorder.
  * The eight BR95 legs cancel their minion through `Agent.Cancel` naming its id (`cancelMinion`, in
    `acpserver/miniontask_0089_test.go`), their assertions unchanged.
  * BR78: `pastBound` moved onto the root's `session/cancel` (`cancelRootOf`), the call's cancelled return within
    `closeWait`, and a check that the node is `Stopping`. `past_closewait_close_one_end` now asserts no end of the run in
    the sealed file (K6, E9) in place of the end written at R375's bound.
  * BR94: `foreground_turn_after_cancel` and `claim_released_at_turn_end` moved onto the root's cancel, the call's return
    within `closeWait` and the node `Stopping` (the latter's `marked` read is now `Node.Stopping`). `turn_past_closewait`
    likewise, its R375 roll-up checks read after the run's real end (see the stop).
  * BR97: `cancel_waits_bounded`. BR93: `real_end_after_expiry_dropped` and `expiry_claim_outstanding_zero`, each with
    "[R419,K6] N end(s) of s2 before its real end, want none".
  * BR55 item (2), R459's `turn_ends_after_claim`: one end, `cancelled`, and no "dropped" warning.
  * BR61e: `expiry_frees_slot`. The root's script gains one reply, for the deaf run's late report in the second turn (T13,
    T2), and the leg checks the node `Stopping`.
* **Gates run** (this macOS machine). `gofmt -l acpserver subagent`: empty. `go vet ./acpserver/ ./subagent/`: exit 0.
  `go test ./acpserver/ ./subagent/ -count=1` (`suite3.log`): `subagent` ok; `acpserver` exit 1 on one leg alone,
  `TestMinionRollUp_0076/turn_past_closewait` (the stop). The hang of pass 1 (`prompt_while_waiting_refused`) is gone, and
  the package ran in 69.8 s.
* **Rows red to green: 15 of 62 whole.** BR67 (pass 1), BR95, BR96, BR97, BR98, BR108, BR61e, BR61g, BR61i, BR61k (its leg unchanged and passing), BR61m,
  BR78, BR92, BR93, and B15 through BR95's `late_always_after_cancel`. Each red is pass 1's or the review's failure of that
  leg (`per-test.log`, `suite-skip3.log`); each green is in `suite3.log`. Partial: BR88 (core leg only), BR94 (two of
  three legs), BR100 (core leg only). Code built, with no leg yet: BR101, BR102, BR103, BR105, BR107, BR109.
* **Stop: BR94's `turn_past_closewait` cannot keep R375's estimated roll-up.** BR94 reads "`turn_past_closewait` keeps
  R375's roll-up checks", one of which is "the roll-up past closeWait: estimated true". From P5c, no claimant writes at the
  bound (K6). The run's own goroutine writes its roll-up once its turn returns (T11), from its complete log, and every live
  end passes `estimated` false (`acpserver/minion.go` `runForeground`, `acpserver/minionbg.go` `runBackground`; only
  reconcile marks a roll-up estimated, R378). The leg fails on "[R375] the roll-up past closeWait: estimated false,
  costUnknown false, input 1000; want true, false, 1000 (what was counted)" (`suite3.log`); its other checks hold. Options,
  recommended first:
  1. **Restate the check**: one roll-up, written by the run's own goroutine at its real end, exact (not estimated), holding
     the 1000 input tokens counted. R375's estimate at the bound is retired with the claimant (X5, K6), as BR93 and BR97
     restate their siblings. BR94 gets a dated note. Cost: a record note and one assertion's expected value.
  2. **Mark the run's own roll-up estimated** when its foreground call returned at the bound before its turn did. Cost: a
     production change and a new meaning of "estimated" (the call answered before the usage was final), which R378 and
     reconcile do not share; a row amended.
  3. **Retire R375's estimate check from the leg** and keep its count and input checks. Cost: R375's "past closeWait"
     wording is left without a guard.

  Doing nothing: `acpserver`'s suite stays red on this leg, and P5c cannot exit.
* **Not done**, the pass having stopped:
  * Every new leg the rows name and pass 1 did not build: T4's `cancel_by_trigger` and its held legs; T5's
    `wait_by_trigger` (BR104's restated close cause); T14's `TestStopPaths_0089` (19 legs, `late_cancel_before_claim`
    BR103, `compaction_cancel` BR106, the `minion_cancel/deaf_tool` variant BR107, and the restated `input_end`,
    `connection_closed` and `cancel_request_after_turn` BR109); L21's `TestCLIExit_0089` (`internal/cli/exit_0089_test.go`);
    L22's two legs with BR100's added check and BR102's `deaf_root_turn`; L26's seven legs; T13's
    `new_prompt_ignores_stopping` and its `held_response` variant (BR101); BR90's restated variant (BR105); B2 to B30's
    legs; T9 to T11; BR87's `two_closers` legs; BR88's wired `after_close_abandoned`; BR89's restated
    `late_update_dropped`; BR91's two legs; MR15.
  * The names table (BR110), with this pass's unexported names: `Agent.holdTurn`, `waitMinionTurns`,
    `Agent.warnMinionTurns`, `minionTurnsReleased`, and the test helpers `connectConcurrent`, `cancelMinion` and
    `cancelRootOf`.
  * BR34's spelling and g10 `--built ..,P5c` (BR99).
  * The plants: of 69, only pass 1's two (PLBR67, PLBR88's core half).
  * The race repeats, the Linux soak, the CI steps on the three hosts, the pre-add check, check-records and markdownlint on
    a gate tree.
* **Passes.** This is P5c's second and last approved build pass. ~~A third is a deviation for the owner.~~ *(2026-12-24:
  the owner ruled on it; see "P5c, passes 3a, 3b and 3c" below.)*

### P5c, deviation and pass split (2026-12-24)

Pass 2 stopped on BR94 and ran out of room, and a third pass on one phase is a deviation (the global rule). The owner ruled
both, quoted. Records only: no code is touched, and pass 1's and pass 2's uncommitted code stays in the tree as it is.

**Deviation 1: BR94's `turn_past_closewait`.** Ruled **"Restate to one exact roll-up (Recommended)"**. The leg expects one
roll-up, written by the run's own goroutine at its real end (T11, K6), exact (`estimated` false, `costUnknown` false) and
holding the 1000 input tokens counted. R375's estimate at the bound is retired with the claimant (X5, K6), as BR93 and BR97
retired their siblings'. The MADR's BR94 row carries a dated note, and the MADR a dated amendment. Option 1 of pass 2's
stop; options 2 and 3 are not taken. The leg's other checks stand. It is built in pass 3a (BR94's remaining leg).

**Deviation 2: the pass split.** Ruled **"Split the rest into 3 named passes (Recommended)"**. The owner authorised these
three passes, 3a, 3b and 3c, in this order, each a fresh subagent with a self-contained brief. **A further pass, a fourth
build pass of P5c, is a stop** for the owner, as is any pass that ends without its exit criterion. P5c's rows (62) and plants
(69) are unchanged; only their build order is split. Of the 62 rows, pass 1 and pass 2 left 15 whole green (BR67, BR95 to
BR98, BR108, BR61e, BR61g, BR61i, BR61k, BR61m, BR78, BR92, BR93, B15). The other 47 are assigned to exactly one pass below
(3a 13, 3b 32, 3c 2). A script (a scratch check, not committed) parsed P5c's Rows line above and pass 2's "Rows red to
green" list: 62 rows, 15 green, 47 remaining; none of the 47 missing from 3a, 3b and 3c and none in two (the MADR's P5c
phase column agrees for every BR row but BR66, P5b's row whose L26 legs P5c holds, and BR61e to BR61m, whose table has no
phase column of that shape).

**Pass 3a, turns and cancel** (13 rows). `T4`, `T5` (with BR104), `T14` (with BR103, BR106, BR107 and BR109: its 19 legs in
`TestStopPaths_0089`), `T13` (with BR101 and its `held_response` variant), `BR90` (its restated variant, BR105), `BR94` (its
remaining leg, and `turn_past_closewait` as restated), `BR101`, `BR103`, `BR104`, `BR105`, `BR106`, `BR107`, `BR109`. Also
T4's `cancel_by_trigger` and held legs and T5's `wait_by_trigger`. *Exit criterion*: every one of those 13 rows has its legs
built, each seen to fail on its plant where it has one (PLT4a to PLT4c, PLT5, PLT5b, PLT14a to PLT14s that these legs
catch, PLT13), `gofmt -l`, `go vet` and `go test ./acpserver/ ./subagent/ -count=1` green on this machine, nothing staged or
committed. *Stop rule*: a leg that cannot be met as the row states it, or a row that needs a code path no row names, is
reported with its evidence and the pass ends; no workaround, no third attempt on one leg.

**Pass 3b, exit and close** (32 rows). `L21` (with `internal/cli/exit_0089_test.go`, `TestCLIExit_0089`), `L22` (BR100's
wired half and BR102's `deaf_root_turn`), `L26` (seven legs), `B2`, `B5`, `B12`, `B13`, `B16`, `B17`, `B18`, `B19`, `B20`,
`B21`, `B23`, `B25`, `B26`, `B27`, `B28`, `B29`, `B30` (B2 to B30 except B15), `T9`, `T10`, `T11`, `BR87` (`two_closers`
legs), `BR88` (the wired `after_close_abandoned` leg), `BR89` (the restated `late_update_dropped`), `BR91` (two legs),
`MR15`, `BR100`, `BR102`, and, named by neither the owner's list nor the pass 2 entry, `BR79` (BR72's rule for `exitWait`
with L21's and L22's legs) and `BR80` (BR71's order through B16's join and B30's writes), which travel with the rows they
govern. *Exit criterion*: the 32 rows' legs built, each seen to fail on its plant where it has one (PLB2 to PLB30, PLT10,
PLT11, PLL21, PLL22, PLL22b, PLL26a to PLL26e, PLBR87, PLBR88, PLBR91 that these legs catch), the same three local gates
green, nothing staged or committed. *Stop rule*: as 3a's; and a Windows-only difference in L21's or L22's CLI legs (BR79)
is reported, not worked around.
*(2026-12-24: the rest of this pass is split on the owner's ruling, **"Split 3b into 3b1/3b2"**: passes 3b1 and 3b2, in "P5c, record pass 3" below; this paragraph's 32 rows stand as the row list, and the passes below replace it as the build order.)*

**Pass 3c, closing gates** (2 rows, and the phase's gates). `BR110` (the names table, plus pass 2's `Agent.holdTurn`,
`waitMinionTurns`, `Agent.warnMinionTurns`, `minionTurnsReleased`, and the test helpers `connectConcurrent`, `cancelMinion`
and `cancelRootOf`), `BR99` (g10 `--built ..,P5c`), BR34's spelling, then all 69 plants run and caught, the race repeats
(`-race -count=50`, `GOMAXPROCS=2`, Linux and this Mac), the `depth1_inbox` measure, the 1,000-run Linux soak, every CI step
on the three hosts (`run-on-host`), the pre-add check, `make check-records` and markdownlint. *Exit criterion*: P5c's phase
criterion, no blocker, every one of the ~~62~~ 63 rows tested, all ~~69~~ 70 plants caught, every gate exit 0 and recorded with its
command and exit code; then one commit, P5c's, on the owner's word. *Stop rule*: a plant that is not caught, a repeat or soak
failure, or a CI step that fails is reported with its log and the pass ends; the commit is not made.

**Passes.** The execution record numbers the passes of P5c: pass 1, pass 2, then 3a, 3b and 3c, each its own entry. The
owner authorised exactly these three; a fourth is a stop. *(2026-12-24: 3b is replaced by 3b1 and 3b2, **"Split 3b into 3b1/3b2"**; see "P5c, record pass 3".)*

### P5c, pass 3a (2026-12-24)

The first of the three named passes the owner authorised after pass 2's stop, quoted: **"Split the rest into 3 named passes
(Recommended)"**. Pass 3a is "turns and cancel" (the split section above): T4, T5, T14, T13, BR90, BR94, BR101, BR103,
BR104, BR105, BR106, BR107 and BR109. HEAD `2a15b90`, passes 1's and 2's code uncommitted in the tree and built on, never
reverted. Nothing is staged or committed. Scripts and logs are in `<scratch>/gobble-0089-p5c-p3a/`. Its stop rule, quoted
from the split section: "a leg that cannot be met as the row states it, or a row that needs a code path no row names, is
reported with its evidence and the pass ends; no workaround, no third attempt on one leg." The pass **stopped** on one T14
leg, `root_opened_after_input_end` (below); every other 3a leg is built.

* **Built, code** (in P5c's Files).
  * `acpserver/agent.go`, `acpserver/minionbg.go`: the test hook `Agent.afterMinionTurn`, run on a background run's goroutine
    once its turn has returned (or its claim was refused), before the run reads its stop and moves its node into Ending: T4's
    `afterTurn`. T4's `beforeTurn` is the existing `Agent.beforeMinionClaim` (the run's claim of its turn) and its `beforeEnd`
    the existing `Agent.beforeMinionEnd` (Ending's entry, after `Freeze`). The tree's `Hooks` has no turn hooks, and an
    exported field there would be a name the table does not list. `Agent.afterMinionTurn` is an unexported name for 3c's
    names table (BR110), with pass 2's.
* **Built, tests.**
  * `acpserver/minionlifecycle_0089_test.go`, `TestMinionLifecycle_0089` (T4, T13, BR90, BR101, BR105):
    `cancel_by_trigger/{session_cancel,session_close,connection_dropped,agent_close}`, each with the sub-legs `at_before_turn`,
    `at_in_turn`, `at_after_turn` and `at_before_end` (the trigger lands while the run is held at that hook); `session_close`'s
    variant `turn_returned_before_remove` (BR90 as BR105 restates it); the held legs `session_cancel_held` and
    `session_close_held`; `cancel_bounded`; `cancel_while_held` (R147's `lifecycleCancelWhileHeld`, run under T4's name); and
    `new_prompt_ignores_stopping` with its variant `held_response` (BR101).
  * `acpserver/minionforeground_0089_test.go`, `TestMinionForeground_0089/wait_by_trigger` (T5, BR104): `session_cancel`,
    `session_close`, `connection_dropped`, `agent_close`, `session_cancel_held`, `session_close_held`; a close's legs assert the
    `interrupted` report.
  * `acpserver/stoppaths_0089_test.go`, `TestStopPaths_0089` (T14, MR15, BR103, BR106, BR107, BR109): `session_cancel`,
    `minion_cancel` with its variant `deaf_tool`, `late_cancel`, `late_cancel_before_claim`, `cancel_request`,
    `cancel_request_before_claim`, `session_close`, `agent_close`, `input_end`, `serve_context_ends`, `connection_closed`,
    `compaction_cancel`, `refused_prompt_then_cancel`, `second_prompt_refused`, `cancel_between_claim_and_begin`,
    `cancel_request_after_turn`, `cancel_request_respelled_id/{number,string}` (`7` and `7.0`; `"a"` and `"\u0061"`) and
    `serve_joins_watcher`. `cascade_depth2` and `halt` are P6's (T14's phase cell). The Serve legs run over a test client
    that writes raw JSON-RPC (`rawPeer`), so a leg chooses each request's id and spells `$/cancel_request` as a client may;
    it allows a permission request as `acptest.Client` with `Allow` does.
  * `acpserver/minionentries_0076_test.go`: BR94's `turn_past_closewait` restated as ruled: one roll-up, written at the run's
    real end, `estimated` false, `costUnknown` false, input 1000.
  * Every leg runs in a `testing/synctest` bubble: "stays blocked" is read at `synctest.Wait`, and the bounds on the fake
    clock.
* **Readings, recorded, not stops.**
  1. T4's "at hooks `beforeTurn`, `afterTurn` and `beforeEnd` of the run" is read as the trigger landing with the run held at
     each hook, plus the run inside its turn. At `beforeEnd` a session/cancel's cause comes after `Freeze`, so the run ends
     with its turn's status, `completed` (B21), while a close's or the exit's mark still makes it `interrupted` (B13, BR86).
  2. T4's `…/cancel_while_held` is R147's existing leg body, run under `TestMinionLifecycle_0089`; `…/cancel_bounded` is new
     (the drain answers exactly one `closeWait` after the cancel, the deaf run `Stopping`).
  3. `connection_closed` closes the stored connection (`Agent.outerConn`) from the in-package test, not through
     `acpserver/export_test.go`, which is outside P5c's Files.
  4. A root turn's T1 wait holds while any run it started is not `Stopping`, so BR103's "a background run left from an
     earlier turn" and `cancel_request_after_turn`'s "a turn ends while its background minion runs on" are made by the user's
     cancel of a minion whose tool ignores its context: the turn ends (BR107) and the run is left `Stopping`.
  5. A plant's failure differs from the catch its row describes, each still caught on its own leg: PLBR103 and PLT14e plant a
     prompt whose context is already cancelled at its claim, and `runTurn` answers it `cancelled` through its own early return
     (`cancelledWaiting`, `acpserver/agent.go:1576`) without reaching `settleTurn`, so nothing hangs: each fails on its leg's
     `onStop` check (no `CauseTurn` on the new turn's signal), not on "never answered" or "stays blocked". PLT14r's first turn,
     under `PromptOverlapSupersede`, ends on its context with no `Agent.Cancel`, so `settleTurn` waits on its open signal: it
     never answers, where the row says "answers it `cancelled`". Record items for the owner (the MADR's catch text), not code. *(2026-12-24: ruled **"Confirm, but re-aim the plants"**; the re-aim stopped, see "P5c, pass 3b".)*
* **Stop: T14's `root_opened_after_input_end` cannot be met as the row states it.** *(2026-12-24: ruled **"Restate the test (Recommended)"**; see "P5c, pass 3b".)* The leg: "hook `beforePublish`, at
  `newSessionOn`'s publish, holds a `session/new` received before the input's end until `endConnection` has run; after
  release `onStop` records `CauseExit` on the new root's tree, and a prompt on it received before the end answers with its
  `minion` call refused as A7". Two of its clauses cannot hold, by reading, with no leg built:
  1. *`onStop` sees no stop.* The publish's `stopRoot` (`acpserver/agent.go:1249`) runs `Tree.Shutdown(CauseExit)` on a tree
     with no turn signal and no node; `Shutdown` (`subagent/tree.go:508`) calls `closeSignal`, the one caller of `OnStop`,
     only for a current turn signal and live nodes, so nothing is recorded. A prompt's later `Tree.BeginTurn` on the closing
     tree closes its new signal with `s.Close` directly (`subagent/tree.go:550`), not through `closeSignal`: still no record.
  2. *No prompt received before the end can reach the new root.* The session is in `Agent.sessions` only after the publish
     the hook holds, and its id reaches the client only in `session/new`'s answer: a prompt sent before the input's end, on a
     predicted id, is refused "unknown session" by `promptOn`'s `sessionOrRefusal` at once; after the input's end the client
     can send nothing.
  Options, recommended first:
  1. **Restate the leg (recommended).** The input's end is `Agent.endConnection` called by the test, as the input wrapper
     calls it, while `session/new` is held at `beforePublish`, the pipe still open; the prompt on the new root is sent after
     the release; `onStop`'s check is restated onto the tree: the prompt's turn signal, begun on the closing tree, is closed
     with `CauseExit` (read at `afterClaim`'s release), and its `minion` call is refused as A7. PLT14s unchanged (caught on
     the A7 refusal). Cost: a record note on T14 restating two clauses; no code.
  2. **Make the closed-at-birth signal visible.** `Tree.BeginTurn` on a closing tree closes its signal through `closeSignal`,
     so `onStop` records the new root's id with `CauseExit` at the prompt's claim; with option 1's reading of the input's end
     and the prompt. Cost: a `subagent` change no row names, T14 and the stop-signal section amended.
  3. **Retire the prompt half.** The leg asserts only that a root published after the input's end has its tree shut: a start
     under it, through `minionTask.Start`, refused as A7; PLT14s caught there. Cost: T14's wire-level prompt check and its
     `onStop` clause retired.
  Doing nothing: T14 stays one leg short, PLT14s is not run, and P5c cannot exit.
* **Rows red to green: 12 of 3a's 13 whole.** T4, T5, T13, BR90, BR94, BR101, BR103, BR104, BR105, BR106, BR107 and BR109,
  each red on its plant (below; BR94's `turn_past_closewait` was also red on pass 2's tree, `suite0.log`) and green in
  `suite-3a.log`. T14 partial: 18 of its 19 legs (and `minion_cancel/deaf_tool`) built and green, `root_opened_after_input_end`
  stopped.
* **Plants: 31 run, 31 caught** on this macOS machine (go-shared's `plant.py` at `dc7de41`, through `run-heavy`;
  `plants-p3a.json`, `plants-p3a.log`, `plants-p3a-rerun.log`, `plants-p3a-br104.log`): PLT4a, PLT4b, PLT4c; PLT5, PLT5b,
  and PLT5b again on `session_close_held` (BR104); PLT13, and again on `held_response` (BR101); PLBR90 (BR105's re-aim, at
  `minionRun.stopStatus`); PLBR78 on BR94's three legs; PLT14a to PLT14j and PLT14m to PLT14r, PLT14h, PLT14j and PLT14o
  as BR109 re-aims them; PLBR103, PLBR106 (at `liveSession.compacting`, which `runCompaction` sets under `Agent.mu`) and
  PLBR107. The first run caught 24 of 30; six were not caught on their want text and were run again after a fix: PLBR90
  (the leg's message reworded to the row's), PLT13-held_response (the variant runs before its leg's own body, which a
  failure of that body ended), PLBR106 (its first form declared a field `liveSession` already has; it did not compile),
  PLBR103, PLT14e and PLT14r (want text set to the failure their leg gives; reading 5). PLT13, PLT14b and PLBR107 ran
  again on the reordered legs. PLT14s is not run (the stop).
* **Gates** (this macOS machine). `gofmt -l acpserver subagent`: empty. `go vet ./acpserver/ ./subagent/`: exit 0.
  `go test ./acpserver/ ./subagent/ -count=1` (`suite-3a.log`): exit 0, `acpserver` 72.3 s, `subagent` ok; no failure
  outside 3b's rows (3b's legs are not built yet, so none of them runs). The three new tests with `-count=10`: exit 0.
* **Not done** (3b's and 3c's, as the split assigns them): L21, L22, L26, B2 to B30 but B15, T9 to T11, BR87, BR88's wired
  leg, BR89, BR91, MR15's rows beyond T14's legs, BR100's and BR102's wired halves, BR79, BR80; the names table (BR110,
  now with `Agent.afterMinionTurn`); g10 and BR34's spelling (BR99); the other plants; the race repeats, the soak and every
  CI step.
* **Passes.** This is P5c's pass 3a, the first of the three the owner authorised; 3b and 3c come next.

### P5c, pass 3b (2026-12-24)

The second of the three named passes the owner authorised after pass 2's stop, quoted: **"Split the rest into 3 named passes
(Recommended)"**. Pass 3b is "exit and close" (the split section above), with pass 3a's two leftovers: its stop and its
readings. HEAD `2a15b90`, passes 1's, 2's and 3a's code uncommitted in the tree and built on, never reverted. Nothing is
staged or committed. Scripts and logs are in `<scratch>/gobble-0089-p5c-p3b/`. Its stop rule, quoted from the split
section: "as 3a's; and a Windows-only difference in L21's or L22's CLI legs (BR79) is reported, not worked around", 3a's
being "a leg that cannot be met as the row states it, or a row that needs a code path no row names, is reported with its
evidence and the pass ends; no workaround, no third attempt on one leg." The brief adds: a plant that cannot be re-aimed to
its recorded catch without a production change is a stop. The pass **stopped** at its records step, on that rule (below);
no Go code was written.

* **Deviation (2026-12-24): the owner's rulings on pass 3a**, each quoted.
  * **"Restate the test (Recommended)"** (pass 3a's stop). T14's `root_opened_after_input_end` calls `Agent.endConnection`
    itself, as the input wrapper does, while `session/new` is held at `beforePublish`; it sends the prompt on the new root
    after the release; it checks the new turn's signal closed with `CauseExit` and the prompt's `minion` call refused as A7.
    PLT14s unchanged. The MADR's T14 row carries a dated note; no code change.
  * **"Confirm, but re-aim the plants"** (pass 3a's readings; not the recommended option, which was to correct the catch
    text). Confirmed: T4's hooks are `Agent.beforeMinionClaim`, the new test hook `Agent.afterMinionTurn` (for 3c's names
    table, BR110) and `Agent.beforeMinionEnd`; the legs of BR103 and `cancel_request_after_turn` use a deaf minion left
    `Stopping` by the user's cancel of it. T4, BR103 and BR110 carry dated notes. To re-aim: PLBR103 and PLT14e (the record
    says a hang; today each is caught on its leg's `onStop` check) and PLT14r (the record says the first turn answers
    `cancelled`; today it is caught because the first turn never answers). The re-aim is the stop below.
  * The MADR carries a dated amendment naming both rulings and the stop.
* **Stop: none of PLBR103, PLT14e and PLT14r can be re-aimed to its recorded catch without a production change.** Read at
  the working tree, no leg built, no file of the tree changed.
  1. *PLBR103 and PLT14e: a prompt cancelled before its claim never reaches `settleTurn`.* Both legs cancel the prompt
     before its claim (BR103's `late_cancel_before_claim` by `session/cancel`, T14's `cancel_request_before_claim` by
     `$/cancel_request`), so the SDK has cancelled the prompt's context before `claimTurn` runs, and `claimTurn`'s
     `turnCtx` (`acpserver/agent.go:1717`) is born ended. `runTurn` reads it after `waitTurnDiscovery` and returns through
     `cancelledWaiting` (`acpserver/agent.go:1575` to `1576`), which answers `cancelled` without calling `settleTurn`, the
     one place a turn waits on its signal (`acpserver/minionbg.go:576` to `583`). Whatever `claimTurn` does with the cause
     (the two plants: it excludes `acp.ErrPromptCancelled`, or it reads nothing), the prompt answers at once and the
     release's `EndTurn` ends the open signal; nothing in the bubble blocks. Each is caught only by its leg's `onStop`
     check (`plants-p3a-rerun.log` lines 10 and 11 in `<scratch>/gobble-0089-p5c-p3a/`: "[T14,BR103] onStop recorded []
     for the new turn's signal after the claim, want CauseTurn once"; "[T14] onStop recorded no stop of s1, want its
     signal closed with 4: []"). A hang needs a second change, to `runTurn`'s early return, which is production code no
     row names. A leg cannot make it: the cancel must come before the claim.
  2. *PLT14r: a superseded turn can only wait on its signal.* With no `acp.WithPromptOverlapPolicy`, the SDK's default,
     `PromptOverlapSupersede`, cancels the running prompt's context with a cause wrapping `acp.ErrPromptCancelled` and
     calls no `Agent` method (acp-go-sdk2 `v1.38.0` `connection.go:762` to `765`). The first turn answers `cancelled` out
     of its loop and `settleTurn`'s cancelled path waits on `<-sig.Stopped()` with no bound (`acpserver/minionbg.go:576`
     to `578`); by MR1 a context's end decides nothing, so no `Agent` path closes that signal. The first turn never answers
     (`plants-p3a-rerun.log` line 13: "[T14,MR15] the first turn never answered once its minion reported"). To answer it
     `cancelled`, production must read the superseded cause as `CauseTurn` (pass 1's stop 2, option (b), which the owner
     did not take).

  Options, recommended first:
  1. **Keep the three mutations; restate their catch text to what their legs give (recommended).** PLBR103 on
     `late_cancel_before_claim`'s `onStop` check, PLT14e on `cancel_request_before_claim`'s, PLT14r on
     `second_prompt_refused`'s "the first turn never answered". Each defect is still caught on its own leg, and each catch
     is the built code's behaviour under MR1. This is pass 3a's reading 5, recommended again because the re-aim proves to
     need production changes. Cost: dated notes on BR103's and T14's plant cells; no code.
  2. **Change production so the recorded catches are reachable.** (a) `runTurn`'s early return for a turn cancelled before
     its first call goes through `settleTurn`, so a pre-cancelled turn with runs waits on its signal and drains them (T4's
     drain); PLBR103 and PLT14e then hang as recorded. (b) `settleTurn` reads a superseded prompt's cause as `CauseTurn`
     and closes its signal, so PLT14r's first turn answers `cancelled`; MR1 amended. Cost: a record pass for two new rows
     with legs and plants, MR1, T4 and T14 notes, production edits in `acpserver/agent.go` and `acpserver/minionbg.go`,
     and T4's and T14's legs re-run.
  3. **Re-aim PLT14r by its leg; restate the other two.** `second_prompt_refused` ends, after its checks, with the root's
     `session/cancel`: without the plant the first turn has already answered `end_turn` and the cancel finds no turn; with
     it the cancel closes the open signal and the first turn answers `cancelled`, failing on "want end_turn", the recorded
     catch. PLBR103 and PLT14e have no leg-side re-aim (item 1) and take option 1's text. Cost: one step added to a T14
     leg, a T14 note, two catch texts restated.

  Doing nothing: the three plants stay caught on checks other than the ones the record states, and the record's catch
  text for them stays false; 3c's full plant run would use pass 3a's want texts.
* **Gates on the records** (this macOS machine; a scratch clone of `2a15b90` with the working tree's MADR and PLAN; go-shared's
  `check_claims.py` at `dc7de41`; `gates.log`). g10 `--symbols --built P0,P1,P2,P3,P4,P5a,P5b --deleted-at 5cc4f77`, both
  records: exit 0, MADR "95 of 130 pass, 1 skipped, 34 other", PLAN "46 of 49 pass, 3 skipped, 0 other". `make
  check-records`: exit 0 ("rows=164 fail=0 skipped=16"). `make markdownlint`: exit 0 (the repository's config excludes
  the records). The two records linted with markdownlint-cli2's defaults (`lint_delta.py`): three MD029 findings, all in
  pass 3a's options list (its entry's ordered list after an earlier one), present in the working tree before this pass's
  edits (`lint-tree/lint.log`); none in this pass's text.
* **Not done**, the pass having stopped at its records step: the T14 leg as restated, the three re-aimed plants, and
  every one of 3b's 32 rows (L21 with `internal/cli/exit_0089_test.go`, L22 with BR100's wired half and BR102, L26, B2 to
  B30 but B15, T9 to T11, BR79, BR80, BR87, BR88's wired leg, BR89, BR91, MR15). None depends on the stop's ruling but
  the T14 leg's plant run.
* **Passes.** This is P5c's pass 3b, the second of the three the owner authorised. It ended at its records step with no
  row built; 3c's scope assumes 3b's rows, so what follows is the owner's.

#### P5c, pass 3b, re-run (2026-12-24)

Pass 3b run again in full on the owner's word, after the attempt above stopped at its records step. HEAD `2a15b90`;
passes 1's, 2's and 3a's code and the attempt's record edits uncommitted in the tree and built on, never reverted.
Nothing is staged or committed. Scripts and logs are in `<scratch>/gobble-0089-p5c-p3b-r/`.

* **Deviation (2026-12-24): the owner's rulings on the attempt's stop**, each quoted.
  * **"Re-aim PLT14r via its leg; restate 2 (Recommended)"** (option 3 of the stop above). T14's
    `second_prompt_refused` ends, after its checks, with the root's `session/cancel`, and the first turn's answer is read
    after it. Without PLT14r the first turn has already answered `end_turn` and the cancel finds no turn. With it, the
    superseded first turn waits on its open signal (MR1) until that cancel closes it with `CauseTurn`, then answers
    `cancelled`: the expected failure is the leg's "[T14,MR15] the first turn answered …; want end_turn", its answer
    `cancelled`. PLBR103's and PLT14e's catch text is restated to what their legs give: PLBR103 on
    `late_cancel_before_claim`'s "[T14,BR103] onStop recorded [] for the new turn's signal after the claim, want
    CauseTurn once", PLT14e on `cancel_request_before_claim`'s "[T14] onStop recorded no stop of s1, want its signal
    closed with …"; neither hangs. No production change. The MADR's T14 and BR103 rows carry dated notes, and the MADR a
    dated amendment.
  * **"Re-run 3b in full (Recommended)"**. This re-run counts as pass 3b, not a fourth build pass: the attempt above
    stopped at its records step and built no code. A further pass after 3c is a stop.
* **Stopped by the owner's word mid-build** (2026-12-24), while appending two `TestMinionLifecycle_0089` legs. Its
  partial work stayed in the tree, unreviewed; nothing was staged or committed.

#### P5c, pass 3b, resume (2026-12-24)

Pass 3b continued on the owner's word, quoted: "gobble P5c: finish 3b, then 3c". It is still pass 3b. HEAD `2a15b90`.
Nothing is staged or committed. Scripts and logs are in `<scratch>/gobble-0089-p5c-p3b-resume/`. The stop rule is the
split section's, quoted under "P5c, pass 3b" above. The pass **stopped** on that rule (below).

* **Step 0, the partial work checked** (files changed since pass 3a's staging list, by modification time and content;
  each read in full or by its diff against HEAD).
  1. The re-run changed six files: the MADR (not in 3a's list), the PLAN, `acpserver/stoppaths_0089_test.go`,
     `acpserver/minionlifecycle_0089_test.go`, `acpserver/minionclose_0089_test.go` and
     `acpserver/minionbg3_0076_test.go`. `acpserver/minionforeground_0089_test.go` is pass 3a's, unchanged since; the
     three `_0089` test files named "new" were in 3a's staging list already. No production file changed after 3a. All
     six are in P5c's Files. No content unrelated to 3b's rows and no instruction-like comment was found.
  2. The record edits match the owner's four rulings word for word: the MADR's two dated amendments, and the notes on
     T4, T14, BR103 and BR110.
  3. The legs built: T14's `root_opened_after_input_end` as restated, and `second_prompt_refused`'s closing
     `session/cancel` (PLT14r's re-aim); L22's `close_wait_skipped_at_input_end` (with BR100's added check and BR102's
     `deaf_root_turn`) and `cancel_wait_skipped_at_input_end`; BR87's `two_closers/exit_deadline_first` and
     `exitWait` on L5's four legs; BR88's `after_close_abandoned`; BR89's restated `late_update_dropped`; T11's
     `late_end_after_cancel`. The two lifecycle legs it was appending are complete and green.
  4. One check was narrowed after a red: `abandonWarnings` first counted every warning naming the run. It failed
     because `Agent.warnMinionTurns` also warns "a closing minion's turn did not release in time". It now counts only
     lines with "abandoned", which is the rows' "one abandonment warning" (L22, BR88). The row is not loosened.
  5. `go vet ./acpserver/... ./subagent/...`: exit 0. `gofmt -l acpserver subagent internal`: empty.
* **Plants** (go-shared's `plant.py` at `6597b8c`, through `run-heavy` on this macOS machine; `plants-verify.json`,
  `plants-verify.log`): 14 run, 11 caught, 3 not caught.
  * Caught. PLT14s, on the A7 refusal. PLT14r, on its recorded catch: "[T14,MR15] the first turn answered
    "cancelled", <nil>; want end_turn". PLBR103 and PLT14e, on their restated `onStop` checks. PLBR87. PLBR71, on
    BR89's leg 20 runs in 20, "[R409] the ended run counted 1 tool call(s) after an update, want 0". PLL22, on both L22
    legs. PLBR100's core leg. PLBR102. PLT11.
  * **Not caught: PLBR88** (wired leg), "nothing failed". `deafBound` lets the deaf `s2` go after 20 s, and
    `defectBound` is also 20 s. With the planted `Tree.Wait`, `Agent.Close` waits on `s2`, which is let go at the
    same moment, so `Close` returns and no second warning is written. A test-side defect.
  * **Not caught: PLBR100** (wired leg), its want text absent. The leg's added check reads `Node.Abandoned` through
    `Tree.Lookup`. That copy carries only ID, Parent, Depth, State and Stopping (`subagent/tree.go:282` to `290`), so
    the check can never see a mark. It is vacuous.
  * **Not caught: PLL22b**, "nothing failed". The recorded catch is "the released run is abandoned and writes no
    end". An abandoned run's mark seals only its own session (`minionRun.abandon`). It still writes its
    `interrupted` end into the root's open file. The same Lookup gap hides the planted marks too.
* **Stop 1: L21's CLI legs need a code path no row names.** `internal/cli/exit_0089_test.go` cannot make the CLI's
  agent start a minion. A root offers the minion tool only when `Agent.offerMinions` is set
  (`acpserver/minionbg.go:207`, `acpserver/minion.go:408`). That field is unexported and set only by `acpserver`'s
  own tests (through `Options.onNew`, also unexported). Production keeps the tool out until P12 (0076-MADR R341). No
  exported option or cross-package seam exists. So `TestCLIExit_0089/deaf_minion_closes_clean` and
  `…/print_mode_close` cannot run a deaf minion. PLL21, PLBR79 (on L21's leg) and PLL22's "the CLI test of L21
  fails too" wait on it. `acpclient` does not import `acpserver` (`go list -deps ./acpclient`), so an in-package
  `acpserver` test can drive `Serve` through `acpclient.Start`. Options, recommended first:
  1. **Restate L21's legs into `acpserver` (recommended).** A new `acpserver` test file drives `Serve` through
     `acpclient.Start` (`agentproc.InProcess`, Grace `closeTimeout / 2`), with `offerMinions` set by `onNew` and a
     deaf minion. `deaf_minion_closes_clean`: `Conn.Close` returns nil within `closeTimeout`.
     `print_mode_close`: the client copies print mode's close: `session/close` bounded by 2 s, then `Conn.Close`.
     PLL21 and PLBR79 aim there. Cost: L21's and BR79's test cells restated, a file added to P5c's Files, and
     `internal/cli/exit_0089_test.go` dropped. No production change.
  2. **Add a cross-package test seam.** An exported test option on `acpserver.Options` (or an `internal/` hook
     package) lets `internal/cli`'s test offer minions, and the legs stay as written. Cost: a production name the
     names table must list (BR110), a record pass for the seam, and a production field that exists only for tests.
  3. **Defer L21's CLI legs to P12**, when production offers the minion tool. Cost: L21, PLL21 and PLBR79 leave P5c,
     and MR2's "CLI `Conn.Close` returns nil" stays untested until P12.
* **Stop 2: two plants cannot be caught as recorded without a change no row names.**
  1. *PLBR100, wired leg.* "no run of the root is marked `Abandoned`" has no race-free reader: `Tree.Lookup` drops
     `Abandoned`, and the field is written under `Tree.mu`.
  2. *PLL22b.* Its recorded catch, "the released run is abandoned and writes no end", is false at this tree, as
     described above.

  Options, recommended first:
  1. **Restate both checks onto what a close's mark does (recommended).** BR100's added check reads the tree's
     `abandon` channel open at the `session/close`'s return; `Tree.abandonRest` closes it whenever it marks a node.
     PLL22b's catch moves to the same check, plus `Agent.abandoned` empty at that return. Cost: dated notes on
     BR100's and L22's plant cells; no production change.
  2. **Have `Tree.Lookup` copy `Abandoned`.** The check stays as written; PLL22b's catch text still needs
     restating. Cost: a `subagent` change BR33 does not name, with BR33 amended.
  3. **Retire BR100's wired check and PLL22b.** BR100 keeps its core leg; L22 keeps PLL22. Cost: the wired proof
     that the close's wait marks nothing at the input's end is lost.
* **PLBR88's wired leg, a test fix inside the row, held with the stops.** The fix: hold `s2` with `holdDeaf` and
  release it in cleanup, not with `deafBound`, so the planted second wait is caught on "[BR88,L21] Agent.Close never
  returned after the session/close abandoned s2" at `defectBound`. It was not made: the pass ended on stops 1 and 2.
* **Gates** (this macOS machine). `go test ./acpserver ./subagent ./internal/cli/... -count=1` through `run-heavy`
  (`suite-3b.log`): exit 0 (`acpserver` 69.0 s, `subagent` 0.3 s, 6 more packages ok). Vet and gofmt as in step 0.
  `make check-records` on a scratch clone of `2a15b90` with this MADR and PLAN: exit 0 ("rows=164 fail=0 skipped=16").
  In the working tree it exits 2 on 15 rows, none of them 0089's. They come from `docs/README.md`'s uncommitted edits
  and the untracked 0090 pair, which are not this pass's. `make markdownlint`: exit 0.
* **Rows red to green: 4 of 3b's 32 whole.** T11, BR87, BR89 and BR102, each red on its plant and green in the
  suite. Partial: L22 (PLL22 caught on both legs; PLL22b waits on stop 2), BR100 (core plant caught; the wired check
  waits on stop 2) and BR88 (core leg green before this pass; the wired catch waits on PLBR88's fix).
* **Not done** (the pass ended on its stops): L21 (stop 1), L26 (seven legs, PLL26a to PLL26e), B2, B5, B12, B13,
  B16, B17, B18, B19, B20, B21, B23, B25, B26 (re-run), B27, B28, B29, B30, T9 (re-run), T10, BR79 (its L21 half and
  PLBR79), BR80 (with B16 and B30), BR88's wired catch, BR91, and MR15's legs beyond T14. Also PLL22b and PLBR100's
  wired catch.
* **Follow-up, outside the rows.** `Agent.warnMinionTurns` logs `waited` as `closeWait` (`acpserver/agent.go:823`)
  even when `Agent.Close` waited `exitWait`. A leg logged "waited=1h0m0s" after a 1.5 s exit wait.
* **Passes.** This is still P5c's pass 3b. It ended on stops for the owner. Pass 3c assumes 3b's rows, so it does
  not start until the stops are ruled.

### P5c, record pass 3 (2026-12-24)

A record pass after pass 3b's resume stopped on two items (the entry "P5c, pass 3b, resume" above). Records only: this PLAN
and the MADR. No Go code is read for change, written, reverted or staged; passes 1, 2, 3a and the part of 3b in the tree stay
as they are. HEAD `2a15b90`. Nothing is staged or committed.

* **Deviation (2026-12-24): the owner's three rulings**, each quoted, each also a dated amendment in the MADR.
  * **"Restate as an acpserver test (Recommended)"** (stop 1, L21). L21's two legs, and BR79's test cells, are
    `TestClientExit_0089/deaf_minion_closes_clean` and `…/print_mode_close` in the new file
    `acpserver/clientexit_0089_test.go`, in package `acpserver`. They drive `Serve` through `acpclient.Start`
    (`agentproc.InProcess`, `Grace` `closeTimeout / 2`), with `Agent.offerMinions` set through `Options.onNew` and a deaf
    minion. `internal/cli/exit_0089_test.go` and `TestCLIExit_0089` are dropped: P5c's Files, in both places that list
    it, are amended (struck through, the new file named), and so are the test-map row for L21 and the MADR's L21 and BR79
    rows. No production change. PLL21 and PLBR79 aim at the new legs; the Windows-only half of BR79 runs there.
  * **"Restate onto the abandon channel (Recommended)"** (stop 2, PLBR100's wired check and PLL22b). Both check that the
    root's `abandon` channel is open and `Agent.abandoned` is empty when the `session/close` returns at the input's end.
    The MADR's BR100 and L22 rows carry dated notes with each plant's mutation and expected failure:
    * PLBR100 (wired): mutation unchanged, `Tree.Await` calls `abandonRest` on the nodes it returns; the core leg fails
      on "[BR100] Await marked a node Abandoned, want none"; the wired leg on "[L22,BR100] the root's abandon channel is
      closed at the session/close's return, want open".
    * PLL22b: the close's own wait, when it ends at the input's end, runs `Tree.Wait` over its snapshot with an ended
      deadline and gives the nodes returned to `Agent.abandon` (pass 2's step (4)); the legs fail on "[L22] the root's
      abandon channel is closed at the session/close's return, want open" and "[L22] Agent.abandoned holds [s2 s3] at
      the session/close's return, want none". The earlier catch ("the released run is abandoned and writes no end") is
      retired as false.
    * No production change. *Reading, recorded for 3b1's first step:* the `abandon` channel that `Tree.abandonRest`
      closes is `Tree.abandon`, unexported in `subagent` with no accessor, while `liveSession.abandon`
      (`acpserver/minion.go:27`) is the one `Agent.abandon` closes (`acpserver/agent.go:846`), and `acpserver` can read
      it. If the BR100 wired check, read on `liveSession.abandon` and `Agent.abandoned`, does not fire on PLBR100's
      mutation, the wired catch is the leg's later check ("s3 … is not in Agent.abandoned") and 3b1 records which fired;
      a catch that needs a production accessor is a 3b1 stop.
  * **"Split 3b into 3b1/3b2"** (the rest of 3b). The owner authorised passes **3b1** and **3b2** in place of the rest of
    pass 3b, with 3c after them. Not a fourth build pass of P5c: they replace 3b's remainder, as 3b's re-run and resume
    did. **A further pass is a stop**, as is any pass that ends without its exit criterion.
* **Test-side fix recorded for 3b1: PLBR88's wired leg.** `deafBound` and `defectBound` were both 20 s, so the planted
  second wait ended as the deaf `s2` was let go and nothing failed. `deafBound` is made to differ from `defectBound`
  (longer by more than the fake clock's step), or `s2` is held with `holdDeaf` and released in cleanup, so the plant's
  second wait outlasts `defectBound` and fails on "[BR88,L21] Agent.close never returned after the session/close abandoned
  s2". The MADR's BR88 row carries a dated note.
* **Rows still to build: 28 of 3b's 32** (T11, BR87, BR89 and BR102 are whole). Split, as the owner listed:

  **Pass 3b1, exit and close: the L-rows and BR-rows** (9 rows). `L21` (as restated, `TestClientExit_0089`), `L22`
  (BR100's and its own restated checks, PLL22b), `L26` (seven legs, PLL26a to PLL26e), `BR79` (L21's half and PLBR79),
  `BR80` (BR71's order, through B16's join and B30's writes, which B16 and B30 build in 3b2: BR80's own legs are 3b1's),
  `BR88` (the wired `after_close_abandoned` catch, with the `deafBound` fix above), `BR91` (two legs, PLBR91), `BR100`
  (the wired check as restated, PLBR100), and `MR15`'s legs beyond T14's (L26's `drain_off_reader`, PLL26e; and the
  `onStop` assertion on B16's leg, PLB16b, built as its own check, the rest of B16's leg being 3b2's). *Exit criterion*:
  the 9 rows' legs built, each seen to fail on its plant (PLL21, PLL22, PLL22b, PLL26a to PLL26e, PLBR79, PLBR88,
  PLBR91, PLBR100, PLB16b) with the failure each record states, `gofmt -l`, `go vet` and `go test ./acpserver/
  ./subagent/ -count=1` green on this machine, nothing staged or committed. *Stop rule*: a leg that cannot be met as the
  row states it, a row that needs a code path no row names, or a plant not caught on its recorded failure (the BR100
  reading above) is reported with its evidence and the pass ends; no workaround, no third attempt on one leg; a
  Windows-only difference in L21's or L22's legs (BR79) is reported, not worked around.

  **Pass 3b2, exit and close: the B-rows and T-rows** (19 rows). `B2`, `B5`, `B12`, `B13`, `B16`, `B17`, `B18`, `B19`,
  `B20`, `B21`, `B23`, `B25`, `B26` (re-run), `B27`, `B28`, `B29`, `B30`, `T9` (re-run) and `T10`. *Exit criterion*: the
  19 rows' legs built, each seen to fail on its plant where it has one (PLB2 to PLB30 and PLT10 that these legs catch),
  the same three local gates green, nothing staged or committed. *Stop rule*: as 3b1's, without its Windows clause.
  3b2 starts after 3b1 ends green; the two do not run at once. *(2026-12-24, P5c record pass 4: 3b2 also takes `BR79` and the new `BR111` (21 rows in all), the two legs `two_closers/after_wait` and `abandoned_while_opening`, and the production change; see "P5c, record pass 4" below.)*

  *Cross-check* (a scratch script, `crosscheck.py`, not committed, reading this PLAN): the split section's 3b rows (32,
  the backticked row names of "Pass 3b, exit and close") minus the four whole rows in the resume entry's "Rows red to green"
  (T11, BR87, BR89, BR102) leaves **28**; the resume entry's "Not done" and "Partial" lists name the same 28 (the one
  extra token, T14, is "MR15's legs beyond T14", a 3a row named only as a reference). 3b1 has **9**, 3b2 **19**: 9 + 19 =
  28; none missing from both, none in both, none outside the 28. Exit 0.
* **Out of row: `Agent.warnMinionTurns` and `waited`.** It logs `waited` as `closeWait` (`acpserver/agent.go:823`) even
  when `Agent.Close` waited `exitWait` (a leg logged "waited=1h0m0s" after a 1.5 s exit wait). Decision: **a follow-up,
  not a 3b1 fix.** No row of 3b1 asserts that log field (L21 and L22 read `Conn.Close`'s result and the abandonment
  warning, not `waited`), so a fix would be production code no row names; it joins the follow-ups for the owner to take
  into a row. It becomes a 3b1 fix only if the owner names a row for it.
* **Passes.** P5c's passes: pass 1, pass 2, 3a, 3b (stopped, with its re-run and resume), then **3b1, 3b2 and 3c**,
  each its own entry and a fresh subagent with a self-contained brief. Pass 3c assumes 3b1's and 3b2's rows. A further
  pass is a stop.
* **Gates on the records** (this macOS machine; a scratch clone of `2a15b90` with only this MADR and PLAN; go-shared's
  `check_claims.py`): recorded in the handoff of this pass, not here, since a gate result written into the record it
  gates changes the file it ran on.

### P5c, pass 3b1 (2026-12-24)

The first of the two passes the owner authorised in place of the rest of pass 3b, quoted: **"Split 3b into 3b1/3b2"**.
Pass 3b1 is "exit and close: the L-rows and BR-rows" ("P5c, record pass 3" above): L21, L22, L26, BR79, BR80, BR88,
BR91, BR100 and MR15's legs beyond T14's. HEAD `9d633fe`; passes 1's, 2's and 3a's code and 3b's partial work
uncommitted in the tree and built on, never reverted. Nothing is staged or committed. Scripts and logs are in
`<scratch>/gobble-0089-p5c-p3b1/`. Its stop rule, quoted from "P5c, record pass 3": "a leg that cannot be met as the row
states it, a row that needs a code path no row names, or a plant not caught on its recorded failure (the BR100 reading
above) is reported with its evidence and the pass ends; no workaround, no third attempt on one leg; a Windows-only
difference in L21's or L22's legs (BR79) is reported, not worked around." The pass **stopped** on that rule: PLBR79 is
not caught on its recorded failure (below). Every other 3b1 leg is built.

* **First step, the recorded reading.** `Tree.abandon` is unexported in `subagent` with no accessor; the restated checks
  read `liveSession.abandon` (`acpserver/minion.go:27`, closed by `Agent.abandonRest`, `acpserver/agent.go:846`) and
  `Agent.abandoned`. Under PLBR100's mutation (`Tree.Await` calls `Tree.abandonRest`) `liveSession.abandon` stays open
  and `Agent.abandoned` stays empty at the `session/close`'s return, so the restated check does not fire; the leg's later
  check does: "[L22,BR100] s3, deaf past exitWait, is not in Agent.abandoned" (`Agent.Close`'s `Tree.Wait` skips the
  nodes `Await` marked, BR88). The record names this outcome as the wired catch; no production accessor is needed, so
  it is not a stop.
* **Built, tests** (all in P5c's Files; no production file changed in this pass).
  * `acpserver/clientexit_0089_test.go` (new), `TestClientExit_0089/deaf_minion_closes_clean` and `…/print_mode_close`
    (L21, BR79, as restated): `Serve` through `acpclient.Start` (`agentproc.InProcess`, `Grace` `closeTimeout / 2`),
    `Agent.offerMinions` set through `Options.onNew`, a background minion whose model call ignores its context, on a
    `session/jsonl` store in `t.TempDir()`; `closeWait` and `exitWait` set to their production values (5 s, 1.5 s), so
    their restores are the writes BR79 guards. `print_mode_close` first makes print mode's close, `session/close` bounded
    by 2 s, its error only warned of. Each: `Conn.Close` returns nil within `closeTimeout` (5 s); the deaf call is then
    let go and the run's tail waited for. In a `testing/synctest` bubble.
  * `acpserver/minionclose_0089_test.go`: `close_wait_skipped_at_input_end`'s added check restated as ruled (L22,
    BR100): at the `session/close`'s return the root's `abandon` channel is open and `Agent.abandoned` is empty
    (`abandonedIDs`; the vacuous `abandonedMarks` removed). `TestMinionClose_0089/minion_step_bounded/deaf_terminal_release`
    and `…/minion_write_stuck` (BR91). `TestAgentClose_0089/after_close_abandoned` (BR88): `s2` held with `holdDeaf` and
    let go by the leg, the recorded `deafBound` fix. `TestAgentClose_0089/closing_roots`, L26's seven legs:
    `during_close`, `after_close`, `given_over`, `undrained_stays`, `drained_later`, `reload_then_close` and
    `drain_off_reader` (MR15).
  * `acpserver/miniondepth2_0089_test.go` (new), `TestMinionDepth2_0089/parent_ending_joins_children`: the `onStop`
    check alone (MR15's path 13, PLB16b); the rest of B16's leg is 3b2's.
  * `acpserver/minionlifecycle_0089_test.go`: `cancel_wait_skipped_at_input_end` waits for the run's whole tail (reading
    1).
  * BR80: no new leg; its cell is R409's `late_update_dropped` and PLBR71, re-run here. Read at the tree: `Tree.End` is
    reached only through `minionTask.endNode` (`acpserver/miniontask.go:109`), which untracks first, on both run paths and
    B30's panic path (`acpserver/minion.go:271`, `acpserver/minionbg.go:312`).
* **Readings, recorded, not stops.**
  1. *BR79's tail runs past the node's End.* `runBackground`'s deferred `c.releaseTerminals` (`acpserver/minionbg.go:310`)
     runs after `Tree.End` and reads `closeWait` (`acpserver/minionconn.go:547`) whether or not terminals are left, so
     BR72's "`nodeEnded`, and the terminal release when terminals are left" does not cover the whole tail. Under `-race`
     the restore of `closeWait` raced that read on L21's legs and on L22's `close_wait_skipped_at_input_end`
     (`l21-race.log`, `race1.log`). 3b1's legs that set a deadline and let a run go now run in a bubble and end with
     `synctest.Wait()`, which returns once the run's goroutine is gone; BR88's wired leg was moved into a bubble for it.
     3b1's legs then ran `-race -count=5` clean (`race2.log`). The same race in legs outside 3b1's rows is a follow-up
     (below).
  2. *BR91's `deaf_terminal_release` uses two minions, one terminal each.* A minion's own terminals are released in turn
     under one bound (`minionConn.release`), so with one minion the step as at `36dbb7f` (PLBR91) takes no longer. The
     client wrapper numbers its terminals: `acptest.Client` gives every terminal the id `term-1`. The leg runs in a bubble
     and reads the close's answer at `closeWait` exactly.
  3. *BR91's `minion_write_stuck` runs in real time.* A log close blocked on its log's mutex is not durably blocked, so
     under PLBR91 a bubble would hang rather than fail at `defectBound`. The minion's file is made at its first write, so
     the write hook matches its name (`<time>_m1.jsonl`), not `Store.PathOf`.
  4. *PLB16b's leg reaches `Ending` with a live child through a panic.* A turn that ends, by error or not, is held while
     its runs go (T1, R98), and a stop of the parent would cancel its child's context with its own; the parent's model
     call panics once let go, recovered by its run (B14, B30). The child's id is drawn at its start, so its model is set
     at hook `afterOpen`. "Its context has not ended" is read on the child run's context and its held call's ended mark.
  5. *L26's `drain_off_reader`: "the reader reads on to the input's end"* is read as the SDK ending the connection (past
     its five seconds for running handlers, on the fake clock) and Serve's watcher waking, while `onDrain` holds; the
     hook `watcherWoke` holds the watcher, so Serve's own `Agent.Close` waits for the leg's checks.
  6. L26's `given_over` and `drained_later` have no record plant; each was seen to fail on a mutation of its own
     (`X-given_over`, `X-drained_later`, below).
  7. PLL22's "the CLI test of L21 fails too" is caught on `TestClientExit_0089/print_mode_close` (`PLL22-cli`).
* **Plants: 20 run, 18 caught** on this macOS machine (go-shared's `plant.py` at `6597b8c`, through `run-heavy`;
  `plants-p3b1.json`, `plants-p3b1.log`, made by `mk_plants.py`). Caught: PLL21 ("agentproc: agent terminated, want nil");
  PLL22 and PLL22-cancel_wait; PLL22b ("[L22,BR100] the root's abandon channel is closed at the session/close's return,
  want open"); PLL22-cli; PLL26a to PLL26e (`during_close`: "it missed the closing root"; `after_close`: "want its entry
  taken out by step (8)"; `undrained_stays`: "Agent.Close closed the root's MCP servers 0 time(s), want once";
  `reload_then_close`: "holds no entry for the reloaded root"; `drain_off_reader`: "the connection never reached its
  input's end while onDrain held"); PLBR88 ("[BR88,L21] Agent.Close never returned after the session/close abandoned
  s2"); PLBR91 ("the close answered after its deadline: 100ms after its call, its deadline closeWait 50ms"); PLB16b
  ("onStop recorded no CauseParentEnded for the child s4"); PLBR71 (BR80's re-run); PLBR100's core leg; PLBR100's wired
  leg on its later check (the first step's reading); X-given_over; X-drained_later. Not caught: PLBR100's wired leg on
  the restated check (the reading above, not a stop), and **PLBR79** (the stop).
* **Stop: PLBR79 is not caught on its recorded failure.** On a scratch clone, `deaf_minion_closes_clean` with its tail
  wait removed and a 50 ms delay after the run's `Done` and before its own close (`acpserver/minionbg.go`, after
  `endBackground`): `go test -race -count=5` exits 1, but with no race report. `synctest.Test` refuses the leg first:
  "panic: deadlock: main bubble goroutine has exited but blocked goroutines remain" (`plbr79-run.log`). The recorded
  failure, "race detected during execution of test", assumes a leg outside a bubble; a leg outside a bubble cannot wait
  for the tail past the node's End (reading 1). Options, recommended first:
  1. **Restate PLBR79's expected failure to the bubble's own (recommended).** The mutation is unchanged; the catch is
     "deadlock: main bubble goroutine has exited but blocked goroutines remain", which fails every leg that returns
     before its run's tail, on every run, not one in N. Cost: a dated note on BR79's plant cell; no code.
  2. **Make the tail observable and run L21 outside a bubble.** `minionConn.releaseTerminals` reads `closeWait` only
     when terminals are left, so `nodeEnded` is the whole tail again; L21's legs run in real time (about 2 s each).
     Cost: a production change no row names, a record pass (BR72 and BR79 amended), and the legs rebuilt.
  3. **Retire PLBR79.** BR79's legs stay and 3c's race repeats test them. Cost: BR79 loses its plant.
  Doing nothing: BR79's plant stays uncaught on its recorded failure, and 3b1 cannot exit.
* **Follow-up, outside the rows.** The race of reading 1 is also in legs outside 3b1's rows: under `-race -count=5`
  (`race1.log`) `TestMinionClose_0089/two_closers/after_wait` (L5, BR87) and `…/abandoned_while_opening` raced
  `setCloseWait`'s restore against `minionConn.releaseTerminals`' read of `closeWait` after the node's End. They are
  BR72's legs or built to its rule; 3c's race repeats will meet them. Not fixed here: no 3b1 row names them.
* **Gates** (this macOS machine). `gofmt -l acpserver subagent internal`: empty. `go vet ./acpserver/... ./subagent/...
  ./internal/cli/...`: exit 0. `go test ./acpserver ./subagent ./internal/cli/... -count=1` through `run-heavy`
  (`suite-3b1.log`): exit 0 (`acpserver` 69.6 s, `subagent` 0.3 s, `internal/cli` 79.3 s, five more packages ok).
  3b1's legs under `go test -race -count=5` through `run-heavy` (`race2.log`): exit 0.
* **Rows red to green: 8 of 3b1's 9.** L21, L22, L26, BR80, BR88, BR91, BR100 and MR15 (L26's `drain_off_reader` and
  PLB16b's check), each red on its plant and green in the suite. BR79 partial: its legs are built and race-clean; PLBR79
  waits on the stop.
* **Not done.** PLBR79's catch (the stop); 3b2's rows (B2 to B30 but B15, T9, T10) and the rest of B16's leg; 3c.
* **Passes.** This is P5c's pass 3b1. 3b2 starts after 3b1 ends green, so it waits on the stop's ruling.

### P5c, record pass 4 (2026-12-24)

A record pass after pass 3b1 stopped on PLBR79 (the entry "P5c, pass 3b1" above). Records only: this PLAN and the MADR.
No Go code is read for change, written, reverted or staged; P5c's uncommitted work in the tree stays as it is. HEAD
`9d633fe`. Nothing is staged or committed.

* **Deviation (2026-12-24): the owner's two rulings**, each quoted, each also a dated amendment in the MADR.
  * **"Production change + real time"** (not the recommended option; the recommended one restated PLBR79 to the bubble's deadlock). Two parts.
    * *Production change.* `minionConn.releaseTerminals` (`acpserver/minionconn.go:546`) reads `closeWait` only when
      terminals of the run remain. A run's tail reads it today after its node ends (`acpserver/minionbg.go:310`,
      `acpserver/minionconn.go:547`), terminals or none. New decided row **BR111**: condition, the read at every
      run's tail; outcome, the read only with terminals left, so the node's End is the whole tail of a run with none and
      BR72's `nodeEnded` wait is complete; test, `TestMinionClose_0089/release_reads_deadline_only_with_terminals`, leg
      `no_terminals_no_read` (`releaseTerminals` on a goroutine while the test writes `closeWait` through `setCloseWait`,
      joined on a `sync.WaitGroup`, no race under `-race`); plant **PLBR111**, the read of `closeWait` made unconditional
      again (`time.Now().Add(closeWait)` built before the terminals are looked for, as at `9d633fe`), caught on "race
      detected during execution of test" under `go test -race -count=5`, control passing `-count=50`. BR72, BR79 and
      L21 carry dated notes. No name is new: `releaseTerminals` and `releaseTerminalsBy` exist at HEAD, so the names
      table and `BR110`'s build row do not change. `acpserver/minionconn.go` is already in P5c's Files.
    * *Real time.* L21's two legs, `TestClientExit_0089/deaf_minion_closes_clean` and `…/print_mode_close`, run outside
      `testing/synctest`, so PLBR79's recorded catch ("race detected during execution of test", the mutation unchanged)
      holds. **How the legs are bounded with no wall-clock deadline** (L21's dated note): `Conn.Close` runs on its own
      goroutine and the leg waits for its result on a channel; the checks are on outcomes (nil, and none of
      `agentproc.ErrTerminated`, `ErrKilled`, `ErrAbandoned`), never on elapsed time; the deaf call is released by
      closing a channel; the run's tail is awaited on the `nodeEnded` channel for its id, no sleep, no polling; the
      timers that run are production's (`exitWait` 1.5 s against the grace 2.5 s, about 2 s a leg). A hang is guarded
      only by the go test `-timeout` set generously (10 minutes or more for the package), not by a per-leg deadline.
      PLL21 is caught on the outcome (an error wrapping `ErrKilled` or `ErrAbandoned`), which needs no clock.
  * **"Fix the two tests in 3b2 (Recommended)"**. `TestMinionClose_0089/two_closers/after_wait` (L5, BR87) and `…/abandoned_while_opening` (BR77)
    raced `setCloseWait`'s restore against the tail read under `-race -count=5` (3b1's `race1.log`). They get the same
    `synctest.Wait()` fix as 3b1's legs (BR72's wait-for-the-tail rule), and a `-race -count=5` repeat on them, in pass
    3b2. BR72's row carries a dated note.
* **Assignment: pass 3b2, not 3c.** 3b2 builds the B-rows and T-rows, the legs that already race the same tails, and starts
  after 3b1; the production change must precede the rebuilt L21 legs and PLBR79's run, and 3c is the closing gates, which
  assume every row built. 3b2 therefore takes: the production change (BR111) and its test; L21's two legs rebuilt in real
  time with PLL21 and PLBR79 re-run on them; the two tests of ruling 2; and its own 19 rows. 3b1 ends with 8 rows, with
  BR79 and PLBR79 moved to 3b2; its exit criterion is amended to "the 8 rows' legs built" (L21's legs stay in the tree as
  built, in their bubble form, until 3b2 rebuilds them). A further pass beyond 3b1, 3b2 and 3c is still a stop.
* **Recount.** P5c: **63 rows** (62, and BR111) and **70 plants** (69, and PLBR111; PLBR79 unchanged, no longer pending a
  restated catch). Of the 63, 15 were whole after pass 2 and 4 more whole in 3b (T11, BR87, BR89, BR102); 3a built 13;
  3b1 built 8 of its 9 (L21 in bubble form, L22, L26, BR80, BR88, BR91, BR100, MR15's legs; its BR79 legs stand but
  PLBR79 is open). Remaining: 3b2 **21** (its 19, BR79, BR111; L21's real-time rebuild is inside BR79's cell and L21's),
  3c **2** (BR110, BR99). Check (a scratch script, not committed, `crosscheck4.py`, reading the P5c Rows line and the pass
  entries): rows 62 + 1 = 63; 63 - 15 whole = 48 to build; 48 = 3a 13 + 3b 33 (32 + BR111) + 3c 2; 3b = 4 whole + 8 (3b1)
  + 21 (3b2) = 33; none missing, none in two. No row is open: the MADR stays `accepted`.
* **Not done, by design.** No Go code; no plant is run; BR111's test and plant are built in 3b2.
* **Gates** are recorded in this pass's handoff, not here: a gate result written into the record it gates changes the file
  it ran on.

### P5c, pass 3b2 (2026-12-24)

The second of the two passes the owner authorised in place of the rest of pass 3b, quoted: **"Split 3b into 3b1/3b2"**,
with record pass 4's assignment: BR111's production change and its test (**"Production change + real time"**), L21's
two legs rebuilt in real time with PLL21 and PLBR79 re-run on them, the two legs of **"Fix the two tests in 3b2
(Recommended)"**, and 3b2's 19 rows. HEAD `1331f71`; passes 1's, 2's, 3a's, 3b's and 3b1's work uncommitted in the
tree and built on, never reverted. Nothing is staged or committed. Scripts and logs are in
`<scratch>/gobble-0089-p5c-p3b2/`. Its stop rule, quoted from "P5c, record pass 3": "as 3b1's, without its Windows
clause", 3b1's being "a leg that cannot be met as the row states it, a row that needs a code path no row names, or a
plant not caught on its recorded failure (the BR100 reading above) is reported with its evidence and the pass ends; no
workaround, no third attempt on one leg". The pass **stopped** on that rule, twice (below), at a clean point: every leg
in the tree green, the three local gates green.

* **Rows, confirmed against the record** (the split section's "Pass 3b2" list and record pass 4's assignment): `B2`,
  `B5`, `B12`, `B13`, `B16`, `B17`, `B18`, `B19`, `B20`, `B21`, `B23`, `B25`, `B26` (re-run), `B27`, `B28`, `B29`,
  `B30`, `T9` (re-run) and `T10`, with `BR79` and `BR111`: 21. The Rows line groups `B21, T12, L12`, so B21's build
  takes T12's two legs.
* **BR111, the production change** (`acpserver/minionconn.go`, in P5c's Files; no name added). `releaseTerminals`
  calls `releaseTerminalsBy` with a zero bound; `releaseTerminalsBy` takes the run's terminals under the conn's lock,
  sets the sweep mark either way, returns when none is left, and only then builds a zero bound as
  `time.Now().Add(closeWait)`. A root close's explicit bound (BR91) is unchanged. Test
  `TestMinionClose_0089/release_reads_deadline_only_with_terminals/no_terminals_no_read` (`releaseNoTerminalsNoRead`):
  a conn holding one terminal of another minion, `releaseTerminals` of `m1` on a goroutine while the test writes
  `closeWait` through `setCloseWait`, joined on a `sync.WaitGroup`; it also checks `m1`'s sweep mark set and the other
  minion's terminal kept.
* **L21's two legs in real time** (`acpserver/clientexit_0089_test.go`, as L21's 2026-12-24 note says): no bubble;
  `Conn.Close` on its own goroutine, its result read on a channel; the checks are on outcomes only (nil, and a message
  naming whichever of `agentproc.ErrTerminated`, `ErrKilled` and `ErrAbandoned` it wraps); the elapsed-time checks of
  the bubble form are gone; the deaf call let go by its release; the tail awaited on the `afterNodeEnd` hook's channel
  for the run's id, set through `Options.onNew`, with no sleep and no polling. About 1.5 s a leg.
* **The two legs of ruling 2** (`acpserver/minionclose_0089_test.go`): `two_closers/after_wait` and
  `abandoned_while_opening` each run in a `testing/synctest` bubble and end with `synctest.Wait()`; their checks are
  unchanged.
* **The rows' legs, built** (all in P5c's Files; no production file changed beyond BR111):
  * `acpserver/minionqueued_0089_test.go` (new), `TestMinionQueued_0089/cancelled_never_opens` (B2): a level of one
    slot, `s2` held, a second background run `Queued`; the user's cancel of its id; it ends `cancelled`, `CauseUser` at
    `onStop`, one end, one roll-up of nothing, no session, no file, no opened mark, no model call.
  * `acpserver/miniontask_0089_test.go`, `TestMinionRun_0089`: `cancel_while_opening` (B5), `cancel_cancelled` with
    legs `in_turn` and `after_turn_returned` (B12), `close_interrupted` with legs `session_close` and `agent_close`
    (B13), `sealed_parent_refused` (B17), `end_append_fails` with legs `roll_up` and `end` (B18),
    `report_append_fails` (B19, in real time, as R423's leg), `turn_cancel_then_close_interrupted` (B21, T12's first
    leg), `stalled_stream_cancelled` (B23), `cancel_before_open` (B28), `cancel_after_file` (B29) and
    `panic_per_step/after_end` (B30's `Ending` half: a foreground run whose hook `afterEndWritten` panics once after
    its end landed; the recover writes nothing again). `TestMinionPool_0089/slot_held_until_end` (B20): the slot read
    held at the hook `beforeMinionEnd` and at `afterEndWritten`, free once the node has ended.
  * `acpserver/miniondepth2_0089_test.go`, `parent_ending_joins_children` (the rest of B16): the store's append order
    across files puts the child's end before `s2`'s roll-up, and the child's done is closed when `s2` has ended.
  * Every new leg but B19's runs in a bubble and ends with `synctest.Wait()`.
* **Readings, recorded, not stops.**
  1. *B5's hook `beforeOpen` is not in the tree*: P5b replaced it by `Agent.afterOpen` (W1's 2026-12-23 re-aim). The
     leg holds the open inside the store's `Create` of `s2` (the run's node `Opening`), as DF3's
     `queued_at_close_interrupted/opening` holds it. No production hook is added.
  2. *B28's admitted run is found by `Agent.Cancel` only when its root already has a `minionConn`*: `Agent.sessionFor`
     (`acpserver/agent.go:2282`) reads the trees of roots with one, and a root's first minion makes it in `admit`,
     after `Tree.Admit`'s hook `AfterAdmit`. The leg opens a direct minion first (`b.open`), as L11's
     `at_after_admit` does. A user's cancel of a root's first minion in that window does nothing: a follow-up for L25's
     row (P4's), outside 3b2's rows.
  3. *B30's per-step legs*: under BR29 a panic inside the end's writes is the guard's, not the top-level recover's, so
     the recover's "only what is missing" is met only by a panic past the writes; `after_end` is that leg. B30's live
     child leg is P6's (its phase column).
* **Plants** (go-shared's `plant.py` at `6597b8c`, through `run-heavy` on this macOS machine; `plants-exit.json`,
  `plants-exit.log`, `plants-rows.json`, `plants-rows.log`, made by `mk_plants.py`).
  * BR111 and the exit (4 run, 3 caught): PLBR111, the bound built as `time.Now().Add(closeWait)` at the call again, as
    at `9d633fe`, caught under `-race -count=5` on "race detected during execution of test" on
    `no_terminals_no_read`, and the same on L21's `deaf_minion_closes_clean` (PLBR111-L21); PLL21 (`Agent.Close`
    waits `closeWait`) caught on "[L21,MR2] Conn.Close wraps agentproc: agent killed", `ErrKilled`, as recorded;
    PLBR79 not caught on its recorded failure (stop 2).
  * The rows (16 run, 15 caught; each mutation the record's plant, on the leg named): PLB2 (the queued run opened on
    its cancelled slot wait: "the store holds a file of s4"); PLB5 (the open's session not given to the own close:
    "s2's half-made file was closed 0 time(s)"); PLB12 (`settle` ignores the cause: `after_turn_returned` "ended
    "completed", want cancelled"); PLB13 (a close's mark and cause read as `cancelled`); PLB16 (the join after the
    writes: "the appends ran ["roll-up s2" "end s2" "roll-up s4" "end s4"]"); PLB17 (the seal check skipped: "1
    end(s), 1 report(s), 1 roll-up(s) of s2"); PLB18 (done closed only with the end written); PLB19 (the report's
    text dropped from the inbox when its append fails: "the turn's next request holds the reports []"); PLB20
    (`Tree.Move` gives the place back at `Ending`: "s2's slot was free (1) at its Ending's entry"); PLB21 (first cause
    wins), caught on the core leg `TestNext_0089/cause_precedence` ("turn then close: cause turn, want close"); PLB23
    (the model call's context detached in `agent/agent.go`'s stream loop: "s2's done is open once the bubble is
    still"); PLB28 (both pre-open stop checks removed: "s3 has 1 opened mark(s) and made 1 model call(s)"); PLB29 (no
    roll-up for a stopped run: "0 roll-up(s) of s2"); PLB30 (the recover's writes ignore the written set: "2
    roll-up(s), 2 end(s)").
  * Not caught: PLB21 on the wired leg `turn_cancel_then_close_interrupted` ("nothing failed"): BR86's closed mark makes
    the run `interrupted` whatever its ranked cause (stop 1's mechanism). The wired leg was seen to fail on a mutation
    of its own, X-B21 (PLB13's: a close read as `cancelled`), "want one, interrupted".
* **Stop 1: T12's second leg cannot be met as T12 states it.** `turn_cancel_ending_then_close_cancelled` (built, then
  taken out of the tree; kept as `t12-leg.go.txt`): the root's `session/cancel` stops `s2` with `CauseTurn`; `s2` is
  held at the hook `beforeMinionEnd`, in `Ending`, its signal frozen with `CauseTurn`; the root's `session/close`; let
  go, `s2` ends `interrupted`, not `cancelled` (`legs1.log`: "[B21,T12] the root's file holds 1 end(s) of s2, the last
  "interrupted"; want one, cancelled"). The close's step (1) calls `minionConn.markClosed`
  (`acpserver/minionconn.go:214`, BR86), which marks every bound run closed, a run in `Ending` included, and
  `minionRun.stopStatus` (`acpserver/minion.go:561`) returns `interrupted` for a closed run before it reads the frozen
  cause; the run's outcome is read after its move into `Ending`. Pre-existing since P5b (BR86). Options, recommended
  first:
  1. **Keep the frozen cause for a run already in `Ending` (recommended).** `stopStatus` reads the closed mark only
     while the run's signal is not frozen (or `markClosed` skips a run whose node is in `Ending`), so T12 holds as
     written and BR86 still covers every run that meets the close before `Ending`. Cost: a production change in
     `acpserver/minion.go` (or `acpserver/minionconn.go`), a record pass (BR86 and T12 notes, a plant), BR86's legs
     re-run.
  2. **Restate T12's second leg to BR86.** A run whose status is not yet read when the close's mark lands ends
     `interrupted`, `Ending` or not; T12's "one that reached `Ending` on the cancel first ends `cancelled`" is amended.
     Cost: dated notes on T12 and B21; the leg expects `interrupted`; no code.
  3. **Retire T12's second leg.** B21's ranking stays held by the core leg and T12's first leg. Cost: the order
     "cancel, `Ending`, close" is decided nowhere a test holds.

  Doing nothing: T12's second leg stays unbuilt and its row's outcome stays false at the tree.
* **Stop 2: PLBR79 is not caught on its recorded failure.** On its scratch clone (`plbr79-run.log`), the real-time
  `deaf_minion_closes_clean` with its tail wait removed and the 50 ms delay before the run's own close: `go test -race
  -count=5` exits 1 with "WARNING: DATA RACE", the read in `Agent.endDiscovery` (`acpserver/discover.go:132`, the run's
  own close) against the write in `setCloseWait`'s cleanup, and "Found 1 data race(s)"; all five iterations print
  "--- PASS", and "race detected during execution of test" is not in the output. The one race is reported after the
  last iteration ended; the earlier iterations report none. Options, recommended first:
  1. **Restate PLBR79's catch to the report the race detector gives (recommended).** The mutation is unchanged; the
     catch is "WARNING: DATA RACE" naming `Agent.endDiscovery`'s read and `setCloseWait`'s write, with the run's exit
     1. Cost: a dated note on BR79's plant cell; no code.
  2. **Make the report land inside a test.** Change the plant's command or the leg so the run's tail reads the deadline
     while a test still runs (another leg after it, or a longer count). Cost: a probe whose result is not known; a
     leg-side change if the command alone does not do it.
  3. **Retire PLBR79.** BR111's PLBR111 holds the no-terminal tail's read from the release side; BR79's tail wait is
     kept and 3c's race repeats run it. Cost: BR79 loses its plant.

  Doing nothing: BR79's plant stays uncaught on its recorded failure, and 3b2 cannot exit.
* **Gates** (this macOS machine). `gofmt -l acpserver subagent internal`: empty. `go vet ./acpserver/... ./subagent/...
  ./internal/cli/...`: exit 0. `go test ./acpserver ./subagent ./internal/cli/... -count=1` through `run-heavy`
  (`suite-3b2.log`): exit 0 (`acpserver` 74.1 s, `subagent` 0.3 s, `internal/cli` 79.9 s, five more packages ok).
  `GOMAXPROCS=2 go test -race -count=50` through `run-heavy`: BR111's leg, L21's two real-time legs, all of
  `two_closers` and `abandoned_while_opening` (`race50-a.log`, exit 0, 270 s); the rows' new legs (`race50-rows.log`,
  exit 0).
* **Rows red to green: 15 of 3b2's 21, whole.** BR111, B2, B5, B12, B13, B16 (with 3b1's PLB16b), B17, B18, B19,
  B20, B21 (its core plant; its wired leg on its own mutation), B23, B28, B29 and B30's `Ending` half. Partial: BR79
  (L21's legs rebuilt in real time, race-clean, PLL21 caught; PLBR79 waits on stop 2). Green in the suite, plants not
  run: B26 and T9 (re-runs). Not built: B25, B27, T10. T12's second leg (B21's group) waits on stop 1. 15 + 1 + 2 + 3
  = 21.
* **Not done** (the pass ended on its stops): T12's second leg (stop 1); PLBR79's catch (stop 2); B25
  (`TestMinionCancelEndsToolTree_0089`, `acpserver/minioncanceltree_0089_test.go`, PLB25), B27
  (`TestMinionMCPStop_0089/shared_server_stopped`, `acpserver/minionmcpstop_0089_test.go`, PLB27) and T10
  (`TestMinionClose_0089/report_after_close_reconciled`, PLT10), not built; the re-run rows' plants, B26's (as L3's) and
  T9's (PLI6a), not run (their legs are green in the suite); 3c.
* **Passes.** This is P5c's pass 3b2. With 3b1 it replaces 3b's remainder; 3c follows and assumes 3b2's rows, so it
  waits on the stops' rulings. A further pass is a stop.

### P5c, pass 3b2, deviation (2026-12-24)

The owner's rulings on pass 3b2's two stops and on the rest of the pass (the entry "P5c, pass 3b2" above), each quoted, each
also a dated amendment in the MADR. Records first: this entry, the MADR's BR112 and its dated notes are written before any Go
code of the finish. HEAD `1331f71`; P5c's uncommitted code through pass 3b2 stays in the tree and is built on, never reverted.
Nothing is staged or committed.

* **"Ending run keeps its cause (Recommended)"** (stop 1, T12's second leg). A run already in `Ending` keeps its frozen
  cause through a later close. New decided row **BR112** (the MADR's "BR, continued. The owner's rulings on P5c pass 3b2's
  stops"). `minionRun.stopStatus`'s order, read once the signal is frozen at `Ending`'s entry: (1) a closed mark that landed
  before the freeze, `interrupted`, whatever cause is frozen (BR86: the closed mark comes first); (2) the frozen cause, a
  close's or the exit's `interrupted`, any other `cancelled` (T12: `Ending` first, then the close, keeps `cancelled`); (3) no
  cause and a closed mark that landed in `Ending`, `interrupted` (T4's close triggers at `beforeMinionEnd`); (4) neither, the
  run's answer. The mark records whether it landed on a frozen signal (`minionRun.closedLate`, set with `closed` under
  `minionRun.mu` by `minionRun.markClosedLocked`, which `minionConn.markClosed` and `minionRun.stopByClose` call), read through
  a new export, `StopSignal.Frozen` (`subagent/state.go`). Tests: T12's second leg `turn_cancel_ending_then_close_cancelled`
  restored as pass 3b2 kept it (`t12-leg.go.txt`); a new leg for the mark-first order,
  `turn_cancel_remove_then_ending_interrupted`; a core leg, `TestNext_0089/frozen_reported`; T4's `at_before_end` close legs
  and the legs of L2, L4, DF3, B13 and BR86 re-run unchanged. Plants PLBR112a (the old precedence, a closed mark first
  always), PLBR112b (the frozen cause before an earlier mark), PLBR112c (no mark on a frozen signal) and PLBR112d
  (`StopSignal.Frozen` always false). *Check against the rows that rely on BR86's mark*: L2, L4, DF3, B13 and BR86 name runs
  that meet the close before their `Ending` (rule (1), unchanged); T4's `at_before_end` legs of `session_close`,
  `connection_dropped` and `agent_close` read the mark on a run in `Ending` that froze no cause (rule (3), unchanged). No
  conflict, so no stop. *Scope beyond the ruling's cost line*: the option named `acpserver/minion.go` (or
  `acpserver/minionconn.go`); the order needs to know, at the mark, whether the signal is frozen, and `subagent` exports no
  way to read it, so `subagent/state.go` (`StopSignal.Frozen`) and `subagent/state_0089_test.go` (its core leg) join P5c's
  Files. Reading the node's state through `Tree` instead would take `Tree.mu` under `minionRun.mu`, a lock order no row
  decides.
* **"Probe a leg change"** (stop 2, PLBR79; not the recommended option, which restated the catch to "WARNING: DATA RACE").
  At most two attempts, the mutation unchanged (the tail wait removed and the 50 ms delay before the run's own close), the
  leg not loosened. Reading before the attempts (pass 3b2's `plbr79-run.log`): under `-count=5` the one race report names
  the run's read of `closeWait` in `Agent.endDiscovery` and the write in `setCloseWait`'s cleanup of the last iteration, and
  it is printed after the last "--- PASS"; the iterations before it report none, though each one's tail reads the deadline
  after its cleanup's write. A leaf test's cleanups run before its race check (`testing.tRunner`), so a race whose second
  access lands inside a test, cleanups included, is reported there. The attempts and their results are recorded in "P5c,
  pass 3b2, finish". If neither gives "race detected during execution of test", the pass stops with three options,
  recommended first, and BR79's plant cell stays as written.
* **"Finish within 3b2 (Recommended)"**. B25 (`TestMinionCancelEndsToolTree_0089`, PLB25), B27
  (`TestMinionMCPStop_0089/shared_server_stopped`, PLB27) and T10 (`TestMinionClose_0089/report_after_close_reconciled`,
  PLT10) are built red to green, and B26's plants (L3's, on `deaf_tool_abandoned`) and T9's (PLI6a, on
  `TestMinionReportPersisted_0076/delivered_next_prompt`) are run, in "P5c, pass 3b2, finish", still pass 3b2. B25's row names
  three hosts; this pass gates on this macOS machine (the owner's 2026-12-20 ruling), and the Linux and Windows runs of B25
  are the coordinator's pre-push run. 3c follows; a further pass is a stop.
* **Recount.** P5c: **64 rows** (63, and BR112) and **74 plants** (70, and PLBR112a to PLBR112d). 3b2: 22 rows (its 21 and
  BR112).

### P5c, pass 3b2, finish (2026-12-24)

Pass 3b2's finish on the owner's three rulings, quoted (the entry "P5c, pass 3b2, deviation" above): **"Ending run keeps
its cause (Recommended)"**, **"Probe a leg change"** and **"Finish within 3b2 (Recommended)"**. Still pass 3b2: 3c follows,
and a further pass is a stop. HEAD `1331f71`; P5c's uncommitted code through pass 3b2 built on, never reverted. Nothing is
staged or committed. Scripts and logs are in `<scratch>/gobble-0089-p5c-p3b2/` (`mk_plants_finish.py` writes the plants
files; `edit_plan_header.py` and `edit_madr_finish.py` made the record edits, each checking its old text occurs once). Every
run below is on this macOS machine through `run-heavy`, go-shared's `plant.py` at `6597b8c` for the plants.

* **Records first.** The deviation entry, BR112 and its dated notes (T12, BR86, BR111, BR79), the names table's two rows and
  P5c's Rows, Plants and Files lines were written before any Go code. Their gates, on a scratch clone of `1331f71` with only
  the two records (`gates-rec/`): g10 `--built P0,P1,P2,P3,P4,P5a,P5b` exit 0; `make check-records` exit 0; `make
  markdownlint` exit 0 (0 issues in 68 files). g10 `--built ..,P5c` on a copy of the working tree then failed only on the
  three names BR112 adds and pass 3b2 had not yet built (`StopSignal.Frozen`, `minionRun.closedLate`,
  `minionRun.markClosedLocked`); it is re-run below.
* **BR112, the production change** (`acpserver/minion.go`, `acpserver/minionconn.go`, `subagent/state.go`).
  `StopSignal.Frozen` reads the freeze under the signal's lock. `minionRun.markClosedLocked` (r.mu held) sets `closed` and, on
  the first mark only, `closedLate` from `r.node.Signal().Frozen()`; `minionConn.markClosed` and `minionRun.stopByClose` call
  it. `stopStatus` decides in BR112's order: a mark before the freeze, `interrupted`; then the frozen cause; then a mark in
  `Ending` with no cause, `interrupted`; else `""`.
* **T12, red to green.** Red at pass 3b2 (`legs1.log`: "[B21,T12] the root's file holds 1 end(s) of s2, the last
  "interrupted"; want one, cancelled"). `TestMinionRun_0089` now runs `turn_cancel_then_close_interrupted`,
  `turn_cancel_ending_then_close_cancelled` (restored from `t12-leg.go.txt`: `runTurnCancelThenClose(ending bool)`) and the new
  `turn_cancel_remove_then_ending_interrupted` (`runTurnCancelRemoveThenEnding`: the close held at `afterRemove`; it also
  checks that no `CauseClose` was recorded for `s2` before the close's step (2), so the mark alone decides). Core leg
  `TestNext_0089/frozen_reported`. Green (`f-t12v.log`), with every leg that relies on BR86's mark, unchanged: BR86's
  `closed_marked_at_remove` and `closed_marked_before_shutdown`, L2's `within_deadline`, L4's `spawn_races_close`, DF3's
  `queued_at_close_interrupted/{queued,opening}`, B13's `close_interrupted/{session_close,agent_close}`, and T4's
  `cancel_by_trigger/*/at_before_end` (41 PASS lines, none failed).
* **BR112's plants** (`plants-t12.json`; `plants-t12.log`, `plants-t12a.log`): 5 run, 5 caught. PLBR112a, the old
  precedence: "[B21,T12] the root's file holds 1 end(s) of s2, the last "interrupted"; want one, cancelled". PLBR112b, rule
  (1) dropped: "[BR112,BR86] the root's file holds 1 end(s) of s2, the last "cancelled", while the close is held after its
  step (1); want one, interrupted". PLBR112c, no mark on a frozen signal: "[T4] the root's file holds 1 end(s) of s2, the last
  "completed"; want one, interrupted". PLBR112d, `Frozen` always false: "[BR112] Frozen is false after Freeze, want true", and
  on T12's second leg the PLBR112a failure. *Reading*: PLBR112a's first run was not caught because the plant's edit left the
  variable `late` unused, so the clone did not compile; the edit was corrected (`_ = late`), the mutation unchanged, and its
  second run caught it.
* **PLBR79, the probe: attempt 1 of 2, a leg change, gives the recorded catch.** `clientExitDeaf`
  (`acpserver/clientexit_0089_test.go`) runs its exit in a subtest, `exit`, which sets `closeWait` and `exitWait`, makes the
  exit's checks unchanged, and waits for the run's tail (`<-run.Done()`, `f.nodeEndOf`) before its cleanups restore the
  deadlines; the leg then waits again for the same tail on `clientFixture.tails` (a `tailSet`: one channel per run id, closed
  by the hook `afterNodeEnd`), so no run of the leg outlives it. With the mutation unchanged (the exit subtest's tail wait
  removed, the 50 ms delay before the run's own close; the edit's old text is now indented one level deeper), the tail's read
  of `closeWait` in `Agent.endDiscovery` lands while the leg waits: `go test -race -count=5` fails
  `TestClientExit_0089/deaf_minion_closes_clean` on "testing.go:1867: race detected during execution of test" in its first
  iteration, `…/exit` passing (`plbr79-attempt1-v.log`, exit 1). `plants-br79.json` (`plants-br79.log`): 4 run, 4 caught:
  PLBR79 and PLBR79-print (the same on `print_mode_close`) on "race detected during execution of test"; PLBR111-L21 the same;
  PLL21 on "[L21,MR2] Conn.Close wraps agentproc: agent killed". Why the old form missed it (pass 3b2's `plbr79-run.log`): the
  tail's read came after the leg had returned, so only the race detector's exit report saw it, once, after the last
  iteration. No second attempt was needed.
* **B25, red to green** (`acpserver/minioncanceltree_0089_test.go`, new, `//go:build unix`): `TestMinionCancelEndsToolTree_0089`.
  A background minion (job tools `bash`) runs `trap '' TERM; exec sleep 20 3>"<fifo>"`; the test holds the FIFO's reading end
  (its open returns once the process holds it); proctree's clock is a `FakeClock` and its hook records the steps, the graces
  advanced only once a ladder emits one; the user's cancel of `s2` (`Agent.Cancel`, `CauseUser`); then the steps hold the
  group's SIGTERM, SIGCONT and SIGKILL before the reap, the FIFO reads end of file, and `s2` ends `cancelled`. Red at the base:
  a new test; PLB25 (`plants-b25.log`) caught on "[B25,L17] the cancel did not ladder the tool's tree (SIGTERM, SIGCONT,
  SIGKILL, then the reap): [{exit …} {group … SIGTERM} {group … SIGCONT} {reap …}]" (the tool ran to its own end, about
  20 s). *Not done: B25's Windows half* (the job terminated), which the row's test cell places on the Windows laptop: this
  file is Unix's; no Windows leg is built (a stop item in the handoff).
* **B27, red to green** (`acpserver/minionmcpstop_0089_test.go`, new, `//go:build unix`):
  `TestMinionMCPStop_0089/shared_server_stopped`. The root's stdio fixture (`mcptest`, stubborn, its pids written to a file)
  connects at the root's first prompt; as `s2`'s first model call begins, the server is stopped with SIGSTOP; `s2` calls
  `mcp__fx__echo` with 4 MiB, so the write blocks; the leg reads goroutine stacks until one holds
  `mcpclient.(*mcpTool).Run` parked in `waitWrite`, then the user's cancel of `s2`; on the fake clock it advances past
  `proctree.KillGrace` (the guard's stop) and past the stop's own grace; the call returns, the steps hold the server's ladder,
  `s2` ends `cancelled`, and the root's own call on the server answers "MCP tool fx/echo failed: connection closed: calling
  "tools/call": client is closing: EOF". *Reading*: PLB27's "the stop skipped for a shared manager" has no shared mark to
  read in `mcpclient` (`liveMCP.shared` is `acpserver`'s; the minion's manager is the root's own), so the mutation removes
  `c.stopServer()` from `guardCall` (`mcpclient/proc.go`), the stop the minion's call arms; the call then never returns, and
  the plant's command, `-timeout 60s`, ends the run naming the leg: caught on "TestMinionMCPStop_0089/shared_server_stopped
  (1m0s)" (`plants-b27.log`). No fixture process was left after it.
* **T10, red to green** (`acpserver/minionclose_0089_test.go`): `TestMinionClose_0089/report_after_close_reconciled`, in a
  `testing/synctest` bubble: a background run deaf in its tool, abandoned at the close's 50 ms deadline; let go; its late
  end, report and roll-up all refused (none in the root's file); reloaded, the root's prompt reconciles it: one end and one
  report of `s2`, both `interrupted`, and the prompt's request carries the report. PLT10 (`writeReport` appends straight to
  a sealed parent's log) caught on "[T10,K6] the closed root's file holds 0 end(s), 1 report(s) and 0 roll-up(s) of s2 after
  its late end, want none: the seal refuses them" (`plants-rows2.log`).
* **B26's and T9's plants** (`plants-rows2.log`): PLL3a, PLL3b and PLL3c on `TestMinionClose_0089/deaf_tool_abandoned`, each
  "--- FAIL: TestMinionClose_0089/deaf_tool_abandoned"; PLI6a (`writeReport` keeps the report in memory only) on
  `TestMinionReportPersisted_0076/delivered_next_prompt`, "--- FAIL". 5 of 5 with PLT10.
* **Gates** (this macOS machine). `gofmt -l acpserver subagent internal`: empty. `go vet ./acpserver/... ./subagent/...
  ./internal/cli/...`: exit 0; `GOOS=windows go vet ./acpserver ./subagent` and `CGO_ENABLED=0 GOOS=linux go vet ./acpserver
  ./subagent`: exit 0. `go test ./acpserver ./subagent ./internal/cli/... -count=1` (`suite-finish.log`): exit 0
  (`acpserver` 74.6 s, `subagent` 0.3 s, `internal/cli` 79.1 s, five more packages ok). `GOMAXPROCS=2 go test -race
  -count=50`: L21's two legs as restructured, B25's and B27's (`race50-finish.log`, exit 0, 456 s); T12's three legs and T10 (`race50-finish2.log`, exit 0, 50 PASS lines each);
  `TestNext_0089/frozen_reported` (`race50-subagent.log`, exit 0, 50 PASS lines). Records: their gates after this entry are in this pass's handoff, not here: a gate result written into the record it gates changes the file it ran on.
* **Rows red to green: 3b2's 22, less B25's Windows half.** Whole: BR112 (with T12's second leg), BR79 (PLBR79 caught as
  recorded), B25's Unix half, B27, T10, B26 and T9 (their plants run and caught), with pass 3b2's 15. Not done: B25's Windows
  half (above); 3c.
* **Passes.** This is P5c's pass 3b2, finished. 3c follows; a further pass is a stop.

### P5c, pass 3c (2026-12-24)

The closing pass of P5c, the last of the passes the owner authorised ("Split the rest into 3 named passes (Recommended)",
then "Split 3b into 3b1/3b2"), with B25's Windows half on the owner's ruling, quoted: **"Build it in 3c (Recommended)"**.
HEAD `1331f71`; P5c's uncommitted work through pass 3b2's finish built on, never reverted. Nothing is staged or committed.
Scripts and logs are in `<scratch>/gobble-0089-p5c-build/` (`tools/mk_plants_3c.py`, `tools/host_steps.py`,
`tools/gate_tree.py`, `tools/apply_edit.py`). Its stop rule, quoted from the split section: "a plant that is not caught, a
repeat or soak failure, or a CI step that fails is reported with its log and the pass ends; the commit is not made." The
pass **stopped** on that rule: `make race` on the Linux machine failed on a data race in a `_0076` leg (below). Every other
gate of the pass is green.

* **B25's Windows half, the ruling recorded.** The MADR's B25 row carries a dated note quoting **"Build it in 3c
  (Recommended)"**, and P5c's Files gain `acpserver/minioncanceltree_0089_windows_test.go`. The plant is PLB25's mutation
  unchanged (`agent/agent.go`'s `tl.Run` given `context.WithoutCancel(t.ctx)`), run on the Windows leg: not a new plant, so
  P5c's count stays 74.
* **B25's Windows half, built** (`acpserver/minioncanceltree_0089_windows_test.go`, new; the `_windows` suffix is its build
  constraint; the same test name as the Unix half, `TestMinionCancelEndsToolTree_0089`). A background minion's bash call
  (Git for Windows' bash, as `findBash` picks it) runs `exec 3<>/dev/tcp/127.0.0.1/<port>; sleep 20`; the test's loopback
  listener accepts the connection, so the tool's process is known to run, with no clock; proctree's clock is a `FakeClock`
  never advanced, so neither the tool's timeout nor End's `WaitDelay` fires; the user's cancel of `s2` (`Agent.Cancel`,
  `CauseUser`); then the steps recorded through proctree's hook hold the leader in the job's snapshot, then the job
  terminated (`job`), then the leader reaped (`reap`), all on the leader's pid; no process the snapshot held still runs
  (`GetExitCodeProcess`, not `STILL_ACTIVE`); `s2` ends `cancelled`. Every wait is on an event. Run on the Windows laptop
  (`run-on-host --host <the Windows laptop> --need windows -- go test ./acpserver -run '^TestMinionCancelEndsToolTree_0089$'
  -count=1 -v`): green, `--- PASS: TestMinionCancelEndsToolTree_0089 (0.14s)` (`p3c-b25w-green.log`, exit 0). Red on PLB25
  (a scratch copy of the tree with the mutation, the same command; `p3c-plb25w.log`, exit 1): "[B25,L17] the cancel did not
  terminate the tool's job while its leader ran (the leader held, the job terminated, then the reap): [{freeze 109400 }
  {exit 109400 } {list 109400 } {job 109400 } {wait 109400 } {reap 109400 }]", after 20.17 s: the tool ran to its own end,
  so its leader had left the job before the snapshot. *Reading*: on Windows, End takes the job step at every end, a normal
  exit included, so "the job step before the reap" alone cannot fail on PLB25; the leg reads the leader held in the
  snapshot before the job step, which only a stop while the leader runs gives.
* **The names table (BR110).** One build row added, P5c: `Agent.holdTurn`, `waitMinionTurns`, `Agent.warnMinionTurns`,
  `minionTurnsReleased` (pass 2), `Agent.afterMinionTurn` (pass 3a's test hook), and the test helpers `connectConcurrent`,
  `cancelMinion`, `cancelRootOf`. Each read in the tree (`acpserver/minionbg.go:630`, `acpserver/agent.go:380`, `797`, `808`,
  `819`, `acpserver/minion_0076_test.go:133`, `acpserver/miniontask_0089_test.go:1174`, `1184`) and absent at `1331f71` and
  at `5cc4f77` (`git grep`, exit 1 at each).
* **g10 and BR34's spelling (BR99).** BR34's cite already reads `claimRun` (record pass 2's note). g10, `check_claims.py
  --symbols --built P0,P1,P2,P3,P4,P5a,P5b,P5c --deleted-at 5cc4f77` over both records, on a copy of the working tree
  (go-shared `6597b8c`): exit 0, MADR "95 of 130 pass, 1 skipped, 34 other", PLAN "46 of 49 pass, 3 skipped, 0 other"
  (`p3c-g10-a.log`); re-run after this entry, in the handoff.
* **Deviation (2026-12-24): lint findings no pass had run the linter on, fixed without a suppression.** golangci-lint and
  staticcheck over `acpserver` and `subagent` (this macOS machine, the three GOOS values; and staticcheck inside `make
  preflight` on the Windows laptop and the Linux machine) found four: `acpserver/minionbg.go:589` contextcheck, `settleTurn`
  passing `signalContext`'s context made from `context.Background()`; `acpserver/stoppaths_0089_test.go:343` perfsprint;
  `acpserver/stoppaths_0089_test.go:90` `holdAt.reached` unused (golangci-lint `unused`, staticcheck U1000); and in this
  pass's new file, `net.Listen` (noctx). Fixed: `settleTurn` names its context and `signalContext(parent, sig)` derives from
  `context.WithoutCancel(parent)`, so it keeps the turn's values and still never ends with it (T1, MR1: a context's end
  decides nothing), the behaviour unchanged; `strconv.FormatInt`; `holdAt.reached` deleted; `net.ListenConfig.Listen` with
  the test's context. Every file is in P5c's Files; no row's outcome changes. After the fixes: `gofmt -l acpserver
  subagent` empty; `go vet ./acpserver/ ./subagent/` with GOOS darwin, windows and linux, exit 0 (`p3c-vet.log`);
  golangci-lint with each GOOS, "0 issues." (`p3c-lint2-*.log`); `make staticcheck`, exit 0 (`p3c-staticcheck.log`). The
  plants, the Linux machine's race repeats, soak, `depth1_inbox` count and `go test ./...`, and the Windows laptop's `go
  test ./...`, ran on the tree before these fixes; this macOS machine's race repeats and CI steps, and each host's
  `make preflight` on the gate tree with `go test ./acpserver/ ./subagent/`, ran after them.
* **Plants: 74 of 74 caught** (89 definitions: the 74 the Plants line names, with their variants, PLBR71, BR80's re-run, and
  L3's three on B26's `deaf_tool_abandoned`). `tools/mk_plants_3c.py` takes each plant's latest definition from passes 1 to
  3b2's files and checks every name of the Plants line is covered (`mk-plants-3c.log`: 74 names, none missing); go-shared's
  `plant.py` at `6597b8c`, through `run-heavy` on this macOS machine (`plants-3c.json`, `plants-3c.log`): "plants: 89 run,
  88 caught, 1 not caught". The one, PLBR95, "nothing failed", was the plants file's fault: its `-run` pattern put whole
  `Test/leg` paths inside one alternation, and go test splits `-run` at each unbracketed slash, level by level, so it ran
  no test (a probe printed "[no tests to run]"). With the pattern written one level at a time, the mutation unchanged:
  `plants-3c-br95.log`, "plants: 1 run, 1 caught" ("--- FAIL: TestMinionRun_0089"). Added this pass, no pass having run them
  on P5c's code: PLBR95 (BR95's cell: `Agent.Cancel`'s minion path skips `minionConn.cancelStopped`), PLBR108
  (`Agent.runStopping` ignores `Stopping`: "want s2 stopping"), PLB30c (BR93's re-aim: a second writer of the end in
  `settleTurn`'s cancelled path, for each run still `Stopping`: "[R419,K6]"), PLI4 (the forwarded permission request given
  `context.WithoutCancel`: "[R127] the outer client saw no withdrawal"), PLE6 and PLBR46 (P4's definitions, their old text
  unchanged). Re-aimed, the mutation's meaning unchanged, since later code moved their old text: PLB13 (a close's mark and
  cause read as `cancelled`, at BR112's three returns) and PLBR88's core half (the skip of abandoned nodes taken out of
  `Tree.Wait` alone, now that `Tree.Await` holds the same line). The plants file's base is the tree before the lint fixes.
* **The race repeats** (`GOMAXPROCS=2 go test -race -count=50`) of P5c's goroutine tests, `acpserver`'s
  `TestMinionLifecycle_0089`, `TestMinionForeground_0089`, `TestStopPaths_0089`, `TestClientExit_0089`,
  `TestMinionClose_0089`, `TestAgentClose_0089`, `TestMinionDepth2_0089`, `TestMinionQueued_0089`, `TestMinionRun_0089`,
  `TestMinionPool_0089`, `TestMinionCancelEndsToolTree_0089`, `TestMinionMCPStop_0089`, and `subagent`'s `TestTreeAPI_0089`,
  `TestNext_0089`, `TestTree_0089`: the Linux machine (`run-on-host --host <the Linux machine> --need linux --no-wsl --race`;
  `p3c-linux.log`), exit 0 (`acpserver` 1197.2 s, `subagent` 1.9 s); this macOS machine (`run-heavy`; `p3c-darwin.log`),
  exit 0 (`acpserver` 863.0 s, `subagent` 1.8 s).
* **The 1,000-run soak**, read as BR86's (`spawn_races_close`, the one 1,000-run soak the PLAN names): `GOMAXPROCS=2 go test
  -race -count=1000 -run '^TestMinionClose_0089$/^spawn_races_close$'`, the Linux machine: exit 0, 57.2 s.
* **The `depth1_inbox` measure**, the Linux machine, `GOMAXPROCS=2 go test -race -count=50 -v`: 50 passed, 0 failed, exit 0;
  at P5c's base (P5b's entry) 0 of 50 failed. No rise.
* **CI steps** (`.github/workflows/ci.yml`'s `validate` and `test-isolation` jobs, run by `tools/host_steps.py`, each step
  logged with its exit code). `make preflight` fails on the working tree on every host at `check-records`, on
  `docs/README.md`'s uncommitted edits, which are not P5c's (`check_record_status.py`: exit 0 at `1331f71`, 15 FAIL lines on
  the working tree); it is run again on a gate tree, `tools/gate_tree.py`: a clone of `1331f71` with only P5c's 34 paths
  copied over, the tree P5c's commit makes (`check_records.py --check-all` and `check_record_status.py` there: exit 0).
  * Windows laptop (`run-on-host --host <the Windows laptop> --need windows`): `go mod download` 0, `go -C acpext mod download` 0,
    `go test -count=1 ./...` 0, `go -C acpext test -count=1 ./...` 0, `make archtest` 0 (`p3c-windows.log`); `make
    preflight` 2 on the working tree, at staticcheck's U1000 (fixed above); on the gate tree after the fixes, `make
    preflight` 0 ("preflight passed") and `go test -count=1 ./acpserver/ ./subagent/` 0 (`p3c-windows-3.log`). `make race`
    is not a Windows step.
  * The Linux machine (`run-on-host --host <the Linux machine> --need linux --no-wsl --race`): `go mod download` 0, `acpext` 0, `go test
    -count=1 ./...` 0, `acpext` tests 0, `make archtest` 0, `go mod tidy -diff` 0, `acpext` 0, `shellcheck scripts/*.sh` 0,
    actionlint v1.7.12 0, `make check-test-isolation` 0; `make preflight` 2 at staticcheck's U1000 (fixed above); **`make
    race` 2** (the stop, below). The gate tree's `make preflight` and package tests: `make preflight` 0 ("preflight passed"), `go test -count=1 ./acpserver/ ./subagent/` 0 (`p3c-linux-gate.log`).
  * This macOS machine (`run-heavy`, a copy of the working tree after the fixes): `go mod download` 0, `acpext` 0, `go test
    -count=1 ./...` 0, `acpext` tests 0, `make archtest` 0, `make race` 0; `make preflight` 2 at `check-records`
    (`docs/README.md`, above). The gate tree's `make preflight` and package tests: `make preflight` 0 ("preflight passed"), `go test -count=1 ./acpserver/ ./subagent/` 0 (`p3c-darwin-gate.log`).
* **The pre-add check** (g2), `run-heavy -- make pre-add-check FILES="<P5c's 32 Go files>"`, after the fixes: exit 0,
  "go-precheck: 32 file(s) clean (gofmt, golangci-lint, govulncheck)." (`p3c-preadd.log`).
* **Stop: `make race` on the Linux machine fails on a data race in `TestMinionLifecycle_0076/close_drops_queued`.**
  (`p3c-linux.log`, lines 328 to 450.) The read: `Agent.endDiscovery` (`acpserver/discover.go:132`, its `closeWait`) by
  `closeLiveBy`, `closeOnce`, from `minionTask.runBackground`'s deferred tail (`acpserver/minionbg.go:323`, `a.ownClose(own)`),
  the run started by `lifecycleCloseDropsQueued` (`acpserver/minionbg3_0076_test.go:592`); the write: `setCloseWait`'s
  cleanup (`acpserver/minionbg_0076_test.go:158`). The leg (R429, restated by BR64 (5)) abandons the deaf `s2` at the close's
  deadline and, as its comment says, does not await its end; the run's own close comes after the leg's cleanup restored
  `closeWait`. It is the class pass 3b1 recorded as a follow-up ("The race of reading 1 is also in legs outside 3b1's
  rows ... 3c's race repeats will meet them"), and the class record pass 4's ruling 2 fixed for two legs. The same
  `make race` passed on this macOS machine; the race repeats above do not run `_0076` tests. Whether `1331f71`'s code
  races here was not run. No 3c row names this leg, and the fix changes a kept leg's wait, so it is not made here.
  Options, recommended first:
  1. **Wait for the abandoned run's tail in the leg (recommended).** `lifecycleCloseDropsQueued` releases the deaf `s2`
     and waits for its run's done (or its node's End through `afterNodeEnd`) before its cleanups, as ruling 2 did for
     `two_closers/after_wait` and `abandoned_while_opening`; then a sweep of the `_0076` and `_0089` legs that abandon a
     run and set `closeWait` for the same shape, each given the same wait, and `make race` on the Linux machine again.
     Cost: a record pass naming the legs, one more build pass (a fourth, the owner's word), test-only changes.
  2. **Make the run's own close not read the package variable after its node's End.** The run reads its close's bound
     once, at its start, so a late tail reads no test-set variable. Cost: a production change no row names (BR111's
     shape, for `endDiscovery`), a record pass, the PLBR79 and PLBR111 legs re-checked.
  3. **Record it as a follow-up and commit P5c without a green `make race` on Linux.** Cost: CI's `make race` on
     `ubuntu-24.04` can fail on this race after a push, against "Local first, CI last"; P5c's exit criterion ("every gate
     exit 0") is not met.
  Doing nothing: P5c cannot exit, and its commit is not made.
* **Rows**: of P5c's 64, 3c's two are whole: BR110 (the names row) and BR99 (g10 exit 0 with BR34's spelling); B25's
  Windows half is green on its plant, so B25 is whole. Every row is built and tested; the stop is a gate, not a row.
* **Not done**, the pass having stopped: P5c's commit; `code-reviewer` on the staged diff (g15, the coordinator's, at
  staging); the records' gates after this entry are in the handoff, not here: a gate result written into the record it
  gates changes the file it ran on.
* **Passes.** This is P5c's pass 3c, the last the owner authorised. A further pass, for the stop above, needs the owner's
  word.

### P5c, pass 3c, deviation (2026-12-24)

Pass 3c stopped on `make race` on the Linux machine (above). The owner ruled, quoted: **"Fix the test legs, pass 4
(Recommended)"**: a records pass of one row, then a fourth build pass, P5c pass 4, in which the leg waits for its abandoned
run's end, with a sweep of every leg that abandons a run and changes `closeWait`, `exitWait` or another timing variable a
run's tail reads; the race is first re-run at `1331f71`, to record whether it is pre-existing. No fifth pass is
authorised: a further stop goes back to the owner.

* **Found.** `TestMinionLifecycle_0076/close_drops_queued` (`lifecycleCloseDropsQueued`,
  `acpserver/minionbg3_0076_test.go:586`) returns without waiting for its abandoned deaf `s2`'s tail, whose own close reads
  `closeWait` (`Agent.endDiscovery`, `acpserver/discover.go:132`) after `setCloseWait`'s cleanup
  (`acpserver/minionbg_0076_test.go:158`) restored it. BR72's rule covers the class; its list of legs was P5b's.
* **Decision.** BR113 joins the MADR's rows, decided (its section "BR, continued. The owner's ruling on P5c pass 3c's
  stop"): BR72's rule for every leg, the legs pass 4's sweep found, and `close_drops_queued` in the subtest shape BR79's
  legs have, so its plant's race is reported inside the leg. `PLBR113` joins the plants. BR72 carries a dated note.
  Test-only.
* **Files added to the phase's scope.** None: the legs are in `acpserver/minionbg3_0076_test.go` and
  `acpserver/miniontask_0089_test.go`, both in P5c's Files.
* **Recount.** P5c: **65 rows** (64, and BR113) and **75 plants** (74, and PLBR113).

### P5c, pass 4 (2026-12-24)

The fourth build pass of P5c, on the owner's ruling quoted in "P5c, pass 3c, deviation": **"Fix the test legs, pass 4
(Recommended)"**. HEAD `1331f71`; P5c's uncommitted work through pass 3c built on, never reverted. Nothing is staged or
committed. No fifth pass is authorised. Scripts and logs are in `<scratch>/gobble-0089-p5c-build/` (`tools/runin.py`,
`tools/sweep_p4.py`, `tools/p4probe.py`, `tools/race_legs.py`, `tools/repeats_p4.py`, `tools/gate_tree.py`).

* **Records first.** BR113, its section, BR72's dated note and the MADR's amendment line, then P5c's Rows, Plants and Size
  lines and the deviation entry, were written before any Go code. Their gates, on a scratch clone of `1331f71` with only
  the two records: g10 `--symbols --built P0,P1,P2,P3,P4,P5a,P5b --deleted-at 5cc4f77`, both records, exit 0 (MADR "95 of
  130 pass, 1 skipped, 34 other", PLAN "46 of 49 pass, 3 skipped, 0 other"; `p4-g10-p5b.log`); `make check-records` exit 0
  ("rows=164 fail=0 skipped=16"); `make markdownlint` exit 0 ("0 issues", 68 files). (The same `..,P5b` run on a copy of
  the working tree fails on the names P5c deletes, as it must: g10 then reads them as P4's and still built.)
* **Reproduced first: not pre-existing.** `run-on-host --host <the Linux machine> --race -- go test -race -run
  'TestMinionLifecycle_0076' -count=20 ./acpserver`, the Linux machine. On a scratch clone of `1331f71`: exit 0, "ok
  acpserver 234.241s", no race (`p4-repro-head.log`). On a gate tree of P5c's paths (`tools/gate_tree.py`), the same
  command: exit 1, two race reports, both `Agent.endDiscovery` (`acpserver/discover.go:132`) against `setCloseWait`
  (`acpserver/minionbg_0076_test.go:158`, `:159`), the reading goroutine started by `lifecycleCloseDropsQueued`
  (`acpserver/minionbg3_0076_test.go:592`) (`p4-repro-p5c.log`). The leg is unchanged since `1331f71`, so P5c's code brings the
  race. *Reading*, not shown by a run: P5c's code lets the abandoned run's own close, and its read of `closeWait`, come
  after the fixture's own close, which orders an earlier tail before the restore.
* **The sweep** (`sweep-p4.txt`). `subagent` holds no package-level timing variable; in `acpserver` a run's tail reads
  `closeWait` alone (`exitWait` is read by `Agent.Close`, `discoverBound` at a discovery's start). A static scan
  (`tools/sweep_p4.py`, `sweep-p4-raw.txt`) lists the 81 test functions that change `closeWait` or `exitWait`, with their
  run, deaf, close and tail-wait markers. A probe then ran the whole `acpserver` package under `-race -count=1 -v` on the
  Linux machine, on a scratch tree whose `Agent.ownClose` first yields 20,000 times (`runtime.Gosched`, never durably
  blocked, so a `testing/synctest` bubble still waits for it), with `GORACE="suppress_equal_stacks=0
  suppress_equal_addresses=0 atexit_sleep_ms=3000"` so that every leg's race is reported, not only the first
  (`tools/p4probe.py`, `p4-sweep-probe2.log`): three races, each `Agent.endDiscovery`'s read against `setCloseWait`'s
  restore, the reading goroutine's creator naming the leg (`tools/race_legs.py`):
  `lifecycleCloseDropsQueued` (`acpserver/minionbg3_0076_test.go:586`), `lifecycleReconcileSkipsTracked` (`:697`) and
  `runPanicClaimedFirst` (`acpserver/miniontask_0089_test.go:1106`). A first probe with `time.Sleep(50ms)` in the same
  place panicked a bubble leg ("deadlock: main bubble goroutine has exited but blocked goroutines remain": a sleeping
  goroutine counts as durably blocked) and is superseded (`p4-sweep-probe.log`). The probe does not delay a tail's
  terminal release (BR111); the one leg that changes `closeWait` and leaves terminals, `deaf_terminal_release`, opens its
  minions with no run goroutine, and its release is the root close's step, inside a bubble. No leg was found that cannot
  wait for its run's end.
* **The fixes** (test-only; no production change). `close_drops_queued` runs its close in the subtest `close`, which sets
  `closeWait`, makes the leg's checks unchanged and, once `s2` is let go, waits `waitRun` then `nodeEnded` for both runs;
  the leg then waits for both again on the `afterNodeEnd` hook's channel (`tailSet`, BR79's). `reconcile_skips_tracked`
  waits `waitRun` then `nodeEnded` for both its runs before it returns. `panic_per_step/claimed_before_panic` waits
  `nodeEnded` after its untrack. No assertion changed. The probe re-run with the fixes, same tree and flags: exit 0, "ok
  acpserver 163.046s", no race (`p4-sweep-probe3.log`).
* **Plant PLBR113, caught** (`plants-p4.json`, `plants-p4.log`; go-shared's `plant.py` at `6597b8c`, this macOS machine
  through `run-heavy`, on the gate tree). The tail wait inside `close` removed, the outer wait kept, with PLBR72's and
  PLBR79's 50 ms delay before the run's own close: "CAUGHT PLBR113 [BR113]: testing.go:1867: race detected during
  execution of test". Read with `-v` (`plbr113-v.log`): "--- FAIL: TestMinionLifecycle_0076/close_drops_queued", its
  subtest "--- PASS: …/close_drops_queued/close": the race lands inside the leg. The removal alone, with no delay, was not
  caught in 5 runs (`PLBR113-bare`, "nothing failed"): the fixture's own close, a cleanup that runs before the restore,
  orders a tail that has already ended, so the race is left to the schedule; BR113's plant cell says so.
* **`make race`.** The Linux machine (`run-on-host --host <the Linux machine> --race -- make race`, the gate tree): exit 0, `acpserver`
  166.6 s, `subagent` 1.3 s, no race (`p4-linux-make-race.log`). This macOS machine (`run-heavy -- make race`, the gate
  tree): exit 0 (`p4-darwin-make-race.log`).
* **The race repeats** of the changed legs (`tools/repeats_p4.py`: `GOMAXPROCS=2 go test -race -count=50 -v`, `-run
  '^(TestMinionLifecycle_0076|TestMinionRun_0089)$/^(close_drops_queued|reconcile_skips_tracked|panic_per_step)$/^(close|claimed_before_panic)$'`):
  the Linux machine exit 0, 513.9 s, each of `close_drops_queued`, `…/close`, `reconcile_skips_tracked` and
  `panic_per_step/claimed_before_panic` 50 passed, 0 failed (`p4-linux-repeats.log`); this macOS machine exit 0, 512.5
  s, the same counts (`p4-darwin-repeats.log`).
* **Pre-add, vet and lint.** `make pre-add-check FILES="<P5c's 32 Go files>"` through `run-heavy`: exit 0, "go-precheck:
  32 file(s) clean (gofmt, golangci-lint, govulncheck)." (`p4-preadd.log`). `go vet ./acpserver/ ./subagent/` with GOOS
  darwin, linux (`CGO_ENABLED=0` for the cross build) and windows: exit 0 each (`p4-vet-*.log`). `golangci-lint run
  ./acpserver/... ./subagent/...` with each GOOS: "0 issues." (`p4-lint-*.log`). `gofmt -l acpserver subagent`: empty.
* **Windows.** `run-on-host --host <the Windows laptop> --need windows -- go test -count=1 ./acpserver ./subagent`, the gate tree:
  exit 0, `acpserver` 110.7 s, `subagent` 0.4 s (`p4-windows.log`).
* **Rows**: of P5c's 65, BR113 is whole: its legs built and green, its plant caught, `make race` green on both machines.
* **P5c's exit**: no blocker; every row tested; 75 plants caught (pass 3c's 74 and PLBR113); every gate of pass 3c and
  this pass exit 0. The records' gates after this entry are in the handoff, not here.
* **Not done**: P5c's commit and push, and `code-reviewer` on the staged diff (g15): the coordinator's.
* **Passes.** This is P5c's pass 4, the last the owner authorised.

### P5c, record review (2026-12-24)

After pass 4, `code-reviewer` (two reviewers) returned FIX REQUIRED: a Critical (BR70's terminals not released at a close
whose deadline has passed), two Important (`turnBackground.Outstanding`'s two reads; L2's `depth2_before_depth1_rollup` never
built), Minors, plant-evidence gaps and three questions. The owner chose, quoted, **"Record review first"**. This entry is a
records-only pass: no code, test or plant file changed; nothing staged or committed.

* **Verified.** Each finding was read at the working tree over `1331f71`; all hold (the MADR's "BR, continued. P5c record
  review (2026-12-24)" gives the lines). Question (a) holds and is undecided (BR117); (b) is not reachable as built; (c) is not
  reachable through today's callers.
* **Missing-case review.** Every P5c row against eight classes (a deadline already past, counts read non-atomically, abandoned
  versus finished runs, a close at each depth, a closed mark before versus after the freeze, a client gone mid-release, Windows
  versus Unix, a test blind to its row). Nine draft rows, BR114 to BR122, `open`, three options each, the recommended first.
* **Plant re-runs for pass 5**, no ruling: PLB30c on `cancel_waits_bounded` (BR97); PLBR88 on `TestTree_0089/wait_abandons`
  (BR98); PLBR17c and BR61m's M8 plant added to a P5c plants file (BR92); PLBR71's 20 runs counted (BR89); PLBR70 on BR114's
  restated leg.
* **Follow-ups** (outside P5c's rows): proctree's fail-safe wait on the timer alone under a fake clock
  (`internal/proctree/tree_windows.go:147`, 0087); `Tree.End` and `Tree.Release` unguarded against each other (0087); the
  unbounded wait on the turn's signal in `Agent.settleTurn` (a later record).
* **Waits.** P5c pass 5 waits on the owner's rulings on BR114 to BR122. A fifth build pass is not authorised by this entry.

### P5c, deviation: pass 5 split (2026-12-24)

The owner ruled all nine rows of the record review (BR114 to BR122, each quoted in the MADR's row and in its section "The owner's
rulings (2026-12-24), quoted") and, asked whether one pass 5 should build them all, ruled, quoted, **"Split pass 5"**. The MADR is
`accepted`: no row is open. This entry is a records-only pass: no code, test or plant file changed; nothing staged or committed.

* **Found.** One pass 5 over nine rows, three of them blockers (a Critical and two Important), is more than one pass should
  carry; the owner asked for it in two.
* **Decision.** Pass 5 is two passes, each a fresh builder with a self-contained brief:
  * **Pass 5a: the three blockers.** BR114 (terminal releases off the close, each bounded by `closeWait`; production change in
    `acpserver/agent.go` and `acpserver/minionconn.go`), BR115 (the inbox's one count under its own lock; one exported
    `subagent` method and a core leg), BR116 (`depth2_before_depth1_rollup` and its `agent_close` twin). *Exit:* no blocker;
    every test of the three rows present and green (`release_after_deadline` and its `client_gone`, the restated BR70 leg,
    `stopping_run_ends_first` in both variants, the inbox's core leg, both depth-2 legs); PLBR114, PLBR115, PLBR70 (on the
    restated leg), PLB16 and PLB16b (on both new legs) caught; the changed goroutine and timer legs under `GOMAXPROCS=2 go test
    -race -count=50` on the Linux machine and this macOS machine; `make race` on both; the Windows laptop's
    `go test -count=1 ./acpserver ./subagent`; `go vet` and `golangci-lint` for darwin, linux and windows; `make pre-add-check`
    over the changed Go files; g7 and g10 over both records. Handoff: the passes' entry here, numbered.
  * **Pass 5b: BR117 to BR122 and the plant re-runs.** BR117 (one condition in `minionRun.markClosedLocked`, T5 and BR112
    notes, `bound_returned_then_close_cancelled`), BR118 (the cause assertion on T12's first leg), BR119 (B25's Windows skip by
    the tool's rule), BR120 (`warnMinionTurns` takes its caller's bound), BR121 (B27's own bound), BR122 (B27 Unix only, the
    reason in its build tag's comment); and the plant re-runs: PLB30c on `cancel_waits_bounded` (BR97), PLBR88 on
    `TestTree_0089/wait_abandons` (BR98), PLBR17c and BR61m's M8 plant added to a plants file and run (BR92), PLBR71's 20
    FAIL lines counted (BR89). *Exit:* no blocker; every test of the six rows present and green; PLBR117, PLBR120, PLB21 (also
    on T12's first leg) and PLB27 (on its own "[B27]" line) caught and the re-runs recorded with their counts; the same gates
    as pass 5a; the P5c total of **74 rows** and **79 plants** (PLBR114, PLBR115, PLBR117, PLBR120 new) recorded.
  * **After pass 5b** (not a pass): `code-reviewer` on the diff, the commit, the three-host pre-push run and the push, each the
    coordinator's and the owner's word.
  * **No pass 6 without the owner.** A stop in either pass goes back to the owner; pass 5b does not start before pass 5a's
    exit holds.
* **Files added to the phase's scope.** None named by this entry; the builders' file lists are the rows' (`acpserver/agent.go`,
  `acpserver/minionconn.go`, `acpserver/minionbg.go`, `acpserver/minion.go`, `subagent`'s inbox file and tests,
  `acpserver/minioncanceltree_0089_windows_test.go`, `acpserver/minionmcpstop_0089_test.go` and the named test files), all
  in P5c's Files except the inbox's file, which pass 5a's step 0 checks against P5c's Files block before it edits.
* **Follow-ups, outside P5c** (no ruling needed): `internal/proctree/tree_windows.go:147` (a failed freeze or listing leaves
  `endJob`'s wait on the timer alone; 0087); `Tree.End` and `Tree.Release` unguarded against each other (0087);
  `Agent.settleTurn`'s unbounded wait on the turn's signal (a later record).
* **Not done**: the build, its gates, the delta review, the commit and the push.

### P5c, pass 5a (2026-12-24)

The first half of P5c's fifth build pass, on the owner's ruling quoted in "P5c, deviation: pass 5 split": **"Split pass 5"**.
Pass 5a builds the three blockers, BR114, BR115 and BR116. HEAD `1331f71`; P5c's uncommitted work through pass 4 built on,
never reverted. Nothing is staged or committed. Scripts and logs are in `<scratch>/gobble-0089-p5c-build/`
(`tools/gate_tree.py`, `tools/runin.py`, `tools/mk_plants_p5a.py`, `tools/repeats_p5a.py`, `tools/wait_logs.py`). Every gate
ran on a gate tree of P5c's 36 paths over `1331f71` (`p5a-gate`, `tools/gate_tree.py`: "P5c paths: 36; gate tree changes: 36").

* **Step 0, the Files.** P5c's Files listed no `subagent` inbox file, though "P5c, deviation: pass 5 split" names "`subagent`'s
  inbox file and tests". A dated note in P5c's **Files** adds `subagent/inbox.go` and `subagent/inbox_0089_test.go`, a
  file-list correction, not new scope. No other file joins: every other file pass 5a writes is in the Files.
* **BR115, built.** `subagent.Inbox` keeps, per live ticket, whether its run is `Stopping` (`Inbox.stopping`); `Inbox.Wake`
  takes the tickets of the runs a stop made `Stopping` and marks them in the section that wakes the waiters; `Inbox.Finished`
  drops a ticket's mark with it; `Inbox.Going`, the one new exported name, is the live tickets less the marked, one read under
  the Inbox's lock. `minionConn.cancelStopped` passes the run's ticket (read under `minionRun.mu`, where `started` sets it) to
  `Wake`, and `turnBackground.Outstanding` is `Inbox.Going`, with no subtraction of `Agent.stoppingRuns` (kept for
  `settleTurn`'s skip); `turnBackground` loses its unused `a` and `s`. The test hook `Agent.afterInboxFinished` runs between a
  background run's `Inbox.Finished` and its `done` (`acpserver/miniontask.go`). *Red first*, the variant built and run on
  pass 4's count before the change (`p5a-br115-red.log`): `t1_wait` and `held_response` each fail on "[T13,BR115] the turn
  answered while s4 still ran (s2 finished in its inbox, its done open)". *Green* after it (`p5a-br115-green.log`, all of
  `new_prompt_ignores_stopping`). The legs: `TestMinionLifecycle_0089/new_prompt_ignores_stopping/stopping_run_ends_first`,
  `t1_wait` and `held_response`; the core leg `TestInbox_0089/going_skips_stopping`.
* **BR114, built.** `Agent.closeRoot`'s minion step sweeps each minion's terminals on the close's own path
  (`minionConn.sweep`: the sweep mark set and the terminals taken out of the map), then sends each minion's releases on a
  goroutine of its own (`minionConn.releaseOffClose`) under the conn's own context, each release bounded by `closeWait` from
  its send; `closeWait` is read once on the close's path, never on those goroutines, which outlive the close (BR113). The
  close waits for them only until its `at` (`awaitBy`), so it answers by its deadline (BR91, L3), and when `at` is past it
  waits for none, every release still sent. `minionConn.releaseTerminalsBy` is deleted, split into `sweep` and
  `releaseOffClose`; `releaseTerminals` (a run's own tail, BR111) is unchanged in behaviour. The test hook
  `Agent.afterCloseRelease` runs at the end of each minion's release goroutine. The legs: BR70's
  `TestMinionRollUp_0076/past_closewait_close_one_end`, restated (an `askClient` that counts the releases it receives, the
  minion's one terminal, the count by the release hook after the close's answer: 1);
  `TestMinionClose_0089/release_after_deadline` (count 2) and its variant `client_gone`. Three readings, each in BR114's test
  cell: "a second minion whose run ended" is a direct minion with no run going, `m1`, since a minion whose run has ended can
  hold no terminal at a close (its run's end released them, R21's late rule releases any made after); the restated BR70 leg
  runs at a `closeWait` of 50 ms, since a release bounded by `closeWait` from its send cannot be sent within `pastBound`'s
  1 ns; `client_gone` ends the agent's connection, and with it its input, once the client holds both releases, at a
  `closeWait` of an hour on the fake clock, and both releases end with the clock unmoved. The restated leg's sweep check
  is now `t.Fatal`, not `t.Error`: a close that swept nothing sent no release to wait for (the check's text is unchanged).
  The legs need a client that makes terminals: `newBGTerminal` (`acpserver/minionclose_0089_test.go`) is `newBGWith` with
  `fsCaps`, written there because `acpserver/minionbg_0076_test.go` is not in P5c's Files. *Red*: the pass-4 path (the
  close's own `at` reused, on the close's goroutine) is PLBR114, caught on all three legs (below).
* **BR116, built** (test-only). `closeDepth2BeforeRollup` (`acpserver/miniondepth2_0089_test.go`), registered as
  `TestMinionClose_0089/depth2_before_depth1_rollup` (`session/close`) and `TestMinionClose_0089/agent_close` (`Agent.Close`),
  in a bubble with `closeWait` and `exitWait` an hour: `s2` at depth 1 and its depth-2 child, each model call held until its
  context ends; the close stops both; the child is held at `beforeMinionEnd` until the bubble is durably blocked, so `s2` has
  reached its join; then let go. Each leg checks the append order across both files (the child's end before `s2`'s roll-up),
  both ends `interrupted`, the close's answer, and that `onStop` records `s2`'s join stopping the child with
  `CauseParentEnded` (B16), the check PLB16b needs on a close, where every signal is already closed by the shutdown.
* **Plants** (`plants-p5a.json`, `plants-p5a.log`; go-shared's `plant.py` at `6597b8c`, this macOS machine through
  `run-heavy`, on the gate tree): "plants: 12 run, 12 caught, 0 not caught".
  * PLBR114 (`agent.go`: the sweep, then the release bounded by the close's `at` on the close's goroutine, the hook kept):
    `past_closewait_close_one_end` fails on "[BR70,BR114] the client was sent 0 terminal release(s), want 1: s2's, its root's
    close past its deadline"; `release_after_deadline` (its own body, `-run …/^$`) and `client_gone` each on "[BR70,BR114]
    the client was sent 0 terminal release(s), want 2: s2's, abandoned, and m1's".
  * PLBR70, re-run on the restated leg (the abandoned minion skipped before its release): "[R465,R429,BR70] the close
    answered without releasing the abandoned run's terminals".
  * PLBR115 (the two-read count restored, `turnBackground`'s `a` and `s` with it): `t1_wait` fails on "[T13,BR115] the turn
    answered while s4 still ran (s2 finished in its inbox, its done open): it answered "end_turn""; `held_response` on the
    same line, answered with its error. Its core form (`Inbox.Wake` marks nothing): `going_skips_stopping` fails on
    "[BR115,T13] after a's stop: Going 2, Outstanding 2; want 1 (b) and 2". One plant, PLBR115, in the count.
  * PLT13, re-aimed onto the new count (`Inbox.Outstanding` for `Inbox.Going`), run on all of `new_prompt_ignores_stopping`:
    "[T13] the next prompt's turn waits on the Stopping run".
  * PLB16 (the roll-up before the join) on each depth-2 leg: "[B16,E8] the appends ran ["roll-up s2" "end s2 interrupted"
    "roll-up s4" "end s4 interrupted"] at the close: want the child s4's end before s2's roll-up"; PLB16b (the join's
    `Tree.Stop` replaced by the run's cancel) on each: "[B16,MR15] onStop recorded no CauseParentEnded for the child s4 at
    the close".
* **The race repeats** (`tools/repeats_p5a.py`: `GOMAXPROCS=2 go test -race -count=50 -v` on the nine new and changed legs,
  each leg's count checked; seen failing first on a planted tree, PLBR115-t1's kept copy, with `-count=1`: "FAIL
  …/t1_wait: 0 of 1 passed, 1 failed", the harness going on to the next package, exit 1). The Linux machine
  (`run-on-host --race`): exit 0, each of `release_after_deadline`, `…/client_gone`, `depth2_before_depth1_rollup`,
  `agent_close`, `minion_step_bounded/deaf_terminal_release`, `past_closewait_close_one_end`, `stopping_run_ends_first/t1_wait`,
  `…/held_response` and `TestInbox_0089/going_skips_stopping` 50 passed, 0 failed (`p5a-linux-repeats.log`). This macOS
  machine (`run-heavy`): exit 0, the same nine at 50 passed, 0 failed (`p5a-darwin-repeats.log`).
* **`make race`.** The Linux machine (`run-on-host --race -- make race`): exit 0, 45 packages ok, `acpserver` 165.1 s,
  `internal/cli` 238.2 s, `subagent` 1.3 s, no race (`p5a-linux-make-race.log`). This macOS machine (`run-heavy -- make
  race`): exit 0, 45 packages ok, `acpserver` 121.4 s, `internal/cli` 170.6 s, `subagent` 1.3 s (`p5a-darwin-make-race.log`).
* **Windows.** `run-on-host --need windows -- go test -count=1 ./acpserver ./subagent`, the Windows laptop: exit 0,
  `acpserver` 111.7 s, `subagent` 0.4 s (`p5a-windows.log`).
* **Package tests.** `go test ./acpserver ./subagent ./internal/cli/... -count=1`, this macOS machine, the working tree: exit
  0, `acpserver` 75.3 s, `subagent` 0.2 s, `internal/cli` 80.6 s and its five subpackages ok (`p5a-pkgtests.log`).
* **Pre-add, vet and lint.** `make pre-add-check FILES="<P5c's 34 Go files>"` through `run-heavy`: exit 0, "go-precheck: 34
  file(s) clean (gofmt, golangci-lint, govulncheck)." (`p5a-preadd.log`). `go vet ./acpserver/ ./subagent/` with GOOS
  darwin, linux and windows (`CGO_ENABLED=0` for the cross builds): exit 0 each (`p5a-vet-*.log`). `golangci-lint run
  ./acpserver/... ./subagent/...` with each GOOS: "0 issues." (`p5a-lint-*.log`). `gofmt -l acpserver subagent`: empty
  (once `subagent/inbox.go`'s struct fields were aligned by `gofmt -w`, before the gate tree the runs used was built).
* **Records.** The MADR's names table gains `Inbox.Going` (P5c) and a row of pass 5a's unexported names, test hooks and
  helpers; `minionConn.releaseTerminalsBy` carries its deletion note. BR114's, BR115's and BR116's test cells carry dated
  "as built" notes. The records' gates after this entry are in the handoff, not here. An identifier scan of P5c's paths for
  the fleet's host aliases and the local account name found four host aliases in pass 3c's entries, uncommitted text (none
  at HEAD): each `run-on-host --host <alias>` now reads `--host <the Windows laptop>` or `--host <the Linux machine>`, as
  pass 4's entry writes them; the scan then finds none.
* **Found, not a row** (a follow-up, no change made): `Agent.cancelQueued` stops a queued run with `Tree.Stop` and its
  cancel, not through `minionConn.cancelStopped`, so its ticket is not marked `Stopping` in its parent's inbox; as before
  pass 5a it wakes no waiter either, and the queued run ends at its cancel, so a T1 wait counts it only until it ends.
* **Rows**: BR114, BR115 and BR116 are whole: their legs built and green, their plants caught (PLBR114 and PLBR115 new;
  PLBR70, PLT13, PLB16 and PLB16b re-run), `make race` and the repeats green on both machines.
* **Pass 5a's exit** (as "P5c, deviation: pass 5 split" states it): no blocker; every test of the three rows present and
  green; PLBR114, PLBR115, PLBR70 (on the restated leg), PLB16 and PLB16b (on both new legs) caught; the changed goroutine
  and timer legs 50 of 50 under `GOMAXPROCS=2 go test -race` on both machines; `make race` on both; the Windows laptop's
  run; vet and lint for three GOOS; the pre-add check. Met, pending the records' gates in the handoff.
* **Not done**: pass 5b (BR117 to BR122 and the plant re-runs), the P5c totals of 74 rows and 79 plants in P5c's Rows,
  Plants and Size lines (pass 5b's exit), the delta review, the commit and the push.
* **Passes.** This is P5c's pass 5a.

### P5c, pass 5b (2026-12-25)

The second half of P5c's fifth build pass, on the owner's ruling quoted in "P5c, deviation: pass 5 split": **"Split pass 5"**.
Pass 5b builds BR117 to BR122 and the plant re-runs. HEAD `1331f71`; P5c's uncommitted work through pass 5a built on, never
reverted. Nothing is staged or committed. Logs are in `<scratch>/gobble-0089-p5c-build/` (`p5b-*.log`). **The pass stopped at
BR117** (below); the units after the stop were not run.

* **BR118, built** (test-only). T12's first leg, `TestMinionRun_0089/turn_cancel_then_close_interrupted`
  (`runTurnCancelThenClose(false)`, `acpserver/miniontask_0089_test.go`), after the close's stop and before `s2` is let go,
  reads `s2`'s signal's cause through its run's node (`nodeCause`: `minionRun.signal`, since `Tree.Lookup`'s copy carries no
  signal) and expects `CauseClose`, failing on "[B21,T12] s2's cause is <cause> after the close, want CauseClose"
  (`causeLabel` names the constant). Green on this macOS machine (`p5b-br118-green.log`). PLB21 on this leg: not run (the stop).
* **BR119, built** (test-only). B25's Windows test (`acpserver/minioncanceltree_0089_windows_test.go`) skips when the bash
  tool's own finder refuses: `builtin.BashPath(builtin.Options{})`, the tool's existing exported entry to `findBash`
  (`tool/builtin/bash.go:48` to `75`), whose errors name System32's WSL launcher and the absence of any bash. A reading: the
  row's option (1), the tool's rule in the skip check, is applied through that existing export rather than a copy of its
  lines, so no new name and no file outside P5c's Files; the skip names "[B25,BR119]" and the tool's error. `GOOS=windows go
  vet ./acpserver/`: exit 0 (`p5b-vet-windows.log`). The Windows laptop's run (not skipped): not run (the stop).
* **BR120, built.** `Agent.warnMinionTurns` takes `waited`, its caller's bound: `Agent.Close` reads `exitWait` once
  (`bound`) for its deadline and passes it through `awaitMinionTurns`; a session/close passes `closeWait`
  (`acpserver/agent.go`). The leg `TestAgentClose_0089/many_roots_one_deadline` (`agentCloseManyRoots`,
  `acpserver/minionclose_0089_test.go`) gains a logger and, restated, keeps its deaf runs held past Close's one deadline:
  Close returns nil at that deadline (L15), its two warnings each carry `waited=` exitWait (closeWait is an hour there, so
  the two differ), then the deaf runs are let go and end. A reading: the warning is logged only once the deadline has passed
  with a turn unreleased, so the leg's former last step ("let go, Close returns nil") becomes Close's return at its
  deadline with the deaf runs held; the L6 checks before it are unchanged. Green (`p5b-br120-green.log`, 1.52 s). PLBR120:
  not run (the stop).
* **BR121, built** (test-only). B27's leg (`acpserver/minionmcpstop_0089_test.go`), once `proctree.KillGrace` has passed on
  the fake clock, waits for the minion's MCP call's return on a channel of its own (`callReturned`: a goroutine closes it
  when the call's write is no longer blocked) within `defectBound`, failing "[B27] the minion's MCP call did not return
  after killGrace". Green (`p5b-br121-green.log`). PLB27 on that line: not run (the stop).
* **BR122, built** (comment only). The leg's `//go:build unix` carries the reason in a comment: SIGSTOP, which Windows does
  not have; the stop is `mcpclient`'s, the same code on every OS; Windows' stop paths are 0087's job tests (R97, R100).
* **BR117: stop.** The decided mechanism does not give the decided outcome. Probe on a gate tree of P5c's 36 paths
  (`p5b-probe117`, never the working tree): the leg `bound_returned_then_close_cancelled` (a foreground `s2` whose hold tool
  is deaf, in a bubble with `closeWait` and `exitWait` an hour; the root's `session/cancel`; the call returns `cancelled` at
  the bound; the root's `session/close` while the turn is held; the tool let go) fails before the change on "[BR117,T5] the
  root's file holds 1 end(s) of s2, the last interrupted; want cancelled, one: what the call returned at the cancel's bound"
  (`p5b-br117-red.log`), and **fails the same way with the row's one condition** (`markClosedLocked`: `closedLate` also
  when `done` is closed; `p5b-br117-onecond.log`). A probe line before `s2` is let go reads "cause CauseClose, closed true,
  closedLate true" (`p5b-br117-onecond-probe.log`): the mark is late as decided, but the close's `Tree.Shutdown(CauseClose)`
  closes the still-unfrozen signal, B21's ranking records `CauseClose` over `CauseTurn` (`subagent/state.go:135`), and
  `minionRun.stopStatus`'s rule (2) gives `interrupted` (`acpserver/minion.go:568` to `589`, `settle` at `:708`). Only a
  frozen signal (BR112's case) keeps `CauseTurn`; at the bound the signal is not frozen (the freeze is at `toEnding`,
  `:326`). The row's cost ("one condition") was drafted against BR112's frozen case. The working tree holds no BR117 code.
  The stop goes to the owner (pass 5b's brief: no pass 6 without the owner).
* **Not done** (the stop): BR117's build; PLBR117, PLBR120, PLB21 on T12's first leg, PLB27 on its "[B27]" line; the
  re-runs (PLB30c on `cancel_waits_bounded`, PLBR88 on `TestTree_0089/wait_abandons`, PLBR17c and BR61m's M8 plant, PLBR71's
  20 FAIL lines); the race repeats, `make race`, the Windows run, the package tests, pre-add, lint, g10, the records' gates;
  the P5c totals of 74 rows and 79 plants in P5c's Rows, Plants and Size lines.
* **Passes.** This is P5c's pass 5b.

### P5c, pass 5b (continued, 2026-12-25)

Pass 5b's continuation after its stop at BR117, on the owner's ruling, quoted: **"Store the returned status
(Recommended)"**. BR117's decided outcome stands (**"The bound's return settles it (Recommended)"**); only its mechanism
changes. No pass 6: a further stop goes back to the owner. HEAD `1331f71`; P5c's uncommitted work through pass 5b built on,
never reverted. Nothing is staged or committed. Scripts and logs are in `<scratch>/gobble-0089-p5c-build/`
(`tools/mk_plants_p5b.py`, `tools/repeats_p5b.py`, `tools/count_p5c.py`, `tools/gate_tree.py`, `tools/runin.py`;
`p5b2-*.log`, `plants-p5b*.log`). The heavy gates ran on a gate tree of P5c's 36 paths over `1331f71` (`p5b2-final`,
`tools/gate_tree.py`: "P5c paths: 36; gate tree changes: 36").

* **BR117, built.** `minionRun.returned` (`acpserver/minion.go:481`) is the stop's status a foreground run's call returned
  when it returned before the run's turn. `minionRun.returnBeforeTurn` (`:620`) sets it. `minionTask.awaitTurn` calls it on
  its `false` return (`:362`), in place of its `setOutcome(outcomeOf(nil))`, so the call's outcome is unchanged and the
  status is kept under `minionRun.mu` before `runForeground` closes `done` (`:319`). `minionRun.stopStatus` reads it first
  (`:580`), before BR112's rules (1) to (4). `markClosedLocked` is unchanged, and the working tree holds none of the
  probe's one condition. Two readings:
  * `awaitTurn` returns `false` both at a cancel's bound and at once for a close's cause, so a close's return stores
    `interrupted` too. That is the status BR112's rules (1) and (2) already give such a run.
  * `returnBeforeTurn` stores only a stop's status. `outcomeOf` gives `failed` only when no stop is recorded.

  The leg `TestMinionRun_0089/bound_returned_then_close_cancelled` (`runBoundReturnedThenClose`,
  `acpserver/miniontask_0089_test.go`) is pass 5b's probe leg without its probe line.
  * *Red* on the working tree before the change (`p5b2-br117-red.log`): "[BR117,T5] the root's file holds 1 end(s) of s2,
    the last interrupted; want cancelled, one: what the call returned at the cancel's bound".
  * *Green* after it (`p5b2-br117-green.log`).

  golangci-lint's gocritic `typeDefFirst` moved `returnBeforeTurn` below `minionRun`'s type once. The first plant run used
  the tree before that move, so PLBR117 was re-run on the final tree (below).
* **Records.** The MADR's records were changed as follows:
  * BR117's outcome cell has a dated note: the ruling, why the one condition failed, the mechanism as built, and the
    reading. The superseded "one condition" is struck through.
  * BR117's test cell has an "as built" note.
  * PLBR117 is re-aimed: `stopStatus` ignores the stored status. The old aim is struck through.
  * BR112's 2026-12-24 BR117 note has its mechanism struck and a 2026-12-25 note added.
  * T5 has the dated note BR117 promised.
  * The names table has a pass 5b row: `minionRun.returned`, `minionRun.returnBeforeTurn`, `runBoundReturnedThenClose`,
    `nodeCause`, `causeLabel`.

  This PLAN's P5c **Rows**, **Plants** and **Size** lines now read 74 rows and 79 plants. `tools/count_p5c.py` reports "rows:
  74 groups; first `B2`, last `BR122`" and "plants: 79 names, 79 distinct, named only ['PLBR46']".
* **Found, not a row** (a follow-up; no change made). BR117's condition is a later close. A turn that panics after the
  bound still ends failed "internal error" (B14). `runForeground`'s `turnPanic` check comes before `settle`, so that run's
  end differs from the `cancelled` its call returned.
* **Legs re-run after the change** (this macOS machine, the working tree, `-count=1 -v`), all PASS. Of `acpserver`:
  * `TestMinionRun_0089`, among them T12's three legs (`turn_cancel_then_close_interrupted`,
    `turn_cancel_ending_then_close_cancelled`, and the mark-first leg `turn_cancel_remove_then_ending_interrupted`) and
    `bound_returned_then_close_cancelled`;
  * `TestMinionDepth2_0089/parent_ending_joins_children` (B16);
  * `TestMinionClose_0089`, among them `depth2_before_depth1_rollup`, `agent_close` and `closed_marked_at_remove`;
  * `TestMinionLifecycle_0089`, among them T4's `cancel_by_trigger/*/at_before_end`;
  * `TestAgentClose_0089`, among them `closed_marked_before_shutdown` (`p5b2-agentclose.log`).

  Of `subagent`, `TestNext_0089`: `frozen_reported`, `cause_precedence` (B21) and `ending_joins` (B16). The logs are
  `p5b2-legs.log` (exit 0, 139 PASS lines) and `p5b2-agentclose.log` (exit 0).
* **Plants** (go-shared's `plant.py` at `6597b8c`, through `run-heavy` on this macOS machine; `plants-p5b.json`, made and
  checked by `tools/mk_plants_p5b.py`, each old text found once; `plants-p5b.log`): "plants: 10 run, 10 caught, 0 not
  caught".
  * PLBR117 (`stopStatus` ignores `minionRun.returned`): "[BR117,T5] the root's file holds 1 end(s) of s2, the last
    interrupted; want cancelled". It was re-run on the final tree with `--only PLBR117`: "plants: 1 run, 1 caught"
    (`plants-p5b-final117.log`).
  * PLB21 (first cause wins), on T12's first leg (BR118): "[B21,T12] s2's cause is CauseTurn after the close, want
    CauseClose". On its core leg `cause_precedence`: "[B21] turn then close: cause turn, want close".
  * PLBR120 (`closeWait` logged again): "[BR120] Close's warning logs "... waited=1h0m0s", want waited=1.5s".
  * PLB27 (the stop skipped in `mcpclient/proc.go`), on the leg's own bound (BR121): "[B27] the minion's MCP call did not
    return after killGrace".
* **The re-runs** (in the same plants file and run):
  * PLB30c on `TestMinionLifecycle_0076/cancel_waits_bounded` (BR97): "[R419,K6,BR97] 1 end(s), 1 report(s), 1 roll-up(s)
    of s2 before its real end, want none".
  * PLBR88 on `TestTree_0089/wait_abandons` (BR98): "[L5,BR98] a second Wait past its deadline returned 1 node(s) again,
    want none".
  * PLBR17c (the claim's context check deleted), on `TestMinionRun_0089/closed_before_claim/root_closed` (BR92): "--- FAIL:
    TestMinionRun_0089/closed_before_claim/root_closed".
  * BR61m's M8 plant (BR92). *Reading:* 0076's PL388b ("the claims counted after the prompt") mutates the claim count, which
    BR92 and the deletion of `waitTurn` and `claimsOf` took away. Its effect, every foreground roll-up marked estimated, is
    written as `PLM8-R388`: `endForeground` passes `true` to `rollUpOf`. On `TestMinionRollUp_0076/turn_never_claimed`
    (`rollUpNeverClaimed`): "[R388] the roll-up of a run whose turn ran and ended is marked estimated".
  * PLBR71 (BR89, the binding deleted after `Tree.End` and the hook): "[R409] the ended run counted 1 tool call(s) after an
    update, want 0: it is dropped". Run 20 times in its kept clone with `go test -count=20 -v`
    (`p5b2-plbr71-20.log`, exit 1): 20 `--- FAIL: TestMinionLifecycle_0076/late_update_dropped` lines and 20 R409 lines,
    20 runs in 20.
* **The race repeats** (`tools/repeats_p5b.py`: `GOMAXPROCS=2 go test -race -count=50 -v`, each leg's count checked) on the
  legs pass 5b changed: `turn_cancel_then_close_interrupted` (BR118), `bound_returned_then_close_cancelled` (BR117),
  `TestAgentClose_0089/many_roots_one_deadline` (BR120) and `TestMinionMCPStop_0089/shared_server_stopped` (BR121). BR119's
  leg is Windows-only and BR122 changed a comment, so neither is repeated.
  * The harness was first seen failing at `-count=1` on PLBR117's kept clone (`p5b2-rep-broken.log`, exit 1): "FAIL
    TestMinionRun_0089/bound_returned_then_close_cancelled: 0 of 1 passed, 1 failed", and the other three legs were still
    counted.
  * The Linux machine (`run-on-host --host <the Linux machine> --race`): exit 0, each of the four 50 passed, 0 failed
    (`p5b2-linux-repeats.log`).
  * This macOS machine (`run-heavy`): exit 0, the same (`p5b2-darwin-repeats.log`).
* **`make race`:**
  * The Linux machine (`run-on-host --host <the Linux machine> --race -- make race`): exit 0, 45 packages ok, `acpserver`
    187.9 s, `internal/cli` 276.1 s, `subagent` 1.5 s, no race (`p5b2-linux-make-race.log`).
  * This macOS machine (`run-heavy -- make race`): exit 0, 45 packages ok, `acpserver` 120.7 s, `internal/cli` 168.0 s,
    `subagent` 1.6 s (`p5b2-darwin-make-race.log`).
* **Windows.** `run-on-host --host <the Windows laptop> -- go test -count=1 -v ./acpserver ./subagent`: exit 0, `acpserver`
  107.9 s, `subagent` 0.4 s (`p5b2-windows.log`). BR119's check: B25's Windows test
  `TestMinionCancelEndsToolTree_0089` ran and passed, not skipped. The bash tool's own finder found a bash it accepts there.
* **Suites:**
  * `run-heavy -- go test ./... -count=1`, this macOS machine, the gate tree: exit 0, 44 packages ok, no FAIL
    (`p5b2-suite-darwin.log`).
  * `go test ./acpserver ./subagent ./internal/cli/... -count=1`, the working tree, through `run-heavy`: exit 0, `acpserver`
    75.6 s, `subagent` 0.3 s, `internal/cli` 79.4 s and its five subpackages ok (`p5b2-pkgtests.log`).
* **Pre-add, vet and lint:**
  * `make pre-add-check FILES="<P5c's 34 Go files>"` through `run-heavy`: exit 0, "go-precheck: 34 file(s) clean (gofmt,
    golangci-lint, govulncheck)." (`p5b2-preadd.log`).
  * `go vet ./acpserver/ ./subagent/` with GOOS darwin, linux and windows (`CGO_ENABLED=0` for the cross builds): exit 0
    each (`p5b2-vet-*.log`).
  * `golangci-lint run ./acpserver/... ./subagent/...` with each GOOS: "0 issues." (`p5b2-lint-*.log`).
  * `gofmt -l acpserver subagent`: empty.
* **Not run** (not in this pass's brief): pass 3c's `depth1_inbox` measure and its 1,000-run soak of `spawn_races_close`.
  The records' gates (g10, `make check-records`, markdownlint) ran after this entry, so they are in the handoff: a gate
  result written into the record it gates changes the file it ran on.
* **Rows.** BR117 to BR122 are whole: their legs are built and green, and their plants caught (PLBR117 and PLBR120 new;
  PLB21 and PLB27 re-run). Each pass 5b leg was 50 of 50 under `-race` on both machines. **P5c totals: 74 rows, 79
  plants**, every row built and tested and every plant caught across P5c's passes. PLBR46 is named only, as recorded.
* **Pass 5b's exit**, as "P5c, deviation: pass 5 split" states it, is met:
  * no blocker;
  * every test of the six rows present and green;
  * PLBR117, PLBR120, PLB21 (also on T12's first leg) and PLB27 (on its own "[B27]" line) caught;
  * the re-runs recorded with their counts;
  * pass 5a's gates;
  * the totals recorded.

  **P5c's build exit** (no blocker, every row tested, plants caught) is met. This holds pending the records' gates in the
  handoff and the steps after pass 5b, which are not passes: `code-reviewer` on the diff, the commit, the three-host
  pre-push run and the push, each the coordinator's and the owner's word.
* **Passes.** This is pass 5b's continuation, not a new pass.

### P5d, record pass (2026-12-25)

Records only, at `e3adbe8` (P5c committed and pushed at `008e5f5`; P5c's delta review approved it with four leftovers). The owner's
ruling, quoted: **"Commit P5c now; fix them in P5d (Recommended)"**. No code, test or plant ran; nothing staged or committed.

* **Re-ground of P5d's cites at `e3adbe8`.** Holds: `reconcileMinions` (`acpserver/minionroll.go:295`), `unended` (`:171`),
  `rolledAfter` (`:255`), `reportsAndOpens` (`:342`), `reportInterrupted` (`:367`); `seedReports` (`acpserver/minionbg.go:177`,
  called at `acpserver/agent.go:2408`); `Agent.abandoned` (`acpserver/agent.go:340`, written by `Agent.abandonRest` at `:851` to
  `856`); `closeTimeout` (`acpclient/conn.go:24`), `closeWait` (`internal/cli/print.go:20`), `subagent/doc.go`'s package comment,
  `Runner` (`subagent/spec.go:144`), `runForeground`'s doc comment (`subagent/tool.go:242` to `244`); tag `v0.13.0` is `afec3e0`; the
  E1, E4 and E10 legs (`TestMinionRollUp_0076/interrupted_reconciled` and `…/unknown`, `acpserver/minionentries_0076_test.go:589` and
  `:584`; `TestMinionReportPersisted_0076/delivered_once`, `acpserver/minionbg4_0076_test.go:451`). Moved: the MADR's "`promptOn`
  calls `reconcileMinions`": the call is in `runTurn` (`acpserver/agent.go:1454`), which `promptOn` reaches after its claim (P2's
  split); the outcome is unchanged. Not yet present, as expected: `acpserver/minionreconcile_0089_test.go`,
  `acpserver/minionentries_0089_test.go` and `acpserver/testdata/minion/TestMinionEntries_0089/` (P5d makes them). ~~Gone half: L14's
  "kept in `Agent.abandoned` until it ends": nothing deletes from it (BR128).~~ *(2026-12-25, corrected: `minionTask.endNode` deletes it at the node's End, after the own close, since `36dbb7f`; BR128's condition in the MADR.)*
* **Code P5c changed that P5d touches.** `acpserver/minionconn.go`'s `releaseOffClose` (`:586` to `602`) and `release` (`:606` to
  `622`), BR114's and BR111's, are BR123's and BR124's subject; `acpserver/minion.go`'s `minionRun.returned` and
  `minionRun.returnBeforeTurn` (BR117) are BR125's; `Agent.cancelQueued` (`acpserver/agent.go:2280`) and
  `minionConn.cancelStopped`'s wake (`acpserver/minionconn.go:194` to `209`, BR107, BR115) are BR126's; `runBackground`'s deferred
  tail (`acpserver/minionbg.go:313` to `327`) is BR127's; `reconcileMinions`' skip through `Agent.sessionFor` (`:305`), which reads
  neither `Agent.closingRoots` nor a closed root's tree (L26), is why L14 needs BR128.
* **Rows.** Decided: BR123, BR124 (MADR, "BR, continued. P5d's record pass (2026-12-25)"). Open: BR125 to BR130, three options each.
  R107 and R108 placed on L14. P5d's Rows, Plants and Files carry dated notes above.
* **Next.** The owner's rulings on BR125 to BR130; then P5d's step 0 and its build.

### P5d, pass 1 (2026-12-25)

P5d's first build pass, on the owner's rulings of 2026-12-25 on BR125 to BR130 (each option (1), quoted in the MADR's rows
and in P5d's dated notes above), at `00b9a4d`. Nothing is staged or committed. Scripts and logs are in
`<scratch>/gobble-p5d/`. **The pass stopped at the suite gates** (below): one carried `_0076` leg needs a change no row
names.

* **Step A, records.** BR125 to BR130 decided with dated notes; B14, BR117, L14, E3 and E5 annotated; the MADR `accepted`;
  this PLAN's P5d Rows (17), Plants (15) and Files carry dated notes; README's 0089 MADR row. BR128's condition is
  corrected: `minionTask.endNode` (`acpserver/miniontask.go`, since `36dbb7f`) already takes the run's id out of
  `Agent.abandoned` at the node's End, after the own close, so BR128 needed no production change. Gates on a scratch clone
  of HEAD with the two records and README's 0089 rows only (`records_gates.py`): g10 `--built P0,P1,P2,P3,P4,P5a,P5b,P5c`
  exit 0 (MADR 95 of 130 pass, 1 skipped; PLAN 46 of 49 pass, 3 skipped), `make check-records` exit 0, `make markdownlint`
  exit 0.
* **Step 0.** g10 as step A's. The Files mode over the eleven symbols P5d changes: `--phase P5` exit 0 ("16 files from 11
  symbols, 0 not in P5's Files list"); `--phase P5d`, a diagnostic, names six readers outside P5d's own block, each in P5's
  union and read and unchanged (`acpclient/export_test.go`, `acpserver/minionask_0076_test.go`, `acpserver/miniontask.go`,
  `internal/cli/line.go`, `internal/cli/slash.go`, `subagent/run_0076_test.go`) (`step0.log`).
* **Built.** `acpserver/minionroll.go`: `reconcileMinions` over `reconcileIn`, which skips a spawn whose run is in
  `Agent.abandoned` (`Agent.isAbandoned`, L14) and, for a minion whose file holds unended spawns of its own, first
  reconciles them into that file through `Agent.reconcileFile` (`Store.Open`, roll-up then end, closed after;
  `session.ErrLocked` warns with the holder's pid and leaves the spawn unended this prompt), then re-reads the file (E3,
  BR129). `acpserver/minionconn.go`: `minionConn.releaseEach`, each release on its own goroutine with its own bound, used by
  `releaseOffClose` (BR123) and `releaseTerminals` (BR124; no deadline read with no terminal, BR111). `acpserver/minion.go`:
  the turn's panic keeps a returned status (`minionRun.hasReturned`, BR125). `acpserver/agent.go`: `Agent.cancelQueued`
  calls `minionConn.cancelStopped` (BR126). `acpserver/minionbg.go`: `minionTask.recoverTail`, the tail's second guard, and
  `plainReport` (BR127). E5's golden: `acpserver/testdata/minion/TestMinionEntries_0089/v0_13_0_file/` with `PROVENANCE.txt`,
  made at `v0.13.0` (`afec3e0`) by the PLAN's scratch test. Docs: `docs/architecture.md` (the acpserver and subagent rows'
  closes, cancel, exit and reconcile), `acpserver` `closeWait`'s comment, `subagent/doc.go`, `subagent/spec.go` `Runner`,
  `subagent/tool.go` `runForeground`, `acpclient/conn.go` `closeTimeout`, `internal/cli/print.go` `closeWait`.
* **Red first** (`red_base.py`: HEAD with P5d's tests and golden only, `red-base.log`). Red on the assertion: BR123 ("sent 1
  of 3 … 150ms after the close's call"), BR124 ("sent 1 of 3"), BR125 (`["failed"]`), BR127 (the binary ends: "panic:
  br127-tail-panics"), BR126 ("still waits on the stopped queued run s4"), L10 ("s2's file holds the end(s) [] of s3"), E3
  (no s3 roll-up or end in s2's file), BR129 (s2 ended while locked), L14 and BR128's held leg (an end written while the
  abandoned run runs). Guards at the base, red from their plants: E2 `no_file`, E5 `v0_13_0_file` and BR130
  `crash_prefix_reconciled`. Green on the working tree (`green1.log`, `green2.log`).
* **Plants** (go-shared `plant.py` at `6597b8c`, through `run-heavy` on this macOS machine; `plants-p5d.json` from
  `mk_plants_p5d.py`; `plants-p5d.log`): "plants: 17 run, 17 caught, 0 not caught": PLL10, PLL14, PLI6b, PLE2, PLE3, PLE5
  (and on BR130's leg), PLBR123, PLBR124, PLBR111 re-run (`-race -count=5`: "race detected during execution of test"),
  PLBR125, PLBR126, PLBR127 ("panic: br127-tail-panics"), PLBR128, PLBR128b, PLBR129, PLBR130. PLBR126 re-run alone on the
  final tree after a lint fix to its leg's message: caught (`plants-p5d-br126.log`).
* **Race repeats** (`repeats_p5d.py`, `GOMAXPROCS=2 go test -race -count=50 -v`, 17 legs, each counted by name; first seen
  failing at `-count=1` on the base clone, `rep-broken.log`, FAIL lines named, exit 1): this macOS machine exit 0, each 50
  of 50 (`darwin-repeats.log`); the Linux machine exit 0 (`linux-repeats.log`).
* **Pre-add, vet, lint.** `make pre-add-check` over P5d's 15 Go files through `run-heavy`: "15 file(s) clean" (`preadd.log`).
  `go vet` and `golangci-lint run` over `acpserver`, `subagent`, `acpclient`, `internal/cli` with GOOS darwin, linux and
  windows: exit 0, "0 issues." (after one perfsprint fix in BR126's leg).
* **Stop: an existing test needing a change no row names.** `TestMinionRollUp_0076/nested_interrupted_estimated`
  (`rollUpNestedInterrupted`, `acpserver/minionentries_0076_test.go:1163` to `1199`, 0076's R378) asserts that a depth-1
  minion whose own minion never ended is rolled up "as its file stands, estimated, its file untouched". E3 and BR129, as
  ruled, write s3's roll-up and end into s2's file first and roll s2 up from it, not estimated. The leg fails on every run:
  "[R378] s2's roll-up estimated false, costUnknown false; want true, false" and "[R378] the root's prompt wrote 2 entries
  into s2's file" (`go test ./... -count=1` through `run-heavy` on the gate tree, `suite-darwin.log`; the package tests,
  `pkgtests.log`; `make race` on this macOS machine and on the Linux machine, `darwin-make-race.log`, `linux-make-race.log`;
  Windows `go test ./acpserver ./subagent` on the Windows laptop, `windows-tests.log`). No other test failed in any of those
  runs, and no race was reported. The leg's file is outside P5d's Files, and M8 keeps it unchanged unless a row restates it.
  The working tree keeps E3's code; the leg is not changed.
* **Not done** (the stop): the records' gates with `--built ..,P5d`, which wait for the resolution; `code-reviewer`.
* **Passes.** This is P5d's pass 1.

### P5d, pass 2 (2026-12-25)

P5d's second build pass, on the owner's ruling on pass 1's stop, quoted: **"Restate it to E3's outcome (Recommended)"**. Over
`00b9a4d` with pass 1's uncommitted work. Nothing is staged or committed. Scripts and logs are in `<scratch>/gobble-p5d/` (`p2_*`).
A third P5d pass needs the owner's word.

* **Deviation (2026-12-25), recorded before code.** Found: pass 1's stop, a carried `_0076` leg that E3 and BR129 change and no
  row named (`TestMinionRollUp_0076/nested_interrupted_estimated`, 0076's R378). Decision: the owner's ruling above, the MADR's
  BR131. Files added to P5d: `acpserver/minionentries_0076_test.go`, for that leg only. Plant: PLE3, re-run on the leg, not added.
* **Records.** The MADR: BR131 decided, in its section "BR, continued. The owner's ruling on P5d pass 1's stop (2026-12-25)", with
  the ruling quoted; dated notes on N8 (0076's R378 superseded by E3 for that leg), E3, M8, the top and "Open rows"; it stays
  `accepted`. This PLAN: P5d's Rows (18), Plants (15, PLE3's note) and Files carry dated notes. README's 0089 MADR row. Gates on
  a scratch clone of HEAD with P5d's 22 paths and README's 0089 rows only (`records_gates.py ... --all-paths`): g10 `--built
  P0,P1,P2,P3,P4,P5a,P5b,P5c,P5d` exit 0 (MADR 95 of 130 pass, 1 skipped; PLAN 50 of 53 pass, 3 skipped), `make check-records`
  exit 0, `make markdownlint` exit 0; re-run with this entry written, the same three exit 0 with the same counts
  (`p2gates2/`).
* **Built.** `rollUpNestedInterrupted` (`acpserver/minionentries_0076_test.go`), its setup unchanged: one roll-up of s2 in the root's
  file, `estimated` false and `costUnknown` false; the root's prompt adds exactly two entries to s2's file, s3's roll-up (its mark
  names s3) then s3's end, `interrupted`. Its comment names BR131. No other leg in that file changed; no production change.
* **Red against the old behaviour** (`p2_tools.py red`: a clone of HEAD, R378's code, with P5d's test files and golden only;
  `p2-red-base.log`): "[R378,E3,BR131] s2's roll-up estimated true, costUnknown false; want false, false: s3 reconciled into s2's
  file first" and "[R378,E3,BR131] the root's prompt wrote 0 entries into s2's file, want 2", exit 1. The old assertion against
  E3's code is pass 1's red (`suite-darwin.log` and the others). Green on the working tree (`p2-green.log`).
* **Plant** (go-shared `plant.py` at `6597b8c` through `run-heavy` on this macOS machine; `plants-p5d-p2.json` from `p2_tools.py
  plants`, PLE3's edit unchanged; `plants-p5d-p2.log`): "CAUGHT PLE3-BR131 [BR131]: minionentries_0076_test.go:1196: [R378,E3,BR131]
  s2's roll-up estimated true, costUnknown false; want false, false", "plants: 1 run, 1 caught, 0 not caught".
* **Other `_0076` legs E3 changes: none**, found by test runs, not by reading: every package passes in `go test ./... -count=1`,
  in `make race` on this macOS machine and on the Linux machine, and in Windows `go test ./acpserver ./subagent` on the Windows
  laptop (below). Pass 1's runs failed this leg alone.
* **Suite gates**, each from a gate tree (HEAD with P5d's 22 paths and README's 0089 rows, `gate_tree_p5d.py`): `make race` on
  the Linux machine (`run-on-host --race`), exit 0, 45 packages `ok` (`p2-linux-make-race.log`); `make race` on this macOS machine
  (`run-heavy`), exit 0 (`p2-darwin-make-race.log`); `go test ./... -count=1` (`run-heavy`), exit 0, 44 packages `ok`
  (`p2-suite-darwin.log`); `go test ./acpserver ./subagent ./internal/cli/... -count=1` (`run-heavy`), exit 0
  (`p2-pkgtests.log`); Windows `go test -count=1 ./acpserver ./subagent` on the Windows laptop (`run-on-host`), exit 0
  (`p2-windows-tests.log`). No race reported.
* **Race repeats** (`p2_repeats.py`, `GOMAXPROCS=2 go test -race -count=50 -v` on the restated leg, counted by name; first seen
  failing at `-count=1` on the HEAD clone, "0 of 1 passed, 1 failed", exit 1, `p2-rep-broken.log`): this macOS machine 50 of 50,
  exit 0 (`p2-darwin-repeats.log`); the Linux machine 50 of 50, exit 0 (`p2-linux-repeats.log`).
* **Pre-add, vet, lint.** `make pre-add-check` over P5d's 16 Go files through `run-heavy`: "16 file(s) clean (gofmt,
  golangci-lint, govulncheck)" (`p2-preadd.log`). `go vet` and `golangci-lint run` over `acpserver`, `subagent`, `acpclient`,
  `internal/cli` with GOOS darwin, linux and windows (`CGO_ENABLED=0` for the two cross builds): exit 0, "0 issues."
* **Exit.** P5d's: no blocker; its 18 rows each tested; its plants caught (pass 1's 17 runs and PLE3 on BR131's leg); the `_0076`
  suite green after. `code-reviewer` is not run in this pass (the coordinator's). P5's: its named tests pass in the runs above.
* **Passes.** This is P5d's pass 2.

### P5d, pass 3 (2026-12-26)

P5d's third build pass, on pass 2's code review (FIX REQUIRED: two Important findings and two open questions) and the
owner's word, quoted: **"gobble P5d pass 3"**. A fourth pass is not authorized. Over `00b9a4d` with passes 1 and 2's
uncommitted work. Nothing is staged or committed. Scripts and logs are in `<scratch>/gobble-p5d/` (`p3*`). Host runs on
this macOS machine, the Linux machine and the Windows laptop.

* **Deviation (2026-12-26), recorded with the fix.** Found: the first finding's fix, the flag set after the job's report
  text is built, needs that text built before `minionTask.endBackground` enters the writes, and `endBackground` built it
  itself (`acpserver/miniontask.go`). Decision: `endBackground` takes the text from its caller, the brief's second
  option. Files added to P5d: `acpserver/miniontask.go`, for that parameter and its doc comment only. The branch on the
  written set, the brief's first option, was not taken: a run whose end append failed without a panic has no end in its
  written set, and a later panic in its own close or a hook would enter the writes again and deliver its report twice
  (the MADR's BR127 note).
* **Finding 1 (BR127).** `acpserver/minionbg.go`: the tail builds the report text (`reportTextOf`), then sets
  `endEntered`, then calls `endBackground` with the text; `minionTask.recoverTail`'s path for writes not entered ends the
  run failed "internal error" through `endBackground` with `plainReport`'s text, never asking the job's text again.
  `acpserver/miniontask.go`: `endBackground(ctx, ms, o, text, estimated)`. Leg `TestMinionRun_0089/panic_in_report_text`
  (`acpserver/miniontask_0089_test.go`): the job's report text panics on every call. **Red** on pass 2's tree
  (`p3-red1.log`, exit 1): "[BR127,B14] the run's outcome is "completed" (<nil>), want failed, internal error", "[BR127,B30]
  the root's file holds 0 end(s) of s2", "… the report(s) [] of s2", "… 0 roll-up(s) of s2" and the inbox's report
  `status="completed"` with no entry behind it. **Green** on the fix (`p3-green1.log`, with `panic_in_background_tail`).
* **Finding 2 (BR131).** Leg `TestMinionReconcile_0089/recursive/depth1_open_fails` (`acpserver/minionreconcile_0089_test.go`,
  its store `openFailStore`, a `rollStore` whose `Store.Open` of s2 fails with an error that is not
  `session.ErrLocked`): no production change. A guard: green on the working tree (`p3-green2.log`); red on HEAD's code
  with P5d's tests (`p3redbase`, `p3-red2-head.log`): "[BR129] the warning(s) of s2's unopenable file [], want one naming
  s2"; red from its plant (below).
* **Open questions, decided by the rows as ruled** (the MADR's dated notes; no open row): (a) a panic in
  `minionTask.joinChildren` is recovered once by BR127's guard and not retried; the end is written failed "internal
  error" with the children not joined, B16's order not holding on that path (BR127's ruling names the join; BR29's
  "never entered again"); the path is the one `panic_in_report_text` takes. (b) The depth-1 file's writer lock is held
  from `Agent.reconcileFile`'s `Store.Open` to its close, inside `reconcileMinions`, which `runTurn` calls before the
  root's turn starts, not for the whole prompt; a `session/load` of that minion in that window is refused as for any held
  lock (BR62), BR129 option (1)'s cost.
* **Plants** (go-shared `plant.py` at `6597b8c` through `run-heavy` on this macOS machine; `plants-p5d-p3.json`;
  `plants-p5d-p3.log`): "plants: 4 run, 4 caught, 0 not caught": PLBR127b (the flag set before the job's text is built,
  pass 2's order): "[BR127,B30] the root's file holds 0 end(s) of s2, the last ""; want one, failed"; PLBR127 re-run on
  the new leg: "panic: br127-report-panics"; PLBR127 re-run on `panic_in_background_tail`: "panic: br127-tail-panics";
  PLBR131b (`r.estimated` forced false): "[BR131,R378] the root's file holds 1 roll-up(s) of s2 (estimated false)".
* **Race repeats** (`p3_repeats.py`, `GOMAXPROCS=2 go test -race -count=50 -v`, each leg counted by name; first seen
  failing at `-count=1` on `p3redbase`, `p3-rep-broken.log`: "FAIL TestMinionRun_0089/panic_in_report_text: 0 of 1
  passed" (the binary ends on "panic: br127-report-panics") and "FAIL …/depth1_open_fails: 0 of 1 passed, 1 failed",
  exit 1): this macOS machine 50 of 50 each, exit 0 (`p3-darwin-repeats.log`); the Linux machine 50 of 50 each, exit 0
  (`p3-linux-repeats.log`).
* **Suite gates**, each from the gate tree (HEAD with P5d's 23 paths and README's 0089 rows, `gate_tree_p5d.py`,
  `gatetree-p3`): `make race` on the Linux machine (`run-on-host --host <linux> --race --no-wsl`), exit 0, 45 packages
  `ok` (`p3-linux-make-race.log`); `make race` on this macOS machine (`run-heavy`), exit 0, 45 packages `ok`
  (`p3-darwin-make-race.log`); `go test ./... -count=1` (`run-heavy`), exit 0, 44 packages `ok` (`p3-suite-darwin.log`);
  Windows `go test -count=1 ./acpserver ./subagent` on the Windows laptop (`run-on-host`), exit 0, both `ok`
  (`p3-windows-tests.log`). No failure and no race reported in any.
* **Pre-add, vet, lint.** `make pre-add-check` over P5d's 17 Go files through `run-heavy`: "17 file(s) clean (gofmt,
  golangci-lint, govulncheck)" (`p3-preadd.log`). `go vet` and `golangci-lint run` over `acpserver`, `subagent`,
  `acpclient`, `internal/cli` with GOOS darwin, linux and windows (`CGO_ENABLED=0` for the two cross builds): exit 0,
  "0 issues." (`p3-vet-*.log`, `p3-lint-*.log`).
* **Records.** The MADR: dated notes on BR127 (the fix, its leg and plant; open question (a)), BR129 (open question (b)),
  BR131 (its estimated mark's one route, its leg and plant), the names table and the top; it stays `accepted`. This PLAN:
  P5d's dated note (Rows 18, Plants 17, Files gain `acpserver/miniontask.go`) and this entry. README's 0089 MADR row.
  Gates on a gate tree of HEAD with P5d's 23 paths and README's 0089 rows (`records_gates.py ... --all-paths`): g10
  `--built P0,P1,P2,P3,P4,P5a,P5b,P5c,P5d` exit 0 (MADR 95 of 130 pass, 1 skipped; PLAN 50 of 53 pass, 3 skipped), `make
  check-records` exit 0, `make markdownlint` exit 0; re-run with this line written, the same three exit 0 with the same
  counts (`p3gates2/`).
* **Exit.** P5d's: no blocker; its 18 rows each tested, BR127 and BR131 by the new legs too; its plants caught (passes 1
  and 2's, and this pass's 4); the `_0076` suite green after. `code-reviewer` is not run in this pass (the
  coordinator's). P5's: its named tests pass in the runs above.
* **Passes.** This is P5d's pass 3, the last the owner authorized.

### P5d, pass 4 (2026-12-26)

P5d's fourth build pass, on the deadlock P5d's pre-push run met once (`make race` on the Linux machine over `677591e`:
`TestMinionClose_0089/close_wait_skipped_at_input_end`, "panic: deadlock: all goroutines in bubble are blocked"), and the
owner's word, quoted: **"Fourth pass: find and fix it (Recommended)"**. No fifth pass. Over `012acda` (P5d committed at
`677591e`). Nothing is staged or committed. Scripts and logs are in `<scratch>/gobble-p5d/` (`p4*`).

* **The stack and the cause** (the MADR's BR142). The test goroutine waits at `<-s3.reached(1)`; the one run goroutine in
  the bubble is s2's, in its deaf model call; there is no goroutine for the second run and none for P5d's terminal releases.
  A minion's open draws one id from the Agent's source and drops it (`Agent.createSession`), so when s2's open beat the
  leg's second `Start`, the second run was `s4`, which completed on the fallback model. The leg's opening lines are
  unchanged since `008e5f5` (P5c): the race comes before P5d, and P5d's code is not involved.
* **Leg, not code.** With the open's draw removed on a scratch copy, five carried `_0076` legs fail (R86, R127, R68, R384,
  R73; `p4-pkg-mac.log`), so the suite pins the draw; other legs read a second run's id from the run or accept a range.
  The leg is restated: the second run starts once s2's model call has begun, so it is `s4`. An id check names BR142. No
  production change. The code-fix variant is kept for the record (`p4-codefix-variant.diff`). Whether `createSession`
  should draw only when no id is given is a follow-up outside P5d.
* **Red, then green.** Red on a scratch copy at `012acda`: the leg as committed, with s2's model call waited for before
  the second start, fails on every run with "panic: deadlock: all goroutines in bubble are blocked", the test goroutine at
  `<-s3.reached(1)` (`p4-l22-forced-head.log`), the pre-push stack's shape. Green: the restated leg.
* **Plants** (`p4_plants.py`, scratch copies, `p4-plants.log`): 4 of 4 caught. PLBR142a, the earlier premise in that
  order: "panic: deadlock: all goroutines in bubble are blocked". PLBR142b, the open's draw removed: "[L22,BR142] the run
  started after s2's open is s3, want s4". Re-run: PLL22, "the session/close did not answer at the input's end"; PLL22b,
  "the root's abandon channel is closed at the session/close's return, want open" and "Agent.abandoned holds [s2 s4]".
* **Reproduction attempts before the fix**, at `677591e`: one full `make race` on the Linux machine, exit 0, 45 packages
  `ok` (`p4-repro-linux-1.log`). The loop was then stopped for the Linux machine's reboot. On this macOS machine, `-race
  -cpu 1,2,4 -count=100` on the leg, 300 runs, `ok` (`p4-repro-mac-cpu.log`). The forced order above reproduces it on
  every run.
* **Runs after the fix.** On this macOS machine, `GOMAXPROCS=2 go test -race -count=50` on the leg and its variant
  (`run-heavy`) gives `ok` (`p4-darwin-repeats.log`). `make race` on this macOS machine (`run-heavy`) exits 0 with 45
  packages `ok` (`p4-darwin-make-race.log`). On the Windows laptop (`run-on-host`), `go test -count=1 ./acpserver
  ./subagent` exits 0 with both `ok` (`p4-windows-tests.log`).
* **The Linux machine, after its reboot** (`run-on-host --host <linux> --race`): `GOMAXPROCS=2 go test -race -count=50`
  on the leg gives `ok` (`p4-linux-repeats.log`). Five full `make race` runs each exit 0 with 45 packages `ok`
  (`p4-linux-make-race-1.log` to `-5.log`, summary `p4-linux-make-race-summary.txt`). No failure and no race is reported.
* **Pre-add, vet, lint.** `make pre-add-check FILES=acpserver/minionclose_0089_test.go` (`run-heavy`): "1 file(s) clean
  (gofmt, golangci-lint, govulncheck)" (`p4-preadd.log`). `go vet ./acpserver` and `golangci-lint run ./acpserver` with
  GOOS darwin, linux and windows (`CGO_ENABLED=0` for the two cross builds): exit 0, "0 issues." (`p4-vet-*.log`,
  `p4-lint-*.log`).
* **Records.** The MADR: BR142 in "BR, continued. P5d pass 4", a dated note on L22's row, and the top. This PLAN: P5d's
  dated note (Rows 19, Plants 19, Files unchanged) and this entry. README's 0089 MADR row. Gates on a gate tree of HEAD with
  the two records and README's 0089 rows (`records_gates.py`, `p4gates/`): g10 `--built
  P0,P1,P2,P3,P4,P5a,P5b,P5c,P5d` exit 0 (MADR 95 of 130 pass, 1 skipped; PLAN 50 of 53 pass, 3 skipped), `make
  check-records` exit 0, `make markdownlint` exit 0.
* **Passes.** This is P5d's pass 4, the last the owner authorized.

### P6, re-ground and review (2026-12-26)

Records only, no code, on the owner's choice, quoted: **"P6 records re-ground now (Recommended)"**. Read at `012acda` (local
`main`: P5d committed at `677591e`, then the 0094 records), in a scratch clone; nothing staged or committed. Built phases, from this
record: P0 to P5d.

* **g10 before any edit**, `--built P0,P1,P2,P3,P4,P5a,P5b,P5c,P5d --deleted-at 5cc4f77`, go-shared's working tree: exit 0; the MADR 95
  of 130 pass, 1 skipped, 34 `OTHER`; this PLAN 50 of 53 pass, 3 skipped (`Config.MaxToolCalls` and `canNest`, built in P6;
  `Agent.closeMinion`, deleted in P5b); no `FAIL` line. The counts are P5d pass 3's.
* **Held.** Every path in P6's Files exists but the three new tests, `agent/batch_0089_test.go`,
  `acpserver/minionlimits_0089_test.go` and `llm/provider/toolchoice_0089_test.go`. The names table's P6 names (`Starter`,
  `Config.MaxToolCalls`, `closeAtCap`, `Request.ToolChoice`, `canNest`, `maxToolCallsOf`) are absent at `main`, as a phase not yet
  built; `Agent.offerMinions` is present (`acpserver/agent.go:375`), deleted in P6. `turn.runTools` (`agent/agent.go:1153`),
  `turn.runTool` (`:1214`), `turn.approve` (`:1282`); `Agent.withMinionTool` (`acpserver/minion.go:413`), gated on
  `a.offerMinions && s.minion == nil && s.subagents.Enabled` (`:414`); `Agent.backgroundOf` (`acpserver/minionbg.go:206`);
  `subagent/tool.go`'s `runForeground` (`:249`); the description's "tool calls a task" (`subagent/describe/minion.md:25`) and both
  goldens; `OfferMinions` (`acpserver/export_test.go:12`); `Enabled: true` in `acpserver/subagentdefaults_gen.go:9`;
  `subagents.enabled`'s `Default: boolTrue` (`internal/config/keys.go:145`); the template's commented `enabled: true`
  (`internal/config/settings.yaml:222`); the schema's `"default": true` (`internal/config/testdata/settings.schema.json:223`, so the
  conditional bullet applies); `warningAt` (`internal/config/diag.go:54`); `TestMinionDefaults_0076`
  (`acpserver/minion_0076_test.go:622`); `TestMinionRun_0089/panic_per_step` (`acpserver/miniontask_0089_test.go:448`, `:468`);
  `acpserver/stoppaths_0089_test.go`; `TestEveryKindReturnsAfterCancel_0087` (`mcpclient/stop_0087_z_test.go:144`); the branch
  `wip/0076-p7-pass1` with `agent/batch_0076_test.go`, `acpserver/minionp7_0076_test.go` and `acpserver/minionp7b_0076_test.go`; the
  pins `go 1.27.5`, acp-go-sdk2 `v1.38.0`, go-llmprovider-sdk `v1.35.2` (`go.mod`).
* **Moved.** (a) `Agent.backgroundOf` already carries the depth-1 half (`acpserver/minionbg.go:207` to `208`); P6's change there is the
  root's half, `a.offerMinions` out. (b) "spend reported to the node": the final spend is built (`minionTask.endNode`,
  `acpserver/miniontask.go:109` to `115`, BR47, BR50); P6 adds the running spend H9 counts. (c) `Agent.newRunTree`
  (`acpserver/minion.go:26` to `30`) passes no `Budget` or `Rolled`, which `TreeConfig` has had since P1 (`subagent/tree.go:93` to
  `94`, `:152` to `153`); P6 wires them there (BR137). (d) `Agent.minionTool` builds `subagent.Options` with no depth and no `CanNest`
  (`acpserver/minion.go:424` to `427`); `Options.CanNest` exists (`subagent/tool.go:30`) and the template reads it
  (`subagent/describe/minion.md:26`). (e) `TestMinionDepth2_0089` exists (`acpserver/miniondepth2_0089_test.go:22`, P5), where L7's
  and B16's wired legs belong, and is not in P6's Files (BR132). (f) `Agent.offerMinions` is set by two P5 test files the Files list
  lacks (BR132). (g) Three doc comments point at 0076's phases: `Agent.withMinionTool`'s and `offered`'s "until P12" and
  `Agent.minionTools`'s "Depth 2's removals are P7's" (`acpserver/minionsession.go:163`); each is this PLAN's P6, a docs row of P6.
* **Gone.** None. `minionSpend` is on the branch only, as "Reuse from the branch" says.
* **Settled by decided rows.** The MADR's section lists each case with its rows: start and completion order (A11); a member refused,
  failing, cancelled or panicking (A12, T13, BR78, BR126, B14, B30, BR117, BR125, BR127); the cap and the budget mid-batch (H5, A12,
  H3; A6, H9, R152); depth 2 under a close and at exit (L2, E8, B16, BR116, BR114, BR124, L6) and its stop order (0087 R106); queued
  children (L7, B2); a queued run's scope (0087 R105); the switch at runtime or reload (K5, `ReadSession`); K9's channel; a reconnect
  (0093 S27, S26, S49, S50, O9; DF1, W4); Windows (g6, g16); the tool's exposure (K5, X3).
* **Ruled, 2026-12-26.** BR132 to BR141 are decided (the MADR's rows quote each ruling); the MADR is `accepted`. The entry below is what was open when this pass ran.
* **Open, for the owner.** BR132 to BR141, each with three options, the recommended first: BR132 (P6's Files list), BR133 (a batch's
  boundary), BR134 (a repeat halt inside a batch), BR135 (the closing call answered with tool calls), BR136 (`Queued` leaving the
  call), BR137 (the budget's spend after a reconcile), BR138 (a depth-1's offer: switch and definition), BR139 (a project opting the
  user in), BR140 (files that already say `enabled: true`), BR141 (the description naming what is not built). The MADR is `proposed`
  until they are ruled.
* **Gates** on the clone with these edits: g10 with the same flags, exit 0, the same counts as before the edits (the MADR 95 of 130
  pass, 1 skipped, 34 `OTHER`; this PLAN 50 of 53 pass, 3 skipped), no `FAIL` line; `make check-records` exit 0 (its status check:
  `rows=168 fail=0 skipped=16`); `make markdownlint` exit 0 ("0 issues in 0 files"); run again with this line written, the same.

### P6, pass 1 (2026-12-26)

P6's first build pass, on the owner's word "proceed" (2026-12-26), over `3dd4c72` (`012acda`, then `b0c8bfa`, `ff68861` and the
BR132 to BR141 rulings at `3dd4c72`). It stopped at step 0, before any code, under "Rules for every phase": a `FAIL` line, a file the
scan names that the Files list lacks, and an exported name this PLAN does not name. Nothing is written but this entry and README's
0089 PLAN row; nothing is staged or committed. Scripts and logs are in `<scratch>/gobble-p6/` (`p1*`).

* **Re-ground at `3dd4c72`.** `012acda..3dd4c72` holds `b0c8bfa`, `ff68861` and `3dd4c72` (`677591e` is already an ancestor of
  `012acda`). Of the paths P6 cites, it changes one: `acpserver/minionclose_0089_test.go` (`ff68861`, L22's close-wait leg), whose
  `offerMinions` lines BR132 cites as `:2060` and `:2161` are now `:2067` and `:2168`; `:108` holds. Every symbol holds; line numbers
  are not re-grounded (Rules). The range's other paths (`.github/workflows/ci.yml`, `Makefile`, `internal/cli/release_test.go`,
  `internal/cli/selfupdate-release.json`, `scripts/check_installers.py`, `scripts/test_check_installers.py`, the 0089 and 0094
  records) are outside P6.
* **g10**, `--built P0,P1,P2,P3,P4,P5a,P5b,P5c,P5d --deleted-at 5cc4f77`, on a scratch clone of `3dd4c72`, go-shared's working tree
  at `6597b8c`: exit 0; the MADR 95 of 130 pass, 1 skipped, 34 `OTHER`; this PLAN 50 of 53 pass, 3 skipped; no `FAIL` line
  (`p1-step0.log`). The counts are the re-ground's.
* **The Files mode, `--phase P6`**, gopls v0.23.0, exit 1 on both scans.
  * First scan, 22 symbols with the struct types (`agent.Config`, `llm.Request`, `subagent.TreeConfig`, `subagentDefaults`) and
    `warningAt` (`p1-step0.log`): 96 files, 75 `FAIL` lines. 71 of them name files that only use a type P6 adds a field to, such as
    every user of `llm.Request` or `agent.Config`, whose code does not change.
  * Second scan, the 16 functions, methods and fields P6 changes (`p1-step0b.log`): 19 files, 3 `FAIL` lines:
    `acpserver/minionroll.go` (from `Agent.reconcileIn`), and `llm/provider/deferral_test.go` and `llm/provider/wire_test.go` (from
    `toRequest`, which both call; its signature does not change).
* **The stop: BR137 cannot be built inside P6's Files.** Its ruling adds each roll-up the reconcile writes to the root's tree "through
  one new tree method (a names-table row)". The reconcile is `Agent.reconcileIn` (`acpserver/minionroll.go:332`, its live roll-up at
  `:386`), and `acpserver/minionroll.go` is not in P6's Files. The tree is `subagent.Tree`, and `subagent/tree.go` is not in P6's
  Files; it has no method that adds to `rolled` after `NewRunTree` (`rolled` is set from `TreeConfig.Rolled` at `:152` and added to
  only by `Tree.End`, `:417` to `418`). The MADR's names table ("Names this record builds or deletes") has no row for the method.
  BR137's option (2) would need a tree method as well.
* **Two more, found by the same read**, for the same amendment:
  * `toRequest`'s two test callers (the second scan): read and unchanged, as BR10 and BR13 listed such files.
  * A2's and H12's wire: the fallback carries "`Queued` while waiting for a slot" on the parent's call (the MADR's "ACP projection"),
    but `progressUpdate` (`acpserver/prompt.go:153` to `155`) renders only `tool.Progress.Lines`, and `acpserver/prompt.go` is not
    in P6's Files.
* **Open, for the owner**, each with three options, the recommended first:
  * BR137's files. (1) **Amend P6's Files and the names table (recommended):** `subagent/tree.go` and `subagent/tree_0089_test.go`
    (one exported tree method that adds a spend to `rolled` under `Tree.mu`, a names-table row built in P6, its core leg and plant),
    and `acpserver/minionroll.go` (`Agent.reconcileIn` calls it for each live roll-up). Cost: one records pass; step 0 again.
    (2) Re-rule BR137 to its option (3), counted from the next load. Cost: a budget passable after a crash, recorded; no new file.
    (3) Move BR137 to P13 (resume) and build P6 without it. Cost: P6's table loses a row; the case stays unbuilt until P13.
  * `toRequest`'s test callers. (1) **List `llm/provider/deferral_test.go` and `llm/provider/wire_test.go` as read and unchanged
    in P6's Files (recommended).** Cost: record only. (2) Amend step 0 to scan a struct's new field's users, not the type's, and
    record the second scan's list as P6's. Cost: a Rules edit. (3) Neither. Cost: step 0 keeps failing.
  * `Queued` on the wire. (1) **Add `acpserver/prompt.go` to P6's Files; `progressUpdate` renders `Queued`; `progress_queued`
    asserts the wire (recommended).** Cost: one file. (2) The run writes a `Queued` line into `Lines` (`acpserver/minion.go`, in
    Files). Cost: display text held in the run's progress. (3) A2's leg asserts the in-process `tool.Progress` only. Cost: the wire
    unasserted, against "ACP projection".
* **Not run.** No code, test, plant or build gate: P6's red-first legs, its plants and g1 to g16 wait for the amendment. On a gate
  tree of `3dd4c72` with this entry and README's 0089 PLAN row (`records_gates.py`, `p1gates/`): g10 with the flags above, exit 0,
  the same counts; `make check-records` exit 0 (`rows=168 fail=0 skipped=16`); `make markdownlint` exit 0 ("0 issues in 0 files").
* **Passes.** It wrote no code. P2's and P3's first attempts, which also stopped at step 0 before any code, were not counted as
  build passes.

### P6, deviation: Owner rulings on pass 1's step 0 (2026-12-26)

Found by pass 1's step 0 (above): BR137's reconcile and tree outside P6's Files with no tree method to add to `rolled`; `toRequest`'s
two test callers outside the Files; `Queued`'s wire rendering (`acpserver/prompt.go`) outside the Files. The owner ruled each, the
recommended option, quoted:

1. **"Add the 3 files + a names row (Recommended)"** (BR137). Files gain `subagent/tree.go`, `subagent/tree_0089_test.go` and
   `acpserver/minionroll.go`. The MADR's names table gains `Tree.AddRolled` (`subagent`, P6), which adds a reconciled roll-up's spend
   to `rolled` under `Tree.mu` after the tree is made (`rolled` set at `subagent/tree.go:152`, added to only by `Tree.End` at `:417`
   to `418`); `Agent.reconcileIn` (`acpserver/minionroll.go:332`) calls it beside its live roll-up (`:386`). BR137's table row gains
   `TestTreeAPI_0089/add_rolled` and PLBR137b.
2. **"List them as read, unchanged (Recommended)"**. `llm/provider/deferral_test.go` and `llm/provider/wire_test.go` join the Files
   as read and unchanged.
3. **"Add prompt.go to P6 (Recommended)"**. `acpserver/prompt.go` joins the Files: `progressUpdate` (`:153` to `155`) renders
   `Queued`, and `progress_queued` asserts it on the wire.

Records changed: P6's Files (its last bullet), BR137's table row and P6's head note here; the MADR's head note, names table and its
note, BR132's, BR137's, A2's and H12's dated notes, and the note "Owner rulings (2026-12-26, P6 pass 1 step 0)" after BR141. Step 0
runs again in pass 2.

### P6, pass 2 (2026-12-26)

P6's second attempt, over `3dd4c72` with the deviation above in the tree. It stopped at step 0 again, before any code, under "Rules
for every phase": the first Files scan still prints `FAIL` lines for files neither ruling lists. Nothing is written but the records
amendment above, this entry and README's two 0089 rows; nothing is staged or committed. Script and log: `<scratch>/gobble-p6/`
(`p2_step0.py`, `p2-step0.log`), on a scratch clone of `3dd4c72` with the tree's two 0089 records copied in.

* **Cites re-read at `3dd4c72`.** `subagent/tree.go:152` (`rolled: c.Rolled`) and `:417` to `418` (`Tree.End`'s two additions);
  `acpserver/minionroll.go:332` (`Agent.reconcileIn`) and `:386` (its `writeRollUp` for a live target); `acpserver/prompt.go:153`
  to `155` (`progressUpdate`, `p.Lines` only). All hold.
* **g10**, `--built P0,P1,P2,P3,P4,P5a,P5b,P5c,P5d --deleted-at 5cc4f77`, go-shared's working tree at `6597b8c`: exit 0; the MADR
  95 of 130 pass, 1 skipped, 34 `OTHER`; this PLAN 50 of 53 pass, 3 skipped; no `FAIL` line. `Tree.AddRolled` is a P6 name, skipped
  until P6 is built.
* **The Files mode, `--phase P6`**, gopls v0.23.0, pass 1's two symbol lists unchanged:
  * Second scan (16 functions, methods and fields): 19 files, **exit 0**, "0 not in P6's Files list". The three files it failed on
    in pass 1 (`acpserver/minionroll.go`, `llm/provider/deferral_test.go`, `llm/provider/wire_test.go`) are listed now.
  * First scan (22 symbols, with the struct types and `warningAt`): 96 files, **exit 1**, 70 `FAIL` lines, pass 1's 75 less the five
    files now listed (`acpserver/minionroll.go`, `subagent/tree.go`, `subagent/tree_0089_test.go`, `llm/provider/deferral_test.go`,
    `llm/provider/wire_test.go`). By source: 55 from `llm/llm.go:Request` and 12 from `agent/agent.go:Config` (files that use a type
    P6 adds a field to, `Request.ToolChoice` and `Config.MaxToolCalls`, and whose code does not change); one each from
    `acpserver/subagentdefaults_gen.go:subagentDefaults` (`acpserver/config.go`, which reads the regenerated defaults),
    `internal/config/diag.go:warningAt` (`internal/config/resolve.go`, a caller) and `subagent/tree.go:TreeConfig`
    (`subagent/budget_0089_test.go`, a user; P6 does not change `TreeConfig`). The list is in `p2-step0.log`.
* **The stop.** The owner's rulings list the four files and the two `toRequest` callers; none covers the first scan's type users,
  which pass 1 recorded but did not put to the owner. Step 0's rule ("a file the scan names that the Files list lacks ... stops the
  phase before any code") and this pass's brief ("If anything else fails, stop") stop it.
* **Open, for the owner**, three options, the recommended first:
  1. **List the 70 as read and unchanged in P6's Files (recommended)**, by path (C85), as BR10, BR13 and the `toRequest` ruling did;
     a change to any in P6 is a stop. Cost: one records edit of 70 paths; step 0 then passes and the build starts.
  2. Amend Rules step 0: a struct a phase adds a field to is scanned by the new field (no users yet), not by the type, and a symbol a
     phase only reads (`TreeConfig`, `warningAt`) is not scanned; the second scan's list stands as P6's. Cost: a Rules edit that binds
     P7 to P14's step 0 as well.
  3. A dated deviation for P6 alone: its step 0 is the second scan; the Rules stay. Cost: the same question returns at any later phase
     that adds a field to a widely used type.
* **Not run.** No code, test, plant or build gate (g1 to g6, g8, g11 to g16 wait for the owner's ruling). Run on this macOS machine
  over the amended records: `make check-records` exit 0 (`rows=170 fail=0 skipped=16`); `make markdownlint` exit 0 ("0 issues in 0
  files"); g7's record lint, the two 0089 records linted on scratch copies with the record excludes removed against their `HEAD`
  copies, no new finding (the MADR 0 and 0, this PLAN 4 and 4); g10 again over the final records, exit 0, the counts above.
* **Passes.** It wrote no code; as pass 1, it is not counted as a build pass.

### P6, deviation: Owner ruling on pass 2's step 0 (2026-12-26)

Found by pass 2's step 0 (above): the first Files scan named 70 files no ruling listed, each a user of a type or a reader of a symbol P6 touches, whose code P6 does not change. The owner ruled the recommended option, quoted: **"List the 70 as read, unchanged (Recommended)"**. P6's Files gain a last bullet listing the 70 by path, as read and unchanged, taken from `p2-step0.log`: 55 from `llm/llm.go:Request`, 12 from `agent/agent.go:Config`, and `acpserver/config.go` (from `acpserver/subagentdefaults_gen.go:subagentDefaults`), `internal/config/resolve.go` (from `internal/config/diag.go:warningAt`) and `subagent/budget_0089_test.go` (from `subagent/tree.go:TreeConfig`). A change to any of them in P6 is a stop. Rules step 0 is unchanged. Records changed: P6's head note and Files (its last bullet), this entry; the MADR's head note and its note "Owner rulings (2026-12-26, P6 pass 2 step 0)" after BR141. Step 0 runs again in pass 3.

### P6, pass 3 (2026-12-26)

P6's third attempt and its first build pass, over `3dd4c72` with the records in the tree. Passes 1 and 2 stopped at step 0 before
any code and are not counted as build passes. This pass recorded the owner's ruling on pass 2's step 0 (the deviation entry
above), passed step 0, wrote code, and stopped at a "Stops" item: an existing test outside P6's Files needs a change no row names.
Nothing is staged or committed. Scripts and logs: `<scratch>/gobble-p6/` (`p3*`).

* **Records first.** The ruling **"List the 70 as read, unchanged (Recommended)"** went in as the deviation entry above, P6's head
  note and its last Files bullet (the 70 paths from `p2-step0.log`: 55 from `llm/llm.go:Request`, 12 from `agent/agent.go:Config`,
  and `acpserver/config.go`, `internal/config/resolve.go`, `subagent/budget_0089_test.go`), and the MADR's head note and "Owner
  rulings (2026-12-26, P6 pass 2 step 0)" note.
* **Step 0**, on a scratch clone of `3dd4c72` with the tree's two 0089 records (`p3_step0.py`, `p3-step0.log`), go-shared's working
  tree at `6597b8c`, gopls v0.23.0:
  * g10, `--built P0,P1,P2,P3,P4,P5a,P5b,P5c,P5d --deleted-at 5cc4f77`: exit 0; the MADR 95 of 130 pass, 1 skipped, 34 `OTHER`; this
    PLAN 50 of 53 pass, 3 skipped; no `FAIL` line.
  * First Files scan (pass 1's 22 symbols): "96 files from 22 symbols, 0 not in P6's Files list", exit 0.
  * Second Files scan (pass 1's 16 symbols): "19 files from 16 symbols, 0 not in P6's Files list", exit 0.
* **Built, on this macOS machine, each package's tests green with `go test -count=1`:**
  * `llm/llm.go` `Request.ToolChoice` (a string: "none", or empty); `llm/provider/provider.go` maps "none" to
    `llmprovider.ToolChoiceNone`. `llm/provider/toolchoice_0089_test.go` `TestToolChoice_0089` (claude, openai, gemini, grok,
    kilo): with "none" each body declares the tools with a tool choice of none, or declares no tools; without it, the tools and no
    none.
  * `tool/tool.go` `Starter`, as the MADR's "Packages and types" gives it; its doc adds that Start's error is a refused start whose
    text is the call's result (A12).
  * `agent/agent.go`: `Config.MaxToolCalls`; `turn.runTools` runs consecutive `Starter` calls as one batch (`runBatch`: each call's
    limit, repeated-call question, start, permission, ToolRun and `Start` on the loop goroutine in call order; then `join`, one
    goroutine per wait, each ToolEnd yielded on the loop goroutine as its wait returns, results in call order), any other call
    alone (`runOne`), closing the batch (BR133); a refused start's result is its refusal (A12); a refused repeat question ends Phase A
    and joins the started calls (BR134, `askRepeat`); a consumer stop halts each started call whose wait has not returned, once,
    then joins, cancelling no wait's context (T6); `overCap` refuses each call past the limit with R90's text; `closeAtCap` waits
    for the Background with no model call, then one closing call with its tools declared and `ToolChoice` "none", ending
    `StopMaxTurnRequests` also when it fails (H3, logged) and with any tool calls of its reply dropped and counted in one log line
    (BR135). `agent/batch_0089_test.go`: `TestBatch_0089/starts_in_order`, `…/waits_together` (a barrier in a synctest bubble),
    `…/results_in_call_order`, `…/one_refused`, `…/other_call_closes_batch`, `…/repeat_refused_joins_started`, `…/consumer_stops`;
    `TestToolCallCap_0089/refused_text`, `…/waits_for_its_minions`, `…/closing_call_tools_declared`, `…/closing_call_fails`,
    `…/closing_reply_tool_calls_dropped`.
  * `subagent/tool.go`: the minion tool implements `Starter` (`callTool.Start`, through Run's own path with an unexported slot in
    the context: a foreground run's wait, `runForeground`, returned unrun; a background run's result or a refusal from a wait that
    returns it at once; a run that started is always waited for). Its own halt does nothing, since `Run.Cancel` is inert (BR95);
    the halt of a foreground run, `Tree.Stop(r, CauseHalt)`, is to come from acpserver's `offered` tool through its runner
    (`minionTask.Start`), with no new exported name. `subagent/describe/minion.md` and both goldens: "tool calls a minion".
  * `subagent/tree.go` `Tree.AddRolled`; `subagent/tree_0089_test.go` `TestTreeAPI_0089/add_rolled`.
  * `internal/config/keys.go` (`subagents.enabled`'s default `boolFalse`; each K9 key's doc says "Not built yet"),
    `internal/config/settings.yaml` (the block's `enabled: false`; which keys are not built; an existing `true` now offers the
    tool, BR140), `internal/config/testdata/settings.schema.json` (`go run ./internal/config/genschema`),
    `acpserver/subagentdefaults_gen.go` (`go run ./internal/config/genminion`: `Enabled: false`). `internal/cli/settings.go`
    `warnUnbuilt`: a K9 key whose resolved value is not its default is reported once per process, naming the key and its file.
    Tests: `internal/config/minionsettings_0089_test.go` `TestSubagentSettings_0089/project_can_opt_in` (BR139), `…/default_off`
    (K5), `…/unbuilt_keys_marked` (K9); `internal/cli/minionsettings_0076_test.go` `TestSubagentSettings_0089/unbuilt_key_warns_once`,
    `…/default_silent` (K9, H4), and its `defaultSubagents` pin `Enabled: false`; `internal/config/minionsettings_0076_test.go`'s
    default pin `false`.
* **The stop.** With the default flipped (K5), `internal/config/render_test.go` `TestRenderDocument` fails: its expected rendering
  of the defaults holds `subagents:` `enabled: true`. The file is not in P6's Files and no row names it ("Stops": a file outside
  Files; an existing test needing a change no row names). In the same runs, `acpserver/minion_0076_test.go`
  `TestMinionDefaults_0076/settings_nil` and `acpserver/settings_test.go` `TestNilSettingsIsToday` also fail on the flip; both
  files are in P6's Files and wait for the acpserver step. `go test -count=1` on this macOS machine: `./internal/config/` exit 1
  (`TestRenderDocument` alone), `./internal/cli/` exit 0, `./acpserver/` exit 1 (those two alone), `./agent/ ./tool/
  ./llm/...` exit 0, `./subagent/` exit 0. On the Linux machine, `run-on-host --host <linux-host> --with-git -- go test -count=1` over
  every package but `mcpclient` (`p3_suite.py`, `p3-suite-linux.log`): exit 1, the same three failures and no other, so at this
  state `internal/config/render_test.go` is the one file outside Files the flip reaches. `mcpclient` was left out of the run, as
  the brief directs (its 0087 test is another stream's); no hang was seen.
* **A choice the PLAN left to step 0, recorded.** K9's warning is in `internal/cli/settings.go`, the PLAN's first named place:
  the config package's per-key diagnostics come from `internal/config/merge.go` (out, BR139 as ruled) and
  `internal/config/resolve.go` (read and unchanged), so `internal/config/diag.go` cannot carry it. Its two warning legs are
  therefore in `internal/cli/minionsettings_0076_test.go` (in Files), not in `internal/config/minionsettings_0089_test.go`, which
  BR132 names for K9's and BR139's legs; that file holds BR139's leg and K9's template leg.
* **Open, for the owner**, three options each, the recommended first:
  1. `internal/config/render_test.go`. (1) **Add it to P6's Files: its expected document's `enabled: true` becomes `false`, K5's
     default, nothing else (recommended).** Cost: a records edit; one line of a test; the suite run above shows no other file
     outside Files at this state. (2) The same, plus a records pass that searches every test for anything the acpserver step's
     deletion of `Agent.offerMinions` and the offer's change reach outside Files, before the build resumes. Cost: one more
     records pass; the grep for `offerMinions` already finds only Files' entries. (3) Move the default's flip to P14 with the
     opt-in, re-ruling K5. Cost: reverses the owner's K5 ruling; from P6 the tool is offered by default.
     Doing nothing: P6 cannot pass its suite gate, since K5's default and the test disagree.
  2. K9's warning legs. (1) **Accept them in `internal/cli/minionsettings_0076_test.go`, a dated note on BR132 and K9 (recommended).**
     Cost: record only. (2) A new `internal/cli/minionsettings_0089_test.go` for them, added to Files. Cost: one file; a records
     edit. (3) Add `internal/config/merge.go` to Files and emit the warning there with its legs in `internal/config`. Cost: a
     production change BR139's ruling kept out of P6. Doing nothing: the legs stand where BR132 does not name them.
* **Not run.** The acpserver step (`Agent.offerMinions` deleted, the offer by `subagents.enabled` with BR138's depth-1 rule,
  `canNest`, `maxToolCallsOf` and `MaxToolCalls` into a minion's `agent.Config`, `newRunTree`'s `Budget` and `Rolled`,
  `Agent.reconcileIn` calling `Tree.AddRolled`, the running spend, `Queued` through `progressUpdate`, the foreground halt, the
  fixtures that set `offerMinions`) and its legs (K5, A2, BR136, A5, BR138, A6, BR137's `reconciled_counted`, T6's
  `minion_halts_its_batch`, T14's `cascade_depth2` and `halt`, B30's leg, L7, DF1 and W4); every plant (g11); g2 to g6, g8, g13,
  g15, g16; the docs rows. A red run at the base was not taken for the new names' legs: their red comes from their plants, not yet
  run. TestToolChoice_0089 was not yet seen to fail with the mapping removed.
* **State left in the tree for the next pass**, uncommitted: the files above, compiling (`go build ./...` exit 0, `go vet` on the
  changed packages exit 0). The stop's one failing test is the expected effect of K5 on a file outside Files.
* **Passes.** This is P6's first build pass.

### P6, deviation: Owner rulings on pass 3's stop (2026-12-26)

Found by pass 3 (above): K5's flip breaks `internal/config/render_test.go` `TestRenderDocument`, outside P6's Files; and K9's
warning legs stand in `internal/cli/minionsettings_0076_test.go`, not where BR132 names them. The owner ruled, each quoted:

1. **"Add it + sweep for others"**. `internal/config/render_test.go` joins P6's Files; its expected document's `subagents.enabled: true` becomes `false`
   (K5). Then a records pass for anything else the acpserver step (not built at pass 3) reaches outside the Files: test pins,
   goldens, fixtures, and callers of what P6 changes or deletes (`offerMinions`'s removal; the BR138 offer; the halt as
   `Tree.Stop(r, CauseHalt)` passed through the offered tool and `minionTask.Start` with an unexported context slot; `Queued`
   in `acpserver/prompt.go`; `Tree.AddRolled` in `Agent.reconcileIn`; the budget and the rolled spend).
2. **"Accept with a dated note (Recommended)"**. K9's warning is in `internal/cli/settings.go`; its legs are in `internal/cli/minionsettings_0076_test.go`, already
   in Files. BR132 and K9 carry dated notes in the MADR.

**The sweep** (pass 4, records first; scripts and logs `<scratch>/gobble-p6/p4*`), on a scratch clone of `3dd4c72` holding
the tree's pass 3 state with the acpserver step sketched (the offer, `canNest`, `maxToolCallsOf`, `offered.Start` and its halt
slot, `Queued` through `progressUpdate`, `newRunTree`'s `Budget` and `Rolled`, the running spend, `Agent.reconcileIn`'s
`Tree.AddRolled`) and the tests' `offerMinions` lines removed:

* The compiler, `go vet ./acpserver/` with `offerMinions` deleted: nine uses, each in a file the Files list holds
  (`acpserver/clientexit_0089_test.go`, `acpserver/export_test.go`, `acpserver/minionask_0076_test.go`,
  `acpserver/minionbg_0076_test.go`, `acpserver/minionclose_0089_test.go` three times, `acpserver/minionrun_0076_test.go`,
  `acpserver/stoppaths_0089_test.go`), plus `OfferMinions`'s one call in `acpserver/waitingturn_0076_test.go` (listed). Each
  fixture already sets `subagents.enabled: true` through its settings, so the line goes and every assertion stays.
  `CGO_ENABLED=0` vet for windows and linux: exit 0.
* Step 0's Files mode (`p4_sweep.py`, `p4-sweep.log`) over 23 symbols the step changes or calls: "31 files from 23 symbols, 10
  not in P6's Files list", exit 1. The ten: `acpserver/minionbg2_0076_test.go`, `acpserver/minionbg5_0076_test.go`, `acpserver/minionbg6_0076_test.go`, `acpserver/minionbg7_0076_test.go`, `acpserver/minioncanceltree_0089_test.go`, `acpserver/minioncanceltree_0089_windows_test.go`, `acpserver/minionmcpstop_0089_test.go`, `acpserver/minionreconcile_0089_test.go`, `acpserver/miniontree_0089_test.go` (from `minionTask.Start`) and `acpserver/turn_0089_test.go` (from
  `Agent.runTurn`), each a caller whose code does not change.
* `go test -count=1 ./...` on the Linux machine (`p4_suite.py`, `p4-sketch-suite-linux.log`), every package, `mcpclient`
  included (it passed, no hang): exit 1, two failures, both in `acpserver/minionrun_0076_test.go` (in Files):
  `TestMinionTool_0076/no_tools` (R13: with no tool left but the kept `minion` name, the depth-1 started) and
  `TestMinionBackground_0076/foreground` (its R341 assertion that a depth-1 is never offered `minion`). No other package
  failed, `internal/config` included once `render_test.go`'s pin was flipped.
* `TestMinionQueued_0089`, which A2's and BR136's legs extend, is declared in `acpserver/minionqueued_0089_test.go` (its doc
  comment: "A2's progress leg is P6's"), outside the Files.

**Resolved inside the rows, no decision needed.** R13 stands: a set whose only tool is the kept `minion` name is R13's
refusal, as an empty one (`Agent.minionTools`), so `TestMinionTool_0076/no_tools` passes unchanged. A5 and BR138 retire R341's
roots-only offer: `TestMinionBackground_0076/foreground` asserts the depth-1 is offered `minion` at `maxDepth` 2, its tag
`[R341,A5]`.

**Files added** (P6's last Files bullet): `internal/config/render_test.go` (the ruling); `acpserver/minionqueued_0089_test.go`
(it declares A2's and BR136's test); read and unchanged, the ten above. **No stop:** the sweep found no file whose change needs a
design decision no row covers. Records changed: P6's head note and Files (its last bullet), this entry; the MADR's head note,
K9's and BR132's dated notes, and its note "Owner rulings (2026-12-26, P6 pass 3's stop)" after BR141.

### P6, pass 4 (2026-12-26)

P6's fourth attempt and its second build pass (passes 1 and 2 stopped at step 0 before any code; pass 3 was the first build
pass). Over `3dd4c72` with pass 3's code uncommitted in the tree. It recorded the owner's rulings on pass 3's stop and the
sweep they ordered (the deviation entry above), then built the acpserver step. Nothing is staged or committed. Scripts and logs:
`<scratch>/gobble-p6/` (`p4*`, `mk_plants_p6.py`, `plants-p6*`).

* **Records first.** The rulings **"Add it + sweep for others"** and **"Accept with a dated note (Recommended)"**, verbatim, in
  the deviation entry above, P6's head note and last Files bullet, and the MADR's head note, K9's and BR132's dated notes and its
  note "Owner rulings (2026-12-26, P6 pass 3's stop)". The sweep found no file whose change needs a decision no row covers.
* **Red at the base** (`p4_legs.py`, `p4-red.log`), the new legs over the tree's pass 3 production with its test switch still
  set, each leg alone with a 60 s backstop: 17 of 25 not passing. On their assertions: `offered_below_limit`,
  `withheld_at_limit`, `root_switch_governs`, the four budget legs, the three `TestMinionQueued_0089` legs, `cascade_depth2`,
  `halt`, `TestMinionDefaults_0076/settings_nil`, `TestNilSettingsIsToday`, `TestRenderDocument`; hanging (no batches at the
  base): `halt_order`, `minion_halts_its_batch`. Passing at the base, their red taken from their plants: `default_off` (pass 3
  had flipped the default), `enabled_offers`, `definition_withholds`, `mcp_state_changes_mid_batch`, `queued_children_cancelled`
  and `at_ending_entry_with_live_child` (depth 2 started directly, as P5's legs do), and the two R13 and R341 guards.
* **Built (the acpserver step).** `Agent.offerMinions` and `OfferMinions` deleted; the offer is `Agent.offersMinions`: a root's
  `subagents.enabled`, read at its start (K5, X3), and a depth-1's `canNest`, its root's switch and its definition's kept
  `minion` name (A5, H10, BR138); `Agent.minionTools` keeps the name for the definition's filter when the parent is a root
  that offers it at `maxDepth` 2, and a set whose only tool is `minion` is R13's refusal; `Agent.minionTool` passes `Depth` and
  `CanNest`; `Agent.backgroundOf` reads the offer; `maxToolCallsOf` gives a minion's `agent.Config.MaxToolCalls` (H5);
  `Agent.newRunTree` passes `Budget` (the root's `subagents.budget`) and `Rolled` (`rolledSpend`, the roll-ups in the root's file
  at its open; A6, BR4); `Agent.noteRunningSpend` reports a running minion's spend after each reply (A6, H9);
  `Agent.reconcileIn` calls `Tree.AddRolled` on a root's tree for each live roll-up (BR137); `minionTask.waitSlot` sends
  `Queued` while the run waits for its slot and a progress without it once the slot comes (A2, H12, BR136), and
  `progressUpdate` renders it as the line `Queued` (A2's note); `offered` is a `tool.Starter` whose halt, through an
  unexported context slot `minionTask.Start` fills for a foreground run, is `Tree.Stop(r, CauseHalt)` and then the binding's
  cancel, `minionConn.cancelStopped` (T6, MR14, B12). The tests' `offerMinions` lines removed in the nine fixtures the sweep
  named, every assertion kept; `TestMinionDefaults_0076/settings_nil` and `TestNilSettingsIsToday` pin `Enabled: false`;
  `TestRenderDocument` pins `enabled: false`; `TestMinionBackground_0076/foreground`'s assertion restated by A5.
* **Legs** (all green on this macOS machine, `p4-green2.log`, 25 of 25): `TestMinionOffered_0089/default_off`,
  `…/enabled_offers` (K5, BR140); `TestMinionDepth_0089/offered_below_limit`, `…/withheld_at_limit` (A5, H10),
  `…/definition_withholds`, `…/root_switch_governs` (BR138); `TestMinionBudget_0089/refuses_new`, `…/running_finish`,
  `…/unpriced_counted` (A6, H9), `…/reconciled_counted` (BR137); `TestMinionQueued_0089/progress_queued` (A2, H12),
  `…/slot_granted_leaves_queued`, `…/queued_cancelled_ends` (BR136); `TestBatch_0089/consumer_stops/halt_order`,
  `…/minion_halts_its_batch` (T6, DF5, MR14); `TestBatch_0089/mcp_state_changes_mid_batch` with `phase_a_on_loop_goroutine`
  and `failure_made_visible_in_batch` (DF1, W4); `TestStopPaths_0089/cascade_depth2`, `…/halt` (T14, MR14);
  `TestMinionRun_0089/panic_per_step/at_ending_entry_with_live_child` (B30, MR15; the hook at that point is
  `beforeMinionEnd`, BR37, at Ending's entry after the move that freezes the signal and before the join, the place B30 names
  `atEnding`); `TestMinionDepth2_0089/queued_children_cancelled` (L7, B2). Pass 3's agent, provider, subagent, config and cli
  legs stay green (`go test -count=1` of `./agent/ ./llm/provider/ ./subagent/ ./internal/config/ ./internal/cli/ ./tool/`, each
  `ok`).
* **Dated deviations (2026-12-26), each inside a decided row, no row's outcome changed:**
  1. T6's consumer stop did not reach a batch: `Agent.runTurn` settled the turn (T3's hold, which waits for the background runs)
     inside the loop body on a failed append, so the batch's halt waited behind that hold. It now leaves the loop on the failed
     append, so the agent's join halts and joins the started calls, and settles after the loop (`acpserver/agent.go`).
  2. The halt closes the signals with `Tree.Stop` and then cancels the runs' prompts through the binding
     (`minionConn.cancelStopped`), as `joinChildren` does; `Tree.Stop` alone cancels only the node's context.
  3. R13 with BR138's kept name: a minion whose only tool would be `minion` is refused "the minion would run with no tools", so
     `TestMinionTool_0076/no_tools` holds unchanged.
  4. A window in pass 3's own test, found by g4's repeats on the Linux machine: `TestBatch_0089/consumer_stops` (agent)
     returned a wait as soon as its own call was halted, so a second halt could see the first wait returned ("[T6] [c1] had
     returned before the halt"). Each wait now returns once every started call is halted, so the assertion reads the order T6
     states; `-race -count=200` with `GOMAXPROCS=2` green on this macOS machine. Under the PLAN's "Concurrency windows" rule.
  5. Lint, fixed without a suppression: pass 3's `TestBatch_0089` (agent) split into one function per leg (gocognit), its cap
     helper's results reordered (ST1008); `agent/agent.go`'s unchecked `tool.Starter` assertion, two `WarnContext` calls and an
     init clause; a constant error in `offered.Start` (perfsprint); two loops in tests modernized.
  6. DF1's leg could not catch PLDF1 as first written: the race detector saw no race, the parallel starts' accesses to the
     root's MCP state being ordered by `Agent.mu`. Its first sub-test, `phase_a_on_loop_goroutine`, now holds the batch's first
     admission at the tree's hook `afterAdmit` in a `testing/synctest` bubble and asserts no other call of the batch is
     admitted meanwhile; a version that held the spawn append instead hung, since a second start waits there on the log's lock,
     which a bubble does not count as durably blocked. W4's assertion is its second sub-test, `failure_made_visible_in_batch`.
     The T6 legs' fixture `heldMinions` was also made safe before a minion's claim (a let before the claim releases it at the
     claim), after `halt_order` and `minion_halts_its_batch` hung on a let that came before it.
* **Plants** (`plants-p6-final.log`, go-shared `plant.py`, each on a scratch clone): 27 of 27 caught, each by its row's test: 26 in the full run over the final tree (`plants-p6-final.log`, "plants: 27 run, 26 caught, 1 not caught") and PLDF1 once its leg's first sub-test was rewritten (`plants-p6-df1.log`, "1 run, 1 caught"). PLK5a, PLK9, PLA2, PLA5 (the offer and the kept name both ignoring `maxDepth`), PLA6, PLA11a, PLA11b, PLA12, PLH5, PLH3, PLT6 (the halt removed: `halt_order` hangs, caught at `go test`'s timeout), PLT6b, PLT14k, PLT14l, PLB30b (caught at the test's own bound for a defect: the child never ends), PLL7, PLDF1, PLBR133, PLBR134, PLBR135, PLBR136, PLBR137, PLBR137b, PLBR138, PLBR139, PLTC (`TestToolChoice_0089` with the mapping to `llmprovider.ToolChoiceNone` removed), and 0087's PL15 (the loop leaving a call at a deadline of its own) on `TestEveryKindReturnsAfterCancel_0087`, which stays green. A first full run (`plants-p6.log`) left four not caught, each re-aimed at its row's leg, not the leg loosened: PLA5 (BR138's kept name still withheld the tool at `maxDepth` 1), PLA11a (its start waited for its goroutine, so nothing changed), PLA12 (the rest of the batch started as a second batch) and PLDF1 (see deviation 6).
* **Gates.**
  * Pre-add (g2): `make pre-add-check` over the 37 changed Go files, through `run-heavy` on this macOS machine: exit 0, "37
    file(s) clean (gofmt, golangci-lint, govulncheck)".
  * `go vet ./...` and golangci-lint (the repository's config) with `CGO_ENABLED=0` for linux, darwin and windows: each exit
    0, "0 issues."; `go mod tidy -diff` for the module and for `acpext`: exit 0 each.
  * g1, this macOS machine: the 25 legs above, exit 0; `go test -count=1` of `./agent/ ./llm/provider/ ./subagent/
    ./internal/config/ ./internal/cli/ ./tool/`, each `ok`.
  * g4: `GOMAXPROCS=2 go test -race -count=50` over P6's goroutine and timer legs in five groups (`p4_repeats.py`): the Linux
    machine, exit 0 for each group (the first run's agent group failed on deviation 4's window, then green); this macOS
    machine, exit 0 for each group; the rewritten DF1 sub-test alone: the Linux machine exit 0, this macOS machine exit
    0. `make race`: the Linux machine exit 0 (45 packages `ok`, `mcpclient` included, no hang); this macOS machine
    exit 2 on its first run, one failure outside P6, `llm/provider` `TestSignInGrokBrowser` ("the paste prompt was read 0 times
    in 5.387583ms, want once, given up", `signin_test.go:260`; P6 does not reach the sign-in path; `-race -count=20` of it
    alone green), and exit 0 on its second.
  * g16, the Windows laptop: `go test -count=1 ./...` exit 0 (44 packages `ok`, `mcpclient` included, no hang), over the tree
    before the DF1 sub-test's rewrite; `go test -count=1 -run ^TestBatch_0089$ ./acpserver/` after it, exit 0. The
    first copy to the laptop failed (scp exit 255, nothing ran); the second ran.
  * g7, over the final records: `make check-records` exit 0 (`rows=172 fail=0 skipped=16`); `make markdownlint` exit 0 ("0
    issues in 0 files"); the two 0089 records linted on scratch copies with the record excludes removed, against their `HEAD`
    copies: no new finding (the MADR 0 and 0, this PLAN 4 and 4). g10 run again over them: exit 0, the counts below. g8: exit 1 on two hits, both this PLAN's placeholder
    `/home/user/project` (its lines 1263 and 3413), present at `3dd4c72`; no hit in a file this pass wrote otherwise.
  * g10, on a gate clone of the tree (`p4_step0.py`, `p4-step0.log`), `--built P0,P1,P2,P3,P4,P5a,P5b,P5c,P5d --deleted-at
    5cc4f77`: exit 0; the MADR 96 of 131 pass, 1 skipped, 34 `OTHER`; this PLAN 55 of 61 pass, 6 skipped. Step 0's Files mode:
    pass 1's two lists, "95 files from 22 symbols" and "12 files from 16 symbols", each "0 not in P6's Files list", each exit
    1 on one `FAIL` line, `Agent.offerMinions` no longer declared (this pass deleted it, K5); the sweep's list, "33 files from
    23 symbols, 0 not in P6's Files list", exit 0.
  * g13: `make archtest` exit 0; `make check-acpext-deps` exit 0. `make check-installers`: its unit tests `ok`; its self-test
    exits 2, "the staged set has no SHA256SUMS" (it needs a staged release, `RELEASE_DIR`; not in preflight; P6 does not touch
    the installers).
* **Follow-ups (outside the rows' tests):**
  * T6's report sentence for a halted run, "Stopped because the parent's turn ended with an error.", is not built: a halted
    run's result enters no message (its parent's turn ends on its error, its consumer stopped), so no leg can read it, and
    building it needs `subagent/report.go`, outside P6's Files. The halted runs end `cancelled`, as T6 states.
  * The budget at depth 2 counts a child twice: `Tree.End` adds the child's spend to `rolled`, and its depth-1 parent's
    roll-up, which holds its children's (0076 R68), adds it again at the parent's end (and in its running spend). No P6 leg
    reaches it.
  * `TestMinionBackground_0076/foreground` waits for the minion's request with a 5 s wall-clock loop (as built before P6).
  * g8's two hits are this PLAN's placeholders `/home/user/project` (lines 1263 and 3413), there at `3dd4c72`.
  * Docs: `README.md` — fixed (settings: `subagents.enabled` defaults to `false`, an existing `true` now offers minions, the
    unbuilt keys reported); `docs/architecture.md` — fixed (`agent`'s batches and tool-call limit, `tool.Starter`); the settings
    template — fixed in pass 3; release notes — open: the tree has no release-notes file; BR140's sentence goes in the release
    body at the tag.
* **Not run:** g15 (`code-reviewer` on the staged diff: nothing is staged, and this pass spawns no agent); g5, g6, g9 (the
  coordinator's before a push).
* **Passes.** This is P6's second build pass.

### P6, deviation: the code review of pass 4 and the owner's ruling on T6's sentence (2026-12-26)

Found by the code review of pass 4 (FIX REQUIRED): one Critical finding, confidence 95, against A6 and BR4. At depth 2 the budget counts a child's spend twice. When a depth-2 child ends, `Tree.End` adds its spend to `rolled` (`subagent/tree.go:433`); its roll-up is also written into its depth-1 parent's file as a usage entry (`acpserver/minionroll.go:157`, `Type: session.TypeUsage, Kind: usageKindMinion`, through `writeRollUpThen` from `acpserver/miniontask.go:307`), and the parent's roll-up sums it again (`acpserver/commands.go:219` through `acpserver/minionroll.go:139` to `141`), as does the parent's running spend (`Agent.noteRunningSpend`, `acpserver/miniontask.go:149` to `170`). A reload's `rolledSpend` (`acpserver/minion.go:45`) reads the root's file alone and counts it once, so the totals disagree. One Minor finding: `agent/batch_0089_test.go:350`, `if len(returnedAtHalt) > 0`, can never fire, since each wait blocks on both halt channels (`:329` to `331`). The review's open question: does `Tree.AddRolled` (`acpserver/minionroll.go:390`), which runs even when `writeRollUp` failed and only logged, count twice when the reconcile runs again in the same process? The follow-up pass 4 left: T6's sentence for a halted run is not built.

The owner, quoted:

1. **"Authorize the third pass (Recommended)"**: P6's third build pass, this one (pass 5), fixes the double count, answers the open question, and drops the dead assertion. There is no fourth pass: any stop goes to the owner.
2. **"Add report.go, build it now"**: `subagent/report.go` joins P6's Files; a halted run's report carries "Stopped because the parent's turn ended with an error."; a test observes the text, its seam named; a plant.

**Decided inside the rows (the MADR's dated notes on A6, BR4, BR137 and T6).** A live minion's budget spend leaves out the `usageKindMinion` entries of its file, not the roll-up itself (`ownSpendOf`). The open question is a real double count: the reconcile runs at every prompt of a root (`Agent.runTurn`, `acpserver/agent.go:1454`), and a roll-up whose write failed leaves its spawn unended, so a later prompt writes it again and `Tree.AddRolled` ran at each attempt; it now adds the spend once the roll-up has landed. T6's sentence: `subagent.ErrHalted` on a halted run's `cancelled` outcome, which `subagent.Report` renders as the sentence; the seam is the test hook `Agent.afterMinionWait`.

**Files added:** `subagent/report.go` (P6's last Files bullet). Records changed: P6's head note, Files and its table's A6, T6 and BR137 rows, this entry; the MADR's head note, A6's, BR4's, BR137's and T6's dated notes, two names-table rows and its note "Owner rulings (2026-12-26, P6 pass 4's review)" after BR141.

### P6, pass 5 (2026-12-26)

P6's fifth attempt and its third build pass (passes 1 and 2 stopped at step 0 before any code; passes 3 and 4 were the
first two build passes), authorized by the owner, **"Authorize the third pass (Recommended)"**, on the code review of
pass 4 (FIX REQUIRED), with the ruling **"Add report.go, build it now"**. Over `3dd4c72` with passes 3 and 4 uncommitted in
the tree. There is no fourth pass: any stop goes to the owner. Nothing is staged or committed. Scripts and logs:
`<scratch>/gobble-p6/` (`p5*`, `mk_plants_p6_p5.py`, `plants-p6-p5*`).

* **Records first.** The authorization and the ruling, verbatim, in the deviation entry above, P6's head note, its last
  Files bullet (`subagent/report.go`) and its table's A6, T6 and BR137 rows; the MADR's head note, A6's, BR4's, BR137's and
  T6's dated notes, two names-table rows (`subagent.ErrHalted`; `ownSpendOf`, `minionRun.stopOf`, `offered.a`,
  `Agent.afterMinionWait`) and its note "Owner rulings (2026-12-26, P6 pass 4's review)".
* **The double count (A6, BR4).** `acpserver/miniontask.go` `ownSpendOf`: a roll-up's spend for the budget without the
  `usageKindMinion` entries of the run's file, the roll-ups of its own minions, which their own node's End adds.
  `minionTask.noteSpend` (the final spend) and `Agent.noteRunningSpend` (the running spend) use it; `spendOf` stays for the
  reconcile, whose roll-up's children are in no live tree, and the roll-up written into the parent's file is unchanged.
* **The review's open question, answered (BR137).** A real double count: `Agent.reconcileMinions` runs at every prompt of a
  root (`Agent.runTurn`, `acpserver/agent.go:1454`); a roll-up whose append fails is logged, writes no end, and leaves its
  spawn unended, so the next prompt writes it again, and `Tree.AddRolled` had run at each attempt. `Agent.writeRollUp` now
  says whether the roll-up landed (through `writeRollUpThen`'s `WrittenRollUp`), and `Agent.reconcileIn` adds the spend only
  then. (The first form, the landed callback in `reconcileIn` with `writeRollUp` left to the tests, failed the pre-add
  lint: unparam, `writeRollUp`'s `status` then always `completed`. Its fix moved the callback into `writeRollUp`.)
* **T6's sentence (the ruling).** `subagent/report.go`: `ErrHalted`, and `Report` writes "Stopped because the parent's
  turn ended with an error." for a `cancelled` outcome whose error is `ErrHalted`, in place of the user's cancel line.
  `acpserver/minion.go` `minionRun.stopOf` gives `ErrHalted` with a `cancelled` stop whose signal's cause is `CauseHalt`;
  `minionRun.outcomeOf` (`acpserver/minionbg.go`) and `minionRun.settle` take it. The seam, named: the test hook
  `Agent.afterMinionWait` (`acpserver/agent.go`), which `offered.Start`'s wait calls with the call's id and its result as
  the wait returns; `offered` carries its Agent (`offered.a`).
* **The Minor.** `agent/batch_0089_test.go`: the dead `returnedAtHalt` check and its bookkeeping dropped; a comment states
  that each wait blocks until both halts have run, so a join before the halts leaves the bubble durably blocked and
  synctest's deadlock detection fails the test. Seen so: PLT6e (below), the agent's join without its halt, panics "deadlock:
  all goroutines in bubble are blocked".
* **Legs, red at pass 4's tree** (`p5-red.log`, `go test -count=1` on this macOS machine, the seam added for T6):
  `TestMinionBudget_0089/depth2_counted_once` (A6, BR4), each of its three starts refused at $1.70, want $1.10;
  `…/reconciled_once_after_failed_write` (BR137), refused at $3.00, want $1.50; `TestBatch_0089/consumer_stops/halt_order`'s
  report assertion (T6), c1's and c2's reports with "Cancelled by the user. Do not start it again unless asked.". One
  assertion of the new depth-2 leg failed for a reason of its own and was restated before the fix: s2's roll-up costs
  $1.1001, the scripted text and read replies carrying a few tokens each, so it is read in cents, as R152's refusal writes
  it (it holds the child's $0.60 either way). `budgetReconciledCounted` now shares two helpers with the new BR137 leg,
  `crashedSpend` and `budgetReloaded`, its assertions unchanged. **Green** after the fix (`p5-green1.log`, `p5-green2.log`),
  and `go test -count=1` of `./acpserver/ ./agent/ ./subagent/ ./tool/ ./llm/provider/ ./internal/config/
  ./internal/cli/`, each `ok` (`p5-pkgs.log`).
* **Plants** (go-shared `plant.py` at `6597b8c`, each on a scratch clone, `plants-p6-p5.log`): 33 of 33 caught. The full run,
  "plants: 33 run, 32 caught, 1 not caught": pass 4's 27 (PLBR137 re-aimed at the reconcile's new guard, its effect the same)
  and PLA6c (`[A6,BR4]` at $1.70), PLA6d (the running half alone, at $1.70 while s2 runs), PLT6c and PLT6d (the user's
  cancel line in c1's report), PLT6e (the deadlock above). PLBR137c's first form did not compile (`landed` left unused), so
  its want was not in the output; re-aimed to keep `landed` used and add the spend whatever it says, it is caught at $3.00
  (`plants-p6-p5-br137c.log`, "1 run, 1 caught").
* **Gates.**
  * Pre-add (g2): `make pre-add-check` over the 38 changed Go files, through `run-heavy` on this macOS machine: exit 2 on the
    first run (the unparam finding above), exit 0 after the fix, "38 file(s) clean (gofmt, golangci-lint, govulncheck)".
  * `go vet ./...` and golangci-lint with `CGO_ENABLED=0` for linux, darwin and windows (`p4_vetlint.py`, `run-heavy`): each
    exit 0; linux's vet run again over the final tree, exit 0. `go mod tidy -diff` for the module and for `acpext`: exit 0 each.
  * g4, `GOMAXPROCS=2 go test -race -count=50` of `^TestMinionBudget_0089$|^TestBatch_0089$/^consumer_stops$` (acpserver)
    and `^TestBatch_0089$/^consumer_stops$` (agent): the Linux machine exit 0 and exit 0 (the acpserver group run again over
    the final tree, exit 0); this macOS machine exit 0 and exit 0.
  * `make race`: this macOS machine exit 0 (45 packages `ok`); the Linux machine exit 0 (45 packages `ok`, `mcpclient` included, no hang). A first
    Linux run, over the tree before the unparam fix, was stopped before it ran and sent again.
  * g16, the Windows laptop: `go test ./...` exit 0 (44 packages `ok`). A first copy, over the tree before the unparam fix,
    was stopped before it ran and sent again.
  * g7: `make check-records` exit 0 (`rows=172 fail=0 skipped=16`); `make markdownlint` exit 0 ("0 issues in 0 files"); the
    two 0089 records linted on scratch copies with the record excludes removed, against their `HEAD` copies: no new finding (the MADR 0 and 0, this PLAN 4 and 4). g10 run
    again over the final records: exit 0, the MADR 96 of 131 pass, this PLAN 56 of 63 pass, 7 skipped, no `FAIL` line.
  * g10, on a gate clone of the tree (`p4_step0.py`, `p5-step0.log`): exit 0; the MADR 96 of 131 pass, 1 skipped, 34 `OTHER`;
    this PLAN 55 of 61 pass, 6 skipped. Step 0's Files mode: pass 1's two lists, "95 files from 22 symbols" and "12 files from
    16 symbols", each "0 not in P6's Files list", each exit 1 on `Agent.offerMinions` no longer declared (as at pass 4); the
    sweep's list, "33 files from 23 symbols, 0 not in P6's Files list", exit 0.
  * g13: `make archtest` exit 0; `make check-acpext-deps` exit 0.
  * No untouched test failed in any run of this pass.
* **Follow-ups (outside the rows' tests):**
  * The mixed case A6's note records: a depth-1 run on a priced model with a child on an unpriced one is counted, live, at
    the depth-1's own cost plus one unpriced run; a reload reads its roll-up, whose cost R377 makes unknown, as one unpriced
    run and no cost. Before this pass both counted no cost for it. No leg reaches it.
  * A halted run's subtree carries `CauseHalt` (T6), so a depth-2 run under a halted depth-1 also reports "Stopped because
    the parent's turn ended with an error.", though its own parent's turn was halted, not failed.
  * Pass 4's other follow-ups stand: `TestMinionBackground_0076/foreground`'s 5 s wall-clock loop; g8's two placeholder hits
    in this PLAN; the release notes' BR140 sentence at the tag.
* **Not run:** g15 (`code-reviewer` on the staged diff: nothing is staged, and this pass spawns no agent); g5, g6, g9 (the
  coordinator's before a push).
* **Passes.** This is P6's third build pass.

### P6, deviation: the delta review of pass 5 and the owner's ruling on the mixed-pricing gap (2026-12-27)

Found by the delta review of pass 5 (FIX REQUIRED), against A6, BR4 and BR137:

1. **Important, a regression from pass 5: a spend counted zero times.** `Agent.runTurn` reconciles at a minion's turn too
   (`acpserver/miniontask.go:471` to `acpserver/agent.go:1459`). A depth-2 roll-up whose write failed is reconciled later, at a
   turn of its depth-1 parent after a restart or a root's reload, and lands in the depth-1's file; `acpserver/minionroll.go:390`,
   `if landed && t.live.minion == nil && t.live.runs != nil {`, adds its spend only for a root, and `ownSpendOf`
   (`acpserver/miniontask.go:151`) leaves it out of the depth-1's own spend. The live tree never counts it; a reload does,
   inside the depth-1's next roll-up.
2. **Minor.** `spendOf` (`acpserver/miniontask.go:133` to `139`) gives a priced roll-up whose cost is unknown `{Cost: 0,
   Unpriced: 0}`, so a reconcile's `Tree.AddRolled` drops the unpriced run a reload's `rolledSpend` (`acpserver/minion.go:53`
   to `55`) counts.
3. **The gap pass 5 recorded** (its first follow-up): a priced depth-1 with a child on an unpriced model is counted, live, at
   its own cost and one unpriced run; a reload reads its roll-up, whose cost R377 makes unknown, as one unpriced run and no
   cost. This changes admission, not only the refusal's text.

The owner, quoted:

1. **"Authorize a fourth pass (Recommended)"**: P6's fourth build pass, this one (pass 6), fixes items 1 and 2. There is no
   fifth: any stop goes to the owner.
2. **"Fix it in the same pass (Recommended)"**, on item 3: reload matches live; the depth-1's own known cost is kept when its
   roll-up sums an unpriced child, within R377; the least invasive design is worked out and recorded; a leg in which the live,
   after-end, after-reload and after-reconcile totals agree, and a plant; A6's note "counts the same total" corrected.

**Decided inside the rows (the MADR's dated notes on A6, BR4 and BR137, and its note "Owner rulings (2026-12-27, P6 pass 5's
review)").**

* Item 1: once a reconciled roll-up has landed, the reconcile adds `spendOf(r)` to the tree of the target's root,
  `rootOf(t.live).runs`, for a minion's file as for a root's. It cannot count twice: a minion whose session is open in this
  root, ended ones included (its holder keeps it until the root closes, BR38), or whose run any tree holds, is skipped
  (`acpserver/minionroll.go:345`), so the reconciled run has no node whose End added it; and the depth-1's own spend leaves the
  roll-up out (`ownSpendOf`).
* Items 2 and 3, one design. A roll-up whose cost is unknown keeps `Cost` zero and its `costUnknown` flag, as R377 states, and
  its mark records the known part of its total, `rollMark.Known` (`"knownCost"`): its own usage's cost when its model is priced,
  plus each roll-up of its own minions, at that roll-up's cost or, when unknown, that roll-up's own known part. That is what the
  live tree counts in cost for the run and its children. `rolledSpend` adds a known part to the cost beside the unpriced run it
  already counts, and `spendOf` is `rolledSpend` of the one roll-up entry, so the reconcile and a reload count one roll-up the
  same way, and a priced roll-up whose cost is unknown counts one unpriced run. The roll-up's usage, which `/usage` and the
  usage updates read, is unchanged; a file written before has no known part, which reads as zero, as before.
* The same definition covers the mirror case the review did not name: a depth-1 on an unpriced model with a child on a priced
  one is counted, live, at the child's cost and one unpriced run, and a reload counted no cost for it. Its roll-up's known part is
  the child's cost, so the leg carries it as a second case.
* Not changed: the unpriced count is still one per run live and one per minion session on a reload, so a depth-1 with two
  unpriced children, or an unpriced depth-1 with an unpriced child, is counted with one more unpriced run live than on a reload.
  The count changes the refusal's text, never the admission (`subagent.CheckBudget` admits on cost alone). It is recorded as a
  follow-up.

**Files added:** none. The pass changes `acpserver/minionroll.go`, `acpserver/miniontask.go`, `acpserver/minion.go` and
`acpserver/minionlimits_0089_test.go`, all listed. Records changed: P6's head note and its table's A6 and BR137 rows, this
entry; the MADR's head note, A6's, BR4's and BR137's dated notes, a names-table row, and its note "Owner rulings (2026-12-27, P6
pass 5's review)" after BR141.

### P6, pass 6 (2026-12-27)

P6's sixth attempt and its fourth build pass (passes 1 and 2 stopped at step 0 before any code; passes 3 to 5 were the first
three build passes), authorized by the owner, **"Authorize a fourth pass (Recommended)"**, on the delta review of pass 5 (FIX
REQUIRED), with the ruling **"Fix it in the same pass (Recommended)"**. Over `3dd4c72` with passes 3 to 5 uncommitted in the
tree. There is no fifth pass: any stop goes to the owner. Nothing is staged or committed. Scripts and logs:
`<scratch>/gobble-p6/` (`p6*`, `mk_plants_p6_p6.py`, `plants-p6-p6*`).

* **Records first.** The authorization and the ruling, verbatim, in the deviation entry above, P6's head note and its table's
  A6 and BR137 rows; the MADR's head note, A6's (its "counts the same total" struck and corrected), BR4's and BR137's dated
  notes, one names-table row and its note "Owner rulings (2026-12-27, P6 pass 5's review)".
* **The zero count (BR137, BR4).** `acpserver/minionroll.go` `Agent.reconcileIn`: once a reconciled roll-up has landed, its
  spend goes to `rootOf(t.live).runs` through `Tree.AddRolled`, for a minion's file as for a root's; a roll-up whose write
  failed adds nothing and stays unended, as at pass 5.
* **The Minor and the mixed-pricing gap (A6, BR137; 0076 R377).** `rollMark.Known` (`"knownCost"`), set by `rollUp.entry`
  when the roll-up's cost is unknown, from `knownCost`: the run's own usage's cost when its model is priced (`ownEntries`, the
  entries `ownSpendOf` keeps), plus each roll-up of its own minions at that roll-up's cost or, when unknown, its known part.
  The roll-up's usage is unchanged, its cost still zero and `costUnknown`. `rolledSpend` (`acpserver/minion.go`) adds a known
  part beside the unpriced run it counts; `spendOf` (`acpserver/miniontask.go`) is `rolledSpend` of the one roll-up entry, so
  a priced roll-up of unknown cost counts its known part and one unpriced run, and the reconcile and a reload count a roll-up
  alike. `ownSpendOf` now takes its entries from `ownEntries`.
* **Legs, red at pass 5's tree** (`p6-red.log`, `go test -count=1 -run ^TestMinionBudget_0089$` on this macOS machine):
  `TestMinionBudget_0089/reconciled_at_depth1_turn` (BR137, BR4), the start after s2's turn admitted, want refused at $1.20;
  `…/reconciled_unknown_counts_unpriced` (BR137, A6), "$0 with 0 unpriced, want $0.50 with 1", and the reload's reading of
  the same entry ("$0 with 1") unequal to it; `…/mixed_pricing_agrees` (A6), in both cases the reload's and the reconcile's
  first minion call started a minion, want refused with "$1.20, and 1 more ran on an unpriced model". The live and after-end
  assertions passed at pass 5's tree, as the gap pass 5 recorded says. One leg was restated before the fix for a reason of its
  own: its first form had the priced depth-1 spend $1.20 on the reply that starts its child, so the budget refused the child
  ("s2 spawned [], want one child on m2", an assertion added then that the child ran on its model); the depth-1 now spends
  $0.20 before the child and $1.00 after it. **Green** after the fix (`p6-green1.log`), and `go test -count=1` of `./acpserver/
  ./agent/ ./subagent/ ./tool/ ./llm/provider/ ./internal/config/ ./internal/cli/`, each `ok` (`p6-pkgs.log`).
* **Plants** (go-shared `plant.py` at `6597b8c`, each on a scratch clone, `plants-p6-p6.log`): "plants: 37 run, 37 caught, 0
  not caught". Pass 5's 33, PLBR137 and PLBR137c re-aimed at the reconcile's new add (PLBR137c caught at $3.00), and four new:
  PLBR137d (pass 5's root-only guard restored: the start after s2's turn admitted), PLBR137e (`spendOf` with no unpriced run
  for a priced roll-up: "$0.5 with 0 unpriced"), PLA6e (`rolledSpend` ignores the known part: after a reload a minion started),
  PLA6f (no known part recorded: after a reconcile a minion started). PLDF1 was caught in the full run.
* **Gates, all on this macOS machine, the heavy runs through `run-heavy`.**
  * Pre-add (g2): `make pre-add-check` over the 38 changed Go files: exit 0, "38 file(s) clean (gofmt, golangci-lint,
    govulncheck)" (`p6-preadd.log`).
  * `go vet ./...` and golangci-lint with `CGO_ENABLED=0` for linux, darwin and windows (`p4_vetlint.py`): each exit 0; `go
    mod tidy -diff` for the module and for `acpext`: exit 0 each (`p6-vetlint/`).
  * g4: `GOMAXPROCS=2 go test -race -count=50 -run ^TestMinionBudget_0089$ ./acpserver/`: exit 0 (`p6-race-darwin.log`).
  * g7: `make check-records` exit 0 before this entry (`rows=172 fail=0 skipped=16`). Over the final records it exits 2 in
    the tree on one line outside this pass, `FAIL 0085-PLAN-adopt-go-llmprovider-sdk-v1-35-2.md readme=in-progress
    record=complete`: another session changed that PLAN's front matter during this pass and has not yet changed its index row.
    This pass does not touch it. On a gate clone of the tree with that one file at `HEAD`: exit 0, `rows=172 fail=0
    skipped=16`. `make markdownlint` exit 0 ("0 issues in 0 files"). The two 0089 records linted on scratch copies with the
    record excludes removed, against their `HEAD` copies: no new finding (the MADR 0 and 0, this PLAN 4 and 4).
  * g10, on that gate clone (`p4_step0.py`, `p6-step0.log`): exit 0; the MADR 96 of 131 pass, 1 skipped, 34 `OTHER`; this PLAN
    57 of 64 pass, 7 skipped. Step 0's Files mode: pass 1's two lists, "95 files from 22 symbols" and "12 files from 16
    symbols", each "0 not in P6's Files list", each exit 1 on `Agent.offerMinions` no longer declared (as at passes 4 and 5);
    the sweep's list, "33 files from 23 symbols, 0 not in P6's Files list", exit 0.
  * g13: `make archtest` exit 0; `make check-acpext-deps` exit 0.
  * No untouched test failed in any run of this pass.
* **Follow-ups (outside the rows' tests):**
  * The unpriced count: live counts one unpriced run per run, a reload one per minion session, so a depth-1 with two unpriced
    children, or an unpriced depth-1 with an unpriced child, shows one more unpriced run live. It is in the refusal's text, not
    the admission.
  * The zero-count path is reached in this build only by a direct turn of a minion opened over a file that holds an unended
    spawn, which the tests make (`directTurn`): a minion's run opens a fresh session and its one turn reconciles nothing, and
    `resume` is P13's. The leg pins the reconcile's add for when it is reachable.
  * Pass 5's follow-ups stand: a depth-2 run under a halted depth-1 also reports the halted sentence;
    `TestMinionBackground_0076/foreground`'s 5 s wall-clock loop; g8's two placeholder hits in this PLAN; the release notes'
    BR140 sentence at the tag.
* **Not run:** g15 (`code-reviewer` on the staged diff: nothing is staged, and this pass spawns no agent); g5, g6, g9, g16 and
  the Linux race run (the coordinator's, before a push).
* **Passes.** This is P6's fourth build pass.

*Delta review and commit (2026-12-27).* The pass 6 delta review approved: every path pass 6 touched counts a spend once, `rollMark.Known` reads older session files as 0, and the per-run versus per-session unpriced count changes only the refusal text. It found one older gap from pass 5's design: a depth-2 run whose roll-up write fails, under a depth-1 that then ends normally, is counted live but zero times after a reload until the depth-1's next roll-up, because the reconcile walks only unended spawns (`minionroll.go:370`); the leg `reconciled_at_depth1_turn` writes s2's root roll-up by hand (`minionlimits_0089_test.go:517`), an order production does not produce. Owner, verbatim: "Commit P6, follow-up for the gap (Recommended)". Follow-up: fix the reload gap and the leg's ordering early in P7, or in P13 where resume and replay are built.
