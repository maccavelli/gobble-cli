---
status: complete
date: 2026-12-31
associated-madr: "0095-MADR-wall-clock-free-tests.md"
---
<!-- markdownlint-disable MD013 MD024 MD033 MD036 MD060 -->

# Implement making gobble's tests wall-clock-free

Associated MADR: [0095-MADR-wall-clock-free-tests.md](0095-MADR-wall-clock-free-tests.md)

*(2026-12-26: proposed. The owner has not approved it, and nothing has started. The owner ruled on O1 to O6 on 2026-12-26, and the
MADR records each as a decided row. The missing-case review has run, the owner ruled M1 to M3 (rows R38 to R41), and the MADR is
`accepted` (2026-12-26). The review also found an ordering defect in this PLAN: P0 built code before the MADR was accepted, with the
review and acceptance inside P0. They now come first (step 0 below), and P0 builds only after the MADR is accepted. This PLAN
stays `proposed` until the owner approves it; P0 cannot start before that. P4 also waits for 0089 P6 to be committed, P4's one S5
site waits for an acp-go-sdk2 release, and P7's one S9 site waits for a go-llmprovider-sdk release.)*

*(2026-12-27: approved by the owner, quoted exactly: "Approve; start P0 after P6 lands (Recommended)". 0089 P6 is committed
(`dde6e76`, on main at `2f61aa9`). `in-progress`: P0 pass 1 ran on 2026-12-27; see the execution record.)*

*(2026-12-27: the owner ruled pass 1's deviation 1, quoted exactly: "Create the guard before the bubble". P0 pass 2 built
it, with MADR R41 amended; see the execution record.)*

*(2026-12-27: the code review of P0 passes 1 and 2 returned FIX REQUIRED. The owner ruled, quoted exactly: "Out of
preflight, host step (Recommended)" and "Fixed virtual budget (Recommended)", and authorised a third pass: "Pass 3: all
four (Recommended)". MADR rows R42 and R43 and R41 (9); P0's step 4, step 6 and Files row, Verification and P8 amended
below; see the execution record, P0 pass 3.)*

*(2026-12-27: the delta review of P0 pass 3 returned FIX REQUIRED; the owner authorised a fourth pass, quoted exactly:
"Pass 4: deterministic (Recommended)". The owner's rulings on go-llmprovider-sdk 0105 ("Amend 0095 now (Recommended)",
"Second seam in auth", "Release 0105 first as v1.37.0 (Recommended)") amend P7 step 3; acp-go-sdk2 0067's chosen
`(*Process).Abandon()` amends P4 step 12. MADR R19, R30, R40, R41 (9), R42 and the new R44; see the execution record,
P0 pass 4.)*

*(2026-12-27: the owner ruled on the sweep's speed, quoted exactly: "Parallel across hosts (Recommended)". P1, P2 then P3,
P5 and P6 run as four parallel streams, each in its own scratch clone, with records and landing run by the coordinator; see
"Parallel streams" under Implementation Steps.)*

## Goal

No gobble test passes or fails because of a window of real time. Every A and D site in the MADR's survey is converted to the
pattern its row decides. Every safety timer takes the hang-guard form (T9). Each converted test passes under the three load
plants and fails on its row's defect plant.

## Scope

In scope:

* The test files of the 219 A, D and B-risk sites, and the files P0 adds through R13.
* The B-ok sites, which take the same hang-guard form (R6).
* Six small non-test seams: S1 in `internal/cli/permission.go`, S2 in `internal/cli/term` (the `Gated` options), S3 in the
  `internal/fsx` glob matcher, S4 in `internal/cli/modeldata.go`, S6 in `mcpclient/mcptest/mcptest.go`, and S8 (the session
  stamp-order seam, R4) in internal/cli. *(2026-12-27, MADR R44: and S10, a test-only listing-option hook in
  `llm/provider/list.go`, nil in production, in P7 step 3.)* *(2026-12-27, MADR R45: and S11, a test-only session hook in
  `llm/provider/signinrun.go`, nil in production, in P7 step 3; eight seams in all.)*
* The `hangGuard` helper (T9, R5, R41) in `internal/testwait`, which P0 creates, its self-test, and archtest rule 16 (only acptest,
  mcptest and `_test.go` files import it).
* The pin bumps of acp-go-sdk2 (P4) and go-llmprovider-sdk (P7) in `go.mod` and `go.sum`, once each release exists.
* Two new scripts, `scripts/wallclock_survey.py` and `scripts/wallclock_plant.py`, with their self-tests, and a Makefile target
  that runs those self-tests from `make preflight`. *(2026-12-27, MADR R42: only the survey's self-test, with
  `scripts/check_wallclock_preflight.py`, runs from preflight, as `make check-wallclock-scripts`; the plant harness's
  self-test is `make check-wallclock-plant`, a pre-push host step.)*
* A paragraph in `docs/guides/developing.md` that names the test patterns.

Out of scope:

* The N and I classes (R9, R10).
* The scanner gate (FU1).
* The probe, perf, live and shells-tagged tests, excluded by name in R12: the `probe-conhost`, `probe-conpty` and `probe-pty` targets and their harness tests, `make perf`, and the tests under the `live` and `shells` tags.
* Any product behaviour change (R33).
* The acp-go-sdk2 seam S5 itself. It is built under that repository's own MADR and PLAN (placeholder in R19, written separately). This PLAN only records the dependency and bumps the pin.
* The go-llmprovider-sdk seam S9 itself (R40), likewise: its own MADR and PLAN (placeholder in R40, written separately); this PLAN records the dependency and bumps the pin.
* Any file of 0090 or of another stream's live phase (R34, R38). 0090's owner is another session and must adopt R38's rule before 0090 builds (MADR FU2); the coordinator relays it.

## Implementation Steps

### Common to every phase

* **Where it builds.** Git worktrees are not used (program rule). ~~A phase builds in one of two ways. Either it builds in the main
  working tree, sequenced against the other streams (0089 P6, 0090): P0 lists each stream's uncommitted files, and a pass starts
  only when none of them is in the phase's file list. Or it builds in~~ *(Struck 2026-12-27 for P1 to P3, P5 and P6: see "Parallel
  streams" below; they build only in a scratch clone. P4, P7 and P8 keep either option.)* A phase builds in a scratch clone (`git clone`, based on origin/main at or
  after `e9777de`), and the clone's commits come back to the main repository as a fetched branch ref
  (`git fetch <clone> <branch>:<ref>`) that the coordinator merges. The local main was two commits behind on 2026-12-26
  (`e8e8691`, `e9777de`); updating it is the coordinator's job. A phase commits only after its gates pass. The owner commits and
  pushes.
* **Not colliding with 0089 P6.** P6's uncommitted files are in the shared tree (MADR F11). P1 to P3 and P5 to P7 touch none of
  them, so they may build in the shared tree or in a scratch clone. P4 touches five of them, so it does not start until P6 has
  committed, and it then builds from a base that includes that commit. Before every pass, the pass re-lists P6's and the other
  streams' changed files with `git status --porcelain` and compares them with the phase's file list. A phase that finds one of
  those files in its way stops as a deviation.
* **Pass numbering.** The execution record numbers each pass of a phase. A third pass on one phase is a deviation and goes to the
  owner.
* **Plants.** LP1 and LP2 run through `scripts/wallclock_plant.py`. LP3 and every DP are planted on a scratch clone through
  go-shared's `scripts/plant.py`, from the sibling checkout, never copied here. The planted tree is always a scratch clone, never the shared tree.
* **Gates.** Every phase runs these gates on the tests it changed. A heavy run goes through `run-on-host` or `run-heavy`, one at a
  time on each host.
  * G1, the Linux host:
    `run-on-host --need linux --race -- env GOMAXPROCS=2 go test -race -count=50 -timeout 30m -run '<changed tests>' <packages>`.
  * G2, the macOS host, where the CI failures appeared:
    `~/.agents/skills/available-dev-hosts/scripts/run-heavy -- env GOMAXPROCS=2 go test -race -count=50 -timeout 30m -run '<changed tests>' <packages>`.
  * G1 and G2 carry the explicit `-timeout` (R41), so the 10-minute default neither caps a `-count=50` run nor sets the hang
    guard's deadline. The guard fires at that timeout minus 5 s.
  * G3, the native Windows host: `run-on-host --need windows -- go test -count=50 -timeout 30m -run '<changed tests>' <packages>`. There is no
    `-race`, because CI runs no race on Windows (`.github/workflows/ci.yml:100-105`).
  * G4, the load plants: LP1 and LP2 on the Linux and macOS hosts, plus LP3 and the row's DP on a scratch clone.
  * G5, the module: `go test -count=1 ./...` and `make race` through `run-on-host` (`--race` for `make race`), then
    `make pre-add-check FILES="<changed files>"` and `make preflight` on the macOS host.
  * G6, the survey: `python3 scripts/wallclock_survey.py --files <phase files>` lists no A or D site, and no B-risk or B-ok site
    that the hang guard converts, other than those a ruling keeps.
* **The guard inside a bubble** *(2026-12-27, MADR R41 (6) to (8), the owner's ruling "Create the guard before the
  bubble")*. A wait outside a bubble calls `testwait.For`, `testwait.Until` or `testwait.Context` with the test's `t`. A
  wait inside a `synctest` bubble uses a `Guard` that the test makes with `g := testwait.New(t)` before `synctest.Test`,
  and calls `g.For`, `g.Until` or `g.Context` with the bubble's `t`; a helper that waits inside a bubble takes the `Guard`
  as a parameter. `testwait.New` or a package function called inside a bubble fails the test naming the misuse.
* **Exit criterion.** Every phase exits when there is no blocker, every row the phase owns has its test, every LP passes and every
  DP is caught, and G1 to G6 are green. The execution record keeps each command's exit code and the path of its log.

### Parallel streams (amendment, 2026-12-27)

The owner's ruling, quoted exactly: "Parallel across hosts (Recommended)". It amends the sequencing of this PLAN (the
~~P0 to P8 order~~ in Rollout, and the main-tree option under "Where it builds"). Four streams run at once, each a fresh
agent per phase and per pass:

| Stream | Phases | Host for its gate runs (one host per phase gate, the owner's ruling of 2026-12-20) |
| :--- | :--- | :--- |
| A | P1 | this macOS machine, `run-heavy` |
| B | P2, then P3 (same package, serial) | the Linux machine, `run-on-host --host <linux-host>` |
| C | P5 | `run-on-host --need any --no-wsl` (queued) |
| D | P6 | `run-on-host --need any --no-wsl` (queued) |

A race run goes to a host where the race detector works (`--race`; Linux or macOS, never the Windows laptops). Never WSL.
Each brief for a heavy run names `run-heavy` or `run-on-host`, and no two heavy runs are briefed onto one host at once; C and D
queue on whatever host `pick-host` returns. The three-host suite (Verification) runs once, before the push.

1. **Isolation.** Each stream builds in its own scratch clone at the then-current main, never in the shared tree, and commits
   on a throwaway branch in that clone with `git commit --no-edit` (the global hook writes the message). The coordinator fetches
   the branch (`git fetch <clone> <branch>:<ref>`), reviews it, and lands it on main in the order of item 5, rebasing first if
   main moved. P3 starts from the clone's own P2 commit; a P2 or P3 pass that follows a review starts a fresh clone.
2. **Records in parallel.** No stream edits this PLAN, the MADR or `docs/README.md`. Each writes its execution-record entry
   ("### Pn, pass k (date)") and every deviation to a scratch file, and the coordinator merges them into this PLAN at landing,
   in landing order. A deviation that changes a decision stops that stream and goes to the owner; the other streams go on.
3. **Shared files, checked against the P1, P2, P3, P5 and P6 file lists (2026-12-27).**
   * `scripts/wallclock_survey.py` (the `CLASSES` table, keyed by file, function and site text): every phase's G6 run needs
     its converted sites' entries changed. Overlap: all streams. Assigned: each stream edits only the entries for its own
     files, nothing else in the script. Table entries sit on separate lines, so a rebase conflict here is adjacent-line and
     trivial for the coordinator; a stream that needs a script logic change (not an entry) stops, as a deviation.
   * `internal/cli/term/`: P1 (`resize_test.go`, `consolein_test.go`, `flush_test.go`, `resize_unix_test.go`) and P2
     (`cancelin_test.go`, and the `GatedOptions` hooks in the non-test `term` file, S2). Same package, no shared file. Assigned:
     P1 touches test files only; S2 belongs to stream B. A new package-level helper in either stream is named with its own
     prefix; the coordinator runs `go vet ./internal/cli/term/` on the merged result.
   * `internal/cli/` package `cli`: P1 (`reprint_test.go`, view tests), P2 and P3 (stream B). Same package, no shared file.
     Overlap risk is a test-helper name defined twice (for example `waitUntil` P3, `expect` P2, `lineWithin` P2). Assigned:
     helpers stay in the stream that the phase's step names (`print_test.go`, `models_test.go`, `regular_test.go`,
     `firstrun_test.go` and the others in P2 and P3); P1 adds none to a file of B. Landing order below catches a duplicate at the
     build.
   * `internal/testwait` (committed in P0), `internal/archtest`, `Makefile`, `docs/architecture.md`, `docs/guides/developing.md`,
     `go.mod` and `go.sum`: no stream of P1 to P3, P5 or P6 edits them. A stream that needs a change to `internal/testwait`
     (a missing helper form) stops as a deviation; `Makefile`, `architecture.md` and `developing.md` are P8's, `go.mod` and `go.sum`
     P4's and P7's.
   * P5 (`internal/fsx`, `internal/filelock`, `internal/auth`, `internal/config`, `internal/permission`, `internal/session/jsonl`)
     and P6 (`mcpclient`, `tool/builtin`, `internal/proctree`): disjoint from each other and from P1 to P3. The three
     `regular_test.go` helpers (`internal/cli`, `internal/config`, `permission`, `fsx`, `mcpclient`) are in different packages.
     P6's `mcpclient/mcptest` seam S6 is P4's, not P6's.
   * 0090's uncommitted drafts and any 0090 build (R34, R38): 0090's `tool/builtin` shell work may reach P6's `shell_test.go`.
     P6 re-lists changed files at its start (Common step) and stops if one is in its way; it is not edited around.
4. **Landing order and conflicts.** The coordinator lands in this order: P1, P5, P6, then P2, then P3 (P2 and P3 land in
   sequence from one stream). If two streams touch the same file, the later one rebases at landing. The coordinator resolves a
   trivial conflict (the survey table entries above) and re-runs the changed packages' tests; a non-trivial conflict goes back
   to a fresh agent with a self-contained brief, not to a resumed one. Every landed phase is re-checked with
   `python3 scripts/wallclock_survey.py --check --files <phase files>` on the merged tree.
5. **What stays serial.** P4 waits for acp-go-sdk2 `v1.40.0` at step 12 only; its other steps may run once 0089 P6 is in,
   which it is, and they are not part of these four streams unless the owner adds a fifth. P7 waits for go-llmprovider-sdk
   `v1.37.0`. P8 is last. P4 and P7 each take `go.mod` and `go.sum`, so they land serially with each other.

### Step 0. The record's review and acceptance (done before P0; no code)

The missing-case review of the MADR ran on 2026-12-26, and the owner's rulings M1 to M3 are decided rows R38 to R41. The MADR is
`accepted` (2026-12-26). P0 builds nothing until this PLAN is also approved by the owner. This step is complete and carries no
work for P0.

### P0. Re-ground, coordinate with other streams, and build the tools (M). Builds only after the MADR is accepted and this PLAN is approved.

1. Re-ground the MADR's cited lines at the phase base: F1, F3, F7, F8, F10, F11, R16 to R32, and the evidence index. Any line
   that moved is recorded in a dated entry before P1.
2. Port the survey to `scripts/wallclock_survey.py`, standard library only, Python 3.12 or later, with `subprocess` from argument
   lists. Key the overrides by file, enclosing function and site text, not by line (R37). Extend the scan with R13: string
   durations that reach a fixture's environment or config (`ParseDuration`, `Env*` values), and `sleep` in child command lines.
   Re-run the survey at the base:
   * A, D and B-risk must be 67, 38 and 114, plus R13's sites. Any delta is recorded with its sites.
   * Each C, F and X site is re-checked against R7, R8 and R11.
   * The 21 rows that drifted (MADR F3) are listed by name.
   * R39: the survey flags `httptest`, `net`, `exec` and `os.Pipe` in every T1 test; each flagged T1 site is re-mapped (the
     P7 site `signinrun_test.go:1051` is R40's).
3. Add `scripts/wallclock_plant.py`. It runs named tests under LP1 (`GOMAXPROCS=1`, `-count=50`) and LP2 (`-count=20` beside twice
   as many busy processes as the host has CPUs). It prints one PASS or FAIL line for each test in each mode, goes on after a
   failure, and exits non-zero if any case failed.
4. Self-test both scripts:
   * Run the survey on a fixture tree with one site of each class, and see it fail when one fixture's class is broken.
   * Run the plant harness on a fixture test with a 10 ms window. It must FAIL under LP2. A fixed copy of that test must PASS.
     *(2026-12-27, MADR R42: a real window decides this self-test, so it is `make check-wallclock-plant`, a pre-push host
     step, and not in preflight or CI. `scripts/check_wallclock_preflight.py`, in `make check-wallclock-scripts`, fails
     when preflight would run it; plants: the self-test put back in `check-wallclock-scripts`, `check-wallclock-plant`
     called from preflight, and the survey self-test taken out of preflight.)* *(Added 2026-12-27, pass 4: the check
     also flags a dry-run line that names the target `check-wallclock-plant`; plant: a literal
     `make --no-print-directory check-wallclock-plant` recipe line in preflight.)*
   * *(Added 2026-12-27, MADR R43.)* The survey lists `context.WithTimeoutCause` and `context.WithDeadlineCause` sites;
     plant: the old pattern restored.
5. Check 0089 P6's state and every other live phase's. List the changed files of 0089 P6 and of every later live 0089 phase, of
   0090, and of any other stream, and compare them with each phase's file list (MADR F11, R34, R38). Any site the sweep finds in
   such a stream's files is listed for that stream, not edited. P1 to P3 and P5
   to P7 must touch no P6 file. P4 waits for P6's commit. `mcpclient/fixture_0087_test.go` changed in `e8e8691`, so P6 of this
   PLAN (the mcpclient phase) starts from a base that includes it.
6. Create the `hangGuard` helper (T9, R5, R41) in `internal/testwait`, and archtest rule 16 beside rules 14 and 15
   (`internal/archtest/check.go:601-636`). The package is internal and separate so that acptest (`acptest/pair.go:60`, non-test
   code) and mcptest can import it, and rule 16 lets only those two and `_test.go` files do so. Self-test cases, each seen failing
   on a broken input:
   * an event that never comes, under a short `-timeout`, fails naming the wait, with every goroutine's stack printed before
     `t.Fatalf`;
   * with less time than the 5 s grace left, the guard fires at the real deadline, not at once (a test after a first hang in the
     same binary, and a wait inside `t.Cleanup`);
   * an event that comes returns without failing;
   * `-timeout 0` waits without limit;
   * rule 16 flags an import from non-test code outside acptest and mcptest, and passes the two allowed packages and `_test.go`
     files.
   * *(Added 2026-12-27, deviation 1's ruling, MADR R41 (6) to (8).)* `testwait.New(tb)` reads the deadline outside any
     bubble and returns a `Guard` whose `For`, `Until` and `Context` work inside a bubble on `Epoch` plus the time left at
     `New`; a `Guard` made before the bubble works inside it; `New`, or a package function, called inside a bubble fails
     naming the misuse. Plants: the misuse check removed; the captured deadline not used, or not mapped, on a bubble's
     clock.
   * *(Added 2026-12-27, MADR R41 (9), the owner's ruling "Fixed virtual budget (Recommended)".)* On a bubble's clock
     the deadline is `Epoch` plus `testwait.BubbleBudget` (10 minutes), with no grace, whatever real time was left at
     `New`; with no deadline a wait in a bubble has no limit. Plants: the real time left at `New` restored as the
     bubble's budget; the grace applied on a bubble's clock.
   * *(Added 2026-12-27, MADR R41 (9) re-worded, the owner's ruling "Pass 4: deterministic (Recommended)".)* Past the
     deadline, on a bubble's clock and on the real one, a wait whose event is already there returns it on every run
     (`-count=200`), and a wait with no event fails at once; `Until` checks its condition again when the timer fires; a
     `Context` whose cancel has begun ends `Canceled`; a failure on a bubble's clock names the bubble's budget. Plants:
     `For`'s plain select restored (under `-count=200`); `Until` without the second check; `ErrHang` set after a cancel
     began; the bubble's failure text naming go test's `-timeout`.
7. Record the cross-repository dependencies: the acp-go-sdk2 MADR and PLAN for S5 (R19) and the go-llmprovider-sdk MADR and PLAN
   for S9 (R40), each number to be assigned and written separately, and each release. Only P4 step 12 and P7 step 3's
   `lateRenewals` site depend on them. P0 records their status, and does not build them.

Files: `scripts/wallclock_survey.py`, `scripts/wallclock_plant.py`, `internal/testwait`, `internal/archtest/check.go` (rule 16) with its test, their fixtures under `scripts/testdata/wallclock/`, and the
`check-wallclock-scripts` self-test target in the Makefile, ~~run by `make preflight`~~. *(Added 2026-12-27, deviation 2:
`docs/architecture.md`, its `internal/testwait` row and rule 16. Pass 2 also amends the MADR, R41 with notes on T9 and
R17, for deviation 1.)* *(Amended 2026-12-27, MADR R42: preflight runs the target, which now holds only the survey's
self-test and the new `scripts/check_wallclock_preflight.py`; the plant harness's self-test is its own
target, `check-wallclock-plant`, outside preflight and CI, run as a pre-push host step (Verification, and P8 step 4).
Pass 3 also amends the MADR: R41 (9), R42 and R43.)*

Exit: the survey reproduces, or every delta is recorded; both scripts have been seen failing on a broken input; every cited line
matches; the stream check is recorded; the `hangGuard` helper and rule 16 have been seen failing on a broken input.

### P1. term, editor and view (M: A 10, D 11, B-risk 10)

1. `internal/cli/term/resize_test.go`: R16. Show the red at the base under LP3, then convert.
2. `internal/cli/term/consolein_test.go`: R17. Run the console stub helpers (`waitStarted`, `give`, `result`) inside the bubble.
   Their 2 s and 3 s bounds take the hang-guard form (R15). *(2026-12-27, R41 (6) to (8) and R17's note: each test makes
   `g := testwait.New(t)` before `synctest.Test`, and the helpers take `g` and call `g.For` with the bubble's `t`; none
   calls `testwait.New` or a package function inside the bubble.)*
3. `internal/cli/editor/resize_test.go`: T1, on the `editor/keys_test.go` precedent. The sleeps before the first draw become
   `synctest.Wait`. The settle timer (`editor.go:484`) runs virtually.
4. `internal/cli/reprint_test.go`: the sleeps before the next prompt (`:73`, `:237`) and after a clear (`:80`, `:244`) become waits
   for the prompt text and the end marker of the reprint (T4). The view settle tests (`:137`, `:180`) go into a bubble (T1).
5. `internal/cli/term/flush_test.go:31` and `resize_unix_test.go:22`: the hang-guard form. `TestWatchResizeSignal` uses a real signal, so
   it cannot go into a bubble.

| Row | Tests | Plants |
| :--- | :--- | :--- |
| R16 | `TestPollSizeNotices` | LP3 red at the base; DP1 (notify on every tick); DP2 (never notify) |
| R17 | `TestConsoleWaitBound`, `TestConsoleRuleOnlyOnAConsole`, `TestConsoleNoMarkWithoutWaitingRead`, `TestConsoleWaitsForLateMark` | DP: `MarkWait` ignored |
| R1, R3, R25 | `TestReprintOnSettle`, `TestReprintFramesKeepThePrompt`, `TestResizesReprintOnce`, the `resizeRun` cases | DP: the settle timer reprints on every resize |
| R1, R25 | `TestLineSessionReprintsOnResize`, `TestLineSessionReprintsWhatCameBefore`, `TestViewReprintsAtTheNextLineEnd`, `TestLateReprintGoesToTheEditor` | DP: the reprint happens mid-line |
| R15 | `TestFlushInputOnAPipe`, `TestWatchResizeSignal`, the console stub helpers | the helper's DP |

### P2. Gated input and the line harness in internal/cli (L: A 26, D 1, B-risk 11; seams S1, S2, S7)

1. S2 (R27): add the wait-entered and drop-complete hooks to `term.GatedOptions`. Convert `internal/cli/term/cancelin_test.go`:
   `notWithin` becomes a non-blocking check after the hook fires, and the 50 ms sleeps become the wait-entered hook.
2. `internal/cli/gated_unix_test.go`: the read-start, `Returned` and drop-complete hooks replace every sleep and window (`:98`,
   `:118`, `:136`, `:138`, `:172`, `:195`, `:235`).
3. S1 (R26): add the read-context seam in `permission.go:209-213`, and convert `gated_unix_test.go:255`.
4. `internal/cli/terminput_test.go`: `giveUp` (13 callers) cancels on the hook, not after 100 ms. `TestAbandonedRead` waits for
   drop-complete. `TestOwedLFAfterADelay` runs over `io.Pipe` in a bubble.
5. `internal/cli/giveup_test.go` and `readers_test.go`: read-start signals (T4).
6. S7 (R32): the line harness's input stub signals when a read is parked. Convert `login_test.go:839`, `:899` and
   `firstrun_test.go:251`.
7. Helpers that take the hang-guard form: `expect` (`firstrun_test.go:47`, 29 callers), `lineWithin` (13 callers), `noFurtherOffer`
   (`fileaccess_0092_test.go:85`), `signal_test.go:167`, and the 3 s read contexts in `gated_unix_test.go` (`:160`, `:239`,
   `:625`).

| Row | Tests | Plants |
| :--- | :--- | :--- |
| R27 | `TestCancelableWait`, `TestCancelableWakePipe`, `TestCancelableGiveUp`, `TestCancelableTimedWait`, `TestGatedRaceDropSize`, `TestAbandonedRead`, the `giveUp` callers, `TestFlushAtGiveUp`, `TestPermissionReadsTerminalInput` | DP: the drop skipped; DP: the wait-entered hook fired before the read waits (the hook moved), so the test fails |
| R26 | `TestPermissionTimedWaitOverLayer` | DP: the Esc deadline never applied |
| R32 | `TestFirstRunTypeAhead`, `TestEditorKeepsKeysTypedWithLogin`, `TestFirstRunTypeAheadDroppedBeforeRepeatedOffer` | DP: an extra prompt planted after the read |
| R1, R25 | `TestOwedLFAfterADelay` | DP: the owed LF not consumed |
| R15 | `expect`, `lineWithin`, `noFurtherOffer` and their callers; `TestWatchSignalsMarksInterrupt` | the helper's DP |
| R33 | the existing `term` and permission tests, unchanged | none |

### P3. Listings, model data and the shared helpers in internal/cli (M: A 5, D 8, B-risk 13; seam S4)

1. `internal/cli/models_test.go`, `oauthsessions_test.go` and `sdkcache_test.go`:
   * The `endListings` bounds (`models_test.go:268`, `oauthsessions_test.go:212`, `sdkcache_test.go:136`) go into a bubble (T1),
     or onto `endListingsWait` and `refreshWaitBound` set to an hour (T2).
   * The "must not return yet" checks (`oauthsessions_test.go:178`) become T4.
   * The fake lister's unwind (`models_test.go:299`, `:305`) becomes T5.
2. `internal/cli/modeldatarun_test.go` and `modeldatatty_unix_test.go`: set `modelDataExitWait` to an hour at `:583` and `:66`
   (T2). `:477` is R4: the exit wait knob at an hour (T2). S4 (R29) is for `:887-899`.
3. `internal/cli/modeldatahandin_test.go:80`: T8.
4. `internal/cli/modeldata_windows_test.go:28`, `:48`: R14 (T1).
5. `internal/cli/sessions_test.go:49`: R4. Add S8, the stamp-order seam, and replace the 5 ms sleep with it (T7).
6. The shared helpers take the hang-guard form: `waitUntil` (`print_test.go:314-324`, R21), `waitFor` and `waitForWithin`
   (`models_test.go:327`), `within` (`regular_test.go:34`), `startFact` (`sdkcache_test.go:52`), `startRefresh`
   (`oauthsessions_test.go:156`), and the remaining inline B-risk sites (`choice_test.go:154`, `modeldata_test.go:603`, `:640`,
   `internal/cli/complete/builddir_0077_test.go:67`).

| Row | Tests | Plants |
| :--- | :--- | :--- |
| R3, R23, R25 | `TestEndListingsBound`, `TestEndListingsRefreshBound`, `TestEndListingsCacheBound`, `TestRunEndsListings`, `TestEndListingsWaitsForARefresh` | DP: `endListings` does not wait for the listings |
| R23 | `runEndACPCommand`, `runEndInteractiveCommand` cases | DP: the run waits the full exit wait, so it hangs under the hour knob and `-timeout` names it |
| R29 | `TestModelsRefreshCmd_0072/timeout_120s` | DP: `mode.wait()` returning 60 s |
| R4 | `TestModelDataRunEnd_0072`, `mustRun` callers, the session-stamp test (`sessions_test.go:49`) | DP: the exit wait skipped; DP: equal stamps |
| R14 | `TestModelDataHeldWindows_0072` | DP: the retry dropped (Windows host) |
| R1 | `TestModelDataRefreshCost_0072` | DP: the document kept alive, so the test hangs and `-timeout` names it |
| R15, R21 | every caller of the converted helpers, through the package run | the helper's DP |

### P4. acpserver, acpclient, agent and subagent (L: A 13, D 7, B-risk 50, plus R13's three tests; seam S6; S5 pin bump). Starts after 0089 P6 is committed. Only step 12 (the S5 site) also waits for the acp-go-sdk2 release.

1. Everything below except step 12 proceeds without the SDK release. `TestCloseAbandonsAStuckAgent` (`close_test.go:105`) is left as it is until step 12.
2. T2 with `setCloseWait(time.Hour)`:
   * `agent_test.go:359`
   * `minion_0076_test.go:804`, `:857`, `:933`
   * `title_test.go:326`
3. T4 or T1 for the negative windows:
   * `authsignin_test.go:774`
   * `minionask_0076_test.go:453`
   * `minionentries_0076_test.go:932`
   * `acpclient/conn_test.go:295`
4. T5 for fixtures that sleep:
   * `agent_test.go:339`
   * `acpclient/close_test.go:55`
   * the fixture listings in `authreal_test.go:566` and `:641`, which wait for the request's context only
   * `minionask_0076_test.go:476`
5. T8 for `handin_test.go:218`.
6. `authreal_test.go:456`: a hook on the auth lock's wait (`otherWriter`, T4).
7. The progress AfterFunc tests (`minionrun_0076_test.go:262`, `:612`) go into a bubble (T1).
8. S6 (R31): add the hold file to `mcptest`, and convert `TestStartupWait`, `TestSessionSettingsApplied` and R13's three
   `notices_test.go` tests. Remove `EnvDelay` once nothing uses it.
9. acpclient and acptest: the cleanup bound (`acptest/cleanup_test.go:86`) goes into a bubble, and `close_test.go:78` goes into a
   bubble or onto `SetCloseTimeout` (T2).
10. The helpers take the hang-guard form:
    * `waitFor` (`title_test.go:85`, 29 callers), `waitUntil` (`authsignin_test.go:128`, 19 callers) and `siEnv.result` (`:538`)
    * `noRelayGoroutines`, `callbackServersAbove`, `waitAsked` (`extensions_test.go:58`, `minionask_0076_test.go:256`),
      `awaitRequests`, `waitRequests`, `waitWaiting`, `waitCostUpdates` and `served`
    * `acptest`'s `Connect` cleanup (`pair.go:60`)
    * `agent/agent_test.go:428`, and `subagent/pool_test.go` (`:17`, `:108`, `:170`)
    * the inline acpserver sites in the MADR's survey
11. Polls that let the test carry on, out of order, when they expire become T4 waits that fail when the event never comes:
    `minion_0076_test.go:831`, `minionrun_0076_test.go:354` and `prompt_test.go:496`.
12. ~~open~~ *(done 2026-12-28, P4 pass 3: pin `v1.40.0`; see the execution record)* S5 (R19, R30), after the acp-go-sdk2 release that carries the abandon-bound seam (its own MADR and PLAN; placeholder: the
    acp-go-sdk2 record, number to be assigned, written separately): bump gobble's pin to that release (`go get`, then `go mod tidy`
    leaves `go.mod` and `go.sum` changed only by the pin). Then set the bound to an hour in `TestCloseAbandonsAStuckAgent` (T2),
    so the abandon path returns when the stuck agent is dropped, and the wrong path hangs and `-timeout` names it. If the release
    is not out when the other P4 steps are done, P4 lands without this step, and step 12 lands as its own commit later; P8 does not
    close until it has landed.
    *(Amended 2026-12-27, MADR R19 and R30. The acp-go-sdk2 record is `0067-MADR-abandon-an-in-process-agent-on-demand.md`
    with its PLAN; the seam is `(*agentproc.Process).Abandon()`, and the release is `v1.40.0`. The step is:*
    1. *The pin: `go get github.com/maccavelli/acp-go-sdk2@v1.40.0`, then `go mod tidy`, from `v1.38.0` (`go.mod:15`).
       That also brings `v1.39.0` and `v1.39.1` into gobble. 0087-PLAN P3 moves the same pin to `v1.39.1`. If 0087 P3
       has landed, this is the minor bump from `v1.39.1` alone. If this step lands first, the execution record lists the
       `v1.39.x` changes it carried, and 0087 P3's bump is already met, which that PLAN's record then states. Whichever
       lands second re-runs the other's tests that touch `agentproc` or `proctree`.*
    2. *The hook: `acpclient/export_test.go` gains a test-only function beside `SetCloseTimeout` that calls
       `c.proc.Abandon()` on a `*Conn`. It is test code; no product file changes (R33).*
    3. *The test: `TestCloseAbandonsAStuckAgent` calls `SetCloseTimeout(t, time.Hour)`, calls the hook, calls `Close`,
       and asserts `errors.Is(err, agentproc.ErrAbandoned)`, with no elapsed-time check.*
    4. *The plant: the hook made inert. With `closeTimeout` an hour, `Close` waits out both steps, the test hangs, and
       the plant run's short `-timeout` names it.*

Shared with 0089 P6: `acpserver/minion_0076_test.go`, `minionask_0076_test.go`, `minionrun_0076_test.go`, `settings_test.go` and
`minionbg_0076_test.go` (R34).

| Row | Tests | Plants |
| :--- | :--- | :--- |
| R23 | `TestCloseWaitsForTurn`, `linkClosedAgentClosed`, `linkClosedTurnEndedBeforeLog`, `linkClosedTurnNotReleased`, `TestTitleRace` | DP: close waits for the full `closeWait`, so it hangs and `-timeout` names it |
| R2 | `TestAuthenticateShownStepAcknowledged`, `questionOneAtATime`, `rollUpCancelWaits`, `TestBlockedUpdatesArriveInOrder` | DP: the gate let through early |
| R1 | `Stream` (the slow-stop fake), `TestCloseWaitsForHandlers`, `questionLateAlways`, `TestModelDataRefreshCost_0072` (acpserver), `otherWriter` | each row's DP |
| R3, R25 | `Run` (`minionrun_0076_test.go:262`), `TestMinionProgressAfterEnd_0076`, `TestCleanupWaitsForHandlers`, `TestCloseBoundedWhenAHandlerHangs` | DP: a progress update after the end; DP: the close timeout ignored |
| R31, R13 | `TestStartupWait`, `TestSessionSettingsApplied`, `TestNoticesWhenOffered`, `TestNoNoticeWithoutTheCapability`, `TestNoticesAreNotReplayed` | DP: the hold released before the first prompt |
| R19, R30 | `TestCloseAbandonsAStuckAgent` (step 12) | DP: the abandon never happens, so the test hangs and `-timeout` names it *(2026-12-27: the hook in `acpclient/export_test.go` made inert)* |
| R15 | every converted helper's callers | the helper's DP |

### P5. fsx, filelock, auth, config, session/jsonl and permission (M: A 5, D 7, B-risk 12; seam S3)

1. S3 (R28): add the step counter, and set the bound against the matcher at the base. Convert `TestGlobLinear`.
2. `internal/fsx/write_test.go:184`: `renameWindow` set to an hour (T2). `workspace_test.go:220`: count reader iterations (T6).
   `lock_test.go:40`: a non-blocking check once the waiter is parked (T4).
3. `createnew_0079_test.go:186`, `internal/filelock/lock_test.go:54`, `:96` and `:120`: a bubble (T1). flock does not block, so the
   bubble settles.
4. `internal/auth/logins_test.go:114`: a bubble around the held-lock call (T1). `store_windows_test.go:21`: R14.
5. `regular_retry_test.go:78` and `write_windows_test.go:34`: R4. Each runs in a bubble and asserts the exact virtual wait (T1).
6. The helpers take the hang-guard form: `bounded` (`fsx/regular_test.go:35`), `within` (`internal/config/regular_test.go:42`,
   `permission/regular_test.go:37`), `session/jsonl` (`crash_test.go:214`, `fileclosed_0089_test.go:128`, `:144`, `:164`), and the
   inline sites.

| Row | Tests | Plants |
| :--- | :--- | :--- |
| R20, R28 | `TestGlobLinear` | DP: a backtracking matcher |
| R23 | `TestReplaceFileNotTransient` | DP: a missing file retried, so it hangs and `-timeout` names it |
| R1 | `TestWriteIsAtomic`, `TestLockSerialises` | DP: a torn write; DP: the lock not held |
| R3, R25 | `TestCreateNewTempRemoval_0079`, `TestLockRetries`, `TestLockOutlastsPiBudget`, `TestLockDeadline`, `TestLogins_LockRefreshHeldWithDoneContext` | DP: no retry; DP: the deadline ignored |
| R14 | the `holdBriefly` callers (Windows host) | DP: the retry dropped |
| R4 | `TestReadRegularFileRetryLoop`, `TestReplaceFileGivesUp` | DP: the retry skipped, so the exact virtual wait is missed |
| R15 | the helpers' callers | the helper's DP |

### P6. mcpclient, tool and proctree (M: A 4, D 2, B-risk 9)

1. R18: `mcpclient/proc_test.go:91`, `:95`, `:110` and `:138` on `proctree.FakeClock` (T3). In `goneWithin` (`:66`) the ladder
   uses the fake clock and the PID poll takes the hang-guard form.
2. `mcpclient/fixture_0087_test.go:122` (`:101` before `e8e8691`): the child exits once its answer is flushed and acknowledged,
   not 100 ms later (T5).
3. `mcpclient/manager_test.go:199`: the tool sleeps forever, and the 500 ms timeout must be reported (T4 on the result, with the
   hang guard).
4. `tool/builtin/shell_test.go:90` on the fake clock (T3). `:96`: the background writer waits on a file the test never creates,
   and the test checks that the process tree is empty. `:125` takes the hang-guard form.
5. `tool/builtin/read_test.go:361`: a read-path hook proves that no blocking open happens (T4). `runBounded` (`:346`) takes the
   hang-guard form.
6. `internal/proctree/tree_test.go:76` (`gone`), `mcpclient/regular_test.go:38` and `tool/builtin/fileops_test.go:231`: the
   hang-guard form.

| Row | Tests | Plants |
| :--- | :--- | :--- |
| R18, R24 | `TestStopGraceOption`, `TestStopStubbornServer`, `TestStopPoliteServer`, `TestBashTimeoutStopsTheTree` | DP: the grace option ignored; DP: no kill after the grace |
| R1 | `serve0087` cases, `TestCallTimeout`, `TestReadRefusesFIFO` | DP: the answer dropped on exit; DP: the timeout ignored; DP: a blocking FIFO open |
| R15 | the helpers' callers, `TestBashCancel` | the helper's DP |

### P7. llm/provider (S: A 4, D 2, B-risk 9; R22; seam S9 in go-llmprovider-sdk for one site)

1. `list_test.go:228`: a bubble (T1).
2. `signin_test.go:247` and `:259`: the paste input blocks on its context only (T5), so a wrong path hangs and `-timeout` names
   it.
3. `offline_test.go:200`: a bubble (T1). `signinrun_test.go:1051` (`lateRenewals`, in
   `TestStartSignInRenewalOutlivesTheListing`, `:984`) does not go into a bubble: it runs over `httptest.NewServer`
   (`login_test.go:117`) through `http.DefaultTransport` (`signin_test.go:34`), and goroutines waiting on sockets are not durably
   blocked (R39), so the bubble's clock never reaches the SDK's 10 s listing bound or the 11 s renewal. Its conversion is R40's
   S9, a listing-bound seam in go-llmprovider-sdk (placeholder: the go-llmprovider-sdk MADR and PLAN, numbers to be assigned,
   written separately). After that release, bump gobble's pin (`go get`, then `go mod tidy` leaves `go.mod` and `go.sum` changed
   only by the pin), ~~set the bound to an hour (T2), and the wrong path hangs and `-timeout` names it~~ *(struck 2026-12-27,
   MADR R40's amendment: an hour-long bound loses the test's claim)*. Until then this one site
   stays as it is; P7 lands without it if the release is not out, the site lands as its own commit later, and P8 does not close
   until it has landed.
   *(Amended 2026-12-27, MADR R40 and R44, the owner's ruling on go-llmprovider-sdk 0105, quoted exactly: "Amend 0095 now
   (Recommended)". The go-llmprovider-sdk record is `0105-MADR-injectable-model-listing-bound.md` with its PLAN; the seam
   is `catalog.WithListingContext(fn)`. The step is:*
   1. *The release order and the pin. 0105 releases first, as `v1.37.0` (the owner: "Release 0105 first as v1.37.0
      (Recommended)"), and 0102 moves to `v1.38.0`. `go get github.com/maccavelli/go-llmprovider-sdk@v1.37.0`, then
      `go mod tidy`, from `v1.35.2` (`go.mod:16`). ~~That also brings `v1.36.0` (0100, 0103)~~; the execution record lists
      what the bump carried, and the `llm/provider` and `internal/cli` package runs pass against it before the test
      changes.* *(Corrected 2026-12-27, record fix after P0, MADR R40 (f): the bump brings `v1.36.0` (0100, 0103) and, under 0105 LB-Q3, 0102's Phase 1: `chatcompat.DiscoveryEndpointsFromEnv`, `chatcompat.WithDiscoveryEndpoints`, `wizard.Options.LocalServerEndpoints` and the `LLMPROVIDER_DISCOVERY_ENDPOINTS` variable. No gobble file uses them, so no gobble behaviour changes; the execution record names them as carried.)*
   2. *The hook (R44, S10): an unexported `[]llmprovider.Option` in `llm/provider/list.go`, nil in production, which
      `listWith` appends after the options it builds today; a helper in `llm/provider/export_test.go` sets it and
      restores it in `t.Cleanup`.*
   3. *The test, the event-ended bound. Its `fn` records that it was called and returns a context the test ends as a
      deadline ends it, ~~using the helper 0105 provides for that end~~ *(corrected 2026-12-27, MADR R40 (c): 0105's `eventBound` is test-side in the SDK, so gobble writes its own small event-ended context in `llm/provider`'s test files, whose `Err` is `context.DeadlineExceeded` once the test ends it; a plain `WithCancelCause` reports `Canceled` and takes 0105 LB28's static path. `fn` returns it for its first call only, the listing's own bound (`discovery.go:278`), and an unended `context.WithCancel(parent)` for any later call, the nested fetch bound (`discovery.go:421`): ending both at once is a random pick, and the own bound is the one the token wait, and so the held renewal, reads)*. `lateRenewals` holds the renewal on a channel the
      test releases, not on `time.After(listingBound + time.Second)` (`signinrun_test.go:1051`), and reports that the
      renewal started. The test waits, through `internal/testwait`, for the call of `fn` and for the renewal to start.
      It then ends the bound, waits for the listing to call the returned `CancelFunc`, and only then releases the
      renewal. The rotated and refused assertions stay as they are. `listingBound` and its comment go.*
   4. *The renewal's own bound: 0105's second seam, in `auth` (the owner: "Second seam in auth"), for
      `oauthRefreshAttemptTimeout`, 15 s (`auth/oauth_session.go:56`). ~~The test sets it so that no 15 s real bound sits
      in the renewal's path. If gobble cannot reach it through R44's hook or its sign-in options, that is a deviation:
      stop and prompt.~~ *(Settled 2026-12-27, record fix after P0, MADR R40 (e) and the new row R45: the seam is `(*OAuthSession).UseRefreshAttemptContext`, called on the session before `checkListing` (0105 LB6). gobble reaches it through a second test-only seam, S11: an unexported `func(*auth.OAuthSession)` variable in `llm/provider/signinrun.go`, nil in production, which `finish` calls with `sess`, when `sess != nil`, before `checkListing` (`signinrun.go:208`); a helper in `llm/provider/export_test.go` sets it and restores it in `t.Cleanup`. The test's hook gives the session a function returning `context.WithCancel(parent)`.)*
   5. *The plants: DP1, `finish` saves without the token wait (`signinrun.go:215` skipped), so both subtests fail on
      their assertions. DP2, the hook not applied in `listWith`, so the wait for `fn`'s call is never met and the hang
      guard names it.* *(2026-12-27: and DP3, R45's hook not called in `finish`: the renewal runs under the 15 s attempt bound, and the test's assertion that the held renewal's request context has no deadline fails.)*
   *(Added 2026-12-30, MADR R46, S12, after go-llmprovider-sdk `v1.38.0`.)* Bump the pin to `v1.38.0` and `authcontract`
   to `v0.1.1`; add the hook and its `export_test.go` helper; `TestSignInRunKiloKeyVerified`'s "stalled" subtest passes
   both options and asserts that its profile request carries no deadline. Red first: the assertion fails before the hook
   is applied. Plants DP4 and DP5.
4. `retry_example_test.go:81` (R22): remove the 100 ms wall-time assertion (`:81-83`). The bubble's exact assertions at `:71-76`
   stay. Then add a dated note to [0004-PLAN-go-module-architecture.md](0004-PLAN-go-module-architecture.md) Phase 3's acceptance
   criterion (`:333`, `:869`): the wall-time bound is withdrawn by [0095-MADR-wall-clock-free-tests.md](0095-MADR-wall-clock-free-tests.md)
   R22, because the bubble's virtual-time assertions already prove the back-off, and a wall-clock bound could fail a loaded runner.
5. The helpers and inline sites take the hang-guard form: `login_test.go:432`, `sdkcache_test.go:66`, `sessions_test.go:122`, `:132`,
   `signin_test.go:781`, `:816`, `signinrun_test.go:1178`, `:1189`, and `stream_test.go:49`. At `stream_test.go:49` the round
   tripper blocks on `w.first` only.

| Row | Tests | Plants |
| :--- | :--- | :--- |
| R1, R25 | `TestListFallsBack`, `TestSignInGrokBrowser` | DP: the fallback skipped; DP: the input read twice |
| R3, R25 | `TestRetrySettings` | DP: retry waits ignored |
| R40 | `TestStartSignInRenewalOutlivesTheListing` (`lateRenewals`; step 3, after the SDK release) | ~~DP: the renewal bound ignored, so the test hangs and `-timeout` names it~~ *(restated 2026-12-27, MADR R40:)* DP1: the save does not wait for the renewal, so both subtests fail; DP2: R44's hook not applied, so the hang guard names the wait for `fn`'s call |
| R46 | `TestSignInRunKiloKeyVerified` *(added 2026-12-30)* | DP4: the verify-option hook not applied; DP5: one of the two options left out; each fails the no-deadline assertion |
| R44 | the `llm/provider` package run, unchanged; `TestStartSignInRenewalOutlivesTheListing` *(added 2026-12-27)* | R40's DP2 |
| R39 | every T1 test, through P0's survey | DP: a socket planted in a T1 test is flagged |
| R22 | `TestRetryBackoffInVirtualTime` | DP: the back-off ignores its waits, so the exact virtual-time assertion fails |
| R15 | the helpers' callers | the helper's DP |

### P8. Close-out (S)

1. Run `scripts/wallclock_survey.py` over the whole module at the final base. No A or D site remains, and no B-risk or B-ok site
   remains. Each remaining class matches its row. Tests other streams added since P0 (R38) are listed and sent back to those
   streams ~~before the re-tag~~ *(corrected 2026-12-31: before the `v0.15.0` release (R35, amended 2026-12-30); v0.14.0 is
   published and is not re-tagged)*, and the survey flags none in this sweep's own files. The S5 site (P4 step 12) has landed, so the survey shows no D site in `acpclient/close_test.go`.
   *(Added 2026-12-31: `internal/cli/acp_test.go:60`, the B-ok 15 s context in `TestACPLoginOffersMenu`, assigned to P8 at
   P3's landing, takes the hang-guard form, `testwait.Context` (R6, T9), with its survey entry removed; plant: the
   consent's answer never given, so the guard names the wait.)*
   *(Added 2026-12-31, P8 pass 2, the owner's ruling quoted exactly: "Convert it (Recommended)".
   `internal/proctree/ladder_0087_unix_test.go:34`, the B-ok 30 s timer in the "termline" child helper, which no phase's
   file list held (P8 pass 1, "Open" 1), is P8's. The child waits for SIGTERM, or exits when its stdin closes, with no
   timer, so it cannot outlive its test; the parent closes the child's stdin in cleanup, and reads the child's lines under
   `testwait.For` (R6, T9); the survey's entry for the site is removed. Plants: the child never exits, so the hang guard
   names the wait; the ladder broken, so `TestLadderContinuesStoppedMember_0087` still fails.)*
2. Add the patterns T1 to T9 to `docs/guides/developing.md`, with a pointer to the MADR.
3. Update the README rows. Move this PLAN to `complete`, and the MADR stays `accepted`.
4. *(Added 2026-12-27, MADR R42.)* Run the plant harness's self-test as a host step on the macOS host:
   `~/.agents/skills/available-dev-hosts/scripts/run-heavy -- make check-wallclock-plant`, exit 0 with every case PASS,
   recorded with its log path. It is not part of preflight or CI; `make check-wallclock-scripts` fails if preflight runs it.
5. *(Added 2026-12-31, MADR R47, the owner's ruling quoted exactly: "Pin it in P8 (Recommended)".)*
   `TestSignInRunKiloKeyVerified` gains a "headers fail" subtest: `Options.Headers` fails for the Kilo check's profile
   request alone, which the subtest marks through R46's `auth.WithRequestContext` hook, and the sign-in must fail with
   `ErrInvalidRequest` and the resolver's error, with no key and nothing stored. Red first: the subtest fails under DP6
   and DP7, which restore `v1.37.0`'s "cannot say". `checkListing`'s comment names the case; no product behaviour
   changes.

| Row | Tests | Plants |
| :--- | :--- | :--- |
| R47 | `TestSignInRunKiloKeyVerified` ("headers fail") *(added 2026-12-31)* | DP6: `headerTransport` returns the resolver's error unmarked; DP7: `checkListing` passes a transport failure from `VerifyKilo`; each fails the subtest. *(Added 2026-12-31, pass 3:)* DP8: `headerTransport` drops the resolver's error, keeping `ErrInvalidRequest`; DP9: the case's resolver removed and the profile request unmarked, so the helper's fallback names `errNoResolver` |
| R6 | `TestACPLoginOffersMenu` *(added 2026-12-31)* | P8-H10: the consent's answer never given, so the hang guard names the wait |
| R6, 0087 R62 | `TestLadderContinuesStoppedMember_0087` *(added 2026-12-31, pass 2)* | P8-H11: the "termline" child ignores SIGTERM and its stdin's close, so the hang guard names the wait for its line; P8-L1: the ladder sends no SIGCONT; P8-L2: the ladder sends SIGKILL before SIGTERM; each fails the test. *(Added 2026-12-31, pass 3:)* P8-H12: the ladder's `End` never returns, so the hang guard names "the ladder's End" |

## Verification

* For each phase: G1 to G6 green; every row the phase owns has its tests and plants as mapped above; the execution record keeps
  each command, its exit code, and its log path.
* Before the push that precedes ~~the re-tag~~ *(2026-12-30:)* the `v0.15.0` tag (R35): `go test -count=1 ./...` on the Linux, macOS and native Windows hosts, and
  `make race` on Linux and macOS, once, through `run-on-host`. `go mod tidy` leaves `go.mod` and `go.sum` unchanged.
  *(Added 2026-12-27, MADR R42.)* And the plant harness's self-test, a host step on the macOS host, one at a time with
  the other heavy runs: `~/.agents/skills/available-dev-hosts/scripts/run-heavy -- make check-wallclock-plant`. A real
  10 ms window decides it, so it is in neither preflight nor CI. Every push that changes `scripts/wallclock_plant.py`,
  `scripts/test_wallclock_plant.py` or `scripts/testdata/wallclock/plant/` runs it first, as does P8 (step 4).
* The MADR's Confirmation holds for every converted test: it passes LP1 to LP3 and fails on its DP.

## Rollout and Rollback

* **Rollout.** Each phase lands as its own commit on main, ~~in the order P0 to P8, with P4 after 0089 P6. A phase may land before
  the one numbered ahead of it only if both are outside P4 and its file list is disjoint.~~ *(Amended 2026-12-27: P1, P2 then P3,
  P5 and P6 are built in parallel streams and landed by the coordinator in the order in "Parallel streams"; P4, P7 and P8
  follow as before.)* ~~The v0.14.0 re-tag follows R35:~~ *(Amended 2026-12-30, the owner's ruling, quoted exactly: "v0.15.0 (Recommended)": v0.14.0 is already published, so the release after P8 is `v0.15.0`.)* The `v0.15.0` tag follows R35: after P0 to P8, with 0089 P6 committed and the S5 and S9 releases and pin bumps landed.
  The tag needs the owner's word in that turn, and macOS CI must be green on the tagged commit.
* **Rollback.** Each phase is test code. Four phases (P2, P3, P4 and P5) also add one or two seams, each of which behaves in
  production exactly as today (R33).
  Reverting a phase's commit restores that phase's previous tests and nothing else. No user-visible behaviour, no setting and no
  exported API moves, so a rollback needs no migration and no release note.

## Execution record

### P0, pass 1 (2026-12-27)

Base `2f61aa9` (main, with 0089 P6 committed as `dde6e76`). One host, this macOS machine: the heavy runs went through
`run-heavy`, one at a time. Nothing staged or committed. Log paths are under the pass's scratch directory, written
`<scratch>` here.

**Step 1, the re-ground.** The cites of F1, F3, F7, F8, F10, F11, R16 to R32 and the evidence index, 118 of them, were
listed in a cites file (`<scratch>/reground-cites-0095.tsv`, base `e9777de`) and run through
`python3 scripts/evidence/reground.py <cites> --head 2f61aa9`: exit 0, `reground: 118 cites: 118 held, 0 moved, 0 gone,
0 fail`. No MADR line moved. The PLAN's P4 cites into 0089 P6's files (`minion_0076_test.go:804`, `:857`, `:933`,
`minionask_0076_test.go:256`, `:453`, `:476`, `minionrun_0076_test.go:262`, `:354`, `:612`) were taken on P6's
uncommitted tree; at `2f61aa9` those sites sit at exactly those lines again (P6's commit put them back), so they hold.

**Step 2, the survey.** `scripts/wallclock_survey.py` ports the coordinator's scripts. Its 360 class entries are keyed by
file, enclosing function and whitespace-normalised line text, with an occurrence index only where one key holds sites of
two classes (27 entries); the comparison sites found by hand are located by a unique text in their file (R37). Run at
`e9777de` without the R13 extension it gives A 67, D 38, B-risk 114, B-ok 66, C 77, F 8, N 62, I 4, P 44, X 59, and no
entry unmatched: the MADR's counts. With R13 (string durations, a child's `sleep`) it finds 36 more sites, and one more is
`e8e8691`'s 1 ms poll (F3). Each was read and classified:

| Delta | Sites | Class | Phase |
| :--- | :--- | :--- | :--- |
| R13, the delay that decides a notice (F8) | `acpserver/notices_test.go:57` | A | P4 (S6, R31) |
| R13, the 2 s background writer behind `:96`'s window | `tool/builtin/shell_test.go:89` | A | P6 step 4, with `:96` |
| R13, `EnvDelay` feeding a D assertion | `acpserver/mcp_test.go:238`, `acpserver/settings_test.go:75` | D | P4 (S6, R31) |
| R13, a child's `sleep` the test kills or cancels | 12 sites in `minioncanceltree_0089_test.go`, `minioncanceltree_0089_windows_test.go`, `prompt_test.go` (2), `agent/agent_test.go`, `ladder_0087_unix_test.go` (3), `stop_0087_z_test.go`, `shell_0087_unix_test.go` (2), `shell_test.go:109` | C | none |
| R13, durations and words as data | 20 sites in `line_test.go`, `render/status_test.go`, `config/resolve_test.go` (4), `provider/cache_test.go` (4), `limit_test.go` (3), `wire_test.go` (2), `mcptest.go` (2 names), `manager_test.go:197`, `prompt_test.go:414`, `agent_test.go:417` | N | none |
| `e8e8691`'s poll (F3) | `mcpclient/fixture_0087_test.go:89` (`stall`) | C | none |
| 0089 P6's commit | `acpserver/minionqueued_0089_test.go:104`, in a bubble | X | none |

So at `2f61aa9`: 577 sites, A 69, D 40, B-risk 114, B-ok 66, C 90, F 8, N 82, I 4, P 44, X 60, none unreviewed, every entry
matched. The working tree with P0's files adds the five sites of `internal/testwait/testwait_test.go` (C 3, N 1, X 1):
582. P6's commit added no A, D or B-risk site, so R38 sends nothing back to 0089.

* **C, F and X re-checked (R7, R8, R11).** The survey's re-check list (an X site outside a found bubble, a C site whose
  own select case fails the test) is empty at `2f61aa9`, after one entry's note: `agent/retry_test.go:33`
  (`probing.Probe`) is X because every `probing` is made inside `synctest.Test` (read, `retry_test.go:92-321`). Every
  other C, F and X site is the same text, in the same function, as at `e9777de`, where it was classified by reading.
* **The 21 drifted rows (F3)**, by name, as the line-keyed classes missed them at `e9777de`: `clientexit_0089_test.go`
  `clientExitDeaf`; `minion_0076_test.go` `linkClosedAgentClosed`, `linkClosedRootClosedWhileOpening`,
  `linkClosedTurnEndedBeforeLog`; `minionask_0076_test.go` `waitAsked`, `questionOneAtATime`, `questionLateAlways`;
  `minionbg_0076_test.go` `waitsFor`, `untracked`, `deafBound`; `minionclose_0089_test.go` `closeSpawnRaces`;
  `minionrun_0076_test.go` `TestMinionProviderRefusals_0076`; `miniontask_0089_test.go` `runPanicAfterCancel`,
  `runOuterCancelReachesTurn`; `stoppaths_0089_test.go` `waitingServed`; `waitingturn_0076_test.go`
  `TestWaitingTurnInterim_0076` (2); `mcpclient/fixture_0087_test.go` `stall`, `serve0087`, `mainThreadExited`, `marked`.
  Keyed by text, all classify; between `e9777de` and `2f61aa9` 52 sites moved lines and every entry still matched.
* **R39.** The survey follows each T1 test, existing or planned, through its callers and the package helpers it calls (to
  depth 3) to `httptest.`, `net.`, `exec.` or `os.Pipe(`. No function that holds a bubble today is flagged. Two planned T1
  sites are, and are re-mapped: `internal/cli/oauthsessions_test.go:212` (`TestEndListingsRefreshBound` reaches
  `heldIssuer`'s `httptest` server) takes P3 step 1's other choice, T2 with `refreshWaitBound` at an hour; and
  `llm/provider/signinrun_test.go:1051` (`lateRenewals`, through `signInIssuer` and `newTestIssuer`) is R40's S9 site.

**Steps 3 and 4, the plant harness and the self-tests.** `scripts/wallclock_plant.py` runs each `PKG:TEST` alone under LP1
(`GOMAXPROCS=1`, `-count=50`) and LP2 (`-count=20` beside twice as many busy processes as the host has CPUs), always
with an explicit `-timeout` (default `30m`), prints one PASS or FAIL line per test and mode, goes on after a failure,
fails a test `go test` does not find, and exits 1 on any FAIL. `scripts/test_wallclock_survey.py` (10 cases) runs the
survey over `scripts/testdata/wallclock/survey`, one site of each class with its own tables, and over copies with lines
moved, a socket planted in a bubble and an EXTRA site gone. `scripts/test_wallclock_plant.py` (4 cases) runs the harness
on `scripts/testdata/wallclock/plant`, a Go module copied to a temporary directory: `TestWindow` gives about 8 ms of this
host's unloaded work (sized by `TestCalibrate`) a 10 ms window and fails under LP2; `TestFixed`, the same work with no
window, passes LP1 and LP2. Finding while building it: on this macOS machine a short burst of a process that has just
woken is not slowed by LP2's load (8 ms of work took 6.4 ms beside 20 busy processes), so the fixture spends 300 ms of CPU
first; with that, five self-test runs in a row passed. `make check-wallclock-scripts` runs both, and `make preflight`
runs that target.

**Step 5, the streams.** `git status --porcelain` at the pass's start: ` M docs/README.md`, `?? docs/decisions/0090-MADR-*`,
`?? docs/decisions/0090-PLAN-*`, all 0090's (another session's drafts); 0090 has not started. No later 0089 phase has an
uncommitted file. Of P0's files only `docs/README.md` is shared, and this pass changed only its two 0095 rows. No P6 file
is in the lists of P1 to P3 or P5 to P7; P4 may now build from a base that holds `dde6e76`, and P6 of this PLAN from one
that holds `e8e8691`, which `2f61aa9` does.

**Step 6, the hang guard and rule 16.** `internal/testwait` (stability internal): `For[T](tb, what, ch) T` waits for a
value or a close, `Until(tb, what, cond)` polls every 10 ms, and `Context(tb, what)` gives a context for code that takes
one, ending with `ErrHang`. Each waits until `t.Deadline()` less `Grace` (5 s), or until the deadline itself when less
than 5 s is left (never at once while time is left), writes every goroutine's stack (`runtime.Stack` with all) to the
log, then fails naming the wait (`Fatalf` for `For` and `Until`, `Errorf` from any goroutine for `Context`). With no
deadline (`-timeout 0`, or a `testing.TB` without `Deadline`) it waits without limit. Inside a synctest bubble see
deviation 1. Archtest rule 16 (`internal/archtest/check.go`, `checkRule16`): no non-test code imports
`internal/testwait` except `acpclient/acptest` and `mcpclient/mcptest` themselves (a package below either is refused);
`_test.go` files may. Its cases: the module, production code, another test-support package, a package under acptest, the two allowed
packages, and tests. The guard's self-tests: the time it asks for from each deadline (an hour, just over the grace,
exactly the grace, 3 s, a nanosecond, now, past, `-timeout 0`, no `Deadline` method); an event that comes; the dump
then the failure, in that order; `Until`; `Context` firing and cancelled; in a bubble; and four cases in a copy of the
test binary with a real `*testing.T`: a hang under `-test.timeout=1h` with the timer fired at once (the dump with the
waiting test's frame before the `Fatalf`, no `test timed out`), 3 s left after a first hang in the same binary and 2 s
left inside `t.Cleanup` (asked for exactly `3s` and `2s`, each failing naming its wait), `-test.timeout=0` (no timer
asked for), and a bubble whose event never comes (reported by the guard, not by synctest's deadlock check).

**Step 7, the other repositories.** S5 (R19, R30): the acp-go-sdk2 MADR and PLAN for the abandon-bound seam, number to be
assigned, are not written, and no release carries the seam; P4 step 12 waits for both. S9 (R40): the go-llmprovider-sdk
MADR and PLAN for the listing-bound seam, number to be assigned, are not written, and no release carries it; P7 step 3's
`lateRenewals` site waits for both. P0 builds neither.

**Gates (this macOS machine).**

| Gate | Command | Exit |
| :--- | :--- | :--- |
| pre-add | `make pre-add-check FILES="<the nine changed .go files>"` | 0 (a first run, exit 2, found `noctx` on `exec.Command` in the self-test; fixed to `exec.CommandContext`) |
| vet | `GOOS=linux\|darwin\|windows go vet ./internal/testwait/ ./internal/archtest/` | 0, 0, 0 |
| lint | `GOOS=linux\|darwin\|windows golangci-lint run --config .golangci.yml ./internal/testwait/... ./internal/archtest/...` | 0, 0, 0 |
| tidy | `go mod tidy -diff` | 0, no diff |
| archtest | `go test -count=1 ./internal/archtest/...` | 0 |
| race | `run-heavy -- env GOMAXPROCS=2 CGO_ENABLED=1 go test -race -count=50 -timeout 30m ./internal/testwait/` | 0 (`ok … 57.351s`) |
| G6 | `python3 scripts/wallclock_survey.py --check --files internal/testwait/testwait_test.go internal/archtest/check_test.go` | 0 |
| self-tests | `make check-wallclock-scripts` | 0 (survey 10 of 10, plant 4 of 4) |
| records | `make check-records`, `make markdownlint` | 0 (`rows=172 fail=0 skipped=16`), 0 (68 files, 0 issues) |

**Plants: 30 of 30 caught.** `run-heavy -- python3 <go-shared>/scripts/plant.py --repo . <scratch>/plants-p0.json`
(go-shared `6597b8c`), each plant on its own scratch clone: exit 0, `plants: 30 run, 30 caught, 0 not caught`. Each
plant and the first failure line that caught it:

| Plant | Row | Break | Caught by |
| :--- | :--- | :--- | :--- |
| H1 | R41 | no stack dump before the failure | `testwait_test.go:162: calls = ["fatal: …"], want a log then a fatal` |
| H2 | R41 | fires at once with less than the grace left | `testwait_test.go:115: after = 0s, true; want 5s, true` |
| H3 | R41 | no grace | `testwait_test.go:115: after = 1h0m0s, true; want 59m55s, true` |
| H4 | R41 | a timer under `-timeout 0` | `testwait_test.go:115: after = 0s, true; want 0s, false` |
| H5 | R41 | `For` does not wait | `testwait_test.go:275: For = 0, want 7` |
| H6 | R41 | no bubble handling (`t.Deadline` called in a bubble) | `TestAfterInBubble did not finish` |
| H6b | R41 | any panic of `Deadline` swallowed | `testwait_test.go:262: after returned from a Deadline that panicked` |
| H7 | R41 | a cancelled `Context` ends as a hang | `testwait_test.go:234: cause = testwait: the hang deadline came, want context.Canceled` |
| H8 | R41 | a `Context` at the hang deadline marks nothing failed | `testwait_test.go:223: calls = ["log: … the hang deadline came; every goroutine's stack: …"]` |
| H9 | R41 | `Until` returns after one poll | `testwait_test.go:193: polls = 1, calls []; want 3 and no failure` |
| H10 | R41 | a real `For` whose event never comes, the package run at `-timeout 8s`, no fake timer | `testwait_test.go:281: testwait: the planted wait: the hang deadline came; every goroutine's stack:` |
| A1 | R41 | rule 16 not checked | `check_test.go:343: missing "internal/cli imports …/internal/testwait"` |
| A2 | R41 | any `*test` package allowed | `check_test.go:343: missing "internal/fsaccess/fsaccesstest imports …/internal/testwait"` |
| A3 | R41 | a package below acptest allowed | `check_test.go:343: missing "acpclient/acptest/sub imports …/internal/testwait"` |
| A4 | R41 | tests refused | `check_test.go:340: unexpected edge:` |
| A5 | R41 | a real non-test import (archtest itself) | `check_test.go:340: unexpected edge:` (the module case) |
| S1 | R37 | a fixture class broken (TestWindow A to C) | `FAIL totals: totals {'A': 2, … 'C': 3, …}, want {'A': 3, … 'C': 2, …}` |
| S2 | R13 | string durations not scanned | `FAIL kinds: TestEnv's string duration and child sleep: …` |
| S3 | R37 | classes keyed by line | `FAIL moved_lines: totals after moving lines {…, 'UNREVIEWED': 10}` |
| S4 | R37 | occurrence ignored | `FAIL occurrence: TestTwice classes ['B-risk', 'UNREVIEWED'], want ['B-risk', 'A']` |
| S5 | R39 | helpers not followed | `FAIL r39_planned: missing 'R39 flag: pkg/sites_test.go:103 TestPlanned … -> listen (net.)'` |
| S6 | R39 | a socket in a bubble not flagged (the R39 DP) | `FAIL r39_plant: missing 'R39 violation: pkg/clean_test.go TestCleanBubble: TestCleanBubble (httptest.)'` |
| S7 | R37 | `--check` never fails | `FAIL check: --check over the fixture: exit 0, want 1` |
| S8 | R37 | KEEP ignored | `FAIL keep: KEEP not honoured:` |
| S9 | R37 | a missing EXTRA site silent | `FAIL extra_missing: exit 1, want 1 with the EXTRA problem:` |
| S10 | R37 | an unknown `--files` accepted | `FAIL bad_files: exit 0 for an unknown --files:` |
| W1 | R37 | LP2 starts no busy processes | `FAIL window_fails_under_lp2: exit 0, want 1 with a FAIL LP2 line naming the window:` |
| W2 | R37 | a pass reported as a failure | `FAIL fixed_passes: exit 1, want 0 with PASS LP1 and PASS LP2:` |
| W3 | R37 | a test go test does not find passes | `FAIL missing_test_fails: exit 0, want 1, the missing test failed and the next one run:` |
| W4 | R37 | an unknown mode accepted | `FAIL bad_usage: ['--modes', 'LP9', '.:TestFixed']: exit 0, want 2:` |

**Exit.** Every P0 step done; both scripts, the guard and rule 16 seen failing on broken input; every cited line held; the
stream check recorded; the gates green on one host. P0 does not exit until the owner rules deviation 1.

**Deviations.**

1. *(2026-12-27, ~~open: the owner's ruling is needed before P0 can exit~~; ruled 2026-12-27, quoted exactly: "Create the
   guard before the bubble". Built in pass 2, which removes the fallback described here; MADR R41 (6) to (8).)* R41 says the guard fires at `t.Deadline()` less
   5 s. Inside a `synctest` bubble `t.Deadline()` panics (`testing: t.Deadline called inside synctest bubble`, seen in
   this pass's first run of `TestForInBubble`), and the bubble's clock is virtual, so no real deadline can be read
   there; yet P1 runs the console stub's helpers, which take the guard, inside bubbles (R17, R15). As built, pending the
   ruling: the guard recovers that one panic (any other panic goes on) and waits `BubbleSpan`, 24 hours of the bubble's
   virtual time, longer than any bound the code under test sets, an hour knob included. The bubble's clock moves only
   when every goroutine in it is durably blocked, so a wait whose event never comes is reported, naming the wait with
   the dump, as soon as the bubble blocks (`TestChildBubbleHang`); an event an hour of virtual time away still comes
   first (`TestForInBubble`). No real time decides. A bubble kept busy forever by a ticker reaches 24 virtual hours only
   after that many ticks, and until then go test's own `-timeout` is the guard. The MADR gains an amendment to R41 when
   the owner rules.
2. *(2026-12-27, ~~a follow-up, not built~~; fixed in pass 2, as its brief directs, with `docs/architecture.md` added to
   P0's files.)* `docs/architecture.md` lists the archtest rules and the packages; it does not
   yet name rule 16 or `internal/testwait`. ~~It is outside P0's files. P8's docs step, or a docs audit of this phase,
   adds both.~~

### P0, pass 2 (2026-12-27)

The owner's ruling on pass 1's deviation 1, quoted exactly: "Create the guard before the bubble". Base `2f61aa9` with pass
1's uncommitted files. One host, this macOS machine; heavy runs through `run-heavy`, one at a time. Nothing staged or
committed. The stream check of step 5 holds: `git status --porcelain` shows only 0095's files and 0090's two untracked
drafts (another session's; not touched), and `docs/README.md` carries 0090's lines beside this pass's two 0095 rows.

**The guard (MADR R41 (6) to (8)).** `internal/testwait` now has `New(tb) *Guard`, which reads `tb.Deadline()` and the
real time left; it is called outside any bubble. `(*Guard).For[T](tb, what, ch) T`, `(*Guard).Until(tb, what, cond)` and
`(*Guard).Context(tb, what)` take the waiting test's `t` (the bubble's, inside one) and work outside and inside a bubble.
The package functions `For`, `Until` and `Context` are `New(tb)` and the method in one call. `New` on a bubble's clock
calls `tb.Fatalf` naming the misuse ("testwait: New called inside a synctest bubble, where the test's deadline cannot be
read: make the Guard before synctest.Test and pass it in") before any `Deadline` call, and returns nil to a fake `tb`
whose `Fatalf` returns; the package functions then return zero values (a cancelled context). Pass 1's `BubbleSpan`,
`deadlineOf` and the panic recovery are removed. The mapping: on a bubble's clock the deadline is `Epoch` (midnight UTC
2000-01-01, where `testing/synctest` documents every bubble's clock starts) plus the real time left at `New`, so one
deadline holds for every wait in the bubble and the 5 s grace and the rule for less than 5 s left apply to it. A clock
is a bubble's when `time.Now` carries no monotonic reading, which `Time.String` documents as its final `m=` field and
which the runtime leaves out inside a bubble (`runtime/time.go`, `time_runtimeNow`, Go 1.27.5); `TestOnBubbleClock` pins
both that and the epoch. Go 1.27.5 allows a type parameter on a method; gofmt, vet and golangci-lint 2.15.0 (built with
Go 1.27.5) accept it.

**Self-tests.** Kept from pass 1: the time asked for from each deadline (plus real time passing), an event that comes,
the dump then the failure, `Until`, `Context` firing and cancelled, a panic of `Deadline` going on (now through `New`),
and the four child cases. New: `TestAfterOnBubbleClock` (an hour left at `New`: 59m55s at the bubble's start, 55 s
59 minutes in, 3 s three seconds before, 0 at and past the deadline, no limit with no deadline);
`TestOnBubbleClock`; `TestNewInBubbleFails` (`New`, `For`, `Until` and `Context` inside a bubble each record the misuse
alone and never call `Deadline`); `TestGuardMadeOutsideWorksInBubble` (a `Guard` made at a fixed time with an hour
left: an event an hour less 6 virtual seconds away comes, an event that never comes fires at exactly `Epoch` plus 59m55s
with the dump and a failure naming the wait; `Until` and `Context` with a minute left fire at exactly 55 s, and a
cancelled `Context` ends `Canceled`); and the child case `TestChildNewInBubble` (with a real `*testing.T`, `New` in a
bubble fails naming the misuse, never with testing's `t.Deadline called inside synctest bubble` panic, and does not
return). `TestChildBubbleHang` now makes the `Guard` before the bubble. Pass 1's `TestAfterInBubble` and
`TestForInBubble` are replaced by these. The survey's table gains the one new child site
(`TestChildNewInBubble`, C); `internal/testwait/testwait_test.go` now holds nine sites (C 4, N 1, X 4).

**Deviation 2.** `docs/architecture.md` gains an `internal/testwait` row in the package table and a paragraph for rule 16
after the numbered rules (written as a paragraph because the list stops at 13; see the follow-up below).

**Gates (this macOS machine).**

| Gate | Command | Exit |
| :--- | :--- | :--- |
| pre-add | `make pre-add-check FILES="<the five changed .go files>"` | 0 (`5 file(s) clean (gofmt, golangci-lint, govulncheck)`) |
| vet | `GOOS=linux\|darwin\|windows go vet ./internal/testwait/ ./internal/archtest/` | 0, 0, 0 |
| lint | `GOOS=linux\|darwin\|windows golangci-lint run --config .golangci.yml ./internal/testwait/... ./internal/archtest/...` | 0, 0, 0 (`0 issues.`) |
| tidy | `go mod tidy -diff` | 0, no diff |
| archtest | `go test -count=1 ./internal/archtest/...` | 0 |
| race | `run-heavy -- env GOMAXPROCS=2 CGO_ENABLED=1 go test -race -count=50 -timeout 30m ./internal/testwait/` | 0 (`ok … 58.041s`) |
| G6 | `python3 scripts/wallclock_survey.py --check --files internal/testwait/testwait_test.go internal/archtest/check_test.go` | 0 (a first run, exit 1, found the new child site unreviewed; classified C) |
| self-tests | `make check-wallclock-scripts` | 0 (survey 10 of 10, plant 4 of 4) |
| records | `make check-records`, `make markdownlint` | 0 (`rows=172 fail=0 skipped=16`), 0 (68 files, 0 issues) |

**Plants: 34 of 34 caught.** `run-heavy -- python3 <go-shared>/scripts/plant.py --repo . <scratch>/plants-p0b.json`
(go-shared `6597b8c`), each plant on its own scratch clone: exit 0, `plants: 34 run, 34 caught, 0 not caught`. A1 to A5,
S1 to S10, W1 to W4 and H10 are pass 1's, unchanged, and caught as in pass 1; H1 to H5 and H7 to H9 break the same
behaviour at the same code, now in the `Guard`'s methods, with the new tests added to their lists. H6 and H6b targeted
pass 1's panic fallback, which the ruling removed; they now break what replaced it. The first run of this file
(`plants: 34 run, 32 caught, 2 not caught`) had two defects of the plants file, not of the code: H6 as first written
(`return false`) left the `strings` import unused, so the package did not build; and H3's list missed
`TestGuardMadeOutsideWorksInBubble`, which also failed under it ("a failure is not the row's"). Both fixed in the plants
file; the second run is the one recorded. Each plant changed or added in pass 2 and the first failure line that caught it:

| Plant | Row | Break | Caught by |
| :--- | :--- | :--- | :--- |
| H1 | R41 | no stack dump before the failure | `testwait_test.go:311: calls = ["fatal: …"], want a log then a fatal` |
| H2 | R41 | fires at once with less than the grace left | `testwait_test.go:156: after = 0s, true; want 5s, true` |
| H3 | R41 | no grace | `testwait_test.go:156: after = 1h0m0s, true; want 59m55s, true` |
| H4 | R41 | a timer with no deadline | `testwait_test.go:156: after = 0s, true; want 0s, false` |
| H5 | R41 | `For` does not wait | `testwait_test.go:442: For = 0, want 7` |
| H6 | R41 | a bubble's clock not told from the real one | `testwait_test.go:222: time.Now inside a bubble not read as a bubble's clock` |
| H6b | R41 | a panic of `Deadline` swallowed in `New` | `testwait_test.go:405: New returned from a Deadline that panicked` |
| H7 | R41 | a cancelled `Context` ends as a hang | `testwait_test.go:384: cause = testwait: the hang deadline came, want context.Canceled` |
| H8 | R41 | a `Context` at the hang deadline marks nothing failed | `testwait_test.go:373: calls = ["log: … the hang deadline came; every goroutine's stack: …"]` |
| H9 | R41 | `Until` returns after one poll | `testwait_test.go:343: polls = 1, calls []; want 3 and no failure` |
| H10 | R41 | a real `For` whose event never comes, at `-timeout 8s` | `testwait_test.go:499: testwait: the planted wait: the hang deadline came; every goroutine's stack:` |
| H11 | R41 | the misuse check removed | `testwait_test.go:244: New in a bubble returned a Guard` |
| H12 | R41 | the real deadline used on a bubble's clock | `testwait_test.go:196: after = 236580h59m55s, true; want 59m55s, true` |
| H13 | R41 | no limit on a bubble's clock | `testwait_test.go:196: after = 0s, false; want 59m55s, true` |
| H14 | R41 | a fresh span per wait, not one deadline | `testwait_test.go:196: after = 59m55s, true; want 55s, true` |

**Follow-up (not built).** `docs/architecture.md`'s numbered import rules stop at 13: rules 14 and 15 (`fsaccesstest`,
`jsonltest`) are in `internal/archtest/doc.go`, whose comment says the architecture file lists them. Adding them is
outside P0's files.

**Exit.** Every P0 step done; deviation 1 built to the owner's ruling and deviation 2 fixed; the MADR amended (R41 (6) to
(8), notes on T9 and R17) and P1 step 2 and the common steps carry the new call pattern; both scripts, the guard and
rule 16 seen failing on broken input (34 plants); the gates green on one host. No blocker and no open deviation: P0 is
met. The commit is the owner's.

### P0, pass 3 (2026-12-27)

The code review of passes 1 and 2 returned FIX REQUIRED. The owner's rulings, quoted exactly: "Out of preflight, host
step (Recommended)" (Important), "Fixed virtual budget (Recommended)" (Minor), and the third pass itself, "Pass 3: all
four (Recommended)", which also covers the survey's `Cause` forms and the plant fixture's comment. Base `2f61aa9` with
passes 1 and 2's uncommitted files. One host, this macOS machine; heavy runs through `run-heavy`, one at a time. Nothing
staged or committed. The stream check holds: `git status --porcelain` shows only 0095's files and 0090's two untracked
drafts (another session's; not touched), and in `docs/README.md` only the two 0095 rows changed.

**1. The plant self-test leaves preflight (MADR R42).** `make check-wallclock-scripts`, which preflight runs, now holds
the survey's self-test and `scripts/check_wallclock_preflight.py`; the plant harness's self-test is its own target,
`make check-wallclock-plant`, outside preflight and CI, a pre-push host step named in Verification and P8 step 4.
`scripts/check_wallclock_preflight.py` expands `make -n preflight` (with the calling make's `MAKEFLAGS`, `MFLAGS`,
`MAKELEVEL` and `MAKEOVERRIDES` dropped, so the dry run is a make of its own) and prints `FAIL no_plant` when
`test_wallclock_plant.py` is among the commands preflight would run, directly or through a target it calls; its control
case, `FAIL control`, fires when the dry run fails or does not reach `test_wallclock_survey.py`. GNU make runs a recipe
line that names `$(MAKE)` even under `-n`, so the check's own recipe line names no `$(MAKE)` and the dry run does not
recurse into it. `docs/architecture.md` gains a `make check-wallclock-plant` entry beside the other targets outside
preflight, and the `scripts/test_wallclock_plant.py` docstring says where it runs.

**2. The fixed virtual budget (MADR R41 (9)).** `testwait.BubbleBudget` is `10 * time.Minute`. On a bubble's clock
`after` returns `max(Epoch.Add(BubbleBudget).Sub(now), 0)`, with no grace; `New` records only whether the test has a
deadline, and the `Guard`'s `left` field (the real time left at `New`) is gone. The real path, (2)'s grace and the rule
for less than 5 s left, is unchanged; with no deadline a wait in a bubble still has no limit. The package comment's
"No real time decides" now reads that inside a bubble the deadline does not depend on real time. Tests:
`TestAfterOnBubbleClock` on the budget (10 m at the start, 1 m nine minutes in, 3 s and 1 ns before with no grace, 0 at
and past); the new `TestBubbleDeadlineIgnoresRealTime` (a `Guard` made with 30 h, 1 h, 10 m, 1 m, 5 s, 3 s, 1 ns, 0 and
−1 s of real time left gets 10 m at the bubble's start and 9 m a minute in); `TestGuardMadeOutsideWorksInBubble` firing
at exactly `Epoch` plus 10 m with an hour, a minute and 3 s left at `New`, and a `Context` made once the deadline has
come firing at once with no more virtual time. The first race gate (`race.log`, exit 1, 2 of 50 runs) showed a defect
of this pass's test, not of the code: the `Context` subtest made its cancelled context after the hang, exactly at the
deadline, where (9) fires a new wait at once, so the timer raced `stop()` (`testwait_test.go:523: cause = testwait: the
hang deadline came, want context.Canceled`). The cancelled context now runs first, at the bubble's start, and asserts
it logged nothing; the wait made at the deadline is pinned as its own assertion. The re-run passed.

**3. The survey's `Cause` forms (MADR R43).** `scripts/wallclock_survey.py`'s pattern is
`context\.With(Timeout|Deadline)(Cause)?\b`, and the kind names the form (`context.WithTimeoutCause`,
`context.WithDeadlineCause`). The self-test's new `cause` case adds a file with one of each to a fixture copy and
finds both at their lines and kinds (11 cases). No tracked Go file uses either form: the whole-module survey gives 587
sites (A 69, D 40, B-risk 114, B-ok 66, C 94, F 8, N 83, I 4, P 44, X 65), pass 2's 577 at `2f61aa9` plus the ten
sites of `internal/testwait/testwait_test.go` (C 4, N 1, X 5).

**4. The fixture's comment.** `scripts/testdata/wallclock/plant/window_test.go` now says about 8 ms, naming `WORK_NS`.

**Gates (this macOS machine).** Logs under `<scratch>/p0c/`.

| Gate | Command | Exit |
| :--- | :--- | :--- |
| pre-add | `make pre-add-check FILES="<the three changed .go files>"` | 0 (`3 file(s) clean (gofmt, golangci-lint, govulncheck)`), again after the test fix: 0 |
| vet | `GOOS=linux\|darwin\|windows go vet ./internal/testwait/ ./internal/archtest/` | 0, 0, 0 (again after the test fix: 0, 0, 0) |
| lint | `GOOS=linux\|darwin\|windows golangci-lint run --config .golangci.yml ./internal/testwait/... ./internal/archtest/...` | 0, 0, 0 (`0 issues.`; linux and windows again after the test fix: 0, 0; darwin through pre-add) |
| tidy | `go mod tidy -diff` | 0, no diff |
| archtest | `go test -count=1 ./internal/archtest/...` | 0 |
| race | `run-heavy -- env GOMAXPROCS=2 CGO_ENABLED=1 go test -race -count=50 -timeout 30m ./internal/testwait/` | first run 1 (the test defect above); after the fix 0 (`ok … 70.247s`) |
| G6 | `python3 scripts/wallclock_survey.py --check --files internal/testwait/testwait_test.go internal/archtest/check_test.go` | 0 (10 sites: C 4, N 1, X 5) |
| self-tests | `make check-wallclock-scripts` | 0 (survey 11 of 11; preflight check 2 of 2) |
| plant host step | `run-heavy -- make check-wallclock-plant` | 0 (4 of 4) |
| records | `make check-records`, `make markdownlint` | 0, 0 |

**Plants: 40 of 40 caught.** `run-heavy -- python3 <go-shared>/scripts/plant.py --repo . <scratch>/p0c/plants-p0c.json`
(go-shared `6597b8c`), each plant on its own scratch clone: exit 0, `plants: 40 run, 40 caught, 0 not caught`. H1, H4
to H11, A1 to A5, S1 to S10 and W1 to W4 are pass 2's, caught as before. H2 and H3 now list only the real path's
tests, since the grace no longer applies in a bubble. H12 to H14 break the same behaviour as in pass 2 at R41 (9)'s
code. New and re-aimed plants and the first failure line that caught each:

| Plant | Row | Break | Caught by |
| :--- | :--- | :--- | :--- |
| H12 | R41 | the real deadline used on a bubble's clock | `testwait_test.go:197: after = 236581h0m0s, true; want 10m0s, true` |
| H13 | R41 | no limit on a bubble's clock | `testwait_test.go:197: after = 0s, false; want 10m0s, true` |
| H14 | R41 | a fresh span per wait, not one deadline | `testwait_test.go:197: after = 10m0s, true; want 1m0s, true` |
| H15 | R41 (9) | the real time left at `New` restored as the bubble's budget | `testwait_test.go:197: after = 1h0m0s, true; want 10m0s, true` |
| H16 | R41 (9) | the grace applied on a bubble's clock | `testwait_test.go:197: after = 9m55s, true; want 10m0s, true` |
| S11 | R43 | the old pattern (the `Cause` forms unmatched) | `FAIL cause: TestCause sites [], want [('11', 'context.WithTimeoutCause'), ('13', 'context.WithDeadlineCause')]` |
| P1 | R42 | the plant self-test put back in `check-wallclock-scripts` | `FAIL no_plant: preflight runs the plant self-test, which a wall clock decides: ['python3 scripts/test_wallclock_plant.py']` |
| P2 | R42 | `check-wallclock-plant` called from preflight | `FAIL no_plant: preflight runs the plant self-test, which a wall clock decides: ['python3 scripts/test_wallclock_plant.py']` |
| P3 | R42 | the survey self-test taken out of preflight | `FAIL control: make -n preflight does not list test_wallclock_survey.py, which preflight runs` |

**Follow-up (~~not built~~ fixed in P0 pass 4, 2026-12-27, as its brief directs).** The guard's failure text still says "(go test -timeout less 5s)" when a wait fires on a
bubble's clock, where (9) puts the deadline at `Epoch` plus 10 minutes with no grace. It is outside the review's
findings.

**Exit.** The four findings fixed to the owner's rulings; the MADR amended (R41 (9), R42, R43, notes on T9 and R37);
P0's steps 4 and 6, Files row, Scope, Verification and P8 amended; every new check seen failing on broken input (40
plants); the gates green on one host. No blocker and no open deviation: P0 is met. The commit is the owner's.

### P0, pass 4 (2026-12-27)

The delta review of pass 3 returned FIX REQUIRED: one Important finding, one Minor, and pass 3's follow-up. The owner's
ruling, quoted exactly: "Pass 4: deterministic (Recommended)". Base `2f61aa9` with passes 1 to 3's uncommitted files.
One host, this macOS machine; heavy runs through `run-heavy`, one at a time. Nothing staged or committed. The stream
check holds: `git status --porcelain` shows only 0095's files and 0090's two untracked drafts (another session's; not
touched), and in `docs/README.md` only the two 0095 rows changed. Logs under `<scratch>/p0d/`.

**1. An event already there wins over an expired deadline (Important; MADR R41 (9) re-worded).** Past `Epoch` plus
`BubbleBudget`, `after` returns 0, and pass 3's `For` selected between a channel that already held a value and a timer
that had already fired; Go's `select` picks among ready cases at random, so the review's probe failed 100 of 200 runs.
`For` now takes a value or close that is ready, without blocking, before it waits on the event and the timer, so a
deadline that has passed fails the wait only when nothing is ready. The same shape, fixed the same way: `Until` checks its
condition once more when the timer fires and fails only if it still does not hold; the `Context` goroutine sets
`ErrHang`, as well as the failure, only when no cancel has begun (pass 3 set it whenever the timer fired, so a cancel
under way could end with `ErrHang`). The real path, past its deadline, gets the same rule. New tests:
`TestForReadyPastBudget` (in a bubble, `time.Sleep(BubbleBudget + time.Minute)`, then eight rounds of `For` on a
buffered channel that holds a value, `For` on a closed channel and `Until` on a condition that holds, none failing; then a
`For` with no event fails at once, at exactly `BubbleBudget` plus a minute of virtual time, with the dump and the
bubble's failure text); `TestWaitReadyAtDeadline` (the fake clock with its timer already fired and the deadline past:
20 `For` waits on a value already there succeed, a wait with no event fails naming go test's `-timeout`; `Until` whose
condition holds at its second check, as the timer fires, fails nothing); `TestContextCancelBeforeHang` (in a bubble,
the fake timer fires inside `cancel`, after it marks the context stopped and before it sets the cause, and
`synctest.Wait` lets the guard's goroutine run: the cause is `context.Canceled` and nothing is logged).

**2. A literal `make` recipe line (Minor; MADR R42).** `make -n` follows only a recipe line that names `$(MAKE)`, so a
literal `make check-wallclock-plant` line is printed, not followed, and pass 3's check, which looked for
`test_wallclock_plant.py` alone, missed it. `scripts/check_wallclock_preflight.py` also flags any dry-run line that names
`check-wallclock-plant` as a whole word (`(?<![\w-])check-wallclock-plant(?![\w-])`), so its claim "directly or through
a target it calls" stands; the docstring says why. `make -n preflight` at this tree names the target on no line
(`PASS no_plant`).

**3. The bubble's failure text (pass 3's follow-up).** `window()` returns, with `after`'s duration, what set the
deadline; a failure on a bubble's clock reads "(the synctest bubble's budget, 10m0s of virtual time from its start)",
and one outside a bubble keeps "(go test -timeout less 5s)", both built from `BubbleBudget` and `Grace`. The package
comment says both.

**Part B, the records (no code).** MADR R40 is amended to go-llmprovider-sdk `0105-MADR-injectable-model-listing-bound.md`
on the owner's rulings "Amend 0095 now (Recommended)", "Second seam in auth" and "Release 0105 first as v1.37.0
(Recommended)": the seam `catalog.WithListingContext(fn)`; why an hour-long bound loses the claim (`waitToken`,
go-llmprovider-sdk `llmprovider/auth/oauth_session.go:234-239`); the event-ended bound pattern; the planted cases
restated as DP1 (the save does not wait) and DP2 (the hook not applied); the dependency on 0105's second seam, in `auth`,
for the 15 s refresh bound (`oauth_session.go:56`); the release order. New row R44 (S10): the test-only listing-option
hook in `llm/provider/list.go`, because `listWith` (`list.go:136-149`) builds its options from `sdkOptions`
(`provider.go:164-180`) with no passthrough. R19 and R30 name acp-go-sdk2 `0067-MADR-abandon-an-in-process-agent-on-demand.md`'s
`(*Process).Abandon()`, gobble's test-only hook in `acpclient/export_test.go`, and the pin from `v1.38.0` to `v1.40.0`
with `v1.39.x` and 0087-PLAN P3's `v1.39.1` bump. P4 step 12 and P7 step 3 carry the steps. The cites were read at this
tree: `list.go:136-149`, `provider.go:164-180`, `signinrun.go:208`, `:215`, `signinrun_test.go:985`, `:1051`,
`acpclient/export_test.go:9`, `go.mod:15`, `:16`, and in go-llmprovider-sdk `oauth_session.go:56`, `:229`, `:234-239`.
One fact found: acp-go-sdk2's remote has no `v1.40.0` tag on 2026-12-27 (`git ls-remote --tags origin "v1.40*"` printed
nothing; the latest tag is `v1.39.1`), so R19 and P4 step 12 name `v1.40.0` as 0067's release, not as published.

**Gates (this macOS machine).**

| Gate | Command | Exit |
| :--- | :--- | :--- |
| pre-add | `make pre-add-check FILES="internal/testwait/testwait.go internal/testwait/testwait_test.go"` | 0 (`2 file(s) clean (gofmt, golangci-lint, govulncheck)`) |
| vet | `GOOS=linux\|darwin\|windows go vet ./internal/testwait/ ./internal/archtest/` | 0, 0, 0 |
| lint | `GOOS=linux\|darwin\|windows golangci-lint run --config .golangci.yml ./internal/testwait/... ./internal/archtest/...` | 0, 0, 0 |
| tidy | `go mod tidy -diff` | 0, no diff |
| archtest | `go test -count=1 ./internal/archtest/...` | 0 |
| race | `run-heavy -- env GOMAXPROCS=2 CGO_ENABLED=1 go test -race -count=50 -timeout 30m ./internal/testwait/` | 0 (`ok … 71.122s`) |
| the new tests | `run-heavy -- env GOMAXPROCS=2 CGO_ENABLED=1 go test -race -count=200 -timeout 30m -run '^(TestForReadyPastBudget\|TestWaitReadyAtDeadline\|TestContextCancelBeforeHang)$' ./internal/testwait/` | 0 (`ok … 1.320s`) |
| G6 | `python3 scripts/wallclock_survey.py --check --files internal/testwait/testwait_test.go internal/archtest/check_test.go` | 0 (12 sites: C 4, N 1, X 7) |
| self-tests | `make check-wallclock-scripts` | 0 (survey 11 of 11; preflight check 2 of 2) |
| plant host step | `run-heavy -- make check-wallclock-plant` | 0 (4 of 4) |
| records | `make check-records`, `make markdownlint` | 0 (`rows=172 fail=0 skipped=16`), 0 (68 files, 0 issues) |

**Plants: 46 of 46 caught.** `run-heavy -- python3 <go-shared>/scripts/plant.py --repo . <scratch>/p0d/plants-p0d.json`
(go-shared `6597b8c`), each plant on its own scratch clone: exit 0, `plants: 46 run, 46 caught, 0 not caught`. Pass 3's
40 are kept: H4 and H12 to H16 re-aimed at `window()`'s three results, and pass 4's tests added to the lists of H1, H5,
H6, H7 and the bubble plants, which also fail them; each caught as in pass 3. The new plants and the first failure line
that caught each:

| Plant | Row | Break | Caught by |
| :--- | :--- | :--- | :--- |
| H17 | R41 (9) | `For`'s plain select restored (no receive of a ready event first), run as `go test -count=200 -run '^TestForReadyPastBudget$'` | `testwait_test.go:569: a wait on an event already there failed past the budget: ["log: testwait: an event already there: the hang deadline came; …` |
| H17b | R41 (9) | the same break, the package at `-count=1` | `testwait_test.go:561: For past the budget = 0, want 2` |
| H18 | R41 (9) | `Until` fails at the timer without checking its condition again | `testwait_test.go:619: checks = 1, calls ["log: testwait: a condition that holds as the timer fires: the hang deadline came; …` |
| H19 | R41 (9) | `ErrHang` set when a cancel has begun | `testwait_test.go:645: cause = testwait: the hang deadline came, want context.Canceled` |
| H20 | R41 (9) | a bubble's failure names go test's `-timeout` | `testwait_test.go:579: calls = ["log: testwait: an event that is not there: …"], want a dump then a fatal naming the wait and the bubble's budget` |
| P4 | R42 | a literal `make --no-print-directory check-wallclock-plant` recipe line in preflight | `FAIL no_plant: preflight runs the plant self-test, which a wall clock decides: ['make --no-print-directory check-wallclock-plant']` |

H17's clean baseline, the same `-count=200` command on the unplanted base, ran green before any plant, as `plant.py`
requires. **The control.** P4's break against pass 3's check (the target's name not flagged), run as its own plants
file (`<scratch>/p0d/plants-p0d-control.json`): exit 1, `FAIL P4-control-old-check [R42]: nothing failed`,
`plants: 1 run, 0 caught, 1 not caught`. It reproduces the gap the review found, and P4 shows the fix closes it.

**Exit.** The Important and Minor findings and pass 3's follow-up fixed to the owner's ruling; the MADR amended (R41 (9)
re-worded, R42, R19, R30, R40, the new R44, the rulings and the Consequences); P0 steps 4 and 6, Scope, P4 step 12 and
P7 step 3 amended; every new check seen failing on broken input (46 plants, and the control showing the old check's
gap); the gates green on one host. No blocker and no open deviation: P0 is met. The commit is the owner's.

### Record fix after P0, before its commit (2026-12-27, records only, no code)

Three amendments of pass 4's P7 step 3 did not match go-llmprovider-sdk `0105-MADR-injectable-model-listing-bound.md` as
written (accepted, uncommitted). Fixed, struck through and not rewritten, in MADR R40 (c), (e) and (f), the new row R45,
and P7 steps 3.1, 3.3, 3.4 and 3.5 above:

1. **The auth seam's reach (R40 (e), step 3.4).** 0105 records `(*OAuthSession).UseRefreshAttemptContext`, called on the
   session before `checkListing` (0105 LB6). gobble's `finish` holds the session only as a local (`signinrun.go:197-207`),
   and R44 passes options to `catalog.List` only. The coordinator's decision, under the owner's ruling "Amend 0095 now
   (Recommended)": a second test-only seam, S11 (row R45), unexported, nil in production, in R44's style.
2. **The event-ended bound (R40 (c), step 3.3).** 0105's `eventBound` is test-side in the SDK, so gobble writes its own
   small context whose `Err` is `DeadlineExceeded` at the event. The test ends one call only, the listing's own bound
   (`discovery.go:278`), per 0105 LB28's split by site; ending it and the fetch bound (`:421`) together is a random pick.
3. **What the pin brings (R40 (f), step 3.1).** `v1.37.0` also carries 0102's Phase 1 (0105 LB-Q3). No gobble file uses
   those names, so no gobble behaviour is affected.

**Follow-up (not built).** The `Until` leg of `TestForReadyPastBudget` (`internal/testwait/testwait_test.go:566`,
`g.Until(f, "a condition that already holds", func() bool { return true })`) is vacuous: its condition already holds, so it
cannot fail on the path it names. `TestWaitReadyAtDeadline/Until` covers that path. Fold it into a later `internal/testwait`
pass, or drop the leg.

### P1, pass 1 (2026-12-27)

Stream A, scratch clone on branch `sweep-p1` from `533a3f1`; one commit (`7fa4b6c`). Gates ran on the macOS machine through
`run-heavy`.

**Sites converted (34 in 6 files: A 10, D 11, B-risk 10, C 3).**

* `internal/cli/term/resize_test.go`, `TestPollSizeNotices` (R16, T1): in a bubble; `synctest.Wait` follows each change and
  each sleep; sleeps of 23, 8 and 8 ms, none a multiple of the 5 ms poll; the notice is taken with `g.For`.
* `internal/cli/term/consolein_test.go` (R17, T1, R15): every stub test runs in `consoleBubble` (a helper in that file) with
  a Guard made before the bubble. `waitStarted`, `give` and `result` take the Guard (`g.For`, `g.Context`). Exact virtual
  bounds: `TestConsoleRuleOnlyOnAConsole` d == 0, `TestConsoleNoMarkWithoutWaitingRead` and `TestConsoleWaitBound`
  d == `MarkWait`; `TestConsoleWaitsForLateMark` uses `synctest.Wait` and non-blocking checks in place of the 2 s window.
* `internal/cli/term/flush_test.go`, `resize_unix_test.go` (R15): `testwait.For`.
* `internal/cli/editor/resize_test.go` (T1): `resizeRun`, `TestReprintOnSettle`, `TestReprintFramesKeepThePrompt` and
  `TestResizesReprintOnce` in bubbles; sleeps before the first draw became `synctest.Wait`; the 3 s polls became
  `g.Until` (with `synctest.Wait` in the condition); the 20 ms typed-ahead sleep became a hand-off (the editor's reply is
  held until `synctest.Wait` shows the key was taken). Helpers `resizeBubble` and `reprintSession.untilScreen` are in that
  file. The key feeds are closed in cleanup so the input reader goroutine ends with the bubble.
* `internal/cli/reprint_test.go` (T4, T1): the two line-session tests wait for the prompt (`nextPromptDrawn`) and for the
  reprint's clear plus the end of its synchronized update (`reprintWritten`) in place of the 200 ms and 100 ms sleeps; the two
  view tests run in bubbles.
* `scripts/wallclock_survey.py`: `CLASSES` entries only (26 entries for gone sites dropped, 5 D entries moved to X, one X
  entry added), plus the 3 `EXTRA` rows for the consolein comparisons that no longer exist (see deviation 1).

**Verification (this macOS machine).**

* G2: `run-heavy -- env GOMAXPROCS=2 go test -race -count=50 -timeout 30m -run '<changed tests>' ./internal/cli/term ./internal/cli/editor ./internal/cli`: exit 0.
* G6: `python3 scripts/wallclock_survey.py --check --files <6 files>`: exit 0, 10 sites, all X.
* Plants (go-shared `plant.py`, scratch clone, 19 plants, command plants `go test -run ^Test$`): 19 caught. R16 DP1 (notice on
  every tick) "noticed a resize while the size stood still"; R16 DP2 (never notify) guard "a resize notice"; R17 `MarkWait`
  ignored, three tests, "after 0s of virtual time" / "before the late mark"; pipe waits for a mark, "an empty read was excused";
  stub read never starts, guard "a read of the console to start"; `FlushInput` blocks and SIGWINCH ignored, guard fires at
  the 20 s test timeout minus 5 s; reprint on every resize "3 reprints, want 1"; reprint never settles (two tests) guard
  "the screen to show"; no redraw on resize (three tests) guard "the line laid out at 43"; view reprints mid-line "reprinted in
  the middle of a line"; late reprint not handed "handed to the editor 0 times"; line session never reprints (two tests)
  "condition not met within 5 s".
* LP3: at the base, a 30 ms real sleep before the poller's size call turns the old test red (`resize_test.go:48: two resizes
  made while a notice waited gave two notices`). The new test under a real CPU delay at the same place passes. A planted
  virtual `time.Sleep` fails it, by design: it changes the bubble's own timeline.
* LP1 and LP2 (`scripts/wallclock_plant.py --race`, 17 tests): 34 run, 34 passed.
* pre-add, `make pre-add-check`: exit 0. vet and golangci-lint over `./internal/cli/...`: darwin 0, windows 0, linux 0 (with
  `CGO_ENABLED=0`; the first linux run without it failed in `runtime/cgo` on this machine, not in the code). `go mod tidy`:
  exit 0, `go.mod` and `go.sum` unchanged. `make archtest`: exit 0. `make check-wallclock-scripts`: exit 0.

**Deviations.**

1. The 3 `EXTRA` rows for the three `consolein_test.go` comparison sites (`d >= MarkWait`, `d < MarkWait`, the 100/500 ms
   window) were removed from `scripts/wallclock_survey.py`: those comparisons no longer exist and `--check` fails on a
   missing `EXTRA` site. `EXTRA` is a data table, not script logic; no logic changed. The coordinator may rule otherwise.
2. G6 prints "re-check: X not in a bubble" for two sleeps in `consolein_test.go` (`TestConsoleWaitsForLateMark`,
   `TestConsoleWaitBound`): the bubble is opened by `consoleBubble`, which the survey does not see through. It is a listing
   to read, not a failure (exit 0); both sleeps are inside the bubble.
3. `TestResizesReprintOnce` and the unconverted-by-bubble `TestReprintOnSettle` keep `t.Setenv` outside the bubble; no change
   in behaviour.

**Follow-ups.** None outside the record's rows. The Windows-native and Linux runs of these tests (G1, G3) belong to the
pre-push host run.

**Landing (2026-12-27).** Landed on main as `7fa4b6c`; code review: APPROVE. G6 for this phase: the landed phases' files have no unreviewed sites; the module total (191 FAIL lines after P2 landed) remains for P3, P4 and P7.

**Follow-ups (review notes, not built).**

* `internal/cli/reprint_test.go:274`: the comment should say which prompt it waits for.
* Line-session waits still use `waitUntil`'s 5 s real bound until P3.
* G6's re-check reports `X not in a bubble` for `internal/cli/term/consolein_test.go:274` (`TestConsoleWaitsForLateMark`) and `:315` (`TestConsoleWaitBound`), on main before and after P2. Fix the row classification or the bubble detection in a later pass.

### P5, pass 1 (2026-12-27)

Stream C, built in a scratch clone on branch `sweep-p5` from `533a3f1`. No deviation changed a decision.

**Seam S3 (R28).** `internal/fsx/glob.go`: `matchSegs` counts the table cells it fills and, when a test has set the unexported
`globStepSink` (an `atomic.Pointer[atomic.Int64]`, nil in production), adds the count once at its end: one atomic load in
production, no other change. The constant set against the base matcher: it fills exactly pattern segments times (name segments
plus 1) cells (for the four `TestGlobLinear` cases: 64, 64, 546, 546 at the base), so the test asserts steps at most
`len(segs) * (nameSegments+1)`, and that the count is not zero.

**Sites converted (survey at the base: A 5, D 7, B-risk 12, B-ok 1).**

* R20/R28 `TestGlobLinear`: step count (T6).
* R23 `TestReplaceFileNotTransient`: `renameWindow` an hour (T2); the elapsed assertion is gone, the hang guard names a retry.
* R1 `TestWriteIsAtomic`: the reader runs until the writes end and each write waits for two more reads (T6, count not time);
  `renameWindow` an hour, because on Windows a hammering reader starved a write past the 2 s window under LP1 (seen failing,
  then fixed; LP1 passes on Windows after it).
* R1 `TestLockSerialises`: waits for the waiter to queue (`refs == 2`), then a non-blocking check (T4), plus an `early` flag set
  by the waiter against the holder's release.
* R3/R25 in bubbles (T1): `TestCreateNewTempRemoval_0079/transient_forever` (63 ms and 7 removals, exact),
  `TestReadRegularFileRetryLoop` (exact virtual wait per case: 3 ms, 63 ms, 1 ms, 1 ms, 0; R4), `TestLockRetries`,
  `TestLockOutlastsPiBudget`, `TestLockDeadline` (exactly `Deadline`), `TestLogins_LockRefreshHeldWithDoneContext` (no virtual
  time at all). Each runs the call in a goroutine behind a `testwait.Guard` made before the bubble.
* R14/R4 Windows: `holdBriefly` callers in a bubble (wait at least 100 ms virtual), `TestReplaceFileGivesUp` (exactly 63 ms).
* R15/R5/R6 hang guard: `bounded` (fsx), `within` (config, permission), `openUnlocked` and the three `fileclosed` selects
  (`closedBound` removed), `TestLoadRefusesFIFO`, `TestRefreshLockSeparate` (guard context), `TestLockPair`.
* Bubble leak protection (not in the PLAN's text): a call the guard gave up on, with no context of its own, would keep a bubble
  alive for ever; the stubs for the removal, the open and the Windows reader end it when the bubble's test ends. Without it the
  deadline-ignored plant for `CreateNew` hung to `-timeout`.

`scripts/wallclock_survey.py`: only P5's `CLASSES` entries: 18 entries for removed sites dropped, 6 now `X`.
G6: `--check --files <P5 test files>`: exit 0, C 4, N 1, X 13.

**Plants (scratch clones, go-shared `plant.py`): 20 of 20 caught** (`plants.json` in the stream's scratch directory), including
the hang plants, which fail through the guard with its stack dump naming the wait (`-timeout 20s`). Two earlier plant designs
were fixed (not the tests): a lock plant that crashed the binary, and four that broke other tests of their package, so they
now break one test each. Windows plants (hand-planted on a scratch clone, run on the Windows laptop): early give-up fails
`TestReplaceFileGivesUp` with "gave up after 31ms of virtual time; want exactly 63ms"; retry dropped fails both `holdBriefly`
tests. LP3 (real 120 ms to 1.3 s delay on a scratch clone through `select(2)`, which a bubble does not count): base red for
`TestGlobLinear`, `TestReplaceFileNotTransient` and `TestLockDeadline`; every converted test green.

**Gates.** Linux (race, `-count=50`, `GOMAXPROCS=2`): exit 0. macOS race, same: exit 0. Windows `-count=50` plus the
Windows-only tests: exit 0; a race run that landed on the Windows laptop also passed. Module `go test ./...` on the Windows
laptop: exit 0. LP1 and LP2 on the macOS machine: 17 tests, all PASS in both modes (exit 0); LP1 on the Windows laptop for the
four Windows-leg tests: PASS. Commit `8ea15a9` on `sweep-p5`. Pre-add (gofmt, golangci-lint, govulncheck): clean; vet and golangci-lint for
darwin, linux and windows: clean; tidy unchanged; archtest ok.

**Not done.** `internal/fsx/read_windows_test.go` only lost the deadline argument of `bounded`; `TestReadRegularFileSurvivesAHeldHandle`
was not otherwise touched (its open seam closes the holder). The Linux-host LP1/LP2 run queued 30 minutes behind other streams
and was cancelled; LP1 and LP2 ran on this macOS machine (and LP1 on Windows).

**Landing (2026-12-27).** Landed on main as `2df92e1`; code review: APPROVE. G6 for this phase: the landed phases' files have no unreviewed sites; the module total (191 FAIL lines after P2 landed) remains for P3, P4 and P7.

**Deviation note.** `TestWriteIsAtomic`'s `renameWindow` of 1 h goes beyond P5 step 2, which names T6 only.

**Follow-ups (review notes, not built).**

* `internal/fsx/workspace_test.go` ~:218-224: the comment claims a hang guard covers `w.WriteFile`; it is `-timeout` that does.
* `internal/fsx/workspace_test.go` ~:271: the `n < 40` check cannot fail.

### P2, pass 1 (2026-12-27)

Stream B (the parallel-streams amendment). Base `533a3f1`, built in a scratch clone on the branch `sweep-p2`. Heavy runs
went to the Linux machine through `run-on-host --host <linux-host> --with-git`, one at a time in its queue; vet, lint,
pre-add, tidy, archtest and G6 ran on this macOS machine, which is light. Log paths are under the stream's scratch
directory, written `<scratch>` here. Nothing in the PLAN, the MADR or `docs/README.md` was edited.

**Sites.** G6 at the base over P2's files listed 41 gated sites: A 26, D 1, B-risk 11, B-ok 3 (`<scratch>/survey-base.tsv`),
the PLAN's A 26, D 1, B-risk 11, plus three B-ok sites: `term/cancelin_test.go` `TestCancelableWakePipe` (10 s) and
`TestCancelableConcurrent` (10 s), and `login_test.go` `waitDone` (10 s). All 41 are converted. One more B-ok site joined
the phase because S7's stub lives in `internal/cli/line_test.go`, which step 6 therefore edits: the line harness's
`wait` (10 s), converted to the hang guard under R6. Two C sites were converted as well, because the converted test
needs the read to have started before its bound ends: `gated_unix_test.go` `TestCancelableTimedWait`'s 50 ms timed wait
became an event-ended bound, and `term/cancelin_test.go` `TestCancelableConcurrent`'s 10 ms poll went with its 10 s
bound. `scripts/wallclock_survey.py`: the 45 `CLASSES` entries that matched no site after the conversion removed (the converted sites, and the C entries of
the polls and the timed wait that went with them), and
`TestOwedLFAfterADelay`'s 700 ms sleep, now inside `synctest.Test`, re-classed X. Nothing else in the script changed.

**Seams.**

* S2 (R27), `internal/cli/term/cancelin.go` and `cancelin_unix.go`: `GatedOptions` gains `Waiting func(fds []int)`,
  called before each wait with the descriptors it waits on (the terminal and the wake pipe with the gate open, the wake
  pipe alone with it closed), and `Closed func(took bool)`, called by `Close` once the waiter has left any wait that
  includes the terminal, with what `Close` reports: the drop's completion. Both nil in production; `cancelin_other.go`
  is unchanged.
* S1 (R26), `internal/cli/permission.go`: `askReadBound(ctx, at, timed)` makes the read context for both the asker's
  deadline (`context.WithDeadline(ctx, at)`) and the decoder's Esc timeout (`context.WithTimeout(ctx,
  termkey.DefaultEscTimeout)`), as `askOn` did inline; `askOn` calls it when `a.Timeout()` is set or the decoder is
  pending, the same two cases.
* S7 (R32), test code only, `internal/cli/line_test.go`: the harness counts the bytes written to the session's input
  (`pressedKeys`, counted before each write) and read from it; a read that starts with all of them taken (or, over a
  terminal queue, with the queue empty) blocks until the next press, and the stub records stderr as it was then.
  `parkedAt(want)` waits, through the hang guard, for the first such read after `want` was written. The session writes
  before it asks for the read, so whatever followed the prompt is in that snapshot. No product code hid the block.

**Patterns, by step.** Step 1: the term tests wait for `Waiting` events, check at the event that the wake pipe is empty
(so the wait blocks) and, after a close, that the next wait is on the wake pipe alone, then check at once; a close during
a read waits for the event "`Close` is blocked on the reader's lock", read from the goroutines' stacks, and `Closed`
proves it returned after the read. Step 2: `gated_unix_test.go` uses the same events through `gateSeams`; each event
carries the read(2) count and a sequence number, so a wait is told from an earlier read's. Step 3: the S1 test replaces
`askReadBound` with a bound the test ends as a deadline does (`endedBound`, `Err` `DeadlineExceeded`), ends it once that
read waits on the terminal, and types the key once the next read waits there, after the timed read's `Close`. Step 4:
`giveUp(t, started, read)` cancels once `started` returns: the gated reader's wait on the terminal, inline.Reader's read
of the pipe (`pipeInput`'s third result), or `sentIn`'s read; each sleep that let a given-up read take its completion is
`writeTaken` (a pipe's write returns only once a read took all of it); `TestOwedLFAfterADelay` runs in a bubble over
`io.Pipe`. Step 5: the withdrawals and Ctrl+C give-ups follow `sentIn`'s read start. Step 6: `parkedAt`. Step 7: `expect`,
`noFurtherOffer`, `lineWithin` (now `nextLine`), `waitDone`, the harness's `wait`, the term `within` (now `readOf`) and
the 3 s read contexts take the hang guard (`testwait.For`, `Until`, `Context`); `signal_test.go:167` selects on a
`testwait.Context`.

**Found and fixed inside the pass (no decision changed).** (1) The first package run on the Linux machine hung in
`TestCancelableWait`: the stack (SIGQUIT to the test binary) showed `parkedClosed` waiting at its `next` after a
`clear()` had dropped the closed-gate wait that came before it. The helper now passes over waits on the terminal and
takes the first on the wake pipe alone; `clear()` is gone. (2) The first `-race -count=50` run hung in
`TestPermissionTimedWaitOverLayer` at `parked`: when the next read reopens the gate before the reader leaves its read(2)
loop, no closed-gate wait comes. The test now waits for the timed read's `Close` (`closedAfter`) and the next wait on the
terminal after it (`waitingAfter`), and skips the wake-pipe check there, where the next opening's wake can already sit.
(3) A failure of `closeDuringRead` before its release left the read, and so `Stop`, blocked: a cleanup now releases it.

**Gates.**

| Gate | Command | Host | Exit |
| :--- | :--- | :--- | :--- |
| package, once | `go test -count=1 -timeout 10m ./internal/cli/...` | the Linux machine | 0 (`<scratch>/pkg2.log`; the first try, `pkg1.log`, hung as in (1)) |
| G1, race | `env GOMAXPROCS=2 go test -race -count=50 -timeout 90m -run '<the 22 changed tests>' ./internal/cli/ ./internal/cli/term/` | the Linux machine | 0 (`race50b.log`: cli 47.951s, term 10.075s; the first try, `race50.log`, hung as in (2)) |
| G1, term after (3) | `env GOMAXPROCS=2 go test -race -count=50 -timeout 30m ./internal/cli/term/` | the Linux machine | 0 (`race50term.log`, the whole package, 74.041s) |
| race, whole packages | `env GOMAXPROCS=2 go test -race -count=1 -timeout 30m ./internal/cli/...` | the Linux machine | 0 (`racepkg.log`; the harness change reaches every line-harness test) |
| G4, LP1 and LP2 | `python3 scripts/wallclock_plant.py <21 PKG:TEST>` | the Linux machine | 0, `42 run, 42 passed` (`lp12.log`) |
| G4, LP3 | `<scratch>/lp3.py` cases (below) | the Linux machine | see below |
| G4, DPs | go-shared `scripts/plant.py` (`e4deec5` on that host) over `<scratch>/plants-p2.json` | the Linux machine | below |
| G6 | `python3 scripts/wallclock_survey.py --check --files <P2's 10 test files>` | this macOS machine | 0 (5 sites: C 3, N 1, X 1) |
| pre-add | `make pre-add-check FILES="<the 13 changed .go files>"` | this macOS machine | 0 (`13 file(s) clean (gofmt, golangci-lint, govulncheck)`) |
| vet | `GOOS=windows`, `CGO_ENABLED=0 GOOS=linux`, `GOOS=darwin go vet ./internal/cli/ ./internal/cli/term/` | this macOS machine | 0, 0, 0 |
| lint | the same three with `golangci-lint run --config .golangci.yml` (v2.15.0) | this macOS machine | 0, 0, 0 (a first darwin run found `gocognit` on `TestCancelableWait` and a `SplitSeq` modernize; a first windows run found `endedBound` unused there: fixed by moving `closeDuringRead` out and `endedBound` into `gated_unix_test.go`) |
| tidy | `go mod tidy -diff` | this macOS machine | 0, no diff |
| archtest | `go test -count=1 ./internal/archtest/...` | this macOS machine | 0 |
| survey self-tests | `make check-wallclock-scripts` | this macOS machine | 0 (survey 11 of 11, preflight check 2 of 2) |

G2 (the macOS race run) and G3 (native Windows) are not run in this pass: stream B's gate host is the Linux machine
(owner's rulings of 2026-12-20 and the parallel-streams amendment); the three-host run is the coordinator's, before the
push.

**LP3** (a delay on the far side of each row's sync point; `pass` must pass, `red-at-base` puts P2's test files back as
at `533a3f1` and must fail):

| Case | Delay | Result |
| :--- | :--- | :--- |
| LP3-R27-cli | 1500 ms before the gated wait (`cancelin_unix.go`) | PASS (cli 25.6 s) |
| LP3-R27-term-red-at-base | the same, base `term/cancelin_test.go` | PASS: red, `cancelin_test.go:210: the read did not return within 2s` |
| LP3-R27-term | the same, `TestCancelableWait`, `TestCancelableWakePipe`, `TestCancelableConcurrent` | FAIL: `TestCancelableConcurrent` ran into `-timeout 10m` (about 290 reads at 1.5 s each); split as below |
| LP3-R27-term-wait-wakepipe | 1500 ms, the first two | PASS (term 18.1 s) |
| LP3-R27-term-concurrent-250ms | 250 ms at the same place, `TestCancelableConcurrent` | stopped after 10 min: a livelock the plant makes, not a window. The delay sits after the reader has marked itself in the wait, so each of the toggler's `Close` calls shuts the gate during it and the reader always finds it shut; the 10 s bound at the base would fail the same way. The row's sync point is "every byte read", so the delay moved to the reader's loop: |
| LP3-R27-term-concurrent-reader-20ms | 20 ms at the top of the reader's loop, before the drain | PASS (term 6.0 s) |
| LP3-R26 | 400 ms in `askOn` before the bound is chosen | PASS |
| LP3-R26-red-at-base | the same, base test files | PASS: red, the base test hangs (the key read with the Esc, `-timeout 60s`) |
| LP3-giveUp-and-T1 | 250 ms in `fill` before the read of `in` | PASS |
| LP3-S7 | 250 ms before the key prompt's, the menu's and the offer's reads | PASS |

**Plants: 16 of 16 caught** (`plantsb.log`, 15 of 16, and `plantsc.log`, S7d alone, 1 of 1). Each on its own scratch
clone, as a command plant naming its test:

| Plant | Row | Break | Caught by |
| :--- | :--- | :--- | :--- |
| S2a | R27 | the drop skipped (`fill`) | `terminput_test.go:681: the next line = "hello", <nil>; want "next", the given-up line dropped` |
| S2b | R27 | the wait-entered hook moved before the drain | `cancelin_test.go:221: … the read waits with a byte in the wake pipe; want it drained, so the wait blocks` |
| S2c | R27 | the wake pipe not drained before a wait (plant 91's break) | `gated_unix_test.go:290: … the read waits with a byte in the wake pipe` |
| S2d | R27 | `Closed` told the opposite of `Close`'s report | `gated_unix_test.go:292: the gate's close reported a read; none was made` |
| S2e | R27 | the reader's lock let go around read(2), so `Close` does not wait for it | `cancelin_test.go:373: the close returned while a read was in progress` |
| S1 | R26 | the Esc deadline never applied | `gated_unix_test.go:497: testwait: the read bound after the lone Esc: the awaited event never came …` (`-timeout 40s`) |
| S7a | R32 | text written after the key prompt, before its read | `login_test.go:842: something followed the key prompt before its read` |
| S7b | R32 | a notice written at the provider menu, before its read | `login_test.go:907: the provider menu took the keys typed with /login` |
| S7c | R32 | the provider menu's title written before the repeated offer | `firstrun_test.go:256: the provider menu was shown 2 times before the repeated offer was answered` |
| S7d | R32 | the typed-ahead keys kept before the repeated offer (`login.go`, `discard` removed) | `--- FAIL: TestFirstRunTypeAheadDroppedBeforeRepeatedOffer (0.06s)` (run as `/^CR$`) |
| LF | R25 | the owed `\n` not dropped | `terminput_test.go:263: the line after a late \n = "", <nil>; want "b"` |
| H-expect | R15 | the menu's `Number [1]: ` changed, so `expect` never holds | `firstrun_test.go:131: testwait: the provider menu: the awaited event never came …` |
| H-nextLine | R15 | `EIO` retried as `EAGAIN`, so the line never comes | `gated_unix_test.go:902: testwait: the next line: the awaited event never came …` |
| H-noFurtherOffer | R15 | the line session never starts | `fileaccess_0092_test.go:439: testwait: FAIL corrupt: the session's prompt: the awaited event never came …` |
| H-signal | R15 | the console reader blocks instead of reading again | `testwait.go:307: testwait: the console read again: the awaited event never came …` |
| H-wait | R15 | the line session never returns | `line_test.go:354: the line session did not end; …` |

The first plant run (`plants.log`, 13 of 16) and the second (`plantsb.log`, 15 of 16) each had plants-file defects, not
code defects: S2e's test, failing before its release, hung in `Stop` and lost its message (fixed in the test, (3)
above), and H-expect, H-signal and, in the second run, S7d named a test with subtests, where the first subtest's guard
fires near the deadline and go test's own timeout panic in the next subtest drops the buffered failure; each now names
one subtest (`/^CR$`, `/^taken$`). S7d's second-run miss is its slow path: the kept keys answer the repeated offer, the
offer's `[y/N]` suffix is gone before `expect` sees it, and the guard fires; its first run caught it on the fast path.

**Not done.** No CHANGELOG line: the change is test code and two internal test seams, nil or identical in production
(R33), as P0's commit also had none. No user doc names `GatedOptions` or `askOn`'s bound. `waitDone`'s and `readOf`'s
hang path was not planted separately (each is one `testwait.For`, whose failure P0's H10 plants).

**Exit.** Every P2 site converted; S1, S2 and S7 built; every row of P2 has its test; LP1 and LP2 green; LP3 green with
the base red where the test was a window; every DP caught; G1, G6, pre-add, vet, lint, tidy and archtest green. Committed
on `sweep-p2` as `d28f785` (the global hook wrote the message). No blocker and no open deviation.

**Landing (2026-12-27).** Landed on main as `20fbd08` (cherry-picked from `d28f785`); code review: APPROVE. The only conflict was `scripts/wallclock_survey.py`'s CLASSES table, resolved by keeping both sides' deletions and P1's re-classed X rows. `go vet ./...` exit 0. G6: the landed phases' files have no unreviewed sites; module total 191 FAIL lines remain for P3, P4 and P7 (233 before P2).

**Follow-up (review note, not built).** The `internal/cli/term/cancelin.go` doc should say the `Closed` hook runs under `g.mu` and must not block.

### P6, pass 1 (2026-12-27)

Stream D, in a scratch clone at `533a3f1` (P0 committed), branch `sweep-p6`, commit `f282f82`. The stream check at the
start: the shared tree's `git status --porcelain` showed only 0090's drafts (` M docs/README.md`,
`?? docs/decisions/0090-MADR-*`, `?? docs/decisions/0090-PLAN-*`); no P6 file was in the way. Logs are under the stream's
scratch directory, written `<scratch>` here.

**Sites converted (21: A 5, D 2, B-risk 9, B-ok 1, and the four N sites that went with them).**

1. Step 1 (R18, R24, T3). `mcpclient/proc_test.go`: `TestStopStubbornServer`, `TestStopGraceOption` and
   `TestStopPoliteServer` run their stop on a fake clock, `stopClock`, a `proctree.FakeClock` that also records each
   timer's duration. The test checks that the stop asked for the option's timings (StopGrace, then on Unix StopTimeout as
   the ladder's grace), advances by exactly those amounts once each timer is the only one pending, and checks the steps
   (close-stdin, then stop-tree) and, on Unix, the ladder (SIGTERM, SIGCONT, SIGKILL, then reap). Polite: Close returns
   on a clock that never moves. `goneWithin` is now `allGone`, a `testwait.Until` on each pid. `TestStopGraceOption`'s
   StopTimeout is now 20 ms, not 10 ms, so that a swap of the two options fails.
2. Step 2 (R1, T5). `mcpclient/fixture_0087_test.go`: the exit tool's goroutine exits once its answer has been written.
   The server's stdout is now `answerWriter`, which closes `sent` after the `Write` holding the answer has returned. go-sdk
   writes each message, newline included, in one `Write`, and the pipe keeps that data after the server exits. This
   replaces the 100 ms sleep. The 0087 blocked-write fixtures (`stallReader`, `gatedStdin`, `firstByte`) are unchanged.
3. Step 3 (R1, T4 + T9). `mcpclient/manager_test.go` `TestCallTimeout`: the tool now sleeps for a day, and the result
   arrives through `testwait.For`. The 3 s bound is gone.
4. Step 4 (R18, R24, T3). `tool/builtin/shell_test.go` `TestBashTimeoutStopsTheTree`: the command's timeout runs on the
   fake clock, which the test advances only after the background subshell has started. The subshell waits for a file that
   is never created. Before the advance, a non-blocking check confirms the call has not returned. Afterwards the test
   checks the stopped text, checks that proctree's `reap` fired before the call returned (End reaps synchronously only
   once the tree is empty), and checks that no survivor note appears. The :89, :90 and :96 sites are converted.
   `TestBashCancel` (:125) waits on `testwait.For`; its 200 ms cancel trigger is C (T0).
5. Step 5 (R1, T4). `tool/builtin/read_test.go`: `runBounded` takes the hang-guard form, with no deadline parameter and
   no `took`. `TestReadRefusesFIFO`: no writer ever opens the FIFO, so a blocking open never returns, and the result coming
   back at all proves the open did not block. After the result, `noReaderWaits` makes a non-blocking write open, which
   must fail with ENXIO, proving that no read of the FIFO is still parked in its open. The 100 ms bound is gone. See note 1.
6. Step 6 (R15, T9). `internal/proctree/tree_test.go` `gone`, `mcpclient/regular_test.go` `within` (now `returns`) and
   `tool/builtin/fileops_test.go:231` (`testwait.Context`) take the hang-guard form. `fileops_test.go:147`
   (`TestMovesDoNotDeadlock`, B-ok, R6) now uses `testwait.For`; see note 2.

**Survey (G6).** `python3 scripts/wallclock_survey.py --check --files <the 10 P6 files>`: exit 0, 14 sites (C 12, N 2).
The whole module: 568 sites (A 64, D 38, B-risk 105, B-ok 65, C 94, F 8, N 79, I 4, P 44, X 67), down 21 from P0's 589.
`scripts/test_wallclock_survey.py`: 11 of 11. Table edits cover this stream's files only: 22 CLASSES entries removed,
two changed (the `TestCallTimeout` failure text, N; the new subshell command line, C), and the one EXTRA entry for
`read_test.go` removed (note 3).

**Plants: 13 of 13 caught** (`<scratch>/plants-p6b.json`, go-shared `6597b8c`, `run-heavy` on this macOS machine, exit
0, `plants: 13 run, 13 caught, 0 not caught`; log `<scratch>/plants-p6b.log`):

| Plant | Row | Break | Caught by |
| :--- | :--- | :--- | :--- |
| P6-G | R18 | the grace option ignored (`grace: stdinGrace`) | `proc_test.go:187: [R18] the stop's timers are [500ms], want [10ms 20ms] first` |
| P6-K | R18 | no SIGKILL after the grace (`tree_unix.go` ladder) | `proc_test.go:165: testwait: Close of the stubborn server: the hang deadline came` |
| P6-T | R24 | the timeout kills only the leader, not the tree | `shell_test.go:127: the call returned before the stop reaped the command: the tree was not empty` |
| P6-A | R1 | the server exits before its answer is written | `stop_0087_test.go:270: [R1] the exit tool's answer was lost` |
| P6-C | R1 | the call's timeout ignored (`WithCancel`) | `manager_test.go:198: testwait: the call's timeout result: the hang deadline came` |
| P6-F | R1 | a blocking FIFO open (`nonblock` dropped) | `read_test.go:370: testwait: read {"path":"pipe"}: the hang deadline came` |
| H1 | R15 | `allGone`'s pid never exits | `proc_test.go:205: testwait: the server (pid N) to exit after Close` |
| H2 | R15 | `returns`' f never returns | `regular_test.go:57: testwait: Load of a FIFO` |
| H3 | R15 | `gone`'s pid never exits | `tree_test.go:95: testwait: grandchild N to exit after Kill` |
| H4 | R15 | `runBounded`'s result never sent | `grep_test.go:15: testwait: grep {"pattern":"hit"}` |
| H5 | R15 | the cancel ignored in `runShell` | `shell_test.go:154: testwait: the cancelled command's end` |
| H6 | R15 | the moves' done never closed | `fileops_test.go:145: testwait: opposite moves to finish` |
| H7 | R15 | copy into itself not refused | `--- FAIL: TestCopyIntoItselfRealPath (25.13s)` (the guard's context fired) |

The first plants run (`<scratch>/plants-p6.json`, 3 of 13 caught) had a defect in the plants file, not in the code.
plant.py runs the whole package and judges every failure, so the neighbouring tests that also failed under a plant (for
example `TestNormalEndLaddersLeftMember_0087`'s `[R7]`) counted against the row. The second file uses command plants
filtered with `-run`. That run also found that P6-A failed nothing; see note 4.

**Load plants.** LP1 and LP2 (`scripts/wallclock_plant.py`, 17 tests): the Linux machine 34 of 34 PASS
(`<scratch>/lp12-linux.log`), this macOS machine 34 of 34 PASS (`<scratch>/lp12-macos.log`). LP3 (a delay on the far side
of each sync point, on scratch clones, `<scratch>/lp3.py`): 18 cases as expected. The base is red and the converted test
green for the stop grace and polite stop (1.5 s before stdin's close), the stubborn stop, the call timeout (3 s after
the call), the FIFO read (150 ms before the open), the bash timeout and the bash cancel (6 s before `End`), and the exit
tool (250 ms before the answer, with the base given note 4's answer check). Logs: `<scratch>/lp3.log`,
`<scratch>/lp3-r1.log`. The first LP3 run's base exit case passed (15 of 16 as expected), because the base test never
checked the answer (note 4).

**Gates.**

| Gate | Host | Command | Exit |
| :--- | :--- | :--- | :--- |
| G1 race | the Linux machine | `run-on-host --need linux --no-wsl --race -- env GOMAXPROCS=2 CGO_ENABLED=1 go test -race -count=50 -timeout 30m -run '<17 changed tests>' ./mcpclient/ ./tool/builtin/ ./internal/proctree/` | 0 (198 s, 26 s, 4 s); after note 4's line, `TestMCPServerExitLaddersMembers_0087` again: 0 |
| G3 Windows | the Windows laptop | `run-on-host --host <laptop> --with-git -- sh -c 'go test -count=50 -timeout 30m -v -run "<17 tests>" ...'` | 0: 11 tests passed 50 times each; the 6 FIFO or Unix-only tests skipped by design |
| (extra) race | the Windows laptop | the G1 command, which `--need any --race` placed there | 0; not counted as G1, which needs Linux or macOS |
| G4 | as above | LP1, LP2, LP3, plants | all as expected |
| G6 | this macOS machine | survey `--check` on the 10 files | 0 |
| pre-add | this macOS machine | `make pre-add-check FILES="<10 .go files and the survey>"` | 0 (`10 file(s) clean`) |
| vet | this macOS machine | `GOOS=darwin\|linux (CGO_ENABLED=0)\|windows go vet` on the 3 packages | 0, 0, 0 |
| lint | this macOS machine | `GOOS=darwin\|linux\|windows golangci-lint run --config .golangci.yml` on the 3 packages | 0, 0, 0 (`0 issues.`) |
| tidy | this macOS machine | `go mod tidy -diff` | 0, no diff |
| archtest | this macOS machine | `go test -count=1 ./internal/archtest/...` | 0 |
| packages | this macOS machine | `go test -count=1 ./mcpclient/... ./tool/builtin/ ./internal/proctree/` on the final tree | 0 |

G2 (the macOS race run) and G5 (full-module suites, `make race`, `make preflight`) were not run. The brief asked for one
race host, Linux or macOS, and the program rule of 2026-12-20 keeps full-module runs for the pre-push host run. The
Linux LP1/LP2 run and the G3 run came before note 4's one-line assertion; the macOS LP1/LP2 run, the plants and the
later Linux race run came after it.

**Notes (no decision changed; for the coordinator's review).**

1. Step 5 names "a read-path hook". gobble has no read-path hook in `tool/builtin`, and adding one to product code
   would be a new seam, which R33 and the Scope's seam list do not hold. The test proves the claim without a hook: the
   result coming back at all, then a non-blocking writer open that must fail with ENXIO. P6-F catches a blocking open.
2. `fileops_test.go:147` (B-ok) is not named in P6's steps. R6 and G6 cover it, and it sits in a P6 file.
3. Two files outside P6's step text were edited, both inside P6's packages and touched by no other stream:
   `tool/builtin/grep_test.go`, whose two `runBounded` calls drop their bound argument, the only change there; and the
   survey's EXTRA entry for `read_test.go`, whose site is gone, so G6 would otherwise fail with "EXTRA missing". The
   brief allowed only CLASSES entries; the PLAN allows "the entries for its own files".
4. `mcpclient/stop_0087_test.go` `TestMCPServerExitLaddersMembers_0087` gains one assertion: the exit tool's answer
   must arrive (`[R1]`). Without it, no test could catch R1's DP "the answer dropped on exit". P6-A failed nothing until
   this line was added, and the old 100 ms window could not be shown red at the base.

### P6, pass 2 (2026-12-27)

Rebased `sweep-p6` onto gobble main 2df92e1 with no conflict. Review fix: `TestBashCancel` (tool/builtin/shell_test.go)
now runs `: > started; until [ -e never ]; do sleep 1; done`, a wait for a file the test never creates, so only the stop
can end it. The 200 ms `AfterFunc` is gone: the test cancels once `started` exists. Its survey row moved with it (old
AfterFunc row removed, new C row for the command).

Plant (scratch copy, not the tree): in shell.go's `ctx.Done()` case, add `<-tree.Exit()` so a cancel does not stop the
command. `go test -timeout 30s -run 'TestBashCancel$'` failed, exit 1, at 25 s: "testwait: the cancelled command's
end: the hang deadline came". The copy was deleted.

| Gate | Host | Result |
| --- | --- | --- |
| race `-count=50 GOMAXPROCS=2`, TestBashCancel + TestBashTimeoutStopsTheTree | `<linux-host>` | 0 (13 s) |
| Windows `-count=50`, same two tests | the Windows laptop | 0 |
| G6 survey `--check` on the 10 files | this Mac | 0 (first run 1: stale AfterFunc row, new line unreviewed; both fixed) |
| pre-add, vet and lint darwin/linux (CGO_ENABLED=0)/windows, tidy, archtest, tool/builtin tests | this Mac | all 0 |

New commit: f7566a1.

**Landing (2026-12-27).** Landed on main as `55b2bbd` (pass 1) and `70bf48e` (pass 2, which rebased onto gobble main `2df92e1`). Code review: pass 1 found one Important issue, fixed in pass 2; pass 2 APPROVE.

**Pass 1 review notes accepted.** (a) is note 1 (the read-path hook is not built; the ENXIO check proves the claim); (b) is note 2 (`fileops_test.go:147` is a B-ok site covered by R6 and G6); (c) is note 3 (the two out-of-step edits in `grep_test.go` and the survey's `EXTRA` row for `read_test.go`); (d) is note 4 (the answer assertion in `TestMCPServerExitLaddersMembers_0087`). All four are accepted by review as written.

### P3, pass 1 (2026-12-27)

Stream B (the parallel-streams amendment). Base `d28f785` (P2's commit), built in a scratch clone on the branch `sweep-p3`.
Heavy runs went to the Linux machine through `run-on-host --host <linux-host> --with-git`, one at a time in its queue;
R14's Windows-only test ran once on the native Windows laptop through `run-on-host --need windows`, because its row's
plant can only run there. Vet, lint, pre-add, tidy, archtest and G6 ran on this macOS machine. Log paths are under the
stream's scratch directory, written `<scratch>` here. Nothing in the PLAN, the MADR or `docs/README.md` was edited.

**Sites.** G6 at the base over P3's 13 test files listed 36 gated sites (`<scratch>/survey-base.tsv`): A 5, D 8 and
B-risk 13, as the PLAN counts them, plus 10 B-ok sites in those files (`modeldata_test.go` 4, `modeldatarun_test.go` 4,
`modeldatatty_unix_test.go` 2), converted under R6 as P2 converted its own. All 36 are converted, with 3 C polls that
went along with them (`waitUntil`'s, `waitRecorded`'s and `waitForCount`'s sleeps). Two negative windows that sit behind
the removed `waitForWithin` and that the token scan does not list were converted too: `models_test.go`
`TestModelListingRetries`'s 200 ms `noRetry`, and `choice_test.go` `TestSettledWaitsForAStaleListing`'s 200 ms
`settledWithin`. In `scripts/wallclock_survey.py`, only P3's data entries changed: the 32 `CLASSES` entries that matched
no site after the conversion were removed, the 5 sites now inside a bubble were re-classed X, and the 2 `EXTRA` comparison
entries whose text is gone were removed. Whole module, from the base to this pass: 544 sites to 510; A 43 to 38, D 39 to
31, B-risk 103 to 90, B-ok 62 to 52, C 90 to 87, X 68 to 73.

**Seams.**

* S4 (R29), `internal/cli/modeldata.go` `fetchAndKeepModelData`: the fetch context is `context.WithDeadline(ctx,
  modelDataNow().Add(mode.wait()))` in place of `context.WithTimeout(ctx, mode.wait())`. In gobble `modelDataNow` is
  `time.Now`, so the instant is the same (R33).
* S8 (R4), `internal/cli/agent.go`: a package variable `sessionStampNow func() time.Time`, nil in gobble, is passed as
  acpserver's existing `Options.Now`. acpserver turns nil into `time.Now`, so no acpserver file changed. Tests set it,
  through `stampsInOrder` in `sessions_test.go`, to a clock that steps: each stamp is at least 1 ms after the one before,
  never behind the real clock, and kept across tests. `mustRun` installs it in place of its 5 ms sleep.

**Patterns, by step.**

* **Step 1.** `TestEndListingsBound`, `TestEndListingsCacheBound` and `TestEndListingsRefreshBound` run in a bubble and
  assert the bound exactly (T1). Each sets its knob to 50 ms, not the default, so a bound that ignores the knob fails.
  `TestEndListingsWaitsForARefresh` runs in a bubble too: `synctest.Wait`, then a check made at once (T4), with
  `refreshWaitBound` at an hour (T2). The refresh is held below the SDK's own 15 s attempt timeout.
  * **Deviation 1, no decision changed:** this reverses P0's re-map of `oauthsessions_test.go:212` to T2. The issuer that
    `heldIssuer` gives is now served in memory, by `issuerOnly` with a token handler, in place of `httptest`. The test
    therefore holds no socket, R39 holds, and the survey's R39 check flags nothing. T2 with the knob at an hour could not
    test the bound firing at all.
  * `TestRunEndsListings`: the 100 ms "unwind" sleep becomes a held channel (T5), with `endListingsWait` at an hour (T2).
    `parkedIn` reads every goroutine's stack and returns once the run is parked in `endListings`' select (T4).
  * `TestModelListingRetries` counts `spawn` calls (T4). The waits through `startFact`, `startRefresh` and `waitFor` take
    the guard; helpers used inside a bubble take a `testwait.Guard` made before it.
* **Step 2.** `runEndACPCommand` and `runEndInteractiveCommand` run with `modelDataExitWait` at an hour, with no elapsed
  check (T2). `:477` is now `runEndWaitingCommand`: `modelDataExitWait` at an hour and the fetch held; the test sees the run
  parked in `endModelData` (`parkedIn`), checks that Main has not returned, releases the fetch, then asserts the copy was
  written and the attempt recorded ok (R4, T2, T4). `timeout_120s` fixes `modelDataNow` and asserts the deadline exactly
  (S4, T7).
* **Step 3.** `TestModelDataRefreshCost_0072` collects until the document is freed, through `testwait.Until` (T8).
* **Step 4.** `TestModelDataHeldWindows_0072`: each subtest runs in a bubble (R14, T1).
* **Step 5.** S8, plus a new `TestSessionStampsInRunOrder`. It asserts that the test's clock was called and that every
  stamp of the first run falls before every stamp of the second (T7).
* **Step 6.** The helpers take the hang guard:
  * `waitUntil` becomes `testwait.Until`, with the same signature. Its one caller on another goroutine,
    `TestPrintCancelSendsSessionCancel`, now runs Main on its own goroutine and waits on the test's goroutine.
  * `within` takes a name in place of its duration.
  * `settled` uses `testwait.Until` over a new non-blocking `settledNow`; `settledWithin` and `waitForWithin` are gone.
  * `waitClosed`, `waitRecorded` and `ptyScreen.waitForCount` take the guard, and the interactive case logs the screen on
    failure through `t.Cleanup`.
  * The inline B-risk and B-ok sites (`choice_test.go:154`, `modeldata_test.go` 6 sites, `builddir_0077_test.go:67`) use
    `testwait.For`.

**Found and fixed inside the pass (no decision changed).**

1. LP1 on the Linux machine hung in `command/interactive`, while `-race -count=50` and the package run had passed. A
   SIGQUIT and a 6-minute reproduction (`<scratch>/diag1.log`) showed the CLI still at its prompt: the Ctrl+D had been
   lost. The test waited for "done" and for two "> ", but the echo of "hello" redraws a "> " before the reply, so the count
   could be met while the turn still ran. The turn runs out of raw mode, where the line discipline takes Ctrl+D. This
   window was already in the base test, which failed after 20 s instead of hanging. Fix: `ptyScreen.waitAfter` waits for
   a "> " after "done", which only `ReadPrompt` draws, in raw mode. LP3 confirms it: a 1.5 s delay at the end of the turn
   leaves the base red ("did not exit within 20 s of Ctrl+D") and this pass green.
2. A failure in `TestModelListingRetries` before the release hung in its `group.Wait` cleanup, so the failure was never
   reported (seen with plant T4-retry-early). A cleanup now releases the retry first.

**Gates.**

| Gate | Command | Host | Exit |
| :--- | :--- | :--- | :--- |
| package, once | `go test -count=1 -timeout 20m ./internal/cli/...` | the Linux machine | 0 (`pkg1.log`; again on the final tree, `pkg2.log`) |
| G1, race | `env GOMAXPROCS=2 go test -race -count=50 -timeout 90m -run '<the 29 changed tests>' ./internal/cli/ ./internal/cli/complete/` | the Linux machine | 0 (`race50.log`: cli 344.7 s); after fixes (1) and (2): `TestModelDataRunEnd_0072` 0 (`race50b.log`), `TestModelListingRetries` 0 (`race50c.log`) |
| race, whole packages | `env GOMAXPROCS=2 go test -race -count=1 -timeout 30m ./internal/cli/...` | the Linux machine | 0 (`racepkg.log`, with fix (1)) |
| G4, LP1 and LP2 | `python3 scripts/wallclock_plant.py <21 PKG:TEST>` | the Linux machine | 1, 41 of 42 (`lp12.log`: LP1 `TestModelDataRunEnd_0072` hung, as in (1)); after the fixes, 0, 2 of 2 each (`lp12b.log`, `lp12c.log`) |
| G4, LP3 | `<scratch>/work/lp3.py` (below) | the Linux machine | 10 of 11 (`lp3.log`), then 2 of 2 (`lp3b.log`) |
| G4, DPs | go-shared `scripts/plant.py` (`e4deec5` on that host) over `<scratch>/work/plants-p3.json` | the Linux machine | 0, 23 of 23 (`plantsb.log`); the first run, `plants.log`, 18 of 23, below |
| R14 on Windows | `<scratch>/work/lp3.py` over `win-p3.json` | the native Windows laptop | 0, 3 of 3 (`win.log`) |
| G6 | `python3 scripts/wallclock_survey.py --check --files <P3's 13 test files>` | this macOS machine | 0 (14 sites: N 5, X 9) |
| pre-add | `make pre-add-check FILES="<the 15 changed .go files>"` | this macOS machine | 0 (`15 file(s) clean (gofmt, golangci-lint, govulncheck)`) |
| vet | `GOOS=darwin`, `CGO_ENABLED=0 GOOS=linux`, `GOOS=windows go vet ./internal/cli/ ./internal/cli/complete/` | this macOS machine | 0, 0, 0 |
| lint | the same three with `golangci-lint run --config .golangci.yml` | this macOS machine | 0, 0, 0 (a first darwin run found `gocognit` 52 on `TestModelDataRunEnd_0072`; fixed by moving the command case into `runEndWaitingCommand`) |
| tidy | `go mod tidy -diff` | this macOS machine | 0, no diff |
| archtest | `go test -count=1 ./internal/archtest/...` | this macOS machine | 0 |
| survey self-tests | `make check-wallclock-scripts` | this macOS machine | 0 |

G2 (the macOS race run) and G3 (native Windows over every changed test) did not run in this pass: stream B's gate host
is the Linux machine, and the three-host run is the coordinator's, before the push.

**LP3.** A real delay, `nanosleep(2)`, which a bubble's clock does not see, planted on the far side of each row's sync
point. `head` must pass; `base` is `d28f785`'s tree with the same delay and must fail.

| Case | Delay | Result |
| :--- | :--- | :--- |
| endListings, head | 3 s after the listing wait, in `endListings` (7 tests) | PASS |
| endListings, base | the same; `TestEndListingsBound`, `CacheBound`, `RefreshBound` | PASS: red, "endListings took 3.05 s, want the bound, 50ms"; "took 3.00 s"; "took 3.05 s, want the refresh bound" |
| endModelData, head | 3 s at the top of `endModelData` (`TestModelDataRunEnd_0072`) | PASS |
| endModelData, base | the same; `command/acp`, `command/interactive` | PASS: red, "3.00 s after its input ended; want 0 within 2 s"; "3.00 s after Ctrl+D; want 0 within 2 s" |
| fetch, head | 1.5 s before `fetchModelData` (`timeout_120s`) | PASS |
| fetch, base | the same | PASS: red, "the command's fetch had 1m58.5s; want 120 s" |
| turn end, head | 1.5 s after `ls.turn`, before raw mode returns (`command/interactive`) | PASS |
| turn end, base | the same | PASS: red, "did not exit within 20 s of Ctrl+D" |

The first try at the turn-end case put the delay before `beforePrompt`, and the base stayed green: that is after raw mode
is restored, where a typed Ctrl+D is kept. That led to the mechanism described in (1).

**Plants: 23 of 23 caught** (`plantsb.log`). Each ran on its own scratch clone as a command plant naming its test.

| Plant | Row | Break | Caught by |
| :--- | :--- | :--- | :--- |
| EL1 | R3 | `endListings` does not wait for the listings | `models_test.go:281: endListings took 0s, want the bound, 50ms` |
| EL2 | R1 | the same | `models_test.go:336: Main returned … with claude's listing still unwinding` |
| EW1, EW2 | R3 | the listing bound ignores `endListingsWait` (6 s) | `models_test.go:281` and `sdkcache_test.go:146: endListings took 6s, want the bound, 50ms` |
| EC | R3 | the cache's close is not waited for | `sdkcache_test.go:146: endListings took 0s` |
| ER1a | R2 | the refresh is not waited for | `oauthsessions_test.go:206: endListings returned while the refresh was blocked at the issuer` |
| ER1b | R3 | the same | `oauthsessions_test.go:245: endListings took 0s, want the refresh bound, 50ms` |
| ER2 | R3 | the refresh bound ignores `refreshWaitBound` (60 s) | `oauthsessions_test.go:245: endListings took 45.6s` |
| R23a, R23b | R23 | gobble acp and the interactive CLI wait at their end | `modeldatarun_test.go:606` and `modeldatatty_unix_test.go:80: attempt … Result:failed Reason:timeout; want the cancelled refresh recorded as canceled (M84)` |
| R4a, R4b | R4 | the exit wait is skipped (headless, models) | `modeldatarun_test.go:510: … with the refresh's fetch held; want the run to wait for its refresh` |
| S8a | R4 | `Now: sessionStampNow` removed | `sessions_test.go:121: no session stamp came from the test's clock` |
| S8b | R4 | equal stamps (the clock does not step) | `sessions_test.go:144: … is not before the second run's first` |
| R29a | R29 | `mode.wait()` gives 60 s for the command | `modeldatarun_test.go:921: … deadline 09:31:00; want 09:32:00, 120 s after now` |
| R29b | R29 | S4 reverted to `WithTimeout` | the same line, the real clock's deadline |
| R1 | R1 | the replaced document kept alive | `modeldatahandin_test.go:82: testwait: the replaced document freed …: the awaited event never came` |
| H-waitUntil | R21 | the prompt is never sent | `print_test.go:290: testwait: waitUntil's condition: the awaited event never came` |
| H-within | R15 | models.json read with `os.ReadFile`, which blocks on a FIFO | `regular_test.go:48: testwait: the read of a FIFO models.json: …` |
| H-settled | R15 | every listing counted as still listing | `choice_test.go:92: testwait: every listing ended and none shown listing: …` |
| H-waitRecorded | R15 | the end of the attempt is not recorded | `modeldatarun_test.go:606: testwait: the cancelled refresh to record its end: …` |
| T4-settled | R2 | no listing counted as still listing | `choice_test.go:277: settled while claude's listing ran` |
| T4-retry-early | R2 | the retry gate ignored | `models_test.go:197: 2 spawned and 1 fetches at the start, want the first listing alone` |

R14 on the Windows laptop (`win.log`): the bubbled test passes. With the rename retry dropped it fails, "the replace under
a reader held for 200 ms: … Access is denied." With the read retry dropped it fails, "the read under a replace held for
200 ms: … being used by another process."

The first plant run (`plants.log`, 18 of 23) had 4 plants-file defects and 1 test defect:

* R23a, R23b, H-settled and T4-settled did not compile: a variable was left unused.
* T4-retry-early was caught, but its message was lost in the cleanup hang that fix (2) removes.

Also, R23's break does not hang under the hour knob, as the row's DP expected. The background fetch's own 30 s deadline
ends the refresh, so the run exits 30 s later with the attempt recorded failed, not canceled, and the test fails on that,
every time. The plants file names that text.

**Not done.**

* No CHANGELOG line: test code and two seams that behave in production as before (R33), as P2.
* `startFact`, `startRefresh`, `waitClosed` and `ptyScreen.waitForCount`/`waitAfter`'s hang path was not planted
  separately; each is one `testwait.For` or `Until`, which P0's H10 plants.
* `internal/cli/acp_test.go:60`, a B-ok 15 s context in `TestACPLoginOffersMenu`, is in a file that no phase's file list
  names (not P2's or P3's). It is left as it was, for the coordinator to assign before P8.

**Deviations.** One, no decision changed (deviation 1 above): `TestEndListingsRefreshBound` and
`TestEndListingsWaitsForARefresh` take P3 step 1's T1 option over an in-memory issuer, in place of P0's re-map to T2.
R39 holds, since no socket is opened. The coordinator should record it in the PLAN at landing, or send it back if T2 is
wanted.

**Exit.** Every P3 site converted; S4 and S8 built; every row of P3 has its test; LP1, LP2 and LP3 green, with the base
red where the test was a window; every DP caught, R14's on the Windows laptop; G1, G6, pre-add, vet, lint, tidy and
archtest green. Committed on `sweep-p3` as `a2d63d8` (the global hook wrote the message). No blocker.

**Landing (2026-12-28).** Landed on main as `f4ab2bf` (cherry-picked from `a2d63d8`); code review: APPROVE. The only conflict was `scripts/wallclock_survey.py`'s `EXTRA` list (P3's `modeldatarun` and `modeldatatty` entries against P2's `consolein` entries) and the `CLASSES` deletions; both sides only delete or reclassify data rows, so both sides' changes were kept. `go vet ./...` exit 0. G6 over P3's 13 test files exit 0; the module-wide G6 still exits 1 until P4, P7 and P8.

**Deviation 1 accepted.** Review accepted deviation 1 (the listing tests `TestEndListingsRefreshBound` and `TestEndListingsWaitsForARefresh` in a synctest bubble with an in-memory issuer, T1 in place of P0's re-map to T2) as written.

**Assigned to P8.** `internal/cli/acp_test.go:60` (a B-ok 15 s context in `TestACPLoginOffersMenu`, in no phase's file list) is assigned to P8.

### P4, pass 1 (2026-12-27)

Built in a scratch clone at `0ccc5c5` (P0, P1, P2, P5 and P6 on main; 0089 P6 in at `dde6e76`), branch `sweep-p4`, one commit
`3617f59` (the global hook wrote the message). Steps 1 to 11; step 12 (S5) is not built (below). Nothing in the PLAN, the MADR
or `docs/README.md` was edited; `go.mod` and `go.sum` are untouched. Logs are under the pass's scratch directory, `<scratch>`.

**Sites converted: 120 of P4's 121 gated sites (A 14, D 8, B-risk 50, B-ok 48).** The survey at the base over P4's packages
(acpserver, acpclient with acptest, agent, subagent, mcptest): A 14, D 9, B-risk 50, B-ok 48, that is the PLAN's A 13, D 7 and
B-risk 50, plus R13's three (`notices_test.go:57` A, `mcp_test.go:238` and `settings_test.go:75` D), plus the B-ok sites R6
brings in. After: D 1, the step-12 site, held by one `KEEP` entry (owner ruling O4); C 22, F 4, I 2, N 8, X 43. Whole module:
355 sites, with A 9, D 11, B-risk 22, B-ok 12 left (P3's and P7's, and the kept site).

* Step 2 (T2). `setCloseWait(time.Hour)` in `TestCloseWaitsForTurn`, `linkClosedTurnEndedBeforeLog` and `TestTitleRace`.
  `linkClosedAgentClosed` goes through `Agent.Close`, whose bound is `exitWait`, so it sets `setExitWait(time.Hour)` as well
  (note 2). `linkClosedTurnNotReleased` (`:933`) runs in a bubble (T1), not on the knob (note 1).
* Step 3 (T4, T1). `TestAuthenticateShownStepAcknowledged` (accept leg) and `rollUpCancelWaits` run in bubbles; `synctest.Wait`,
  then a non-blocking check. `questionOneAtATime`: the non-blocking check runs once `waitAsked` sees the second question waiting at
  the gate. `TestBlockedUpdatesArriveInOrder`: a bubble over `io.Pipe`.
* Step 4 (T5). `slowStop` (`agent_test.go:339`) holds its stop until the test releases it, and reports `stopping`;
  `TestCloseWaitsForTurn` checks that session/close has not answered while the turn is held. `TestServeShutdownCancelsPrompt`
  releases it after the shutdown's cancel. `TestCloseWaitsForHandlers` (acpclient) runs in a bubble with a held handler. The
  listing fixtures at `authreal_test.go:566` and `:641` and the ask at `minionask_0076_test.go:476` wait for their contexts only.
* Step 5 (T8). `handin_test.go:218`: collect until freed, no count bound, through `testwait.Until`.
* Step 6 (T4). `otherWriter` holds auth.json's lock until another goroutine waits in `filelock.Lock`, read from the stacks (as
  `callbackServers` reads them), or until authenticate answers. No product seam (note 3).
* Step 7 (T1). `TestMinionFallback_0076`'s run helper and `TestMinionProgressAfterEnd_0076` run in bubbles.
* Step 8 (S6, R31). `mcptest.EnvHold` names a file; the stdio fixture polls it every 10 ms with no deadline before it serves.
  `EnvDelay` is removed. `TestStartupWait`, `TestSessionSettingsApplied` (agent start-up wait an hour, so only the session's
  shortened wait returns the prompts) and R13's three notices tests hold the server and release it after the held state is
  asserted.
* Step 9. `TestCleanupWaitsForHandlers` in a bubble reports at exactly `Epoch` plus `testwait.BubbleBudget`;
  `TestCloseBoundedWhenAHandlerHangs` in a bubble asserts `Close` at exactly its 300 ms timeout.
* Step 10 (T9). The named helpers, acptest's `Connect` cleanup, `connectConcurrent`'s cleanup, agent's and subagent's sites,
  `deafBound`, `eventually` (now takes `t`), every `defectBound` select outside a bubble, and the inline sites.
  `TestCancelDuringTool` and `TestCancelBlockedBash` run a command that waits for a file the test never makes, so only the
  cancel ends it.
* Step 11 (T4). `minion_0076_test.go:831`, `minionrun_0076_test.go:354` and `prompt_test.go:496` wait through the guard.
* `scripts/wallclock_survey.py`: P4's data entries only. 101 `CLASSES` entries for gone sites removed, the step-7 stepper's
  `Run` sleep re-classed X, 7 new entries (C 5, N 1, X 1, the poll intervals and child command lines), the one `EXTRA` entry for
  `minion_0076_test.go` removed, and the `KEEP` entry for the step-12 site.

**Gates.**

| Gate | Host | Command | Exit |
| :--- | :--- | :--- | :--- |
| G1 race | the Linux machine | `run-on-host --need linux --no-wsl --race -- env GOMAXPROCS=2 CGO_ENABLED=1 go test -race -count=50 -timeout 230m -run '<the 95 changed tests>' ./acpclient/... ./acpserver/ ./agent/ ./subagent/` | 0 (acpserver 3559.697s) |
| G3 Windows | the Windows laptop | `run-on-host --host <laptop> --with-git -- go test -count=50 -timeout 170m -run '<the same>' <same packages>` | 0 (acpserver 2165.013s) |
| G4 LP1, LP2 | the Linux machine | `python3 scripts/wallclock_plant.py --timeout 30m <29 PKG:TEST>` | 0, `58 run, 58 passed` |
| G4 LP3 | the Linux machine | `<scratch>/tools/lp3.py . 0ccc5c5` | 0, 17 of 17 as expected |
| G4 plants | the Linux machine | go-shared `scripts/plant.py` (unversioned copy shipped as an extra) | 28 of 35, then 7 of 7 (below) |
| G6 | this macOS machine | `python3 scripts/wallclock_survey.py --check --files <the 39 files>` | 0 (D 1 kept, C 16, F 4, N 6, X 17) |
| packages | this macOS machine | `go test -count=1 -timeout 15m ./acpserver/` (and once for all five packages) | 0 |
| pre-add | this macOS machine | `make pre-add-check FILES="<the 38 .go files>"` | 0 (`38 file(s) clean`; a first run, exit 2: gosec G703 on the hold poll, revive on `connect`, four S1021; fixed) |
| vet, lint | this macOS machine | `GOOS=darwin\|linux (CGO_ENABLED=0)\|windows go vet` and `golangci-lint run --config .golangci.yml` on the five packages | 0 ×6 |
| tidy, archtest, self-tests | this macOS machine | `go mod tidy -diff`; `go test ./internal/archtest/...`; `make check-wallclock-scripts` | 0, 0, 0 |

G2 (a second race host) and G5 (full-module suites, `make race`, `make preflight`) were not run: one race host, Linux, per the
brief, and full-module runs are the pre-push host run (owner ruling of 2026-12-20).

**Plants: 35 of 35 caught** (`<scratch>/plants-p4.json`, then `<scratch>/plants-p4b.json`). Command plants, one test or
subtest each, `-timeout 40s`:

| Plant | Row | Break | Caught by |
| :--- | :--- | :--- | :--- |
| R23-close-turn | R23 | session/close never sees the turn idle, so waits the hour | `agent_test.go:374: testwait: session/close after the turn's release` |
| R23-agent-closed | R23 | minion turns not cancelled (`cancelMinionTurns`) | go test's timeout names `TestMinionLinkClosed_0076/agent_closed` |
| R23-turn-ended-before-log | R23 | the same | go test's timeout names `.../turn_ended_before_log` |
| R23-turn-not-released | R23 | the same, in the bubble | `minion_0076_test.go:950: [R331] the root's close did not cancel its minion m2's turn` |
| R23-title | R23 | `closeTitle` does not cancel the title | go test's timeout names `TestTitleRace` |
| R2-shown-step | R2 | a shown step's accept ends the sign-in | `authsignin_test.go:769: authenticate answered ... after the accept` |
| R2-question-gate | R2 | the root's gate lets a second question through | `minionask_0076_test.go:447: testwait: [R86] minion s4's question to wait at the root's gate` |
| R2-rollup-waits | R2 | the run does not wait for its cancelled turn | `minionentries_0076_test.go:935: [R375] the run ended while its minion's cancelled turn had not released` |
| R2-blocked-updates | R2 | the update callback run on its own goroutine | `conn_test.go:295: the prompt returned while its updates were held` |
| R1-close-handlers | R1 | Close's bound zero | `... while a session update was still being handled` |
| R1-slow-stop | R1 | session/close does not wait for the turn | `--- FAIL: TestCloseWaitsForTurn` |
| R1-question-withdrawn | R1 | the forwarded question's context not cancelled | `minionask_0076_test.go:484: testwait: [R127] the client never answered` |
| R1-doc-kept | R1 | the model-data document kept alive | `handin_test.go:214: testwait: the first document to be freed ...` |
| R1-save-unlocked | R1 | the save skips auth.json's lock | `authreal_test.go:421: the sign-in's session is lost` |
| R25-progress-after-end | R25 | `endProgress` marks nothing | `minionrun_0076_test.go:607: [R58] the updates sent were [...]` |
| R25-progress-coalesced | R25 | every step sent at once | `minionrun_0076_test.go:291: [R58] ten quick steps gave 10 progress update(s)` |
| R25-progress-held | R25 | the held update's timer an hour | `minionrun_0076_test.go:299: [R58] the call's progress ["read a0.txt"]` |
| R3-cleanup-waits | R3 | acptest's cleanup waits for nothing | `cleanup_test.go:87: the cleanup passed with the client's update handler still running` |
| R3-close-bounded | R3 | Close's timeout ignored | `close_test.go:93: testwait: Close with a handler that hangs ... (the synctest bubble's budget ...)` |
| R31-startup-wait | R31 | the hold released and the server connected before the first prompt | `mcp_test.go:257: first request had MCP tools` |
| R13-notices-offered | R13 | the slow server not held, start-up wait an hour | `notices_test.go:129: 3 notices, want 4` |
| R13-no-notice | R13 | the same | `notices_test.go:187: the log lacks "still connecting"` |
| R31-settings-wait | R31 | the session's start-up wait not applied | go test's timeout names `TestSessionSettingsApplied` |
| H-agent-cancel, H-acpserver-cancel-bash | R15 | bash ignores the cancel until it exits | `agent_test.go:443`, `prompt_test.go:430`: `testwait: the turn's end after ...` |
| H-waitClosed, H-waitFor-title, H-waitUntil, H-eventually, H-closeReturns, H-awaitRequests, H-waitPrompt, H-served, H-acpclient-waitFor, H-subagent-waitFor | R15 | the helper's event never comes | each: `testwait: <the wait's name>: the hang deadline came; every goroutine's stack:` |

The first run (`<scratch>/logs/plants1.log`, 28 of 35) had plants-file defects, not code defects. Five hang plants lost the
guard's failure: after the guard's `Fatalf`, a fixture cleanup still held by the plant waited into go test's own timeout panic,
which drops a test's buffered log; the second file runs every plant with `-v`, which streams it (note 4). H-waitPrompt left a
variable unused, so the package did not build. R2-blocked-updates (dropping the queue bound) failed nothing: the SDK returns a
request only after the notifications before its response are handled, whatever the bound; the plant now runs the update callback
on its own goroutine. Seen locally on copies of the tree first (`<scratch>/diag/`, `<scratch>/diag2/`).

**LP3** (`<scratch>/logs/lp3.log`; a real delay through `syscall.Select`, which a bubble does not count). Red at the base and
green converted: `TestCloseWaitsForTurn` and `linkClosedTurnNotReleased` (2.5 s before the close cancels minion turns; base
`session/close took 2.503148374s`, `cancelled its minion m2's turn after 2.50300364s`), `TestCloseBoundedWhenAHandlerHangs`
(2.5 s in `closeFrom`; base `Close: agent: context deadline exceeded`), `TestStartupWait` and `TestNoticesWhenOffered/mcp`
(1.6 s at the prompt; base `the first prompt waited 1.604480997s`, `3 notices, want 4`). Green with a delay: the close
handlers, blocked updates, shown step, roll-up wait, question gate, auth.json lock and progress-after-end cases.

**Notes (no decision changed; for the coordinator's review).**

1. `linkClosedTurnNotReleased` (`:933`, PLAN step 2's T2): with `closeWait` an hour the stuck turn never reaches the deadline, so
   R337's warning, which the same test asserts, would be lost. It runs in a bubble instead (T1): m2's end at exactly the close's
   start, the close's answer at exactly `closeWait`. Both rows' claims kept; its DP caught (R23-turn-not-released).
2. `linkClosedAgentClosed` (`:804`): the PLAN names `setCloseWait`; `Agent.Close` waits on `exitWait`, an existing knob with an
   existing test setter (`setExitWait`), set to an hour too.
3. Step 6's "hook on the auth lock's wait" has no product hook to use, and a new one would be a seam outside S1 to S11 (R33,
   Scope). The test reads the wait from the goroutines' stacks, as `callbackServers` in the same file does; R1-save-unlocked
   catches a save without the lock.
4. Helpers called both outside and inside synctest bubbles (`waitClosed`, `waitRun`, `closeReturns`, `awaitEnd`, `untracked`,
   `deafBound`, `eventually`, `waitRequests` and others) cannot make a guard inside a bubble (R41 (7)). They take the guard
   through `outerGuard` (`acpserver/hangguard_0095_test.go`), which asks `testwait.New` through a TB that swallows its misuse
   report; inside a bubble they wait with no limit of their own, and synctest reports a bubble blocked for good. acptest's
   `Connect` (stable API, unchanged) does the same with an unexported `connectGuarded`; `retry_test.go` and
   `minionlimits_0089_test.go` call `Connect` inside bubbles. No change to `internal/testwait`. Follow-up: a hang guard that
   fires at the deadline less 5 s leaves a cleanup that waits on the same hung state racing go test's timeout panic, which drops
   the test's buffered failure unless the run uses `-v`.
5. `TestNoticesAreNotReplayed`'s assertions do not depend on the held server's notice (the other three notices carry it), so R13's
   DP cannot fail it; its server is held and released like the other two tests'. The DP is caught by the two tests it applies to.
6. `TestCleanupWaitsForHandlers` skips under `-timeout 0`, where there is no hang deadline to report at.
7. Files outside the step text, all in P4's packages and touched by no other stream: `minionbg5_0076_test.go` and
   `minionbg6_0076_test.go` (only `eventually(t, ...)`), `minionperm_0076_test.go` (`awaitRequests`), and the new `acpserver/hangguard_0095_test.go`. `docs/architecture.md`'s acptest row ("fails the test past its
   timeout") still reads true of the hang deadline; P8's docs step may reword it.

**Step 12 (S5, R19, R30), not built.** `TestCloseAbandonsAStuckAgent` (`acpclient/close_test.go:106`) is unchanged: it still
asserts `Close` within 2 s of a 200 ms close timeout, the one D site left in P4's files, held by `scripts/wallclock_survey.py`'s
`KEEP` (O4). The pin is `github.com/maccavelli/acp-go-sdk2 v1.38.0` (`go.mod:15`); this machine's acp-go-sdk2 checkout has tags
up to `v1.39.1`, no `v1.40.0` (`git tag -l`, 2026-12-27). Step 12 lands as its own commit after 0067's `v1.40.0` release; P8
does not close until it has.

### P4, pass 2 (2026-12-28)

Code review fix (Important): S6's held child could run forever. One commit on `sweep-p4` after `3617f59`.

**S6 row note (2026-12-28).** `mcptest.awaitFile` (R31) now takes two bounds. It returns false, and the server exits `holdGaveUp` (6)
with a line on stderr and without serving, once `childLife` has passed or the parent has died. Unix: `Getppid` changes after
re-parenting. Windows: a SYNCHRONIZE handle on the parent, waited on with a zero timeout, since Windows does not re-parent; if the
handle cannot be opened, `childLife` alone bounds it. The exit is non-zero, so a test that never released the hold fails, within R31.
`childLife` is a safety bound on an orphan, not a clock any test's outcome rests on. `serveHeld(life, parentGone)` takes both as
arguments so tests inject them.

**Tests** (`mcpclient/mcptest/hold_0095_test.go`): parent gone with life an hour gives exit 6; life 0 with the parent alive gives
exit 6 (no clock decides: 0 has always passed); a present hold file returns true whatever the bounds; `parentWatch` sees a live
parent. Each wait goes through `testwait.For`. **Plant** (scratch copy, `<scratch>/plant`): the bounds removed from the loop (the old
endless wait). Both give-up tests fail with `testwait: the held server to give up: the hang deadline came` (`<scratch>/plant.log`,
`<scratch>/plant2.log`). Seen failing.

**Gates.** `go test ./mcpclient/... ./acpserver/` on this macOS machine: 0. `-race -count=50 GOMAXPROCS=2` on the Linux machine
(`run-on-host --need linux --no-wsl --race --with-git`): 0. The Windows laptop, `go test -count=50` and vet: 0. This macOS machine:
G6 on the 4 files 0, `make check-wallclock-scripts` 0, pre-add 0 (4 files clean), vet and lint for darwin, linux (CGO_ENABLED=0)
and windows 0, archtest 0. `scripts/wallclock_survey.py`: one new C entry for the bound.

**Recorded, no code (review follow-ups).**

* R13's DP cannot fail `TestNoticesAreNotReplayed` by construction (note 5 above); the two tests it applies to catch it.
* Minor, follow-up: `lockWaiters` counts any goroutine in `filelock.Lock`, not only the sign-in's, and uses a 4 MiB stack buffer
  it never grows.
* Hang plants lose the guard's message without `-v` (note 4 above): a cleanup held on the hung state races go test's timeout panic.

### P4, pass 3 (2026-12-28)

Owner's word (2026-12-28): "Pass 3: real-entry test + step 12 (Recommended)". One commit on `sweep-p4` after `b156fe9`, `18a4425` (the global hook wrote the message): the review
fix of pass 2 (S6, R31) and step 12 (S5, R19, R30). Logs are under `<scratch>` (`p3-*.log`, `p3plants/`).

**Part 1, the real entry point (review fix, Important).** Pass 2's tests drove `serveHeld` through injected bounds only, so the real
`serveStdio` and `parentWatch` were never run.

* `mcpclient/mcptest/entry_0095_test.go` (new): a `TestMain` for mcptest (a middle-parent mode on `GOBBLE_MCPTEST_MIDDLE=1`, then
  `ServeStdioIfAsked`, then `m.Run`), and `TestHeldServerGivesUpWhenItsParentExits`. The test re-runs its own binary as a middle
  parent, with its stderr on an `os.Pipe` the test made, `EnvHold` naming a file that never comes and `EnvMarker` set. The middle
  parent starts the held server through the real entry point (its stderr inherited) and exits once the marker exists. The server
  writes the marker in `serveHeld`, after `serveStdio` has taken `parentWatch()`, so there is no race. The test closes its write
  end, waits for the middle parent's exit under `testwait.For`, then reads the pipe to EOF under `testwait.For` and asserts the
  line `mcptest: hold file never came; giving up: parent gone`. The middle parent's poll for the marker is a C site (new survey
  entry); it ends on the marker or on the server's exit.
* The give-up line names its reason: `awaitFile` returns `""` (the file came), `parent gone` or `life passed`. So a broken watch,
  which gives up only when the 2-minute `childLife` runs out, fails the assertion instead of passing.
* `parentWatch` returns `(gone func() bool, release func() error)`. Windows: `release` closes the SYNCHRONIZE handle
  (`parent_windows.go`); `serveStdio` calls it after `serveHeld` returns and writes a failure to the fixture's stderr. (A first
  form, `_ = syscall.CloseHandle(h)`, failed errcheck under `GOOS=windows` lint; fixed.) Unix: `release` frees nothing.
* `parent_unix.go` documents the gap: a parent that dies before `parentWatch` runs is not seen (Getppid already names the new
  parent), and `childLife` alone bounds the child.

**Part 2, step 12 (S5, R19, R30).**

* Pin: `go get github.com/maccavelli/acp-go-sdk2@v1.40.0`, then `go mod tidy`: `go.mod` changes one line (`v1.38.0` to `v1.40.0`),
  `go.sum` the two acp-go-sdk2 lines; nothing else. `go mod tidy -diff` then exits 0. The bump carries `v1.39.0` (the exported
  `proctree`; `agentproc` and `clienthost` on `proctree.Watch`; Go 1.27.5 floor, which `go.mod`'s `go 1.27.5` meets) and
  `v1.39.1` (`proctree` fixes on Linux and Windows) into gobble. 0087 P3 has not landed here (the pin was still `v1.38.0`), so
  this step lands first: 0087 P3's `v1.39.1` bump is already met, and 0087's execution record states it. gobble's files that
  import `agentproc` or `proctree`: `acpclient/conn.go`, `acpclient/close_test.go`, `acpserver/binary_test.go`,
  `acpserver/clientexit_0089_test.go`; their packages pass (below).
* The probe's change applied as is (`gobble-p4-step12.diff`, `git apply --check` clean): `AbandonAgent(c *Conn)` in
  `acpclient/export_test.go` calls `c.proc.Abandon()`; `TestCloseAbandonsAStuckAgent` sets `SetCloseTimeout(t, time.Hour)`,
  calls `AbandonAgent(c)`, then `Close`, and asserts `errors.Is(err, agentproc.ErrAbandoned)`, with no elapsed-time check. Its
  doc comment no longer says "within its bound": it says the timeout is an hour, so only the abandon ends Close's wait, and that
  without it the test hangs and `-timeout` names it.
* `scripts/wallclock_survey.py`: the step-12 `KEEP` entry removed (`KEEP` is now empty), and the site's D entry in `CLASSES`
  with it, since the site is gone (the survey reports an entry that matches no site). Pass 2's C entry re-keyed to the split
  bound line (`if time.Since(start) >= life {`), and one new C entry for the middle parent's poll.

**Record mismatches the probe found (for the coordinator to amend; no record edited here).**

1. R19 says the test "sets the bound to an hour", but the bound acpclient hands agentproc is `Grace: closeTimeout / 2`
   (`acpclient/conn.go:154`): `SetCloseTimeout(t, time.Hour)` gives Close an hour and the in-process runner's grace half an hour.
   The test's outcome is the same; the record's wording is not.
2. R19, R30 and PLAN step 12.2 name the hook only as "a test-only hook"; its name is `AbandonAgent` (`acpclient/export_test.go`).
3. The test's doc comment ("Close says so within its bound") was edited, which R19 and step 12 do not mention.

**Plants (scratch copies from the final tree, `<scratch>/p3tools/make_plants.py`, `-timeout 40s`, this macOS machine): 3 of 3
caught.**

| Plant | Break | Caught by |
| :--- | :--- | :--- |
| entry-loop | `parentWatch` never reports the parent gone, and `serveStdio` calls `serveHeld(1<<62, …)` (pass 1's endless loop in the real entry point) | `entry_0095_test.go:126: testwait: the held server's stderr to end: the awaited event never came before the hang deadline` |
| watch-broken | `parentWatch` never reports the parent gone, alone | the same at `-timeout 40s`; at `-timeout 4m`: `entry_0095_test.go:128: the held server's stderr was "…giving up: life passed\n", want the line "…giving up: parent gone"` (120 s) |
| no-abandon | `AbandonAgent` does not call `Abandon` | `panic: test timed out after 40s` naming `TestCloseAbandonsAStuckAgent` |

The plants leave an orphaned held server (the entry-loop one has no bound at all); each was found by its parent pid 1 and stopped
after its run. A first plant-script run had a stale replacement string for the reworded `serveStdio` and stopped on its own
exactly-once check before planting all three; its two runs were discarded and the script fixed.

**Gates.**

| Gate | Host | Command | Exit |
| :--- | :--- | :--- | :--- |
| packages | this macOS machine | `go test -count=1 -timeout 20m ./mcpclient/... ./acpclient/... ./acpserver/` | 0 (acpserver 64.4 s) |
| race | the Linux machine | `run-on-host --need linux --no-wsl --race --with-git -- env GOMAXPROCS=2 CGO_ENABLED=1 go test -race -count=50 -run '^(TestHeld.*\|TestHoldFileReleasesTheServer\|TestParentWatchSeesALiveParent\|TestCloseAbandonsAStuckAgent)$' ./mcpclient/mcptest/ ./acpclient/` | 0 (mcptest 52.9 s) |
| Windows | the Windows laptop | `run-on-host --host <laptop> --with-git -- sh -c "go test -count=50 -run '^(TestHeldServerGivesUpWhenItsParentExits\|TestParentWatchSeesALiveParent\|TestCloseAbandonsAStuckAgent)$' ./mcpclient/mcptest/ ./acpclient/"` | 0 (mcptest 16.5 s: the Windows handle watch saw the parent's exit 50 times) |
| G6 | this macOS machine | `python3 scripts/wallclock_survey.py --check --files <pass 1's 38 files, plus export_test.go and the four mcptest files>` | 0 (45 sites: C 18, F 4, N 6, X 17; no D, no KEEP) |
| pre-add | this macOS machine | `make pre-add-check FILES="<the 7 .go files>"` | 0 (`7 file(s) clean`) |
| vet, lint | this macOS machine | `GOOS=darwin\|linux (CGO_ENABLED=0)\|windows go vet` and `golangci-lint run --config .golangci.yml` on `./acpclient/... ./mcpclient/...` | 0 ×6 (windows lint first 1: errcheck, fixed above) |
| tidy, archtest, self-tests | this macOS machine | `go mod tidy -diff`; `go test ./internal/archtest/...`; `make check-wallclock-scripts` | 0, 0, 0 |

G6's one `re-check` line (`acpserver/minionrun_0076_test.go:261`, X not in a bubble) was there in pass 1's run too (`g6-2.log`).

**Landing (2026-12-28).** Landed on main as `02fbb97`, `3a264b1` and `4e754ae` (cherry-picked from `3617f59`, `b156fe9` and `18a4425`), then `fe3398a`; code review: pass 1 FIX, pass 2 FIX, pass 3 APPROVE. The only conflict was `scripts/wallclock_survey.py`'s `EXTRA` list, in the first pick: P3's main removed the `modeldatarun` and `modeldatatty` entries and P4 removed the `minion_0076_test.go` entry, so a both-sides merge was first kept in error (the survey then failed with `EXTRA missing: acpserver/minion_0076_test.go`), and `fe3398a` removes all three entries, each already resolved by a landed phase. `go vet ./...` exit 0; `go mod tidy -diff` exit 0; G6 over P4's 39 test files exit 0; `go test ./acpclient/... ./mcpclient/mcptest/` exit 0 on this macOS machine. The module-wide G6 still exits 1 until P7 and P8.

**P4 step 12 done (2026-12-28).** The pin is `github.com/maccavelli/acp-go-sdk2 v1.40.0` (`go.mod:15`), and `TestCloseAbandonsAStuckAgent` abandons through `AbandonAgent`. The MADR's R19, R30 and R31 are amended with the record mismatches of pass 3 (the grace is `closeTimeout / 2`, the hook's name, the doc comment, and S6's named give-up reasons).

### P7, pass 1 (2026-12-28)

Stream D, in a scratch clone at `6b85604`, branch `p7`. The shared tree's `git status --porcelain` showed only 0090's drafts and
the 0096 report (` M docs/README.md`, untracked records); no P7 file was in the way. Logs are under the stream's scratch
directory, written `<scratch>` here. The README row is in `<scratch>/readme-row.txt`, not in the clone: the live README is dirty
with another session's edits.

**The pin (step 3.1).** `go get github.com/maccavelli/go-llmprovider-sdk@v1.37.0`, then `go mod tidy`: `go.mod:16` moves from
`v1.35.2` to `v1.37.0`, `go.sum` swaps the two `v1.35.2` lines for the two `v1.37.0` lines, nothing else changes, and `go mod tidy
-diff` exits 0. The bump carries `v1.36.0` (0100, 0103) and `v1.37.0` (0105, and 0102's Phase 1: `chatcompat.DiscoveryEndpointsFromEnv`,
`chatcompat.WithDiscoveryEndpoints`, `wizard.Options.LocalServerEndpoints` and `LLMPROVIDER_DISCOVERY_ENDPOINTS`). No gobble file
uses them. Before any test change, `go test -count=1 ./llm/provider ./internal/cli` on a tree with only the bump: `ok` for both (`llm/provider` 117 s, `internal/cli` 71 s) on the Linux machine, exit 0, `<scratch>/pkgs-bumponly.log`.

**Sites converted (P7 steps 1 to 5; seams S10 and S11).**

1. Step 1 (R1, R25, T1). `list_test.go` `TestListFallsBack`: the listing past its deadline runs in a `synctest` bubble, and its
   time is exact (`took == 300ms`, not `<= 2s`). See notes 1 and 2.
2. Step 2 (R1, R25, T5). `signin_test.go` `TestSignInGrokBrowser`: the paste input blocks on its context only (`waitForCtx`), the
   sign-in runs under `testwait.Context`, and the 4 s bound is gone; the claim kept is that the prompt is read once.
3. Step 3 (R3, R25, T1). `offline_test.go` `TestRetrySettings`: each subtest runs in a bubble, so the `baseDelay` lower bound is a
   property of the SDK's virtual waits.
4. Step 3 (R40, R44, R45, T4). `signinrun_test.go` `TestStartSignInRenewalOutlivesTheListing` and `lateRenewals`, over the two
   seams: S10, `testListOptions` in `llm/provider/list.go`, appended after every option `listWith` builds; S11, `testSessionHook`
   in `llm/provider/signinrun.go`, which `finish` calls with `sess`, when it is not nil, before `checkListing`. Both are unexported,
   nil in production, and set only through `setListOptions` and `setSessionHook` in `export_test.go`, which restore nil in
   `t.Cleanup`. The test: `eventBound` (the `fn` of `catalog.WithListingContext`) returns for its first call an event-ended
   context, whose `Err` is `context.DeadlineExceeded` once the test ends it, and for any later call a plain
   `context.WithCancel(parent)`; the S11 hook gives the session `UseRefreshAttemptContext(context.WithCancel(parent))`. The
   renewal is held on a channel (`heldRenewal`). The sequence is: wait (`testwait.For`) for `fn`'s first call and for the renewal
   to start; end the bound; wait for the listing to call the returned `CancelFunc`; only then release the renewal; wait for the
   sign-in. The rotated and refused assertions are unchanged, and a new one asserts that the renewal's request context has no
   deadline (R45's DP3). `listingBound`, its comment and the `counter` type go. Each subtest takes about 1 s (the device
   code's own 1 s poll interval), not about 12 s.
5. Step 4 (R22). `retry_example_test.go`: the 100 ms wall-time assertion is removed; the exact virtual-time assertions stay.
   0004-PLAN's Phase 3 acceptance criterion (the two lines naming the 100 ms bound) is struck through with a dated note citing R22.
6. Step 5 (R15, T9, hang-guard form). `login_test.go` (`testwait.Until` on the background listing), `sdkcache_test.go` and
   `sessions_test.go:122` (`testwait.For`), `sessions_test.go:132` and `signin_test.go` (the two 5 s sign-in contexts, now
   `testwait.Context`), `stream_test.go` (the round tripper blocks on `w.first` only), and `signinrun_test.go`
   `TestSignInRunKiloKeyVerified`: the `took` bound is gone, the wait is a `testwait.Context`, and the stalled subtest cancels when
   the stalled profile request has arrived (`testIssuer.profileHeld`, `cancelOnceHeld`), not 300 ms later.

**Plants: 16 of 16 caught** (go-shared `plant.py`, copied to an untracked directory of the clone and run on the Linux machine
because this macOS machine's queue was held by another session's run; `<scratch>/plants-p7b.log` and `plants-p7c.log`,
`<scratch>/plants-p7.json`):

| Plant | Row | Break | Caught by |
| :--- | :--- | :--- | :--- |
| P7-L | R1 | no static fallback for a listing past its deadline | `list_test.go:255: hung: {Models:[] Live:false Err:context deadline exceeded ...` |
| P7-R | R3 | the retry's base delay quartered | `offline_test.go:206: took 84.7ms, want at least 200ms` |
| P7-S | R25 | the paste input read twice | `signin_test.go:256: the paste prompt was read 2 times, want once, given up` |
| P7-B | R22 | the back-off ignores its waits | `retry_example_test.go:78: virtual time = 0s, want 14s` |
| P7-DP1 | R40 | `finish` saves without the token wait | `signinrun_test.go:1040: a late renewal gave <nil>, stored Login{...access-1...}, want the rotated pair` |
| P7-DP2 | R44 | the list-option hook not applied in `listWith` | `testwait: the listing's call of the bound's function: the hang deadline came` |
| P7-DP3 | R45 | the session hook not called in `finish` | `signinrun_test.go:1031: the renewal's request carries a deadline: the SDK's attempt bound is in its path` |
| P7-H1 to H9 | R15, R1 | each hang-guard form's event never comes (sessions' issuer, sdkcache's fetch, login's listing, stream's first delta, the three sign-in contexts, the Kilo cancel) | `testwait: <what>: the hang deadline came`; H5 `panic: test timed out after 30s`; H9 `a cancel while the profile stalls: ... want canceled` |

The first plants run (`<scratch>/plants-p7.log`) caught 10 of 16. Six were defects in the plants, not in the code: P7-L failed an
earlier assertion (it skipped the fallback for the refused case too), P7-R failed `maxDelay`'s request count (it dropped both
delays), P7-H2 did not compile, and four hang plants lost the guard's message without `-v` (P4 pass 2, note 4). The second run
(`plants-p7b.log`) re-aimed P7-L and P7-R, added `-v` to the hang plants, and caught 14; P7-H2 (a build error, corrected) and
P7-H9 (its failure is the subtest's own assertion, not the guard) were re-run alone (`plants-p7c.log`) and caught.

**Load plants.** LP1 and LP2 (`scripts/wallclock_plant.py`, 11 tests): the Linux machine 22 of 22 PASS (`<scratch>/lp12-<linux-host>.log`).
`TestSignInRunKiloKeyVerified` is not in that set: each of its four subtests takes about 6 s (the device code's poll interval, as
at the base), so it ran `-race -count=10` instead (G1, below). LP3 (a delay on the far side of each sync point) was not run; the
event-ended sequence of the renewal test and the `profileHeld` cancel are each the only sync point their test has, and plants
P7-DP2 and P7-H9 fail when that sync point never comes.

**Gates.**

| Gate | Host | Command | Exit |
| :--- | :--- | :--- | :--- |
| G1 race | the Linux machine | `run-on-host --host <linux> --race -- env GOMAXPROCS=2 CGO_ENABLED=1 go test -race -count=50 -timeout 55m -run '<11 tests>' ./llm/provider` | 0 (110 s); `TestSignInRunKiloKeyVerified` `-count=10`: 0 |
| G4 | the Linux machine | LP1, LP2, the 16 plants | 22 of 22 PASS; 16 of 16 caught |
| G6 | this macOS machine | `python3 scripts/wallclock_survey.py --check --files <the package's _test.go files>` | 0 (65 sites: C 7, F 2, N 45, X 11); `scripts/test_wallclock_survey.py` 11 of 11 |
| pre-add | this macOS machine | `make pre-add-check FILES="<12 .go files and the survey>"` | 0 (`12 file(s) clean`, after the gocognit fix of note 4) |
| vet | this macOS machine | `GOOS=darwin\|linux (CGO_ENABLED=0)\|windows go vet ./llm/provider` | 0, 0, 0 |
| lint | this macOS machine | `GOOS=darwin\|linux (CGO_ENABLED=0)\|windows golangci-lint run --config .golangci.yml ./llm/provider` | 0, 0, 0 (`0 issues.`) |
| tidy | this macOS machine | `go mod tidy -diff` | 0 |
| archtest | this macOS machine | `go test -count=1 ./internal/archtest/...` | 0 |
| packages | the Linux machine | `go test -count=1 -timeout 25m ./llm/... ./internal/cli/... ./internal/testwait/... ./internal/archtest/...` | 0 (`llm/...`, `internal/cli/...`, `internal/testwait`, `internal/archtest`; `<scratch>/pkgs-final.log`); `./llm/provider` alone on this macOS machine: 0 (95 s) |

G2 (the macOS race run), G3 (Windows-native) and G5 (the full-module suites, `make race`, `make preflight`) were not run: the
program rule of 2026-12-20 keeps them for the pre-push host run, and the pin bump is why that run matters for this phase.

**Notes (no decision changed; for the coordinator's review).**

1. A bubble that lists through the SDK shares the SDK's process-wide listing cache unless it gives its own. The first form of
   step 1 did, and a repeat run (`-count=3`, with `TestStoredLoginNamedForRefresh`) died with `fatal error: sync: WaitGroup.Add
   called from inside and outside synctest bubble`, on this macOS machine and on the Linux machine under `-race`. The bubble now
   makes its own `Cache`, closed inside the bubble after the hung fetch is released. Any later test that lists inside a bubble
   must do the same (a follow-up for P8's developing guide, pattern T1).
2. The SDK's listing fetch outlives a listing that timed out, under its own 10 s bound, and a bubble cannot end while it is
   blocked. `canned` gains a `release` channel, nil unless a test sets it; the step-1 bubble closes it at its end. Nothing else
   uses it.
3. Step 3.1 asks for the package runs against the pin "before the test changes": done on a clone holding only `go.mod` and
   `go.sum` (`ok` for both (`llm/provider` 117 s, `internal/cli` 71 s) on the Linux machine, exit 0, `<scratch>/pkgs-bumponly.log`).
4. `TestSignInRunKiloKeyVerified` first failed pre-add (gocognit 52 of 50) after the cancel watcher went in; the watcher is
   `cancelOnceHeld`, outside the test. `TestStreamIsLive`'s `early` flag is now true whenever the stream completes; the claim
   "delivered live" is proved by the test not hanging, and the flag is kept for the failure message.
5. `export_test.go`'s file comment said it exposed two names for the external test package alone; it now says the two hook helpers
   are for in-package tests (R44, R45).
6. The G1 command's plants and LP runs used an untracked directory (`.p7/`) of the clone for go-shared's `plant.py`, so that
   `run-on-host` carried it to the Linux machine; it is removed before the commit.

### P7, pass 2 (2026-12-28)

Closes the code review of `e250ba8`, in the same scratch clone, branch `p7`.

1. **Race repeat (Important).** `TestSignInRunKiloKeyVerified` gained the `cancelOnceHeld` goroutine and had run only `-race
   -count=10`. Now run as a gate on the Linux machine: `run-on-host --host <linux> --race --with-git -- env GOMAXPROCS=2 go test
   -race -count=50 -timeout 55m -run '^TestSignInRunKiloKeyVerified$' ./llm/provider`: exit 0, `ok ... 1204.003s`.
2. **Stale line (Minor).** `0004-PLAN-go-module-architecture.md`, Phase 3 step 3 (the line that said the example "asserts the
   virtual delays and a wall time under 100 ms"), now carries the same struck-through, dated note as the acceptance criteria,
   citing R22.
3. **Classification (OPEN, not decided here).** The stalled Kilo subtest cancels once the profile request is held
   (`cancelOnceHeld`), but the SDK checks the key under its own real 10 s `verifyLimit`. The cancel wins unless a goroutine
   stalls over 10 s. It does not fit class C as R7 defines it ("a hang guard, a poll interval, or a fixed-outcome deadline ...
   the outcome does not depend on time"): the bound is not a hang guard or a poll, and if it fires first the subtest's outcome
   changes (a verification that cannot say, not a cancel), so the outcome does depend on time. It is also not a survey site, as
   the 10 s bound is in the SDK, so no survey entry is added. The owner decides; the options go to the coordinator.

Gates: `scripts/test_wallclock_survey.py` 11 of 11; `wallclock_survey.py --check --files llm/provider/*_test.go` exit 0 (the
whole-module `--check` exits 1 on other packages' sites that later phases own, as at `e250ba8`).

### P7, pass 3 (2026-12-30)

Closes pass 2's open item 3 (the stalled Kilo subtest), in the same scratch clone, branch `p7`, on base `6b85604`, which is
still the head of main, so no rebase. Logs are under the stream's scratch directory, written `<scratch>`.

**The pin.** `go get github.com/maccavelli/go-llmprovider-sdk@v1.38.0 github.com/maccavelli/go-llmprovider-sdk/authcontract@v0.1.1`,
then `go mod tidy`: the two `go.mod` lines and their `go.sum` lines change, nothing else. `v1.38.0` carries 0102 and 0107.
Before any test change, `make test` on a copy holding only the bump: exit 0, 47 `ok` packages (`<scratch>/test-bumponly.log`),
so none of `v1.38.0`'s behaviour changes (the Kilo key refusals) changes a gobble test's result.

**The seam (MADR R46, S12).** The owner's ruling of 2026-12-29 on pass 2's item 3, "SDK seam to inject the timer", released as
go-llmprovider-sdk `0107-MADR-injectable-kilo-verify-bound.md`: `signin.WithVerifyContext` and `auth.WithRequestContext`.
gobble's side is `testVerifyOptions` in `llm/provider/signinrun.go`, nil in production, which `checkListing` appends after
`o.sdkOptions()` in its `signin.VerifyKilo` call, set only through `setVerifyOptions` in `export_test.go`. The stalled subtest
passes both options, each returning `context.WithCancel(parent)`, and asserts that its profile request carries no deadline.
The test's transport moved into `kiloKeyCheck` to keep the test under the gocognit limit.

**Red first.** With the hook declared but not applied: exit 1, `signinrun_test.go:1327: the stalled profile request carries a
deadline: a real clock is in the check's path` (`<scratch>/red.log`). With the hook applied: the four subtests pass.

**Plants: 19 of 19 caught** (`<scratch>/gate2-plants.log`): pass 1's 16, plus P7-DP4 (the hook not applied), P7-DP5a (no
`auth.WithRequestContext`) and P7-DP5b (no `signin.WithVerifyContext`), each failing the no-deadline assertion. P7-H9 (the
stalled request's arrival never signalled) was first not caught by its old wanted text: the SDK's 10 s bound used to end that
read and the subtest's assertion named it. With no clock in the path the hang guard names it (`testwait: the Kilo key check:
the hang deadline came`), so the plant's wanted text now says that. No test assertion changed for it.

**Gates, on this macOS machine, on the final code.**

| Gate | Command | Exit |
| :--- | :--- | :--- |
| race repeat | `run-heavy -- env CGO_ENABLED=1 GOMAXPROCS=2 go test -race -count=50 -timeout 55m -run '^TestSignInRunKiloKeyVerified$' ./llm/provider` | 0 (1205.657 s) |
| plants | `run-heavy -- python3 <go-shared>/scripts/plant.py ...` | 0 |
| preflight | `run-heavy -- make preflight` | 0 |
| survey | `python3 scripts/wallclock_survey.py --check --files llm/provider/*_test.go` | 0 |
| tidy | `go mod tidy -diff` | 0 |

A first round on the code before the helper failed pre-add and preflight on gocognit 55 of 50 in this test; the helper
fixed it and every gate above was run again. The module tests on the final tree (`make test`), `check-records` and
`markdownlint` run after this entry, and the commit is made only if they pass. The hosts' suite run stays with the pre-push
step (Verification).

**Open for the coordinator.** `docs/README.md`'s 0095 rows are not edited here, as in pass 1 (the live file is dirty with
another session's edits): they still say "v0.14.0 re-tagged" and should say the `v0.15.0` release (R35).

### P8, pass 1 (2026-12-31)

In the same scratch clone, branch `p7`, on P7 pass 3's `2637f7d` (main still `6b85604`, so no rebase). The owner's ruling on
P7's code review, quoted exactly, "Pin it in P8 (Recommended)", adds MADR R47 and P8 step 5 before any code. Logs are under
the pass's scratch directory, written `<scratch>`.

**Re-ground at `2637f7d`.**

* Step 1, the S5 site: landed. `go.mod:15` is acp-go-sdk2 `v1.40.0`, and `TestCloseAbandonsAStuckAgent` calls
  `acpclient.AbandonAgent` and asserts `agentproc.ErrAbandoned` (`acpclient/close_test.go:122-125`); the survey shows no
  D site anywhere.
* Step 1, the whole-module survey (`scripts/wallclock_survey.py --check`, `<scratch>/survey-base.log`): exit 1, 306
  sites, no A, D or B-risk, two B-ok: `internal/cli/acp_test.go:60`, assigned to P8 at P3's landing, and
  `internal/proctree/ladder_0087_unix_test.go:34`, which no phase holds (see "Open"). The three "X not in a bubble"
  re-check lines are each inside a bubble that a helper opens: `consoleBubble` (`consolein_test.go:65-68`, for `:274` and
  `:315`) and `TestMinionFallback_0076`'s `synctest.Test` (`minionrun_0076_test.go:271`, for the stepper's `:261`).
* Step 1, other streams' tests: `git log 533a3f1..2637f7d` (P0's commit to now) holds only this sweep's commits, so no
  other stream added a test to send back.
* Steps 2 and 3 as written, plus P4's note 7 (`docs/architecture.md`'s acptest row) and P7's note 1 (a bubble that lists
  through the SDK owns its cache) for the guide.

**Built.**

1. Step 1. `internal/cli/acp_test.go` `TestACPLoginOffersMenu`: the 15 s `context.WithTimeout` is `testwait.Context` (R6,
   T9); the survey's entry for it is removed. Whole module after: 305 sites, one B-ok, the `ladder_0087` site.
2. Step 2. `docs/guides/developing.md` gains "Tests and time": the patterns T1 to T9, the hang guard outside and inside a
   bubble, the `-v` advice for a hung test, the survey, the plant harness and the two Makefile targets, with a pointer to
   the MADR. `docs/architecture.md`'s acptest row now names the hang guard.
3. Step 3. `docs/README.md`'s 0095 rows are updated to the `v0.15.0` truth (P7 pass 3's open item): the 2026-12-30
   amendment, R46 and R47 in the MADR row; P7 and P8 in the PLAN row. P8 step 1's "before the re-tag" is struck with a
   dated correction. This PLAN stays `in-progress`: P8 does not close (see "Open").
4. Step 5 (R47). `TestSignInRunKiloKeyVerified` gains "headers fail": `failProfileHeaders` makes `Options.Headers` fail
   for the profile request alone, which `markedProfile` (the subtest's `auth.WithRequestContext`, no clock) marks, and
   gives `signin.WithVerifyContext(cancelOnly)` too, so no real bound is in the path; `wantHeadersRefused` asserts the
   resolver ran and the run failed with `ErrInvalidRequest` and `errHeaders`, with no key; the case's shared check that
   nothing was stored also holds. `checkListing`'s comment names the case; no product behaviour changes.
   **Red first:** on scratch clones, DP6 (`headerTransport` returns the error unmarked) and DP7 (`checkListing` lets a
   `*url.Error` from `VerifyKilo` pass), each restoring `v1.37.0`'s "cannot say": `signinrun_test.go: a header that
   cannot be resolved for the profile (resolver failed: true): {Key:kilo-token-0123456789 Yields:device_key}, <nil>; want
   the sign-in refused ...`, so the sign-in passed with the key (`<scratch>/plants-p8.log`). On the real tree, the five
   subtests pass (`<scratch>/green-kilo.log`).

**Plants: 3 of 3 caught** on the final code (`<scratch>/plants-p8-final.log`, go-shared `plant.py`, this macOS machine):
P8-DP6 and P8-DP7 (R47) as above; P8-H10 (R6), the consent's answer never given in `TestACPLoginOffersMenu`:
`testwait: acp --login openai's menu, browser question and consent: the hang deadline came; every goroutine's stack:`.
The specs are in `<scratch>/plants-p8.json`; gobble has no committed plants file, so P7's and P8's specs stay in prose
(a follow-up).

**Gates.**

| Gate | Host | Command | Exit |
| :--- | :--- | :--- | :--- |
| G1 race | the Linux machine | `run-on-host --need linux --no-wsl --race -- env GOMAXPROCS=2 CGO_ENABLED=1 go test -race -count=50 -timeout 55m -run '^(TestSignInRunKiloKeyVerified\|TestACPLoginOffersMenu)$' ./llm/provider ./internal/cli` | 0 (`llm/provider` 1504.5 s, `internal/cli` 4.1 s) |
| G4 LP1, LP2 | the Linux machine | `scripts/wallclock_plant.py ./internal/cli:TestACPLoginOffersMenu ./llm/provider:TestSignInRunKiloKeyVerified/headers_fail` | 0, 4 of 4 PASS |
| G4 plants | this macOS machine | the three above | 3 of 3 caught |
| module | the Windows laptop (`--need any`) | `run-on-host -- make test` | 0, 47 `ok` packages |
| G6 | this macOS machine | `wallclock_survey.py --check --files llm/provider/signinrun_test.go internal/cli/acp_test.go`; `scripts/test_wallclock_survey.py` | 0; 0 |
| G6 module | this macOS machine | `wallclock_survey.py --check` | 1: the `ladder_0087` site only |
| pre-add | this macOS machine | `make pre-add-check FILES="<the three .go files and the survey>"` | 0, after a gocognit fix (51 of 50 in the test; the assertion moved to `wantHeadersRefused`) |
| vet, lint | this macOS machine | `GOOS=linux (CGO_ENABLED=0)\|windows` `go vet` and `golangci-lint run` on `./llm/provider ./internal/cli` | 0, 0, 0, 0 |
| tidy | this macOS machine | `go mod tidy -diff` | 0 |
| preflight | this macOS machine | `run-heavy -- make preflight` | 0 (`preflight passed`, 49 s; `check-records` and `markdownlint` run again on the staged set before the commit) |

Step 4, `make check-wallclock-plant`, is not run in this pass: P8 does not close here, and no file of the plant harness
changed; it runs with the closing pass, before the push (Verification). The full host run is likewise for the closing
pass, once its review approves.

**Open.**

1. **`internal/proctree/ladder_0087_unix_test.go:34`, B-ok, unowned.** The "termline" child helper (`init`, `:23-37`)
   exits 3 if no SIGTERM comes within 30 s of real time; `TestLadderContinuesStoppedMember_0087` reads its line with no
   guard (`:215`), so that bound is the parent's hang guard. It dates from `5cc4f77` (2026-12-16, before P0), sits in P6's
   package but in no phase's file list, and P6's G6 ran on its own files only. The child cannot call `internal/testwait`,
   so R6's form does not fit as written; whether to convert it (the child waits for SIGTERM alone, the parent's read
   under `testwait`), or to class it C beside the sibling child's 30 s cap (`ladder_0087_linux_test.go`, `zmain`, C), is
   for the owner. P8 step 1 cannot pass until it is decided. *(Decided 2026-12-31: "Convert it (Recommended)"; see
   P8, pass 2.)*
2. `0089-PLAN-minions-as-in-process-tasks-projected-over-acp.md:1393` still says "before the v0.14.0 re-tag"; it is
   another stream's record and is not edited here. *(Corrected 2026-12-31 by a dated note there; see P8, pass 2.)*

### P8, pass 2 (2026-12-31)

The closing pass, in the same scratch clone, branch `p7`, on P8 pass 1's `e642144`. The owner's ruling on pass 1's open
item 1, quoted exactly: "Convert it (Recommended)". The "termline" child waits for SIGTERM with no timer, or exits when its
stdin closes, so it can never outlive the test; the parent's read goes under the hang guard; no wall clock decides the
test. The site joins P8 step 1 (dated note there). Logs are under the pass's scratch directory, written `<scratch>`.

**Built.**

1. Step 1, the `ladder_0087` site (R6, T9). The "termline" helper (`init`) has no timer: it starts a goroutine that reads
   its stdin to the end, says "ready", and then on SIGTERM writes "term" and exits 0, or on its stdin's close exits 3.
   `startTermLine` gives it a stdin pipe and closes that in `t.Cleanup`; the test binary's own exit closes it too, so the
   helper cannot outlive its test. Both reads of its output, "ready" in `startTermLine` and the SIGTERM line in
   `TestLadderContinuesStoppedMember_0087`, go through `readLine`, which reads in a goroutine and waits with
   `testwait.For`, naming the wait. The test's R62 assertions are unchanged. The survey's entry for the site is removed.
   A probe on the built test binary (`<scratch>/probe-eof.log`): the helper said "ready" and exited 3, 0.002 s after its
   stdin closed.
2. Step 5's record follow-up (pass 1, "Open" 2): `0089-PLAN-minions-as-in-process-tasks-projected-over-acp.md`'s R38 note
   now says the `v0.15.0` release in place of the v0.14.0 re-tag, by a dated correction citing R35's amendment.
3. Step 3: `docs/README.md`'s 0095 PLAN row leads with this pass. The PLAN stays `in-progress` until this pass's review
   approves and the pre-push host run passes; then step 3 moves it to `complete`.

**Red first and plants: 6 of 6 caught** (`<scratch>/plants-p8p2.log`, go-shared `plant.py` `6597b8c`, this macOS
machine; specs in `<scratch>/plants-p8p2.json`), pass 1's three and three new:

* P8-H11 (R6): the helper ignores SIGTERM and its stdin's close and never exits: `ladder_0087_unix_test.go:250: testwait:
  the stopped member's SIGTERM line: the hang deadline came; every goroutine's stack:` (`-timeout 30s`; the plant's
  edit is one line shorter, so the call at `:251` is reported at `:250`).
* P8-L1 (0087 R62): the ladder sends no SIGCONT, so the stopped member never runs its handler: the same hang guard names
  the same wait. Before this pass the helper's 30 s timer could not have fired here either, since a stopped process runs
  no timer: such a break hung to go test's `-timeout` (read from the code, not run).
* P8-L2 (0087 R62): the ladder sends SIGKILL before SIGTERM: `[R62] the stopped member's SIGTERM handler wrote "", EOF`.
* P8-DP6, P8-DP7 (R47) and P8-H10 (R6) as in pass 1.

No helper process was left after the plant run (`pgrep -fl proctree.test`: none).

**Gates.**

| Gate | Host | Command | Exit |
| :--- | :--- | :--- | :--- |
| G6 module | this macOS machine | `wallclock_survey.py --check` | 0: 304 sites, no A, D, B-risk, B-ok or UNREVIEWED; C 72, F 7, N 75, I 4, P 44, X 102 |
| G6 file | this macOS machine | `wallclock_survey.py --check --files internal/proctree/ladder_0087_unix_test.go`; `scripts/test_wallclock_survey.py` | 0 (C 3); 0 (11 of 11) |
| G1 race | the Linux machine | `run-on-host --need linux --no-wsl --race -- env GOMAXPROCS=2 CGO_ENABLED=1 go test -race -count=50 -timeout 55m ./internal/proctree` | 0 (19.2 s) |
| G4 LP1, LP2 | the Linux machine | `scripts/wallclock_plant.py ./internal/proctree:TestLadderContinuesStoppedMember_0087` | 0, 2 of 2 PASS |
| step 4 | this macOS machine | `run-heavy -- make check-wallclock-plant` | 0, 4 of 4 PASS (`<scratch>/gate-plant-selftest.log`) |
| pre-add | this macOS machine | `make pre-add-check FILES="internal/proctree/ladder_0087_unix_test.go scripts/wallclock_survey.py"` | 0 |
| vet, lint | this macOS machine | `go vet` (darwin, linux, windows) and `golangci-lint run` (linux, windows) on `./internal/proctree` | 0 each |
| tidy | this macOS machine | `go mod tidy -diff` | 0 |

`check-records` and `markdownlint` run on the staged set before the commit. The full host run is the coordinator's,
after this pass's review.

**Exit.** P8's steps 1, 2, 4 and 5 are met, and step 3 save the move to `complete`, which waits for review and the
pre-push host run. No item is open from this pass.

### P8, pass 3 (2026-12-31)

The finishing step before the `v0.15.0` push, in the same scratch clone, branch `p7`, on P8 pass 2's `993d8fc`, after
P8's code review (APPROVE) named one blocker and three follow-ups. The owner's rulings, quoted exactly: "Fixup +
non-interactive autosquash (Recommended)" for the blocker, and "Fix in the same finishing step (Recommended)" for F1 to
F3, so this is P8's third pass. Logs are under the pass's scratch directory, written `<scratch>`.

**The blocker: an identifier in an unpushed commit.** P7 pass 1's load-plants line (now `:1898`) named a log file after
the Linux host, added by the unpushed `e250ba8`. A `git commit --fixup=e250ba8 --no-edit` (the commit hook kept the
`fixup!` subject) replaced it with `<scratch>/lp12-<linux-host>.log`, and `git rebase --autosquash 6b85604` (git
2.56.1, which applies `--autosquash` without `-i`; tried first on a throwaway clone) folded it in, over the unpushed
range only. The tree after it differs from `993d8fc`'s in that one line. `git log -S` over `6b85604..HEAD` finds no
commit that adds the name. New SHAs: `e250ba8` to `b08b43d`, `da02c70` to `37efd31`, `2637f7d` to `5f249d3`, `e642144`
to `962e348`, `993d8fc` to `cd3df96`. Lines `:129` and `:1406` name the same host, but come from the pushed `533a3f1`
and `0ccc5c5`: reported, not rewritten.

**Built, each red first** (red runs on a clone of the tree before the fixes, through go-shared `plant.py` `6597b8c`,
this macOS machine; `<scratch>/red-prefix.log`, with the planted tests' own output in `<scratch>/red-h12.log` and
`<scratch>/red-dp9.log`):

1. F1 (R6, T9). `TestLadderContinuesStoppedMember_0087` waits for the ladder's `End` under the hang guard,
   `testwait.For(t, "the ladder's End", ended)`, in place of a bare receive. Plant P8-H12, `End` never returns (the
   ladder blocks after its reap): before the fix, `panic: test timed out after 30s`, go test's own timeout naming no wait;
   after it, `testwait: the ladder's End: the hang deadline came`.
2. F2 (R47). Plant P8-DP8, `headerTransport` returns `ErrInvalidRequest` without the resolver's error: caught before any
   change, `a header that cannot be resolved for the profile (resolver failed: true): {Key: Yields:}, kilo sign-in failed
   (invalid_request)`, so `wantHeadersRefused`'s `errors.Is(err, errHeaders)` is now seen to bite. No code change.
3. F3 (R47). `failProfileHeaders` falls back, when the options it wraps set no resolver, to one that fails the test
   naming `errNoResolver` (`t.Error`) and returns it, for any unmarked request. A first form only returned the error,
   and the plant was not caught: the SDK's sign-in error prints `kilo sign-in failed (invalid_request)`, not its cause,
   so the failure named nothing (`<scratch>/plants-all.log`); the `t.Error` was added and the plant then caught
   (`<scratch>/plants-dp9.log`). The review's premise was narrower than written:
   `TestSignInRunKiloKeyVerified` sets `o.Headers` for every case before the helper runs, so `resolve` is not nil there; the
   fallback guards a caller that sets none. Plant P8-DP9, the case's resolver removed and the profile request left
   unmarked: before the fix, `panic: runtime error: invalid memory address or nil pointer dereference` at
   `signinrun_test.go:1294`, the test binary crashed; after it, `signinrun_test.go:1297: failProfileHeaders: an
   unmarked request reached a header resolver the options did not set`.

**Plants: 28 of 28 caught** on the final code (`<scratch>/plants-final.log`, go-shared `plant.py` `6597b8c`, this
macOS machine): P7 pass 3's 19, P8 pass 2's 6 and this pass's 3 (P8-H12, P8-DP8, P8-DP9), specs in
`<scratch>/plants-all.json`.

**Commit gates.**

| Gate | Host | Command | Exit |
| :--- | :--- | :--- | :--- |
| G1 race | the Linux machine | `run-on-host --need linux --host <linux> --race -- env GOMAXPROCS=2 CGO_ENABLED=1 go test -race -count=50 -timeout 55m -run '^TestLadderContinuesStoppedMember_0087$' ./internal/proctree` | 0 |
| G4 LP1, LP2 | the Linux machine | `scripts/wallclock_plant.py ./internal/proctree:TestLadderContinuesStoppedMember_0087` | 0, 2 of 2 PASS |
| G6 module | this macOS machine | `wallclock_survey.py --check` | 0: 304 sites, no A, D, B-risk, B-ok or UNREVIEWED |
| G6 files | this macOS machine | `wallclock_survey.py --check --files <the two test files>`; `scripts/test_wallclock_survey.py` | 0; 0 |
| pre-add | this macOS machine | `make pre-add-check FILES="internal/proctree/ladder_0087_unix_test.go llm/provider/signinrun_test.go"` | 0 |
| vet, lint | this macOS machine | `go vet` (darwin, linux, windows) and `golangci-lint run` (linux, windows) on `./internal/proctree ./llm/provider` | 0 each |
| tidy | this macOS machine | `go mod tidy -diff` | 0 |

The F3 change adds no goroutine or timer, so its race run is the full host run's `make race`. `check-records` and
`markdownlint` run on the staged set before the commit. The full host run follows the commit (Verification).

**Full host run on `1e1e883` (paused 2026-12-31 on the owner's word, "gracefully pause all work as tasks complete").**

| Leg | Host | Command | Exit |
| :--- | :--- | :--- | :--- |
| Linux test | the Linux machine | `run-on-host --need linux --host <linux> -- make test` | 0, 47 `ok`, none cached (`<scratch>/gate-full-linux-test.log`) |
| Linux race | the Linux machine | `run-on-host --need linux --host <linux> --race -- make race` | 0, 47 `ok`, none cached (`<scratch>/gate-full-linux-race.log`) |
| Windows test | the Windows laptop | `run-on-host --need windows --host <laptop> -- make test` | 0, 47 `ok`, none cached (`<scratch>/gate-full-windows-test.log`) |
| macOS preflight | this macOS machine | `run-heavy -- make preflight` | 0, `preflight passed` (`<scratch>/gate-full-mac-preflight.log`) |
| macOS test | this macOS machine | `run-heavy -- make test` | 0, 47 `ok`, but 41 served from the test cache (`<scratch>/gate-full-mac-test.log`), so not the `-count=1` run Verification asks for |
| macOS test, `-count=1` | this macOS machine | `run-heavy -- env GOFLAGS=-count=1 make test` | not started: stopped while queued, at the pause |
| macOS race, `-count=1` | this macOS machine | `run-heavy -- env GOFLAGS=-count=1 make race` | not started |

The PLAN stays `in-progress`: Verification's macOS `go test -count=1 ./...` and `make race` have not run. To resume, run
the two macOS legs above, one after the other, on this branch's head; if both exit 0, move this PLAN to `complete` with
its README row, in a gated docs commit, before the `v0.15.0` push.

**Full host run resumed and finished (2026-12-31), on `b0e0ecc`** (`1e1e883` plus the records-only commit that recorded
the pause).

| Leg | Host | Command | Exit |
| :--- | :--- | :--- | :--- |
| macOS test, `-count=1` | this macOS machine | `run-heavy -- env GOFLAGS=-count=1 make test` | 0, 47 `ok`, none cached (`<scratch>/gate-final-mac-test.log`) |
| macOS race, `-count=1` | this macOS machine | `run-heavy -- env GOFLAGS=-count=1 make race` | 0, 47 `ok`, none cached (`<scratch>/gate-final-mac-race.log`) |

Verification's host legs have passed, so the PLAN is `complete`. Nothing is pushed or tagged by this pass.

### History rewrite before the push (2026-12-31)

The pre-push disclosure guard refused the outgoing commits for a host name in this PLAN's parallel-streams table, and
P8 pass 3's statement that the two lines it names came from already pushed commits was wrong: neither commit had been
pushed. On the owner's ruling, quoted exactly, "Fixup + autosquash, keep their work (Recommended)", the names on those
lines and on the Windows row beside the second were replaced by roles with two fixups and a non-interactive
`git rebase --autosquash` over the unpushed range. The tree differs from the one before it in those three lines only.

SHAs cited above and in `docs/README.md` map as follows, old to new:

| Old | New | Old | New | Old | New |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `533a3f1` | `83edf2b` | `0ccc5c5` | `94870d8` | `b08b43d` | `ae0a08e` |
| `7fa4b6c` | `422cfae` | `f4ab2bf` | `ad0d2cc` | `37efd31` | `b676ef7` |
| `2df92e1` | `53949e8` | `d0553df` | `acfb5df` | `5f249d3` | `d8b3a2a` |
| `20fbd08` | `bb8adf3` | `02fbb97` | `732c882` | `962e348` | `99bdd5c` |
| `b099657` | `ed2ac5f` | `3a264b1` | `89f0679` | `cd3df96` | `c1f8f1d` |
| `55b2bbd` | `a70c9d5` | `4e754ae` | `b0f614c` | `1e1e883` | `aa55068` |
| `70bf48e` | `641a68b` | `fe3398a` | `a99a7cb` | `b0e0ecc` | `f747793` |
| | | `6b85604` | `f25495a` | `2e38d00` | `ee860f7` |

`7c01f21` is unchanged.
