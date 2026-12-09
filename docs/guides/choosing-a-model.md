# Choosing a model

gobble can use the models of every provider you have a credential for, and a session can move
from one to another mid-conversation. Each session has a model and a thinking level. This page says
how they are chosen and switched, how `--model` finds the model you mean, and how to browse the
providers and their models. `--model` follows Pi's rules and Pi's messages, so a Pi `--model`
argument works unchanged.

## How a run's model is chosen

From the first that applies:

1. **`--model`**, with `--provider` when you give one. Every session the run opens starts on the
   model, a resumed one included. `gobble acp --model …` does the same for an ACP client's sessions;
   the flag goes after `acp`, and `gobble --model … acp` is refused. A model gobble cannot use is an error; the run does not fall to
   another.
2. **The `defaultProvider` and `defaultModel` settings.** `defaultModel` is a new session's model,
   its id exactly; it is used only with `defaultProvider`. When that provider has no credential, or
   its listing refused the key or found its quota spent, gobble warns and goes on to the next step.
3. **The newest of your recent models** whose provider has a credential and was not refused. gobble
   keeps the last ten models you chose, with `/model`, an editor's model menu or `--model`, in
   `recent-models.json` in its state directory.
4. **The first provider, in the SDK's registry order (gemini, openai, claude, grok, opencode-zen,
   opencode-go, huggingface, kilo, together), with a credential** from any of its sources
   ([credentials](credentials.md)), with the first model its listing offers. When several have one,
   the line session says so before the first prompt:

   ```text
   Starting on Gemini (gemini), the first provider with a key; /model switches, and the defaultProvider setting or --model chooses where a run starts.
   ```

`/model <model> --default` in a session switches to the model and saves it, and its provider, as
`defaultModel` and `defaultProvider` in your own settings file, so new runs start on it;
`/model --default` saves the session's model.

A second model, `smallModel` (`provider/id`, set only in your own settings file), names each new session
from its first prompt; it is sent that prompt. Its provider needs a credential too, and gobble warns once when
it has none. Empty, the default, names no session.

`--thinking` sets the thinking level: `default`, `off`, `minimal`, `low`, `medium`, `high`, `xhigh` or
`max`. Without it, a new session starts at `defaultThinkingLevel`, and a resumed one keeps its own. A level
the model does not offer is clamped to the nearest one it does, higher first. `max` is sent as `max`, and
the provider steps it down to the highest effort the model takes, where the model does not take it.

`default` sends no reasoning setting, so the service decides, whatever the model lists. Every model
offers it, first, in `/thinking` and the client's thinking menu; a model's facts (`gobble models info`,
the model menu's range) list only its own levels. From gobble `v0.12.0` it is `defaultThinkingLevel`'s
default, so a new session reasons as sessions did before; a session file that records no level, as
every session made before `v0.12.0` that never changed level, resumes at `default`, and a new session
that starts at any other level records it. A settings file or session that names `off` keeps `off`.
A session's title asks the model's lowest level after `default`.

`off` is sent as the model's own `none`, which turns reasoning off, where the model's facts list
`none` (GPT-5.6, for one); elsewhere it sends no reasoning setting, and the service's default applies.
`minimal` is sent as `minimal` where the model lists it, and as `low` elsewhere. Before gobble `v0.12.0`,
`off` always sent no setting, so GPT-5.6 reasoned at its default, `medium`, and `minimal` was always
sent as `low`. The efforts listed are the catalog's; a model whose facts gobble does not know lists
no efforts, so its `off` still sends no setting, and `thinkingLevelMap` changes the levels offered, not
what is listed. A model models.json marks `reasoning: false` is sent no reasoning setting at any level.
On two routes `none` sends no setting even where the model lists it, so the service's default applies
there: Kilo's `reasoning` route and Together (go-llmprovider-sdk 0098-MADR EN20). On Anthropic's Messages
API (Claude, and OpenCode's Claude route) the SDK's `none` is no `thinking` field for a model whose
thinking can be turned off (EN21); Claude's facts list no `none`, so `off` sends no setting there
already ([0074-MADR](../decisions/0074-MADR-leave-room-for-reasoning-in-the-title-cap.md)).

## What `--model` accepts

- **`provider/id`**, such as `openai/gpt-6-luna`. Pi's provider names work too: `anthropic`,
  `google` and `xai` mean `claude`, `gemini` and `grok`.
- **An id alone**, such as `gpt-6-astra`, when one provider has it. When several do, gobble picks
  the one whose credential is set, and otherwise asks you to say which.
- **Part of an id or a name**, such as `sonnet`. An undated id is preferred over a dated one, such
  as `-20261001`, and then the highest id.
- **A thinking level after a colon**, such as `sonnet:high`. `--thinking`, when given, wins over it.
- **`--provider` with any of these**, to look in one provider only. `--provider` on its own is
  refused, since it needs a model.

gobble looks among the models it knows without asking any provider: each provider's curated
models, the models in its catalog that can call tools, and the ones `models.json` adds
([guide](models-json.md)). It resolves `anthropic/sonnet` like this:

```text
$ gobble models info anthropic/sonnet
provider  claude
model     claude-sonnet-5-5
name      Claude Sonnet 5.5
context   1000000
max-out   128000
input     text, image, pdf
thinking  low, medium, high, xhigh, max
limit     required on its wire
cost      input $2, output $10, cache read $0.1, cache write $2.5, per million tokens
data      models.dev, fetched 2026-11-25 09:30 UTC (3 hours ago)
```

`limit` says whether the model's wire requires an output limit on every request (Anthropic's Messages API does),
or leaves it optional.

An id three providers have, with no credential set, needs its provider:

```text
$ gobble models info gpt-6-luna
Error: Model "gpt-6-luna" is ambiguous across providers: openai/gpt-6-luna, opencode-go/gpt-6-luna, opencode-zen/gpt-6-luna. No matching provider is authenticated. Use --provider or provider/model.
```

A model gobble does not know is an error, exit status 2:

```text
$ gobble --model nosuch-zz -p hello
Error: Model "nosuch-zz" not found. Use --list-models to see available models.
```

Under a provider gobble knows, an unknown id is used as given, with a warning, so a model newer
than gobble's catalog still works. gobble then knows nothing of its window, price or levels, unless
`models.json` describes it. Here no credential is set, so the run stops before any request:

```text
$ gobble --model openai/gpt-7:high -p hello
Warning: Model "gpt-7" not found for provider "openai". Using custom model id.
Error: no model credential: --model is openai/gpt-7; set OPENAI_API_KEY
```

## Switching in a session

`/model` with nothing after it lists the models you can switch to, numbered: the session's model,
your recent ones, then a heading for each provider with its state (below) and a table of its
models, each with its window, its input and output price per million tokens, and whether it
thinks. Then:

- **`/model 7`** switches to entry 7 of that list.
- **`/model provider/id`**, such as `/model claude/claude-sonnet-5-5`, or an id only one provider
  offers, switches to it.
- **`/model claude`** switches to the model you last used of that provider, else its first.
- **`/model` with other words**, such as `/model sonnet` or `/model vision`, lists the entries that
  match, keeping their numbers, so `/model N` picks one. Where that provider's listing is live, a
  word matches its facts: `vision` finds a model that takes images, and `200k` one whose window is
  at least 200k. Models the listing does not hold match by id.

The conversation goes on, on the new model, another provider's included. The new model is sent the
conversation's text and tool calls; the earlier model's thinking, and the data a provider keeps
with it, are not, since another model cannot read them. When the new model's window is smaller
than the conversation, the switch says so and suggests `/compact`. A provider whose key was refused
is not offered, and `/model` to it says why.

Editors that speak ACP show the same models in their model menu, grouped by provider, your recent
ones first.

## Resuming with another model

A resumed session goes on with the model it last used, when that provider still has a credential
and was not refused; otherwise with the run's, and a warning. `--model` and `--thinking` win over a
session's saved choice under `-c`, `--session` and `--fork`. The change is written to the session,
as `/model` and `/thinking` write theirs, so the next resume keeps it. In a session, `/model` and
`/thinking` change the session's model and level; only `--default` changes where new runs start.

## Browsing the providers

`gobble providers` lists every provider gobble has, with where its credential comes from and how
you can sign in. It asks no provider anything:

```text
$ gobble providers
provider      name                credential                             sign-in
gemini        Gemini (Google)     none — gobble auth login gemini        API key
openai        OpenAI              none — gobble auth login openai        API key; Use your ChatGPT plan with this app
claude        Claude (Anthropic)  none — gobble auth login claude        API key
grok          Grok (xAI)          none — gobble auth login grok          API key; Sign in with xAI; Sign in with xAI (device code)
opencode-zen  OpenCode Zen        none — gobble auth login opencode-zen  API key
opencode-go   OpenCode Go         none — gobble auth login opencode-go   API key
huggingface   Hugging Face        none — gobble auth login huggingface   API key
kilo          Kilo Gateway        none — gobble auth login kilo          API key; Sign in with Kilo (device code)
together      Together AI         none — gobble auth login together      API key
ollama        Ollama (local)      runs on your machine, no key           —
```

A credential shows as `env: OPENAI_API_KEY`, `auth.json: key` or `auth.json: sign-in`, by where
gobble found it. `--check` lists each provider with a credential, and Ollama, and adds its state;
`--json` prints the same rows as JSON. A listing never spends a generation. The states:

- **live**: the provider listed its models just now;
- **stale**: the models it listed in an earlier run, with their age, while this run's listing
  runs or after it failed for a moment;
- **not checked**: the provider lists its models without a key, so the listing cannot say whether
  the key works;
- **not listed**: the listing failed, offline or unavailable; gobble offers the models it knows;
- **no listing**: the same for a ChatGPT plan sign-in, whose models are the plan's own: the
  listing failed or listed no model, so nothing is offered, and gobble does not offer its own
  list, which the plan refuses. The reason says which: "(offline)", "(timed out)", "(HTTP 503)",
  "(unreadable listing)" or "(lists no models)". The state clears when a listing succeeds;
- **listing**: the listing has not answered yet;
- **key rejected**, **quota exhausted**, **not permitted**: the provider refused the key, with the
  HTTP status, and its models are not offered until a listing succeeds or you sign in again;
- **no credential**: none is set, with the variable to set and the `gobble auth login` to run.

In a session, `/providers` shows the same table, each provider with its state, and a turn the
provider refuses for its key, its quota or its permissions marks it so for the rest of the session,
or until you sign in again. A quota whose provider said when it lifts is marked until then: the
mark reads, say, "quota exhausted (HTTP 429) — resets 14:05", and after that time the provider
is offered again. A quota that did not say when it lifts is marked for an hour at most, and the
provider's next successful turn, or session title, that began after the mark clears that provider's mark at once, whatever it
records (quota exhausted, key rejected or not permitted); a cancelled turn clears nothing.

With a ChatGPT plan sign-in, the picker, `/model`, `/models openai`, `gobble models list` and
`--model` use the plan's own listing and never the models gobble knows: while the listing runs
nothing is offered from it, and if it fails the provider shows as **no listing** with its reason
and the reason is also the run's warning ("model listing failed (offline); no models offered").
`--model openai/<id>` still works with a failed listing: an id the listing does not hold is taken
as you gave it, with no custom-id warning, and the plan answers it as it will. A listing kept from
an earlier run is shown only for the same sign-in and account: an API key's is never shown to a plan
sign-in, nor another account's to this one.

## Listing the models

`gobble models list` lists the models of the providers whose credential is set: the models gobble
knows, and those the provider's own listing adds. Words after it filter the list. Where a listing
is live, its matches come first, facts included: `vision` finds a model that takes images, and
`200k` one whose window is at least 200k. Models that listing does not hold then match by id.
With no words, the table is sorted by provider, then id. `--list-models` does the same:

```text
$ gobble models list luna
provider  model         context  max-out  thinking  images
openai    gpt-6-luna    1.1M     128K     yes       yes
openai    gpt-5.6-luna  1.1M     128K     yes       yes
```

A fact gobble does not know prints as `-`. With no credential set, the list says which variables to
set:

```text
$ gobble models list
No models available. Set one of GEMINI_API_KEY, OPENAI_API_KEY, ANTHROPIC_API_KEY, XAI_API_KEY, OPENCODE_API_KEY, HF_TOKEN, KILO_API_KEY, TOGETHER_API_KEY.
```

`--provider ID` lists one provider's models, Ollama's included. A provider with no credential
shows the models gobble knows of it, and says so:

```text
$ gobble models list --provider claude sonnet
provider  model                       context  max-out  thinking  images
claude    claude-sonnet-5-5           1M       128K     yes       yes
claude    claude-sonnet-5             1M       128K     yes       yes
claude    claude-sonnet-4-5           200K     64K      yes       yes
claude    claude-sonnet-4-5-20250929  200K     64K      yes       yes
claude    claude-sonnet-4-6           1M       128K     yes       yes

claude has no credential: these are the models gobble knows of it. gobble auth login claude sets one.
```

`--all` lists every provider's models, the known ones of those with no credential, named in a note
after the table. In a session, `/models claude` lists one provider's models and `/models` every
provider's, words after either filtering them, numbered as `/model` numbers them; a provider you
cannot use yet shows its state and the models gobble knows of it.

`gobble models info <model>` takes what `--model` takes, and prints what gobble knows of that one
model, as above, its last line the model data it read.

## Where the model facts come from

A model's name, window, output limit, input kinds, thinking levels and prices come from
[models.dev](https://models.dev)'s model data, which gobble keeps a copy of in its cache directory
(`model-data/models-dev.json`, beside `attempt.json`, the last download any gobble started), with
`models.json` above it ([guide](models-json.md)). Every run reads the copy when it starts and
never waits for the network. A model call, `gobble models list` or `gobble models info` downloads it
again in the background once it is `modelData.refreshHours` old (a day by default), never before
the first prompt, and about once an hour at most: each gobble skips the download when any gobble
finished one within the hour, or started one in the last two minutes that has not finished, but no
lock stops two that start at the same moment, and a download cut short because gobble exited does
not hold the next one back. An unchanged document costs a reply
with no body. A download with no models is never kept, nor, against a copy
from the same place, one that lacks a section the copy has or holds under half its models.
gobble carries no model data of its own: until it has a copy, models are unknown (no window, so nothing
compacts until the service refuses a prompt; an assumed output limit of 16,384; no prices; thinking levels
off to xhigh; only the models gobble names itself), `gobble models list` shows `-` for each fact, and the
data line says `none`.

A session keeps the model data it started with, so a download during it changes none of its
facts, nor what its requests read of them (the route an OpenCode model takes, a model's efforts); a
session that started with none takes the first download, and its next prompt uses it. `/context`
ends with it:

```text
Model data: models.dev, fetched 2026-11-25 09:30 UTC (3 hours ago)
```

Once the copy is older than `modelData.warnDays` (7 days by default), gobble warns once a run, with
why the last download did not replace it:

```text
$ gobble models list
Warning: model data was fetched 9 days ago from models.dev; gobble models refresh fetches it again; the last download failed: offline
```

`gobble models refresh` downloads it now, whatever its age, and says what it did; it exits 1 when
it could not fetch, a check refused the download, or it could not save it, and the copy is then
kept. `--force` saves a download a section or size check refused, but never one with no models:

```text
$ gobble models refresh
Model data: fetched from models.dev at 2026-11-25 12:30 UTC: 782 models in 9 sections; it replaces the copy fetched 2026-11-24 08:10.
```

In `settings.yaml`, `modelData.refreshHours: 0` never downloads on its own (`gobble models refresh`
still does), and `modelData.warnDays: 0` never warns; they can be at most 8760 and 3650.

## Completion

With shell completion installed (`gobble completion --help` says how), `--provider` completes the provider ids, and
`--model` completes `provider/id` from the models gobble knows, then the thinking levels after a
colon. Completion asks no provider, so a model only the live listing has is not offered there.
