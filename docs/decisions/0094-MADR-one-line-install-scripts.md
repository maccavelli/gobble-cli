---
status: "accepted"
date: 2026-12-26
decision-makers: the owner
consulted: none
informed: gobble users installing from a release
---

# Give gobble one-line install scripts by turning on go-selfupdate-lib's generated installers

Associated PLAN: [0094-PLAN-one-line-install-scripts.md](0094-PLAN-one-line-install-scripts.md)

*(2026-12-26, first draft. `python3 scripts/check_records.py --next` printed `0090`; `0090` is another session's
untracked pair in the shared tree (`0090-MADR-background-jobs-for-shell-commands.md`, cited as such in
`0091-MADR-reconcile-record-status-with-the-code.md` and `0092-MADR-file-access-errors-and-elevated-windows-runs.md`),
so this record takes `0094`, the next number no record uses on any branch. Three rows are open, O1 to O3, so the status
is `proposed`.)*

*(2026-12-26, the owner's rulings: option B, and O1 to O3, quoted exactly: O1 **"\"gobble\" (Recommended)"**, O2
**"Programs\gobble, README updated (Recommended)"**, O3 **"Local harness + tag-only CI check (Recommended)"**. Each is
recorded as a decided row (S24, S7, S23) under "Owner's rulings, 2026-12-26" below; the options stay as they were put.
No row is open, so the status is `accepted`. The paired PLAN stays `proposed` until the owner approves it.)*

## Context and Problem Statement

The owner's request, quoted exactly: **"gobble-cli has no one-line install scripts like mcp-server-magictools has for
macos, linux, and windows, to make the installation easy for end users. I want to scope and spec a small record pair
covering getting these 1-line install scripts into place for gobble-cli"**.

Today a user installs gobble by hand: download the platform's archive, check it against `SHA256SUMS`, extract `gobble`
(`gobble.exe`) into a directory on `PATH` ([README.md:19-52](../../README.md)), or build with `go install`
(`README.md:54-58`). There is no `curl … | sh` or `irm … | iex` line. This record decides how gobble gets those lines.
It does not build them.

[0083-MADR-ship-release-archives-holding-gobble.md](0083-MADR-ship-release-archives-holding-gobble.md) left exactly
this out: its row G14, "The library's generated installers (`install.sh`, `install.ps1`)", is `out of scope`, follow-up
FU1. This record takes up FU1.

### What gobble ships, checked at `00b9a4d`

* **F1. The release spec.** [`internal/cli/selfupdate-release.json`](../../internal/cli/selfupdate-release.json) lists
  one product, `gobble`, from `./cmd/gobble`, with `identity_args` `["version", "--identity"]` (`:4`); five platforms,
  darwin/arm64, linux/amd64, linux/arm64, windows/amd64, windows/arm64 (`:6-12`); `"packaging": "archive"` (`:13`);
  one extra, `gobble.spdx.json` (`:14-16`). It has no `installer` field. The same spec is at `v0.13.0`
  (`git show v0.13.0:internal/cli/selfupdate-release.json`, byte-identical content).
* **F2. The asset names.** `gobble-<os>-<arch>.tar.gz` on darwin and linux, `gobble-<os>-<arch>.zip` on windows, with no
  version; each archive holds one member, `gobble` or `gobble.exe`; `SHA256SUMS` lists the archives
  (`internal/cli/release_test.go:34-81`; 0083-MADR G1 to G4). A release has seven assets: five archives, `SHA256SUMS`
  and `gobble.spdx.json` (`docs/guides/developing.md:279-281`).
* **F3. The pipeline.** `.github/workflows/ci.yml:191-196` calls go-selfupdate-lib's
  `build-selfupdate-release.yml` at `v1.26.4` with `spec-path: internal/cli/selfupdate-release.json`, and `:198-211`
  its `publish-selfupdate-release.yml` at the same commit, with `extra-assets-json` taken from the build's outputs and
  `attestations: write` (`:201-204`). The build rehearses on every push off a tag, stamped `rehearsal-<commit>`
  (`docs/guides/developing.md:219-222`). There is no goreleaser configuration and no Makefile release target.
* **F4. The library pin.** `go.mod:18` requires `github.com/maccavelli/go-selfupdate-lib v1.26.4`, the workflows' pin.
  `v1.27.0` is the library's latest tag; `git diff --stat v1.26.4 v1.27.0` touches no installer file.
* **F5. `gobble update`.** `internal/cli/update.go:24-31` embeds the spec and parses it with `releasespec.Parse`;
  `newUpdater` (`:99-154`) takes the spec's archive selector and unpacker. It replaces only a regular file under the
  home directory (`update.go:69-70`; `README.md:346-349`).
* **F6. The identity line.** `gobble version --identity` prints the library's identity line, `<tag> (release)
  <commit>` (`internal/cli/version.go:19-21`); `internal/cli/main_test.go:256-257` pins
  `v1.2.3 (release) 4e25c8a01234\n`.
* **F7. Where gobble keeps things.** Config in `$XDG_CONFIG_HOME/gobble` (`%APPDATA%\gobble`); data, state and cache in
  the XDG directories (`%LOCALAPPDATA%\gobble\…`); each movable by `GOBBLE_CONFIG_DIR`, `GOBBLE_DATA_DIR`,
  `GOBBLE_STATE_DIR`, `GOBBLE_CACHE_DIR` or `GOBBLE_HOME` (`README.md:300-312`). `settings.yaml` is created from a
  template on the first run (`README.md:316-317`). gobble installs no service (`README.md:5`).
* **F8. The `GOBBLE_` names gobble reads.** A search of every `.go` file finds `GOBBLE_HOME`, the four directory
  variables, `GOBBLE_EDITOR`, `GOBBLE_SESSION_*`, `GOBBLE_PROVIDER`, `GOBBLE_MODEL`, `GOBBLE_THINKING_LEVEL`,
  `GOBBLE_COMPLETE*` and test-only names. None is `GOBBLE_VERSION`, `GOBBLE_INSTALL_DIR`, `GOBBLE_NO_HOOKS` or
  `GOBBLE_NO_PATH_UPDATE`.
* **F9. The Install section's Windows path.** The README's manual Windows step extracts into `$HOME\.local\bin`
  (`README.md:42-44`).

### What mcp-server-magictools' installers do (the model the owner named), `main`

* **M1. The one-liners.** `curl -fsSL https://github.com/maccavelli/mcp-server-magictools/releases/latest/download/install.sh | sh`
  and `irm https://github.com/maccavelli/mcp-server-magictools/releases/latest/download/install.ps1 | iex` (its
  `README.md:24`, `:30`). The scripts are release assets: its CI stages `scripts/install.sh` and `scripts/install.ps1`
  beside the binaries (its `.github/workflows/ci.yml:480-481`) and publishes them as `extra-assets-json:
  '["install.sh","install.ps1"]'` (`:552`).
* **M2. What they do.** Hand-written, about 260 lines of POSIX `sh` and 345 of PowerShell. `install.sh` reads `uname`,
  takes only linux/amd64 and darwin/arm64 (`scripts/install.sh:54-80`); downloads `SHA256SUMS` and the bare binary from
  `latest/download` or `download/v<X.Y.Z>` (`:125-138`); accepts exactly one canonical or legacy line, a 64-hex hash, and
  refuses a mismatch with exit 2 (`:82-123`); installs into `~/.local/bin`, keeps `<name>.prev` (`:140-149`); prints
  PATH advice, edits no profile (`:151-160`); has `--version`, `--dir`, `--dry-run`, `--verbose`, `--uninstall` and the
  variables `MCP_MAGICTOOLS_VERSION`, `MCP_MAGICTOOLS_INSTALL_DIR` (`:172-208`). `install.ps1` runs as one script block
  so `irm | iex` keeps `[CmdletBinding()]` (`scripts/install.ps1:18-23`), asks the GitHub API for the release and refuses
  a draft, prerelease or non-immutable one (`:170-223`), checks `SHA256SUMS` and GitHub's digest (`:72-123`, `:225-238`),
  installs to `%LOCALAPPDATA%\Programs\magictools` (`:267-269`), and prints PATH advice (`:248-256`). Neither runs
  `configure`, `init` or a service install (`scripts/install.sh:6-7`).
* **M3. How they are tested.** Offline harnesses: `scripts/install_test.sh` (stub `uname`, fixture releases, a
  `corrupt` plant) and `scripts/install_ps1_test.py` (about 40 cases, `build_cases` at `:506-583`, `mismatch` as R9,
  the `iex` forms as R32 to R34) run in the Linux job under `sh -n`, shellcheck and pwsh (its `ci.yml:129-152`) and on
  Windows under pwsh and Windows PowerShell 5.1 (`:333-339`). Before a tag publishes, `installer-check` installs the
  staged release with its own installers on linux `install.sh`, windows `install.ps1` pwsh and windows `install.ps1`
  powershell (`:497-530`, `scripts/release_install_check.py`), and the publish job needs it (`:538-542`).
* **M4. Its records.** `0027-MADR-make-the-installers-honour-the-canonical-release-contract.md` (accepted 2026-12-04:
  the checksum contract D1 to D4, the PowerShell harness D6/D7, the release install gate D10, the API checks D11/D12,
  the script-block wrap D13) and `0059-MADR-ignore-console-wrapping-in-the-powershell-installer-test.md`.

### The second model: magic-cli-remote moved off hand-written installers

magic-cli-remote had hand-written installers (its `0097-MADR-linux-curl-installer.md`,
`0104-MADR-installer-linux-and-macos.md`) and deleted them in `b89b5367` ("refactor(installer): remove legacy
bootstrap scripts": `scripts/install.sh` 1,120 lines, `scripts/install.ps1` 381, and about 1,800 lines of their tests
and CI steps removed). Its README now says: "Each release publishes its own `install.sh`, generated from the release by
go-selfupdate-lib". Its one-liners kept their URLs.

### What go-selfupdate-lib `v1.26.4` already provides

* **L1. A spec field turns the installers on.** `releasespec.Installer` (`selfupdate/releasespec/installer.go:34-50`):
  present, even empty, the build workflow generates `install.sh` when the spec lists a non-Windows platform and
  `install.ps1` when it lists a Windows one (`InstallerScripts`, `:117-140`). `name` names the Windows folder
  `%LOCALAPPDATA%\Programs\<name>` and the default variable prefix; empty means the repository's name
  (`InstallerName`, `:142-149`), so `gobble-cli` here. `env_prefix` defaults to the name upper-cased with each other
  character as `_` (`InstallerEnvPrefix`, `:151-174`), so `GOBBLE_CLI`. Up to 8 hooks (`:47-62`).
* **L2. Generated per release, never committed.** The build renders the templates
  (`internal/cmd/selfupdate-release/installer/install.sh`, `install.ps1`) with the release's repository, tag, products,
  platforms and formats (`render.go:46-59`, `:214-219`; `stage.go:149`, which passes the stamp version). They are
  extras, published and attested with the release, not listed in `SHA256SUMS` (`docs/guides/building-releases.md:418-423`).
  A spec listing `install.sh` as a hand-written extra is refused (`building-releases.md:372`).
* **L3. What `install.sh` does.** Fetches only from its own tag over HTTPS, `curl --proto '=https' --tlsv1.2` or a
  `wget` with `--https-only`, refusing BusyBox `wget` (`install.sh:106-124`); hashes with `sha256sum`, `shasum` or
  `openssl`, none being exit 1 (`:126-139`); accepts exactly one `<64 lower-hex>  NAME` line (`:141-155`); detects
  linux/darwin and amd64/arm64, Rosetta read as arm64 (`:177-194`); refuses a platform the release lacks, listing the
  ones it ships (`:450-453`); extracts `tar.gz` and `zip` members by exact name (`:369-381`); installs into
  `~/.local/bin` or `--dir`, refuses root without `--allow-root` (`:426-442`); keeps `<name>.prev`, runs the identity
  command and restores the previous binary with exit 2 unless it prints `<tag> (release)` with an optional 12-character
  commit (`:262-283`, `:495-506`); prints PATH advice only (`:510-513`); `--uninstall` removes the program and its
  `.prev`, leaving configuration (`:303-342`). Exit codes 0 to 3 (`:14-19`). The `latest/download` URL serves the latest
  release's installer, which installs its own tag; no API is asked for "latest" (`building-releases.md:468-470`).
* **L4. What `install.ps1` does.** One script block, so a truncated download runs nothing and nothing stays in the
  caller's session (`install.ps1:11-16`); adds TLS 1.2 on Windows PowerShell 5.1 (`:470-471`); reads the native
  architecture from the registry (`:143-147`); opens `zip` members by exact name (`:152-169`); installs into
  `%LOCALAPPDATA%\Programs\<name>` (`:480`); updates the user `Path` in the registry, keeping its value type, unless
  `-NoPathUpdate` or `<PREFIX>_NO_PATH_UPDATE=1` (`:227-245`, `:487`, `:624-626`); renames a running `.exe` rather than
  overwriting it (`building-releases.md:489-497`). Under `iex` it never exits the caller's session
  (`building-releases.md:562-563`); `irm … | iex` takes options only through the variables or the script-block form
  (`:517-519`).
* **L5. Tested in the library's CI.** `install.sh` under dash and bash, under sh and bash on macOS, under BusyBox ash in
  Alpine and under Debian (the library's `.github/workflows/ci.yml:50-55`, `:357-389`); `install.ps1` under Windows
  PowerShell 5.1 and PowerShell 7, each as a file, through `irm … | iex` and as a script block
  (`installer_ps_test.go:29-30`, `:628`); `tar.gz` and `zip` archives (`installer_sh_test.go:338`,
  `installer_ps_test.go:747`); shellcheck `-s sh`, `dash -n` and PSScriptAnalyzer on the templates and on staged sets
  (`scripts/check-installers.sh:1-14`; the library's `ci.yml:245-250`, `:469-485`).
* **L6. ASCII.** Neither template holds a byte above 127 at `v1.26.4` (checked byte by byte), and the rendered values
  are ASCII by rule (`render.go:50`; `installer.go:66-74`).
* **L7. The floor.** A module embedding a spec with `installer` must require `v1.10.0` or later
  (`building-releases.md:425-431`). gobble requires `v1.26.4` (F4).

## Decision Drivers

* The owner's request: one line per OS, as easy as magictools'.
* One source for what a release contains: the spec the build reads and `gobble update` embeds (0048-MADR D2).
* No second copy of installer logic to keep correct in gobble when the library's is tested on more shells than gobble
  could cheaply reach.
* The fleet direction: magic-cli-remote replaced its hand-written installers with the library's.
* Whatever the installer leaves must be what `gobble update` can keep current.
* Conserve tokens and CI minutes without losing a check that protects a user.

## Considered Options

* **A. Port magictools' hand-written scripts** into gobble's `scripts/`, adapted to archives, with their harnesses and a
  release install gate.
* **B. Turn on go-selfupdate-lib's generated installers** with an `installer` block in the release spec, and test
  gobble's real release with them.
* **C. Document `go install` and the manual archive only**: no scripts.

A fourth shape, a shared installer library in go-shared, is not an option of its own: go-selfupdate-lib already is
that shared library (L1, L2), and go-shared holds no installer.

## Decision Outcome

Chosen option: **"B. Turn on go-selfupdate-lib's generated installers"**, because it gives the owner's one-liners on
all three OSes from a one-field spec change, with templates the library already tests under dash, bash, BusyBox ash,
both PowerShells and all three PowerShell run forms (L5), over gobble's exact asset names and archive formats (L3, L4),
and with no installer code in gobble to drift from the release contract, which magictools needed a 505-line record to
repair (M4). magic-cli-remote made the same move (the second model).

### State table

Row ids are this record's. "Harness" is the PLAN's `scripts/check_installers.py`; its case names are the PLAN's.

| Row | Case | State | Outcome | Test |
| :--- | :--- | :--- | :--- | :--- |
| S1 | The mechanism | decided | `internal/cli/selfupdate-release.json` gains an `installer` block (fields per O1); the build workflow renders `install.sh` and `install.ps1` per release (L1, L2). Nothing installer-shaped is committed in gobble | `TestReleaseSpec_0083/installer`: `spec.InstallerScripts()` is `[install.sh install.ps1]` |
| S2 | Supported OS and arch | decided | The spec's five platforms (F1): `install.sh` on darwin/arm64, linux/amd64, linux/arm64; `install.ps1` on windows/amd64 and windows/arm64. Rosetta is read as arm64 (L3); a Windows x64 shell on Arm64 gets arm64 (L4). darwin/amd64, 32-bit ARM and any other OS exit 1 listing the shipped platforms (L3) | harness `unsupported-platform` (a stub `uname` printing `Darwin`/`x86_64`): exit 1, the message lists `darwin/arm64`, nothing written |
| S3 | Asset naming | decided | Unchanged (F2). The release gains two extras, `install.sh` and `install.ps1`, not in `SHA256SUMS` (L2): nine assets | `TestReleaseSpec_0083/names` unchanged and green; harness `staged-set` checks both installers present and absent from `SHA256SUMS` |
| S4 | Checksum verification | decided | Strict `SHA256SUMS` line per archive before anything is installed; a mismatch exits 2 with nothing changed; no hash tool is exit 1 (L3, L4) | harness plant `checksum-mismatch`: one byte of the platform's archive flipped after staging; exit 2, the previous `gobble` byte-identical |
| S5 | Signature and provenance | decided | Optional `--verify-attestation` (`-VerifyAttestation`) through a logged-in `gh` (L3; the release job already attests, F3). No cosign, minisign, Authenticode or macOS codesign: the spec signs nothing, and signing is not in the request | none in gobble: the library's tests pin the flag; README states it |
| S6 | Install location, Linux and macOS | decided | `~/.local/bin`, the folder the README already names (`README.md:32-39`), so a hand install there is replaced in place. `--dir DIR` or `<PREFIX>_INSTALL_DIR` overrides. Never `sudo`; root refused without `--allow-root` (L3) | harness `fresh` (installs into a temp `--dir`) and `reinstall` |
| S7 | Install location, Windows | decided *(2026-12-26, the owner's ruling on O2, option 1)* | `%LOCALAPPDATA%\Programs\gobble`, the installer's default with S24's name (L4). The README's manual Windows step extracts there too, and a note says an older `$HOME\.local\bin\gobble.exe` should be deleted, or kept by installing with `-InstallDir $HOME\.local\bin` | harness `fresh` on Windows: with no `-InstallDir` and a temporary `LOCALAPPDATA`, `gobble.exe` lands in `<LOCALAPPDATA>\Programs\gobble`; P4 docs row |
| S8 | `gobble update` after a scripted install | decided | Both defaults sit under the home directory, so `gobble update` keeps them current (F5). A `--dir` outside it (for example `/usr/local/bin` with `--allow-root`) installs, and `gobble update` then refuses it, as for any binary outside home; the README says so | none new: `gobble update`'s home rule is pinned by its own tests (0048-MADR); a docs row |
| S9 | PATH, Linux and macOS | decided | A one-line `export PATH=…` advice when the folder is not on `PATH`; no shell profile is edited (L3), as magictools (M2) | harness `fresh`: the advice line appears when the temp `--dir` is not on `PATH` |
| S10 | PATH, Windows | decided | The user `Path` registry value gains the folder, its type kept; a new shell sees it. `-NoPathUpdate` or `<PREFIX>_NO_PATH_UPDATE=1` prints advice instead (L4). `-Uninstall` removes the entry with the last program | harness `fresh` with `-NoPathUpdate` (the harness never edits the real user `Path`); the registry edit itself is the library's tested code |
| S11 | Upgrade over an existing install | decided | The new binary replaces the old, which stays as `gobble.prev` (`gobble.exe.prev`); a running `.exe` is renamed (L4). The identity check runs `gobble version --identity` (F1, F6); a line other than `<tag> (release)[ <12-char commit>]` restores the previous binary, exit 2 (L3) | harness `reinstall`: second run exits 0, `.prev` holds the first binary; harness plant `identity`: a staged set whose installer's tag differs from the binaries' stamp exits 2 and restores |
| S12 | Version pinning | decided | `--version vX.Y.Z` (`-Version`), or `<PREFIX>_VERSION`. Every archive release from `v0.13.0` on has the same asset names (F1), so any of them installs. `v0.12.0` and earlier are bare binaries: the installer refuses them, exit 1 (`building-releases.md:505`), and its hint names an `install.sh` those releases never had; the README says "`v0.13.0` or later" (follow-up FU1) | harness `pinned` against the staged tag; the refusal of a bare release is the library's test |
| S13 | Uninstall | decided | `--uninstall` (`-Uninstall`) removes `gobble` and its `.prev` from the same folder (`--dir` repeated if used); configuration, data, state and cache stay; the README names `gobble config path` to find them (F7). No `before_uninstall` hook: gobble registers no service | harness `uninstall`: exit 0, both files gone, a planted file in a fake config dir untouched |
| S14 | Hooks | decided | None. gobble seeds its settings on first run (F7) and runs no service; magictools' installer runs no `configure` or `init` either (M2) | `TestReleaseSpec_0083/installer`: `len(spec.Installer.Hooks) == 0` |
| S15 | Offline or air-gapped | decided | The manual archive route stays in the README (`README.md:21-49`). `SELFUPDATE_INSTALL_BASE_URL` is the library's test origin (`building-releases.md:584-586`) and is not documented to users | docs row |
| S16 | Proxies | out of scope | The installers add no proxy handling; `curl`, `wget` and `Invoke-WebRequest` use their own proxy settings. Nothing gobble can change | |
| S17 | No `curl` or `wget`; BusyBox `wget` | decided | Exit 1, "curl or wget is required"; BusyBox `wget` refused for lacking `--https-only` (L3). The README says to install `curl` on Alpine | harness `no-downloader` (a `PATH` holding neither): exit 1, nothing written |
| S18 | A non-UTF-8 Windows console | decided | The installers are ASCII (L6), and gobble's identity line is ASCII (F6), so no code page mangles them | harness `ascii`: every byte of both staged installers is below 128 |
| S19 | Windows PowerShell 5.1 and PowerShell 7 | decided | Both, as a file, through `irm … \| iex`, and as a script block (L4, L5) | harness on Windows under `powershell` and `pwsh`: `fresh`, `iex`, `scriptblock-pinned` |
| S20 | Options through `irm … \| iex` | decided | None can follow the pipe: the README shows `$env:<PREFIX>_VERSION` and the script-block form for a pinned install (L4) | harness `scriptblock-pinned` |
| S21 | Where the scripts live and how users get them | decided | Release assets only: `https://github.com/maccavelli/gobble-cli/releases/latest/download/install.sh` (and `install.ps1`), and `releases/download/<tag>/…` for a tag (L2, L3). No raw-`main` URL: nothing is committed to serve | harness `staged-set` |
| S22 | Before the first release that carries them | decided | `latest/download/install.sh` answers 404 until then. The README rows land in the PLAN's last phase, in the commit the release tag points at | PLAN P4 exit: the published release lists both installers before the README is read as true |
| S23 | CI tests in gobble | decided *(2026-12-26, the owner's ruling on O3, option 1)* | `scripts/check_installers.py`, stdlib Python, serves a staged set on `127.0.0.1` through `SELFUPDATE_INSTALL_BASE_URL` and runs every harness case. Before the first tag it runs on a locally staged, release-stamped set on this Mac (`sh`), the Linux host (`dash`, `bash`) and the Windows laptop (`pwsh`, `powershell`). On each tag, a CI job `installer-check` runs it against the staged release on ubuntu-24.04, macos-15 and windows-2025 (`pwsh` and `powershell`), and `release` needs it. Rehearsals do not run it (O3's reason) | the harness's `--self-test` (every plant caught); actionlint on the job |
| S24 | The installer's name and variable prefix | decided *(2026-12-26, the owner's ruling on O1, option 1)* | `"installer": {"name": "gobble"}`: folder `%LOCALAPPDATA%\Programs\gobble`, variables `GOBBLE_VERSION`, `GOBBLE_INSTALL_DIR`, `GOBBLE_NO_HOOKS`, `GOBBLE_NO_PATH_UPDATE`, none of which gobble reads (F8) | `TestReleaseSpec_0083/installer`: `InstallerName("gobble-cli")` is `gobble`, `InstallerEnvPrefix("gobble-cli")` is `GOBBLE`; `installer-env`: no non-test `.go` file holds one of the four names |
| S25 | `go install` and local builds | decided | Unchanged: both produce `gobble[.exe]` (`README.md:54-58`) | none |
| S26 | Concurrent installer runs | out of scope | Each run stages in its own temporary folder (L3, L4); the last rename wins. Library behaviour | |
| S27 | macOS quarantine on a downloaded binary | out of scope | Not probed here, as 0083-MADR G13 | |
| S28 | The library pin | decided | No move. `v1.26.4` (F4) is above the `v1.10.0` floor (L7); `v1.27.0` changed no installer file (F4) | P0 re-grounds `go.mod:18` and the two workflow pins |
| S29 | Docs | decided | README Install: the one-liners first, then the manual archive, then `go install`; Updating: a line that scripted installs update the same way; `docs/guides/developing.md:279-281`: nine assets, and an after-release check of the one-liners; `docs/architecture.md:279-284`: the installers; a dated note in 0083-MADR that FU1 is taken here; `docs/README.md` rows | P4 docs rows; `make check-records`, `make markdownlint` |

### Owner's rulings, 2026-12-26

| Row | Question | Ruling, quoted exactly | Decided as |
| :--- | :--- | :--- | :--- |
| R1 | The option | B, the recommended option | Decision Outcome |
| O1 | The installer's name and variable prefix | "\"gobble\" (Recommended)" | S24 |
| O2 | The Windows folder against the README's manual path | "Programs\gobble, README updated (Recommended)" | S7 |
| O3 | The installer tests gobble runs | "Local harness + tag-only CI check (Recommended)" | S23 |

### Open rows (ruled 2026-12-26; kept as they were put to the owner)

**O1. The installer's name and variable prefix (S24).** The library defaults both to the repository's name (L1).

1. **`"name": "gobble"` (Recommended).** The Windows folder is `%LOCALAPPDATA%\Programs\gobble`; the variables are
   `GOBBLE_VERSION`, `GOBBLE_INSTALL_DIR`, `GOBBLE_NO_HOOKS`, `GOBBLE_NO_PATH_UPDATE`. None collides with a name gobble
   reads (F8), and a spec test fails if gobble's code ever reads one. Cost: the installers share gobble's `GOBBLE_`
   namespace, guarded by that test.
2. **Leave the default.** Folder `Programs\gobble-cli`, variables `GOBBLE_CLI_VERSION` and so on. Cost: the folder and
   variables are named after the repository, not the program a user types.
3. **`"name": "gobble"`, `"env_prefix": "GOBBLE_INSTALL"`.** Folder `Programs\gobble`, variables in a namespace of their
   own, `GOBBLE_INSTALL_VERSION`, `GOBBLE_INSTALL_INSTALL_DIR`. Cost: doubled, awkward names.

**O2. The Windows folder against the README's manual path (S7).** The installer's default is
`%LOCALAPPDATA%\Programs\<name>` (L4), and the spec cannot change it; the README's manual step extracts into
`$HOME\.local\bin` (F9). A user with both has two `gobble.exe`, and `Path` order picks one.

1. **Align on the installer's folder (Recommended).** The README's manual Windows step extracts into
   `$env:LOCALAPPDATA\Programs\gobble` (with O1 option 1) and adds a note: an older `$HOME\.local\bin\gobble.exe`
   should be deleted, or kept by installing with `-InstallDir $HOME\.local\bin`. Cost: a docs change, and each existing
   Windows install moved once by hand.
2. **Keep both paths and document the difference.** Cost: two defaults on one OS; a user who follows both runs whichever
   `Path` lists first, and `gobble update` updates only the one it runs from.
3. **A go-selfupdate-lib change** adding a spec field for the Windows default folder, set to `$HOME\.local\bin`. Cost:
   a library record, release and pin move before gobble can ship, and a field no other fleet repository asked for.

**O3. The installer tests gobble runs (S23).** The library tests its templates (L5); none of its tests installs
gobble's real archives. A rehearsal's installers are rendered for `rehearsal-<commit>` (L2, F3), a tag the installer's
own tag rule refuses (`install.sh:157-164`), and its binaries are stamped as a rehearsal, so the identity check could
not pass: only a tag run's staged set can be installed by its own installers.

1. **A local harness plus a tag-only CI `installer-check` job (Recommended).** `scripts/check_installers.py` serves a
   staged set on `127.0.0.1` through `SELFUPDATE_INSTALL_BASE_URL` (L3) and runs every harness case above. Before the
   first tag it runs on a locally staged, release-stamped set on this Mac (`sh`), the Linux host (`dash`, `bash`) and the
   Windows laptop (`pwsh`, `powershell`). On each tag a CI job runs it against the staged release on ubuntu-24.04,
   macos-15 and windows-2025 (pwsh and powershell), and `release` needs it, as magictools' `installer-check` (M3).
   Cost: one harness (a few hundred lines of Python with a self-test), one CI job of about five minutes per tag, and a
   macOS runner that may be slow to come; a broken job holds the release, and an unpublished tag is re-pushed under
   `docs/guides/developing.md:252-260`.
2. **The local harness only, run on the four hosts before each tag that changes the spec or the library pin.** Cost:
   no CI gate in gobble; a release whose installer meets gobble's archives badly is published, and a published release
   is immutable (`docs/guides/developing.md:263-264`).
3. **The library's tests plus a live check of the published one-liners after each release.** Cost: no gobble code at all,
   but gobble's archives meet the installers first in a published, immutable release.

### Consequences

* Good, because the owner's one-liners exist on all three OSes, with checksum checks, upgrade, pinning and uninstall,
  from one spec field.
* Good, because gobble holds no installer code: a fix to the templates reaches gobble with the next library pin move.
* Good, because the scripted install lands where `gobble update` can keep it current (S8).
* Neutral, because each release gains two assets, and each published installer installs only its own tag.
* Bad, because the installers' behaviour moves with the library pin: a pin move must re-run the installer checks (O3).
* Bad, because gobble is the first fleet repository to ship the generated installers over archive packaging; the library
  tests both formats with fixtures (L5), and gobble's harness is the first to install real archives with them.

### Confirmation

The PLAN's tests map one to one to the decided rows, each seen red on a plant before it is trusted. The first release
carrying the installers is installed with its published one-liners on the owner's Mac, Linux machine and Windows laptop
(both PowerShells), and uninstalled, with the outputs in the PLAN's execution record.

## Pros and Cons of the Options

### A. Port magictools' hand-written scripts

* Good, because the owner named magictools' installers, and they are proven in production.
* Good, because gobble controls every line, including magictools' GitHub API checks (immutable, not draft, digest; M2).
* Bad, because magictools' scripts install bare binaries from two platforms (M2); gobble ships archives on five (F1, F2),
  so the port is a rewrite of the download, verify and extract paths, plus both harnesses (M3).
* Bad, because it adds a second copy of logic the library already owns and tests on more shells (L5), and the fleet has
  moved the other way (magic-cli-remote `b89b5367`).
* Bad, because a hand-written extra named `install.sh` is refused by the library once `installer` is in a spec (L2), so A
  closes the door on B.

### B. go-selfupdate-lib's generated installers

* Good, because one spec field produces both scripts for exactly the release's assets and formats (L1 to L4).
* Good, because the templates are tested under dash, bash, BusyBox ash, Windows PowerShell 5.1 and PowerShell 7, in all
  three PowerShell forms (L5).
* Good, because `latest/download/install.sh` installs a release's own tag with no API call, so no rate limit (L3).
* Neutral, because the PowerShell installer does not ask the GitHub API about immutability as magictools' does (M2); it
  checks `SHA256SUMS` and, optionally, the attestation (S5).
* Bad, because the Windows default folder is the library's, not the README's (O2).

### C. `go install` and the manual archive only

* Good, because nothing changes.
* Bad, because it is not the request: a user still downloads, checks and extracts by hand, or installs Go.

## More Information

* Records: [0083-MADR-ship-release-archives-holding-gobble.md](0083-MADR-ship-release-archives-holding-gobble.md) (G14,
  FU1); [0048-MADR-gobble-update-command.md](0048-MADR-gobble-update-command.md) (the embedded spec, D2). In
  go-selfupdate-lib: `docs/decisions/0014-MADR-shared-installer-templates.md`,
  `docs/decisions/0026-MADR-before-uninstall-installer-hook.md`, `docs/guides/building-releases.md` §12. In
  mcp-server-magictools: `docs/decisions/0027-MADR-make-the-installers-honour-the-canonical-release-contract.md`. In
  magic-cli-remote: `docs/decisions/0104-MADR-installer-linux-and-macos.md`, commit `b89b5367`.
* **Follow-ups, not built here.** **FU1.** go-selfupdate-lib: when `--version` names a release with no installer of its
  own (gobble `v0.12.0` and earlier), the refusal's hint names an `install.sh` URL that does not exist (S12); it could say
  the release predates the installers. **FU2.** The GitHub API checks magictools' `install.ps1` makes (draft,
  prerelease, immutable, digest; M2) are not in the library's installers; whether they belong there is a library
  question.
