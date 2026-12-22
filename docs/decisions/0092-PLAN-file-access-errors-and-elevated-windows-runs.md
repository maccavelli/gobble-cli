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
* Tests beside each; a Windows-only test helper for a filtered token (P0 proves it).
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

Exit: as every phase.

### P3: the other files (rows K2 to K6, L1 to L3; *2026-12-22:* K2c-r, K3b-r, K4b-r, K4c-r, K6b-r)

*(2026-12-22, Q4 ruling.)* "Per Q4" below means one warning per path per run on the terminal, naming the path and
`gobble doctor permissions` (MADR K2c-r); under ACP, the log file only (X11). Each Q4 test asserts the path and the command.
*(Review 2: the command only for a permission or ownership cause; each Q4 test also asserts that a non-permission cause,
disk full, names no command, MADR X7.)*

1. History: the warning carries D1's text; the line session reads `Err` after each `Add` and reports per Q4.
2. Sessions: list with `os.ReadDir` and report unreadable directories per Q4; `Open`, `Read`, `create` errors through D1.
3. Catalog: `readKept` and `writeKept` report per Q4 (once per run for the directory).
4. Global config (K5): `settings.yaml`'s diagnostic and template warning, `config set`, `permissions.json`, `trust.json`,
   `mcp.json`, the `models.json` seed's log record, and their locks, through D1.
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

Exit: as every phase.

### P4: elevated Windows runs through the SDK's package (Q1; rows K1e-r, K2e-r, K3f-r, K4e-r, K6d-r, K6s, E1-r, L4-r, U2-r, U2b-r, PV1, UX1, RB1, DEP1 to DEP4, S1 to S15)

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
   3. Re-ground `go.mod`'s go-llmprovider-sdk line. Another record's uncommitted change to it is a wait (DEP3). Raise it to the
      tag (`go get github.com/maccavelli/go-llmprovider-sdk@<tag>`, then `go mod tidy`); write the version into MADR DEP1,
      dated. `go mod graph` before and after shows no new module (S14). *(Review 2, DEP4:)* diff `go list -m all` between
      a clone at the base and the raised tree, record the `go` directive before and after, and read the SDK's changes
      from v1.35.2 to the tag; list each raised shared module and each behaviour change outside the export; one that
      changes gobble's behaviour or its tests is a stop.
   4. `go build ./...`, `GOOS=windows go build ./...` and `go vet ./...` pass on this macOS machine before the first edit
      below.
1. `internal/appdirs`: `EnsurePrivateDir` on Windows calls the SDK's directory function after `absClean`, in place of
   `os.MkdirAll` and `checkPrivateDir`; its errors go through D1. On Unix it calls the SDK's directory function ~~when S10 holds
   at the tag (DEP2 otherwise)~~ too, and `ensure_unix.go`'s checks go (MADR D3, review 2; S10 unmet is a DEP2 stop). `privateDACL`, `privateACL`, `applyPrivateDACL`, `isPrivateDACL` and `SecurePrivateFile` are
   removed; `FileIsOwnerOnly` and `noForeignTrustee` stay (MADR D3). The one list of directories gobble keeps private is added
   here (MADR D6, DR4), and `EnsurePrivateDir`'s callers (`rolling.go:57`, `line.go:318`, `choice.go:210`, `:308`,
   `modeldata.go:155`) are checked against it.
2. `internal/auth`: `writeTemp` calls the SDK's file function (K1e-r, K6s); `secure_windows.go` and `secure_other.go` go if
   nothing else calls `securePrivate`. D5's check uses the same function.
3. `internal/fsaccess`: the Windows owner lookup moves onto the SDK's inspection (S7).
4. Upgrade: a private directory holding 0.13.0's DACL is rewritten once by the SDK's function (U2-r); a child it cannot
   rewrite is reported once with D1's text naming the doctor command, as P0 probe 3.7 and the SDK's S6 behaviour show it
   (U2b-r).
5. Tests, on a Windows host through `run-on-host --need windows`, in the real layout (Rules), each red first on the P0
   harness or a planted copy: `TestAuthUnreadableAfterElevatedCreate` (K1e-r; red today, the owner's first report),
   `TestHistoryAfterElevatedCreate` (K2e-r; the second report), `TestSessionUnderGobbleHomeAfterElevatedCreate` (K3f-r),
   `TestCatalogAfterElevatedCreate` (K4e-r), `TestStateFilesAfterElevatedCreate` (K6d-r), `TestElevatedFreshHome` (E1-r, S2),
   `TestConcurrentElevatedAndFilteredWriters` (L4-r, S11; `-count=50`, `GOMAXPROCS=2`, with `-race` where P0 probe 3.8 found
   it runs), `TestUpgradeRewritesOwnerRightsDACL` (U2-r, S5), `TestUpgradeRewriteChildDenied` (U2b-r, S6),
   `TestPrivateStaysPrivate` (PV1: ~~exactly the user's entry~~ exactly the user's and the `SYSTEM` entries), ~~`TestRollbackRewritesToOwnerRightsUsable`~~
   `TestRollbackRelocksAdminOwnedChildren` (RB1, restated in review 2), `TestSDKAccessDeniedReachesExplain` (S9, review 2),
   `TestEnsurePrivateDirForeignOwnerFix` (S3, its Windows case), `TestEnsurePrivateDirRejectsReparsePoint` (S4). On this
   macOS machine and the Linux machine: `TestEnsurePrivateDirRepairsMode` and `TestEnsurePrivateDirRejectsSymlink` (S10, S4, UX1;
   existing) still pass.
6. Plants (MADR rows): `writeTemp` writes 0.13.0's DACL, its SDDL inlined in the scratch copy, since package `auth` cannot
   reach an `appdirs` test constant (K1e-r; review 2); `EnsurePrivateDir` writes it (K2e-r to K6d-r, L4-r); the SDK call
   replaced by `os.MkdirAll` and 0.13.0's owner-equals-user check (E1-r); a child's failure treated as the directory's
   (U2b-r); ~~the test copy's `SYSTEM` entry added (PV1)~~ the test copy's `SYSTEM` entry removed, and a third principal added
   (PV1, 2026-12-22); on Unix the SDK call replaced by a clear of `0o022` only (UX1); `Explain` skipped on the SDK's error (S9). ~~0.13.0's DACL treated as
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

### P5: `gobble doctor permissions [--fix]` (Q2; rows U3-r, DR1 to DR20)

*(2026-12-22, new phase for the Q2 ruling "doctor --fix command". Behind the dependency gate: it uses the SDK's inspection and
repair, S7 and S8, and starts after P4.)*

1. `internal/cli/doctor.go`: `DoctorCmd` with one subcommand, `permissions`, and its `--fix` flag; registered in `root.go`.
   No positional argument (DR2). The walk runs on the calling goroutine, so a test's impersonation on a locked OS thread
   covers it (DR5). *(Review 2, DR18:)* `internal/cli/main.go`: `doctor permissions` joins `logFree` and `migrateAuth`'s
   skip, opens no log file and starts no listing.
2. The scan (DR1, DR3, DR8, DR9): resolve the role directories with `appdirs.System`, deduplicate, apply DR2's refusal, then
   walk each without following links, checking each entry with the SDK's inspection (S7) and the private list (P4 step 1).
3. The repair (DR4 to DR7, DR9, DR10): per entry, the SDK's repair (S8) or, on Unix, `os.Chmod` on the user's own entries;
   never `chown`, never a delete, rename or content write; stop between entries on cancel.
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
   `TestDoctorNoticeForUsableAdminOwned` (DR19), `TestDoctorRefusesOtherAccountsRoleDir` (DR20). The Windows cases run through
   `run-on-host --need windows`; nothing touches any account's gobble directories (DR14; `make check-test-isolation`).
7. Plants, one per DR row as the MADR's table gives it.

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

Nothing run yet.

### Approval (2026-12-22)

The owner approved this PLAN on 2026-12-22, quoted: "Accept; build P0-P3 now (Recommended)". P0 to P3 are approved to build now. P4 and P5 wait for the go-llmprovider-sdk tag (dependency gate).
