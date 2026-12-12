---
status: complete
date: 2026-12-11
associated-madr: "0088-MADR-go-1-27-5-for-the-go-security-release.md"
---
<!-- markdownlint-disable MD013 MD024 MD060 -->

# Implement moving Go to 1.27.5 for the 2026-12-11 Go security release

Associated MADR: [0088-MADR-go-1-27-5-for-the-go-security-release.md](0088-MADR-go-1-27-5-for-the-go-security-release.md)

## Goal

Both modules and the docs state the Go the MADR decides, `go tool govulncheck` is clean for both modules and for a
built `gobble`, the gates pass, and CI on the owner's push runs go1.27.5 on three runners. The plan is complete when the
MADR's Confirmation 1 to 10 are met; Confirmation 11 follows the owner's release.

The MADR is `accepted` (2026-12-11) with no open row: the owner ruled R2 (acpext `go 1.27.5`, no tag), R15 (`v0.13.0`) and R24 (the
publish-workflow pins to go-selfupdate-lib `v1.26.4`, sequenced). This PLAN is `in-progress` (the owner approved it on
2026-12-11, "Approve all, in waves (Recommended)"); P3 is the owner's.

**Predecessors.** The owner tags go-selfupdate-lib `v1.26.4` first (that repository's own pair, built first in the
fleet's order: go-selfupdate-lib, then the libraries, then gobble-cli and magic-cli-remote). P0 may run before the tag;
**P1 does not start until `git ls-remote --tags https://github.com/maccavelli/go-selfupdate-lib 'v1.26.4*'` prints the
tag**, because P1 pins to it. gobble's release waits on P1, CI and the owner. magic-cli-remote's release is independent
of this PLAN.

## Scope

**In scope.** `go.mod` (`:3` and the `go-selfupdate-lib` line `:18`) and `go.sum` (`:53-54`, that module only);
`acpext/go.mod` (`:3`); `.github/workflows/ci.yml` (`:193`, `:205`, the two go-selfupdate-lib workflow pins, and nothing
else in the file); `scripts/check_libs.py` (`:154`); `README.md` (`:54`, `:489`, `:505`); `AGENTS.md` (`:16`);
`docs/architecture.md` (`:9`, `:221`); `docs/guides/developing.md` (`:9` only; the WSL sentence at `:54` is reported, not edited); dated notes in
`0004-MADR-go-module-architecture.md` (the Toolchain line), `0023-MADR-pin-current-releases.md` (the Go row) and
`0042-MADR-acpext-extension-contract-module.md` (D1); this pair and its two index rows.

**Out of scope.** Any dependency other than go-selfupdate-lib `v1.26.4`, and any code, test or golden change (MADR R14);
`golang.org/x/net` and `x/crypto` (R12); any other CI workflow line (R3, R5, R6); test data carrying Go version
strings (R11); `docs/README.md`'s history rows (R9); the tags (gobble `v0.13.0`, go-selfupdate-lib `v1.26.4`), the push
and the release (R15, R24); an acpext tag (R26); magic-cli-remote (R23); removing the `golang.org/dl` wrapper at
`~/go/bin/go1.27.4` (reported to the owner).

## Conventions

* **C1. Start state.** Each phase first reads `git status --porcelain`, `HEAD`, `origin/main`, `go.mod`'s `go` line and
  `go version` on the host it uses. A difference from this plan is a deviation.
* **C2. Evidence.** Each command writes to a scratch log and its exit status is taken before any filter. Paths are
  quoted as `<TMP>`.
* **C3. Seen failing.** Each new check, and each claim of the form "the old toolchain is refused", is seen failing on a
  scratch copy of the tree (`git archive HEAD` into `<TMP>`), never in the working tree; the record quotes the failure.
* **C4. Deviations stop the phase.** A file outside the scope, a changed `go.sum`, a failing test, a golden that
  changes, a govulncheck finding or a CI run on another Go stops it. The owner gets the evidence and the ways to resolve
  it, and the choice is recorded here, dated, before work continues. A third build pass on one phase is a deviation.
* **C5. Heavy runs.** `make preflight` and `make race` run through
  `~/.agents/skills/available-dev-hosts/scripts/run-on-host` (after `pick-host`), or
  `~/.agents/skills/available-dev-hosts/scripts/run-heavy -- <command>` on this macOS machine, one heavy run per host at
  a time; the build worker never briefs two onto one host. Every race run names the flag: `run-on-host --need linux
  --race -- make race` on the Linux machine (`--need linux` includes WSL, which `--race` excludes), and
  `run-heavy -- make race` here. `-race` never runs in WSL and not on the Windows laptop. `make preflight` has no
  `-race` (`Makefile:178-210`). The Windows laptop runs `run-on-host --need windows -- make preflight` and
  `run-on-host --need windows -- go test -count=1 ./...`. Light runs (govulncheck, `go build`, `go version -m`, the
  record checks, `actionlint` where installed) need no host slot.
* **C7. go1.27.4.** Every check that needs it uses the module-cache toolchain, with no download and no write outside
  the repository or `<TMP>`: `GO127_4="$(go env GOMODCACHE)/golang.org/toolchain@v0.0.1-go1.27.4.darwin-arm64/bin/go"`
  run as `GOTOOLCHAIN=local "$GO127_4" ...` (MADR R25). `GOTOOLCHAIN=go1.27.4` fails here only because the empty
  `golang.org/dl` wrapper shadows the cache; do not use it.
* **C6. Staging and commits.** The agent stages by path after `git status --porcelain`; the owner commits with
  `git commit --no-edit`. Before a push the disclosure guard runs over the outgoing commits as `AGENTS.md` gives it. The
  push, the tag and the release are the owner's, on an explicit word. One phase, one commit.

## Implementation Steps

### P0 — re-ground

1. **Re-ground at HEAD** (each reading quoted in the execution record): `go.mod:3` and `acpext/go.mod:3` are
   `go 1.27.4` with no `toolchain` line; `go.mod:18` and `go.sum:53-54` name go-selfupdate-lib `v1.26.3`;
   `ci.yml:193` and `:205` (the two workflow pins, `# v1.26.3`); `scripts/check_libs.py:154`; the current-state doc lines
   (`README.md:54`, `:489`, `:505`; `AGENTS.md:16`; `docs/architecture.md:9`, `:221`; `docs/guides/developing.md:9`,
   `:54`); `ci.yml:60-62`, `:144-146`; `go list -m all` and `go mod why -m golang.org/x/net golang.org/x/crypto` (MADR
   F7); `go -C acpext list -deps ./...` names no `net/http`, `mime/multipart`, `encoding/json` or `encoding/json/v2`;
   `git rev-list v0.12.0..HEAD --count`; `git grep -n 'v1\.26\.3'` and `'1\.27\.4'` outside the records match the MADR's
   lists (F6) and nothing else.
2. **`go version` on each host the phases use** prints `go1.27.5`; a host that does not is a deviation. `GOTOOLCHAIN=local
   "$GO127_4" version` prints `go1.27.4 darwin/arm64` (C7, R25).
3. **The toolchain documentation** is cited, not re-read: go-tui-lib `0033-MADR-raise-go-line-to-1-27-5.md` E2 and go-llmprovider-sdk
   `0101-MADR-go-1-27-5-for-the-december-2026-standard-library-advisories.md` F7 (MADR F4). No fetch.
4. **Predecessor state:** `git ls-remote --tags https://github.com/maccavelli/go-selfupdate-lib 'v1.26.4*'` is read and
   quoted; absent means P1 waits (it is not a deviation).
5. **Index rows.** `docs/README.md` has this pair's two rows, after 0087's. `make check-records markdownlint`: exit 0.

Acceptance: every cited line reads as the MADR says, or the MADR is amended first; both rows link the two files.

### P1 — Go 1.27.5, the go-selfupdate-lib pins and the docs (MADR R1, R2, R7, R8, R10, R18, R24)

Starts only when P0 step 4 shows the `v1.26.4` tag.

1. **C1.** Then, on a scratch copy (C3, `git archive HEAD` into `<TMP>`), see the base fail: `go tool govulncheck ./...`
   under `GOTOOLCHAIN=local "$GO127_4"` (C7) exits 3 and names GO-2026-7037 to 7039, 7049, 7051 and 7052; under go1.27.5
   it exits 0. Nothing is downloaded or installed.
2. **The modules:** `go mod edit -go=1.27.5`; `go get github.com/maccavelli/go-selfupdate-lib@v1.26.4`; `go mod tidy`.
   `git diff go.mod` is the `go` line and the `go-selfupdate-lib` line; `git diff go.sum` holds only `go-selfupdate-lib`
   lines; no `toolchain` line. Then `go -C acpext mod edit -go=1.27.5` and `go -C acpext mod tidy`: `git diff
   acpext/go.mod` is the one line. Anything else in either diff (another module's version, a `toolchain` line) is a
   deviation (C4).
3. **The workflow pins (R24):** resolve the commit the tag peels to with `gh api
   repos/maccavelli/go-selfupdate-lib/commits/v1.26.4 --jq .sha`; set `ci.yml:193` and `:205` to that SHA with the
   trailing comment `# v1.26.4`, and no other workflow line. Seen failing (C3): on the scratch copy, the same
   `git grep -n 'v1\.26\.3' -- .github` finds both pins (non-empty) and `git grep -n 'v1\.26\.4' -- .github` finds none;
   after the edit the first is empty and the second names both lines, each SHA equal to the API's. `actionlint
   .github/workflows/ci.yml` exit 0 where it is installed.
4. **`scripts/check_libs.py:154`:** `GOTOOLCHAIN="go1.27.5"`. Seen failing (C3): on a scratch copy, leave the literal
   at `go1.27.4`, and `git grep -n 'go1\.27\.4' -- scripts` finds it (non-empty); after the edit it is empty.
5. **The docs:** the current-state lines name Go 1.27.5 (`README.md:54`, `:489`; `AGENTS.md:16`; `docs/architecture.md:9`;
   `docs/guides/developing.md:9`, which also names `go version go1.27.5 …`) and go-selfupdate-lib `v1.26.4`
   (`README.md:505`, `docs/architecture.md:221`). `docs/guides/developing.md:54` (WSL `make race`) is an older gap this
   change does not make false: it is not edited, and is reported to the owner for the docs plan after the tag (R18). `git grep -n
   '1\.27\.4' -- . ':!docs/decisions' ':!docs/reports'` prints only `docs/README.md`'s history rows; `git grep -n
   'v1\.26\.3' -- . ':!docs/decisions' ':!docs/reports' ':!docs/README.md'` prints nothing; `git diff docs/guides/developing.md` holds the
   line-9 hunk only. Seen failing (C3): each grep on the
   scratch copy before the edit is non-empty.
6. **The records:** dated notes in 0004-MADR's Toolchain line (the form of its 2026-11-11 note, naming `go1.27.5` and this
   record), 0023-MADR's Go row and 0042-MADR D1 (acpext's line, `go 1.27.5`).
7. **The old toolchain is refused** (C3), in the changed tree: `GOTOOLCHAIN=local "$GO127_4" build ./...` exits 1 with
   `go.mod requires go >= 1.27.5`, and the same with `-C acpext`.
8. **Gates (C5):** `python3 scripts/check_libs.py --self-test` exit 0; `run-heavy -- make preflight` exit 0 here (it
   includes govulncheck for both modules, `go mod tidy` and the records check) and `run-on-host --need linux -- make
   preflight` on the Linux machine; `run-heavy -- make race` here and `run-on-host --need linux --race -- make race` on
   the Linux machine, each exit 0; `run-on-host --need windows -- make preflight` and `run-on-host --need windows -- go
   test -count=1 ./...` on the Windows laptop. One heavy run per host at a time.
9. **Stage by path** (C6): the files of steps 2 to 6; the owner commits.

Acceptance: steps 1, 3, 4, 5 and 7 fail and pass as written; `git diff --stat` names only this phase's files (MADR R14); the
gates pass.

### P2 — the shipped binary

1. `CGO_ENABLED=0 go build -o <TMP>/gobble ./cmd/gobble`; `go version -m <TMP>/gobble` prints `go1.27.5` and lists no
   `golang.org/x/net` or `golang.org/x/crypto` (MADR R12), and shows `go-selfupdate-lib v1.26.4`.
2. `go tool govulncheck -mode=binary <TMP>/gobble` exits 0, "No vulnerabilities found."; `go tool govulncheck ./...` and
   `go tool govulncheck -C acpext ./...` exit 0 (MADR R13).
3. Seen failing (C3): build the same tree with `GOTOOLCHAIN=local "$GO127_4"` into `<TMP>/gobble-1274` (a scratch copy
   whose `go` line is set back to `1.27.4`, since the changed tree refuses that toolchain) and run `go tool govulncheck
   -mode=binary` on it with go1.27.5: exit 3, naming the six advisories. The built binary is never run.

Acceptance: both runs exit 0 and the plant fails as quoted.

### P3 — CI on the owner's push, and the release

1. **After the owner's push** (the disclosure guard first, C6): `gh run list --workflow CI --branch main --json
   databaseId,headSha,status,conclusion` names the run for `HEAD`; `gh run watch <id> --exit-status` exits 0;
   `gh run view <id> --json jobs` shows `validate` on `ubuntu-24.04`, `macos-15` and `windows-2025`, `test-isolation`,
   `sbom` and `build` `success`. Each setup-go step's log says it set up Go 1.27.5 (`gh run view <id> --log` filtered to
   "Setup go version spec"), the `build` job's included.
2. **If CI picks a different Go** (MADR R20): the phase stops. Quote the setup-go line and `go.mod`; do not edit a
   workflow or add a `toolchain` line without the owner's word; record the deviation here and, if a decision changes, in
   the MADR.
3. **The release** (the owner's tag `v0.13.0`, MADR R15, after go-selfupdate-lib `v1.26.4` is tagged and P1 is on `main`):
   the owner runs the Releasing steps of `docs/guides/developing.md` and the proxy `@v/list` check; then the "After each
   `v*` release" checks: the tag push prints no "Bypassed rule violations", `gh release verify <tag>`, `gh release view
   <tag> --json isImmutable` (`true`), seven assets, `gh attestation verify <asset> --repo maccavelli/gobble-cli
   --signer-repo maccavelli/go-selfupdate-lib`, and the unpacked release `gobble version` reporting go 1.27.5. The
   release run's publish job log shows Go 1.27.5 for the archive check (R24). The `update` checks of
   `developing.md:282-291` do not apply from a `v0.12.x` install (it cannot read archives); the Linux machine's `v0.12.0`
   is replaced by hand once.
4. The MADR's Completion section and status, this PLAN's status and the index cells are updated; the dated deviation
   entries, if any, are in the execution record.

Acceptance: CI green on three runners on 1.27.5; the release, once the owner makes it, shows go1.27.5 in `go version -m`
and in the publish job's log.

## Verification

| Confirmation | Command or reading | Where |
| :--- | :--- | :--- |
| 1 `go.mod` and `go.sum` hold only R1 and R24 | `git diff go.mod go.sum`; `go mod tidy -diff` in both modules | P1 step 2 |
| 2 acpext one line, no `toolchain` | `git diff acpext/go.mod`; `git grep -n '^toolchain' -- '*go.mod'` empty | P1 step 2 |
| 3 no stale `1.27.4` or `v1.26.3` | the two `git grep` commands of the MADR | P1 steps 4, 5 |
| 4 `check_libs.py` | `python3 scripts/check_libs.py --self-test` | P1 step 8 |
| 5 govulncheck, binary | `go tool govulncheck` source and `-mode=binary`; `go version -m` | P2 |
| 6 gates | `make preflight` (macOS, Linux, Windows); `make race` (macOS, Linux; not WSL, not Windows) | P1 step 8 |
| 7 records | `make check-records markdownlint` | P0 step 5, P1 |
| 8 CI | `gh run view <id> --json jobs` | P3 step 1 |
| 9 the two pins | `git grep -n 'v1\.26\.4' -- .github`; `gh api repos/maccavelli/go-selfupdate-lib/commits/v1.26.4 --jq .sha` | P1 step 3 |
| 10 WSL sentence untouched | `git diff docs/guides/developing.md` holds the line-9 hunk only | P1 step 5 |
| 11 the release | `go version -m` of the release binary; the publish job's log | P3 step 3 |

## Rollout and Rollback

* **Rollout.** One commit for P0 (the records) and one for P1, staged by the agent and committed by the owner; the
  owner pushes; the owner tags go-selfupdate-lib `v1.26.4` before P1 starts and gobble `v0.13.0` after CI is green. No
  acpext tag.
* **Rollback of P1:** revert its commit: `go.mod`, `go.sum`, `acpext/go.mod`, the two workflow pins, `check_libs.py` and
  the docs return together; CI's govulncheck fails
  again on the six advisories, so it is reverted only to be replaced.
* **Nothing published is undone.** A pushed tag or a published release stays (immutable); the fix is the next release.

## Execution record

**2026-12-11, build pass 1 (go-selfupdate-lib `v1.26.4` present: `git ls-remote` printed the tag object and the peeled `70358cb2fdef26c66c2e7fb1d16d0829f44c409b`).**

* **P0.** At HEAD `d8a7288` (origin/main `fbf1679`, two records commits ahead): `go.mod:3` and `acpext/go.mod:3` `go 1.27.4`, no `toolchain` line; `go.mod:18`, `go.sum:53-54`, `ci.yml:193`, `:205` at `v1.26.3`; `check_libs.py:154`, the doc lines and `developing.md:54` as the MADR says; `go list -m all` lists `x/net v0.61.0`, `go mod why` "main module does not need" both x/net and x/crypto; `go -C acpext list -deps ./...` names none of `net/http`, `mime/multipart`, `encoding/json`, `encoding/json/v2` (an exact-name grep exits 1). `git rev-list v0.12.0..HEAD --count` is 29 (the MADR's 28 plus the records commit `d8a7288`; no content change). `go version` here `go1.27.5 darwin/arm64`; the module-cache `go1.27.4` prints `go1.27.4 darwin/arm64`. The index rows exist.
* **P1.** Seen failing on a scratch copy (`git archive HEAD`), `GOTOOLCHAIN=local` go1.27.4 `go tool govulncheck ./...` exit 3, naming GO-2026-7038, 7049, 7051 and 7052 (source mode reports reachable ones only; 7037 and 7039 are not reached by the root's call graph); go1.27.5 exit 0, "No vulnerabilities found." Then `go mod edit -go=1.27.5`, `go get …@v1.26.4`, `go mod tidy`: the diffs are the `go` line, the requirement and the two `go.sum` pairs; acpext one line; no `toolchain` line (`git grep -n '^toolchain' -- '*go.mod'` empty). Workflow pins set to `70358cb2fdef26c66c2e7fb1d16d0829f44c409b # v1.26.4` (equal to `gh api … commits/v1.26.4 --jq .sha`); the `v1.26.3` grep of `.github` was non-empty before and is empty after; `actionlint` exit 0. `check_libs.py:154` `go1.27.5` (the `go1.27.4` grep of `scripts` was non-empty before, empty after). Docs edited: `README.md:54`, `:489`, `:505`; `AGENTS.md:16`; `docs/architecture.md:9`, `:221`; `developing.md:9` only. `git grep '1\.27\.4'` outside records prints only `docs/README.md:129`, `:130`, `:132`; `git grep 'v1\.26\.3'` outside records and the index prints nothing. Dated notes in 0004, 0023 and 0042. The old toolchain is refused: `GOTOOLCHAIN=local` go1.27.4 `go build ./...` exit 1, "go.mod requires go >= 1.27.5 (running go 1.27.4; GOTOOLCHAIN=local)", and the same under `-C acpext`.
* **Gates.** `python3 scripts/check_libs.py --self-test` exit 0. `make preflight`: this macOS machine under `run-heavy` status 0; the Linux machine (`run-on-host --need linux`) exit 0; the Windows laptop (`run-on-host --need windows`) exit 0. `make race`: this macOS machine under `run-heavy` status 0; the Linux machine (`run-on-host --need linux --race`, not WSL) status 0. `go test -count=1 ./...` on the Windows laptop status 0. `go mod tidy -diff` exit 0 in both modules; `go -C acpext list -m -f '{{.GoVersion}}'` prints `1.27.5`. Logs are in the session scratchpad with the prefix `w5-gob-`.
* **P2.** `CGO_ENABLED=0 go build ./cmd/gobble`: `go version -m` prints `go1.27.5`, lists `go-selfupdate-lib v1.26.4` and neither `x/net` nor `x/crypto`; `go tool govulncheck -mode=binary` exit 0, "No vulnerabilities found."; source mode in both modules exit 0. Seen failing: the base tree built with go1.27.4 (module cache) and checked with go1.27.5 `-mode=binary` exit 3, naming GO-2026-7037, 7038, 7039, 7049, 7051 and 7052. The binary was never run.
* **P3.** Not started: the owner's commit, push, CI check and `v0.13.0` tag. *(2026-12-11, step 1 done:)* the owner
  committed the change as `b39cbc9` and pushed it. CI run 48917724122 on `b39cbc9` ended `success`: `validate` on
  `ubuntu-24.04`, `windows-2025` and `macos-15`, `test-isolation`, `sbom`, `build / build` (go-selfupdate-lib
  `v1.26.4`'s build workflow) and its five `identity` legs passed; each setup step printed "Successfully set up Go
  version 1.27.5"; `make preflight`'s govulncheck printed "No vulnerabilities found." for both modules on all three
  `validate` runners; `release` was skipped (no tag). Docs run 48917723585 ended `success`. Steps 2 and 3 (the
  `v0.13.0` tag and the release checks) are the owner's next. *(2026-12-11, steps 2 and 3:)* the owner tagged
  `v0.13.0` (annotated, on `afec3e0`, the PLAN entry above) and pushed it. Release run 48920237244 ended `success`,
  `release / publish` included (`release / sign` skipped, as before); the release was published 2026-12-12T02:52:12Z
  with `gobble-darwin-arm64.tar.gz`, `gobble-linux-amd64.tar.gz`, `gobble-linux-arm64.tar.gz`,
  `gobble-windows-amd64.zip`, `gobble-windows-arm64.zip`, `gobble.spdx.json` and `SHA256SUMS`. The coordinator
  downloaded the darwin/arm64 and linux/amd64 archives into a fresh directory: each matched its `SHA256SUMS` line, held
  the one member `gobble`, and, read and never run, showed `go1.27.5`, `go-selfupdate-lib v1.26.4` and
  `vcs.revision=afec3e0be9ce337600f2ef50ed7caa9b3f1e9454` under `go version -m`; `govulncheck -mode=binary` exit 0,
  "No vulnerabilities found." for both. Left: the owner replaces each v0.12.x install by hand once (record 0083 G6; the
  owner: "No, I'll do it by hand"), then `gobble update --check` from each replaced install exits 0. *(2026-12-11,
  close:)* the owner replaced the installs by hand and reported, quoted exactly: "gobble checks out fine". Every
  step of P0 to P3 is met; this PLAN is `complete`.
* **Deviations.** None. Two reading differences, no action: the source-mode base run named four advisories, not six (above); the commit count is 29.
* **Review follow-up 2026-12-11.** The status prose (MADR Decision Outcome, this PLAN's Goal, the index PLAN row) now matches the front matter. `check_libs.py`'s self-test gained the case "the vetted clones' toolchain is go.mod's go line" (`clean_env()["GOTOOLCHAIN"] == "go" + go.mod's go version`); seen failing on a scratch copy with `:154` set to `env.update(GOTOOLCHAIN="go1.27.4", ...)`: that case printed FAIL, exit 1; on the tree it prints ok, exit 0.
* **Reported to the owner, not changed:** `developing.md:54` (WSL `make race`); the empty `golang.org/dl` wrapper at `~/go/bin/go1.27.4`.
