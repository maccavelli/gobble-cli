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
    `gobble doctor permissions` to check.
  * A cause that is not a permission (X7): unchanged, no command.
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
* **D6. `gobble doctor permissions [--fix]`** *(2026-12-22, Q2 ruling "doctor --fix command"; rows DR1 to DR20, U3-r)*. A new
  command that checks gobble's four role directories and, with `--fix`, repairs them: the owner becomes the invoking token's
  user, and the directories gobble keeps private get the SDK package's entry. It changes nothing outside those directories,
  never follows a link out of them, never deletes, renames or writes a file's contents, and never runs `chown` (N1). Without
  `--fix` it reports and changes nothing. Run without the rights to take ownership, it repairs what it can and names the
  command to run from an administrator terminal. D1's messages point at it (X12). The set of directories gobble keeps
  private is one list in `appdirs`, read by `EnsurePrivateDir`'s callers and by the command alike (DR4).
* **D7. The SDK dependency** *(2026-12-22, Q1 ruling; rows DEP1 to DEP4)*. go-llmprovider-sdk, required today at v1.35.2
  (`go.mod:16`), is raised to the release the SDK tags with the exported package; that version is TBD by the tag. No new module
  is added. The PLAN's phases that need it wait for the tag (the PLAN's dependency gate).

### State table

Status: `decided` (outcome and test), `out of scope` (reason), `open` (Qn), `closed by <row>` (an open row a ruling answered; the closing row is under "Rulings of 2026-12-22"; no row is open since 2026-12-22). File kinds: **K1** `auth.json` and its locks;
**K2** `<state>/history`; **K3** sessions (`<data>/sessions/<cwd>/`, `*.jsonl`, `*.jsonl.lock`); **K4** the catalog cache
(`<cache>/catalog/`); **K5** the global config files gobble reads or writes: `settings.yaml` and its lock, `permissions.json`
and `trust.json` with their locks, the `models.json` seed, the global `mcp.json` (the project files are the user's own, N2);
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
| K3f | sessions | elevated run | decided in the default layout; under `GOBBLE_HOME` ~~open (Q1)~~ closed by K3f-r, 2026-12-22 | Default layout: `<data>` is not private (F9), so a session directory an elevated run creates is owned by Administrators but inherits `%LOCALAPPDATA%`'s entry for the user and stays usable; P0 probe 3.6 confirms, a different result is a stop. Under `GOBBLE_HOME`, all roles share one directory that `EnsurePrivateDir(<state>)` makes private (`dirs.go:62-67`, `line.go:318`), so sessions inherit the private DACL: ~~Q1~~ K3f-r | `TestSessionUsableAfterElevatedCreate` (Windows, default layout); ~~Q1's~~ K3f-r's under `GOBBLE_HOME` | ~~Q1's~~ K3f-r's |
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
| K5e | global config | elevated run | decided | The config directory gets no private DACL (it inherits `%APPDATA%`'s ACL, which grants the user); a file an elevated run creates there is owned by Administrators and, by the inherited user entry, still usable. P0 probe 3.6 confirms; a different result is a stop. Under `GOBBLE_HOME`, as K3f | `TestConfigUsableAfterElevatedCreate` (Windows) | none (unchanged code); the probe's red is its own |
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
| X6 | any | the same fault met many times in a run | decided | Reported once per path per run | `TestExplainReportsOncePerPath` | report every time: FAIL |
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
test runs on the Linux machine).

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
| E1-r | elevated run | fresh home (closes E1) | decided 2026-12-22 (Q1) | The SDK's directory function makes the token's user the owner of a directory it has just created, or one the Administrators group owns (S2, S3), so an elevated run on a fresh home secures its own directories and keeps history, the log file and the catalog. `checkPrivateDir`'s owner-equals-user refusal (`security_windows.go:84-99`) goes with it | `TestElevatedFreshHome` (Windows, elevated SSH session, scratch home in the real layout) | replace the SDK call with `os.MkdirAll` followed by 0.13.0's owner-equals-user check (*review 2*: on a fresh home the new directory's owner is Administrators, so it refuses): FAIL |
| U2-r | upgrade | a private directory holding 0.13.0's `OWNER RIGHTS` DACL (closes U2) | decided 2026-12-22 (Q1) | The one-time upgrade rewrite still applies: the directory's next `EnsurePrivateDir`, normal or elevated, rewrites it once to the SDK's form; the user's owner stays. A converged directory is not rewritten again (S5) | `TestUpgradeRewritesOwnerRightsDACL` (Windows: the test copy of 0.13.0's DACL, then `EnsurePrivateDir`, then the DACL has exactly the user's entry) | ~~treat 0.13.0's DACL as converged: FAIL~~ none in gobble (*review 2*: the convergence test lives in the SDK; DEP2's checklist names it, S5) |
| U2b-r | upgrade | a child the rewrite cannot reach (closes U2b) | decided 2026-12-22 (Q1, Q2) | The directory's own rewrite stands. Each child that could not be rewritten is reported once per run (X6) with D1's text, whose fix is `gobble doctor permissions --fix` from an administrator terminal (D6). How a child's failure is told from the directory's is S6; P0 probe 3.7 measures what Windows does | `TestUpgradeRewriteChildDenied` (Windows) | treat the child's failure as the directory's: FAIL |
| L4-r | lock | an elevated and a normal gobble at once (closes L4's reference to Q1) | decided 2026-12-22 (Q1) | What the elevated run creates in a private directory inherits the user's entry (K2e-r), so the normal run uses it; calls to the SDK's functions on one path from both converge (S11); lock contention as L2 | `TestConcurrentElevatedAndFilteredWriters` (Windows; `-count=50`, `GOMAXPROCS=2`, with `-race` where P0 probe 3.8 found it runs) | as K2e-r |
| U3-r | repair | files an earlier elevated run already locked (closes U3) | decided 2026-12-22 (Q2) | `gobble doctor permissions --fix`, run from an administrator terminal, repairs them (D6; DR1 to DR20). gobble repairs nothing unasked at start | the DR rows' tests | the DR rows' plants |
| K1b-fr-r | auth.json | unreadable, line session start (closes K1b-fr) | decided 2026-12-22 (Q3) | The session opens; no sign-in is offered; one error block names `auth.json`'s path, the cause and, for a permission or ownership cause, the fix `gobble doctor permissions --fix` (D1 as restated; X7; *review 2*). A file that is read but cannot be parsed is K1h. A provider variable's key still works; `/login` and `gobble setup` refuse as X1. The block is shown once per run (X6) | `TestLineStartUnreadableAuthOpensWithOneError` (no offer; one block naming the path and the command; a key from a provider variable still used) | offer sign-in when `authJSONError()` is set: FAIL |
| K1h | auth.json | read, but not parseable | decided 2026-12-22 | *(Review 2, 2026-12-22.)* `authJSONError()` also holds a parse failure (`internal/cli/credentials.go:63-67`, `:75-77`). The line session opens with one error block naming the path and the parse error, and no command (X7). `/login`, `gobble setup` and `auth login` refuse before the wizard (D5) with the same text; gobble does not overwrite a file it cannot parse | `TestLineStartCorruptAuthNoDoctor`; `TestSignInRefusedWhenAuthCorrupt` | name the doctor command: FAIL |
| K2c-r | history | unwritable (closes K2c's severity) | decided 2026-12-22 (Q4) | One warning per path per run on the terminal, naming the path and, for a permission or ownership cause, the doctor command (X7; *review 2*); the session goes on | `TestHistorySaveFailureReported` (two failed saves, one warning, the path and `gobble doctor permissions` in it; a disk-full cause names no command) | drop the command from the warning: FAIL |
| K3b-r | sessions | unreadable directory (closes K3b's severity) | decided 2026-12-22 (Q4) | As K2c-r, per unreadable session directory; the other sessions are listed | `TestListReportsUnreadableSessionDir` | as K2c-r |
| K4b-r | catalog | unreadable (closes K4b's severity) | decided 2026-12-22 (Q4) | As K2c-r, once per run for the directory; the live listing is unaffected | `TestKeptListingDeniedReported` | as K2c-r |
| K4c-r | catalog | unwritable (closes K4c's severity) | decided 2026-12-22 (Q4) | As K4b-r for `writeKept` | `TestKeptListingWriteDeniedReported` | as K2c-r |
| K6b-r | `<state>/output` | unwritable (closes K6b's reference to Q4) | decided 2026-12-22 (Q4) | As K2c-r on the terminal, the command only for a permission or ownership cause; the model is still told, with D1's text | `TestStateFileErrorsCarryFix` (the output row) | as K2c-r |
| X12 | messages | a permission or ownership fault anywhere D1 is used | decided 2026-12-22 (Q2) | The fix text names `gobble doctor permissions --fix`, with "from an administrator terminal opened as your own account (Run as administrator)" for a Windows owner fault (*review 2*: an administrator terminal under another account checks that account's directories, DR16, DR20); Unix's foreign owner names `sudo chown -R <user> "<role dir>"` and `gobble doctor permissions` (D1 as restated). A non-permission cause names no command (X7) | `TestExplainNamesDoctor` (table over causes and both OSes, through P1's seam) | name `icacls` again: FAIL |
| X13 | messages | the error D1's helper returns | decided 2026-12-22 | *(Closes a mapping gap.)* `Explain` wraps the original error with `%w`, so `errors.Is(err, fs.ErrPermission)` and the OS error code still match through D1's text, and a caller that tests the cause (D2's "a local fault ends `firstRun`", D4) keeps working | `TestExplainWrapsError` (`errors.Is` on `fs.ErrPermission`, on a not-exist error, and on the Windows code) | return `fmt.Errorf("%v", err)`: FAIL |
| PV1 | privacy | the private DACL's entries after D3 | decided 2026-12-22 (Q1); restated 2026-12-22 by the owner, "Keep SYSTEM (Recommended)" | ~~Exactly one entry, the user's, as the SDK writes; `SYSTEM`, which 0.13.0 names, is no longer granted. *(Review 2: a consequence of adopting the SDK's entry set; the Q1 prompt did not name `SYSTEM`, so it is listed for the owner at acceptance.)*~~ Exactly two entries, both full access: the user's SID and `NT AUTHORITY\SYSTEM`, on each private directory (inherited) and on each of K6s's files (`auth.json`, `clients.json`, `host-id`, the backups; not inherited), written by the SDK's functions (S15). gobble never appends the entry itself: a tag whose functions do not write it is a DEP2 stop. No other standard user, and not Administrators, gains access; backup tools, indexing and antivirus scans that run as `SYSTEM` still read the folders | `TestPrivateStaysPrivate` (Windows: the DACL of each private directory and of K6s's files is protected and holds exactly the user's entry and the `SYSTEM` entry) | remove the `SYSTEM` entry from the test copy: FAIL; add a third principal: FAIL |
| RB1 | rollback | 0.13.0 runs on a directory with the SDK's DACL | decided 2026-12-22, ~~first wording~~ restated in review 2 | ~~0.13.0's `checkPrivateDir` finds the user as owner, and its `isPrivateDACL` wants the `OW` and `SY` entries (`security_windows.go:152-161`), so it writes its own `OWNER RIGHTS` DACL; the owner is the user, so nothing becomes unreadable.~~ *(Review 2, 2026-12-22.)* 0.13.0 finds the user as owner and the DACL not its own (`security_windows.go:152-161`), and writes its `OWNER RIGHTS` DACL, which propagates to the children. Files the user owns stay usable. A child an elevated run created (owned by Administrators, which K2e-r allows) then inherits `OWNER RIGHTS` alone and is locked to the user again: a rollback after elevated runs brings the old fault back for those children. ~~Accepted, because a rollback returns to the version with the fault; the troubleshooting guide's manual `icacls` route repairs it under 0.13.0, and a later gobble's doctor does~~ *(2026-12-22, owner, "Accept; doctor fixes it (Recommended)":)* Accepted: rolling back re-locks the files an elevated run created, a consequence of returning to the version with the fault (the SDK's DACL carries no `OWNER RIGHTS` entry, with or without `SYSTEM`, so 0.13.0 still rewrites it). The release notes for the SDK-based release say so, and `gobble doctor permissions --fix` after upgrading back repairs those files (DR4); the troubleshooting guide's manual `icacls` route repairs them under 0.13.0 meanwhile. gobble adds no guard against the rollback | `TestRollbackRelocksAdminOwnedChildren` (Windows: a user-owned file and an elevated-created child under the SDK's DACL; a test copy of 0.13.0's check and write; the harness token opens the first and is refused the second) | none (0.13.0's code) |
| DEP1 | dependency | go-llmprovider-sdk | decided 2026-12-22 (Q1) | Raised from v1.35.2 (`go.mod:16`) to **TBD by the SDK's tag**: the first release that exports the owner-permission package. `go.sum` in the same change; no new module. The version is written into this row, dated, when the tag exists | the PLAN's dependency gate: `go list -m github.com/maccavelli/go-llmprovider-sdk` prints the tag; `go build ./...` and `GOOS=windows go build ./...` pass | none (a version) |
| DEP2 | dependency | the tag does not meet a row S1 to S15 (S15 and S10 included, 2026-12-22) | decided 2026-12-22 | A stop to the owner naming the unmet row; gobble does not re-implement it beside the SDK's (the owner's Q1 question) | the gate's checklist, one line per S row with the exported name that meets it, in the PLAN's execution record | none |
| DEP4 | dependency | the tag changes more than the export | decided 2026-12-22 | *(Review 2, 2026-12-22.)* The gate diffs `go list -m all` between a clone at the base and the raised tree, records the `go` directive before and after, and reads the SDK's changes from v1.35.2 to the tag. A raised `go` directive, a shared module raised (`golang.org/x/sys`, `x/term`, `authcontract`), or a behaviour change outside the export is listed in the execution record; one that changes gobble's behaviour or its tests is a stop to the owner | the gate's diff and changelog notes in the execution record | none |
| DEP3 | dependency | another record has an uncommitted change to the SDK line of `go.mod` when P4 starts (*review 2:* at `3c1bdfc` that line is committed at v1.35.2 and unchanged in the tree; 0085's records are in progress) | decided 2026-12-22 | P4 waits until no other record's change to that line is uncommitted; a pin already above the tag is kept, not lowered | the gate's re-ground of `go.mod` | none |
| S1 | SDK need | the package | decided 2026-12-22 (Q1) | A public, importable package with the semantics of `llmprovider/internal/ownerperm` at v1.35.2: a directory function (create with parents, then private) and a file function (private before the first byte). Windows: the owner the token's user and ~~one protected entry for that user~~ protected entries for that user and `SYSTEM` (S15), inherited (`OICI`) on a directory, not on a file. Unix: `0o700` and `0o600`, the foreign-owner and symlink refusals | DEP2's checklist; P4's tests | none (the SDK's) |
| S2 | SDK need | elevated fresh home (E1-r) | decided 2026-12-22 | The directory function succeeds in an elevated process on a directory it has just created, whose default owner is the Administrators group, and leaves the user its owner | `TestElevatedFreshHome` | as E1-r |
| S3 | SDK need | an existing directory another principal owns (E1-r, DR6, U1) | decided 2026-12-22 | It takes a directory over (the owner set to the user) only when the owner is the user or `BUILTIN\Administrators`; any other owner is an error naming the path and the owner: the Windows counterpart of the Unix foreign-owner refusal and of gobble's refusal today (`security_windows.go:97-99`) | `TestEnsurePrivateDirForeignOwnerFix` (Windows: owner `NT AUTHORITY\LOCAL SERVICE`, set by the elevated test through `SeRestorePrivilege`) | none in gobble (*review 2*: the SDK's test, named in DEP2's checklist) |
| S4 | SDK need | a reparse point or non-directory leaf (K4d, K6c) | decided 2026-12-22 | The directory function refuses a leaf that is a symlink, a junction or another reparse point, or not a directory, on Windows as on Unix (gobble's checks, `security_windows.go:71-82`) | `TestEnsurePrivateDirRejectsReparsePoint` (Windows junction); `TestEnsurePrivateDirRejectsSymlink` (Unix, existing) | none in gobble (*review 2*: the SDK's test, named in DEP2's checklist) |
| S5 | SDK need | a converged directory (U2-r) | decided 2026-12-22 | No write when the owner is the user and the DACL is already the private form, compared as a set of entries, not as a string (`security_windows.go:107-136`: Windows rewrites aliases and adds flags). 0.13.0's `OWNER RIGHTS` DACL is not converged. gobble calls it on every run and every catalog write, and a write propagates through the tree | the SDK's own test, named in DEP2's checklist; `TestUpgradeRewritesOwnerRightsDACL` | none (the SDK's) |
| S6 | SDK need | a child the directory's write cannot reach (U2b-r) | decided 2026-12-22 | The caller can tell a child's failure from the directory's own, and the directory's write stands. P0 probe 3.7's result goes to the SDK's record | `TestUpgradeRewriteChildDenied` | as U2b-r |
| S7 | SDK need | a read-only inspection of one path (DR3, K1g) | decided 2026-12-22 | Changing nothing: the owner (its SID; the account name when it resolves; "cannot be read" when `READ_CONTROL` is refused), whether the DACL is the private form, telling a directory's form (inherited) from a file's (not inherited) (*review 2*), whether the path is a reparse point; on Unix the owner uid and mode. gobble uses it for the doctor report and, after `fsx`'s retries (F18), to tell an ownership fault from another program holding the file | `TestDoctorReportOnlyChangesNothing`; `TestReplaceHeldSaysAnotherProgram` | as DR3, K1g |
| S8 | SDK need | a repair of one existing path (DR4, DR5) | decided 2026-12-22 | Sets the owner to the token's user; for a directory gobble keeps private, also the private DACL; for a file gobble secures one by one (K6s), the file form; for any other entry the owner only, its ACL left. Which of the three applies is the caller's to say (an argument, or three functions): the SDK cannot know gobble's private list (*review 2*). Never follows a reparse point; refuses an owner S3 refuses | `TestDoctorFixElevatedRepairsScratchHome`; `TestDoctorFixNotElevatedNamesElevatedCommand` | as DR4, DR5 |
| S9 | SDK need | errors (D1, X7, DR5) | decided 2026-12-22 | Every error wraps the OS error with `%w`, so `errors.Is` matches `fs.ErrPermission` and `ERROR_ACCESS_DENIED`, and names the path; the directory creation's error included | `TestExplainOwnership` (the real Windows case); *review 2:* `TestSDKAccessDeniedReachesExplain` (Windows, under the harness token: `EnsurePrivateDir` on an Administrators-owned directory and `writeTemp` in it return D1's text with the doctor command) | skip `Explain` on the SDK's error at `EnsurePrivateDir`: FAIL |
| S10 | SDK need | Unix privacy | decided 2026-12-22 | The directory function on an existing directory removes all group and other access (`0o077`, as `ensure_unix.go:53-64` does), not only write (`0o022`, `ownerperm_unix.go:38-40`), or offers that mode. Without it gobble's private Unix directories become readable by other users | `TestEnsurePrivateDirRepairsMode` (existing: `0o755` becomes `0o700`) | none (the SDK's) |
| S11 | SDK need | concurrent callers (L4-r) | decided 2026-12-22 | Calls on one path from an elevated and a normal process converge, with no partial descriptor; the normal one may get S9's access-denied error | `TestConcurrentElevatedAndFilteredWriters` | as L4-r |
| S12 | SDK need | the file function's shape (F18, K1g, D5) | decided 2026-12-22 | It secures a file gobble created and still holds, before its first byte. gobble keeps its own temporary file and `fsx.ReplaceFile` with its retries (F18); the export need not write or replace files | `TestSignInRefusedBeforeWizardWhenAuthUnwritable`; `TestReplaceHeldSaysAnotherProgram` | none (the SDK's) |
| S13 | SDK need | the current user (DR16) | decided 2026-12-22 | The token user's SID, and its account name when it resolves, so the doctor's first line, DR20's `icacls` line and D1's text name the user with no new token reader in gobble (*review 2:* `currentUserSID` stays for `FileIsOwnerOnly`, `security_windows.go:47-61`) | `TestDoctorNamesAccountAndDirs` | as DR16 |
| S14 | SDK need | no new module | decided 2026-12-22 | The export adds no module requirement to gobble beyond what v1.35.2 brings (the SDK's 0015-MADR D2: standard library only) | DEP1's gate: `go mod graph` before and after | none |
| S15 | SDK need | the `SYSTEM` entry (PV1) | decided 2026-12-22 (owner, "Keep SYSTEM (Recommended)") | The directory function and the file function write a full-access `NT AUTHORITY\SYSTEM` entry next to the user's, protected, inherited on a directory and not on a file, and the converged test (S5) compares both entries. gobble's step 0 checks it against the tag like S1 to S14; unmet, it is a stop with options (DEP2), and gobble never appends the entry itself. The SDK's record decides the API | DEP2's checklist (the exported name or SDK test that meets it); `TestPrivateStaysPrivate` | none in gobble (the SDK's); the PV1 plant covers the result |
| UX1 | Unix | the private directories after D3 | decided 2026-12-22 (owner, "Move Unix too (Recommended)") | On Unix, `EnsurePrivateDir` calls the SDK's directory function and `ensure_unix.go`'s own checks go (D3). A tag that only clears group and other write (`0o022`) and not all group and other access (`0o077`, S10) is a DEP2 stop; gobble does not keep its own Unix code beside the SDK's | `TestEnsurePrivateDirRepairsMode` (existing: `0o755` becomes `0o700`); `TestEnsurePrivateDirRejectsSymlink` (existing) | replace the SDK call with one that clears `0o022` only: `TestEnsurePrivateDirRepairsMode` FAILs |
| DR1 | doctor | what it checks | decided 2026-12-22 (Q2) | The four role directories as this process resolves them (`appdirs.System`), each once (under `GOBBLE_HOME` they are one; *review 2:* a role directory inside another is walked once, as part of the outer), and every entry below them, without following a symlink, junction or other reparse point. A role directory that does not exist is reported "absent, nothing to check". No argument names a path | `TestDoctorScansRoleDirsOnly` (an entry beside the role directories, with the same fault, is neither reported nor changed) | walk the role directories' parent: FAIL |
| DR2 | doctor | a role directory that reaches outside gobble | decided 2026-12-22, widened in review 2 | A role directory is refused before anything is read (exit 2, the variable that set it named, nothing changed) when it is a volume root; equals, or is an ancestor of, the user's home or profile directory or a platform base (`%APPDATA%`, `%LOCALAPPDATA%`, an XDG base), or an ancestor of a base (`%USERPROFILE%\AppData`); or lies inside a system tree (Windows: `%SystemRoot%`, `%ProgramFiles%`, `%ProgramFiles(x86)%`, `%ProgramData%`; Unix: `/etc`, `/usr`, `/bin`, `/sbin`, `/lib`, `/boot`, `/System`, `/Library`). The bases are read for the guard even when `GOBBLE_HOME` or the role variables mean `Resolve` does not need them; when neither the home directory nor the bases can be read, the command is refused, exit 2, "cannot tell where your home is". A directory elsewhere (another drive) is allowed. A positional argument is a usage error, exit 2 | `TestDoctorRefusesBroadRoleDir` (table through the `readBase` and home seams: the profile, `AppData`, a base, a volume root, a system tree, unreadable bases; a sentinel file in each is unchanged) | drop any one guard: its case FAILs |
| DR3 | doctor | without `--fix` | decided 2026-12-22 | One line per problem, `<path>: <cause>` in D1's words with the owner's name or SID; the last line names `gobble doctor permissions --fix` and, when a Windows owner problem is listed, "from an administrator terminal". Nothing changes. Problems: an owner that is not the user or cannot be read, except DR19's notices; a private directory or K6s file without the private form; a read-only attribute on a file gobble writes; on Unix a missing `u+rw`/`u+rwx`, or group or other access on a private directory. Exit 0 with "no problems found" and the directories checked; exit 1 when a problem is listed | `TestDoctorReportOnlyChangesNothing` (owners, descriptors and modes equal before and after) | repair without `--fix`: FAIL |
| DR4 | doctor | `--fix` with the rights to take ownership (Windows, elevated) | decided 2026-12-22 | Each entry owned by the Administrators group, or by the user without the private form where gobble keeps it private, is repaired (S8): the owner becomes the token's user; the directories on `appdirs`' private list get the SDK's entry, which their children inherit; *(review 2, 2026-12-22)* K6s's files (`auth.json`, `clients.json`, `host-id`, the backups) get the SDK's file form; other entries keep their ACL; a file's read-only attribute is cleared. One line `repaired: <path>` each; exit 0 when no problem is left. It never creates, deletes or renames a file, never writes contents, and takes no gobble lock | `TestDoctorFixElevatedRepairsScratchHome` (Windows, elevated SSH session, a scratch home in the real layout seeded with elevated-created files; afterwards the harness token opens every file, the file set and contents are unchanged, K6s's files hold the file form, and a second report-only run exits 0) | skip setting the owner: FAIL; leave K6s's 0.13.0 DACL: FAIL |
| DR5 | doctor | `--fix` without those rights (not elevated) | decided 2026-12-22 | Entries it can change are repaired; each it cannot is `not repaired: <path>: <cause>`; the last line is "run this from an administrator terminal opened as your own account (Run as administrator): gobble doctor permissions --fix", followed by DR20's line for an account that cannot run as administrator; exit 1. gobble does not test for elevation: it acts on the access-denied error (S9) | `TestDoctorFixNotElevatedNamesElevatedCommand` (Windows, under the harness token) | drop the last line: FAIL |
| DR6 | doctor | an entry another account owns | decided 2026-12-22 | An owner that is not the user and not the Administrators group is reported "owned by <account>; gobble does not take another account's files" and never changed, with or without `--fix`; exit 1 (S3) | `TestDoctorLeavesOtherAccountsEntries` (Windows: owner `NT AUTHORITY\LOCAL SERVICE`; Unix: the owner seam) | take it: FAIL |
| DR7 | doctor | Unix | decided 2026-12-22 | An owner that is not the uid is reported with `sudo chown -R <user> "<role dir>"` and never changed (N1). `--fix` on the user's own entries restores `u+rw` on files, `u+rwx` on directories and `0o700` on the private directories (S10); exits as DR3 and DR5 | `TestDoctorUnixModes` (Linux and macOS; skipped as root, with the reason printed) | skip the private directories' `0o700`: FAIL |
| DR8 | doctor | a link below a role directory | decided 2026-12-22 | A symlink, junction or other reparse point is neither followed nor changed nor reported; a directory on the private list that is one is reported, as `EnsurePrivateDir` refuses it | `TestDoctorDoesNotFollowLinks` (a link to an outside directory with a fault; the outside is unchanged and unreported) | follow links: FAIL |
| DR9 | doctor | an entry vanishes during the walk, or a gobble session runs on the same home | decided 2026-12-22 | A vanished entry is skipped without a line; a running gobble is neither stopped nor waited for. A file another program holds so that its descriptor cannot be changed is `not repaired` with "another program may be holding it" (K1g's words), exit 1 | `TestDoctorEntryVanishes` (a seam between listing and checking); `TestDoctorFixWithFileHeldOpen` (Windows) | report the vanished entry: FAIL |
| DR10 | doctor | interrupted | decided 2026-12-22 | Ctrl-C stops between entries; what was repaired stays repaired; exit 130 (`exitForSignal`); a second run converges | `TestDoctorFixInterruptedConverges` (a seam cancels after the first repair) | ignore the cancel: FAIL |
| DR11 | doctor | output and exit codes | decided 2026-12-22 | Report lines go to stdout; an error that stops the command (the directories cannot be resolved) is `Error: …` on stderr, exit 1. Exits: 0 no problem left; 1 a problem remains, or the command failed; 2 usage or DR2's refusal; 130 interrupted | `TestDoctorExitCodes` (table) | swap exit 1 and 2: FAIL |
| DR12 | doctor | `--json` | out of scope | Not asked; a later record may add a `--json` form, as `auth status` has | — | — |
| DR13 | doctor | help and completion | decided 2026-12-22 | `gobble doctor --help` lists `permissions`; `gobble doctor permissions --help` says what it checks, that it changes nothing without `--fix`, and that taking ownership on Windows needs an administrator terminal. Shell completion offers `doctor`, `permissions` and `--fix` | `TestDoctorHelp`; the completion tests' command list | drop the administrator sentence: FAIL |
| DR14 | doctor | where its tests run | decided 2026-12-22 | Every doctor test uses a scratch home under the test's temporary directory, in the real layout (PLAN, Rules), never any account's gobble directories; the Windows cases run on a Windows host through `run-on-host --need windows`, the elevated case in its elevated SSH session | `make check-test-isolation`; the Windows runs in the PLAN's execution record | — |
| DR15 | doctor | ACP and print mode | decided 2026-12-22 | A standalone command only: no ACP method and no slash command runs it; D1's messages name it (X12) | `TestDoctorHelp` (the command list) | — |
| DR16 | doctor | which account | decided 2026-12-22 | The first line names the account the token runs as and the directories checked, so a run under another account's credentials (U1) shows that it checked that account's directories. The owner it sets is always the token's user | `TestDoctorNamesAccountAndDirs` | omit the account: FAIL |
| DR17 | doctor | where the user learns of it | decided 2026-12-22 | D1's messages (X12) and the troubleshooting guide, which also gives the manual `icacls` route | X12's test; the guide's review in the PLAN's docs phase | as X12 |
| DR18 | doctor | gobble's own start-up and end steps | decided 2026-12-22 | *(Review 2, 2026-12-22.)* `run()` loads model data and migrates `auth.json` before the command runs, and logs through the lazy log, which runs `EnsurePrivateDir` on the log directory (`internal/cli/main.go:92-104`, `:115`, `:382-416`, `:513-518`). For `doctor permissions` none of that runs: it is a log-free command (`logFree`), `migrateAuth` skips it, it opens no log file, starts no listing and touches no gobble file but through its own walk. So without `--fix` nothing in the role directories changes, and with `--fix` only the repairs DR4 decides happen | `TestDoctorReportOnlyChangesNothing`, run through `Main` on a scratch home holding a 0.13.0 DACL and an un-migrated `auth.json` (both unchanged after it); `TestDoctorOpensNoLog` | take `doctor` out of `migrateAuth`'s skip: FAIL; out of `logFree`: FAIL |
| DR19 | doctor | an entry the Administrators group owns, outside the private list, that the user can still use (K3f, K5e) | decided 2026-12-22; confirmed by the owner 2026-12-22, "Notice only (Recommended)" | *(Review 2, 2026-12-22; the owner's ruling: reported as a notice, `--fix` still repairs it, exit 0 if nothing else is wrong.)* A notice, not a problem: a line `owned by Administrators (usable; --fix makes you the owner): <path>`, which does not change the exit code; `--fix` sets its owner to the user and leaves its ACL; the exit is 0 when nothing else is wrong, with or without `--fix`. Without this, every elevated run would leave the command at exit 1 | `TestDoctorNoticeForUsableAdminOwned` (Windows: an elevated create under the real layout's non-private data directory; report-only exits 0 with the notice; `--fix` makes the user the owner) | count the notice as a problem: FAIL |
| DR20 | doctor | a role directory another account owns, or a user who cannot run as administrator (U1) | decided 2026-12-22 | *(Review 2, 2026-12-22.)* When the owner of a role directory itself is an account other than the token's user and not the Administrators group, nothing below it is taken (DR6) and the line says "these are <account>'s directories; run gobble as that account". DR5's last line adds, for an account that cannot run as administrator: "if your account is not an administrator, ask one to run: icacls "<role dir>" /setowner *<your SID> /T /C", with the absolute path and your SID; never a run of the doctor under the administrator's account, which would make that account the owner (DR16) | `TestDoctorRefusesOtherAccountsRoleDir`; `TestDoctorFixNotElevatedNamesElevatedCommand` (the `icacls` line) | drop the `icacls` line: FAIL |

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
  filename.
* Follow-up: another session's `0090-MADR-background-jobs-for-shell-commands.md` (untracked) may add state files. If it
  lands first, P0's call-site inventory maps them to rows here, or stops.

## Acceptance (2026-12-22)

The owner accepted this record on 2026-12-22, quoted: "Accept; build P0-P3 now (Recommended)". No row is open. P0 to P3 start now; P4 and P5 wait for the go-llmprovider-sdk tag that meets S1 to S15.
