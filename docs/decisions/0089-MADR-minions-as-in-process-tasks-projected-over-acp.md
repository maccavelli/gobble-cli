---
status: accepted
date: 2026-12-23
decision-makers: repository owner
consulted: "gobble-cli at `5cc4f77` (`main`, clean) and its branch `wip/0076-p7-pass1` at `938fd19` (0076 P7 pass 1), read and probed read-only; acp-go-sdk2 `v1.38.0` (`0e11912`); go-llmprovider-sdk `v1.35.2` (`71742d6`); go-shared `2eef2a7`; the reference sources codex `0e2abb4`, goose `b7ebec5`, opencode `81e0162`, kilocode `7e63841` and pi `7eb1b9f`, read at those commits and never built or run; the web sources in More Information, read 2026-12-17; the 0076 Amendment 43 missing-case review of 2026-12-17; 0086-MADR and 0087-MADR as committed at `5cc4f77`"
informed: "magic-cli-remote (its 0195-MADR S3 trigger, now at this record's P11); the coordinator (0086 and 0087 follow-ups, More Information)"
---
<!-- markdownlint-disable MD013 MD024 MD033 MD036 MD060 -->

# Minions as in-process tasks projected over ACP: one owner per run, one fence per tree, and a log that reconciles

Associated PLAN: [0089-PLAN-minions-as-in-process-tasks-projected-over-acp.md](0089-PLAN-minions-as-in-process-tasks-projected-over-acp.md)

*(2026-12-17, the coordinator, at acceptance: under the owner's ruling MR15, **"Fix these, my check, then accept (Recommended)"**, the coordinator checked each of record pass 5's six items in the text: the claim before `Tree.BeginTurn` with `liveSession.cancelEarly` (the `claimTurn` bullet, the lock order, path rows 3 and 4); `turnReq` cleared at release and ids compared by `requestKey` (path row 5); the drain hook started after `Tree.mu` is released and never on the reader (the `Tree.mu` row, the goroutines bullet); children stopped and joined or abandoned before a run's context ends (path row 15, the `Ending`/panic row); the watcher holding the connection `SetAgentConnection` stored and joined by `Serve` (path rows 8 and 9); and the go-shared status, now settled: Amendment R accepted, go-shared `313ca28`. This MADR is accepted. One placement follow-up from pass 5 stands for the builder: B16's wired depth-2 leg needs depth 2, which P6 builds, so it runs in P6 and P5 runs B16's other legs; that is a placement, not a change of outcome.)*

*(2026-12-21, amendment: the owner's rulings on the three deviations of the PLAN's P1 pass 1, written in as rows BR1 to BR3 (the
section "BR. The owner's rulings on P1 pass 1"). BR1, **"Stand-in now, PLL4 in P5 (Recommended)"**: L4's plant cell names P1's
stand-in, PLL4x, and moves PLL4 to P5's wired test. BR2, **"Move spec.go to P5 (Recommended)"**: `Runner`'s doc comment changes in P5
(the PLAN's Files lists). BR3, **"Export them now"**: the names table gains a row for the tree's owner-side API and the pool's queued
count, and "The run state machine" gains the cell `Running` + cancelled, which B12 already decides. No outcome of another row changes;
the record stays `accepted`.)*

*(2026-12-21, amendment, before P1 pass 3: the owner's rulings on the code review of P1 pass 2, written in as rows BR4 to BR9 (the
section "BR, continued. The owner's rulings on the review of P1 pass 2"). **"Pass 3: blocker, Move, minors (Recommended)"**: BR4, an
ended run's spend stays in the budget (A6's new leg; H9's and BR3's "read from the root's file at open" corrected); BR5, `Tree.Move`
refuses a move into `Ended`; BR6, `Tree.End`'s refusal names a wrong input; BR7, one test of all 70 state and input pairs against "The
run state machine". **"Move performs place effects (Recommended)"**: BR8, `Tree.Move` carries out that table's place effects and a place
is given back at most once, with no new export (the state table's and the names table's dated notes). **"Refuse negative/NaN/Inf
(Recommended)"**: BR9, `Tree.SetSpent` refuses a negative, NaN or infinite spend. A6, B2, H9 and BR3 carry dated notes; no other row's
outcome changes, and the record stays `accepted`.)*

*(2026-12-21, amendment, before P2 pass 1's code: the PLAN's P2 stopped at its step 0 before any code, and the owner ruled its three
findings, written in as rows BR10 to BR12 (the section "BR, continued. The owner's rulings on P2's step 0"). BR10, **"Note them read-only
(Recommended)"**: `acpserver/extensions.go`, `acpserver/minionroll.go`, `acpserver/minionsession.go` and `acpserver/title.go` join P2's
Files parenthetical as read and unchanged. BR11, **"Scope CC3 to runTurn's sends (Recommended)"**: CC3 covers `runTurn`'s own sends;
`startTitle` and `reconcileMinions` keep `Agent.connOf` until P3 and P6 handle minions. BR12, **"Plant an extra method
(Recommended)"**: PLCC2 adds `Done` to `clientConn` in place of removing a method. CC2 and CC3 carry dated notes; no other row's outcome
changes, and the record stays `accepted`.)*

*(2026-12-21, amendment, before P3 pass 1's code: the PLAN's P3 stopped at its step 0 before any code, and the owner ruled its three
findings, written in as rows BR13 to BR15 (the section "BR, continued. The owner's rulings on P3's step 0"). BR13, **"Note them
read-only (Recommended)"**: `acpserver/minionbg_0076_test.go`, `acpserver/minionbg2_0076_test.go`, `acpserver/minionbg6_0076_test.go`,
`acpserver/minionbg7_0076_test.go` and `subagent/tool.go` join P3's Files parenthetical as read and unchanged. BR14, **"On minionTask
now, Node in P4 (Recommended)"**: in P3 a run's written set is held by `minionTask`, and P4 moves it onto `Node.written`. BR15,
**"option 1"**: each minion keeps its own peer, whose client holds the root's `Fs` and `Terminal`, and `minionConn.Negotiated()` returns
the root's request plus `initializeOn`'s answer, so minions get no notices. B30, the `clientConn` bullet, the `minionTask` bullet and the
names table carry dated notes; no other row's outcome changes, and the record stays `accepted`.)*

*(2026-12-21, amendment, before P3 pass 1's code: P3's second attempt stopped at step 0 again, and its full re-scan named four more
files; the owner approved the PLAN's Files amendment, quoted: **"Approve as written (Recommended)"**, written in as row BR16:
`acpserver/minionbg4_0076_test.go`'s one link prompt becomes the fixture's direct turn, assertions kept; `acpserver/mcp.go`,
`acpserver/minionusage.go` and `acpserver/rules.go` are read and unchanged; `minionLink.client` is the root's one `minionConn`, so
`acpserver/minionbg7_0076_test.go` stays unchanged. No other row's outcome changes, and the record stays `accepted`.)*

*(2026-12-21, amendment, before P3 pass 1's code: P3 stopped a third time before any code, on R375's bound and R465 for a turn run
directly, and on the `_0076` legs that pin what X1 retires. The owner ruled, quoted: **"Turn on a short goroutine (Recommended)"** and
**"Delete them, citing X1 (Recommended)"**, and asked for one focused missing-case review of P3 against every still-standing 0076
ruling and test, **"Yes, one focused review first (Recommended)"**. That review found twelve conflicts, F1 to F12, each with a
recommended row; the owner ruled, quoted: **"Apply all 12 recommended (Recommended)"**. They are written in as rows BR17 to BR28 (the
section "BR, continued. The owner's rulings on P3's design review"): the short turn goroutine and its claim (BR17), a panic on it
(BR18), the foreground order kept in P3 (BR19), the direct open (BR20), the direct minion close (BR21), X1 narrowed row by row with the
deleted legs (BR22), the holder for a closed root (BR23), `minionConn`'s extension and elicitation methods (BR24), P3's table rows
that could not hold (BR25), `endpoint` kept (BR26), BR11's P3 half (BR27) and the failed report's line (BR28). B4, B14, B31, E7, DF2,
DF8, X1, BR11, the `runTurn` and `minionConn` bullets and the names table carry dated notes; no other row's outcome changes, and the
record stays `accepted`.)*

*(2026-12-22, amendment, before P3 pass 2's code: the `code-reviewer` pass over P3 pass 1 returned FIX REQUIRED. Its finding against
B14 and BR18 (a panic on the foreground turn goroutine after the run's cancel was never logged) is fixed under BR18, whose dated note
says how; the owner ruled the review's three further points, written in as rows BR29 to BR31 (the section "BR, continued. The owner's
rulings on P3's code review"). BR29, **"Fix it in P3 pass 2 (Recommended)"**: a run's end writes are panic-safe, recovered once, logged
once and never re-entered, on the foreground and the background path. BR30 and BR31, **"Both in P3 pass 2"**: `Agent.closeMinion`
cancels and removes the minion in one section of `Agent.mu`, and `Agent.minionInfoOf`'s parent, root, depth and tools refusals each
regain a test. B14, B30, BR18, BR21 and the names table carry dated notes; no other row's outcome changes, and the record stays
`accepted`.)*

*(2026-12-22, amendment, before P3 pass 3's code: the delta review of P3 pass 2 returned FIX REQUIRED on one test gap against BR29
(deleting the guard's "never entered again" check failed no test) and named three small gaps against BR29 and BR18. The owner ruled a
third build pass, a deviation, quoted: **"Pass 3: gap plus the 3 minors (Recommended)"**. BR29 carries three dated amendments (a leg
that re-enters the guard after it gave up; the opened mark named in the background warning; a panic after every wanted entry landed,
the parent's usage update, leaves the end as written) and BR18 one (the normal-path panic legs count the panic's log lines). The names
table gains the test hook `Agent.afterForegroundEnd`. No other row's outcome changes, and the record stays `accepted`.)*

*(2026-12-22, amendment, before P4 pass 2's code: the PLAN's P4 pass 1 stopped at its step 0 before any code, on six cases C1 to C6
(BR19's foreground order against three kept `_0076` legs; the tree's missing exported route; P3's early slot give-back against the
tree's place model; A17's wired leg against P1's hooks as built; the Files gaps; E6's hook). The owner ruled, quoted: **"Apply all 6
recommended (Recommended)"**. They are written in as rows BR32 to BR37 (the section "BR, continued. The owner's rulings on P4's step
0"), each the recommended option of pass 1's step 0 report: the three legs restated as "the run ends failed" (BR32); a small exported
tree API, `Tree.Lookup`, `Tree.WaitSlot`, `Tree.MarkWritten`, `Tree.Written`, the `Written` constants and `Node.Done` (BR33); no early
give-back of a run's slot, B20's rule one phase early (BR34); A17's wired leg restated to P1's hooks (BR35); the Files amendment
(BR36); E6's hook `Agent.beforeMinionEnd` (BR37). A9, A17, B20, E6, BR14, BR19, M8 and the names table carry dated notes; no other
row's outcome changes, and the record stays `accepted`.)*

*(2026-12-22, amendment, before P4 pass 3's code: the PLAN's P4 pass 2 recorded BR32 to BR37, re-ran its step 0 and stopped again
before any code, on two cases: C7, L9's "ended minion id is unknown" against three kept `_0076` legs that serve a fork or clone of a
minion after its run ended; C8, `acpserver/personality.go` outside P4's Files, a caller of `extSession`. A third build pass on P4 is a
deviation the owner ruled. The owner ruled, quoted: **"Reachable until closed (Recommended)"** (C7), **"Hybrid: one resolver + scope
table (Recommended)"** (C8), **"Accept the 15 as proposed (Recommended)"** (the scope of fifteen `_gobble/*` methods) and
**"Root-or-minion, refuse after end (Recommended)"** (the queue group). They are written in as rows BR38 to BR42 (the section "BR,
continued. The owner's rulings on P4 pass 2's step 0"): an ended minion stays reachable through its root's holder until it is closed,
and L9 reads "unknown or closed" (BR38); one resolver, `extSession`, enforces a scope table keyed by method name (BR39); the twenty
methods' scopes (BR40); the queue group served on a live minion and refused once its run has ended (BR41); L8, its plants and
`TestMinionClientLimits_0089` restated for the five root-only methods (BR42). L8, L9 and the names table carry dated notes; no other
row's outcome changes, and the record stays `accepted`.)*

*(2026-12-22, amendment, before P4 pass 4: P4 pass 3 recorded BR38 to BR42, built the tree API of BR33 and stopped before the
`acpserver` build on one case, C9: every run admitted through `Tree.Admit` meets A8's parent check, which four kept `_0076` legs, whose
depth-1 parent has no live node, fail. It was P4's third stop, which the owner treats as a failure of the record. The owner ruled,
quoted: **"C9 fix + full P4 review (Recommended)"**: C9 is decided as the stop report's option 1, written in as row BR43 (the section
"BR, continued. The owner's ruling on P4 pass 3's stop"): a test helper, `minionFixture.standIn`, gives each such parent a live node in
its root's tree and ends it at the test's cleanup; the four legs' assertions are kept, and R73's ended parent, which the tree cannot
reach, gives way to a live one. A focused missing-case review of everything P4 still builds follows before pass 4. A8, M8, BR38 and the
names table carry dated notes; no other row's outcome changes, and the record stays `accepted`.)*

*(2026-12-22, amendment, before P4 pass 4's code: the focused P4 review found five conflicts, C10 to C14, and checked 64 items clean.
The owner ruled, quoted: **"Names-table deletion row (Recommended)"** (C10), **"Narrow 'stopping' (Recommended)"** (C11), **"Wire
Tree.Stop now"** (C12), **"Add both as recommended (Recommended)"** (C13, C14), and R73's premise note as the review wrote it; written
in as rows BR44 to BR49 (the section "BR, continued. The owner's rulings on the full P4 review"): `minionLink.pools` deleted in P4 by a
names-table row (BR44); `stopping` narrowed to `Stopping`, `Ending` before the end is written, or a mark, with a background run's
`Tree.End` after `afterRunEnd` (BR45); `Agent.Cancel` calling `Tree.Stop(id, CauseUser)` for a queued or admitted run's id (BR46); A3's
wired "no node" in P4 and the final `Tree.SetSpent` held from P6 (BR47); P5's hand-off of four more legs (BR48); R73's stand-in
(BR49). A3, B2, E6, L25, MR1 and the names table carry dated notes; no other row's outcome changes, and the record stays `accepted`.)*

*(2026-12-22, amendment, P4 pass 5: P4 pass 4 built every row and caught 29 of its 30 plants; it stopped on C15, PLBR43b not
caught, since no leg closes a root while a stand-in is live. The owner ruled, quoted: **"Add one test leg (Recommended)"**: BR43
gains the leg `TestMinionStandIn_0089/close_sweeps_no_stand_in`, and PLBR43b is restated as the close's sweep waiting on
`Tree.Shutdown`'s snapshot with `Tree.Wait`, aimed at it (BR43's dated note). No row's outcome changes, and the record stays
`accepted`.)*

*(2026-12-22, amendment, P4 pass 6: the code review of P4 pass 5 returned FIX REQUIRED on one decided row, BR47, found one minor
conflict with R137, and named two open races. The owner ruled, quoted: **"Pass 6: both fixes + probe the races (Recommended)"**;
written in as rows BR50 to BR53 (the section "BR, continued. The owner's ruling on the code review of P4 pass 5"): a claimed run's
final spend kept by its claimant and reported at its node's `Tree.End` (BR50, which gives BR47's final `Tree.SetSpent` a P4 test
through a new test hook); a foreground run still opening at a close's deadline claimed (BR51); the window between a background run's
`Done` and its `Tree.End` probed (BR52); a close during a failed spawn probed (BR53). BR47 and the names table carry dated notes; no
other row's outcome changes, and the record stays `accepted`. The probes, the same day: BR52's window matches C11's design and is
decided with its legs; BR53's reproduced, and A9 and L11 decide its outcome, so its fix is built; each row's dated note says how.)*

*(2026-12-22, amendment, P4 pass 7: the delta review of P4 pass 6 returned FIX REQUIRED on one test gap against BR50, whose wait for
the claimant's spend was exercised only by chance (deleting it failed 13 of 90 runs), and named a pre-existing window, narrowed by pass
6, in which a sweep claims a background run before its inbox ticket is taken. The owner ruled a seventh build pass, quoted: **"Pass 7:
test leg + ticket race (Recommended)"**, and accepted the authority pass 6 cited for BR53, quoted: **"Accept A9 and L11
(Recommended)"**. BR50 carries a dated note (two legs that hold the claimant's roll-up append, and the plant PLBR50-wait); the window
is row BR54 (the section "BR, continued. The owner's ruling on the delta review of P4 pass 6"), decided by 0076-MADR R425; BR53
carries a dated note (the authority, and the spawn mark's new place). No other row's outcome changes, and the record stays
`accepted`.)*

*(2026-12-22, amendment, P5 pass 2, before P5's code: P5 pass 1 re-grounded the phase at `2851de8` and stopped before any code on five
cases. The owner ruled, quoted: **"Readable until closed (Recommended)"**, **"Test helper ends the node (Recommended)"**, **"Record pass
first (Recommended)"**, **"Same leg, catchable plant (Recommended)"** and **"Store refuses after close (Recommended)"**; written in as
rows BR55 to BR60 (the section "BR, continued. The owner's rulings on P5's step 0"): an ended minion stays readable until its root's
close, its session kept on the root (BR55); the stand-in helper ends its node when it is stopped (BR56); each of P4's claim-path legs
and plants kept, restated or retired (BR57); an abandoned run reports its own roll-up's spend (BR58); the held-call variant of
`start_window` with a plant P5 keeps (BR59); `session/jsonl`'s log refuses an append after its close (BR60). The missing-case check
over P5 as amended left two rows open, BR61 (kept legs and files that use names P5 deletes, `Agent.closeMinion` among them) and BR62
(an append stuck in a write at the close's deadline), each with three options under "Open rows"; P5's build waits for them. L16, L23,
E9, BR38, BR43, BR48, BR50, BR51, BR53, BR54 and the names table carry dated notes. No other row's outcome changes. The status line is
left `accepted` for the coordinator to decide: the record rule makes a record with an open row `proposed`, and BR61 and BR62 go to
the owner before P5's build.)*

*(2026-12-22, status: the owner ruled on pass 2's two additions, quoted: **"Accept both; mark proposed until closed
(Recommended)"**. BR55's move of the holder's map onto the root (`liveSession.minions`) and R459's restated leg (BR55 item (2)) stand
as decided. This record reads `proposed` from this note until BR61 and BR62 are closed; the status line was changed by P5 pass 3.)*

*(2026-12-22, amendment, P5 pass 3, before P5's code: the owner ruled pass 2's two open rows, quoted: **"One more record pass
(Recommended)"** (BR61) and **"Bound it by the deadline (Recommended)"** (BR62). This pass is BR61's record pass, written before any
code. A read-only name scan of every Go file at `2851de8` for every name P5 deletes (the names table's P5 deletion row, `Agent.closeMinion`,
`Agent.afterMinionTaken`, `Agent.afterForegroundEnd`, the fields P5's Files bullet deletes, BR57's spawn mark and kept spend, the
holder's helpers, and the fixture's accessor `minionFixture.link`) named seven files outside P5's Files, one of them production
(`acpserver/minionsession.go`). BR61 is decided in sixteen rows, BR61a to BR61p (the section "BR, continued. The owner's rulings on P5
pass 2's open rows"): the holder's members each find a home on the root (BR61a); the fixture's accessor goes with the holder (BR61b);
`minionTask` takes `minionRunner`'s place as the `subagent.Runner`, as the architecture's `minionTask` bullet says (BR61c);
`Agent.closeMinion` is deleted as the names table and BR21 say, each caller restated or retired (BR61d); each expiry or claimant leg
is kept, restated or retired (BR61e to BR61o); the files join P5's Files (BR61p). BR62 is decided in place: a log close is bounded by
its close's deadline, and BR60's closed state is set before that close waits for the log's mutex. L9, BR55, BR56, BR60, the
`minionTask` bullet, the `liveSession` bullet and the names table carry dated notes; the names table gains a row for
`minionRunner.admit`, which BR53 and BR54 cite. This pass's missing-case check over P5 as amended found two cases inside its own new
rows, each fixed in its row before this note: an abandoned minion's session, still held by its run at the root's close, is closed by
that run's `Ending`, not by the close (BR61a); and an append begun after a close began is refused without waiting for the log's mutex
(BR62, PLBR62c). No row is open, so the status line returns to `accepted`, dated 2026-12-22.)*

*(2026-12-23, amendment, P5 pass 5, a record pass before P5's code: P5 pass 4 stopped at its step 0 on three cases (the PLAN's
execution record). The owner ruled, quoted: **"Record pass lists them (Recommended)"** (P5's Files list: `subagent/tool.go` and the 58
files the wider scan names join it as read and unchanged, as BR10 and BR13 did for P2 and P3; *(2026-12-23, P5a pass 4: nine more join
it, 67 in all, on the owner's ruling **"List them, read and unchanged (Recommended)"**, in the PLAN's Files list)*), **"Generate it from v0.13.0
(Recommended)"** (E5's golden: made by `v0.13.0`'s own minion fixture in a scratch checkout at the tag, committed with its
provenance, and the six tests no row placed given their files) and **"Split into four sub-phases (Recommended)"** (P5 built as P5a to
P5d, each with its own rows, plants, Files, exit and commit). Each is a PLAN matter: no row's condition, outcome, test or plant changes,
E5's test still reads "a golden file" that `v0.13.0` wrote, and BR61p's outcome stands. The record stays `accepted`. A row this
record assigns to P5 is built in the sub-phase the PLAN's "The split into P5a to P5d" names.)*

*(2026-12-23, amendment, a record pass before P5b's code: P5b pass 1 stopped at its step 0 (the PLAN's "P5b, pass 1"). The owner
ruled, quoted: **"Move P5 rows onto P5a-P5d now (Recommended)"**, **"Record pass: row BR64 (Recommended)"** and **"Confirm (a); add the
export now (Recommended)"**. Four rows join, each decided by those words: BR64 (the eight kept `_0076` legs P5b's close contradicts,
each retired or restated; a probe over the whole module found no other), BR65 (the names table's P5 rows on their sub-phases, with
`Agent.linkFor`), BR66 (P5b builds `Agent.closingRoots` inside its close's steps; L26's legs stay P5c's) and BR67 (`Node.Signal`,
P5c). The names table carries a dated note. No other row's outcome changes, and the record stays `accepted`; ~~one names-table
placement, `askGate`'s, is open ("Open rows") and blocks no step of P5b~~ *(2026-12-23: the owner ruled it, quoted, **"Keep it
(Recommended)"**: `askGate` leaves the deletion row and stays, per G1; and BR64's window, quoted, **"Accept the window
(Recommended)"**: `close_deepest_first`'s order has no guard between P5b's commit and P5c's, whose E8 test restores it)*.)*

Supersedes [0076-MADR-minion-sub-agents-on-any-model-over-in-process-acp.md](0076-MADR-minion-sub-agents-on-any-model-over-in-process-acp.md)
and its PLAN, by the owner's ruling of 2026-12-17, "New pair superseding 0076 (Recommended)". 0076 stays as history: what it built in
P0 to P6b (`v0.13.0`) is the base this record changes, and every 0076 ruling is either carried here as a row by its 0076 label or
retired here with its reason.

*(2026-12-17: written `proposed`. Two rows are open, OQ1 and OQ2, each with three options at the end of the state table; every other row
is decided or out of scope.)*

*(2026-12-17, record pass 2: the owner's eleven rulings on this record's missing-case review are written in as rows MR1 to MR11 (the
section "The owner's rulings on the missing-case review"), with the rows they change; OQ1 is closed by MR3 (G2) and OQ2 by MR11 (S2).
The review's four wrong facts are corrected in place (H1 and the provider cooldown; N13, G2 and the 0086 text; the goose evidence under
"Spawn"; the PLAN's 0086 map), its Files gaps are in the PLAN, its plants that could not fail (PLT4a, PLA14, PLA7) are replaced, and its
follow-ups are rows (B31, CC4, L23, L24, L25) or named follow-ups. The PLAN's old P4 is split into P4 (the tree and its lookups) and P5
(closes, cancel, exit and reconcile); every later phase is renumbered one up. One row was left open, RS6 (MR10's sub-choice).)*

*(2026-12-17, record pass 2, follow-up: the owner ruled RS6, "Admit it; queue until the original ends (Recommended)", written in as
MR12 and RS6; `Next` gains the input `PredecessorEnded`. No row is open. The record stays `proposed` until the coordinator's delta
check.)*

*(2026-12-17, record pass 3, a record failure: a third pass over this pair is a failure of the record, not of a build. The owner was
told and ruled, **"Pass 3: apply all six as recommended (Recommended)"**, written in as MR13. The coordinator's delta check after pass 2
found six fixes, each applied here: (1) T4 and T5 let a context's end decide a cause by scheduling, since the SDK cancels the prompt
context before it calls `Agent.Cancel`; they now wait on the first of `Agent.Cancel`'s signal, the tree's `Tree.Closing` and
`inputEnded`, with a held leg and plant PLT4c, PLT5b. (2) PLT4a and PLT5 could not fail through B21's ranking; each `Tree.Stop`'s cause
is now asserted at the hook `onStop`. (3) `Agent.Close` could not reach a root under `session/close`; a closing-roots set,
`Agent.closingRoots`, is added (L26), and L5, L22 and the close's steps (3), (4) and (8) name it. (4) A replacement waiting for its
predecessor has its own state, `AwaitingPredecessor` (RS6). (5) The pool gains a held place that asks no slot (RS7; `subagent/pool.go`
in P1's and P13's Files). (6) P4's Files gain four files that read minion sessions through `Agent.sessions`. The follow-ups are taken:
RS6's cost names the parent's turn held at T1; the Confirmation's g4 list names P11 and P13; P3 and P4 agree on how long the old closes
stay; T1 states the dropped connection. The g10 line passes `--deleted-at 5cc4f77`, from go-shared's proposed Amendment R (its RD6). The
record stays `proposed` until the coordinator's delta check of these six.)*

*(2026-12-17, record pass 4, a record failure: a fourth pass over this pair is a failure of the record, not of a build. The owner was
told and ruled, **"One per-run stop signal, then fix all (Recommended)"**, written in as MR14. The delta check after pass 3 found that
three paths ended a turn's or a wait's context and reached none of pass 3's three signals: a client's `$/cancel_request` naming a
`session/prompt`, a depth-1 minion waiting on a depth-2 run after its root's cancel, and T6's halt; that `Agent.closingRoots` dropped a
root whose tree had not drained and could delete another close's entry; and that RS7's leg `held_counts_toward_queue` omitted its
precondition. Applied: (1) one stop signal per run, `subagent.StopSignal` (B32), which every stop path records its cause on and then
closes, and which every wait of a run or a turn reads as its only interrupt; the section "The stop signal" lists every path that ends a
turn's or a wait's context, and the row covering each (T14); pass 3's three signals are retired, their text kept under dated notes in T4,
T5, "Closes and app exit" and the `Agent.Cancel` bullet; (2) `Agent.closingRoots` keyed by the closing `*liveSession` and kept until the
root's tree drains (L26); (3) RS7's precondition. The delta check's follow-ups are taken: T5's `session_close_held` leg; RS6's wording of
a queued node's predecessor; T5 and T6 agree on the halt's order (T6 cancels no wait's context); P4's Files name `trackedRun`'s callers;
and go-shared's consumer items from its Amendment R, accepted 2026-12-17 *[record pass 5: wrong; it was `proposed` again after its own
record pass 3, AR15]* (AR13 items 3 and 5 to 7): a names row for the new `Tree`, P0
pinning go-shared P3d's commit, P0 step 3's plants passing `--repo self=` and naming the PLAN, Files blocks with a path entry for every
base name, and g10 checked against AR4 and C73. The record stays `proposed` until the coordinator's delta check of these.)*

*(2026-12-17, record pass 5, a record failure and the last record pass: a fifth pass over this pair is a failure of the record, not of a
build. The owner was told and ruled, **"Fix these, my check, then accept (Recommended)"**, written in as MR15: this pass applies the
delta check's six fixes after pass 4 and its follow-ups; the coordinator verifies each listed item, then accepts, with no further
reviewer delta check; a concurrency window finer than these rows is caught by the phases' red-first race tests and recorded as a dated
deviation (PLAN, "Rules for every phase"). Applied: (1) `claimTurn` calls `Tree.BeginTurn` only after its claim has succeeded under
`Agent.mu`, so a refused second prompt never touches the running turn's signal and calls no `EndTurn`; a `session/cancel` handled
between the claim and the signal is carried by `liveSession.cancelEarly` ("The prompt's request id and the turn's signal"; B32; T14;
the lock order). (2) `liveSession.turnReq` is cleared under `Agent.mu` at the turn's release; an `ObservedCancelReceived` that matches
no live turn does nothing; ids are compared by gobble's own canonical key, `requestKey` (T14). (3) The drain hook runs on a goroutine of
its own, started after `Tree.mu` is released, never on the SDK's reader, so no MCP server is closed on the reader (the `Tree` block;
"Goroutines"; the lock table; L13; L26; W3). (4) On every path a run ends, the panic in `Ending` and B30's `defer` included, its owner
stops each child with `CauseParentEnded` and joins or abandons it before it cancels its node's context (path 15; the machine's `Ending`
rows; B16; B30). (5) The watcher gets the connection through `SetAgentConnection`, which only stores it; it reads its `Done`; `Serve`
joins it before `Agent.Close`; only `Done` always closes before `ServeAgent` returns ("Goroutines"; the `Serve` bullet; T14). (6)
go-shared's Amendment R is `proposed` again after its own pass 3 (S2, S7, More Information). The follow-ups: path 4 has a test,
`second_prompt_refused`, and path 13 a plant of its own, PLB16b; a root published after the connection's end is shut down at once
(T14 `root_opened_after_input_end`); MR1 names `Agent.cancelTurn`; path 9 lists `errUnreadAnswers`. Both records stay `proposed`; the
coordinator verifies, then accepts.)*

**How evidence is cited.** gobble-cli is cited by path and symbol at `5cc4f77`: `acpserver/minionbg.go` `endRuns` is the function
`endRuns` in that file, `liveSession.appendMu` a field. A line number appears only beside a symbol, never alone, and is never
re-grounded. A reference repository is cited as name, commit, path and symbol. A web source is cited by URL and the date read.
Cites of what `5cc4f77` or the branch holds sit inside history regions, and names this record builds or deletes are listed in "Names
this record builds or deletes"; S7 defines both markers, which go-shared's checker reads (S2).

## Context and Problem Statement

<!-- symbols: at 5cc4f77 -->

The owner asked for sub-agents, "minions", that run on any configured model and work concurrently beside the main agent. 0076 designed
them as gobble sessions driven over an in-process ACP connection to the same `Agent` (0076 O5) and built P0 to P6b (`v0.13.0`). The owner
then asked for the pair to be regrounded and rewritten because of its deviations. This record is that rewrite.

### What is built, and what is reachable

* **Nothing is reachable by a user.** `acpserver/minion.go` `withMinionTool` offers the `minion` tool only when `Agent.offerMinions` is
  set, and only tests set it (`acpserver/export_test.go` `OfferMinions`, and three `_0076` test fixtures). gobble's CLI has no minion code
  beyond the settings plumbing (`internal/cli/settings.go` `subagentsOf`). Every finding to date comes from tests and reading, never from a
  workload.
* **The engine.** A minion is opened by `session/new` over a per-root link (`acpserver/minion.go` `minionLink`, `linkFor`, an
  `agentproc.InProcess` serving `acp.ServeAgent` over an internal `peer`), carrying `_meta.gobble.minion`
  (`acpserver/minionsession.go` `minionNewMeta`, `readMinion`), and published into the one `Agent.sessions` map
  (`acpserver/agent.go` `newSessionOn`). Its turn runs on the SDK's handler goroutine; `minionClient` (`acpserver/minionclient.go`) is
  the link's `acp.Client`, forwarding questions, files and terminals to the root's real client.
* **The close.** `session/close` (`acpserver/agent.go` `closeSessionOn`) and `Agent.Close` call `closeLinkBy`, `endRuns`
  (`acpserver/minionbg.go`) and `endTurns` (`acpserver/minion.go`) within one `closeWait` deadline (5 s, `acpserver/agent.go`
  `closeWait`); a run not ended by then is claimed by a CAS (`minionRun.claim`, `claimRun`) and its end written by the claimant.
* **P7 pass 1** (batches, depth 2, the tool-call cap, the budget, a reservation at each start's commit point) is saved on
  `wip/0076-p7-pass1` at `938fd19`, with 0076 Amendment 43 (R473 to R483, Q222 open). Its review (2026-12-17) found it NOT READY: five
  missing cases and four wrong facts.

### Diagnosis: why 0076 deviated

0076 recorded 43 MADR amendments, 20 dated deviations, 18 stopped passes and 8 labelled record failures over 16 started phases: 44 build
passes against a target of at most two per phase. Its rows grew from R287 to R483 during execution, about 13 new rows per completed phase;
P6 was planned with about 15 rows and built 63. Five structural causes produce almost all of it.

* **C1. A run's life has no owner and no state machine.** 21 of the 65 execution-time items (32%) and about 53 rows sit in close,
  teardown, cancel and expiry. A run's state is spread over nine structures under four locks: `Agent.sessions` and `Agent.links`
  (`Agent.mu`), `minionClient.runs`, the atomics `minionRun.claimed` and `marked` and `finishOnce`, `minionRun.mu`, the level `Pool`, the
  parent's `Inbox` ticket, the root's `leftTurns`, `Agent.deferred` and the per-turn `turnExpiry`. The end entries have three possible
  writers, the run's goroutine, an expiry claimant and a close claimant, arbitrated by a CAS (0076 R416). `acpserver/minionbg.go`
  `endRuns` waits with no bound (`<-r.done`) for a run whose own goroutine holds the claim. Deepest-first order across files is imposed by
  a sort in `endRuns`, not by structure. The P7 chain R421, R466, R469, R472, R475 to R483 is this cause repeating: each fix opened the
  next window.
* **C2. The open crosses an RPC into a shared map.** Root liveness is checked at `linkFor`, `readMinion` and the publish in
  `newSessionOn`, and `openMinion` reads the new session back from the map after its request: four reads of one map across an RPC, each a
  window against a concurrent close. Q222, R469, R472 and R475 to R483 are windows of this shape.
  The link brings the SDK's close ladder (`agentproc.InProcess`: `ErrTerminated`, `ErrKilled`, `ErrAbandoned`) into gobble's close timing
  (the A43 review's case 5), and a second, internal peer whose sessions every map reader must filter (`takeMinions`, `Agent.minionIDs`,
  `refuseMinion`).
* **C3. Background runs borrow the parent turn's context** (0076 R408; `minionRunner.startBackground`'s prompt context). `claimTurn`'s
  release cancels the turn context at every turn's end (`acpserver/agent.go` `claimTurn`), so turn cancel, turn expiry (`turnExpiry`) and
  session close are three overlapping teardown triggers for one run, each with its own claimant.
* **C4. The records pinned facts to lines and judged plants by exclusivity.** 356 evidence rows were `path:line`; the first real run of
  the claims gate failed 97 of them (76 moved, 14 gone). Plants on shared paths (`endTurns`, `freeSlot`, a run's context) failed several
  rows' tests, and the rule "every failure names its row" turned each overlap into a stop: class (c), tests and plants, is the leading
  primary class, 20 of 65 items.
* **C5. Files lists and rows written before any build feedback.** Ten primary items were "not buildable inside Files" (`tool/tool.go`,
  `update.go`, `agent.go`, `completion.go`, `export_test.go`, `mcp.go`, `minionsession.go`); re-grounds surfaced 17 to 29 cases at once and
  split phases; 162 rows for worktrees and the task engine (P7b to P7i) were written with no build; and nothing is reachable until P12.

Two lesser causes: a settings phase whose text-placement algorithm grew case by case (P4b, three record failures), and gates declared
before their tools existed (g10 from P1, first run at P7).

<!-- symbols: at 938fd19 -->

### Defects known at `5cc4f77` and on the branch

| Id | Defect | Where | Reach |
| :--- | :--- | :--- | :--- |
| D1 | Unlocked `liveMCP.waited` and `liveMCP.reported`, written by concurrent `turnTools(parent)` calls once P7 runs a batch's calls on separate goroutines; Go's fatal "concurrent map writes" | `acpserver/mcp.go` `liveMCP`, `mcpTools`, `reportSchemas`; `acpserver/minionsession.go` `minionTools`; branch `agent/agent.go` `runBatch` | dark |
| D2 | Q222: a foreground start's `done` is never closed on an open failure, so a close's snapshot waits for it until the deadline | `acpserver/minion.go` `minionRunner.Start` | dark |
| D3 | A reserved background open after its root left ends `failed` "minion: root closed" instead of `cancelled` or `interrupted` (60 of 60 runs) | branch `acpserver/minion.go` `linkFor`, `acpserver/minionbg.go` `runBackground` | dark |
| D4 | A late open after `endRuns`' deadline writes `gobble.minion_opened` after the claimed `interrupted` end, or a foreground spawn, roll-up and end after the depth-1 roll-up | 0076 Amendment 43 R475, the review's case 1 | design |
| D5 | When a batch's consumer stops, siblings keep running and `wg.Wait` holds the turn | branch `agent/agent.go` `runBatch` | dark |
| D6 | The tool-call cap's closing call strips every tool over a history holding tool calls | branch `agent/agent.go` `closeAtCap` | dark |
| D7 | `endRuns` waits unbounded for a run whose goroutine holds the claim | `acpserver/minionbg.go` `endRuns` | dark |
| D8 | `Agent.linkMu` is held across `agentproc.Start` and the in-process `initialize` | `acpserver/minion.go` `linkFor` | dark |
| D9 | Two closers on one link: no failure found, but R481's fixture cannot catch its plant | the review's case 2 | design |
| D10 | R466, R469, R472 at `5cc4f77`: the link deleted before `endRuns`; `linkFor` returns a closing root's link; a spawn in flight past `linkFor` | `acpserver/minion.go` `closeLinkBy`, `linkFor` | dark |

<!-- symbols: end -->

### The question

Keep the in-process ACP link and finish P7, add a run owner and a fence on top of the link, or run minions as in-process tasks that ACP
only projects? And, whichever engine: how to bound and own every run's life so that close, cancel, exit and crash have one outcome each.

## Decision Drivers

* The owner's requirement: the main agent chooses any configured model on any provider for a minion (0076 O2).
* The owner's reason for 0076 O5: "i want subagents to be able to perform turns concurrently aside from the parent agent".
* The owner's token priority: "fewer model tokens and provider requests wherever possible, never at the cost of speed or features".
* One owner per run and one outcome per (state, input): the C1 to C3 generator must be removed by structure, not by more rows.
* ACP's stable sub-sessions (acp-go-sdk2 `v1.38.0`, schema `1.35.0`) for a client that advertises `subagents`, and progress on the
  parent's call for every other client (0076 O12).
* gobble's own direction: core packages import no ACP, MCP or provider SDK (`internal/archtest`, rule 1); a session's file is its source
  of truth; tests drive an in-process `Agent` with scripted providers.
* Records that hold at HEAD: symbols, not lines (C4); Files lists derived from references, not written from memory (C5); a user-reachable
  build early, behind an opt-in (C5).
* Robustness on all three hosts the fleet tests on: this macOS machine, the Linux machine and the Windows laptop.

## Considered Options

* **E1. Keep the link as built and finish 0076 P7 pass 3.** Rule Q222, build R473 to R483 and the review's five cases.
* **E2. Keep the link; add a run owner, a fence and structured joins on top of it.**
* **E3. In-process tasks projected over ACP.** A minion is a gobble session run by a direct call to the same turn function the outer
  `session/prompt` uses, on one goroutine per run, owned by a per-root tree with a fence; the client sees it through ACP's stable
  sub-sessions or as progress on the parent's call.
* **E4. A child process per minion** (pi's example extension: `pi --mode json -p --no-session`).

## Decision Outcome

Chosen option: **"E3. In-process tasks projected over ACP"**, because it removes the shared-map RPC open (C2) and the borrowed turn context
(C3) by construction, lets one goroutine own each run (C1), matches what every working reference does (codex, goose, opencode, kilocode,
Claude Code all run children in-process), matches ACP's own model (the Agent creates a child and announces it on the parent's
connection; no spawn request exists), keeps 0076 O5's reason (a goroutine per run runs turns beside the parent) and is a net deletion.
The owner ruled it on 2026-12-17: "In-process tasks + ACP projection (Recommended)", reversing 0076 O5, "In-process ACP connection (your
lean)". 0076 itself recorded that concurrent turns do not depend on the engine: "running a minion's turn beside the parent's is what
background running (O7) and the pool (O10) give; either engine of the report supports it" (0076-MADR, the paragraph after the owner's rulings).

### The owner's rulings of 2026-12-17

Quoted with their labels. Each is a decided row of the state table (K1 to K11).

| Row | Question | Ruling, quoted | What it decides |
| :--- | :--- | :--- | :--- |
| K1 | the form of the rewrite | **"New pair superseding 0076 (Recommended)"** | this pair; 0076 `superseded`, kept as history |
| K2 | the uncommitted P7 pass 1 | **"Save to a branch, clean main (Recommended)"** | P7 pass 1 lives on `wip/0076-p7-pass1` at `938fd19`; `main` stays clean; the PLAN names what each phase may reuse |
| K3 | D1, the engine | **"In-process tasks + ACP projection (Recommended)"** | E3; reverses 0076 O5. O5's reason, turns beside the parent, is met by a goroutine per run |
| K4 | D2, workspaces and the task engine (0076 P7b to P7i) | **"Separate later record (Recommended)"** | worktrees, claims, artifact locks, merge-back, the task board and the report `schema` are out of scope here; a follow-up record (More Information) |
| K5 | D3, when users can reach minions | **"After limits, default off (Recommended)"** | from P6 the tool is offered behind `subagents.enabled`, whose default becomes `false`; P14 flips it to `true` |
| K6 | D4, a run still going at a close's deadline | **"Abandon; reconcile from the log (Recommended)"** | no claimant writes; the run is marked abandoned; logs it would write to are sealed; the parent's next live prompt reconciles it |
| K7 | D5, provider pressure | **"Shared cooldown; optional cap (Recommended)"** | a process-wide cooldown per provider on a server-directed wait; `subagents.providerConcurrency`, default 0 (none) |
| K8 | D6, order with 0086 | **"0086 after the new engine (Recommended)"** | 0086 builds after this PLAN's P5; until then the root's one-at-a-time gate, called directly |
| K9 | D7, settings keys for unbuilt features | **"Keep, mark 'not built', warn (Recommended)"** | `isolation`, `worktree.*`, `lockWaitMs`, `resources`, `tasks.*` stay parsed; the template says "not built"; a non-default value warns once |
| K10 | D8, resume, steering, restarts | **"Last feature phase of this pair (Recommended)"** | P13 |
| K11 | D9, spec mode's place | **"After definitions, before line CLI (Recommended)"** | P11, after P9 (definitions), before P12 (the line CLI) |

### The owner's rulings on the missing-case review, 2026-12-17

This record's own missing-case review (2026-12-17, read-only, at `5cc4f77` with pass 1 of this pair) found nine missing cases, four wrong
facts and two open questions. The owner ruled on each; the rulings are quoted with their labels and are the decided rows MR1 to MR11 of
the state table, each pointing at the rows that carry its outcome. MR12 is the owner's later ruling on RS6, the one sub-choice MR10
left open. MR13 is the owner's ruling on record pass 3, MR14 on record pass 4, and MR15 on record pass 5.

| Row | Question | Ruling, quoted | What it decides |
| :--- | :--- | :--- | :--- |
| MR1 | case 1: `session/close` and a connection's end cancel the prompt's context before gobble sees them | **"User cancel only via Agent.Cancel (Recommended)"** | a run takes the user-cancel cause (`CauseTurn`, `CauseUser`) only from `Agent.Cancel` and its body `Agent.cancelTurn`, which `session/cancel`, `_gobble/cancel_minion` and a client's `$/cancel_request` reach (record pass 5: pass 2 wrote "only from `Agent.Cancel`, which `session/cancel` alone reaches"; record pass 4 added `Agent.cancelTurn` and the two other requests); `CauseClose` and `CauseExit` come only from the shutdown path; T4 and T5 rewritten, each with a leg per trigger |
| MR2 | case 2: the exit budget of gobble's CLI | **"One exit deadline (Recommended)"** | one exit deadline, `exitWait`, shorter than the runner's grace; a close or a cancelled turn skips its own wait once the connection's input has ended (L21, L22) |
| MR3 | OQ1: a minion's permission request at a client with `subagents` | **"As it stands (Recommended)"** | under the minion's own session id, sent at once after the root's grant check, as 0076 Q4 and 0086 Q3 rule; no ruling changes (G2, N13) |
| MR4 | case 3: a new prompt while cancelled runs are still stopping | **"Ignore stopping runs (Recommended)"** | the new turn does not wait on `Stopping` nodes; their reports arrive later as background results (T13) |
| MR5 | case 4: the guard's hand-off | **"Commit the guard first (Recommended)"** | `Guard.Commit`, then the `go` statement; after `Commit`, `Drop` does nothing (A17) |
| MR6 | case 5: a panic in `Opening` or `Ending` | **"Write only what's missing (Recommended)"** | the owner records which entries it has written; the deferred cleanup writes only the missing ones (B30) |
| MR7 | case 6: what sets the cooldown | **"The in-provider retry event (Recommended)"** | a server-directed, rate-limited `llm.ProviderRetry` as it happens, and a final `llm.ErrRateLimited`; no change to `llm/provider`; `acpserver` imports no go-llmprovider-sdk package (H1, B24) |
| MR8 | case 7: spec mode while a minion waits on a question | **"Show requires_action (Recommended)"** | 0076 R86's `requires_action` carried into P11, with a test and a plant (F12) |
| MR9 | case 8: the symbol check at step 0 | **"History at 5cc4f77, new names later (Recommended)"** | history regions checked at their pinned commit; each new name checked only after the phase that builds it, by a marker the checker reads (S7) |
| MR10 | case 9: resuming a minion whose abandoned run is still going | **"Evaluate option 3 but include ensuring the original minion is fully stopped and cleaned up"** (the owner's words; option 3 was "Resume under a new id") | a resume of a run still stopping takes a new id carrying the old history, never runs beside the original, and the original is driven to its full stop and cleaned up (RS1 to RS5); how the resume call waits is MR12 (RS6) |
| MR11 | OQ2: where the evidence tools live | **"In go-shared, a mode of check_claims.py"** (not the recommended option) | the symbol check and the Files scan are modes of go-shared's `scripts/check_claims.py`, under go-shared's `docs/decisions/0004-MADR-house-the-plant-tool.md` (a new amendment there, a follow-up); P0 and P1 wait on it (S2) |
| MR12 | RS6: what a `resume` does while the original's `done` is open | **"Admit it; queue until the original ends (Recommended)"** | the resume is accepted at once and shows `Queued` until it has a pool slot and the original has fully ended, then starts; `Next` gains one input (RS6); at record pass 3 also one state, `AwaitingPredecessor`, and a held pool place (RS6, RS7) |
| MR13 | record pass 3: the delta check's six fixes after pass 2 | **"Pass 3: apply all six as recommended (Recommended)"** | T4 and T5 wait on the first of `Agent.Cancel`'s signal, `Tree.Closing` and `inputEnded`, with a held leg each; each `Tree.Stop`'s cause asserted at `onStop`; a closing-roots set (L26); `AwaitingPredecessor` (RS6); the pool's held place (RS7); P4's Files gain four files; *(record pass 4: its three-signal wait is retired by MR14)* |
| MR14 | record pass 4: the delta check after pass 3 (three paths with no signal; the closing-roots set; RS7's precondition) | **"One per-run stop signal, then fix all (Recommended)"**. Its option text: "Replace the three wait signals with one per-run 'stopped' channel that every stop path closes (Agent.Cancel, Tree.Stop, Shutdown, halt, input end, $/cancel_request), with the cause recorded on the run before it closes, so no new path can miss it. Plus the closing-roots fixes (keep undrained roots; delete only its own entry, never overwrite) and RS7's precondition. Then a delta check of these, then accept." | one `subagent.StopSignal` per run, the root's turn included, recorded then closed by every stop path and read by every wait as its only interrupt (B32, T14; T4, T5, T6, B12, B21 rewritten); `Agent.closingRoots` keyed by `*liveSession`, an undrained root kept until its drain (L26); RS7's precondition stated |
| MR15 | record pass 5, the last: the delta check after pass 4 (six fixes and its follow-ups) | **"Fix these, my check, then accept (Recommended)"**. Its option text: "One last pass on each: 0089 pass 5 (the 6 items plus follow-ups) and go-shared pass 4 (the 3 plant fixes). I verify each listed item myself, then accept both, with no further reviewer delta check. Anything finer is caught by the phases' red-first race tests (-race -count=50) and recorded as a dated deviation. Gets to building soonest." | the six fixes and the follow-ups (the pass-5 note at the head of this record lists each with its rows); no further record pass: a concurrency window a build finds below this record's stated invariants is caught by that phase's red-first race tests and recorded as a dated deviation, while a window that breaks a stated invariant or a decided row is still a stop (PLAN, "Rules for every phase") |

### 0076's rulings: carried and retired

Carried rulings keep their 0076 label and their 0076 rows; their tests keep 0076's names where built, and take `_0089` where this record
changes them. Retired rulings stop binding from this record on; their text stays in 0076 as history.

| Row | 0076 ruling, by label | Status here | Where |
| :--- | :--- | :--- | :--- |
| N1 | O1, the tool is `minion`; package `subagent`; settings `subagents.*` | carried | built |
| N2 | O2, O3, O4: any configured model when it fits; a short list and `minion_models`; call, definition, setting, parent | carried; resolution as built (0076 R2 to R13, R289 to R303) | P8 for the rest |
| N3 | O6, consecutive minion calls run in parallel | carried; built as two-phase starts (A11) | P6 |
| N4 | O7, background by default | carried | built |
| N5 | O8, definitions from `.gobble/agents`, `.agents/agents`, `.claude/agents` | carried (0076 R40 to R45) | P9 |
| N6 | O9, the parent's rules as a ceiling; questions forwarded | carried, with 0076 Amendment 36 (Q121, Q122): the mode is fixed at spawn | built; G rows |
| N7 | O10, "4 at once depth 2, 50 tool calls per minion, tuned for token conservation." with Q3 "4 per level" and B2 "Cap queued at 2× the running limit (Recommended)" | carried: 4 running and 4 waiting per level, depth 2, 50 tool calls per run; R33, R85, R140 | built (pools); P6 |
| N8 | O11, roll up into the parent when a minion ends | carried (R68, R225, R374 to R394) | built |
| N9 | O12, spec child sessions plus fallback | carried | fallback built; spec P11 |
| N10 | O13, the agent may delegate on its own, held by the limits | carried | P10 |
| N11 | Q1, "Delivered mid-turn; turn waits for the rest (Recommended)"; I11 "As ruled: wake per report" | carried (R83, R118, R144) | built |
| N12 | Q2, "Survive the turn, stop on cancel"; Q13 "Hold the error until minions finish"; A3 "Answer 'cancelled', keep the held outcome in metadata (Recommended)" | carried (R84, R98, R147, R418) | built; T rows |
| N13 | Q4, "In parallel where the client supports it" (0076's Q4 option 2: at once in spec mode, one at a time in fallback; R86, with the waiting minions `requires_action`); Q182 interim: the root's own questions share the gate | carried, and confirmed for spec mode by the owner on 2026-12-17, "As it stands (Recommended)" (MR3): it decides G2 and G8's spec half, as 0086 Q3 ("R86 stands", I16), BD12, M18 and Y18 already record; Q182 holds in fallback until 0086 P2 (K8) | built (fallback); P11 (spec: G2, F12) |
| N14 | Q5, "From its parent minion (Recommended)" | carried (R87) | P6 |
| N15 | Q7, "One pool (Recommended)" | carried (R89) | built |
| N16 | Q8, "Refuse more calls; allow one final reply (Recommended)"; I1 "Wait, then one closing call with their reports" | carried (R90, R141); "no tools offered" read as "no tool may be called": the closing call keeps the tools declared and sends tool choice `none` (H5) | P6 |
| N17 | Q9, "The minion tool call stays open (Recommended)"; Q10 "minion_models (Recommended)"; Q11 "Not gated (Recommended)" | carried (R91, R92, R93) | built; P8 |
| N18 | A1, A2, A5, A6, A7, A10: `session_message` both ways; history without state then idle; error in `_meta.gobble.error` and the spec's `error` (R287); an explicit list of forwarded updates; the stop-reason mapping; `resume` steers a running minion | carried (R145, R146, R149, R150, R151, R153) | P11, P13 |
| N19 | A4, "Refuse the seven named methods"; Q195's R431 | carried: the seven refused, every other request, `_gobble/*` included, served for a minion's id (L8) | P4 |
| N20 | A8, "Refuse new minions (Recommended)"; A11 price classes; A12 inspection; A13 stable prefixes; A14 "Inherit the session's grants"; A16 the skill section; A17, A18 "Build neither" | carried (R152, R154 to R159, R160, R164; R165, R166 out of scope) | P6, P8, P9, P10 |
| N21 | the accepted rows R124 to R136, R138, R139 (with R139's "let resume restart interrupted minions"); I7 "Read input while only waiting on minions" (R143); Q14 to Q22 (R99 to R123) | carried; R125 and R126 restated for the new engine (F2, A1) | P3 to P13 |
| N22 | R288, the plant tool is go-shared's; R467, 0087 P0 and P1 before the next minion phase | carried; R467 met (0087 P1 is in `5cc4f77`'s history) | P0 |

| Row | Retired 0076 ruling or row | Why |
| :--- | :--- | :--- |
| X1 | O5, "In-process ACP connection (your lean)"; R18, R19, R324 to R340 (the link, `_meta.gobble.minion` on `session/new`, the link's close) *(2026-12-21, BR22, "Delete them, citing X1 (Recommended)" and "Apply all 12 recommended (Recommended)": narrowed row by row. X1 retires R18; R19; R21's advertisement clause (BR15 replaces it); R328's wire-input checks (BR20 keeps them as a guard); R329; R330; R331's link and `Process` clauses (its liveness clauses are BR23's); R335 (a minion's close of its children over the link; BR21 keeps the helper's); R336's "a minion link is served" clause; R337's "the link's error is logged" clause; R338; R340; R369 and R148's "the link's own requests are served" clause. Every other row in R324 to R340 stays carried under M8 with its test. R19's outcome is now: an outer `_meta.gobble.minion` is an unknown member, ignored, and the session is ordinary, unmarked and listed)* | K3 reverses it |
| X2 | Q6, "One agent serves both sides (Recommended)", in its part that a second, internal peer serves minions (R88's peer half) | no second side exists; what R88 shares (the parent's models.dev document, limit marks, observations, discovery, provider caches) is true of any session of the one `Agent` and is carried |
| X3 | I2, "Keep minions hidden until P12 (Recommended)" (R142; 0076's P12) | K5 offers the tool, opt-in, from P6; whenever it is offered after P10, the `<coordinator>` section or its fallback is in the prompt (M3) |
| X4 | A9 (all four rulings), W "Yes, supersede for gobble's product (Recommended)", A15 "A structured `schema` argument", Q23 to Q27; rows R161 to R163, R167 to R285 | K4 moves them to the follow-up record; R229's task-board wording of the coordinator fallback goes with them, and R121's "One writer per file." stands (M3) |
| X5 | R137, R416, R417, R419's claim, R464's claim timer, R447's claimant `stopping` | K6: the run's own goroutine is the only writer; a run past a deadline is abandoned, never claimed |
| X6 | R365, Q111 (`deferMCP`, `leftTurns`) | the tree's drain hook closes a closed root's MCP servers (L13) |
| X7 | R466, R469, R472 and, on the branch, R473 to R483 and Q222 | K3: their windows do not exist without the link; L4, L11, W1 to W5 and DF2 decide what remains |
| X8 | R408 (a background run's context is its parent turn's) | runs derive from the root's tree context; only an outer cancel stops them (T4) |
| X9 | R33's and R85's note that a slot is given back at a claim or at R375's bound | a slot is held until its run's end entries are written (B20) |
| X10 | R96, R468, R470, R471 (g10, `check_claims.py` over a line-pinned evidence index) | this record keeps no line-pinned evidence index (S1); go-shared's plant tool stays (N22) |

### Architecture

#### Packages and types

* **`subagent`** (core; imports no ACP, MCP or provider SDK) keeps `Spec`, `Request`, `Job`, `Outcome`, `Run`, `Runner`, `Resolve`,
  `Pool`, `Place`, `Inbox`, the tool and `Report`. The old `subagent.Tree` (`pool.go`, two `Pool` levels) is renamed `Levels` in P1, so
  the new lifecycle `Tree` below takes the name, and is deleted in P4, when the wired tree holds the pools; `Runner` stays the seam for a later external-ACP or A2A runner (0076
  R81 keeps them out of scope). `Pool` gains a held place, a queue place that asks no slot until it is made ready (RS7): `Pool.AdmitHeld`
  takes one, `Place.Ready` makes it eligible, and `Pool.Admit` and `Pool.Release` skip held places when they grant a slot.

```go
package subagent

// State is where a run is. Only the run's own goroutine moves it (C1).
type State uint8

const (
    Admitted State = iota // a slot is held; the run goroutine is starting
    Queued                // waiting for its level's slot
    AwaitingPredecessor   // a replacement on a held place: the run it replaces has not ended; no slot is asked (RS6, RS7)
    Opening               // its session and file are being made
    Running               // its turn runs
    Ending                // its children joined, its end being written
    Ended                 // its end written or refused; done closed
)

// Cause is why a run was stopped. It is recorded on the run's StopSignal
// before the signal closes. The highest cause recorded before the run
// enters Ending decides its status; a cause after that is ignored (B21).
// CauseUser and CauseTurn, the user's causes, come only from Agent.Cancel
// and Agent.cancelTurn (session/cancel, _gobble/cancel_minion and a
// client's $/cancel_request); CauseClose and CauseExit only from Shutdown
// (MR1, MR14).
type Cause uint8

const (
    CauseNone        Cause = iota
    CauseParentEnded       // cancelled: its parent run is ending
    CauseHalt              // cancelled: its parent's turn stopped on its own error (T6)
    CauseUser              // cancelled: session/cancel naming the minion (Agent.Cancel)
    CauseTurn              // cancelled: session/cancel or $/cancel_request of its root's turn (Agent.Cancel, Agent.cancelTurn)
    CauseClose             // interrupted: the root's session/close (Shutdown)
    CauseExit              // interrupted: Agent.Close, or the connection's end (Shutdown; Agent.endConnection)
)

// Input is what moves a run; Next is the pure transition function. An
// input a state does not take is an error naming both, never a panic.
type Input uint8

const (
    SlotGranted      Input = iota // its level's pool gave it a slot; refused in AwaitingPredecessor
    PredecessorEnded              // AwaitingPredecessor only: the run it replaces has ended, its done closed (RS6)
    GoroutineRuns                 // Admitted: its goroutine reached Opening's check
    Opened                        // its session and file are made
    OpenFailed
    Cancelled                     // its StopSignal closed; the cause is on the signal (MR14)
    TurnReturned
    Panicked
    ChildrenJoined                // or the tree's abandon channel closed
    EndWritten                    // its end entries written or refused
)

func Next(s State, in Input) (State, error)

// Spend is cost in US dollars, with the count of runs on unpriced models,
// whose cost is unknown and never counted as zero (0076 R152).
type Spend struct {
    Cost     float64
    Unpriced int
}

// Admission is what Admit needs: the parent's id ("" for the root), the
// new run's id and its depth (1 or 2). Predecessor, when set, is the id of
// the run a replacement waits for (RS6): the node is admitted
// AwaitingPredecessor on a held place (Pool.AdmitHeld, RS7).
type Admission struct {
    Parent, ID  string
    Depth       int
    Predecessor string
}

// StopSignal is one run's stop: a channel closed once and the cause
// recorded before it closes (MR14, B32). Its fields are guarded by its own
// mu, a leaf lock: nothing is taken and no I/O is done while it is held,
// and it may be taken under Tree.mu. A minion's node has one for its run;
// the root has one per turn, which BeginTurn makes.
type StopSignal struct {
    mu      sync.Mutex
    cause   Cause
    frozen  bool          // set by the owner at Ending's entry: no later cause is recorded (B21)
    stopped chan struct{} // closed by the first Close
}

// Close records c by B21's ranking unless the signal is frozen, then
// closes the channel if it is open: the first close wins for the channel,
// the ranking for the cause. It reports whether this call closed it.
func (s *StopSignal) Close(c Cause) bool
func (s *StopSignal) Stopped() <-chan struct{}
func (s *StopSignal) Cause() Cause
func (s *StopSignal) Freeze()

// Node is one run in a root's tree. Its fields are guarded by Tree.mu,
// but for stop, whose fields its own lock guards.
type Node struct {
    ID, Parent  string // Parent "" is the root session
    Predecessor string // the run a replacement waits for (RS6); "" for none; kept after the move to Queued
    Depth       int
    State       State
    Stopping   bool // marked: admits no child (Stop, Shutdown)
    Abandoned  bool // a closer's deadline passed before done
    Children   []*Node
    stop       *StopSignal // the run's one stop signal and its cause (MR14); was the field Cause until record pass 4
    done       chan struct{} // closed once, by the owner or by Guard.Drop
    cancel     context.CancelCauseFunc
    place      *Place
    spent      Spend   // running cost so far, for the budget (H9)
    written    Written // the entries its owner has written (B30)
}

// Written is the set of a run's entries its owner has written: opened,
// roll-up, end, report. The deferred cleanup writes only those missing
// (MR6).
type Written uint8

// Tree is one root session's runs: the fence, the pools per level, the
// index, the budget's spend and the drain hook.
type Tree struct {
    mu       sync.Mutex
    closing  bool
    root     *Node           // the root session: depth 0, never in Next's machine; its stop is
                             // the current turn's (BeginTurn), nil between turns
    ctx      context.Context // the root session's lifetime; cancelled only by the first
                             // Shutdown, after it has closed every signal (MR14)
    pools    [2]*Pool        // level 1 and level 2 (0076 R85)
    nodes    map[string]*Node
    rolled   Spend           // ended runs' roll-ups, read from the root's file at open
                             // (2026-12-21, BR4: and each run Tree.End ends in this
                             // session, its spend added under mu)
    budget   float64         // subagents.budget; 0 is off
    abandon  chan struct{}   // closed when a closer's deadline passes
    drained  func()          // run once, on a goroutine of its own that Tree starts after it has
                             // released mu: when the last owner ends once closing, or when the
                             // first Shutdown finds no node live (L26). Never called under mu
                             // and never on its starter's goroutine, which may be the SDK's
                             // reader (record pass 5, MR15)
    hooks    *Hooks          // nil outside tests: named pause points, and onStop, which
                             // records each signal Stop and Shutdown close, with its cause (T4, T5, T14)
}
// Record pass 4: pass 3's field shut and method Closing are retired; the
// first Shutdown closes every signal instead (MR14).

// Admit is a spawn's admission under the fence (A rows). On success the
// caller holds a Guard: Commit hands the node to its run goroutine and is
// called before the go statement that starts it; Drop releases the place,
// removes the node and closes its done, and does nothing once Commit has
// run (A17, MR5).
func (t *Tree) Admit(a Admission) (*Guard, error)
func (g *Guard) Commit() *Node
func (g *Guard) Drop()

// Stop, under Tree.mu, marks a node and its subtree Stopping, closes the
// node's signal and each descendant's with c (StopSignal.Close: record,
// then close), and only then cancels the node, whose descendants' contexts
// derive from its own. Stop of the root's id closes the current turn's
// signal and every node's, and marks no root (B32, T14).
func (t *Tree) Stop(id string, c Cause)

// Shutdown, under Tree.mu, sets closing, closes the root's current turn
// signal and every node's with c, marks every node, then cancels each and
// the tree's ctx, and returns the snapshot to wait on. A second call
// records its cause on each signal by B21's ranking and returns the same
// snapshot.
func (t *Tree) Shutdown(c Cause) []*Node

// BeginTurn makes the root's signal for a new turn; on a closing tree it
// returns a signal already closed with the shutdown's cause. EndTurn
// clears it when it is still the current one. claimTurn calls BeginTurn
// only after its claim has succeeded under Agent.mu, and EndTurn only
// from that claim's release, so a refused prompt calls neither (record
// pass 5, MR15).
func (t *Tree) BeginTurn() *StopSignal
func (t *Tree) EndTurn(s *StopSignal)

// Wait waits for the snapshot until the deadline; the nodes not done are
// marked Abandoned, abandon is closed once (two closers may both reach a
// deadline, L5), and they are returned.
func (t *Tree) Wait(nodes []*Node, deadline <-chan struct{}) (abandoned []*Node)

// In pool.go (RS7). AdmitHeld takes a held place: a place in the queue,
// counted against its n as any waiter (0076 R140), that asks no slot. Admit
// grants a free slot when no eligible waiter is queued, and Release hands
// a slot to the first eligible waiter, so neither grants one to a held
// place. Ready makes the place eligible where it stands in the queue, and
// grants it a free slot at once when no eligible waiter is ahead of it.
func (p *Pool) AdmitHeld() (*Place, error)
func (pl *Place) Ready()
```

* **`tool`** keeps `Progress` (with `Queued`, `tool/tool.go` `Progress`) and gains one optional interface. The branch's `Concurrent` is not
  taken.

```go
// Starter is a tool whose call starts work on the loop goroutine, in call
// order, and is waited for afterwards; consecutive Starter calls of one
// reply are waited for together (0076 O6). When the batch's consumer
// stops (T6), the loop calls each started call's halt, then joins the
// waits; it cancels no wait's context (record pass 4, MR14). A minion's
// halt is Tree.Stop(run, CauseHalt) for a foreground run, and nothing for
// a background one.
type Starter interface {
    Start(ctx context.Context, call Call, env Env) (wait func(context.Context) (Result, error), halt func(), err error)
}
```

* **`agent`** keeps `Background` (`agent/agent.go` `Background`) and gains `Config.MaxToolCalls` and the closing call (the branch's,
  changed by H5), and batches of `Starter` calls in `turn.runTools`. Every other tool still runs one after another (0087 R51's premise
  holds).
* **`llm`** gains `Request.ToolChoice` (`none` for the closing call), mapped in `llm/provider/provider.go` to go-llmprovider-sdk's
  `llmprovider.ToolChoiceNone` (`llmprovider/contract.go` `ToolChoice`, `v1.35.2`).
* **`acpserver`**:
  * `clientConn`, an interface of exactly the client methods the turn calls: `SessionUpdate`, `RequestPermission`, `ReadTextFile`,
    `WriteTextFile`, `CreateTerminal`, `TerminalOutput`, `WaitForTerminalExit`, `KillTerminal`, `ReleaseTerminal`, `CreateElicitation`,
    `CompleteElicitation`, `NotifyExtension` and `Negotiated` (the set `acpserver` calls on a connection at `5cc4f77`, by a search of its
    non-test files). `*acp.AgentSideConnection` satisfies it; so does `minionConn`. `peer.conn` takes the interface, so `Agent.connOf`
    serves a minion as it serves a root. *(2026-12-21, BR15, the owner's "option 1": each minion keeps its own peer, whose `conn` is
    its `minionConn` and whose `client` holds the root's `Fs` and `Terminal`, read at open, and `minionConn.Negotiated()` returns the
    root's request plus `initializeOn`'s answer; so the capability checks inside `runTurn` read the minion's own peer by design, its
    file and terminal access works as at `15865bc`, and it is offered no notices, as M8 keeps them.)*
  * `runTurn(ctx, s, prompt, cc)`: the body of `promptOn` after the session lookup and `claimTurn` (its trust, voice, command and title
    steps skipped for a minion, as 0076 R366 already skips commands). A minion's run goroutine claims its own session's turn with
    `claimTurn` before `runTurn` and releases it at its end, so every check of a running turn sees a minion's as it sees a root's (B31).
    *(2026-12-21, BR17, "Turn on a short goroutine (Recommended)" and "Apply all 12 recommended (Recommended)": in P3 one entry point,
    `Agent.claimMinionTurn` in `acpserver/miniontask.go`, checks under `Agent.mu` that the minion is still live and the run's context
    has not ended, then claims, on the caller's goroutine; `runTurn` runs on a short-lived turn goroutine for a foreground run (the run
    waits for its return, or for its cancel plus `closeWait`, R375's bound, and past it ends while the turn runs on, R465) and inline
    for a background run; the claim is released when `runTurn` returns, never at the run's end or at the bound. BR25: the one check of
    a running turn is `liveSession.cancel`, which refuses a second prompt and through which `Agent.Cancel` reaches the turn.)*
  * `Agent.Cancel` and its body `Agent.cancelTurn` are the only source of the user's cancel causes (MR1, MR14). Under `Agent.mu` it finds
    the session (a root in `Agent.sessions`, a minion through `Agent.sessionFor`) and its root's tree; for a root whose turn is claimed
    and not yet begun (`liveSession.cancel` set, `liveSession.turnBegun` not, record pass 5) it also sets `liveSession.cancelEarly`; and it
    releases `Agent.mu`; then, for
    a root's id, `Tree.Stop(root, CauseTurn)`, which closes the root's current turn signal and every run's of that tree, and for a minion's
    id, `Tree.Stop(id, CauseUser)`, which closes that run's signal and its subtree's only; then it cancels the turn (`liveSession.cancel`,
    as at `5cc4f77`). `session/close`, the connection's end and `Agent.Close` reach runs only through `Tree.Shutdown`. Every wait of a run
    or a turn reads the waiting run's own signal as its only interrupt, and its recorded cause decides what the wait does; a context's
    end decides nothing (T4, T5, T14; record pass 4). *(Retired at record pass 4: pass 3's `liveSession.userCancel`, a channel
    `claimTurn` made for each turn and `Agent.Cancel` closed, and the rule that a turn or a foreground wait waited for the first of
    `userCancel`, `Tree.Closing` and `inputEnded`. The delta check after pass 3 found three paths that reached none of them.)*
  * **The prompt's request id and the turn's signal** (record pass 5, MR15, rewritten; T14). `claimTurn` works in two sections of
    `Agent.mu` with `Tree.BeginTurn` between them, since `Tree.mu` and `Agent.mu` are never nested. (a) Under `Agent.mu` it makes the
    claim as at `5cc4f77` (`acpserver/agent.go` `claimTurn`: refused "a prompt is already running" while `liveSession.cancel` is set).
    A refused prompt stops there: it has called no `Tree` method and has no release, so the running turn's signal is untouched and no
    `EndTurn` runs for it. (b) With `Agent.mu` released, a root's claim calls `Tree.BeginTurn`. (c) Under `Agent.mu` again it sets
    `liveSession.turnBegun`, records the prompt request's id (`acp.RequestIDFromContext`, as `acpserver/authsignin.go` already does) as
    `liveSession.turnReq`, reads the context's cause, and reads and clears `liveSession.cancelEarly`. When the cause is
    `context.Canceled` (a `$/cancel_request` the observer saw before the id was recorded, so it matched no live turn) or `cancelEarly`
    was set (a `session/cancel` whose `Tree.Stop` may have run before `BeginTurn`), `claimTurn` calls `Agent.cancelTurn(CauseTurn)`
    itself once `Agent.mu` is released; a stop of a signal already closed changes nothing (B32). The release clears `cancel`, `idle`,
    `turnBegun`, `turnReq` and `cancelEarly` in one section of `Agent.mu`, then calls `Tree.EndTurn` with its own turn's signal.
    `Serve` passes the connection an observer (`acp.WithObserver`, `Agent.observe`). On an `ObservedCancelReceived` it finds, under
    `Agent.mu`, the live turn whose `turnReq` has the cancel's id's key, and calls `Agent.cancelTurn(CauseTurn)` for that session once
    `Agent.mu` is released; a cancel that matches no live turn (one after its prompt's release, one naming another request, one whose id
    has no key) does nothing. **`requestKey`** is gobble's canonical form of a JSON-RPC id, because the SDK's (acp-go-sdk2 `v1.38.0`
    `connection.go` `canonicalJSONRPCIDKey`, by which `handleCancelRequest` finds the request it cancels) is unexported, and
    `RequestIDFromContext` gives the id "as the peer sent it" (`middleware.go`): a JSON string is keyed by its decoded value, so `"a"` and
    `"a"` are one key; a JSON number by its exact decimal value (sign, significant digits, power of ten), so `7`, `7.0` and `70e-1`
    are one key; a number never equals a string; `null`, or an id that is not one JSON string or number, has no key. Both the recorded id
    and the cancel's are keyed before they are compared. *(Record pass 4, kept as written: "`claimTurn` takes the prompt request's id …
    and records it on the turn (`liveSession.turnReq`) under `Agent.mu`, after `Tree.BeginTurn` has made the turn's signal", with
    `BeginTurn` called before the claim, so a refused second prompt replaced the running turn's signal and its `EndTurn` cleared it;
    `turnReq` was never cleared and ids were compared as sent. The delta check after pass 4, items 1 and 2.)*
  * `Serve` (`acpserver/serve.go`) tells the `Agent` when the connection ends, by any of three acts, each calling `Agent.endConnection`
    once: its input wrapper at the input's end of file or read error, before the SDK reads that end; and one watcher goroutine at the
    first of `Serve`'s context's end and the connection's `Done`. `Agent.endConnection` closes `inputEnded` once and calls
    `Tree.Shutdown(CauseExit)` on the tree of every root in `Agent.sessions` and `Agent.closingRoots`, so every signal is closed before
    the SDK ends a handler's context or as it does. `inputEnded` is now only the bound of a drain: every drain under way (a close's wait, a
    cancelled turn's wait for its runs) skips the rest of its deadline (MR2, L22). **Record pass 5 (MR15).** `acp.ServeAgent` builds
    its connection inside and returns none (acp-go-sdk2 `v1.38.0` `serve.go` `ServeAgent`); the one hand-off is `SetAgentConnection`,
    which the SDK's constructor calls before reading starts and which "must only store the connection" (`connection.go`
    `AgentConnAware`). So `Agent.SetAgentConnection` stores it, on the outer peer as at `5cc4f77` (`acpserver/agent.go`
    `Agent.SetAgentConnection`) and as `Agent.outerConn`, and does nothing else. `Serve` starts the watcher before it calls `ServeAgent`;
    the watcher waits for the first of `Serve`'s context's end, `Serve`'s own `served` channel (closed once `ServeAgent` returns) and
    `Serve`'s `bound` channel, which the input wrapper closes at its first `Read`, a call the SDK makes only after the constructor has
    stored the connection. After `bound` it reads `Agent.outerConn` under `Agent.mu` and waits for the first of the context's end, the
    connection's `Done` (`AgentSideConnection.Done`) and `served`. On whichever wakes it, it calls `Agent.endConnection` and returns.
    `Serve` waits for the watcher to return before it calls `Agent.Close`. Of these, only `Done` always closes before `ServeAgent`
    returns: `ServeAgent` returns after `Done` or after shutting the connection down at its context's end, and `Serve`'s context need
    never end; `served` bounds the join if the watcher has not woken by then. `Agent.endConnection` closes `inputEnded` and copies the
    roots of both maps in one section of `Agent.mu`, then shuts each tree. A root that a `session/new` or `session/load` publishes into
    `Agent.sessions` after that section (a request received before the input's end and handled after it) is shut down at once: the
    publish, under `Agent.mu`, reads whether `inputEnded` is closed, and when it is, its handler calls `Tree.Shutdown(CauseExit)` on the
    new root's tree once `Agent.mu` is released, so its turns begin with a closed signal and it admits no run (T14
    `root_opened_after_input_end`). Before this pass such a root was not shut down until `Agent.Close`.
  * `minionConn` (from `minionclient.go`): a minion's client view. Fallback: updates fold into the parent call's progress and the report's
    text; questions go under the root's id titled with the `[agent]` prefix (0076 R48) and carry `_meta.gobble.minion`, through the root's gate; files and
    terminals under the root's id, terminal ownership swept. Spec (P11): the same traffic under the minion's id after its announcement.
    *(2026-12-21, BR24: `NotifyExtension` drops a minion's extension notification and returns nil, and `CreateElicitation` and
    `CompleteElicitation` answer as the link's client side, `acp.ClientRefusals`, did: -32601, and nil for the notification. BR20: the
    direct open's start frames go through it and are dropped there.)*
  * `minionTask` (replaces `minionRunner`, `minionRun`, `minionLink`, `minionClient`'s tracking): implements `subagent.Runner` over the
    tree; owns the run goroutine. *(2026-12-21, BR14: in P3, before the tree is wired, it also holds the run's written set, with
    unexported typed constants in `acpserver`; P4 moves the set onto `Node.written`.)* *(2026-12-22, P5 pass 3, BR61a and BR61c: P3
    built `minionTask` as one run's owner and kept `minionRunner` and `minionRun`; in P5 `minionTask` also takes `minionRunner`'s place
    as the `subagent.Runner` of one parent, as this bullet says (BR61c), while `minionRun` stays (BR57); `minionLink`'s members move
    onto the root (BR61a).)*
  * `liveSession` gains `runs *subagent.Tree` (a root's; its minions point at their root's) and `sealed bool` under `appendMu`. The
    existing `liveSession.tree` is the entry tree (`session.Tree`) and keeps its name. From P4, minion sessions are not in
    `Agent.sessions`: the tree owns them, `session/list` never sees them, and a request naming one is found through the roots' trees by
    one lookup, `Agent.sessionFor`, which replaces the direct `Agent.sessions` reads in `acpserver/agent.go` (`Cancel`,
    `setConfigOptionOn`), `acpserver/extensions.go` `extSession`, `acpserver/modes.go` `setModeOn`, `acpserver/minionroll.go` `reconcileMinions` and
    `acpserver/minionusage.go` `minionEntries` (L8, L9). The same lookup guards ids: `newSessionOn` and `open` refuse an id that a
    root's tree holds, a queued or admitted node's included (L25). P3 keeps them in the map, with `Agent.minionIDs`, so the transport
    changes alone. *(2026-12-22, P5 pass 3, BR61a and BR62: from P5 every root's `runs` is made with the root at its open, and a root
    also holds `liveSession.minions` (BR55) and its one `minionConn`, `liveSession.minionConn` (BR61a); `sealed` is read by an append
    under `appendMu` and set without waiting for it, which a stuck append holds (BR60, BR62).)*
  * `providerGate` (H1, H2): a process-wide cooldown and optional in-flight cap per provider id. It reads only `llm` types
    (`llm.ProviderRetry`, `llm.APIError`, `llm.ErrRateLimited`): `internal/archtest/check.go` `checkRule4` refuses any
    go-llmprovider-sdk import outside `llm/provider` (MR7).
* **`acpext` `v0.7.0`** is kept with no new tag for the engine (`MinionMeta`, `MinionTotals`, `HeldOutcome`, `MinionError`,
  `TurnWaiting`, `CancelMinion`).

#### Goroutines

* **One per minion: its run goroutine.** It waits for its slot, opens the minion's session, calls `runTurn` (which ranges over
  `agent.Run` on the same goroutine), joins its children and writes its end. Its top-level `defer` recovers a panic into `failed`, writes
  the entries its owner has not yet written, and only those (B30), and closes `done` (B14, DF2). On every path the run ends, its
  `Ending` and that `defer` alike, the order is: `Tree.Stop(child, CauseParentEnded)` on each live child, then the join of each child's
  `done` or the tree's `abandon` (B16), then the missing entries (so a child's end in this run's file precedes this run's roll-up, E8),
  then its node's context cancelled (`Node.cancel`), then `done` closed (record pass 5, MR15; path 15 of "The stop signal").
* **One waiter per foreground call of a batch**, blocked only on its node's `done` or its call's context, joined before the batch
  returns. A single foreground call is waited for on the loop goroutine itself.
* **One per connection, in `Serve`: the connection's watcher** (record pass 4, MR14; record pass 5, MR15). It holds the connection
  `Agent.SetAgentConnection` stored, reads its `Done`, and on the first of `Serve`'s context's end, `Done` and `Serve`'s `served`
  channel calls `Agent.endConnection` and returns; `Serve` waits for it before `Agent.Close`, so it never outlives `Serve` (the `Serve`
  bullet above). *(Record pass 4 said "both always happen", of the context's end and `Done`; only `Done` always closes before
  `ServeAgent` returns, and `Serve` did not wait for the watcher. The delta check after pass 4, item 5.)*
* **One per drained tree: the drain hook** (record pass 5, MR15). `Tree` starts it with a `go` statement after it has released
  `Tree.mu`, when the last owner ends once closing or when the first `Shutdown` finds no node live. It takes `Agent.mu` for L26's
  compare-and-delete and closes the root's MCP servers through the per-root once-guard (L24); it waits for nothing else and returns. So
  neither `Tree.mu` nor the caller's goroutine, which for an `endConnection` may be the SDK's reader, is held while MCP servers close.
  An `Agent.Close` that reaches the same root either closes them itself or, through the once-guard, waits for the drain hook's close to
  finish; a drain hook that starts after `Agent.Close`'s swap finds no entry of its own and the guard spent, and returns.
* **None other.** No SDK handler goroutine, no client reader, no question watcher (a permission call blocks the minion's own goroutine
  on its context), no `time.AfterFunc` expiry, no `deferMCP` waiter, and no `context.AfterFunc` on a turn's context: `Agent.Cancel`
  stops a cancelled turn's runs on its own goroutine (T4), the input wrapper calls `Agent.endConnection` from the SDK's reader, and the
  observer calls `Agent.cancelTurn` on the reader, which the SDK allows because neither blocks: each takes only `Agent.mu`, `Tree.mu`
  and the signals' leaf locks, none held across I/O, and neither runs the drain hook, which a `Shutdown` it calls only starts (record
  pass 5) (acp-go-sdk2 `v1.38.0` `observer.go` `WithObserver`: "fn must be safe for concurrent use and must not block").

#### Locks and lock order

| Lock | Guards | Held across I/O? |
| :--- | :--- | :--- |
| `Tree.mu` | the fence, nodes, states, marks, the root's current turn signal, the budget's spend | never: no append, no client call, no `Agent.mu` inside it; the drain hook is never called under it, only started after it is released (record pass 5, MR15) |
| `StopSignal.mu` (record pass 4, MR14) | one signal's cause, its frozen mark and its channel's close | never; a leaf: nothing is taken inside it; taken under `Tree.mu` by `Stop` and `Shutdown`, alone by the owner's `Freeze` and by readers |
| `Pool.mu` | slots and queue | never |
| `Agent.mu` | `sessions`, `closingRoots` (L26, keyed by `*liveSession` from record pass 4), `closed`, `abandoned` (L14), `liveSession` fields as today and `turnReq` (MR14; pass 3's `userCancel` is retired), `turnBegun` and `cancelEarly`, and `outerConn` (record pass 5, MR15) | never |
| `liveSession.appendMu` | one append to a session's log; `sealed` | yes, the file write, by design |
| `updates.mu` | one send on a turn's updates | yes, `conn.SessionUpdate` (as today) |
| `Inbox.mu`, `providerGate.mu` | tickets and reports; cooldowns and counts | never |

Order: `Tree.mu` before `Pool.mu` and before `StopSignal.mu`; `Tree.mu` and `Agent.mu` are never nested in either order (a lookup copies
the roots' trees under `Agent.mu`, releases it, then takes each `Tree.mu`; `Agent.cancelTurn`, `Agent.endConnection` and `claimTurn` do
the same, `claimTurn` calling `Tree.BeginTurn` between its two sections of `Agent.mu`, after the claim has succeeded (record pass 5,
MR15; pass 4 had it "before it takes `Agent.mu`"); the drain hook takes `Agent.mu` on its own goroutine, never under `Tree.mu`); a session's `updates.mu` before its parent's, never the reverse (a minion's fallback
progress is sent through its parent's `updates`); `appendMu` is never held while taking `updates.mu`. `Agent.linkMu`, `minionClient.mu`,
`turnExpiry.mu`, the claim atomics and `askGate`'s pipe hop are gone.

#### The run state machine

| From | Input | To | Effect |
| :--- | :--- | :--- | :--- |
| (Phase A) | admitted, slot free | Admitted | node registered; spawn entry; goroutine started |
| (Phase A) | admitted, slot taken | Queued | node registered; spawn entry; progress `Queued` |
| (Phase A) | admitted as a replacement whose original's `done` is open (RS6) | AwaitingPredecessor | node registered with its predecessor; spawn entry with `resumedFrom`; a held place (`Pool.AdmitHeld`), which asks no slot (RS7); progress `Queued`, "waiting for <old id> to stop" |
| AwaitingPredecessor | `PredecessorEnded` (the original's `done` closed) | Queued | `Place.Ready`: the place becomes eligible where it stands; a free slot is granted at once when no eligible waiter is ahead (RS6, RS7) *(2026-12-21, BR8: `Tree.Move` calls it, under `Tree.mu`, as it makes the move)* |
| AwaitingPredecessor | slot granted | refused | an error naming both; the pool never grants a held place a slot (RS7), so this cell holds by structure and by `Next` |
| AwaitingPredecessor | cancelled | Ending | no session, no file; end by cause; the held place given back (`Place.Abandon`) *(2026-12-21, BR8: by `Tree.Move`, as it makes the move; `Tree.End`'s removal then gives nothing back again)* |
| Queued | `PredecessorEnded` | refused | an error naming both: a node reaches `Queued` from `AwaitingPredecessor` only once its predecessor has ended, so a second `PredecessorEnded` is a defect. `Node.Predecessor` stays set after the move, as the record of the run it replaces *(record pass 4: pass 3 said "a queued node has no predecessor", which the field contradicts)* |
| Queued | slot granted (`SlotGranted`) | Opening | |
| Queued | cancelled | Ending | no session, no file; end by cause *(2026-12-21, BR8: no place effect at the move; the place is given back once, by the slot's wait that ended on the cancel or else by `Tree.End`'s removal, never by both)* |
| Admitted | goroutine runs | Opening | |
| Admitted | cancelled | Ending | no session, no file; end by cause (B28) |
| Opening | opened | Running | spec: announce before any child traffic; background: `gobble.minion_opened` |
| Opening | open failed | Ending | `failed` with the error |
| Opening | cancelled | Ending | a half-made file closed; end by cause |
| Opening | panic | Ending | `failed` "internal error"; stack logged; the deferred cleanup writes only the entries not yet written (B30) |
| Running | turn returned | Ending | status from the stop reason (`settle`) or the cause |
| Running | cancelled | Ending | *(2026-12-21, BR3: the cell B12 decides, missing from this table until then)* the stop cancels the run's context after its signal closes; the turn returns cancelled; the status is read from the signal's cause (B12, B13) |
| Running | panic | Ending | `failed` "internal error"; stack logged |
| Ending | children joined or abandon closed | Ending | roll-up, end, report, held call, own log closed; each entry marked in `written` as it lands |
| Ending | panic | Ended | the deferred cleanup stops each live child with `CauseParentEnded` and joins it or the `abandon` channel (B16), writes only the entries `written` lacks, cancels its node's context, closes `done` (B30; the order from record pass 5, MR15) *(2026-12-21, BR5: made by `Tree.End` only; `Tree.Move` refuses it)* |
| Ending | written or refused | Ended | slot released; node removed; its node's context cancelled, after its children's join (record pass 5); `done` closed; drain hook started if last *(2026-12-21: made by `Tree.End` only, which `Tree.Move` refuses (BR5); the slot released only if no earlier step gave the place back (BR8); the run's spend added to `rolled` (BR4))* |

"Cancelled" in every row means the run's stop signal closed (MR14); its goroutine sees it at its next check, or through its context,
which the stop cancels after the close, and reads the cause from the signal. Statuses by cause: `CauseUser`, `CauseTurn`, `CauseHalt`, `CauseParentEnded` give `cancelled`; `CauseClose`, `CauseExit` give `interrupted`. With no
cause: `end_turn` `completed`; `max_tokens` `completed` with the cut line; the tool-call cap or `MaxCalls` `limited`; a refusal `failed`
"The model refused to continue."; an error `failed` with gobble's error text (0076 R151).

*(2026-12-21, BR5 to BR8, the owner's rulings on the review of P1 pass 2.) The table has 7 states and 10 inputs, 70 pairs: the 16
moves above and the two refusals named in it; every pair it does not list is refused with an error naming both (BR7). `Tree.Move` is the
owner's step for every move whose target is not `Ended`, and carries out the place effect its row names (BR8); a move into `Ended` it
refuses, with an error that points to `Tree.End`, and the node is untouched (BR5). `Tree.End` makes the two moves into `Ended`; from
`Ending` with any other input its refusal names the input, and from any other state it names the state (BR6). A node's place is given
back at most once, whichever of a failed wait for the slot, `Tree.Move` and `Tree.End`'s removal comes first: the place records that it
was given back, and a later give-back does nothing (BR8).

#### Spawn: two phases and the guard

Phase A runs on the parent's loop goroutine, in call order, inside `minion`'s `Start`:

1. Check the arguments (unknown agent, unbuilt fields) and resolve model and tools (`Resolve`; `minionTools`, which calls
   `turnTools(parent)`). On the loop goroutine, so the parent's `liveMCP` is touched by one goroutine only (D1).
2. `Tree.Admit` under `Tree.mu`: refuse if `closing` or the parent node is `Stopping` or past `Running`; refuse depth past
   `subagents.maxDepth`; refuse at the budget (`rolled` plus running nodes' `spent`); take a pool place (`Pool.Admit`: a slot, a queue
   place, or 0076 R140's refusal; for a replacement whose original is still stopping, a held place, `Pool.AdmitHeld`, RS7); take the id (`Agent.newID`, UUID v7, 0076 R124); register the node.
3. Write the parent's `gobble.minion` spawn entry. On failure: `Guard.Drop`, and the call fails with the append's error.
4. `Guard.Commit`, then `go run(node)` (MR5, A17). Nothing can fail between the two. Background: return the start text at once.
   Foreground: return a wait on `done` and the call's context.

Nothing after step 2 can leave the tree inconsistent: before `Commit` the guard owns the node and `Drop` undoes all of step 2; from
`Commit` the run goroutine owns it, and a `Drop` after `Commit` does nothing, so no error or panic path can close `done` or free the place
under a live goroutine. The spawn entry precedes any minion file, so a marked minion file with no spawn cannot arise (0076's orphan
case). Evidence: goose `b7ebec5` `crates/goose/src/agents/platform_extensions/summon.rs` `handle_delegate` records the child and returns
its id before the loop starts it (this record's reading of that function, not goose's words); codex `0e2abb4`
`codex-rs/core/src/agent/control/spawn_guard.rs` `PendingSpawn` owns teardown until commit; codex commit `875a1a78f0` persists the edge
before child storage.

#### The fence

Admission and shutdown share `Tree.mu`: `Shutdown` sets `closing` under it before taking the snapshot, and `Admit` reads it under the same
lock. A start is either admitted before the fence, and so in the snapshot and waited for, or refused after it. A Go mutex gives what
codex needs a post-token recheck for (codex `0e2abb4` `codex-rs/core/src/agent/control/runtime.rs` `admit_start`: "Closing a TaskTracker
does not reject new tokens. Recheck…"), and it respects Go's rule that a `WaitGroup.Add` from zero must precede `Wait`
(<https://golang.org/issue/24010>). Stopping a node marks it `Stopping` under the lock before cancelling it, so a child cannot be admitted
under a stopped parent; opencode's fixed-point loop (opencode `81e0162` `packages/core/src/session/stop-tree.ts` `stopTree`) exists
because its stop and spawn are not atomic, and is not needed here.

#### The stop signal (record pass 4, MR14)

**The design.** Every run has one `subagent.StopSignal`: a minion's node one for its run, the root one per turn (`Tree.BeginTurn`,
called by `claimTurn`; a root lives across turns and a cancel stops one turn). Every stop path records its cause on the signal and then
closes it, under the signal's own lock and only once: the first close wins for the channel, and B21's ranking decides the recorded cause
until the run's owner freezes it at `Ending`'s entry. A stop path closes signals before it cancels any context. `Tree.Stop` closes the
named node's signal and each descendant's, so a parent's stop reaches every run under it, whatever depth. Every wait of a run or a turn
has an object (a run's `done`, its slot, its predecessor's `done`) and one interrupt, the waiting run's own signal; nothing else, a
context's end included, interrupts it. A context's end decides nothing.

**What a wait does when its signal closes**, by the recorded cause. A cancel cause (`CauseTurn`, `CauseUser`, `CauseHalt`,
`CauseParentEnded`): the wait drains, waiting for the `done` of the runs it waits on (each stopped by the same cascade) within
`closeWait`, ended at once if `inputEnded` closes, then returns the cancelled result (T4, T5). A close cause (`CauseClose`, `CauseExit`):
it returns at once; `Shutdown` has stopped every run, and the closer waits for them. A drain is not a wait of this kind: it is bounded
by a deadline and `inputEnded` and reads no context either.

**The waits in this record**, each with its interrupt:

| Wait | Its object | Its interrupt |
| :--- | :--- | :--- |
| a turn that would end with runs outstanding (T1, T13) | the reports and ends of its runs that are not `Stopping` | the turn's signal (a root's turn signal; a minion's node's) |
| a response held behind runs (T3) | the runs' ends | the turn's signal |
| a foreground wait, alone or in a batch (T5, A11) | the run's `done` | the waiting run's signal (the parent turn's) |
| a node `Queued` (B1, B2) | a slot | its own signal |
| a node `AwaitingPredecessor` (RS6) | the original's `done` | its own signal |
| a node `Admitted` before `Opening` (B28) | none: one check | its own signal, read at the check |
| a run's `Ending` join (B16) | its children's `done` | the tree's `abandon` (a closer's deadline); it is already ending, so its own signal has no effect |
| a close's wait (step (3)), a cancelled turn's drain, `Agent.Close`'s wait | the root turn's `idle`, the snapshot's `done`s | a drain: `closeWait` or `exitWait`, and `inputEnded` |

A call the run makes to the client (a permission request, a question, a terminal's wait) or to a provider or a tool is not a wait of
this kind: it returns on its context, which a stop cancels only after it has closed the signal, and its return decides nothing; the run
then reads its cause from the signal (B15, B23, B25, G11).

**Every path that ends a turn's or a wait's context also closes the waiting run's signal.** A root turn's context is the prompt
handler's, which the SDK derives from the request's context and that from the connection's handlers' context (acp-go-sdk2 `v1.38.0`
`connection.go` `Connection.receiveLine`, where each request's context is made from `handlersCtx`; `agent_gen.go` `AgentSideConnection.handle`, the prompt case). A minion
run's context derives from its node's, and that from the tree's. A foreground wait's context is its call's, derived from the waiting
run's turn context. So the paths that end one of them are the SDK's and the tree's, and each is listed here:

| # | Path | What ends the context | What closes the waiting run's signal, with which cause | Row and leg |
| :--- | :--- | :--- | :--- | :--- |
| 1 | `session/cancel` of a root | the SDK's `cancelTurns`, cause `acp.ErrPromptCancelled`, under its `AgentSideConnection.mu` | then `Agent.Cancel`: `Tree.Stop(root, CauseTurn)`, the root's turn signal and every run's | T4 `session_cancel`, `session_cancel_held`; T14 `session_cancel` |
| 2 | `session/cancel` (or `_gobble/cancel_minion`) naming a minion | no root context; the minion's own, by the stop itself | `Agent.Cancel`: `Tree.Stop(id, CauseUser)`, that run's signal and its subtree's only | T14 `minion_cancel`; F7 |
| 3 | a late cancel: a `session/cancel` received after the prompt and handled before the prompt's turn is stored | `AgentSideConnection.storeTurn`, `acp.ErrPromptCancelled` | `Agent.Cancel` after `claimTurn`: as 1. Before it: no turn signal exists yet; `Agent.Cancel` stops every run the session owns (`CauseTurn`, `Stopping`), the turn admits none (A10), and its T1 wait finds no run that is not `Stopping` (T13), so no wait of the turn has an object. Between `claimTurn`'s claim and its turn signal (record pass 5): `Agent.Cancel` sets `liveSession.cancelEarly`, and `claimTurn`'s second section reads it and calls `Agent.cancelTurn(CauseTurn)`, which closes the new signal | T14 `late_cancel`, `cancel_between_claim_and_begin` |
| 4 | a newer prompt superseding a turn | `storeTurn`, a cause wrapping `acp.ErrPromptCancelled` | not reachable: `Serve` passes `acp.PromptOverlapConcurrent` (`acpserver/serve.go` `Serve`), so `storeTurn` never supersedes, and `claimTurn` refuses a second prompt before it touches any `Tree` method (record pass 5) | T14 `second_prompt_refused` (record pass 5: pass 4 named "CC1's suite", which no test of it would fail without the option), `refused_prompt_then_cancel` |
| 5 | a client's `$/cancel_request` naming the `session/prompt` | `Connection.handleCancelRequest`, cause `context.Canceled`; the turn stays stored and no `Agent` method is called | the observer, then `Agent.cancelTurn(CauseTurn)`, as 1, for the live turn whose `turnReq` has the cancel's id's `requestKey`; when it ran before `claimTurn` recorded the request id, it matches nothing and `claimTurn` finds the cause and does it; after the turn's release `turnReq` is cleared, so a late one matches nothing and stops nothing (record pass 5) | T14 `cancel_request`, `cancel_request_before_claim`, `cancel_request_after_turn`, `cancel_request_respelled_id` |
| 6 | `session/close` of a root | `cancelTurns`, `acp.ErrPromptCancelled` | then `CloseSession`: `closeSessionOn`'s step (2), `Tree.Shutdown(CauseClose)` | T4 and T5 `session_close`, `session_close_held`; T14 `session_close` |
| 7 | the input's end: end of file or a read error | end of file: handlers keep their contexts up to 5 s, then the SDK cancels them before `Done`; a read error: at once (`Connection.Done`'s doc) | the input wrapper, which sees the end before the SDK reads it: `Agent.endConnection`, `Tree.Shutdown(CauseExit)` on every tree; a root published after that by a `session/new` or `session/load` received before the end is shut down at once by its own handler (record pass 5) | T4 `connection_dropped`; T14 `input_end`, `root_opened_after_input_end` |
| 8 | `Serve`'s context ends | `ServeAgent` calls `Connection.Shutdown`, which cancels the handlers' context with `acp.ErrShutdown` | the watcher: `Agent.endConnection` | T14 `serve_context_ends`, `serve_joins_watcher` |
| 9 | the connection closes itself (`Connection.closeWith`: a notification overflow past twice the queue under `OverflowBlock`, the default; `errUnreadAnswers`, past `maxPendingAnswers` answers the peer has not read (`observer.go` `Connection.answerObserved`, record pass 5); or `Close`) | the connection's context, cancelled with its cause; the handlers' derives from it | the watcher, on `Done` of the connection `SetAgentConnection` stored (record pass 5): `Agent.endConnection` | T14 `connection_closed` |
| 10 | `Agent.Close` | none of the SDK's: `Serve` calls it once `ServeAgent` has returned, after 7, 8 or 9 | `Tree.Shutdown(CauseExit)` on every tree; a turn still running there was reached by 7, 8 or 9 | T4 `agent_close`; T14 `agent_close` |
| 11 | a parent's stop reaching a depth-2 run (the depth-1 minion waiting on it) | `Tree.Stop` cancels the depth-1 node's context; the depth-2 node's derives from it | `Tree.Stop` closes depth-1's and depth-2's signals first, so depth-1's foreground wait drains and returns the cancelled report | T14 `cascade_depth2`; B32 `cascade_to_children` |
| 12 | T6's halt (a batch's consumer stops) | no wait's context: the halt stops the batch's foreground runs, whose ends complete the waits | `Tree.Stop(r, CauseHalt)` on each foreground run `r`: its signal and its subtree's. The halting run itself is not stopped (T6) | T6 `consumer_stops`; T14 `halt` |
| 13 | `Ending`'s stop of its children (B16) | `Tree.Stop(child, CauseParentEnded)` | that stop, as 11 | B16, its `onStop` assertion, with plant PLB16b of its own (record pass 5) |
| 14 | the tree's context | cancelled only by the first `Shutdown`, after it closed every signal | as 6, 7 to 10 | B32 `shutdown_closes_first` |
| 15 | a run's own end, on every path: `Ending`, a panic in `Ending`, and B30's top-level `defer` (record pass 5, MR15) | its owner cancels its node's context (`Node.cancel`); its descendants' derive from it | before that cancel the owner has run `Tree.Stop(child, CauseParentEnded)` on each live child, closing each child's signal and its subtree's (as 13), and joined each child's `done` or the tree's `abandon`; its own signal was frozen at `Ending`'s entry and no wait of its own is left | B16; B30 `at_ending_entry_with_live_child` |

No other code ends these contexts: gobble's `claimTurn` cancels the turn's context (`liveSession.cancel`) only through `Agent.Cancel`
(1, 2) and at the turn's own release, after its waits; a run's owner cancels its node's context only at its own end, after its
children's stop and join (15; record pass 5: pass 4's sentence left this cancel out); the SDK's request context's own cancel runs after
the handler returns.

**`$/cancel_request`'s cause is `CauseTurn`.** The evidence: acp-go-sdk2 `v1.38.0` `connection.go` `Connection.handleCancelRequest`
cancels the named request's context with `context.Canceled`; the prompt case of `agent_gen.go` `AgentSideConnection.handle` then answers
the prompt with `StopReasonCancelled`, as it does after `session/cancel`; `cancelTurns` and `storeTurn` use `acp.ErrPromptCancelled`, which
does not wrap `context.Canceled` (`errors.go`), and the connection's own ends use `acp.ErrShutdown`, the read's error,
`ErrNotificationQueueOverflow` or `errUnreadAnswers` (record pass 5), so during a handler's life only `$/cancel_request` ends a prompt's context with `context.Canceled`; and
`observer.go` `WithObserver` reports `ObservedCancelReceived` with the request id, on the reader, after the request is cancelled. The
reasoning: only a client sends it, and it names that prompt, so it is the user's act on that turn, as `session/cancel` is; the SDK answers
both `cancelled`; a close cause would end the runs `interrupted` while the client is told `cancelled`, and no cause at all is the gap the
delta check found. So it is `CauseTurn`, through `Agent.cancelTurn`, exactly as `session/cancel`: the root's turn and every run the
session owns (N12, 0076's Q2 "Survive the turn, stop on cancel"). The one decision taken from a context's cause is this one, and it is taken by `claimTurn`
only for the case the observer cannot reach, a request whose id it has not recorded yet.

#### Closes and app exit

* **Where each cause comes from (MR1).** The SDK cancels a session's prompt contexts with the same cause, `acp.ErrPromptCancelled`,
  before it calls `Agent.Cancel` at `session/cancel` and before it calls `CloseSession` at `session/close` (acp-go-sdk2 `v1.38.0`
  `agent_gen.go` `AgentSideConnection.handle`, `cancelTurns`); at a connection's end gobble's `Serve` calls `Agent.Close` only after
  `acp.ServeAgent` returns (`acpserver/serve.go` `Serve`). A prompt context's end therefore says nothing about why. So no run takes a
  cause from a context's end: `Agent.Cancel` records the user's cancel and stops the session's runs (`CauseTurn`, or `CauseUser` for a
  minion's id); `closeSessionOn` and `Agent.Close` stop them through `Shutdown` (`CauseClose`, `CauseExit`). The SDK cancels the prompt
  context under its own `AgentSideConnection.mu` and only then, with that lock released, calls `Agent.Cancel` or `CloseSession`, so a turn
  can see its context end before either has run. Nor does a context's end decide what a turn does (record pass 4, MR14): every wait
  of the turn, and every foreground wait, reads the waiting run's own stop signal as its only interrupt, and the cause recorded on it
  decides what the wait does ("The stop signal", above). That section lists every path that ends a turn's or a wait's context and the
  stop that closes the signal on each; `$/cancel_request` (path 5), the cascade to a depth-2 run (11) and T6's halt (12) are the three
  the delta check after pass 3 found. *(Retired at record pass 4, kept as written: "Nor does a context's end decide what a turn does
  (record pass 3): the turn, or a foreground wait, waits for the first of three signals, `userCancel` (closed by `Agent.Cancel`),
  `Tree.Closing` (closed by the first `Shutdown`) and `inputEnded`, and acts on that one (T4, T5). Every context end is followed by one
  of them, because `Serve` calls `Agent.Close`, which shuts every tree, once `acp.ServeAgent` returns." That claim was false for paths
  5, 11 and 12, and `Serve`'s call comes only after `ServeAgent` has waited up to 5 s for the handlers.)*
* **`session/close` of a root.** (1) Under `Agent.mu`, in one critical section, take the root out of `Agent.sessions` and add it to
  `Agent.closingRoots` under its own `*liveSession` (L26): a key no other close has, so this step never overwrites an entry.
  (2) `Tree.Shutdown(CauseClose)`, which closes the root's turn signal and every run's. (3) One deadline (`closeWait`): wait for the root turn's `idle` and the
  snapshot's `done`. If `inputEnded` closes first, the wait returns and the close stops here: it answers and leaves steps (4) to (8) to
  `Agent.Close`, which `Serve` calls once `acp.ServeAgent` returns and which reaches the root through `Agent.closingRoots` and runs them
  within `exitWait` (L22). (4) When the deadline passes, the nodes not done are abandoned by `Tree.Wait`: logged by id, `abandon` closed
  once, and each one's own log sealed (RS5); with two closers, whichever deadline passes first abandons, and the other finds them
  abandoned. (5) Seal and close the root's log, once (L5). (6) Close the root's MCP servers now if the tree drained, else in the drain
  hook, or at `Agent.Close`, once whichever runs first (L13, L24). (7) 0087's scopes stop after the wait, deepest first (0087 R30, its
  follow-up). (8) Under `Agent.mu`, mark this close's entry done; if the drain hook has already marked it drained, delete it, by its own
  `*liveSession` and only when the entry found is this close's (compare-and-delete); otherwise leave it, and the drain hook, finding it
  done, deletes it the same way. Whichever of the two runs second deletes. So an
  undrained root (abandoned runs) stays in the set until its tree drains, and `Agent.Close` reaches it (L13, L24); a no-op when
  `Agent.Close` has already taken the set. *(Record pass 4: pass 3's step (8) took the root out whether or not its tree had drained, and
  keyed the set by id, so a root reloaded after step (5) and closed again could have its entry deleted by the first close's step (8).)*
* **A minion's own close** happens only in its run's `Ending`: it joins its children (or the `abandon` channel), writes into its parent's
  file, then runs `closeLive`'s steps with its MCP servers kept (`acpserver/agent.go` `Agent.closeLiveKeep` with keep: its servers are its
  root's), which ends its discovery and its title and closes its log once sealed, and sweeps its terminals (L16, L23).
* **`Agent.Close` and the exit deadline (MR2).** Under `Agent.mu`, swap `Agent.sessions` (roots only) and `Agent.closingRoots` (the roots
  whose `session/close` is under way, gave its runs over at the input's end, or ended with its tree not yet drained, L26) for empty maps
  and set `closed`;
  `Shutdown(CauseExit)` on the tree of every root of both; one exit deadline for all, `exitWait`, 1.5 s, shorter than the runner's grace (gobble's CLI
  runs the agent under `agentproc.InProcess` with `Grace` `closeTimeout / 2`, 2.5 s: `acpclient/conn.go` `Start`, `closeTimeout`), so
  `Serve` returns inside the runner's first step and the CLI's `Conn.Close` sees no `agentproc.ErrTerminated`, `ErrKilled` or
  `ErrAbandoned`; runs that end write `interrupted` themselves; abandoned ones are reconciled at the next process's first prompt of their
  parent; close each root's log and MCP. It returns only log-close errors (the A43 review's case 5). The SDK keeps a handler's context
  for up to 5 s after its input's end ("the handlers already running keep their contexts", acp-go-sdk2 `v1.38.0` `connection.go`
  `Connection.Done`), so the input wrapper, not the context, tells the waits under way that the connection has ended (L22), and its
  `Agent.endConnection` has already shut every tree with `CauseExit` before `Agent.Close` runs (MR14). Print mode
  bounds its own `session/close` request at 2 s (`internal/cli/print.go` `closeWait`), which the server-side waits no longer outlast once
  the input ends.
* **Two closers** (`Agent.Close` during a `session/close`): `Agent.Close` finds the root in `Agent.closingRoots` from the close's step (1)
  on (L26); both call `Shutdown` (idempotent), both wait on the same `done`s, `Tree.Wait` closes `abandon` once, and a once-guard closes
  each log once, and each root's MCP servers once (L5, L24).

#### Persistence and reconcile

Entry formats are unchanged (`acpserver/minionroll.go` `minionFirst`, `minionSpawn`, `minionEnd`, `rollMark`; `acpserver/minionbg.go`
`minionReport`, `minionOpened`), so files `v0.13.0` wrote read unchanged. P13 adds one optional member, `resumedFrom`, to the spawn
entry (RS2); `jsonx.Unmarshal`'s data policy (encoding/json/v2's defaults with stated UTF-8 and duplicate-name rules, `jsonx/jsonx.go`
`Options`) does not reject unknown members, so a `v0.13.0` reader still reads such a file. Order comes from the owner: the spawn entry before any minion
file; the roll-up before the end; a depth-2 end in the depth-1 file before the depth-1 roll-up, because a run ends only after its children
have ended (codex `0e2abb4` `runtime.rs` `wait_for_children`). The log is the registry: open runs are spawns without an end
(`acpserver/minionroll.go` `unended`). At the parent's next live prompt (`promptOn` calls `reconcileMinions`), every spawn with no end,
no live node and no abandoned run in this process is rolled up from its file and ended `interrupted` (or its report's status), depth-2
spawns in a depth-1 file first; a background one gets an interrupted report (`reportInterrupted`). A load writes nothing (0076 R67,
R146). No automatic re-run (goose re-derives and re-runs pending delegations, which spends tokens unasked).

Appends after a log closes are refused, not best-effort: at `5cc4f77` `session/jsonl/store.go` `fileLog.Append` after `fileLog.Close`
reopens the file in `fileLog.write` and appends without the writer lock that `Close` released, and an unwritten log re-runs
`fileLog.create`, taking the lock again. `liveSession.sealed`, set under `appendMu` before `Close`, is checked first (PR1, E9).

#### The result contract and size caps

`subagent.Report` is unchanged in form: `<minion_report agent session model status tool_calls>`, the last reply's text bounded by
`builtin.Tail` (2,000 lines and 50 KiB, `tool/builtin/builtin.go` `maxLines`, `maxBytes`) with its tail kept and a cut notice, its own
tags escaped in any case (0076 R128, R351), the status line, and the framing that says it is another model's output. Every terminal
status has text: a `completed` run with no reply reads "The minion ended without a reply." (B22; opencode's
`subagent-completion.ts` constant "Subagent completed without a text response."). A cancelled report says "Cancelled by the user. Do not
start it again unless asked." Its first sentence follows kilocode commit `17a6a7cd6b`, which found a plain cancelled-by-the-user statement
enough (without one the parent respawned in 7 of 7 live runs); the second sentence is this record's addition, not kilocode's. A run
stopped with `CauseHalt` (T6) reports "Stopped because the parent's turn ended with an error." `Result.Summary` is the first line, at
most 400 bytes; `Locations` the files the minion changed.

#### Permissions and questions

Policy unchanged: `planPolicy` over the root's rules engine (`acpserver/rules.go`), the root's session grants (`acpserver/grants.go`,
0076 R160), the mode fixed at spawn as the stricter of the parent's and the definition's ceiling (`acpserver/modes.go`, 0076 A36), "always"
saved on the root with the `[agent]` prefix. Transport: a direct call. In fallback a minion's question takes the root's one-at-a-time
gate (Q182) by a direct call until 0086 P2 replaces it with the root's queue (K8). In spec mode (G2, MR3) a minion's permission request
goes under its own session id, sent at once after the root's rules and session grants are checked (0086 BD10's grant check once 0086
builds it), as 0076 Q4 (R86) and 0086 Q3 ("R86 stands"), BD12, M18 and Y18 rule; while it waits the minion's `subagent_update` says
`requires_action` (F12). A cancelled run's
pending permission call returns on its context; at a spec client the SDK sends `$/cancel_request` when the caller's context ends
(acp-go-sdk2 `v1.38.0` `connection.go`), and a late answer saves no rule and no grant (0076 R127).

#### Limits and budget

Per-level pools of 4 running and 4 waiting (0076 R85, R140); depth 2 (a depth-1 minion is offered `minion` when `subagents.maxDepth` is
2, the branch's `canNest`); 50 tool calls per run (`Config.MaxToolCalls`): the call past the cap is refused with 0076 R90's text, the
loop waits for the run's own minions with no model call (R141), then makes one closing call with the tools still declared and tool
choice `none`, ending `limited`; a failed closing call ends `limited` with the last text (H3). `MaxCalls` 100 stays the backstop. The
budget (0076 R152) is checked inside `Admit` from in-memory spend, so concurrent admissions from several parents cannot all pass.

#### Provider cooldown

A process-wide `providerGate` keyed by gobble's provider id wraps the provider `acpserver/agent.go` `sessionProvider` builds for a
session, so a turn's calls (through `acpserver/observation.go` `turnProvider`), automatic compaction (`autoCompaction`'s provider) and
manual compaction (`acpserver/compact.go`) all pass it; title calls do not. A 429 is retried inside the provider, before the turn sees
any failure: `llm/provider/provider.go` `New` wraps the SDK provider in `llmprovider.WithStreamRetry` with the session's `llm.Retry`, and
each retry reaches the stream as an `llm.ProviderRetry` event (`llm/provider/provider.go` `adapter.providerRetry`). So the cooldown is
set (MR7) from what the gate reads on the stream it wraps: an `llm.ProviderRetry` with `ServerDirected` and `Kind` `rate_limited`, as it
happens, for its `RetryAfter`; and a final error matching `llm.ErrRateLimited` whose `*llm.APIError` carries `RetryAfter` or `ResetAt`.
`llm/provider` is unchanged, and `acpserver` names only `llm` types (`internal/archtest/check.go` `checkRule4`). Every other session's
next turn or compaction call to that provider waits for the cooldown, on its own context, up to its session's `llm.Retry.MaxDelay`; a
longer server-directed wait is not held. An optional in-flight cap,
`subagents.providerConcurrency` (0 = none, global-only), bounds minions' concurrent calls per provider; a root's calls are never counted.
go-llmprovider-sdk has no limiter of its own (its retry is per wrapper, per call), and `llmprovider.Limit` carries no scope narrower than
the provider, so the key is the provider.

#### ACP projection

* **Fallback** (every client that did not advertise `subagents`, gobble's CLI until P12 and print mode always): no minion id on the wire;
  the parent's `minion` tool call stays `in_progress` and carries the last five step titles as content, `Queued` while waiting for a slot
  (0076 R58, R91, R474); questions under the root's id titled `[agent] …` with `_meta.gobble.minion`.
* **Spec mode** (P11): before any traffic naming the child, `subagent_update` on the parent session announces it (acp-go-sdk2 `v1.38.0`
  `acp.UpdateSubagent`, `SubagentUpdate`: title, description, `state` running, `capabilities.cancel {}`, `cwd`); then the parent's
  `minion` call gets `acp.ToolSessionRef(minion)`. The minion's updates ride the same connection under its id (0076 R150's list). At its end
  `subagent_update` `idle` with the stop reason, and `error` when it failed (R151, R287). While the minion waits on a permission request
  or a question, its `subagent_update` says `requires_action` (`acp.StateUpdate`'s `requires_action` variant, `types_gen.go`
  `StateUpdateRequiresAction`), and `running` again once answered (0076 R86; F12). `session/cancel` on a minion id stops it alone
  (`Agent.Cancel`, `CauseUser`); so does gobble's `_gobble/cancel_minion` (`acpext` `CancelMinion`, for a queued, never-announced
  minion), whose handler calls `Agent.Cancel` with that id (MR1); the seven methods of 0076 R148 are refused `-32602`; `session/list` omits minions. ACP v2's draft rules are followed where
  the stable schema is silent: announce before traffic, a parent's close cancels descendants' pending requests before it answers, replay
  announces ancestors first, a session's cost includes its descendants and an unknown cost is not zero
  (<https://agentclientprotocol.com/protocol/v2/draft/subagents.md>).

#### UI

Fallback as above, in every client. `/usage` and `_gobble/get_session_stats` nest minions and show `stopping` while a node is `Stopping`
or `Ending` (0076 R447, read from the tree). The line CLI as a spec client is P12; the TUI stays out of scope (0076 R110).

### What happens to the built code

<!-- symbols: at 5cc4f77 -->

| File | Fate |
| :--- | :--- |
| `subagent/spec.go`, `resolve.go`, `inbox.go`, `report.go`, `builtin.go` | kept; `Runner`'s doc comment loses R408; `report.go` gains B22's line |
| `subagent/pool.go` | kept; queued counts exported for `Queued` progress; held places for RS6 in P1 (`Pool.AdmitHeld`, `Place.Ready`; `Admit` and `Release` skip them, RS7); its two-level `Tree` renamed `Levels` in P1, so the new `Tree` takes the name, and deleted in P4 |
| `subagent/tree.go`, `subagent/state.go` | new |
| `subagent/tool.go` | the tool implements `tool.Starter`; `runForeground` becomes the wait |
| `agent/agent.go`, `tool/tool.go`, `llm/llm.go`, `llm/provider/provider.go` | batches of `Starter` calls, `MaxToolCalls` and the closing call; `Starter`; `Request.ToolChoice` |
| `acpserver/peer.go` | the outer peer stays; `peer.conn` takes `clientConn`; the internal peer's `endpoint` use and `refuseMinion`'s link branch go |
| `acpserver/agent.go` | `promptOn` split into the lookup and `runTurn`; `newSessionOn`'s minion branch, `minionIDs`, `links`, `linkMu`, `deferred`, `leftTurns` go; `Cancel`, `Close` and `closeSessionOn` rewritten; `closingRoots` beside `sessions` (L26); `exitWait` beside `closeWait`; from record pass 4, `claimTurn` begins the root's turn signal and records the prompt's request id, and `cancelTurn`, `endConnection` and `observe` are added (MR14); from record pass 5, `claimTurn` begins the turn's signal only after its claim, its release clears `turnReq`, `SetAgentConnection` also stores `outerConn`, a publish after the connection's end shuts the new root's tree, and `turnBegun`, `cancelEarly` and `requestKey` are added (MR15) |
| `acpserver/serve.go` | `Serve` wraps its input to close `inputEnded` at its end (L22); from record pass 4, the input wrapper and one watcher call `Agent.endConnection`, and `Serve` passes the observer and keeps `acp.PromptOverlapConcurrent` (MR14); from record pass 5, the watcher reads the stored connection's `Done` once the input wrapper's first read closes `bound`, and `Serve` joins it before `Agent.Close` (MR15) |
| `acpserver/minion.go` | the link, `linkFor`, `closeLink`, `closeLinkBy`, `closeChildren`, `endTurns`, `deferMCP`, `minionRunner` go; `step`, `ended`, `say`, `settle`, `cutReply` move into `minionTask` |
| `acpserver/minionbg.go` | entry types, `minionLines`, `reportMessage`, `noteReport`, `seedReports`, `backgroundOf`, `writeSpawnAt`, `settleTurn`, `writeReport`, `completeCall` kept; `startBackground`, `runBackground`, `claim`, `claimRun`, `expireRun`, `turnExpiry`, `endRuns`, `awaitRuns` go |
| `acpserver/minionsession.go` | `readMinion` and the `_meta` path go; `asMinion`, `minionTools`, `minionSections`, `refuseTracked` (read from the tree) stay |
| `acpserver/minionclient.go` | becomes `minionconn.go`: the forwarding kept, the `acp.Client` glue, tracking and watcher goroutines dropped |
| `acpserver/minionroll.go`, `minionusage.go` | kept; reconcile recursive; `waitTurn` goes; states read from the tree |
| `acpserver/*_0076_test.go` | ported: black-box tests over `Agent` with scripted providers keep their assertions; the few that reach link internals (`taps`, `linkFor`, `linkGrace`, `afterRunEnd`, `minionIDs`, `closeLink`) are rewritten against the tree's hooks |

<!-- symbols: end -->

### Names this record builds or deletes

<!-- symbols: names -->

| Symbol | Package | Built in | Deleted in |
| :--- | :--- | :--- | :--- |
| `Tree` (the lifecycle tree; the two-level `Tree` of `5cc4f77` is renamed `Levels` in the same phase) | `subagent` | P1 | — |
| `State`, `Next`, `Cause`, `Input`, `AwaitingPredecessor`, `PredecessorEnded`, `Spend`, `Admission`, `Node`, `Written`, `Tree.Admit`, `Guard`, `Guard.Commit`, `Guard.Drop`, `Tree.Stop`, `Tree.Shutdown`, `Tree.Wait`, `Tree.BeginTurn`, `Tree.EndTurn`, `StopSignal`, `StopSignal.Close`, `StopSignal.Stopped`, `StopSignal.Cause`, `StopSignal.Freeze`, `CheckBudget`, `Pool.AdmitHeld`, `Place.Ready`, `Place.Abandon` | `subagent` | P1 | — |
| `NewRunTree`, `TreeConfig`, `Hooks`, `Tree.Move`, `Tree.End`, `Tree.SetSpent`, `Pool.Waiters` | `subagent` | P1 | — |
| `NewTree`, `Tree.For` (the two-level pools, renamed `Levels` and `NewLevels`) | `subagent` | — | P1 |
| `TestTree_0076` (the two-level pools' test, in `subagent/pool_test.go`) | `subagent` | — | P4 |
| `Levels`, `NewLevels` | `subagent` | P1 | P4 |
| `clientConn`, `runTurn` | `acpserver` | P2 | — |
| `minionConn`, `minionTask` | `acpserver` | P3 | — |
| `minionNewMeta`, `readMinion`, `minionClient`, `minionClient.target`, `minionClient.terminalOf`, `peer.internal`, `Agent.linkMu`, `Agent.linkGrace`, `minionMember` | `acpserver` | — | P3 |
| `Agent.claimMinionTurn`, `Agent.beforeMinionClaim` | `acpserver` | P3 | — |
| `Agent.closeMinion` | `acpserver` | P3 | P5b |
| `Agent.afterMinionTaken` | `acpserver` | P3 | P5b |
| `Agent.afterForegroundEnd` | `acpserver` | P3 | P5b |
| `liveSession.runs`, `Agent.sessionFor` | `acpserver` | P4 | — |
| `Tree.Lookup`, `Tree.WaitSlot`, `Tree.MarkWritten`, `Tree.Written`, `Node.Done`, `WrittenOpened`, `WrittenReport`, `WrittenRollUp`, `WrittenEnd` | `subagent` | P4 | — |
| `Agent.beforeMinionEnd`, `Agent.treeHooks` | `acpserver` | P4 | — |
| `extScope`, `extScopes`, `refuseEnded` | `acpserver` | P4 | — |
| `minionFixture.standIn` (a test helper, in `acpserver/minion_0076_test.go`) | `acpserver` | P4 | — |
| `Agent.minionIDs`, `takeMinions` | `acpserver` | — | P4 |
| `minionLink.pools` | `acpserver` | — | P4 |
| `Agent.afterMinionSpend` | `acpserver` | P4 | — |
| `Agent.afterEndWritten` | `acpserver` | P5b | — |
| `fileLog.closed`, `fileLog.CloseBy`, `fileLog.beforeWrite`, `ErrCloseDeferred` | `session/jsonl` | P5a | — |
| `BeforeWrite`, `SetBeforeWrite` (the internal seam; only the store's package and those below it import it) | `session/jsonl/internal/seam` | P5a | — |
| `SetBeforeWrite` (test support; only tests import it, archtest rule 15) | `session/jsonl/jsonltest` | P5a | — |
| `checkRule15`, `jsonlTestPath` | `internal/archtest` | P5a | — |
| `Options.treeHooks`, `minionConn.ctx`, `Agent.newRunTree`, `Agent.connFor`, `Agent.closeLiveBy`, `Agent.closeLogBy`, `logCloserBy`, `minionFixture.rootConn` (a test helper, in `acpserver/minion_0076_test.go`) | `acpserver` | P5a | — |
| `minionFixture.link` (a test helper, in `acpserver/minion_0076_test.go`) | `acpserver` | — | P5a |
| `minionRunner.admit` | `acpserver` | P4 | P5a |
| `liveSession.minionConn`, `liveSession.minions`, `liveSession.sealed` | `acpserver` | P5a | — |
| `Agent.abandoned`, `Agent.closingRoots` | `acpserver` | P5b | — |
| `liveSession.turnReq`, `liveSession.turnBegun`, `liveSession.cancelEarly`, `Agent.inputEnded`, `Agent.outerConn`, `Agent.cancelTurn`, `Agent.endConnection`, `Agent.observe`, `requestKey`, `exitWait` | `acpserver` | P5c | — |
| `Node.Signal` | `subagent` | P5c | — |
| `linkFor`, `Agent.linkFor`, `minionLink`, `closeLink`, `minionRunner`, `minionRunner.Start`, `minionRunner.startBackground`, `runBackground`, `Agent.links` | `acpserver` | — | P5a |
| `closeLinkBy`, `closeChildren`, `endTurns`, `deferMCP`, `endRuns`, `Agent.deferred`, `liveSession.leftTurns` | `acpserver` | — | P5b |
| `minionRun.claim`, `claimRun`, `expireRun`, `turnExpiry`, `awaitRuns`, `waitTurn` | `acpserver` | — | P5c |
| `Starter` | `tool` | P6 | — |
| `Config.MaxToolCalls`, `closeAtCap` | `agent` | P6 | — |
| `Request.ToolChoice` | `llm` | P6 | — |
| `canNest`, `maxToolCallsOf` | `acpserver` | P6 | — |
| `Agent.offerMinions` | `acpserver` | — | P6 |
| `providerGate` | `acpserver` | P7 | — |

*(Record pass 4, MR14: two names of pass 3 are no longer built and leave the table, `Tree.Closing` (P1) and `liveSession.userCancel`
(P5); the stop signal's names, `Tree.BeginTurn`, `Tree.EndTurn` and `Place.Abandon` join P1's row, and `liveSession.turnReq`,
`Agent.cancelTurn`, `Agent.endConnection` and `Agent.observe` P5's. The row for the new `Tree` is go-shared's consumer item (its
Amendment R, AR13 item 5): without it, a cite of the new type in `subagent/tree.go`, a file missing at `5cc4f77`, would pass at P0
against the old two-level type.)*

*(Record pass 5, MR15: P5's row gains `liveSession.turnBegun` and `liveSession.cancelEarly` (the claim before the turn's signal),
`Agent.outerConn` (the connection the watcher reads) and `requestKey` (the canonical id key).)*

*(2026-12-21, BR3, the owner's ruling "Export them now": a second P1 row names the tree's owner-side API, which P3 and P4 call from
`acpserver`: the constructor `NewRunTree` with its `TreeConfig`, the test hooks `Hooks`, the state moves `Tree.Move`, the end
`Tree.End` and the spend `Tree.SetSpent`; and `Pool.Waiters`, the queued count that P1's Files call "queued counts exported". The
constructor is not `NewTree`, which the row above deletes in P1 as the two-level pools' name, since one (Package, Symbol) is never on
two rows. Nothing else is exported for the owner: `Node.written` (B30) lands with the owner's writes in P3.)*

*(2026-12-21, BR4 to BR9, the owner's rulings on the review of P1 pass 2: no name joins or leaves the table. `Tree.SetSpent`'s
signature gains an error result (BR9). `Tree.Move` and `Tree.End` keep their signatures and change their outcomes (BR5, BR6, BR8). The
place's given-back mark (BR8) is an unexported field of `Place`, and `Place.Abandon` and `Place.Wait` keep their signatures. The owner's
wait for its slot still has no exported route; that is P3's and P4's, which wire the run goroutine.)*

*(2026-12-21, BR13 to BR15, the owner's rulings on P3's step 0: no name joins or leaves the table. `Node.written` (B30) does not land
in P3, which makes no node: P3's `minionTask` holds the run's written set, with unexported typed constants in `acpserver`, and P4
moves it onto `Node.written` (BR14); the note above saying it "lands with the owner's writes in P3" is corrected so. The owner's wait
for its slot is P4's alone, not P3's: P3's runs keep `subagent.Levels`' pools (`Pool.Acquire`, `Pool.Admit`) until P4 deletes them,
and P3 calls neither `Tree.End` nor `Tree.SetSpent`. `minionRunner` and `minionRunner.Start` keep their row (deleted in P5); P3 keeps
`minionRunner{a, parent}` and `Start`'s signature (BR13).)*

*(2026-12-21, BR17 to BR28, the owner's rulings on P3's design review: three names join the table. `Agent.claimMinionTurn` (BR17) is
the one entry point that checks a minion's liveness and its run's context, then claims its turn; `Agent.beforeMinionClaim` is its test
hook, between the open and the claim; both stay past P5, which keeps a minion's claimed turn (B31, B32). `Agent.closeMinion` (BR21) is
the direct close of one minion while its root lives, which P5 replaces with L16's and L23's own close. `openMinion` (BR20), `endpoint`
(BR26), `linkFor` and `minionLink` (BR23) keep their names. No exported name is added.)*

*(2026-12-21, P3 pass 1, a dated deviation found by g2, recorded before the commit: `closeLink`, on the P5 row above, lost its last
caller with `TestMinionStartFrames_0076`, an X1 leg BR22 deletes, and golangci-lint's `unused` refused it; it is deleted in P3, its
`closeWait` wrapper folded into `closeLinkBy`'s doc comment, which keeps the body. The row's other names stay P5's. The PLAN's "P3, pass 1"
records it. No record cites `closeLink` by path and symbol, so g10 is unchanged.)*

*(2026-12-22, BR29 to BR31, the owner's rulings on the code review of P3 pass 1: one name joins the table, `Agent.afterMinionTaken`,
the test hook of `Agent.closeMinion`'s one section (BR30), deleted with `closeMinion` in P5. The written set gains its end constant
(BR14 named four entries, pass 1 built three); it and the guard of the end writes (BR29) are unexported members of `minionTask`. No
exported name is added.)*

*(2026-12-22, P3 pass 3, BR29's first dated amendment: one name joins the table, `Agent.afterForegroundEnd`, a test hook that runs on
a foreground run's goroutine right after its normal path's end and before its slot is given back, so a test can panic there and make
the top-level `recover` re-enter the end's guard; deleted with the foreground goroutine's 0076 shape in P5. No exported name is
added.)*

*(2026-12-22, BR33 to BR37, the owner's ruling on P4's step 0, "Apply all 6 recommended (Recommended)": two rows join the table.
`subagent` gains, in P4, the small owner-side API `acpserver` needs once each run is a node (BR33): `Tree.Lookup(id) (Node, bool)`, a
copy of the live node's `ID`, `Parent`, `Depth`, `State` and `Stopping`, made under `Tree.mu`, its `Children` and unexported fields
left zero; `Tree.WaitSlot(ctx, n) error`, the owner's wait for its place, then the move into `Opening`; `Tree.MarkWritten(n, w)` and
`Tree.Written(n) Written`, the node's written set (BR14's move onto `Node.written`), with the constants `WrittenOpened`,
`WrittenReport`, `WrittenRollUp` and `WrittenEnd`; and `Node.Done() <-chan struct{}`, the node's `done`. The unexported field
`Node.written` joins `Node`. `acpserver` gains two unexported names: the test hook `Agent.beforeMinionEnd`, at a run's `Ending` entry
on its run goroutine (BR37), and the test seam `Agent.treeHooks`, the `subagent.Hooks` each root's tree is made with (BR35); P5
decides whether each stays. The 2026-12-21 note above ("The owner's wait for its slot is P4's alone") is answered by `Tree.WaitSlot`.
No other exported name is added.)*

*(2026-12-22, BR39 to BR41, the owner's rulings on P4 pass 2's step 0: one row joins the table, three unexported names of
`acpserver` built in P4: `extScope`, a `_gobble/*` method's scope (`root-only` or `root-or-minion`); `extScopes`, the one table of
scopes keyed by method name, which `extSession` reads; and `refuseEnded`, the queue group's refusal of a minion whose run has ended.
`extSession` gains the method's name as a parameter. No exported name is added.)*

*(2026-12-22, BR43, the owner's ruling on P4 pass 3's stop: one row joins the table, the test helper `minionFixture.standIn`, which
gives a depth-1 minion opened or ended outside a run a live node in its root's tree, standing for its run, and ends it at the test's
cleanup. P5 decides whether it stays. No exported name is added.)*

*(2026-12-22, BR44, the owner's ruling "Names-table deletion row (Recommended)" on the full P4 review: one row joins the table,
`minionLink.pools`, deleted in P4 with `Levels`, its type. The PLAN cites it twice outside any history region; with the row, g10
checks both cites at `5cc4f77` once P4 is built. No name is added.)*

*(2026-12-22, BR50 to BR53, the owner's ruling "Pass 6: both fixes + probe the races (Recommended)" on the code review of P4 pass 5:
one row joins the table, the test hook `Agent.afterMinionSpend`, which runs on a run goroutine once `Tree.SetSpent` has taken the
run's final spend, before `Tree.End` (BR50); P5 decides whether it stays. The spend a claimant keeps on the run (BR50) and the mark that
the run's spawn entry was written (BR53) are unexported fields of `minionRun`. No exported name is added.)*

*(2026-12-22, BR54, the owner's ruling "Pass 7: test leg + ticket race (Recommended)" on the delta review of P4 pass 6: the
unexported method `minionRun.started` sets a run's ticket, its held call and its spawn mark in one section of its lock. No row joins
the table, and no exported name is added.)*

*(2026-12-22, BR55 to BR60, the owner's rulings on P5's step 0, recorded by P5 pass 2: two rows join the table. The test hook
`Agent.afterEndWritten` (BR55) runs on a run goroutine after its end writes and its own close, before its node's spend and `Tree.End`,
on the background and the foreground path, in place of `afterRunEnd` and `afterForegroundEnd`; `fileLog.closed` (BR60) is the closed
state of `session/jsonl`'s log. `liveSession.minions`, the root's set of the minion sessions it opened (BR55: the holder's map, moved
onto the root when P5 deletes `minionLink`), joins P5's row. `minionFixture.standIn` (BR56) and `Agent.afterMinionSpend` (BR57) stay
past P5; the spawn mark, `minionRun.keptSpend` and `minionRun.keepSpend`, unexported fields and methods of `minionRun` with no row,
go with their only reader, `claimRun` (BR57). No exported name is added.)*

*(2026-12-22, BR61 and BR62, the owner's rulings "One more record pass (Recommended)" and "Bound it by the deadline (Recommended)",
recorded by P5 pass 3: `liveSession.minionConn`, the root's one `minionConn` (BR16) moved off the holder (BR61a), joins P5's
`acpserver` row; the test helper `minionFixture.link`, the holder's accessor, gets a row of its own, deleted in P5 with `minionLink`
(BR61b); `minionLink`'s other members, `client` and `ctx`, follow `minionLink`'s row. `minionRunner.admit`, cited by BR53 and BR54,
was built in P4 (`5589366`) and is absent at `5cc4f77`, so it gets a row of its own (built P4, deleted P5) instead of following
`minionRunner`'s, which would check it at `5cc4f77` once P5 is built. `minionTask` keeps its P3 row: in P5 it gains
`minionRunner`'s place, with `minionRunner`'s `admit` and `Usable` as its members and a `parent` field (BR61c). `session/jsonl`'s P5
row gains `fileLog.CloseBy` (a method of the unexported `fileLog`, reached through an unexported interface in `acpserver`), the test
hook `fileLog.beforeWrite`, and `ErrCloseDeferred`, an exported error of `session/jsonl` (BR62). One exported name is added,
`ErrCloseDeferred`.)*

*(2026-12-23, BR63, the owner's ruling on P5a pass 1's stop, quoted: **"Test-only package, like 0092 (Recommended)"**, whose option
read: "A session/jsonl/jsonltest package over an internal seam, importable only by tests (an archtest rule enforces it), as 0092 did
with fsaccesstest. No new exported API in session/jsonl; one names-table row and a record amendment." The option's one row is three
rows here, since the table's Package cell holds one package and the names live in three: all P5 (built in P5a); BR63 is the ruling's
row. `session/jsonl/internal/seam` holds the one hook another package's tests reach: `seam.BeforeWrite` reads it and
`seam.SetBeforeWrite` swaps it and returns its restore, both under one `sync.RWMutex`, as 0092's `internal/fsaccess/internal/seam`
holds its owner; Go's internal-directory rule lets only `session/jsonl` and packages below it import the seam. `session/jsonl/jsonltest`
exports `SetBeforeWrite(hook func(path string)) (restore func())`, a call of the seam; archtest rule 15 (`checkRule15`, over the path
constant `jsonlTestPath`) refuses any non-test importer of `jsonltest`, as rule 14 does `fsaccesstest`'s. `session/jsonl`'s own exported
API gains nothing beyond BR62's `ErrCloseDeferred`: `fileLog.beforeWrite` stays the package's own hook for its tests, and
`fileLog.write` runs the seam's hook after it. The exported names `jsonltest.SetBeforeWrite`, `seam.BeforeWrite` and
`seam.SetBeforeWrite` are test support behind the archtest rule and the internal directory.)*

*(2026-12-23, BR61a's dated amendment, the owner's ruling on P5a pass 2's stop, quoted: **"Hooks before open + allow pass 3
(Recommended)"**: one row joins the table, unexported names of `acpserver` built in P5 (P5a). `Options.treeHooks` is the test hooks
a root's tree is made with, set by tests before the root opens and copied by `New` into `Agent.treeHooks`, which keeps its P4 row and
decides nothing new; `minionConn.ctx` is the claimant's context, moved off `minionLink` (P5a pass 1's placement), to go with the
claimant in P5b and P5c. The row also names what P5a pass 3 built in their place and cites in the PLAN: `Agent.newRunTree`, a root's
tree made at its open; `Agent.connFor`, `linkFor`'s successor, which makes the root's `minionConn` and `minions` once; `Agent.closeLiveBy`
and `Agent.closeLogBy` with the interface `logCloserBy`, BR62's wiring of `CloseBy`; and the test helper `minionFixture.rootConn`,
which reads the root's `minionConn` where `minionFixture.link` read the holder (BR61b). No exported name is added.)*

*(2026-12-23, BR65 to BR67, the owner's rulings on P5b pass 1's stop, quoted: **"Move P5 rows onto P5a-P5d now (Recommended)"** and
**"Confirm (a); add the export now (Recommended)"**: every row that said `P5` names its sub-phase. P5a built the `session/jsonl`,
seam, `jsonltest` and archtest rows, BR61a's amendment row and `liveSession.minionConn`, `liveSession.minions` and
`liveSession.sealed`, and deleted `minionFixture.link`, `minionRunner.admit`, `linkFor` with `Agent.linkFor` (now named: its two cites
had no row), `minionLink`, `minionRunner`, `minionRunner.Start`, `minionRunner.startBackground` and `Agent.links`; `closeLink` and
`runBackground` join P5a's deletion row, both gone before it (`closeLink` in P3, the note above; `5cc4f77`'s `Agent.runBackground`
replaced in P3 by `minionTask.runBackground`, which follows `minionTask`'s row). P5b: `Agent.closeMinion`, `Agent.afterMinionTaken`
and `Agent.afterForegroundEnd` deleted, `Agent.afterEndWritten`, `Agent.abandoned` and `Agent.closingRoots` built (BR66), and
`closeLinkBy`, `closeChildren`, `endTurns`, `deferMCP`, `endRuns`, `Agent.deferred` and `liveSession.leftTurns` deleted (P5b's Goal).
P5c: the turn, cancel and exit names built, `liveSession.turnReq`, `liveSession.turnBegun`, `liveSession.cancelEarly`,
`Agent.inputEnded`, `Agent.outerConn`, `Agent.cancelTurn`, `Agent.endConnection`, `Agent.observe`, `requestKey` and `exitWait`, and
the expiry's and claims' names deleted, `minionRun.claim`, `claimRun`, `expireRun`, `turnExpiry`, `awaitRuns` and `waitTurn`. One row
joins: `Node.Signal`, `subagent`, P5c (BR67), one exported name. ~~`askGate` keeps `P5`: no sub-phase's Goal or row deletes it, and
"Open rows" puts it to the owner.~~)*

*(2026-12-23, BR65's dated amendment, the owner's ruling on `askGate`, quoted: **"Keep it (Recommended)"**: `askGate` leaves the P5
deletion row, which had no sub-phase to build it. The root keeps its question gate, `minionConn.gate`, per G1 ("through the root's gate
by direct call"); it exists at `5cc4f77` and at the working tree, and a kept name needs no row. No P5 row of the table is left.)*

A row's names follow S7: a name built in a phase is checked at the working tree once that phase is among the built phases, and skipped
before; a name deleted in a phase is checked at `5cc4f77` once that phase is built, and at the working tree before; a cited member
`T.m` follows `T`'s row when it has none of its own. A step 0 that finds a cited name missing from this table and from the working tree
stops the phase (PLAN, Rules), and the record gains the row.

### State table

Statuses: **decided** (outcome, test, plant), **out of scope** (reason), **open** (an RS or OQ row). Tests take the `_0089` suffix; a carried
0076 row keeps the test name 0076's table gives it, built at `5cc4f77` or planned there (spec mode, the line CLI, resume and replay are
planned names until their phase builds them). A plant is one production change on a scratch clone; it passes when its row's test
fails. Where a row is a cell of the run's machine, its plant changes one transition of `subagent.Next` or one step of the run goroutine.
Phase "P1, P5" means the core test lands in P1 and the wired test in P5.

#### K. The owner's rulings of 2026-12-17

| Row | Condition | Status | Outcome | Test | Plant | Phase |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| K1 | "New pair superseding 0076 (Recommended)" | decided | this pair; 0076's MADR and PLAN `superseded` with a dated pointer; `docs/README.md` rows | `python3 scripts/check_records.py --check-all` exit 0 | none: a records fact, checked by the records tool | P0 |
| K2 | "Save to a branch, clean main (Recommended)" | decided | 0076's P7 pass 1 on `wip/0076-p7-pass1` at `938fd19`; nothing of it on `main`; each phase's reuse named in the PLAN | `git merge-base --is-ancestor 938fd19 main` exits 1 at P0 | none: a repository fact | P0 |
| K3 | "In-process tasks + ACP projection (Recommended)" | decided | no ACP connection, pipe or `agentproc` for a minion; its turn runs on its own goroutine beside the parent's | `TestMinionRunsBesideParent_0089` (a barrier: the parent's next model call and the minion's first are in flight together); `TestNoMinionWire_0089` (the outer recorder sees no `initialize` or `session/new` for a minion; `go list -f '{{.Imports}}' ./acpserver`, the non-test imports, holds no `agentproc`, which at `5cc4f77` only `acpserver/minion.go` imports) | PLK3: the run's turn called after the parent's turn returns | P3 |
| K4 | "Separate later record (Recommended)" | decided (the refusal); out of scope (the features) | `isolation`, `paths`, `tasks` and `schema` on the call refused "not built yet" as today (`subagent/tool.go` `check`); worktrees, claims, locks, merge-back, the board and report schemas are the follow-up record's | `TestMinionTool_0089/unbuilt_fields_refused` | PLK4: `tasks` accepted | P3 |
| K5 | "After limits, default off (Recommended)" | decided | P6 deletes `Agent.offerMinions`; `subagents.enabled` defaults to `false` (template, generated defaults); `true` offers `minion`; P14 makes the default `true` | `TestMinionOffered_0089/default_off`, `…/enabled_offers`; at P14 `…/default_on` | PLK5a: offered with the key unset; PLK5b (P14): default left `false` | P6, P14 |
| K6 | "Abandon; reconcile from the log (Recommended)" | decided | as L3 | as L3 | as L3 | P5 |
| K7 | "Shared cooldown; optional cap (Recommended)" | decided | as H1, H2 | as H1, H2 | as H1, H2 | P7 |
| K8 | "0086 after the new engine (Recommended)" | decided | 0086's P2 gate becomes "after 0089 P5"; until then G1's gate by direct call | none: an order, recorded in both PLANs | none | P0 |
| K9 | "Keep, mark 'not built', warn (Recommended)" | decided | the keys parse; the template's comment for each says "not built"; a value other than its default warns once per process, naming the key | `TestSubagentSettings_0089/unbuilt_key_warns_once`, `…/default_silent` | PLK9: no warning | P6 |
| K10 | "Last feature phase of this pair (Recommended)" | decided | resume, steering, restarts, replay are P13 | none: an order | none | P13 |
| K11 | "After definitions, before line CLI (Recommended)" | decided | spec mode is P11 | none: an order | none | P11 |

#### PR. Probes before P1 (read-only, P0)

| Row | Condition | Status | Outcome | Test | Plant | Phase |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| PR1 | `fileLog.Append` after `fileLog.Close` | decided (read at `5cc4f77`; the probe confirms) | it reopens and appends without the writer lock, or re-creates an unwritten log; so E9's seal is required | P0 probe: on a scratch clone, append after close, read the file and the lock (recorded); E9's test in P5 | E9's plant | P0 |
| PR2 | the closing call's request on each adapter | decided (read at `v1.35.2`; the probe confirms) | the Claude adapter sends `tool_choice: none` with the tools (go-llmprovider-sdk `v1.35.2` `llmprovider/internal/wire/messages/toolchoice.go` `ToolChoice`); chat-completions adapters with `NoToolChoice` (Ollama, Kilo where gated, Hugging Face) send no tools; the Hugging Face adapter's comment records a Groq `tool_use_failed` after a tool turn; no Bedrock adapter exists; so H3's fallback is required | P0 probe: request bodies captured per adapter offline (recorded); H5's test in P6 | H5's plant | P0 |
| PR3 | the MCP manager shared by a root and its minions | decided (read at `5cc4f77`) | `mcpclient.Manager` guards `owners` and `tools` with its mutex; `liveMCP` is per session and touched only by its session's loop goroutine once Phase A runs there | P0 probe: `gopls references` of `liveMCP`'s writers (recorded); DF1's race test in P6 | DF1's plant | P0 |
| PR4 | 0086's F3, M5 and D17 under two-phase starts | decided (read; the probe confirms) | a session's own permission decisions stay on its loop goroutine in call order, so F3's one prompt per session holds for its own calls; minions' prompts are their sessions' (spec) or root-tagged through the root's gate (fallback) | P0 probe: 0086's F3, M5, D17 re-read at `5cc4f77` (recorded); the 0086 follow-up names it | none: a reading | P0 |
| PR5 | the CLI's exit timeline (MR2) | decided (read at `5cc4f77` and acp-go-sdk2 `v1.38.0`; the probe confirms) | `acpclient.Conn.Close` ends the agent's input, then after `Grace` (2.5 s) cancels `Serve`'s context, then kills; at the input's end the SDK lets running handlers keep their contexts for up to 5 s before `Done` closes; so a server-side wait that reads only its context outlasts the runner's first step | P0 probe: on a scratch clone, `gobble -p` with a minion whose tool ignores its context, the times of input end, `Serve`'s return and `Conn.Close`'s error recorded; L21's test in P5 | L21's plant | P0 |

#### S. Records and process

| Row | Condition | Status | Outcome | Test | Plant | Phase |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| S1 | how evidence is cited | decided | by path and symbol; a line only beside a symbol; no line-pinned evidence index | the symbol mode (S2) over both records exits 0 | a cite renamed to a missing symbol on a scratch copy fails the check | P0 |
| S2 | where the symbol check and the Files scan live (MR11) | decided (the owner, 2026-12-17: "In go-shared, a mode of check_claims.py") | two modes of go-shared's `scripts/check_claims.py`, decided by a new amendment of go-shared's `docs/decisions/0004-MADR-house-the-plant-tool.md` (a follow-up, More Information): a symbol mode, which reads every `` `path` `Symbol` `` cite of the named records and runs `go doc -u ./<dir> <Symbol>` per cite (a `_test.go` cite by a declaration search of that file, which `go doc` does not index), honouring S7's markers; and a Files mode, which prints the sorted files `gopls references` names for each given symbol. P0 and P1 wait for that amendment to be accepted, built and committed in go-shared after `2eef2a7`; P0 records the commit and pins it. Record pass 3: go-shared's draft of that amendment, its Amendment R (proposed), fixes the modes' exact flags and readings, and this record follows them once it is accepted: among them `--deleted-at REV` in place of a fixed `5cc4f77` (its RD6, which this PLAN's g10 line passes as `--deleted-at 5cc4f77`), `go doc -u -c` (RD2) and a `--shared` clone in place of a worktree (RD1). Record pass 4: Amendment R is accepted (2026-12-17) *[record pass 5: wrong. Amendment R was set back to `proposed` by its own record pass 3 (go-shared `docs/decisions/0004-MADR-house-the-plant-tool.md`, AR15) and is expected to be accepted after its record pass 4, the last; this record reads its rows as they stand, and P0 waits for its acceptance and for P3d's commit]* *[Coordinator, 2026-12-17, at acceptance: go-shared's Amendment R was accepted after its record pass 4 and committed and pushed as go-shared `313ca28`; P0 reads that status line and pins P3d's commit when it exists.]*, split into its P3c (the symbol mode) and P3d (the Files mode); P0 pins P3d's commit, the first holding both modes (its C73). Its grammar (AR4) is `--symbols RECORD... [--built P0,P1,...] [--deleted-at REV]`, which g10 matches as C73 writes it, and `--files --symbol PATH:SYMBOL... [--against PLAN --phase PN]`, which step 0's item 3 runs, with gopls v0.23.0 required (C87). A run naming the MADR names the PLAN too, since only the PLAN holds the phase headings the names table's phases must match (C81); a run on a copy outside every work tree passes `--repo self=DIR` (C82); a base name in a Files block covers only a directory that block names (C85) | go-shared's own self-tests for both modes, each seen to fail on its planted input (go-shared's record); at P0, g10 over both records exits 0 | go-shared's plants for the two modes | P0 |
| S7 | which cites the symbol mode checks, and where (MR9) | decided (the owner, 2026-12-17: "History at 5cc4f77, new names later (Recommended)") | three markers, each an HTML comment alone on its line: `<!-- symbols: at <rev> -->` opens a history region, whose cites are checked at `<rev>` (a detached worktree the checker makes and removes), closed by `<!-- symbols: end -->` or the next region marker; `<!-- symbols: names -->` stands on the line before the names table, whose header is exactly `\| Symbol \| Package \| Built in \| Deleted in \|` and whose Symbol cells may list several names, comma-separated. Outside a region, a cite of a name built in a phase not yet built is skipped and counted, a cite of a name deleted in a built phase is checked at `5cc4f77`, a member `T.m` with no row follows `T`'s, and every other cite is checked at the working tree. A cite whose directory holds no Go package of gobble-cli at the revision checked (another repository's, whose name and version the text gives before it, such as acp-go-sdk2's `types_gen.go`) is listed as `OTHER` and checked by reading, not by the mode; a cite of a missing file in a gobble-cli package is checked by its symbol and fails when the symbol is missing. The built phases are given by `--built P0,P1,…`, which step 0 reads from the PLAN's execution record. Record pass 3: the revision of deleted names is given to the mode as `--deleted-at 5cc4f77` (go-shared's Amendment R, RD6), and the mode's exact flags follow that amendment once it is accepted; its readings RD11 (a `.go` path span then one symbol span, no comma lists) and RD12 (markers alone on a line, outside fences) were checked against both records, and no cite or marker of this pair breaks them, so the markers are unchanged. Record pass 4: go-shared's Amendment R is accepted *[record pass 5: wrong; it is `proposed` again after its own record pass 3 (AR15) and expected to be accepted after its record pass 4; the rules below are read from its rows as they stand]* *[Coordinator, 2026-12-17, at acceptance: go-shared's Amendment R was accepted after its record pass 4 and committed and pushed as go-shared `313ca28`; P0 reads that status line and pins P3d's commit when it exists.]*; its names-table rules (AR6) are met: the header is exact, each Symbol cell lists code spans separated by a comma and one space, no (Package, Symbol) is on two rows, and every phase named is a `### Pn.` heading of the PLAN, which g10 names beside the MADR (C81) | the symbol mode at P0 with `--built P0` and at each later step 0 | on a scratch copy, with `--built P0`: the Defects table's cites of the branch-only `runBatch` moved out of their `938fd19` region fail; `Tree.Admit` taken out of the names table and cited outside a region fails. Record pass 4: the second plant names `CheckBudget` with its file `subagent/budget.go`, since with the new `Tree` row a member `Tree.Admit` with no row of its own follows `Tree`'s and is skipped before P1, not failed; each run passes `--repo self=` and names the PLAN beside the MADR's copy (PLAN P0 step 3; go-shared C81, C82) | P0 and each phase |
| S3 | how a phase's Files list is derived | decided | from `gopls references` over every symbol the phase changes, at record time and again at the phase's step 0; a file outside the list stops the phase before code | the scan's output against the PLAN's list, recorded at step 0 | a Files list missing one caller fails the comparison on a scratch copy | P0 and each phase |
| S4 | how a plant is judged | decided | it passes when its own row's test fails; other failing tests are listed, never a stop; plants target one transition of `Next` or one run-goroutine step | the plant runner's output per row | none: a rule | every phase |
| S5 | goroutine and timer tests | decided | `testing/synctest` (already in use: `acpserver/retrycause_test.go`, `acpserver/coalesce_test.go`) or the tree's named hooks; no sleep decides; `-race -count=50` with `GOMAXPROCS=2` on the Linux machine and this macOS machine | the race gate's exit per host | none: a rule | every phase with goroutine or timer tests (g4), from P1 |
| S6 | a third build pass of one phase | decided | a record failure: stop and prompt | none: a rule | none | every phase |

#### A. Admission (Phase A, the parent's loop goroutine)

| Row | Condition | Status | Outcome | Test | Plant | Phase |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| A1 | a valid call, a slot free | decided | node `Admitted`; spawn entry; goroutine started; committed; background returns the start text naming the id | `TestAdmit_0089/slot_free`; `TestMinionSpawn_0089/background_start_text` | PLA1: the node registered after the goroutine starts | P1, P3 |
| A2 | every slot of the level taken, its queue below n | decided | node `Queued`; spawn entry written; progress `Queued` (0076 R474) | `TestAdmit_0089/queued`; `TestMinionQueued_0089/progress_queued` | PLA2: `Queued` not set | P1, P6 |
| A3 | slots and queue full | decided | 0076 R140's refusal text with the configured numbers; nothing written; no node | `TestAdmit_0089/queue_full_refused`; `TestPoolAdmit_0076/admit_refuses_at_once` (built); `TestMinionPool_0089/queue_full_refused` (wired: no spawn entry, no node) *(2026-12-22, BR47, "Add both as recommended (Recommended)": the wired leg's "no node", which BR25 moved to P4, asserts that `Tree.Lookup` finds no node for the refused id)* | PLA3: refused after the spawn entry *(2026-12-22, BR47: PLA3 run again in P4, and PLA14 on the wired leg)* | P1, P3, P4 |
| A4 | an unknown agent or an unbuilt field | decided | refused before admission, listing the agents (0076 R12), or "not built yet" | `TestMinionTool_0076/unknown_agent`; `TestMinionTool_0089/unbuilt_fields_refused` | PLA4: falls back to `general` | P3 |
| A5 | depth past `subagents.maxDepth` | decided | refused "Minion depth limit reached. Do the task yourself."; at the limit the tool is not offered (0076 R32) | `TestAdmit_0089/depth_refused`; `TestMinionDepth_0089/offered_below_limit`, `…/withheld_at_limit` | PLA5: depth 3 admitted | P1, P6 |
| A6 | the budget reached | decided | refused with 0076 R152's text (the branch's `subagent.CheckBudget`), naming unpriced runs *(2026-12-21, BR4: the spend counted includes every run ended in this session, not only the live nodes and the roll-ups read at open)* | `TestAdmit_0089/budget_refused`; *(2026-12-21, BR4)* `TestAdmit_0089/budget_ended_counted` (leg "ended run still counted": a budget of $1, m1 spends $1.50, m2 refused; after m1 ends, m3 still refused at $1.50); `TestMinionBudget_0089/refuses_new`, `…/running_finish`, `…/unpriced_counted` | PLA6: the check skipped; *(2026-12-21, BR4)* PLA6b: `Tree.End` does not add the run's spend to `rolled` | P1, P6 |
| A7 | the tree `closing` | decided | refused "The session is closing; no minion can start."; nothing written | `TestAdmit_0089/closing_refused` (`Shutdown`, then `Admit`) | PLA7: `Admit` does not check `closing` (the test is sequential, so moving the read outside `Tree.mu`, pass 1's plant, could not fail it; the race between the two is L4's, held by PLL4) | P1 |
| A8 | the parent node `Stopping` or past `Running` | decided | refused "This minion is stopping; it cannot start minions." *(2026-12-22, BR43: a parent the tree does not hold, a minion opened outside a run or one whose run has ended, is refused the same way, as `Tree.parentOf` built it in P1; four kept `_0076` legs give such a parent a stand-in node, and the outcome is unchanged)* | `TestAdmit_0089/parent_stopping_refused` | PLA8: the parent's mark ignored | P1 |
| A9 | the spawn-entry append fails | decided | `Guard.Drop`: place released, node removed, `done` closed; the call fails with the append's error *(2026-12-22, BR32: on the foreground path too, where no session is opened before the spawn, so R375's leg keeps only the append's error)* | `TestMinionSpawn_0089/spawn_append_fails` (a memory store that fails the append) | PLA9: `Drop` skipped (the pool count stays 1) | P4 (the wired tree; pass 1 had P3, before the tree exists) |
| A10 | the call's context already ended | decided | refused before admission; nothing written | `TestMinionSpawn_0089/ctx_done_refused` | PLA10: admitted with a dead context | P3 |
| A11 | several minion calls in one reply | decided (0076 O6) | each `Start` in call order on the loop goroutine (approval, admission, entry); waits together; `ToolEnd` as each ends; results in call order | `TestBatch_0089/starts_in_order`, `…/waits_together` (a barrier), `…/results_in_call_order` | PLA11a: starts on separate goroutines; PLA11b: waits run one after another | P6 |
| A12 | a sibling's start is refused | decided (0076 R31) | the others proceed; its result is the refusal | `TestBatch_0089/one_refused` | PLA12: the first refusal ends the batch | P6 |
| A13 | the parent's log sealed | decided | refused as A7 | `TestMinionSpawn_0089/sealed_parent_refused` | PLA13: admitted, then the entry fails | P5 |
| A14 | spawns admitted at once from several parents (the root's loop and depth-1 loops) | decided | `Tree.mu` serialises admission: never more than n running and n queued per level, ids unique, and at every hook the tree's nodes per level equal the pool's running plus queued | `TestAdmit_0089/concurrent_parents` (race, 50 parents over a full queue; the count invariant asserted at each hook and at the end) | PLA14: the node registered before `Pool.Admit` and left registered when `Pool.Admit` refuses (pass 1's plant, the place taken outside `Tree.mu`, cannot fail the test, because `Pool.mu` alone keeps the pool's counts right; this plant breaks the invariant the test asserts) | P1 |
| A15 | the id | decided (0076 R124) | chosen at admission, before the slot, by `Agent.newID` | `TestMinionBackground_0076/queued_start_has_id` | as 0076 PLB3 | P3 |
| A16 | a model missing, unusable or not allowed | decided (0076 R6 to R9, built) | refused before admission with 0076's texts | `TestResolve_0076/unknown`, `…/unusable`, `…/not_allowed`, `…/no_tools_model` | as 0076 PL6 to PL9 | built; run in P3 |
| A17 | the guard's hand-off (MR5, "Commit the guard first (Recommended)") | decided | `Guard.Commit` runs before the `go` statement; nothing can fail between them; a `Drop` after `Commit` does nothing, so no error or panic path closes `done` or frees the place under a live goroutine | `TestAdmit_0089/drop_after_commit_noop` (core: `done` open, the place held); `TestMinionSpawn_0089/commit_before_go` (wired: an error injected at hook `beforeCommit` drops the node and no run goroutine starts; a panic injected at hook `afterCommit` leaves the run's `done` to its owner, closed once) *(2026-12-22, BR35: restated to the hooks P1 built, `Hooks.BeforeCommit` returning nothing and `Hooks.AfterCommit` running inside `Guard.Commit` before the `go` statement: at `BeforeCommit` the test drops the spawn's guard, so `Commit` returns nil, no run goroutine starts, the place is given back, the node removed and its `done` closed; at `AfterCommit` it asserts the node committed and a `Drop` there doing nothing, its `done` open and its place held, and the owner then ends it once)* | PLA17a: `Drop` acts after `Commit` (core); PLA17b: the `go` statement before `Commit`, pass 1's order (wired: the run starts, then `Drop` closes `done` under it; the test sees a started run after a drop, or a double close) | P1, P4 |

#### B. The run's machine (the run goroutine)

| Row | Condition | Status | Outcome | Test | Plant | Phase |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| B1 | `Queued`, slot granted | decided | `Opening` | `TestNext_0089/queued_slot` | PLB1: `Queued` to `Running` | P1 |
| B2 | `Queued`, cancelled (any cause) | decided | `Ending`, then `Ended` by cause; end entry, a roll-up of nothing; no session, no file *(2026-12-21, BR8: its place given back once: a wait for the slot that ended on the cancel gave it back, and `Tree.End`'s removal does not give it back again)* | `TestNext_0089/queued_cancel`; *(2026-12-21, BR8)* `TestTreeAPI_0089/give_back_once`; `TestMinionQueued_0089/cancelled_never_opens` *(2026-12-22, BR46, "Wire Tree.Stop now": this outcome is built in P4 for one path, a `session/cancel` naming a queued or admitted run's id (L25), through `Tree.Stop(id, CauseUser)` and the run's own cancel; this row's own test and plant stay P5's)* | PLB2: opens before checking the cause; *(2026-12-21)* as BR8's PLBR8c | P1, P5 |
| B3 | `Opening`, opened | decided | `Running`; background writes `gobble.minion_opened`; spec announces first (F2) | `TestNext_0089/opening_ok`; `TestMinionRun_0089/opened_entry` | PLB3: `gobble.minion_opened` before the session exists | P1, P3 |
| B4 | `Opening`, open fails (file, provider) | decided | `Ending`: `failed` with the error; report; `done` closed *(2026-12-21, BR19: in P3 this holds for a background run, a guard held by PLB4 on that path; a foreground start keeps the base's order and `Start`'s synchronous refusal in P3, and its half moves to P4 with A9 and A17)* | `TestMinionRun_0089/open_fails` | PLB4: `done` left open on this path | P3 |
| B5 | `Opening`, cancelled | decided | `Ending` by cause; a half-made file closed and rolled up | `TestMinionRun_0089/cancel_while_opening` (hook `beforeOpen`) | PLB5: the file left open | P5 |
| B6 | `Running`, `end_turn` | decided | `completed` | `TestMinionResult_0076/completed` | as 0076 | P3 |
| B7 | `Running`, `max_tokens` | decided | `completed` with "The reply was cut at the model's output limit." (0076 R151) | `TestMinionResult_0076/cut_at_output_limit` | as 0076 | P3 |
| B8 | `Running`, the tool-call cap | decided | as H5: `limited` | as H5 | as H5 | P6 |
| B9 | `Running`, `MaxCalls` | decided (0076 R151) | `limited`, `max_turn_requests` | `TestMinionRun_0089/max_calls_limited` | PLB9: `MaxCalls` mapped to `completed` in `settle` | P3 |
| B10 | `Running`, a refusal | decided | `failed` "The model refused to continue." | `TestMinionResult_0076/refused` | as 0076 | P3 |
| B11 | `Running`, a provider error after retries | decided | `failed` with gobble's error text | `TestMinionResult_0076/failed` | as 0076 | P3 |
| B12 | `Running`, its stop signal closed with `CauseUser`, `CauseTurn`, `CauseHalt` or `CauseParentEnded` (record pass 4: the cause is read from the signal, MR14) | decided | the stop cancels the run's context after the close; the turn returns cancelled; the run reads the cause from its signal; `cancelled` | `TestNext_0089/running_cancel`; `TestMinionRun_0089/cancel_cancelled` | PLB12: the status read from the stop reason, not the cause | P1, P5 |
| B13 | `Running`, cancelled with `CauseClose` or `CauseExit` | decided | `interrupted` | `TestMinionRun_0089/close_interrupted` | PLB13: `cancelled` written | P5 |
| B14 | a panic in the minion's turn | decided | recovered at the run goroutine's top; `failed` "internal error", stack logged; end written; the process lives (goose `b7ebec5` `subagent_handler.rs`: a join error becomes `Failed`) *(2026-12-21, BR18: a foreground turn runs on its short turn goroutine (BR17), which recovers its own panic, releases its claim and hands the value and stack to the run goroutine as the turn's result; the deferred writes go through `minionRun.claim` until P5)* *(2026-12-22, BR18's dated note: the turn goroutine logs its panic's value and stack itself, once, and hands only the value over, so a panic after the run's cancel, which no one reads, is still logged; BR29: a panic in the end's writes is recovered there, once)* | `TestMinionRun_0089/panic_recovered` (a panicking fake tool) | PLB14: no `recover` | P3 |
| B15 | a permission call pending at cancel | decided (0076 R127) | it returns on the run's context; spec: the SDK sends `$/cancel_request`; a late answer saves no rule or grant | `TestMinionQuestion_0076/late_always_after_cancel` | as 0076 PLI4 | P5 |
| B16 | `Ending` with children still running | decided | `Stop` each with `CauseParentEnded`; wait for their `done` or the tree's `abandon`. Record pass 5 (MR15): on every path the run ends, a panic in `Ending` and B30's `defer` included, and always before its own node's context is cancelled (path 15) | `TestNext_0089/ending_joins`; `TestMinionDepth2_0089/parent_ending_joins_children` (from record pass 5 it also asserts at hook `onStop` that each child's signal is closed with `CauseParentEnded` while the child's context has not ended) | PLB16: the roll-up written before the join; PLB16b (record pass 5, path 13's own): `Ending` cancels each child's node context instead of calling `Tree.Stop` (the `onStop` assertion finds no `CauseParentEnded`) | P1, P5 |
| B17 | `Ending`, the parent's log sealed | decided | writes refused and logged; reconcile ends it later (E1) | `TestMinionRun_0089/sealed_parent_refused` | PLB17: the append made past the seal | P5 |
| B18 | `Ending`, the roll-up or end append fails | decided | logged; `done` still closed; the next live prompt reconciles it (`interrupted`, or its report's status) | `TestMinionRun_0089/end_append_fails` | PLB18: `done` not closed on this path | P5 |
| B19 | `Ending`, the background report append fails | decided | the report is delivered live through the inbox and a warning logged; roll-up and end still written | `TestMinionRun_0089/report_append_fails` | PLB19: the inbox not fed | P5 |
| B20 | `Ending`, the slot | decided | held until the end entries are written or refused, then released at `Ended` *(2026-12-22, BR34: from P4, not P5, no claimant gives a run's slot back early: the place returns at `Tree.End`, after the turn's real end; this row's own test and plant stay P5's)* | `TestMinionPool_0089/slot_held_until_end` | PLB20: released at `Ending`'s start | P5 |
| B21 | a second cancel cause | decided (where the cause lives, record pass 4, MR14) | the cause is recorded on the run's stop signal, under the signal's own lock: the channel closes once, at the first close, and the cause is ranked, so the highest cause recorded before `Ending` decides the status (`CauseExit` over `CauseClose` over `CauseTurn`, `CauseUser` and `CauseHalt`, which rank together, over `CauseParentEnded`; among equals the first recorded stays); the owner freezes the signal at `Ending`'s entry and later causes are ignored. With MR1 the user's causes are recorded only by `Agent.Cancel` and `Agent.cancelTurn`, so a close alone never records `CauseTurn` | `TestNext_0089/cause_precedence` (a table of pairs, each closed on one `StopSignal`: the channel closed at the first, the cause by rank); `TestMinionRun_0089/turn_cancel_then_close_interrupted` | PLB21: first cause wins (the first close decides the cause as well as the channel) | P1, P5 |
| B22 | `completed` with no reply text | decided | the report's status line reads "The minion ended without a reply." | `TestReport_0089/empty_completed` | PLB22: the line omitted | P3 |
| B23 | a stuck provider (a stream that stalls) | decided; out of scope for a wall clock (0076 R79) | the run stays `Running`; the user's cancel or a close ends it; past a close's deadline it is abandoned (L3) | `TestMinionRun_0089/stalled_stream_cancelled` (a script that blocks until its context ends) | PLB23: the model call's context detached from the run's | P5 |
| B24 | a 429 in a minion's call | decided | the provider's own retry, inside the provider before the turn sees a failure (`llm/provider/provider.go` `New` wraps it in `llmprovider.WithStreamRetry`), with the parent's retry settings (0076 R73, R358); each retry reaches the stream as an `llm.ProviderRetry`, which sets H1's cooldown for other sessions as it happens (MR7); after the retries `failed` with gobble's error text | `TestMinionRun_0089/rate_limited_retries` (a scripted provider that emits a server-directed `rate_limited` `llm.ProviderRetry`, then succeeds) | PLB24: the minion's retry settings defaulted | P7 |
| B25 | a deaf tool process (a shell ignoring SIGTERM) | decided (0087 R7, R26, R27 as built in its P1) | Unix: the ladder's SIGTERM, SIGCONT, grace, SIGKILL ends the tree; Windows: the job is terminated; the call returns; the run ends by cause | `TestMinionCancelEndsToolTree_0089` on this macOS machine, the Linux machine and the Windows laptop | PLB25: the tool's context detached from the run's | P5 |
| B26 | a deaf in-process tool (a `Run` that never returns, 0087 R15's hung mount) | decided | the run stays `Running`; the turn's cancel wait is bounded (T4); at a close it is abandoned (L3) | `TestMinionClose_0089/deaf_tool_abandoned` (a fake tool that ignores its context) | as L3 | P5 |
| B27 | a minion's MCP call deaf after its cancel | decided (0087 R11) | after `killGrace` the server is stopped: the root's shared server, so siblings' calls on it fail too; its next use is as after any server exit | `TestMinionMCPStop_0089/shared_server_stopped` | PLB27: the stop skipped for a shared manager | P5 |
| B28 | a cancel while `Admitted`, before the goroutine reaches `Opening` | decided | the goroutine sees the cause first; `Ending` with no session or file; end by cause | `TestMinionRun_0089/cancel_before_open` (hook `afterAdmit`) | PLB28: opens regardless | P5 |
| B29 | cancelled after the minion file exists but before `Running` | decided | the file closed and sealed; roll-up of the file; end by cause | `TestMinionRun_0089/cancel_after_file` (hook `afterOpen`) | PLB29: no roll-up | P5 |
| B30 | a panic in `Opening` or in `Ending` (MR6, "Write only what's missing (Recommended)") | decided | the owner marks each entry in the node's `written` as it lands (opened, roll-up, end, report) *(2026-12-21, BR14, "On minionTask now, Node in P4 (Recommended)": in P3, which makes no node, the written set is held by the run's `minionTask`, with unexported typed constants in `acpserver`; P4 moves it onto `Node.written`; the outcome is unchanged)*; the top-level `defer` recovers the panic into `failed` "internal error", logs the stack and writes only the entries `written` lacks, in their order, then closes `done` once; never a second roll-up or end. Record pass 5 (MR15): before it writes, the `defer` runs B16 as `Ending` does, `Tree.Stop(child, CauseParentEnded)` on each live child and the join of each child's `done` or the tree's `abandon`, and only after the writes cancels its node's context and closes `done` (path 15), so a child's end precedes this run's roll-up (E8) and no child's context ends while its signal is open *(2026-12-22, BR29: in P3 a panic inside those writes, or inside the normal path's end writes after its own claim, is recovered by the writes' one guard, logged once and never re-entered; the entries that did not land are named in a warning, for the reconcile after the process ends)* | `TestMinionRun_0089/panic_per_step` (a memory store that panics at one step per leg: after the opened entry, after the roll-up, after the end, after the report; each leg asserts every entry once and `done` closed); from record pass 5 its leg `at_ending_entry_with_live_child` (a depth-1 run with a depth-2 child whose tool blocks until its context ends; a panic injected at hook `atEnding`, new at record pass 5, at `Ending`'s entry after `Freeze` and before the join: `onStop` records `CauseParentEnded` on the child while the depth-1 node's context has not ended; the child ends `cancelled` and its end precedes the depth-1 roll-up in the depth-1 file; the depth-1 run ends `failed` "internal error", each entry once, `done` closed once) | PLB30: the `defer` writes every entry, ignoring `written` (a second roll-up in the roll-up leg); PLB30b (record pass 5): the `defer` writes the missing entries and cancels the node's context without stopping or joining the children, pass 4's B30 (the new leg sees the depth-1 roll-up before the child's end, and no `CauseParentEnded` at `onStop`) | P3 (`Opening`), P5 (`Ending`), P6 (the leg with a live child, which needs depth 2) |
| B31 | a minion's run and its session's turn claim (the review's follow-up) | decided | the run goroutine calls `claimTurn` on its own session before `runTurn` and releases it at its end, so every check of a running turn (`liveSession.cancel` set: a second prompt, fork and clone refused, `set_session_name`'s rule) sees a minion's turn as it sees a root's *(2026-12-21, BR17 and BR25: the claim is made by `Agent.claimMinionTurn` on the caller's goroutine and released when `runTurn` returns, not at the run's end; at HEAD the one check of a running turn is `liveSession.cancel` (`claimTurn` refuses a second prompt; `Agent.Cancel` reaches the turn through it), so the outcome is: an outer `session/cancel` naming the minion's id ends its turn `cancelled`, and a second direct turn on it is refused "a prompt is already running")* | `TestMinionRun_0089/claims_its_turn` (while the minion runs, a request on its id that needs an idle session is refused as for a root; after its end, served) *(2026-12-21, BR25: its legs `outer_cancel_reaches_turn` and `second_turn_refused`)* | PLB31: the claim skipped | P3 |
| B32 | a run's stop signal (record pass 4, MR14, "One per-run stop signal, then fix all (Recommended)") | decided | one `StopSignal` per minion run (its node's) and per root turn (`Tree.BeginTurn`; `claimTurn` calls it only for a root, only after its claim has succeeded under `Agent.mu` (record pass 5, MR15), and a minion's claimed turn, B31, reads its node's signal); `StopSignal.Close` records the cause, then closes the channel, under the signal's own leaf lock; first close wins for the channel, B21's ranking for the cause; `Freeze` at `Ending`'s entry. `Tree.Stop(id, c)` closes the node's signal and each descendant's, then cancels the node; `Tree.Stop` of the root's id closes the current turn's signal and every node's and marks no root; `Shutdown` closes the root's turn signal and every node's, then cancels each node and the tree's context; `BeginTurn` on a closing tree returns a signal already closed with the shutdown's cause, so a turn begun after a close is stopped from its start | `TestStopSignal_0089` (core; legs `first_close_wins` (two closes: one channel close, `Close` true once), `ranked_cause`, `frozen_at_ending`, `cascade_to_children` (a depth-1 node and its depth-2 child: `Stop` of depth-1 closes both, with the cause, before either context ends, asserted at hook `onStop` and by each context's `Err` being nil at that hook), `root_stop_closes_turn` (`Stop` of the root's id: the turn signal and every node's closed; the root not `Stopping`), `shutdown_closes_first` (at hook `onStop` no node's context and not the tree's has ended), `begin_turn_after_shutdown`) | PLB32a: `Stop` cancels the descendants' contexts but closes only the named node's signal (`cascade_to_children` sees depth-2's signal open); PLB32b: `Shutdown` cancels the tree's context before closing the signals (`shutdown_closes_first` sees an ended context at `onStop`); PLB32c: `BeginTurn` on a closing tree returns an open signal (`begin_turn_after_shutdown`) | P1 |

#### T. The parent's turn

| Row | Condition | Status | Outcome | Test | Plant | Phase |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| T1 | the turn would end with runs outstanding | decided (0076 Q1, R83) | it waits with no model call; the wait's interrupt is the turn's stop signal (MR14). A dropped connection with no `session/close` while it waits (record pass 4): the input wrapper's `Agent.endConnection` shuts the root's tree with `CauseExit`, which closes the turn's signal, so the wait returns at once, before the SDK ends the turn's context, and its runs end `interrupted` (T14 `input_end`). *(Retired at record pass 4: pass 3 held the wait until the SDK cancelled the turn's context, at most 5 s after the input's end, so `Serve` returned up to 5 s later.)* Not reachable from gobble's CLI, which sends `session/close` before `Conn.Close` | `TestMinionDelivery_0076/turn_waits` | as 0076 PL83a | P3 |
| T2 | a report arrives while the turn runs (parent busy) | decided (R83, R138) | taken at the next steering poll; held past the next compaction | `TestMinionDelivery_0076/steer_mid_turn`, `…/report_during_compaction` | as 0076 | P3 |
| T3 | an error, limit or refusal while runs go on | decided (Q13, R98, R418) | the response held until they end | `TestMinionLifecycle_0076/error_end_holds_response` | as 0076 PL98a | P3 |
| T4 | the root's turn's context ends while it owns runs (MR1, "User cancel only via Agent.Cancel (Recommended)") | decided (Q2, R147, R419's wait; rewritten by MR1; its wait rule by MR13, record pass 3, and by MR14, record pass 4) | **The rule (record pass 4, MR14).** The SDK cancels the turn's context under its own `AgentSideConnection.mu` before it calls `Agent.Cancel` (or `CloseSession`) with that lock released (acp-go-sdk2 `v1.38.0` `agent_gen.go` `AgentSideConnection.handle`, the cancel and close cases), so the turn can see its context end before `Agent.Cancel` has run. A context's end therefore decides nothing: every wait of the turn reads the root's turn signal (`Tree.BeginTurn`, made by `claimTurn`) as its only interrupt, and acts on the cause recorded there, so the outcome is the same for every scheduling. Every path that ends the turn's context closes that signal, before the context ends or after it, and the section "The stop signal" lists each with its row; this row holds the four triggers' outcomes. By trigger: **`session/cancel`**: `Agent.Cancel`'s `Tree.Stop(root, CauseTurn)` closes the turn's signal and every run's; the turn drains, waiting for the runs' `done` within `closeWait` (ended at once if `inputEnded` closes, L22); their held calls completed `cancelled`; the response `cancelled`, with `_meta.gobble.heldOutcome` when one was held; the runs end `cancelled`. **`session/close`**: `closeSessionOn`'s `Shutdown(CauseClose)` closes the turn's signal with `CauseClose`; no user cancel is recorded, so the turn stops and waits for no run; the runs end `interrupted`. **A dropped connection** (the input ends with runs going): the input wrapper's `Agent.endConnection` shuts the tree with `CauseExit` before the SDK ends the context; the turn stops and waits for no run; `interrupted`. **`Agent.Close`** (app exit with a turn under way): `Shutdown(CauseExit)`; as the dropped connection; `interrupted`. *(Retired at record pass 4, kept as written: "when the turn's context ends, the turn waits for the first of `userCancel` (closed by `Agent.Cancel`), its tree's `Tree.Closing` (closed by the first `Shutdown`) and `inputEnded`, and acts on that signal alone, so the outcome is the same for every scheduling; every context end is followed by one of them (`Serve` calls `Agent.Close` once `ServeAgent` returns)". The delta check after pass 3 found `$/cancel_request` followed by none of them.)* | `TestMinionLifecycle_0089/cancel_by_trigger` with legs `session_cancel`, `session_close`, `connection_dropped`, `agent_close` (each asserts every run's end status and cause, at hooks `beforeTurn`, `afterTurn` and `beforeEnd` of the run, and every `Tree.Stop` and `Shutdown` cause recorded at hook `onStop`: no `CauseTurn` or `CauseUser` unless `Agent.Cancel` ran) and the held legs `session_cancel_held` and `session_close_held` (hook `beforeCancel`, at `Agent.Cancel`'s entry, or `beforeClose`, at `closeSessionOn`'s entry, holds the call after the SDK has cancelled the context; the test waits with `synctest.Wait` until the turn is durably blocked, asserts that no response is sent, no stop is recorded at `onStop` and no run has ended, then releases the hook and asserts the unheld leg's outcome); `…/cancel_bounded`, `…/cancel_while_held` | PLT4a: the turn stops its runs with `CauseTurn` whenever its context ends (pass 1's `AfterFunc` on the request context). Record pass 3 chose to assert each stop's cause at `onStop` over holding `Shutdown` at a hook: the `session_close` leg now fails on the planted `Tree.Stop(CauseTurn)` itself, recorded with no `Agent.Cancel` before it, whatever the run's final status; pass 2 read the status alone, which B21's ranking of the close's `CauseClose` kept `interrupted` unless the run reached `Ending` first, and holding `Shutdown` would still read the plant through that ranking. PLT4b: no bound. PLT4c: the turn decides on its context's end alone, returning at once and waiting for no run while its signal is still open (the `session_cancel_held` leg sees a response sent while `Agent.Cancel` is held) | P5 |
| T5 | a foreground wait whose call's context ends (MR1) | decided (rewritten by MR1; its wait rule by MR13, record pass 3, and by MR14, record pass 4) | T4's rule (record pass 4, MR14): the wait's object is the run's `done` and its only interrupt is the waiting run's own stop signal (the root's turn signal, or a depth-1 minion's node's when it waits on a depth-2 run); the call's context's end decides nothing. By cause: **a cancel cause** (`session/cancel`, `CauseTurn`; `CauseUser` when the user cancelled the waiting minion; `CauseHalt` when a halt stopped it; `CauseParentEnded`): the stop that closed the waiting run's signal closed the waited run's too (`Tree.Stop`'s cascade, B32); the wait drains, waiting for its `done` within `closeWait` (ended at once if `inputEnded` closes), and returns the cancelled report. **A close cause** (`session/close`, a dropped connection, `Agent.Close`: `CauseClose`, `CauseExit`): the wait returns at once with the call's context error; the run, stopped by `Shutdown`, ends `interrupted`. T6's halt ends no wait's context: it stops the batch's foreground runs, and each wait returns when its run's `done` closes (record pass 4: T5 and T6 now agree; pass 3's T5 had the stop first and T6 the context cancel first). *(Retired at record pass 4, kept as written: "when the call's context ends, the wait waits for the first of the parent session's `userCancel`, its tree's `Tree.Closing` and `inputEnded`". For a depth-1 minion's wait on a depth-2 run after its root's cancel, none of the three closed: the delta check after pass 3, item 1(b).)* | `TestMinionForeground_0089/wait_by_trigger` with legs `session_cancel`, `session_close`, `connection_dropped`, `agent_close` (each asserting every stop's cause at hook `onStop`, as T4) and the held legs `session_cancel_held` (hook `beforeCancel` holds `Agent.Cancel` after the SDK has cancelled the context; the wait must still be blocked at the hold, and after release returns the cancelled report) and `session_close_held` (record pass 4, the delta check's follow-up: hook `beforeClose` holds `closeSessionOn` after the SDK has cancelled the context; while held, the wait is blocked, `onStop` has recorded no stop and the run has not ended; after release the wait returns the call's context error and the run ends `interrupted`); the depth-1 wait on a depth-2 run is T14's `cascade_depth2` | PLT5: the wait stops its run with `CauseTurn` on any context end, caught by the `session_close_held` leg at every scheduling (the planted `Tree.Stop(CauseTurn)` is recorded at `onStop` while `closeSessionOn` is held, the run's node still live), and by the unheld `session_close` leg when the wait runs before the node is removed; PLT5b: the wait returns on its call's context end alone while its signal is open (the `session_cancel_held` leg sees the context error, not the cancelled report; the `session_close_held` leg sees the wait return while the close is held) | P5 |
| T6 | a batch's consumer stops (a journal append fails) | decided (fixes D5; its cause changed by MR1; its order by MR14, record pass 4) | the consumer stop calls each started call's `halt` (the `Starter` contract), which for a minion is `Tree.Stop(r, CauseHalt)` on each foreground run `r` of the batch: each records `CauseHalt` on `r`'s signal and its subtree's and closes them, and only then cancels `r`'s context. No wait's context is cancelled: each wait returns when its run's `done` closes, with that run's report, and the batch's join returns when the last does, so a run deaf to its cancel holds the batch as T3 already holds the response, until a user's cancel (the waiting run's signal, then `closeWait`) or a close. The halting run itself is not stopped: its turn is ending on its own error, which decides its outcome (T3 for the root; `failed` with the error for a minion), so its own signal stays open and a later cancel or close still reaches it. Foreground runs end `cancelled`, their reports saying "Stopped because the parent's turn ended with an error."; background runs are untouched; the error response is held per T3. *(Retired at record pass 4, kept as written: "the waits' contexts are cancelled; foreground runs of the batch stop with `CauseHalt`", which put the context cancel first while T5 put the stop first.)* | `TestBatch_0089/consumer_stops` (legs `halt_order`: at hook `onStop`, `CauseHalt` recorded on each foreground run and none on a background run or the halting turn, and no wait has returned and no foreground run's context has ended; `minion_halts_its_batch`: a depth-1 minion whose own batch's consumer stops ends `failed` with its error, not `cancelled`, and its foreground depth-2 run ends `cancelled`) | PLT6: the foreground runs not stopped (their waits hold, `halt_order` sees no `CauseHalt`); PLT6b: the halt closes the halting run's own signal with `CauseHalt` (`minion_halts_its_batch` sees the depth-1 minion end `cancelled`) | P6 |
| T7 | compaction | decided (0076 R28) | the `<minions>` list kept (`minionLines`) | `TestMinionCompactionKeepsIDs_0076` | as 0076 PL28 | P3 |
| T8 | a fork or clone of a session with a running run | decided (0076 R431) | refused, read from the tree (`refuseTracked`) | `TestMinionFork_0089/refused_while_running` | PLT8: the tree not read | P4 |
| T9 | a background report while the parent is idle (between turns) | decided (0076 R130) | it stays pending and enters the next prompt once | `TestMinionReportPersisted_0076/delivered_next_prompt` | as 0076 PLI6a | P5 |
| T10 | a report after the parent closed | decided | only an abandoned run can end then; its writes are refused; reconcile writes `interrupted` and an interrupted report at the parent's next prompt after a reload | `TestMinionClose_0089/report_after_close_reconciled` | PLT10: the report appended to the sealed log | P5 |
| T11 | a run that ends after its turn's cancel response | decided | it writes its own end into the open parent log; its report enters the next prompt, saying it was cancelled by the user *(2026-12-19, pointer: 0087-MADR's R49, ruled "Both: abandoned and late reports (Recommended)", has this late report also carry "its <tool> call `<title>` had not stopped" when a call of the run was `stuck` by 0087's R64; this row's outcome is otherwise unchanged, built in 0087 P5)* | `TestMinionLifecycle_0089/late_end_after_cancel` | PLT11: its end dropped | P5 |
| T12 | the user's `session/cancel`, then the root's close | decided | as B21: a run whose `CauseTurn` (from `Agent.Cancel`) is followed by the close's `CauseClose` before it reaches `Ending` ends `interrupted`; one that reached `Ending` on the cancel first ends `cancelled`; a close alone never records `CauseTurn` (MR1), so the status no longer depends on when the SDK cancels the context | `TestMinionRun_0089/turn_cancel_then_close_interrupted`, `…/turn_cancel_ending_then_close_cancelled` | as B21 | P5 |
| T13 | a new root prompt while runs stopped by the last cancel are still `Stopping` (MR4, "Ignore stopping runs (Recommended)") | decided | the new turn's end-of-turn wait (T1) counts only nodes not `Stopping`; a stopping run's report arrives later as a background result (T2 while the turn runs, T9 between turns), saying it was cancelled by the user | `TestMinionLifecycle_0089/new_prompt_ignores_stopping` (a run whose tool ignores its context, stopped by `session/cancel`; the next prompt's turn ends without waiting on it; its late report enters the prompt after) | PLT13: the wait counts `Stopping` nodes (the second turn stays blocked, which the test sees through `synctest.Wait`) | P5 |
| T14 | every stop path, and every path that ends a turn's or a wait's context (record pass 4, MR14, "One per-run stop signal, then fix all (Recommended)") | decided | each path closes the waiting run's stop signal, with the cause the section "The stop signal" gives it, and the wait acts on that cause alone: `session/cancel` of a root, `CauseTurn` on the turn and every run; `session/cancel` of a minion, `CauseUser` on that run and its subtree only, the root's turn and siblings untouched; a late cancel, every run stopped and no wait left with an object; a client's `$/cancel_request` naming the prompt, `CauseTurn` as `session/cancel` (the reasoning in that section), whether the observer runs before or after `claimTurn` records the request id; `session/close`, `CauseClose`; the input's end, `Serve`'s context's end and the connection's own close, `CauseExit` through `Agent.endConnection`, before or as the SDK ends the context; `Agent.Close`, `CauseExit`; a root's cancel reaching a depth-1 minion that waits on a depth-2 run, both closed by the cascade, depth-1's wait draining and returning the cancelled report; T6's halt, `CauseHalt` on the foreground runs and their subtrees. Record pass 5 (MR15): a second prompt on a session whose turn runs is refused by `claimTurn`'s claim before any `Tree` method, so the running turn's signal stays the current one and a later `session/cancel` still closes it; a `session/cancel` handled between the claim and the turn's signal reaches it through `liveSession.cancelEarly`; a `$/cancel_request` is matched to a live turn by `requestKey`, so an id the client spells differently from the prompt's still stops it, and one received after the prompt's release, when `turnReq` is cleared, stops nothing; the watcher reads the `Done` of the connection `SetAgentConnection` stored, and `Serve` joins it before `Agent.Close`; a root published after `Agent.endConnection` is shut down with `CauseExit` at once | `TestStopPaths_0089`: a root turn waiting at T1 on a background minion whose tool blocks until its context ends, unless the leg says otherwise; each leg asserts, with `synctest.Wait` and hook `onStop`, which signals closed with which cause, that the waiting turn or wait returned, and the response and run statuses. Legs: `session_cancel`; `minion_cancel`; `late_cancel` (hook `beforeClaim` holds the prompt before `claimTurn` while `session/cancel` is handled); `cancel_request` (the client sends `$/cancel_request` for the prompt's id while the turn waits); `cancel_request_before_claim` (hook `beforeClaim` holds the prompt while the `$/cancel_request` is handled and the observer has run); `session_close`; `agent_close` (an `Agent.Close` with no `Serve`); `input_end` (the turn returns before the SDK ends its context: the fake clock reads less than 5 s after the input's end); `serve_context_ends`; `connection_closed` (the agent side's connection closed locally through `export_test.go`); `cascade_depth2` (a depth-1 foreground minion waiting on a depth-2 foreground run; the root's `session/cancel`); `halt` (a depth-1 foreground minion of a halted batch, itself waiting on a depth-2 run). Record pass 5 (MR15) adds, each in P5 over `Serve` with an in-process pipe: `refused_prompt_then_cancel` (while the turn waits, a second `session/prompt` on the session is refused "a prompt is already running"; then `session/cancel`: `onStop` records `CauseTurn` on the first turn's signal, the turn drains and answers `cancelled`); `second_prompt_refused` (the same refusal, then the test releases the minion's tool: the first turn takes the report and answers `end_turn`, not `cancelled`, and `onStop` records no stop); `cancel_between_claim_and_begin` (hook `afterClaim`, between `claimTurn`'s claim and `Tree.BeginTurn`, holds the prompt while `session/cancel` is handled; after release `onStop` records `CauseTurn` on the signal `BeginTurn` made, and the turn answers `cancelled`); `cancel_request_after_turn` (a turn ends while its background minion runs on; the client then sends `$/cancel_request` naming that prompt's id: `onStop` records no stop and the minion goes on to its own end); `cancel_request_respelled_id` (the prompt is sent with id `7` and the cancel names `7.0`, and a second case `"a"` and `"a"`: the SDK cancels the prompt, and the turn's signal closes with `CauseTurn`); `serve_joins_watcher` (the input ends and `Serve`'s context never does; hook `watcherWoke` holds the watcher after it wakes on `Done`; while it holds, hook `beforeAgentClose`, at `Agent.Close`'s entry, has not fired and `Serve` has not returned; after release both happen, in that order); `root_opened_after_input_end` (hook `beforePublish`, at `newSessionOn`'s publish, holds a `session/new` received before the input's end until `endConnection` has run; after release `onStop` records `CauseExit` on the new root's tree, and a prompt on it received before the end answers with its `minion` call refused as A7) | one plant per leg, each caught on its own leg: PLT14a: `Agent.Cancel` of a root stops the runs but leaves the turn's signal open (`session_cancel`: the turn stays blocked); PLT14b: `Agent.Cancel` of a minion's id stops its whole tree (`minion_cancel`: a sibling stopped); PLT14c: `Agent.Cancel` with no turn claimed returns before stopping the session's runs (`late_cancel`: the turn's T1 wait holds a run that is not `Stopping`); PLT14d: `Serve` passes no observer (`cancel_request`: the turn stays blocked); PLT14e: `claimTurn` does not read its context's cause (`cancel_request_before_claim`: the turn stays blocked); PLT14f: `Shutdown` closes every node's signal but not the root's turn signal (`session_close`: the turn stays blocked); PLT14g: `Agent.Close` calls `Shutdown(CauseClose)` (`agent_close`: `onStop` records `CauseClose`); PLT14h: the input wrapper closes `inputEnded` but does not call `Agent.endConnection` (`input_end`: the turn returns only when the SDK ends its context, 5 s on the fake clock); PLT14i: the watcher reads only the connection's `Done` (`serve_context_ends`: the turn holds until `ServeAgent`'s bound); PLT14j: the watcher reads only `Serve`'s context (`connection_closed`: the turn holds until `Agent.Close`); PLT14k: `Tree.Stop`'s cascade cancels the descendants' contexts without closing their signals (`cascade_depth2`: depth-1's wait stays blocked and depth-1 does not end within `closeWait`); PLT14l: the halt cancels the foreground runs' contexts without closing their signals (`halt`: the halted depth-1 minion's wait on its depth-2 run stays blocked). Record pass 5 (MR15): PLT14m: `claimTurn` calls `Tree.BeginTurn` before its claim, pass 4's order, and the refusal calls `EndTurn` (`refused_prompt_then_cancel`: the first turn's signal stays open and the turn stays blocked after `session/cancel`); PLT14r: `Serve` passes no `acp.WithPromptOverlapPolicy`, so the SDK's default, `PromptOverlapSupersede`, applies (`second_prompt_refused`: the SDK cancels the first prompt's context with `acp.ErrPromptCancelled` and answers it `cancelled`); PLT14n: `claimTurn`'s second section ignores `cancelEarly` (`cancel_between_claim_and_begin`: `onStop` records no close of the new turn's signal); PLT14o: the release leaves `turnReq` set (`cancel_request_after_turn`: `onStop` records `CauseTurn` and the background minion ends `cancelled`); PLT14p: the observer compares the ids' bytes as sent (`cancel_request_respelled_id`: the turn stays blocked); PLT14q: `Serve` calls `Agent.Close` without waiting for the watcher (`serve_joins_watcher`: `beforeAgentClose` fires while `watcherWoke` holds); PLT14s: the publish does not read `inputEnded` (`root_opened_after_input_end`: no `CauseExit` on the new root's tree, and its `minion` call is admitted) | P5, P6 (`cascade_depth2` and `halt`, which need depth 2 and batches) |

#### L. Close and exit

| Row | Condition | Status | Outcome | Test | Plant | Phase |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| L1 | `session/close`, the tree idle | decided | closes as today | `TestMinionClose_0089/idle` | PLL1: the tree left open | P5 |
| L2 | `session/close`, runs end within the deadline | decided | each writes `interrupted` itself, a depth-2 end before its depth-1 roll-up by structure; log and MCP closed | `TestMinionClose_0089/within_deadline`, `…/depth2_before_depth1_rollup` | PLL2: the root log closed before the wait | P5 |
| L3 | `session/close`, a run deaf past the deadline (K6) | decided | abandoned: logged by id; `abandon` closed; the root's log sealed, and each abandoned node's own log sealed (RS5), so every log it would write to refuses its writes (K6); MCP per L13; reconciled at the next live prompt *(2026-12-19, pointer: 0087-MADR's R49, ruled "Both: abandoned and late reports (Recommended)", takes this row's abandonment log line in place of 0076's R419 expiry warning, naming a call 0087's R64 calls `stuck`, and has the reconciled report in this process (L14) carry "its <tool> call `<title>` had not stopped"; this row's outcome is unchanged, built in 0087 P5)* | `TestMinionClose_0089/deaf_tool_abandoned` (returns by the deadline; the abandoned run's own file unchanged after the deadline; one end entry per spawn after reconcile) | PLL3a: the wait unbounded; PLL3b: no seal check; PLL3c: the abandoned node's own log left unsealed | P5 |
| L4 | a `minion` call racing `session/close` (spawn during close) | decided | before the fence: admitted, in the snapshot, waited for; after: refused (A7); no third case | `TestMinionClose_0089/spawn_races_close` (hooks `afterAdmit`, `beforeEntry`; `-race -count=50`) | PLL4: `closing` set after the snapshot *(2026-12-21, BR1, "Stand-in now, PLL4 in P5 (Recommended)": PLL4 is P5's, on the wired test, where `Shutdown` has hooks; P1's core leg, `TestTree_0089/shutdown_fence`, takes the stand-in PLL4x: `Admit` reads `closing` before it takes `Tree.mu`, caught under `-race`)* | P1, P5 |
| L5 | `Agent.Close` during a `session/close` (both closes at once) | decided (its mechanism named at record pass 3) | `Agent.Close` reaches the root through `Agent.closingRoots`, which holds it from the close's step (1) (L26), so both call `Shutdown` on its tree (idempotent: the same snapshot); both wait on the same `done`s; `Tree.Wait` closes `abandon` once; each log, and each root's MCP servers, closed once | `TestMinionClose_0089/two_closers` (legs: `Agent.Close` started at each hook of a `session/close`, `beforeClose`, `afterRemove` (after step (1), before `Shutdown`), during the wait and after it; in each, once `Agent.Close` returns, every run of the root has ended or is abandoned, its log is closed once, and `onStop` shows the root reached by `Agent.Close`) | PLL5: the once-guard removed; PLL5b: `Agent.Close` swaps `Agent.sessions` only, not `Agent.closingRoots` (the `afterRemove` leg: `Agent.Close` returns while the root's runs go on and its log is open) | P5 |
| L6 | `Agent.Close` with many roots (app exit) | decided | every tree shut down at once; one deadline for all, `exitWait` (L21); runs write `interrupted`; abandoned ones reconciled next process | `TestAgentClose_0089/many_roots_one_deadline` | PLL6: one deadline per root in turn | P5 |
| L7 | a depth-1 run ends with depth-2 children queued | decided | the queued children end `cancelled` without opening (B2) | `TestMinionDepth2_0089/queued_children_cancelled` | PLL7: they open after the parent ended | P6 |
| L8 | a client request naming a minion id (spec or guessed) | decided (0076 A4, R148, R431) | the seven of R148 refused `-32602` "a minion's session"; `session/cancel` stops it (`Agent.Cancel`, `CauseUser`); every other request, `_gobble/*` included, is served for the minion found through the roots' trees *(2026-12-22, BR42, restated: every other request is served for the minion found by `Agent.sessionFor` (BR38), except the five `_gobble/*` methods the scope table makes root-only (BR39, BR40), refused `-32602` with R431's text "session X is a minion: reach it through its parent", and the queue group refused once the minion's run has ended (BR41))* | `TestMinionClientLimits_0089` (a table over every method gobble serves) *(2026-12-22, BR42: the table's `_gobble/*` legs follow the scope table: the five root-only methods refused, the fifteen others served on a live minion, fork and clone refused "in progress" while it runs (T8))* | PLL8a: `session/prompt` served; PLL8b: `_gobble/steer` refused *(2026-12-22, BR42, restated: PLL8b: `extSession` refuses every minion id whatever the scope table says, so `_gobble/steer` and every root-or-minion leg see a refusal; the opposite direction is BR39's PLBR39b)* | P4 |
| L9 | a client names an unknown or ended minion id *(2026-12-22, BR38, restated: an unknown or closed minion id; an ended minion not yet closed is reachable through its root's holder)* | decided | `-32602` "unknown session" | `TestMinionClientLimits_0089/unknown_id` *(2026-12-22, BR38: legs `never_opened` and `closed`, a minion closed by `Agent.closeMinion`)* *(2026-12-22, P5 pass 3, BR61d: from P5 the `closed` leg's minion is closed by its root's `session/close`, `Agent.closeMinion` being deleted)* | PLL9: an ended run's node still found *(2026-12-22, BR38, restated: PLL9: `Agent.closeMinion` leaves the minion in its root's holder, so a closed minion is still found (the `closed` leg sees it served))* *(2026-12-22, P5 pass 3, BR61d: in P5 PLL9 is PLBR55b, the root's close leaving its minions in `liveSession.minions`)* | P4 |
| L10 | the process killed (a crash) | decided | spawns without ends; reconciled at the next live prompt (E1); a load writes nothing (R67) | `TestMinionReconcile_0089/after_crash` (a file written as a killed process leaves it) | PLL10: reconcile at load | P5 |
| L11 | a close during a spawn (between `Admit` and `Commit`) | decided | the node is in the snapshot; its goroutine, when it starts, sees the cause and ends without opening; if `Drop` runs instead, it closes `done` | `TestMinionClose_0089/close_during_spawn` (hooks `afterAdmit`, `beforeEntry`, `afterEntry`) | PLL11: `Drop` leaves `done` open | P5 |
| L12 | parent cancel versus close | decided | as B21 and T12 | as B21 | as B21 | P5 |
| L13 | the root's MCP servers with abandoned runs | decided (replaces 0076 R365) | closed by the tree's drain hook, run by the last owner to end on a goroutine of its own, never under `Tree.mu` and never on the SDK's reader (record pass 5, MR15), or at `Agent.Close`, once (L24); `Agent.Close` reaches such a root because it stays in `Agent.closingRoots` until its tree drains (L26, record pass 4) | `TestMinionClose_0089/mcp_after_drain`, `TestAgentClose_0089/mcp_of_undrained_tree` | PLL13: MCP closed at the deadline under an abandoned run | P5 |
| L14 | a closed root loaded again in this process while an abandoned run of it still runs | decided | reconcile skips a spawn whose run is in `Agent.abandoned`; its end is reconciled at the first prompt after it ends; it never writes into the new session's log | `TestMinionReconcile_0089/abandoned_still_running` | PLL14: reconcile writes while it runs | P5 |
| L15 | `Agent.Close`'s result with an abandoned run | decided (the A43 review's case 5) | only log-close errors; no ladder error | `TestAgentClose_0089/abandoned_returns_nil` | PLL15: an abandoned run reported as an error | P5 |
| L16 | a minion's own close (its `Ending`) | decided | its log sealed and closed after its writes into its parent's, through `closeLive`'s steps as L23 says; its terminals released (0076 R21, R465) *(2026-12-22, BR55, "Readable until closed (Recommended)": the own close leaves the minion's session in its root's `liveSession.minions`, so the ended minion stays readable, its log sealed and closed, until its root's close or `Agent.Close` (BR38))* | `TestMinionRun_0089/own_log_sealed`, `TestMinionForwardsFS_0076` | PLL16: its log left open | P5 |
| L17 | tool process trees at a close, Unix and Windows | decided for the ladder (0087 P1); out of scope for scopes (0087 P2) | a run's tool calls end through the ladder by OS (B25); 0087's `StopAll` per scope, deepest first, after the tree's wait, is 0087's (its follow-up) | as B25 | as B25 | P5 |
| L18 | the root's turn at close | decided | the SDK cancels it; the close waits for its `idle` within the same deadline (0076 R421's one deadline); the turn itself stops no run (T4's `session_close` leg) | `TestMinionClose_0089/root_turn_and_runs_one_deadline` | PLL18: two deadlines | P5 |
| L19 | a close while a spec client's announcement or update is being sent | decided | the run's sends fail or are dropped once the peer is gone; the run goes on and ends by cause | `TestMinionClose_0089/send_after_peer_gone` | PLL19: a send failure ends the run `failed` | P11 |
| L20 | an abandoned run's update or question after its root closed (0076 R409) | decided | an update is dropped; a question is answered `cancelled` without being sent (its context has ended) | `TestMinionClose_0089/abandoned_run_sends_dropped` | PLL20: the question sent to the client | P5 |
| L21 | the exit deadline (MR2, "One exit deadline (Recommended)") | decided | `Agent.Close` waits for every tree within one exit deadline, `exitWait` (1.5 s), shorter than the runner's grace (`acpclient/conn.go` `Start` gives `agentproc.InProcess` a `Grace` of `closeTimeout / 2`, 2.5 s), so with a deaf run `Serve` returns inside the runner's first step and gobble's CLI's `Conn.Close` returns nil, never `agentproc.ErrTerminated`, `ErrKilled` or `ErrAbandoned`; print mode's own bound on `session/close` (`internal/cli/print.go` `closeWait`, 2 s) stays, and the close's server-side wait ends when the input does (L22) | `TestCLIExit_0089/deaf_minion_closes_clean` (gobble's CLI agent started through `acpclient.Start` with a minion whose tool ignores its context: `Conn.Close` returns nil within `closeTimeout`; synctest); `…/print_mode_close` (the same through print mode's close path) | PLL21: `Agent.Close` waits `closeWait` (5 s), the review's case 2 (`Conn.Close` returns an error wrapping `agentproc.ErrKilled` or `ErrAbandoned`) | P5 |
| L22 | a `session/close` or a cancelled turn's wait under way when the connection's input ends (MR2) | decided (its mechanism named at record pass 3; the stop added at record pass 4) | `Serve` wraps its input; at its end of file or read error `Agent.endConnection` closes `inputEnded` once, and each such wait returns at once; it also shuts every root's tree with `CauseExit` (MR14), which closes every signal, so a run not yet in `Ending` takes `CauseExit` by B21's ranking. A `session/close` whose wait ends so stops after its step (3): it abandons nothing and closes nothing, and its root stays in `Agent.closingRoots` (L26); `Serve` calls `Agent.Close` once `ServeAgent` returns, which takes the root from that set, waits for its snapshot within `exitWait`, abandons the runs still going, then seals and closes the root's log and MCP servers. A cancelled turn's wait returns; its runs, already stopped with `CauseTurn`, are reached by `Agent.Close` through their root in `Agent.sessions`. Nothing else changes at the input's end. *(Record pass 4: beside the drains, the input's end now also stops every run, through `Agent.endConnection` (MR14; T14 `input_end`); pass 3's "Nothing else changes" is kept as written.)* | `TestMinionClose_0089/close_wait_skipped_at_input_end` (the input closed while the close's wait holds two runs, one deaf and one whose tool the test releases inside `exitWait`: the handler returns before `exitWait` begins; then `Agent.Close` returns nil within `exitWait`, the released run wrote its own `interrupted` end, the deaf one is abandoned, and the root's log is sealed and closed once), `TestMinionLifecycle_0089/cancel_wait_skipped_at_input_end` (the same for a cancelled turn's wait) | PLL22: the waits read only their contexts (the handler holds its 5 s; the CLI test of L21 fails too, listed); PLL22b: the close abandons its nodes at once when its wait ends at the input's end, pass 2's step (4) (the released run is abandoned and writes no end) | P5 |
| L23 | the steps of a minion's own close (the review's follow-up) | decided | at its `Ending`, after its writes into its parent's file, the run calls `Agent.closeLiveKeep` with keep: its discovery and its title end, its MCP servers stay (they are its root's), its sealed log closes, as a root's close does through `closeLive` *(2026-12-22, BR55: unlike a root's close, it does not take the session out of its root's `liveSession.minions`; reads of it are served until its root's close or `Agent.Close`, and write nothing)* | `TestMinionRun_0089/own_close_ends_discovery_and_title` (the minion's discovery watcher and title job ended; the root's MCP server still answers) | PLL23: `closeLive` without keep (the root's MCP server stopped by a minion's end) | P5 |
| L24 | a root's MCP servers closed by both the drain hook and `Agent.Close` (the review's follow-up) | decided | one once-guard per root closes its MCP servers once, whichever runs first, as L5's guard closes each log once | `TestAgentClose_0089/mcp_closed_once` (a counting manager; the drain hook and `Agent.Close` both reached) | PLL24: the MCP once-guard removed (two closes counted) | P5 |
| L25 | a client request or a new session naming a queued or admitted minion's id, which has a node but no session yet (the review's follow-up) | decided | the lookup finds the node: the seven of R148 refused as L8; `session/cancel` stops it (`CauseUser`, B2); every other request `-32602` "the minion has not started"; `newSessionOn` and `open` (load) refuse an id any root's tree holds, so no session can take a minion's id once minions leave `Agent.sessions` | `TestMinionClientLimits_0089/queued_id` (legs: a method of R148, `session/cancel`, `_gobble/get_session_stats`, `session/load` of the id) *(2026-12-22, BR46, "Wire Tree.Stop now": the `session/cancel` leg asserts at hook `onStop` that `Tree.Stop` recorded `CauseUser` on the queued id's signal, and B2's outcome: an end `cancelled`, a roll-up of nothing, no session, no file; `Agent.Cancel` calls `Tree.Stop(id, CauseUser)`, then cancels the run through its binding)* | PLL25 *(2026-12-22, BR46: and PLBR46, `Tree.Stop` skipped)*: `Agent.sessionFor` skips nodes without a session (the load leg opens the minion's id) | P4 |
| L26 | the roots whose `session/close` is under way, which step (1) takes out of `Agent.sessions` (the delta check's item 3, record pass 3; its key and its removal rewritten at record pass 4, MR14) | decided | `Agent.closingRoots`, a map from the closing root's `*liveSession` to its close's entry (two marks, `done` and `drained`), guarded by `Agent.mu`. **Added** by `closeSessionOn`'s step (1), in the same critical section that takes the root out of `Agent.sessions`, so no moment exists at which a closing root is in neither. The key is the session, not its id: a root reloaded once step (5) has released its file's lock (`session/jsonl/store.go` `Store.Open`) is a new `*liveSession`, so a second close of it adds a second entry and never overwrites the first. **Removed** by whichever runs second of the close's step (8), which marks `done`, and the tree's drain hook, which marks `drained` (started by the last owner to end, or by the first `Shutdown` when no node is live; record pass 5, MR15: on a goroutine of its own, after `Tree.mu` is released, so it takes `Agent.mu` under no `Tree.mu` and closes no MCP server on the goroutine that started it, which for `Agent.endConnection` may be the SDK's reader); each deletes only its own entry, by its own key and only when the entry found is its own (compare-and-delete). So a root whose tree has not drained (abandoned runs) stays in the set until it drains, and `Agent.Close` reaches it, closing its MCP servers "at `Agent.Close`" as L13 and L24 say. Never removed by a close whose wait ended at the input's end (L22), which runs no step (8). **Taken whole** by `Agent.Close`, which swaps it with `Agent.sessions` for empty maps under `Agent.mu` and shuts down every root of both; a step (8) or drain hook after the swap finds no entry of its own and does nothing. `Agent.sessionFor` and the id guard of L25 do not read it: a closing root takes no requests. *(Retired at record pass 4: pass 3's map from root id to `liveSession`, removed by step (8) alone.)* | `TestAgentClose_0089/closing_roots` (legs: `during_close`, `Agent.Close` while a `session/close` holds at hook `afterRemove`: `onStop` records `CauseExit` for the root's runs, and `Agent.Close` returns with each ended or abandoned; `after_close`, a completed `session/close` with a drained tree leaves the set empty; `given_over`, the input ended during the close's wait: the root stays in the set until `Agent.Close` takes it; `undrained_stays`, a run deaf past the close's deadline is abandoned: after the close returns the root is still in the set, and `Agent.Close` closes its MCP servers once (a counting manager); `drained_later`, the abandoned run is released after the close: its drain hook takes the root out and closes its MCP servers, and a later `Agent.Close` does not close them again; `reload_then_close`, a first close held at hook `afterSeal` (after step (5)), the root loaded again and closed by a second close held at `afterRemove`, then the first released: after the first close's step (8) the set still holds the second close's entry, and an `Agent.Close` then reaches the reloaded root; `drain_off_reader` (record pass 5, MR15: a root with no live run whose `session/close` holds at hook `afterRemove`, after step (1) and before its `Shutdown`; the input then ends, so the input wrapper's `Agent.endConnection`, on the SDK's reader, makes the tree's first `Shutdown`, which finds no node live and starts the drain hook; hook `onDrain` holds the hook: `endConnection` returns and the reader reads on to the input's end while it holds; once released, the drain hook marks the close's entry drained and the root's MCP servers are closed once, counted by a counting manager)) | PLL26a: the root added to `Agent.closingRoots` after `Shutdown`, outside step (1)'s critical section (the `during_close` leg: `Agent.Close` misses the root); PLL26b: step (8) skipped (the `after_close` leg finds the root still in the set); PLL26c: step (8) deletes its entry whether or not the tree has drained, pass 3's rule (the `undrained_stays` leg: `Agent.Close` closes no MCP server of the root); PLL26d: the set keyed by id and step (1) assigning (the `reload_then_close` leg: the first close's step (8) deletes the second close's entry, and `Agent.Close` misses the reloaded root); PLL26e (record pass 5): the drain hook called inline by its starter, pass 4's wording (the `drain_off_reader` leg: `Agent.endConnection` does not return while `onDrain` holds, so the reader stops) | P5 |

#### E. Persistence and reconcile

| Row | Condition | Status | Outcome | Test | Plant | Phase |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| E1 | a spawn without an end, no live node, no abandoned run, its file present | decided (0076 R131, R380) | at the next live prompt: rolled up from its file, ended `interrupted` (or its report's status) | `TestMinionRollUp_0076/interrupted_reconciled` | as 0076 PLI6b | P5 |
| E2 | a spawn without an end and no file (queued when killed) | decided | a roll-up of nothing; `interrupted` | `TestMinionReconcile_0089/no_file` | PLE2: skipped | P5 |
| E3 | a depth-1 file with an unended depth-2 spawn | decided | the depth-2 reconciled into the depth-1 file first, then the depth-1 | `TestMinionReconcile_0089/recursive` | PLE3: depth-1 first | P5 |
| E4 | undelivered reports at load | decided (0076 R130) | seeded into the inbox (`seedReports`) | `TestMinionReportPersisted_0076/delivered_once` | as 0076 | P5 |
| E5 | a file `v0.13.0` wrote | decided | read unchanged; formats kept | `TestMinionEntries_0089/v0_13_0_file` (a golden file) | PLE5: an entry type renamed | P5 |
| E6 | `/usage` while runs go | decided (0076 R70, R447) | minions nested; `stopping` while `Stopping` or `Ending` *(2026-12-22, BR34: until P5, also while a claimant's mark (R447) is set, since a claim-marked run is still `Running` in the tree and nothing sets `Stopping` before P5)* *(2026-12-22, BR45, "Narrow 'stopping' (Recommended)": ~~`stopping` while `Stopping` or `Ending`~~ `stopping` only while the node is `Stopping`, or while it is in `Ending` and its end is not yet written (`Tree.Written` lacks `WrittenEnd`), or while the run's mark is set (R447's claimant, R465's bound); past its end's write a run shows its end's status, and a background run's owner calls `Tree.End` where the untrack runs, after `afterRunEnd`, so R447's `usageOwnEndNotStopping` holds)* | `TestMinionUsageLine_0089/stopping_from_tree` (a run held in `Ending` at hook `beforeEnd`) *(2026-12-22, BR37: the hook is `Agent.beforeMinionEnd`, at the run's `Ending` entry on its run goroutine)* *(2026-12-22, BR45: and the leg `end_written_shows_status`, a background run held at hook `afterRunEnd`: its node found in `Ending`, its line `completed`)* | PLE6: state from the file only *(2026-12-22, BR45: and PLBR45a, PLBR45b)* | P4 |
| E7 | entry order: the spawn entry before any minion file | decided (fixes 0076's orphan file) | Phase A writes the spawn before Phase B opens *(2026-12-21, BR19: in P3 a guard on the background path, where the base already writes the spawn first, held by PLE7 there; a foreground start keeps the base's open-then-spawn order in P3, R375 and R374's legs unchanged, and its half moves to P4 with A9 and A17)* | `TestMinionRun_0089/open_fails` asserts the spawn and a `failed` end | PLE7: the spawn written after the open | P3 |
| E8 | a depth-2 end before its depth-1 roll-up | decided | by structure (B16) | `TestMinionClose_0089/depth2_before_depth1_rollup` | as B16 | P5 |
| E9 | an append to a closed log | decided (PR1) | refused by `liveSession.sealed` before `fileLog.Append` *(2026-12-22, BR60, "Store refuses after close (Recommended)": and an append already past that check when the log closes is refused by `fileLog.Append` itself, through `fileLog.closed`, so a closed log is never reopened or created)* | `TestSealedLog_0089/append_after_close_refused` | PLE9: the seal check removed (the probe's unlocked write reappears) | P5 |
| E10 | the roll-up of a reconciled or late run | decided (0076 R380) | estimated from its file; unknown cost marked, never zero | `TestMinionRollUp_0076/unknown` | as 0076 | P5 |

#### F. Projection to the client

| Row | Condition | Status | Outcome | Test | Plant | Phase |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| F1 | a client without `subagents` | decided (0076 R58, R91) | the parent's call open with the last five step titles; `Queued`; `[agent]` questions; no minion id on the wire | `TestMinionFallback_0076`, `…/background_call_open` | as 0076 PL58, PL91 | P3 |
| F2 | spec, a spawn | decided (0076 R57, R125 restated) | `subagent_update` before any traffic naming the child, then `ToolSessionRef` on the parent's call; by construction, no frames held | `TestMinionSpecMode_0089/announce_first` (the first frame naming the child is its announcement) | PLF2: the first update sent before the announcement | P11 |
| F3 | spec, the child's updates after the parent's response | decided | sent: the child's traffic is its own session's | `TestMinionSpecMode_0089/after_parent_response` | PLF3: dropped once the parent's `out` is sealed | P11 |
| F4 | spec, an end | decided (R151, R287, R149) | `idle` with the stop reason; `error` and `_meta.gobble.error` when it failed | `TestMinionSpecMode_0076/stop_reasons`, `…/error_state` | as 0076 PLA7, PLA5 | P11 |
| F5 | spec, `session/load` of a parent | decided (A2, R146) | ancestors announced first; each child's history replayed; finished ones `idle`; recorded requests never resent; nothing written | `TestMinionReplay_0076`, `…/child_history_replayed` | as 0076 PL67, PLA2b | P13 |
| F6 | the announcement's send fails | decided | the run goes on; logged | `TestMinionSpecMode_0089/announce_send_fails` | PLF6: the run fails | P11 |
| F7 | spec, `session/cancel` on a minion | decided (0076 R60; MR1) | `Agent.Cancel` finds it through `Agent.sessionFor` and stops it alone (`CauseUser`), `idle` `cancelled`; parent and siblings run on; `_gobble/cancel_minion` for a queued, never-announced minion calls `Agent.Cancel` with its id | `TestMinionCancelOne_0076`; `TestMinionSpecMode_0089/cancel_minion_extension` | as 0076 PL60; PLF7: the extension's handler cancels the node's context directly, bypassing `Agent.Cancel` (the test asserts the node's recorded cause, `CauseUser`, and the report's "Cancelled by the user.") | P11 |
| F8 | spec, `session/list` | decided (0076 R65) | minions omitted | `TestMinionHiddenFromList_0076` | as 0076 PL65 | P4 |
| F9 | gobble's CLI without `subagents` (print mode; every mode before P12) | decided (0076 R62) | fallback | `TestCLIMinionFallback_0089` | PLF9: print mode advertises | P12 |
| F10 | gobble's CLI with `subagents` (P12, line mode) | decided (0076 R62, R99 to R102) | spec mode; minions drawn as indented blocks | 0076's `TestCLIMinionBlock_0076` family | as 0076 PL62 | P12 |
| F11 | spec, which updates are forwarded | decided (0076 A6, R150) | 0076 R150's list; commands dropped; config single-valued | `TestMinionSpecMode_0076/forwarded_kinds` | as 0076 PLA6a to PLA6d | P11 |
| F12 | spec, a minion waiting on a permission request or a question (MR8, "Show requires_action (Recommended)") | decided (0076 R86, carried) | `subagent_update` on the parent session with `state` `requires_action` (acp-go-sdk2 `v1.38.0` `types_gen.go` `StateUpdateRequiresAction`) when the request is sent, and `running` again when it is answered or cancelled; a request answered by the root's grants without asking sends neither | `TestMinionSpecMode_0089/requires_action_while_asking` (the update order: `running`, `requires_action`, the request under the minion's id, the answer, `running`; and a granted leg with no `requires_action`) | PLF12: no state update while asking (the minion stays `running`) | P11 |

#### G. Questions and permissions

| Row | Condition | Status | Outcome | Test | Plant | Phase |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| G1 | a minion's permission request, fallback | decided (0076 R48, R86, Q182) | under the root's id, titled with the `[agent]` prefix, `_meta.gobble.minion`, through the root's gate by direct call; 0086's queue from its P2 | `TestMinionQuestion_0076/fallback`, `…/fallback_one_at_a_time` | as 0076 PL48, PL86b | P3 |
| G2 | a minion's permission request at a spec client (MR3, "As it stands (Recommended)") | decided (0076 Q4 option 2 and R86; 0086 Q3 "R86 stands" (I16), BD12, M18, Y18; closes OQ1) | the root's rules and session grants are checked first (G10; 0086 BD10's grant check, which 0086 builds); a request they answer is not sent; one beyond them is sent at once under the minion's own session id, each in parallel with other minions' (no root gate), with `_meta.gobble.prompt` once 0086 offers it; the minion shows `requires_action` while it waits (F12); "always" saved on the root (G3) | `TestMinionQuestion_0076/spec_parallel` (0076's R86 test); `TestMinionQuestion_0089/spec_grant_checked_first` | as 0076 PL86a (spec mode serialised); PLG2: sent before the grant check (a granted request reaches the client) | P11 |
| G3 | an "always" answer | decided (0076 R47) | saved on the root with the `[agent]` prefix | `TestMinionSharedRules_0076` | as 0076 PL47 | P3 |
| G4 | a deny | decided | the minion's tool call fails and the minion decides; siblings are never halted (Claude Code issue 2148) | `TestMinionQuestion_0089/deny_fails_call_only` | PLG4: a deny cancels the run | P3 |
| G5 | a minion's `ask_user` (0086) | decided by 0086 BD11 | through the root's queue, priority clamped; after 0086 P5 | 0086's tests | 0086's plants | 0086 |
| G6 | permission in each mode | decided (0076 R46, R51, A36) | the minion's mode is the stricter of the parent's at spawn and the definition's; plan read-only; bypass only when the parent was in bypass; fixed for its life | `TestMinionCeiling_0076` (a table over parent mode × definition mode) | as 0076 PL46 | P3 |
| G7 | print mode, or a client with no permission handler | decided (0076 R49) | refused, as today | `TestMinionQuestion_0076/print` | as 0076 PL49 | P3 |
| G8 | several minions ask at once | decided (0076 Q4, R86; spec confirmed by MR3) | fallback: one at a time, first come first served; spec: at once, each under its minion's id (G2) | `TestMinionQuestion_0076/fallback_one_at_a_time`; spec: `TestMinionQuestion_0076/spec_parallel` | as 0076 PL86b; spec as 0076 PL86a | P3 (fallback), P11 (spec) |
| G9 | a minion's question while the parent's response is held | decided (0076 Q13) | forwarded | `TestMinionLifecycle_0076/question_while_held` | as 0076 PL98c | P3 |
| G10 | the root's session grants | decided (0076 A14, R160) | read live at each decision; turn grants not inherited; never past the ceiling | `TestMinionGrants_0076/session_inherited`, `…/turn_not_inherited`, `…/never_past_ceiling` | as 0076 PLA14a, PLA14b | P3 |
| G11 | a question pending when the root closes or the app exits | decided | the run's context ends; the call returns; no rule saved; the run ends `interrupted` | `TestMinionClose_0089/question_pending_at_close` | PLG11: the question outlives the close | P5 |

#### H. Limits and provider pressure

| Row | Condition | Status | Outcome | Test | Plant | Phase |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| H1 | a server-directed rate limit on provider p, in any session (K7; MR7, "The in-provider retry event (Recommended)") | decided | the gate wrapping p's stream sets p's cooldown from an `llm.ProviderRetry` with `ServerDirected` and `Kind` `rate_limited` as it passes (its `RetryAfter`), and from a final error matching `llm.ErrRateLimited` whose `*llm.APIError` carries `RetryAfter` or `ResetAt`; every other session's next turn or compaction call to p waits until it passes, on its own context; title calls are not held; `llm/provider` is unchanged and `acpserver` names only `llm` types (`internal/archtest/check.go` `checkRule4`) | `TestProviderGate_0089/cooldown_from_retry_event` (synctest: session A's stream emits the retry event mid-call; session B's next call waits for it, before A's call ends); `…/cooldown_from_final_error`; `make archtest` | PLH1a: the cooldown kept per session; PLH1b: the retry event ignored, so only a final error sets it (the first leg's call B goes at once) | P7 |
| H2 | `subagents.providerConcurrency` (K7) | decided | 0 is none (default); n caps minions' concurrent calls per provider; roots never counted; global-only | `TestProviderGate_0089/cap_minions_only`, `TestSubagentSettings_0089/provider_concurrency_global_only` | PLH2: a root's call counted | P7 |
| H3 | the closing call fails | decided (PR2) | `limited`, with the last text and the status line | `TestToolCallCap_0089/closing_call_fails` | PLH3: `failed` | P6 |
| H4 | settings keys for unbuilt features | decided by K9 | as K9 | as K9 | as K9 | P6 |
| H5 | the call past `MaxToolCalls` (50) | decided (0076 Q8, I1, R90, R141) | refused with R90's text; the run waits for its own minions without a model call; one closing call with the tools declared and tool choice `none`; `limited` | `TestToolCallCap_0089/refused_text`, `…/waits_for_its_minions`, `…/closing_call_tools_declared` (request capture per adapter) | PLH5: the tools stripped from the closing call | P6 |
| H6 | `MaxCalls` (100) | decided | the backstop; `limited` | as B9 | as B9 | P3 |
| H7 | a cooldown longer than the session's `llm.Retry.MaxDelay` | decided | not held; the call goes and fails as today | `TestProviderGate_0089/long_wait_not_held` | PLH7: held for hours | P7 |
| H8 | the cooldown's key | decided | gobble's provider id; `llmprovider.Limit` states no narrower scope | `TestProviderGate_0089/keyed_by_provider` | PLH8: keyed by session | P7 |
| H9 | the budget under concurrent admissions | decided | spend counted under `Tree.mu` from `rolled` and running nodes' `spent`; unpriced runs counted apart (R152) *(2026-12-21, BR4: `rolled` is the roll-ups read from the root's file at open and, added under `Tree.mu` by `Tree.End`, the spend of each run ended in this session; "read from the root's file at open" alone, here and in BR3, was incomplete)* | `TestAdmit_0089/budget_concurrent` | PLH9: spend read outside the lock | P1 |
| H10 | depth past the limit | decided | as A5 | as A5 | as A5 | P6 |
| H11 | cap overflow | decided | as A3 | as A3 | as A3 | P3 |
| H12 | a queued run's progress | decided (0076 R474) | `Queued` on the parent's call until its slot | as A2 | as A2 | P6 |

#### W. The 0076 Amendment 43 review's five cases, for the new engine

| Row | Condition | Status | Outcome | Test | Plant | Phase |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| W1 | case 1: an open finishing after the close's wait | decided | the node is abandoned; its `gobble.minion_opened`, roll-up and end are refused by the seal; no claimant writes; reconcile writes one end | `TestMinionClose_0089/open_after_deadline` (hook `beforeOpen` held past the deadline) | PLW1: the opened entry appended past the seal | P5 |
| W2 | case 2: two closers' order | decided | as L5, with legs before and after `Agent.Close`'s swap, ordered by hooks | `TestMinionClose_0089/two_closers` | as L5 | P5 |
| W3 | case 3: a plant not caught as written | decided | plants target one transition of `Next` or one run step (S4); every close leg pauses at a named hook. Record pass 5 (MR15): the drain hook is one more hook, `onDrain`, at its entry; it runs on a goroutine of its own that `Tree` starts after releasing `Tree.mu` | the hook table's legs; from record pass 5 `TestTree_0089/hooks_table`'s leg `drain_off_lock` (the drain hook held at `onDrain`: `Tree.mu` is free, read by a `TryLock` through the test's accessor, and the `Shutdown`, or the last owner's end, that started it has returned) | each leg's own plant; PLW3a (record pass 5): `Shutdown` calls the drain hook inline under `Tree.mu`, pass 4's "run … by the first `Shutdown` itself" (the leg's `Shutdown` does not return while `onDrain` holds, and `TryLock` fails) | P1, P5 |
| W4 | case 4: the `liveMCP` race test that could not fail | decided | the MCP failure is made visible after the root's `turnTools` and before the batch; the race test asserts no notice before the batch | as DF1 | as DF1 | P6 |
| W5 | case 5: `Agent.Close` returning `ErrKilled` or `ErrAbandoned` | decided | gone for a minion: no `agentproc`; and for gobble's CLI, whose own runner runs the whole agent, by the exit deadline (L21) | as L15 and L21 | as L15 and L21 | P5 |

#### DF. The defects of `5cc4f77` and the branch

| Row | Condition | Status | Outcome | Test | Plant | Phase |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| DF1 | D1, concurrent `turnTools(parent)` | decided | Phase A runs on the loop goroutine, so one goroutine writes a session's `liveMCP` | `TestBatch_0089/mcp_state_changes_mid_batch` (`-race -count=50`) | PLDF1: Phase A's resolve on a goroutine per call | P6 |
| DF2 | D2, Q222 | decided | the owner closes `done` in its top-level `defer` on every path *(2026-12-21, BR19: in P3 a guard on the background path; the foreground half moves to P4)* | `TestMinionRun_0089/open_fails` asserts a close returns at once | as B4 | P3 |
| DF3 | D3, a reserved open ending `failed` | decided | a run admitted before the fence and cancelled while queued or opening ends by its cause (`interrupted` at a close), never `failed` | `TestMinionClose_0089/queued_at_close_interrupted` | PLDF3: the open's error taken over the cause | P5 |
| DF4 | D4 | decided | as W1 | as W1 | as W1 | P5 |
| DF5 | D5 | decided | as T6 | as T6 | as T6 | P6 |
| DF6 | D6 | decided | as H5 and H3 | as H5 | as H5 | P6 |
| DF7 | D7 | decided | one deadline; abandon (L3) | as L3 | as L3 | P5 |
| DF8 | D8 | decided | gone: no link | `TestNoMinionWire_0089` | as K3 *(2026-12-21, BR25: its own plant, PLDF8, the minion opened through an `agentproc.InProcess` again, caught by the test's `go list` import assertion; the outer-recorder assertion is a guard only)* | P3 |
| DF9 | D9 | decided | as L5 | as L5 | as L5 | P5 |
| DF10 | D10 | decided | the fence (L4) and children before roll-ups (E8) | as L4, E8 | as L4, E8 | P5 |

#### CC. The turn over `clientConn` (a pure refactor)

| Row | Condition | Status | Outcome | Test | Plant | Phase |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| CC1 | the outer turn | decided | byte-identical behaviour; the whole existing suite and goldens pass unchanged | the suite on the three hosts | PLCC1: `runTurn` drops `settleVoice` (caught by the voice tests) | P2 |
| CC2 | the interface | decided | `*acp.AgentSideConnection` satisfies `clientConn` (a compile-time assertion); its method set is exactly the 13 the turn calls | `var _ clientConn = (*acp.AgentSideConnection)(nil)`; `TestClientConnMethods_0089` | ~~PLCC2: a method missing~~ *(2026-12-21, BR12, "Plant an extra method (Recommended)": after the refactor every one of the 13 is called, so a missing method is a compile error and the test never runs)* PLCC2: an extra method `*acp.AgentSideConnection` also has (`Done`) added to `clientConn`, caught by `TestClientConnMethods_0089`'s exact-set check with `[CC2]` | P2 |
| CC3 | `runTurn` with a non-outer connection | decided | every send goes through the given `clientConn` *(2026-12-21, BR11, "Scope CC3 to runTurn's sends (Recommended)": every send `runTurn` makes itself and through what it builds from `cc` (its updates, tools, policy, files and terminal); `startTitle` (`acpserver/title.go`) and `reconcileMinions` (`acpserver/minionroll.go`), which `runTurn` calls, keep `Agent.connOf` until P3 and P6 handle minions; a minion's turn skips the title already (the `runTurn` bullet of "Architecture"))* | `TestRunTurn_0089/sends_through_given_conn` (a recording fake) | PLCC3: `runTurn` reads `Agent.connOf` for one send | P2 |
| CC4 | no connection, once `peer.conn` is an interface (the review's follow-up) | decided | `bind` and `Agent.connOf` store and return an untyped nil `clientConn` when there is no connection, never a typed nil pointer, so each `conn == nil` and `conn != nil` check (`acpserver/notice.go`, `personality.go`, `authsignin.go`, `grants.go`, `modes.go`, `agent.go`, `minionclient.go`) keeps its meaning | `TestClientConn_0089/no_conn_is_nil` (a session on an unbound peer: each checking path takes its no-connection branch, a notice dropped, a permission refused as today) | PLCC4: `connOf` returns `clientConn((*acp.AgentSideConnection)(nil))` | P2 |

#### M. Later feature phases, carried from 0076

| Row | Condition | Status | Outcome | Test | Plant | Phase |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| M1 | models: the short list, `minion_models`, price classes (0076 O2, O3, Q10, A11; R8, R14 to R16, R92, R132, R154 to R157, R273) | decided (carried) | as those rows | their 0076 tests, `_0089` where changed | their 0076 plants | P8 |
| M2 | definitions and `/agents` (0076 O8, A12; R40 to R45, R133, R134, R158's dry run); a malformed definition skipped with a diagnostic (R42); `isolation` and `paths` keys warned "not built" (K4, K9) | decided (carried) | as those rows | their 0076 tests; `TestLoadDefinitions_0089/isolation_warned_not_built` | their 0076 plants; PLM2: `isolation` read as a placement | P9 |
| M3 | offering: the coordinator section and fallback, the description's guidance, the CLI's coded heuristics (0076 R103, R104, R107, R111 to R115, R119 to R122, R164; R121's "One writer per file." with its limits sentence "Limits: 4 running and 4 waiting per level, depth 2, 50 tool calls a minion.") | decided (carried; R229 retired, X4) | whenever `minion` is offered from P10 on, the `<coordinator>` section or its fallback is in the system prompt | `TestMinionOffered_0089/with_coordinator_section`; 0076's `TestCoordinatorSection_0076` and `TestCoordinatorFallback_0076` families | PLM3: offered with no section | P10 |
| M4 | spec mode (0076 O12, A1, A5 to A7; R57, R59, R60, R86, R106, R116, R125, R145, R149 to R151, R287) | decided (carried) | F2 to F7, F11, F12, G2; per-minion cancel | their 0076 tests, `_0089` where changed | their 0076 plants | P11 |
| M5 | the line CLI as a spec client (0076 R62, R99 to R102, R105, R108, R109, R116, R129, R143, R158's reprint, R263, R268's listing) | decided (carried); `/tasks` out of scope (K4) | as those rows | their 0076 tests | their 0076 plants | P12 |
| M6 | resume, steering, restarts, replay (0076 R66, R67, R133, R139, R146, R153, R225, R267, R268; R226 and R227 without their worktree and task halves, which are K4's) | decided (carried) | as those rows; the resume of an ended minion admits a new node under the same id (A rows apply); the resume of a run still stopping is RS1 to RS6's; ownership checked on the file's `ParentSession` (codex commit `01192c6e19`; goose `summon.rs` resume) | their 0076 tests | their 0076 plants | P13 |
| M7 | acceptance | decided | a live run on two providers; docs; `subagents.enabled` defaults to `true` (K5) | `TestLiveMinion_0089` (keys read from the environment by name, never printed) | as K5's PLK5b | P14 |
| M8 | every built 0076 behaviour not retired above | decided | unchanged, held by its `_0076` test, ported in P3 to P5 and run before and after each *(2026-12-22: in P4, five kept legs are restated by ruling, and only those: R327's, R374's and R375's (BR32), and R419's and Q197's `lifecycleExpiryFreesSlot` and R464's second-minion assertion (BR34))* *(2026-12-22, BR43: and the setup, not the assertions, of four more: `TestMinionRollUp_0076/tree` (R68), `TestMinionUsageLine_0076/nested_live` (R384), `TestMinionSharesMCP_0076/abandoned_turn/left_during_parent_close` (R365) and `TestMinionAbortRetry_0076/abort` (R73), whose depth-1 parent gets a stand-in node)* | the `_0076` suite | their 0076 plants where a phase re-runs them | P3, P4, P5 |

#### MR. The owner's rulings on the missing-case review (2026-12-17)

| Row | Condition | Status | Outcome | Test | Plant | Phase |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| MR1 | case 1: `session/close` and a connection's end cancel the prompt's context first | decided: **"User cancel only via Agent.Cancel (Recommended)"** | a run takes `CauseTurn` or `CauseUser` only from `Agent.Cancel` and its body `Agent.cancelTurn` (`session/cancel`, `_gobble/cancel_minion` through `Agent.Cancel`, and a client's `$/cancel_request` through the observer or `claimTurn`; record pass 5 names `Agent.cancelTurn` here); `CauseClose` and `CauseExit` only from `Shutdown`; T6's stop takes `CauseHalt`; as T4, T5, T6, T12, F7, L18; a context's end alone decides nothing (MR13), and every wait reads the waiting run's own stop signal (MR14, T14) *(2026-12-22, BR46, "Wire Tree.Stop now": one path moved to P4, `Agent.Cancel` calling `Tree.Stop(id, CauseUser)` for a queued or admitted run's id with no session (L25); the rest of this row stays P5's)* | as T4 and T5, a leg per trigger: `session/cancel`, `session/close`, a dropped connection, `Agent.Close`, and the held legs | as PLT4a, PLT4b, PLT4c, PLT5, PLT5b | P5 |
| MR2 | case 2: the exit budget of gobble's CLI | decided: **"One exit deadline (Recommended)"** | as L21 and L22: `exitWait`, 1.5 s, below the runner's 2.5 s grace; the waits under way end at the input's end | as L21, L22 | as PLL21, PLL22 | P5 |
| MR3 | OQ1: a minion's permission request at a client with `subagents` | decided: **"As it stands (Recommended)"** | as G2 and G8: under the minion's own id, at once, after the root's grant check, as 0076 Q4 (R86) and 0086 Q3, BD12, M18, Y18 rule; no ruling changes; N13 corrected | as G2 | as G2 | P11 |
| MR4 | case 3: a new prompt while cancelled runs are still stopping | decided: **"Ignore stopping runs (Recommended)"** | as T13 | as T13 | as PLT13 | P5 |
| MR5 | case 4: the guard's hand-off | decided: **"Commit the guard first (Recommended)"** | as A17 | as A17 | as PLA17a, PLA17b | P1, P4 |
| MR6 | case 5: a panic in `Opening` or `Ending` | decided: **"Write only what's missing (Recommended)"** | as B30 | as B30 | as PLB30 | P3, P5 |
| MR7 | case 6: what sets the cooldown | decided: **"The in-provider retry event (Recommended)"** | as H1 and B24; `llm/provider` unchanged; `checkRule4` holds | as H1, B24, and `make archtest` | as PLH1a, PLH1b | P7 |
| MR8 | case 7: spec mode while a minion waits on a question | decided: **"Show requires_action (Recommended)"** | as F12 (0076 R86 carried) | as F12 | as PLF12 | P11 |
| MR9 | case 8: the symbol check at step 0 | decided: **"History at 5cc4f77, new names later (Recommended)"** | as S7, with the history regions and the names table in this record | as S7 | as S7's plant | P0 |
| MR10 | case 9: `resume` of a minion whose abandoned run is still going | decided: **"Evaluate option 3 but include ensuring the original minion is fully stopped and cleaned up"** (the owner's words); its one sub-choice is RS6, ruled by MR12 | as RS1 to RS5 | as RS1 to RS5 | as PLRS1 to PLRS4, PLL3c | P5 (RS5's seal), P13 |
| MR11 | OQ2: where the evidence tools live | decided: **"In go-shared, a mode of check_claims.py"** | as S2; P0 and P1 wait on go-shared's amendment | as S2 | as S2 | P0 |
| MR12 | RS6: what a `resume` does while the original's `done` is open | decided: **"Admit it; queue until the original ends (Recommended)"** | as RS6: admitted at once, shown `Queued` until a slot and the original's full end, then it starts; `Next` gains `PredecessorEnded`, and at record pass 3 the state `AwaitingPredecessor` and the pool's held place (RS7) | as RS6, with the `original_never_ends` leg | as PLRS6a, PLRS6b | P1, P13 |
| MR13 | record pass 3: the delta check's six fixes after pass 2 | decided: **"Pass 3: apply all six as recommended (Recommended)"** | (1) T4 and T5 wait on the first of `userCancel`, `Tree.Closing` and `inputEnded`, with held legs (retired at record pass 4 by MR14; the held legs stay); (2) every stop's cause asserted at `onStop`, so PLT4a and PLT5 fail on their own rows' tests; (3) L26's closing-roots set, named by L5, L22 and the close's steps (3), (4) and (8); (4) RS6's `AwaitingPredecessor`; (5) RS7's held place in `subagent/pool.go`; (6) P4's Files gain `acpserver/minionconn.go` and three `_0076` test files | as T4, T5, L5, L22, L26, RS6, RS7; P4's Files checked by step 0's Files mode | as PLT4a, PLT4c, PLT5, PLT5b, PLL5b, PLL22b, PLL26a, PLL26b, PLRS6a, PLRS6b, PLRS7a, PLRS7b | P1, P4, P5, P13 |
| MR14 | record pass 4: the delta check's fixes after pass 3 | decided: **"One per-run stop signal, then fix all (Recommended)"** | (1) one `StopSignal` per run, the root's turn included, recorded then closed by every stop path, read by every wait as its only interrupt; every path that ends a turn's or a wait's context listed with its row ("The stop signal"); `$/cancel_request` takes `CauseTurn`; (2) `Agent.closingRoots` keyed by `*liveSession`, an entry removed by whichever of step (8) and the drain hook runs second, compare-and-delete; (3) RS7's precondition; the follow-ups (T5's `session_close_held`, RS6's wording, T5 and T6 on the halt's order, P4's `trackedRun` callers, go-shared's consumer items) | as B32, T14, T4, T5, T6, B21, L26, RS7 | as PLB32a to PLB32c, PLT14a to PLT14l, PLT6b, PLL26c, PLL26d | P1, P5, P6 |
| MR15 | record pass 5, the last: the delta check's six fixes after pass 4 and its follow-ups | decided: **"Fix these, my check, then accept (Recommended)"** | (1) `claimTurn` begins the turn's signal only after its claim, and `liveSession.cancelEarly` carries a cancel handled between them; (2) `turnReq` cleared at release, a cancel matching no live turn ignored, ids compared by `requestKey`; (3) the drain hook on a goroutine of its own, after `Tree.mu` is released, never on the reader; (4) on every path a run ends, its children stopped and joined or abandoned before its node's context is cancelled (path 15); (5) the watcher holds the connection `SetAgentConnection` stored and reads its `Done`, and `Serve` joins it before `Agent.Close`; (6) go-shared's Amendment R `proposed` again (S2, S7); the follow-ups: path 4's test, path 13's plant, a root published after the connection's end shut down at once, MR1 naming `Agent.cancelTurn`, path 9's `errUnreadAnswers`. No further record pass: a concurrency window a build finds below this record's stated invariants is caught by that phase's red-first race tests and recorded as a dated deviation; one that breaks a stated invariant or a decided row is a stop (PLAN, "Rules for every phase") | as B16, B30, B32, T14, L13, L26, W3, S2, S7; P0 step 1 reads Amendment R's status before it pins | as PLB16b, PLB30b, PLT14m to PLT14s, PLL26e, PLW3a | P0, P1, P5, P6 |

#### BR. The owner's rulings on P1 pass 1 (2026-12-21)

The PLAN's P1 pass 1 left three deviations (its execution record, "P1, pass 1"); the owner ruled each on 2026-12-21. Each is a row
here; L4's plant cell, the names table and "The run state machine" carry them with dated notes.

| Row | Condition | Status | Outcome | Test | Plant | Phase |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| BR1 | PLL4 (`closing` set after the snapshot) not caught by the core's L4 leg: the window between `Shutdown`'s two sections of `Tree.mu` holds no hook of the core, and `Shutdown` takes the lock again before the admitter it woke can run | decided: **"Stand-in now, PLL4 in P5 (Recommended)"** | P1's L4 plant is the stand-in PLL4x, `Admit` reading `closing` outside `Tree.mu`, caught by the same leg under `-race`; PLL4 moves to P5's wired test, where `Shutdown` has hooks; L4's outcome is unchanged | `TestTree_0089/shutdown_fence` (P1, `-race`); `TestMinionClose_0089/spawn_races_close` (P5) | PLL4x: `Admit` reads `closing` before it takes `Tree.mu` (P1; the race detector's report); PLL4 (P5) | P1, P5 |
| BR2 | P1's Files name `subagent/spec.go` for `Runner`'s doc comment, whose two claims (an in-process ACP connection; R408's context) hold until P3 deletes the link and P5 the claims; step 0's Files mode over `subagent/spec.go` `Runner` names `subagent/run_0076_test.go` and `subagent/tool.go`, outside P1's list | decided: **"Move spec.go to P5 (Recommended)"** | `subagent/spec.go` leaves P1's Files and joins P5's; `Runner`'s comment changes in P5; P1's docs row for it reads `open: moved to P5` | P5's step 0 Files mode over `Runner`, against P5's list | none: a placement | P1, P5 |
| BR3 | the tree's owner-side API (its constructor, the owner's state moves, its end and its spend, the test hooks), which the names table did not list, so pass 1 left it unexported; P1's "queued counts exported", which named no symbol; `Next(Running, Cancelled)`, which B12 decides and "The run state machine" did not list | decided: **"Export them now"** | exported in P1, and only these: `NewRunTree(ctx, TreeConfig) *Tree`; `TreeConfig` (the root's id, the size of each level, `subagents.maxDepth`, `subagents.budget`, the ended runs' roll-ups, the drain hook and the hooks); `Hooks` (`AfterAdmit`, `BeforeCommit`, `AfterCommit` and `OnDrain`, each run with `Tree.mu` free, and `OnStop`, run under it); `Tree.Move` (the owner's step of `Next`, the signal frozen at `Ending`'s entry; an input its state does not take leaves it and is returned); `Tree.End` (from `Ending`: `Ended`, the place given back, the node removed, its context cancelled, `done` closed, the drain hook started when it was the last of a closing tree; from any other state refused, the node untouched); `Tree.SetSpent` (the run's spend so far, which replaces the last); `Pool.Waiters` (the places queued, held ones included, RS7). `Node.written` stays P3's. "The run state machine" gains `Running` + cancelled → `Ending` *(2026-12-21, the review of pass 2: `TreeConfig`'s roll-ups are the ones read at open, and `Tree.End` adds each ended run's spend to them (BR4); `Tree.Move` refuses a move into `Ended` (BR5) and carries out the place effects of "The run state machine" (BR8); `Tree.End`'s refusal from `Ending` names the input (BR6); `Tree.SetSpent` returns an error and refuses a negative, NaN or infinite spend (BR9))* | `TestTreeAPI_0089` (legs `constructor`, `move`, `end`, `set_spent`, `pool_waiters`); B12's `TestNext_0089/running_cancel` | PLBR3a: `NewRunTree` drops `TreeConfig.Hooks`; PLBR3b: `Tree.Move` does not freeze the signal at `Ending`'s entry; PLBR3c: `Tree.End` skips the removal, so the node stays registered and keeps its place; PLBR3d: `Tree.SetSpent` adds to the spend; PLBR3e: `Pool.Waiters` counts only places not held | P1 |

#### BR, continued. The owner's rulings on the review of P1 pass 2 (2026-12-21)

The `code-reviewer` pass (g15) over P1 pass 2 found one blocker, one important finding, a design gap and three minor ones, each shown by a
probe on a scratch copy. The owner ruled them on 2026-12-21, quoted: **"Pass 3: blocker, Move, minors (Recommended)"** (BR4 to BR7),
**"Move performs place effects (Recommended)"** (BR8) and **"Refuse negative/NaN/Inf (Recommended)"** (BR9). P1's third build pass is
owner-ruled (S6; the PLAN's "P1, pass 3"). A6, B2, H9, BR3, "The run state machine" and the names table carry dated notes.

| Row | Condition | Status | Outcome | Test | Plant | Phase |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| BR4 | a run ends after it has spent: `rolled` was set only by `NewRunTree`, and `Tree.End` removed the node with its spend, so the budget forgot it (the review's blocker, A6: a budget of $1, m1 spends $1.50, m2 refused; after m1 ends, m3 admitted) | decided: **"Pass 3: blocker, Move, minors (Recommended)"** | `Tree.End` adds the node's spend, its cost and its unpriced count, to `rolled` under `Tree.mu`, in the same section that removes the node, so no admission sees the run counted twice or not at all; `rolled` is the roll-ups read at open plus every run ended in this session (H9's and BR3's dated notes) | `TestAdmit_0089/budget_ended_counted` (A6's leg "ended run still counted") | PLA6b: `Tree.End` does not add the spend to `rolled` | P1 |
| BR5 | `Tree.Move` given an input whose target is `Ended` (`Ending` + `EndWritten` or `Panicked`): it set `Ended` without the removal, so the node stayed registered, `done` open, the slot held, and `Tree.End` was then refused | decided: **"Pass 3: blocker, Move, minors (Recommended)"** | `Tree.Move` refuses every move whose target is `Ended`, with an error that names the run, the state and the input and says to call `Tree.End`; the node is untouched | `TestTreeAPI_0089/move_refuses_end`; `TestTreeAPI_0089/state_table` (BR7) | PLBR5: `Tree.Move` takes a move into `Ended` | P1 |
| BR6 | `Tree.End` from `Ending` with an input that does not end the run (`ChildrenJoined`, or one `Ending` does not take): the refusal said "cannot end from state Ending", blaming the state | decided: **"Pass 3: blocker, Move, minors (Recommended)"** | from `Ending`, a refusal that names the input and the inputs that end a run (`EndWritten`, `Panicked`); from any other state, the refusal names the state, as before; the node untouched either way | `TestTreeAPI_0089/end_names_input`; `TestTreeAPI_0089/state_table` (BR7) | PLBR6: `Tree.End` blames the state for a wrong input | P1 |
| BR7 | no test held every pair of the machine against "The run state machine" | decided: **"Pass 3: blocker, Move, minors (Recommended)"** | one test over all 70 pairs (7 states × 10 inputs), its expected table written from "The run state machine", not from `subagent`'s own table: every listed pair gives its listed outcome (16 moves, 2 named refusals), and every unlisted pair is refused with an error naming both; through the tree, every pair gives `Tree.Move`'s and `Tree.End`'s outcome under BR5 and BR6 | `TestNext_0089/table` (`Next`, 70 pairs); `TestTreeAPI_0089/state_table` (`Tree.Move` and `Tree.End`, 70 pairs each) | PLBR7a: a cell the table does not list taken (`Opening` + `TurnReturned` → `Ending`); PLBR7b: a listed cell dropped (`Ending` + `Panicked`) | P1 |
| BR8 | the owner-side API cannot reach a node's place: `Tree.Move` on `PredecessorEnded` did not make the held place ready (the node stayed `Queued` forever), and `Tree.End`'s removal always gave the place back, so a queued run whose wait for the slot had already given it back (B2) released a slot twice and let a third run in while the first held it | decided: **"Move performs place effects (Recommended)"** | `Tree.Move` carries out "The run state machine"'s place effects under `Tree.mu` as it makes the move: `AwaitingPredecessor` + `PredecessorEnded` calls `Place.Ready`; `AwaitingPredecessor` + cancelled gives the held place back. A place is given back at most once: it records, under `Pool.mu`, that it was given back, by `Place.Abandon` or by a `Place.Wait` that ended without its slot, and a later give-back, `Tree.End`'s removal included, does nothing. No name is exported for it (the names table's dated note) | `TestTreeAPI_0089/move_ready` (a held place made ready by the move: granted at once on a free level, and eligible behind a running one); `TestTreeAPI_0089/move_cancel_held` (the held place left the queue at the move; the end gives nothing back again); `TestTreeAPI_0089/give_back_once` (the review's probe: a level of 1, m1 holding it, m2's wait cancelled, m2 ended: m1 still counted, m3 queued; and the same for an admitted run whose wait ended on a stop) | PLBR8a: `Tree.Move` does not call `Place.Ready`; PLBR8b: `Tree.Move` does not give the held place back on a cancel; PLBR8c: `Place.Abandon` ignores the mark and gives the place back again | P1 |
| BR9 | `Tree.SetSpent` given a negative, NaN or infinite spend: a negative cost lowers the total, so the budget fails open; NaN makes every later admission refused with "$NaN" | decided: **"Refuse negative/NaN/Inf (Recommended)"** | `Tree.SetSpent(n, s) error` returns an error naming the run and the value, and leaves the run's spend unchanged, when `s.Cost` is negative, NaN or infinite or `s.Unpriced` is negative; any other spend replaces the last and returns nil | `TestTreeAPI_0089/set_spent_refuses` | PLBR9a: a negative cost taken; PLBR9b: NaN taken; PLBR9c: an infinite cost taken | P1 |

#### BR, continued. The owner's rulings on P2's step 0 (2026-12-21)

The PLAN's P2, its first attempt, stopped at step 0 before any code: go-shared's Files mode (`f415f1c`, gopls v0.23.0) over the
symbols P2 changes named four files outside P2's Files list, each from `Agent.connOf`, and the step 0 read found two more points. The
owner ruled them on 2026-12-21. CC2 and CC3 carry dated notes.

| Row | Condition | Status | Outcome | Test | Plant | Phase |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| BR10 | the Files mode names `acpserver/extensions.go`, `acpserver/minionroll.go`, `acpserver/minionsession.go` and `acpserver/title.go` from `Agent.connOf`; each passes `connOf`'s result to `newUpdates` or `turnTools`, so it compiles unchanged once both take `clientConn`, as `acpserver/notice.go` does | decided: **"Note them read-only (Recommended)"** | the four join P2's Files parenthetical as read and unchanged; a change to any of them in P2 is a stop | P2's step 0 Files mode over the same symbols, exit 0 against the amended list | none: a placement | P2 |
| BR11 | CC3 reads "every send goes through the given `clientConn`", but `runTurn` calls `startTitle` and `reconcileMinions`, which send through `Agent.connOf`: the same connection for the outer turn (CC1 holds), not for a minion's | decided: **"Scope CC3 to runTurn's sends (Recommended)"** | CC3 covers `runTurn`'s own sends; `startTitle` and `reconcileMinions` keep `Agent.connOf` until P3 and P6 handle minions; a minion's turn already skips the title *(2026-12-21, BR27: P3's half holds by BR15 and BR16 with no code change, a minion's `Agent.connOf` being its root's `minionConn`, the `cc` its turn is given; tested by `TestRunTurn_0089/minion_sends_through_its_conn`; P6's half, depth 2, stays)* | `TestRunTurn_0089/sends_through_given_conn` | PLCC3 | P2 |
| BR12 | PLCC2, "a method missing": after the refactor all 13 methods are called, so removing one is a compile error and `TestClientConnMethods_0089`'s `[CC2]` line never prints | decided: **"Plant an extra method (Recommended)"** | PLCC2 adds a method `*acp.AgentSideConnection` also has, `Done() <-chan struct{}`, to `clientConn`; the compile-time assertion still holds, and the test's exact-set check fails with `[CC2]` | `TestClientConnMethods_0089` | PLCC2 (as reworded) | P2 |

#### BR, continued. The owner's rulings on P3's step 0 (2026-12-21)

The PLAN's P3, its first attempt, stopped at step 0 before any code: go-shared's Files mode (`f415f1c`, gopls v0.23.0) over the
symbols P3 changes or deletes named five files outside P3's Files list, each from `acpserver/minion.go` `minionRunner.Start`, and the
step 0 read found two more points. The owner ruled them on 2026-12-21. B30, the `clientConn` and `minionTask` bullets and the names
table carry dated notes. Two items of that read move to P4, which makes each run a node: the owner's `Tree.SetSpent` with the final
spend before `Tree.End` (P1's g15 delta review) and the owner's slot wait; P3 calls neither `Tree.End` nor `Tree.SetSpent`.

| Row | Condition | Status | Outcome | Test | Plant | Phase |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| BR13 | the Files mode names `acpserver/minionbg_0076_test.go`, `acpserver/minionbg2_0076_test.go`, `acpserver/minionbg6_0076_test.go` and `acpserver/minionbg7_0076_test.go`, which build `&minionRunner{a, parent}` and call its `Start`, and `subagent/tool.go`, which calls `Start` through `subagent.Runner`; none names a symbol P3 deletes | decided: **"Note them read-only (Recommended)"** | the five join P3's Files parenthetical as read and unchanged, as BR10 did for P2; P3 keeps `minionRunner{a, parent}` and `Start`'s signature until P5 deletes them (the names table); a change to any of them in P3 is a stop | P3's step 0 Files mode over the same symbols, exit 0 against the amended list | none: a placement | P3 |
| BR14 | B30's `Opening` half lands in P3 and names the node's `written`, but P3 makes no node (P4 makes each run one) and `subagent/tree.go` is not in P3's Files; `subagent.Written` exists with no constants | decided: **"On minionTask now, Node in P4 (Recommended)"** | in P3 the run's `minionTask` (`acpserver/miniontask.go`) holds its written set, with unexported typed constants in `acpserver` (opened, roll-up, end, report), and B30's top-level `defer` reads it; P4 moves the set onto `Node.written`; no exported name is added in P3 *(2026-12-22, BR33: P4's move is through `Tree.MarkWritten` and `Tree.Written`, with the exported constants `WrittenOpened`, `WrittenReport`, `WrittenRollUp` and `WrittenEnd`, which replace `acpserver`'s unexported ones)* | as B30: `TestMinionRun_0089/panic_per_step`, P3's leg after the opened entry | as PLB30 | P3, P4 |
| BR15 | the capability checks inside `runTurn` read the session's own peer, not the given `cc` (`acpserver/notice.go` `Agent.offers` through `Agent.connOf`'s `Negotiated`; files and terminals through `Agent.clientOf`): P2's review follow-up (1). The record did not say what `minionConn.Negotiated()` returns or what a minion's peer's client holds once the link goes; at `15865bc` the minion's peer is the link's internal peer, whose client is the root's `Fs` and `Terminal` (`acpserver/minion.go` `Agent.linkFor`) and whose negotiation is that request plus `initializeOn`'s answer, so no `session.notices` | decided: **"option 1"** (the owner's choice after a comparison of two options' flexibility and extensibility) | each minion keeps its own peer, whose `conn` is its `minionConn`; that peer's `client` holds the root's `Fs` and `Terminal`, read at open; `minionConn.Negotiated()` returns the root's request (`ProtocolVersion` and those capabilities) plus `initializeOn`'s answer; so file and terminal access work as at `15865bc`, and minions are offered no notices, as M8 keeps them. P2's review follow-up (1) is closed: the checks read the minion's own peer, by design | `TestMinionConn_0089/negotiated` (a minion opened under a root whose client offers files, a terminal and `session.notices`: its peer's client has the root's `Fs` and `Terminal` and nothing else, `Negotiated()` reports the root's request's capabilities and `initializeOn`'s answer, and `Agent.offers` refuses a notice for the minion while it allows one for the root); the `_0076` forwarding tests (M8) | PLBR15: `minionConn.Negotiated()` returns the root peer's own negotiation (the leg sees a notice offered to the minion) | P3 |
| BR16 | P3's second attempt stopped at step 0 again; the owner's "Full re-scan first" ran go-shared's Files mode over 152 symbols (every member of `minionLink`, `minionTaps`, `minionRunner`, `minionRun`, `minionClient`, `askGate`, `minionNewMeta` and `minionInfo`, and every name P3 deletes, renames or changes), which names 31 files, four outside P3's Files list: `acpserver/minionbg4_0076_test.go:198` prompts minion `s2` through `b.link().conn.Prompt`, and `minionLink.conn` is deleted; `acpserver/mcp.go`, `acpserver/minionusage.go` and `acpserver/rules.go` read only `minionInfo`'s and `minionRun`'s members and `trackedRun`, which P3 keeps; `acpserver/minionbg7_0076_test.go` (BR13) and `acpserver/minionbg5_0076_test.go` read `b.link().client.gate` | decided: **"Approve as written (Recommended)"** | P3's Files list gains one last bullet: `acpserver/minionbg4_0076_test.go` rewritten, the leg's `b.link().conn.Prompt` becoming the fixture's direct turn, the same path the rewritten `minionFixture` gives `acpserver/minion_0076_test.go`, its assertions kept; `acpserver/mcp.go`, `acpserver/minionusage.go` and `acpserver/rules.go` read and unchanged, a change to any of them in P3 being a stop; `minionLink.client` is the root's one `minionConn` (keeping `minionClient`'s gate, run set, stops and terminals until P4 moves the run set to the tree), each minion's peer's `conn` that `minionConn` (BR15), so `acpserver/minionbg7_0076_test.go` stays unchanged. Step 0 re-runs the set less `minionTaps.in` and `minionTaps.out`, whose one-line struct go-shared's declaration search does not read (a go-shared follow-up); `git grep` finds them only in two listed files | P3's step 0 Files mode over that set, exit 0 against the amended list; `TestMinionReportPersisted_0076/running_at_exit_reported`, its assertions kept (M8) | none: a placement | P3 |

#### BR, continued. The owner's rulings on P3's design review (2026-12-21)

P3's third attempt stopped before any code: P3 runs a minion's turn directly, while R375's bound and R465 (kept by M8) bound how long a
cancelled foreground run waits, and a direct `runTurn` returns only when the turn does; and several `_0076` legs pin what X1 retires.
The owner ruled, quoted: **"Turn on a short goroutine (Recommended)"**, **"Delete them, citing X1 (Recommended)"** and **"Yes, one
focused review first (Recommended)"**. That review (read-only, at `da376b9`) checked P3's Goal against every still-standing 0076 ruling
and test and found twelve conflicts, F1 to F12; the owner ruled, quoted: **"Apply all 12 recommended (Recommended)"**. Each is a row
here, its outcome the review's recommended option. B4, B14, B31, E7, DF2, DF8, X1, BR11, the `runTurn` and `minionConn` bullets and the
names table carry dated notes; the PLAN's P3 table maps each row to its test and plant.

| Row | Condition | Status | Outcome | Test | Plant | Phase |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| BR17 | the foreground bound: P3 runs a minion's turn directly, while R375's bound and R465 (M8) bound how long a cancelled foreground run waits; a direct `runTurn` returns only when the turn does. With it, the review's F1: who claims a direct turn, who releases it, what a cancel before the claim does (R388), the minion's liveness at the claim (the link's `promptOn` refused "unknown session" for a minion no longer in `Agent.sessions`; a direct `runTurn` on a closed minion appends to a closed log, PR1), and the fixture's direct turn (BR16) | decided: **"Turn on a short goroutine (Recommended)"**; F1: **"Apply all 12 recommended (Recommended)"** | a foreground run's turn runs on a short-lived goroutine of its own; the run goroutine waits for the first of its return and the run's cancel, and after a cancel for `closeWait` more (R375's bound), past which it writes the roll-up and end, gives the slot back and closes `done` while the turn runs on, the run `stopping` until the turn returns (R465); R375, R465 and their `_0076` legs stay, and P5 deletes the bound with `waitTurn`. One unexported entry point in `acpserver/miniontask.go`, `Agent.claimMinionTurn`, claims every direct turn (a run's, and the test fixture's of BR16): under `Agent.mu` it checks that the minion is still the live session of its id in `Agent.sessions` and that the run's context has not ended, and only then claims as `claimTurn` does; otherwise it claims nothing, runs nothing, writes nothing to the minion's file, and returns "unknown session" or the cancel, so R388's "claimed no turn" holds. The claim is made on the caller's goroutine; `runTurn` runs on the turn goroutine (foreground) or inline (background), with an `acp.PromptRequest` for the minion's id; the claim is released when `runTurn` returns, never at the run's end or at the bound. The test hook `Agent.beforeMinionClaim` runs between the open and the claim | `TestMinionRun_0089/claim_released_at_turn_end` (a foreground run held past the bound: the minion's `idle` open and the run `stopping` until the held call returns); `…/cancel_before_claim` (the run cancelled at hook `beforeMinionClaim`: no claim, the minion's file unchanged after the roll-up, the roll-up estimated); `…/closed_before_claim` (the root closed at that hook: no append to the minion's log); the BR16 fixture's turn through the same entry point; R375's and R465's `_0076` legs unchanged | PLBR17a: the claim released at the run's end; PLBR17b: the claim made without the context check; PLBR17c: no liveness check | P3 |
| BR18 | a panic on the short turn goroutine (BR17), which the run goroutine's `defer` does not recover, and the deferred writes while `minionRun.claim` (R416) still decides who writes a run's end until P5 (X5), and an expiry or a close may have written it | decided: **"Apply all 12 recommended (Recommended)"** (F2) | the turn goroutine recovers its own panic, releases its claim (BR17) in a `defer`, and hands the panic value and stack to the run goroutine as the turn's result; the run ends `failed` "internal error", the stack logged once. On every path the deferred writes are made only when `minionRun.claim` succeeds (R416 kept until P5): a claimant that already wrote the end leaves nothing to write, and the `written` set (BR14) decides which of the run's own entries are missing *(2026-12-22, a correction found by the code review of P3 pass 1, against "the stack logged once": a foreground run that has passed its cancel no longer reads the turn's result, so a panic handed over after it was dropped unlogged. The turn goroutine's own `recover` now logs the panic's value and stack, once, and hands only the value to the run goroutine, which logs nothing more for it and ends `failed` "internal error" when it still reads the result; a panic the run no longer reads is logged all the same, and the run's end stands as written)* | `TestMinionRun_0089/panic_recovered` with legs `foreground_turn` (a panicking fake tool under a foreground minion) and `background_turn`; `TestMinionRun_0089/panic_per_step`'s P3 leg, and its leg `claimed_before_panic` (a close's claim wrote the end before the panic: no second end) *(2026-12-22: and `panic_recovered`'s leg `foreground_turn_after_cancel`, a deaf tool that panics only after the run's cancel and R375's bound: the panic's value and stack logged exactly once)* *(2026-12-22, P3 pass 3, a dated amendment: the delta review of pass 2 found that the normal-path legs `foreground_turn` and `background_turn` captured no log, so a second log of the same panic failed no test against "the stack logged once". Each now logs to a buffer and counts the lines that carry the panic's value: exactly one, with its stack. The outcome is unchanged)* | PLB14: no `recover` on the run goroutine, as B14 records; PLB14b: no `recover` on the turn goroutine (the test process dies, read as a FAIL by the plant runner); PLB30c: the deferred writes skip the claim (two ends) *(2026-12-22: PLB14c, the turn goroutine's `recover` logs nothing, as pass 1 built it)* *(2026-12-22, P3 pass 3: PLB14d, the foreground run goroutine logs the turn's panic a second time when it reads it; PLB14e, the background run goroutine's `recover` logs its panic twice)* | P3 |
| BR19 | P3's table puts B4, E7 and DF2 in P3 (the spawn before the open; an open failure ends `failed`), but at the base only the foreground start opens before its spawn, and three `_0076` legs M8 keeps assert that order and `Start`'s synchronous refusal: `TestMinionProviderRefusals_0076/start_refused` (R327), `TestMinionEntries_0076/first_entry_append_fails` (R374) and `…/spawn_append_and_close_fail` (R375) | decided: **"Apply all 12 recommended (Recommended)"** (F3) | P3 keeps the base order and `Start`'s synchronous refusal for a foreground start: open, then the spawn entry; an open or spawn failure fails the call with its error, the minion's session closed (BR21), the slot given back; so P3 changes the transport only. E7, B4 and DF2 hold in P3 for background runs, where they already hold at the base (guards, held by PLE7 and PLB4 on that path); their foreground half moves to P4 with A9 and A17, where Phase A writes the spawn under the guard *(2026-12-22, BR32: P4's foreground half changes the three `_0076` legs' outcomes as BR32 states; R375's "and the close's error" clause is retired)* | P3: `TestMinionRun_0089/open_fails` (background: the spawn entry, a `failed` end, the report, `done` closed, a close returns at once); the three `_0076` legs unchanged; P4: `TestMinionRun_0089/open_fails`'s leg `foreground` *(2026-12-22: and the three legs restated, BR32)* | P3: PLE7 and PLB4 on the background path; P4: the foreground plants | P3, P4 |
| BR20 | what the direct open does: P3's Goal names four steps, while the link's `session/new` (the minion branch of `acpserver/agent.go` `Agent.newSessionOn`) also marked the header and named the parent, wrote a `thinking_level_change` entry for a level not `default`, took no system prompt, re-checked the parent's liveness at the publish, recorded `minionIDs`, started discovery and sent the start frames (which set `templates` and `used`); and `readMinion` (in `acpserver/minionsession.go`), deleted in P3, held checks that kept legs need (R327, R328, R368) | decided: **"Apply all 12 recommended (Recommended)"** (F4) | the direct open, `acpserver/minionsession.go` `Agent.openMinion`, is `newSessionOn`'s minion path without the wire: the marked header with `ParentSession`, the minion's first entry, the `thinking_level_change` entry when the job's level is not `default`, no system prompt and no name, `mcpFor` over the root's manager, the publish under `Agent.mu` only while the parent is live (else the file is closed and the open refused), `minionIDs`, discovery, and `startFrames` through the root's `minionConn` (its frames dropped there; the session's `templates` and `used` set). `readMinion`'s checks stay as an internal guard of the `Job`, with the same reasons, returned as `invalidParams`: R327's provider, R328's depth 1 or 2, non-empty tools and parent under root, R368's known ceiling | the kept legs ported by calling `openMinion` with the job: `TestMinionMetaChecked_0076/unknown_mode`; `TestMinionMeta_0076/fields` and `…/parent_is_a_minion`; `TestMinionRun_0089/open_steps` (the header, the first entry, the thinking entry, `minionIDs`, `used` set) | PLBR20a: the thinking entry dropped; PLBR20b: `startFrames` skipped (`used` 0); PLBR20c: the R327 check dropped | P3 |
| BR21 | a minion's own close once the link goes: only the link sent `session/close` for a minion (the outer peer is refused, R148), yet production closes one on the background opened-mark failure (R424, held by the read-only `acpserver/minionbg6_0076_test.go` leg `opened_append_fails`) and on the foreground spawn failure (R375, BR19), and kept legs drive one: R354 (`TestMinionSharesMCP_0076/minion_close`), R365 (`…/abandoned_turn`'s `left_earlier`, `left_earlier_ended`, `left_during_close`, `left_during_parent_close`), R21 (a minion's close releases its terminals, in `acpserver/minionask_0076_test.go`'s `fsTerminalForeignID` and `fsTerminalReleased`), R332 (`TestMinionListHidden_0076/closed`) and R335's helper (`TestMinionLinkClosed_0076`'s `child_opening_as_parent_closes` and `children_closed`) | decided: **"Apply all 12 recommended (Recommended)"** (F5) | one unexported direct close, `acpserver/miniontask.go` `Agent.closeMinion`, does what `closeSessionOn` did for a minion, without the wire: out of `Agent.sessions` (kept in `minionIDs`), a running turn kept on its root's `leftTurns` (R365), its terminals released through the root's `minionConn` (R21), `closeLiveKeep` with the root's shared MCP manager kept (`closeMCP` skips a shared one), its own minions closed (`closeChildren`, R335). The two failure paths call it, and the legs above call it in place of the link's `session/close`, their assertions kept. P5 replaces it with L16's and L23's own close *(2026-12-22, BR30: its cancel of the running turn and its removal from `Agent.sessions` are one section of `Agent.mu`)* | the legs above, ported; bg6's `opened_append_fails` unchanged | PLBR21: the direct close leaves the session in `Agent.sessions` (bg6's leg fails) | P3 |
| BR22 | the legs that pin rulings X1 retires, ruled "Delete them, citing X1 (Recommended)", read with the review's F6: X1's range R324 to R340 is wider than the link (R324, R325, R326, R327, R332, R333, R334, R336 and R339 are behaviours P3 keeps, held by `TestMinionSystemPrompt_0076`, `TestMinionDefaults_0076`, `TestMinionModel_0076`, `TestMinionListHidden_0076`, `TestMinionClientLimits_0076`, `TestMinionFork_0076`, `TestMinionStoredRefused_0076/unmarked_loads` and `TestMinionMeta_0076/fields`); two non-X1 rows are reached only over the link (R369, and R148's "the link's own requests are served"); and X1 leaves R19's replacement unstated, since with `minionMember` deleted an outer `_meta.gobble.minion` is no longer refused | decided: **"Delete them, citing X1 (Recommended)"**; F6: **"Apply all 12 recommended (Recommended)"** | X1 is narrowed row by row (X1's dated note): it retires R18; R19; R21's advertisement clause (BR15 replaces it); R328's wire-input checks (BR20 keeps them as a guard); R329; R330; R331's link and `Process` clauses (its liveness clauses are BR23's); R335 (a minion's close of its children over the link; BR21 keeps the helper's); R336's "a minion link is served" clause; R337's "the link's error is logged" clause; R338; R340; R369 and R148's "the link's own requests are served" clause. Every other row in R324 to R340 stays carried under M8 with its test. R19's new outcome: an outer `_meta.gobble.minion` is an unknown member, ignored, and the session is ordinary, unmarked and listed. Deleted, each named with X1 in the PLAN's execution record: `TestMinionOverACP_0076` (`frames`, `initialize`), `TestMinionMetaRefusedOutside_0076`, `TestMinionMeta_0076`'s `rawNew` refusal legs, `TestMinionStartFrames_0076`, `TestMinionLinkClosed_0076/initialize_failed`, `TestMinionStoredRefused_0076/marked_refused`'s load over a link, `TestMinionClientLimits_0076`'s link half (R369's refusal and R148's served `set_config_option` over the link), and bg3's `linkGrace` leg (`lifecycleCloseAnswersWhileHeld`, R460's only test, so R460 is untested until P5's L3 and B26). A kept leg that also asserts a retired clause (the link's agent ended, in `TestMinionLinkClosed_0076`'s `root_closed` and `agent_closed`) keeps every other assertion unchanged and loses only that one, named in the execution record | the kept legs unchanged; `TestMinionTool_0089/outer_minion_meta_ignored` | PLBR22: the outer member read as a minion (the leg sees `minionInfo`) | P3 |
| BR23 | the per-root holder for a closed root: the read-only `acpserver/minionbg6_0076_test.go` leg `root_closed` (R331) needs `minionRunner.Start` of a background job to fail after the root's `session/close`, which at the base `linkFor` refused; a holder without a connection would make the start succeed, write the spawn into the closed root's file and track a run no close sweeps | decided: **"Apply all 12 recommended (Recommended)"** (F7) | the holder (`acpserver/minion.go` `Agent.linkFor`, retargeted) is made, and kept in `Agent.links`, only while its root is the live session of its id, under `Agent.mu`; otherwise the start fails with `minion: root <id> closed` and nothing is written; the direct open's publish check (BR20) refuses a minion whose parent closed while it opened. Kept until P5's fence (L4, L11) replaces them | bg6's `root_closed`, unchanged; `TestMinionLinkClosed_0076`'s `root_closed_while_opening` and `link_after_root_closed`, ported against the holder (R331's liveness clauses, which BR22 keeps) | PLBR23: the holder made for a closed root (bg6's leg fails) | P3 |
| BR24 | `minionConn`'s methods the record did not decide: `NotifyExtension`, reached by a minion's compaction (`_gobble/compaction`, its peer offering no `session.compaction`) and a retry (`_gobble/retry`), whose error would fail the minion's turn and whose forwarding would put the minion's id on the wire (R58); and `CreateElicitation` and `CompleteElicitation`, which only `authenticate` reaches | decided: **"Apply all 12 recommended (Recommended)"** (F8) | `minionConn.NotifyExtension` drops the notification and returns nil, as the link's client side did; `CreateElicitation` and `CompleteElicitation` answer -32601, as `acp.ClientRefusals` did *(2026-12-21, a correction of fact found before code, the outcome "as `acp.ClientRefusals` did" unchanged: at acp-go-sdk2 `v1.38.0` `refusals.go`, `ClientRefusals.CreateElicitation` answers -32601 and `ClientRefusals.CompleteElicitation`, a notification with no answer to refuse with, returns nil; `minionConn` answers each as `acp.ClientRefusals` does)* | `TestMinionConn_0089/extension_dropped` (a minion that retries once and compacts: it completes, and the outer client receives no `_gobble/retry` or `_gobble/compaction` naming it); `TestMinionCompacts_0076` unchanged | PLBR24a: `NotifyExtension` returns an error (the minion fails); PLBR24b: it forwards to the root's connection (the outer client sees the minion's id) | P3 |
| BR25 | P3 rows whose named test or plant cannot hold in P3: DF8's plant "as K3" cannot fail `TestNoMinionWire_0089`, whose outer-recorder assertion is vacuous (the link's frames never reached the outer connection); K3's `TestMinionRunsBesideParent_0089` is a guard at the base, not red; A1's PLA1 needs a node, which P3 does not make (BR14); A3's wired test cannot assert "no node" in P3; B31's test, "a request on its id that needs an idle session is refused as for a root", cannot fail on PLB31, since R148 and R431 refuse those requests whatever the claim, and fork, clone and `set_session_name` do not read the claim | decided: **"Apply all 12 recommended (Recommended)"** (F9) | P3's table is amended: DF8's plant is its own, PLDF8 (the minion opened through an `agentproc.InProcess` again: the test's `go list` import assertion fails), the outer-recorder assertion kept as a guard; K3's `TestMinionRunsBesideParent_0089` is "a guard, held by PLK3"; A1's wired leg is held in P3 by PLA1w (the background start text without the id), PLA1 staying P1's; A3's wired leg asserts no spawn entry and no inbox ticket in P3, its "no node" moving to P4; B31's observable is (a) an outer `session/cancel` naming the minion's id ends its turn `cancelled` (`Agent.Cancel` reaches it only through the claim) and (b) a second direct turn on the same minion is refused "a prompt is already running", and B31's text names the one check that exists (B31's dated note) | `TestNoMinionWire_0089`; `TestMinionRunsBesideParent_0089`; `TestMinionSpawn_0089/background_start_text`; `TestMinionPool_0089/queue_full_refused`; `TestMinionRun_0089/claims_its_turn`'s legs `outer_cancel_reaches_turn` and `second_turn_refused` | PLDF8; PLK3; PLA1w; PLA3; PLB31 | P3 |
| BR26 | `endpoint` and `TestTwoPeersKeepTheirCapabilities_0076` (R88's peer half, X2) once `peer.internal` goes: the test builds an `endpoint` with an internal peer; the names table does not list `endpoint`; with BR15 every minion has a peer of its own, so a second peer's capabilities not overwriting the outer's is still load-bearing | decided: **"Apply all 12 recommended (Recommended)"** (F10) | `endpoint` stays, a test seam with no production caller from P3; the test drops `internal: true` only, its assertions kept | `TestTwoPeersKeepTheirCapabilities_0076` | as 0076 PL88a | P3 |
| BR27 | BR11's "until P3 and P6 handle minions" has no P3 row or step | decided: **"Apply all 12 recommended (Recommended)"** (F11) | CC3 holds for a minion's turn by BR15 and BR16 with no code change: a minion's peer's `conn` is its root's `minionConn`, the `cc` its turn is given, so `reconcileMinions`' roll-up sends a depth-1 minion's usage update through `minionConn`, and a minion's turn takes no title. P3's half of BR11 is closed by this row; P6's (depth 2) stays. The leg sits in `acpserver/turn_0089_test.go`, `TestRunTurn_0089`'s file, which joins P3's Files for it | `TestRunTurn_0089/minion_sends_through_its_conn` (a depth-1 minion whose own spawned run is left unended in its file is prompted directly: its reconciled roll-up's update goes through its `minionConn`, not the outer connection) | PLCC3m: as PLCC3, on the minion leg: the reconciled roll-up's update sent through the root's connection instead of the minion's own | P3 |
| BR28 | the failed report's status line once errors no longer cross the wire: at the base `o.Err` was the link's decoded `*acp.RequestError`, whose text carries its data as a decoded map; on the direct path it is gobble's own, whose data keeps `acpext.ErrorData`'s field order, so the line's text can change in key order | decided: **"Apply all 12 recommended (Recommended)"** (F12) | the report's line is the direct error's text; no byte identity with the base's decoded form is promised; the status and the error's reason are | `TestMinionResult_0076/failed`, unchanged; `TestMinionRun_0089/failed_line_names_reason` (the line contains the error's reason) | PLBR28: the line replaced by a constant | P3 |

#### BR, continued. The owner's rulings on P3's code review (2026-12-22)

The `code-reviewer` pass over P3 pass 1 (uncommitted, over `da376b9`) returned FIX REQUIRED on one finding, a panic on the foreground
turn goroutine after the run's cancel never logged (B14, BR18; fixed under BR18's dated note), and a stale doc comment naming the deleted
`closeLink`. It raised three more points, which the owner ruled on 2026-12-22, quoted: **"Fix it in P3 pass 2 (Recommended)"** (BR29)
and **"Both in P3 pass 2"** (BR30, BR31). Each is a row here; B14, B30, BR18 and BR21 carry dated notes, and the PLAN's P3 table maps
each row to its test and plant. Its minor finding on `waitAsked`'s unused `id` (`acpserver/minionask_0076_test.go`) stays a follow-up,
named in the PLAN's "P3, pass 2".

*(2026-12-22, P3 pass 3: the delta review of pass 2 returned FIX REQUIRED on one test gap and three small gaps; the owner ruled, quoted,
**"Pass 3: gap plus the 3 minors (Recommended)"**. They are BR29's three dated amendments and BR18's one, each with its leg and
plant.)*

| Row | Condition | Status | Outcome | Test | Plant | Phase |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| BR29 | a panic inside a run's end writes: the foreground run goroutine's top-level `recover` (pass 1) wrote the roll-up and end again, unguarded, so a store that keeps panicking panicked a second time inside the deferred function and the process died; a panic inside the normal path's end writes, after its own `minionRun.claim`, reached that `recover`, whose claim then failed, so it left no end entry and no warning; and a background run's end, `endBackground`, runs inside its goroutine's deferred function, with the same exposure | decided: **"Fix it in P3 pass 2 (Recommended)"** | a run's end writes (foreground: the roll-up and the end; background: the opened mark when missing, the report, the roll-up and the end), on its normal path and in its top-level `recover`, run under one guard of the run's `minionTask`, through the claim's one writer (R416 kept until P5): the task holds the claim it took, so its `recover` writes only what the written set (BR14, now with the end) lacks, never a second roll-up or end. A panic inside those writes is recovered by the guard, once: its value and stack are logged once, the writes are never entered again (a store that keeps panicking is asked once), and a warning names the entries that did not land, which the reconcile after this process ends writes (R381, R387); the run ends `failed` "internal error" (B30), its slot given back, `done` closed once, and the process lives. A background run's report text is made before the writes and delivered from memory whatever they did (B19's rule for a failed report append), its ticket finished once *(2026-12-22, P3 pass 3, three dated amendments from the delta review of pass 2. (1) "Never entered again" had no test: deleting the guard's given-up check failed none, since no leg re-entered the guard after it gave up. The outcome is unchanged; a leg now re-enters it. (2) A background run's warning names the opened mark among the missing entries when its session opened and the mark did not land: the entries the guard wants include the opened mark whenever it writes it, so a panic while writing it is named. (3) The parent's usage update, which `writeRollUp` sends after the end has landed, is not one of the end writes this row lists (foreground: the roll-up and the end; background: the opened mark, the report, the roll-up and the end), so a panic in it is not a panic in those writes and does not make the run `failed` "internal error". Pass 2 gave such a run a `failed` "internal error" outcome and a warning with nothing missing, while the parent's file recorded its real status. The guard now decides by what landed: a panic after every entry it wants has landed is recovered there, its value and stack logged once, the guard never entered again; no warning is written, since nothing is missing for the reconcile (R381, R387), and the run's outcome is the status its end entry records, as BR18's note leaves "the run's end stands as written")* | `TestMinionRun_0089/end_write_panics`, legs `foreground_normal` (a foreground minion completes, and the store panics at every append of its roll-up: the roll-up asked once, no roll-up and no end entry, the panic logged once with its stack, the warning naming the roll-up and the end, the run `failed` "internal error", `done` closed), `foreground_recover` (the run goroutine panics at hook `beforeMinionClaim`, and the store then panics at every append of the roll-up: the process lives; each panic logged once; the roll-up asked once; the warning; `done` closed) and `background` (a background minion completes, and the store panics at its roll-up: the report written once and delivered, its ticket finished, the roll-up asked once, no end entry, the warning, the run `failed` "internal error", `done` closed) *(2026-12-22, P3 pass 3: legs `foreground_reentered` (amendment 1: as `foreground_normal`, then the test hook `Agent.afterForegroundEnd` panics, so the top-level `recover` re-enters the end: the roll-up still asked of the store once, the hook's panic logged once, no roll-up and no end entry, one warning, the run `failed` "internal error", `done` closed), `background_opened` (amendment 2: a background minion opens, and the store panics at every append of its opened mark, on the normal path and again inside the guard: the one warning names `opened, report, roll-up, end`, the report delivered from memory, its ticket finished, the run `failed` "internal error", `done` closed) and `usage_update_after_end` (amendment 3: a foreground minion completes, and its catalog lookup panics at the first call after its end entry was appended, inside the parent's usage update: the run's outcome `completed`, one roll-up and one end `completed` in the parent's file, the panic logged once with its stack, no warning that the end was not written, `done` closed))* | PLBR29a: the foreground end writes made outside the guard (the second panic in the deferred function ends the test process); PLBR29b: the background end writes made outside the guard (the same); PLBR29c: the foreground `recover` writes the end as pass 1 did, unguarded and through its own claim; PLBR29d: the guard logs no warning *(2026-12-22, P3 pass 3: PLBR29e, the guard's given-up check deleted (the roll-up asked twice); PLBR29f, the background guard's wanted entries without the opened mark, as pass 2 built them; PLBR29g, the guard's decision by what landed dropped, every panic failing the run as pass 2 did)* | P3 |
| BR30 | `Agent.closeMinion` cancelled the minion's running turn and removed the minion from `Agent.sessions` in two sections of `Agent.mu`: a `claimMinionTurn` between them saw the minion live and no turn claimed, claimed, and its turn was never cancelled | decided: **"Both in P3 pass 2"** | `closeMinion` cancels the running turn and takes the minion out of `Agent.sessions` in one section of `Agent.mu`, `closeSessionID`'s taking step shared with it, then closes what it took as `closeSessionID` does; so a `claimMinionTurn` racing it either claimed first, and its turn is cancelled by the section, or comes after it and is refused "unknown session", writing nothing. The test hook `Agent.afterMinionTaken` runs on the closing goroutine right after that section | `TestMinionClose_0089`, legs `claim_in_close` (a claim made at hook `afterMinionTaken` is refused "unknown session", claims nothing and appends nothing to the minion's log) and `claimed_first_cancelled` (a direct turn claimed before the close: its held model call ends by its context, and the turn returns cancelled) | PLBR30a: the two sections of pass 1, the hook between them (the claim succeeds); PLBR30b: the section's cancel dropped (the claimed turn is never cancelled) | P3 |
| BR31 | `Agent.minionInfoOf`'s refusals of an unknown parent, a parent outside its root (another root, or a root that is itself a minion), a depth other than 1 or 2, and no tools lost their tests with `TestMinionMeta_0076`'s `rawNew` legs (BR22); only R327's provider refusal and R368's unknown ceiling were still tested | decided: **"Both in P3 pass 2"** | each of the four refusals has a leg of its own, calling the guard of the job directly (the root's refusal is not reachable through `openMinion`, which derives the root from the parent): -32602 with R328's reason, no minion made; the guard's outcomes are unchanged | `TestMinionInfo_0089`, legs `unknown_parent` (a minion closed by `closeMinion`, named as the parent), `not_under_root` (sub-legs `other_root` and `root_is_a_minion`), `bad_depth` (0 and 3) and `no_tools` | PLBR31p: the unknown parent's check dropped; PLBR31r: the root's check dropped; PLBR31d: the depth check dropped; PLBR31t: the tools check dropped | P3 |

#### BR, continued. The owner's rulings on P4's step 0 (2026-12-22)

The PLAN's P4 pass 1 stopped at its step 0 before any code, at `e33e8ad`: go-shared's Files mode (`f415f1c`, gopls v0.23.0) over 39
symbols named 36 files outside P4's Files list, and the step 0 read found five more cases. The owner ruled all six on 2026-12-22,
quoted: **"Apply all 6 recommended (Recommended)"**. Each is a row here, its outcome the step 0 report's recommended option. A9, A17,
B20, E6, BR14, BR19, M8 and the names table carry dated notes; the PLAN's P4 Files, Rows and table carry each row with its test and
plant. Restating a kept test is allowed only where a row here says so.

| Row | Condition | Status | Outcome | Test | Plant | Phase |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| BR32 | C1: BR19's foreground half (the spawn written in Phase A under the guard, the open on the run goroutine: A9, A17, B4, E7, DF2) changes three kept `_0076` legs, which assert the base's open-then-spawn order and `Start`'s synchronous refusal: `acpserver/minionrun_0076_test.go` `TestMinionProviderRefusals_0076/start_refused` (R327), `acpserver/minionentries_0076_test.go` `TestMinionEntries_0076/first_entry_append_fails` (R374) and `…/spawn_append_and_close_fail` (R375) | decided: **"Apply all 6 recommended (Recommended)"** | a foreground start writes the spawn under the guard, commits, and opens on its run goroutine, so an open failure no longer fails `Start`: the run ends `failed`. The three legs are restated, and only they. R327 and R374: `Start` returns a run, which ends `failed` with the open's reason in its outcome and its report; the parent's file holds one spawn and one `failed` end for it; no minion session is left; and for R327, three starts at `MaxConcurrent: 1`, each waited for, the slot is given back each time, so the next is never refused or left queued. R375: the spawn append fails before any session exists, so no close happens and its "and the close's error" clause is retired; `Start` fails with the append's error alone, no session is opened, the place is given back and the node removed (A9) | the three legs, restated; `TestMinionRun_0089/open_fails`'s leg `foreground` (BR19) | PLE7 and PLB4 on the foreground path (BR19); PLA9 (A9, on R375's leg) | P4 |
| BR33 | C2: the tree exports no route for what P4's rows need from `acpserver`: no lookup of a node by id and no locked read of its state or mark (`Tree.nodes` is unexported and `Node`'s fields are guarded by `Tree.mu`), needed by `Agent.sessionFor` (L8, L9, L25), E6 and T8; no slot wait (`Node.place` is unexported; P4's note, item (3)); no `Node.written` for BR14's move; no read of a node's `done` (A17's wired leg) | decided: **"Apply all 6 recommended (Recommended)"** | `subagent/tree.go` and `subagent/tree_0089_test.go` join P4's Files, with this small exported API and no more (the names table): `Tree.Lookup(id) (Node, bool)`, a copy, made under `Tree.mu`, of the live node's `ID`, `Parent`, `Depth`, `State` and `Stopping` mark, its `Children` and unexported fields left zero; false for an id the tree does not hold, an ended run's included (L9); `Tree.WaitSlot(ctx, n) error`, the owner's wait: an `Admitted` node moves to `Opening` on `GoroutineRuns`, a `Queued` one waits for its place's slot while `ctx` lasts and then moves to `Opening` on `SlotGranted`, and a wait that ends on `ctx` returns its cause with the place given back once (BR8) and the node left `Queued` for the owner's `Cancelled`; `Tree.MarkWritten(n, w)` adds `w` to the node's written set and `Tree.Written(n)` reads it, both under `Tree.mu`, with the constants `WrittenOpened`, `WrittenReport`, `WrittenRollUp` and `WrittenEnd` (BR14's move onto `Node.written`, an unexported field); `Node.Done()`, the node's `done`. `acpserver` holds, per root, an unexported binding from a node's id to its run, entered before `Guard.Commit` and left at the run's end; the tree decides whether an id is live: an id `Tree.Lookup` does not find is not found, whatever the binding holds | `TestTreeAPI_0089`, legs `lookup` (a copy of an admitted node, a queued one and a stopped one's mark; an unknown id and an ended run's id not found), `wait_slot` (an admitted node to `Opening` at once; a queued one to `Opening` once a slot frees; a cancelled wait returns the cause, gives the place back once and leaves the node `Queued`), `written` (marks add, in any order; the set read back), `node_done` (open until `Tree.End`, closed after) | PLBR33a: `Tree.Lookup` leaves `Stopping` out of the copy; PLBR33b: `Tree.WaitSlot` returns at the slot without the move to `Opening`; PLBR33c: `Tree.MarkWritten` replaces the set instead of adding; PLBR33d: `Node.Done` returns a channel of its own, never closed | P4 |
| BR34 | C3: P3's kept claimants give a run's slot back while its node must stay live: `acpserver/minionbg.go` `Agent.claimRun` (`run.freeSlot()`, Q197) and the foreground bound in `acpserver/minion.go` `minionRunner.Start` (`giveBack()` at R375's bound, R465); in the tree a place returns only at `Tree.End`, which removes the node, or through the unexported `Place.Abandon` on a live node, against A14's count | decided: **"Apply all 6 recommended (Recommended)"** | the early give-back is retired in P4, as B20 decides for P5: a run's place returns at `Tree.End`, after its turn's real end, never at a claim or at R375's bound; A14's count is kept (the tree's nodes per level equal the pool's running plus queued at every point). The claim, the bound, the call's return at the bound and R465's `stopping` stay as P3 built them, through the live node. Restated by ruling, and only these: `acpserver/minionbg3_0076_test.go` `lifecycleExpiryFreesSlot` (R419, Q197): with `MaxConcurrent: 1`, the next background call's minion makes no model call while the expired minion's turn is held, and starts once that turn ends; its "tracked" and fork and clone refusals kept; and R464's second-minion assertion in `lifecycleClaimantHeld`: the second minion does not end while the claimed run's turn is held, and ends once it is released. R465's legs (`stopping`, fork and clone refused "in progress" past the bound) are kept, read from the live node. E6 reads `stopping` from `Stopping`, `Ending`, or the claimant's mark (R447) until P5 | the two restated legs; R465's legs in `acpserver/minionentries_0076_test.go`, unchanged | PLBR34a: `Agent.claimRun` ends the claimed run's node at the claim (`Tree.Move` on `Cancelled`, then `Tree.End`), giving its place back (the restated legs see the next minion start or end while the first's turn is held); PLBR34b: the foreground run ends its node at R375's bound (R465's fork leg is served) | P4 |
| BR35 | C4: A17's wired leg does not fit the hooks P1 built: `Hooks.BeforeCommit func(id string)` returns nothing, so "an error injected at hook `beforeCommit`" has no route; `Hooks.AfterCommit` runs inside `Guard.Commit` before the `go` statement, and a panic there leaves a committed node no goroutine owns, with no `recover` on the parent's loop goroutine | decided: **"Apply all 6 recommended (Recommended)"** | A17's wired leg is restated to the hooks as built: at `BeforeCommit` the test drops the spawn's guard (`Guard.Drop`, reached through the run's binding, which holds its guard until the commit), so `Commit` returns nil, no run goroutine starts, the place is given back, the node removed and its `done` closed, and `Start` fails; at `AfterCommit` it asserts the node committed and a `Drop` there doing nothing (`done` open, the place held), and the owner then ends it once. The tree's hooks reach a root's tree through the unexported test seam `Agent.treeHooks` (nil outside tests). PLA17b unchanged | `TestMinionSpawn_0089/commit_before_go`, legs `drop_at_before_commit` and `drop_after_commit_noop` | PLA17b (the `go` statement before `Commit`: the run starts before the drop) | P4 |
| BR36 | C5: Files gaps: `acpserver/miniontask_0089_test.go` (P3's) holds `TestMinionSpawn_0089`, which A9's and A17's legs join, and `TestMinionRun_0089/open_fails`, and reads `f.a.minionIDs` and a minion's session through `f.a.sessions[id]`; step 0's scan named nine root-reading test files, `acpserver/minionbg2_0076_test.go` and `subagent/tool.go`, and 24 files from `liveSession`'s every user, a symbol-set artefact (P4 adds a field only) | decided: **"Apply all 6 recommended (Recommended)"** | `acpserver/miniontask_0089_test.go` joins P4's Files, rewritten against the tree, its assertions kept: BR20's and BR22's "hidden" read as "not in `Agent.sessions`, found by `Agent.sessionFor`", `claimsOfID` through `Agent.sessionFor`. Read and unchanged: `acpserver/autocompact_test.go`, `acpserver/outputlimit_test.go`, `acpserver/personality_switch_test.go`, `acpserver/plan_test.go`, `acpserver/sentlimit_test.go`, `acpserver/title_0077_test.go`, `acpserver/title_test.go`, `acpserver/tree_test.go` and `acpserver/turn_0089_test.go` (roots only), `acpserver/minionbg2_0076_test.go` and `subagent/tool.go` (BR13's callers of `Start`). Step 0 re-runs the Files mode without `liveSession` | P4's step 0 Files mode over the amended set, exit 0 against the amended list | none: a placement | P4 |
| BR37 | C6: E6's test holds a run "in `Ending` at hook `beforeEnd`", but P1 built no `beforeEnd`, and the `Agent`'s hooks are `afterRunEnd`, `beforeMinionClaim`, `afterMinionTaken` and `afterForegroundEnd` | decided: **"Apply all 6 recommended (Recommended)"** | an unexported `Agent` test hook, `Agent.beforeMinionEnd`, runs on the run goroutine at its `Ending` entry, after the node's move into `Ending`, before its end writes; named in the names table (P4; P5 decides whether it stays) | `TestMinionUsageLine_0089/stopping_from_tree` (E6) | PLE6 (E6) | P4 |

#### BR, continued. The owner's rulings on P4 pass 2's step 0 (2026-12-22)

The PLAN's P4 pass 2 recorded BR32 to BR37, re-ran its step 0 and stopped before any code, on two cases, C7 and C8 (pass 2's stop
report). The read-only scope proposal that followed gave a scope for each of the twenty `_gobble/*` methods (`extensions` in
`acpserver/extensions.go`). The owner ruled on 2026-12-22, quoted: **"Reachable until closed (Recommended)"** (C7), **"Hybrid: one
resolver + scope table (Recommended)"** (C8), **"Accept the 15 as proposed (Recommended)"** and **"Root-or-minion, refuse after end
(Recommended)"**. A third build pass on P4 is a deviation the owner ruled. Each ruling is a row here; L8, L9 and the names table carry
dated notes, and the PLAN's P4 Files, Rows and table carry each row with its test and plant. Restating a kept test is allowed only
where a row here says so; none of these rows restates one.

| Row | Condition | Status | Outcome | Test | Plant | Phase |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| BR38 | C7: L9 made an ended minion's id "unknown session" (PLL9, "an ended run's node still found"), while three kept `_0076` legs serve `_gobble/clone` or `_gobble/fork` of a minion after its run ended: `acpserver/minionbg5_0076_test.go` `clientLimitsAfterEnd` (R431), `acpserver/minionreleased_0076_test.go` (R459, R431) and R465's clone leg in `acpserver/minionentries_0076_test.go`; once minions leave `Agent.sessions` and `Tree.End` removes an ended run's node, one side fails | decided: **"Reachable until closed (Recommended)"** | an ended minion stays reachable until it is closed, as at P3: the root's holder keeps each minion session it opened, by id, from its open until `Agent.closeMinion`, the root's close or `Agent.Close` closes it. `Agent.sessionFor` finds a minion id first through the roots' trees (`Tree.Lookup`, L8, L25), then, once its run has ended, through its root's holder; an id neither holds is "unknown session". L9 reads "an unknown or closed minion id"; PLL9 reads "a closed minion still found". The three kept legs stay as they are. P5, whose own close (L16, L23) closes a minion at its end, must rule these three legs again before its build *(2026-12-22, BR43, from C9's option 1 as ruled: the session of an opened minion, live or ended, is always its root's holder's; the tree's lookup decides only whether a run is live, and answers for an id the holder does not hold (a queued or admitted run, L25), so a node with no run binding, BR43's stand-in, is still found with its session)* *(2026-12-22, BR55, ruled again for P5, quoted: **"Readable until closed (Recommended)"**: when P5 deletes the holder, its map moves onto the root as `liveSession.minions`, and P5's own close leaves the session there; the seven legs' outcomes are BR55's)* | `TestMinionClientLimits_0089/unknown_id` (legs `never_opened` and `closed`), `TestMinionClientLimits_0089/ended_reachable` (a foreground run ended, its minion not closed: `_gobble/get_state` and `_gobble/clone` of its id served); the three kept legs, unchanged | PLL9 (restated: `Agent.closeMinion` leaves the minion in its root's holder; the `closed` leg sees it served); PLBR38: `Agent.sessionFor` reads only the trees (`ended_reachable` and the three kept legs see "unknown session") | P4 |
| BR39 | C8: `acpserver/personality.go`'s handler calls `extSession`, outside P4's Files; and how a `_gobble/*` method reaches a minion | decided: **"Hybrid: one resolver + scope table (Recommended)"** | one resolver, `extSession` in `acpserver/extensions.go`, finds the session a `_gobble/*` request names through `Agent.sessionFor` and enforces the method's scope, read from one table keyed by method name, `extScopes`, whose values are `root-only` and `root-or-minion` (`extScope`); a minion id on a root-only method is refused `-32602` with R431's text, "session X is a minion: reach it through its parent" (`minionRefusal`). `extSession` takes the method's name; a name the table lacks is root-only. The in-handler refusals of `extCompact` and `extSetSessionName` (R431) are replaced by the table, with the same text. A coverage test compares the table's keys with `extensions`' keys, all twenty. `acpserver/personality.go` joins P4's Files for its call | `TestExtensionScopes_0089/covers_every_method` (the table's keys equal `extensions`' twenty); the root-only legs of `TestMinionClientLimits_0089` | PLBR39a: `_gobble/get_state` left out of `extScopes` (`covers_every_method` fails); PLBR39b: `extSession` serves a minion id whatever the table says (the root-only legs see `_gobble/set_auto_retry` served) | P4 |
| BR40 | the scope of each `_gobble/*` method (the scope proposal's table) | decided: **"Accept the 15 as proposed (Recommended)"**, and BR41 for the queue group | root-only (five): `_gobble/compact` and `_gobble/set_session_name` (they rewrite a log its run owns; R431 refused both already), `_gobble/set_auto_retry` and `_gobble/set_auto_compaction` (they write a global setting), `_gobble/set_personality` (a minion has no voice, R23). Root-or-minion (fifteen): `_gobble/usage`, `_gobble/get_state`, `_gobble/get_messages`, `_gobble/get_entries`, `_gobble/get_last_assistant_text`, `_gobble/get_session_stats` and `_gobble/get_fork_messages`, which only read; `_gobble/abort_retry`, which R73's kept leg calls with a depth-1 minion's id; `_gobble/fork` and `_gobble/clone`, which keep `refuseTracked`'s refusal while the run is live (T8, R431); and the queue group of BR41 | `TestExtensionScopes_0089/as_ruled` (each of the twenty methods' scope as this row lists it); `TestMinionClientLimits_0089`'s `_gobble/*` legs | PLBR40: `_gobble/set_personality` declared root-or-minion (`as_ruled` fails, and its client-limits leg is served) | P4 |
| BR41 | the queue group on a minion: `_gobble/steer`, `_gobble/follow_up`, `_gobble/clear_queue`, `_gobble/set_steering_mode`, `_gobble/set_follow_up_mode` | decided: **"Root-or-minion, refuse after end (Recommended)"** | root-or-minion: served on a minion whose run is live (its node in its root's tree), as PLL8b and the owner's A4 ruling of 2026-11-29 ("others pass") assume; once the minion's run has ended (no node, the minion still reachable by BR38) each is refused `-32602` "session X is a minion whose run has ended: nothing would read its queue", by `refuseEnded`, so no message goes silently unread. A root is never refused by it | `TestMinionClientLimits_0089/queue_after_end` (a foreground run ended, its minion not closed: each of the five refused with that text, its queue unchanged); the five served on a live minion in `TestMinionClientLimits_0089`'s table | PLBR41: `enqueue` skips `refuseEnded` (the `steer` leg sees the message queued) | P4 |
| BR42 | L8, its plants PLL8a and PLL8b and `TestMinionClientLimits_0089` said every `_gobble/*` request is served for a minion, which BR39 to BR41 narrow | decided: the owner's rulings above | L8's outcome is restated (its dated note): the five root-only methods refused with R431's text, the queue group refused after the run's end, every other request served. PLL8a is unchanged; PLL8b is restated as "`extSession` refuses every minion id whatever the table says". R431 already refused `_gobble/compact` and `_gobble/set_session_name` on a minion (`extCompact` and `extSetSessionName` in `acpserver/extensions.go`, near lines 184 and 238), held by `TestMinionClientLimits_0076`'s `compact_refused` and `set_session_name_refused`, kept unchanged as guards | as L8 | PLL8a; PLL8b (restated) | P4 |

#### BR, continued. The owner's ruling on P4 pass 3's stop (2026-12-22)

The PLAN's P4 pass 3 recorded BR38 to BR42, built BR33's tree API and stopped before the `acpserver` build on one case, C9 (pass 3's
stop report). It was P4's third stop, which the owner treats as a failure of the record. The owner ruled on 2026-12-22, quoted: **"C9
fix + full P4 review (Recommended)"**: C9 is decided as the stop report's option 1, and a focused missing-case review of everything P4
still builds goes to the owner in one prompt before pass 4. A8, M8, BR38 and the names table carry dated notes. Restating a kept test
is allowed only where a row says so; this row restates the setup of four legs, never their assertions.

| Row | Condition | Status | Outcome | Test | Plant | Phase |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| BR43 | C9: every run is admitted through `Tree.Admit` (A9, A17), whose parent check (A8; `subagent/tree.go` `Tree.parentOf`) refuses a parent the tree does not hold; four kept `_0076` legs, which no ruling restated, start a depth-2 run through `minionRunner.Start` under a depth-1 minion with no live node: `TestMinionRollUp_0076/tree` (R68, `acpserver/minionentries_0076_test.go` `rollUpTree`) and `TestMinionUsageLine_0076/nested_live` (R384, `acpserver/minionentries_0076_test.go` `usageNestedLive`), whose parent `openMinion` opened directly; `TestMinionSharesMCP_0076/abandoned_turn/left_during_parent_close` (R365, `acpserver/minionshare_0076_test.go` `abandonedTurn`), the same; and `TestMinionAbortRetry_0076/abort` (R73, `acpserver/minionshare_0076_test.go` `TestMinionAbortRetry_0076`), whose parent is a minion whose run has ended. Pre-existing in the record: at the base `subagent.Levels`' pools know no parent | decided: **"C9 fix + full P4 review (Recommended)"** (C9's option 1) | the four legs' setup is restated and their assertions are kept. A test helper, `minionFixture.standIn` in `acpserver/minion_0076_test.go`, gives a depth-1 minion a live node in its root's tree standing for its run: `Tree.Admit` under the root, with the minion's id and depth; `Guard.Commit`; `Tree.WaitSlot` into `Opening`; `Tree.Move` on `Opened` into `Running`. At the test's cleanup it ends that node: `Tree.Move` on `Cancelled` into `Ending`, then `Tree.End` on `EndWritten`. Each leg calls it on its depth-1 parent before its first depth-2 start. A stand-in node has no run binding (BR33). So it is no run of the closes' sweep, of `Agent.trackedRun` or of `Agent.runsOf`, and its usage line shows the status its parent's file gives (E6: `Running`, no claimant's mark). `Agent.sessionFor` finds its session, as every opened minion's, through its root's holder (BR38's dated note), so the helper binds nothing. **R73.** A parent whose run has ended cannot be reproduced through the tree: A8 refuses a start under a node past `Running` or gone, and from P5 B16 and L7 end a depth-1 run's children before it ends, so a live depth-2 run under an ended depth-1 run is a state this record never reaches. R73's assertions do not read the parent's run state: the abort from the root and from the depth-1 id each reach the depth-2 run's retry wait, and each depth-2 run ends `failed`. So the helper gives the ended minion, still open and reachable (BR38), a stand-in node once its run's node has gone. It waits until `Tree.Lookup` no longer finds the id, since a run's `Done` closes before its `Tree.End`. R73's assertions stay as written; only the leg's ended-parent premise goes. P5's step 0 re-reads the four legs: a stand-in node has no owner, so P5's `Shutdown` and `Tree.Wait` would hold a root's close to its deadline and abandon it *(2026-12-22, P4 pass 5, C15, the owner's ruling, quoted: **"Add one test leg (Recommended)"**: pass 4's PLBR43b was not caught, since none of the four legs closes a root while a stand-in is live; one leg is added under this row, and PLBR43b is restated onto it. The outcome is unchanged)* | the four legs, their setup restated and their assertions unchanged *(2026-12-22, C15: and `TestMinionStandIn_0089/close_sweeps_no_stand_in` in `acpserver/miniontree_0089_test.go`: a root whose depth-1 minion, opened directly, has a live stand-in node is closed through `session/close` with `closeWait` set to an hour; the close returns at once, well inside the test's own bound, and the root's file holds no end entry for the stand-in's id)* | PLBR43a: `Agent.sessionFor` takes a live node's session from its run binding instead of its root's holder (R73's abort on the depth-1 id is refused, and R384's block, its parent's file unreadable, loses the nested line); ~~PLBR43b: the closes' sweep takes every node of the root's tree as a run, a stand-in included (R365's leg fails at the root's close)~~ *(2026-12-22, C15: PLBR43b restated: the close's sweep, `endRuns`, waits on `Tree.Shutdown`'s snapshot with `Tree.Wait` until the close's deadline, so a stand-in, which no owner ends, holds the close to its hour; `close_sweeps_no_stand_in` fails on its bound)* *(2026-12-22, BR56, "Test helper ends the node (Recommended)": for P5, whose close is `Tree.Shutdown` and `Tree.Wait`, the helper ends its stand-in when the node is stopped, and PLBR43b reads: the helper's goroutine removed, so the close waits out its hour)* | P4 |

#### BR, continued. The owner's rulings on the full P4 review (2026-12-22)

The focused missing-case review before P4's pass 4 (read-only, over `72064a9` with the uncommitted tree API and these records as
amended with BR43) found five conflicts, C10 to C14, three of which would stop the build, and checked 64 other items clean. The owner
walked through them on 2026-12-22 and ruled, quoted: **"Names-table deletion row (Recommended)"** (C10), **"Narrow 'stopping'
(Recommended)"** (C11), **"Wire Tree.Stop now"** (C12, which differs from the review's recommendation, the cancel through the run's
binding with the cause left to P5), **"Add both as recommended (Recommended)"** (C13 and C14), and R73's premise note as the review
wrote it. A fourth build pass on P4 is a deviation the owner ruled. Each ruling is a row here; A3, B2, E6, L25, MR1 and the names
table carry dated notes, the PLAN's P4 Files, Rows and table carry each row with its test and plant, and P5's note the hand-off.
Restating a kept test is allowed only where a row says so; none of these rows restates one.

| Row | Condition | Status | Outcome | Test | Plant | Phase |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| BR44 | C10: P4 deletes `subagent.Levels`, the type of the field `minionLink.pools` (in `acpserver/minion.go`), so the field goes too; the PLAN cites it outside any history region (P1's Files and P1 pass 1's execution record), and the names table had no row for it, so g10 with P4 built fails on both cites (the review's probe: `no method or field minionLink.pools in acpserver in self's working tree`) | decided: **"Names-table deletion row (Recommended)"** | the names table gains a row: `minionLink.pools`, `acpserver`, built —, deleted P4. g10 checks the two cites at `5cc4f77` once P4 is among the built phases, and at the working tree before, where the field still exists. The two cites stay as written | g10, `--built P0,P1,P2,P3,P4 --deleted-at 5cc4f77` over both records, exit 0, with the field deleted | PLBR44: on a scratch copy of the records, the row removed (g10 with P4 built gives the two `FAIL` lines) | P4 |
| BR45 | C11: E6 showed `stopping` while a run's node is `Ending`; the kept R447 leg `TestMinionUsageLine_0076`'s `usageOwnEndNotStopping` (`acpserver/minionentries_0076_test.go`) holds hook `afterRunEnd` in the window after a background run's end is written and before its untrack, and asserts there that the run is still tracked and its line reads `completed`. Wherever `Tree.End` runs, one of the two assertions failed | decided: **"Narrow 'stopping' (Recommended)"** | E6 is amended (its dated note): a run shows `stopping` only while its node is `Stopping`, or while its node is in `Ending` and its end is not yet written (`Tree.Written` lacks `WrittenEnd`), or while its mark is set (R447's claimant, R465's bound). A background run's owner calls `Tree.End` where the untrack runs, after `afterRunEnd`, so in R447's window the node is still found, in `Ending` with its end written, and its line shows the end's status. R447's `usageOwnEndNotStopping` and `usageStoppingWhileTracked`, and R465's `stopping` legs, are kept unchanged | `TestMinionUsageLine_0089/stopping_from_tree` (E6: the run held at hook `Agent.beforeMinionEnd`, before its end writes, shows `stopping`); its new leg `end_written_shows_status` (a background run held at hook `afterRunEnd`: its node found, `Ending`, its line `completed`); R447's two legs unchanged | PLBR45a: `Agent.stateOf` drops the `WrittenEnd` check, so every `Ending` node shows `stopping` (`end_written_shows_status` and R447's `usageOwnEndNotStopping` fail); PLBR45b: the background owner calls `Tree.End` before `afterRunEnd` (R447's `usageOwnEndNotStopping` sees the run untracked) | P4 |
| BR46 | C12: L25 says `session/cancel` of an id with a node and no session stops it (`CauseUser`, B2), while at the base `Agent.Cancel` reaches only a session's claimed turn, and the `Tree.Stop` wiring was P5's (MR1, T14's `minion_cancel`) | decided: **"Wire Tree.Stop now"** | P4 wires `Tree.Stop` into `Agent.Cancel` for this one case: a `session/cancel` naming an id that no root and no root's holder holds and that a root's tree holds (a queued or admitted run, L25) calls `Tree.Stop(id, CauseUser)`, which marks the node `Stopping`, records `CauseUser` on its signal and closes it, then cancels the node's context (B32's order); `Agent.Cancel` then cancels the run through its binding, the run's own cancel, which ends the run's slot wait or its open. The run ends with B2's outcome: `Ending`, an end `cancelled`, a roll-up of nothing, no session and no file; its place is given back once (BR8). The run's own context stays its prompt's until P5, where MR1 and B12 make every wait read the node's signal; nothing else of MR1, B12 or T14 moves. A `session/cancel` of an opened minion keeps P3's path, the cancel of its claimed turn (B31). The test hooks reach the root's tree through `Agent.treeHooks` (BR35) | `TestMinionClientLimits_0089/queued_id`'s leg `session_cancel` (a queued minion behind a level of one held by a running minion: `onStop` records `CauseUser`, closed, on the queued id's signal and no other stop; the run's `Done` closes; the parent's file holds its spawn, a roll-up of nothing and an end `cancelled`; no minion file; the running minion is untouched) | PLBR46: `Agent.Cancel` skips `Tree.Stop` and only cancels the run through its binding, the review's option 1 (`onStop` records no `CauseUser`) | P4 |
| BR47 | C13: two items handed to P4 had no row in P4's table: A3's wired "no node" (BR25 moved it from P3) and the owner's final `Tree.SetSpent` before `Tree.End` (P4's note, item (2)); the tree's spend has no exported read, so in P4 nothing can observe that call | decided: **"Add both as recommended (Recommended)"** | P4's table gains A3's wired leg: `TestMinionPool_0089/queue_full_refused` also asserts that `Tree.Lookup` finds no node for the refused id; PLA3 is run again. The owner's final `Tree.SetSpent`, with the run's roll-up's cost (its unpriced count 1 when the model is not priced), is called before `Tree.End` on every path that ends a node; it is held from P6 by A6's `TestMinionBudget_0089/running_finish`, where the budget makes it observable, ~~and has no P4 test~~ *(2026-12-22, BR50, "Pass 6: both fixes + probe the races (Recommended)": and in P4 by BR50's legs, read at the test hook `Agent.afterMinionSpend`; for a run another claimant ended, the spend is the claimant's roll-up's, kept on the run)* | `TestMinionPool_0089/queue_full_refused` (wired: no spawn entry, no inbox ticket, no node) *(2026-12-22, BR50: and `TestMinionSpend_0089`)* | PLA3 (refused after the spawn entry, run again); PLA14 on the wired leg (the node registered before `Pool.Admit` and left registered when `Pool.Admit` refuses: the leg finds a node) | P4, P6 |
| BR48 | C14: P5's hand-off named three kept legs built on "an ended minion not yet closed", which P5's own close (L16, L23) removes, while four more legs P4 adds or keeps rest on the same state | decided: **"Add both as recommended (Recommended)"** | P5's step 0 puts these to the owner before code with BR38's three: BR38's `TestMinionClientLimits_0089/ended_reachable`, BR41's `…/queue_after_end`, L9's `closed` leg's contrast, and R447's `afterRunEnd` window (`usageOwnEndNotStopping`, whose hook P5 deletes) *(2026-12-22: ruled, BR55)* | none: a hand-off, recorded in the PLAN's P5 note | none | P5 |
| BR49 | R73's ended-parent premise (BR43) | decided: R73's premise note as the review wrote it (the owner, 2026-12-22) | `TestMinionAbortRetry_0076/abort`'s depth-1 parent, a minion whose run has ended, takes a stand-in node through `minionFixture.standIn` once its run's node has gone; the leg's assertions do not change, as BR43 states | `TestMinionAbortRetry_0076/abort`, its assertions unchanged | PLBR43a | P4 |

#### BR, continued. The owner's ruling on the code review of P4 pass 5 (2026-12-22)

The code review of P4 pass 5 (g15, over the uncommitted P4 diff against `f81c306`) returned FIX REQUIRED: one Important finding against
a decided row, BR47 (C16 below), one Minor finding against R137 (C17), and two open races it named but did not reproduce (C18, C19).
The owner ruled on 2026-12-22, quoted: **"Pass 6: both fixes + probe the races (Recommended)"**. A sixth build pass on P4 is a
deviation the owner ruled. Each item is a row here, written before any code; BR47 and the names table carry dated notes, and the
PLAN's P4 note, Rows line and table carry each row with its test and plant. A probe's row says what the probe decides and what stops the
pass; its result is a dated note on the row. Restating a kept test is allowed only where a row says so; none of these rows restates one.

| Row | Condition | Status | Outcome | Test | Plant | Phase |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| BR50 | C16, the review's Important finding: a run that another claimant ended, an expiry's (R464) or a close's (R137), on the background or the foreground path, reports a spend of zero at its node's end. The claimant writes the roll-up through `claimRun` (`acpserver/minionbg.go`) and keeps no spend; the run's own goroutine, whose claim fails, returns from `minionTask.endBackground` or `minionTask.endForeground` (`acpserver/miniontask.go`) before `minionTask.noteSpend`; so `minionTask.endNode` gives `Tree.SetSpent` a zero spend, and the tree's spend, which P6's budget reads (A6, H9), undercounts every claimed run | decided: **"Pass 6: both fixes + probe the races (Recommended)"** | `claimRun` keeps the spend of the roll-up it writes on the run, under the run's lock: its cost, or one unpriced run when the model is not priced, as `minionTask.noteSpend` reckons it (BR47). `minionTask.endNode` gives `Tree.SetSpent` that kept spend when its task did not take the run's claim, and its own roll-up's spend when it did. An unexported test hook, `Agent.afterMinionSpend`, runs on the run goroutine once `Tree.SetSpent` has taken the final spend, before `Tree.End`, with the run and the spend taken, since before P6 the tree's spend has no exported read (BR47) | `TestMinionSpend_0089`, legs `own_end` (a background run that ends by itself: the spend taken equals its roll-up's cost, above zero), and `background_close` (R137), `background_expiry` (R464) and `foreground_close` (R137): a priced minion that spent in its first model call is claimed while its second call is held; once that call is let go and the run's node ends, the spend taken at the hook equals the cost of the one roll-up the claimant wrote, above zero *(2026-12-22, P4 pass 7, the owner's ruling "Pass 7: test leg + ticket race (Recommended)" on the delta review of pass 6: those legs reach the run goroutine's wait for the kept spend (`minionRun.keptSpend`) only by chance, since the claimant has usually kept it by then. Two legs hold the order: `background_close_wait` and `foreground_close_wait`, as `background_close` and `foreground_close`, with the claimant's roll-up append held at the store (`rollStore.before`) until the run goroutine has reached its end hook (`afterRunEnd`, or `afterForegroundEnd`) and then either taken a spend at `afterMinionSpend` or been seen parked in that wait (its goroutine's stack, read with `runtime.Stack`); the append is then let go, and the spend taken equals the claimant's roll-up's cost, above zero. A run goroutine that does not wait takes a spend of zero while the append is held, so each leg fails on every run)* | PLBR50: `claimRun` keeps no spend (the three claimed legs see a spend of zero) *(2026-12-22, P4 pass 7: PLBR50-wait, the wait in `minionRun.keptSpend` deleted: both `_wait` legs see a spend of zero, on every run)* *(2026-12-22, P5 pass 2, BR57 and BR58: P5 deletes the claimant, so the claimed legs' premise goes: `background_close` and `foreground_close` are restated onto the abandoned run's own spend (BR58, PLBR58), `background_expiry` and the two `_wait` legs are retired, and PLBR50 and PLBR50-wait with them)* | P4 |
| BR51 | C17, the review's Minor finding: `endRuns` (`acpserver/minionbg.go`) skips a foreground run whose session has not opened, a clause from before BR32, when a foreground start wrote no spawn entry until its open; since BR32 a foreground run writes its spawn under the guard at its admission, so a foreground run still opening at the close's deadline is left with a spawn and no end, against R137 | decided: as BR50 | the clause is dropped: at the close's deadline a foreground run that has not ended is claimed whether or not its session has opened: its end `interrupted` and its roll-up so far, a roll-up of nothing when it never opened, estimated (R137). The claim's compare-and-swap (`minionRun.claim`, R416) keeps its goroutine from writing a second end, and a foreground run's goroutine still closes its own `done` (R465) | `TestMinionCloseClaims_0089/foreground_opening` (a foreground run whose open is held, deaf to its cancel, in its model's provider; the root's close, its `closeWait` already past, returns; the root's file holds one end of the run, `interrupted`, and one roll-up of nothing; once the open is let go, the run's `Done` closes and no second end is written) *(2026-12-22, P5 pass 2, BR57: in P5 no claimant writes (K6); the leg is restated onto W1's outcome and held by PLW1, and PLBR51 is retired with `endRuns`)* | PLBR51: the clause restored (the close writes no end of the run) | P4 |
| BR52 | C18, an open race the review named: a background run's `Done` closes in its end's writes, while its node's `Tree.End`, which gives its place back, runs after the test hook `afterRunEnd` (BR45); between the two, a start at a level of one finds the slot still held, so it is queued, or refused when the level's queue is full. The review asked whether this window explains pass 4's one failure of `TestMinionLifecycle_0076` on the Windows laptop | decided: as BR50, a probe | a deterministic leg holds a run in the window at `afterRunEnd`, with no sleep. Where what it sees matches C11's design (BR45: `Tree.End` after `afterRunEnd`; BR34 and B20: a place held until `Tree.End`; A3; A14's count), that outcome is recorded on this row as decided, with the leg; where it contradicts a decided row, P4 stops for the owner with three options. `TestMinionLifecycle_0076` runs 200 times on the Windows laptop, and a failure there is read for this window *(2026-12-22, the probe's result, P4 pass 6: decided as C11's design. At pass 5's code, with the run held at `afterRunEnd`, its `Done` closed and its node in `Ending`: a start at a level of one is `Queued` behind the held place, makes no model call, and runs to `completed` once the run's `Tree.End` gives the place back; with the level's one queue place also held, a start is refused with A3's text, "Minion limit reached: 1 running and 1 waiting", and the queued run then runs. The tree holds the ending run and the queued one, as A14's count says. Nothing contradicts a decided row: BR34 and B20 hold a place until `Tree.End`, and BR45 put `Tree.End` after `afterRunEnd`, so in production, where the hook is nil, the window is the run goroutine's last deferred steps. `TestMinionLifecycle_0076` passed 200 runs on a Windows laptop, so the window does not explain pass 4's one failure there, which stays unexplained)* | `TestMinionEndGap_0089`, legs `start_queued` and `start_refused_queue_full` ~~(as the probe finds them)~~ *(2026-12-22: as named; each asserts the outcome above)* | PLBR45b on the two legs (`Tree.End` before `afterRunEnd`: the start in the window is admitted) | P4 |
| BR53 | C19, an open race the review named: `minionRunner.admit`'s two failure paths, a spawn append that fails and a guard dropped before its commit (`acpserver/minion.go`), leave the run bound and its node live until their untrack, and never close the run's `done`. A root's close whose sweep (`endRuns`) takes the run in that window waits its whole `closeWait` for it, then, for a background run, claims it: a report delivered and an end written for a spawn that was never written | decided: as BR50, a probe; the fix only where a decided row already gives the outcome | a deterministic leg holds the spawn's append at the store until the close's sweep has cancelled the run, then fails it. If the window reproduces and a decided row gives the outcome, the fix is: those paths close the run's `done`, and a claim writes nothing for a run whose spawn entry was never written; the row is named in this row's dated note. If no decided row gives it, P4 stops for the owner with three options *(2026-12-22, the probe's result, P4 pass 6: reproduced at pass 5's code. With the spawn's append held until the close's sweep had cancelled the run, then failed, and `closeWait` 100 ms, the close took 102 ms, its whole `closeWait`, on either path; for a background run the root's file then held no spawn of the run's id, one end `interrupted`, one report and one roll-up; a foreground run was skipped by the clause BR51 drops, so nothing was written. Decided by A9, whose outcome is `Guard.Drop` with `done` closed and the call failing with the append's error (alone, by BR32's note), and by L11, a close during a spawn, which says that when `Drop` runs instead of the run goroutine it closes `done`; nothing of a run whose spawn entry was never written is the parent's file's (A9; R415: the spawn entry is the run's first). The ruling's brief also named R137, E2 and BR42: R137 ends a minion that has not ended within `closeWait`, E2 reconciles a spawn without an end, and BR42 is L8's scope table, so none gives this outcome; A9 and L11 do. The fix is built: `minionRunner.admit`'s two failure paths close the run's `done`, and `claimRun` claims nothing and writes nothing for a run whose spawn entry is not marked written. One case stays P5's: a spawn append still running at the close's deadline that then succeeds is not claimed, and its run goes on past its root's close, which L4 and L11 decide in P5 with the fence)* *(2026-12-22, P4 pass 7: the authority above is the owner's, quoted: **"Accept A9 and L11 (Recommended)"**. And BR54 moves the spawn mark: it is set once the run's start is whole, after `Guard.Commit` and with a background run's ticket and call, so "marked written" reads "its spawn written and its start finished"; a run whose spawn landed but whose start has not finished at the close's deadline joins the P5 case above)* *(2026-12-22, P5 pass 2: the P5 case is decided by BR60, "Store refuses after close (Recommended)"; PLBR53b is retired with the claim (BR57), and `spawn_held_past_deadline` is held in P5 by PLL3a and PLBR60)* | `TestMinionCloseClaims_0089`, legs `spawn_fails_in_close` (background and foreground: the close, its `closeWait` an hour, returns at once; the start fails with the append's error alone; the root's file holds no report, roll-up or end of the run's id) and `spawn_held_past_deadline` (the close's deadline passes while the spawn's append is held: the close returns while it is still held, having written nothing of the run) | PLBR53a: the failure paths leave `done` open (`spawn_fails_in_close` waits out its bound); PLBR53b: the claim ignores the spawn mark (`spawn_held_past_deadline`: the close does not return while the append is held) | P4 |

#### BR, continued. The owner's ruling on the delta review of P4 pass 6 (2026-12-22)

The delta review of P4 pass 6 (g15) returned FIX REQUIRED on one test gap, C20: BR50's wait for the claimant's spend was exercised
only by chance (the review's mutant, the wait deleted, failed 13 of 90 runs). It also named C21, a pre-existing window that pass 6
narrowed, and confirmed that A9 and L11 decide BR53. The owner ruled on 2026-12-22, quoted: **"Pass 7: test leg + ticket race
(Recommended)"** and **"Accept A9 and L11 (Recommended)"**. A seventh build pass on P4 is a deviation the owner ruled. C20 is BR50's
dated note; C21 is the row below, written before any code; BR53 carries the authority's dated note. Restating a kept test is allowed
only where a row says so; none does.

| Row | Condition | Status | Outcome | Test | Plant | Phase |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| BR54 | C21: `startBackground` (`acpserver/minionbg.go`) takes a background run's inbox ticket, and holds its parent's call, after `minionRunner.admit` returns, while `admit` (`acpserver/minion.go`) marks the spawn written (BR53) before `Guard.Commit`, so from that mark the run is claimable. A sweep that claims it at its deadline in that window, a close's (R137) or an expiry's (R464), reads `minionRun.ticket` in `settleRun` with no ordering against its write, a data race, and calls `Inbox.Finished` on the zero ticket, which is ignored; the ticket taken after it is never finished, so the parent's `Outstanding` stays at one and the report never pends | decided: **"Pass 7: test leg + ticket race (Recommended)"** | 0076-MADR R425 decides the outcome: a background run's ticket is taken after its spawn append succeeds and before its goroutine starts, is kept on the run's record, and is finished exactly once, by whoever wins R416's claim, with the run's report, so `Outstanding` returns to zero on every path. The fix makes the ticket set before the run is claimable: once `Guard.Commit` has returned the node, `admit` calls `minionRun.started`, which takes a background run's ticket and holds its parent's call (R91), then sets them and the spawn mark in one section of the run's lock. `claimRun` reads the mark under that lock (`minionRun.spawnWritten`) before it reads the ticket or the call, so a claimant that sees the mark sees both. A sweep that comes before the mark claims nothing and writes nothing, as BR53 gives; the run, whose context the sweep cancelled, ends through its own goroutine's claim, which finishes its own ticket with its report. Its entries may then land after its root's close: that case joins BR53's P5 case, which L4 and L11 decide with the fence. A start whose guard is dropped before its commit (BR35) is never marked, so no claimant writes anything for it | `TestMinionCloseClaims_0089/start_window`: a background start held at the tree hook `AfterCommit` (through `Agent.treeHooks`), its node committed and its run bound; the root's close, its `closeWait` already past, sweeps it and returns; the hook is let go: the start returns the run, whose `Done` closes; the root's inbox then has no ticket outstanding and the run's one report pending | PLBR54: the spawn mark set before `Guard.Commit` again, as pass 6 set it (the close claims the run in the window; `Finished` on the zero ticket is ignored, one ticket stays outstanding and no report pends). *Note 2026-12-22 (owner: "Commit now, leg in P5 (Recommended)"): the held call's half of this row has no leg yet; P5's first task adds a `start_window` variant with `ParentCall` set and its plant (the call set after the mark)* *(2026-12-22, BR59, "Same leg, catchable plant (Recommended)": that plant cannot be caught, since `minionRun.started` sets the call with the mark in one section and the leg's close sweeps before the mark, and P5 deletes the mark's only reader; the variant is BR59's leg, held by a plant P5's code keeps, the run's own end leaving the held call open. In P5 PLBR54 is retired with the claimant (BR57), and `start_window` is held by PLBR57)* | P4 |

#### BR, continued. The owner's rulings on P5's step 0 (2026-12-22)

The PLAN's P5 pass 1 (a read-only re-ground and missing-case review at `2851de8`) stopped before any code on five cases, Q1 to Q5
(pass 1's report). The owner ruled on 2026-12-22, quoted: **"Readable until closed (Recommended)"** (Q1), **"Test helper ends the node
(Recommended)"** (Q2), **"Record pass first (Recommended)"** (Q3), **"Same leg, catchable plant (Recommended)"** (Q4) and **"Store
refuses after close (Recommended)"** (Q5). P5 pass 2 is the record pass Q3 rules, written before any code: rows BR55 to BR60, each the
report's recommended option. Its missing-case check over the amended P5 left two rows open, BR61 and BR62, each with three options
under "Open rows"; P5's build waits for them. L16, L23, E9, BR38, BR43, BR48, BR50, BR51, BR53, BR54 and the names table carry dated
notes. Restating a kept test is allowed only where a row says so: BR55, BR57 and BR60 say so for the legs they name, and no other.

| Row | Condition | Status | Outcome | Test | Plant | Phase |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| BR55 | Q1 (BR38, BR48): P5's own close (L16, L23) closes a minion at its run's end, and P5 deletes the root's holder (`minionLink`, `Agent.links`), whose map keeps an ended minion's session (BR38); seven kept legs stand on "an ended minion not yet closed" | decided: **"Readable until closed (Recommended)"** | BR38 holds through P5: an ended minion stays readable until it is closed. Its own close (L16, L23) seals and closes its log, ends its discovery and its title and keeps its MCP servers, and leaves its session in its root's set of the minion sessions it opened, `liveSession.minions`, the holder's map moved onto the root (entered at the open, under `Agent.mu`). `Agent.sessionFor` reads that set after `Agent.sessions` and before the trees. A request on an ended minion only reads: `_gobble/get_state`, `get_messages`, `get_entries`, `usage`, `clone` and `fork` read its entries in memory and write nothing to its sealed log, a clone or a fork writing only its own new file; the queue group is refused by `refuseEnded` (BR41). The session leaves the set at its root's close (`closeSessionOn`) or `Agent.Close`, and through `Agent.closeMinion` while BR61 is open. The seven legs, each with its outcome in P5: (1) `clientLimitsAfterEnd` (R431, `acpserver/minionbg5_0076_test.go`): unchanged, clone and fork served after the run's own close; (2) R459's `TestMinionReleased_0076/turn_ends_after_claim` (`acpserver/minionreleased_0076_test.go`): its premise, an expiry's claim, goes with `turnExpiry`, so it is restated: the root's `session/cancel` stops the run (T4) and the turn returns within `closeWait`; once the held call returns, the run's own goroutine writes one end `cancelled`, one report and one roll-up; no "dropped" warning is logged, since no claimant wrote first (K6); `_gobble/clone` of its id is served; (3) R465's clone leg (`acpserver/minionentries_0076_test.go`): unchanged; (4) `TestMinionClientLimits_0089/ended_reachable`: unchanged; (5) `…/queue_after_end` (BR41): unchanged, each of the five refused with `refuseEnded`'s text; (6) L9's `…/unknown_id/closed` leg, the contrast of (4): unchanged while BR61 is open, its closer `Agent.closeMinion` being BR61's case; (7) R447's `usageOwnEndNotStopping` (`acpserver/minionentries_0076_test.go`): its assertions unchanged, held at the hook `Agent.afterEndWritten` in place of `afterRunEnd`, which P5 deletes. `Agent.afterEndWritten` (the names table), a test hook nil outside tests, runs on a run goroutine, background or foreground, after its end writes (landed, or refused by a seal) and its own close, before `minionTask.endNode` takes its spend and calls `Tree.End`: the point `afterRunEnd` and `afterForegroundEnd` held. Each P5 leg that held either hook holds it: R447's, BR45's `end_written_shows_status` and BR52's `TestMinionEndGap_0089` legs (BR57) *(2026-12-22, P5 pass 3: the move onto the root is accepted as decided, quoted: **"Accept both; mark proposed until closed (Recommended)"**. BR61d deletes `Agent.closeMinion`, so ~~"and through `Agent.closeMinion` while BR61 is open"~~ a minion's session leaves `liveSession.minions` only at its root's close or at `Agent.Close`, at the close's step (5), beside the root's log, closed there unless its run closed it or still holds it (BR61a); item (6) is restated by BR61d: the `closed` leg's minion is closed by its root's `session/close`)* | the seven legs as listed; `TestMinionRun_0089/own_close_keeps_readable` (new: a background minion ends by itself; `Store.Open` of its id succeeds, its writer lock released; `_gobble/get_state` and `_gobble/clone` of its id served, its file's bytes unchanged by them; after the root's `session/close`, `_gobble/get_state` of its id is refused "unknown session") | PLBR55a: the own close takes the session out of `liveSession.minions` (`own_close_keeps_readable` and legs (1), (3) and (4) see "unknown session"); PLBR55b: the root's close leaves its minions in the set (the new leg's last request is served); PLBR38, kept | P5 |
| BR56 | Q2 (BR43): a stand-in node (`minionFixture.standIn`) has no owner, so P5's close, `Tree.Shutdown` then `Tree.Wait` to the deadline, waits for it to its deadline: `TestMinionStandIn_0089/close_sweeps_no_stand_in` (`closeWait` an hour) and R365's `left_during_parent_close` would wait out their bound | decided: **"Test helper ends the node (Recommended)"** | test-only. The helper, once the stand-in's node is `Running`, starts a goroutine that waits for the node's stop (by `Tree.Shutdown` or `Tree.Stop`), read through the tree's exported API, and then ends the node as an owner would, writing nothing: `Tree.Move` on `Cancelled` into `Ending`, then `Tree.End` on `EndWritten`. The test's cleanup ends the node only when the goroutine has not, and joins the goroutine. No production code knows a stand-in: the close's sweep takes every node of its snapshot (L3, L4). If the tree exports no way to wait for one node's stop, P5's step 0 stops: this row adds no export. The four legs (R68, R384, R365's, R73's) keep their setup and assertions *(2026-12-22, P5 pass 3, BR61d: three of them; R365's `left_during_parent_close` closes its stand-in parent with `Agent.closeMinion` and asserts what `leftTurns` holds, so it retires with R365 (X6) and `Agent.closeMinion`, L13 holding the outcome)*; `close_sweeps_no_stand_in` keeps its outcome: the close returns at once, and the root's file holds no end entry of the stand-in's id | `TestMinionStandIn_0089/close_sweeps_no_stand_in` and the four legs, unchanged | PLBR43b, restated for P5: the helper's goroutine removed (the stand-in never ends on a stop; the close waits out its hour and `close_sweeps_no_stand_in` fails on its bound) | P5 |
| BR57 | Q3: P4's claim-path legs and plants in `acpserver/miniontree_0089_test.go` test the claimant P5 deletes (claims, `turnExpiry`, `endRuns`, `awaitRuns`, `minionRun.keptSpend`, the hook `afterRunEnd`), and P5's Files and table named none of them | decided: **"Record pass first (Recommended)"** (this pass) | each leg, kept, restated or retired. **`TestMinionSpend_0089`**: `own_end` kept unchanged (the run's own roll-up; the hook `Agent.afterMinionSpend` stays past P5); `background_close` and `foreground_close` restated onto P5's close (K6, L3, BR58): the root's close, its `closeWait` past, returns while the run's second call is held deaf, and the root's file then holds no roll-up and no end of the run (no claimant writes); once the call is let go, the run's own goroutine ends, the seal refuses its roll-up and end (E9), and the spend taken at `afterMinionSpend` is above zero and equals the cost of the run's own roll-up, reckoned by the leg from the run's session, which BR55 keeps readable; `background_expiry` retired with `turnExpiry` (R464's claim at an expiry is gone; a cancelled turn's run ends through its own goroutine, whose spend `own_end` holds); `background_close_wait` and `foreground_close_wait` retired with `minionRun.keptSpend`, since no claimant keeps a spend to wait for. **`TestMinionCloseClaims_0089`**: `foreground_opening` (BR51) restated onto W1 and K6: the close, its `closeWait` past, returns while the open is held; the root's file holds no end and no roll-up of the run at its return, and none once the open is let go and the run's `Done` has closed; BR51's claim is retired with `endRuns`; `spawn_fails_in_close` (both legs) kept, its outcome A9's and L11's, its setup restated: the leg waits for the run's stop at the tree hook `OnStop` (through `Agent.treeHooks`) in place of the holder's `stopOf` channel, which goes with `minionLink`; `spawn_held_past_deadline` (both legs) kept with the same setup change and extended by BR60; `start_window` kept unchanged: no claimant reads its window, and its assertions hold through the run's own end (R425, B19's report delivered from memory). **`TestMinionEndGap_0089`** (`start_queued`, `start_refused_queue_full`) and **`TestMinionUsageLine_0089/end_written_shows_status`**: kept unchanged, held at `Agent.afterEndWritten` (BR55). **`TestMinionStandIn_0089`**: BR56. Each plant: PLBR50 retired with `claimRun`; PLBR50-wait retired with `minionRun.keptSpend`; PLBR51 retired with `endRuns`' clause; PLBR53a kept; PLBR53b retired with the claim; PLBR54 retired: once `claimRun` goes the spawn mark has no reader, and is deleted with it, while `minionRun.started` keeps setting the ticket and the held call in one section; PLBR45a kept, PLBR45b restated onto the new hook (`Tree.End` before `afterEndWritten`). `acpserver/miniontree_0089_test.go` and `subagent/doc.go` (its package comment still names `Levels`, deleted in P4) join P5's Files | the legs as listed | PLBR58 (BR58) on the two restated close legs; PLW1 on `foreground_opening`; PLBR53a on `spawn_fails_in_close`; PLL3a (the close's wait unbounded) and PLBR60 on `spawn_held_past_deadline`; PLBR57: the run's own end skips `Inbox.Finished` when the seal refuses its report's append (`start_window`: one ticket outstanding, no report pending); PLBR45a and PLBR45b (restated) on the hook legs | P5 |
| BR58 | Q3's open part: the spend an abandoned run reports at its node's end once no claimant keeps one (BR50 gave the claimant's) | decided: by BR47 and K6, which decide it | an abandoned run's own goroutine is its node's one owner and its only writer (K6). At its `Ending` it makes its roll-up and takes its spend from it (`minionTask.noteSpend`, before the append, as `spendOf` reckons it: its cost, or one unpriced run when its model is not priced), whether the seal then refuses the append or not, and gives that spend to `Tree.SetSpent` before `Tree.End`, as BR47 requires on every path that ends a node. A run that never opened reports its roll-up of nothing's spend. A run that never ends reports none, since its node never ends (L3; L26 keeps its root's entry undrained); L14 reconciles its end at the next live prompt, which writes no node spend. The spend lands in the closed root's tree, whose fence admits no run after it (L4, A7), so no budget in this process reads it again, and A6's "every run ended in this session" holds | `TestMinionSpend_0089/background_close`, `…/foreground_close`, as BR57 restates them | PLBR58: `noteSpend` taken only once the roll-up's append has landed (the seal refuses it, so both legs see a spend of zero) | P5 |
| BR59 | Q4 (BR54's note): BR54's held-call half has no leg, and its ruled plant, the call set after the spawn mark, cannot be caught: `minionRun.started` (`acpserver/minion.go`) sets the call with the mark in one section of the run's lock, the leg's close sweeps before the mark, and the review's form of that plant (the call set on a goroutine after the mark) passed the whole `acpserver` suite (pass 1's report, `q5b.log`); P5 deletes the claimant, the mark's only reader | decided: **"Same leg, catchable plant (Recommended)"** | the variant is built as ruled, `TestMinionCloseClaims_0089/start_window_parent_call`: a root turn in flight whose background `minion` call carries `ParentCall`, its call's id; the start held at the tree hook `AfterCommit` (through `Agent.treeHooks`); the root's close, its `closeWait` past, sweeps the run and returns. The hook is let go: the start returns the run; the run's goroutine sees its stop's cause and ends without opening (L11); the seal refuses its report's append, and the report is delivered from memory (B19, BR29); the run's own end completes the parent's held call with the run's report (R91: the client sees the call's final update, with the report's text) and finishes its ticket (R425: no ticket outstanding, one report pending). The ruled plant, "the call set after the mark", is retired with the claimant | `TestMinionCloseClaims_0089/start_window_parent_call` | PLBR59: the run's own end completes the held call only when its report's append has landed (the seal refuses it: the leg sees no final update of the call) | P5 |
| BR60 | Q5 (BR53's P5 case): a spawn append already past the seal's check (E9) when the close's deadline passes. In `session/jsonl/store.go`, `fileLog.Append` and `fileLog.Close` take one mutex, `fileLog.mu`. When `fileLog.Close` (line 465 at `2851de8`) wins, the append then runs `fileLog.write` (lines 443 to 450), which reopens the closed file without the writer lock (PR1's hazard), or, on a log not yet written, `fileLog.create`, which makes the file and takes a lock no one releases. P4's `spawn_held_past_deadline` asserts nothing after the append's release | decided: **"Store refuses after close (Recommended)"** | `fileLog` gets its own closed state, `fileLog.closed`, set by `fileLog.Close` under `fileLog.mu`; `fileLog.Append` refuses under `fileLog.mu` once it is set, with an error, before any write or create, so a closed log is never reopened, created or written. The seal (E9) does not wait for an append in flight: it is set, and the close goes on to its deadline (L3). A released append has one of two outcomes: it landed before `fileLog.Close`, a spawn without an end (K6; reconciled at the next live prompt, L10, or by L14 while its run goes), or it is refused, and A9 follows: `Guard.Drop`, `done` closed, the call failing with the refusal. A write stuck in the file system while it holds `fileLog.mu` is BR62's case. `session/jsonl/store.go` and a new `session/jsonl/fileclosed_0089_test.go` join P5's Files *(2026-12-22, P5 pass 3, BR62, "Bound it by the deadline (Recommended)": ~~set by `fileLog.Close` under `fileLog.mu`~~ `fileLog.closed` is set by `fileLog.Close`, and by BR62's `fileLog.CloseBy`, at once, before either waits for `fileLog.mu` (so it is an atomic, not a field under the mutex), and `fileLog.Append` reads it before it waits for `fileLog.mu` and again once it holds it; so "an append after close is refused" holds whether or not the close has the mutex yet. The released append's first outcome reads "it landed before the file's close". This row's legs and PLBR60 are unchanged)* | `TestMinionCloseClaims_0089/spawn_held_past_deadline`, extended by legs `background_released` and `foreground_released`: the root on a `session/jsonl` store in the test's temporary directory, its file written by one answered prompt; the spawn's append held after the seal's check and before `fileLog.Append`, in a `session.Log` wrapper of the test's; the close returns while it is held, having written nothing of the run; the append is let go and refused; the start fails with the refusal (A9); the root's file's bytes after the release equal its bytes at the close's return, and `Store.Open` of the root's id succeeds (no lock held). `TestFileLogClosed_0089` (new), legs `written` (an append after `Close` refused; the file's bytes unchanged; the lock free) and `unwritten` (a log never written: an append of a user message after `Close` refused; no file and no lock made) | PLBR60: the closed check removed from `fileLog.Append` (the released append reopens the file and writes after `Close`: the byte compare fails; in `unwritten` the file is made and its lock held) | P5 |
| BR61 | the missing-case check over P5 as amended (P5 pass 2): kept legs and files outside P5's Files use names P5 deletes, and no row says what becomes of them. `Agent.closeMinion` (the names table: deleted P5; BR21: "P5 replaces it with L16's and L23's own close") is called by L9's `closed` leg, by BR30's legs, by R21's, R332's, R335's and R354's ported legs, and by production's open-failure path (`acpserver/minionbg.go` `minionTask.runBackground`, R424); the expiry claim (R464, R419, Q197, R446, R447's claimant) is the premise of kept `_0076` legs in P5's Files whose rule is "assertions kept": `acpserver/minionbg3_0076_test.go` `lifecycleExpiryFreesSlot` and its `lifecycleClaimantHeld`; `acpserver/minionbg5_0076_test.go` `compactionStopping`; `acpserver/minionbg7_0076_test.go` `lifecycleExpiryEndsEveryStuckRun` and its `backgroundNoTurnNoCall`, which calls the expiry claimant; `acpserver/minionentries_0076_test.go` `usageStoppingWhileTracked`; `acpserver/minionreleased_0076_test.go` `releasedNoCallAfterClaim` (R446). BR29's `foreground_reentered` holds `afterForegroundEnd`. Files outside P5's list that use a name P5 deletes (`linkFor`, `minionLink`, `minionRunner`, `closeMinion`, `afterMinionTaken`, `afterForegroundEnd`, `afterRunEnd`): `acpserver/minionsession.go` (production, `linkFor`), `acpserver/minion_0076_test.go`, `acpserver/minionask_0076_test.go`, `acpserver/minionbg2_0076_test.go`, `acpserver/minionbg6_0076_test.go`, `acpserver/minionrun_0076_test.go`, `acpserver/miniontask_0089_test.go` and `acpserver/turn_0089_test.go` (a read-only name scan at `2851de8`, `scan_deleted.py`) | decided: **"One more record pass (Recommended)"** (P5 pass 3) | decided in sixteen rows, BR61a to BR61p (the section "BR, continued. The owner's rulings on P5 pass 2's open rows"), each from the rows it cites; P5 pass 3's scan, over every name P5 deletes and the fixture's accessor `minionFixture.link`, confirms the seven files outside P5's Files listed here (`acpserver/minionbg2_0076_test.go`, `minionbg6_0076_test.go`, `minionrun_0076_test.go`, `minionask_0076_test.go`, `miniontask_0089_test.go`, `turn_0089_test.go`, and the production `acpserver/minionsession.go`) and adds none; `acpserver/minion_0076_test.go`, already in P5's Files for the helper alone, is widened (BR61p) | as each of BR61a to BR61p | as each of BR61a to BR61p | P5 |
| BR62 | the missing-case check over P5 as amended: an append stuck inside a file system write while it holds `fileLog.mu` at the close's deadline. BR60's closed check refuses an append after `fileLog.Close`, but `fileLog.Close` itself takes `fileLog.mu`, so the root's log close waits for the stuck write, against L3's "returns by the deadline"; no row says whether the close waits for its log's close | decided: **"Bound it by the deadline (Recommended)"** (P5 pass 3) | a log close made by a close with a deadline waits for the log's writer mutex only until that deadline. `session/jsonl`'s log gains `fileLog.CloseBy(at time.Time, late func(error)) error`: it sets `fileLog.closed` at once, before it waits for `fileLog.mu` (BR60's note), then takes `fileLog.mu` if it is free, or waits for it until `at`; holding it in time, it closes as `fileLog.Close` does (the file, the writer lock, the `creating` entry) and returns that close's error; not in time, it returns `ErrCloseDeferred` at `at`, and a goroutine of its own waits for `fileLog.mu`, then closes the same way, releasing the writer lock once the stuck write returns, and calls `late` once with that close's error. An `at` already past closes a free log at once and defers a held one at once, so an uncontended close never depends on a timer. `fileLog.Close` keeps its signature and waits without bound, for every caller with no deadline. `acpserver` calls `CloseBy`, through an unexported interface, when the log has it: the root's log at a `session/close`'s step (5) with that close's deadline (`closeWait`, L3), and each root's log at `Agent.Close` with `exitWait` (L21), through L5's once-guard, so a log is closed once; a minion's own close (L23) runs on its own run goroutine after its own writes and keeps `Close`. On `ErrCloseDeferred` the closer logs one warning naming the session's id and goes on: the close returns by its deadline (L3, L21), and it is not a log-close error of `Agent.Close` (L15); `late`'s error, when not nil, is logged with the session's id. Until the stuck write returns, the id's writer lock is held, so a `session/load` of it, or a resume's `Store.Open` (RS4), is refused as for any held lock (`Store.Open`); a process that exits first releases the lock with it, and L10 reconciles. The seal (E9) is set without waiting for `liveSession.appendMu`, which the stuck append holds (BR60: "the seal does not wait for an append in flight"). With BR60: `fileLog.Append` reads `fileLog.closed` before it waits for `fileLog.mu` and again once it holds it, so an append begun after `CloseBy` or `Close` began is refused at once, and one already waiting behind the stuck write is refused when it gets the mutex, each before any write or create; the stuck write, already past both checks, lands before the file closes. A test hook, `fileLog.beforeWrite`, nil outside tests, runs under `fileLog.mu` before `fileLog.write` writes | `TestFileLogClosed_0089`, legs `held_past_deadline` (a written log; an append's write held at `fileLog.beforeWrite`; `CloseBy` with `at` 50 ms ahead returns `ErrCloseDeferred` while the write is still held, read from the hook's channel, not a clock; an `Append` started after it returned is refused at once, while the write is still held; `Store.Open` of the id refused while the write is held; the write let go: the held append returns nil, `late` is called once with nil, then `Store.Open` succeeds, and the file holds the held line and no line after it) and `free_closes_at_once` (no write held; `at` already past: `CloseBy` closes and returns nil, `Store.Open` succeeds at its return, `late` never called), each run `-race -count=50`; `TestMinionClose_0089/log_write_stuck_at_deadline` (the root on a `session/jsonl` store; one of its appends held at ~~`fileLog.beforeWrite`~~ *(2026-12-23, BR63, "Test-only package, like 0092 (Recommended)": the same point of `fileLog.write`, under `fileLog.mu`, reached through `jsonltest.SetBeforeWrite`, whose hook holds the first write to the root's file by its path; `fileLog.beforeWrite` stays the hook of `session/jsonl`'s own legs)*, `closeWait` 50 ms: the `session/close` returns while the write is still held; one warning names the root's id; the write let go, `Store.Open` of the root's id succeeds once `late` has run), `-race -count=50` | PLBR62a: `CloseBy` waits for `fileLog.mu` without bound, as `fileLog.Close` (the close does not return while the write is held: both `held_past_deadline` and the wired leg fail on their bound); PLBR62b: the deferred goroutine dropped (`CloseBy` returns at `at` and never closes: `Store.Open` stays refused after the write is let go, in both legs); PLBR62c: `fileLog.Append` reads `fileLog.closed` only once it holds `fileLog.mu` (`held_past_deadline`'s second append, started after `CloseBy` returned, waits behind the held write and does not return within the leg's bound) | P5 |

#### BR, continued. The owner's rulings on P5 pass 2's open rows (2026-12-22)

The owner ruled pass 2's two open rows on 2026-12-22, quoted: **"One more record pass (Recommended)"** (BR61) and **"Bound it by the
deadline (Recommended)"** (BR62, decided in its row above). P5 pass 3 is BR61's record pass, written before any code. Its read-only
scan, every Go file at `2851de8`, matched each name P5 deletes as a word (the names table's P5 deletion row; `closeMinion`,
`afterMinionTaken`, `afterForegroundEnd`; the fields `afterRunEnd` and `expiry`; `spawnWritten`, `keptSpend`, `keepSpend`, `stopOf`;
the holder's helpers `watchTurn`, `endWatch`, `leftTurn`, `deferredMCP`, `closeDeferred`) and the fixture's accessor `.link()`; a
control name, `minionTask`, counted 22 (a tree with no Go file gives 0 and exit 1). The generic words (`deferred`, `links`, `expiry`,
`stopOf`) also match prose and other packages' symbols; every such hit outside P5's Files was read and is not one of these names. Each
row below is decided from the rows it cites. Restating a kept test is allowed only where a row says so: BR61b to BR61o say so for the
legs they name, and no other. A leg a row retires is deleted with the row of 0076 or of this record that it held, named in the row.

| Row | Condition | Status | Outcome | Test | Plant | Phase |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| BR61a | the holder's members and every production reader of `Agent.links`: `minionLink` holds the root's minion sessions (`minions`, BR38), its one `minionConn` (`client`, BR15, BR16), the context its claimant writes under (`ctx`, R137), and is where the root's tree is made (`linkFor` sets `liveSession.runs`), only while the root is live (BR23). P5 deletes `minionLink`, `linkFor` and `Agent.links` (the names table), and `acpserver/minionsession.go` `Agent.openMinion`, outside P5's Files, calls `linkFor` | decided: by BR16, BR23, BR55, MR15, K6 and R21, which decide it | each member finds its home: the map is the root's `liveSession.minions` (BR55); the root's one `minionConn` (BR16) is the root's `liveSession.minionConn`, made under `Agent.mu` at the root's first minion open with `linkFor`'s negotiation (BR15), once (a second open meanwhile takes the first's); the root's tree, `liveSession.runs`, is made with the root at its open, since `claimTurn`'s `Tree.BeginTurn` and the publish's shutdown of a root opened after the input's end (MR15, T14 `root_opened_after_input_end`) read it for every root; the claimant's context goes with the claimant (K6, X5); BR23's liveness rule is the fence's (A7, L4, L11) and BR20's publish check, as BR23 says ("Kept until P5's fence (L4, L11) replaces them"). Each reader: a start's Phase A, `minionRunner.admit` (`acpserver/minion.go`; `minionTask`'s from P5, BR61c), drops `linkFor` and admits into the root's `runs`, whose fence refuses a closed root with A7's text where `linkFor` refused "minion: root <id> closed"; `Agent.openMinion` (`acpserver/minionsession.go`, which joins P5's Files) drops `linkFor`, gives the minion's peer the root's `minionConn` and reads the opened session from the root's `liveSession.minions`; `newSessionOn`'s publish and `liveLocked` (`acpserver/agent.go`), `descendants` and `releaseMinionTerminals` (`acpserver/minion.go`) and `minionConn.minionOf` (`acpserver/minionconn.go`) read the root's set; `askRoot`, `runsOf` and `trackedRun` (`acpserver/minionbg.go`) read the root's `minionConn`, a root with none having no gate and no runs, as with no holder. A root's close takes its minions out of its set at its step (5), beside its log; of those, a session its run's own close has closed (L23) is not closed again (L5's once-guard), one whose run is abandoned and still going is closed by that run's own `Ending` (RS4, L16), and any other is closed there, its terminals released through the root's `minionConn` (R21); `Agent.Close` does the same for each root it takes *(2026-12-23, P5a pass 2's stop, the owner's ruling quoted: **"Hooks before open + allow pass 3 (Recommended)"**, whose option read: "Amend BR61a: the four tests pass their hooks before the root opens, through an unexported Options field; their assertions are unchanged. One record amendment and four tests' setup, then P5a pass 3." A root's tree takes its test hooks when it is made, at the root's open, from `Agent.treeHooks`, which `New` sets from the unexported field `Options.treeHooks` (nil outside tests, so production cannot set it); no test writes `Agent.treeHooks` after its root opened. The four kept legs that set it after their fixture opened the root, where P4's `linkFor` made the tree at the first minion, pass their hooks in `Options.treeHooks` to the fixture instead, before the root opens, with their assertions unchanged: `TestMinionSpawn_0089/commit_before_go/drop_at_before_commit` and `TestMinionSpawn_0089/commit_before_go/drop_after_commit_noop` (`acpserver/miniontask_0089_test.go`), `TestMinionClientLimits_0089/queued_id` and `TestMinionCloseClaims_0089/start_window` (`acpserver/miniontree_0089_test.go`). A hook that names the fixture reads it through a variable the leg sets before its first start. The claimant's context, `minionLink.ctx`, moves to the root's `minionConn` as `minionConn.ctx`, made by the same call, and goes with the claimant (P5a pass 1's placement))* | BR55's `TestMinionRun_0089/own_close_keeps_readable`; BR15's `TestMinionConn_0089/negotiated`; bg6's `root_closed` (R331 through A7), unchanged; the legs that read the holder, as BR61b says | PLBR55a, PLBR55b; PLBR15 | P5 |
| BR61b | the fixture's accessor `minionFixture.link` (`acpserver/minion_0076_test.go`), the holder of `f.a.links`, read by kept legs in ten test files: `f.link().client` (the root's `minionConn`: its gate, run set, terminals and `Negotiated`) and `f.link() != nil` (a holder made, or not yet swept) | decided: by BR16, BR55, BR61a and BR23 | the accessor is deleted with `minionLink` (the names table); each `f.link().client` reads the root's `liveSession.minionConn` in its place, and each `f.link() != nil` reads whether the root's `liveSession.minions` holds a session; every assertion is unchanged. The legs: `acpserver/minion_0076_test.go` `linkClosedRootClosedWhileOpening` (R331; its wait reads the root's set); `acpserver/minionask_0076_test.go` `waitAsked`, `questionFallbackDepth2`, `questionCancelBeforeAnswer`, `questionAfterRootClosed`, `fsRootClosed`, `fsTerminalCwd`, `fsTerminalForeignID` and `fsTerminalReleased` (their closes as BR61d); `acpserver/minionbg3_0076_test.go` `lifecycleLateUpdateDropped` (R409); `acpserver/minionbg5_0076_test.go` `questionRootAndMinionOneGate` and `acpserver/minionbg7_0076_test.go` `questionRootCancelledAtGate` (R420, the gate); `acpserver/minionentries_0076_test.go` `entriesSpawnAppendFails` (R375), `sweptOf` with `rollUpPastCloseWaitStopping` and `rollUpPastCloseWaitCloseOneEnd` (R465, R21); `acpserver/minionrun_0076_test.go` `TestMinionParentSwitch_0076` (R132); `acpserver/miniontask_0089_test.go` `dropOf` (BR35) and `TestMinionConn_0089/negotiated` (BR15); `acpserver/miniontree_0089_test.go` `holdSpawn` (its `stopOf` already BR57's `OnStop`); `acpserver/turn_0089_test.go` `TestRunTurn_0089/minion_sends_through_its_conn`. `linkClosedLinkAfterRootClosed` (R331, `linkFor` called after the root's close) is restated: a `minion` start under the closed root is refused by the fence with A7's text, "The session is closing; no minion can start.", and nothing is written, as BR23 hands R331's liveness clause to the fence *(2026-12-23, P5a pass 4, the owner's ruling quoted: **"Keep f.link()"**, not the recommended option: `f.link() != nil` reads as written, whether the root's `liveSession.minions` holds a session, and P5a pass 3's reading of it as `rootConn() != nil` is reverted. Consequence, accepted by the owner: in `entriesSpawnAppendFails` (R375) the start fails before any session opens, so the block that checks the node removed and the place given back (A9) never runs and that leg's A9 checks cannot fail until P5b; A9 itself is still pinned by `TestMinionSpawn_0089/spawn_append_fails`' `heldIDs` check. P5b restores a failing check there (0089-PLAN P5b, "P5b restores two failing checks"). A second note, not ruled: `spawnAppendFails` sets its limit after its root opens, so its `slotFree` check is vacuous; recorded for P5b beside the first.)* | the legs as listed, assertions unchanged but `link_after_root_closed`'s, restated | as each leg's row (M8 guards; PLA7 on `link_after_root_closed`) | P5 |
| BR61c | `minionRunner`, `minionRunner.Start` and `minionRunner.startBackground` are deleted in P5 (the names table), and the architecture's `minionTask` bullet says `minionTask` "replaces `minionRunner` … implements `subagent.Runner` over the tree", while P3 built `minionTask` as one run's owner; 33 calls `(&minionRunner{a, parent}).Start(…)` in ten test files, four outside P5's Files (`acpserver/minionbg2_0076_test.go`, `minionbg6_0076_test.go`, `minionrun_0076_test.go`, `miniontask_0089_test.go`), and the tool's offer (`acpserver/minion.go` `subagent.NewTool(&minionRunner{a, s}, …)`) need the `subagent.Runner` that replaces it | decided: by the names table, "What happens to the built code" (`acpserver/minion.go`: "`minionRunner` go") and the `minionTask` bullet | `minionTask` implements `subagent.Runner` for one parent: it gains a `parent` field, and `minionRunner`'s `Start`, `admit` and `Usable` become its methods, `startBackground`'s body folded into `Start`'s background path; `Start` makes the run's own `minionTask`, which owns the run goroutine as at P4. The offer and each test call become `(&minionTask{a: a, parent: p}).Start(…)` with the same arguments; no assertion changes. `subagent/tool.go` reads only `subagent.Runner` and is unchanged | the 33 calls, assertions unchanged; `acpserver` compiles with no `minionRunner` | none: a placement (every leg that starts a run holds it) | P5 |
| BR61d | `Agent.closeMinion` (the names table: built P3, deleted P5; BR21: "P5 replaces it with L16's and L23's own close") and its hook `Agent.afterMinionTaken` ("deleted with `closeMinion` in P5"): its callers, one production and thirteen test calls in five files | decided: by the names table, BR21, BR55, L9, L13, L16, L23, X1, X5, X6 and B16, which decide it | **deleted**, with its hook; no wrapper is kept, since in P5 a minion is closed only by its run's own `Ending` (L16, L23) or with its root (BR55, BR61a), and a wrapper would be a third close no row decides. Each caller: (1) production, `minionTask.runBackground`'s opened-mark failure (R424): the run's own close at its `Ending` (L16, L23, BR21); bg6's `opened_append_fails` unchanged. (2) L9's `TestMinionClientLimits_0089/unknown_id/closed` (`acpserver/miniontree_0089_test.go` `clientLimitsClosed`): restated, the minion closed by its root's `session/close` (BR55); its id is then "unknown session", L9's outcome; PLL9 is PLBR55b. (3) BR30's `TestMinionClose_0089/claim_in_close` and `claimed_first_cancelled` (`acpserver/miniontask_0089_test.go`): retired with `closeMinion` and its hook, and PLBR30a and PLBR30b with them: their race, a claim between a direct close's cancel and its removal, has no P5 path, since a minion's own close runs on its run goroutine after its turn's release (L16, L23) and a root close's stop of a claimed turn is T4's and T14's (`session_close`). That function leaves `acpserver/miniontask_0089_test.go`, which frees its name for P5's `acpserver/minionclose_0089_test.go` in the same package. (4) BR31's `TestMinionInfo_0089/unknown_parent`: restated, `m0`'s root closed by its `session/close` before the guard is called (out of its set, BR55), so the guard's first check refuses "unknown parent session", BR31's outcome; PLBR31p kept. (5) R332's `TestMinionListHidden_0076/closed` (`acpserver/minion_0076_test.go`): restated, `m1` a background minion whose run ends by itself (its own close, L23), after which `session/list` gives only the root (BR55: an ended minion is in its root's set, never in `Agent.sessions`). (6) R335's `TestMinionLinkClosed_0076/children_closed` and `child_opening_as_parent_closes`: retired with `closeChildren` (the names table; X1 retired R335 over the link, BR21 kept only the helper's): their outcome is B16's (a parent's `Ending` stops and joins its children, `TestMinionDepth2_0089/parent_ending_joins_children`, its wired depth-2 leg in P6) and A8's (`TestAdmit_0089/parent_stopping_refused`). (7) R21's `fsTerminalForeignID` (`acpserver/minionask_0076_test.go`): restated, its closer the root's `session/close`, which releases its minions' terminals (BR61a); "released once" unchanged. `fsTerminalReleased`'s first part (a minion's close releases its terminal): retired with `closeMinion`; its outcome is the same test's fourth part, a run's end releasing its terminal (L16); its other parts unchanged. (8) R354's `TestMinionSharesMCP_0076/minion_close` (`acpserver/minionshare_0076_test.go`): restated, the `closeMinion` call dropped: `s2` is a run of the root's `minion` call, whose own close keeps the root's MCP servers (L23); the assertion unchanged. (9) R365's `TestMinionSharesMCP_0076/abandoned_turn` legs `left_earlier`, `left_earlier_ended`, `left_during_close` and `left_during_parent_close` (`abandonedTurn`, `leftDuringClose`): retired with R365 (X6) and `leftTurns` (the names table); L13's `TestMinionClose_0089/mcp_after_drain` and `TestAgentClose_0089/mcp_of_undrained_tree` hold the outcome (BR56's dated note). (10) BR17's `TestMinionRun_0089/closed_before_claim/minion_closed` (`acpserver/miniontask_0089_test.go`): retired with `closeMinion`: its premise, a minion out of its root's set while its root lives, has no P5 path (BR55). Its sibling `root_closed` is restated: its wait for the claimant's log line ("earlier claimant") becomes a wait for the run's `Done` (K6: no claimant writes); its assertions are kept (no entry appended to the minion's log, no turn claimed). PLBR17c moves to `root_closed`, whose minion leaves its root's set at the close's step (5) (BR61a); if P5's build finds that leg refused by the context check alone, so that PLBR17c cannot fail, P5 stops for the owner with three options before its commit (as BR52's probe) | the legs as listed | PLBR55b (as PLL9); PLBR31p; PLA8; PLBR17c (moved, under the stop above). Retired: PLBR30a, PLBR30b | P5 |
| BR61e | `acpserver/minionbg3_0076_test.go` `lifecycleExpiryFreesSlot` (R419, Q197; BR34): a deaf minion expired by the claim stays tracked; fork and clone refused; the next background call's minion queued; P5 deletes the expiry (`turnExpiry`, `expireRun`) | decided: by X5, T4, T8, T13 and B20 | **restated**: the expiry's claim (X5) becomes the root's `session/cancel` (T4): the deaf minion's node stays `Stopping` and tracked until its real end; fork and clone of it are refused "in progress" (T8); the next turn's background call's minion is `Queued` with no model call while the deaf turn is held (B20; T13: the new prompt ignores the `Stopping` run), and starts once that turn ends | the leg, restated | PLB20 (a slot given back at the stop: the next minion runs while the deaf turn is held) | P5 |
| BR61f | `acpserver/minionbg3_0076_test.go` `lifecycleClaimantHeld` (R464's claim timer, R447): the run claimed `closeWait` after the cancel while the root's own tool holds the turn | decided: by X5 | **retired** with R464's claim timer and R447's claimant `stopping` (X5); its BR34 half, a second minion queued until the held run's turn ends, is BR61e's | — | — | P5 |
| BR61g | `acpserver/minionbg5_0076_test.go` `compactionStopping` (R447's claimant, R28): a run a claimant ended while its turn runs is listed `stopping`, then `interrupted`; it calls `expireRun` | decided: by X5, E6 (BR45), T4 and B12 | **restated**: `expireRun` becomes the root's `session/cancel` (T4, `CauseTurn`): `s2` is listed `stopping` while its stopped run's turn runs (E6 as BR45 narrows it: its node `Stopping`), then `cancelled`, its end's status (B12), once its turn has released | the leg, restated | PLE6; PLBR45a | P5 |
| BR61h | `acpserver/minionbg7_0076_test.go` `lifecycleExpiryEndsEveryStuckRun` (R419, R429): a cancelled response ends every minion that outlasts `closeWait` by the claim | decided: by X5 and K6 | **retired** with R419's claim (X5): no claimant ends a run (K6); a cancelled turn's bounded wait is T4's `TestMinionLifecycle_0089/cancel_bounded`, and each run ends by its own goroutine | — | — | P5 |
| BR61i | `acpserver/minionbg7_0076_test.go` `backgroundNoTurnNoCall` (R91, R416): a start outside any turn delivers its report; its last step calls `expireRun` after the run's end and asserts it wrote nothing | decided: by X5 | **kept**, its last step (the expiry after the run's end, R416) removed with X5; R91's assertions unchanged | the leg | M8 (its 0076 plant where re-run) | P5 |
| BR61j | `acpserver/minionentries_0076_test.go` `usageStoppingWhileTracked` (R447, R448): a claimed run shows `stopping` at the roll-up's cost until its turn releases; it holds `afterRunEnd` | decided: by X5 | **retired** with R447's claimant `stopping` (X5); `stopping` in P5 is E6's `TestMinionUsageLine_0089/stopping_from_tree` and BR45's `end_written_shows_status`; R448's own-file spend after a claim has no claim to follow | — | — | P5 |
| BR61k | `acpserver/minionreleased_0076_test.go` `releasedNoCallAfterClaim` (R446): when the held call is let go after the expiry's claim, the minion makes no model call and its turn ends cancelled | decided: by R446, X5 and T4 | **restated**: the expiry's claim becomes the root's `session/cancel` (T4); once the held call is let go, the minion's loop makes no further model call and its turn ends cancelled, R446's outcome, as BR55 restates R459's leg in the same file | the leg, restated | M8 | P5 |
| BR61l | `acpserver/minionbg3_0076_test.go` `lifecycleCloseVsGoroutine` (R416, foreground and background): the close's claim writes the end and the goroutine's real end writes none; it holds `afterRunEnd` | decided: by X5 and K6 | **retired** with R416's claim (X5): each run writes its own end (K6); L2's `within_deadline` and L3's `deaf_tool_abandoned` hold one end per spawn | — | — | P5 |
| BR61m | `acpserver/minionentries_0076_test.go` `rollUpNeverClaimed` (R388): it calls `waitTurn` and `claimsOf` directly before its roll-up checks | decided: by the names table (`waitTurn` deleted P5) | **kept**, its three `waitTurn` checks removed with `waitTurn`; its precondition on `claimsOf` and R388's roll-up checks (one roll-up; a run whose turn ran and ended is not estimated) unchanged | the leg | M8 | P5 |
| BR61n | `acpserver/miniontask_0089_test.go` `runPanicClaimedFirst` (`TestMinionRun_0089/panic_per_step/claimed_before_panic`, BR18, R416): a close's claim wrote the run's end before its turn panicked; it holds `afterRunEnd` | decided: by X5, K6, L3, E9 and BR18 | **restated**: the root's close, its `closeWait` past, abandons the run whose turn is held; the turn then panics: the recovered run's end writes are refused by the seal (E9, L3), the parent's file holds no end of the run (K6), and the panic is logged once (BR18); it waits for the run's `Done`, not a hook | the leg, restated | PLL3b (no seal check: the recovered run writes its end into the closed root's log) | P5 |
| BR61o | `acpserver/miniontask_0089_test.go` `runEndPanicReentered` (`TestMinionRun_0089/end_write_panics/foreground_reentered`, BR29): it panics at `afterForegroundEnd`, which P5 deletes | decided: by BR55 ("each P5 leg that held either hook holds it") | **kept**, held at `Agent.afterEndWritten` in place of `afterForegroundEnd`; its assertions unchanged | the leg | PLBR29e (the guard's given-up check deleted), unchanged | P5 |
| BR61p | P5's Files against the scan | decided: by BR61a to BR61o | join P5's Files: `acpserver/minionsession.go` (production: `Agent.openMinion`, BR61a); `acpserver/minionask_0076_test.go` (BR61b, BR61d); `acpserver/minionbg2_0076_test.go` and `acpserver/minionbg6_0076_test.go` (BR61c only); `acpserver/minionrun_0076_test.go` (BR61b, BR61c); `acpserver/miniontask_0089_test.go` (BR61b, BR61c, BR61d, BR61n, BR61o); `acpserver/turn_0089_test.go` (BR61b). `acpserver/minion_0076_test.go`, listed by BR56 for the helper alone, is widened to BR61b, BR61c and BR61d. The files already in P5's Files take the rows that name them | step 0's Files mode over the names in the deletion row, `Agent.closeMinion`, `Agent.afterMinionTaken`, `Agent.afterForegroundEnd` and `minionFixture.link`, against the amended list, exit 0 | none: a placement | P5 |

#### BR, continued. The owner's ruling on P5a pass 1's stop (2026-12-23)

P5a pass 1 stopped before code: BR62's wired leg, an `acpserver` test, must hold one of the root's log writes at `fileLog.beforeWrite`,
an unexported field of `session/jsonl`'s unexported `fileLog`, and the names table gave `session/jsonl` one exported name,
`ErrCloseDeferred` (the PLAN's "P5a, pass 1 (2026-12-23)"). The owner ruled, quoted: **"Test-only package, like 0092 (Recommended)"**.

| Row | Condition | Status | Outcome | Test | Plant | Phase |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| BR63 | a test of another package (BR62's wired leg in `acpserver`) must hold a `session/jsonl` log's write under `fileLog.mu`, and `session/jsonl` exports no hook | decided: **"Test-only package, like 0092 (Recommended)"** | `session/jsonl/internal/seam` holds one hook, `func(path string)`, read by `seam.BeforeWrite` and swapped by `seam.SetBeforeWrite`, which returns a restore putting back what was set before; both take one `sync.RWMutex`, so a swap and a write's read never race. `fileLog.write`, under `fileLog.mu`, runs `fileLog.beforeWrite` when set, then the seam's hook when set, with the file's path, before it writes. `session/jsonl/jsonltest.SetBeforeWrite` is the seam's swap for other packages' tests. Archtest rule 15 refuses any import of `session/jsonl/jsonltest` from non-test code, as rule 14 does `internal/fsaccess/fsaccesstest`'s; Go's internal-directory rule keeps every package outside `session/jsonl` from importing the seam. Outside tests the hook is nil and a write reads it once under the read lock | `TestImportRules`' rule 15 cases (`rule 15 module`, `rule 15 production code`, `rule 15 jsonl itself`, `rule 15 tests may import it`); `TestSetBeforeWriteRestores` (the hook sees a written log's write with its path; nested sets restore in order; after the last restore no hook runs) and `TestSetBeforeWriteConcurrent` (sets, writes and restores from several goroutines, under `-race`), in `session/jsonl/jsonltest/jsonltest_test.go`; BR62's wired leg through `jsonltest.SetBeforeWrite` | PLBR63a: `checkRule15` returns no violation (`rule 15 production code` fails); PLBR63b: a production file of `acpserver` imports `jsonltest`, leaving the seam settable from production code (`rule 15 module` fails on the real module) | P5 (P5a) |

#### BR, continued. The owner's rulings on P5b pass 1's stop (2026-12-23)

P5b pass 1 stopped at its step 0, before code (the PLAN's "P5b, pass 1 (2026-12-23)"): g10 failed on names P5a deleted, eight kept
`_0076` legs contradict P5b's close and no row named them, and two readings were put with them. The owner ruled, quoted: **"Move P5 rows
onto P5a-P5d now (Recommended)"** (BR65), **"Record pass: row BR64 (Recommended)"** (BR64) and **"Confirm (a); add the export now
(Recommended)"** (BR66, BR67). Each cite below was re-grounded at `9086ba6`. BR64's legs are all in `acpserver/minionbg3_0076_test.go`,
`TestMinionLifecycle_0076`, already in P5b's Files.

| Row | Condition | Status | Outcome | Test | Plant | Phase |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| BR64 | with no claim at a close (K6) and a close-cancelled run ending `interrupted` (L2), eight kept legs fail (a probe on a scratch clone of `9086ba6`, the PLAN's "P5b record pass"): each awaits an end the close's claim wrote, or `cancelled` from the close; X5 retires their rows' claim, and no row named the legs | decided: **"Record pass: row BR64 (Recommended)"** | each leg retired or restated, its assertions otherwise kept. (1) `close_wait_expired_entries/background_deaf` and `…/foreground_deaf` (R137, R417; `lifecycleCloseWaitExpired`): **retired** with X5 (R137's close-written end and estimated roll-up, R417's claim); a deaf run past the deadline is abandoned (K6), held by L3's `TestMinionClose_0089/deaf_tool_abandoned`. (2) `agent_close_writes_entries` (R417; `lifecycleAgentCloseWritesEntries`): **retired** with X5; `Agent.Close` writes no entry for an abandoned run, held by L6's `TestAgentClose_0089/many_roots_one_deadline` and L15's `…/abandoned_returns_nil`. (3) `close_deepest_first` (R421; `lifecycleCloseDeepestFirst`): **retired**: both runs are deaf, so under K6 no one writes the ends whose order it checks; the depth-2-first order is held by structure, E8's `TestMinionClose_0089/depth2_before_depth1_rollup` (B16, P5c), and is unguarded between P5b's commit and P5c's. (4) `close_cancels_and_waits` (R84; `lifecycleCloseCancelsAndWaits`): **restated** to L2 and B13: the end is `interrupted`; the close answers after the model call was cancelled, with one end, one report and one roll-up, as before. (5) `close_drops_queued` (R429; `lifecycleCloseDropsQueued`): **restated** to K6, L2 and DF3: `closeWait` set to 5 s, a bound a pass never reaches (the queued run's own end is written on its cancel); the queued run never opens and makes no model call, and its one end, written by its own goroutine, is `interrupted`; the deaf `s2` is abandoned and its end is not awaited. (6) `reconcile_skips_tracked` (R429; `lifecycleReconcileSkipsTracked`): its reconcile half unchanged (no end and no roll-up of the tracked queued run at the prompt); its close half **restated** as (5): `closeWait` 5 s, the queued run's own `interrupted` end awaited, `s2`'s not. (7) `reload_after_close_no_second_rollup` (R406; `lifecycleReloadAfterClose`): **restated** to K6 and L3: the deaf `s2` is abandoned at the close and the root's file sealed; once the close has answered, the root's file holds no end of `s2`; `s2` is then released and its run awaited, its late writes refused by the seal; the reloaded root's prompt reconciles it, and R406's check stands, one roll-up and one end of `s2` in the root's file | the eight legs as the outcome says, in `TestMinionLifecycle_0076`; retired legs are deleted with their helpers' last callers | PLBR64a: a run the close cancels writes `cancelled` (leg 4 fails on its status); PLBR64b: a run cancelled while `Queued` writes no end of its own (legs 5 and 6 fail on "no end of the queued minion"); PLL3b, the seal check removed (leg 7 fails: the released run's end is in the closed root's file before the reload) | P5 (P5b) |
| BR65 | P5a's commit (`9086ba6`): g10 with `--built` through `P5a` fails on the names P5a deleted, since the names table gave each P5 name the phase `P5`, which no sub-phase's step 0 can list as built; and `Agent.linkFor`, cited twice, had no row (the bare `linkFor` does not cover a method) | decided: **"Move P5 rows onto P5a-P5d now (Recommended)"** | each P5 name in the names table carries its sub-phase (the table's dated note lists them); `Agent.linkFor` joins P5a's deletion row beside `linkFor`; `closeLink` and `runBackground` go on P5a's deletion row, each already gone at P5a's commit (`closeLink` in P3, the P3 pass 1 note; `5cc4f77`'s `Agent.runBackground` replaced in P3 by `minionTask.runBackground`, which follows `minionTask`'s row); each sub-phase's step 0 runs g10 with `--built` listing the sub-phases committed before it. ~~`askGate`, which no sub-phase's Goal or row deletes, keeps `P5` and is open ("Open rows")~~ *(2026-12-23, **"Keep it (Recommended)"**: `askGate` leaves the deletion row and stays, per G1)* | g10 with `--built P0,P1,P2,P3,P4,P5a` over both records at `9086ba6`: exit 0; before the move, exit 1 with seven `FAIL` lines (`minionRunner.admit`'s row, `minionRunner.Start` twice, `Agent.linkFor` twice, `minionRunner.startBackground` twice) | none: a placement; the red run is g10's failing input | P5 (P5b's step 0) |
| BR66 | P5b's Goal names `closeSessionOn`'s steps (1) to (8), whose step (1) adds the root to `Agent.closingRoots` (L26), which L5's PLL5b leg and L13's `mcp_of_undrained_tree` need, while P5c's Goal and rows hold L26 | decided: **"Confirm (a); add the export now (Recommended)"**, its part (a) | P5b builds `Agent.closingRoots` inside steps (1) to (8), as L26 states it (keyed by `*liveSession`, two marks, added in the section that takes the root out of `Agent.sessions`, removed by whichever of step (8) and the drain hook runs second), and `Agent.Close` reaches a closing root through it (L5, L13); L26's legs stay P5c's; step (3)'s `inputEnded` half stays P5c's | L5's `TestMinionClose_0089/two_closers` (its `afterRemove` leg) and L13's `TestAgentClose_0089/mcp_of_undrained_tree` (P5b); L26's `TestAgentClose_0089/closing_roots` (P5c) | PLL5b, PLL13 (P5b); PLL26a to PLL26e (P5c) | P5 (P5b; L26's legs P5c) |
| BR67 | a minion's run in `acpserver` must read its node's stop signal (B12: "the run reads the cause from its signal"; B13; MR14's waits, T4, T5, T14), but `Node.stop` is unexported, `Tree.Lookup`'s copy leaves unexported fields zero (BR33) and `Node.Done` gives only the end: no export reaches it, a forecast stop of P5c | decided: **"Confirm (a); add the export now (Recommended)"**, its part (b) | `subagent` exports `func (n *Node) Signal() *StopSignal` in `subagent/tree.go`, beside `Node.Done`: the node's one stop signal, made at `Tree.Admit`'s registration and never replaced, read without `Tree.mu` (its own lock guards its fields, as `Node`'s doc comment says); the same pointer on every call; read on the `*Node` that `Guard.Commit` returns, while a `Tree.Lookup` copy's is nil. A run reads `Signal().Stopped()` and `Signal().Cause()`; nothing else is exported (the node's context stays unexported). Built in P5c, which first reads it | `TestTreeAPI_0089/node_signal` (in `subagent/tree_0089_test.go`): after `Guard.Commit` the signal is open with `CauseNone`; `Tree.Stop(id, CauseUser)` closes it with `CauseUser`; another node's, closed by `Tree.Shutdown(CauseClose)`, carries `CauseClose`; two calls give the same pointer; a `Tree.Lookup` copy's is nil | PLBR67: `Node.Signal` returns a fresh `&StopSignal{}`, not the node's (the leg fails: not closed after `Tree.Stop`) | P5 (P5c) |

#### RS. Resuming a run that is still stopping (MR10)

The owner asked for option 3, "Resume under a new id", to be evaluated with the original driven to a full stop and cleaned up. The
evidence: the original's file is held by its writer lock until its own log closes (`session/jsonl/store.go` `Store.Open` takes it with
`filelock.TryLock` and refuses a held one; `Store.Read` reads without it; `fileLog.Close` releases it); its tool trees end through 0087's
ladder at source when its context ends (0087 R7, R15, R26, R27, built in 0087 P1: `internal/proctree`), and a deaf MCP call's server is
stopped (0087 R11); 0087's per-scope registry and `StopAll` (0087 R23, R30) are 0087 P2's, ~~after this PLAN's P14~~ *(2026-12-19: after 0089 P5, the owner's ruling "After 0089 P5 (Recommended)", 0087-MADR's R56 as amended)*; Go cannot stop a
goroutine from outside, so a deaf in-process `Run` keeps its run alive until the process exits. No reference runs a replacement beside a
child that is still stopping: codex `0e2abb4` `codex-rs/core/src/agent/control/legacy.rs` `shutdown_live_thread` (used by `close_agent`)
waits `wait_until_terminated` before it releases the agent's registration, and `codex-rs/core/src/agent/control/resume.rs` `resume_agent`
returns the live thread when one is loaded, so codex never holds two runs of one id; opencode `81e0162`
`packages/core/src/session/run-coordinator.ts` `run` waits a stopping execution out, then runs fresh ("A stopping execution refuses
joiners … Wait it out, then run fresh"); `packages/core/src/session/stop-tree.ts` `stopTree` marks before it cancels. That settles RS1 to
RS5; how the resume call waits (RS6) is a preference the evidence does not settle, which the owner ruled (MR12).

| Row | Condition | Status | Outcome | Test | Plant | Phase |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| RS1 | `resume: <id>` of a minion whose run is still stopping: a live tree's `Stopping` node with `done` open (T11, T13), or an abandoned run of a closed root still going in this process (`Agent.abandoned`, L14) | decided | the id's file is never re-opened (its lock is the original's); the replacement never runs beside the original: it opens only after the original's `done` has closed | `TestMinionResume_0089/still_stopping_never_alongside` (an abandoned original whose tool ignores its context: while its `done` is open the replacement makes no model call and no file; once the tool is released and the original ends, the replacement opens) | PLRS1: the replacement opened at once (a model call while the original runs) | P13 |
| RS2 | the replacement's identity | decided (option 3, evaluated) | a new id (`Agent.newID`); a new spawn entry in the asking parent's log carrying `resumedFrom: <old id>` (an optional member: E5 holds); a new file seeded with the old file's entries, read without the lock (`Store.Read`) after the original's end; ownership checked on the old file's `ParentSession` (M6). The old spawn keeps exactly one end (RS4), so no spawn ever has two runs and reconcile's pairing of spawns and ends stays one to one | `TestMinionResume_0089/new_id_carries_history` (the new file begins with the old file's entries; the parent's log holds the old spawn and its one end, then the new spawn with `resumedFrom` and its end); `TestMinionEntries_0089/resumed_from_read_by_v0_13_0_shape` (the spawn entry decoded into the `v0.13.0` struct, copied into the test) | PLRS2: the replacement reuses the old id (a second spawn of one id; the test's one-end-per-spawn count fails) | P13 |
| RS3 | driving the original to its full stop | decided | nothing new: the close's `CauseClose` or the user's `CauseTurn` already cancelled its context, which runs each of its tool trees' ladder (Unix: SIGTERM and SIGCONT, `KillGrace`, SIGKILL, the reap; Windows: the job terminated), stops a deaf MCP call's server after `killGrace` (B27) and returns a pending permission call (B15); the resume adds no second cancel and no timer. A deaf in-process `Run` (B26) keeps the original alive until the process exits; L10's reconcile then ends it in the next process. Once 0087 P2 builds the registry, `StopAll` over the run's scope also stops anything left in it (0087's follow-up) | `TestMinionResume_0089/original_tool_tree_stopped` (the original's shell tool ignores SIGTERM: its process tree is gone before the replacement opens), on this macOS machine, the Linux machine and the Windows laptop | PLRS3: the original's tool context detached from its run's (its tree survives the cancel) | P13 |
| RS4 | the original's cleanup when it ends | decided | its own `Ending`, as any run's: its log sealed and closed through `Agent.closeLiveKeep` (L23), which releases the writer lock; its terminals released (L16); `done` closed once; it leaves `Agent.abandoned`; its end written into its parent's log if that log is open (a live tree's `Stopping` node, T11), else reconciled at the parent's next live prompt (L14), `interrupted`, with an interrupted report for a background run; its slot released when its tree is live | `TestMinionResume_0089/original_cleaned_up` (after the original ends: `Store.Open` of the old id succeeds, the id is out of `Agent.abandoned`, the old spawn has one end after the next prompt, its terminals are released) | PLRS4: the original's log left open at its end (the old id's lock still held) | P13 |
| RS5 | the original's own log at abandonment | decided (K6) | sealed with the root's when the closer abandons it (L3), so no write of the original lands after the deadline and the history the replacement carries is the file as it stood then | L3's `TestMinionClose_0089/deaf_tool_abandoned` (the abandoned run's own file unchanged after the deadline); RS2's test, abandoned leg | PLL3c | P5, P13 |
| RS6 | what the `resume` call does while the original's `done` is open (MR12) | decided (the owner, 2026-12-17: **"Admit it; queue until the original ends (Recommended)"**) | the resume is admitted at once (A rows; a new id, RS2's spawn entry with `resumedFrom`; `Admission.Predecessor` set) into its own state, `AwaitingPredecessor` (record pass 3), on a held place that asks no slot (RS7), and shows `Queued`, "waiting for <old id> to stop"; when the original's `done` closes, its run goroutine feeds `Next(AwaitingPredecessor, PredecessorEnded)`, which makes it `Queued`, and `Place.Ready` makes its place eligible; with a pool slot it opens (`SlotGranted`, `Opening`). `Next(AwaitingPredecessor, SlotGranted)` is refused, and so is `Next(Queued, PredecessorEnded)`. A background call returns its start text at once, a foreground one waits as any foreground minion. If the original never ends (a tool that ignores its context), the replacement stays `AwaitingPredecessor` until the user's cancel (`CauseTurn`) or a close or app exit (`CauseClose`, `CauseExit`), which ends it as B2 does (`Next(AwaitingPredecessor, Cancelled)`, `Ending`), with no session and no file and its held place given back, while the original is abandoned (L3) and reconciled in the next process (L10). While it waits it is not `Stopping`, so a parent turn that would end waits for it at T1 (T13 drops only `Stopping` nodes): a background resume behind a deaf original holds that turn too, until the user's cancel or the app's exit | `TestNext_0089/awaiting_predecessor` (core: `AwaitingPredecessor` + `PredecessorEnded` is `Queued`; + `SlotGranted` refused with an error naming both; + `Cancelled` is `Ending`; `Queued` + `PredecessorEnded` refused); `TestMinionResume_0089/queued_until_original_ends` (legs: `original_ends` — the replacement is `AwaitingPredecessor`, shown `Queued` with its message, and opens only after the original's `done` and a slot; `original_never_ends` — a tool held until app exit: the replacement stays `AwaitingPredecessor`, makes no model call and no file, and `Agent.Close` ends both within `exitWait`, the replacement `interrupted` with one end entry, the original abandoned, `Agent.Close` returning nil) | PLRS6a: `Next(AwaitingPredecessor, SlotGranted)` returns `Opening` (the core leg's refusal fails); PLRS6b: the replacement's goroutine feeds `PredecessorEnded` without waiting for the original's `done` (the `original_never_ends` leg sees a model call while the original runs) | P1 (core), P13 |
| RS7 | the pool place of a node in `AwaitingPredecessor` (the delta check's item 5, record pass 3) | decided | `subagent/pool.go` gains held places: `Pool.AdmitHeld` takes a queue place that asks no slot, counted against the queue's n as any waiter (0076 R140's refusal when every slot is taken and n wait, held or not; record pass 4: the precondition stated); `Pool.Admit` grants a free slot when no eligible waiter is queued, so a held place never keeps a later spawn from a free slot; `Pool.Release` hands its slot to the first eligible waiter in queue order, passing over held places, and frees it when none is eligible; `Place.Ready` makes a held place eligible where it stands and grants it a free slot at once when no eligible waiter is ahead of it; `Place.Abandon` gives a held place back. `Tree.Admit` with `Admission.Predecessor` set takes a held place; every other admission takes `Pool.Admit`'s. A14's count holds with held places counted as queued | `TestPool_0089/held_place` (core; legs: `admit_skips_held`, a held place queued and a slot free: `Admit` gets the slot; `release_skips_held`, a held place then an eligible waiter: `Release` hands the slot to the waiter; `ready_takes_free_slot`; `held_counts_toward_queue`, with every slot of the level taken, n held places fill the queue and the next `Admit` is refused with R140's text (record pass 4: the precondition stated; with a slot free, `Admit` takes it, as `admit_skips_held` asserts, so the leg holds only when every slot is taken); `abandon_held`); `TestAdmit_0089/with_predecessor` (core: the node `AwaitingPredecessor` on a held place, a free slot left free); wired: `TestMinionResume_0089/queued_until_original_ends`, `original_never_ends` leg (a fresh spawn admitted while the replacement waits takes the free slot and runs) | PLRS7a: `Release` hands its slot to the first queued place, held or not, as at `5cc4f77` (the `release_skips_held` leg sees the held place granted); PLRS7b: `Tree.Admit` with a predecessor takes `Pool.Admit`'s place (the `with_predecessor` leg sees the free slot taken) | P1 (core), P13 |

#### OS. Out of scope

| Row | Condition | Status | Reason |
| :--- | :--- | :--- | :--- |
| OS1 | worktrees, write claims, artifact locks, merge-back, the task board, `task_*` tools, report schemas | out of scope | K4: the follow-up record |
| OS2 | a wall-clock timeout per minion | out of scope | 0076 R79: no reference harness has one; the caps and cancel bound a run (B23) |
| OS3 | hooks, images in a minion's prompt, forks, external-ACP and A2A runners | out of scope | 0076 R77, R78, R81; `subagent.Runner` stays the seam |
| OS4 | the TUI | out of scope | 0076 R110 |
| OS5 | a cost estimate before a spawn; automatic escalation to a stronger model | out of scope | 0076 A17, A18 (R165, R166) |
| OS6 | 0087's per-scope `StopAll` at a close, and `/ps` listing minions | out of scope | 0087's own record (its R30 and R48 follow-ups) |
| OS7 | a shared prompt-cache key across sibling minions | out of scope | 0076 A13 (R159): a follow-up record with a live probe; stable prefixes are kept (N20) |

### Open rows

None. The rows open at record pass 1 and pass 2 were closed by the owner's rulings of 2026-12-17; their questions stay here as history.

*(2026-12-22, P5 pass 2: two rows are open, BR61 and BR62, found by the missing-case check over P5 as amended by BR55 to BR60. P5's
build waits for the owner's ruling on both. Recommended first, each with its cost.)*

*(2026-12-22, P5 pass 3: both closed by the owner's rulings, option 1 of each, quoted: **"One more record pass (Recommended)"** (BR61,
decided in BR61a to BR61p) and **"Bound it by the deadline (Recommended)"** (BR62, decided in its row). No row is open. Their questions
stay below as history.)*

*(2026-12-23, P5b's record pass: no state-table row is open. One names-table placement is: `askGate` (`acpserver/minionconn.go`, the
root's one-question-at-a-time gate, `minionConn.gate`) is on the P5 deletion row, but no sub-phase's Goal or row deletes it, G1 keeps
"the root's gate by direct call", and "Locks and lock order" retires only its pipe hop, which P3 removed. It keeps `P5` until ruled;
g10 checks it at the working tree, where it exists, so P5b's step 0 is not blocked. Recommended first, each with its cost: (1) it
stays: it leaves the deletion row, as a name kept from `5cc4f77` needs no row (one names-table edit); (2) P5c deletes it, a row deciding
what serialises the fallback questions in its place (a design row and its test before P5c); (3) 0086's question queue replaces it
(G1's "0086's queue from its P2"), the deletion moving to a follow-up for that record (a cross-record item). Doing nothing: the table
names a deletion no phase builds, and P5d's exit, P5 whole, would find `askGate` still in the tree.)*

*(2026-12-23, closed by the owner's ruling, option 1, quoted: **"Keep it (Recommended)"**: `askGate` left the deletion row; the root
keeps its question gate, per G1. Nothing is open.)*

**BR61, closed by "One more record pass (Recommended)": kept legs and files that use names P5 deletes.**

1. **(Recommended) One more record pass before code, as P5 pass 2 did for `acpserver/miniontree_0089_test.go`.** P5's step 0 Files
   mode runs now, read-only, over every name P5 deletes; each leg BR61 names, and any the mode adds, gets a row: kept, its setup
   moved onto P5's close or the run's own end, or retired with the 0076 row P5 retires; `Agent.closeMinion`'s fate is ruled in the
   same prompt (kept past P5 as the one direct close of an opened minion, or deleted with each caller restated); the files join P5's
   Files. Cost: one more record pass and one owner prompt before the build.
2. **A blanket clause.** The files join P5's Files under the rule its seven `_0076` test files already carry ("rewritten against the
   tree's hooks, assertions kept"), and a leg whose assertion is an expiry's or a claimant's write is retired with its row. Cost: the
   build decides leg by leg what "retired" means, against this record's rule that a restated kept test needs a row; a fourth pass on
   P5's records is likely when the build meets the first leg that fits neither.
3. **Keep `Agent.closeMinion` and the expiry claimant through P5; delete them in a later phase.** Cost: P5's Goal and K6 amended; two
   close mechanisms live together for a phase; BR57's retirements undone; more rows, not fewer (pass 1's Q3 option 2).

**BR62, closed by "Bound it by the deadline (Recommended)": an append stuck in a write at the close's deadline.** *(2026-12-22, P5
pass 3: option 1's "BR60's closed check is set as soon as that goroutine has the mutex" is decided as stricter in BR62's row: the closed
state is set before the close waits for the mutex, so the two rows agree that an append after a close is refused.)*

1. **(Recommended) The close's log close is bounded by its deadline.** At the deadline the root's close returns, as L3 says; a log
   whose `fileLog.Close` has not returned is closed by a goroutine of its own, which logs the session's id once, and its writer lock is
   released when the stuck write returns. BR60's closed check is set as soon as that goroutine has the mutex, so the write never reaches
   a second line. Cost: one goroutine per stuck log; RS4's "`Store.Open` of the old id succeeds" holds only after the write returns;
   one new leg (a `session.Log` whose write is held past the deadline) and its plant.
2. **The close waits for its log's close.** L3's "returns by the deadline" is narrowed to exclude a write stuck in the file system, as
   at the base. Cost: a stuck disk holds `session/close` and `Agent.Close` with no bound; `exitWait` no longer bounds the exit.
3. **`fileLog.Close` sets the closed state without the mutex and closes the file under the stuck write.** Cost: closing a handle a write
   is using is operating-system dependent (Windows refuses or fails the write differently); the torn-line handling (`fileLog.torn`) is
   reached from a second goroutine; the largest test surface.

**RS6, closed by MR12, "Admit it; queue until the original ends (Recommended)".** What the `resume` call does while the original's
`done` is open. RS1 decides that the replacement never runs beside the original; the original may take seconds (a tool tree's ladder,
`KillGrace` 3 s) or never end (a deaf in-process `Run`). The evidence did not settle how the caller waits: codex's `close_agent` and
opencode's `run` both block their caller with no bound, but gobble's caller is a model's tool call, and the owner's token priority weighs
against a retry loop. The options were:

1. **(Recommended, ruled) Admit the replacement now; it waits in `Queued`.** The call is admitted as any spawn (A rows, a new id, the
   spawn entry with `resumedFrom`); it shows `Queued` with "waiting for <old id> to stop" until the original has fully ended and it has a
   pool slot, then starts. Cost: one more input to `subagent.Next` (`PredecessorEnded`) and one hook; a replacement behind a deaf
   in-process tool holds a queue place until the user cancels it or the app exits. *(Record pass 3: the cost is larger than stated
   here. The replacement needs its own state, `AwaitingPredecessor`, and a held pool place (RS6, RS7); and a parent turn that would end
   waits for it at T1, since it is not `Stopping`, so behind a deaf original that turn is held too, until the user's cancel or the app's
   exit.)*
2. **Refuse at once.** The call fails with "Minion <id> is still stopping; resume it after it ends." Cost: the model must call again
   later, one model call per retry, and may start a fresh minion for the same task beside the original, which RS1 exists to prevent.
3. **Wait in Phase A, then refuse.** `Start` waits on the parent's loop goroutine for the original's `done`, up to `closeWait` (5 s),
   then admits the replacement or refuses as option 2. Cost: up to 5 s per such call during which the parent's other starts wait.

**OQ1 and OQ2, closed by MR3 and MR11.** OQ1 (G2), a minion's permission request at a client that advertised `subagents`, is
closed by MR3, "As it stands (Recommended)". Pass 1 described it wrongly: 0086 Q3 ("R86 stands", I16), BD12, M18 and Y18 already send
such a request at once under the minion's own id after the root's grant check, and 0076 Q4, "In parallel where the client supports it"
(R86), carried as N13, already decided it; DD3 ("Revisit with spec mode later") is answered by keeping them. OQ2 (S2), where the symbol
check and the Files scan live, is closed by MR11, "In go-shared, a mode of check_claims.py", the option pass 1 did not recommend: P0 and
P1 wait for go-shared's amendment, its build and its commit, the dependency pass 1 named as that option's cost.

### Consequences

* Good, because a run has one owner and one state machine: an interleaving is a cell of a table, not a new amendment (C1).
* Good, because the open is a function call under one fence: no liveness check is duplicated and no SDK close ladder is in the close
  (C2).
* Good, because runs derive from the root's tree, not the turn: only an outer cancel stops them (C3).
* Good, because every close has one deadline and returns by it; a deaf run is abandoned, not waited for, and the log reconciles it (D7).
* Good, because a user can reach minions, opt-in, from P6, so workloads find what tests do not (C5).
* Good, because the change is a net deletion: the link, the internal peer, the claims, the expiry, the reservation and `deferMCP` go.
* Neutral, because the fallback and every built behaviour stay, held by the ported `_0076` tests.
* Good, because a cause is recorded by the one act that means it (MR1): `Agent.Cancel` for the user, `Shutdown` for a close or an exit,
  so a close's status no longer depends on when the SDK cancels a context.
* Good, because gobble's CLI exits inside its runner's grace with a deaf minion (MR2), so no exit reports a killed or abandoned agent.
* Good, because every wait has one interrupt, its run's own stop signal, and every stop path closes it before any context ends (MR14):
  a new stop path is a new caller of `Tree.Stop` or `Shutdown`, not a new signal every wait must learn to read.
* Bad, because the stop signal adds one goroutine per connection (`Serve`'s watcher), one observer on the SDK's reader, and one decision
  taken from a context's cause (`claimTurn`'s check for a `$/cancel_request` that came before the request id was recorded); and record
  pass 5 adds a goroutine per drained tree (the drain hook), a second `Agent.mu` section in `claimTurn` with the `cancelEarly` mark, and
  gobble's own copy of the SDK's unexported id canonicalisation (`requestKey`), which must follow the SDK's if that ever changes.
* Bad, because P2 refactors the turn over an interface across 15 `acpserver` files, and P3 to P5 port about 20 test files.
* Bad, because no worktree isolation exists until the follow-up record: parallel writers rely on the description's guidance (every
  reference does the same; Anthropic and Cognition advise against parallel coding writers).
* Bad, because an abandoned run's end is in its parent's file only after the parent's next live prompt.
* Bad, because P0 and P1 wait for go-shared's amendment, its build and its commit (MR11), a cross-repository dependency of the kind that
  left 0076's g10 without a checker for seven phases.
* Bad, because a resume of a run that never stops (a deaf in-process tool) cannot run until the process exits, and holds a queue place
  meanwhile (RS1, RS3, RS6, RS7); a parent turn that would end waits for it at T1, so that turn is held too, until the user's cancel or
  the app's exit.

### Confirmation

The PLAN's tests, one set per decided row, each row's plant caught by that row's test; the `_0076` suite ported and passing before and
after P3, P4 and P5; `-race -count=50` with `GOMAXPROCS=2` on the Linux machine and this macOS machine for P1, P3 to P7, P11 and P13 (every phase whose gates
name g4); the whole suite on
the Windows laptop at each phase's end; `python3 scripts/check_records.py --check-all`; markdownlint with the repository's configuration;
go-shared's `check_claims.py` symbol mode (S2, S7) over both records at each step 0.

## Pros and Cons of the Options

### E1. Keep the link as built and finish P7 pass 3

* Good, because P7 pass 1 exists and P0 to P6b are built on the link.
* Bad, because Q222, R475 to R483 and the review's five cases are open, and the chain's history (R421, R466, R469, R472, R475) is that
  each fix opens the next window.
* Bad, because the three writers, the four liveness checks and the SDK's close ladder stay.

### E2. Keep the link; add an owner, a fence and structured joins

* Good, because the owner and the fence remove C1.
* Bad, because C2 stays: the open still crosses an RPC into a shared map, and every map reader still filters minions.
* Bad, because notifications are handled sequentially per connection (acp-go-sdk2 `v1.38.0` `connection.go`
  `Connection.processNotifications`), so one root's minions share one handler queue, and a panic in `Serve` is not recovered
  (`agentproc/inprocess.go`).

### E3. In-process tasks projected over ACP

* Good, because it is what codex (a tokio task per child thread in one `ThreadManager`), goose (a tokio task per child,
  `subagent_handler.rs`), opencode and kilocode (an Effect fiber per session) and Claude Code do.
* Good, because ACP's model is exactly this: the Agent creates a child and announces it with `subagent_update`; child events ride the
  parent's connection; there is no spawn request and no `parentSessionId` on `session/new` (acp-go-sdk2 `v1.38.0` `types_gen.go`
  `SubagentUpdate`; <https://agentclientprotocol.com/protocol/v2/draft/subagents.md>).
* Good, because it keeps one code path for a session (the turn function) and the `Runner` seam for an external runner later.
* Bad, because the turn's connection becomes an interface and tests that reached link internals are rewritten.

### E4. A child process per minion

* Good, because a crash of a child cannot take the parent down.
* Bad, because pi's extension, the only reference with this shape, leaks children on the parent's exit and has no shared limits; every
  question, file and terminal would need a bridge; per-minion start-up costs a process and a provider client; Windows and Unix process
  trees would be the minion's own (0087's ladder would apply to minions themselves).

## More Information

### Sources

* gobble-cli `5cc4f77`; branch `wip/0076-p7-pass1` `938fd19`; 0076, 0086 and 0087 records at `5cc4f77`; the 0076 Amendment 43 missing-case
  review of 2026-12-17 (findings restated as W1 to W5).
* acp-go-sdk2 `v1.38.0` (`0e11912`): `types_gen.go` `SubagentCapabilities`, `SubagentUpdate`, `StateUpdateRequiresAction`; `helpers.go`
  `ToolSessionRef`, `UpdateSubagent`; `connection.go` `WithMaxConcurrentRequests`, `Connection.processNotifications`, `Connection.Done`
  (handlers keep their contexts up to 5 s after the input's end); `agent_gen.go` `AgentSideConnection.handle` and `cancelTurns` (the
  prompt contexts cancelled before `Cancel` and before `CloseSession`); `serve.go` `ServeAgent`; `agentproc/inprocess.go` (`Grace`, the
  close's steps); its `docs/decisions/0059-MADR-promote-stable-subagents-and-plan-operations.md`. Read at record pass 4 for the stop
  signal's paths: `connection.go` `Connection.handleCancelRequest` (`context.Canceled`), `Connection.receiveLine` (each request's
  context from `handlersCtx`), `Connection.Shutdown` (`acp.ErrShutdown`), `Connection.closeWith`, `Connection.Done` and
  `WithNotificationOverflowPolicy` (`OverflowBlock`, the default, closes past twice the queue); `agent_gen.go`
  `AgentSideConnection.storeTurn` (supersede and late cancels) and the prompt case of `AgentSideConnection.handle` (a prompt whose
  context has a cause is answered `cancelled`); `errors.go` (`ErrPromptCancelled` and `ErrShutdown`, neither wrapping
  `context.Canceled`); `observer.go` `WithObserver` and `ObservedCancelReceived`; `middleware.go` `RequestIDFromContext`.
* go-llmprovider-sdk `v1.35.2` (`71742d6`): `llmprovider/contract.go` `ToolChoice`, `Request`; `llmprovider/internal/wire/messages/toolchoice.go`
  `ToolChoice`; `llmprovider/internal/wire/chatcompletions/chatcompletions.go` `Opts.NoToolChoice`, `Body`;
  `llmprovider/providers/huggingface/huggingface.go` (package comment); `llmprovider/api_error.go` `APIError`; `llmprovider/api_limit.go`
  `Limit`; `llmprovider/retry.go` `WithRetry`.
* codex `0e2abb4`: `codex-rs/core/src/agent/control/runtime.rs` `admit_start`, `request_shutdown`, `wait_for_children`;
  `codex-rs/core/src/agent/control/spawn_guard.rs` `PendingSpawn`; `codex-rs/core/src/agent/status.rs`; `codex-rs/core/src/thread_manager.rs`
  `shutdown_all_threads_bounded`; `codex-rs/core/src/agent/control/legacy.rs` `close_agent`, `shutdown_live_thread`;
  `codex-rs/core/src/agent/control/resume.rs` `resume_agent`; `codex-rs/core/src/tools/handlers/multi_agents/resume_agent.rs`; commits `4e7ef7d19d`, `875a1a78f0`, `64486281e3`, `01192c6e19`, `9f02599a9a`.
* goose `b7ebec5`: `crates/oi-kit-agent/src/subagent.rs` `pending_subagents`, `finalize_cancellation`, `with_max_concurrency`;
  `crates/goose/src/agents/subagent_handler.rs`; `crates/goose/src/agents/platform_extensions/summon.rs`; `crates/oi-kit-agent/src/max_turns.rs`;
  `crates/oi-kit-agent/tests/subagent.rs`; commits `8f72d2d30` (background subagents and orchestrator removed), `62d350113`, `241061468`.
* opencode `81e0162`: `packages/core/src/session/stop-tree.ts` `stopTree`; `packages/core/src/session/run-coordinator.ts` `run` (a
  stopping execution waited out, then run fresh); `packages/core/src/session/execution.ts` ("recovery is a
  property of the database, never of a shutdown hook that may not run"); `packages/core/src/session/subagent-completion.ts`;
  `packages/core/src/tool/plugin/subagent.ts`; commits `66e2fb94b1`, `0314e227a7`, `60085922be`.
* kilocode `7e63841`: `packages/opencode/src/tool/task.ts`; `packages/opencode/src/kilocode/tool/task.ts` (permission ceilings);
  `packages/opencode/src/kilocode/session/drain.ts`; commits `17a6a7cd6b` (cancelled-by-user text), `dd390c1930`, `bf7848cb48`.
* pi `7eb1b9f`: `packages/coding-agent/examples/extensions/subagent/index.ts` (child processes, SIGTERM then SIGKILL after 5 s, queued
  work not started after abort); `packages/durable` (owner edges; experimental, not wired).
* Web, read 2026-12-17: <https://code.claude.com/docs/en/sub-agents>; <https://code.claude.com/docs/en/agent-teams>;
  <https://agentclientprotocol.com/protocol/v2/draft/subagents.md>; <https://agentclientprotocol.com/protocol/overview>;
  <https://developers.openai.com/api/docs/guides/responses-multi-agent>; <https://www.anthropic.com/engineering/multi-agent-research-system>;
  <https://cognition.com/blog/dont-build-multi-agents>; <https://pkg.go.dev/golang.org/x/sync/errgroup>; <https://go.dev/blog/pipelines>;
  <https://go.dev/blog/context>; <https://golang.org/issue/8054>; <https://golang.org/issue/24010>; Claude Code issue 2148 (a deny halting
  every parallel subagent; search title only).

### Follow-ups for other records

* **0086 (live prompt queue).** BD4, M6, M7 and M8 lose the link: a minion's item is built and enqueued by a direct call through
  `minionConn`, attributes travel as Go values rather than `_meta.gobble.prompt`, M8's internal `initialize` disappears, and
  `CreateElicitation` is a `minionConn` method. F3, M5 and D17 are re-checked against PR4's reading. Its PLAN's gates change: 0086's
  P2, "after 0076 P6a", becomes after 0089 P5 (K8); 0086's P6, "after 0076 P10a and P10b", becomes after 0089 P11; 0086's P7, "after 0076
  P11a and P11b", becomes after 0089 P12; "Y21 after 0076 P14" becomes after 0089 P13. DD3's revisit is answered: the owner kept BD12,
  M18 and Y18 on 2026-12-17 ("As it stands (Recommended)", this record's MR3 and G2), so they need no amendment, only DD3's annotation.
  Its references to 0076 rows (R47, R79, R83, R86, R98, R102, R127, R137, R153, R263, R369, R371, R373, R380, R399, R408, R409, R412,
  R417, R420) map to this record's rows by the table in the PLAN's "Follow-ups for other records".
* **0087 (tool-run registry).** R30's anchor "after `endTurns` … preceded by each link's `endRuns`" becomes "after each tree's `Shutdown`
  wait (0089 L2, L3), every scope runs `StopAll`, deepest first". R19's minion lifecycle is this record's. R23 holds: a minion's scope is a
  child of its parent's, made at its run's `Opening`. R51's premise holds (only `Starter` calls run together); annotate it with 0089 P6.
  Its PLAN's "P2 to P7 wait for 0076 P15" becomes ~~0089 P14~~ *(2026-12-19: P2 to P4 after 0089 P5, P5 and P7 after 0089 P14, the owner's ruling "After 0089 P5 (Recommended)", 0087-MADR's R56 as amended)*, and its references to 0076-PLAN's gate numbers become 0089-PLAN's gate set,
  which keeps the numbers g1 to g16. `/ps` listing minions beside their tool runs is a natural follow-up of R48, not required. When its
  P2 builds the registry, `StopAll` over an abandoned or stopping run's scope joins RS3's full stop.
* **go-shared (0004-MADR, a new amendment; MR11).** Scope: two modes of `scripts/check_claims.py` for gobble-cli's 0089 pair. (1) A
  symbol mode: read every `` `path` `Symbol` `` cite in the named records; check each with `go doc -u ./<dir> <Symbol>` run in the
  cite's repository, and a `_test.go` cite by a declaration search of that file; honour S7's three markers (`<!-- symbols: at <rev> -->`,
  `<!-- symbols: end -->`, `<!-- symbols: names -->` before a `| Symbol | Package | Built in | Deleted in |` table) and a
  `--built P0,P1,…` list; print `FAIL <record>: <cite> (line N): <why>` per failing cite, `SKIP` counts, and a summary line; exit 0 or 1
  as the claims modes do. (2) A Files mode: for each given `<file>` `<Symbol>`, run `gopls references` at its declaration and print the
  sorted set of files. Each mode has self-tests with their own plants, run as go-shared's other modes are. The amendment is go-shared's
  to write, accept, build and commit, after `2eef2a7`; this record's P0 starts once that commit exists and pins it. A different spelling
  of the modes there changes only this PLAN's g10 line. Record pass 3: go-shared's draft, its Amendment R (proposed), takes the deletion
  revision as `--deleted-at REV` (its RD6), so the g10 line passes `--deleted-at 5cc4f77`; S2 and S7 follow its exact flags once it is
  accepted. Record pass 4: it is accepted (2026-12-17), built in its P3c and P3d; this record's P0 pins P3d's commit, and its consumer
  items (AR13 items 3 and 5 to 7) are taken here: the names row for the new `Tree`, P0 step 1's pin, P0 step 3's `--repo self=` and the
  PLAN named beside the MADR, and a path entry for every base name in the PLAN's Files blocks. Record pass 5: "it is accepted" was
  wrong. Its own record pass 3 (AR15) set Amendment R back to `proposed`; it is expected to be accepted after its record pass 4, the
  last. Nothing here changes with that: P0 already waits for its acceptance and for P3d's commit.
* **Workspaces and the task engine (K4).** A new record, numbered when written, re-grounded after this record's P14 against the new
  engine: 0076's A9 rulings, W, A15, Q23 to Q27 and rows R161 to R163, R167 to R285 as its starting point, and the 0076-REPORT
  `0076-REPORT-parallel-minion-workspace-safety.md` design; until then, prompt-level guidance (disjoint files) and the K9 warnings.
