---
status: accepted
date: 2026-12-26
decision-makers: repository owner
consulted: "gobble at `e9777de` (origin/main; the local main was at `3dd4c72`, two commits behind, with 0089 P6's uncommitted files); CI run 52000185445's failed `validate (macos-15)` `make race` log; a read-only survey of every wall-clock site in the test code, run on 2026-12-26 and re-run at `e9777de` for this record"
informed: none
---
<!-- markdownlint-disable MD013 MD024 MD033 MD036 MD060 -->

# Make gobble's tests wall-clock-free: no window of real time decides a test

Associated PLAN: [0095-PLAN-wall-clock-free-tests.md](0095-PLAN-wall-clock-free-tests.md)

*(2026-12-26: accepted. The owner's ruling, quoted exactly with its label: **"Sweep all wall-clock tests first"**. It answered the
question whether to re-tag v0.14.0 after the macOS CI failure of `TestPollSizeNotices`. The sweep finds and fixes every gobble test
whose pass or fail depends on a window of real time, and it lands before v0.14.0 is re-tagged. The program rule: no wall-clock
deadline may decide a test. A `go test -timeout` used only as a hang guard is allowed. The six rows that were open, O1 to O6, are
decided by the owner's rulings of 2026-12-26 (see "Owner rulings" below). The missing-case review has run and the owner ruled
M1 to M3 (rows R38 to R41); no row is open, and the record is `accepted` on 2026-12-26.)*

## Context and Problem Statement

CI run 52000185445 ran at `e9777de`. It failed `validate (macos-15)` in its `make race` step. `validate (ubuntu-24.04)` and
`validate (windows-2025)` passed:

```text
--- FAIL: TestPollSizeNotices (0.11s)
    resize_test.go:48: two resizes made while a notice waited gave two notices
```

`TestPollSizeNotices` (`internal/cli/term/resize_test.go:13-51`) is unchanged since October. It decides pass or fail with sleeps
and 20 to 50 ms windows of real time. A loaded runner can therefore flip it. This record decides how every such test in the
module becomes independent of real time, and in what order. Line numbers are `e9777de`'s.

### Findings

* **F1. How the CI failure happens.** `pollSize` (`internal/cli/term/resize.go:27-44`) reads the size on a 5 ms ticker. It sends
  a notice into a channel with a buffer of one. The test sets two sizes with 20 ms sleeps between them (`resize_test.go:37-40`). It
  reads one notice (`:41-45`), then expects no second notice within 50 ms (`:46-50`). Nothing makes the poller see the second size
  before the test drains the first notice. On a loaded runner the poller goroutine does not run during the 20 ms sleep at `:40`.
  It sees the second size only after `:42` has emptied the channel, so it sends a second notice, and `:48` fails. The product's
  coalescing is correct. Only the test's timing assumption fails.
* **F2. The survey.** A Python scan covered every `_test.go` file and every `*test` package. It matched `time.Sleep`, `After`,
  `AfterFunc`, `NewTimer`, `NewTicker`, `Tick`, `Since` and `Until`, `context.WithTimeout` and `WithDeadline`, `t.Deadline()` and
  `time.Now().Add(`. A second search found duration comparisons. The sites were classified by hand. It found 540 sites:

  | Class | Sites | Meaning |
  | :--- | ---: | :--- |
  | A | 67 | a window, or an upper bound close to the normal path, decides pass or fail |
  | D | 38 | a production timer is asserted on the real clock (34 upper or two-sided bounds, 4 lower bounds only) |
  | B-risk | 114 | a safety timer under 10 s, which a loaded runner could hit |
  | B-ok | 66 | a safety timer of 10 s or more |
  | C | 77 | a hang guard, a poll interval, or a deadline whose outcome is fixed |
  | F | 8 | fixture latency that cannot fail a healthy run |
  | N | 62 | time used as data |
  | I | 4 | `TestMain` build-directory infrastructure |
  | P | 44 | the pty, conpty and conhost probe harnesses (manual, not CI) |
  | X | 60 | already inside a `synctest` bubble (verified) |

  Sizes: A is 56 S and 11 M. D is 15 S, 19 M and the 4 lower bounds. B-risk is 111 S and 3 M.
* **F3. The re-ground at `e9777de`.** The survey above was taken on the shared working tree: `3dd4c72` plus 0089 P6's uncommitted
  files. The scan was re-run on an export of `e9777de`, and it found 542 raw matches in both trees. Classes keyed by line left 21
  rows unmatched, because their lines had moved. Seventeen of them sit in acpserver test files that 0089 P6 has changed. Four sit
  in `mcpclient/fixture_0087_test.go`, which `e8e8691` changed. Carrying each class across by file, function and site text
  instead of by line matches every site but two:
  * P6's uncommitted tree adds one X site (`acpserver/minionqueued_0089_test.go`, inside a bubble).
  * `e8e8691` adds a 1 ms sleep in a fixture poll (`mcpclient/fixture_0087_test.go:89`, `stall`), not yet classified.

  So at `e9777de`, A, D and B-risk are exactly 67, 38 and 114, and X is 59. The re-ground was run on a scratch export, never on
  the shared tree. It checked these sites by reading them: `resize_test.go:32-50`, `consolein_test.go:272-275`, `print_test.go:314-324`,
  `retry_example_test.go:62-84`, `mcpclient/proc_test.go:110`, `:138`, `acpclient/close_test.go:86-108`, `fsx/glob_test.go:124-127`,
  `internal/cli/permission.go:207-217`, `internal/cli/modeldata.go:341`, `modeldatarun_test.go:477`, `:887-899`,
  `fsx/regular_retry_test.go:78` and `internal/cli/sessions_test.go:49`.
* **F4. The sites most likely to flake.** Each of these bounds lies close to the time the code really takes:
  * `internal/cli/term/consolein_test.go:272`: end of input must come in [100 ms, 500 ms).
  * `mcpclient/proc_test.go:110`: `Close` must finish within `stdinGrace` minus 100 ms (400 ms) when the options are 10 ms.
  * `acpclient/close_test.go:105`: the SDK must abandon a stuck agent within 2 s, and 2 s is the very bound it names.
  * `internal/fsx/glob_test.go:126`: one glob match must take 50 ms of CPU or less.
  * `internal/cli/print_test.go:316`: `waitUntil`, a 5 s poll with 189 callers.
* **F5. Most edits sit in helpers.** About 60 of the 114 B-risk sites sit in, or behind, about 40 wrapper helpers. internal/cli has
  `waitUntil` (189 callers), `expect` (29) and `lineWithin` (13). acpserver has `waitFor` (29), `waitUntil` (19) and
  `siEnv.result` (about 24). The term console stub has `waitStarted`, `give` and `result` (40 between them).
* **F6. What CI runs.** `go test -count=1 ./...` with the default tags runs on the Linux, macOS and Windows runners
  (`.github/workflows/ci.yml:51`, `:84`). `make race` runs on Linux and macOS only (`:100-105`). The P harnesses are Makefile
  targets that are "Not part of preflight or CI": `probe-conhost`, `probe-conpty` and `probe-pty` (`Makefile:297-316`). `make perf`
  checks ns/op against per-OS baselines and is "Not part of preflight: timing varies by host and by load" (`Makefile:121-124`;
  [0030-MADR-resize-and-performance.md](0030-MADR-resize-and-performance.md) D5). The `live` tags reach real providers. The
  `shells` tag runs real shells (`Makefile:318-321`).
* **F7. Seams that already exist.**
  * Duration variables that a test can set to `time.Hour`, so that the wrong path hangs:
    * `closeWait`: `acpserver/agent.go:53`, set by `setCloseWait` at `acpserver/minionbg_0076_test.go:155`.
    * `discoverBound`: `acpserver/discover.go:13`.
    * `modelDataExitWait`: `internal/cli/modeldatarun.go:27`.
    * `endListingsWait` and `refreshWaitBound`: `internal/cli/models.go:34`, `:41`.
    * `renameWindow`: `internal/fsx/write.go:216`.
    * acpclient's close timeout, set by `SetCloseTimeout` (`acpclient/export_test.go:9`).
  * `modelDataNow`, a clock variable at `internal/cli/modeldata.go:130`.
  * proctree's `Clock` and `FakeClock`, installed by `SetClock` (`internal/proctree/seams.go:32-129`, `:57`). They already drive
    `tool/builtin/shell.go` and `mcpclient/proc.go`.
  * `testing/synctest`, on Go 1.27.5 (`go.mod:3`). It is already used in 29 test files across agent, acpserver, subagent,
    llm/provider, internal/cli, internal/cli/complete, internal/cli/render and `internal/cli/editor/keys_test.go`.
  * The 20 s `defectBound` constant (`acpserver/miniontask_0089_test.go:44`).
* **F8. A gap in the survey: string durations.** The scan matched only `time.` calls, so it missed durations written as strings.
  `mcptest.EnvDelay` (`mcpclient/mcptest/mcptest.go:29-30`, read at `:313`) makes the fixture server sleep before it serves.
  `acpserver/notices_test.go:57` sets it to `"1500ms"`. Three tests start four agents on that fixture (`:109`, `:160`, `:190`,
  `:202`). `TestNoticesWhenOffered` and `TestNoticesAreNotReplayed` expect the notice "mcp: server still connecting" at the first
  prompt (`:121`). `TestNoNoticeWithoutTheCapability` (`:178`) checks for its absence. If the first prompt comes more than 1.5 s
  after the server starts, the server has already connected and the expected notice is missing, so the test fails. That is a
  window the survey did not count. The same fixture is used by `mcp_test.go:238` and `settings_test.go:75`, which the survey did count, as D. No other string duration
  in the test code reaches a fixture or a wait. The remaining ones in `llm/provider/wire_test.go`, `limit_test.go`,
  `internal/config/resolve_test.go`, `line_test.go` and `render/status_test.go` are data.
* **F9. A lower bound can hide a defect under load.** The four D sites that assert only a lower bound are:
  * `internal/cli/modeldatarun_test.go:477`: the run waited at least `modelDataExitWait` (300 ms).
  * `internal/fsx/regular_retry_test.go:78`: the elapsed time is at least the window.
  * `internal/fsx/write_windows_test.go:34`: the replace gave up after at least `renameWindow`.
  * `internal/cli/sessions_test.go:49`: a 5 ms sleep, so that session stamps differ.

  Load cannot make them fail. It can make them pass when the code does not wait at all, because the load supplies the elapsed time
  itself.
* **F10. A wall-time check on a synctest test.** `llm/provider/retry_example_test.go:62-84` runs a 2, 4 and 8 s back-off inside
  `synctest.Test`. Inside the bubble it asserts the waits exactly and asserts 14 s of virtual time (`:71-76`). Outside the bubble it
  asserts that the whole run took less than 100 ms of wall time (`:81-83`). That last check is the acceptance criterion of
  [0004-PLAN-go-module-architecture.md](0004-PLAN-go-module-architecture.md) Phase 3 (`:333`, `:869`). Nothing in the product can
  be changed to remove the real time it measures.
* **F11. Overlap with 0089 P6.** P6 has uncommitted changes in the packages acpserver, agent, internal/cli, internal/config, llm,
  llm/provider, subagent and tool. Four files that the sweep must edit are among P6's changed files:
  * `acpserver/minion_0076_test.go`: 5 sites.
  * `acpserver/minionask_0076_test.go`: 3 sites.
  * `acpserver/minionrun_0076_test.go`: 6 sites.
  * `acpserver/settings_test.go`: 1 site.

  So does `acpserver/minionbg_0076_test.go`, which holds `setCloseWait`. Every other file the sweep edits is outside P6's set.
* **F12. A bound that lives in another repository.** `acpclient/close_test.go:105` measures acp-go-sdk2's `agentproc` abandon
  bound. gobble cannot set that bound. A bubble might hold it, but only if the SDK's goroutines and pipes stay in the bubble, which
  is not proven.

## Decision Drivers

* **CI reliability on loaded runners.** The macOS runner is where these failures appear. A test must pass however slowly the
  runner schedules goroutines.
* **The program rule.** No wall-clock deadline decides a test. `go test -timeout` is allowed as a hang guard only.
* **No loosening.** Widening a window, retrying, skipping, or deleting an assertion without an equal proof is a workaround, not a
  fix. A converted test must still fail on the defect it guards.
* **Production stays as it is.** Any seam behaves in production exactly as the code does today, and no exported API changes.
* **The cost of tokens and runs.** Edit a helper once rather than its callers, and reuse existing seams before adding new ones.

## Considered Options

* **A. synctest first.** Wrap every timing test in `synctest.Test`.
* **B. An injectable clock in every package.** Add a `Clock` seam to every package whose timers are asserted, and drive a fake
  clock from the tests.
* **C. Long safety bounds plus hang guards.** Raise every timer to a bound that only a defect reaches, and rely on
  `go test -timeout`.
* **D. Fit the method to the site class.** Use synctest where the code under test runs in memory. Reuse the existing seams. Add
  event hooks where real file descriptors or processes are involved. Replace every negative window with a sync point followed by a
  non-blocking check. Convert every safety timer to a named hang guard that waits until the test's own deadline (T9).

## Decision Outcome

Chosen option: "D", because no single mechanism covers the module. synctest cannot hold real file descriptors, child processes or
signals, so A fails for the gated-read, process and signal tests. B adds product churn where synctest already gives virtual time
for free. C cannot fix an A site: a window that says "nothing happens within d" proves nothing however long d becomes, and C leaves
every D upper bound in place. D uses each mechanism where it proves the behaviour, and so needs no window anywhere.

### Test patterns

Every decided row names one of these patterns. The PLAN maps each site to its pattern.

| Pattern | What the test does | Where it fits |
| :--- | :--- | :--- |
| T1 bubble | Runs inside `synctest.Test`. Timers are virtual, and `synctest.Wait` lets the code under test run before each check. A bound becomes an exact virtual value. No sleep in the test is a multiple of a ticker period it races. | Code that runs in memory: channels, `io.Pipe`, stub consoles, AfterFunc timers. Not real file descriptors, processes or signals. |
| T2 hour knob | Sets an existing duration variable (F7) to `time.Hour`. The right path returns when its event happens. The wrong path hangs, and `go test -timeout` names it. | Sites that assert "returned well before the knob". |
| T3 fake clock | Installs `proctree.SetClock(FakeClock)` and advances the clock by hand. | The stop ladder in `mcpclient/proc.go` and `tool/builtin/shell.go`. |
| T4 event then now | Waits for an event that the code emits (a hook, a read count, a channel), then makes a non-blocking check that the forbidden thing has not happened. A negative claim is never proven by waiting. | Gated terminal reads, line-harness reads, "must not return yet" checks. |
| T5 held fixture | The fixture blocks until the test releases it (a channel, or a hold file), instead of sleeping. | Fake models, listers and servers that sleep today. |
| T6 step count | Counts iterations or matcher steps instead of time. | `TestGlobLinear`, `TestWriteIsAtomic`. |
| T7 exact value | A seam fixes "now", and the test asserts the computed deadline exactly. | The model-data fetch timeout. |
| T8 GC until freed | Calls `runtime.GC` in a loop until the object is reported freed, with no count bound. The hang guard covers a leak. | `handin_test.go:218`, `modeldatahandin_test.go:80`. |
| T9 hang guard | A named helper (`hangGuard`, in `internal/testwait`, which P0 creates; R41) waits on the awaited event with no fixed bound of its own. It fails at the test's own deadline (`t.Deadline()`, which is `go test -timeout`) minus a grace of 5 s, or at the deadline itself when less than the grace is left. Before it calls `t.Fatalf` it prints every goroutine's stack, and the failure names the wait. With no deadline (`-timeout 0`) it waits without limit. No wall clock decides. | B-risk and B-ok sites, and every wrapper helper (F5). |
| T0 unchanged | No edit. | C, F and X sites. |

### State table

| Row | Condition | Status | Outcome | Pattern | Test | Plant |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| R1 | A class: a positive window decides (for example, sleep 100 ms, then assume the read has started) | decided | each sleep that orders events is replaced by the event itself; the PLAN's site map gives each site's pattern | T1, T2, T4, T5, T6, T8 | each listed test in the PLAN's map for its phase | LP1 to LP3 pass; the row's DP fails |
| R2 | A class: a negative window ("nothing within d") | decided | the check runs after a sync point that proves the state, and is non-blocking; no wait proves a negative | T1 (`synctest.Wait`) or T4 | as R1 | LP3 passes; a DP that makes the forbidden thing happen fails |
| R3 | D class: a production timer is asserted on the real clock (34 sites) | decided | in-memory timers move into a bubble with exact virtual bounds; the stop ladders use the fake clock; the knobs are set to an hour; the rest use the new seams S1, S4 and S6. `close_test.go:105` is R19 | T1, T2, T3, T7, T5 | as R1 | LP1 to LP3 pass; a DP that breaks the timer (it never fires, or fires early) fails |
| R4 | D class: a lower bound only (F9, 4 sites) | decided | all four convert, so a missing wait fails even under load. `modeldatarun_test.go:477` runs on the `modelDataExitWait` knob set to an hour (T2). `regular_retry_test.go:78` and `write_windows_test.go:34` run in a bubble and assert the exact virtual wait (T1). `sessions_test.go:49` drops its 5 ms sleep for S8 (T7). S8 uses acpserver's existing exported `Options.Now` (`acpserver/agent.go:188`, `:644`; the stamps at `:1162`, `:1531`, `:2107`), which internal/cli leaves nil today: the test passes a stepping clock through it, so S8 adds no code to `acpserver/agent.go`, a 0089 P6 file. In production `Options.Now` stays nil and the clock call is as today (R33) | T1, T2, T7 | `TestModelDataRunEnd_0072`, `TestReadRegularFileRetryLoop`, `TestReplaceFileGivesUp`, and the session-stamp test at `sessions_test.go:49` | DP: the code under test does not wait (the retry skipped, the exit wait skipped, or equal stamps), so the exact assertion fails |
| R5 | B-risk: a safety timer under 10 s (114 sites, about 60 of them behind helpers) | decided | each becomes a call to the named hang guard (T9). Owner ruling O5 | T9 | every caller, through its package's run | the helper's DP: the awaited event never comes, `-timeout` is set short, and the stack dump names the hung wait (R41) |
| R6 | B-ok: a safety timer of 10 s or more (66 sites) | decided | the same hang guard as R5 (T9). Owner ruling O5 | T9 | as R5 | as R5 |
| R7 | C class: a hang guard, a poll interval, or a fixed-outcome deadline (77 sites) | decided | unchanged: the program rule allows a hang guard, and the outcome does not depend on time. P0 re-checks each site against that definition | T0 | P0's survey listing | none: no edit |
| R8 | F class: fixture latency (8 sites) | decided | unchanged: it can only slow a healthy run, not fail it. P0 re-checks each site | T0 | P0's survey listing | none |
| R9 | N class: time as data (62 sites) | out of scope | not a wait | - | - | - |
| R10 | I class: `TestMain` build-directory retries (4 sites) | out of scope | infrastructure; no test outcome depends on them | - | - | - |
| R11 | X class: already in a bubble (60 sites; 59 at `e9777de`) | decided | unchanged; P0 re-checks that each one is inside a bubble | T0 | P0's survey listing | none |
| R12 | P harnesses, the `perf`, `live` and `shells` tags (F6) | out of scope | owner ruling O1, excluded by name: the `probe-conhost`, `probe-conpty` and `probe-pty` Makefile targets and their harness tests (the 44 P sites), `make perf`, the tests under the `live` tag, and the tests under the `shells` tag. They measure real consoles, shells, providers and ns/op by design, and they are outside CI and preflight (F6) | - | - | - |
| R13 | Gaps in the survey: string durations passed to fixtures or config, and `sleep` in child command lines (F8) | decided | P0 extends the survey to cover them. Each new site is classified and joins its package's phase. `notices_test.go`'s three tests join R1 through S6 in P4 | T5 | `TestNoticesWhenOffered`, `TestNoNoticeWithoutTheCapability`, `TestNoticesAreNotReplayed` | DP: the server released before the first prompt makes the expected notice missing, so the test fails |
| R14 | D sites that run only on Windows (`internal/auth/store_windows_test.go:21`, `internal/cli/modeldata_windows_test.go:28`, `:48`) | decided | the holder's release and fsx's retry sleeps run in a bubble. The opens return sharing-violation errors at once, so the bubble can settle | T1 | `TestModelDataHeldWindows_0072`; the `holdBriefly` callers | LP3 on the Windows host; a DP that drops the retry fails |
| R15 | Wrapper helpers (F5) | decided | each helper is changed once, in its own file, to the hang-guard form (R5). Its callers do not change unless their own window is an A site | T9 | every caller, through its package's run | the helper's DP: the awaited event never comes, so the helper fails with its name |
| R16 | `TestPollSizeNotices` (F1, the CI failure) | decided | runs in a bubble. `synctest.Wait` follows each `set` and each sleep, and no sleep is a multiple of the 5 ms poll. The test asserts no notice for a steady size, exactly one notice for two changes made while a notice waits, and none after it | T1 | `TestPollSizeNotices` | red at the base under LP3 (a delay planted before the poller's `size()` call, `resize.go:39`) with `:48`'s line; DP1, a notice on every tick, fails; DP2, no notice ever, fails "a resize was not noticed" |
| R17 | `TestConsoleWaitBound` (`consolein_test.go:261-283`) and the other `MarkWait` tests (`:150`, `:231`, `:243`) | decided | in a bubble, end of input comes exactly at `MarkWait` of virtual time, and the late mark comes at an exact virtual offset | T1 | `TestConsoleWaitBound`, `TestConsoleRuleOnlyOnAConsole`, `TestConsoleNoMarkWithoutWaitingRead`, `TestConsoleWaitsForLateMark` | DP: `MarkWait` ignored (EOF given at once) fails |
| R18 | The mcpclient stop ladder (`proc_test.go:91`, `:95`, `:110`, `:138`) | decided | the fake clock drives grace and kill grace; the test asserts the steps of the ladder, not elapsed time | T3 | `TestStopGraceOption`, `TestStopStubbornServer`, `TestStopPoliteServer` | DP: the grace option ignored (the default 500 ms used) fails |
| R19 | acp-go-sdk2's abandon bound (`acpclient/close_test.go:105`, F12) | decided | owner ruling O4: the bound becomes a seam (S5) in acp-go-sdk2, added under that repository's own MADR and PLAN (`<acp-go-sdk2 record: MADR and PLAN, number to be assigned; written separately>`), then released, and then gobble bumps its pin (a P4 step). The test then sets the bound to an hour and the abandon path returns when the stuck agent is dropped. Until the pin bump this one site stays as it is. It is the only site that waits for the release; the rest of P4 proceeds | T2 | `TestCloseAbandonsAStuckAgent` | DP: the abandon never happens, so the test hangs and `-timeout` names it |
| R20 | `TestGlobLinear` (`fsx/glob_test.go:126`) | decided | S3's step count replaces CPU time | T6 | `TestGlobLinear` | DP: a backtracking matcher planted makes the steps exceed the bound |
| R21 | `waitUntil` in internal/cli (`print_test.go:314-324`, 189 callers) | decided | changed once to the hang-guard form (R15) | T9 | the internal/cli package run | R15's plant |
| R22 | The wall-time assertion in `retry_example_test.go:81` (F10) | decided | owner ruling O2: the 100 ms wall-time assertion is removed. The bubble's exact assertions (waits of 2, 4 and 8 s, 14 s of virtual time, `:71-76`) already prove the back-off runs on the bubble's clock. P7 adds a dated note to 0004-PLAN Phase 3's acceptance criterion (`:333`, `:869`) saying why | T1 (the existing bubble) | `TestRetryBackoffInVirtualTime` | DP: the back-off ignores its waits, so the exact virtual-time assertion fails |
| R23 | Existing knobs (F7) | decided | reused; no product change | T2 | the sites the PLAN maps to T2 | DP: the right path broken, so the test hangs and `-timeout` (set short for the plant run) names it |
| R24 | proctree's `FakeClock` (F7) | decided | reused; no product change | T3 | R18's tests; `shell_test.go:90` | R18's plant |
| R25 | synctest (F7) | decided | reused for the in-memory code: `pollSize`, the console `MarkWait` timer (`consolein.go:75`), the view settle AfterFunc (`view.go:561`), the editor settle timer (`editor.go:484`), the acpserver progress AfterFunc (`prompt.go:123`), `terminalInput` over `io.Pipe`, fsx's retry sleeps (`createnew.go:120`, `write.go:239`, `regular.go:84`), the filelock timer (`lock.go:70`), the listings contexts in `models.go`, and the provider's canned clients. The general rule is R39: a T1 test holds no socket, OS pipe or process | T1 | the T1 sites | LP3 and each site's DP |
| R26 | S1: the Esc deadline in `internal/cli/permission.go:209-213` reads the real clock over a real pipe file descriptor, so a bubble cannot hold it | decided | an unexported seam in internal/cli makes the read context for both the `a.Timeout()` deadline and the `termkey.DefaultEscTimeout` timeout. In production it is `context.WithDeadline` and `context.WithTimeout`, as today. The test's version expires when the test says so, with `context.DeadlineExceeded` | T4 | `TestPermissionTimedWaitOverLayer` (`gated_unix_test.go:255`) | DP: the Esc deadline never applied, so the lone Esc is read as Esc plus the key, and the test fails |
| R27 | S2: the gated terminal reads (`term.Gated` over a pipe file descriptor) have no wait-entered or drop-complete signal | decided | `term.GatedOptions` gains two optional hooks beside `Read` and `Returned`: one called when a read starts waiting, one called when a drop completes. Both are nil in production. `term` is internal, so no exported API changes | T4 | `cancelin_test.go`, `gated_unix_test.go`, `terminput_test.go` (`giveUp`, 13 callers, and `TestAbandonedRead`), `giveup_test.go`, `readers_test.go` | DP: the drop skipped, so the next read sees the dropped bytes and the test fails |
| R28 | S3: the fsx glob matcher has no measure other than time | decided | an unexported step counter, reached from tests only, counts the matcher's steps. The test asserts a step bound in the product of the pattern's and the path's segment counts, which is the linear-time claim of [0037-MADR-hardening-integrity-and-performance.md](0037-MADR-hardening-integrity-and-performance.md). P5 step 1 sets the constant against the matcher at the base and records it | T6 | `TestGlobLinear` | R20's plant |
| R29 | S4: the model-data fetch timeout is checked with `time.Until` inside a 1 s window (`modeldatarun_test.go:887-899`) | decided | `fetchAndKeepModelData` takes its deadline from the existing `modelDataNow` (`modeldata.go:130`), as `modelDataNow().Add(mode.wait())`. In production that is the same instant. The test fixes `modelDataNow` and asserts the deadline exactly | T7 | `TestModelsRefreshCmd_0072/timeout_120s` | DP: `mode.wait()` returning 60 s fails with the exact values |
| R30 | S5: acp-go-sdk2's `agentproc` abandon bound | decided | as R19: a seam in acp-go-sdk2 under its own MADR and PLAN, a release, then gobble's pin bump. The seam changes nothing by default, so its production behaviour is today's | T2 | `TestCloseAbandonsAStuckAgent` | as R19 |
| R31 | S6: `mcptest.EnvDelay` sleeps in the child process (`mcptest.go:313`) | decided | a hold variable names a file. The fixture server does not serve until that file exists, polling at an interval with no deadline (C class). The test creates the file once it has asserted the held state. `EnvDelay` is removed with its last user | T5 | `TestStartupWait` (`mcp_test.go`), `TestSessionSettingsApplied` (`settings_test.go`), R13's three tests | DP: the held state asserted after the release fails |
| R32 | S7: the line harness's negative windows (`login_test.go:839`, `:899`, `firstrun_test.go:251`) | decided | the harness's input stub signals each time the run blocks in a read with no bytes queued. The test asserts after that signal. This is a change to test code only. If P2 finds that product code hides the block from the stub, that is a deviation | T4 | `TestFirstRunTypeAhead`, `TestEditorKeepsKeysTypedWithLogin`, `TestFirstRunTypeAheadDroppedBeforeRepeatedOffer` | DP: a planted extra prompt after the read makes the check fail |
| R33 | How the seams behave in production | decided | as today: nil hooks, and default functions that equal the calls they replace. No exported API changes, and `apidiff` stays clean. Each seam's existing product tests pass unchanged | - | the package runs; `make preflight` (apidiff) | none: identity by construction, checked by the unchanged tests |
| R34 | Overlap with 0089 P6 (F11) and every other live stream | decided | P4 starts only after 0089 P6 is committed. The other phases touch no file in P6's set. They build in the main working tree, one stream at a time, and a pass starts only when `git status` shows no uncommitted file of any live phase of any stream (0089 P6 and every later 0089 phase, 0090, and any other) in the phase's file list; P0 lists those streams' files at each pass (owner ruling M3). Or they build in a scratch clone (never a git worktree, which the program forbids) whose commits come back as a fetched branch ref. A phase that finds a P6 file in its way stops as a deviation | - | P0's check of P6's file list against each phase's files | none |
| R35 | The v0.14.0 re-tag point | decided | owner ruling O6: after the whole sweep, P0 to P8, including P4's S5 site (so after the acp-go-sdk2 release and the pin bump), P7's S9 site (so after the go-llmprovider-sdk release and its pin bump, R40) and after 0089 P6 has committed. The tag needs the owner's word in that turn | - | - | - |
| R36 | A gate that would stop new wall-clock deciders | out of scope | not part of the ruling; recorded as FU1 | - | - | - |
| R37 | The tools that prove the work | decided | the survey becomes `scripts/wallclock_survey.py`, standard library only. Its overrides are keyed by file, function and text, not by line, because 21 rows drifted (F3). `scripts/wallclock_plant.py` runs named tests under LP1 and LP2 and prints a FAIL line for each case that fails. LP3 and the DPs are planted on a scratch clone through go-shared's `scripts/plant.py` | - | each script's self-test, seen failing on a broken input | the self-test's own plant |
| R38 | Tests other streams add while the sweep runs (0089 P7 to P14, 0090's shell jobs) | decided | owner ruling M3: every stream's new tests in gobble use patterns T1 to T9 and the hang guard. A site found in another stream's files goes back to that stream before the v0.14.0 re-tag; this sweep does not edit a file of a live phase (R34). 0089's PLAN carries a dated note to that effect (P7 preamble, 2026-12-26). 0090's owner is another session, and this record does not edit 0090: that owner must adopt the same rule before 0090 builds, and the coordinator relays it (FU2) | - | P0's survey of the stream files at each pass | none |
| R39 | A T1 (synctest) test and real I/O | decided | owner ruling M2, general rule: a T1 test holds no socket, no OS pipe and no process. Goroutines waiting on those are not durably blocked, so the bubble's clock never advances. `io.Pipe`, channels and stub consoles are fine. P0's survey flags `httptest`, `net`, `exec` and `os.Pipe` in every T1 test, and P0 re-checks the T1 sites listed in R25 and the PLAN against it | T1 | P0's survey listing | DP: a socket planted in a T1 test makes the survey flag it |
| R40 | S9: `signinrun_test.go:1051` (`lateRenewals`; `TestStartSignInRenewalOutlivesTheListing`, `:984`) runs over `httptest.NewServer` (`login_test.go:117`) through `http.DefaultTransport` (`signin_test.go:34`) | decided | owner ruling M2, "Seam in go-llmprovider-sdk": R39 rules a bubble out, so the SDK's 10 s listing bound and 11 s renewal become a seam in go-llmprovider-sdk, handled like R19: its own MADR and PLAN (`<go-llmprovider-sdk record: MADR and PLAN, number to be assigned; written separately>`), a release, then a gobble pin bump (a P7 step). The seam changes nothing by default. Only this P7 site waits; the rest of P7 proceeds | T2 | `TestStartSignInRenewalOutlivesTheListing` | DP: the renewal bound ignored, so the test hangs and `-timeout` names it |
| R41 | The hang guard in full (T9, owner ruling M1, "Specify it fully (Recommended)") | decided | (1) The package is `internal/testwait`: internal, so it is not public API (R33); a package of its own so that acptest and mcptest, which are non-test code, can import it without importing `testing` helpers from a `_test.go` file. (2) The grace is 5 s. The guard fires at `t.Deadline()` minus 5 s; when less than 5 s is left, which holds for a test after a first hang in the same binary and for a wait inside `t.Cleanup` (for example acptest's `Connect` cleanup, `acptest/pair.go:60`), it fires at the real deadline, never at once. (3) Before `t.Fatalf` it writes every goroutine's stack (`runtime.Stack` with all set) to the test log, so the dump names the hung wait and T9 and the plant for R5 hold. (4) A new archtest rule, 16, after rules 14 and 15 (`internal/archtest/check.go:601-636`): no non-test code imports `internal/testwait` except `acptest` and `mcptest`; `_test.go` files may. (5) Gates G1 and G2 carry an explicit `-timeout`, so Go's 10-minute default neither caps a `-count=50` run nor sets the guard's deadline | T9 | `internal/testwait`'s self-test: a wait that never completes under a short `-timeout` fails naming the wait with the dump; a wait that completes returns; the time left under the grace fires at the deadline; a call from `t.Cleanup` after a first hang fails once and does not fire at once; `-timeout 0` waits; the archtest rule 16 test | DP: the event never comes with a short `-timeout`: the failure shows the dump naming the wait; DP: an import of `internal/testwait` from non-test code outside acptest and mcptest fails rule 16 |

### Owner rulings (2026-12-26)

The six rows that were open were put to the owner, each with three options and a recommendation. The owner's answers, quoted with
their labels, and where each landed:

* **O1** (R12): "Out of scope, named (Recommended)". The probe, perf, live and shells-tagged tests are excluded, listed by name in R12.
* **O2** (R22): "Remove the wall-time check (Recommended)". `retry_example_test.go:81`'s 100 ms assertion goes. A note on 0004-PLAN
  is a P7 step.
* **O3** (R4): "Convert all four (Recommended)". The four lower-bound D sites convert, with a new stamp-order seam S8 for
  `sessions_test.go:49`.
* **O4** (R19, R30): "acp-go-sdk2 MADR + release (Recommended)". The abandon-bound seam is built in acp-go-sdk2 under its own
  MADR and PLAN, released, and then gobble bumps its pin. Only that one P4 site waits. The rest of P4 proceeds. The acp-go-sdk2
  record is a placeholder in R19 until it is written.
* **O5** (R5, R6, R15, R21): "Named hang guard at t.Deadline() (Recommended)". The 114 B-risk and 66 B-ok safety timers all take
  the hang guard of T9.
* **O6** (R35): "After the whole sweep (Recommended)". v0.14.0 is re-tagged after P0 to P8. P4 also waits for 0089 P6 to commit,
  and its S5 site waits for the acp-go-sdk2 release.

### Owner rulings (2026-12-26, missing-case review)

The review found one ordering defect in the PLAN (fixed with no ruling: P0 built code before the MADR was accepted, and the review
and acceptance sat inside P0; they now come before P0) and three cases. The owner's answers, quoted with their labels:

* **M1** (R41, T9): "Specify it fully (Recommended)". The planned hang guard fired at once with little time left, promised a
  dump it did not print, sat in a package that non-test code may not import, and ran under gates with no `-timeout`. R41 fixes the
  package, the grace, the dump, an archtest rule and the gates' `-timeout`.
* **M2** (R39, R40): "Seam in go-llmprovider-sdk". `TestStartSignInRenewalOutlivesTheListing` cannot go into a bubble over a real
  HTTP server. The listing-bound seam is built in go-llmprovider-sdk under its own MADR and PLAN, released, and gobble bumps its
  pin; only that P7 site waits. R39 adds the general rule.
* **M3** (R34, R38): "New tests follow the rule (Recommended)". Every stream's new tests use T1 to T9 and the hang guard; sites in
  another stream's files go back to that stream; R34's file check covers every live phase of every stream. 0090's owner, another
  session, must adopt the rule before 0090 builds (FU2).

### Consequences

* Good, because no test outcome depends on how fast the runner schedules goroutines, which is what the macOS CI failure needed.
* Good, because each negative claim is proven by a state at a sync point instead of by waiting, which makes those tests both
  faster and sound.
* Good, because most edits are in about 40 helpers and in bubbles that reuse the existing synctest practice.
* Neutral, because six non-test files gain small seams: `permission.go`, `term.Gated`, the fsx glob matcher, `modeldata.go`, the internal/cli sessions stamp (S8), and
  the `mcptest` fixture package. Each behaves in production exactly as today (R33).
* Bad, because with the hang guard (R5) a real defect in a safety wait reports at the binary's `-timeout` (10 m by default) rather than within seconds.
* Bad, because P4 cannot start until 0089 P6 commits, and its S5 site waits for an acp-go-sdk2 release (R19), which holds the re-tag (R35).
* Neutral, because the S5 seam lives in another repository and is its own MADR and PLAN there; gobble records only the dependency and the pin bump. The same holds for S9 in go-llmprovider-sdk (R40).
* Neutral, because `internal/testwait` is a new internal package with its own archtest rule (R41).

### Confirmation

A test is wall-clock-free when both of these hold:

* **It passes under load.** Each changed test passes all three load plants:
  * LP1: `GOMAXPROCS=1`, `-count=50`.
  * LP2: CPU stress. `scripts/wallclock_plant.py` runs the test `-count=20` beside twice as many busy processes as the host has
    CPUs.
  * LP3: a slowed scheduler. A delay is planted on a scratch clone, on the far side of the row's sync point (for example, 250 ms
    before the event the test waits for). The test still passes, only more slowly. Where the original test was a window, LP3 is
    shown red at the base first, which proves the plant bites.
* **It fails on a real defect.** For each row, the row's DP breaks the behaviour the test guards on a scratch clone, and the test
  fails. For a hang-guard row, the plant run sets `-timeout` short and shows the hung test named in the dump.

The PLAN's gates add `-race -count=50` with `GOMAXPROCS=2` on the Linux host and on the macOS host, and `-count=50` on the native
Windows host, for every changed test. Each phase ends with `scripts/wallclock_survey.py` showing no A or D site left in the phase's
files, other than those decided by a ruling. P8 re-runs the survey over the whole module.

### Follow-ups

* **FU1.** A preflight gate that runs `scripts/wallclock_survey.py` and fails when a new A, D or B-risk site appears outside an
  allowlist (R36). The sweep makes it possible, but the ruling did not ask for it. Not built here.
* **FU2.** For the coordinator to relay: 0090's owner (another session) must adopt R38's rule, that 0090's new tests use T1 to T9
  and the hang guard, before 0090 builds. This record does not edit any 0090 file.

## Pros and Cons of the Options

### A. synctest first

* Good, because virtual time makes every bound exact and the tests fast.
* Bad, because a bubble cannot hold real file descriptors, child processes or signals. The gated reads (`gated_unix_test.go`,
  `cancelin_test.go`), the stop ladders and `TestWatchResizeSignal` would stay on the wall clock, or hang.

### B. An injectable clock in every package

* Good, because it works everywhere, including over real file descriptors.
* Bad, because it changes product code in the 11 packages whose timers the D sites assert, most of which synctest already puts
  on virtual time without a seam.
* Bad, because a clock seam still cannot say "the read is now waiting". The gated tests need that event, not a clock.

### C. Long safety bounds plus hang guards

* Good, because the edits are mechanical and in few places.
* Bad, because a negative window ("nothing within d") proves nothing at any length, so the 67 A sites stay unsound.
* Bad, because the D upper bounds stay on the real clock. It is loosening by another name.

### D. Fit the method to the site class

* Good, because each site gets the mechanism that proves its behaviour, with no window.
* Good, because it reuses the seams and the synctest practice the module already has.
* Neutral, because it needs a site-by-site map, which the survey already provides.
* Bad, because it adds six small seams to product code (and S5 in acp-go-sdk2), each identical in production (R33).

## More Information

### Evidence index

| Claim | Source |
| :--- | :--- |
| The CI failure | CI run 52000185445, job `validate (macos-15)`, step `make race`, the failed log's lines for `TestPollSizeNotices`; the jobs `validate (ubuntu-24.04)` and `validate (windows-2025)` passed |
| The test and the poller | `internal/cli/term/resize_test.go:13-51`; `internal/cli/term/resize.go:25-44` |
| The survey's counts and their re-run at `e9777de` | the coordinator's read-only survey of 2026-12-26 and its scripts (not committed; P0 ports them to `scripts/wallclock_survey.py`) |
| What CI runs | `.github/workflows/ci.yml:51`, `:80-85`, `:100-105`; `Makefile:115-124`, `:297-321` |
| The existing seams | `acpserver/agent.go:53`; `acpserver/minionbg_0076_test.go:155`; `acpserver/discover.go:13`; `internal/cli/modeldatarun.go:27`; `internal/cli/models.go:34`, `:41`; `internal/fsx/write.go:216`; `acpclient/export_test.go:9`; `internal/cli/modeldata.go:130`; `internal/proctree/seams.go:32-129`; `acpserver/miniontask_0089_test.go:44`; `go.mod:3` |
| The string-duration gap | `mcpclient/mcptest/mcptest.go:29-30`, `:313`; `acpserver/notices_test.go:51-74`, `:109`, `:121`, `:160`, `:178`, `:190`, `:202`; `acpserver/mcp_test.go:238`; `acpserver/settings_test.go:75` |
| The wall-time acceptance | `llm/provider/retry_example_test.go:62-84`; [0004-PLAN-go-module-architecture.md](0004-PLAN-go-module-architecture.md) `:333`, `:869` |
| The P6 overlap | `git status` of the shared tree on 2026-12-26 against the survey's A, D and B-risk files |
