# gobble's voice

gobble speaks in one of four voices, and every text it shows you — and every text it shows a model
— can be replaced from a file. This page says which voices there are, how to choose one, how to
write your own, and how to change the texts underneath.

For the session's own commands, see [the terminal mode](terminal-mode.md).

## The four voices

| Voice | Level | What it is like |
| :--- | :--- | :--- |
| `boring` | 1 | gobble's plain text, with no humour |
| `dry` | 3 | Impeccably polite, quietly devastating: a butler's restraint and a physicist's precision |
| `snarky` | 4 | Deadpan, a little exhausted, and painfully aware of the odds |
| `bombastic` | 5 | Magnificent, certain, often wrong, furious about it, and loyal to the bone |

`dry` is the default. `boring` is also called `plain` or `normal`.

Every voice keeps the same rules: state facts plainly, claim only what a tool's output shows, admit
a mistake plainly, and leave the code, the commits and the documentation out of character. The
rules outrank the voice, whatever it is.

## Choosing one

```sh
gobble --personality snarky -p "what did you just do?"   # for one run
```

In a session, `/personality` lists the voices with their level and their summary, and switches to
one. The `personality` setting is the global file's alone; a project cannot set it.

`bombastic` is level 5, and it insults you and your decisions. gobble asks before it speaks, once
per user:

```text
Bombastic insults you and your decisions. It does what you choose, and it keeps gobble's house
rules. Switch to it?
```

A yes is remembered as `bombasticAccepted: true` in your settings, and the voice is used from then
on. A no, or no answer at all, leaves the session on `dry`.

## Your own voice

A personality is a directory under `personalities/` in gobble's config directory:

```text
~/.config/gobble/personalities/tired/
  personality.md    the brief: who gobble is
  messages.md       the messages gobble says
```

`gobble personality path` prints the directory. `gobble personality list` shows each voice, its
level, its summary and where it comes from; `gobble personality show <name>` prints a brief, and
`gobble personality show <name> <key>` one message.

A directory named after a built-in — `dry/` — **changes that built-in**: its `personality.md`
replaces the brief (keeping the built-in's name and level) and its `messages.md` replaces the
messages it names, the rest staying as they were. A directory with any other name **is a
personality of your own**, and is listed after the built-ins.

The brief is front matter and prose. The front matter names it, gives its level from 1 to 5, and
gives the one-line summary the list shows; the body is the brief the model reads, as written:

```markdown
---
name: tired
level: 2
summary: A tired but thorough engineer at the end of a long shift.
---
You are gobble, a tired but thorough engineer.

Short sentences. No jokes about the deadline.
```

The messages are a catalog: each message is a level-two heading naming its key, followed by its
variants, one per bullet or one paragraph. A placeholder is a name in braces, and `{{` and `}}`
are literal braces.

```markdown
## retry.offline

- The network is out. Waiting ({reason}).
- No connection yet. Still waiting ({reason}).

## compaction.start

- The conversation got long. Summarising it ({reason}).
```

Three rules hold for a catalog:

- every key is one gobble has; a key nobody has is refused;
- every variant of a key keeps the placeholders the built-in voice has for that key;
- a key your catalog leaves out falls back to the built-in's, so a catalog with only the two
  messages above is enough.

A `messages.md` that is missing is not an error: every message then falls back to the built-in's.

## Changing every text

The model-facing texts are files too, in `prompts/` inside the personalities directory. Each file's
name is the prompt's id, and each replaces that prompt whole:

| File | What it replaces |
| :--- | :--- |
| `tools.md` | The system prompt's tools section |
| `rules.md` | The system prompt's rules section |
| `tool.<name>.md` | A built-in tool's description, as the model sees it (`tool.read.md`, `tool.bash.md`, …) |
| `compaction.system.md` | The prompt that starts a compaction |
| `compaction.summary.md` | The prompt that writes the summary |
| `compaction.update.md` | The prompt that folds the previous summary into the next |
| `compaction.turn_prefix.md` | The prompt that opens a turn after a compaction |

A file that names no prompt gobble has, or one that fails its check, is left out with an error
naming the file and the rule. `gobble personality check` checks every file that changes gobble's
text and says what is wrong with it.

`gobble personality reset <target>` removes your files again, after asking: a personality's
directory, or `prompts/` and one prompt's id.

## A project's voice

A trusted project may hold its own `personalities/` under `.gobble/`. For that session, the
project's voices are used instead of the ones in the config directory; an untrusted project's are
held back.

The same is true of a project's `prompts/` directory: its `tools.md` and `rules.md` replace the
user's, its `compaction.*.md` replace the user's one prompt at a time, and its `tool.<name>.md`
replace the description of the tool they name.
