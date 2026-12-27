# gobble

**gobble** is a coding agent written in Go. It runs in your terminal, serves the
[Agent Client Protocol](https://agentclientprotocol.com) to your editor, and ships the packages it
is built from as a Go SDK. One pure-Go binary, with nothing else to install and no service to run.

This repository is `gobble-cli`. The binary is `gobble`; the module is `github.com/maccavelli/gobble-cli`.

gobble is its own design. It takes what other agent harnesses have already worked out — [Pi],
[opencode], [Kilo], [goose], [codex] and [grok-build] — and makes each piece its own, in its own
words and to its own rules. Nothing is copied for its own sake. Compatibility is kept only where it
serves gobble's users: a Pi user's sessions, settings, skills and MCP servers carry over through a
read-only bridge.

**Documentation:** [docs/](docs/README.md) — [architecture.md](docs/architecture.md) for how the
pieces fit together, [guides/](docs/guides/) for how to do a thing, and [decisions/](docs/decisions/)
for why it is the way it is.

## Install

**A release archive.** Download the archive for your platform from
[the releases](https://github.com/maccavelli/gobble-cli/releases):

| Platform | Archive |
| :--- | :--- |
| macOS on Apple silicon | `gobble-darwin-arm64.tar.gz` |
| Linux x86-64 | `gobble-linux-amd64.tar.gz` |
| Linux Arm64 | `gobble-linux-arm64.tar.gz` |
| Windows x86-64 | `gobble-windows-amd64.zip` |
| Windows Arm64 | `gobble-windows-arm64.zip` |

Each holds one file, `gobble` (`gobble.exe` on Windows). Extract it into a directory on your `PATH`
under your home directory, such as `~/.local/bin`, and keep that name: other programs, such as
magic-cli-remote, find gobble by that name, and `gobble update` replaces only a file under your home
directory, keeping its name.

```sh
mkdir -p ~/.local/bin
tar -xzf gobble-linux-amd64.tar.gz -C ~/.local/bin
```

```powershell
Expand-Archive gobble-windows-amd64.zip -DestinationPath $HOME\.local\bin -Force
```

Check the archive against the release's `SHA256SUMS` first: `sha256sum -c --ignore-missing SHA256SUMS`
on Linux, `shasum -a 256 -c --ignore-missing SHA256SUMS` on macOS, and in PowerShell, compare
`(Get-FileHash <archive>).Hash` with the archive's line. Every release also carries an SPDX SBOM,
`gobble.spdx.json`.

Installed an earlier release under its download's name, such as `gobble-windows-amd64.exe`? Rename it
to `gobble` (`gobble.exe`).

**From source**, with Go 1.27.5 or later:

```sh
go install github.com/maccavelli/gobble-cli/cmd/gobble@latest
```

The binaries are pure Go (`CGO_ENABLED=0`): nothing to build, nothing to link.

## Start here

```sh
gobble setup     # sign in to a provider, or store its API key
gobble           # a session in this terminal
```

gobble asks which provider, and how: a typed API key, a browser sign-in, a device code, or your
ChatGPT plan for OpenAI. The credential lands in `auth.json` in gobble's config directory,
owner-only; `gobble auth status` says where each provider's key comes from.

With no credential at all, a session offers the sign-in before its first prompt, and offers it again
after one that is cancelled, until one succeeds or you decline it.

One prompt, no session:

```sh
gobble -p "what does this repository do?"
gobble --model openai/gpt-6-luna --thinking high -p "review the diff"
echo "find every TODO" | gobble -p
```

`-p` is print mode: it answers once and exits. `--output-format json` or `stream-json` prints the
same turn as data.

## The two ways to run gobble

### In a terminal

`gobble` with no command is a line session: the prompt at the bottom, the conversation above it,
wrapped to the terminal's width, and after each turn a status line with the time, the context bar
and the cost. Above each new prompt is the workspace: the repository's name, or the directory's,
and the branch checked out.

The session's own commands are `/help`, `/exit`, `/quit`, `/edit`, `/new`, `/login` and `/logout`.
The rest belong to the agent, and `/help` lists them.

[Terminal mode in full](docs/guides/terminal-mode.md).

### In your editor

`gobble acp` serves the agent on stdio, for any ACP client: editors, and magic-cli-remote. Point
the client at the command `gobble acp`.

The agent offers sessions (new, load, list, resume, close, and gobble's own fork and clone), modes,
compaction, MCP servers, and gobble's `_gobble/*` extension methods. A client that offers file
reading and writing gets `read`, `write` and `edit` through the client's own files; a client that
offers terminals can run `bash` in a terminal you watch.

`gobble acp --model <provider/id>` starts every session on that model; `--provider` and
`--thinking` work as they do in chat. `gobble acp --login <provider>` is what a client's terminal
sign-in runs; a client that offers `elicitation.form` is signed in through `authenticate` instead,
with no terminal at all.

## What gobble can do

### Files and code

The built-in tools are `read` (an image, where the model takes one), `write` and `edit`,
`grep`, `find` and `tree` (which follow the repository's `.gitignore` rules), `move`, `delete`,
`copy` and `mkdir`, `todo` (the checklist the client shows as the plan), `tool_search` (which loads
deferred tools), the three MCP resource tools, `bash`, and `powershell` on Windows.

The file tools are confined to the workspace roots; `--add-dir` adds another root, and a path
outside the roots asks first. `bash` and `powershell` run as process trees that stop whole.

`edit` matches in layers and refuses to write over a file that changed under it; a plain `rm`,
`rmdir`, `mv`, `cp` or `mkdir` in a shell command runs as gobble's own tool, under the same rules.

### The model and the turn

- **Recovering calls.** A failed call is retried by the provider. With the network down, a turn
  waits for it to come back and resends. An empty reply runs twice more. A reply cut by a dropped
  connection or a server error is sent again from the start, up to three times, and the cut part
  stays in the session as a failed attempt. The `retry.*` settings say how long to wait.
- **Compaction.** The conversation is compacted when it nears the model's window, and again when the
  model says it is over. `/compact` does it on demand, with a focus: "keep the SQL work".
- **Output limits.** Each model call is sent with an output cap that fits the model's own cap and
  the room the window leaves. A service that states a smaller cap is believed, and remembered.
- **Thinking.** `--thinking` takes `default`, `off`, `minimal`, `low`, `medium`, `high`, `xhigh` or
  `max`; a level the model does not offer is clamped to the nearest one it does. `default`, where a
  new session starts, sends no reasoning setting, so the service decides; `off` turns reasoning off
  where the model can be ([guide](docs/guides/choosing-a-model.md)).
- **Prompt caching.** Each session asks the provider to keep its prompt cached, so the next request
  reads it back. `cacheRetention` says for how long.
- **Images.** A model that takes images gets them: from `read`, from an MCP tool's result, and from
  an `@path` attachment. Large images are resized unless `images.autoResize` is off.
- **Titles.** With `smallModel` set, a small model names each new session from its first prompt.
  The title asks for at most 128 output tokens, or 640 when the catalog says the small model reasons,
  so it has room to reason before it answers, and never more than the model's own cap. A model the
  catalog does not know keeps 128 until models.json sets `reasoning: true` for it
  ([guide](docs/guides/models-json.md#the-output-limit)). The tokens each title call reports are written
  to the session as a title usage entry, a failed call's too when it reported any, so `/session` and the
  session's cost count them.

### Permissions, modes and trust

Every tool call is decided by `permissions.rules` in `settings.yaml`: `allow`, `ask` or `deny` of a
tool, or of a tool and a pattern over its paths or its command (`deny: read(.env)`,
`allow: bash(git status*)`). The last rule that matches decides; with none, a read-only built-in
tool runs and every other call asks. A question offers "once", "for this session", "for this
project" or "everywhere", each way, and `[f]` rejects with a reason the model reads.
`/permissions` lists, removes and adds rules; the scope goes last, as in
`/permissions allow bash(git *) global`, and a command with the scope first is answered with the
command in order. For full auto, set `permissions.allowBypass: true` in the global settings and
run `/mode bypass` in a new session, or add `/permissions allow * global`
([guide](docs/guides/terminal-mode.md#full-auto)).

Whatever the rules say, a write under `.git` or `~/.ssh` is refused, a write to configuration asks,
and every delete asks. In print mode, `--yes` allows once what a rule asks.

A session runs in `default`, `accept-edits` (edits without asking), `plan` (read-only until a plan
is approved) or `bypass` (asks nothing, but gobble's own limits and your deny rules still hold;
offered only with `permissions.allowBypass`).

A project's own `.gobble/settings.yaml`, `SYSTEM.md`, `APPEND_SYSTEM.md`, skills, prompt templates
and personality files load only once the project is trusted: by `gobble trust`, `/trust`, the
question gobble's terminal asks, `--approve` for one run, or `defaultProjectTrust: always`.

After you decline a file call, the model can ask you for access to paths, for the turn or the
session, saying why. Your deny rules and gobble's limits still hold.

### Sessions

Sessions are JSONL files in Pi's v3 shapes, in gobble's data directory. `-c` continues the newest
session in this directory, `--session` resumes one by path, id or prefix, `--fork` starts a new one
from a copy of another, and `--no-session` keeps nothing. `/fork` rewinds inside a session and
`/clone` copies it. A Pi session of version 1 or 2 loads, is migrated in memory, and is never
rewritten.

### Models, providers and credentials

gobble talks to the models of every provider you have a credential for: Gemini, OpenAI, Claude,
Grok, OpenCode Zen, OpenCode Go, Hugging Face, Kilo, Together AI, and Ollama on your own machine.
A session can move from one to another mid-conversation.

`--model` takes `provider/id`, an id alone, part of an id, and a thinking level after a colon.
`gobble providers` lists each provider with its credential's source and how to sign in;
`gobble models list` and `gobble models info` show the models gobble knows, with their windows,
prices and thinking levels.

Where the facts come from: gobble keeps a copy of [models.dev](https://models.dev)'s model data in
its cache directory and refreshes it in the background once a day. `models.json` points a provider
at a proxy, adds headers, adds models, and corrects what gobble knows of a model. The first run
creates a commented `models.json` with examples and no provider, which changes nothing until you
edit it.

[Choosing a model](docs/guides/choosing-a-model.md) ·
[Credentials](docs/guides/credentials.md) ·
[models.json](docs/guides/models-json.md)

### Context: AGENTS.md, skills, prompts and voice

The system prompt is built from the context files — `AGENTS.md` and `CLAUDE.md`, from the config
directory and every directory above the working directory — and from `SYSTEM.md` and
`APPEND_SYSTEM.md`, or from `--system-prompt` and `--append-system-prompt`. It stays fixed for a
session; a change reaches the model as a message.

Agent Skills are found as Pi finds them: a trusted project's `.gobble/skills`, the `.agents/skills`
of every directory from the working directory up to the repository root, the config directory's
`skills/`, and `~/.agents/skills`. The prompt lists them, and `/skill:<name>` sends one.

Prompt templates live in the config directory's `prompts/`, as Pi writes them: `/review concurrency`
sends `review.md` with its arguments in place.

gobble speaks as `boring`, `dry` (the default), `snarky` or `bombastic`, or one of your own.
`/personality` changes a session's; `gobble personality` lists, shows, checks and resets them. Every
text gobble shows you, and the text it shows a model, can be replaced from a file.

[Context files, skills and project trust](docs/guides/context-files.md) ·
[gobble's voice](docs/guides/personality.md)

### MCP servers

gobble uses the tools of MCP servers, over stdio or streamable HTTP, and reads Pi's `mcp.json`.

```sh
gobble mcp add fs -- npx -y @modelcontextprotocol/server-filesystem .
gobble mcp list
gobble mcp remove fs
```

A server's tool is `mcp__<server>__<tool>`. A server connects in the background when the session
starts; a server still connecting joins a later prompt.

[MCP servers](docs/guides/mcp-servers.md)

## Commands

| Command | What it does |
| :--- | :--- |
| `gobble` (`gobble chat`) | Start a session, or run one prompt with `-p` or piped input |
| `gobble acp` | Serve the ACP agent on stdio, for editors and magic-cli-remote |
| `gobble setup` | Sign in to a provider, or store its API key, on the terminal |
| `gobble auth login\|logout\|status\|check\|consent\|import` | Credentials: store, remove, show, verify, and a sign-in's consents |
| `gobble providers` | Every provider, its credential's source and how to sign in; `--check` and `--json` |
| `gobble models list\|info\|refresh` | The models gobble knows, one model's facts, and a refresh of the model data |
| `gobble mcp add\|remove\|list` | MCP servers, their state and their tools |
| `gobble config path\|get\|set\|unset\|edit\|init\|update\|validate\|schema` | The settings file, its layers and its schema |
| `gobble trust`, `gobble untrust` | Save, list or forget a project's trust decision |
| `gobble personality list\|show\|check\|path\|reset` | The voices, and the files that change gobble's text |
| `gobble completion <shell>` | A completion script for bash, zsh, fish or PowerShell |
| `gobble update` | Check for, and install, a newer release |
| `gobble version` | The version, the commit, the toolchain and the platform |

Every command has `--help`, and `--version` works on all of them.

## Slash commands

The session's own, handled by gobble itself:

| Command | What it does |
| :--- | :--- |
| `/help` | List the commands |
| `/exit`, `/quit` | Leave gobble (Ctrl+D does too) |
| `/edit` | Write the prompt in your editor; it is sent when the editor closes |
| `/new` | Start a new session in this directory |
| `/login`, `/logout` | Sign in to a provider, or remove its credential |

The agent's, which it handles:

| Command | What it does |
| :--- | :--- |
| `/compact [focus]` | Summarize the conversation to free context |
| `/usage` | This session's token counts and cost |
| `/context`, `/session` | The session's file, mode, model, message counts and context-window use |
| `/model [model]` | Show the current model and the ones available, or switch |
| `/providers` | Every provider, its state, its credential's source and how to sign in |
| `/models [provider] [words]` | One provider's models, or every provider's |
| `/thinking [level]` | Show the thinking level, or set it |
| `/mode [mode]`, `/plan` | Show the mode, switch it, or enter plan mode |
| `/name [name]` | Show the session's name, or rename it |
| `/fork [entry]`, `/clone` | Rewind inside the session, or copy it |
| `/todos` | The agent's todo list for this session |
| `/personality [name]` | List the personalities, or switch to one |
| `/trust` | Show whether the project is trusted, and choose for its next session |
| `/permissions [remove N\|allow\|ask\|deny RULE [session\|project\|global]]` | The rules in force, or a change to them |

## Where gobble keeps things

`gobble config path` prints all four directories and the files it knows.

| Role | Linux and macOS | Windows | What is in it |
| :--- | :--- | :--- | :--- |
| config | `$XDG_CONFIG_HOME/gobble` | `%APPDATA%\gobble` | `settings.yaml`, `auth.json`, `models.json`, `mcp.json`, `permissions.json`, `trust.json`, `skills/`, `prompts/`, `personalities/` |
| data | `$XDG_DATA_HOME/gobble` | `%LOCALAPPDATA%\gobble\data` | `sessions/`, one JSONL file per session |
| state | `$XDG_STATE_HOME/gobble` | `%LOCALAPPDATA%\gobble\state` | `logs/gobble.log`, `recent-models.json`, `reasoning-refusals.json`, `limit-observations.json`, `clients.json`, `host-id` |
| cache | `$XDG_CACHE_HOME/gobble` | `%LOCALAPPDATA%\gobble\cache` | `model-data/models-dev.json`, the model data gobble downloaded |

Each role can be moved: `GOBBLE_CONFIG_DIR`, `GOBBLE_DATA_DIR`, `GOBBLE_STATE_DIR`,
`GOBBLE_CACHE_DIR`, or `GOBBLE_HOME` for all four at once.

## Settings

`settings.yaml` is a commented file in the config directory, created from a template on the first
run. Every key is optional and commented out; remove the `#` to set one. `gobble config get
--origin` shows what applies and where it came from.

Where settings come from, lowest first: gobble's defaults, that file, a trusted project's
`.gobble/settings.yaml`, `--set path=value` for one run, and the flags.

The blocks are `defaultProvider`, `defaultModel`, `smallModel` and `cacheRetention`; the session
keys `defaultThinkingLevel`, `steeringMode`, `followUpMode` and `sessionDir`;
`defaultProjectTrust`; `permissions.rules` and `permissions.allowBypass`; `personality` and
`bombasticAccepted`; `compaction`; `retry`; `subagents`, the minions' settings; `tools.bash`; `mcp`;
`images.autoResize`; `modelData`; and `externalEditor`.

Minions are still being built. `subagents.enabled` offers the model the `minion` tool; it defaults
to `false`, so you opt in. A settings file that already says `subagents.enabled: true`, as an
uncommented block of an older template does, now offers it. The keys of features not built yet
(`isolation`, `worktree`, `lockWaitMs`, `resources`, `tasks`) are read and do nothing: a value
other than the default is reported once, naming the key and its file.

Credentials never go in `settings.yaml`. They belong in `auth.json`.

## Updating

`gobble update` installs the latest release from GitHub over the running binary, after asking.
Each download, your platform's archive, is checked against the release's `SHA256SUMS`; the `gobble`
inside must be an executable for your platform, and runs `gobble version --json` before it replaces
the old file and again after.

```sh
gobble update --check        # exit 10 when a newer release exists, 0 when up to date
gobble update                # asks, then installs; -y or --yes skips the question
gobble update --dry-run -y   # downloads and verifies, installs nothing
gobble update --release vX.Y.Z   # exactly this release
```

- It replaces only a regular, non-symlinked file under your home directory, such as
  `~/.local/bin/gobble`. A binary anywhere else is left alone, with a line saying where to install
  it. An update keeps the file's name. Run through a symlink, it refuses, and names the file the link
  points to: run that one's `gobble update`.
- `--force` replaces a local build, or reinstalls the same version. `--json` writes JSON Lines to
  stdout.
- `GH_TOKEN` or `GITHUB_TOKEN`, when set, authenticates the requests to GitHub.
- Inside gobble's own tools, only `--check` runs; install from your own terminal.
- **v0.4.0 and earlier have no `update`.** Replace one of those once by hand with the release's
  binary for your platform; from then on `gobble update` keeps it current.
- **v0.12.x and earlier cannot read the archives.** From the first archive release on, their
  `gobble update` and `gobble update --check` exit 1 with `unsupported platform`. Replace one of those
  once by hand with the `gobble` (`gobble.exe`) from your platform's archive ([Install](#install),
  above). From then on `gobble update` keeps it current.

The design is [0048-MADR](docs/decisions/0048-MADR-gobble-update-command.md); the archives are
[0083-MADR](docs/decisions/0083-MADR-ship-release-archives-holding-gobble.md).

## Not built yet

Stated plainly, so nothing here reads as a promise:

- **The enhanced TUI mode.** `internal/tui` is a placeholder. The line session above is the terminal
  mode; it draws through go-tui-lib's Charm-free packages, and gobble does not reimplement core TUI.
- **`--offline`.** The flag is parsed and refused, with an error naming the plan that owes it.
- **Sub-agents.** The `task` tool and a minion's own workspace are designed in
  [0076-MADR](docs/decisions/0076-MADR-minion-sub-agents-on-any-model-over-in-process-acp.md) and
  its plan; none of it is built.
- **The `gobble` embedding facade.** The package declares its types, and its methods return
  `errors.ErrUnsupported`. The stable packages below are what an embedder uses today.
- **Hooks, checkpoints and telemetry.** Each package declares its types and does nothing yet.
- **`exp/`.** Agent2Agent, ACP over WebSocket, a code-mode sandbox, an OS sandbox and a WASM tool
  host are placeholders.

## The guides

The end-user guides, in the order a new user meets them:

| Guide | What it covers |
| :--- | :--- |
| [terminal-mode.md](docs/guides/terminal-mode.md) | Running gobble in a terminal: starting a session, the prompt, every command, the modes, the permissions, the sessions, print mode |
| [choosing-a-model.md](docs/guides/choosing-a-model.md) | How a run's model is chosen, `--model`, `/model`, the providers, the model data, and the prices |
| [credentials.md](docs/guides/credentials.md) | Where a key comes from, `auth.json`, signing in, and signing in from an editor |
| [models-json.md](docs/guides/models-json.md) | Pointing a provider at a proxy, adding headers and models, and correcting what gobble knows of a model |
| [context-files.md](docs/guides/context-files.md) | `AGENTS.md` and its kin, `SYSTEM.md`, skills, prompt templates, and trusting a project |
| [personality.md](docs/guides/personality.md) | gobble's four voices, writing your own, and replacing every text it shows |
| [mcp-servers.md](docs/guides/mcp-servers.md) | Adding MCP servers, what their tools are called, and what gobble changes in a tool's schema |

[developing.md](docs/guides/developing.md) is the contributor's guide: building gobble, running the
gates, adding a package, and releasing.

## I want to…

### Using gobble

| I want to… | Start here |
| :--- | :--- |
| install gobble, sign in, and answer one prompt | [Install](#install) and [Start here](#start-here) |
| run gobble in a terminal: its commands, modes, permissions and sessions | [Terminal mode](docs/guides/terminal-mode.md) |
| use gobble in my editor, over ACP | [In your editor](#in-your-editor) |
| choose a run's model, switch it in a session, or see the models gobble knows | [Choosing a model](docs/guides/choosing-a-model.md) |
| sign in, store a key, or see where a key comes from | [Credentials](docs/guides/credentials.md) |
| point a provider at a proxy, add headers or models, or correct a model | [models.json](docs/guides/models-json.md) |
| add an MCP server, or choose which of its tools a run offers | [MCP servers](docs/guides/mcp-servers.md) |
| tell the agent my project's conventions: `AGENTS.md`, `SYSTEM.md`, skills, templates | [Context files, skills and project trust](docs/guides/context-files.md) |
| change gobble's voice, or every text it shows you and the model | [gobble's voice](docs/guides/personality.md) |
| decide what gobble may do, and answer its questions | [Terminal mode](docs/guides/terminal-mode.md#permissions) |
| trust a project, so its own settings, skills and prompts load | [Context files, skills and project trust](docs/guides/context-files.md#trusting-a-project) |
| answer one prompt and exit, with the output as data | [Print mode](docs/guides/terminal-mode.md#print-mode) |
| keep the conversation inside the model's window | [Context, usage and compaction](docs/guides/terminal-mode.md#context-usage-and-compaction) |
| know where gobble's files are | [Where gobble keeps things](#where-gobble-keeps-things), `gobble config path` |
| change gobble's settings | [Settings](#settings), `gobble config get --origin` |
| keep gobble current | [Updating](#updating) |

### Why it is this way

| I want to… | Start here |
| :--- | :--- |
| see what this repository contains today | [architecture.md](docs/architecture.md) |
| see each package's tier and role | [architecture.md](docs/architecture.md#packages) |
| know the package layout, the SDK surface and the import rules | [0004-MADR](docs/decisions/0004-MADR-go-module-architecture.md) |
| see everything in the v1 line, and at which tier | [0005-MADR](docs/decisions/0005-MADR-v1-feature-scope.md) |
| see how other harnesses design what gobble builds, and which design gobble chose | [0010-REPORT](docs/reports/0010-REPORT-harness-design-survey.md), [0011-REPORT](docs/reports/0011-REPORT-native-tools-survey.md) |
| know why gobble cannot answer `session/set_model` | [0002-MADR](docs/decisions/0002-MADR-cli-acp-headless-mcp-v1.md), second amendment |
| know how a failed turn's error tells an editor: its kind, its limit, and when it lifts | [0049-MADR](docs/decisions/0049-MADR-structured-quota-and-rate-limit-errors-for-acp-clients.md), [acpext's doc](acpext/doc.go) |
| know where gobble keeps config, sessions and credentials, and what it calls them | [0003-MADR](docs/decisions/0003-MADR-gobble-product-identity.md) |
| use my Pi skills, MCP servers and sessions with gobble | [0003-MADR](docs/decisions/0003-MADR-gobble-product-identity.md) (the read-only bridge) |
| build gobble, run the gates, or add a package | [Developing](docs/guides/developing.md) |
| know the rules agents follow in this repository | [AGENTS.md](AGENTS.md) |
| know where the project started | [0001-REPORT](docs/reports/0001-REPORT-go-port-feasibility.md) |

## The Go SDK

Most of the packages below are stable: their API is checked against the last release by `apidiff`,
and a change that breaks it fails the gate. `apidiff` compares against a `v1.0.0` tag; there is
none yet, so the gate is a no-op today. The ones marked beta are public and may change in a minor
release.

| Package | What it is |
| :--- | :--- |
| `agent` | The turn loop: model calls, tool calls one at a time, approval, and the steering and follow-up queues |
| `llm` | The model facade: requests with an output cap, streamed events, usage, and the errors the loop acts on |
| `llm/provider` | `llm` over go-llmprovider-sdk: every provider, by id (beta) |
| `tool` | The tool contract, with the workspace roots each call gets |
| `tool/builtin` | The built-in tools (beta) |
| `tool/toolsearch` | The BM25 ranking behind `tool_search` (beta) |
| `session`, `session/jsonl` | The session log contract, and the JSONL store |
| `skill` | Agent Skills: parsing and discovery |
| `prompt` | The system prompt: Pi's sections, the context files, and the patches between them (beta) |
| `compaction` | Compaction over gobble's session entries (beta) |
| `permission` | The policy contract that approves tool calls (beta) |
| `command` | The slash-command vocabulary (beta) |
| `personality` | gobble's voice, and the files that change it (beta) |
| `jsonx` | gobble's one way to encode and decode JSON, on `encoding/json/v2` |
| `acpclient` | gobble's own ACP client, for the CLI mode and for your own (beta) |
| `acpclient/acptest` | An agent and a client over in-memory pipes, with a frame recorder, for tests |
| `llm/llmtest` | A scripted `llm.Provider` and request assertions, for tests |

`acpext` is a module of its own, `github.com/maccavelli/gobble-cli/acpext`: the names and shapes of
the `_gobble/*` requests and notifications, the `_meta.gobble` members, the auth providers and the
error data. It imports only the standard library, and it is tagged before the root uses it, so an
editor integration can depend on it directly.

## Design notes

Each choice is argued, with source evidence, in the records.

| From | What gobble takes | Where it is decided |
| :--- | :--- | :--- |
| Pi | The baseline capability list, the tool shapes, session JSONL compatibility, and the read-only bridge for `~/.pi` assets | [0003-MADR](docs/decisions/0003-MADR-gobble-product-identity.md), [0005-MADR](docs/decisions/0005-MADR-v1-feature-scope.md) |
| opencode | Layered edit matching, numbered reads, last-match-wins permission rules, and the compaction template | [0010-REPORT](docs/reports/0010-REPORT-harness-design-survey.md); 0005-MADR, amendment of 2026-10-07 |
| Kilo | Hard permission ceilings, protected paths, loop circuit breakers, and notebook and document handling | the same |
| goose | Terminal-CLI mechanics, `tree`, and document extraction | [0006-MADR](docs/decisions/0006-MADR-goose-cli-port-candidates.md), [0011-REPORT](docs/reports/0011-REPORT-native-tools-survey.md) |
| codex | `apply_patch`, process sessions, `request_permissions`, and deferred tools behind a BM25 `tool_search` | 0011-REPORT; 0005-MADR, amendment of 2026-10-08 |
| grok-build | Gitignore-aware `tree` with an output budget, the `lsp` tool, `monitor`, and completion reminders | the same |

What is gobble's own: one ACP agent as the command API for every client, native file operations that
the permission rules can see, a two-tier tool exposure that keeps the prompt cache stable, and
error messages written in one style throughout
([0012-MADR](docs/decisions/0012-MADR-tool-schemas-descriptions-and-loading.md), accepted).

## Stack

- **Go.** 1.27.5. The module is `github.com/maccavelli/gobble-cli`.
- **Modes:** a native terminal CLI mode, the default, and an enhanced terminal TUI mode, not built
  yet.
- **CLI:** [Kong](https://github.com/alecthomas/kong) `v1.16.1`.
- **Protocols:** the [ACP Go SDK](https://github.com/maccavelli/acp-go-sdk2) `v1.38.0`, and the
  [MCP Go SDK](https://github.com/modelcontextprotocol/go-sdk) `v1.8.0`.
- **Models:** [go-llmprovider-sdk](https://github.com/maccavelli/go-llmprovider-sdk) `v1.35.2`,
  behind gobble's own `llm` facade. Only `llm/provider` imports it, but for its data-only
  `authcontract` module, which `internal/cli` and `acpserver` may import too.
- **Tool schemas:** JSON Schema 2020-12 from Go types, with
  [jsonschema-go](https://github.com/google/jsonschema-go) `v0.4.3`.
- **Shell parsing:** [mvdan.cc/sh](https://github.com/mvdan/sh) `v3.14.1`, for the commands a
  permission rule is matched against.
- **Settings, skills and templates:** YAML through
  [go.yaml.in/yaml/v3](https://github.com/yaml/go-yaml) `v3.0.5`.
- **Build identity and self-update:** [go-selfupdate-lib](https://github.com/maccavelli/go-selfupdate-lib)
  `v1.26.4`. gobble does not reimplement self-update.
- **TUI:** [go-tui-lib](https://github.com/maccavelli/go-tui-lib) `/v2` `v2.12.1`. The CLI mode draws
  its permission prompt with its Charm-free `ask`. gobble does not reimplement core TUI; where a
  behaviour is not in the library yet, gobble waits rather than copying it.

Shipped binaries are pure Go (`CGO_ENABLED=0`).

## License

Licensed under the Apache License, Version 2.0. See [LICENSE](LICENSE).
Third-party notices are in [NOTICE](NOTICE).
