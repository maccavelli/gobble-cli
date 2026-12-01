# Context files, skills and project trust

Before your first prompt reaches a model, gobble assembles a system prompt out of files: yours,
your project's, and its own. This page says which files are read, in what order, what a project
may add, and what a project must be trusted for.

For the session's own commands, see [the terminal mode](terminal-mode.md). For the settings those
files sit beside, see [the settings file](../../README.md#settings).

## The system prompt

The prompt is fixed for a session. It carries, in Pi's sections: the context files, the system
prompt's own texts, the personality's brief and its rules, the tools and rules sections, and — for
an ACP client that offers one — the client's own prompt. A change to any of it reaches the model
as a message, not as a new prompt.

`--system-prompt` replaces the whole of it for one run, and `--append-system-prompt` adds to it.
Each takes text, or a path: a path that is a regular file is read, and its text used.

```sh
gobble --system-prompt "You are a Go reviewer. Answer in one sentence." -p "review this"
gobble --append-system-prompt ./house-style.md -p "review this"
```

`--no-context-files` leaves the context files out for one run.

## Context files: AGENTS.md and its kin

In every directory gobble looks, the first of these that is a regular file is that directory's
context file:

1. `AGENTS.override.md`
2. `AGENTS.md`
3. `AGENTS.MD`
4. `CLAUDE.md`
5. `CLAUDE.MD`

gobble reads the config directory's, then every directory's from the filesystem root down to your
working directory, so the outermost file comes first and your own directory's comes last. A path
seen twice is read once. No trust is needed for these: a context file is instructions, not code.

A file the agent reads adds the context files below it, so a file in a subdirectory brings that
subdirectory's own `AGENTS.md` with it. Each is added once per session.

## SYSTEM.md and APPEND_SYSTEM.md

`SYSTEM.md` replaces the system prompt; `APPEND_SYSTEM.md` adds to it. gobble reads the config
directory's copy of each. A trusted project may hold its own under `.gobble/`, and it wins over
the config directory's.

An untrusted project's copies are held back, and gobble says so once:

```text
not loaded: the project is not trusted (gobble trust, or /trust)
```

## Skills

An Agent Skill is a directory with a `SKILL.md` in it, whose frontmatter names it and describes
what it is for. gobble finds them in this order:

1. a trusted project's `.gobble/skills` and its `.agents/skills`, from your working directory up to
   the repository root;
2. the config directory's `skills/`;
3. `~/.agents/skills`.

Of two skills with one name, the first found wins, and gobble says which. A loose `.md` file at the
top of `.gobble/skills` is a skill too; at the top of `.agents/skills` it is not.

The skills are listed in the prompt, so the model knows what it can call. `/skill:<name>` sends
one's body, which is how you ask for a skill the model did not pick.

```markdown
---
name: review
description: Review a change against the house rules.
---

Read the diff, then list what breaks the rules in ../CONTRIBUTING.md.
```

`--no-skills` leaves them out for one run.

## Prompt templates

A prompt template is a `.md` file in `prompts/` — in the config directory, or in a trusted
project's `.gobble/prompts`, which is read first. Its name is the file name without `.md`, and
`/<name> [args]` sends its expansion:

```markdown
---
name: review
description: Review a change.
---

Review this change: $1
```

`$1` is the first argument, `$@` all of them, `${1:-default}` the first with a fallback,
`${@:2:3}` the second and third. The arguments are quoted the way a shell quotes them. A built-in
command of the same name wins over a template of it.

## Trusting a project

A project may add files of its own: `.gobble/settings.yaml`, `.gobble/SYSTEM.md`,
`.gobble/APPEND_SYSTEM.md`, `.gobble/skills`, `.gobble/prompts` and `.gobble/personalities`.
They load only once the project is trusted.

Trust is decided in this order:

1. **`--approve`** for one run trusts it; `--no-approve` refuses it.
2. **A project with nothing of its own** is trusted: there is nothing to load.
3. **A saved decision.** `gobble trust` saves one in `trust.json` in the config directory, by the
   project's real path; a decision saved for a parent directory applies to the projects below it.
   A home directory or a filesystem root is refused as too broad.
4. **`defaultProjectTrust`** in your settings: `always`, `never`, or `ask` (the default).
5. **The question.** With `ask`, gobble's terminal asks before the session starts. Print mode,
   `gobble acp` and `gobble config` have no terminal to ask on, so there the project is not
   trusted.

```sh
gobble trust                 # trust this directory
gobble trust --list          # the saved decisions
gobble untrust               # stop trusting this directory
gobble untrust --forget      # forget the decision, so the setting decides again
```

Inside a session, `/trust` shows the decision and saves an answer for the next session.

A project's settings can never set the ones that decide for other projects. These are the global
file's alone: `smallModel`, `sessionDir`, `defaultProjectTrust`, `permissions.allowBypass`,
`personality`, `bombasticAccepted`, `shellPath`, `shellCommandPrefix`, `modelData.refreshHours`,
`modelData.warnDays`, and the minions' `subagents.maxConcurrent`, `.maxDepth`, `.maxToolCalls`,
`.budget`, `.worktree.root`, `.tasks.max` and `.tasks.perMinion`. A project's `subagents.models`
narrows the global list and never widens it: a minion's model must match both. A pattern ending in
`/*`, such as `kilo/*`, takes every model under it, slash ids such as `kilo/openai/gpt-6-nova`
included. Under `gobble acp`, a
project may not set `tools.bash.useClientTerminal` or `tools.bash.maxTimeoutMs` either. A project's
own `permissions.rules` are joined after the global
ones, not replaced.
