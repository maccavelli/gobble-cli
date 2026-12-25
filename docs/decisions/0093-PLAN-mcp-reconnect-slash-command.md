---
status: proposed
date: 2026-12-25
associated-madr: "0093-MADR-mcp-reconnect-slash-command.md"
---

# Implement `/mcp reconnect` in gobble

Associated MADR: [0093-MADR-mcp-reconnect-slash-command.md](0093-MADR-mcp-reconnect-slash-command.md).

**Proposed; not approved or started.** Accepting the MADR is not approval to execute. Implementation waits for `proceed`, `execute the plan`, or `do phase N`.

*(2026-12-25, grounding review: the MADR is back to `proposed` with six open rows, O1 to O6. This plan was amended to
match it: rows S24 to S39 gained tests and plants; steps that depend on an open row name it; an exact file list; the
verification commands corrected against `AGENTS.md`, the Makefile and CI. Struck text stays, with a dated note.)*

*(2026-12-25, later: the owner ruled O1 to O6, recorded as MADR rows. This plan follows: `/mcp status` (O1, rows S40
to S48) gains steps, tests and plants; O2 to O6 replace the "as ruled" placeholders; S49 and S50 (O6's mechanism) gain
steps, tests and plants. O7 to O9 are open in the MADR; steps that depend on them name them. The 0005 notes O1 asks
for were written in this records pass, not in P4.)*

*(2026-12-25, later still: the owner ruled O7 to O9; the MADR is `accepted` with no open row. O7 and O9 add test legs
and plants; O8, "Connected-since + last reconnect", adds row S51, P2 step 11, P3 step 6's two lines, a clock seam in
`mcpclient.Options`, and `internal/cli/mcp_test.go` to the Files. This plan stays `proposed` until the owner approves
execution.)*

## Goal

Recycle a session's loaded MCP servers from `/mcp reconnect` and `/mcp reconnect <server>`, for stdio and streamable HTTP, by closing and connecting again on the connection gobble already owns. Add no dependency and change no file in `go-mcp-lib`.

*(2026-12-25, O1)* Report the session's loaded servers from `/mcp status` and `/mcp status <server>`, connecting and
closing nothing.

## Grounding Reference

Re-read these at the execution HEAD before writing Go. If a cited fact moved, amend the pair and stop for a new approval.

| Boundary | Where to re-read |
|---|---|
| Command parse | [`command/command.go`](../../command/command.go) `Parse`: one name token, the rest is arguments |
| Advertised commands | [`acpserver/commands.go`](../../acpserver/commands.go) `commands` and `handlers`; [`acpserver/commands_test.go`](../../acpserver/commands_test.go) requires advertisement ⊆ handlers |
| Session set | [`acpserver/mcp.go`](../../acpserver/mcp.go) `mcpServers`, `startMCP`, `closeMCP`. A minion's manager is the root's and `closeMCP` skips `shared` |
| Connect and close | [`mcpclient/manager.go`](../../mcpclient/manager.go) `Start`, `Close`; [`mcpclient/conn.go`](../../mcpclient/conn.go) `connect`, `open`, `close`. `connect` closes `done` once |
| Stdio stop | [`mcpclient/proc.go`](../../mcpclient/proc.go) `stopper.Close` and `guardCall` (0087-MADR) |
| Calls | [`mcpclient/tool.go`](../../mcpclient/tool.go) `Run`: a nil session is an error result; the call is not replayed |
| Notices | [`acpserver/mcp.go`](../../acpserver/mcp.go) `reported` is once per server name |
| Voices | [`personality/keys.go`](../../personality/keys.go) and `personality/builtin/{boring,dry,snarky,bombastic}/messages.md` |
| Guide | [`docs/guides/mcp-servers.md`](../guides/mcp-servers.md) |
| Non-adoption | go-mcp-lib `0016-MADR-adopt-go-mcp-lib-in-first-fleet-consumers.md`. Do not import that module |
| Per-connection fields *(2026-12-25)* | `mcpclient/conn.go` `conn`: `done`, `cancel`, `stdio`, `unauthorized`, `stderr` (S25, S26, O3); `Manager.Wait` reads `done` unlocked (`mcpclient/manager.go:46-55`) |
| Guard target *(2026-12-25)* | `mcpclient/proc.go` `stopServer` reads `c.stdio` when it fires (S25) |
| Schema-notice keys *(2026-12-25)* | `acpserver/mcp.go` `reportSchemas`: keys by `mcp__` tool name (S16) |
| Line session *(2026-12-25)* | `internal/cli/slash.go` `registry`, `slash`, `complete` (S29, S30) |
| Template collision *(2026-12-25)* | `acpserver/sysprompt.go` `templates` (S35) |
| 0005's command rows *(2026-12-25)* | `0005-MADR-v1-feature-scope.md` CLI and Lifecycle rows; `0005-PLAN-v1-feature-scope.md` F8 steps 3 and 5 (O1) |
| SDK close and retry *(2026-12-25)* | go-sdk v1.8.0 `mcp/streamable.go` `streamableClientConn.Close` (the DELETE) and the SSE retry loop (S12) |
| Evidence table *(2026-12-25)* | the MADR's "Evidence, 2026-12-25", E1 to E28 |
| Status sources *(2026-12-25, O1)* | `mcpclient/manager.go` `Status` and `Statuses`; `mcpclient/config.go` `Server.Transport` (joins arguments: never printed, S45); `internal/cli/mcp.go` `listText` (the state words, S40) |
| Minion marks *(2026-12-25, O6)* | `acpserver/agent.go` `liveSession.minions` and `turnTools`; `acpserver/minionsession.go` `minionTools`; `acpserver/miniontask.go` `foregroundTurn`; `acpserver/minionconn.go` (no notices, 0089-MADR BR15); 0076-MADR R353 (S49, S50) |
| Cancelled command *(2026-12-25, O4)* | `acpserver/commands.go` `runCommand`: a handler error under a cancelled turn answers `cancelled` |

## Prerequisites

1. ~~The MADR is accepted. It is, as of 2026-12-25, with every review question ruled option A.~~ *(2026-12-25: the
   MADR is `proposed` again until the owner rules O1 to O6. The seven earlier rulings stand.)* *(2026-12-25, later:
   O1 to O6 are ruled; the MADR stays `proposed` until O7 to O9 are ruled.)* *(2026-12-25, later still: O7 to O9
   are ruled and the MADR is `accepted`.)*
2. The owner explicitly approves execution of this plan.
3. No new module. `go.mod` and `go.sum` do not change. No file in `go-mcp-lib` changes.
4. 0005-PLAN F8's OAuth, exposure modes, and `list_changed` are not this plan.

## Scope

* `mcpclient`: recycle one connection in place, and recycle a named server or every enabled server on the manager.
* `acpserver`: the `mcp` slash command, its handler, and clearing once-only notices for servers this command recycled.
* *(2026-12-25)* `/mcp status [server]` (O1, S40 to S48); the per-server generation that clears the root's and every
  live minion's marks (O6, S49); one Info record per recycled server (O5).
* Personality keys and the four built-in message files, so the replies are not hardcoded English in the handler.
* [`docs/guides/mcp-servers.md`](../guides/mcp-servers.md): the command, both transports, no file reread, disabled servers stay disabled.
* [`mcpclient/doc.go`](../../mcpclient/doc.go): the sentence that parks reconnects in 0005-PLAN F8 is narrowed to OAuth, exposure, and `list_changed`.
* Tests named in the MADR state table.

Out of scope: `gobble mcp` file commands, rereading `mcp.json`, OAuth, exposure, `list_changed`, SSE, ACP-transport servers, replaying a failed call, and any `go-mcp-lib` change.

### Files *(2026-12-25)*

Changed:

* `mcpclient/conn.go`: the recycle on `conn`; `done`, `cancel` and `stdio` replaced under `mu` (S26); O3's reset.
* `mcpclient/manager.go`: `Manager.Reconnect(ctx, name)`, the closed mark and the recycle lock (S17, S27);
  `Wait` reads `done` under the lock (S26).
* `mcpclient/proc.go`: `guardCall` stops the transport of its own call (S25).
* `mcpclient/doc.go`: the parked sentence (P4).
* `acpserver/commands.go`: `mcp` in `commands` and `handlers`.
* `acpserver/mcp.go`: clearing `reported` for the recycled servers, through the manager's owner map for schema
  keys (S16); O6's choice.
* `personality/keys.go` and `personality/builtin/{boring,dry,snarky,bombastic}/messages.md`: the reply keys.
* `docs/guides/mcp-servers.md`.
* `docs/README.md`: the 0093 rows' status.
* ~~Under O1's option A only: `docs/decisions/0005-MADR-v1-feature-scope.md` and
  `docs/decisions/0005-PLAN-v1-feature-scope.md`, dated notes only.~~ *(2026-12-25: O1 ruled "Build /mcp status
  too"; the 0005 notes were written in the records pass that recorded the rulings, so no build phase edits 0005.)*

*(2026-12-25, what the rulings add to the changed files above:)*

* `mcpclient/conn.go`: the per-server generation under `mu` (S49); O3's reset, `unauthorized` stored false and
  `stderr` replaced with a new `tail` before each new transport; O4's "reconnect cancelled" failure.
* `mcpclient/manager.go`: the all-form closes every selected server together, then opens them together, and waits
  for every end state (O2); a `Generation(server)` read for `acpserver` (S49).
* `acpserver/mcp.go`: `liveMCP.reported` keyed to the generation it was reported at (S49), for failure and schema keys.
* `acpserver/commands.go`: the hint `status|reconnect [server]`.
* `personality/keys.go` and the four `messages.md`: the status heading key, beside the reconnect keys.
* `docs/guides/mcp-servers.md`: `/mcp status` too.
* *(2026-12-25, O8)* `mcpclient/conn.go`: `Options.Now`, the clock seam; on `conn`, the connected-since time and the
  last reconnect's time, state and error first line, under `mu` (S51).
* *(2026-12-25, O8)* `mcpclient/manager.go`: `Status` gains both, tagged `json:"-"`; `Reconnect` records the last
  reconnect at each server's end state.
* *(2026-12-25, O8)* `internal/cli/mcp_test.go`: `TestMCPListJSONUnchanged` (S51). `internal/cli/mcp.go` is not
  changed: `listText` prints neither time.

New:

* `mcpclient/reconnect_0093_test.go` (and `_unix_test.go`, `_windows_test.go` for the per-OS stdio legs).
* `acpserver/mcpcmd.go`: the `/mcp` handler, both forms *(2026-12-25: `status` and `reconnect`)*.
* `acpserver/mcpcmd_0093_test.go`. *(2026-12-25: holds the `TestMCPStatus*` tests, `TestMCPReconnectLog` and
  `TestMCPReconnectClearsMinionMarks` too.)*

A file outside this list found at P0 or during a phase is a deviation: stop and amend the pair.

## Implementation Steps

### P0. Re-ground

1. Re-read the Grounding Reference at HEAD. Record drift in this plan's execution record. If a relied-on behaviour changed, amend the pair and wait.
2. Confirm `connect` still closes `done` once, `close` still sets state closed and waits, and stdio stop is still the 0087 sequence. The recycle has to reset `done` and the cancel func. It must not weaken the stop.
3. *(2026-12-25)* Re-check each line of the MADR's "Evidence, 2026-12-25" table at HEAD. Confirm O1 to O6 are ruled
   and recorded as rows in the MADR, and the MADR is `accepted`. If any is open, stop. *(2026-12-25, later: O1 to O6
   are ruled; read "O1 to O9". Re-check too the grounding lines of the MADR's two 2026-12-25 row sections, for
   `/mcp status` and for O6.)*

Exit: citations still describe HEAD, or the pair is amended and re-approved.

### P1. Failing tests

Add the tests named in the MADR before the production change, against the current manager and command set. They must fail because recycle and the command do not exist, not because a fixture is wrong.

| Test | Rows |
|---|---|
| `TestMCPReconnectAll` | S1, S29 |
| `TestMCPReconnectOne` | S2 |
| `TestMCPReconnectClosesThenConnects` | S3 |
| `TestMCPReconnectFromFailed` | S4 |
| `TestMCPReconnectSkipsDisabled` | S5 |
| `TestMCPReconnectUnknown` | S6, S23 |
| `TestMCPReconnectUsage` | S7, S8 |
| `TestMCPReconnectNone` | S9 |
| `TestMCPReconnectCancel` | S10 (and O4 as ruled) |
| `TestMCPReconnectInterruptsCall` | S11 |
| `TestMCPReconnectHTTP` | S12 |
| `TestMCPReconnectStdio` | S13, S36 (per OS) |
| `TestMCPReconnectPartial` | S14 |
| `TestMCPReconnectNeedsAuth` | S15 (and O3 as ruled) |
| `TestMCPReconnectRetainsNames` | S16 |
| `TestMCPReconnectDuringSessionClose` | S17 |
| `TestMCPReconnectNoReread` *(2026-12-25)* | S18, S39 |
| `TestMCPReconnectCallInWindow` *(2026-12-25)* | S24 |
| `TestMCPReconnectGuardSparesNewServer` *(2026-12-25)* | S25 |
| `TestMCPReconnectConcurrentWait` *(2026-12-25)* | S26 |
| `TestMCPReconnectSerialized` *(2026-12-25)* | S27 |
| `TestMCPReconnectNotFromMinion` *(2026-12-25)* | S28 |
| `TestMCPReconnectLineAccepts` *(2026-12-25)* | S29, S30 |
| `TestMCPReconnectNoPrompt` *(2026-12-25)* | S31 |
| `TestMCPReconnectNoSecrets` *(2026-12-25)* | S33 (and O5 as ruled) |
| `TestMCPReconnectSessionServer` *(2026-12-25)* | S34 |
| `TestMCPReconnectShadowsTemplate` *(2026-12-25)* | S35 |
| `TestMCPReconnectAfterCrash` *(2026-12-25)* | S37 |
| `TestMCPReconnectCrashAgain` *(2026-12-25)* | S38 |
| `TestMCPReconnectAll` leg `parallel` *(2026-12-25)* | O2 |
| `TestMCPReconnectNeedsAuth` leg `reset`; `TestMCPReconnectStdio` leg `stderr_reset` *(2026-12-25)* | O3 |
| `TestMCPReconnectCancel` legs `during_open`, `during_close` *(2026-12-25)* | O4 |
| `TestMCPReconnectLog` *(2026-12-25)* | O5 |
| `TestMCPReconnectClearsMinionMarks` *(2026-12-25)* | O6, S49 |
| `TestMCPReconnectClearsMinionMarks` leg `mid_turn` *(2026-12-25)* | S50 |
| `TestMCPStatusAll`; `TestMCPReconnectLineAccepts` leg `status` *(2026-12-25)* | O1, S40 |
| `TestMCPStatusStates` *(2026-12-25)* | S41 |
| `TestMCPStatusOne` *(2026-12-25)* | S42 |
| `TestMCPStatusUnknown`; `TestMCPReconnectUsage` leg `status_two_names` *(2026-12-25)* | S43 |
| `TestMCPStatusNone` *(2026-12-25)* | S44 |
| `TestMCPStatusNoSecrets` *(2026-12-25)* | S45 |
| `TestMCPStatusReadOnly` *(2026-12-25)* | S46 |
| `TestMCPReconnectNotFromMinion` leg `status` *(2026-12-25)* | S47 |
| `TestMCPStatusAfterReconnect` *(2026-12-25)* | S48 |

*(2026-12-25: O7, O8 and O9 are open. Each ruled option becomes a leg of the test beside it, `TestMCPStatusNoSecrets`
or `TestMCPStatusOne` for O7, `TestMCPStatusStates` for O8, `TestMCPReconnectClearsMinionMarks` for O9, with a plant,
before P0 can pass.)* *(2026-12-25, later: ruled; their tests are the rows below. O8's test is `TestMCPStatusTimes`,
not a leg of `TestMCPStatusStates`.)*

| Test | Rows |
|---|---|
| `TestMCPStatusNoSecrets` leg `stderr` *(2026-12-25)* | O7 |
| `TestMCPStatusTimes` (fake clock in `Options.Now`); `TestMCPListJSONUnchanged` *(2026-12-25)* | O8, S51 |
| `TestMCPReconnectClearsMinionMarks` leg `next_read_only` *(2026-12-25)* | O9 |

S18 is the absence of a file reread: ~~`TestMCPReconnectAll` uses the loaded set and a test that edits `mcp.json` after start and still recycles the old set~~ `TestMCPReconnectNoReread` edits `mcp.json` after start and still recycles the old set *(2026-12-25: the test is named)*. S19, S20, and S21 stay on existing tests. S22 is `go.mod` unchanged and `make archtest` still confining the SDK to `mcpclient`. S32 is out of scope with no test. The O-rows' tests are written once each row is ruled, as legs of the tests named beside them.

Exit: each new test fails for the missing behaviour. No production change in this phase.

### P2. Recycle in `mcpclient`

1. Add a recycle on `conn` that, for an enabled server, ~~cancels the in-flight connect or call context,~~ cancels the in-flight connect context *(2026-12-25: `conn` holds no call context; an in-flight call fails because its session is closed, `mcpclient/tool.go:127-135`)*, closes the `ClientSession`, runs the existing stdio stop when there is one, waits for the old connect goroutine, then opens again with a new `done` channel, a new cancel, and a new transport. Do not send an old HTTP session id. There is nowhere to send one: `open` builds a new `StreamableClientTransport` from the URL.
2. A disabled server returns without connecting. An unknown name is rejected by the manager before any close.
3. Empty name means every enabled server, in `conns` order. One failure does not stop the rest and does not close a server this call already reopened. *(2026-12-25: whether the opens run together or one after another is O2; build as ruled.)* *(2026-12-25, O2 ruled: close every selected server together, as `Close` does, then open them together, a goroutine each, and wait for every end state; the result is in `conns` order, not completion order.)*
4. A manager that `Close` has finished must not start a process or an HTTP session. Recycle and `Close` share one lock. A cancel during the new open leaves that server not connected. *(2026-12-25: what state it is left in is O4.)* *(2026-12-25, O4 ruled: each selected server whose open did not finish, or did not start because the cancel came during the closes, is left `failed` with the error "reconnect cancelled"; `Reconnect` returns only after every open goroutine has ended.)*
5. Keep `owners`. Do not replay `tools/call`.
6. *(2026-12-25)* Replace `done`, `cancel` and `stdio` under `conn.mu`, and read `done` under it in `Manager.Wait` and
   `close` (S26).
7. *(2026-12-25)* `guardCall` captures the stdio transport its call used when it is armed, and `stopServer` stops that
   one (S25).
8. *(2026-12-25)* Apply O3's ruling to `unauthorized` and `stderr` at each new open. *(2026-12-25, O3 ruled "Reset
   both": store `unauthorized` false and set `stderr` to a new `tail` under `mu` before the new transport is built,
   so a stopped process's late writes land in the old tail.)*
9. *(2026-12-25)* The connect context: the manager's base, which keeps values and drops the start context's cancel,
   as `Start` (`mcpclient/manager.go:28`). It is also cancelled when the caller's context ends during the open (S10).
   A finished session must not end with the turn.
10. *(2026-12-25, S49)* Give `conn` a generation under `mu`, raised once per recycle of that server before its close,
    and a `Manager.Generation(server)` read. A recycle never writes any `liveMCP`.
11. *(2026-12-25, O8, S51)* Add `Options.Now func() time.Time` (nil is `time.Now`), read through one helper as
    `getenv` is. On `conn`, under `mu`: set the connected-since time where `connect` sets `connected`; clear it where a
    recycle closes the connection and wherever the state becomes anything but `connected`. `Reconnect` sets each
    server's last reconnect (time, end state, error first line) once that server reaches its end state, a cancel's
    "reconnect cancelled" included. `Status` gains both as `json:"-"` fields; `Statuses` copies them under `mu`.

Exit: S1 through S6, S10 through S17, ~~and the S18 file-edit test~~ S18, S24 to S27 and S36 to S39 *(2026-12-25)* are green in `mcpclient`. S7 through S9 wait for the command. *(2026-12-25: and the `mcpclient` legs of O2, O3 and O4, and S48's `Statuses` race leg.)*

### P3. The slash command

1. Advertise `mcp` with hint `reconnect [server]`. Handle only a first argument of `reconnect`. No further argument recycles every enabled server. One further argument is the server name, the rest of the line trimmed, matched exactly. Any other shape prints usage and does not close or connect.
2. No manager, or MCP off, says there are no servers.
3. After a recycle, clear `liveMCP.reported` entries for the servers this command selected, so a new failure or schema note is reported once on a later prompt. *(2026-12-25: the failure keys are server names; the schema keys are "tool schema rewritten: NAME" and "tool schema flagged: NAME" by `mcp__` name, found through the manager's owner map. A live minion's own map follows O6.)*
4. Replies come from the personality catalog. Add keys for usage, no servers, unknown name, disabled, and one line per server outcome (name, state, error first line). Fill boring, dry, snarky, and bombastic. The handler does not hardcode those sentences. *(2026-12-25: the outcome line carries no env, header or argument value, S33. O4's option A adds a "reconnect cancelled" text. O5's ruling sets the log record.)*
5. `/help` lists the command because it walks `commands`. The advertisement test must send `/mcp` and `/mcp reconnect` without taking a model turn.
6. *(2026-12-25, O1)* The hint is `status|reconnect [server]`. A first argument of `status` with no further argument
   reports every loaded server in load order; with one, that server; with more, usage (S43). Build the block from
   `Manager.Statuses` as S40 says: `gobble mcp list`'s state words, the transport kind (`http` when `Server.IsHTTP`, else
   `stdio`, from a field `Status` gains with the tag `json:"-"`, as `Exposed` has, so `gobble mcp list --json` is
   unchanged; never `Status.Transport` itself, S45), the tools line,
   `FirstLine` of the error for failed and needs-auth. The heading is a new personality key in the four voices; the
   data lines are fixed English. No servers is S9's key plus the session's config-error notes (S44). The status
   path calls no `Wait`, no `Reconnect`, and touches no mark (S46). O7 and O8 set whether the stderr tail and an
   uptime are shown; build as ruled. *(2026-12-25, O7: the error's first line only, in both forms. O8, S51: for a
   connected server "connected since TIME (DURATION)", whole seconds to `Options.Now`; for every enabled server "last
   reconnect: TIME, STATE" with the error's first line when not connected, or "last reconnect: never"; neither for a
   disabled server. TIME is `15:04:05` local, with the date before it when not today. The duration and times come
   from the manager's clock seam, never from `time.Now` in `acpserver`.)*
7. *(2026-12-25, S49)* `liveMCP.reported` keeps the generation each key was reported at. A failure key's server is the
   key; a schema key's is its `SchemaNote.Server`. A mark counts only while it equals `Manager.Generation` of its
   server. Nothing outside a session's own turn writes its map. The step 3 clear is this comparison, for the root and
   every live minion alike; O9 sets whether a running minion is also told at once. *(2026-12-25, O9 ruled "At its
   next read only (Recommended)": no record and no notice for a running minion until its own next read.)*
8. *(2026-12-25, O5)* After the recycle, one Info record per recycled server, "mcp: server reconnected", with the
   server's name, transport kind, state before and after, `FirstLine` of the error when it did not connect, and the
   duration; none for a disabled or unknown server; never an env, header or argument value or the stderr tail.

*(2026-12-25: step 3's "clear" is built as step 7's comparison, not as a write to any map.)*

Exit: S7, S8, ~~and S9~~ S9, S28 to S31, S33 to S35 *(2026-12-25)* are green. *(2026-12-25, later: and O1, O4's
next-prompt notice, O5, O6, S40 to S50, and the legs of O7 to O9 as ruled.)* A minion prompt still cannot run the command, because `promptOn` already refuses a minion id. S11 covers the shared manager from the root.

### P4. Docs and the parked sentence

1. Update [`docs/guides/mcp-servers.md`](../guides/mcp-servers.md): the command, both transports, close-then-connect, disabled servers left disabled, no reread of `mcp.json`, in-flight calls fail. *(2026-12-25, O1: and `/mcp status`, what it shows and that it changes nothing; the all-form's parallel opens, O2; "reconnect cancelled", O4.)*
2. Narrow the reconnect sentence in [`mcpclient/doc.go`](../../mcpclient/doc.go). Do not edit 0005-PLAN. *(2026-12-25: under O1's option A, 0005-PLAN F8 steps 3 and 5 and 0005-MADR's CLI and Lifecycle rows each gain a dated note naming this record; no 0005 text is rewritten. Under option B nothing in 0005 changes.)* *(2026-12-25, later: O1 ruled option C; the notes on 0005-PLAN F8 steps 3 and 5 and 0005-MADR's CLI row and command table row were written in the records pass. This step edits no 0005 file.)*
3. *(2026-12-25)* Update the 0093 rows in `docs/README.md` with the phase's status.

Exit: the guide matches the MADR. `go.mod` is unchanged.

### P5. Plants

On a scratch copy only, each of these must fail the named test. Do not leave the plants in the tree. *(2026-12-25: run them through go-shared's `scripts/plant.py` from the sibling checkout, as `AGENTS.md` says for PLAN plants.)*

* Skip the close before the new open. S3 fails.
* Recycle a disabled server. S5 fails.
* Reread `mcp.json` and connect a server added after start. The S18 test fails.
* Replay the interrupted call. S11 fails.
* Send a stored `Mcp-Session-Id` on the new HTTP connect. S12 fails.
* Signal only the direct stdio child and leave a descendant. S13 fails.
* Stop the all-form at the first failure. S14 fails.
* *(2026-12-25)* The call waits for the new session. S24 fails.
* *(2026-12-25)* The guard reads `c.stdio` when it fires, as built. S25 fails.
* *(2026-12-25)* `done` replaced without the lock. S26 fails under `-race`.
* *(2026-12-25)* The manager's recycle lock removed. S27 fails.
* *(2026-12-25)* `parsePrompt` parses a minion's text. S28 fails.
* *(2026-12-25)* `mcp` advertised with no handler. S29 fails.
* *(2026-12-25)* The handler asks permission first. S31 fails.
* *(2026-12-25)* The reply prints the resolved headers. S33 fails.
* *(2026-12-25)* The recycle reloads the file entry for a replaced name. S34 fails.
* *(2026-12-25)* `mcp` missing from `handlers()`. S35 fails.
* *(2026-12-25)* The ladder skipped. S36 fails.
* *(2026-12-25)* Servers in state `connected` skipped. S37 fails.
* *(2026-12-25)* A retry loop on failure. S38 fails.
* *(2026-12-25)* `$NAME` values cached from the first open. S39 fails.
* *(2026-12-25)* One plant per O-row once ruled, against the ruled option.
* *(2026-12-25, O1)* `status` routed to usage. `TestMCPStatusAll` fails.
* *(2026-12-25, O2)* Opens one after another. `TestMCPReconnectAll/parallel` fails at its context bound.
* *(2026-12-25, O2)* The reply in completion order. `TestMCPReconnectAll/parallel` fails.
* *(2026-12-25, O3)* `unauthorized` not reset. `TestMCPReconnectNeedsAuth/reset` fails.
* *(2026-12-25, O3)* The stderr tail kept across opens. `TestMCPReconnectStdio/stderr_reset` fails.
* *(2026-12-25, O4)* A cancelled server left `closed`. `TestMCPReconnectCancel` fails.
* *(2026-12-25, O5)* One record for the whole command. `TestMCPReconnectLog` fails.
* *(2026-12-25, O5)* The record carries `Status.Transport`. `TestMCPReconnectLog` and `TestMCPReconnectNoSecrets` fail.
* *(2026-12-25, O6, S49)* The generation compared in the root's `liveMCP` only. `TestMCPReconnectClearsMinionMarks` fails.
* *(2026-12-25, S49)* The root walks its minions and clears their maps. `TestMCPReconnectClearsMinionMarks` fails under `-race`.
* *(2026-12-25, S50)* The minion's tool bound to the old session. `TestMCPReconnectClearsMinionMarks/mid_turn` fails.
* *(2026-12-25, S40)* Servers listed in reverse order. `TestMCPStatusAll` fails.
* *(2026-12-25, S41)* `connecting` and `closed` omitted. `TestMCPStatusStates` fails.
* *(2026-12-25, S42)* The name ignored. `TestMCPStatusOne` fails.
* *(2026-12-25, S43)* An unknown name prints every server. `TestMCPStatusUnknown` fails.
* *(2026-12-25, S44)* A nil `liveMCP` dereferenced. `TestMCPStatusNone` fails.
* *(2026-12-25, S45)* The reply prints `Status.Transport`. `TestMCPStatusNoSecrets` fails.
* *(2026-12-25, S46)* Status calls `Manager.Wait`. `TestMCPStatusReadOnly` fails.
* *(2026-12-25, S46)* Status marks the server reported. `TestMCPStatusReadOnly` fails.
* *(2026-12-25, S47)* `parsePrompt` parses a minion's text. `TestMCPReconnectNotFromMinion/status` fails.
* *(2026-12-25, S48)* `Reconnect` returns before its opens end. `TestMCPStatusAfterReconnect` fails.
* *(2026-12-25)* O7, O8 and O9: one plant each against the ruled option, added when ruled. *(2026-12-25, later: the
  four entries below.)*
* *(2026-12-25, O7)* The named form prints the error's full text. `TestMCPStatusNoSecrets/stderr` fails.
* *(2026-12-25, O8, S51)* Connected-since not reset by a recycle; the times read from `time.Now`. `TestMCPStatusTimes`
  fails for each.
* *(2026-12-25, O8, S51)* The new `Status` fields given JSON names. `TestMCPListJSONUnchanged` fails.
* *(2026-12-25, O9)* The root writes a running minion's record at the recycle.
  `TestMCPReconnectClearsMinionMarks/next_read_only` fails.

Exit: every plant caught. Scratch copies deleted.

## Verification

* `go test ./mcpclient/ ./acpserver/ ./personality/ ./command/` for the packages this plan touches. The available-dev-hosts skill applies before a suite-level run. This plan does not require `go test ./...`. *(2026-12-25: `./internal/cli/` joins the list for S29 and S30.)*
* `make archtest` for S22.
* ~~`python3 scripts/go_precheck.py` on the changed Go files before staging.~~ `make pre-add-check FILES="..."` on the changed Go files before staging *(2026-12-25: there is no `scripts/go_precheck.py`; the pre-add check is `scripts/go-precheck.sh` through `make pre-add-check`, `AGENTS.md:133-140`)*.
* `python3 scripts/check_records.py --check-all` and `python3 scripts/check_record_status.py` before a commit.
* *(2026-12-25)* `make preflight` before each phase commit (`AGENTS.md:154-157`), through `run-on-host` or `run-heavy`.
* *(2026-12-25)* The new goroutine and timer tests (S10, S17, S25, S26, S27) repeat under `-race -count=50` on one host
  before the commit, and on Linux in the pre-push run, through `run-on-host`. *(2026-12-25, later: and O2's
  `parallel` leg, O4's `TestMCPReconnectCancel`, S48's `TestMCPStatusAfterReconnect` and S49's
  `TestMCPReconnectClearsMinionMarks`, with `GOMAXPROCS=2`.)*
* *(2026-12-25)* The per-OS stdio legs (S13, S36) run on macOS, Linux and native Windows before a push. CI's
  `validate` job runs `go test ./...` on `ubuntu-24.04`, `macos-15` and `windows-2025`, and `make race` on the first
  two (`.github/workflows/ci.yml:51`, `:80-105`); the Windows leg is checked on the owner's Windows laptop first.

## Rollback

Revert the phase commit. No migration, no release, no tag. This pair stays unless the owner asks to remove it.

## Completion Criteria

Every decided row has the test named in the MADR, the plants were caught, the guide matches, `go.mod` is unchanged, and the verification commands exited 0. S19, S20, and S21 were not implemented. *(2026-12-25: each phase exits on no blocker, every row of that phase tested, and its plants caught. O1 to O6 are ruled before P0.)* *(2026-12-25, later: O1 to O6 are ruled; O7 to O9 are ruled
before P0, and the MADR is `accepted`.)* *(2026-12-25, later still: all nine are ruled; the MADR is `accepted`; P0
waits only for the owner's approval of this plan.)*

## Execution record

Nothing has run. This file is the proposal only. *(2026-12-25: each pass of a phase is numbered here, P0 pass 1
first, with its commands, exit codes and plant results.)*
