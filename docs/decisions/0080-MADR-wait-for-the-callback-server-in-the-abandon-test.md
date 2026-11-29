---
status: accepted
date: 2026-11-29
decision-makers: repository owner
consulted: "gobble at `4749f8f`; go-llmprovider-sdk `v1.35.0` (gobble's pin, `go.mod:16`) from the module cache; CI run 46301467556's failed `validate (macos-15)` log; a scratch probe of the Go 1.27.4 runtime's stack dump"
informed: none
---
<!-- markdownlint-disable MD013 MD024 MD033 MD036 MD060 -->

# Wait, bounded, for the sign-in's callback server in the abandon test

Associated PLAN: [0080-PLAN-wait-for-the-callback-server-in-the-abandon-test.md](0080-PLAN-wait-for-the-callback-server-in-the-abandon-test.md)

*(2026-11-29: accepted, and the PLAN approved, on the owner's ruling, quoted exactly with its label: **"Fix the test first, then tag
(Recommended)"**. The option's text: "Small record: wait (bounded) for the callback server to appear instead of one check; red-first with a
plant, gate, your commit, green CI, then the tag. Avoids the flake hitting the tag's own CI run." The ruling is both the decision and the
build approval. Every row below is decided or out of scope; none is open.)*

## Context and Problem Statement

CI run 46301467556 failed on `validate (macos-15)` under `make race`, at `4749f8f`:

```text
--- FAIL: TestAuthenticateAbandonedLeavesNothing (5.08s)
    authreal_test.go:351: 0 callback servers while the sign-in runs, 0 before it: the test holds nothing
    pair.go:64: acptest: a connection or its handlers did not stop within 5s of its pipe closing
```

The test (`acpserver/authreal_test.go:334-373`, added by `b78503d` on 2026-11-16 under
[0051-PLAN-sign-in-through-acp-elicitation-on-the-sdk-auth-contract.md](0051-PLAN-sign-in-through-acp-elicitation-on-the-sdk-auth-contract.md)
P6) reads `callbackServers()` once, as soon as the client's script sees the `open_url` elicitation (`:345-352`). This record finds why that
one read can count 0 while the sign-in runs, and fixes the test. Line numbers are `4749f8f`'s, and the SDK's are `v1.35.0`'s.

### Findings

* **F1. The test's guard.** `callbackServers` (`acpserver/authreal_test.go:316-325`) counts `serveCallbackListeners.func1` in a dump of
  every goroutine's stack (`runtime.Stack(buf, true)`, a 4 MiB buffer). The test takes `before` (`:335`), starts a browser sign-in whose
  client hangs on its form (`:337-344`), waits for that form (`:345-349`), and fails at once if the count is not above `before`
  (`:350-352`): "the test holds nothing". After the abandon it polls for the frame to go (`:368`, `waitUntil`: 2 ms polls, 5 s,
  `acpserver/authsignin_test.go:126-134`).
* **F2. The SDK starts the server before it opens the URL.** `runBrowserLogin` binds the listeners (`llmprovider/auth/oauth_loopback.go:225`),
  calls `serveCallbackListeners` (`:233`), and only then hands the authorize URL to `openURL` from a goroutine of its own (`:240-244`).
  `serveCallbackListeners` starts each server with a `go` statement whose closure takes arguments, `go func(srv *http.Server, ln
  net.Listener) { … }(server, listener)` (`:616-624`). The `openURL` the sign-in engine passes emits the `open_url` step
  (`internal/signinflow/signinflow.go:454-461`), which gobble relays to the client as the elicitation the test waits for.
* **F3. The window: until the scheduler first runs that goroutine, the frame the test counts is not in the dump.** A `go` statement whose
  function takes arguments is compiled to a wrapper, `serveCallbackListeners.gowrap1`, that calls the closure. A goroutine that has been
  created but not yet run shows only the wrapper; once it runs, the dump shows `serveCallbackListeners.func1` (the wrapper frame is then
  elided). Measured on this Mac with Go 1.27.4, a scratch program shaped as F2 (`<scratch>/g-flake-cb/probe/main.go`, `GOMAXPROCS(1)`,
  the dump taken right after the `go` statement and again 50 ms later), plain and under `-race` (through `run-heavy`), the same each way:

  ```text
  == before the goroutine runs: func1=0 gowrap1=1
  goroutine 6 [runnable]:
  main.serveCallbackListeners.gowrap1()
  == after it runs: func1=1 gowrap1=0
  ```

  So the goroutine exists, and the listener is bound, when the elicitation goes out, but the frame appears only when the goroutine is first
  scheduled. Nothing orders that before the relay's elicitation reaches the client and the client's script closes `ready`: on a loaded
  runner under `-race`, the single read at `:350` can land in the window. That is the CI failure: `0 … 0 before it`.
* **F4. The `pair.go:64` line is a consequence.** `t.Fatalf` at `:351` returns before `cancel()` (`:353`), so the client's hanging form is
  never cancelled and acptest's cleanup waits its 5 s for the handler (the mechanism of
  [0077-MADR-clean-up-test-temp-folders-and-clear-the-follow-ups.md](0077-MADR-clean-up-test-temp-folders-and-clear-the-follow-ups.md)
  F13). The test's 5.08 s is that wait.
* **F5. The abandon-side poll is sound once the presence check has seen the frame.** An absence check that ran while the server goroutine
  was still unscheduled would see neither name and pass early; after the presence poll has seen `func1`, the goroutine has run, so `:368`
  sees it go only when it ends.
* **F6. The same class elsewhere in the module.** `git grep` at `4749f8f` over every `.go` file of the repository (both modules) for
  `runtime.Stack`, `runtime.NumGoroutine`, `pprof.Lookup`, `callbackServers()` and `noRelayGoroutines` finds two stack readers:
  * `callbackServers` (this test): one presence read (`:350`, F3's race) and one absence poll (`:368`, F5).
  * `noRelayGoroutines` (`acpserver/authsignin_test.go:595-614`): an absence check, already polled (2 ms, 5 s), for
    `(*relay).start.func`. The relay's goroutines are started as `go func() {` with no arguments (`acpserver/authsignin.go:225`, `:403`),
    so their first frame is the closure itself, with no wrapper window; and it runs after `authenticate` has answered, when the relay has
    waited for them. Not the same race.
  * The listener checks of `llm/provider` (`listensSince`, `llm/provider/listens_test.go:23-31`, and the dial in `callbackBrowser`,
    `llm/provider/signin_test.go:539-572`) read a socket, which `browserEndpoint` binds synchronously before `openURL` runs (F2, `:225`);
    the kernel queues a dial before `Accept`. No window.
  * The other "the test holds nothing" guards (`acpserver/authconsent_test.go:70`, `authreal_test.go:561`, `:650`, `:653`,
    `authsignin_test.go:1450`, `internal/cli/staleresolver_test.go:20`, `llm/provider/signinrun_test.go:180`) read values set
    synchronously before they are read, not goroutines or stacks.

  So `:350` is the only check of its class with the race.
* **F7. The comment's citation is stale.** `callbackServers`' comment cites `v1.31.0`'s `oauth_loopback.go:530`; at the pin, `v1.35.0`,
  the `go` statement is `:616`, and the comment does not say the frame appears only once the goroutine runs.

## Decision Drivers

* The owner's ruling: a bounded wait for the callback server to appear, instead of one check, before the tag.
* The guard keeps its meaning: a run in which no callback server ever appears still fails, with the same message.
* The abandon-side check is not widened (it stays `waitUntil`'s 2 ms and 5 s).
* No production change: gobble and the SDK do what they should (F2); only the test's read is racy.

## Considered Options

* **A. Poll, bounded, for the frame to appear** (the owner's ruling).
* **B. Count the wrapper frame too** (`serveCallbackListeners.gowrap1` or `.func1`), with one read.
* **C. Retry the test, or skip it under `-race`.**

## Decision Outcome

Chosen option: "A", because it is the owner's ruling, it keeps the guard's meaning (no frame within the bound fails as before), and it
waits on the observable fact the test already names, the server's own frame, rather than on a compiler's wrapper naming.

### State table

| Row | Condition | Status | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- | :--- |
| R1 | The `open_url` elicitation reaches the client before the scheduler first runs the SDK's callback-server goroutine (F3; the CI failure) | decided | the test reads `callbackServers()` every 2 ms, for up to 5 s (`waitUntil`'s bounds), until the count is above `before`, then goes on to the abandon. A helper of the test file, `callbackServersAbove(before int) int`, returns the last count read | `TestAuthenticateAbandonedLeavesNothing` against the reproduction: a scratch clone at the phase's base whose SDK is a scratch copy of `v1.35.0` with each server goroutine started 300 ms late (by `time.AfterFunc`, the closure unchanged, so its frame is still `serveCallbackListeners.func1` once it runs). Red at the base: `authreal_test.go:351: 0 callback servers while the sign-in runs, 0 before it: the test holds nothing`; green with the fix | FP1: the single read restored in the fixed test (`callbackServersAbove(before)` back to `callbackServers()`): the reproduction fails with R1's red line |
| R2 | No callback server appears within the bound (gobble stops starting one for this sign-in, or the SDK's closure is renamed) | decided | after 5 s the test fails with the same message as today, `%d callback servers while the sign-in runs, %d before it: the test holds nothing` | the reproduction with the delay set to 8 s, past the bound: the test fails with that line, at about 5 s after the form | none: R2's test is itself the guard seen failing on a broken input |
| R3 | The frame is already there at the first read (the usual case) | decided | the first read passes; no wait | the test on the unmodified SDK, `-race -count=200` on this Mac (`run-heavy`) and on the Linux machine (`run-on-host --need linux --race`): 200 of 200 each | none: R1's plant covers the read |
| R4 | The abandon-side check (`:368`) | decided | unchanged: `waitUntil` for `callbackServers() <= before`, 2 ms, 5 s. Not widened. After R1's poll it can no longer pass on a not-yet-run goroutine (F5) | the same runs | none: unchanged code |
| R5 | Other checks of the same class in the module (F6) | decided | none has the race; no change | F6's search, recorded | none |
| R6 | The `pair.go:64` line that follows a failure at this check (F4) | out of scope | a consequence of the failure, not its cause; cancelling before the fatal is a change to the test's failure path that no ruling names. Recorded as follow-up FU1 | none | none |
| R7 | The SDK's order (server goroutine started, then `openURL`) | out of scope | correct as it is: the listener is bound and the goroutine exists before the step; no SDK or gobble production change | none | none |
| R8 | `callbackServers`' comment and the test's comment (F7) | decided | the comment cites the pin, `v1.35.0` `oauth_loopback.go:616`, and says the frame appears once the goroutine first runs, hence the poll; the test's comment says the frame must appear, polled, while the sign-in runs | docs rows | none: comments |

*The plants.* The change is the test's own synchronisation, so no production line can turn it red; as with
[0077-MADR-clean-up-test-temp-folders-and-clear-the-follow-ups.md](0077-MADR-clean-up-test-temp-folders-and-clear-the-follow-ups.md)
T1, the window is planted instead (the reproduction, on a scratch copy of the SDK), and the plants are the test's read put back. The owner's
option text names this shape: "red-first with a plant".

### Consequences

* Good, because the flake's cause is named and measured (F3), and the fix waits on the frame the test already counts.
* Good, because the guard still fails when no server appears (R2), and the abandon check is unchanged and now sound (F5).
* Neutral, because a broken run now takes up to 5 s longer to fail at this line.
* Bad, because a failure here still drags acptest's 5 s cleanup after it (R6, FU1).

### Confirmation

The PLAN's gates: R1's red at the base and green with the fix under the reproduction; FP1 caught; R2's 8 s run failing with the guard's line; R3's 200-run `-race` loops on
this Mac and the Linux machine; `make pre-add-check`; `go test -count=1 ./...` and `make check-test-isolation` through `run-heavy`;
`make preflight` on this Mac, the Linux machine (with race) and the Windows laptop; `check-records`, markdownlint, denyscan and the redact
dry run.

### Follow-ups

* **FU1.** `TestAuthenticateAbandonedLeavesNothing` fails at `:351` before it cancels the request, so the hanging form adds acptest's 5 s
  `pair.go:64` line to any failure there (F4). Cancelling the request before the fatal would remove the noise. Not built here.

## Pros and Cons of the Options

### A. Poll, bounded, for the frame to appear

* Good, because it waits on the server's own frame, as the abandon side already does.
* Good, because the failure message and meaning are unchanged.
* Neutral, because it reads a 4 MiB dump up to every 2 ms while it waits, as `waitUntil` at `:368` already does.

### B. Count the wrapper frame too, with one read

* Good, because it is deterministic and needs no wait.
* Bad, because it ties the test to the compiler's wrapper name (`gowrap1`), a toolchain detail, and to whether the closure takes
  arguments.
* Bad, because it is not the owner's ruling.

### C. Retry the test, or skip it under `-race`

* Bad, because it hides the race rather than fixing the read, and skipping under `-race` drops the guard where it matters; a workaround.

## More Information

### Evidence index

| Claim | Source |
| :--- | :--- |
| The failure | `<scratch>/coord/ci-gobble-4749f8f-failed.txt:11-15` (CI run 46301467556, `validate (macos-15)`, `make race`) |
| The test and its guard | `acpserver/authreal_test.go:316-325`, `:334-373`; `acpserver/authsignin_test.go:126-134` |
| The SDK's order | go-llmprovider-sdk `v1.35.0` `llmprovider/auth/oauth_loopback.go:223-244`, `:608-633`; `internal/signinflow/signinflow.go:436-461` |
| The wrapper window | `<scratch>/g-flake-cb/probe/main.go`; `plain.log`, `race.log` beside it |
| The same-class search | F6's `git grep` at `4749f8f`; `acpserver/authsignin_test.go:595-614`; `acpserver/authsignin.go:225`, `:403`; `llm/provider/listens_test.go:11-31` |
| The reproduction, red, green and plants | 0080-PLAN's execution record |
