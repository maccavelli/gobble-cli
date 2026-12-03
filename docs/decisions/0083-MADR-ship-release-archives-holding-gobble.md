---
status: accepted
date: 2026-12-02
decision-makers: repository owner
consulted: "gobble at `83f4f1f`; go-selfupdate-lib `v1.26.3` (`1dffdc9`), read-only; magic-cli-remote at `163397fc`, read-only"
informed: none
---
<!-- markdownlint-disable MD013 MD024 MD033 MD036 MD060 -->

# Ship release archives holding `gobble`, so the installed name is always right

Associated PLAN: [0083-PLAN-ship-release-archives-holding-gobble.md](0083-PLAN-ship-release-archives-holding-gobble.md)

*(2026-12-02: drafted `proposed`. One case is open, O1, the transition for a gobble that still reads bare binaries. Every other row is
decided.)*

*(2026-12-02: accepted. The owner ruled O1, quoted exactly: **"No bridge: replace each install by hand once (Recommended)"**. The
option's text: "README gets an Updating note; your machines (Mac, laptop, Linux) each get the new archive's binary once; old `--check` exits
1 until then." Row G6 is decided and no row is open. The PLAN was approved the same day, quoted exactly: **"Approve; build after 0076 P5a
lands (Recommended)"**. The option's text: "Avoids two writers on docs/architecture.md; ships in the next gobble release.")*

*(2026-12-02, amended during the PLAN's Phase 1 review: the README's `sh` install command gains `mkdir -p ~/.local/bin`, by the
owner's ruling, under "The README's Install section, outline", item 3. No row changes.)*

## Context and Problem Statement

gobble's releases ship five bare binaries named `gobble-<os>-<arch>`, plus `.exe` on Windows. The README's Install section
(`README.md:19-25`) says only "Download the one for your platform … and put it on your `PATH`". It never says the file must be called
`gobble`. On the owner's Windows laptop, gobble ended up installed as `C:\Users\<user>\.local\bin\gobble-windows-amd64.exe`.
magic-cli-remote looks gobble up by the name `gobble`, so its phone client showed gobble as not installed. The owner renamed the file to
`gobble.exe` by hand as a stopgap (2026-12-02).

### The owner's ruling

Quoted exactly: **"gobble: release ships archives holding `gobble`/`gobble.exe`, docs say so (Recommended)"**. The option's text: "The name
a user ends up with is always right; gobble update reads the archive; touches gobble's release workflow, updater asset selector and
README."

### What gobble does, checked at `83f4f1f`

* **F1. The release spec.** `internal/cli/selfupdate-release.json` names one product, `gobble`, five platforms (darwin/arm64, linux/amd64,
  linux/arm64, windows/amd64, windows/arm64), `"packaging": "binary"` (`:13`), and one extra, `gobble.spdx.json` (`:14-16`).
  `TestReleaseSpec` (`internal/cli/release_test.go:17-50`) pins it: its comment says "five raw-binary targets" (`:14`), and it requires
  `PackagingBinary` (`:41-43`).
* **F2. The release workflow.** `.github/workflows/ci.yml` builds and publishes through go-selfupdate-lib's reusable workflows at
  `1dffdc9` (`v1.26.3`): `build` reads the spec (`:191-196`) and `release` publishes on a `v*` tag (`:198-211`). The `sbom` job
  (`:152-189`) saves the dependency graph's SPDX SBOM as the extra. Nothing in `ci.yml` names an asset; the spec is the only place.
* **F3. The updater.** `internal/cli/update.go` embeds the same spec (`:20-31`), so the updater and the release cannot name different assets
  ([0048-MADR-gobble-update-command.md](0048-MADR-gobble-update-command.md) D2). `newUpdater` takes `spec.AssetSelector()` (`:104-107`),
  verifies with `selfupdate.NewImageVerifier` (`:122-125`, `:140`), probes the staged and installed binary with `version --json`
  (`:126-130`, `:145`), and installs with the standalone installer (`:132-135`). It passes no `Unpacker`.
* **F4. The update tests.** `internal/cli/update_test.go` builds bare releases (`gobbleRelease`, `:60-73`), installs to
  `~/.local/bin/gobble[.exe]` (`:96-104`), and pins today's refusal of an archive in `TestUpdateIgnoresArchive` (`:293-306`): a release
  holding only `gobble-<os>-<arch>.tar.gz` exits 1 with `update failed:` and leaves the target unchanged.
* **F5. Other places that name assets.** `scripts/verify_build_metadata.py:91-97` builds two local binaries in a temporary directory
  (`gobble-stamped`, `gobble-unstamped`) and names no release asset. The Makefile builds `bin/gobble$(BIN_EXT)` (`:77`). No other script
  builds or names a release asset.
* **F6. The docs that describe assets** (`docs/decisions` and `docs/reports` excluded): `README.md:19-25` (Install), `:306-308` and
  `:325-326` (Updating); `docs/architecture.md:277-284` (the release jobs); `docs/guides/developing.md:218-219` (the `build` job) and
  `:278-283` (after each release, `gobble update --check` from the previous release exits 10); `docs/README.md:361` (the "I want to…" row for
  `gobble update`). No other fleet repository names a gobble asset outside gobble-cli's own records (a search of `<gitrepos>/go` for
  `gobble-windows`, `gobble-linux`, `gobble-darwin` and `gobble-<os>`).
* **F7. magic-cli-remote.** Its gobble provider's binary name is `gobble` (`internal/provider/gobble/gobble.go:17`, used at `:68` and
  `:110`), resolved by `exec.LookPath` (`internal/provider/launch/launch_unix.go:16`, `launch_windows.go:46`, which honours `PATHEXT`). Its
  `MCREMOTE_PROVIDERS_GOBBLE_BIN` setting can name another path (`docs/guides/config.md:472`). It never runs `gobble update`.

### What go-selfupdate-lib `v1.26.3` already does

gobble requires `v1.26.3` (`go.mod:18`), and `ci.yml` calls its workflows at the same commit. Every line below is at that tag; the files
cited are unchanged between the tag and the checkout's `HEAD` (`git diff --stat v1.26.3 HEAD` touches only `selfupdate/service/servicetest`
and `ci.yml`).

* **L1. Archive packaging is a spec value.** `releasespec.PackagingArchive` (`selfupdate/releasespec/spec.go:32-34`). A platform's `format`
  defaults to `zip` on Windows and `tar.gz` elsewhere (`:90-93`, `FormatFor` `:249-266`). A spec is all archives or all binaries
  (`validate.go:167-168`).
* **L2. The asset name** is `archive.FleetName`: `<product>-<os>-<arch>.tar.gz` or `.zip`, with no version (`selfupdate/archive/select.go:168-176`;
  `spec.AssetName`, `spec.go:268-286`).
* **L3. The build workflow packs one member.** `pack` writes the program as "the one member of an archive", named `gobble` or `gobble.exe`,
  mode 0755, owner 0, the commit time, a fixed gzip header (`internal/cmd/selfupdate-release/pack.go:21-35`). `stage` round-trips each
  archive through the client's own unpacker (`stage.go:203-207`). The workflow's check step prints "unpacks to an executable for its
  platform" for each (`check.go:151`), and the identity job runs the program unpacked from the archive (`identity.go:101-104`).
* **L4. `SHA256SUMS` lists the archives.** `stage` hashes the asset it wrote, the archive when packed (`stage.go:186-211`), and `writeSums`
  writes `<hex>  <name>` lines (`:225`). Extras are not listed (`spec.go:52-53`). The publish workflow attests every staged file
  (`publish-selfupdate-release.yml:380-383`).
* **L5. The client side.** `spec.AssetSelector()` returns `archive.NewSelector` under archive packaging (`spec.go:304-321`): it picks the
  platform's archive and `SHA256SUMS` and marks the selection `Packed` (`select.go:101-144`); a release without the archive is
  `ErrUnsupportedPlatform` (`:132-137`). `spec.Unpacker()` returns `archive.NewUnpacker` (`spec.go:323-333`): it extracts the one regular
  file named `gobble` (`gobble.exe` on Windows) at the top level or one directory down (`unpack.go:193-205`), refuses an archive two tools
  could read differently, and checks the program's executable image for the platform (`unpack.go:132`). The updater checks the archive's
  digest against `SHA256SUMS` before it unpacks (`updater.go:330-346`).
* **L6. The library refuses two mismatches.** An `Unpacker` beside `NewExactAssetSelector`, or beside `NewImageVerifier`, fails
  `selfupdate.New` (`updater.go:103-122`). A `Packed` selection with no `Unpacker` fails before any download (`types.go:298-301`).
* **L7. A bare-binary updater against an archive release.** The exact selector finds no `gobble-<os>-<arch>[.exe]` and returns
  an error that reads `release <tag> has no exact asset "<name>": selfupdate: unsupported platform` (`selfupdate/assets.go:108-111`). Check mode selects too
  (`checker.go:244`), so `--check` fails the same way. `selfupdate/cli.Exit` prints `update failed: <error>` (`cli/run.go:360-368`), and
  gobble exits 1. `TestUpdateIgnoresArchive` (F4) is that behaviour, pinned in every gobble from `v0.5.0` to `v0.12.0`.
* **L8. The update keeps the running file's name.** The installer resolves `os.Executable` and replaces that path (`target.go:58-72`). It
  never renames.

So **no go-selfupdate-lib change is needed.** gobble is the first fleet consumer of archive packaging: `magic-cli-remote`,
`prepare-commit-msg` and `mcp-server-duckduckgo` all ship `"packaging": "binary"`.

## Decision Drivers

* The ruling: the name a user ends up with is always `gobble` (`gobble.exe`), the docs say so, and `gobble update` reads the archive.
* The updater and the workflow keep reading one spec (0048-MADR D2).
* No backward-compatibility engineering unless the owner asks for it (the owner is the only user).
* No change to go-selfupdate-lib unless one is needed.

## Considered Options

* **A. Archive packaging through the release spec, with the library's default formats and names.**
* **B. Archive packaging with one format, `tar.gz`, for every platform.**
* **C. Keep bare binaries and generate the library's installers (`install.sh`, `install.ps1`), which install under the right name.**

## Decision Outcome

Chosen option: "A. Archive packaging through the release spec, with the library's default formats and names", because it is the ruling,
it needs one spec value and no library change (L1 to L5), and both the workflow and the updater follow the spec. Under B, PowerShell's
`Expand-Archive` cannot open a Windows download, since it reads only zip. C is not the ruling: a user who downloads by hand still gets a
file with the wrong name.

The transition for a gobble that reads only bare binaries is open (O1), so the record is `proposed`. *(2026-12-02: O1 ruled, option 1;
row G6 decided; accepted.)*

### State table

| Row | Condition | Status | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- | :--- |
| G1 | The archive format for each OS | decided | `tar.gz` on darwin and linux, `zip` on windows: the library's default, so the spec sets `"packaging": "archive"` and no `format` (L1). tar keeps the 0755 mode the workflow writes (L3), so the extracted file runs on macOS and Linux with no `chmod`, and both ship `tar`. Windows opens a zip in Explorer and in `Expand-Archive`, which does not read `tar.gz`. | `TestReleaseSpec_0083/formats`: `spec.Packaging` is `archive`, and `spec.FormatFor` gives `tar.gz` for darwin/arm64, linux/amd64 and linux/arm64, and `zip` for windows/amd64 and windows/arm64 | GP1 |
| G2 | The asset names | decided | `gobble-darwin-arm64.tar.gz`, `gobble-linux-amd64.tar.gz`, `gobble-linux-arm64.tar.gz`, `gobble-windows-amd64.zip`, `gobble-windows-arm64.zip` (L2). No version in the name. `SHA256SUMS` and `gobble.spdx.json` keep their names. A release has seven assets, as today. | `TestReleaseSpec_0083/names`: `spec.AssetName("gobble", p)` for each target equals the literal name above | GP2 |
| G3 | What an archive holds | decided | One member: `gobble` (darwin, linux) or `gobble.exe` (windows), at the top level, mode 0755. No LICENSE, README or NOTICE: the shared workflow packs one member (L3), adding files needs a go-selfupdate-lib change the ruling does not ask for, and the license files stay in the repository and in GitHub's source archive of each tag, as with today's bare binaries. | The workflow side is the library's own (`pack_test.go`, and the round trip and check of L3 on every CI run). gobble's side: `TestUpdateApplyArchive_0083` extracts `gobble[.exe]` from a test archive. PLAN Phase 2 lists the members of the five archives the CI rehearsal stages, and Phase 3 those of the release | none: no gobble code writes an archive |
| G4 | `SHA256SUMS` and the SBOM | decided | `SHA256SUMS` lists the five archives by asset name, not the program inside (L4). The updater checks the archive against its line, and against GitHub's asset digest, before unpacking (L5). `gobble.spdx.json` is still the one extra from the `sbom` job, unchanged, and, as today, not in `SHA256SUMS`. The publish workflow attests every asset, archives included (L4). | `TestReleaseSpec_0083/extras` (the one extra, `gobble.spdx.json`, from the extras artifact); `TestUpdateArchiveChecksum_0083`: an archive whose `SHA256SUMS` line is another file's digest exits 1 with `integrity`, and the target is unchanged | GP3 (extras); none for the checksum: the check is the library core's, and the test guards against a future gobble selector |
| G5 | How `gobble update` selects, verifies and extracts | decided | `newUpdater` keeps `spec.AssetSelector()`, which under archive packaging is `archive.NewSelector`, and adds `spec.Unpacker()` as `Config.Unpacker` (L5). `NewImageVerifier` leaves `Verifiers`, because the library refuses it beside an Unpacker (L6), and the unpacker checks the program's image instead. The probes are unchanged: the staged program, then the installed one. The library needs no change. This changes 0048-MADR D2's `Verifiers` bullet (see More Information). | `TestUpdateApplyArchive_0083`: the running platform's archive holds the test binary; `update --yes` exits 0, prints `gobble: updated v0.3.1 -> v0.4.0`, and the target's bytes are the test binary's; the probe ran on the staged program and then on the target. `TestUpdateArchiveBadImage_0083`: the archive's `gobble` is a shell script, so exit 1 with `integrity` and the target is unchanged. `TestUpdateArchiveWrongMember_0083`: the archive holds `gobble-<os>-<arch>[.exe]` and no `gobble[.exe]`, so exit 1 and the target is unchanged. `TestUpdateDryRunArchive_0083`: `--dry-run --yes` exits 0, the target is unchanged, and the probe ran on the staged program. `TestUpdateCheck`, `TestUpdateJSON`, `TestUpdateRelease` and the other fixture tests serve archive releases. | GP4, GP5 |
| G6 | An older gobble (`v0.5.0` to `v0.12.x`, bare-binary updater) runs `gobble update` or `--check` against the first archive release | decided *(2026-12-02, the owner's ruling on O1, option 1)* | No bridge. The first archive release ships archives only. An older gobble's `update` and `--check` exit 1 with L7's line: one `update failed:` line whose error includes `release vX.Y.Z has no exact asset "gobble-<os>-<arch>[.exe]"` and `unsupported platform`. Its target is unchanged. The owner's installs (this Mac, the Windows laptop, the Linux machine, and WSL if gobble is there) each get the new archive's `gobble` by hand once (PLAN Phase 3). The README's Updating section gains a bullet beside the v0.4.0 one (`README.md:325-326`), outlined: "**v0.12.x and earlier cannot read the archives.** From the first archive release on, their `gobble update` and `gobble update --check` exit 1 with `unsupported platform`. Replace one of those once by hand with the `gobble` (`gobble.exe`) from your platform's archive (Install, above). From then on `gobble update` keeps it current." `docs/guides/developing.md:278-283`'s after-release update check starts with the release after the first archive release. | Old side: `TestUpdateIgnoresArchive` in `v0.12.0` (F4, L7), that release's own pin, which cannot change. New side: G10's test. The hand replacement is checked in PLAN Phase 3: `gobble update --check` exits 0 from each replaced install. | none, because G6 changes no code: the old behaviour is released code, and the new side's plant is G10's (GP2) |
| G7 | The running file has a non-standard name, such as `gobble-windows-amd64.exe` | decided | The update replaces that file in place and keeps its name (L8). gobble neither renames it, nor creates `gobble[.exe]` beside it, nor warns. The name is the user's: a script, a shortcut or magic-cli-remote's `MCREMOTE_PROVIDERS_GOBBLE_BIN` may name it (F7), and the library has no rename. The README tells a user with such a name to rename it once (G8). | `TestUpdateKeepsName_0083`: the target is `~/.local/bin/gobble-<os>-<arch>[.exe]`; after `update --yes` that path holds the test binary, and the directory holds no `gobble` or `gobble.exe` | GP6 |
| G8 | The docs | decided | The README's Install section becomes the outline below; the README's Updating section and `docs/guides/developing.md`, `docs/architecture.md` and `docs/README.md` change as the PLAN's docs rows say; 0048's records get dated pointers, not rewrites. | The PLAN's docs rows, and a search after the docs step: no "release binary", "raw-binary", "five binaries" or "five release binaries" outside `docs/decisions` and `docs/reports`; each README command run once on its OS against the CI rehearsal's archives (PLAN Phase 2) | none |
| G9 | Every place that builds or names an asset | decided | Only the spec changes on the build side (`selfupdate-release.json:13`). `ci.yml` (F2), `scripts/verify_build_metadata.py` and the Makefile (F5) do not change. On the client side: `update.go` (G5), `release_test.go` and `update_test.go` (F1, F4). | `TestReleaseSpec_0083` | GP2 |
| G10 | An archive-reading gobble meets a release with no archive for its platform, such as `--release v0.12.0` (bare binaries) | decided | Refused: exit 1, one `update failed:` line whose error includes the selector's `release v0.12.0 has no asset "gobble-<os>-<arch>.<ext>"` and `unsupported platform` (L5); the target is unchanged. Going back to a bare release is done by hand. | `TestUpdateRefusesBareRelease_0083`, which replaces `TestUpdateIgnoresArchive`: a release holding only the bare binary and its `SHA256SUMS` line exits 1, stderr names the archive asset, and the target is unchanged | GP2 |
| G11 | Both formats on a real host | decided | The updater picks the running platform's format, so the zip path runs only on Windows and the tar.gz path on macOS and Linux. The update tests run on all three. | The PLAN's verification: the update tests on this Mac, on Linux, and on Windows | none |
| G17 | What an install or dry run reports | decided | The library adds one event before it extracts: `unpacking`, naming the archive (`selfupdate/types.go:746-748`, `:784-785`). The text reporter shows it, and `--json` writes a line with `"kind":"unpacking"` and `"asset":"<archive>"`. No consumer parses gobble's update stream: magic-cli-remote never runs `gobble update` (F7), and the README promises no event list. | `TestUpdateDryRunArchive_0083/json`: `--dry-run --yes --json` writes a line with `kind` `unpacking` and `asset` equal to the running platform's archive name, and the last line is the `result` | GP4 |
| G12 | Archives that are malformed, ambiguous, oversized or encrypted | out of scope | The library's unpacker refuses them, and its own tests pin each refusal (the archive package doc, `selfupdate/archive/doc.go:11-30`). gobble adds no rule. | | |
| G13 | macOS quarantine on a browser-downloaded archive | out of scope | Not probed here. A browser download carries the same quarantine as today's bare binary. `gobble update` downloads with Go's HTTP client, as today. | | |
| G14 | The library's generated installers (`install.sh`, `install.ps1`) | out of scope | Not in the ruling (option C). Follow-up FU1. | | |
| G15 | `go install` and local builds | out of scope | Both already produce `gobble[.exe]` (README "From source"; `make bin/gobble`). Unchanged. | | |
| G16 | magic-cli-remote says only "not installed" when gobble is on `PATH` under another name | out of scope | Another repository. Follow-up FU2. | | |

### The README's Install section, outline

`README.md:19-25` becomes, in this order:

1. **A release archive.** "Download the archive for your platform from the releases", linked to the releases page as today, followed by a table of platform and archive
   name: the five names of G2, with the platform in words (macOS on Apple silicon, Linux x86-64, Linux Arm64, Windows x86-64, Windows Arm64).
2. "Each holds one file, `gobble` (`gobble.exe` on Windows). Extract it into a directory on your `PATH` under your home directory, such as
   `~/.local/bin`, and keep that name." Then the reason: other programs, such as magic-cli-remote, find gobble by that name, and
   `gobble update` replaces only a file under your home directory, keeping its name.
3. Two commands:

   ```sh
   tar -xzf gobble-linux-amd64.tar.gz -C ~/.local/bin
   ```

   ```powershell
   Expand-Archive gobble-windows-amd64.zip -DestinationPath $HOME\.local\bin -Force
   ```

   *(2026-12-02, amended: `tar -C` does not create its directory, so the `sh` command fails on a machine with no
   `~/.local/bin`; `Expand-Archive` creates its destination. The owner ruled, quoted exactly: **"Add `mkdir -p ~/.local/bin`
   before it (Recommended)"**, the option's text: "Copy-paste works on a fresh machine; record amendment." The `sh` command
   is now:)*

   ```sh
   mkdir -p ~/.local/bin
   tar -xzf gobble-linux-amd64.tar.gz -C ~/.local/bin
   ```

4. Checking a download: "Check the archive against the release's `SHA256SUMS` first", then `sha256sum -c --ignore-missing SHA256SUMS` on
   Linux, `shasum -a 256 -c --ignore-missing SHA256SUMS` on macOS, and in PowerShell, compare `(Get-FileHash <archive>).Hash` with the
   archive's line. Then: "Every release also carries an SPDX SBOM, `gobble.spdx.json`." (The PLAN runs each command on its OS before the
   first archive release. A command that does not work as written is a deviation.)
5. "Installed an earlier release under its download's name, such as `gobble-windows-amd64.exe`? Rename it to `gobble` (`gobble.exe`)." (G7)

"From source" and the pure-Go line (`:26-32`) are unchanged.

### Open cases

*(2026-12-02: O1 ruled, option 1, "No bridge: replace each install by hand once (Recommended)". Row G6 holds the decision. The options
below are kept as they were put to the owner.)*

**O1. The transition (G6).** The first archive release is the first `gobble update` from `v0.5.0` to `v0.12.x` cannot read (L7). The
owner is the only user, and the standing rule is no backward-compatibility engineering unless asked.

1. **No bridge: archives from the first archive release; replace older installs once by hand (Recommended).** An older gobble's
   `update` and `--check` exit 1 with L7's line. The README's Updating section gains a bullet: "**v0.12.x and earlier cannot read the
   archives.** Replace one of those once by hand with the archive's `gobble` for your platform (Install, above); from then on `gobble update`
   keeps it current." This sits beside the existing v0.4.0 bullet (`README.md:325-326`). `docs/guides/developing.md:278-283`'s
   after-release check starts with the release after the first archive release. Test: none new on the old side, since
   `TestUpdateIgnoresArchive` in `v0.12.0` already pins that gobble's exit 1 on an archive-only release (F4, L7); G10's test pins the new
   side. Cost: each install the owner has (this Mac, the Linux machine, the Windows laptop, WSL if gobble is there) is replaced by hand once;
   until then an older `--check` reports an error (exit 1), not an update (exit 10).
2. **A stepping-stone release.** One more release ships bare binaries with an updater that already reads archives; the release after it
   ships archives. Cost: two releases. For one release the updater's embedded spec differs from the spec the workflow builds from, which
   breaks 0048-MADR D2 and needs a second spec file and its own test. An install that skips the stepping stone still needs
   `--release <stepping stone>` first, or a hand replacement.
3. **Archives and bare binaries side by side for one or more releases, through a go-selfupdate-lib change.** Today the library refuses a
   mixed spec (`validate.go:167-168`), and an extra is not in `SHA256SUMS` (`spec.go:52-53`). A bare binary shipped as an extra would
   therefore fail an older updater's checksum check, so the library would need a dual-packaging mode that lists both. Cost: a
   go-selfupdate-lib record, release and gobble pin bump before this ships; the releases double in size; a later gobble record removes the
   bare assets, and whoever skips those releases replaces by hand anyway.

### Consequences

* Good, because a download unpacks to a file named `gobble` (`gobble.exe`), the name magic-cli-remote and the docs use.
* Good, because the change is one spec value, a few lines in `newUpdater`, tests, and docs. The library already does the rest.
* Neutral, because a manual install is now download, check, extract, rather than download, check, rename, `chmod`.
* Bad, because an older gobble cannot update across the change on its own (O1).
* Bad, because gobble is the fleet's first archive-packaged release, so the library's archive path meets production here first. Its own
  end-to-end tests and the CI rehearsal of every push are the guard.

### Confirmation

The PLAN's tests, one per decided row, each with its plant caught on a scratch clone; the CI rehearsal on the pushed change, whose five
archives are listed member by member and opened with the README's commands on each OS; on the first archive release, the release's
seven assets and the after-release check in `docs/guides/developing.md`, as O1's ruling sets it; `make check-records`.

## Pros and Cons of the Options

### A. Archive packaging, the library's defaults

* Good, because it is the ruling, and both the workflow and the updater follow one spec value.
* Good, because every OS gets the archive its own tools open.
* Bad, because the release holds two formats, so the README shows two extract commands.

### B. `tar.gz` everywhere

* Good, because there is one format and one extract command (`tar` ships with current Windows).
* Bad, because `Expand-Archive` cannot open it.
* Bad, because it needs a `format` on each Windows platform in the spec, where A needs none.

### C. Bare binaries and generated installers

* Good, because a scripted install always lands as `gobble`.
* Bad, because a manual download keeps the wrong name, the problem the ruling solves.
* Bad, because it is not the ruling.

## More Information

* **Relation to [0048-MADR-gobble-update-command.md](0048-MADR-gobble-update-command.md).** This record changes three of its statements
  and supersedes nothing else: D2's `Verifiers` bullet (`NewImageVerifier`) gives way to the archive unpacker (G5); the spec's "packaging
  `binary`" (0048-MADR `:37`) becomes `archive` (G1); and its PLAN's `TestUpdateIgnoresArchive` gives way to
  `TestUpdateRefusesBareRelease_0083` (G10). The PLAN adds dated pointers to both 0048 files. It does not rewrite them.
* **Follow-ups, not built here.** **FU1.** The library's generated installers (G14). **FU2.** magic-cli-remote could say where it looked
  and name `MCREMOTE_PROVIDERS_GOBBLE_BIN` when gobble is not found (G16). This needs a record in that repository. **FU3.** gobble could
  warn when its own file is not named `gobble[.exe]` (G7 decides against it here).
* Library records, in go-selfupdate-lib: `docs/decisions/0012-MADR-archive-assets-and-macos-codesign.md`,
  `docs/decisions/0013-MADR-build-and-stage-release-workflow.md`, `docs/decisions/0015-MADR-remediate-third-debugging-pass-findings.md`.
