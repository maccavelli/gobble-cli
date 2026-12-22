# AGENTS.md

Instructions for AI coding agents working in this repository. All agents read
this file. A repository-local `CLAUDE.md` / `.claude/rules/` / `.grok/rules/` /
`.opencode/rules.md` wins only where it is more specific than this file.

`gobble-cli` is the repository for **gobble**, a coding agent written in Go. It
takes the best of several agent harnesses (Pi, opencode, Kilo, goose, codex and
grok-build) and makes each piece its own; Pi compatibility is kept only for the
read-only bridge (`docs/decisions/0005-MADR-v1-feature-scope.md`, amendment of
2026-10-07). It is one module, `github.com/maccavelli/gobble-cli`, holding the `gobble`
binary (`cmd/gobble`) and a contract-first Go SDK. Beside it, nested at `acpext/`, is the module
`github.com/maccavelli/gobble-cli/acpext`: gobble's ACP extension contract, imported by magic-cli-remote. It
imports only the standard library, is tagged `acpext/vX.Y.Z`, and the root requires it at a tag, never
through a `replace` directive or a committed `go.work`; a change to it is tagged before the root uses it
(`docs/decisions/0042-MADR-acpext-extension-contract-module.md`). Requires Go 1.27.5. gobble has
two terminal modes: a native CLI mode, the default, and an enhanced TUI mode. The
command library is Kong. Core TUI is go-tui-lib and self-update is
go-selfupdate-lib; gobble reimplements neither, and where a behaviour is not in
those libraries yet, gobble waits rather than copying it
(`docs/decisions/0004-MADR-go-module-architecture.md`). What exists today is in
`docs/architecture.md`; the build order is in `docs/README.md`.

## Dependencies

No module may be required without a MADR in this repository that names it.
`go.mod` and `go.sum` change with the code that needs them: a requirement is
added in the commit that adds its first import, and removed in the commit that
removes its last. `go mod tidy` is clean at every commit; `make preflight`
checks it.

Package tiers and import boundaries are the package map in
`docs/decisions/0004-MADR-go-module-architecture.md`. `internal/archtest`
enforces them (`make archtest`, part of `make preflight`). A change that adds a
forbidden import edge is fixed in the code, or by amending that record and its
rule together, never by editing the test alone.

Shipped binaries are pure Go: `make check-cgo-off` refuses `CGO_ENABLED` other
than `0` and any `import "C"`. `make race` turns cgo on for the race detector
only.

## MADR and PLAN before mutating work

**Whenever the user asks for an MADR and a plan, load the
`madr-and-plan-writing` skill first** and follow it for authoring, naming and
review. This applies both to writing a fresh pair and to amending an existing
one.

The name is exact — it is the `name:` field of the skill. A mistyped call
returns `Unknown skill`, and an agent that proceeds without the skill writes
something shaped like a MADR while missing the required headings and the
directory rule below. Verify against the filesystem rather than memory:

```bash
ls -d ~/.claude/skills/*madr* && grep '^name:' ~/.claude/skills/*madr*/SKILL.md
```

**Read-only investigation is allowed with no pair.** Reading, searching,
`git log` / `git show` / `git diff`, and existing tests or diagnostics that
do not write the tree do not need a MADR.

**Mutating work is not.** Before the first write, name the
`docs/decisions/NNNN-MADR-*` / `docs/decisions/NNNN-PLAN-*` pair being
executed, or stop and write one.

Mutating means: creating, editing, or deleting files; staging or committing
(except the bootstrap exception below); dependency or lockfile changes;
CI / config / hook changes; builds or installers that write the tree,
`$HOME`, or a live service; generating committed artifacts.

Order:

1. Investigate (read-only).
2. Write or amend the MADR (`status: proposed` unless the owner already
   decided). Present it. Do not implement.
3. Write or amend the PLAN. Present it.
4. Mutate **only after** the owner explicitly approves execution
   (`proceed`, `execute the plan`, `do phase N`). Stay inside that PLAN.
5. Anything discovered mid-execution that is out of scope waits: amend the
   pair, re-approve, then continue. Completing a phase is not permission to
   invent the next unwritten one.

Follow-up vs greenfield:

- **Same topic** (debug, leftover phase, bug found in that plan's live
  run): amend that number. Add a PLAN phase or an amendment in the MADR. Do
  not silently rewrite historical rationale.
- **Greenfield**: next unused `NNNN`, new MADR, new PLAN, same slug. No
  mutation until that PLAN is approved.

Bootstrap exception: authoring `docs/decisions/NNNN-MADR-*`,
`docs/decisions/NNNN-PLAN-*`, this file, and the per-agent pointers
(`.claude/rules/`, `.grok/rules/`, `.opencode/rules.md`) does not require a
*prior* pair. Putting source, tests, CI, or product config in that same commit
is a violation.

`git push` and tags still need an explicit ask in the same turn.

## Records

```text
docs/decisions/NNNN-MADR-short-slug.md
docs/decisions/NNNN-PLAN-short-slug.md
docs/reports/NNNN-REPORT-short-slug.md
docs/reports/NNNN-GATES-short-slug.md
```

- `NNNN` is a zero-padded 4-digit number, one sequence across
  `docs/decisions/` and `docs/reports/`. A MADR and its PLAN share the same
  number and the same slug. A MADR carried out by several PLANs gives each
  the MADR's number and a slug of its own, naming its part
  (`docs/decisions/0037-MADR-hardening-integrity-and-performance.md`, Q5).
- **Next number** comes from `python3 scripts/check_records.py --next`.
  Never reuse a number, never renumber an existing record, never leave a gap
  deliberately.
- `make check-records` validates naming, pairing, placement, and every
  relative link in the records and the unnumbered docs. It also compares each
  index row's status word with its record's `status:`
  (`scripts/check_record_status.py`).
- Cite records by full filename, never by number alone. Cite another
  repository's record by repository and filename; a relative link cannot reach
  it.
- `docs/README.md` indexes every record by hand. Update it in the same change.
- A PLAN's evidence rows are checked by go-shared's `scripts/check_claims.py`, and its plants run through go-shared's
  `scripts/plant.py`, both from the sibling checkout and never copied here
  (`docs/decisions/0076-MADR-minion-sub-agents-on-any-model-over-in-process-acp.md`, R288; go-shared's
  `docs/decisions/0004-MADR-house-the-plant-tool.md`, Amendment P). `scripts/evidence/` holds what 0076's evidence rows
  run (`fallback_text.py`, `bytes_of.py`, `lines.py`, their input) and `reground.py` with its cite list;
  `python3 scripts/evidence/test_evidence.py` tests them, and `--plants` plants a fault in each (R470).

## Pre-add checks

Before staging Go files, run:

```bash
make pre-add-check                 # every tracked Go file
make pre-add-check FILES="a.go b.go"
```

It runs `scripts/go-precheck.sh`: plain `gofmt` (not `gofumpt`) on the files,
`golangci-lint` over both modules whole (the exact `make lint` command, so the
two cannot drift), and `govulncheck ./...` (`GO_PRECHECK_SKIP_VULN=1` skips it
offline; `GO_PRECHECK_SKIP_LINT=1` skips lint, and `make preflight` sets both). `FILES` that name no Go file
exit 0 at once. gofmt's own failure (a file that does not parse) fails the add. The closing line names only the
steps that ran, so with both skip variables set it ends `(gofmt)`. A `.go` path that is not a file (a deletion
being staged, a mistyped path, or one written relative to a subdirectory, since the script works from the
repository root) is skipped with a notice on standard error and is not counted, with exit 0 when nothing else
fails; the same holds for a tracked file missing from the working tree when `FILES` is empty.
`scripts/check_go_precheck.py` tests the script offline (`make check-go-precheck`, part of `make preflight`).
`govulncheck` runs from the `tool` directives in `go.mod`
(`go tool govulncheck`), not from a global install. A file
that fails is not committed.

Before every commit, run `make preflight`. It runs every gate: `check-cgo-off`, gofmt drift,
`go mod tidy`, the pre-add check, `go vet`, `staticcheck` for linux, darwin and
windows, `golangci-lint` (v2.15.0), `govulncheck`, `check-acpext-deps`, `go fix -diff`, `archtest`,
`apidiff`, `verify-build-metadata`, `check-records`, `check-go-precheck`, `check-icon`, and `markdownlint`.

Run `make` from Git Bash, or from PowerShell. The Makefile uses Git's bash when
`OS` is `Windows_NT` (set `GIT_BASH` if Git is installed elsewhere) and
`/bin/bash` on every other host. In PowerShell, a bare `bash` is WSL, not Git
Bash.

## Identifiers

Nothing committed carries a hostname, account name, org-internal path, or a
real-machine absolute path. Use placeholders (`<user>`, `/home/<user>/...`).

- When recording an identifier scan in a record or a commit, describe what was
  scanned for ("the local account name", "the hostname domain"); never quote
  it.
- Pushes to GitHub pass through a global pre-push disclosure guard. Before
  asking the owner to push, run the guard itself over the outgoing commits:

  ```bash
  echo "refs/heads/main $(git rev-parse HEAD) refs/heads/main $(git rev-parse origin/main)" |
    python3 ~/.global-git-hooks/github-disclosure.py pre-push origin "$(git remote get-url origin)"
  ```

- Never bypass it with `--no-verify`.

## Commits

`git commit --no-edit`. Never pass `-m` / `--message` / `-F`. The global
`prepare-commit-msg` hook writes the message from the staged diff.
