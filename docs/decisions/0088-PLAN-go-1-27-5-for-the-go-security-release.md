---
status: proposed
date: 2026-12-11
associated-madr: "0088-MADR-go-1-27-5-for-the-go-security-release.md"
---
<!-- markdownlint-disable MD013 MD024 MD060 -->

# Implement moving Go to 1.27.5 for the 2026-12-11 Go security release

Associated MADR: [0088-MADR-go-1-27-5-for-the-go-security-release.md](0088-MADR-go-1-27-5-for-the-go-security-release.md)

## Goal

Both modules and the docs state the Go the MADR decides, `go tool govulncheck` is clean for both modules and for a
built `gobble`, the gates pass, and CI on the owner's push runs go1.27.5 on three runners. The plan is complete when the
MADR's Confirmation 1 to 8 are met; Confirmation 9 follows the owner's release.

The MADR is `proposed` with two open rows, R2 (acpext's `go` line) and R15 (the release number). This PLAN is `proposed`:
nothing below starts before the MADR is `accepted`, the owner has answered R2 and R15, and the owner approves the plan.
P0 and P1 are written for R2 Option 1 (no acpext edit); R2 Option 2 adds one edit, marked.

## Scope

**In scope.** `go.mod`; `scripts/check_libs.py` (`:154`); `README.md` (`:54`, `:489`); `AGENTS.md` (`:16`);
`docs/architecture.md` (`:9`); `docs/guides/developing.md` (`:9`); dated notes in `0004-MADR-go-module-architecture.md`
(the Toolchain line) and `0023-MADR-pin-current-releases.md` (the Go row); under R2 Option 2, `acpext/go.mod` and a note
in `0042-MADR-acpext-extension-contract-module.md` D1; this pair and its two index rows.

**Out of scope.** Any dependency, code, test or golden change (MADR R14); `golang.org/x/net` and `x/crypto` (R12);
CI workflows (R3 to R6); test data carrying Go version strings (R11); `docs/README.md`'s history rows (R9); the
tag, the push and the release (R15); magic-cli-remote (R23); the `developing.md` "run `make race` in WSL" sentence,
which is reported, not edited (R18).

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
  `~/.agents/skills/available-dev-hosts/scripts/run-on-host` (after `pick-host`), or `run-heavy` on this machine, one heavy
  run per host at a time. `-race` runs on this macOS machine and the Linux machine, never in WSL, and not on the Windows
  laptop. The Windows laptop runs `make preflight` and `go test -count=1 ./...`.
* **C6. Staging and commits.** The agent stages by path after `git status --porcelain`; the owner commits with
  `git commit --no-edit`. Before a push the disclosure guard runs over the outgoing commits as `AGENTS.md` gives it. The
  push, the tag and the release are the owner's, on an explicit word. One phase, one commit.

## Implementation Steps

### P0 — the records, and a re-ground

1. **Re-ground at HEAD** (each reading quoted in the execution record): `go.mod:3` and `acpext/go.mod:3` are
   `go 1.27.4` with no `toolchain` line; `scripts/check_libs.py:154`; the five current-state doc lines (`README.md:54`,
   `:489`, `AGENTS.md:16`, `docs/architecture.md:9`, `docs/guides/developing.md:9`); `ci.yml:60-62`, `:144-146`; `go list
   -m all` and `go mod why -m golang.org/x/net golang.org/x/crypto` (MADR F7); `go -C acpext list -deps ./...` names no
   `net/http`, `mime/multipart`, `encoding/json` or `encoding/json/v2` (R2's facts); `git rev-list v0.12.0..HEAD --count`.
2. **`go version` on each host the phases use** prints `go1.27.5`; a host that does not is a deviation.
3. **The toolchain documentation** (MADR F4): read go.dev/doc/toolchain (or the Go release notes of 1.21) for the sentence
   on dependencies' `go` and `toolchain` lines, and record it in the MADR's More Information, or amend F4 if it differs.
4. **The owner's answers** to R2 and R15 are recorded in the MADR (the rows become `decided`, `status: accepted`) and
   in this PLAN's execution record before P1 starts.
5. **Index rows.** `docs/README.md` gets this pair's two rows, after 0087's. `make check-records markdownlint`: exit 0.

Acceptance: every cited line reads as the MADR says, or the MADR is amended first; both rows link the two files.

### P1 — Go 1.27.5 in the modules and the docs (MADR R1, R2, R7, R8, R10)

1. **C1.** Then, on a scratch copy (C3), see the base fail: `go tool govulncheck ./...` under `GOTOOLCHAIN=go1.27.4`
   (install it by name on a host that does not have it: `go install golang.org/dl/go1.27.4@latest` then
   `go1.27.4 download`, an owner-visible download; or skip this step and quote the coordinator's evidence) exits 3 and
   names GO-2026-7037 to 7039, 7049, 7051 and 7052; under go1.27.5 it exits 0.
2. **The `go` line:** `go mod edit -go=1.27.5`, then `go mod tidy`. `git diff go.mod` is one line; `go.sum` unchanged;
   no `toolchain` line. *(R2 Option 2 only: `go -C acpext mod edit -go=1.27.5` and `go -C acpext mod tidy`, one line,
   and a dated note in 0042-MADR D1.)*
3. **`scripts/check_libs.py:154`:** `GOTOOLCHAIN="go1.27.5"`. Seen failing (C3): on a scratch copy, leave the literal
   at `go1.27.4`, and `git grep -n 'go1\.27\.4' -- scripts` finds it (non-empty); after the edit it is empty.
4. **The docs:** the five current-state lines name Go 1.27.5; `developing.md:9` names `go version go1.27.5 …`.
   `git grep -n '1\.27\.4' -- . ':!docs/decisions' ':!docs/reports'` prints only `docs/README.md`'s history rows.
5. **The records:** dated notes in 0004-MADR's Toolchain line (the form of its 2026-11-11 note, naming `go1.27.5` and this
   record) and 0023-MADR's Go row.
6. **The old toolchain is refused** (C3), on a scratch copy of the changed tree with `go.mod`'s line set above the
   installed Go (for example `go 1.27.9`) and `GOTOOLCHAIN=local`: `go build ./...` exits 1 with `go.mod requires go >=
   1.27.9`. If go1.27.4 is installed, `GOTOOLCHAIN=go1.27.4 go build ./...` on the real change exits 1 with
   `go.mod requires go >= 1.27.5`.
7. **Gates (C5):** `python3 scripts/check_libs.py --self-test` exit 0; `make preflight` exit 0 (it includes
   govulncheck for both modules, `go mod tidy` and the records check); `make race` exit 0 on this machine and on the
   Linux machine; `make preflight` and `go test -count=1 ./...` on the Windows laptop.
8. **Stage by path** (C6): the files of steps 2 to 5; the owner commits.

Acceptance: steps 1, 3 and 6 fail and pass as written; `git diff --stat` names only this phase's files; the gates pass.

### P2 — the shipped binary

1. `CGO_ENABLED=0 go build -o <TMP>/gobble ./cmd/gobble`; `go version -m <TMP>/gobble` prints `go1.27.5` and lists no
   `golang.org/x/net` or `golang.org/x/crypto` (MADR R12).
2. `go tool govulncheck -mode=binary <TMP>/gobble` exits 0, "No vulnerabilities found."; `go tool govulncheck ./...` and
   `go tool govulncheck -C acpext ./...` exit 0 (MADR R13).
3. Seen failing (C3): the same `-mode=binary` check on a binary built with go1.27.4 (where installed, or the Linux
   machine's installed `gobble` v0.12.0, read only, never run) exits 3 and names the six advisories.

Acceptance: both runs exit 0 and the plant fails as quoted.

### P3 — CI on the owner's push, and the release

1. **After the owner's push** (the disclosure guard first, C6): `gh run list --workflow CI --branch main --json
   databaseId,headSha,status,conclusion` names the run for `HEAD`; `gh run watch <id> --exit-status` exits 0;
   `gh run view <id> --json jobs` shows `validate` on `ubuntu-24.04`, `macos-15` and `windows-2025`, `test-isolation` and
   `sbom` and `build` `success`. Each setup-go step's log says it set up Go 1.27.5 (`gh run view <id> --log` filtered to
   "Setup go version spec").
2. **If CI picks a different Go** (MADR R20): the phase stops. Quote the setup-go line and `go.mod`; do not edit a
   workflow or add a `toolchain` line without the owner's word; record the deviation here and, if a decision changes, in
   the MADR.
3. **The release** (the owner's tag, R15's chosen number): the owner runs the Releasing steps of
   `docs/guides/developing.md` and the proxy `@v/list` check; then the "After each `v*` release" checks: the tag push
   prints no "Bypassed rule violations", `gh release verify <tag>`, `gh release view <tag> --json isImmutable`
   (`true`), seven assets, `gh attestation verify <asset> --repo maccavelli/gobble-cli --signer-repo
   maccavelli/go-selfupdate-lib`, and the unpacked release `gobble version` reporting go 1.27.5. The `update` checks
   of `developing.md:282-291` do not apply from a `v0.12.x` install (it cannot read archives); the Linux machine's
   `v0.12.0` is replaced by hand once.
4. The MADR's Completion section and status, this PLAN's status and the index cells are updated; the dated deviation
   entries, if any, are in the execution record.

Acceptance: CI green on three runners on 1.27.5; the release, once the owner makes it, shows go1.27.5 in `go version -m`.

## Verification

| Confirmation | Command or reading | Where |
| :--- | :--- | :--- |
| 1 `go.mod` one line, no `go.sum` change | `git diff go.mod`; `git diff --stat`; `go mod tidy -diff` in both modules | P1 step 2 |
| 2 acpext's line per R2 | `git diff acpext/go.mod` (empty under Option 1) | P1 step 2 |
| 3 no stale `1.27.4` | `git grep -n '1\.27\.4' -- . ':!docs/decisions' ':!docs/reports'` | P1 steps 3, 4 |
| 4 `check_libs.py` | `python3 scripts/check_libs.py --self-test` | P1 step 7 |
| 5 govulncheck, binary | `go tool govulncheck` source and `-mode=binary`; `go version -m` | P2 |
| 6 gates | `make preflight`; `make race` (macOS, Linux; not WSL, not Windows) | P1 step 7 |
| 7 records | `make check-records markdownlint` | P0 step 5, P1 |
| 8 CI | `gh run view <id> --json jobs` | P3 step 1 |
| 9 the release | `go version -m` of the release binary | P3 step 3 |

## Rollout and Rollback

* **Rollout.** One commit for P0 (the records) and one for P1, staged by the agent and committed by the owner; the
  owner pushes; the owner tags the release R15 chooses.
* **Rollback of P1:** revert its commit: `go.mod`, `check_libs.py` and the docs return together; CI's govulncheck fails
  again on the six advisories, so it is reverted only to be replaced.
* **Nothing published is undone.** A pushed tag or a published release stays (immutable); the fix is the next patch.

## Execution record

Not started.
