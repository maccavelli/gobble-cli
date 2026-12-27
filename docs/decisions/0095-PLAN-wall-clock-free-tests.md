---
status: proposed
date: 2026-12-26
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
  stamp-order seam, R4) in internal/cli.
* The `hangGuard` helper (T9, R5, R41) in `internal/testwait`, which P0 creates, its self-test, and archtest rule 16 (only acptest,
  mcptest and `_test.go` files import it).
* The pin bumps of acp-go-sdk2 (P4) and go-llmprovider-sdk (P7) in `go.mod` and `go.sum`, once each release exists.
* Two new scripts, `scripts/wallclock_survey.py` and `scripts/wallclock_plant.py`, with their self-tests, and a Makefile target
  that runs those self-tests from `make preflight`.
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

* **Where it builds.** Git worktrees are not used (program rule). A phase builds in one of two ways. Either it builds in the main
  working tree, sequenced against the other streams (0089 P6, 0090): P0 lists each stream's uncommitted files, and a pass starts
  only when none of them is in the phase's file list. Or it builds in a scratch clone (`git clone`, based on origin/main at or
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
* **Exit criterion.** Every phase exits when there is no blocker, every row the phase owns has its test, every LP passes and every
  DP is caught, and G1 to G6 are green. The execution record keeps each command's exit code and the path of its log.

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
7. Record the cross-repository dependencies: the acp-go-sdk2 MADR and PLAN for S5 (R19) and the go-llmprovider-sdk MADR and PLAN
   for S9 (R40), each number to be assigned and written separately, and each release. Only P4 step 12 and P7 step 3's
   `lateRenewals` site depend on them. P0 records their status, and does not build them.

Files: `scripts/wallclock_survey.py`, `scripts/wallclock_plant.py`, `internal/testwait`, `internal/archtest/check.go` (rule 16) with its test, their fixtures under `scripts/testdata/wallclock/`, and the
`check-wallclock-scripts` self-test target in the Makefile, run by `make preflight`.

Exit: the survey reproduces, or every delta is recorded; both scripts have been seen failing on a broken input; every cited line
matches; the stream check is recorded; the `hangGuard` helper and rule 16 have been seen failing on a broken input.

### P1. term, editor and view (M: A 10, D 11, B-risk 10)

1. `internal/cli/term/resize_test.go`: R16. Show the red at the base under LP3, then convert.
2. `internal/cli/term/consolein_test.go`: R17. Run the console stub helpers (`waitStarted`, `give`, `result`) inside the bubble.
   Their 2 s and 3 s bounds take the hang-guard form (R15).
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
12. S5 (R19, R30), after the acp-go-sdk2 release that carries the abandon-bound seam (its own MADR and PLAN; placeholder: the
    acp-go-sdk2 record, number to be assigned, written separately): bump gobble's pin to that release (`go get`, then `go mod tidy`
    leaves `go.mod` and `go.sum` changed only by the pin). Then set the bound to an hour in `TestCloseAbandonsAStuckAgent` (T2),
    so the abandon path returns when the stuck agent is dropped, and the wrong path hangs and `-timeout` names it. If the release
    is not out when the other P4 steps are done, P4 lands without this step, and step 12 lands as its own commit later; P8 does not
    close until it has landed.

Shared with 0089 P6: `acpserver/minion_0076_test.go`, `minionask_0076_test.go`, `minionrun_0076_test.go`, `settings_test.go` and
`minionbg_0076_test.go` (R34).

| Row | Tests | Plants |
| :--- | :--- | :--- |
| R23 | `TestCloseWaitsForTurn`, `linkClosedAgentClosed`, `linkClosedTurnEndedBeforeLog`, `linkClosedTurnNotReleased`, `TestTitleRace` | DP: close waits for the full `closeWait`, so it hangs and `-timeout` names it |
| R2 | `TestAuthenticateShownStepAcknowledged`, `questionOneAtATime`, `rollUpCancelWaits`, `TestBlockedUpdatesArriveInOrder` | DP: the gate let through early |
| R1 | `Stream` (the slow-stop fake), `TestCloseWaitsForHandlers`, `questionLateAlways`, `TestModelDataRefreshCost_0072` (acpserver), `otherWriter` | each row's DP |
| R3, R25 | `Run` (`minionrun_0076_test.go:262`), `TestMinionProgressAfterEnd_0076`, `TestCleanupWaitsForHandlers`, `TestCloseBoundedWhenAHandlerHangs` | DP: a progress update after the end; DP: the close timeout ignored |
| R31, R13 | `TestStartupWait`, `TestSessionSettingsApplied`, `TestNoticesWhenOffered`, `TestNoNoticeWithoutTheCapability`, `TestNoticesAreNotReplayed` | DP: the hold released before the first prompt |
| R19, R30 | `TestCloseAbandonsAStuckAgent` (step 12) | DP: the abandon never happens, so the test hangs and `-timeout` names it |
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
   only by the pin), set the bound to an hour (T2), and the wrong path hangs and `-timeout` names it. Until then this one site
   stays as it is; P7 lands without it if the release is not out, the site lands as its own commit later, and P8 does not close
   until it has landed.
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
| R40 | `TestStartSignInRenewalOutlivesTheListing` (`lateRenewals`; step 3, after the SDK release) | DP: the renewal bound ignored, so the test hangs and `-timeout` names it |
| R39 | every T1 test, through P0's survey | DP: a socket planted in a T1 test is flagged |
| R22 | `TestRetryBackoffInVirtualTime` | DP: the back-off ignores its waits, so the exact virtual-time assertion fails |
| R15 | the helpers' callers | the helper's DP |

### P8. Close-out (S)

1. Run `scripts/wallclock_survey.py` over the whole module at the final base. No A or D site remains, and no B-risk or B-ok site
   remains. Each remaining class matches its row. Tests other streams added since P0 (R38) are listed and sent back to those
   streams before the re-tag, and the survey flags none in this sweep's own files. The S5 site (P4 step 12) has landed, so the survey shows no D site in `acpclient/close_test.go`.
2. Add the patterns T1 to T9 to `docs/guides/developing.md`, with a pointer to the MADR.
3. Update the README rows. Move this PLAN to `complete`, and the MADR stays `accepted`.

## Verification

* For each phase: G1 to G6 green; every row the phase owns has its tests and plants as mapped above; the execution record keeps
  each command, its exit code, and its log path.
* Before the push that precedes the re-tag (R35): `go test -count=1 ./...` on the Linux, macOS and native Windows hosts, and
  `make race` on Linux and macOS, once, through `run-on-host`. `go mod tidy` leaves `go.mod` and `go.sum` unchanged.
* The MADR's Confirmation holds for every converted test: it passes LP1 to LP3 and fails on its DP.

## Rollout and Rollback

* **Rollout.** Each phase lands as its own commit on main, in the order P0 to P8, with P4 after 0089 P6. A phase may land before
  the one numbered ahead of it only if both are outside P4 and its file list is disjoint. The v0.14.0 re-tag follows R35: after P0 to P8, with 0089 P6 committed and the S5 and S9 releases and pin bumps landed.
  The tag needs the owner's word in that turn, and macOS CI must be green on the tagged commit.
* **Rollback.** Each phase is test code. Four phases (P2, P3, P4 and P5) also add one or two seams, each of which behaves in
  production exactly as today (R33).
  Reverting a phase's commit restores that phase's previous tests and nothing else. No user-visible behaviour, no setting and no
  exported API moves, so a rollback needs no migration and no release note.

## Execution record

Not started.
