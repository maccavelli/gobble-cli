---
status: "accepted"
date: 2026-12-25
---

# Add `/mcp reconnect` in gobble, and add nothing for it to go-mcp-lib

*(2026-12-25, grounding review: the status goes back from ~~`accepted`~~ to `proposed`. The owner's seven rulings of
2026-12-25 ("Owner ruling" below) stand, and no decided row is reversed. The review proved the record's assertions
against `main` at `008e5f5` ("Evidence, 2026-12-25"), corrected six of them in dated notes, added rows S24 to S39,
and found six cases no ruling settles, rows O1 to O6. A record with an open row is `proposed` (this repository's
`madr-and-plan-writing` rule). It returns to `accepted` once the owner rules O1 to O6.)*

*(2026-12-25, the owner's rulings on O1 to O6: each is recorded as a decided row ("Owner's rulings on O1 to O6"
below), with its outcome, test and plant. O1, "Build /mcp status too", widens this record: it builds `/mcp status`
beside `/mcp reconnect`, so it closes 0005's `/mcp [status|reconnect]` item. The title and slug keep their first
wording; the scope is this note's. `/mcp status`'s cases are rows S40 to S48; O6's mechanism is rows S49 and S50.
Three cases no ruling or code settles are open, O7 to O9, so the status stays `proposed`.)*

*(2026-12-25, later: the owner ruled O7 to O9, recorded as rows in "Owner's rulings on O7 to O9, 2026-12-25". O8,
"Connected-since + last reconnect", adds row S51. No row is open, so the status is `accepted`. The paired plan stays
`proposed` until the owner approves execution.)*

## Context and Problem Statement

A gobble session connects its MCP servers when the session starts and keeps
those processes and HTTP sessions until the session closes. If a server dies,
or its stream dies in a way the client does not repair, the user has to exit
the harness and start it again. The request is a slash command that recycles
the connections without that restart:

* `/mcp reconnect` recycles every configured server of the session.
* `/mcp reconnect <servername>` recycles that one server.
* A server that is already connected is closed, then connected again.
* Both transports gobble offers must work: stdio, and streamable HTTP.

This record decides where that behaviour is built. It does not build it.

*(2026-12-25, proved: nothing repairs a dead server today. `conn.connect` is the only writer of `StateConnected`
(`mcpclient/conn.go:100`), and nothing watches the `ClientSession` end afterwards. A stdio server that exits is
stopped by its exit watcher (`mcpclient/proc.go:65-68`) but its `conn` stays `connected` with the dead session, so
`Manager.Statuses` still says `connected` and `mcpTools` reports nothing (`acpserver/mcp.go:176-193` reports only
`failed`, `needs-auth`, and `connecting` on the first prompt). 0087-MADR R11 and 0089-MADR B27 record the same:
after a stop, "its next use is as after any server exit", and B27's test sees "MCP tool fx/echo failed: connection
closed".)*

### What gobble does today

Slash commands are one name token. [`command.Parse`](../../command/command.go)
accepts `/` plus a name of letters, digits, `_` and `-`, then the rest of the
line as arguments. [`acpserver/commands.go`](../../acpserver/commands.go) is
the advertised set. There is no `mcp` command. `gobble mcp add|list|remove`
is a different surface: it edits `mcp.json` and, for `list`, connects outside
a session. It cannot recycle the servers a running session already holds.

A session's servers are the file's, in file order, with an ACP
`session/new` server of the same name replacing the file entry, then any
other session servers ([`mcpServers`](../../acpserver/mcp.go)). SSE and an
ACP-transport server are not offered. [`mcpclient.Start`](../../mcpclient/manager.go)
connects each enabled server on its own goroutine. Disabled servers are
listed and never connected. The connections ignore the start context's
cancellation and live until [`Manager.Close`](../../mcpclient/manager.go).

[`conn.open`](../../mcpclient/conn.go) builds one transport, calls
`mcp.Client.Connect`, and lists tools. HTTP is
`mcp.StreamableClientTransport` with the server's URL, headers and
User-Agent. Stdio is gobble's own [`stdioTransport`](../../mcpclient/proc.go):
a process group on Unix and a Job object on Windows, JSON-RPC over the
go-sdk `IOTransport`, stopped by closing stdin, waiting the grace, then
ending the tree (0087-MADR). `conn.close` sets the state to closed, cancels
the connect context, waits for `connect` to finish, and closes the
`ClientSession`. `connect` closes `done` once. A second connect on the same
`conn` cannot reuse that channel.

*(2026-12-25, added: `conn.close` leaves a disabled server's state alone and returns at once
(`mcpclient/conn.go:280-283`). Three more fields live on `conn` across connects and are never reset: the 401 mark
`unauthorized` (`:67-68`, set by `headerTransport.RoundTrip` at `:318-320`, read by `failure` at `:105`), the stderr
tail `stderr` (`:66`, appended to a failure's text at `:109-114`), and `stdio`, the current stdio transport, which
`transport()` replaces (`:206-208`) and the 0087 call guard reads when it fires (`mcpclient/proc.go:121-131`). Rows
S25 and O3 decide what a recycle does with them. `Manager.Wait` reads `c.done` without the lock
(`mcpclient/manager.go:46-55`), and a minion's first prompt calls it (`acpserver/mcp.go:62`, `:157-161`), so
replacing `done` needs row S26.)*

Tool calls hold the `ClientSession` they read under the connection lock
([`mcpTool.Run`](../../mcpclient/tool.go)). A nil session is an error result,
not a panic. A call blocked on a stdio server that stopped reading is stopped
by the 0087 guard. There is no reconnect method, and
[`mcpclient/doc.go`](../../mcpclient/doc.go) still says reconnects arrive with
0005-PLAN F8, together with OAuth, exposure modes and `list_changed`. ~~None of
those three is this command.~~

*(2026-12-25, struck: 0005-PLAN F8 does hold this command. Its step 3 lists "Lifecycle rules: 10 s start-up wait,
retries, `list_changed`, reconnect" (`0005-PLAN-v1-feature-scope.md:297`) and its step 5 lists "`/mcp
[status|reconnect]`" (`:302`). 0005-MADR's CLI row lists `/mcp [status|reconnect]`
(`0005-MADR-v1-feature-scope.md:191`, and the command table at `:321`), and its Lifecycle row says "the server
reconnects on its next use" (`:189`). What is true: OAuth, exposure modes and `list_changed` are not this command.
This record takes `/mcp reconnect` out of F8 step 5 early, as 0002-PLAN Phases 5 and 8 took parts of F8 with a
dated note in 0005-PLAN (`:304`, `:306`). `/mcp status` and the reconnect on next use are not taken. Row O1 asks
how 0005 records that.)*

*(2026-12-25, O1 ruled "Build /mcp status too": this record takes `/mcp status` as well, so F8 step 5's
`/mcp [status|reconnect]` is this record's whole. The reconnect on next use, retries, `list_changed`, OAuth, exposure
and `gobble mcp get|login|logout` stay F8. 0005-PLAN F8 steps 3 and 5 and 0005-MADR's CLI row (`:191`) and command
table row (`:321`) carry dated notes naming this record.)*

Minions do not start servers. A minion's `liveMCP` points at the root's
manager and does not close it ([`mcpFor`](../../acpserver/mcp.go),
[`closeMCP`](../../acpserver/mcp.go)). A user prompt to a minion id is
refused. A minion can still be inside `tools/call` on that shared manager
while the user runs a command on the root. Tool names are sticky for the
session (`Manager.owners`). The next model turn reads `Manager.Tools` again,
so a recycled server's new tool list is what the next turn sees. Failure
notices are reported once per server name (`liveMCP.reported`).

*(2026-12-25, added: schema notices are kept in the same map but keyed by the `mcp__` tool name, as "tool schema
rewritten: NAME" and "tool schema flagged: NAME" (`acpserver/mcp.go:223`, `:232`), not by server name. Each minion
has its own `reported` map over the shared manager (`acpserver/mcp.go:62`); row O6.)*

gobble's MCP client code imports `github.com/modelcontextprotocol/go-sdk`
v1.8.0 and nothing from `go-mcp-lib`. The architecture test confines that
SDK import to `mcpclient`. A new module requirement needs a MADR in this
repository that names it.

### What go-mcp-lib does, and what it was told not to do

`go-mcp-lib` is an owned client and server API around the same SDK. Public
connect is `Client.Connect` on a transport handle. The handle is single-use:
`Claim` returns the underlying transport once. `ClientSession.Close` tears
that connection down. There is no `Reconnect`.

`transport.Command` states that the transport never restarts a child.
Restarts are the caller's, with a new `exec.Cmd` and a new handle. Its
shutdown signals the direct child. It does not create the process group or
Job object gobble uses to stop descendants. `transport.HTTPClient` builds a
streamable HTTP handle. The caller owns headers, TLS and the HTTP client.
A failed `Connect` closes the claimed transport. A later connect needs a
new handle.

The library's own
`0016-MADR-adopt-go-mcp-lib-in-first-fleet-consumers.md` records that
gobble-cli was added as a consumer on 2026-11-29 and removed the same day.
The owner's words, quoted there, are "gobble is not going to adopt
go-mcp-lib." The reasons recorded there still hold: gobble is a client of
arbitrary third-party servers, already on go-sdk v1.8.0, and the library
at that assessment did not beat the SDK for raw schemas, roots, content
types or OAuth. This record does not re-open that adoption.

### What the SDK already reconnects, and what it does not

go-sdk v1.8.0 `StreamableClientTransport` keeps a standalone GET SSE stream
for the life of one HTTP session and reconnects that GET if it drops, up
to `MaxRetries` (default 5). gobble does not set `MaxRetries`. That retry
is inside one `ClientSession`. It does not start a new initialize, it does
not replace a dead stdio process, and it does not run when the session has
already failed. It is not a substitute for close-then-connect.

*(2026-12-25, added: the same loop also resumes a call's SSE stream that carried an event id (`mcp/streamable.go:2522-2554`
in the v1.8.0 module). After `MaxRetries` attempts without progress it fails the whole connection (`:2545-2547`).
gobble's `conn` still says `connected` afterwards, as for a dead stdio server. Closing an HTTP `ClientSession` sends a
DELETE carrying the old `Mcp-Session-Id`, bounded by `closeDeleteTimeout`, 5 s (`:2023`, `:2774-2796`). It is skipped
when the session is already missing or the server is stateless.)*

This record did not probe a live server. The SDK comment and gobble's
constructors, read on 2026-12-25, are the evidence.

## Decision Drivers

* The user must recycle stdio and streamable HTTP servers from the session,
  including a server that is already connected, without exiting gobble.
* Stdio stop must stay the 0087 sequence. A reconnect that only signals the
  direct child would leave descendants gobble currently kills.
* gobble does not take a dependency on `go-mcp-lib` for this command.
* In-flight `tools/call` results are not replayed. A recycled call fails.
* 0005-PLAN F8's OAuth, exposure modes and `list_changed` stay where they are.
* `gobble mcp` keeps editing the file. This command does not.

## Considered Options

* Build the command and the recycle in gobble's `mcpclient` and `acpserver`, and add no reconnect API to go-mcp-lib.
* Add a reconnect method to go-mcp-lib and call it from gobble.
* Move gobble's MCP client onto go-mcp-lib, and build the command on that client.
* Treat the SDK's HTTP GET retry as enough, and add a slash command only for stdio.

## Decision Outcome

Chosen option: "Build the command and the recycle in gobble's `mcpclient` and `acpserver`, and add no reconnect API to go-mcp-lib", because the session, the process tree, the headers, the tool names and the slash command are already gobble's, and the library's own contract says a restart is a new handle owned by the caller. gobble is not adopting that library.

The command name is `mcp`. The parser cannot advertise a two-word name.
The advertised hint is `reconnect [server]`. Only these argument forms
recycle servers:

* `reconnect` with no further argument recycles every server the session
  loaded at start, in that order.
* `reconnect` plus one server name recycles that server. The name is the
  rest of the line, trimmed, matched exactly, and is not an `mcp__` tool
  name.

`/mcp` alone, or `/mcp` with any other first word, prints usage and
connects nothing. More than one name is a usage error and connects
nothing.

*(2026-12-25, O1: `status` is the second argument form. `/mcp status` reports every server the session loaded, and
`/mcp status <server>` one, connecting and closing nothing (rows S40 to S48). The advertised hint becomes
`status|reconnect [server]`. `/mcp` alone, or a first word other than `status` or `reconnect`, still prints usage.)*

Recycle does not re-read `mcp.json` and does not apply a server added to
the file after the session started. The set is the one `mcpServers`
already built: file entries, ACP replacements, and ACP additions. A
disabled server is not enabled and is not connected. An unknown name
closes nothing.

For a selected server in any other state, including connected, failed,
closed, connecting and needs-auth, the connection is closed if one is in
progress or open, then `open` runs again on the same `conn`. Close is the
existing close: cancel, wait for the connect goroutine, close the
`ClientSession`, and for stdio run the 0087 stop. The new open uses a new
`done` channel and a new transport. HTTP does not send the old
`Mcp-Session-Id`. Stdio starts a new process. A connect error leaves that
server failed or needs-auth, as `open` already does, and does not roll
back a server already recycled in the same command. The command waits for
each selected connect, ~~bounded by that server's existing timeout,~~ and by
the turn context. `session/cancel` stops the command. A server whose new
connect has not finished is left closed or failed, not half-initialized.

*(2026-12-25, struck: the timeout bounds only the open. `conn.open` wraps initialize and the tool list in
`Server.Timeout` (`mcpclient/conn.go:130`; default 60 s, `mcpclient/config.go:23`). The close before it is not
bounded by that timeout. A stdio stop takes up to `StopGrace` (0.5 s) plus the ladder's `StopTimeout` (2 s)
(`mcpclient/proc.go:20-23`, `:101-116`), and the reap waits up to `proctree.WaitDelay`, 2 s
(`internal/proctree/seams.go:19`). An HTTP close waits up to 5 s for its DELETE. So one server's recycle is bounded
by its stop bound plus its `Timeout`. Whether the all-form runs servers one after another or together is not
decided anywhere: row O2. What a cancelled recycle leaves is row O4.)*

*(2026-12-25, O2 and O4 ruled: the all-form closes every selected server, then opens them together, and reports in
load order; a server whose new open a cancel stopped is left `failed`, "reconnect cancelled". See those rows.)*

An in-flight call on a server being recycled fails. It is not retried.
That includes a minion call on the root's manager. The command does not
wait for minions to go idle.

Tool-name ownership is kept, so a tool that returns with the same server
name and tool name keeps the `mcp__` name it had. The next model turn
sees the new tool list. Failure and schema notices for a recycled server
are cleared, so a new failure is reported once.

No module is added. `go-mcp-lib` gains no type, method or file for this
command. A later consumer that wants a generic "new handle after close"
helper writes its own record in that repository. This command does not
wait for it.

### State table

| ID | Input or state | Resolution | Verification |
|---|---|---|---|
| S1 | `/mcp reconnect`, session has enabled stdio and HTTP servers | Decided: recycle each enabled server in load order; report each outcome | `TestMCPReconnectAll` |
| S2 | `/mcp reconnect <name>` for a loaded server | Decided: recycle that server only | `TestMCPReconnectOne` |
| S3 | Selected server already connected | Decided: close, then connect; a later call uses the new session | `TestMCPReconnectClosesThenConnects` |
| S4 | Selected server failed, closed, or still connecting | Decided: close anything live, then connect | `TestMCPReconnectFromFailed` |
| S5 | Selected server disabled | Decided: do not enable it; say it is disabled; connect nothing for it | `TestMCPReconnectSkipsDisabled` |
| S6 | Name not in the session's loaded set | Decided: ~~usage or not-found text~~ the unknown-server text, naming the name given *(2026-12-25: "usage or" struck; the PLAN's P3 step 4 has one key for an unknown name, and S7 owns usage)*; no server closed | `TestMCPReconnectUnknown` |
| S7 | `/mcp` with no arguments, or a first word other than `reconnect` *(2026-12-25, O1: or `status`)* | Decided: usage text; no connect and no close | `TestMCPReconnectUsage` |
| S8 | More than one name after `reconnect` | Decided: usage text; no connect and no close | `TestMCPReconnectUsage` |
| S9 | MCP off, or the session has no manager | Decided: say there are no servers; no error from Close | `TestMCPReconnectNone` |
| S10 | Turn context cancelled during recycle | Decided: stop; a server whose new connect did not finish is not left connected *(2026-12-25: what it is left as, and whether the next prompt reports it, is O4)* | `TestMCPReconnectCancel` |
| S11 | `tools/call` in flight on a selected server, including a minion on the shared manager | Decided: the call fails; it is not replayed; other servers are untouched when only one name was given | `TestMCPReconnectInterruptsCall` |
| S12 | Streamable HTTP server | Decided: new `ClientSession`, no old `Mcp-Session-Id`; the SDK GET retry is not this command *(2026-12-25, added: the old session's close sends one DELETE with the old id, bounded 5 s, as the SDK's `Close` does; the new initialize carries no session id)* | `TestMCPReconnectHTTP` |
| S13 | Stdio server | Decided: 0087 stop, then a new process; descendants of the old process end with that stop *(2026-12-25, added: on every OS, in R11's order: stdin closed, then the tree ended, a group ladder on Unix and the Job object terminated on Windows)* | `TestMCPReconnectStdio` (per OS) |
| S14 | `/mcp reconnect` and one server's new connect fails | Decided: the others stay on their new sessions; the report names the failure | `TestMCPReconnectPartial` |
| S15 | HTTP server answers 401 and the entry has no Authorization header | Decided: existing needs-auth text; no OAuth client in this command | `TestMCPReconnectNeedsAuth` |
| S16 | Tool list changes across the recycle | Decided: owners map kept; next model turn sees the new list; recycled servers' once-only notices are cleared *(2026-12-25, added: schema-notice keys are found through `Manager.owners`, which maps each `mcp__` name to its server; a removed tool's name stays reserved in `owners`, so no other tool takes it; resource tools follow the new session's capabilities, `mcpclient/resources.go:19-36`)* *(2026-12-25, O6 and S49: the notices are cleared for the root and every live minion, by a per-server generation; a schema key's server is `SchemaNote.Server`, which each note already carries, `mcpclient/manager.go:106-108`, `:130`)* | `TestMCPReconnectRetainsNames` |
| S17 | `session/close` overlaps the command | Decided: close wins; recycle does not start a process or HTTP session after the manager has closed | `TestMCPReconnectDuringSessionClose` |
| S18 | `mcp.json` changed after session start | Decided: not reread. Out of scope: a file reload is a different command | ~~no test beyond S1 using the loaded set~~ `TestMCPReconnectNoReread` *(2026-12-25: the PLAN already names a test that edits the file after start; it is given a name here)* |
| S19 | SSE or ACP-transport server | Out of scope: still not offered, so the command never sees one | existing session-server rejection |
| S20 | `gobble mcp add`, `list`, `remove` | Out of scope: file commands, not the live session | existing CLI tests stay green |
| S21 | OAuth, exposure modes, `list_changed` | Out of scope: still 0005-PLAN F8. This record does not amend that plan's other rows | no new test |
| S22 | `go-mcp-lib` | Decided: no dependency, no API change, no file in that repository | `go.mod` unchanged; archtest still confines the SDK to `mcpclient` |
| S23 | Server name with a space, or an `mcp__` tool name | Decided: not a loaded server name, so S6 | `TestMCPReconnectUnknown` |

#### Rows added 2026-12-25

Each row below is settled by the code as cited, or by a decided row it follows from. None reverses an owner ruling.

| ID | Input or state | Resolution | Verification | Plant |
|---|---|---|---|---|
| S24 | A call that starts after the close and before the new session exists | Decided (code): `conn.session()` is nil, so the call is the error result "MCP server NAME is not connected" (`mcpclient/tool.go:119-122`); not queued, not replayed | `TestMCPReconnectCallInWindow` | the call waits for the new session |
| S25 | The 0087 guard of a call made on the old session fires after the recycle has started the new process (`proctree.KillGrace`, 3 s, after the call's cancel; `mcpclient/proc.go:137-152`) | Decided (follows from S3: a later call uses the new session): the guard stops the transport its own call used, never the new one. Today `stopServer` reads `c.stdio` when it fires (`mcpclient/proc.go:121-131`), which `transport()` has already replaced | `TestMCPReconnectGuardSparesNewServer` (fake clock) | the guard reads `c.stdio` at fire time, as built |
| S26 | `Manager.Wait` (a minion's first prompt, `acpserver/mcp.go:157-161`) or `Manager.Close` running while a recycle replaces `done`, `cancel` and `stdio` | Decided (code: `Manager.Wait` reads `c.done` unlocked, `mcpclient/manager.go:46-55`; `Start` writes `cancel` unlocked, `:38-39`): these fields are replaced and read under `conn.mu`; the race detector is clean | `TestMCPReconnectConcurrentWait` (`-race -count=50`) | `done` replaced without the lock |
| S27 | Two `/mcp reconnect` at once | Decided (code): not possible on one session, since `claimTurn` refuses a second prompt, "a prompt is already running" (`acpserver/agent.go:1741-1744`). Each root has its own manager (`acpserver/mcp.go:136-145`). A minion cannot send the command (S28). The manager also serializes recycles with its close (the PLAN's P2 step 4) | `TestMCPReconnectSerialized` (two recycles called directly on one manager) | the manager's recycle lock removed |
| S28 | A minion's brief is `/mcp reconnect`, or a client prompts a minion id | Decided (code): a minion's prompt is never a command (`acpserver/agent.go:1410-1414`, 0076-MADR R366), and a prompt to a minion id is refused (`:1429`, `acpserver/peer.go:119`) | `TestMCPReconnectNotFromMinion` | `parsePrompt` parses a minion's text |
| S29 | Where the reply is shown: line mode, a TUI, an ACP client | Decided (code): one path. The reply is agent message text (`acpserver/commands.go:83`). The line session sends an agent command as a prompt (`internal/cli/slash.go:117-125`) and accepts it because it is advertised (`:42-56`). No TUI exists yet (`internal/tui/doc.go:1-5`) | `TestMCPReconnectAll` (ACP updates); `TestMCPReconnectLineAccepts` (the line registry holds `mcp`) | `mcp` advertised with no handler (the advertisement test fails) |
| S30 | Completion of `/mcp` and of a server name | Decided (code): `/mc` completes to `/mcp` from the registry (`internal/cli/slash.go:234-244`). Out of scope: argument completion. The line editor completes no command's arguments, and ACP carries only a hint (`acpserver/commands.go:65-67`). `gobble mcp`'s shell completion of names (`internal/cli/mcp.go:306`) is the file commands' | `TestMCPReconnectLineAccepts` (completion leg) | none: no new behaviour |
| S31 | Permission request or confirmation before closing servers | Decided: none. Starting servers asks nothing at session start (`acpserver/mcp.go:136-145`), the owner ruled "Close immediately", and a slash command is not a tool call, so permission rules do not apply | `TestMCPReconnectNoPrompt` (the test client records no `session/request_permission`) | the handler asks permission first |
| S32 | Telemetry | Out of scope: `telemetry` is a doc-only package (`telemetry/doc.go`) that nothing imports | none | none |
| S33 | Secrets in the reply or log: env and header values, arguments, stderr | Decided (the PLAN's P3 step 4 fixes the reply's fields): the reply names the server, its state and `FirstLine` of its error (`mcpclient/manager.go:170-175`), never env or header values, arguments or the stderr tail. A missing `$NAME` is named, not valued (`mcpclient/value.go:21-33`). What is logged is O5 | `TestMCPReconnectNoSecrets` (a failing server whose header and env carry a token: the token is in neither the reply nor the log) | the reply prints the resolved headers |
| S34 | Servers an ACP client sent in `session/new` | Decided (code): recycled with the values the client sent, literal (`mcpclient/config.go:168-184`); the command is advertised to every ACP client (`acpserver/commands.go:55-70`) | `TestMCPReconnectSessionServer` | the recycle reloads the file entry for a replaced name |
| S35 | A prompt template named `mcp` | Decided (code): once `mcp` is a built-in, that template is left out with the collision diagnostic, the built-in the winner (`acpserver/sysprompt.go:182-188`) | `TestMCPReconnectShadowsTemplate` | `mcp` missing from `handlers()` |
| S36 | A stdio server, or a descendant, that ignores stdin's close and SIGTERM | Decided (0087-MADR R7, R13; R4 on Windows): the ladder ends the group with SIGKILL after `StopTimeout` on Unix, and Windows terminates the Job object; the recycle then starts the new process | `TestMCPReconnectStdio` (stubborn leg, per OS) | the ladder skipped (the descendant's held pipe stays open) |
| S37 | A server that died after it connected (its `conn` still says `connected`) | Decided (S3's path): closed, then connected. The close of an already-stopped stopper returns at once (`mcpclient/proc.go:102`) | `TestMCPReconnectAfterCrash` | servers in state `connected` skipped |
| S38 | A server that fails again after the recycle | Decided (draft: nothing is retried): a failure during the open is `failed` or `needs-auth` (`mcpclient/conn.go:96-98`), shown in the reply, and reported once more on the next prompt (S16). A crash after the open leaves it `connected` with a dead session, as today. No automatic retry, no loop | `TestMCPReconnectCrashAgain` | a retry loop on failure |
| S39 | `$NAME` values in env and headers | Decided (code): resolved again at the new open from the process environment (`mcpclient/conn.go:166-194`), not from a reread file. Session servers are literal | `TestMCPReconnectNoReread` (env leg) | values cached from the first open |

#### Open rows as asked, 2026-12-25

~~Each needs the owner's ruling.~~ The recommended option is first. *(2026-12-25: each was ruled the same day; the
table stays as the question was put. The rulings are the next section's rows.)*

| ID | Case | Options (recommended first, with cost) |
|---|---|---|
| O1 | 0005 already lists `/mcp [status\|reconnect]` (`0005-MADR-v1-feature-scope.md:191`, `:321`; `0005-PLAN-v1-feature-scope.md:302`) and "the server reconnects on its next use" (`0005-MADR-v1-feature-scope.md:189`). How do the records say which part this command delivers? | **A.** Dated notes in 0005-PLAN F8 steps 3 and 5 and on 0005-MADR's CLI and Lifecycle rows: `/mcp reconnect` is delivered by this record; `/mcp status` and the reconnect on next use stay F8. Cost: two record edits in the build's docs phase, no code. This is how 0002-PLAN Phases 5 and 8 did it. **B.** Leave 0005 as it is, as this draft says. Cost: two records claim the command, and 0091's status reconciliation cannot tell F8 step 5 is partly built. **C.** Also build `/mcp status` here. Cost: one more argument form, its keys in four voices, two more tests; `/mcp` alone still prints usage, as ruled. |
| O2 | `/mcp reconnect` with several servers: one after another, or together? (Not decided anywhere. `Start` connects them together, `mcpclient/manager.go:30-41`.) | **A.** Close every selected server, then open them together as `Start` does, wait for all, and report in load order. Worst case: the slowest server's stop bound plus its `Timeout`. Cost: a goroutine per server and cancel fan-out in tests. **B.** One at a time in load order. Cost: simpler code, but the worst case is the sum: N × (stop bound + `Timeout`), 60 s each by default, with the line UI blocked throughout. **C.** Close, start the opens in the background, and return at once; outcomes arrive as next-prompt notices. Cost: the reply cannot report each outcome, which breaks S1. |
| O3 | Per-connection diagnostics after a recycle: the 401 mark and the stderr tail live on `conn` and are never reset (`mcpclient/conn.go:66-68`, `:105`, `:109-114`) | **A.** Reset both at each new open. Cost: two assignments and one test leg; the old process's stderr is no longer shown. **B.** Keep both. Cost: once a server has answered 401, any later failure reads as needs-auth, and the old process's stderr appears in the new failure's text. **C.** Reset the 401 mark, and keep stderr with a marker line between processes. Cost: a marker text, and the 2000-character window mixes processes. |
| O4 | What a cancelled recycle leaves (S10). `closed` is never reported by `mcpTools` (`acpserver/mcp.go:180-193`), so the server's tools disappear without a word | **A.** Mark it `failed` with "reconnect cancelled", so the next prompt reports it once. Cost: one error text in four voices and one test leg. **B.** Leave it `closed` with no report, as the draft implies. Cost: tools vanish silently until another `/mcp reconnect`. **C.** Let the open finish in the background after the cancel. Cost: it contradicts S10's "stop", and work outlives the turn that started it. |
| O5 | What is logged for a recycle. Today only the next prompt's "mcp: server needs attention" warning is logged (`acpserver/mcp.go:184-185`) | **A.** One Info record per selected server: server, transport, state before and after, `FirstLine` of the error, and duration; never env, header or argument values (S33). Cost: one line per server in the log. **B.** No new record; the existing warning on the next prompt is the only trace. Cost: a user-initiated restart leaves no trace in the log when it succeeds. **C.** Debug level only. Cost: invisible at the default level. |
| O6 | A running minion's own once-only notices (`acpserver/mcp.go:62`: each minion has its own `reported` map over the root's manager) | **A.** Clear only the root's map, as the PLAN's P3 step 3 says. Cost: a minion that already reported a server does not report a new failure of it. **B.** Also clear the matching entries in each live minion of the root. Cost: a walk of the root's minions under `Agent.mu`, and a test with a background minion. **C.** Move the per-server failure reports onto the shared manager. Cost: it changes 0076-MADR R353's per-session reporting. |

#### Owner's rulings on O1 to O6, 2026-12-25

The answer labels are the owner's, verbatim. O1 and O6 are not the recommended option.

| ID | Case | Ruling | Outcome | Verification | Plant |
|---|---|---|---|---|---|
| O1 | 0005 already lists `/mcp [status\|reconnect]` | "Build /mcp status too" | Decided: this record builds `/mcp status` beside `/mcp reconnect`, closing 0005's `/mcp [status\|reconnect]` item. 0005-PLAN F8 steps 3 and 5 and 0005-MADR's CLI row (`:191`) and command table row (`:321`) carry dated notes naming this record, written 2026-12-25; no 0005 text is rewritten. F8 keeps the reconnect on next use (`0005-MADR-v1-feature-scope.md:189`), retries, `list_changed`, OAuth, exposure and `gobble mcp get\|login\|logout`. `/mcp status`'s cases are rows S40 to S48, with O7 and O8 open | `TestMCPStatusAll` and the tests of S40 to S48 | `status` routed to usage (the handler knows only `reconnect`) |
| O2 | `/mcp reconnect` with several servers | "Close all, reconnect in parallel (Recommended)" | Decided: with no name, every selected (enabled) server is closed, the closes together as `Manager.Close` runs them (`mcpclient/manager.go:178-186`); then every one is opened together, a goroutine each as `Start` does (`:30-41`); the command waits for all, and the reply has one line per server in load order, whatever order they finish in. The worst case is the slowest server's stop bound plus its `Timeout`. The command returns only once every selected server is in its end state: connected, failed or needs-auth, or O4's after a cancel | `TestMCPReconnectAll` leg `parallel`: two HTTP fixtures whose initialize handlers each wait at one rendezvous for the other, so no wall clock decides; the second is released first; the reply lists them in load order | (a) opens one after another: the rendezvous never completes and the leg fails at its context bound; (b) the reply in completion order |
| O3 | The 401 mark and the stderr tail, kept on `conn` across opens | "Reset both (Recommended)" | Decided: each new open starts with `unauthorized` false and a new, empty stderr tail. The tail is replaced, not truncated: `transport()` binds `cmd.Stderr` to `c.stderr` (`mcpclient/conn.go:204`), so a new `tail` set before the new transport leaves a stopped process's late writes in the old one. The mark is set again only by the new transport's `RoundTrip` (`:318-320`). The old process's stderr is no longer shown | `TestMCPReconnectNeedsAuth` leg `reset`: an HTTP fixture answers 401, then after the reconnect answers 500; the state is `failed`, not `needs-auth`. `TestMCPReconnectStdio` leg `stderr_reset`: the old process writes a marker to stderr, the new one fails; the new failure text lacks the marker | (a) `unauthorized` not reset: the leg sees needs-auth; (b) the tail kept: the marker appears |
| O4 | What a cancelled recycle leaves (S10) | "Mark failed: 'reconnect cancelled' (Recommended)" | Decided: every selected server whose new open did not finish when the turn's cancel came, including one whose open had not started because the cancel came during the closes, is left `failed` with the error text "reconnect cancelled": fixed English in `conn.err`, as every `mcpclient` error text is. A server whose open finished first keeps its outcome. The cancelled command sends no reply (`runCommand` answers `cancelled`, `acpserver/commands.go:145-148`); the next prompt's `mcpTools` reports the server once, "mcp: server needs attention" (`acpserver/mcp.go:180-186`), because the recycle cleared its marks (S16, S49) | `TestMCPReconnectCancel` legs `during_open` and `during_close`: the state is `failed`, the error "reconnect cancelled"; the next prompt carries one notice naming the server | the server left `closed`: no notice on the next prompt |
| O5 | What is logged for a recycle | "One Info record per server (Recommended)" | Decided: one Info record per server the command recycled, "mcp: server reconnected", with the server's name, its transport kind (`stdio` or `http`, never the command line, arguments or URL), its state before and after (the outcome), `FirstLine` of its error when it did not connect, and the duration from its close to its end state. Never an env, header or argument value, never the stderr tail (S33). A disabled or unknown server, which is not recycled, has no record. A cancelled one has its record, outcome `failed`, "reconnect cancelled" | `TestMCPReconnectLog`: a captured handler holds one Info record per recycled server with those attributes, and none for a disabled one; `TestMCPReconnectNoSecrets` (S33) asserts the token is in no record | (a) one record for the whole command; (b) the record carries `Status.Transport`, the command line with its token argument |
| O6 | A running minion's own once-only notices | "Live minions' too" | Decided: after a recycle, the root's once-only marks for each recycled server are cleared, and so are those of every minion live on the root's manager, at both depths (`liveSession.minions`, under `Agent.mu`, `acpserver/agent.go:466-474`; filled at `:1261`). How the clear reaches a running minion without sharing mutable state is S49; what a minion mid-turn sees is S50; when a running minion is told is O9 | `TestMCPReconnectClearsMinionMarks` (S49) | only the root's marks cleared: the minion logs nothing on its next read |

#### Rows for `/mcp status`, added 2026-12-25 (O1)

Grounded at `008e5f5`. `Manager.Statuses` (`mcpclient/manager.go:136-168`) gives each server's name, enabled flag,
exposure (always `direct` until F8, `:136-137`), `Transport` (the URL, or the command joined with its arguments,
`mcpclient/config.go:61-66`), state, the tool names its server gives, and the error text, which carries the stderr
tail for a failed stdio server (`mcpclient/conn.go:108-114`). `conn` holds no connect time, and there is no
"reconnecting" state (`:25-32`). `gobble mcp list` prints the same statuses outside a session (`internal/cli/mcp.go:274-302`).

| ID | Input or state | Resolution | Verification | Plant |
|---|---|---|---|---|
| S40 | `/mcp status`, the session has servers | Decided: one block per server in load order, file entries, ACP replacements and ACP additions alike (S34): `name: state`, in `gobble mcp list`'s words (`connected, N tools`, one `tool` for one; `needs sign-in`; else the state's own word, `internal/cli/mcp.go:280-290`); the transport kind, `stdio` or `http`; the tools line with the server's own names, as `gobble mcp list` prints it (`:291-293`), unfiltered by `--exclude-tools`, since the status is the server's; for `failed` and `needs-auth`, `FirstLine` of the error. Exposure is not shown. *(2026-12-25, O8: and S51's "connected since" and "last reconnect" lines.)* The heading is a personality key; the data lines are fixed English, as `/context`'s are (`acpserver/commands.go:311-347`). One reply path, agent message text, for line mode and ACP clients alike (S29) | `TestMCPStatusAll` (ACP updates, with an ACP session server among the file's); `TestMCPReconnectLineAccepts` leg `status` | the servers listed in reverse order |
| S41 | Each state: connecting, connected, needs-auth, failed, disabled, closed | Decided (code): each is shown by its word and none is hidden. The 401 mark has no field of its own: it is the needs-auth state (`conn.failure`, `mcpclient/conn.go:104-107`), shown `needs sign-in`, and a recycle starts it clear (O3). There is no reconnecting state; a status never sees a recycle's window (S48). `closed` is printed as `closed` where met | `TestMCPStatusStates`: fixtures for connecting (an initialize held open), connected, needs-auth (HTTP 401, no Authorization header), failed (a stdio server that exits) and disabled; `closed` in the formatter's unit leg | `connecting` and `closed` omitted from the reply |
| S42 | `/mcp status <name>` for a loaded server | Decided: that server's block only. The name is the rest of the line, trimmed, matched exactly, as S2. A disabled server shows `disabled` | `TestMCPStatusOne` | the name ignored: every server printed |
| S43 | `/mcp status` with an unknown name, an `mcp__` tool name or a name with a space; or more than one name | Decided: an unknown name is S6's unknown-server text, naming the name given (S23); more than one name is usage (S8). Nothing else is printed | `TestMCPStatusUnknown`; `TestMCPReconnectUsage` leg `status_two_names` | an unknown name prints every server |
| S44 | No servers: MCP off, no manager (`startMCP` returns nil with no servers and no notes, `acpserver/mcp.go:137-139`), or a manager with no servers and config errors only | Decided: S9's no-servers text; then each config error as `gobble mcp list` prints it, "config error: …" (`internal/cli/mcp.go:298-300`), from the session's notes (`acpserver/mcp.go:89-91`), which the first prompt has already shown as notices (`:171-172`) | `TestMCPStatusNone` legs `off`, `no_config`, `config_errors_only` | a nil `liveMCP` dereferenced: the leg panics |
| S45 | Secrets in the status reply | Decided (S33): never an env or header value; never `Status.Transport`, since it joins the command's arguments and a URL can carry a token in its query; never the stderr tail (O7 holds whether the named form shows more) *(2026-12-25: O7 ruled "First line only (Recommended)": neither form shows more)*. A missing `$NAME` is named in the error, not valued (`mcpclient/value.go:21-33`) | `TestMCPStatusNoSecrets`: a stdio server with a token in an argument and in env, an HTTP server with it in a header and in the URL's query, failing with it on stderr; the token is nowhere in the reply | the reply prints `Status.Transport` |
| S46 | What `/mcp status` changes | Decided: nothing. It does not call `Manager.Wait` (a connecting server is shown connecting), connects and closes nothing, sets and clears no once-only mark (the next prompt still reports a failed server once), asks no permission (S31), and writes no log record (O5 is the reconnect's) | `TestMCPStatusReadOnly`: a held connecting fixture answers at once; after a status, the next prompt still carries the failed server's notice; no `session/request_permission`; no record | (a) status calls `Manager.Wait`: the held fixture blocks the reply; (b) status marks the server reported: the next prompt has no notice |
| S47 | A minion and `/mcp status` | Decided (code): a minion cannot send it, as S28. A minion's servers are its root's manager's (`acpserver/mcp.go:56-63`), so the root's status is what its minions use | `TestMCPReconnectNotFromMinion` leg `status` | S28's: `parsePrompt` parses a minion's text |
| S48 | `/mcp status` while a reconnect is in flight | Decided (code): not possible on one session: `claimTurn` refuses a second prompt (`acpserver/agent.go:1741-1744`, S27), a minion cannot send a command (S28), and each root has its own manager (`acpserver/mcp.go:136-145`). A reconnect returns only once every selected server is in its end state (O2, O4), so a later status never sees a reconnect's `closed` or `connecting`. `Statuses` reads each `conn` under `conn.mu` (`mcpclient/conn.go:271-275`), so a background minion's read during a recycle is race-clean (S26) and reports neither state (`acpserver/mcp.go:180-193`) | `TestMCPStatusAfterReconnect`: a status after a cancelled reconnect shows `failed`, "reconnect cancelled"; a `Statuses` loop against `Reconnect` under `-race -count=50` | `Reconnect` returns before its opens end: the status shows `connecting` |

#### Rows for O6, added 2026-12-25

Grounded at `008e5f5`. Each `liveMCP` has its own `reported` map, written without a lock by its session's own turn:
`mcpTools` at a prompt's start (`acpserver/agent.go:1369-1370`, `:1539`) and, for a parent, a child's spawn
(`minionTools`, `acpserver/minionsession.go:164-165`). 0076-MADR R353 (Q97, "No shared mutable state; safe when P6
runs minions in the background") made that map per-session and unlocked on purpose. A minion run is one turn
(`acpserver/miniontask.go:335-400`), its tools are fixed at that turn's start, and a minion is offered no notices
(`acpserver/minionconn.go:28-30`, 0089-MADR BR15), so `queueNotice` drops a minion's notice (`acpserver/notice.go:33`)
and what a minion is told is its "mcp: server needs attention" Warn record.

| ID | Input or state | Resolution | Verification | Plant |
|---|---|---|---|---|
| S49 | How the clear reaches every live minion's marks, and its locking | Decided (R353, the owner's O6): the root never writes another session's map. Each `conn` keeps a generation, under `conn.mu`, raised once by each recycle of that server before its close. `liveMCP.reported` keeps, per key, the generation it was reported at; a mark counts only while it equals its server's current generation. Failure keys are server names; a schema key's server is `SchemaNote.Server`. So every `liveMCP` over the manager, the root's and each live minion's at either depth, and one that opens during the recycle, sees its marks for that server cleared at its own next read, on its own goroutine, with no walk of `liveSession.minions` and no lock nested in `Agent.mu` | `TestMCPReconnectClearsMinionMarks` (`-race -count=50`): a root and a live background minion have each reported server X failed; X is recycled and fails again; the root's next prompt reports X once; the minion's next read (its depth-2 spawn's tool listing) logs X once, and a second read logs nothing | (a) the generation compared in the root's `liveMCP` only: the minion logs nothing; (b) the root walks its minions and clears their maps: the race detector fails the leg |
| S50 | A minion mid-turn when its server is recycled | Decided (code): its turn keeps its tool set; each MCP tool in it is bound to its `conn` (`mcpclient/manager.go:89-93`) and reads `conn.session()` at call time (`mcpclient/tool.go:119-122`), so a call after the recycle uses the new session (S3), a call in the window is S24's error, and a call in flight fails (S11). Its marks are not touched while it runs (S49) | `TestMCPReconnectClearsMinionMarks` leg `mid_turn`: a minion's second call, after the recycle, reaches the new session | the tool bound to the old session: the call fails |

#### Open rows as asked, 2026-12-25 (second set)

~~Each needs the owner's ruling.~~ The recommended option is first. *(2026-12-25: each was ruled the same day; the
table stays as the question was put. The rulings are the section after it.)*

| ID | Case | Options (recommended first, with cost) |
|---|---|---|
| O7 | `/mcp status` and the stderr tail. A failed stdio server's error carries up to 2000 characters of its stderr (`mcpclient/conn.go:36`, `:108-114`); S33 and S45 show only `FirstLine` | **A.** `FirstLine` only, in both forms, as the reconnect reply. Cost: a failing stdio server's stderr is not visible in the session; `gobble mcp list` shows it, on a fresh connection outside the session. **B.** The named form, `/mcp status <name>`, shows the error's full text with the stderr tail; the all-form shows `FirstLine`. Cost: a server that writes a token to stderr shows it in the reply, a carve-out from S33; one more test leg. **C.** Both forms show the full text. Cost: the same leak in every status, and long replies. |
| O8 | `/mcp status` and how long a server has been connected. `conn` records no connect time (`mcpclient/conn.go:61-78`) | **A.** No uptime: the reply holds only what `Statuses` holds. Cost: none; a user cannot tell how long ago a server connected. **B.** A connected-since time on `conn`, set where `connect` sets `connected` (`:100`) and cleared by a recycle, shown as a duration. Cost: one field under `mu`, a clock seam for the test, one format. **C.** B, plus each server's last reconnect time and outcome. Cost: more state on `conn`, which O5's log record already holds. |
| O9 | When a running minion is told the new state. Its marks clear at its next read (S49), but a minion run is one turn and reads the manager again only when it spawns a depth-2 child (`acpserver/minionsession.go:165`), so a running minion that spawns none writes no record before its run ends | **A.** At its next read only, as S49 builds: a depth-2 spawn's tool listing, or the turn of a minion that opens later. Cost: no new code; a running minion that spawns no child is never told, and the root's reply has already named every outcome. **B.** The reconnect writes, for each live minion of the root (a walk of `liveSession.minions` under `Agent.mu`), the Warn record for each recycled server left failed or needs-auth, with the minion's id. Cost: the record and the minion's own mark must agree, or its next read writes it again: a mark written by the root, the shared mutable state R353 ruled out, or a lock on `liveMCP`; N minions times M servers records. **C.** A running turn reads the manager again at each model step. Cost: the tools sent to the provider change inside a turn, a change to the agent loop outside this record. |

#### Owner's rulings on O7 to O9, 2026-12-25

The answer labels are the owner's, verbatim. O8 is not the recommended option. No row of this record is open.

| ID | Case | Ruling | Outcome | Verification | Plant |
|---|---|---|---|---|---|
| O7 | `/mcp status` and the stderr tail | "First line only (Recommended)" | Decided: both forms show only `FirstLine` of a server's error (`mcpclient/manager.go:170-175`), never the stderr tail that a failed stdio server's error carries (`mcpclient/conn.go:108-114`). S45 holds with no carve-out | `TestMCPStatusNoSecrets` leg `stderr`: a stdio server writes a token on its second stderr line and exits; the named and the all-form replies hold the error's first line and not the token | the named form prints the error's full text |
| O8 | `/mcp status` and how long a server has been connected | "Connected-since + last reconnect" | Decided: row S51 | `TestMCPStatusTimes` (S51) | S51's |
| O9 | When a running minion is told the new state | "At its next read only (Recommended)" | Decided: as S49 builds it. A running minion's marks for a recycled server count as cleared at its next read of server state, `mcpTools` on its own goroutine: a depth-2 spawn's tool listing (`acpserver/minionsession.go:165`), or the turn of a minion that opens later. There is no new notice path and no record written for it by the root; a running minion that spawns no child is not told before its run ends, and the root's reply has named every outcome | `TestMCPReconnectClearsMinionMarks` leg `next_read_only`: after the recycle, until the minion's next read, no record names the minion and its `reported` map is unchanged; at that read, one record | the root writes the minion's record at the recycle: the leg sees a record before the read |

| ID | Input or state | Resolution | Verification | Plant |
|---|---|---|---|---|
| S51 | O8: when a server connected, and its last reconnect | Decided (the owner's O8): two times, each on `conn`, which is the manager's per-server state (`Manager.conns`, one per server, `mcpclient/manager.go:14-15`, `:30-32`); `conn` holds no time today (`mcpclient/conn.go:61-78`). **Connected since**: set under `mu` where `connect` sets `connected` (`:100`), cleared where a recycle closes the connection and where the state becomes anything else; it survives a server that died after connecting (S37), as the state does. **Last reconnect**: the time a recycle of that server reached its end state, and that state with `FirstLine` of its error, set under `mu` by `Manager.Reconnect`; a cancelled one is `failed`, "reconnect cancelled" (O4). Both come from a clock seam, `Options.Now` (nil is `time.Now`), as `Getenv` is a seam (`:47-49`); no test reads the wall clock. `/mcp status` shows, for a connected server, "connected since TIME (DURATION)", the duration whole seconds from that time to the seam's now; for every enabled server, "last reconnect: TIME, STATE" with the first line of its error when not connected, or "last reconnect: never" for one never recycled in this session; nothing of either for a disabled server. TIME is the local time, `15:04:05`, with the date before it when it is not today. `Status` gains both as fields tagged `json:"-"`, as `Exposed` is (`mcpclient/manager.go:146-148`), so `gobble mcp list --json` is unchanged; `gobble mcp list`'s text does not print them | `TestMCPStatusTimes`: a fake clock in `Options.Now`; a server connected at T0 and read at T0+65 s shows "connected since" T0 and "(1m5s)"; "last reconnect: never" before any recycle; after a recycle at T1 that connects, the connected-since time is T1 and "last reconnect: T1, connected"; after one that fails, no connected-since line and "last reconnect: T2, failed: FIRSTLINE"; a disabled server shows neither. `TestMCPListJSONUnchanged` (in `internal/cli/mcp_test.go`, beside `TestMCPList`'s `--json` leg at `:76-80`): each server object of `gobble mcp list --json` has exactly today's keys, `name`, `enabled`, `exposure`, `transport`, `state`, `tools` and, when set, `error` (`mcpclient/manager.go:138-145`) | (a) connected-since not reset by a recycle: the leg sees T0 after T1; (b) the times read from `time.Now`: the fake clock's values are absent; (c) the fields given JSON names: the key set differs |

### Confirmation

The paired plan, ~~written after this record is accepted,~~ maps each decided
row to a test named above. [`docs/guides/mcp-servers.md`](../guides/mcp-servers.md)
gains the command and says it does not reread the file. The sentence in
[`mcpclient/doc.go`](../../mcpclient/doc.go) that parks reconnects in
0005-PLAN F8 is narrowed to OAuth, exposure and `list_changed`. 0005-PLAN
is not rewritten by this proposal.

*(2026-12-25: "written after this record is accepted" struck, because the PLAN was drafted the same day and stays
`proposed`. "0005-PLAN is not rewritten" holds either way: under O1's option A it gains a dated note, and none of
its text is rewritten.)*

*(2026-12-25, O1 ruled option C, not A: 0005 gains the dated notes all the same, naming this record as the one that
builds both `/mcp status` and `/mcp reconnect`; they were written in this records pass. The guide gains `/mcp status`
too.)*

### Evidence, 2026-12-25

The record's assertions, read at `main` `008e5f5` (gobble-cli), go-sdk v1.8.0 in the module cache, and go-mcp-lib's
working tree. "Proved" means the cited lines say it. No live server was started.

| # | Assertion | Evidence | Verdict |
|---|---|---|---|
| E1 | `command.Parse` takes one name token; a name cannot hold a space | `command/command.go:17`, `:25-40` | proved |
| E2 | No `mcp` slash command today | `acpserver/commands.go:30-49`, `:111-134` | proved |
| E3 | `gobble mcp add\|list\|remove` edit the file; `list` connects outside a session | `internal/cli/mcp.go:40`, `:197`, `:226-237` | proved |
| E4 | Session servers: the file's in order, a same-named ACP server replaces in place, then the others; SSE and ACP transports refused | `acpserver/mcp.go:78-132` | proved |
| E5 | `Start` connects each enabled server on its own goroutine; disabled ones are listed and never connected; connections ignore the start context's cancel | `mcpclient/manager.go:27-43` | proved |
| E6 | `open` builds one transport, connects, lists tools; HTTP has URL, headers and User-Agent | `mcpclient/conn.go:129-156`, `:173-186`, `:309-322` | proved |
| E7 | Stdio is a process group or Job object, `IOTransport`, stopped stdin first, then the tree | `mcpclient/proc.go:25-72`, `:99-116`; 0087-MADR R11, R13 | proved |
| E8 | `close` sets closed, cancels, waits for `connect`, closes the session; `connect` closes `done` once | `mcpclient/conn.go:85-101`, `:277-297` | proved; a disabled conn is the exception (note above) |
| E9 | A call reads the session under the lock; nil is an error result; the 0087 guard stops a deaf stdio server | `mcpclient/tool.go:119-128`; `mcpclient/conn.go:264-269`; `mcpclient/proc.go:133-152` | proved |
| E10 | No reconnect method; `doc.go` parks reconnects in F8 | `mcpclient/doc.go:10-11`; no other reconnect path in `mcpclient` | proved |
| E11 | "None of those three is this command" | `0005-PLAN-v1-feature-scope.md:297`, `:302`; `0005-MADR-v1-feature-scope.md:189`, `:191`, `:321` | **wrong**: struck above |
| E12 | A minion shares the root's manager and never closes it; a prompt to a minion id is refused | `acpserver/mcp.go:56-65`, `:247-254`; `acpserver/agent.go:1428-1431`; `acpserver/peer.go:119` | proved |
| E13 | A minion can be in `tools/call` on the shared manager while the root runs a command | 0089-MADR B27 (`TestMinionMCPStop_0089/shared_server_stopped`); one turn per session, `acpserver/agent.go:1741-1744` | proved |
| E14 | Tool names sticky through `owners`; next turn reads `Tools` again | `mcpclient/manager.go:18-21`, `:71-100`; `acpserver/agent.go:1369-1370`; `acpserver/mcp.go:195` | proved |
| E15 | Failure notices once per server name | `acpserver/mcp.go:176-186` | proved; schema notices are keyed by tool name (note above) |
| E16 | go-sdk v1.8.0, no go-mcp-lib; archtest confines the SDK | `go.mod:21`; `internal/archtest/check.go:255`, `:293` | proved |
| E17 | A new module needs a MADR here that names it | `AGENTS.md:26-30` | proved |
| E18 | go-mcp-lib: single-use `Claim`; no `Reconnect` | go-mcp-lib `internal/transporthandle/handle.go:68-69`; `mcp/client.go:202-205` | proved; `Claim` is in `internal/transporthandle`, not `mcp/client.go` as "More Information" says |
| E19 | go-mcp-lib `transport.Command` never restarts a child, signals only the direct child | go-mcp-lib `transport/transport.go:107-119` | proved |
| E20 | go-mcp-lib: a failed `Connect` closes the claimed transport | go-mcp-lib `mcp/client.go:235-240` | proved |
| E21 | go-mcp-lib 0016's quote and reasons; GC02 and GC05 out of scope | go-mcp-lib `0016-MADR-adopt-go-mcp-lib-in-first-fleet-consumers.md:47`, `:179`, `:182` | proved |
| E22 | SDK GET retry, `MaxRetries` default 5; gobble sets none | `mcp/streamable.go:1969-1971`, `:2052-2056`; `mcpclient/conn.go:185` | proved; also resumes call streams (note above) |
| E23 | The SDK retry does not run once the session has failed, and does not re-initialize | `mcp/streamable.go:2545-2559` | proved |
| E24 | Recycle bounded by the server's timeout | `mcpclient/conn.go:130`; `mcpclient/proc.go:20-23`; `internal/proctree/seams.go:19`; `mcp/streamable.go:2023` | **wrong for the close**: struck above |
| E25 | HTTP sends no old `Mcp-Session-Id` on the new connect | `mcpclient/conn.go:185` builds a new transport each open | proved; the close sends one DELETE with it (S12 note) |
| E26 | The draft PLAN's `python3 scripts/go_precheck.py` | no such file; the pre-add check is `make pre-add-check` over `scripts/go-precheck.sh` (`AGENTS.md:133-140`) | **wrong**: struck in the PLAN |
| E27 | "Usage or not-found text" for an unknown name | the PLAN's P3 step 4 keys | **ambiguous**: narrowed in S6 |
| E28 | "The paired plan, written after this record is accepted" | the PLAN exists, dated 2026-12-25, `proposed` | **wrong in tense**: struck in Confirmation |

## Consequences

* Good, because both offered transports recycle through the connection
  gobble already owns, including the 0087 process-tree stop.
* Good, because gobble does not take a library it has already declined,
  and `go-mcp-lib` does not grow an API whose only caller would be a
  non-consumer.
* Neutral, because HTTP session state on the server is dropped. That is
  what close-then-connect means. The SDK's GET retry remains for drops
  inside one session.
* Bad, because a minion blocked in `tools/call` on a recycled server sees
  a failed call, with no replay.
* Bad, because a server added to `mcp.json` after the session started is
  invisible to this command until the next session.
* Bad, because a user prompt template named `mcp` stops working once the built-in exists (S35). *(2026-12-25)*
* Neutral, because a changed tool list changes the request the provider sees at the next turn, so a prompt cache
  keyed on the tool list does not carry across the recycle. Not measured. *(2026-12-25)*
* Good, because `/mcp status` shows the session's own servers, which `gobble mcp list` cannot, since it connects
  afresh outside the session (O1). *(2026-12-25)*
* Bad, because each `liveMCP` mark now carries a generation, and a running minion that spawns no child is not told
  before its run ends unless O9 rules otherwise (S49). *(2026-12-25)* *(2026-12-25, later: O9 ruled "At its next read
  only (Recommended)", so this stands.)*
* Neutral, because `conn` gains two times and `mcpclient.Options` a clock seam for `/mcp status` (O8, S51), which
  `gobble mcp list` neither prints nor puts in its JSON. *(2026-12-25)*

## Pros and Cons of the Options

### Build the command and the recycle in gobble's `mcpclient` and `acpserver`, and add no reconnect API to go-mcp-lib

* Good, because `conn`, the process tree, headers, roots, tool names and
  the slash vocabulary are already in this repository.
* Good, because a new connect is a new transport either way. The library
  would only hide a constructor gobble would still have to configure.
* Neutral, because gobble keeps its go-sdk import, which the architecture
  test already allows in `mcpclient`.
* Bad, because a second client, if one is ever adopted, would reimplement
  this recycle. That adoption was declined on 2026-11-29.

### Add a reconnect method to go-mcp-lib and call it from gobble

* Good, because Connect and Close would sit next to each other in the
  library.
* Bad, because the method cannot see gobble's process group, Job object,
  header resolver, roots or tool-name map. It would be Close plus a new
  handle, which `transport.Command` already documents as the caller's job.
* Bad, because calling it requires the dependency this repository's owner
  removed. go-mcp-lib `0016-MADR-adopt-go-mcp-lib-in-first-fleet-consumers.md`
  records that removal.

### Move gobble's MCP client onto go-mcp-lib, and build the command on that client

* Good, because one client stack would own initialize, era probe and close.
* Bad, because it reverses an owner decision for a command that does not
  need a new protocol stack.
* Bad, because `transport.Command` does not stop descendant processes the
  way 0087 requires. Adopting it would weaken stdio cleanup, or gobble
  would keep its own stdio transport anyway.
* Bad, because custom headers, User-Agent and 401 classification were
  recorded as out of scope for the library's v0.x client (that same
  record's GC02 and GC05).

### Treat the SDK's HTTP GET retry as enough, and add a slash command only for stdio

* Good, because the GET stream already retries inside one HTTP session.
* Bad, because a dead HTTP server, a failed initialize, and a session the
  SDK has already failed are not repaired by that retry.
* Bad, because the request is one command for every configured server,
  not a stdio-only escape hatch.

## More Information

Read on 2026-12-25, no live MCP server started. gobble at `mcpclient` and
`acpserver` as cited. go-sdk v1.8.0 `mcp/streamable.go` on the standalone
GET reconnect. go-mcp-lib `transport/transport.go` on `Command` never
restarting a child, and `mcp/client.go` on single-use `Claim` and `Close`.
The non-adoption quote is in go-mcp-lib
`0016-MADR-adopt-go-mcp-lib-in-first-fleet-consumers.md`, not restated as
a new measurement.

*(2026-12-25: `Claim` is defined in go-mcp-lib `internal/transporthandle/handle.go:68-69` and called from
`mcp/client.go:202`. The line-level evidence is the table "Evidence, 2026-12-25".)*

## Owner ruling

On 2026-12-25 the owner ruled every review question as option A, the
recommendation already recorded above. No row was reversed.

* Build the command and the recycle in gobble. `go-mcp-lib` is unchanged.
* Close immediately. An in-flight call fails and is not replayed, including
  a minion call on the root's shared manager.
* Do not reread `mcp.json`. Recycle the set loaded at session start.
* All means every enabled server in that set, in any state. A disabled
  server stays disabled.
* `/mcp` without `reconnect`, or with another first word, prints usage and
  connects nothing.
* A failure during an all-reconnect continues. No rollback.
* HTTP is a new `ClientSession`. The old `Mcp-Session-Id` is not sent.

*(2026-12-25, grounding review: the rulings above stand. Rows O1 to O6 are new questions, not re-asked ones.)*

*(2026-12-25, later: the owner ruled O1 to O6, recorded as rows in "Owner's rulings on O1 to O6, 2026-12-25". O1's
"Build /mcp status too" amends the usage bullet above: `/mcp status` is a second argument form, and `/mcp` alone or
with a first word other than `status` or `reconnect` prints usage. O7 to O9 are open.)* *(2026-12-25, later: O7 to O9
are ruled and recorded as rows; no row is open, and this record is `accepted`.)*

The paired plan is
[0093-PLAN-mcp-reconnect-slash-command.md](0093-PLAN-mcp-reconnect-slash-command.md).
It is proposed until the owner approves execution.
