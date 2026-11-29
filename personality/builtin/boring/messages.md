# Boring

The messages gobble has always shown, one per key. Every other personality's
messages fall back to these, and carry exactly their placeholders (0022-MADR
D5). Placeholders are names in braces; a value that was quoted before is
given quoted.

## retry.offline

waiting for the network

## retry.empty_reply

retrying: empty reply (attempt {attempt} of {max})

## retry.attempt

retrying: {cause} (attempt {attempt} of {max})

## compaction.start

compacting the conversation ({reason})

## compaction.failed

compaction failed: {error}

## compaction.failed.paused_turn

compaction failed: {error} (automatic compaction paused for this turn)

## compaction.failed.paused_session

compaction failed: {error} (automatic compaction paused until a compaction succeeds or the model changes)

## turn.working

working

## turn.stop.max_tokens

max_tokens

## turn.stop.max_turn_requests

max_turn_requests

## turn.stop.refusal

refusal

## turn.stop.cancelled

cancelled

## turn.stop.max_tokens_tool

The reply hit the output limit while writing a tool call, so the call was dropped. Ask again, or set maxTokens for {model} in models.json.

## model.limit.user_over

models.json asks for {asked} output tokens for {model}; the service stated {stated}, which gobble sends.

## model.limit.unknown

No source states {model}'s output limit; gobble asks for at most 16,384 tokens (assumed), fitted to the window; set maxTokens for {model} in models.json to change it.

## model.limit.learned

The service stated {model}'s output limit as {stated} tokens; gobble sent the call again at that and keeps it for a day.

## lines.hidden

{n} lines hidden (--verbose shows all)

## transcript.earlier-output

(earlier output is not shown again)

## command.unknown

Unknown command /{name}. /help lists the commands.

## help.heading

Commands:

## usage.heading

Session usage

## usage.cost_unknown

Cost: unknown (no price for {model} in the catalog)

## usage.estimated

These counts are estimated: the provider did not report usage.

## usage.no_account

Account and rate-limit figures are not reported by {provider}.

## session.heading

Session Info

## model.none

No models are offered: no model provider is configured.

## model.current

Model: {model}

## model.list

Models: {models}

## model.unknown

Unknown model {model}. Available models: {models}.

## model.set

Model: {model}

## thinking.current

Thinking level: {level}

## thinking.list

Levels: {levels}

## thinking.unknown

Unknown thinking level {level}. Available levels: {levels}.

## thinking.set

Thinking level: {level}

## mode.current

Mode: {mode}

## mode.list

Modes: {modes}

## mode.unknown

Unknown mode {mode}. The modes are {modes}.

## mode.already_plan

Already in plan mode.

## mode.plan_on

Mode: plan. Files cannot change and commands cannot run until the user approves a plan.

## mode.set

Mode: {mode}

## name.current

Session name: {name}

## name.usage

Usage: /name <name>

## name.normalized

Session name was normalized from {from} to {to}.

## name.set

Session name set: {name}

## fork.none

No messages to fork from yet.

## fork.list

Send /fork <entry> to start a new session before one of these messages:

## fork.nothing_before

Nothing comes before that message; start a new session instead.

## fork.no_message

No user message {id} in this session. /fork lists them.

## fork.done

Forked to session {id}.

## clone.none

Nothing to clone yet

## clone.done

Cloned to session {id}.

## todos.none

no todo list

## compact.start

Compacting the conversation…

## compact.failed

Compaction failed: {error}

## compact.done

Compacted from {tokens} tokens.

## personality.current

Personality: {name}

## personality.list

Personalities:

## personality.set

Personality: {name}

## personality.unknown

Unknown personality {name}. The personalities are {names}.

## personality.declined

Bombastic was not chosen; the personality stays {name}.

## humor.two

There is no humor level 2. The levels are 1, 3, 4 and 5.

## humor.unknown

Unknown humor level {level}. The levels are 1, 3, 4 and 5.

## trust.untrusted

this project is not trusted: its .gobble files and skills are not loaded; gobble trust trusts it

## trust.current

This project, {root}, is {decision}.

## trust.saved

Saved: {path} is {state}. It applies from this project's next session.

## trust.not_saved

Nothing was saved.

## trust.failed

The decision was not saved: {error}

## trust.unavailable

This agent cannot save a trust decision; gobble trust saves one.

## permissions.defaults

With no rule, a read-only built-in tool runs, and every other call asks, an MCP tool's among them; a path outside the workspace asks.

## permissions.rule

{number}. {rule} ({from})

## permissions.none

No rules are set.

## permissions.limits

Whatever the rules say, a write under .git or ~/.ssh, or to gobble's credential, trust or permission files, is refused;
a write to gobble's or the project's configuration, an AGENTS.md or the project's skills, and every delete, asks.

## permissions.removed

Removed {rule} ({from}).

## permissions.fixed

Rule {number}, {rule}, is set in {from}; change it there.

## permissions.no_rule

There is no rule {number}; /permissions lists them.

## permissions.added

Added {rule} ({from}).

## permissions.bad

That is not a rule: {error}

## permissions.usage

/permissions lists the rules; /permissions remove N removes one;
/permissions allow|ask|deny RULE [session|project|global] adds one, to the session by default.

## permissions.misordered

The scope goes last: `/permissions {effect} {rule} {scope}`.

## permissions.full_auto

For full auto, set permissions.allowBypass: true in the global settings (gobble config set permissions.allowBypass true),
then /mode bypass in a new session: it asks nothing, but deny rules and gobble's limits still hold.
/permissions allow * global instead allows every tool in every project, unless a project's or the session's own rule says
otherwise, and within gobble's limits.

## permissions.failed

{rule} was not saved where you chose: {error}. It applies to this session.

## prompt.untitled

Run the tool call

## prompt.patterns

Patterns: {patterns}

## prompt.allow

Allow

## prompt.reject

Reject

## prompt.once

once

## prompt.session

session

## prompt.project

project

## prompt.everywhere

everywhere

## prompt.hides

(hides the tool)

## prompt.say_why

reject and say why

## prompt.cancel

cancel

## prompt.allow_once

allow once

## prompt.always

always

## prompt.deny

deny

## prompt.never

never

## prompt.deny_why

deny and say why

## prompt.echo.allow_session

allow for this session

## prompt.echo.allow_project

allow for this project

## prompt.echo.allow_everywhere

allow everywhere

## prompt.echo.reject_once

reject once

## prompt.echo.reject_session

reject for this session

## prompt.echo.reject_project

reject for this project

## prompt.echo.reject_everywhere

reject everywhere

## prompt.echo.say_why

reject
