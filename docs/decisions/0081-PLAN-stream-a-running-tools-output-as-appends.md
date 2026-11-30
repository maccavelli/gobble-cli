---
status: proposed
date: 2026-11-29
associated-madr: "0081-MADR-stream-a-running-tools-output-as-appends.md"
---
<!-- markdownlint-disable MD013 MD024 MD033 MD036 MD060 -->

# Implement streaming a running tool's output as appends

Associated MADR: [0081-MADR-stream-a-running-tools-output-as-appends.md](0081-MADR-stream-a-running-tools-output-as-appends.md)

*(2026-11-29: approved, on the owner's ruling, AskUserQuestion, quoted exactly with its label: **"Approve; build alongside 0076 (Recommended)"**. Option text: "Their acpext names ship in 0076 P3's acpext/v0.7.0; their own phases build after the 0076 phases they depend on (P2, P10a)." The PLAN stays `proposed` until its first phase runs; each phase starts when the 0076 phase it waits for is committed: P0, none; P1a and P2, 0076 P1 (the `v1.38.0` pin); P1b, 0076 P7 (the concurrent runner, R30; AD1); P3a, 0076 P3 (`acpext/v0.7.0` tagged); P3b, P3a here and 0076 P2 (per-peer state, T32); P3c, P3b here and 0076 P5b (`builtin.Tail`, unless P3c adds it with P5b's signature); P4, 0076 P10a (spec mode).)*

*(2026-11-29: drafted while the MADR is `proposed` with DN1 and DN2 open. Nothing here runs until the owner rules them, the MADR is
`accepted`, this PLAN is approved, and the owner says to proceed.)* *(2026-11-29, Amendment A: DN1 and DN2 are ruled; the MADR stays `proposed` until the owner accepts it.)*

## Goal

A client that offers `_meta.gobble.toolOutputAppend` sees a local `bash` or `powershell` call's output while it runs, as
`tool_call_update` appends under `_meta.gobble`; every other client gets `1a2d0e0`'s bytes. *(2026-11-29, Amendment A: every other client gets the MADR's AD7 byte rule: standard snapshots while a local shell call runs.)*

## Scope

### In scope

* `tool/tool.go` (`Env.Output`); `agent/event.go` (`ToolOutput`), `agent/agent.go` (`Config.ToolOutput`, the streamed `runTool`),
  `agent/liveoutput.go` (new: the sink, MADR D4).
* `tool/builtin/shell.go` (the tee).
* `acpserver/agent.go` (the offer and the answer), `acpserver/prompt.go` (append frames, order), `acpserver/coalesce.go` (a timer seam),
  `acpserver/minion*.go` (T25, T26, after 0076 P10a).
* Tests and goldens named in the phases; `go.mod`'s `acpext` require when this record is first to need `v0.7.0`.
* Docs: `acpserver/doc.go`, `tool/tool.go`'s and `agent/event.go`'s doc comments, `docs/architecture.md`'s `acpserver`, `agent` and
  `acpext` rows, `README.md`'s `acpext` paragraph.

### Out of scope

* MADR X1 to X6, and T27 until DN1 is ruled. *(2026-11-29, Amendment A: X1 is ruled into scope as T37 to T40, in P3c; T27 as T27a.)*
* `acpext` itself: its names are 0076 P3's, by the amendment this record proposes (MADR O2).
* `docs/README.md`'s index rows: the coordinator's.

## Base and pins

| Source | Pinned at | Note |
| :--- | :--- | :--- |
| gobble-cli | `1a2d0e0` | Every phase re-grounds at its own base (P0, step 1). |
| acp-go-sdk2 | `v1.38.0` | 0076 P1 moves the pin from `v1.36.0`; this PLAN builds after it. |
| acpext | `v0.7.0` | Tagged by the owner at 0076 P3's end; P3 here needs it. |
| magic-cli-remote | `5ace3995` | Read only, for F3 and what R5 and R6 rely on. |

## Rules for every phase

* **The tools.** The claims checker and the plant tool are go-shared's, run from the sibling checkout once its record lands; until then
  the scratch copies, as 0076-PLAN's R288 rules for 0076 (records 0077 to 0080 did the same). Neither is in this tree.
* **Re-ground first:** the claims checker over this PLAN, `--repo gobble-cli=. --repo acp-go-sdk2=<gitrepos>/acp-go-sdk2 --repo
  magic-cli-remote=<gitrepos>/go/magic-cli-remote --placeholder <scratch>=<scratch>`; a moved line is refreshed in the evidence index and
  noted in the execution record.
* **Red, then green.** A test of existing behaviour fails at the phase's base on its assertion; a test of a new name takes its red from its
  plant. Every assertion message in a `_0081` test begins with its row in brackets (`[T12]`).
* **Plants:** each phase's plants table is written to `<scratch>/plants-0081-pN.json` in the plant tool's format and run with it on
  scratch copies of the tree; exit 0 only when every plant is caught by its own row's test, every failure naming that row.
* **The Windows suite:** every phase ends with g16, as 0076's phases do (0076-PLAN's g16, the owner's ruling of 2026-11-29), whether or not
  its Gates line names it.
* **Hosts:** one package's `go test` without `-race` on this Mac; everything heavier through
  `~/.agents/skills/available-dev-hosts/scripts/run-heavy -- <command>` or `…/run-on-host [--need …] [--race] -- <command>`, one at a time
  per host; every `-race` run through `run-on-host --need linux --race`, never WSL. Long output to a scratch file, the exit code captured
  before any filter.
* **Stops**, each with evidence and three resolutions: an existing test, golden or fixture needing a change no row names; an exported name
  not in this PLAN; a row that cannot be met as written; a lint finding fixable only by a suppression; the same step failing twice; a third
  build or review pass of one phase.
* **Exit of every phase**, scripted: its `go test` and plant-tool commands exit 0, its gates exit 0 with host and exit recorded, its docs
  rows returned, `code-reviewer` with no open blocker. The coordinator stages; the owner commits.

### The gate set

| # | Gate | Where |
| :--- | :--- | :--- |
| g1 | `go test -count=1 <the phase's packages>` | this Mac |
| g2 | `run-heavy -- make pre-add-check FILES="<the phase's Go files>"` | this Mac |
| g3 | `run-on-host -- go test -count=1 ./...` on the host `pick-host` prints | that host |
| g4 | `run-on-host --need linux --race -- go test -race -count=1 <the phase's packages>` | the Linux machine |
| g5 | `run-heavy -- make check-test-isolation` | this Mac |
| g6 | `make preflight` on this Mac (`run-heavy`), the Linux machine (`run-on-host --need linux --race`, with `make race`) and the Windows laptop (`run-on-host --need windows`) | the three hosts |
| g7 | `make check-records`, `make markdownlint`, and this pair and 0082's linted on a scratch copy with the record profile (the repository's config, `MD004` off, no record globs excluded) | this Mac |
| g8 | `python3 -B <gitrepos>/go/go-llmprovider-sdk/tools/denyscan.py --root <gobble> --changed` | this Mac |
| g9 | `python3 ~/.global-git-hooks/github-disclosure.py redact`, the dry run, new files intent-to-add on a scratch clone | this Mac |
| g10 | the re-ground command above | this Mac |
| g11 | the plant tool over `<scratch>/plants-0081-pN.json` | this Mac (a `-race` plant: the Linux machine) |
| g12 *(2026-11-29, Amendment A: added)* | `make probe-pty` on this Mac and `run-on-host --need windows -- make probe-conpty` | CLI phases |
| g13 | `make archtest`, `make check-acpext-deps` | this Mac |
| g15 | `code-reviewer` on the staged diff, at most two passes | this Mac |
| g16 | `run-on-host --need windows -- go test -count=1 ./...` exiting 0 at the phase's end, the full suite (0076-PLAN's g16) | the Windows laptop |

## Implementation Steps

### P0. Records and rulings

1. Re-ground (g10) at the build's base; refresh moved lines.
2. Record the owner's rulings on DN1 and DN2 as rows (T27, X1), quoted exactly with their labels; amend this PLAN's phases if DN1 takes
   option 2 or 3 (a CLI phase) or DN2 option 2 (a snapshot phase). *(2026-11-29, Amendment A: done; the rulings are the MADR's O6 and O7.)*
3. Confirm 0076's amendment carries MADR D10's names into its P3 (O2).

**Gates.** g7, g8, g9, g10. **Exit.** The MADR `accepted`; the PLAN approved. **Size.** XS.

### P1. The source: `tool.Env.Output`, the agent's sink and `agent.ToolOutput` *(2026-11-29, Amendment C: split into P1a and P1b.)*

**Files.** `tool/tool.go`, `agent/event.go`, `agent/agent.go`, `agent/liveoutput.go` (new), `agent/liveoutput_0081_test.go` (new).

**Names.** `tool.Env.Output func(p []byte)`; `agent.ToolOutput{Call tool.Call; Text string; Stopped OutputStop}`; `agent.OutputStop`
with `OutputStopLimit` (`"limit"`) and `OutputStopBinary` (`"binary"`); `agent.Config.ToolOutput bool`; `toolOutputLiveMax = 1 << 20`.

**Steps.** The sink (`liveOutput`) takes writes from any goroutine, copies them, applies MADR D4 in order (CR hold, rune hold, U+FFFD,
NUL stop, the 1 MiB stop) and signals the turn. With `Config.ToolOutput`, `runTool` runs `tl.Run` on a goroutine, drains the sink into
`ToolOutput` events until `Run` returns, drains the rest, then emits `ToolEnd`; a consumer stop waits for `Run`; a panic is carried back
and re-raised. Without it, `runTool` is unchanged.

| Row | Test | Red at the base because | Plant |
| :--- | :--- | :--- | :--- |
| T12 | `TestLiveOutput_0081/limit`: 1 MiB + 10 B written; the last event has `Stopped` `limit`, the sum of `Text` is 1 MiB | new | PT12: the bound check removed |
| T13 | `…/never_blocks`: a consumer that pulls nothing for 200 ms while the tool writes 2 MiB in 4 KiB writes; every write returns within 10 ms *(2026-11-29, Amendment A: superseded by T13a, which asserts no duration.)* | new | PT13: `Output` sends on an unbuffered channel |
| T14 | `…/crlf_split`: writes `"a\r"`, `"\nb\rc"`; text `"a\nb\rc"` | new | PT14: replace per write, nothing held |
| T15 | `…/split_rune` (a 4-byte character split 1+3), `…/invalid_utf8` (`0xff`) | new | PT15: no hold-back |
| T16 | `…/ansi_passthrough`: `"\x1b[31mred\x1b[0m"` arrives unchanged | new | PT16: ESC stripped |
| T17 | `…/binary`: `"ok\x00rest"`; text `"ok"`, `Stopped` `binary`, nothing after | new | PT17: NUL passed through |
| T20 | `…/consumer_stops`: the consumer breaks after the first `ToolOutput`; the fake tool's `Run` has returned before the range ends (a done channel) | new | PT20: return without waiting |
| T21 | `…/panic`: a streamed `Run` panics; the panic value reaches the test's `recover` on the consuming goroutine | new | PT21: the panic recovered and dropped |
| T22 | `…/off`: `Config.ToolOutput` unset; the fake tool sees `env.Output == nil` | new | PT22: `Output` set whatever the field |

**Gates.** g1 (`./tool ./agent`), g2, g4 (`./agent`), g11, g13 (`make archtest`), g15. **Docs.** `tool/tool.go`'s `Env` comment — fixed;
`agent/event.go`'s `ToolOutput` comment — fixed; `docs/architecture.md`'s `agent` row — fixed. **Exit.** g1 and g11 exit 0. **Size.** S.

### P2. The shell's tee

**Files.** `tool/builtin/shell.go`, `tool/builtin/shell_0081_test.go` (new).

**Steps.** `runShell`'s exec path wraps the spill so each write also goes to `env.Output` when it is set; `runTerminal` is unchanged.

| Row | Test | Red at the base because | Plant |
| :--- | :--- | :--- | :--- |
| T5 | `TestShellLiveOutput_0081/local`: `bash` (and `powershell` where the package's existing shell tests run it) printing three lines 100 ms apart; the `Output` bytes equal the process's output, the first line received before the process ends | new | PT5: the tee left out |
| T6 | `…/client_terminal`: `UseClientTerminal` with a fake `tool.Terminal`; `Output` never called | new | PT6: `runTerminal` writes the output to `Output` |
| T7 | `…/other_tools_silent` (in `tool/builtin`): `read` of a 100 KiB file with `Output` set; never called | new | PT7: `read` writes its content to `Output` |

**Gates.** g1 (`./tool/builtin`), g2, g16 (Windows: `powershell` and CRLF), g4 (`./tool/builtin`), g5, g11, g15. **Docs.** none beyond
`shell.go`'s comment on `runShell` — fixed. **Exit.** g1, g16 and g11 exit 0. **Size.** XS.

### P3. The wire: offer, frames, order, cancel, persistence *(2026-11-29, Amendment A: split into P3a, P3b and P3c; this phase's table is superseded by theirs.)*

**Needs.** `acpext/v0.7.0` tagged (0076 P3). If `go.mod` still requires `v0.6.0`, this phase moves it (`go get
github.com/maccavelli/gobble-cli/acpext@v0.7.0`, `go mod tidy`).

**Files.** `acpserver/agent.go`, `acpserver/prompt.go`, `acpserver/coalesce.go`, `acpserver/tooloutput_0081_test.go` (new),
`acpserver/testdata/tooloutput/<subtest>.golden` (new, one per subtest).

**Steps.**

1. **First, at the base:** record `…/not_offered.golden` from a scripted turn (a fake streaming tool and `bash` printing lines) before any
   code changes: T2's reference.
2. `Initialize` decodes `clientCapabilities._meta.gobble` as `acpext.ClientCapabilitiesMeta` with `acp.DecodeMeta`; a decode error is no
   offer. With `ToolOutputAppend`, the answer's `_meta.gobble` gains `toolOutputAppend: true` (`Capabilities()` is unchanged; `Initialize`
   sets the member), and the session's agent gets `Config.ToolOutput`.
3. `updates` gains a per-call append coalescer (`newCoalescer` with the text's constants; the coalescer gains an unexported timer seam,
   defaulting to `time.AfterFunc`); `ToolOutput` events add to it; `flush` covers it; the frame is `acp.UpdateToolCall(id)` with `_meta`
   set to `acpext.ToolOutputMeta` through `jsonx.SetMember`.

| Row | Test | Red at the base because | Plant |
| :--- | :--- | :--- | :--- |
| T1 | `TestToolOutputAppend_0081/negotiated` (golden, `ValidateGolden`) | new | PT1: the answer leaves the member out |
| T2 | `…/not_offered`: frames and session file equal the golden recorded at the base *(2026-11-29, Amendment A: superseded by T2a, in P3b.)* | guard: passes at the base, held by its plant | PT2: stream whatever the offer |
| T3 | `…/malformed_offer` (`"yes"`, a string `_meta.gobble`, an unknown member) | new | PT3: a decode error fails `initialize` |
| T4 | `…/offer_false` | new | PT4: the key's presence counts as an offer |
| T8 | `…/negotiated`: every append frame holds only `toolCallId` and `_meta.gobble` | new | PT8: the text sent as `content` |
| T9 | `…/order`: appends after `in_progress`; none after the terminal update; a pending tail flushed before it | new | PT9: the terminal update before the flush |
| T10 | `…/negotiated`: the terminal update equals `…/not_offered`'s | new | PT10: the output block left out when streamed |
| T11 | `TestToolOutputCoalesce_0081` (timer seam): 64 KiB with 3- and 4-byte characters; every append at most 4096 bytes, valid UTF-8, one timer of 50 ms per window | new | PT11: the cut at 4096 bytes, not on a character |
| T18 | `…/cancel`, `…/timeout`: a pending tail flushed, then the failed terminal update as today *(2026-11-29, Amendment A: superseded by T18a and T31, in P3b.)* | new | PT18: pending text dropped on cancel |
| T19 | `…/send_error`: the client closes mid-stream; no frame after the first failed send; the prompt's error as today | new | PT19: the append path ignores the kept error |
| T23 | `…/session_file`: the streamed turn's file equals `…/not_offered`'s (test clock) | new | PT23: the writer records each append as a custom entry |
| T24 | `…/replay`: `session/load` of the streamed session equals the unstreamed one's replay | new | PT24: the replay carries the whole result text |
| T29 | `TestToolOutputStopsAreAcpexts_0081`: `agent.OutputStopLimit == acpext.ToolOutputStopLimit`, and binary | new | PT29: `"limit"` spelled `"limited"` in `agent` |

**Gates.** g1 (`./acpserver`), g2, g3, g16, g4 (`./acpserver`), g5, g11, g13, g15; `acpserver/testdata/session.golden` unchanged (T2).
**Docs.** `acpserver/doc.go:8` — fixed (appends); `docs/architecture.md:134` (`acpserver` row) — fixed; `docs/architecture.md:98-103` and
`README.md:430` (`acpext`) — fixed with `v0.7.0`'s members. **Exit.** g1, g3, g16 and g11 exit 0. **Size.** M.

### P4. Minions (0076)

**Needs.** 0076 P10a (spec mode) built.

**Files.** `acpserver/minion*.go` (the internal client's offer), `acpserver/minion_tooloutput_0081_test.go` (new).

| Row | Test | Red at the base because | Plant |
| :--- | :--- | :--- | :--- |
| T25 | `TestMinionToolOutput_0081/spec`: two minions running `bash` at once; each append under its minion's id, after its announcement, in order; 0076's `checkMinionWire` passes | new | PT25: the internal client offers nothing |
| T26 | `…/fallback`: without `subagents`, or without the outer offer; the internal `initialize` offers nothing; the outer frames equal 0076's *(2026-11-29, Amendment A: superseded by T26a.)* | new | PT26: the offer made whatever the outer client offered |
| T28 | T25's two-minion run | covered by T25 | none |

**Gates.** g1 (`./acpserver`), g2, g16, g4, g5, g6, g11, g15. **Docs.** `docs/architecture.md:134` — fixed (minions stream). **Exit.** g6
and g11 exit 0. **Size.** S.

## Verification

* Per phase: its rows' tests, its plants caught (g11), its gates with host and exit code, its docs rows.
* The whole: g6 on the three hosts at P3's and P4's ends; `TestToolOutputAppend_0081/not_offered` and `session.golden` unchanged. *(2026-11-29, Amendment A: and at P3c's end; `not_offered` per T2a.)*
* The records: g7 to g10 on this pair, each seen failing on a planted break on a scratch copy before it is trusted.

## Rollout and Rollback

Built beside 0076's early phases; P3 lands after the owner tags `acpext/v0.7.0`. Nothing changes for a client that does not offer
`toolOutputAppend`, so no client must move with it; *(2026-11-29, Amendment A: a client that does not offer gets AD7's snapshots, which it applies as any `tool_call_update`;)* magic-cli-remote's R5 and R6 offer it when they ship. Rollback: revert the phase's
commit; `acpext`'s names stay (a later minor tag may deprecate them).

## Amendment A, 2026-11-29 (record pass 2)

The missing-cases review returned NOT YET; the owner's five rulings and the review's fixes are the MADR's Amendment A (O3 to O7, AD1 to
AD10, 25 rows). This PLAN follows it; the steps above that it changes are annotated in place.

### The rules, amended

* **The plant tool** is go-shared's, run as `python3 <go-shared>/scripts/plant.py --repo . <scratch>/plants-0081-pN.json` from this
  repository's root (go-shared `docs/decisions/0004-MADR-house-the-plant-tool.md` D1, `proposed` there); a missing sibling checkout is a
  stop. Until that record lands, the scratch copy, as 0076-PLAN's R288 rules. **The claims checker** stays this PLAN's scratch copy until
  0076's R288 and go-shared's 0004 settle where it lives (go-shared's 0004 keeps the claims checkers where they are).
* **The byte rule** of the MADR's AD7 replaces "byte-identical" and "`1a2d0e0`'s bytes" in this PLAN's Goal, Verification and Rollout.

### Phase changes

* **P0, step 2:** done by the MADR's Amendment A (O6, O7); no CLI or snapshot phase is added beyond P3c below.
* **P1** needs 0076 P7's runner (R30), or builds its single-call path, which P7 extends (AD1). `Env.Output` is `json:"-"`;
  `agent.OutputStopCancelled` (`"cancelled"`) joins the two literals, emitted before `ToolEnd` when the turn's context ended the call.
  Its tests gain:

  | Row | Test | Red at the base because | Plant |
  | :--- | :--- | :--- | :--- |
  | T13a | `TestLiveOutput_0081/never_blocks`: the tool writes 2 MiB in 4 KiB writes while the consumer pulls nothing; every write has returned, and `Run` with it, before the consumer's first pull; no duration asserted | new | PT13: `Output` sends on an unbuffered channel |
  | T33 | `…/held_at_end`: writes `"a\r"`, then `"\xe2\x82"`, then `Run` returns; the text is `"a\r��"` before `ToolEnd` | new | PT33: the held bytes dropped |
  | T34 | `…/ansi_split`: `"\x1b[3"` then `"1mred"`; the two texts concatenate to the input | new | PT34: a trailing ESC dropped |
  | T35 | `…/utf16le` (the sink's unit case, every host): `"o\x00k\x00"`; text `"o"`, `Stopped` `binary` | new | PT35: NUL bytes skipped instead of stopping |

  T13's row in P1 is superseded by T13a.
* **P2** gains T35's shell case: `TestShellLiveOutput_0081/utf16le`, `powershell` writing UTF-16LE (`[Console]::OutputEncoding =
  [Text.Encoding]::Unicode`), run under g16 on the Windows laptop (the case is Windows-only); plant PT35.
* **P3 is split** into P3a, P3b and P3c; P3's table above is superseded by theirs.

### P3a. The offer and the frame

*(2026-11-30, gobble-cli 0076-PLAN P3 pass 2, the owner's rulings "Add both to the lists before the tag (Recommended)" and "Recorded exception until P11b (Recommended)": `acpext/v0.7.0` lists `_gobble/cancel_minion` in `Requests()` and `_gobble/turn_waiting` in `Notifications()`. If this phase moves the require, it also excludes each by name, with a comment naming 0076-PLAN's P3 pass-2 amendment: `_gobble/cancel_minion` from `internal/cli`'s `TestAcpextRequestsAreServed` (0076 P10b removes it) and `_gobble/turn_waiting` from `TestAcpextNotificationsAreSent` (0076 P11b removes it).)* **Needs.** `acpext/v0.7.0` (0076 P3); this phase moves `go.mod` to it if no earlier phase did. **Files.** As P3's, without the order,
cancel and persistence code.

| Row | Test | Red at the base because | Plant |
| :--- | :--- | :--- | :--- |
| T1 | `TestToolOutputAppend_0081/negotiated` (golden, `ValidateGolden`) | new | PT1: the answer leaves the member out |
| T3 | `…/malformed_offer` | new | PT3: a decode error fails `initialize` |
| T3a | `…/malformed_sibling`: `{"toolOutputAppend":true,"coalesce":"yes"}` streams; `{"toolOutputAppend":"yes","coalesce":true}` does not | new | PT3a: the whole struct decoded at once |
| T4 | `…/offer_false` | new | PT4: the key's presence counts as an offer |
| T8 | `…/negotiated`: every append frame holds only `toolCallId` and `_meta.gobble` | new | PT8: the text sent as `content` |
| T11 | `TestToolOutputCoalesce_0081` (timer seam) | new | PT11: the cut at 4096 bytes, not on a character |
| T29 | `TestToolOutputStopsAreAcpexts_0081`: limit, binary and cancelled | new | PT29: `"limit"` spelled `"limited"` in `agent` |

**Gates.** g1 (`./acpserver`), g2, g4 (`./acpserver`), g11, g13, g15, g16. **Exit.** g1, g11 and g16 exit 0. **Size.** S.

### P3b. Order, cancel, offsets, persistence, peers

**Needs.** P3a; T32 needs 0076 P2. **Steps.** Record `…/not_offered.golden` at this phase's base first (T2a's reference). Tool callbacks
reach `updates` only on the turn goroutine (AD1).

| Row | Test | Red at the base because | Plant |
| :--- | :--- | :--- | :--- |
| T2a | `…/not_offered`: frames and session file equal the golden recorded at this phase's base | guard: passes at the base, held by its plant | PT2: appends sent whatever the offer |
| T9 | `…/order` | new | PT9: the terminal update before the flush |
| T10 | `…/negotiated` against `…/not_offered`'s terminal update | new | PT10: the output block left out when streamed |
| T18a | `…/timeout` | new | PT18: pending text dropped at the timeout |
| T19 | `…/send_error` | new | PT19: the append path ignores the kept error |
| T23 | `…/session_file` | new | PT23: the writer records each append as a custom entry |
| T24 | `…/replay` | new | PT24: the replay carries the whole result text |
| T30 | `…/client_terminal_race` under `-race` (g4): a client terminal with `Config.ToolOutput` set; the race detector reports nothing | new | PT30: `created` calls `updates.terminal` on the runner's goroutine (a `-race` plant, on the Linux machine) |
| T31 | `…/cancel_keyframe`: pending text, then `{"append":"","offset":n,"stopped":"cancelled"}` or the tail with it, then the failed terminal update as today *(2026-11-29, Amendment C: superseded by T31a: only the separate empty marker.)* | new | PT31: no stop marker on cancel |
| T32 | `TestToolOutputPerPeer_0081`: two peers on one `Agent`, one offering; only its session streams | new | PT32: the offer kept on the `Agent`, read by both peers |
| T36 | `…/offset`: offsets from 0, each the sum of the earlier appends' byte lengths, CRLF and U+FFFD counted after D4 | new | PT36: the offset counted in raw bytes, before D4 |

**Gates.** g1 (`./acpserver`), g2, g3, g4 (`./acpserver`), g5, g11, g13, g15, g16. **Docs.** `acpserver/doc.go:8` — fixed (appends,
offsets, the `cancelled` marker); `docs/architecture.md:134` — fixed. **Exit.** g1, g3, g11 and g16 exit 0. **Size.** M.

### P3c. Snapshots for other clients, and the line CLI

**Needs.** P3b; `builtin.Tail` from 0076 P5b, or this phase adds it with P5b's signature (`func Tail(text string) (kept string, cut
bool)`), which P5b then reuses. **Files.** `acpserver/prompt.go` (the snapshot sender: the call's live text kept, `builtin.Tail` of it sent
as one text item, the timer seam), `internal/cli/view.go` (content drawn at the terminal update only),
`acpserver/tooloutput_0081_test.go`, `internal/cli/view_0081_test.go` (new).

| Row | Test | Red at the base because | Plant |
| :--- | :--- | :--- | :--- |
| T37 | `TestToolOutputSnapshot_0081/tail_capped`: 3 MB of output; each snapshot's text equals `builtin.Tail` of the live text so far, 2,000 lines or 50 KiB at most | new | PT37: the whole live text sent |
| T38 | `…/rate` (timer seam): no snapshot before 250 ms; at most one per 250 ms; none when the text is unchanged | new | PT38: the interval at 50 ms |
| T39 | `…/fast_call`: a call ending at 200 ms; frames equal the phase's base | guard: passes at the base, held by its plant | PT39: a snapshot at `in_progress` |
| T40 | `…/stops`: after a NUL, at the 1 MiB bound and on cancel, no further snapshot; the cancel's terminal update as today *(2026-11-29, Amendment C: the bound case waits for the owner's ruling; the rest is T40a.)* *(2026-11-29, Amendment D: the bound case superseded: T40b to T40d.)* | new | PT40: snapshots go on after a NUL |
| T41 | `TestCLIToolSnapshots_0081`: a snapshot then the terminal update; the view's output equals the terminal-only drawing; `view-*.golden` unchanged | passes at the base for the terminal-only half; red from its plant | PT41: content drawn on every update |

**Gates.** g1 (`./acpserver ./internal/cli`), g2, g3, g4, g5, g11, g12 (`make probe-pty` on this Mac, `run-on-host --need windows -- make
probe-conpty`), g15, g16. **Docs.** `docs/architecture.md:134` — fixed (snapshots for other clients); `internal/cli/view.go`'s comment on
`on` — fixed (content at the terminal update, 0076 R101 and R109). **Exit.** g1, g3, g11 and g16 exit 0. **Size.** S.

### P4, amended

T26's row is superseded by T26a: `TestMinionToolOutput_0081/fallback`, `…/spec_snapshots` (the minion's snapshots forwarded in spec mode;
step titles only in fallback); plant PT26. The gates add g16.

## Amendment C, 2026-11-29 (record pass 3)

The MADR's Amendment C (O8, CD1 to CD10). Steps above that it changes are annotated in place.

* **The plant tool's fallback,** until go-shared's 0004 lands: `<scratch>/g0076/tools-draft/plant.py`, as 0076 uses (run as `python3 -I <scratch>/g0076/tools-draft/plant.py
  --repo . <plants file>` or with that copy's own arguments, as 0076's phases do).
* **P1 is split.** **P1a, the sink** (`agent/liveoutput.go`, `tool/tool.go`'s `Env.Output`): T12, T13a, T14, T15, T16, T17, T33, T34,
  T35's unit case. **P1b, the runner path** (`agent/agent.go`, 0076's runner, AD1): T20, T21, T22. Each keeps P1's gates; each is size S or
  smaller.
* **P3b:** T31's row is superseded by T31a: `…/cancel_keyframe` accepts only pending text in its own appends, then the separate empty
  marker, then the terminal update. T36's test counts offsets as the UTF-8 length of the decoded `append` strings (CD6).
* **P3c** gains, and T40's row waits for the owner's ruling on the bound (CD8) *(2026-11-29, Amendment D: ruled; see Amendment D.)*:

  | Row | Test | Red at the base because | Plant |
  | :--- | :--- | :--- | :--- |
  | T37b | `TestToolOutputSnapshot_0081/summary_first`: blocks are the last non-empty line cut to 400 bytes, then the tail | new | PT37b: the tail sent alone, no summary block |
  | T40a | `…/stops`: after a NUL and on cancel, no further snapshot; the cancel's terminal update as today | new | PT40: snapshots go on after a NUL |
  | T42 | `…/no_late_snapshot`: the seam fires the timer as `ToolEnd` arrives; no frame for the call after its terminal update | new | PT42: the snapshot timer not stopped at `ToolEnd` |
  | T44 | `TestPrintStreamJSONSnapshots_0081` (`internal/cli/print_0081_test.go`, new): stream-json lines hold the snapshots in order; `text` and `json` unchanged | new | PT44: print mode drops non-terminal `tool_call_update` lines |

  **Docs** gain: `README.md:56` — fixed (stream-json lines include a running call's snapshots); `docs/guides/terminal-mode.md:213-218` —
  fixed (the same, beside the example).

## Amendment D, 2026-11-29 (record pass 4)

The MADR's Amendment D (O9, DD1, DD2). Steps above that it changes are annotated in place. **Nothing is open in either record now.**

* **P1a** names: `agent.ToolOutputMode` (`ToolOutputOff`, `ToolOutputAppend`, `ToolOutputTail`) in place of `Config.ToolOutput bool`;
  `agent.ToolOutput.Omitted int64`; `builtin.TailKeep`. T12 keeps its 1 MiB stop in append mode. It gains:

  | Row | Test | Red at the base because | Plant |
  | :--- | :--- | :--- | :--- |
  | T40d | `TestLiveOutput_0081/tail_mode_bounded`: 3 MiB in tail mode; the pending text never above `TailKeep`; `Omitted` equals the bytes dropped; no stop | new | PT40d: the whole text kept |

* **P3b** gains T12a: `TestToolOutputAppend_0081/long_build`, 3 MiB through an append client; the stop at 1 MiB, then today's terminal
  update with the tail; plant PT12a (the terminal update after a limit stop carries the summary alone).
* **P3c:** T40's row is decided by:

  | Row | Test | Red at the base because | Plant |
  | :--- | :--- | :--- | :--- |
  | T40b | `TestToolOutputSnapshot_0081/long_build`: 3 MiB through a snapshot client; snapshots to the end, at most one per 250 ms, each the summary then the tail | new | PT40b: snapshots freeze at 1 MiB |
  | T40c | `…/omitted_marker`: the tail block's first line `[N bytes omitted]` with `N` equal to the bytes before it; none before the head drops | new | PT40c: the marker left out |
  | T40d | `…/tail_mode_bounded` (the `acpserver` half): the kept text never above `TailKeep` | new | PT40d: the whole text kept |

  **Docs** gain: `acpserver/doc.go:8` — fixed (a snapshot client's rolling tail and its marker; an append client's stop).

## Evidence index

| Id | Claim | Location | Anchor | Revision | Mark |
| :--- | :--- | :--- | :--- | :--- | :--- |
| E1 | `ToolRun` sends a bare `in_progress` | `acpserver/prompt.go:111-114` | `acp.WithUpdateStatus(acp.ToolCallStatusInProgress)` | gobble-cli `1a2d0e0` | read |
| E2 | content only on `ToolEnd` | `acpserver/prompt.go:115-136` | `acp.WithUpdateContent(content)` | gobble-cli `1a2d0e0` | read |
| E3 | the event set is sealed | `agent/event.go:10-11` | `The set is sealed.` | gobble-cli `1a2d0e0` | read |
| E4 | `Run` called synchronously | `agent/agent.go:1140` | `res, err := tl.Run(t.ctx, call, env)` | gobble-cli `1a2d0e0` | read |
| E5 | calls run one after another | `agent/agent.go:1031` | `runTools runs the calls one after another` | gobble-cli `1a2d0e0` | read |
| E6 | one spill as stdout and stderr | `tool/builtin/shell.go:88` | `cmd.Stdout, cmd.Stderr = out, out` | gobble-cli `1a2d0e0` | read |
| E7 | CRLF to LF on the whole | `tool/builtin/shell.go:168` | `strings.ReplaceAll(string(out.mem)` | gobble-cli `1a2d0e0` | read |
| E8 | the client-terminal branch | `tool/builtin/shell.go:78` | `o.UseClientTerminal && env.Terminal != nil` | gobble-cli `1a2d0e0` | read |
| E9 | the running call carries the terminal | `acpserver/prompt.go:159-165` | `acp.ToolTerminalRef(id)` | gobble-cli `1a2d0e0` | read |
| E10 | the 50 ms window | `acpserver/coalesce.go:13` | `coalesceWait = 50 * time.Millisecond` | gobble-cli `1a2d0e0` | read |
| E11 | the 4 KiB chunk | `acpserver/coalesce.go:14` | `4 << 10` | gobble-cli `1a2d0e0` | read |
| E12 | a failed send stops later sends | `acpserver/prompt.go:59-64` | `if u.err != nil \|\| u.conn == nil {` | gobble-cli `1a2d0e0` | read |
| E13 | gobble's `_meta` key | `acpext/types.go:6` | `const MetaKey = "gobble"` | gobble-cli `1a2d0e0` | read |
| E14 | `initialize`'s `_meta.gobble` | `acpserver/agent.go:526` | `acpext.CapabilitiesMeta{Extensions: extensionNames()}` | gobble-cli `1a2d0e0` | read |
| E15 | the client's capabilities kept | `acpserver/agent.go:559` | `a.client = p.ClientCapabilities` | gobble-cli `1a2d0e0` | read |
| E16 | a member set through `jsonx` | `acpserver/compactreport.go:155` | `jsonx.SetMember(nil, gobble, meta)` | gobble-cli `1a2d0e0` | read |
| E17 | `agent` may not import `acpext` | `internal/archtest/check_test.go:251` | `rule 12 agent acpext` | gobble-cli `1a2d0e0` | read |
| E18 | replay in the final state | `acpserver/history.go:549` | `func replayToolCall(` | gobble-cli `1a2d0e0` | read |
| E19 | the CLI redraws content per update | `internal/cli/view.go:150-164` | `v.content(u.Tool.Content)` | gobble-cli `1a2d0e0` | read |
| E20 | `acpclient` offers only compaction | `acpclient/conn.go:160` | `Compaction: &acp.CompactionCapabilities{}` | gobble-cli `1a2d0e0` | read |
| E21 | the spill's cap | `tool/builtin/output.go:21` | `var spillCap = 256 << 20` | gobble-cli `1a2d0e0` | read |
| S1 | the SDK's snapshot interval | `toolstream.go:16` | `defaultToolCallStreamInterval = 250 * time.Millisecond` | acp-go-sdk2 `v1.38.0` | read |
| S2 | the SDK's text bound | `toolstream.go:19` | `defaultToolCallStreamMaxText = 1 << 20` | acp-go-sdk2 `v1.38.0` | read |
| S3 | ACP v1 has no append | `toolstream.go:24` | `ACP v1 has no update that appends` | acp-go-sdk2 `v1.38.0` | read |
| S4 | content replaces | `helpers.go:994` | `WithUpdateContent replaces the content collection` | acp-go-sdk2 `v1.38.0` | read |
| S5 | the schema's rule | `schema/schema.json:425` | `Replace the content collection.` | acp-go-sdk2 `v1.38.0` | read |
| S6 | `_meta` on `tool_call_update` | `types_gen.go:15264` | `Meta map[string]any` | acp-go-sdk2 `v1.38.0` | read |
| S7 | content omitted when unset | `types_gen.go:15267` | `json:"content,omitzero"` | acp-go-sdk2 `v1.38.0` | read |
| M1 | Magic gives gobble no terminal | `internal/provider/gobble/gobble.go:45` | `c.Terminal = false` | magic-cli-remote `5ace3995` | read |
| R1 | 0252's numbers re-run | `python3 -I <scratch>/jsonl-streams/measure_tool_stream.py` | `9467215 \| 1035708` | run | run |
| R2 | gobble's hop-1 shapes | `python3 -I <scratch>/g-g1g2/measure_gobble_append.py <scratch>/jsonl-streams/measure_tool_stream.py` | `191800 \| 22800` | run | run |
| E22 | the kept tail's lines (Amendment A, 2026-11-29) | `tool/builtin/builtin.go:23` | `maxLines = 2000` | gobble-cli `1a2d0e0` | read |
| E23 | the kept tail's bytes (Amendment A) | `tool/builtin/builtin.go:24` | `maxBytes = 50 * 1024` | gobble-cli `1a2d0e0` | read |
| E24 | `created` runs on the tool's goroutine (Amendment A) | `acpserver/clientterm.go:40` | `t.created(string(resp.TerminalId))` | gobble-cli `1a2d0e0` | read |
| E25 | `updates.terminal` writes shared state (Amendment A) | `acpserver/prompt.go:163` | `u.terms[u.running] = id` | gobble-cli `1a2d0e0` | read |
| E26 | resume replays nothing (Amendment A) | `acpserver/agent.go:1528` | `ResumeSession opens a stored session with no replay.` | gobble-cli `1a2d0e0` | read |
| S8 | the SDK's stream sends the `tool_call` itself (Amendment A) | `toolstream.go:119` | `Update: start}); err != nil {` | acp-go-sdk2 `v1.38.0` | read |
| E27 | the summary's size (Amendment C, 2026-11-29) | `acpserver/prompt.go:27` | `maxSummary = 400` | gobble-cli `1a2d0e0` | read |
| E28 | print mode writes each update's params (Amendment C) | `internal/cli/print.go:53-54` | `In stream-json it writes each` | gobble-cli `1a2d0e0` | read |
| E29 | the kept tail in memory (Amendment D, 2026-11-29) | `tool/builtin/output.go:46` | `const tailKeep = 2 * maxBytes` | gobble-cli `1a2d0e0` | read |
| E30 | the spill cap (Amendment D) | `tool/builtin/output.go:21` | `var spillCap = 256 << 20` | gobble-cli `1a2d0e0` | read |

## Execution record

Nothing executed.
