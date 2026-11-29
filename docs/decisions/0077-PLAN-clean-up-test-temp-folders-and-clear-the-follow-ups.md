---
status: complete
date: 2026-11-29
associated-madr: "0077-MADR-clean-up-test-temp-folders-and-clear-the-follow-ups.md"
---
<!-- markdownlint-disable MD013 MD024 MD033 MD036 MD060 -->

# Implement cleaning up the test binaries' temp folders, the leftover check, and gobble-cli's follow-ups

Associated MADR: [0077-MADR-clean-up-test-temp-folders-and-clear-the-follow-ups.md](0077-MADR-clean-up-test-temp-folders-and-clear-the-follow-ups.md)

*(2026-11-29: drafted while the MADR is `proposed` with O1, O2 and O3 open. Nothing here runs until the owner rules them, accepts the MADR,
approves this PLAN and says `proceed`. Phases 1 to 4 need no ruling; Phase 5 builds each open case as ruled.)*

*(2026-11-29, record pass 2: the owner ruled every open case (MADR Amendment 1). "Amendment 1" below adds steps to Phases 1 to 4 and
replaces Phase 5's options with the ruled rows. Phase 5's title-usage part waits for 0074's commit; 0074 is in its third pass.)*

*(2026-11-29: approved. The owner, quoted exactly: "Approved 0077 proceed". The base is `04a46c8` (0074 committed and pushed), so every
phase builds in pass 1.)*

## Goal

A suite run on any host leaves nothing in the temp directory; `make check-test-isolation` fails, naming it, when something does; the 0051
flake's cause is fixed in its test; and every other item under the follow-ups list's `## gobble-cli` heading is built, closed with its
evidence, or built as the owner rules.

## Scope

### In scope

* `acpserver/binary_test.go`, `acpserver/testmain_test.go`, a new `acpserver/builddir_test.go`; `internal/cli/complete/binary_test.go`, a new
  `internal/cli/complete/testmain_test.go` and `builddir_test.go` (MADR L1 to L4).
* `scripts/check_test_isolation.py` (C1 to C3).
* `acpserver/authsignin_test.go` (T1).
* `acpserver/commands.go`, a new `acpserver/plural.go` or a function in `commands.go`, a new test file `acpserver/plural_0077_test.go` (P1 to P5).
* Comments and records: `llm/provider/signin_test.go:591`, `:620` (S1); 0068-MADR `:165-166` (S2); the six records of MADR F10 (B1).
* `docs/guides/choosing-a-model.md`'s example (G1).
* As ruled: `internal/cli/modeldata.go` and its test (O1); `internal/cli/choice.go`, `internal/fsx` (O2); `acpserver/title.go`,
  `acpserver/title_test.go` (O3).
* Docs rows below; `docs/README.md`'s index rows (added by the coordinator at commit time).

### Out of scope

* MADR L5 (a killed run), L6 (the other repositories' patterns), T2 (acptest's bound), U2 (0074's), X1 (closed).
* Record 0074's and 0076's files, except where a phase below waits for 0074's commit.

## Implementation Steps

gobble has no `tools/plant.py`. Each plant is applied by a Python script in the scratch directory to a scratch clone at the phase's base plus
the phase's change, one production change per plant (T1's is the stated exception, MADR T1's note), and the failing line is quoted in the
execution record. No plant is applied to the shared tree.

### Phase 0: re-ground and order

1. Confirm at HEAD every line the MADR cites (Findings F1 to F18 and the evidence index); record drift in the execution record with the new
   line, and stop on a change of substance.
2. 0074 must be committed before Phase 3 (it changes `acpserver` files Phase 3's test file sits beside) and before Phase 5's O3 (it changes
   `acpserver/title.go`). Record 0074's commit as U2's evidence. Phases 1, 2 and 4 do not wait for it.
3. `git grep -n -e 'os.MkdirTemp' -e 'os.CreateTemp' -- '*.go'` again: a new test that writes to the default temp directory joins Phase 1 by a
   dated deviation entry, not silently.

### Phase 1: the build folders, and the leftover check (MADR L1 to L4, C1 to C4)

1. **Red first: the check.** Add `leftovers` to `scripts/check_test_isolation.py`: after both modules' runs and the strays report, list every
   entry directly in the `TMPDIR` root and the `GOTMPDIR` root as an indented `FAIL left behind: TMPDIR: <name>` (or `GOTMPDIR:`), after
   `== entries left in the temp roots: N`, and fail when N > 0 (C1, C2). Run it at the base, before the cleanup, through
   `~/.agents/skills/available-dev-hosts/scripts/run-heavy -- make check-test-isolation` on this Mac and
   `~/.agents/skills/available-dev-hosts/scripts/run-on-host --need linux -- make check-test-isolation` on the Linux machine: each must exit 1
   naming exactly `gobble-acp-test-*` and `gobble-complete-test-*`. Any other name is a stop.
2. **The cleanup.** In each package: `var buildDir string`, set in `buildGobble` right after `os.MkdirTemp` returns (L1, L4);
   `removeBuildDir(code int, dir string, remove func(string) error) int` returns `code` when `dir` is empty (L2), else calls `remove(dir)`
   and, on an error, prints it to standard error and returns 1 when `code` was 0 (L3). `TestMain` ends
   `os.Exit(removeBuildDir(m.Run(), buildDir, os.RemoveAll))`; `internal/cli/complete` gains that `TestMain`. Doc comments cite 0077-MADR L1.
3. **Tests.** `TestRemoveBuildDir_0077` in each package with cases `none` (L2: empty dir, the remove func fails the test if called) and
   `remove_fails` (L3: codes 0 → 1 and 1 → 1, the message written). New names take their red from LP2 and LP3.
4. **Green.** The check of step 1 again on both hosts: exit 0, `== entries left in the temp roots: 0`. Then
   `scripts/run-on-host --need windows -- make check-test-isolation` (L3's host: Windows holds a running binary; the tests that run it wait
   for it to exit first): exit 0 with 0 entries.
5. **L4.** On a scratch clone with the phase's change and `cmd/gobble` made not to compile (one syntax error in a scratch copy),
   `python3 scripts/check_test_isolation.py --run '^(TestBinaryCompletionMode|TestGobbleACPBinary)$'` through `run-heavy`: the binary
   tests fail, and the report shows 0 entries left.
6. **C3.** At the base (before step 2), the same filtered run with `--keep`: the two names are reported and the root is kept; remove the kept
   root afterwards by hand.
7. Docs step (rows below), the gates, `code-reviewer`.

**Plants (Phase 1).**

| Plant | Change | Caught by |
| :--- | :--- | :--- |
| LP1 | `acpserver`'s `TestMain` back to `os.Exit(m.Run())` | the check: `FAIL left behind: TMPDIR: gobble-acp-test-…`, exit 1 |
| LP2 | `removeBuildDir` calls `remove` with an empty name | `TestRemoveBuildDir_0077/none` |
| LP3 | `removeBuildDir` ignores `remove`'s error | `TestRemoveBuildDir_0077/remove_fails` |
| LP4 | `buildDir` set only after a good build | step 5's run: 1 entry left |
| CP1 | `leftovers` computed and printed, but `bad` not set | step 1's base run exits 0: the plant is caught when that run is expected to exit 1 |

### Phase 2: the 0051 flake (MADR T1)

1. **Red at the base.** In a scratch clone at the base, apply TP1 (`<scratch>/fu-gobble-cli/plant_tp1.py`: `acptest.Connect`'s agent writer
   holds each `$/cancel_request` line 50 ms) and run the unchanged test with `-count=5`: every run must fail
   `pair.go:64: acptest: a connection or its handlers did not stop within 5s of its pipe closing` at about 5 s. Quote it.
2. **The fix.** In `TestAuthenticateCancelAfterSaveTellsTheAgent`, after the `Signed` wait, add
   `waitUntil(t, "the open form to be cancelled", func() bool { return e.client.endedCount() == 1 })`, with a comment naming the SDK's
   later cancel and the 5 s drain (MADR F13).
3. **Green.** `~/.agents/skills/available-dev-hosts/scripts/run-on-host --need linux --race -- go test -race -count=500 -run '^TestAuthenticateCancelAfterSaveTellsTheAgent$' ./acpserver/`:
   exit 0. And `run-heavy -- go test -race -count=500 -run '^TestAuthenticateCancelAfterSaveTellsTheAgent$' ./acpserver/` on this Mac.
4. **TP1 caught** (the stated exception: a plant on test support, not on production): on a scratch clone with the fix, apply TP1 and run the
   test with `-count=20`: 20 of 20 pass; with the new wait removed, step 1's failure returns. Quote both.
5. Docs step, gates, `code-reviewer`.

### Phase 3: the plurals (MADR P1 to P5), after 0074's commit

1. **Red.** `TestPluralCounts_0077` (`acpserver/plural_0077_test.go`): `one_model` (`/model` with one model: `Models: 1 model`),
   `two_providers` (`N models from K providers`), `one_call` (`/session` after a turn with one tool call: `Tools: 1 call, 1 result`),
   `no_calls` (`Tools: 0 calls, 0 results`), `two_calls` (`Tools: 2 calls, 2 results`). At the base `one_model` and `one_call` fail on their
   assertions; quote them. `go test ./acpserver -run 'TestPluralCounts_0077'` on this Mac (one package).
2. **Code.** `plural(n int, unit string) string` in `acpserver`, as `internal/cli/modeldatarun.go:427-433`; `countModels` and the `Tools:`
   line use it.
3. Plants PP1 (`:491` back to `"%d models"`) → `one_model`; PP2 (`calls` hard-coded) → `one_call`; PP3 (`plural` singular for `n <= 1`) →
   `no_calls`.
4. Docs step, gates, `code-reviewer`.

### Phase 4: comments, records and the guide (MADR S1, S2, B1, G1)

1. **S1.** `llm/provider/signin_test.go:591` and `:620`: `listensSince`. Check: `git grep -n -w listensHere -- llm/provider` lists only
   `listens_test.go`.
2. **S2.** 0068-MADR `:165`, `:166`: the dated annotation of MADR S2, appended inside each cell.
3. **B1.** The dated note of MADR B1 after the first branch mention in 0031-PLAN, 0049-PLAN, 0051-MADR, 0051-PLAN, 0052-MADR and 0052-PLAN.
   Check: `git grep -l 'wip/0031-p4b2-chatgpt-plan' -- docs/decisions` and `git grep -l 'archive/wip-0031-p4b2' -- docs/decisions` list the
   same files (plus this pair, which names both). BP1: on a copy, one note removed: the lists differ.
4. **G1.** Build `cmd/gobble` once to a scratch path and run `gobble models info anthropic/sonnet` with an isolated home and the test model
   data (as `internal/cli/complete/binary_test.go:55-68`'s `isolatedEnv`, proxies closed); replace the guide's example (`:62-71` at
   `12240d6`; re-ground after 0074) with its lines, keeping the guide's `data` line form. Quote the output in the execution record.
5. Gates (`make check-records`, `make markdownlint`); a docs-only set is not sent to `code-reviewer`.

### Phase 5: the owner's rulings (MADR O1 to O3) *(2026-11-29: ruled; the options below are history, Amendment 1's Phase 5 is the step list)*

Each open case becomes rows in a dated MADR amendment before code, with tests and plants as the chosen option states:

* **O1 option 1:** move `provider.SetCurrentModelData(got)` after the context check; `TestModelsRefreshCmd_0072/interrupted` also asserts the
  current document is the one before the refresh. Red: that assertion fails at the base (the cancel seam is `modelDataGuarded`). Plant: the
  line moved back. Option 2: the comment at `:336-337` and a dated note under 0072-MADR M46. Option 3: a dated note only.
* **O2 option 1:** `fsx.SyncDir` exported (the existing `syncDir`); `writePrivate` syncs the file before `Close` and the directory after the
  rename; a test seam records the two calls; plants: each sync dropped. Option 2: the four callers on `fsx.WriteFileMode(path, data, 0o600)`,
  with rows for an existing file's mode, a symlink and Windows. Option 3: the doc comment only.
* **O3 option 1** (after 0074's commit): `titleCall` returns the usage seen with its error; `writeTitle` writes a `title` usage entry for a
  failed call whose usage has a non-zero count; `TestTitleFailure` gains `error_after_usage` (1 entry); plant: the write dropped. Option 2:
  the README's titles paragraph. Option 3: as option 1 with zero entries written, and a `zero` case.

### Docs rows to produce

* `scripts/check_test_isolation.py:18-22` — the docstring's list of failures gains the leftover entry (C4).
* `docs/architecture.md:234-242` — "It fails on any failing test, and on any file written above them" gains "or left in a temp root" (C4).
* `.github/workflows/ci.yml:130-135` — the job's comment names the leftover failure (C4).
* `acpserver/binary_test.go`, `internal/cli/complete/binary_test.go` — `buildGobble`'s doc comments say who removes the directory (L1).
* `acpserver/authsignin_test.go` — T1's comment.
* `llm/provider/signin_test.go:591`, `:620`; 0068-MADR `:165-166`; the six records of B1; `docs/guides/choosing-a-model.md` (S1, S2, B1, G1).
* As ruled: `internal/cli/modeldata.go:336-337` (O1); `internal/cli/choice.go:270-271` (O2); `README.md`'s titles paragraph (O3 option 2).
* `docs/README.md` — this pair's index rows (the coordinator). The follow-ups list (outside git) — each item struck with this record and
  its commit (the coordinator).
* Searched before each phase's docs step: `README.md`, `docs/README.md`, `docs/architecture.md`, `docs/guides/`, `.github/workflows/ci.yml`,
  `Makefile`'s comments, `scripts/`.

## Verification

* Exit criterion per phase: no blocker, every decided row tested, every plant caught, the docs rows returned.
* Per phase: the named single-package tests on this Mac; `make pre-add-check FILES="…"`; then the full gates through
  `~/.agents/skills/available-dev-hosts/scripts/run-heavy -- make preflight` (or `scripts/run-on-host` on the host `pick-host` prints);
  `make race` only through `scripts/run-on-host --race` (Linux runs on the Linux machine, never WSL); every `make check-test-isolation`
  through `run-heavy` or `run-on-host`, one heavy run per host at a time.
* `make check-records`, `make markdownlint`.
* `code-reviewer` on each phase's code diff before the coordinator stages.

## Rollout and Rollback

Test code, a check script, comments and records; no shipped behaviour changes except Phase 3's two strings and whatever O1 to O3 rule.
Rollback is the revert of a phase's commit. A leftover found by the check after this lands is a new follow-up, not a reason to loosen it.

## Amendment 1 (2026-11-29): the rulings and the review's cases

Added steps; each maps to MADR Amendment 1's rows, with the plants named there, applied as Phase 1's note says.

**Phase 1 adds:**

* L3b: `removeBuildDir(code, dir, remove, retryable, window)`; `TestMain` passes `os.RemoveAll`, `fsx.Transient` (the existing `transient`,
  exported) and 2 s. Test `TestRemoveBuildDir_0077/retries`; plant LP6.
* L7 to L7d: `sweepOldBuildDirs(root, prefix string, now time.Time, maxAge time.Duration, remove func(string) error, warn io.Writer)`, called
  by `TestMain` before `m.Run` with `os.TempDir()`, the package's prefix, `time.Now()`, 24 h, `os.RemoveAll` and standard error. Test
  `TestSweepOldBuildDirs_0077` (cases `old_removed_fresh_kept`, `others_kept`, `remove_fails`); plants LP7, LP8, LP9.
* L8: on this Mac, the Linux machine and the Windows laptop, with `TMPDIR` (and `TMP`, `TEMP` on Windows) at a fresh scratch directory,
  list it, run `make completion-shells`, list it again: no entry after; LP1 on a scratch clone leaves one. Through `run-heavy` here and
  `scripts/run-on-host --need linux` / `--need windows` there.

**Phase 2 adds (T3):** before step 2, `scripts/run-on-host --need linux --race -- go test -race -count=500 -run '^TestAuthenticateCancelAfterSaveTellsTheAgent$' ./acpserver/`
at the base: record its result, whatever it is. After the fix, the same: 500 of 500. TP1 stays in `acptest` on scratch clones only, as the
owner-approved exception.

**Phase 3 adds (P7, P8; `internal/cli`, needs no 0074 commit):** `pluralWord(n int64, one, many string)` beside `plural`, which calls it;
`personalitycmd.go:276` and `sessions.go:213` use them. `TestPluralCounts_0077` in `internal/cli` with `personality_one` and `resumed_one`,
red at the base; plants PP4, PP5. `go test ./internal/cli -run TestPluralCounts_0077` on this Mac (one package).

**Phase 4 adds (B3):** `docs/README.md:82` and `:125` gain the tag in their status cells; the B1 check's two `git grep -l` lists run over
`docs/`.

**Phase 5 (replaces the options above):**

1. **M2 to M4** (no 0074 dependency): move `out.Data = got` and `provider.SetCurrentModelData(got)` (`internal/cli/modeldata.go:366-367`)
   after the context check. `TestInterruptedRefreshKeepsNothing_0077`, red at the base on its `out.Data` and current-document assertions;
   plants PM1, PM2.
2. **W2 to W5** (no 0074 dependency): `fsx.SyncDir` exported; `writePrivate` syncs the file before `Close` (on an error: remove the
   temporary file, return the error), renames, then syncs the directory (an error is returned). A package seam for the two syncs.
   `TestWritePrivateSyncs_0077` (`order`, `file_sync_fails`, `dir_sync_fails`); plants PW1 to PW4.
3. **U3 to U7, after 0074 is committed:** re-ground 0074's `acpserver/title.go:215`, `:248-278`. `titleCall` keeps each pass's usage
   (`:250-256` declares it per pass) and returns the attempts' usages; `writeTitle` writes one `title` entry per attempt whose usage has a
   non-zero count, success or failure, before it returns the failure, under `context.WithoutCancel` as today. Tests
   `TestTitleFailure/error_after_usage`, `/error` (unchanged), `TestTitleUsageEachAttempt_0077`, `TestTitleUsageOnClose_0077`,
   `TestTitleCutDiscarded_0071` (unchanged); plants PU1 to PU4. `go test ./acpserver -run 'Title'` on this Mac.
   *(2026-11-29, pass 3: "whose usage has a non-zero count, success or failure" is too broad. A completed call always writes its entry,
   as before and as MADR U5 says, zeros included. The non-zero test applies only to a failed call: the first call of a resend, or a last
   call that failed. The code built in pass 1 does this.)*

**Docs rows added:** `internal/cli/modeldata.go:336-337`, `:367` (M4); `internal/cli/choice.go:270-271` (W2); `acpserver/title.go`'s
`writeTitle` comment and `README.md`'s titles paragraph, if it speaks of usage (U3); `docs/README.md:82`, `:125` (B3);
`internal/cli/complete/binary_test.go` and `acpserver/binary_test.go` comments name the sweep (L7).

## Execution Record

*(Empty until the owner approves this PLAN and says `proceed`.)* *(2026-11-29: approved; build pass 1 below.)*

### Build pass 1 (2026-11-29), every phase, base `04a46c8`

Scratch evidence is under `<scratch>/fu-gobble-cli/build/`. Nothing is staged.

**Phase 0.** `04a46c8` changes none of the lines the rows cite, except 0074's files, which match the lines read from 0074's working tree:
`acpserver/title.go:159`, `:186`, `:215`, `:248-278`, and `docs/guides/choosing-a-model.md` (its example moved to `:83-92`). The
`os.MkdirTemp` and `os.CreateTemp` census is unchanged. U2 is closed by `04a46c8`.

**Red at the base.**

* C1, red: `make check-test-isolation`, with only the extended script, exits 2 and names exactly the two leftover folders:
  * this Mac through `run-heavy`: `FAIL left behind: TMPDIR: gobble-acp-test-3286145355` and `…gobble-complete-test-2149788154`;
  * WSL `Ubuntu-24.04` through `run-on-host --need linux`: the same two names.
* T3, before the fix: on the Linux machine (`run-on-host --need linux --race`), `-race -count=500` failed 1 of 500 runs:
  `--- FAIL: TestAuthenticateCancelAfterSaveTellsTheAgent (5.07s)`,
  `pair.go:64: acptest: a connection or its handlers did not stop within 5s of its pipe closing`.
* Tests of existing code fail on their assertions at the base:
  * `title_0077_test.go:30`: `1 usage entries; want the refused call's and the resent call's`;
  * `title_0077_test.go:81`: `usage entries []`;
  * `title_test.go:356` (`TestTitleFailure/error_after_usage`): `0 usage entries; want 1`;
  * `modeldata_0077_test.go:30`: `the outcome holds the download …; want none`;
  * `:33`: `the current document is …; want the one before the refresh`.

**Code.**

* L1 to L8: `builddir_test.go` in `acpserver` and `internal/cli/complete`. The two files are identical except for the package and the
  prefix; complete's was written from acpserver's by a script. Also `TestMain` in both packages (new in `complete`), `buildDir` set in
  `buildGobble`, and `fsx.IsTransient`.
* C1: `scripts/check_test_isolation.py` (`leftovers`, the docstring).
* T1: `acpserver/authsignin_test.go` (the wait).
* P1 to P5: `acpserver/commands.go` (`plural`, `toolsLine`).
* P7, P8: `internal/cli` (`pluralWord`, `personalitySummary`, `resumedLine`).
* M2: `internal/cli/modeldata.go`.
* W2 to W4: `internal/cli/choice.go`, `fsx.SyncDirectory`.
* U3 to U6: `acpserver/title.go`.
* S1, S2, B1, B3, G1: the comments, records and guide.

**Plants: 32 caught, none missed.**

* Single-package plants (`plants.py`, each a one-line change on a scratch clone, then reverted): LP2, LP3, LP6, LP7, LP8, LP9, PP1 to PP5,
  PM1, PM2, PW1 to PW4 and PU1 to PU4. Each was caught by its own row's test (`plants.log`):
  * PP1: `plural_0077_test.go:22: got "1 models", want "1 model"`;
  * PU3: `title_0077_test.go:30: 1 usage entries`;
  * PW3: `writeprivate_0077_test.go:76: target "old", 2 entries`.
* The same six LP plants on `internal/cli/complete`'s copy: all caught (`plants-complete.log`).
* Check-level plants (`check_plants.py`, through `run-heavy`):
  * LP1: exit 1, `FAIL left behind: TMPDIR: gobble-acp-test-2545040939`.
  * L4: with `cmd/gobble` broken, three packages fail and `entries left in the temp roots: 0`.
  * LP4: the same broken build leaves 2 entries.
  * CP1 at the base: the check reports `ok` with two `FAIL left behind:` lines, which is a failure to fail, so the plant is caught.
  * TP1 with the wait: 20 of 20 pass. TP1 without the wait: 5 of 5 fail at `pair.go:64`.
* BP1 (`bp1.py`): on a copy of `docs/` the check passes over 9 files; with 0049-PLAN's note removed, it fails naming that file.

Three plants were reworded during the pass. LP6 and LP7, as first written, did not compile: a constant condition, and an unused
`deadline`. PU4, as stated in the MADR, was not caught, because `s.append` ignores its context; MADR Amendment 2 records the new form. Each
was re-run and caught.

**Green.**

* T3, after the fix: on the Linux machine, `-race -count=500` passed, exit 0 (`ok … acpserver 38.282s`).
* The suite on this Mac through `run-heavy`: `go test -count=1 ./...` exit 0, 38 packages `ok`; the `acpext` module exit 0.
* `make check-test-isolation`, extended, on the live code:
  * this Mac: exit 0, `entries left in the temp roots: 0`;
  * the Windows laptop: exit 0, 0 left;
  * Linux: see the deviations.
* Preflight:
  * this Mac: `make preflight`, "preflight passed";
  * the Linux machine (`run-on-host --need linux --race`): `make preflight race`, "preflight passed", no data race;
  * the Windows laptop: see the deviations.
* `make probe-conpty` on the Windows laptop: every `0063 case=… result=pass`.
* L8 (`shells_tmp_0077.py`: `TMPDIR` listed, `make completion-shells` run, `TMPDIR` listed again):
  * WSL `Ubuntu-24.04`: `L8 before: []`, exit 0, `L8 after: []`;
  * the Windows laptop: `before: []`, exit 0 (bash, pwsh, Windows PowerShell), `after: []`;
  * this Mac: `before: []`, `after: []`, but `make completion-shells` exits 2 (see the deviations).
* `make pre-add-check` over every changed Go file: exit 0, once two names were renamed (MADR Amendment 2).

**Deviations (2026-11-29).**

1. **revive `confusing-naming`.** `fsx.Transient` is now `fsx.IsTransient` and `fsx.SyncDir` is `fsx.SyncDirectory`. These are name
   changes only; recorded in MADR Amendment 2.
2. **Pre-existing on this Mac, not 0077's:** `TestShells/zsh` fails the same way at the base, `04a46c8`:
   `shells_test.go:213: case 2: _describe got ["x\\:default" … "x\\:max"], want ["x\\:off" … "x\\:xhigh"]`. It comes from 0074's new
   thinking levels. L8 still holds there: `TMPDIR` is empty after the run. This is a follow-up for 0074; nothing was changed here.
3. **Linux isolation check, first run (WSL):** `TestSettledWaitsForAStaleListing` failed once (`choice_test.go:282: not settled once
   claude's listing ended`), and 0 entries were left. `-count=20` of that test on WSL passed 20 of 20 at the base and 20 of 20 with this
   change. The Linux race preflight, which includes `internal/cli`, passed. The check's second run, on WSL `Ubuntu-24.04`: exit 0,
   no failing test, `entries left in the temp roots: 0`. A one-off timing failure under load; recorded as a follow-up, not built.
4. **Windows preflight failed twice, each time on a different tool's runtime error.**
   * Pass 1: `check_records.py` raised `TypeError: 'tuple' object is not an iterator` inside `enumerate`.
   * Pass 2: check-records passed, then markdownlint raised `TypeError: construct.tokenize.call(...) is not a function`.
   * Run alone on the laptop, both pass, with this change and at the base.
   * The same session's copies to the laptop also failed once with a Python `TypeError`.
   * Every preflight step has passed on that host, but no single run has passed end to end. Under the stop rule, no third run was made.
     The options are in the hand-back.

### Build pass 2 (2026-11-29): K1, and the laptop

The owner's rulings: "Fix it in 0077 (Recommended)" (MADR Amendment 3, row K1), and "Check the laptop's Python/Node, then rerun".

**K1.** `internal/cli/complete/shells_test.go:204` now expects `--thinking`'s eight levels.

* `make completion-shells` on this Mac: `TestShells` passes (zsh, bash, bash 3.2).
* KP1, on a scratch clone, puts `thinkingLevels` back to the old list. It is caught:
  `shells_test.go:214: case 2: _describe got ["x\\:off" … "x\\:xhigh"], want ["x\\:default" … "x\\:max"]`.
* `make pre-add-check` on the file: exit 0.
* The text gates on a fresh clone: check-records, markdownlint, denyscan and the redact dry run all exit 0, "would edit 0".
* Deviation 2 of pass 1 is closed by K1.

**The laptop, read over ssh; nothing was changed there.**

* One Python 3.14.10 and one Node v26.13.0. `python` resolves to the Python install manager's `bin`, ahead of the WindowsApps alias,
  and `py -0p` lists only that install. `npx` resolves to `Program Files/nodejs`.
* The install files date from 2026-10-28 (Node) and 2026-10-30 (Python), so neither was updated during a run.
* Defender real-time protection is off.
* No WHEA hardware-error event in two days.
* Application Error events: `RUXIMICS.EXE` and `RUXIMIH.exe` access violations (c0000005) on 11-27 and today at 06:32, before these runs.
* The laptop's queue is empty now. Every run this session had its own copy directory: the leases differ.
* The start and finish times show that no two queued runs overlapped, and both failing preflights ran alone in the queue
  (08:51:46 to 08:52:53 and 09:05:44 to 09:06:40).

**Windows preflight, run once more** (`run-on-host --need windows`, lease `…381e`, 09:45:45 to 09:46:50, alone in the queue):

* Every step up to markdownlint passed, check-records included.
* markdownlint then failed: `/c/Program Files/nodejs/npx: line 65: 1618 Segmentation fault "$NODE_EXE" "$NPX_CLI_JS" "$@"`, Error 139.

Across the three runs there were two runtime `TypeError`s (one in Python, one in Node), one Python `TypeError` in a copy's extraction,
and now a Node segmentation fault. Each tool passes when run alone. That points at the machine or its runtimes, not at this change.
Stopped with options; no further run.

**Deviation (2026-11-29), the resolution of pass 2's Windows stop.** The owner, quoted exactly: "this is a system fault, not a flake. the
windows laptop had installed updates, was waiting at the prompt to reboot to complete the patching, and was not running stable. i have
completed the updates and rebooted it". This replaces the hypotheses about the laptop above. After the reboot, `make preflight` and
`make probe-conpty` were each run once on the laptop through `run-on-host --need windows`; the results follow.

* `make preflight PYTHON=python` (lease `…1067`, 09:53:29 to 09:54:37): "preflight passed", exit 0.
* `make probe-conpty` (lease `…e9a9`): `ok … cmd/gobble 37.527s` and `ok … internal/cli 13.042s`; 25 `result=pass` lines, no
  `result=fail`, exit 0.

### Build pass 3 (2026-11-29): the code review's findings

**Deviation (2026-11-29).** The code review found the code correct against every row. It found a bound and two call sites that no test
held, plus two notes on the records. The owner, quoted exactly: "Approve pass 3, delta check after (Recommended)". The new rows are
MADR Amendment 4.

**Changes.**

1. **L3c: the retry bound.** `TestRemoveBuildDir_0077/retry_bound` in both packages. The error stays retryable and the window is 20 ms;
   exit code 0 must become 1, with the error written. The removal runs in its own goroutine, so a broken bound fails the test at 5 s
   rather than hanging it.
2. **P4b.** `TestSessionToolsLine_0077` reads `/session`'s own text after a turn with one call to an unknown tool and its error result.
3. **C5.** `check_test_isolation.py` puts `gobble-acp-test-1077` and `gobble-complete-test-1077`, 25 hours old, in its `TMPDIR` root before
   the suite. Each `TestMain` must sweep its own, or C1 reports it. Docstring and `docs/architecture.md:237-243` updated.
4. **Records.** `docs/README.md`'s 0077 rows are brought up to date; the 0076 row is untouched. A dated note at `:213-218` says that a
   completed call always writes its entry.

**Plants: every one re-run on a fresh scratch clone, all caught.**

* **Single-package (`plants3.log`), 23 caught**, including the two new ones:
  * LP10, `|| time.Now().After(deadline)` removed: `builddir_0077_test.go:68: removeBuildDir still retrying 5 s after a 20 ms window`.
  * PP6, the old `Tools: %d calls, %d results`: `plural_0077_test.go:45: /session says …`.
* **The same LP plants on `internal/cli/complete`'s copy, 7 caught**, LP10c included (`plants3-complete.log`).
* **KP1:** caught at `shells_test.go:214`.
* **Check-level (`check_plants3.log`, through `run-heavy`):**
  * LP1: exit 1, one acp build left.
  * LP11a: exit 1, exactly `FAIL left behind: TMPDIR: gobble-acp-test-1077`.
  * LP11b: exit 1, exactly `…gobble-complete-test-1077`.
  * L4: a broken build fails its tests and leaves 0 entries.
  * LP4: 2 entries left.
  * CP1 at the base: `ok` while 4 entries are listed, which is caught.
  * TP1: 20 of 20 pass with the wait; without it, 5 of 5 fail at `pair.go:64`.
* **BP1:** caught.

**Gates, pass 3.**

* `make pre-add-check` on the pass 3 files: exit 0.
* This Mac, through `run-heavy`:
  * `go test -count=1 ./...`: exit 0, 38 `ok`, 0 `FAIL`; `acpext`: exit 0.
  * `make check-test-isolation`: exit 0. It put the two 25-hour-old folders in `TMPDIR`, and `entries left in the temp roots: 0`.
* The Linux machine, `run-on-host --need linux --race`, `make preflight race`: "preflight passed", no data race. The first attempt fell
  back to this Mac because the Linux machine was busy (3.6 GiB free, under the race floor), so it does not count. The second ran on the
  Linux machine itself.
* The Windows laptop, `run-on-host --need windows`, `make preflight`: "preflight passed", exit 0.
* On a clone without the 0076 files:
  * check-records: exit 0;
  * markdownlint (the repository's, then the records under the record convention): exit 0;
  * denyscan: 0 hits;
  * the redact dry run, with new files intent-to-add: "would edit 0".

### Shipped (2026-11-29)

* The work is commit `ed2e699`, released in gobble `v0.12.0`, which the owner tagged at `c447458`: the tag's CI run 46307831578 is green, `main`'s CI run 46305586819 is green at `c447458`, and the release is published with 7 assets (five binaries, the SPDX SBOM and `SHA256SUMS`).
* Every decided row is tested and every plant caught (pass 3); every gate exited 0 (pass 3's gates, the Linux race preflight on
  the Linux machine itself). The coordinator staged the tree and the owner committed it as `ed2e699`. The follow-up of pass 1's
  deviation 3 stays a follow-up. The status is `complete`.
* **The delta check of pass 3 (2026-11-29), relayed by the coordinator: READY.** `retry_bound`, in both packages: with the deadline
  removed, the test fails at `builddir_0077_test.go:68` after 5.0 s, with no hang. `TestSessionToolsLine_0077` catches the old plural
  restored (`:45`, "Tools: 1 calls, 1 results"). The isolation check's 25-hour-old plant proves that each `TestMain` sweeps, and that the
  sweep is safe. Two minor notes on record citations went to the follow-up list.
