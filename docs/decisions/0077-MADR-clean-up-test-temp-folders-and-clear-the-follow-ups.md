---
status: accepted
date: 2026-11-29
decision-makers: repository owner
consulted: "gobble at `12240d6`, read with `git show 12240d6:<path>` (the working tree held record 0074's and 0076's uncommitted edits); acp-go-sdk2 `v1.36.0` from the module cache; the fleet follow-ups list (`<gitrepos>/go/docs/follow-ups.md`, outside any repository), its `## gobble-cli` section as of 2026-11-29; read-only, for the patterns that are not gobble's: ocp-login at `a0d1fc4`, ocp-login-macos at `9a9ec55`, mcp-server-magictools at `40ecd45`, magic-cli-remote at `5ace3995`"
informed: none
---
<!-- markdownlint-disable MD013 MD024 MD033 MD036 MD060 -->

# Clean up the test binaries' temp folders, catch leftovers in the isolation check, and clear gobble-cli's follow-ups

Associated PLAN: [0077-PLAN-clean-up-test-temp-folders-and-clear-the-follow-ups.md](0077-PLAN-clean-up-test-temp-folders-and-clear-the-follow-ups.md)

*(2026-11-29, Amendment 1, record pass 2: the missing-cases review returned NOT YET; the owner ruled O1, O2, O3, the leftovers sweep, the
other plurals and T1's plant. No row is open. See "Amendment 1" at the end; the text above it is unchanged except for dated annotations.)*

*(2026-11-29: accepted. The owner, quoted exactly: "Approved 0077 proceed". Every row is decided, U5's one entry per attempt included.
0074 is committed as `04a46c8`, so U3 to U8 build now, re-grounded there.)*

## Context and Problem Statement

The owner's ruling, quoted exactly, on the follow-ups list: "Do them all now, one record per repo" (the option's text: "Clear the whole list in
this program, including the leak fix and SDK questions."). This record takes every item under the list's `## gobble-cli` heading, re-grounds
each at `12240d6`, and decides it, closes it with its evidence, or puts it to the owner. Line numbers are `12240d6`'s unless marked.

The ten items, and where each lands:

| Item (the list's words, shortened) | Re-grounded at `12240d6` | Here |
| :--- | :--- | :--- |
| 1. Test temp-folder leak (owner, 2026-11-28): 1,289 folders, 29 GB on the Linux machine | holds for two of the four prefixes; the other two are other repositories' (F1 to F6) | rows L1 to L6, C1 to C4: decided |
| 2. `acpserver/commands.go:491`, `:493`, `:327` plurals | `:491` and `:327` hold; `:493`'s "from 1 providers" cannot occur (F7) | rows P1 to P6: decided |
| 3. `signin_test.go` and 0068-MADR: two stale `listensHere` mentions each | holds (F8) | rows S1 to S3: decided |
| 4. `modeldata.go:367`: an interrupted download becomes the in-memory document | holds (F9) | row M1: **open, O1** |
| 5. 0051-PLAN cites the deleted branch `wip/0031-p4b2-chatgpt-plan` | holds, and five more records cite it (F10) | rows B1, B2: decided |
| 6. `writePrivate` does not sync (`internal/cli/choice.go`) | holds (F11) | row W1: **open, O2** |
| 7. `TestAuthenticateCancelAfterSaveTellsTheAgent`: 5 s stop flakes under `-race` on Linux | holds; a root-cause hypothesis, reproduced deterministically on this Mac by widening the window, not yet confirmed on the Linux machine (F12 to F15) | rows T1, T2: decided |
| 8. `docs/guides/choosing-a-model.md`: missing 0071's `limit` line | holds: neither `12240d6` nor 0074's edits add it (F16) | row G1: decided |
| 9. 0074 FU1 (a failed title writes no usage) and FU3 (`minimal` sent as `low`) | FU1 holds (F17); FU3 is 0074's (R18) | FU1: row U1, **open, O3**; FU3: row U2, closes with 0074's commit |
| 10. The `Discover` hook follow-up from 0072 | closed by `101c6bb` (F18) | row X1: closed |

### Findings

**The leak (item 1).**

* **F1.** `acpserver/binary_test.go:25-45`: `buildGobble`, a `sync.OnceValues`, makes `os.MkdirTemp("", "gobble-acp-test-")` (`:26`) and builds
  `cmd/gobble` into it. Nothing removes it: the package's `TestMain` ends `os.Exit(m.Run())` (`acpserver/testmain_test.go:28`), and no other
  code of the package names the directory. Its caller is `TestGobbleACPBinary` (`acpserver/binary_test.go:121-122`).
* **F2.** `internal/cli/complete/binary_test.go:17-37`: the same helper with `os.MkdirTemp("", "gobble-complete-test-")` (`:18`). The package
  has no `TestMain` (its files at `12240d6`: `binary_test.go`, `lex_test.go`, `protocol_test.go`, `scripts_test.go`, `shells_test.go`,
  `sources_test.go`, `walk_test.go`). Its callers: `gobbleBinary` (`:46-53`), through `runBinary` (`:71-73`, `TestBinaryCompletionMode`) and
  `shells_test.go:32`.
* **F3. Measured on this Mac**, in a scratch clone at `12240d6`, with `TMPDIR` and `GOTMPDIR` at empty scratch directories: one run of
  `TestBinaryCompletionMode` left one `gobble-complete-test-*` directory of 32 MB (the binary); one run of `TestGobbleACPBinary` left one
  `gobble-acp-test-*`. The whole root module (`go test -count=1 -timeout=20m ./...` through `run-heavy`, exit 0) left exactly those two
  entries in `TMPDIR` and none in `GOTMPDIR`; the `acpext` module (exit 0) left none. One directory per package run is the Linux count's
  shape (475 and 474), and 949 binaries of about 32 MB are about 30 GB, the order of the 29 GB found.
* **F4. No other gobble test makes a directory or file in the default temp directory.** `git grep` at `12240d6` over every `.go` file
  (build tags do not hide a file from it): `os.MkdirTemp` in tests is F1 and F2 only; the one `os.CreateTemp` in a test is
  `internal/cli/term/resize_test.go:55`, under `t.TempDir()`. Production code that uses `os.TempDir()` (`tool/builtin/builtin.go:74`, the
  spill directory's default; `internal/cli/slash.go:204`, `/edit`'s fallback) left nothing in F3's run.
* **F5. The other two prefixes are not gobble's.** No gobble file at `12240d6`, and no code of go-selfupdate-lib `v1.26.3`, go-tui-lib
  `v2.12.1` or acp-go-sdk2 `v1.36.0`, names `selfupdate-artifact-` or `handler-test`. `selfupdate-artifact-` is made by
  ocp-login's `internal/selfupdate/verify_test.go:167` and ocp-login-macos's `:137`, a once-built helper whose comment says "Not t.TempDir():
  the binary outlives the test that built it", with no removal in the package. `handler-test-*` is mcp-server-magictools'
  `internal/handler/common_test.go:14` (`newTestHandler`, never removed; `handlers_test.go:16` removes its own by `defer`). Of the list's
  other patterns: magictools' `internal/config/main_test.go:27` makes `magictools-config-tests-` and removes it by a `defer` (`:31`) that
  `os.Exit(code)` (`:71`) skips, so every run leaks one; magic-cli-remote's `internal/provider/codex/sandbox_health.go:104` (production)
  removes its `mcremote-codex-sandbox-probe-*` by `defer`, so only a killed probe leaves one. These are recorded for those repositories (the
  follow-ups list) and not fixed here.
* **F6. Why the isolation check never saw it.** `scripts/check_test_isolation.py` sets `TMPDIR`, `TMP` and `TEMP` to one root of its own and
  `GOTMPDIR` to another (`:134-135`), but `strays` does not walk the temp roots (`:110-112`), and the script removes the whole root when it
  ends (`:160-163`). A leftover in a temp root is never reported.

**The other items.**

* **F7 (item 2).** `countModels` (`acpserver/commands.go:485-494`) returns `"%d models"` for one provider (`:491`), so one model reads
  "1 models"; it returns `"%d models from %d providers"` (`:493`) only when the providers are not one, so "from 1 providers" cannot occur
  there (zero providers gives "0 models from 0 providers"). `/session`'s line `Tools: %d calls, %d results` (`:327`) reads "1 calls,
  1 results". `internal/cli` already has `plural` (`internal/cli/modeldatarun.go:427-433`), which 0072 used for the same fault; `acpserver`
  cannot import `internal/cli`. Pinned today: `acpserver/commands_test.go:345` ("Models: 2 models"); no test pins the `Tools:` line.
* **F8 (item 3).** `llm/provider/signin_test.go:591` ("listened is what listensHere answered") and `:620` ("listensHere finds this process
  listening") describe the pass-1 helper; since 0068-PLAN pass 2 the tests ask `listensSince` (`:604`). In
  `docs/decisions/0068-MADR-adopt-go-llmprovider-sdk-v1-32-0.md`, rows W2 (`:165`) and W3 (`:166`) still say `listensHere` in their
  2026-11-27 amendments, though the amended rows at `:324-325` strike it for `listensSince`. `listensHere` itself is live: the helper
  (`llm/provider/listens_test.go:18`) and its own test, W15.
* **F9 (item 4).** `fetchAndKeepModelData` (`internal/cli/modeldata.go:335-381`) says "A run whose context ended before the save keeps nothing
  it fetched" (`:336-337`), but makes the download current (`provider.SetCurrentModelData(got)`, `:367`) before it checks the context
  (`:368-374`). No row of `0072-MADR-keep-a-refreshed-models-dev-copy-on-disk.md` decides the in-memory document on a cancel: M46
  (`:409`) says "nothing written", M69 (`:432`) makes an unsaved download current "for this run", and D5 (`:216-217`) keeps memory unchanged
  only for a failed fetch.
* **F10 (item 5).** The branch `wip/0031-p4b2-chatgpt-plan` is gone, locally and on origin; `git ls-remote origin` lists the annotated tag
  `archive/wip-0031-p4b2`, whose commit is `1406bd6`. Six records point a reader at the branch to find `1406bd6`: 0031-PLAN (`:325`,
  `:416`), 0049-PLAN (`:811`), 0051-MADR (`:23`, `:31`), 0051-PLAN (`:45`, `:365`), 0052-MADR (`:16-17`, `:28-32`, `:828`, `:973`) and
  0052-PLAN (`:33-35`, `:104-105`, `:121`, `:134-139`, `:552-553`, `:644`, `:742`).
* **F11 (item 6).** `writePrivate` (`internal/cli/choice.go:270-288`) writes a temporary file, closes it and renames it over the target, with
  no `Sync` of the file or of the directory. Its callers: the recent-models list (`:183`), the kept listing (`:267`, errors ignored by
  design), `observation.go:205` and `refusal.go:92`. `internal/fsx`'s writer syncs both (`internal/fsx/write.go:195-205`, `:182`;
  `write_unix.go:20-31`); `internal/auth/store.go:434` syncs its file.
* **F12 (item 7), the evidence.** Both Linux failures (`<scratch>/b0072p2/logs/gate-preflight-linux-round2a.log:37-38`,
  `gate-preflight-linux-2b2-round1.log:32-33`) are `pair.go:64: acptest: a connection or its handlers did not stop within 5s of its pipe
  closing`, at 5.20 s and 5.12 s for the whole test: the body took a fraction of a second and the cleanup waited its full bound.
* **F13. The mechanism.** acptest's cleanup closes both pipes and waits up to `closeTimeout`, 5 s (`acpclient/acptest/pair.go:16`, `:54-66`).
  acp-go-sdk2 `v1.36.0`, at the end of a connection's input, lets every request it received run on under a live context for up to
  `notificationQueueDrainTimeout`, also 5 s (`connection.go:23`, `:1759`, `:1776-1793`). So a client handler still running when the pipes
  close holds the client connection's `Wait` for 5 s, and the cleanup fails. The client's form handler in this test (`hangReply`,
  `acpserver/authsignin_test.go:84-98`) ends only when its request is cancelled. The agent's cancel of that form is sent by a goroutine of
  its own after the call has returned (`connection.go:2884-2886`, `:3068`, queued; `:2960-2985`, sent), so the relay can return, `Signed`
  can run and the test can end before the cancel is written; the cleanup then closes the pipe under it.
* **F14. Measured on this Mac** (scratch clone at `12240d6`, `<scratch>/fu-gobble-cli/probe-flake*.log`; not `-race`): (a) the test's body
  with `waitUntil`'s 2 ms poll replaced by a tight poll found the client's form still open when `Signed` was seen in 48 of 300 runs; with
  `waitUntil` as written, 0 of 300. (b) A scratch test that ends while the form is open, with no cancel on its way, fails every time with the
  Linux line: `pair.go:64: acptest: a connection or its handlers did not stop within 5s of its pipe closing`, `--- FAIL (5.01s)`. (c) The
  test itself, unchanged, with a scratch writer in `acptest.Connect` that holds each agent `$/cancel_request` line 50 ms
  (`<scratch>/fu-gobble-cli/plant_tp1.py`): 5 of 5 runs fail with that line at 5.01 s (`tp1-unfixed.log`); with T1's wait added and the same
  writer, 20 of 20 pass (`tp1-fixed.log`).
* **F15. The test is the odd one out.** Every other test of the file that leaves a form hanging waits for the client to see its end before
  returning: `:711`, `:1330`, `:1346`, `:1682` (`waitUntil(... endedCount() == N)`). This one returns at `Signed` (`:1594-1598`).
* **F16 (item 8).** `docs/guides/choosing-a-model.md:62-71`'s `gobble models info anthropic/sonnet` example has no `limit` line, which
  `modelInfo` prints between `thinking` and `cost` (`internal/cli/modelscmd.go:406`, `requiredWords` `:464-470`). The owner's docs commit
  `12240d6` does not touch the guide (it changes `README.md`, `docs/README.md`, `docs/architecture.md` and three other guides), and 0074's
  uncommitted edit of the guide (read 2026-11-29) adds thinking-level text at `:40-64` but no `limit` line.
* **F17 (item 9, FU1).** `writeTitle` returns at a failed call before it writes the usage entry (`acpserver/title.go:201-209`), and
  `TestTitleFailure`'s `error` case expects 0 entries (`acpserver/title_test.go:328-351`), so tokens a failed title spent are in no total.
  A failed turn's usage does count (`0070-MADR-keep-a-failed-partial-reply-and-log-stream-health-per-call.md` G28). `acpserver/title.go` is
  being changed by 0074, so this item builds after 0074 is committed.
* **F18 (item 10).** 0072-PLAN Phase 2b pass 2, row S1 (`0072-PLAN-keep-a-refreshed-models-dev-copy-on-disk.md:1254`, `:1272-1275`), hands
  the session's document to the `Discover` hook; commit `101c6bb` added `acpserver/discoverdata_test.go`
  (`TestDiscoverReadsSessionModelData_0072`) and `TestAgentHooksReadSessionData_0072`.

## Decision Drivers

* The owner's ruling: every item under the heading is cleared in this program, in one record.
* A leaked folder costs about 32 MB per package run (F3); the fix must hold on every host, and a check must make the next leak loud.
* Mechanical items with one right answer are decided here; behaviour questions go to the owner (O1 to O3).
* No assertion is loosened and no bound is widened to make a test pass (T1 keeps acptest's 5 s).

## Considered Options

For the leak (the other decided items have one right answer, stated with their rows):

* **A. Remove the build directory in `TestMain` after `m.Run`, and make the isolation check fail on any entry left in its temp roots.**
* **B. Build per test into `t.TempDir()`.**
* **C. Build into a fixed, reused path under the user's cache, keyed by the source.**

## Decision Outcome

Chosen option: "A", because the binary must outlive the test that built it (it is shared by every test of the package), so only the
package's end can remove it, and `TestMain` is that end; and because only a check over the temp roots catches the next helper that forgets.

### State table

| Row | Condition | Status | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- | :--- |
| L1 | A package run in which a test built the binary (`acpserver`, `internal/cli/complete`) | decided | `buildGobble` records its directory in a package variable as soon as `os.MkdirTemp` returns, before the build; `TestMain` runs `m.Run()`, then removes that directory, then exits with the run's code. `internal/cli/complete` gains a `TestMain` for it | the extended check (C1) over the suite reports 0 entries; red at the base (F3) | LP1: `TestMain` exits without the removal: C1 names `gobble-acp-test-*` |
| L2 | A package run in which no test built the binary (a `-run` filter, `-short`) | decided | nothing to remove; the exit code is the run's | `TestRemoveBuildDir_0077/none` (each package): an empty directory name returns the code unchanged and calls no removal | LP2: remove called with an empty name: the case fails |
| L3 | The removal fails (on Windows, a file still held) | decided | the error is printed on standard error and the package exits 1 when the run had passed; a failing run keeps its code. Not swallowed | `TestRemoveBuildDir_0077/remove_fails`: a remove that errors turns code 0 into 1 and keeps 1 as 1 | LP3: the error ignored: the case fails |
| L4 | The build fails | decided | the directory is recorded before the build (L1), so it is removed too; the package fails as today | the check (C1) on a scratch clone whose `cmd/gobble` does not compile: the binary tests fail and 0 entries are left | LP4: the directory recorded only after a good build: 1 entry left |
| L5 | A run killed before `TestMain` resumes (the `-timeout` panic, a signal) | ~~out of scope~~ *(Amendment 1: decided by the owner's sweep, row L7)* | Go runs no code after such an end; the directory (one binary) stays. The check (C1) reports it on any run where it happens, and the check runs the suite with `-timeout=20m` (`scripts/check_test_isolation.py:77`) | none: no in-process hook exists | none |
| L6 | The other repositories' patterns (F5) | out of scope | recorded in the follow-ups list for ocp-login, ocp-login-macos, mcp-server-magictools and magic-cli-remote; not built here | none | none |
| C1 | Any directory or file left directly in the check's `TMPDIR` root or `GOTMPDIR` root after both modules' runs | decided | `check_test_isolation.py` lists each as `FAIL left behind: TMPDIR: <name>` (or `GOTMPDIR:`), after the count line `== entries left in the temp roots: N`, and exits 1 | red at the base: the scratch run of 2026-11-29 printed `FAIL left behind:` for `gobble-acp-test-848849238` and `gobble-complete-test-317811068`, exit 1 (its label was then the root's directory name, since changed to `TMPDIR:`); green with L1: `== entries left in the temp roots: 0`, exit 0 | CP1: the leftover list computed but not failed: the base run exits 0 |
| C2 | Nothing left | decided | `== entries left in the temp roots: 0`; the exit is decided by the other checks as today | the green run above | covered by CP1's pair |
| C3 | `--keep` | decided | the report is the same; the roots are kept as today | the PLAN's run with `--keep` on the base shows the two names and the kept root | none: the report path does not read `--keep` |
| C4 | The isolation check's docs | decided | the script's docstring (`:18-22`), `docs/architecture.md:234-242` and CI's comment (`.github/workflows/ci.yml:130-135`) name the new failure | docs rows | none |
| P1 | `/model`'s count, one model of one provider | decided | "1 model" (`countModels`, `:491`), through a `plural(n int, unit string) string` of `acpserver`'s own, written as `internal/cli`'s | `TestPluralCounts_0077/one_model` | PP1: `:491` back to `"%d models"`: "1 models" |
| P2 | several models of one provider | decided | "N models", unchanged | `acpserver/commands_test.go:345`, unchanged | none |
| P3 | several providers | decided | "N models from K providers" through `plural` for both; K is never 1 here (F7); zero gives "0 models from 0 providers", unchanged | `TestPluralCounts_0077/two_providers` | none: no reachable singular |
| P4 | `/session` after one tool call and its one result | decided | `Tools: 1 call, 1 result` | `TestPluralCounts_0077/one_call` | PP2: the calls word back to `calls`: "1 calls" |
| P5 | `/session` with none, or several | decided | `Tools: 0 calls, 0 results`, `Tools: 2 calls, 2 results` | `TestPluralCounts_0077/no_calls`, `…/two_calls` | PP3: `plural` returns the singular for 0: the case fails |
| P6 | The record that showed "1 calls" | decided | `0025-PLAN-provider-choice-and-auth.md:340` is history and stays | none | none |
| S1 | `signin_test.go:591`, `:620` | decided | the comments name `listensSince`, as the code at `:604` asks | `git grep -n -w listensHere -- llm/provider` lists only `listens_test.go` | none: comments |
| S2 | 0068-MADR W2 (`:165`) and W3 (`:166`) | decided | a dated annotation in each cell: "(2026-11-29, 0077-MADR S2: since pass 2 the test asks `listensSince`; see `:324-325`.)" The text stays | the PLAN's read of both cells | none |
| S3 | `listensHere` elsewhere | decided | unchanged: the helper and W15 use it by that name | none | none |
| B1 | A record that points at the branch to find `1406bd6` (F10's six) *(Amendment 1: and `docs/README.md:82`, `:125`, row B3)* | decided | one dated note at each record's first such mention: "(2026-11-29, 0077-MADR B1: the branch was deleted on 2026-11-28; `1406bd6` is kept by the annotated tag `archive/wip-0031-p4b2`, here and on origin.)" | every record that names the branch also names the tag: two `git grep -l` lists over `docs/decisions` compared | BP1: one note left out: the lists differ |
| B2 | The follow-ups list's own wording (0051-PLAN only) | decided | B1 covers 0051-PLAN and the five others the list did not name | as B1 | as B1 |
| M1 | A refresh the run's context ends after the guards passed and before the save (`modeldata.go:367`) | ~~**open (O1)**~~ *(Amendment 1: ruled; rows M2 to M4)* | | | |
| W1 | `writePrivate`'s durability | ~~**open (O2)**~~ *(Amendment 1: ruled; rows W2 to W5)* | | | |
| T1 | `TestAuthenticateCancelAfterSaveTellsTheAgent` ends while the client's form may still be open (F12 to F15) | decided | after `Signed`, the test waits, as its siblings do, for the client to see the form end: `waitUntil(t, "the open form to be cancelled", func() bool { return e.client.endedCount() == 1 })`. No production change; acptest's 5 s and the SDK are unchanged | the amended test, and `-race -count=500 -run '^TestAuthenticateCancelAfterSaveTellsTheAgent$'` on the Linux machine through `run-on-host --race`: 500 of 500 pass. Red: F14 (c), re-run at the phase's base | TP1 (on test support, as no production line decides it): `acptest.Connect`'s agent writer holds each `$/cancel_request` 50 ms; without the wait the test fails `pair.go:64` every run, with it it passes (F14 (c), measured 2026-11-29). See the note below |
| T2 | Lengthening acptest's `closeTimeout` past the SDK's drain | out of scope | rejected: it would hide a handler that outlives its connection, which 0031-MADR D5 makes a failure | none | none |
| G1 | `choosing-a-model.md`'s `models info` example | decided | it gains the `limit` line where `modelInfo` prints it, copied from `gobble models info anthropic/sonnet` run at the phase's base (isolated home, the test model data); other drift in the example is fixed with it | the example's lines, in order, equal the binary's (the PLAN's comparison) | none: docs |
| U1 | A title call that fails (0074 FU1) | ~~**open (O3)**~~ *(Amendment 1: ruled; rows U3 to U8)* | | | |
| U2 | `minimal` sent as `low` (0074 FU3) | closed by 0074 | 0074-MADR R18 and `TestReasoningForListed_0074`; this record's Phase 0 records 0074's commit | 0074's | 0074's |
| X1 | The `Discover` hook read the current document (0072) | closed | `101c6bb`; 0072-PLAN S1 | `TestDiscoverReadsSessionModelData_0072`, `TestAgentHooksReadSessionData_0072` | 0072's |

*T1's plant.* The change is the test's own synchronisation, so no production line can turn it red; TP1 plants the window instead. The program
brief asks every plant to be a production change; this row is the stated exception, and the owner may rule otherwise. *(Amendment 1: the
owner ruled "Both": TP1 stays in `acptest` as an owner-approved exception, and the 500-run `-race` check runs on the Linux machine before
and after the fix; row T3.)*

### Open cases

**O1. The in-memory document after an interrupted refresh (M1).** The context ends after the guards and before the save.

1. **Recommended: keep nothing, as the function's comment says.** Move `SetCurrentModelData(got)` after the context check, so a cancelled
   refresh leaves the current document as it was. Cost: one moved line, `TestModelsRefreshCmd_0072/interrupted` (`internal/cli/modeldatarun_test.go:903`, M46's test) also asserts the
   current document is unchanged, one plant (the line moved back). Readers in the ending run keep the old document.
2. **Keep the behaviour; correct the comment.** "Keeps nothing on disk; the download is current for the rest of this run." Cost: a comment
   and a dated note under M46; a run that is ending may read a document that was never saved.
3. **Keep the behaviour and the comment as they are; record the window.** Cost: none in code; the comment stays false.

**O2. `writePrivate`'s durability (W1).** A crash after the rename may leave an empty or old file on some file systems.

1. **Recommended: sync the file before the rename and the directory after it,** through a `SyncDir` exported from `internal/fsx` (the
   existing `syncDir`, a no-op on Windows), keeping `writePrivate`'s owner-only mode and its other behaviour. Cost: about ten lines, a
   test seam that records the two syncs, one plant per sync; a few milliseconds per write of the recent-models list.
2. **Replace `writePrivate` with `fsx.WriteFileMode(path, data, 0o600)`.** Cost: the four callers move; an existing file keeps its own mode
   (a `0644` file stays `0644`), symlinks are followed, and Windows renames retry; each is a behaviour change to state and test.
3. **Record it as a limit:** these files are conveniences, and a lost last write is re-made by the next run. Cost: a comment; no sync.

**O3. A failed title's usage (U1, 0074 FU1).**

1. **Recommended: write the usage the failed call reported, when any count is non-zero,** as a `title` usage entry, as a failed turn's usage
   counts (0070 G28); a call that reported none writes nothing. Cost: ~~`titleCall` returns the usage it saw with its error~~ *(Amendment 1:
   wrong; `titleCall` already returns its usage with its error, 0074's `title.go:215`, `:248-278`; only `writeTitle` changes, and the first
   attempt's usage must survive the resend loop, `:250-256`)*; `TestTitleFailure` gains `error_after_usage` (1 entry) and keeps `error` (0);
   one plant. Builds after 0074.
2. **Keep it: a failed title writes nothing.** Cost: a sentence in the README's titles paragraph; tokens of failed titles stay uncounted.
3. **Write an entry for every failed title, zeros included,** so the failure shows in the session file. Cost: zero-token entries in session
   files; the same test change as option 1 plus the zero case.

### Consequences

* Good, because a suite run on any host leaves no binary behind, and the check that already runs in CI's `test-isolation` job fails on the
  next leak, naming it.
* Good, because the 0051 flake's likely cause is named, its mechanism reproduced deterministically, and the fix matches the file's other
  tests; Phase 2's 500 `-race` runs on the Linux machine are the confirmation.
* Bad, because a killed run still leaves one directory (L5); the check reports it only when it happens inside the check's own run.
* Neutral, because the other repositories' leaks stay until their own records (L6).

### Confirmation

The PLAN's gates: the extended check red at the base and green after Phase 1 on this Mac and the Linux machine; every row's test; every
plant caught on a scratch clone; `make check-records` and `make markdownlint`; `code-reviewer` on each phase's diff.

## Pros and Cons of the Options

### A. `TestMain` removes the directory; the check fails on leftovers

* Good, because one build per package run is kept (the binary takes seconds to build).
* Good, because the removal is the package's last act, after every test that runs the binary.
* Bad, because a killed run skips it (L5).

### B. Build per test into `t.TempDir()`

* Good, because `testing` removes it, even for a failed test.
* Bad, because each binary test builds `cmd/gobble` again (three call sites, several builds per run under `-count`), slower on every host.

### C. A fixed, reused build path under the user's cache

* Good, because a killed run leaves nothing new.
* Bad, because a stale binary from another checkout or commit can be run; keying it by the source is a new mechanism to build and test.
* Bad, because it writes outside the temp roots, which the isolation check exists to forbid.

## More Information

### Evidence index

| Claim | Source |
| :--- | :--- |
| The two leaking helpers | `acpserver/binary_test.go:25-45`; `internal/cli/complete/binary_test.go:17-37`; `acpserver/testmain_test.go:18-29` |
| One leftover per package run, 32 MB | `<scratch>/fu-gobble-cli/probe-complete.log`, `probe-acp.log`; `du` of the leftover |
| No other leftover at `12240d6` | `<scratch>/fu-gobble-cli/suite-root.log` (exit 0), `suite-acpext.log` (exit 0); the two temp roots listed after |
| The check's red and green | `<scratch>/fu-gobble-cli/check-red.log` (exit 1), `check-green.log` (exit 0); `patch_clone.py` applied the proposed change |
| The check skips the temp roots | `scripts/check_test_isolation.py:104-117`, `:160-163` |
| Other repositories' patterns | ocp-login `internal/selfupdate/verify_test.go:167`; ocp-login-macos `:137`; magictools `internal/handler/common_test.go:14`, `internal/config/main_test.go:27`, `:31`, `:71`; magic-cli-remote `internal/provider/codex/sandbox_health.go:104` |
| The flake's two failures | `<scratch>/b0072p2/logs/gate-preflight-linux-round2a.log:37-38`; `gate-preflight-linux-2b2-round1.log:32-33` |
| The two 5 s bounds | `acpclient/acptest/pair.go:16`, `:54-66`; acp-go-sdk2 `v1.36.0` `connection.go:23`, `:1759`, `:1776-1793` |
| The cancel is sent later | acp-go-sdk2 `v1.36.0` `connection.go:2884-2886`, `:3068`, `:2960-2985` |
| The window and the reproduction | `<scratch>/fu-gobble-cli/probe-flake.log`, `probe-flake2.log`, `probe-flake3.log`, `probe-flake4.log`; the probes in `probe0077_test.go.txt`; `plant_tp1.py`, `tp1-unfixed.log`, `tp1-fixed.log` |
| The siblings wait | `acpserver/authsignin_test.go:711`, `:1330`, `:1346`, `:1682` |
| Plurals | `acpserver/commands.go:327`, `:485-494`; `internal/cli/modeldatarun.go:427-433` |
| Stale `listensHere` | `llm/provider/signin_test.go:591`, `:604`, `:620`; 0068-MADR `:165-166`, `:324-326` |
| The interrupted download | `internal/cli/modeldata.go:335-381`; 0072-MADR `:216-217`, `:409`, `:432` |
| The deleted branch and the tag | `git ls-remote origin` (2026-11-29): `refs/tags/archive/wip-0031-p4b2` peeled to `1406bd6`, no `wip/` head; F10's lines |
| `writePrivate` | `internal/cli/choice.go:270-288`; `internal/fsx/write.go:182`, `:195-205`; `write_unix.go:20-31` |
| The guide | `docs/guides/choosing-a-model.md:62-71`; `internal/cli/modelscmd.go:396-420`, `:464-470`; `git show --stat 12240d6` |
| The failed title | `acpserver/title.go:201-209`; `acpserver/title_test.go:328-351`; 0074-MADR `:52-55`, `:177-178` |
| `Discover` closed | 0072-PLAN `:1254`, `:1272-1275`; `git log --diff-filter=A -- acpserver/discoverdata_test.go`: `101c6bb` |

## Amendment 1 (2026-11-29): the owner's rulings and the missing-cases review

The missing-cases review of record pass 1 returned NOT YET. The owner's rulings (2026-11-29), quoted exactly with their option text:

* **Leftovers (review A2):** "Sweep old leftovers at the next run (Recommended)": "Before tests start, remove gobble's own test-build folders
  older than 24 hours."
* **Plurals (A4):** "Fix both in this record (Recommended)": `internal/cli/personalitycmd.go:276` and `internal/cli/sessions.go:213`.
* **O3:** "Record the usage it reported (Recommended)": "Write the tokens a failed title used when non-zero (including an earlier attempt
  before a resend, and a title cut off when the session ends), like a failed turn already does."
* **O1:** "Keep nothing from an interrupted download (Recommended)".
* **O2:** "Sync the file and its folder (Recommended)".
* **T1's plant:** "Both": TP1 stays in `acptest`, and the 500-run `-race` check runs on the Linux machine.

Mechanical, from the review: A1 (a Windows-retryable removal error is retried), A3 (B1's check covers `docs/`), A8 (the `shells`-tagged
run). Line numbers are `12240d6`'s, except U3 to U8's, which are 0074's uncommitted `acpserver/title.go` (read 2026-11-29) and are
re-grounded at 0074's commit. 0074 is in its third pass and uncommitted: rows U3 to U8 build only after it is committed.

### Rows

| Row | Condition | Status | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- | :--- |
| L3b | The removal fails with an error Windows reports for a file another process still holds (`ERROR_ACCESS_DENIED`, `ERROR_SHARING_VIOLATION`) | decided | retried with growing pauses for up to 2 s, as `fsx`'s rename (`internal/fsx/write.go:207-210`, `:225-236`) and `testing`'s own temp removal do; then L3. The predicate is `fsx`'s `transient` (`internal/fsx/rename_windows.go:11-13`; false elsewhere, `rename_other.go:6`), exported as `fsx.Transient`; `removeBuildDir` takes it and the window as parameters, so the test runs on every OS | `TestRemoveBuildDir_0077/retries`: a remove that fails twice with an error the passed predicate calls retryable, then succeeds: the directory is gone and the code unchanged | LP6: no retry: the code becomes 1 |
| L7 | Before `m.Run`, a directory in the temp directory named with the package's own prefix and `os.MkdirTemp`'s digits (`gobble-acp-test-<digits>` in `acpserver`, `gobble-complete-test-<digits>` in `internal/cli/complete`) whose modification time is more than 24 h before now | decided | `TestMain` removes it (the owner's ruling) | `TestSweepOldBuildDirs_0077` (each package), on a `t.TempDir()` root passed in: a directory aged 25 h by `os.Chtimes` and a fresh one; only the old one is gone | LP7: the age check dropped: the fresh one goes |
| L7b | The same, younger than 24 h (another run's, perhaps still running) | decided | kept | as L7 | as LP7 |
| L7c | An entry that is a file, or a name that is not the package's prefix and digits (the other package's prefix, another repository's) | decided | kept | `TestSweepOldBuildDirs_0077/others_kept` | LP8: the match widened to any `gobble-` name: the other package's old directory goes |
| L7d | Removing an old leftover fails | decided | the error is printed on standard error and the run goes on: the folder is not this run's, and failing every later run on it would block the suite. The next run tries again | `TestSweepOldBuildDirs_0077/remove_fails`: an injected remove error is written to the passed writer, and the sweep returns | LP9: the error dropped unprinted: the case fails |
| L5 (amended) | A run killed before `TestMain` resumes | decided | its directory stays until the next run of that package with the same temp directory, 24 h on (L7); C1 reports it in the check's own run | L7's test | L7's plants |
| L8 | `make completion-shells` (`-tags shells`, `shells_test.go:1`) | decided | the new `TestMain` carries no build tag, so the tagged run removes its binary as the plain run does | on each host, `TMPDIR` (and `TMP`, `TEMP` on Windows) set to a fresh scratch directory, listed before and after `make completion-shells`: no entry after | LP1's change: an entry after |
| P7 | `gobble personality check`'s summary (`internal/cli/personalitycmd.go:276`) with one problem, personality or prompt | decided | "1 problem", "1 personality yours or changed", "1 prompt"; plurals otherwise, through `pluralWord(n int64, one, many string)` beside `plural` (`internal/cli/modeldatarun.go:427-433`), since "personality" is irregular; `plural` calls it. `personalitycmd_test.go:167` (0 and 2) unchanged | `TestPluralCounts_0077/personality_one` (`internal/cli`) | PP4: the line back to its fixed words |
| P8 | The line session's resume line (`internal/cli/sessions.go:213`) for one message | decided | "resumed <title> (1 message)"; `sessions_test.go:349` and `slash_test.go:148` (2 messages) unchanged | `TestPluralCounts_0077/resumed_one` (`internal/cli`) | PP5: the line back to `(%d messages)` |
| M2 | The refresh's context ends after the guards and before the save (O1) | decided | neither `out.Data = got` (`internal/cli/modeldata.go:366`) nor `provider.SetCurrentModelData(got)` (`:367`) runs: both move after the context check (`:368-374`); the result is `canceled` | `TestInterruptedRefreshKeepsNothing_0077` (`internal/cli`; the cancel at `modelDataGuarded`): `out.Data` is nil, the current document is the one before the refresh, the result `canceled` | PM1: `:367` back before the check: the current-document assertion fails; PM2: `:366` back: the `out.Data` assertion fails |
| M3 | `gobble models refresh`'s line for that outcome (`refreshWords`, `internal/cli/modelscmd.go:124-160`) | decided | its `canceled` branch (`:133-134`) answers before `out.Data` is read (`:144`), so nothing new is reported | the same test: `refreshWords(out)`'s error is "model data: could not fetch …: canceled; …" | none: the branch order is unchanged |
| M4 | The comments | decided | `:336-337` ("keeps nothing it fetched") is now true; `:367`'s "(M69)" comment moves with its line | docs rows | none |
| W2 | `writePrivate` writes (O2) | decided | the temporary file is synced before it is closed, renamed over the target, and the directory synced after, through `fsx.SyncDir` (the existing `syncDir` exported: `write_unix.go:20-31`, a no-op on Windows, `write_windows.go:26`); its owner-only mode is kept | `TestWritePrivateSyncs_0077/order`: a seam records file sync, rename, directory sync in that order | PW1: the file sync dropped; PW2: the directory sync dropped |
| W3 | The file sync fails | decided | as `fsx` (`write.go:171`, `:177-180`): the temporary file is removed and the error returned; the target is unchanged | `…/file_sync_fails` | PW3: the temporary file left |
| W4 | The directory sync fails after the rename | decided | as `fsx` (`write.go:182`): the error is returned; the target already holds the new content. Callers handle it as today: the recent-models list warns (`internal/cli/choice.go:187`), the kept listing ignores it (`:267`), `observation.go:205` and `refusal.go:92` as today | `…/dir_sync_fails` | PW4: the error dropped |
| W5 | Windows refuses the rename because another process holds the target | decided | unchanged: under this option `writePrivate` keeps `os.Rename`, with no retry, and returns the error | none: behaviour unchanged | none |
| U3 | A title call fails after its stream reported a usage with any non-zero count (O3) | decided | a `title` usage entry with that usage, priced, as a failed turn's counts (0070 G28); then the failure is logged as today. Only `writeTitle` changes: `titleCall` already returns the usage with its error (0074's `title.go:215`, `:248-278`) | `TestTitleFailure/error_after_usage`: one entry, the reported counts | PU1: no write on failure |
| U4 | A title call fails with no usage, or all counts zero | decided | no entry, as today | `TestTitleFailure/error` (0 entries, unchanged) | PU2: the non-zero guard dropped: 1 entry |
| U5 | The first attempt is refused with a smaller cap stated (`Observed`) after reporting usage, and the title is sent again (0074's `:271-277`) | decided | the first attempt's usage is kept across the loop, whose `usage` is declared per pass (`:250-256`), and written as an entry of its own, then the second attempt's as U3, U4 or a success; one entry per call, as each call is logged on its own | `TestTitleUsageEachAttempt_0077`: two entries, the first attempt's counts then the second's | PU3: the first attempt's usage dropped: one entry |
| U6 | The session closes while the title streams, after usage was reported (`closeTitle` cancels: `acpserver/title.go:155-170` at `12240d6`, `:159` in 0074's) | decided | the entry is written under `context.WithoutCancel` before the log closes, since `closeTitle` waits for the title, up to `closeWait` | `TestTitleUsageOnClose_0077`: the fake reports usage, then waits on its context; `session/close`; one entry in the file | PU4: the write under the cancelled context: no entry |
| U7 | A title cut at its output limit | decided | unchanged: its usage is written and the title discarded (0071-MADR P30) | `TestTitleCutDiscarded_0071`, unchanged | none |
| U8 | 0074 is uncommitted (third pass) | decided | U3 to U7 build only after 0074 is committed; their lines are re-grounded at that commit first | the PLAN's Phase 0 | none |
| B3 | `docs/README.md:82` (0031-PLAN's row) and `:125` (0052-PLAN's row) name the branch (review A3) | decided | each row's status cell gains "branch deleted 2026-11-28; tag `archive/wip-0031-p4b2`"; B1's check runs over `docs/`, not `docs/decisions` | `git grep -l 'wip/0031-p4b2-chatgpt-plan' -- docs` equals `git grep -l 'archive/wip-0031-p4b2' -- docs` | BP1, over `docs/` |
| T3 | The 0051 flake on the Linux machine (the owner's "Both") | decided | TP1 stays in `acptest` as an owner-approved exception; `-race -count=500` of the test runs on the Linux machine through `run-on-host --race` before the fix (result recorded, whatever it is) and after it (500 of 500) | the two runs | TP1 |

## Amendment 2 (2026-11-29): facts the build changed

Build pass 1 (0077-PLAN's execution record) changed no decision. It changed these stated facts:

* **Two names (L3b, W2).** revive's `confusing-naming` refuses an exported name that differs from an unexported one only by its capital,
  so `fsx.Transient` is `fsx.IsTransient` and `fsx.SyncDir` is `fsx.SyncDirectory`. Both wrap the existing `transient` and `syncDir`.
* **PU4's form (U6).** `s.append` does not read its context, so writing under the cancelled context (the plant as stated) still writes.
  PU4 is instead a return before the writes once the title's context has ended. `TestTitleUsageOnClose_0077` catches it.
* **Test seams.** P4 and P5 test `toolsLine`, which `/session` now calls; P7 tests `personalitySummary`, which `gobble personality check`
  now calls. Both functions are new, so their red comes from PP2 to PP4. P1's red comes from `countModels` at the base.
* **G1.** Offline, the built binary prints `limit     required on its wire` for `anthropic/sonnet`, between `thinking` and `cost`. Its
  other lines depend on the model data, which a run with no copy does not have, so the guide's other lines are unchanged. A sentence after
  the example says what `limit` means.
* **B1 and B3.** In 0052-MADR the branch is first named in the front matter. The note goes after the first mention in the body instead
  (`:17`).

## Amendment 3 (2026-11-29): the shells suite's stale expectation, ruled into this record

Build pass 1 found that `TestShells/zsh` fails at the base, `04a46c8`:
`shells_test.go:213: case 2: _describe got ["x\\:default" … "x\\:max"], want ["x\\:off" … "x\\:xhigh"]`. 0074 added `default` and `max` to
`--thinking`'s completions (`internal/cli/completion.go:51`), and the `shells`-tagged suite was not updated with it.

The owner's ruling, quoted exactly: "Fix it in 0077 (Recommended)". The option's text: "Add a row to 0077 for the updated expectation
(with a plant); it ships in the same commit."

Every case of that suite was checked. Only zsh's case 2 lists the levels (`internal/cli/complete/shells_test.go:196`, `:204`). The bash,
fish, pwsh and Windows PowerShell cases name no thinking level, and they passed in pass 1 on WSL, on the Windows laptop and on this Mac.

| Row | Condition | Status | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- | :--- |
| K1 | zsh completes `--model x:` | decided | `_describe` is given `--thinking`'s eight levels, escaped, in `thinkingLevels`' order: `x\:default`, `x\:off`, `x\:minimal`, `x\:low`, `x\:medium`, `x\:high`, `x\:xhigh`, `x\:max`. The suite's expectation is updated to them; production is unchanged | `TestShells/zsh` (`make completion-shells`, `shells` tag; this Mac, the host with zsh) | KP1: `thinkingLevels` back to the list before 0074: `shells_test.go:214: case 2: _describe got ["x\\:off" … "x\\:xhigh"], want ["x\\:default" … "x\\:max"]` |

## Amendment 4 (2026-11-29): pass 3, the review's missing tests

The code review found the code correct against every row. It found three call sites or bounds that no test held. The owner's word,
quoted exactly: "Approve pass 3, delta check after (Recommended)". No decision changes; these rows add tests and plants.

| Row | Condition | Status | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- | :--- |
| L3c | An error that stays retryable for the whole window (L3b's bound) | decided | the retries stop when the window ends; then L3 applies: code 0 becomes 1 and the error is written | `TestRemoveBuildDir_0077/retry_bound` (each package), with a 20 ms window. It runs the removal in its own goroutine and fails at 5 s rather than hanging | LP10: `\|\| time.Now().After(deadline)` removed from `builddir_test.go:47`: the case fails at 5 s |
| P4b | `/session`'s own text after a turn with one tool call and its result | decided | the line reads `Tools: 1 call, 1 result`: `cmdContext` writes it through `toolsLine` | `TestSessionToolsLine_0077` (`acpserver`; an unknown tool's call and its error result) | PP6: `cmdContext`'s line back to `Tools: %d calls, %d results` |
| C5 | Each `TestMain` calls the sweep (L7's call sites) | decided | before the suite, `check_test_isolation.py` puts in its `TMPDIR` root an empty `gobble-acp-test-1077` and `gobble-complete-test-1077`, each 25 hours old. A package whose `TestMain` does not sweep leaves its folder, which C1 then reports | `make check-test-isolation`: 0 entries left | LP11a and LP11b: the sweep call dropped from `acpserver`'s `TestMain`, then from `internal/cli/complete`'s. Each leaves its own folder: `FAIL left behind: TMPDIR: gobble-…-test-1077` |
