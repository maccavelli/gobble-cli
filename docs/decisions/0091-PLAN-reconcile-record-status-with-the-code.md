---
status: in-progress
date: 2026-12-22
associated-madr: "0091-MADR-reconcile-record-status-with-the-code.md"
---
<!-- markdownlint-disable MD013 MD024 MD033 MD036 MD060 -->

# Implement reconciling each record's status and index row with what is built

Associated MADR: [0091-MADR-reconcile-record-status-with-the-code.md](0091-MADR-reconcile-record-status-with-the-code.md)

*(2026-12-22, first draft, with the MADR's first draft. Q1 and Q2 are open; P2's steps for S18's status, S19 and S21 wait for
their rulings, and nothing else does. This PLAN stays `proposed` until the owner approves it.)*

*(2026-12-22, later: the owner ruled Q1, "provide guidance for what i need to run, or script it for me.", and Q2, "Accept each,
dated note (Recommended)" (MADR S4, S5, S36 to S47). Steps 2.7 and 2.9 are restated; P5, the two owner-run scripts, P6, the
owner guide, and P7, the owner's runs and the five close-outs, are added. Nothing waits on a ruling. This PLAN stays `proposed`
until the owner approves it.)*

*(2026-12-22, after the delta review of that pass: P5's steps gain MADR S37, S38, S39 and S41's restated cases and plants,
each marked "review"; P7 step 2 waits on MADR S48, open on Q3, for a check that stays `not run`.)*

*(2026-12-22, approved. The owner ruled Q3, "Stay open, named (Recommended)" (MADR S48), and approved the drafts: "Approve;
build after folding in (Recommended)". The MADR is `accepted`; this PLAN is approved and reads `in-progress`, though no phase
has started. The build starts as a separate stream after 0089 P3 commits; until then nothing in this PLAN is run. Nothing waits
on a ruling.)*

## Goal

* Every record the MADR names reads, in its front matter and its index row, what the code and the commits show.
* `make check-records` fails when an index row's status word and its record's `status:` differ.
* Issues #3, #14 and #15 can be closed by the owner with a comment that names the evidence.
* *(Q1, 2026-12-22)* The owner can run every outstanding live check of 0022, 0029, 0030, 0031 and 0036 PLANs with one command
  per script or the guide's steps, and each of those PLANs closes, or gains a follow-up, on the owner's results.

## Scope

### In scope

* P1: `scripts/check_record_status.py` (new), with its `--self-test`.
* P2: the records of rows S13 to S21: `docs/README.md`'s rows for 0002, 0022, 0026, 0029, 0030, 0031, 0036, 0049, 0052, 0063,
  0068, 0070, 0071, 0072, 0083, 0085 and 0087 PLANs and, by Q2, the 0002, 0003 and 0004 MADRs; dated entries in those PLANs and
  front matter where S1 applies; `0049-MADR-structured-quota-and-rate-limit-errors-for-acp-clients.md`'s Completion item 10; by Q2,
  the three MADRs. This pair's own rows.
* P3: `Makefile`'s `check-records` recipe (one line); `docs/guides/developing.md`; `AGENTS.md`'s "Records" list.
* P4: `tmp/0091/issue-3.md`, `issue-14.md`, `issue-15.md` (ignored, not committed).
* *(Q1, 2026-12-22)* P5: `scripts/check_live_turns.py` and `scripts/check_permission_prompt.py` (new), each with its
  `--self-test`; their lines in `docs/guides/developing.md`.
* *(Q1, 2026-12-22)* P6: `docs/guides/owner-live-checks.md` (new); its entry in `docs/README.md`'s guides list and one "I want
  to…" row; the owner's kit, `tmp/live-0091/README.txt` (ignored).
* *(Q1, 2026-12-22)* P7: dated entries in the 0022, 0029, 0030, 0031 and 0036 PLANs from the owner's results, their front
  matter where S1 applies, and their index rows.

### Out of scope

* The records of MADR S8 to S10. Any code outside `scripts/`. Any dependency. Any CI workflow file: the docs workflow already runs
  `make check-records` (MADR F11).
* Any post to GitHub by an agent without the owner's word in that turn (MADR S11). Any live run by an agent: an agent runs the
  P5 scripts only with `--self-test`, and never `bin/gobble` (MADR S39).
* A waiver of any live check (MADR S4).

## Rules for every phase

* **Re-ground first.** Each phase reads every line the MADR's facts cite for it, at the phase's HEAD. A line that moved with its
  text unchanged is recorded; a changed text is a stop.
* **Shared tree.** Another session builds 0089 and drafts 0090 in this tree. Nothing here stashes, checks out, restores, resets or
  cleans. `docs/README.md` is edited only after that session's index edits are committed, or as a patch the coordinator applies.
* **Red, then green.** The check is seen failing first: on the tree at P1's base, on MADR F1's rows; each self-test case on its
  planted input. A guard takes its red from its plant.
* **Plants.** go-shared's `scripts/plant.py`, from a clean clone at the commit the repository's current PLANs pin (P0 reads it),
  `--repo` a scratch clone of this tree, each a command plant: `python3 scripts/check_record_status.py --self-test`, whose `want`
  is the case's own `FAIL <case>:` text, so a crash cannot count as caught. *(P1 pass 2, 2026-12-22: the want is `FAIL <case>: got`, or the diff text of
  `reads-only` ("the tree changed") and `exit-codes` ("exit codes"); a crash prints `FAIL <case>: crashed`, which none matches.)* The plants file stays in the scratch directory.
* **Hosts.** P1, P2 and P4 have no heavy run: the self-test and the plants are single Python processes over temporary
  directories, run on this Mac. *(Q1, 2026-12-22)* So are P5's self-tests and plants, on this Mac; `check_permission_prompt.py
  --self-test` also runs once on the Linux machine, `run-on-host --need linux --no-wsl`, since the owner runs that script there. P3's one heavy run, `make preflight`, goes to one host that `pick-host` chooses, through
  `~/.agents/skills/available-dev-hosts/scripts/run-on-host --need any --no-wsl -- make preflight`; the record names the host.
* **Output.** Long output to `<scratch>/g0091/`; each exit code captured before any filter.
* **Staging.** The agent stages and commits nothing; the coordinator stages; the owner commits.
* **Stops.** A stop comes with evidence and three options, the recommended first, none a workaround: a cited line changed; a row
  the MADR does not decide; a plant not caught; a third pass of one phase.
* **Exit of every phase:** no blocker, every row of the phase tested, every plant caught.

## Implementation Steps

### P0: re-ground and the rulings

1. Re-ground MADR F1 to F11 at HEAD. Rerun the read-only drift scan (the MADR's F1) from the scratch directory and record its lines.
2. Record the owner's rulings on Q1 and Q2 in the MADR, quoted, and turn S4, S5, S18's status, S19 and S21 into decided rows.
   Present the MADR for acceptance. Nothing below starts before it is `accepted` and this PLAN is approved. *(2026-12-22: done in
   the draft, MADR "Owner rulings, 2026-12-22"; S36 to S47 added. At P0, re-ground F12 to F15 with F1 to F11.)*
3. Read the go-shared commit the current PLANs pin for `plant.py`; record it.

Exit: no row open; the rulings quoted; the drift scan recorded.

*(2026-12-22, after the read-only missing-case review: P1 gains S34 and S35; 0068-PLAN moves from step 2.2 to step 2.8's
mapping (MADR S15); step 2.11, the row diff (S7), is added; P3's red is corrected, its entry checks the shared tree, and step 3.2
names `developing.md:137`; P4 scans each draft before the owner sees it.)*

### P1: the check (S22 to S32, S34, S35)

| Step | Rows | Change | Test, and its red | Plant |
| :--- | :--- | :--- | :--- | :--- |
| 1.1 | S22 to S32, S34, S35 | `--self-test` written first: one case per row, each a temporary tree holding a `docs/README.md` and the records it links, with the case's expected FAIL lines and exit | the self-test against a stub script that exits 0 and prints nothing: every case prints its `FAIL <case>:` line, exit 1 | none |
| 1.2 | S22 to S32, S34, S35 | `scripts/check_record_status.py`: `main`, `read_rows`, `lead_word`, `record_status`, `compare`, `coverage`, `kind_set`; `subprocess` unused; no shell; `#!/usr/bin/env python3` | `--self-test` exit 0, every case passes | as each row names: S22 a cache file written inside `--root`; S23 the comparison inverted; S24 the FAIL dropped for PLANs; S25 the map without "completed"; S26 the strike not skipped; S27 the whole value compared; S28 unknown words passed; S29 the row skipped; S30 the row skipped; S31 a REPORT compared; S32 exit 0 on a FAIL; S34 each of its three FAILs dropped in turn; S35 the set test removed |
| 1.3 | S24, S28, S34, S35 | none: the script run on the tree at P1's base, `python3 scripts/check_record_status.py` | red at the base: exit 1, with FAIL lines for 0052-PLAN, 0063-PLAN, 0068-PLAN and 0087-PLAN (MADR F1); the record quotes them. Any other FAIL line, S34's or S35's included, is a stop: the record it names joins the MADR's table by amendment | none |
| 1.4 | all | the fifteen plants of step 1.2 through `plant.py` | each caught by its own case's text | as above |

Exit: every case green; the base's red recorded; fifteen plants caught.

### P2: the records (S13 to S21; S1 to S3, S6, S7 applied)

| Step | Rows | Change | Test | Plant |
| :--- | :--- | :--- | :--- | :--- |
| 2.1 | S16 | 0049-PLAN: a "Close-out (0091), <date>" entry citing P5a `:693`, P5b-1 `:842`, P5b-2 `:891-907` and the code of MADR F2; `status: complete`, `date`. 0049-MADR's Completion item 10: a dated note, "met", with the same evidence; the original "Open" struck | the check; review against S1 | none (S1's plant is the check's S24 case) |
| 2.2 | S15 | ~~0068-PLAN: close-out of the amendment of 2026-11-27~~ *(review, 2026-12-22: moved to step 2.8, S3's mapping; step 7's three-host `make preflight` is not shown recorded on the final tree, `:346`, `:420`)* | — | — |
| 2.3 | S14 | the rows of 0052-PLAN and 0063-PLAN lead `complete` with their dates; their text kept, a dated suffix "(status word corrected by 0091)" | the check | none |
| 2.4 | S17 | 0085-PLAN's row: `in-progress`, "Phases 1 and 2 committed (`2d2b801`, `4123aa1`); Phase 3, the owner's live check, open", and its amendment's state at that date | the check; review | none |
| 2.5 | S13 | 0087-PLAN's row leads `in-progress 2026-12-16`, "approved 2026-12-16" kept inside; only after the other session's index edits are committed (MADR S8). If they are not by P2's end, this step moves to P3's start and P3 waits for it | the check | none |
| 2.6 | S18 | 0036-PLAN: a dated correction entry quoting `:779`, citing `:650`, `:670` and the six tests of MADR F6; `:779`'s sentence struck through | review | none |
| 2.7 | S18, S19 | ~~by Q1's ruling: for 0022, 0029, 0030, 0031 and 0036 PLANs, one dated entry each naming its checks and the ruling; then S1 or the ruling's outcome; their rows~~ *(Q1, 2026-12-22)* for 0022, 0029, 0030, 0031 and 0036 PLANs, one dated "Live checks (0091)" entry each: its outstanding checks (MADR F12), how each is run (the MADR's "Scripted and guided" table: the script and check, or the guide's section), and that it closes by MADR S45 after P7; status stays `in-progress`. 0029-PLAN P3 step 2 and 0030-PLAN P5 step 2: "WezTerm" struck, "kitty (0091-MADR S44)" beside it. 0029-PLAN P3 step 1: S46's note, the Windows laptop's capture carried by the guide's Windows Terminal look. Their rows gain the dated suffix "live checks scripted or guided by 0091" (S7) | the check; review | none |
| 2.8 | S15, S20 | for 0002, 0026, 0068 (its amendment of 2026-11-27, `68cc159`), 0070, 0071, 0072 and 0083 PLANs, S3's mapping: a table per PLAN, one line per Verification or exit item, each with its evidence (record line, commit, or a run read with `gh run list`/`gh api` read-only; for 0026 P3 the run list of P1's and P2's pushes; for 0083 the `v0.13.0` assets and `0088-PLAN-...:216-219`); then S1, or the "Built and committed; open:" entry. The open items, if any, go to the owner in one prompt | review; the tables | none |
| 2.9 | S5, S21 | ~~by Q2's ruling: the three MADRs and their rows~~ *(Q2, 2026-12-22)* each of 0002, 0003 and 0004 MADRs: a dated note, "Accepted by the owner on 2026-12-22: 'Accept each, dated note (Recommended)' (0091-MADR S5)", and front matter `status: accepted` with this step's date; nothing else in them changes. Their rows lead `accepted <date>`, the old `proposed` struck (S7) | the check; review | none |
| 2.10 | all | this pair's rows in `docs/README.md` | the check | none |
| 2.11 | S7 | none: a scratch Python script compares each edited index row with HEAD's | for each row: only the leading word changed or was struck, and a dated suffix was appended where S7 says; any other difference is listed and fixed before the exit. Seen failing first on a scratch copy with one row's parenthesis reworded | none |

Exit: `python3 scripts/check_record_status.py` exit 0 on the tree; step 2.11 clean; every S3 table recorded; every edit read back whole.

### P3: the wiring (S33)

**Entry.** The script exits 0 on the committed tree and on the shared working tree; a FAIL from another session's uncommitted
records is a stop for the coordinator, not a fix here (MADR S33).

| Step | Rows | Change | Test, and its red | Plant |
| :--- | :--- | :--- | :--- | :--- |
| 3.1 | S33 | `Makefile`'s `check-records` recipe gains `$(PYTHON) scripts/check_record_status.py` after `check_records.py --check-all` | `make -n check-records` prints `check_record_status.py`; `make check-records` exit 0. Red: a scratch clone with step 3.1 applied and one row of step 2.3 reverted: `make check-records` exits 2, with the script's FAIL line | the recipe line removed on a scratch clone: `make -n check-records` holds no `check_record_status` |
| 3.2 | S33 | `docs/guides/developing.md`: the script's line beside `check_records.py`'s (`:324`), and `:137`'s description of `check-records` ("names, pairs and links") gains "and each row's status"; `AGENTS.md` "Records": `make check-records` also compares each row's status with its record's | review | none |
| 3.3 | all | gates: `make check-records`, `make markdownlint` on this Mac; `make preflight` once, on the host `pick-host` chooses (Rules) | each exit 0 | none |

Exit: the gates exit 0; the plant caught; a `code-reviewer` review of `scripts/check_record_status.py` and the Makefile line finds no
blocker.

### P4: the issues (S11, S12)

1. Draft `tmp/0091/issue-3.md`, `issue-14.md` and `issue-15.md`: each names the records (by full filename), the commits and the
   code lines of MADR F2 and F10; no output, path or name of a host or account. #3's names #20 as open for the plan session's
   listing and quota symptoms. Then run the denyscan and the disclosure guard's redact dry run on each draft by path (they are in
   ignored `tmp/`, so the changed-file scans never see them); a hit is fixed before the owner sees the draft.
2. **The owner's step.** The owner posts each and closes the issue, or says, in that turn, which to post; only then the agent runs
   `gh issue comment <n> --repo maccavelli/gobble-cli --body-file tmp/0091/issue-<n>.md` and `gh issue close <n> --repo
   maccavelli/gobble-cli`, and records the URLs.
3. #4 gets nothing (MADR S12). #20 is 0085's.

Exit: the drafts written and reviewed; each post the owner's, or recorded as not made.

### P5: the owner-run scripts (S36 to S43, S47) *(Q1, 2026-12-22)*

Both scripts: `#!/usr/bin/env python3`, Python 3.12, standard library only, no new dependency; `subprocess` from argument
lists, never `shell=True`; no `eval`; POSIX only (exit 2 "POSIX only" on Windows, S42). Options: `--gobble PATH` (default
`bin/gobble` under the repository root, the script's parent's parent); `--build`, which first runs `go build -o bin/gobble
./cmd/gobble` from the repository root (bounded 600 s), so the owner's run stays one command; `--out FILE` (default
`tmp/live-0091/<script>.json`); `--self-test`. Each child process goes through one helper that starts it as a new session's
leader and ends its group on every path (S41). An agent runs only `--self-test` (S39).

| Step | Rows | Change | Test, and its red | Plant |
| :--- | :--- | :--- | :--- | :--- |
| 5.0 | all | Re-ground at the phase's HEAD, and fix in the fakes: one print-mode `stream-json` line of each kind the checks read (`agent_message_chunk`, `tool_call`, `tool_call_update` with its completed status), and gobble's own header and result lines (`internal/cli/print.go`); `models list`'s header (`modelscmd.go:441`); `providers --check --json`'s state for a chat server; the `models.json` shape of a chat server (`llm/catalog/modelsjson.go`); whether a chat server streams a tool call to gobble, and the trust question's keys in a fresh home; the owner's example command, whole, from `acpserver/answers_test.go` `TestQuestionFullTitle`; *(review, 2026-12-22)* `internal/appdirs/dirs.go`'s variables, `proctree.Prepare` and its ladder's times, and `ps -A -o pid=,ppid=,pgid=` on macOS and Linux (MADR S38, S41). A changed text is a stop; a question the stub cannot reach is 0029-PLAN P3 step 1's own stop | none | none |
| 5.1 | S37, S40 to S43, S47 | `scripts/check_live_turns.py --self-test` first: the fake `gobble` answers `providers --json`, `providers --check --json`, `models list` and `-p` from each case's scenario, with timed `stream-json` lines. Cases: `streaming`, `streaming-one-chunk` (`fail`), `image`, `image-wrong-colour` (`fail`), ~~`image-reply-before-read`~~ `image-colour-before-read` (`fail`), `chat-server`, `chat-server-not-listed` (`fail`), `chat-server-absent` (`not run`), `no-image-model` (`not run`), `marker`, `no-paths`, `tree-cleanup`, `signal`, `timeout`, `exit-codes`, *(review)* `self-test-guard` | the self-test against a stub that writes `not run` for every verdict: every case prints its `FAIL <case>:` line, exit 1 | none |
| 5.2 | the same | the script, S37 as decided | `--self-test` exit 0 | the chunk count not tested; the spread not tested; the colour test removed; the order test removed; the state test removed; the check run with no model; a raw line copied into the result; `proc.kill()` in place of the group kill; the SIGTERM handler removed; the prompt's bound removed; every exit collapsed to 0; *(review)* the descendant sweep removed; the self-test guard removed |
| 5.3 | S38, S40 to S43 | `scripts/check_permission_prompt.py --self-test` first: the fake `gobble` draws a canned permission question into its pseudo-terminal at the width it is given, from the case's scenario, and talks to the script's stub server as gobble would. Cases: `prompt-60`, `prompt-100`, `prompt-200`, `word-cut` (`fail`), `patterns-twice` (`fail`), `too-wide` (`fail`, 130 columns at 200), `ran` (`fail`: the stub saw a tool result), *(review)* `env-allowlist`, `self-test-guard`, `marker`, `no-paths`, `tree-cleanup`, `signal`, `timeout`, `exit-codes` | the self-test against the stub of step 5.1: every case FAILs, exit 1 | none |
| 5.4 | the same | the script, S38 as decided: the stub server, the scratch home, `pty.fork` at each width, the screen model, the pass list | `--self-test` exit 0 on this Mac, and once on the Linux machine (`run-on-host --need linux --no-wsl`) | the word test removed; the `Patterns:` count removed; the width cap not tested; the stub's second request not checked; a screen row copied into the result; the group kill replaced; the SIGTERM handler removed; the question's bound removed; every exit collapsed to 0; *(review)* the environment inherited; the descendant sweep removed; the self-test guard removed |
| 5.5 | S43 | the plants of steps 5.2 and 5.4, one at a time, through go-shared's `plant.py` at the commit P0 records, each a command plant, `python3 scripts/<script> --self-test`, whose `want` is its case's `FAIL <case>:` text | each caught by its own case; the record quotes each failing line | as above |
| 5.6 | S39 | `docs/guides/developing.md`: one line per script beside `check_plan_session.py`'s (0085-PLAN step 3.4): it is the owner's, it reads no credential, it writes one ignored result file, and agents run only `--self-test` | review | none |
| 5.7 | all | gates: `make check-records`, `make markdownlint`, the denyscan and the disclosure guard's redact dry run over the changed files; a `code-reviewer` review of both scripts, which checks S39 to S41 by reading: no live run in any path an agent takes, no credential read, every exit path through the group kill | each exit 0; no blocker | none |

Exit: both self-tests red on the stub, then green; every plant caught; the gates exit 0; the review finds no blocker.

### P6: the owner guide and the kit (S44, S46) *(Q1, 2026-12-22)*

1. **Re-ground** the commands the guide names at the phase's HEAD: `--set`, `compaction.keepRecentTokens`, `auth login`'s
   methods for `grok` and `kilo`, `auth status`, and 0022-GATES's Setup and Part B. A changed text is a stop.
2. **Write `docs/guides/owner-live-checks.md`** to the spec below: per check, the commands, what to look at, what counts as a
   pass, and the results line to send back. Every command uses `bin/gobble` (on the Windows laptop `bin\gobble.exe`, built
   there with `go build -o bin\gobble.exe .\cmd\gobble`). No host name, account or real path; placeholders as `<model>`.
3. **Index:** `docs/README.md`'s guides list gains the guide, and "I want to…" gains "run the live checks that close a PLAN"
   (a patch for the coordinator while the shared tree holds other sessions' index edits, per the Rules).
4. **The kit,** `tmp/live-0091/README.txt`: the order (P5's two commands, then the guide's sections), the time and token cost
   of each, that each scripted run spends a few small prompts on the owner's providers, and what to send back.
5. Gates: `make check-records`, `make markdownlint`, the denyscan and the redact dry run; review of the guide against this
   spec.

The guide's spec:

| Section | Where | Steps | Look at | Pass | Results line |
| :--- | :--- | :--- | :--- | :--- | :--- |
| "Run the scripts" | this Mac; the Linux machine for the second | `python3 scripts/check_live_turns.py --build --chat-server <id>` (`--chat-server` only if a models.json chat server is set up; without it that check is `not run`); `python3 scripts/check_permission_prompt.py --build` on this Mac, then on the Linux machine from a checkout at the same commit | the printed verdicts and the result file's path | exit 0 | the two result files' verdicts, or the files |
| "0022: voices" | this Mac, kitty | 0022-GATES's Setup and fixture, as written (`0022-GATES-...:32-113`), with `G=bin/gobble`. Part B (`:147-167`) for `grok` `boring` and `grok` `dry`, each with `--set compaction.keepRecentTokens=2000` added. Then, for each of the other six provider and voice pairs, a fresh fixture copy, the same command with that `--set`, step 1's prompt (S2) to fill the session, `/compact`, `/exit` | the replies of S2, S3 and S1 against Part B's "Passes when"; the end of `/compact`; the ambient lines of each turn | Part B's pass words for S2, S3 and S1; for S7, the voice's first-compaction line (none under `boring`) and at most one ambient line per turn (0022-MADR D12) | per session: provider, voice, S2, S3, S1, S7 each `pass` or `fail` with a few words, and `/usage`'s total |
| "0029 and 0030: looks" | this Mac in kitty; the Windows laptop in Windows Terminal | **0029:** in a scratch git repository, `bin/gobble --personality boring --model <a model you use>`; the window narrowed to about 60 columns (`tput cols` to read it); ask "Run this exact command with the bash tool, nothing else: <the owner's example command, whole>"; when the permission question shows, look, then press `c`. Again at about 100 and about 200 columns. **0030:** at about 120 columns, "hi"; then "Reply with a short bulleted list, a fenced Go code block and a three-row table about slices."; narrow to about 60 while the reply arrives; then type a long prompt, about 120 characters, and narrow again before sending it; send it; scroll back | 0029: the question. 0030: the screen and the scrollback once the resizing settles | 0029, at each width: the command whole, no word cut across rows, `Patterns:` once, an Allow row and a Reject row, `[f]` and `[c]`, at 200 columns no wider than 120, and after `c` nothing ran. 0030: every reply re-wrapped at the new width with no word cut, each prompt once, the start's warnings once, nothing drawn at the old width left above | per terminal and width: `pass` or `fail` with what was wrong |
| "0031: a sign-in" | this Mac | `bin/gobble auth status` first: if `grok`'s stored credential is an API key you want to keep, use Kilo. Then `bin/gobble auth login grok` and choose the browser or device-code sign-in, not a key (or `bin/gobble auth login kilo --device`); finish it in the browser. Then `bin/gobble providers`, and `bin/gobble -p --no-session --no-tools --model <grok or kilo>/<model> "Reply with the single word: ok"` | the wizard's end; `providers`' credential column; the reply | the sign-in exits 0; the provider's credential reads "auth.json: sign-in"; the reply says ok | provider, method, `pass` or `fail`, the failing step's words |

Exit: the guide written to the spec and reviewed; the kit written; the gates exit 0.

### P7: the owner's runs and the close-outs (S45) *(Q1, 2026-12-22)*

1. **The owner's step.** The owner runs P5's scripts and the guide's sections, in any order, and sends the result files and the
   results lines. Nothing here is run by an agent.
2. For each of the five PLANs, a dated "Live checks (0091), <date>" entry quoting the owner's results by check (the result
   files' verdicts and exit codes; the guide's results lines; nothing else of the output). Then, by MADR S45: every check
   `pass`, the PLAN closes by S1 (front matter, close-out entry, row); a `fail`, the PLAN stays `in-progress` with a "Live check
   failed (0091): <check>, <reason>" entry and the same words in its row, and the failure listed in this PLAN's Follow-ups; a
   `not run` or `inconclusive`, back to the owner with its reason, for one more run at most on the owner's word; ~~*(review, 2026-12-22)* after that, MADR S48 by Q3's ruling.~~ *(Q3, 2026-12-22)* after that, MADR S48: the PLAN stays `in-progress`, with a dated entry "Built; open: <check>, not run: <reason>" and the same words in its index row; the check stays in the script and the guide for a later run. No waiver.
3. 0022-GATES's Part B table and S7 column gain the owner's scores, as that record's own results are written.
4. Gates: `python3 scripts/check_record_status.py` (once P1 has built it) exit 0; `make check-records`; `make markdownlint`;
   the row diff of step 2.11 over the edited rows.

Exit: each of the five PLANs closed by S1 or followed up by S45, from the owner's own results.

## Verification

| Gate | Where | Phases |
| --- | --- | --- |
| `python3 scripts/check_record_status.py --self-test` | this Mac | 1, 3 |
| `python3 scripts/check_record_status.py` on the tree | this Mac | 1 (red), 2, 3 (green) |
| go-shared `plant.py`, command plants | this Mac | 1, 3 |
| `make check-records`; `make markdownlint` | this Mac | every phase |
| `make preflight`, through `run-on-host --need any --no-wsl` | one host, named | 3 |
| the denyscan and the disclosure guard's redact dry run over the changed files | this Mac | every phase |
| `code-reviewer` review | — | after P3 |
| `python3 scripts/check_live_turns.py --self-test`; `python3 scripts/check_permission_prompt.py --self-test` *(Q1, 2026-12-22)* | this Mac; the second also on the Linux machine | 5 |
| go-shared `plant.py`, command plants of both scripts *(Q1, 2026-12-22)* | this Mac | 5 |
| `code-reviewer` review of both scripts *(Q1, 2026-12-22)* | — | after P5 |
| the owner's runs of both scripts and the guide *(Q1, 2026-12-22)* | the owner: this Mac in kitty, the Linux machine, the Windows laptop in Windows Terminal | 7 |

Exit for the PLAN: every MADR row decided and tested or out of scope as stated, every plant caught, every gate exit 0, and each
issue post made by the owner or recorded as not made. *(Q1, 2026-12-22)* And each of the five PLANs closed or followed up on the
owner's own results (MADR S45).

## Rollout and Rollback

The coordinator stages each phase once its exit holds; the owner commits and pushes. P1 can ship alone (it runs nowhere until P3).
Rollback: revert P3's recipe line to stop the check; the record edits are dated entries and stand on their evidence. A posted
comment is not withdrawn; a closed issue can be reopened. *(Q1, 2026-12-22)* P5's scripts and P6's guide ship with no
runtime effect: nothing runs them but the owner. They stay in `scripts/` and `docs/guides/` for later runs; reverting their
commit removes them, and a PLAN closed on their results stands on the recorded results.

## Follow-ups

Each needs a record of its own or the owner's word (MADR S10):

* 0004-PLAN: Phase 2 steps 10, 12 and 13 "not run" (the index's build order).
* 0005-PLAN: the v1 train, open by design.
* 0025-PLAN P7, cycling a scoped set: "not done" (`0025-PLAN-provider-choice-and-auth.md:656`); whether anything built it since is
  unread.
* 0058-PLAN P2 and P3, waiting on a WSL update and a dotfiles amendment (`docs/README.md:138`); the fleet's standing ruling on WSL
  test runs may decide them.
* 0065-PLAN and 0066-PLAN: "no phase started", while 0071-PLAN builds 0066-PLAN's phases and 0065-PLAN's bump
  (`0071-PLAN-send-each-turn-the-models-output-cap-and-own-the-limit-policy.md:24-27`, `:59-61`): a candidate for `superseded`,
  after an audit of each row.
* 0052-PLAN's note of 2026-11-23: the Windows `gobble update` sequence "open, not met" (`:2343-2345`), which is 0055-PLAN's.

## Execution record

~~None yet.~~ *(2026-12-22: approved, not started; the build is a separate stream that starts after 0089 P3 commits.)*
*(2026-12-22, later: 0089 P3 is committed as `e33e8ad`; P0 and P1 pass 1 ran against it, below. P2 to P7 are not started.)*

### P0 and P1, pass 1 (2026-12-22)

**Base.** HEAD `e33e8ad`. The shared tree held another session's uncommitted `docs/README.md` edits and its 0090 pair, so every
base run below reads `git archive e33e8ad docs` extracted to a scratch directory, never the working tree.

**P0.**

* Step 1, re-ground. 47 cited lines of MADR F1 to F15 (README rows `:26-29`, `:126`, `:138`, `:148`, `:152`, `:154`, `:158`,
  `:162`, `:188`, `:192`, `:196`; the 0052, 0068, 0087 front matter; 0049-PLAN `:693`, `:842`; 0049-MADR `:478`; 0068-PLAN
  `:336`, `:346`; 0036-PLAN `:779`; 0025-PLAN `:656`; `provider.go:288`, `:968`, `:1019`; `Makefile:206`, `:257-258`;
  `print.go`, `modelscmd.go:275`, `root.go`, `keys.go`, `modelsjson.go`, `set.go`, `signin_test.go`) were read at `e33e8ad`
  with a scratch script: each cited text sits within two lines of its cite. The one miss, 0025-PLAN `:656`, was the probe's
  case-sensitive match ("Not done in P5" is there). No cited text changed; nothing is a stop. The drift scan is step 1.3's run
  below: 162 rows (160 at `da376b9`, plus the two 0091 rows), and exactly F1's four FAILs.
* Step 2, the rulings: already in the MADR ("Owner rulings, 2026-12-22"); 48 rows, none open. Nothing to change.
* Step 3, the plant tool: go-shared at `f415f1c`, the commit the 0085 and 0089 records pin, cloned to a scratch directory and
  checked out there (`plant.py: go-shared f415f1c` is its first output line).

**P1.** `scripts/check_record_status.py` (new): `lead_word`, `read_rows`, `record_status`, `compare`, `coverage`, `run`, `main`
and a `--self-test` of 15 cases (13 trees, `reads-only`, `exit-codes`). Its summary counts `rows` as the MADR and PLAN rows
compared, `skipped` as REPORT and GATES rows, and `fail` as every FAIL line, coverage lines included.

| Step | Result |
| :--- | :--- |
| 1.1 | tests written with the script. Run against a stub whose `run` returns exit 0 and no lines (a scratch copy with only `run` replaced): all 15 cases print their `FAIL <case>:` line, `self-test: 15 cases, 15 failed`, exit 1 |
| 1.2 | `python3 scripts/check_record_status.py --self-test`: `self-test: 15 cases, 0 failed`, exit 0. Two expected summaries (`unindexed`, `twice`) and the `reads-only` fixture, whose second row linked a file of another number, were wrong in my first draft of the cases and were corrected before the run above; no assertion was loosened |
| 1.3 | on the `e33e8ad` docs: exit 1, `rows=162 fail=4 skipped=16`. The four are F1's: 0052-PLAN `readme=in-progress record=complete`; 0063-PLAN `readme=in-progress record=complete`; 0068-PLAN `readme=complete record=in-progress`; 0087-PLAN `no status word`. No S34 or S35 FAIL, so no row joins the MADR. 0034, 0076 (`superseded by`) and 0061 (struck `~~implemented~~`) pass by S25 to S27 |
| 1.4 | 15 plants through go-shared's `plant.py` at `f415f1c`, `--repo` a scratch clone at `e33e8ad` with the script copied in: `plants: 15 run, 15 caught, 0 not caught`, exit 0. Each is a command plant whose `want` is its case's `FAIL <case>:` text (S22 `reads-only` "the tree changed: ['.cache']"; S23 `match` "got exit 1 ['FAIL ... readme=complete record=complete'"; S24 `drift`; S25 `spellings`; S26 `struck`; S27 `superseded-by`; S28 `not-a-status`; S29 `no-front-matter`; S30 `missing-file`; S31 `report-skipped`; S32 `exit-codes`; S34 `row-mismatch`, `twice`, `unindexed`; S35 `kind-set`) |

* S31's plant is caught by a crash inside its case (`KeyError: 'REPORT'`, reported as `FAIL report-skipped: crashed`): a REPORT
  row compared has no status set to compare with. The case, not the harness, names it.
* **Shared-tree note, for the coordinator.** Run on the working tree, the check also prints `FAIL 0091-MADR-... not indexed` and
  `FAIL 0091-PLAN-... not indexed`: the other session's uncommitted `docs/README.md` no longer holds the two 0091 rows that
  `12112ba` added (its diff against HEAD removes them and adds the 0090 rows). Not touched here; S33's entry check will see it.

**Gates.** Self-test, base run, plants and re-ground run once each, on this Mac (P1 has no heavy run). Exit 0 for
`--self-test` and the plants, 1 for the base run (the red), as above. `make check-records` and `make markdownlint` results are in
the hand-back.

**Not done:** P2 onward; staging; the README rows (0091's rows are already in `12112ba`'s README, and nothing in P1 changes
them).

### P1, pass 2 (2026-12-22)

**Deviation entry.** The code review of pass 1 returned FIX REQUIRED. Every finding falls under a decided row, so no owner
ruling was needed; pass 2 fixes them (the review's probes: `probe.py`, `m31.py`, `mcrash.py`, kept in the scratch directory).

| # | Row | Found (pass 1) | Fix | Test, red first |
| :--- | :--- | :--- | :--- | :--- |
| 1 | S29 | `record_status` took a status line from a front-matter block that never closes (its only exit was the closing `---`, which returned None only on reaching it) | returns the status only when the closing `---` is found; the case `no-front-matter` gains a third record, `status: complete` with no closing `---` | red: `no-front-matter` printed two FAIL lines, not three; green after |
| 2 | S22, S30 | an absolute link was read outside `--root`, and a `..` link printed its path | `posixpath.isabs(rel)` also refused; both print `record unreadable: outside the root` | new case `abs-link` (an absolute and a `..` link to a real record outside the tree): red printed the `..` path and read the absolute one; green after |
| 3 | S28 | the status was everything after the link, not the next table cell | `read_rows` splits the line on `\|`: Number, Kind, Record (the link), and the cell after it | new case `status-cell` (text after the link inside the Record cell; an extra column after the status): red `no status word`; green after |
| 4 | S32 | a plant `want` of `FAIL <case>:` also matched `FAIL <case>: crashed`, so a mutant that crashed `run()` was caught by all 15 cases; S31's pass-1 plant was caught only by its crash (`KeyError: 'REPORT'`) | each `want` is the case's own failure text (`FAIL <case>: got`; `reads-only`: `the tree changed`; `exit-codes`: `exit codes`). S32 (MADR `:211`: the self-test "prints `FAIL <case>: <why>` for each case that does not give its expected lines and exit, goes on") decides what a crash means: a failed case that prints its reason, and the run goes on; it has no crash-specific line. So a crash is caught only by the dedicated case `crash-goes-on` (the run's loop, now `run_checks`, over a check that raises, a check that fails and a check that passes) | see below |
| 5 | step 1.2 | the step names a function `kind_set`; the script has the constant `KIND_SET` (a dict of the two kinds' status sets) | noted here; no code change | none |

*Plan text corrected by this entry:* step 1.2's `kind_set` reads `KIND_SET`; step 1.4's "fifteen plants" is now 19. The pass-1 entry's
"15 cases" is now 18 (the 13 trees plus `status-cell`, and `reads-only`, `abs-link`, `crash-goes-on`, `exit-codes`).

**Results (this Mac; P1 has no heavy run).**

* Self-test before the fixes (the new cases on pass 1's logic): `self-test: 18 cases, 3 failed` (`no-front-matter`, `status-cell`,
  `abs-link`); after: `self-test: 18 cases, 0 failed`, exit 0.
* Base, `git archive e33e8ad docs`: exit 1, `rows=162 fail=4 skipped=16`, exactly F1's four (0052-PLAN, 0063-PLAN, 0068-PLAN,
  0087-PLAN), no other line.
* Plants, go-shared `f415f1c`, a scratch clone at `e33e8ad` with the script copied in: `plants: 19 run, 19 caught, 0 not caught`.
  The 15 of pass 1 under the narrowed wants (S27's and S31's rewritten: S27 for `record_status`'s new line; S31 now sets the
  REPORT row's kind to PLAN so it is compared without a crash, caught by `report-skipped` with `FAIL 0001-REPORT-r.md draft is
  not a PLAN status`), plus four: `S29-unclosed-block-read` (`no-front-matter`), `S30-absolute-link-read` (`abs-link`),
  `S28-status-after-link-not-cell` (`status-cell`; labelled S26 in the pass-2 plant file, corrected 2026-12-22 per
  the delta review: the status cell is S28's), `S32-crash-does-not-go-on` (`crash-goes-on`: `got 0 [...] want 2`).
* The crash plant (`read_rows(None)` in `run`) run once under each case's own want, 18 variants: `plants: 18 run, 0 caught, 18 not
  caught`, exit 1: no single case's text catches a crash of `run()`; it shows as `FAIL <case>: crashed` in all of them.
* `python3 scripts/check_records.py --check-all`: exit 0.

**Not done:** staging; P2 onward.

### P2, pass 1 (2026-12-22)

**Base.** HEAD `3ef5b4d` (P0 and P1 committed). The shared tree held another session's uncommitted `docs/README.md` edits and
0090 pair, and `scripts/check_plan_session.py`; none was touched. Every README change is made by `readme_p2.py` against
`git show HEAD:docs/README.md`, in the scratch directory; the working README is unedited. The scripts, logs and the
staging list are in the scratch directory `gobble-0091-p2/` of this session.

**Re-ground.** The lines the edits cite were read at HEAD with a scratch script (`reground.py`): the six image tests of
F6, `provider.go:968`, `:1019`, `prompt.go:527`, `:537`, `types.go:441`, `:445`, `signin_test.go:625`, `:661` and
`provider.go:288` each held within three lines of its cite; no miss. The PLANs' own cites (0049-PLAN `:693`, `:842`,
`:891-907`; 0068-PLAN `:336`, `:346`, `:420`; 0026-PLAN `:161-171`; 0083-PLAN and 0088-PLAN `:216-219`, which sit at
`:216-222` of 0088-PLAN) were read in the files.

| Step | Record | Old to new | Evidence |
| :--- | :--- | :--- | :--- |
| 2.1 (S16, S1) | 0049-PLAN, and 0049-MADR's Completion item 10 | `in-progress` to `complete`; item 10 "Open" struck, "Met" | P5a `:693` (`6cee0af`), P5b-1 `:842` (`97f13a5`), P5b-2 `:891-907` (`c4c5ec0`); phases P1 to P4, P6 to P8 `ece13c4`, `969b161`, `36626fd`, `9eb22bc`, `92c79c3`, `ef6a870`, `cdfaead`; the code lines of F2 |
| 2.3 (S14) | 0052-PLAN row, 0063-PLAN row | row `in progress` to `complete 2026-11-22`, and `~~in progress 2026-11-20~~ complete 2026-11-21` | the files' own `status: complete` (`:2`) and dates |
| 2.4 (S17) | 0085-PLAN row | no change | HEAD's row already says "2026-12-22: Phases 1 and 2 committed (`2d2b801`, `4123aa1`); Phase 3 ... not started"; the check passes it |
| 2.5 (S13) | 0087-PLAN row | `approved 2026-12-16` to `in-progress 2026-12-16 (approved 2026-12-16; ...)` | the file's `status: in-progress`. In the README patch only; applies after the other session's index edits are committed (S8) |
| 2.6 (S6, S18) | 0036-PLAN | `:779` struck in place; "Correction (0091)" entry | P6 `:650`, P7 `:670`, the six tests at HEAD |
| 2.7 (S19) | 0022, 0029, 0030, 0031, 0036 PLANs | stay `in-progress`; one "Live checks (0091)" entry each | the MADR's "Scripted and guided" table; the guide and scripts are P5 and P6 |
| 2.7 (S44, S46) | 0029-PLAN P3 steps 1 and 2; 0030-PLAN P5 step 2 | "WezTerm" struck, "kitty (0091-MADR S44)" beside it; S46's note on 0029 step 1 | the owner's ruling, F15 |
| 2.8 (S15, S20) | 0068-PLAN's amendment | `in-progress` to `complete` | seven steps mapped, `68cc159`; step 7's three-host `make preflight` and `make race` on the later tree `b39cbc9` (`0088-PLAN-...:203`, `:206-211`) |
| 2.8 | 0026-PLAN | `in-progress` to `complete` | P3 read from `gh api repos/<owner>/gobble-cli/actions/runs` (V5: `1a9ae0f` ran "Docs" only; `6ee2014` ran both); V6 by `0088-PLAN-...:212-214`; the pushes of P1 and P2 were one push, so P2's own docs-only push is shown by `1a9ae0f` |
| 2.8 | 0070-PLAN | `in-progress` to `complete` | `073fd1f`; the three-host gates and `make race` on its tree: `:374-385`, and 0071-PLAN's Phase 2c gates (`:1541-1556`) on a tree that holds it |
| 2.8 | 0071-PLAN | `in-progress` to `complete` | seven phase rows with commits `ba8f623`, `61569d0`, `0bda202`, `cf3504d`, `927c7dd` and their reviews; final-tree gates `:1541-1556` |
| 2.8 | 0072-PLAN | `in-progress` to `complete` | `713c24f`, `101c6bb`, `60e8049`; Phase 3's gates `:1495-1514`; pass 2's test change is in `60e8049`, whose three-host gates are `0068-PLAN-...:383` |
| 2.8 | 0002-PLAN | stays `in-progress`, "Built and committed; open: Phase 0" | Phases 1 to 8 mapped; Phase 0 is "superseded" by 0004-PLAN, itself `in-progress`, so S2 does not count it (owner prompt below) |
| 2.8 | 0083-PLAN | stays `in-progress`, "Built and committed at `e230f4c`; open" | Phase 3 step 1 read with `gh release view v0.13.0` (seven assets, immutable); Phase 2 and parts of Phase 3 unrecorded |
| 2.9 (S5) | 0002, 0003, 0004 MADRs | `proposed` to `accepted`, 2026-12-22 | the owner's "Accept each, dated note (Recommended)", quoted in each note; nothing else in them changed; rows `~~proposed~~ accepted 2026-12-22` |
| 2.10 | this pair's rows | the PLAN row gains a dated suffix | P0 and P1 committed, P2 pass 1 recorded |

**Row diff (step 2.11).** `rowdiff.py` compares each edited row with HEAD's: 20 rows changed, 0 problems (only the leading
word changed or was struck, and a dated suffix was appended). Seen failing on a scratch copy with one row's parenthesis
reworded (`P3 complete` to `P3 finished` in the 0022-PLAN row): `FAIL line 64: replace at old[147:152] 'compl' -> 'finish'`.
Its first run flagged the 0063 row's suffix, which sits before the cell's closing `.)*`; the tail window was widened to 8
characters, not the check loosened.

**Results.**

| Check | Where | Result |
| :--- | :--- | :--- |
| `python3 scripts/check_record_status.py` on HEAD's `docs/` | scratch copy | exit 1, `rows=162 fail=4 skipped=16`: the four of MADR F1, 0052, 0063, 0068, 0087 (the red) |
| the same, on the edited records and the README patch | scratch copy | exit 0, `rows=162 fail=0 skipped=16`: the four F1 mismatches are gone, and none is left |
| `python3 scripts/check_records.py --check-all` | scratch repository (`scripts/`, `docs/` and symlinks to the root files) | exit 0 |
| `npx --yes markdownlint-cli2@0.23.2` | the same scratch repository, the repository's config | exit 0, 0 issues (the config excludes MADR and PLAN files) |
| identifier scan of the added lines | the diff | no host, account or real path; hosts are "this Mac" and "the Linux machine" |

The scratch copy omits the other session's untracked 0090 records, which the check reports "not indexed" in the working tree
(P1's shared-tree note); P3's entry check will see them.

**Not done, and why.**

* 0085-PLAN: no edit (above).
* 0002-PLAN and 0083-PLAN stay open, named, by S3 and S48's rule; no check was run to close them.
* No plant: P2 adds none (MADR S1's plant is the check's `drift` case). No GitHub post (P4).
* Nothing staged. The coordinator stages, from `staging-list.txt` in the scratch directory, and applies `readme_p2.py` to
  the README when the other session's index edits are committed.

**Open items for the owner (one prompt, MADR S3).**

1. 0002-PLAN, Phase 0: is "the superseding record is `complete`" (S2) read as 0004-PLAN whole, or as the phases that carry
   Phase 0's work, 0004-PLAN's Phases 0 and 1, which its row records complete? Recommended: the phases, then 0002-PLAN closes
   by S1 with a dated note. Cost: a reading of S2 the MADR does not state. The other readings: leave 0002-PLAN open until
   0004-PLAN closes (0004-PLAN's steps 10, 12 and 13 are "not run"); or amend S2.
2. 0083-PLAN: Phase 2 (the rehearsal's member listing and the README's commands on each OS), and Phase 3's per-install
   `gobble update --check` exit and the linux/arm64 and Windows archives, are not recorded; only the owner's "gobble checks out
   fine" is. Recommended: accept that sentence and the two archives checked as Phase 3's evidence, and run Phase 2's listing
   once against the released `v0.13.0` assets (read-only). Cost: one owner word and one read-only run.

### P2, pass 1, follow-up (2026-12-22): the owner's two rulings

* **0002-PLAN.** The owner ruled "Read as 0004's P0-P1, close (Recommended)". 0002-PLAN is `complete` (2026-12-22) with a dated
  note citing 0004-PLAN `:92`, `:158` and `:494`. It is now closed by S1; the table above reads `complete` for it.
* **0083-PLAN.** The owner wrote "gobble update --check passes on linux, macos, and windows"; it is recorded, quoted, as
  Phase 3 step 3's evidence. Phase 2's listing was read once with `gh release view v0.13.0 --json assets`, read-only: seven
  assets, all `uploaded`, the five archive names and sizes, `SHA256SUMS` 459 bytes. The names match; the archives' members,
  modes, sums and the README's commands cannot be read from a listing and nothing was downloaded. 0083-PLAN stays
  `in-progress`; its gap is named in its entry: G3 for linux/arm64 and the two Windows zips, G4, and Phase 2 step 4.
* **Re-run on the scratch copy:** `check_record_status.py` exit 0, `rows=162 fail=0 skipped=16`; `check_records.py
  --check-all` exit 0; `rowdiff.py` 0 problems. The README patch now sets 0002-PLAN's row to `complete 2026-12-22` and gives
  0083-PLAN's row the owner's sentence and its open items. The staging list is unchanged in count (18 record files).

### P3, pass 1 (2026-12-22)

**Base.** HEAD `ef38033` (P0 to P2 committed). The shared tree holds the other session's uncommitted `docs/README.md`
(which drops 0091's rows and adds 0090's), so on it the check prints "0091 ... not indexed" and the entry check (MADR S33,
"exit 0 on the shared working tree") cannot hold there. Every gate below therefore ran on a scratch clone of `ef38033`, where
the README is clean, with the P3 edits applied as a patch; the shared tree was not used for any run. Logs and scripts are in the
scratch directory `gobble-0091-p3/` of this session.

| Step | Change | Result |
| :--- | :--- | :--- |
| 3.1 | `Makefile`: `check-records` gains `$(PYTHON) scripts/check_record_status.py` after `check_records.py --check-all` | `make -n check-records` prints both commands; `make check-records` exit 0, `rows=162 fail=0 skipped=16` |
| 3.1 red | scratch clone, the 0052-PLAN row's status word set back to `in-progress` | `make check-records` exit 2: `FAIL 0052-PLAN-... readme=in-progress record=complete`, `fail=1`; restored, exit 0 |
| 3.1 plant | the recipe line removed on the scratch clone | `make -n check-records` holds no `check_record_status`; restored, it does |
| 3.2 | `docs/guides/developing.md`: the preflight list's item 8 gains "and each index row's status word against its record's `status:`"; a bullet for the script beside `check_records.py --next`. `AGENTS.md` "Records": `make check-records` also compares each row's status | review |
| 3.3 | `make preflight` through `run-on-host --need any --no-wsl`, on a scratch clone of `ef38033` with the patch; pick-host chose the lighter-loaded Windows laptop | exit 0, `preflight passed`, 309 s; its `check-records` step ran the new line (`fail=0`) |

* `.github/workflows/docs.yml` is unchanged: it runs `make check-records`, so it runs the new line. A change to `scripts/` or
  the Makefile is outside its `paths`, so those pushes run `ci.yml` instead, which runs `make preflight`.
* The `docs/guides/developing.md` working file also holds the other session's bullet for `scripts/check_plan_session.py`
  (0085 Phase 3); it is not part of this pass.
* Not done: the `code-reviewer` review (the coordinator's); the README rows; staging.
* **For the coordinator, S33's shared-tree condition.** The P3 text covers it only in part: the entry check says a FAIL from
  another session's uncommitted records is a stop for the coordinator, and S33 says the gate is wired only when the check
  exits 0 on the shared tree. It does not say that the 0090 commit's README must keep 0091's rows. It must: if it drops them,
  `make check-records` fails with "0091 ... not indexed" from that commit on.

### P4, pass 1 (2026-12-22)

**Drafts ready; posting is the owner's step (MADR S11).** Nothing was posted, commented, closed or labelled; `gh` was read-only
(`gh issue view N --comments`, exit 0 for 3, 14 and 15). Each draft is the comment body only.

* `scratchpad/gobble-0091-p4/issue-3.md`: both halves built. Retry notices by 0031-PLAN P2 (`WithStreamRetry`,
  `llm/provider/provider.go:288`); ChatGPT plan sign-in by 0052-PLAN, complete, released in v0.7.0. #20 named as open.
* `scratchpad/gobble-0091-p4/issue-14.md`: the SDK fields read into gobble by 0049-PLAN P5a (`6cee0af`), P5b-1 (`97f13a5`) and
  P5b-2 (`c4c5ec0`); the code lines of F2; Completion item 10 met.
* `scratchpad/gobble-0091-p4/issue-15.md`: `ResetAt` and `WindowMinutes` on the acpext wire, P5b-2 (`c4c5ec0`); the consumer
  change is magic-cli-remote#38, outside this repository.
* #4: no draft and no comment (MADR S12; P4 step 3).

**Location deviation (dated).** MADR S11 and P4 step 1 name `tmp/0091/`. The drafts sit in the session scratch directory
instead, as the brief directed; `tmp/0091/` was not created. The owner can post from either path.

**Scans (exit codes, scratch git repository `scratchpad/gobble-0091-p4/scan`, holding copies of the three drafts only):**

| Scan | Command | Exit | Output |
| :--- | :--- | :--- | :--- |
| denyscan (home paths, go-shared) | `python3 go-shared/scripts/check_disclosure.py --repo <scan>` | 0 | none |
| disclosure guard redact dry run (deny list) | `python3 ~/.global-git-hooks/github-disclosure.py redact`, no `--apply` | 0 | "would edit 0 file(s), 0 path(s) need a rename" |

No separate `denyscan` binary exists in this repository or go-shared; the two scans above are the nearest tools, and they are
the scans the PLAN names. No hit, so no draft was changed. Nothing staged, committed or pushed.

*Posted, 2026-12-22.* On the owner's word, "post the comments and close 3, 14, 15", the coordinator read the three
drafts and posted each as written (`gh issue comment N --body-file …`), then closed #3, #14 and #15. #4 and #20 stay
open.
