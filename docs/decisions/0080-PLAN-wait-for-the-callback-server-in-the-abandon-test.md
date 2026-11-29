---
status: complete
date: 2026-11-29
associated-madr: "0080-MADR-wait-for-the-callback-server-in-the-abandon-test.md"
---
<!-- markdownlint-disable MD013 MD024 MD033 MD036 MD060 -->

# Implement waiting, bounded, for the sign-in's callback server in the abandon test

Associated MADR: [0080-MADR-wait-for-the-callback-server-in-the-abandon-test.md](0080-MADR-wait-for-the-callback-server-in-the-abandon-test.md)

*(2026-11-29: approved with the MADR, on the owner's ruling, quoted exactly: **"Fix the test first, then tag (Recommended)"**; the option's
text: "Small record: wait (bounded) for the callback server to appear instead of one check; red-first with a plant, gate, your commit, green
CI, then the tag. Avoids the flake hitting the tag's own CI run." Built on `4749f8f`; the PLAN is `in-progress` until the owner's commit's CI
is green.)*

## Goal

`TestAuthenticateAbandonedLeavesNothing` waits, up to 5 s, for the SDK's callback server to appear in the stacks instead of reading them
once, so a server goroutine the scheduler has not yet run no longer fails it; a run in which no server appears still fails with the same
message.

## Scope

### In scope

* `acpserver/authreal_test.go`: `callbackServersAbove`, its call at the presence check, and the two comments (MADR R1, R2, R8).
* `docs/README.md`: this pair's two index rows.

### Out of scope

* MADR R6 (FU1) and R7; any production file of gobble or the SDK.
* The abandon-side check (`:368` at the base), which stays as it is (R4).

## Implementation Steps

### Phase 0: re-ground

1. At `4749f8f`, confirm the MADR's lines: `acpserver/authreal_test.go:316-325`, `:334-373` (`:335`, `:345-352`, `:368`);
   `acpserver/authsignin_test.go:126-134`, `:595-614`; `acpserver/authsignin.go:225`, `:403`; `go.mod:16` (`v1.35.0`); the SDK's
   `llmprovider/auth/oauth_loopback.go:223-244`, `:608-633` and `internal/signinflow/signinflow.go:454-461` from the module cache.

### Phase 1: the poll

1. **Reproduction** (`<scratch>/g-flake-cb/repro.py setup`): a scratch clone at `4749f8f`; a scratch copy of the pinned SDK in which
   `serveCallbackListeners`' closure is kept and started by `time.AfterFunc(delay, func() { go serve(srv, ln) })`, the delay read from
   `REPRO_CB_DELAY_MS`; the clone's `go.mod` replaces the SDK with that copy.
2. **Red** (R1): the base test in the clone, delay 0 (control) and 300 ms.
3. **Code**: `callbackServersAbove(before int) int` beside `callbackServers`, 2 ms polls for up to 5 s, returning the last count; the presence
   check calls it; the message is unchanged. The comments as R8.
4. **Green** (R1) and **R2**: the fixed test in the clone, delay 300 ms and 8 s.
5. **Plant FP1**: the single read restored in the clone's fixed test, delay 300 ms.
6. **R3**: `go test -race ./acpserver -run '^TestAuthenticateAbandonedLeavesNothing$' -count=200` on this Mac through `run-heavy` and on the
   Linux machine through `run-on-host --need linux --race`, on the real SDK.
7. **Docs** (rows below), then the gates.

### Tests (one per decided row)

| Row | Test | Asserts |
| :--- | :--- | :--- |
| R1 | `TestAuthenticateAbandonedLeavesNothing`, reproduction at 300 ms | red at the base on `authreal_test.go:351`; passes with the fix |
| R2 | the same, reproduction at 8 s | fails with the guard's message after the 5 s bound |
| R3 | the same, real SDK, `-race -count=200`, two hosts | 200 of 200 each |
| R4 | the same runs | the abandon check passes unchanged |
| R5 | MADR F6's search | recorded; no change |
| R8 | docs rows | the comments name `v1.35.0` `:616` and the poll |

### Plants

| Plant | Change (scratch clone only) | Caught by |
| :--- | :--- | :--- |
| FP1 | `callbackServersAbove(before)` back to `callbackServers()` at the presence check | R1's reproduction fails on the guard's line |

## Verification

* `make pre-add-check FILES=acpserver/authreal_test.go`.
* `go test -count=1 ./...` and `make check-test-isolation` through `run-heavy` on this Mac.
* `make preflight` on this Mac (`run-heavy`), the Linux machine (`run-on-host --need linux --race`, with `make race` there) and the Windows
  laptop (`run-on-host --need windows`).
* `make check-records`; `make markdownlint`; denyscan (go-llmprovider-sdk `tools/denyscan.py --root <repo> --changed`) and the disclosure
  guard's `redact` dry run, on a scratch clone with the new files intent-to-add.

## Rollout and Rollback

A test-only change, staged by the coordinator and committed by the owner; the tag follows a green CI run of that commit. Rollback is reverting
the commit; nothing else depends on it.

## Execution record

### Phase 0 (2026-11-29)

Every line the MADR cites was read at `4749f8f` and holds (the MADR was written from those reads). No drift.

### Phase 1, pass 1 (2026-11-29)

Evidence in `<scratch>/g-flake-cb/`.

| Step | Command (in the scratch clone unless named) | Result |
| :--- | :--- | :--- |
| reproduction | `repro.py setup` | clone at `4749f8f`; SDK copy patched (both anchors found once, edits landed); `replace` added |
| control | base test, delay 0, `-count=5` (`base-d0.log`) | exit 0, 5 pass |
| R1 red | base test, delay 300 ms, `-count=5` (`base-d300.log`) | exit 1, 5 of 5 fail: `authreal_test.go:351: 0 callback servers while the sign-in runs, 0 before it: the test holds nothing` (CI's line) |
| R1 green | fixed test, delay 300 ms, `-count=20` (`fix-d300.log`) | exit 0, 20 pass |
| R2 | fixed test, delay 8 s, `-count=1` (`fix-d8000.log`) | exit 1: `authreal_test.go:366: 0 callback servers while the sign-in runs, 0 before it: the test holds nothing`, `--- FAIL (10.01s)` (the 5 s bound, then acptest's 5 s cleanup, MADR F4) |
| FP1 | single read restored, delay 300 ms, `-count=5` (`plant-fp1-d300.log`) | exit 1, 5 of 5 fail: `authreal_test.go:366: 0 callback servers while the sign-in runs, 0 before it: the test holds nothing`; the clone's test then restored to the fix |
| R3, this Mac | shared tree, `run-heavy -- go test -race ./acpserver -run '^TestAuthenticateAbandonedLeavesNothing$' -count=200 -v` (`race200-mac.log`) | exit 0, 200 `--- PASS`, 0 `--- FAIL` |
| R3, the Linux machine | shared tree, `run-on-host --need linux --race -- go test -race … -count=200 -v` (`race200-linux.log`) | exit 0 on the Linux machine (not a fallback), 200 `--- PASS`, 0 `--- FAIL` |

**Gates** (shared tree unless named; logs `gate-*.log` in `<scratch>/g-flake-cb/`):

| Gate | Host | Exit |
| :--- | :--- | :--- |
| `make pre-add-check FILES=acpserver/authreal_test.go` (gofmt, golangci-lint, govulncheck) | this Mac | 0 |
| `run-heavy -- go test -count=1 ./...` | this Mac | 0 |
| `run-heavy -- make check-test-isolation` (0 written above the roots, 0 left in them) | this Mac | 0 |
| `run-heavy -- make preflight` | this Mac | 0 |
| `run-on-host --need linux --race -- make preflight race` | the Linux machine | 0 (`acpserver` ok under `-race`) |
| `run-on-host --need windows -- make preflight` | the Windows laptop | 0 |
| the pair under the record profile (the repository's markdownlint config, `*` lists, no record globs excluded), on a scratch copy; then a planted break | this Mac | 0; the plant 1 |
| denyscan (`--changed`) and the disclosure guard's `redact` dry run, on a scratch clone at `4749f8f` with the change copied in and the new files intent-to-add; then a planted home path in the MADR | this Mac | 0 and 0 ("would edit 0 file(s)"); the plant: denyscan 1, `redact` shows the edit it would make |

`make check-records` and `make markdownlint` ran inside each preflight. No step failed twice; one build pass.

**Docs rows.**

* `acpserver/authreal_test.go:316-319` (`callbackServers`' comment) — fixed: cites `v1.35.0` `:616`.
* `acpserver/authreal_test.go:327-332` (`callbackServersAbove`) — fixed: new, says why it polls.
* `acpserver/authreal_test.go:341-348` (the test's comment) — fixed: the frame must appear, polled.
* `docs/README.md:178-179` — fixed: this pair's index rows.
* `docs/decisions/0051-PLAN-sign-in-through-acp-elicitation-on-the-sdk-auth-contract.md:2804`, `:2849`, `:2942`, `:3063` — checked, unchanged:
  history, still true (the frame is present while the sign-in runs).
* docs: searched `README.md`, `docs/README.md`, `docs/architecture.md`, `docs/guides/`, `docs/decisions/`, `docs/reports/` and every `.go`
  file for `AbandonedLeavesNothing`, `serveCallbackListeners` and `callbackServers`. The repository keeps no changelog.

### Shipped (2026-11-29)

* The work is commit `c447458` itself, released in gobble `v0.12.0`, which the owner tagged at `c447458`: the tag's CI run 46307831578 is green, `main`'s CI run 46305586819 is green at `c447458`, and the release is published with 7 assets (five binaries, the SPDX SBOM and `SHA256SUMS`).
* Every decided row is tested and the plant caught (pass 1); R3's 200 of 200 `-race` runs on this Mac and the Linux machine; every
  gate exited 0; the tag followed `main`'s green CI run of the commit ("Rollout and Rollback"). The status is `complete`.
