---
status: proposed
date: 2026-12-16
associated-madr: "0087-MADR-identify-and-clean-up-stuck-and-orphaned-tool-runs-with-a-registry-and-supervisors.md"
---
<!-- markdownlint-disable MD013 MD024 MD033 MD036 MD060 -->

# Implement the run registry, the ladder at every end, supervisors on every Unix, and the start-up sweep for stuck and orphaned tool runs

*(2026-12-16: approved by the owner with the MADR's acceptance, AskUserQuestion, quoted exactly with its label: **"Accept; build P0, P1 next (Recommended)"**. P0 then P1 build next, each a fresh builder, before gobble-cli's 0076 P7 (0076 R467); P2 to P7 wait for 0076 P15 and their own gates.)*

Associated MADR: [0087-MADR-identify-and-clean-up-stuck-and-orphaned-tool-runs-with-a-registry-and-supervisors.md](0087-MADR-identify-and-clean-up-stuck-and-orphaned-tool-runs-with-a-registry-and-supervisors.md)

*(2026-12-16: written at the MADR's record pass 4, on the owner's rulings of 2026-12-10 and 2026-12-16, which the MADR quotes in its
rows and in its pass-4 note. `proposed`: the MADR is `proposed` with three rows open (R73 to R75), and nothing here runs until the
owner accepts the MADR after a missing-case review, approves this PLAN and says `proceed`, `execute the plan` or `do phase N`.)*

*(2026-12-16, the MADR's record pass 5, on the owner's rulings of 2026-12-16, round 2, and the missing-case review of record
pass 4. What changed here: the rows R73 to R90 placed and mapped, 84 in all; R54 in P1 and P3; R27's plant; R64 in P2 and P3; R74 in
P2; P3 rebuilt on R75 and R76, acp-go-sdk2's export and the move of P1's ladder, with a plant's home by the code it changes; the
shared graces named, `internal/proctree`'s `KillGrace` and `WaitDelay`; "never WSL" held by `--no-wsl` or `--race`; each pass of a
phase numbered; P0's added probes; the hand-off of R15's test to 0076 P7. The MADR has no open row; both records stay `proposed`
until the owner accepts the MADR and approves this PLAN.)*

## Goal

Every tool run gobble starts is bounded after a cancel, ended whole at every end, tracked in one process-wide registry, supervised on
every Unix so that an abnormal death of gobble still ends its trees, recorded in a ledger that the next start sweeps, and visible
through `/ps`, as the MADR's decided rows say. The bounds minions depend on (R7, R9, R11, R15) are built first, between 0076 P6b and
0076 P7; the rest follows 0076 P15 (R56).

## Scope

### In scope

* The ~~66~~ 84 decided rows of the MADR *(record pass 5)*, each by the test and the plant the rows-to-tests map names, in the phase it names.
* The probes the MADR's Confirmation names, pass 4's included, run in P0 outside the repository, their output recorded here.
* The dated notes the MADR's "Records this changes" assigns to gobble's own records: 0037-MADR (P1), 0005-MADR (P5), 0002-PLAN Phase 8
  and 0031-MADR (P6), 0004-MADR's package map and `docs/architecture.md` (the phases that add packages, and P7).
* The docs the MADR's "Docs, in the same phase as the code" names, each in the phase that changes what it describes.

### Out of scope

* ~~The MADR's open rows, R73 (Q23), R74 (Q24) and R75 (Q25), until the owner rules them; the phase each one touches names it as a
  Need. P0 and P1 need none of them.~~ *(Record pass 5: none is open; the owner ruled Q23 to Q25 on 2026-12-16, and R73 to R75
  are mapped below. Pass 4's "P0 and P1 need none of them" did not hold: R41, in P1, named R73's line.)*
* The out-of-scope rows R19, R20, R21, R22, R38 and R51, and the follow-ups the MADR lists (the elapsed-time tests' rewrite, R22's
  `models.json` command).
* Any change to 0076's records, acp-go-sdk2's or go-shared's: each is named below as a hand-off or a prerequisite for its own writer.

## Base and pins

| Source | Pinned at | Note |
| :--- | :--- | :--- |
| gobble-cli | `3e16518` (`main`) | 0076 P6b `fbf1679` is committed; go1.27.5 (`go.mod:3`); latest tag `v0.13.0`; acpext `v0.7.0`. Each phase re-grounds at its own base (Rules). |
| acp-go-sdk2 | `v1.38.0` | gobble's requirement; its `internal/proctree` is unexported. R5 and R75 need a later tag (Prerequisites). |
| go-selfupdate-lib | `v1.26.4` | `selfupdate/replace_unix.go:56` is `root.Rename` (R17's premise). |
| `golang.org/x/sys` | `v0.49.0` | `PidfdOpen`, `PidfdSendSignal`, `Waitid`, `PIDFD_NONBLOCK`, `SysctlKinfoProcSlice`. |
| go-shared | its `main` when a phase runs | `scripts/plant.py` (g11) and, once its record lands, `check_claims.py` (g10), run from the sibling checkout (0076's R288). |

## Prerequisites and hand-offs

| Item | Owner of the change | Needed by | State at `3e16518` |
| :--- | :--- | :--- | :--- |
| go-shared's claims checker (g10), "Build the checker first" (the owner, 2026-12-16) | go-shared's record and its writer | 0076 P7 (0076-MADR R468); this PLAN runs g10 in every phase that starts after it lands, and before then re-grounds by hand (Rules), as 0076's P1 to P6b did | not written |
| The order: 0087 P0 and P1 after 0076 P6b and before 0076 P7 (the owner, 2026-12-16: "Between P6b and P7 (Recommended)") | 0076's writer: 0076-MADR R467, in the tree but uncommitted at this writing; its entry check for P7 is that 0087 P1's commit is an ancestor of P7's base | before 0076 P7 starts | being written |
| ~~R75 (Q25) ruled~~ | the owner | P3 | ruled 2026-12-16, option 1, "Tree start, ladder, supervisor (Recommended)" (record pass 5) |
| An acp-go-sdk2 record exporting what R75 rules (the tree start, the ladder and the supervisor, with the no-breakaway option and the host's parameters), and the owner's tag; `go.mod` moved to it | acp-go-sdk2's writer; the owner tags | P3 ~~under R75's options 1 and 2~~ (option 1 ruled, record pass 5); P6 ~~under every option~~ | not written; acp-go-sdk2's 0041-MADR declines the export today |
| An `acpext` change with `_gobble/ps`'s method and type, and the owner's tag, the next free minor (R72) | this PLAN's P5, then the owner | P5's root code | `acpext/v0.7.0` latest; 0086 P1, parked, also wants `v0.8.0` |
| A dated pointer on 0076-MADR R419 naming 0087's R49 | 0076's writer | P5 | not written |
| 0076 P7 keeps R15's test, `TestEveryKindReturnsAfterCancel_0087`, green and PL15 caught: R15 on P7's guard list, "Tests, reconciled with what is built" ([0076-PLAN](0076-PLAN-minion-sub-agents-on-any-model-over-in-process-acp.md), P7), since P7's batch in `runTools` rewrites the loop the test observes (record pass 5) | 0076's writer | 0076 P7, after this PLAN's P1 | being written |
| acp-go-sdk2's record carries R76's moved plants with tests that catch them, under the rows' test names or a mapping, the recording hook as a seam, and R75's host parameters; its execution record shows each moved test green and each moved plant caught on the Linux machine and this macOS machine at the tag gobble requires (record pass 5) | acp-go-sdk2's writer | P3's entry | not written |
| ~~R73 (Q23) and R74 (Q24) ruled~~ | the owner | ~~P3 (R73: Q9's line), P4 (R73: Q17's), P5 (R73, R74)~~ | ruled 2026-12-16, both log only (record pass 5); R73 is built from P2, R74 in P2 |

## Rules for every phase

* **Re-ground first.** Each phase starts by re-reading every `path:line` it cites at its base, the MADR's included, through g10 once
  go-shared's checker exists, and before then line by line with the reading recorded, as 0076-PLAN's own rule did before its checker
  ("Rules for every phase", "Re-ground first"); a moved line is recorded in the execution record and its citation refreshed in a dated
  note.
* **Red, then green.** A test of existing behaviour fails at the phase's base on its assertion, never on a compile error; a test of a
  new name takes its red from its plant; a guard passes at the base and is held by its plant.
* **Row tags.** Every assertion message in a `_0087` test begins with its row in brackets (`[R7]`). Tests end `_0087`.
* **No wall-clock deadline decides a test.** A test asserts an order, through a recording hook, or an observed end, such as a held
  pipe reading end of file; timer rows run on a fake clock; `go test`'s own `-timeout` is the only bound, and a hang is a failure.
  Tests that kill a helper gobble use their own marker keys and fixtures, never a real process.
* **Plants.** One production change each, applied by go-shared's `scripts/plant.py` on a scratch clone, never in the tree. A plant is
  caught when at least one test fails and every failure names the plant's row; a failure naming another row is a stop. The execution
  record quotes the failing line.
* **Hosts and heavy runs.** One package's `go test` without `-race` may run on this macOS machine. Everything heavier runs through
  `~/.agents/skills/available-dev-hosts/scripts/run-heavy -- <command>` on this macOS machine or
  `~/.agents/skills/available-dev-hosts/scripts/run-on-host [--need darwin|linux|windows] [--race] -- <command>`, after `pick-host`,
  one heavy run at a time per host. Every Linux run is on the native Linux machine, never WSL *(record pass 5: held by its command, `run-on-host --need linux
  --no-wsl -- …`, or by `--race`, which keeps a run out of WSL distros; `--need linux` with neither may choose a WSL distro, by the
  fleet's available-dev-hosts skill; the execution record states from `run-on-host`'s own output that the target was not a WSL
  distro, without naming the host)*; a run that falls back to another host
  does not count for the one it was meant for. Long output goes to a scratch file and the exit code is captured before any filter.
* **New concurrent tests.** Every new test that waits on goroutines, timers, channels or events passes
  `env GOMAXPROCS=2 go test -race -count=50 -run '<its name>' <package>` on the Linux machine
  (`run-on-host --need linux --race -- …`) and on this macOS machine (`run-heavy -- …`) before its phase's commit: gate g4r.
* **Shared bounds** *(record pass 5)*. From P1, `internal/proctree` exports `KillGrace` (3 s) and `WaitDelay` (2 s), the values of
  `tool/builtin/shell.go`'s unexported `killGrace` and `waitDelay` (`:27`, `:30`), which they replace; `tool/builtin` (R9),
  `mcpclient` (R11), `internal/procreg` (R64) and `internal/cli` (R31, R88) use them. The MADR names them in its pass-5 note, as it
  names R73's `Scope.Log`, so neither is a stop under "an exported name not in the MADR".
* **Plants across modules** *(record pass 5, R76)*. A plant runs where the code it changes lives: gobble until P3. From P3 a plant of
  code that has moved to acp-go-sdk2's export is that repository's record's, run by its PLAN on its own scratch clone with a test
  there that catches it, and gobble's own test of the row stays as a guard. No `replace` directive and no `go.work` reaches the
  export from gobble, in the tree or in a plant run.
* **Passes** *(record pass 5)*. The execution record numbers each pass of a phase, `P<n> pass 1`, `pass 2`, each with its base
  commit, its gates with host and exit code, and its plants' failing lines; a third pass of one phase is a deviation (Stops).
* **Stops**, each a stop and a prompt to the owner with the evidence (file, line, the exact failure, whether it predates the phase),
  resolutions that leave the tree correct with the recommended first and its cost, and the consequence of doing nothing: an existing
  test, golden or fixture needing a change no row names; an exported name not in the MADR; a row that cannot be met as written; a
  probe whose result contradicts the row resting on it; a lint finding fixable only by a suppression; the same step failing twice;
  **a third build pass of one phase, which is a deviation**. Workarounds (a loosened or skipped assertion, a discarded error, a
  narrowed scope) are not offered.
* **Deviations.** A chosen resolution is recorded before work continues: a dated deviation entry here, and a MADR amendment where a
  decision or an asserted fact changes.
* **Exit criterion of every phase:** no blocker; every row of the phase tested; every plant caught, every failure naming its row; the
  phase's gates passed and recorded with host and exit code; docs rows returned as `path:line — fixed` or `path:line — open: <reason>`;
  `code-reviewer` on the diff with no open blocker. The coordinator stages; the owner commits.

## Gates

The gate numbers are 0076-PLAN's ("The gate set", [0076-PLAN](0076-PLAN-minion-sub-agents-on-any-model-over-in-process-acp.md)), run
for this PLAN's packages and records: g1 (`go test -count=1` of the phase's packages, this macOS machine), g2 (`run-heavy -- make
pre-add-check FILES=…`), g3 (`run-on-host -- go test -count=1 ./...` on the host `pick-host` prints), g4 (`run-on-host --need linux
--race -- go test -race -count=1 <packages>`, and `make race` there at the phase's end), g6 (`make preflight` on the three hosts, one
at a time per host), g7 (`make check-records`, `make markdownlint`), g8 (go-llmprovider-sdk's `tools/denyscan.py --changed`), g9 (the
disclosure guard's `redact` dry run), g10 (`python3 scripts/check_claims.py` over this PLAN, go-shared's), g11 (the phase's plants),
g12 (`make probe-pty` on this macOS machine and `run-on-host --need linux --no-wsl -- make probe-pty`, *record pass 5*), g13 (`make archtest`,
`make check-acpext-deps`), g14 (fuzz, `run-heavy -- go test -run '^$' -fuzz '^<name>$' -fuzztime 60s <package>`), g15
(`code-reviewer` on the staged diff, at most two passes) and g16 (`run-on-host --need windows -- go test -count=1 ./...`, and
`acpext`'s suite there when a phase touches it). This PLAN adds one:

| # | Gate | Where |
| :--- | :--- | :--- |
| g4r | `env GOMAXPROCS=2 go test -race -count=50 -run '<the phase's new concurrent tests>' <their packages>`: `run-on-host --need linux --race -- …` and `run-heavy -- …` | the Linux machine and this macOS machine |

## Implementation Steps

### P0. Re-ground, probes and records (between 0076 P6b and P7)

**Needs.** The MADR `accepted`, this PLAN approved, the owner's word. 0076 P6b committed (`fbf1679`: met).

**Steps.**

1. Re-ground every `path:line` the MADR cites at P0's base, standard library and `x/sys` lines included, and record the result: the
   count held, each moved line with its new number. A line whose meaning changed is a stop.
2. Repeat the MADR's probes on the hosts this PLAN builds on, outside the repository, and record their output here: the supervisor's
   private memory (Linux `Private_Clean` plus `Private_Dirty`, macOS `phys_footprint`) and start overhead, minimal and gobble-sized
   builds, at P0's base, on the native Linux machine (pass 3 ran on WSL2) and this macOS machine; darwin's `kern.proc.pgrp`; the
   absent macOS environment read; a `NOTE_EXIT` attach on a confirmed zombie and on a reaped pid; the zombie-only group signal (Linux
   success, macOS `EPERM`); a blocked pipe write woken by a close of its write end (Linux, macOS).
3. Run the probes the MADR names and did not run: a blocked synchronous pipe write on Windows, against a close of the write end and
   against a terminated job (R11's order, PL11b); Kong's refusal of an unknown flag on the default command (R59); the `/proc` token
   scan's cost ~~per tree end (R8)~~ at a start, for the sweep (R34; record pass 5: R8 runs no scan at a tree's end); a set-user-ID or file-capability leader's cleared `Pdeathsig`, unreadable `environ` and readable
   start time (R33, R34), or, where the Linux machine allows no such binary to the user, the reason recorded and the owner told; the
   `comm` of a process that executed `/proc/self/exe` (R61); an `open("/dev/tty")` with no controlling terminal (R6); the Linux
   machine's kernel version against R8's 5.3 floor. *(Record pass 5:)* the group listing's cost per command end, `/proc` on Linux
   and `kern.proc.pgrp` on darwin, for a group of one member and of a few dozen (R67, Q4's "one group listing per end"); on Linux,
   a group signal to a group holding a member of another user, where the machine allows the user one (through `sudo`, recorded):
   with an own-user member too it succeeds and the other's member lives, with none it fails with `EPERM` (R83); the machine and boot
   ids, `/etc/machine-id` and `/proc/sys/kernel/random/boot_id` on Linux, ~~`kern.uuid`~~ and `kern.bootsessionuuid` on macOS (R81). *(record pass 6, 2026-12-16: macOS's machine id is `IOPlatformUUID` read through `gethostuuid(2)` by `syscall.Syscall` on `unix.SYS_GETHOSTUUID` (142; `x/sys` has no wrapper), not `kern.uuid`, which is the kernel build's id; the probe compares that read with `ioreg -rd1 -c IOPlatformExpertDevice` and with `kern.uuid`, which must differ on a machine where they do, and records whether the raw call works under the machine's sandboxing.)*
4. R70's measurements: `GODEBUG=inittrace=1 gobble --version` on both Unix machines, the heaviest initialisers listed by time and
   allocation, gobble's own marked; the gobble-sized supervisor probe again with `GOMAXPROCS` 1 and one `debug.FreeOSMemory` after its
   dispatch, private memory and start overhead before and after. *(Record pass 5: each cut measured alone, R77 and R78, and the
   inittrace sums of gobble's own initialisers, R79; each cut's "taken" or "not taken" recorded by its row's rule, with the
   figures.)*
5. A probe result that contradicts a decided row stops the phase (Rules).

**Rows.** R56 (the pairing), R70's measurements *(record pass 5: and R77 to R79's)*. **Gates.** g7, g9. **Exit.** The criterion above; every probe recorded with host,
command and output. **Size.** S.

### P1. The bounds: a ladder at every end, the terminal and MCP bounds (between 0076 P6b and P7)

**Goal.** R7, R9, R11 and R15, and what they rest on, with gobble as the ladder runner of every Unix tree (R56): the code the supervisor
and the unsupervised path reuse later.

**Needs.** P0's exit; R11's Windows order confirmed by P0's probe.

**Files.** `internal/proctree/` (the ladder: SIGTERM and SIGCONT, the group listed with zombies dropped through `/proc` and
`kern.proc.pgrp`, the grace on an injected clock, SIGKILL, the reap after the last group signal; wait without reaping, `waitid`
`WNOWAIT` on Linux and `kqueue` `NOTE_EXIT` on darwin with `ESRCH` read as the exit; the darwin signal mutex; the macOS `EPERM`
per-member fallback; a recording hook for tests; *record pass 5:* `KillGrace` and `WaitDelay` (Rules), the Linux `EPERM`
fallback through pidfds and the listing after the SIGKILL (R83), the fail-safe on a failed listing (R82), the wait after the SIGKILL
and the off-call reap (R84), and the report of what the ladder could not do, returned as a value (R73)), `tool/builtin/shell.go` (`stop` and the normal end through the ladder; `runTerminal`'s
bounded requests), `mcpclient/proc.go` (the stop: stdin, `StopGrace`, the ladder with `StopTimeout`; Windows: the job first),
`mcpclient/tool.go` and `mcpclient/resources.go` (the `context.AfterFunc` stop), their tests; `docs/decisions/0037-MADR-…` (a dated note
on its item at `:390`); the docs that describe stopping a command.

**Steps.**

1. The ladder and the waits in `internal/proctree`, with their tests first (R40, R62, R66, R67, R39, R41; record pass 5: R54's `TestLadderGracePerKind_0087`,
   R82, R83, R84), on both Unix machines.
2. The shell: cancel, timeout and normal end through the ladder (R7, R26, R27); R53's and R14's as-built tests run again.
3. The MCP server's stop through the ladder (R13's gobble half, R7's server case); R4's Windows job tests.
4. The client terminal's bounds (R9).
5. The MCP blocked write (R11), its resource variant (R12) and the cancel (R10), per OS.
6. R15's per-kind test over the three bounds; no `agent` change.
7. The 0037-MADR note; the docs rows.

**Rows.** R4, R7, R9, R10, R11, R12, R13 (`TestMCPStopEndsTree_0087`, PL13c), R14, R15, R26 (PL26b), R27, R39, R40, R41, R53, R62, R66,
R67 *(record pass 5: and R54 (`TestLadderGracePerKind_0087`, PL54b), R82, R83, R84 (PL84a); R27 with PL26b only;
R41's, R82's, R83's and R84's lines wait for P2's carrier, R73)*. **Gates.** g1, g2, g3, g4, g4r, g6, g7, g8, g9, g10 (once go-shared's checker has landed; before it, the re-ground by hand),
g11, g13, g15, g16. **Exit.** The criterion above; once P1 is committed, 0076 P7 may start (0076-MADR R467's entry check) *(record pass 5: and 0076 P7 keeps R15's test
green, Prerequisites)*. **Size.** M.

### P2. The registry, the scopes and the exit set (after 0076 P15)

**Needs.** 0076 P15 complete; P1's exit.

**Files.** `internal/procreg/` (new: the process-wide table, scope handles, the latch, `StopAll`, the stuck state on an injected clock; *record pass 5:* the table's logger, R73, and its latch at the exit set's
start, R87),
`tool/tool.go` (the scope interface, with R73's `Log` *(record pass 5)*, and the `tool.Env` field), `mcpclient` (the `Options` field), `acpserver` (each session's handle,
a server's in its root's; `session/close` and `Agent.Close` run `StopAll`), `internal/cli` (the exit set after `Agent.Close`; *record pass 5:* its wait, R88, and its report, R74),
`tool/builtin/shell.go` and `mcpclient/proc.go` (register each tree), `internal/archtest` and 0004-MADR's package map (the new
package's edges), `docs/architecture.md`.

**Steps.** The table and handles with their tests (R23, R24, R25); registration from the shell and the server (R1); the close paths
(R29, R30); the exit set (R31); the stuck state per kind (R64, R2); R28's 0076 tests run again. *(Record pass 5: R73's carrier, with the lines P1's ladder returns (R41, R82,
R83, R84); R84's `stuck` state; the exit set's latch (R87), its wait (R88) and its report (R74).)*

**Rows.** R1, R2, R23, R24, R25, R28, R29, R30, R31, R64 *(record pass 5: and R73, R74, R84, R87, R88)*. **Gates.** g1, g2, g3, g4, g4r, g6, g7, g8, g9, g10, g11, g13, g15, g16.
**Exit.** The criterion above. **Size.** M.

### P3. The supervisor on every Unix, and the unsupervised path

**Needs.** P2's exit; ~~R75 ruled; under R75's options 1 and 2,~~ acp-go-sdk2's record and the owner's tag, and `go.mod` moved to it in
this phase; ~~R73 ruled for R17's line~~ *(record pass 5: R75 and R73 were ruled on 2026-12-16; R75's option 1 makes the record
and the tag this phase's needs, and R76 adds that acp-go-sdk2's execution record shows each moved test green and each moved plant
caught at that tag, on the Linux machine and this macOS machine)*.

**Files.** `cmd/gobble/main.go` (the hook called first, R59); the hook's package and the supervisor's code where R75 rules (under its
option 1, acp-go-sdk2's exported package, gobble keeping the call; under options 2 and 3, `tool/supervise`, beta, and
`internal/proctree`) *(record pass 5: option 1 ruled, so the export's package and no `tool/supervise`; `internal/proctree` loses
P1's ladder, R76, and keeps `KillGrace`, `WaitDelay` and, until P6, its Windows start)*; the supervisor's start, protocol, signal handling, Linux subreaper and name, lean dispatch (R57, R61, R63, R65,
R69, R70); `tool/builtin/shell.go` and `mcpclient/proc.go` (start through the supervisor; the unsupervised fallback with `Setsid` and
the Linux locked `Pdeathsig` start, R71; ~~the Linux token scan for unsupervised trees, R8~~ *(record pass 5: none at a tree's end; R8's scan is the
sweep's, P4)*); the run directory, locked then renamed, and
the macOS hard link (R60's first half, R17); about six test packages' `TestMain` (the hook); gobble's own heavy initialisers made
lazy as P0 found them (R70); `internal/archtest`, 0004-MADR's package map, `docs/architecture.md`, the SDK docs of the hook.

**Steps.**

*(Record pass 5.)* First, R76's move: `go.mod` to the tag; each plant's home listed by R76's rule in the execution record,
before any P3 code; P1's ladder deleted from `internal/proctree` and the export's called; `TestLadderMovedToSDK_0087`, and P1's
gobble tests (R7, R13's P1 test, R15, R26, R27) green against the export; R75's `TestTreeLadderSupervisorFromSDK_0087` once the
hook is called (step 2).

1. The supervisor's protocol and its fuzz target (`FuzzSupervisorProtocol_0087`, g14) (R57); its streams and descriptors (R52, R65);
   status relay (R16); sentinel (R69); signals and name (R61).
2. The hook and dispatch (R59), with Kong's refusal as P0 found it.
3. Tree shapes on both Unix (R68, R3, R6) and the unsupervised path (R71); the death paths (R32, R33), the subreaper (R63, R8).
4. Pinning and fallback (R17), the run directory (R60's first half), proofs after a lost supervisor (R18), the stubborn supervisor
   (R58), the graces (R54, R13's supervisor half, R26's PL26a).
5. R39, R40 and R66 again with the supervisor as gobble's direct child and as the ladder runner; every Unix test on the Linux machine
   (R35) and this macOS machine (R36).
6. R70: the lean dispatch, gobble's lazy initialisers, and the measurement of P0 step 4 repeated on the built supervisor, recorded. *(Record pass 5: each cut only as P0's numbers decided it, R77 to R79;
   the measurement is `TestSupervisorCost_0087`.)*
7. *(Record pass 5)* The running image's identity and the link's device and inode (R80); the subreaper's reaping (R85); the hook's
   descriptor check (R89); the setup refusals (R90); R64's `/supervised_shell`; R84's `stuck` line and R58's disarm; R73's P3 lines.

**Rows.** R3, R6, R8, R13, R16, R17, R18, R26, R32, R33, R35, R36, R39, R40, R52, R54, R57, R58, R59, R60 (first half), R61, R63, R65,
R66, R68, R69, R70, R71 *(record pass 5: and R64, R73, R75, R76, R77 to R79 as P0 decided, R80, R84, R85, R89, R90; R8's subreaper
case)*. **Gates.** g1, g2, g3, g4, g4r, g6, g7, g8, g9, g10, g11, g12, g13, g14, g15, g16. **Exit.** The criterion
above. **Size.** L.

### P4. The ledger and the start-up sweep

**Needs.** P3's exit; ~~R73 ruled for Q17's lines~~ *(record pass 5: ruled 2026-12-16)*.

**Files.** `internal/procreg/` (the ledger: entries written whole and renamed, the lock, the sweep's proofs, Linux pidfds, macOS
re-check), `tool/builtin/shell.go` (the token key in `markerKeys`), `internal/cli` (the sweep goroutine in chat, print mode and
`acp`; its lines to the log), the docs of what macOS cannot reach.

**Steps.** Entries and their timing (R46, R55); the lock and the owner's death (R44); the scanner against a live supervisor (R60's
second half); the sweep's proofs and signals (R34, R42, R47); failures (R45); when it runs and where its lines go (R43, R50); the
ledger entry's fuzz target (`FuzzLedgerEntry_0087`, g14). *(Record pass 5: the machine and boot ids in the directory's name, read
first (R81); the first write before the start (R86); the sweep's token scan for unsupervised trees' escapers (R8), including a kept ended entry's (R55, record pass 6, 2026-12-16); R73's P4
lines.)*

**Rows.** R34, R42, R43, R44, R45, R46, R47, R50, R55, R60 (second half) *(record pass 5: and R8's sweep case, R73, R81, R86)*. **Gates.** g1, g2, g3, g4, g4r, g6, g7, g8, g9, g10, g11,
g13, g14, g15, g16. **Exit.** The criterion above. **Size.** M.

### P5. The views: `/ps`, the stuck warning and the model's sentence

**Needs.** P4's exit; ~~R73 and R74 ruled~~ *(record pass 5: ruled 2026-12-16)*; the 0076-MADR R419 pointer (Prerequisites).

**Steps.**

1. `acpext`: `_gobble/ps`'s method and typed result, with `TestPsResultRoundTrip_0087`; g13's `check-acpext-deps`; g16 with
   `acpext`'s suite. The owner tags the next free minor tag (R72); `go.mod` moves to it in this phase.
2. `/ps` and `_gobble/ps` in `acpserver` and the line CLI (R48, R72); ~~R74's exit report as ruled~~ *(record pass 5: R74 is P2's, built with the exit set)*.
3. The stuck warning, the expiry warning's and `<minions>`'s naming, and the report's sentence (R49), its lines where R73 rules.
4. A dated note on 0005-MADR's `/ps` (R72); the user guides of `/ps` and stopping a command.

**Rows.** R48, R49, R72; ~~R73 and R74 once ruled (rows added to the map then)~~ *(record pass 5: R73's P5 line, R49's; R74 is
P2's)*. **Gates.** g1, g2, g3, g4, g4r, g6, g7, g8, g9, g10,
g11, g13, g15, g16. **Exit.** The criterion above. **Size.** M.

### P6. Windows: the suspended start from acp-go-sdk2

**Needs.** P5's exit; acp-go-sdk2's tag carrying R5's export with the no-breakaway option; `go.mod` moved to it in this phase.

**Steps.** gobble's Windows tree start through the export; `internal/proctree/tree_windows.go`'s `OpenProcess` path removed; R5's
test with the export's late-assignment seam; R4's tests again (R37); dated notes on 0002-PLAN Phase 8's sub-bullet and on 0031-MADR's
finding.

**Rows.** R5, R37. **Gates.** g1, g2, g3, g6, g7, g9, g10, g11, g13, g15, g16. **Exit.** The criterion above. **Size.** S.

### P7. Acceptance and the docs sweep

**Steps.** Every row's test on the OS it is about, in one run per host (`run-on-host --need linux --no-wsl`, *record pass 5*, `run-on-host --need darwin`,
`run-on-host --need windows`); every plant's record checked present; R51's premise re-checked against 0076 P7's batches (the MADR's
M-h note); the docs sweep against every row (`docs/architecture.md`, the user guides, the SDK docs of the hook, what macOS cannot
reach); this PLAN `complete` when every acceptance criterion holds.

**Gates.** Every gate; g6 on the three hosts; g4's `make race`. **Exit.** The criterion above. **Size.** S.

## Rows-to-tests map

One line per decided row of the MADR, 84 rows *(record pass 5; pass 4's map held 66, each of which is here with its pass-4 test and plant except where the row's pass-5 text changed it: R2, R8, R27, R54, R64, R70)*; each test is new unless the MADR marks it as built. A row in two phases is tested in
both: in P1 or P2 with gobble as the ladder runner, from P3 with the supervisor and the export. From P3 a plant of moved code is acp-go-sdk2's
record's (R76, Rules), marked so below; gobble's own test of its row stays and runs again against the export. R77 to R79's P3 tests and
plants are written only for a cut P0's numbers take.

| Row | Phase | Tests | Plants |
| :--- | :--- | :--- | :--- |
| R1 | P2 | `TestEveryTreeTracked_0087/root`, `/minion` | PL1 |
| R2 | P2 | `TestStuckRunsEverySession_0087/root`, `/minion`, `/minion_depth2` | PL2 |
| R3 | P3 | `TestShellTreeShape_0087` | PL3b, PL3d |
| R4 | P1 | `TestJobEndsGrandchild_0087`, `TestJobDiesWithGobble_0087` | PL4 |
| R5 | P6 | `TestJobHoldsEarlyGrandchild_0087` | PL5 |
| R6 | P3 | `TestTreeHasNoControllingTerminal_0087` | PL6 |
| R7 | P1 | `TestNormalEndLaddersLeftMember_0087`, `TestMCPServerExitLaddersMembers_0087` (run again at P3, R76) | PL7a, PL7b |
| R8 | P3, P4 | P3: `TestSubreaperNeverReapsLeaderEarly_0087`; P4: `TestSweepEndsTokenEscaper_0087`, `TestEndedUnsupervisedEntryFindsEscaper_0087` (record pass 6, 2026-12-16) | P3: R63's PL63; P4: PL8a, PL8b, PL8c, PL8d (record pass 6, 2026-12-16) |
| R9 | P1 | `TestTerminalBoundedAfterCancel_0087`, `TestTerminalTimeoutBounded_0087` | PL9a, PL9b |
| R10 | P1 | `TestMCPCallCancel_0087` | PL10 |
| R11 | P1 | `TestMCPBlockedWriteStopsServer_0087`, `TestMCPBlockedWriteTimeout_0087` | PL11a, PL11b |
| R12 | P1 | `TestMCPCallCancel_0087/resource_read`, R11's test, resource variant | PL10, PL11a |
| R13 | P1, P3 | P1: `TestMCPStopEndsTree_0087` (run again at P3, R76); P3: `TestMCPServerTreeShape_0087`, `TestSupervisorGraceFromArgs_0087/mcp` | P1: PL13c; P3: PL13a, PL13b |
| R14 | P1 | `TestReadRegularRefusesFIFO`, `TestReadRefusesFIFO`, `TestGrepSkipsFIFO` (as built) | PL14 |
| R15 | P1 | `TestEveryKindReturnsAfterCancel_0087` (run again at P3, R76; kept green by 0076 P7, Prerequisites) | PL15 |
| R16 | P3 | `TestSupervisorRelaysStatus_0087` | PL16a, PL16b |
| R17 | P3 | `TestSupervisorPinnedAcrossUpdate_0087`, `TestSupervisorFallbackUnsupervised_0087` | PL17a, PL17b |
| R18 | P3 | `TestSupervisorKilledAloneProvesThenLadders_0087` | PL18a, PL18b |
| R23 | P2 | `TestScopeTree_0087` | PL23 |
| R24 | P2 | `TestScopeHandlesShareOneTable_0087`, `TestNilScopeRegistersNothing_0087` | PL24a, PL24b |
| R25 | P2 | `TestScopeLatchStopsLateRun_0087` | PL25 |
| R26 | P1, P3 | `TestBashTermBeforeKill` (as built), `TestBashCancelEndsTree_0087` (run again at P3, R76) | P1: PL26b; P3: PL26a |
| R27 | P1 | `TestBashTimeoutEndsTree_0087` (run again at P3, R76) | PL26b |
| R28 | P2 | 0076's `TestMinionReleased_0076/no_call_after_claim`, `TestMinionLifecycle_0076/claimant_held` (as built) | 0076's PL446, PL464a |
| R29 | P2 | `TestSessionCloseStopsScope_0087` | PL29 |
| R30 | P2 | `TestAgentCloseStopsEveryScope_0087` | PL30 |
| R31 | P2 | `TestExitSetStopsAndWaits_0087` | PL31a, PL31b |
| R32 | P3 | `TestSecondSignalLeavesNoTree_0087` | PL32 |
| R33 | P3 | `TestSupervisorStopsTreeOnParentDeath_0087`, `TestJobDiesWithGobble_0087` (Windows), R71's `TestPdeathsigEndsLeader_0087` | PL32, PL33a, PL33b |
| R34 | P4 | `TestSweepProvesAndKills_0087` | PL34a, PL34b |
| R35 | P3 | every Unix test of P1 and P3, on the Linux machine (`--no-wsl` or `--race`) | each test's own plants, run there |
| R36 | P3 | every Unix test of P1 and P3, on this macOS machine | each test's own plants, run there |
| R37 | P6 | R4's tests | PL4 |
| R39 | P1, P3 | `TestStopAfterEndIsNoop_0087`, `TestSignalNeverAfterReap_0087` | PL39a, PL39b (acp-go-sdk2's record from P3, R76) |
| R40 | P1, P3 | `TestGroupSignalsBeforeReap_0087` | PL40 (acp-go-sdk2's record from P3, R76) |
| R41 | P1 | `TestEPERMPerMemberFallback_0087` | PL41 (acp-go-sdk2's record from P3, R76) |
| R42 | P4 | R34's test, `TestSweepReusedPidNotSignalled_0087` | PL42 |
| R43 | P4 | `TestSweepRunsOffStartupLogOnly_0087` | PL43a, PL43b |
| R44 | P4 | `TestLedgerOwnerGoneByLock_0087` | PL44a, PL44b |
| R45 | P4 | `TestLedgerFailureWarnsAndContinues_0087` | PL45a, PL45b |
| R46 | P4 | `TestLedgerEntryBeforeWait_0087` | PL46 |
| R47 | P4 | `TestSweepOtherNamespaceReportOnly_0087` | PL47 |
| R48 | P5 | `TestPsListsRuns_0087`, `TestPsResultRoundTrip_0087` | PL48a, PL48b |
| R49 | P5 | `TestStuckWarningAndReport_0087` | PL49a, PL49b |
| R50 | P4 | R43's test (the start-up line and its counts) | PL50 |
| R52 | P3 | `TestSupervisorPassesStreams_0087` | PL52 |
| R53 | P1 | `TestCommandTimeout`, `TestDefaultMaxTimeout` (as built), `TestMCPDefaultTimeout_0087` | PL53a, PL53b |
| R54 | P1, P3 | P1: `TestLadderGracePerKind_0087`; P3: `TestSupervisorGraceFromArgs_0087/shell` and `/mcp`, `TestBashTermBeforeKill` (as built) | P1: PL54b (acp-go-sdk2's record from P3, R76); P3: PL54 |
| R55 | P4 | `TestLedgerEntryRemovedAtEnd_0087` (supervised and macOS trees), `TestEndedUnsupervisedEntryFindsEscaper_0087` (record pass 6, 2026-12-16: an unsupervised Linux tree's entry kept, marked ended, until the next start's sweep has scanned it) | PL55; PL8c, PL8d |
| R56 | P0 | `make check-records` (this PLAN pairs with the MADR by number and slug) | PL56 |
| R57 | P3 | `TestSupervisorProtocol_0087`, `TestSupervisorPassesArgvEnvDir_0087` | PL57a, PL57b, PL57c |
| R58 | P3 | `TestStubbornSupervisorKilled_0087` | PL58 |
| R59 | P3 | `TestSupervisorDispatch_0087`, `TestUnhookedHostRunsUnsupervised_0087` | PL59a, PL59b |
| R60 | P3, P4 | P3: `TestRunDirectoryLockedBeforeRename_0087`; P4: `TestScannerSkipsEntryUnderLiveSupervisor_0087` | P3: PL60a; P4: PL60b |
| R61 | P3 | `TestSupervisorSignals_0087` | PL61a, PL61b, PL61c, PL61d |
| R62 | P1, P3 | `TestLadderContinuesStoppedMember_0087` | PL62 (acp-go-sdk2's record from P3, R76) |
| R63 | P3 | `TestSubreaperNeverReapsLeaderEarly_0087` | PL63 |
| R64 | P2, P3 | `TestStuckThresholdPerKind_0087` (P3 adds `/supervised_shell`) | PL64 |
| R65 | P3 | `TestToolInheritsNoSupervisorPipe_0087`, `TestSupervisorClosesToolStdio_0087` | PL65a, PL65b |
| R66 | P1, P3 | `TestNoteExitAttach_0087` | PL66a, PL66b (acp-go-sdk2's record from P3, R76) |
| R67 | P1 | `TestLadderSeesZombieOnlyGroupAsEmpty_0087` | PL67 (acp-go-sdk2's record from P3, R76) |
| R68 | P3 | `TestTreeUnderSupervisorEveryUnix_0087` | PL68 |
| R69 | P3 | `TestSupervisorStripsSentinel_0087` | PL69 |
| R70 | P0, P3 | P0: the measurements, recorded; P3: `TestSupervisorCost_0087` (build tag `probe`) | PL70 |
| R71 | P3 | `TestUnsupervisedTreeShape_0087`, `TestPdeathsigStartSurvivesThreadExit_0087`, `TestPdeathsigEndsLeader_0087`, `TestSupervisorHasNoPdeathsig_0087` | PL71a, PL71b, PL71c |
| R72 | P5 | `TestPsListsEveryKind_0087` | PL72 |
| R73 | P2, P3, P4, P5 | `TestWarnLinesLogOnly_0087`, a subtest per line source in its phase: P2 the carrier and P1's ladder lines (R41, R82, R83, R84); P3 R17, R18, R57, R58, R80, R85, R90; P4 R45, R81, R86; P5 R49 | PL73 |
| R74 | P2 | `TestExitReportLogOnly_0087` | PL74 |
| R75 | P3 | `TestTreeLadderSupervisorFromSDK_0087` | PL75 |
| R76 | P3 | `TestLadderMovedToSDK_0087`; R7's, R13's P1, R15's, R26's and R27's tests run again against the export | PL76 |
| R77 | P0, P3 | P0: measured alone; P3, if taken: `TestSupervisorGOMAXPROCSOne_0087` | PL77 |
| R78 | P0, P3 | P0: measured alone; P3, if taken: `TestSupervisorReturnsHeap_0087` | PL78 |
| R79 | P0, P3 | P0: the inittrace sums; P3, if taken: `TestLazyInit_0087` | PL79 |
| R80 | P3 | `TestSupervisorLinkMatchesRunningImage_0087` | PL80a, PL80b |
| R81 | P4 | `TestSweepOtherBootOrMachine_0087` (record pass 6, 2026-12-16: adds "same kernel UUID, other host UUID") | PL81a, PL81b, PL81c (record pass 6, 2026-12-16) |
| R82 | P1 | `TestLadderUnlistableGroupFailsSafe_0087` | PL82 (acp-go-sdk2's record from P3, R76) |
| R83 | P1 | `TestLinuxGroupSignalRefusedFallback_0087`, `/partial_delivery` | PL83a, PL83b (acp-go-sdk2's record from P3, R76) |
| R84 | P1, P2, P3 | `TestSurvivorOfSIGKILLReported_0087` (P2 adds the `stuck` state; P3 the supervisor's `stuck` line) | PL84a (acp-go-sdk2's record from P3, R76); PL84b (P3) |
| R85 | P3 | `TestSubreaperReapsAdoptedDuringTree_0087` | PL85a, PL85b |
| R86 | P4 | `TestLedgerEntryBeforeStart_0087` | PL86 |
| R87 | P2 | `TestExitSetLatchesTable_0087` | PL87 |
| R88 | P2 | `TestExitSetWaitsLongestServerBound_0087` | PL88 |
| R89 | P3 | `TestHookRefusesSentinelWithoutPipes_0087` | PL89 |
| R90 | P3 | `TestSupervisorSetupRefused_0087` | PL90a, PL90b |

## Verification

* Each phase's gates, with host and exit code, in the execution record; each plant's failing line quoted.
* g4r on the Linux machine and this macOS machine for every new concurrent test of the phase.
* P7: every row's test on its OS in one run per host, `make race` on the Linux machine, `make preflight` on the three hosts.
* The MADR's Confirmation holds: no wall-clock deadline decides a test, timer rows on a fake clock, `go test`'s `-timeout` the only
  bound.

## Rollout and Rollback

* Each phase lands as its own commits, after its gates; the owner commits and pushes. A phase is reverted by reverting its commits;
  P1's behaviour change (a command whose leftover child ignores SIGTERM now waits up to `killGrace` more at a normal end, and that
  child ends) is named in the release notes of the release that carries it.
* The `acpext` tag (P5) and the acp-go-sdk2 tag (P3 or P6) are additive and are not withdrawn; a revert of the gobble phase that moved
  `go.mod` to them moves it back.
* No flag gates any of it, by the owner's standing ruling against backward-compatibility engineering.

## Execution Record

Nothing executed. P0 and P1 are placed between 0076 P6b (committed `fbf1679`) and 0076 P7; P2 to P7 follow 0076 P15.

Record pass 6, 2026-12-16 (records only, nothing executed): R8 and R55 amended for the owner's ruling "Keep the ended entry (Recommended)" (an unsupervised Linux tree's entry kept, marked ended, until the next start's sweep has scanned it; test `TestEndedUnsupervisedEntryFindsEscaper_0087`, plants PL8c and PL8d, built in P4); R81's macOS machine id fixed to `IOPlatformUUID` through `gethostuuid(2)` (P0 probes it; plant PL81c). The map still holds 84 lines.

Each pass of a phase is numbered here, `P<n> pass <k>`, with its base, gates and plants (Rules, "Passes"; record pass 5).
