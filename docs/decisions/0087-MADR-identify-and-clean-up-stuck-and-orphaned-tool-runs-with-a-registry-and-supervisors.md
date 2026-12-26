---
status: accepted
date: 2026-12-26
decision-makers: repository owner
consulted: "gobble-cli at `cb50112` (`main`), read-only, its code cited there; 0076 Amendment 41 as committed at `e1512bf` (pass 1 read it uncommitted in the tree); the coordinator's report `0004-REPORT-tool-process-management-across-agent-harnesses.md` (coordinator repository) and its three research files; the 0076 Amendment 41 pass 2 open rows and their missing-case review; this record's pass 1 missing-case review; codex `88eff82bd7`, grok-build `2bdd1d6a63`, opencode `b79bab9157`, Kilo `6d09546fb0`, goose `c546eaa1cd`, qwen-code `36fc21f5d8`, pi `356d346e48`, read at those commits and never built or run; go1.27.4, `golang.org/x/sys` `v0.49.0`, the MCP go-sdk `v1.8.0`, acp-go-sdk2 `v1.38.0` and go-selfupdate-lib `v1.26.3` as `go.mod` requires them; magic-cli-remote `19b91e6f`; throwaway probes run on 2026-12-10, outside the repository, on the Mac host, on WSL2 Ubuntu 24.04 on the Windows laptop (a real Linux kernel, which `run-on-host --need linux` chose for the supervisor's cost and the zombie group) and on the native Linux host (the facts probe) (More Information); record pass 7, 2026-12-18: gobble-cli at `1a9ae0f`, clean tree; 0076 superseded by 0089 on 2026-12-17; 0064-MADR/0064-PLAN (the acp-go-sdk2 export) written, `proposed`; no row re-decided (record pass 8: not so; R28 and R30 were re-decided and R49 re-opened against 0089); record pass 8, 2026-12-19: gobble-cli at `1a9ae0f` with pass 7's record edits uncommitted; 0089-MADR and 0089-PLAN at `1a9ae0f`; go-shared at `8c381df` (`scripts/check_claims.py` added at `edded0b`, its symbol mode at `8c381df`; `313ca28` changed records only); acp-go-sdk2 at `9f34f17` (`v1.38.0-6-g9f34f17`) with its 0064 pair uncommitted; the coordinator's read-only assessment of 0087 and 0064 of 2026-12-19 (a scratch file of its session); the owner's rulings of 2026-12-19; record pass 4, 2026-12-16: gobble-cli at `3e16518` (`main`: 0076 P6b `fbf1679`, go1.27.5 `b39cbc9`, the `v0.13.0` release), its code re-read there; go1.27.5's `src/`, compared file by file with go1.27.4's for every standard-library file cited; go-selfupdate-lib `v1.26.4`; acp-go-sdk2 at `v1.38.0` (`internal/proctree`, `agentproc`) and its records 0019, 0023, 0026, 0027, 0029, 0030, 0038, 0039, 0041, 0044, 0050 and 0057; the coordinator's report again; the coordinator's assessment of 0087 and 0086 of 2026-12-16 (scratch files of its session); record pass 5, 2026-12-16: the missing-case review of record pass 4 (a scratch file of the coordinator's session), the owner's rulings of 2026-12-16, round 2, gobble-cli at `3e16518` re-read for the rows pass 5 adds, 0076-PLAN's P7 as it stands in the tree, and `run-on-host`'s own help for `--no-wsl` and `--race`"
informed: "the coordinator (0076 Amendment 41 hands its tool-process rows here)"
---
<!-- markdownlint-disable MD013 MD024 MD033 MD036 MD060 -->

# Identify and clean up stuck and orphaned tool runs with one run registry, a ladder that ends every tree, supervisors where the kernel has no death signal, and a start-up sweep

*(2026-12-16: accepted by the owner, AskUserQuestion, relayed by the coordinator. The question: "gobble 0087 (stuck and orphaned tool runs) is ready after six record passes, three of them record failures: 90 rows, 84 decided, 6 out of scope, 0 open, and its PLAN maps all 84 to tests and plants. Two consequences to know before accepting: (a) your R8 ruling means a long-running gobble keeps one ended ledger entry per finished unsupervised Linux tree until the next start's sweep; (b) R88 lets shutdown wait past Q12's 10 s for an MCP server configured with a longer stop. Accept the MADR and approve the PLAN?" The answer, quoted exactly with its label: **"Accept; build P0, P1 next (Recommended)"**. The two consequences named in the question, the ended ledger entries kept until the next start's sweep (R8, R55) and an exit that may wait past 10 s for a server with a longer configured stop (R88), are accepted with it.)*

*(2026-12-18, record pass 7, a re-ground; ~~no row moved~~ [record pass 8: not so; R28 and R30 rested on what 0089 deletes and were re-decided, and R49 was re-opened]: 0076 was superseded by 0089 (2026-12-17), 0064-MADR and 0064-PLAN — the acp-go-sdk2 export R75 and R76 call for — are written and `proposed`. Every `path:line` citation in this record was re-resolved against the trees as they exist today (repository files at their cited revisions; the standard library at go1.27.5; `x/sys` at `v0.49.0`; the MCP go-sdk at `v1.8.0`; go-selfupdate-lib at `v1.26.4`; acp-go-sdk2 at `9f34f17`); nothing cited is missing and no claim was found false at its pinned revision. What moved: the PLAN's pins and Prerequisites were updated to match (gobble-cli `1a9ae0f`; go-shared ~~`313ca28`~~ [record pass 8: `313ca28` changed only go-shared's records, Amendment R; `scripts/check_claims.py` was added at `edded0b`, 2026-12-16, and its symbol mode at `8c381df`, 2026-12-19]; the acp-go-sdk2 rows now name 0064). Rows annotated below; ~~none re-decided~~ [record pass 8: see its note]; the PLAN's execution record carries the audit log.)*

*(2026-12-19, record pass 8, on the owner's rulings of 2026-12-19, quoted in "Record pass 8, 2026-12-19" under More Information: pass 7's facts corrected and its edits kept; R28 and R30 re-decided against 0089 as accepted, with 0089's RS3 handled in R28 and the PLAN's P2; R49 re-opened, the one choice 0089's text leaves; R31's exit figure and R29 annotated; R56's order amended, 0087 P2 after 0089 P5; the PLAN's P6 merged into P3; acp-go-sdk2 0064's rulings recorded where this record cites the export. 92 rows: 85 decided, 6 out of scope, ~~1 open (R49)~~ [Q26 ruled later in pass 8, "Both: abandoned and late reports (Recommended)": R49 decided; 86 decided, 6 out of scope, 0 open].)*

~~Associated PLAN: none yet. The owner asked for the MADR only; the PLAN is written after the owner rules the open cases below and
accepts this record.~~

*(2026-12-16, record pass 4: the owner ruled the cases; the PLAN is [0087-PLAN-identify-and-clean-up-stuck-and-orphaned-tool-runs-with-a-registry-and-supervisors.md](0087-PLAN-identify-and-clean-up-stuck-and-orphaned-tool-runs-with-a-registry-and-supervisors.md), `proposed`.)*

*(2026-12-10: drafted on the owner's rulings, quoted exactly. On 0076 Amendment 41's withdrawn cap: "Option 1, with enhancements. We
need to account for stuck or orphaned tool runs and ensure they are identified and cleaned up." On the research: "Give some research
into how other harnesses manage hung, stuck or orphaned tools run by minions. Process management is key here." On this record: "Draft
the report. Also analyze the best parts of each harness solution, and determine the best most idiomatic and robust, hardened, and
extensible solutions for this and draft the madr". On the split: "Split: minions in A41 (Recommended)": the minion lifecycle stays in
0076 Amendment 41, and every tool-process row, 0076's Q213 to Q218 and the rest of the review, moves here. Status `proposed`: the
chosen option is the recommendation, and twenty cases are open for the owner.)*

*(2026-12-10, record pass 2, after the missing-case review of pass 1, which found six blockers. What changed:*

* *The precedent is corrected. magic-cli-remote 0246 S30 rules Linux by `Pdeathsig`, Windows by its job and macOS by a watchdog per
  child: option B's shape, not C's (F10). Pass 1 cited it for C.*
* *What C adds over B is stated exactly (Q0), and its cost is measured, not deferred: a re-exec'd supervisor built from every package
  gobble links starts in 19 ms and holds 20 MiB resident (14 MiB proportional) on Linux (WSL2 Ubuntu 24.04 on the Windows laptop, a
  real Linux kernel), 44 ms and 23 MiB on macOS (More Information, "Probes"). (Record pass 3: resident and proportional sizes are not
  a per-tree cost; private memory replaces them, and Q0's list was not exact. See "Record pass 3".)*
* *The recommendation changes from C to B. The choice between them is the first open case, Q0, numbered so that pass 1's Q1 to Q20
  keep their numbers.*
* *Blocker 1: R16 rested on a false Go fact. `signal.Reset` keeps the runtime's handler, and a raised SIGQUIT, SIGABRT or SIGSEGV dumps
  a Go stack and exits 2. The exit status now travels on a report pipe (R57), and R16's test lists those signals.*
* *Blocker 2: the gobble-to-supervisor protocol is designed and decided (R57), and the supervisor's own streams are kept off the
  tool's.*
* *Blocker 3: gobble bounds its supervisor (R58).*
* *Blocker 4: the host binary's mode is an open case (Q21).*
* *Blocker 5: the precedent, as above.*
* *Blocker 6: no test is decided by a wall-clock deadline. Tests assert order and observed exits, timers run on a fake clock, and
  `go test`'s own timeout is the only bound (Confirmation).*
* *The review's missing cases: M1 decided (R57); M2 decided (R58); M3 open (Q21); M4 open (Q22); M5 decided (R61); M6 decided (R62);
  M7 decided for the case that needs it (R63); M8 folded into Q11; M9 decided (R64).*
* *Facts corrected: R39 on darwin (Go issue 13987); the pid-reuse windows of Q10, Q13 and Q14; Q4's liveness test, which a zombie
  leader defeats (R67); Q2's "overrides"; Q11 option 3, which R29 and R30 ruled out; R29's, R30's, R13's, R54's and R52's missing
  bound, carrier or test; the subreaper, now only under Q5 option 2; Q13's proven-gone against unprovable; R46's ordering; Q7 on
  Windows.*
* *Probes run and recorded: macOS returns no other process's environment, through `kern.procargs2` or `ps eww`, so no macOS token
  proof exists. `kern.proc.pgrp` lists a group on darwin. A NOTE_EXIT attach on a reaped pid returns `EV_ERROR` with `ESRCH`. On
  macOS a group holding only its zombie leader refuses a signal with `EPERM`. Closing a pipe's write end wakes a blocked write on
  Linux and macOS.*
* *Smaller issues applied: the supervisor's inherited descriptors are close-on-exec (R65); the kqueue ESRCH (R66); the supervisor is
  excluded from the escaper scan (Q5); `killall -9 gobble` is in the residue list (Q13, R61); Q9's hard link; the ledger's format and
  lazy directory (Q13, Q22); R28 cites 0076's R464; R16's test signals.*
* *Q12 option 1's wait covers R58's bound: `killGrace` plus `waitDelay`. R51, a count cap, is out of scope rather than decided. Every
  decided row now names a test and a plant; the as-built tests that decide by elapsed time are replaced in the rows and listed as a
  follow-up.*
* *68 rows: 36 decided, 6 out of scope, 26 open; 23 cases open, Q0 to Q22. Pass 1 had 56 rows: 28 decided, 5 out of scope, 23 open;
  20 cases open.)*

*(2026-12-10, record pass 3, after pass 2's delta confirmation, which found one blocker, Q0's costs and its "exactly", and a list of
smaller corrections. A third pass is a failure of the record; it was reported to the owner, who ruled: "Fix Q0, fold cases, then ask
(Recommended)". What changed:*

* *Private memory re-measured (Probes, "Private memory, record pass 3"): Linux `Private_Clean` plus `Private_Dirty` from
  `smaps_rollup`, macOS `phys_footprint` from `footprint <pid>`, for the minimal and the gobble-sized builds. The gobble-sized
  supervisor holds 8.3 MiB private on Linux (pass 2 counted 20 MiB resident, 14 MiB proportional) and 13 MiB on macOS (pass 2: 23 MiB
  resident). The Linux runs were on WSL2 Ubuntu 24.04, which `run-on-host --need linux` chose over the busy native host. Every cost
  that used resident or proportional size is corrected: the Decision Outcome, Q0, the Consequences, the pros and cons of A to D.*
* *Q0 rewritten: private memory; what C adds now lists the leader whose set-user-ID or file-capability exec clears `Pdeathsig` and
  B's parked OS thread per live Linux tree, and C's subreaper; A's cost corrected (a live macOS leader is proven at the next start,
  only a leaderless group is report-only) with what A removes, stated row by row. The recommendation, re-decided on the corrected
  numbers, stays B, with its basis in Q0.*
* *R32, R33 and R35 name the cleared leader and the parked thread; Q13's residue and proof name the cleared leader, proven by its
  start time.*
* *kqueue re-probed with a confirmed zombie (`ps` stat `Z`, `p_stat` 5): the attach returns `EV_ERROR` with `ESRCH`, five of five, as
  a reaped pid does. Pass 2's fact is withdrawn; R66 now reads `ESRCH` on an own, unreaped child as its exit, silently, and the end
  takes the path of any exit.*
* *Cases folded: Q16 is decided as R44 (the kernel drops `internal/filelock`'s lock at any death, and Q22's options 1 and 2 lock
  before renaming); Q17 and Q18 are merged into Q17, a ledger failure, whose three options each name the failure; Q18's preamble,
  when an entry is written, is decided as R46; Q5's option 2, the subreaper, is folded into Q0's option C (R63), and Q5's new option 2
  is a Linux token scan that reports and does not kill, so all three Q5 options work under B.*
* *Small fixes: the tool's argv, environment and working directory reach the supervisor as R57 now says; the supervisor closes its
  copies of the tool's streams once the tool starts (R65); R1's ledger clause is conditional on Q13; R61's `killall` claim rests on
  Q9 option 1's link being named `gobble`, which Q9 now says, with a `p_comm` test and plant; R69 added: the supervisor strips the
  dispatch sentinel, with its test and plant; R53's MCP timeout test has its own plant, PL53b; the "`apidiff` reports" claims are
  dropped (a no-op below v1.0.0, `Makefile:320-326`; latest tag `v0.12.0`); Q21 option 1 names its package, `tool/supervise`, beta;
  the WSL2 wording in the front matter and pass 2's note; Q13's format version means only "does not parse", never a migration.*
* *Consistency re-checked: the recommended options against each other and against every decided row, those changed here included.*
* *69 rows: 39 decided, 6 out of scope, 24 open; 21 cases open, Q0 to Q22 less Q16 and Q18. Not done: the README row's summary still
  quotes pass 2's resident figures, since this pass edits that row only if the title changes, and the title does not.)*

*(2026-12-16, record pass 4. A fourth pass of one record is a failure of the record; the coordinator reports it to the owner. It
writes in the owner's rulings of 2026-12-10 and 2026-12-16, quoted exactly, re-grounds the record at gobble-cli `3e16518`, settles
the cases the rulings open, does the research Q21's ruling asks for, and writes the PLAN, [0087-PLAN-identify-and-clean-up-stuck-and-orphaned-tool-runs-with-a-registry-and-supervisors.md](0087-PLAN-identify-and-clean-up-stuck-and-orphaned-tool-runs-with-a-registry-and-supervisors.md). What changed:*

* *The rulings, each a row before any prose relies on it:*

  | Case | Row | The owner's ruling, quoted | Date | Against the recommendation |
  | :--- | :--- | :--- | :--- | :--- |
  | Q0 | R68; R3, R13, R26, R32, R33, R35, R36, R39, R40, R61, R63 rewritten; R16, R57, R58, R65, R69 on Linux too | "C: supervisor everywhere" | 2026-12-10 | yes (B was recommended) |
  | Q1 | R2 | "Every session's (Recommended)" | 2026-12-10 | no |
  | Q2 | R5 | "Export from acp-go-sdk2 (Recommended)" | 2026-12-10 | the label carries "(Recommended)"; this record put option 1, the port, first (Q2) |
  | Q3 | R6 | "Setsid (Recommended)" | 2026-12-10 | no |
  | Q4 | R7 | "One ladder at every end (Recommended)" | 2026-12-10 | no |
  | Q5 | R8 | "Linux token scan, kill (Recommended)" | 2026-12-10 | no |
  | Q6 | R9 | "Bound every request (Recommended)" | 2026-12-10 | no |
  | Q7 | R11 | "Stop the server (Recommended)" | 2026-12-10 | no |
  | Q8 | R15 | "Bound each at source (Recommended)" | 2026-12-10 | no |
  | Q9 | R17 | "Pin own executable (Recommended)" | 2026-12-10 | no |
  | Q10 | R18 | "Prove, then ladder (Recommended)" | 2026-12-10 | no |
  | Q11 | R24 | "Hybrid: one table, injected (Recommended)", after the owner asked for option 1 set against option 3 | 2026-12-10 | none of the three written options; a new outcome |
  | Q12 | R31 | "Stop all and wait (Recommended)" | 2026-12-10 | no |
  | Q13 | R34, R42, R47, R50 | "Token ledger, prove, kill (Recommended)" | 2026-12-10 | no |
  | Q14 | R41 | "Per-member fallback (Recommended)" | 2026-12-10 | no |
  | Q15 | R43, R50 | "option 1, suppress warning lines to the session. log only." | 2026-12-10 | option 1, changed |
  | Q17 | R45 | "Warn and keep going (Recommended)" | 2026-12-10 | no |
  | Q19 | R48, R72 | "New /ps command" | 2026-12-10 | yes (option 1 was recommended) |
  | Q20 | R49 | "Also tell the model" | 2026-12-10 | yes (option 1 was recommended) |
  | Q21 | R59, R70, R71 | "option 1, optimized. find ways to align with our platform and sdk idioms and standards/best practices. find ways to improve resource efficiency and better harden the implementation. do extra research, i want this built right the first time, even if it involves changes to the sdk." | 2026-12-10 | option 1, with instructions |
  | Q21's sdk | R59, R75 | "acp-go-sdk2 (Recommended)" | 2026-12-16 | no |
  | Q22 | R60 | "gobble writes all (Recommended)" | 2026-12-10 | no |
  | R66 | R66 | "Exit, silently (Recommended)" | 2026-12-10 | no; R66's outcome was already so |
  | Timing | R56 | "Bounds now, rest later (Recommended)" | 2026-12-10 | no |
  | Placement | R56 | "Between P6b and P7 (Recommended)" | 2026-12-16 | no |

* *Q0 is C: the Decision Outcome, "The design", the Consequences, the pros and cons and the consistency check were written for B.
  Each keeps its pass-3 text under a dated note and gains a pass-4 text for C. The rows written for B keep their pass-3 text under
  "Superseded at record pass 4", at the end of this record.*
* *Missing cases the rulings open, from the coordinator's assessment of 2026-12-16, its M-a to M-i: M-a decided as R71 (unsupervised
  trees keep the fleet's Linux death signal); M-b decided in R8, by Q5's own text; M-c decided narrowly in R43, its wider half open
  as R73 (Q23); M-d decided in part as R72, the exit report open as R74 (Q24); M-e decided in R49, which names 0076-MADR R419; M-f
  answered by the owner on 2026-12-16, its scope open as R75 (Q25); M-g decided as R24; M-h noted on R51; M-i decided in R5.*
* *Q21's research, "Q21 research, record pass 4" (More Information), re-weighs C's cost and finds one pass-3 fact wrong: gobble's
  `cmd.Wait` already parks one OS thread per live direct child today on both Unix systems, so the "parked thread per tree" separates
  no option (Facts that did not hold). Its outcome is R70 (the supervisor's own cost), R71, and R75's three options.*
* *Re-grounded at `3e16518`: P6b (`fbf1679`) moved `Agent.Close`, `endTurns` and `claimTurn`, and changed what they do (F3, F8,
  R29, R30); the toolchain is go1.27.5, and every standard-library file this record cites is byte-identical to go1.27.4's except
  `internal/poll/fd_windows.go`, which differs outside the lines cited; go-selfupdate-lib is `v1.26.4`, whose
  `selfupdate/replace_unix.go:56` is still `root.Rename`; the latest tag is `v0.13.0`.*
* *75 rows: 66 decided, 6 out of scope, 3 open; 3 cases open, Q23 to Q25, all new. Pass 3 had 69 rows: 39 decided, 6 out of scope, 24
  open; 21 cases open. The status stays `proposed`: three rows are open, and acceptance is the owner's after a missing-case review.)*

*(2026-12-16, record pass 5. A fifth pass of one record is a failure of the record; the coordinator reports it to the owner, and
this pass is the last before acceptance. It closes the missing-case review of record pass 4, its three blockers, its missing cases
and its minors, and writes in the owner's rulings of 2026-12-16, round 2, quoted exactly. What changed:*

* *The rulings, each a row before any prose relies on it:*

  | Case | Row | The owner's ruling, quoted | Date | Against the recommendation |
  | :--- | :--- | :--- | :--- | :--- |
  | Q23 | R73 | "Log only; /ps shows state (Recommended)" | 2026-12-16 | no |
  | Q24 | R74 | "Keep it, log only (Recommended)" | 2026-12-16 | no |
  | Q25, re-confirming Q2 | R75, R76; R5 stands | "Tree start, ladder, supervisor (Recommended)"; the question stated that the 2026-12-10 Q2 prompt had marked the export "(Recommended)" where this record recommended the port of about 80 lines, and offered "No export: port ~80 lines"; the owner kept the export | 2026-12-16 | no |
  | M5 | R84 | "Report it, reap off the call (Recommended)" | 2026-12-16 | no |
  | M1 | R80 | "Check dev+inode, read build id (Recommended)" | 2026-12-16 | no |
  | R70, R71, R8 | R70, R77, R78, R79; R71; R8 | "Narrow R70, keep R71, fix R8 (Recommended)" | 2026-12-16 | no |
  | Q7, P0 pass 1's deviation (the Windows stop order) | R11 | "Unix order on Windows too" | 2026-12-16 | yes (the recommended option was "Amend R11, withdraw PL11b", which kept job-first) |

* *Blockers. B1: P1's R41 named a line whose destination, R73, was open, and the PLAN said P0 and P1 needed no open row. R73 is
  decided, the log only; its carrier, the run's scope handle, exists from P2, so P1's ladder returns what it could not do as a value its
  caller's test reads, and the line is written from P2 (R73). B2: Q25 option 1 moved P1's ladder into acp-go-sdk2 with no row, and no
  way for a plant to reach code in another module. R76 decides the move: plants follow the code they change, so a plant of the moved
  code moves to acp-go-sdk2's record with a test there that catches it, and gobble keeps and plants its own code's; no `replace` and no
  `go.work`. B3: R52 and R62 were still written for B; both are rewritten for C.*
* *Missing cases, each a decided row: M1 as R80 (ruled), M2 as R81, M3 as R82, M4 as R83 (Q14's ruling on Linux), M5 as R84 (ruled),
  M6 as R85, M7 as R86 (amending R46), M8 as R87, M9 as R88 (within Q12's ruling), M10 as R89, M11 as R90; the review's migration row
  is R76. R70's cuts are R77 to R79.*
* *Rewritten, with pass 4's text under "Superseded at record pass 5": R8, R52, R54, R62, R64, R70, R71, and the open rows R73 to R75.
  Annotated in place, each dated: R1, R2, R17, R27, R31, R41, R44, R46, R51, R55, R56, R57, R59, R60, R63, R66, R67, R72; the start-up
  scan's heading, the PLAN pointers, the 0002-PLAN note, the docs bullet, Q2, Q5's and Q23 to Q25's notes, and the pass-4 consistency
  check.*
* *The shared bounds. `killGrace` and `waitDelay` are unexported in `tool/builtin/shell.go` (`:27`, `:30`), while R9, R11, R31, R64 and
  R88 use them from `tool/builtin`, `mcpclient`, `internal/cli` and `internal/procreg`. From P1 they live in `internal/proctree` as
  `KillGrace` and `WaitDelay`, with the same values; `tool/builtin` and `mcpclient` already import it (`tool/builtin/shell.go:16`,
  `mcpclient/proc.go:13`). They stay there after R76's move, as the graces gobble passes to the export (R54). These two names, and
  R73's `Scope.Log`, are the exported names pass 5 adds.*
* *(2026-12-16, P1 pass 1's stop, the owner's ruling quoted exactly with its label: **"Name exports, add conn.go (Recommended)"**.
  The option's text: "A dated MADR note names those `internal/proctree` identifiers (existing `Prepare`, `Attach`, `Terminate`,
  `Kill`, `Release` unchanged), and a PLAN deviation adds `mcpclient/conn.go` (~5 lines keeping the transport) to P1's files. Then
  P1 pass 2 builds as planned.") P1 pass 1 stopped because `tool/builtin` and `mcpclient` call P1's ladder, clock and hook across a
  package boundary, which needs exported names this record did not have (the PLAN's execution record, "2. P1, pass 1"). From P1,
  `internal/proctree` exports, besides `KillGrace` and `WaitDelay` above and the unchanged `Prepare`, `Tree`, `Attach`,
  `(*Tree).Terminate`, `(*Tree).Kill` and `(*Tree).Release`, exactly these identifiers, with the members of their types named here:
  `Watch(cmd *exec.Cmd) (*Tree, error)` (the ruling's `Watch(cmd)`: the tree of a started command, whose leader's exit is watched
  without reaping and whose reap is `cmd.Wait` after the ladder); `(*Tree).Exit() <-chan struct{}` (closed when the leader has
  exited, before it is reaped); `(*Tree).End(grace time.Duration) Report` (the ladder at every end, then the reap; on Windows the job
  terminated, then the wait), which replaces `(*Tree).Exited`; the type `Report`, the value R73 names, with its fields `Err` (the
  leader's wait error), `Unsignalled` (R41's and R83's members of another user), `ListErr` (R82's failed listing) and `Survivors`
  (R84's processes that did not exit after SIGKILL), and its method `String` (the text a caller gives for it); the test seams
  `Clock` (an interface whose one method is `NewTimer`), `Timer` (an interface with `C` and `Stop`), `NewTimer` (a timer on the
  clock set), `SetClock`, `Event` (one step the ladder took, with its fields `Op`, `Pid` and `Sig`) and `SetHook`, test seams of the
  kind `fsx.SetWalkCeiling` already is; and the fake clock, `FakeClock`, with its methods `NewTimer`, `Advance` and `WaitTimers`.
  No other identifier is exported; a name not on this list is a stop under the PLAN's Stops. The PLAN's deviation entry of the same
  date adds `mcpclient/conn.go` to P1's Files.)*
* *The hand-off to 0076. R15's test and PL15 observe `agent`'s loop, each call's `ToolEnd` after its `Run` (`agent/agent.go:1262`),
  which 0076 P7 rewrites into batches in `runTools` (`:1153`). 0076 P7 must keep R15's test green and PL15 caught; 0076's writer adds
  R15 to P7's guard list ([0076-PLAN](0076-PLAN-minion-sub-agents-on-any-model-over-in-process-acp.md), P7, "Tests, reconciled with
  what is built"). This record does not edit 0076.
* *(Record pass 7, 2026-12-18.) The hand-off's carrier moved: 0076 was superseded by 0089 on 2026-12-17. 0089-PLAN's P6 states it — "0087's `TestEveryKindReturnsAfterCancel_0087` (its R15) stays green and its PL15 caught, since this phase rewrites the loop it observes" — so the guard obligation now sits with 0089's writer, not 0076's. This record does not edit 0089 either.*
* *"Never WSL" gets a mechanism: every Linux run is `run-on-host --need linux --no-wsl`, or carries `--race`, which keeps a run out of
  WSL distros; `--need linux` with neither may choose a WSL distro (the fleet's available-dev-hosts skill; `run-on-host --help`).*
* *Minors: R66 quotes its ruling; R54 is in P1 and P3 in both records; R27's plant is P1's PL26b; R64's supervisor term applies only
  where a supervisor runs; R2's depth-2 case; the concurrency under 0076's pools, beside R51; the interim from P1 to P3, in R56; Q25
  option 1's "S30 can take it", corrected against F10; P0 probes the group listing's cost per command end; the PLAN numbers each pass
  of a phase; the stale conditionals struck.*
* *90 rows: 84 decided, 6 out of scope, 0 open; no case is open. Pass 4 had 75 rows: 66 decided, 6 out of scope, 3 open. The status
  stays `proposed`: the owner accepts after a delta check.)*

*(Record pass 9, 2026-12-22: the thread-aware liveness rule. CI run 51222947904 failed `TestMCPStopEndsTree_0087` on Linux; the cause is R67's reading of a Linux `Z` as a process that has exited. The owner ruled **"Thread-aware rule, SDK + gobble (Recommended)"**. Rows R93 to R97 are added; R4, R7, R13, R41, R67, R75, R83, R84 and R85 carry dated notes in place. The record is `proposed` until the owner accepts this pass. The entry is under "Amendment, 2026-12-22 (thread-aware liveness, record pass 9)".)*

*(Record pass 10, 2026-12-22: the missing-case review of pass 9 found six gaps (M1 to M6), which the owner ruled in one prompt. Rows R98 (an unreadable member), R99 (the Windows enumeration's failures) and R100 (Windows `Attach` and `Release`) are added; R13, R85, R92, R93 and R97 carry dated notes. The record stays `proposed` until the owner accepts it. The entry is under "Amendment, 2026-12-22 (the thread-aware rule's missing cases, record pass 10)".)*

*(2026-12-22, the owner accepted record passes 9 and 10: "Accept both, build P1b then SDK P5 (Recommended)". The record is `accepted`.)*

*(2026-12-25, record pass 11, records only, on the owner's ruling **"Records now, build after P5d (Recommended)"**: P2 to P7 re-grounded at `1331f71` and against 0089 P5c's uncommitted tree, and P2's rows reviewed for the cases 0089 P5a to P5c open. Eight draft rows, R101 to R108 (cases Q27 to Q34), are `open`, so the record is `proposed` until the owner rules them. The entry is under "Re-ground and review (2026-12-25)".)*

*(2026-12-25, record pass 12, records only: the owner ruled R101 to R108 (Q27 to Q34), every one the recommended option under its own label, R103 as "Lock in proctree now (Recommended)" after a pros-and-cons comparison. 108 rows: 102 decided, 6 out of scope, 0 open; the record is `accepted`. The PLAN places each row's work in P2 or P5.)*

## Context and Problem Statement

A tool call can start processes: a local shell command and the tree it starts, a stdio MCP server and its children. A client terminal
runs a command in the ACP client's own process. Any tool call can also block inside its own `Run`. The owner's ruling asks that a tool
run that is stuck, or a process that is orphaned, be identified and cleaned up, for every session gobble runs, minions included.

Terms, as 0076 Amendment 41 defines them
([0076-MADR](0076-MADR-minion-sub-agents-on-any-model-over-in-process-acp.md), Amendment 41, its opening paragraphs), refined here
where marked:

* A **tool run** is one execution a tool call starts: a local shell command and its process tree, a stdio MCP server, a client
  terminal, or later a background job.
* A **stuck tool run** is a tool call whose `Run` has not returned after its turn was cancelled *and its kind's own stop bound has
  passed* (refined by R64: a call still inside its own bound is stopping, not stuck).
* An **orphan** is a process a tool started that outlives the call that started it, or the gobble process.
* A **ladder** is SIGTERM, a grace, then SIGKILL. A **group sweep** is a signal to a whole process group after its leader has exited.
* The **ladder runner** of a Unix tree is the process that is the tool leader's parent and runs its ladder: gobble itself where no
  supervisor runs, the supervisor where one does (Q0 rules where). *(Record pass 4: Q0 ruled C, so the ladder runner is the supervisor on both Unix systems; gobble is it for an unsupervised tree, R71, and for every Unix tree until the supervisor phase is built, R56.)*

Code is cited at `cb50112`. Upstream harness code is cited `path:line@commit`, at the commits in the front matter, as the coordinator's
report verified them; the Go standard library at go1.27.4's `src/`; `x/sys` at `v0.49.0`; other modules at their `go.mod` versions.

*(2026-12-16, record pass 4: re-grounded at gobble-cli `3e16518`, `main`, which holds 0076 P6b (`fbf1679`), the go1.27.5 move
(`b39cbc9`, `go.mod:3`) and the `v0.13.0` release. Each moved line is cited at `3e16518` from here on, with its `cb50112` number
beside it; a line not so marked holds at both. The standard library is go1.27.5's `src/`: every file cited is byte-identical to
go1.27.4's but `internal/poll/fd_windows.go`, whose change is at `:1481-1533`, outside the lines cited. go-selfupdate-lib is
`v1.26.4`.)*

### The failure modes, with their evidence

* **F1. Members outlive their leader.** A local command runs in its own process group: `Setpgid` only
  (`internal/proctree/tree_unix.go:14-16`). At a cancel or a timeout, `stop` sends SIGTERM to the group and returns as soon as the
  leader exits, with no SIGKILL to the group then (`tool/builtin/shell.go:137-148`, the early return at `:141-143`). After every end,
  `Exited` sends SIGTERM to the group, once (`tool/builtin/shell.go:116`; `internal/proctree/tree_unix.go:32-34`). A member that
  ignores SIGTERM runs on. 0037-MADR noted this and did not take it: "`proctree`'s `Exited` sends only SIGTERM to an orphan"
  ([0037-MADR](0037-MADR-hardening-integrity-and-performance.md):390). The code's own comment states the intent the behaviour misses:
  "What the command left running ends with it: background commands are 0005-PLAN X2's" (`tool/builtin/shell.go:114-115`).
* **F2. The stop's only escalation is the leader's.** `stop` sends SIGKILL only while the leader is alive (`:144-146`). A stdio MCP
  server's stop is the same shape: stdin closed, `stdinGrace` (500 ms), SIGTERM, `closeTimeout` (2 s), SIGKILL, then `Exited`, SIGTERM
  only (`mcpclient/proc.go:19-22`, `:84-98`, `:94`). The two timings are the defaults of `Options.StopGrace` and `Options.StopTimeout`
  (`mcpclient/conn.go:52-57`, `:202`).
* **F3. A `Run` that never returns holds its turn.** The loop runs a turn's calls one after another and waits for each
  (`agent/agent.go:1150-1153`, `:1262`). A root's held turn refuses its next prompt, "a prompt is already running"
  (`acpserver/agent.go:1257-1263`; 1238-1244 at `cb50112`), and its close leaves the tool running after `closeWait`, 5 s
  (`acpserver/agent.go:45-47`, `:1974-1983`; 1954-1963 at `cb50112`; since 0076 P6b that wait shares one deadline with the link's
  minion waits, R421). The kinds that can block: a SIGKILLed leader not yet reaped (`tool/builtin/shell.go:145-146`); a client terminal
  request (F4); an MCP call blocked on a write (F5); a file tool in one system call on a hung mount. A FIFO does not block a read: the
  open does not wait for a writer on Unix and the file is refused as not regular (`internal/fsx/workspace.go:47-50`;
  `internal/fsx/regular.go:80`, `:91-101`; `internal/fsx/nonblock_unix.go:10`).
* **F4. The client terminal is unbounded.** `runTerminal` makes every request after the create on `context.WithoutCancel`
  (`tool/builtin/shell.go:212`): `WaitForExit` (`:223-226`), `terminal/kill` (`:239`), the output read (`:254`) and the deferred
  `terminal/release` (`:217`). A client that never answers holds the call until the connection ends. A cancel that arrives while the
  output read of a normal exit waits is not seen at all.
* **F5. An MCP call can block writing to a server that stopped reading.** The go-sdk writes the request before it awaits the answer
  (`internal/jsonrpc2/conn.go:341@v1.8.0`). `ioConn.Write` checks the context once, takes `writeMu`, and blocks in `rwc.Write`
  (`mcp/transport.go:760-799@v1.8.0`); gobble's writer is the server's stdin, an `exec.Cmd.StdinPipe` (`mcpclient/proc.go:42`, `:64`,
  `:80`). Once the pipe is full, `CallTool` (`mcpclient/tool.go:124`) does not return at its cancel or its timeout (`:121-123`), and
  every other write on that connection waits behind it. 0076's R455, "An MCP call is never a stuck tool run", does not hold. The MCP
  resource tools make the same requests (`mcpclient/resources.go:45`, `:86`).
* **F6. No tool pid is recorded.** The only pid gobble writes is a lock holder's (`internal/filelock/lock.go:21-42`, `:104-110`).
  Nothing can find a tool's processes after gobble has gone.
* **F7. Groups survive a crash on Unix.** No parent-death signal is set (`internal/proctree/tree_unix.go:14-16`); a SIGKILLed or
  crashed gobble leaves every live group running. On Windows the kill-on-close job dies with gobble's handle
  (`internal/proctree/tree_windows.go:20-21`, `:39`), except for a grandchild started before the job was joined: the job is assigned
  after `Start`, through a process opened by pid (`:27-29`, `:48-57`), the race acp-go-sdk2 recorded as a leak "in 20 of 20 of its
  trials" before it fixed it ([0031-MADR](0031-MADR-sdk-current-releases-and-adoption.md):557-560).
* **F8. An exit inside a grace leaves trees.** A shutdown signal cancels the run's context (`internal/cli/signal.go:75-107`); every
  running command starts its own ladder. `Agent.Close` runs when `Serve` returns (`acpserver/serve.go:48`) and waits only for minion
  turns, up to `closeWait` (`acpserver/agent.go:553-585`; `acpserver/minion.go:216-245`, `s.minion != nil` at `:220`; 542-566,
  197-228 and 201 at `cb50112`). *(Record pass 4: since 0076 P6b, `Agent.Close` ends each link's runs, `endRuns`, before the minion
  turns, `endTurns(sessions, dl)`, all within one `closeWait` deadline, `acpserver/agent.go:572-577`; it still waits for no tool
  run.)* Then `Main`
  returns and the process exits (`internal/cli/main.go:55-61`; `cmd/gobble/main.go:13-21`). A ladder still inside its 3 s grace dies
  with gobble's goroutines, and on Unix its group survives. No process-wide set of live trees exists.
* **F9. A second signal ends gobble at once.** After the first shutdown signal the channel is released, so a second gets the default
  action (`internal/cli/signal.go:70-71`, `:91`). Every tree still alive survives it on Unix.
* **F10. macOS has no parent-death signal, and the fleet's precedent is B's shape.** darwin's `SysProcAttr` has no `Pdeathsig`
  (`syscall/exec_libc2.go:15-37`). On Linux, `Pdeathsig` fires when the creating thread ends, not the process
  (`syscall/exec_linux.go:92-96`), and reaches the leader only, not the rest of its group (the report, "Exit and crash cleanup"). No
  harness of the seven solves a macOS crash live (the report, the same section). The fleet's decided answer for its own Go is
  magic-cli-remote's row S30, which rules every child of a sign-in to die with the daemon "Linux by `Pdeathsig` …, Windows by its
  kill-on-close job object …, and macOS, where `SetDeathSignal` is a no-op …, by a watchdog per child": a re-exec of the `mcremote`
  binary in a hidden helper mode, ruled by the owner against the recommended option (magic-cli-remote
  `docs/decisions/0246-MADR-take-provider-auth-types-from-the-sdk-auth-contract-in-one-cut-over.md`, row S30 and its record pass 3, B1,
  "Watchdog per child", at `19b91e6f`). That is option B's shape. The watchdog per child is macOS-only there, it is decided and not
  built, and its pass 4 keeps the child inside the watchdog's group, where this record gives the tool a group of its own (R57 says
  why). The coordinator's report recommends B on the same reading (`0004-REPORT-…`, "Alternative shapes").
* **F11. A group signal by number after the leader is reaped.** `cmd.Wait` reaps the leader (`tool/builtin/shell.go:101`), then
  `Exited` signals `-pid` (`:116`; `internal/proctree/tree_unix.go:42`). If the group emptied in between, the number may name another
  group. POSIX does not reuse a process group id while the group has members; the exposure is an emptied group.
* **F12. Nothing is visible.** The user sees tool start, run and end events (`agent/agent.go:1235-1272`) and "[stopped after N s …]"
  (`tool/builtin/shell.go:188-192`). No list of live runs, no stuck warning, no exit report and no start-up line exist.

### What exists and holds

* Each command and each stdio MCP server is its own tree: a process group on Unix, a kill-on-close job with no breakaway on Windows
  (`internal/proctree/tree_unix.go:14-16`; `internal/proctree/tree_windows.go:38-40`). 0037-MADR found both sound (its line 346).
* The ladder's grace is ruled: `killGrace`, 3 s, the owner's decision 3 of 0005-PLAN F1b (`tool/builtin/shell.go:25-27`); `waitDelay`,
  2 s, bounds a stopped command's pipes (`:28-30`); the MCP stop's timings are 0018-MADR D17's (`mcpclient/proc.go:16-22`).
* A command's status is what `shellResult` reads from `*exec.ExitError`: `ExitCode()`, so an exit code, or -1 when a signal ended the
  command (`tool/builtin/shell.go:152-160`, `:154-155`; `:194-199`).
* The go-sdk sends `notifications/cancelled` when a call's context ends, off the caller's path, bounded at 5 s
  (`mcp/transport.go:25-30@v1.8.0`), and gobble's MCP timeout is a context deadline (`mcpclient/tool.go:121-123`).
* `internal/filelock` holds an exclusive lock the kernel drops at any death of its holder: `flock` on Unix, `LockFileEx` on Windows
  (`internal/filelock/lock_unix.go:14-20`; `internal/filelock/lock_windows.go`). `TryLock` never waits: a lock another process holds
  is a `*HeldError` (`internal/filelock/lock.go:15-19`, `:25-37`). It truncates its file and writes the holder's pid into it
  (`internal/filelock/lock.go:38`, `:104-110`), so a ledger cannot be the lock file itself. Its descriptor is close-on-exec, as every
  `os.OpenFile` is (`os/file_unix.go:261`), so no tool or supervisor inherits the lock and keeps it past its holder's death.
* The state directory holds `output/`, `history`, `logs/` and the client logins (`internal/cli/agent.go:448`;
  `internal/cli/line.go:322`; `internal/cli/main.go:516`; `internal/cli/login.go:38`), made owner-only by `appdirs.EnsurePrivateDir`
  (`internal/appdirs/ensure_unix.go:24`).
* The repository already re-executes a binary in a helper mode chosen by an environment variable: a test package's `TestMain` calls
  `mcptest.ServeStdioIfAsked`, which serves and exits when `EnvServe` is set and otherwise returns at once
  (`mcpclient/mcptest/mcptest.go:267-281`; `acpserver/testmain_test.go:22`; `internal/cli/testmain_test.go:146`;
  `mcpclient/manager_test.go:23`).
* `gobble update` replaces the binary by rename (go-selfupdate-lib `selfupdate/replace_unix.go:56@v1.26.3`), so a running gobble's
  inode, and any hard link to it, survives an update. *(Record pass 4: the same line at `v1.26.4`, which `go.mod` now requires.)*

### The tools Go and `x/sys` give, and what they do not

* Waiting without reaping: on Linux `unix.Waitid` (`x/sys/unix/zsyscall_linux.go:248`) with `WNOWAIT` (`zerrors_linux.go:4138`); on
  darwin `kqueue` with `EVFILT_PROC` and `NOTE_EXIT` (`x/sys/unix/syscall_bsd.go:389`; `zerrors_darwin_arm64.go:448`, `:1069`). A
  process waited for this way is still a zombie, so neither its pid nor the group id equal to it can be reused until it is reaped. On
  darwin an attach to a live child fires at its exit (flags `0x8031`); an attach to a child that has already exited, whether a
  zombie not yet reaped (confirmed by `ps -o stat=` showing `Z` and `p_stat` 5 before the attach) or a reaped pid, comes back at once
  as an `EV_ERROR` event whose data is `ESRCH` (flags `0x4011`) (probe, record pass 3). An attacher that has not reaped its own child
  therefore reads `ESRCH` as "already exited".
* Signals by handle: on Linux `os.Process` signals through a pidfd where the kernel has one (`os/pidfd_linux.go:5-10`, `:126-137`), so
  it cannot reach a reused pid; `unix.PidfdOpen` and `unix.PidfdSendSignal` (`x/sys/unix/zsyscall_linux.go:2123`, `:2145`) give the
  same for a process gobble did not start. On darwin `os.Process.Signal` races `Wait`: "Note that this is racy: a call to
  Process.Signal can in an extremely unlikely case send a signal to the wrong process, see issue #13987" (`os/wait_unimp.go:5-20`);
  the guard at `os/exec_unix.go:45-57` works only where `blockUntilWaitable` is implemented, which darwin's is not.
* A dead group: on Linux `kill(-pgid, 0)` succeeds while the group's only process is its unreaped zombie leader; on macOS the same
  call fails with `EPERM`; a group with a zombie leader and a live member is signalled on both, and the member gets the signal
  (probes). So "a live member remains" is read by listing the group and dropping zombies, never by `kill(-pgid, 0)`. *(2026-12-22, record pass 9, R93: a zombie here is a process whose threads have all exited; a Linux `Z` alone is the main thread's state.)*
* Listing a group: `/proc` on Linux; on darwin `unix.SysctlKinfoProcSlice("kern.proc.pgrp", pgid)` (`x/sys/unix/syscall_darwin.go:520`)
  lists the members (probe), and `unix.SysctlKinfoProc` gives each one's start time and state (`:503`).
* Another process's environment: on Linux `/proc/<pid>/environ`. On macOS none: `x/sys` has no `KERN_PROCARGS2` constant;
  `unix.SysctlRaw("kern.procargs2", pid)` (`x/sys/unix/syscall_bsd.go:471`) resolves the name but returns the arguments without the
  environment, as does a direct `sysctl` with a 1 MiB buffer, and `ps eww` prints no environment either, for a child of the same user
  on Darwin 27.2 (probes). A macOS proof by token is therefore not available.
* A subreaper on Linux: `PR_SET_CHILD_SUBREAPER` (`x/sys/unix/zerrors_linux.go:2963`) through `unix.Prctl`.
* Where `Pdeathsig` does not hold on Linux: the kernel clears the parent-death signal when the process executes a set-user-ID or
  set-group-ID binary, or one with file capabilities (prctl(2), `PR_SET_PDEATHSIG`). `bash -c 'cmd'` execs its last simple command
  as the leader itself, so a leader such as `sudo` or a `ping` carrying `cap_net_raw` has no parent-death signal. Such a process is
  also not dumpable, so its `/proc/<pid>/environ` cannot be read by the user (proc(5)); its `/proc/<pid>/stat`, and so its start
  time, can. Neither is probed here.
* Signals in a Go program: the runtime catches SIGQUIT, SIGABRT, SIGILL, SIGTRAP, SIGSYS and a user-sent SIGSEGV, SIGBUS or SIGFPE
  and, unless `signal.Notify` takes them, prints a goroutine dump and exits 2; it catches and ignores SIGUSR1, SIGUSR2, SIGPIPE (one not
  raised by a write to fd 1 or 2), SIGALRM and the rest marked `_SigNotify` alone (`runtime/sigtab_linux_generic.go:11-41`;
  `runtime/signal_darwin.go:9-38`; `runtime/signal_unix.go:735-768`). `signal.Reset` "undoes the effect of any prior calls to
  [Notify]" (`os/signal/signal.go:183-188`): it restores the runtime's handler, not the default action. A Go supervisor cannot die "by
  the tool's signal" by resetting and raising it.
* Descriptors: `os.Pipe` is close-on-exec on both Unix targets (`os/pipe2_unix.go:13-16`; `os/pipe_unix.go:13-25`). `ExtraFiles` entry
  i becomes descriptor 3+i in the child (`os/exec/exec.go:238-243`), and the child's copy is *not* close-on-exec: the fork clears the
  flag when it moves a descriptor into place (`syscall/exec_linux.go:604-614`; `syscall/exec_libc2.go:238-248`). A re-exec'd helper
  that starts a child therefore passes descriptors 3 and up to it unless it marks them first.
* Bounds in `os/exec`: `WaitDelay` starts only when the context is done or the process has exited (`os/exec/exec.go:289-314`), so
  `cmd.Wait` on a child that never exits, without a context, has no bound.
* Windows pipes: `poll.FD.Close` calls `CancelIoEx` on a pipe, then waits on `csema` until the descriptor is released
  (`internal/poll/fd_windows.go:565-579`); whether that ends a blocked synchronous write is not probed here. *(2026-12-16: P0 pass 1
  probed it on the Windows laptop: it does, the write returns at once, 3 of 3; R11.)*

## Decision Drivers

* **The owner's ruling**: stuck or orphaned tool runs are identified and cleaned up, every kind, by every stop.
* **Robustness and hardening**: every stop ends in a group SIGKILL; every wait after a cancel has a bound; no signal is sent by a bare
  number outside a live handle, an unreaped child, or a target whose proof is re-checked at once before the signal.
* **Idiomatic Go**: the standard library and `x/sys` only; one small interface per concern; context-driven cancellation; the
  repository's own re-exec idiom (`mcptest.ServeStdioIfAsked`).
* **Extensibility**: one registry for every kind of tool run, with a kind and a lifetime, so 0005-MADR X2's background jobs plug in
  later with no change to the ledger, the sweep or the views.
* **Cross-platform behaviour**: Linux, macOS and Windows each reach the same guarantee by their own mechanism, and the record says
  where one cannot.
* **Resource cost, measured**: each added process is priced in milliseconds and mebibytes from the probes, per live tool process.
* **No new dependency**: everything named is in the standard library or `golang.org/x/sys`, already required.
* **No model-token cost**: identification and cleanup cost no model call and no token by default; any option that tells the model says
  what it costs (the owner's standing ruling: token and request cost are a decision driver).
* **Safety against a reused pid**, at every signal, live and at the next start.
* **Testability with plants, and no wall-clock deadline**: each decided row has a test that a deliberate break turns red, on the OS it
  is about; no fixed wall-clock deadline decides a test (the fleet's ruling, "New concurrent tests repeat under race before commit").
* **No backward-compatibility engineering** (the owner's standing ruling).

## Considered Options

* **A. Registry, ladder and sweep, with Linux `Pdeathsig`; no supervisor.**
* **B. A, plus a supervisor per tool process on macOS only.**
* **C. A supervisor per tool process on every Unix, with the registry and the ladder; Windows keeps its job; the next-start sweep as a
  backstop.**
* **D. One watchdog process per gobble process, with the registry and the ladder; the sweep as a backstop.**

## Decision Outcome

*(2026-12-16, record pass 4: the owner ruled Q0 on 2026-12-10, "C: supervisor everywhere", against the recommended B. The
outcome below is C's; pass 3's paragraph for B follows it, kept as written.)*

Chosen option: "C. A supervisor per tool process on every Unix, with the registry and the ladder; Windows keeps its job; the
next-start sweep as a backstop", the owner's ruling, because it gives Linux what B gave only macOS: at an abnormal death of gobble (a
crash, a SIGKILL, a second shutdown signal) each tree's supervisor ends the whole group live, a leader whose set-user-ID or
file-capability exec cleared what `Pdeathsig` would have been included, where the user may signal it, and on Linux, as a subreaper,
the escapers it adopted (R63); and one Unix ladder runner, the supervisor, serves every supervised tree. The cost is a process per
live tree: as measured at record pass 3, 8.3 MiB private and about 21 ms more per start on Linux, 13 MiB `phys_footprint` and about
43 ms on macOS (Probes), which R70 sets out to reduce and re-measure, and the surface of Q9, Q10 and Q21 on both systems. A tree with
no supervisor, because the host did not opt in or the supervisor could not start, is gobble's to ladder, and keeps the fleet's Linux
death signal (R71). Until the supervisor phase is built, gobble is the ladder runner of every Unix tree (R56); the bounds come first.
~~Three rows are open (R73 to R75).~~ *(Record pass 5: none is open; R73 to R75 are decided on the owner's rulings of 2026-12-16, and R76 to R90 are added.)* The status is `proposed`.

*(Pass 3's outcome, for B:)*

Chosen option: "B. A, plus a supervisor per tool process on macOS only", recommended, because it puts the one live mechanism the
kernel lacks where it is lacking and nowhere else. Linux ends a crashed gobble's tool leaders by `Pdeathsig`, which costs no process,
macOS ends whole trees by a supervisor, and Windows by its job. This is the shape the owner already ruled for the fleet's own Go
(magic-cli-remote 0246 S30, F10). The costs are private memory per live tree, measured at record pass 3: 13 MiB `phys_footprint` and
about 43 ms more per start on macOS under B; under C, 8.3 MiB private and about 21 ms more per start on Linux too (Probes). What C buys
on Linux comes only when gobble dies abnormally (a crash, a SIGKILL, a second shutdown signal): the group's members beyond the leader,
a leader whose set-user-ID or file-capability exec cleared its `Pdeathsig`, and, through C's subreaper, escapers, ended live rather
than at the next start; and no OS thread parked per live tree in gobble. Under B the next start proves and ends that residue on Linux,
by token or by the leader's start time, except what C cannot reach either (another user's process) and escapers that cleared their
environment. Reuse-safe signals do not separate B and C: under B gobble is the Linux leader's parent and waits without reaping, as a
supervisor would (R40). A is put third: it saves macOS its 13 MiB and 43 ms per tree and the supervisor's surface, but leaves every
macOS tree running after a crash until a next start that may never come, where a live leader is proven by its start time and only a
group whose leader has gone is report-only. D is not put: it signals by number after gobble's death and is no process's parent, so it
can neither hold a group id nor adopt an escaper. The status is `proposed`: Q0 puts B, C and A to the owner, and the rows marked
"decided with Q0" stand with Q0's ruling.

### The design (under Q0 option 1, B)

*(Record pass 4: written for B; under C, read it with "The design under C", below the sketch.)*

1. **The tree's start** (`internal/proctree`). Every tool tree, a local command or a stdio MCP server, is started through one call.
   On Linux, gobble starts the tool itself from one goroutine locked to its OS thread for the process's life, with
   `Pdeathsig: SIGKILL`, so the creating thread never ends before gobble (`syscall/exec_linux.go:92-96`); the tool leads its own group
   (its session by Q3). On macOS, gobble starts a supervisor (item 2) in place of the tool. On Windows, the job (R4, Q2).
2. **The supervisor** (macOS; every Unix under C). The gobble binary re-executed in a hidden mode, dispatched before `cli.Main` (Q21).
   It leads a group of its own, never gobble's (a session of its own by Q3). It receives two protocol pipes and the tool's three
   streams as descriptors, marks every inherited descriptor close-on-exec (R65), installs its signal handlers (R61), and starts the
   tool as its child, leading a group of its own, with the three streams as the tool's 0, 1 and 2 unchanged (R52). The tool's argv
   follows a `--` after the supervisor's own arguments, its environment is the supervisor's own less the dispatch sentinel (R69), and
   its working directory is the supervisor's own, which gobble sets (R57). Once the tool has started, the supervisor closes its copies
   of the tool's three streams (R65). Its own standard streams are never the tool's (R57). It waits for the tool without reaping it (`kqueue` `NOTE_EXIT` on darwin, `waitid` `WNOWAIT` on
   Linux), so the tool's group id stays reserved while it signals the group (R40). It runs the ladder when gobble asks (a SIGTERM
   from gobble, R39), when its pipe from gobble reads end of file (gobble has gone, however), and at the tool's end as Q4 rules. It
   reports the tool's raw wait status on its report pipe and exits 0 (R57).
3. **The ladder**, one implementation in `internal/proctree`, run by the ladder runner: SIGTERM then SIGCONT to the group (R62); up to
   the grace while live, non-zombie members remain (R67); *(2026-12-22, R93: live until every thread has exited.)* SIGKILL to the group; then the leader is reaped. Windows terminates the job.
4. **The registry**, `internal/procreg`: process-wide, with a scope per session that names its parent's scope, so a minion's scope
   sits under its parent's and its root's. Each entry is a run: an id, a kind, the owning session, the title `Describe` gives, its
   start, its cancel time, its lifetime, its state (`running`, `stopping`, `stuck`), a stop handle and, for a process tree, its group
   id, its leader's pid and start time, and its supervisor's where one runs. A scope is latched at its close: a registration that races
   the close is stopped at once (grok-build's latch, `crates/codegen/xai-tty-utils/src/process_scope.rs:40-43`,
   `:173-184@2bdd1d6a63`).
5. **The ledger and the start-up sweep** (Unix), as Q13, Q15, Q17 and Q22 rule and R44 and R46 decide: a durable record of each live tree, read at a
   later start to find what a dead gobble left.
6. **Bounded waits** at each source of a stuck `Run` (Q6, Q7, Q8, R58), and **views** that cost no token (Q19, Q20).

The interfaces, as a sketch the PLAN may refine:

```go
// Kind is what a run is: "shell", "mcp-stdio", "client-terminal"; later "background".
type Kind string

// Lifetime is when a run must end: with its call, its session, or the process.
type Lifetime uint8

// Run is one tool run the registry tracks.
type Run interface {
    Kind() Kind
    Stop() // starts the ladder, or its kind's stop; returns at once
    Done() <-chan struct{}
}

// Scope is one session's runs; a minion's scope has its parent's as parent.
type Scope interface {
    Track(r Run, info Info) (untrack func())
    Child(session string) Scope
    StopAll() <-chan struct{} // starts every Stop here and below, deepest first, and latches; closes when all are done
    List() []Info
}
```

### The design under C (record pass 4)

*(2026-12-16: Q0 ruled C. Items 3 to 6 above stand as written but for their ladder runner; items 1 and 2 change as follows.)*

1. **The tree's start.** On Linux and macOS alike, gobble starts a supervisor in place of the tool (item 2), in a new session of its
   own (R6), with no `Pdeathsig` (R3), executing `/proc/self/exe` on Linux and a hard link to gobble's own file on macOS (R17). An
   unsupervised tree (R71) starts the tool directly with `Setsid` and, on Linux, `Pdeathsig: SIGKILL`, from a goroutine locked to
   its thread until the tool is reaped. On Windows, the job, started suspended once acp-go-sdk2 exports it (R5).
2. **The supervisor**, on every Unix: as item 2 above, plus on Linux a subreaper (R63) named `gobble` (R61), waiting with `waitid`
   `WNOWAIT`; on macOS with `kqueue` `NOTE_EXIT`. It runs lean (R70) *(record pass 5: its cuts, R77 to R79, are taken only on P0's numbers)*.
3. **The ladder runner** of item 3 is the supervisor, or gobble for an unsupervised tree.
4. **The registry** of item 4 is one process-wide table with a scope handle per session, injected through `tool.Env` and
   `mcpclient.Options` (R24).
5. **The interim.** The PLAN builds the bounds first, between 0076 P6b and P7 (R56): the ladder at every end (R7), wait without
   reaping (R40, R66), the group listing (R67), SIGCONT (R62), the `EPERM` fallback (R41) and gobble's direct-child signal
   discipline (R39), in `internal/proctree`, with gobble as every Unix tree's ladder runner; the terminal's and the MCP call's bounds
   (R9, R11). That code is the code the supervisor and the unsupervised path run later, not a stopgap; where R75 moves the ladder
   into acp-go-sdk2, it moves with its tests. *(Record pass 5: R75 ruled so; the move is R76.)*

### State table

Rows marked "decided with Q0" stand with Q0's ruling: the outcome is written for its recommended option, B, and says what option 2,
C, changes where it changes anything. Rows marked "decided with the record" are common to every option Q0 puts: they stand once the
owner accepts this record. Every other decided row names the ruling, the earlier row or the fact that decides it. Each open row names
its case in "Cases put (open)". Test names end `_0087`; plant names are `PL<row>`. Timer rows run on a fake clock; no test is decided
by a wall-clock deadline (Confirmation). *(Record pass 4: Q0 is ruled C. Rows decided with Q0 are rewritten for C, their pass-3 text under "Superseded at record pass 4"; every open row but R73 to R75 is decided on the owner's rulings, each quoted in its row.)* *(Record pass 5: R73 to R75 are decided too, and R76 to R90 added; no row is open.)*

#### Scope and kinds of tool run

| Row | Condition | Status | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- | :--- |
| R1 | Which trees the process mechanics cover: the death mechanism, the ladder, the exit set, the ledger and the sweep (0076 review's B2) | decided (fact: `runShell` and `mcpclient`'s transport take no session, `tool/builtin/shell.go:65`, `mcpclient/proc.go:37`; a crash has no session) *(2026-12-25, record pass 11: moved; at `1331f71` `runShell` is `tool/builtin/shell.go:66` and the transport's start, `stdioTransport.Connect`, `mcpclient/proc.go:39`; neither takes a session; neither file is in 0089 P5c's tree)* | every tree gobble starts for a tool, whoever's session started it; Q1 scopes only the stuck-run handling and the views | `TestEveryTreeTracked_0087/root` and `/minion` (the tree is in the process-wide registry, and, ~~where Q13 keeps a ledger,~~ its ledger entry is written *(record pass 5: Q13 ruled option 1)*, for a root's call and a minion's) | PL1: the tracking gated on a minion's `agent.Config` (the `root` case fails) |
| R2 | Whose tool runs the stuck-run handling and the views cover (0076's R450) | decided (the owner, 2026-12-10: "Every session's (Recommended)", Q1 option 1) | every session's tool runs, a root's included, each kept in the scope of the session that started it (R23); the stuck state (R64), the views (R48) and the stuck warning (R49) reach a root's user and a minion's alike; no model call | `TestStuckRunsEverySession_0087/root` and `/minion` (on a fake clock: a root's held call and a depth-1 minion's held call each reach `stuck`, and each is listed by its own session's scope handle and by the root's) *(record pass 5, the review's depth-2 case: and `/minion_depth2`, a depth-2 minion's held call, listed by its own handle, its parent's and the root's)* | PL2: the stuck tracking gated on a minion's `agent.Config` (the `root` case never reaches `stuck`) |
| R3 | A local shell command (`bash`, `powershell`) on Linux or macOS | decided with Q0, ruled C (the owner, 2026-12-10: "C: supervisor everywhere"); rewritten at record pass 4 for C; pass 3's text is under "Superseded at record pass 4" | Linux and macOS alike: gobble starts a supervisor (R68) in a new session of its own (R6), never in gobble's group; the tool leads a group of its own under it. Neither the supervisor nor its tool carries `Pdeathsig`, so a dead gobble's tree is laddered by its supervisor, not killed leader first (R71). An unsupervised tree is R71's | `TestShellTreeShape_0087` (both Unix: the tool's parent is the supervisor, whose session and group are neither gobble's nor the tool's group) | PL3b: the tool started directly (both Unix); PL3d: the supervisor left in gobble's group. Pass 3's PL3a and PL3c are R71's PL71a and PL71b |
| R4 | A local shell command on Windows, and a stdio MCP server there (0076's R456) | decided (as built: 0002-PLAN Phase 8, the owner's decision 2, cited at `internal/proctree/tree_windows.go:27-29`) | a kill-on-close job with no breakaway (`:38-40`); a cancel or a stop terminates the job (`:61-67`); gobble's death closes its handle and the job ends (`:20-21`); no supervisor *(2026-12-22, record pass 9, R97: re-grounded at `e7252fd`, the cites are `internal/proctree/tree_windows.go:33`-`:35` (the comment), `:44`-`:46` (the limit), `:67`-`:70` and `:104`-`:116` (`Terminate`, `End`), `:21`-`:22` (kill on close); a stop now freezes the job, opens a handle on each member, terminates the job and waits for every handle up to `WaitDelay`, naming what remains, R97.)* | `TestJobEndsGrandchild_0087` (Windows: a stop terminates the job; the grandchild's held pipe reads end of file); `TestJobDiesWithGobble_0087` (a helper process holding a job is killed hard; the grandchild's held pipe reads end of file), the exit claim 0076's review found untested | PL4: `JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE` dropped |
| R5 | Windows: a grandchild started before the job is joined (F7) | decided (the owner, 2026-12-10: "Export from acp-go-sdk2 (Recommended)", Q2 option 2 as this record wrote it; the label's "(Recommended)" is the prompt's, not this record's, which put option 1 first: see Q2) | gobble's Windows tree start becomes acp-go-sdk2's, exported: the process is started suspended (`CREATE_SUSPENDED`), assigned to its kill-on-close job through `os.Process.WithHandle`, then resumed by a thread snapshot (acp-go-sdk2 `internal/proctree/tree_windows.go:25-136@v1.38.0`); gobble's job keeps no breakaway (R4), which the export takes as an option, since acp-go-sdk2's own job allows breakaway (its `0030-MADR-record-initialize-on-arrival.md`, W-a); gobble's `OpenProcess` by pid (`internal/proctree/tree_windows.go:48`) goes. Prerequisites: an acp-go-sdk2 record, which reverses that repository's declined "exported process-tree primitive" (its `0041-MADR-close-the-gaps-the-consumers-wait-on.md`, "Not chosen", kept declined by its 0042 amendment), and the owner's tag; what else it exports is R75's. *(2026-12-18: the record exists — 0064-MADR and 0064-PLAN, `proposed`, not yet tagged; see the pass 7 note.)* *(2026-12-19, record pass 8: the owner's rulings on 0064 are under "Record pass 8, 2026-12-19"; the tag, `v1.39.0` expected, is taken in the PLAN's P3, into which its P6, this row's phase, is merged.)* Until gobble requires that tag, the early-grandchild race stays as built (F7), Q2 option 3's state (the review's M-i). A dated note on 0002-PLAN Phase 8's sub-bullet and on 0031-MADR's finding lands with the code | `TestJobHoldsEarlyGrandchild_0087` (Windows: with the export's late-assignment test seam set, as acp-go-sdk2's `AttachDelay` makes the assignment late, `internal/proctree/tree_windows.go:46-50@v1.38.0`, a child that starts a grandchild as its first act; a stop terminates the job and the grandchild's held pipe reads end of file) | PL5: `CREATE_SUSPENDED` dropped (with the late assignment the grandchild escapes the job and its pipe stays open; the test fails at `go test`'s timeout) |
| R6 | The session of the tree's top process on Unix (the tool on Linux under B, the supervisor elsewhere): a new session (no controlling terminal) or a new group in gobble's session | decided (the owner, 2026-12-10: "Setsid (Recommended)", Q3 option 1) | under C the tree's top process is its supervisor (R68), started in a new session (`Setsid`), so the tree has no controlling terminal and a tool that opens `/dev/tty` fails at once (`ENXIO`); the tool leads a group of its own inside the supervisor's session (R57). An unsupervised tree's tool (R71) starts with `Setsid` itself. A `sudo` or `ssh` password prompt fails rather than waits | `TestTreeHasNoControllingTerminal_0087` (both Unix, in chat mode under the pty harness of `make probe-pty` and in `gobble acp`: a supervised tool and an unsupervised one each open `/dev/tty` and fail at once, and the result says so) | PL6: `Setpgid` in place of `Setsid` (in chat mode the open succeeds) |
| R7 | Group members left once the tool's leader has exited, at a cancel, a timeout or a normal end, for a shell tree and an MCP server's tree (F1, F2; 0076's R452, Q214; 0076 review's case C) | decided (the owner, 2026-12-10: "One ladder at every end (Recommended)", Q4 option 1) | at a cancel, a timeout and a normal end alike, the tree's ladder runner (R68: its supervisor; gobble for an unsupervised tree, R71, and for every Unix tree until the supervisor phase, R56) sends SIGTERM, then SIGCONT, to the group (R62), waits while live, non-zombie members remain (R67), up to the grace *(2026-12-22, record pass 9, R93: a member is live until every one of its threads has exited; a Linux `Z` main thread with live threads is live, R94, R95)* (`killGrace` for a command, `StopTimeout` for a server, R54), then SIGKILLs the group, and only then reaps the leader (R40); a shell tree and an MCP server's tree alike. `nohup x &` ends with its command, which is X2's ground (R21). A dated note closes 0037-MADR's item at `:390` in the phase that builds it | `TestNormalEndLaddersLeftMember_0087` (both Unix, on a fake clock: a command that exits 0 leaving a member that ignores SIGTERM; the recording hook shows SIGTERM, SIGCONT, then SIGKILL to the group, all before the reap, and the member's held pipe reads end of file); `TestMCPServerExitLaddersMembers_0087` (a server that exits leaving a SIGTERM-ignoring child: the same order) | PL7a: the normal end sends SIGTERM once and returns, as built (`tool/builtin/shell.go:116`; the hook shows no SIGKILL); PL7b: the ladder skipped after a server's exit, as built (`mcpclient/proc.go:94`) *(2026-12-23, the test race: `TestNormalEndLaddersLeftMember_0087`'s member ignored SIGTERM only after it forked, so a ladder SIGTERM that landed first killed it before it opened the FIFO and the test waited forever, about 1 run in 500 on macOS (CI run 51376158058). The owner ruled **"Ignore TERM before fork, guard the wait (Recommended)"**: R7's member now sets `trap '' TERM` before the fork, and `held` fails with "[R7] the member never opened the FIFO" when the command ends first. R26 and R27 share `held` and get the same guard, with their own tags. No product code and no row's outcome changed; see "Amendment, 2026-12-23".)* |
| R8 | A process that left the group (`setsid`, a daemonising command; 0076 review's case B) | decided (the owner, 2026-12-10: "Linux token scan, kill (Recommended)", Q5 option 1, read under C as Q5's own text says: "if Q0 rules C, the subreaper takes Q5's Linux part for live trees, and Q5 rules only what the next start does"; the owner, 2026-12-16: "Narrow R70, keep R71, fix R8 (Recommended)", which returns this row to that text; the review's M-b; the owner, 2026-12-16, on the escaper of an unsupervised Linux tree that ends while gobble lives: "Keep the ended entry (Recommended)") *(rewritten at record pass 5; pass 4's text is under "Superseded at record pass 5"; amended at record pass 6, 2026-12-16)* | Linux, a supervised tree: a process that left the group stays a descendant of its supervisor, a subreaper, and is ended live at the tree's end (R63, R85). Linux, an unsupervised tree (R71): no scan runs at its end. Q5 option 1's mechanism runs at a later start instead, for a dead owner's entries: the sweep lists `/proc` for live processes of the user whose environment holds an entry's token (R34), excluding every supervisor an entry names that is alive with its recorded start time (R60), opens each with `unix.PidfdOpen`, re-reads its token and start time on the handle, and SIGKILLs it through `unix.PidfdSendSignal`; below Linux 5.3 it only reports, in the log (R73). ~~An escaper of an unsupervised tree that ended while gobble lived runs on: its entry is removed at the tree's end (R55), so no later start finds it; the owner's ruling accepts this.~~ *(record pass 6, 2026-12-16, the owner: "Keep the ended entry (Recommended)": not so.)* An unsupervised Linux tree's ledger entry is kept past the tree's end, marked ended (R55), so the next start's sweep finds an escaper of it by the tree's token (R34): such an escaper (`nohup x &`) runs until gobble's next start, and the sweep may end a daemon the user meant to keep, as R7's "`nohup x &` ends with its command" says of a supervised tree. The sweep runs the token scan above on an ended entry, with no leader proof (the leader is gone), and removes the entry once that scan has run (R55). macOS: an escaper cannot be found, live or at the next start (no environment read, probe), and the docs say so | `TestSubreaperNeverReapsLeaderEarly_0087` (Linux, supervised: R63's); `TestSweepEndsTokenEscaper_0087` (Linux: a helper gobble whose unsupervised command's child calls `setsid` and ignores SIGTERM is SIGKILLed; the next start's sweep ends that child, its held pipe reads end of file, the hook shows open, re-read, signal in that order, and a process of the test's own holding another token runs on); `TestEndedUnsupervisedEntryFindsEscaper_0087` (Linux, record pass 6, 2026-12-16: a helper gobble runs an unsupervised command whose child calls `setsid` and ignores SIGTERM, and the command ends while the helper lives; the entry is still on disk, marked ended; the helper exits; the next start's sweep SIGKILLs the child, its held pipe reads end of file, and the entry is removed only after that scan; a second ended entry whose token no process holds is removed with no signal) | PL8a: the re-read on the handle skipped (the order assertion fails); PL8b: the sweep matches any token key rather than an entry's token (the other process is killed); PL8c: the entry removed at the unsupervised Linux tree's end, as pass 5 wrote R55 (the escaper's pipe never reads end of file); PL8d: the ended entry removed before the sweep's token scan (the escaper's pipe never reads end of file); the subreaper case is R63's PL63 |
| R9 | The client terminal after a cancel or a timeout, on any path (F4; 0076's R454, Q216; 0076 review's case I) | decided (the owner, 2026-12-10: "Bound every request (Recommended)", Q6 option 1) | every terminal request made after the cancel or the timeout, on whichever path (`terminal/kill`, the exit wait, the output read, `terminal/release`; `tool/builtin/shell.go:212`, `:217`, `:223-226`, `:239`, `:254`), carries its own bound of `killGrace`; an unanswered kill gives "the client's terminal did not stop the command"; the release is still sent, bounded; the call returns within three `killGrace`s, 9 s, at most (R64 counts it). The command may run on in the client. No model call | `TestTerminalBoundedAfterCancel_0087` (a client that answers nothing after the create, on a fake clock: a cancel during the exit wait, and a cancel during a normal exit's output read, each return within three graces with the text, and the release was sent); `TestTerminalTimeoutBounded_0087` (the same at the command's timeout) | PL9a: the output read left on `context.WithoutCancel` with no bound (the read-path case does not return; the test fails at `go test`'s timeout); PL9b: the release sent with no bound (the same) |
| R10 | An MCP tool call whose turn is cancelled, the server reading its stdin (0076's R455, its first part) | decided (as built: `mcpclient/tool.go:124-127`; the go-sdk's cancel notification, `mcp/transport.go:25-30@v1.8.0`) | the call returns the cancel's cause at once; the go-sdk sends `notifications/cancelled` off the caller's path; the server's own work on it is the server's | `TestMCPCallCancel_0087` (a test server that holds the request after reading it; the call returns the cancel's cause while the server holds it) | PL10: the call made on `context.WithoutCancel(ctx)` |
| R11 | An MCP tool call blocked writing to a server that stopped reading (F5; 0076 review's B4 and case F) | decided (the owner, 2026-12-10: "Stop the server (Recommended)", Q7 option 1) *(refined, not withdrawn, 2026-12-16, the owner on P0 pass 1's deviation: "Unix order on Windows too"; the Windows order is changed, see "Amendment, 2026-12-16 (P0 pass 1's stop)")* | `mcpTool.Run` arms `context.AfterFunc` on the call's context, its cancel or its timeout (`mcpclient/tool.go:121-127`); if `CallTool` has not returned `killGrace` later, it stops the server. Unix: stdin closed first, which wakes a write blocked on it (probe), then the stop as R13. ~~Windows: the job terminated first, so the server's exit breaks the pipe whatever `CancelIoEx` does, then stdin closed (P0 probes the blocked Windows write).~~ *(2026-12-16, struck: P0 pass 1 probed it on the Windows laptop, a 4 MiB write blocked on a child that never reads: closing stdin returned the write at once, 3 of 3; terminating the job returned it in 0.7 to 1.2 ms, 3 of 3; so the job-first order is not forced, and the owner ruled the Unix order there.)* *(2026-12-16)* The order is the same on every OS: stdin closed first (on Windows too, where the close wakes the write, `internal/poll/fd_windows.go:565-579`), then the stop as R13, which on Windows terminates the job (R4). Every other call on that server fails with it; its next use is as after any server exit. No model call | `TestMCPBlockedWriteStopsServer_0087` (per OS: a server that stops reading and a request larger than the pipe; the call is cancelled and, on a fake clock past `killGrace`, returns the cancel's cause, and the server's tree has ended, its held pipe at end of file); `TestMCPBlockedWriteTimeout_0087` (the same at the call's timeout) *(2026-12-16, the order, on every OS)* Both tests also assert the stop's order, through a test-only recording seam in `mcpclient`'s stop that records each step, as P1's ladder hook does on Unix, and which exists on every OS: after `killGrace` the seam has recorded exactly `close-stdin`, then `stop-tree` (Unix: the ladder; Windows: the job terminated), the close having returned before the stop-tree step began, and no other step before them; the assertion reads the recorded sequence, so it does not depend on whether the real blocked write is woken by the close or by the stop *(2026-12-26, P1 deviation, the owner: "First byte in the pipe first (Recommended)". The tests' premise, "the server reads nothing, so it does not exit on stdin's end", is false when stdin closes before the request's first byte is in the pipe: the fixture's stall stops only the reads that begin after it, go-sdk's reader can already be inside a read begun before it, and that read then returns end of file, so the server exits; the stop's StopGrace timer is then made and stopped at once (`mcpclient/proc.go:105-110`), and the test's wait for it can miss it and wait for good. The product is right: R11's stop goes on "at once once the server has exited". The fixture now puts the request's first byte in the pipe before the test lets the stop close stdin, its stall waits for a read in flight so that the hazard is met every run, and all three blocked-write tests assert that the server never read stdin's end; see "Amendment, 2026-12-26 (a test race in R11's blocked write)")* | PL11a: the `AfterFunc` not armed (the call does not return; the test fails at `go test`'s timeout); ~~PL11b: Windows closes stdin before terminating the job (judged by the P0 probe: if a close does not wake the blocked write there, the call does not return)~~ *(2026-12-16, struck: P0 pass 1 showed a close wakes the write on Windows, so the plant could not be caught there)* PL11b: the tree stopped before stdin is closed, on every OS (the order inverted); the seam records `stop-tree`, then `close-stdin`, and the order assertion fails on every OS (the real write is woken by the stop and the call returns, so the failure is the sequence read, not a hang); PL11c: the stdin close removed from the stop, on every OS; the seam records `stop-tree` alone, and the assertion fails on the missing `close-stdin` on every OS |
| R12 | The MCP resource tools (`mcpclient/resources.go:45`, `:86`) | decided (by R10, and R11 as ruled: the same connection and the same write) | as R10 and R11 | `TestMCPCallCancel_0087/resource_read`; R11's test, resource variant | PL10, and R11's plant *(record pass 5: PL11a, run against the resource variant)* |
| R13 | A stdio MCP server's tree, at its stop | decided with Q0, ruled C (the owner, 2026-12-10: "C: supervisor everywhere"); the timings by 0018-MADR D17 (`mcpclient/proc.go:16-22`, `mcpclient/conn.go:52-57`), the carrier by R57; rewritten at record pass 4 for C; pass 3's text is under "Superseded at record pass 4" | Unix: the server's tree is started as R3's. Its stop closes stdin, waits `StopGrace`, then gobble SIGTERMs the supervisor, which runs the ladder with the `StopTimeout` it took as a start argument (R54), on Linux and macOS. An unsupervised server, and every server until the supervisor phase (R56), is laddered by gobble with `StopTimeout`, ending in a group SIGKILL. The members left are R7's. Windows: R4, the order by R11 | `TestMCPStopEndsTree_0087` (both Unix: a server whose child ignores SIGTERM; once `Close` returns, the child's held pipe has read end of file, and the recording hook shows SIGTERM before SIGKILL) *(2026-12-22, record pass 9, the outcome's contract is R93's: the tree is gone when every process of the group has ended, every thread of it exited, or, past the deadline, the rest are named, R84; CI run 51222947904 failed this test on Linux, the holder's FIFO open after `Close`; sub-tests `/main_thread_exited`, R94, and `/multithreaded_holder`, R95, the latter repeated `-race -count=50`)*; `TestMCPServerTreeShape_0087`; `TestSupervisorGraceFromArgs_0087/mcp` (a server with a `StopTimeout` of its own: the supervisor's `ready` line echoes it) | PL13a: the server started directly (both Unix); PL13b: the supervisor given `killGrace` for a server (the echo differs); PL13c: gobble's stop ends with `Exited`'s one SIGTERM once the leader has exited, as built (`mcpclient/proc.go:94`; the child's pipe stays open); *(2026-12-22, record pass 9)* PL13d: the `Z`-only rule restored in `readStat` (`/main_thread_exited`: the holder's FIFO stays open) *(2026-12-22, record pass 10, M6, the owner: "Apply all four": PL13d is gobble's in P1b only; at P3 it moves to acp-go-sdk2's PL-L37a, the same change, since R76 moves `readStat` out of gobble and no `replace` reaches the export; `/main_thread_exited` stays gobble's as an integration guard)* |
| R14 | A file tool (read, write, edit, grep, find, tree, copy, move, delete) | decided (fact: it starts no process; a FIFO does not block a read, `internal/fsx/workspace.go:47-50`, `internal/fsx/regular.go:80`, `:91-101`) | nothing to supervise; its context is checked between entries (`tool/builtin/grep.go:101`); a call blocked in one system call on a hung mount is R15's | `TestReadRegularRefusesFIFO`, `TestReadRefusesFIFO`, `TestGrepSkipsFIFO` (as built) | PL14: `nonblock` set to 0 (`internal/fsx/nonblock_unix.go:10`; the FIFO open blocks and the test fails at `go test`'s timeout) |
| R15 | A tool whose `Run` has not returned after its turn's cancel, any kind (F3; 0076's R453, Q215) | decided (the owner, 2026-12-10: "Bound each at source (Recommended)", Q8 option 1) | each kind's `Run` is bounded at its source and the loop is unchanged, with no `agent` change: a shell's returns once its ladder ends (R26, R27) or R58 has ended a stubborn supervisor; a client terminal's by R9; an MCP call's by R11; a file tool blocked in one system call on a hung mount waits, is shown `stuck` (R64, R49), and holds its turn and a root's next prompt until the call returns. 0076's R447 holds, since the turn still waits | `TestEveryKindReturnsAfterCancel_0087` (per kind, on a fake clock: a held shell, terminal and MCP call each return within their bound after a cancel, and the loop's `ToolEnd` follows each `Run`'s return) | PL15: the loop leaves the call at a deadline of its own, Q8 option 2's shape (`ToolEnd` precedes `Run`'s return in the hook) |
| R16 | A command's exit status as gobble sees it through the supervisor (the review's blocker 1) | decided (R57; facts: the runtime's signal table and `signal.Reset`'s meaning, "The tools Go and `x/sys` give"; the status contract, `tool/builtin/shell.go:154-155`) *(record pass 4: Q0 ruled C, so this row applies on Linux too; its tests run on the Linux machine and this macOS machine)* | gobble builds the status from the supervisor's `exit` line: the tool's exit code, or -1 when a signal ended it, as `ExitCode()` reads a direct child today. The supervisor never re-raises a signal and exits 0 after the `exit` line, so no Go goroutine dump reaches the tool's output. *(2026-12-21, D4.)* After a fatal signal of R61's set the supervisor exits 2 after its `exit` line; gobble takes the tool's status from the line and logs the supervisor's 2 as an end by that signal, not as R57's failure (the line is present) | `TestSupervisorRelaysStatus_0087` (the tool exits 0 and 3, and is ended by SIGTERM, SIGKILL, SIGQUIT, SIGABRT, SIGSEGV, SIGUSR1 and SIGPIPE: each status equals a direct child's, and no output line begins with the word `goroutine`) | PL16a: pass 1's design, the supervisor re-raising the tool's signal after `signal.Reset` (SIGQUIT, SIGABRT and SIGSEGV give 2 and a dump; SIGUSR1 and SIGPIPE leave the supervisor alive); PL16b: the `exit` line's status ignored, the supervisor's own 0 used |
| R17 | The supervisor cannot be started, or the binary at its path is another version (a `gobble update` that replaced the file while gobble runs) | decided (the owner, 2026-12-10: "Pin own executable (Recommended)", Q9 option 1) | the supervisor runs a binary that cannot change under gobble: on macOS gobble hard-links its own executable into its run directory (R60) under the name `gobble` (R61) at its first supervised tree; on Linux, under C, it executes `/proc/self/exe`. If the link fails (another volume), gobble runs its path and the `ready` line's build id decides (R57). A start that fails, or another build id, runs the tool unsupervised (R71), marked so in the registry, with one warn line per session (where it goes: R73) *(record pass 5: R73 is the log; the link is checked against the running image's device and inode, and the build id is read from the running image, R80)* | `TestSupervisorPinnedAcrossUpdate_0087` (both Unix: gobble's path replaced by rename with another build, as `gobble update` does; the next tree's supervisor reports gobble's own build id); `TestSupervisorFallbackUnsupervised_0087` (a supervisor path that fails to start, and one reporting another build id: the tool runs, marked unsupervised, one warn line) | PL17a: macOS runs `os.Executable()`'s path with no link (after the rename the build id differs and the run is unsupervised); PL17b: another build id accepted (the run reports supervised) |
| R18 | The supervisor is killed alone while gobble runs (its tool re-parented) | decided (the owner, 2026-12-10: "Prove, then ladder (Recommended)", Q10 option 1) | when a supervisor ends with no `exit` line, or by R58's SIGKILL, gobble proves the tool's leader by the pid and start time of its `started` line, re-checked at once before each signal, and runs the ladder on the group only while the proof holds; otherwise one warn line (R73), and the entry is kept for the start-up sweep (R34). The window of two system calls between a re-check and its signal is accepted. Both Unix. *(2026-12-21, the owner, D3: "Export a proof-gated group ladder (Recommended)".)* The ladder on the group is acp-go-sdk2's `proctree.EndGroup(pgid int, grace time.Duration, proof func() error) Report` (0064 row U18); gobble supplies `proof`, which compares the `started` line's pid and start time with the leader's (`proctree.StartTime`), a recorded start time of 0 being no proof (0064 row L11: the supervisor writes `started <pid> 0` when it cannot read one), and gobble keeps no ladder of its own (R76) | `TestSupervisorKilledAloneProvesThenLadders_0087` (both Unix: the supervisor SIGKILLed alone while its tool runs; the hook shows a proof before each group signal and the tool's held pipe reads end of file; a second case whose recorded start time differs: no signal, one warn line, the entry kept) *(2026-12-21, D3: stays gobble's as the integration guard, run against `EndGroup`)* | ~~PL18a: no re-check before the SIGKILL (the hook shows SIGKILL with no proof before it)~~ *(2026-12-21, D3: moved to acp-go-sdk2 `0064-PLAN-export-the-process-tree-and-supervisor.md` (acp-go-sdk2), P2)*; ~~PL18b: the start time not compared (the second case signals)~~ *(2026-12-21, D3: PL18b is now the SDK's, the proof's result ignored, moved to acp-go-sdk2 `0064-PLAN-export-the-process-tree-and-supervisor.md` (acp-go-sdk2), P2; this plant is gobble's PL18c)*; PL18c *(2026-12-21)*: the start time not compared in gobble's `proof` (the second case signals), killed by `TestSupervisorKilledAloneProvesThenLadders_0087` |
| R19 | The `minion` tool's own lifecycle, at depth 1 and 2: claims, `stopping`, slots, untracking | out of scope (the owner's split ruling: "Split: minions in A41 (Recommended)") | 0076 Amendment 41 decides it *(superseded by 0089-MADR on 2026-12-17; the minion lifecycle is 0089's)*; a minion's tool runs are covered here as any session's (R1, Q1) | none | none |
| R20 | The model call | out of scope (not a tool run; 0076's R446: a cancelled turn makes at most its one call in flight) | | none | none |
| R21 | Background commands, process sessions and `monitor` | out of scope (0005-MADR X2, "with its own MADR first", [0005-MADR](0005-MADR-v1-feature-scope.md):893-900, :922; 0076's R462) | X2's record uses this registry: a job is one more `Kind` with the lifetime `session` (0005-MADR's "end with the session", :899) | none | none |
| R22 | Processes gobble starts that are not tool runs: the browser opener, the external editor, a `models.json` command (`internal/cli/browser.go:19`; `internal/cli/editor/external.go:38`, `:57`; `internal/cli/modelsjson.go:135`) | out of scope (not tool runs: the user starts them, or they end with their own context) | a follow-up, not a row: the `models.json` command uses `exec.CommandContext`, which kills only the leader | none | none |

#### Ownership

| Row | Condition | Status | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- | :--- |
| R23 | Where a run is kept | decided with the record; an MCP server's owner by 0076's R365 | in the scope of the session whose tool call started it; a minion's scope is a child of its parent's; a stdio MCP server in its owning session's scope, a root's, which 0076's R365 keeps open while left minion turns run *(2026-12-17: 0076 superseded by 0089; a minion's scope is made at its run's `Opening`, per 0089)* | `TestScopeTree_0087` (a depth-2 minion's run listed under its parent's and its root's scopes; a root's server listed under the root's) | PL23: `Child` returns a detached scope (the root's list misses it) |
| R24 | How a tool, and a stdio MCP server, reach their session's scope (the review's M8 folded in) | decided (the owner, 2026-12-10, after asking for option 1 set against option 3: "Hybrid: one table, injected (Recommended)", none of Q11's three options as written; the review's M-g) | one process-wide table in `internal/procreg` holds every run, each entry naming its session and that session's parent; a session's scope is a handle onto the table, injected: an interface declared in `tool`, carried by a field on `tool.Env` (`tool/tool.go:148-164`) for tools and by a field on `mcpclient.Options` for servers, which `acpserver` sets to the session's handle, the owning root's for a server (R23). A handle's `List`, `StopAll` and latch (R25) act on its session and every session under it, found through the parent links the table holds; the exit set (R31) acts on the table. A nil field registers nothing, as today; an SDK tool or host that starts a process may register it. Exported and additive: the interface and the field in the stable `tool`, the field in the beta `mcpclient`; `make apidiff` is a no-op below v1.0.0 (`Makefile:320-326`; the latest tag is `v0.13.0`) | `TestScopeHandlesShareOneTable_0087` (a root's handle, its minion's and a depth-2 minion's: a run tracked through the depth-2 handle is listed by all three and by the table, and the root's `StopAll` stops it; a sibling root's handle lists none of it); `TestNilScopeRegistersNothing_0087` | PL24a: each handle keeps a table of its own (the process table misses the run and the exit set does not stop it); PL24b: `List` filtered by the session alone (the root's list misses the minion's run) |
| R25 | A registration that races its scope's close | decided with the record (grok-build's latch) | the scope is latched at its close; a run registered after it is stopped at once, and its registration returns a stopped untrack | `TestScopeLatchStopsLateRun_0087` | PL25: no latch (the late run is listed and left running) |

#### Stop points

| Row | Condition | Status | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- | :--- |
| R26 | A turn's cancel, for a local command (0076's R451) | decided (0005-PLAN F1b, the owner's decisions 2 and 3, `tool/builtin/shell.go:21-31`), through the ladder runner Q0 ruled (the owner, 2026-12-10: "C: supervisor everywhere"); rewritten at record pass 4 for C; pass 3's text is under "Superseded at record pass 4" | the ladder with `killGrace`, 3 s, run by the tree's ladder runner (R68): gobble SIGTERMs the supervisor, which runs it, on Linux and macOS; gobble runs it itself for an unsupervised tree, and for every tree until the supervisor phase (R56); the pipes closed `waitDelay`, 2 s, later (`:89`); the call returns the cancel; the loop ends `cancelled` | `TestBashTermBeforeKill` (as built, run again on both Unix machines); `TestBashCancelEndsTree_0087` (a cancel: the call returns `context.Canceled`, a grandchild's held pipe has read end of file, and the recording hook shows SIGTERM before SIGKILL) | PL26a (pass 3's PL26): the supervisor ignores gobble's SIGTERM (`TestBashTermBeforeKill`'s trap never runs); PL26b: gobble's stop returns once the leader exits, as built (`tool/builtin/shell.go:141-143`), with no group SIGKILL (the grandchild's pipe stays open) *(2026-12-23: the test's FIFO wait is guarded as R7's note says; no outcome changed.)* |
| R27 | A command's timeout | decided (the same rulings; `tool/builtin/shell.go:125-133`) | as R26; the result is "[stopped after N s …]" (`:188-192`) | `TestBashTimeoutEndsTree_0087` (the timeout on a fake clock: the result text, and a grandchild's held pipe has read end of file) | PL26 *(record pass 4: R26's PL26a and PL26b)* *(record pass 5: PL26b, in P1; PL26a is a supervisor plant, R26's in P3, which this row's test does not tell apart, since under it R58 and Q10's path still end the tree)* *(2026-12-23: the test's FIFO wait is guarded as R7's note says; no outcome changed.)* |
| R28 | A minion run stopped while it holds tool runs: `Stopping` after a cancel or a halt (0089 T6, T11, T13), or abandoned past a close's deadline (0089 K6, L3). 0076's claim, by its expiry or by a held claimant's timer (R419, R464), this row's condition until pass 7, no longer exists | decided (record pass 8, 2026-12-19, re-decided against 0089-MADR as accepted on 2026-12-17, under the owner's ruling "Re-decide now in 0087's record pass (Recommended)": 0089 X5 retires R419's claim and R464's claim timer, "a run past a deadline is abandoned, never claimed"; 0089 RS3, "Once 0087 P2 builds the registry, `StopAll` over the run's scope also stops anything left in it"; 0089-MADR's follow-up for 0087, "When its P2 builds the registry, `StopAll` over an abandoned or stopping run's scope joins RS3's full stop"; 0089-PLAN's, "its P2's `StopAll` joins the full stop of a run still stopping (the MADR's RS3)") *(rewritten at record pass 8; pass 7's text is under "Superseded at record pass 8")* | the cancel or close that stopped the run cancelled its context, so each of its tool trees met R26's ladder, a deaf MCP call's server R11's stop, and a `Run` still running is R15's and shows as Q20 rules (0089 RS3, B25 to B27). From P2, when the run's stop signal closes, with any cause (0089 B32), its scope runs `StopAll` and is latched (R25), beside that cancel: whatever the scope still lists is stopped, the run `Stopping` or later abandoned alike, and a tree its call's cancel is already laddering is not laddered a second time. The session's own close still runs `StopAll` over every scope left (R29, R30) | 0089's `TestMinionCancelEndsToolTree_0089` (B25) and `TestMinionClose_0089/deaf_tool_abandoned` (L3), which replace 0076's `TestMinionReleased_0076/no_call_after_claim` and `TestMinionLifecycle_0076/claimant_held` (their files are rewritten in 0089 P5, 0089-PLAN P5's Files); `TestStopAllJoinsStoppedRun_0087` (P2, legs `stopping`: a depth-1 minion whose shell call's tree ignores SIGTERM, stopped by `session/cancel`; the recording hook shows one ladder for the tree, its held pipe reads end of file, and a run registered in the minion's scope afterwards is stopped at once; `abandoned`: on a fake clock, a root's `session/close` past `closeWait` with a depth-1 minion held by a deaf in-process tool and a fake run registered in its scope; the minion is abandoned and the fake run's `Stop` is recorded) | 0089's PLB25 and PLL3a; PL28a: the run's stop leaves its scope to the session's close (the `stopping` leg's late registration is listed and left running); PL28b: `StopAll` starts a second ladder on a tree its call's cancel is already laddering (the hook shows two) |
| R29 | `session/close` | decided with the record; the answer's bound by 0076's R340 and R460 | when the close's own `closeWait` ends (`acpserver/agent.go:1974-1983`; 1954-1963 at `cb50112`) *(2026-12-25, record pass 11: moved; at `1331f71` those lines are `Agent.Cancel`'s tail, and the close's deadline and wait are `Agent.closeSessionID`'s, `acpserver/agent.go:2416` to `2427`; in 0089 P5c's uncommitted tree they are `:2714` to `:2743`, the wait first `Tree.Await` until the deadline or the input's end (0089 BR100), then `Tree.Wait`)*, the session's scope, its children included, runs `StopAll` and is latched (R25); the close's answer does not wait for the runs to end, since R340 bounds it and R460 never waits for a held turn; each run ends within its own stop bound (R26, R13, Q6, Q7, R58) *(2026-12-19, record pass 8: under 0089 this is the close's step (7), after its wait, step (3), and its abandonment, step (4) (0089-MADR, "`session/close` of a root"); when the connection's input ends during the wait, the close stops after step (3) and `Agent.Close` runs the rest (0089 L22), so this scope's `StopAll` is then R30's)* | `TestSessionCloseStopsScope_0087` (the close answers; the test waits on `StopAll`'s channel; by then the tree's held pipe has read end of file and the scope lists nothing) | PL29: the close skips `StopAll` (the channel closes at once with the pipe still open) |
| R30 | `Agent.Close` | decided with the record; re-decided at record pass 8, 2026-12-19, against 0089-MADR as accepted on 2026-12-17, under the owner's ruling "Re-decide now in 0087's record pass (Recommended)": its anchor and order by 0089-MADR's follow-up for 0087, "R30's anchor … becomes 'after each tree's `Shutdown` wait (0089 L2, L3), every scope runs `StopAll`, deepest first'", by its close sequence's step (7), "0087's scopes stop after the wait, deepest first", and by L6 and L21, superseding 0076's R421 *(rewritten at record pass 8: pass 7 changed this cell but left the outcome on `endTurns` and `endRuns`, which 0089 P5 deletes (0089-MADR's deletion table, `acpserver/minion.go` and `acpserver/minionbg.go`); pass 7's text is under "Superseded at record pass 8")* | `Agent.Close` shuts every root's tree down and waits for all of them within one exit deadline, `exitWait` (0089 L6, L21); after that wait, each tree drained or its deaf runs abandoned (0089 L3), every scope runs `StopAll`, deepest first, an abandoned run's included (R28); `Agent.Close` does not wait for the runs to end: the process's wait is the exit set's (R31, Q12) | `TestAgentCloseStopsEveryScope_0087` (fake runs record their `Stop` order: a depth-2 minion's, then its parent's, then the root's; record pass 8: and the recording hook shows the trees' wait ended before the first `Stop`) | PL30: roots only; PL30b (record pass 8): `StopAll` started before the trees' wait (the hook shows a `Stop` before the wait's end) |
| R31 | gobble's normal exit, and a shutdown signal: the exit set (F8; 0076 review's B1 and case A) | decided (the owner, 2026-12-10: "Stop all and wait (Recommended)", Q12 option 1) | `Agent.Close` runs first, as today (`acpserver/serve.go:48`) *(2026-12-25, record pass 11: holds at `1331f71`; `:68` in 0089 P5c's uncommitted tree. `exitWait` exists only in that tree, `acpserver/agent.go:55`; at `1331f71` `Agent.Close` still waits `closeWait`, `:658`)*, and starts every scope's `StopAll` (R30); then the process-wide table starts `StopAll` on whatever remains and waits up to `killGrace` plus `waitDelay` on its channel; a second signal is R32's; Windows closes the jobs. *(Record pass 5: the table latches at this `StopAll`, R87; the wait's bound is R88's; the exit report, R74's, is written at its start.)* An exit can take `closeWait` plus 5 s, 10 s, when a turn and a tree are both stubborn *(2026-12-19, record pass 8: under 0089 `Agent.Close` waits `exitWait`, 1.5 s, not `closeWait` (0089 L21), so the figure reads `exitWait` plus 5 s, 6.5 s, before R88's longer bound for a server; the ruling and the order stand)* | `TestExitSetStopsAndWaits_0087` (per OS, on a fake clock: a helper gobble whose tree ignores SIGTERM gets one shutdown signal; the hook shows `Agent.Close`, the table's `StopAll`, the wait, the tree's SIGKILL, then the exit, in that order, and the held pipe reads end of file before the exit) | PL31a: no wait (the exit precedes the SIGKILL in the hook); PL31b: the table's `StopAll` before `Agent.Close` (the order differs) |
| R32 | A second shutdown signal during the exit | decided (fact: the default action ends gobble, `internal/cli/signal.go:70-71`, `:91`), with Q0 ruled C (the owner, 2026-12-10: "C: supervisor everywhere"); rewritten at record pass 4 for C; pass 3's text is under "Superseded at record pass 4" | gobble ends at once. Linux and macOS: each supervisor's pipe reads end of file and it runs the ladder. An unsupervised Linux leader gets `Pdeathsig`'s SIGKILL (R71); its members, and an unsupervised macOS tree, are the sweep's (R34). Windows: each job's handle closes | `TestSecondSignalLeavesNoTree_0087` (both Unix: a helper gobble whose tree ignores SIGTERM gets two signals; the grandchild's held pipe reads end of file and the supervisor's recording hook shows SIGTERM before SIGKILL; the go test timeout is the only bound) | PL32: the supervisor ignores end of file |
| R33 | gobble crashes or is SIGKILLed (F7, F10) | decided with Q0, ruled C (the owner, 2026-12-10: "C: supervisor everywhere"); rewritten at record pass 4 for C; pass 3's text is under "Superseded at record pass 4" | Linux and macOS: each supervisor reads end of file and runs the ladder, ending a leader that executed a set-user-ID, set-group-ID or file-capability binary where the user may signal it; on Linux, as a subreaper, it ends the escapers it adopted (R63). An unsupervised tree is R71's. Windows: the job dies (R4). What is left is Q13's residue (R34) | `TestSupervisorStopsTreeOnParentDeath_0087` (both Unix: a helper gobble SIGKILLed, by its pid and, in a second case, by its whole process group, as a terminal or a service manager can; the grandchild's held pipe reads end of file); `TestJobDiesWithGobble_0087` (Windows); an unsupervised Linux leader: R71's `TestPdeathsigEndsLeader_0087` | PL32; PL33a: gobble's write end of the supervisor's pipe made inheritable, so a tool holds it (the test does not end); PL33b: the supervisor left in gobble's group (the whole-group case fails) |
| R34 | The next start, for what a dead gobble left that nothing ended live (0076's R458, Q218) | decided (the owner, 2026-12-10: "Token ledger, prove, kill (Recommended)", Q13 option 1) | Q13 option 1 as written: a random token per tree in its environment beside the session markers (its key joins `markerKeys`, `tool/builtin/shell.go:43`); an entry per live tree in its gobble's ledger (R44, R46, R55, R60); at a later start, a sweep of a gone owner's directory that deletes proven-gone entries with no line, proves each group (its leader alive with the recorded start time; on Linux, a member holding the token) and signals it: Linux through `unix.PidfdOpen` and `unix.PidfdSendSignal` after re-reading the token or start time on the handle, macOS by number at once after re-checking the leader's start time; SIGTERM, then SIGKILL `killGrace` later after a second proof. Another user's process, another pid namespace's ledger (R47) and a live group that cannot be proven are reported, never signalled. Its lines go to the log only (R43, R50). The residue under C: trees whose supervisors were killed with gobble (`killall -9 gobble`, R61), or killed alone where R18's proof failed; unsupervised trees' members and escapers (R71); a tree whose ladder runner died inside its grace; a process of another user | `TestSweepProvesAndKills_0087` (Linux and macOS, with the tests' own marker keys: a dead owner's directory holding a proven live group, a gone entry and an unprovable group; the hook shows SIGTERM after a proof and SIGKILL after a second; the gone entry is deleted; the unprovable group is reported and its process still runs) | PL34a: no second proof before the SIGKILL (the hook shows SIGKILL with one proof); PL34b: an unprovable group signalled |
| R87 | A run registered after the exit set's `StopAll` started: a lazily started server, a stubborn turn's next command (record pass 5, the review's M8; R25 latches scopes, not the table) | decided (the owner, 2026-12-10: "Stop all and wait (Recommended)", Q12 option 1, R31; R25's latch) | the table latches when the exit set starts its `StopAll` (R31): a registration after that is stopped at once and gets a stopped untrack, as R25's does; the exit set's wait counts it | `TestExitSetLatchesTable_0087` (a run tracked through a scope handle after the table's `StopAll` started is stopped at once, and the exit's wait ends only after it has ended) | PL87: the table not latched (the late run is left running, and the hook shows the exit before its end) |
| R88 | The exit set's wait against a stdio server whose own stop bound is longer (record pass 5, the review's M9) | decided (the owner, 2026-12-10: "Stop all and wait (Recommended)", Q12 option 1, R31: its `killGrace` plus `waitDelay` bounds a command's ladder and is above a server's default stop, 500 ms plus 2 s, `mcpclient/conn.go:52-57`; a server's `StopGrace` and `StopTimeout` are its own, R54) | the exit set waits up to the larger of `KillGrace` plus `WaitDelay` and, for each live stdio server, its `StopGrace` plus `StopTimeout` plus `WaitDelay`, so "and wait" holds for a server whose own bound passes 5 s; with the defaults the wait is R31's. A supervised tree's ladder runs on at gobble's exit anyway (its pipe's end of file, R57, R32); the wait decides for unsupervised trees and for R31's order | `TestExitSetWaitsLongestServerBound_0087` (on a fake clock: a server whose `StopGrace` plus `StopTimeout` is 8 s and which ignores SIGTERM: the hook shows its SIGKILL before the exit; with the defaults the wait ends at `KillGrace` plus `WaitDelay`) | PL88: the wait fixed at `KillGrace` plus `WaitDelay` (the hook shows the exit before the server's SIGKILL) |

#### Each OS, and a reused pid at every signal

| Row | Condition | Status | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- | :--- |
| R68 | Where a supervisor runs, and so which process is each Unix tree's ladder runner (the record's option: B, C or A) | decided (the owner, 2026-12-10: "C: supervisor everywhere", Q0 option 2, against the recommended B) | on Linux and macOS every tool tree, a command and a stdio MCP server, is started by a supervisor (the gobble binary re-executed, R59), the tool's parent and its ladder runner for the tree's life; Linux as macOS, with `/proc/self/exe` (R17) and a subreaper (R63); Windows keeps its job (R4, R5). gobble is the ladder runner of an unsupervised tree (R71) and, until the supervisor phase is built, of every Unix tree (R56) | `TestTreeUnderSupervisorEveryUnix_0087` (Linux and macOS: the tool's parent is the supervisor, whose session is neither gobble's nor the tool's group) | PL68: Linux trees started directly, as B would (the Linux case fails) |
| R35 | Linux | decided with Q0, ruled C (the owner, 2026-12-10: "C: supervisor everywhere"); rewritten at record pass 4 for C; pass 3's text is under "Superseded at record pass 4" | a supervisor per tree (R68), waiting for the tool with `waitid` and `WNOWAIT` before any group signal (R40), executing `/proc/self/exe` (R17), a subreaper (R63), named `gobble` (R61). gobble waits for each supervisor through `os.Process`, a pidfd, which parks one OS thread per live child in that wait, as `cmd.Wait` parks one per tool today (`os/pidfd_linux.go:83-108`). Unsupervised trees: R71 | every Unix test above, on the Linux machine (native, never WSL) | as above |
| R36 | macOS | decided with Q0, ruled C (the owner, 2026-12-10: "C: supervisor everywhere"); rewritten at record pass 4 for C; pass 3's text is under "Superseded at record pass 4" | a supervisor per tree, waiting for the tool with `kqueue` `NOTE_EXIT` (R66), its binary pinned by a hard link (R17); no subreaper exists; gobble waits for each supervisor by `kqueue` `NOTE_EXIT` under R39's discipline. Unsupervised trees: R71 | every Unix test above, on this macOS machine | as above |
| R37 | Windows | decided (R4) | R4, R5's ruling; no supervisor, no ledger | R4's | R4's *(record pass 5: PL4)* |
| R38 | Unix builds that are not released (the `unix` tag beyond linux and darwin) | out of scope (the releases are darwin, linux and windows, [0083-MADR](0083-MADR-ship-release-archives-holding-gobble.md)) | they compile and keep today's behaviour | none | none |
| R39 | gobble's signal to its direct child: on both Unix the supervisor, or an unsupervised tool (R71), and before the supervisor phase every tool (R56); a Windows job (the review's R39 finding) | decided (facts: `os/pidfd_linux.go:126-137` on Linux; on darwin `os.Process.Signal` races `Wait`, `os/wait_unimp.go:5-20`, Go issue 13987, and `os/exec_unix.go:45-57` guards only where `blockUntilWaitable` exists; a job is a handle); the condition rewritten at record pass 4 for C; pass 3's text is under "Superseded at record pass 4" | Linux: through `os.Process`, a pidfd. darwin: gobble waits for its child's exit with `kqueue` `NOTE_EXIT`, not by `cmd.Wait`; a signal is sent only under a mutex that the waiter takes, marking the child done, before it calls `cmd.Wait`, so no signal follows the reap; a signal after that is a no-op. No signal by number | `TestStopAfterEndIsNoop_0087` (a stop after the run's end signals nothing); `TestSignalNeverAfterReap_0087` (darwin: a recording hook shows every signal to the child before its reap, under a stop racing the exit, `-race -count=50`) | PL39a: `syscall.Kill(pid, …)` by number after `Wait`; PL39b: the darwin waiter calls `cmd.Wait` without taking the mutex (the order test fails) |
| R40 | The ladder runner's signals to the tool's group (F11) | decided with the record (fact: POSIX reserves a pid and a group id equal to it until the process is reaped); rewritten at record pass 4 for C; pass 3's text is under "Superseded at record pass 4" | the ladder runner, the supervisor on both Unix, or gobble for an unsupervised tree and before the supervisor phase, reaps the tool's leader only after its last group signal, so every group signal reaches the original group | `TestGroupSignalsBeforeReap_0087` (a recording hook: every group signal precedes the reap, on both Unix machines, for gobble's ladder and the supervisor's) | PL40: reap first, then signal |
| R41 | A group signal refused on macOS (`EPERM`): a member of another user, as `sudo` makes, or a group holding only its zombie leader | decided (the owner, 2026-12-10: "Per-member fallback (Recommended)", Q14 option 1) | on `EPERM` from a group signal on macOS, the ladder lists the group (`kern.proc.pgrp`) and drops zombies; none left is success (R67) *(2026-12-22, R93: unchanged on darwin, whose `SZOMB` the last thread sets after its descriptors close)*; otherwise it signals each remaining member of gobble's own user by pid after re-checking its group and start time at once, and names the rest in one warn line (R73); the window of two system calls is accepted *(record pass 5: the line is the log's, R73, written from P2; in P1 the ladder returns the members as a value; Linux's case is R83)* | `TestEPERMPerMemberFallback_0087` (darwin, a fake signaller refusing the group with `EPERM` and holding one member of another user: the hook shows each own-user member signalled after its re-check, and one warn line names the other) | PL41: no re-check before a per-member signal (the hook shows a signal without it) |
| R42 | A signal at the next start, to a process gobble did not start | decided (Q13 option 1, the owner's ruling in R34) | a signal at the next start reaches only a process R34's proof holds for, re-checked on the handle (Linux) or at once before the signal (macOS), and proven again before the SIGKILL | R34's test; `TestSweepReusedPidNotSignalled_0087` (an entry whose leader's pid is alive with another start time, and on Linux a group member with no token: neither is signalled; both reported) | PL42: the proof by pid alone (the reused pid is signalled) |
| R82 | The ladder cannot list the group: no `/proc`, `hidepid`, a `kern.proc.pgrp` error (record pass 5, the review's M3; R45 covers the sweep only) | decided (the driver "every stop ends in a group SIGKILL"; R67: the listing decides only whether to wait) | the ladder fails safe: it treats live members as present, waits the full grace, SIGKILLs the group and only then reaps the leader (R40); an `EPERM` from a group signal with no listing is R41's or R83's case with no member named; the failure is reported (R73). The subreaper's listing is R85's | `TestLadderUnlistableGroupFailsSafe_0087` (both Unix, a fake process table whose listing fails, on a fake clock: the hook shows SIGTERM, SIGCONT, the whole grace, SIGKILL, then the reap; the failure is reported) | PL82: a failed listing read as an empty group (the hook shows no grace and no SIGKILL) |
| R83 | Linux: a group signal that reaches no process gobble may signal (`EPERM`: every remaining member another user's, as `sudo` makes), or that reaches some and not those of another user (record pass 5, the review's M4) | decided (the owner, 2026-12-10: "Per-member fallback (Recommended)", Q14 option 1, whose outcome R41 builds on macOS, applied to the same condition on Linux; fact: Linux `kill(-pgid, sig)` fails with `EPERM` only when no process could be signalled, and succeeds when at least one was, kill(2); P0 probes both) | on Linux, on `EPERM` from a group signal, the ladder lists the group (`/proc`) and drops zombies; none left is success (R67) *(2026-12-22, record pass 9, R93, R96: a zombie is a process whose threads have all exited, `Z` or `X` with `num_threads` 1 or less from the same read; the re-read on the handle uses the same rule, so a process whose main thread is `Z` while other threads live is signalled)*; otherwise it signals each remaining member of gobble's own user through `unix.PidfdOpen`, a re-read of its group and start time on the handle, and `unix.PidfdSendSignal`, so no window remains, and names the rest (R73). On both Unix, a listing after the group SIGKILL that still shows live members of another user names them the same way, since a group signal that succeeded may have skipped them | `TestLinuxGroupSignalRefusedFallback_0087` (Linux, a fake signaller: the group refused with `EPERM`, one own-user member and one of another uid: the own-user member signalled on its handle after the re-read, the other named; `/partial_delivery`: the group signal succeeds and the listing after the SIGKILL shows a live member of another uid: named) | PL83a: no re-read on the handle (the hook shows the signal without it); PL83b: the listing after a successful group SIGKILL skipped (nothing named) |
| R84 | A process of the tree that survives SIGKILL (uninterruptible sleep, a hung mount): the reap after the last signal (R40) and the supervisor's wait have no bound, and R58 then R18 could ladder again without end (record pass 5, the review's M5) | decided (the owner, 2026-12-16: "Report it, reap off the call (Recommended)") | after the group SIGKILL the ladder runner waits `WaitDelay` for the leader's exit and for the listing to show no live member of gobble's user *(2026-12-22, R93: live by R93's rule, so a process whose main thread is a zombie and another thread is stuck, in `D` state for one, is named a survivor; it was dropped before)*; if either remains, the call returns, its result saying the tree "did not exit after SIGKILL", the wait and the reap continue off the call's path (a goroutine in gobble, or the supervisor, which goes on waiting), the run is `stuck` in `/ps` (R64, R48, from P2), and the pids are reported (R73). A supervisor in that state writes `stuck <pid> …` on its report pipe, a line R57 gains, and gobble then disarms R58's bound for it, so it is not SIGKILLed for waiting on a process the kernel holds; it still writes `exit` when the leader ends. If it dies anyway, Q10's path (R18) runs once and keeps the entry for the sweep | `TestSurvivorOfSIGKILLReported_0087` (both Unix, a fake process that the recording hook shows surviving SIGKILL, on a fake clock: after the group SIGKILL and `WaitDelay` the call returns with the text and the reap follows later, off the call; from P2 the run reads `stuck`; from P3 the supervisor's `stuck` line, and no SIGKILL of the supervisor after R58's bound) | PL84a: the reap kept on the call's path (the call does not return; the test fails at `go test`'s timeout); PL84b: R58's bound kept armed after `stuck` (the hook shows the supervisor SIGKILLed) |
| R91 | A command's processes survive SIGKILL (R84): which exit status its result gives (P1 pass 2's review, 2026-12-16) | decided (the owner, 2026-12-16: "New 0087 row, built in P2 (Recommended)") | the result gives the leader's real exit status once the leader has exited, or `unknown` while it still runs, never an invented 0: Linux reads it from the `waitid` (`WNOWAIT`) result the leader's watcher already gets and P1 discards (`internal/proctree/tree_linux.go:19`); macOS from `NOTE_EXITSTATUS` on the same kqueue attach. P1 passes `End`'s nil error when the reap goes on off the call (`tool/builtin/shell.go:124`), so the status line reads `[exit status 0]` (`:216`). *(2026-12-21, the owner, D1: "Add both to 0064 now (Recommended)".)* Built in acp-go-sdk2's export, not in gobble's P2: `proctree.Report.Status` (0064 row R91'), which gobble's shell reads for its `[exit status N]` line; the supervisor writes `exit` from it when its ladder returns, before the survivors are gone | `TestSurvivorStatusReported_0087` (both Unix, a fake survivor as R84's test has: a leader that exits 3 gives `[exit status 3]` with the survivors' note; a leader still running gives `unknown` with it) *(2026-12-21, D1: stays gobble's, as the integration guard of the shell's status line against a fake survivor; it runs in P3 against the export, since gobble's P2 has no `Report.Status` to read)* | PL91: the status taken from `End`'s nil error, as P1 does (the result reads `[exit status 0]`) *(2026-12-21, D1: moved to acp-go-sdk2 `0064-PLAN-export-the-process-tree-and-supervisor.md` (acp-go-sdk2), P2)* |
| R92 | Windows: the leader still running after its job is terminated (P1 pass 2's review, 2026-12-16) | decided (the owner, 2026-12-16: "New row, built in P2 (Recommended)") | `End`'s wait for the leader after `TerminateJobObject` (`internal/proctree/tree_windows.go:111`, `<-t.exit`, unbounded in P1) is bounded by `WaitDelay`; a leader still there after it is reported in `Report.Survivors` and reaped off the call, as R84 does on Unix. *(2026-12-21, the owner, D1.)* Built in acp-go-sdk2's export (0064 row R92'); gobble's `TestWindowsEndBoundedAfterTerminate_0087` maps to the SDK's `TestWindowsEndBoundedAfterTerminate`, and gobble keeps no test of its own: 0087 needs none on the consumer side *(2026-12-22, record pass 10, M6, the owner: "Apply all four": not so until P3. P1b rewrites gobble's own `End` for R97, whose leader wait is `<-t.exit` with no bound, `internal/proctree/tree_windows.go:111` at `e7252fd`; P1b bounds it by `WaitDelay` as this row says, with `TestWindowsEndBoundedAfterTerminate_0087` and PL92 run in gobble on the Windows laptop; at P3 both map to the SDK's, as D1 says)* | `TestWindowsEndBoundedAfterTerminate_0087` *(2026-12-21, D1: moved to acp-go-sdk2's `TestWindowsEndBoundedAfterTerminate`)* (Windows, on a fake clock, with a test seam whose terminate leaves the leader running: `End` returns `WaitDelay` later with the leader named a survivor, and the reap follows once it exits) | PL92: the unbounded wait restored (`End` does not return; the test fails at `go test`'s timeout) *(2026-12-21, D1: moved to acp-go-sdk2 `0064-PLAN-export-the-process-tree-and-supervisor.md` (acp-go-sdk2), P2)* |
| R93 | When a process of the tree has ended: the one question every step of the ladder asks (record pass 9, 2026-12-22; CI run 51222947904 failed `TestMCPStopEndsTree_0087` on Linux: the holder's FIFO open after `Close`) | decided (the owner, 2026-12-22: **"Thread-aware rule, SDK + gobble (Recommended)"**) | a process has ended when every one of its threads has exited. Linux: its `/proc/<pid>/stat` state is `Z` or `X` **and** its `num_threads` (field 20) is 1 or less, both from the same read (`readStat`, `internal/proctree/tree_linux.go:63`-`:89` at `e7252fd`; the `Z`-only test is `:86`); darwin: `p_stat` `SZOMB`, unchanged (set by the last thread, after its descriptors close). Every caller uses this one rule: `listGroup` (`tree_linux.go:45`), so `emptyInGrace`, `emptyAfterKill`, `survivors` and `reapWhenGone` (`tree_unix.go:163`-`:227`) and `perMember` (`:274`-`:292`); and `signalMember`'s re-check (`tree_linux.go:122`, R96). The tree is gone when every process of the group has ended, or, past the deadline, the ones that have not are named (R84). No new system call, no kernel-version check, no `kill(-pgid, 0)` cross-check, no close-detector pipe | `TestProcessEndedRule_0087` (Linux: a fake `/proc` root through a test seam: `Z` with 2 threads live, `Z` with 1 and `X` with 1 ended, `S` with 1 live, a command name holding `)` and spaces; a `status` file whose `Threads:` disagrees with the stat line does not change the verdict); `FuzzReadStat_0087`'s seed corpus gains those lines *(2026-12-22, record pass 10, M5, the owner: "Apply all four": and `Z` with 0 threads and `X` with 0 threads, both ended, a `num_threads` the kernel can report while the last thread is torn down; a read that fails is R98's, which adds its cases here)* | PL93: `num_threads` read from a second, separate read (`/proc/<pid>/status` `Threads:`) (`TestProcessEndedRule_0087` fails on the disagreeing case); *(2026-12-22, record pass 10, M5)* PL93b: `num_threads == 1` in place of `<= 1` (the `Z`/0 and `X`/0 cases read live) |
| R94 | Linux: a member whose main thread has exited (`pthread_exit`, or `exit(2)` rather than `exit_group(2)`) while its other threads run, holding the tree's pipe: its stat reads `Z` for as long as they run (record pass 9) | decided (the same ruling) | the member is live by R93: the grace runs in full, the group gets SIGKILL, and `End` returns only once it has ended or, after `WaitDelay`, names it (R84). Under the `Z`-only rule the ladder read the group empty, sent no SIGKILL and named nobody: the prototype's `zmain` member, 50 of 50 | `TestLadderZombieLeaderWithThreadsIsLive_0087` (Linux, real processes, fake clock: the `zmain` helper ignores SIGTERM, starts a locked thread that holds the FIFO, then ends its main thread with `exit(2)`; the test first reads its stat as `Z` with `num_threads` 2 or more, and fails, never skips, when the fixture does not reach that state; the hook shows the whole grace and a group SIGKILL; once `End` returns the FIFO reads end of file); `TestMCPStopEndsTree_0087/main_thread_exited` (R13 with this holder) | PL94: the `Z`-only rule restored in `readStat` (no SIGKILL; the FIFO stays open); PL13d (R13): the same, caught by `/main_thread_exited` |
| R95 | Linux: a multithreaded member dying after SIGKILL, its main thread `Z` a few hundred microseconds before its other threads exit (the race CI hit; a probe saw it 324 of 400 and 326 of 400 with 4 and 16 threads, 0 of 400 single-threaded) (record pass 9) | decided (the same ruling) | live by R93 until its last thread has exited, which is after its descriptors are closed, so `End` never returns with the pipe open on this account | `TestMCPStopEndsTree_0087/multithreaded_holder` (both Unix: the holder spins 8 locked threads), repeated `-race -count=50` with `GOMAXPROCS=2` on this macOS machine before the commit and on the Linux machine in the pre-push run | none of its own: its fault is R93's predicate, which PL94 plants deterministically; the repeat is a regression guard, not a plant catcher (the race window is narrower than one `/proc` scan on a loaded host, so a plant is not caught reliably) |
| R96 | Linux: the per-member path (R83) meets a member whose main thread is `Z` while other threads live: `signalMember`'s re-check skips any `Z` (`internal/proctree/tree_linux.go:122` at `e7252fd`) (record pass 9) | decided (the same ruling) | the re-check uses R93's rule: such a member is still that process and is signalled through its pidfd, which reaches its live threads (a signal to a process is a thread-group signal); one that has ended is skipped | `TestLinuxPerMemberSignalsZombieLeaderWithThreads_0087` (Linux: the group refused with `EPERM` through the `sys` seam; the `zmain` member, of gobble's own user: the hook shows `recheck` then `member` for it, and it ends) | PL96: `signalMember` skips a `Z` main thread (the hook shows `recheck` and no `member`) |
| R97 | Windows: the job's members at `End` (R4, R92): `End` waits for the leader's handle alone (`internal/proctree/tree_windows.go:104`-`:116` at `e7252fd`), which passed 400 of 400 only because nothing orders the members' teardown after the leader's; and the job's own counters are no witness: right after `TerminateJobObject` returns, `ActiveProcesses` and the pid list read 0 while members still hold their handles (prototype: 500 of 500) (record pass 9) | decided (the same ruling) | `End` freezes the job (`JOB_OBJECT_LIMIT_ACTIVE_PROCESS` ORed into its limits, `ActiveProcessLimit` 1), lists `JobObjectBasicProcessIdList`, opens `SYNCHRONIZE` and `PROCESS_QUERY_LIMITED_INFORMATION` on each pid and keeps a handle only while `IsProcessInJob` says it is the job's, then terminates the job and waits on every handle (64 per `WaitForMultipleObjects`) on the clock seam up to `WaitDelay`; any not signalled is named in `Survivors` with the leader if it has not exited, in R84's form, and the wait and the reap go on off the call (R92). A start into the frozen job fails with `ERROR_NOT_ENOUGH_QUOTA` (1816) and the child never runs (the freeze probe, More Information) | `TestJobEndWaitsForMembers_0087` (Windows: a multithreaded grandchild holding a pipe; once `End` returns, `PeekNamedPipe` reports `ERROR_BROKEN_PIPE` with no wait, `-count=50`); `TestJobFreezeRefusesLateChild_0087` (Windows: a seam between the snapshot and the terminate has the leader start a child; the start fails with 1816 and the snapshot is the whole job); `TestJobMemberSurvivorNamed_0087` (Windows, fake clock, a terminate seam that leaves a member running: `End` returns `WaitDelay` later with the member's pid in `Survivors`) *(2026-12-22, record pass 10, M5, the owner: "Apply all four":)* `TestJobEndWaitsBeyond64_0087` (Windows, fake clock, a wait seam over 70 member handles, the 70th signalled last: `End` returns only after it; held past `WaitDelay`, it alone is named in `Survivors`). A failed freeze, list or open is R99's; an `Attach` tree and a released one are R100's | PL97a: `End` waits until `ActiveProcesses` is 0 (`TestJobEndWaitsForMembers_0087`: the pipe is open) *(2026-12-23, P1b pass 1, the owner: **"Catch it with the 64-handle test (Recommended)"**: not caught by `TestJobEndWaitsForMembers_0087` at `-count=1` or `-count=50` on the Windows laptop, the early `ActiveProcesses` 0 not appearing there; PL97a's catch is `TestJobEndWaitsBeyond64_0087`, which fails under it through the wait seam, "[R97] End returned without waiting on the 70th member"; `TestJobEndWaitsForMembers_0087 -count=50` stays as the real-process guard)*; PL97b: no freeze (`TestJobFreezeRefusesLateChild_0087`: the child starts); *(2026-12-22, record pass 10, M5)* PL97c: only the first batch of 64 handles waited (`TestJobEndWaitsBeyond64_0087`: `End` returns before the 70th is signalled, and does not name it when held); PL97d: a member not signalled by `WaitDelay` left out of `Survivors` (`TestJobMemberSurvivorNamed_0087`: the member's pid is absent) |
| R98 | Linux: a `/proc/<pid>/stat` read in the listing that fails with an error other than `ENOENT` or `ESRCH` (`EACCES`, as `hidepid=1` gives for another user's process; a field that does not parse, field 20 included; too few fields), or a `readUID` failure for a pid whose stat read succeeded. Today `listGroup` drops such a pid as ended (`internal/proctree/tree_linux.go:44`-`:46` and `:48`-`:51` at `e7252fd`), which fails unsafe: the member is neither killed nor named (record pass 10, M1) | decided (the owner, 2026-12-22: **"Live, and report it (Recommended)"**) | only `ENOENT` or `ESRCH` from the stat read means ended. Any other failure counts the pid as live: the listing returns it with its error, and the ladder puts the error, naming the pid, in `Report.ListErr` (`internal/proctree/seams.go:197`). A pid whose stat could not be read counts whatever its group, which could not be read. So the ladder runs as R82's fail-safe: the whole grace, the group SIGKILL, `WaitDelay` for the listing to clear, then the reap (R40). Such a pid is never signalled by pid: R83's re-check on the handle fails the same way and skips it. The cost, stated in the ruling: on a host where such reads fail (`hidepid=1` with another user's processes), every stop waits the full grace plus `WaitDelay` | `TestProcessEndedRule_0087` gains cases (the fake `/proc` root): a stat open refused with `EACCES`, live with the error; a field 20 of `x`, live with the error; a stat line of too few fields, live with the error; a stat file absent (`ENOENT`) and a read that gives `ESRCH`, ended with no error; a status file with no `Uid:` line, live with the error. `TestLadderUnreadableMemberFailsSafe_0087` (Linux, fake `/proc` root and fake clock: one pid's stat refused with `EACCES`; the hook shows SIGTERM, SIGCONT, the whole grace, SIGKILL, the `WaitDelay` wait, then the reap; `ListErr` names the pid; no per-member signal to it) | PL98a: any stat read error read as ended, as built (the `EACCES` case reads ended; the ladder test shows no grace and no SIGKILL); PL98b: a `readUID` failure drops the pid, as built (the no-`Uid:` case reads ended) |
| R99 | Windows: `End`'s enumeration of the job fails or is cut short: the pid-list query overflows (`ERROR_MORE_DATA`), the freeze or the list query fails, or `OpenProcess` is denied for a member (record pass 10, M3). R97 as written had no fail-safe: an unopenable member was neither waited for nor named | decided (the owner, 2026-12-22: **"Fail safe and name them (Recommended)"**) | on `ERROR_MORE_DATA` `End` grows the buffer to the count the query reports and queries again, until the list fits; a freeze or a list that fails goes in `Report.ListErr`, the job is still terminated, and `End` waits the full `WaitDelay` (for the handles it holds, and for the leader) before it returns; a member whose `OpenProcess` is denied goes in a new `Report.NoHandle`, as acp-go-sdk2's Linux rule X9 names a member with no pidfd, and is never waited on or terminated by pid. gobble's `Report` (`internal/proctree/seams.go:194`-`:199` at `e7252fd`) gains `NoHandle []int`, the export's field (acp-go-sdk2 `proctree/report.go:31` at `10a8056`), so the call sites meet one name at P3 | `TestJobPidListGrows_0087` (Windows, a query seam that answers `ERROR_MORE_DATA` for a buffer under 70 pids: every pid is listed and waited on); `TestJobEnumerationFailsSafe_0087` (Windows, fake clock, a seam failing the freeze, then one failing the list: each time `ListErr` is set, the job is terminated, and `End` returns `WaitDelay` later, not sooner); `TestJobMemberNoHandleNamed_0087` (Windows, a seam denying `OpenProcess` for one pid: it is in `NoHandle`, the others are waited on) | PL99a: one query, its `ERROR_MORE_DATA` ignored (`TestJobPidListGrows_0087`: pids past the first buffer are not waited on); PL99b: a failed freeze or list ignored, `End` returning once the handles it holds are signalled (`TestJobEnumerationFailsSafe_0087`: `End` returns before `WaitDelay`, no `ListErr`); PL99c: a denied member dropped silently (`TestJobMemberNoHandleNamed_0087`: `NoHandle` empty) |
| R100 | Windows: an `Attach` tree's `End`, and `End` after `Release` (record pass 10, M4). gobble's `Attach` tree has no leader handle and its `End` terminates the job and waits for nothing (`internal/proctree/tree_windows.go:36`-`:65`, `:108`-`:110` at `e7252fd`); after `Release` the job handle is closed (`:118`-`:123`), so there is nothing to freeze or list. R97 covered neither | decided (the owner, 2026-12-22: **"Members on Attach, leader after Release (Recommended)"**) | an `Attach` tree's `End` freezes, lists, terminates and waits on the members as R97 and R99 say, the leader among them, and never reaps (its caller does); after `Release`, `End` freezes, lists and terminates nothing and waits on the leader only, bounded by `WaitDelay`, the leader named in `Survivors` if it remains (R92): a `Watch` tree's leader is then reaped; an `Attach` tree's is waited on through a `SYNCHRONIZE` handle that `Attach` now keeps, and not reaped | `TestAttachEndWaitsForMembers_0087` (Windows: an `Attach` tree whose grandchild holds a pipe; once `End` returns, the pipe reports `ERROR_BROKEN_PIPE`, and the leader is not reaped); `TestEndAfterReleaseWaitsLeaderOnly_0087` (Windows, fake clock: a `Watch` tree and an `Attach` tree, each released before `End`: the hook shows no freeze, list or terminate, `ListErr` is nil, and `End` returns once the leader has exited, not `WaitDelay` later) | PL100a: an `Attach` tree's `End` waits for nothing, as built (`TestAttachEndWaitsForMembers_0087`: the pipe is open); PL100b: `End` after `Release` freezes and lists (`TestEndAfterReleaseWaitsLeaderOnly_0087`: `ListErr` set, `End` returns `WaitDelay` later) |

#### The start-up scan ~~(applies unless Q13 rules option 3)~~ *(record pass 5: Q13 ruled option 1)*

| Row | Condition | Status | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- | :--- |
| R43 | Which commands run the scan, and whether it holds start-up (0076 review's case G) | decided (the owner, 2026-12-10: "option 1, suppress warning lines to the session. log only.", Q15 option 1 with the owner's change; read narrowly, for the sweep's own lines: the review's M-c, whose wider half is R73) | the start-up sweep runs in chat, print mode and `gobble acp` only, on a goroutine that does not hold start-up; a sweep still running at exit is cancelled; every line it writes (R34's lines for each kill and each report, and R50's start-up line) goes to gobble's log only, never to the session or the terminal; other subcommands never sweep | `TestSweepRunsOffStartupLogOnly_0087` (chat, print mode and `acp`, each with a dead owner's directory: the first prompt is served before the sweep ends; the sweep's lines are in the log and in no session update and not on the terminal; `gobble --version` sweeps nothing) | PL43a: the sweep's lines sent to the session (the session check fails); PL43b: the sweep run on the start-up path (the hook shows the prompt after the sweep) |
| R44 | How a ledger's owner is judged gone, and two gobbles starting at once (pass 2's Q16, folded at record pass 3) | decided with the record~~, if Q13 keeps a ledger~~ *(record pass 5: Q13 ruled option 1)* (fact: `internal/filelock`'s lock is `flock` on Unix, which the kernel drops at any death of its holder, `internal/filelock/lock_unix.go:14-20`; `TryLock` never waits and returns `*HeldError` while another holds it, `internal/filelock/lock.go:15-19`, `:25-37`; its descriptor is close-on-exec, `os/file_unix.go:261`, so no child keeps it; Q22's options 1 and 2 lock a run directory before renaming it into `runs/`, so no scanner sees it unlocked) | the owner holds `internal/filelock`'s exclusive lock on its run directory's lock file for its whole life. A scanner's `TryLock` that succeeds proves the owner gone, with no pid compared; the scanner holds that lock while it sweeps, so a second scanner gets `*HeldError` and skips the directory. The lock file sits beside the entries, since `TryLock` truncates it (`internal/filelock/lock.go:104-110`). Q22 option 3, which makes the directory before locking it, keeps its own named race | `TestLedgerOwnerGoneByLock_0087` (a helper gobble holding its directory's lock: a scanner gets `*HeldError` and leaves its entries; the helper SIGKILLed: the next scanner's `TryLock` succeeds and it sweeps; two scanners started on one dead owner's directory: the recording hook shows one sweep and one skip) | PL44a: the owner releases its lock once its directory is made (the live-owner case sweeps a live directory); PL44b: the scanner releases the lock before it sweeps (the two-scanner case records two sweeps) |
| R45 | A ledger failure: a corrupt or unreadable ledger, an unwritable state directory, a process table that cannot be read, or a tree whose ledger entry cannot be written (pass 2's Q17 and Q18, merged at record pass 3) | decided (the owner, 2026-12-10: "Warn and keep going (Recommended)", Q17 option 1) | Q17 option 1 as written: one warn line names the file or the cause (R73); an entry that does not parse is skipped and the rest are swept; a directory none of whose entries parse is renamed aside once and never read again; an unwritable state directory turns the ledger off for this process; an unreadable process table makes the sweep report only; a tree whose entry cannot be written runs, with one warn line per session, and the registry marks it unrecorded. The live mechanisms still cover every tree | `TestLedgerFailureWarnsAndContinues_0087` (a subtest per cause: an unparsable entry, a directory of unparsable entries, an unwritable state directory, an unreadable process table, an unwritable entry; each takes its outcome with one line) | PL45a: an unparsable entry stops the sweep (the rest are left); PL45b: an unwritable entry fails the call |
| R46 | When a tree's ledger entry is written (the half of pass 2's R46 that Q18's preamble decided) | decided with the record~~, if Q13 keeps a ledger~~ (Q18's preamble at pass 2; the leader's pid is known only after the start: ~~`Start` on Linux under B,~~ the `started` line where a supervisor runs, R57) *(record pass 5: Q13 ruled option 1; under C a supervised tree's pid comes from `started`, an unsupervised tree's from `Start`)* | the entry is written after the tree's start, once its leader's pid and start time are known, and before the call waits on the tree; ~~a crash between the two leaves that one tree unrecorded, which its live mechanism still covers~~ *(record pass 5, amended by R86: a first write, with the token and no pid, precedes the start, and this row's write completes it)* | `TestLedgerEntryBeforeWait_0087` (a recording hook: the entry's rename comes after the start, or after the `started` line where a supervisor runs, and before the call's wait on the tree; the entry carries the pid that `Start` or the `started` line gave) | PL46: the entry written after the call's wait returns (the hook shows the wait first) |
| R47 | A ledger written in another pid namespace, or by another user | decided (Q13 option 1, the owner's ruling in R34: "a ledger from another pid namespace" is reported, never signalled) | a ledger whose recorded pid namespace (Linux: the inode of `/proc/self/ns/pid` when it was written) differs from the scanner's, and an entry whose process runs as another user, are reported in the log and never signalled | `TestSweepOtherNamespaceReportOnly_0087` (Linux: an entry recording another namespace: reported, nothing signalled; both Unix: an entry whose leader a fake process table shows under another uid: reported) | PL47: the namespace comparison dropped (the Linux case signals) |
| R81 | The sweep meets a run directory from before a reboot, or from another machine sharing the state directory (record pass 5, the review's M2) | decided (Q13 option 1, the owner's ruling in R34: what cannot be proven is reported, never signalled; facts: Linux's start time is in clock ticks since boot, `/proc/<pid>/stat` field 22, proc(5), so a recorded start time can match a process of a later boot; the init pid namespace's inode is the same on every Linux machine, so R47's comparison does not tell machines apart) | the run directory's name (R60) carries the machine's id and its boot's id beside the owner's pid and start time: Linux `/etc/machine-id` and `/proc/sys/kernel/random/boot_id`, macOS ~~`kern.uuid`~~ *(record pass 6, 2026-12-16: `kern.uuid` identifies the kernel build, not the machine: two Macs on one build share it and a macOS update changes it; fact: on the macOS machine it differs from `IOPlatformUUID`, read with `ioreg -rd1 -c IOPlatformExpertDevice`)* `IOPlatformUUID`, read through `gethostuuid(2)` (declared in `gethostuuid.h`, `int gethostuuid(uuid_t, const struct timespec *)`, `__API_AVAILABLE(macos(10.5))`, in the macOS SDK's `usr/include`; `golang.org/x/sys` v0.49.0, already required, has no wrapper for it, its `syscall_bsd.go` lists `Gethostuuid` under "TODO: wrap", and gives `SYS_GETHOSTUUID` = 142, so gobble calls `syscall.Syscall(unix.SYS_GETHOSTUUID, ...)` with a 16-byte buffer and a timeout `Timespec`, no new dependency) and `kern.bootsessionuuid` (P0 probes each read, and that the `gethostuuid` read equals `ioreg`'s `IOPlatformUUID` and differs from `kern.uuid`). A scanner reads the name first: another machine's directory is skipped, never locked, swept or deleted; this machine's from another boot holds no live process, since a reboot ends every process, so its entries and the directory are deleted with no signal and no line; a name without these ids is one that does not parse (R45). Only a directory of this machine and this boot goes on to R44's lock and R34's proofs | `TestSweepOtherBootOrMachine_0087` (fixture directories read through a fake id reader; record pass 6, 2026-12-16: a case "same kernel UUID, other host UUID", a directory whose name carries this machine's `kern.uuid` and another `IOPlatformUUID`, is skipped as another machine's; fixture directories: one of this machine and another boot, whose recorded leader pid is alive in the test with a matching start time, is deleted, nothing signalled, no line; one of another machine is left untouched, nothing signalled) | PL81a: the boot id not compared (the other-boot case's live process is signalled); PL81b: the machine id not compared (the other machine's directory is swept); PL81c (record pass 6, 2026-12-16): the macOS machine id read from `kern.uuid` rather than `IOPlatformUUID` (the "same kernel UUID, other host UUID" case's directory is swept) |
| R86 | The window between a tree's start and its `started` line: the supervisor SIGKILLed, or gobble crashed, before the tool's pid is known (record pass 5, the review's M7; amends R46) | decided (Q13 option 1, the owner's ruling in R34: the token proves a Linux tree; Q22 option 1, R60: gobble writes every entry) | gobble writes the tree's entry before it starts the supervisor, holding the token, the kind, the title, the session and no pid; it rewrites it whole (R46's rename) with the supervisor's pid and start time once `Start` returns, and with the leader's at the `started` line, before the call waits on the tree (R46). A sweep that meets an entry with no leader pid: Linux finds the tree's processes by its token and proves them as R34 does; macOS skips it while its supervisor is alive with its start time (R60), and otherwise reports it, unprovable, as R34 reports. An unsupervised tree's entry is written the same way, before its `Start` | `TestLedgerEntryBeforeStart_0087` (the recording hook: the first write precedes the supervisor's `Start` and carries the token and no pid; the rewrite follows `started`; Linux: a helper gobble SIGKILLed with its supervisor while a test hook holds the supervisor between the tool's start and its `started` line: the next start's sweep finds the tool by its token, and its held pipe reads end of file) | PL86: the first write skipped, the entry written at `started` as R46 alone says (the Linux case finds no entry and the pipe stays open) |

#### Visibility

| Row | Condition | Status | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- | :--- |
| R48 | The live list of tool runs, and the report at exit (F12) | decided (the owner, 2026-12-10: "New /ps command", Q19 option 2, against the recommended option 1) *(2026-12-18: per 0089's follow-ups, listing minions beside their runs is a follow-up of this row, not part of it)* | a new `/ps` command and an `_gobble/ps` extension method list each live tool run of the session and of its minions (R2): its kind, tool, title, age and state, `running`, `stopping` or `stuck`, and whether it is unsupervised or unrecorded. `_gobble/ps` is an `acpext` method with a typed result, added in an `acpext` change tagged before the root uses it (the tag: R72); `/ps` sent as a prompt meets 0076's R391 during a turn, as `/usage` does, while `_gobble/ps` answers at any time. `/usage` is unchanged. Whether Q19 option 1's exit report is kept is R74. No model call | `TestPsListsRuns_0087` (a root's shell, a minion's shell and a root's MCP server, one `stuck` on a fake clock: `/ps` in chat and `_gobble/ps` over ACP list each with its state); `TestPsResultRoundTrip_0087` (`acpext`: the typed result encodes and decodes) | PL48a: the minion's runs left out (its shell is missing); PL48b: `stuck` shown as `running` |
| R49 | The stuck warning, and whether the model is told (0076's R457, Q217) | decided (the owner, 2026-12-19, Q26: **"Both: abandoned and late reports (Recommended)"**; re-opened earlier in record pass 8 as Q26: the owner's Q20 ruling, "Also tell the model", option 3, stands, but both carriers pass 7 kept, 0076's R419 expiry warning and the report of a run that expired, are gone under 0089-MADR as accepted: its X5 retires R419's claim, so no run expires; a stopped run stays `Stopping` until it ends (T11, T13), and a run past a close's deadline is abandoned (K6, L3); pass 7's text is under "Superseded at record pass 8") | decided parts, unchanged: one warn line names the session, the tool, the title, its age and the time since the cancel (where it goes: R73); `/ps` shows `stuck` (R48); the `<minions>` list, which 0089 keeps (T7, `minionLines`), names a stuck call of a `Stopping` run. **Decided (Q26):** the sentence "its <tool> call `<title>` had not stopped" is written in two reports, and only for a call that is `stuck` by R64: (a) the reconciled report of a run abandoned with such a call, when the reconcile runs in this process (0089 L14); (b) the late report of a `Stopping` run that ended with such a call (0089 T11, T13). 0089's L3 abandonment log line, which names the run by id, also names the stuck call and takes the place of R419's expiry warning (the log only, R73). A run reconciled in a later process (0089 L10) carries no sentence, since the registry that knew the call is gone with the process; a call not `stuck` by R64 adds none | `TestStuckWarningAndReport_0087`, a subtest per leg: `abandoned_reconciled_same_process` (the sentence in the reconciled report), `stopping_late_report` (the sentence in the late report), `abandon_log_names_stuck_call` (L3's line names the call; log only), `restart_reconcile_no_sentence` (L10), `not_stuck_no_sentence` | PL49a: the sentence left out of the abandoned run's reconciled report; PL49b: left out of the late report; PL49c: written after a restart, or for a call not `stuck`; PL49d: the abandonment line without the call |
| R50 | The start-up line for what the sweep killed or found | decided (Q13 option 1 with Q15's ruling, R43) | one start-up line in the log, after the sweep, counting the trees it killed, reported and deleted; none when it found nothing; never in the session | R43's test (the log carries the line with its counts; an empty sweep writes none) | PL50: the line written when nothing was found |

#### Bounds

| Row | Condition | Status | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- | :--- |
| R51 | A cap on the number of live tool runs | out of scope (no run outlives its call until X2's jobs exist: a turn runs its calls one after another, `agent/agent.go:1150-1153`; the minion pools bound sessions, 0089's, superseding 0076's R33 and R85; servers are as many as `mcp.json` names) | no count cap here; X2's record adds one with its jobs (R21) *(record pass 4, the review's M-h: holds at `3e16518`; 0076 P7 runs only `Concurrent` calls together, the `minion` call alone (0076-PLAN P7, step 1), so a session's other tool calls stay one after another; the views phase re-checks it once P7 has landed)* *(record pass 5, the review's footprint: under 0076's pools, a level-1 and a level-2 pool of 4 per root, at most 8 minions at once (0076-MADR R85), a root and its minions run at most 9 sessions at once, each session's calls one after another but the `minion` batch, so at most about 9 command trees and their supervisors per root at once, plus one per stdio server: about 75 MiB private on Linux and 117 MiB on macOS at pass 3's figures; not a cap, so R51 stays out of scope)* | none | none |
| R52 | A run's output | decided (as built: the spill cap, 256 MiB, 0037-MADR D9, `tool/builtin/output.go:21`; a client terminal's 4 MiB limit, `tool/builtin/shell.go:205`) *(rewritten at record pass 5 for C, the review's B3; pass 4's text is under "Superseded at record pass 5")* | unchanged; a supervisor, on Linux and macOS alike, adds no buffering: the tool's descriptors 0, 1 and 2 are those gobble passed as the supervisor's 5, 6 and 7 (R57), so its 1 and 2 are the pipe gobble reads; an unsupervised tree's are its own, as today | `TestSupervisorPassesStreams_0087` (both Unix, on the Linux machine and this macOS machine: a helper tool reports the device and inode of its descriptors 0, 1 and 2; they equal those gobble passed) | PL52: an `io.Copy` relay in the supervisor (the inode differs) |
| R53 | A run's time | decided (as built: 2 min default, `MaxTimeout` 10 min by default, `tool/builtin/shell.go:24`, `tool/builtin/builtin.go:66-71`; an MCP server's timeout, 60 s by default, `mcpclient/config.go:20-22`) | unchanged | `TestCommandTimeout`, `TestDefaultMaxTimeout` (as built); `TestMCPDefaultTimeout_0087` (the constant is 60 s) | PL53a: `defaultTimeout` changed (`TestCommandTimeout` fails); PL53b: `mcpclient.DefaultTimeout` changed (`mcpclient/config.go:21`; `TestMCPDefaultTimeout_0087` fails) |
| R54 | The ladder's graces, and how they reach the supervisor | decided (0005-PLAN F1b decision 3, `killGrace` 3 s; 0018-MADR D17 for MCP, `StopGrace` and `StopTimeout`; the carrier by R57) *(rewritten at record pass 5: its gobble side is built in P1, as R56 says, with a test of its own; pass 4's text is under "Superseded at record pass 5")* | the grace is `KillGrace` (3 s, `internal/proctree`, the pass-5 note) for a command and the server's `StopTimeout` for a server, wherever the ladder runs. gobble's own ladder (P1, R56) takes it as an argument; for a supervised tree gobble passes it as a start argument, and the supervisor uses it for gobble's SIGTERM and for its pipe's end of file alike, and echoes it in its `ready` line | `TestLadderGracePerKind_0087` (P1, on a fake clock: a command's ladder SIGKILLs `KillGrace` after its SIGTERM; a server's, with a `StopTimeout` of its own, that long after); `TestSupervisorGraceFromArgs_0087/shell` and `/mcp` (P3); `TestBashTermBeforeKill` (as built) | PL54b: gobble's ladder given `KillGrace` for a server (P1; the server case SIGKILLs early); PL54: a fixed grace in the supervisor (P3; the `/mcp` echo differs) |
| R55 | The ledger's size, and what happens to an entry at its tree's end | decided with the record~~, if Q13 keeps a ledger~~ *(record pass 5: Q13 ruled option 1)*; the owner, 2026-12-16, on R8's escaper: "Keep the ended entry (Recommended)" *(record pass 6, 2026-12-16)* | one small entry per live tree, ~~removed at its end~~ *(record pass 6, 2026-12-16, the owner: "Keep the ended entry (Recommended)")* removed at its end, except an unsupervised Linux tree's (R71, the fallback path, where no subreaper holds an escaper): that entry is kept past the tree's end and marked ended, by the same atomic write as R46's, and is removed by the next start's sweep after the token scan has run on it (R8, R34), or with the directory when a sweep finds the directory's owner dead and the scan has run on every ended entry; a supervised tree's entry, and any entry on macOS (where no escaper can be found, R8), is removed at the tree's end as before. Cost: one entry per unsupervised Linux tree stays until its owner's directory is swept, so a long-lived gobble that runs many fallback-path commands keeps that many small files; a dead gobble's directory is removed once its entries are swept | `TestLedgerEntryRemovedAtEnd_0087` (after a supervised tree's end, or a macOS tree's, its entry is gone; after a sweep of a dead owner's directory with no live tree the directory is gone); `TestEndedUnsupervisedEntryFindsEscaper_0087` (R8's: Linux, an unsupervised tree's entry is on disk, marked ended, after its end, and gone only after the next start's sweep has scanned it) | PL55: the entry's removal at the tree's end skipped for a supervised tree; PL8c and PL8d (R8's): the unsupervised Linux entry removed at its end, or before the sweep's scan |

#### The supervisor's contract (applies wherever a supervisor runs: macOS under B, every Unix under C)

*(Record pass 4: every Unix; Q0 is ruled C. R70 to R75, added at pass 4, follow R69.)* *(Record pass 5: R76 to R80, R85, R89 and R90 follow R75; R82 to R84 are under "Each OS", R81 and R86 under the start-up scan, R87 and R88 under the stop points.)*

| Row | Condition | Status | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- | :--- |
| R57 | The protocol between gobble and its supervisor, and the supervisor's own streams (the review's M1 and blocker 2) | decided (facts: R16's; Q10 must tell the supervisor's end from the tool's, which an exit code alone cannot; a status coded 128+n cannot be told from an exit of 128+n, and would change `ExitCode()`'s -1 for a signal) *(record pass 4: Q0 ruled C, so this row applies on Linux too; its tests run on the Linux machine and this macOS machine)* | descriptor 3, a pipe from gobble, read only for end of file; descriptor 4, a pipe to gobble, carrying lines: `ready <protocol> <build id> <grace>` before the tool starts, `started <pid> <start time>`, `warn <text>`, and `exit <raw wait status>` last. Descriptors 5, 6 and 7 are the tool's 0, 1 and 2. The tool's argv is everything after the first `--` that follows the supervisor's own arguments, passed verbatim (a `--` among the tool's arguments stays the tool's); its environment is the supervisor's own, which gobble builds as it builds a tool's today (the session markers, Q13's token), less the dispatch sentinel (R69); its working directory is the supervisor's own, which gobble sets through `cmd.Dir` to the tool's directory, so no path travels in a line. The supervisor's own stdin and stdout are the null device and its stderr is a third pipe gobble copies to its log, so a supervisor's panic, a runtime message or an older binary's usage error never reaches the tool's output. A supervisor that ends with no `exit` line, or writes a line that does not parse, has failed: gobble ends it by R58 and takes Q10's path. The tool's own group, not the supervisor's (0246's shape), lets the supervisor SIGKILL the tool's group and still report *(record pass 5: an end before `ready` is R17's failed start, R90; the `stuck` line is R84's; the build id is R80's)* | `TestSupervisorProtocol_0087` (both sides: the lines in order; a missing `exit` line and a malformed line each take Q10's path; the supervisor's stderr text is in gobble's log, not the tool's output); `TestSupervisorPassesArgvEnvDir_0087` (a helper tool given the arguments `a`, `--` and `b c` reports its argv, its working directory and its environment: each equals what gobble asked for, less the sentinel) | PL57a: the `exit` line dropped (gobble reports a status the tool did not give); PL57b: the supervisor's stderr given to the tool (a panic text in the output); PL57c: the tool's argv split at the last `--` (the helper reports `b c` alone) |
| R58 | The supervisor hangs, is stopped, or ignores gobble's SIGTERM (the review's M2 and blocker 3) | decided (the driver "every wait after a cancel has a bound"; fact: `WaitDelay` does not start before the exit, `os/exec/exec.go:289-314`; R39's discipline; `waitDelay`, `tool/builtin/shell.go:28-30`) *(record pass 4: Q0 ruled C, so this row applies on Linux too; its tests run on the Linux machine and this macOS machine)* | ~~if the supervisor has not exited `waitDelay` after the grace it was given ended~~ *(2026-12-21, the owner, on acp-go-sdk2 0064's review B6, D5: "R58 waits grace + 2×WaitDelay (Recommended)")* if the supervisor has not exited `2 × WaitDelay` after the grace it was given ended (with the SDK's `WaitDelay` of 2 s, grace + 4 s from gobble's SIGTERM), gobble SIGKILLs it through R39's discipline, and Q10's path takes the tree. *(Driver added 2026-12-21: acp-go-sdk2 `0064-MADR-export-the-process-tree-and-supervisor.md` (acp-go-sdk2) row X11b: the supervisor writes `stuck` by grace + `WaitDelay` + one listing after it receives the end; the second `WaitDelay` is the margin for the signal's delivery and the listing, so R84's disarm is reachable.)* | `TestStubbornSupervisorKilled_0087` (a fake supervisor that ignores SIGTERM, on a fake clock: gobble's SIGTERM, then the clock past the bound, then SIGKILL, then Q10's path, in that order) *(2026-12-21, D5: the fake clock passes `grace + 2 × WaitDelay`; a new case: a supervisor that writes `stuck` at `grace + WaitDelay` is disarmed (R84) and not SIGKILLed)* | PL58: no SIGKILL (after the clock passes the bound the fake supervisor is still alive); PL58b *(2026-12-21, D5)*: the bound left at `grace + WaitDelay` (the new case's supervisor is SIGKILLed before its `stuck` line) |
| R59 | Which binary runs the supervisor, and how it is dispatched: SDK embedders of the public `tool/builtin` and `mcpclient` ("Stability: beta", `tool/builtin/doc.go:2`, `mcpclient/doc.go:4`), test binaries, an older gobble on disk, and dispatch before `cli.Main` (the review's M3 and blocker 4) | decided (the owner, 2026-12-10: Q21 option 1, in the owner's words: "option 1, optimized. find ways to align with our platform and sdk idioms and standards/best practices. find ways to improve resource efficiency and better harden the implementation. do extra research, i want this built right the first time, even if it involves changes to the sdk."; 2026-12-16, which sdk: "acp-go-sdk2 (Recommended)"; the review's M-f answered) | a host opt-in hook in the repository's `ServeStdioIfAsked` shape (`mcpclient/mcptest/mcptest.go:267-281`): an exported `IfAsked()` that the host's `main` calls first, before `term.PrepareConsole` and `cli.Main` (`cmd/gobble/main.go:13-21`), which dispatches on an environment sentinel and returns at once without it; the supervisor's argv carries one unknown flag first, so a binary that ignores the sentinel refuses it at Kong's parse (P0 probes it), its error in gobble's log (R57), and R17's fallback runs; trees are supervised only once the process has called the hook, otherwise unsupervised (R71); each test package that runs tools calls it from `TestMain`. Which package holds the hook, and how much of the supervisor and the ladder is acp-go-sdk2's exported API, is R75's: Q21 option 1 as written puts the hook in a new beta `tool/supervise`, its code in `internal/proctree`. "Optimized": R70, R71 and "Q21 research, record pass 4" *(record pass 5: R75 is decided: the hook is acp-go-sdk2's export, called first from `cmd/gobble/main.go` with gobble's parameters, and no `tool/supervise` is made; the hook refuses the sentinel without its descriptors, R89; R70's cuts are R77 to R79)* | `TestSupervisorDispatch_0087` (with the sentinel the hook serves and exits; without it, it returns at once; a binary that ignores the sentinel, given the supervisor's argv, exits with Kong's usage error in gobble's log and no `ready` line, and the tool runs unsupervised); `TestUnhookedHostRunsUnsupervised_0087` | PL59a: the hook called after `cli.Main`'s setup (the supervisor installs gobble's signal handling and opens its log; the order test fails); PL59b: the unknown flag dropped (the default command takes the words as a prompt and the fake provider records a model call) |
| R60 | Ledger entries once gobble is dead, the run directory's naming, and a scanner against an owner that has made its directory but not locked it (the review's M4) | decided (the owner, 2026-12-10: "gobble writes all (Recommended)", Q22 option 1) | Q22 option 1 as written, on both Unix under C: gobble writes every entry and the supervisor no file; the run directory is made at the first tree under a temporary name, locked (R44), then renamed into `runs/` under the owner's pid and start time; a scanner skips a directory whose lock is held, and in a dead owner's directory skips an entry whose supervisor is alive with its recorded start time, deletes with no line an entry proven gone, signals a proven group, reports only the unprovable, and removes the directory once empty *(record pass 5: the name also carries the machine's and the boot's ids, read first, R81; an entry's first write precedes the start, R86)* | `TestRunDirectoryLockedBeforeRename_0087` (the hook shows the lock before the rename; `gobble --version` leaves no directory); `TestScannerSkipsEntryUnderLiveSupervisor_0087` (a dead owner's entry whose supervisor is alive with its start time is skipped; after it exits, the entry is swept) | PL60a: rename before lock (the hook order fails); PL60b: the live supervisor's entry signalled |
| R61 | Signals to the supervisor other than gobble's SIGTERM, and its name (the review's M5) | decided (the owner's ruling: orphans are identified and cleaned up, so no signal may end the supervisor alone when it can run the ladder; POSIX: an ignored disposition survives exec, so ignoring a signal changes the tool); applies on Linux too, Q0 ruled C; rewritten at record pass 4 for C; pass 3's text is under "Superseded at record pass 4" | the supervisor takes SIGTERM, SIGINT and SIGHUP with `signal.Notify`, installed before the tool starts, and runs the ladder on each *(2026-12-21, the owner, D4: "Catch all, dump, ladder (Recommended)"; acp-go-sdk2 0064 row L5)*: it also notifies SIGQUIT, SIGABRT, SIGSYS, SIGTRAP, SIGILL and, on Linux, SIGSTKFLT; each, sent with `kill`, writes every goroutine's stack to fd 2 (gobble's log), runs the ladder, writes `stuck` and `exit` as usual, and exits 2 once the survivors are gone; it never calls `signal.Ignore`, so the tool's dispositions are a direct child's. Its name is `gobble`: on macOS the hard link Q9 option 1 makes is named so, and `killall gobble` matches the executed file's name (`p_comm`), not argv[0]; on Linux the supervisor executes `/proc/self/exe` (R17), whose name the kernel would give as `exe` (P0 probes it), ~~so it sets its name to `gobble` with `prctl(PR_SET_NAME)` at its dispatch~~ *(2026-12-21, acp-go-sdk2 0064's review m13)* so it writes `gobble` to `/proc/self/comm`, which names the thread-group leader whatever thread runs it (`0064-MADR-export-the-process-tree-and-supervisor.md` (acp-go-sdk2) row X15). `killall gobble` then reaches the supervisors on both, and they end their trees by the ladder; `killall -9 gobble` kills them with no ladder, and their trees are Q13's residue | `TestSupervisorSignals_0087` (both Unix: SIGTERM, SIGINT and SIGHUP to the supervisor: each time the tool's recording hook shows SIGTERM before SIGKILL; a helper tool reports SIGINT, SIGTERM and SIGHUP not ignored; darwin: the supervisor's `p_comm`, read through `kern.proc.pid`, is `gobble`; Linux: its `/proc/<pid>/comm` reads `gobble`) *(2026-12-21, D4: a case per signal of the new set sent with `kill`: the log holds a goroutine dump, the tool's hook shows SIGTERM before SIGKILL, `stuck` and `exit` are written, and the supervisor exits 2; the SDK's `TestSupervisorFatalSignals` carries the same legs)* | PL61a: `signal.Ignore(SIGINT)` in the supervisor (the tool reports SIGINT ignored); PL61b: SIGTERM only (the SIGHUP case ends the supervisor alone); PL61c: the hard link named `gobble-supervisor` (the `p_comm` case fails); PL61d: ~~the Linux name not set~~ *(2026-12-21, m13: wording follows)* `/proc/self/comm` not written (`comm` reads `exe`) |
| R62 | A stopped member at the ladder (SIGSTOP, SIGTSTP, SIGTTIN; a `/dev/tty` reader under Q3 option 2) (the review's M6) | decided (0005-PLAN F1b decision 3: the grace is for a member's cleanup; POSIX: a stopped process acts on SIGTERM only once continued) *(rewritten at record pass 5 for C, the review's B3; pass 4's text is under "Superseded at record pass 5")* | the ladder sends SIGTERM, then SIGCONT, to the group before the grace, as grok-build sends SIGHUP and SIGCONT; one ladder, wherever it runs: the supervisor on Linux and macOS, gobble for an unsupervised tree (R71) and, until the supervisor phase, for every Unix tree (R56) | `TestLadderContinuesStoppedMember_0087` (both Unix: a member SIGSTOPped, with a SIGTERM handler that writes a line to a held pipe: the line arrives before the SIGKILL in the recording hook; in P1 with gobble's ladder, from P3 with the export's, R76) | PL62: no SIGCONT (the line never arrives; the hook shows SIGKILL first) |
| R63 | A subreaper's reaping, under Q0's option C, whose Linux supervisor is a subreaper (the review's M7; at pass 2 under Q5 option 2, folded into C at record pass 3) | decided (R40: a reap must follow the leader's last group signal), and built: the owner ruled C (2026-12-10: "C: supervisor everywhere"); rewritten at record pass 4 for C; pass 3's text is under "Superseded at record pass 4" | the Linux supervisor sets `PR_SET_CHILD_SUBREAPER` before it starts the tool; at the tree's end, after the ladder, it SIGKILLs its adopted children; they are listed (`/proc/self/task/*/children`) and each reaped by its own pid; never `wait4(-1)` or `waitid(P_ALL, …)`, which can reap the leader first *(record pass 5: reaping while the tree runs, and the end's repeated listing, are R85's)* | `TestSubreaperNeverReapsLeaderEarly_0087` (Linux: an escaper that double-forks and clears its environment is adopted, killed and reaped by pid, and the recording hook shows the leader's reap after its last group signal) | PL63: `wait4(-1)` |
| R64 | When a run is `stuck`, against its kind's own bound (the review's M9) | decided (the refined definition of stuck, Terms; the owner's ruling asks that stuck runs be *identified*, so the earliest correct time is the kind's own bound, and a single largest threshold would name a real stuck shell later for no gain) *(rewritten at record pass 5: R58's term applies only where a supervisor runs, and P2, which builds this row, comes before the supervisor; pass 4's text is under "Superseded at record pass 5")* | a run is `stuck` once its kind's own stop bound after the cancel has passed, with one `WaitDelay` more as the margin. The bounds: a command laddered by gobble (an unsupervised tree, and every tree before the supervisor phase), its grace plus the pipes' `WaitDelay`; a supervised command, its grace plus R58's ~~`WaitDelay`~~ *(2026-12-21, R58 amended, D5)* `2 × WaitDelay` plus the pipes' `WaitDelay`; a client terminal, Q6's bounds summed; an MCP call, Q7's bound plus the server's `StopGrace` and `StopTimeout`; a kind with no bound of its own, a file tool, `KillGrace`. A run whose ladder reported a process that did not exit after SIGKILL (R84) is `stuck` from that report | `TestStuckThresholdPerKind_0087` (on a fake clock, per kind: just before its threshold the run is `stopping`; just after, `stuck`; P2 for every kind with gobble's ladder, P3 adds `/supervised_shell`; and a run with R84's report reads `stuck` at once; *2026-12-21, D5: the `/supervised_shell` case moves by one `WaitDelay`*) | PL64: one threshold, `KillGrace` plus `WaitDelay`, for every kind (the client terminal case reads `stuck` inside its bound) |
| R65 | The descriptors the supervisor inherits (the review's smaller issue "fd 3") | decided (fact: the fork clears close-on-exec when it places `ExtraFiles`, `syscall/exec_libc2.go:238-248`, `syscall/exec_linux.go:604-614`) *(record pass 4: Q0 ruled C, so this row applies on Linux too; its tests run on the Linux machine and this macOS machine)* | the supervisor marks descriptors 3 and up close-on-exec before it starts the tool; the tool receives only 0, 1 and 2. Once the tool has started, the supervisor closes its own copies of descriptors 5, 6 and 7, so the tool's streams end when the tool's tree lets them go, not when the supervisor exits | `TestToolInheritsNoSupervisorPipe_0087` (a helper tool lists its open descriptors: 0, 1 and 2 only); `TestSupervisorClosesToolStdio_0087` (a test hook holds the supervisor after the tool's exit, before its `exit` line: gobble's read of the tool's stdout returns end of file while the supervisor is held) | PL65a: no mark (descriptor 4 is open in the tool, and gobble's read of it does not end while the tool's child holds it); PL65b: the supervisor keeps descriptors 5 to 7 open (the stdout read does not end while the supervisor is held, and the test fails at `go test`'s timeout) |
| R66 | A `NOTE_EXIT` attach on darwin that meets a child that has already exited (the review's smaller issue "kqueue ESRCH"; corrected at record pass 3) | decided (probe, record pass 3: an attach on a child confirmed a zombie, `ps -o stat=` `Z` and `p_stat` 5, returns an `EV_ERROR` event with data `ESRCH`, five trials of five, as an attach on a reaped pid does; an attach on a live child fires at its exit. Pass 2's "fires at once on an exited, unreaped child" attached before the child had exited; the owner, 2026-12-10: "Exit, silently (Recommended)", which kept this outcome, quoted at record pass 5) | the supervisor and gobble attach only to their own children, before they reap them, and nothing else can reap a child; so an `ESRCH` there means the child has already exited and is a zombie. It is read as the exit, silently: no warn line. The end then takes the path of any exit of that child: for a tool's leader, the zombie leader still holds the group id, so the group's ladder runs as Q4 rules before `cmd.Wait` reaps (R40); for gobble's supervisor, R57's `exit` line, or Q10's path without it | `TestNoteExitAttach_0087` (darwin: a child confirmed a zombie by its `p_stat` before the attach reports exited, with no error and no warn line in the log; a live child reports exited at its exit; in the zombie case the recording hook shows the group signals before the reap) | PL66a: the `EV_ERROR` event read as a wait failure (the zombie case returns an error); PL66b: a warn line written for `ESRCH` (the zombie case's log holds it) |
| R67 | Whether live members remain in a group (the review's Q4 finding) | decided (probes: on Linux `kill(-pgid, 0)` succeeds while only the zombie leader is left; on macOS it fails with `EPERM`; listing works on both) | the ladder lists the group's members (`/proc` on Linux; `kern.proc.pgrp` on darwin) and drops zombies (state `Z`; `p_stat` 5) *(2026-12-22, record pass 9, R93: a member counts until every one of its threads has exited: Linux state `Z` or `X` **and** `num_threads`, stat field 20, 1 or less, from the same read; darwin `p_stat` 5 unchanged. A Linux `Z` alone is the main thread's state, not the process's: CI run 51222947904; a probe, 324 of 400 and 326 of 400 with 4 and 16 threads. The facts this row's probes gave stand; the listing's predicate is R93's)*; none left means the group is empty, with no further wait and no SIGKILL; on macOS an `EPERM` from a group signal whose listing shows only zombies is success *(record pass 5: a listing that fails is R82's)* | `TestLadderSeesZombieOnlyGroupAsEmpty_0087` (both Unix hosts: a leader exited and held unreaped, no other member; the recording hook shows no grace wait and no SIGKILL) | PL67: `kill(-pgid, 0)` as the test (Linux: the hook shows the grace and a SIGKILL) |
| R69 | The dispatch sentinel in the tool's environment, and a `gobble` the tool runs (added at record pass 3, from pass 2's delta) | decided with the record, wherever the supervisor is dispatched by an environment sentinel (Q21 option 1) (fact: the tool's environment is the supervisor's own, R57; a tool may run `gobble`, whose nested tools carry their own markers, Q13 option 1) *(record pass 4: Q0 ruled C, so this row applies on Linux too; its tests run on the Linux machine and this macOS machine)* | the supervisor removes the sentinel from its environment before it starts the tool, so neither the tool nor a `gobble` it runs sees it, and a nested `gobble` runs its own command, never supervisor mode with no descriptors 3 and 4 | `TestSupervisorStripsSentinel_0087` (a helper tool reports the sentinel absent from its environment; a helper `gobble --version` started by the tool prints its version, not a supervisor's protocol failure) | PL69: the sentinel left in the tool's environment (the helper reports it present, and the nested `gobble` enters supervisor mode) |
| R70 | The supervisor's own cost per live tree, measured (record pass 4, Q21's "improve resource efficiency"; narrowed at record pass 5) | decided (the owner's Q21 words, R59; the owner, 2026-12-16: "Narrow R70, keep R71, fix R8 (Recommended)": P0 measures, and each cut is its own row with a test and a plant, decided on the numbers (R77 to R79); fact: the gap between the minimal and the gobble-sized builds is package initialisation, Probes; `GODEBUG=inittrace=1` reports each package's initialisation time and allocation) *(rewritten at record pass 5; pass 4's text is under "Superseded at record pass 5")* | P0 measures, on the Linux machine and this macOS machine, by Probes' method (40 runs after one warm-up): the gobble-sized supervisor's private memory and start overhead at P0's base; the same with each cut alone, `GOMAXPROCS` 1 (R77) and one `debug.FreeOSMemory` (R78); and `GODEBUG=inittrace=1 gobble --version`, listing each package's initialisation time and allocation, gobble's own marked (R79). P3 measures the built supervisor again, with the cuts taken. Both are recorded in the PLAN's execution record; no saving is claimed before then | `TestSupervisorCost_0087` (build tag `probe`, both Unix, P3: starts the built supervisor as Probes did and writes the median and p90 of its private memory and start overhead; it asserts that private memory is above zero and below the resident size, so a reading of the wrong figure fails) | PL70: the probe reads the resident size as private memory (the below-resident assertion fails) |
| R71 | An unsupervised Unix tree: a host that did not call the hook (an SDK host, a test binary without it), a supervisor that failed to start or reported another build id (R17) (record pass 4, the review's M-a) | decided (the owner, 2026-12-16: "Narrow R70, keep R71, fix R8 (Recommended)", which keeps this row; the owner's Q21 words "align with our platform and sdk idioms" and "better harden", R59; the fleet's idiom, acp-go-sdk2's `0029-MADR-unix-client-death-pdeathsig.md`: `Pdeathsig` SIGKILL on Linux, the child started from a goroutine locked to its thread until it is reaped; fact: a blocked wait already holds one OS thread per child, `os/pidfd_linux.go:108`, `os/exec_unix.go:63-64`, so the lock costs no thread more) *(rewritten at record pass 5; pass 4's text is under "Superseded at record pass 5")* *(2026-12-21, D2, the owner: "Return when End returns (Recommended)": a Linux `Pdeathsig` acts on the leader only, so the lock buys nothing after the leader's exit)* | gobble is the tree's ladder runner (R7, R40, R62, R67); the tool starts with `Setsid` (R6) and, on Linux, `Pdeathsig: SIGKILL`, ~~from a goroutine locked to its OS thread that then waits on the tool and unlocks only after the reap~~ *(2026-12-21, D2, acp-go-sdk2 `0064-MADR-export-the-process-tree-and-supervisor.md` (acp-go-sdk2) row U71b)* through `proctree.StartLocked(cmd, opts...) (*Tree, error)`, which locks a goroutine of its own to its thread from before the start until the leader has exited, then unlocks; the call returns when `End` returns, and with a survivor of SIGKILL the reap goes on off the call (R84); no token scan runs at its end: a Linux escaper of it is found only by a later start's sweep, after a crash or after a normal end, through the ended entry R55 keeps (record pass 6, 2026-12-16, R8) ~~and runs on after a normal end (R8)~~; the registry marks it unsupervised and `/ps` shows it (R48). A crash leaves a macOS tree, and a Linux tree's members, to the sweep (R34). A supervisor is started with no `Pdeathsig` and starts its tool with none (R3) | `TestUnsupervisedTreeShape_0087` (Linux: a helper tool reads `PR_GET_PDEATHSIG` as SIGKILL; both Unix: its parent is gobble and it leads its own session); `TestPdeathsigStartSurvivesThreadExit_0087` (Linux: the start called from a goroutine locked to its thread that then returns; the tool lives until its stop, acp-go-sdk2's D14 case); `TestPdeathsigEndsLeader_0087` (Linux: a helper gobble SIGKILLed; the unsupervised leader's held pipe reads end of file) *(2026-12-21, D2: `TestPdeathsigStartSurvivesThreadExit_0087` is unchanged; PL71b's wording is unchanged, the SDK carries it)*; `TestSupervisorHasNoPdeathsig_0087` (Linux: the supervisor's and its tool's `PR_GET_PDEATHSIG` read 0) | PL71a (pass 3's PL3a): `Pdeathsig` dropped; PL71b (pass 3's PL3c): the start made on the caller's goroutine, unlocked (the thread-exit case kills the tool); PL71c: `Pdeathsig` set on the supervisor (`TestSupervisorHasNoPdeathsig_0087` fails, and R33's grandchild pipe never reads end of file) |
| R72 | What `/ps` lists beyond today's kinds, and the `acpext` tag it needs (record pass 4, the review's M-d) | decided (R21: X2's jobs are one more `Kind`; 0076-PLAN's follow-up "One `/ps`-style listing for background bash jobs and minions" is a later record's; 0005-MADR lists `/ps` with X2's background jobs, [0005-MADR](0005-MADR-v1-feature-scope.md):130; the tag rule of 0086-MADR D21: "They ship in the next minor tag, `acpext/v0.8.0` unless another record takes that tag first", [0086-MADR](0086-MADR-live-prompt-queue-for-everything-that-asks-the-user.md):251 *(`:251` at `3e16518`; `:255` in the tree while 0086's own record pass is uncommitted, record pass 5)* *(2026-12-16, P0 pass 1: the citation moves from `:251` to `:255`; at `ab46c97`, committed, `:255` holds the sentence "They ship in the next minor tag, `acpext/v0.8.0` unless another record takes that tag first"; `:251` is now the `agentCapabilities._meta.gobble.promptQueue` line)*) | `/ps` lists every run the registry holds, of every `Kind`, so X2's jobs appear once X2's record adds their `Kind`, with no change here; minions themselves are not listed, which stays 0076's follow-up. 0005-MADR's `/ps` is this command, which X2 extends. The `acpext` change takes the next free minor tag when the views phase cuts it: `acpext/v0.8.0` if 0086 P1 has not taken it, otherwise the next | `TestPsListsEveryKind_0087` (a fake run of a `Kind` "background" registered: listed with its state) | PL72: the listing filtered to the three known kinds |
| R73 | Where 0087's warn lines other than the sweep's go: Q9's (R17), Q10's (R18), Q14's (R41, R83), Q17's (R45), Q20's stuck line (R49), R57's and R58's supervisor failures, and the lines record pass 5 adds (R80, R81, R82, R84, R85, R86, R90) (record pass 4, the review's M-c) | decided (the owner, 2026-12-16: "Log only; /ps shows state (Recommended)", Q23 option 1) *(open at record pass 4, Q23; decided at record pass 5; the open row is under "Superseded at record pass 5")* | every such line goes to gobble's log only (`logs/gobble.log` under the state directory, `internal/cli/main.go:516`), never to the session or the terminal; `/ps` shows each run's state, `running`, `stopping` or `stuck`, and whether it is unsupervised or unrecorded (R48); Q20's sentence still reaches the parent's model (R49), as a report's text, not a line. The carrier is the run's scope handle: R24's `Scope` interface in `tool` declares one more method, `Log(msg string, args ...any)`, which writes through the `*slog.Logger` that `internal/cli` gives the table, gobble's log; a nil scope drops the line, as a nil field registers nothing. Before P2 builds the table there is no carrier: P1's ladder returns what it could not do (R41's and R83's unsignalled members, R82's failed listing, R84's survivors) as a value its caller's test reads, and from P2 the caller writes it as this row says | `TestWarnLinesLogOnly_0087` (a subtest per line source, each in the phase that builds it: the line is in the log, in no session update and not on the terminal, in chat, print mode and `acp`; `/ps` shows the state the line marks) | PL73: a line sent to the session as well (the session check fails) |
| R74 | The exit report, one line per live tree at the exit set's start, which was Q19 option 1's second half and which Q19 option 2, ruled, does not name (record pass 4, the review's M-d) | decided (the owner, 2026-12-16: "Keep it, log only (Recommended)", Q24 option 1) *(open at record pass 4, Q24; decided at record pass 5; the open row is under "Superseded at record pass 5")* | kept, in the log only: at the exit set's start (R31), after the table latches (R87), one log line per live tree, its kind, its title and its leader's pid; none when no tree is live; never on the terminal or in a session | `TestExitReportLogOnly_0087` (a helper gobble with a live tree gets one shutdown signal: the log holds the tree's line, with its kind, title and pid, before the exit set's wait, and nothing reaches its standard error; a helper with no tree writes none) | PL74: the report written to standard error as well (the terminal check fails) |
| R75 | What acp-go-sdk2 exports beyond the Windows tree start R5 needs, and so where the hook, the ladder and the supervisor live (record pass 4: Q2's ruling and Q21's "changes to the sdk", answered "acp-go-sdk2") | decided (the owner, 2026-12-16: "Tree start, ladder, supervisor (Recommended)", Q25 option 1, re-confirming the owner's Q2 ruling of 2026-12-10, "Export from acp-go-sdk2 (Recommended)": the question stated that the Q2 prompt had marked the export "(Recommended)" where this record recommended the port of about 80 lines, and offered "No export: port ~80 lines"; the owner kept the export) *(open at record pass 4, Q25; decided at record pass 5; the open row is under "Superseded at record pass 5")* | Q25 option 1: one exported acp-go-sdk2 package holds the tree start (the group or session; `Pdeathsig` with the locked start; the Windows suspended start, job and resume, with an option for a job with no breakaway, R4, R5), the ladder (wait without reaping, darwin's `ESRCH` read as the exit; the group listed with zombies dropped; *(2026-12-22, R93: a zombie being a process whose threads have all exited; 0064 L37)* SIGTERM and SIGCONT, the grace on the caller's clock, SIGKILL; the per-member fallbacks; the report of what it could not do), and the supervisor (the hook, its protocol on both sides, its loop, the Linux subreaper and name). gobble keeps the registry, the ledger and sweep, the views, the bounds at their sources (R9, R11, R15), the run directory and its link, and its `main`'s call. The host passes what is gobble's: the process name `gobble` (R61), the executable the supervisor runs (`/proc/self/exe` on Linux, the run directory's link on macOS; R17, R80), the build id it compares (R80), the leading argument a binary that ignores the sentinel refuses (Kong's unknown flag, R59), and the graces (R54). No `tool/supervise` package is made: Q21 option 1's hook is the export's, called first from `cmd/gobble/main.go`. Before 0087's P3: an acp-go-sdk2 record reversing its `0041-MADR-close-the-gaps-the-consumers-wait-on.md` "Not chosen" and its `0029-MADR-unix-client-death-pdeathsig.md` passage on a supervising process, carrying what R76 asks of it, and the owner's tag. Nothing here relies on magic-cli-remote's S30 (Q25's note) | `TestTreeLadderSupervisorFromSDK_0087` (`internal/archtest`, P3: `cmd/gobble/main.go`'s first statement calls the export's hook, with the name `gobble`; no gobble package declares a supervisor loop or the protocol; `tool/builtin` and `mcpclient` start trees only through the export) | PL75: a gobble-local supervisor loop kept in `internal/proctree` and dispatched from `cmd/gobble/main.go` (the guard fails) |
| R76 | The move of P1's ladder into acp-go-sdk2's export at P3, with its tests and plants (record pass 5, the review's B2 and R76) | decided (the owner, 2026-12-16, Q25 option 1, R75, whose text says "P1's ladder, built first in gobble's `internal/proctree`, moves there with its tests"; R56's order: P1 is built before the export exists) | at P3, with `go.mod` moved to the tag R75's record cuts, gobble deletes its ladder from `internal/proctree`, keeping `KillGrace`, `WaitDelay` and, ~~until P6,~~ *(record pass 8: no longer; P6 is merged into P3, so the Windows start moves to the export in P3 as well)* its Windows start, and calls the export's; the export offers the recording hook P1's tests use, as a test seam, as its `AttachDelay` is one (R5). Tests and plants follow the code they change. A plant that changes code which now lives in the export (P1's ladder plants: PL39a, PL39b, PL40, PL41, PL54b, PL62, PL66a, PL66b, PL67, PL82, PL83a, PL83b, PL84a; *(2026-12-21, acp-go-sdk2 0064 record pass 3)* and PL18a, PL18b (D3), PL91 and PL92 (D1); and every P3 plant of the supervisor's or the tree start's code) moves to acp-go-sdk2's record, with a test there that catches it, carrying the row's test name or mapped to it in that record; that record's PLAN runs each on its own scratch clone, on the Linux machine and this macOS machine, and this record's row cites it there, as R28 cites 0076's. A plant of gobble's own code stays gobble's. gobble's own test of each row stays, run again at P3 against the export as a guard of the integration. No `replace` directive and no `go.work` reaches the export from gobble, in the tree or in a plant run. P3 lists each plant's home by this rule in its execution record before any P3 code, and starts only once acp-go-sdk2's execution record shows each moved test green and each moved plant caught at the tag gobble requires *(2026-12-18: 0064-PLAN carries these plants; see the pass 7 note.)* *(2026-12-19, record pass 8: the owner ruled that 0064's exported tree adopts gobble's API, `Attach(*os.Process)`, `Watch` and `End(grace) Report`, with acp-go-sdk2's own `agentproc` and `clienthost` moved onto it, so gobble's call sites and its P1 tests meet the export under the names they use today; see "Record pass 8, 2026-12-19".)* | `TestLadderMovedToSDK_0087` (`internal/archtest`, P3: `internal/proctree` declares none of the ladder's functions *(2026-12-21: and no group ladder, R18 being served by `EndGroup`)*; `tool/builtin` and `mcpclient` reach the ladder only through the export); P1's gobble tests of R7, R13, R15, R26 and R27 run again, unchanged, against the export | PL76: P1's ladder kept in `internal/proctree` and called by `tool/builtin/shell.go`'s stop (the guard fails) |
| R77 | `GOMAXPROCS` 1 in the supervisor (record pass 5: a cut of R70) | decided (the owner, 2026-12-16: "Narrow R70, keep R71, fix R8 (Recommended)": each cut its own row, decided on the numbers) *(2026-12-16, P0 pass 1, **not taken**, on the gobble-sized supervisor, 40 runs, each cut alone, baseline spreads macOS 5.32 ms and 1024 KiB, Linux 8.22 ms and 914 KiB: macOS +0.75 ms (slower), 0 KiB; Linux -0.31 ms, -206 KiB; neither by more than the spread on either machine. Its test and plant are not written; the figures are in the PLAN's execution record, entry "1. P0, pass 1".)* | taken only if P0's measurement of this cut alone (R70) lowers the gobble-sized supervisor's median private memory or median start overhead, on the Linux machine or this macOS machine, by more than the baseline's spread there (its p90 less its median, from the same 40 runs); then the supervisor sets `GOMAXPROCS` to 1 at its dispatch, before it starts the tool. Otherwise it is not built: the figures and "not taken" go in the PLAN's execution record and a dated note on this row, and its test and plant are not written | `TestSupervisorGOMAXPROCSOne_0087` (both Unix: a test hook in the supervisor writes its `GOMAXPROCS` to its stderr, which gobble logs (R57): 1) | PL77: the call dropped (the log reads the machine's CPU count) |
| R78 | The supervisor's heap returned to the system once (record pass 5: a cut of R70) | decided (as R77) *(2026-12-16, P0 pass 1, **not taken**, same runs and spreads as R77: macOS +1.41 ms (slower), +1024 KiB (larger); Linux +0.49 ms (slower), -796 KiB, not past the 914 KiB spread, and the Linux private-memory spread with this cut is 1254 KiB, so within noise. Its test and plant are not written.)* | taken only on R77's rule, measured for this cut alone; then the supervisor calls `debug.FreeOSMemory` once at its dispatch, before it starts the tool. Not taken: as R77 | `TestSupervisorReturnsHeap_0087` (both Unix: the test hook writes whether the call ran before the tool's start: yes) | PL78: the call dropped (the log reads no) |
| R79 | gobble's own package initialisers made lazy (record pass 5: a cut of R70) | decided (as R77) *(2026-12-16, P0 pass 1, **not taken**: `GODEBUG=inittrace=1 gobble --version`, gobble's own initialisers sum to macOS 1.329 ms, 610.0 KiB (spreads 5.32 ms, 1024 KiB) and Linux 2.262 ms, 570.3 KiB (spreads 8.22 ms, 914 KiB), under every spread. Its test and plant are not written. Reported, not changed, as this row says of another module's initialisers: `github.com/mattn/go-runewidth`'s initialiser takes 24 ms on macOS and 31 ms on Linux of the gobble-sized supervisor's start, and is not in gobble's module.)* | taken, package by package, only for an initialiser in gobble's own module to which P0's `GODEBUG=inittrace=1` listing (R70) attributes time or allocation, and only if those initialisers' summed time, or their summed allocation, the most their move can save, passes R77's rule; then each moves its work from `init` and package-level variables to first use (`sync.OnceValue`), which also shortens every gobble start. Another module's initialisers are reported, not changed. Not taken: as R77 | `TestLazyInit_0087` (the test binary re-executed with `GODEBUG=inittrace=1`: each package the execution record lists as made lazy reports no allocation at its initialisation) | PL79: one of them restored to a package-level initialiser (its line reports allocations) |
| R80 | macOS: the executable replaced before gobble's first supervised tree, so the link R17 makes lazily would pin the new file; and what R57's build id is (record pass 5, the review's M1) | decided (the owner, 2026-12-16: "Check dev+inode, read build id (Recommended)") | at its start gobble opens its own executable (`os.Executable()`), records the file's device and inode, and reads its build id from the running image: `internal/buildinfo.Identity()` (`internal/buildinfo/buildinfo.go:45-46`), the version, commit, commit time, modified flag and toolchain the binary carries in its own memory (`:22-38`), never a file read through a path. At the first supervised tree, after making R17's hard link, gobble compares the link's device and inode with those recorded: a mismatch runs the tool unsupervised (Q9's fallback, R17, R71), with one log line (R73). The supervisor reports its own identity, read the same way, in its `ready` line, and gobble compares it with its own: so an update between gobble's exec and its first open, which the device and inode cannot show, is still seen. Two builds of one version without a commit stamp report one id; with the device and inode check that matters only where the link failed (another volume) and the path was replaced by such a build while gobble ran, which is accepted. Linux executes `/proc/self/exe`, the running image itself (R17) | `TestSupervisorLinkMatchesRunningImage_0087` (macOS: gobble's path replaced by rename with another build after gobble's start and before its first supervised tree: the link's device and inode differ, the tree runs unsupervised, one log line; with the link refused by a test hook and the path replaced by a build of another identity: the `ready` line's id differs and the tree runs unsupervised) | PL80a: the device and inode comparison dropped (the replaced build supervises); PL80b: gobble's own id read from the file at its path at the first tree (the second case accepts the other build) |
| R85 | The Linux supervisor's adopted children: one that exits while a long-lived tree runs (a stdio server's, for its session), and one reparented to it during the end's kill (record pass 5, the review's M6) | decided (R63: a reap by pid, never `wait4(-1)` or `waitid(P_ALL, …)`; R40) | on each SIGCHLD the supervisor lists its children (`/proc/self/task/*/children`) and reaps, by its own pid with `WNOHANG`, each adopted child that the listing shows a zombie, never the leader *(2026-12-22, R93, no behaviour change: a `WNOHANG` reap of a `Z` main thread whose other threads live returns 0 and is retried at the next SIGCHLD, which the kernel sends when the thread group empties)* *(2026-12-22, record pass 10, M2, the owner: "Apply all four": the export's `reapZombieChildren`, acp-go-sdk2 `proctree/supervisor_linux.go:59` at `10a8056`, reads `readStat().zombie`; it uses R93's `ended` instead, 0064 L37; the effect is the same, since a `WNOHANG` reap returns 0. The test gains a `zmain` adopted child, `/zmain_adopted`: while the tree runs it is not reaped and stays waitable; at the end it is SIGKILLed, reaped by pid, and its held pipe reads end of file; its plant is acp-go-sdk2's PL-L37e, by R76)*; at the tree's end, after the ladder, it repeats list, SIGKILL every adopted child, reap each by pid, until a listing shows no child but the leader, then reaps the leader (R40). A process reparented during a round is listed in the next; a SIGKILLed process starts no more. A listing that fails is a `warn` line (R73), and what it would have found is the sweep's (R82) | `TestSubreaperReapsAdoptedDuringTree_0087` (Linux: an escaper that double-forks and exits while the tree runs leaves no zombie child of the supervisor; at the end, an escaper that starts a second escaper as it is killed: both reaped by pid, both held pipes read end of file, and the hook shows the leader's reap last) | PL85a: no reap on SIGCHLD (a zombie child of the supervisor is listed while the tree runs); PL85b: one listing at the end (the second escaper's held pipe stays open) |
| R89 | The dispatch sentinel present without descriptors 3 and 4: the user's environment, another program (record pass 5, the review's M10; R69 strips it only from tools) | decided (R59: the hook dispatches on the sentinel before `cli.Main`; R57: descriptors 3 and 4 are gobble's pipes) | the hook checks that descriptors 3 and 4 are pipes (`fstat`, `S_IFIFO`) before it serves; when the sentinel is set and they are not, it writes one message to standard error naming the variable to unset, and exits 2; it never runs `cli.Main` under the sentinel | `TestHookRefusesSentinelWithoutPipes_0087` (the sentinel set, descriptors 3 and 4 closed, and in a second case a regular file: exit 2, the message names the variable, and a test hook shows that `cli.Main` never ran) | PL89: the check dropped (the hook enters the supervisor's loop and no message is written) |
| R90 | The supervisor's setup refused: `PR_SET_CHILD_SUBREAPER` or `PR_SET_NAME` under a seccomp filter, or R65's close-on-exec marking (record pass 5, the review's M11) | decided (R17: a start that fails runs the tool unsupervised, Q9 option 1; R57: `ready` precedes the tool's start; R65) | the supervisor marks its descriptors and sets the subreaper and its name before it writes `ready`. A refused subreaper or name is a `warn` line (gobble's log, R73) and the supervisor goes on: the tree is supervised, its escapers are the sweep's (R34) and its name is the executed file's. A marking that fails ends the supervisor before `ready`, which is R17's failed start: the tool runs unsupervised (R71), started once. An end after `ready` and before `started` is Q10's path (R18) with R86's entry, since the tool may have started | `TestSupervisorSetupRefused_0087` (Linux, test hooks failing each call: a refused subreaper and a refused name each give a `warn` line in gobble's log and a supervised tree; a failed marking ends the supervisor with no `ready` line, and the tool runs unsupervised, its start counted once) | PL90a: a refused subreaper ends the supervisor (the tree runs unsupervised); PL90b: the marking moved after `ready` (its failure takes Q10's path, not R17's) |

#### Where it is built

| Row | Condition | Status | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- | :--- |
| R56 | Where the tool-run rows are built (0076's R463, Q219), and when (record pass 4) | decided (the owner, 2026-12-10: "Split: minions in A41 (Recommended)"; 2026-12-10, the timing: "Bounds now, rest later (Recommended)"; 2026-12-16, the placement: "Between P6b and P7 (Recommended)"; 2026-12-19, after 0076's supersession by 0089, the order: "After 0089 P5 (Recommended)", and the phases: "Merge P6 into P3") | this record's own PLAN, written once the cases below are ruled and this record is accepted; 0076 Amendment 41 keeps the minion rows and points here. *(Record pass 4: the PLAN is written, [0087-PLAN-identify-and-clean-up-stuck-and-orphaned-tool-runs-with-a-registry-and-supervisors.md](0087-PLAN-identify-and-clean-up-stuck-and-orphaned-tool-runs-with-a-registry-and-supervisors.md). Its P0, the probes, and P1, the bounds (R7, R9, R11, R15 and what they rest on: R4, R10, R12, R13's and R26's and R27's ladder run by gobble, R14, R39 for gobble's direct child, R40, R41, R53, R54's gobble side, R62, R66, R67), run after 0076 P6b, committed at `fbf1679`, and before 0076 P7, with gobble the ladder runner of every Unix tree meanwhile; the registry and exit set, the supervisor, the ledger and sweep, the views, Windows, and acceptance follow 0076 P15.)* *(Record pass 5: P1 also builds R54's gobble side with its own test, and R82, R83 and R84's ladder half; R73's lines are written from P2, where their carrier is built, and R74, R84's stuck state, R87 and R88 are P2's; R75, R76, R77 to R80, R85, R89 and R90 are P3's; R81 and R86 are P4's. Between P1 and P3, F7 to F9 hold as built, with no exit set, no supervisor and no death signal, which the owner's "Bounds now, rest later (Recommended)" accepts; and P1's ladder writes no line until P2.)* *(Record pass 8, 2026-12-19, the owner: "After 0089 P5 (Recommended)". 0076's P15 became 0089's P14 at record pass 7; the PLAN's P2 now starts once 0089 P5 is committed, where 0089 rewrites the closes, cancel, exit and `Shutdown` and deletes the claims and the expiry, so R30's anchor exists and P2 builds on no code about to be deleted. P2 to P4 run beside 0089 P6 to P13, with disjoint files and serialised commits: each phase re-grounds on the other stream's last commit, and a file in both streams' phases at once is a stop. The views (P5) and acceptance (P7) keep 0089 P14 as their gate, which this ruling does not move. And "Merge P6 into P3": the Windows start (R5, R37) is built in P3, with the same acp-go-sdk2 tag; P6's number is retired, not reused.)* | `make check-records` (the PLAN pairs with this MADR by number and slug) | PL56: a PLAN under another number (the pairing check fails) |

Not added: compatibility rows, by the owner's standing ruling.

### Cases put (open)

Each is put with three options, the recommended first, each with its cost; tokens and requests are costs, and the measured process
costs are in "Probes". Upstream code cited in an option is a reference for it, not a ruling. Q0 is numbered so that pass 1's Q1 to Q20
keep their numbers. *(Record pass 4: Q0 to Q22 are ruled; each case's text below is kept as it was put, and its ruling is in its row and in the pass-4 note's table. Q23 to Q25, after Q22, are open.)* *(Record pass 5: Q23 to Q25 were ruled on 2026-12-16; each ruling is under its case and in its row.)*

* **Q0. Where a supervisor runs (R68; the rows marked "decided with Q0").** Rewritten at record pass 3. Every memory cost here is
  private memory per live tree, the marginal cost of one more supervisor: on Linux `Private_Clean` plus `Private_Dirty` from
  `smaps_rollup`, on macOS `phys_footprint` from `footprint` (Probes). Resident and proportional sizes count the binary's text, which
  gobble and every supervisor of the same file share, and are not a per-tree cost. A normal stop (a cancel, a timeout, a close, a
  clean exit) is the same under B and C. What C adds over B, all on Linux:
  * at a crash, a SIGKILL or a second shutdown signal of gobble, the live end of the group's members beyond the leader, which
    `Pdeathsig` does not reach;
  * at the same deaths, the live end of a leader that executed a set-user-ID, set-group-ID or file-capability binary
    (`bash -c 'sudo …'`, a `ping` carrying `cap_net_raw`): the kernel clears `Pdeathsig` at that exec (prctl(2)), so under B, and
    under A, such a leader runs on with its group until the next start; under C its supervisor ends it where the user may signal it
    (a `ping` that kept the user's ids, not `sudo` once it runs as root);
  * escapers, those that cleared their environment included, ended live and after a crash by C's subreaper (R63; folded into C at
    record pass 3, where pass 2 put it under Q5 option 2);
  * no OS thread per tree in gobble: under B, Linux's blocking `waitid(WNOWAIT)` parks one OS thread per live tree for the tree's life,
    a stdio server's for its session (a poll of the leader's pidfd on the runtime's poller would avoid it, at more code).

  Reuse-safe signals are not among them: under A and B gobble is the Linux leader's parent and holds it unreaped through its group
  signals, as a supervisor does (R40). magic-cli-remote 0246 S30 is B's shape (F10).
  1. *(Recommended)* **B.** Linux by `Pdeathsig` from one locked spawner goroutine, with gobble as the ladder runner; macOS by a
     supervisor per tool process; Windows by its job; the next-start sweep (Q13) for what `Pdeathsig` leaves on Linux. Cost: on macOS
     about 43 ms more per tree start (median; p90 55 ms under load, 99 ms at pass 2) and 13 MiB `phys_footprint` per live tree, a stdio
     server's for its session's life; on Linux no process, the spawner's OS thread for the process's life and one parked OS thread per
     live tree; after a crash, a SIGKILL or a second signal, Linux's members beyond the leader and its cleared leaders run until gobble
     next starts, where Q13 option 1 proves them by token, or by the leader's start time where its environment cannot be read, unless
     their pipes' end of file or SIGPIPE ends them first; two Unix ladder runners, gobble and the supervisor, sharing one ladder
     implementation, each tested on its host; no model calls.
  2. **C.** A supervisor per tool process on Linux too, a subreaper there (R63). Cost: on Linux about 21 ms more per tree start
     (median; p90 25 ms) and 8.3 MiB private per live tree, so a root session with four stdio servers holds about 33 MiB more for its
     life; Q9's and Q10's paths and R63's reaping on Linux too; buys the four items above; one Unix ladder runner, the supervisor; no
     model calls.
  3. **A.** No supervisor anywhere. Cost: no process and the least code; on macOS a crash, a SIGKILL or a second signal leaves every
     tree running until the next start, which may never come; there a tree whose leader is alive is proven by its start time and its
     group signalled by number at once after the re-check (Q13 option 1, with Q10 option 1's window of two system calls), and only a
     group whose leader has gone is report-only (no environment read, probe); no model calls. What A removes: the cases Q9, Q10 and
     Q21, and Q22's supervisor half; the rows R16, R57, R58, R59, R61, R63, R65 and R69, and the supervisor halves of R39, R52 and R54.
     The ruling's shorthand, "R57-R66", is not exact: R60, R62, R64 and R66 stay under A, as R67 does, since gobble's own ladder
     needs R62 and R67, R64 its bounds, R66 its darwin wait without reaping, and R60 the ledger's directory.

  **The recommendation, re-decided at record pass 3 on the corrected numbers: B, unchanged.** The corrections narrow B's lead over C
  (8.3 MiB private per live tree, not 20 MiB resident) and add two items to C's side (the cleared leader and gobble's parked
  threads). They do not reverse it, because every item C adds on Linux is either reached by B at the next start (members and cleared
  leaders of gobble's own user, proven by token or start time and ended through pidfds), or reached by neither (another user's
  process), or is the escaper that cleared its environment, which only C's subreaper reaches; and C pays 8.3 MiB and 21 ms per live
  tree, in every session, for its whole life, to move that cleanup from the next start to the moment of an abnormal death. A parked
  thread per live tree costs no process and no file. A is not first, because it leaves the one gap no harness closes, a macOS tree
  after a crash, to a next start that may not come, and leaves a macOS group whose leader has gone unprovable; the owner's precedent
  for the fleet's own Go closes that gap with B's shape (F10). If the owner values one Unix ladder runner and live cleanup at every
  death over the per-tree memory, C is the choice, and no decided row changes outcome except as each "decided with Q0" row says.

  *(2026-12-16, record pass 4: the owner ruled C on 2026-12-10, against this recommendation; the paragraph is kept as pass 3 wrote it. Its fourth item, "no OS thread per tree in gobble", does not hold: gobble's wait on each direct child parks one under every option, the supervisor included (Facts that did not hold).)*
* **Q1. Whose tool runs the stuck-run handling and the views cover (R2).** R1 already puts the process mechanics on every tree.
  1. *(Recommended)* Every session's, a root's included, each kept under the session that started it, as grok-build keeps a
     per-session process scope and stops a sub-agent's commands by owner
     (`crates/codegen/xai-grok-shell/src/session/acp_session_impl/cancel.rs:1015-1035@2bdd1d6a63`). Cost: the views and the stuck
     warning reach a root's user too; no model calls.
  2. Every minion's, no root's. Cost: a root's stuck call stays unseen; about the same code, gated on the minion's `agent.Config`.
  3. Released minion runs only, from their claim on. Cost: the least; a stuck call is seen only after 0076's R419 claims its run,
     never in a root or a foreground minion.
* **Q2. Windows: a grandchild started before the job is joined (R5).** Option 1 keeps 0002-PLAN Phase 8's decision 2, the
  kill-on-close job, and closes the race its sub-bullet records ("A child the server spawns before it is assigned to the job escapes
  it", `0002-PLAN-cli-acp-headless-mcp-v1.md`), which 0031-MADR calls "a gobble defect for a record of its own" (:557-560).
  1. *(Recommended)* Start the process suspended (`CREATE_SUSPENDED` through `SysProcAttr.CreationFlags`), assign it to the job
     through `os.Process.WithHandle`, then resume its thread by a thread snapshot, as acp-go-sdk2 does
     (`internal/proctree/tree_windows.go:25-136@v1.38.0`) and goose (`crates/goose/src/agents/platform_extensions/developer/shell_process.rs:127-152@c546eaa1cd`).
     Cost: about 80 lines ported, since acp-go-sdk2's package is internal; a Windows test that a child started at once is in the job;
     a dated note on 0002-PLAN Phase 8's sub-bullet and on 0031-MADR.
  2. Ask acp-go-sdk2 to export its proctree and take it. Cost: a change and a tag in another repository first; a version bump here.
  3. As built, the race accepted. Cost: none to build; an early grandchild escapes the job and survives gobble.

  *(2026-12-16, record pass 4: the owner ruled "Export from acp-go-sdk2 (Recommended)" on 2026-12-10. That label marks option 2 recommended, where this record, above, recommended option 1, the port; the board of the coordinator, which put the prompt, records the label so. The ruling is recorded as quoted (R5); what the export covers is R75's.)* *(2026-12-16, record pass 5: re-confirmed with Q25, R75: the owner kept the export after the question stated the label's history and offered "No export: port ~80 lines".)*
* **Q3. The session of the tree's top process on Unix (R6)**: the tool under B on Linux, the supervisor elsewhere.
  1. *(Recommended)* A new session (`Setsid`): the tree has no controlling terminal, so a tool that opens `/dev/tty` fails at once
     rather than being stopped by SIGTTIN as a background group until its timeout (grok-build's reason,
     `crates/codegen/xai-tty-utils/src/lib.rs:85-87@2bdd1d6a63`). Cost: a command that needs the terminal (a `sudo` or `ssh` password
     prompt) fails rather than waits; a test of a `/dev/tty` reader in chat mode and in `gobble acp`.
  2. A new group in gobble's session (`Setpgid`), as today. Cost: none new; a `/dev/tty` reader in chat mode stops until its timeout,
     continued at the ladder by R62.
  3. `Setsid` in chat mode only, `Setpgid` elsewhere. Cost: two behaviours to test; little gain, since `gobble acp` usually has no
     terminal.
* **Q4. Members left once the tool's leader has exited (R7).** Covers the shell and an MCP server alike.
  1. *(Recommended)* One ladder at every end: at a cancel or a timeout, and at a normal end too, the ladder runner sends SIGTERM and
     SIGCONT to the group (R62), waits while live members remain (R67's listing; `kern.proc.pgrp` works on darwin, probe), up to the
     grace, then SIGKILLs the group, as Kilo releases a group after its leader exits
     (`packages/core/src/cross-spawn-spawner.ts:467-482@6d09546fb0`) and as the code's comment intends (`tool/builtin/shell.go:114-115`).
     Cost: a dated note closing 0037-MADR's item; a call whose leftover child ignores SIGTERM waits up to 3 s more; `nohup x &` ends
     with its command, which is X2's ground; one group listing per end; two tests and their plants.
  2. At a cancel or a timeout only; a normal end keeps SIGTERM once (0076's former recommendation). Cost: a SIGTERM-ignoring child of
     a command that ended normally runs on, unwatched once the ladder runner has reaped the leader.
  3. As built; 0037-MADR stands. Cost: nothing to build; F1 and F2 remain.
* **Q5. A process that left the group (R8).** Put for B and A, where no Linux supervisor runs. Record pass 3 folded pass 2's option 2,
  a Linux subreaper, into Q0's option C (R63), since it needs a supervisor on Linux; if Q0 rules C, the subreaper takes Q5's Linux
  part for live trees, and Q5 rules only what the next start does. Every option below works under B.
  1. *(Recommended)* On Linux, at each tree's end and after its ladder, the ladder runner lists `/proc` for live processes whose
     environment carries the tree's token (Q13 option 1), excluding every supervisor the registry names; opens each with
     `unix.PidfdOpen`; re-reads its token and start time after the open, so the handle is proven to be that process; and SIGKILLs it
     through `unix.PidfdSendSignal`, so no signal reaches a reused pid. On macOS no environment can be read (probe), so an escaper is
     out of reach, live and at the next start, and the record says so in the docs. Cost: about 40 lines; one read of each of the
     user's processes' `environ` per tree end (not measured); Linux 5.3 or later, otherwise report only; a daemon a command started on
     purpose ends with it on Linux, which is X2's ground; an escaper that cleared its environment, and every macOS escaper, runs on.
  2. On Linux, the same scan at each tree's end, report only: one warn line names each live process holding the tree's token, by pid
     and command; nothing is signalled. Cost: about 30 lines; the same `environ` reads as option 1;
     no pidfd and no Linux 5.3 floor; a daemon started on purpose is named, not ended; every escaper runs on until the user acts;
     macOS as option 1.
  3. Out of scope, documented with R21. Cost: none; escapers run on unseen on both.

  *(Record pass 4: the owner ruled option 1. Under C, as the paragraph above says, the subreaper takes the live Linux part of a supervised tree; option 1's scan runs at the end of an unsupervised Linux tree, and the next start's sweep is R34's (R8).)* *(Record pass 5: not so; the owner ruled "fix R8": no scan at a tree's end, R8 as rewritten.)*
* **Q6. The client terminal after a cancel or a timeout (R9).** The process is the client's; gobble can ask, not kill.
  1. *(Recommended)* Every terminal request made after the cancel or the timeout, on whichever path (the kill, the exit wait, the
     output read, the release), is bounded by `killGrace`: an unanswered kill gives "the client's terminal did not stop the command";
     the release is still sent, bounded; the call returns, within three `killGrace`s, 9 s, at most (R64 counts it). Cost:
     `tool/builtin/shell.go` only, about 30 lines, two tests with a client that never answers, on a fake clock; the command may run on
     in the client; no model calls.
  2. Bound only the requests the stop path makes (0076's Q216 option 1 as written). Cost: about 20 lines; a cancel during a normal
     exit's output read still waits on the client.
  3. As built. Cost: none; a silent client holds the call until the connection ends.
* **Q7. An MCP call blocked writing to a server that stopped reading (R11).**
  1. *(Recommended)* `mcpTool.Run` arms `context.AfterFunc` on the call's context (its cancel or its timeout); if `CallTool` has not
     returned `killGrace` later, it stops the server. On Unix the stop closes the server's stdin first: closing a pipe's write end
     wakes a write blocked on it on Linux and macOS (probe), so the blocked write fails and `CallTool` returns; the server then stops by
     R13. ~~On Windows the stop terminates the server's job first, so the server's exit breaks the pipe and the write fails whatever
     `CancelIoEx` does (`internal/poll/fd_windows.go:565-579`), and closes stdin after.~~ *(2026-12-16, struck by the owner's
     "Unix order on Windows too", on P0 pass 1's probe: the close wakes the blocked write on Windows too, 3 of 3, and the job's
     termination does as well, 3 of 3; the stop closes stdin first on every OS, then stops the tree as R13, which on Windows terminates
     the job. The ruling "Stop the server (Recommended)" is refined, not withdrawn.)* The server's next use is as after any server
     exit. Cost: about 40 lines in `mcpclient`, ~~the Windows order among them~~ *(2026-12-16: about 5 fewer, no Windows order of its own)*; every other call on that server fails with it; a test
     with a non-reading server and a request larger than the pipe, per OS; no model calls.
  2. `mcpTool.Run` runs `CallTool` on a goroutine it leaves at the cancel. Cost: about 20 lines; a leaked goroutine and a held
     `writeMu` until the server stops; the connection stays wedged for other calls.
  3. An issue against the go-sdk for a context-aware write, nothing local. Cost: none here; the case stays open until a release.
* **Q8. A `Run` that has not returned after its turn's cancel (R15).**
  1. *(Recommended)* Bound each kind at its source, and leave the loop as built: a shell's `Run` returns once its ladder ends (R26), or
     once R58 has ended a stubborn supervisor; a terminal's by Q6; an MCP call's by Q7; a file tool blocked on a hung mount waits and
     is shown stuck (Q20, R64). Cost: no change to `agent`; 0076's R447 (`stopping` while a run is tracked) holds, since the turn still
     waits; a hung-mount call still holds its turn and a root's next prompt until the system call returns.
  2. The loop leaves the call `killGrace` plus `waitDelay` after the cancel, with the result "cancelled: <tool> had not stopped and was
     left running", the registry keeping it as stuck (0076's former Q215 option 1). Cost: `agent.runTool` on a goroutine it can leave;
     `ToolEnd` before `Run` returns (a new event, or a change of meaning, an exported `agent` change); a left write or edit can land
     after the turn, outside the history; 0076's R447 then turns `interrupted` while the tool runs, so Amendment 41 needs a change;
     about 100 lines.
  3. As built. Cost: none; a stuck terminal or MCP write holds its turn without bound.
* **Q9. The supervisor cannot be started, or the binary at the path is another version (R17).** The protocol's `ready` line carries
  the build id (R57), so a mismatch is always seen.
  1. *(Recommended)* gobble runs a binary that cannot change under it: on macOS, at its first supervised tree it hard-links its own
     executable into its run directory (Q22) under the name `gobble` (R61), the same inode, so an update by rename (go-selfupdate-lib
     `selfupdate/replace_unix.go:56@v1.26.3`) does not reach it and the code signature, which belongs to the file's contents, is
     unchanged; under C, Linux execs `/proc/self/exe`. If the link fails (another volume), gobble runs the path and the `ready` line's
     build id decides. A start that fails, or a mismatch, runs the tool directly, as today, with one warn line per session, its
     registry entry marked unsupervised. Cost: about 30 lines; one link per gobble process, removed with its run directory; a
     mismatched run has today's guarantees only.
  2. The path and the build id only: a mismatch runs the tool directly, marked unsupervised, one warn line per session. Cost: about 15
     lines; after an update on macOS, every tree loses crash cleanup until gobble restarts.
  3. Refuse the call with an error result naming the cause. Cost: about 10 lines; after an update on macOS, every command fails until
     gobble restarts.

  *(Record pass 4: go-selfupdate-lib is `v1.26.4` at `3e16518`; `selfupdate/replace_unix.go:56@v1.26.4` is still `root.Rename`.)*
* **Q10. The supervisor ends while its tool may still run (R18)**: an end with no `exit` line (R57), or R58's SIGKILL. The tool's
  leader re-parents to `launchd` (or `init`), which may reap it at any moment.
  1. *(Recommended)* gobble proves the tool's leader by the pid and start time of the `started` line, re-checked at once before each
     signal, and runs the ladder on the group only while the proof holds; otherwise one warn line, and the entry is kept for the
     start-up scan. Cost: about 40 lines and per-OS start-time reads; the signals are by number to a process gobble is not the parent
     of: between a re-check and its signal the leader can be reaped and the group emptied, and its number reused, a window of two
     system calls that the re-check narrows and does not close; no model calls.
  2. One warn line; the entry kept for the start-up scan; nothing signalled. Cost: about 10 lines; no window; the tree runs on until
     the next start.
  3. Nothing. Cost: none; the tree is orphaned unseen.
* **Q11. How a tool and a stdio MCP server reach their session's scope (R24; the review's M8).** Servers start outside any tool call,
  so the carrier must reach `mcpclient` too.
  1. *(Recommended)* An interface declared in `tool`, carried by a field on `tool.Env` (`tool/tool.go:148-164`) for tools and by a
     field on `mcpclient.Options` for servers, which `acpserver` sets to the owning root's scope; a nil field registers nothing, as
     today. Cost: exported, additive API changes with their docs: the interface and the field in the stable `tool` package, the
     field in the beta `mcpclient`; additive, so compatible under either tier (`make apidiff` is a no-op below v1.0.0,
     `Makefile:320-326`, and the latest tag is `v0.12.0`, so no gate reports it); any SDK tool or SDK host that starts a process can register it.
  2. Internal only: `agent` puts the scope in the call's context from an internal package, and `acpserver` passes it to `mcpclient`
     through an internal option. Cost: no exported change; an SDK tool or SDK `mcpclient` user never registers; a hidden dependency
     through the context.
  3. One process-wide registry whose entries carry a session label: an exported string on `tool.Env` and on `mcpclient.Options`;
     per-session views, R29's and R30's `StopAll` and R25's latch filter by label, and a minion's runs are found through 0076's
     session links at each view and each close. Cost: two smaller exported changes; R23's tree becomes a walk over the links at each
     use.

  *(Record pass 4: the owner ruled none of these as written: "Hybrid: one table, injected (Recommended)", one process-wide table, per-session scope handles onto it, injected through `tool.Env` and `mcpclient.Options` (R24). The latest tag is now `v0.13.0`.)*
* **Q12. The exit set (R31).**
  1. *(Recommended)* `Agent.Close` runs first, as today (`acpserver/serve.go:48`), and starts every scope's `StopAll` (R30); then the
     process-wide registry starts `StopAll` on whatever remains and waits up to `killGrace` plus `waitDelay` on its channel; R32
     covers a second signal. Windows closes the jobs. Cost: about 50 lines in `internal/procreg` and `internal/cli`; an exit up to
     `closeWait` plus 5 s, 10 s, when a turn and a tree are both stubborn; a test per OS, on order, not time.
  2. `StopAll` with no wait: gobble exits at once and each tree's death mechanism finishes it. Cost: about 20 lines; a script that runs
     gobble and then another command may meet the tree for up to 3 s; on Linux under B a member beyond the leader that ignores SIGTERM
     survives, since `Pdeathsig` reaches the leader only.
  3. No exit set: the death mechanisms do all. Cost: none to build; as option 2, and the views' exit report has no hook (Q19).
* **Q13. The next start: what a dead gobble left that nothing ended live (R34, R42, R47, R50).** The residue under B: on Linux, a
  crashed gobble's members beyond the leader, its leaders whose set-user-ID or file-capability exec cleared `Pdeathsig` (with their
  groups), and its escapers; on macOS, the trees of supervisors killed with gobble (`killall -9
  gobble`, R61) or that failed to start (Q9); both, a tree whose ladder runner died inside its grace.
  1. *(Recommended)* Each tree gets a random token in its environment, beside the session markers (`tool/builtin/shell.go:43`; the
     token's key joins `markerKeys`, so a nested gobble's tools carry their own), and an entry in a ledger: one directory per gobble
     process under the state directory's `runs/`, owner-only, made lazily at the first tree (Q22), holding a lock file and one JSON
     file per live tree, written whole to a temporary name and renamed: a format version (an entry of another version is one that
     does not parse, Q17's; it is never migrated), the token, the group id, the leader's pid
     and start time, the supervisor's where one runs, the kind, the title, the session, and on Linux the pid namespace. At a later
     start, for a gone owner (R44): a tree whose leader and members are proven gone (no process in the group; on Linux, no process
     holding the token) is deleted with no line; a group is proven ours when its leader is alive with the recorded start time, or, on
     Linux, when a member holds the token (a cleared leader's `environ` cannot be read, so its start time proves it); Linux signals each proven member through `PidfdOpen` and `PidfdSendSignal` after re-reading
     its token or start time on the handle; macOS, which has no pidfd and no environment read, proves only a live leader by its start
     time and signals the group by number at once after the re-check (the window of Q10's option 1); each signal is SIGTERM, then
     SIGKILL `killGrace` later after a second proof. A process of another user, a ledger from another pid namespace, and a live group
     that cannot be proven are reported, never signalled. One warn line per kill and per report, and one start-up line. Cost: a small
     file write at each tree's start and end; about 250 lines; tests on Linux and macOS with their own marker keys, as the fleet's
     tests may signal only their own processes; no model calls.
  2. The same ledger, report only: nothing signalled at the next start; proven-gone entries deleted with no line. Cost: about 180
     lines; the residue runs on until the user acts.
  3. No ledger and no sweep. Cost: none to build; the residue runs on unseen; Q15, Q17 and Q22 fall away, and R44 and R46 with them.
* **Q14. A group signal refused on macOS (R41).** On macOS a group signal fails with `EPERM` when the group holds only its zombie
  leader (probe), as well as, by codex's reading, when a member belongs to another user. R67 handles the first.
  1. *(Recommended)* On `EPERM`, list the group (`kern.proc.pgrp`), drop zombies; none left is success (R67); otherwise signal each
     remaining member of gobble's own user by pid after re-checking its group and start time at once, and name the rest in one warn
     line, as codex retries per member on macOS (`utils/pty/src/process_group.rs:163-210@88eff82bd7`). Cost: about 40 lines in the
     ladder; each per-member signal is by number to a process that is not the ladder runner's child, so a member that exits and whose
     pid is reused between the re-check and the signal can be hit, a window of two system calls; a darwin test that drives a fake
     signaller, since a fixture of another user is not available.
  2. On `EPERM`, list and drop zombies; none left is success; otherwise one warn line naming the members; no per-member signal. Cost:
     about 20 lines; no window; members gobble could signal, if macOS skipped them, run on until the user acts.
  3. As built: the error is ignored. Cost: none; the refusal is unseen, and an empty group cannot be told from a refused one.
* **Q15. When the start-up scan runs (R43).**
  1. *(Recommended)* In chat, print mode and `gobble acp` only, on a goroutine that does not hold start-up; a scan still running at
     exit is cancelled. Cost: about 20 lines; the warn lines can come after the first prompt; other subcommands never scan.
  2. The same, holding start-up until the scan ends. Cost: up to 3 s at start when a group must be SIGKILLed.
  3. No automatic scan: a `gobble cleanup` command. Cost: a command and its docs; the residue stays until the user runs it.
* **Q16. Folded at record pass 3: decided as R44.** `internal/filelock`'s lock is dropped by the kernel at any death of its holder,
  and Q22's options 1 and 2 lock the run directory before renaming it into `runs/`, so pass 2's option 1 was a fact, not a choice. Its
  options 2 (the owner's pid and start time, a second mechanism for the same fact) and 3 (the pid alone, which needed a lock anyway)
  are not put.
* **Q17. A ledger failure (R45): a corrupt or unreadable ledger, an unwritable state directory, a process table that cannot be read,
  or a tree whose ledger entry cannot be written.** Pass 2's Q17 and Q18, merged at record pass 3. When the entry is written is R46's.
  The owner's ruling asks that runs be identified, so no option is silent.
  1. *(Recommended)* Warn and keep going. One warn line names the file or the cause. An entry that does not parse is skipped and the
     rest are swept; a directory none of whose entries parse is renamed aside once and never read again; an unwritable state
     directory turns the ledger off for this process; an unreadable process table makes the sweep report only; a tree whose entry
     cannot be written runs, with one warn line per session, and the registry marks it unrecorded. The live
     mechanisms still cover every tree. Cost: about 50 lines and a test per case; an unrecorded tree is covered live, not by a later
     scan.
  2. Warn and remove. As option 1, except that an entry or a directory that does not parse is deleted after its warn line rather than
     set aside. Cost: about 40 lines; the record of a live orphan in a corrupt entry is gone after that one line, so no later start can
     find it.
  3. Fail closed. A tree whose entry cannot be written is stopped and its call fails with an error result naming the cause; a ledger
     that does not parse, an unwritable state directory or an unreadable process table stops gobble's start with an error naming it,
     until the user acts. Cost: about 20 lines; a full disk fails every command, and a corrupt file stops gobble until it is removed.
* **Q18. Merged into Q17 at record pass 3.** Its preamble, when the entry is written, is decided as R46.
* **Q19. The live list and the exit report (R48).**
  1. *(Recommended)* `/usage` and `_gobble/usage` list each live tool run of the session and its minions, as text lines: the tool,
     the title, its age and its state, `running`, `stopping` or `stuck`, as codex lists running commands (`/ps`,
     `tui/src/slash_command.rs:134-135@88eff82bd7`). At the exit set's start, one line per live tree names it and its pid, as opencode
     does at shutdown ("child <pid> running: <cmd>", `packages/util/src/cross-spawn-spawner.ts:421-424@b79bab9157`). Cost: about 60
     lines; text only, so `acpext`'s `UsageResult` (`acpext/types.go:227`) is unchanged; `session/prompt`'s `/usage` is refused during
     a turn (0076's R391), so a root's own live runs show through `_gobble/usage` or the exit report then; no model calls.
  2. A new `/ps` command and an `_gobble/ps` method. Cost: an `acpext` change and its tag before the root uses it; a new command's
     docs; no model calls.
  3. The log only. Cost: about 10 lines; the user reads logs to find a run.

  *(Record pass 4: the owner ruled option 2, "New /ps command" (R48, R72); whether option 1's exit report is kept is Q24.)*
* **Q20. The stuck warning, and whether the model is told (R49).** When a run is `stuck` is R64's.
  1. *(Recommended)* One warn line names the session, the tool, the title, its age and the time since the cancel; Q19's views show
     it; 0076's R419 expiry warning and its `<minions>` list name a stuck call of a `stopping` run. The model is not told. Cost: about
     40 lines and two tests, on a fake clock; no model calls.
  2. The warn line only. Cost: about 15 lines; nothing in the views.
  3. Option 1, and the expired run's report to the parent's model also says "its <tool> call `<title>` had not stopped". Cost: option
     1 and a few tokens in each such report; the model may run the stuck command again or wait on it.

  *(Record pass 4: the owner ruled option 3, "Also tell the model" (R49).)*
* **Q21. Which binary runs the supervisor, and how it is dispatched (R59; the review's M3).** `tool/builtin` and `mcpclient` are
  public ("Stability: beta"), so an SDK host's `os.Executable` is its own program; the test binaries of every package that runs tools
  have no supervisor mode; and an older gobble on disk parses whatever it is given through Kong, where `chat` is
  `default:"withargs"` (`internal/cli/root.go:7`), so stray words become a prompt.
  1. *(Recommended)* A host opt-in, in the repository's own `ServeStdioIfAsked` shape (`mcpclient/mcptest/mcptest.go:267-281`): an
     exported `supervise.IfAsked()` in a new public package, `tool/supervise`, tier beta (`Stability: beta` in its `doc.go`), whose
     only export is the hook and whose code is in `internal/proctree`, where the process-wide "the host called it" flag lives. It
     cannot be `internal/`, since SDK hosts must call it; it is not in `tool/builtin`, so an SDK host using `mcpclient` alone need not
     import the built-in tools; it is not in the stable `tool`, the tool contract, which a process-wide dispatch is not part of. `cmd/gobble/main.go` calls it first, before `term.PrepareConsole` and `cli.Main`
     (`cmd/gobble/main.go:13-21`), which installs signal handling and opens the log (`internal/cli/main.go:55`, `:516`); it dispatches
     on an environment sentinel and returns at once without it. The supervisor's argv carries one unknown flag first, so a binary
     that ignores the sentinel refuses it at Kong's parse (as Kong refuses `--bogus`, `internal/cli/loginjson_test.go:679`; a test
     pins it for the default command), before any model call, and writes its error to the supervisor's stderr, which is gobble's log
     (R57); no `ready` line follows, so Q9's path runs the tool directly. `tool/builtin` and `mcpclient` supervise only once the
     process has called the hook; otherwise the tool runs directly, marked unsupervised. Each test package that runs tools calls it
     from `TestMain`. Cost: about 40 lines; a new beta package with one exported function and its docs, its entry in 0004-MADR's package
     map and `docs/architecture.md`, and an archtest rule letting it import `internal/proctree`; a `TestMain` line in about six
     packages; an SDK host that does not call it keeps today's behaviour on macOS.
  2. Always re-exec `os.Executable` with a hidden subcommand, and rely on Q9's check. Cost: about 15 lines; an SDK host or a test
     binary runs with arguments it does not know, with whatever effect its own `main` gives them; an older gobble turns the
     subcommand's words into a prompt, a model call and its tokens per command.
  3. A separate `gobble-tool-supervise` binary. Cost: a second artifact in every release archive (0083-MADR), its install and
     signature, and a version that can drift from gobble's; magic-cli-remote 0246 S30 rejected the same for its watchdog.

  *(Record pass 4: the owner ruled option 1, "optimized", with changes to acp-go-sdk2 where they make it right (R59; "Q21 research, record pass 4"). Where the hook and the code live is Q25.)*
* **Q22. Who writes ledger entries, and how a run directory is made (R60; the review's M4).** At gobble's death its trees may still be
  ending, under their supervisors on macOS, or under `Pdeathsig` and the sweep on Linux; gobble can then remove no entry.
  1. *(Recommended)* gobble writes every entry, so the supervisor stays free of files. Its run directory is made at the first tree
     under a temporary name, locked (R44), then renamed into `runs/` under a name of the owner's pid and start time, so no scanner sees
     an unlocked live directory and `gobble --version` or a completion leaves none. A scanner skips a directory whose lock is held; in
     a dead owner's directory it skips an entry whose supervisor is alive with its recorded start time (it is running its ladder),
     deletes with no line an entry proven gone (Q13), signals a proven group, reports only the unprovable, and removes the directory
     when it is empty. Cost: about 30 lines; a scanner started during a supervisor's grace leaves that entry to the next start.
  2. Each supervisor writes its own entry, holds an `flock` on it for its life and removes it at its end; scanners skip a locked
     entry; the directory is made as option 1. Cost: about 40 lines in the supervisor and one descriptor each; the supervisor needs
     the state directory and its errors; under B, Linux has no supervisor, so gobble writes there and the ledger has two writers.
  3. As drafted at pass 1: gobble writes, a scanner reports what it cannot prove, the directory is made and then locked. Cost: report
     noise after every unclean exit, and a live directory can be swept in the moment between its making and its lock.
* **Q23. Where 0087's warn lines other than the sweep's go (R73; record pass 4, the review's M-c).** The owner ruled the sweep's
  lines to the log only (Q15, R43). The rest: Q9's line when a tree runs unsupervised (R17), Q10's when a proof fails (R18), Q14's
  naming members it could not signal (R41), Q17's for a ledger failure (R45), Q20's stuck line (R49), and a supervisor's protocol
  failure or SIGKILL (R57, R58). Every state they mark is also in `/ps` (R48).
  1. *(Recommended)* The log only, as the owner ruled for the sweep: `/ps` shows `stuck`, `unsupervised` and `unrecorded`, and Q20's
     sentence still reaches the model (R49). Cost: no code beyond the log call; a user who neither runs `/ps` nor reads the log learns
     of a stuck run from 0076's R419 expiry warning or the report, and of an unsupervised one only from `/ps`; no model calls.
  2. The session too: each line is also a session warning (a message update over ACP, a warning line in the line CLI), once per
     session and cause, and in the log. Cost: about 20 lines and a test per line; the session carries lines of the kind the owner
     moved out of it for the sweep; no model calls.
  3. Split: Q20's stuck line to the session and the log; the rest to the log only. Cost: about 10 lines; two rules to document and
     test; no model calls.

  *(2026-12-16, record pass 5: the owner ruled option 1, "Log only; /ps shows state (Recommended)" (R73).)*
* **Q24. The exit report (R74; record pass 4, the review's M-d).** Q19 option 1 had two halves, the live list and, at the exit set's
  start, one line per live tree naming it and its pid, as opencode does at shutdown
  (`packages/util/src/cross-spawn-spawner.ts:421-424@b79bab9157`). The owner ruled option 2, `/ps`, which names no exit report.
  1. *(Recommended)* Kept, in the log only: at the exit set's start (R31), one log line per live tree, its kind, title and leader's
     pid. Cost: about 10 lines and a test; seen only in the log, in line with Q15; no model calls.
  2. Kept, on the terminal's standard error in chat and print mode, and in the log under `gobble acp`. Cost: about 15 lines; a line on
     the terminal at each exit that finds live trees; no model calls.
  3. Dropped: `/ps` before the exit is the only view. Cost: none; a tree that outlives an exit is named only by the next start's log
     line (R50).

  *(2026-12-16, record pass 5: the owner ruled option 1, "Keep it, log only (Recommended)" (R74).)*
* **Q25. What acp-go-sdk2 exports (R75; record pass 4: Q2's ruling, and Q21's "changes to the sdk", answered "acp-go-sdk2" on
  2026-12-16).** Every option needs an acp-go-sdk2 record and the owner's tag before gobble requires it, and every option includes R5's
  Windows start with an option for a job with no breakaway. acp-go-sdk2 declined "an exported process-tree primitive" at its
  `0041-MADR-close-the-gaps-the-consumers-wait-on.md` ("the tree primitive is not ACP's", "Not chosen"), and its
  `0029-MADR-unix-client-death-pdeathsig.md` set aside "a supervising process" because "a library has no binary of its own to run,
  and re-executing the caller's would require its main to cooperate"; the hook (R59) is that cooperation.
  1. *(Recommended)* The tree, the ladder and the supervisor. One exported acp-go-sdk2 package holds what its `internal/proctree`
     has (the group or session, `Pdeathsig` with the locked start, the Windows suspended start, job and resume), the no-breakaway
     option, the ladder's primitives (wait without reaping, with darwin's `ESRCH` read as the exit; the group listed with zombies
     dropped; SIGTERM and SIGCONT, the grace on the caller's clock, SIGKILL; the macOS `EPERM` per-member fallback), and the
     supervisor (the `IfAsked` hook, its protocol, its loop, the Linux subreaper and name). `agentproc` and `clienthost` take it too,
     which closes acp-go-sdk2's own gap ("elsewhere nothing more ends them", `agentproc/agentproc.go:172@v1.38.0`), ~~and magic-cli-remote's decided, unbuilt
     S30 watchdog per child can take it~~ *(record pass 5: see the note below)*. gobble keeps the registry, the ledger and sweep, the views, the bounds, and its `main`'s call.
     Cost: the largest acp-go-sdk2 record, reversing those two passages, and a minor tag before gobble's supervisor phase; P1's ladder,
     built first in gobble's `internal/proctree`, moves there with its tests; one ladder and one supervisor for the fleet.
  2. The tree and the ladder; gobble keeps the supervisor, as Q21 option 1 was written (`tool/supervise`, its code in
     `internal/proctree`). Cost: a mid-sized acp-go-sdk2 record and tag; `agentproc` keeps its macOS gap; a second supervisor in the
     fleet if magic-cli-remote builds S30.
  3. The tree only: what `internal/proctree` has, with the no-breakaway option, the least Q2's ruling needs. gobble keeps the ladder
     and the supervisor. Cost: the smallest acp-go-sdk2 change; `agentproc` keeps its group SIGKILL by number after the reap
     (`internal/proctree/tree_unix.go:69-71@v1.38.0`), F11's exposure; two ladders in the fleet.

  *(2026-12-16, record pass 5: the owner ruled option 1, "Tree start, ladder, supervisor (Recommended)", re-confirming Q2: the question
  stated that the 2026-12-10 Q2 prompt had marked the export "(Recommended)" where this record recommended the port of about 80 lines,
  and offered "No export: port ~80 lines"; the owner kept the export (R75). Option 1 as written left out two things, now decided: the
  move of P1's ladder with its tests and plants (R76), and the parameters a host passes for what is gobble's (R75). Its "magic-cli-remote's
  decided, unbuilt S30 watchdog per child can take it" did not hold against F10: S30's pass 4 keeps the child in the watchdog's group,
  where R57 gives the tool a group of its own, so S30 could take the tree start and the ladder, not this supervisor as it is, without
  a record of its own; nothing here relies on S30.)*
* **Q26. Which report tells the parent's model of a stuck call, now that no run expires (R49; record pass 8, 2026-12-19).** The owner's
  Q20 ruling, "Also tell the model", gave the sentence "its <tool> call `<title>` had not stopped" to the report of a run that 0076's
  R419 expired, and named the call in R419's expiry warning. 0089-MADR, accepted on 2026-12-17, has neither: X5 retires R419's claim,
  "a run past a deadline is abandoned, never claimed"; a run stopped by a cancel or a halt stays `Stopping` until it ends, its late
  report "saying it was cancelled by the user" (T11, T13); a run deaf past a close's deadline is abandoned, logged by id, and its end
  reconciled at the parent's next live prompt, in this process (L14) or the next (L10), with an interrupted report (L3, T10, RS4). 0089
  keeps the `<minions>` list (T7). The decided parts of R49 stand.
  1. *(Recommended)* Both ends a stopped run can reach: the sentence in the reconciled report of a run abandoned with a call `stuck` by
     R64, when the reconcile runs in this process (L14), and in the late report of a `Stopping` run that had a call `stuck` when it
     ended (T11, T13); L3's abandonment log line takes the expiry warning's place and names the stuck call (the log only, R73). A run
     reconciled in a later process (L10) carries no sentence: the registry that knew the call is gone with the process. Cost: two
     report paths in P5 and a test leg each; about 15 to 30 tokens per stuck call, as Q20 estimated; a dated pointer on 0089's L3 and
     T11 rows, 0089's writer's, before P5.
  2. Only the abandoned run's report, X5's own mapping of a claim at a deadline to an abandonment, with L3's log line. Cost: the
     smallest change; a run stopped by a cancel whose call stays stuck tells the model nothing about the call, then or at its end.
  3. No sentence; the model sees a stuck call only in the `<minions>` list. Cost: reverses the owner's Q20 ruling, "Also tell the
     model".

  *(Ruled 2026-12-19, record pass 8, by the owner: **"Both: abandoned and late reports (Recommended)"**. Option 1: the abandoned run's reconciled report (same process, L14) and the late report of a `Stopping` run (T11, T13) both carry the sentence; L3's abandonment log line replaces the expiry warning; no sentence after a restart (L10). R49 is decided; the cost is two report paths in 0087 P5 and a pointer on 0089's L3 and T11 rows, written in 0089-MADR the same day. Q26 is closed.)*

*(2026-12-16, record pass 4: the check below is pass 3's, of the recommended options under B; the decided rows under C are checked after it.)*

**Consistency of the recommendations, checked at pass 2 and again at record pass 3.** Each recommended option was read against every
other and against every decided row, including the rows pass 3 added or changed (R32, R33, R35, R44, R46, R57, R61, R63, R65, R66,
R69):

* Q0.1 (B) leaves Linux with no supervisor. Every Q5 option now works with no supervisor; C's subreaper (R63) is built only under
  C. Q9.1 and Q10.1 apply where supervisors run. Q22.1 has gobble write every entry, which Linux under B needs. Q12.2's cost names
  B's Linux gap, and Q12.1 avoids it.
* Q0.1 with R3, R13, R26, R32, R33, R35, R36, R39 and R40: each names its ladder runner per OS under B, and what C changes. R32 and
  R33 name the leader whose `Pdeathsig` a set-user-ID or file-capability exec cleared, and R35 the parked thread per live tree, which
  Q0.1's cost carries.
* Q0.1 with Q13.1: the residue Q13 lists is B's, the cleared leaders included. Linux proves by token through pidfds, and a cleared
  leader, whose `environ` cannot be read, by its start time. macOS proves only a live leader, since probes show no macOS environment
  read. That is also why Q0 does not put A first.
* R66 with Q4.1 and R40: an `ESRCH` attach is the exit of a zombie the attacher has not reaped, so the group's ladder still reaches
  the original group before the reap.
* R44 with Q22.1: the directory is locked before it is renamed into `runs/`. R46 with Q17.1: the entry's time is decided, and its
  failure is Q17's.
* R61 with Q9.1: the hard link is named `gobble`. R69 with Q21.1: the sentinel is stripped; under Q21.2, which dispatches by a
  subcommand, R69 does not apply.
* Q3.1 (`Setsid`) applies to the Linux tool under B and to the supervisor elsewhere (R6). R62 covers Q3.2's stopped reader.
* Q4.1's ladder is R62's and R67's, run by the ladder runner R40 binds; Q14.1 handles the `EPERM` that R67 leaves.
* Q6.1, Q7.1 and R58 give every kind a bound. R64 counts them, Q8.1 relies on them, and Q20.1 uses R64.
* Q11.1 carries the scope to tools and servers, so R23, R25, R29 and R30 can be built. Q11.3 keeps them by labels; Q11.2 drops SDK
  hosts only.
* Q12.1 waits where R30 does not, so the two do not conflict. Q19.1's exit report hooks Q12.1's start.
* Q13.1 uses R44's lock and Q22.1's directory. Q15.1 runs it off start-up. Q17.1 keeps the live mechanisms when the ledger fails, and
  names every failure in a warn line.
* Q21.1's hook feeds R57's `ready` line and Q9's fallback. An older binary's usage error lands in the log, never in the output (R57).
* Q1.1 and Q20.1 add views and lines with no token, and Q8.1 leaves 0076's R447 intact.

No recommended option contradicts a decided row.

**Consistency of the decided rows, record pass 4 (C).** Each row decided at pass 4 was read against every other decided row:

* R68 (C) with R3, R13, R26, R32, R33, R35, R36, R39, R40, R61 and R63: each names the supervisor as the ladder runner on both Unix
  systems, and gobble for an unsupervised tree (R71) and before the supervisor phase (R56). R16, R57, R58, R65 and R69 apply on Linux.
* R71 with R3: the supervisor and its tool carry no `Pdeathsig`, so R33's ladder at end of file is not pre-empted by a kernel
  SIGKILL of the leader; only an unsupervised Linux leader carries one, which R32 and R33 name.
* R8 with R63 and R71: a supervised Linux escaper is the subreaper's; an unsupervised one meets Q5 option 1's scan; the next start's
  is R34's; macOS's is out of reach, as the docs will say. *(Record pass 5: no longer; an unsupervised one is found only by a later start's sweep, R8 as rewritten.)*
* R17 with R61: the macOS link and the Linux `PR_SET_NAME` both give `gobble`; R17's fallback is R71.
* R24 with R23, R25, R29, R30 and R31: one table, handles per session; the handle's `StopAll` and latch cover its subtree; the exit set
  acts on the table.
* R43 and R50 with R34: the sweep's lines are the log's only; R73 decides the others and R74 the exit report; R48's `/ps` shows every
  state any of those lines marks, so neither open row leaves a state unseen.
* R49 with R64 and 0076's R419: the sentence is written only for a call that is `stuck` by R64 when R419's expiry fires. *(Record pass 8, 2026-12-19: R419's expiry does not exist under 0089 (X5); R49 is open as Q26, whose options keep R64's test of `stuck`.)* *(Q26 ruled later in pass 8, "Both: abandoned and late reports (Recommended)": R64's test stands; the sentence goes in the two reports R49 now names.)*
* R5 with R75: every R75 option carries R5's start; until the tag, the race stays as built.
* R9, R11 and R15 with R64: each kind's bound is the one R64 counts; R15 changes no `agent` code, so 0076 P7's `runTools` change
  (batches of `Concurrent` calls) does not meet this record's code (R51's note). *(Record pass 5: its code does not, but R15's test and PL15 observe the loop P7 rewrites; the hand-off is under "Records this changes".)*
* R56 with R7, R9, R11, R15: the bounds are built first with gobble as the ladder runner; the supervisor phase moves the ladder's
  runner, not the ladder.

No decided row contradicts another.

**Consistency of the decided rows, record pass 5.** Each row decided, rewritten or annotated at pass 5 was read against every other
decided row:

* R73 with R17, R18, R41, R45, R49, R57, R58, R80 to R86 and R90: every line other than the sweep's is the log's; `/ps` shows each state
  they mark (R48); R49's sentence is a report's text to the model, not a line, and stands. R43 and R50 keep the sweep's lines in the
  log, so every 0087 line is the log's.
* R73's carrier with R24 and R56: P1 builds the ladder before the table exists, so P1's ladder returns what R41, R82, R83 and R84
  would write, and from P2 the scope handle writes it; between P1 and P2 those lines are not written, which R56's interim names.
* R74 with R31 and R87: the report is written at the exit set's start, once the table has latched.
* R75 and R76 with R5, R56, R59 and R68: the export holds the tree start, the ladder and the supervisor; P1's ladder moves at P3, its
  plants to acp-go-sdk2's record, its gobble-side tests kept as guards; R5's Windows start is the same export's, taken at P6 *(record pass 8: at P3, into which P6 is merged)*; R59's
  hook is the export's; the host passes R61's name, R17's executable, R80's build id, R59's flag and R54's graces.
* R8 with R34, R55, R63, R71 and R85: a supervised Linux escaper is the subreaper's, live; an unsupervised one is found only by a
  later start's sweep after a crash, ~~and one left by an unsupervised tree that ended while gobble lived runs on, since R55 removes its
  entry~~ *(record pass 6, 2026-12-16: and one left by an unsupervised Linux tree that ended while gobble lived is found by the next start's sweep, since R55 keeps its entry, marked ended)*; macOS's is out of reach.
* R80 with R17, R57 and R61: the macOS link is checked against the running image's device and inode; the build id in `ready` is each
  process's own; the link is still named `gobble`.
* R81 with R44, R47 and R60: the machine and boot ids in the directory's name are read before the lock is tried; R47's namespace check
  stays for a directory of this machine and boot.
* R82, R83 and R84 with R40, R41 and R67: each ends in the group SIGKILL and reaps only after it; R83 is R41's fallback on Linux,
  through pidfds; R84 bounds the wait after the SIGKILL and disarms R58 for that supervisor, so Q10's path (R18) runs at most once.
* R85 with R40 and R63: adopted children are reaped by their own pids, never the leader before its last group signal.
* R86 with R34, R46 and R60: the first write precedes the start; R46's rewrite completes it before the call waits.
* R87 and R88 with R25 and R31: the table latches as R25's scopes do; the wait is R31's unless a server's own bound is longer.
* R89 with R59 and R69: the sentinel without its descriptors is refused; R69 keeps it from tools.
* R90 with R17, R18, R57 and R65: a setup failure before `ready` is R17's failed start; an end after `ready` and before `started` is
  Q10's path with R86's entry.
* R54, R62 and R64 with R56: each names gobble's ladder for P1 and P2 and the supervisor from P3.
* R70 with R77 to R79: R70 measures; each cut is built only on P0's numbers.
* R15 with 0076 P7: unchanged in code; its test observes the loop P7 rewrites, which the hand-off covers.

No decided row contradicts another.

### Consequences

*(2026-12-16, record pass 4: the consequences below are pass 3's, for B; C's follow them.)*

* Good, because every stop ends in a group SIGKILL after a grace that a stopped member also gets (R62), and every group signal while
  gobble lives reaches the original group, on every Unix (R40, R67).
* Good, because a crash or SIGKILL of gobble ends every macOS tree live, every Linux leader live except one whose set-user-ID or
  file-capability exec cleared `Pdeathsig`, and every Windows tree live; what Linux leaves is proven and ended at the next start by
  pidfd (Q13.1), except another user's process.
* Good, because the supervisor's process cost, about 43 ms per start and 13 MiB `phys_footprint` per live tree, is paid only on
  macOS, where no kernel mechanism exists.
* Good, because one registry carries every kind of tool run with a kind and a lifetime, so X2's jobs plug in with no change to the
  ladder, the ledger or the views.
* Good, because nothing in it costs a model call or a token unless the owner rules Q20 option 3.
* Good, because it needs no new dependency.
* Neutral, because Windows keeps its job and gains no supervisor; its remaining gap is Q2's.
* Bad, because on Linux a crashed gobble's group members beyond the leader, its cleared leaders, and escapers that cleared their
  environment, run until the next start (C closes this at about 21 ms and 8.3 MiB private per live tree), and gobble parks one OS
  thread per live tree in `waitid`.
* Bad, because the supervisor runs the whole gobble binary: the probe of a gobble-sized binary measured its start at about 43 ms on
  macOS (p90 55 ms under load at pass 3, 99 ms at pass 2) and its `phys_footprint` at 13 MiB (23 MiB resident, which counts text
  shared with gobble), most of it every linked package's initialisation, which a dispatch before `cli.Main` cannot skip.
* Bad, because a hidden mode, a pipe protocol, a host opt-in (Q21) and a version check (Q9) are new surface to test, with tests that
  kill a parent hard on the Mac host and the Linux host.
* Bad, because a macOS escaper, and a macOS group whose leader has gone, cannot be proven at all (no environment read), and a
  `/dev/tty` reader changes behaviour if Q3 takes `Setsid`.

**Consequences under C (record pass 4):**

* Good, because a crash, a SIGKILL or a second signal of gobble ends every supervised Unix tree live, on Linux as on macOS: the whole
  group, a leader whose set-user-ID or file-capability exec cleared what `Pdeathsig` would have been where the user may signal it,
  and on Linux the escapers the subreaper adopted; Windows by its job.
* Good, because one ladder runner, the supervisor, serves every supervised Unix tree, and one ladder implementation serves it and
  gobble's unsupervised path.
* Good, because the bounds (R7, R9, R11, R15) are built first and hold before the supervisor exists.
* Good, because nothing costs a model call but R49's sentence, a few tokens in the report of a run that expired with a stuck call *(record pass 8, Q26: in the report of an abandoned run reconciled in this process, or of a `Stopping` run that ended late, with a call `stuck`)*.
* Neutral, because gobble parks one OS thread per live direct child in its wait under every option, as it does today.
* Bad, because every live Unix tree costs a process: 8.3 MiB private and about 21 ms per start on Linux, 13 MiB and about 43 ms on
  macOS, as measured at pass 3 before R70's reductions; four stdio servers hold about 33 MiB on Linux and 52 MiB on macOS for their
  session's life, and minions' concurrent commands each add one while they run.
* Bad, because the supervisor's failures (Q9, Q10, R58) are now Linux's too, and a host that does not opt in, a test binary
  included, runs unsupervised (R71).
* Bad, because R75's recommended option makes gobble's supervisor phase wait on an acp-go-sdk2 record and tag, and R48 on an `acpext`
  tag. *(Record pass 5: R75 ruled option 1.)*
* Bad, because a macOS escaper, and a macOS group whose leader has gone, still cannot be proven (no environment read).

**Consequences added at record pass 5:**

* Good, because a process the kernel will not end no longer holds its call or its turn: the call returns, the reap goes on off its
  path, and `/ps` names it (R84).
* Good, because a reboot or a state directory shared between machines can no longer turn a recorded start time into a signal to an
  unrelated process (R81).
* Good, because every 0087 line has one place, the log, and every state one view, `/ps` (R73).
* Bad, because the tree start, the ladder and the supervisor become another repository's code: P3 waits on acp-go-sdk2's record, its
  moved tests and plants and its tag, and their plants run there (R75, R76).
* ~~Bad, because an escaper of an unsupervised Linux tree that ends while gobble lives runs on (R8, the owner's ruling).~~ *(record pass 6, 2026-12-16)* Bad, because an escaper of an unsupervised Linux tree that ends while gobble lives runs until gobble's next start, where the sweep may end a daemon the user meant to keep, and because that tree's ended entry stays on disk until then (R8, R55; the owner: "Keep the ended entry (Recommended)").
* Bad, because between P1 and P2 the ladder's report of members it could not signal is a value no one logs (R73, R56).

### Confirmation

* Each decided row's test passes on the OS it is about: the Unix rows on the Linux fleet host and the Mac host, the Windows rows on the
  Windows host; and each row's plant, applied on a scratch copy, turns its test red. The PLAN records each plant's failure.
* The tests that kill a helper gobble hard use their own marker keys and their own fixtures, never a real process, as the fleet's
  tests must.
* No fixed wall-clock deadline decides a test. A test asserts an order, through a recording hook, or an observed end, such as a held
  pipe reading end of file. Timer rows (R58, R64, Q6, Q12, Q20) run on a fake clock. `go test`'s own `-timeout` is the only bound, and
  a test that hangs is a failure. New tests that wait on goroutines, timers, channels or events pass
  `env GOMAXPROCS=2 go test -race -count=50` on the Linux fleet host and the Mac host before their phase's commit (the fleet's ruling).
* The probes this record ran are repeated by the PLAN's first step on the hosts it builds on, with their output recorded there: the
  supervisor's cost as private memory, darwin's `kern.proc.pgrp`, the absent macOS environment read, a NOTE_EXIT attach on a
  confirmed zombie and on a reaped pid,
  the zombie-only group signal, and a blocked pipe write woken by a close. The PLAN adds the probes this record names and did not run:
  Kong's refusal of an unknown flag on the default command (Q21), a blocked Windows pipe write (Q7), the `/proc` scan's cost (Q5),
  and a set-user-ID or file-capability leader's cleared `Pdeathsig`, unreadable `environ` and readable start time (R33, Q13). An option resting on a probe that fails comes back to the owner.
* The PLAN's first step re-grounds every line this record cites at its HEAD.
* *(Record pass 4)* Every supervisor row is tested on the Linux machine and this macOS machine; the Linux machine is the native
  host, never WSL. New tests that wait on goroutines, timers, channels or events pass `env GOMAXPROCS=2 go test -race -count=50` on
  both, through `run-on-host` or `run-heavy`.
* *(Record pass 4)* The PLAN's P0 adds the probes pass 4 names: the supervisor's private memory and start overhead on the native Linux
  machine (pass 3's Linux runs were on WSL2), `GODEBUG=inittrace=1` over gobble, the lean supervisor of R70 before and after, the
  `comm` of a process that executed `/proc/self/exe` (R61), and an `/dev/tty` open with no controlling terminal (R6).
* *(Record pass 5)* "Never WSL" is held by the command, not by choice: every Linux run is `run-on-host --need linux --no-wsl`, or
  carries `--race`, which keeps a run out of WSL distros; `--need linux` with neither may land on a WSL distro (the fleet's
  available-dev-hosts skill), and such a run does not count. P0 adds the probes pass 5 names: the group listing's cost per command end
  (R67), a Linux group signal that reaches some members and not another user's, and one that reaches none (R83), the machine and boot
  ids on both Unix systems (R81), and each of R70's cuts alone (R77 to R79); R8's probe becomes the sweep's token scan at a start.

## Pros and Cons of the Options

### A. Registry, ladder and sweep, with Linux `Pdeathsig`; no supervisor

The registry, the ladder ending in a group SIGKILL, the exit set, the ledger and the sweep; each Linux leader started with
`Pdeathsig` from one locked spawner goroutine, because the signal fires when the creating thread ends (`syscall/exec_linux.go:92-96`;
goose's spawner thread, `crates/oi-kit-agent/src/subprocess.rs:84-139@c546eaa1cd`).

* Good, because it is the least code, and it adds no process.
* Good, because it removes the cases Q9, Q10 and Q21 and Q22's supervisor half, and the rows R16, R57, R58, R59, R61, R63, R65 and
  R69 with their macOS hard-kill tests (record pass 3; R60, R62, R64, R66 and R67 stay, for gobble's own ladder and wait).
* Good, because its live group signals are as reuse-safe as a supervisor's: gobble waits for the leader without reaping it
  (`unix.Waitid` with `WNOWAIT`; `kqueue` `NOTE_EXIT`) before the group signals (R40).
* Neutral, because it costs no model call.
* Bad, because `Pdeathsig` reaches the leader only, and not a leader whose set-user-ID or file-capability exec cleared it: on Linux
  the rest of a crashed gobble's group, and such a leader's group, wait for the next start.
* Bad, because on macOS every tree a crash leaves runs until the next start, which may not come; there a live leader is proven by
  its start time and its group signalled by number after a re-check (Q13.1, Q10's window), and only a group whose leader has gone
  cannot be proven (no environment read, probe) and is only reported.
* Bad, because a locked spawner thread for the process's life is one more Go runtime subtlety to test.

### B. A, plus a supervisor per tool process on macOS only (recommended)

*(Record pass 4: recommended at pass 3; the owner ruled C.)*

* Good, because it closes the gap no harness closes, macOS after a crash, at a cost paid only on macOS: about 43 ms per tree start
  and 13 MiB `phys_footprint` per live tree (Probes).
* Good, because it keeps Linux on the kernel's own mechanism at no process cost, and follows the shape the owner ruled for the fleet's
  own Go (magic-cli-remote 0246 S30: Linux by `Pdeathsig`, Windows by its job, macOS by a watchdog per child).
* Good, because reuse-safety does not depend on the supervisor: gobble on Linux and the supervisor on macOS both reap the leader only
  after the last group signal (R40).
* Neutral, because it costs no model call.
* Bad, because Linux keeps A's gap: group members beyond the leader, and a leader whose set-user-ID or file-capability exec cleared
  `Pdeathsig`, outlive a crash until the next start, where Q13 proves them by token or by the leader's start time.
* Bad, because gobble parks one OS thread per live Linux tree in its blocking `waitid(WNOWAIT)`, a stdio server's for its session.
  *(Record pass 4: so does every option, and the code as built, in the wait on each direct child; not a cost of B's alone.)*
* Bad, because there are two Unix ladder runners to test, gobble on Linux and the supervisor on macOS, though they share the ladder's
  code and the supervisor builds and can be tested on Linux too.

### C. A supervisor per tool process on every Unix

*(Record pass 4: chosen by the owner, 2026-12-10, "C: supervisor everywhere".)*

* Good, because a crash or SIGKILL of gobble ends every group member live, on both Unix systems, and on Linux a leader whose
  set-user-ID or file-capability exec cleared `Pdeathsig`, where the user may signal it.
* Good, because on Linux, as a subreaper (R63, folded into C at record pass 3), it can end processes that left the group, even with a
  cleared environment.
* Good, because one ladder runner, the supervisor, serves every Unix tree, and gobble parks no thread per tree.
  *(Record pass 4: the second half does not hold: gobble's wait on each supervisor parks one, as its wait on each tool does today.)*
* Neutral, because it costs no model call, and its reuse-safety equals B's.
* Bad, because on Linux it costs about 21 ms more per tree start and 8.3 MiB private memory per live tree, a stdio server's for its
  session's whole life, where B pays no process (Probes).
* Bad, because the supervisor itself can be killed alone (Q10) or fail to start (Q9) on Linux too, and those paths need their own
  handling there.

### D. One watchdog process per gobble process

gobble starts one helper at its first tool run, in a session of its own, holding one pipe; gobble registers each tree's group id and
start time with it over the pipe, and at end of file it runs the ladder on every registered group.

* Good, because it costs one extra process per gobble, about 8.3 MiB private on Linux and 13 MiB on macOS once (Probes), not one per
  tool run.
* Good, because the tools' start, streams and exit status are unchanged.
* Neutral, because it costs no model call.
* Bad, because after gobble's death it signals groups by number, as a process that is no tool's parent, so each group must be proven
  first, and on macOS a group whose leader has gone cannot be proven (no environment read).
* Bad, because it cannot reach a process that left the group, on either system: it is no process's parent.
* Bad, because a registration still in flight when gobble dies leaves its tree unregistered, and the watchdog is one more process that
  can itself be killed for all of them at once.

## More Information

### Probes

Throwaway Go programs and one Python call, written and run on 2026-12-10 in a scratch directory outside the repository, never
committed. Hosts: the Mac host (darwin/arm64, 10 CPUs, Darwin 27.2) and the Linux host `run-on-host --need linux` chose: WSL2 Ubuntu
24.04 on the Windows laptop (linux/amd64, 32 CPUs), at pass 2 and again at record pass 3, for the supervisor's cost and the zombie
group, since `pick-host` scored the native Linux host, which was busy, below it; the native Linux host (4 CPUs) for the facts probe.
WSL2 runs a real Linux kernel, so the signal, zombie, pidfd and memory facts carry over; start times on the 4-CPU native host may be
somewhat higher. go1.27.4 throughout, `go run`.

**The supervisor's cost.** Method: the program re-executes itself in a supervisor mode chosen by an environment variable, holding
descriptor 3 (a pipe from the parent, read for end of file) and descriptor 4 (a pipe to the parent), marking both close-on-exec. The
supervisor writes `boot` first thing in `main`, after every package's initialisation, then starts `sleep 30` in its own group and
writes `ready <pid>`. The parent times from `Start` to each line. It reads the supervisor's RSS with `ps -o rss=` 300 ms after
`ready`, and on Linux its PSS from `/proc/<pid>/smaps_rollup`. It then closes the pipe, and times until the supervisor has SIGKILLed
its group and been reaped. The baseline is a direct `sleep 30` `Start`. There were 40 runs after one warm-up run. Two builds: the
minimal program; and the same program built inside a scratch clone of gobble-cli at `cb50112`, importing `internal/cli` for its side
effects, so it links and initialises every package the gobble binary does, as a supervisor dispatched before `cli.Main` would.

**Private memory, record pass 3.** Resident size counts every resident page, the binary's text included, which gobble and every
supervisor of the same file share; proportional size splits that text with the probe's parent, the same executable, so neither is
the cost of one more supervisor. Pass 3 adds the private memory, read at the same moment as the RSS: on Linux `Private_Clean` plus
`Private_Dirty` from `/proc/<pid>/smaps_rollup`; on macOS `phys_footprint`, read from the header line of `footprint <pid>` (which
worked unprivileged for a child of the same user; `vmmap --summary` was not needed). `footprint` prints whole megabytes above
10 MB, so the macOS gobble-sized figure has that resolution. The probe's parent is the same executable as its supervisor, as gobble
is its own supervisor's, so text pages it shares are not counted as private. Every figure in the table is pass 3's, from runs of 40
after one warm-up; the Mac host carried a load average near 9 on 10 CPUs from another build, which shows in its start times, not
in memory.

| Build | Host | Binary | Start overhead over a direct child, median (p90, max) | Private per tree, median | RSS, median | PSS, median | Teardown, median |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| minimal | macOS | 1.9 MB | 15.2 ms (19.7, 22.4) | 2.9 MiB `phys_footprint` | 4.5 MiB | n/a | 1.2 ms |
| minimal | Linux | 2.0 MB | 1.1 ms (1.3, 1.6) | 1.1 MiB (clean 0, dirty 1.1) | 2.9 MiB | 2.0 MiB | 0.5 ms |
| gobble-sized | macOS | 17.9 MB | 43.2 ms (55.4, 66.5) | 13 MiB `phys_footprint` | 22.7 MiB | n/a | 1.2 ms |
| gobble-sized | Linux | 19.0 MB | 21.5 ms (24.5, 25.9) | 8.3 MiB (clean 0, dirty 8.3) | 21.3 MiB | 14.1 MiB | 1.1 ms |

Pass 2's start overheads on the same hosts were 12.1 ms (p90 20.7) and 44.1 ms (p90 99.1, max 207.7) on macOS, 1.1 ms and 19.1 ms
(p90 21.0) on Linux; its RSS and PSS agree with pass 3's. The private figure on Linux matches what pass 2's own RSS and PSS implied
(RSS = U + S and PSS = U + S/2 give U about 8 MiB). The direct child's own start was 1.7 to 1.8 ms on macOS and 0.14 to 0.15 ms on Linux (medians). The gap between the two builds is gobble's package
initialisation, which every re-exec of the gobble binary pays whatever it dispatches to; a separate small binary would cost the
minimal row, at the price Q21 option 3 names.

**The facts.**

* A goroutine blocked writing 4 MiB to a pipe whose reader never reads returns `file already closed` 52 µs (macOS) and 123 µs (Linux)
  after another goroutine closes the write end.
* A group whose only process is its exited, unreaped leader: `kill(-pgid, 0)` succeeds on Linux (the leader's state `Z`) and fails
  with `EPERM` on macOS (`p_stat` 5); after the reap both give `ESRCH`. A group with a zombie leader and a live member: `kill(-pgid,
  SIGTERM)` succeeds on both and the member ends.
* darwin `kqueue` `EVFILT_PROC` `NOTE_EXIT`, re-probed at record pass 3: a child (`true`, in its own group) is polled until
  `ps -o stat=` shows `Z` and `kern.proc.pid` gives `p_stat` 5, then attached with `EV_ADD | EV_ONESHOT`. In five trials of five,
  `Kevent` returns at once one event with `EV_ERROR` set (flags `0x4011`) and data 3, `ESRCH`; the child is still `Z` afterwards. A
  reaped pid gives the same event. A live child (`sleep 0.5`) fires at its exit, flags `0x8031`, data 0. Pass 2's "on an exited,
  unreaped child it fires at once" attached right after `Start`, before the child had exited, and saw the live case.
* darwin `unix.SysctlKinfoProcSlice("kern.proc.pgrp", pgid)` lists the group's member.
* darwin environment: for a child of the same user started with a token in its environment, `unix.SysctlRaw("kern.procargs2", pid)`
  returns 28 bytes without it; a direct `sysctl` of `{CTL_KERN, KERN_PROCARGS2, pid}` with a 1 MiB buffer returns the same 28
  bytes; `ps eww -o pid=,pgid=,command=` prints no environment.
* Linux `unix.PidfdOpen` on the probe's own pid returns a descriptor.

### Q21 research, record pass 4

The owner's ruling asks for option 1 "optimized", aligned with the fleet's platform and SDK idioms, more resource-efficient and
harder, with changes to the SDK if they make it right; on 2026-12-16 the SDK is acp-go-sdk2. Read for it: acp-go-sdk2 at `v1.38.0`
(its checkout five commits past the tag, none in `internal/`, `agentproc/` or `clienthost/`), its `internal/proctree` and
`agentproc`, and its records 0019, 0023, 0026, 0027, 0029, 0030, 0038, 0039, 0041, 0044, 0050 and 0057 (acp-go-sdk2 repository); the
coordinator's report `0004-REPORT-tool-process-management-across-agent-harnesses.md`; go1.27.5's `os`, `os/exec` and `syscall`;
`golang.org/x/sys` `v0.49.0`.

**What acp-go-sdk2 has.** `internal/proctree` (316 lines) is used by `agentproc` and `clienthost` only. On Unix, `Prepare` sets
`Setpgid` unless the caller set `Setsid` ("Setsid does as much") and refuses a shared `Pgid`; `SetDeathSignal` sets `Pdeathsig`
SIGKILL on Linux and FreeBSD unless the caller chose one; `Tree.Terminate` and `Tree.Kill` signal the group, `Kill` the process too,
and `End` SIGKILLs the group by number once the process has exited (`internal/proctree/tree_unix.go:19-80@v1.38.0`;
`deathsig_pdeathsig.go:7-15@v1.38.0`). On Windows, `Prepare` adds `CREATE_SUSPENDED`; `Attach` makes a job with
`JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE | JOB_OBJECT_LIMIT_BREAKAWAY_OK`, assigns through `os.Process.WithHandle`, and resumes by a thread
snapshot; `AttachDelay` is its test seam (`tree_windows.go:25-136@v1.38.0`). `agentproc.Start` starts the agent from a goroutine
locked to its OS thread until `Cmd.Wait` returns, "since Linux sends a Pdeathsig when the thread that started the child ends"
(`agentproc/agentproc.go:177-179@v1.38.0`, its `run` at `:264-288@v1.38.0`). Its records decide: `Pdeathsig` SIGKILL by default and the locked start "always, on
every platform", at "one OS thread reserved to each running agent" (0029-MADR, its decided table and specification); the job allows
breakaway (0030-MADR, W-a); the tree code moved to `internal/proctree` "unchanged" so `clienthost` can share it (0027-MADR, as amended
by 0041); an exported primitive declined, "the tree primitive is not ACP's" (0041-MADR, "Not chosen", kept so by its 0042
amendment); `waitid` `WNOWAIT` in `Close` refused "for a test's margin" (0057-MADR, O1). 0029-MADR also states acp-go-sdk2's own gap:
on Linux a process the agent starts "ends with the client only by its input's end", and on macOS "the input's end alone".

**What it means for gobble.**

* *Align with the fleet's idiom.* The Linux death signal and its locked start are the fleet's decided practice; gobble keeps them
  for every tree that has no supervisor (R71), and none under a supervisor, whose ladder at end of file must not be pre-empted (R3).
  gobble's job keeps no breakaway (R4), which differs from acp-go-sdk2's: an export needs an option for it (R5).
* *The thread is free.* Go's `os.Process.Wait` is a blocking `waitid(P_PIDFD, …, WEXITED)` on Linux (`os/pidfd_linux.go:83-108`) and
  a blocking `wait4` on darwin (`os/exec_unix.go:63-64`), which has no `blockUntilWaitable` (`os/wait_unimp.go:5-20`); a blocking
  system call holds its OS thread. So every running tool already holds one thread in gobble today, and the locked start, which keeps
  that same goroutine until the reap, adds none. Pass 3's "B parks one OS thread per live tree, C none" was wrong (Facts that did not
  hold).
* *A thread-free wait, considered and not taken.* A pidfd opened with `PIDFD_NONBLOCK` (`x/sys/unix`, `0x800`) is readable at the
  process's exit and could wait on the runtime's poller; on darwin one `kqueue` could watch every child. Each saves a parked thread,
  a few KiB and no process, at more platform code in the path every stop takes. Not taken: the thread is not the cost that matters.
* *Where C's cost is.* The minimal supervisor costs 1.1 MiB private and 1.1 ms on Linux, 2.9 MiB and 15 ms on macOS; the gobble-sized
  one 8.3 MiB and 21.5 ms, 13 MiB and 43 ms (Probes). The difference is every linked package's initialisation, which any re-exec of
  the gobble binary pays before `main` runs. R70 takes three measures that need no second binary: gobble's own heavy initialisers
  made lazy (found by `GODEBUG=inittrace=1`, which also shortens gobble's own start), `GOMAXPROCS` 1 in the supervisor, and its heap
  returned to the system once after the dispatch. How much they save is not known until P0 measures it; no figure is claimed.
* *One supervisor per gobble, considered and not taken.* A single supervisor that is every tree's parent, a spawn server receiving
  each tree's streams by `SCM_RIGHTS`, would cost one process per gobble (8.3 MiB or 13 MiB once) and a message per start, and, as a
  parent and a subreaper, would keep C's guarantees where D's watchdog could not. Not taken: the owner ruled "a supervisor per tool
  process"; its loss, by a bug or a signal, leaves every tree unsupervised at once, against the hardening the ruling asks; and it
  needs descriptor passing and a multiplexed protocol in place of R57's. If R70's measurements leave the per-tree cost too high,
  this is the alternative to put to the owner.
* *Kernel mechanisms, not taken.* A cgroup's `cgroup.kill` (Go starts a child in a cgroup through `SysProcAttr.UseCgroupFD`,
  `syscall/exec_linux.go:107-108`) would end a Linux tree with its escapers, but needs a delegated cgroup; a PID namespace changes what
  the tool sees and depends on host policy; acp-go-sdk2's 0029-MADR set both aside for the same reasons. gobble as a Linux subreaper,
  adopting a dead supervisor's tree, would have to reap adopted processes outside `os/exec`, racing its own waits.
* *Hardening.* `WithHandle` replaces Windows' `OpenProcess` by pid (R5); the ladder reaps only after its last group signal (R40),
  where acp-go-sdk2's `End` signals by number after the reap; darwin's signals follow R39's mutex, since `os.Process.Signal` races
  `Wait` there.
* *What belongs in acp-go-sdk2.* The tree start is the fleet's already. The ladder primitives and the supervisor would serve
  acp-go-sdk2's own `agentproc` gap and magic-cli-remote's decided S30 watchdog as much as gobble; the registry, the ledger, the
  sweep, the views and the bounds are gobble's product. How far the export goes is Q25, with its costs; every option needs an
  acp-go-sdk2 record and the owner's tag first, which this record names as a prerequisite and does not write.

### Records this changes

* **0076-MADR Amendment 41** ([0076-MADR](0076-MADR-minion-sub-agents-on-any-model-over-in-process-acp.md)): by the owner's split
  ruling, its tool-process rows move here and it keeps pointers. The mapping:

  | 0076 row or case | Here |
  | :--- | :--- |
  | R450, Q213 (scope) | R1 (the mechanics, decided), R2 and Q1 (the views and stuck runs) |
  | R451 (a cancelled shell command) | R26 |
  | R452, Q214 (members outliving the leader) | R7, Q4, R62, R67; the review's case C folded in |
  | R453, Q215 (a `Run` not returned) | R15, Q8, R58 |
  | R454, Q216 (the client terminal) | R9, Q6; the review's case I folded in |
  | R455 (an MCP call) | R10 (decided), R11 and Q7 (the blocked write it missed), R12 |
  | R456 (Windows jobs) | R4, R5 and Q2 |
  | R457, Q217 (identification and views) | R48, R49, R64, Q19, Q20 |
  | R458, Q218 (Unix orphans, pid reuse) | Q0, R33, R34, R42, R47, R50, Q13; the review's case G as R43 to R46, Q15, Q17 and Q22 (pass 2's Q16 is R44 and its Q18 is in Q17 since record pass 3); case H as R40 |
  | R462 (background commands) | R21 |
  | R463, Q219 (where built) | R56 |
  | the review's B1 and case A (the exit set) | R31, R32, Q12 |
  | the review's B4 and case F (MCP write) | R11, Q7 |
  | the review's case B (escapers) | R8, Q5, R63 |

  The minion rows, R446 to R449, R459 to R461, R464 and R465, and the review's cases D and E, stay in Amendment 41. Two of this
  record's options touch its rows: Q8 option 2 would end R447's `stopping` early, and Q20 names a stuck call in R419's expiry warning
  and the `<minions>` list.
* **This record's pass 1 review** (its blockers and missing cases, scratch files of the coordinator's session): B1 → R16, R57; B2 →
  R57, R54, R13; B3 → R58; B4 → Q21 (R59); B5 → F10, Q0; B6 → R32, R33, Confirmation; M1 → R57; M2 → R58; M3 → Q21; M4 → Q22; M5 →
  R61; M6 → R62; M7 → R63; M8 → Q11; M9 → R64.
* **0037-MADR** ([0037-MADR](0037-MADR-hardening-integrity-and-performance.md)): its "noted and not taken" item at `:390` gets a dated
  note pointing to Q4's ruling.
* **0005-MADR X2** ([0005-MADR](0005-MADR-v1-feature-scope.md)): X2's own MADR builds its jobs on this registry, a job being a `Kind`
  with the lifetime `session`; this record adds no job and no tool.
* **0002-PLAN Phase 8 and 0031-MADR**: a dated note on decision 2's sub-bullet and on 0031-MADR's finding ~~if Q2 rules option 1~~ *(record pass 5: Q2 ruled the export; the notes land in P6, with R5)* *(record pass 8: in P3, into which P6 is merged)* (the
  Windows race closed; decision 2 itself, the kill-on-close job, stands).
* **0018-MADR D17**: unchanged; the MCP stop's timings hold and reach the supervisor as arguments (R13, R54).
* **API and `acpext`**: Q11 option 1 adds an exported interface and field to the stable `tool` (`tool.Env`) and a field to the beta
  `mcpclient.Options`, all additive; Q21 option 1 adds a new beta package, `tool/supervise`, exporting `IfAsked`, with its entry in
  0004-MADR's package map and an archtest rule. No gate reports either before v1.0.0: `make apidiff` is a no-op below it
  (`Makefile:320-326`), and the latest tag is `v0.12.0`. Q19 option 1 changes only the text of `/usage` and `_gobble/usage`, not `acpext`; Q19
  option 2 would add an `acpext` method, tagged before the root uses it. No `acpext` change is recommended. *(Record pass 4: the latest
  tag is `v0.13.0`; the owner ruled Q11 the hybrid (R24) and Q19 option 2, so `acpext` changes (R48, R72).)*
* **Follow-ups, not rows**: the as-built tests `TestBashTimeoutStopsTheTree` and `TestBashCancel` (`tool/builtin/shell_test.go:90`,
  `:96`, `:125`), `TestStopLeavesNoOrphan` (`mcpclient/proc_test.go:126`, `:138`) and `proctree`'s `gone` (`internal/proctree/tree_test.go:70-79`)
  decide by elapsed time; no decided row here rests on them, and their rewrite to the order-and-end-of-file shape is a follow-up.
  R22's `models.json` command is another.
* **Docs, in the same phase as the code**: `docs/architecture.md` (~~the spawner,~~ *(record pass 5: no spawner under C; the unsupervised path's locked start, R71)* the supervisor, the registry, the ledger), the user
  guides that describe `/usage` and stopping a command, the SDK docs of the hook (Q21), and what macOS cannot reach (Q5, Q13).

* **Record pass 4's pointers (2026-12-16):**
  * **0076-MADR R419** ([0076-MADR](0076-MADR-minion-sub-agents-on-any-model-over-in-process-acp.md), "R419"): R49 changes the
    report R419 decides; 0076's writer adds a dated pointer on R419 naming this record's R49 before 0087's views phase. This record
    does not edit 0076. *(Record pass 8, 2026-12-19: R419's report is retired by 0089's X5; the pointer goes on the 0089 rows Q26's
    ruling names, 0089's writer's, before P5.)* *(Later in pass 8, Q26 ruled: the pointer is on 0089-MADR's L3 and T11 rows, dated 2026-12-19.)*
  * **0076 P7**: 0087's P0 and P1 run after 0076 P6b (`fbf1679`) and before 0076 P7 (the owner, 2026-12-16); 0076's writer records
    the order as 0076-MADR R467, in the tree and uncommitted at this pass, with P7's entry check that 0087 P1's commit is an ancestor of
    P7's base. This record does not edit 0076.
  * **acp-go-sdk2**: a record of its own, then the owner's tag, before gobble requires the export (R5) and, under R75's options 1 and
    2, before 0087's supervisor phase. Not written here.
  * **`acpext`**: R48's method and type in an `acpext` change, tagged before the root uses it; the tag is the next free minor one, by
    0086-MADR D21's rule (R72). 0086 P1, parked, also wants `acpext/v0.8.0`; whichever tags first takes it, the other the next free
    minor tag.
  * **0005-MADR** ([0005-MADR](0005-MADR-v1-feature-scope.md)): its `/ps` (`:48`, `:130`, `:322`) is R48's command, which X2's record
    extends with its `Kind` (R72); a dated note there in the views phase.
  * **0004-MADR's package map and `internal/archtest`**: `internal/procreg` (R24) and, under R75's option 2 or 3, `tool/supervise`;
    under option 1, gobble's import of the acp-go-sdk2 package. In the phase that adds each. *(Record pass 5: option 1 ruled, so no `tool/supervise`.)*
* **Record pass 7's pointers (2026-12-18):**
  * **0089 supersedes 0076** (0089-MADR and 0089-PLAN, 2026-12-17). Every "the PLAN follows 0076 P15" reads 0089 P14; the R15 guard sits with 0089 P6; rows R19, R23, R28, R30, R48, R49 and R51 are annotated, ~~none re-decided~~ [record pass 8: R28 and R30 re-decided, R49 re-opened as Q26]. 0076-MADR and 0076-PLAN remain as history.
  * **0064-MADR and 0064-PLAN** (acp-go-sdk2, 2026-12-18, `proposed`, uncommitted at this pass): R75's and R76's execution vehicle — the exported `proctree` package, the moved ladder and plants, the supervisor and the hook. Gobble-cli's P3 consumes the tag; ~~P6 consumes the same tag~~ [record pass 8: P6 is merged into P3].
  * **go-shared**: `scripts/check_claims.py` is landed (~~`313ca28`, its Amendment R accepted~~ [record pass 8: added at `edded0b`, 2026-12-16; its symbol mode, Amendment R's P3c, at `8c381df`, 2026-12-19; `313ca28` is the records commit that accepted Amendment R]); the g10 gate this record names is available from P2.
  * **gobble-cli**: `1a9ae0f` (`main`, clean); P1 committed as `5cc4f77`; latest tag `v0.13.0`; acpext `v0.7.0`.
  * ~~No row, test or plant changed at pass 7; the changes are annotations, pins and pointers.~~ [record pass 8: true of pass 7's own edits, but R28 and R30 already rested on what 0089 deletes; see "Record pass 8, 2026-12-19".]

* **Record pass 5's pointers (2026-12-16):**
  * **0076 P7** ([0076-PLAN](0076-PLAN-minion-sub-agents-on-any-model-over-in-process-acp.md), P7, "Tests, reconciled with what is
    built"): R15's test, `TestEveryKindReturnsAfterCancel_0087`, and PL15 observe `agent`'s loop, each call's `ToolEnd` after its
    `Run` (`agent/agent.go:1262`), which P7's batch in `runTools` (`:1153`) rewrites. 0087 P1 builds the test before 0076 P7 starts
    (R56); 0076 P7 must keep it green and PL15 caught, and 0076's writer adds R15 to P7's guard list. This record does not edit 0076.
  * **acp-go-sdk2's record** (R75, R76): R75's exports with the no-breakaway option; the moved plants, each with a test that catches
    it under the row's test name or a mapping of names; the recording hook P1's tests use, as a seam; the host's parameters (R75); its
    PLAN runs the moved tests and plants on the Linux machine and this macOS machine before the owner's tag. Not written here.
  * **0004-MADR's package map**: no `tool/supervise` (R75); gobble's import of the export at P3; `internal/proctree`'s `KillGrace`
    and `WaitDelay` (P1); R73's `Scope.Log` on `tool`'s scope interface (P2).

### Sources

* The coordinator's report, `docs/reports/0004-REPORT-tool-process-management-across-agent-harnesses.md` in the coordinator
  repository, dated 2026-12-10: the comparison of seven harnesses and gobble by mechanism, the best mechanism for each problem, its
  mapping to Go, and the candidate design with its alternatives A, B and C, recommending B. Every upstream citation here is one it
  verified.
* Its three research files, `research-procs-codex-grok.md`, `research-procs-opencode-kilo.md` and `research-procs-goose-qwen-pi.md`,
  scratch files of the coordinator's session, not committed.
* 0076 Amendment 41's pass 2 open rows and their missing-case review, and this record's pass 1 review, scratch files of the same
  session.
* magic-cli-remote `docs/decisions/0246-MADR-take-provider-auth-types-from-the-sdk-auth-contract-in-one-cut-over.md` at `19b91e6f`,
  row S30 and its record passes 3 and 4: the decided, unbuilt watchdog per child, macOS-only.
* The probes above.

### Facts from the sources that did not hold

*(2026-12-22, record pass 9: two more, a Linux `Z` and a job's active count at 0, under "Amendment, 2026-12-22 (thread-aware liveness, record pass 9)".)*

* 0076's R455, "An MCP call is never a stuck tool run": the request is written before the call awaits, and the write blocks on a full
  pipe past the cancel (F5).
* 0076's Q218 option 1, the macOS environment read "through `KERN_PROCARGS2` through `golang.org/x/sys/unix`, already required": `x/sys`
  `v0.49.0` has no such constant, and on Darwin 27.2 neither `kern.procargs2` nor `ps eww` returns another process's environment
  (probes). The report's "whether it resolves by name is not verified" is settled: it resolves, and gives no environment.
* The report's "Sending the sweep before `Wait` reaps the leader is not possible through `os/exec`": a process can be waited for
  without being reaped, `waitid` with `WNOWAIT` on Linux and `kqueue` `NOTE_EXIT` on darwin, both in `x/sys`, before `cmd.Wait` reaps
  it. R40 pins the order.
* 0076's table, "a file tool … blocked in one system call (a FIFO, …)": a FIFO does not block a read (R14); a hung mount still can.
* 0076's table, the shell row's "At a close, `Agent.Close`: as a cancel": `Agent.Close` cancels minion turns only
  (`acpserver/minion.go:220`; 201 at `cb50112`); a root's turn ends with the connection (F8).
* This record's pass 1, corrected at pass 2:
  * R16's "resets that signal's disposition and raises it on itself": `signal.Reset` restores the runtime's handler, under which a
    raised SIGQUIT, SIGABRT or SIGSEGV dumps a goroutine stack and exits 2, and SIGUSR1 or SIGPIPE is ignored (R16, R57).
  * R39's "an unreaped child's `os.Process` … cannot reach a reused pid", stated for every Unix: true on Linux through the pidfd;
    on darwin `Signal` races `Wait` (Go issue 13987).
  * F10's and the outcome's reading of magic-cli-remote 0246 S30 as C's shape: it is B's.
  * Q4's "waits while live members remain", read by a group signal of 0: a zombie leader keeps it true on Linux, and makes it fail
    with `EPERM` on macOS (R67).
  * Q14's premise that `EPERM` means another user's member: on macOS a zombie-only group gives it too.
  * Q19's `UsageResult` at `acpext/methods.go:22`: that line is `MethodUsage`; the type is at `acpext/types.go:227`.
  * The review's "an attach on a child that has already exited may fail with ESRCH": an exited, unreaped child fires at once; only a
    reaped pid gives `ESRCH`, as an `EV_ERROR` event (R66). *(Withdrawn at record pass 3: the review was right. Pass 2's probe
    attached before the child had exited; a confirmed zombie gives `ESRCH`, as an `EV_ERROR` event, as a reaped pid does (Probes,
    R66).)*
* This record's pass 2, corrected at record pass 3:
  * Its supervisor memory, 20 MiB resident (14 MiB proportional) on Linux and 23 MiB resident on macOS per live tree, and Q0's
    "80 MiB resident, 57 MiB proportional" for four stdio servers: resident and proportional sizes count text shared with gobble.
    Private memory is 8.3 MiB on Linux and 13 MiB `phys_footprint` on macOS; four servers hold about 33 MiB on Linux under C.
  * Q0's "what C adds over B, exactly": it left out a leader whose set-user-ID or file-capability exec clears `Pdeathsig`, and
    B's parked thread per live Linux tree; it said "on Linux nothing per tree".
  * A's cost, "a group whose leader has gone cannot be proven on macOS", read as every macOS crash orphan: a live leader is proven at
    the next start by its start time; only a leaderless group is report-only.
  * The "fires at once on an exited, unreaped child" kqueue fact, above.
  * "`apidiff` reports" Q11's and Q21's exported changes: it is a no-op below v1.0.0.
* This record's pass 3, corrected at record pass 4:
  * Q0's fourth item for C, "no OS thread per tree in gobble", and B's cost "one parked OS thread per live tree": gobble's wait on
    each direct child holds one OS thread under every option, as `cmd.Wait` does today on both Unix systems (`os/pidfd_linux.go:83-108`;
    `os/exec_unix.go:63-64`); under C gobble still waits on each supervisor ("Q21 research, record pass 4").
  * F8's "`Agent.Close` … waits only for minion turns" and the 0076 fact above it: at `3e16518` `Agent.Close` ends each link's runs
    (`endRuns`) and then the minion turns (`endTurns`), within one `closeWait` deadline (`acpserver/agent.go:572-577`).
  * "The latest tag is `v0.12.0`" (Q11, the API bullet): `v0.13.0`.
  * Q21 option 1's "an SDK host that does not call it keeps today's behaviour on macOS": under C, on Linux too, with R71's death
    signal on Linux.

### The PLAN

~~Not written: the owner asked for the MADR only. Once the cases are ruled and this record accepted, its PLAN takes this number and
slug, re-grounds the cited lines, repeats and extends the probes first, maps one test to each decided row, and states each phase's
exit: no blocker, every row tested, every plant caught.~~

*(2026-12-16, record pass 4: written, [0087-PLAN-identify-and-clean-up-stuck-and-orphaned-tool-runs-with-a-registry-and-supervisors.md](0087-PLAN-identify-and-clean-up-stuck-and-orphaned-tool-runs-with-a-registry-and-supervisors.md), `proposed`, split as the owner ruled.)* *(2026-12-16, record pass 5: amended with this pass; 84 decided rows mapped.)*

### Record pass 6, 2026-12-16

Two changes, no new row. Each is a dated annotation in its row; text replaced is struck through.

* **R8 and R55, the owner, 2026-12-16: "Keep the ended entry (Recommended)".** The question put: an unsupervised Linux tree (Q9's fallback path) that ends
  while gobble is running leaves an escaped child (`nohup x &`) that no later sweep finds, because R55 deleted the entry at the
  tree's end. The ruling keeps that tree's entry, marked ended, so the next start's sweep finds the escaper by its token. Scope, from
  the ruling's words and the code paths: only an unsupervised Linux tree on the fallback path, since a supervised tree's escaper is the
  subreaper's, live (R63), and on macOS no escaper can be found by token at all (R8). The kept entry is removed once the next
  start's sweep has run its token scan on it (R8, R55); with the owner's directory (R55) when that sweep finds the owner dead. The
  consequences, as the owner was told: an escaper lives until gobble's next start, and the sweep may end a daemon the user meant to
  keep (R7's "`nohup x &` ends with its command"). A further cost, stated here and not ruled on: those ended entries accumulate
  while the owning gobble lives. Test `TestEndedUnsupervisedEntryFindsEscaper_0087`, plants PL8c and PL8d.
* **R81, a fact fix.** On macOS `kern.uuid` is the kernel build's id, not the machine's. The id is `IOPlatformUUID` through
  `gethostuuid(2)`; `golang.org/x/sys` has no wrapper (listed "TODO: wrap"), so the call is `syscall.Syscall` on
  `unix.SYS_GETHOSTUUID`; no dependency is added. Test case "same kernel UUID, other host UUID", plant PL81c; P0 probes the read.

### Amendment, 2026-12-16 (P0 pass 1's stop)

P0 pass 1 stopped at its step 5 (the PLAN's execution record, "1. P0, pass 1"): its Windows probe contradicted PL11b's premise. This
amendment is dated and adds no row; text replaced is struck through in place, in R11, Q7 option 1 and the ruling table.

* **R11 and Q7, the owner, 2026-12-16, on P0's deviation: "Unix order on Windows too".** The question put: on the Windows laptop,
  closing stdin wakes a blocked 4 MiB pipe write at once (3 of 3) and terminating the job wakes it in 0.7 to 1.2 ms (3 of 3);
  PL11b assumed a close does not wake it, so it can never be caught there. The options: "Amend R11, withdraw PL11b (Recommended)"
  (keep job-first); "Unix order on Windows too" (close stdin first, then the job, on every OS; changes the behaviour Q7's ruling
  set; about 5 lines fewer in P1; PL11b replaced by a plant that is caught); "Probe further first". The owner chose the second.
* **What changes.** The stop's order is the same on every OS: stdin closed first, then the tree stopped as R13 (the ladder on Unix;
  on Windows, R4's job terminated). R11's Windows sentence and Q7 option 1's Windows sentence are struck, with the probe's figures.
  The tests of R11 gain an order assertion read from a recording seam in `mcpclient`'s stop, present on every OS, and PL11b is
  replaced: it is now the order inverted, with PL11c, the close removed; both fail on every OS at that assertion, which does not
  depend on whether the close or the stop wakes the real write. PL11a is unchanged and was always catchable on every OS.
* **Q7's "Stop the server" ruling is refined by this ruling, not withdrawn.** The stop still arms `context.AfterFunc`, still stops
  the server `killGrace` after the call's cancel or timeout, and every other call on that server still fails with it. Only the
  Windows order moves, from job-first to stdin-first.
* **Dated notes owed by P0 pass 1, now written.** R77, R78 and R79: "not taken", each with P0's figures, in their rows;
  `github.com/mattn/go-runewidth`'s initialiser (24 ms on macOS, 31 ms on Linux) is reported, not changed, per R79, in R79's note;
  the 0086 citation `:251` is now `:255` (committed), in R72's cell. The "Windows pipes" fact under "The tools Go and `x/sys` give" is annotated with the probe's result.
* **Counts.** No row is added or removed: 84 decided rows, none open; `docs/README.md`'s row for this record is unchanged.

### Amendment, 2026-12-16 (P1 pass 2's review)

P1 pass 2 was built and reviewed (the PLAN's execution record, "3. P1, pass 2"). The review found no blocker; it named two cases no
row decided. The owner ruled on both, and each is a decided row, built in P2, under "Each OS" after R84:

* **R91, the owner, 2026-12-16: "New 0087 row, built in P2 (Recommended)".** When a command's processes survive SIGKILL (R84), its
  result gives the leader's real exit status, or `unknown` while the leader still runs, never an invented 0. Linux reads it from the
  `waitid` result P1 discards (`internal/proctree/tree_linux.go:19`), macOS from `NOTE_EXITSTATUS`. P1 passes `End`'s nil error
  (`tool/builtin/shell.go:124`), so its status line reads `[exit status 0]` (`:216`).
* **R92, the owner, 2026-12-16: "New row, built in P2 (Recommended)".** On Windows, `End`'s wait for the leader after
  `TerminateJobObject` (`internal/proctree/tree_windows.go:111`) is bounded by `WaitDelay`; a leader still there after it is reported
  as a survivor and reaped off the call, as R84 does on Unix.
* **The owner's ruling on the review as a whole, quoted exactly: "Fix both, re-run, commit and push (Recommended)".** Its test fix and
  the PLAN's wording on tags are P1's, in its execution record; P2's follow-up notes from the review are in the PLAN's P2.
* **Counts.** 92 rows: 86 decided, 6 out of scope, 0 open (pass 5 had 90: 84 decided). The PLAN's map gains R91 and R92 (86 lines).
  `docs/README.md`'s row for this record, which quotes pass 5's counts, is left to its writer.

### Record pass 8, 2026-12-19

Records only: this MADR, its PLAN, two notes in 0089-PLAN and `docs/README.md`; no source, test or configuration file. Base:
gobble-cli `1a9ae0f` with pass 7's uncommitted edits to this pair and the index, kept and corrected. The owner's rulings of
2026-12-19, relayed by the coordinator, each a row or a dated entry:

| Ruling | Where it lands | The owner's ruling, quoted |
| :--- | :--- | :--- |
| Pass 7's facts corrected, its edits kept | the pass 7 notes and pointers here; the PLAN's pass 7 note, pins, Prerequisites, P1 and execution record | "Fix the errors, then commit (Recommended)" |
| R28, R30 and R49, which rest on what 0089 deletes, re-decided now; 0089's RS3 handled in P2 | R28, R30 (re-decided); R49 (open, Q26); R29, R31 (annotated); the PLAN's P2 and map | "Re-decide now in 0087's record pass (Recommended)" |
| R56's order | R56; the PLAN's P2; 0089-PLAN's follow-up for 0087 | "After 0089 P5 (Recommended)" |
| The PLAN's phases | R56, R5's and R76's notes; the PLAN's P3 and P6, map, scope, pins, Prerequisites and rollout | "Merge P6 into P3" |
| Q26, R49: which report tells the model of a stuck call, now that no run expires | R49 (decided); Q26 closed; the PLAN's P5, map and execution record; a pointer on 0089-MADR's L3 and T11 | "Both: abandoned and late reports (Recommended)" |

**Pass 7's facts, each checked with read-only git before it was corrected.** (1) go-shared: `313ca28` changed three files, all records
(Amendment R and its index row); `scripts/check_claims.py` was added at `edded0b` (2026-12-16) and its symbol mode at `8c381df`
(2026-12-19). (2) acp-go-sdk2: `9f34f17` is `v1.38.0-6-g9f34f17`, six commits past `v1.38.0`, not two; one of them, `a439e61`, changes
`go.mod` (the floor to 1.26.12, the toolchain to go1.27.5), CI and `scripts/check_go_pins.py`. (3) The PLAN's P1 was committed as
`5cc4f77` on 2026-12-16, not 2026-12-17. (4) The PLAN's execution record opened "Nothing executed yet. P0 and P1 ran"; P0 ran on
2026-12-16 at base `ab46c97`, its entry committed with P1's code in `5cc4f77`. (5) The PLAN's Prerequisites header still read "State
at `3e16518`". (6) "No row re-decided" did not hold: R28's claim and R30's `endTurns` and `endRuns` are deleted by 0089 (X5; its
deletion table, `acpserver/minion.go` and `acpserver/minionbg.go`), and R49's "a run that expired" names a state 0089 does not have.

**Rows.** R28 is re-decided on 0089's X5, RS3 and its follow-ups for 0087: the claim is gone, and from P2 a stopped run's scope runs
`StopAll` when its stop signal closes (0089 B32), which is how P2 handles RS3; test `TestStopAllJoinsStoppedRun_0087`, plants PL28a and
PL28b, with 0089's B25 and L3 tests in place of 0076's. R30 is re-decided on 0089's close step (7), L6 and L21: the scopes stop after
the trees' `exitWait`; PL30b added. R29 and R31 are annotated, not re-decided: R29's `StopAll` is the close's step (7), or R30's when the
input ends first (0089 L22), and R31's exit figure reads `exitWait` plus 5 s. R49's decided parts stand; which report carries the
sentence is a real choice 0089's text does not make, so R49 is open as Q26, with three options. Only P5 builds R49; P5 waits for Q26's
ruling. Every other row stands as accepted; whether the status line reads `proposed` while R49 is open is put to the owner with Q26. *(Later in pass 8: Q26 is ruled and R49 decided, so no row is open and the status stays `accepted`.)*

**acp-go-sdk2's 0064, as the owner ruled it (relayed by the coordinator), where this record cites the export (R5, R75, R76).** The
exported tree adopts gobble's API, `Attach(*os.Process)`, `Watch` and `End(grace) Report`, and acp-go-sdk2 moves its own `agentproc` and
`clienthost` onto it. acp-go-sdk2's Go floor rises to 1.27, so gobble's `bytes.CutLast` (`internal/proctree/tree_linux.go:70` at
`1a9ae0f`), which go1.26.12 lacks, ports unchanged; gobble's own `go 1.27.5` meets that floor. 0064 has a missing-case review and one
fix pass, then its build and the owner's tag, `v1.39.0` expected. This record's P3 needs that tag, its execution record showing R76's
moved tests green and moved plants caught, and gobble's `go.mod` moved to it from `v1.38.0`; P6's Windows start, now in P3, takes the
same tag. No row of this record changes for it: R75 and R76 already ask for that export, and the API it adopts is the one gobble's P1
built.

**Counts.** 92 rows: 85 decided, 6 out of scope, 1 open (R49, Q26). Pass 7 left 86 decided, 6 out of scope, 0 open. The PLAN maps
the 85 decided rows; R49's line is kept, marked open. *(Later in pass 8, Q26 ruled: 92 rows, 86 decided, 6 out of scope, 0 open; the PLAN maps 86 decided rows, R49's line decided.)*

**Q26 ruled (R49), 2026-12-19, later in this pass.** The owner: **"Both: abandoned and late reports (Recommended)"**. Both the reconciled report of an abandoned run (same process, 0089 L14) and the late report of a `Stopping` run (0089 T11, T13) carry the sentence "its <tool> call `<title>` had not stopped", for a call `stuck` by R64; 0089's L3 abandonment log line replaces the old expiry warning and names the stuck call (log only, R73); a later process's reconcile (L10) carries none. Cost: two report paths in 0087 P5, plus a pointer on 0089's L3 and T11 rows (written in 0089-MADR, 2026-12-19). Test `TestStuckWarningAndReport_0087` (five legs), plants PL49a to PL49d, in the PLAN's P5 and map. Q26 is closed; the state table holds no open row.

### Amendment, 2026-12-21 (acp-go-sdk2 0064 record pass 3)

Records only: this MADR and its PLAN; no source, test or configuration file. acp-go-sdk2's `0064-MADR-export-the-process-tree-and-supervisor.md` (acp-go-sdk2) had its record pass 3 on 2026-12-21; the
owner's rulings of that day, relayed by the coordinator, change what this record asks of the export and move rows, tests and plants to
0064. Each is applied in its row above as dated text, the superseded words struck through and kept. No row is added or removed.

| Ruling | Where it lands | The owner's ruling, quoted |
| :--- | :--- | :--- |
| D1: the survivor's exit status and the bounded Windows wait are built in 0064 | R91, R92 (rows, tests, PL91 and PL92 moved); R76; the PLAN's P2 Files and the map | "Add both to 0064 now (Recommended)" |
| D2: the locked start returns when `End` returns | R71 (`proctree.StartLocked(cmd, opts...) (*Tree, error)`) | "Return when End returns (Recommended)" |
| D3: a proof-gated group ladder in the export | R18 (`proctree.EndGroup`; PL18a and PL18b moved, PL18c added); R76 | "Export a proof-gated group ladder (Recommended)" |
| D4: the supervisor catches every signal, dumps and ladders | R61; R16 and R57 follow | "Catch all, dump, ladder (Recommended)" |
| D5: the host's kill waits twice `WaitDelay` | R58 (PL58b added); R64 | "R58 waits grace + 2×WaitDelay (Recommended)" |
| D6, D7: 0064's own test plan and API-check stance | none here (0064's PLAN and `make api`) | "One host per phase + OS tests (Recommended)"; "Beta, breaks reported (Recommended)" |
| 0064 accepted, and X4b (`Release` waits for `End` on Windows) | none here; P3's Needs name the tag | "Accept; build it (Recommended)"; "Release waits for End (Recommended)" |

**Moved to acp-go-sdk2's `0064-MADR-export-the-process-tree-and-supervisor.md` (acp-go-sdk2).** R91's and R92's ladder code; PL18a, PL18b (as the SDK states it: the proof's result ignored),
PL91 and PL92, each caught in 0064's `0064-PLAN-export-the-process-tree-and-supervisor.md` (acp-go-sdk2) P2 (R76's rule). Tests: R92's `TestWindowsEndBoundedAfterTerminate_0087` maps to the SDK's
`TestWindowsEndBoundedAfterTerminate`; gobble keeps `TestSurvivorStatusReported_0087` (R91) and `TestSupervisorKilledAloneProvesThenLadders_0087`
(R18) as consumer-side integration guards, and adds PL18c. R76's list of moved plants and the archtest `TestLadderMovedToSDK_0087` are
amended in R76's row. `FuzzSupervisorProtocol_0087` (gate g14) lives in the SDK as `FuzzSupervisorProtocol` (0064's name map).

**Where R91's shell test runs.** The coordinator's call, taken here: gobble's P2 does not build R91's status reading, because it
would read a `Report.Status` that only the export, adopted at P3, carries; the shell's reading and `TestSurvivorStatusReported_0087`
move to P3, against the export. R92 has nothing left in P2.

**Dated notes from 0064's review m13 (not owner rulings).**

* R80: `internal/buildinfo.Identity()` returns an `Info` struct whose natural string has spaces (`internal/buildinfo/buildinfo.go:88`);
  0064's `Config.BuildID` must return one token of printable ASCII without spaces, at most 256 bytes, or the supervisor ends before
  `ready` and every tree runs unsupervised. R80 must name the one-token encoding when P3 builds it.
* gobble's own `WaitDelay` (`internal/proctree`, and `tool/builtin/shell.go`'s) duplicates the SDK's exported `proctree.WaitDelay`, on which
  R58's and R64's bounds now depend; P3 uses the SDK's.
* `proctree.Prepare` now returns an error; `mcpclient/proc.go:49` and `tool/builtin/shell.go:92` call it as a statement, so errcheck
  flags them at P3.
* Both packages are named `proctree`; a gobble file that imports both needs an alias.

**Counts.** 92 rows: 86 decided, 6 out of scope, 0 open, unchanged. `docs/README.md`'s 0087 rows are not changed by this amendment.

### Amendment, 2026-12-22 (thread-aware liveness, record pass 9)

**What failed.** CI run 51222947904 (Linux) failed `TestMCPStopEndsTree_0087` at its R13 check
(`mcpclient/stop_0087_test.go:208`): once `Close` returned, the holder's FIFO had not reached end of file. The holder is a Go
binary, so it is multithreaded. `listGroup` drops a member whose `/proc/<pid>/stat` state is `Z` or `X`
(`internal/proctree/tree_linux.go:45`, `:86` at `e7252fd`). That letter is the state of the main thread, not of the process:
the main thread reaches `Z` first and stays there while the other threads are still exiting, and the shared descriptor table
closes only when the last of them drops it. So the ladder could see an empty group while a member still held the pipe.

**Two consequences.** (1) The race CI hit: after SIGKILL a dying multithreaded member reads as gone for a few hundred
microseconds (a probe: 324 of 400 and 326 of 400 trials with 4 and 16 threads; 0 of 400 single-threaded) (R95). (2) A stable
hole not yet hit in the field: a process whose main thread called `pthread_exit` or `exit(2)` while its other threads run shows
`Z` indefinitely; during the grace the ladder read the group as empty, sent no SIGKILL, and the process outlived its stop,
unnamed (the prototype's `zmain` member: 50 of 50) (R94).

**The contract (R13's, stated).** A process of the tree has ended when every one of its threads has exited. The tree is gone
when every process of the group (Unix) or the job (Windows) has ended, or, past the deadline, the ones that have not are named
(R84). This is the kernels' own definition: Linux `wait` does not reap a group leader with live threads
(`delay_group_leader`), and a pidfd without `PIDFD_THREAD` becomes readable "only when the last thread in the thread group
exits" (pidfd_open(2)); darwin sets `SZOMB` in `proc_exit`, which only the last thread runs, after its descriptors close.
gobble's leader watch is already whole-process (`waitid` `WNOWAIT`, `NOTE_EXIT`); only the reading of the other members was
wrong, and only on Linux.

**The owner's ruling, 2026-12-22, quoted:** **"Thread-aware rule, SDK + gobble (Recommended)"**, chosen from three options:

* **Thread-aware rule, SDK + gobble (chosen).** Linux: ended is `Z` or `X` **and** `num_threads` (stat field 20, from the same
  read) 1 or less, used by every caller: `listGroup`, the waits, `survivors`, `reapWhenGone` and `signalMember`'s re-check
  (R93 to R96). darwin unchanged. Windows: `End` waits on a handle for each member, verified with `IsProcessInJob`, not on the
  job's `ActiveProcesses`, up to `WaitDelay`, naming survivors in R84's form (R97). Fixed in acp-go-sdk2 by
  `0064-MADR-export-the-process-tree-and-supervisor.md` (acp-go-sdk2) rows L37 and L38, tagged `v1.39.1` on the owner's word;
  made in gobble's own `internal/proctree` now (this PLAN's P1b).
* **Option 1 plus a POSIX cross-check after the final SIGKILL (considered, rejected).** Reap the leader, then require
  `kill(-pgid, 0)` to give `ESRCH` as well as an empty listing, up to `WaitDelay`. Rejected: it counts unreaped zombies, so
  wherever orphans are not reaped promptly (gobble as PID 1 in a container, a subreaper that does not reap) `End` waits the
  full `WaitDelay` and names zombies as survivors; darwin gives `EPERM` for a zombie-only group (R67's probe), so it needs a
  branch; R40 and R84 change for the reorder; and the grace phase still needs the listing.
* **Option 1 plus a close-detector pipe (considered, rejected).** Hand every tree an extra inherited pipe and require its end of
  file too. Rejected: the tool gets a descriptor beyond 0, 1 and 2, against R65; a member that closes its inherited
  descriptors (Python's `subprocess`, daemons) reads as gone while it runs (the prototype: 20 of 20); an escapee that keeps it
  makes every stop wait the full deadline and names nobody.
* Also rejected as a mechanism: a pidfd poll (Linux 5.3; `PIDFD_THREAD` 6.9), a kernel-version dependence. R83's use of
  `pidfd_open` and `pidfd_send_signal` for signals is unchanged.

**The Windows freeze, probed before this record.** The freeze probe, 2026-12-22 (a scratch Go module outside every tree, on the Windows laptop, a kill-on-close job as gobble's): **seq**, the job frozen and then the leader's `CreateProcess`: 250 trials, 0 failures; every start failed with `ERROR_NOT_ENOUGH_QUOTA` (1816), 250 of 250, no pid returned, so the child never ran; the snapshot listed 2 of 2 members; the sentinel pipe read end of file once every snapshot handle was signalled. **storm**, the leader starting children continuously and the freeze at a random point: 250 trials, 0 failures, 476 starts before the freeze, 0 after, 270 refused with 1816, 3 to 6 members listed. **The plant, no freeze**: seq, 50 of 50 starts succeeded after the would-be freeze (caught); storm, 0 of 50 sentinel failures, so the sentinel does not catch a missing freeze and the freeze's test asserts the refusal through a seam instead. Microsoft documents a process past the limit as terminated at its association; what was seen is stronger: the start itself fails.

**Rows.** Added: R93 (the rule), R94 (the main-thread-exits member), R95 (the multithreaded race), R96 (the `signalMember`
re-check), R97 (the Windows per-member wait). Amended in place by dated notes: R4 (its cites re-grounded; the stop is R97's),
R7 and the design text (live members are R93's), R13 (the contract; two sub-tests; PL13d), R41 (darwin unchanged), R67 (the
rule), R75 (the export's listing), R83 (the rule and R96), R84 (a `D`-state thread under a `Z` main thread is a named survivor),
R85 (no behaviour change). The historical option text (Q4, Q14) and the superseded tables are left as written. No row is struck.

**Facts from the sources that did not hold** (added): a `Z` in `/proc/<pid>/stat` does not mean the process has exited; it is
the main thread's state (CI run 51222947904; the probe above). A job's `ActiveProcesses`, or its pid list, at 0 right after
`TerminateJobObject` does not mean its processes have terminated (the prototype: 500 of 500).

**Convergence with the SDK.** gobble does not use acp-go-sdk2's `proctree` yet (`go.mod` pins `v1.38.0`); its
`internal/proctree` is the original the export was cut from. P1b makes the same change here now, so CI is green before P3. At
P3's first step (R76's move) `go.mod` moves to `v1.39.1`, not `v1.39.0` (which keeps the `Z`-only rule); P1b's code is deleted
with the rest of P1's ladder; R93 to R97's gobble tests run again against the export as integration guards; and their plants
move to 0064's P5 by R76's rule, PL93, PL94, PL96, PL97a and PL97b being the SDK's PL-L37b, PL-L37a, PL-L37c, PL-L38a and
PL-L38b.

**Counts.** ~~92 rows: 86 decided, 6 out of scope, 0 open~~ *(record pass 9:)* ~~97 rows: 91 decided, 6 out of scope, 0 open.~~
*(record pass 10: 100 rows, under the next entry.)* The record is `proposed` until the owner accepts this pass.

### Amendment, 2026-12-22 (the thread-aware rule's missing cases, record pass 10)

**Why.** The missing-case review of record pass 9 found six gaps, M1 to M6. The owner ruled them in one prompt on 2026-12-22.
Each is a row below or a dated note on the row it changes. They add to the ruling of record pass 9, **"Thread-aware rule, SDK +
gobble (Recommended)"**, and change none of it. Every cite is re-grounded at `e7252fd`, and acp-go-sdk2's at `10a8056`.

**The owner's rulings, quoted.**

* **M1, "Live, and report it (Recommended)"**: R98. Only `ENOENT` or `ESRCH` from the stat read means ended. Any other failure
  counts the member as live and sets `ListErr`: `EACCES` (`hidepid=1`), a field that fails to parse (field 20 included), or a
  `readUID` failure (`internal/proctree/tree_linux.go:44`-`:51`; acp-go-sdk2 `proctree/tree_linux.go:79`-`:86`, its L39).
  The cost: on such a host every stop waits the full grace plus `WaitDelay`.
* **M2, "Apply all four"**: R85's note. The export's `reapZombieChildren` (acp-go-sdk2 `proctree/supervisor_linux.go:59`) uses
  `ended`, with no change in effect, and its test gains a `zmain` adopted child.
* **M3, "Fail safe and name them (Recommended)"**: R99. `ERROR_MORE_DATA` grows the buffer and queries again; a freeze or list
  failure is `ListErr` and a full `WaitDelay`; a member `OpenProcess` refuses is in `NoHandle`, as acp-go-sdk2's X9.
* **M4, "Members on Attach, leader after Release (Recommended)"**: R100.
* **M5, "Apply all four"**: R93's `Z`/0 and `X`/0 cases with PL93b; R97's `TestJobEndWaitsBeyond64_0087` with PL97c; PL97d on
  `TestJobMemberSurvivorNamed_0087`. acp-go-sdk2 mirrors each (PL-L37d, PL-L38c, PL-L38d).
* **M6, "Apply all four"**: PL13d moves to acp-go-sdk2's PL-L37a at P3 (R13's note), since R76 moves `readStat` out and no
  `replace` is allowed; R92's bounded leader wait is built in P1b (R92's note).
* **The darwin evidence, "Apply all four".** "darwin unchanged" (R41, R93) now rests on a probe as well as on the source. The
  reviewer's probe, 2026-12-22, on this macOS machine: a C program whose main thread calls `pthread_exit` while a second thread
  spins; `ps -o stat=` read the process's state as `S`, not `Z`, on 3 of 3 reads, 0.3 s apart, starting 0.5 s after it
  started. darwin does not show the Linux main-thread `Z`, so `p_stat` `SZOMB` stays the rule there.

**One reading of the rulings, recorded.** R100: "leader after Release" is read for both kinds of tree. An `Attach` tree has no
leader handle today, so `Attach` keeps a `SYNCHRONIZE` handle for that wait, and the caller still reaps the leader (acp-go-sdk2
S20). R99: gobble's `Report` has no `NoHandle` field, so it gains the export's.

**Plants.** Added: PL93b, PL97c, PL97d, PL98a, PL98b, PL99a to PL99c, PL100a, PL100b, and PL92 run in gobble in P1b. All of
them change code that moves to the export at P3, so R76's rule moves them there. Their acp-go-sdk2 names are PL-L37d, PL-L38c,
PL-L38d, PL-L39a, PL-L39b, PL-L40a to PL-L40c, PL-L41a, PL-L41b and PL92, and PL13d goes to PL-L37a. R85's `zmain` case is
caught by acp-go-sdk2's PL-L37e.

**Counts.** ~~97 rows: 91 decided, 6 out of scope, 0 open~~ *(record pass 10:)* 100 rows: 94 decided, 6 out of scope, 0 open.
The record is `proposed` until the owner accepts it.

### Amendment, 2026-12-23 (a test race in R7's member)

**Why.** CI run 51376158058 (macOS) hung in `TestNormalEndLaddersLeftMember_0087`. The test is unchanged since `5cc4f77`, so the
race is pre-existing, not P1b's. The member was `(trap '' TERM; exec sleep 30 3>"$HELD") & exit 0`: the subshell ignores SIGTERM
only once it runs the trap, so the ladder's SIGTERM could end it first, and the FIFO then never had a writer while the reading
open in `held` blocked for good. It failed about 1 run in 500 on a macOS machine, and every run with a 0.2 s delay before the trap.

**The owner's ruling, quoted.** **"Ignore TERM before fork, guard the wait (Recommended)"**: the member ignores SIGTERM from birth (the trap is set before the fork), and the
pipe wait fails with "[R7] the member never opened the FIFO" when the command ends first, instead of hanging. No wall-clock
deadline decides the result. The other two tests that share the helper get the guard too.

**Changes.** Test code only, in `tool/builtin/shell_0087_unix_test.go`: R7's member is `trap '' TERM; (exec sleep 30 3>"$HELD")
>/dev/null 2>&1 & exit 0`; `held` selects on the FIFO being opened against the command's result channel and, when the command
ends first, fails with the row's tag and frees the reading goroutine with a non-blocking write open. R26 and R27 keep
`heldMember`, whose trap runs after the fork, and so keep the guard only. No row's outcome, test name or plant changes, so the
counts stand: 100 rows, 94 decided, 6 out of scope, 0 open.

### Re-ground and review (2026-12-25)

Record pass 11, records only: no code, test or plant changed. The owner's ruling, quoted: **"Records now, build after P5d
(Recommended)"**. P2 builds once 0089 P5 (P5a to P5d) is committed (R56 as amended at record pass 8); this pass re-grounds P2 to
P7 at gobble-cli `1331f71` (`main`) and against 0089 P5c's uncommitted tree (36 paths under `acpserver/`, `subagent/` and the
0089 records; read-only), and reviews P2's rows, and the P3 to P5 rows whose premise P5a to P5c change, for missing cases.

#### Re-ground

33 cites checked, each read in the code: 22 hold, 4 moved, 2 gone, 3 absent at `1331f71` but present in P5c's tree, 2 absent
until 0089 P5d.

* **Hold (22).** The PLAN's P2 to P7 line cites `tool/builtin/shell.go:92`, `:121`, `:125-126`; `mcpclient/proc.go:49`, `:112`;
  `internal/proctree/tree_unix.go:63`; `internal/proctree/ladder_0087_darwin_test.go:48`; its eight file cites (`tool/tool.go`,
  `tool/builtin/shell.go`, `mcpclient/proc.go`, `docs/architecture.md`, `internal/proctree/tree_unix.go`,
  `internal/proctree/tree_windows.go`, `go.mod`, `cmd/gobble/main.go`); R24's `tool/tool.go:148-164` and `Makefile:320-326`
  (`apidiff` at `:321`); R73's `internal/cli/main.go:516` (`lazyLog.fileOnly`'s return of the file-only logger); R88's
  `mcpclient/conn.go:52-57`; R31's `acpserver/serve.go:48` at `1331f71`; `TestMinionClose_0089/deaf_tool_abandoned`
  (`acpserver/minionclose_0089_test.go:40`); `TestEveryKindReturnsAfterCancel_0087` (`mcpclient/stop_0087_z_test.go:144`).
* **Moved (4).** R1's `tool/builtin/shell.go:65` → `:66` (`runShell`) and `mcpclient/proc.go:37` → `:39`
  (`stdioTransport.Connect`); R29's `acpserver/agent.go:1974-1983` → `:2416` to `:2427` (`Agent.closeSessionID`'s deadline and
  wait; `:2714` to `:2743` in P5c's tree); the PLAN's P2 follow-up (e), `tree_windows.go:99` → `internal/proctree/tree_windows.go:109`
  (`Exit`; `t.exit` is set only by `Watch`, `:98`, so an `Attach` tree's `Exit` is still nil). Each carries a dated note in place.
  R31's `acpserver/serve.go:48` holds at `1331f71` and is `:68` in P5c's tree, noted in place.
* **Gone (2).** R30's homes of `endTurns` and `endRuns` (`acpserver/minion.go`, `acpserver/minionbg.go`): no match at
  `1331f71`, as record pass 8 recorded (0089 P5 deleted them).
* **Absent at `1331f71`, present in P5c's tree (3).** R28's guard `TestMinionCancelEndsToolTree_0089`
  (`acpserver/minioncanceltree_0089_test.go:192`, `…_windows_test.go:150`); R49's carriers
  `TestMinionLifecycle_0089/late_end_after_cancel` and `…/new_prompt_ignores_stopping` (`acpserver/minionlifecycle_0089_test.go:55`,
  `:53`). They hold once P5c is committed.
* **Absent until 0089 P5d (2).** `TestMinionReconcile_0089/after_crash` (L10) and `…/abandoned_still_running` (L14), on which
  R49 (a) and its `restart_reconcile_no_sentence` leg rest.
* **Facts P5c changes.** `exitWait` (1.5 s) exists only in P5c's tree (`acpserver/agent.go:55`); at `1331f71` `Agent.Close` still
  waits `closeWait` (`:658`), so R31's pass-8 figure, `exitWait` plus 5 s, holds once P5c is committed. 0089's rows that 0087
  cites (RS3, B25 to B27, B32, K6, L3, L6, L21, L22, T6, T11, T13, X5) hold in the 0089-MADR of P5c's tree.
* **Not re-read line by line.** The P3 and P4 rows' cites into the standard library, acp-go-sdk2 and `internal/proctree`, last
  re-ground at record pass 10: none is in a path P5c changes.

#### Checked, no new case

* **`exitWait` against `closeWait`.** R30 stops every scope after the trees' wait, now `exitWait` (0089 L6, L21), and does not
  wait; the exit set's wait (R31, R88) is `internal/cli`'s, after `Conn.Close`, outside `Serve`, so 0089 L21's "`Serve` returns
  inside the runner's first step" holds while P2 puts no wait inside `Agent.Close`. P2 re-runs 0089's
  `TestClientExit_0089/deaf_minion_closes_clean` as a guard (the PLAN's P2 note).
* **The `Ending` freeze and the stored returned status (0089 BR112, BR117).** R28 joins `StopAll` to the stop signal's close;
  the freeze closes nothing and the stored status writes nothing to the table, so R28 holds. What they change for R49 is R101.
* **0089 BR122 (B27 Unix only).** B27 names 0087's "job tests (its R97 and R100 legs)" for Windows. In 0087 the job's end on
  Windows is R97's and R100's, and the MCP server's stop on Windows is R11's, whose `TestMCPBlockedWriteStopsServer_0087` and
  `TestMCPBlockedWriteTimeout_0087` assert the stop's order on every OS; P7's acceptance runs them on the Windows laptop. No row.
* **`Agent.cancelQueued` does not mark its ticket `Stopping`** (0089 P5c pass 5a's follow-up): the inbox's count is 0089's (T1,
  T13); 0087's side, the scope of a run stopped before `Opening`, is R105.

#### Rows (decided 2026-12-25)

| Row | Condition | Status | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- | :--- |
| R101 | A foreground minion run whose call returned at the cancel's bound (0089 T5, BR94, BR117) while one of its tool calls has not ended. The bound is at most `closeWait`, 5 s; every kind's R64 threshold is longer, so the call is `stopping` when the report is returned and a foreground run gives no later report | decided (the owner, 2026-12-25, Q27, "Name it in the report at the limit (Recommended)") | The report returned at the cancel's bound names each tool call not ended when it is written, `stopping` or `stuck`: "its <tool> call `<title>` had not stopped". R49 (b) is unchanged; R49's "only for a call `stuck` by R64" is amended for this one carrier. The text is added where 0089 P5c stores the returned status (`minionTask.awaitTurn`), a file of 0089's under "Beside 0089" | `TestStuckWarningAndReport_0087/foreground_bound_report` | PL49e: the sentence keyed on `stuck` alone (the leg sees none) |
| R102 | A client terminal released off the close (0089 BR114): each release is sent on its own goroutine under the connection's context, bounded by `closeWait` from its send, which may outlive the close and the exit set's wait | decided (the owner, 2026-12-25, Q28, "Listed until its release ends (Recommended)") | The terminal run stays in its scope, `stopping`, then `stuck` by R64's terminal threshold, until its release returns or ends at its bound or at the input's end. `StopAll` sends no second release. The exit set does not wait for it (no gobble process; the connection's end ends it), and R74's exit report names it. The untrack is wired to the release's end (0089's `Agent.afterCloseRelease` point, in P5c's tree) | `TestStopAllJoinsStoppedRun_0087/terminal_release_off_close`; a case of `TestExitReportLogOnly_0087` naming the terminal | PL28c: the untrack at the sweep (`/ps` read during the held release misses it) |
| R103 | Windows `Tree.End` against `Tree.Release` (0089-MADR's follow-up, question (c)): `End` (`internal/proctree/tree_windows.go:121`) reads `released` once (`:123`) and `endJob` (`:134`) freezes, lists and terminates through the job handle that `Release` (`:358`) closes. Today's callers call `End` then `Release` on one goroutine (`tool/builtin/shell.go:115-116`, `mcpclient/proc.go:112-113`); P2's `StopAll` is a second caller on another goroutine | decided (the owner, 2026-12-25, Q29, "Lock in proctree now (Recommended)", chosen after a pros-and-cons comparison against ordering in the registry alone) | `Tree` gains a mutex and a `released` flag in gobble's `internal/proctree/tree_windows.go`. `End` takes the lock; if `released` is set it waits on the process-group leader alone and uses no job handle, as R100 rules (unchanged); otherwise it does its job work (freeze, list, terminate) under the lock; its wait (the kill ladder, `endJob`'s wait on the members and the timer) runs outside the lock. `Release` takes the lock, sets `released` and closes the job handle only when no `End` is in progress; a `Release` during `End` returns an error and closes nothing (the caller's later `Release` closes), so `Release` never stalls behind `End`'s wait. `Release` during `End` never touches a handle `End` is using. `End` after `Release` keeps R100: it waits on the leader alone (owner, 2026-12-25, "Keep R100: wait on the leader (Recommended)"); R100 is not amended. The guard is carried to acp-go-sdk2 with 0064's export of proctree (R76), as R91's and R92's were. `StopAll` still never calls `Release` | `TestEndReleaseConcurrent_0087` (Windows, `-race -count=50`: `End` and `Release` from two goroutines, in each order and overlapped; no handle is used after close, `Release` returns while `End` waits on a member); `TestEndAfterReleaseWaitsLeaderOnly_0087` kept as R100 asserts it (the leader alone, no handle) | PL103a: the lock removed (the overlapped case lets `Release` close a handle `End` is using); PL103b: `End` holds the lock through its wait (`Release` stalls past the member's end) |
| R104 | A Windows `End` whose freeze or listing fails waits on the timer alone (`internal/proctree/tree_windows.go:147`, 0089-MADR's follow-up): under proctree's fake clock never advanced, a test hangs to `go test`'s `-timeout`, naming no row | decided (the owner, 2026-12-25, Q30, "Test helper advances the delay (Recommended)") | A test helper advances the clock by `WaitDelay` after `End`'s `wait` event (`tree_windows.go:146`), so a fail-safe `End` returns with `ListErr` set and the leg fails on its own row. Production is unchanged. Confirmation's "timer rows on a fake clock" gains the rule; 0089's B25 Windows leg gets a pointer through 0089's follow-ups | P2's Windows legs on the fake clock (R31's, R28's `abandoned`, R64's) use the helper; `TestWindowsEndFailSafeAdvances_0087` | PL104: a listing failure injected through `jobOps` (the leg fails on its row, not on the timeout) |
| R105 | A queued minion run stopped before its `Opening` (`Agent.cancelQueued`, `acpserver/agent.go:1989`; `:2280` in P5c's tree): R23 makes its scope at `Opening`, R28 joins `StopAll` to the stop signal's close | decided (the owner, 2026-12-25, Q31, "Make its scope latched (Recommended)") | A scope made after its run's stop is made already latched (closed): nothing registers in it, and a late child is ended at once (R25). One check where the scope is made | `TestStopAllJoinsStoppedRun_0087/queued_cancelled` | PL28d: the scope made open (a registration after the cancel is listed and left running) |
| R106 | A depth-1 run stopped with a depth-2 child (0089 B32): under R28 each closed signal runs its scope's `StopAll`, and R24's `StopAll` acts on a session and every session under it, so the depth-2 run meets two `StopAll`s; R29 gives no order at `session/close` where R30 gives deepest first | decided (the owner, 2026-12-25, Q32, "One stop per run, deepest first (Recommended)") | Each run is stopped once: a run already stopping is skipped by a later `StopAll`. Every `StopAll` walks deepest first, R29's included, so a deeper run always stops before its parent | `TestStopAllJoinsStoppedRun_0087/depth2_cascade` (depth 1 stopped by the user's cancel; the hook shows one stop per run, the depth-2 run's first); a depth-2 case of `TestSessionCloseStopsScope_0087` | PL28e: no once (two stops of the depth-2 run); PL29b: root first |
| R107 | The registry and 0089's tree disagree: a root closed while an abandoned run still runs is loaded again in this process (0089 L14). The new session's scope is new; the old one, latched, still lists the abandoned run's live tool runs | decided (the owner, 2026-12-25, Q33, "The table is the source (Recommended)") | After a reload the registry keeps a closed session's scope, latched, until its last run ends. Keyed by session id, a root loaded again lists the old scope's live runs as its own; `/ps` (R48), `stuck` and R49 read the table. The table keeps latched scopes of closed sessions until then | `TestPsListsRuns_0087/reloaded_root_lists_abandoned` (P5, after 0089 P5d's L14) | PL48c: the old scope dropped at the close |
| R108 | When R49's "stuck" is read for an abandoned run: a run abandoned at `closeWait` (5 s) or `exitWait` (1.5 s) holds a call that is `stopping`, not yet `stuck`, when L3's log line is written; 0089 P5d's reconcile (L14) runs at the next prompt after the run ends | decided (the owner, 2026-12-25, Q34, "Keep a 'was stuck' mark (Recommended)") | The table keeps a "was stuck" mark on the run's entry after its untrack, until 0089 P5d's reconcile in this process reads it (`reconcileMinions`). L3's close line names each call not ended, with its state, `stopping` or `stuck`. R49's `abandon_log_names_stuck_call` is restated | `TestStuckWarningAndReport_0087/abandoned_stuck_after_abandon`, `…/abandon_log_names_stopping_call` | PL49g: the mark dropped at the untrack; PL49d restated |

#### Cases put, each with three options, the recommended first (all ruled 2026-12-25; the ruling is the row above, its label quoted there)

* **Q27 (R101).**
  1. *The bound's report names an unfinished call (recommended).* The report returned at the cancel's bound carries "its <tool>
     call `<title>` had not stopped" for each call not ended when it is written, `stopping` or `stuck`; R49 (b) is unchanged.
     Cost: amends R49's "only for a call `stuck` by R64" for this one carrier; the text is added where 0089 P5c stores the
     returned status (`minionTask.awaitTurn`), a file of 0089's under "Beside 0089". Test:
     `TestStuckWarningAndReport_0087/foreground_bound_report`. Plant: PL49e, the sentence keyed on `stuck` alone (the leg sees
     none).
  2. *A later notice.* When such a call reaches `stuck` after the bound, a note enters the parent's next prompt as a background
     result does (0089 T2, T9). Cost: a new carrier through 0089's inbox, rows on both records. Test:
     `…/foreground_stuck_after_bound`. Plant: PL49f, the notice dropped.
  3. *Not told.* A foreground run's unfinished call is shown by `/ps` and the log only (R48, R73). Cost: record only; narrows
     the owner's Q20 ruling, "Also tell the model", for foreground runs. Test: `…/foreground_no_sentence` pins the absence.
     Plant: none.
* **Q28 (R102).**
  1. *Listed until its release ends (recommended).* The terminal run stays in its scope, `stopping`, then `stuck` by R64's
     terminal threshold, until its release returns or ends at its bound or at the input's end; `StopAll` sends no second
     release; the exit set does not wait for it (no gobble process; the connection's end ends it), and R74's report names it.
     Cost: the untrack wired to the release's end (0089's `Agent.afterCloseRelease` point, in P5c's tree). Test:
     `TestStopAllJoinsStoppedRun_0087/terminal_release_off_close`. Plant: PL28c, the untrack at the sweep (`/ps` read during
     the held release misses it).
  2. *Untracked at the sweep.* Cost: none in code; `/ps` omits a terminal the client still holds for up to `closeWait`. Test: the
     same leg pinning the absence. Plant: none.
  3. *The exit set waits for in-flight releases.* Up to `closeWait` from each send. Cost: an exit may take 5 s more; R31's
     figure and 0089 L21's arithmetic re-checked. Test: a case of `TestExitSetStopsAndWaits_0087`. Plant: the wait skipped.
* **Q29 (R103).**
  1. *The registry calls `End` only, and untracks before `Release` (recommended).* `StopAll` never calls `Release`,
     `Terminate` or `Kill`; a run is untracked once its caller has passed `End` and before its `Release`; the guard inside
     proctree is handed to acp-go-sdk2's 0064 with R76's move, as R91's and R92's were. Cost: the untrack's order in
     `tool/builtin/shell.go` and `mcpclient/proc.go`; a hand-off line in 0064. Test: `TestStopAllNeverAfterRelease_0087` (each
     OS; the recording hook shows no `job` or signal step after `release`; on Windows a `StopAll` racing the call's end). Plant:
     PL103, the untrack after `Release` (the hook shows `job` after `release`).
  2. *A guard in gobble's `internal/proctree` now.* `End` and `Release` under one lock, `Release` waiting for an `End` in
     progress. Cost: `internal/proctree/tree_windows.go` rejoins P2's Files against D1 (2026-12-21) and is deleted again at P3; a
     Windows race test. Plant: the lock removed.
  3. *A comment only.* `End` and `Release` are called on one goroutine, and the registry calls `End` only. Cost: record and a
     comment; no test holds it. Plant: none.
* **Q30 (R104).**
  1. *A test rule and helper (recommended).* Every `_0087` test that reaches a Windows `End` on the fake clock waits for
     `End`'s `wait` event (`internal/proctree/tree_windows.go:146`) and advances the clock by `WaitDelay`; a fail-safe end then
     returns with `ListErr` set and the leg fails on its own row. Confirmation's "timer rows on a fake clock" gains the rule;
     0089's B25 Windows leg gets a pointer through 0089's follow-ups. Cost: a helper in P2's test files. Test: P2's Windows legs.
     Plant: PL104, a listing failure injected through `jobOps` (the leg fails on its row, not on the timeout).
  2. *Change R99.* A fail-safe `End` also stops waiting once the leader has exited and the terminate has returned. Cost:
     re-decides R99's "End then waits the whole `WaitDelay`"; the code moves to acp-go-sdk2 at P3, a 0064 hand-off. Test: a
     Windows leg. Plant: the old wait.
  3. *Leave it.* The hang is `go test`'s `-timeout`. Cost: none; a failed freeze reads as a timeout naming no row, the class
     0089 BR121 fixed for B27. Test and plant: none.
* **Q31 (R105).**
  1. *A scope made after its run's stop is made latched (recommended).* Nothing registers in it; a late registration is
     stopped at once (R25). Cost: one check where the scope is made. Test: `TestStopAllJoinsStoppedRun_0087/queued_cancelled`.
     Plant: PL28d, the scope made open (a registration after the cancel is listed and left running).
  2. *Rely on 0089.* A queued run cancelled before `Opening` runs no tool. Cost: record only; the race between `Opening` and
     `cancelQueued` is unguarded by 0087. Test and plant: none.
  3. *Scope at admission.* The scope is made when the run is queued. Cost: amends R23's "made at `Opening`"; scopes for runs
     that never start. Test: the same leg. Plant: the same.
* **Q32 (R106).**
  1. *Once per run, deepest first everywhere (recommended).* A run already stopping is skipped by a later `StopAll`, and every
     `StopAll` walks deepest first, R29's included. Cost: two legs. Tests: `TestStopAllJoinsStoppedRun_0087/depth2_cascade`
     (depth 1 stopped by the user's cancel; the hook shows one stop per run, the depth-2 run's first) and a depth-2 case of
     `TestSessionCloseStopsScope_0087`. Plants: PL28e, no once (two stops of the depth-2 run); PL29b, root first.
  2. *R28's `StopAll` covers the run's own session only.* Each child's own signal closes its scope. Cost: amends R24's handle
     semantics for this caller. Tests and plants: the same legs.
  3. *Once per run, order free outside `Agent.Close`.* Cost: R29 differs from R30. Test: `depth2_cascade` without the order.
     Plant: PL28e.
* **Q33 (R107).**
  1. *The table is the source; a closed session's scope stays until its last run ends (recommended).* Keyed by session id, a
     root loaded again lists the old scope's live runs as its own, and `/ps`, `stuck` and R49 read the table. Cost: the table
     keeps latched scopes of closed sessions. Test: `TestPsListsRuns_0087/reloaded_root_lists_abandoned` (P5, after 0089 P5d's
     L14). Plant: PL48c, the old scope dropped at the close.
  2. *The new session does not list them.* The log (R73) and the exit report (R74) name them. Cost: record only; `/ps`
     under-reports; R49 (a) then needs R108's keep alone. Test: the same leg pinning the absence. Plant: none.
  3. *The table follows 0089's tree.* An entry whose node has ended or been reconciled is dropped at each `/ps`. Cost: hides
     live processes, against R1 and R48. Test: the same leg. Plant: the drop removed.
* **Q34 (R108).**
  1. *Stuck at any time before the run ended (recommended).* The table keeps a "was stuck" mark on the run's entry after its
     untrack until the reconcile in this process reads it (0089 P5d's `reconcileMinions`), and L3's line names each call not
     ended, with its state, `stopping` or `stuck`. Cost: the mark's lifetime tied to P5d's reconcile; R49's `abandon_log_names_stuck_call`
     restated. Tests: `TestStuckWarningAndReport_0087/abandoned_stuck_after_abandon`, `…/abandon_log_names_stopping_call`.
     Plants: PL49g, the mark dropped at the untrack; PL49d restated.
  2. *Stuck at the abandonment only, as written.* Cost: record only; most abandoned runs carry no sentence, since 0089's
     deadlines are shorter than R64's thresholds. Test and plant: R49's, unchanged.
  3. *Read at the reconcile.* The sentence when a call of the run is still live at the reconcile. Cost: L14 skips a run still
     running, so it never applies. Test and plant: none.

#### Where 0089 P5c's follow-ups went

* `internal/proctree/tree_windows.go:147` (the fail-safe wait on the timer alone): R104 (Q30).
* `Tree.End` and `Tree.Release` unguarded against each other: R103 (Q29).
* B27 Unix only (BR122), Windows covered by "0087's job tests": no row; held by R11's every-OS legs and by R97 and R100, above.
* `Agent.cancelQueued` not marking its ticket `Stopping`: 0089's (its inbox count); 0087's side is R105 (Q31).

Counts: 108 rows, 102 decided, 6 out of scope, 0 open. The record is `accepted` 2026-12-25 on the owner's rulings of Q27 to Q34 (R101 to R108), each a row above. R103's ruling, "Lock in proctree now (Recommended)", is the record's option 2 under its own label; R100's `End`-after-`Release` behaviour is kept, by the owner's ruling "Keep R100: wait on the leader (Recommended)".

### Amendment, 2026-12-26 (a test race in R11's blocked write)

**Why.** The macOS CI job of the `v0.14.0` tag hung for 10 minutes in `TestMCPBlockedWriteStopsServer_0087/resource`. The
test waited in `stopGrace`, in `FakeClock.WaitTimers(1)` (`mcpclient/stop_0087_test.go:94`,
`internal/proctree/seams.go:118`), `driveGraces` waited in `Cond.Wait` (`mcpclient/fixture_0087_test.go:415`), and no product
goroutine was left. The comment at `stop_0087_test.go:94`, "the server reads nothing, so it does not exit on stdin's end", is the
premise that fails: `stallReader` stalls only the reads that begin after its flag is set (`fixture_0087_test.go:66-70`), and
go-sdk's reader goroutine can already be inside `os.Stdin.Read` (go-sdk `v1.8.0` `mcp/transport.go:524-527`). If the stop closes
stdin (`mcpclient/proc.go:103`) before the 4 MiB write has put its first byte in the pipe, that read returns end of file and the
server exits; the StopGrace timer is then made and stopped at once (`proc.go:105-110`), and the test can miss it and wait for
good. A forced order (the write held until stdin closes, the test held until the server's exit and reap) hangs every run. The
product is right: R11's stop goes on "after grace, or at once once the server has exited". The same race is in both cases of
`TestMCPBlockedWriteStopsServer_0087` and in `TestMCPBlockedWriteTimeout_0087`, which share `blockedWrite`.

**The owner's ruling, quoted.** **"First byte in the pipe first (Recommended)"**: the gated write puts one byte in the pipe and
says so before it writes the rest, and the test waits for that before it advances the clock to the stop. No deadline, no skip,
no product change.

**Changes.** Test code only, in `mcpclient/fixture_0087_test.go` and `mcpclient/stop_0087_test.go`:

* `gatedStdin.Write`, once its gate is open, writes `p[:1]` only when the test asks for it (`firstByte`) or once stdin has
  closed, then says the first byte is in the pipe, then writes the rest. A test that does not ask therefore always meets the
  close first: the order that hung, made certain rather than left to chance. `gatedStdin.Close` closes the pipe, then says so.
* `blockedWrite` calls `firstByte` after it opens the gate and before it advances the clock to `KillGrace`, so the stop can close
  stdin only once the first byte is in the pipe. A read begun before the stall then returns that byte, every later read stalls,
  and the server cannot see stdin's end.
* The fixture's `stall` tool sets its flag only once go-sdk's reader has a read in flight (`stallReader.stall`, which waits on
  the reader's own flag, not on a clock; the client sends nothing until the stall's answer, so that read is still waiting when
  the request comes). The read that can return stdin's end is then always there, so the order that hung is met every run, not
  by chance.
* The fixture's server marks `stdin-end` when a read of its stdin returns an error, and `checkStopped` fails with "the server
  read stdin's end" when the mark exists once the tree has ended; all three blocked-write tests now assert the premise rather
  than rest on it.

No row's outcome, test name or plant changes, so the counts stand: 108 rows, 102 decided, 6 out of scope, 0 open.

### Superseded at record pass 4: the rows as pass 3 wrote them

Kept verbatim, 2026-12-16, for the rows record pass 4 rewrote for the owner's Q0 ruling, "C: supervisor everywhere"; each row above
is the one in force.

| Row | Condition | Status | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- | :--- |
| R3 | A local shell command (`bash`, `powershell`) on Linux or macOS | decided with Q0 | Linux: gobble starts the tool from its locked spawner goroutine with `Pdeathsig: SIGKILL`; the tool leads its own group. macOS: gobble starts a supervisor that leads its own group, never gobble's; the tool leads its own group under it. Under C, Linux is as macOS | `TestShellTreeShape_0087` (Linux: the tool's parent is gobble and a helper tool reads `PR_GET_PDEATHSIG` as SIGKILL; macOS: the tool's parent is the supervisor, whose group is neither gobble's nor the tool's); `TestSpawnerThread_0087` (Linux: a recording hook shows every tree's `Start` ran on the spawner's thread id, `unix.Gettid`) | PL3a: `Pdeathsig` dropped; PL3b: the tool started directly on macOS; PL3c: `Start` called on the caller's goroutine (the thread ids differ) |
| R13 | A stdio MCP server's tree, at its stop | decided with Q0 (the timings by 0018-MADR D17, `mcpclient/proc.go:16-22`, `mcpclient/conn.go:52-57`; the carrier by R57) | Unix: the server's tree is started as R3's. Its stop closes stdin, waits `StopGrace`, then runs the ladder with `StopTimeout` as the grace: gobble runs it on Linux; on macOS gobble SIGTERMs the supervisor, which runs it with the grace it took as a start argument (R57). The members left are R7's. Windows: R4, the order by Q7 | `TestMCPStopEndsTree_0087` (a server whose child ignores SIGTERM: once `Close` returns, the child's held pipe has read end of file, and the recording hook shows SIGTERM before SIGKILL); `TestMCPServerTreeShape_0087`; `TestSupervisorGraceFromArgs_0087/mcp` (a server with a `StopTimeout` of its own: the supervisor's `ready` line echoes it) | PL13a: the server started directly on macOS; PL13b: the supervisor given `killGrace` for a server (the echo differs) |
| R26 | A turn's cancel, for a local command (0076's R451) | decided (0005-PLAN F1b, the owner's decisions 2 and 3, `tool/builtin/shell.go:21-31`), through the ladder runner with Q0 | the ladder with `killGrace`, 3 s: gobble runs it on Linux; on macOS gobble SIGTERMs the supervisor, which runs it; the pipes closed `waitDelay`, 2 s, later (`:89`); the call returns the cancel; the loop ends `cancelled` | `TestBashTermBeforeKill` (as built, run again on both Unix hosts); `TestBashCancelEndsTree_0087` (a cancel: the call returns `context.Canceled`, a grandchild's held pipe has read end of file, and the recording hook shows SIGTERM before SIGKILL) | PL26: the macOS supervisor ignores gobble's SIGTERM (`TestBashTermBeforeKill`'s trap never runs) |
| R32 | A second shutdown signal during the exit | decided (fact: the default action ends gobble, `internal/cli/signal.go:70-71`, `:91`), with Q0 | gobble ends at once. Linux: each leader gets `Pdeathsig`'s SIGKILL, except a leader whose set-user-ID or file-capability exec cleared it; the members left, and such a leader, are R33's. macOS: each supervisor's pipe reads end of file and it runs the ladder. Windows: each job's handle closes. Under C, Linux is as macOS | `TestSecondSignalLeavesNoTree_0087` (a helper gobble whose tree ignores SIGTERM gets two signals; Linux: the leader's held pipe reads end of file; macOS: the grandchild's held pipe reads end of file and the supervisor's recording hook shows SIGTERM before SIGKILL; the go test timeout is the only bound) | PL32: the supervisor ignores end of file |
| R33 | gobble crashes or is SIGKILLed (F7, F10) | decided with Q0 | Linux: each leader gets `Pdeathsig`'s SIGKILL; members beyond it, which the kernel does not signal, and a leader that executed a set-user-ID, set-group-ID or file-capability binary, whose `Pdeathsig` the kernel cleared at that exec (prctl(2)), with its whole group, are left to the next-start sweep (Q13), unless they end on their own at their pipes' end of file or SIGPIPE. macOS: each supervisor reads end of file and runs the ladder. Windows: the job dies (R4). Under C, Linux is as macOS, the supervisor ending a cleared leader too where the user may signal it, and nothing is left to the sweep but Q13's residue | `TestPdeathsigEndsLeader_0087` (Linux: a helper gobble SIGKILLed; its leader's held pipe reads end of file); `TestSupervisorStopsTreeOnParentDeath_0087` (macOS: a helper gobble SIGKILLed, by its pid and, in a second case, by its whole process group, as a terminal or a service manager can; the grandchild's held pipe reads end of file); `TestJobDiesWithGobble_0087` (Windows) | PL3a; PL32; PL33a: gobble's write end of the supervisor's pipe made inheritable, so a tool holds it (the macOS test does not end); PL33b: the supervisor left in gobble's group (the whole-group case fails) |
| R35 | Linux | decided with Q0 | no supervisor; gobble is the ladder runner, waits for the leader with `waitid` and `WNOWAIT` before any group signal (R40), a blocking call that parks one OS thread per live tree for the tree's life, and starts every tree from its spawner with `Pdeathsig` (R3). Under C, a supervisor as on macOS, waiting with `waitid`, with `/proc/self/exe` for its binary, and a subreaper (R63) | every Unix test above, on the Linux fleet host | as above |
| R36 | macOS | decided with Q0 | a supervisor per tree, waiting with `kqueue` `NOTE_EXIT`; no subreaper exists | every Unix test above, on the Mac host | as above |
| R39 | gobble's signal to its direct child: the Linux leader, the macOS supervisor, a Windows job (the review's R39 finding) | decided (facts: `os/pidfd_linux.go:126-137` on Linux; on darwin `os.Process.Signal` races `Wait`, `os/wait_unimp.go:5-20`, Go issue 13987, and `os/exec_unix.go:45-57` guards only where `blockUntilWaitable` exists; a job is a handle) | Linux: through `os.Process`, a pidfd. darwin: gobble waits for its supervisor's exit with `kqueue` `NOTE_EXIT`, not by `cmd.Wait`; a signal is sent only under a mutex that the waiter takes, marking the child done, before it calls `cmd.Wait`, so no signal follows the reap; a signal after that is a no-op. No signal by number | `TestStopAfterEndIsNoop_0087` (a stop after the run's end signals nothing); `TestSignalNeverAfterReap_0087` (darwin: a recording hook shows every signal to the supervisor before its reap, under a stop racing the exit, `-race -count=50`) | PL39a: `syscall.Kill(pid, …)` by number after `Wait`; PL39b: the darwin waiter calls `cmd.Wait` without taking the mutex (the order test fails) |
| R40 | The ladder runner's signals to the tool's group (F11) | decided with the record (fact: POSIX reserves a pid and a group id equal to it until the process is reaped) | the ladder runner, gobble on Linux or the supervisor, reaps the tool's leader only after its last group signal, so every group signal reaches the original group | `TestGroupSignalsBeforeReap_0087` (a recording hook: every group signal precedes the reap, on both Unix hosts) | PL40: reap first, then signal |
| R61 | Signals to the supervisor other than gobble's SIGTERM, and its name (the review's M5) | decided (the owner's ruling: orphans are identified and cleaned up, so no signal may end the supervisor alone when it can run the ladder; POSIX: an ignored disposition survives exec, so ignoring a signal changes the tool) | the supervisor takes SIGTERM, SIGINT and SIGHUP with `signal.Notify`, installed before the tool starts, and runs the ladder on each; it never calls `signal.Ignore`, so the tool's dispositions are a direct child's. The file it is executed through is named `gobble`: Q9 option 1's hard link in the run directory takes that name, and Q9's other options run gobble's own path. macOS `killall gobble` matches the executed file's name (`p_comm`), not argv[0], so it reaches the supervisors, and they end their trees by the ladder; `killall -9 gobble` kills them with no ladder, and their trees are Q13's residue | `TestSupervisorSignals_0087` (SIGTERM, SIGINT and SIGHUP to the supervisor: each time the tool's recording hook shows SIGTERM before SIGKILL; a helper tool reports SIGINT, SIGTERM and SIGHUP not ignored; darwin: the supervisor's `p_comm`, read through `kern.proc.pid`, is `gobble`) | PL61a: `signal.Ignore(SIGINT)` in the supervisor (the tool reports SIGINT ignored); PL61b: SIGTERM only (the SIGHUP case ends the supervisor alone); PL61c: the hard link named `gobble-supervisor` (the `p_comm` case fails) |
| R63 | A subreaper's reaping, if Q0 rules option 2, C, whose Linux supervisor is a subreaper (the review's M7; at pass 2 under Q5 option 2, folded into C at record pass 3) | decided (R40: a reap must follow the leader's last group signal) | the Linux supervisor sets `PR_SET_CHILD_SUBREAPER` before it starts the tool; at the tree's end, after the ladder, it SIGKILLs its adopted children; they are listed (`/proc/self/task/*/children`) and each reaped by its own pid; never `wait4(-1)` or `waitid(P_ALL, …)`, which can reap the leader first. Built only under C | `TestSubreaperNeverReapsLeaderEarly_0087` (under C only: an escaper that double-forks and clears its environment is adopted, killed and reaped by pid, and the recording hook shows the leader's reap after its last group signal) | PL63: `wait4(-1)` |

### Superseded at record pass 5: the rows as pass 4 wrote them

Kept verbatim, 2026-12-16, for the rows record pass 5 rewrote: R8, R52, R54, R62, R64, R70 and R71 for the owner's rulings of 2026-12-16 and the review's
blockers, and R73 to R75, open at pass 4, for the rulings that decided them; each row above is the one in force.

| Row | Condition | Status | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- | :--- |
| R8 | A process that left the group (`setsid`, a daemonising command; 0076 review's case B) | decided (the owner, 2026-12-10: "Linux token scan, kill (Recommended)", Q5 option 1, read under C as Q5's own text says: "if Q0 rules C, the subreaper takes Q5's Linux part for live trees, and Q5 rules only what the next start does"; the review's M-b) | Linux, a supervised tree: a process that left the group stays a descendant of its supervisor, a subreaper, and is ended live at the tree's end (R63). Linux, an unsupervised tree (R71): at its end, after its ladder, gobble runs Q5 option 1's scan as written: it lists `/proc` for live processes of the user whose environment holds the tree's token (R34), excluding every supervisor the registry names, opens each with `unix.PidfdOpen`, re-reads its token and start time on the handle, and SIGKILLs it through `unix.PidfdSendSignal`; below Linux 5.3 it only reports, in the log. After a crash, the next start's sweep (R34). macOS: an escaper cannot be found, live or at the next start (no environment read, probe), and the docs say so | `TestSubreaperNeverReapsLeaderEarly_0087` (Linux, supervised: R63's); `TestTokenScanEndsEscaper_0087` (Linux, unsupervised: a command whose child calls `setsid` and ignores SIGTERM; after the tree's end its held pipe reads end of file, the hook shows open, re-read, signal in that order, and a process of the test's own holding another token runs on) | PL8a: the re-read on the handle skipped (the order assertion fails); PL8b: the scan matches any token key rather than the tree's token (the other process is killed) |
| R52 | A run's output | decided (as built: the spill cap, 256 MiB, 0037-MADR D9, `tool/builtin/output.go:21`; a client terminal's 4 MiB limit, `tool/builtin/shell.go:205`) | unchanged; the supervisor adds no buffering: the tool's descriptors 1 and 2 are the pipe gobble reads | `TestSupervisorPassesStreams_0087` (macOS: a helper tool reports the device and inode of its descriptors 0, 1 and 2; they equal those gobble passed) | PL52: an `io.Copy` relay in the supervisor (the inode differs) |
| R54 | The ladder's graces, and how they reach the supervisor | decided (0005-PLAN F1b decision 3, `killGrace` 3 s; 0018-MADR D17 for MCP, `StopGrace` and `StopTimeout`; the carrier by R57) | gobble passes the grace as a start argument: `killGrace` for a command, the server's `StopTimeout` for a server. The supervisor uses it for gobble's SIGTERM and for its pipe's end of file alike, and echoes it in its `ready` line | `TestSupervisorGraceFromArgs_0087/shell` and `/mcp`; `TestBashTermBeforeKill` (as built) | PL54: a fixed grace in the supervisor (the `/mcp` echo differs) |
| R62 | A stopped member at the ladder (SIGSTOP, SIGTSTP, SIGTTIN; a `/dev/tty` reader under Q3 option 2) (the review's M6) | decided (0005-PLAN F1b decision 3: the grace is for a member's cleanup; POSIX: a stopped process acts on SIGTERM only once continued) | the ladder sends SIGTERM, then SIGCONT, to the group before the grace, as grok-build sends SIGHUP and SIGCONT; wherever a ladder runs (gobble on Linux, the supervisor) | `TestLadderContinuesStoppedMember_0087` (a member SIGSTOPped, with a SIGTERM handler that writes a line to a held pipe: the line arrives before the SIGKILL in the recording hook) | PL62: no SIGCONT (the line never arrives; the hook shows SIGKILL first) |
| R64 | When a run is `stuck`, against its kind's own bound (the review's M9) | decided (the refined definition of stuck, Terms; the owner's ruling asks that stuck runs be *identified*, so the earliest correct time is the kind's own bound, and a single largest threshold would name a real stuck shell later for no gain) | a run is `stuck` once its kind's own stop bound after the cancel has passed, with one `waitDelay` more as the margin. The bounds: a command, its grace plus R58's `waitDelay` plus the pipes' `waitDelay`; a client terminal, Q6's bounds summed; an MCP call, Q7's bound plus the server's `StopGrace` and `StopTimeout`; a kind with no bound of its own, a file tool, `killGrace` | `TestStuckThresholdPerKind_0087` (on a fake clock, per kind: just before its threshold the run is `stopping`; just after, `stuck`) | PL64: one threshold, `killGrace` plus `waitDelay`, for every kind (the client terminal case reads `stuck` inside its bound) |
| R70 | The supervisor's own cost per live tree (record pass 4, Q21's "improve resource efficiency") | decided (the owner's Q21 words, R59; fact: the gap between the minimal and the gobble-sized builds is package initialisation, Probes; `GODEBUG=inittrace=1` reports each package's initialisation time and allocation) | (1) P0 measures gobble's package initialisation with `GODEBUG=inittrace=1` and records the heaviest; those in gobble's own packages move their work from `init` and package-level variables to first use (`sync.OnceValue`), which also shortens every gobble start; another module's are reported, not changed. (2) At its dispatch the supervisor sets `GOMAXPROCS` to 1 and returns its heap to the operating system once (`debug.FreeOSMemory`) before it starts the tool. (3) P0 and the supervisor phase measure private memory and start overhead as "Probes" did, on the Linux machine and this macOS machine, before and after (1) and (2), and record them; no saving is claimed before then | `TestSupervisorLeanRuntime_0087` (both Unix: a test hook in the supervisor writes its `GOMAXPROCS` and whether its heap was returned to its stderr, which gobble logs (R57): 1 and yes) | PL70: the lean step dropped (the log reads the machine's CPU count and no return) |
| R71 | An unsupervised Unix tree: a host that did not call the hook (an SDK host, a test binary without it), a supervisor that failed to start or reported another build id (R17) (record pass 4, the review's M-a) | decided (the owner's Q21 words "align with our platform and sdk idioms" and "better harden", R59; the fleet's idiom, acp-go-sdk2's `0029-MADR-unix-client-death-pdeathsig.md`: `Pdeathsig` SIGKILL on Linux, the child started from a goroutine locked to its thread until it is reaped; fact: a blocked wait already holds one OS thread per child, `os/pidfd_linux.go:108`, `os/exec_unix.go:63-64`, so the lock costs no thread more) | gobble is the tree's ladder runner (R7, R40, R62, R67); the tool starts with `Setsid` (R6) and, on Linux, `Pdeathsig: SIGKILL`, from a goroutine locked to its OS thread that then waits on the tool and unlocks only after the reap; on Linux Q5 option 1's token scan runs at its end (R8); the registry marks it unsupervised and `/ps` shows it (R48). A crash leaves a macOS tree, and a Linux tree's members, to the sweep (R34). A supervisor is started with no `Pdeathsig` and starts its tool with none (R3) | `TestUnsupervisedTreeShape_0087` (Linux: a helper tool reads `PR_GET_PDEATHSIG` as SIGKILL; both Unix: its parent is gobble and it leads its own session); `TestPdeathsigStartSurvivesThreadExit_0087` (Linux: the start called from a goroutine locked to its thread that then returns; the tool lives until its stop, acp-go-sdk2's D14 case); `TestPdeathsigEndsLeader_0087` (Linux: a helper gobble SIGKILLed; the unsupervised leader's held pipe reads end of file); `TestSupervisorHasNoPdeathsig_0087` (Linux: the supervisor's and its tool's `PR_GET_PDEATHSIG` read 0) | PL71a (pass 3's PL3a): `Pdeathsig` dropped; PL71b (pass 3's PL3c): the start made on the caller's goroutine, unlocked (the thread-exit case kills the tool); PL71c: `Pdeathsig` set on the supervisor (`TestSupervisorHasNoPdeathsig_0087` fails, and R33's grandchild pipe never reads end of file) |
| R73 | Where 0087's warn lines other than the sweep's go: Q9's (R17), Q10's (R18), Q14's (R41), Q17's (R45), Q20's stuck line (R49), and R57's and R58's supervisor failures (record pass 4, the review's M-c) | open (Q23) |  |  |  |
| R74 | The exit report, one line per live tree at the exit set's start, which was Q19 option 1's second half and which Q19 option 2, ruled, does not name (record pass 4, the review's M-d) | open (Q24) |  |  |  |
| R75 | What acp-go-sdk2 exports beyond the Windows tree start R5 needs, and so where the hook, the ladder and the supervisor live (record pass 4: Q2's ruling and Q21's "changes to the sdk", answered "acp-go-sdk2") | open (Q25) |  |  |  |

### Superseded at record pass 8: the rows as pass 7 left them

Kept verbatim, 2026-12-19, for the rows record pass 8 rewrote against 0089: R28 and R30, re-decided, and R49, re-opened; each row
above is the one in force.

| Row | Condition | Status | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- | :--- |
| R28 | A minion run's claim, by its expiry or by the timer of a held claimant (0076's R419 and R464) | decided (0076's R446, R419 and R464, Amendment 41's Rows table, committed at `e1512bf`; 0076 superseded by 0089 on 2026-12-17) | no stop of its own: the run's turn was cancelled first, so its tools met R26; a call still running is R15's and shows as Q20 rules | 0076's: `TestMinionReleased_0076/no_call_after_claim` (R446) and `TestMinionLifecycle_0076/claimant_held` (R464) | 0076's: PL446 and PL464a |
| R30 | `Agent.Close` | decided with the record; the order by 0089's L2/L3 ("after each tree's `Shutdown` wait, every scope runs `StopAll`, deepest first"; 2026-12-17, superseding 0076's R421) | after `endTurns` (`acpserver/minion.go:216-245`; 197-228 at `cb50112`; since 0076 P6b preceded by each link's `endRuns` within the same deadline, `acpserver/agent.go:572-577`), every scope runs `StopAll`, deepest first; `Agent.Close` does not wait for the runs to end: the process's wait is the exit set's (R31, Q12) | `TestAgentCloseStopsEveryScope_0087` (fake runs record their `Stop` order: a depth-2 minion's, then its parent's, then the root's) | PL30: roots only |
| R49 | The stuck warning, and whether the model is told (0076's R457, Q217) | decided (the owner, 2026-12-10: "Also tell the model", Q20 option 3, against the recommended option 1) | Q20 option 1: one warn line names the session, the tool, the title, its age and the time since the cancel (where it goes: R73); `/ps` shows `stuck` (R48); 0076's R419 expiry warning and its `<minions>` list name a stuck call of a `stopping` run *(0076 superseded by 0089 on 2026-12-17; the expiry warning and its `<minions>` naming continue under 0089's rows that carry them)*. And the expired run's report to the parent's model also says "its <tool> call `<title>` had not stopped": one sentence per stuck call, only in the report of a run that expired with a stuck call, about 15 to 30 tokens each by the title's length (an estimate, not measured); the model may run the command again or wait on it. This changes the report 0076-MADR R419 decides (its row in [0076-MADR](0076-MADR-minion-sub-agents-on-any-model-over-in-process-acp.md), "R419"): a dated pointer there is owed before the views phase (the review's M-e) | `TestStuckWarningAndReport_0087` (on a fake clock: a background minion whose shell call is held past its bound; at R419's expiry the warning and `<minions>` name the call, the report the parent's model receives carries the sentence once, and `/ps` shows `stuck`) | PL49a: the sentence left out of the report; PL49b: the call named before it is `stuck`, inside its bound (R64) |
