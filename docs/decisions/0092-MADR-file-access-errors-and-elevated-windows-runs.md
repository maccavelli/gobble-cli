---
status: accepted
date: 2026-12-22
decision-makers: repository owner
consulted: "gobble-cli at `ef38033`, read-only; go-llmprovider-sdk v1.35.2 from the module cache, read-only; the coordinator's read-only evidence from the Windows laptop (gobble.log copy, owner and DACL probes) and its owner-approved ownership repair there, 2026-12-22; a read-only missing-case review of this draft, 2026-12-22; the owner's rulings on Q1 to Q4, 2026-12-22; a read-only delta review of the rulings' rows, 2026-12-22"
informed: "the coordinator; go-llmprovider-sdk (the SDK requirements S1 to S15, for its own record)"
---
<!-- markdownlint-disable MD013 MD024 MD033 MD036 MD060 -->

# Name the file and the fix when gobble cannot use its own files, and keep elevated Windows runs from locking the user out

Associated PLAN: [0092-PLAN-file-access-errors-and-elevated-windows-runs.md](0092-PLAN-file-access-errors-and-elevated-windows-runs.md)

*(2026-12-22, first draft. `python3 scripts/check_records.py --next` printed `0092`; `0090` is another session's untracked
pair, which the tool counts. The owner's ruling on the scope, quoted: "Draft MADR/PLAN (Recommended)". Four rows are open, on
Q1 to Q4. This record stays `proposed` until the owner rules them and accepts it.)*

*(2026-12-22, after the read-only missing-case review: FIX REQUIRED, 1 blocker, 10 should-fix, 6 nits, all folded in. F4 and
F13 are corrected (four files, not one, are secured explicitly); F18 to F20 are added; D1 and D5 are restated; rows K1g, K3h,
K5 (widened), K6s, K6f, A1, E1, U2b, X2b, X10 and X11 are added; Q1 option 1 no longer makes sessions or the config directory
private; the PLAN's test layout, probes and plants are corrected. No new open question.)*

*(2026-12-22, the owner's rulings on Q1 to Q4, folded in. Q1: the owner asked "why can't we adopt the sdk functionality to
resolve this instead of duplicating it?", then chose "SDK exports it, gobble adopts (Recommended)". Q2: "doctor --fix
command". Q3: "Open, one clear error (Recommended)". Q4: "One warning per path per run (Recommended)". Each is recorded as
dated decided rows under "Rulings of 2026-12-22" that close the open rows they answer; the open rows are struck through, not
deleted. New: D3 restated, D6 (`gobble doctor permissions`), D7 (the SDK dependency); rows DEP1 to DEP3, S1 to S14 (what gobble
needs from the SDK's export; the SDK's own record decides its API), DR1 to DR17, X12, PV1 and RB1. No row is open. The record
stays `proposed` until the owner accepts it.)*

*(2026-12-22, review 2: a read-only delta review of the rulings' rows found 3 blockers, 9 should-fix and 7 nits, all folded
in. Blockers: the doctor's start-up migrated `auth.json` and opened the log before the command ran (new DR18); DR3 and DR4
disagreed on K6s's files (DR4 now repairs them to the file form); RB1 claimed a rollback leaves nothing unreadable, which is
false for Administrators-owned children (restated). Also: the doctor command is named only for a permission or ownership
cause, and a parsed-but-corrupt `auth.json` is K1h; DR2's guard is widened; plants that live in the SDK are marked so; D3
decides Unix; S9 gains a test; DR19 (usable Administrators-owned entries are notices), DR20 (another account's directories,
an account that cannot run as administrator) and DEP4 (what else the tag changes) are added; S7, S8 and S13 are sharpened.
No row is open.)*

*(2026-12-22, the owner's four rulings on the drafter's calls, folded in. PV1, quoted: "Keep SYSTEM (Recommended)": private
folders and `auth.json`, `clients.json`, `host-id` and the backups keep a full-access `NT AUTHORITY\SYSTEM` entry beside the
user's; PV1 is restated and S15 is added, which the SDK's record decides and step 0 checks against the tag like S1 to S14; a
tag that does not meet it is a stop, never gobble appending the entry itself. Unix, quoted: "Move Unix too (Recommended)":
new row UX1; a tag that only clears group and other write is a stop. DR19, quoted: "Notice only (Recommended)": restated.
RB1, quoted: "Accept; doctor fixes it (Recommended)": restated. Two PLAN tests that mapped to no row are mapped: X13 is new, and
`TestSignInCheckLeavesAbsentAuthAbsent` joins K1a. No row is open. The record stays `proposed` until the owner accepts it.)*

*(2026-12-22, P0 pass 2: the owner's two rulings on pass 1's stops, folded in as decided rows under "Rulings of 2026-12-22,
P0 pass 2". Stop 1, quoted: "Simulate in the probe (Recommended)": row EV1; F21 records why (a key-based OpenSSH session's
elevated token has the user as its default owner). Stop 2, quoted: "Rows for all five": rows K5g (`models.json` reads) and K7a
to K7d (the `<config>` context file, `SYSTEM.md` and `APPEND_SYSTEM.md`, `skills/`, `prompts/`). Pass 2's probes, under EV1,
confirm K3f and K5e (probe 3.6) and add F22 (writing an owner turns an inherited `OWNER RIGHTS` entry inherit-only) and F23
(a directory's DACL write silently skips children the caller cannot rewrite). F22 and F23 together leave a case DR4 and S8
do not decide; it is put to the owner in the PLAN's execution record, "P0, pass 2", and P5 does not start before it is
ruled.)*

*(2026-12-22, after P0 pass 2: the owner's ruling on its stop, and go-llmprovider-sdk's
`0103-MADR-export-the-owner-permission-package.md` (an uncommitted draft) reconciled, under "Rulings of 2026-12-22, after
P0 pass 2". The stop, quoted: "Always rewrite the dir's DACL (Recommended)": row DR21; DR4 and S8 point to it, and DR21 is the
answer the SDK record's Q7 (its row W8h) waits for. The SDK record's list "What gobble 0092 must change": S6 and U2b-r, the
SDK reports no skipped child (its W6, Q2 "Leave to gobble"), so gobble finds one with `Inspect`, row U2b-w; the repair order
(its W8h, `Repair(FormNone)`), DR21; E1-r and S3, an Administrators-owned directory under a linked parent is refused (its
W4c, Q5), rows E1-l and DR22; DEP4, the token store's **Changed** entry (its D7, Q4), row DEP5. The SDK owner's Q6 ruling,
quoted: "Refuse hard links; accept lock risk": row DR23, and N3 for the lock half, which gobble never reaches. D7 and DEP1
note the expected version. No row is open.)*

*(2026-12-22, P1 pass 3: the owner's rulings on P1 pass 2's stop and on P1's review, under "Rulings of 2026-12-22, P1 pass
2". "Disable all privileges (Recommended)": row EV1a, and F22 corrected (P1 pass 2's re-check with every privilege disabled:
case i6 no longer holds). "Folder first, then owners (Recommended)": DR21, S8 and the note for SDK 0103's Q7 amended; the
directory's DACL is re-applied first. "Fixture enables only SeRestore (Recommended)": row EV1b, S3 and DR6 amended.
"Confirm all (Recommended)": rows X15 to X17, P1's three choices inside D1. "Follow to the target (Recommended)": row SL1.
"Inspect and name it (Recommended)": row DA1, built in P4. From P1's review: X6 and X13 amended, X14 (the `sudo chown` text
is shell-safe) and RD1 (P2: `main` registers the role directories) added. No row is open.)*

*(2026-12-22, P1 pass 4: the owner's ruling on pass 3's safety point, under "Rulings of 2026-12-22, P1 pass 4". "Never
outside gobble's folders (Recommended)": row SL2, amending SL1 and X14. No row is open.)*

*(2026-12-22, P1 pass 5: the owner's two rulings on pass 4's review, under "Rulings of 2026-12-22, P1 pass 5". "Pass 5:
resolve and fix (Recommended)": row SL3. "No command outside, both (Recommended)": row SL4. They amend SL1, SL2, X12, X14 and
RD1 with dated notes; SL2's statement that a target reached through another link reads as outside was false and is struck
through. F25 records a probe on the Windows laptop: the Windows owner lookup reads a junction or symlink itself, not its
target, so SL2's "Windows is unchanged" holds. No row is open.)*

*(2026-12-22, P2 pass 1: the owner's two rulings on P1 pass 5's delta review, under "Rulings of 2026-12-22, P2 pass 1".
"Guard at registration (Recommended)": row RG1, which DR2's system-tree and volume-root part becomes, applied to resolved
paths and shared with the doctor. "Fold into P2 (Recommended)": row SL5. They amend SL1, SL3, SL4, RD1 and DR2 with dated
notes. No row is open.)*

*(2026-12-22, P2 pass 2: the owner's rulings on P2 pass 1's review, under "Rulings of 2026-12-22, P2 pass 2". "Pass 2: add
the tests (Recommended)": rows RG2, RG4, X10w, X10s, X10k, X10l. "Allow the data volume (Recommended)": row RG3, which amends
RG1's list and DR2. One row, X10t, was open: a site the real engine cannot reach, put to the owner; decided 2026-12-22, kept and
recorded.)*

*(2026-12-22, P3 pass 1: the owner's ruling on P2 pass 2's delta check, under "Rulings of 2026-12-22, P3 pass 1".
The check found that on macOS, whose file names ignore case, a case variant of a system tree (`/LIBRARY/x`, `/PRIVATE/etc/x`)
and a link to `/PRIVATE/ETC` passed RG1's guard. The owner, verbatim: "Fix in P3, os.SameFile (Recommended)": row RG5,
which amends RG1 and RG3 with dated notes. No row is open.)*

*(2026-12-22, after P3 pass 1: the owner's rulings on its three questions, verbatim. The K7c and K7d wiring in
`acpserver/sysprompt.go`: "Land with 0092 P3 now (Recommended)". The files P3 edited beyond the PLAN's Scope: "Ratify,
then review (Recommended)" (the PLAN's deviation entry). K7c's `Expand` read: "Amend the row (Recommended)": a dated note on
K7c.)*

## Context and Problem Statement

The owner's report, 2026-12-22, on gobble 0.13.0 (`afec3e0`) on the Windows laptop: "at initial gobble install, it prompts the
user to setup a provider. when i choose openai, browser/oauth in the menu, it just returns immediately to the initial prompt
asking me to setup a provider." Then, after repairing `auth.json` by hand: "i fixed the permissions on auth.json manually. now it
is failing to write the history file."

The cause is one elevated run. gobble ran as administrator once, on 2026-12-19. Windows gives an object that an elevated
administrator token creates the owner `BUILTIN\Administrators`. gobble's private files carry a protected DACL that grants
`OWNER RIGHTS` and `SYSTEM` only. So the owner of those files became Administrators, and the user's normal, non-elevated token,
in which Administrators is deny-only, has no access to them. gobble then treated an unreadable `auth.json` as "no credential",
offered first-run sign-in, failed the sign-in at once on the same unreadable file, said only "sign-in failed (other)", and
offered sign-in again.

Three things are wrong, and the owner's scope names each:

1. A gobble file or directory that cannot be read or written is logged or skipped, quietly. The user is not told which path,
   why, or how to fix it. Scope: `auth.json`, history, sessions, cache and settings.
2. An `auth.json` that exists but cannot be read starts the first-run setup loop.
3. An elevated run on Windows creates files the same user cannot open later.

### Facts read at `ef38033`

Lines are at HEAD, and the SDK's at v1.35.2 (`go.mod:16`). Another session's 0089, 0085, 0091 and 0090 work is uncommitted in
this tree; none of it touches the files below. HEAD moved to `3c1bdfc` during the draft; that commit touches records,
`AGENTS.md` and the `Makefile` only, none of the files cited. The PLAN's first step re-grounds every line.

**The Windows laptop (the coordinator's evidence, 2026-12-22; nothing was run there for this record).**

* **F1. The log.** `gobble.log` holds, from 2026-12-20 12:37 to 13:07, pairs of WARN records: `auth.json migration` with
  "auth.json cannot be read: open C:\Users\<user>\AppData\Roaming\gobble\auth.json: Access is denied." and `auth.json` with
  "auth.json: open …\auth.json: Access is denied.; the file is not used" (log lines 12 to 18). Its records of 2026-12-19
  14:52 to 14:54 are one session's tool decisions from `C:\Users\<user>`, the elevated run.
* **F2. The DACLs.** `auth.json`, and the directories `state\` and `state\logs\`, carry a protected DACL with two entries:
  `OWNER RIGHTS:(F)` and `SYSTEM:(F)`.
* **F3. The owners.** Owned by `BUILTIN\Administrators`, all dated 2026-12-19 between about 14:52 and 16:46: `state\history`;
  the directory `cache\catalog`; one `data\sessions\…` directory with its `.jsonl` and `.jsonl.lock`. The coordinator repaired
  them, with the owner's approval, by making the user the owner of everything under gobble's two directories (`icacls … /setowner
  <user> /T /C`). That repair is not the product fix.

**gobble.**

* **F4. gobble writes the OWNER RIGHTS DACL itself; the SDK does not.** `internal/appdirs/security_windows.go:29` is
  `D:P(A;OICI;FA;;;OW)(A;OICI;FA;;;SY)`. `applyPrivateDACL` writes it (`:116-127`); `EnsurePrivateDir` creates a directory and
  calls `checkPrivateDir` (`ensure_windows.go:26-35`), which refuses a directory whose owner is not the token's user
  (`security_windows.go:97-99`); `SecurePrivateFile` secures one file (`:279-292`). Its one caller,
  `internal/auth/secure_windows.go:7`, is reached through `writeTemp` (`internal/auth/store.go:427-433`) for four files:
  `auth.json` (`store.go:412-425`), `clients.json` (`clients.go:115`, whose errors read "auth.json:"), `host-id`
  (`hostid.go:95`) and the `auth.json.bak-*` backup (`migrate.go:314`). Those four carry a protected DACL of their own. The
  `OICI` flags make every file created later in a private directory inherit an `OWNER RIGHTS` entry: `history`
  (`internal/cli/editor/history.go:70`), the catalog files (`internal/cli/choice.go:360-379`) and the logs get no DACL call of
  their own.
* **F5. "The file is not used" is decided in the CLI.** `internal/cli/credentials.go:63-69`: `auth.Load` fails, the error is a
  WARN record ending "; the file is not used", `e.authErr` keeps it, and the resolver has no file. `auth.Load` returns any error
  but "not exist" (`internal/auth/store.go:73-86`). The migration's own failure for the same file goes to the log file alone
  (`internal/cli/main.go:410-414`, `ErrUnreadable`).
* **F6. The first run treats an unreadable credential as none.** `internal/cli/line.go:132`: `setup` is true when no key
  provider `hasCredential`; with no file in the resolver none has. `authJSONError()` (`credentials.go:77-82`) is read by `auth
  status` alone (`internal/cli/auth.go:558-569`), not by the line session. `firstRun` (`internal/cli/login.go:327-358`) offers
  sign-in until one succeeds or is declined; a failed round prints `Error:` and the error (`:274-276`) and the loop offers again.
* **F7. The sign-in fails at once, and its message hides why.** The SDK's ChatGPT-plan sign-in loads the saved session before
  anything else and fails on the store's error: `wizard/auth.go:283-286` ("wizard: load the saved OpenAI session: %w"); the
  same holds for a kept session (`:562-565`) and for the client record (`:307-311`). gobble's store is `auth.Logins` over
  `auth.json` (`internal/cli/login.go:32-44`, `internal/auth/logins.go:29-33`), so the error is gobble's own `auth.Load` error.
  `provider.SignIn` wraps it in a `*SignInError` (`llm/provider/signin.go:371`), whose text is "openai sign-in failed (<kind>)"
  (`:151-159`); the kind is the SDK's `ErrorKindOf`, which maps an error that matches none of its sentinels to "other"
  (`internal/signinflow/errorkind.go:41-56`). The path, the cause and the fix are lost.
* **F8. History.** `OpenHistory` returns "read history: …" for any error but "not exist" (`internal/cli/editor/history.go:28-43`);
  the line session warns "no history: …" and runs without it (`internal/cli/line.go:314-329`). A save error is kept by `Add`
  (`history.go:47-53`) and returned by `Err` (`:63`), which nothing calls: a failed save is silent.
* **F9. Sessions.** The store creates a session's directory with `os.MkdirAll` (no private DACL), its lock with
  `filelock.TryLock`, and its file with `O_CREATE|O_EXCL` 0600 (`session/jsonl/store.go:396-421`); opening one takes the lock
  first (`:143-157`). Listing and finding use `filepath.Glob` (`:102-125`), which skips a directory it cannot read without an
  error, so a locked session directory hides its sessions silently. No `EnsurePrivateDir` covers `<data>` (its callers are
  `rolling.go:57`, `line.go:318`, `choice.go:210`, `:308`, `modeldata.go:155`), so a session directory inherits
  `%LOCALAPPDATA%`'s ACL, not the private one. F3 shows its owner only: that the user was locked out of it is not shown.
* **F10. Catalog cache.** `readKept` returns nothing on any read error (`internal/cli/choice.go:316-330`); `writeKept` returns
  on any error from `catalogFile`, whose `EnsurePrivateDir` refuses a directory another principal owns, and drops
  `writePrivate`'s error (`:303-312`, `:334-344`). Both are silent.
* **F11. Settings.** A `settings.yaml` that exists and cannot be read is an error diagnostic naming the file
  (`internal/config/resolve.go:137-144`); a failure to create it is a warning (`internal/cli/settings.go:209-219`). Neither
  names a fix.
* **F12. Locks.** `filelock.TryLock` opens its file `O_RDWR|O_CREATE` 0600 and returns the open error as it is
  (`internal/filelock/lock.go:25-29`). `auth.json.lock` and `auth.json.<id>.refresh.lock` (`internal/auth/store.go:362`,
  `logins.go:72-78`) and each session's `.jsonl.lock` use it. A lock another live process holds is a `*HeldError`.
* **F13. Logs and other state files.** The log directory goes through `EnsurePrivateDir` (`internal/logging/rolling.go:57-59`);
  so do `<state>` for `history` and the recent-models file (`internal/cli/line.go:318`, `choice.go:205-214`) and model data
  (`internal/cli/modeldata.go:155`). `clients.json` and `host-id` create their directory with `os.MkdirAll`
  (`internal/auth/clients.go:79`, `hostid.go:70`) and are written through `writeTemp` (F4). Further files under the role
  directories: `<state>/output` (`internal/cli/agent.go:448`; `tool/builtin/output.go:87-100`, a failure told to the model
  only); `reasoning-refusals.json` and `limit-observations.json` (`internal/cli/refusal.go:50-97`, `observation.go:100`); the
  `/edit` temporary file in `<state>` (`internal/cli/slash.go:198-204`); and in `<config>`, `permissions.json` and `trust.json`
  with their locks (`permission/store.go:165-168`, `permission/trust.go:226-229`), `settings.yaml.lock` (`internal/config/edit.go:93`),
  the `models.json` seed (`internal/cli/settings.go:221-241`, logged only) and the global `mcp.json`
  (`mcpclient/file.go:147-150`).
* **F14. No elevation check exists.** No `.go` file in gobble names `TokenElevation`, `TokenOwner`, `IsUserAnAdmin` or
  "elevat" (a search of the tree, exit 1, no match).
* **F15. A surface already reports an unreadable `auth.json`.** `gobble auth status --json` prints an error object naming the
  file and exits 2 (`internal/cli/auth.go:517-569`; 0045-MADR D5). That is the precedent for D1's wording.
* **F18. A Windows replace retries "access denied".** `fsx`'s rename treats `ERROR_ACCESS_DENIED` and
  `ERROR_SHARING_VIOLATION` as transient and retries (`internal/fsx/rename_windows.go:11-13`). The error code alone does not
  say whether another program holds the file or access is refused. Replacing a file another account owns, inside a directory
  the user owns, may succeed through the directory's `FILE_DELETE_CHILD`; P0 measures it.
* **F19. An elevated run on a fresh home refuses its own directories.** `checkPrivateDir` compares the directory's owner with
  the token's user (`security_windows.go:84-99`). A directory an elevated run has just created is owned by Administrators, so
  `EnsurePrivateDir` fails in that run: no history, no log file, a silent catalog skip, and the directory keeps an inherited,
  non-private ACL.
* **F20. Outside the first run, an unreadable `auth.json` reaches the user as a log warning only.** A turn's no-credential
  message names the providers' variables (`internal/cli/credentials.go:240-256`, `modelflags.go:190-200`): print mode, chat,
  an ACP prompt, and a line session where a provider variable is set (`setup` false) never name `auth.json`.

**The SDK.**

* **F16. The SDK's own store names the user, not OWNER RIGHTS.** `llmprovider/internal/ownerperm/ownerperm_windows.go:28-37`
  writes `O:<user SID>D:P(A;<flags>;FA;;;<user SID>)`: the user is the owner and the only entry. Its test records why
  (`ownerperm_windows_test.go:66-72`): a file that only inherits "has … the creating token's default owner, which on an
  elevated token is the Administrators group" (the SDK's 0010-PLAN deviations, 2026-10-04). gobble does not use that store
  (`auth.NewFileTokenStore` appears in one gobble test only, `llm/provider/login_fields_test.go:63`), and the package is
  internal to the SDK, so gobble cannot import it. *(2026-12-22, Q1 ruling: the SDK will move it to a public package under its
  own record and tag a release; gobble adopts it, D3 and D7.)* Two differences from gobble's code, read at v1.35.2: the SDK's
  DACL has one entry, the user, where gobble's names `SYSTEM` as well (`security_windows.go:29`; *2026-12-22, owner: `SYSTEM`
  stays, PV1 and S15, so the SDK's export must write it*); and its Unix `MkdirAll` clears
  group and other write (`ownerperm_unix.go:38-40`, `0o022`) where gobble's clears all group and other access
  (`ensure_unix.go:53-64`, `0o077`). Its Windows `MkdirAll` writes the owner and DACL on every call and has no symlink or
  reparse-point check (`ownerperm_windows.go:15-20`, `:30-59`).
* **F17. The SDK does not detect elevation** (a search of v1.35.2's `.go` files for "elevat", `TokenElevation`,
  `IsUserAnAdmin`: one comment, the one cited in F16).

**P0's probes on the Windows laptop (2026-12-22; PLAN execution record, "P0, pass 1" and "P0, pass 2").** Each ran in a
scratch directory under the test's temporary directory; no gobble home was touched.

* **F21. A key-based OpenSSH session's elevated token has the user as its default owner.** Pass 1, probe 3.1: the session's
  token is elevated (`TokenElevation` 1) with `TokenElevationType` 1 (default: no split token, no linked token), and its
  `TokenOwner` is the account's own user SID, not `BUILTIN\Administrators`. Every object it created was owned by the user,
  so probes 3.3 to 3.7 and 3.10 did not reproduce the owner's case (3.3: the harness token opened, appended, `auth.Load`ed and
  `OpenHistory`ed the "elevated" files). The owner's fault needs the default owner an interactive "Run as administrator"
  (UAC split) token has, `BUILTIN\Administrators` (F16). Pass 2 re-measured it: elevated, type 1, default owner the user; and its EV1 plant, which
  ran on the other Windows laptop, shows that host's SSH session creating user-owned files too. This
  is why the tests simulate that token (row EV1): a test that relies on the SSH session's own token passes without
  exercising the case.
* **F22. Writing an object's owner turns its inherited `OWNER RIGHTS` entries inherit-only.** Pass 1, probe 3.10 (unexpected):
  an owner-only `SetNamedSecurityInfo` on a file holding 0.13.0's inherited `(A;ID;FA;;;OW)` left
  `D:AI(A;IOID;FA;;;OW)(A;ID;FA;;;SY)`, and the harness token was then denied a read. Pass 2 isolated it (probes 3.10 and
  3.10-iso): it happens on any write of `OWNER_SECURITY_INFORMATION`, whether the owner changes (Administrators to the user)
  or not (the user to the user), by name (`SetNamedSecurityInfo`) or by handle (`SetSecurityInfo`), from the simulated
  administrator token or the session's own, and on a subdirectory (`(A;IOID;FA;;;OW)(A;OICIID;FA;;;SY)`, listing denied). A
  DACL-only write that re-inherits from the parent, with no owner flag, leaves the entry effective. An object whose parent has
  the SDK's form holds no `OWNER RIGHTS` entry and is unaffected (its entries stay the user's and `SYSTEM`'s). Re-applying the
  parent's DACL in the SDK's form, before ~~or after~~ the owner write, replaces the child's inherited entries with the user's and
  `SYSTEM`'s, and the harness token opens it. *(2026-12-22, P1 pass 2's re-check under EV1a, every privilege disabled:
  "after" does not hold. Case i6, the child's owner written and then the parent re-applied in the SDK's form, leaves the child
  `D:AI(A;IOID;FA;;;OW)(A;ID;FA;;;SY)`, and the harness token's open is denied, errno 5: once the child is user-owned with an
  inherit-only `OWNER RIGHTS` entry, the parent's write no longer reaches its DACL from a token without `SeRestorePrivilege`,
  and is skipped silently, as F23. The control run on the same laptop with the session's privileges enabled re-inherits the
  child as before, so the earlier green came from the privileges. Case i7, the parent re-applied first and then the child's
  owner written, holds with none. DR21's order follows i7.)* Microsoft documents the rule for Active Directory: `OWNER RIGHTS` entries are
  not carried to a new owner, and an owner change makes them inherit-only ([AD DS: Owner
  Rights](https://technet.microsoft.com/en-us/library/dd125370)); on NTFS it was measured here, not found documented. So an
  owner-only repair of a child of a 0.13.0 private directory locks the user out unless that child's inherited entries are
  re-derived from a parent in the SDK's form *(2026-12-22, P1 pass 3: before the owner write, i7)*.
* **F23. A directory's DACL write silently skips children the caller cannot rewrite.** Pass 2, probe 3.7: under the harness
  token, re-applying the private DACL (the SDK's form with the owner, or 0.13.0's form) to a user-owned directory holding
  Administrators-owned children returned success; the directory and the user-owned child were rewritten, the
  Administrators-owned children kept 0.13.0's inherited `OWNER RIGHTS` entries and stayed denied. Windows reports no error for
  them, so telling a child's failure from the directory's (S6) needs more than the return value of that one call.
* **F24. The owner's case, reproduced and answered (pass 2, under EV1).** Probe 3.3: in a user-owned directory with 0.13.0's
  DACL, files the simulated administrator token creates are owned by `BUILTIN\Administrators` with
  `D:AI(A;ID;FA;;;OW)(A;ID;FA;;;SY)`; the harness token is denied open, append, `auth.Load` ("auth.json: open …: Access is
  denied.") and `OpenHistory` ("read history: open …: Access is denied."). Probe 3.4: with the SDK's form and `SYSTEM`, the
  same files, a subdirectory and a file in it are owned by Administrators and inherit the user's and `SYSTEM`'s entries; the
  harness token opens, appends, lists, creates, `auth.Load`s and `OpenHistory`s them. Probe 3.5: the harness token replaces an
  Administrators-owned `auth.json` in a user-owned private directory, in both forms, by a temporary file and
  `fsx.ReplaceFile` (F18's case: it succeeds).
* **F25. Windows: `GetNamedSecurityInfo`, as P1's owner lookup calls it, reads a link itself, not its target.** *(2026-12-22,
  P1 pass 5, a probe on the Windows laptop, the answer to SL2's "its lookup does not follow links".)* In a scratch directory
  under the test's temporary directory, with every privilege disabled (EV1a), EV1's simulated administrator created a file
  and a directory, both owned by `BUILTIN\Administrators`; the session's token, whose default owner is the user (F21), then
  made a junction to the directory and one to a directory since removed (`mklink /J`), and with `os.Symlink` a file symlink,
  a directory symlink and a dangling file symlink. Symlink creation needed no privilege there: all three were made with every
  privilege disabled. For each of the five, the owner read through a handle opened on the reparse point itself
  (`FILE_FLAG_OPEN_REPARSE_POINT`), the owner `GetNamedSecurityInfo(…, OWNER_SECURITY_INFORMATION)` returns, and
  `inspectPath`'s owner were all the user; the targets' owner, Administrators, was never read. So the Windows lookup does
  not follow a junction or a symlink: a link to an Administrators-owned file reads as the user's own entry (X17's access
  denied with the doctor command, or K1g's held text for a replace), and no Windows fix names a path, so no Windows text can
  hand a target to the user. SL2's statement holds; no row changes. Evidence: the probe's log in the pass's scratch
  directory (PLAN execution record, "P1, pass 5").

### Who owns what

* **gobble owns the fix.** It writes the DACL (F4), decides "not used" (F5), runs the first-run loop (F6), words the sign-in
  error (F7), and owns every writer in F8 to F13.
* ~~**The SDK needs no change.**~~ *(2026-12-22, Q1 ruling: the SDK exports its owner-permission package, under its own
  record, and gobble adopts it, D7. What gobble needs from that export is rows ~~S1 to S14~~ S1 to S15; the SDK decides the API.)* Its wizard
  fails at once on a store error and wraps it with `%w` (F7), which is right; gobble
  can return its own store's error as it is (D4). The one thing gobble cannot change is the `authcontract` error kind an ACP
  client reads for such a failure, "other". A hand-off is drafted, not decided here (row X9): an SDK issue proposing a kind for
  a local credential-store failure, for the SDK to decide.

## Decision Drivers

* The user is told, at the moment it matters, which path gobble cannot use, why, and the command that fixes it.
* No loop: a local file fault is not answered by offering the same failing step again.
* An elevated run does not leave files the same user cannot open.
* Private stays private: no other standard user gains access to anything gobble keeps private today.
* One helper for every file, so the wording and the fix are the same everywhere; no new dependency. *(2026-12-22: no new
  module; the existing go-llmprovider-sdk requirement is raised to the tag that exports the package, D7.)*
* *(2026-12-22, the owner's Q1 question.)* One implementation of "private to the user", the SDK's, not a copy in gobble.
* No secret in any message: path, cause, owner and fix only, never contents.

## Considered Options

* **A. One explain helper at every file-access error site, a first-run guard, and an elevation-safe DACL** (Q1 decides the last
  part; *2026-12-22: ruled, the SDK's package, D3*).
* **B. Messages only.** D1 and D2, and nothing for elevated runs.
* **C. Refuse to run elevated.** No change to the DACL; gobble exits on an elevated token.

## Decision Outcome

Chosen option: "A", because it covers all three items of the owner's scope with one shared helper, and it removes the cause as
well as explaining it. B leaves the next elevated run to lock the user out again. C is Q1's third option, not a whole answer: it
still needs D1 and D2 for files already locked.

### Decisions

* **D1. One explain helper.** A new internal package wraps a file-access error with: the path; what gobble was doing ("read",
  "write", "create", "lock", "list"); the cause in words (access denied, owned by another account, read-only, file system
  read-only, disk full; else the OS text); and, for a permission or ownership cause, the fix as one command for the
  directory that holds the path, gobble's role directory:
  * ~~Windows, ownership, when the owner lookup shows an owner that is not the token's user: from an administrator terminal,
    `icacls "<role dir>" /setowner *<user SID> /T /C`, by SID because a Microsoft-account or Entra ID name may not resolve, and
    with the absolute path, never `%APPDATA%`, which an administrator terminal opened with another account's credentials
    resolves to that account's profile. The owner's name is given when it could be read.~~ *(Superseded 2026-12-22, X12; the
    command moves to the troubleshooting guide.)*
  * ~~Windows, access denied when the owner cannot be read (the user lacks `READ_CONTROL`): the text says so and names the likely
    cause, "gobble ran as administrator once", with the same command.~~ *(Superseded 2026-12-22, X12.)*
  * Windows, access denied on a replace whose target the user owns (F18): "another program may be holding it", no command.
  * ~~Windows, read-only attribute: `attrib -r "<path>"`.~~ *(Superseded 2026-12-22, X12.)*
  * ~~Unix, another owner: `sudo chown -R <user> "<role dir>"`; mode only: `chmod u+rw "<path>"` for a file, `chmod u+rwx
    "<path>"` for a directory.~~ *(Superseded 2026-12-22, X12: another owner keeps `sudo chown`; mode only names the doctor
    command.)*
  It never reads or quotes a file's contents. It names the file gobble was using, not its caller's label (`clients.json`'s
  errors say "auth.json:" today, F4). Each call site keeps its current severity (error or warning) unless a row says
  otherwise; a site that is silent today gains the warning its row decides. One path is reported once per run.

  *(2026-12-22, Q2 ruling "doctor --fix command", row X12: the fix text above is restated. The `icacls`, `attrib`, `chmod`
  and `chown` commands move to the troubleshooting guide as the manual route, except Unix's `sudo chown`, which the doctor
  command never runs, N1.)* For a permission or ownership cause the fix is the doctor command (D6):
  * Windows, an owner that is not the token's user, or an owner that cannot be read: "run `gobble doctor permissions --fix`
    from an administrator terminal opened as your own account (Run as administrator)" (review 2, DR20). The owner's name, or its SID, is given when it could be read; when
    it cannot (the user lacks `READ_CONTROL`), the text says so and names the likely cause, "gobble ran as administrator once".
  * Windows, read-only attribute: "run `gobble doctor permissions --fix`".
  * Windows, access denied on a replace whose target the user owns (F18): unchanged, "another program may be holding it", no
    command.
  * Unix, mode only: "run `gobble doctor permissions --fix`". Another owner: `sudo chown -R <user> "<role dir>"`, then
    `gobble doctor permissions` to check. *(2026-12-22, P1 pass 3: the path single-quoted for the shell, X14; a symlink's
    target named, not recursive, SL1.)*
  * A cause that is not a permission (X7): unchanged, no command.
  * *(2026-12-22, after P0 pass 2, rows E1-l, DR22, DR23.)* Windows, an Administrators-owned directory reached through a
    link, which the SDK will not take over: "reached through a link (<component>)", with the role variable to set or the
    link to replace, then the doctor command. In the doctor only, an Administrators-owned file with more than one hard link:
    "has more than one hard link", with DR23's fix.
* **D2. No first-run loop on an unreadable `auth.json`.** The line session reads `authJSONError()` before it decides `setup`;
  ~~what it does then is Q3~~ *(2026-12-22, Q3 ruling "Open, one clear error (Recommended)", row K1b-fr-r)*: the session opens,
  offers no sign-in, and shows one error that names `auth.json`'s path, the cause and, for a permission or ownership cause,
  the fix (the doctor command, D6; a file that cannot be parsed is K1h, review 2). A
  provider variable's key still works; `/login` and `gobble setup` refuse as X1. A sign-in round whose failure is a local file
  fault ends `firstRun`'s loop.
* **D3. Elevated Windows runs.** ~~Q1.~~ *(2026-12-22, Q1 ruling "SDK exports it, gobble adopts (Recommended)".)* gobble's
  private directories and its four one-by-one secured files (K6s) are made private by the SDK's exported package, not by
  gobble's own DACL code. `EnsurePrivateDir` on Windows calls the SDK's directory function in place of `os.MkdirAll` and
  `checkPrivateDir`; `writeTemp` (`internal/auth/store.go:427-433`) calls the SDK's file function in place of
  `securePrivate`/`SecurePrivateFile`. The `OWNER RIGHTS` DACL (`internal/appdirs/security_windows.go:29`), `applyPrivateDACL`,
  `isPrivateDACL` and `SecurePrivateFile` are removed. The SDK sets the owner to the token's user and ~~one protected entry for
  that user~~ protected entries for that user and for `NT AUTHORITY\SYSTEM` (PV1, S15; 2026-12-22), so what an elevated run
  creates in a private directory inherits an entry that grants the user (rows K1e-r to K6d-r), and an elevated run on a fresh
  home secures the directories it creates (E1-r). ~~The DACL loses the `SYSTEM` entry gobble writes today, because the owner
  chose the SDK's entry set (PV1).~~ *(2026-12-22, owner, "Keep SYSTEM (Recommended)": the `SYSTEM` entry is kept, as S15,
  which the SDK's record decides. If the tag does not write it, that is a DEP2 stop; gobble never appends the entry itself.)* The one-time upgrade rewrite still applies: a
  private directory that holds 0.13.0's `OWNER RIGHTS` DACL is rewritten once, to the SDK's form, on its next
  `EnsurePrivateDir` (U2-r). What gobble needs from the export beyond creating a directory and securing a file (checking an
  existing tree, the elevated-fresh-home case of `security_windows.go:84-99`, the replace-retry of F18, the Unix mode, and the
  rest) is listed as rows ~~S1 to S14~~ S1 to S15; the SDK's record decides the API, and a requirement the tag does not meet is a stop (DEP2).
  `FileIsOwnerOnly` stays in gobble: its callers are tests, and it reads, never writes. Sessions and the config directory stay
  outside the private DACL (K3h, K5e). *(Review 2, 2026-12-22.)* On Unix too, `EnsurePrivateDir` calls the SDK's directory
  function, so one implementation serves both; `ensure_unix.go`'s checks go. That rests on S10 (the SDK clears `0o077`): a tag
  that does not meet it is a DEP2 stop, because adopting it as it is would make gobble's private Unix directories readable
  by other users. *(2026-12-22, owner, "Move Unix too (Recommended)": decided as row UX1; a tag that only clears group and
  other write is a stop.)*
* **D4. gobble's store errors pass through the sign-in as they are.** `provider.SignIn` returns an error of gobble's
  `LoginStore` or `ClientStore` unwrapped, as it already returns a Prompter's (`signin.go:365-367`), so its text is D1's. It
  is then no `*SignInError`, so `ErrorKind` falls to `llm.Kind` (`llm/provider/list.go:217-230`). The ACP sign-in failure step
  keeps a kind, expected "other" (P2's test pins what `llm.Kind` gives), and carries D1's text (row X10).
* **D5. Sign-in checks the store before the wizard, along the store's own path.** `signInTo` runs, before `signInWith`, what
  a save runs except the replace: take `auth.json.lock`, `Load` the file, create a temporary file in its directory, secure it
  (`securePrivate`), and remove it; then release the lock. It does not open `auth.json` for writing, which could refuse where
  the real replace succeeds (F18), and an absent `auth.json` is neither opened nor created (K1a). A failure is D1's error,
  before any question, browser or device code. *(Review, 2026-12-22: replaces "opens it for writing without truncating it".)*
  *(2026-12-22, after D3: "secure it" is the SDK's file function, as `writeTemp` then calls it.)*
* **D6. `gobble doctor permissions [--fix]`** *(2026-12-22, Q2 ruling "doctor --fix command"; rows DR1 to DR20, U3-r;
  after P0 pass 2, DR21 to DR23)*. A new
  command that checks gobble's four role directories and, with `--fix`, repairs them: the owner becomes the invoking token's
  user, and the directories gobble keeps private get the SDK package's entry. It changes nothing outside those directories,
  never follows a link out of them, never deletes, renames or writes a file's contents, and never runs `chown` (N1). Without
  `--fix` it reports and changes nothing. Run without the rights to take ownership, it repairs what it can and names the
  command to run from an administrator terminal. D1's messages point at it (X12). The set of directories gobble keeps
  private is one list in `appdirs`, read by `EnsurePrivateDir`'s callers and by the command alike (DR4).
* **D7. The SDK dependency** *(2026-12-22, Q1 ruling; rows DEP1 to DEP4)*. go-llmprovider-sdk, required today at v1.35.2
  (`go.mod:16`), is raised to the release the SDK tags with the exported package; that version is TBD by the tag. No new module
  is added. The PLAN's phases that need it wait for the tag (the PLAN's dependency gate). *(2026-12-22, after P0 pass 2: the
  SDK's record, `0103-MADR-export-the-owner-permission-package.md` D7, makes the release a minor, so the version expected is
  the next minor after v1.35.2: `v1.36.0`, or a later minor if the SDK's 0102 work tags `v1.36.0` first. It may also carry
  the SDK's Go 1.27.5 floor (its 0101) and its 0102 work, which DEP4 reads, and the token store's **Changed** entry, which
  DEP5 reads. DEP1 still says "TBD by the tag".)*

### State table

Status: `decided` (outcome and test), `out of scope` (reason), `open` (Qn), `closed by <row>` (an open row a ruling answered; the closing row is under "Rulings of 2026-12-22"; no row is open since 2026-12-22). File kinds: **K1** `auth.json` and its locks;
**K2** `<state>/history`; **K3** sessions (`<data>/sessions/<cwd>/`, `*.jsonl`, `*.jsonl.lock`); **K4** the catalog cache
(`<cache>/catalog/`); **K5** the global config files gobble reads or writes: `settings.yaml` and its lock, `permissions.json`
and `trust.json` with their locks, the `models.json` seed (*2026-12-22:* and its reads, K5g), the global `mcp.json` (the project files are the user's own, N2);
**K6** the other state files: logs, the recent-models file, model data, `<state>/output`, `reasoning-refusals.json`,
`limit-observations.json`, the `/edit` temporary file; **K6s** the files secured one by one through `writeTemp` (F4):
`clients.json`, `host-id`, the `auth.json.bak-*` backup. "Unreadable" is an open or read refused;
"unwritable" is readable but a write, create, rename or lock refused; "another principal" is a file or directory owned by an
account or group not the token's user (Administrators after an elevated run, root after `sudo`).

| Row | Kind | State | Status | Outcome | Test | Plant |
| --- | --- | --- | --- | --- | --- | --- |
| K1a | auth.json | absent | decided | Unchanged: an empty file (`store.go:75-77`); the first run offers sign-in. *(2026-12-22: D5's check neither opens nor creates an absent `auth.json`; a sign-in that is then declined leaves it absent.)* | existing first-run tests, named at P0; `TestSignInCheckLeavesAbsentAuthAbsent` (the directory holds no `auth.json` after D5's check) | none (unchanged); D5's check creating `auth.json`: `TestSignInCheckLeavesAbsentAuthAbsent` FAILs |
| K1b | auth.json | unreadable | decided; the first run ~~(K1b-fr, open, Q3)~~ is K1b-fr-r (2026-12-22) | `auth status`, `/login`, `gobble setup`, `gobble auth login`, `/logout`: D1's error. The resolver's WARN gains D1's text; the migration's file-only record stays (one terminal line, not two) | `TestAuthUnreadableNamesPathAndFix` (each surface); Windows: `TestAuthUnreadableAfterElevatedCreate` | drop the fix text: the test FAILs |
| K1b-fr | auth.json | unreadable, line session start | ~~open (Q3)~~ closed by K1b-fr-r, 2026-12-22 | ~~Q3~~ K1b-fr-r | ~~Q3's~~ K1b-fr-r's | ~~Q3's~~ K1b-fr-r's |
| K1c | auth.json | unwritable | decided | Reads work. Sign-in, logout and `auth login`: D5 refuses before the wizard with D1's error. A token refresh whose save fails: D1's warning once, the turn goes on with what the SDK returns | `TestSignInRefusedBeforeWizardWhenAuthUnwritable`; `TestRefreshSaveFailureWarnsOnce` | remove D5's write check: the wizard fake is reached, FAIL |
| K1d | auth.json | another principal | decided | As K1b, the fix text the ownership command | `TestExplainOwnership` (seam on Unix; real on Windows) | swap the Windows and Unix fix text: FAIL |
| K1e | auth.json | elevated run | ~~open (Q1)~~ closed by K1e-r, 2026-12-22 | ~~Q1~~ K1e-r | ~~Q1's~~ K1e-r's | ~~Q1's~~ K1e-r's |
| K1f | auth.json | non-Windows | decided | D1 with `chmod`/`chown`; unreadable through mode 000 in tests | `TestAuthUnreadableNamesPathAndFix` on Linux and macOS | as K1b |
| K1g | auth.json | replace refused by another program holding it (F18) | decided | After `fsx`'s retries, D1's "another program may be holding it", no ownership command | `TestReplaceHeldSaysAnotherProgram` (Windows: the target held open without delete sharing) | print the ownership command: FAIL |
| K2a | history | absent | decided | Unchanged: empty history | existing editor tests | none |
| K2b | history | unreadable | decided | The "no history" warning gains D1's text; the session runs | `TestHistoryOpenDeniedWarnsWithFix` | drop the fix text: FAIL |
| K2c | history | unwritable | decided; severity ~~Q4~~ K2c-r (2026-12-22) | Today silent (F8). The line session reads `Err` after each `Add` and reports a new error per ~~Q4~~ K2c-r | `TestHistorySaveFailureReported` | stop reading `Err`: FAIL |
| K2d | history | another principal | decided | As K2b with the ownership fix | `TestHistoryOpenDeniedWarnsWithFix` (owner case) | as K2b |
| K2e | history | elevated run | ~~open (Q1)~~ closed by K2e-r, 2026-12-22 | ~~Q1~~ K2e-r | ~~Q1's~~ K2e-r's | ~~Q1's~~ K2e-r's |
| K2f | history | non-Windows | decided | As K2b, K2c with mode 000 | as K2b, K2c on Unix | as K2b |
| K3a | sessions | absent | decided | Unchanged: created with the first message | existing jsonl tests | none |
| K3b | sessions | unreadable directory | decided; severity ~~Q4~~ K3b-r (2026-12-22) | Listing and `-c`/`--resume` no longer skip it silently: the store lists with `os.ReadDir` and reports each unreadable session directory per ~~Q4~~ K3b-r (D1 text); the others are still listed | `TestListReportsUnreadableSessionDir` | restore `filepath.Glob`: FAIL |
| K3c | sessions | unreadable `.jsonl` | decided | `Open` and `Read` return D1's error (today "session: read: …" with no fix) | `TestOpenDeniedNamesPathAndFix` | as K1b |
| K3d | sessions | unwritable (create, append, lock) | decided | The turn's existing session error carries D1's text; nothing else changes | `TestCreateDeniedNamesPathAndFix` | as K1b |
| K3e | sessions | another principal | decided | As K3b to K3d with the ownership fix | as K3b to K3d, owner cases | as K1d |
| K3f | sessions | elevated run | decided in the default layout; under `GOBBLE_HOME` ~~open (Q1)~~ closed by K3f-r, 2026-12-22 | Default layout: `<data>` is not private (F9), so a session directory an elevated run creates is owned by Administrators but inherits `%LOCALAPPDATA%`'s entry for the user and stays usable; P0 probe 3.6 confirms, a different result is a stop. *(2026-12-22, P0 pass 2, under EV1: confirmed. A session directory, `.jsonl` and `.jsonl.lock` created by the simulated administrator token are owned by Administrators and inherit the parent's full-access entry for the user; the harness token lists, reads, appends, locks and creates beside them, whether the parents were created by the harness token or by the simulated one.)* Under `GOBBLE_HOME`, all roles share one directory that `EnsurePrivateDir(<state>)` makes private (`dirs.go:62-67`, `line.go:318`), so sessions inherit the private DACL: ~~Q1~~ K3f-r | `TestSessionUsableAfterElevatedCreate` (Windows, default layout); ~~Q1's~~ K3f-r's under `GOBBLE_HOME` | ~~Q1's~~ K3f-r's |
| K3g | sessions | non-Windows | decided | As K3b to K3d with mode 000 | as K3b to K3d on Unix | as K3b |
| K3h | sessions | privacy | decided | Unchanged: session directories stay outside the private DACL (F9); this record does not widen privacy. A later record may | — | — |
| K4a | catalog | absent | decided | Unchanged: no kept listing; created on a write | existing choice tests | none |
| K4b | catalog | unreadable | decided; severity ~~Q4~~ K4b-r (2026-12-22) | Today silent (F10). Reported per ~~Q4~~ K4b-r with D1's text, once per run for the directory; the live listing is unaffected | `TestKeptListingDeniedReported` | restore the silent return: FAIL |
| K4c | catalog | unwritable | decided; severity ~~Q4~~ K4c-r (2026-12-22) | As K4b for `writeKept` | `TestKeptListingWriteDeniedReported` | restore `_ = writePrivate`: FAIL |
| K4d | catalog | another principal | decided | `EnsurePrivateDir`'s "not owned by current user" gains D1's ownership fix; reported per Q4. *(Review 2, 2026-12-22: after P4 the refusal is the SDK's, S3; D1 wraps that error.)* | `TestEnsurePrivateDirForeignOwnerFix` | as K1d |
| K4e | catalog | elevated run | ~~open (Q1)~~ closed by K4e-r, 2026-12-22 | ~~Q1~~ K4e-r | ~~Q1's~~ K4e-r's | ~~Q1's~~ K4e-r's |
| K4f | catalog | non-Windows | decided | As K4b, K4c with mode 000 | as K4b, K4c on Unix | as K4b |
| K5a | global config | absent | decided | Unchanged: `settings.yaml` from the template (`settings.go:209-219`), the `models.json` seed, the others created on first write | existing settings tests | none |
| K5b | global config | unreadable | decided | Each existing error diagnostic or warning gains D1's text (`settings.yaml`, `permissions.json`, `trust.json`, `mcp.json`) | `TestSettingsUnreadableDiagnosticFix`; `TestGlobalConfigFilesUnreadableFix` (table) | skip `Explain` at that site: FAIL |
| K5c | global config | unwritable, a lock included | decided | `gobble config set` and the permission and trust saves already fail with an error; it gains D1's text. The template's warning gains D1's text. The `models.json` seed stays log-only (0079-MADR J7) with D1's text in the record | `TestConfigSetDeniedNamesFix`; `TestSettingsTemplateWarningFix`; `TestModelsJSONSeedLogFix` | as K5b, per site |
| K5d | global config | another principal | decided | As K5b, K5c with the ownership fix | owner cases of K5b, K5c | as K1d |
| K5e | global config | elevated run | decided | The config directory gets no private DACL (it inherits `%APPDATA%`'s ACL, which grants the user); a file an elevated run creates there is owned by Administrators and, by the inherited user entry, still usable. P0 probe 3.6 confirms; a different result is a stop. *(2026-12-22, P0 pass 2, under EV1: confirmed. `settings.yaml`, `permissions.json` and `models.json` created there by the simulated administrator token are owned by Administrators and inherit the user's full-access entry; the harness token reads and appends them and creates `trust.json` beside them.)* Under `GOBBLE_HOME`, as K3f | `TestConfigUsableAfterElevatedCreate` (Windows) | none (unchanged code); the probe's red is its own |
| K5f | global config | non-Windows | decided | As K5b, K5c with mode 000 | on Unix | as K5b |
| K6a | other state | absent | decided | Unchanged | existing tests | none |
| K6b | other state | unreadable or unwritable | decided | Each existing warning or error gains D1's text; the log directory's "no log file" warning too. `<state>/output`'s failure, told to the model today, carries D1's text to the model and is warned once per ~~Q4~~ K6b-r (2026-12-22) | `TestStateFileErrorsCarryFix` (table over the files) | skip `Explain` at that site: FAIL, per site |
| K6c | other state | another principal | decided | As K6b with the ownership fix; `EnsurePrivateDir`'s refusal (`security_windows.go:97-99`, `ensure_unix.go:50-52`) gains it (*review 2:* after P4, the SDK's refusal, S3) | `TestEnsurePrivateDirForeignOwnerFix` | as K1d |
| K6d | other state | elevated run | ~~open (Q1)~~ closed by K6d-r, 2026-12-22 | ~~Q1~~ K6d-r | ~~Q1's~~ K6d-r's | ~~Q1's~~ K6d-r's |
| K6e | other state | non-Windows | decided | As K6b with mode 000 | on Unix | as K6b |
| K6s | `clients.json`, `host-id`, backup | any fault | decided | Current outcomes kept (sign-in goes on without a host id; a client record the SDK cannot read fails the sign-in, `wizard/auth.go:307-311`; the migration's backup failure stays file-only) with D1's text naming the right file. Their protected DACLs are not reached by a directory rewrite (U2): ~~Q1's change applies to `SecurePrivateFile` itself~~ the SDK's file function replaces `SecurePrivateFile` in `writeTemp` (D3, K1e-r; 2026-12-22) | `TestSecuredFilesNameThemselves` (`clients.json` no longer "auth.json:") | restore the "auth.json:" label: FAIL |
| K6f | other state | unwritable, a log path held by another program | decided | As K1g | as K1g, on the log file | as K1g |
| X1 | auth.json unreadable | sign-in chosen anyway (`/login`, `setup`, `auth login`, ACP `--login`) | decided | D5: refused before the wizard; no browser opens; D1's error; nothing saved | `TestSignInRefusedBeforeWizardWhenAuthUnreadable` (wizard fake not called) | remove D5: FAIL |
| X2 | auth.json | becomes unwritable after the browser step | decided | The save's error is D1's, says nothing was saved, and the round ends; a local fault ends `firstRun` (D2) | `TestSignInSaveFailsAfterBrowserEndsLoop` | re-offer after a local fault: FAIL |
| X3 | first run | a sign-in fails for a non-local reason (denied, offline) | decided | Unchanged: the offer repeats (`login.go:327-358`) | existing `firstRun` tests | none |
| X4 | sign-in | gobble store error inside the SDK wizard | decided | D4: returned as it is; text names the path and fix, not "sign-in failed (other)" | `TestSignInReturnsStoreErrorUnwrapped` | wrap it again: FAIL |
| X5 | ACP and `--json` | any K1 to K6 fault | decided | The same D1 text in the error object or the ACP error; nothing on stderr where the surface silences it today (0052-MADR D9) | `TestAuthStatusJSONUnreadableHasFix`; ACP sign-in test | as K1b |
| X6 | any | the same fault met many times in a run | decided | Reported once per path per run. *(2026-12-22, P1 pass 3, from P1's review: "one path" is the path as `filepath.Clean` gives it, so `/a//b`, `/a/./b` and `/a/b` are one; on Windows, whose file names ignore case, it is also case-folded, so `C:\Users\Alice\…` and `c:\users\alice\…` are one. Unix keeps case: `history` and `History` are two.)* | `TestExplainReportsOncePerPath` (*2026-12-22:* each path met under three spellings; a `case-fold` subtest through the system seam) | report every time: FAIL; *2026-12-22:* key on the raw path: FAIL; drop the case fold: the `case-fold` subtest FAILs |
| X7 | any | cause not a permission (disk full, read-only file system) | decided | D1 names the cause; no ownership command | `TestExplainNonPermissionCause` | classify `ENOSPC`/`EROFS` as a permission fault: FAIL |
| X8 | any | message content | decided | Path, action, cause, owner name, fix; never file contents, never a credential | `TestExplainHasNoContents` (a file with a planted secret) | quote the contents: FAIL |
| X9 | SDK | the ACP error kind for a local store failure stays "other" | decided | gobble-only fix (D4). A hand-off is drafted, not filed: an SDK issue proposing a kind for a local credential-store failure; the SDK decides; the owner files it | P5 step: the draft exists in the scratch directory | none (no code) |
| X10 | ACP sign-in | a store fault in the ACP `--login` flow or an ACP client's sign-in | decided | The failure step carries D1's text and the kind `llm.Kind` gives (D4) | `TestACPSignInStoreFaultCarriesFix` | wrap it in `*SignInError` again: FAIL |
| X11 | ACP | a Q4 warning (K2c, K3b, K4b, K4c, K6b) under `gobble acp` | decided | The log file only, as `warnf` does under ACP today (`internal/cli/settings.go:243-251`; 0052-MADR D9); an operation that fails returns D1's text in its ACP error (X5) | `TestACPWarningsLogOnly` | write the warning to stderr: FAIL |
| X2b | sign-in | the browser step succeeded; `clients.json` or `host-id` written, `auth.json` not | decided | They are kept: a later sign-in reuses the issued client (the SDK's 0075-MADR D7); the error says the session was not saved | `TestSignInPartialStateKeptClient` | remove `clients.json` on failure: FAIL |
| A1 | auth.json unreadable | outside the first run: print mode, chat, an ACP prompt, a line session with a provider variable set | decided | The no-credential and authentication messages (`credentials.go:240-256`, `modelflags.go:190-200`) add D1's `auth.json` error when `authJSONError()` is set (F20) | `TestNoCredentialMessageNamesUnreadableAuth` (print, line with a variable, ACP prompt) | skip the addition: FAIL |
| E1 | elevated run | on a fresh home, before this change | ~~open (Q1)~~ closed by E1-r, 2026-12-22 | Today `EnsurePrivateDir` refuses the directories the run itself creates (F19). Q1's options 1 and 2 make it succeed; option 3 exits | `TestElevatedFreshHome` (Windows, real elevated token) | restore the owner-equals-user check: FAIL |
| U2b | upgrade | the rewrite of a directory whose children an elevated run created | ~~open (Q1)~~ closed by U2b-r, 2026-12-22 | Re-applying a directory's DACL pushes inherited entries to its children (`SetNamedSecurityInfo`); a normal run cannot rewrite children owned by Administrators. P0 probe 3.7 measures whether that is an error or silent; under Q1 option 1, a child that could not be rewritten is reported once with Q2's outcome, and the directory's own rewrite stands | `TestUpgradeRewriteChildDenied` (Windows) | treat the child's failure as the directory's: FAIL |
| L1 | lock | absent | decided | Unchanged: created | existing filelock tests | none |
| L2 | lock | held by another live gobble | decided | Unchanged: `*HeldError`, waits under its policy | existing filelock tests | none |
| L3 | lock | unreadable or another principal (a stale lock an elevated run left) | decided | D1's error naming the lock's path and the fix; never deleted by gobble | `TestLockDeniedNamesPathAndFix` | delete the lock: FAIL |
| L4 | lock | an elevated and a normal gobble on one home at once | decided | Both run; what the elevated one creates stays usable by the normal one (~~Q1's outcome~~ L4-r, 2026-12-22); lock contention as L2 | Windows: `TestConcurrentElevatedAndFilteredWriters` | ~~Q1's~~ L4-r's |
| U1 | account | elevated by another account (over-the-shoulder, `runas`) | decided | Its own profile, so its own directories; with `GOBBLE_HOME` or a role variable pointing at another account's files, those are "another principal" (K*d) | `TestExplainOwnership` | as K1d |
| U2 | upgrade | directories that hold 0.13.0's `OWNER RIGHTS` DACL | ~~open (Q1)~~ closed by U2-r, 2026-12-22 | ~~Q1~~ U2-r | ~~Q1's~~ U2-r's | ~~Q1's~~ U2-r's |
| U3 | repair | files an earlier elevated run already locked | ~~open (Q2)~~ closed by U3-r, 2026-12-22 | ~~Q2~~ U3-r | ~~Q2's~~ U3-r's | ~~Q2's~~ U3-r's |
| N1 | non-Windows | `sudo gobble` creating root-owned files | out of scope | The owner's item 3 names Windows. D1's `chown` fix covers the result (K*f, K*d) | — | — |
| N2 | the project `.gobble/` files and the personalities directory | any | out of scope | The user's own files in the project or written by hand; their current errors stand. D1 may be applied later | — | — |

*(Review, 2026-12-22.)* A plant written "drop the fix text" or "as K1b" means: skip `Explain` at that row's own call site
only, so each site's wiring is proven, not the shared helper's. L4's `-race` repeat runs where `-race` runs (P0 step 3.8
checks the Windows host; without cgo there, the repeat runs `-count=50` without `-race` on Windows, and the helper's race
test runs on the Linux machine). *(2026-12-22, P0 pass 2, probe 3.8: `go test -race` builds and runs on the Windows laptop, so
L4-r's repeat runs with `-race` there.)*

### Rulings of 2026-12-22

The owner's rulings, quoted in the dated note at the top, as decided rows. A row ending `-r` closes the open row of the same
name, which is struck through above. "The harness token" is the PLAN's filtered copy of the test's token (PLAN, Rules,
"Elevated tests"); "test copy of 0.13.0's DACL" is a constant kept in a test file for plants and RB1, not in the product.

| Row | Kind | State | Status | Outcome | Test | Plant |
| --- | --- | --- | --- | --- | --- | --- |
| K1e-r | auth.json | elevated run (closes K1e) | decided 2026-12-22 (Q1) | `writeTemp` secures the temporary file with the SDK's file function before its first byte (D3): the owner is the token's user, the one entry the user's. An `auth.json`, `clients.json`, `host-id` or backup an elevated run writes is read and replaced by the same user's normal run | `TestAuthUnreadableAfterElevatedCreate` (Windows, real layout: an elevated write, then a read and a save under the harness token) | `writeTemp` writes the test copy of 0.13.0's DACL: FAIL |
| K2e-r | history | elevated run (closes K2e) | decided 2026-12-22 (Q1) | `<state>` is made private by the SDK's directory function (D3). `history`, created there by an elevated run, is owned by Administrators and inherits the user's entry, so the normal run reads and appends it | `TestHistoryAfterElevatedCreate` (Windows, real layout) | `EnsurePrivateDir` writes the test copy of 0.13.0's DACL: FAIL |
| K3f-r | sessions | elevated run under `GOBBLE_HOME` (closes K3f's open half) | decided 2026-12-22 (Q1) | As K2e-r: the one directory is private through the SDK, so a session directory and file an elevated run creates inherit the user's entry | `TestSessionUnderGobbleHomeAfterElevatedCreate` (Windows) | as K2e-r |
| K4e-r | catalog | elevated run (closes K4e) | decided 2026-12-22 (Q1) | As K2e-r for `<cache>/catalog/` | `TestCatalogAfterElevatedCreate` (Windows, real layout) | as K2e-r |
| K6d-r | other state | elevated run (closes K6d) | decided 2026-12-22 (Q1) | As K2e-r for the logs, the recent-models file, model data and the other K6 files under a private directory; K6s's files as K1e-r | `TestStateFilesAfterElevatedCreate` (Windows, table over K6's files) | as K2e-r, per directory |
| E1-r | elevated run | fresh home (closes E1) | decided 2026-12-22 (Q1) | The SDK's directory function makes the token's user the owner of a directory it has just created, or one the Administrators group owns (S2, S3), so an elevated run on a fresh home secures its own directories and keeps history, the log file and the catalog. `checkPrivateDir`'s owner-equals-user refusal (`security_windows.go:84-99`) goes with it. *(2026-12-22, after P0 pass 2, SDK 0103 W4c: an existing Administrators-owned directory is taken over only when no component of its path is a link; one reached through a link is refused, row E1-l. A directory this run created, as on a fresh home, is not walked, so this row's case is unchanged.)* | `TestElevatedFreshHome` (Windows, elevated SSH session, scratch home in the real layout; *2026-12-22:* the fresh home is created under EV1's simulated administrator token) | replace the SDK call with `os.MkdirAll` followed by 0.13.0's owner-equals-user check (*review 2*: on a fresh home the new directory's owner is Administrators, so it refuses): FAIL |
| U2-r | upgrade | a private directory holding 0.13.0's `OWNER RIGHTS` DACL (closes U2) | decided 2026-12-22 (Q1) | The one-time upgrade rewrite still applies: the directory's next `EnsurePrivateDir`, normal or elevated, rewrites it once to the SDK's form; the user's owner stays. A converged directory is not rewritten again (S5) | `TestUpgradeRewritesOwnerRightsDACL` (Windows: the test copy of 0.13.0's DACL, then `EnsurePrivateDir`, then the DACL has exactly the user's entry) | ~~treat 0.13.0's DACL as converged: FAIL~~ none in gobble (*review 2*: the convergence test lives in the SDK; DEP2's checklist names it, S5) |
| U2b-r | upgrade | a child the rewrite cannot reach (closes U2b) | decided 2026-12-22 (Q1, Q2) | The directory's own rewrite stands. Each child that could not be rewritten is reported once per run (X6) with D1's text, whose fix is `gobble doctor permissions --fix` from an administrator terminal (D6). How a child's failure is told from the directory's is S6; P0 probe 3.7 measures what Windows does. *(2026-12-22, P0 pass 2, probe 3.7: silent. The directory's write returns success and the Administrators-owned children keep 0.13.0's entries, F23.)* *(2026-12-22, after P0 pass 2: the SDK reports no child, SDK 0103 W6; gobble finds a skipped child with `Inspect` after `EnsureDir`, row U2b-w.)* | `TestUpgradeRewriteChildDenied` (Windows) | treat the child's failure as the directory's: FAIL |
| L4-r | lock | an elevated and a normal gobble at once (closes L4's reference to Q1) | decided 2026-12-22 (Q1) | What the elevated run creates in a private directory inherits the user's entry (K2e-r), so the normal run uses it; calls to the SDK's functions on one path from both converge (S11); lock contention as L2 | `TestConcurrentElevatedAndFilteredWriters` (Windows; `-count=50`, `GOMAXPROCS=2`, with `-race` where P0 probe 3.8 found it runs) | as K2e-r |
| U3-r | repair | files an earlier elevated run already locked (closes U3) | decided 2026-12-22 (Q2) | `gobble doctor permissions --fix`, run from an administrator terminal, repairs them (D6; DR1 to DR20). gobble repairs nothing unasked at start | the DR rows' tests | the DR rows' plants |
| K1b-fr-r | auth.json | unreadable, line session start (closes K1b-fr) | decided 2026-12-22 (Q3) | The session opens; no sign-in is offered; one error block names `auth.json`'s path, the cause and, for a permission or ownership cause, the fix `gobble doctor permissions --fix` (D1 as restated; X7; *review 2*). A file that is read but cannot be parsed is K1h. A provider variable's key still works; `/login` and `gobble setup` refuse as X1. The block is shown once per run (X6) | `TestLineStartUnreadableAuthOpensWithOneError` (no offer; one block naming the path and the command; a key from a provider variable still used) | offer sign-in when `authJSONError()` is set: FAIL |
| K1h | auth.json | read, but not parseable | decided 2026-12-22 | *(Review 2, 2026-12-22.)* `authJSONError()` also holds a parse failure (`internal/cli/credentials.go:63-67`, `:75-77`). The line session opens with one error block naming the path and the parse error, and no command (X7). `/login`, `gobble setup` and `auth login` refuse before the wizard (D5) with the same text; gobble does not overwrite a file it cannot parse | `TestLineStartCorruptAuthNoDoctor`; `TestSignInRefusedWhenAuthCorrupt` | name the doctor command: FAIL |
| K2c-r | history | unwritable (closes K2c's severity) | decided 2026-12-22 (Q4) | One warning per path per run on the terminal, naming the path and, for a permission or ownership cause, the doctor command (X7; *review 2*); the session goes on | `TestHistorySaveFailureReported` (two failed saves, one warning, the path and `gobble doctor permissions` in it; a disk-full cause names no command) | drop the command from the warning: FAIL |
| K3b-r | sessions | unreadable directory (closes K3b's severity) | decided 2026-12-22 (Q4) | As K2c-r, per unreadable session directory; the other sessions are listed | `TestListReportsUnreadableSessionDir` | as K2c-r |
| K4b-r | catalog | unreadable (closes K4b's severity) | decided 2026-12-22 (Q4) | As K2c-r, once per run for the directory; the live listing is unaffected | `TestKeptListingDeniedReported` | as K2c-r |
| K4c-r | catalog | unwritable (closes K4c's severity) | decided 2026-12-22 (Q4) | As K4b-r for `writeKept` | `TestKeptListingWriteDeniedReported` | as K2c-r |
| K6b-r | `<state>/output` | unwritable (closes K6b's reference to Q4) | decided 2026-12-22 (Q4) | As K2c-r on the terminal, the command only for a permission or ownership cause; the model is still told, with D1's text | `TestStateFileErrorsCarryFix` (the output row) | as K2c-r |
| X12 | messages | a permission or ownership fault anywhere D1 is used | decided 2026-12-22 (Q2) | The fix text names `gobble doctor permissions --fix`, with "from an administrator terminal opened as your own account (Run as administrator)" for a Windows owner fault (*review 2*: an administrator terminal under another account checks that account's directories, DR16, DR20); Unix's foreign owner names `sudo chown -R <user> "<role dir>"` and `gobble doctor permissions` (D1 as restated; *2026-12-22, P1 pass 3:* the path single-quoted, X14, and a symlink's target named, SL1; *2026-12-22, P1 pass 5:* the role directory named resolved, SL3, and only for a path a registered role directory holds, else no command, SL4). A non-permission cause names no command (X7) | `TestExplainNamesDoctor` (table over causes and both OSes, through P1's seam) | name `icacls` again: FAIL |
| X13 | messages | the error D1's helper returns | decided 2026-12-22 | *(Closes a mapping gap.)* `Explain` wraps the original error with `%w`, so `errors.Is(err, fs.ErrPermission)` and the OS error code still match through D1's text, and a caller that tests the cause (D2's "a local fault ends `firstRun`", D4) keeps working. *(2026-12-22, P1 pass 3, from P1's review: an `err` that already holds an `*Error`, as itself, wrapped by a caller with `%w`, or inside an `errors.Join`, is returned as it is, not as the inner `*Error`, so the caller's wrapping and the join's other errors keep their text and `errors.Is` still matches them.)* | `TestExplainWrapsError` (`errors.Is` on `fs.ErrPermission`, on a not-exist error, and on the Windows code; *2026-12-22:* a wrapped explained error keeps the wrapper's text and chain, a join keeps its other error) | return `fmt.Errorf("%v", err)`: FAIL; *2026-12-22:* return the inner `*Error`: `wraps-wrapper` and `wraps-join` FAIL |
| PV1 | privacy | the private DACL's entries after D3 | decided 2026-12-22 (Q1); restated 2026-12-22 by the owner, "Keep SYSTEM (Recommended)" | ~~Exactly one entry, the user's, as the SDK writes; `SYSTEM`, which 0.13.0 names, is no longer granted. *(Review 2: a consequence of adopting the SDK's entry set; the Q1 prompt did not name `SYSTEM`, so it is listed for the owner at acceptance.)*~~ Exactly two entries, both full access: the user's SID and `NT AUTHORITY\SYSTEM`, on each private directory (inherited) and on each of K6s's files (`auth.json`, `clients.json`, `host-id`, the backups; not inherited), written by the SDK's functions (S15). gobble never appends the entry itself: a tag whose functions do not write it is a DEP2 stop. No other standard user, and not Administrators, gains access; backup tools, indexing and antivirus scans that run as `SYSTEM` still read the folders | `TestPrivateStaysPrivate` (Windows: the DACL of each private directory and of K6s's files is protected and holds exactly the user's entry and the `SYSTEM` entry) | remove the `SYSTEM` entry from the test copy: FAIL; add a third principal: FAIL |
| RB1 | rollback | 0.13.0 runs on a directory with the SDK's DACL | decided 2026-12-22, ~~first wording~~ restated in review 2 | ~~0.13.0's `checkPrivateDir` finds the user as owner, and its `isPrivateDACL` wants the `OW` and `SY` entries (`security_windows.go:152-161`), so it writes its own `OWNER RIGHTS` DACL; the owner is the user, so nothing becomes unreadable.~~ *(Review 2, 2026-12-22.)* 0.13.0 finds the user as owner and the DACL not its own (`security_windows.go:152-161`), and writes its `OWNER RIGHTS` DACL, which propagates to the children. Files the user owns stay usable. A child an elevated run created (owned by Administrators, which K2e-r allows) then inherits `OWNER RIGHTS` alone and is locked to the user again: a rollback after elevated runs brings the old fault back for those children. ~~Accepted, because a rollback returns to the version with the fault; the troubleshooting guide's manual `icacls` route repairs it under 0.13.0, and a later gobble's doctor does~~ *(2026-12-22, owner, "Accept; doctor fixes it (Recommended)":)* Accepted: rolling back re-locks the files an elevated run created, a consequence of returning to the version with the fault (the SDK's DACL carries no `OWNER RIGHTS` entry, with or without `SYSTEM`, so 0.13.0 still rewrites it). The release notes for the SDK-based release say so, and `gobble doctor permissions --fix` after upgrading back repairs those files (DR4); the troubleshooting guide's manual `icacls` route repairs them under 0.13.0 meanwhile. gobble adds no guard against the rollback | `TestRollbackRelocksAdminOwnedChildren` (Windows: a user-owned file and an elevated-created child under the SDK's DACL; a test copy of 0.13.0's check and write; the harness token opens the first and is refused the second) | none (0.13.0's code) |
| DEP1 | dependency | go-llmprovider-sdk | decided 2026-12-22 (Q1) | Raised from v1.35.2 (`go.mod:16`) to **TBD by the SDK's tag**: the first release that exports the owner-permission package. `go.sum` in the same change; no new module. The version is written into this row, dated, when the tag exists. *(2026-12-22, after P0 pass 2: expected to be the next minor after v1.35.2, per the SDK's `0103-MADR-export-the-owner-permission-package.md` D7 (D7 here); still TBD by the tag.)* | the PLAN's dependency gate: `go list -m github.com/maccavelli/go-llmprovider-sdk` prints the tag; `go build ./...` and `GOOS=windows go build ./...` pass | none (a version) |
| DEP2 | dependency | the tag does not meet a row S1 to S15 (S15 and S10 included, 2026-12-22) | decided 2026-12-22 | A stop to the owner naming the unmet row; gobble does not re-implement it beside the SDK's (the owner's Q1 question) | the gate's checklist, one line per S row with the exported name that meets it, in the PLAN's execution record | none |
| DEP4 | dependency | the tag changes more than the export | decided 2026-12-22 | *(Review 2, 2026-12-22.)* The gate diffs `go list -m all` between a clone at the base and the raised tree, records the `go` directive before and after, and reads the SDK's changes from v1.35.2 to the tag. A raised `go` directive, a shared module raised (`golang.org/x/sys`, `x/term`, `authcontract`), or a behaviour change outside the export is listed in the execution record; one that changes gobble's behaviour or its tests is a stop to the owner. *(2026-12-22, after P0 pass 2: the SDK's token store changes in the same tag, SDK 0103 D7; its **Changed** entry is read line by line, row DEP5.)* | the gate's diff and changelog notes in the execution record | none |
| DEP3 | dependency | another record has an uncommitted change to the SDK line of `go.mod` when P4 starts (*review 2:* at `3c1bdfc` that line is committed at v1.35.2 and unchanged in the tree; 0085's records are in progress) | decided 2026-12-22 | P4 waits until no other record's change to that line is uncommitted; a pin already above the tag is kept, not lowered | the gate's re-ground of `go.mod` | none |
| S1 | SDK need | the package | decided 2026-12-22 (Q1) | A public, importable package with the semantics of `llmprovider/internal/ownerperm` at v1.35.2: a directory function (create with parents, then private) and a file function (private before the first byte). Windows: the owner the token's user and ~~one protected entry for that user~~ protected entries for that user and `SYSTEM` (S15), inherited (`OICI`) on a directory, not on a file. Unix: `0o700` and `0o600`, the foreign-owner and symlink refusals | DEP2's checklist; P4's tests | none (the SDK's) |
| S2 | SDK need | elevated fresh home (E1-r) | decided 2026-12-22 | The directory function succeeds in an elevated process on a directory it has just created, whose default owner is the Administrators group, and leaves the user its owner | `TestElevatedFreshHome` | as E1-r |
| S3 | SDK need | an existing directory another principal owns (E1-r, DR6, U1) | decided 2026-12-22 | It takes a directory over (the owner set to the user) only when the owner is the user or `BUILTIN\Administrators`; any other owner is an error naming the path and the owner: the Windows counterpart of the Unix foreign-owner refusal and of gobble's refusal today (`security_windows.go:97-99`). *(2026-12-22, after P0 pass 2, SDK 0103 W4c, its owner's Q5 ruling "Only if no link in the path (Recommended)": the takeover from Administrators also needs every existing component of the path to be no link; one reached through a link is refused with `ErrLink` naming that component, nothing written. gobble's message and the doctor's output say so, rows E1-l and DR22. DEP2's checklist names the SDK test.)* | `TestEnsurePrivateDirForeignOwnerFix` (Windows: owner `NT AUTHORITY\LOCAL SERVICE`, set by the elevated test through `SeRestorePrivilege`; *2026-12-22, P1 pass 3, EV1b:* set on the fixture's own setup thread with exactly that privilege enabled, the step under test run with none) | none in gobble (*review 2*: the SDK's test, named in DEP2's checklist) |
| S4 | SDK need | a reparse point or non-directory leaf (K4d, K6c) | decided 2026-12-22 | The directory function refuses a leaf that is a symlink, a junction or another reparse point, or not a directory, on Windows as on Unix (gobble's checks, `security_windows.go:71-82`) | `TestEnsurePrivateDirRejectsReparsePoint` (Windows junction); `TestEnsurePrivateDirRejectsSymlink` (Unix, existing) | none in gobble (*review 2*: the SDK's test, named in DEP2's checklist) |
| S5 | SDK need | a converged directory (U2-r) | decided 2026-12-22 | No write when the owner is the user and the DACL is already the private form, compared as a set of entries, not as a string (`security_windows.go:107-136`: Windows rewrites aliases and adds flags). 0.13.0's `OWNER RIGHTS` DACL is not converged. gobble calls it on every run and every catalog write, and a write propagates through the tree | the SDK's own test, named in DEP2's checklist; `TestUpgradeRewritesOwnerRightsDACL` | none (the SDK's) |
| S6 | SDK need | a child the directory's write cannot reach (U2b-r) | decided 2026-12-22 | The caller can tell a child's failure from the directory's own, and the directory's write stands. P0 probe 3.7's result goes to the SDK's record. *(2026-12-22, P0 pass 2: `SetNamedSecurityInfo` returns success and skips such a child silently, F23; the SDK's record decides how it detects one.)* *(2026-12-22, after P0 pass 2: the SDK's owner ruled its Q2 "Leave to gobble", SDK 0103 W6: the SDK walks no tree and reports no child, and its success does not mean every child was reached. This need is met in gobble, not by the export: row U2b-w. DEP2's checklist line for S6 names U2b-w and the SDK's W6, and an export with no child report is not a stop.)* | `TestUpgradeRewriteChildDenied` | as U2b-r |
| S7 | SDK need | a read-only inspection of one path (DR3, K1g) | decided 2026-12-22 | Changing nothing: the owner (its SID; the account name when it resolves; "cannot be read" when `READ_CONTROL` is refused), whether the DACL is the private form, telling a directory's form (inherited) from a file's (not inherited) (*review 2*), whether the path is a reparse point; on Unix the owner uid and mode. gobble uses it for the doctor report and, after `fsx`'s retries (F18), to tell an ownership fault from another program holding the file | `TestDoctorReportOnlyChangesNothing`; `TestReplaceHeldSaysAnotherProgram` | as DR3, K1g |
| S8 | SDK need | a repair of one existing path (DR4, DR5) | decided 2026-12-22 | Sets the owner to the token's user; for a directory gobble keeps private, also the private DACL; for a file gobble secures one by one (K6s), the file form; for any other entry the owner only, its ACL left. Which of the three applies is the caller's to say (an argument, or three functions): the SDK cannot know gobble's private list (*review 2*). Never follows a reparse point; refuses an owner S3 refuses. *(2026-12-22, P0 pass 2: an owner-only write on an entry holding an inherited `OWNER RIGHTS` entry makes that entry inherit-only and locks the user out, F22; with DR4, put to the owner.)* *(2026-12-22, after P0 pass 2, the owner's ruling, row DR21: the repair of a directory on the private list writes the owner and the private DACL even when the directory is already in that form, so its children re-inherit; `EnsureDir` keeps S5's no-write. The owner-only repair may write the owner alone and may leave an inherited `OWNER RIGHTS` entry inherit-only, as SDK 0103 W8h's draft says: accepted, because DR21 re-applies the parent's DACL ~~after its entries' owners~~ *(2026-12-22, P1 pass 3, the owner's "Folder first, then owners (Recommended)":)* before its entries' owners, so no entry below a private directory still holds an inherited `OWNER RIGHTS` entry when its owner is written (F22, case i7, green with every privilege disabled). A tag whose directory repair skips a converged directory, with no way for the caller to ask for the write, is a DEP2 stop.)* | `TestDoctorFixElevatedRepairsScratchHome`; `TestDoctorFixNotElevatedNamesElevatedCommand` | as DR4, DR5 |
| S9 | SDK need | errors (D1, X7, DR5) | decided 2026-12-22 | Every error wraps the OS error with `%w`, so `errors.Is` matches `fs.ErrPermission` and `ERROR_ACCESS_DENIED`, and names the path; the directory creation's error included | `TestExplainOwnership` (the real Windows case); *review 2:* `TestSDKAccessDeniedReachesExplain` (Windows, under the harness token: `EnsurePrivateDir` on an Administrators-owned directory and `writeTemp` in it return D1's text with the doctor command) | skip `Explain` on the SDK's error at `EnsurePrivateDir`: FAIL |
| S10 | SDK need | Unix privacy | decided 2026-12-22 | The directory function on an existing directory removes all group and other access (`0o077`, as `ensure_unix.go:53-64` does), not only write (`0o022`, `ownerperm_unix.go:38-40`), or offers that mode. Without it gobble's private Unix directories become readable by other users | `TestEnsurePrivateDirRepairsMode` (existing: `0o755` becomes `0o700`) | none (the SDK's) |
| S11 | SDK need | concurrent callers (L4-r) | decided 2026-12-22 | Calls on one path from an elevated and a normal process converge, with no partial descriptor; the normal one may get S9's access-denied error | `TestConcurrentElevatedAndFilteredWriters` | as L4-r |
| S12 | SDK need | the file function's shape (F18, K1g, D5) | decided 2026-12-22 | It secures a file gobble created and still holds, before its first byte. gobble keeps its own temporary file and `fsx.ReplaceFile` with its retries (F18); the export need not write or replace files | `TestSignInRefusedBeforeWizardWhenAuthUnwritable`; `TestReplaceHeldSaysAnotherProgram` | none (the SDK's) |
| S13 | SDK need | the current user (DR16) | decided 2026-12-22 | The token user's SID, and its account name when it resolves, so the doctor's first line, DR20's `icacls` line and D1's text name the user with no new token reader in gobble (*review 2:* `currentUserSID` stays for `FileIsOwnerOnly`, `security_windows.go:47-61`) | `TestDoctorNamesAccountAndDirs` | as DR16 |
| S14 | SDK need | no new module | decided 2026-12-22 | The export adds no module requirement to gobble beyond what v1.35.2 brings (the SDK's 0015-MADR D2: standard library only) | DEP1's gate: `go mod graph` before and after | none |
| S15 | SDK need | the `SYSTEM` entry (PV1) | decided 2026-12-22 (owner, "Keep SYSTEM (Recommended)") | The directory function and the file function write a full-access `NT AUTHORITY\SYSTEM` entry next to the user's, protected, inherited on a directory and not on a file, and the converged test (S5) compares both entries. gobble's step 0 checks it against the tag like S1 to S14; unmet, it is a stop with options (DEP2), and gobble never appends the entry itself. The SDK's record decides the API | DEP2's checklist (the exported name or SDK test that meets it); `TestPrivateStaysPrivate` | none in gobble (the SDK's); the PV1 plant covers the result |
| UX1 | Unix | the private directories after D3 | decided 2026-12-22 (owner, "Move Unix too (Recommended)") | On Unix, `EnsurePrivateDir` calls the SDK's directory function and `ensure_unix.go`'s own checks go (D3). A tag that only clears group and other write (`0o022`) and not all group and other access (`0o077`, S10) is a DEP2 stop; gobble does not keep its own Unix code beside the SDK's | `TestEnsurePrivateDirRepairsMode` (existing: `0o755` becomes `0o700`); `TestEnsurePrivateDirRejectsSymlink` (existing) | replace the SDK call with one that clears `0o022` only: `TestEnsurePrivateDirRepairsMode` FAILs |
| DR1 | doctor | what it checks | decided 2026-12-22 (Q2) | The four role directories as this process resolves them (`appdirs.System`), each once (under `GOBBLE_HOME` they are one; *review 2:* a role directory inside another is walked once, as part of the outer), and every entry below them, without following a symlink, junction or other reparse point. A role directory that does not exist is reported "absent, nothing to check". No argument names a path | `TestDoctorScansRoleDirsOnly` (an entry beside the role directories, with the same fault, is neither reported nor changed) | walk the role directories' parent: FAIL |
| DR2 | doctor | a role directory that reaches outside gobble | decided 2026-12-22, widened in review 2 | A role directory is refused before anything is read (exit 2, the variable that set it named, nothing changed) when it is a volume root; equals, or is an ancestor of, the user's home or profile directory or a platform base (`%APPDATA%`, `%LOCALAPPDATA%`, an XDG base), or an ancestor of a base (`%USERPROFILE%\AppData`); or lies inside a system tree (Windows: `%SystemRoot%`, `%ProgramFiles%`, `%ProgramFiles(x86)%`, `%ProgramData%`; Unix: `/etc`, `/usr`, `/bin`, `/sbin`, `/lib`, `/boot`, `/System`, `/Library`). The bases are read for the guard even when `GOBBLE_HOME` or the role variables mean `Resolve` does not need them; when neither the home directory nor the bases can be read, the command is refused, exit 2, "cannot tell where your home is". A directory elsewhere (another drive) is allowed. A positional argument is a usage error, exit 2. *(2026-12-22, P2 pass 1, RG1: the volume-root and system-tree part is RG1's guard, `fsaccess.CheckRoleDir`, applied to the resolved path and to each tree resolved; the doctor calls it, so there is one guard.)* *(2026-12-22, P2 pass 2, RG3: that guard's macOS data-volume rule is the doctor's too; P5's `TestDoctorRefusesBroadRoleDir` calls `CheckRoleDir` and adds no list of its own.)* | `TestDoctorRefusesBroadRoleDir` (table through the `readBase` and home seams: the profile, `AppData`, a base, a volume root, a system tree, unreadable bases; a sentinel file in each is unchanged) | drop any one guard: its case FAILs |
| DR3 | doctor | without `--fix` | decided 2026-12-22 | One line per problem, `<path>: <cause>` in D1's words with the owner's name or SID; the last line names `gobble doctor permissions --fix` and, when a Windows owner problem is listed, "from an administrator terminal". Nothing changes. Problems: an owner that is not the user or cannot be read, except DR19's notices; a private directory or K6s file without the private form; a read-only attribute on a file gobble writes; on Unix a missing `u+rw`/`u+rwx`, or group or other access on a private directory. Exit 0 with "no problems found" and the directories checked; exit 1 when a problem is listed | `TestDoctorReportOnlyChangesNothing` (owners, descriptors and modes equal before and after) | repair without `--fix`: FAIL |
| DR4 | doctor | `--fix` with the rights to take ownership (Windows, elevated) | decided 2026-12-22 | Each entry owned by the Administrators group, or by the user without the private form where gobble keeps it private, is repaired (S8): the owner becomes the token's user; the directories on `appdirs`' private list get the SDK's entry, which their children inherit; *(review 2, 2026-12-22)* K6s's files (`auth.json`, `clients.json`, `host-id`, the backups) get the SDK's file form; other entries keep their ACL; a file's read-only attribute is cleared. One line `repaired: <path>` each; exit 0 when no problem is left. It never creates, deletes or renames a file, never writes contents, and takes no gobble lock. *(2026-12-22, P0 pass 2: F22 and F23 leave a case this row does not decide, a child holding 0.13.0's inherited `OWNER RIGHTS` entry below a private directory already in the SDK's form; put to the owner, PLAN execution record "P0, pass 2".)* *(2026-12-22, after P0 pass 2, the owner, "Always rewrite the dir's DACL (Recommended)": decided as row DR21, which sets the order of this row's writes.)* | `TestDoctorFixElevatedRepairsScratchHome` (Windows, elevated SSH session, a scratch home in the real layout seeded with elevated-created files, *2026-12-22:* seeded and repaired under EV1's simulated administrator token; afterwards the harness token opens every file, the file set and contents are unchanged, K6s's files hold the file form, and a second report-only run exits 0) | skip setting the owner: FAIL; leave K6s's 0.13.0 DACL: FAIL |
| DR5 | doctor | `--fix` without those rights (not elevated) | decided 2026-12-22 | Entries it can change are repaired; each it cannot is `not repaired: <path>: <cause>`; the last line is "run this from an administrator terminal opened as your own account (Run as administrator): gobble doctor permissions --fix", followed by DR20's line for an account that cannot run as administrator; exit 1. gobble does not test for elevation: it acts on the access-denied error (S9) | `TestDoctorFixNotElevatedNamesElevatedCommand` (Windows, under the harness token) | drop the last line: FAIL |
| DR6 | doctor | an entry another account owns | decided 2026-12-22 | An owner that is not the user and not the Administrators group is reported "owned by <account>; gobble does not take another account's files" and never changed, with or without `--fix`; exit 1 (S3) | `TestDoctorLeavesOtherAccountsEntries` (Windows: owner `NT AUTHORITY\LOCAL SERVICE`, *2026-12-22, EV1b:* set on the fixture's setup thread with only `SeRestorePrivilege` enabled, the doctor run with none; Unix: the owner seam) | take it: FAIL |
| DR7 | doctor | Unix | decided 2026-12-22 | An owner that is not the uid is reported with `sudo chown -R <user> "<role dir>"` and never changed (N1). `--fix` on the user's own entries restores `u+rw` on files, `u+rwx` on directories and `0o700` on the private directories (S10); exits as DR3 and DR5 | `TestDoctorUnixModes` (Linux and macOS; skipped as root, with the reason printed) | skip the private directories' `0o700`: FAIL |
| DR8 | doctor | a link below a role directory | decided 2026-12-22 | A symlink, junction or other reparse point is neither followed nor changed nor reported; a directory on the private list that is one is reported, as `EnsurePrivateDir` refuses it | `TestDoctorDoesNotFollowLinks` (a link to an outside directory with a fault; the outside is unchanged and unreported) | follow links: FAIL |
| DR9 | doctor | an entry vanishes during the walk, or a gobble session runs on the same home | decided 2026-12-22 | A vanished entry is skipped without a line; a running gobble is neither stopped nor waited for. A file another program holds so that its descriptor cannot be changed is `not repaired` with "another program may be holding it" (K1g's words), exit 1 | `TestDoctorEntryVanishes` (a seam between listing and checking); `TestDoctorFixWithFileHeldOpen` (Windows) | report the vanished entry: FAIL |
| DR10 | doctor | interrupted | decided 2026-12-22 | Ctrl-C stops between entries; what was repaired stays repaired; exit 130 (`exitForSignal`); a second run converges | `TestDoctorFixInterruptedConverges` (a seam cancels after the first repair) | ignore the cancel: FAIL |
| DR11 | doctor | output and exit codes | decided 2026-12-22 | Report lines go to stdout; an error that stops the command (the directories cannot be resolved) is `Error: …` on stderr, exit 1. Exits: 0 no problem left; 1 a problem remains, or the command failed; 2 usage or DR2's refusal; 130 interrupted | `TestDoctorExitCodes` (table) | swap exit 1 and 2: FAIL |
| DR12 | doctor | `--json` | out of scope | Not asked; a later record may add a `--json` form, as `auth status` has | — | — |
| DR13 | doctor | help and completion | decided 2026-12-22 | `gobble doctor --help` lists `permissions`; `gobble doctor permissions --help` says what it checks, that it changes nothing without `--fix`, and that taking ownership on Windows needs an administrator terminal. Shell completion offers `doctor`, `permissions` and `--fix` | `TestDoctorHelp`; the completion tests' command list | drop the administrator sentence: FAIL |
| DR14 | doctor | where its tests run | decided 2026-12-22 | Every doctor test uses a scratch home under the test's temporary directory, in the real layout (PLAN, Rules), never any account's gobble directories; the Windows cases run on a Windows host through `run-on-host --need windows`, the elevated case in its elevated SSH session (*2026-12-22:* under EV1's simulated administrator token, F21) | `make check-test-isolation`; the Windows runs in the PLAN's execution record | — |
| DR15 | doctor | ACP and print mode | decided 2026-12-22 | A standalone command only: no ACP method and no slash command runs it; D1's messages name it (X12) | `TestDoctorHelp` (the command list) | — |
| DR16 | doctor | which account | decided 2026-12-22 | The first line names the account the token runs as and the directories checked, so a run under another account's credentials (U1) shows that it checked that account's directories. The owner it sets is always the token's user | `TestDoctorNamesAccountAndDirs` | omit the account: FAIL |
| DR17 | doctor | where the user learns of it | decided 2026-12-22 | D1's messages (X12) and the troubleshooting guide, which also gives the manual `icacls` route | X12's test; the guide's review in the PLAN's docs phase | as X12 |
| DR18 | doctor | gobble's own start-up and end steps | decided 2026-12-22 | *(Review 2, 2026-12-22.)* `run()` loads model data and migrates `auth.json` before the command runs, and logs through the lazy log, which runs `EnsurePrivateDir` on the log directory (`internal/cli/main.go:92-104`, `:115`, `:382-416`, `:513-518`). For `doctor permissions` none of that runs: it is a log-free command (`logFree`), `migrateAuth` skips it, it opens no log file, starts no listing and touches no gobble file but through its own walk. So without `--fix` nothing in the role directories changes, and with `--fix` only the repairs DR4 decides happen | `TestDoctorReportOnlyChangesNothing`, run through `Main` on a scratch home holding a 0.13.0 DACL and an un-migrated `auth.json` (both unchanged after it); `TestDoctorOpensNoLog` | take `doctor` out of `migrateAuth`'s skip: FAIL; out of `logFree`: FAIL |
| DR19 | doctor | an entry the Administrators group owns, outside the private list, that the user can still use (K3f, K5e) | decided 2026-12-22; confirmed by the owner 2026-12-22, "Notice only (Recommended)" | *(Review 2, 2026-12-22; the owner's ruling: reported as a notice, `--fix` still repairs it, exit 0 if nothing else is wrong.)* A notice, not a problem: a line `owned by Administrators (usable; --fix makes you the owner): <path>`, which does not change the exit code; `--fix` sets its owner to the user and leaves its ACL; the exit is 0 when nothing else is wrong, with or without `--fix`. Without this, every elevated run would leave the command at exit 1 | `TestDoctorNoticeForUsableAdminOwned` (Windows: an elevated create under the real layout's non-private data directory; report-only exits 0 with the notice; `--fix` makes the user the owner) | count the notice as a problem: FAIL |
| DR20 | doctor | a role directory another account owns, or a user who cannot run as administrator (U1) | decided 2026-12-22 | *(Review 2, 2026-12-22.)* When the owner of a role directory itself is an account other than the token's user and not the Administrators group, nothing below it is taken (DR6) and the line says "these are <account>'s directories; run gobble as that account". DR5's last line adds, for an account that cannot run as administrator: "if your account is not an administrator, ask one to run: icacls "<role dir>" /setowner *<your SID> /T /C", with the absolute path and your SID; never a run of the doctor under the administrator's account, which would make that account the owner (DR16) | `TestDoctorRefusesOtherAccountsRoleDir`; `TestDoctorFixNotElevatedNamesElevatedCommand` (the `icacls` line) | drop the `icacls` line: FAIL |

### Rulings of 2026-12-22, P0 pass 2

The owner's rulings on P0 pass 1's two stops (PLAN execution record, "P0, pass 1"), quoted. Stop 1: "Simulate in the probe
(Recommended)". Stop 2: "Rows for all five". **K7** is a new file kind: the `<config>` prompt inputs, files the user writes in
gobble's config directory and gobble only reads (the context file, `SYSTEM.md`, `APPEND_SYSTEM.md`, `skills/`, `prompts/`); the
project's copies stay N2's.

**The rule these rows follow.** Each outcome is the record's existing pattern, not a new one: D1 ("each call site keeps its
current severity unless a row says otherwise; a site that is silent today gains the warning its row decides"), K5b's "each
existing error diagnostic or warning gains D1's text", and the Q4 ruling as K2c-r states it, one warning per path per run
naming the path and, for a permission or ownership cause only, `gobble doctor permissions` (X7: no command otherwise; X6: once
per path per run). For the prompt inputs that warning is the session's existing one, `prompt: a file was not used`
(`acpserver/sysprompt.go:215-232`: a WARN record, which a terminal shows as `Warning: …`, and the session's ACP warning
notice, once per path and reason per session); under `gobble acp` nothing goes to stderr (X11). An absent file is unchanged in
every row. Under the real layout the config directory is not private, so an elevated run's files there stay usable (K5e,
confirmed by P0 pass 2 probe 3.6, `models.json` included).

| Row | Kind | State | Status | Outcome | Test | Plant |
| --- | --- | --- | --- | --- | --- | --- |
| EV1 | tests | the elevated creator in every Windows test (Stop 1) | decided 2026-12-22 (owner, "Simulate in the probe (Recommended)") | A key-based OpenSSH session's elevated token has the user as its default owner (F21), so no test relies on it to create Administrators-owned objects. The elevated creator is a thread token: a duplicate of the session's elevated token (`ImpersonateSelf`) whose default owner (`TokenOwner`) is set to `BUILTIN\Administrators`, which that token holds as an owner group, used on a locked OS thread, as an interactive "Run as administrator" token creates. Each such test checks that an object it created is owned by Administrators before it asserts anything else, so a creator that falls back to the user fails instead of passing vacuously. The harness token (the non-elevated user) is unchanged (PLAN, Rules, "Elevated tests"). P0 pass 2's probes ran under it. *(2026-12-22, P1 pass 3: every privilege disabled on both threads, row EV1a; the foreign-owner fixture's one exception, row EV1b.)* | `TestElevatedCreatorOwnsAsAdministrators` (Windows: the helper's thread token reports the default owner Administrators and a file it creates is owned by Administrators); each elevated test's own owner check | drop the `TokenOwner` write from the helper: `TestElevatedCreatorOwnsAsAdministrators` FAILs, and each elevated test FAILs at its owner check, not later |
| K5g | `<config>/models.json`, read (K5 named only the seed) | unreadable or another principal; non-Windows by mode 000 | decided 2026-12-22 (owner, "Rows for all five") | Each existing surface gains D1's text, its severity kept: the run's warning "cannot be read, so it is ignored" (`internal/cli/modelsjson.go:95-103`; once per path per process through `modelsJSONs.byPath`, `:68-82`); `config validate`'s error diagnostic (`internal/cli/config.go:349`, `:366-371`, the loop K5b already widens); `auth status`'s error, text and `--json` (`internal/cli/auth.go:566`; X5). Shell completion stays silent (`internal/cli/completion.go:159`): its output is the shell's candidate list, and the next run warns. A parse error is not a file-access fault and is unchanged. A FIFO or other non-regular file is a cause that is not a permission: named, no command (X7) | `TestModelsJSONUnreadableNamesFix` (the warning, `config validate`, `auth status` and `--json`, each naming the path and `gobble doctor permissions`; the seam on Windows, mode 000 on Unix, skipped as root with the reason printed); `TestCompletionModelsJSONUnreadableQuiet`; `TestModelsJSONRefusesFIFO` (existing: still "not a regular file", no command) | skip `Explain` at each of the three sites: its case FAILs; warn from completion: `TestCompletionModelsJSONUnreadableQuiet` FAILs |
| K7a | `<config>` context file (`AGENTS.override.md`, `AGENTS.md`, `AGENTS.MD`, `CLAUDE.md`, `CLAUDE.MD`) | unreadable or another principal; non-Windows by mode 000 | decided 2026-12-22 (owner, "Rows for all five") | For the config directory's candidates (`prompt/context.go:41-57`, reached through `acpserver/sysprompt.go:75` and `acpserver/minionsession.go:202`): a `Stat` error other than not-exist (`:45`, silent today) and a read error (`:49`, "could not read: <err>" today) are one diagnostic each carrying D1's text, through the session's existing warning; the next candidate is tried, as today. The project's and the nested context files keep today's behaviour (N2) | `TestConfigContextFileUnreadableFix` (the config directory's `AGENTS.md` refused through the `readFile` seam and a new `Stat` seam, and by mode 000 on Unix: one diagnostic naming the path and `gobble doctor permissions`, none for a cause that is not a permission; its `CLAUDE.md` still loads; a project file's same fault keeps today's text) | skip `Explain` at `:49`: FAIL; restore the silent skip at `:45`: the `Stat` case FAILs |
| K7b | `<config>/SYSTEM.md`, `<config>/APPEND_SYSTEM.md` | unreadable or another principal | decided 2026-12-22 (owner, "Rows for all five") | Today any read error is treated as no file, silently (`prompt/context.go:171-181`), so an unreadable `SYSTEM.md` replaces the user's prompt with gobble's own without a word. The fallback stays (gobble's own text; no appended text); a read error other than not-exist adds one diagnostic with D1's text, which `SystemFiles` returns with its others (`acpserver/sysprompt.go:59`) for the session's existing warning. The project's copies are N2's | `TestConfigSystemFilesUnreadableFix` (each name refused through the seam: the fallback is used, one diagnostic names the path and the command; absent: no diagnostic) | restore the silent `return ""`: FAIL |
| K7c | `<config>/skills/`: the directory, an ignore file in it, a subdirectory or entry, a skill file | unreadable or another principal | decided 2026-12-22 (owner, "Rows for all five") | For the config directory's source only (`acpserver/sysprompt.go:139-141`): the directory's `Stat` and `ReadDir` errors, an ignore file's read error and an entry's `Stat` error (`skill/skill.go:93`, `:125`, `:129`, `:134`, `:144`; silent today) become one diagnostic each with D1's text, not-exist excepted; a skill file's read error (`:172`, the OS text today) carries D1's text; the rest of the directory is still read. Through `skills`' existing warning (`acpserver/sysprompt.go:145-155`). `Expand`'s read (`:267`) keeps its error, with D1's text. The project's sources and `~/.agents/skills` (not a gobble directory) keep today's behaviour (N2). *(2026-12-22, after P3 pass 1, the owner's "Amend the row (Recommended)": `skill.Expand` discards its read's error by design, `skill/skill.go:267` at `2851de8` (`return text, false`: an unreadable skill expands to nothing), so "keeps its error, with D1's text" does not apply to that read; it is unchanged. A refused skill file is still noted, with D1's text, by the scan's read above.)* | `TestConfigSkillsUnreadableFix` (table: the directory, an ignore file, a subdirectory, a `SKILL.md`; one diagnostic each naming the path and the command; the same fault in a project source stays as today) | skip `Explain` at a site: its case FAILs; report the project source's fault: its N2 case FAILs |
| K7d | `<config>/prompts/`: the directory, an ignore file, a template | unreadable or another principal | decided 2026-12-22 (owner, "Rows for all five") | As K7c for the config directory's prompts (`acpserver/sysprompt.go:174-177`, noted at `:190`): an ignore file's read error, `ReadDir`'s and an entry's `Stat` error (`prompt/template.go:79`, `:83`, `:94`; silent today) become one diagnostic each with D1's text; a template's read error (`:105`, the OS text today) carries D1's text. The project's `.gobble/prompts` keeps today's behaviour (N2) | `TestConfigPromptsUnreadableFix` (table as K7c) | as K7c |

### Rulings of 2026-12-22, after P0 pass 2

The owner's ruling on P0 pass 2's stop (PLAN execution record, "P0, pass 2", "Decision needed"), quoted: "Always rewrite the
dir's DACL (Recommended)". The SDK's record is go-llmprovider-sdk `0103-MADR-export-the-owner-permission-package.md`, an
uncommitted draft read on 2026-12-22; "SDK 0103" below cites it, its rows by their names there (W4c, W4f, W4g, W6, W8h, D7),
and its owner's rulings as it quotes them (Q2 "Leave to gobble", Q4 "One strict pair for all", Q5 "Only if no link in the path
(Recommended)") or as relayed by the coordinator (Q6, "Refuse hard links; accept lock risk"). The SDK's names (`EnsureDir`,
`Inspect`, `Repair`, `FormDir`, `FormFile`, `FormNone`, `WithSystem`, `ErrLink`) are that draft's; the tag decides them, and
DEP2's checklist maps each row below to the name the tag exports. Every Windows test here runs under EV1's simulated
administrator token for the elevated side and the harness token for the user, in the real layout (PLAN, Rules).

**For SDK 0103's Q7 (its row W8h).** DR21 is gobble's answer, and the SDK's record may cite it as "gobble-cli
`0092-MADR-file-access-errors-and-elevated-windows-runs.md` DR21": ~~gobble repairs the entries below a private directory first,
then always re-applies that directory's private DACL~~ *(2026-12-22, P1 pass 3, the owner's "Folder first, then owners
(Recommended)":)* gobble always re-applies a private directory's DACL first, then repairs the entries below it, so gobble does not need `Repair(FormNone)` to keep an inherited `OWNER
RIGHTS` entry effective; W8h's draft (owner only, one write, no promise about the DACL) is what gobble expects. What gobble
needs instead is that the directory repair writes even when the directory is converged (S8 as amended). *(2026-12-22, P1
pass 3, a correction: the first answer gave the order entries first, directory last. That order is case i6, which fails
from a token with every privilege disabled, as a real "Run as administrator" token has them (F22 as corrected; row EV1a).
The order is now directory first (case i7, green with none). The corrected note for the SDK record's author is the same
scratch file, `answer-for-sdk-q7.md`, with a dated correction.)*

| Row | Kind | State | Status | Outcome | Test | Plant |
| --- | --- | --- | --- | --- | --- | --- |
| DR21 | doctor | `--fix` on a directory on `appdirs`' private list, already in the SDK's form or not, whose entries hold 0.13.0's inherited `OWNER RIGHTS` entry (F22, F23; the owner's own path: a normal run converged the directory and skipped its Administrators-owned children) | decided 2026-12-22 (owner, "Always rewrite the dir's DACL (Recommended)"); order amended 2026-12-22, P1 pass 3 (owner, "Folder first, then owners (Recommended)") | ~~For each private directory it walks, `--fix` first repairs the entries below it as DR4 says: each Administrators-owned entry's owner becomes the user (the owner-only repair, `Repair(FormNone)`), K6s's files get the file form. Then it always re-applies the directory's private access list, the user's SID and `SYSTEM` (PV1), with the owner the user (`Repair(<dir>, FormDir, WithSystem())`), written even when the directory is already in that form, so every child re-inherits the user's and `SYSTEM`'s entries in place of 0.13.0's `OWNER RIGHTS` entry, whether or not an owner write has just turned it inherit-only (F22; P0 pass 2, case i6).~~ *(2026-12-22, P1 pass 3: that order is case i6, which fails with every privilege disabled, F22 as corrected.)* For each private directory it walks, `--fix` first re-applies the directory's private access list, the user's SID and `SYSTEM` (PV1), with the owner the user (`Repair(<dir>, FormDir, WithSystem())`), written even when the directory is already in that form, so every child re-inherits the user's and `SYSTEM`'s entries in place of 0.13.0's `OWNER RIGHTS` entry before any owner write below it (F22; P0 pass 2 and P1 pass 2, case i7, green with every privilege disabled). Then it repairs the entries below it as DR4 says: each Administrators-owned entry's owner becomes the user (the owner-only repair, `Repair(FormNone)`), K6s's files get the file form. A private directory nested in another is re-applied before the entries below it too, so the walk's order is each directory before its own entries. The write is made from the token `--fix` runs under; from an elevated one it reaches Administrators-owned children (F23). One forced write per private directory per `--fix` run. Under the harness token (DR5) the same write is made; children it cannot reach stay `not repaired` and DR5's last line stands. Without `--fix` nothing is written (DR3). Outside the private list gobble's layout holds no `OWNER RIGHTS` entry (0.13.0 wrote one only in the private DACL and on K6s's files, which get the file form), so DR4's and DR19's owner-only repairs there are unaffected. Needs of the SDK: S8 as amended | `TestDoctorFixRederivesConvergedPrivateDir` (Windows: `<state>` given the test copy of 0.13.0's DACL; `history` and a subdirectory with a file in it created under EV1's token, their owner checked to be Administrators; `EnsurePrivateDir(<state>)` under the harness token converges `<state>`, and the harness token is still denied `history` (F23, asserted); then `--fix` under EV1's token; afterwards every entry's owner is the user, `Inspect` reports `<state>` in the directory form, the harness token opens, appends and `OpenHistory`s `history`, lists the subdirectory and reads its file, and a second report-only run exits 0; *2026-12-22, P1 pass 3:* both tokens with every privilege disabled, EV1a) | skip the directory's re-apply when `Inspect` reports it already in the form: FAIL (the harness token denied `history`); repair the directory owner-only instead: FAIL; *2026-12-22, P1 pass 3:* repair the entries before the directory: FAIL (the harness token denied `history`, case i6) |
| U2b-w | upgrade | how gobble finds a child the directory's rewrite skipped (S6, U2b-r), now that the SDK reports none (SDK 0103 W6, its Q2 "Leave to gobble") | decided 2026-12-22 | `EnsureDir`'s success does not mean every child was reached (F23). So `EnsurePrivateDir` reads the directory with `Inspect(<dir>, WithSystem())` before it calls `EnsureDir`. When the directory was not already in the private form (absent, 0.13.0's DACL as in U2-r, or a DACL 0.13.0 wrote back after a rollback, RB1), after `EnsureDir` succeeds it walks the directory's tree without following a link and runs `Inspect` on each entry. An entry whose descriptor the token cannot read (`Info.Unreadable`, SDK 0103 W7b), or a subdirectory it cannot list, is a child the rewrite skipped: reported as U2b-r says, once per path per run (X6), with D1's text and `gobble doctor permissions --fix` from an administrator terminal; under ACP the log file only (X11). The directory's own rewrite stands and `EnsurePrivateDir` returns no error for it. A directory already in the form is not walked, so a normal run pays one `Inspect` per call; a skipped child met in a later run is reported by its own site's D1 text (K2b, K4b, K6b) and by the doctor (DR3). From an elevated token the write reaches every child (F23), and the walk finds none | `TestUpgradeRewriteChildDenied` (Windows: `<state>` with the test copy of 0.13.0's DACL; `history` and a subdirectory created under EV1's token, owner checked; `EnsurePrivateDir` under the harness token returns no error, `<state>` is in the SDK's form, one warning names `history` and one the subdirectory, each with the doctor command; a second call in the same run adds none); `TestEnsurePrivateDirConvergedNotWalked` (a walk-counting seam: a directory already in the form is not walked; one not in it is walked once) | drop the walk after `EnsureDir`: `TestUpgradeRewriteChildDenied` FAILs (no warning); walk a converged directory: `TestEnsurePrivateDirConvergedNotWalked` FAILs |
| E1-l | elevated run | an existing private directory owned by Administrators, a component of whose path is a junction, symlink or other reparse point (SDK 0103 W4c, its Q5 "Only if no link in the path (Recommended)"; E1-r, S3) | decided 2026-12-22 | The SDK refuses the takeover before any write, an error naming the linked component and matching `ErrLink`; the directory's owner and DACL are unchanged. gobble neither retries nor resolves the link. `EnsurePrivateDir`'s error carries D1's text with a cause of its own, "reached through a link": it names the directory and the linked component, says that gobble does not take over a directory reached through a link, and gives the fix: set the role's variable (`GOBBLE_CONFIG_DIR`, `GOBBLE_DATA_DIR`, `GOBBLE_STATE_DIR`, `GOBBLE_CACHE_DIR`, or `GOBBLE_HOME`) to the path without the link, or replace the link with a real directory, then run `gobble doctor permissions --fix` from an administrator terminal. It is not an ownership cause alone, so the doctor command is not given as the whole fix (X7's rule: a command only where it repairs). Each caller keeps its severity (K4d, K6c). A directory this run created (E1-r, a fresh home) or one the user owns is not walked, and its parent links are followed as before | `TestEnsurePrivateDirLinkedParentNamesLink` (Windows: under EV1's token, a role directory owned by Administrators whose parent is reached through a junction; the error names the junction, the cause and the variable; owner and DACL unchanged; the same directory through its real path is taken over) | classify the SDK's link refusal as an ownership fault, the doctor command alone: FAIL |
| DR22 | doctor | `--fix` on an Administrators-owned entry whose path reaches the role directory through a link (SDK 0103 W4c; E1-l) | decided 2026-12-22 | The walk below a role directory follows no link (DR8), so such a link lies in the path to the role directory, or is the role directory itself (DR8's report). `Repair` refuses the takeover, nothing written. One line per entry, `not repaired: <path>: reached through a link (<component>); gobble does not take over a directory reached through a link`, and the last line gives E1-l's fix once; exit 1. Entries the user already owns are repaired as DR4 says (no takeover, no walk). Without `--fix`, DR3's owner problem line as today | `TestDoctorFixLinkedParentRefused` (Windows: a scratch home whose `<state>` is reached through a junction; `history` created under EV1's token; `--fix` under EV1's token prints the line naming the junction and E1-l's fix, leaves the owner, exits 1) | print DR5's generic `not repaired` with the OS text instead: FAIL |
| DR23 | doctor | `--fix` on an Administrators-owned file below a role directory whose link count is above 1 (a hard link; SDK 0103 W4f, its owner's Q6 ruling "Refuse hard links; accept lock risk") | decided 2026-12-22 | The SDK refuses to take a hard-linked file over, nothing written. gobble tells this refusal from DR22's by the error's path (the file itself, where W4c names a parent component) and by `Inspect`'s `Link` being false; DEP2's checklist names the SDK test that pins that shape. The line is `not repaired: <path>: has more than one hard link; gobble does not take over a hard-linked file owned by Administrators`, with the fix "replace it with a copy you own, or remove its other links, from an administrator terminal, then run `gobble doctor permissions --fix` again"; exit 1. A user-owned file with several links is not taken over, so it is not refused, and is repaired as DR4 says. gobble's own writes never meet it: `writeTemp`'s temporary file is new, one link | `TestDoctorFixHardLinkedAdminFileRefused` (Windows: under EV1's token, an Administrators-owned file in a scratch home and a second hard link to it; `--fix` under EV1's token prints the hard-link line, leaves the owner, exits 1; a user-owned file with two links gets no line) | print DR22's link wording for it: FAIL; count it repaired: FAIL |
| N3 | SDK token store | SDK 0103's accepted risk for `LockRefresh`'s `.oslock` (its W4g, Q6's "accept lock risk") | out of scope | gobble does not use the SDK's `FileTokenStore` in the product: its tokens live in `auth.json` through gobble's own `auth.Logins`, whose refresh locks are gobble's `filelock` files (`internal/auth/logins.go:70-72`), and the `sdkStore` adapter's `LockRefresh` calls gobble's store (`llm/provider/login.go:165-166`). The one `auth.NewFileTokenStore` call is in `TestLoginCarriesEverySessionField` (`llm/provider/login_fields_test.go:63`), which takes no refresh lock. So the `.oslock` path never runs in gobble | — | — |
| DEP5 | dependency | the tag's **Changed** entry for the SDK's token store (SDK 0103 D7, its Q4 "One strict pair for all", its rows T1 to T30) | decided 2026-12-22 | At the pin raise, DEP4's reading of the SDK's changes includes that entry line by line. Each line goes into the execution record with its reach in gobble. Expected, and re-grounded at the gate: the product reaches none (N3); `TestLoginCarriesEverySessionField` makes its store under `t.TempDir()`, a directory the user owns, with no group or other bits on Unix and no link on Windows, so the Unix `0o700` tightening, the link and foreign-owner refusals and the volume cases leave it as it is. A line that changes a gobble test or behaviour is DEP4's stop | the gate's notes in the execution record; `go test ./llm/provider/ -run TestLoginCarriesEverySessionField -count=1` green at the raised pin on this macOS machine and on a Windows host | none (a reading of the CHANGELOG) |

### Rulings of 2026-12-22, P1 pass 2

The owner's rulings on P1 pass 2's stop (PLAN execution record, "P1, pass 3", which records pass 2) and on the questions
P1's review raised, quoted. go-llmprovider-sdk `0103-MADR-export-the-owner-permission-package.md`'s P0.6 found that the
agents' key-based OpenSSH sessions on both Windows laptops hold 24 privileges, every one enabled, `SeTakeOwnershipPrivilege`,
`SeRestorePrivilege` and `SeBackupPrivilege` among them, where a real "Run as administrator" token holds them disabled; an
elevated test could pass only because of a privilege. P1 pass 2 re-ran P0 pass 2's probes on the Windows laptop with every
privilege disabled on the process token (`AdjustTokenPrivileges`, disable all: "24 held, 0 enabled"), and as a control on the
same laptop with them enabled. Results, against P0 pass 2: 3.5 (the harness token replaces an Administrators-owned
`auth.json`, both forms), 3.7 (the harness token's re-apply is silent, F23), 3.10 (the harness token's owner write is denied;
the simulated token's succeeds and turns `OWNER RIGHTS` inherit-only), and 3.10-iso i1 to i5 and i7 to i9 hold; **i6
changed** (F22 as corrected); the `NT AUTHORITY\LOCAL SERVICE` owner (S3's and DR6's setup) is refused with no privilege,
errno 1307 "may not be assigned as the owner", and set with `SeRestorePrivilege` alone enabled.

| Row | Kind | State | Status | Outcome | Test | Plant |
| --- | --- | --- | --- | --- | --- | --- |
| EV1a | tests | the privileges of every Windows test's tokens | decided 2026-12-22 (owner, "Disable all privileges (Recommended)") | Every elevated step runs with every privilege disabled, as a real "Run as administrator" token holds them. A Windows test binary disables every privilege on its process token before any test (`TestMain`, `AdjustTokenPrivileges` with disable-all) and stops with `FAIL EV1:` when one is still enabled. EV1's simulated administrator thread (`ImpersonateSelf`, `TokenOwner` set to Administrators) and the harness thread each check their own thread token before the step they run, and fail the test with `FAIL EV1:` naming the enabled privileges when there is any. The one exception is EV1b's fixture. Every Windows test of this record (P1 and later) runs so; P0 pass 2's results that held under it are listed above this table | `TestEV1ThreadsHaveNoPrivileges` (Windows: the process token, the simulated administrator thread and the harness thread hold no enabled privilege; a file the simulated thread creates is owned by Administrators); each Windows test runs through the helpers that check | drop the disable at start: `TestMain` stops with `FAIL EV1:`; drop it and the start's check: the thread helpers' check FAILs, in `TestEV1ThreadsHaveNoPrivileges` and in `TestExplainOwnership`'s real case |
| EV1b | tests | the foreign-owner fixture (S3, DR6: an owner of `NT AUTHORITY\LOCAL SERVICE`) | decided 2026-12-22 (owner, "Fixture enables only SeRestore (Recommended)") | Setting another account as an owner needs `SeRestorePrivilege` (P1 pass 2: errno 1307 with none). The fixture may enable exactly that one privilege, on its own setup thread (an `ImpersonateSelf` duplicate), reverted before any step under test; it checks that `SeRestorePrivilege` is the only privilege enabled there. Every step under test runs with none, and EV1a's check covers it. No product code enables a privilege | `TestEnsurePrivateDirForeignOwnerFix` (P4), `TestDoctorLeavesOtherAccountsEntries` (P5): their fixtures | run the step under test on the fixture's thread: EV1a's check FAILs; enable a second privilege in the fixture: its own check FAILs |
| X15 | messages | the action word for a write through a temporary file and a rename | decided 2026-12-22 (owner, "Confirm all (Recommended)") | D1's five action words gain `replace`, the one D1's "a replace whose target the user owns" names: `cannot replace <path>: …` | `TestExplainNamesDoctor` (`windows-replace-own-file`, `unix-replace-own-file`, each asserting the literal `cannot replace <path>`); `TestReplaceHeldSaysAnotherProgram` (Windows) | spell `Replace` as `write`: FAIL |
| X16 | messages | a sharing or lock violation on any action (Windows) | decided 2026-12-22 (owner, "Confirm all (Recommended)") | "another program may be holding it", no command, for every action, not only a replace (K6f's log append is a write) | `TestReplaceHeldSaysAnotherProgram` (`K6f-log-append`) | name the doctor command for it: FAIL (P1 pass 1's K6f plant) |
| X17 | messages | Windows access denied on a file the user owns, not read-only, not a replace | decided 2026-12-22 (owner, "Confirm all (Recommended)") | "access denied", and the doctor command without the administrator words, which D1 gives to owner faults only | `TestExplainNamesDoctor` (`windows-denied`); `TestExplainOwnership` (`real/user-owned`, Windows) | give it the administrator words: FAIL |
| X14 | messages | the Unix `sudo chown` fix holds a path a shell would split or run | decided 2026-12-22 (P1's review; D1 and X12 as restated) | Each path in the text is one POSIX shell word: single-quoted, each `'` written `'\''`. The login name is bare when it holds only letters, digits and `._-+@`, else quoted the same way. A path holding `"`, `$(...)`, `;` or `'` runs nothing when the command is pasted. *(2026-12-22, P1 pass 4: a path outside gobble's folders is never named in a command at all, SL2; the target case of this row is a target inside them.)* *(2026-12-22, P1 pass 5: a command names the resolved path, SL3, and a path no registered role directory holds is named in none, SL4.)* | `TestExplainChownFixShellSafe` (a role directory holding `"`, `$(echo injected)`, `;` and `'`; a login name with a backslash); `TestExplainChownFixShellSafeTarget` (a symlink target inside the role directory with the same characters, SL1, SL2); `TestShellQuoteRoundTrips` (Unix: a real `sh` prints each quoted string back unchanged) | double quotes again: FAIL, for the role directory and for the target; a `'` left unescaped: `TestShellQuoteRoundTrips` FAILs |
| SL1 | messages | Unix: the path is a symlink (P1's review) | decided 2026-12-22 (owner, "Follow to the target (Recommended)") | The owner lookup follows the link to its target, a relative link against the link's directory (*2026-12-22, P2 pass 1, SL5: a `..` in it taken after the components before it are resolved, not lexically*), at most 40 links (the kernel's own limit), so a loop ends at the last link read; the target's owner is the one that refuses gobble. A dangling target is judged by the nearest existing directory above it, as an absent path is. An owner fault says `access denied: it links to <target>, which is owned by <owner>, not by you` (`; <dir> is owned by <owner>` for a dangling one), and the fix is `run sudo chown <user> '<the path whose owner was read>', then "gobble doctor permissions" to check`: that one entry, not `-R`, because a link's target may lie outside the role directories. *(2026-12-22, P1 pass 4: the `chown` is given only when that path lies inside gobble's folders; outside them the message gives no command, SL2.)* *(2026-12-22, P1 pass 5: the `chown` names that path resolved, SL3, and is given only when a registered role directory holds the link, SL4.)* A link met while walking up from an absent path is followed too, and the message names the directory whose owner was read. Windows is unchanged here; P4 moves its lookup onto the SDK's inspection (S7) | `TestExplainFollowsSymlink` (Unix, real: a link to a root-owned file, a relative chain to it, a dangling link below a root-owned directory, a link loop; skipped as root with the reason printed); `TestExplainChownFixShellSafeTarget` | read the link itself, not its target: FAIL; follow with no bound: the loop case never ends (the test's time limit); `chown -R` for a target: FAIL |
| DA1 | messages | Windows: an action refused on a file the user owns because its own access list denies the user, not because another program holds it (P1's review; D1 today says "another program may be holding it" for a replace) | decided 2026-12-22 (owner, "Inspect and name it (Recommended)"); built in P4 | After `fsx`'s retries, gobble reads the file with the SDK's inspection (S7). When the user owns it and its access list holds an entry that denies the user the action, or grants the user nothing for it, the cause is `access denied by its access list`, with the doctor command and without the administrator words (X17's rule for the user's own file); "another program may be holding it" stays for a file whose access list allows the action (K1g). K6s's files are repaired by DR4's file form; any other entry the doctor lists (DR3) | `TestReplaceDeniedByOwnACLNamesIt` (P4, Windows, under EV1a: a user-owned file with an explicit deny-write entry for the user, a replace refused; the message names the access list and the doctor command; a held file still says another program) | classify it as held: FAIL |
| RD1 | wiring | the role directories the Unix `chown` fix names (P1's review hand-off to P2) | decided 2026-12-22 | `internal/cli/main.go` calls `fsaccess.SetRoleDirs` with the four role directories once `appdirs` resolves them, before any call site can explain a fault; until then ~~the fix names the directory that holds the path (P1, pass 1)~~ *(2026-12-22, P1 pass 5, SL4:)* no path is held, so no Unix owner fault names a command, and this call restores the `chown` fixes inside the folders. P2 step 8. *(2026-12-22, P2 pass 1, RG1: a role directory that resolves to a system tree or a volume root is refused by the call and not registered.)* | `TestMainRegistersRoleDirs` (P2: through `Main` on a scratch home in the real layout, a Unix foreign-owner fault below `<state>` through the owner seam names `<state>` in the `chown` text, not the path's own directory) | drop the call: FAIL |

### Rulings of 2026-12-22, P1 pass 4

P1 pass 3 closed with one safety point: SL1 follows a symlink to its target and names the path whose owner was read, so a
gobble file that is a link into a system folder, or a dangling link below one, would be answered with `sudo chown <user>
'/private/etc'`, and pasting it would hand a system folder to the user. The owner's ruling, quoted: "Never outside gobble's
folders (Recommended)". It amends SL1 and X14 (their text carries a dated note) and is this row:

| Row | Kind | State | Status | Outcome | Test | Plant |
| --- | --- | --- | --- | --- | --- | --- |
| SL2 | messages | Unix: a symlink's target, or for a dangling one the directory above it whose owner was read, lies outside gobble's folders (the owner's safety point on SL1, X14) | decided 2026-12-22 (owner, "Never outside gobble's folders (Recommended)") | gobble never suggests a `chown`, or any ownership fix, for a path outside its four role directories. "Inside" is the scope the fix already uses (D1, RD1): the deepest directory registered through `SetRoleDirs` that holds the link~~, or, where none does, **the directory that holds the link** (`roleDirFor`; so before P2 registers the four directories, only a target in the link's own directory or below it is inside)~~ *(2026-12-22, P1 pass 5, SL4: no fallback; a link no registered role directory holds gets no command)*. A path is inside when it is that scope or below it, ~~compared after cleaning; a target reached through another link is not resolved, so it reads as outside, the safe way~~ *(2026-12-22, P1 pass 5: that was false. A target reached through a folder link inside the role directory, `<role>/sub -> /etc` with `<role>/auth.json -> sub/hosts`, cleaned to `<role>/sub/hosts` and read as inside, so the fix named it; pass 4's review reproduced it. Both sides are now resolved before the compare, SL3)*. Inside, SL1 holds unchanged: the one-entry `sudo chown` of the path read. Outside, the cause text is unchanged (it names the target and its owner) and the fix is `the link points outside gobble's folders: remove it, or point it at a path inside them`, no command, no `chown`, no `sudo`, no doctor command. Windows is unchanged (its lookup does not follow links, S7; *2026-12-22, P1 pass 5: confirmed on the Windows laptop for junctions, file and directory symlinks, dangling or not, F25*) | `TestExplainLinkScope` (the seam: a link into `/etc/passwd`; a link whose target `/private/etc/passwd` is read at `/private/etc`; a dangling link whose parent directory is outside the folders; with no role directories registered, ~~a link to a sibling gets the `chown` and~~ a link to another directory does not *(2026-12-22, P1 pass 5, SL4: nor does a link to a sibling)*; a link inside a registered folder, direct and dangling, still gets the one-entry `chown`); `TestExplainFollowsSymlink` (real links into the system's root-owned files and a dangling one below a root-owned directory, now with no command); `TestExplainChownFixShellSafeTarget` (its target moved inside the role directory) | drop the scope check (the fix names the path read, as SL1 did): `TestExplainLinkScope`'s outside cases FAIL, and `TestExplainFollowsSymlink` too; widen the scope to any path (`within` always true): the same; narrow it so a link inside gets no chown: `TestExplainLinkScope`'s inside cases FAIL |

### Rulings of 2026-12-22, P1 pass 5

P1 pass 4's read-only delta review returned FIX REQUIRED on three escapes from SL2, each reproduced. **A** (critical): the
scope check compared cleaned strings and never resolved the path read, so a folder link inside the role directory
(`<role>/sub -> /etc`) with a leaf link through it (`<role>/auth.json -> sub/hosts`) was answered with `sudo chown <user>
'<role>/sub/hosts'`, and a dangling `<role>/history -> sub/ssh/gone` with `sudo chown <user> '<role>/sub/ssh'`; pasting either
hands `/etc/hosts` or `/etc/ssh` to the user. **B** (critical): when no role directory held the link, the scope fell back to
the link's own directory, so a link in `/etc` to a sibling file got a `chown`. **C** (important): the non-link owner fix,
`sudo chown -R <user> '<role dir>'`, had no scope check, so for a path outside every role directory it named that path's own
directory, recursively. The owner's rulings, quoted: "Pass 5: resolve and fix (Recommended)" (SL3) and "No command outside,
both (Recommended)" (SL4).

| Row | Kind | State | Status | Outcome | Test | Plant |
| --- | --- | --- | --- | --- | --- | --- |
| SL3 | messages | Unix: SL2's scope check, and the path a command names, when a link lies on the way to the path read or to a role directory (review finding A) | decided 2026-12-22 (owner, "Pass 5: resolve and fix (Recommended)") | Both sides are resolved before the scope check. The path whose owner was read (`Error.OwnerOf`) is resolved with `filepath.EvalSymlinks`; when it does not exist, its deepest existing ancestor is resolved and the rest of the path joined back. Each registered role directory is resolved the same way (*2026-12-22, P2 pass 1, RG1: and one that resolves to a system tree or a volume root is refused at registration and holds nothing*). A path that cannot be resolved (a link loop, a link on the way that leads nowhere, a component that cannot be read; SL4's held check alone walks past a directory the user may not search) is outside, the safe way. The resolved path is inside a resolved role directory when it is that directory or begins with it followed by a separator: a component-wise compare, so a sibling sharing a name prefix is outside. Inside, the one-entry `chown` of SL1 names the resolved path, not the path as the link spelled it, and the `chown -R` of X12 the resolved role directory; outside, SL2's text and no command. The cause text is unchanged: it names the link's target and the path read as the lookup met them | `TestExplainLinkScopeRealLinks` (Unix, real links on a temporary directory, only the owner replaced through the seam, the expected login name the runtime user's: a folder link inside the role directory pointing outside, with a leaf link through it, direct and dangling: no command; a folder link inside pointing to another inside path, direct and dangling: the `chown` of the resolved path; the role directory registered through a symlink to it, and on macOS also under `/var`, which is a link to `/private/var`: the inside cases hold; a non-link path through the outside folder link: no command; a link loop, which cannot be resolved: no command); `TestExplainFollowsSymlink` | drop the resolution (the cleaned path returned): `folder-link-out-leaf-through-it` FAILs; leave the role directories unresolved: the inside cases FAIL; leave the path read unresolved: the inside cases FAIL; name the unresolved path in the command: the inside cases FAIL; take a path that cannot be resolved as its cleaned self: `link-loop` FAILs |
| SL4 | messages | Unix: an owner fault on a path that no registered role directory holds, a link or not (review findings B and C) | decided 2026-12-22 (owner, "No command outside, both (Recommended)") | A path is held when a registered role directory, resolved (SL3), holds the path's own entry: its directory resolved (*2026-12-22, P2 pass 1, SL5: a `..` in it after a link taken as the system takes it*) and its name kept, so a link at the path is not followed for this check. In this check only, a directory the user may not search is walked past like an absent one, its ancestor resolved and the rest joined back: gobble's own access stopped there, and the case is X12's own (a `sudo gobble` leaves a root-owned `0o700` directory inside a role directory, whose fix is the `chown -R` of that role directory, which follows no link below it); a link on the way that leads nowhere is still outside. When none holds it, the fix gives no command, for a link (SL1's one-entry `chown`) and for the recursive `chown -R` (X12) alike, and the text is `<path> is outside gobble's folders, so gobble gives no command for it`. There is no fallback to the path's own directory: SL2's "where none does, the directory that holds the link" and RD1's "until then the fix names the directory that holds the path" are struck. Held, a link's target is judged by SL2 and SL3, and a non-link names the resolved role directory that holds it. **Consequence, recorded:** before P2 registers the four role directories (no `SetRoleDirs` call), every path is outside, so no Unix owner fault names a command; P2's registration (RD1) restores the `chown` fixes inside the folders | `TestExplainLinkScope` (`no-roles-link-to-sibling` and `no-roles-link-elsewhere` rewritten: no command, the outside text naming the link; `link-outside-role-target-inside`: a link no role directory holds, to a target inside one: no command); `TestExplainOwnerScope` (a wrong-owner non-link file outside every role directory, with no registration and with one registered: no command, the text naming the path; a sibling sharing the role directory's name prefix: the same; a file inside: the `chown -R` of the role directory); `TestExplainLinkScopeRealLinks` (`no-roles`; `dangling-folder-link-on-the-way`: a non-link path through a folder link that leads nowhere, no command; `unsearchable-dir-inside`: a path below a directory of the role directory the user may not search, the `chown -R` of the resolved role directory, skipped as root with the reason printed) | restore the fallback to the path's own directory: `no-roles-link-to-sibling` FAILs; remove the `chown -R`'s scope check: `TestExplainOwnerScope` FAILs (`no-roles-file`); remove the link's held check: `link-outside-role-target-inside` FAILs; stop at a denied component in the held check: `unsearchable-dir-inside` FAILs; walk past a link that leads nowhere: `dangling-folder-link-on-the-way` FAILs |

### Rulings of 2026-12-22, P2 pass 1

P1 pass 5's read-only delta review passed, and raised two points, put to the owner before P2. **Registration** (latent): since
SL3 resolves the role directories, a registered role directory that is itself a link to `/etc`, or is `/`, would make every
path below it held, and the recursive fix would name the system tree: `explain.go:264` (`rd, ok := resolve(d, false)`) with
`:394` (`shellQuote(role)`) gave `sudo chown -R <user> '/private/etc'` for a role directory linked to `/etc`, and `sudo chown
-R <user> '/'` for a role directory of `/` (the reviewer's probe, in the pass's scratch directory). Nothing registers role
directories before P2 (RD1), so no user met it. DR2's guard is the doctor's (P5) and checks names, not resolved paths.
**Relative targets** (pre-existing in P1): `explain_unix.go:30-33` joins a relative link target to the link's directory and
cleans it, so `<role>/dd -> a/../hosts`, with `<role>/a -> /etc/ssh`, is read at `<role>/hosts` (absent, so the user's own
role directory) where the system reads `/etc/hosts`: the fault is told as access denied with the doctor command, not as
owned by root. `heldBy` (`explain.go:277`) cleans a path holding `..` the same way. Neither ever named a command outside
gobble's folders. The owner's rulings, quoted: "Guard at registration (Recommended)" (RG1) and "Fold into P2 (Recommended)"
(SL5).

| Row | Kind | State | Status | Outcome | Test | Plant |
| --- | --- | --- | --- | --- | --- | --- |
| RG1 | messages | a role directory handed to `SetRoleDirs` that resolves to a system tree or a volume root (a link to `/etc`, `/` itself; Windows `C:\`, `%SystemRoot%`) | decided 2026-12-22 (owner, "Guard at registration (Recommended)") | `SetRoleDirs` resolves each directory as SL3 resolves one (`filepath.EvalSymlinks`; an absent one through its deepest existing ancestor) and refuses one that resolves to a volume root or to a path inside a system tree: DR2's list, applied to the resolved path, each tree of the list resolved too (so `/etc` is `/private/etc` on macOS), compared component by component, case-folded on Windows. Unix: `/etc`, `/usr`, `/bin`, `/sbin`, `/lib`, `/boot`, `/System`, `/Library`; Windows: `%SystemRoot%`, `%ProgramFiles%`, `%ProgramFiles(x86)%`, `%ProgramData%`. A directory that cannot be resolved is refused too, as SL3 counts it outside. A refused directory is not registered: it holds no path, so no `chown` names it or anything below it. For a path that a refused directory holds and no registered one does, the fix gives no command, on either system, and says why: `<path> is in <dir>, which resolves to <resolved>, <the root of a volume \| inside the system folder <tree>>; gobble does not take that as one of its folders, so it gives no command for it`. The scope check applies the same guard to each registered directory as it resolves it, so a directory that became such a link after registration holds nothing either. The guard is one exported function, `fsaccess.CheckRoleDir`, which the doctor (P5, DR2) calls for the same lists; DR2's home, profile and base checks stay the doctor's. *(2026-12-22, P2 pass 2, RG3: on macOS a resolved path on the data volume, `/System/Volumes/Data`, is checked as the path without that prefix, so `/home` is no longer refused through `/System`; RG2 and RG4 add the tests for the re-check and the seam.)* *(2026-12-22, P3 pass 1, RG5: on macOS a resolved path is also compared with each tree by identity, `os.SameFile` on the path and each existing directory above it, because the system keeps the case a path was given in; the spelled compare stays.)* | `TestSetRoleDirsGuard` (Unix, real: a role directory that is a link to `/etc`, a role directory of `/`, and a normal temporary one: the first two refused and not registered, a path below each answered with no command and the reason, the normal one still gives the `chown -R` of its resolved path; Windows, real: `C:\`'s volume root and a directory under `%SystemRoot%` refused, a temporary one registered, and a path below the refused ones given no command); `TestCheckRoleDirLists` (each list entry, resolved, refused; a sibling sharing a tree's name as prefix, `/etcetera`, allowed) | drop the guard (`CheckRoleDir` refuses nothing): `TestSetRoleDirsGuard` FAILs (`link-to-etc`, `root`); check the cleaned name, not the resolved path: `link-to-etc` FAILs |
| SL5 | messages | Unix: a symlink's target, or a path gobble used, that holds `..` after a component that is itself a link (`<role>/dd -> a/../hosts` with `<role>/a -> /etc/ssh`; `<role>/a/../hosts`) | decided 2026-12-22 (owner, "Fold into P2 (Recommended)") | A `..` is taken as the system takes it: after the components before it are resolved, so `a/..` is the parent of what `a` resolves to, never a lexical step back. The owner lookup (`inspectPath`) reads the path, and each relative or absolute link target, resolved so, and its walk up from an absent path starts from that resolution; SL4's held check resolves the path's directory so, its last name kept. A component before a `..` that cannot be resolved (a link loop, a link that leads nowhere, a component that cannot be read) leaves the path unknown: the lookup reads no owner (the user's own cause, as a lookup that cannot read one gives today) and the held check holds nothing (SL3's safe way). With `<role>/a -> /etc/ssh`: `<role>/dd -> a/../hosts` is read at `/etc/hosts` (resolved), told as owned by root, and gets SL2's outside text, no command; the path `<role>/a/../hosts` itself is owned by root and outside every role directory, so SL4's outside text, no command | `TestExplainDotDotThroughLink` (Unix, real links on a temporary directory registered as the role directory, the real owner lookup: `link-dotdot-through-folder-link` and `path-dotdot-through-folder-link` to a root-owned file in `/etc` through a link to a subdirectory of `/etc`: owner root read at the resolved file, no command; `link-dotdot-inside` through a folder link inside the role directory, the owner replaced through the seam: the one-entry `chown` of the resolved path) | join a relative target lexically again: `link-dotdot-through-folder-link` FAILs; clean the path lexically in the held check: `path-dotdot-through-folder-link` FAILs |

### Rulings of 2026-12-22, P2 pass 2

P2 pass 1's full review returned FIX REQUIRED on tests only: the code was correct, but two ruled behaviours had no test that
fails when the code is removed. (1) RG1's re-check in the scope check (`internal/fsaccess/explain.go`, `scopeFor`:
`ok && CheckRoleDir(d) == nil && under(`): the reviewer removed it, swapped a registered folder for a link to `/etc`, and
got `sudo chown -R <user> '/private/etc'`. (2) X10's sites: `llm/provider/signinrun.go` at `:138`, `:193` and `:224`
(`signInFailure`), `internal/cli/agentauth.go:110` (the ACP device key's `SetKey` fault) and `internal/auth/logins.go:76`
(the refresh lock's `explainFile`) could be reverted with every test green. A minor finding: `systemTrees`
(`explain.go:294`) read `runtime.GOOS` where its neighbours read the `goos` seam. The review also raised a macOS fact: `/home`
is a link to `/System/Volumes/Data/home`, and `/System` is on RG1's list, so a gobble folder under `/home`, or anywhere on the
data volume, was refused. The owner's rulings, quoted: "Pass 2: add the tests (Recommended)" (RG2, X10w, X10s, X10k, X10l,
RG4) and "Allow the data volume (Recommended)" (RG3). RG3 amends RG1's list and DR2's system-tree part, which the doctor shares
through `fsaccess.CheckRoleDir` (P5): there is one rule.

**X10's reachability, probed 2026-12-22** against go-llmprovider-sdk v1.35.2 with the real engine and a store that fails on
purpose, in a scratch clone. (a) A fault of the store's `LoadClient` in the run reaches `SignInRun.Wait` as the store's own
error: the SDK keeps the `*ownError` reachable through `errors.As`, so `:193` is live. (b) A fault of `Save` after the
listing reaches `:224`, gobble's own call. (c) `signin.Start` returns only its option checks: `internal/signinflow.Start` runs
the sign-in on its own goroutine, and the store is read there (`signinflow.go:489`), so no store fault reaches the start's
error and `:138` cannot meet an `*ownError`. (d) A fault of `SaveClient` is not returned by the engine at all (the sign-in
succeeds): that is the SDK's choice and X2b's, not X10's.

| Row | Kind | State | Status | Outcome | Test | Plant |
| --- | --- | --- | --- | --- | --- | --- |
| RG2 | messages | a registered role directory that is later replaced by a link to a system tree (the folder existed when `SetRoleDirs` ran) | decided 2026-12-22 (owner, "Pass 2: add the tests (Recommended)") | RG1's re-check stands as built: the scope check applies `CheckRoleDir` to each registered directory as it resolves now, so the swapped folder holds nothing and no `chown` names it or the system tree behind it; the fix gives no command | `TestSetRoleDirsGuardSwappedLink` (Unix, real: a folder registered, then replaced by a link to `/etc`; a path below it, owner root through the seam, gets no `chown`, no `sudo`, no `doctor`; before the swap the same path names the `chown -R` of the folder. Windows: not built, a directory link there needs a privilege or a `mklink` subprocess; the code is OS-independent and RG1's Windows registration cases pin the same guard) | drop `CheckRoleDir(d) == nil` from the scope check: `FAIL swapped-link:` (`sudo chown -R <user> '/private/etc'` on macOS) |
| RG3 | messages | a role directory that resolves to the macOS data volume (`/System/Volumes/Data`: `/home` and every other firmlink target), or inside it | decided 2026-12-22 (owner, "Allow the data volume (Recommended)") | On macOS only (`goos` darwin), a resolved path on the data volume is taken as the entry it is the same as: the volume prefix is dropped (`/System/Volumes/Data/home/x` is `/home/x`), and that path goes through RG1's checks, so the `/System` entry no longer refuses the data volume while every other tree stays refused: `/System/Volumes/Data/Library/x` is `/Library/x`, refused as inside `/Library`; `/System/Volumes/Data/usr/x` and the data copy of `/etc` (`/System/Volumes/Data/private/etc/x`) likewise. The data volume's own root is the root of a volume and refused. `/System/Library` is still inside `/System`. The reason names the tree it is inside, as the path is on the system. The rule is matched on resolved paths, the exemption is `CheckRoleDir`'s alone, and it is the doctor's too (DR2, P5). On any other system `/System/Volumes/Data` is an ordinary path under `/System`. *(2026-12-22, P3 pass 1, RG5: the data volume is also found by identity, so `/SYSTEM/Volumes/Data/<rest>` is taken as `/<rest>` too, then checked as RG5 says.)* | `TestCheckRoleDirDataVolume` (any Unix, the macOS rule through the `goos` and `resolve` seams: `/System/Volumes/Data/home/gobble`, `/System/Volumes/Data/Users/<user>/gobble` allowed; `/System/Library/gobble`, `/System/Volumes/Data/Library/gobble`, `/System/Volumes/Data/usr/local/gobble` and the data volume's root refused; as `linux`, `/System/Volumes/Data/home/gobble` refused); `TestCheckRoleDirMacDataVolume` (macOS, real: `/home/<absent>` resolves through the firmlink and is allowed and registered by `SetRoleDirs`, `/System/Library/<absent>`, `/System/Volumes/Data/Library/<absent>` and `/System/Volumes/Data/private/etc/<absent>` refused); `TestExplainNamesDoctor` is as it was before pass 1 (its role directory registered before the per-case seams, on the real disk) | drop the exemption (the path kept as resolved): `FAIL data-volume-home:`, and on macOS `FAIL mac-home:`; exempt the whole volume (a path on it allowed): `FAIL data-volume-library:` |
| RG4 | messages | `systemTrees` on a system the test pretends to be | decided 2026-12-22 (owner, "Pass 2: add the tests (Recommended)") | `systemTrees` reads the `goos` seam, as every other system-dependent line of `explain.go` does: as Windows it is the absolute paths of `SystemRoot`, `ProgramFiles`, `ProgramFiles(x86)` and `ProgramData`, as any other system DR2's Unix list | `TestSystemTreesFollowTheSeam` (as `windows` with the four variables set to scratch directories: exactly those; as `linux`: the Unix list, whatever the variables say) | read `runtime.GOOS` again: `FAIL as-windows:` on Unix, `FAIL as-linux:` on Windows |
| X10w | ACP and sign-in | the engine's wait ends with a fault of gobble's store (a `LoadClient` fault inside the run; reachable, probe (a)) | decided 2026-12-22 (owner, "Pass 2: add the tests (Recommended)") | `finish` returns the store's own error as it is (`signinrun.go`, the `run.Wait` error's `signInFailure`), not a `*SignInError` | `TestSignInRunReturnsStoreFaults/wait` (the real engine against a plan issuer, a store whose `LoadClient` fails) | return `NewSignInError` at that site: `FAIL wait:` |
| X10s | ACP and sign-in | the save after the listing fails with a fault of gobble's store (reachable, probe (b)) | decided 2026-12-22 (same ruling) | `finish` returns the store's own error as it is (`signinrun.go`, the save's `signInFailure`) | `TestSignInRunReturnsStoreFaults/save` (the real engine, a store whose `Save` fails) | return `NewSignInError` at that site: `FAIL save:` |
| X10t | ACP and sign-in | `StartSignIn`'s start error carries a fault of gobble's store (`signinrun.go:138`) | decided 2026-12-22 (owner, verbatim: "Keep it, record why (Recommended)") | **Kept as built; this row records why.** The site guards a future engine that reads the store at start, so D1's text survives if the engine's contract moves that read; it is unreachable with the SDK at v1.35.2, and no test pins it. The analysis that led here: The site is defensive: with the SDK at v1.35.2 `startSignIn` returns only option checks, so the site never meets an `*ownError`. Pass 2 writes no test for it and leaves it as built. Three options go to the owner: remove the site (`NewSignInError` there, the start cannot carry a store fault); keep it and record why (this row, as a note: the engine's contract may move a store read to the start, and the site keeps D1's text if it does); or test it through the `startSignIn` seam (a fake engine that returns the store's own error from the options' stores) | none: unreachable with SDK v1.35.2 (recorded, owner 2026-12-22) | none: no reachable behaviour to break |
| X10k | ACP and sign-in | the ACP device key's `SetKey` fails with a fault of gobble's store (`agentauth.go`, `keyRun.Wait`) | decided 2026-12-22 (same ruling) | The fault is returned as it is, D1's text with the path and the fix, not a `*SignInError` | `TestKeyRunReturnsStoreFault` (Unix: a key sign-in whose `auth.json`'s directory is read-only) | drop the `fsaccess.Error` branch: `FAIL key-store-fault:` |
| X10l | refresh | the refresh lock cannot be made (`logins.go`, `LockRefresh`'s `explainFile`) | decided 2026-12-22 (same ruling) | The error is D1's for the lock file: its path, the cause and the fix | `TestLogins_LockRefreshNamesFileAndFix` (Unix: the directory read-only) | label it `auth.json: grok refresh lock: …` again: `FAIL lock-fault:` |

Pass 1's plants for RG1 stay as they are; RG1's outcome carries RG3's dated note, and DR2's the doctor's share.

### Rulings of 2026-12-22, P3 pass 1

P2 pass 2's read-only delta check (scratch evidence of that pass) found, on this macOS machine: `filepath.EvalSymlinks` keeps
the case a path was given in, and `under` (`internal/fsaccess/explain.go`) folds case only when the system seam is Windows,
so `CheckRoleDir` returned nil for `/LIBRARY/x`, `/USR/local/x`, `/system/library/x`, `/SYSTEM/Volumes/Data/Library/x` and
`/PRIVATE/etc/x`, and a temporary link to `/PRIVATE/ETC` was registered by `SetRoleDirs`, so an owner fault below it named
`sudo chown -R <user> '/PRIVATE/ETC'`: RG2's swap again, case-varied. The owner's ruling, verbatim: "Fix in P3, os.SameFile
(Recommended)". It amends RG1 and RG3, whose outcomes carry dated notes, and DR2's system-tree part through `CheckRoleDir`.

| Row | Kind | State | Status | Outcome | Test | Plant |
| --- | --- | --- | --- | --- | --- | --- |
| RG5 | messages | macOS: a role directory that resolves to a system tree spelled in another case (`/LIBRARY/x`, `/USR/local/x`, `/system/library/x`, `/SYSTEM/Volumes/Data/Library/x`, `/PRIVATE/etc/x`), or a link to one (`/PRIVATE/ETC`) | decided 2026-12-22 (owner, "Fix in P3, os.SameFile (Recommended)") | On macOS (the `goos` seam darwin) `CheckRoleDir` compares each system tree with the resolved path by identity as well as by spelling: the tree, resolved, is the same file (`os.SameFile`) as the path or as an existing directory above it. The data volume is found the same way: when an existing directory above the path is the same file as `/System/Volumes/Data`, the path is taken without that prefix, as RG3 takes it, then checked. So each case variant is refused as the tree it is, with the tree named as the list resolves it (`inside the system folder /Library`, `/usr`, `/System`, `/private/etc`), the data volume's copy of `/Library` as `/Library`, and a link to `/PRIVATE/ETC` is refused at registration and holds nothing, so no `chown` names it. `/home` and the data volume's `/home`, in any case, stay allowed (RG3). A path, or a directory above it, that cannot be read is not compared. Windows keeps its case fold; another system its spelled compare | `TestCheckRoleDirMacCaseVariants` (macOS, real: the five paths refused as their trees; a link to `/PRIVATE/ETC` refused, not registered, and a path below it named in no command; `/HOME/<absent>` and `/SYSTEM/Volumes/Data/home/<absent>` allowed) | back to the spelled compare alone (the Windows-only fold): `FAIL upper-library:`; the data volume found by spelling alone: `FAIL upper-data-volume-library:` |

### Rulings of 2026-12-22, P3 pass 2

P3's full code review returned FIX REQUIRED. The owner's rulings, verbatim: "Add the Windows leg now (Recommended)" (the
Windows messages P3 pass 1 rewrote had no test and no plant: K4d, K6c and K6b's Windows cases move from P4 to P3); "Fix both
in pass 2 (Recommended)" (the doubled path in `mcp.json`'s error, and the test hook's place). Two behaviour changes the review
found that no row decided, `match`'s listing and `spill`'s error, are given rows here (K3b-g, K6b-f); they are P3's code as
built, recorded and tested, not new decisions. K4d and K6c's test cell, `TestEnsurePrivateDirForeignOwnerFix`, stays the
Unix leg; K4d-w and K6c-w are its Windows leg.

| Row | Kind | State | Status | Outcome | Test | Plant |
| --- | --- | --- | --- | --- | --- | --- |
| K4d-w, K6c-w | catalog, other state | Windows: `EnsurePrivateDir` on a directory another account owns (made by EV1's simulated administrator, so Administrators on every host, the CI runner's included) | decided 2026-12-22 (owner, "Add the Windows leg now (Recommended)") | A refusal, never a repair: D1's error, `cannot write <dir>: owned by <account>, not by you; run "gobble doctor permissions --fix" from an administrator terminal opened as your own account (Run as administrator)`, naming Administrators; the old `appdirs: <dir> not owned by current user` text is gone; the owner is unchanged afterwards | `TestEnsurePrivateDirForeignOwnerFixWindows` (`internal/fsaccess`, Windows) | `checkPrivateDir`'s refusal back to `appdirs: <dir> not owned by current user` without `Explain`: `FAIL foreign-owner:` |
| K6b-w | other state | Windows: the private DACL cannot be written (the directory is the user's, its DACL holds an OWNER RIGHTS entry granting read alone, so the owner's implicit right to change the DACL is gone) | decided 2026-12-22 (owner, "Add the Windows leg now (Recommended)") | D1's error, `cannot write <dir>: access denied; run "gobble doctor permissions --fix"`, with no `appdirs: set private DACL` prefix | `TestEnsurePrivateDirDACLFailureFix` (`internal/fsaccess`, Windows) | `applyPrivateDACL`'s failure back to `appdirs: set private DACL on <dir>: <err>` without `Explain`: `FAIL dacl:` |
| K5b-p | global config | `mcp.json` unreadable (review finding 3a) | decided 2026-12-22 (owner, "Fix both in pass 2 (Recommended)") | The error is D1's text alone, `cannot read <path>: access denied; …`: D1's text starts with the path, so `mcpclient.Load` does not put the path before it again. The path appears once. A file that does not parse keeps `<path>: <error>` | `TestLoadUnreadableNamesPathOnce` (`mcpclient`, Unix); `TestGlobalConfigFilesUnreadableFix` (existing) still passes | `Load` back to `"%s: %v", path, Explain(…)`: `FAIL once:` |
| TH1 | test support | `fsaccess.SetForeignOwner`, a test hook for tests of other packages (review finding 3b) | decided 2026-12-22 (owner, "Fix both in pass 2 (Recommended)") | The hook leaves production code: `internal/fsaccess/fsaccesstest.SetForeignOwner` sets the owner through `internal/fsaccess/internal/seam`, which only `fsaccess` and `fsaccesstest` can import (Go's internal rule). The owner is held under a mutex; the lookup reads it under the same mutex, then falls back to the real lookup. A restore puts back what was set before it, so hooks nest. No non-test package may import `fsaccesstest`: archtest rule 14 | `TestSetForeignOwnerRestores`, `TestSetForeignOwnerConcurrent` (`-race`); `TestImportRules` "rule 14" cases (a production import, `fsaccess`'s own, refused; a test's allowed; the real graph clean) | the seam read without the mutex: `TestSetForeignOwnerConcurrent` red under `-race`; `lookup` ignoring the seam: `FAIL set:` and the two callers' tests; a production file importing `fsaccesstest`: `rule 14 module` |
| K3b-g | sessions | a store directory whose name holds `[`, `*` or `?`; the session store's `match` reads directories with `os.ReadDir` and `filepath.Match`, where `filepath.Glob` took the store's own path as a pattern (review finding 4) | decided 2026-12-22 (a behaviour change of P3's code as built, recorded; no ruling needed: it only removes a fault) | The store's directory, and each session directory under it, is read as a name: a path holding pattern characters is listed and found. Every other result is as `Glob` gave it: name order, files matching the pattern, a link to a directory followed. A pattern that is malformed is the `filepath.Match` error | `TestStoreDirWithPatternCharactersListedLiterally` (`session/jsonl`, nested and flat) | `files` and `find` back to `filepath.Glob(filepath.Join(s.dir, …))`: `FAIL list:` and `FAIL find:` |
| K6b-f | other state | a spill that fails twice (the file's open, then its write or close) (review finding 4) | decided 2026-12-22 (a behaviour change of P3's code as built, recorded; no ruling needed) | The spill keeps the first error, as its field says and as `close` already did, and tells the model and the run's report that one; a later error is dropped. Before 0092 `save` and `open` kept the last. The first error is the cause: a later one is often its echo | `TestSpillKeepsFirstError` (`tool/builtin`) | `fail` overwriting the error and reporting again: `FAIL keep:` |
| K6b-d | other state | `spill.fail` calls `report` with the spill's lock held (review's open question) | decided 2026-12-22: no deadlock; no change | `report` is the run's `reportFileFault`: the `Reporter` releases its own lock before it calls its sink, the sink writes to stderr or the log without a lock the spill's methods take, and nothing in the report path calls a method of the spill that takes `s.mu` (`Write`, `close`; `lines` takes none). A stuck stderr write would hold `s.mu` and so stall the command's output writer, which is back-pressure, not a lock cycle, and happens at most once per spill (the first error only) | the lock order, read in the pass's execution record; `TestStateFileErrorsCarryFix` under `-race -count=50` | n/a |

### Open questions

*(2026-12-22: all four are ruled; the rulings are the rows above. The options stay as the owner saw them.)*

Each has three options, the recommended first, with its cost.

* **Q1. Elevated Windows runs (D3; rows K1e, K2e, K3f, K4e, K5e, K6d, L4, U2).**
  1. *Recommended:* **name the user, not OWNER RIGHTS.** `appdirs`' private DACL becomes `O:<user SID>D:P(A;OICI;FA;;;<user
     SID>)(A;OICI;FA;;;SY)`, as the SDK's store writes (F16), and `EnsurePrivateDir` and `SecurePrivateFile` set the owner to
     the token's user as well. A file an elevated run creates in a private directory still has Administrators as its owner, but
     inherits an entry that grants the user. `checkPrivateDir` accepts a directory owned by Administrators when it can set the
     owner to the user (an elevated run can), and otherwise reports D1; that also ends F19's refusal (E1). On upgrade, the
     next `EnsurePrivateDir` on a user-owned directory rewrites its DACL once (U2), and Windows pushes the new inherited entry
     down to the children it can rewrite (U2b). `SecurePrivateFile`'s four files (K6s) get the same DACL when next written.
     Sessions and the config directory stay as they are (K3h, K5e). With UAC off, every run of an administrator is elevated and
     its token's user is still the account's own SID, so the outcome is the same. Cost: a rewrite of `security_windows.go`'s
     constant and its two checks, which compare against the owner today, and Windows-native tests with a filtered-token
     harness; on the first run after upgrade, one DACL write per private directory, which walks that directory's tree.
  2. **Set the process's default owner at start.** When the token is elevated and its default owner is not its user, gobble
     sets `TokenOwner` to its user before it opens any file, so everything it and the SDK create is the user's. Cost: one
     Windows-only call at start; every child process gobble starts (tool commands, MCP servers) inherits the changed owner, a
     side effect outside gobble's files; files already created are not helped. It reads the process token, so a test cannot
     model the normal user by impersonation (`currentUserSID` and an elevation check read the process token, not the thread's,
     `security_windows.go:47-60`): its tests need a second, non-elevated process, which P0 must show can be started.
  3. **Refuse elevated runs.** On an elevated token gobble exits with D1-style text ("run gobble from a normal terminal"), unless
     `GOBBLE_ALLOW_ELEVATED=1` (then option 1 or 2 is still needed). Cost: the smallest change; blocks any administrator use,
     including a user whose only account is an administrator with UAC off, where every run is elevated; testable only with a
     real elevated process, as option 2.
  * **Ruled 2026-12-22.** The owner asked "why can't we adopt the sdk functionality to resolve this instead of duplicating
    it?", then chose "SDK exports it, gobble adopts (Recommended)": option 1's outcome, built on the SDK's package rather than
    on a rewrite of gobble's (D3, D7; rows K1e-r to L4-r, PV1, RB1, DEP1 to DEP3, S1 to S14).
* **Q2. Files an earlier elevated run already locked (U3).**
  1. *Recommended:* **D1's message names the fix, and gobble repairs nothing.** The user runs the one `icacls` command. Cost:
     none beyond D1; the user must open an administrator terminal once.
  2. **An elevated gobble repairs its own directories at start.** Walks the four role directories and sets the owner of
     anything owned by Administrators to the user, logging each path. Cost: a walk on every elevated start; gobble changes
     ownership without being asked.
  3. **A command, `gobble doctor permissions [--fix]`.** Lists every gobble path the user cannot use and, run elevated with
     `--fix`, repairs them; D1's fix text names the command. Cost: a new command, its help and tests.
  * **Ruled 2026-12-22:** "doctor --fix command", option 3 (D6; rows U3-r, X12, DR1 to DR20).
* **Q3. The line session's start with an unreadable `auth.json` (K1b-fr).**
  1. *Recommended:* **open the session, offer nothing, and say why.** One error block: D1's text for `auth.json`. A provider
     variable's key still works; `/login` and `setup` refuse as X1. Cost: a guard at `line.go:132` and one message.
  2. **Offer sign-in once, refuse it before the wizard.** The offer stays; choosing it gives X1's error; the offer is not
     repeated. Cost: the user answers one question that cannot succeed.
  3. **Exit before the session opens.** Exit 1 with D1's text. Cost: a provider variable's key, which would work, cannot be used
     until the file is fixed.
  * **Ruled 2026-12-22:** "Open, one clear error (Recommended)", option 1 (D2; row K1b-fr-r).
* **Q4. How loud a fault is in a file gobble can run without (K2c, K3b, K4b, K4c).**
  1. *Recommended:* **one warning per path per run, on the terminal**, as the existing "no history" warning is; the run goes
     on. Cost: one warning line each, before or between prompts.
  2. **Fatal at start.** A preflight over the four role directories refuses to run when any gobble path is unusable. Cost: a
     cache file the user does not need stops every run; a walk at every start.
  3. **Log file only, plus `gobble auth status`.** No terminal line. Cost: the user is not told, which is the owner's complaint.
  * **Ruled 2026-12-22:** "One warning per path per run (Recommended)", option 1; the warning names the path and the doctor
    command (rows K2c-r, K3b-r, K4b-r, K4c-r, K6b-r).

### Consequences

* Good, because each fault names its path and its fix, and the first-run loop ends.
* Good, because with ~~Q1's option 1~~ the SDK's package (2026-12-22), an elevated run no longer locks the user out, and the
  private DACL stays user-and-SYSTEM ~~the user's alone~~ (PV1, 2026-12-22, "Keep SYSTEM (Recommended)").
* Good, because one helper words every message, so a new file inherits the behaviour.
* Good, because gobble and the SDK keep one implementation of "private to the user" (2026-12-22, D3).
* Good, because a user whose files an earlier elevated run locked has one command that finds and repairs them (D6).
* Bad, because the wording changes at many sites: tests that match today's text change with it, and P0 lists them.
* Bad, because Windows-native tests need a filtered-token harness (P0 proves it can be built) and run on a Windows host.
* Bad, because P4 and P5 wait on another repository's record and tag (D7); a requirement the tag does not meet stops them
  (DEP2).
* Bad, because a new command adds help, completion and tests to keep, and a repair that changes ownership; DR2 and DR6 bound
  it.
* Neutral, because ~~the SDK needs no change~~ the SDK's change is decided in its own record (2026-12-22); the ACP error kind
  stays "other" until the SDK decides X9's hand-off.
* ~~Neutral, because the `SYSTEM` entry 0.13.0 writes is dropped (PV1): backup and system services read through their
  privileges, not that entry.~~ *(2026-12-22, owner: the `SYSTEM` entry is kept, PV1, S15; backup tools, indexing and
  antivirus scans that run as `SYSTEM` still read the private folders.)*
* Bad, because a rollback after elevated runs re-locks the files those runs created (RB1, accepted 2026-12-22); the release
  notes say so and `gobble doctor permissions --fix` repairs them.

### Confirmation

* Every decided row has its test, seen red on the tree at P0's base or on a planted copy, then green.
* The owner's two reports are reproduced red on a scratch home on a Windows host (an elevated create, then a filtered-token
  read) and pass after P4: first-run with an unreadable `auth.json` does not loop and names the path; the history open names
  the path and fix.
* *(2026-12-22.)* The dependency gate's checklist maps each of ~~S1 to S14~~ S1 to S15 to the exported name that meets it, at the tag DEP1
  names.
* *(2026-12-22.)* On a scratch home on a Windows host, files an elevated run locked under 0.13.0's DACL are listed by `gobble
  doctor permissions`, left as they are by `--fix` under the harness token with the administrator line printed, and repaired
  by `--fix` in the elevated session, after which the harness token opens every one.
* A missing-case review of the built change finds no blocker.

## Pros and Cons of the Options

### A. One explain helper, a first-run guard, and an elevation-safe DACL

* Good, because it covers the owner's three items.
* Good, because one helper serves every file.
* Bad, because it touches many call sites and the Windows security code.

### B. Messages only

* Good, because it is the smallest change that explains the fault.
* Bad, because the next elevated run locks the user out again, and the user must run `icacls` again.

### C. Refuse to run elevated

* Good, because nothing elevated is ever written.
* Bad, because it blocks legitimate administrator use, and still needs D1 and D2 for files already locked.

## More Information

* Windows: an object created by an elevated token of a member of Administrators is owned by the Administrators group (the
  default owner of such a token; the SDK measured it, F16). The `OWNER RIGHTS` SID (S-1-3-4) grants its entry's access to the
  object's current owner and withholds the owner's implicit `READ_CONTROL` and `WRITE_DAC`. In the user's filtered token,
  Administrators is deny-only. P0 reproduces the combination on a scratch directory before any code.
* Related: `0003-MADR-gobble-product-identity.md` (the directories); `0045-MADR` D5 (an unreadable `auth.json` in `auth
  status`); `0052-MADR` D9 (stderr under ACP and `--json`); `0063-MADR` D8 (the first-run loop). The `appdirs` code came from
  magic-cli-remote (`security_windows.go:5-13`), whose MADR 0116 D4 leaves Administrators out of the DACL on purpose; option 1
  keeps that. *(2026-12-22: the SDK's entry set keeps Administrators out as well; ~~and drops the `SYSTEM` entry that MADR
  kept, PV1~~ the `SYSTEM` entry that MADR kept stays, by the owner's ruling, PV1, S15.)*
* The SDK: go-llmprovider-sdk v1.35.2, `wizard/auth.go`, `internal/signinflow/errorkind.go`,
  `llmprovider/internal/ownerperm/`; its 0010-PLAN for the elevated-owner measurement.
* *(2026-12-22.)* The SDK's record that exports the owner-permission package, and the tag that DEP1 will name, do not exist
  yet. Rows ~~S1 to S14~~ S1 to S15 are handed to it as gobble's needs; the SDK's record decides the API and cites this record by full
  filename. *(2026-12-22, after P0 pass 2: the SDK's record now exists as go-llmprovider-sdk
  `0103-MADR-export-the-owner-permission-package.md`, an uncommitted draft; its list "What gobble 0092 must change" is
  answered by the rows under "Rulings of 2026-12-22, after P0 pass 2", and its Q7 by DR21. The tag does not exist yet.)*
* Follow-up: another session's `0090-MADR-background-jobs-for-shell-commands.md` (untracked) may add state files. If it
  lands first, P0's call-site inventory maps them to rows here, or stops.

## Acceptance (2026-12-22)

The owner accepted this record on 2026-12-22, quoted: "Accept; build P0-P3 now (Recommended)". No row is open. P0 to P3 start now; P4 and P5 wait for the go-llmprovider-sdk tag that meets S1 to S15.

On 2026-12-22 the owner confirmed row U2b-w's two calls, quoted: "Confirm both (Recommended)". gobble walks a directory's children only when that directory was not already private before the call, and a child it cannot inspect is reported as one the rewrite skipped.
