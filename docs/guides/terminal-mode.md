# The terminal mode

gobble's native mode is the line session: `gobble` with no command. It is an ACP client of gobble's
own agent, running in the same process, so what it can do and what an editor can do is the same
agent — only the surface is different. This page is the manual for that surface: starting a
session, writing a prompt, the commands, the modes, the permissions, the sessions, and print mode.

For the editor's surface, see [the ACP agent](../../README.md#in-your-editor). For the rest of the
library: [what the agent reads before your first prompt](context-files.md),
[gobble's voice](personality.md), [choosing a model](choosing-a-model.md),
[credentials](credentials.md) and [MCP servers](mcp-servers.md).

## Starting a session

```sh
gobble                                   # an empty session
gobble "run the tests and fix what fails"  # a session that starts with a prompt
gobble -c                                # continue the newest session in this directory
gobble --session 019a0000                # resume one, by path, id or title prefix
gobble --cwd ../other-project            # as if started there
gobble --add-dir ../shared                # with another directory in the workspace
```

The first prompt is preceded by a welcome line in gobble's voice, and by a note when several
providers have a credential and gobble had to pick one. Above each new prompt is the workspace: the
repository's name, or the directory's, and the branch checked out.

With no credential at all, gobble asks before the first prompt — "No provider has a credential yet.
Sign in to one now?" — and asks again after a sign-in that is cancelled or fails, until one
succeeds or you decline. `gobble setup` runs the same sign-in at any time.

## Writing a prompt

The prompt is one line at the bottom of the terminal. gobble's own line editor draws it: it wraps
whole words as you type, keeps a history, and takes the usual editing keys.

- **`@path` attaches a file.** The path is read inside the workspace and sent ahead of your text.
  Several paths in one prompt are several attachments. An image is attached as an image, where the
  model takes images.
- **Ctrl+X Ctrl+E** opens your editor on the prompt, and sends what you leave there. `/edit` does
  the same, and takes the text it starts from as an argument.
- **Ctrl+D** on an empty line leaves. So do `/exit` and `/quit`.
- **Ctrl+C** clears a line you are typing. On an empty line it asks for a second one, and that
  leaves. During a turn, Ctrl+C cancels the turn, and a second one stops the process.

A turn runs with the terminal out of raw mode, so the terminal is yours to scroll and read while it
runs; when the terminal is resized, the conversation is redrawn at the new width.

## The commands

A command starts with a slash. `/help` lists them all, in two groups: the session's own, and the
agent's.

The session's own:

| Command | What it does |
| :--- | :--- |
| `/help` | List the commands |
| `/exit`, `/quit` | Leave gobble |
| `/edit [text]` | Write the prompt in your editor; it is sent when the editor closes |
| `/new` | Start a new session in this directory, closing the current one |
| `/login [provider]` | Sign in to a provider, or store its API key, then list its models |
| `/logout [provider]` | Remove a provider's stored credential, revoking a sign-in |

The agent's:

| Command | What it does |
| :--- | :--- |
| `/compact [focus]` | Summarize the conversation to free context; the focus says what to keep |
| `/usage` | This session's token counts and cost |
| `/context`, `/session` | The session's file, mode, model, message counts and context-window use |
| `/model [model]` | Show the current model and the ones available, or switch to one |
| `/providers` | Every provider, its state, its credential's source and how to sign in |
| `/models [provider] [words]` | One provider's models, or every provider's |
| `/thinking [level]` | Show the thinking level, or set it |
| `/mode [mode]` | Show the session mode and the modes available, or switch |
| `/plan` | Enter plan mode |
| `/name [name]` | Show the session's name, or rename it |
| `/fork [entry]` | List your earlier messages, or start a new session from before one |
| `/clone` | Start a new session from a copy of this one |
| `/todos` | The agent's todo list for this session |
| `/personality [name]` | List the personalities, or switch to one ([guide](personality.md)) |
| `/trust` | Show whether this project is trusted, and choose for its next session ([guide](context-files.md#trusting-a-project)) |
| `/permissions [remove N\|allow\|ask\|deny RULE [session\|project\|global]]` | The rules in force, or a change to them |

`/model 7` switches to the seventh entry of the list `/model` prints, since the models are
numbered. `/model sonnet` lists the entries that match, keeping their numbers.

## Modes

A session runs in one of four modes. `/mode` shows them and switches; `/plan` is `/mode plan`;
`--mode` sets the mode a run's sessions start in.

| Mode | What it does |
| :--- | :--- |
| `default` | Every call your rules do not decide asks |
| `accept-edits` | File edits run without asking; deletes, commands and paths outside the workspace still ask |
| `plan` | Read-only until you approve the agent's plan |
| `bypass` | Every question answered, but gobble's own limits and your deny rules still hold |

`bypass` is offered only when the global settings set `permissions.allowBypass`; a project's
settings cannot set it.

In plan mode the agent reads and searches but cannot write or run commands. When its plan is
ready, it shows the plan and asks you to approve it; on your approval the session returns to the
default mode.

## Permissions

Every tool call is decided by the rules in `permissions.rules` in your settings: `allow`, `ask` or
`deny`, of a tool, or of a tool and a pattern over its paths or its command.

```yaml
permissions:
  rules:
    - allow: bash(git status*)
    - ask: bash(*)
    - deny: read(.env)
    - allow: external_directory(/tmp/**)
```

The last rule that matches decides. With no rule at all, a read-only built-in tool runs and every
other call asks. A bash command is split into its simple commands, and each is matched on its own,
so `deny: bash(rm *)` reaches `make && rm -rf x`.

When a call asks, the question is drawn as two rows, **Allow** and **Reject**, each with four
answers: once, for this session, for this project, and everywhere. The keys are 1 to 8, in that
order. The question names the command in full and the patterns an "everywhere" would save, so you
can see what you are agreeing to. `[f]` rejects the call once with a reason the model reads, and
`[c]` cancels.

Whatever your rules say, gobble keeps its own limits: a write under `.git` or `~/.ssh`, or to your
credentials, is refused; a write to configuration, an `AGENTS.md` or the project's skills asks, as
every delete does; and a path outside the workspace asks unless an `external_directory` rule allows
it.

`/permissions` lists the rules in force with where each came from, removes one by its number, and
adds one for the session, the project or everywhere. A rule added for the project is kept in
`permissions.json` in the config directory, beside your settings.

| Command | What it does |
| :--- | :--- |
| `/permissions` | Lists the rules in force, numbered |
| `/permissions remove N` | Removes rule N |
| `/permissions allow\|ask\|deny RULE [session\|project\|global]` | Adds a rule, to the session unless a scope is given |

The rule comes before the scope: `/permissions allow bash(git *) global`. A command with the
scope first, such as `/permissions global allow bash(git *)`, adds nothing; gobble answers with
the command in order, ``The scope goes last: `/permissions allow bash(git *) global`.``, and how
to run with no questions. `/permissions allow global`, an effect with only a scope, is answered the
same way, with `RULE` where the rule goes. Any other command it cannot read is answered with its
usage and the same note on full auto.

In print mode there is no terminal to ask on, so every question is refused; `--yes` allows once
what a rule asks, and never what a limit asks.

### Full auto

To work with no permission questions, use the `bypass` mode:

1. Set `permissions.allowBypass: true` in the global settings, with
   `gobble config set permissions.allowBypass true` or in `settings.yaml`. A project's settings
   cannot set it.
2. Start a new session (the setting is read when a session starts) and run `/mode bypass`, or
   start gobble with `--mode bypass`.

`bypass` asks nothing, but your deny rules still refuse, and gobble's own limits above still hold.

Without bypass, `/permissions allow * global` adds a rule to the global settings that allows every
tool in every project. A project's or the session's own rule still decides first, since the last
rule that matches decides, and gobble's limits still hold.

## Sessions

A session is a JSONL file in gobble's data directory, in Pi's v3 shapes. `gobble config path`
prints the directory.

| Flag | What it does |
| :--- | :--- |
| `-c`, `--continue` | Continue the most recent session in this directory |
| `--session PATH\|ID\|PREFIX` | Resume a session, by path, id or title prefix |
| `--fork PATH\|ID` | Start a new session from a copy of another |
| `--session-id ID` | Start a session with this id |
| `--no-session` | Do not save the session |
| `--session-dir DIR` | Keep the session files here, flat |
| `-n`, `--name NAME` | Name the session |

Inside a session, `/fork` lists your earlier messages and starts a new session from before the one
you pick, and `/clone` copies the whole thing. `/name` renames it.

A session of Pi's version 1 or 2 loads, is migrated in memory, and is never rewritten.

## Context, usage and compaction

`/context` shows the session's file, mode, model, message counts and how much of the model's
context window is used. `/usage` shows the token counts and the cost. Once a minion of the session has
finished, it adds a block after the cost: the runs and what they cost, a line for each finished minion with
its model, its last status and its cost (a minion's own minions indented under it, a fork's
copied minions under `from <original session>:`), and a subtotal for each model. A minion that was ended
while its turn is still running, because its parent's turn was cancelled and it did not stop within a few
seconds, reads `stopping` there, with the cost counted when it was ended, until its turn stops, and then
its end's status: `interrupted` for a background minion, and for a foreground one that was cancelled, the
status the end was written with, such as `cancelled`. A minion that the session's close ended reads
`interrupted`, never `stopping`, since the close leaves nothing to follow its turn; so does one read after
the session is loaded again in the same process. A cost that is
unknown reads `cost unknown`, never `$0.000`. A minion that has not ended has a line after the finished
ones: `running` with its cost so far (not in the block's first line or its subtotals), `queued` while it
waits for a slot, or `interrupted (unreconciled)` when a restart left it unended and the session has
not been prompted since, with no cost.

The conversation is compacted when it nears the model's window, and again when the model says it is
over. `/compact` does it on demand; a focus says what the summary should keep — "keep the SQL
work" — and the rest of the conversation is summarized around it. The `compaction` block of your
settings says when compaction happens and how much recent conversation is kept word for word.

## Print mode

`-p` answers one prompt and exits, without a session.

```sh
gobble -p "what does this repository do?"
gobble --model openai/gpt-6-luna --thinking high -p "review the diff"
echo "find every TODO" | gobble -p
gobble --file prompt.txt -p
gobble --output-format json -p "hello"
gobble --output-format stream-json -p "hello"
gobble --stats -p "hello"
```

`--output-format` chooses the shape of the output: `text` is the default, `json` prints the reply
as one object, and `stream-json` prints the turn's events as they happen. `--stats` adds the token
counts and the cost after the turn. `--show-thinking` prints the model's thinking, and `--verbose`
prints the whole output of a tool rather than a summary of it.

`--list-models` lists the models of the providers with a credential instead of answering, and the
prompt's words are its search.

## What the terminal does not do

- **Steering and follow-ups.** Queuing a message for a running turn is an ACP feature
  (`_gobble/steer` and `_gobble/follow_up`); the terminal sends one prompt at a time.
- **The enhanced TUI mode.** `internal/tui` is a placeholder. The line session above is the
  terminal mode.
- **A question with no terminal.** In print mode and under `gobble acp` there is no terminal to ask
  on, so a question is refused unless a rule decided it, or `--yes` allows it once.
