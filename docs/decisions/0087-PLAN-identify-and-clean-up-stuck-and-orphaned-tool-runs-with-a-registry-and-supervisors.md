---
status: in-progress
date: 2026-12-26
associated-madr: "0087-MADR-identify-and-clean-up-stuck-and-orphaned-tool-runs-with-a-registry-and-supervisors.md"
---
<!-- markdownlint-disable MD013 MD024 MD033 MD036 MD060 -->

# Implement the run registry, the ladder at every end, supervisors on every Unix, and the start-up sweep for stuck and orphaned tool runs

*(2026-12-16: approved by the owner with the MADR's acceptance, AskUserQuestion, quoted exactly with its label: **"Accept; build P0, P1 next (Recommended)"**. P0 then P1 build next, each a fresh builder, before gobble-cli's 0076 P7 (0076 R467); P2 to P7 wait for 0076 P15 and their own gates.)* *(2026-12-18: "0076 P15" is superseded; read "0089 P14" — 0076 was superseded by 0089 on 2026-12-17. P1 is built and committed as `5cc4f77`.)* *(2026-12-19, record pass 8, the owner: "After 0089 P5 (Recommended)" and "Merge P6 into P3": P2 starts once 0089 P5 is committed; P2 to P4 run beside 0089 P6 to P13; P5 and P7 keep 0089 P14; P6 is merged into P3.)*

Associated MADR: [0087-MADR-identify-and-clean-up-stuck-and-orphaned-tool-runs-with-a-registry-and-supervisors.md](0087-MADR-identify-and-clean-up-stuck-and-orphaned-tool-runs-with-a-registry-and-supervisors.md)

*(2026-12-16: written at the MADR's record pass 4, on the owner's rulings of 2026-12-10 and 2026-12-16, which the MADR quotes in its
rows and in its pass-4 note. `proposed`: the MADR is `proposed` with three rows open (R73 to R75), and nothing here runs until the
owner accepts the MADR after a missing-case review, approves this PLAN and says `proceed`, `execute the plan` or `do phase N`.)*

*(2026-12-18, record pass 7, a re-ground only; no phase ran, no code changed. gobble-cli at `1a9ae0f` (`main`, clean tree); the MADR was
accepted 2026-12-16. **0076 is superseded by 0089** (2026-12-17): this PLAN's "after 0076 P15" is now "after 0089 P14"; its gates are
0089-PLAN's (numbers unchanged but g10); its 0076 references below are re-pointed or annotated, not rewritten; 0076's text quoted in the
execution record stays as history. go-shared's claims checker landed at ~~`313ca28` (its Amendment R accepted)~~ [record pass 8: `edded0b`, 2026-12-16, its symbol mode at `8c381df`, 2026-12-19; `313ca28` is the records commit that accepted Amendment R], so g10 applies from P2 on.
The acp-go-sdk2 export the P3 phase waits on is now written: 0064-MADR and 0064-PLAN (2026-12-18, `proposed`, in acp-go-sdk2,
uncommitted); no 0087 row, test or plant changes because of it. Citation audit: every `path:line` in this PLAN and in the MADR was
re-resolved against the trees at this pass (gobble-cli `1a9ae0f`, acp-go-sdk2 `9f34f17`, go1.27.5 `GOROOT`, x/sys `v0.49.0`, MCP go-sdk
`v1.8.0`, go-selfupdate-lib `v1.26.4`); nothing cited is missing, and the only drift is where the text already records a moved base.)*

*(2026-12-19, the MADR's record pass 8, records only, on the owner's rulings of 2026-12-19 (the MADR's "Record pass 8, 2026-12-19"):
pass 7's facts corrected and its edits kept, "Fix the errors, then commit (Recommended)"; R28 and R30 re-decided against 0089 and R49
re-opened as Q26, "Re-decide now in 0087's record pass (Recommended)", with 0089's RS3 handled in P2 through R28; P2 after 0089 P5,
"After 0089 P5 (Recommended)", P2 to P4 beside 0089 P6 to P13; P6 merged into P3, "Merge P6 into P3", its number retired; acp-go-sdk2's
0064 rulings recorded in the pins and Prerequisites. ~~P5 also waits for Q26's ruling.~~ [Q26 ruled later in pass 8, "Both: abandoned and late reports (Recommended)": R49 decided.] ~~The map holds 85 decided rows; R49's line is
kept, marked open.~~ The map holds 86 decided rows, R49's line decided. The execution record's entry "Record pass 8, 2026-12-19" lists each change.)*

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
0076 P7 *(built, `5cc4f77`; 0076 was superseded by 0089 on 2026-12-17)*; the rest follows 0089 P14 (R56) *(record pass 8, R56 amended: P2 to P4 follow 0089 P5 and run beside 0089 P6 to P13; P5 and P7 follow 0089 P14)*.

## Scope

### In scope

* The ~~66~~ ~~84~~ ~~86~~ 85 decided rows of the MADR *(record pass 5; 2026-12-16, P1 pass 2's review: R91 and R92 added, built in P2; record pass 8, 2026-12-19: R49 re-opened as Q26, so 85 decided and R49 built in P5 once ruled; Q26 ruled later in pass 8, "Both: abandoned and late reports (Recommended)", so 86 decided)*, each by the test and the plant the rows-to-tests map names, in the phase it names.
* The probes the MADR's Confirmation names, pass 4's included, run in P0 outside the repository, their output recorded here.
* The dated notes the MADR's "Records this changes" assigns to gobble's own records: 0037-MADR (P1), 0005-MADR (P5), 0002-PLAN Phase 8
  and 0031-MADR (~~P6~~ P3, record pass 8), 0004-MADR's package map and `docs/architecture.md` (the phases that add packages, and P7).
* The docs the MADR's "Docs, in the same phase as the code" names, each in the phase that changes what it describes.

### Out of scope

* ~~The MADR's open rows, R73 (Q23), R74 (Q24) and R75 (Q25), until the owner rules them; the phase each one touches names it as a
  Need. P0 and P1 need none of them.~~ *(Record pass 5: none is open; the owner ruled Q23 to Q25 on 2026-12-16, and R73 to R75
  are mapped below. Pass 4's "P0 and P1 need none of them" did not hold: R41, in P1, named R73's line.)*
* The out-of-scope rows R19, R20, R21, R22, R38 and R51, and the follow-ups the MADR lists (the elapsed-time tests' rewrite, R22's
  `models.json` command).
* Any change to 0076's or 0089's records, acp-go-sdk2's or go-shared's: each is named below as a hand-off or a prerequisite for its own writer.

## Base and pins

| Source | Pinned at | Note |
| :--- | :--- | :--- |
| gobble-cli | `1a9ae0f` (`main`) | P1 (`5cc4f77`) is in; go1.27.5 (`go.mod:3`); latest tag `v0.13.0`; acpext `v0.7.0`. Each phase re-grounds at its own base (Rules). |
| acp-go-sdk2 | `v1.38.0` | gobble's requirement today; 0064-MADR/PLAN (2026-12-18, `proposed`) export `proctree`; P3 ~~and P6 need~~ needs the tag those records cut (Prerequisites) *(record pass 8: P6 merged into P3; the owner's 0064 rulings put the tag at `v1.39.0`, expected, after 0064's review, one fix pass and build; its floor rises to Go 1.27, which gobble's `go 1.27.5` meets; its HEAD `9f34f17` is `v1.38.0-6-g9f34f17`)*. |
| go-selfupdate-lib | `v1.26.4` | `selfupdate/replace_unix.go:56` is `root.Rename` (R17's premise). |
| `golang.org/x/sys` | `v0.49.0` | `PidfdOpen`, `PidfdSendSignal`, `Waitid`, `PIDFD_NONBLOCK`, `SysctlKinfoProcSlice`. |
| go-shared | ~~`313ca28` or later~~ `8c381df` or later *(record pass 8)* | `scripts/plant.py` (g11) and `scripts/check_claims.py` (g10; ~~Amendment R accepted, committed at `313ca28`~~ *record pass 8: added at `edded0b`, its symbol mode at `8c381df`; `313ca28` is Amendment R's records commit*); run from the sibling checkout (0089 carries 0076's R288). |

## Prerequisites and hand-offs

| Item | Owner of the change | Needed by | State at ~~`3e16518`~~ `1a9ae0f`, 2026-12-19 *(record pass 8)* |
| :--- | :--- | :--- | :--- |
| go-shared's claims checker (g10), "Build the checker first" (the owner, 2026-12-16) | go-shared's record and its writer | this PLAN runs g10 from P2 on; before then, re-ground by hand (Rules). The checker landed: go-shared ~~`313ca28` (Amendment R accepted)~~ `edded0b`, its symbol mode `8c381df` *(record pass 8)* | landed (`edded0b`, 2026-12-16) |
| 0089 P5 committed (R56, the owner, 2026-12-19: "After 0089 P5 (Recommended)") *(record pass 8)* | 0089's builder | P2 | 0089 not started (its P0 waits for go-shared's P3d commit) *(2026-12-25, record pass 11: P5a and P5b committed (by `36dbb7f`); P5c built, uncommitted, at `1331f71`; P5d not started; P2 waits for P5d's commit and for R101 to R108's rulings)* |
| Q26 (R49) ruled *(record pass 8)* | the owner | P5 | ruled 2026-12-19 ("Both: abandoned and late reports (Recommended)") |
| ~~The order: 0087 P0 and P1 after 0076 P6b and before 0076 P7~~ *(met at `5cc4f77`; 0076 was superseded by 0089 on 2026-12-17, so the "before P7" gate no longer exists)* | 0076's writer (0076-MADR R467; committed); history | — | met |
| ~~R75 (Q25) ruled~~ | the owner | P3 | ruled 2026-12-16, option 1, "Tree start, ladder, supervisor (Recommended)" (record pass 5) |
| The acp-go-sdk2 record exporting what R75 rules — `0064-MADR-export-the-process-tree-and-supervisor.md` and `0064-PLAN-export-the-process-tree-and-supervisor.md` in acp-go-sdk2 `docs/decisions/`, 2026-12-18, `proposed`, uncommitted — and the owner's tag; `go.mod` moved to it | acp-go-sdk2's writer (written); the owner tags | P3 (the tag); ~~P6~~ P3 *(record pass 8: P6 merged)* (the tag's no-breakaway option) | written (proposed); `internal/proctree` exports nothing yet *(record pass 8, the owner's 0064 rulings, relayed by the coordinator: the exported tree adopts gobble's API, `Attach(*os.Process)`, `Watch`, `End(grace) Report`, with acp-go-sdk2's `agentproc` and `clienthost` moved onto it; acp-go-sdk2's floor rises to Go 1.27, so `bytes.CutLast` ports unchanged; a missing-case review and one fix pass, then its build and the owner's tag, `v1.39.0` expected)* |
| An `acpext` change with `_gobble/ps`'s method and type, and the owner's tag, the next free minor (R72) | this PLAN's P5, then the owner | P5's root code | `acpext/v0.7.0` latest; 0086 P1, parked, also wants `v0.8.0` |
| A dated pointer, on 0089's carrier of 0076's R419 (the expiry warning and `<minions>` list), naming 0087's R49 *(record pass 8: 0089's X5 retires R419's expiry; the pointer goes on the 0089 rows Q26's ruling names, L3 and T11 under its option 1)* | 0089's writer (0076 superseded by 0089) | P5 | written 2026-12-19 on 0089-MADR's L3 and T11 rows (record pass 8, after Q26's ruling) |
| 0089 P6 keeps R15's test, `TestEveryKindReturnsAfterCancel_0087`, green and PL15 caught: 0089-PLAN P6 states it ("0087's `TestEveryKindReturnsAfterCancel_0087` (its R15) stays green and its PL15 caught, since this phase rewrites the loop it observes") | 0089's writer (its own PLAN commits to it) | 0089 P6, the phase that rewrites the loop this test observes | written (0089-PLAN) |
| 0064-PLAN P2/P3 carry R76's moved plants (PL39a, PL39b, PL40, PL41, PL54b, PL62, PL66a, PL66b, PL67, PL82, PL83a, PL83b, PL84a), each with a test that catches it, the recording hook as a seam, and R75's host parameters; its execution record shows each moved test green and each moved plant caught on the Linux machine and this macOS machine at the tag gobble requires (record pass 5) | acp-go-sdk2's writer | P3's entry | written (0064-PLAN P2 and P3); not executed |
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
* **Beside 0089** *(record pass 8, R56, the owner: "After 0089 P5 (Recommended)")*. P2 to P4 run while 0089 P6 to P13 are built,
  with disjoint files and serialised commits. Each phase's re-ground compares its Files with those of the 0089 phase in flight
  (0089-PLAN's Files blocks) and records the comparison; a file in both is a stop (Stops), resolved by the owner, never by editing
  around the other stream. Commits land one at a time: a phase re-grounds on the other stream's last commit before its own commit.
  The two streams' heavy runs queue per host through `run-on-host` and `run-heavy`, one at a time per host.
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

The gate numbers are 0089-PLAN's ("The gate set", [0089-PLAN](0089-PLAN-minions-as-in-process-tasks-projected-over-acp.md), which reuses 0076-PLAN's numbering), run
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

*(Done 2026-12-16; P1 followed at `5cc4f77`. 0076 was superseded by 0089 on 2026-12-17; the phase ran between 0076 P6b and the point where 0076 P7 would have started.)*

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

*(Built and committed as `5cc4f77`, ~~2026-12-17~~ 2026-12-16 [record pass 8: the commit's date]; two passes; see the execution record.)*

**Goal.** R7, R9, R11 and R15, and what they rest on, with gobble as the ladder runner of every Unix tree (R56): the code the supervisor
and the unsupervised path reuse later.

**Needs.** P0's exit; ~~R11's Windows order confirmed by P0's probe~~ *(2026-12-16: met by the owner's ruling "Unix order on Windows too", which sets R11's order the same on every OS; P0's probe showed the Windows close wakes the write; see "Deviation ruling, 2026-12-16" in the Execution Record)*.

**Files.** `internal/proctree/` (the ladder: SIGTERM and SIGCONT, the group listed with zombies dropped through `/proc` and
`kern.proc.pgrp`, the grace on an injected clock, SIGKILL, the reap after the last group signal; wait without reaping, `waitid`
`WNOWAIT` on Linux and `kqueue` `NOTE_EXIT` on darwin with `ESRCH` read as the exit; the darwin signal mutex; the macOS `EPERM`
per-member fallback; a recording hook for tests; *record pass 5:* `KillGrace` and `WaitDelay` (Rules), the Linux `EPERM`
fallback through pidfds and the listing after the SIGKILL (R83), the fail-safe on a failed listing (R82), the wait after the SIGKILL
and the off-call reap (R84), and the report of what the ladder could not do, returned as a value (R73)), `tool/builtin/shell.go` (`stop` and the normal end through the ladder; `runTerminal`'s
bounded requests), `mcpclient/proc.go` (the stop: stdin, `StopGrace`, the ladder with `StopTimeout`; ~~Windows: the job first~~ *(2026-12-16: the same order on every OS, R11; Windows terminates the job at the ladder's place; the recording seam of R11's order assertion)*),
`mcpclient/tool.go` and `mcpclient/resources.go` (the `context.AfterFunc` stop), their tests; `docs/decisions/0037-MADR-…` (a dated note
on its item at `:390`); the docs that describe stopping a command. *(2026-12-16, P1 pass 1's deviation, the owner's ruling "Name
exports, add conn.go (Recommended)": and `mcpclient/conn.go`, about 5 lines keeping each stdio connection's transport, so that the
`AfterFunc` stop reaches the stopper; `internal/proctree`'s exported names are those the MADR's note of the same date lists. See
"Deviation ruling, 2026-12-16 (P1 pass 1 stopped before its code)" in the Execution Record.)*

**Steps.**

1. The ladder and the waits in `internal/proctree`, with their tests first (R40, R62, R66, R67, R39, R41; record pass 5: R54's `TestLadderGracePerKind_0087`,
   R82, R83, R84), on both Unix machines.
2. The shell: cancel, timeout and normal end through the ladder (R7, R26, R27); R53's and R14's as-built tests run again.
3. The MCP server's stop through the ladder (R13's gobble half, R7's server case); R4's Windows job tests.
4. The client terminal's bounds (R9).
5. The MCP blocked write (R11), its resource variant (R12) and the cancel (R10), per OS. *(2026-12-16: R11's order, close then stop, the same on every OS, asserted through the recording seam.)*
6. R15's per-kind test over the three bounds; no `agent` change.
7. The 0037-MADR note; the docs rows.

**Rows.** R4, R7, R9, R10, R11, R12, R13 (`TestMCPStopEndsTree_0087`, PL13c), R14, R15, R26 (PL26b), R27, R39, R40, R41, R53, R62, R66,
R67 *(record pass 5: and R54 (`TestLadderGracePerKind_0087`, PL54b), R82, R83, R84 (PL84a); R27 with PL26b only;
R41's, R82's, R83's and R84's lines wait for P2's carrier, R73)*. **Gates.** g1, g2, g3, g4, g4r, g6, g7, g8, g9, g10 (once go-shared's checker has landed; before it, the re-ground by hand),
g11, g13, g15, g16. **Exit.** The criterion above; once P1 is committed, 0076 P7 may start (0076-MADR R467's entry check) *(record pass 5: and 0076 P7 keeps R15's test
green, Prerequisites)* *(~~2026-12-17~~ 2026-12-18, record pass 7 [record pass 8: the note's date; P1's commit is dated 2026-12-16]: P1 committed as `5cc4f77`; 0076 was then superseded by 0089, whose P6 carries the R15 guard — this need is met by 0089-PLAN's own record)*. **Size.** M.

### P1b. Thread-aware liveness in `internal/proctree` (record pass 9, 2026-12-22)

**Needs.** The MADR `accepted` again after record pass 9, this phase approved, the owner's word. P1 committed (met). Runs before
P2 and beside 0089 under "Beside 0089": its files are disjoint from 0089's.

**Files.** `internal/proctree/tree_linux.go` (`readStat` computes `ended` from one read; `listGroup` and `signalMember` use it),
`internal/proctree/tree_windows.go` (`End`'s freeze, snapshot, per-member handles, bounded wait, `Survivors`), a test seam for
the `/proc` root; tests `internal/proctree/ladder_0087_linux_test.go`, `internal/proctree/fuzz` seeds where `readStat` is fuzzed
(or a new `FuzzReadStat_0087`), `internal/proctree/tree_test.go` (the `zmain` helper mode), `internal/proctree/job_0087_windows_test.go`,
`mcpclient/fixture_0087_test.go` (the holder's `main_thread_exited` and `multithreaded` modes), `mcpclient/stop_0087_test.go`.
`tree_darwin.go` and `tree_unix.go` do not change: every Unix caller goes through `sys.list` and `signalMember`.
*(Record pass 10, 2026-12-22:)* `internal/proctree/seams.go` too (`Report.NoHandle`, R99; a listing that returns unreadable
pids with their error for `ListErr`, R98), and `tree_windows.go`'s `Attach` (a `SYNCHRONIZE` handle kept, R100) and `Release`
(a released flag `End` reads, R100). `tree_unix.go` changes only if the listing's error is carried through it to `ListErr`.

**The deterministic fixture.** A helper mode, `zmain`: `init` locks the main goroutine to the main thread; the mode ignores
SIGTERM, starts a goroutine locked to its own thread that holds the FIFO (or pipe) and sleeps, writes its pid, then ends the main
thread alone with `syscall.RawSyscall(SYS_EXIT, 0, 0, 0)` (`exit`, not `exit_group`). The Go runtime survives it, and
`/proc/<pid>/stat` reads `Z` with `num_threads` 2 or more for as long as the test wants: no timing, no load. Each test reads that
state before it goes on and fails, never skips, when the fixture does not reach it. The `multithreaded` holder spins 8 locked
threads.

**Steps.**

1. Re-ground the MADR's cited lines at HEAD: `internal/proctree/tree_linux.go:45`, `:63`-`:89`, `:86`, `:122`;
   `tree_unix.go:163`-`:227`, `:274`-`:292`; `tree_windows.go:104`-`:116`; `mcpclient/stop_0087_test.go:208`. A cite that
   moved is corrected in the record first.
2. R93: `readStat` reads field 20 from the same buffer as the state; `procStat.zombie` becomes `ended` (`Z` or `X`, and
   `num_threads` 1 or less); `TestProcessEndedRule_0087` and the fuzz seeds.
3. R94 and R96: the `zmain` helper; `TestLadderZombieLeaderWithThreadsIsLive_0087`; `TestLinuxPerMemberSignalsZombieLeaderWithThreads_0087`.
4. R13 and R95: `TestMCPStopEndsTree_0087/main_thread_exited` and `/multithreaded_holder`.
5. R97: `End` on Windows as the row says; `TestJobEndWaitsForMembers_0087`, `TestJobFreezeRefusesLateChild_0087`,
   `TestJobMemberSurvivorNamed_0087`.
   *(Record pass 10, 2026-12-22:)*
   * R93 (M5): the `Z`/0 and `X`/0 cases in `TestProcessEndedRule_0087`.
   * R98 (M1): only `ENOENT` or `ESRCH` means ended; the error cases in `TestProcessEndedRule_0087`;
     `TestLadderUnreadableMemberFailsSafe_0087`.
   * R97 (M5): `TestJobEndWaitsBeyond64_0087`.
   * R92 (M6): `End`'s leader wait bounded by `WaitDelay`; `TestWindowsEndBoundedAfterTerminate_0087`.
   * R99 (M3): `TestJobPidListGrows_0087`, `TestJobEnumerationFailsSafe_0087`, `TestJobMemberNoHandleNamed_0087`.
   * R100 (M4): `TestAttachEndWaitsForMembers_0087`, `TestEndAfterReleaseWaitsLeaderOnly_0087`.
   * R85 (M2): nothing in P1b. gobble has no supervisor before P3. Its `zmain` adopted-child case,
     `TestSubreaperReapsAdoptedDuringTree_0087/zmain_adopted`, is written at P3 against the export.
6. Plants, each on a scratch clone, each seen failing, logged with its row:

   | Plant | Row | Change | Caught by | Host |
   | :--- | :--- | :--- | :--- | :--- |
   | PL93 | R93 | `num_threads` read from a second, separate read (`/proc/<pid>/status` `Threads:`) | `TestProcessEndedRule_0087` | the Linux machine |
   | PL94 | R94 | the `Z`-only rule restored in `readStat` | `TestLadderZombieLeaderWithThreadsIsLive_0087` | the Linux machine |
   | PL13d | R13 | the `Z`-only rule restored in `readStat` | `TestMCPStopEndsTree_0087/main_thread_exited` | the Linux machine |
   | PL96 | R96 | `signalMember` skips a `Z` main thread | `TestLinuxPerMemberSignalsZombieLeaderWithThreads_0087` | the Linux machine |
   | PL97a | R97 | `End` waits until the job's `ActiveProcesses` is 0 | ~~`TestJobEndWaitsForMembers_0087`~~ `TestJobEndWaitsBeyond64_0087` *(2026-12-23, the owner: "Catch it with the 64-handle test (Recommended)"; caught there in P1b pass 1, "[R97] End returned without waiting on the 70th member")* | the Windows laptop |
   | PL97b | R97 | no freeze before the snapshot | `TestJobFreezeRefusesLateChild_0087` | the Windows laptop |
   | PL93b | R93 | `num_threads == 1` in place of `<= 1` (record pass 10, M5) | `TestProcessEndedRule_0087` (`Z`/0, `X`/0) | the Linux machine |
   | PL98a | R98 | any stat read error read as ended, as built (record pass 10, M1) | `TestProcessEndedRule_0087` (`EACCES`), `TestLadderUnreadableMemberFailsSafe_0087` | the Linux machine |
   | PL98b | R98 | a `readUID` failure drops the pid, as built (M1) | `TestProcessEndedRule_0087` (no `Uid:` line) | the Linux machine |
   | PL97c | R97 | only the first batch of 64 handles waited (M5) | `TestJobEndWaitsBeyond64_0087` | the Windows laptop |
   | PL97d | R97 | a member not signalled by `WaitDelay` left out of `Survivors` (M5) | `TestJobMemberSurvivorNamed_0087` | the Windows laptop |
   | PL92 | R92 | the unbounded leader wait restored (M6) | `TestWindowsEndBoundedAfterTerminate_0087` | the Windows laptop |
   | PL99a | R99 | one pid-list query, `ERROR_MORE_DATA` ignored (M3) | `TestJobPidListGrows_0087` | the Windows laptop |
   | PL99b | R99 | a failed freeze or list ignored (M3) | `TestJobEnumerationFailsSafe_0087` | the Windows laptop |
   | PL99c | R99 | a member `OpenProcess` refuses dropped silently (M3) | `TestJobMemberNoHandleNamed_0087` | the Windows laptop |
   | PL100a | R100 | an `Attach` tree's `End` waits for nothing, as built (M4) | `TestAttachEndWaitsForMembers_0087` | the Windows laptop |
   | PL100b | R100 | `End` after `Release` freezes and lists (M4) | `TestEndAfterReleaseWaitsLeaderOnly_0087` | the Windows laptop |

7. Gates: pre-add (`gofmt`, golangci-lint) on the changed packages; `go test ./internal/proctree/ ./mcpclient/` on this macOS
   machine; the Linux tests and plants through `run-on-host --need linux --no-wsl` (`--race` with `-race`); the Windows tests
   and plants through `run-on-host --need windows`; the new tests and `TestMCPStopEndsTree_0087` under
   `-race -count=50` with `GOMAXPROCS=2` on this macOS machine and on the Linux machine (R95, and the fleet's rule for new timing
   tests); `TestJobEndWaitsForMembers_0087` with `-count=50` on the Windows laptop.

**Rows.** R13 (its sub-tests), R93, R94, R95, R96, R97 *(record pass 10: and R92, R98, R99, R100)*. **Exit.** No blocker; every
row above tested; PL93, PL94, PL13d, PL96, PL97a and PL97b caught *(record pass 10: and PL93b, PL98a, PL98b, PL97c, PL97d,
PL92, PL99a to PL99c, PL100a and PL100b)*; the race repeats green; the cites re-grounded. **Size.** ~~S~~ M *(record pass 10:
seventeen plants and two more Windows paths)*.

### P2. The registry, the scopes and the exit set (after 0076 P15 — superseded: after ~~0089 P14~~ 0089 P5, record pass 8)

**Needs.** ~~0089 P14 (0089-PLAN; 0076 was superseded by 0089 on 2026-12-17) complete~~; P1's exit. ~~*(The gate is unchanged in substance — the whole minions build lands first — not in reference.)*~~ *(Record pass 8, 2026-12-19, R56 amended, the owner: "After 0089 P5 (Recommended)": 0089 P5 committed, the phase that rewrites the closes, cancel, exit and `Shutdown` and deletes the claims, the expiry, `endTurns` and `endRuns`, so R28's and R30's anchors exist and nothing P2 builds on is about to be deleted. P2 runs beside 0089 P6 to P13 under the rule "Beside 0089".)* *(2026-12-25, record pass 11, the owner: **"Records now, build after P5d (Recommended)"**: "0089 P5" is P5a to P5d; P2 waits for 0089 P5d's commit, and for the owner's rulings on the MADR's open rows R101 to R108 (Q27 to Q34, "Re-ground and review (2026-12-25)"), each of which places its test and plant in P2 or P5 once ruled. At `1331f71` P5a to P5c are built and uncommitted and P5d has not started. P2 also re-runs 0089's `TestClientExit_0089/deaf_minion_closes_clean` and `…/print_mode_close` as guards: the exit set's wait stays outside `Agent.Close` (0089 L21).)*

**Files.** `internal/procreg/` (new: the process-wide table, scope handles, the latch, `StopAll`, the stuck state on an injected clock; *record pass 5:* the table's logger, R73, and its latch at the exit set's
start, R87),
`tool/tool.go` (the scope interface, with R73's `Log` *(record pass 5)*, and the `tool.Env` field), `mcpclient` (the `Options` field), `acpserver` (each session's handle,
a server's in its root's; `session/close` and `Agent.Close` run `StopAll`; *record pass 8:* a minion run's scope stopped and latched when the run's stop signal closes, R28 and 0089's RS3, wired where `acpserver` holds the run's node, and `Agent.Close`'s `StopAll` after the trees' `exitWait`, R30), `internal/cli` (the exit set after `Agent.Close`; *record pass 5:* its wait, R88, and its report, R74),
`tool/builtin/shell.go` and `mcpclient/proc.go` (register each tree), `internal/archtest` and 0004-MADR's package map (the new
package's edges), `docs/architecture.md`. ~~*(2026-12-16, P1 pass 2's review: and `internal/proctree/` (`tree_linux.go`,
`tree_darwin.go`, `tree_windows.go`, `seams.go`'s `Report`), with `tool/builtin/shell.go`, for R91 and R92.)*~~ *(2026-12-21, the owner, D1, "Add both to 0064 now (Recommended)": R91's and R92's ladder code is acp-go-sdk2's 0064 P2; gobble's P2 keeps neither `internal/proctree/` nor R91's shell reading, which moves to P3 once the export's `Report.Status` exists.)*

**Steps.** The table and handles with their tests (R23, R24, R25); registration from the shell and the server (R1); the close paths
(R29, R30); the exit set (R31); the stuck state per kind (R64, R2); ~~R28's 0076 tests run again~~ *(record pass 8: R28 as re-decided, which is how this phase handles 0089's RS3: a stopped run's scope runs `StopAll` at its stop signal, `TestStopAllJoinsStoppedRun_0087` with PL28a and PL28b, and 0089's `TestMinionCancelEndsToolTree_0089` and `TestMinionClose_0089/deaf_tool_abandoned` run again as guards; R30's `StopAll` after the trees' wait, PL30b)*. *(Record pass 5: R73's carrier, with the lines P1's ladder returns (R41, R82,
R83, R84); R84's `stuck` state; the exit set's latch (R87), its wait (R88) and its report (R74).)*

**Rows.** R1, R2, R23, R24, R25, R28, R29, R30, R31, R64 *(record pass 12: and R102, R103, R104, R105, R106)* *(record pass 5: and R73, R74, R84, R87, R88)* ~~*(2026-12-16, P1 pass 2's
review: and R91, the survivor's exit status, and R92, Windows's bounded wait after the job's termination)*~~ *(2026-12-21, D1: R91 moves to P3 and R92 to acp-go-sdk2's 0064 P2; neither is built in this phase)*. **Gates.** g1, g2, g3, g4, g4r, g6, g7, g8, g9, g10, g11, g13, g15, g16.
**Exit.** The criterion above *(record pass 8: including R28's `TestStopAllJoinsStoppedRun_0087` green with PL28a and PL28b caught, R30's PL30b caught, and the Files comparison with the 0089 phase in flight recorded, "Beside 0089")*. **Size.** M.

**Follow-ups from P1 pass 2's review (2026-12-16), for P2, each with where it stands at P1's end:**

* (a) R84's survivor note in the shell's result has no test: `tool/builtin/shell.go:125-126` (`withNote`); R91's test covers it.
* (b) R66's test reads only a hook event `warn` for PL66b, P1 having no log: `internal/proctree/ladder_0087_darwin_test.go:48`; P2 points
  it at R73's log line.
* (c) A stop whose process survives SIGKILL adds one `WaitDelay` (`internal/proctree/tree_unix.go`, the ladder's wait after SIGKILL),
  which equals R64's margin exactly; P2 makes that boundary explicit in R64's thresholds and its test.
* (d) The survivors' note is lost on a cancel (`tool/builtin/shell.go:121`, the cancel returns before it), and `mcpclient` ignores
  `End`'s report (`mcpclient/proc.go:112`); both are R73's carrier work.
* (e) `Exit()` returns a nil channel on a tree made by `Attach` (`internal/proctree/tree_unix.go:63`, `tree_windows.go:99`); P1 calls
  it only on `Watch`'s trees, and P2 makes it a closed or documented case. *(2026-12-25, record pass 11: moved; at `1331f71`
  the Windows `Exit` is `internal/proctree/tree_windows.go:109`, and `t.exit` is set only by `Watch`, `:98`; the Unix line
  holds.)*

**Record pass 12 steps (2026-12-25; the owner's rulings on R102 to R106, run in this phase's order, each red then green and its plant caught):**

* **Step 0.** P2 starts when 0089 P5d is committed; re-ground the cites of R101 to R108 at that HEAD first.
* **R103, first (`internal/proctree/tree_windows.go`, joined to P2's Files for this step only; D1's exclusion is lifted for it, and the guard goes to acp-go-sdk2 at P3 with 0064's export, R76).** Add a mutex and a `released` flag to `Tree`: `End` (`:121`) takes the lock; if `released` it waits on the leader alone (R100, unchanged); otherwise it does its freeze, list and terminate (`endJob`, `:134`) under the lock and its wait outside it; `Release` (`:358`) takes the lock, sets `released`, closes the handle only when no `End` is in progress, and returns an error during an `End`. `TestEndAfterReleaseWaitsLeaderOnly_0087` stays as R100 asserts it. Test `TestEndReleaseConcurrent_0087` (Windows, `-race -count=50`, mac420 and mac419 by `run-on-host`); plants PL103a, PL103b.
* **R104, with it.** A test helper advances the fake clock by `WaitDelay` after `End`'s `wait` event (`tree_windows.go:146`); every P2 Windows leg on the fake clock (R31, R28 `abandoned`, R64) uses it; `TestWindowsEndFailSafeAdvances_0087`, plant PL104 (a listing failure through `jobOps`). Production unchanged; a pointer to 0089's B25 Windows leg goes in through 0089's follow-ups.
* **R105, R106, R102 (`internal/procreg`, `acpserver`).** The scope made for a run already stopped is made latched (`queued_cancelled`, PL28d). `StopAll` skips a run already stopping and walks deepest first, R29's too (`depth2_cascade`, a depth-2 case of `TestSessionCloseStopsScope_0087`; PL28e, PL29b). A terminal released off the close stays listed until `Agent.afterCloseRelease`'s end, with no second release and no exit-set wait, and R74's report names it (`terminal_release_off_close`, PL28c).
* **Exit.** R102 to R106's tests green, their plants caught, and the P2 exit above.

### P3. The supervisor on every Unix, and the unsupervised path

**Needs.** P2's exit; ~~R75 ruled; under R75's options 1 and 2,~~ 0064-MADR and 0064-PLAN (gobble's dependency, 2026-12-18) accepted and the owner's tag, and `go.mod` moved to it in
this phase; ~~R73 ruled for R17's line~~ *(record pass 5: R75 and R73 were ruled on 2026-12-16; R75's option 1 makes the record
and the tag this phase's needs, and R76 adds that acp-go-sdk2's execution record shows each moved test green and each moved plant
caught at that tag, on the Linux machine and this macOS machine)*. *(Record pass 8, 2026-12-19: "Merge P6 into P3": the same tag
carries R5's no-breakaway option, which this phase now uses; the tag is `v1.39.0`, expected, after 0064's review, one fix pass and
build, its API gobble's own, `Attach(*os.Process)`, `Watch`, `End(grace) Report`, and its floor Go 1.27, which gobble's `go 1.27.5`
meets; `go.mod` moves from `v1.38.0` to it once, here, verified first with `GOPROXY=direct go list -m -versions` on the module; P3
runs beside 0089 P6 to P13 under "Beside 0089".)* *(2026-12-21, acp-go-sdk2 0064 accepted, the owner: "Accept; build it (Recommended)", after its record pass 3: this phase needs the acp-go-sdk2 tag `v1.39.0` carrying 0064, with execution record P2 showing the moved tests green and the moved plants caught, and the API names gobble calls: `proctree.EndGroup(pgid, grace, proof) Report`, `ErrProofFailed`, `StartLocked(cmd, opts...) (*Tree, error)` (D2) and `Report.Status` (D1); `go.mod` moves to the tag, verified with `GOPROXY=direct go list -m -versions`.)* *(2026-12-22, record pass 9: the tag is `v1.39.1`, carrying 0064 L37 and L38, R93 to R97's rule; `v1.39.0` keeps the `Z`-only rule.)*

**Files.** `cmd/gobble/main.go` (the hook called first, R59); the hook's package and the supervisor's code where R75 rules (under its
option 1, acp-go-sdk2's exported package, gobble keeping the call; under options 2 and 3, `tool/supervise`, beta, and
`internal/proctree`) *(record pass 5: option 1 ruled, so the export's package and no `tool/supervise`; `internal/proctree` loses
P1's ladder, R76, and keeps `KillGrace`, `WaitDelay` and, ~~until P6, its Windows start~~ [record pass 8: no Windows start; P6's merge moves it to the export here])*; *(record pass 8, P6's Files:)* `internal/proctree/tree_windows.go` (the Windows start through the export, its `OpenProcess` path removed), and dated notes on `docs/decisions/0002-PLAN-…` Phase 8's sub-bullet and on `docs/decisions/0031-MADR-…`'s finding; the supervisor's start, protocol, signal handling, Linux subreaper and name, lean dispatch (R57, R61, R63, R65,
R69, R70); `tool/builtin/shell.go` and `mcpclient/proc.go` (start through the supervisor; the unsupervised fallback with `Setsid` and
the Linux locked `Pdeathsig` start, R71; ~~the Linux token scan for unsupervised trees, R8~~ *(record pass 5: none at a tree's end; R8's scan is the
sweep's, P4)*); the run directory, locked then renamed, and
the macOS hard link (R60's first half, R17); about six test packages' `TestMain` (the hook); gobble's own heavy initialisers made
lazy as P0 found them (R70); `internal/archtest`, 0004-MADR's package map, `docs/architecture.md`, the SDK docs of the hook.

**Steps.**

*(Record pass 5.)* First, R76's move: `go.mod` to the tag *(2026-12-22, record pass 9: `v1.39.1`; P1b's change is deleted with the rest of P1's ladder; R93 to R97's gobble tests run again against the export as integration guards, and PL93, PL94, PL96, PL97a and PL97b move to 0064's P5 by R76's rule)* *(2026-12-22, record pass 10: so do PL13d, PL93b, PL98a, PL98b, PL97c, PL97d, PL99a to PL99c, PL100a, PL100b and PL92, as the rows-to-tests map lists; R85's `/zmain_adopted` case is written here, its plant acp-go-sdk2's PL-L37e)*; each plant's home listed by R76's rule in the execution record,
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
8. *(Record pass 8, 2026-12-19, "Merge P6 into P3": P6's steps, unchanged.)* gobble's Windows tree start through the export, with the
   no-breakaway option (R4, R5); `internal/proctree/tree_windows.go`'s `OpenProcess` path removed; R5's test with the export's
   late-assignment seam; R4's tests again (R37), on the Windows laptop (g16); the dated notes on 0002-PLAN Phase 8's sub-bullet and on
   0031-MADR's finding.

*(2026-12-21, D1 to D5, acp-go-sdk2 0064 record pass 3.)* Added to this phase: R91's shell reading of `Report.Status` and `TestSurvivorStatusReported_0087` against the export (moved from P2); R18's `proof` function for `EndGroup` (start time compared, a recorded 0 being no proof) and PL18c; R61's wider signal set and `/proc/self/comm` name, and R16's exit 2 after a fatal signal; R58's bound at `grace + 2 × WaitDelay` with PL58b and R64's `/supervised_shell` threshold moved by one `WaitDelay`; R71's start through `StartLocked`. From 0064's review m13: use the SDK's `proctree.WaitDelay`, not gobble's own; handle `proctree.Prepare`'s new error at `mcpclient/proc.go:49` and `tool/builtin/shell.go:92` (errcheck); alias one of the two `proctree` imports where a file needs both; R80 names the one-token build id (printable ASCII, no spaces, at most 256 bytes).

**Rows.** R3, R6, R8, R13, R16, R17, R18, R26, R32, R33, R35, R36, R39, R40, R52, R54, R57, R58, R59, R60 (first half), R61, R63, R65,
R66, R68, R69, R70, R71 *(record pass 5: and R64, R73, R75, R76, R77 to R79 as P0 decided, R80, R84, R85, R89, R90; R8's subreaper
case)* *(record pass 8: and R5 and R37, from P6)*. **Gates.** g1, g2, g3, g4, g4r, g6, g7, g8, g9, g10, g11, g12, g13, g14, g15, g16. **Exit.** The criterion
above *(record pass 8: including R5's `TestJobHoldsEarlyGrandchild_0087` and R37's run of R4's tests green on the Windows laptop, PL5 and
PL4 caught there, and the Files comparison with the 0089 phase in flight recorded, "Beside 0089")*. **Size.** L *(record pass 8: with
P6's S merged in, the largest phase)*.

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
g13, g14, g15, g16. **Exit.** The criterion above *(record pass 8: and the Files comparison with the 0089 phase in flight recorded, "Beside 0089")*. **Size.** M.

### P5. The views: `/ps`, the stuck warning and the model's sentence

**Needs.** P4's exit; ~~R73 and R74 ruled~~ *(record pass 5: ruled 2026-12-16)*; the 0089 R419-carrier pointer (Prerequisites). *(Record pass 8, 2026-12-19: and 0089 P14 complete, the gate R56's amendment leaves on P5; ~~Q26 ruled, R49 being open; the pointer on the 0089 rows Q26's ruling names.~~ Q26 ruled 2026-12-19, R49 decided; the pointer is written on 0089-MADR's L3 and T11.)*

**Record pass 12 steps (2026-12-25; the owner's rulings on R101, R107, R108):** R107's table keeps a closed session's latched scope until its last run ends (`TestPsListsRuns_0087/reloaded_root_lists_abandoned`, PL48c, after 0089 P5d's L14). R108's "was stuck" mark stays on the entry after its untrack until `reconcileMinions` reads it, and 0089 L3's close line names each call not ended with its state (`abandoned_stuck_after_abandon`, `abandon_log_names_stopping_call`, PL49g, PL49d restated). R101's report at the cancel's bound names any unfinished call, added where 0089 P5c stores the returned status (`minionTask.awaitTurn`, "Beside 0089"; `foreground_bound_report`, PL49e).

**Steps.**

1. `acpext`: `_gobble/ps`'s method and typed result, with `TestPsResultRoundTrip_0087`; g13's `check-acpext-deps`; g16 with
   `acpext`'s suite. The owner tags the next free minor tag (R72); `go.mod` moves to it in this phase.
2. `/ps` and `_gobble/ps` in `acpserver` and the line CLI (R48, R72); ~~R74's exit report as ruled~~ *(record pass 5: R74 is P2's, built with the exit set)*.
3. The stuck warning, the expiry warning's and `<minions>`'s naming, and the report's sentence (R49), its lines where R73 rules. *(Record pass 8: R419's expiry warning does not exist under 0089; this step builds R49 as Q26 rules it, and R49's test and plants are written then.)* *(Q26 ruled later in pass 8, "Both: abandoned and late reports (Recommended)": two report paths. The abandoned run's reconciled report in this process (0089 L14) and the late report of a `Stopping` run (T11, T13) carry the sentence for a call `stuck` by R64; 0089's L3 abandonment log line, naming the stuck call, replaces the expiry warning (log only, R73); a reconcile in a later process (L10) carries none. Tests and plants: the R49 map line.)*
4. A dated note on 0005-MADR's `/ps` (R72); the user guides of `/ps` and stopping a command.

**Rows.** R48, R49, R72; ~~R73 and R74 once ruled (rows added to the map then)~~ *(record pass 5: R73's P5 line, R49's; R74 is
P2's)*. **Gates.** g1, g2, g3, g4, g4r, g6, g7, g8, g9, g10,
g11, g13, g15, g16. **Exit.** The criterion above. **Size.** M.

### ~~P6. Windows: the suspended start from acp-go-sdk2~~ (merged into P3, record pass 8)

*(2026-12-19, record pass 8, the owner: "Merge P6 into P3". P6 used the same acp-go-sdk2 tag as P3 and touched one file; its steps,
rows (R5, R37), Files and exit are P3's step 8, rows and exit now. The number P6 is retired and not reused; P7 keeps its number. The
text below is kept as written.)*

~~**Needs.** P5's exit; the tag under 0064 (or its successor) carrying R5's no-breakaway option; `go.mod` moved to it in this phase.~~

~~**Steps.** gobble's Windows tree start through the export; `internal/proctree/tree_windows.go`'s `OpenProcess` path removed; R5's
test with the export's late-assignment seam; R4's tests again (R37); dated notes on 0002-PLAN Phase 8's sub-bullet and on 0031-MADR's
finding.~~

~~**Rows.** R5, R37. **Gates.** g1, g2, g3, g6, g7, g9, g10, g11, g13, g15, g16. **Exit.** The criterion above. **Size.** S.~~

### P7. Acceptance and the docs sweep

**Needs.** *(Record pass 8, 2026-12-19.)* P5's exit (P6 being merged into P3); 0089 P14 complete (R56).

**Steps.** Every row's test on the OS it is about, in one run per host (`run-on-host --need linux --no-wsl`, *record pass 5*, `run-on-host --need darwin`,
`run-on-host --need windows`); every plant's record checked present; R51's premise re-checked against 0089 P6's batches (the MADR's
M-h note); the docs sweep against every row (`docs/architecture.md`, the user guides, the SDK docs of the hook, what macOS cannot
reach); this PLAN `complete` when every acceptance criterion holds.

**Gates.** Every gate; g6 on the three hosts; g4's `make race`. **Exit.** The criterion above. **Size.** S.

## Rows-to-tests map

One line per decided row of the MADR, ~~84~~ ~~86~~ 85 rows *(2026-12-16, P1 pass 2's review: R91 and R92 added, P2's)* *(record pass 8, 2026-12-19: R28 and R30 re-mapped as re-decided; R49 open, its line kept and marked so; R5 and R37 moved from P6 to P3)* *(record pass 5; pass 4's map held 66, each of which is here with its pass-4 test and plant except where the row's pass-5 text changed it: R2, R8, R27, R54, R64, R70)*; each test is new unless the MADR marks it as built. A row in two phases is tested in
both: in P1 or P2 with gobble as the ladder runner, from P3 with the supervisor and the export. From P3 a plant of moved code is acp-go-sdk2's
record's (R76, Rules), marked so below; gobble's own test of its row stays and runs again against the export. R77 to R79's P3 tests and
plants are written only for a cut P0's numbers take.

| Row | Phase | Tests | Plants |
| :--- | :--- | :--- | :--- |
| R1 | P2 | `TestEveryTreeTracked_0087/root`, `/minion` | PL1 |
| R2 | P2 | `TestStuckRunsEverySession_0087/root`, `/minion`, `/minion_depth2` | PL2 |
| R3 | P3 | `TestShellTreeShape_0087` | PL3b, PL3d |
| R4 | P1 | `TestJobEndsGrandchild_0087`, `TestJobDiesWithGobble_0087` | PL4 |
| R5 | ~~P6~~ P3 (record pass 8) | `TestJobHoldsEarlyGrandchild_0087` | PL5 |
| R6 | P3 | `TestTreeHasNoControllingTerminal_0087` | PL6 |
| R7 | P1 | `TestNormalEndLaddersLeftMember_0087`, `TestMCPServerExitLaddersMembers_0087` (run again at P3, R76) | PL7a, PL7b |
| R8 | P3, P4 | P3: `TestSubreaperNeverReapsLeaderEarly_0087`; P4: `TestSweepEndsTokenEscaper_0087`, `TestEndedUnsupervisedEntryFindsEscaper_0087` (record pass 6, 2026-12-16) | P3: R63's PL63; P4: PL8a, PL8b, PL8c, PL8d (record pass 6, 2026-12-16) |
| R9 | P1 | `TestTerminalBoundedAfterCancel_0087`, `TestTerminalTimeoutBounded_0087` | PL9a, PL9b |
| R10 | P1 | `TestMCPCallCancel_0087` | PL10 |
| R11 | P1 | `TestMCPBlockedWriteStopsServer_0087`, `TestMCPBlockedWriteTimeout_0087` (each also asserts, on every OS, that the stop's recording seam read exactly `close-stdin`, then `stop-tree`) | PL11a, PL11b (the tree stopped before the close, every OS), PL11c (the close removed, every OS) *(2026-12-16: the old PL11b, Windows closing before the job, is withdrawn)* |
| R12 | P1 | `TestMCPCallCancel_0087/resource_read`, R11's test, resource variant | PL10, PL11a |
| R13 | P1, P3 | P1: `TestMCPStopEndsTree_0087` (run again at P3, R76); P3: `TestMCPServerTreeShape_0087`, `TestSupervisorGraceFromArgs_0087/mcp` | P1: PL13c; P3: PL13a, PL13b |
| R14 | P1 | `TestReadRegularRefusesFIFO`, `TestReadRefusesFIFO`, `TestGrepSkipsFIFO` (as built) | PL14 |
| R15 | P1 | `TestEveryKindReturnsAfterCancel_0087` (run again at P3, R76; kept green by 0089 P6, Prerequisites) | PL15 |
| R16 | P3 | `TestSupervisorRelaysStatus_0087` *(2026-12-21, D4: and a case per signal of R61's set: the supervisor exits 2 after its `exit` line, gobble logs it as an end by that signal, not R57's failure)* | PL16a, PL16b |
| R17 | P3 | `TestSupervisorPinnedAcrossUpdate_0087`, `TestSupervisorFallbackUnsupervised_0087` | PL17a, PL17b |
| R18 | P3 | `TestSupervisorKilledAloneProvesThenLadders_0087` *(2026-12-21, D3: gobble's integration guard against `EndGroup`)* | ~~PL18a, PL18b~~ moved to acp-go-sdk2 `0064-PLAN-export-the-process-tree-and-supervisor.md` (acp-go-sdk2), P2 (D3); PL18c (gobble's `proof` leaves the start time uncompared) |
| R23 | P2 | `TestScopeTree_0087` | PL23 |
| R24 | P2 | `TestScopeHandlesShareOneTable_0087`, `TestNilScopeRegistersNothing_0087` | PL24a, PL24b |
| R25 | P2 | `TestScopeLatchStopsLateRun_0087` | PL25 |
| R26 | P1, P3 | `TestBashTermBeforeKill` (as built), `TestBashCancelEndsTree_0087` (run again at P3, R76) | P1: PL26b; P3: PL26a |
| R27 | P1 | `TestBashTimeoutEndsTree_0087` (run again at P3, R76) | PL26b |
| R28 | P2 | ~~0076's `TestMinionReleased_0076/no_call_after_claim`, `TestMinionLifecycle_0076/claimant_held` (as built; 0076 superseded by 0089 on 2026-12-17, the tests remain in tree)~~ *(record pass 8, re-decided:)* `TestStopAllJoinsStoppedRun_0087/stopping`, `/abandoned` (0089's RS3); 0089's `TestMinionCancelEndsToolTree_0089` and `TestMinionClose_0089/deaf_tool_abandoned`, run again as guards | ~~0076's PL446, PL464a~~ PL28a, PL28b; 0089's PLB25, PLL3a |
| R29 | P2 | `TestSessionCloseStopsScope_0087` | PL29 |
| R30 | P2 | `TestAgentCloseStopsEveryScope_0087` (record pass 8: and its order after the trees' wait) | PL30, PL30b (record pass 8) |
| R31 | P2 | `TestExitSetStopsAndWaits_0087` | PL31a, PL31b |
| R32 | P3 | `TestSecondSignalLeavesNoTree_0087` | PL32 |
| R33 | P3 | `TestSupervisorStopsTreeOnParentDeath_0087`, `TestJobDiesWithGobble_0087` (Windows), R71's `TestPdeathsigEndsLeader_0087` | PL32, PL33a, PL33b |
| R34 | P4 | `TestSweepProvesAndKills_0087` | PL34a, PL34b |
| R35 | P3 | every Unix test of P1 and P3, on the Linux machine (`--no-wsl` or `--race`) | each test's own plants, run there |
| R36 | P3 | every Unix test of P1 and P3, on this macOS machine | each test's own plants, run there |
| R37 | ~~P6~~ P3 (record pass 8) | R4's tests | PL4 |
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
| R49 | P5 | `TestStuckWarningAndReport_0087`, a subtest per leg: `abandoned_reconciled_same_process` (the sentence in the reconciled report), `stopping_late_report` (the sentence in the late report), `abandon_log_names_stuck_call` (L3's line names the call; log only), `restart_reconcile_no_sentence` (L10), `not_stuck_no_sentence` *(decided, record pass 8, Q26: "Both: abandoned and late reports (Recommended)")* | PL49a: the sentence left out of the abandoned run's reconciled report; PL49b: left out of the late report; PL49c: written after a restart, or for a call not `stuck`; PL49d: the abandonment line without the call |
| R50 | P4 | R43's test (the start-up line and its counts) | PL50 |
| R52 | P3 | `TestSupervisorPassesStreams_0087` | PL52 |
| R53 | P1 | `TestCommandTimeout`, `TestDefaultMaxTimeout` (as built), `TestMCPDefaultTimeout_0087` | PL53a, PL53b |
| R54 | P1, P3 | P1: `TestLadderGracePerKind_0087`; P3: `TestSupervisorGraceFromArgs_0087/shell` and `/mcp`, `TestBashTermBeforeKill` (as built) | P1: PL54b (acp-go-sdk2's record from P3, R76); P3: PL54 |
| R55 | P4 | `TestLedgerEntryRemovedAtEnd_0087` (supervised and macOS trees), `TestEndedUnsupervisedEntryFindsEscaper_0087` (record pass 6, 2026-12-16: an unsupervised Linux tree's entry kept, marked ended, until the next start's sweep has scanned it) | PL55; PL8c, PL8d |
| R56 | P0 | `make check-records` (this PLAN pairs with the MADR by number and slug) | PL56 |
| R57 | P3 | `TestSupervisorProtocol_0087`, `TestSupervisorPassesArgvEnvDir_0087` | PL57a, PL57b, PL57c |
| R58 | P3 | `TestStubbornSupervisorKilled_0087` *(2026-12-21, D5: the clock passes `grace + 2 × WaitDelay`; a new case: `stuck` written at `grace + WaitDelay` is disarmed, not SIGKILLed)* | PL58, PL58b |
| R59 | P3 | `TestSupervisorDispatch_0087`, `TestUnhookedHostRunsUnsupervised_0087` | PL59a, PL59b |
| R60 | P3, P4 | P3: `TestRunDirectoryLockedBeforeRename_0087`; P4: `TestScannerSkipsEntryUnderLiveSupervisor_0087` | P3: PL60a; P4: PL60b |
| R61 | P3 | `TestSupervisorSignals_0087` *(2026-12-21, D4: a case per fatal signal sent with `kill`: dump on fd 2, SIGTERM before SIGKILL, `stuck` and `exit`, exit 2)* | PL61a, PL61b, PL61c, PL61d *(wording: `/proc/self/comm` not written, 0064's m13)* |
| R62 | P1, P3 | `TestLadderContinuesStoppedMember_0087` | PL62 (acp-go-sdk2's record from P3, R76) |
| R63 | P3 | `TestSubreaperNeverReapsLeaderEarly_0087` | PL63 |
| R64 | P2, P3 | `TestStuckThresholdPerKind_0087` (P3 adds `/supervised_shell`, *2026-12-21, D5: its threshold moves by one `WaitDelay`*) | PL64 |
| R65 | P3 | `TestToolInheritsNoSupervisorPipe_0087`, `TestSupervisorClosesToolStdio_0087` | PL65a, PL65b |
| R66 | P1, P3 | `TestNoteExitAttach_0087` | PL66a, PL66b (acp-go-sdk2's record from P3, R76) |
| R67 | P1 | `TestLadderSeesZombieOnlyGroupAsEmpty_0087` | PL67 (acp-go-sdk2's record from P3, R76) |
| R68 | P3 | `TestTreeUnderSupervisorEveryUnix_0087` | PL68 |
| R69 | P3 | `TestSupervisorStripsSentinel_0087` | PL69 |
| R70 | P0, P3 | P0: the measurements, recorded; P3: `TestSupervisorCost_0087` (build tag `probe`) | PL70 |
| R71 | P3 | `TestUnsupervisedTreeShape_0087`, `TestPdeathsigStartSurvivesThreadExit_0087`, `TestPdeathsigEndsLeader_0087`, `TestSupervisorHasNoPdeathsig_0087` *(2026-12-21, D2: the start is `proctree.StartLocked`; `TestPdeathsigStartSurvivesThreadExit_0087` unchanged)* | PL71a, PL71b *(wording unchanged; the SDK carries it)*, PL71c |
| R72 | P5 | `TestPsListsEveryKind_0087` | PL72 |
| R73 | P2, P3, P4, P5 | `TestWarnLinesLogOnly_0087`, a subtest per line source in its phase: P2 the carrier and P1's ladder lines (R41, R82, R83, R84); P3 R17, R18, R57, R58, R80, R85, R90; P4 R45, R81, R86; P5 R49 | PL73 |
| R74 | P2 | `TestExitReportLogOnly_0087` | PL74 |
| R75 | P3 | `TestTreeLadderSupervisorFromSDK_0087` | PL75 |
| R76 | P3 | `TestLadderMovedToSDK_0087` *(2026-12-21: also forbids a group ladder in `internal/proctree`)*; R7's, R13's P1, R15's, R26's and R27's tests run again against the export | PL76; *(2026-12-21)* PL18a, PL18b, PL91, PL92 also move to acp-go-sdk2 `0064-PLAN-export-the-process-tree-and-supervisor.md` (acp-go-sdk2), P2 |
| R77 | P0, P3 | P0: measured alone; P3, if taken: `TestSupervisorGOMAXPROCSOne_0087` | PL77 |
| R78 | P0, P3 | P0: measured alone; P3, if taken: `TestSupervisorReturnsHeap_0087` | PL78 |
| R79 | P0, P3 | P0: the inittrace sums; P3, if taken: `TestLazyInit_0087` | PL79 |
| R80 | P3 | `TestSupervisorLinkMatchesRunningImage_0087` | PL80a, PL80b |
| R81 | P4 | `TestSweepOtherBootOrMachine_0087` (record pass 6, 2026-12-16: adds "same kernel UUID, other host UUID") | PL81a, PL81b, PL81c (record pass 6, 2026-12-16) |
| R82 | P1 | `TestLadderUnlistableGroupFailsSafe_0087` | PL82 (acp-go-sdk2's record from P3, R76) |
| R83 | P1 | `TestLinuxGroupSignalRefusedFallback_0087`, `/partial_delivery` | PL83a, PL83b (acp-go-sdk2's record from P3, R76) |
| R84 | P1, P2, P3 | `TestSurvivorOfSIGKILLReported_0087` (P2 adds the `stuck` state; P3 the supervisor's `stuck` line) | PL84a (acp-go-sdk2's record from P3, R76); PL84b (P3) |
| R91 | ~~P2~~ P3 | `TestSurvivorStatusReported_0087` (P1 pass 2's review, 2026-12-16) *(2026-12-21, D1: gobble's consumer-side guard, run in P3 against `Report.Status`)* | ~~PL91~~ moved to acp-go-sdk2 `0064-PLAN-export-the-process-tree-and-supervisor.md` (acp-go-sdk2), P2 |
| R92 | ~~P2~~ acp-go-sdk2 0064 P2 | ~~`TestWindowsEndBoundedAfterTerminate_0087`~~ *(2026-12-21, D1: maps to the SDK's `TestWindowsEndBoundedAfterTerminate`)* | ~~PL92~~ moved to acp-go-sdk2 `0064-PLAN-export-the-process-tree-and-supervisor.md` (acp-go-sdk2), P2 |
| R85 | P3 | `TestSubreaperReapsAdoptedDuringTree_0087` | PL85a, PL85b |
| R86 | P4 | `TestLedgerEntryBeforeStart_0087` | PL86 |
| R87 | P2 | `TestExitSetLatchesTable_0087` | PL87 |
| R88 | P2 | `TestExitSetWaitsLongestServerBound_0087` | PL88 |
| R89 | P3 | `TestHookRefusesSentinelWithoutPipes_0087` | PL89 |
| R90 | P3 | `TestSupervisorSetupRefused_0087` | PL90a, PL90b |

### Record pass 12 rows (R101 to R108)

| Row | Tests | Plants | Phase |
| :--- | :--- | :--- | :--- |
| R101 | `TestStuckWarningAndReport_0087/foreground_bound_report` | PL49e | P5 |
| R102 | `TestStopAllJoinsStoppedRun_0087/terminal_release_off_close`; a case of `TestExitReportLogOnly_0087` | PL28c | P2 |
| R103 | `TestEndReleaseConcurrent_0087` (Windows); `TestEndAfterReleaseWaitsLeaderOnly_0087` kept (R100's) | PL103a, PL103b | P2 (proctree guard first; acp-go-sdk2's at P3) |
| R104 | `TestWindowsEndFailSafeAdvances_0087`; P2's Windows fake-clock legs | PL104 | P2 |
| R105 | `TestStopAllJoinsStoppedRun_0087/queued_cancelled` | PL28d | P2 |
| R106 | `TestStopAllJoinsStoppedRun_0087/depth2_cascade`; a depth-2 case of `TestSessionCloseStopsScope_0087` | PL28e, PL29b | P2 |
| R107 | `TestPsListsRuns_0087/reloaded_root_lists_abandoned` | PL48c | P5 |
| R108 | `TestStuckWarningAndReport_0087/abandoned_stuck_after_abandon`, `…/abandon_log_names_stopping_call` | PL49g, PL49d restated | P5 |

### Record pass 9 rows (P1b)

| Row | Tests | Plants | Phase |
| :--- | :--- | :--- | :--- |
| R93 | `TestProcessEndedRule_0087`, `FuzzReadStat_0087` seeds | PL93 | P1b |
| R94 | `TestLadderZombieLeaderWithThreadsIsLive_0087`, `TestMCPStopEndsTree_0087/main_thread_exited` | PL94 | P1b |
| R95 | `TestMCPStopEndsTree_0087/multithreaded_holder`, `-race -count=50`, `GOMAXPROCS=2`, macOS and Linux | none (PL94 plants its predicate) | P1b |
| R96 | `TestLinuxPerMemberSignalsZombieLeaderWithThreads_0087` | PL96 | P1b |
| R97 | `TestJobEndWaitsForMembers_0087`, `TestJobFreezeRefusesLateChild_0087`, `TestJobMemberSurvivorNamed_0087` | PL97a, PL97b | P1b |
| R13 | `TestMCPStopEndsTree_0087` and its two new sub-tests | PL13d (added) | P1b |
| R93 *(record pass 10, M5)* | `TestProcessEndedRule_0087` (`Z`/0, `X`/0) | PL93b | P1b |
| R97 *(record pass 10, M5)* | `TestJobEndWaitsBeyond64_0087`; `TestJobMemberSurvivorNamed_0087` | PL97c, PL97d | P1b |
| R92 *(record pass 10, M6)* | `TestWindowsEndBoundedAfterTerminate_0087` | PL92 | P1b, then the SDK's at P3 (D1) |
| R98 | `TestProcessEndedRule_0087` (error cases), `TestLadderUnreadableMemberFailsSafe_0087` | PL98a, PL98b | P1b |
| R99 | `TestJobPidListGrows_0087`, `TestJobEnumerationFailsSafe_0087`, `TestJobMemberNoHandleNamed_0087` | PL99a, PL99b, PL99c | P1b |
| R100 | `TestAttachEndWaitsForMembers_0087`, `TestEndAfterReleaseWaitsLeaderOnly_0087` | PL100a, PL100b | P1b |
| R85 *(record pass 10, M2)* | `TestSubreaperReapsAdoptedDuringTree_0087/zmain_adopted` | acp-go-sdk2's PL-L37e (R76) | P3 |

At P3, R76's rule moves PL93, PL94, PL96, PL97a and PL97b to acp-go-sdk2's 0064 P5 (PL-L37b, PL-L37a, PL-L37c, PL-L38a,
PL-L38b); the tests stay gobble's as integration guards. ~~PL13d stays gobble's (its test is gobble's).~~ *(2026-12-22,
record pass 10, M6: not so. PL13d changes `readStat`, which R76 moves to the export, and no `replace` may reach it from gobble,
so at P3 PL13d moves to acp-go-sdk2's PL-L37a, the same change. `/main_thread_exited` stays gobble's as an integration guard.)*
*(Record pass 10:)* At P3 the same rule moves PL93b, PL98a, PL98b, PL97c, PL97d, PL99a to PL99c, PL100a and PL100b to
acp-go-sdk2's PL-L37d, PL-L39a, PL-L39b, PL-L38c, PL-L38d, PL-L40a to PL-L40c, PL-L41a and PL-L41b. PL92 goes to the SDK's PL92.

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
* The `acpext` tag (P5) and the acp-go-sdk2 tag (P3 ~~or P6~~; record pass 8: P6 merged into P3) are additive and are not withdrawn; a revert of the gobble phase that moved
  `go.mod` to them moves it back.
* No flag gates any of it, by the owner's standing ruling against backward-compatibility engineering.

## Execution Record

~~Nothing executed yet. P0 and P1 ran (P0 2026-12-16, P1 `5cc4f77`); they were placed between 0076 P6b (committed `fbf1679`) and the point 0076 P7 would have held; P2 to P7 follow 0089 P14 (0076 superseded by 0089, 2026-12-17).~~ *(Record pass 8, 2026-12-19, correcting record pass 7's sentence, which contradicted itself.)* P0 and P1 have run: P0 on 2026-12-16 at base `ab46c97`, its entry "1. P0, pass 1" committed with P1's code; P1 in two passes, committed as `5cc4f77` on 2026-12-16. They ran between 0076 P6b (committed `fbf1679`) and the point 0076 P7 would have held. P2 to P4 follow 0089 P5 and run beside 0089 P6 to P13; P5 and P7 follow 0089 P14; P6 is merged into P3 (R56 as amended at record pass 8). Nothing after P1 has run.

Record pass 6, 2026-12-16 (records only, nothing executed): R8 and R55 amended for the owner's ruling "Keep the ended entry (Recommended)" (an unsupervised Linux tree's entry kept, marked ended, until the next start's sweep has scanned it; test `TestEndedUnsupervisedEntryFindsEscaper_0087`, plants PL8c and PL8d, built in P4); R81's macOS machine id fixed to `IOPlatformUUID` through `gethostuuid(2)` (P0 probes it; plant PL81c). The map still holds 84 lines.

Each pass of a phase is numbered here, `P<n> pass <k>`, with its base, gates and plants (Rules, "Passes"; record pass 5).

### 1. P0, pass 1, 2026-12-16

Base: gobble-cli `ab46c97` (`main`; only records differ from the PLAN's pin `3e16518`: `git diff --name-only 3e16518 ab46c97` lists
`docs/` files alone, so no source file moved). Builder: one pass, no build; P0 writes no product code, and this entry is the only
repository file it changed. Every probe program lives outside the repository, in a scratch directory (`<scratch>/0087-p0/`,
`probes/` for the fact probes, `clone/` for the gobble-sized builds, `logs/` for each run's saved output; none of it committed);
paths below are `<scratch>/...`. Go 1.27.5 on every host (the MADR's probes ran 1.27.4).

Hosts, from `run-on-host`'s own output (`pick-host` printed one target for `--need linux --no-wsl`, platform `linux/amd64`, no
distro, so no WSL distro was used): **this macOS machine** (darwin/arm64, 10 CPUs; one-minute load average 2.7 at the first run, 10.4
before the gobble-sized cost run, which includes this builder's own builds); **the Linux machine** (the native host, linux/amd64, 4
CPUs, kernel 7.0.0-48-generic); **the Windows laptop** (windows/amd64, 32 CPUs). Remote runs were
`run-on-host --need linux --no-wsl -- <command>` and `run-on-host --need windows -- <command>`; heavy runs here were
`run-heavy -- <command>`; one heavy run at a time per host. One read-only `ssh` to the Linux machine, before any probe, read
`uname -r`, `nproc`, `go version` and `sudo -n true` (exit 0); it ran nothing else.

**What P0 reads, verbatim from this PLAN at `ab46c97`** (P0's steps, rows, gates, exit and size):

> **Needs.** The MADR `accepted`, this PLAN approved, the owner's word. 0076 P6b committed (`fbf1679`: met).
>
> **Steps.**
>
> 1. Re-ground every `path:line` the MADR cites at P0's base, standard library and `x/sys` lines included, and record the result: the
>    count held, each moved line with its new number. A line whose meaning changed is a stop.
> 2. Repeat the MADR's probes on the hosts this PLAN builds on, outside the repository, and record their output here: the supervisor's
>    private memory (Linux `Private_Clean` plus `Private_Dirty`, macOS `phys_footprint`) and start overhead, minimal and gobble-sized
>    builds, at P0's base, on the native Linux machine (pass 3 ran on WSL2) and this macOS machine; darwin's `kern.proc.pgrp`; the
>    absent macOS environment read; a `NOTE_EXIT` attach on a confirmed zombie and on a reaped pid; the zombie-only group signal (Linux
>    success, macOS `EPERM`); a blocked pipe write woken by a close of its write end (Linux, macOS).
> 3. Run the probes the MADR names and did not run: a blocked synchronous pipe write on Windows, against a close of the write end and
>    against a terminated job (R11's order, PL11b); Kong's refusal of an unknown flag on the default command (R59); the `/proc` token
>    scan's cost ~~per tree end (R8)~~ at a start, for the sweep (R34; record pass 5: R8 runs no scan at a tree's end); a set-user-ID or file-capability leader's cleared `Pdeathsig`, unreadable `environ` and readable
>    start time (R33, R34), or, where the Linux machine allows no such binary to the user, the reason recorded and the owner told; the
>    `comm` of a process that executed `/proc/self/exe` (R61); an `open("/dev/tty")` with no controlling terminal (R6); the Linux
>    machine's kernel version against R8's 5.3 floor. *(Record pass 5:)* the group listing's cost per command end, `/proc` on Linux
>    and `kern.proc.pgrp` on darwin, for a group of one member and of a few dozen (R67, Q4's "one group listing per end"); on Linux,
>    a group signal to a group holding a member of another user, where the machine allows the user one (through `sudo`, recorded):
>    with an own-user member too it succeeds and the other's member lives, with none it fails with `EPERM` (R83); the machine and boot
>    ids, `/etc/machine-id` and `/proc/sys/kernel/random/boot_id` on Linux, ~~`kern.uuid`~~ and `kern.bootsessionuuid` on macOS (R81). *(record pass 6, 2026-12-16: macOS's machine id is `IOPlatformUUID` read through `gethostuuid(2)` by `syscall.Syscall` on `unix.SYS_GETHOSTUUID` (142; `x/sys` has no wrapper), not `kern.uuid`, which is the kernel build's id; the probe compares that read with `ioreg -rd1 -c IOPlatformExpertDevice` and with `kern.uuid`, which must differ on a machine where they do, and records whether the raw call works under the machine's sandboxing.)*
> 4. R70's measurements: `GODEBUG=inittrace=1 gobble --version` on both Unix machines, the heaviest initialisers listed by time and
>    allocation, gobble's own marked; the gobble-sized supervisor probe again with `GOMAXPROCS` 1 and one `debug.FreeOSMemory` after its
>    dispatch, private memory and start overhead before and after. *(Record pass 5: each cut measured alone, R77 and R78, and the
>    inittrace sums of gobble's own initialisers, R79; each cut's "taken" or "not taken" recorded by its row's rule, with the
>    figures.)*
> 5. A probe result that contradicts a decided row stops the phase (Rules).
>
> **Rows.** R56 (the pairing), R70's measurements *(record pass 5: and R77 to R79's)*. **Gates.** g7, g9. **Exit.** The criterion above; every probe recorded with host,
> command and output. **Size.** S.

#### Verdict

**P0 is STOPPED at step 3, by step 5**: the Windows blocked-write probe contradicts the premise of PL11b (row R11), which says
"if a close does not wake the blocked write there, the call does not return". On the Windows laptop a close wakes it, three trials
of three. Details, the three resolutions and the consequence are under "Stop" below. Every other probe agrees with the row resting
on it; R70's measurements are made and R77 to R79 are decided ("not taken", all three); P1 does not start until the owner rules the stop.

#### Step 1. Re-ground

`<scratch>/0087-p0/cites.py` extracts every `path:line` and `path:a-b` citation, and every bare `` `:N` `` continuation of one
(it takes the path of the last citation on its line), from the MADR and from this PLAN, resolves each path (the repository, GOROOT
`src/` of go1.27.5, `golang.org/x/sys@v0.49.0`, and `acp-go-sdk2@v1.38.0`, `go-selfupdate-lib@v1.26.4`,
`modelcontextprotocol/go-sdk@v1.8.0` from the module cache for the citations that name them), and prints the cited lines beside the
claim's own words (`<scratch>/0087-p0/cites.txt`, `cites.tsv`); each was read against its claim.

| Count | Result |
| :--- | :--- |
| 180 citations: 175 in the MADR, 5 in this PLAN (156 resolved by the script, 24 bare continuations the script could not place and which were placed and read by hand) | **179 held**, 1 moved |
| Held | Every repository line (`tool/builtin/shell.go:27`, `:30`, `:116`, `:137-148`; `mcpclient/proc.go:13-22`, `:42`; `mcpclient/tool.go:121-127`; `internal/proctree/tree_unix.go:14-16`, `:32-34`, `:42`; `internal/proctree/tree_windows.go:25-50`; `cmd/gobble/main.go:13-21`; `internal/cli/main.go:55-61`, `:516`; `go.mod:3` = `go 1.27.5`; the rest), the standard library's at go1.27.5 (`os/pidfd_linux.go`, `os/exec/exec.go`, `internal/poll/fd_windows.go:565-579`, `syscall/exec_*`, `runtime/signal_*`), `x/sys` v0.49.0 (`PidfdOpen`, `PidfdSendSignal`, `Waitid`, `PIDFD_NONBLOCK`, `SysctlKinfoProcSlice` and `SysctlKinfoProc`, `SysctlRaw`, `Kevent`, `SYS_GETHOSTUUID` = 142, `Gethostuuid` still under "TODO: wrap" in `syscall_bsd.go`), acp-go-sdk2 v1.38.0 (`internal/proctree/tree_unix.go:19-80`, `tree_windows.go:25-136`, `agentproc/agentproc.go:172`, `:177-179`), go-sdk v1.8.0 (`mcp/transport.go:25-30`, `:760-799`; `internal/jsonrpc2/conn.go:341`) and go-selfupdate-lib v1.26.4 (`selfupdate/replace_unix.go:56` is `root.Rename`) |
| Moved | `0086-MADR-live-prompt-queue-for-everything-that-asks-the-user.md`: the line the MADR cites as `:251` at `3e16518` and `:255` in the tree ("They ship in the next minor tag, `acpext/v0.8.0` unless another record takes that tag first") is `:255` at `ab46c97`; its `:251` is now the `agentCapabilities._meta.gobble.promptQueue` line. The MADR already gives both numbers; the citation needs the dated note that its `:255` is committed |
| Meaning changed | none: no stop |

The standard-library lines held at go1.27.5; the MADR's own note that `internal/poll/fd_windows.go` differs from go1.27.4's outside
the lines cited (a change at `:1481-1533`) is unchanged: `:1481` is a `WSASendMsg` line.

#### Step 2. The MADR's probes, repeated

Programs: `<scratch>/0087-p0/probes/` (`p0probe`, a subcommand per probe) and `<scratch>/0087-p0/clone/cmd/p0cost/` (a scratch
clone of gobble-cli at `ab46c97`, the cost probe; its `gobblesized` build tag links `internal/cli` as the MADR's probe did). Saved
logs are `<scratch>/0087-p0/logs/<host>-<probe>.log`, `<host>` = `darwin`, `linux` or `windows`.

Probe command lines (from `probes/`, or `clone/`): `run-on-host --need linux --no-wsl -- go run . <sub>`, `run-on-host --need windows -- go run . <sub>`;
on this machine `go build -o p0probe-darwin .` then `./p0probe-darwin <sub>`. Cost: `run-on-host --need linux --no-wsl -- go run [-tags gobblesized] ./cmd/p0cost -n 40 -label <minimal|gobble-sized>`
and `run-heavy -- go run [-tags gobblesized] ./cmd/p0cost -n 40 -label <...>`.

**The supervisor's cost** (the MADR's Probes method: the program re-executes itself as the supervisor, holding descriptors 3 and 4,
writes `boot` first in `main`, starts `sleep 30` in its own group, writes `ready`; private memory read 300 ms after `ready`; 40
runs after one warm-up per variant; the four variants interleaved run by run so that drift hits each alike; p90 is nearest rank;
overhead is the median `ready` time less the median `Start` of a direct `sleep 30`, 1.23 / 1.51 ms here, 0.30 / 0.36 ms on the Linux
machine; "spread" is the baseline's p90 less its median). Private memory: Linux `Private_Clean` plus `Private_Dirty`
(`smaps_rollup`); macOS `phys_footprint` from `footprint <pid>`'s header, in whole megabytes above 10 MB. Logs:
`darwin-cost-minimal.log`, `darwin-cost-sized.log`, `linux-cost-minimal.log`, `linux-cost-sized.log`.

| Build | Machine | Variant | Overhead, median (spread) ms | Private, median (spread) KiB | Resident, median KiB | Teardown, median ms |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| minimal (2.2 / 2.1 MB) | macOS | base | 15.88 (4.05) | 3201 (112) | 5056 | 1.16 |
| minimal | macOS | `GOMAXPROCS` 1 | 17.65 (2.71) | 3353 (88) | 5232 | 1.20 |
| minimal | macOS | `FreeOSMemory` | 15.77 (4.24) | 3785 (56) | 5664 | 1.20 |
| minimal | macOS | both | 18.03 (3.23) | 3753 (136) | 5632 | 1.19 |
| minimal | Linux | base | 2.87 (0.73) | 784 (48) | 2620 | 1.34 |
| minimal | Linux | `GOMAXPROCS` 1 | 3.15 (0.59) | 912 (24) | 2748 | 1.34 |
| minimal | Linux | `FreeOSMemory` | 3.43 (0.86) | 1036 (20) | 2880 | 1.35 |
| minimal | Linux | both | 3.45 (0.85) | 1138 (34) | 2990 | 1.33 |
| gobble-sized (17.9 / 19.0 MB) | macOS | base | 53.94 (5.32) | 12288 (1024) | 23144 | 1.57 |
| gobble-sized | macOS | `GOMAXPROCS` 1 | 54.69 (3.51) | 12288 (1024) | 23128 | 1.56 |
| gobble-sized | macOS | `FreeOSMemory` | 55.35 (3.76) | 13312 (0) | 23776 | 1.59 |
| gobble-sized | macOS | both | 55.11 (6.22) | 13312 (0) | 23760 | 1.55 |
| gobble-sized | Linux | base | 46.79 (8.22) | 7398 (914) | 21596 | 2.44 |
| gobble-sized | Linux | `GOMAXPROCS` 1 | 46.48 (13.96) | 7192 (1104) | 20824 | 2.52 |
| gobble-sized | Linux | `FreeOSMemory` | 47.28 (7.52) | 6602 (1254) | 20426 | 2.42 |
| gobble-sized | Linux | both | 48.23 (8.43) | 7182 (790) | 21000 | 2.50 |

Against the MADR's pass 3 (macOS 43.2 ms, 13 MiB; Linux on WSL2 21.5 ms, 8.3 MiB): macOS 53.9 ms and 12 MiB now (the machine was
loaded); the native 4-CPU Linux machine starts the gobble-sized supervisor in 46.8 ms against WSL2's 21.5 ms (pass 3 foresaw "somewhat
higher"), with 7.2 MiB private against 8.3. The minimal row on macOS (3.1 MiB, 15.9 ms) matches pass 3 (2.9 MiB, 15.2 ms).

Facts probes (`probes/`; subcommand named; every result agrees with the MADR's Probes section):

| Probe | Machine | Result |
| :--- | :--- | :--- |
| `pipewrite`: a goroutine blocked writing 4 MiB to a pipe nobody reads, its write end closed by another | Linux, macOS | write returns `file already closed`, 50 to 92 us (Linux, 5 trials), 73 to 217 us (macOS, 5 trials) after the close |
| `zombiegroup`, case A: leader exited and held unreaped, no other member | Linux | `kill(-pgid, 0)` and `kill(-pgid, SIGTERM)` succeed (3 of 3); after the reap `ESRCH`; the listing shows 1 member |
| same | macOS | both fail with `EPERM` (3 of 3); after the reap `ESRCH`; `kern.proc.pgrp` lists the 1 member |
| `zombiegroup`, case B: zombie leader and one live member | Linux, macOS | `kill(-pgid, 0)` and `SIGTERM` succeed, the member ends (3 of 3 on each); the listing shows 2, one live |
| `noteexit` (macOS): `kqueue` `EVFILT_PROC`/`NOTE_EXIT` on a child confirmed zombie (`p_stat` 5 and `ps` `Z`) | macOS | at once (0.02 to 0.05 ms), one event, flags `0x4011` (`EV_ERROR`), data 3 (`ESRCH`); the child is still a zombie afterwards (5 of 5) |
| same, on the reaped pid | macOS | the same event, flags `0x4011`, data 3 (5 of 5) |
| same, on a live child (`sleep 0.5`) | macOS | fires at its exit, 514 ms, flags `0x8031`, data 0 |
| `environ` (macOS): a child of the same user started with a token in its environment | macOS | `unix.SysctlRaw("kern.procargs2")` returns 33 bytes, no token, no `PATH=`; the raw `sysctl {CTL_KERN, KERN_PROCARGS2, pid}` with a 1 MiB buffer returns the same 33 bytes, no token; `ps eww -o pid=,pgid=,command=` prints no environment |
| `listcost`'s listing itself (macOS `kern.proc.pgrp`) | macOS | lists the group: 1, 2 and 36 members in the probes above and below |

**Step 2 stops on none of these.** The macOS and Linux lines match the MADR row for row (R67's zombie-only group, R39's kqueue, R33's
absent environment read on macOS).

#### Step 3. The probes the MADR names and did not run, and pass 5's

| Probe (row) | Machine | Command | Result and log |
| :--- | :--- | :--- | :--- |
| Windows: a synchronous write to a child's stdin pipe blocked (the child never reads), against a close of the write end and against a terminated job (R11, PL11b) | the Windows laptop | `run-on-host --need windows -- go run . winpipe` | **close of stdin: the write returns at once, `write \|1: file already closed`, 3 of 3. Job terminated (`TerminateJobObject`): the write returns in 0.7 to 1.2 ms, `The pipe has been ended.`, 3 of 3. Close first, then the job: the close alone returned the write, 3 of 3, so the job was never needed.** `windows-winpipe.log`; the same pipe-and-close, no child, `windows-pipewrite.log`: returns at once, 5 of 5. **See "Stop".** |
| Kong's refusal of an unknown flag on the default command (R59) | Linux, macOS | `go run ./cmd/p0cost -mode kong` (builds this clone's `gobble`; a temporary `HOME` and XDG directories, no other environment) | `gobble --p0-supervisor-unknown-flag` and the same with `extra words`: exit 2, stderr `Error: unknown flag --p0-supervisor-unknown-flag` then `Error: run 'gobble --help' for usage`, no stdout, no file written under `HOME`, 48 to 432 ms; both machines. `linux-kong.log`, `darwin-kong.log` |
| The `/proc` token scan's cost at a start, for the sweep (R34) | Linux | `... go run . tokenscan` | the scan reads every `/proc/<pid>/environ`: 169 processes, 16 readable (the user's own), 153 refused, no token hit; 20 timed scans after one warm-up: median 0.97 ms, p90 1.18 ms. `linux-tokenscan.log` |
| A set-user-ID or file-capability leader started with `Pdeathsig` SIGKILL from a locked goroutine, its starter SIGKILLed (R33, R34) | Linux | `... go run . suid ping` and `... go run . suid sudo` | two such binaries are available to the user: `ping` (file capability `cap_net_raw=ep`) and `sudo` (set-user-ID root). For each, beside a control `sleep` started the same way: `/proc/<pid>/environ` of the leader is **permission denied** (the control's reads fine); `/proc/<pid>/stat` is readable, with its start time (field 22); after the starter was SIGKILLed the **control ended and the leader was still alive**, so `Pdeathsig` is cleared by both kinds. `linux-suid-ping.log`, `linux-suid-sudo.log` |
| The `comm` of a process that executed `/proc/self/exe` (R61) | Linux | `... go run . comm` | executing `/proc/self/exe`: `comm` is `exe` (executing the binary's own path: its file name); after `prctl(PR_SET_NAME, "gobble")` the process's `/proc/<pid>/comm`, the `comm` field of `/proc/<pid>/stat` and `ps -o comm=` all read `gobble` (4 of 4; the calling thread was the main thread each time, with and without `runtime.LockOSThread` in `init`; a call from another thread was not exercised). `linux-comm.log` |
| The same on macOS: a hard link named `gobble` to the binary, executed (R61, PL61c) | macOS | `./p0probe-darwin comm` | `p_comm` is `gobble` for the link and the binary's own name for the original; `ps -o comm=` prints `argv[0]`'s name (set to differ), so only `p_comm` (what `killall` matches) follows the file name. `darwin-comm.log` |
| An `open("/dev/tty")` with no controlling terminal (R6) | Linux, macOS | `... go run . tty` | a `Setsid` child: `ENXIO` ("no such device or address" on Linux, "device not configured" on macOS). The `Setpgid` control also failed, since the session running the probes has no controlling terminal either, so it shows nothing about PL6; PL6's pty harness (`make probe-pty`) is where it is shown. `linux-tty.log`, `darwin-tty.log` |
| The Linux machine's kernel against R8's 5.3 floor | Linux | `... go run . kernel` | 7.0.0-48-generic, above 5.3; `unix.PidfdOpen` on the probe's own pid returns a descriptor. `linux-kernel.log` |
| The group listing's cost per command end, for a group of one member and of 36 (R67, Q4) | Linux | `... go run . listcost` | 169 processes on the machine; `/proc` scan (a directory read and one `stat` read per process): group of 1 median **3996 us**, p90 5095 us; group of 36 median 4583 us, p90 5723 us (380 timed listings each after 20 dropped). `linux-listcost.log` |
| same | macOS | `./p0probe-darwin listcost` | 904 processes; `kern.proc.pgrp`: group of 1 median **71.3 us**, p90 89.2 us; group of 36 median 50.8 us, p90 99.1 us. `darwin-listcost.log` |
| A group signal to a group with a member of another user (R83) | Linux | `... go run . sudogroup` | `sudo -n true` exit 0, so it ran (no password): the other user's member (`nobody`, started through `sudo -n -u nobody` and joined to the group with `setpgid`) was in the group. (A) with an own-user member too: `kill(-pgid, 0)` and `SIGTERM` succeed, the own-user member ended and **the other user's member lived**. (B) with the other user's member alone: `kill(-pgid, 0)` and `SIGTERM` both **`EPERM`**, the member lived. `linux-sudogroup.log` |
| The machine and boot ids, Linux (R81) | Linux | `... go run . ids` | `/etc/machine-id` (32 characters) and `/proc/sys/kernel/random/boot_id` (36) read, each the same on two reads, different from each other. `linux-ids.log` |
| The machine and boot ids, macOS (R81, pass 6) | macOS | `./p0probe-darwin ids` | `kern.bootsessionuuid` and `kern.uuid` read (36 characters each, different from each other); `gethostuuid(2)` by `syscall.Syscall(unix.SYS_GETHOSTUUID, ...)` (142), a 16-byte buffer and a 5 s `Timespec`: errno 0, and **its result equals `ioreg -rd1 -c IOPlatformExpertDevice`'s `IOPlatformUUID`**; **`kern.uuid` differs from `IOPlatformUUID`**. The raw call works in the command sandbox of the session that ran it (no further sandboxing was probed). `darwin-ids.log` |

#### Step 4. R70's measurements, and R77 to R79's cuts

The gobble-sized figures are the table under step 2 (Probes' method, each cut alone, and both together as "after" for R70's
before-and-after). Each cut's rule is its row's: **taken only if** it lowers the gobble-sized supervisor's median private memory **or**
median start overhead, on the Linux machine **or** this macOS machine, **by more than the baseline's spread there** (p90 less median,
the same 40 runs): baseline spreads, macOS 5.32 ms and 1024 KiB, Linux 8.22 ms and 914 KiB.

| Cut | Machine | Start overhead change | Private memory change | By the rule |
| :--- | :--- | :--- | :--- | :--- |
| R77 `GOMAXPROCS` 1 | macOS | +0.75 ms (slower) | 0 KiB | neither lowered |
| R77 | Linux | -0.31 ms (spread 8.22) | -206 KiB (spread 914) | neither by more than the spread |
| R78 `debug.FreeOSMemory` once | macOS | +1.41 ms (slower) | +1024 KiB (larger) | neither lowered |
| R78 | Linux | +0.49 ms (slower) | -796 KiB (spread 914) | not by more than the spread, the nearest of the six; the Linux private-memory spread is 1254 KiB with this cut, so the reading is within noise |
| both | macOS, Linux | +1.17 ms, +1.44 ms | +1024 KiB, -216 KiB | neither (this is R70's "after") |

**R77: not taken. R78: not taken.** `TestSupervisorGOMAXPROCSOne_0087`, PL77, `TestSupervisorReturnsHeap_0087` and PL78 are not
written (the rows' own rule). The dated note on rows R77 and R78 in the MADR, "the figures and `not taken`", is owed by the MADR's
writer; this entry is the record the rows name.

R79: `GODEBUG=inittrace=1 gobble --version` of this clone's build (`go run ./cmd/p0cost -mode inittrace`; `darwin-inittrace.log`,
`linux-inittrace.log`; the listings summarised by `<scratch>/0087-p0/inittrace_summary.py` into `darwin-inittrace-summary.log` and
`linux-inittrace-summary.log`):

| | macOS | Linux |
| :--- | :--- | :--- |
| Packages initialised | 178 | 182 |
| All initialisers, sum | 27.80 ms, 2583 KiB | 39.41 ms, 2554 KiB |
| Heaviest by time | `github.com/mattn/go-runewidth` **24.000 ms** (18.3 KiB); gobble's `acpserver` 1.000 ms (313.2 KiB, 3894 allocs); `go-llmprovider-sdk/internal/redact` 0.320 ms (414.7 KiB) | `go-runewidth` **31.000 ms** (18.3 KiB); `acpserver` 1.500 ms (273.5 KiB); `go-llmprovider-sdk/internal/redact` 0.880 ms (414.7 KiB) |
| Heaviest by allocation | `go-llmprovider-sdk/internal/redact` 414.7 KiB; `acpserver` 313.2 KiB; `encoding/gob` 194.9 KiB; `go-selfupdate-lib/selfupdate/releasespec` 163.8 KiB | the same four, 414.7, 273.5, 204.2, 163.8 KiB |
| **gobble's own** initialisers (20 packages listed) | **1.329 ms, 610.0 KiB**, 6171 allocs; `acpserver` 1.000 ms, 313.2 KiB; `llm` 48 us, 89.9 KiB; `internal/cli/complete` 71 us, 47.6 KiB; `internal/config` 48 us, 24.8 KiB; `internal/buildinfo` 27 us, 30.9 KiB; the other fifteen under 30 us and 20 KiB each | **2.262 ms, 570.3 KiB**, 6161 allocs; `acpserver` 1.500 ms, 273.5 KiB; `llm` 150 us, 89.9 KiB; `internal/cli/complete` 150 us, 47.6 KiB; `internal/config` 87 us, 24.8 KiB; `internal/buildinfo` 66 us; the rest smaller |
| R79's rule: their summed time against the start-overhead spread, or their summed allocation against the private-memory spread | 1.329 ms against 5.32 ms: no. 610.0 KiB against 1024 KiB: no | 2.262 ms against 8.22 ms: no. 570.3 KiB against 914 KiB: no |

**R79: not taken.** No package is made lazy; `TestLazyInit_0087` and PL79 are not written. **Reported, not changed** (R79: another
module's initialisers): `github.com/mattn/go-runewidth` alone takes 24 ms of macOS's 54-ms gobble-sized start overhead and 31 ms of
Linux's 47 ms, and it is not in gobble's module; `go-llmprovider-sdk/internal/redact`, `go-selfupdate-lib/selfupdate` (with its
`releasespec` and `archive`) and `encoding/gob` are the next largest allocators (together about 1.0 MiB of the 2.5 MiB). The owner may
want a record against the module that imports `go-runewidth`; it is not R70's.

#### Stop (step 5): the Windows probe against PL11b

* **Evidence.** `<scratch>/0087-p0/logs/windows-winpipe.log`, from `run-on-host --need windows -- go run . winpipe` on the Windows
  laptop (go1.27.5; a child of the probe's own that never reads its stdin, started through `exec.Cmd.StdinPipe` as `mcpclient/proc.go:42`
  does, assigned to a kill-on-close job; a 4 MiB write blocked before the end, confirmed at 500 ms). Three trials of each end: closing
  stdin returned the write at once (`file already closed`, 3 of 3); terminating the job returned it in 0.7 to 1.2 ms (`The pipe has
  been ended.`, 3 of 3); closing stdin first and then terminating the job: the close returned it, 3 of 3. This is the `CancelIoEx`
  `poll.FD.Close` makes on a pipe (`internal/poll/fd_windows.go:565-579`), which the MADR said it had "not probed".
* **What it contradicts.** R11 says of Windows: "the job terminated first, so the server's exit breaks the pipe whatever `CancelIoEx`
  does, then stdin closed (P0 probes the blocked Windows write)", and its plant PL11b is "Windows closes stdin before terminating the
  job (judged by the P0 probe: if a close does not wake the blocked write there, the call does not return)". The close does wake the
  write, so with PL11b applied `TestMCPBlockedWriteStopsServer_0087` still returns: **PL11b cannot be caught on Windows**, and P1's
  exit ("every plant caught") and P1's Need ("R11's Windows order confirmed by P0's probe") cannot be met as written. The ordering
  R11 builds is safe (the job's termination also wakes the write), but it is not forced, and a plant of it is not observable.
  This is a pre-existing premise of the record, not a change in the tree.
* **Resolutions.**
  1. **Amend R11 and its plant (recommended).** Keep the stop's order, job first then stdin, as decided (no code change, the owner's
     Q7 option 1 stands), record that the probe shows either end wakes the write on Windows, and withdraw PL11b: the row's plants
     become PL11a alone, run on Windows too (its `AfterFunc` not armed leaves the call blocked on every OS). Cost: a MADR amendment
     of R11's row and its plant cell plus a PLAN note; no code, no new test.
  2. Take the simpler stop on Windows, as Unix: close stdin first, then the job through `proctree`, since the close wakes the write.
     Cost: a MADR amendment that changes a decided Windows behaviour (the owner's Q7 option 1 text, "the Windows order among" the
     about 40 lines), about 5 fewer lines in P1, PL11b replaced by a plant that is caught (the stop that closes nothing and
     terminates nothing).
  3. Probe further before deciding: the MCP SDK's real write path (a stdio server from `mcpclient`'s fixture that stops reading, on
     the Windows laptop) and another Windows build, to look for a case where a close does not wake the write. Cost: one more
     builder pass on one host; if it finds none, it ends in resolution 1 or 2.
* **If nothing is done.** P1 builds PL11b as written; its plant is not caught on Windows, so P1's exit criterion fails at g11 on the
  Windows host, or a builder reaches for a workaround (a loosened assertion, a skipped Windows case), which this PLAN's Stops
  forbid.

#### Gates and files

Run on a scratch clone of `ab46c97` carrying this edit, on this macOS machine (logs `<scratch>/0087-p0/logs/g7-*.log`, `g9-*.log`):

| Gate | Command | Exit |
| :--- | :--- | :--- |
| g7 | `python3 scripts/check_records.py --check-all` | 0 |
| g7 | `make check-records` | 0 |
| g7 | `make markdownlint` (markdownlint-cli2 0.23.2) | 0, "0 issues in 0 files", 67 files; its config globs exclude every `*MADR*` and `*PLAN*` file, so it did not read this edit |
| g7, over this edit | `npx markdownlint-cli2@0.23.2` with the same config, on a copy of this PLAN renamed outside those globs, before and after the edit | 1 both times; the same single rule, MD004 (asterisk bullets, this PLAN's own style): 27 findings before, 31 after (this entry's four `*` bullets under "Stop"); no other rule |
| g9 | `python3 ~/.global-git-hooks/github-disclosure.py redact` (no `--apply`) | 0, "would edit 0 file(s)"; the same run on a scratch copy with a planted `/Users/<name>/...` path: "would edit 1 file(s)", so it sees this file |
| U+2028 / U+2029 scan | Python over this PLAN | 0 found |

The only repository file this pass changed is this PLAN (`git status --porcelain` lists it alone); the MADR is unchanged; nothing is
staged. Owed to others, not done here: the MADR's dated notes on R77, R78 and R79 ("not taken", this entry's figures) and on the
0086-MADR citation (`:255`); the owner's ruling on the Windows stop above.

#### Deviation ruling, 2026-12-16 (P0 pass 1 stopped at step 5)

Records only; no source, test or config file changed; nothing staged. Base: gobble-cli `ab46c97`.

* **The stop.** P0 pass 1 stopped at step 5 ("a probe result that contradicts a decided row stops the phase"): on the Windows
  laptop a close of stdin wakes a blocked 4 MiB write at once (3 of 3) and terminating the job wakes it in 0.7 to 1.2 ms (3 of 3),
  so R11's plant PL11b (Windows closes stdin before terminating the job) could not be caught there (Stop, above).
* **The ruling, the owner, 2026-12-16, on the three resolutions put: "Unix order on Windows too".** (The options: "Amend R11,
  withdraw PL11b (Recommended)", keeping job-first; "Unix order on Windows too"; "Probe further first".) Close stdin first, then the
  ladder or the job, on every OS. It changes the behaviour Q7's ruling "Stop the server (Recommended)" set for Windows, and refines
  that ruling without withdrawing it (the MADR's "Amendment, 2026-12-16 (P0 pass 1's stop)").
* **Files the change touches.** The MADR: R11's row (status, outcome, test, plant), Q7 option 1, the "Windows pipes" fact, the
  ruling table. This PLAN: P1's Needs, P1's Files (the `mcpclient/proc.go` stop), P1's step 5, the R11 map line. In P1's code:
  `mcpclient/proc.go`'s stop (one order, no Windows branch of its own; about 5 lines fewer than the job-first design), a test-only
  recording seam there, and R11's two tests.
* **The plant that replaces PL11b, and its assertion.** `TestMCPBlockedWriteStopsServer_0087` and `TestMCPBlockedWriteTimeout_0087`
  assert, on every OS, that after `killGrace` the seam recorded exactly `close-stdin`, then `stop-tree`, the close having returned
  before the stop-tree step began. PL11b: the tree stopped before the close, so the seam reads `stop-tree`, `close-stdin` and the
  assertion fails. PL11c: the close removed, so the seam reads `stop-tree` alone and the assertion fails. Both are caught on every
  OS, since the assertion reads the sequence and not the wake-up (the stop also breaks the pipe, so the real write returns and the
  call does not hang). Each is to be seen failing in P1's execution record, per OS, as PL11a is.
* **P1's Need "R11's Windows order confirmed by P0's probe"** is met by this ruling, not by a probe of the old order: the probe
  confirmed that the close wakes the write on Windows, which the new order relies on.
* **R77, R78, R79, the 0086 citation.** Not taken, each with P0's figures, and `go-runewidth`'s initialiser (24 ms macOS, 31 ms
  Linux) reported, not changed; `:251` is now `:255`: all as dated notes in the MADR's rows R77, R78, R79 and R72. The "Owed to
  others" above is discharged. Not asserted here: whether P0 is closed, which is the owner's word (`do phase 1` or its like).
* **Counts.** The map still holds 84 lines; no MADR row is added; the README row for this pair is unchanged.

### 2. P1, pass 1, 2026-12-16

Base: gobble-cli `ab46c97` (`main`). The tree held only this PLAN's and the MADR's uncommitted record edits (P0's entry, the
deviation ruling, the R11 amendment), kept as found: `git diff --stat ab46c97 -- . ':!docs'` printed nothing. Builder: one pass. No
source, test, fixture or config file was changed; this entry is the only repository change of the pass.

**What P1 reads, verbatim from this PLAN at `ab46c97`** (its Files, steps, rows, gates and exit):

> **Files.** `internal/proctree/` (the ladder: SIGTERM and SIGCONT, the group listed with zombies dropped through `/proc` and
> `kern.proc.pgrp`, the grace on an injected clock, SIGKILL, the reap after the last group signal; wait without reaping, `waitid`
> `WNOWAIT` on Linux and `kqueue` `NOTE_EXIT` on darwin with `ESRCH` read as the exit; the darwin signal mutex; the macOS `EPERM`
> per-member fallback; a recording hook for tests; *record pass 5:* `KillGrace` and `WaitDelay` (Rules), the Linux `EPERM`
> fallback through pidfds and the listing after the SIGKILL (R83), the fail-safe on a failed listing (R82), the wait after the SIGKILL
> and the off-call reap (R84), and the report of what the ladder could not do, returned as a value (R73)), `tool/builtin/shell.go` (`stop` and the normal end through the ladder; `runTerminal`'s
> bounded requests), `mcpclient/proc.go` (the stop: stdin, `StopGrace`, the ladder with `StopTimeout`; ~~Windows: the job first~~ *(2026-12-16: the same order on every OS, R11; Windows terminates the job at the ladder's place; the recording seam of R11's order assertion)*),
> `mcpclient/tool.go` and `mcpclient/resources.go` (the `context.AfterFunc` stop), their tests; `docs/decisions/0037-MADR-…` (a dated note
> on its item at `:390`); the docs that describe stopping a command.
>
> **Steps.**
>
> 1. The ladder and the waits in `internal/proctree`, with their tests first (R40, R62, R66, R67, R39, R41; record pass 5: R54's `TestLadderGracePerKind_0087`,
>    R82, R83, R84), on both Unix machines.
> 2. The shell: cancel, timeout and normal end through the ladder (R7, R26, R27); R53's and R14's as-built tests run again.
> 3. The MCP server's stop through the ladder (R13's gobble half, R7's server case); R4's Windows job tests.
> 4. The client terminal's bounds (R9).
> 5. The MCP blocked write (R11), its resource variant (R12) and the cancel (R10), per OS. *(2026-12-16: R11's order, close then stop, the same on every OS, asserted through the recording seam.)*
> 6. R15's per-kind test over the three bounds; no `agent` change.
> 7. The 0037-MADR note; the docs rows.
>
> **Rows.** R4, R7, R9, R10, R11, R12, R13 (`TestMCPStopEndsTree_0087`, PL13c), R14, R15, R26 (PL26b), R27, R39, R40, R41, R53, R62, R66,
> R67 *(record pass 5: and R54 (`TestLadderGracePerKind_0087`, PL54b), R82, R83, R84 (PL84a); R27 with PL26b only;
> R41's, R82's, R83's and R84's lines wait for P2's carrier, R73)*. **Gates.** g1, g2, g3, g4, g4r, g6, g7, g8, g9, g10 (once go-shared's checker has landed; before it, the re-ground by hand),
> g11, g13, g15, g16. **Exit.** The criterion above; once P1 is committed, 0076 P7 may start (0076-MADR R467's entry check) *(record pass 5: and 0076 P7 keeps R15's test
> green, Prerequisites)*. **Size.** M.

#### Verdict

**P1 pass 1 is STOPPED before step 1's code**, on two stops that predate the phase. Both are gaps in the records, not changes in the
tree. Nothing was built: no row is tested, no plant was run, no race run was made, and no product gate ran. The re-ground was done
and is recorded below.

1. **An exported name not in the MADR** ("Rules for every phase", Stops). The rule covers `internal/proctree`: the rule "Shared
   bounds" (above) and the MADR's pass-5 note ("These two names, and R73's `Scope.Log`, are the exported names pass 5 adds") clear
   `KillGrace` and `WaitDelay` because the MADR names them. P1's Files line puts code in `internal/proctree` that `tool/builtin` and
   `mcpclient` call: the ladder at every end, the wait without reaping, the report returned as a value, the injected clock and the
   recording hook. The tests of R7, R9, R13, R26, R27 and R54 in `tool/builtin` and `mcpclient` also drive that clock and hook. In Go,
   a call from another package needs an exported identifier, and the MADR names none of these.
2. **A file outside P1's Files line**: `mcpclient/conn.go`. R11 and R12 close the server's stdin from `mcpTool.Run`'s
   `context.AfterFunc` while `CallTool` is blocked in its write. The stop lives in `stopper`, which `stdioTransport.Connect` makes
   (`mcpclient/proc.go:57`). `conn.go` builds that transport and does not keep it: `conn.go:198-202` returns it, and `open` holds it
   in a local (`:129`, `:139`). `tool.go` and `resources.go` reach only the session (`mcpclient/tool.go:117`). The session's `Close`
   cannot stop a server whose call is blocked. In the go-sdk `v1.8.0`, `internal/jsonrpc2/conn.go:504-509` (`Close` sets `connClosing`
   and waits), `:119-123` (the underlying closer is closed only when the state is idle) and `:144-146` (idle means no outgoing call)
   together mean that `Close` would wait on the call whose write it has to wake. So the stop needs `conn.go` to keep each stdio
   connection's stopper. That is about 5 lines: a field, set when the stdio transport is made and read under `c.mu`.

#### Re-ground (by hand; go-shared's claims checker, g10, has not landed)

At `ab46c97` no source file differs from P0's base (`git diff --stat ab46c97 -- . ':!docs'` is empty), so P0's re-ground of 180
citations holds for P1 (179 held, 1 moved, a 0086-MADR line already given its dated note). The lines P1's rows cite were read again
and still say what the rows claim. A line not listed did not move:

| Citation | Holds |
| :--- | :--- |
| `tool/builtin/shell.go:27`, `:30` | `killGrace = 3 * time.Second`, `waitDelay = 2 * time.Second` |
| `tool/builtin/shell.go:116`, `:137-148`, `:141-143` | `tree.Exited()`; `stop`; its early return on the leader's exit |
| `tool/builtin/shell.go:212`, `:217`, `:223-226`, `:239`, `:254` | `context.WithoutCancel`; the deferred `Release`; `WaitForExit`; `Kill`; `Output` |
| `mcpclient/proc.go:16-22`, `:42`, `:84-98`, `:94` | `stdinGrace` and `closeTimeout`; `StdinPipe`; `stopper.Close`; `s.tree.Exited()` |
| `mcpclient/tool.go:121-127`; `mcpclient/resources.go:45`, `:86`; `mcpclient/config.go:20-22` | the call's timeout and `CallTool`; `ListResources`, `ReadResource`; `DefaultTimeout = 60 * time.Second` |
| `internal/proctree/tree_unix.go:14-16`, `:32-34`, `:42` | `Setpgid`; `Exited` sends SIGTERM; `syscall.Kill(-t.proc.Pid, sig)` |
| `internal/proctree/tree_windows.go:20-21`, `:27-29`, `:38-40`, `:48`, `:61-67` | kill on close; attach after `Start`; `JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE`; `OpenProcess` by pid; `TerminateJobObject` |
| `tool/builtin/builtin.go:66-71`; `0037-MADR-hardening-integrity-and-performance.md:390` | `defaultMaxTimeout = 10 * time.Minute`; "`proctree`'s `Exited` sends only SIGTERM to an orphan" |

#### Resolutions

1. **Amend the records, then run pass 2 (recommended).** This is a records-only change. Add a dated MADR note that names the
   exported identifiers P1 adds to `internal/proctree`, in the way pass 5's note names `KillGrace` and `WaitDelay`. Add a dated
   deviation entry here that puts `mcpclient/conn.go` in P1's Files (the field that holds a stdio connection's stopper). The minimum
   set this builder found: `(*Tree).Exit() <-chan struct{}` (the leader's exit seen without reaping; on Windows, its process handle
   signalled); `(*Tree).End(grace time.Duration) Report` (the ladder at every end and then the reap; on Windows, the job terminated
   and then the wait), which replaces `Exited`; `Report` (the wait's error, the members not signalled (R41, R83), the listing's
   failure (R82) and the survivors of SIGKILL (R84)), with the text the shell gives for it; the test seams `Clock`, `Timer`,
   `NewTimer`, `SetClock`, `Event` and `SetHook`, test seams of the kind `fsx.SetWalkCeiling` already is; a fake clock for the tests
   of three packages; and either `Watch(cmd *exec.Cmd)` or an `Attach` that takes `*exec.Cmd`, so that the reap is `cmd.Wait` after
   the last group signal. `Prepare`, `Attach(*os.Process)`, `Terminate`, `Kill` and `Release` stay as they are, so that
   `internal/proctree/tree_test.go` needs no change: a change there is a stop under "an existing test … needing a change no row
   names". Cost: one ruling and one records edit; pass 2 builds the phase as planned, with about 5 lines in `conn.go`.
2. **Name the identifiers as in 1, and keep `conn.go` out of P1.** `proc.go` keeps a package-level table of live stoppers, keyed by
   the stderr sink that `conn.go` already gives each stdio command (`cmd.Stderr = c.stderr`, `mcpclient/conn.go:201`), and
   `tool.go` and `resources.go` find the stopper through `t.conn.stderr`. Cost: the same records edit without the Files change.
   The price is a hidden coupling through a side key, which a reviewer has to know about, and a table entry to remove at each
   server end.
3. **Name the identifiers as in 1, and move R11 and R12 to P2**, whose Files already take `mcpclient` (the `Options` field). Cost: an
   amendment of R56's P1 list, of P1's and P2's rows and of the map lines for R11 and R12. F5 (an MCP call blocked on a write holds
   its turn) stays until P2, which comes after 0076 P15. 0076 P7 then starts with R15's MCP case bounded only for a server that
   reads its stdin.

**If nothing is done**, pass 2 meets the same two stops, or a builder adds exported names the MADR does not have and edits a file
outside P1's Files, which the PLAN's Stops forbid.

#### Notes for pass 2 (findings, not rulings)

* `plant.py` runs each plant over its whole packages; it refuses a `-run` filter (its self-test case S3b). Under any plant, every
  other test in those packages must pass or fail with a tag that lists the plant's row. So a test checks the recording hook's order
  before it blocks on a held pipe; it advances the fake clock once its own observation is made, so that another row's plant cannot
  hang it; and it tags an assertion with each row it checks (for example `[R7,R40]` for "SIGTERM, SIGCONT and SIGKILL, all before
  the reap").
* The reap has to be `cmd.Wait` after the ladder, so that `os/exec`'s pipes are released. Today the stdio server's command has no
  `WaitDelay`: `conn.go:198-202` builds it, and `proc.go` can set one before `Start`.
* R15's test can stay inside P1's Files as a test file of `mcpclient`, which may import `agent` and `tool/builtin`. A file under
  `agent/` would be outside P1's Files. The new MCP fixture modes can also live in `mcpclient`'s own test files, so `mcpclient/mcptest`
  is not needed: a server that stops reading; a server that stays after stdin ends but not after SIGTERM, with a child that ignores
  SIGTERM and holds a FIFO. On Windows, where a FIFO is not available, a process handle's wait shows the end.

#### Gates and files

Records only, on this macOS machine:

| Gate | Command | Exit |
| :--- | :--- | :--- |
| g7 | `python3 scripts/check_records.py --check-all` | 0 |
| g7 | `npx markdownlint-cli2@0.23.2`, with the repository's config, on scratch copies of this PLAN renamed outside the config's `*PLAN*` exclusion: before this entry and after it | 1 both times, for one rule only, MD004 (this PLAN's own asterisk bullets): 38 findings before, 41 after, the three new ones being this entry's `*` bullets (the copy before the entry also shows one MD012, made by the scratch cut's added final newline) |
| g9 | `python3 ~/.global-git-hooks/github-disclosure.py redact` (no `--apply`) | 0, "would edit 0 file(s)" |
| U+2028 / U+2029 scan | Python over this PLAN | 0 found |

Files: this PLAN alone, unstaged. The MADR is unchanged by this pass.

#### Deviation ruling, 2026-12-16 (P1 pass 1 stopped before its code)

Records only; no source, test or config file changed by this entry; nothing staged. Base: gobble-cli `ab46c97`.

* **The stop.** P1 pass 1 stopped before step 1's code on two gaps in the records (entry "2. P1, pass 1", above): `internal/proctree`
  needed exported names the MADR did not have, since `tool/builtin` and `mcpclient` call its ladder, clock and hook; and the `AfterFunc`
  stop of R11 and R12 needed `mcpclient/conn.go`, outside P1's Files, to keep each stdio connection's transport.
* **The ruling, the owner, 2026-12-16, quoted exactly with its label: "Name exports, add conn.go (Recommended)".** Its text: "A dated
  MADR note names those `internal/proctree` identifiers (existing `Prepare`, `Attach`, `Terminate`, `Kill`, `Release` unchanged), and a
  PLAN deviation adds `mcpclient/conn.go` (~5 lines keeping the transport) to P1's files. Then P1 pass 2 builds as planned." The
  identifiers the question named: `Tree.Exit`, `Tree.End(grace) Report` (replacing `Exited`), the `Report` type, the test seams `Clock`,
  `Timer`, `NewTimer`, `SetClock`, `Event`, `SetHook`, a fake clock, and `Watch(cmd)` (or an `Attach` taking `*exec.Cmd`).
* **What changes.** The MADR gains a dated note beside its pass-5 note on `KillGrace` and `WaitDelay`, naming exactly those identifiers
  with the members of their types (`Watch` is the form chosen; the fake clock is `FakeClock`). P1's Files line gains
  `mcpclient/conn.go`, annotated in place with this date. No row, test or plant changes; the map still holds 84 lines.
* **What pass 2 does.** Builds P1 as planned, within the Files line so amended.

### 3. P1, pass 2, 2026-12-16

Base: gobble-cli `ab46c97` (`main`), the record edits of P0 and P1 pass 1 kept. Builder: one pass, under the deviation ruling above.
Nothing is staged or committed; the coordinator stages and the owner commits. The final tree's change (the diff against `ab46c97`
outside `docs/`, and its 15 new files) hashes to `6dbc92c39ed715b3` (`<scratch>/0087-p1b/tree_hash.py`); every plant and gate in the
tables below ran on it.

#### Verdict

**P1 is built; every row is tested, every plant caught on its hosts, and every gate passes.** *(2026-12-16, after the review: the
words "with each failure naming its row" are qualified under "Plants (g11)": plant.py did not enforce the tags.)* No stop
was met: no exported name outside the MADR's note of this date (checked with `go doc -all` on darwin, linux and windows), no file
outside P1's Files with `mcpclient/conn.go`, and no existing test, golden or fixture changed. Within the pass, the first review's
findings and what the plant runs showed were fixed, and every run was repeated on the final tree.

#### What was built

* **`internal/proctree`.** `seams.go` (new): `KillGrace`, `WaitDelay`, `Clock`, `Timer`, `NewTimer`, `SetClock`, `FakeClock`, `Event`,
  `SetHook`, `Report`. `tree_unix.go`: `Watch`, `Exit`, `End` and the ladder: SIGTERM and SIGCONT to the group; a wait up to the grace,
  on the clock set, while the leader or a live member other than a zombie remains, a failed listing counting as live, with one more
  look when the grace ends; SIGKILL to the group; a `WaitDelay` wait for the leader's exit and for no live member of gobble's user;
  then the reap, under the lock every signal takes, so none follows it. What survives is reported and reaped off the call; an `EPERM`
  from a group signal falls back to each member of gobble's user, the rest named; `Exited` is removed. `tree_linux.go` (new): `waitid`
  with `WNOWAIT`, the `/proc` listing, the pidfd signal after a re-read of group and start time on the handle. `tree_darwin.go` (new):
  kqueue `NOTE_EXIT` with `ESRCH` read as the exit, `kern.proc.pgrp`, the signal by pid after a re-check by `kern.proc.pid`.
  `tree_other.go` (new): a Unix gobble does not release keeps the old order (R38). `tree_windows.go`: `Watch` by a process-handle wait,
  `End` terminating the job, then reaping. `doc.go`.
* **`tool/builtin/shell.go`.** `killGrace`, `waitDelay` and `stop` removed; a command ends through `End(KillGrace)` at its cancel, its
  timeout and its own exit (R7, R26, R27); a survivor of SIGKILL is named in the result (R84), and output written after the end is
  dropped, so a reap that goes on off the call cannot race the result. `runTerminal` (R9): after a stop, `terminal/kill`, the output
  read and `terminal/release` each carry their own `KillGrace`, and the exit is read from the output with no wait of its own, so the
  call returns within three graces; a normal exit's output read is bounded from a cancel that comes while it waits; an unanswered kill
  gives "the client's terminal did not stop the command".
* **`mcpclient`.** `proc.go`: one stop order on every OS: stdin closed (seam step `close-stdin`), then `StopGrace` or the server's
  exit, then `End(StopTimeout)` (seam step `stop-tree`; Windows: the job terminated) (R11, R13, R54); a server that exits by itself is
  stopped at once, so what it left ends and its reap closes the pipes (R7); `guardCall` arms `context.AfterFunc` on a call's context
  and stops the server `KillGrace` after its cancel or timeout if the call has not returned (R11, R12). `conn.go`: the `stdio` field,
  set where the transport is made (7 lines). `tool.go` and `resources.go`: the guard around `CallTool` and the resource requests.
* **Docs.** `docs/architecture.md`: the rows of `tool/builtin`, `mcpclient` and `internal/proctree`. 0037-MADR's item at `:390`:
  closed by a dated note. `docs/guides/` has no text on how a command or a server is stopped (searched `mcp-servers.md`,
  `terminal-mode.md`, and the rest by keyword), so no guide changed.

#### Rows and tests

| Row | Tests (`_0087` unless named) | OS |
| :--- | :--- | :--- |
| R4 | `TestJobEndsGrandchild`, `TestJobDiesWithGobble` (`internal/proctree`) | Windows |
| R7 | `TestNormalEndLaddersLeftMember` (`tool/builtin`); `TestMCPServerExitLaddersMembers` (`mcpclient`, `[R7,R13]`) | both Unix |
| R9 | `TestTerminalBoundedAfterCancel` (`/exit_wait`, `/output_read`), `TestTerminalTimeoutBounded` (and `/kill_answered`) | every OS |
| R10, R12 | `TestMCPCallCancel` and `/resource_read` (`[R12,R10]`) | every OS |
| R11, R12 | `TestMCPBlockedWriteStopsServer` (`/tool`, `/resource` `[R12,R11]`), `TestMCPBlockedWriteTimeout`; each reads the seam: exactly `close-stdin`, then `stop-tree` | every OS |
| R13 | `TestMCPStopEndsTree` | both Unix |
| R14 | `TestReadRegularRefusesFIFO`, `TestReadRefusesFIFO`, `TestGrepSkipsFIFO` (as built) | both Unix |
| R15 | `TestEveryKindReturnsAfterCancel` (`/shell`, `/terminal`, `/mcp`), in `mcpclient`, through `agent`'s loop | every OS |
| R26, R27 | `TestBashTermBeforeKill` (as built), `TestBashCancelEndsTree`, `TestBashTimeoutEndsTree` (`[R27,R26]`) | both Unix |
| R39 | `TestStopAfterEndIsNoop`, `TestSignalNeverAfterReap` | both Unix |
| R40 | `TestGroupSignalsBeforeReap` | both Unix |
| R41 | `TestEPERMPerMemberFallback` | darwin |
| R53 | `TestCommandTimeout`, `TestDefaultMaxTimeout` (as built), `TestMCPDefaultTimeout` | every OS |
| R54 | `TestLadderGracePerKind` (`/command`, `/server`) | both Unix |
| R62 | `TestLadderContinuesStoppedMember` | both Unix |
| R66 | `TestNoteExitAttach` (`/zombie`, `/live`) | darwin |
| R67 | `TestLadderSeesZombieOnlyGroupAsEmpty` | both Unix |
| R82 | `TestLadderUnlistableGroupFailsSafe` (`[R82,R40]` on its order) | both Unix |
| R83 | `TestLinuxGroupSignalRefusedFallback` (`/refused`, `/partial_delivery`) | Linux |
| R84 | `TestSurvivorOfSIGKILLReported` | both Unix |

Red first: the guards (R10 and R12's read, R14, R53, `TestBashTermBeforeKill`) ran at the base on a scratch clone of `ab46c97`, with
the new fixture cut to what compiles there, and passed (`<scratch>/0087-p1b/logs/base-guards.log`). Every other test names `Watch`,
`End`, the clock or the hook, so it takes its red from its plant, by the Rules; PL7a, PL7b, PL13c and PL26b put back the as-built stop.
No wall-clock deadline decides a test: the timers run on `FakeClock`, the tests wait on events, the seam and held pipes, and
`go test`'s timeout is the only bound (the one real timeout, R11's call deadline of 2 s in `TestMCPBlockedWriteTimeout`, is the trigger
the test waits for, not a bound it asserts).

#### Plants (g11)

go-shared `scripts/plant.py`, sha256 `f7502a9d94e32711…`, unchanged from `e4deec5` to go-shared's `b21160a`; run from this Mac's checkout,
and, as a copy shipped by `run-on-host --extra`, on the Linux machine (`--no-wsl`; `run-on-host`'s own output names the native host,
not a WSL distro) and the Windows laptop. Plants files: `<scratch>/0087-p1b/plants/plants-<host>.json`, written by
`<scratch>/0087-p1b/make_plants.py`.

| Host | Plants | Result |
| :--- | :--- | :--- |
| Linux (`Z-plants-linux.log`) | PL7a, PL7b, PL7c, PL9a, PL9b, PL10, PL10-resource, PL11a, PL11a-resource, PL11b, PL11c, PL13c, PL14, PL14-builtin, PL15, PL26b, PL39a, PL40, PL53a, PL53b, PL54b, PL62, PL67, PL82, PL83a, PL83b, PL84a | 27 run, 27 caught |
| this Mac (`Z-plants-darwin.log`) | PL41, PL66a, PL66b, PL11a, PL11a-resource, PL11b, PL11c, PL39b | 8 run, 8 caught |
| Windows (`Z-plants-windows.log`) | PL4, PL11a, PL11a-resource, PL11b, PL11c | 5 run, 5 caught |

*(2026-12-16, after the review.)* What "caught" proves here: every plants file sets `"require_tags": false`, so plant.py judged a
failure the row's when it was tagged with the row or, untagged, in the plant's own test; it did not require the tag. The tags were
checked by reading the logs. The plants caught by a timeout fail with an untagged `panic: test timed out` that names the running test,
which is the plant's own: PL4, PL9a, PL9b, PL10, PL10-resource, PL11a, PL11a-resource, PL62, PL84a, and PL11b on Windows. Also
untagged: PL53a, in its own as-built test `TestCommandTimeout`, and the command plants PL14, PL14-builtin and PL39b, judged by their
`want` text. Every other plant's failing lines carry its row's tag, below.

Failing lines, one per plant (the logs hold each): PL7a `[R7] the normal end did not ladder the member left (pipe ended false)`;
PL26b `[R26] the cancel did not end the tree (pipe ended false)`; PL9a, PL9b, PL10, PL10-resource, PL11a, PL11a-resource, PL62, PL84a
and PL4 `panic: test timed out` in their own test, the plants that hold a call or a ladder; PL11b `[R11] the stop's steps ["stop-tree"
"close-stdin"]` (Linux, darwin; on Windows a timeout in its own test); PL11c `[R11] the stop's steps ["stop-tree"]`; PL7b and PL7c
`[R7,R13] the exited server's member was not laddered`; PL13c `[R13] the server's child outlived its stop`; PL54b `[R54] a server's
SIGKILL at KillGrace, before its StopTimeout of 10s`; PL15 `[R15] shell: the loop's ToolEnd does not follow Run's return:
["tool-end"]`; PL39a `[R39] a signal after the reap`; PL39b `WARNING: DATA RACE`; PL40 `[R40] the group's SIGKILL is not before the
reap`; PL41 `[R41]` and PL83a `[R83] the member was not re-read before its signal`; PL53a `commandTimeout(0) = 3m0s, want 2m0s`;
PL53b `[R53] DefaultTimeout 1m1s, want 60s`; PL14 `--- FAIL: TestReadRegularRefusesFIFO`, PL14-builtin `--- FAIL: TestGrepSkipsFIFO`;
PL66a `[R66] the zombie's attach was a failure`; PL66b `[R66] a warning for the zombie's attach`; PL67 `[R67] a zombie-only group was
waited on or killed`; PL82 `[R82,R40] want SIGTERM, SIGCONT, the grace, SIGKILL, the reap`; PL83b `[R83] the other user's member left
by the SIGKILL is not named`.

How some plants are realised (no row changes):

* PL7b and PL13c are planted in `internal/proctree`, run over `./mcpclient` alone (PL7b: at a normal end `End` sends SIGTERM once and
  reaps, the old order; PL13c: the grace's wait ends once the leader has exited). Planted in `mcpclient/proc.go`, as pass 1 sketched,
  they left the server unreaped, and the as-built `TestStopLeavesNoOrphan` and `TestStopStubbornServer`, which wait for its pid, failed
  untagged.
* PL14 (over each package) and PL54b are command plants, `go test -run '^…$'`, wanting `FAIL` and `[R54]`: under PL14 the other as-built
  FIFO tests fail too, untagged; under PL54b the as-built `TestStopGraceOption`, which times the same stop on the real clock, fails
  too. PL39b is a darwin command plant (`-race -count=20`, want `DATA RACE`), plant.py's race plants being unbuilt (its 0004-PLAN P2b).
* PL66b, "a warn line written for `ESRCH`": P1 has no log carrier (R73's lines are P2's), so the plant emits a hook event `warn`, which
  the test reads; production emits none.
* PL10-resource and PL11a-resource are PL10 and PL11a in `resources.go`, R12's ("PL10, PL11a, run against the resource variant");
  PL14-builtin is PL14 over `tool/builtin`; PL7c, added with the first review's fix, removes the stop at a server's own exit.
* Tags naming two rows, each where one assertion checks both: `[R7,R13]`, `[R27,R26]` (R27's plant is PL26b, by the map),
  `[R12,R10]`, `[R12,R11]`, `[R66,R40]`, `[R82,R40]`.

#### Race and gates

| Gate | Command | Host | Exit |
| :--- | :--- | :--- | :--- |
| g1 | `go test -count=1 ./internal/proctree ./mcpclient ./tool/builtin ./internal/fsx` | this Mac | 0 |
| g2 | `run-heavy -- make pre-add-check FILES="<the 23 changed Go files>"`: "23 file(s) clean (gofmt, golangci-lint, govulncheck)" | this Mac | 0 |
| g3 | `run-on-host --need any -- go test -count=1 ./...`, 41 packages ok | the Windows laptop, `pick-host`'s choice | 0 |
| g4 | `run-on-host --need linux --race -- go test -race -count=1` over the three packages; `make race` | the Linux machine | 0; 0 |
| g4r | `env GOMAXPROCS=2 go test -race -count=50 -run '_0087'` over the three packages: `run-on-host --need linux --race` and `run-heavy` | the Linux machine; this Mac | 0; 0 |
| g6 | `make preflight`: `run-on-host --need linux --no-wsl`, `run-heavy`, `run-on-host --need windows` | the three hosts | 0, 0, 0 |
| g7 | `make check-records`, `make markdownlint`, and the changed records on scratch copies | this Mac | see "Records gates" |
| g8 | go-llmprovider-sdk `tools/denyscan.py --root . --changed` | this Mac | 0, "0 hit(s) in 27 file(s)" |
| g9 | the disclosure guard's `redact` dry run | this Mac | 0, "would edit 0 file(s)" |
| g10 | by hand, as the brief kept it (go-shared's `check_claims.py` landed at `edded0b` during this pass): no source file differs from `ab46c97` outside P1's own, so P0's re-ground and pass 1's reading of P1's citations hold | this Mac | held |
| g11 | the plants above | the three hosts | 40 run, 40 caught |
| g13 | `make archtest`, `make check-acpext-deps` | this Mac | 0, 0 |
| g15 | `code-reviewer`, two passes | this Mac | pass 1: fix required, five findings, all fixed; pass 2: pass with notes, its one Minor fixed |
| g16 | `run-on-host --need windows -- go test -count=1 ./...`, 41 packages ok | the Windows laptop | 0 |

Logs: `<scratch>/0087-p1b/logs/Z-*.log` for the final tree; the other logs there are the in-pass runs that the changes below followed.

#### Within the pass: what the reviews and the runs changed

* First review (fix required): the terminal's timeout path could take four graces (the exit is now read from the output;
  `/kill_answered` added); a server that exited by itself while a descendant held its stdout kept the connection until its stop (now
  stopped at its exit; PL7c); every `End` on a Unix gobble does not release waited the whole grace (now the old order); R66's warn check
  filtered by pid; a spill snapshot shared its file (now a `detachable` writer). Second review: no blocker; the snapshot's Minor went
  with the snapshot; its notes are below.
* The plant runs showed tests that a plant of another row could hang or race, each fixed in the test: an `EINTR` from the runtime's
  preemption on the FIFO helpers' blocking `open` and `read`; two clock drivers advancing one timer (R13 now advances its grace once the
  server's exit is seen; `untilStopTree` steps past `StopGrace` by the seam); a fake process table carried from one subtest to the next
  (R83's cases are subtests now); R82's leader now exits first, so only the listing decides; R10's server timeout is set to an hour so
  only the cancel can end the call; R4's helpers sleep past any test's timeout and run outside the package's directory, so PL4's
  surviving grandchild fails its test and does not hold the plant's clone.
* Two production details came from the same runs: `Watch` emits its `exit` event once `Exit` is closed, and the ladder looks at the
  group once more when its grace ends, so a group that emptied by then is not SIGKILLed (R67).

#### Notes for the owner (not rows; nothing here changes a decided row)

* A blocked MCP call returns only once the whole stop has run: when stdin closes, the go-sdk calls the stopper's `Close` itself, which
  waits on the stop the `AfterFunc` began, so the call returns `KillGrace`, `StopGrace` and `StopTimeout` (and at most `WaitDelay`)
  after its cancel. R64's MCP bound (P2) should count it so.
* On Windows, `End` waits for the leader's exit with no bound after `TerminateJobObject`; R84 is Unix's.
* A command that leaves a survivor of SIGKILL (R84) reports its leader's status as 0, which `End` could not read, with the survivors'
  note after it.
* A stdio server that exits by itself is now stopped at its exit rather than at its session's close (R7's "normal end"); before P1 it
  was reaped at once and what it left ran until the close.

#### Records gates

On this macOS machine, after this entry was written: `make check-records` 0; `make markdownlint` 0 ("0 issues", its globs leave out
every `*MADR*` and `*PLAN*` file); `npx markdownlint-cli2@0.23.2` with the repository's config on scratch copies of this PLAN, the
0087 MADR and 0037-MADR renamed outside those globs: exit 1 for one rule only, MD004 (the records' own asterisk bullets), this PLAN 61
findings (41 at pass 1; this entry's bullets the rest), `docs/architecture.md` none; U+2028 and U+2029: none in the four files; the
disclosure guard's `redact` dry run 0, "would edit 0 file(s)"; `denyscan.py --changed` 0, "0 hit(s) in 27 file(s)". Logs:
`<scratch>/0087-p1b/logs/Z-g7-*.log`, `Z-g8.log`, `Z-g9-redact.log`.

Files changed by P1 (unstaged): `docs/architecture.md`, `docs/decisions/0037-MADR-hardening-integrity-and-performance.md`, the 0087
MADR and this PLAN, `internal/proctree/` (`doc.go`, `tree_unix.go`, `tree_windows.go`; new: `seams.go`, `tree_linux.go`,
`tree_darwin.go`, `tree_other.go` and four `_0087` test files), `mcpclient/` (`conn.go`, `proc.go`, `resources.go`, `tool.go`; new:
five `_0087` test files), `tool/builtin/shell.go` (new: two `_0087` test files).

#### After the review, 2026-12-16

The code review passed with no blocker. The owner's ruling, quoted exactly: **"Fix both, re-run, commit and push (Recommended)"**.

* **The test fix.** `TestMCPServerExitLaddersMembers_0087` took the pid of the first `exit` event recorded, so a late event from an
  earlier test's tree could hang it, now that `Watch` emits `exit` after `Exit` is closed. It now reads the server's own pid from its
  connection's transport under the connection's lock (`mcpclient/stop_0087_test.go`, the `cn.stdio.cmd.Process.Pid` lines). No other
  code changed.
* **This entry's wording.** "Each failure naming its row" is qualified above, under "Plants (g11)": plant.py ran with
  `"require_tags": false`, the tags were read from the logs, and the plants caught without a tag are listed by name.
* **Two new rows, built in P2.** R91 and R92 (the MADR's "Amendment, 2026-12-16 (P1 pass 2's review)"), in P2's Rows and Files and
  in the map; P2's follow-ups (a) to (e) are under P2.
* **Run again on the final tree,** whose change now hashes to `40d0b4401f8fe9ee` (`tree_hash.py` against `ab46c97`):

| Run | Host | Exit | Log |
| :--- | :--- | :--- | :--- |
| `env GOMAXPROCS=2 go test -race -count=50 -run '_0087' ./mcpclient`, `run-on-host --need linux --race` | the Linux machine (native, not a WSL distro) | 0 | `Y-g4r-linux-mcp.log` |
| the same, `run-heavy --` | this Mac | 0 | `Y-g4r-darwin-mcp.log` |
| `mcpclient`'s plants: PL7b, PL7c, PL10, PL10-resource, PL11a, PL11a-resource, PL11b, PL11c, PL13c, PL15, PL53b, PL54b | the Linux machine | 12 run, 12 caught | `Y-plants-linux-mcp.log` |
| PL11a, PL11a-resource, PL11b, PL11c | this Mac | 4 run, 4 caught | `Y-plants-darwin-mcp.log` |
| PL11a, PL11a-resource, PL11b, PL11c | the Windows laptop | 4 run, 4 caught | `Y-plants-windows-mcp.log` |
| g2, `run-heavy -- make pre-add-check FILES=mcpclient/stop_0087_test.go`: "1 file(s) clean" | this Mac | 0 | `Y-g2-preadd.log` |
| `go vet ./mcpclient` for darwin, linux and windows | this Mac | 0, 0, 0 | `Y-vet-*.log` |
| g7: `make check-records`; `make markdownlint`; `markdownlint-cli2@0.23.2` on scratch copies of this PLAN, the 0087 MADR and 0037-MADR (MD004 alone, the records' asterisk style); U+2028 and U+2029 none | this Mac | 0; 0; 1, MD004 only | `Y-g7-*.log` |
| g9: the disclosure guard's `redact` dry run, "would edit 0 file(s)" | this Mac | 0 | |

### Re-ground, 2026-12-18 (records only; no phase ran)

```text
date                 2026-12-18
records changed      this PLAN (pass 7 note at the top; Base and pins re-pinned to `1a9ae0f` and go-shared `313ca28`
                     [record pass 8: `313ca28` changed records only; check_claims.py is at edded0b, its symbol
                     mode at 8c381df];
                     Prerequisites and P2/P5/P7 needs re-pointed from 0076 (superseded by 0089) to 0089 P14 / 0089 P6;
                     base pins elsewhere unchanged; 0076 references kept only as dated history)
                     0087-MADR (pass 7 note at the top; dated annotations, no row re-decided
                     [record pass 8: R28 and R30 rested on what 0089 deletes; re-decided at pass 8])
citation audit       every `path:line` in both records re-resolved: repo files at their cited revisions, stdlib at
                     go1.27.5 (`go env GOROOT`), x/sys at `v0.49.0`, MCP go-sdk at `v1.8.0`, go-selfupdate-lib at
                     `v1.26.4`, acp-go-sdk2 at `9f34f17` (= v1.38.0 + two docs commits
                     [record pass 8: wrong; v1.38.0-6-g9f34f17, six commits, one of them,
                     a439e61, changing go.mod, CI and scripts/check_go_pins.py]). No missing target; no claim
                     found false at its pinned revision. Line-drifted references are annotated inline where they would
                     otherwise mislead, not silently renumbered.
uncommitted state    gobble-cli clean at `1a9ae0f`; acp-go-sdk2 holds the uncommitted 0064 pair (proposed) and two
                     index rows; nothing here commits or tags anything.
```

### Record pass 8, 2026-12-19 (records only; no phase ran)

Base: gobble-cli `1a9ae0f` (`main`, equal to its remote), with record pass 7's uncommitted edits to this pair and `docs/README.md`,
kept and corrected; nothing else uncommitted. No source, test or configuration file changed; nothing staged or committed. The
owner's rulings of 2026-12-19, quoted in the MADR's "Record pass 8, 2026-12-19":

* **"Fix the errors, then commit (Recommended)".** Each fact checked with read-only git first. go-shared: `git log -- scripts/check_claims.py`
  lists `8c381df` (2026-12-19, the symbol mode) and `edded0b` (2026-12-16, the checker); `git show --stat 313ca28` lists three record
  files. acp-go-sdk2: `git describe --tags 9f34f17` is `v1.38.0-6-g9f34f17`; `git log v1.38.0..9f34f17` lists six commits;
  `git show --stat a439e61` lists `go.mod`, `.github/workflows/ci.yml` and `scripts/check_go_pins.py` among eleven files. gobble-cli:
  `5cc4f77` is dated 2026-12-16 18:46; `ab46c97`'s PLAN holds no P0 entry and `5cc4f77`'s holds it once. Corrected here: the pass 7
  note, Base and pins (go-shared, acp-go-sdk2), the Prerequisites header (now `1a9ae0f`) and the g10 row, P1's date (two places), this
  record's opening sentence, and the pass 7 re-ground block. In the MADR: its pass 7 note, the pass 7 pointers, the front matter.
* **"Re-decide now in 0087's record pass (Recommended)".** R28 re-decided on 0089's X5 and RS3 (P2: `TestStopAllJoinsStoppedRun_0087`,
  PL28a, PL28b; 0089's B25 and L3 tests as guards, in place of 0076's); R30 re-decided on 0089's close step (7), L6 and L21 (PL30b);
  R29 and R31 annotated; R49 re-opened as the MADR's Q26, so P5 waits for its ruling. 0089's RS3 is handled in P2 through R28.
* **"After 0089 P5 (Recommended)".** P2's Needs; the rule "Beside 0089"; P3's and P4's exits; P5's and P7's Needs keep 0089 P14;
  0089-PLAN's follow-up for 0087 carries the matching note.
* **"Merge P6 into P3".** P6's heading and text struck, its number retired; P3 gains step 8, R5 and R37, P6's Files and the exit's
  Windows legs; the map's R5 and R37 lines, the scope's notes line, the acp-go-sdk2 pin, the Prerequisites row and the rollout say P3.
* **acp-go-sdk2's 0064 (the owner's rulings, relayed).** Recorded in the acp-go-sdk2 pin, the Prerequisites row and P3's Needs: the
  export adopts gobble's API, acp-go-sdk2's floor rises to Go 1.27, its review, one fix pass and build come before the owner's tag,
  `v1.39.0` expected, which P3 needs with `go.mod` moved to it.

Counts after the pass (`count_rows.py`, a scratch script of the coordinator's session, reading the MADR's state table and this map):
92 rows, 85 decided, 6 out of scope (R19, R20, R21, R22, R38, R51), 1 open (R49); 85 map lines for decided rows, none missing, and
R49's line kept, marked open. *(Later in pass 8, Q26 ruled: 86 decided, 6 out of scope, 0 open; 86 map lines, R49's decided.)*

Not done, and why: R49 is not decided (a real choice, put to the owner as Q26); the MADR's status line is left `accepted` with R49
open, for the owner to rule with Q26; 0089's records are edited only in the two places the coordinator named (the PLAN's status note
and its follow-up for 0087); acp-go-sdk2's 0064 records are not touched (their own pass). *(Q26 ruled later in pass 8, 2026-12-19, "Both: abandoned and late reports (Recommended)": R49 decided in P5, its test and plants PL49a to PL49d mapped; the MADR's state table holds 0 open; 0089-MADR's L3 and T11 carry the pointer, and its two "after P14" statements for 0087 P2 now read "after 0089 P5" under R56 as amended. Not done: no build, no source; 0089's status stays `accepted`.)*

### Amendment, 2026-12-21 (acp-go-sdk2 0064 record pass 3; records only, no phase ran)

Applies the owner's rulings of 2026-12-21 that acp-go-sdk2's `0064-MADR-export-the-process-tree-and-supervisor.md` (acp-go-sdk2) needs of this record, quoted in the MADR's "Amendment, 2026-12-21
(acp-go-sdk2 0064 record pass 3)": D1 "Add both to 0064 now (Recommended)", D2 "Return when End returns (Recommended)", D3 "Export a proof-gated
group ladder (Recommended)", D4 "Catch all, dump, ladder (Recommended)", D5 "R58 waits grace + 2×WaitDelay (Recommended)", and the acceptance
"Accept; build it (Recommended)". No source, test or configuration file changed; nothing staged or committed.

* **MADR rows amended:** R16, R18, R58, R61, R64, R71, R76, R91, R92, each with its superseded text struck through and kept; the MADR's
  amendment section holds the ruling table and the m13 notes.
* **Moved to acp-go-sdk2's 0064 P2:** PL18a, PL18b (as the SDK states it), PL91, PL92; R92's test. gobble's R18 and R91 tests stay as
  integration guards; PL18c and PL58b are new gobble plants.
* **P2:** drops R91 and R92 and the `internal/proctree/` Files entry. R91's shell reading moves to P3, where the export's
  `Report.Status` exists. P2's exit criterion is otherwise unchanged.
* **P3:** Needs name the tag `v1.39.0` carrying 0064 and the API names `EndGroup`, `ErrProofFailed`, `StartLocked` returning `(*Tree, error)`
  and `Report.Status`; a note lists R91's reading, R18's proof, R61's signal set and name, R58's `grace + 2 × WaitDelay`, R71's
  `StartLocked`, and the m13 hand-offs (the SDK's `WaitDelay`, `Prepare`'s error, an alias for two `proctree` imports, R80's build-id token).
* **Rows-to-tests map:** R16, R18, R58, R61, R64, R71, R76, R91 and R92 amended; the count stays 86 decided rows mapped.
* **Not done, and why:** the SDK's tag does not exist yet, so nothing here is verified against it; `docs/README.md`'s 0087 rows are
  unchanged because they hold no state this amendment changes; no gate was run on code (none changed).

### Record pass 9, 2026-12-22 (records only; no phase ran)

**Deviation on P1, dated 2026-12-22.** P1's ladder, committed, reads a Linux `Z` as a process that has exited. CI run
51222947904 failed `TestMCPStopEndsTree_0087` on Linux on it (the holder's FIFO open after `Close`,
`mcpclient/stop_0087_test.go:208`). The owner ruled **"Thread-aware rule, SDK + gobble (Recommended)"**. The MADR gains R93 to R97 and dated notes on R4, R7, R13,
R41, R67, R75, R83, R84 and R85, and returns to `proposed` until the owner accepts the pass. This PLAN gains P1b (above), its
rows in the map, and P3's tag moves to `v1.39.1`.

**The Windows freeze, probed before the record.** The freeze probe, 2026-12-22 (a scratch Go module outside every tree, on the Windows laptop, a kill-on-close job as gobble's): **seq**, the job frozen and then the leader's `CreateProcess`: 250 trials, 0 failures; every start failed with `ERROR_NOT_ENOUGH_QUOTA` (1816), 250 of 250, no pid returned, so the child never ran; the snapshot listed 2 of 2 members; the sentinel pipe read end of file once every snapshot handle was signalled. **storm**, the leader starting children continuously and the freeze at a random point: 250 trials, 0 failures, 476 starts before the freeze, 0 after, 270 refused with 1816, 3 to 6 members listed. **The plant, no freeze**: seq, 50 of 50 starts succeeded after the would-be freeze (caught); storm, 0 of 50 sentinel failures, so the sentinel does not catch a missing freeze and the freeze's test asserts the refusal through a seam instead. Microsoft documents a process past the limit as terminated at its association; what was seen is stronger: the start itself fails. The probe ran on the Windows laptop through
`run-on-host --host`; nothing in this tree was changed by it.

**Gates.** `make check-records` and markdownlint on a scratch copy of the tree with this pass's edits: in the builder's report.
Nothing staged.

### Record pass 10, 2026-12-22 (records only; no phase ran)

**Why.** The missing-case review of record pass 9 found six gaps, M1 to M6. The owner ruled them in one prompt: M1 **"Live,
and report it (Recommended)"**, M3 **"Fail safe and name them (Recommended)"**, M4 **"Members on Attach, leader after Release
(Recommended)"**, and M2, M5, M6 and the darwin evidence **"Apply all four"**. The MADR's entry "Amendment, 2026-12-22 (the
thread-aware rule's missing cases, record pass 10)" quotes them.

**What changed.**

* The MADR adds three rows: R98 (an unreadable member counts as live and sets `ListErr`), R99 (the Windows enumeration's
  failures: the buffer grown on `ERROR_MORE_DATA`, `ListErr` and a full `WaitDelay`, `NoHandle`) and R100 (an `Attach` tree's
  `End` waits on its members; after `Release`, `End` waits on the leader only).
* It puts dated notes on R13 (PL13d moves to the SDK at P3), R85 (`reapZombieChildren` uses `ended`; a `zmain` adopted child),
  R92 (its bound built in P1b), R93 (`Z`/0 and `X`/0, PL93b) and R97 (more than 64 handles, PL97c, PL97d). It cites the
  reviewer's darwin probe.
* This PLAN: P1b gains those rows' tests, eleven plants (PL93b, PL98a, PL98b, PL97c, PL97d, PL92, PL99a to PL99c, PL100a,
  PL100b) and its files; its size is now M. The rows-to-tests map gains them, with each one's SDK home at P3. PL13d's "stays
  gobble's" is struck. P3's first step lists the moves.

**Re-grounded at `e7252fd`.** `internal/proctree/tree_linux.go:44`-`:46` (the stat read's error dropped), `:48`-`:51` (the
`readUID` error dropped), `:120`-`:122` (the re-check); `internal/proctree/tree_windows.go:36`-`:65` (`Attach`, which keeps
no process handle, `:54`-`:59`), `:104`-`:116` (`End`; the unbounded wait `:111`), `:118`-`:123` (`Release`);
`internal/proctree/seams.go:194`-`:199` (`Report`, no `NoHandle`). acp-go-sdk2 at `10a8056`: `proctree/tree_linux.go:79`-`:86`,
`proctree/supervisor_linux.go:59`, `proctree/report.go:31`.

**Counts.** The MADR: 100 rows, 94 decided, 6 out of scope, 0 open. It stays `proposed` until the owner accepts it. P1b
needs that and the owner's word.

**Gates.** The coordinator's `gate_compare.py` on a scratch copy of HEAD with only the 0087 pair and its rows: in the
builder's report. Nothing staged.

### Phase P1b, pass 1 (2026-12-22)

Base: gobble-cli `fb4300e` (`main`; 0092 P3 committed, the 0087 records at `dbf7fa8`), the owner's word relayed by the
coordinator: **"Accept both, build P1b then SDK P5 (Recommended)"**. Built on a scratch clone of `fb4300e`; this pass's
paths were copied into the tree at its end, each only where the tree had not changed it. Nothing staged or committed.
acp-go-sdk2 is not touched, and nothing here depends on it.

#### Verdict

**Stopped, not complete.** The code is built for every row; on this macOS machine and the Windows laptop every test
passes; 9 of the 10 Windows plants are caught. Two stops, by the Rules' "Stops" ("the same step failing twice") and the
brief's stop rule ("an unexpected state, or the same step failing twice, ends your task"):

1. **PL97a is not caught by its test**, twice: `TestJobEndWaitsForMembers_0087` passed under the plant at `-count=1`
   (its other failures, `[R97]` and `[R99,R97]`, came from `TestJobEndWaitsBeyond64_0087/returns_after_the_70th`,
   `TestJobPidListGrows_0087` and `TestJobMemberNoHandleNamed_0087`), then at `-count=50` as a command plant: "nothing
   failed". On the Windows laptop the pipe had closed by the time `End` returned under the `ActiveProcesses` wait, 50 of
   50; the record's 500 of 500 (R97) was not reproduced by this test.
2. **No Linux run.** The Linux machine refused every heavy run: free space below the floor on the volume holding its Go
   build cache, "9.8 GiB free, floor 10 GiB; … nothing run" (exit 75); `df` read 9.8 GiB free three more times over the
   next 30 minutes. So none of the 7 Linux plants, the Linux tests on the final tree, the Linux race
   repeats (R95, g4r), `make check-test-isolation`, or CI's Linux steps ran.

#### Re-ground

Every cite of the MADR and of this phase holds at `fb4300e`: `git diff --stat e7252fd fb4300e -- internal/proctree
mcpclient/stop_0087_test.go` is empty, and each cited line reads as the records say (`tree_linux.go:44`, `:45`, `:48`,
`:51`, `:63`, `:86`, `:89`, `:120`, `:122`; `tree_unix.go:163`, `:227`, `:274`, `:292`; `tree_windows.go:21`, `:33`, `:36`,
`:44`, `:54`, `:65`, `:67`, `:104`, `:108`, `:111`, `:116`, `:118`, `:123`; `seams.go:194`, `:197`, `:199`;
`mcpclient/stop_0087_test.go:208`). Log: `<scratch>/gobble-0087-p1b/logs/reground-fb4300e.log`.

#### What was built

* **`internal/proctree/tree_linux.go`.** `readStat` reads `/proc/<pid>/stat` once and `parseStat` takes the state, the
  group, `num_threads` (field 20) and the start time from it; `ended` is `Z` or `X` with `num_threads` 1 or less (R93).
  `listGroup` drops the ended; only `ENOENT` or `ESRCH` means gone, and any other stat or status failure lists the pid as
  live with an error naming it (R98). `signalMember`'s re-check uses `ended` (R96). The `/proc` seam is `procFS`
  (`names`, `stat`, `status`).
* **`internal/proctree/tree_unix.go`.** `member` gains `err`; the waits, `survivors`, `reapWhenGone` and `perMember` read
  it: an unreadable member is live in the grace and after the SIGKILL, puts its error in `ListErr`, is never signalled by
  pid, is not named a survivor, and does not hold the off-call reap (R98). `addPid` moved to `seams.go`.
* **`internal/proctree/tree_windows.go`.** `Attach` keeps a `SYNCHRONIZE` handle on the leader. `End` freezes the job
  (`JOB_OBJECT_LIMIT_ACTIVE_PROCESS`, limit 1), lists `JobObjectBasicProcessIdList` (a list that does not fit grows to
  the reported count and is queried again), opens each pid with `SYNCHRONIZE` and `PROCESS_QUERY_LIMITED_INFORMATION`
  and keeps it only while `IsProcessInJob` says so, terminates the job, then waits, in batches of 64, on every handle
  and on the leader, on the clock set, up to `WaitDelay`; what is not signalled is named in `Survivors` and waited for
  off the call, where a `Watch` tree's leader is reaped (R97, R92). A failed freeze or list goes in `ListErr` and the
  wait runs the whole `WaitDelay`; a member `OpenProcess` refuses goes in `NoHandle` (R99). An `Attach` tree's leader is
  never reaped; after `Release`, `End` waits on the leader alone (R100). The calls are a seam, `jsys`.
* **`internal/proctree/seams.go`.** `Report.NoHandle []int` (R99) and its text; the `Event` ops `freeze`, `list`,
  `snapshot` and Windows' `wait`.
* **Tests.** `ladder_0087_linux_test.go`: the `zmain` helper, `TestProcessEndedRule_0087` (15 cases), `FuzzReadStat_0087`,
  `TestLadderZombieLeaderWithThreadsIsLive_0087`, `TestLinuxPerMemberSignalsZombieLeaderWithThreads_0087`,
  `TestLadderUnreadableMemberFailsSafe_0087`. `job_0087_windows_test.go`: R97's, R92's, R99's and R100's nine tests.
  `mcpclient`: `TestMCPStopEndsTree_0087/main_thread_exited` (Linux) and `/multithreaded_holder`, the holder's two modes.
* **Docs.** `docs/architecture.md:165` (`internal/proctree`'s row) — fixed; `internal/proctree/doc.go` — fixed.

Placed outside P1b's Files list, recorded here, no row changed: the `zmain` helper is in `ladder_0087_linux_test.go`,
not `tree_test.go`, which builds on every OS while `exit(2)` alone is Linux's; `mcpclient/holder_0087_linux_test.go`
(new) holds the holder's Linux `exit(2)`; the `/proc` seam is three functions, not a root path, since a file cannot give
`EACCES` to root or `ESRCH` at all; the docs rows above. Tags naming two rows, where one assertion checks both:
`[R93,R94]` (the `Z`-with-threads cases), `[R96,R94]`, `[R13,R94]`, `[R13,R95]`, `[R99,R97]` (the wait on each listed
member) and `[R100,R97]` (R97's wait on an `Attach` tree). The fake job's trees are `Watch` trees whose leader has
exited, so PL100a, which returns early only for `Attach` trees, does not reach them.

#### Plants (g11)

go-shared `scripts/plant.py` from its checkout, shipped by `run-on-host --extra`; plants files
`<scratch>/gobble-0087-p1b/plants/plants-<host>.json`, written by `<scratch>/gobble-0087-p1b/tools/make_plants.py`.

| Host | Plants | Result |
| :--- | :--- | :--- |
| the Windows laptop (`plants-windows-4.log`) | PL97a to PL97d, PL92, PL99a to PL99c, PL100a, PL100b | 10 run, 9 caught; PL97a not caught |
| the Linux machine | PL93, PL93b, PL94, PL13d, PL96, PL98a, PL98b | not run: the host's free-space floor (exit 75, `plants-linux-1.log`) |

Failing lines: PL97b `[R97] a start after the snapshot said "started 3580", want "refused 1816"`; PL97c `[R97] End
returned without waiting on the 70th member`; PL97d `[R97] the member 54008 still running is not named`; PL92 `panic: test
timed out after 2m0s` in its own test; PL99a `[R99] member 165 was not listed (64 listed)`; PL99b `[R99] End returned
before WaitDelay after a failed freeze`; PL99c `[R99] the member that could not be opened is not named`; PL100a `[R100,R97]
a member's pipe is open once an Attach tree's End returned`; PL100b `[R100] End after Release took the step "freeze"`.
PL97a: `nothing failed` (run 4, `-count=50`); run 2, `-count=1`: its own test not among the failures.

Within the pass: PL97d first hung `TestJobEndWaitsBeyond64_0087` (an `End` that named no member waited for them on the
call); `End` now decides between the call and off the call by whether every handle is signalled, not by `Survivors`.
`TestAttachEndWaitsForMembers_0087` failed once in 10 on another test's late reap; it now reads its own leader's reap.

#### Gates

| Gate | Command | Host | Exit |
| :--- | :--- | :--- | :--- |
| g1 | `go test -count=1 ./internal/proctree ./mcpclient ./tool/builtin` | this Mac | 0 |
| g2 | `run-heavy -- make pre-add-check FILES="<the 10 changed Go files>"`: "10 file(s) clean (gofmt, golangci-lint, govulncheck)" | this Mac | 0 |
| lint, cross-OS | `GOOS=linux` and `GOOS=windows golangci-lint run` over `internal/proctree`, `mcpclient`: 0 issues (a first G304 on a variable `/proc` path fixed by splitting the seam) | this Mac | 0, 0 |
| g4r | `run-heavy -- env GOMAXPROCS=2 go test -race -count=50 -run '_0087' ./internal/proctree ./mcpclient` (R95's `/multithreaded_holder` included) | this Mac | 0 |
| g6 | `run-heavy -- make preflight`: "preflight passed" | this Mac | 0 |
| g16 | `go test -count=20 ./internal/proctree`; `TestJobEndWaitsForMembers_0087` `-count=50` (plant run 4's baseline) | the Windows laptop | 0; 0 |
| Linux | every Linux test, plant, race repeat and CI step; `make check-test-isolation` | the Linux machine | not run (exit 75) |

Not run, and why: the Linux legs (above); the Windows and darwin full suites, `make race` and the Windows
`make preflight` (stopped before them); `code-reviewer` (stopped). `TestMCPStopEndsTree_0087` under `-count=50` on Linux
is not run; on Linux it passed once on an earlier tree, with both sub-tests. Logs: `<scratch>/gobble-0087-p1b/logs/`.

#### Open, for the owner

*(2026-12-23: PL97a ruled by the owner, **"Catch it with the 64-handle test (Recommended)"**: its catch is
`TestJobEndWaitsBeyond64_0087`, caught there in run 2, "[R97] End returned without waiting on the 70th member"; dated
notes on R97's plant cell in the MADR and on PL97a's row of this phase's plant table; no code change, no new run. The
Linux machine's free space still waits on the owner.)*

* **PL97a.** (1, recommended) Re-home PL97a's catch to `TestJobEndWaitsBeyond64_0087`, which fails under it every time
  (`[R97] End returned without waiting on the 70th member`, run 2) through the wait seam, and keep
  `TestJobEndWaitsForMembers_0087 -count=50` as the real-process guard: a dated note on R97's plant cell and this
  phase's table, no code. (2) Add to `TestJobEndWaitsForMembers_0087` an assertion, through `jsys.wait`, that every
  snapshot handle was waited on before `End` returned: one test change and a note on R97's test cell. (3) Probe a slower
  member teardown on the Windows laptop until the pipe stays open under PL97a: cost unknown, outcome uncertain.
* **The Linux machine.** (1, recommended) Free space on its cache volume above the 10 GiB floor, then a pass 2 that runs
  only the Linux legs. (2) Run the Linux legs once with `run-on-host --min-free-gb 9`, on the owner's word. (3) Wait
  for the floor to clear by itself: no date.

### Phase P1b, pass 2 (2026-12-23)

Linux legs, as pass 1 left them. No product code changed. Run on a scratch clone of `fb4300e` with only P1b's 13 paths
applied; the Linux machine's free space was fixed first. The runs queued behind other streams; a network outage cut the
steps run after `make archtest`, and only the steps with no result were re-run. Logs:
`<scratch>/gobble-0087-p1b/logs/p2-*.log`.

#### Verdict

**Stopped at one failure outside P1b's paths:** `make check-test-isolation` on the Linux machine exits 2 on
`acpserver` `TestMinionDelivery_0076/depth1_inbox` (`minionbg2_0076_test.go:139: [R83] s2 made 2 request(s), want at
least 3`). `acpserver` is not among P1b's paths, and the same test passed in the plain `go test -count=1 ./...` on that
machine in the same pass. Not re-run, by the stop rule; a timing flake is not yet told apart from an isolation-only
effect. Everything else passed.

| Step | Command | Host | Exit |
| :--- | :--- | :--- | :--- |
| plants | go-shared `scripts/plant.py`, 7 Linux plants, controls first: PL93, PL93b, PL94, PL13d, PL96, PL98a, PL98b | the Linux machine | 0; 7 of 7 caught |
| 50-run | `go test -count=50 -v -run TestMCPStopEndsTree_0087 ./mcpclient`: 50 PASS each of the test, `/main_thread_exited`, `/multithreaded_holder` | the Linux machine | 0 |
| race repeat | `GOMAXPROCS=2 go test -race -count=50 -run _0087 ./internal/proctree ./mcpclient` | the Linux machine | 0 |
| go test | `go test -count=1 ./...`; `go -C acpext test -count=1 ./...` | the Linux machine | 0; 0 |
| preflight, archtest | `make preflight`; `make archtest` | the Linux machine | 0; 0 |
| race | `make race` | the Linux machine | 0 |
| tidy | `go mod tidy -diff`; `go -C acpext mod tidy -diff` | the Linux machine | 0; 0 |
| shellcheck, actionlint | `shellcheck scripts/*.sh`; `go run github.com/rhysd/actionlint/cmd/actionlint@v1.7.12` | the Linux machine | 0; 0 |
| isolation | `make check-test-isolation` | the Linux machine | **2** (above) |
| Windows | `make preflight PYTHON=python`; `go test -count=1 ./...` | the Windows laptop | 0; 0 |

Plant failures seen (each plant red, its control green): PL93, PL93b `[R93] listed true, want false`; PL94 `[R94] want
the grace, SIGKILL, then the reap`; PL13d `[R13,R94] the server's child outlived its stop`; PL96 `[R96,R94] the member
whose main thread exited was not signalled after its re-check`; PL98a, PL98b `[R98] listed false, want true`.

### Deviation, 2026-12-23 (a pre-existing test race in R7's member; test code only)

**Found.** CI run 51376158058 (macOS 15) hung in `TestNormalEndLaddersLeftMember_0087` (R7). The test and its helper are as
committed in `5cc4f77`, so the race is pre-existing; P1b did not touch `tool/builtin`. The member ignored SIGTERM only after it
forked; a ladder SIGTERM that landed first killed it before it opened the FIFO, and `held` blocked on the reading open for good.
About 1 run in 500 on a macOS machine; every run with a 0.2 s delay before the trap.

**Decision.** The owner ruled **"Ignore TERM before fork, guard the wait (Recommended)"**. R7's member ignores SIGTERM from birth; `held(t, done)` fails with "[R7] the member
never opened the FIFO" (R26 and R27 carry their own tags) when the command ends before a holder opens the FIFO, and frees the
reader. No wall-clock deadline decides. MADR: a dated note on R7, R26 and R27 and "Amendment, 2026-12-23 (a test race in R7's
member)".

**Scope added.** `tool/builtin/shell_0087_unix_test.go` only; no product code. Evidence is in the builder's report.

### Record pass 11, 2026-12-25 (records only; no phase ran)

On the owner's ruling, quoted: **"Records now, build after P5d (Recommended)"**. Written in a scratch clone of gobble-cli at
`1331f71`; 0089 P5c's uncommitted tree read only. No code, test or plant changed; nothing staged or committed.

* **Re-ground.** P2 to P7's cites and P2's rows' cites, 33 in all: 22 hold, 4 moved (R1's two, R29's, follow-up (e)'s
  `tree_windows.go:99` → `:109`), 2 gone (R30's `endTurns` and `endRuns`, as pass 8 recorded), 3 absent at `1331f71` and present in
  P5c's tree, 2 absent until 0089 P5d. Each moved cite carries a dated note in place; the list is the MADR's "Re-ground and
  review (2026-12-25)". By hand: these records hold no g10 evidence rows, so g10 reports "no evidence rows" for each, as before
  this pass.
* **Review.** Eight draft rows, R101 to R108 (Q27 to Q34), `open`, three options each, the recommended first: the foreground
  report at the cancel's bound (R101), a terminal released off the close (R102), Windows `End` against `Release` (R103), the
  fail-safe wait under a fake clock (R104), a queued run stopped before `Opening` (R105), the depth-2 cascade (R106), the
  registry against 0089's tree after a reload (R107), and when "stuck" is read for an abandoned run (R108). The MADR is
  `proposed` until the owner rules them; their tests and plants join the rows-to-tests map then.
* **P2's gate.** P2 waits for 0089 P5d's commit and for those rulings (P2's Needs, dated note).

### Record pass 12, 2026-12-25 (records only; no phase ran)

The owner ruled R101 to R108 (Q27 to Q34): R101 "Name it in the report at the limit (Recommended)", R102 "Listed until its release ends (Recommended)", R103 "Lock in proctree now (Recommended)", R104 "Test helper advances the delay (Recommended)", R105 "Make its scope latched (Recommended)", R106 "One stop per run, deepest first (Recommended)", R107 "The table is the source (Recommended)", R108 "Keep a 'was stuck' mark (Recommended)". The MADR is `accepted` (108 rows, 102 decided, 6 out of scope, 0 open).

* **Where the work sits.** R103 and R104 are P2's first steps, in `internal/proctree/tree_windows.go` and the test helper (P2's Files gain that file for the step; the guard moves to acp-go-sdk2 at P3). R102, R105 and R106 are P2; R101, R107 and R108 are P5. P2's "Record pass 12 steps", P5's, and the "Record pass 12 rows" map carry them.
* **R103 leaves R100 as is** (dated 2026-12-25, the owner: "Keep R100: wait on the leader (Recommended)"): `End` after `Release` waits on the leader alone and uses no handle; the lock only keeps `End` and `Release` off the job handle together.
* **Not done.** No code, test or plant ran; nothing staged or committed. P2 still waits for 0089 P5d's commit.

### Deviation, 2026-12-26 (P1: a test race in R11's blocked write; test code only)

**Found.** The macOS CI job of the `v0.14.0` tag hung for 10 minutes in `TestMCPBlockedWriteStopsServer_0087/resource`, P1's
R11 test. The dump: the test in `stopGrace`, waiting in `FakeClock.WaitTimers(1)` (`mcpclient/stop_0087_test.go:94`,
`internal/proctree/seams.go:118`); `driveGraces` in `Cond.Wait` (`mcpclient/fixture_0087_test.go:415`); no product goroutine
left. Pre-existing since P1 pass 2: `blockedWrite` rests on "the server reads nothing, so it does not exit on stdin's end"
(`stop_0087_test.go:94`), which is false. `stallReader` stalls only reads that begin after its flag (`fixture_0087_test.go:66-70`);
go-sdk's reader goroutine can already be inside `os.Stdin.Read` (go-sdk `v1.8.0` `mcp/transport.go:524-527`). When the stop
closes stdin (`mcpclient/proc.go:103`) before the 4 MiB write's first byte is in the pipe, that read returns end of file, the
server exits, and the StopGrace timer is made and stopped at once (`proc.go:105-110`); `stopGrace` can miss it and wait for good.
The product is right (R11: "after grace, or at once once the server has exited"). Both cases of
`TestMCPBlockedWriteStopsServer_0087` and `TestMCPBlockedWriteTimeout_0087` share `blockedWrite`, so all three carry the race. A
forced order, AD (the gated write held until stdin closes; the test held until the server's exit and reap before `stopGrace`),
hangs every run on this macOS machine.

**Decision.** The owner ruled **"First byte in the pipe first (Recommended)"**. `gatedStdin.Write` writes `p[:1]`, says the first
byte is in the pipe, then writes the rest; `blockedWrite` waits for that after `close(g.gate)` and before it advances the clock
to `KillGrace`, so the stop closes stdin only after the first byte. No product change, no deadline, no skip. MADR: a dated note
on R11 and "Amendment, 2026-12-26 (a test race in R11's blocked write)".

**Scope added.** `mcpclient/fixture_0087_test.go` and `mcpclient/stop_0087_test.go` only; no product code. Three properties of the
fixture make the plant below deterministic, with no clock (no test in the tree runs the forced order itself): the gated write puts its first byte in the pipe only when the test asks
(`firstByte`) or once stdin has closed, so a test that does not ask always meets the close first; the `stall` tool sets its
flag only once go-sdk's reader has a read in flight (`stallReader.stall` waits on the reader's flag), so the read that can
return stdin's end is always there; and the server marks `stdin-end` when a read of its stdin fails, which `checkStopped` turns
into a failure, "the server read stdin's end", once the tree has ended.

**Red, green and plants** (this macOS machine, a scratch clone per variant; `go test`'s `-timeout` a hang guard only). The
red, green and AD runs used scratch variants: `FORCE_0087` exists only in the builder's variants script, not in the tree, so
those commands cannot be re-run from the repository; the variants script and logs are in the builder's scratch directory:

| Variant | What it is | Command | Result |
| :--- | :--- | :--- | :--- |
| red | AD on the unfixed tests: the gated write held until stdin closes; the test held until the server's exit and reap before `stopGrace` | `FORCE_0087=AD go test -count=1 -run 'BlockedWrite.*_0087' -timeout 90s ./mcpclient` | exit 1: `panic: test timed out after 1m30s`, the test in `stopGrace` (`FakeClock.WaitTimers`), as in the CI dump |
| green | AD as the fix allows it: the write's rest held until stdin closes; the test held until the close before `stopGrace` | `FORCE_0087=AD go test -count=20 -v -run 'BlockedWrite.*_0087' -timeout 600s ./mcpclient` | exit 0; 60 of 60 legs PASS |
| AD verbatim on the fix | the write held before its first byte until stdin closes | `-count=1 -timeout 60s` | hangs by design: the test waits in `firstByte`, the write waits for the close; the fix forbids AD's order, so AD itself cannot run green |
| plant | the fix with `blockedWrite`'s `firstByte()` removed | `go test -count=20 -v -run 'BlockedWrite.*_0087' -timeout 300s ./mcpclient` | exit 1; 60 of 60 legs FAIL, each "[R11] the server read stdin's end: the stop closed stdin before the request's first byte" (or `[R12,R11]`); no hang |
| plant, AD's test side | the plant, the test held until the server's exit and reap | `FORCE_0087=AD … -timeout 60s` | exit 1: hangs in `stopGrace`, as the CI job did |

Before the stall waited for a read in flight, the same plant failed 24 of 30 legs: a leg passed when go-sdk's reader had not yet
begun its read, the one run where the race cannot happen. The stall's wait made it 60 of 60.

**Gates** (the fix's tree, before its commit):

| Step | Command | Host | Exit |
| :--- | :--- | :--- | :--- |
| pre-add | `make pre-add-check FILES="mcpclient/fixture_0087_test.go mcpclient/stop_0087_test.go"` (gofmt, golangci-lint, govulncheck) | this macOS machine | 0 |
| vet, lint | `go vet ./mcpclient`; `golangci-lint run ./mcpclient`; each with `GOOS` linux, darwin and windows | this macOS machine | 0 (6 of 6) |
| records | `make check-records`; `make markdownlint` | this macOS machine | 0; 0 |
| race repeat | `go test -race -count=200 -run '_0087' ./mcpclient -timeout 40m` | this macOS machine | 0 (1,028 s) |
| race | `make race` | this macOS machine | 0 |
| race | `make race` | the Linux machine | 0 |
| race repeat | `GOMAXPROCS=2 go test -race -count=50 -run _0087 ./mcpclient` | the Linux machine | 0 (299 s) |
| Windows | `go test ./mcpclient -count=1` | the Windows laptop | 0 |
