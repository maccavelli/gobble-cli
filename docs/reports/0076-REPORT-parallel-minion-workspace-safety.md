---
status: observation
date: 2026-11-28
subject: how parallel minions corrupt or race in one workspace; how Claude Code, codex, grok-build, qwen-code, Kilo, opencode, goose and pi keep parallel sub-agents apart; and a proposed design for gobble that classifies each minion, gives concurrent writers git worktrees, locks what worktrees do not isolate, and keeps the main agent aware of it all
examines: "gobble-cli c62ba0b (tree dirty with parked 0073/0074 work and the 0076 PLAN mid-ruling; none of it touches the code read here); acp-go-sdk2 4fd5628 (v1.37.0 plus docs); codex 065e18b040; grok-build 2bdd1d6a63; qwen-code 36fc21f5d8; kilocode 6d09546fb0; opencode 2204311ec6; goose c546eaa1cd; pi 356d346e48; git 2.56.0 and go1.27.4 help text on this Mac; web sources read 2026-11-28"
---

# REPORT 0076 — Parallel minions in one workspace: what corrupts, how eight harnesses cope, and a design for gobble

<!-- markdownlint-disable MD013 MD024 MD033 MD036 MD060 -->

This report records findings and a recommendation. It decides nothing. It takes record 0076's number because it informs
[0076-MADR-minion-sub-agents-on-any-model-over-in-process-acp.md](../decisions/0076-MADR-minion-sub-agents-on-any-model-over-in-process-acp.md)
and the A9 amendment of
[0076-PLAN-minion-sub-agents-on-any-model-over-in-process-acp.md](../decisions/0076-PLAN-minion-sub-agents-on-any-model-over-in-process-acp.md).

The owner's ruling on A9 ("two minions running in parallel could edit the same file"), relayed by the coordinator, quoted exactly:

> "heuristics codified, minions working in the same workspace/repo use worktrees when working on the same codebase in parallel. otherwise, depends on the tasks the minions are doing, research + coding + testing would obviously not require worktrees. determine the most common 10 parallel subagent use cases that would potentially corrupt or race and assess how to build in heuristics and intelligence so the main agent is "situational aware" and manages the minions accordingly. web research grok, pi, goose, codex, claude code, opencode, and kilo and see how they manage this. find a robust, flexible, intelligent solution."

**What the ruling changes in the records.** The 0076 PLAN says three times that "Git worktree isolation is not proposed: worktrees are the
owner's alone" (`0076-PLAN-minion-sub-agents-on-any-model-over-in-process-acp.md:55`, `:658`, `:2026`), and the MADR puts worktree isolation out of scope (R81) and lists Claude's `isolation`
frontmatter key as read but unsupported (`0076-MADR-minion-sub-agents-on-any-model-over-in-process-acp.md:402`). That reading took the owner's harness rule, which keeps worktrees away from the
coding agents in his own sessions, for a product rule. The ruling above asks for worktrees as gobble's own behaviour. This report designs them
as a gobble feature; amending R81, line 402 and the three PLAN lines is the record's work, not this report's.

*(2026-11-28, addendum: the owner chose option 1 "with caveats", a shared task engine, and ruled that the "worktrees are the owner's alone"
lines are superseded for gobble's product, his own harness rule unchanged. Section 8 evaluates the task engine; the text above it is unchanged.)*

**Method.** Each upstream checkout was read from source, read-only, at the commit in the front matter; nothing was built or run. Upstream paths
are relative to each checkout. gobble paths are relative to this repository. Web pages were read on 2026-11-28 and are listed in section 7 with
an id (C1 to C6 for Claude Code, X1 to X6 for the rest). Gaps are in section 6.

## 1. Summary

**The problem in one line.** gobble's minions all run in-process against one filesystem (0076-MADR O5, R20, R126: the internal `session/new`
carries the root's cwd and directories). Two writers in one tree, or a writer beside a test run, a formatter, a dependency update or a `git`
command, can lose an update, read a half-applied change, or corrupt a shared artifact. gobble already serializes single tool calls on one path
(`fsx.Lock`, `internal/fsx/lock.go:22-25`) and refuses an `edit` whose file changed under it (`tool/builtin/edit.go:28`, `:69-71`), but nothing
stops a `write` from overwriting a sibling's edit (`tool/builtin/write.go:23-31` writes without comparing), nothing holds a file across calls,
and nothing sees what a build tool writes.

**What the field does.** Of the eight harnesses read, three give a sub-agent its own git worktree on request: Claude Code
(`isolation: worktree`, C1, C2), grok-build (`isolation: "worktree"`, `common/xai-tool-types/src/task.rs:62-69`) and qwen-code
(`isolation: 'worktree'`, `packages/core/src/tools/agent/agent.ts:957`). None creates one **automatically** from what the task is; Claude Code
comes closest, moving a *background session* into a worktree "before editing files" (C3). Kilo and codex keep worktrees for whole sessions the
user starts, not sub-agents (Kilo: "A `task` subagent does not create a git worktree", X4; codex: managed worktrees for threads,
`codex-rs/worktree/src/lib.rs:62-101`). opencode, goose and pi share one directory and rely on prompt guidance ("partition files strictly",
goose `summon.rs:540-543`). Only grok-build merges back, and only on request, by whole files (`xai-grok-workspace/src/worktree/mod.rs:2609-2663`).
Two others lock a path for the length of one call (opencode `file-mutation.ts:109-132`, Kilo `tool/edit.ts:62-70`), as gobble does. qwen-code refuses a write
whose file changed since the session last read it (`priorReadEnforcement.ts:52`). Nobody holds a file for a sub-agent's lifetime, nobody locks
lockfiles, ports or the git index, and nobody tells the parent, live, which sub-agent is touching what.

**The recommendation (option 1 of section 5).** Classify every minion at spawn as read-only, write-scoped, writer or exclusive from its tool set,
mode ceiling, definition, declared paths and its brief; give a writer a git worktree when another writer can run in the same codebase at the same
time; hold paths and named artifacts (the index, lockfiles, generated code, tree-wide formatters) with claims and short locks in the shared tree;
merge a worktree back mechanically, all or nothing, with a three-way merge, and hand a conflict back to the minion on `resume`; serialize writers
where there is no git; and tell the main agent each minion's placement, claims, merge result and overlaps in the text it already receives.

## 2. The ten most common ways parallel minions corrupt or race

"Likelihood" is for gobble as 0076 ships it: background by default (O7), 4 per level (R85), every minion on the root's cwd (R126), and a
`general` built-in with the parent's tools (`0076-MADR-minion-sub-agents-on-any-model-over-in-process-acp.md:408`). "Fix" names what removes the hazard: a **worktree**, a **lock** (a claim held
for a minion's life or a lock held for one call), **sequencing** (one after the other), or **nothing** needed.

| # | Use case | Failure mode | Likelihood | Worktree fixes it? | What fixes it |
| :--- | :--- | :--- | :--- | :--- | :--- |
| 1 | Two coders on one package or one file (the parent counts as a coder) | Lost update: one `write` replaces a file the other just edited, since `write` does not compare (`write.go:23-31`); an `edit` fails on a stale match and retries on a moving file (`edit.go:69-71`); a package that compiled for each coder alone does not compile with both halves | high | yes, for files; semantic conflicts move to merge time (Kilo: "Worktrees isolate the filesystem, not the semantics", X4) | worktree for undeclared writers; a path claim (A9) where paths are declared |
| 2 | A coder plus a test or build runner | The runner builds a half-applied change: a false red sends the parent chasing a bug that is not there; a false green blesses code that never existed at once on disk | high | yes, if the runner runs in the coder's worktree after it ends; no, if both share a tree | sequencing (verify after the coder), or a stamp on the runner's report naming the files others changed during its run |
| 3 | A formatter, linter `--fix` or tree-wide rewrite mid-edit (`gofmt -w`, `golangci-lint --fix`, `prettier --write`) | Rewrites files other writers hold, between their read and write; `edit`'s compare refuses, `write` clobbers; gobble's shell parse sees `gofmt -w .` as a command, not as writes to every Go file (`shellparse.go:347-357` lists file operands only) | medium-high | yes | an exclusive class: a tree-wide writer runs alone in the shared tree, or in a worktree |
| 4 | Shared lockfiles and manifests (`go.mod`/`go.sum`, `package-lock.json`, `pnpm-lock.yaml`, `Cargo.lock`) | Two `go get` or `npm install` runs: last writer wins, a `go.sum` misses lines, `node_modules` half-installed; in worktrees, lockfile merge conflicts | medium | files yes; merge conflicts remain | a named `deps:<dir>` lock per call in the shared tree; in a worktree, regenerate on conflict rather than merge |
| 5 | Generated code (`go generate`, `protoc`, `sqlc`, mocks, `stringer`) | A generator overwrites files a coder is editing, or two generators race on one output; a coder edits a generated file the next run discards | medium | yes | a named `gen` lock per call and the exclusive rule when the generator runs tree-wide; sequencing (generate after edits) |
| 6 | The git index, HEAD and commits | `index.lock` failures; `git commit -a` or `git add -A` sweeps another minion's half-done work into a commit; `git stash`, `checkout`, `reset` or `rebase` destroys or hides it; in worktrees, `refs/` and the stash are shared ("all refs starting with `refs/` are shared", X6; Kilo: "Stashes cross between worktrees", X4) | high when minions may run git; medium otherwise | index and HEAD yes (per worktree, X6); refs, stash and config no | in the shared tree, index-changing git refused while another writer is active; in a worktree, `git stash` refused and ref-wide commands under a `git-refs` lock |
| 7 | Build caches, `/tmp` and output directories | Fixed temp names (`/tmp/out.txt`, `coverage.out`) overwritten by a sibling; `bin/`, `dist/`, `target/` replaced mid-run; the Go build cache is safe ("The cache is safe for concurrent invocations of the go command", `go help cache`) | medium | in-tree outputs yes; `/tmp` and user caches no | a `TMPDIR` per minion; nothing for caches the tool already guards |
| 8 | Long-running servers, ports, containers | Two dev servers on one port: one fails with `EADDRINUSE`, or a test talks to the sibling's server running other code; Compose projects with one name collide (X4) | medium | no ("The moment two worktrees both try to use the same external resource … they collide", X4) | a port base per minion in its environment; the minion's background jobs end with it (`0005-PLAN-v1-feature-scope.md:436`); sequencing for named resources |
| 9 | A migration, a schema or golden update plus a reader | A minion migrates a local database or rewrites goldens (`-update`) while another runs tests against them; results from two states | medium-low | goldens in the tree yes; external databases no | a named resource lock from settings; sequencing |
| 10 | A docs or report minion beside a coder | Documents a half-applied change; both edit hot shared files (`README.md`, `CHANGELOG.md`, `docs/README.md`) and conflict there | medium-high (hot files) | yes, but hot files then conflict at merge | sequencing (docs after code) or a claim on the hot file; a read-only docs survey needs nothing |

**Considered and left out of the ten.** Read-only explorers beside a writer (a torn read at worst, and #2's stamp covers it); two processes of
gobble on one repository (claims are in-process; section 4.3 notes the cross-process part); stateful MCP servers shared by the tree (0076 R20
already shares the root's connections; one browser session driven by two minions is a real race, but rare and outside files).

**What the ten have in common.** Cases 1, 3, 5 and 10 are about files and a worktree removes them. Cases 4, 6 and 7 are about artifacts a
worktree only half isolates. Cases 2 and 9 are about *time*: who runs before whom. Case 8 is outside the filesystem altogether. So no single
mechanism is enough: worktrees for files, locks for artifacts, sequencing for order, and environment for ports and temp files.

## 3. How eight harnesses handle it

The owner named seven; qwen-code is the brief's eighth upstream source and has the most complete worktree code of the open-source tools.

| Tool | Default for a sub-agent | Worktree per sub-agent | Where, branch, base | Cleanup | Merge-back | Locks and conflict detection | Read-only sub-agents | Prompt guidance |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| **Claude Code** | the parent's cwd (C1) | `isolation: worktree` in frontmatter or on the call (C1, C2); background *sessions* move into one before their first edit (C3); `/batch` splits a change across 5 to 30 worktree subagents (C4) | `.claude/worktrees/<name>/`, branch `worktree-<name>`; base the default branch, or `HEAD` with `worktree.baseRef: "head"`; `.worktreeinclude` copies gitignored files (C2) | removed at once when clean with no new commits; kept with work until a sweep older than `cleanupPeriodDays`; `git worktree lock` while the agent runs; stale locks of dead processes released (C2) | none for subagents; background sessions are told to commit and push their branch, never to main (C3) | in an isolated session, edits and command cwds into the main checkout are refused, and git redirects (`git -C`, `GIT_DIR`) too; "None of them tracks which files a shell command writes" (C2); agent teams claim tasks "using file locking" (C5) | Explore and Plan: "read-only tools; Write and Edit are denied" (C1) | teams: "Two teammates editing the same file leads to overwrites. Break the work so each teammate owns a different set of files." (C5); "Do the tasks touch the same files? Isolate the work with worktrees" (C4) |
| **codex** | the parent's cwd, sandbox and approval policy, copied at spawn (`core/src/agent/child_config.rs:213-239`) | no; managed worktrees are per thread, made by the user, detached HEAD (`codex-rs/worktree/src/lib.rs:62-101`); "Side conversations cannot retain worktree attachments" (`tui/src/managed_worktree_tools.rs:196`) | a configured root, a random bucket per checkout, Spotlight indexing off on macOS (`worktree/src/paths.rs:13-37`) | keeps 15 by default (`worktree/src/settings.rs:16`); `remove` refuses local or ignored files (`lib.rs:284-327`) | none | `apply_patch` fails when its context lines do not match (`apply-patch/src/file_update.rs:81`, `:156`), an implicit stale check | instructions may ask, but "they don't create a separate read-only sandbox" (X1) | "All agents share the same directory … edits made by one agent are immediately visible to all other agents" (`prompts/src/multi_agent_instructions.rs:15-19`); workers: "Explicitly assign **ownership** … not alone in the codebase … should not revert the edits made by others" (`core/src/agent/role.rs:353-354`); "use parallel agents for read-heavy tasks" (X1) |
| **grok-build** | shared workspace, `isolation` default `none` (`common/xai-tool-types/src/task.rs:62-69`); a persona may default it (`docs/user-guide/16-subagents.md:109`, `:140`) | `isolation: "worktree"` on the call, exclusive with `cwd` (`task.rs:90-100`) | `<worktree base>/subagent-<id>`; working tree preserved into it, so the parent's uncommitted state comes along (`xai-grok-shell/src/agent/subagent/handle_request.rs:650-682`) | at completion: snapshot to `refs/grok/subagents/<id>`, check that removal loses no byte, then remove; otherwise keep (`handle_request.rs:2434-2530`); resume rehydrates from the ref | on request only: `x.ai/git/worktree/apply`, default **overwrite**; merge mode per whole file: theirs when the parent's file still equals the base, else a conflict (`xai-grok-workspace/src/worktree/mod.rs:2609-2663`; `xai-grok-workspace-types/src/rpc/worktree.rs:358-361`) | creation failure **falls back to the shared workspace** (`handle_request.rs:716`, `:728`) | capability modes and `tools` lists (`0075-REPORT-subagents-design-and-scope.md` §3.2) | "With \"worktree\", the child runs in an isolated git worktree whose edits don't affect the parent workspace; the worktree is preserved after completion and its path is returned" (`task.rs:1314-1315`) |
| **qwen-code** | shared cwd; forks always share it (X5) | `isolation: 'worktree'` on the call, needs an explicit agent type, not a fork (`tools/agent/agent.ts:957-961`, `:1328-1340`); `working_dir` pins a caller-owned worktree (`:310-323`) | `<repo>/.qwen/worktrees/agent-<7hex>` (`services/gitWorktreeService.ts:1805-1825`), branch `worktree-agent-<7hex>` (`:34-38`); base the parent's current branch (`agent.ts:3565-3586`); **refused when the parent tree is dirty** (`agent.ts:3544-3562`) | removed when it holds no work, checked fail-closed for hidden index bits, paused merges and submodules (`gitWorktreeService.ts:795-830`); stale agent worktrees swept after 30 days (`services/worktreeCleanup.ts:48`) | none: path and branch returned for the parent to review or merge (`agent.ts:1101`) | prior-read enforcement: "File … has been modified since you last read it" (`tools/priorReadEnforcement.ts:32-56`) | teammates `read_only: true`: "Shell, file writes, memory, schedules, and nested agents are blocked by an execution allowlist" (`agent.ts:401-408`) | "Do not parallelize overlapping code changes" (`agent.ts:1099`); the bundled `coordinate` skill: "Default every teammate to `read_only: true`; add one worktree writer only when implementation is required", and without git "keep all teammates read-only" (`skills/bundled/coordinate/SKILL.md:23-47`) |
| **Kilo** | the parent's directory: "A `task` subagent does not create a git worktree" (X4) | no; Agent Manager *sessions* get worktrees (X4) | `.kilo/worktrees/`, a configured base branch, automatic branch names, setup scripts and `.env` copy (X4) | closing removes the checkout, keeps the branch (X4) | the user: apply, merge or pull request; `/update-from-base` the other way (X4) | a per-path semaphore for `edit` (`packages/opencode/src/tool/edit.ts:62-70`); Kilo Swarm `board_post`/`board_read` for notes, "Stored only … does not wake recipients" (X4) | permission rules per agent | "avoid working with the same files or topics it is using" (`packages/opencode/src/tool/task.ts:44`); ports from `WORKTREE_PATH`, `COMPOSE_PROJECT_NAME` per worktree; "`git stash` inside a worktree. Stashes cross between worktrees." (X4) |
| **opencode** | the parent's directory; always background (`packages/core/src/tool/plugin/subagent.ts:53-57`) | no; `worktree.ts` is a project feature the user drives (`packages/core/src/worktree.ts:95-106`) | n/a | n/a | n/a | a keyed mutex per file for every write, taken in sorted order (`packages/core/src/file-mutation.ts:109-132`; `tool/plugin/edit.ts:363`; `tool/plugin/patch.ts:80-82`) | `explore` "Searches and reads code or web sources without editing files" (X2) | "Work on non-overlapping tasks" (`subagent.ts:23-25`) |
| **goose** | the parent's directory; `working_dir` must lie inside it (`crates/goose/src/agents/platform_extensions/summon.rs:519-522`, `:1511-1527`) | no | n/a | n/a | n/a | none found | research delegates by guidance | "Delegates cannot coordinate. Same-file work = conflicts. … Work (writes): partition files strictly - no two delegates touch the same file." (`summon.rs:539-543`); parallel reads safe, writes sequential (X3) |
| **pi** | core: no sub-agents (`README.md:19`); the example extension: the parent's cwd or a `cwd` per task, 8 tasks, 4 at once (`packages/coding-agent/examples/extensions/subagent/index.ts:38-39`, `:583-606`) | no; p2 gives a sub-agent "its own location … e.g. a git worktree you created first" (`apps/p2/plugins/subagents/tools.ts:380-386`) | the parent makes it | the parent | the parent | none found (searched `lock`, `mutex` in the extension) | `tools` per sub-agent | none beyond the location text |

**Patterns worth taking.**

- *Worktrees on request, with a clean-or-keep exit*: Claude Code, grok-build and qwen-code all remove a worktree that holds no work and keep one
  that does. qwen-code checks "no work" fail-closed (hidden index bits, paused merges, submodules); grok-build snapshots to a ref before removal so
  nothing is lost; Claude Code locks the worktree while its agent runs and releases dead processes' locks.
- *Carrying the parent's uncommitted state*: grok-build preserves it, qwen-code refuses a dirty parent, Claude Code branches from the default
  branch. A minion that cannot see the parent's last edits works on the wrong code, so gobble should carry the state, as grok-build does.
- *Isolation enforced, not trusted*: Claude Code refuses edits and command cwds that land in the main checkout and git redirects into it, and
  says plainly that shell writes are not tracked (C2). That is the same gap as 0076-PLAN's M6 for A9.
- *Read-only by default for parallel teams*: qwen-code's `coordinate` skill, codex's "read-heavy" advice (X1), goose's "Research (read-only)".
- *No automatic merge anywhere.* grok-build's apply is the only merge-back and works per whole file. gobble can do better with git's own
  three-way `merge-tree` (git 2.38 and later; `--merge-base` is listed by `git merge-tree -h` on git 2.56.0), which merges inside files and
  handles renames, without touching any working tree.
- *What to avoid*: grok-build's silent fallback to the shared workspace when a worktree cannot be made; whole-file overwrite as the default apply;
  worktrees inside the repository, where searches and tools that do not skip dot-directories walk into them (Claude Code tells users to add
  `.claude/worktrees/` to `.gitignore`, C2).

## 4. A proposed design for gobble

### 4.1 Task classification

A pure function in package `subagent`, beside `Resolve` (0076-MADR "Packages and types"): `Classify(spec Spec, req Request, tools []string,
ceiling string) Class`, with four classes.

| Class | How it is recognised (first match wins) | Placement |
| :--- | :--- | :--- |
| **read-only** | the effective tool set (after R22's cuts) holds no writer (`write`, `edit`, `move`, `delete`, `copy`, `mkdir`, the list in `permission/rules.go:163`) and no shell tool; or the live ceiling is `plan` (R51, R94) | the shared tree; no claims; nothing to merge |
| **exclusive** | the definition or call says `isolation: worktree`; or the brief, the agent's name or its description matches the heuristic table's tree-wide group (below); a tree-wide command seen at run time escalates a writer to it (4.3) | a worktree in git; alone in a non-git tree |
| **write-scoped** | writers present and `paths` declared (globs, on the call or in the definition) | the shared tree, holding claims on the declared globs; a write outside them is refused |
| **writer** | writers or a shell present, no `paths` | a worktree when another writer can run in the same codebase at the same time; else the shared tree with claims |

**Inputs, in the order they are trusted.** (1) The tool set and the ceiling: facts, enforced. (2) Declared intent: `isolation` (`auto`, the
default; `worktree`; `shared`) and `paths`, on the call and in the definition (Claude's `isolation` key, today "read but not supported"
at `0076-MADR-minion-sub-agents-on-any-model-over-in-process-acp.md:402`, becomes supported; `paths` is new). (3) Heuristics over the brief, the agent name and its description: a fixed table of
words that **only escalate**, never downgrade, so a wrong guess costs a worktree, never a corruption.

| Heuristic group | Words in the brief, name or description (case-insensitive, whole words) | Effect |
| :--- | :--- | :--- |
| tree-wide | `refactor`, `rename across`, `format`, `gofmt`, `prettier`, `lint --fix`, `migrate`, `upgrade`, `bump`, `go mod tidy`, `npm install`, `regenerate`, `go generate`, `rebase`, `commit` | writer → exclusive |
| verify | `test`, `verify`, `build`, `benchmark`, `race`, `lint` (without `--fix`) | marks the minion *verify*: its report gets the stamp of 4.4 |
| docs | `docs`, `README`, `CHANGELOG`, `report` | marks hot files (`README.md`, `CHANGELOG.md`, `docs/README.md`) as wanted, so a second writer to them is warned at spawn |

**"Another writer can run at the same time"** is decided at spawn, for one codebase (the git common directory of the minion's cwd): another
writer or exclusive minion of the same root is running or queued in it; or the call is in a batch (R30) with a second writer for it; or the call is
background and the parent's live mode is not `plan` (the parent keeps working, so it is a writer). A later writer is judged against the minions
already running, so an earlier shared-tree writer keeps its tree and the later one isolates; nothing ever moves mid-run.

**Why this matches the ruling.** "research + coding + testing would obviously not require worktrees": research is read-only (shared, free); a
single coder whose parent waits is a sole writer (shared, claims); testing is a verify minion (shared, stamped) and, when it must test a coder's
work, runs after it. Worktrees appear exactly where the ruling puts them: "minions working in the same workspace/repo … on the same codebase in
parallel".

### 4.2 Worktrees as a gobble feature

**When.** Placement `worktree` (4.1) in a git working tree whose `git` is 2.38 or later. A bare repository, a git older than 2.38, a submodule
checkout, or a failure to create one, places the minion as a **non-git** tree would (below), never in the shared tree unprotected; the start text
and an `slog` line say why. This is the opposite of grok-build's fallback (`handle_request.rs:716`).

**Creation**, in `acpserver`'s runner before `session/new` (0076-MADR R18), with gobble's own `git` runs (argument lists, `GIT_*` variables
cleared, repository filter drivers and hooks not run, as Claude Code does for worktree creation, C2):

1. **Base snapshot.** A commit of the parent workspace's state, tracked and untracked files that are not ignored, made through a temporary index
   seeded from the real one (`GIT_INDEX_FILE=<tmp>`, `git add -A`, `git write-tree`, `git commit-tree -p HEAD`). The parent's index, HEAD,
   refs and stash are untouched. The minion sees the parent's last edits, as in grok-build, without qwen-code's refusal of a dirty tree.
2. **Location.** `<gobble state dir>/worktrees/<repo-id>/<minion-id>`, outside the repository, where `<repo-id>` is the first 8 hex of the
   SHA-256 of the git common directory's real path. Outside, so the parent's `grep`, `find` and builds never walk into it and no `.gitignore`
   changes; short, for Windows (4.7).
3. **Branch and lock.** `git worktree add --lock --reason "gobble <pid> <root session>" -b gobble/minion/<minion-id> <path> <snapshot>`
   (`--lock` "without a race condition", X6). One branch per minion, so git's refusal to check out a branch twice (X6) never bites.
4. **Gitignored files the task needs.** `subagents.worktree.include` globs, and a project's `.worktreeinclude` (Claude Code's file, C2), copy
   matching gitignored files (`.env`, local config) into the worktree. Nothing else is copied: build outputs and `node_modules` are rebuilt or
   absent, as Kilo warns (X4).
5. **The session.** The internal `session/new` carries the worktree as `cwd`; each additional directory that lies inside the repository is mapped
   to the same place in the worktree, the rest kept; `tool.Env.Roots` follow (`acpserver/agent.go:1606-1612`), so gobble's confinement keeps
   file tools inside the worktree. gobble's limits gain one rule: a write into the source checkout from a worktree minion is denied ("<path> is in
   the main checkout; this minion works in <worktree>"), and so is a `bash` command whose literal paths or `git -C`, `--git-dir`, `GIT_DIR` or
   `GIT_WORK_TREE` point there (the shell parse's paths, `shellparse.go:21-28`). As in Claude Code, a shell write whose path the text does not
   name is not seen; the worktree makes that harmless, since it lands in the worktree.

   *(2026-11-29, 0076-MADR Amendment 9, R259: not so for the repository's shared git directory. A worktree shares it with the source
   checkout, so a command such as `git config`, or a write under `$(git rev-parse --git-common-dir)`, lands in the user's checkout,
   and what it sets there (`core.fsmonitor`, `core.hooksPath`, hooks) would run in gobble's own `git` runs too. gobble's runs set
   `core.fsmonitor` off and `core.hooksPath` to an empty directory, and that directory is a protected path for every minion.)*

**Merging back. gobble merges, not the minion and not the model**, when the minion ends `completed` or `limited` (R24), before its report is
delivered, so the report states the result:

1. Snapshot the minion's worktree (`T`, commits and uncommitted files alike) and the parent workspace (`P`), both as in creation step 1.
2. `git merge-tree --write-tree --merge-base S P T` (`S` the base snapshot): a merged tree `M`, or a list of conflicts. Nothing is written yet.
3. Clean: take `fsx.Lock` on every path in `P→M` (sorted, as `LockPair` does, `internal/fsx/ops.go:171-187`), check that each still has its
   content in `P` (a compare-and-swap, as `edit` does), and write them all, or none if one moved. Only working-tree files change: never the
   parent's index or HEAD, which stay the user's. A merged path under a protected path is refused whole, and one under a configuration path
   (`AGENTS.md`, `.gobble`) asks the user first, as a write of the parent would (`permission/rules.go:318-347`).
4. Conflict: nothing is written. The worktree is kept and locked; the report says `merge="conflict"` and names up to 20 paths. The parent can
   `resume` the minion (0076 P8): gobble first merges the parent's current state into the worktree, leaving conflict markers in the conflicting
   files, and the minion resolves them with its own context; its next end merges again. The user can also `/agents merge <id>` or
   `/agents discard <id>` (A12's `/agents`).
5. `failed`, `cancelled`, `interrupted`: no merge. The work is kept ("Cleanup" below, item 1).

Several worktree minions merge in the order they finish; each merges against the parent as it is then, with its own base, so a later one sees the
earlier ones' merged changes as "ours".

**Cleanup.**

1. After a clean merge, or when `T` equals `S`: `git worktree remove` and the branch deleted, the snapshot kept as `refs/gobble/minions/<id>`
   for `subagents.worktree.keepDays` (7), so a resume or a regret can rebuild it. After a conflict or a stop: worktree, branch and lock kept;
   `/agents` lists it.
2. A sweep at session close and at gobble's start, under `internal/filelock` so two gobble processes do not sweep at once: a gobble worktree whose
   lock names a dead process and whose state is snapshotted is unlocked and removed; one with unsnapshotted work is snapshotted first; one whose
   lock names a live process is left alone (Claude Code's stale-lock sweep, C2). Snapshot refs older than `keepDays` are deleted.

**Non-git trees, and git trees where a worktree cannot be made.** No copy-based isolation by default (a recursive copy of a large tree costs more
than it saves, and copy-on-write clones are per filesystem). Instead: a writer or exclusive minion that would have needed a worktree **waits**
for the running writers of that tree to end (its progress `Queued`, "waiting for minion <id> to finish writing"), and the start text says why.
Read-only, write-scoped and sole writers run as in a git tree. A later record can add a `subagents.worktree.create` command, as Claude Code's
`WorktreeCreate` hook does for other version control systems (C2), or jj workspaces, as grok-build does.

### 4.3 Ownership and locks for what worktrees do not isolate

One in-process map per root session (`subagent.Claims`), under one mutex, beside the pool. Minions are in-process (O5), so no file or socket is
needed. The parent is a member like any minion.

| Kind | What | Held | When another session meets it |
| :--- | :--- | :--- | :--- |
| **Path claim** (A9 option 1, extended) | a path written by `write`, `edit`, `move`, `delete`, `copy`, `mkdir` in the shared tree; the literal files a `bash` command writes by its text (`shellCommand.writes`, `shellparse.go:24-28`: redirections, `tee`, `cp`, `mv`, `rm`, `sed -i` and kin, `:417-430`); a write-scoped minion's declared globs, from spawn | until the holder ends | refused at once with A9's text, naming the holder; never waited on, so claims cannot deadlock |
| **Artifact lock** | `deps:<dir>` (a command that writes `go.mod`, `go.sum`, `package*.json`, lockfiles: `go get`, `go mod tidy`, `npm install`, `pnpm add`, `cargo add`…); `gen` (`go generate`, `protoc`, `sqlc`, `mockgen`…); `git-index` (`git add`, `commit`, `reset`, `restore --staged`, `checkout`, `switch`, `merge`, `rebase`, `pull`, `stash`, `cherry-pick`); `git-refs` (`branch -d/-D`, `tag`, `gc`, `config`, `worktree`); named resources from `subagents.resources` (a database, a simulator) | for the one call | waits up to `subagents.lockWait` (120 s; a blocking call costs no model tokens), then refuses naming the holder; one call takes its locks in name order and never holds one while waiting for a claim |
| **Tree-wide writer** | a command in the tree-wide command table (`gofmt -w`/`go fmt` over a directory, `golangci-lint --fix`, `prettier --write`, `go generate ./...`, `git checkout`/`reset --hard`/`stash`/`rebase`/`merge`/`pull`, `git commit -a`, `git add -A`) | for the one call | in the shared tree while another writer is active there: refused, "This would rewrite files minion <id> is editing. Run it after <id> ends, or in a worktree minion." In a worktree: allowed, except `git stash` (shared across worktrees, X4, X6): refused with "commit to your branch instead" |
| **Environment** | `TMPDIR` set to `<gobble state dir>/tmp/<minion-id>`; `GOBBLE_MINION_ID`; `GOBBLE_PORT_BASE` = 20000 + 100 × the minion's pool slot | the minion's life; the directory removed at its end | n/a: removes cases 7 and 8 by construction for tools that read them; the coordinator section tells minions to use them |

The tables of commands live in one Go file with a test per entry; an unknown command takes no lock (a shell parse cannot know every tool), which
is why writers that may run in parallel get worktrees rather than relying on the table. Background jobs a minion starts end with its session
(`0005-PLAN-v1-feature-scope.md:436`), so a minion's server never outlives it.

**Cross-process.** Two gobble processes on one repository do not share the map. Worktrees are safe between them (each has its own and the sweep
checks lock owners); shared-tree claims are not. A repository-wide lease through `internal/filelock` (`flock`/`LockFileEx`,
`internal/filelock/doc.go:1-8`) is a follow-up, not part of this design.

### 4.4 Situational awareness: what gobble tells the main agent

gobble keeps a live **workspace map** per root (`subagent.Workspace`): for each minion, its class, placement (shared, or worktree path, branch
and base), claims and locks held, files changed so far (from each tool result's `Diffs`, the same source as R24's `Locations`), and state. The
main agent learns it from text it already receives, so the map costs tokens only when something changes:

1. **The start text** (R25) names the placement: `Minion explore started (session <id>), read-only in the shared tree: <description>.`, `…, in
   worktree gobble/minion/<id>; its changes merge back when it ends.`, `…, in the shared tree, owning internal/cli/**.`, or `…, queued:
   waits for minion <id> to finish writing (this tree is not a git repository).`
2. **Refusals** name the holder and what to do (4.3).
3. **An overlap notice**, once per minion and path, appended to the parent's next tool result: `[gobble] minion <id> has also changed
   internal/cli/view.go in its worktree; its merge may conflict.` It fires when the parent, or a shared-tree minion, writes a path a worktree
   minion has changed since its base, or the reverse.
4. **The report** (R24) gains attributes and a short tail: `<minion_report … workspace="worktree" merge="clean" changed="4">`, then
   `Changed: a.go, b.go, …` (at most 20) and, on conflict, `Conflicts: …` and "Resume it to resolve them." A verify minion's report is stamped
   when the tree changed under it: `Changed by others during this run: …`, so the parent does not trust a test run of a moving tree.
5. **Compaction** (R28): the `<minions>` list keeps each minion's placement and claims.

**The coordinator wording.** For the `### Delegating` subsection of the built-in fallback (R121) and, by the owner's choice, the dotfiles
skill's `## gobble` section (R114 to R119), replacing "one writer per file":

```text
Workspace: gobble places each minion. Research and review minions are read-only and run beside you. A minion
that writes gets its own git worktree when another writer may run at the same time, and gobble merges it
back when it ends; give it `paths` when you know what it will change, and it works in place instead. Run
tests after the coder they test, not beside it. Leave commits, formatters over the whole tree and
dependency changes to one minion or to yourself. When a report says merge="conflict", resume that minion
to resolve it. Do not edit files a running minion owns; gobble refuses it and names the minion.
```

About 110 words, inside R121's 2 KiB with the other three subsections.

### 4.5 How it fits 0076

- **Limits.** No new caps. A worktree is not a pool slot; worktrees on disk are at most the running minions (8 per root, R85) plus kept ones.
  Creating and merging a worktree is gobble's work, not a tool call, so it does not count toward the 50 (R90).
- **Permissions and the ceiling.** Unchanged: the ceiling (R94) and the shared rules engine (R47) apply in a worktree as in the shared tree. A
  worktree narrows `Roots`; it never widens them. A14 (grants not inherited) is unaffected. The merge-back is gobble writing the minion's already
  approved changes into the parent's tree, and it meets gobble's limits there (4.2 step 3). A plan-mode parent's minions are read-only and never
  get a worktree.
- **Depth 2.** A depth-1 minion's workspace is the "parent workspace" for its own minions: the same classification, worktrees made from its
  worktree's state, merges into it. Claims are per root, so a depth-2 shared-tree writer cannot clobber its grandparent.
- **Delivery (R83, R98).** The merge runs before the report is queued; a parent turn that waits for its minions (R83) sees merged files.
- **Cost and tokens.** Worktrees, snapshots and merges cost CPU, disk and a few hundred milliseconds to seconds of `git`, not model tokens. The
  `minion` schema gains `isolation` and `paths` (about 70 tokens, in the session-stable cached description, R14). Start texts grow by about
  15 tokens, reports by up to about 80. Avoided conflicts save whole minion runs, the most expensive failure in the token priority.
- **ACP.** In spec mode the announcement's `cwd` is the worktree's absolute path and `additionalDirectories` the mapped list, explicit rather
  than inherited, since the cwd differs (W10's "every path **MUST** be absolute"; `SubagentUpdate.Cwd` and `.AdditionalDirectories` are
  `Patch` fields, acp-go-sdk2 `types_gen.go:18455`, `:18469`). A resume that rebuilds a removed worktree at a new path sends a `subagent_update`
  patching `cwd`. `_meta.gobble.minion` gains `workspace` `{kind, path, branch}`; fallback clients see the placement in the progress title.
  Terminals forwarded for a minion carry the worktree as cwd (ACP-30 already sets the minion's cwd). File reads and writes in a worktree use
  gobble's own filesystem, not the client's `fs` methods (R21 forwards them today): the client's buffers are the user's checkout, and a
  worktree outside the project can be refused by a client.
- **Records touched.** MADR R81 (worktree isolation moves in scope), line 402 (`isolation` supported), R121's wording, A9 (ruled as this
  design's claims), and the PLAN lines 55, 658, 2026 and the risk-register row "A second writer races a minion on one file"; P7 grows by two
  phases (4.8).

### 4.6 What it does not solve

Semantic conflicts that merge cleanly (two minions each adding a function of one name in different files) surface at the next build, not at
merge; the parent's verify step catches them. Writes a shell command makes without naming them, in the shared tree, are not claimed: worktrees
for concurrent writers make that safe; a sole shared-tree writer has no one to race. External state (a remote database, a cloud resource) is
only as safe as `subagents.resources` names it.

### 4.7 Windows notes

- **Path length.** Worktrees live under the state directory (`%LOCALAPPDATA%\gobble\worktrees\<8 hex>\<minion id>`), short, and gobble's own
  `git` runs pass `-c core.longpaths=true`.
- **Removal.** A file held open (an editor, a scanner, a dying background job) makes `git worktree remove` fail: retry three times with
  backoff, then keep it for the sweep; never `--force` over unsnapshotted work. Deletion never follows a junction or directory symlink (Claude
  Code: "If a folder inside the worktree is a link to somewhere else … Claude Code deletes only the link", C2).
- **Case and spelling.** Claims are keyed by the real path, case-folded, as `fsx.Lock` already keys locks (`internal/fsx/lock.go:51-58`).
- **Line endings.** Snapshots and merges go through git blobs, so `core.autocrlf` and attributes apply alike on both sides; `edit`'s per-line
  endings (0037-MADR D8) are untouched.
- **Ports.** Hyper-V and WSL reserve port ranges on Windows; the port base should come from a range checked free at spawn rather than a fixed
  20000.
- **Locks.** The sweep's lock is `internal/filelock`'s `LockFileEx`; the PowerShell tool gets the cwd check only, as in Claude Code (C1).

### 4.8 Phasing within 0076

P7 builds A9's claims today. The design adds two phases after it: **P7b** (classification, claims extended to globs, shell writes and artifact
locks, tree-wide refusals, environment; no git) and **P7c** (worktrees: snapshot, creation, confinement, merge-back, resume rebasing, sweep,
ACP fields, the notices). P7b alone already closes cases 3, 4, 5, 6 (shared tree) and 7, and eases 8 (a port base the minion must use); P7c closes 1, 2 and 10 for
parallel writers. Sizes:
P7b about 600 lines of Go and 900 of tests; P7c about 900 and 1,300.

## 5. Options for the owner

1. **Classify, isolate concurrent writers automatically, lock the rest, and merge back (Recommended).** Section 4 as written: the four classes;
   a worktree for a writer that may run beside another writer in one git codebase; claims, artifact locks and tree-wide refusals in the shared
   tree; gobble's three-way merge, all or nothing, conflicts resolved by resuming the minion; non-git writers serialized. Cost: the largest build
   (P7b and P7c, about 1,500 lines of Go and 2,200 of tests); a git 2.38 floor for worktrees, below which writers serialize; disk for up to 8
   worktrees per root; a few seconds per isolated spawn on a large repository.
2. **Claims and sequencing; worktrees only when asked, merged by the parent.** P7b only, plus `isolation: worktree` honoured from a definition
   or call, with the worktree's path and branch returned for the parent to merge with `bash` and `git`, as qwen-code and grok-build return them.
   Concurrent undeclared writers in one tree wait for each other. Cost: parallel coding on one codebase runs one writer at a time unless the
   model asks for a worktree; merges cost model turns and tokens and are as careful as the model is; about 800 lines of Go.
3. **A worktree for every writing minion, always.** Claude Code's `isolation: worktree` as the default for every writer in git, gobble merging
   back as in option 1; no shared-tree writers, so no claims beyond A9 for the parent; non-git writers serialized. Cost: a checkout and a merge
   for every writer, even one whose parent waits; conflicts found only at merge, never prevented at the call; tree-wide commands and lockfiles
   meet at merge as conflicts; about 1,100 lines of Go.

### 5.1 Proposed MADR rows for option 1

Numbered WS1 to WS30 here; the MADR's next amendment gives them R numbers. Each test takes the `_0076` suffix and the PLAN's row tags; each plant
is one production change on a scratch clone, caught by its own row's test.

| Row | Condition | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- |
| WS1 | the effective tools hold no writer and no shell, or the ceiling is `plan` | read-only: shared tree, no claims, no merge | `TestMinionClassify_0076/read_only` | PLWS1: `explore` classed writer |
| WS2 | `paths` declared on the call or in the definition | write-scoped: shared tree, claims on the globs from spawn; a write outside them refused "outside this minion's declared paths" | `TestMinionClassify_0076/write_scoped`, `TestMinionClaims_0076/outside_declared_refused` | PLWS2: declared paths not enforced |
| WS3 | a writer without `paths`, in git, while another writer may run in the same codebase (a running or queued writer minion, a batch with a second writer, or a background call while the parent is not in `plan`) | a worktree | `TestMinionPlacement_0076/concurrent_writer_worktree`, `…/batch_two_writers`, `…/background_parent_counts` | PLWS3: the parent never counted |
| WS4 | a sole writer (foreground, no other writer in the codebase) | shared tree with claims | `TestMinionPlacement_0076/sole_writer_shared` | PLWS4: always a worktree |
| WS5 | `isolation: worktree` or `shared` on the call or definition | that placement; the call's value over the definition's; `shared` still takes claims | `TestMinionPlacement_0076/explicit` | PLWS5: the definition beats the call |
| WS6 | the brief, name or description matches a heuristic group | escalates only (writer to exclusive; verify and docs marks); never lowers a class | `TestMinionClassify_0076/heuristics_escalate_only` | PLWS6: a match lowers writer to write-scoped |
| WS7 | a worktree is due in a non-git tree, a bare repository, git below 2.38 or a submodule | the minion waits for the tree's running writers, progress `Queued`; the start text says why | `TestMinionPlacement_0076/non_git_waits` | PLWS7: runs at once in the shared tree |
| WS8 | worktree creation fails | as WS7, with the reason logged; never the shared tree unprotected | `TestMinionPlacement_0076/create_fails_waits` | PLWS8: falls back to the shared tree |
| WS9 | a worktree is made | its base is a snapshot commit of the parent workspace (tracked and untracked, not ignored) through a temporary index; the parent's index, HEAD, refs and stash unchanged | `TestMinionWorktree_0076/base_includes_dirty`, `…/parent_untouched` | PLWS9: base is HEAD |
| WS10 | the same | at `<state>/worktrees/<repo-id>/<minion-id>`, branch `gobble/minion/<minion-id>`, created with `--lock` and the reason `gobble <pid> <root>`; `subagents.worktree.include` and `.worktreeinclude` copy matching gitignored files only | `TestMinionWorktree_0076/location_branch_lock`, `…/include_ignored_only` | PLWS10: created inside the repository |
| WS11 | gobble's own `git` runs | argument lists, `GIT_*` cleared, repository hooks and filter drivers not run | `TestMinionWorktree_0076/no_repo_hooks` | PLWS11: a repo hook runs |
| WS12 | a worktree minion writes into the source checkout, or runs `git -C`, `--git-dir`, `GIT_DIR` or `GIT_WORK_TREE` pointing there | denied by gobble's limits, naming the worktree | `TestMinionWorktree_0076/source_checkout_refused` | PLWS12: Roots keep the parent's cwd |
| WS13 | a worktree minion ends `completed` or `limited`, and `merge-tree` is clean | every changed path written into the parent's tree under its lock, all or none, each checked unchanged since `P`; never the index or HEAD; report `merge="clean"` | `TestMinionMerge_0076/clean`, `…/atomic_when_parent_moves`, `…/index_untouched` | PLWS13: paths applied one by one, partial on a move |
| WS14 | `merge-tree` reports conflicts | nothing written; worktree kept and locked; report `merge="conflict"`, up to 20 paths, "Resume it to resolve them." | `TestMinionMerge_0076/conflict_writes_nothing` | PLWS14: theirs overwrites |
| WS15 | a merged path is protected or a configuration path | protected: the whole merge refused; configuration: the limit's question before any write | `TestMinionMerge_0076/limits_apply` | PLWS15: the merge skips the limits |
| WS16 | `resume` on a kept or conflicted worktree minion | gobble merges the parent's current state into the worktree first, markers left in conflicting files; the run ends with a fresh merge | `TestMinionMerge_0076/resume_rebases` | PLWS16: resume without the rebase |
| WS17 | a worktree minion ends `failed`, `cancelled` or `interrupted` | no merge; snapshot to `refs/gobble/minions/<id>`; worktree kept | `TestMinionMerge_0076/stop_keeps_no_merge` | PLWS17: merged on cancel |
| WS18 | after a clean merge, or no change | worktree removed, branch deleted, snapshot ref kept `keepDays` (7) | `TestMinionWorktreeSweep_0076/clean_removed_ref_kept` | PLWS18: ref deleted with the worktree |
| WS19 | the sweep at close and start | under `internal/filelock`; dead-owner worktrees snapshotted then removed; live-owner ones left; refs past `keepDays` deleted; never one with unsnapshotted work | `TestMinionWorktreeSweep_0076/dead_owner`, `…/live_owner_left`, `…/unsnapshotted_snapshotted_first` | PLWS19: sweep removes unsnapshotted work |
| WS20 | a second session writes a path claimed in the shared tree | A9's refusal naming the holder; reads free; released when the holder ends | A9's `TestMinionWriteOwnership_0076/*` | PLA9 |
| WS21 | a `bash` command whose text names files it writes, in the shared tree | those files claimed as a `write` would | `TestMinionClaims_0076/bash_literal_writes` | PLWS21: shell writes ignored |
| WS22 | a call in the artifact table while another holds that lock | waits up to `lockWait` (120 s), then refuses naming the holder; locks in name order; never held while waiting for a claim | `TestMinionArtifactLocks_0076/wait_then_refuse`, `…/ordered_no_deadlock` (bounded) | PLWS22: locks unordered (the bounded test times out) |
| WS23 | a tree-wide writer in the shared tree while another writer is active there | refused with the text of 4.3 | `TestMinionArtifactLocks_0076/tree_wide_refused` | PLWS23: allowed |
| WS24 | `git stash` in a worktree minion | refused, "commit to your branch instead"; ref-wide commands take `git-refs` | `TestMinionArtifactLocks_0076/stash_in_worktree` | PLWS24: stash allowed |
| WS25 | any minion starts | `TMPDIR`, `GOBBLE_MINION_ID`, `GOBBLE_PORT_BASE` set for its tools; its temp directory removed at its end | `TestMinionEnv_0076` | PLWS25: the parent's `TMPDIR` kept |
| WS26 | a minion starts, ends, overlaps or is refused | the start text, report attributes and tail, overlap notice (once per minion and path) and verify stamp as 4.4 says | `TestMinionAwareness_0076/start_text`, `…/report_tail`, `…/overlap_once`, `…/verify_stamp` (goldens) | PLWS26: the overlap notice repeats every call |
| WS27 | spec mode, a worktree minion | `subagent_update.cwd` the worktree's absolute path, `additionalDirectories` the mapped absolute list, `_meta.gobble.minion.workspace`; a rebuilt worktree patches `cwd` | `TestMinionSpecMode_0076/worktree_cwd`, `…/rehydrate_patches_cwd` | PLWS27: the parent's cwd announced |
| WS28 | a worktree minion's file tools | gobble's own filesystem, never the client's `fs` methods; terminals forwarded with the worktree cwd | `TestMinionForwardsFS_0076/worktree_local_fs` | PLWS28: worktree reads sent to the client |
| WS29 | a depth-2 minion | its parent minion's workspace is its parent workspace; same rules; merges land there | `TestMinionPlacement_0076/depth2_in_parent_worktree` | PLWS29: depth 2 merges into the root's tree |
| WS30 | Windows | removal retried three times with backoff, then kept for the sweep; links deleted, not followed; `core.longpaths` on gobble's git runs; claims case-folded | `TestMinionWorktreeSweep_0076/windows_busy_file` (Windows host), `TestMinionClaims_0076/case_folded` | PLWS30: a junction followed on removal |

Settings (mechanical, a row in the record's settings table): `subagents.isolation` (`auto`, `worktree`, `shared`; default `auto`; `shared`
turns worktrees off without a build), `subagents.worktree.root`, `.include`, `.keepDays` (7), `subagents.lockWait` (120 s),
`subagents.resources` (named locks).

## 6. Not verified, and gaps

- No harness was run; behaviours are from source and docs. grok-build's `x.ai/git/worktree/apply` was read in its server code; its client flow
  was not traced. Claude Code's subagent worktree branch name is not stated on the pages read (C1 says only the base); `worktree-<name>` is the
  `--worktree` session's (C2).
- qwen-code's agent worktree branch is inferred from `worktreeBranchForSlug` (`gitWorktreeService.ts:37-38`) and the `agent-<7hex>` slug; the
  call path through `createUserWorktree` was read in part.
- goose's docs pages at `block.github.io` returned 404 and `goose-docs.ai/docs/guides/subagents` returned an empty page; goose's guidance here is
  from its source and two pages a search summarized (X3).
- opencode's dev docs say nothing of parallel edits or worktrees (X2); its legacy `task` tool was not reread.
- Whether `go get` and `npm install` hold their own locks on `go.mod` or `node_modules` was not checked; the design locks them regardless.
- The size estimates in 4.8 and section 5 are judgements from 0076-PLAN's phase sizes, not measurements. No gobble code was built for this
  report; `git merge-tree --merge-base` was read from `git merge-tree -h` only.
- The cross-process lease (4.3) and a non-git isolation command (4.2) are named as follow-ups, not designed.

## 7. Sources

**gobble** (`c62ba0b`): `tool/builtin/edit.go:28`, `:35-71`; `tool/builtin/write.go:18-47`; `tool/builtin/fileops.go:160`, `:190`, `:223`;
`tool/builtin/paths.go:15-48`; `tool/builtin/shell.go:86`, `:281-292`; `tool/builtin/shellparse.go:12-28`, `:345-357`, `:417-430`;
`tool/tool.go:40-54`, `:134-151`; `internal/fsx/lock.go:22-58`; `internal/fsx/ops.go:171-187`; `internal/filelock/doc.go:1-8`;
`permission/rules.go:163`, `:318-376`; `acpserver/agent.go:295`, `:629`, `:1416-1449`, `:1606-1612`.

**gobble records**: [0076-MADR-minion-sub-agents-on-any-model-over-in-process-acp.md](../decisions/0076-MADR-minion-sub-agents-on-any-model-over-in-process-acp.md)
`:110-122`, `:338-345`, `:402`, `:408-433`, `:546-612`, `:858`, `:1193`;
[0076-PLAN-minion-sub-agents-on-any-model-over-in-process-acp.md](../decisions/0076-PLAN-minion-sub-agents-on-any-model-over-in-process-acp.md)
`:55`, `:416`, `:564-573`, `:658`, `:671`, `:1316-1366`, `:1976-2029`;
[0075-REPORT-subagents-design-and-scope.md](0075-REPORT-subagents-design-and-scope.md) `:141-180`, `:594`;
[0005-PLAN-v1-feature-scope.md](../decisions/0005-PLAN-v1-feature-scope.md) `:436`;
[0037-MADR-hardening-integrity-and-performance.md](../decisions/0037-MADR-hardening-integrity-and-performance.md) (D2, D3, D8).

**acp-go-sdk2** (`4fd5628`): `types_gen.go:18447-18475`.

**codex** (`065e18b040`, under `codex-rs/`): `prompts/src/multi_agent_instructions.rs:15-19`, `:98-101`; `core/src/agent/role.rs:330-355`;
`core/src/agent/child_config.rs:108`, `:190`, `:213-239`; `worktree/src/lib.rs:27-130`, `:284-327`; `worktree/src/paths.rs:13-45`;
`worktree/src/settings.rs:12-16`; `tui/src/managed_worktree_tools.rs:1`, `:133-196`; `apply-patch/src/file_update.rs:81`, `:156`.

**grok-build** (`2bdd1d6a63`, under `crates/`): `common/xai-tool-types/src/task.rs:62-100`, `:303-321`, `:1288-1315`;
`codegen/xai-grok-shell/src/agent/subagent/handle_request.rs:632`, `:648-738`, `:2434-2530`; `codegen/xai-grok-shell/src/agent/subagent/mod.rs:1398-1415`,
`:1726-1744`; `codegen/xai-grok-workspace/src/worktree/mod.rs:1590-1660`, `:2609-2663`; `codegen/xai-grok-workspace-types/src/rpc/worktree.rs:358-368`;
`codegen/xai-grok-pager/docs/user-guide/16-subagents.md:109`, `:140`, `:155-157`, `:256-264`.

**qwen-code** (`36fc21f5d8`, under `packages/core/src/`): `tools/agent/agent.ts:296-323`, `:398-408`, `:957-966`, `:1099-1101`, `:1328-1340`,
`:3540-3600`; `services/gitWorktreeService.ts:33-38`, `:795-830`, `:1789-1825`, `:3020-3118`; `services/worktreeCleanup.ts:45-70`;
`tools/priorReadEnforcement.ts:32-56`; `tools/write-file.ts:496-520`; `skills/bundled/coordinate/SKILL.md:3`, `:23-47`.

**Kilo** (`6d09546fb0`, under `packages/`): `opencode/src/tool/task.ts:40-52`; `opencode/src/tool/edit.ts:62-70`;
`opencode/src/kilocode/agent-manager/protection.ts:1-8`; `opencode/src/kilocode/worktree-family.ts:7-30`;
`kilo-docs/pages/automate/agent-manager.md:28-80`, `:108-147`; `kilo-docs/pages/automate/agent-manager-workflows.md:40-45`, `:112-150`,
`:181-234`.

**opencode** (`2204311ec6`, under `packages/core/src/`): `tool/plugin/subagent.ts:17-57`; `file-mutation.ts:40-54`, `:109-132`;
`tool/plugin/edit.ts:363`; `tool/plugin/patch.ts:80-82`; `worktree.ts:95-106`, `:263-277`.

**goose** (`c546eaa1cd`): `crates/goose/src/agents/platform_extensions/summon.rs:510-547`, `:1511-1527`.

**pi** (`356d346e48`): `README.md:19`; `packages/coding-agent/examples/extensions/subagent/index.ts:38-39`, `:328-337`, `:583-606`;
`apps/p2/plugins/subagents/tools.ts:3`, `:319-338`, `:378-394`; `apps/p2/plugins/subagents/contract.ts:43`.

**Tools on this Mac**: `git merge-tree -h` (git 2.56.0); `go help cache` (go1.27.4).

**Web** (read 2026-11-28):

- C1 <https://code.claude.com/docs/en/sub-agents>
- C2 <https://code.claude.com/docs/en/worktrees>
- C3 <https://code.claude.com/docs/en/agent-view> (section "How file edits are isolated")
- C4 <https://code.claude.com/docs/en/agents.md>
- C5 <https://code.claude.com/docs/en/agent-teams>
- C6 <https://raw.githubusercontent.com/anthropics/claude-code/v2.1.212/CHANGELOG.md> (found by search; not read in full)
- X1 <https://learn.chatgpt.com/docs/agent-configuration/subagents> (redirected from <https://developers.openai.com/codex/multi-agent>)
- X2 <https://opencode.ai/docs/agents/>
- X3 <https://goose-docs.ai/docs/tutorials/subagents> and <https://goose-docs.ai/blog/2026/05/05/goose-as-conductor/> (through a search summary)
- X4 <https://kilo.ai/docs/automate/agent-manager>, with its source pages in the Kilo checkout
- X5 <https://qwenlm.github.io/qwen-code-docs/en/users/features/worktree/> and <https://qwenlm.github.io/qwen-code-docs/en/users/features/sub-agents/> (through a search summary)
- X6 <https://git-scm.com/docs/git-worktree>

## 8. Addendum (2026-11-28): the shared task engine

The owner's choice, relayed by the coordinator, quoted exactly:

> "Option 1, with caveats. We need to implement a shared task engine, so 2 minions can never work on the same write task at the same time. Minions can then, when their initial task is complete, be instructed to retrieve a new task from the shared task list. The main agent builds the shared task list or mailbox before starting minions. Evaluate this concept."

And the owner's second ruling, as relayed: the "worktrees are the owner's alone" lines are superseded for gobble's product, so gobble may make
worktrees for minions; the owner's own harness rule for agents in his sessions is unchanged.

**Verdict.** The concept is sound and is the field's own answer for parallel writers: Claude Code's agent teams and qwen-code's teams both run
on a shared task list with atomic claims, dependencies and a mailbox (8.1). It is better than option 1 alone in one way that matters: the unit
of conflict becomes the *task's declared write-set*, known before anything runs, instead of whatever a minion happens to write. Two tasks whose
write-sets overlap are never in progress together, so worktrees are left for the writers that cannot be separated, which is what the owner
asked. Three parts of the concept need a design decision, made below: what the 50-tool-call cap counts once a minion works task after task
(8.2.7), how a long-lived minion stays cheap (8.2.8), and how a wrong write-set is caught (8.3). Recommended: option (a) of 8.4.

### 8.1 Prior art

| Tool | Task list and states | Claim (two workers, one task) | Dependencies | Hand-off and mailbox | Write conflicts |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **Claude Code agent teams** | "Tasks have three states: pending, in progress, and completed"; stored at `~/.claude/tasks/{team-name}/` (C5) | "Task claiming uses file locking to prevent race conditions when multiple teammates try to claim the same task simultaneously"; the lead assigns, or "after finishing a task, a teammate picks up the next unassigned, unblocked task on its own" (C5) | "A task can also depend on other tasks and shows as blocked … Teammates don't self-claim a blocked task"; finishing one "unblocks the dependent tasks" (C5) | a JSON mailbox per agent, `~/.claude/teams/{team-name}/inboxes/{agent-name}.json`; an idle teammate notifies the lead "and includes its final answer"; a message from another agent cannot approve a permission (C5) | none in the engine: "Two teammates editing the same file leads to overwrites. Break the work so each teammate owns a different set of files"; teams are not put in worktrees (C4, C5); known limit: "Task status can lag" (C5) |
| **qwen-code teams** | `pending`, `in_progress`, `completed`, one JSON file per task (`packages/core/src/agents/team/tasks.ts:7-19`; `agents/team/types.ts:104-124`) | `claimTask` under a per-file mutex plus a cross-process file lock; claims only `pending`, unowned tasks; an optional busy check keeps one task per agent, serialized per agent (`tasks.ts:917-990`); updates take expected owner and status as a compare-and-swap (`tasks.ts:364-385`, `:404-462`) | `blocks` and `blockedBy`, mirrored; completion unblocks dependents (`tasks.ts:495-519`); self-edges and cycles refused (`tools/task-update.ts:59-66`, `:289-301`, `:347`) | idle teammates auto-claim the first unblocked task and get it as a prompt (`agents/team/TeamManager.ts:2160-2200`, `:2297-2330`); a file mailbox per agent for control messages (`agents/team/mailbox.ts:7-25`); a crashed teammate's tasks go back to pending (`tasks.ts:1046-1050`; `TeamManager.ts:1849-1850`) | none: read-only teammates by default and one worktree-pinned writer (`skills/bundled/coordinate/SKILL.md:23-47`) |
| **Kilo** | none for sub-agents | n/a | n/a | Kilo Swarm `board_post`/`board_read`: "Stored only. This does not confirm delivery, reading, or action, and does not wake recipients"; reset by revision, conflict when stale (X4) | prompt guidance (section 3) |
| **codex** | none | n/a | n/a | V2 `send_message` ("Does not trigger a new turn"), `followup_task` (triggers a turn if idle), `wait_agent` on a mailbox (`codex-rs/core/src/tools/handlers/multi_agents_spec.rs:228-331`); a shared message-board crate (`codex-rs/message-board/src/lib.rs:1-4`) | ownership by prompt (`core/src/agent/role.rs:353-354`) |
| **grok-build** | none | n/a | n/a | `send_subagent_message` with `steer` or `queue` delivery (`xai-grok-tools/src/implementations/grok_build/send_subagent_message.rs:49-62`) | worktrees on request (section 3) |
| **pi p2** | none | n/a | n/a | a team tool: `send` to "parent" or a sibling, as a question or a note, waking an idle receiver (`apps/p2/plugins/subagents/tools.ts:672-680`) | none |
| **opencode, goose** | none | n/a | n/a | a follow-up to a running child "joins its current run" (opencode `packages/core/src/tool/plugin/subagent.ts:53-57`); goose resumes a finished delegate (`summon.rs:536`) | prompt guidance |

**What the prior art settles.** Claims are atomic check-and-set on `pending` and no owner (both tools); a worker holds one task at a time
(qwen-code's busy check); blocked tasks are never claimed; a dead worker's tasks return to `pending`; cycles are refused when an edge is added;
messages between agents carry no authority. **What none of them has**: a write-set on the task, so the engine itself never lets two
overlapping writers run at once. That is the owner's caveat, and gobble's addition.

### 8.2 A design for gobble's task engine

**8.2.1 Data model** (package `subagent`, pure, beside `Classify`):

```go
// Task is one unit of minion work on a root's list.
type Task struct {
    ID, Title, Brief string   // ID is short and stable ("t1"); Brief is the minion's prompt
    Agent, Model     string   // optional, as the minion call's (O4 precedence)
    Writes           []string // globs relative to the root's cwd; empty: a read task; "**": the whole tree
    Deps             []string // task IDs that must be done first
    Class            Class    // from Classify over the brief, the agent's tools and Writes
    State            TaskState // pending, blocked, in_progress, done, failed, cancelled
    Owner            string   // the minion session id while in_progress
    Attempts         int
    Result           string   // the report's text, bounded as R24's
    Changed          []string // paths the run changed (Diffs, merge result)
    Usage            llm.Usage // this task's share of its minion's usage
    Snapshot         string   // refs/gobble/minions/<id> when a worktree run stopped
}

// Board is one root's list: a mutex, the tasks, and the append-only log it writes through.
type Board struct{ /* … */ }

func (b *Board) Plan(tasks []Task) (Schedule, error)    // validates, refuses cycles, returns waves
func (b *Board) Claim(minion string, can Capability) (*Task, error) // atomic: the next eligible task
func (b *Board) Done(minion, id string, r Result) error
func (b *Board) Release(minion string, why string)      // the minion ended without Done
func (b *Board) Widen(minion, id string, globs []string) error
```

*Eligible* means: `pending`; every dependency `done`; its write-set overlaps no `in_progress` task's write-set; the claimant can do it (a
read-only minion takes only read tasks, R51 and R94's ceiling); and its placement matches the claimant's (8.2.6). Overlap is decided
conservatively: two globs overlap when one's literal prefix (the path before its first wildcard) is a prefix of the other's, or either is
`**`. A false overlap only serializes two tasks; it never lets two writers race.

**8.2.2 Atomic claims and restarts.** One `sync.Mutex` per board; `Claim`, `Done`, `Release` and `Widen` check and change under it, so two
minions can never take one task and two overlapping tasks can never both be `in_progress`. Minions are in-process (O5), so no file lock is
needed; qwen-code's two-tier lock (`agents/team/board-lock.ts:8-23`) exists because its teammates are processes. Each change is then appended to
the **root's** session file as a custom entry `gobble.task` `{op, id, …}` under the parent's append lock (as the MADR's "Locks" bullet does for
the parent's entries), before the call returns. On `session/load` or a restart the board is rebuilt by replaying those entries; a task left
`in_progress` whose owner is not a live minion (they end with the process, R67) goes back to `pending` with `Attempts` raised and a note
"interrupted", or to `failed` at its third attempt. No lease or heartbeat is needed: gobble knows when a minion ends (`Run.Done`).

**8.2.3 The mailbox.** Three channels, each one gobble already half has:

- *Main agent → minion*: A10's steering (a `resume` on a running minion reaches its steering queue at its next step).
- *Minion → main agent*: the report (R24, R83) and, with tasks, each `task_done` result, queued for the parent as one message per finished
  task, so the parent can unblock or re-plan before the minion ends.
- *Minion → minion*: only along the dependency graph. A task's result is put into the brief of every task that depends on it when that task is
  claimed (the hand-off), and a minion may send one bounded note (`task_note`, at most 2 KiB, at most 5 per task) to the owner of a task it
  depends on or that depends on it. Free-form chatter between siblings is left out: it costs tokens on both sides and nothing in the owner's
  concept needs it.

ACP: in spec mode each note and each hand-off is a `session_message` with the sender's and the recipient's session ids in the recipient's
transcript, the form 0076-PLAN's A1 already uses for the brief and the report (`0076-PLAN-minion-sub-agents-on-any-model-over-in-process-acp.md:401-402`,
`:462-470`). In fallback nothing new is sent; the note appears in the line CLI's minion block.

**8.2.4 Building the list.** A new parent tool, `task_plan`, takes the whole list in one call (one model call, one cached schema):
`[{id, title, brief, agent?, model?, writes, deps}]`. gobble refuses the call, naming what is wrong, on a duplicate id, an unknown dependency,
a cycle (naming its path), a write-set outside the session's roots, or a list over `subagents.tasks.max` (40). On success it returns the
schedule in a few lines: the waves (tasks that can run together), each task's class and placement, and the overlaps that will serialize
tasks. The parent then starts minions with `minion` and `tasks: true`; gobble hands each new minion its first eligible task at spawn, so the
claim is atomic and the model does not choose which. `task_list` (deferred, found by `tool_search`) shows the board; `task_update` lets the
parent edit, cancel, re-plan or widen a pending task.

**8.2.5 Pulling the next task.** The minion gets one tool, `task_done {id, status, summary}`: it marks the task done (or failed) and, in the
same call, claims the next eligible task and returns its brief, with its dependencies' results; or "No task is ready for you. End your turn
with a short report." Done and claim in one call saves a model turn per task. The parent can still assign a task to a named minion through
`task_update {owner}` while it is pending. A minion that ends without `task_done` releases its task (8.3).

**8.2.6 Write-sets, claims and worktrees.** A claimed task's write-set becomes the minion's claims (section 4.3): a write inside it proceeds;
a write outside it is refused, "outside task t3's write-set (internal/cli/**); widen it with task_widen or report it", where `task_widen`
succeeds only when the new globs overlap no `in_progress` task, under the board's mutex. Placement follows section 4.1 per task: a task with
a declared write-set runs in the shared tree, since the engine already keeps overlapping tasks apart; a task whose write-set is `**`, or a
writer the parent asks to run beside an overlapping one with `isolation: worktree`, gets a worktree. A minion pulls only tasks of its own
placement; after a clean merge, a worktree minion's worktree is reset to a fresh snapshot of the parent before its next task.

**8.2.7 Limits.**

- *4 per level and the queue cap.* Tasks are not spawns: a board holds up to 40 tasks; only running minions take pool slots (R85), and only
  minions waiting for a slot count against the queue cap of twice the pool (the owner's B2 ruling, as relayed). Pulling takes no slot.
- *Depth 2.* The board is the root's. Only the root's main agent plans; depth-1 minions claim and may start depth-2 helpers for their own task
  (R87), which inherit its write-set as their claims and never see the board.
- *The 50-tool-call cap.* Proposed here as **50 per task run, with at most `subagents.tasks.perMinion` (5) tasks per minion**. Reason: without
  pull, each task would get a fresh minion with its own 50 (O10); pull must not give a task more, and does not, since the count restarts only
  at a claim and the board holds a finite list the parent wrote. The per-minion task cap bounds one session's log and context. This changes
  the wording of R34 and R90 ("per minion" becomes "per task run; a minion without tasks has one"), which is the owner's to rule (8.4).
- *Cost roll-up.* Unchanged per minion (O11, R64): one `usage` entry at the minion's end. Each task records its share (the minion's usage
  between claim and done) for `/usage`'s breakdown by task; shares are views of the minion's total, never added to it.

**8.2.8 Permissions, tokens, display.**

- *Permissions and the ceiling.* The task tools change no file and ask nothing; they are gobble's bookkeeping. A task never raises a minion's
  ceiling: a write task is not eligible for a read-only minion, and a minion whose live ceiling drops to `plan` (R94) can finish but not claim
  a write task. A note or a result from another minion is framed as another model's output and approves nothing (R24's framing, R128).
- *Tokens: long-lived minions without growing context.* At each `task_done`, gobble resets the minion's working history to its system prompt,
  a one-line list of its finished tasks, and the next brief, with no model call (the results are already on the board). The minion keeps its
  warm, cached prefix (A13) and starts each task small, so pulling costs less than a fresh minion per task and never more. A task whose brief
  says it continues the previous one (`deps` on a task the same minion did) keeps its history instead.
- *The coordinator wording* (R121's `### Delegating` and the dotfiles `## gobble` section), replacing 4.4's draft:

  ```text
  For three or more related tasks, or any two that write, plan them first with task_plan: give each
  task the files it will change (writes) and what it waits for (deps). Then start minions with
  tasks: true; gobble gives each a ready task, never two overlapping writers at once, and minions
  pull the next task themselves. Results flow to dependent tasks. Read-only work needs no plan.
  ```

- *The line CLI.* A task board block, printed whole on each change under the per-speaker rules (R101, R109): `── tasks 3/7 ──`, then one row per
  task, `✓ t1 api types`, `▶ t2 handlers · minion a1b2 · shared tree`, `⏸ t4 docs · waits t2`, `· t5 tests`; `/tasks` reprints it.
  Other clients see the board as the content of the `task_plan` call, refreshed by `tool_call_update`, which every client renders (O12's
  fallback form).

### 8.3 Risks and failure modes

| Risk | What happens | Handling |
| :--- | :--- | :--- |
| A stuck claim | a task `in_progress` forever | a claim lives only as long as its minion; the minion ends (completed, limited, cancelled, failed) and `Release` runs; the caps (50 per task) and cancel bound a live one; no timer needed |
| A minion crashes mid-task | the process or the minion ends without `task_done` | `Release`: the task back to `pending`, `Attempts` raised, the stopped run's report and, in a worktree, its snapshot ref recorded on the task; `failed` at the third attempt |
| A dependency cycle | nothing ever becomes eligible | refused in `task_plan` and `task_update`, naming the cycle, as qwen-code does (`tools/task-update.ts:59-66`) |
| A main agent never builds a list | minions run as section 4 describes | each `minion` call without `tasks` is an implicit one-task board with the call's `paths` as its write-set, so the same overlap rule applies to every writer; the coordinator text asks for a plan from three tasks |
| A write-set declared wrongly | a minion writes outside it | file tools and the shell's literal writes are refused outside the set (8.2.6); in a git tree, gobble compares `git status --porcelain` before and after each `bash` call and records paths changed outside the set, marking the task `suspect` in its result and refusing other tasks' claims on them; in a worktree, paths outside the set hold the merge until the parent widens the task |
| A task too large for one run | the run hits 50 tool calls | the task ends `limited` (R90) with its report; the parent splits it with `task_update` |
| Every ready task overlaps a running one | minions idle at `task_done` | they end with "No task is ready", freeing slots; gobble starts no minion for a task that cannot run |
| The board grows past its cap | a runaway plan | `task_plan` refused over 40 tasks, by setting |

### 8.4 Options for the owner

1. **(a) A full task engine with pull (Recommended).** 8.2 as written: `task_plan`, `task_list`, `task_update` for the parent; `task_done`,
   `task_widen` and `task_note` for minions; write-set scheduling, atomic in-process claims persisted as `gobble.task` entries, hand-off of
   results to dependents, history reset at each task, the board in the CLI; option 1's classification, claims and worktrees kept, worktrees now
   rare. Cost: about 1,100 lines of Go and 1,600 of tests over option 1 (a phase P7d after P7b and P7c); six tool schemas (about 450 tokens; the
   parent's two non-deferred ones in its cached prefix); the R34 and R90 wording changes to "per task run".
2. **(b) A parent-assigned list without pull.** The same board, write-sets, dependencies, persistence and hand-off; no minion task tools:
   gobble itself starts a fresh minion for each task as it becomes eligible, within the pool. Cost: about 750 lines; each task pays a fresh
   minion's first request (its prefix cached across siblings, A13); no cap change; less steering, since a minion cannot report mid-list.
3. **(c) Option 1 as-is plus a write-set check.** `paths` on each `minion` call is its write-set; a call overlapping a running writer's set
   waits; writes outside it are refused or recorded as in 8.3. No list, no dependencies, no hand-off. Cost: about 250 lines over option 1; the
   parent orders dependent work turn by turn, which costs model turns and tokens on every plan.

### 8.5 Proposed rows for option (a), and the 0076 rows that change

Numbered TE1 to TE24 here, beside WS1 to WS30 (5.1), which stay; the MADR's amendment gives them R numbers. Tests take `_0076`; plants are one
production change each on a scratch clone.

| Row | Condition | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- |
| TE1 | `task_plan` with a valid list | the board holds it; the result lists waves, classes, placements and serializing overlaps | `TestTaskPlan_0076/valid` (golden) | PLTE1: overlaps not listed |
| TE2 | a duplicate id, an unknown dependency, or a write-set outside the roots | refused naming each fault; the board unchanged | `TestTaskPlan_0076/refusals` | PLTE2: the bad list half-stored |
| TE3 | a cycle in `task_plan` or added by `task_update` | refused naming the cycle's path | `TestTaskPlan_0076/cycle`, `TestTaskUpdate_0076/cycle` | PLTE3: cycles accepted |
| TE4 | more than `subagents.tasks.max` (40) tasks | refused | `TestTaskPlan_0076/over_cap` | PLTE4: no cap |
| TE5 | two minions claim at once | each gets a different task, or none; never one task twice | `TestTaskClaim_0076/concurrent` (race, `-count=50` through `run-on-host`) | PLTE5: claim checked outside the mutex |
| TE6 | the only pending tasks overlap an `in_progress` write-set | not eligible; the claim returns "No task is ready" | `TestTaskClaim_0076/overlap_waits` | PLTE6: overlap ignored |
| TE7 | a task with an unfinished dependency | not eligible | `TestTaskClaim_0076/blocked` | PLTE7: dependencies ignored |
| TE8 | a write task and a read-only claimant, or a claimant whose ceiling is `plan` | not eligible for it | `TestTaskClaim_0076/ceiling` | PLTE8: read-only minion takes a write task |
| TE9 | glob overlap | prefix rule and `**` as 8.2.1; a table test of pairs | `TestWriteSetOverlap_0076` | PLTE9: `a/**` and `a/b.go` judged apart |
| TE10 | `minion` with `tasks: true` | the first eligible task given at spawn, claimed before `session/new` | `TestTaskSpawn_0076/first_task_at_spawn` | PLTE10: the model picks the task |
| TE11 | `task_done` | the task done with its result; the next eligible task claimed and returned in the same call | `TestTaskDone_0076/done_and_next` | PLTE11: two calls needed |
| TE12 | a claimed task with finished dependencies | their results in its brief | `TestTaskDone_0076/handoff` | PLTE12: results dropped |
| TE13 | a write outside the claimed write-set (file tools, shell literal writes) | refused with the widen hint | `TestTaskWriteSet_0076/outside_refused` | PLTE13: allowed |
| TE14 | `task_widen` to globs overlapping an `in_progress` task | refused; otherwise widened under the mutex | `TestTaskWriteSet_0076/widen` | PLTE14: widened over a running task |
| TE15 | a `bash` call in a git tree changes paths outside the write-set it did not name | recorded; the task marked `suspect`; those paths unclaimable by others | `TestTaskWriteSet_0076/bash_unnamed_detected` | PLTE15: the status compare skipped |
| TE16 | a worktree task's merge holds paths outside its write-set | merge held; the report names them; a parent `task_update` widen lets it merge | `TestTaskWriteSet_0076/worktree_outside_holds_merge` | PLTE16: merged anyway |
| TE17 | a minion ends without `task_done` | its task `pending`, `Attempts` raised, the report and snapshot recorded; `failed` at the third | `TestTaskRelease_0076/ended`, `…/third_attempt_fails` | PLTE17: task left `in_progress` |
| TE18 | a restart or `session/load` | the board rebuilt from `gobble.task` entries; orphaned claims released as TE17 | `TestTaskPersist_0076/replay`, `…/orphans_released` | PLTE18: claims restored as live |
| TE19 | the 51st tool call of one task run | refused as R90; the count restarts at the next claim; a minion takes at most `perMinion` (5) tasks | `TestTaskCaps_0076/per_task`, `…/per_minion_tasks` | PLTE19: the count never restarts |
| TE20 | pulling | takes no pool slot; queued spawns still capped at twice the pool | `TestTaskCaps_0076/pull_no_slot` | PLTE20: a pull queues a spawn |
| TE21 | `task_done` then the next task | history reset to prompt, finished-task line and brief, no model call; kept when the next task continues the last | `TestTaskContext_0076/reset`, `…/continuation_kept` | PLTE21: history kept always |
| TE22 | `task_note` | delivered only to a dependency-linked task's owner, at its next step, bounded; spec mode as `session_message` with both ids | `TestTaskNote_0076/linked_only`, `…/spec_session_message`, `…/bounds` | PLTE22: notes to any sibling |
| TE23 | usage | each task's share recorded; the parent's roll-up unchanged and never summed with shares | `TestTaskUsage_0076` | PLTE23: shares added to the parent |
| TE24 | the board changes | the line CLI's board block reprinted whole; other clients get the `task_plan` call's content by `tool_call_update` | `TestCLITaskBoard_0076` (golden), `TestTaskBoardFallback_0076` | PLTE24: rows interleaved |

**0076 rows and lines that change** (each a dated amendment, by the record's rule):

- **R81**: "worktree isolation" leaves the out-of-scope list (the owner's supersede ruling); WS1 to WS30 and TE1 to TE24 take its place.
- **The four worktree lines**: `0076-MADR-minion-sub-agents-on-any-model-over-in-process-acp.md:402` (`isolation` moves from "unsupported, warned" to
  supported) and `0076-PLAN-minion-sub-agents-on-any-model-over-in-process-acp.md:55`, `:658`, `:2026` ("worktrees are the owner's alone",
  annotated as superseded for gobble's product).
- **R34 and R90**: the cap reads "50 tool calls per task run; a minion without tasks has one run" (TE19); needs the owner's word, since O10
  says "per minion".
- **R22**: minions with `tasks: true` gain `task_done`, `task_widen`, `task_note`; the parent gains `task_plan`, `task_list`, `task_update`.
- **The `minion` schema (R1, R14)**: gains `tasks`, `isolation`, `paths`.
- **R24, R28, R45, R62/R107, R121**: the report carries task ids; compaction keeps the board's state line; `/agents` shows tasks; the CLI
  draws the board; the coordinator wording of 8.2.8.
- **A9**: ruled as section 4.3's claims, now fed by task write-sets. **A10**: the parent-to-minion channel of 8.2.3.
- **R67** (interrupted minions): their tasks are released (TE17, TE18).
- **The PLAN's risk register**: "A second writer races a minion on one file" gets TE6 and TE13 as its mitigation.
