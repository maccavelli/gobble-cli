---
status: in-progress
date: 2026-12-22
associated-madr: "0083-MADR-ship-release-archives-holding-gobble.md"
---
<!-- markdownlint-disable MD013 MD024 MD033 MD036 MD060 -->

# Implement shipping release archives holding `gobble`

Associated MADR: [0083-MADR-ship-release-archives-holding-gobble.md](0083-MADR-ship-release-archives-holding-gobble.md)

*(2026-12-02: drafted while the MADR is `proposed` with O1 open. Nothing here runs until the owner rules O1, accepts the MADR, approves
this PLAN and says `proceed`. O1's options each list their steps below; the chosen one joins Phase 1 and Phase 3.)*

*(2026-12-02: approved. The owner, quoted exactly: **"Approve; build after 0076 P5a lands (Recommended)"**, the option's text: "Avoids two
writers on docs/architecture.md; ships in the next gobble release." The owner ruled O1 the same day, option 1, "No bridge: replace each
install by hand once (Recommended)" (MADR row G6), so the test rows drafted for O1 options 2 and 3 are removed and G6's row replaces option 1's. The status stays `proposed` until the
build starts, as this repository's PLANs do. The build gate is under "Build gate".)*

## Build gate

Phase 0 starts only after the 0076 P5a commit is on `main`. That is the 0076 builder's commit for PLAN phase P5a in
`0076-PLAN-minion-sub-agents-on-any-model-over-in-process-acp.md`, which includes its `docs/architecture.md` change. Before Phase 0, confirm
the commit with `git log` and record its hash in the execution record. Also confirm that `git status --porcelain` shows no other writer's
change to any file this PLAN edits. If such a change exists, stop and ask the owner.

## Goal

Every gobble release ships five archives, `gobble-<os>-<arch>.tar.gz` (darwin, linux) and `.zip` (windows), each holding exactly one
file, `gobble` or `gobble.exe`. `gobble update` selects, checks and unpacks them. The README tells a user to keep the name `gobble`.

## Scope

### In scope

* `internal/cli/selfupdate-release.json`: `"packaging": "archive"`, no `format` (MADR G1, G2, G9).
* `internal/cli/update.go`: `spec.Unpacker()` as `Config.Unpacker`; `NewImageVerifier` removed from `Verifiers` (G5). Doc comments cite
  0083-MADR G5.
* Tests: `internal/cli/release_test.go` (`TestReleaseSpec` becomes `TestReleaseSpec_0083` with subtests), `internal/cli/update_test.go`
  (fixtures serve archives; the new tests below; `TestUpdateIgnoresArchive` replaced by `TestUpdateRefusesBareRelease_0083`).
* Docs: the rows below, and dated pointers in `0048-MADR-gobble-update-command.md` and `0048-PLAN-gobble-update-command.md`.
* O1 as ruled (option 1): the README's Updating bullet (MADR G6) and the developing guide's after-release check; no code.

### Out of scope

* MADR G12 to G16 and follow-ups FU1 to FU3. No change to `.github/workflows/ci.yml`, `scripts/verify_build_metadata.py`, the Makefile,
  `go.mod` or `go.sum` (G9; go-selfupdate-lib `v1.26.3` already supports archives, MADR L1 to L8).
* The 0076 work now uncommitted in the tree (`acpserver/*`, `prompt/*`, `internal/config/genminion/*`, `docs/architecture.md`, the
  `0076-*` records). This PLAN builds after the 0076 P5a commit (Build gate), since one docs row edits `docs/architecture.md`.
* O1 options 2 and 3 (not ruled).

## Implementation Steps

### Phase 0: re-ground

1. At the phase's base, confirm each line the MADR cites: `internal/cli/selfupdate-release.json:13-16`; `internal/cli/update.go:20-31`,
   `:94-151`; `internal/cli/release_test.go:12-50`; `internal/cli/update_test.go:60-73`, `:89-123`, `:242-306`; `.github/workflows/ci.yml:152-211`;
   `scripts/verify_build_metadata.py:91-97`; `Makefile:77`; `README.md:19-32`, `:304-328`; `docs/architecture.md:277-284`;
   `docs/guides/developing.md:218-219`, `:278-283`; `docs/README.md:361`; and in go-selfupdate-lib at `v1.26.3` (read-only), L1 to L8's
   lines. Confirm `go.mod` still requires go-selfupdate-lib `v1.26.3` and `ci.yml` still calls its workflows at `1dffdc9`. Record any drift; a
   drift that changes a row is a deviation (stop).
2. Search again, outside `docs/decisions` and `docs/reports`, for text that names a release asset or calls the release binaries
   (`release binar`, `raw-binary`, `five binaries`, `five release binaries`, `gobble-<`, `SHA256SUMS`), and add any hit not in the docs rows
   below to the record before Phase 1 (a deviation entry).

### Phase 1: the spec, the updater, the tests and the docs

1. **Red.** Write the tests below. Run `go test ./internal/cli -run 'ReleaseSpec|Update' -count=1` on this Mac (a single package).
   `TestReleaseSpec_0083/formats` and `/names` fail on their assertions at the base (`packaging` is `binary`); `TestUpdateApplyArchive_0083`,
   `TestUpdateKeepsName_0083` and `TestUpdateDryRunArchive_0083` fail because the base selects only bare binaries;
   `TestUpdateRefusesBareRelease_0083` fails because the base installs the bare binary. Quote each failing line.
2. **Code.**
   * `internal/cli/selfupdate-release.json:13`: `"packaging": "archive"`.
   * `internal/cli/update.go`: after `spec.AssetSelector()`, `unpack, err := spec.Unpacker()` (an error returns as the selector's does);
     drop `selfupdate.NewImageVerifier`; `selfupdate.Config` gets `Unpacker: unpack` and no `Verifiers`. The `newUpdater` doc comment
     names 0048-MADR D2 and 0083-MADR G5.
3. **Test fixtures.** `update_test.go` gains `archiveRelease(t, tag, body)`, which replaces `gobbleRelease`. It builds each target's asset
   under `spec.AssetName`, as an archive in `spec.FormatFor`'s format, using the standard library's `archive/tar`, `compress/gzip` and
   `archive/zip`. The running platform's archive holds `body` as `gobble[.exe]` with mode 0755; every other platform's holds a few bytes of
   text. `SHA256SUMS` lists each archive. A variant takes the member name and the `SHA256SUMS` digest, for the wrong-member and checksum
   tests. Every existing update test moves to it unchanged in what it asserts.
4. **Existing tests.** `go test ./internal/cli -count=1`. Every existing test passes, with only the fixture change of step 3. A test that
   needs any other change is a stop.
5. **Plants** (table below), each on a scratch clone at the phase's change.
6. **Docs step** (rows below).
7. **Gates** (Verification).

### Tests (one per decided row)

| Row | Test | Asserts |
| :--- | :--- | :--- |
| G1 | `TestReleaseSpec_0083/formats` | `spec.Packaging == releasespec.PackagingArchive`; `spec.FormatFor` gives `tar.gz` for darwin/arm64, linux/amd64, linux/arm64 and `zip` for windows/amd64, windows/arm64; no platform sets `format`; the products, platforms and prerelease checks of today's `TestReleaseSpec` are kept |
| G2, G9 | `TestReleaseSpec_0083/names` | `spec.AssetName("gobble", p)` for the five targets equals `gobble-darwin-arm64.tar.gz`, `gobble-linux-amd64.tar.gz`, `gobble-linux-arm64.tar.gz`, `gobble-windows-amd64.zip`, `gobble-windows-arm64.zip` |
| G4 | `TestReleaseSpec_0083/extras` | one extra, `gobble.spdx.json`, with no `path` (today's assertion, kept) |
| G4 | `TestUpdateArchiveChecksum_0083` | the running platform's archive, with a `SHA256SUMS` line holding another file's digest: exit 1, stderr has `update failed:` and `integrity`, target unchanged |
| G3, G5 | `TestUpdateApplyArchive_0083` | `update --yes` from `v0.3.1` to `v0.4.0`: exit 0, stderr has `gobble: updated v0.3.1 -> v0.4.0`, the target's bytes are the test binary's, the probe ran on a staged path and last on the target (today's `TestUpdateApply` assertions, on an archive) |
| G5 | `TestUpdateArchiveBadImage_0083` | the archive's `gobble[.exe]` is `#!/bin/sh` text: exit 1, `update failed:` and `integrity`, target unchanged |
| G5 | `TestUpdateArchiveWrongMember_0083` | the archive holds the test binary as `gobble-<os>-<arch>[.exe]` and nothing named `gobble[.exe]`: exit 1, `update failed:`, target unchanged |
| G5 | `TestUpdateDryRunArchive_0083` | `--dry-run --yes`: exit 0, target unchanged, the probe ran once on a staged path and never on the target |
| G17 | `TestUpdateDryRunArchive_0083/json` | `--dry-run --yes --json`: a stdout line with `kind` `unpacking` and `asset` the running platform's archive name; the last line has `kind` `result` |
| G5 | `TestUpdateCheck`, `TestUpdateJSON`, `TestUpdateRelease`, `TestUpdateAgentGuard`, `TestUpdateSymlink`, `TestUpdateOutsideHome` | unchanged assertions, on archive releases |
| G7 | `TestUpdateKeepsName_0083` | the target is `<home>/.local/bin/gobble-<os>-<arch>[.exe]`; after `update --yes`, that path holds the test binary, and the directory holds no `gobble` or `gobble.exe` |
| G10 | `TestUpdateRefusesBareRelease_0083` (replaces `TestUpdateIgnoresArchive`) | a release holding only `gobble-<os>-<arch>[.exe]` (the test binary) and its `SHA256SUMS` line: exit 1, stderr has `update failed:`, the archive asset's name and `unsupported platform`; target unchanged |
| G11 | the update tests above | run on macOS, Linux and Windows (Verification) |
| G8 | the docs search and the command runs of Phase 2 | |
| G6 | none new | `v0.12.0`'s own `TestUpdateIgnoresArchive` pins the old side (MADR F4, L7); G10's test pins the new side; Phase 3 step 3 checks each replaced install |

### Plants (each on a scratch clone, one production change, caught by its row's test)

| Plant | Change | Caught by |
| :--- | :--- | :--- |
| GP1 | windows/amd64 gains `"format": "tar.gz"` in the spec | `TestReleaseSpec_0083/formats`, `/names` |
| GP2 | `"packaging": "binary"` again | `/names`, `/formats`, `TestUpdateRefusesBareRelease_0083` (the bare binary installs, exit 0) |
| GP3 | the spec's `extras` removed | `/extras` |
| GP4 | `Unpacker` left out of `selfupdate.Config` | `TestUpdateApplyArchive_0083` (a `Packed` selection with no Unpacker fails before the download), `TestUpdateDryRunArchive_0083/json` |
| GP5 | `NewImageVerifier` kept in `Verifiers` | `TestUpdateApplyArchive_0083` (`selfupdate.New` refuses it beside an Unpacker) |
| GP6 | `newUpdater` sets `TargetPolicy.ExecutablePath` to `gobble[.exe]` in the same directory when a path is given | `TestUpdateKeepsName_0083` |

`TestUpdateArchiveChecksum_0083`, `TestUpdateArchiveBadImage_0083`, `TestUpdateArchiveWrongMember_0083` and `TestUpdateDryRunArchive_0083`
have no gobble plant: each refusal is go-selfupdate-lib's, and gobble has no code that could skip it. Each test is seen to fail by
running it against a fixture that breaks only the test's premise (a correct digest, a real image, the right member, no `--dry-run`), on the
scratch clone, and the failing line is quoted.

gobble has no `tools/plant.py`. Each plant is applied by a Python script in the scratch directory to a scratch clone at the phase's change.
The tree is never dirtied.

### Docs rows to produce

* `README.md:19-25`: the MADR's outline, "The README's Install section, outline", items 1 to 5.
* `README.md:306-308`: "Each download, your platform's archive, is checked against the release's `SHA256SUMS`; the `gobble` inside must
  be an executable for your platform, and runs `gobble version --json` before it replaces the old file and again after."
* `README.md:318-319`: after "A binary anywhere else is left alone", add: "An update keeps the file's name."
* `README.md:325-326`: the MADR row G6's bullet, "**v0.12.x and earlier cannot read the archives.** …", beside the v0.4.0 bullet.
* `README.md:328`: "The design is 0048-MADR; the archives are 0083-MADR", with both links.
* `docs/guides/developing.md:218-219`: "`build` builds the five release binaries, packs each into its archive (`tar.gz`; `zip` on Windows)
  holding `gobble` or `gobble.exe`, writes `SHA256SUMS` over the archives, and runs `gobble version --identity` on the program unpacked from
  each."
* `docs/guides/developing.md:278-283`: the release has seven assets (five archives, `SHA256SUMS`, `gobble.spdx.json`); the update check
  starts with the release after the first archive release, since `v0.12.x` cannot read archives (MADR G6).
* `docs/architecture.md:277-284`: `build` "packs each into an archive holding `gobble` (`gobble.exe`), checks that the client's unpacker
  reads it back, writes `SHA256SUMS` over the archives"; cite 0083-MADR.
* `docs/README.md:361`: the "know how `gobble update` and GitHub releases work" row adds 0083-MADR; this pair's index rows move with the
  record's status.
* `0048-MADR-gobble-update-command.md` (`:37` and D2's `Verifiers` bullet) and `0048-PLAN-gobble-update-command.md` (`:135`): one dated
  italic pointer each, "*(2026-MM-DD: changed by 0083-MADR G1/G5/G10; see there.)*". The text itself is not rewritten.
* `internal/cli/release_test.go:12-16`: the comment says five archive targets, tar.gz and zip, and cites 0083-MADR.

### Phase 2: the rehearsal's archives (after the owner pushes Phase 1)

The owner commits and pushes Phase 1. CI's `build` job then rehearses the release from the new spec.

1. One bounded wait on the run: `gh run watch <run> --exit-status`, with a timeout. A failing `build` is a deviation (stop).
2. Download the staged artifact into a new, empty scratch directory: `gh run download <run> -n <artifact-name>`.
3. List each archive's members, one command each: `tar -tvzf` for each `.tar.gz` and `tar -tvf` for each `.zip` (macOS's bsdtar reads zip).
   Each lists exactly one entry, `gobble` or `gobble.exe`, mode `-rwxr-xr-x` (G3). Read `SHA256SUMS`: five lines, the five archive names
   (G4).
4. Run the README's commands as written, each on its own OS, against the downloaded archives in a scratch directory: on this Mac
   `shasum -a 256 -c --ignore-missing SHA256SUMS` and `tar -xzf gobble-darwin-arm64.tar.gz -C <scratch>`, then `<scratch>/gobble version`;
   on Linux `sha256sum -c --ignore-missing SHA256SUMS` and `tar -xzf gobble-linux-amd64.tar.gz -C <scratch>`; on Windows `Get-FileHash` and
   `Expand-Archive … -DestinationPath <scratch> -Force`, then `<scratch>\gobble.exe version`. The files reach the Linux and Windows hosts
   over ssh. A command that does not work as written is a deviation: the README is corrected under this record before the release.
   *(2026-12-02, amended with the MADR's outline item 3: on macOS and Linux, run the README's `mkdir -p` and `tar` lines with
   `<scratch>/bin`, a directory that does not exist yet, in place of `~/.local/bin`.)*

### Phase 3: the first archive release (on the owner's tag)

1. `gh release view vX.Y.Z --json assets,isImmutable`: seven assets, the five archive names, `SHA256SUMS` and `gobble.spdx.json`;
   `isImmutable` is `true`.
2. Phase 2's member listing and `SHA256SUMS` check, on the released assets.
3. MADR G6 (O1 option 1): the owner's installs (this Mac, the Linux machine, the Windows laptop, WSL if gobble is installed there) are
   replaced by hand once, following the new README. The laptop gets its steps the way the owner's laptop steps are scripted. From each
   replaced install, `gobble update --check` exits 0 (up to date). The developing guide's after-release check runs from the next release
   on.

## Verification

* Exit criterion for each phase: no blocker, every decided row tested, every plant caught, the docs rows produced.
* Single package on this Mac: `go test ./internal/cli -count=1`; `make pre-add-check FILES="internal/cli/update.go internal/cli/update_test.go internal/cli/release_test.go"`.
* Suite runs, one heavy run per host at a time, host from `~/.agents/skills/available-dev-hosts/scripts/pick-host`:
  `~/.agents/skills/available-dev-hosts/scripts/run-heavy -- go test -count=1 ./...` on this Mac (tar.gz path);
  `scripts/run-on-host --need linux --race -- make preflight race` (tar.gz path);
  `scripts/run-on-host --need windows -- make preflight`, and `scripts/run-on-host --need windows -- go test -count=1 ./internal/cli` for
  the zip path (G11), because `make preflight` does not run the tests.
* `make check-records`; `make markdownlint`; the denyscan and redaction dry run on the staged set.
* `code-reviewer` on the staged code before the owner commits.

## Rollout and Rollback

Ships in the next gobble release after Phase 1, a minor version. The tag is the owner's. Under G6 (O1 option 1), older installs are replaced
by hand once. Rollback: a release is immutable, so a bad archive release is fixed by the next patch version. Going back to bare binaries
is a new record. It would strand every archive-reading gobble the same way (MADR G10).

## Execution record

### Build gate (2026-12-02)

The 0076 P5a commit is on `main`: `8fdb51a` ("run minion sub-agents over an in-process ACP link"), `HEAD` when the build
started. `git status --porcelain` was empty then, so no other writer had changed a file this PLAN edits. During the build
another writer began editing `acpserver/*`, `agent/*`, `subagent/*`, `tool/*` and the `0076-*` records in the same tree.
None of those files is this PLAN's, and no file of this PLAN gained a hunk this build did not write.

### Phase 0, pass 1 (2026-12-02)

1. Every cited line re-grounded at `8fdb51a`. go-selfupdate-lib is still `v1.26.3` (`go.mod:18`), and `ci.yml` still
   calls its workflows at `1dffdc9` (`:193`, `:205`). L1 to L8 hold at `v1.26.3`; the MADR's ranges start at each
   function's doc comment (`FormatFor` is at `spec.go:251`, `AssetSelector` at `:307`, `Unpacker` at `:325`, `FleetName`
   at `select.go:170`). Line drift, none of it changing a row: `docs/README.md:361` is now `:363`, and
   `docs/guides/developing.md:278-283` is now `:278-284` (0076 P5a's rows). `Makefile:77` is `BIN := bin/gobble$(BIN_EXT)`
   at `:82`, and `scripts/verify_build_metadata.py:91-97` names its two binaries at `:95` and `:99`; both read the same at
   `83f4f1f`, so those citations were off when written. Neither file changes.
2. The search found every hit the docs rows name, plus `docs/README.md:115` (the 0047 REPORT's index row, which describes
   `v0.3.1` as it was and stays as written). Deviation 1 adds one more line.

### Phase 1, pass 1 (2026-12-02)

**Red, at `8fdb51a`** (`go test ./internal/cli -run 'ReleaseSpec|Update' -count=1`, this Mac, exit 1):

* `TestReleaseSpec_0083/formats`: `release_test.go:51: packaging "binary", want archive`.
* `TestReleaseSpec_0083/names`: `release_test.go:78: asset for darwin/arm64 is "gobble-darwin-arm64" (<nil>), want
  "gobble-darwin-arm64.tar.gz"`, and the same for the other four targets.
* `TestUpdateRefusesBareRelease_0083`: `update_test.go:446: exit 0, stderr "… gobble: updated v0.3.1 -> v0.4.0\n"`. The
  base installs the bare binary.
* `TestUpdateApplyArchive_0083`, `TestUpdateKeepsName_0083`, `TestUpdateDryRunArchive_0083/text` and `/json`, and every
  other test on the archive fixture: `the release spec packs darwin/arm64 as a bare binary, not an archive (packaging
  "binary")` (Deviation 3).
* `TestReleaseSpec_0083/extras` passes at the base: its assertion is today's, kept.

**Green.** The spec says `"packaging": "archive"`. `newUpdater` takes `spec.Unpacker()` as `Config.Unpacker` and drops the
image verifier. `go test ./internal/cli -count=1` on this Mac: `ok … 85.569s`. Every existing test passes with only the
fixture change.

**Plants.** go-shared `scripts/plant.py` at `e4deec5`, from a clean clone; each plant on its own scratch clone, each run
over the whole `./internal/cli` package (Deviation 2). Result: `plants: 16 run, 8 caught, 8 not caught`. The tool's "not
caught" means a test outside the plant's listed rows failed too:

| Plant | Rows | Result |
| :--- | :--- | :--- |
| GP1 | G1 | `/formats` fails. `/names` (G2) fails too, since a format sets the name's extension: `asset for windows/amd64 is "gobble-windows-amd64.tar.gz"` |
| GP2 | G2, G9, G10 | `/names` and `TestUpdateRefusesBareRelease_0083` fail. So do `/formats` and every test on the archive fixture, which packs what the spec names |
| GP3 | G4 | caught alone: `release_test.go:86: extras [], want gobble.spdx.json from the extras artifact` |
| GP4 | G5, G17 | the G5 tests and `/json` fail, since a `Packed` selection with no Unpacker fails check and run alike. So do `TestUpdateArchiveChecksum_0083` (G4) and `TestUpdateKeepsName_0083` (G7) |
| GP5 | G5 | every updater test fails: `selfupdate: NewImageVerifier would check the archive, not the program; with an Unpacker, the unpacker checks the program's image` |
| GP6 | G7 | caught alone: `lstat …/.local/bin/gobble: no such file or directory` (Deviation 6) |

Premise breaks, each caught by its own test alone: the right digest (`update_test.go:466: exit 0`), a real image
(`:418: exit 0`), the right member (`:486: exit 0`), and no `--dry-run` (`:509: target changed: 27127042 bytes`).

**Branch audit.** The `spec.Unpacker()` error test, inverted, is caught (`update failed: cli: updater is nil`). The
fixture's running-platform, body, digest and format branches, each broken, fail tests: the digest break only its own,
the others many. The `spec.Unpacker()` error return, changed to return no error, fails nothing. **Known gap:** the
branch is unreachable. `spec.Unpacker()` fails only when `spec.Validate()` does, and `spec.AssetSelector()` has just
validated the same embedded spec and returned first, as it does for its own error return. No test can reach it without
a seam that swaps the embedded spec, which this record does not add. It stays, because the library's signature returns
an error.

**Gates.** The other writer's edits broke the tree's build mid-run (`acpserver` did not compile, and `subagent/spec.go`
had gofmt drift). So every remote gate ran from a clone of `8fdb51a` holding only this PLAN's files (Deviation 4).

* `make pre-add-check FILES="internal/cli/update.go internal/cli/update_test.go internal/cli/release_test.go"`, this
  Mac: exit 0, `3 file(s) clean (gofmt, golangci-lint, govulncheck)`.
* `run-on-host --need any -- go test -count=1 ./...`: picked the Windows laptop; exit 0, 41 packages `ok`.
* `run-on-host --need linux --race -- make preflight race`: the Linux machine; exit 0, every preflight step, then race.
* `run-on-host --need windows -- go test -count=1 -v -run 'ReleaseSpec|Update' ./internal/cli`, the zip path (G11):
  exit 0, every `_0083` test `PASS`, `TestUpdateSymlink` skipped as before.
* `run-on-host --need windows -- make preflight`: exit 2 at `check-go-precheck`, after every earlier step passed.
  `scripts/check_go_precheck.py`, which this PLAN does not change, calls `realpath` on each `PATH` entry, and one entry on
  the laptop is a mount point Windows will not traverse (`OSError: [WinError 448]`, raised from `realpath` in the
  script's `_same_dir`, through `_without_gofmt`, in self-test case `t8`). It is a host problem, not this change.
  `check-icon` and `markdownlint` did not run there; both passed on Linux. The owner ruled, quoted exactly: **"Make the
  script skip unreadable PATH entries, under its own record (Recommended)"**, the option's text: "Robust on any host; a
  small gobble record and fix." That fix is a separate record, not part of this one.

**Review.** `code-reviewer`: fix required, with one Important and two Minor findings. The Important one, G8's search
finding "five binaries" and "five release binaries" (the wording the docs rows prescribe), is fixed by rewording both
lines (Deviation 5). The stale "image verifier" comment in `update_test.go` is fixed. The README's `tar -xzf … -C
~/.local/bin` fails when the directory does not exist. That command was the MADR's outline, so it waited for the owner;
the README now runs `mkdir -p ~/.local/bin` first (Deviation 9).

**Not done.** Phases 2 and 3 wait for the owner's push and tag. No CHANGELOG entry (Deviation 8).

### Deviations

1. *(2026-12-02, Phase 0 step 2)* `docs/architecture.md:149`, the `internal/cli` row, said the command composes "the
   spec's asset selector, its image verifier". It now names the archive selector and its unpacker, and says an update
   keeps the file's name. The file was already in scope.
2. *(2026-12-02)* Plants ran with go-shared `scripts/plant.py` at `e4deec5`, at the coordinator's direction, not with a
   script of this build's own. The tool runs whole packages and judges a plant caught only when every failure is in the
   plant's listed tests. So GP1, GP2, GP4 and GP5 read "not caught", though their rows' tests fail as the plant table
   says. Each also fails other rows' tests, and must: see the table above. The owner ruled, quoted exactly: **"Record
   them as caught by their row plus the named others, by design (Recommended)"**, the option's text: "Same rule you used
   in 0251 (CG1); the full failure sets are in the PLAN." So GP1, GP2, GP4 and GP5 are caught, each by its row plus the
   others the table names; all six of the PLAN's plants are caught.
3. *(2026-12-02)* The archive fixture names and packs each asset from the spec, as step 3 says. At the base, whose spec
   packs bare binaries, it therefore stops before the updater runs. The failure names the same cause step 1 predicts.
4. *(2026-12-02)* Gates ran from a clone of `8fdb51a` plus this PLAN's diff, because the shared tree held another writer's
   broken edits.
5. *(2026-12-02, review)* `docs/architecture.md` and `docs/guides/developing.md` say "builds gobble for the five
   platforms", not "the five binaries" or "the five release binaries", so MADR G8's search passes. One hit is left,
   `docs/README.md:115`, the historical 0047 index row.
6. *(2026-12-02)* GP6 redirects only a target named `gobble-<os>-…`, not any path. As worded, it would also redirect
   `TestUpdateSymlink`'s `gobble-link`.
7. *(2026-12-02)* `TestUpdateApply` and `TestUpdateRefusesBadImage` became `TestUpdateApplyArchive_0083` and
   `TestUpdateArchiveBadImage_0083`, their assertions unchanged, since the tests table names them as those tests on an
   archive. `0048-PLAN` gets a pointer for them beside the one at `:135`. `TestUpdateArchiveWrongMember_0083` also
   asserts `holds no program`, so that it cannot pass at the base for another reason.
8. *(2026-12-02)* The coordinator asked for a CHANGELOG entry. The repository has no changelog, and none was created.
   The owner ruled, quoted exactly: **"Leave it; the record and release notes cover it (Recommended)"**, the option's
   text: "gobble's existing practice."
9. *(2026-12-02, review)* The README's `sh` install command gains `mkdir -p ~/.local/bin` before `tar`, by the owner's
   ruling, quoted exactly: **"Add `mkdir -p ~/.local/bin` before it (Recommended)"**, the option's text: "Copy-paste
   works on a fresh machine; record amendment." The MADR's outline, item 3, carries the amendment, and Phase 2 step 4
   runs the two lines against a directory that does not exist yet.

### Built and committed at `e230f4c`; open: Phase 2 and Phase 3's checks (0091), 2026-12-22

By `0091-MADR-reconcile-record-status-with-the-code.md` S3. Read at `3ef5b4d`, with `gh release view v0.13.0` read-only; no run
repeated. This replaces the index row's "Phases 2 and 3 wait for the owner's push and tag": Phase 1 was committed as
`e230f4c` and `v0.13.0` was tagged and published (2026-12-12T02:52:12Z).

| Item | Evidence | Held |
| :--- | :--- | :--- |
| Phase 0, re-ground | Phase 0, pass 1 (`:202`) | yes |
| Phase 1, spec, updater, tests, docs; Verification's package and suite runs, the plants | Phase 1, pass 1 (`:214-279`), deviations 1 to 9 (`:281-312`); `e230f4c` | yes |
| Phase 2, step 1 (the rehearsal run succeeds) | no record in this PLAN; the rehearsal ran on a later push, `b39cbc9`, recorded in `0088-PLAN-go-1-27-5-for-the-go-security-release.md:206-211` (run `48917724122`, `build / build` and its five `identity` legs passed) | partly |
| Phase 2, steps 2 and 3 (the staged archives' member listing, mode `-rwxr-xr-x`, `SHA256SUMS` with five lines: G3, G4) | not recorded | no |
| Phase 2, step 4 (the README's commands run as written on each OS) | not recorded | no |
| Phase 3, step 1 (seven assets, `isImmutable` true) | `gh release view v0.13.0 --json assets,isImmutable`: `gobble-darwin-arm64.tar.gz`, `gobble-linux-amd64.tar.gz`, `gobble-linux-arm64.tar.gz`, `gobble-windows-amd64.zip`, `gobble-windows-arm64.zip`, `gobble.spdx.json`, `SHA256SUMS`; `isImmutable` true | yes |
| Phase 3, step 2 (the member listing and `SHA256SUMS` check on the released assets) | `0088-PLAN-...:216-219`: the darwin/arm64 and linux/amd64 archives matched their `SHA256SUMS` lines and held the one member `gobble`; the linux/arm64 archive and both Windows zips are not recorded | partly |
| Phase 3, step 3 (each replaced install, `gobble update --check` exit 0) | `0088-PLAN-...:219-222`: the owner replaced the installs by hand and reported "gobble checks out fine"; the per-install `gobble update --check` exit is not recorded | partly |

This PLAN stays `in-progress`. The open items go to the owner in one prompt (0091-PLAN P2, pass 1); none is repeated here.

### The owner's Phase 3 evidence, and Phase 2's listing (0091), 2026-12-22

The owner ruled on the open items of the entry above, quoted: "gobble update --check passes on linux, macos, and windows". It
is recorded as the owner's Phase 3 step 3 evidence: the per-install `gobble update --check` exit 0 on all three OSes.

Phase 2's listing was read once, read-only, with `gh release view v0.13.0 --json assets` (nothing downloaded or run). The
release holds seven assets, each `uploaded`: `gobble-darwin-arm64.tar.gz` (9448054 bytes), `gobble-linux-amd64.tar.gz`
(10062041), `gobble-linux-arm64.tar.gz` (9065387), `gobble-windows-amd64.zip` (10436912), `gobble-windows-arm64.zip`
(9307525), `gobble.spdx.json` and `SHA256SUMS` (459 bytes, which fits five lines of a 64-character sum, two spaces and the
five names). That matches Phase 2 step 3's five archive names and the seven of Phase 3 step 1, the Windows and linux/arm64
archives included.

It does not show what Phase 2 expects of their contents: each archive's single member (`gobble` or `gobble.exe`) in mode
`-rwxr-xr-x` (G3), `SHA256SUMS`' five lines matching (G4), and the README's commands run as written on each OS (step 4). A
listing of assets cannot show those, and nothing may be downloaded here. So this PLAN stays `in-progress`, open: G3's member
and mode listing for linux/arm64, `gobble-windows-amd64.zip` and `gobble-windows-arm64.zip`, G4's lines, and Phase 2 step 4.
