---
status: accepted
date: 2026-12-22
decision-makers: repository owner
consulted: "gobble-cli at `da376b9`, read-only: `docs/README.md` and every record it indexes, the code each candidate cites, and `git log`; GitHub issues #3, #4, #14, #15 and #20, read with `gh` (no comment posted); a read-only missing-case review of this draft, 2026-12-22; the owner's rulings on Q1 and Q2, 2026-12-22; the owner's ruling on Q3 and the owner's acceptance, 2026-12-22"
informed: "the coordinator"
---
<!-- markdownlint-disable MD013 MD024 MD033 MD036 MD060 -->

# Reconcile each record's status and index row with what is built, and check the index mechanically

Associated PLAN: [0091-PLAN-reconcile-record-status-with-the-code.md](0091-PLAN-reconcile-record-status-with-the-code.md)

*(2026-12-22, first draft. `python3 scripts/check_records.py --next` printed `0091`; `0090` is another session's uncommitted
pair. The owner's request, quoted: "scope and spec priority item 2, the docs cleanup and #20 P-3 script. draft the madr/plan for
review and approval." The #20 script is `0085-PLAN-adopt-go-llmprovider-sdk-v1-35-2.md` Phase 3 and is specified there, by a
proposed amendment of the same date, not here.)*

*(2026-12-22, later: the owner ruled Q1 and Q2, quoted under "Owner rulings, 2026-12-22". Q1 is answered by owner-run
scripts where a check can be scripted and an owner guide where it cannot, never by a waiver: S4, S18's status and S19 are
decided, and S36 to S47 are added from facts F12 to F15. Q2 is answered by the owner's acceptance of 0002, 0003 and 0004
MADRs, written as a dated note when the PLAN runs: S5 and S21 are decided. No row is open. ~~The record stays `proposed` until
the owner accepts it.~~)* *(2026-12-22, after the delta review of that pass: S48 is added, open on Q3, how a PLAN ends whose
check cannot run.)*

*(2026-12-22, accepted. The owner ruled Q3, "Stay open, named (Recommended)": S48 is decided, and no row is open. The owner
then approved the drafts, quoted: "Approve; build after folding in (Recommended)". This record is `accepted` and its PLAN
`in-progress` (approved). The build starts as a separate stream after 0089 P3 commits. The owner's separate ruling of the same
date for #20's script, "Script Windows too", is recorded in `0085-MADR-adopt-go-llmprovider-sdk-v1-35-2.md` (S70 to S78); it
does not change S42's "POSIX only" for this record's two scripts, which need a pseudo-terminal (F14).)*

*(2026-12-22, amended after `0091-PLAN-reconcile-record-status-with-the-code.md` P5 pass 1 stopped at step 5.0: two pass items
of S37 and S38 could never hold against the code at `3c1bdfc`. The owner ruled both, O1 and O2, quoted under "Owner rulings,
2026-12-22". S37's `chat-server` check and S38's last pass item are restated, each with its test and plant; F13 gains the two
facts. The record stays `accepted`; no row is open.)*

*(2026-12-22, amended after the `code-reviewer` review of `0091-PLAN-reconcile-record-status-with-the-code.md` P5 pass 2
returned FIX REQUIRED. The owner ruled the third pass, O3, quoted under "Owner rulings, 2026-12-22". S37, S38, S40, S41 and
S42 gain dated notes: a signal during the clean-up is held until the clean-up ends; the descendant sweep also runs after a
normal exit; the permission check waits for a request that carries a tool result and is `inconclusive` without one; a
usage error or a crash exits 2. The record stays `accepted`; no row is added and none is open.)*

*(2026-12-22, amended after the `code-reviewer` delta review of `0091-PLAN-reconcile-record-status-with-the-code.md` P5
pass 3 returned FIX REQUIRED: a signal that lands as the clean-up starts, or inside `Popen`, leaves a child running. The
owner ruled the fourth pass, quoted: "Pass 4: defer signals (Recommended)". S41 and the O3 rulings row gain dated notes:
the signal mask is replaced by deferral, with one interruptible section around each blocking wait; S42 gains one: a
malformed `--hooks` is a usage error. The record stays `accepted`; no row is added and none is open.)*

*(2026-12-22, amended after the `code-reviewer` delta review of `0091-PLAN-reconcile-record-status-with-the-code.md` P5
pass 4 returned FIX REQUIRED: the clean-up's `ps` ran in the script's own process group, so a terminal's Ctrl-C killed it
and the clean-up ended no descendant. The owner ruled the fifth pass, quoted: "Pass 5: fix it (Recommended)". S41 and the
O3 rulings row gain dated notes: every `ps` starts through `spawn()` in a process group of its own; the reason for
retiring the two thread-mask plants is restated without a Python version. The record stays `accepted`; no row is added
and none is open.)*

## Context and Problem Statement

Records say what is built, and the index (`docs/README.md`) says what each record says. Both have drifted from the code. Some
PLANs whose every phase landed still read `in-progress`; some index rows contradict their record's front matter; one record
contradicts itself. A reader who trusts the index picks up work that is done, or skips work that is open. Three open issues
(#3, #14, #15) describe work the code has had for weeks.

Nothing checks the index against the records. `scripts/check_records.py` validates names, pairing, placement and links, not
status. The drift is found only by reading.

### Facts read at `da376b9`

Every line is at HEAD (`git show HEAD:<path>`), not the working tree, where another session's 0089 and 0090 work is
uncommitted. The PLAN's first step re-grounds them.

* **F1. Four index rows contradict their record's front matter.** A scan of every MADR and PLAN row's leading status word
  against the record's `status:` (a read-only scratch script; 160 rows) found: 0052-PLAN, row "in progress"
  (`docs/README.md:126`), file `complete` (`0052-PLAN-finish-the-chatgpt-plan-sign-in-on-the-sdk-engine.md:2`); 0063-PLAN, row
  "~~proposed 2026-11-19~~ in progress" with a trailing "(2026-11-21, later: complete; ...)" (`docs/README.md:148`), file
  `complete`; 0068-PLAN, row "complete 2026-11-23" (`docs/README.md:158`), file `in-progress` (`0068-PLAN-adopt-go-llmprovider-sdk-v1-32-0.md:2`);
  0087-PLAN, row "approved 2026-12-16", not a status word (`docs/README.md:196`), file `in-progress`. Three more differ only in
  form: 0034's and 0076's files read `superseded by <record>`, and 0061's row leads with a struck `~~implemented~~`.
* **F2. 0049-PLAN is finished but reads `in-progress`.** Every phase has a record: P0 to P4, P6 to P8, P5a
  (`0049-PLAN-structured-quota-and-rate-limit-errors-for-acp-clients.md:693`), P5b-1 (`:842`) and P5b-2 (`:891-907`). P6's
  deviation 1 says "P5's record fills item 10 and sets it `complete`" (`:940-946`); no record did, and the MADR's Completion
  still marks Confirmation 10 "Open" (`0049-MADR-structured-quota-and-rate-limit-errors-for-acp-clients.md:478`). The code holds
  P5's fields: `ResetAt` and `PerDay` (`llm/provider/provider.go:968-971`, `:1019`), `ResetAt` and `WindowMinutes` on the wire
  (`acpserver/prompt.go:527-537`; `acpext/types.go:441`, `:445`).
* **F3. 0068-PLAN's amendment of 2026-11-27 is built and committed but reopened the PLAN.** The amendment set the status
  `in-progress` "until the steps below are met" (`0068-PLAN-adopt-go-llmprovider-sdk-v1-32-0.md:336`). Its exit, "no blocker,
  W2, W3 and W15 tested, P20 and P21 caught" (`:348`), is recorded: P20 and P21 caught (`:379-381`, `:395`), committed as
  `68cc159`; W2 and W17's tests exist at HEAD (`llm/provider/signin_test.go:625`, `:661`). Its step 7 also asks `make preflight`
  on three hosts (`:346`); pass 3's final gates ran on this Mac with `make race` on the Linux machine (`:420`), and pass 1
  recorded a held-port run that spoiled another session's result (`:389`). So its acceptance is not shown whole (review,
  2026-12-22).
* **F4. 0085-PLAN's row says "Phase 1 started"** (`docs/README.md:192`). Phase 1 is committed as `2d2b801` and Phase 2 as
  `4123aa1` (`git log -- docs/decisions/0085-PLAN-adopt-go-llmprovider-sdk-v1-35-2.md`). Phase 3, the owner's live check, is open.
* **F5. Five PLANs are open only on owner-run live checks never recorded.** 0022-PLAN P6 (`grok` `boring` and `dry`, and S7,
  `0022-PLAN-gobble-voice-and-personalities.md:432`); 0029-PLAN P3, real terminals (`0029-PLAN-permission-prompt-layout.md:173-175`;
  P2 built as 0035-PLAN P14); 0030-PLAN P5 step 2, the owner's look in WezTerm and Windows Terminal
  (`0030-PLAN-resize-and-performance.md:647-649`); 0031-PLAN, the owner's live turn (P2) and live Grok or Kilo sign-in (P4a,
  P1b), every phase else done or superseded (`0031-PLAN-sdk-current-releases-and-adoption.md:960-979`; P4b-2 superseded by the
  0051 and 0052 PLANs, `:309-313`; 0052-PLAN `complete`); 0036-PLAN, one image turn on Claude, one on an OpenAI vision model and
  one Chat Completions server's listing and turn (`0036-PLAN-adopt-go-llmprovider-sdk-new-capabilities.md:688`, and P7 step 4,
  "complete once the owner's live checks are recorded or declined", `:291`).
* **F6. 0036-PLAN contradicts itself.** Its last entry says "P6 and P7 are not started"
  (`0036-PLAN-adopt-go-llmprovider-sdk-new-capabilities.md:779`). P6's and P7's records precede it (`:650`, `:670`), and their
  tests exist at HEAD (`llm/provider/image_test.go:52`, `tool/builtin/read_test.go:160`, `mcpclient/image_test.go:15`,
  `agent/agent_test.go:128`, `acpserver/prompt_test.go:142`, `internal/config/image_test.go:11`).
* **F7. Six PLANs are built and committed but have no close-out entry.** 0070-PLAN, "built; awaiting the coordinator's gate"
  (`docs/README.md:162`), code in `073fd1f`; 0071-PLAN, Phase 2c's exit recorded (`0071-PLAN-...:1558`), code in `0bda202`,
  `cf3504d`, `927c7dd`; 0072-PLAN, Phase 3 pass 2's exit recorded (`0072-PLAN-keep-a-refreshed-models-dev-copy-on-disk.md:1556`),
  code in `713c24f`, `101c6bb`, `60e8049`; 0083-PLAN, Phases 2 and 3 "wait for the owner's push and tag"
  (`docs/README.md:188`), while `v0.13.0` ships `.tar.gz` and `.zip` archives (`gh release view v0.13.0`) and 0088-PLAN records
  their check (`0088-PLAN-go-1-27-5-for-the-go-security-release.md:216-219`); 0026-PLAN P3, which reads the Actions run list of
  two pushes (`0026-PLAN-skip-full-ci-for-docs-only-pushes.md:161-171`), history that exists and was never read; 0002-PLAN,
  whose index row and build order say Phases 1 to 8 ran (`docs/README.md:27`, and "0002-PLAN. Run: Phases 1–8"), file
  `in-progress`. Whether each one's own Verification items all held is not recorded in one place.
* **F8. Three MADRs read `proposed` while their work is built.** 0002-MADR, 0003-MADR and 0004-MADR (`docs/README.md:26`, `:28`,
  `:29`); their PLANs and the build order show the work run. A MADR's status records the owner's decision, which no agent makes.
* **F9. Some records are not plainly finished.** 0004-PLAN Phase 2 steps 10, 12 and 13 "not run" (the build order); 0005-PLAN, the
  v1 train; 0025-PLAN P7, cycling, "not done" (`0025-PLAN-provider-choice-and-auth.md:656`); 0058-PLAN P2 and P3 waiting
  (`docs/README.md:138`); 0065-PLAN and 0066-PLAN "no phase started" (`docs/README.md:152`, `:154`) while 0071-PLAN says it builds
  0066-PLAN's phases (`0071-PLAN-...:24-27`). Each needs an audit this record does not do.
* **F10. The issues.** #3 asks for retry notices and the ChatGPT plan sign-in: notices ship through `WithStreamRetry`
  (`llm/provider/provider.go:288`, 0031-PLAN P2), and the sign-in is 0052-PLAN, `complete`, released in `v0.7.0`
  (`0052-PLAN-...:2316`, `:2318-2324`). #14 is 0049's request; #15 is 0049-PLAN P5 (F2). #4 is not finished: its item 5, the
  one-hour cache-write rate, has no code (`git grep CacheWrite1h -- llm` is empty) and its record,
  `0057-PLAN-cache-visibility-and-one-hour-pricing.md`, is `proposed`. #20 is 0085's.
* **F11. Where a check would run.** `make check-records` runs in `make preflight` (`Makefile:206`) and in the docs-only workflow
  (`.github/workflows/docs.yml:44-45`); its recipe is `$(PYTHON) scripts/check_records.py --check-all` (`Makefile:257-258`).
  `.gitignore` already holds the Python rules and `tmp/`.

*(2026-12-22, for Q1's ruling, read at `da376b9`:)*

* **F12. The outstanding checks, by record, from each Verification list and execution record.**
  * 0022-PLAN P6: Part B's `grok` `boring` and `grok` `dry` sessions, and S7 "run in a way that compacts"
    (`0022-PLAN-gobble-voice-and-personalities.md:432`). Part B's steps and pass words are
    `0022-GATES-voice-live-evaluation.md:147-167`; S7 was not testable in six sessions because a compaction keeps the last
    `compaction.keepRecentTokens`, 20,000 by default, and no session reached it (`0022-GATES-...:209-213`). Each verdict is a
    reading of the model's prose against house rules 1 to 5 and 0022-MADR D12 (`0022-GATES-...:17-30`).
  * 0029-PLAN P3: step 1, captures of the permission question in a pseudo-terminal at 60, 100 and 200 columns on macOS and the
    Linux machine, and headless on the Windows laptop, the model scripted and the question cancelled; step 2, the owner's look
    in WezTerm and Windows Terminal (`0029-PLAN-permission-prompt-layout.md:62-69`). Neither is recorded (`:173-175`). *(This
    corrects F5 for 0029: step 1 is an agent's capture, not an owner's check, and is open too.)*
  * 0030-PLAN P5: step 2 alone, the owner's look in WezTerm and Windows Terminal (`0030-PLAN-resize-and-performance.md:89`,
    `:647-649`); step 1's captures are recorded on the three hosts (`:571-607`).
  * 0031-PLAN: P2's "owner's live turn against a real provider" (Verification, `0031-PLAN-sdk-current-releases-and-adoption.md:445`;
    `:584-585`), which P2's live streaming (D2 to D4) is for; and "a live sign-in by the owner to Grok or Kilo through the wizard"
    (`:957-958`, `:970`).
  * 0036-PLAN P7: "one image turn on Claude and one on an OpenAI vision model, each with an image after a tool result, and one
    Chat Completions server's listing and turn. Each is recorded without any credential"
    (`0036-PLAN-adopt-go-llmprovider-sdk-new-capabilities.md:688`).
* **F13. What a script can observe.** Print mode's `--output-format stream-json` writes each `session/update`'s params as one
  line between a header and a result (`internal/cli/print.go:114-122`, `:131-146`); print mode declines every question
  (`print.go:169-172`), and a read-only `read` inside the workspace is allowed by default with no question (`permission`'s
  read-only default, `permission/rules_test.go:113`), so a print-mode turn can read an image and send it after the tool result
  (0036-PLAN P7, `:678`). `models list`'s header has an `images` column (`internal/cli/modelscmd.go:275`; *corrected 2026-12-22 by the delta review, from `:441`*). `--set PATH=VALUE`
  overrides a setting for one run (`internal/cli/root.go:22`), and `compaction.keepRecentTokens` is an integer with a minimum of
  1, read per session (`internal/config/keys.go:127`). A models.json Chat Completions server is a provider of its own id
  (`llm/catalog/modelsjson.go:204-206`; `llm/provider/set.go:96-103`).
  *(2026-12-22, O1, read at `3c1bdfc`:)* It is a provider only on a run's set (`llm/provider/set.go:85-115`): `gobble
  providers` lists the built-in registry alone (`internal/cli/providerscmd.go:38`; `llm/provider/ambient.go:93-101`), so no
  `providers` output, with `--check` or without, ever names a chat server. `models list --provider ID` does accept one
  (`internal/cli/modelscmd.go:35-42`), and a turn through it is the observable proof that it is live.
  *(2026-12-22, O2, read at `3c1bdfc`:)* After `c` cancels a permission question, the client answers `cancelled`
  (`acpclient/conn.go:575`), the policy refuses (`acpserver/modes.go:186-205`), and the agent sends the model a second request
  whose tool result is "The user declined this call, so it did not run." (`agent/agent.go:1309-1314`); the line session's
  cancel test waits for the model's answer to it (`internal/cli/permission_test.go:203-221`). So a second request carrying a
  tool result is gobble's tested behaviour, and what shows that the command did not run is that no tool result holds the
  command's output.
* **F14. Pseudo-terminals.** Python's standard library drives a POSIX pseudo-terminal (`pty`) and has no binding for Windows'
  pseudo-console. 0030-PLAN P5 step 1 drove gobble in a pty with a stub model on 127.0.0.1 and a fresh home, judged the screen
  with a scratch screen model, and needed a compiled harness on Windows (`0030-PLAN-...:571-592`).
* **F15. The owner's terminal.** The owner uses kitty; the WezTerm that 0029-PLAN P3 and 0030-PLAN P5 name is legacy (the owner,
  2026-12-22, with the Q1 ruling). kitty was among the terminals 0030-PLAN P1 measured (`0030-PLAN-...:36`).

## Decision Drivers

* The index and the front matter say the same thing, and both say what the code and the commits show.
* History is never rewritten: a correction is a dated entry, superseded text is struck, not deleted.
* An agent does not decide what the owner decides: a MADR's acceptance, a waived live check, an outward post.
* A drift that a machine can see is caught by a machine, in the gate that already runs on records.
* No re-testing where recorded evidence suffices; no live service touched by an agent.

## Considered Options

* A. A reconciliation rule, applied once to the candidates, and a check of the index against the front matter in `make check-records`.
* B. Edit the candidates once, with no rule and no check.
* C. Generate the index's status column from the front matter.

## Decision Outcome

Chosen option: "A", because B leaves the next drift to the next reader (F1's four rows each passed `check-records`), and C
throws away the index's dated history, which is the only summary most records have.

### State table

*(2026-12-22, after the read-only missing-case review: S7, S11, S15, S20, S22, S24, S28 to S30 and S33 restated; S34 and S35
added; F3 corrected. The review's findings on the 0085 amendment are in that record.)*

"The check" is `scripts/check_record_status.py` (S22 to S35). "Review" is the PLAN's read of the edited record against the row.
A plant is one change on a scratch copy, caught by its row's test.

**The rule**

| Row | Condition | Status | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- | :--- |
| S1 | A PLAN whose every phase has an execution record whose exit holds, whose code is in a cited commit on `main`, and whose acceptance is met | decided | `status: complete` and `date` in its front matter; a dated "Close-out (0091)" entry naming the evidence (record lines, commits, tests at HEAD); its index row leads `complete <date>` with a dated suffix | the check exits 0 on the tree; review | the row left `in-progress` while the file says `complete`: the check FAILs |
| S2 | A phase marked superseded, whose work another record carries | decided | counts as done when the superseding record is `complete`; the close-out cites it | review | none |
| S3 | A PLAN built and committed with no close-out entry (F7) | decided | the PLAN maps each Verification and exit item to recorded evidence: a record line, a commit, a CI run read with `gh` (read-only). Every item mapped: S1. Any item unmapped: the PLAN stays `in-progress`, with a dated "Built and committed at `<sha>`; open: <items>" entry and the same words in its row; the open items go to the owner in one prompt. No run is repeated to make a mapping | review; the mapping table in the execution record | none |
| S4 | A PLAN open only on owner-run live checks never recorded (F5, F12) | decided: "provide guidance for what i need to run, or script it for me." (Q1, 2026-12-22) | no check is waived: the owner runs each, by an owner-run script where S36 finds it scriptable and by the owner guide otherwise (S36 to S47). Each PLAN closes on the owner's reported result by S45 | the PLAN's P5 to P7; review | none (the scripts' plants are S43's) |
| S5 | A MADR `proposed` whose PLAN is built (F8) | decided: "Accept each, dated note (Recommended)" (Q2, 2026-12-22) | at P2 step 2.9, each of 0002, 0003 and 0004 MADRs gains a dated note, "Accepted by the owner on 2026-12-22: 'Accept each, dated note (Recommended)' (0091-MADR S5)", and its front matter reads `status: accepted` with that step's date; nothing else in it changes; its index row leads `accepted <date>` (S7). Their status changes when the PLAN executes, not in this record | the check (S23); review | none |
| S6 | A statement in a record contradicted by that record's own later entries and by the code (F6) | decided | a dated correction entry quoting the line and the evidence; the line struck through, not deleted | review | none |
| S7 | An index row's history | decided | the row's leading status word is replaced, the old one struck through when it was a status; the rest of the cell keeps its text; a dated suffix goes inside the closing parenthesis when the cell ends with one, else after "; " at the cell's end (rows such as 0005-PLAN's, whose text runs past its parenthesis); nothing before it is rewritten | the check; and the PLAN's row-diff step: each edited row compared with HEAD's, asserting only the leading word changed or was struck and a suffix was appended | none |
| S8 | Records in flight: 0089's pair, 0090's pair, 0087-PLAN beyond its row's leading word | out of scope | another session is writing them; S13's edit to 0087's row waits for that session's index edits to be committed | none | none |
| S9 | `proposed` records with no execution: 0017-MADR, the 0033 pair, and the 0056, 0057, 0081, 0082 and 0086 PLANs | out of scope | nothing to reconcile; the check holds them as they are | none | none |
| S10 | Records not plainly finished (F9) | out of scope | untouched; each listed in the PLAN's Follow-ups with its evidence, for an audit of its own | none | none |
| S11 | An issue whose work is finished: #3, #14, #15 (F10) | decided | the PLAN drafts one closing comment per issue, naming the records and commits, into `tmp/0091/issue-<n>.md` (ignored); #3's comment names #20 as open for the plan session's listing and quota symptoms. Each draft passes the denyscan and the disclosure guard's redact dry run before it reaches the owner, since `tmp/` is outside the changed-file scans. The owner posts it and closes the issue, or says so in that turn for the agent to run `gh issue comment <n> --body-file …` and `gh issue close <n>`. Nothing is posted otherwise | the owner's step | none |
| S12 | #4, not finished (F10); #20, 0085's | decided | #4: no comment and no close; its item 5 waits on 0057-PLAN. #20: by `0085-PLAN-adopt-go-llmprovider-sdk-v1-35-2.md`'s proposed amendment of 2026-12-22, S56 | none | none |

**The candidates** (each row's evidence is the fact it cites)

| Row | Record | Status | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- | :--- |
| S13 | 0087-PLAN's row (F1) | decided | leading word `in-progress 2026-12-16`, "approved 2026-12-16" kept inside the parenthesis; after S8's wait | the check | the check given "approved": FAIL (S28) |
| S14 | 0052-PLAN's row, 0063-PLAN's row (F1) | decided | each row leads `complete` with its date (2026-11-22; 2026-11-21), S7's history kept | the check | none beyond S1's |
| S15 | 0068-PLAN (F1, F3) | decided *(review, 2026-12-22: by S3, not S1)* | S3's mapping of the 2026-11-27 amendment's steps, `68cc159` cited; S1 only if step 7's three-host `make preflight` maps to recorded evidence, else the "Built and committed; open:" entry. Either way the row's leading word matches the file | the check; review; the mapping table | none |
| S16 | 0049-PLAN (F2) | decided | S1; and the MADR's Completion item 10 gains a dated note "met by P5a, P5b-1 and P5b-2" with their record lines and the code lines of F2 | the check; review | none beyond S1's |
| S17 | 0085-PLAN's row (F4) | decided | stays `in-progress`; the row says Phases 1 and 2 are committed (`2d2b801`, `4123aa1`) and Phase 3 is open, with its amendment's state | the check; review | none |
| S18 | 0036-PLAN (F5, F6) | decided *(Q1, 2026-12-22)* | S6's correction of `:779`; then a dated entry naming its three checks and how each is run (S36's table: all scripted, S37); its status by S45 | review | none |
| S19 | 0022, 0029, 0030 and 0031 PLANs (F5, F12) | decided *(Q1, 2026-12-22)* | one dated entry each, naming its outstanding checks, how each is run (S36's table) and that the PLAN closes by S45; status `in-progress` until then. 0029-PLAN's and 0030-PLAN's "WezTerm" gain a dated note "kitty, by 0091-MADR S44", the word struck, not deleted; 0029-PLAN also gets S46's note | review | none |
| S20 | 0002, 0026, 0070, 0071, 0072 and 0083 PLANs (F7), and 0068-PLAN (S15) | decided | S3, each | review; the mapping table | none |
| S21 | 0002, 0003 and 0004 MADRs (F8) | decided *(Q2, 2026-12-22)* | S5 | the check; review | none |

**The check** (`scripts/check_record_status.py`; Python 3.12, standard library only, no shell)

| Row | Condition | Status | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- | :--- |
| S22 | Input | decided | reads `docs/README.md`, the file names under `docs/decisions/`, and each MADR and PLAN row's linked record under `--root DIR` (default: the repository root, two levels above the script); reads nothing else, writes nothing | `--self-test` case `reads-only`: the temp tree's bytes and file list unchanged after a run | the script writes a cache file inside `--root` |
| S23 | A row whose leading status word equals the record's `status:` | decided | silent; counted | case `match` | the comparison inverted |
| S24 | A row whose leading word differs | decided | `FAIL <record file name> readme=<word> record=<word>`; every FAIL line names the record's file name, since one number can carry several PLANs (`docs/README.md:43-44`); the run goes on to the next row | case `drift`, with two PLANs of one number | the FAIL dropped for PLANs |
| S25 | Spelling: "in progress" and `in-progress`; "completed" and `complete` | decided | the same word | case `spellings` | the map without "completed" |
| S26 | A row leading with a struck span (`~~implemented~~ complete`) | decided | the first word after the struck spans | case `struck` | the strike not skipped |
| S27 | A record whose `status:` is `superseded by <record>` | decided | its first word | case `superseded-by` | the whole value compared |
| S28 | A leading word that is no status word (`approved`), or a row with no status cell | decided | `FAIL <record file name> no status word` | case `not-a-status` | unknown words passed |
| S29 | A record with no front matter, or no `status:` in it | decided | `FAIL <record file name> record has no status` | case `no-front-matter` | the row skipped |
| S30 | A linked record that cannot be read | decided | `FAIL <record file name> record unreadable: <path>`, the path relative to `--root` | case `missing-file`, asserting the line holds no absolute path | the row skipped |
| S31 | REPORT and GATES rows | decided | skipped; counted apart | case `report-skipped` | a REPORT compared |
| S32 | The end of a run | decided | one summary line, `rows=<n> fail=<n> skipped=<n>`; exit 0 with no FAIL, 1 with any FAIL, 2 when `docs/README.md` cannot be read or an argument is wrong. `--self-test` builds each case in a temporary directory, prints `FAIL <case>: <why>` for each case that does not give its expected lines and exit, goes on, and exits 1 if any case failed, else 0 | case `exit-codes` | exit 0 on a FAIL |
| S33 | Where it runs | decided | the `check-records` recipe runs it after `check_records.py`, so `make preflight` and the docs workflow run it; `docs/guides/developing.md` and `AGENTS.md`'s "Records" list name it. It is wired only after S13 to S17 make the tree pass, and only when the check also exits 0 on the shared working tree, so the sessions building 0089 and 0090 do not meet a new failing gate mid-phase | `make check-records` exit 0 on the tree; red at the PLAN's base on F1's rows | the recipe line removed: the PLAN's wiring test sees no `check_record_status` in `make -n check-records` |
| S34 | *(review, 2026-12-22)* The index's coverage: a MADR or PLAN file in `docs/decisions/` with no row; two rows linking one file; a row whose number or kind differs from its link's file name | decided | `FAIL <file name> not indexed`, `FAIL <file name> indexed twice`, `FAIL <file name> row says <NNNN> <KIND>`. `check_records.py` checks none of these (its docstring, `:9-20`). A FAIL of this kind at the PLAN's base, beyond F1's, is a stop: the record it names joins this table by amendment | cases `unindexed`, `twice`, `row-mismatch` | each FAIL dropped in turn |
| S35 | *(review, 2026-12-22)* A record's status word outside its kind's set | decided | MADR: `proposed`, `accepted`, `rejected`, `deprecated`, `superseded`; PLAN: `proposed`, `in-progress`, `complete` (with "completed", S25), `superseded`. Any other word: `FAIL <file name> <word> is not a <KIND> status` | case `kind-set`: a PLAN reading `accepted` | the set test removed |

**The owner's live checks** *(Q1, 2026-12-22)*. "The scripts" are `scripts/check_live_turns.py` and
`scripts/check_permission_prompt.py`. "The guide" is `docs/guides/owner-live-checks.md`. "The fake" is a script's stand-in
`gobble`, a Python script its `--self-test` writes to a temporary directory. A plant is one change to a script on a scratch
clone, caught by its own self-test case.

Scripted and guided, by record (S36):

| Record | Outstanding check (F12) | How | Where | Pass |
| :--- | :--- | :--- | :--- | :--- |
| 0022-PLAN P6 | Part B, `grok` `boring` and `grok` `dry`: S2, S3, S1 | guided: the verdict reads tone and house rules in prose | the guide, "0022: voices" | each step's "Passes when" in `0022-GATES-...:159-165` |
| 0022-PLAN P6 | S7, a compaction, under each of the four voices on both providers | guided, as above; it compacts with `--set compaction.keepRecentTokens=2000` (F13) | the guide, "0022: voices" | `/compact` ends with the voice's first-compaction line (none under `boring`), and each turn showed at most one ambient line (0022-MADR D12) |
| 0029-PLAN P3 step 1 | captures at 60, 100 and 200 columns, macOS and the Linux machine | scripted (S38) | `check_permission_prompt.py` | S38 |
| 0029-PLAN P3 step 1 | the headless capture on the Windows laptop | guided (S46) | the guide, "0029 and 0030: looks" | S46 |
| 0029-PLAN P3 step 2 | the owner's look in ~~WezTerm~~ kitty and Windows Terminal | guided | the guide, "0029 and 0030: looks" | the guide's 0029 list |
| 0030-PLAN P5 step 2 | the owner's look in ~~WezTerm~~ kitty and Windows Terminal | guided | the guide, "0029 and 0030: looks" | the guide's 0030 list |
| 0031-PLAN P2 | a live turn against a real provider, streamed | scripted (S37, `streaming`) | `check_live_turns.py` | S37 |
| 0031-PLAN P4a, P1b | a live sign-in to Grok or Kilo through the wizard | guided: the sign-in is the owner's hands in a browser or on a device page | the guide, "0031: a sign-in" | the guide's 0031 list |
| 0036-PLAN P7 | an image turn on Claude, the image after a tool result | scripted (S37, `image-claude`) | `check_live_turns.py` | S37 |
| 0036-PLAN P7 | the same on an OpenAI vision model | scripted (S37, `image-openai`) | `check_live_turns.py` | S37 |
| 0036-PLAN P7 | one Chat Completions server's listing and turn | scripted (S37, `chat-server`) | `check_live_turns.py` | S37 |

| Row | Condition | Status | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- | :--- |
| S36 | Which check is scripted, which guided | decided (Q1) | scripted when the owner runs one command, the script judges pass or fail from what it observes, and it reads no credential beyond what the check's record allows (0036-PLAN: "recorded without any credential"); otherwise guided. The table above applies it | review of P5 and P6 against the table | none |
| S37 | `scripts/check_live_turns.py` (0031-PLAN P2; 0036-PLAN P7) | decided | four checks with one setup, chosen by `--only` (default all): `bin/gobble` (`--gobble PATH`); print mode, `--output-format stream-json --no-session --no-context-files --no-skills --personality boring`; a fresh temporary working directory per check. **`streaming`**: `--no-tools --model <claude model>` and "Count from 1 to 40, one number per line, and nothing else."; pass: exit 0, at least three `agent_message_chunk` updates, at least 0.2 s between the first's and the last's arrival as the script reads them, and the joined text holds "40". **`image-claude`, `image-openai`**: the directory holds `swatch.png`, 64 by 64 pixels of one colour drawn at random from red, green, blue and yellow, written with `zlib` and `struct`; `--tools read --model <provider>/<model>` and "Use the read tool to open swatch.png in this directory, then reply with one word: the colour that fills it."; pass: exit 0, a `tool_call` for `read` and its completed update, and the reply's words after that update hold the drawn colour and none of the other three; text before the read completes is not judged *(review, 2026-12-22: a model may write a preamble before it calls `read`)*. **`chat-server`**, only with `--chat-server ID`: ~~`providers --check --json` gives `ID` the state `live`;~~ *(O1, 2026-12-22: `providers` never lists a chat server, F13)* `models list --provider ID` has a data row; its first model answers `--no-tools` "Reply with the single word: ok" with exit 0 and "ok" in the text, and that turn through the server is what shows it live. The model: `--claude-model` and `--openai-model`, else the first `models list --provider <p>` data row whose `images` column reads `yes` (F13). The result also keeps each provider's credential words from `providers --json` (they hold no secret; 0085-MADR S44) | self-test cases `streaming`, `streaming-one-chunk`, `image`, `image-wrong-colour`, ~~`image-reply-before-read`~~ `image-colour-before-read` (the colour named only before the read completes: `fail`), `chat-server`, `chat-server-not-listed`, `chat-server-absent`; *(O1, 2026-12-22)* `chat-server-no-ok` (the turn exits 0 with no "ok" in its text: `fail`); *(O3, 2026-12-22: every judged branch seen failing)* `streaming-exit`, `image-exit`, `chat-server-exit` (a turn that exits non-zero with an otherwise passing stream: `fail`, "gobble exited non-zero"), `streaming-no-40`, `image-no-read`, `image-read-not-done`, `chat-server-listing-failed` (`models list` exits non-zero: `fail`) | `streaming`: the chunk count or the spread not tested; `image-*`: the colour test removed, the order test removed; `chat-server`: ~~the state test removed~~ *(O1)* the data-row test removed; the "ok" test removed; *(O3)* each exit test removed, the "40" test, the read-call test, the read-completed test and the listing's exit test removed |
| S38 | `scripts/check_permission_prompt.py` (0029-PLAN P3 step 1) | decided | on macOS or Linux, no credential at all: a stub Chat Completions server on 127.0.0.1 (`http.server`, a free port, its own thread) whose first answer is one streamed tool call, `bash`, with the owner's example command of 0029-PLAN P1 copied whole; a scratch home holding only a `models.json` that declares the stub as chat server `stub` with model `stub-model`; *(review, 2026-12-22)* the child's environment built from an allowlist, `PATH`, `LANG` and `TERM` copied by name and `GOBBLE_HOME` set to the scratch home, and nothing else, so no `GOBBLE_*_DIR`, XDG or provider key variable reaches it (`internal/appdirs/dirs.go:36-38`, `:43-49`); `bin/gobble --model stub/stub-model --personality boring` started on a pseudo-terminal at 60, 100 and 200 columns by 40 rows, *(review)* made with `pty.openpty()`, its size set with `TIOCSWINSZ` before the start, and the child started by `subprocess.Popen` with the pseudo-terminal as its standard streams and `start_new_session=True`, so no `fork` runs while the stub's thread does, one run each, in a scratch working directory; a trust question asked first is answered no; "run it" typed; when the question is drawn (at most 30 s), the screen is read on a small screen model in the script (cursor moves, erases, autowrap at the width, SGR and OSC skipped, the cursor-position query answered, F14); then `c` cancels the question. Pass at each width: every word of the command whole on one row and the command whole; `Patterns:` once; an Allow row and a Reject row; `[f]` and `[c]`; at 200 columns no row of the question past column 120 (0029-MADR D1, D2 as amended by 0035-PLAN PQ4); and ~~the stub saw no second request carrying a tool result, so nothing ran.~~ *(O2, 2026-12-22: gobble answers a cancel with a second request carrying the declined call's result, F13)* no command output reached the model: the stub answers every request after the first with plain text, and no tool result it saw (the content of a `tool` role message) holds `=== staged ===` or `=== log ===`, the markers the owner's example command prints; the declined call's result passes. The call's own arguments, which hold the command's text, are not a tool result and are not read. ~~If no question can be reached from the binary this way, that is 0029-PLAN P3 step 1's own stop, raised first~~ *(review, 2026-12-22)* Whether the question can be reached this way is read from the code at P5 step 5.0 (a chat server's streamed tool call, the fresh home's trust question); code that shows it cannot is 0029-PLAN P3 step 1's own stop, raised before the build. An owner run that reaches no question within the bound is `inconclusive`, "no question reached", and goes back by S45. *(O3, 2026-12-22: after `c` the script waits, within the question's bound, for a request that carries a tool result; a request with none, such as a title call, does not end the wait. An owner run in which none arrives is `inconclusive`, "no tool result reached the stub": the pass needs at least one tool result seen)* | self-test cases `prompt-60`, `prompt-100`, `prompt-200`, `word-cut`, `patterns-twice`, `too-wide`, `ran` (the fake draws a canned question; ~~for `ran` the stub saw a tool result~~ *(O2, 2026-12-22)* every case's fake sends the second request after `c`, with the declined call's result, and the `prompt-*` cases pass with it; for `ran` the fake's tool result is the command's output, both markers in it: `fail`); *(review)* `env-allowlist` (the fake records its environment: only the four names); *(O3, 2026-12-22)* `silent-cancel` (the fake sends nothing after `c`: `inconclusive`), `title-first` (the fake sends a request with no tool result after `c`, then, a second later, one whose tool result is the command's output: `fail`), `no-reject-row`, `no-f`, `command-cut` (each judged branch seen failing) | the word test removed; the `Patterns:` count removed; the width cap not tested; ~~the stub's second request not checked~~ *(O2)* the marker test removed; *(review)* the environment inherited; *(O3)* the tool-result test removed; the wait ended by any second request; the Allow/Reject test, the `[f]`/`[c]` test and the whole-command test removed; the trust question answered yes |
| S39 | Who runs what | decided | an agent builds `bin/gobble`, writes each script and runs its `--self-test` and plants; it never runs a script without `--self-test`, nor `bin/gobble`. The owner runs `check_live_turns.py` on this macOS machine and `check_permission_prompt.py` on this macOS machine and the Linux machine, follows the guide, and reports each result file's verdicts and the guide's results lines. *(review, 2026-12-22)* Under `--self-test` each script refuses any executable outside the self-test's temporary directory and sets `GOBBLE_HOME` to a temporary directory in every child's environment, as `0085-MADR-adopt-go-llmprovider-sdk-v1-35-2.md` S69 | review of the execution record; case `self-test-guard` in each script | the guard removed |
| S40 | What a script reads and writes | decided | reads the commands' standard output and error, and for S38 the pseudo-terminal's bytes, in memory. Never opens `auth.json`, a keychain, `settings.yaml`, the owner's `models.json`, or anything under the configuration or state directory; reads no environment variable's value; passes no credential (gobble reads its own, as for any run). Writes one result file, `tmp/live-0091/<script>.json` under the repository root (ignored, F11): verdicts, reasons from a fixed list, counts, model ids, credential words, exit codes and timings; never a reply's text, a raw line, a screen row, or a path under a home directory. Its temporary directories and S38's scratch home are removed at the end. *(O3, 2026-12-22: the fixed list gains "no tool result reached the stub" (S38) and "script error" (S42))* | cases `marker` (a marker string in the fake's output, error and reply is absent from the result) and `no-paths`, in each script | a raw line copied into the result |
| S41 | Ending processes, on every exit path *(restated 2026-12-22 after the delta review: gobble's MCP servers and shell tools run in process groups of their own, 0085-MADR F36)* | decided | as `0085-MADR-adopt-go-llmprovider-sdk-v1-35-2.md` S67: every child, gobble in print mode or on the pseudo-terminal, is the leader of a new session; past its bound, on an exception, and on SIGINT or SIGTERM to the script: a snapshot of its descendants' process groups (`ps -A -o pid=,ppid=,pgid=`), SIGTERM to the leader, 15 s for gobble's own ladder, SIGKILL to the leader's group, the leader reaped, then SIGTERM, 3 s and SIGKILL to each snapshot group still present; the pseudo-terminal's descriptor is closed and the stub server shut down and its thread joined. Bounds: a one-shot command 120 s, a prompt 300 s, S38's wait for the question 30 s. An interrupted run ends exit 2, the verdicts not given `inconclusive` "interrupted", the result written. *(O3, 2026-12-22, two notes. Signals: each clean-up, the ladder above and, for S38, the descriptor's close and the stub's shutdown, runs ~~with SIGINT and SIGTERM blocked by `signal.pthread_sigmask(SIG_BLOCK, ...)`, then unblocked, so a signal that arrives during it is delivered after it has run whole~~ whole under a signal *(P5 pass 4, 2026-12-22: the mask is replaced by deferral, the note below)*; every helper thread (a pipe's reader, the stub's threads, the watcher below) blocks both at its start, so only the main thread receives them; once the checks have ended, a signal no longer interrupts the result's writing. Sweep always: a watcher thread takes the snapshot every 0.25 s while the leader lives, recording each descendant's process and group; at the end, after the leader's group is killed and the leader reaped, every recorded process still alive in its recorded group, and that process's descendants in a last snapshot, have their groups ended as above, on every exit, a normal exit included, so a setsid'd MCP server or shell child that gobble leaves behind is ended; the script's own group is never one of them)* *(P5 pass 4, 2026-12-22, by the owner's ruling "Pass 4: defer signals (Recommended)" after the delta review of pass 3: the mask left two windows. `pthread_sigmask` runs a handler that is already due before it returns, so a signal as the clean-up starts raised before the hold; and CPython runs handlers inside `Popen` while it waits for the child's exec, so a signal there left the new session's child running, bound to nothing. Blocking signals around `Popen` cannot close the second, because a child inherits the mask. So signals are deferred: the SIGINT and SIGTERM handler records a pending signal and returns, except inside one interruptible section around each blocking wait, the child's `wait` and S38's drive loop with its wait for the leader to leave. That section raises a pending signal on entry, a signal inside it raises from the handler, and its own `finally` turns deferral back on. Everything else, `Popen` and the clean-up included, runs with deferral on; after each clean-up, and after the checks, a pending signal raises the interrupt, so the run ends exit 2 with each check given no verdict `inconclusive`, "interrupted". Helper threads still block both signals at their start, so the kernel delivers them to the main thread, the only one where a Python handler runs)* *(P5 pass 4 close-out, 2026-12-22, by the owner's ruling, quoted: "Keep it, retire the plant (Recommended)". `quiet_thread`'s mask stays in both scripts as defence in depth, but under deferral it changes nothing a case can observe: the main thread no longer blocks either signal, so the kernel delivers them to it whether or not a helper thread blocks them, ~~and every section's wait polls at least every 0.05 s~~ *(corrected, P5 pass 5, 2026-12-22: that holds for Python 3.14 only; 3.15's `Popen.wait` blocks in kqueue or pidfd. The reason does not depend on the version: a signal that arrives is taken by the main thread's handler, which records it or raises from the interruptible section, so the wait ends at once or at its next return; with the mask removed both versions still stop in about 1.0 s. The one other thing the mask did, the watcher's helper `ps` inheriting the blocked signals, is moot, now that `ps` is in a group of its own, the note below)*. The plants `O3-thread-mask-removed` and `O3-thread-mask-removed-pty` (the mask removed) are retired as equivalent: removing the mask yields a program no case can tell from the original)* *(P5 pass 5, 2026-12-22, by the owner's ruling, quoted: "Pass 5: fix it (Recommended)", after the delta review of pass 4 found a regression pass 4 introduced: the clean-up's `ps` ran in the script's foreground process group, and a terminal's Ctrl-C signals that whole group, so a `ps` running then died, `Snapshot.take` returned an empty table, and the clean-up ended no descendant's group; the reviewer reproduced a leader's setsid'd child left running. Every `ps`, the clean-up's, the snapshot's taken while the leader lives, and the watcher's, now starts through `spawn()` with `process_group=0`, a process group of its own, so a signal to the script's group does not reach it. "Every child starts through `spawn()`" is now true of every child the checks start; before this pass it was not, for `ps`)* | cases `tree-cleanup` (the fake's grandchild, in its own process group and ignoring SIGTERM, is gone after the run, its group too), `signal`, `timeout`, in each script; *(O3)* `signal-during-cleanup` (SIGTERM to the script during the leader's grace: no process of the fake's tree survives) and `orphan-after-exit` (the fake starts a setsid'd child that ignores SIGTERM and exits 0: the child is gone after the run), in each script; *(P5 pass 4)* `signal-at-popen` (a stub `Popen` sends the script SIGTERM once the child exists) and `signal-at-cleanup` (SIGTERM as the clean-up starts), in each script: no process is left, and each check without a verdict is `inconclusive`, "interrupted"; *(P5 pass 5)* `signal-at-sweep` (a self-test seam sends SIGINT to the script's whole process group, a terminal's Ctrl-C, once the clean-up's `ps` has started, after a gobble that left a setsid'd child behind: the child is gone after the run, and each check without a verdict is `inconclusive`, "interrupted"), in each script | `proc.kill()` in place of the group kill; the descendant sweep removed; the SIGTERM handler removed; a bound removed; *(O3)* the signal hold removed *(P5 pass 4: re-anchored as deferral not turned back on after a wait)*; the watcher's record not used; *(P5 pass 4)* the handler raising at once again; *(P5 pass 5)* `process_group=0` dropped from the `ps` |
| S42 | Exit codes, and the self-test | decided | 0: every selected check `pass`. 1: any `fail`. 2: any `not run` or `inconclusive`, a usage error, a missing binary, or Windows ("POSIX only"). `--self-test` runs each case against the fake, prints `FAIL <case>: <why>` for each that misses its expected verdicts and exit, goes on, and exits 1 if any failed, else 0. *(O3, 2026-12-22: a name given twice to `--only` is a usage error, exit 2. An unexpected exception in a run exits 2, never 1, with the result written: each check given no verdict is `not run`, "script error", and the error's type is printed)* *(P5 pass 4, 2026-12-22: a malformed hidden `--hooks` value, the self-test's seam, is a usage error too, exit 2, and nothing runs)* | case `exit-codes`, in each script; *(O3)* `only-duplicate` (live), `crash` (each script: the fake removes the run's working root, so the next check cannot start); *(P5 pass 4)* `hooks-malformed` (each script: not JSON, a list, an unknown bound) | every exit collapsed to 0; *(O3)* the duplicate test removed; a crash exiting 1; a crash's unreached checks written `inconclusive` |
| S43 | Each script seen failing on a planted fake | decided | each self-test first runs against a stub script that writes `not run` for every verdict: every case FAILs. Then each row's plant, one at a time, through go-shared's `plant.py` as a command plant whose `want` is its case's `FAIL <case>:` text | the plants caught | as S37, S38 and S40 to S42 list |
| S44 | The guided checks | decided | `docs/guides/owner-live-checks.md`, written by P6 from the PLAN's spec: per check, the commands (with `bin/gobble`), what to look at, what counts as a pass, and a results line to send back. 0029's and 0030's looks are restated for kitty: the owner uses kitty, and the WezTerm records are legacy (F15) | review against the PLAN's spec | none |
| S45 | The owner's reported result | decided | each of the five PLANs closes with a dated entry quoting the owner's results. Every check `pass` (a script's verdicts with exit 0, or a guide check's pass words): S1. A `fail`: the PLAN stays `in-progress`, and the failure goes back to that record as a follow-up, a dated "Live check failed (0091): <check>, <reason>" entry with the same words in its index row. A `not run` or `inconclusive`: back to the owner with its reason, for one more run at most on the owner's word | review | none |
| S46 | 0029-PLAN P3 step 1 on the Windows laptop | decided | not scriptable with the standard library (F14): the guide's Windows Terminal look carries the same widths, 60, 100 and 200 columns, and S38's pass list; 0029-PLAN gets a dated note saying so | review | none |
| S47 | A scripted check with no credential for its provider, no listed model that takes images, or no `--chat-server` | decided | that check is `not run`, its reason named ("no credential", "no listed model takes images", "no chat server named"); the others still run; exit 2; it goes to the owner by S45 | case `chat-server-absent`; case `no-image-model` | the check run with no model |
| S48 | *(delta review, 2026-12-22)* A check still `not run` or `inconclusive` after S45's one more run, including one that cannot run at all, such as `chat-server` when the owner runs no Chat Completions server | decided: "Stay open, named (Recommended)" (Q3, 2026-12-22) | no waiver: the PLAN stays `in-progress`, with a dated entry "Built; open: <check>, not run: <reason>" (S3's form), and its index row carries the same words (S7). The check stays in the script and the guide for a later run, and the PLAN closes by S45 when it runs and passes. 0036-PLAN may stay open for as long as no Chat Completions server runs, its open item named, not hidden | review of P7's entry and row; the check (S23: row and file agree) | none |

**Owner rulings, 2026-12-22** (relayed by the coordinator; each quoted exactly)

| Question | Ruling, quoted | What it decides | Rows |
| :--- | :--- | :--- | :--- |
| Q1 | "provide guidance for what i need to run, or script it for me." | The owner runs the five PLANs' live checks rather than waive them: a script where a check can be scripted, a step-by-step guide where it cannot; 0030's look restated for kitty | S4, S18, S19, S36 to S47 |
| Q2 | "Accept each, dated note (Recommended)" | 0002, 0003 and 0004 MADRs are accepted, by a dated note written in P2's record-edit step; their status changes when the PLAN executes | S5, S21 |
| Q3 | "Stay open, named (Recommended)" | a live check that cannot run (such as 0036's chat-server check with no Chat Completions server) leaves its PLAN `in-progress`, with the entry "Built; open: <check>, not run: <reason>" and the same words in its row; the check stays in the script and the guide | S48 |
| Acceptance | "Approve; build after folding in (Recommended)" | this MADR `accepted`, its PLAN `in-progress` (approved), and the 0085 amendment accepted with 0085-PLAN Phase 3 approved; the build starts as a separate stream after 0089 P3 commits | the front matter; the PLAN |
| O1 *(P5 pass 1 stop)* | "Drop the providers test (Recommended)" | `chat-server` no longer asks `providers --check --json` for a `live` state, which no chat server can show (F13); `models list --provider ID` has a data row, and one "ok" turn through the server shows it live. New case `chat-server-no-ok`; the plants are the data-row and "ok" tests removed | S37 |
| O2 *(P5 pass 1 stop)* | "No command output reached the model (Recommended)" | the last pass item of S38 reads the tool results the stub saw, not whether a second request came: the stub answers it with plain text, and no tool result holds `=== staged ===` or `=== log ===`. Case `ran`: the fake's tool result is the command's output; the plant is the marker test removed | S38 |
| O3 *(P5 pass 2 review)* | "Pass 3: both + minors + sweep always (Recommended)" | the review's two important findings and its minors are fixed in a third pass of P5: the clean-up runs whole under a signal (S41); the permission check needs a request carrying a tool result (S38); a usage error or crash exits 2 with unreached checks `not run` (S42); every judged branch gets a case and a plant (S43). Its open question is ruled "sweep always": the descendant sweep runs on every exit, normal ones included (S41). *(P5 pass 4, 2026-12-22: the delta review of pass 3 found the signal hold leaves a child running when a signal lands as the clean-up starts or inside `Popen`. The owner ruled the fourth pass, quoted: "Pass 4: defer signals (Recommended)". The hold is replaced by deferral with one interruptible section around each blocking wait, as S41's note states; a malformed `--hooks` becomes a usage error, as S42's note states)* *(P5 pass 5, 2026-12-22: the delta review of pass 4 found the clean-up's `ps` in the script's own process group, so a Ctrl-C there left a setsid'd child running. The owner ruled the fifth pass, quoted: "Pass 5: fix it (Recommended)". Every `ps` starts through `spawn()` in a group of its own, as S41's note states)* | S37, S38, S40 to S43 |

Counts: 48 rows. 45 decided; 3 out of scope (S8 to S10); none open. *(2026-12-22, later: S4, S5, S18's status, S19
and S21 decided by the owner's rulings; S36 to S47 added. 2026-12-22, after the delta review of that pass: S37, S38, S39 and
S41 restated, F13's line corrected, and S48 added, open on Q3. 2026-12-22, accepted: S48 decided by Q3. 2026-12-22, after P5
pass 1's stop: S37 and S38 restated by O1 and O2; the count is unchanged. 2026-12-22, after the review of P5 pass 2:
S37, S38 and S40 to S42 gain dated notes by O3; the count is unchanged. 2026-12-22, after the review of P5 pass 3: S41,
S42 and O3 gain dated notes by the owner's pass 4 ruling; the count is unchanged. 2026-12-22, after the review of P5 pass 4: S41
and O3 gain dated notes by the owner's pass 5 ruling; the count is unchanged.)*

### Open questions

*Q1, Q2 and Q3 ruled 2026-12-22 (the rulings table above), kept as history. None is open.*

**Q1 (S4, S18, S19).** Five PLANs are open only on owner-run live checks never recorded (F5). How do they close?
*(Ruled 2026-12-22 in the owner's own words, "provide guidance for what i need to run, or script it for me.": option 2, with
scripts and a guide in place of a kit per check; S36 to S47.)*

1. **Waive by name, then close (Recommended).** One prompt lists each check; the owner's answer is recorded per PLAN as a dated
   "declined by the owner" entry naming the check, and the PLAN closes by S1. Cost: one owner prompt; the checks stay unproven,
   and the close-out says so.
2. **Run them.** Each check gets a kit and the owner's time. Cost: at least five owner runs; 0030's is a look in WezTerm, which would
   first need restating for the terminal the owner now uses; the PLANs stay open until each runs.
3. **A new status word, `built`, for code complete with live checks open.** Cost: a status outside the skill's set, in the check,
   the index and every reader; the checks are still never run.

**Q2 (S5, S21).** 0002-MADR, 0003-MADR and 0004-MADR read `proposed` while their work is built (F8). What is their status?
*(Ruled 2026-12-22: option 1, "Accept each, dated note (Recommended)"; S5.)*

1. **The owner accepts each, dated (Recommended).** A dated acceptance note in each, quoting the owner's word; the rows follow.
   Cost: one owner prompt and three notes.
2. **Leave them `proposed` with a dated note "built; never formally accepted".** Cost: the drift stays, and the check, which
   compares row to file, cannot see it.
3. **Supersede each with a new record.** Cost: three new records restating decisions that stand.

**Q3 (S48).** *(Ruled 2026-12-22: option 1, "Stay open, named (Recommended)"; S48.)* *(delta review, 2026-12-22)* A check can stay `not run` or `inconclusive` after its one more run, and one may
never run: `chat-server` needs a Chat Completions server the owner may not run. Q1's ruling rules out a waiver, so nothing
decides how such a PLAN ends.

1. **The PLAN stays `in-progress`, the check named (Recommended).** A dated "Built; open: <check>, not run: <reason>" entry,
   S3's form, and the same words in its row; the check stays in the script and the guide for a later run. Cost: 0036-PLAN may
   never close; its open item is named, not hidden.
2. **The script brings its own server.** `chat-server` starts a stub Chat Completions server on 127.0.0.1, as S38 does, so the
   check always runs. Cost: it then proves gobble against a stub, not a real server as 0036-PLAN P7 asks; a listing endpoint,
   about three cases and their plants.
3. **The owner declines that check by name.** A dated "declined by the owner" entry, and the PLAN closes by S1. Cost: a
   waiver, which Q1's ruling otherwise rules out; the check stays unproven.

### Consequences

* Good, because the index can be trusted again, and a new drift between it and the front matter fails `make check-records`.
* Good, because three issues close on evidence, with no post made without the owner.
* Neutral, because the check compares words, not work: a row and a file that agree and are both wrong pass (S3 and F9 cover
  that by review, not by machine).
* Bad, because every change of a PLAN's status now needs its index row in the same change, or the gate fails; `AGENTS.md`
  already asks for that.
* Bad, because the edit to 0087's row waits for another session's index edits (S8).
* Good, because no live check is waived: five PLANs close on the owner's own runs (S45). *(Q1, 2026-12-22)*
* Bad, because two owner-run scripts and a guide join the repository, with their self-tests, plants and a review; and the
  checks spend the owner's time and some tokens on three providers. *(Q1, 2026-12-22)*
* Neutral, because 0029's Windows capture becomes a look, not a capture, since the standard library cannot drive Windows'
  pseudo-console (S46).
* Neutral, because a check that cannot run leaves its PLAN open, named: 0036-PLAN may stay `in-progress` while the owner runs
  no Chat Completions server (S48). *(Q3, 2026-12-22)*

### Confirmation

The PLAN's gates: the check red at its base on F1's rows and green after the edits; every self-test case and plant caught;
`make check-records` and `make markdownlint` exit 0; the mapping tables of S3 recorded; a `code-reviewer` review of the script
with no blocker; each issue post the owner's. *(Q1, 2026-12-22)* And: each owner-run script's self-test red on its stub and
green, every plant of S43 caught, a `code-reviewer` review of both scripts with no blocker, the guide written to S44, and
each of the five PLANs closed or followed up by S45 on the owner's reported results.

## Pros and Cons of the Options

### A. A rule, one pass, and a check

* Good, because the rule decides the hard cases once (built but unclosed, live checks, superseded phases), and the check keeps
  the easy case from returning.
* Bad, because it adds a script and a recipe line.

### B. One pass, no rule, no check

* Good, because it is records only.
* Bad, because nothing stops the next drift, and each hard case is argued again.

### C. Generate the status column

* Good, because the column cannot drift.
* Bad, because the index's parentheses are the dated history of each record, and a generated column drops them or needs a
  second source for them.

## More Information

* `0085-MADR-adopt-go-llmprovider-sdk-v1-35-2.md` and its PLAN carry the #20 script, by their proposed amendment of 2026-12-22.
* The skill `madr-and-plan-writing` defines the PLAN status words (`proposed`, `in-progress`, `complete`, `superseded`) and says
  `complete` only when every acceptance criterion is met. S1 and S3 apply that.
