---
status: proposed
date: 2026-12-11
decision-makers: repository owner
consulted: "this repository at 8aa992e (main, tree clean, 2026-12-11; v0.12.0 is the latest tag, 28 commits behind HEAD); 0054-MADR-go-1-27-4-and-sibling-pin-refresh.md and its PLAN as the model; actions/setup-go at the pinned commit b7ad1dad (docs/advanced-usage.md and src/main.ts, read with gh api); the installed go1.27.5 SDK's src/cmd/go/internal/toolchain/select.go and modload/init.go; govulncheck runs on this macOS machine under go1.27.5, saved to scratch files; magic-cli-remote's go.mod and go-selfupdate-lib's go.mod and build workflow, read-only; the coordinator's measurements of 2026-12-11, quoted below as the coordinator's evidence"
informed: "magic-cli-remote, the one consumer of acpext (go.mod:16, acpext v0.6.0), which moves to go1.27.5 by its own record"
---
<!-- markdownlint-disable MD013 MD024 MD060 -->

# Move Go to 1.27.5 for the 2026-12-11 Go security release, and cut a patch release of gobble

## Context and Problem Statement

A Go security release, go1.27.5, landed on 2026-12-11. The owner's words: "i had to update the go version and toolkits
to 1.27.5 due to a CVE vulnerability that just came out. i want the environment assessed, documentation updated, and
stable before we resume real coding work."

The coordinator's evidence (2026-12-11, not re-run here except where a row says so): every dev host now runs go1.27.5
and persists the exact pin `GOTOOLCHAIN=go1.27.5` (no `+auto`), so a local build ignores a `toolchain go1.27.4` line
and uses go1.27.5, while CI reads the repository's pins. `govulncheck -mode=binary` on installed fleet binaries built
with go1.27.4, among them the installed `gobble` (v0.12.0 on the Linux machine), reached six standard-library
advisories, each fixed in go1.27.5: GO-2026-7037, GO-2026-7038, GO-2026-7039, GO-2026-7049, GO-2026-7051 and
GO-2026-7052 (`net/http`, `net/http/httputil`, `net/http/internal/http2`, `mime/multipart`, `encoding/json`,
`encoding/json/v2`). On 2026-12-10, record 0076's Phase 6b commit met a govulncheck gate failure from go1.27.4
advisories; the owner ruled "Commit P6b, bump separately (Recommended)". This record is that bump. The owner ruled
that installed binaries are fixed by patch releases after the pins land, and that tags and releases are the owner's.

### What holds at `8aa992e` (read 2026-12-11)

* **F1. Two modules, no `go.work`.** `go.mod:3` is `go 1.27.4` with no `toolchain` line; `acpext/go.mod:3` is
  `go 1.27.4` with no `toolchain` line. `find` for `go.mod` and `go.work` finds exactly those two files.
* **F2. The root has no consumer.** No `go.mod` or `go.work` under `~/gitrepos` outside this repository requires
  `github.com/maccavelli/gobble-cli` (the root); the application is shipped as release archives
  ([0083-MADR-ship-release-archives-holding-gobble.md](0083-MADR-ship-release-archives-holding-gobble.md)). Its `go` line
  is not inherited by anyone.
* **F3. acpext has one consumer in the fleet.** The only `go.mod` outside this repository that requires
  `github.com/maccavelli/gobble-cli/acpext` is magic-cli-remote's (`go.mod:16`, `acpext v0.6.0`; its own `go.mod:3` is
  `go 1.27.4`). The root requires acpext at `v0.7.0` from the module proxy (`go.mod:20`), never the tree's copy
  ([0042-MADR-acpext-extension-contract-module.md](0042-MADR-acpext-extension-contract-module.md) D5). The latest acpext
  tag is `acpext/v0.7.0`; the tree's `acpext/` differs from it (`git diff acpext/v0.7.0 HEAD --stat -- acpext`: two
  files, 12 insertions, 5 deletions), so the next tag would carry that change too. acpext is a public module, so
  consumers outside `~/gitrepos` cannot be ruled out; none is known.
* **F4. What a consumer inherits.** Go's toolchain selection reads the `go` line of every module in the build to set a
  minimum Go version, and `toolchain` only of the main module (go1.27.5's
  `src/cmd/go/internal/toolchain/select.go:525-526`: "The toolchain line overrides the version line" applies to the file
  being read, the main module's `go.mod` or `go.work`; a dependency's `toolchain` line is not consulted by the
  selection). A published library's `go` line therefore raises its consumers' floor, and its `toolchain` line raises
  nothing for them. `modload/init.go:871-875` drops a `toolchain` line implied by the `go` line.
  The documentation page (go.dev/doc/toolchain) is not in the installed SDK (`$(go env GOROOT)/doc` holds no toolchain
  page, and `go help toolchain` is "unknown help topic"); the claim rests on the source above and is a question the PLAN's
  P0 re-reads, not a fact this record proves by documentation.
* **F5. How CI chooses Go.** `.github/workflows/ci.yml:60-62` (job `validate`, matrix `ubuntu-24.04`, `macos-15`,
  `windows-2025`, `:50-52`) and `:144-146` (job `test-isolation`) use `actions/setup-go@b7ad1dad…` (v7.0.0) with
  `go-version-file: go.mod`. At that commit the action's `docs/advanced-usage.md:180` says "Uses the `toolchain`
  directive if present, otherwise the action falls back to the `go` directive", and `src/main.ts:181-196` sets
  `GOTOOLCHAIN=local` so a `go` command never downloads another toolchain. The `go.mod` read is the root's only;
  acpext is built and tested under the Go the root's `go.mod` selects (`ci.yml:85`, `go -C acpext test`). There is no
  `GOTOOLCHAIN` setting, container image, or floor job in the workflows (`grep` over `.github/` for `go-version`,
  `go1.` and `toolchain` finds the two `go-version-file` lines only). golangci-lint is installed by `go install … @v2.15.0`
  under that Go (`ci.yml:73-77`), so it is built with go1.27.5. The `build` and `release` jobs call
  go-selfupdate-lib's reusable workflows at `v1.26.3` (`ci.yml:193`, `:205`), whose `setup-go` step reads
  `src/<module-dir>/go.mod` (`build-selfupdate-release.yml:105-107`), the root's `go.mod`, so a release built from a tree
  with `go 1.27.5` is built with go1.27.5.
* **F6. Other mentions of `1.27.4` outside `docs/decisions/` and `docs/reports/`.**
  Current state, must change: `README.md:54` ("with Go 1.27.4 or later") and `:489` ("Go. 1.27.4");
  `AGENTS.md:16` ("Requires Go 1.27.4"); `docs/architecture.md:9`; `docs/guides/developing.md:9` (names the version and
  the `go version` output to expect); `scripts/check_libs.py:154` (`GOTOOLCHAIN="go1.27.4"` for the clones it
  vets, so it would select a toolchain with the six advisories). History, stays: `docs/README.md:129`, `:130` and `:132`
  (the index rows of 0054 and 0055). Test data, not tied to the toolchain: `internal/cli/update_test.go:196`
  (`Go: "1.27.3"`), `internal/cli/testdata/version.*.golden`, `internal/cli/main_test.go:211` and
  `internal/buildinfo/buildinfo_test.go:42,60` (fixed `1.27.1` strings fed to a formatter). No gate asserts a Go
  version: `scripts/check_libs.py`'s only version literal is `:154`.
* **F7. `golang.org/x/net` and `golang.org/x/crypto`.** `go list -m all` in the root lists `golang.org/x/net v0.61.0`
  and no `x/crypto`; `go mod why -m golang.org/x/net golang.org/x/crypto` answers "main module does not need" for
  both; neither is in `go.mod`. `go version -m` of a binary built here (`CGO_ENABLED=0 go build ./cmd/gobble` under
  go1.27.5, into scratch) lists `x/image`, `x/mod`, `x/oauth2`, `x/sync`, `x/sys`, `x/term`, `x/text` and `x/time`, and
  neither `x/net` nor `x/crypto`. `acpext/go.mod` has no `require`. The coordinator's note that `x/net` below `v0.64.0`
  carries GO-2026-7051 and GO-2026-7052 therefore does not reach gobble's binary; GO-2026-5932 concerns `x/crypto`
  `openpgp`, which gobble does not link.
* **F8. govulncheck.** Under go1.27.5 on this machine: `go tool govulncheck ./...` in the root, exit 0, "No
  vulnerabilities found."; the same with `-C acpext`, exit 0; `go tool govulncheck -mode=binary` on the built
  `gobble`, exit 0. (go1.27.4 is not installed here, so the base run, which the coordinator's evidence says reaches the
  six advisories, is not re-run by this record; the PLAN's P1 re-runs it where go1.27.4 is present, or downloads it
  by name.)
* **F9. The gate.** `AGENTS.md:146-149` names `make preflight` as the gate before every commit; its steps include
  `govulncheck` (`Makefile:164-165`, both modules through `MODULES := . acpext`, `Makefile:8`) and `go mod tidy`.
  `make race` (`Makefile:118`, both modules, cgo on) is a separate target; CI runs it off Windows (`ci.yml:100-105`).
  `docs/guides/developing.md` says Windows runs `make race` in WSL; this program's rule is that `-race` never runs on WSL.
* **F10. Releases.** The latest tag is `v0.12.0` (`c447458`, 2026-11-29); 28 commits are ahead of it: 16 `feat`, 1
  `fix`, 9 `docs`, 2 `chore`. A release is an annotated `vX.Y.Z` tag on `main`'s head, pushed on the owner's word, and
  the `release` job publishes it only for a `v*` tag at `main`'s head (`docs/guides/developing.md:223`, `:245-246`;
  `ci.yml:154`). After a release the checks of `developing.md:268-291` apply. A published release is immutable; a wrong
  one is fixed by the next patch (`developing.md:263-264`). There is no `CHANGELOG` file; the repository's history is
  its records and `docs/README.md`'s index.

## Decision Drivers

* **The shipped binary carries the six advisories until a release is cut from a go1.27.5 build**, and the installed
  `gobble` is affected. The owner ruled patch releases after the pins land.
* **`go.mod` is where gobble's Go is stated** (0004-MADR amendments of 2026-10-08 and 2026-10-21, repeated in
  [0054-MADR-go-1-27-4-and-sibling-pin-refresh.md](0054-MADR-go-1-27-4-and-sibling-pin-refresh.md) D1): CI and the release
  build read it, and a toolchain older than a fix must not build gobble unwarned. Repository practice is a `go` line in
  lockstep with the toolchain and no `toolchain` line.
* **One version named everywhere**: the modules, `check_libs.py` and the docs.
* **A library's consumers inherit its `go` line** (F4): acpext's line is a decision about its consumers, not about gobble.
* **Small steps that revert alone**, and no scope beyond the toolchain: no dependency, code or test changes.
* **No backwards-compatibility engineering** (the owner's standing ruling).

## Considered Options

* **A. Raise the root's `go` line to 1.27.5**, no `toolchain` line, as 0054 did for 1.27.4.
* **B. Keep `go 1.27.4` and add `toolchain go1.27.5`** to the root.
* **C. Leave the pins and rely on the dev hosts' `GOTOOLCHAIN=go1.27.5`.**

## Decision Outcome

Chosen option: "A. Raise the root's `go` line to 1.27.5", because setup-go gives CI go1.27.5 from either directive (F5),
so B buys nothing for CI; the root has no consumer to protect from a higher `go` line (F2); and a `go` line is the
repository's own convention and refuses an older toolchain, where C leaves CI, which reads the pins, on go1.27.4.
Two rows are the owner's and are open: acpext's line (R2) and the release number (R15). The record stays `proposed`
until they are answered.

### State table

| # | Input or condition | State | Outcome, and the check that pins it |
| :--- | :--- | :--- | :--- |
| R1 | Root `go.mod:3` (`go 1.27.4`) | decided | `go 1.27.5`, no `toolchain` line (F1, F2). `git diff go.mod` is that one line; `go.sum` does not change (`go mod tidy` leaves it, `git diff --stat` names no `go.sum`). Pinned by `make preflight`'s `go mod tidy` step and by the scratch refusal in the PLAN's P1 step 6: an older toolchain, `GOTOOLCHAIN=local` on a copy whose `go` line is higher than the installed Go, prints `go.mod requires go >= …`. |
| R2 | `acpext/go.mod:3` (`go 1.27.4`) | **open** | Three options below. No acpext tag is made by this record under any of them (tags are the owner's). |
| R3 | CI `validate` and `test-isolation` jobs (`ci.yml:60-62`, `:144-146`) | decided | No workflow edit: both read the root's `go.mod`, and setup-go takes its `go` directive (no `toolchain` line) (F5). Pinned by CI on the owner's push: each job's setup-go log shows "Setup go version spec 1.27.5" (the PLAN's P3). |
| R4 | CI `build` and `release` jobs (reusable workflows at `v1.26.3`) | decided | No edit; they read `src/<module-dir>/go.mod` (F5). Pinned by the release run's `gobble version --identity` step, and by `go version -m` of a release archive's binary after the owner's tag (PLAN P3). |
| R5 | golangci-lint v2.15.0 in CI | decided | No edit: `go install` under go1.27.5 builds it with go1.27.5 (F5). Pinned by `make preflight` on CI's three runners. |
| R6 | Floor job, matrix of Go versions, container image, `GOTOOLCHAIN` env in CI | out of scope | None exists (F5); this record adds none. |
| R7 | `scripts/check_libs.py:154` | decided | `GOTOOLCHAIN="go1.27.5"` (F6). Pinned by `python3 scripts/check_libs.py --self-test` (exit 0) and `git grep -n 'go1\.27\.4' -- scripts` empty. |
| R8 | Current-state doc mentions: `README.md:54`, `:489`; `AGENTS.md:16`; `docs/architecture.md:9`; `docs/guides/developing.md:9` | decided | Each names Go 1.27.5; `developing.md:9` also names the `go version` output `go1.27.5`. Pinned by `git grep -n '1\.27\.4' -- . ':!docs/decisions' ':!docs/reports'` printing only `docs/README.md`'s history rows (F6). |
| R9 | History: `docs/README.md:129`, `:130`, `:132`; records 0054 and 0055 | decided | Unchanged. This record's index rows say what it supersedes. |
| R10 | Dated notes in the records that state the toolchain: 0004-MADR's Toolchain line (`:30`), 0023-MADR's Go row | decided | A dated note each, in the form 0054's P1 step 5 used, naming `go1.27.5` and this record. 0042-MADR D1 gets a note only if R2 changes acpext. Pinned by `make check-records markdownlint`. |
| R11 | Test data carrying Go version strings (F6) | out of scope | They are fixed inputs to formatters, not the toolchain; changing them proves nothing and edits tests. |
| R12 | `golang.org/x/net`, `golang.org/x/crypto` | decided | No `go.mod` change: neither is built into gobble (F7). Pinned by `go version -m` of the built binary listing neither, and by `govulncheck -mode=binary` exit 0 (PLAN P2). magic-cli-remote's `x/crypto` advisory is its own record. |
| R13 | govulncheck of the six advisories, both modules | decided | Source mode clean in both modules under go1.27.5 (F8); the PLAN re-runs it after the edit and also `-mode=binary` on the built `gobble`, both exit 0. |
| R14 | Dependencies, code, tests, goldens | out of scope | The change adds none (`git diff --stat` names only the files of R1, R2's outcome, R7, R8, R10 and the new records). A test or golden that changes is a deviation. |
| R15 | The patch release that puts the fix in users' hands | **open** | Three options below. The tag, its push and the release are the owner's. |
| R16 | Changelog | decided | None exists (F10); no file is created. The record and its index rows are the history; the release's notes are the owner's at tagging. |
| R17 | Linux, macOS and Windows CI | decided | The `validate` matrix covers all three (`ci.yml:50-52`); `make race` runs off Windows (`ci.yml:100-105`). Pinned by the owner's push: `gh run view <id> --json jobs` shows every job `success`. |
| R18 | Local gates | decided | `make preflight` on this macOS machine and the Linux machine; `make race` on those two (cgo), never in WSL; the Windows laptop runs `make preflight` and `go test`, no `-race`. Heavy runs go through `run-on-host` / `run-heavy`, one per host. The contradiction with `developing.md`'s "run `make race` in WSL" is for the PLAN to report, not to edit here (R14). |
| R19 | Dev hosts' Go | out of scope | The coordinator measured go1.27.5 and the exact `GOTOOLCHAIN` pin on every host; this record changes no host. The PLAN's P0 reads `go version` on each host it uses. |
| R20 | CI picks a Go other than 1.27.5 | decided | The phase stops: the setup-go log line and `go.mod` are quoted; the cause (a stale cache, a `toolchain` line, a different `go-version-file`) is a deviation recorded in the PLAN. No workflow is edited to force a version without the owner's word. |
| R21 | Tree state when staging | decided | The tree was clean at `8aa992e` after the owner's commit of 0087. The PLAN's staging step reads `git status --porcelain` first; a file this change did not touch is never staged. |
| R22 | Rollback | decided | Revert the commit: `go.mod`, `check_libs.py` and the docs return together, and CI's govulncheck fails again on the six advisories. A pushed tag and a published release are immutable and stay; the fix is the next patch (`developing.md:263-264`). |
| R23 | magic-cli-remote's move to go1.27.5, and its acpext pin | out of scope | Its own record. This record's R2 says what an acpext tag would impose on it. |

### R2, open: acpext's `go` line

The facts: acpext imports only the standard library and no `net/http`; govulncheck under go1.27.5 is clean for it
(F8), and none of the six advisories is in a package it imports (`go -C acpext list -deps ./...` lists, outside the runtime's internals, `bytes`,
`errors`, `slices`, `strings`, `strconv`, `sync` and `encoding/json/jsontext`, and not `net/http`, `mime/multipart`,
`encoding/json` or `encoding/json/v2`; the PLAN's P0 re-reads it). Its consumers inherit its `go` line (F4). Its one known
consumer, magic-cli-remote, is on `go 1.27.4` today and moves by its own record.

1. **Option 1, recommended: leave `acpext/go.mod` at `go 1.27.4`, add nothing, make no tag.** Cost: the line states a
   floor that CI no longer tests (CI builds acpext under go1.27.5 only; the same argument 0054 D2 made for moving the
   line), and a later acpext tag carries `go 1.27.4` until someone raises it. Benefit: no consumer is forced to
   go1.27.5 by acpext for a fix that does not reach it; the line moves when a change to acpext needs it.
2. **Option 2: raise it to `go 1.27.5`, as 0054 D2 raised it to 1.27.4, and make no tag now.** Cost: the next acpext
   tag (`acpext/v0.7.1` or `v0.8.0`, carrying the two-file difference of F3 as well) forces every consumer, magic-cli-remote
   first, to go1.27.5 or newer for a fix acpext does not need; it keeps fleet lockstep and a floor equal to what CI runs.
3. **Option 3: add `toolchain go1.27.5` to `acpext/go.mod` and leave `go 1.27.4`.** Cost: the `toolchain` line
   steers only a build whose main module is acpext (a developer in `acpext/`; CI does not, F5), is ignored by consumers
   (F4), and breaks the repository's practice of no `toolchain` line; it protects no one and tests nothing.

### R15, open: the release

The facts: `v0.12.0` is the latest tag; `v0.12.1` is the next patch number; the release job tags only `main`'s head
(F10), which is 28 commits and 16 features ahead of `v0.12.0`, so any tag cut after this record lands ships that work too.
The owner ruled patch releases after the pins land.

1. **Option 1, recommended: tag `v0.12.1` on `main`'s head once this change is pushed and CI is green, after the
   owner's review of what the 28 commits carry.** Cost: a patch number over 16 feature commits understates the change
   (semver would say `v0.13.0`), and `gobble update` offers it to `v0.12.0` users as a patch. Benefit: it is the owner's
   ruling as given, and it is one tag.
2. **Option 2: tag `v0.13.0` on `main`'s head instead.** Cost: contradicts the owner's "patch release" wording; benefit:
   the number says what the tag holds. The release procedure and checks are the same.
3. **Option 3: hold the tag until the unreleased feature work is finished, and ship the fix with it.** Cost: the
   installed `gobble` stays on go1.27.4's six advisories for as long as the work takes, against the owner's urgency.
   A patch from `v0.12.0` plus this change alone is not possible without a release branch: the release job refuses a tag
   that is not `main`'s head (`ci.yml:154`), and a release-branch workflow would need its own record.

The procedure is `docs/guides/developing.md`'s Releasing and "After each `v*` release" (F10): an annotated tag on
`main`'s head after the owner's push, the proxy check (`@v/list` alone) before tagging, the run, `gh release verify`,
`gh attestation verify … --repo maccavelli/gobble-cli --signer-repo maccavelli/go-selfupdate-lib` (the deviation
recorded in [0055-PLAN-release-v0-6-0-now-and-the-sign-in-redesign-as-v0-7-0.md](0055-PLAN-release-v0-6-0-now-and-the-sign-in-redesign-as-v0-7-0.md)),
and `gobble update --check` from `v0.12.0`, which can read neither archive nor update: `v0.12.x` and earlier cannot
read archives (`developing.md:288-291`), so the check starts again after the first archive release and each older
install, the Linux machine's `v0.12.0` among them, is replaced by hand once
([0083-MADR-ship-release-archives-holding-gobble.md](0083-MADR-ship-release-archives-holding-gobble.md) G6). The tag and
the release are the owner's; this record's PLAN does not make them.

### Consequences

* Good, because CI, the release build, `check_libs.py` and the docs all name go1.27.5 and the six advisories leave
  the next build.
* Good, because the change is `go.mod`, one script literal and docs: no dependency, code or test moves.
* Neutral, because the installed binaries stay affected until the owner tags and releases.
* Bad, because raising the root's `go` line makes a source build need Go 1.27.5 or newer; the root has no consumer, so
  the cost falls on gobble's own contributors, whose hosts are already on it.

### Confirmation

1. `git diff go.mod` is one line, `go 1.27.5`; `go.sum` unchanged; `go mod tidy -diff` in both modules empty.
2. R2's outcome is in `acpext/go.mod` (unchanged under Option 1).
3. `git grep -n '1\.27\.4' -- . ':!docs/decisions' ':!docs/reports'` prints only `docs/README.md`'s history rows.
4. `python3 scripts/check_libs.py --self-test` exits 0.
5. `go tool govulncheck ./...` and `go tool govulncheck -C acpext ./...` exit 0; `govulncheck -mode=binary` on a built
   `gobble` exits 0, and `go version -m` of it prints `go1.27.5`.
6. `make preflight` exits 0 on this macOS machine and the Linux machine; `make race` exits 0 on both.
7. `make check-records markdownlint` exits 0.
8. CI on the owner's push: every job `success` on the three runners, and the setup-go log names 1.27.5.
9. After the owner's release: the release archive's `gobble version` reports go 1.27.5.

## Pros and Cons of the Options

### A. Raise the root's `go` line to 1.27.5

* Good, because it is the repository's practice and CI follows it (F5).
* Good, because an older toolchain without `GOTOOLCHAIN` auto-switching refuses to build it.
* Bad, because a contributor on an older Go must upgrade, which the six advisories already ask.

### B. `go 1.27.4` plus `toolchain go1.27.5`

* Good, because CI also installs go1.27.5 from the `toolchain` line.
* Bad, because it adds a directive the repository has chosen not to carry, and an older local toolchain is auto-switched
  by the line rather than told to upgrade.

### C. Rely on the hosts' pin

* Bad, because CI and the release build read the repository's pins, so they stay on go1.27.4 and the shipped binary
  keeps the advisories.

## More Information

* Evidence files (scratch, not committed): govulncheck outputs for the root and acpext under go1.27.5, the module list,
  the built binary's `go version -m`, and the setup-go documentation excerpts.
* Not verified, with the step that settles it: that go1.27.4 reproduces the six advisories on this tree (go1.27.4 is not
  installed on this machine; PLAN P1 step 2 runs it where it is present); that the Go documentation's toolchain page
  agrees with F4's source reading (PLAN P0 step 3).
* Related: [0054-MADR-go-1-27-4-and-sibling-pin-refresh.md](0054-MADR-go-1-27-4-and-sibling-pin-refresh.md) (the model,
  D1 and D2), [0042-MADR-acpext-extension-contract-module.md](0042-MADR-acpext-extension-contract-module.md) (D1, D5),
  [0083-MADR-ship-release-archives-holding-gobble.md](0083-MADR-ship-release-archives-holding-gobble.md) (the release shape).
