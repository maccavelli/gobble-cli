---
status: in-progress
date: 2026-12-22
associated-madr: "0092-MADR-file-access-errors-and-elevated-windows-runs.md"
---
<!-- markdownlint-disable MD013 MD024 MD033 MD036 MD060 -->

# Implement naming the file and the fix when gobble cannot use its own files, and elevation-safe Windows files

Associated MADR: [0092-MADR-file-access-errors-and-elevated-windows-runs.md](0092-MADR-file-access-errors-and-elevated-windows-runs.md)

*(2026-12-22, first draft, with the MADR's first draft. Q1 to Q4 are open. P1 to P3 build only decided rows and do not wait
on them except where a step says so; P4 waits on Q1 and Q2. This PLAN stays `proposed` until the owner approves it.)*

*(2026-12-22, after the read-only missing-case review, folded in with the MADR's: the Windows tests use the real directory
layout, never `GOBBLE_HOME` (blocker B1); P0's probes reproduce the owner's case (a user-owned directory, a child created
elevated) and add the replace, propagation, non-private-parent and `-race` probes; the new rows' tests are named; plants are
per call site; the `-race` repeats name their host.)*

*(2026-12-22, the owner's rulings on Q1 to Q4, folded in with the MADR's rows of that date. Q1, "SDK exports it, gobble
adopts (Recommended)": P4 is rewritten to adopt the SDK's exported package and gains a dependency gate (step 0); it waits for
the SDK's tag. Q2, "doctor --fix command": a new P5 builds `gobble doctor permissions [--fix]`, behind the same gate; the
docs phase becomes P6. Q3 and Q4 add their tests to P2 and P3. P1's fix text names the doctor command (MADR X12), so no
release is tagged between P1 and P5 (Rollout). This PLAN stays `proposed` until the owner approves it.)*

*(2026-12-22, review 2, folded in with the MADR's: P5 adds `internal/cli/main.go` (DR18) and the DR18 to DR20 tests; P4's
gate adds DEP4's diff; P4 moves Unix onto the SDK too (MADR D3); P4 adds the S9 test and RB1's restated test; three P4 plants
that live in the SDK move to DEP2's checklist; P0's probes reach the SDK's record before it is accepted; the Q4 tests also
assert no command for a non-permission cause; K1h's tests join P2.)*

*(2026-12-22, the owner's four rulings, folded in with the MADR's. PV1, "Keep SYSTEM (Recommended)": P4's gate checks S15
with S1 to S14, `TestPrivateStaysPrivate` asserts the user's and the `SYSTEM` entries, and the plant removes `SYSTEM`; an
unmet S15 is a stop, and gobble never appends the entry itself. UX1, "Move Unix too (Recommended)": P4 step 1 moves Unix and a
tag that only clears group and other write is a stop. DR19, "Notice only (Recommended)": P5's test is unchanged. RB1, "Accept;
doctor fixes it (Recommended)": P6 adds the release-notes line. Mapping gaps: `TestExplainWrapsError` is MADR X13 and
`TestSignInCheckLeavesAbsentAuthAbsent` is K1a's, both kept in P1 and P2.)*

*(2026-12-22, P0 pass 2, with the MADR's "Rulings of 2026-12-22, P0 pass 2". EV1, "Simulate in the probe (Recommended)": the
Rules' "Elevated tests" name the simulated administrator token, and every elevated test checks its creator's owner first.
"Rows for all five": P3 gains step 4's `models.json` reads (K5g) and step 9, the `<config>` prompt inputs (K7a to K7d), with
their tests and plants; the existing tests whose text D1 changes are listed under P2 and P3.)*

*(2026-12-22, after P0 pass 2, with the MADR's "Rulings of 2026-12-22, after P0 pass 2". The owner's ruling on pass 2's stop,
quoted: "Always rewrite the dir's DACL (Recommended)": MADR DR21; P5 steps 3, 6 and 7. The SDK record,
go-llmprovider-sdk `0103-MADR-export-the-owner-permission-package.md`, reconciled: U2b-w (P4 steps 4 to 6), E1-l (P4 steps 1, 5
and 6), DR22 and DR23 (P5), DEP5 (P4 step 0), N3 out of scope. No file is added to any phase's scope. P5 no longer waits on a
ruling; it still waits for the SDK's tag.)*

*(2026-12-22, P1 pass 3, with the MADR's "Rulings of 2026-12-22, P1 pass 2". "Disable all privileges (Recommended)" and
"Fixture enables only SeRestore (Recommended)": the Rules' "Elevated tests" gain MADR EV1a and EV1b. "Folder first, then
owners (Recommended)": P5 step 3 and its plants. "Confirm all (Recommended)": MADR X15 to X17, P1's tests already pin them.
"Follow to the target (Recommended)": MADR SL1, P1 step 5. "Inspect and name it (Recommended)": MADR DA1, P4 steps 3, 5 and
6. The review's hand-off: MADR RD1, P2 step 8. P1 step 5 carries the review's fixes (X6, X13, X14). P1's third pass is a
deviation, recorded in the execution record. No file is added to any phase's scope.)*

## Goal

* Every file-access fault in the MADR's state table names its path, its cause and its fix, through one helper (D1).
* An unreadable `auth.json` does not start the first-run loop (D2, Q3), and a sign-in on it is refused before the wizard (D5).
* An elevated run on Windows leaves nothing the same user cannot open (Q1), through the SDK's exported package (MADR D3, D7).
* `gobble doctor permissions [--fix]` finds and repairs what an earlier elevated run locked (MADR D6).
* The owner's two reports, reproduced red on a scratch home on a Windows host, pass.

## Scope

### In scope

* A new package, `internal/fsaccess` (name confirmed at P1), with `explain_windows.go` and `explain_unix.go` for the owner
  lookup and the fix text.
* `internal/cli`: `credentials.go`, `line.go`, `login.go`, `choice.go`, `settings.go`, `main.go`, `auth.go` (the call sites of
  rows K1 to K6, X1 to X5).
* `llm/provider/signin.go`, `login.go` (D4).
* `internal/cli/editor/history.go` (K2c); `session/jsonl/store.go` (K3); `internal/filelock/lock.go` (L3);
  `internal/config/resolve.go`, `edit.go` (K5); `internal/logging/rolling.go` (K6); `internal/auth/store.go`, `clients.go`,
  `hostid.go` (K1, K6).
* `internal/appdirs/security_windows.go`, `ensure_windows.go`, `ensure_unix.go` (P4, by Q1); *(2026-12-22)* `dirs.go` or a
  new file there for the one list of private directories (MADR D6, DR4); `internal/auth/secure_windows.go`,
  `secure_other.go`, `store.go` (`writeTemp`, K1e-r).
* *(2026-12-22)* `go.mod` and `go.sum`: go-llmprovider-sdk raised to the tag (MADR DEP1), P4 only.
* *(2026-12-22)* P5: `internal/cli/doctor.go` (new) and its tests, `internal/cli/root.go` (the command), *(review 2)*
  `internal/cli/main.go` (`logFree` and `migrateAuth`'s skip, MADR DR18), the completion
  tests' command list under `internal/cli/complete/`, and the command list in `README.md`.
* *(2026-12-22, P0 pass 2.)* K5g: `internal/cli/modelsjson.go`, `config.go`, `auth.go` (and `completion.go`, kept silent,
  with its test). K7a to K7d: `prompt/context.go`, `prompt/template.go`, `skill/skill.go`, and `acpserver/sysprompt.go`
  (the config directory's sources), which 0089 also changes: P3's edits there wait until no other record's change to that
  file is uncommitted, as DEP3 waits for `go.mod`. *(2026-12-22, after P3 pass 1, the owner, verbatim: "Land with 0092 P3
  now (Recommended)": `acpserver/sysprompt.go` joins P3's files; 0089 P5, not yet built, builds on top of it.)*
* Tests beside each; a Windows-only test helper for a filtered token (P0 proves it), and *(2026-12-22, MADR EV1)* one for
  the simulated administrator token.
* `docs/guides/` troubleshooting entry for "gobble cannot read its own files" (~~P5~~ P6); this pair's index rows.

### Out of scope

* Any SDK change (MADR X9); filing the SDK issue (the owner's). *(2026-12-22: the SDK's export is decided and built under
  the SDK's own record; this PLAN consumes its tag, MADR S1 to S14.)*
* MADR N1 and N2, DR12 (`--json`). Any new dependency: `golang.org/x/sys/windows` is already required. *(2026-12-22: no new
  module; the go-llmprovider-sdk version rises, MADR DEP1.)*
* Running anything on the owner's own gobble directories; every test uses a scratch home under `t.TempDir()`, as `make
  check-test-isolation` requires. Tests of rows that depend on which directory is private (K3f, K5e, E1, U2, U2b and every P4
  test) set the four role variables in the real layout: `GOBBLE_CONFIG_DIR=<tmp>\roaming\gobble`,
  `GOBBLE_DATA_DIR=<tmp>\local\gobble\data`, `GOBBLE_STATE_DIR=<tmp>\local\gobble\state`,
  `GOBBLE_CACHE_DIR=<tmp>\local\gobble\cache`, under parents that are not private, and never `GOBBLE_HOME`, which puts all
  four roles in one directory that `EnsurePrivateDir(<state>)` makes private (`internal/appdirs/dirs.go:62-67`,
  `internal/cli/line.go:318`). K3f's `GOBBLE_HOME` case is its own test.

## Rules for every phase

* **Re-ground first.** Each phase reads every line the MADR cites for it, at the phase's HEAD. A line that moved with its text
  unchanged is recorded; a changed text is a stop.
* **Shared tree.** Other sessions work in this tree (0089 in `acpserver/`, 0085, 0091, 0090). Nothing here stashes, checks
  out, restores, resets or cleans. `docs/README.md` changes go to the coordinator as a patch.
* **Red, then green.** Each new test is seen failing on the tree at the phase's base, or, for a test of new behaviour, on a
  planted copy; then passing.
* **Plants.** go-shared's `scripts/plant.py`, from a clean clone at the commit the current PLANs pin (P0 reads it), `--repo` a
  scratch clone of this tree. Each row's plant is in the MADR's table; each `want` is the test's own failure text, so a build
  error does not count as caught.
* **Hosts.** A phase gate's heavy run goes to one host `pick-host` chooses:
  `~/.agents/skills/available-dev-hosts/scripts/run-on-host --need any --no-wsl -- <cmd>`. Windows-tagged tests run on a
  Windows host: `run-on-host --need windows -- go test ./internal/appdirs/ ./internal/fsaccess/ <others> -run <names> -count=1`.
  Never WSL. The record names the host by role ("the Windows laptop", "the Linux machine"), never by name. The three-host and
  Linux `-race` runs are the coordinator's, once before a push.
* **Elevated tests.** The Windows hosts' SSH sessions are expected to be elevated (P0 confirms). The elevated case creates
  files in a scratch directory under the test's own temporary directory. The non-elevated user is modelled by the P0 harness:
  a restricted copy of the test's token (`CreateRestrictedToken` with `DISABLE_MAX_PRIVILEGE`, Administrators deny-only, Medium
  integrity), used by impersonation on a locked OS thread for access checks. Code that reads the process token (an elevation
  check; `currentUserSID`) cannot be modelled that way; ~~it needs a second process started with the filtered token, which P0
  step 3.9 must show is possible~~ *(review 2, 2026-12-22: no test needs it: the token's user is the same SID under the
  filtered token, and nothing in this record checks elevation, MADR DR5; P0 step 3.9 is struck)*. Nothing touches `%APPDATA%\gobble` or `%LOCALAPPDATA%\gobble` of any account.
  *(2026-12-22, P0 pass 2, MADR EV1 and F21: the SSH session's elevated token has the user as its default owner, so it
  creates user-owned files. The elevated creator is a thread token, a duplicate of the session's token (`ImpersonateSelf`)
  with `TokenOwner` set to `BUILTIN\Administrators`, on a locked OS thread; each elevated test checks that an object it
  created is owned by Administrators before anything else. P0 pass 2's probes used it.)*
  *(2026-12-22, P1 pass 3, MADR EV1a, the owner's "Disable all privileges (Recommended)": a Windows test binary disables
  every privilege on its process token in `TestMain` and stops with `FAIL EV1:` if one stays enabled; the simulated
  administrator thread and the harness thread each check their own token holds no enabled privilege before the step they
  run. MADR EV1b, "Fixture enables only SeRestore (Recommended)": the `NT AUTHORITY\LOCAL SERVICE` fixture alone enables
  `SeRestorePrivilege`, on its own setup thread, reverted before the step under test.)*
* **Output.** Long output to `<scratch>/g0092/`; each exit code captured before any filter.
* **Staging.** The agent stages and commits nothing; the coordinator stages; the owner commits.
* **Stops.** A stop comes with evidence and three options, the recommended first, none a workaround: a cited line changed; a
  row the MADR does not decide; a plant not caught; a probe at P0 that fails; a third pass of one phase.
* **Dependency gate** *(2026-12-22, MADR D7, DEP1 to DEP3)*. P4 and P5 do not start until go-llmprovider-sdk has tagged the
  release that exports its owner-permission package. P0 to P3 do not need it and may run before. The gate is P4's step 0.
* **Exit of every phase:** no blocker, every row of the phase tested, every plant caught.

## Implementation Steps

### P0: re-ground, probes and inventory

1. Re-ground MADR F4 to F17 at HEAD and at the SDK version `go.mod` pins. Record moved lines.
2. List every call site that opens, creates, renames, locks or lists a path under the four role directories (a read-only
   scratch Python script over `rg` output; kept in the scratch directory). Map each to a MADR row. A site with no row is a stop.
   List the existing tests whose expected text D1 changes.
3. On a Windows host, in a scratch directory, through `run-on-host --need windows` running a throwaway Go test from a scratch
   clone (not committed):
   1. Is the session's token elevated (`TokenElevation`), and is its default owner Administrators?
   2. From the elevated token, set a new directory's owner to the token's user with `SetNamedSecurityInfo`: expect success.
      Then apply today's DACL (`security_windows.go:29`) to it: this is the owner's directory, user-owned and private.
   3. Create a file in it from the elevated token; read the file's owner (expect Administrators). Build the harness token
      (Rules, "Elevated tests"), impersonate it, and open the file: expect access denied. This is the owner's report, red.
   4. Repeat 2 and 3 with ~~Q1 option 1's DACL~~ the SDK's form, `O:<user SID>D:P(A;OICI;FA;;;<user SID>)` *(2026-12-22,
      Q1 ruling; with the `SYSTEM` entry added, `(A;OICI;FA;;;SY)`, PV1)*: expect the open to succeed.
   5. Replace a file owned by Administrators, inside a user-owned private directory, from the harness token, by `fsx`'s
      temporary file and rename: record whether it succeeds (MADR F18, D5).
   6. Create a directory, then a file in it, from the elevated token under a parent that is not private (the real layout's
      `<tmp>\local\gobble\data` and `<tmp>\roaming\gobble`), and open both from the harness token: expect success (MADR K3f,
      K5e).
   7. On a user-owned directory holding an Administrators-owned child with today's inherited DACL, re-apply the private DACL
      from the harness token: record whether `SetNamedSecurityInfo` errors or silently skips the child (MADR U2b).
   8. Does `go test -race` run on the Windows host (cgo)? Record it (MADR note under the state table).
   9. ~~Can the test start a second process with the harness token (`CreateProcessAsUser` or `CreateProcessWithTokenW`)? Needed
      only if Q1 is ruled option 2 or 3.~~ *(2026-12-22: not needed. Q1 was ruled the SDK's package, and the doctor command
      acts on the access-denied error, not on an elevation check, MADR DR5, so impersonation on a locked OS thread suffices.)*
   10. *(2026-12-22.)* Under the harness token, by impersonation, does `SetNamedSecurityInfo` setting the owner of an
       Administrators-owned file to the user fail with `ERROR_ACCESS_DENIED`, and does it succeed from the elevated token
       (MADR DR4, DR5)? Can the elevated test set an owner of `NT AUTHORITY\LOCAL SERVICE` through `SeRestorePrivilege`
       (MADR S3, DR6)?
   A probe that does not behave as expected is a stop: Q1's ~~options rest~~ outcome rests on 2 to 4, K3f and K5e on 6, and
   DR4 to DR6 on 10.
4. ~~Record the owner's rulings on Q1 to Q4 in the MADR, quoted, as decided rows.~~ *(Done 2026-12-22, before approval: the
   MADR's "Rulings of 2026-12-22".)* Nothing below starts before the MADR is `accepted` and this PLAN approved.
5. Read the go-shared commit the current PLANs pin for `plant.py`; record it.
6. *(2026-12-22.)* Write P0's probe 3.7 result into the SDK requirements hand-off (MADR S6) so the SDK's record can use it.
   *(Review 2: P0's probes 3.2 to 3.7 and 3.10 run, and the hand-off is updated, before the SDK's record is accepted; the
   coordinator holds the SDK record's acceptance until then. The probes need no SDK tag.)*

Exit: no row open; every call site mapped; the red reproduction recorded with its output.

### P1: the explain helper (D1; rows X6, X7, X8, X12, K1d, U1)

1. `internal/fsaccess`: `Explain(path, action string, err error) error`, returning an error that wraps `err` (so `errors.Is`
   still matches) and whose text is D1's. Cause classification from `fs.ErrPermission`, `syscall.EROFS`, `ENOSPC`,
   `ERROR_ACCESS_DENIED`, `ERROR_WRITE_PROTECT`, `ERROR_DISK_FULL`, the read-only attribute.
2. The owner lookup and the fix text per OS, behind a seam a test replaces (the owner, the token user, the read-only bit).
   *(2026-12-22.)* The fix text is MADR D1 as restated (X12): `gobble doctor permissions --fix`, with "from an administrator
   terminal (Run as administrator)" for a Windows owner fault; Unix's foreign owner keeps `sudo chown`. The lookup reads
   through `golang.org/x/sys/windows` here; P4 moves it onto the SDK's inspection (MADR S7), so one reader remains.
3. `Reporter`: once per path per run (X6), safe for concurrent use.
4. Tests: `TestExplainOwnership`, `TestExplainNonPermissionCause`, `TestExplainHasNoContents`, `TestExplainReportsOncePerPath`,
   `TestExplainWrapsError`, *(2026-12-22)* `TestExplainNamesDoctor` (X12); on Windows also the real owner lookup on a scratch
   file, the "owner cannot be read" text, ~~the fix by SID and absolute path~~ the doctor command in the fix (2026-12-22),
   and `TestReplaceHeldSaysAnotherProgram` (K1g, K6f).
   `TestExplainReportsOncePerPath` runs `-race -count=50` with `GOMAXPROCS=2` before the commit, through
   `run-on-host --need linux --no-wsl --race`.
5. *(2026-12-22, P1 pass 3: MADR X6, X13, X14, SL1, X15 to X17, EV1a.)* The review's fixes, each with a case seen red on
   pass 1's tree and a plant: `Explain` returns an error that already holds an `*Error` as it is (X13, `wraps-wrapper`,
   `wraps-join`); the `chown` text single-quotes its paths (X14, `TestExplainChownFixShellSafe`); the reporter keys on the
   cleaned path, case-folded on Windows (X6); Unix's lookup follows a symlink and the fix names the target (SL1,
   `TestExplainFollowsSymlink`). The Windows tests run under EV1a (`TestEV1ThreadsHaveNoPrivileges`; the Administrators-owned
   file is made by the simulated administrator thread). Plants for X15 and X17 join P1's set. The Mac race repeat of
   `TestExplainReportsOncePerPath` runs again on the changed `report.go`.
6. *(2026-12-22, P1 pass 4: MADR SL2, the owner's "Never outside gobble's folders (Recommended)".)* A fix never names a
   path outside gobble's folders: `fix` gives the one-entry `chown` of a symlink's target only when the path read lies inside
   the scope `roleDirFor` gives, else `outsideLinkFix` ("the link points outside gobble's folders: remove it, or point it at a
   path inside them"), no command. Tests, each red first, with plants that remove or bend the scope check: `TestExplainLinkScope`
   (a link into `/etc` and `/private/etc`; a dangling link whose parent is outside; a sibling sharing a name prefix; `..` out
   of the folder; with no role directory registered, a sibling target inside and another directory outside; inside the
   folder, direct, dangling and at the folder itself, still the `chown`), `TestExplainFollowsSymlink` (real links, no
   command), `TestExplainChownFixShellSafeTarget` (its target moved inside).
7. *(2026-12-22, P1 pass 5: MADR SL3 and SL4, the owner's "Pass 5: resolve and fix (Recommended)" and "No command outside,
   both (Recommended)".)* `explain.go`: a `resolve` seam (`filepath.EvalSymlinks`, or the deepest existing ancestor's with
   the rest joined back; a path that cannot be resolved is outside); each registered role directory resolved; a
   component-wise compare; a path is held when a resolved role directory holds its own entry; no fallback to the path's own
   directory; no command for a path no role directory holds, link or `chown -R` (`<path> is outside gobble's folders, so
   gobble gives no command for it`); a command names the resolved path. `roleDirFor` and `within` go. Tests, each red on
   pass 4's code first: `TestExplainLinkScopeRealLinks` (new, Unix, real links on a temporary directory),
   `TestExplainOwnerScope` (new), `TestExplainLinkScope` (the two no-roles cases rewritten, one case added),
   `TestExplainFollowsSymlink` (its temporary directory registered as the role directory, so it still asserts SL2's text).
   The seam tests' `withSeams` takes the resolution lexical, so the fake paths of those tests are not read from the disk;
   the real-link test keeps the real resolution. Plants: the resolution dropped, on each side and in all; the unresolved
   path named; an unresolvable path taken as inside; the own-folder fallback restored; the `chown -R`'s and the link's held
   checks removed; pass 4's SL2 plants re-anchored. The Windows owner lookup's handling of reparse points is probed on the
   Windows laptop and recorded (MADR F25); the fix is not widened without a ruling.

Exit: as every phase; the Windows tests green on a Windows host.

### P2: credentials and sign-in (D2, D4, D5; rows K1a to K1d, K1f, K1b-fr, *2026-12-22:* K1b-fr-r, X1 to X5)

1. `credentials.go:63-69`: the WARN carries D1's text.
2. `line.go:132`: read `authJSONError()` first; apply ~~Q3's outcome~~ MADR K1b-fr-r (2026-12-22): open the session, offer
   no sign-in, show one error block with the path and the doctor command. `login.go:327-358`: a round that failed on a local fault
   (an error D1 wrapped) ends the loop.
3. `llm/provider`: errors of gobble's `LoginStore` and `ClientStore` returned as they are (D4), in the `sdkStore` adapter and
   `SignIn`'s error branch.
4. `signInTo`: D5's check along the store's own path (lock, `Load`, temporary file, `securePrivate`, remove) before
   `signInWith`; an absent `auth.json` is neither opened nor created.
5. `auth status` (text and `--json`), `auth login`, `/logout`: D1's text. The no-credential and authentication messages add
   `auth.json`'s error when it is set (MADR A1).
6. Tests, each red first: `TestAuthUnreadableNamesPathAndFix`, `TestSignInRefusedBeforeWizardWhenAuthUnreadable`,
   `TestSignInRefusedBeforeWizardWhenAuthUnwritable`, `TestSignInCheckLeavesAbsentAuthAbsent` (K1a),
   `TestSignInSaveFailsAfterBrowserEndsLoop`, `TestSignInPartialStateKeptClient` (X2b), `TestSignInReturnsStoreErrorUnwrapped`,
   `TestACPSignInStoreFaultCarriesFix` (X10, and the kind `llm.Kind` gives), `TestRefreshSaveFailureWarnsOnce`,
   `TestAuthStatusJSONUnreadableHasFix`, `TestNoCredentialMessageNamesUnreadableAuth` (A1), `TestSecuredFilesNameThemselves`
   (K6s), and ~~Q3's test~~ `TestLineStartUnreadableAuthOpensWithOneError` (K1b-fr-r, 2026-12-22),
   `TestLineStartCorruptAuthNoDoctor` and `TestSignInRefusedWhenAuthCorrupt` (K1h, review 2). Unix unreadable by mode
   000 (skipped as root, with the reason printed).
7. *(2026-12-22, P0's inventory.)* Existing tests whose expected text D1 changes here, updated in the same change and
   named in the execution record: `TestLoadRefusesFIFO` (`internal/auth/regular_test.go:36`, prefix "auth.json: ", which
   becomes the path) and `TestConfigValidateRefusesFIFO` (`internal/cli/regular_test.go:68`, the exact `config validate`
   text for `auth.json`). A FIFO is not a permission cause, so neither gains a command (X7).
8. *(2026-12-22, P1 pass 3, MADR RD1, the review's hand-off.)* `internal/cli/main.go`: once `appdirs` resolves the four role
   directories, call `fsaccess.SetRoleDirs` with them, before any call site can explain a fault. Test, red first:
   `TestMainRegistersRoleDirs`; plant: drop the call.
9. *(2026-12-22, P2 pass 1, MADR RG1 and SL5, the owner's "Guard at registration (Recommended)" and "Fold into P2
   (Recommended)".)* `internal/fsaccess`: `SetRoleDirs` resolves each directory and refuses one that resolves to a system
   tree or a volume root (`CheckRoleDir`, exported for P5's doctor); the fix for a path only a refused directory holds
   names no command and says why. A `..` in a link target or a path is taken after the components before it are resolved,
   in the owner lookup and in the held check. Tests, each red first: `TestSetRoleDirsGuard`, `TestCheckRoleDirLists`,
   `TestExplainDotDotThroughLink`; plants as the MADR's rows give them.
10. *(2026-12-22, P2 pass 2, MADR RG2 to RG4, X10w, X10s, X10k, X10l, X10t; the owner's "Pass 2: add the tests
    (Recommended)" and "Allow the data volume (Recommended)".)* A leg and a plant each for the scope check's re-check
    (`TestSetRoleDirsGuardSwappedLink`), four of X10's five untested sites (`TestSignInRunReturnsStoreFaults` for the wait and
    the save, `TestKeyRunReturnsStoreFault`, `TestLogins_LockRefreshNamesFileAndFix`); `systemTrees` reads the `goos`
    seam (`TestSystemTreesFollowTheSeam`); on macOS a path on the data volume is checked without the volume's prefix
    (`TestCheckRoleDirDataVolume`, `TestCheckRoleDirMacDataVolume`), and `TestExplainNamesDoctor`'s set-up is as it was.
    X10t, `llm/provider/signinrun.go`'s start site, is not reachable and waits for the owner.

Exit: as every phase.

### P3: the other files (rows K2 to K6, L1 to L3; *2026-12-22:* K2c-r, K3b-r, K4b-r, K4c-r, K6b-r; *P3 pass 1:* RG5)

*(2026-12-22, Q4 ruling.)* "Per Q4" below means one warning per path per run on the terminal, naming the path and
`gobble doctor permissions` (MADR K2c-r); under ACP, the log file only (X11). Each Q4 test asserts the path and the command.
*(Review 2: the command only for a permission or ownership cause; each Q4 test also asserts that a non-permission cause,
disk full, names no command, MADR X7.)*

1. History: the warning carries D1's text; the line session reads `Err` after each `Add` and reports per Q4.
2. Sessions: list with `os.ReadDir` and report unreadable directories per Q4; `Open`, `Read`, `create` errors through D1.
3. Catalog: `readKept` and `writeKept` report per Q4 (once per run for the directory).
4. Global config (K5): `settings.yaml`'s diagnostic and template warning, `config set`, `permissions.json`, `trust.json`,
   `mcp.json`, the `models.json` seed's log record, and their locks, through D1. *(2026-12-22, MADR K5g.)* `models.json`'s
   reads: `loadModelsJSON`'s warning, `config validate`'s diagnostic and `auth status`'s error (text and `--json`) carry D1's
   text; completion stays silent.
5. Locks: `filelock`'s open error through D1 at its callers; a lock is never deleted.
6. Logs, recent models, model data, `<state>/output` (to the model and per Q4), `reasoning-refusals.json`,
   `limit-observations.json`, the `/edit` temporary file; `EnsurePrivateDir`'s ownership refusal (both OSes). Under ACP, Q4's
   warnings go to the log file only (MADR X11).
7. Tests, each red first: `TestHistoryOpenDeniedWarnsWithFix`, `TestHistorySaveFailureReported`,
   `TestListReportsUnreadableSessionDir`, `TestOpenDeniedNamesPathAndFix`, `TestCreateDeniedNamesPathAndFix`,
   `TestKeptListingDeniedReported`, `TestKeptListingWriteDeniedReported`, `TestSettingsUnreadableDiagnosticFix`,
   `TestGlobalConfigFilesUnreadableFix`, `TestConfigSetDeniedNamesFix`, `TestSettingsTemplateWarningFix`,
   `TestModelsJSONSeedLogFix`, `TestLockDeniedNamesPathAndFix`, `TestStateFileErrorsCarryFix`,
   `TestEnsurePrivateDirForeignOwnerFix`, `TestACPWarningsLogOnly`. On Windows, in the real layout:
   `TestSessionUsableAfterElevatedCreate` (K3f), `TestConfigUsableAfterElevatedCreate` (K5e).
8. Plants: one per call site, each skipping `Explain` at that site only (MADR note under the state table).
9. *(2026-12-22, MADR K7a to K7d, K5g.)* The `<config>` prompt inputs, for the config directory's sources only (the
   project's stay as today, N2): `prompt/context.go`'s `fromDir` (a `Stat` seam beside `readFile`) and `SystemFiles` return a
   diagnostic with D1's text for an error other than not-exist; `skill/skill.go`'s scan and `prompt/template.go`'s
   `templateFiles` do the same for the source `acpserver/sysprompt.go` marks as the config directory's; the session's
   existing `note` shows each once. Wait first, as Scope says, for no other record's uncommitted change to
   `acpserver/sysprompt.go`. Tests, each red first: `TestConfigContextFileUnreadableFix` (K7a),
   `TestConfigSystemFilesUnreadableFix` (K7b), `TestConfigSkillsUnreadableFix` (K7c), `TestConfigPromptsUnreadableFix` (K7d),
   `TestModelsJSONUnreadableNamesFix` and `TestCompletionModelsJSONUnreadableQuiet` (K5g); `TestModelsJSONRefusesFIFO`
   (existing) still passes. Plants as the MADR's rows give them, one per site, and the N2 plant (a project source reported).
10. *(2026-12-22, P0's inventory.)* Existing tests whose expected text D1 changes here (K5c's seed record), updated in the
    same change and named in the execution record: `TestSeedModelsJSONFails_0079` (`internal/cli/modelsjson_0079_test.go:149`,
    the record `create <path>: planted`), `TestSeedModelsJSONQuiet_0079/readonly_existing_install`
    (`internal/cli/seed_0079_test.go:240`, the record `create <path>: `) and `TestSeedModelsJSONTempLeft_0079`
    (`internal/cli/modelsjson_0079_test.go:173-174`, `created <path>; temporary file left: `, if D1's text reaches that record).
    With P2's two, these are the five; twelve more touch D1's sites but assert loosely and are re-run, not changed (P0's
    inventory).
11. *(2026-12-22, P3 pass 1, MADR RG5, the owner's "Fix in P3, os.SameFile (Recommended)"; P3's first task.)*
    `internal/fsaccess/explain.go`: on macOS `CheckRoleDir` compares each system tree with the resolved path by identity
    (`os.SameFile` on the path and each existing directory above it) as well as by spelling, and finds the data volume the
    same way. Test, red on P2's code: `TestCheckRoleDirMacCaseVariants` (macOS, real); plants: back to the Windows-only
    fold, the data volume by spelling alone.
12. *(2026-12-22, P3 pass 2: deviation, below; MADR "Rulings of 2026-12-22, P3 pass 2": K4d-w, K6c-w, K6b-w, K5b-p, TH1,
    K3b-g, K6b-f, K6b-d.)* The review's fixes. (a) The Windows leg moves from P4 to P3: `TestEnsurePrivateDirForeignOwnerFixWindows`
    and `TestEnsurePrivateDirDACLFailureFix` (`internal/fsaccess`, Windows), each with a plant, run natively. (b)
    `mcpclient.Load`'s unreadable-file error is D1's text alone (`TestLoadUnreadableNamesPathOnce`). (c) `SetForeignOwner` leaves
    production code for `internal/fsaccess/fsaccesstest`, over `internal/fsaccess/internal/seam`, under a mutex; archtest rule 14
    keeps non-test code from importing it (`TestSetForeignOwnerRestores`, `TestSetForeignOwnerConcurrent`, `TestImportRules`).
    (d) The two behaviour changes of P3's code that no row decided are rows: `match`'s literal listing
    (`TestStoreDirWithPatternCharactersListedLiterally`) and `spill`'s first error (`TestSpillKeepsFirstError`); the
    `spill.fail`/`report` lock question is answered, K6b-d, with no change.

Exit: as every phase.

### P4: elevated Windows runs through the SDK's package (Q1; rows K1e-r, K2e-r, K3f-r, K4e-r, K6d-r, K6s, E1-r, L4-r, U2-r, U2b-r, PV1, UX1, RB1, DEP1 to DEP4, S1 to S15; *2026-12-22, after P0 pass 2:* U2b-w, E1-l, DEP5)

~~Written for Q1 option 1 and Q2 option 1, the recommendations; a different ruling rewrites this phase before it starts.~~
*(2026-12-22: Q1 was ruled "SDK exports it, gobble adopts (Recommended)" and Q2 "doctor --fix command"; this phase is
rewritten for them, and Q2's command is P5. The steps as first drafted are kept, struck, under "First draft" below.)*

0. **Dependency gate** (MADR D7, DEP1 to DEP4). Before any code:
   1. The SDK's tag exists, and its record is accepted. Read the tagged package's exported names and its tests from the
      module cache.
   2. Write a checklist into the execution record, one line per MADR row ~~S1 to S14~~ S1 to S15: the exported name, or the
      SDK test, that meets it. A row the tag does not meet is a stop to the owner (DEP2), with three options; re-implementing
      it in gobble is not one of them. *(2026-12-22:)* S15 (the `SYSTEM` entry) and S10 (Unix clears `0o077`) unmet are such a
      stop: gobble does not append the `SYSTEM` entry, and does not keep its own Unix checks beside the SDK's.
      *(2026-12-22, after P0 pass 2.)* S6's line names MADR U2b-w and the SDK's W6, not an exported name: an export with no
      child report is not a stop. S8's line names the SDK test that shows the directory repair writes even when the directory
      is converged (MADR DR21), and the test that shows the owner-only repair writes the owner alone (the SDK's W8h). S3's line
      names the SDK test for the linked-parent refusal (the SDK's W4c; MADR E1-l). DR23's line names the SDK test for the
      hard-link refusal and its error's path (the SDK's W4f).
   3. Re-ground `go.mod`'s go-llmprovider-sdk line. Another record's uncommitted change to it is a wait (DEP3). Raise it to the
      tag (`go get github.com/maccavelli/go-llmprovider-sdk@<tag>`, then `go mod tidy`); write the version into MADR DEP1,
      dated. `go mod graph` before and after shows no new module (S14). *(Review 2, DEP4:)* diff `go list -m all` between
      a clone at the base and the raised tree, record the `go` directive before and after, and read the SDK's changes
      from v1.35.2 to the tag; list each raised shared module and each behaviour change outside the export; one that
      changes gobble's behaviour or its tests is a stop. *(2026-12-22, MADR DEP5:)* read the CHANGELOG's **Changed** entry
      for the token store line by line, record each line with its reach in gobble, re-ground N3's three citations, and run
      `go test ./llm/provider/ -run TestLoginCarriesEverySessionField -count=1` at the raised pin on this macOS machine and,
      through `run-on-host --need windows`, on a Windows host. The version expected is the next minor after v1.35.2 (MADR D7).
   4. `go build ./...`, `GOOS=windows go build ./...` and `go vet ./...` pass on this macOS machine before the first edit
      below.
1. `internal/appdirs`: `EnsurePrivateDir` on Windows calls the SDK's directory function after `absClean`, in place of
   `os.MkdirAll` and `checkPrivateDir`; its errors go through D1. On Unix it calls the SDK's directory function ~~when S10 holds
   at the tag (DEP2 otherwise)~~ too, and `ensure_unix.go`'s checks go (MADR D3, review 2; S10 unmet is a DEP2 stop). `privateDACL`, `privateACL`, `applyPrivateDACL`, `isPrivateDACL` and `SecurePrivateFile` are
   removed; `FileIsOwnerOnly` and `noForeignTrustee` stay (MADR D3). The one list of directories gobble keeps private is added
   here (MADR D6, DR4), and `EnsurePrivateDir`'s callers (`rolling.go:57`, `line.go:318`, `choice.go:210`, `:308`,
   `modeldata.go:155`) are checked against it. *(2026-12-22, MADR E1-l:)* the SDK's refusal of a takeover through a linked
   parent reaches `Explain` as its own cause, "reached through a link", naming the component and the role variable, with
   the doctor command after the variable or link fix, never alone.
2. `internal/auth`: `writeTemp` calls the SDK's file function (K1e-r, K6s); `secure_windows.go` and `secure_other.go` go if
   nothing else calls `securePrivate`. D5's check uses the same function.
3. `internal/fsaccess`: the Windows owner lookup moves onto the SDK's inspection (S7). *(2026-12-22, P1 pass 3, MADR DA1,
   the owner's "Inspect and name it (Recommended)":)* after `fsx`'s retries, a refusal on a file the user owns whose own
   access list denies the user the action is `access denied by its access list` with the doctor command, not "another
   program may be holding it".
4. Upgrade: a private directory holding 0.13.0's DACL is rewritten once by the SDK's function (U2-r); a child it cannot
   rewrite is reported once with D1's text naming the doctor command, as P0 probe 3.7 and the SDK's S6 behaviour show it
   (U2b-r). *(2026-12-22, MADR U2b-w: the SDK reports no child, so `EnsurePrivateDir` reads the directory with the SDK's
   inspection before `EnsureDir`; when it was not in the private form, it walks the tree after `EnsureDir`'s success,
   without following a link, and reports each entry whose descriptor cannot be read or subdirectory that cannot be listed.
   A walk-counting seam beside the call, for the test.)*
5. Tests, on a Windows host through `run-on-host --need windows`, in the real layout (Rules), each red first on the P0
   harness or a planted copy: `TestAuthUnreadableAfterElevatedCreate` (K1e-r; red today, the owner's first report),
   `TestHistoryAfterElevatedCreate` (K2e-r; the second report), `TestSessionUnderGobbleHomeAfterElevatedCreate` (K3f-r),
   `TestCatalogAfterElevatedCreate` (K4e-r), `TestStateFilesAfterElevatedCreate` (K6d-r), `TestElevatedFreshHome` (E1-r, S2),
   `TestConcurrentElevatedAndFilteredWriters` (L4-r, S11; `-count=50`, `GOMAXPROCS=2`, with `-race` where P0 probe 3.8 found
   it runs), `TestUpgradeRewritesOwnerRightsDACL` (U2-r, S5), `TestUpgradeRewriteChildDenied` (U2b-r, S6),
   `TestPrivateStaysPrivate` (PV1: ~~exactly the user's entry~~ exactly the user's and the `SYSTEM` entries), ~~`TestRollbackRewritesToOwnerRightsUsable`~~
   `TestRollbackRelocksAdminOwnedChildren` (RB1, restated in review 2), `TestSDKAccessDeniedReachesExplain` (S9, review 2),
   `TestEnsurePrivateDirForeignOwnerFix` (S3, its Windows case), `TestEnsurePrivateDirRejectsReparsePoint` (S4);
   *(2026-12-22, after P0 pass 2)* `TestUpgradeRewriteChildDenied` asserts U2b-w's warnings (one per skipped child, none on a
   second call), `TestEnsurePrivateDirConvergedNotWalked` (U2b-w), `TestEnsurePrivateDirLinkedParentNamesLink` (E1-l);
   *(2026-12-22, P1 pass 3)* `TestReplaceDeniedByOwnACLNamesIt` (DA1); every one under EV1a, and
   `TestEnsurePrivateDirForeignOwnerFix`'s fixture as EV1b. On this
   macOS machine and the Linux machine: `TestEnsurePrivateDirRepairsMode` and `TestEnsurePrivateDirRejectsSymlink` (S10, S4, UX1;
   existing) still pass.
6. Plants (MADR rows): `writeTemp` writes 0.13.0's DACL, its SDDL inlined in the scratch copy, since package `auth` cannot
   reach an `appdirs` test constant (K1e-r; review 2); `EnsurePrivateDir` writes it (K2e-r to K6d-r, L4-r); the SDK call
   replaced by `os.MkdirAll` and 0.13.0's owner-equals-user check (E1-r); a child's failure treated as the directory's
   (U2b-r); ~~the test copy's `SYSTEM` entry added (PV1)~~ the test copy's `SYSTEM` entry removed, and a third principal added
   (PV1, 2026-12-22); on Unix the SDK call replaced by a clear of `0o022` only (UX1); `Explain` skipped on the SDK's error (S9);
   *(2026-12-22, after P0 pass 2)* the walk after `EnsureDir` dropped, and a converged directory walked (U2b-w); the link
   refusal classified as an ownership fault with the doctor command alone (E1-l); *(2026-12-22, P1 pass 3)* the deny-ACL
   refusal classified as held (DA1). ~~0.13.0's DACL treated as
   converged (U2-r); a junction secured through (S4); a foreign-owned directory taken (S3).~~ *(Review 2: those three live
   in the SDK and cannot be planted in gobble's clone; DEP2's checklist names the SDK test that pins each.)*

Exit: as every phase; every P4 test green on a Windows host and its plants caught there; the gate's checklist complete.

<details><summary>First draft of P4, superseded 2026-12-22</summary>

1. ~~`security_windows.go`: the DACL with the token user's SID and owner; `isPrivateDACL`, `noForeignTrustee` and
   `FileIsOwnerOnly` compare against the user, not the owner; `checkPrivateDir` sets the owner to the user when the directory is
   owned by Administrators and it can, else D1 (E1). `SecurePrivateFile` writes the same DACL and owner (K6s).~~
2. ~~`data\sessions\` and the session directories through `EnsurePrivateDir`.~~ *(Review, 2026-12-22: dropped; sessions stay
   outside the private DACL, MADR K3h.)*
3. ~~Upgrade: a directory with 0.13.0's DACL is rewritten once (U2); a child it cannot rewrite is reported once with Q2's
   outcome, as P0 probe 3.7 found it (U2b).~~
4. ~~Tests, on a Windows host, in the real layout, each red first on the P0 harness: `TestAuthUnreadableAfterElevatedCreate`
   (red today: the owner's first report), `TestHistoryAfterElevatedCreate` (the second report), `TestCatalogAfterElevatedCreate`,
   `TestSessionUnderGobbleHomeAfterElevatedCreate` (K3f's `GOBBLE_HOME` case), `TestElevatedFreshHome` (E1),
   `TestConcurrentElevatedAndFilteredWriters` (L4; `-count=50`, `GOMAXPROCS=2`, with `-race` where P0 probe 3.8 found it
   runs), `TestUpgradeRewritesOwnerRightsDACL` (U2), `TestUpgradeRewriteChildDenied` (U2b), `TestPrivateStaysPrivate` (no
   other standard user gains access: the DACL has exactly the user and SYSTEM), `TestRollbackKeepsUserDACLPrivate`
   (Rollback).~~
5. ~~Plants: today's OW constant restored (the elevated tests FAIL); the owner check restored to "owner equals user" (E1's test
   FAILs); `SecurePrivateFile` left on the OW DACL (`TestAuthUnreadableAfterElevatedCreate` FAILs).~~

</details>

### P5: `gobble doctor permissions [--fix]` (Q2; rows U3-r, DR1 to DR20; *2026-12-22, after P0 pass 2:* DR21 to DR23)

*(2026-12-22, new phase for the Q2 ruling "doctor --fix command". Behind the dependency gate: it uses the SDK's inspection and
repair, S7 and S8, and starts after P4.)*

1. `internal/cli/doctor.go`: `DoctorCmd` with one subcommand, `permissions`, and its `--fix` flag; registered in `root.go`.
   No positional argument (DR2). The walk runs on the calling goroutine, so a test's impersonation on a locked OS thread
   covers it (DR5). *(Review 2, DR18:)* `internal/cli/main.go`: `doctor permissions` joins `logFree` and `migrateAuth`'s
   skip, opens no log file and starts no listing.
2. The scan (DR1, DR3, DR8, DR9): resolve the role directories with `appdirs.System`, deduplicate, apply DR2's refusal, then
   walk each without following links, checking each entry with the SDK's inspection (S7) and the private list (P4 step 1).
3. The repair (DR4 to DR7, DR9, DR10): per entry, the SDK's repair (S8) or, on Unix, `os.Chmod` on the user's own entries;
   never `chown`, never a delete, rename or content write; stop between entries on cancel. *(2026-12-22, MADR DR21, the
   owner's "Always rewrite the dir's DACL (Recommended)":)* for each directory on the private list, ~~the entries below it
   first, then the directory's own repair in the directory form with the `SYSTEM` option, written even when it is already
   in that form, so its children re-inherit~~ *(2026-12-22, P1 pass 3, the owner's "Folder first, then owners
   (Recommended)":)* the directory's own repair first, in the directory form with the `SYSTEM` option, written even when it
   is already in that form, so its children re-inherit; then the entries below it (MADR DR21 as amended, case i7). *(MADR DR22, DR23:)* the SDK's link refusal and hard-link refusal are told
   apart by the error's path and the inspection's link flag, and each gets its own `not repaired` line.
4. Output and exits (DR3, DR5, DR11, DR16): the account line first; the report and repair lines; the last line; exit 0, 1, 2
   or 130.
5. Help and completion (DR13): the help strings; the completion tests' command list; `README.md`'s command list.
6. Tests, each red first: `TestDoctorScansRoleDirsOnly` (DR1), `TestDoctorRefusesBroadRoleDir` (DR2),
   `TestDoctorReportOnlyChangesNothing` (DR3), `TestDoctorFixElevatedRepairsScratchHome` (DR4; Windows, the elevated SSH
   session, a scratch home in the real layout seeded by an elevated create under the test copy of 0.13.0's DACL),
   `TestDoctorFixNotElevatedNamesElevatedCommand` (DR5; Windows, the harness token), `TestDoctorLeavesOtherAccountsEntries`
   (DR6), `TestDoctorUnixModes` (DR7; Linux and macOS), `TestDoctorDoesNotFollowLinks` (DR8), `TestDoctorEntryVanishes` and
   `TestDoctorFixWithFileHeldOpen` (DR9), `TestDoctorFixInterruptedConverges` (DR10), `TestDoctorExitCodes` (DR11),
   `TestDoctorHelp` (DR13, DR15), `TestDoctorNamesAccountAndDirs` (DR16, S13); *review 2:* `TestDoctorReportOnlyChangesNothing`
   runs through `Main` on a home with a 0.13.0 DACL and an un-migrated `auth.json`, and `TestDoctorOpensNoLog` (DR18),
   `TestDoctorNoticeForUsableAdminOwned` (DR19), `TestDoctorRefusesOtherAccountsRoleDir` (DR20); *2026-12-22, after P0 pass
   2:* `TestDoctorFixRederivesConvergedPrivateDir` (DR21), `TestDoctorFixLinkedParentRefused` (DR22),
   `TestDoctorFixHardLinkedAdminFileRefused` (DR23). The Windows cases run through
   `run-on-host --need windows`; nothing touches any account's gobble directories (DR14; `make check-test-isolation`).
7. Plants, one per DR row as the MADR's table gives it. *(2026-12-22, after P0 pass 2:)* DR21's two (the re-apply skipped
   for a directory already in the form; the directory repaired owner-only), DR22's (the generic `not repaired` line) and
   DR23's two (the link wording; counted repaired). *(2026-12-22, P1 pass 3:)* DR21's third, the entries repaired before
   the directory; every Windows doctor test under EV1a, and `TestDoctorLeavesOtherAccountsEntries`'s fixture as EV1b.

Exit: as every phase; the Windows doctor tests green on a Windows host and their plants caught there.

### P6: docs, hand-off, close-out *(2026-12-22: was P5)*

1. A troubleshooting entry in `docs/guides/` with ~~D1's two commands~~ `gobble doctor permissions [--fix]` and, as the manual
   route, the `icacls` and `chown` commands (MADR X12, DR17) *(2026-12-22)*; the index row.
2. *(2026-12-22, MADR RB1.)* The release notes carry one line: rolling back to 0.13.0 after elevated runs re-locks the
   files those runs created, and `gobble doctor permissions --fix`, run after upgrading back, repairs them. The SDK
   hand-off draft (MADR X9) in the scratch directory, for the owner to file or drop.
3. The MADR's Completion and this PLAN's execution record; the index rows as a patch.
4. The coordinator's pre-push runs: the full suite on the three hosts, `-race` on the Linux machine.

Exit: as every phase; the owner's two reports reproduced green on a Windows host; *(2026-12-22)* the MADR's Confirmation
bullet on the doctor command shown on a Windows host.

## Verification

* Every decided row's test, red then green, named in the execution record with its host.
* Every plant caught, with its output.
* `make pre-add-check` on the changed packages; `make check-test-isolation`; `make check-records`; `make markdownlint`.
* A fresh read-only review of each phase's diff for missing cases.
* *(2026-12-22)* P4's dependency-gate checklist, ~~S1 to S14~~ S1 to S15, each with the exported name or SDK test that meets it.

## Rollout and Rollback

* Ships in the next gobble release. No migration step for the user: the first run after upgrade rewrites each private
  directory's DACL (~~Q1 option 1~~ the SDK's form, MADR U2-r, 2026-12-22). Files an earlier elevated run locked need ~~the
  user's one `icacls` (Q2 option 1)~~ one `gobble doctor permissions --fix` from an administrator terminal (MADR D6,
  2026-12-22); the troubleshooting entry says so.
* *(2026-12-22.)* No gobble release is tagged between P1 and P5: from P1 on, D1's messages name the doctor command, which P5
  adds. P4 and P5 wait for the SDK's tag; if the owner wants a release before it, P1 to P3 ship only with an amendment to
  this PLAN that restates P1's fix text.
* Rollback: revert the commits. ~~A directory already rewritten keeps the user-SID DACL. 0.13.0's `isPrivateDACL` resolves its
  `OW` entry to the owner's SID (`security_windows.go:150-158`), which is then the user's, so it reads that DACL as private and
  leaves it; no file becomes unreadable. P4 pins this with `TestRollbackKeepsUserDACLPrivate`, which runs today's
  `isPrivateDACL` over the new DACL.~~ *(2026-12-22, MADR RB1: the SDK's DACL has no `SYSTEM` entry, so 0.13.0's
  `isPrivateDACL` finds it not private and writes its own `OWNER RIGHTS` DACL; ~~the owner is the user, so nothing becomes
  unreadable.~~ ~~P4 pins it with `TestRollbackRewritesToOwnerRightsUsable`.~~)* *(Review 2, MADR RB1 restated: a child an
  elevated run created, owned by Administrators, inherits 0.13.0's `OWNER RIGHTS` DACL again and is locked to the user;
  the troubleshooting guide's manual `icacls` route repairs it under 0.13.0. P4 pins it with
  `TestRollbackRelocksAdminOwnedChildren`.)* *(2026-12-22, owner, "Accept; doctor fixes it (Recommended)": accepted; the
  release notes say so, P6 step 2, and `gobble doctor permissions --fix` after upgrading back repairs those files.)* The SDK requirement goes back to its earlier
  version with the revert.

## Execution record

~~Nothing run yet.~~ *(2026-12-22: P0 pass 1, below.)*

### Approval (2026-12-22)

The owner approved this PLAN on 2026-12-22, quoted: "Accept; build P0-P3 now (Recommended)". P0 to P3 are approved to build now. P4 and P5 wait for the go-llmprovider-sdk tag (dependency gate).

### P0, pass 1 (2026-12-22)

**Verdict: STOP, two items for the owner (below).** Nothing in the tree was changed but this entry. The probes ran from a
throwaway package in a scratch clone at `72064a9`, never committed; the call-site inventory and the re-ground are scratch
evidence.

**Step 1, re-ground.** Every file and line that F4 to F20 cite (78 citations; F18 to F20 included), at `72064a9` and in
go-llmprovider-sdk v1.35.2 (`go.mod:16`, unchanged): all the same, none moved, none changed. F14 and F17's searches give
the same result.

**Step 2, inventory.** 127 call sites under the four role directories; 115 map to a row (3 of them to N2). Seven map with a
surface the row does not name (List's per-file skip, `store.go:274-277`; `auth consent`; `auth import pi`; the ACP `holds`
check; `planConsent`; `config validate` on `auth.json`; the output sweep). **12 sites map to no row (a stop):** in
`<config>`, the context file (`prompt/context.go:45`, `:49`, via `acpserver/sysprompt.go:75` and
`acpserver/minionsession.go:202`); `SYSTEM.md` and `APPEND_SYSTEM.md` (`prompt/context.go:176`, any read error silently an
empty text); `skills/` (`skill/skill.go:93`, `:125`, `:129`, `:134`, `:144`, `:172`, `:267`); `prompts/`
(`prompt/template.go:79`, `:83`, `:94`, `:105`); and reads of `models.json` itself, which K5 names only as "the seed"
(`internal/cli/modelsjson.go:96`, `completion.go:159`, `config.go:349`, `:366`, `auth.go:565`). Tests whose expected text D1
changes: `TestConfigValidateRefusesFIFO`, `TestLoadRefusesFIFO`, `TestSeedModelsJSONFails_0079`,
`TestSeedModelsJSONQuiet_0079/readonly_existing_install`, `TestSeedModelsJSONTempLeft_0079`; `TestModelsJSONRefusesFIFO`
depends on how the `models.json` sites are decided. No 0090 state file exists in the code at HEAD.

**Step 5.** go-shared `f415f1c` (0091-PLAN and 0089-PLAN); its `scripts/plant.py` is byte-identical to `e4deec5`, the
commit 0085-PLAN pins.

**Step 3, the Windows probes.** On the Windows laptop, `run-on-host --need windows` pinned to it with `--host`, `go test
-count=1 -v -run TestProbe0092` in a scratch directory under the test's temporary directory; exit 1. **How elevation was
obtained:** the process ran in the laptop's key-based OpenSSH session of an administrator account, whose token is
elevated with no split token (`TokenElevation` 1, `TokenElevationType` 1). The harness token is as the Rules state
(restricted, Administrators deny-only, Medium integrity, impersonated on a locked thread); Administrators was not enabled
in it.

| Probe | Result |
| --- | --- |
| 3.1 | Elevated: yes. **Default owner: the account's own user, not Administrators.** Contrary to the PLAN's expectation; a stop |
| 3.2 | Owner set to the user and today's DACL applied: both succeed (the directory was already user-owned) |
| 3.3 | **Not reproduced.** The elevated-created `auth.json` and `history` were owned by the user, and the harness token opened, appended, `auth.Load`ed and `OpenHistory`ed them. Follows from 3.1 |
| 3.4 | SDK form with `SYSTEM` (PV1): stored as `D:PAI(A;OICI;FA;;;<user>)(A;OICI;FA;;;SY)`; children inherit both entries; the harness token uses them. The Administrators-owned case is unmeasured |
| 3.5 | Replace from the harness token by a temporary file and `fsx.ReplaceFile`: succeeds in both forms, but the target was user-owned; unmeasured for an Administrators-owned target |
| 3.6 | Under parents that are not private, everything the elevated token created was usable by the harness token, but owned by the user; the inherited parent ACL holds a full-access entry for the user by SID. **K3f and K5e: not confirmed and not contradicted** |
| 3.7 | The harness token's rewrite of a directory to the SDK form and to today's form: no error, children rewritten; the children were user-owned, so the Administrators-owned child (U2b) is unmeasured |
| 3.8 | Not run (stop) |
| 3.10 | The harness token's owner change succeeded because the file was user-owned (unmeasured). **Unexpected:** after an owner-only `SetNamedSecurityInfo` on a file with an inherited `OWNER RIGHTS` entry, that entry became inherit-only (`(A;IOID;FA;;;OW)`) and the harness token was denied a read. An owner of `NT AUTHORITY\LOCAL SERVICE` can be set from the elevated token (S3's setup) |

The probe summary for the go-llmprovider-sdk record's author is in the scratch directory (`probe-summary-for-sdk.md`): the
SDK record should not be accepted on this pass (step 6).

**Decisions needed (stop).**

1. *The elevated creator (3.1, 3.3 to 3.7, 3.10).* (a) *Recommended:* amend the Rules' "Elevated tests": the elevated
   creator is a thread token, a duplicate of the session's elevated token whose default owner is set to Administrators
   (an owner it holds), on a locked OS thread; rerun 3.2 to 3.8 and 3.10 as pass 2. Cost: a deviation entry here and the
   same model in the P3 to P5 Windows tests; one pass. (b) The owner runs the probe once from an interactive "Run as
   administrator" terminal on the laptop. Cost: the owner's time; the tests still need (a)'s model. (c) Run pass 2 on the
   other Windows laptop, in case its SSH token's default owner differs. Cost: one run; likely the same result.
2. *The 12 sites with no row.* (a) *Recommended:* amend the MADR: `models.json` reads join K5 (gobble seeds it), and the
   `<config>` prompt inputs (context file, `SYSTEM.md`, `APPEND_SYSTEM.md`, `skills/`, `prompts/`) are a new out-of-scope
   row beside N2, as files the user writes. Cost: one widened row, one new row, P3 tests for the `models.json` sites. (b)
   Add decided rows for all five groups with D1's text, the silent ones warned per Q4. Cost: more P3 tests, and an owner
   ruling on the silent sites' severity. (c) All five out of scope. Cost: an unreadable `models.json` stays unexplained.

### P0, pass 2 (2026-12-22)

**Verdict: STOP, one decision for the owner (below).** Both of pass 1's stops are ruled and recorded; every probe ran and
behaved as recorded; K3f and K5e are confirmed. Probes 3.7 and 3.10 together leave a case DR4 and S8 do not decide. Nothing in
the tree was changed but the two 0092 records; the probes ran from a throwaway package in a scratch clone at `72064a9`, never
committed.

**Rulings recorded first (2026-12-22, owner, quoted).** Stop 1: "Simulate in the probe (Recommended)": MADR row EV1 and F21,
the Rules' "Elevated tests" amended. Stop 2: "Rows for all five": MADR rows K5g and K7a to K7d, under "Rulings of 2026-12-22,
P0 pass 2", each with its test and plant; P3 steps 4, 9 and 10 and P2 step 7. The rule the rows follow is stated above their
table: D1's "keeps its current severity … a site that is silent today gains the warning its row decides", K5b's "gains D1's
text", and K2c-r's one warning per path per run with the doctor command for a permission or ownership cause only (X6, X7,
X11).

**Deviation (2026-12-22).** Step 3's "elevated token" (Rules, "Elevated tests") is replaced by EV1's simulated
administrator token for every probe and test: a key-based OpenSSH session's elevated token has the user as its default owner
(MADR F21), so it cannot create the owner's Administrators-owned files. No file is added to any phase's scope beyond EV1's
test helper, named under Scope.

**Step 3, the Windows probes, pass 2.** On the Windows laptop through `run-on-host --need windows` (pick-host chose it):
`go test -count=1 -v -run TestProbe0092 ./internal/zz0092probe/`, exit 0, no FAIL line; 3.8 separately with `--race`, exit
0. The elevated creator is EV1's thread token (`ImpersonateSelf`, `TokenOwner` set to `BUILTIN\Administrators`); every
object it created was checked to be owned by Administrators before the probe went on.

| Probe | Result |
| --- | --- |
| 3.1 | The session's token: elevated, `TokenElevationType` 1, default owner the user (F21, as pass 1). The simulated thread token: elevated, default owner `BUILTIN\Administrators` |
| 3.2 | Owner set to the user and 0.13.0's DACL applied, as expected: `D:PAI(A;OICI;FA;;;OW)(A;OICI;FA;;;SY)` |
| 3.3 | **Red, the owner's report reproduced.** `auth.json` and `history` created by the simulated token: owned by Administrators, `D:AI(A;ID;FA;;;OW)(A;ID;FA;;;SY)`; the harness token is denied open and append (error 5), `auth.Load` ("auth.json: open …: Access is denied.") and `OpenHistory` ("read history: open …: Access is denied.") |
| 3.4 | **Green with the SDK's form and `SYSTEM` (PV1).** Files, a subdirectory and a file in it, owned by Administrators, inherit the user's and `SYSTEM`'s entries; the harness token opens, appends, lists, creates, `auth.Load`s and `OpenHistory`s |
| 3.5 | The harness token replaces an Administrators-owned `auth.json` in a user-owned private directory, by a temporary file and `fsx.ReplaceFile`, in both forms; the result is user-owned (MADR F18, D5) |
| 3.6 | **K3f and K5e confirmed.** Under parents that are not private, in both parent cases, the simulated token's session directory, `.jsonl`, `.jsonl.lock`, `settings.yaml`, `permissions.json` and `models.json` are owned by Administrators and inherit the parent's full-access entry for the user; the harness token lists, reads, appends, locks and creates |
| 3.7 | **Silent (MADR F23, U2b-r, S6).** The harness token's re-apply of the private DACL, to the SDK's form or to 0.13.0's, returns success; the directory and the user-owned child are rewritten; the Administrators-owned `history`, `catalog` and `catalog/kept.json` keep 0.13.0's entries and stay denied |
| 3.8 | `go test -race` builds and runs on the Windows laptop (`PROBE 3.8 race build ran, n=4`, `ok`): L4-r's repeat runs with `-race` there |
| 3.10 | The harness token's owner write on an Administrators-owned file: `ERROR_ACCESS_DENIED` (DR5 holds). The simulated token's: succeeds, and the file's `OWNER RIGHTS` entry becomes inherit-only, `D:AI(A;IOID;FA;;;OW)(A;ID;FA;;;SY)`, so the harness token is denied a read (pass 1's unexpected result, now on an Administrators-owned file). `NT AUTHORITY\LOCAL SERVICE` set as owner with `SeRestorePrivilege` on an `ImpersonateSelf` thread token (S3's setup) |
| 3.10-iso | Isolates 3.10 (MADR F22), nine cases: an owner write turns inherited `OWNER RIGHTS` inherit-only whether the owner changes or not (i1, i2), by name or by handle (i2, i3), from either token (i2, i9), on a subdirectory too (i8, listing and create denied). A DACL-only re-inherit with no owner flag leaves it effective (i4). Below a directory in the SDK's form nothing changes (i5). Re-applying the parent's SDK form after or before the child's owner write leaves the child usable (i6, i7) |

**3.10 explained.** Windows marks an object's inherited `OWNER RIGHTS` entries inherit-only whenever its owner is written,
so that the previous owner's `OWNER RIGHTS` access is not carried to the new one (documented by Microsoft for Active
Directory, measured here on NTFS; MADR F22). Under 0.13.0's DACL that entry is the only one that grants the user anything,
so an owner-only repair locks the user out (the owner keeps only the implicit `READ_CONTROL` and `WRITE_DAC`). The SDK's form
names the user, not `OWNER RIGHTS`, and is unaffected. The SDK record must know it (summary below).

**EV1's check seen failing.** A scratch copy of the probe with the `TokenOwner` write removed (`clone-plant`), run with `-run
TestProbe0092/3.2-3.3-today` (pick-host chose the other Windows laptop): exit 1; the first failures are `FAIL 3.3 auth.json:
owner is not Administrators (the simulation did not take)` and the same for `history`, then the red expectations fail
(`want errno 5, got <nil>`). That host's SSH session also created user-owned files (F21).

**Step 2, the inventory's stop, closed.** The 12 sites map to K7a (2: `prompt/context.go:45`, `:49`), K7b (1: `:176`), K7c
(4), K7d (1) and K5g (4: `internal/cli/modelsjson.go:96`, `completion.go:159`, `config.go:349` with `:366`, `auth.go:566`).
Existing tests whose expected text D1 changes, five: `TestLoadRefusesFIFO` and `TestConfigValidateRefusesFIFO` (P2 step 7);
`TestSeedModelsJSONFails_0079`, `TestSeedModelsJSONQuiet_0079/readonly_existing_install` and
`TestSeedModelsJSONTempLeft_0079` (P3 step 10). `TestModelsJSONRefusesFIFO` keeps its assertion under K5g (a FIFO is not a
permission cause, X7).

**Step 5, a stale fact in another record (reported, not edited).** `0091-PLAN-reconcile-record-status-with-the-code.md:281`
says go-shared `f415f1c` is "the commit the 0085 and 0089 records pin"; 0085's PLAN pins `scripts/plant.py` at `e4deec5` (seven
mentions, none of `f415f1c`). `plant.py` is byte-identical at the two commits (pass 1), so no plant result changes. 0091's
record is another session's; the coordinator routes the correction.

**Step 6.** The probe summary for go-llmprovider-sdk's record (0103) is updated in the scratch directory
(`gobble-0092-p0/probe-summary-for-sdk.md`): every Administrators-owned case measured, F22 and F23, and the open case below.

**Gates.** On a clean clone at `72064a9` with only the two 0092 records copied in (the shared tree's `docs/README.md` is
another session's and stale): `make check-records` exit 0 (`check_records.py --check-all`, then `check_record_status.py`:
`rows=164 fail=0 skipped=16`); `make markdownlint` exit 0 (`67 files`, `0 issues`; the repository's configuration leaves
the MADR and PLAN files out). `docs/README.md` needs no change: the pair's rows and status are unchanged.

**Decision needed (stop).** *What `gobble doctor permissions --fix` does with a child that still holds 0.13.0's inherited
`OWNER RIGHTS` entry below a private directory already in the SDK's form.* The owner's own path reaches it: after the
upgrade, a normal run's `EnsurePrivateDir` converges the private directory (U2-r) and silently skips its Administrators-owned
children (3.7, F23); `--fix` then finds the directory converged (S5: no write) and makes each child's owner the user with an
owner-only write (DR4, S8), which turns the child's `OWNER RIGHTS` entry inherit-only and locks the user out (3.10, F22).
DR4's test on that home would fail ("afterwards the harness token opens every file").

1. *Recommended:* **`--fix` re-derives the inherited entries under each private directory it repairs anything below.** The
   SDK's repair of a private-list directory writes its DACL even when converged, from the elevated token, so every child,
   Administrators-owned ones included, inherits the user's and `SYSTEM`'s entries, before or after its owner write (i6, i7).
   Cost: S8 gains a "rewrite even when converged" form for directories (S5's no-write stays `EnsurePrivateDir`'s); DR4 restated;
   one P5 case (a converged private directory over a 0.13.0 child; after `--fix` the harness token opens it) and its plant
   (skip the forced rewrite: FAIL); one tree write per private directory per `--fix` run.
2. **Per entry: re-inherit, then the owner.** Before an owner write on an entry whose DACL holds an inherited `OWNER RIGHTS`
   entry, S8 writes that entry's DACL empty and unprotected (i4's write), so it re-inherits from its parent, then writes the
   owner. Cost: S8's "owner only, its ACL left" restated for such entries; S7's inspection must report an inherited `OWNER
   RIGHTS` entry; two writes per such entry; the same P5 case and plant.
3. **Keep the directory unconverged while a child is skipped.** `EnsurePrivateDir` does not count a directory as converged
   while a child its rewrite skipped still holds 0.13.0's entries, so DR4's existing trigger ("the user without the private
   form") rewrites it under `--fix` from the elevated token. Cost: S6 must detect the skipped child (a walk or
   `TreeSetNamedSecurityInfo`'s callback, since the call returns success, F23); every normal run retries the rewrite until the
   doctor runs; S5 restated.

Doing nothing: P5 builds DR4 as written, its Windows test fails on the owner's own sequence, and the owner's files stay
locked after `--fix`. P0 to P3 do not depend on this ruling; P5 does not start before it.

### Rulings and the SDK record, after P0 pass 2 (2026-12-22)

Records only; nothing was built, staged or committed.

**The stop, ruled (owner, quoted): "Always rewrite the dir's DACL (Recommended)".** Option 1 above. MADR row DR21: `--fix`
repairs the entries below each private directory, then always re-applies that directory's DACL (the user's SID and `SYSTEM`,
PV1), so the children re-inherit. DR4 and S8 point to it; P5 steps 3, 6 and 7 carry its test and plants.

**go-llmprovider-sdk `0103-MADR-export-the-owner-permission-package.md` (an uncommitted draft), its list "What gobble 0092
must change", item by item:**

| SDK item | 0092's answer |
| --- | --- |
| S6 and U2b-r: the SDK reports no skipped child (its W6, Q2 "Leave to gobble") | MADR U2b-w: `Inspect` before `EnsureDir`; when the directory was not in the form, a walk with `Inspect` after its success; P4 steps 4 to 6. S6 amended: met in gobble, not a DEP2 stop |
| DR4 and DR5: the repair order (its W8h, `Repair(FormNone)`, open as its Q7) | MADR DR21, written for the SDK record to cite; S8 amended: the directory repair writes even when converged. The note for the SDK record's author: `gobble-0092-p0b/answer-for-sdk-q7.md` in the scratch directory |
| E1-r and S3: an Administrators-owned directory under a linked parent is refused (its W4c, Q5) | MADR E1-l (gobble's message) and DR22 (the doctor's line); S3 and E1-r amended; P4 steps 1, 5, 6 and P5 |
| DEP4: the token store's **Changed** entry (its D7, Q4) | MADR DEP5; P4 step 0.3 |
| Its owner's Q6 ruling, "Refuse hard links; accept lock risk" | MADR DR23 (the doctor names the hard-link refusal); N3: the lock half does not apply, gobble never calls the SDK's `LockRefresh` |

The SDK version expected is the next minor after v1.35.2 (MADR D7, DEP1, per the SDK record's D7); DEP1 still reads "TBD by
the tag". No row is open. P5 waits only for the SDK's tag (the dependency gate).

### P1, pass 1 (2026-12-22)

**Verdict: built; every row of P1 green, every plant caught.** Base `f81c306`. Nothing staged or committed. The files are
P1's only: the new package `internal/fsaccess/` (`doc.go`, `explain.go`, `explain_unix.go`, `explain_windows.go`, `report.go`
and their tests `explain_test.go`, `explain_unix_test.go`, `explain_windows_test.go`, `report_test.go`,
`token_windows_test.go`), and this entry. No file of another record's work was touched. Every run below used a scratch clone
at `f81c306` holding only these files.

**Step 0, re-ground.** The lines the MADR cites for P1's rows, read with `git show f81c306:<path>`: F18's
`internal/fsx/rename_windows.go:11-13` (`transient`: `ERROR_ACCESS_DENIED` or `ERROR_SHARING_VIOLATION`); F4's
`internal/auth/clients.go:115`; F15's `internal/cli/auth.go:517-569` (`runJSON`, `statusError`); S13's
`internal/appdirs/security_windows.go:47-61` (`currentUserSID`); and `internal/fsx/write.go:213-242` (`renameWindow`, 2 s,
which K1g's test waits out). All the same, none moved.

**What was built (MADR D1, X6 to X8, X12, X13, K1d, K1g, K6f, U1).**

* `Explain(path, action string, err error) error` returns an `*Error` that wraps `err` (`Unwrap`) and reads `cannot <action>
  <path>: <cause>[; <fix>]`. Causes: access denied, owned by another account (with its name, or SID or uid), owner cannot be
  read (with "likely cause: gobble ran as administrator once"), the read-only attribute, the file system read-only, disk full,
  another program may be holding it; any other error gives the system's text without the repeated path. Fixes: the doctor
  command, with "from an administrator terminal opened as your own account (Run as administrator)" for a Windows owner
  fault; Unix's foreign owner `run sudo chown -R <user> "<role dir>", then "gobble doctor permissions" to check`; none for a
  cause that is not a permission. A nil error is nil; an `*Error` is returned unchanged. Nothing reads a file's contents.
* The owner lookup and the fix text sit behind the seams P1 step 2 names (`inspect`, `currentUser`, `goos`). Windows reads
  the owner with `GetNamedSecurityInfo` and the token user through the process token's pseudo handle, so a thread that
  impersonates the harness token reads it too; Unix reads `Lstat`'s uid. A path that does not exist, or (Unix) whose
  directory cannot be searched, is judged by the nearest directory above it that can be read, and the message names it.
* `Reporter`: `NewReporter(sink)`, `Report(err) bool`, once per path per run, keyed by the `*Error`'s path (any other error
  by its text), safe for concurrent use.
* Choices made inside D1, recorded for review: the action words are D1's five and `replace` (the write through a temporary
  file and a rename that D1's "a replace whose target the user owns" names); a sharing or lock violation is "another program
  may be holding it" for any action (K6f's log append); Windows access denied on a file the user owns, not read-only and not a
  replace, is "access denied" with the doctor command without the administrator words (D1 gives those to owner faults only).
* **For P2 (not a deviation).** D1's Unix `chown` names "the role directory that holds the path"; `fsaccess` cannot import
  `appdirs`, because P4 makes `EnsurePrivateDir` report through D1 (U2b-w). So the role directories are handed in with
  `fsaccess.SetRoleDirs(...)`, and until a caller does, the fix names the directory that holds the path. P2's `main.go`
  (in Scope) registers them once the directories resolve.
* The filtered-token harness (Rules, "Elevated tests") is in `token_windows_test.go`, beside its first user. P3 and P4 need it
  in their own packages; moving it to an importable test package then is theirs.

**Red, then green.** Red at the base: the tests over a stub of the package that does what the tree does today, returning the
error unchanged and reporting every time (`sync.py --stub`). This macOS machine, `go test -count=1 -v ./internal/fsaccess/`,
exit 1; a Windows laptop through `run-on-host --need windows` ("laptop A" below; pick-host chose it), exit 1. First failure
lines, paths shortened:

| Test (row) | Red line |
| --- | --- |
| `TestExplainOwnership` (K1d, U1) | `FAIL K1d-windows-administrators: Explain returned *fs.PathError, want *Error`; Windows real: `FAIL administrators-owned: Explain: &fs.PathError{Op:"open", …, Err:0x5}, want CauseOwner "BUILTIN\\Administrators"` |
| `TestExplainNonPermissionCause` (X7) | `FAIL disk-full: Explain returned *fs.PathError, want *Error` |
| `TestExplainNamesDoctor` (X12) | `FAIL windows-owner: "run \"gobble doctor permissions --fix\" from an administrator terminal opened as your own account (Run as administrator)" not in "open …/kept.json: permission denied"` |
| `TestExplainReportsOncePerPath` (X6) | `FAIL once: the sink was called 1600 times, want 2 (one per path)` |
| `TestReplaceHeldSaysAnotherProgram` (K1g, K6f; Windows) | `FAIL K1g-auth.json-replace: Explain: &os.LinkError{Op:"rename", …, Err:0x5}, want CauseHeld with no fix`; `FAIL K6f-log-append: Explain: &fs.PathError{…, Err:0x20}, want CauseHeld with no fix` |
| `TestExplainHasNoContents` (X8), `TestExplainWrapsError` (X13) | green at the base, which returns the original error: their red is their plant (Rules, "Red, then green": new behaviour) |

Green: this macOS machine, `go test -count=1 -v ./internal/fsaccess/ ./internal/archtest/`, exit 0, every test and subtest
PASS, none skipped. The other Windows laptop ("laptop B"; pick-host chose it), `run-on-host --need windows -- go test
-count=1 -v ./internal/fsaccess/`, exit 0, every test and subtest PASS, none skipped: `real/user-owned`, `real/read-only-attribute`, `real/administrators-owned` (the
owner set to Administrators with 0.13.0's file DACL from the elevated SSH token and checked first, as EV1 asks; the elevated
token's lookup names `BUILTIN\Administrators`; under the harness token the open is refused and the text says the owner
cannot be read), and K1g and K6f, where the system's errors were `rename …: Access is denied.` (after fsx's 2 s of retries)
and `open …: The process cannot access the file because it is being used by another process.` The first green run, on
laptop A, failed three seam cases (`K1d-unix-root`, `U1-unix-role-dir-of-another-account`, `unix-owner`; every Windows case
there passed): the seam replaces the system's name, not the host's path rules, so `SetRoleDirs` cleaned a Unix role
directory to the Windows spelling. The test now expects the host's spelling (`filepath.FromSlash`); the
assertion is unchanged otherwise. Second run green.

**Plants** (go-shared `plant.py` at `f415f1c`, a clean scratch clone; command plants scoped to the row's test, each `want`
the test's own FAIL text). This macOS machine: `plants: 9 run, 9 caught, 0 not caught`: X6 report every time (`FAIL once: the
sink was called 1600 times`); X6 the reporter unlocked, under `-race -count=5` (`race detected during execution of test`); X7
`ENOSPC` and `EROFS` as access denied (`FAIL disk-full: cause 1 permission true …`); X8 the contents appended to the fix
(`FAIL contents: "sk-test-SECRET-0092-do-not-print" in …`); X12 `icacls` in the Windows owner fix (`FAIL windows-owner:`); K1d
the Windows and Unix fix text swapped (`FAIL K1d-windows-administrators:`); U1 the same swap (`FAIL
U1-windows-another-account:`) and the chown naming the path's directory, not the role directory (`FAIL
U1-unix-role-dir-of-another-account:`); X13 `fmt.Errorf("%v", e)` (`FAIL wraps: errors.Is(…)`). Laptop B, through
`run-on-host --need windows --with-git`, `plant.py` and the plants file copied into the scratch clone (so its first line reads
`plant.py: go-shared unversioned`): `plants: 4 run, 4 caught, 0 not caught`: K1g the doctor command given for "another program
may be holding it" (`FAIL K1g-auth.json-replace: Explain: … Cause:7 …, want CauseHeld with no fix`); K6f the same plant
(`FAIL K6f-log-append:`); K1d the fix text swapped, caught by the real Administrators-owned file (`FAIL administrators-owned:
"run \"gobble doctor permissions --fix\" from an administrator terminal …" not in …`); X12 the owner that cannot be read
treated as access denied, caught by the harness token's real refusal (`FAIL owner-unreadable: Explain: … Cause:1 …`, whose
red the base run could not reach). In all, 13 plants, 13 caught.

**Gates.** `make pre-add-check` over the ten files (gofmt, golangci-lint over both modules, govulncheck): exit 0, `10 file(s)
clean`; golangci-lint for `GOOS=windows` and `GOOS=linux` over `./internal/fsaccess/`: `0 issues` each; `go vet` for darwin,
windows and linux: exit 0; `./internal/archtest/` green (no import rule names the new package). `check_test_isolation.py --run
'^(TestExplain|TestReplaceHeld)'` through `run-on-host --need any --no-wsl`, which chose laptop A: exit
0, `files written above the temp roots: 0`, `entries left in the temp roots: 0`. On the scratch clone with this entry: `make
check-records` exit 0 (`rows=164 fail=0 skipped=16`); `make markdownlint` exit 0 (`67 files`, `0 issues`; the repository's
configuration leaves the MADR and PLAN files out).

**Race.** `TestExplainReportsOncePerPath`, `GOMAXPROCS=2 go test -race -count=50`: this macOS machine through `run-heavy`, exit
0, 50 PASS, on the final `report.go` and `report_test.go` (a later edit renamed a constant in `explain.go` and changed seam
expectations in `explain_test.go` only; a repeat after it waited behind other sessions' runs in this machine's queue and was
withdrawn); the Linux machine through `run-on-host --need linux --no-wsl --race`, on the final files, exit 0, 50 PASS, no
race reported.

**Not done.** No call site uses `Explain` yet: that is P2 and P3. Nothing touched `internal/cli`, `internal/appdirs` or any
caller. `docs/README.md` needs no change (the pair's rows and status are unchanged).

### P1, pass 3 (2026-12-22)

**Deviation (2026-12-22): a third pass of P1.** Rules, "Stops": a third pass of one phase is a stop, so it was put to the
owner, who ruled it with the questions below; this pass is that ruling's.

**Pass 2, recorded here (it stopped before any record).** P1's read-only review of pass 1 returned FIX REQUIRED: `Explain`
dropped a caller's wrapping and a join's other errors (X13); P2 had no step that makes `main` register the role directories
(RD1); the `sudo chown` text was not shell-safe when pasted (X14); "once per path" did not treat `/a//b` and `/a/./b` as one
path (X6); two cases no row covered, a Unix symlink (SL1) and a Windows deny-ACL refusal (DA1). Pass 2 began the fixes and,
on go-llmprovider-sdk 0103 P0.6's finding (every privilege enabled in the agents' SSH sessions), re-ran P0 pass 2's probes
on the Windows laptop with every privilege disabled. One result changed (case i6, MADR F22 as corrected), which DR21's order
rested on, so pass 2 stopped with its fixes saved and not applied; the tree stayed as pass 1 left it.

**The owner's rulings, quoted, recorded before any code** (MADR "Rulings of 2026-12-22, P1 pass 2", and the amendments to
F22, X6, X12, X13, S3, S8, DR6, DR21, EV1 and the note for SDK 0103's Q7): "Disable all privileges (Recommended)": EV1a.
"Folder first, then owners (Recommended)": DR21, S8, F22; the note for the SDK record's author corrected, with a dated
correction, in the scratch directory. "Fixture enables only SeRestore (Recommended)": EV1b. "Confirm all (Recommended)":
X15 to X17. "Follow to the target (Recommended)": SL1. "Inspect and name it (Recommended)": DA1 (P4). The review's P2
hand-off: RD1 (P2 step 8). P1 step 5 lists this pass's work. No file is added to P1's scope.

**Verdict: built; every P1 row green, every plant caught.** Base `f81c306`, with pass 1's files. Nothing staged or
committed. Every run used a scratch clone at `f81c306` holding only the `internal/fsaccess/` files and the two 0092
records. Three test files are new: `explain_target_test.go`, `quote_unix_test.go`, `main_windows_test.go`.

**What changed (pass 2's saved patch, each hunk read against pass 1's files and applied by hand).**

* X13: `Explain` returns an error that already holds an `*Error` as it is, wrapped or joined.
* X14: the `sudo chown` text single-quotes each path (`shellQuote`); the login name is bare only when it is letters,
  digits and `._-+@` (`shellWord`). The patch's comment on `shellQuote` was reworded: `gofmt` turns the two quotes of
  `'\''` in a doc comment into a typographic quote.
* X6: the reporter keys on `pathKey`: `filepath.Clean`, and `strings.ToLower` when the system seam is Windows.
* SL1: Unix's `inspectPath` follows a symlink, at most 40 links; `Error.Target`; the cause and the one-entry `chown` name
  the target, or for a dangling one the directory above it whose owner was read.
* EV1a: `main_windows_test.go`'s `TestMain` disables every privilege on the process token and stops with `FAIL EV1:`
  if one stays enabled; `asElevated` (EV1's simulated administrator: `ImpersonateSelf`, default owner Administrators) and
  `asHarness` check their thread token holds none. The Administrators-owned file of `TestExplainOwnership`'s real case is
  now created by `asElevated`, where pass 1 set its owner from the session's token.
* X15: `TestExplainNamesDoctor`'s two replace cases now assert the literal `cannot replace <path>`. Their expected text
  was built from the `Replace` constant, so X15's plant (spell `Replace` as `write`) was not caught on the first run; the
  assertion is tighter, not looser.

**Red, then green.** Red on pass 1's sources with this pass's tests (`sync.py --base`; the two files that use the new
names left out, their red is their plants), this macOS machine, `go test -count=1 -v ./internal/fsaccess/`, exit 1:

| Test (row) | Red line |
| --- | --- |
| `TestExplainWrapsError` (X13) | `FAIL wraps-wrapper: Explain("save history: cannot read …") = cannot read …, want the wrapper's text unchanged`; `FAIL wraps-join: … want the join's text unchanged` |
| `TestExplainChownFixShellSafe` (X14) | `FAIL plain-user: fix` (`got … chown -R alice "/home/alice/g"x $(echo injected); …"`) and `FAIL user-with-backslash: fix` |
| `TestExplainOwnership`, `TestExplainNamesDoctor` (X14 in X12's text) | `FAIL K1d-unix-root: "run sudo chown -R alice '/home/alice/.local/state/gobble', …" not in "… \"/home/alice/.local/state/gobble\" …"` |
| `TestExplainReportsOncePerPath` (X6) | `FAIL once: the sink was called 6 times, want 2 (one per path)`; `FAIL case-fold: on windows two spellings differing in case were reported 2 times, want 1` |
| `TestExplainFollowsSymlink` (SL1) | `FAIL absolute-link: Explain: &fsaccess.Error{… Cause:1 …}, want CauseOwner root read at /etc/passwd`; the same for `relative-chain` and `dangling-link` (`/private/etc` on this machine) |

Green: this macOS machine, `go test -count=1 -v ./internal/fsaccess/ ./internal/archtest/`, exit 0, every test and
subtest PASS, none skipped. The Windows laptop that pass 1 called laptop A, through `run-on-host --need windows`, `go test
-count=1 -v ./internal/fsaccess/`, exit 0, 38 PASS lines, none skipped or failed, on the final files: `TestEV1ThreadsHaveNoPrivileges`,
`TestExplainOwnership/real/administrators-owned` (made by `asElevated`, its owner checked to be Administrators first),
`real/user-owned`, `real/read-only-attribute`, the K1g and K6f cases, and the seam tests, `case-fold` included. The Linux
machine ran the same tests inside `check_test_isolation.py` (below), exit 0, `TestExplainFollowsSymlink` among them.

**Plants** (go-shared `plant.py` at `f415f1c`; each scoped to its row's test, each `want` the test's own failure text).
Windows, laptop A, through `run-on-host --need windows --with-git`, `plant.py` and the plants file shipped with `--extra`:
`plants: 8 run, 8 caught, 0 not caught`: EV1a the disable removed (`FAIL EV1: privileges enabled on the process token:
SeIncreaseQuotaPrivilege, SeSecurityPrivilege, SeTakeOwnershipPrivilege, …`); EV1a the disable and the start's check
removed (`token_windows_test.go:207: FAIL EV1: privileges enabled on the simulated administrator thread: …`), and the same
caught in `TestExplainOwnership`'s real case (`explain_windows_test.go:77: FAIL EV1: …`); EV1 the default owner left the
user (`FAIL EV1: the simulated administrator's default owner is S-1-5-21-…, not Administrators`); K1g and K6f/X16 the
doctor command given for a held file; K1d the fix text swapped (`FAIL administrators-owned:`); X12 the unreadable owner as
access denied (`FAIL owner-unreadable:`). This macOS machine, through `run-heavy`, on the final files: `plants: 20 run,
20 caught, 0 not caught`: pass 1's nine, re-anchored, and X13 the inner `*Error` returned (`FAIL wraps-wrapper:`); X14 double
quotes for the role directory (`FAIL plain-user: fix`) and for a target (`FAIL symlink-target: fix`), and a `'` left
unescaped (`FAIL round-trip "/home/alice/g\"x $(echo injected); echo injected 'q": sh: exit status 2`); X6 the raw path as
key (`FAIL once: the sink was called 6 times`) and no case fold (`FAIL case-fold: on windows …`); SL1 no follow (`FAIL
absolute-link: Explain: …`), no bound on the links followed (`panic: test timed out after 20s`), and `chown -R` for a target
(`FAIL absolute-link: "chown -R" in …`); X15 `Replace` spelled `write` (`FAIL windows-replace-own-file:`; not caught on the
first run, above); X17 the administrator words for the user's own file (`FAIL windows-denied: "administrator" in …`). In
all, 28 plants, 28 caught.

**Gates.** `make pre-add-check` over the 13 files: exit 0, `13 file(s) clean (gofmt, golangci-lint, govulncheck)`;
golangci-lint over `./internal/fsaccess/` for darwin, `GOOS=windows` and `GOOS=linux`: `0 issues` each; `go vet` for the
three: exit 0; `./internal/archtest/` green. `check_test_isolation.py --run '^(TestExplain|TestReplaceHeld|TestShellQuote|TestEV1)'`
through `run-on-host --need any --no-wsl`, which chose the Linux machine: exit 0, `files written above the temp roots: 0`,
`entries left in the temp roots: 0`. On the scratch clone with the two records: `make check-records` exit 0
(`rows=164 fail=0 skipped=16`); `make markdownlint` exit 0 (`67 files`, `0 issues`; the configuration leaves the MADR and
PLAN files out). A column check of every table row in the two records: none short or long.

**Race.** `TestExplainReportsOncePerPath` on the final `report.go` and `report_test.go`, `GOMAXPROCS=2 go test -race
-count=50`, this macOS machine through `run-heavy`: exit 0, 50 PASS, no race reported. The Linux repeat is the
coordinator's pre-push run.

**Not done.** P2's RD1 and P4's DA1 are recorded, not built. No call site uses `Explain` yet. `docs/README.md` needs no
change: the pair's rows and status at HEAD are still true.

### P1, pass 4 (2026-12-22)

**Deviation (2026-12-22): a fourth pass of P1.** Rules, "Stops": a third pass of one phase is a stop, and pass 3 ended
with a safety point that is a decision, not a defect in a decided row. Found: SL1 follows a symlink to its target and the
fix names the path whose owner was read, so a gobble file that is a link into a system folder, or a dangling link below
one, is answered with `sudo chown <user> '/private/etc'` (a link to `/etc/passwd` reads at `/etc/passwd`; a dangling link
below `/etc` reads at `/private/etc` on macOS). Pasting it would hand a system folder to the user. Consequence of doing
nothing: P2 and P3 would ship that text at every call site. Put to the owner, who ruled, quoted: "Never outside gobble's
folders (Recommended)". Recorded before any code: MADR row SL2 (under "Rulings of 2026-12-22, P1 pass 4"), with dated
notes on SL1 and X14. SL1 and X14 are amended, not rewritten: inside the folders they hold as before. P1 step 6 below is
this pass's work. No file is added to P1's scope; `explain_target_test.go` and `explain_unix_test.go` gain cases.

**What "outside" means before P2 registers the role directories (the ruling's second question, answered from SL1 and
RD1).** SL1 names the path whose owner was read, and its `Error.OwnerOf`; RD1 says that "until then the fix names the
directory that holds the path" (P1 pass 1: `roleDirFor`). The scope SL2 uses is therefore the one the fix already uses:
the deepest directory registered through `SetRoleDirs` that holds the link, else the directory that holds the link. With
nothing registered, a link's own directory is the only folder known to be gobble's, so a target in it or below it is
inside, and anything else (a system path, a parent of the link's directory) is outside. This errs the safe way: before
P2, a link to a file in another of gobble's folders gets no command; after P2 registers the four, it does.
`TestExplainLinkScope/no-roles-link-to-sibling` and `no-roles-link-elsewhere` pin both halves.

**Verdict: built; every P1 row green, every plant caught.** Base `f81c306` with passes 1 to 3's files. Nothing staged or
committed. Every run used a scratch clone at `f81c306` holding the `internal/fsaccess/` files and the two 0092 records.

**What changed.** `explain.go`: `fix` gives a symlink target's one-entry `chown` only when `within(e.OwnerOf,
roleDirFor(e.Path))`, else `outsideLinkFix` (a new constant); nothing else in the package changed. Tests:
`TestExplainLinkScope` (new, `explain_target_test.go`, 11 cases: `system-path-etc`, `system-path-private-etc`,
`dangling-parent-outside`, `parent-of-role-dir-is-outside`, `dot-dot-out-of-role-dir`, `sibling-sharing-the-prefix`,
`no-roles-link-elsewhere`, `no-roles-link-to-sibling`, `inside-file`, `inside-dangling`, `inside-the-role-dir-itself`);
`TestExplainFollowsSymlink` (real links) now asserts the outside text and no command; `TestExplainChownFixShellSafeTarget`
moved its target inside the role directory.

**Red, then green.** Red: the clone with `explain.go`'s scope check removed (pass 3's behaviour; `sync.py --red`), this
macOS machine, `go test -count=1 -v ./internal/fsaccess/`, exit 1: `TestExplainLinkScope` failed its seven outside cases
(`FAIL system-path-etc: "link points outside gobble's folders: …" not in "cannot read …/auth.json: access denied: it links
to /etc/passwd, which is owned by root, not by you; run sudo chown alice '/etc/passwd', then …"`; the same for
`system-path-private-etc` with `'/private/etc'`, `dangling-parent-outside`, `parent-of-role-dir-is-outside`,
`dot-dot-out-of-role-dir`, `sibling-sharing-the-prefix`, `no-roles-link-elsewhere`), and `TestExplainFollowsSymlink` its
three (`absolute-link`, `relative-chain`, `dangling-link`). The four inside cases and `no-roles-link-to-sibling` passed on
both sides, as designed. Green: this macOS machine, `go test -count=1 -v ./internal/fsaccess/ ./internal/archtest/`, exit
0, 128 PASS, none failed or skipped; the Windows laptop, `go test -count=1 -v ./internal/fsaccess/` through `run-on-host
--need windows`, exit 0, 50 PASS, none failed or skipped.

**Plants** (go-shared `plant.py`, the copy pass 3 used; each scoped to its row's test). This macOS machine, through
`run-heavy`: `plants: 26 run, 26 caught, 0 not caught`; the Windows laptop, through `run-on-host --need windows
--with-git`: `plants: 8 run, 8 caught, 0 not caught`; in all 34, 34 caught (pass 3's 28, with SL1's `chown -R` plant
re-aimed at `TestExplainLinkScope`, `FAIL inside-file:`, because the real-link test no longer reaches a `chown`; and six new
for SL2). The new six: the scope check removed (`FAIL system-path-etc:`, and in the real-link test `FAIL absolute-link:`);
the scope widened to the whole file system (`FAIL dangling-parent-outside:`); narrowed so an inside target is outside (`FAIL
inside-file: "run sudo chown alice '…/gobble/real/auth.json', …" not in …`); a string-prefix compare instead of a path
compare (`FAIL sibling-sharing-the-prefix:`); and every target outside when no role directory is registered (`FAIL
no-roles-link-to-sibling:`).

**Gates**, each run once on the final files (the Linux lint and vet were each first run without `CGO_ENABLED=0` and failed
to cross-build `os/user` with cgo on, an environment fault; both were run again with `CGO_ENABLED=0`, as pass 3 had them, exit 0): `make pre-add-check` over the 13 files:
exit 0; `golangci-lint run ./internal/fsaccess/` for darwin, `GOOS=linux` and `GOOS=windows`: `0 issues` each; `go vet` for
the three: exit 0; `./internal/archtest/` green (in the run above); `check_test_isolation.py --run
'^(TestExplain|TestReplaceHeld|TestShellQuote|TestEV1)'` through `run-on-host --need any --no-wsl`, which chose the Linux
machine: exit 0, `files written above the temp roots: 0`, `entries left in the temp roots: 0`; `make check-records` exit 0
(`rows=164 fail=0 skipped=16`); `make markdownlint` exit 0. A column check of every table row in the two records: none short
or long.

**Not done.** P2's RD1 and P4's DA1 are recorded, not built. No call site uses `Explain` yet. A fix for a link inside the
folders is still tested only through the seam: a real root-owned file inside a role directory needs root to make. `docs/README.md`
needs no change.

### P1, pass 5 (2026-12-22)

**Deviation (2026-12-22): a fifth pass of P1.** Rules, "Stops": a third pass of one phase is a stop. Pass 4's read-only
delta review returned FIX REQUIRED on three escapes from MADR SL2, each reproduced by the reviewer on this macOS machine
with real links: (A, critical, `explain.go:313` with `explain_unix.go:27`, `:31-33`) the scope check compared cleaned
strings and never resolved the path read, so `<role>/sub -> /etc` with `<role>/auth.json -> sub/hosts` produced `sudo
chown <user> '<role>/sub/hosts'`, and a dangling `<role>/history -> sub/ssh/gone` produced `sudo chown <user>
'<role>/sub/ssh'`; (B, critical, `explain.go:222-224` and `:313`) with no role directory holding the link, the scope fell
back to the link's own directory, so a link in `/etc` to a sibling file got a `chown`; (C, important, `explain.go:318`) the
non-link `sudo chown -R <user> '<roleDirFor(path)>'` had no scope check, so for a path outside every role directory it named
`filepath.Dir(path)`. All three are pass 4's own code, not pre-existing. Consequence of doing nothing: P2 and P3 would ship
commands that hand system files to the user. Put to the owner, who ruled, quoted: "Pass 5: resolve and fix (Recommended)"
and "No command outside, both (Recommended)". Recorded before any code: MADR rows SL3 and SL4 (under "Rulings of
2026-12-22, P1 pass 5"), with dated notes on SL1, SL2 (its false statement struck through), X12, X14 and RD1. P1 step 7 is
this pass's work. No file is added to P1's scope; `explain_target_test.go` and `explain_unix_test.go` gain tests.

**Base.** HEAD moved to `3ca4bf8` during this pass: another session's 0085 Phase 3 commit on top of `f81c306`, touching
the 0085 records, `docs/guides/developing.md` and `scripts/check_plan_session.py`, no `internal/fsaccess/` file and no 0092
record. Every run used a scratch clone at `3ca4bf8` holding this pass's `internal/fsaccess/` files and the two 0092
records. Nothing staged or committed.

**Verdict: built; every P1 row green, every plant caught.**

**What changed.** `explain.go`: a `resolve` seam over `resolvePath(p, pastDenied)` (`filepath.EvalSymlinks`; on a
not-exist error, the deepest existing ancestor resolved and the rest joined back, unless the name is there as a link that
leads nowhere; any other error is unresolvable, and so outside; with `pastDenied`, a component the user may not search is
walked past); `scopeFor` (the deepest registered role directory, resolved, that holds a resolved path, compared by
`under`, component-wise); `heldBy` (the path's directory resolved past a denied component, its name kept); `fix` gives no
command when `heldBy` finds no role directory, link or `chown -R`, with `outsidePathFix` (`<path> is outside gobble's
folders, so gobble gives no command for it`); a link's path read is resolved strictly and its `chown` names the resolved
path; the `chown -R` names the resolved role directory. `roleDirFor` and `within` are gone. One choice inside the rulings,
recorded in SL4: a strict resolution in the held check would make a path below a directory the user may not search (a
root-owned `0o700` directory a `sudo gobble` left inside a role directory) unresolvable and so lose X12's `chown -R <role
dir>`, a decided outcome; the held check walks past it instead (gobble's own access stopped there, and the command names
only the resolved role directory), while the path read stays strict. Tests: `TestExplainLinkScopeRealLinks` (new, Unix,
11 cases on real links: the role directory registered through a symlink to it, under the temporary directory, which on
this macOS machine is itself under `/var`, a link to `/private/var`; only the owner replaced, by `withRootOwner`; the
expected login name the runtime user's), `TestExplainOwnerScope` (new, 4 cases), `TestExplainLinkScope` (`no-roles-link-to-sibling`
and `no-roles-link-elsewhere` rewritten to no command and the outside text, `link-outside-role-target-inside` added),
`TestExplainFollowsSymlink` (its temporary directory registered as the role directory, so its links are held and it
still asserts SL2's text). `withSeams` makes the resolution lexical, since its paths are made up.

**Red, then green.** Red: this pass's tests over pass 4's sources (`sync.py --red`: pass 4's non-test files from a
snapshot, plus a scratch-only shim that declares `resolve`, which pass 4's code never calls, and `outsidePathFix`; no
behaviour), this macOS machine, `go test -count=1 -v ./internal/fsaccess/`, exit 1, 17 cases failed: `TestExplainLinkScope`
`no-roles-link-elsewhere` (`fix "the link points outside gobble's folders: …", want "/home/alice/g/auth.json is outside
gobble's folders, …"`), `no-roles-link-to-sibling` (`fix "run sudo chown alice '/home/alice/g/real.json', …"`, finding B),
`link-outside-role-target-inside`; `TestExplainOwnerScope` `no-roles-file` (`fix "run sudo chown -R alice '/home/alice/g',
…"`, finding C), `registered-file-outside` (`'/srv/other'`), `registered-sibling-sharing-the-prefix`;
`TestExplainLinkScopeRealLinks`, all 11: `folder-link-out-leaf-through-it` and `folder-link-out-dangling-through-it`
(`"chown" in "… it links to <tmp>/role/sub/hosts …"`, finding A), `folder-link-in-leaf-through-it`,
`folder-link-in-dangling-through-it`, `role-dir-through-symlink-link-to-sibling`, `role-dir-through-symlink-non-link` and
`unsearchable-dir-inside` (the unresolved path named), `non-link-through-folder-link-out`, `link-loop`, `dangling-folder-link-on-the-way` and
`no-roles` (a command given). Green on the final files: this macOS machine, `go test -count=1 -v ./internal/fsaccess/
./internal/archtest/` through `run-heavy`, exit 0, 146 PASS, none failed or skipped; the Windows laptop, `go test -count=1
-v ./internal/fsaccess/` through `run-on-host --need windows`, exit 0, 56 PASS, none failed or skipped; the Linux machine
ran the package inside `check_test_isolation.py` (below), exit 0.

**The Windows question (MADR F25).** Does `GetNamedSecurityInfo` in `explain_windows.go:31` follow reparse points? A
throwaway test in a second scratch clone, on the Windows laptop through `run-on-host --need windows`, under EV1a (every
privilege disabled): a file and a directory created by EV1's simulated administrator (owner `BUILTIN\Administrators`,
read back); a junction to the directory and one to a removed directory (`mklink /J`), a file symlink, a directory
symlink and a dangling file symlink (`os.Symlink`, which succeeded with no privilege enabled, so no fallback to a
junction only was needed), all made by the session's token, whose default owner is the user. For all five, the owner read
through a handle on the reparse point itself, the owner `GetNamedSecurityInfo` returns, and `inspectPath`'s owner were the
user; Administrators was never read. It does not follow them: SL2's "its lookup does not follow links" holds, recorded as
MADR F25 with a dated note on SL2. No fix is widened.

**Plants** (go-shared `plant.py`, the copy passes 3 and 4 used; each scoped to its row's test, each `want` the test's own
failure text). This macOS machine, through `run-heavy`: `plants: 36 run, 36 caught, 0 not caught`. The other Windows
laptop, through `run-on-host --need windows --with-git`: `plants: 8 run, 8 caught, 0 not caught`. In all 44, 44 caught:
pass 4's 34, with five re-anchored on this pass's code (X12 `icacls`, U1 the path's own directory named instead of the role
directory, X14 for the role directory and for the target, SL1 `chown -R` for a target), pass 4's SL2 plants re-anchored, and
pass 4's `SL2-no-roles-everything-outside` retired: it planted what SL4 now decides, so it cannot be caught; it is replaced
by its inverse, `SL4-own-folder-fallback`, and by `SL2-everything-outside` (every path outside even with a role directory
registered: `FAIL inside-file:`). New, ten: SL3 the resolution dropped (`FAIL folder-link-out-leaf-through-it: fix`), the
role directories left unresolved, the path read left unresolved, the unresolved path named (each `FAIL
folder-link-in-leaf-through-it: fix`), an unresolvable path taken as its cleaned self (`FAIL link-loop: fix`); SL4 the
own-folder fallback restored (`FAIL no-roles-link-to-sibling:`), the `chown -R`'s scope check removed (`FAIL
no-roles-file:`), the link's held check removed (`FAIL link-outside-role-target-inside:`), the held check stopped at a
denied component (`FAIL unsearchable-dir-inside: fix`), and a link that leads nowhere walked past (`FAIL
dangling-folder-link-on-the-way: fix`).

**Gates**, each run once on the final files: `make pre-add-check` over the 13 files through `run-heavy`: exit 0, `13
file(s) clean (gofmt, golangci-lint, govulncheck)`; `golangci-lint run ./internal/fsaccess/` for darwin, and with
`CGO_ENABLED=0` for `GOOS=linux` and `GOOS=windows`, through `run-heavy`: `0 issues` each; `go vet ./internal/fsaccess/` for
the three: exit 0; `./internal/archtest/` green (in the run above); `check_test_isolation.py --run
'^(TestExplain|TestReplaceHeld|TestShellQuote|TestEV1)'` through `run-on-host --need any --no-wsl`, which chose the Linux
machine: exit 0, `files written above the temp roots: 0`, `entries left in the temp roots: 0`; `make check-records` exit 0;
`make markdownlint` exit 0; a column check of every table row in the two records: none short or long. The lint, vet and
plant runs used files that differ from the final ones only in one doc comment of `explain_unix_test.go`, edited after
them; `make pre-add-check` and the final macOS run cover the final files.

**Not done.** P2's RD1 and P4's DA1 are recorded, not built. No call site uses `Explain` yet, so SL4's consequence (no
Unix `chown` before P2 registers the role directories) reaches no user until P2. A real root-owned file inside a role
directory still needs root to make; the real-link test replaces only the owner. `docs/README.md` needs no change.

### P2, pass 1 (2026-12-22)

**Base.** HEAD `214b5a2` (P1). Every run used a scratch clone of it holding this pass's files only; another session's
uncommitted 0089, 0090 and 0091 work in the shared tree was not touched or run. Nothing staged or committed.

**Rulings recorded first (2026-12-22, owner, quoted), before any code.** P1 pass 5's delta review raised two points:
"Guard at registration (Recommended)" (MADR RG1) and "Fold into P2 (Recommended)" (MADR SL5), under the MADR's "Rulings of
2026-12-22, P2 pass 1", with dated notes on SL1, SL3, SL4, RD1 and DR2. P2 step 9 is their work.

**Step 0, re-ground.** The lines the MADR cites for P2, read at `214b5a2`: F5's `internal/cli/credentials.go:63-69` and
`:77-82`; F6's `line.go:132` and `login.go:327-358` (`firstRun`) with `:274-276` (the round's `Error:`); F7's
`llm/provider/signin.go:365-367` (the `ownError` return) and `:151-159` (`SignInError`'s text); D4's `list.go:217-230`
(`ErrorKind`); F12's `internal/auth/store.go:362` (the lock) and `logins.go:72-78`; F15's `auth.go:517-569`; F20's
`credentials.go:240-256` and `modelflags.go:190-200`; F4's `store.go:412-433`, `clients.go:115`, `hostid.go:95`,
`migrate.go:314`; P2 step 7's `internal/auth/regular_test.go:36` and `internal/cli/regular_test.go:68`; RD1's
`internal/cli/main.go` (Main's `run`, before `migrateAuth`); RG1's and SL5's `internal/fsaccess/explain.go:264`, `:277`,
`:394` and `explain_unix.go:30-33`. All the same, none moved.

**What was built.**

* RG1 (`internal/fsaccess/explain.go`): `CheckRoleDir`, exported for P5's doctor, resolves a directory as SL3 does and
  refuses a volume root, a path inside DR2's system trees (each tree resolved, so `/etc` is `/private/etc` on macOS;
  Windows from `SystemRoot`, `ProgramFiles`, `ProgramFiles(x86)`, `ProgramData`), or one that cannot be resolved.
  `SetRoleDirs` registers only what it accepts and keeps the refused ones for the reason; the scope check applies the guard
  again as it resolves each registered directory. A path only a refused directory holds gets no command on either system,
  and the fix says why. `under` compares case-folded on Windows. `RoleDirs` reports the registered directories (RD1's test).
* SL5 (`explain.go`, `explain_unix.go`): `physical` takes each `..` after resolving the components before it; the owner
  lookup reads the path and each link target so resolved (a relative target is joined to its link's directory without
  cleaning), and the held check resolves the path's entry so; a component before a `..` that cannot be resolved leaves the
  owner unread and the path unheld.
* K1 (`internal/auth`): `Load`'s read error, `modify`'s directory and lock (`lockDir`, a held lock or an ended context keeps
  its label, L2), `write`'s create, write and replace, `clients.json`'s and `host-id`'s reads, writes and locks, the
  refresh lock, and the migration backup's file steps all go through `fsaccess.Explain`, naming the file itself (K6s:
  `clients.json` no longer says "auth.json:"). `CheckWrite` is D5's check: the directory and lock, `Load`, a temporary
  file beside `auth.json` secured as a save secures one, removed; never `auth.json` opened for writing.
* D4, X4, X10 (`llm/provider`): a sign-in's store is `ownStoreOf(store)`, whose every error is the caller's own, so
  `SignIn` returns the store's error as it is; `StartSignIn` returns `store.Load`'s error as it is, and `signInFailure`
  unwraps the store's own error from the engine's start, wait and save.
* `internal/cli`: the line session's start reads `authJSONError()` first and, when set, shows one error block and offers no
  sign-in (K1b-fr-r, K1h); the resolver's warning goes to the log file alone in the line session, so the block is the one
  terminal statement. `signIn` and `signInTo` run D5's check before any question or wizard (X1, K1c, K1h); a store fault
  from the wizard or `SetKey` gains "; the sign-in was not saved" (X2, X2b) and ends `firstRun`'s loop (D2, X2;
  `signInRound` reports a local fault). `noCredentialMessage` and `authMessage` add `auth.json`'s error (A1); an ACP
  prompt's no-credential error carries it too (`withAuthJSONError` in `modelProvider` and `providerFor`). `e.logins()`
  reports a failed save, a refresh's included, once per path per run (K1c, X6, X11). The ACP device key's `SetKey` fault
  is returned as it is (X10). `config validate`'s read error is D1's text (step 7). `run` calls `registerRoleDirs()` before
  `migrateAuth` (RD1).

**Choices inside the rows, recorded for review.**

* D5's check also runs at the top of `signIn`, before the provider question: D5 says "before any question", and `/login`,
  `gobble setup` and the first run ask which provider first.
* The wording for X2 ("says nothing was saved") and X2b ("the session was not saved") is one suffix, "; the sign-in was not
  saved": X2b's issued client is kept, so "nothing" would be false there.
* `TestMainRegistersRoleDirs` runs `Main` on a scratch home in the real layout and asserts, through `fsaccess.RoleDirs`,
  that the four role directories are registered; the `chown` naming the role directory is `fsaccess`'s own tested
  behaviour (SL3's and RG1's tests, through the owner seam, which `internal/cli` cannot reach). RD1's plant, the call
  dropped, is caught by it.
* `config validate`'s read loop (`internal/cli/config.go:366-371`) serves `auth.json` (P2 step 7) and K5b's and K5g's
  files (P3) alike, so D1's text now reaches all of them there; P3's K5b and K5g tests still pin those files.
* The P2 tests in `internal/cli` and `internal/auth` make their faults by mode (0o000, 0o500), so they are Unix-only
  (`//go:build unix`) and skip as root; the Windows cases of these rows are P4's (K1e-r and the rest).

**Scope note (2026-12-22).** Files the rows of P2 cite but the PLAN's Scope list did not name, edited here:
`internal/cli/agent.go` and `modelflags.go` (A1, F20), `agentauth.go` and `llm/provider/signinrun.go` (X10),
`internal/auth/logins.go` (F12's refresh lock) and `migrate.go` (K6s, F4's `:314`), `internal/cli/config.go` (P2 step 7).
No other record's file was touched. **Deviation, ratified 2026-12-22. Owner, verbatim: "Ratify, then delta review
(Recommended)".** These seven files join P2's Files, and the change to `TestStartSignInErrorsAreSignInErrors` below is
accepted as following from X10; a delta review checks both before the commit.

**Existing tests changed (step 7, and one more).** `TestLoadRefusesFIFO` (the prefix is now `cannot read <path>: `, no
command) and `TestConfigValidateRefusesFIFO` (`<path>: cannot read <path>: not a regular file`, no command), as step 7
names. One P0's inventory did not list: `TestStartSignInErrorsAreSignInErrors`'s unreadable-store case
(`llm/provider/signinrun_test.go:447-448`) pinned the old wrapping in a `*SignInError`, which X10 reverses; it now asserts
the store's own error, unwrapped, of kind "other". `TestExplainNamesDoctor` registers its made-up role directory after its
seams, as its other paths are resolved: on the disk `/home` is a link into `/System` on macOS, which RG1 refuses.

**Red, then green.** Red: this pass's tests over `214b5a2`'s sources (a scratch-only shim declaring `CheckRoleDir`,
`RoleDirError`, `systemTrees` and `RoleDirs` with no behaviour), this macOS machine, single packages, every new test red
but one. First lines, paths shortened to `<tmp>` and the account to `<user>`:

| Test (row) | Red line |
| --- | --- |
| `TestSetRoleDirsGuard` (RG1) | `FAIL link-to-etc: registered ["<tmp>/etc-link"], want it refused`; `FAIL root: registered ["/"]` |
| `TestCheckRoleDirLists` (RG1) | `FAIL volume-root /: want it refused` (the shim; new behaviour) |
| `TestExplainDotDotThroughLink` (SL5) | `FAIL link-dotdot-through-folder-link: … Cause:1 …, want CauseOwner root read at /private/etc/passwd`; `FAIL path-dotdot-through-folder-link: fix "run sudo chown -R <user> '<tmp>/role'…"` |
| `TestAuthUnreadableNamesPathAndFix` (K1b, K1f) | `FAIL auth-login: exit 1, wizard called 1 times`; `FAIL logout: … not in "auth.json: open …"`; the others likewise |
| `TestAuthStatusJSONUnreadableHasFix` (X5) | `FAIL json: "cannot read <tmp>/auth.json: access denied" not in "auth.json: open …"` |
| `TestSignInRefusedBeforeWizardWhenAuthUnreadable` (X1) | `FAIL wizard: called 1 times, want 0`; `FAIL questions: "Sign in to which provider?" in …` |
| `TestSignInRefusedBeforeWizardWhenAuthUnwritable` (K1c) | `FAIL unwritable: the wizard ran, wizard called 1 times` |
| `TestSignInRefusedWhenAuthCorrupt` (K1h) | `FAIL corrupt: "<tmp>/auth.json" not in "cancelled (EOF)"` |
| `TestSignInSaveFailsAfterBrowserEndsLoop` (X2) | `the save's error: not within 5 s` (the base prints the store's old text, with no D1) |
| `TestSignInPartialStateKeptClient` (X2b) | `FAIL partial: auth.json: open <tmp>/.auth.json.….tmp: permission denied, want D1's error` (first form of the test) |
| `TestRefreshSaveFailureWarnsOnce` (K1c) | `FAIL refresh: the warning … was printed 0 times, want once` |
| `TestLineStartUnreadableAuthOpensWithOneError` (K1b-fr-r) | `condition not met within 5 s` (the offer waits), then the path named 0 times |
| `TestLineStartCorruptAuthNoDoctor` (K1h) | `condition not met within 5 s`; the offer shown |
| `TestNoCredentialMessageNamesUnreadableAuth` (A1) | `FAIL print:`, `FAIL line-with-a-variable:`, `FAIL acp-prompt: … not in "llm: authentication failed: no model credential…"` |
| `TestACPSignInStoreFaultCarriesFix` (X10) | `FAIL acp: *provider.SignInError grok sign-in failed (other), want D1's error` |
| `TestMainRegistersRoleDirs` (RD1) | `FAIL register: GOBBLE_CONFIG_DIR (…) not registered; registered []` |
| `TestSecuredFilesNameThemselves` (K6s) | `FAIL clients.json-write: … "auth.json: open <tmp>/.auth.json.….tmp: permission denied"`; host-id and backup likewise |
| `TestSignInReturnsStoreErrorUnwrapped` (X4) | `FAIL load: SignIn returned a *SignInError (openai sign-in failed (other))` |
| `TestSignInCheckLeavesAbsentAuthAbsent` (K1a) | green at the base, which has no check: its red is its plant |

Two test setups were corrected after that run, neither an assertion: the pipe's write end is closed before a call that
could ask a question (on the base the questions waited on the pipe and the run had to be stopped), and X2b's save fails on
a directory at `auth.json`'s path rather than a read-only directory, so its plant (remove `clients.json`) can act.

Green, on the final files: the Windows laptop through `run-on-host --need windows`, `go test -count=1 ./internal/fsaccess/
./internal/auth/ ./internal/cli/`, exit 0; the Linux machine through `run-on-host --need linux --no-wsl`, `go test
-count=1 ./internal/fsaccess/ ./internal/auth/ ./llm/provider/ ./internal/cli/... ./internal/archtest/`, exit 0; this
macOS machine, `go test -count=1 ./internal/fsaccess/`, exit 0 (the `/private/etc` cases). A first Windows run (pick-host's
choice for `--need any`) failed one existing test, `TestSignInWithoutHostID` (its warning must name `host-id`): the
directory step's error named the directory, not the file it was making; `lockDir` and `placeHostID` now name the file, and
the next runs are green.

**Plants** (go-shared `plant.py`, the copy P1 used; each scoped to its row's test, each `want` the test's own failure
text; P1's plants re-run unchanged, all anchors still unique). The Windows laptop, through `run-on-host --need windows
--with-git`: `plants: 9 run, 9 caught, 0 not caught` (P1's eight and RG1's). The Linux machine, through `run-on-host --need linux --no-wsl --with-git`: `plants: 58 run, 58 caught, 0 not caught` (P1's 36 and 22 new), on the final files. The first full Unix run caught 56: X2's plant did not build (`declared and not used: local`; it now reads `case local && false`), and K1b-fr-r's test ended in `toPrompt`'s generic wait before its own assertion. `noFurtherOffer` now fails a re-offer with the test's own line before that wait, in the X2, K1b-fr-r and line-start K1h tests: an assertion added, none loosened.
New for P2: RG1 the guard dropped (`FAIL link-to-etc:`, `FAIL tree /etc:`, on Windows `FAIL volume-root:`) and checked
lexically (`FAIL link-to-etc:`); SL5 a relative target joined lexically (`FAIL link-dotdot-through-folder-link:`) and the
held check cleaned lexically (`FAIL path-dotdot-through-folder-link:`); K1b and X5 `Load`'s old label (`FAIL auth-status:`,
`FAIL json:`); K1b-fr-r the sign-in offered (`FAIL no-variable:`); K1h the doctor command named, at the line's start and at
the sign-in (`FAIL corrupt:`); X1 D5 removed (`FAIL signIn:`); K1c the write check made elsewhere (`FAIL unwritable:`) and
the refresh warned every time (`FAIL refresh:`); K1a the check creating `auth.json` (`FAIL absent:`); X2 the offer made
again after a local fault (`FAIL loop:`); X2b `clients.json` removed on failure (`FAIL partial:`); X4 and X10 wrapped
again (`FAIL load:`, `FAIL acp:`); A1 the addition skipped, in the message and for the ACP prompt (`FAIL print:`, `FAIL
acp-prompt:`); K6s the "auth.json:" label (`FAIL clients.json-write:`); RD1 the call dropped (`FAIL register:`).

**Gates.** `make pre-add-check`'s script, `scripts/go-precheck.sh` over the 27 files, through `run-on-host --need linux --no-wsl`: exit 0, `27 file(s) clean (gofmt, golangci-lint, govulncheck)`. golangci-lint and `go vet` over the four packages for darwin, linux and windows with `CGO_ENABLED=0`, on the Linux machine: exit 0 each (the first run found two, both fixed: `modernize` embedlit at `internal/cli/credentials.go`, `depguard` on `encoding/json` in the CLI test, now `jsonx`). `./internal/archtest/` green in the Linux run. `check_test_isolation.py --run` over P1's and this pass's tests, on the Linux machine: exit 0, `files written above the temp roots: 0`, `entries left in the temp roots: 0`. On the scratch clone with the two records: `make check-records` exit 0, `make markdownlint` exit 0. The Windows plants ran before the last two edits, which touched
`internal/cli` only; `internal/fsaccess`, which they cover, is unchanged since.

**Not done.** RD1's `chown` text through `Main` is asserted in `fsaccess`, not in `internal/cli` (above). P3's rows are not
built; P4's DA1 is recorded, not built. `docs/README.md` needs no change: the pair's rows and status at HEAD are still true.

### P2, pass 2 (2026-12-22)

**Deviation, 2026-12-22 (opened before any code).** P2 pass 1's full review returned FIX REQUIRED on tests only: the code
was correct, but RG1's re-check in the scope check (`internal/fsaccess/explain.go`, `scopeFor`) and five of X10's sites
(`llm/provider/signinrun.go` `:138`, `:193`, `:224`; `internal/cli/agentauth.go:110`; `internal/auth/logins.go:76`) could be
removed with every test green, and `systemTrees` read `runtime.GOOS` where its neighbours read the `goos` seam. The review
also found that on macOS `/home` links to `/System/Volumes/Data/home`, which RG1's `/System` entry refused. This pass is a
second build pass of P2, a deviation. **Owner, verbatim: "Pass 2: add the tests (Recommended)"** and **"Allow the data
volume (Recommended)"**. Recorded first, as MADR rows under "Rulings of 2026-12-22, P2 pass 2": RG2 (the swapped-link leg),
RG3 (the data volume), RG4 (the seam), X10w, X10s, X10k, X10l (a leg each) and X10t (open); with dated notes on RG1 and DR2.
**Files added to the pass:** none beyond P2's. The new tests are in `internal/fsaccess/guard_test.go`,
`internal/fsaccess/explain_test.go` (the set-up restored), `llm/provider/storeerr_0092_test.go`,
`internal/cli/fileaccess_0092_test.go` and `internal/auth/secured_0092_test.go`; the code is `internal/fsaccess/explain.go`
only.

**Base.** HEAD `5589366`, a scratch clone holding the 29 paths of P2 only; the other sessions' uncommitted files were not
touched or run. Nothing staged or committed.

**X10's reachability (probe, scratch clone, the real engine, SDK v1.35.2).** The SDK keeps the store's `*ownError`
reachable through `errors.As`: a `LoadClient` fault in the run ends `Wait` with the store's own error (`signinrun.go:193`
live), and a `Save` fault after the listing does (`:224`, gobble's own call). `signin.Start` returns only option checks;
`signinflow.Start` runs the sign-in on its own goroutine and reads the store there (`signinflow.go:489`), so **`:138` cannot
meet an `*ownError` and is not tested** (MADR row X10t, open). No fake test was written. **Decision needed, three options:**
(1) *recommended:* keep the site and record why, in row X10t as a note, at no cost to the code: if the engine's contract moves
a store read into the start, D1's text still reaches the client; (2) remove the site, so the start's error is always a
`*SignInError`: one line less, and a future engine that reads the store at the start would hide D1's text again; (3) test it
through the `startSignIn` seam with a fake engine that returns the store's own error: pins the branch, not the engine.
A `SaveClient` fault never reaches the caller at all (the engine ignores it): X2b's, not X10's.

**What was built.** `internal/fsaccess/explain.go` only: `systemTrees` reads the `goos` seam (RG4); `firmPath` and
`CheckRoleDir` take a resolved path on macOS's data volume without the volume's prefix (RG3), so `/home`'s firmlink
target is allowed, the data copy of `/Library`, `/usr` and `/etc`, the volume's root and `/System/Library` are refused,
and another system has no such rule. `TestExplainNamesDoctor`'s set-up is **restored** to P1's (its role directory
registered before the per-case seams, on the real disk): the pass-1 workaround is no longer needed, and the test is green on
this macOS machine with `/home` resolving into the data volume. DR2's doctor guard in P5 shares the rule through
`CheckRoleDir` (MADR note on DR2).

**New legs and the failure each plant gave** (a plant is each site reverted on a scratch copy; paths shortened, the account
`<user>`):

| Test (row) | Plant | Failure line |
| --- | --- | --- |
| `TestSetRoleDirsGuardSwappedLink` (RG2) | drop `CheckRoleDir(d) == nil` | `FAIL swapped-link: "chown" in "cannot read <tmp>/role/auth.json: owned by root, not by you; run sudo chown -R <user> '/…` (the reviewer's `'/private/etc'`) |
| `TestCheckRoleDirDataVolume` (RG3) | exemption dropped | `FAIL data-volume-home: CheckRoleDir(/System/Volumes/Data/home/gobble) = … inside the system folder /System, want it allowed` |
| `TestCheckRoleDirDataVolume` (RG3) | whole volume exempt | `FAIL data-volume-library: CheckRoleDir(/System/Volumes/Data/Library/gobble) = <nil>, want it refused as "inside the system folder /Library"` |
| `TestCheckRoleDirMacDataVolume` (RG3, macOS) | exemption dropped | `FAIL mac-home: CheckRoleDir(/home/gobble-0092-absent) = … resolves to /System/Volumes/Data/home/gobble-0092-absent, inside the system folder /System, want it allowed` |
| `TestSystemTreesFollowTheSeam` (RG4) | `runtime.GOOS` again | Unix: `FAIL as-windows: systemTrees = ["/etc" …`; Windows: `FAIL as-linux:` |
| `TestSignInRunReturnsStoreFaults/wait` (X10w) | `NewSignInError` at `:193` | `FAIL wait: Wait returned a *SignInError (openai sign-in failed (other)), want the store's error as it is` |
| `TestSignInRunReturnsStoreFaults/save` (X10s) | `NewSignInError` at `:224` | `FAIL save: Wait returned a *SignInError (openai sign-in failed (other)), want …` |
| `TestKeyRunReturnsStoreFault` (X10k) | the `fsaccess.Error` branch off | `FAIL key-store-fault: *provider.SignInError kilo sign-in failed (other), want the store's own error` |
| `TestLogins_LockRefreshNamesFileAndFix` (X10l) | the label `auth.json: grok refresh lock: …` again | `FAIL lock-fault: "cannot lock <tmp>/auth.json.grok.refresh.lock: access denied" not in "auth.json: grok refre…` |

Each leg passes on the final files: this macOS machine (`internal/fsaccess`, `internal/auth`, and the two single tests),
the Linux machine and the Windows laptop (below). The Windows laptop runs `TestSystemTreesFollowTheSeam` and
`TestExplainNamesDoctor`; the others are Unix tests (a mode or a link makes their fault) and skip there, as pass 1's do.
Red-first: the code for RG2, X10 and RG4's seam existed, so each test's red is its plant above; RG3's red is the
dropped-exemption plant, which is pass 1's behaviour.

**Green, final files.** Linux machine (`run-on-host --need linux --no-wsl --with-git`): `go test -count=1 ./internal/fsaccess/
./internal/auth/ ./llm/provider/ ./internal/cli/... ./internal/archtest/`, exit 0. Windows laptop (`--need windows --with-git`):
`./internal/fsaccess/ ./internal/auth/ ./internal/cli/`, exit 0. This macOS machine: `./internal/fsaccess ./internal/auth` and
the new tests in `llm/provider` and `internal/cli`, exit 0.

**Plants.** All 67 of pass 1 re-run unchanged with every anchor unique, plus 10 new: **77 plants, 77 caught.** The Linux
machine: `plants: 66 run, 66 caught, 0 not caught` (pass 1's 58 and 8 new). The Windows laptop: `plants: 10 run, 10 caught,
0 not caught` (pass 1's 9 and `RG4-runtime-goos-windows`). This macOS machine: `plants: 9 run, 9 caught, 0 not caught` (the
new Unix ones and the macOS-only `RG3-mac-drop-exemption`, which a Linux run cannot catch).

**Gates** (once each, final files). `scripts/go-precheck.sh` over the 27 Go files, on the Linux machine: exit 0, `27 file(s)
clean (gofmt, golangci-lint, govulncheck)`. golangci-lint and `go vet` over the four packages for darwin, linux and windows,
`CGO_ENABLED=0`, on the Linux machine: exit 0 each (six). `./internal/archtest/`: green in the Linux run. `check_test_isolation.py
--run` over the P1 and P2 tests and the seven new: exit 0, `files written above the temp roots: 0`, `entries left in the temp
roots: 0`. `make check-records` and `make markdownlint` on the scratch clone with the two records: both exit 0 (`rows=164 fail=0 skipped=16`; `0 issues in 0 files`).

**Not done.** X10t (`signinrun.go:138`), above, waits for the owner. A Windows case of RG2: a directory link there needs a
privilege, so the leg is Unix; RG1's Windows registration cases pin the same guard. RG3's data-volume rule is tested on macOS
and, through the seams, on Linux; no Windows case applies. P3 is not built.


### P3, pass 1 (2026-12-22)

**Base.** HEAD `2851de8` (P1 and P2, pushed). Every run used a scratch clone of it holding this pass's files only; the other
sessions' uncommitted files (0090's records, `docs/README.md`) and 0089 P5's `acpserver/**` and `subagent/**` were not touched
or run. Nothing staged or committed.

**Ruling recorded first (2026-12-22, owner, verbatim): "Fix in P3, os.SameFile (Recommended)".** P2 pass 2's delta check
found that on this macOS machine a system tree spelled in another case passed RG1's guard. MADR row RG5 (under "Rulings of
2026-12-22, P3 pass 1"), with dated notes on RG1 and RG3; P3 step 11 is its work, P3's first task.

**Step 0, re-ground.** Every line the MADR cites for P3's rows (F8 to F13, K2 to K7, L3, X11, RG1's `under`), read at
`2851de8` (a scratch script over the cited ranges, its output in the pass's scratch directory). The text of each is unchanged;
some moved with P2's edits: `internal/cli/line.go`'s history opener is now `:323-338` (F8 cites `:314-329`), the
`<state>/output` option `internal/cli/agent.go:464` (F13 cites `:448`), `config.go`'s read loop `:367-375`. None is a stop.

**What was built.**

* RG5 (`internal/fsaccess/explain.go`): on macOS `CheckRoleDir` also compares each tree with the resolved path by identity,
  `os.SameFile` on the path and each existing directory above it (`ancestorIs`), and finds the data volume the same way
  (`firmByIdentity`), so `/SYSTEM/Volumes/Data/<rest>` is `/<rest>`. The spelled compare stays.
* K2 (`internal/cli/editor/history.go`, `internal/cli/line.go`): `OpenHistory` and the save return D1's error naming
  `history`; the line session wraps its history (`reportingHistory`), reads `Err` after each `Add`, and reports a failed save
  through `reportFileFault`, once per path per run, log-only under ACP.
* K3, L3 (`session/jsonl/store.go`): listing and `find` read each directory with `os.ReadDir` (`match`, `entries`) and report
  one that cannot be listed through `Options.Report` (D1's text), which the CLI wires to `reportFileFault`; the others are still
  listed. `Open`, `Read`, `create` and the append return D1's error naming the file, the directory or the lock; a lock is never
  deleted.
* K4 (`internal/cli/choice.go`, `models.go`): `readKept` and `writeKept` report a file fault, the directory's included, through
  `reportCatalogFault`, which lets one through per run; `writePrivate` returns D1's error naming its file.
* K5, K5g (`internal/config/resolve.go`, `edit.go`, `update.go`, `internal/cli/settings.go`, `modelsjson.go`,
  `permission/store.go`, `trust.go`, `mcpclient/config.go`, `file.go`): the settings diagnostic, `config set`'s lock, read,
  write and directory, the template's warning, the seed's log record, `permissions.json`'s, `trust.json`'s and `mcp.json`'s
  reads, locks and writes, and `models.json`'s read (its warning, so `auth status` and `--json` too) carry D1's text.
  Completion stays silent.
* K6 (`internal/cli/choice.go`, `refusal.go`, `observation.go`, `editor/external.go`, `internal/logging/rolling.go`,
  `tool/builtin/output.go`, `builtin.go`, `shell.go`, `internal/cli/agent.go`, `internal/appdirs/ensure_unix.go`,
  `ensure_windows.go`, `security_windows.go`): the recent models', reasoning refusals' and output caps' reads and writes, the
  `/edit` temporary file, the log file's open (the "no log file" warning), `<state>/output` (the model told D1's text, and
  `ReportOutput` warned once), and `EnsurePrivateDir`'s create, chmod and owner refusal carry D1's text. A file fault is warned
  once per path per run through `reportFileFault` (`warnFile`); a file that does not parse is warned as before.
* K7a, K7b (`prompt/context.go`): the config directory's context candidates (a `stat` seam beside `readFile`) and its
  `SYSTEM.md` and `APPEND_SYSTEM.md` give one diagnostic each with D1's text for an error other than not-exist; the project's
  keep today's.
* K7c, K7d, package side (`skill/skill.go`, `prompt/template.go`): `skill.Source.Config` and `prompt.TemplateDir.Config`
  (`LoadTemplateDirs`; `LoadTemplates` is it over unmarked directories) mark the config directory's source, whose directory,
  ignore files, entries and files give one diagnostic each with D1's text; other sources keep today's. Each walker lists its
  directory before reading the ignore files in it, so an unreadable directory is one diagnostic.
* Step 10: `TestSeedModelsJSONFails_0079` and `TestSeedModelsJSONQuiet_0079/readonly_existing_install` expect
  `cannot create <path>: ` (D1's text); `TestSeedModelsJSONTempLeft_0079` is unchanged (D1's text does not reach the leftover
  record). Also changed: `choice_test.go`'s five calls take the new report argument (`nil`); `TestProcessSettingsReachTools`
  asserts `ReportOutput` is set and clears it before its compare (a func compares only with nil); `prompt/context_test.go`'s
  two `fromDir` calls take `false`.

**Choices inside the rows, recorded for review.**

* `fsaccess.SetForeignOwner` (`testhook.go`), a test hook like `fsx.SetRemoveTemp`: the owner cases of K2d, K3e and K5d live
  in other packages, which cannot make a file another account owns.
* `fsaccess.ExplainOS`: D1 for an `*fs.PathError` or `*os.LinkError` only, so a lock another gobble holds, or a cancelled wait,
  keeps its text (L2).
* `EnsurePrivateDir`'s owner refusal wraps `fs.ErrPermission`, so D1 classifies it as an owner cause; its action word is
  `write`.
* `mcpclient.Load` explains its read for every caller: each loads gobble's own `mcp.json` (`mcpConfigPath`).
* Under `gobble acp` the tools get no `OutputDir`, so `<state>/output` is not used there and `ReportOutput` is nil
  (`TestProcessSettingsReachTools` shows it); X11 holds for every site that warns.
* The Windows rows K3f and K5e run in `internal/fsaccess`'s external test package, which reaches `session/jsonl`, `config`
  and `permission`; `export_windows_test.go` exports the EV1 harness to it, and `TestMain`'s EV1a check covers it.

**Scope note (2026-12-22), ratified: see the deviation entry below.** Files the rows cite but the PLAN's Scope does not name, edited here:
`internal/cli/agent.go`, `sessions.go`, `models.go`, `refusal.go`, `observation.go`, `editor/external.go`,
`permission/store.go`, `trust.go`, `mcpclient/config.go`, `file.go`, `internal/config/update.go`, `tool/builtin/output.go`,
`builtin.go`, `shell.go`, and `internal/appdirs/ensure_unix.go`, `ensure_windows.go`, `security_windows.go` (Scope names them
for P4; P3 step 6 names `EnsurePrivateDir`'s refusal); new: `internal/fsaccess/testhook.go`; tests beside each. No other
record's file was touched.

**Red, then green.** RG5's red is on P2's code: `TestCheckRoleDirMacCaseVariants` over `2851de8`'s `explain.go`, this macOS
machine, exit 1: `FAIL upper-library: CheckRoleDir(/LIBRARY/gobble-0092-absent) = <nil>, want it refused as inside the system
folder /Library`, the same for the other four, and `FAIL link-upper-private-etc:` (registered, and `run sudo chown -R <user>
'/PRIVATE/ETC'`). Every other new test's red is its plant below: each plant puts one site back as `2851de8` has it, so the
test is seen failing on a planted copy (Rules, "Red, then green"). K3f and K5e change no code (MADR: "none (unchanged code)");
their red is a planted input, their real-layout directory given 0.13.0's private DACL.

| Row | Test |
| --- | --- |
| RG5 | `TestCheckRoleDirMacCaseVariants` (macOS) |
| K2b, K2d | `TestHistoryOpenDeniedWarnsWithFix` |
| K2c, K2c-r | `TestHistorySaveFailureReported` |
| K3b, K3b-r | `TestListReportsUnreadableSessionDir` |
| K3c, K3e | `TestOpenDeniedNamesPathAndFix` |
| K3d | `TestCreateDeniedNamesPathAndFix` |
| K3f | `TestSessionUsableAfterElevatedCreate` (Windows) |
| K4b, K4b-r | `TestKeptListingDeniedReported` |
| K4c, K4c-r | `TestKeptListingWriteDeniedReported` |
| K4d, K6c | `TestEnsurePrivateDirForeignOwnerFix` (Unix; ~~its Windows case is P4's~~ *2026-12-22, P3 pass 2: its Windows case is P3's, K4d-w and K6c-w, `TestEnsurePrivateDirForeignOwnerFixWindows`*) || K5b, K5d | `TestSettingsUnreadableDiagnosticFix`, `TestGlobalConfigFilesUnreadableFix` |
| K5c | `TestConfigSetDeniedNamesFix`, `TestSettingsTemplateWarningFix`, `TestModelsJSONSeedLogFix` |
| K5e | `TestConfigUsableAfterElevatedCreate` (Windows) |
| K5g | `TestModelsJSONUnreadableNamesFix`, `TestCompletionModelsJSONUnreadableQuiet`; `TestModelsJSONRefusesFIFO` (existing) green |
| K6b, K6b-r | `TestStateFileErrorsCarryFix` (in `internal/cli`, `internal/logging`, `tool/builtin`) |
| L3 | `TestLockDeniedNamesPathAndFix` |
| X11 | `TestACPWarningsLogOnly` |
| K7a, K7b | `TestConfigContextFileUnreadableFix`, `TestConfigSystemFilesUnreadableFix` (seams; every system) |
| K7c, K7d | `TestConfigSkillsUnreadableFix`, `TestConfigPromptsUnreadableFix` (Unix) |

Each Q4 test also asserts that a cause that is not a permission names no command: the file's place taken by a directory
(history, the kept listing), a store directory that is a file (sessions), a link loop (K7c, K7d's entries), an I/O error
through the seam (K7a).

**Green, final files.** This macOS machine, the changed packages (`go test -count=1` over `internal/fsaccess`, `appdirs`,
`internal/cli/...`, `session/...`, `internal/config`, `permission`, `mcpclient`, `internal/logging`, `tool/builtin`, `prompt`,
`skill`, `internal/filelock`, `internal/archtest`), exit 0. The Linux machine and the Windows laptop: CI's steps, below.
The Windows laptop, `go test -count=1 -v` of `TestSessionUsableAfterElevatedCreate` (K3f), `TestConfigUsableAfterElevatedCreate` (K5e) and `TestEV1ThreadsHaveNoPrivileges`, under EV1a, exit 0, all three PASS, none skipped: the session directory, `.jsonl` and lock, and `settings.yaml` with its lock, `permissions.json` and `models.json`, each made by EV1's simulated administrator and checked to be owned by Administrators first, were listed, opened, appended, locked, rewritten and created beside by the harness token.

**Plants** (go-shared `plant.py`, byte-identical to the copy P1 and P2 used; each scoped to its row's test, each `want` the
test's own failure text; the plants files in the pass's scratch directory). The Linux machine: `plants: 55 run, 52 caught, 3
not caught` on the first run. The three not caught (`K5b-settings-site`, `K5b-mcp-site`, `K5g-config-validate-site`) did not
build: each removed the file's only use of `fsaccess`, an unused import; each now keeps a use, and on this macOS machine each
was caught (`FAIL diagnostic:`, `FAIL mcp.json:`, `FAIL config-validate:`). After the lint fix below, the plants whose anchors
it touched were re-run there and caught (`K5c-lock-site`, `K5c-template-lock-site`, `K3b-silent-skip`, `K5c-write-site`). This
macOS machine, the macOS-only plants: `plants: 2 run, 2 caught` (RG5 back to the Windows-only fold, `FAIL upper-library:`;
the data volume by spelling alone, `FAIL upper-data-volume-library:`). The Windows laptop: `plants: 4 run, 4 caught` (K7a's
three, K7b's one, through the seams), and the two planted inputs `plants: 2 run, 2 caught` (the real layout's data and config directories given 0.13.0's private DACL: `FAIL K3f: reported cannot list <data>…`, `FAIL K5e: config set: cannot lock <config>…`). In all 63 plants, 63 caught (55 Unix, 2 macOS-only, 4 Windows seams, 2 Windows inputs), three after the corrected rebuild.

**Gates (CI's steps, `.github/workflows/ci.yml` and `docs.yml`),** spread over the hosts, never all on one:

* The Linux machine: `go test -count=1 ./...` exit 0; `go -C acpext test -count=1 ./...` exit 0; `make archtest` exit 0;
  `go mod tidy -diff` and `go -C acpext mod tidy -diff` exit 0, no diff (`go.mod` and `go.sum` unchanged);
  `make check-test-isolation` exit 0 (`files written above the temp roots: 0`, `entries left in the temp roots: 0`); `make check-records` and `make markdownlint` exit 0; `make preflight` first exit 2, five lint findings in this pass's code (three
  `errorlint` on `explained != err`, now `isExplained`; `gosec` G703 on `isDirEntry`'s `os.Stat`, now a reasoned
  `nolint`; `revive` confusing-naming of `list` beside `List`, now `entries`), then on the final files, with `go test` of the three packages the fix touched, exit 0 (`0 issues` for both modules, check-records `rows=164 fail=0 skipped=16`, markdownlint `0 issues`).
* The Windows laptop: `go test -count=1 ./...` exit 0; `go -C acpext test -count=1 ./...` exit 0; `make archtest` exit 0;
  `make preflight` first exit 2 (the same five findings), then, on the final files, exit 0 (`0 issues` for both modules,
  check-records `rows=164 fail=0 skipped=16`, markdownlint `0 issues`).
* This macOS machine: `make race` exit 0 (both modules); `golangci-lint run` over the changed packages, `0 issues`;
  `go build` for darwin, and with `CGO_ENABLED=0` for linux and windows, exit 0; `GOOS=windows go vet ./internal/fsaccess/`
  exit 0; `make check-records` and `make markdownlint` on the records with this entry, exit 0 each.
* Not run: the Linux `make race` (the coordinator's pre-push run), `actionlint` (no workflow changed).

**Not done.**

* ~~K7c and K7d are built in `skill` and `prompt` but not wired: `acpserver/sysprompt.go` must mark the config directory's
  source (`Config: true`) and call `LoadTemplateDirs`. That file is 0089 P5's now (PLAN P3 step 9: wait). The patch is in the
  pass's scratch directory (`k7cd-sysprompt-wiring.patch`); until it lands, a refused config `skills/` or `prompts/` file is
  silent as at `2851de8`.~~ *(2026-12-22: wired by the owner's ruling, "P3 pass 1, the owner's rulings" below.)*
* *(2026-12-22: amended in the MADR, below.)* K7c's "`Expand`'s read (`:267`) keeps its error, with D1's text" has nothing to carry: `skill.Expand` returns `(text, false)`
  and drops the error, so no surface shows it. Left unchanged; put to the owner.
* The Linux `-race` run is the coordinator's pre-push run; `make race` ran on this macOS machine.
* `docs/README.md` needs no change: the pair's rows and status at HEAD are still true.


### P3, pass 1: the owner's rulings and the follow-up (2026-12-22)

**The owner's rulings on pass 1's three questions, verbatim, 2026-12-22.**

* K7c and K7d's wiring: "Land with 0092 P3 now (Recommended)". `acpserver/sysprompt.go` joins P3's files (Scope, dated
  note). 0089 P5, not yet built, builds on top of it; its records-only pass notes the patch.
* **Deviation, ratified 2026-12-22.** The owner, verbatim: "Ratify, then review (Recommended)". The 17 files pass 1's scope
  note lists (`internal/cli/agent.go`, `sessions.go`, `models.go`, `refusal.go`, `observation.go`, `editor/external.go`,
  `permission/store.go`, `trust.go`, `mcpclient/config.go`, `file.go`, `internal/config/update.go`, `tool/builtin/output.go`,
  `builtin.go`, `shell.go`, `internal/appdirs/ensure_unix.go`, `ensure_windows.go`, `security_windows.go`) and the new
  test-only hook `internal/fsaccess/testhook.go` (`SetForeignOwner`) join P3's files, with the tests beside each. The
  coordinator runs P3's full code review next.
* K7c's `Expand` read: "Amend the row (Recommended)". MADR K7c carries a dated note: `skill.Expand` discards its read's error by
  design (`skill/skill.go:267` at `2851de8`), so "keeps its error" does not apply to that read.

**The wiring built.** `acpserver/sysprompt.go`, as pass 1's patch gave it: the config directory's skills source is
`skill.Source{…, Config: true}`, and `templates` loads through `sysprompt.LoadTemplateDirs` with the config directory's
prompts marked `Config: true`; the project's are unmarked (N2). The session's existing `note` shows each diagnostic once
(log-only under ACP, X11). Test, `TestConfigSkillsAndPromptsNoted` (`acpserver`, Unix): a config `skills/bad/SKILL.md` and a
config `prompts/bad.md`, each mode 000; after one prompt the log holds a note for each with D1's text, `cannot read <path>:
access denied`, and `gobble doctor permissions --fix`. Red is its plants: each mark dropped (pass 1's behaviour, as at
`2851de8`).

**Plants** (the Linux machine, `run-on-host --need linux --no-wsl --with-git`): `plants: 12 run, 12 caught, 0 not caught`:
the two wiring plants (`K7c-wiring-unmarked`, `FAIL skills:`; `K7d-wiring-unmarked`, `FAIL prompts:`) and pass 1's ten K7c and
K7d package plants again. In all for P3, 65 plants, 65 caught.

**Gates.** The Linux machine: `go test -count=1 ./acpserver/ ./skill/ ./prompt/`, exit 0. This macOS machine:
`golangci-lint run ./acpserver/` for darwin, and with `CGO_ENABLED=0` for `GOOS=linux` and `GOOS=windows`, `0 issues` each;
`go vet ./acpserver/` for the three, exit 0 each; `make check-records` and `make markdownlint` on a scratch copy holding
these records, exit 0 each.

### P3, pass 2 (2026-12-22)

**Deviation, 2026-12-22 (dated entry).** P3's full code review returned FIX REQUIRED. Found: (1) a scratch plants file,
`p3-plants-k7.json`, at the repository's top, on pass 1's staging list; (2) the Windows owner refusal and the DACL-failure
message (`internal/appdirs/security_windows.go`, both rewritten through `fsaccess.Explain` in pass 1) had no test and no
plant, the PLAN placing that case in P4 (step 7's table, "its Windows case is P4's"); (3a) `mcpclient/config.go`'s error
printed the path twice, D1's text already starting `cannot read <path>:`; (3b) the test hook `SetForeignOwner` was exported
from a production file, with no build tag and an unguarded swap; (4) two behaviour changes of P3's code that no row decided.
Decided: (1) no ruling, the file moved out of the tree; (2) the owner, verbatim, "Add the Windows leg now (Recommended)";
(3) the owner, verbatim, "Fix both in pass 2 (Recommended)"; (4) rows, no ruling, recorded as built. MADR "Rulings of
2026-12-22, P3 pass 2" carries the rows K4d-w, K6c-w, K6b-w, K5b-p, TH1, K3b-g, K6b-f, K6b-d; P3 step 12 carries the work;
step 7's table has the ~~struck~~ Windows case moved. Files added to P3's scope: `internal/fsaccess/privatedir_windows_test.go`,
`export_windows_test.go` (a `SetSecurity` export), `fsaccesstest/` and `internal/seam/` (new, `internal/fsaccess`),
`internal/archtest/check.go`, `check_test.go`, `doc.go` (rule 14), `mcpclient/fileaccess_0092_test.go`,
`session/jsonl/literal_0092_test.go`, `tool/builtin/spillfirst_0092_test.go`. `internal/fsaccess/testhook.go`, which pass 1's
scope note named as new, is deleted.

**Base.** HEAD `2851de8` and pass 1's uncommitted files in the shared tree; every run used a scratch clone of the tree's
files (`git clone --shared`, then the tree laid over it); the other sessions' uncommitted records were not touched. Nothing
staged or committed.

**What was done.**

1. *The stray file.* `p3-plants-k7.json` moved out of the repository's top to the pass's evidence directory and off the
   staging list. The copy script (`copy_to_tree.py`, scratch) now skips any untracked file at the clone's top and any
   `p*-plants-*.json`, so a plants file cannot reach the tree again; this pass's runs sync the tree to the clone one way, and
   nothing is copied back.
2. *The Windows leg (K4d-w, K6c-w, K6b-w).* `privatedir_windows_test.go`, in `internal/fsaccess`'s external test package (it
   reaches `appdirs`, and has EV1's harness): `TestEnsurePrivateDirForeignOwnerFixWindows` makes the directory as EV1's
   simulated administrator, so Administrators owns it on every host, the CI runner's included, and asserts, under the
   unprivileged harness token, `cannot write <dir>: owned by …Administrators, not by you; run "gobble doctor permissions
   --fix" from an administrator terminal …`, no `not owned by current user`, and the owner unchanged (a refusal, never a
   repair). `TestEnsurePrivateDirDACLFailureFix` makes the user's own directory with an OWNER RIGHTS entry granting read alone
   (`SetSecurity`, owner and DACL in one call, so it holds on a host whose files default to Administrators), which takes
   away the owner's implicit right to change the DACL, and asserts the error is exactly `cannot write <dir>: access denied;
   run "gobble doctor permissions --fix"`. Both PASS natively on the Windows laptop, none skipped, under EV1a (no privilege
   enabled).
3. *`mcp.json`'s doubled path (K5b-p).* Red on pass 1's code: `TestLoadUnreadableNamesPathOnce`, this macOS machine, exit 1:
   `FAIL once: the path appears 2 times in "<path>: cannot read <path>: access denied; …"`. `mcpclient.Load` now returns
   D1's text alone; green.
4. *The hook (TH1).* `fsaccess.SetForeignOwner` and `testhook.go` are gone. `internal/fsaccess/fsaccesstest.SetForeignOwner`
   sets the owner in `internal/fsaccess/internal/seam`, which only `fsaccess` and `fsaccesstest` can import; the seam holds it
   under an `RWMutex`, a restore puts back what was set before, and `fsaccess`'s `lookup` reads the seam, then the real owner
   lookup. The two callers (`internal/cli/fileaccess_p3_0092_test.go`, `session/jsonl/fileaccess_0092_test.go`) import it. The
   `fsaccess` package's own tests still replace `inspect` directly, as before: they are in the package and run one at a time.
   Archtest rule 14: no non-test code imports `fsaccesstest`; `TestImportRules` has the cases (a production package, `fsaccess`
   itself, a test importing it, the real graph).
5. *The two rows nobody decided (K3b-g, K6b-f).* The session store's `match` reads directories (`os.ReadDir`,
   `filepath.Match`) where `filepath.Glob` read the store's own path as a pattern, so a store directory holding `[`, `*` or
   `?` is now listed and found; `TestStoreDirWithPatternCharactersListedLiterally`, nested and flat. `spill` keeps the first
   error, which is what its field said; `TestSpillKeepsFirstError`.
6. *The review's question, K6b-d: can `spill.fail` deadlock by calling `report` with `s.mu` held? No.* `fail` runs only under
   `s.mu` (`save`, `open`, `close`, each called from `Write` or `close`, which lock it). `report` is `Agent.reportFileFault`
   (`internal/cli/credentials.go`): `fsaccess.Reporter.Report` takes the reporter's own mutex for its `seen` map and releases
   it before it calls the sink (`report.go`, `r.mu.Unlock()` then `r.sink(err)`); the sink is `runEnv.warnf`, which logs
   through `slog` (ACP) or writes one line to stderr through `Output.diag`, which takes no lock. None of them calls a method
   of the spill that takes `s.mu` (`Write` and `close` do; `lines`, `outputResult`'s reader, takes none, and runs after the
   command ended). So the lock order is `spill.mu` then `Reporter.mu` released, then the sink's own, and no path takes them in
   the other order: no cycle. A sink that blocks (a stuck stderr) would hold `s.mu` and so stall the command's output writer:
   back-pressure, not a deadlock, and at most once per spill, as only the first error is reported. Evidence beyond the read:
   `go test -race -count=50` of `TestStateFileErrorsCarryFix` and `TestSpillKeepsFirstError` with `GOMAXPROCS=2` on this macOS
   machine, exit 0, no race and no hang. Not a stop.

**Red, then green.** The two mcpclient and Windows-leg tests are red on pass 1's code through their plants (below); K5b-p's red
was seen directly on pass 1's code, above. Each new test is seen failing on a planted copy, a scratch clone of the tree.

**Plants** (go-shared `plant.py`, the copy P1 to P3 used; files in the pass's evidence directory). The Linux machine
(`run-on-host --need linux --no-wsl --race --with-git`): `plants: 7 run, 7 caught, 0 not caught`: `K5b-p-path-twice`
(`FAIL once: the path appears 2 times`), `TH1-lookup-ignores-seam` (`FAIL set:`), `TH1-seam-read-unlocked` and
`TH1-seam-restore-unlocked` (`WARNING: DATA RACE`, under `-race`), `TH1-production-import` (`rule 14: …/internal/fsaccess
imports …/fsaccesstest`), `K3b-g-glob` (`FAIL list: 0 sessions listed in "…/sessions[1]", want 1`), `K6b-f-last-error`
(`FAIL keep: the spill's error is second, want the first`). The Windows laptop (`--need windows`): `plants: 2 run, 2 caught,
0 not caught`: `K4d-w-no-explain` (`FAIL foreign-owner: EnsurePrivateDir(…) = "appdirs: …`) and `K6b-w-no-explain` (`FAIL dacl:
… = "appdirs: set private DACL on …`). In all for P3, 74 plants, 74 caught (65, and these 9).

**Gates (CI's steps, `.github/workflows/ci.yml` and `docs.yml`), final files, each host given the steps it runs.** The Windows
laptop, natively: the five Windows tests (`TestEnsurePrivateDirForeignOwnerFixWindows`, `TestEnsurePrivateDirDACLFailureFix`,
`TestSessionUsableAfterElevatedCreate`, `TestConfigUsableAfterElevatedCreate`, `TestEV1ThreadsHaveNoPrivileges`) all PASS,
none skipped; `go test -count=1 ./...` exit 0; `go -C acpext test -count=1 ./...` exit 0; `make archtest` exit 0; `make
preflight` exit 0 (`0 issues` for both modules, check-records `rows=164 fail=0 skipped=16`). The Linux machine: `go test
-count=1 ./...` exit 0; `go -C acpext test -count=1 ./...` exit 0; `make archtest` exit 0; `go mod tidy -diff` and `go -C
acpext mod tidy -diff` exit 0, no diff; `make check-test-isolation` exit 0; `make preflight` exit 0 (`0 issues` both
modules, `No vulnerabilities found`, check-records `rows=164 fail=0 skipped=16`); `make check-records` exit 0; `make
markdownlint` exit 0 (`0 issues`). This macOS machine: `make race` exit 0 (both modules);
`golangci-lint run` over the changed packages for darwin, linux and windows, `0 issues` each (the first run, `errorlint` on
`TestSpillKeepsFirstError`'s `!=`, is fixed: `errors.Is`); `GOOS=windows go vet` of `internal/fsaccess`, `internal/appdirs`
and `mcpclient`, exit 0; `go test -race -count=50` with `GOMAXPROCS=2` of `TestSetForeignOwnerRestores` and
`TestSetForeignOwnerConcurrent` (the new goroutine test) and of `TestStateFileErrorsCarryFix` with `TestSpillKeepsFirstError`,
exit 0. **A first `make preflight` run, on each of the two hosts, exit 2, was the shared tree's `docs/README.md` and other
sessions' records at that moment** (`check-records`: `0091-*` and `0092-*` not indexed, readme and record statuses
differing, the README being another session's uncommitted edit): the steps' own files were clean. They were run again in the
scratch clone with every other session's record put back to HEAD and this pass's 0092 pair kept, the result above. Not run:
`actionlint` and `shellcheck` (no workflow or shell file changed), the Linux `make race` (the coordinator's pre-push run),
`govulncheck` beyond preflight's.

**Not done.** Nothing in the review's list. The `fsaccess` package's own tests still replace the `inspect` seam without a
lock (in-package, one test at a time, not the hook the review named). The `Reporter`-with-a-blocking-sink case (a stuck
stderr) is not tested: it is back-pressure, K6b-d.
