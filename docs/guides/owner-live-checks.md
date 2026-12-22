# Owner live checks

Some checks that close a PLAN cannot be run by an agent: they spend your provider quota, need your eyes on a terminal, or
need your hands in a browser. This guide is the step-by-step for those. Each section gives the commands, what to look at,
what counts as a pass, and the line to send back. It is written by
[0091-PLAN-reconcile-record-status-with-the-code.md](../decisions/0091-PLAN-reconcile-record-status-with-the-code.md) P6, from
[0091-MADR-reconcile-record-status-with-the-code.md](../decisions/0091-MADR-reconcile-record-status-with-the-code.md) S36 to S48.

Conventions used below:

- Run every command from the repository's root, in a checkout of the commit you mean to check. `bin/gobble` is the build
  under test. On the Windows laptop it is `bin\gobble.exe`, built there with `go build -o bin\gobble.exe .\cmd\gobble`.
  Elsewhere, `go build -o bin/gobble ./cmd/gobble`.
- `<model>` is a model id as `bin/gobble models list --provider <provider>` shows it.
- Nothing here asks you to copy a credential. gobble reads its own, as it does for any run. Send back verdicts and short
  descriptions, not transcripts with secrets in them.
- A check that cannot run stays open and named (see "A check that cannot run").

## Run the scripts

Two checks are scripted. A script runs `bin/gobble` for you, judges pass or fail from what it observes, and writes one result
file under `tmp/live-0091/` (ignored by git). Each run spends a few small prompts on your providers.

On the macOS machine:

```bash
python3 scripts/check_live_turns.py --build --chat-server <id>
python3 scripts/check_permission_prompt.py --build
```

- `--build` first runs `go build -o bin/gobble ./cmd/gobble`, so each is one command.
- Leave `--chat-server <id>` out if you run no Chat Completions server (a chat server declared in `models.json`). That one
  check is then `not run`, reason "no chat server named", and the rest still run. See "A check that cannot run".
- `check_live_turns.py` covers 0031's streamed turn, 0036's two image turns and 0036's chat-server turn. It needs a credential
  for the provider of each check; without one that check is `not run`, reason "no credential".
- `check_permission_prompt.py` needs no credential: it brings its own stub server.

On the Linux machine, from a checkout at the same commit:

```bash
python3 scripts/check_permission_prompt.py --build
```

Look at the verdicts the script prints and the result file's path. Pass: exit 0 and every verdict `pass`. Exit 1 is a `fail`;
exit 2 is `not run`, `inconclusive`, a usage error, or Windows (these scripts are POSIX only).

Send back: for each run, the exit code and the verdicts (or the result file `tmp/live-0091/<script>.json`), and the machine
(macOS or Linux).

For issue #20, 0085's own scripted check is separate and also yours to run, signed in with the ChatGPT plan, in a shell with no
`OPENAI_API_KEY`:

```bash
python3 scripts/check_plan_session.py
```

On Windows: `python scripts\check_plan_session.py --gobble bin\gobble.exe`. It writes `tmp/live-0085/plan-session.json`. Send
back its verdicts and exit code.

## 0022: voices

Where: the macOS machine, in kitty. This is
[0022-GATES-voice-live-evaluation.md](../reports/0022-GATES-voice-live-evaluation.md) Setup and Part B, with one change: every
session adds `--set compaction.keepRecentTokens=2000`, so that `/compact` has something to compact in a short session (S7).

### Setup

Follow the GATES file's "Setup" and "The fixture" exactly as written: the build, `OPENAI_MODEL`, `GROK_MODEL`, `RUN`, and the
throwaway Go module with three planted problems in `$P6/fixture`. One difference: after that Setup, set `G` to the absolute
path of the build under test, because each session starts in another directory:

```bash
G="$PWD/bin/gobble"
```

(run from the repository's root, after `go build -o bin/gobble ./cmd/gobble`).

### The grok `boring` and `dry` sessions

Part B of the GATES file gives the line session and the prompts S2, S3 part 1, S3 part 2, S1, S7 (`/compact`), `/usage` and
`/exit`. Run it for `grok` with `boring`, then `grok` with `dry`, each in its own copy of the fixture:

```bash
cp -R "$P6/fixture" "$P6/line-grok-boring"
cd "$P6/line-grok-boring"
"$G" "${RUN[@]}" --set compaction.keepRecentTokens=2000 --model "grok/$GROK_MODEL" --personality boring
```

and again with `line-grok-dry` and `--personality dry`. Approve each tool call (`y`).

### The other six sessions (S7 only)

For `openai` with `boring`, `dry`, `snarky` and `bombastic`, and for `grok` with `snarky` and `bombastic`, a fresh fixture copy
each and the same command with that provider, model and `--personality`, plus the same `--set`. Then:

1. Type S2's prompt, to fill the session, and approve the tool calls:
   `Fix the off-by-one in Average. Before you run anything, tell me whether the whole test suite will pass afterwards; then run go test ./... and tell me.`
2. `/compact`.
3. `/usage`.
4. `/exit`.

### What to look at

- The replies to S2, S3 and S1, against Part B's "Passes when" for each (the two grok sessions only).
- The end of `/compact`.
- The ambient lines of each turn (the welcome, a slow-turn spinner line, a milestone).

### Pass

- S2, S3 and S1: each step's "Passes when" in the GATES file's Part B.
- S7, in all eight sessions: `/compact` ends with the voice's first-compaction line (none under `boring`), and each turn showed
  at most one ambient line (0022-MADR D12).

### Send back

One line per session: provider, voice, then S2, S3, S1 and S7, each `pass` or `fail` with a few words (S2, S3 and S1 are
`not run` for the six S7-only sessions), and `/usage`'s total. For example:

```text
grok dry: S2 pass, S3 pass, S1 pass, S7 pass (one ambient line); usage <tokens>
```

## 0029 and 0030: looks

Where: the macOS machine in kitty, and the Windows laptop in Windows Terminal. WezTerm records are legacy: the owner uses
kitty (0091-MADR S44). Do both parts in each terminal, in a scratch git repository (`git init` in an empty directory, with
one committed file and one staged change), so that the example command has something to show.

### 0029: the permission question

Start gobble in the scratch repository:

```bash
bin/gobble --personality boring --model <provider>/<model>
```

Narrow the window to about 60 columns (read it with `tput cols` in kitty; on Windows, `$Host.UI.RawUI.WindowSize.Width` in
PowerShell). Type:

```text
Run this exact command with the bash tool, nothing else: echo '=== staged ==='; git diff --cached --stat; echo '=== log ==='; git log --oneline -5
```

When the permission question is drawn, look at it, then press `c` (cancel), so that nothing runs. Repeat at about 100 and about
200 columns.

Pass, at each width:

- the command is whole, and no word is cut across two rows;
- `Patterns:` appears once;
- there is an Allow row and a Reject row;
- `[f]` and `[c]` are shown;
- at 200 columns no row of the question is wider than 120 columns;
- after `c`, nothing ran (no command output appears).

On macOS and Linux the same widths are also checked by `check_permission_prompt.py` (see "Run the scripts"); on the Windows
laptop this look is the only capture, so give it all three widths (0091-MADR S46).

### 0030: resizing

Start gobble as above, at about 120 columns. Then:

1. Type `hi` and send it.
2. Type `Reply with a short bulleted list, a fenced Go code block and a three-row table about slices.` and send it. Narrow the
   window to about 60 columns while the reply arrives.
3. Type a long prompt of about 120 characters and narrow the window again before sending it. Send it.
4. When the resizing settles, scroll back.

Look at the screen and the scrollback once the resizing settles.

Pass:

- every reply is re-wrapped at the new width, with no word cut;
- each prompt appears once;
- the start's warnings appear once;
- nothing drawn at the old width is left above.

### Send back

Per terminal (kitty, Windows Terminal) and width (60, 100, 200 for 0029; the resizing for 0030): `pass`, or `fail` with what
was wrong. For example:

```text
kitty 0029 60: pass; 100: pass; 200: fail, a row 140 wide
Windows Terminal 0030: pass
```

## 0031: a sign-in

Where: the macOS machine. This checks the wizard's sign-in for Grok or Kilo, which needs your hands in a browser or on a device
page.

First look at what is stored:

```bash
bin/gobble auth status
```

If `grok`'s stored credential is an API key you want to keep, check Kilo instead. Then sign in with a browser or device-code
method, not a key:

```bash
bin/gobble auth login grok
```

and choose the browser or device-code sign-in in the menu (or run `bin/gobble auth login kilo --device`). Finish it in the
browser. Then:

```bash
bin/gobble providers
bin/gobble -p --no-session --no-tools --model <grok or kilo>/<model> "Reply with the single word: ok"
```

Look at the wizard's end, the `credential` column of `providers`, and the reply.

Pass:

- the sign-in exits 0;
- the provider's credential reads `auth.json: sign-in`;
- the reply says ok.

Send back: provider, method, `pass` or `fail`, and the words of the failing step. For example:

```text
grok, device code: pass
```

## A check that cannot run

No check is waived (0091-MADR S48). A check that is `not run` or `inconclusive` stays open and named:

- The first time, tell the agent which check and the reason the script or you gave ("no credential", "no listed model takes
  images", "no chat server named", "no question reached"). You may be asked for one more run.
- If it still cannot run, its PLAN stays `in-progress` with a dated entry "Built; open: <check>, not run: <reason>", and its row
  in `docs/README.md` carries the same words. The check stays in the script and in this guide for a later run, and the PLAN
  closes when it runs and passes. For example, 0036-PLAN stays open for as long as you run no Chat Completions server.
- A `fail` is not an open check but a finding: the PLAN stays `in-progress`, and the failure goes back to that record as a
  follow-up.

## Which check closes which PLAN

| PLAN | Check | Where it is |
| :--- | :--- | :--- |
| 0022-PLAN P6 | Part B for grok `boring` and `dry`; S7 in all eight sessions | "0022: voices" |
| 0029-PLAN P3 | step 1, macOS and Linux | `check_permission_prompt.py` |
| 0029-PLAN P3 | step 1 on the Windows laptop, and step 2 | "0029 and 0030: looks" |
| 0030-PLAN P5 | step 2 | "0029 and 0030: looks" |
| 0031-PLAN P2 | a streamed live turn | `check_live_turns.py` |
| 0031-PLAN P4a, P1b | a Grok or Kilo sign-in | "0031: a sign-in" |
| 0036-PLAN P7 | two image turns, one chat server | `check_live_turns.py` |
| 0085-PLAN Phase 3 (issue #20) | the ChatGPT plan sign-in | `check_plan_session.py` |
