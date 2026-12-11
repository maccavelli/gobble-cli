---
status: proposed
date: 2026-12-10
decision-makers: repository owner
consulted: "gobble-cli at `cb50112` (`main`), read-only, its code cited there; 0076 Amendment 41 as committed at `e1512bf` (pass 1 read it uncommitted in the tree); the coordinator's report `0004-REPORT-tool-process-management-across-agent-harnesses.md` (coordinator repository) and its three research files; the 0076 Amendment 41 pass 2 open rows and their missing-case review; this record's pass 1 missing-case review; codex `88eff82bd7`, grok-build `2bdd1d6a63`, opencode `b79bab9157`, Kilo `6d09546fb0`, goose `c546eaa1cd`, qwen-code `36fc21f5d8`, pi `356d346e48`, read at those commits and never built or run; go1.27.4, `golang.org/x/sys` `v0.49.0`, the MCP go-sdk `v1.8.0`, acp-go-sdk2 `v1.38.0` and go-selfupdate-lib `v1.26.3` as `go.mod` requires them; magic-cli-remote `19b91e6f`; throwaway probes run on 2026-12-10, outside the repository, on the Mac host, on WSL2 Ubuntu 24.04 on the Windows laptop (a real Linux kernel, which `run-on-host --need linux` chose for the supervisor's cost and the zombie group) and on the native Linux host (the facts probe) (More Information)"
informed: "the coordinator (0076 Amendment 41 hands its tool-process rows here)"
---
<!-- markdownlint-disable MD013 MD024 MD033 MD036 MD060 -->

# Identify and clean up stuck and orphaned tool runs with one run registry, a ladder that ends every tree, supervisors where the kernel has no death signal, and a start-up sweep

Associated PLAN: none yet. The owner asked for the MADR only; the PLAN is written after the owner rules the open cases below and
accepts this record.

*(2026-12-10: drafted on the owner's rulings, quoted exactly. On 0076 Amendment 41's withdrawn cap: "Option 1, with enhancements. We
need to account for stuck or orphaned tool runs and ensure they are identified and cleaned up." On the research: "Give some research
into how other harnesses manage hung, stuck or orphaned tools run by minions. Process management is key here." On this record: "Draft
the report. Also analyze the best parts of each harness solution, and determine the best most idiomatic and robust, hardened, and
extensible solutions for this and draft the madr". On the split: "Split: minions in A41 (Recommended)": the minion lifecycle stays in
0076 Amendment 41, and every tool-process row, 0076's Q213 to Q218 and the rest of the review, moves here. Status `proposed`: the
chosen option is the recommendation, and twenty cases are open for the owner.)*

*(2026-12-10, record pass 2, after the missing-case review of pass 1, which found six blockers. What changed:*

* *The precedent is corrected. magic-cli-remote 0246 S30 rules Linux by `Pdeathsig`, Windows by its job and macOS by a watchdog per
  child: option B's shape, not C's (F10). Pass 1 cited it for C.*
* *What C adds over B is stated exactly (Q0), and its cost is measured, not deferred: a re-exec'd supervisor built from every package
  gobble links starts in 19 ms and holds 20 MiB resident (14 MiB proportional) on Linux (WSL2 Ubuntu 24.04 on the Windows laptop, a
  real Linux kernel), 44 ms and 23 MiB on macOS (More Information, "Probes"). (Record pass 3: resident and proportional sizes are not
  a per-tree cost; private memory replaces them, and Q0's list was not exact. See "Record pass 3".)*
* *The recommendation changes from C to B. The choice between them is the first open case, Q0, numbered so that pass 1's Q1 to Q20
  keep their numbers.*
* *Blocker 1: R16 rested on a false Go fact. `signal.Reset` keeps the runtime's handler, and a raised SIGQUIT, SIGABRT or SIGSEGV dumps
  a Go stack and exits 2. The exit status now travels on a report pipe (R57), and R16's test lists those signals.*
* *Blocker 2: the gobble-to-supervisor protocol is designed and decided (R57), and the supervisor's own streams are kept off the
  tool's.*
* *Blocker 3: gobble bounds its supervisor (R58).*
* *Blocker 4: the host binary's mode is an open case (Q21).*
* *Blocker 5: the precedent, as above.*
* *Blocker 6: no test is decided by a wall-clock deadline. Tests assert order and observed exits, timers run on a fake clock, and
  `go test`'s own timeout is the only bound (Confirmation).*
* *The review's missing cases: M1 decided (R57); M2 decided (R58); M3 open (Q21); M4 open (Q22); M5 decided (R61); M6 decided (R62);
  M7 decided for the case that needs it (R63); M8 folded into Q11; M9 decided (R64).*
* *Facts corrected: R39 on darwin (Go issue 13987); the pid-reuse windows of Q10, Q13 and Q14; Q4's liveness test, which a zombie
  leader defeats (R67); Q2's "overrides"; Q11 option 3, which R29 and R30 ruled out; R29's, R30's, R13's, R54's and R52's missing
  bound, carrier or test; the subreaper, now only under Q5 option 2; Q13's proven-gone against unprovable; R46's ordering; Q7 on
  Windows.*
* *Probes run and recorded: macOS returns no other process's environment, through `kern.procargs2` or `ps eww`, so no macOS token
  proof exists. `kern.proc.pgrp` lists a group on darwin. A NOTE_EXIT attach on a reaped pid returns `EV_ERROR` with `ESRCH`. On
  macOS a group holding only its zombie leader refuses a signal with `EPERM`. Closing a pipe's write end wakes a blocked write on
  Linux and macOS.*
* *Smaller issues applied: the supervisor's inherited descriptors are close-on-exec (R65); the kqueue ESRCH (R66); the supervisor is
  excluded from the escaper scan (Q5); `killall -9 gobble` is in the residue list (Q13, R61); Q9's hard link; the ledger's format and
  lazy directory (Q13, Q22); R28 cites 0076's R464; R16's test signals.*
* *Q12 option 1's wait covers R58's bound: `killGrace` plus `waitDelay`. R51, a count cap, is out of scope rather than decided. Every
  decided row now names a test and a plant; the as-built tests that decide by elapsed time are replaced in the rows and listed as a
  follow-up.*
* *68 rows: 36 decided, 6 out of scope, 26 open; 23 cases open, Q0 to Q22. Pass 1 had 56 rows: 28 decided, 5 out of scope, 23 open;
  20 cases open.)*

*(2026-12-10, record pass 3, after pass 2's delta confirmation, which found one blocker, Q0's costs and its "exactly", and a list of
smaller corrections. A third pass is a failure of the record; it was reported to the owner, who ruled: "Fix Q0, fold cases, then ask
(Recommended)". What changed:*

* *Private memory re-measured (Probes, "Private memory, record pass 3"): Linux `Private_Clean` plus `Private_Dirty` from
  `smaps_rollup`, macOS `phys_footprint` from `footprint <pid>`, for the minimal and the gobble-sized builds. The gobble-sized
  supervisor holds 8.3 MiB private on Linux (pass 2 counted 20 MiB resident, 14 MiB proportional) and 13 MiB on macOS (pass 2: 23 MiB
  resident). The Linux runs were on WSL2 Ubuntu 24.04, which `run-on-host --need linux` chose over the busy native host. Every cost
  that used resident or proportional size is corrected: the Decision Outcome, Q0, the Consequences, the pros and cons of A to D.*
* *Q0 rewritten: private memory; what C adds now lists the leader whose set-user-ID or file-capability exec clears `Pdeathsig` and
  B's parked OS thread per live Linux tree, and C's subreaper; A's cost corrected (a live macOS leader is proven at the next start,
  only a leaderless group is report-only) with what A removes, stated row by row. The recommendation, re-decided on the corrected
  numbers, stays B, with its basis in Q0.*
* *R32, R33 and R35 name the cleared leader and the parked thread; Q13's residue and proof name the cleared leader, proven by its
  start time.*
* *kqueue re-probed with a confirmed zombie (`ps` stat `Z`, `p_stat` 5): the attach returns `EV_ERROR` with `ESRCH`, five of five, as
  a reaped pid does. Pass 2's fact is withdrawn; R66 now reads `ESRCH` on an own, unreaped child as its exit, silently, and the end
  takes the path of any exit.*
* *Cases folded: Q16 is decided as R44 (the kernel drops `internal/filelock`'s lock at any death, and Q22's options 1 and 2 lock
  before renaming); Q17 and Q18 are merged into Q17, a ledger failure, whose three options each name the failure; Q18's preamble,
  when an entry is written, is decided as R46; Q5's option 2, the subreaper, is folded into Q0's option C (R63), and Q5's new option 2
  is a Linux token scan that reports and does not kill, so all three Q5 options work under B.*
* *Small fixes: the tool's argv, environment and working directory reach the supervisor as R57 now says; the supervisor closes its
  copies of the tool's streams once the tool starts (R65); R1's ledger clause is conditional on Q13; R61's `killall` claim rests on
  Q9 option 1's link being named `gobble`, which Q9 now says, with a `p_comm` test and plant; R69 added: the supervisor strips the
  dispatch sentinel, with its test and plant; R53's MCP timeout test has its own plant, PL53b; the "`apidiff` reports" claims are
  dropped (a no-op below v1.0.0, `Makefile:320-326`; latest tag `v0.12.0`); Q21 option 1 names its package, `tool/supervise`, beta;
  the WSL2 wording in the front matter and pass 2's note; Q13's format version means only "does not parse", never a migration.*
* *Consistency re-checked: the recommended options against each other and against every decided row, those changed here included.*
* *69 rows: 39 decided, 6 out of scope, 24 open; 21 cases open, Q0 to Q22 less Q16 and Q18. Not done: the README row's summary still
  quotes pass 2's resident figures, since this pass edits that row only if the title changes, and the title does not.)*

## Context and Problem Statement

A tool call can start processes: a local shell command and the tree it starts, a stdio MCP server and its children. A client terminal
runs a command in the ACP client's own process. Any tool call can also block inside its own `Run`. The owner's ruling asks that a tool
run that is stuck, or a process that is orphaned, be identified and cleaned up, for every session gobble runs, minions included.

Terms, as 0076 Amendment 41 defines them
([0076-MADR](0076-MADR-minion-sub-agents-on-any-model-over-in-process-acp.md), Amendment 41, its opening paragraphs), refined here
where marked:

* A **tool run** is one execution a tool call starts: a local shell command and its process tree, a stdio MCP server, a client
  terminal, or later a background job.
* A **stuck tool run** is a tool call whose `Run` has not returned after its turn was cancelled *and its kind's own stop bound has
  passed* (refined by R64: a call still inside its own bound is stopping, not stuck).
* An **orphan** is a process a tool started that outlives the call that started it, or the gobble process.
* A **ladder** is SIGTERM, a grace, then SIGKILL. A **group sweep** is a signal to a whole process group after its leader has exited.
* The **ladder runner** of a Unix tree is the process that is the tool leader's parent and runs its ladder: gobble itself where no
  supervisor runs, the supervisor where one does (Q0 rules where).

Code is cited at `cb50112`. Upstream harness code is cited `path:line@commit`, at the commits in the front matter, as the coordinator's
report verified them; the Go standard library at go1.27.4's `src/`; `x/sys` at `v0.49.0`; other modules at their `go.mod` versions.

### The failure modes, with their evidence

* **F1. Members outlive their leader.** A local command runs in its own process group: `Setpgid` only
  (`internal/proctree/tree_unix.go:14-16`). At a cancel or a timeout, `stop` sends SIGTERM to the group and returns as soon as the
  leader exits, with no SIGKILL to the group then (`tool/builtin/shell.go:137-148`, the early return at `:141-143`). After every end,
  `Exited` sends SIGTERM to the group, once (`tool/builtin/shell.go:116`; `internal/proctree/tree_unix.go:32-34`). A member that
  ignores SIGTERM runs on. 0037-MADR noted this and did not take it: "`proctree`'s `Exited` sends only SIGTERM to an orphan"
  ([0037-MADR](0037-MADR-hardening-integrity-and-performance.md):390). The code's own comment states the intent the behaviour misses:
  "What the command left running ends with it: background commands are 0005-PLAN X2's" (`tool/builtin/shell.go:114-115`).
* **F2. The stop's only escalation is the leader's.** `stop` sends SIGKILL only while the leader is alive (`:144-146`). A stdio MCP
  server's stop is the same shape: stdin closed, `stdinGrace` (500 ms), SIGTERM, `closeTimeout` (2 s), SIGKILL, then `Exited`, SIGTERM
  only (`mcpclient/proc.go:19-22`, `:84-98`, `:94`). The two timings are the defaults of `Options.StopGrace` and `Options.StopTimeout`
  (`mcpclient/conn.go:52-57`, `:202`).
* **F3. A `Run` that never returns holds its turn.** The loop runs a turn's calls one after another and waits for each
  (`agent/agent.go:1150-1153`, `:1262`). A root's held turn refuses its next prompt, "a prompt is already running"
  (`acpserver/agent.go:1238-1244`), and its close leaves the tool running after `closeWait`, 5 s (`acpserver/agent.go:45-47`,
  `:1954-1963`). The kinds that can block: a SIGKILLed leader not yet reaped (`tool/builtin/shell.go:145-146`); a client terminal
  request (F4); an MCP call blocked on a write (F5); a file tool in one system call on a hung mount. A FIFO does not block a read: the
  open does not wait for a writer on Unix and the file is refused as not regular (`internal/fsx/workspace.go:47-50`;
  `internal/fsx/regular.go:80`, `:91-101`; `internal/fsx/nonblock_unix.go:10`).
* **F4. The client terminal is unbounded.** `runTerminal` makes every request after the create on `context.WithoutCancel`
  (`tool/builtin/shell.go:212`): `WaitForExit` (`:223-226`), `terminal/kill` (`:239`), the output read (`:254`) and the deferred
  `terminal/release` (`:217`). A client that never answers holds the call until the connection ends. A cancel that arrives while the
  output read of a normal exit waits is not seen at all.
* **F5. An MCP call can block writing to a server that stopped reading.** The go-sdk writes the request before it awaits the answer
  (`internal/jsonrpc2/conn.go:341@v1.8.0`). `ioConn.Write` checks the context once, takes `writeMu`, and blocks in `rwc.Write`
  (`mcp/transport.go:760-799@v1.8.0`); gobble's writer is the server's stdin, an `exec.Cmd.StdinPipe` (`mcpclient/proc.go:42`, `:64`,
  `:80`). Once the pipe is full, `CallTool` (`mcpclient/tool.go:124`) does not return at its cancel or its timeout (`:121-123`), and
  every other write on that connection waits behind it. 0076's R455, "An MCP call is never a stuck tool run", does not hold. The MCP
  resource tools make the same requests (`mcpclient/resources.go:45`, `:86`).
* **F6. No tool pid is recorded.** The only pid gobble writes is a lock holder's (`internal/filelock/lock.go:21-42`, `:104-110`).
  Nothing can find a tool's processes after gobble has gone.
* **F7. Groups survive a crash on Unix.** No parent-death signal is set (`internal/proctree/tree_unix.go:14-16`); a SIGKILLed or
  crashed gobble leaves every live group running. On Windows the kill-on-close job dies with gobble's handle
  (`internal/proctree/tree_windows.go:20-21`, `:39`), except for a grandchild started before the job was joined: the job is assigned
  after `Start`, through a process opened by pid (`:27-29`, `:48-57`), the race acp-go-sdk2 recorded as a leak "in 20 of 20 of its
  trials" before it fixed it ([0031-MADR](0031-MADR-sdk-current-releases-and-adoption.md):557-560).
* **F8. An exit inside a grace leaves trees.** A shutdown signal cancels the run's context (`internal/cli/signal.go:75-107`); every
  running command starts its own ladder. `Agent.Close` runs when `Serve` returns (`acpserver/serve.go:48`) and waits only for minion
  turns, up to `closeWait` (`acpserver/agent.go:542-566`; `acpserver/minion.go:197-228`, `s.minion != nil` at `:201`). Then `Main`
  returns and the process exits (`internal/cli/main.go:55-61`; `cmd/gobble/main.go:13-21`). A ladder still inside its 3 s grace dies
  with gobble's goroutines, and on Unix its group survives. No process-wide set of live trees exists.
* **F9. A second signal ends gobble at once.** After the first shutdown signal the channel is released, so a second gets the default
  action (`internal/cli/signal.go:70-71`, `:91`). Every tree still alive survives it on Unix.
* **F10. macOS has no parent-death signal, and the fleet's precedent is B's shape.** darwin's `SysProcAttr` has no `Pdeathsig`
  (`syscall/exec_libc2.go:15-37`). On Linux, `Pdeathsig` fires when the creating thread ends, not the process
  (`syscall/exec_linux.go:92-96`), and reaches the leader only, not the rest of its group (the report, "Exit and crash cleanup"). No
  harness of the seven solves a macOS crash live (the report, the same section). The fleet's decided answer for its own Go is
  magic-cli-remote's row S30, which rules every child of a sign-in to die with the daemon "Linux by `Pdeathsig` …, Windows by its
  kill-on-close job object …, and macOS, where `SetDeathSignal` is a no-op …, by a watchdog per child": a re-exec of the `mcremote`
  binary in a hidden helper mode, ruled by the owner against the recommended option (magic-cli-remote
  `docs/decisions/0246-MADR-take-provider-auth-types-from-the-sdk-auth-contract-in-one-cut-over.md`, row S30 and its record pass 3, B1,
  "Watchdog per child", at `19b91e6f`). That is option B's shape. The watchdog per child is macOS-only there, it is decided and not
  built, and its pass 4 keeps the child inside the watchdog's group, where this record gives the tool a group of its own (R57 says
  why). The coordinator's report recommends B on the same reading (`0004-REPORT-…`, "Alternative shapes").
* **F11. A group signal by number after the leader is reaped.** `cmd.Wait` reaps the leader (`tool/builtin/shell.go:101`), then
  `Exited` signals `-pid` (`:116`; `internal/proctree/tree_unix.go:42`). If the group emptied in between, the number may name another
  group. POSIX does not reuse a process group id while the group has members; the exposure is an emptied group.
* **F12. Nothing is visible.** The user sees tool start, run and end events (`agent/agent.go:1235-1272`) and "[stopped after N s …]"
  (`tool/builtin/shell.go:188-192`). No list of live runs, no stuck warning, no exit report and no start-up line exist.

### What exists and holds

* Each command and each stdio MCP server is its own tree: a process group on Unix, a kill-on-close job with no breakaway on Windows
  (`internal/proctree/tree_unix.go:14-16`; `internal/proctree/tree_windows.go:38-40`). 0037-MADR found both sound (its line 346).
* The ladder's grace is ruled: `killGrace`, 3 s, the owner's decision 3 of 0005-PLAN F1b (`tool/builtin/shell.go:25-27`); `waitDelay`,
  2 s, bounds a stopped command's pipes (`:28-30`); the MCP stop's timings are 0018-MADR D17's (`mcpclient/proc.go:16-22`).
* A command's status is what `shellResult` reads from `*exec.ExitError`: `ExitCode()`, so an exit code, or -1 when a signal ended the
  command (`tool/builtin/shell.go:152-160`, `:154-155`; `:194-199`).
* The go-sdk sends `notifications/cancelled` when a call's context ends, off the caller's path, bounded at 5 s
  (`mcp/transport.go:25-30@v1.8.0`), and gobble's MCP timeout is a context deadline (`mcpclient/tool.go:121-123`).
* `internal/filelock` holds an exclusive lock the kernel drops at any death of its holder: `flock` on Unix, `LockFileEx` on Windows
  (`internal/filelock/lock_unix.go:14-20`; `internal/filelock/lock_windows.go`). `TryLock` never waits: a lock another process holds
  is a `*HeldError` (`internal/filelock/lock.go:15-19`, `:25-37`). It truncates its file and writes the holder's pid into it
  (`internal/filelock/lock.go:38`, `:104-110`), so a ledger cannot be the lock file itself. Its descriptor is close-on-exec, as every
  `os.OpenFile` is (`os/file_unix.go:261`), so no tool or supervisor inherits the lock and keeps it past its holder's death.
* The state directory holds `output/`, `history`, `logs/` and the client logins (`internal/cli/agent.go:448`;
  `internal/cli/line.go:322`; `internal/cli/main.go:516`; `internal/cli/login.go:38`), made owner-only by `appdirs.EnsurePrivateDir`
  (`internal/appdirs/ensure_unix.go:24`).
* The repository already re-executes a binary in a helper mode chosen by an environment variable: a test package's `TestMain` calls
  `mcptest.ServeStdioIfAsked`, which serves and exits when `EnvServe` is set and otherwise returns at once
  (`mcpclient/mcptest/mcptest.go:267-281`; `acpserver/testmain_test.go:22`; `internal/cli/testmain_test.go:146`;
  `mcpclient/manager_test.go:23`).
* `gobble update` replaces the binary by rename (go-selfupdate-lib `selfupdate/replace_unix.go:56@v1.26.3`), so a running gobble's
  inode, and any hard link to it, survives an update.

### The tools Go and `x/sys` give, and what they do not

* Waiting without reaping: on Linux `unix.Waitid` (`x/sys/unix/zsyscall_linux.go:248`) with `WNOWAIT` (`zerrors_linux.go:4138`); on
  darwin `kqueue` with `EVFILT_PROC` and `NOTE_EXIT` (`x/sys/unix/syscall_bsd.go:389`; `zerrors_darwin_arm64.go:448`, `:1069`). A
  process waited for this way is still a zombie, so neither its pid nor the group id equal to it can be reused until it is reaped. On
  darwin an attach to a live child fires at its exit (flags `0x8031`); an attach to a child that has already exited, whether a
  zombie not yet reaped (confirmed by `ps -o stat=` showing `Z` and `p_stat` 5 before the attach) or a reaped pid, comes back at once
  as an `EV_ERROR` event whose data is `ESRCH` (flags `0x4011`) (probe, record pass 3). An attacher that has not reaped its own child
  therefore reads `ESRCH` as "already exited".
* Signals by handle: on Linux `os.Process` signals through a pidfd where the kernel has one (`os/pidfd_linux.go:5-10`, `:126-137`), so
  it cannot reach a reused pid; `unix.PidfdOpen` and `unix.PidfdSendSignal` (`x/sys/unix/zsyscall_linux.go:2123`, `:2145`) give the
  same for a process gobble did not start. On darwin `os.Process.Signal` races `Wait`: "Note that this is racy: a call to
  Process.Signal can in an extremely unlikely case send a signal to the wrong process, see issue #13987" (`os/wait_unimp.go:5-20`);
  the guard at `os/exec_unix.go:45-57` works only where `blockUntilWaitable` is implemented, which darwin's is not.
* A dead group: on Linux `kill(-pgid, 0)` succeeds while the group's only process is its unreaped zombie leader; on macOS the same
  call fails with `EPERM`; a group with a zombie leader and a live member is signalled on both, and the member gets the signal
  (probes). So "a live member remains" is read by listing the group and dropping zombies, never by `kill(-pgid, 0)`.
* Listing a group: `/proc` on Linux; on darwin `unix.SysctlKinfoProcSlice("kern.proc.pgrp", pgid)` (`x/sys/unix/syscall_darwin.go:520`)
  lists the members (probe), and `unix.SysctlKinfoProc` gives each one's start time and state (`:503`).
* Another process's environment: on Linux `/proc/<pid>/environ`. On macOS none: `x/sys` has no `KERN_PROCARGS2` constant;
  `unix.SysctlRaw("kern.procargs2", pid)` (`x/sys/unix/syscall_bsd.go:471`) resolves the name but returns the arguments without the
  environment, as does a direct `sysctl` with a 1 MiB buffer, and `ps eww` prints no environment either, for a child of the same user
  on Darwin 27.2 (probes). A macOS proof by token is therefore not available.
* A subreaper on Linux: `PR_SET_CHILD_SUBREAPER` (`x/sys/unix/zerrors_linux.go:2963`) through `unix.Prctl`.
* Where `Pdeathsig` does not hold on Linux: the kernel clears the parent-death signal when the process executes a set-user-ID or
  set-group-ID binary, or one with file capabilities (prctl(2), `PR_SET_PDEATHSIG`). `bash -c 'cmd'` execs its last simple command
  as the leader itself, so a leader such as `sudo` or a `ping` carrying `cap_net_raw` has no parent-death signal. Such a process is
  also not dumpable, so its `/proc/<pid>/environ` cannot be read by the user (proc(5)); its `/proc/<pid>/stat`, and so its start
  time, can. Neither is probed here.
* Signals in a Go program: the runtime catches SIGQUIT, SIGABRT, SIGILL, SIGTRAP, SIGSYS and a user-sent SIGSEGV, SIGBUS or SIGFPE
  and, unless `signal.Notify` takes them, prints a goroutine dump and exits 2; it catches and ignores SIGUSR1, SIGUSR2, SIGPIPE (one not
  raised by a write to fd 1 or 2), SIGALRM and the rest marked `_SigNotify` alone (`runtime/sigtab_linux_generic.go:11-41`;
  `runtime/signal_darwin.go:9-38`; `runtime/signal_unix.go:735-768`). `signal.Reset` "undoes the effect of any prior calls to
  [Notify]" (`os/signal/signal.go:183-188`): it restores the runtime's handler, not the default action. A Go supervisor cannot die "by
  the tool's signal" by resetting and raising it.
* Descriptors: `os.Pipe` is close-on-exec on both Unix targets (`os/pipe2_unix.go:13-16`; `os/pipe_unix.go:13-25`). `ExtraFiles` entry
  i becomes descriptor 3+i in the child (`os/exec/exec.go:238-243`), and the child's copy is *not* close-on-exec: the fork clears the
  flag when it moves a descriptor into place (`syscall/exec_linux.go:604-614`; `syscall/exec_libc2.go:238-248`). A re-exec'd helper
  that starts a child therefore passes descriptors 3 and up to it unless it marks them first.
* Bounds in `os/exec`: `WaitDelay` starts only when the context is done or the process has exited (`os/exec/exec.go:289-314`), so
  `cmd.Wait` on a child that never exits, without a context, has no bound.
* Windows pipes: `poll.FD.Close` calls `CancelIoEx` on a pipe, then waits on `csema` until the descriptor is released
  (`internal/poll/fd_windows.go:565-579`); whether that ends a blocked synchronous write is not probed here.

## Decision Drivers

* **The owner's ruling**: stuck or orphaned tool runs are identified and cleaned up, every kind, by every stop.
* **Robustness and hardening**: every stop ends in a group SIGKILL; every wait after a cancel has a bound; no signal is sent by a bare
  number outside a live handle, an unreaped child, or a target whose proof is re-checked at once before the signal.
* **Idiomatic Go**: the standard library and `x/sys` only; one small interface per concern; context-driven cancellation; the
  repository's own re-exec idiom (`mcptest.ServeStdioIfAsked`).
* **Extensibility**: one registry for every kind of tool run, with a kind and a lifetime, so 0005-MADR X2's background jobs plug in
  later with no change to the ledger, the sweep or the views.
* **Cross-platform behaviour**: Linux, macOS and Windows each reach the same guarantee by their own mechanism, and the record says
  where one cannot.
* **Resource cost, measured**: each added process is priced in milliseconds and mebibytes from the probes, per live tool process.
* **No new dependency**: everything named is in the standard library or `golang.org/x/sys`, already required.
* **No model-token cost**: identification and cleanup cost no model call and no token by default; any option that tells the model says
  what it costs (the owner's standing ruling: token and request cost are a decision driver).
* **Safety against a reused pid**, at every signal, live and at the next start.
* **Testability with plants, and no wall-clock deadline**: each decided row has a test that a deliberate break turns red, on the OS it
  is about; no fixed wall-clock deadline decides a test (the fleet's ruling, "New concurrent tests repeat under race before commit").
* **No backward-compatibility engineering** (the owner's standing ruling).

## Considered Options

* **A. Registry, ladder and sweep, with Linux `Pdeathsig`; no supervisor.**
* **B. A, plus a supervisor per tool process on macOS only.**
* **C. A supervisor per tool process on every Unix, with the registry and the ladder; Windows keeps its job; the next-start sweep as a
  backstop.**
* **D. One watchdog process per gobble process, with the registry and the ladder; the sweep as a backstop.**

## Decision Outcome

Chosen option: "B. A, plus a supervisor per tool process on macOS only", recommended, because it puts the one live mechanism the
kernel lacks where it is lacking and nowhere else. Linux ends a crashed gobble's tool leaders by `Pdeathsig`, which costs no process,
macOS ends whole trees by a supervisor, and Windows by its job. This is the shape the owner already ruled for the fleet's own Go
(magic-cli-remote 0246 S30, F10). The costs are private memory per live tree, measured at record pass 3: 13 MiB `phys_footprint` and
about 43 ms more per start on macOS under B; under C, 8.3 MiB private and about 21 ms more per start on Linux too (Probes). What C buys
on Linux comes only when gobble dies abnormally (a crash, a SIGKILL, a second shutdown signal): the group's members beyond the leader,
a leader whose set-user-ID or file-capability exec cleared its `Pdeathsig`, and, through C's subreaper, escapers, ended live rather
than at the next start; and no OS thread parked per live tree in gobble. Under B the next start proves and ends that residue on Linux,
by token or by the leader's start time, except what C cannot reach either (another user's process) and escapers that cleared their
environment. Reuse-safe signals do not separate B and C: under B gobble is the Linux leader's parent and waits without reaping, as a
supervisor would (R40). A is put third: it saves macOS its 13 MiB and 43 ms per tree and the supervisor's surface, but leaves every
macOS tree running after a crash until a next start that may never come, where a live leader is proven by its start time and only a
group whose leader has gone is report-only. D is not put: it signals by number after gobble's death and is no process's parent, so it
can neither hold a group id nor adopt an escaper. The status is `proposed`: Q0 puts B, C and A to the owner, and the rows marked
"decided with Q0" stand with Q0's ruling.

### The design (under Q0 option 1, B)

1. **The tree's start** (`internal/proctree`). Every tool tree, a local command or a stdio MCP server, is started through one call.
   On Linux, gobble starts the tool itself from one goroutine locked to its OS thread for the process's life, with
   `Pdeathsig: SIGKILL`, so the creating thread never ends before gobble (`syscall/exec_linux.go:92-96`); the tool leads its own group
   (its session by Q3). On macOS, gobble starts a supervisor (item 2) in place of the tool. On Windows, the job (R4, Q2).
2. **The supervisor** (macOS; every Unix under C). The gobble binary re-executed in a hidden mode, dispatched before `cli.Main` (Q21).
   It leads a group of its own, never gobble's (a session of its own by Q3). It receives two protocol pipes and the tool's three
   streams as descriptors, marks every inherited descriptor close-on-exec (R65), installs its signal handlers (R61), and starts the
   tool as its child, leading a group of its own, with the three streams as the tool's 0, 1 and 2 unchanged (R52). The tool's argv
   follows a `--` after the supervisor's own arguments, its environment is the supervisor's own less the dispatch sentinel (R69), and
   its working directory is the supervisor's own, which gobble sets (R57). Once the tool has started, the supervisor closes its copies
   of the tool's three streams (R65). Its own standard streams are never the tool's (R57). It waits for the tool without reaping it (`kqueue` `NOTE_EXIT` on darwin, `waitid` `WNOWAIT` on
   Linux), so the tool's group id stays reserved while it signals the group (R40). It runs the ladder when gobble asks (a SIGTERM
   from gobble, R39), when its pipe from gobble reads end of file (gobble has gone, however), and at the tool's end as Q4 rules. It
   reports the tool's raw wait status on its report pipe and exits 0 (R57).
3. **The ladder**, one implementation in `internal/proctree`, run by the ladder runner: SIGTERM then SIGCONT to the group (R62); up to
   the grace while live, non-zombie members remain (R67); SIGKILL to the group; then the leader is reaped. Windows terminates the job.
4. **The registry**, `internal/procreg`: process-wide, with a scope per session that names its parent's scope, so a minion's scope
   sits under its parent's and its root's. Each entry is a run: an id, a kind, the owning session, the title `Describe` gives, its
   start, its cancel time, its lifetime, its state (`running`, `stopping`, `stuck`), a stop handle and, for a process tree, its group
   id, its leader's pid and start time, and its supervisor's where one runs. A scope is latched at its close: a registration that races
   the close is stopped at once (grok-build's latch, `crates/codegen/xai-tty-utils/src/process_scope.rs:40-43`,
   `:173-184@2bdd1d6a63`).
5. **The ledger and the start-up sweep** (Unix), as Q13, Q15, Q17 and Q22 rule and R44 and R46 decide: a durable record of each live tree, read at a
   later start to find what a dead gobble left.
6. **Bounded waits** at each source of a stuck `Run` (Q6, Q7, Q8, R58), and **views** that cost no token (Q19, Q20).

The interfaces, as a sketch the PLAN may refine:

```go
// Kind is what a run is: "shell", "mcp-stdio", "client-terminal"; later "background".
type Kind string

// Lifetime is when a run must end: with its call, its session, or the process.
type Lifetime uint8

// Run is one tool run the registry tracks.
type Run interface {
    Kind() Kind
    Stop() // starts the ladder, or its kind's stop; returns at once
    Done() <-chan struct{}
}

// Scope is one session's runs; a minion's scope has its parent's as parent.
type Scope interface {
    Track(r Run, info Info) (untrack func())
    Child(session string) Scope
    StopAll() <-chan struct{} // starts every Stop here and below, deepest first, and latches; closes when all are done
    List() []Info
}
```

### State table

Rows marked "decided with Q0" stand with Q0's ruling: the outcome is written for its recommended option, B, and says what option 2,
C, changes where it changes anything. Rows marked "decided with the record" are common to every option Q0 puts: they stand once the
owner accepts this record. Every other decided row names the ruling, the earlier row or the fact that decides it. Each open row names
its case in "Cases put (open)". Test names end `_0087`; plant names are `PL<row>`. Timer rows run on a fake clock; no test is decided
by a wall-clock deadline (Confirmation).

#### Scope and kinds of tool run

| Row | Condition | Status | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- | :--- |
| R1 | Which trees the process mechanics cover: the death mechanism, the ladder, the exit set, the ledger and the sweep (0076 review's B2) | decided (fact: `runShell` and `mcpclient`'s transport take no session, `tool/builtin/shell.go:65`, `mcpclient/proc.go:37`; a crash has no session) | every tree gobble starts for a tool, whoever's session started it; Q1 scopes only the stuck-run handling and the views | `TestEveryTreeTracked_0087/root` and `/minion` (the tree is in the process-wide registry, and, where Q13 keeps a ledger, its ledger entry is written, for a root's call and a minion's) | PL1: the tracking gated on a minion's `agent.Config` (the `root` case fails) |
| R2 | Whose tool runs the stuck-run handling and the views cover (0076's R450) | open (Q1) | | | |
| R3 | A local shell command (`bash`, `powershell`) on Linux or macOS | decided with Q0 | Linux: gobble starts the tool from its locked spawner goroutine with `Pdeathsig: SIGKILL`; the tool leads its own group. macOS: gobble starts a supervisor that leads its own group, never gobble's; the tool leads its own group under it. Under C, Linux is as macOS | `TestShellTreeShape_0087` (Linux: the tool's parent is gobble and a helper tool reads `PR_GET_PDEATHSIG` as SIGKILL; macOS: the tool's parent is the supervisor, whose group is neither gobble's nor the tool's); `TestSpawnerThread_0087` (Linux: a recording hook shows every tree's `Start` ran on the spawner's thread id, `unix.Gettid`) | PL3a: `Pdeathsig` dropped; PL3b: the tool started directly on macOS; PL3c: `Start` called on the caller's goroutine (the thread ids differ) |
| R4 | A local shell command on Windows, and a stdio MCP server there (0076's R456) | decided (as built: 0002-PLAN Phase 8, the owner's decision 2, cited at `internal/proctree/tree_windows.go:27-29`) | a kill-on-close job with no breakaway (`:38-40`); a cancel or a stop terminates the job (`:61-67`); gobble's death closes its handle and the job ends (`:20-21`); no supervisor | `TestJobEndsGrandchild_0087` (Windows: a stop terminates the job; the grandchild's held pipe reads end of file); `TestJobDiesWithGobble_0087` (a helper process holding a job is killed hard; the grandchild's held pipe reads end of file), the exit claim 0076's review found untested | PL4: `JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE` dropped |
| R5 | Windows: a grandchild started before the job is joined (F7) | open (Q2) | | | |
| R6 | The session of the tree's top process on Unix (the tool on Linux under B, the supervisor elsewhere): a new session (no controlling terminal) or a new group in gobble's session | open (Q3) | | | |
| R7 | Group members left once the tool's leader has exited, at a cancel, a timeout or a normal end, for a shell tree and an MCP server's tree (F1, F2; 0076's R452, Q214; 0076 review's case C) | open (Q4) | | | |
| R8 | A process that left the group (`setsid`, a daemonising command; 0076 review's case B) | open (Q5) | | | |
| R9 | The client terminal after a cancel or a timeout, on any path (F4; 0076's R454, Q216; 0076 review's case I) | open (Q6) | | | |
| R10 | An MCP tool call whose turn is cancelled, the server reading its stdin (0076's R455, its first part) | decided (as built: `mcpclient/tool.go:124-127`; the go-sdk's cancel notification, `mcp/transport.go:25-30@v1.8.0`) | the call returns the cancel's cause at once; the go-sdk sends `notifications/cancelled` off the caller's path; the server's own work on it is the server's | `TestMCPCallCancel_0087` (a test server that holds the request after reading it; the call returns the cancel's cause while the server holds it) | PL10: the call made on `context.WithoutCancel(ctx)` |
| R11 | An MCP tool call blocked writing to a server that stopped reading (F5; 0076 review's B4 and case F) | open (Q7) | | | |
| R12 | The MCP resource tools (`mcpclient/resources.go:45`, `:86`) | decided (by R10, and R11 as ruled: the same connection and the same write) | as R10 and R11 | `TestMCPCallCancel_0087/resource_read`; R11's test, resource variant | PL10, and R11's plant |
| R13 | A stdio MCP server's tree, at its stop | decided with Q0 (the timings by 0018-MADR D17, `mcpclient/proc.go:16-22`, `mcpclient/conn.go:52-57`; the carrier by R57) | Unix: the server's tree is started as R3's. Its stop closes stdin, waits `StopGrace`, then runs the ladder with `StopTimeout` as the grace: gobble runs it on Linux; on macOS gobble SIGTERMs the supervisor, which runs it with the grace it took as a start argument (R57). The members left are R7's. Windows: R4, the order by Q7 | `TestMCPStopEndsTree_0087` (a server whose child ignores SIGTERM: once `Close` returns, the child's held pipe has read end of file, and the recording hook shows SIGTERM before SIGKILL); `TestMCPServerTreeShape_0087`; `TestSupervisorGraceFromArgs_0087/mcp` (a server with a `StopTimeout` of its own: the supervisor's `ready` line echoes it) | PL13a: the server started directly on macOS; PL13b: the supervisor given `killGrace` for a server (the echo differs) |
| R14 | A file tool (read, write, edit, grep, find, tree, copy, move, delete) | decided (fact: it starts no process; a FIFO does not block a read, `internal/fsx/workspace.go:47-50`, `internal/fsx/regular.go:80`, `:91-101`) | nothing to supervise; its context is checked between entries (`tool/builtin/grep.go:101`); a call blocked in one system call on a hung mount is R15's | `TestReadRegularRefusesFIFO`, `TestReadRefusesFIFO`, `TestGrepSkipsFIFO` (as built) | PL14: `nonblock` set to 0 (`internal/fsx/nonblock_unix.go:10`; the FIFO open blocks and the test fails at `go test`'s timeout) |
| R15 | A tool whose `Run` has not returned after its turn's cancel, any kind (F3; 0076's R453, Q215) | open (Q8) | | | |
| R16 | A command's exit status as gobble sees it through the supervisor (the review's blocker 1) | decided (R57; facts: the runtime's signal table and `signal.Reset`'s meaning, "The tools Go and `x/sys` give"; the status contract, `tool/builtin/shell.go:154-155`) | gobble builds the status from the supervisor's `exit` line: the tool's exit code, or -1 when a signal ended it, as `ExitCode()` reads a direct child today. The supervisor never re-raises a signal and exits 0 after the `exit` line, so no Go goroutine dump reaches the tool's output | `TestSupervisorRelaysStatus_0087` (the tool exits 0 and 3, and is ended by SIGTERM, SIGKILL, SIGQUIT, SIGABRT, SIGSEGV, SIGUSR1 and SIGPIPE: each status equals a direct child's, and no output line begins with the word `goroutine`) | PL16a: pass 1's design, the supervisor re-raising the tool's signal after `signal.Reset` (SIGQUIT, SIGABRT and SIGSEGV give 2 and a dump; SIGUSR1 and SIGPIPE leave the supervisor alive); PL16b: the `exit` line's status ignored, the supervisor's own 0 used |
| R17 | The supervisor cannot be started, or the binary at its path is another version (a `gobble update` that replaced the file while gobble runs) | open (Q9) | | | |
| R18 | The supervisor is killed alone while gobble runs (its tool re-parented) | open (Q10) | | | |
| R19 | The `minion` tool's own lifecycle, at depth 1 and 2: claims, `stopping`, slots, untracking | out of scope (the owner's split ruling: "Split: minions in A41 (Recommended)") | 0076 Amendment 41 decides it; a minion's tool runs are covered here as any session's (R1, Q1) | none | none |
| R20 | The model call | out of scope (not a tool run; 0076's R446: a cancelled turn makes at most its one call in flight) | | none | none |
| R21 | Background commands, process sessions and `monitor` | out of scope (0005-MADR X2, "with its own MADR first", [0005-MADR](0005-MADR-v1-feature-scope.md):893-900, :922; 0076's R462) | X2's record uses this registry: a job is one more `Kind` with the lifetime `session` (0005-MADR's "end with the session", :899) | none | none |
| R22 | Processes gobble starts that are not tool runs: the browser opener, the external editor, a `models.json` command (`internal/cli/browser.go:19`; `internal/cli/editor/external.go:38`, `:57`; `internal/cli/modelsjson.go:135`) | out of scope (not tool runs: the user starts them, or they end with their own context) | a follow-up, not a row: the `models.json` command uses `exec.CommandContext`, which kills only the leader | none | none |

#### Ownership

| Row | Condition | Status | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- | :--- |
| R23 | Where a run is kept | decided with the record; an MCP server's owner by 0076's R365 | in the scope of the session whose tool call started it; a minion's scope is a child of its parent's; a stdio MCP server in its owning session's scope, a root's, which 0076's R365 keeps open while left minion turns run | `TestScopeTree_0087` (a depth-2 minion's run listed under its parent's and its root's scopes; a root's server listed under the root's) | PL23: `Child` returns a detached scope (the root's list misses it) |
| R24 | How a tool, and a stdio MCP server, reach their session's scope (the review's M8 folded in) | open (Q11) | | | |
| R25 | A registration that races its scope's close | decided with the record (grok-build's latch) | the scope is latched at its close; a run registered after it is stopped at once, and its registration returns a stopped untrack | `TestScopeLatchStopsLateRun_0087` | PL25: no latch (the late run is listed and left running) |

#### Stop points

| Row | Condition | Status | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- | :--- |
| R26 | A turn's cancel, for a local command (0076's R451) | decided (0005-PLAN F1b, the owner's decisions 2 and 3, `tool/builtin/shell.go:21-31`), through the ladder runner with Q0 | the ladder with `killGrace`, 3 s: gobble runs it on Linux; on macOS gobble SIGTERMs the supervisor, which runs it; the pipes closed `waitDelay`, 2 s, later (`:89`); the call returns the cancel; the loop ends `cancelled` | `TestBashTermBeforeKill` (as built, run again on both Unix hosts); `TestBashCancelEndsTree_0087` (a cancel: the call returns `context.Canceled`, a grandchild's held pipe has read end of file, and the recording hook shows SIGTERM before SIGKILL) | PL26: the macOS supervisor ignores gobble's SIGTERM (`TestBashTermBeforeKill`'s trap never runs) |
| R27 | A command's timeout | decided (the same rulings; `tool/builtin/shell.go:125-133`) | as R26; the result is "[stopped after N s …]" (`:188-192`) | `TestBashTimeoutEndsTree_0087` (the timeout on a fake clock: the result text, and a grandchild's held pipe has read end of file) | PL26 |
| R28 | A minion run's claim, by its expiry or by the timer of a held claimant (0076's R419 and R464) | decided (0076's R446, R419 and R464, Amendment 41's Rows table, committed at `e1512bf`) | no stop of its own: the run's turn was cancelled first, so its tools met R26; a call still running is R15's and shows as Q20 rules | 0076's: `TestMinionReleased_0076/no_call_after_claim` (R446) and `TestMinionLifecycle_0076/claimant_held` (R464) | 0076's: PL446 and PL464a |
| R29 | `session/close` | decided with the record; the answer's bound by 0076's R340 and R460 | when the close's own `closeWait` ends (`acpserver/agent.go:1954-1963`), the session's scope, its children included, runs `StopAll` and is latched (R25); the close's answer does not wait for the runs to end, since R340 bounds it and R460 never waits for a held turn; each run ends within its own stop bound (R26, R13, Q6, Q7, R58) | `TestSessionCloseStopsScope_0087` (the close answers; the test waits on `StopAll`'s channel; by then the tree's held pipe has read end of file and the scope lists nothing) | PL29: the close skips `StopAll` (the channel closes at once with the pipe still open) |
| R30 | `Agent.Close` | decided with the record; the order by 0076's R421 (deepest first) | after `endTurns` (`acpserver/minion.go:197-228`), every scope runs `StopAll`, deepest first; `Agent.Close` does not wait for the runs to end: the process's wait is the exit set's (R31, Q12) | `TestAgentCloseStopsEveryScope_0087` (fake runs record their `Stop` order: a depth-2 minion's, then its parent's, then the root's) | PL30: roots only |
| R31 | gobble's normal exit, and a shutdown signal: the exit set (F8; 0076 review's B1 and case A) | open (Q12) | | | |
| R32 | A second shutdown signal during the exit | decided (fact: the default action ends gobble, `internal/cli/signal.go:70-71`, `:91`), with Q0 | gobble ends at once. Linux: each leader gets `Pdeathsig`'s SIGKILL, except a leader whose set-user-ID or file-capability exec cleared it; the members left, and such a leader, are R33's. macOS: each supervisor's pipe reads end of file and it runs the ladder. Windows: each job's handle closes. Under C, Linux is as macOS | `TestSecondSignalLeavesNoTree_0087` (a helper gobble whose tree ignores SIGTERM gets two signals; Linux: the leader's held pipe reads end of file; macOS: the grandchild's held pipe reads end of file and the supervisor's recording hook shows SIGTERM before SIGKILL; the go test timeout is the only bound) | PL32: the supervisor ignores end of file |
| R33 | gobble crashes or is SIGKILLed (F7, F10) | decided with Q0 | Linux: each leader gets `Pdeathsig`'s SIGKILL; members beyond it, which the kernel does not signal, and a leader that executed a set-user-ID, set-group-ID or file-capability binary, whose `Pdeathsig` the kernel cleared at that exec (prctl(2)), with its whole group, are left to the next-start sweep (Q13), unless they end on their own at their pipes' end of file or SIGPIPE. macOS: each supervisor reads end of file and runs the ladder. Windows: the job dies (R4). Under C, Linux is as macOS, the supervisor ending a cleared leader too where the user may signal it, and nothing is left to the sweep but Q13's residue | `TestPdeathsigEndsLeader_0087` (Linux: a helper gobble SIGKILLed; its leader's held pipe reads end of file); `TestSupervisorStopsTreeOnParentDeath_0087` (macOS: a helper gobble SIGKILLed, by its pid and, in a second case, by its whole process group, as a terminal or a service manager can; the grandchild's held pipe reads end of file); `TestJobDiesWithGobble_0087` (Windows) | PL3a; PL32; PL33a: gobble's write end of the supervisor's pipe made inheritable, so a tool holds it (the macOS test does not end); PL33b: the supervisor left in gobble's group (the whole-group case fails) |
| R34 | The next start, for what a dead gobble left that nothing ended live (0076's R458, Q218) | open (Q13) | | | |

#### Each OS, and a reused pid at every signal

| Row | Condition | Status | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- | :--- |
| R68 | Where a supervisor runs, and so which process is each Unix tree's ladder runner (the record's option: B, C or A) | open (Q0) | | | |
| R35 | Linux | decided with Q0 | no supervisor; gobble is the ladder runner, waits for the leader with `waitid` and `WNOWAIT` before any group signal (R40), a blocking call that parks one OS thread per live tree for the tree's life, and starts every tree from its spawner with `Pdeathsig` (R3). Under C, a supervisor as on macOS, waiting with `waitid`, with `/proc/self/exe` for its binary, and a subreaper (R63) | every Unix test above, on the Linux fleet host | as above |
| R36 | macOS | decided with Q0 | a supervisor per tree, waiting with `kqueue` `NOTE_EXIT`; no subreaper exists | every Unix test above, on the Mac host | as above |
| R37 | Windows | decided (R4) | R4, R5's ruling; no supervisor, no ledger | R4's | R4's |
| R38 | Unix builds that are not released (the `unix` tag beyond linux and darwin) | out of scope (the releases are darwin, linux and windows, [0083-MADR](0083-MADR-ship-release-archives-holding-gobble.md)) | they compile and keep today's behaviour | none | none |
| R39 | gobble's signal to its direct child: the Linux leader, the macOS supervisor, a Windows job (the review's R39 finding) | decided (facts: `os/pidfd_linux.go:126-137` on Linux; on darwin `os.Process.Signal` races `Wait`, `os/wait_unimp.go:5-20`, Go issue 13987, and `os/exec_unix.go:45-57` guards only where `blockUntilWaitable` exists; a job is a handle) | Linux: through `os.Process`, a pidfd. darwin: gobble waits for its supervisor's exit with `kqueue` `NOTE_EXIT`, not by `cmd.Wait`; a signal is sent only under a mutex that the waiter takes, marking the child done, before it calls `cmd.Wait`, so no signal follows the reap; a signal after that is a no-op. No signal by number | `TestStopAfterEndIsNoop_0087` (a stop after the run's end signals nothing); `TestSignalNeverAfterReap_0087` (darwin: a recording hook shows every signal to the supervisor before its reap, under a stop racing the exit, `-race -count=50`) | PL39a: `syscall.Kill(pid, …)` by number after `Wait`; PL39b: the darwin waiter calls `cmd.Wait` without taking the mutex (the order test fails) |
| R40 | The ladder runner's signals to the tool's group (F11) | decided with the record (fact: POSIX reserves a pid and a group id equal to it until the process is reaped) | the ladder runner, gobble on Linux or the supervisor, reaps the tool's leader only after its last group signal, so every group signal reaches the original group | `TestGroupSignalsBeforeReap_0087` (a recording hook: every group signal precedes the reap, on both Unix hosts) | PL40: reap first, then signal |
| R41 | A group signal refused on macOS (`EPERM`): a member of another user, as `sudo` makes, or a group holding only its zombie leader | open (Q14) | | | |
| R42 | A signal at the next start, to a process gobble did not start | open (Q13: the proof is part of the sweep's ruling) | | | |

#### The start-up scan (applies unless Q13 rules option 3)

| Row | Condition | Status | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- | :--- |
| R43 | Which commands run the scan, and whether it holds start-up (0076 review's case G) | open (Q15) | | | |
| R44 | How a ledger's owner is judged gone, and two gobbles starting at once (pass 2's Q16, folded at record pass 3) | decided with the record, if Q13 keeps a ledger (fact: `internal/filelock`'s lock is `flock` on Unix, which the kernel drops at any death of its holder, `internal/filelock/lock_unix.go:14-20`; `TryLock` never waits and returns `*HeldError` while another holds it, `internal/filelock/lock.go:15-19`, `:25-37`; its descriptor is close-on-exec, `os/file_unix.go:261`, so no child keeps it; Q22's options 1 and 2 lock a run directory before renaming it into `runs/`, so no scanner sees it unlocked) | the owner holds `internal/filelock`'s exclusive lock on its run directory's lock file for its whole life. A scanner's `TryLock` that succeeds proves the owner gone, with no pid compared; the scanner holds that lock while it sweeps, so a second scanner gets `*HeldError` and skips the directory. The lock file sits beside the entries, since `TryLock` truncates it (`internal/filelock/lock.go:104-110`). Q22 option 3, which makes the directory before locking it, keeps its own named race | `TestLedgerOwnerGoneByLock_0087` (a helper gobble holding its directory's lock: a scanner gets `*HeldError` and leaves its entries; the helper SIGKILLed: the next scanner's `TryLock` succeeds and it sweeps; two scanners started on one dead owner's directory: the recording hook shows one sweep and one skip) | PL44a: the owner releases its lock once its directory is made (the live-owner case sweeps a live directory); PL44b: the scanner releases the lock before it sweeps (the two-scanner case records two sweeps) |
| R45 | A ledger failure: a corrupt or unreadable ledger, an unwritable state directory, a process table that cannot be read, or a tree whose ledger entry cannot be written (pass 2's Q17 and Q18, merged at record pass 3) | open (Q17) | | | |
| R46 | When a tree's ledger entry is written (the half of pass 2's R46 that Q18's preamble decided) | decided with the record, if Q13 keeps a ledger (Q18's preamble at pass 2; the leader's pid is known only after the start: `Start` on Linux under B, the `started` line where a supervisor runs, R57) | the entry is written after the tree's start, once its leader's pid and start time are known, and before the call waits on the tree; a crash between the two leaves that one tree unrecorded, which its live mechanism still covers | `TestLedgerEntryBeforeWait_0087` (a recording hook: the entry's rename comes after the start, or after the `started` line where a supervisor runs, and before the call's wait on the tree; the entry carries the pid that `Start` or the `started` line gave) | PL46: the entry written after the call's wait returns (the hook shows the wait first) |
| R47 | A ledger written in another pid namespace, or by another user | open (Q13: its options say) | | | |

#### Visibility

| Row | Condition | Status | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- | :--- |
| R48 | The live list of tool runs, and the report at exit (F12) | open (Q19) | | | |
| R49 | The stuck warning, and whether the model is told (0076's R457, Q217) | open (Q20) | | | |
| R50 | The start-up line for what the sweep killed or found | open (Q13: its options say) | | | |

#### Bounds

| Row | Condition | Status | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- | :--- |
| R51 | A cap on the number of live tool runs | out of scope (no run outlives its call until X2's jobs exist: a turn runs its calls one after another, `agent/agent.go:1150-1153`; the minion pools bound sessions, 0076's R33 and R85; servers are as many as `mcp.json` names) | no count cap here; X2's record adds one with its jobs (R21) | none | none |
| R52 | A run's output | decided (as built: the spill cap, 256 MiB, 0037-MADR D9, `tool/builtin/output.go:21`; a client terminal's 4 MiB limit, `tool/builtin/shell.go:205`) | unchanged; the supervisor adds no buffering: the tool's descriptors 1 and 2 are the pipe gobble reads | `TestSupervisorPassesStreams_0087` (macOS: a helper tool reports the device and inode of its descriptors 0, 1 and 2; they equal those gobble passed) | PL52: an `io.Copy` relay in the supervisor (the inode differs) |
| R53 | A run's time | decided (as built: 2 min default, `MaxTimeout` 10 min by default, `tool/builtin/shell.go:24`, `tool/builtin/builtin.go:66-71`; an MCP server's timeout, 60 s by default, `mcpclient/config.go:20-22`) | unchanged | `TestCommandTimeout`, `TestDefaultMaxTimeout` (as built); `TestMCPDefaultTimeout_0087` (the constant is 60 s) | PL53a: `defaultTimeout` changed (`TestCommandTimeout` fails); PL53b: `mcpclient.DefaultTimeout` changed (`mcpclient/config.go:21`; `TestMCPDefaultTimeout_0087` fails) |
| R54 | The ladder's graces, and how they reach the supervisor | decided (0005-PLAN F1b decision 3, `killGrace` 3 s; 0018-MADR D17 for MCP, `StopGrace` and `StopTimeout`; the carrier by R57) | gobble passes the grace as a start argument: `killGrace` for a command, the server's `StopTimeout` for a server. The supervisor uses it for gobble's SIGTERM and for its pipe's end of file alike, and echoes it in its `ready` line | `TestSupervisorGraceFromArgs_0087/shell` and `/mcp`; `TestBashTermBeforeKill` (as built) | PL54: a fixed grace in the supervisor (the `/mcp` echo differs) |
| R55 | The ledger's size | decided with the record, if Q13 keeps a ledger | one small entry per live tree, removed at its end; a dead gobble's directory removed once its entries are swept | `TestLedgerEntryRemovedAtEnd_0087` (after a tree's end its entry is gone; after a sweep of a dead owner's directory with no live tree the directory is gone) | PL55: the entry's removal at the tree's end skipped |

#### The supervisor's contract (applies wherever a supervisor runs: macOS under B, every Unix under C)

| Row | Condition | Status | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- | :--- |
| R57 | The protocol between gobble and its supervisor, and the supervisor's own streams (the review's M1 and blocker 2) | decided (facts: R16's; Q10 must tell the supervisor's end from the tool's, which an exit code alone cannot; a status coded 128+n cannot be told from an exit of 128+n, and would change `ExitCode()`'s -1 for a signal) | descriptor 3, a pipe from gobble, read only for end of file; descriptor 4, a pipe to gobble, carrying lines: `ready <protocol> <build id> <grace>` before the tool starts, `started <pid> <start time>`, `warn <text>`, and `exit <raw wait status>` last. Descriptors 5, 6 and 7 are the tool's 0, 1 and 2. The tool's argv is everything after the first `--` that follows the supervisor's own arguments, passed verbatim (a `--` among the tool's arguments stays the tool's); its environment is the supervisor's own, which gobble builds as it builds a tool's today (the session markers, Q13's token), less the dispatch sentinel (R69); its working directory is the supervisor's own, which gobble sets through `cmd.Dir` to the tool's directory, so no path travels in a line. The supervisor's own stdin and stdout are the null device and its stderr is a third pipe gobble copies to its log, so a supervisor's panic, a runtime message or an older binary's usage error never reaches the tool's output. A supervisor that ends with no `exit` line, or writes a line that does not parse, has failed: gobble ends it by R58 and takes Q10's path. The tool's own group, not the supervisor's (0246's shape), lets the supervisor SIGKILL the tool's group and still report | `TestSupervisorProtocol_0087` (both sides: the lines in order; a missing `exit` line and a malformed line each take Q10's path; the supervisor's stderr text is in gobble's log, not the tool's output); `TestSupervisorPassesArgvEnvDir_0087` (a helper tool given the arguments `a`, `--` and `b c` reports its argv, its working directory and its environment: each equals what gobble asked for, less the sentinel) | PL57a: the `exit` line dropped (gobble reports a status the tool did not give); PL57b: the supervisor's stderr given to the tool (a panic text in the output); PL57c: the tool's argv split at the last `--` (the helper reports `b c` alone) |
| R58 | The supervisor hangs, is stopped, or ignores gobble's SIGTERM (the review's M2 and blocker 3) | decided (the driver "every wait after a cancel has a bound"; fact: `WaitDelay` does not start before the exit, `os/exec/exec.go:289-314`; R39's discipline; `waitDelay`, `tool/builtin/shell.go:28-30`) | if the supervisor has not exited `waitDelay` after the grace it was given ended, gobble SIGKILLs it through R39's discipline, and Q10's path takes the tree | `TestStubbornSupervisorKilled_0087` (a fake supervisor that ignores SIGTERM, on a fake clock: gobble's SIGTERM, then the clock past the bound, then SIGKILL, then Q10's path, in that order) | PL58: no SIGKILL (after the clock passes the bound the fake supervisor is still alive) |
| R59 | Which binary runs the supervisor, and how it is dispatched: SDK embedders of the public `tool/builtin` and `mcpclient` ("Stability: beta", `tool/builtin/doc.go:2`, `mcpclient/doc.go:4`), test binaries, an older gobble on disk, and dispatch before `cli.Main` (the review's M3 and blocker 4) | open (Q21) | | | |
| R60 | Ledger entries once gobble is dead, the run directory's naming, and a scanner against an owner that has made its directory but not locked it (the review's M4) | open (Q22) | | | |
| R61 | Signals to the supervisor other than gobble's SIGTERM, and its name (the review's M5) | decided (the owner's ruling: orphans are identified and cleaned up, so no signal may end the supervisor alone when it can run the ladder; POSIX: an ignored disposition survives exec, so ignoring a signal changes the tool) | the supervisor takes SIGTERM, SIGINT and SIGHUP with `signal.Notify`, installed before the tool starts, and runs the ladder on each; it never calls `signal.Ignore`, so the tool's dispositions are a direct child's. The file it is executed through is named `gobble`: Q9 option 1's hard link in the run directory takes that name, and Q9's other options run gobble's own path. macOS `killall gobble` matches the executed file's name (`p_comm`), not argv[0], so it reaches the supervisors, and they end their trees by the ladder; `killall -9 gobble` kills them with no ladder, and their trees are Q13's residue | `TestSupervisorSignals_0087` (SIGTERM, SIGINT and SIGHUP to the supervisor: each time the tool's recording hook shows SIGTERM before SIGKILL; a helper tool reports SIGINT, SIGTERM and SIGHUP not ignored; darwin: the supervisor's `p_comm`, read through `kern.proc.pid`, is `gobble`) | PL61a: `signal.Ignore(SIGINT)` in the supervisor (the tool reports SIGINT ignored); PL61b: SIGTERM only (the SIGHUP case ends the supervisor alone); PL61c: the hard link named `gobble-supervisor` (the `p_comm` case fails) |
| R62 | A stopped member at the ladder (SIGSTOP, SIGTSTP, SIGTTIN; a `/dev/tty` reader under Q3 option 2) (the review's M6) | decided (0005-PLAN F1b decision 3: the grace is for a member's cleanup; POSIX: a stopped process acts on SIGTERM only once continued) | the ladder sends SIGTERM, then SIGCONT, to the group before the grace, as grok-build sends SIGHUP and SIGCONT; wherever a ladder runs (gobble on Linux, the supervisor) | `TestLadderContinuesStoppedMember_0087` (a member SIGSTOPped, with a SIGTERM handler that writes a line to a held pipe: the line arrives before the SIGKILL in the recording hook) | PL62: no SIGCONT (the line never arrives; the hook shows SIGKILL first) |
| R63 | A subreaper's reaping, if Q0 rules option 2, C, whose Linux supervisor is a subreaper (the review's M7; at pass 2 under Q5 option 2, folded into C at record pass 3) | decided (R40: a reap must follow the leader's last group signal) | the Linux supervisor sets `PR_SET_CHILD_SUBREAPER` before it starts the tool; at the tree's end, after the ladder, it SIGKILLs its adopted children; they are listed (`/proc/self/task/*/children`) and each reaped by its own pid; never `wait4(-1)` or `waitid(P_ALL, …)`, which can reap the leader first. Built only under C | `TestSubreaperNeverReapsLeaderEarly_0087` (under C only: an escaper that double-forks and clears its environment is adopted, killed and reaped by pid, and the recording hook shows the leader's reap after its last group signal) | PL63: `wait4(-1)` |
| R64 | When a run is `stuck`, against its kind's own bound (the review's M9) | decided (the refined definition of stuck, Terms; the owner's ruling asks that stuck runs be *identified*, so the earliest correct time is the kind's own bound, and a single largest threshold would name a real stuck shell later for no gain) | a run is `stuck` once its kind's own stop bound after the cancel has passed, with one `waitDelay` more as the margin. The bounds: a command, its grace plus R58's `waitDelay` plus the pipes' `waitDelay`; a client terminal, Q6's bounds summed; an MCP call, Q7's bound plus the server's `StopGrace` and `StopTimeout`; a kind with no bound of its own, a file tool, `killGrace` | `TestStuckThresholdPerKind_0087` (on a fake clock, per kind: just before its threshold the run is `stopping`; just after, `stuck`) | PL64: one threshold, `killGrace` plus `waitDelay`, for every kind (the client terminal case reads `stuck` inside its bound) |
| R65 | The descriptors the supervisor inherits (the review's smaller issue "fd 3") | decided (fact: the fork clears close-on-exec when it places `ExtraFiles`, `syscall/exec_libc2.go:238-248`, `syscall/exec_linux.go:604-614`) | the supervisor marks descriptors 3 and up close-on-exec before it starts the tool; the tool receives only 0, 1 and 2. Once the tool has started, the supervisor closes its own copies of descriptors 5, 6 and 7, so the tool's streams end when the tool's tree lets them go, not when the supervisor exits | `TestToolInheritsNoSupervisorPipe_0087` (a helper tool lists its open descriptors: 0, 1 and 2 only); `TestSupervisorClosesToolStdio_0087` (a test hook holds the supervisor after the tool's exit, before its `exit` line: gobble's read of the tool's stdout returns end of file while the supervisor is held) | PL65a: no mark (descriptor 4 is open in the tool, and gobble's read of it does not end while the tool's child holds it); PL65b: the supervisor keeps descriptors 5 to 7 open (the stdout read does not end while the supervisor is held, and the test fails at `go test`'s timeout) |
| R66 | A `NOTE_EXIT` attach on darwin that meets a child that has already exited (the review's smaller issue "kqueue ESRCH"; corrected at record pass 3) | decided (probe, record pass 3: an attach on a child confirmed a zombie, `ps -o stat=` `Z` and `p_stat` 5, returns an `EV_ERROR` event with data `ESRCH`, five trials of five, as an attach on a reaped pid does; an attach on a live child fires at its exit. Pass 2's "fires at once on an exited, unreaped child" attached before the child had exited) | the supervisor and gobble attach only to their own children, before they reap them, and nothing else can reap a child; so an `ESRCH` there means the child has already exited and is a zombie. It is read as the exit, silently: no warn line. The end then takes the path of any exit of that child: for a tool's leader, the zombie leader still holds the group id, so the group's ladder runs as Q4 rules before `cmd.Wait` reaps (R40); for gobble's supervisor, R57's `exit` line, or Q10's path without it | `TestNoteExitAttach_0087` (darwin: a child confirmed a zombie by its `p_stat` before the attach reports exited, with no error and no warn line in the log; a live child reports exited at its exit; in the zombie case the recording hook shows the group signals before the reap) | PL66a: the `EV_ERROR` event read as a wait failure (the zombie case returns an error); PL66b: a warn line written for `ESRCH` (the zombie case's log holds it) |
| R67 | Whether live members remain in a group (the review's Q4 finding) | decided (probes: on Linux `kill(-pgid, 0)` succeeds while only the zombie leader is left; on macOS it fails with `EPERM`; listing works on both) | the ladder lists the group's members (`/proc` on Linux; `kern.proc.pgrp` on darwin) and drops zombies (state `Z`; `p_stat` 5); none left means the group is empty, with no further wait and no SIGKILL; on macOS an `EPERM` from a group signal whose listing shows only zombies is success | `TestLadderSeesZombieOnlyGroupAsEmpty_0087` (both Unix hosts: a leader exited and held unreaped, no other member; the recording hook shows no grace wait and no SIGKILL) | PL67: `kill(-pgid, 0)` as the test (Linux: the hook shows the grace and a SIGKILL) |
| R69 | The dispatch sentinel in the tool's environment, and a `gobble` the tool runs (added at record pass 3, from pass 2's delta) | decided with the record, wherever the supervisor is dispatched by an environment sentinel (Q21 option 1) (fact: the tool's environment is the supervisor's own, R57; a tool may run `gobble`, whose nested tools carry their own markers, Q13 option 1) | the supervisor removes the sentinel from its environment before it starts the tool, so neither the tool nor a `gobble` it runs sees it, and a nested `gobble` runs its own command, never supervisor mode with no descriptors 3 and 4 | `TestSupervisorStripsSentinel_0087` (a helper tool reports the sentinel absent from its environment; a helper `gobble --version` started by the tool prints its version, not a supervisor's protocol failure) | PL69: the sentinel left in the tool's environment (the helper reports it present, and the nested `gobble` enters supervisor mode) |

#### Where it is built

| Row | Condition | Status | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- | :--- |
| R56 | Where the tool-run rows are built (0076's R463, Q219) | decided (the owner, 2026-12-10: "Split: minions in A41 (Recommended)") | this record's own PLAN, written once the cases below are ruled and this record is accepted; 0076 Amendment 41 keeps the minion rows and points here | `make check-records` (the PLAN pairs with this MADR by number and slug) | PL56: a PLAN under another number (the pairing check fails) |

Not added: compatibility rows, by the owner's standing ruling.

### Cases put (open)

Each is put with three options, the recommended first, each with its cost; tokens and requests are costs, and the measured process
costs are in "Probes". Upstream code cited in an option is a reference for it, not a ruling. Q0 is numbered so that pass 1's Q1 to Q20
keep their numbers.

* **Q0. Where a supervisor runs (R68; the rows marked "decided with Q0").** Rewritten at record pass 3. Every memory cost here is
  private memory per live tree, the marginal cost of one more supervisor: on Linux `Private_Clean` plus `Private_Dirty` from
  `smaps_rollup`, on macOS `phys_footprint` from `footprint` (Probes). Resident and proportional sizes count the binary's text, which
  gobble and every supervisor of the same file share, and are not a per-tree cost. A normal stop (a cancel, a timeout, a close, a
  clean exit) is the same under B and C. What C adds over B, all on Linux:
  * at a crash, a SIGKILL or a second shutdown signal of gobble, the live end of the group's members beyond the leader, which
    `Pdeathsig` does not reach;
  * at the same deaths, the live end of a leader that executed a set-user-ID, set-group-ID or file-capability binary
    (`bash -c 'sudo …'`, a `ping` carrying `cap_net_raw`): the kernel clears `Pdeathsig` at that exec (prctl(2)), so under B, and
    under A, such a leader runs on with its group until the next start; under C its supervisor ends it where the user may signal it
    (a `ping` that kept the user's ids, not `sudo` once it runs as root);
  * escapers, those that cleared their environment included, ended live and after a crash by C's subreaper (R63; folded into C at
    record pass 3, where pass 2 put it under Q5 option 2);
  * no OS thread per tree in gobble: under B, Linux's blocking `waitid(WNOWAIT)` parks one OS thread per live tree for the tree's life,
    a stdio server's for its session (a poll of the leader's pidfd on the runtime's poller would avoid it, at more code).

  Reuse-safe signals are not among them: under A and B gobble is the Linux leader's parent and holds it unreaped through its group
  signals, as a supervisor does (R40). magic-cli-remote 0246 S30 is B's shape (F10).
  1. *(Recommended)* **B.** Linux by `Pdeathsig` from one locked spawner goroutine, with gobble as the ladder runner; macOS by a
     supervisor per tool process; Windows by its job; the next-start sweep (Q13) for what `Pdeathsig` leaves on Linux. Cost: on macOS
     about 43 ms more per tree start (median; p90 55 ms under load, 99 ms at pass 2) and 13 MiB `phys_footprint` per live tree, a stdio
     server's for its session's life; on Linux no process, the spawner's OS thread for the process's life and one parked OS thread per
     live tree; after a crash, a SIGKILL or a second signal, Linux's members beyond the leader and its cleared leaders run until gobble
     next starts, where Q13 option 1 proves them by token, or by the leader's start time where its environment cannot be read, unless
     their pipes' end of file or SIGPIPE ends them first; two Unix ladder runners, gobble and the supervisor, sharing one ladder
     implementation, each tested on its host; no model calls.
  2. **C.** A supervisor per tool process on Linux too, a subreaper there (R63). Cost: on Linux about 21 ms more per tree start
     (median; p90 25 ms) and 8.3 MiB private per live tree, so a root session with four stdio servers holds about 33 MiB more for its
     life; Q9's and Q10's paths and R63's reaping on Linux too; buys the four items above; one Unix ladder runner, the supervisor; no
     model calls.
  3. **A.** No supervisor anywhere. Cost: no process and the least code; on macOS a crash, a SIGKILL or a second signal leaves every
     tree running until the next start, which may never come; there a tree whose leader is alive is proven by its start time and its
     group signalled by number at once after the re-check (Q13 option 1, with Q10 option 1's window of two system calls), and only a
     group whose leader has gone is report-only (no environment read, probe); no model calls. What A removes: the cases Q9, Q10 and
     Q21, and Q22's supervisor half; the rows R16, R57, R58, R59, R61, R63, R65 and R69, and the supervisor halves of R39, R52 and R54.
     The ruling's shorthand, "R57-R66", is not exact: R60, R62, R64 and R66 stay under A, as R67 does, since gobble's own ladder
     needs R62 and R67, R64 its bounds, R66 its darwin wait without reaping, and R60 the ledger's directory.

  **The recommendation, re-decided at record pass 3 on the corrected numbers: B, unchanged.** The corrections narrow B's lead over C
  (8.3 MiB private per live tree, not 20 MiB resident) and add two items to C's side (the cleared leader and gobble's parked
  threads). They do not reverse it, because every item C adds on Linux is either reached by B at the next start (members and cleared
  leaders of gobble's own user, proven by token or start time and ended through pidfds), or reached by neither (another user's
  process), or is the escaper that cleared its environment, which only C's subreaper reaches; and C pays 8.3 MiB and 21 ms per live
  tree, in every session, for its whole life, to move that cleanup from the next start to the moment of an abnormal death. A parked
  thread per live tree costs no process and no file. A is not first, because it leaves the one gap no harness closes, a macOS tree
  after a crash, to a next start that may not come, and leaves a macOS group whose leader has gone unprovable; the owner's precedent
  for the fleet's own Go closes that gap with B's shape (F10). If the owner values one Unix ladder runner and live cleanup at every
  death over the per-tree memory, C is the choice, and no decided row changes outcome except as each "decided with Q0" row says.
* **Q1. Whose tool runs the stuck-run handling and the views cover (R2).** R1 already puts the process mechanics on every tree.
  1. *(Recommended)* Every session's, a root's included, each kept under the session that started it, as grok-build keeps a
     per-session process scope and stops a sub-agent's commands by owner
     (`crates/codegen/xai-grok-shell/src/session/acp_session_impl/cancel.rs:1015-1035@2bdd1d6a63`). Cost: the views and the stuck
     warning reach a root's user too; no model calls.
  2. Every minion's, no root's. Cost: a root's stuck call stays unseen; about the same code, gated on the minion's `agent.Config`.
  3. Released minion runs only, from their claim on. Cost: the least; a stuck call is seen only after 0076's R419 claims its run,
     never in a root or a foreground minion.
* **Q2. Windows: a grandchild started before the job is joined (R5).** Option 1 keeps 0002-PLAN Phase 8's decision 2, the
  kill-on-close job, and closes the race its sub-bullet records ("A child the server spawns before it is assigned to the job escapes
  it", `0002-PLAN-cli-acp-headless-mcp-v1.md`), which 0031-MADR calls "a gobble defect for a record of its own" (:557-560).
  1. *(Recommended)* Start the process suspended (`CREATE_SUSPENDED` through `SysProcAttr.CreationFlags`), assign it to the job
     through `os.Process.WithHandle`, then resume its thread by a thread snapshot, as acp-go-sdk2 does
     (`internal/proctree/tree_windows.go:25-136@v1.38.0`) and goose (`crates/goose/src/agents/platform_extensions/developer/shell_process.rs:127-152@c546eaa1cd`).
     Cost: about 80 lines ported, since acp-go-sdk2's package is internal; a Windows test that a child started at once is in the job;
     a dated note on 0002-PLAN Phase 8's sub-bullet and on 0031-MADR.
  2. Ask acp-go-sdk2 to export its proctree and take it. Cost: a change and a tag in another repository first; a version bump here.
  3. As built, the race accepted. Cost: none to build; an early grandchild escapes the job and survives gobble.
* **Q3. The session of the tree's top process on Unix (R6)**: the tool under B on Linux, the supervisor elsewhere.
  1. *(Recommended)* A new session (`Setsid`): the tree has no controlling terminal, so a tool that opens `/dev/tty` fails at once
     rather than being stopped by SIGTTIN as a background group until its timeout (grok-build's reason,
     `crates/codegen/xai-tty-utils/src/lib.rs:85-87@2bdd1d6a63`). Cost: a command that needs the terminal (a `sudo` or `ssh` password
     prompt) fails rather than waits; a test of a `/dev/tty` reader in chat mode and in `gobble acp`.
  2. A new group in gobble's session (`Setpgid`), as today. Cost: none new; a `/dev/tty` reader in chat mode stops until its timeout,
     continued at the ladder by R62.
  3. `Setsid` in chat mode only, `Setpgid` elsewhere. Cost: two behaviours to test; little gain, since `gobble acp` usually has no
     terminal.
* **Q4. Members left once the tool's leader has exited (R7).** Covers the shell and an MCP server alike.
  1. *(Recommended)* One ladder at every end: at a cancel or a timeout, and at a normal end too, the ladder runner sends SIGTERM and
     SIGCONT to the group (R62), waits while live members remain (R67's listing; `kern.proc.pgrp` works on darwin, probe), up to the
     grace, then SIGKILLs the group, as Kilo releases a group after its leader exits
     (`packages/core/src/cross-spawn-spawner.ts:467-482@6d09546fb0`) and as the code's comment intends (`tool/builtin/shell.go:114-115`).
     Cost: a dated note closing 0037-MADR's item; a call whose leftover child ignores SIGTERM waits up to 3 s more; `nohup x &` ends
     with its command, which is X2's ground; one group listing per end; two tests and their plants.
  2. At a cancel or a timeout only; a normal end keeps SIGTERM once (0076's former recommendation). Cost: a SIGTERM-ignoring child of
     a command that ended normally runs on, unwatched once the ladder runner has reaped the leader.
  3. As built; 0037-MADR stands. Cost: nothing to build; F1 and F2 remain.
* **Q5. A process that left the group (R8).** Put for B and A, where no Linux supervisor runs. Record pass 3 folded pass 2's option 2,
  a Linux subreaper, into Q0's option C (R63), since it needs a supervisor on Linux; if Q0 rules C, the subreaper takes Q5's Linux
  part for live trees, and Q5 rules only what the next start does. Every option below works under B.
  1. *(Recommended)* On Linux, at each tree's end and after its ladder, the ladder runner lists `/proc` for live processes whose
     environment carries the tree's token (Q13 option 1), excluding every supervisor the registry names; opens each with
     `unix.PidfdOpen`; re-reads its token and start time after the open, so the handle is proven to be that process; and SIGKILLs it
     through `unix.PidfdSendSignal`, so no signal reaches a reused pid. On macOS no environment can be read (probe), so an escaper is
     out of reach, live and at the next start, and the record says so in the docs. Cost: about 40 lines; one read of each of the
     user's processes' `environ` per tree end (not measured); Linux 5.3 or later, otherwise report only; a daemon a command started on
     purpose ends with it on Linux, which is X2's ground; an escaper that cleared its environment, and every macOS escaper, runs on.
  2. On Linux, the same scan at each tree's end, report only: one warn line names each live process holding the tree's token, by pid
     and command; nothing is signalled. Cost: about 30 lines; the same `environ` reads as option 1;
     no pidfd and no Linux 5.3 floor; a daemon started on purpose is named, not ended; every escaper runs on until the user acts;
     macOS as option 1.
  3. Out of scope, documented with R21. Cost: none; escapers run on unseen on both.
* **Q6. The client terminal after a cancel or a timeout (R9).** The process is the client's; gobble can ask, not kill.
  1. *(Recommended)* Every terminal request made after the cancel or the timeout, on whichever path (the kill, the exit wait, the
     output read, the release), is bounded by `killGrace`: an unanswered kill gives "the client's terminal did not stop the command";
     the release is still sent, bounded; the call returns, within three `killGrace`s, 9 s, at most (R64 counts it). Cost:
     `tool/builtin/shell.go` only, about 30 lines, two tests with a client that never answers, on a fake clock; the command may run on
     in the client; no model calls.
  2. Bound only the requests the stop path makes (0076's Q216 option 1 as written). Cost: about 20 lines; a cancel during a normal
     exit's output read still waits on the client.
  3. As built. Cost: none; a silent client holds the call until the connection ends.
* **Q7. An MCP call blocked writing to a server that stopped reading (R11).**
  1. *(Recommended)* `mcpTool.Run` arms `context.AfterFunc` on the call's context (its cancel or its timeout); if `CallTool` has not
     returned `killGrace` later, it stops the server. On Unix the stop closes the server's stdin first: closing a pipe's write end
     wakes a write blocked on it on Linux and macOS (probe), so the blocked write fails and `CallTool` returns; the server then stops by
     R13. On Windows the stop terminates the server's job first, so the server's exit breaks the pipe and the write fails whatever
     `CancelIoEx` does (`internal/poll/fd_windows.go:565-579`), and closes stdin after. The server's next use is as after any server
     exit. Cost: about 40 lines in `mcpclient`, the Windows order among them; every other call on that server fails with it; a test
     with a non-reading server and a request larger than the pipe, per OS; no model calls.
  2. `mcpTool.Run` runs `CallTool` on a goroutine it leaves at the cancel. Cost: about 20 lines; a leaked goroutine and a held
     `writeMu` until the server stops; the connection stays wedged for other calls.
  3. An issue against the go-sdk for a context-aware write, nothing local. Cost: none here; the case stays open until a release.
* **Q8. A `Run` that has not returned after its turn's cancel (R15).**
  1. *(Recommended)* Bound each kind at its source, and leave the loop as built: a shell's `Run` returns once its ladder ends (R26), or
     once R58 has ended a stubborn supervisor; a terminal's by Q6; an MCP call's by Q7; a file tool blocked on a hung mount waits and
     is shown stuck (Q20, R64). Cost: no change to `agent`; 0076's R447 (`stopping` while a run is tracked) holds, since the turn still
     waits; a hung-mount call still holds its turn and a root's next prompt until the system call returns.
  2. The loop leaves the call `killGrace` plus `waitDelay` after the cancel, with the result "cancelled: <tool> had not stopped and was
     left running", the registry keeping it as stuck (0076's former Q215 option 1). Cost: `agent.runTool` on a goroutine it can leave;
     `ToolEnd` before `Run` returns (a new event, or a change of meaning, an exported `agent` change); a left write or edit can land
     after the turn, outside the history; 0076's R447 then turns `interrupted` while the tool runs, so Amendment 41 needs a change;
     about 100 lines.
  3. As built. Cost: none; a stuck terminal or MCP write holds its turn without bound.
* **Q9. The supervisor cannot be started, or the binary at the path is another version (R17).** The protocol's `ready` line carries
  the build id (R57), so a mismatch is always seen.
  1. *(Recommended)* gobble runs a binary that cannot change under it: on macOS, at its first supervised tree it hard-links its own
     executable into its run directory (Q22) under the name `gobble` (R61), the same inode, so an update by rename (go-selfupdate-lib
     `selfupdate/replace_unix.go:56@v1.26.3`) does not reach it and the code signature, which belongs to the file's contents, is
     unchanged; under C, Linux execs `/proc/self/exe`. If the link fails (another volume), gobble runs the path and the `ready` line's
     build id decides. A start that fails, or a mismatch, runs the tool directly, as today, with one warn line per session, its
     registry entry marked unsupervised. Cost: about 30 lines; one link per gobble process, removed with its run directory; a
     mismatched run has today's guarantees only.
  2. The path and the build id only: a mismatch runs the tool directly, marked unsupervised, one warn line per session. Cost: about 15
     lines; after an update on macOS, every tree loses crash cleanup until gobble restarts.
  3. Refuse the call with an error result naming the cause. Cost: about 10 lines; after an update on macOS, every command fails until
     gobble restarts.
* **Q10. The supervisor ends while its tool may still run (R18)**: an end with no `exit` line (R57), or R58's SIGKILL. The tool's
  leader re-parents to `launchd` (or `init`), which may reap it at any moment.
  1. *(Recommended)* gobble proves the tool's leader by the pid and start time of the `started` line, re-checked at once before each
     signal, and runs the ladder on the group only while the proof holds; otherwise one warn line, and the entry is kept for the
     start-up scan. Cost: about 40 lines and per-OS start-time reads; the signals are by number to a process gobble is not the parent
     of: between a re-check and its signal the leader can be reaped and the group emptied, and its number reused, a window of two
     system calls that the re-check narrows and does not close; no model calls.
  2. One warn line; the entry kept for the start-up scan; nothing signalled. Cost: about 10 lines; no window; the tree runs on until
     the next start.
  3. Nothing. Cost: none; the tree is orphaned unseen.
* **Q11. How a tool and a stdio MCP server reach their session's scope (R24; the review's M8).** Servers start outside any tool call,
  so the carrier must reach `mcpclient` too.
  1. *(Recommended)* An interface declared in `tool`, carried by a field on `tool.Env` (`tool/tool.go:148-164`) for tools and by a
     field on `mcpclient.Options` for servers, which `acpserver` sets to the owning root's scope; a nil field registers nothing, as
     today. Cost: exported, additive API changes with their docs: the interface and the field in the stable `tool` package, the
     field in the beta `mcpclient`; additive, so compatible under either tier (`make apidiff` is a no-op below v1.0.0,
     `Makefile:320-326`, and the latest tag is `v0.12.0`, so no gate reports it); any SDK tool or SDK host that starts a process can register it.
  2. Internal only: `agent` puts the scope in the call's context from an internal package, and `acpserver` passes it to `mcpclient`
     through an internal option. Cost: no exported change; an SDK tool or SDK `mcpclient` user never registers; a hidden dependency
     through the context.
  3. One process-wide registry whose entries carry a session label: an exported string on `tool.Env` and on `mcpclient.Options`;
     per-session views, R29's and R30's `StopAll` and R25's latch filter by label, and a minion's runs are found through 0076's
     session links at each view and each close. Cost: two smaller exported changes; R23's tree becomes a walk over the links at each
     use.
* **Q12. The exit set (R31).**
  1. *(Recommended)* `Agent.Close` runs first, as today (`acpserver/serve.go:48`), and starts every scope's `StopAll` (R30); then the
     process-wide registry starts `StopAll` on whatever remains and waits up to `killGrace` plus `waitDelay` on its channel; R32
     covers a second signal. Windows closes the jobs. Cost: about 50 lines in `internal/procreg` and `internal/cli`; an exit up to
     `closeWait` plus 5 s, 10 s, when a turn and a tree are both stubborn; a test per OS, on order, not time.
  2. `StopAll` with no wait: gobble exits at once and each tree's death mechanism finishes it. Cost: about 20 lines; a script that runs
     gobble and then another command may meet the tree for up to 3 s; on Linux under B a member beyond the leader that ignores SIGTERM
     survives, since `Pdeathsig` reaches the leader only.
  3. No exit set: the death mechanisms do all. Cost: none to build; as option 2, and the views' exit report has no hook (Q19).
* **Q13. The next start: what a dead gobble left that nothing ended live (R34, R42, R47, R50).** The residue under B: on Linux, a
  crashed gobble's members beyond the leader, its leaders whose set-user-ID or file-capability exec cleared `Pdeathsig` (with their
  groups), and its escapers; on macOS, the trees of supervisors killed with gobble (`killall -9
  gobble`, R61) or that failed to start (Q9); both, a tree whose ladder runner died inside its grace.
  1. *(Recommended)* Each tree gets a random token in its environment, beside the session markers (`tool/builtin/shell.go:43`; the
     token's key joins `markerKeys`, so a nested gobble's tools carry their own), and an entry in a ledger: one directory per gobble
     process under the state directory's `runs/`, owner-only, made lazily at the first tree (Q22), holding a lock file and one JSON
     file per live tree, written whole to a temporary name and renamed: a format version (an entry of another version is one that
     does not parse, Q17's; it is never migrated), the token, the group id, the leader's pid
     and start time, the supervisor's where one runs, the kind, the title, the session, and on Linux the pid namespace. At a later
     start, for a gone owner (R44): a tree whose leader and members are proven gone (no process in the group; on Linux, no process
     holding the token) is deleted with no line; a group is proven ours when its leader is alive with the recorded start time, or, on
     Linux, when a member holds the token (a cleared leader's `environ` cannot be read, so its start time proves it); Linux signals each proven member through `PidfdOpen` and `PidfdSendSignal` after re-reading
     its token or start time on the handle; macOS, which has no pidfd and no environment read, proves only a live leader by its start
     time and signals the group by number at once after the re-check (the window of Q10's option 1); each signal is SIGTERM, then
     SIGKILL `killGrace` later after a second proof. A process of another user, a ledger from another pid namespace, and a live group
     that cannot be proven are reported, never signalled. One warn line per kill and per report, and one start-up line. Cost: a small
     file write at each tree's start and end; about 250 lines; tests on Linux and macOS with their own marker keys, as the fleet's
     tests may signal only their own processes; no model calls.
  2. The same ledger, report only: nothing signalled at the next start; proven-gone entries deleted with no line. Cost: about 180
     lines; the residue runs on until the user acts.
  3. No ledger and no sweep. Cost: none to build; the residue runs on unseen; Q15, Q17 and Q22 fall away, and R44 and R46 with them.
* **Q14. A group signal refused on macOS (R41).** On macOS a group signal fails with `EPERM` when the group holds only its zombie
  leader (probe), as well as, by codex's reading, when a member belongs to another user. R67 handles the first.
  1. *(Recommended)* On `EPERM`, list the group (`kern.proc.pgrp`), drop zombies; none left is success (R67); otherwise signal each
     remaining member of gobble's own user by pid after re-checking its group and start time at once, and name the rest in one warn
     line, as codex retries per member on macOS (`utils/pty/src/process_group.rs:163-210@88eff82bd7`). Cost: about 40 lines in the
     ladder; each per-member signal is by number to a process that is not the ladder runner's child, so a member that exits and whose
     pid is reused between the re-check and the signal can be hit, a window of two system calls; a darwin test that drives a fake
     signaller, since a fixture of another user is not available.
  2. On `EPERM`, list and drop zombies; none left is success; otherwise one warn line naming the members; no per-member signal. Cost:
     about 20 lines; no window; members gobble could signal, if macOS skipped them, run on until the user acts.
  3. As built: the error is ignored. Cost: none; the refusal is unseen, and an empty group cannot be told from a refused one.
* **Q15. When the start-up scan runs (R43).**
  1. *(Recommended)* In chat, print mode and `gobble acp` only, on a goroutine that does not hold start-up; a scan still running at
     exit is cancelled. Cost: about 20 lines; the warn lines can come after the first prompt; other subcommands never scan.
  2. The same, holding start-up until the scan ends. Cost: up to 3 s at start when a group must be SIGKILLed.
  3. No automatic scan: a `gobble cleanup` command. Cost: a command and its docs; the residue stays until the user runs it.
* **Q16. Folded at record pass 3: decided as R44.** `internal/filelock`'s lock is dropped by the kernel at any death of its holder,
  and Q22's options 1 and 2 lock the run directory before renaming it into `runs/`, so pass 2's option 1 was a fact, not a choice. Its
  options 2 (the owner's pid and start time, a second mechanism for the same fact) and 3 (the pid alone, which needed a lock anyway)
  are not put.
* **Q17. A ledger failure (R45): a corrupt or unreadable ledger, an unwritable state directory, a process table that cannot be read,
  or a tree whose ledger entry cannot be written.** Pass 2's Q17 and Q18, merged at record pass 3. When the entry is written is R46's.
  The owner's ruling asks that runs be identified, so no option is silent.
  1. *(Recommended)* Warn and keep going. One warn line names the file or the cause. An entry that does not parse is skipped and the
     rest are swept; a directory none of whose entries parse is renamed aside once and never read again; an unwritable state
     directory turns the ledger off for this process; an unreadable process table makes the sweep report only; a tree whose entry
     cannot be written runs, with one warn line per session, and the registry marks it unrecorded. The live
     mechanisms still cover every tree. Cost: about 50 lines and a test per case; an unrecorded tree is covered live, not by a later
     scan.
  2. Warn and remove. As option 1, except that an entry or a directory that does not parse is deleted after its warn line rather than
     set aside. Cost: about 40 lines; the record of a live orphan in a corrupt entry is gone after that one line, so no later start can
     find it.
  3. Fail closed. A tree whose entry cannot be written is stopped and its call fails with an error result naming the cause; a ledger
     that does not parse, an unwritable state directory or an unreadable process table stops gobble's start with an error naming it,
     until the user acts. Cost: about 20 lines; a full disk fails every command, and a corrupt file stops gobble until it is removed.
* **Q18. Merged into Q17 at record pass 3.** Its preamble, when the entry is written, is decided as R46.
* **Q19. The live list and the exit report (R48).**
  1. *(Recommended)* `/usage` and `_gobble/usage` list each live tool run of the session and its minions, as text lines: the tool,
     the title, its age and its state, `running`, `stopping` or `stuck`, as codex lists running commands (`/ps`,
     `tui/src/slash_command.rs:134-135@88eff82bd7`). At the exit set's start, one line per live tree names it and its pid, as opencode
     does at shutdown ("child <pid> running: <cmd>", `packages/util/src/cross-spawn-spawner.ts:421-424@b79bab9157`). Cost: about 60
     lines; text only, so `acpext`'s `UsageResult` (`acpext/types.go:227`) is unchanged; `session/prompt`'s `/usage` is refused during
     a turn (0076's R391), so a root's own live runs show through `_gobble/usage` or the exit report then; no model calls.
  2. A new `/ps` command and an `_gobble/ps` method. Cost: an `acpext` change and its tag before the root uses it; a new command's
     docs; no model calls.
  3. The log only. Cost: about 10 lines; the user reads logs to find a run.
* **Q20. The stuck warning, and whether the model is told (R49).** When a run is `stuck` is R64's.
  1. *(Recommended)* One warn line names the session, the tool, the title, its age and the time since the cancel; Q19's views show
     it; 0076's R419 expiry warning and its `<minions>` list name a stuck call of a `stopping` run. The model is not told. Cost: about
     40 lines and two tests, on a fake clock; no model calls.
  2. The warn line only. Cost: about 15 lines; nothing in the views.
  3. Option 1, and the expired run's report to the parent's model also says "its <tool> call `<title>` had not stopped". Cost: option
     1 and a few tokens in each such report; the model may run the stuck command again or wait on it.
* **Q21. Which binary runs the supervisor, and how it is dispatched (R59; the review's M3).** `tool/builtin` and `mcpclient` are
  public ("Stability: beta"), so an SDK host's `os.Executable` is its own program; the test binaries of every package that runs tools
  have no supervisor mode; and an older gobble on disk parses whatever it is given through Kong, where `chat` is
  `default:"withargs"` (`internal/cli/root.go:7`), so stray words become a prompt.
  1. *(Recommended)* A host opt-in, in the repository's own `ServeStdioIfAsked` shape (`mcpclient/mcptest/mcptest.go:267-281`): an
     exported `supervise.IfAsked()` in a new public package, `tool/supervise`, tier beta (`Stability: beta` in its `doc.go`), whose
     only export is the hook and whose code is in `internal/proctree`, where the process-wide "the host called it" flag lives. It
     cannot be `internal/`, since SDK hosts must call it; it is not in `tool/builtin`, so an SDK host using `mcpclient` alone need not
     import the built-in tools; it is not in the stable `tool`, the tool contract, which a process-wide dispatch is not part of. `cmd/gobble/main.go` calls it first, before `term.PrepareConsole` and `cli.Main`
     (`cmd/gobble/main.go:13-21`), which installs signal handling and opens the log (`internal/cli/main.go:55`, `:516`); it dispatches
     on an environment sentinel and returns at once without it. The supervisor's argv carries one unknown flag first, so a binary
     that ignores the sentinel refuses it at Kong's parse (as Kong refuses `--bogus`, `internal/cli/loginjson_test.go:679`; a test
     pins it for the default command), before any model call, and writes its error to the supervisor's stderr, which is gobble's log
     (R57); no `ready` line follows, so Q9's path runs the tool directly. `tool/builtin` and `mcpclient` supervise only once the
     process has called the hook; otherwise the tool runs directly, marked unsupervised. Each test package that runs tools calls it
     from `TestMain`. Cost: about 40 lines; a new beta package with one exported function and its docs, its entry in 0004-MADR's package
     map and `docs/architecture.md`, and an archtest rule letting it import `internal/proctree`; a `TestMain` line in about six
     packages; an SDK host that does not call it keeps today's behaviour on macOS.
  2. Always re-exec `os.Executable` with a hidden subcommand, and rely on Q9's check. Cost: about 15 lines; an SDK host or a test
     binary runs with arguments it does not know, with whatever effect its own `main` gives them; an older gobble turns the
     subcommand's words into a prompt, a model call and its tokens per command.
  3. A separate `gobble-tool-supervise` binary. Cost: a second artifact in every release archive (0083-MADR), its install and
     signature, and a version that can drift from gobble's; magic-cli-remote 0246 S30 rejected the same for its watchdog.
* **Q22. Who writes ledger entries, and how a run directory is made (R60; the review's M4).** At gobble's death its trees may still be
  ending, under their supervisors on macOS, or under `Pdeathsig` and the sweep on Linux; gobble can then remove no entry.
  1. *(Recommended)* gobble writes every entry, so the supervisor stays free of files. Its run directory is made at the first tree
     under a temporary name, locked (R44), then renamed into `runs/` under a name of the owner's pid and start time, so no scanner sees
     an unlocked live directory and `gobble --version` or a completion leaves none. A scanner skips a directory whose lock is held; in
     a dead owner's directory it skips an entry whose supervisor is alive with its recorded start time (it is running its ladder),
     deletes with no line an entry proven gone (Q13), signals a proven group, reports only the unprovable, and removes the directory
     when it is empty. Cost: about 30 lines; a scanner started during a supervisor's grace leaves that entry to the next start.
  2. Each supervisor writes its own entry, holds an `flock` on it for its life and removes it at its end; scanners skip a locked
     entry; the directory is made as option 1. Cost: about 40 lines in the supervisor and one descriptor each; the supervisor needs
     the state directory and its errors; under B, Linux has no supervisor, so gobble writes there and the ledger has two writers.
  3. As drafted at pass 1: gobble writes, a scanner reports what it cannot prove, the directory is made and then locked. Cost: report
     noise after every unclean exit, and a live directory can be swept in the moment between its making and its lock.

**Consistency of the recommendations, checked at pass 2 and again at record pass 3.** Each recommended option was read against every
other and against every decided row, including the rows pass 3 added or changed (R32, R33, R35, R44, R46, R57, R61, R63, R65, R66,
R69):

* Q0.1 (B) leaves Linux with no supervisor. Every Q5 option now works with no supervisor; C's subreaper (R63) is built only under
  C. Q9.1 and Q10.1 apply where supervisors run. Q22.1 has gobble write every entry, which Linux under B needs. Q12.2's cost names
  B's Linux gap, and Q12.1 avoids it.
* Q0.1 with R3, R13, R26, R32, R33, R35, R36, R39 and R40: each names its ladder runner per OS under B, and what C changes. R32 and
  R33 name the leader whose `Pdeathsig` a set-user-ID or file-capability exec cleared, and R35 the parked thread per live tree, which
  Q0.1's cost carries.
* Q0.1 with Q13.1: the residue Q13 lists is B's, the cleared leaders included. Linux proves by token through pidfds, and a cleared
  leader, whose `environ` cannot be read, by its start time. macOS proves only a live leader, since probes show no macOS environment
  read. That is also why Q0 does not put A first.
* R66 with Q4.1 and R40: an `ESRCH` attach is the exit of a zombie the attacher has not reaped, so the group's ladder still reaches
  the original group before the reap.
* R44 with Q22.1: the directory is locked before it is renamed into `runs/`. R46 with Q17.1: the entry's time is decided, and its
  failure is Q17's.
* R61 with Q9.1: the hard link is named `gobble`. R69 with Q21.1: the sentinel is stripped; under Q21.2, which dispatches by a
  subcommand, R69 does not apply.
* Q3.1 (`Setsid`) applies to the Linux tool under B and to the supervisor elsewhere (R6). R62 covers Q3.2's stopped reader.
* Q4.1's ladder is R62's and R67's, run by the ladder runner R40 binds; Q14.1 handles the `EPERM` that R67 leaves.
* Q6.1, Q7.1 and R58 give every kind a bound. R64 counts them, Q8.1 relies on them, and Q20.1 uses R64.
* Q11.1 carries the scope to tools and servers, so R23, R25, R29 and R30 can be built. Q11.3 keeps them by labels; Q11.2 drops SDK
  hosts only.
* Q12.1 waits where R30 does not, so the two do not conflict. Q19.1's exit report hooks Q12.1's start.
* Q13.1 uses R44's lock and Q22.1's directory. Q15.1 runs it off start-up. Q17.1 keeps the live mechanisms when the ledger fails, and
  names every failure in a warn line.
* Q21.1's hook feeds R57's `ready` line and Q9's fallback. An older binary's usage error lands in the log, never in the output (R57).
* Q1.1 and Q20.1 add views and lines with no token, and Q8.1 leaves 0076's R447 intact.

No recommended option contradicts a decided row.

### Consequences

* Good, because every stop ends in a group SIGKILL after a grace that a stopped member also gets (R62), and every group signal while
  gobble lives reaches the original group, on every Unix (R40, R67).
* Good, because a crash or SIGKILL of gobble ends every macOS tree live, every Linux leader live except one whose set-user-ID or
  file-capability exec cleared `Pdeathsig`, and every Windows tree live; what Linux leaves is proven and ended at the next start by
  pidfd (Q13.1), except another user's process.
* Good, because the supervisor's process cost, about 43 ms per start and 13 MiB `phys_footprint` per live tree, is paid only on
  macOS, where no kernel mechanism exists.
* Good, because one registry carries every kind of tool run with a kind and a lifetime, so X2's jobs plug in with no change to the
  ladder, the ledger or the views.
* Good, because nothing in it costs a model call or a token unless the owner rules Q20 option 3.
* Good, because it needs no new dependency.
* Neutral, because Windows keeps its job and gains no supervisor; its remaining gap is Q2's.
* Bad, because on Linux a crashed gobble's group members beyond the leader, its cleared leaders, and escapers that cleared their
  environment, run until the next start (C closes this at about 21 ms and 8.3 MiB private per live tree), and gobble parks one OS
  thread per live tree in `waitid`.
* Bad, because the supervisor runs the whole gobble binary: the probe of a gobble-sized binary measured its start at about 43 ms on
  macOS (p90 55 ms under load at pass 3, 99 ms at pass 2) and its `phys_footprint` at 13 MiB (23 MiB resident, which counts text
  shared with gobble), most of it every linked package's initialisation, which a dispatch before `cli.Main` cannot skip.
* Bad, because a hidden mode, a pipe protocol, a host opt-in (Q21) and a version check (Q9) are new surface to test, with tests that
  kill a parent hard on the Mac host and the Linux host.
* Bad, because a macOS escaper, and a macOS group whose leader has gone, cannot be proven at all (no environment read), and a
  `/dev/tty` reader changes behaviour if Q3 takes `Setsid`.

### Confirmation

* Each decided row's test passes on the OS it is about: the Unix rows on the Linux fleet host and the Mac host, the Windows rows on the
  Windows host; and each row's plant, applied on a scratch copy, turns its test red. The PLAN records each plant's failure.
* The tests that kill a helper gobble hard use their own marker keys and their own fixtures, never a real process, as the fleet's
  tests must.
* No fixed wall-clock deadline decides a test. A test asserts an order, through a recording hook, or an observed end, such as a held
  pipe reading end of file. Timer rows (R58, R64, Q6, Q12, Q20) run on a fake clock. `go test`'s own `-timeout` is the only bound, and
  a test that hangs is a failure. New tests that wait on goroutines, timers, channels or events pass
  `env GOMAXPROCS=2 go test -race -count=50` on the Linux fleet host and the Mac host before their phase's commit (the fleet's ruling).
* The probes this record ran are repeated by the PLAN's first step on the hosts it builds on, with their output recorded there: the
  supervisor's cost as private memory, darwin's `kern.proc.pgrp`, the absent macOS environment read, a NOTE_EXIT attach on a
  confirmed zombie and on a reaped pid,
  the zombie-only group signal, and a blocked pipe write woken by a close. The PLAN adds the probes this record names and did not run:
  Kong's refusal of an unknown flag on the default command (Q21), a blocked Windows pipe write (Q7), the `/proc` scan's cost (Q5),
  and a set-user-ID or file-capability leader's cleared `Pdeathsig`, unreadable `environ` and readable start time (R33, Q13). An option resting on a probe that fails comes back to the owner.
* The PLAN's first step re-grounds every line this record cites at its HEAD.

## Pros and Cons of the Options

### A. Registry, ladder and sweep, with Linux `Pdeathsig`; no supervisor

The registry, the ladder ending in a group SIGKILL, the exit set, the ledger and the sweep; each Linux leader started with
`Pdeathsig` from one locked spawner goroutine, because the signal fires when the creating thread ends (`syscall/exec_linux.go:92-96`;
goose's spawner thread, `crates/oi-kit-agent/src/subprocess.rs:84-139@c546eaa1cd`).

* Good, because it is the least code, and it adds no process.
* Good, because it removes the cases Q9, Q10 and Q21 and Q22's supervisor half, and the rows R16, R57, R58, R59, R61, R63, R65 and
  R69 with their macOS hard-kill tests (record pass 3; R60, R62, R64, R66 and R67 stay, for gobble's own ladder and wait).
* Good, because its live group signals are as reuse-safe as a supervisor's: gobble waits for the leader without reaping it
  (`unix.Waitid` with `WNOWAIT`; `kqueue` `NOTE_EXIT`) before the group signals (R40).
* Neutral, because it costs no model call.
* Bad, because `Pdeathsig` reaches the leader only, and not a leader whose set-user-ID or file-capability exec cleared it: on Linux
  the rest of a crashed gobble's group, and such a leader's group, wait for the next start.
* Bad, because on macOS every tree a crash leaves runs until the next start, which may not come; there a live leader is proven by
  its start time and its group signalled by number after a re-check (Q13.1, Q10's window), and only a group whose leader has gone
  cannot be proven (no environment read, probe) and is only reported.
* Bad, because a locked spawner thread for the process's life is one more Go runtime subtlety to test.

### B. A, plus a supervisor per tool process on macOS only (recommended)

* Good, because it closes the gap no harness closes, macOS after a crash, at a cost paid only on macOS: about 43 ms per tree start
  and 13 MiB `phys_footprint` per live tree (Probes).
* Good, because it keeps Linux on the kernel's own mechanism at no process cost, and follows the shape the owner ruled for the fleet's
  own Go (magic-cli-remote 0246 S30: Linux by `Pdeathsig`, Windows by its job, macOS by a watchdog per child).
* Good, because reuse-safety does not depend on the supervisor: gobble on Linux and the supervisor on macOS both reap the leader only
  after the last group signal (R40).
* Neutral, because it costs no model call.
* Bad, because Linux keeps A's gap: group members beyond the leader, and a leader whose set-user-ID or file-capability exec cleared
  `Pdeathsig`, outlive a crash until the next start, where Q13 proves them by token or by the leader's start time.
* Bad, because gobble parks one OS thread per live Linux tree in its blocking `waitid(WNOWAIT)`, a stdio server's for its session.
* Bad, because there are two Unix ladder runners to test, gobble on Linux and the supervisor on macOS, though they share the ladder's
  code and the supervisor builds and can be tested on Linux too.

### C. A supervisor per tool process on every Unix

* Good, because a crash or SIGKILL of gobble ends every group member live, on both Unix systems, and on Linux a leader whose
  set-user-ID or file-capability exec cleared `Pdeathsig`, where the user may signal it.
* Good, because on Linux, as a subreaper (R63, folded into C at record pass 3), it can end processes that left the group, even with a
  cleared environment.
* Good, because one ladder runner, the supervisor, serves every Unix tree, and gobble parks no thread per tree.
* Neutral, because it costs no model call, and its reuse-safety equals B's.
* Bad, because on Linux it costs about 21 ms more per tree start and 8.3 MiB private memory per live tree, a stdio server's for its
  session's whole life, where B pays no process (Probes).
* Bad, because the supervisor itself can be killed alone (Q10) or fail to start (Q9) on Linux too, and those paths need their own
  handling there.

### D. One watchdog process per gobble process

gobble starts one helper at its first tool run, in a session of its own, holding one pipe; gobble registers each tree's group id and
start time with it over the pipe, and at end of file it runs the ladder on every registered group.

* Good, because it costs one extra process per gobble, about 8.3 MiB private on Linux and 13 MiB on macOS once (Probes), not one per
  tool run.
* Good, because the tools' start, streams and exit status are unchanged.
* Neutral, because it costs no model call.
* Bad, because after gobble's death it signals groups by number, as a process that is no tool's parent, so each group must be proven
  first, and on macOS a group whose leader has gone cannot be proven (no environment read).
* Bad, because it cannot reach a process that left the group, on either system: it is no process's parent.
* Bad, because a registration still in flight when gobble dies leaves its tree unregistered, and the watchdog is one more process that
  can itself be killed for all of them at once.

## More Information

### Probes

Throwaway Go programs and one Python call, written and run on 2026-12-10 in a scratch directory outside the repository, never
committed. Hosts: the Mac host (darwin/arm64, 10 CPUs, Darwin 27.2) and the Linux host `run-on-host --need linux` chose: WSL2 Ubuntu
24.04 on the Windows laptop (linux/amd64, 32 CPUs), at pass 2 and again at record pass 3, for the supervisor's cost and the zombie
group, since `pick-host` scored the native Linux host, which was busy, below it; the native Linux host (4 CPUs) for the facts probe.
WSL2 runs a real Linux kernel, so the signal, zombie, pidfd and memory facts carry over; start times on the 4-CPU native host may be
somewhat higher. go1.27.4 throughout, `go run`.

**The supervisor's cost.** Method: the program re-executes itself in a supervisor mode chosen by an environment variable, holding
descriptor 3 (a pipe from the parent, read for end of file) and descriptor 4 (a pipe to the parent), marking both close-on-exec. The
supervisor writes `boot` first thing in `main`, after every package's initialisation, then starts `sleep 30` in its own group and
writes `ready <pid>`. The parent times from `Start` to each line. It reads the supervisor's RSS with `ps -o rss=` 300 ms after
`ready`, and on Linux its PSS from `/proc/<pid>/smaps_rollup`. It then closes the pipe, and times until the supervisor has SIGKILLed
its group and been reaped. The baseline is a direct `sleep 30` `Start`. There were 40 runs after one warm-up run. Two builds: the
minimal program; and the same program built inside a scratch clone of gobble-cli at `cb50112`, importing `internal/cli` for its side
effects, so it links and initialises every package the gobble binary does, as a supervisor dispatched before `cli.Main` would.

**Private memory, record pass 3.** Resident size counts every resident page, the binary's text included, which gobble and every
supervisor of the same file share; proportional size splits that text with the probe's parent, the same executable, so neither is
the cost of one more supervisor. Pass 3 adds the private memory, read at the same moment as the RSS: on Linux `Private_Clean` plus
`Private_Dirty` from `/proc/<pid>/smaps_rollup`; on macOS `phys_footprint`, read from the header line of `footprint <pid>` (which
worked unprivileged for a child of the same user; `vmmap --summary` was not needed). `footprint` prints whole megabytes above
10 MB, so the macOS gobble-sized figure has that resolution. The probe's parent is the same executable as its supervisor, as gobble
is its own supervisor's, so text pages it shares are not counted as private. Every figure in the table is pass 3's, from runs of 40
after one warm-up; the Mac host carried a load average near 9 on 10 CPUs from another build, which shows in its start times, not
in memory.

| Build | Host | Binary | Start overhead over a direct child, median (p90, max) | Private per tree, median | RSS, median | PSS, median | Teardown, median |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| minimal | macOS | 1.9 MB | 15.2 ms (19.7, 22.4) | 2.9 MiB `phys_footprint` | 4.5 MiB | n/a | 1.2 ms |
| minimal | Linux | 2.0 MB | 1.1 ms (1.3, 1.6) | 1.1 MiB (clean 0, dirty 1.1) | 2.9 MiB | 2.0 MiB | 0.5 ms |
| gobble-sized | macOS | 17.9 MB | 43.2 ms (55.4, 66.5) | 13 MiB `phys_footprint` | 22.7 MiB | n/a | 1.2 ms |
| gobble-sized | Linux | 19.0 MB | 21.5 ms (24.5, 25.9) | 8.3 MiB (clean 0, dirty 8.3) | 21.3 MiB | 14.1 MiB | 1.1 ms |

Pass 2's start overheads on the same hosts were 12.1 ms (p90 20.7) and 44.1 ms (p90 99.1, max 207.7) on macOS, 1.1 ms and 19.1 ms
(p90 21.0) on Linux; its RSS and PSS agree with pass 3's. The private figure on Linux matches what pass 2's own RSS and PSS implied
(RSS = U + S and PSS = U + S/2 give U about 8 MiB). The direct child's own start was 1.7 to 1.8 ms on macOS and 0.14 to 0.15 ms on Linux (medians). The gap between the two builds is gobble's package
initialisation, which every re-exec of the gobble binary pays whatever it dispatches to; a separate small binary would cost the
minimal row, at the price Q21 option 3 names.

**The facts.**

* A goroutine blocked writing 4 MiB to a pipe whose reader never reads returns `file already closed` 52 µs (macOS) and 123 µs (Linux)
  after another goroutine closes the write end.
* A group whose only process is its exited, unreaped leader: `kill(-pgid, 0)` succeeds on Linux (the leader's state `Z`) and fails
  with `EPERM` on macOS (`p_stat` 5); after the reap both give `ESRCH`. A group with a zombie leader and a live member: `kill(-pgid,
  SIGTERM)` succeeds on both and the member ends.
* darwin `kqueue` `EVFILT_PROC` `NOTE_EXIT`, re-probed at record pass 3: a child (`true`, in its own group) is polled until
  `ps -o stat=` shows `Z` and `kern.proc.pid` gives `p_stat` 5, then attached with `EV_ADD | EV_ONESHOT`. In five trials of five,
  `Kevent` returns at once one event with `EV_ERROR` set (flags `0x4011`) and data 3, `ESRCH`; the child is still `Z` afterwards. A
  reaped pid gives the same event. A live child (`sleep 0.5`) fires at its exit, flags `0x8031`, data 0. Pass 2's "on an exited,
  unreaped child it fires at once" attached right after `Start`, before the child had exited, and saw the live case.
* darwin `unix.SysctlKinfoProcSlice("kern.proc.pgrp", pgid)` lists the group's member.
* darwin environment: for a child of the same user started with a token in its environment, `unix.SysctlRaw("kern.procargs2", pid)`
  returns 28 bytes without it; a direct `sysctl` of `{CTL_KERN, KERN_PROCARGS2, pid}` with a 1 MiB buffer returns the same 28
  bytes; `ps eww -o pid=,pgid=,command=` prints no environment.
* Linux `unix.PidfdOpen` on the probe's own pid returns a descriptor.

### Records this changes

* **0076-MADR Amendment 41** ([0076-MADR](0076-MADR-minion-sub-agents-on-any-model-over-in-process-acp.md)): by the owner's split
  ruling, its tool-process rows move here and it keeps pointers. The mapping:

  | 0076 row or case | Here |
  | :--- | :--- |
  | R450, Q213 (scope) | R1 (the mechanics, decided), R2 and Q1 (the views and stuck runs) |
  | R451 (a cancelled shell command) | R26 |
  | R452, Q214 (members outliving the leader) | R7, Q4, R62, R67; the review's case C folded in |
  | R453, Q215 (a `Run` not returned) | R15, Q8, R58 |
  | R454, Q216 (the client terminal) | R9, Q6; the review's case I folded in |
  | R455 (an MCP call) | R10 (decided), R11 and Q7 (the blocked write it missed), R12 |
  | R456 (Windows jobs) | R4, R5 and Q2 |
  | R457, Q217 (identification and views) | R48, R49, R64, Q19, Q20 |
  | R458, Q218 (Unix orphans, pid reuse) | Q0, R33, R34, R42, R47, R50, Q13; the review's case G as R43 to R46, Q15, Q17 and Q22 (pass 2's Q16 is R44 and its Q18 is in Q17 since record pass 3); case H as R40 |
  | R462 (background commands) | R21 |
  | R463, Q219 (where built) | R56 |
  | the review's B1 and case A (the exit set) | R31, R32, Q12 |
  | the review's B4 and case F (MCP write) | R11, Q7 |
  | the review's case B (escapers) | R8, Q5, R63 |

  The minion rows, R446 to R449, R459 to R461, R464 and R465, and the review's cases D and E, stay in Amendment 41. Two of this
  record's options touch its rows: Q8 option 2 would end R447's `stopping` early, and Q20 names a stuck call in R419's expiry warning
  and the `<minions>` list.
* **This record's pass 1 review** (its blockers and missing cases, scratch files of the coordinator's session): B1 → R16, R57; B2 →
  R57, R54, R13; B3 → R58; B4 → Q21 (R59); B5 → F10, Q0; B6 → R32, R33, Confirmation; M1 → R57; M2 → R58; M3 → Q21; M4 → Q22; M5 →
  R61; M6 → R62; M7 → R63; M8 → Q11; M9 → R64.
* **0037-MADR** ([0037-MADR](0037-MADR-hardening-integrity-and-performance.md)): its "noted and not taken" item at `:390` gets a dated
  note pointing to Q4's ruling.
* **0005-MADR X2** ([0005-MADR](0005-MADR-v1-feature-scope.md)): X2's own MADR builds its jobs on this registry, a job being a `Kind`
  with the lifetime `session`; this record adds no job and no tool.
* **0002-PLAN Phase 8 and 0031-MADR**: a dated note on decision 2's sub-bullet and on 0031-MADR's finding if Q2 rules option 1 (the
  Windows race closed; decision 2 itself, the kill-on-close job, stands).
* **0018-MADR D17**: unchanged; the MCP stop's timings hold and reach the supervisor as arguments (R13, R54).
* **API and `acpext`**: Q11 option 1 adds an exported interface and field to the stable `tool` (`tool.Env`) and a field to the beta
  `mcpclient.Options`, all additive; Q21 option 1 adds a new beta package, `tool/supervise`, exporting `IfAsked`, with its entry in
  0004-MADR's package map and an archtest rule. No gate reports either before v1.0.0: `make apidiff` is a no-op below it
  (`Makefile:320-326`), and the latest tag is `v0.12.0`. Q19 option 1 changes only the text of `/usage` and `_gobble/usage`, not `acpext`; Q19
  option 2 would add an `acpext` method, tagged before the root uses it. No `acpext` change is recommended.
* **Follow-ups, not rows**: the as-built tests `TestBashTimeoutStopsTheTree` and `TestBashCancel` (`tool/builtin/shell_test.go:90`,
  `:96`, `:125`), `TestStopLeavesNoOrphan` (`mcpclient/proc_test.go:126`, `:138`) and `proctree`'s `gone` (`internal/proctree/tree_test.go:70-79`)
  decide by elapsed time; no decided row here rests on them, and their rewrite to the order-and-end-of-file shape is a follow-up.
  R22's `models.json` command is another.
* **Docs, in the same phase as the code**: `docs/architecture.md` (the spawner, the supervisor, the registry, the ledger), the user
  guides that describe `/usage` and stopping a command, the SDK docs of the hook (Q21), and what macOS cannot reach (Q5, Q13).

### Sources

* The coordinator's report, `docs/reports/0004-REPORT-tool-process-management-across-agent-harnesses.md` in the coordinator
  repository, dated 2026-12-10: the comparison of seven harnesses and gobble by mechanism, the best mechanism for each problem, its
  mapping to Go, and the candidate design with its alternatives A, B and C, recommending B. Every upstream citation here is one it
  verified.
* Its three research files, `research-procs-codex-grok.md`, `research-procs-opencode-kilo.md` and `research-procs-goose-qwen-pi.md`,
  scratch files of the coordinator's session, not committed.
* 0076 Amendment 41's pass 2 open rows and their missing-case review, and this record's pass 1 review, scratch files of the same
  session.
* magic-cli-remote `docs/decisions/0246-MADR-take-provider-auth-types-from-the-sdk-auth-contract-in-one-cut-over.md` at `19b91e6f`,
  row S30 and its record passes 3 and 4: the decided, unbuilt watchdog per child, macOS-only.
* The probes above.

### Facts from the sources that did not hold

* 0076's R455, "An MCP call is never a stuck tool run": the request is written before the call awaits, and the write blocks on a full
  pipe past the cancel (F5).
* 0076's Q218 option 1, the macOS environment read "through `KERN_PROCARGS2` through `golang.org/x/sys/unix`, already required": `x/sys`
  `v0.49.0` has no such constant, and on Darwin 27.2 neither `kern.procargs2` nor `ps eww` returns another process's environment
  (probes). The report's "whether it resolves by name is not verified" is settled: it resolves, and gives no environment.
* The report's "Sending the sweep before `Wait` reaps the leader is not possible through `os/exec`": a process can be waited for
  without being reaped, `waitid` with `WNOWAIT` on Linux and `kqueue` `NOTE_EXIT` on darwin, both in `x/sys`, before `cmd.Wait` reaps
  it. R40 pins the order.
* 0076's table, "a file tool … blocked in one system call (a FIFO, …)": a FIFO does not block a read (R14); a hung mount still can.
* 0076's table, the shell row's "At a close, `Agent.Close`: as a cancel": `Agent.Close` cancels minion turns only
  (`acpserver/minion.go:201`); a root's turn ends with the connection (F8).
* This record's pass 1, corrected at pass 2:
  * R16's "resets that signal's disposition and raises it on itself": `signal.Reset` restores the runtime's handler, under which a
    raised SIGQUIT, SIGABRT or SIGSEGV dumps a goroutine stack and exits 2, and SIGUSR1 or SIGPIPE is ignored (R16, R57).
  * R39's "an unreaped child's `os.Process` … cannot reach a reused pid", stated for every Unix: true on Linux through the pidfd;
    on darwin `Signal` races `Wait` (Go issue 13987).
  * F10's and the outcome's reading of magic-cli-remote 0246 S30 as C's shape: it is B's.
  * Q4's "waits while live members remain", read by a group signal of 0: a zombie leader keeps it true on Linux, and makes it fail
    with `EPERM` on macOS (R67).
  * Q14's premise that `EPERM` means another user's member: on macOS a zombie-only group gives it too.
  * Q19's `UsageResult` at `acpext/methods.go:22`: that line is `MethodUsage`; the type is at `acpext/types.go:227`.
  * The review's "an attach on a child that has already exited may fail with ESRCH": an exited, unreaped child fires at once; only a
    reaped pid gives `ESRCH`, as an `EV_ERROR` event (R66). *(Withdrawn at record pass 3: the review was right. Pass 2's probe
    attached before the child had exited; a confirmed zombie gives `ESRCH`, as an `EV_ERROR` event, as a reaped pid does (Probes,
    R66).)*
* This record's pass 2, corrected at record pass 3:
  * Its supervisor memory, 20 MiB resident (14 MiB proportional) on Linux and 23 MiB resident on macOS per live tree, and Q0's
    "80 MiB resident, 57 MiB proportional" for four stdio servers: resident and proportional sizes count text shared with gobble.
    Private memory is 8.3 MiB on Linux and 13 MiB `phys_footprint` on macOS; four servers hold about 33 MiB on Linux under C.
  * Q0's "what C adds over B, exactly": it left out a leader whose set-user-ID or file-capability exec clears `Pdeathsig`, and
    B's parked thread per live Linux tree; it said "on Linux nothing per tree".
  * A's cost, "a group whose leader has gone cannot be proven on macOS", read as every macOS crash orphan: a live leader is proven at
    the next start by its start time; only a leaderless group is report-only.
  * The "fires at once on an exited, unreaped child" kqueue fact, above.
  * "`apidiff` reports" Q11's and Q21's exported changes: it is a no-op below v1.0.0.

### The PLAN

Not written: the owner asked for the MADR only. Once the cases are ruled and this record accepted, its PLAN takes this number and
slug, re-grounds the cited lines, repeats and extends the probes first, maps one test to each decided row, and states each phase's
exit: no blocker, every row tested, every plant caught.
