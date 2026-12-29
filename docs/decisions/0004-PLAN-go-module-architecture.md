---
status: in-progress
date: 2026-10-20
associated-madr: "0004-MADR-go-module-architecture.md"
---
# Implement the gobble module architecture: scaffold, contracts, boundaries, toolchain, release

Associated MADR: [0004-MADR-go-module-architecture.md](0004-MADR-go-module-architecture.md)

Also executes the identity decisions in
[0003-MADR-gobble-product-identity.md](0003-MADR-gobble-product-identity.md)
(names, directories, build info). The Pi bridge is not built here.

## Goal

A buildable, testable, releasable Go 1.27.1 module whose package tree,
contracts, import boundaries, and toolchain gates match 0004-MADR. At the
end it produces a `gobble` binary that answers `version`, `completion`, and
`config path`, and it contains no agent behaviour.
[0002-PLAN-cli-acp-headless-mcp-v1.md](0002-PLAN-cli-acp-headless-mcp-v1.md)
Phase 1 starts from this tree.

The CLI library is Kong. Phase 2 builds `internal/cli` with Kong, not
another command library. gobble has two modes: a native terminal CLI
mode, which is the default, and an enhanced terminal TUI mode. Core TUI
is go-tui-lib. This plan does not import it and does not reimplement
core TUI. Where a core behaviour is not in the library yet, gobble waits
rather than copying it. Self-update is go-selfupdate-lib. This plan does
not reimplement self-update. As much code as possible is canonical:
sibling libraries and the standard library rather than local copies.
The module is Go 1.27.1, idiomatic, and modular.

## Scope

In:

* `go.mod`, `tool` directives, Makefile, `scripts/go-precheck.sh`,
  `.golangci.yml`, ~~`.editorconfig`~~ *(struck 2026-10-04: no fleet repository has one; 0007-MADR D8)*, `LICENSE`, `NOTICE`
* One `doc.go` per package in the 0004-MADR package map, stating the tier
* Contract types and interfaces for `llm`, `tool`, `session`, `hook`,
  `permission` and `gobble` (compiling, documented, no behaviour)
* `internal/archtest`, `internal/buildinfo`, `internal/appdirs`,
  `internal/logging`, `internal/cli` root (Kong)
* Test harness packages `llm/llmtest` and `acpclient/acptest` (skeletons
  that later phases fill)
* CI (three operating systems) and a tag-driven release workflow, dry-run
  only
* `docs/architecture.md` rewritten to describe the tree that now exists

Out:

* Any agent loop, tool, provider, or ACP method behaviour. That is
  0002-PLAN from Phase 1 onwards, then
  [0005-PLAN-v1-feature-scope.md](0005-PLAN-v1-feature-scope.md).
* Pushing a tag or publishing a release. A tag needs an explicit ask in
  the same turn, per the global rule.
* Renaming the repository (0003-MADR, the option not chosen).

## Implementation Steps

### Phase D — current sibling-source documentation (before Phase 0) (complete)

This phase may be approved and committed separately from the Go scaffold.
It changes documentation only. It does not add a module requirement or claim
that gobble code exists.

1. Reconcile `README.md`, `docs/README.md` and `docs/architecture.md` with
   the 2026-10-02 amendments of this MADR and
   [0005-MADR-v1-feature-scope.md](0005-MADR-v1-feature-scope.md).
   `architecture.md` keeps describing the current documentation-only gobble
   tree; it identifies sibling code as a planned dependency, with version
   evidence and no invented package in gobble.
   Refresh the 0004/0005 MADR and PLAN source inventories if sibling commits
   or tags have changed since those amendments; keep released APIs separate
   from development HEAD.
2. Retain earlier MADR and PLAN paragraphs as dated history. Add clear
   current-state pointers where a reader would otherwise mistake the old
   `v1.1.0`, pre-S8 SDK or no-TUI-library assertions for today's API.
   Use 0005-PLAN's 2026-10-02 F4, F9 and F10 amendment as the future
   implementation boundary. Do not modify any sibling repository.
3. Check the three sibling commit/tag ids and exported APIs against their
   source, then check every newly added relative Markdown link resolves.
   Search the updated docs for the old current-state claims and ensure each
   is either labelled as a dated observation or superseded by a nearby
   current-state pointer. Run `git diff --check`.

**Accept:** the entry pages identify the three sibling repos and their
actual present surfaces; none says gobble imports them yet; links resolve;
`git diff --check` is clean. Commit this documentation phase after its
checks. Phases 0–5 retain their separate approval and execution order.

### Phase 0 — module and toolchain (complete)

1. `go mod init github.com/maccavelli/gobble-cli`. Set `go 1.27.1`.
2. Add `tool` directives:
   * `golang.org/x/vuln/cmd/govulncheck`
   * `honnef.co/go/tools/cmd/staticcheck`, pinned to the version
     magic-cli-remote pins (MADR 0170: staticcheck 0.8.1; re-resolve)
   * `golang.org/x/exp/cmd/apidiff`
   * `golang.org/x/lint/golint`

   Record the resolved versions in this PLAN (dated note).
3. ACP pin, chosen 2026-09-30 (0004-MADR recommendation, owner directed
   alignment with current facts): `require github.com/coder/acp-go-sdk v0.13.5`
   and
   `replace github.com/coder/acp-go-sdk => github.com/maccavelli/acp-go-sdk v0.13.6-mcr.1`,
   so the agent side has the same overflow policy as mcremote (magic-cli-remote
   MADR 0167). Do not add a relative `replace`.
4. Do **not** `require` `go-llmprovider-sdk` or `go-core-lib` in this
   phase. Nothing in the scaffold imports them. Record the pins later
   phases will use (re-resolved when the first import lands):
   * `github.com/maccavelli/go-core-lib v1.1.0`
     (`96b30961180671ab3697585951219001ecbb1c90`) — first imported in
     [0005-PLAN](0005-PLAN-v1-feature-scope.md) F10 (`gobble update`) and
     used as a workflow pin in this plan's Phase 4;
   * `github.com/maccavelli/go-llmprovider-sdk` — no tag. First imported
     in [0002-PLAN](0002-PLAN-cli-acp-headless-mcp-v1.md) Phase 3 at a
     commit pseudo-version of that module's `origin/main` (probed
     `3d4aff5f2be9363877aae0987755e6781f1cae98` on 2026-09-30). Re-resolve
     at 0005-PLAN F4. Do not import the pre-S8 `Generate*` API.
5. Create the Makefile. Target names follow magic-cli-remote:
   * `build`, `install`, `test`, `race`, `vet`, `fmt`, `lint`
     (golangci-lint v2), `staticcheck` (for linux, darwin, windows),
     `vulncheck`, `tidy`, `clean`
   * `pre-add-check` (runs `scripts/go-precheck.sh`)
   * `preflight` (all gates)
   * `check-cgo-off`
   * `verify-build-metadata`
   * `fix-check` (`go fix -diff ./...` must be empty)
   * `archtest`
   * `apidiff` (no-op until the first tag) *(2026-10-07: no-op below `v1.0.0`, and failing from `v1.0.0` until 0005-PLAN F10 step 6 writes the comparison; see "Phase 5 made executable")*
6. Write `scripts/go-precheck.sh`: gofmt (not gofumpt), per-file golint,
   and govulncheck (`GO_PRECHECK_SKIP_VULN=1` skips it). This is the same
   contract as the fleet script and the global pre-add hook.
7. Write `.golangci.yml` (v2) with mcplib's linter set: bodyclose,
   errcheck, errorlint, gocognit, goconst, gocritic, gocyclo, gosec, govet,
   ineffassign, makezero, misspell, nakedret, nilerr, revive, staticcheck,
   unconvert, unparam. *(2026-10-04: mcplib's set is these plus `unused` and `whitespace`, with the `gofmt` and `goimports` formatters; 0007-PLAN P5 adds them.)*
8. ~~Add `LICENSE` (MIT) and `NOTICE`. `NOTICE` credits Pi's MIT copyright
   line (0003-MADR) and `go-core-lib` (Apache-2.0) for the self-update
   library and reusable workflow this plan will call. Do not invent a
   license line for `go-llmprovider-sdk`; that tree has no LICENSE file
   as of 2026-09-30.~~ *(Struck 2026-10-01: the owner chose Apache-2.0.
   `LICENSE` and `NOTICE` land in that change, ahead of this phase.
   Phase 0 does not recreate them.)* `LICENSE` is already the Apache
   License 2.0, the fleet copy. `NOTICE` already credits Pi (MIT),
   `go-core-lib` (Apache-2.0), and `go-llmprovider-sdk` (Apache-2.0).

**Accept:**

* `go build ./...` and `go test ./...` pass.
* `make preflight` passes.
* `go tool govulncheck ./...` runs from the tool directive, with no global
  install.
* `make check-cgo-off` fails on a scratch copy that adds `import "C"`.
  Quote that failure in the handoff.

### Phase 1 — package skeleton and contracts (complete)

1. Create each directory in the 0004-MADR package map. Each gets a
   `doc.go` with a package comment whose first line after the summary is
   `Stability: stable|beta|internal|experimental`.
2. Write the contract types:
   * `llm`: `Provider`, `Request`, sealed `Event` set, `Message`,
     `Content`, `Usage`, `Cost`, `Model`, typed errors. This is the
     agent-facing facade. It does **not** import
     `go-llmprovider-sdk` in this phase. Shape it so F4's adapter is
     mechanical, against the SDK contract probed on 2026-09-30
     (`Provider.ID/Capabilities/Generate`, `Stream` as
     `iter.Seq2[Event, error]`, `APIError` + the sentinels listed in
     0004-MADR). Include a short mapping comment in `llm/doc.go`:
     `text_delta`/`reasoning_delta`/`item`/`done` → the sealed set;
     `ErrRateLimited`/`ErrQuotaExhausted`/`ErrAuthFailure`/
     `ErrContextOverflow` → `llm.ErrRateLimited`/`ErrQuota`/`ErrAuth`/
     `ErrContextOverflow`.
   * `llm/provider`: `doc.go` only in this phase (Stability: beta). No
     adapter behaviour yet. 0002-PLAN Phase 3 fills it.
   * `tool`: `Tool`, `Spec`, `Call`, `Env`, `Result`, `Annotations`,
     `Kind`, `Exposure`, generic `New[In, Out]`;
   * `session`: `Store`, `Log`, `Entry` union, `Header`, `ID`;
   * `hook`: `Hook`, `Event`, `Outcome`;
   * `permission`: `Policy`, `Rule`, `Decision`, `Mode`;
   * `gobble`: `New`, `Option`, `Runtime` (methods return
     `errors.ErrUnsupported` until later phases).

   Every wire struct uses `encoding/json/v2` tags. It has `omitzero` where
   a field is optional and a `json:",unknown"` `jsontext.Value` where the
   MADR requires forward compatibility.
3. Write `internal/archtest`. It runs `go list -deps -json ./...` and
   enforces the eight import-boundary rules in 0004-MADR, with a table
   test per rule. Rules 4 and 8 have no edges to fail on until the
   first import of `go-llmprovider-sdk` (0002-PLAN Phase 3) and
   `go-core-lib` (0005-PLAN F10); the table still names them.
4. Write the `Example` functions for `tool.New` and `gobble.New`. They
   compile, and their output is `// Output:`-checked where there is output.

**Accept:**

* `archtest` is green on the tree.
* On a **scratch clone** (never the working tree), plant
  `internal/cli → agent` and then `agent → charm.land/lipgloss/v2`. Each
  run fails and names the edge. Quote both failures in the handoff.
* `go doc ./tool` shows `New` with its generic signature.
* A round-trip test for a `session.Entry` with an unknown field is
  written, and fails against a copy that drops the `unknown` tag.

### Phase 2 — process edge and identity

Steps 7–13 were added on 2026-10-04 after
[0006-MADR-goose-cli-port-candidates.md](0006-MADR-goose-cli-port-candidates.md)
was accepted. They were not in this phase when it was first written.
Config implementation stays unspecified. The config surface is undecided
and will be either a native Kong facility or a surface we write.

1. `cmd/gobble/main.go`: `signal.NotifyContext(ctx, os.Interrupt,
   syscall.SIGTERM)`, then `os.Exit(cli.Main(ctx, os.Args[1:], os.Stdin,
   os.Stdout, os.Stderr))`.
2. `internal/buildinfo`:
   * `-X` variables `version`, `commit`, `date`, `buildKind`;
   * a `debug.ReadBuildInfo` fallback (module version and `vcs.revision`)
     so that `go install …@vX` still reports a version;
   * a User-Agent builder that returns the 0003-MADR format.
3. `internal/appdirs`: the 0003-MADR table, including `GOBBLE_HOME` and the
   per-role overrides.
4. `internal/logging`:
   * `slog` JSON or text output;
   * a rolling file sink in the state directory (the magic-cli-remote MADR
     0157 pattern, dependency-free);
   * `slog.NewMultiHandler` fan-out;
   * a redacting `ReplaceAttr` for keys matching `*key`, `*token`,
     `*secret`, and `authorization`;
   * **no stderr handler when the process is `gobble acp`**, because stdio
     is the protocol.
5. `internal/cli` root through Kong. Subcommands:
   * `version [--json]`;
   * `completion` (Kong), which prints a script for bash, zsh, fish,
     and powershell only. Not nu or elvish. Do not call clap_complete;
   * `config path`, which prints the four role directories;
   * `acp`, which returns "not yet implemented" and exit code 2 until
     0002-PLAN Phase 1. This stub is not the product `acp` command;
   * a session command and a one-shot command that share flags
     (steps 8 and 9);
   * session list, resume, and rename only (step 10);
   * `configure`, only on a TTY (step 12);
   * `info --check`, non-zero on provider failure (step 13).
6. Exit-code table in `internal/cli/exit.go`: 0 ok, 1 runtime failure, 2
   usage, 3 authentication, 4 cancelled (130 for SIGINT is kept when a
   signal ended the process).
7. In `cmd/gobble/main.go`, enable Windows virtual-terminal processing
   once on stdout and stderr before any UI, in addition to step 1.
   Use the standard library or an existing sibling. Do not depend on
   the Rust console crate. Do not copy an 8 MiB stack workaround
   (0006 D8).
8. Shared flags on the session command and the one-shot command, on the
   Kong definition in `internal/cli` (0006 D9).
9. One-shot input is exclusive among text, file, and stdin. Output is
   text or json only. Do not copy a stdin panic. Do not drop `--system`
   when the input is a file path (0006 D10).
10. Session subcommands are list, resume, and rename only (0006 D11).
11. A Go line editor with history. Ctrl+C clears the line. A Windows
   paste is not submitted once per line. Do not implement the editor
   with go-tui-lib. TUI stays go-tui-lib (0006 D12).
12. `configure` runs only on a TTY (0006 D13).
13. `info --check` exits non-zero on provider failure (0006 D14).

These commands are the Kong surface accepted in 0006. They do not
add agent-loop behaviour. That stays out of this plan (Scope).

Out of this phase, named by the 2026-10-04 acceptance in 0006 and not
added here: bare session (goose-as-default-session); the skills
command; a second parser (clap, Cobra, or fang), because this phase
stays on Kong; term aliases; man pages; hidden commands; Sigstore
update (self-update stays go-selfupdate-lib); a path-root override
(keep step 3); date log folders and 14-day cleanup (keep step 4);
product commands (real acp, serve, roam, mcp, gateway, schedule,
recipe, review, local-models, plugin); and a slash registry (one
registry outside the CLI binary, unknown slash is an error), which is
not a Phase 2 command. The `acp` line in step 5 remains the
not-yet-implemented stub. It is not the product command. Config
implementation stays unspecified.

**Accept:**

* `gobble version --json` prints `{name:"gobble", version, commit, date, go,
  os, arch}`.
* The `appdirs` table test passes for three GOOS values, with a fake
  `$HOME`, `$XDG_*`, and `%APPDATA%`.
* A test starts `gobble acp` with a closed stdin and asserts that nothing is
  written to stdout except JSON-RPC. It fails on a copy that logs a
  start-up banner to stdout.
* `gobble completion bash` and `gobble completion powershell` print a
  script on stdout and exit 0. nu and elvish are not required.
* Before any UI, virtual-terminal processing is enabled on stdout and
  stderr. The module graph does not depend on the Rust console crate,
  and there is no 8 MiB stack workaround.
* The session command and the one-shot command share one flag set.
* One-shot input is exactly one of text, file, or stdin, and the output
  is text or json. A file path keeps `--system`. A failed stdin read is
  an error, not a panic.
* Session offers list, resume, and rename, and no other session
  subcommand.
* The line editor keeps history, Ctrl+C clears the line, and a
  multi-line Windows paste is not submitted line by line.
* `configure` fails when stdin is not a terminal.
* `info --check` exits non-zero when the provider check fails.

### Phase 3 — test harnesses

1. `llm/llmtest`:
   * a `Script` of turns (text deltas, tool calls, usage, errors,
     `Retry-After`), replayed as an `llm.Provider`;
   * assertion helpers for requests (system prompt sections, tool list,
     message tail).
   * Do **not** import `llmprovider/llmtest` here. That package's `Run`
     and `Fake` exercise the SDK contract; gobble's `Script` exercises the
     facade. F4's adapter tests will sit between them.
2. `acpclient/acptest`:
   * `Pair(t, agent acp.Agent)`, which returns a connected client and a
     recorder of every JSON-RPC frame in both directions, in order;
   * golden-file comparison that writes the actual transcript to
     `t.ArtifactDir()` on mismatch.
3. A `synctest.Test` example in `internal/…`: a retry back-off of 2 s,
   4 s, then 8 s completes in virtual time. It proves the pattern for
   0005-PLAN's retry phase.
4. Live-test convention: a build tag `live` per provider (`live_anthropic`,
   `live_openai`, …), skipped without credentials, never run in default CI.

**Accept:**

* `acptest.Pair` round-trips `initialize` against a trivial stub agent.
* The golden helper writes an artifact on a deliberately wrong golden
  file, in a scratch test run.
* ~~The `synctest` example finishes in under 100 ms of wall time.~~ *(Withdrawn 2026-12-28 by
  [0095-MADR-wall-clock-free-tests.md](0095-MADR-wall-clock-free-tests.md) R22: the example's exact virtual-time
  assertions (waits of 2, 4 and 8 s, 14 s of virtual time) already prove the back-off runs on the bubble's clock, and a
  wall-clock bound could fail a loaded runner.)*

### Phase 4 — CI and release pipeline

Grounded in `go-core-lib` `v1.1.0` `selfupdate` and
`.github/workflows/publish-selfupdate-release.yml` at
`96b30961180671ab3697585951219001ecbb1c90`. That client selects **raw
binaries** named `ExactAssetName("gobble", platform)` =
`gobble-<goos>-<goarch>` with `.exe` on windows. It does not select
`.tar.gz` / `.zip` archives. The reusable workflow refuses any tag
that is not a strict `vMAJOR.MINOR.PATCH` (so `v1.0.0-rc.1` cannot
publish through it).

1. `.github/workflows/ci.yml`:
   * matrix ubuntu, macos, windows;
   * `actions/setup-go` with `go-version-file: go.mod`;
   * steps `make preflight`, `make race` (not on windows arm), and
     `make archtest`;
   * golden-transcript artifacts are uploaded on failure.
   * *(2026-10-04, 0007-MADR D8: see the amendment of that date for the CI hygiene this job also carries.)*
2. A **build** job on tags matching `v*` produces the staged set into
   an artifact. A **publish** job runs only on a strict stable tag and
   calls the reusable workflow. Record the pin in the workflow file:

   ```yaml
   uses: maccavelli/go-core-lib/.github/workflows/publish-selfupdate-release.yml@96b30961180671ab3697585951219001ecbb1c90 # go-core-lib v1.1.0
   with:
     artifact-name: gobble-release
     products-json: '["gobble"]'
     platforms-json: '[{"os":"darwin","arch":"amd64"},{"os":"darwin","arch":"arm64"},{"os":"linux","arch":"amd64"},{"os":"linux","arch":"arm64"},{"os":"windows","arch":"amd64"},{"os":"windows","arch":"arm64"}]'
     extra-assets-json: '["gobble.spdx.json"]'
   ```

   The staged artifact contains exactly:
   * `gobble-darwin-amd64`, `gobble-darwin-arm64`, `gobble-linux-amd64`,
     `gobble-linux-arm64`, `gobble-windows-amd64.exe`,
     `gobble-windows-arm64.exe`;
   * `SHA256SUMS` (the same parser the client uses;
     `selfupdate/testdata/manifest-parity/` is the fixture set);
   * `gobble.spdx.json` as the extra asset.
   Each binary is `CGO_ENABLED=0 -trimpath -tags netgo,osusergo` with
   the 0003-MADR ldflags. The reusable workflow attests and publishes;
   gobble does not call `softprops/action-gh-release` itself.
3. `make release-dry-run`: builds every target locally into `dist/`
   (git-ignored), writes `SHA256SUMS`, checks each name equals
   `ExactAssetName` (inline the name rule; do not import `go-core-lib`
   yet), and verifies the host-platform binary's `version --json`.
4. No dependabot configuration (fleet policy).

**Accept:**

* The CI run is green on all three operating systems on a pushed branch.
  Pushing needs the owner's ask in that turn; otherwise the evidence is
  `act` or a local `make preflight` on each available OS, and the gap is
  recorded here.
* `make release-dry-run` produces the six named binaries plus
  `SHA256SUMS`, and `SHA256SUMS` verifies with `shasum -a 256 -c`. A
  planted `gobble-linux-amd64.tar.gz` in a scratch `dist/` is **not**
  listed in `SHA256SUMS` and is not accepted by the verifier script.
* `make verify-build-metadata` fails on a scratch build without
  `-ldflags`, then passes on the real build.

*(2026-10-07: step 1 was written by 0002-PLAN Phase 8. Steps 2–4 are made executable in the entry "Phase 4 steps 2–4 made executable" of this date, by the owner's decisions of that date. Step 2's own build job and go-core-lib v1.1.0 pin are replaced by go-selfupdate-lib v1.9.0's build and publish workflows. Step 3, `make release-dry-run`, and its Accept line are struck: the build workflow's rehearsal on every push and pull request replaces them.)*

*(2026-10-20: a push or pull request whose changes are all in the docs set (`*.md` at the root, `docs/**/*.md`, `.claude/rules/*.md`, `.grok/rules/*.md` and `.opencode/rules.md`) no longer runs `ci.yml`, so it no longer rehearses; `.github/workflows/docs.yml` runs the records check and markdownlint for it instead. Any other push or pull request rehearses as before, and every `v*` tag runs the full CI ([0026-MADR-skip-full-ci-for-docs-only-pushes.md](0026-MADR-skip-full-ci-for-docs-only-pushes.md) D4). This note also covers the note of 2026-10-07 under Verification, "the CI rehearsal of every push", and the amendment "Phase 4 steps 2–4 made executable", "every push and pull request rehearses"; neither is rewritten.)*

### Phase 5 — documentation

1. Rewrite [architecture.md](../architecture.md) to list every package
   that now exists, its tier, and its one-line role, plus the
   import-boundary rules as they are enforced. No rationale.
2. Add `docs/guides/developing.md`: how to build, run gates, add a
   package (tier plus doc.go plus archtest rule), and run live tests.
3. Update `docs/README.md` "I want to…" rows for those two documents.

**Accept:** every package directory is named in architecture.md, checked
by a throwaway script run in the scratchpad that diffs `go list ./...`
against the document. The script is shown failing on a copy of the
document with one package deleted.

*(2026-10-07: made executable in the entry "Phase 5 made executable" of this date, which also carries the owner's two decisions of that date: the `apidiff` guard, and deleting `tools.go`.)*

## Verification

After Phase 5, from a clean clone:

```text
make preflight            # gofmt, golint, vet, staticcheck×3, golangci-lint, govulncheck, fix-check, archtest
go test ./...
go test -race ./...
make release-dry-run
./dist/gobble-$(go env GOOS)-$(go env GOARCH) version --json   # append .exe on windows
```

*(2026-10-07: `make release-dry-run` was struck with Phase 4 step 3. Its two lines are replaced by the CI rehearsal of every push, recorded under Phase 4 steps 2–4.)*

Capture exit status before any filter (global rule). Each gate added in
this plan (check-cgo-off, archtest, the stdout-purity test, the round-trip
test, verify-build-metadata, the architecture.md diff) must be recorded
here as having been seen failing on a planted defect. Record where the
defect was planted (scratch copy or scratch clone) and the failure text.

## Rollout and Rollback

* No users. Each phase is one commit after its pre-add checks pass.
* Rollback is `git revert` of the phase commit. Phases 1–3 depend on
  Phase 0. Phase 4 is independent of Phases 1–3.
* When this plan completes, 0002-PLAN's Phase 0 is satisfied, and
  0002-PLAN Phase 1 begins.

## Execution record

**Where execution stands (2026-10-04).** Phase D, Phase 0, and Phase 1
have run. Phase 0 is `925ef0abf83e475c33b3ffae14685617b035639e`
(`build: scaffold the gobble module (0004-PLAN phase 0)`). The same-day
commits `c4658ae2a64dd7787bbd1257865e4a760676701a`,
`9bc93114ad15fa8231ade96a9381c3e450f7d425`, and
`7ea8634daac4d1b73ef23a132cdd8aa65f5bffc3` keep ship builds CGO off and
`make race` CGO on. Phase 1 is
`661b14e768407264a38687e2db99201cae2a04a1`
(`build: add phase 1 package map and compile-only contracts (0004-PLAN)`).
Phases 2–5 have not run. There is no `cmd/gobble` process entry yet.
`git ls-remote origin refs/heads/main` on this date returned
`8e016ab53a5765b2c912fab338d873918b8eed36`. That tip's parent is
`917d03d9bbbbf09b47e356ad02558e389258f8a2`, whose parent is
`ddf7d97cfc21603224f583732820b1c95fb5a12d`. `ddf7d97` is an ancestor,
not the current origin tip.

**Phase D, 2026-10-02 — complete.** The owner approved this documentation
phase and then approved refreshing the records when sibling HEADs changed.
The phase updated the four 0004/0005 records, `README.md`, `docs/README.md`
and `docs/architecture.md`; it changed no Go source or sibling repository.
Source checks observed SDK commit `efd9c61` (F4-facing contracts unchanged
since `67fc56e`), go-core-lib tag `v1.3.1` at `351bd6a` and development
commit `bf7221a`, and go-tui-lib tag `v0.1.0` at `5c57806` with later
documentation-only commit `7907590`. A relative-link check resolved
94 links in the seven edited files. Its deliberate bad input
`[broken](missing.md)` failed with `broken relative link: missing.md`.
`git diff --check` passed. On that date gobble had no `go.mod`, so no Go test was run.
The documentation phase is committed with this record. On that date Phases 0–5
had not been approved.

**Phase D refresh, 2026-10-03 — complete.** The owner approved the
2026-10-03 amendment below ("Update docs. Proceed"). The refresh added the
source corrections of that date to 0004-MADR and 0005-MADR, and the
amendments to this PLAN and 0005-PLAN. It updated `README.md`'s Self-update
line, `docs/architecture.md`'s sibling row, `NOTICE`, and three status cells
in `docs/README.md`. It changed no Go source and no sibling repository.
Source checks: `git ls-remote` on `maccavelli/go-selfupdate-lib` peels
`v1.4.0` to `4d7b053`, `v1.4.1` to `58411f1` and `v1.5.0` to `6deaa52`.
The tag trees have no `buildinfo` or `selfupdate/cli` at `v1.3.1`, and have
both at `v1.4.0` and `v1.5.0`. `selfupdate/e2e_running_test.go` exists at
`v1.5.0`. A relative-link check, anchors included, resolved 95 links in the
seven edited Markdown files. On a scratch copy, a planted
`[broken](missing.md)` in `docs/README.md` failed with `broken relative
link: missing.md`. Over `README.md`, `NOTICE` and `docs/architecture.md`,
the go-core-lib scan found only the "formerly" and "the old path" mentions.
A stray mention planted in a copy of `README.md` failed it. markdownlint-cli2,
with its default configuration, reports the same 23 issues (22 MD013, one
MD040) at the same lines before and after. `git diff --check` passed.

**Phase 1, 2026-10-04 — complete.** The package map and compile-only contracts are in the tree. No command library is imported. `make preflight` exited 0. `go test ./internal/archtest` was green (`ok github.com/maccavelli/gobble-cli/internal/archtest`). On a deleted scratch copy, planting `internal/cli` importing `agent` failed archtest with `rule 6: github.com/maccavelli/gobble-cli/internal/cli imports github.com/maccavelli/gobble-cli/agent`. Planting `agent` importing `charm.land/lipgloss/v2` failed with `rule 1: github.com/maccavelli/gobble-cli/agent imports charm.land/lipgloss/v2` and the same edge under rule 5. `session.Entry` keeps unknown JSON members with `json:",embed"` because Go 1.27.1 ignores `json:",unknown"`. Replacing that tag with `json:"unknown"` failed `TestEntryUnknownFieldRoundTrip`: unknown fields not preserved, got `{"type":"message","id":"abc","unknown":null}`.

**Phase 2, steps 2–4, 2026-10-05 — complete (staged; the owner commits).** The owner approved running steps 2, 3 and 4, the preconditions of 0008-PLAN P4. They ran as expanded in the amendment of 2026-10-05, with the two owner decisions recorded there. The rest of Phase 2 has not run.

* **Files.**
  * `go.mod` and `go.sum`: `github.com/maccavelli/go-selfupdate-lib v1.7.0`, direct.
  * `internal/buildinfo`: `doc.go`, `buildinfo.go` and its test.
  * `internal/appdirs`:
    * `doc.go`, `dirs.go`, `base_unix.go` and `base_windows.go`;
    * from magic-cli-remote: `pathcheck.go`, `ensure_unix.go`, `ensure_windows.go`, `owneronly_unix.go` and `security_windows.go`;
    * tests: `dirs_test.go`, `owneronly_test.go`, `ensure_unix_test.go` and `security_windows_test.go`.
  * `internal/logging`: `doc.go`, `logging.go`, `redact.go`, `rolling.go` and their tests.
  * `internal/archtest/check.go` and `check_test.go`: the rule-8 exception and its three cases.
* **Gates.**
  * `make preflight` printed `preflight passed` on Windows and in WSL Ubuntu 24.04, on a copy of the tree.
  * `go test ./internal/...` passed on Windows. `go test -race ./internal/...` passed in WSL, which also ran the Unix-only symlink and mode-repair tests.
  * `golangci-lint` reported `0 issues.` for linux, darwin and windows.
  * The pre-add check was clean for all 25 files.
* **Negative tests**, each on a scratch copy, each failing as expected:
  * buildinfo with the `0.0.0-dev` normalisation dropped: `Version = "dev", want "0.0.0-dev"`.
  * the rule-8 exception widened to the whole module: `rule_8_buildinfo_may_not_import_selfupdate` failed.
  * appdirs with the per-role override ignored: `a_role_override_beats_GOBBLE_HOME` failed.
  * appdirs honouring XDG on Windows: `windows_ignores_XDG` failed.
  * redaction removed: `file leaks "sk-live-1"`, and the same for each of the five secrets in both sinks.
  * the stderr floor removed: `stderr shows below-warning records`.
  * rotation disabled: `backups = [], want 1`.
  * the first-free collision suffix (below) reinstated: the run kept backups `-1` to `-5` and lost the three newest.
* **What the plan predicted wrongly.**
  1. **Step 2 as written duplicated a shipped library.** go-selfupdate-lib `v1.7.0` has `buildinfo` with the release rule. Owner decision: wrap it, with a narrow rule-8 exception (0004-MADR amendment of 2026-10-05).
  2. **0157-MADR D6's collision rule loses the newest backup.** It says to append `-1`, `-2`, … "until the name is free". When rotations share one millisecond and pruning runs between them, the freed unsuffixed name is reused. The newest backup then sorts as the oldest and is pruned at once, which the negative test above reproduces. `backupName` numbers after the highest suffix already used for the timestamp instead. This is a finding for magic-cli-remote 0157, recorded here only: that repository is out of scope.
  3. **The copied magic-cli-remote tests skip on host state** ("the host created this file owner-only already", "this host cannot resolve the LA alias"). gobble keeps only the deterministic cases. The LA-alias case fails rather than skips, and it passed on this host.
  4. **gobble's lint set flagged the copied code.** `token.Close` was unchecked (errcheck), and a `for` loop could be an integer range (intrange). Both were changed in the copy, as its provenance comment says. gosec's G302 on `os.Chmod(dir, 0o700)` is a false positive for a directory, and is suppressed with that reason.

**Phase 3, 2026-10-05 — complete (staged; the owner commits).** It ran as expanded in the amendment of 2026-10-05, with the owner's placement of the `synctest` example.

* **Files.**
  * `llm/llmtest`: `doc.go`, `script.go`, `assert.go`, `live.go` and their tests.
  * `acpclient/acptest`: `doc.go`, `client.go`, `recorder.go`, `pair.go`, `pair_test.go` and `testdata/initialize.golden`.
  * `llm/provider/retry_example_test.go`.
* **Accept.**
  * `TestPairInitialize` round-trips `initialize` with a stub agent and matches the golden: one request, then one response, in RFC 8785 key order.
  * `TestGoldenWritesArtifact` shows a wrong golden failing and leaving the transcript as an artifact.
  * The `synctest` back-off records waits of 2 s, 4 s and 8 s, 14 s of virtual time, in under 0.01 s of wall time.
* **Gates.**
  * `make preflight` printed `preflight passed` on Windows and in WSL.
  * `go test -race ./...` passed in WSL, and the Phase 3 packages passed under `-race` on Windows.
  * `golangci-lint` reported `0 issues.` for linux, darwin and windows.
  * The pre-add check was clean for all 13 files.
* **Negative tests**, each on a scratch copy, each failing as expected:
  * events played in reverse: `turn 1 = []llm.Event{llm.Done{…}, llm.Usage{…}, llm.TextDelta{…}}`;
  * a recorder that drops the agent's frames: `frames = [{Dir:client→agent …}]`, against the expected request and response;
  * a back-off that ignores `Retry-After`: `waits = [2s], <nil>; want [5s] from Retry-After`;
  * a wrong golden, run with `-artifacts -outputdir`: `transcript differs from testdata\initialize.golden at line 2`, leaving `_artifacts/acpclient/acptest/TestPairInitialize/…/initialize.golden.got`.
* **What the plan predicted wrongly.**
  1. **Step 3's "`internal/…`" named no package.** The owner placed the example in `llm/provider`, where retry will live.
  2. **Golden updating cannot be a flag.** `acptest` is a stable non-test package, so it must not register flags. `ACPTEST_UPDATE=1` does the job.
  3. **`llm.ToolCallDone` is not comparable,** because it holds a `jsontext.Value`. Tests compare its fields.
  4. **The SDK frames each message as one line in a single `Write`, with request ids counting from 1 on each side.** That is what makes the transcript deterministic. The recorder still joins a line split across writes, which `TestRecorderJoinsSplitLines` covers.

## Amendments

**2026-09-30 — shared libraries as they exist.** 0004-MADR's amendment of
this date changes D10 and the toolchain half of D9. This PLAN:

* records the ACP `replace` as the Phase 0 choice;
* records the go-core-lib `v1.1.0` and go-llmprovider-sdk (no tag,
  `3d4aff5`) pins, and keeps both out of Phase 0 `go.mod`;
* adds `llm/provider` as a `doc.go` in Phase 1;
* shapes the `llm` contract as a facade over the probed SDK API;
* replaces Phase 4 archives + `softprops/action-gh-release` with
  `ExactAssetName` raw binaries and the go-core-lib reusable workflow;
* names `go-core-lib` (Apache-2.0) in `NOTICE`.

`gobble update` stays 0005-PLAN F10. Native token streaming stays an SDK
capability gobble consumes when it exists.

**2026-10-01 — Apache-2.0 licence, ahead of Phase 0.** The owner
directed Apache-2.0 for this repository, `go-llmprovider-sdk`, and
`go-core-lib`. 0003-MADR's licence paragraph is Apache-2.0.
`LICENSE` (fleet copy) and `NOTICE` are added in this change, so
Phase 0 step 8 is struck. `go-llmprovider-sdk` is licensed by that
repository's `0018-MADR-apache-2-license.md`; `NOTICE` names it.

**2026-10-01 — shared libraries measured in code (MADR second amendment of this date).** No new phases. Changes to existing phases:

* **Phase 0, step 3.**
  * The `replace` stays.
  * Add to the step: `acpserver` constructs `AgentSideConnection` with the default overflow policy; `acpclient` passes `WithNotificationOverflowPolicy(OverflowDropNewest)` and a drop handler.
* **Phase 0, step 4.** The pins to record change:
  * go-core-lib `v1.2.0` (`cfc95c883220b013c21705e1ebe3a268bdd63b56`) is the newest tag. F10 re-resolves to the newest `v1.x` and uses the same peeled SHA in `go.mod` and in the workflow `uses:`.
  * go-llmprovider-sdk: development pin `940fee0`. No gobble tag ships on a pseudo-version (MADR decision 1).
* **Phase 1, step 2.** The `llm` contract takes the wider shape from MADR decision 2:
  * the `ToolCallStart` and `ToolCallDelta` events, and `Done{StopReason}`;
  * `Usage` with cache read/write and `Estimated`;
  * image `Content`;
  * opaque `ProviderData`;
  * the four extra sentinels.

  The mapping comment in `llm/doc.go` also records:
  * the error-mapping order;
  * the `*RateLimitError` / `*IncompleteError` handling until S8;
  * the thinking-level map.
* **Phase 1, step 3.** In archtest rule 8, `_test.go` files may import `selfupdate/selfupdatetest`. The rule's table test proves that the exemption does not leak to non-test files: it is shown failing on a scratch file that imports it outside a test.
* **Phase 2, step 2.** `internal/buildinfo` follows MADR "`internal/buildinfo` follows go-core-lib's planned rule": `ReleaseBuild` only for `buildKind=release` plus a strict tag. The date stamp is the commit time (`SOURCE_DATE_EPOCH`), not the wall clock, so builds are reproducible.
* **Phase 2, step 6.** The exit-code table adds `10` for "update available" (`gobble update --check` only). Every other selfupdate error maps to `1`, except two:
  * contradictory update flags are `2` (usage);
  * a cancelled update is `4`, or `130` on SIGINT.
* **Phase 4.** Read the original steps with these additions.
  * **Precondition, recorded with evidence before the first tag** (an owner action, not this plan's): on `maccavelli/gobble-cli`, *(2026-10-20: not met before the first tags; met after them. See the entry "Phase 4's release precondition, met after the first tags" of that date.)*
    * "immutable releases" is enabled;
    * a tag ruleset restricts `v*` to the owner, with 2FA. *(2026-11-06: superseded by
      [0043-MADR](0043-MADR-protect-main-and-acpext-tags-without-bypass.md) D1. The ruleset is deleted; immutable releases are the protection
      for published `v*` tags.)*

    Without immutable releases the reusable workflow publishes, waits 120 s, fails, and leaves a mutable release that every client refuses (`ErrMutableRelease`).
  * **The calling job declares `permissions: {contents: write, id-token: write, attestations: write}`**, which the snippet in step 2 omitted.
  * **The SBOM generator is named, and pinned by version and checksum, in this PLAN before step 2 lands.** `gobble.spdx.json` is an extra asset. It is **not** in `SHA256SUMS`. Optionally it is attested with `actions/attest-sbom`.
  * **Tags.** The build job runs on strict `vX.Y.Z` tags only, with no release-candidate tags until go-core-lib `v1.3.0` channels are adopted by a later amendment. `make verify-build-metadata` asserts `buildKind=release` on tag builds, and is shown failing on a scratch build stamped `local`.
  * **`make release-dry-run` runs go-core-lib's `scripts/verify-selfupdate-release.sh`** fetched at the pinned SHA, instead of an inlined copy of the name rule. The planted-archive accept stays.
  * **Actions in gobble's own workflows are pinned by commit SHA**, as go-core-lib's are.
  * **Users verify releases** with `gh release verify` and `gh attestation verify`. `docs/guides/developing.md` (Phase 5) documents the commands.

**2026-10-02 — sibling-source refresh and shared TUI workspace.** Adds
documentation-only Phase D, available before Phase 0. The current evidence
is go-llmprovider-sdk `67fc56e` (no tag, with an uncommitted PLAN edit),
go-core-lib `v1.3.0` at `f97c681`, and go-tui-lib `v0.1.0` at `5c57806`.
Phase 0 still imports none of them. At its later Phase 4, resolve the
go-core-lib workflow to the then-selected tag's peeled commit; `v1.3.0`
currently supplies channels, while gobble's release workflow remains
stable-only. Phase 1's `llm` facade keeps `Estimated`, but its adapter later
prefers the SDK's now-decoded `Response.Usage`. F9 in 0005-PLAN selects a
corrected tested go-tui-lib tag for workspace use; Phase 1 does not import
it. The old version pins and pre-S8 statements above remain dated history.

**2026-10-02 — Phase D source-inventory deviation.** After Phase D approval,
go-core-lib had gained a `v1.3.1` tag (`351bd6a`) and development HEAD
`bf7221a` added `buildinfo`; the 2026-10-02 MADR inventory at `v1.3.0`
therefore no longer described the current sibling tree. The provider SDK's
`d4ca925` first changed only its `0015-PLAN`; later `efd9c61` added catalog
and wizard work without changing the F4-facing contract. The TUI library's
later `7907590` changed documentation only. The owner approved refreshing
the 0004/0005 records and continuing Phase D. Phase D step 1 now includes
those record corrections. No sibling repository or gobble source code is
changed by this phase.

**2026-10-03 — go-core-lib renamed go-selfupdate-lib; Phase D refresh
(approved 2026-10-03).** The owner asked, after go-core-lib's rename: "update docs".
The source corrections of this date in 0004-MADR and
[0005-MADR-v1-feature-scope.md](0005-MADR-v1-feature-scope.md) record the
rename and the released surface at `v1.5.0`. Phase D runs again for this
one sibling, with documentation only, and no sibling repository changes:

1. **Step 1, for go-selfupdate-lib.** `README.md`'s Self-update line and
   `docs/architecture.md`'s sibling row name go-selfupdate-lib, formerly
   go-core-lib, with its released surface at `v1.5.0`. `docs/README.md`'s
   status cells say "amended through 2026-10-03". `NOTICE` names
   `github.com/maccavelli/go-selfupdate-lib`.
2. **Later phases** read go-core-lib as go-selfupdate-lib, at the tag F10
   selects (`v1.5.0` or later). That covers Phase 0 step 4's
   "do not `require`", Phase 4's `uses:` line, and `NOTICE`. Later phases require `github.com/maccavelli/go-selfupdate-lib` at the tag F10 selects (`v1.5.0` or later), not `go-core-lib`.
3. **Step 3's checks,** as written: the tag, commit and exported packages
   against go-selfupdate-lib's source; every relative link in the changed
   files, with the planted bad link seen failing; `git diff --check`. In
   addition, `git grep go-core-lib` over `README.md`, `NOTICE` and
   `docs/architecture.md` shows only "formerly" mentions.

The execution record gains a dated Phase D entry. On 2026-10-03 this PLAN stayed
`in-progress`. Phase 0 and Phase 1 have since run; see Where execution stands.

**2026-10-04 — Phase 0 tool versions resolved.** `go` is `1.27.1`.
`go mod tidy` recorded these tool modules:

* `honnef.co/go/tools v0.8.1` — staticcheck 2026.2.1 (0.8.1). This is the
  magic-cli-remote pin (MADR 0170). Re-resolved on this date; the version
  is unchanged.
* `golang.org/x/vuln v1.8.0` — govulncheck@v1.8.0.
* `golang.org/x/exp v0.0.0-20260908205506-85c1c2202aba` — `cmd/apidiff`.
* `golang.org/x/lint v0.0.0-20241112194109-818c5a804067` — golint.

The ACP require is `github.com/coder/acp-go-sdk v0.13.5`, replaced by
`github.com/maccavelli/acp-go-sdk v0.13.6-mcr.1`. The replace is not
relative. `go-llmprovider-sdk`, `go-core-lib`, and `go-selfupdate-lib`
are not required. Root `tools.go` blank-imports the ACP module so
`go mod tidy` keeps that requirement; it is not a package from the
package map, and it adds no package directory.
*(2026-10-07: `tools.go` is deleted by Phase 5. `acpserver` and `acpclient` import the SDK, which keeps the requirement.)*

`make check-cgo-off` failed on an uncommitted scratch file
`scratch_cgo_phase0.go` whose third line was `import "C"`:

```text
check-cgo-off: cgo import "C" is not allowed:
./scratch_cgo_phase0.go:3:import "C"
mingw32-make: *** [makefile:159: check-cgo-off] Error 1
```

The scratch file was deleted. On the restored tree, `make check-cgo-off`
exited 0.

**2026-10-04 — ship builds stay CGO off; `make race` stays CGO on.**
The owner approved this the same day. The shell on the build machine
keeps `CGO_ENABLED=1` for local race testing. That ambient value must
not turn cgo on for shipped builds, and a Makefile override must not
force it off for `make race`.

`CGO_ENABLED ?= 0` does not override a value already in the
environment. At `925ef0ab`, exact `make preflight` exited 2:
`check-cgo-off` refused on `CGO_ENABLED=1` before it looked for
`import "C"`. A file-level `override` plus `export` then made
preflight exit 0, and it also forced the race recipe off. The race
detector needs cgo.

`9bc93114` limits the override to `build`, `install`, and
`check-cgo-off`. It is not exported. `race` runs
`CGO_ENABLED=1 go test -race ./...`. `staticcheck` already passes
`CGO_ENABLED=0` on its tool build and on each GOOS run. Other targets
leave the ambient value alone. The phase 0 wording above is unchanged:
shipped binaries stay pure Go, and `check-cgo-off` still fails on
`import "C"`.

With `CGO_ENABLED=1` in the environment, `make -n build` prints
`CGO_ENABLED=0 go build ./...` and `make -n race` prints
`CGO_ENABLED=1 go test -race ./...`. `make preflight` exited 0.
`make check-cgo-off` exited 0. `make race` exited 0
(`? github.com/maccavelli/gobble-cli [no test files]`). A scratch file
`cgoscratch_test.go`, whose third line was `import "C"`, failed
`make check-cgo-off`:

```text
check-cgo-off: cgo import "C" is not allowed:
./cgoscratch_test.go:3:import "C"
mingw32-make: *** [makefile:162: check-cgo-off] Error 1
```

mingw32-make exited 2. The scratch file was deleted and was not
committed.

**2026-10-04 — Phase 2 terminal scope accepted from 0006.** The owner
accepted a wider terminal scope than the narrow proposal recorded in
`5353bdb897040723c63af69b24fe1ded3d1a743b`. This plan was already
`in-progress`. It is not completed. Phase 2 steps 5 and 7–13, the
out-of-phase list under Phase 2, and the Phase 2 accept checks are the
change. Step 5's `completion` bullet now names bash, zsh, fish, and
powershell only. It previously said only `` `completion` (Kong) ``.
Steps 1–4 and 6 are unchanged. Still out of Phase 2: bare session
(goose-as-default-session), the skills command, a second parser (clap,
Cobra, or fang), term aliases, man pages, hidden commands, Sigstore
update, a path-root override, date log folders and 14-day cleanup,
product commands (real acp, serve, roam, mcp, gateway, schedule,
recipe, review, local-models, plugin), and a slash registry, which is
not a Phase 2 command. Config implementation stays unspecified. The
config surface is undecided and will be either a native Kong facility
or a surface we write. The CLI library in Phase 2 remains Kong.
Go 1.27.1. TUI stays go-tui-lib. Self-update stays go-selfupdate-lib.
The Goal section is unchanged.

**2026-10-04 — repository scaffold (0007-MADR D8).** [0007-MADR-repository-scaffolding-to-fleet-standard.md](0007-MADR-repository-scaffolding-to-fleet-standard.md) brought the repository up to the fleet scaffold. This PLAN changes as follows:

* **Scope.** `.editorconfig` is struck. No fleet repository has one; gofmt, `.gitattributes` and markdownlint cover its job.
* **Phase 0 step 7.** The linter set is mcplib's full set: the 18 listed plus `unused` and `whitespace`, with the `gofmt` and `goimports` formatters. 0007-PLAN P5 added them.
* **Phase 4, CI hygiene,** in addition to the steps above:
  * the workflow declares `permissions: contents: read` at the top level; the publish job keeps its own wider block;
  * `concurrency: { group: ci-${{ github.ref }}, cancel-in-progress: true }`;
  * `actions/checkout` runs with `persist-credentials: false`;
  * on Linux, golangci-lint is installed at `v2.14.0`, and `go mod tidy -diff` runs;
  * on Linux, shellcheck `v0.11.0` is downloaded with its SHA-256 checked, and runs over `scripts/*.sh`;
  * on Linux, actionlint `v1.7.12` runs over `.github/workflows/`.

  `make preflight` already runs markdownlint and the records check, so Phase 4 adds no separate step for them.
* **Phase 4, Makefile.** `make preflight` runs on Linux and macOS since 0007-PLAN P2, which this phase's CI depends on.

**2026-10-04 — Phase 2 split with 0008-PLAN (0008-MADR D14, D16).**
[0008-PLAN-native-cli-mode.md](0008-PLAN-native-cli-mode.md) executes Phase 2 steps 1, 5 (the root and the `version`, `completion`, `config path`, `acp`-stub and default commands), 6, 7, 8, 9 and 11. Steps 2, 3 and 4 run here first, because they are 0008-PLAN P4's preconditions. Steps 10, 12 and 13 run here after 0008-PLAN P4 has created the root.

Changes to the steps as written:

* **Step 1.** `cmd/gobble/main.go` calls `cli.Main(context.Background(), …)`. `cli.Main` owns signal handling: `signal.Notify` with the per-OS list (Interrupt, SIGTERM and SIGHUP on Unix; Interrupt only on Windows), and `context.WithCancelCause` with a typed cause, so the exit code can be 128 plus the signal (0008-MADR D2, D10). SIGTERM is not registered on Windows, which never delivers it.
* **Step 4.** The rolling file sink is written from magic-cli-remote 0157-MADR's design: 10 MiB per file, 5 backups, 28 days. That record has no code to copy (0008-MADR F17).
* **Step 5.** The one-shot and session commands are one default command, `chat`, with Pi's mode resolution and `-p/--print` (0008-MADR D1). Kong is used with `kong.Name`, `kong.Writers` and an `Exit` that panics a sentinel. `kong.Parse` and `FatalIfErrorf` are never called (0008-MADR D14).
* **Step 6.** The exit table adds 128 plus the signal: 130, 129 and 143 (0008-MADR D10).
* **Step 11.** The editor is `golang.org/x/term` behind gobble's adapter (0008-MADR D6).
* **Phase 4.** `make verify-build-metadata` is implemented by 0008-PLAN P4, because creating `cmd/gobble/main.go` trips the Phase 0 placeholder (`Makefile`, `verify-build-metadata`). Phase 4 keeps the CI wiring.
* **Phase 0 step 7.** The lint set gains 0008-MADR D18's rules (sloglint, depguard, forbidigo, modernize, intrange, copyloopvar, usestdlibvars, perfsprint, usetesting, noctx, contextcheck, fatcontext).
* **archtest rule 9.** Only `internal/cli/...` may import Kong. Added by 0008-PLAN P1.

**2026-10-05 — Phase 2 steps 2, 3 and 4 made executable (owner's decisions of 2026-10-05).**
Steps 2–4 as written name their sources but not their files, APIs or checks. They are expanded here before execution, with two decisions the owner made on 2026-10-05. The steps above are kept as written; where this text differs, this text is the step to follow.

* **Step 2, `internal/buildinfo` — changed by the owner.** ~~`-X` variables `version`, `commit`, `date`, `buildKind`~~ is withdrawn. go-selfupdate-lib `v1.7.0` (`e825cda`) ships `buildinfo`: a standard-library-only package with the release rule 0004-MADR describes, `debug.ReadBuildInfo` revision, time and dirty flag, and `LDFlags`. `selfupdate/cli` decides release-or-local from it. Two stamp sets would be two answers to one question, so gobble wraps that package and has no stamps of its own.
  * `go get github.com/maccavelli/go-selfupdate-lib@v1.7.0`. The new direct requirement is that module alone. Its own requirements (`x/mod v0.40.0`, `x/sys v0.47.0`, `x/term v0.43.0`) are older than gobble's, so no version moves.
  * `internal/buildinfo/buildinfo.go` imports `github.com/maccavelli/go-selfupdate-lib/buildinfo` and the standard library only. It defines `type Info struct{ Version, Commit, Date, Go, OS, Arch string; Modified, Release bool; Lib lib.Info }`, `func Identity() Info` (computed once with `sync.OnceValue`) and `func (Info) UserAgent() string`.
  * ~~**`Version`** is 0008-MADR D19 item 1's form. It is `lib.Info.Current()` without a leading `v` when that is a SemVer 2.0 version.~~
    *(Deviation 2026-10-05, found in 0008-PLAN P4, owner's decision: fix now. Since Go 1.24 an unstamped `go build` records a VCS pseudo-version as the module version. Running P4's binary reported `0.0.0-20261005150633-55f35bac850a+dirty`, which parses as SemVer and so was kept, against D19 item 1 and 0008-PLAN A15. After a tag, a pseudo-version such as `1.2.4-0.…` would match a `1.2.4` pin on magic-cli-remote's major.minor.patch comparison (0009-REPORT M7).)*
    **`Version`** is `lib.Info.Current()` without a leading `v` only when that is a clean SemVer tag, with no `+` build metadata and not a Go pseudo-version (`…yyyymmddhhmmss-<12 hex>`). Otherwise it is `0.0.0-dev`, plus `+<first 12 characters of vcs.revision>` when the revision is known, plus `.dirty` when the tree was modified. It is never `(devel)` or `dev`.
  * **`Commit`** is `vcs.revision`. **`Date`** is `vcs.time`, the commit time, so builds stay reproducible (the 2026-10-01 amendment). **`Release`** is `lib.Kind == lib.KindRelease`. That rule accepts the prerelease form `vX.Y.Z-name.N` of go-selfupdate-lib's 0005-MADR, which supersedes 0004-MADR's "strict `vX.Y.Z`".
  * **`UserAgent`** returns `gobble/<Version> (<GOOS>; <GOARCH>) go/<runtime.Version() without "go">` (0003-MADR).
  * Tests: a table test of the pure `fromLib(lib.Info, goos, goarch, gover string) Info` covers a release stamp, a prerelease, a `go install …@vX` module version, an unparseable stamp, `(devel)` with and without a revision, and a dirty tree. Two more tests check the User-Agent format and that `Identity()` under `go test` is parseable SemVer.
  * **Archtest rule 8** gains one exception: `internal/buildinfo` may import exactly `github.com/maccavelli/go-selfupdate-lib/buildinfo`. There are three new table cases: that edge is allowed; `internal/buildinfo` importing `…/selfupdate` is a violation; `agent` importing the lib's `buildinfo` is a violation.
  * Negative tests on scratch copies: dropping the `0.0.0-dev` normalisation fails the table, and widening the exception to the whole module fails the `…/selfupdate` case.
* **Step 3, `internal/appdirs`.**
  * **Resolution**, in `dirs.go`: `type Dirs struct{ Config, Data, State, Cache string }`, `type Diagnostic struct{ Code, Message string }`, `type Base struct{ Home, AppData, LocalAppData string }`, the pure `func Resolve(env func(string) string, goos string, base Base) (Dirs, []Diagnostic, error)`, and `func System() (Dirs, []Diagnostic, error)`. `System` reads the process environment, `os.UserHomeDir` and, on Windows, the RoamingAppData and LocalAppData Known Folders (`base_unix.go`, `base_windows.go`).
  * **Precedence per role**, highest first:
    1. `GOBBLE_CONFIG_DIR`, `GOBBLE_DATA_DIR`, `GOBBLE_STATE_DIR` or `GOBBLE_CACHE_DIR`;
    2. `GOBBLE_HOME`, which makes all four roles that one directory (0003-MADR: it "collapses all four roles into one directory");
    3. the 0003-MADR platform table. On Unix and macOS this is `$XDG_<ROLE>_HOME/gobble`, defaulting to `~/.config`, `~/.local/share`, `~/.local/state` and `~/.cache`. On Windows it is `%APPDATA%\gobble` for config and `%LOCALAPPDATA%\gobble\data`, `\state` and `\cache` for the others; `XDG_*` is ignored there.

    A relative `GOBBLE_*` value is an error, because an explicit setting that cannot work must not be ignored. A relative `XDG_*` value is ignored with a diagnostic, as the XDG specification requires.
  * **Owner-only directories and files**, copied from magic-cli-remote `internal/appdirs` at `9778cbc1` (Apache-2.0, provenance comment in each file), as 0008-MADR D15 directs: `EnsurePrivateDir` and `FileIsOwnerOnly`, in `ensure_unix.go`, `ensure_windows.go`, `security_windows.go`, `owneronly_unix.go` and `pathcheck.go`. On Windows the private DACL grants only the owner and SYSTEM. The daemon-only parts are left out: runtime directories, socket paths, `ValidateRuntimeDir`, `foreignTrustees` and the operator messages.
  * Tests:
    * the role table for `linux`, `darwin` and `windows`, with a fake `$HOME`, `$XDG_*`, `%APPDATA%` and `%LOCALAPPDATA%` (Accept);
    * each per-role override over `GOBBLE_HOME`;
    * a relative override is an error, and a relative `XDG_*` value gives a diagnostic;
    * the copied owner-only tests, without the source's conditional skips (0008-PLAN C5).
  * Negative tests on scratch copies: ignoring the per-role override fails the table, and honouring `XDG_*` on Windows fails the table.
* **Step 4, `internal/logging`.**
  * **`logging.go`.** `type Options struct{ Level slog.Level; File string; Stderr, Warn io.Writer }` and `func Open(opts Options) (*slog.Logger, io.Closer, error)` (0157-MADR D13's closable opener). It never calls `slog.SetDefault` (0008-MADR D18, `no-global`).
  * **Handlers**, joined with `slog.NewMultiHandler`, or `slog.DiscardHandler` when there are none:
    * when `File` is set, a JSON handler at `Level` on the rolling sink;
    * when `Stderr` is set, a text handler at **`max(Level, slog.LevelWarn)`** (owner's decision, 2026-10-05). The terminal shows warnings and errors only, and `--log-level debug` adds detail to the file alone. `gobble acp` passes a nil `Stderr`, so nothing is logged on stderr in ACP mode. *(2026-10-20, [0024-MADR-cli-mode-polish.md](0024-MADR-cli-mode-polish.md) D6, the owner's choice: when stderr is a terminal, the handler at the same level writes each record as gobble's own `Warning:` or `Error:` diagnostic, its attributes in parentheses, wrapped to the width, a path under home with `~`, redacted as before; slog's text stays for a stderr that is not a terminal.)*
  * **`rolling.go`** is written from magic-cli-remote 0157-MADR D6 and D7. It has no dependency and no code copied (0008-MADR D14, F17).
    * The file is `File`, at mode 0600, inside a directory converged with `appdirs.EnsurePrivateDir`.
    * Limits: 10 MiB per file, 5 backups, 28 days. There is no compression, because 0008-MADR D14 names none; the bound is about 60 MiB.
    * The size is checked before each write, and the file rotates first if the write would exceed the cap. On open, a file already at the cap rotates. A single record larger than the cap goes to a fresh file.
    * Backups are named `<base>-<UTC 2006-01-02T15-04-05.000>.log`. A `-1`, `-2`, … suffix avoids a collision, because `os.Rename` silently replaces an existing file on Windows (0157 F16).
    * Pruning by count and by age runs after each rotation. One mutex serialises writes and rotation.
    * Rotation never drops a line: on a rotation or pruning failure the sink keeps appending to the current file and reports the failure once to `Warn`.
  * **`redact.go`.** A `ReplaceAttr` used by both handlers. It replaces with `[REDACTED]` the value of any key whose lower-case form ends in `key`, `token`, `secret` or `password`, or equals `authorization`. `password` is added to the step's list, to cover the organisation's secret-name suffixes (`_SECRET`, `_TOKEN`, `_PASSWORD`, `_KEY`).
  * Tests:
    * the file receives Info as JSON;
    * stderr receives Warn but not Info at `Level` Info, and Debug reaches the file only;
    * a nil `Stderr` writes nothing;
    * redaction in both handlers, nested groups included;
    * rotation at a small injected cap, the backup count, pruning by age through names, the collision suffix, the oversized record, rotation on open, and a failing rename that keeps appending and warns once;
    * the active file is owner-only (`appdirs.FileIsOwnerOnly`).
  * Negative tests on scratch copies: redaction removed, the stderr floor removed, and rotation disabled each fail a test.
* **Verification for steps 2–4.** `go test ./internal/...` and `golangci-lint run ./...` for linux, darwin and windows. `make preflight` on Windows and in WSL. `make check-records` and `make markdownlint`. Every negative test above is seen to fail on a scratch copy. The agent stages; the owner commits (0008-PLAN Stability rule).

**2026-10-05 — Phase 3 made executable (owner's decision of 2026-10-05).**
Phase 3's steps name their packages but not their APIs or checks. They are expanded here before execution. The steps above are kept as written; where this text differs, this text is the step to follow.

* **Step 1, `llm/llmtest`** (stable), standard library and `llm` only. go-llmprovider-sdk is never imported (step 1).
  * `script.go`:
    * `type Turn struct{ Events []llm.Event; Err error }` is one scripted answer to a `Stream` call.
    * `NewScript(turns ...Turn) *Script` returns a `Script` that implements `llm.Provider`, with `ID()` = `"llmtest"`. Its `Capabilities` are set by `WithCapabilities`.
    * `Stream` records a copy of the request, takes the next turn, and yields its events in order. It stops with `ctx.Err()` once the context is done, and ends with the turn's `Err` when it has one. With no turn left it yields `ErrExhausted`.
    * `Requests()` returns what was asked, and `Remaining()` returns the turns not yet used.
    * Builders: `Text(s)` (a delta, `Usage`, `Done{end_turn}`), `ToolCall(id, name, args)` (start, done, `Done{tool_use}`), and `RateLimited(retryAfter)` (an `*llm.APIError{Status: 429}` wrapping `llm.ErrRateLimited`).
  * `assert.go`:
    * `AssertSystem(t, req, sections...)`: every section appears in the system messages;
    * `AssertTools(t, req, names...)`: the `name`s in `req.Tools`, in order;
    * `AssertTail(t, req, roles...)`: the roles of the last messages.

    Each reports through `t.Errorf` with what it found.
  * `live.go`: `LiveCredential(t, env)` returns the credential, or skips the test when the variable is unset.
* **Step 2, `acpclient/acptest`** (stable). Rule 2 allows its import of the ACP SDK, because it is under `acpclient`.
  * `pair.go`:
    * `Pair(t, agent) (*acp.ClientSideConnection, *Recorder)` uses the default client.
    * `Connect(t, agent, client) *Conn`, where `Conn` holds `Client`, `Agent` and `Recorder`, lets a test pass its own `acp.Client` and wire the agent to its `AgentSideConnection`.
    * Both run over two `io.Pipe`s and close them with `t.Cleanup`.
  * `client.go`: the default `*Client`:
    * it records `session/update` notifications (`Updates()`);
    * it answers permission requests with the cancelled outcome;
    * it answers file-system and terminal requests with JSON-RPC "method not found" (-32601).
  * `recorder.go`:
    * `Recorder` taps both pipe writers and records every frame in write order, as `Frame{Dir, Raw}`. Lines split across writes are joined.
    * `Transcript()` is one line per frame, `client→agent ` or `agent→client ` followed by the RFC 8785 canonical JSON (`jsontext.Value.Canonicalize`), so key order cannot change a golden.
    * `Golden(t, path)` compares the transcript with `path`. On a mismatch it writes the actual transcript to `t.ArtifactDir()` and names that file in the failure. `ACPTEST_UPDATE=1` rewrites the golden instead. It is an environment variable rather than a flag, because a stable non-test package must not register flags.
* **Step 3, the `synctest` example — placed by the owner.** "`internal/…`" names no package. Retry belongs to `llm/provider`, which wraps `llmprovider.WithRetry` with a 2 s base (0004-MADR), so the example is the test-only `llm/provider/retry_example_test.go`. It runs a back-off loop of 2 s, 4 s and 8 s against an `llmtest.Script` that answers 429 three times and then text, under `synctest.Test`. It asserts the virtual delays and ~~a wall time under 100 ms~~ *(Withdrawn 2026-12-28, as above: [0095-MADR-wall-clock-free-tests.md](0095-MADR-wall-clock-free-tests.md) R22.)*. It adds no package and changes nothing in the package map.
* **Step 4, the live-test convention**, written in `llmtest`'s package comment:
  * build tag `live_<provider>` (`live_anthropic`, `live_openai`, …);
  * the credential comes from that provider's usual variable through `LiveCredential`;
  * default CI never passes a `live_` tag.
* **Accept, as checks:**
  * `TestPairInitialize`: `Pair` round-trips `initialize` with a stub agent and matches `testdata/initialize.golden`.
  * `TestGoldenWritesArtifact`: a deliberately wrong golden, through a `testing.TB` wrapper, fails and leaves the artifact file. The same failure is also run once on a scratch copy, as a negative test.
  * ~~The `synctest` example passes in under 100 ms of wall time.~~ *(Withdrawn 2026-12-28, as above:
    [0095-MADR-wall-clock-free-tests.md](0095-MADR-wall-clock-free-tests.md) R22.)*
* **Verification.**
  * `go test` for these packages;
  * `golangci-lint` for linux, darwin and windows;
  * `make preflight` on Windows and in WSL;
  * negative tests on scratch copies: a reordered event script, a recorder that drops a direction, and a back-off that ignores `Retry-After`.

  The agent stages; the owner commits.

**2026-10-06 — fleet library pins refreshed (owner's decisions of 2026-10-06).** The owner asked for go-llmprovider-sdk, go-selfupdate-lib and go-tui-lib to be pinned to their current releases. A pin is an execution fact, not an architectural choice (0002-PLAN Scope), so this PLAN records the refresh. The entries of the phases that first pinned them (0002-PLAN Phase 3, this plan's Phase 2) stay as they were.

Measured on 2026-10-06, from the module proxy's `@latest` and GitHub's compare API:

| Module | Pinned | Current | Between them |
| :--- | :--- | :--- | :--- |
| `github.com/maccavelli/go-llmprovider-sdk` | `v1.1.1` | `v1.2.1` (`64b82d5`) | six commits. The only source change is `llmprovider/providers/huggingface`, which omits tools for `ToolChoiceNone`. The rest is Gemini live tests and records. |
| `github.com/maccavelli/go-selfupdate-lib` | `v1.7.0` | `v1.9.0` (`39b1294`) | sixteen commits: archive unpacking (`selfupdate/archive`), macOS signing (`codesign`), and a release build and staging tool. All are additions; gobble's `buildinfo`, `selfupdate` and `selfupdatetest` imports are unchanged in use. |
| `github.com/maccavelli/go-tui-lib` | none in `go.mod` | `v0.5.0` (`d8b7ff7`) | twenty-nine commits: `termcap`, `termsvc`, `when`, and the `command` registry with its Kong-semantics validation. Nothing in gobble imports it before 0005-PLAN F9, so it gets no `go.mod` line. |

On a scratch copy of the tree:
* `go get` of the two current tags, then `go mod tidy`, changed exactly two `go.mod` lines, and added and removed no module.
* `go build ./...`, `go vet ./...` and `go test ./...` passed.

The owner decided:
1. **The bump runs as its own staged change,** after 0002-PLAN Phase 6 Part B.
2. **This PLAN records it, and 0004-MADR gets a dated note on go-tui-lib.** There is no new pair.
3. **The overlap of go-tui-lib `v0.5.0`'s `command` and `termcap` with gobble's `command` package and `internal/cli/term` goes to its own proposed MADR,** written next. That MADR is investigation and a decision only, with no code until a PLAN is approved.

**Files:** `go.mod`, `go.sum`, this PLAN, `docs/decisions/0004-MADR-go-module-architecture.md`, and `docs/README.md` (the 0004-PLAN row).

**Steps:**
1. Run `go get github.com/maccavelli/go-llmprovider-sdk@v1.2.1 github.com/maccavelli/go-selfupdate-lib@v1.9.0`, then `go mod tidy`. Expect the same two-line `go.mod` diff as the scratch copy.
2. Write the dated 0004-MADR note in "TUI library": go-tui-lib's current tag is `v0.5.0`, and the overlap is referred to the coming MADR.
3. Verify, then append this entry's execution record.

**Verification:**
* `go list -m` prints `v1.2.1` and `v1.9.0`;
* `go test ./...`;
* `golangci-lint` for linux, darwin and windows;
* `make preflight` on Windows and in WSL, and WSL `go test -race ./...`;
* the identifier and hidden-character scans.

**Negative test:** on a scratch copy, `go.mod` is bumped by hand with `go.sum` left as it was. `make preflight` must fail, which shows the tidy gate catches a half-done bump.

The agent stages; the owner commits.

**Pin refresh, 2026-10-06 — complete (staged; the owner commits).** It ran as the entry above wrote it.

* **Files.** `go.mod`, `go.sum`, this PLAN, 0004-MADR's "TUI library" note, and `docs/README.md`.
* **Pins.** `go list -m` prints `github.com/maccavelli/go-llmprovider-sdk v1.2.1` and `github.com/maccavelli/go-selfupdate-lib v1.9.0`. `go.mod` changed by those two lines only, the same diff as the scratch copy; `go.sum` replaced each module's two hash lines, its module and its `go.mod` hash, and nothing else.
* **Gates.**
  * `make preflight` printed `preflight passed` on Windows and in WSL. WSL `go test -race ./...` exited 0.
  * Windows `go test ./...` showed no `FAIL`.
  * `golangci-lint` printed `0 issues.` for linux, darwin and windows.
* **Negative test.** On a scratch copy, the bumped `go.mod` with `HEAD`'s `go.sum`. `make preflight` exited 2 with `go.mod/go.sum not tidy - commit the result of 'make tidy'`.
* **What the entry predicted wrongly.** Nothing. No Go file changed, so the pre-add check had nothing to check.

**2026-10-07 — Phase 4 step 1 written by 0002-PLAN Phase 8 (owner's decision of 2026-10-07).** [0002-PLAN-cli-acp-headless-mcp-v1.md](0002-PLAN-cli-acp-headless-mcp-v1.md) Phase 8 step 2 is "`go test` on the three OS in CI", and this phase owns `ci.yml`. The owner decided that 0002-PLAN Phase 8 writes step 1's `ci.yml`, with this plan's 0007 hygiene. Steps 2–4, the release build and publish jobs, `make release-dry-run` and the Dependabot rule, stay here.

Step 1 as written, and as built:
* the matrix is `ubuntu-24.04`, `macos-15` and `windows-2025`, with `actions/setup-go` and `go-version-file: go.mod`, the actions pinned by SHA as the fleet pins them;
* **`make race` runs on Linux and macOS only,** not "not on windows arm". No fleet CI runs the race detector on a Windows runner; go-selfupdate-lib's `ci.yml` says "The race detector needs cgo, which the Linux and macOS runners have";
* **`go test ./...` is added on every OS.** `make preflight` runs no tests besides archtest, so Windows would otherwise run none. It runs with `-artifacts -outputdir`, and the failing golden transcripts `acptest` writes to `t.ArtifactDir()` are uploaded on failure;
* `make preflight` and `make archtest` run on every OS. The Makefile's `PYTHON ?= python3` lets the Windows leg pass `PYTHON=python`;
* the 0007 hygiene: `permissions: contents: read`, `concurrency`, `persist-credentials: false`, golangci-lint `v2.14.0`, `go mod tidy -diff`, and shellcheck `v0.11.0` and actionlint `v1.7.12` on Linux.

The Accept line "The CI run is green on all three operating systems on a pushed branch" is recorded in 0002-PLAN's Phase 8 entry.

*(2026-10-07: that line holds. Run `37650274632`, on `main` at `e159a44`, succeeded on all three runners; 0002-PLAN's Phase 8 close-out has the detail. Steps 2–4 are still not started.)*

**2026-10-07 — Phase 4 steps 2–4 made executable (owner's decisions: go-selfupdate-lib v1.9.0's two release workflows, a `version --identity` line, GitHub's dependency-graph SBOM, and the rehearsal in place of `make release-dry-run`).**

Steps 2–4 were written for go-core-lib v1.1.0's single publish workflow (`96b30961…`), with gobble building and staging the binaries itself. The amendment of 2026-10-05 renamed the library to go-selfupdate-lib, and `go.mod` pins `v1.9.0`.

The facts:
* **go-selfupdate-lib `v1.9.0`** (tag commit `39b12945fad311174252038745f5a88f71c4c66c`, from `git ls-remote … 'refs/tags/v1.9.0^{}'`) ships two reusable workflows. They are described in its `docs/guides/building-releases.md` at that tag.
* **`build-selfupdate-release.yml`** works from a release spec, `selfupdate-release.json`.
  * It builds every product for every platform on one `ubuntu-24.04` runner. The recipe is fixed:
    * `CGO_ENABLED=0`, `-trimpath`, `-buildvcs=true` and `-ldflags "-s -w -X …/buildinfo.version=<tag> -X …/buildinfo.kind=release"`;
    * `GOTOOLCHAIN=local` and no Go cache;
    * nothing else settable but build tags.
  * It checks each binary's build information, writes `SHA256SUMS` over the binaries, copies the extras, and runs the publish workflow's verifier on the set.
  * It runs each product's `identity_args` on its platform's own runner. The program's first line must be `<stamp> (<kind>)`, optionally followed by the commit.
  * Off a tag it rehearses, stamped `rehearsal-<commit> (local)`. Its outputs are the publish workflow's inputs.
  * It needs `contents: read`. An extra with no `path` comes from an artifact of the same run, named by `extras-artifact-name`.
* **`publish-selfupdate-release.yml`** takes `artifact-name`, `products-json`, `platforms-json`, `extra-assets-json` and `prerelease-channels-json`. It needs `contents: write`, `id-token: write` and `attestations: write`, and attests what it uploads.
* **The library's `buildinfo.Info.String()`** is `<Current> (<kind>)`, then the first 12 characters of the revision, and `-dirty` when modified. gobble's `internal/buildinfo.Info.Lib` holds that `Info`.
  * `gobble version` prints `gobble <version>` first, with the `v` removed (0008-MADR D19 item 1), so it cannot be the identity command.
* **The SBOM.**
  * `gh api repos/maccavelli/gobble-cli/dependency-graph/sbom` returned 404 until the owner turned the repository's dependency graph on, on 2026-10-07.
  * It then returned an SPDX-2.3 document (`dataLicense` CC0-1.0, creator `GitHub.com-Dependency-Graph`) of 28 packages, gobble's direct modules among them at the pinned versions: go-sdk 1.8.0, the acp-go-sdk fork 0.13.6-mcr.2, go-llmprovider-sdk 1.2.1, go-selfupdate-lib 1.9.0 and Kong 1.16.1.
  * The endpoint describes the default branch.
* **0005-MADR selects stable tags only for `gobble update`** (0005-MADR line 680). The spec therefore lists no prerelease channel.
* **0004-MADR's supply-chain note** has the SBOM as an extra asset outside `SHA256SUMS` (`0004-MADR:796-800`). v1.9.0's stage step writes `SHA256SUMS` over the binaries and copies extras beside it.

The owner decided five questions on 2026-10-07:
1. **Both library workflows.** `ci.yml` gains a `build` job calling `build-selfupdate-release.yml` and a `release` job calling `publish-selfupdate-release.yml`, both pinned to `39b12945fad311174252038745f5a88f71c4c66c # v1.9.0`.
   * `release` runs only when the build is not a rehearsal.
   * The spec lives in `internal/cli`, where 0005-PLAN F10's updater will embed it.
2. **`gobble version --identity`** prints only the library's `Identity()` line. The spec's `identity_args` is `["version", "--identity"]`. `gobble version` and `--json` are unchanged.
3. **The SBOM is GitHub's dependency-graph SPDX document.** A `sbom` job writes it as `gobble.spdx.json` and uploads it as the extras artifact.
4. **The rehearsal replaces `make release-dry-run`.** Step 3 and its Accept line are struck.
5. **darwin/amd64 is not a target.** macOS ships for Apple silicon only, so the release is five binaries: darwin/arm64, linux/amd64, linux/arm64, windows/amd64 and windows/arm64.

Choices made within the wording:
* **The spec** is `internal/cli/selfupdate-release.json`:

  ```json
  {
    "schema": 1,
    "products": [
      {"name": "gobble", "package": "./cmd/gobble", "identity_args": ["version", "--identity"]}
    ],
    "platforms": [
      {"os": "darwin", "arch": "arm64"},
      {"os": "linux", "arch": "amd64"},
      {"os": "linux", "arch": "arm64"},
      {"os": "windows", "arch": "amd64"},
      {"os": "windows", "arch": "arm64"}
    ],
    "packaging": "binary",
    "extras": [
      {"name": "gobble.spdx.json"}
    ]
  }
  ```

  * The five platforms are step 2's list without darwin/amd64: macOS ships for Apple silicon only (owner's decision 5).
  * Step 2's `-tags netgo,osusergo` is dropped: with cgo off they change nothing, and the recipe allows no other flag (building-releases.md §8).
  * Until F10 embeds the spec, a test in `internal/cli` reads it with `releasespec.Parse` and checks:
    * the product's name, package and identity arguments;
    * the five targets, with no darwin/amd64;
    * binary packaging;
    * the one extra, with no path;
    * no prerelease channel.
* **`--identity`** prints `identity().Lib.String()` and a newline, and nothing else. `--identity` with `--json` is a usage error (exit 2).
* **The `sbom` job** runs on `ubuntu-24.04` with `contents: read`.
  * It runs `gh api "repos/$REPO/dependency-graph/sbom" --jq .sbom > "$RUNNER_TEMP/extras/gobble.spdx.json"`, with `GH_TOKEN` set to `github.token`.
  * A Python check requires `spdxVersion` to start with `SPDX-2`, and the package list to name `github.com/maccavelli/go-selfupdate-lib`.
  * It uploads the directory as the artifact `extras`, kept for 7 days.
  * **On a tag,** it first requires the tag's commit to be `main`'s head (`gh api "repos/$REPO/commits/main" --jq .sha`), because the dependency graph describes the default branch. A tag elsewhere would carry another commit's SBOM, so it fails instead.
* **The jobs' order:** `build` needs `validate` and `sbom`; `release` needs `build`. The workflow's top-level `permissions: contents: read` stays. `release` alone grants the three write permissions.
* **No release happens in this phase.** Pushing a `v*` tag is the owner's act. Until then every push and pull request rehearses.

**Files:**
* `.github/workflows/ci.yml`;
* new `internal/cli/selfupdate-release.json` and `internal/cli/release_test.go`;
* `internal/cli/version.go`, and `main_test.go` for the identity test;
* `docs/architecture.md`: the Checks section, and `internal/cli`'s row;
* this PLAN;
* `0004-MADR-go-module-architecture.md` (its amendment of 2026-10-07);
* `docs/README.md`: the 0004 rows.

**Steps:**
1. **The spec and its test.** `TestReleaseSpec` reads `selfupdate-release.json`, calls `releasespec.Parse`, and asserts as above.
2. **`--identity`.** `VersionCmd` gains `Identity bool` with `name:"identity" help:"Print only the build identity line the release workflow checks."`.
   * `Run` prints `identity().Lib.String()`.
   * `TestVersionIdentity` stubs the identity with a `lib.Info` and checks the line. It also checks that `--identity --json` exits 2.
3. **`ci.yml`:** the `sbom`, `build` and `release` jobs as above.
4. **Docs:** architecture.md, the 0004-MADR amendment, the README rows, and this entry's execution record.

**Accept:**
* `go test ./internal/cli/` passes `TestReleaseSpec` and `TestVersionIdentity`.
* actionlint passes over `ci.yml`.
* **On the owner's push,** the CI run is green: `validate` on three runners; `sbom`; and `build` as a rehearsal, with its identity jobs on linux/amd64, linux/arm64, darwin/arm64, windows/amd64 and windows/arm64. `release` is skipped.
* **The first `v*` tag is the owner's,** and its release is recorded here when it happens. It is not this phase's Accept.

Each is shown failing first on a scratch copy, the failure quoted:
* the spec with a misspelled key: `releasespec.Parse` names it;
* the spec with darwin/amd64 put back: `TestReleaseSpec`'s target check;
* `--identity` printing gobble's own `Info.Version`;
* `build` needing an undefined job: actionlint.

**Verification:**
* `go test ./...` on Windows and in WSL, and WSL `go test -race ./...`;
* `golangci-lint` for linux, darwin and windows;
* `make preflight` on Windows and in WSL;
* actionlint and shellcheck in WSL;
* the pre-add check on every changed Go file;
* the identifier and hidden-character scans.

The agent stages; the owner commits and pushes.

**Deferred, named:**
* to 0005-PLAN F10: `gobble update`, which embeds the spec and configures the updater from it (`spec.AssetSelector`, `spec.Unpacker`);
* to the owner: the first release tag;
* to a later record: SBOM attestation, which the publish workflow does not make (0004-MADR:798).

**Phase 4 steps 2–4, 2026-10-07 — complete; the CI rehearsal passed (run 37677754325).** It ran as the entry above wrote it, with the owner's decision 5, five platforms, written into the entry before any code.

* **Files.**
  * `.github/workflows/ci.yml`: the `sbom`, `build` and `release` jobs.
  * New `internal/cli/selfupdate-release.json` and `internal/cli/release_test.go`.
  * `internal/cli/version.go` and `main_test.go`.
  * `docs/architecture.md`, this PLAN, the 0004-MADR amendment, the 0005-MADR and 0005-PLAN F10 notes on five platforms, and `docs/README.md`.
* **Accept, so far.**
  * `TestReleaseSpec` and `TestVersionIdentity` pass.
  * A build stamped `v9.9.9` and `release` prints `v9.9.9 (release) f5d3874ebeb9-dirty` for `gobble version --identity`. That is the workflow's required shape; it was dirty only because the edits were uncommitted. `gobble version` still prints `gobble 9.9.9` first.
  * actionlint passes, with shellcheck v0.11.0 checking the `run:` blocks.
  * The `sbom` step's fetch and check, run locally against the live endpoint, give `SPDX-2.3: 27 packages`, with `github.com/maccavelli/go-selfupdate-lib` among them.
* **Gates.**
  * lint printed `0 issues.` for linux, darwin and windows.
  * Windows `go test ./...` showed no `FAIL`.
  * `make preflight` printed `preflight passed` on Windows and in WSL.
  * WSL `go test -race ./...` exited 0.
  * The pre-add check was clean for all three Go files.
* **Negative tests,** each on its own scratch copy, each failing at its own line:
  * a misspelled spec key: `release_test.go:24: releasespec: json: unknown field "packagin"`;
  * darwin/amd64 put back: `release_test.go:39: targets [{darwin amd64} {darwin arm64} …], want [{darwin arm64} …]`;
  * `--identity` printing gobble's own version: `main_test.go:200: exit 0, stdout "1.2.3\n"`;
  * `build` needing an undefined job: `ci.yml:143:3: job "build" needs job "bom" which does not exist in this workflow [job-needs]`.
* ~~**Still open:** the CI run on the owner's push. It must show `validate` on three runners, `sbom`, and `build` as a rehearsal with its five identity jobs, and `release` skipped. It is recorded here when it exists.~~
* **The CI rehearsal,** run 37677754325 on the owner's push of `2513638`, concluded `success`:
  * `validate` passed on `ubuntu-24.04`, `macos-15` and `windows-2025`;
  * `sbom` passed, printing `SPDX-2.3: 29 packages`;
  * `build / build` set `rehearsal=true` and stamped `rehearsal-2513638e2cea`;
  * the five `build / identity` jobs passed, each printing `reports "rehearsal-2513638e2cea (local) 2513638e2cea"` for its binary;
  * `release` was skipped;
  * the full log has no `##[error]` or `##[warning]` line.
* **What the entry predicted wrongly.**
  1. **Four negatives, not three.** The darwin/amd64 one came with the owner's decision 5.
  2. **`--identity` and `--json` exclude each other through Kong's `xor`,** so the parser refuses the pair with exit 2. No check of its own in `Run`.
  3. **The dependency graph's package count moves** (28, then 27) as GitHub re-parses the repository. The job checks for go-selfupdate-lib by name, not for a count.
  4. **My negative harness assumed every edit removes its anchor.** An insertion keeps it, so the darwin case asserts that the new text landed instead.

**2026-10-07 — Phase 5 made executable (owner's decisions of 2026-10-07: `apidiff` is a no-op below `v1.0.0`; `tools.go` is deleted in this phase).**

Phase 5's three steps name their documents but not their content or checks. They are expanded here before execution. The steps above are kept as written; where this text differs, this text is the step to follow.

The facts:
* **architecture.md** was rewritten by 0002-PLAN Phase 8. Its package table names every package `go list ./...` prints except the module root, and it has no tier column. A scratchpad script found this, reading each `doc.go`.
* **Every package's `doc.go` has a `Stability:` line,** one of `stable`, `beta`, `internal` or `experimental`. The 23 packages in 0004-MADR's package map that it tiers carry the same tier there. `mcpclient/mcptest` (`beta`) is not in the MADR's map. The root package `tools` has no `doc.go`.
* **Root `tools.go` is obsolete.** It blank-imports `github.com/coder/acp-go-sdk` "so go mod tidy keeps the requirement" (Phase 0's resolved versions, above), but `acpserver`, `acpclient` and `acpclient/acptest` now import the SDK. It survives as the module-root package `tools`, which `go list ./...` prints. Archtest rule 2 exempts it with `rel == "."` (`internal/archtest/check.go:215-217`), ~~and nothing tests that exemption~~. *(Deviation 1, below: `check_test.go:37-40` tests it.)*
* **`make apidiff` fails as soon as any `v*` tag exists.** On a scratch clone it printed `apidiff: no-op until the first tag` and exited 0, then after `git tag v0.1.0` printed `apidiff: a tag exists; phase 0 leaves the comparison unimplemented` and exited 2. `make preflight` runs it, and so does CI's `validate` job, which `build` needs. A tag push checks out the tag, so the first release would very likely stop in `validate`. That is inferred from `actions/checkout` fetching the pushed ref; no tag has been pushed. 0004-MADR covers stable packages with `apidiff` "from `v1.0.0`" (its package map), and 0005-PLAN F10 step 6 runs it at the `v1.0.0` gate.
* **No `live_<provider>` test exists yet.** The convention is in `llm/llmtest`'s package comment and `LiveCredential` (Phase 3 step 4).
* **`docs/guides/` does not exist.** `docs/README.md` says the first guide is `developing.md`, from this phase.

The owner decided two questions on 2026-10-07:
1. **`apidiff` is a no-op below `v1.0.0`.** The guard fires only on a tag of the form `vMAJOR.MINOR.PATCH` with `MAJOR` at least 1, which is where 0004-MADR starts the stable promise. A prerelease such as `v1.0.0-rc.1` precedes `v1.0.0`, so it stays below the guard. From `v1.0.0` the target still fails loudly, naming the tags, until 0005-PLAN F10 step 6 writes the comparison. So `v0.x` releases work at once, and the stable promise cannot pass unchecked.
2. **`tools.go` is deleted in this phase.** Rule 2's root exemption goes with it.

Choices made within the wording:
* **Step 1, architecture.md.**
  * The package table gains a **Tier** column, holding each `doc.go`'s `Stability:` value.
  * A sentence above the table says what the tiers mean, in 0004-MADR's words: stable packages are covered by `apidiff` from `v1.0.0`; beta packages are public and may change in a minor release; internal and experimental packages carry no promise.
  * "The module root holds only the tool requirements" becomes "The module root holds no package; `go.mod` carries the `tool` directives."
  * The Checks section says that `make apidiff` is a no-op below `v1.0.0`.
  * The Tree gains `guides/`.
* **Step 2, `docs/guides/developing.md`.** It has these chapters:
  * what you need;
  * building and running, with `go build ./...`, the stamped `make bin/gobble`, and `gobble version`;
  * testing: `make test`, `make race`, golden transcripts with `ACPTEST_UPDATE=1`, and the `conhost` and `shells` suites;
  * the gates: `make pre-add-check`, `make preflight`, and what each gate is;
  * adding a package: the directory, a `doc.go` with its package comment and `Stability:` line, an archtest rule when it crosses a boundary, and its architecture.md row;
  * live tests: the `live_<provider>` tag and `LiveCredential`. It says that none exists yet;
  * CI and the release rehearsal;
  * the records: `check_records.py --next`, and amending a record.

  Every command shown is run while writing the guide, on this host. The guide quotes only output that was observed.
* **Step 3, the README rows.**
  * `docs/README.md`:
    * the guides line;
    * an "I want to…" row, "build gobble, run the gates, or add a package", pointing at the guide;
    * a row "see each package's tier and role", pointing at architecture.md;
    * the 0004 rows.
  * Root `README.md`: the same guide row in its "I want to…" table.
* **The `apidiff` guard,** in the Makefile:

  ```make
  # A no-op below v1.0.0: 0004-MADR covers stable packages from v1.0.0. From
  # then it fails until 0005-PLAN F10 step 6 writes the comparison.
  apidiff:
  	@stable="$$(git tag -l 'v*' | grep -E '^v[1-9][0-9]*\.[0-9]+\.[0-9]+$$' || true)"; \
  	if [ -n "$$stable" ]; then \
  		echo "apidiff: tags at or above v1.0.0 exist ($$(echo $$stable)); the comparison is not written yet (0005-PLAN F10 step 6)" >&2; \
  		exit 1; \
  	fi; \
  	echo "apidiff: no-op below v1.0.0"
  ```

  The comments on the Makefile's first lines and on `preflight` say the same.
* **`tools.go`.** Delete the file. Delete `rel == "." ||` and the two-line comment above it from rule 2 in `internal/archtest/check.go`.
* **The Accept script** is `q88_archdoc.py`, in the scratchpad. For every package `go list ./...` prints, it requires an architecture.md row whose Tier equals that package's `Stability:` line. It also requires that no row names a directory that is not a package. It exits 1 on any difference.

**Files:**
* deleted: `tools.go`;
* `internal/archtest/check.go`;
* `internal/archtest/check_test.go` *(added by deviation 1)*;
* `acpclient/acptest/pair_test.go` *(added by deviation 2)*;
* `Makefile`;
* `docs/architecture.md`;
* new: `docs/guides/developing.md`;
* `docs/README.md` and `README.md`;
* this PLAN;
* `0008-MADR-native-cli-mode.md`: a dated note at Context item 7, whose rule-2 fact names `tools.go`;
* `0005-PLAN-v1-feature-scope.md`: a dated note at F10 step 6 that the comparison is written there, and that `make apidiff` fails on a `v1.0.0` tag until it is.

**Steps:**
1. **`tools.go` and rule 2,** as above. `go mod tidy` must leave `go.mod` and `go.sum` unchanged.
2. **The `apidiff` guard,** as above.
3. **architecture.md** (step 1).
4. **The guide** (step 2), running each command it shows.
5. **The README rows** (step 3), the notes in 0008-MADR and 0005-PLAN, and this entry's execution record.

**Accept:**
* `q88_archdoc.py` exits 0 against the tree.
* On a scratch clone, `make apidiff` exits 0 with no tag, with `v0.1.0`, and with `v1.0.0-rc.1`. It exits non-zero with `v1.0.0`, naming the tag.
* `make archtest` and `go mod tidy -diff` pass with `tools.go` gone.
* `make check-records` and markdownlint pass, including over the new guide.

Each is shown failing first, on a scratch copy or a scratch clone, with the failure quoted:
* `q88_archdoc.py` on a copy of architecture.md with one package row deleted, and on another copy with one tier changed;
* the guard with a `v1.0.0` tag (above);
* archtest on a scratch copy with `tools.go` restored: rule 2 names the module root;
* `check-records` on a copy of the guide with a broken relative link.

**Verification:**
* `go test ./...` on Windows;
* `make preflight` on Windows and in WSL;
* WSL `go test -race ./internal/archtest/`;
* `golangci-lint` for linux, darwin and windows;
* the pre-add check on `check.go`;
* the identifier and hidden-character scans.

The agent stages; the owner commits.

**Deferred, named:**
* to 0005-PLAN F10 step 6: the `apidiff` comparison itself. It needs the previous tag, so CI then needs the tags fetched as well, which today's shallow checkout does not do;
* to a later docs pass: the rest of root `README.md`. Its "Stack for v1" and record summaries describe parts as planned that now exist (the `llm` facade, the import test), and give `v0.13.6-mcr.1` where `go.mod` has `mcr.2`. This phase changes only its "I want to…" table;
* to 0004-PLAN Phase 2: steps 10, 12 and 13, which wait on sessions and providers (0005-PLAN F4). This PLAN stays `in-progress` until they run.

**Deviation 1, 2026-10-07 — rule 2's root exemption has a test.** With `tools.go` deleted and `rel == "." ||` removed, `go test ./internal/archtest/` failed:

```text
--- FAIL: TestImportRules/rule_2_root_pin (0.00s)
    check_test.go:139: unexpected edge:
        rule 2: github.com/maccavelli/gobble-cli imports github.com/coder/acp-go-sdk
```

The case `rule 2 root pin` (`internal/archtest/check_test.go:37-40`) asserts the exemption the owner's decision 2 removes. The fact above, that nothing tests it, was wrong: the search matched `rel == "."` and missed a case written with `modulePath`. The owner decided on 2026-10-07 to invert the case: it becomes `rule 2 root`, with `want: "acp-go-sdk"`, so a module-root import of the SDK is now a rule-2 violation. `check_test.go` joins the phase's files.

**Deviation 2, 2026-10-07 — the golden update fails package-wide.** Writing the guide's golden section, `ACPTEST_UPDATE=1 go test -count=1 ./acpclient/acptest/` failed:

```text
--- FAIL: TestGoldenWritesArtifact (0.00s)
    pair_test.go:187: failures = [], want one mismatch
```

`TestGoldenWritesArtifact` hands `Golden` a deliberately wrong file in `t.TempDir()` and expects a mismatch. With the variable set, `Golden` rewrites that file instead, so any package-wide or repository-wide update run fails. It predates this phase: `pair_test.go` is unchanged since Phase 3, and the run changed nothing in the tree. The owner decided on 2026-10-07 to pin the test: its first line becomes `t.Setenv("ACPTEST_UPDATE", "")`, so it checks the mismatch path whatever the caller's environment. `pair_test.go` joins the phase's files, and the guide documents `ACPTEST_UPDATE=1 go test ./...`.

**Phase 5, 2026-10-07 — complete (staged; the owner commits).** It ran as the entry above wrote it, with the owner's two decisions and deviations 1 and 2 written into the entry before their code.

* **Files.**
  * Deleted `tools.go`.
  * `internal/archtest/check.go` and `check_test.go`: rule 2 without the root exemption, and the case `rule 2 root`.
  * `acpclient/acptest/pair_test.go`: `TestGoldenWritesArtifact` pins `ACPTEST_UPDATE`.
  * `Makefile`: the `apidiff` guard and its two comments.
  * `docs/architecture.md`, new `docs/guides/developing.md`, `docs/README.md` and `README.md`.
  * This PLAN, the 0008-MADR note, and the 0005-PLAN F10 step 6 note.
* **Accept.**
  * `q88_archdoc.py` printed `packages 43, problems 0`. Before step 1 it printed 43 problems, one per package, because the table had no Tier column.
  * The `apidiff` guard on a scratch clone, with the working-tree Makefile:
    * no tag, `v0.1.0`, and `v0.1.0` with `v1.0.0-rc.1` each printed `apidiff: no-op below v1.0.0` and exited 0;
    * `v0.1.0` with `v1.0.0` printed `apidiff: tags at or above v1.0.0 exist (v1.0.0); the comparison is not written yet (0005-PLAN F10 step 6)` and exited 2;
    * `v1.0.0` with `v1.2.3` named both tags and exited 2.
  * `go mod tidy -diff` printed nothing with `tools.go` gone, and `make archtest` passed.
  * `ACPTEST_UPDATE=1 go test -count=1 ./...` exited 0, and `git status --porcelain` was the same before and after it.
  * The guide's commands were run on this host: `go version`, `go build ./...`, `make bin/gobble.exe`, `gobble version` and `version --json` (the guide quotes that output), `make pre-add-check` on the two archtest files, the golden update, `make completion-shells` (bash, pwsh and powershell.exe passed), and `check_records.py --next`. Its add-a-package example ran on a scratch copy: the new `beta` package passed `go vet` and archtest, and the same package importing Kong failed with the rule-9 text the guide quotes.
* **Gates.**
  * lint printed `0 issues.` for linux, darwin and windows.
  * Windows `go test ./...` had no `FAIL` or `panic:`.
  * `make preflight` printed `preflight passed` on Windows and in WSL, each with `apidiff: no-op below v1.0.0`.
  * WSL `go test -race ./...` exited 0.
  * The pre-add check was clean for the three Go files.
  * After the last doc edits, `make check-records` and `make markdownlint` passed again.
* **Negative tests,** each on its own scratch copy, each failing as expected:
  * a package row deleted from architecture.md: `tool/toolsearch: not in architecture.md`;
  * a tier changed: `session: architecture.md says beta, doc.go says stable`;
  * `tools.go` restored: `rule 2: github.com/maccavelli/gobble-cli imports github.com/coder/acp-go-sdk`, from the module case;
  * the root exemption restored in `check.go`: `TestImportRules/rule_2_root … missing "acp-go-sdk"`;
  * a broken link in the guide: `broken relative link: docs/guides/developing.md:4: ../architecture-gone.md`;
  * the guard with a `v1.0.0` tag (above);
  * deviation 2's test before its fix: `pair_test.go:187: failures = [], want one mismatch`.
* **What the entry predicted wrongly.**
  1. **Rule 2's root exemption had a test** (deviation 1).
  2. **The documented golden update failed package-wide** (deviation 2). It was found only because the guide's commands were run.
  3. **architecture.md's import rule 7 was wrong.** It said no stable package imports `exp/...`; `checkRule7` lets only `cmd/gobble` import it. Step 1 asks for the rules "as they are enforced", so the line now says that, and so does the guide.
  4. **"Every command shown is run" did not hold for `make probe-conhost`.** It opens a Console Host window and borrows the clipboard, so it was not run here. The guide names it in a table with what it needs and quotes no output from it.
  5. **The module has 43 packages, not 44,** once `tools.go` is gone.

**2026-10-20 — Phase 4's release precondition, met after the first tags (the owner's decisions of 2026-10-19 and 2026-10-20).**

The amendment of 2026-10-01 made two repository settings a precondition, "recorded with evidence before the first
tag": immutable releases enabled, and a tag ruleset restricting `v*` to the owner, with 2FA. Neither was in place, or
recorded, when the owner pushed the first two tags. This entry records what happened, what was changed, and what is
still unverified. Every fact below was read with `gh` or `git` on 2026-10-20; times are UTC.

* **The two tags.** Both are annotated tags, pushed by the owner:
  * `v0.1.0` at `e870f03`, tagged 2026-10-19 23:45:56;
  * `v0.1.1` at `66f4957`, tagged 2026-10-20 03:11:51.
* **`v0.1.0`: no release.** Run 39343582934 concluded `failure`: `validate` failed on Ubuntu, macOS and Windows at
  `verify-build-metadata`, whose unstamped check did not expect a release tag at `HEAD`, so `build` and `release`
  were skipped. Nothing was published. The check was fixed by
  [0008-PLAN-native-cli-mode.md](0008-PLAN-native-cli-mode.md)'s amendment of 2026-10-19 (`fa28838`). The tag stays,
  unreleased; `gh release view v0.1.0` gives "release not found".
* **`v0.1.1`, attempt 1: a mutable release, as the precondition predicted.** Run 39363019252, attempt 1, started
  03:11:54, concluded `failure` at 03:27:30.
  * Passed: `validate` on the three runners, `sbom`, `build / build`, and the five `build / identity` jobs. The
    metadata fix held at a tag.
  * `release / publish` (go-selfupdate-lib `v1.17.0`'s workflow at `adc2c757`, pinned by
    [0023-PLAN-pin-current-releases.md](0023-PLAN-pin-current-releases.md)'s amendment of 2026-10-19) created the draft,
    attested the staged files, and published the release at 03:25:21.
  * Its last step, "Wait for immutability and release attestation", failed after 120 s: "v0.1.1 is published, but
    GitHub has not marked it immutable after 120 s. Immutable releases must be on for maccavelli/gobble-cli: Settings
    > General > Releases > "Enable release immutability"".
  * `gh release view v0.1.1 --json isImmutable` gave `false`, and `gh api repos/maccavelli/gobble-cli/immutable-releases`
    gave `{"enabled":false,"enforced_by_owner":false}`.
  * The failure is the one this plan's precondition names: "the reusable workflow publishes, waits 120 s, fails, and
    leaves a mutable release".
* **Immutable releases enabled** (the owner's word, 2026-10-20: "You should be able to enable immutable via the gh
  cli"):
  * `gh api -X PUT repos/maccavelli/gobble-cli/immutable-releases` exited 0;
  * the read-back gave `{"enabled":true,"enforced_by_owner":false}`.
  * The setting does not reach a release published before it: `v0.1.1` still gave `isImmutable: false`.
* **The mutable release deleted, the tag kept** (the owner's word: "Delete and rerun"):
  * the agent's `gh release delete` was refused by its permission classifier, so the owner ran `gh release delete
    v0.1.1 --repo maccavelli/gobble-cli --yes`;
  * after it, `gh release view v0.1.1` gave "release not found", and `git ls-remote --tags origin v0.1.1` still listed
    the tag (`46fb5873…`, peeling to `66f4957`).
  * Between 03:25:21 and the deletion, `v0.1.1` was downloadable as a mutable release.
* **`v0.1.1`, attempt 2: released and immutable.** `gh run rerun 39363019252` re-ran every job.
  * Attempt 2 started 13:36:50 and concluded `success` at 13:53:10.
  * Passed: `validate` on the three runners, `sbom`, `build / build`, the five `build / identity` jobs, and
    `release / publish` in 28 s. `release / sign` was skipped: it is go-selfupdate-lib `v1.17.0`'s opt-in signing
    job, and gobble passes no `sign`.
  * The release was published at 13:53:03. `gh release view v0.1.1` gives `isImmutable: true`, `isDraft: false`, and
    seven assets: `gobble-darwin-arm64`, `gobble-linux-amd64`, `gobble-linux-arm64`, `gobble-windows-amd64.exe`,
    `gobble-windows-arm64.exe`, `gobble.spdx.json` and `SHA256SUMS`.
  * `gh release verify v0.1.1` exited 0, listing each asset's digest; `SHA256SUMS` is
    `sha256:4e7cadddcf7120185dd4ce714f5181ea9adb74e494726890f9bac709e9541a39`.
* **The tag ruleset** (the owner's word, 2026-10-20: "restrict pushing v* tags to me, the repo owner").
  * **Before:** the repository is public and user-owned. Its only collaborator is the owner's account, with the role
    `admin`. `gh api repos/maccavelli/gobble-cli/rulesets` listed no ruleset, and `main` has no branch protection.
  * **Created:** `gh api -X POST repos/maccavelli/gobble-cli/rulesets`. The ruleset, as GitHub returned it:
    * id `25481802`, name "release tags: owner only", `target: tag`, `enforcement: active`;
    * `ref_name` includes `refs/tags/v*` and excludes nothing;
    * the rules `creation`, `update`, `deletion` and `non_fast_forward`;
    * one bypass actor: `RepositoryRole` `5`, the repository admin role, `bypass_mode: always`.
  * The response gave `current_user_can_bypass: always` for the owner's token. Only the owner holds the admin role
    today, so only the owner can create, move or delete a `v*` tag. A collaborator later given `admin` could too.
  * The release workflows publish a release for a tag that already exists, and create no tag.
* **Not verified, named.**
  * **No refused push was seen.** No second account and no token without the admin role was available, so no refused
    `v*` push was observed. The ruleset's effect rests on GitHub's response, not on an observed refusal.
  * **2FA is unrecorded.** The token cannot read it: `gh api user` gives `two_factor_authentication: null`. A ruleset
    on a user-owned repository cannot require it, so 2FA on the owner's account is the owner's to confirm.
  * **The next tag is the first under both settings.** It is the first to be published immutable at its first attempt,
    and the first pushed under the ruleset.
* **What this plan predicted wrongly.** The precondition was written as a gate "before the first tag" with no check
  that enforces it. Nothing in `ci.yml` or `make preflight` reads either setting, so the first tags went out without
  them. Whether to add such a check (a `gh api` read in the tag run before `build`) is left to the owner; this entry
  adds none.
* *2026-11-06: the tag ruleset `25481802` was deleted, superseded by [0043-MADR](0043-MADR-protect-main-and-acpext-tags-without-bypass.md) D1.
  Its body, as GitHub returned it before the deletion, is in
  [0043-PLAN](0043-PLAN-protect-main-and-acpext-tags-without-bypass.md)'s P2 record. P1 there saw each
  no-bypass rule refuse the owner's account, the observation this entry could not make.*

**2026-10-21 — the toolchain moves to Go 1.27.3 (0004-MADR's amendment of 2026-10-21; approved).** It starts after
the owner approves it *(approved 2026-10-21, "accepted. approved to proceed.")*, on `main` at or after `978d38d`, as one commit.

**Files:** `go.mod`; `AGENTS.md`; `docs/architecture.md`; `docs/guides/developing.md`; `scripts/check_libs.py`;
`docs/decisions/0004-MADR-go-module-architecture.md` (the Toolchain line's note); a dated note in
`docs/decisions/0023-MADR-pin-current-releases.md`; this PLAN; `docs/README.md` (the 0004 rows).

**Steps:**

1. **Measure again:** `go.dev/dl/?mode=json`'s newest stable Go, and `go version` on the three hosts. A newer patch
   than `go1.27.3`, or a host not on it, is a deviation: stop and ask.
2. `go.mod`'s `go` line to `1.27.3`; `go mod tidy`, which must change nothing else (`git diff go.mod go.sum` shows the
   one line).
3. `AGENTS.md:12`, `docs/architecture.md:9` and `docs/guides/developing.md:9` name Go 1.27.3;
   `scripts/check_libs.py:98`'s `GOTOOLCHAIN` is `go1.27.3`.
4. The records: the Toolchain line's dated note in 0004-MADR (`*(2026-10-21: `go1.27.3`; see the amendment of that
   date.)*`); the Go row's note in 0023-MADR; `docs/README.md`'s 0004 rows; this entry's execution record.

**Verification:**

* **The gate catches the old toolchain** (on a scratch copy, never the tree): with the change, `GOTOOLCHAIN=go1.27.2
  go build ./...` fails with "go.mod requires go >= 1.27.3"; without it, `GOTOOLCHAIN=go1.27.2 go tool govulncheck
  ./...` reports GO-2026-6809 and exits 3, as CI did.
* `go mod tidy` clean; `make preflight` on macOS, govulncheck "No vulnerabilities found.";
  `scripts/check_libs.py --self-test`.
* `go test -count=1 ./...` and `CGO_ENABLED=1 go test -race -count=1 ./...` on macOS, the Linux machine and the
  Windows laptop, the remote two on a copy of the tree; `make preflight` there through `apidiff`; `make check-records
  markdownlint`.
* No Go file changes, so the pre-add check does not apply.
* **After the owner's push:** `main`'s CI run passes `validate` on the three runners, where run `39610203216` failed.

**Rollout and rollback:** one commit. Reverting it returns `go.mod` to `go 1.27.2`, which CI's govulncheck then fails
again until Go 1.27.2's `crypto/x509` is no longer reported.

**Go 1.27.3, 2026-10-21 — complete (the owner commits).** It ran as the entry above wrote it, on `main` at `978d38d`,
with no deviation.

1. **Measured again:** `go.dev/dl/?mode=json`'s newest stable Go is `go1.27.3`; `go version` gives `go1.27.3` on
   macOS, the Linux machine and the Windows laptop.
2. `go.mod:3` is `go 1.27.3`. `go mod tidy` changed nothing else: `git diff go.mod go.sum` is that one line.
3. `AGENTS.md:12`, `docs/architecture.md:9` and `docs/guides/developing.md:9` name Go 1.27.3;
   `scripts/check_libs.py:98` sets `GOTOOLCHAIN=go1.27.3`. Not changed, named: `docs/guides/developing.md:36`, a
   `gobble version` transcript of 2026-10-07 that prints `go: 1.27.2`. It shows that build's own commit and date, and
   changing its Go alone would show output no build printed; the earlier records' 1.27.1 and 1.27.2 are history.
4. The records: the Toolchain line's note and the amendment's acceptance in 0004-MADR; the Go row's note in
   0023-MADR; `docs/README.md`'s 0004 rows; this record.

**Verification:**

- **The gate catches the old toolchain,** on scratch copies: the changed tree under `GOTOOLCHAIN=go1.27.2 go build
  ./...` exits 1 with "go: go.mod requires go >= 1.27.3 (running go 1.27.2; GOTOOLCHAIN=go1.27.2)"; `HEAD`'s tree
  (`git archive`) under `GOTOOLCHAIN=go1.27.2 go tool govulncheck ./...` exits 3 with "Vulnerability #1:
  GO-2026-6809", as CI's run `39610203216` did.
- `scripts/check_libs.py --self-test`: every case `ok`.
- macOS, Go 1.27.3: `make preflight`, `preflight passed`, govulncheck "No vulnerabilities found."; `go test -count=1
  ./...` and `CGO_ENABLED=1 go test -race -count=1 ./...`, 35 packages ok each.
- The Linux machine and the Windows laptop, Go 1.27.3, over ssh with `-o BatchMode=yes -o ConnectTimeout=5`, on a copy
  of the working tree sent as a file, all 747 files, Windows with `TMP` and `TEMP` outside the user's home: the tests
  and the race detector, 35 packages ok on each; `make preflight` through `apidiff`, golangci-lint `0 issues.` and
  govulncheck "No vulnerabilities found.", stopping at `verify-build-metadata` on a copy; `make check-records
  markdownlint`, "0 issues in 0 files".
- No Go file changed, so the pre-add check does not apply.
- **After the owner's push:** `main`'s CI run `39625457404`, for `eb8f155`, concluded `success`: `validate` on
  `ubuntu-24.04`, `macos-15` and `windows-2025`, `sbom`, `build` and its five identity jobs passed, `release` skipped
  as on any untagged push; run `39610203216` had failed `validate` on all three.
