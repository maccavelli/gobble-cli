#!/usr/bin/env python3
"""Survey gobble's test code for wall-clock sites (0095-MADR R37, R13, R39).

Decided by docs/decisions/0095-MADR-wall-clock-free-tests.md and built in
docs/decisions/0095-PLAN-wall-clock-free-tests.md, P0 steps 2 and 4. A port of
the coordinator's read-only survey of 2026-12-26.

Usage:
  python3 scripts/wallclock_survey.py [--root DIR] [--files PATH ...] [--md OUT.md] [--tsv OUT.tsv]
                                      [--classes CLASSES.json] [--check]

The scan covers every _test.go file and every .go file of a package whose
directory name ends in "test" (acptest, mcptest, ...). A site is one line that
holds any of:

  * time.Sleep, After, AfterFunc, NewTimer, NewTicker, Tick, Since, Until;
    context.WithTimeout, WithDeadline, WithTimeoutCause, WithDeadlineCause;
    t.Deadline(); time.Now().Add(
  * R13: a string literal that is a Go duration ("1500ms"), or that runs a
    child's sleep ("sleep", "sleep 30", "Start-Sleep")
  * a comparison site listed in EXTRA (found by a hand search)

Each site takes its class from CLASSES, keyed by (file, enclosing function,
whitespace-normalised line text) and, where one key holds sites of more than
one class, by its occurrence in that function: never by line number (R37).
A site no entry names falls to the rules in default_class, and a site no rule
covers is UNREVIEWED.

Classes (0095-MADR F2): A, D, B-risk, B-ok, C, F, N, I, P, X, and UNREVIEWED.

R39: a T1 (synctest) test holds no socket, OS pipe or process. The survey
flags httptest, net, exec and os.Pipe in every function that holds a
synctest bubble, and in every planned T1 site's test, through its callers and
the package helpers it calls (to depth 3). A flag in a function that holds a
bubble today is a violation; a flag on a planned T1 site is listed for
re-mapping.

Re-check (R7, R8, R11): an X site the scan does not find inside a bubble, and a
C site whose own select case fails the test, are listed for reading.

Output: the totals by class on stdout, then the R39 flags and the re-check
list; --md writes the full survey and --tsv one row per site.

--check exits 1 when a file in scope holds an A, D, B-risk, B-ok or UNREVIEWED
site that KEEP does not hold, an EXTRA site is missing or ambiguous, or a
function with a bubble is flagged under R39 (0095-PLAN gate G6). Without
--check the exit status is 0 unless the run itself fails (2).
"""

from __future__ import annotations

import argparse
import collections
import json
import os
import re
import sys
from dataclasses import dataclass, field

SITE = re.compile(
    r"time\.(Sleep|After|AfterFunc|NewTimer|NewTicker|Tick|Since|Until)\b"
    r"|context\.With(Timeout|Deadline)(Cause)?\b"
    r"|t\.Deadline\(\)"
    r"|time\.Now\(\)\.Add\("
)
DUR = re.compile(
    r"(\d+(?:\.\d+)?)\s*\*\s*time\.(Nanosecond|Microsecond|Millisecond|Second|Minute|Hour)"
    r"|time\.(Nanosecond|Microsecond|Millisecond|Second|Minute|Hour)\b"
)
UNIT = {"Nanosecond": 1e-9, "Microsecond": 1e-6, "Millisecond": 1e-3, "Second": 1.0, "Minute": 60.0, "Hour": 3600.0}
FAILS = re.compile(r"t\.(Fatal|Fatalf|Error|Errorf|FailNow|Fail)\b|\bpanic\(|\bfatal\(|Fatalf?\(")
STRDUR = re.compile(r"^(?:\d+(?:\.\d+)?(?:ns|us|µs|ms|s|m|h))+$")
CHILD_SLEEP = re.compile(r"(?:^|[\s;&|(])(?:sleep|Start-Sleep)(?:\s|$)", re.I)
FIXTURE = re.compile(
    r"Expires|exp[ :=]|Add\(-|LastGoodAt|FetchedAt|SetDeadline|Format\(|Truncate|Unix\(\)|Logf|Fatalf|Errorf"
)
REC = re.compile(r"\b(\d{4})-(?:MADR|PLAN)")
SUF = re.compile(r"_(\d{4})(?:_|\b)")
REAL_IO = re.compile(r"\bhttptest\.|\bnet\.|\bexec\.|\bos\.Pipe\(")
CALL = re.compile(r"\b([A-Za-z_]\w*)\(")
ORDER = ["A", "D", "B-risk", "B-ok", "C", "F", "N", "I", "P", "X", "UNREVIEWED"]
GATED = {"A", "D", "B-risk", "B-ok", "UNREVIEWED"}
MEANING = {
    "A": "a window, or an upper bound close to the normal path, decides pass or fail",
    "D": "a production timer asserted on the real clock",
    "B-risk": "a safety timer under 10 s",
    "B-ok": "a safety timer of 10 s or more",
    "C": "a hang guard, a poll interval, or a deadline whose outcome is fixed",
    "F": "fixture latency that cannot fail a healthy run",
    "N": "time used as data",
    "I": "TestMain build-directory infrastructure",
    "P": "the pty, conpty and conhost probe harnesses (manual, not CI)",
    "X": "inside a synctest bubble",
    "UNREVIEWED": "no entry and no rule: classify by hand",
}
LB = "long bound (acpserver defectBound=20s precedent) or none + go test -timeout"
ST = "synctest.Test (in-memory fixture)"
CALL_DEPTH = 3

# The probe harnesses (0095-MADR R12): Makefile probe-* targets, not CI or preflight.
PROBE_FILES = frozenset(
    {
        "cmd/gobble/conpty_windows_test.go",
        "internal/cli/conpty_windows_test.go",
        "internal/cli/pty_unix_test.go",
        "internal/cli/editor/conhost_windows_test.go",
    }
)

# Comparison sites the token scan does not list (a duration compared with a
# bound): (file, unique text in that file, class, waits for, seam, size, note).
EXTRA = [
    ("internal/cli/term/consolein_test.go", "d := r.at.Sub(start); d >= MarkWait", "D",
     "read returns before MarkWait (upper bound)", ST, "S", ""),
    ("internal/cli/term/consolein_test.go", "d := got.at.Sub(start); d < MarkWait {", "D",
     "read waits at least MarkWait (lower bound)", ST, "S", "lower bound"),
    ("internal/cli/term/consolein_test.go", "d < 100*time.Millisecond || d >= 500*time.Millisecond", "D",
     "end of input in [100ms, 500ms)", ST, "S", "HIGH: 500ms upper bound"),
    ("internal/cli/modeldatarun_test.go", "c != ExitOK || to.Sub(from) >= 2*time.Second", "A",
     "exit < 2s after input end vs modelDataExitWait 5s", "modelDataExitWait=hour", "S", ""),
    ("internal/cli/modeldatatty_unix_test.go", "c != ExitOK || to.Sub(from) >= 2*time.Second", "A",
     "exit < 2s after Ctrl+D", "modelDataExitWait=hour", "S", ""),
    ("acpserver/minion_0076_test.go", "took := heeds.endedAt.Sub(start); took > 2*time.Second", "A",
     "m2 cancelled <= 2s vs closeWait 5s", "setCloseWait(time.Hour) (existing var) so the wrong path hangs; "
     "go test -timeout guards", "S", ""),
    ("llm/provider/signinrun_test.go", "string(authcontract.FailureCanceled) || took > 2*time.Second", "B-risk",
     "cancel within 2s, stall forever", LB, "S", ""),
    ("tool/builtin/read_test.go", "o.took > 100*time.Millisecond", "A",
     "FIFO refused <= 100ms", "read-path hook proving no blocking open", "S", ""),
]

# Sites the PLAN maps to T1 whose seam text does not say synctest: (file, function).
T1_PLANNED = frozenset(
    {
        ("internal/fsx/regular_retry_test.go", "TestReadRegularFileRetryLoop"),
        ("internal/fsx/write_windows_test.go", "TestReplaceFileGivesUp"),
    }
)

# Sites a ruling keeps for now, by (file, function, text): --check passes them.
KEEP: frozenset[tuple[str, str, str]] = frozenset()

CW = "setCloseWait(time.Hour) (existing var) so the wrong path hangs; go test -timeout guards"

# The hand classes (0095-MADR F2), keyed by (file, function, text, occurrence or None):
# (class, waits for, seam, size, note).
CLASSES: list[tuple] = [
    ('acpclient/acptest/cleanup_test.go', 'TestCleanupWaitsForHandlers', 'case <-time.After(5 * time.Second):', None,
     ('B-risk', 'update handler entered', LB, 'S', '')),
    ('acpclient/acptest/cleanup_test.go', 'TestCleanupWaitsForHandlers', 'if d := time.Since(start); d > 2*time.Second {', None,
     ('D', 'cleanup returns within 2s with closeTimeout=300ms', 'synctest.Test (in-memory fixture) or clock seam in acptest Cleanup', 'S', 'upper bound on real timer')),
    ('acpclient/acptest/pair.go', 'Connect', 'ctx, cancel := context.WithTimeout(context.Background(), closeTimeout)', None,
     ('B-risk', 'connections stop within closeTimeout (5s) in t.Cleanup', LB, 'S', 'shared helper: every acptest pair')),
    ('acpclient/acptest/pair_test.go', 'TestConnectRecordsNotifications', 'ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)', None,
     ('B-risk', 'Recorder.Wait 7 frames', LB, 'S', '')),
    ('acpclient/close_test.go', 'TestCloseAbandonsAStuckAgent', 'if d := time.Since(start); d > 2*time.Second {', None,
     ('D', 'SDK abandons stuck agent: took <= 2s, message says bound is 2s', 'bound lives in acp-go-sdk2 agentproc: SDK seam or synctest.Test (in-memory fixture)', 'M', 'HIGH: threshold equals the bound it names')),
    ('acpclient/close_test.go', 'TestCloseBoundedWhenAHandlerHangs', 'if d := time.Since(start); d > 2*time.Second {', None,
     ('D', 'Close bounded: took <= 2s with closeTimeout 300ms', 'synctest.Test (in-memory fixture) (acpclient over io.Pipe) or new clock seam on closeTimeout', 'M', '')),
    ('acpclient/close_test.go', 'TestCloseWaitsForHandlers', 'time.Sleep(300 * time.Millisecond)', None,
     ('A', 'handler sleeps 300ms; Close must wait (vs closeTimeout 5s)', 'release channel; assert Close blocked until release', 'S', 'low risk')),
    ('acpclient/close_test.go', 'handled', 'case <-time.After(5 * time.Second):', None,
     ('B-risk', 'handler entered (wrapper handled, 2 callers)', LB, 'S', '')),
    ('acpclient/conn_test.go', 'TestBlockedUpdatesArriveInOrder', 'case <-time.After(300 * time.Millisecond):', None,
     ('A', 'prompt must not return within 300ms while updates held', 'hook: signal when Prompt is parked on held updates', 'S', '')),
    ('acpclient/conn_test.go', 'TestCancel', 'case <-time.After(5 * time.Second):', None,
     ('B-risk', 'turn ends after session/cancel', LB, 'S', '')),
    ('acpclient/conn_test.go', 'waitFor', 'deadline := time.Now().Add(5 * time.Second)', None,
     ('B-risk', 'waitFor wrapper, 5s (1 caller)', LB, 'S', '')),
    ('acpclient/conn_test.go', 'waitFor', 'time.Sleep(5 * time.Millisecond)', None,
     ('C', 'poll interval of waitFor', '', '', '')),
    ('acpserver/agent_test.go', 'Stream', 'time.Sleep(300 * time.Millisecond)', None,
     ('A', 'fake model sleeps 300ms after cancel (slow stop)', 'release channel', 'S', 'pairs with :359')),
    ('acpserver/agent_test.go', 'TestCloseWaitsForTurn', 'if took := time.Since(start); took > 2*time.Second {', None,
     ('A', 'session/close took <= 2s, not closeWait (5s)', CW, 'S', '')),
    ('acpserver/agent_test.go', 'TestServeClosesConnection', 'case <-time.After(5 * time.Second):', None,
     ('B-risk', 'Serve returns after ctx end', LB, 'S', '')),
    ('acpserver/agent_test.go', 'TestSession', 'ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)', None,
     ('B-risk', 'Recorder.Wait 13 frames', LB, 'S', '')),
    ('acpserver/agent_test.go', 'served', 'case <-time.After(5 * time.Second):', None,
     ('B-risk', 'Serve returns after input closes (wrapper served)', LB, 'S', '')),
    ('acpserver/authreal_test.go', 'TestAuthenticateAbandonedLeavesNothing', 'case <-time.After(5 * time.Second):', 0,
     ('B-risk', 'open_url elicitation', LB, 'S', '')),
    ('acpserver/authreal_test.go', 'TestAuthenticateAbandonedLeavesNothing', 'case <-time.After(5 * time.Second):', 1,
     ('B-risk', 'abandoned run ended', LB, 'S', '')),
    ('acpserver/authreal_test.go', 'TestAuthenticateCancelledDuringListingStoresNothing', 'case <-time.After(5 * time.Second):', None,
     ('B-risk', 'fixture listing waits for cancel or 5s', 'block on req ctx only', 'S', '')),
    ('acpserver/authreal_test.go', 'TestAuthenticateSharesAuthJSON', 'case <-time.After(5 * time.Second):', None,
     ('B-risk', 'other writer finished', LB, 'S', '')),
    ('acpserver/authreal_test.go', 'TestStartSignInPlanFailureLeavesAuthJSON', 'case <-time.After(5 * time.Second):', None,
     ('B-risk', 'fixture listing waits for cancel or 5s', 'block on req ctx only', 'S', '')),
    ('acpserver/authreal_test.go', 'callbackServersAbove', 'for end := time.Now().Add(5 * time.Second); n <= before && time.Now().Before(end); n = callbackServers() {', None,
     ('B-risk', 'callback server goroutine appears (5s poll, caller checks)', LB, 'S', '')),
    ('acpserver/authreal_test.go', 'callbackServersAbove', 'time.Sleep(2 * time.Millisecond)', None,
     ('C', 'poll interval', '', '', '')),
    ('acpserver/authreal_test.go', 'otherWriter', 'case <-time.After(3 * time.Second): // a locked save is waiting for us by now', None,
     ('A', 'otherWriter assumes a locked save waits within 3s', 'hook in auth lock wait (filelock retry notify)', 'M', 'ordering by sleep; false-pass')),
    ('acpserver/authsignin_test.go', 'TestAuthenticateGolden', 'ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)', None,
     ('B-risk', 'Recorder.Wait 8', LB, 'S', '')),
    ('acpserver/authsignin_test.go', 'TestAuthenticateRelayEndsItsFormWithoutTheSDK', 'case <-time.After(5 * time.Second):', 0,
     ('B-risk', 'run started', LB, 'S', '')),
    ('acpserver/authsignin_test.go', 'TestAuthenticateRelayEndsItsFormWithoutTheSDK', 'case <-time.After(5 * time.Second):', 1,
     ('B-risk', 'authenticate answered', LB, 'S', '')),
    ('acpserver/authsignin_test.go', 'TestAuthenticateShownStepAcknowledged', 'case <-time.After(100 * time.Millisecond):', None,
     ('A', 'authenticate must not answer within 100ms after accept', 'assert done not ready after run(0) sync point (non-blocking)', 'S', '')),
    ('acpserver/authsignin_test.go', 'TestAuthenticateWithCancelPending', 'ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)', None,
     ('B-risk', 'session/new while elicitation waits', LB, 'S', '')),
    ('acpserver/authsignin_test.go', 'noRelayGoroutines', 'for end := time.Now().Add(5 * time.Second); ; time.Sleep(2 * time.Millisecond) {', None,
     ('B-risk', 'noRelayGoroutines 5s poll', LB, 'S', '')),
    ('acpserver/authsignin_test.go', 'result', 'case <-time.After(5 * time.Second):', None,
     ('B-risk', 'siEnv.result wrapper 5s (~24 callers)', LB, 'S', '')),
    ('acpserver/authsignin_test.go', 'waitUntil', 'for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(2 * time.Millisecond) {', None,
     ('B-risk', 'waitUntil wrapper 5s (19 callers)', LB, 'S', '')),
    ('acpserver/builddir_0077_test.go', 'TestRemoveBuildDir_0077', 'case <-time.After(5 * time.Second):', None,
     ('B-risk', 'removeBuildDir stops after 20ms window', LB, 'S', '')),
    ('acpserver/builddir_test.go', 'removeBuildDir', 'deadline := time.Now().Add(window)', None,
     ('I', 'TestMain build-dir removal retry window', '', '', '')),
    ('acpserver/builddir_test.go', 'removeBuildDir', 'time.Sleep(pause)', None,
     ('I', 'TestMain build-dir removal pause', '', '', '')),
    ('acpserver/clientexit_0089_test.go', 'clientExitDeaf', 'ctx, cancel := context.WithTimeout(context.WithoutCancel(t.Context()), printCloseWait)', None,
     ('C', "models print mode's 2s close wait; result ignored", '', '', '')),
    ('acpserver/compactupdate_test.go', 'cancelWhenAsked', 'case <-time.After(10 * time.Second):', None,
     ('B-ok', '', '', '', '')),
    ('acpserver/discover_test.go', 'RoundTrip', 'case <-time.After(200 * time.Millisecond):', None,
     ('F', 'models endpoint 200ms latency', '', '', '')),
    ('acpserver/discover_test.go', 'discover', 'case <-time.After(d.delay):', None,
     ('F', 'discovery delay 50-100ms so the call must wait', 'gate channel', 'S', '')),
    ('acpserver/discover_test.go', 'discover', 'time.Sleep(d.lag)', None,
     ('F', 'blocked discovery lags 100ms after cancel (Close must wait)', 'gate channel', 'S', '')),
    ('acpserver/failedentry_test.go', 'waitNotice', 'timeout := time.After(10 * time.Second)', None,
     ('B-ok', '', '', '', '')),
    ('acpserver/handin_test.go', 'TestModelDataRefreshCost_0072', 'time.Sleep(10 * time.Millisecond)', None,
     ('A', 'GC frees document within 20x10ms', 'loop GC until released, no count bound (go test -timeout)', 'S', '')),
    ('acpserver/mcp_test.go', 'TestStartupWait', 'if d := time.Since(begin); d > 1200*time.Millisecond {', None,
     ('D', 'first prompt <= 1.2s with StartupWait 200ms, server delayed 1500ms', 'gate the fixture server (mcptest EnvDelay -> held until released) so the prompt answering while held proves it', 'M', '')),
    ('acpserver/minion_0076_test.go', 'connectConcurrent', 'ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)', None,
     ('B-risk', 'connectConcurrent cleanup 5s', LB, 'S', '')),
    ('acpserver/minion_0076_test.go', 'linkClosedAgentClosed', 'if took := time.Since(start); err != nil || took > 2*time.Second {', None,
     ('A', 'Agent.Close <= 2s vs closeWait 5s', CW, 'S', '')),
    ('acpserver/minion_0076_test.go', 'linkClosedRootClosedWhileOpening', 'for deadline := time.Now().Add(5 * time.Second); (f.session(f.root.id) != nil || f.holdsMinions()) && time.Now().Before(deadline); {', None,
     ('B-risk', '5s poll, then proceeds without failing', LB, 'S', 'on expiry the test continues out of order')),
    ('acpserver/minion_0076_test.go', 'linkClosedRootClosedWhileOpening', 'time.Sleep(10 * time.Millisecond)', None,
     ('C', 'poll interval', '', '', '')),
    ('acpserver/minion_0076_test.go', 'linkClosedTurnEndedBeforeLog', 'if took := time.Since(start); err != nil || took > 2*time.Second {', None,
     ('A', 'root close <= 2s vs closeWait 5s', CW, 'S', '')),
    ('acpserver/minion_0076_test.go', 'linkClosedTurnNotReleased', 'case <-time.After(30 * time.Second):', None,
     ('B-ok', '', '', '', '')),
    ('acpserver/minion_0076_test.go', 'standIn', 'case <-time.After(time.Millisecond):', None,
     ('C', 'poll interval with quit', '', '', '')),
    ('acpserver/minion_0076_test.go', 'standIn', 'deadline := time.Now().Add(defectBound)', None,
     ('B-ok', '', '', '', '')),
    ('acpserver/minion_0076_test.go', 'standIn', 'time.Sleep(time.Millisecond)', None,
     ('C', 'poll interval', '', '', '')),
    ('acpserver/minionask_0076_test.go', 'questionLateAlways', 'case <-time.After(2 * time.Second):', None,
     ('B-risk', 'fixture client waits for withdrawal or 2s; test asserts withdrawn', 'block on ctx only', 'S', '')),
    ('acpserver/minionask_0076_test.go', 'questionOneAtATime', 'case <-time.After(2 * time.Second):', None,
     ('A', 'second question must not reach client within 2s', 'after waitAsked the second is provably held at the gate: non-blocking check', 'S', '')),
    ('acpserver/minionask_0076_test.go', 'waitAsked', 'for end := time.Now().Add(5 * time.Second); gate.waiting.Load() == 0; time.Sleep(time.Millisecond) {', None,
     ('B-risk', 'waitAsked 5s poll', LB, 'S', '')),
    ('acpserver/minionbg3_0076_test.go', 'awaitEnd', 'end := time.Now().Add(20 * time.Second)', None,
     ('B-ok', '', '', '', '')),
    ('acpserver/minionbg3_0076_test.go', 'lifecycleExpiryFreesSlot', 'for end := time.Now().Add(30 * time.Second); !started && time.Now().Before(end); {', None,
     ('B-ok', '', '', '', '')),
    ('acpserver/minionbg3_0076_test.go', 'lifecycleExpiryFreesSlot', 'for end := time.Now().Add(30 * time.Second); second == "" && time.Now().Before(end); {', None,
     ('B-ok', '', '', '', '')),
    ('acpserver/minionbg3_0076_test.go', 'lifecycleExpiryFreesSlot', 'time.Sleep(50 * time.Microsecond)', None,
     ('C', 'spin interval', '', '', '')),
    ('acpserver/minionbg_0076_test.go', 'deafBound', 'timer := time.AfterFunc(20*time.Second, func() { hit.Store(true); rel() })', None,
     ('B-ok', '', '', '', '')),
    ('acpserver/minionbg_0076_test.go', 'spin', 'time.Sleep(50 * time.Microsecond)', None,
     ('C', 'spin, no deadline', '', '', '')),
    ('acpserver/minionbg_0076_test.go', 'untracked', 'end := time.Now().Add(20 * time.Second)', None,
     ('B-ok', '', '', '', '')),
    ('acpserver/minionbg_0076_test.go', 'waitsFor', 'time.Sleep(50 * time.Microsecond)', None,
     ('C', 'spin, no deadline', '', '', '')),
    ('acpserver/minionclose_0089_test.go', 'closeSpawnRaces', "time.Sleep(2 * time.Millisecond) // past sync.Mutex's 1 ms hand-off bound: it decides no result", None,
     ('C', '2ms scheduling nudge; comment: decides no result', '', '', '')),
    ('acpserver/minionentries_0076_test.go', 'rollUpCancelWaits', 'case <-time.After(300 * time.Millisecond):', None,
     ('A', 'run must not end within 300ms while turn unreleased', 'non-blocking check after held.cancelled sync point', 'S', '')),
    ('acpserver/minionentries_0076_test.go', 'waitCostUpdates', 'for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(5 * time.Millisecond) {', None,
     ('B-risk', 'waitCostUpdates 5s poll', LB, 'S', '')),
    ('acpserver/minionentries_0076_test.go', 'waitRun', 'case <-time.After(10 * time.Second):', None,
     ('B-ok', '', '', '', '')),
    ('acpserver/minionlifecycle_0089_test.go', 'stoppedDeaf', 'time.Sleep(closeWait)', None,
     ('X', 'stoppedDeaf: every caller inside synctest.Test', '', '', 'verified callers 345,393,452,516')),
    ('acpserver/minionmcpstop_0089_test.go', 'callReturned', 'case <-time.After(defectBound):', None,
     ('B-ok', '', '', '', '')),
    ('acpserver/minionperm_0076_test.go', 'awaitRequests', 'for deadline := time.Now().Add(5 * time.Second); len(reqs) == 0 && time.Now().Before(deadline); reqs = f.script(sid).Requests() {', None,
     ('B-risk', 'awaitRequests 5s poll', LB, 'S', '')),
    ('acpserver/minionperm_0076_test.go', 'awaitRequests', 'time.Sleep(10 * time.Millisecond)', None,
     ('C', 'poll interval', '', '', '')),
    ('acpserver/minionrun_0076_test.go', 'Run', 'time.Sleep(s.pause)', None,
     ('D', 'stepper tool pauses 600ms past progressEvery 250ms; want exactly 2 updates', 'synctest around the fallback run, or clock seam on prompt.go progress AfterFunc', 'M', '')),
    ('acpserver/minionrun_0076_test.go', 'TestMinionBackground_0076', 'for deadline := time.Now().Add(5 * time.Second); len(reqs) == 0 && time.Now().Before(deadline); reqs = f.script("s2").Requests() {', None,
     ('B-risk', '5s poll for request', LB, 'S', '')),
    ('acpserver/minionrun_0076_test.go', 'TestMinionBackground_0076', 'time.Sleep(10 * time.Millisecond)', None,
     ('C', 'poll interval', '', '', '')),
    ('acpserver/minionrun_0076_test.go', 'TestMinionParentSwitch_0076', 'for deadline := time.Now().Add(5 * time.Second); len(reqs) == 0 && time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {', None,
     ('B-risk', '5s poll, returns without failing', LB, 'S', '')),
    ('acpserver/minionrun_0076_test.go', 'TestMinionProgressAfterEnd_0076', 'case <-time.After(5 * time.Second):', None,
     ('B-risk', 'initialize answered', LB, 'S', '')),
    ('acpserver/minionrun_0076_test.go', 'TestMinionProgressAfterEnd_0076', 'time.Sleep(2 * progressEvery)', None,
     ('D', 'sleep 2*progressEvery, then no update after endProgress', 'synctest.Test (in-memory fixture) (updates over a conn)', 'S', '')),
    ('acpserver/minionrun_0076_test.go', 'TestMinionProviderRefusals_0076', 'ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)', None,
     ('B-risk', 'Start ctx 5s', LB, 'S', '')),
    ('acpserver/minionshare_0076_test.go', 'TestMinionSharesMCP_0076', 'for deadline := time.Now().Add(5 * time.Second); !called.Load(); time.Sleep(5 * time.Millisecond) {', None,
     ('B-risk', 'MCP call reached server, 5s', LB, 'S', '')),
    ('acpserver/minionshare_0076_test.go', 'eventually', 'for deadline := time.Now().Add(15 * time.Second); time.Now().Before(deadline); time.Sleep(5 * time.Millisecond) {', None,
     ('B-ok', 'eventually 15s', '', '', '')),
    ('acpserver/minionshare_0076_test.go', 'waitClosed', 'case <-time.After(10 * time.Second):', None,
     ('B-ok', '', '', '', '')),
    ('acpserver/minionshare_0076_test.go', 'waitRequests', 'for deadline := time.Now().Add(5 * time.Second); len(reqs) < n && time.Now().Before(deadline); reqs = f.script(sid).Requests() {', None,
     ('B-risk', 'waitRequests 5s poll', LB, 'S', '')),
    ('acpserver/minionshare_0076_test.go', 'waitRequests', 'time.Sleep(10 * time.Millisecond)', None,
     ('C', 'poll interval', '', '', '')),
    ('acpserver/minionshare_0076_test.go', 'waitWaiting', 'for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(5 * time.Millisecond) {', None,
     ('B-risk', 'waitWaiting 5s poll', LB, 'S', '')),
    ('acpserver/miniontask_0089_test.go', 'runOuterCancelReachesTurn', 'timer := time.AfterFunc(defectBound, release) // only a defect leaves the call held this long', None,
     ('B-ok', '', '', '', '')),
    ('acpserver/miniontask_0089_test.go', 'runPanicAfterCancel', 'end := time.Now().Add(defectBound)', None,
     ('B-ok', '', '', '', '')),
    ('acpserver/prompt_test.go', 'TestCancelBlockedBash', 'case <-time.After(5 * time.Second):', None,
     ('B-risk', 'turn ends after cancel', LB, 'S', '')),
    ('acpserver/prompt_test.go', 'TestCancelBlockedBash', 'deadline := time.Now().Add(5 * time.Second)', None,
     ('B-risk', 'bash started, 5s', LB, 'S', '')),
    ('acpserver/prompt_test.go', 'TestCancelBlockedBash', 'if d := time.Since(start); d > 5*time.Second {', None,
     ('B-risk', 'cancel took <= 5s (bash sleeps 30s)', LB, 'S', 'duplicate of :440')),
    ('acpserver/prompt_test.go', 'TestCancelBlockedBash', 'time.Sleep(10 * time.Millisecond)', None,
     ('C', 'poll interval', '', '', '')),
    ('acpserver/prompt_test.go', 'TestOnePromptAtATime', 'deadline := time.Now().Add(5 * time.Second)', None,
     ('B-risk', '5s poll, proceeds without failing', LB, 'S', '')),
    ('acpserver/prompt_test.go', 'TestOnePromptAtATime', 'time.Sleep(10 * time.Millisecond)', None,
     ('C', 'poll interval', '', '', '')),
    ('acpserver/settings_test.go', 'TestSessionSettingsApplied', 'if d := time.Since(begin); d > 3*time.Second {', None,
     ('D', 'two prompts <= 3s with a server that answers in 5s (StartupWait)', 'gate the fixture server', 'M', '')),
    ('acpserver/stoppaths_0089_test.go', 'waitingServed', 'time.Sleep(50 * time.Microsecond)', None,
     ('X', 'waitingServed: every caller inside synctest.Test', '', '', 'verified 8 callers')),
    ('acpserver/title_test.go', 'TestTitleRace', 'if time.Since(start) > closeWait || h.titled("T") || strings.Contains(h.logs.String(), "was not named") {', None,
     ('A', 'close took < closeWait (5s)', CW, 'S', '')),
    ('acpserver/title_test.go', 'TestTitleRace', 't.Fatalf("closing: %v, logs %q", time.Since(start), h.logs.String())', None,
     ('N', 'message text', '', '', '')),
    ('acpserver/title_test.go', 'waitFor', 'for deadline := time.Now().Add(5 * time.Second); !cond(); {', None,
     ('B-risk', 'waitFor wrapper 5s (29 callers in acpserver)', LB, 'S', '')),
    ('acpserver/title_test.go', 'waitFor', 'time.Sleep(5 * time.Millisecond)', None,
     ('C', 'poll interval', '', '', '')),
    ('acpserver/waitingturn_0076_test.go', 'TestWaitingTurnInterim_0076', 'deadline = time.Now().Add(time.Minute)', None,
     ('C', 'fallback when no -timeout', '', '', '')),
    ('acpserver/waitingturn_0076_test.go', 'TestWaitingTurnInterim_0076', 'deadline, ok := t.Deadline()', None,
     ('C', 't.Deadline hang guard', '', '', '')),
    ('agent/agent_test.go', 'TestCancelDuringTool', 'if end.StopReason != agent.StopCancelled || time.Since(start) > 5*time.Second {', None,
     ('B-risk', 'cancelled within 5s; bash sleeps 30s', LB, 'S', '')),
    ('agent/agent_test.go', 'TestCancelDuringTool', 't.Fatalf("end %+v after %v", end, time.Since(start))', None,
     ('N', 'message text', '', '', '')),
    ('agent/agent_test.go', 'TestCancelDuringTool', 'time.AfterFunc(100*time.Millisecond, cancel)', None,
     ('C', 'cancel 100ms after ToolRun (trigger only)', '', '', '')),
    ('agent/agent_test.go', 'TestNoPollAfterCancel', 'time.AfterFunc(100*time.Millisecond, cancel)', None,
     ('C', 'cancel 100ms after ToolRun; tool sleeps 30s', '', '', '')),
    ('agent/cutretry_test.go', 'runTimed', 'evs = append(evs, timed{ev, time.Since(start)})', None,
     ('X', 'runTimed: every caller in synctest.Test', '', '', 'verified 8 callers')),
    ('agent/retry_test.go', 'Probe', 'p.at = append(p.at, time.Since(p.start))', None,
     ('X', 'probing.Probe: in bubble via runRetry', '', '', 'verified by caller: every probing is made inside synctest.Test')),
    ('agent/retry_test.go', 'runRetry', 'ws = append(ws, waited{ev, time.Since(start)})', None,
     ('X', 'runRetry: every caller in synctest.Test', '', '', 'verified 13 callers')),
    ('internal/auth/logins_test.go', 'TestLogins_LockRefreshHeldWithDoneContext', 'if !errors.Is(err, context.Canceled) || time.Since(start) > time.Second {', None,
     ('A', "done ctx gives error 'at once' (<= 1s)", 'synctest.Test around the held-lock call (lock wait timer is virtual), or a hook proving no wait was entered', 'S', '')),
    ('internal/auth/logins_test.go', 'TestLogins_LockRefreshHeldWithDoneContext', 't.Errorf("a held lock with a done context: %v after %s; want an error wrapping context.Canceled, at once", err, time.Since(start))', None,
     ('N', 'message text', '', '', '')),
    ('internal/auth/logins_test.go', 'TestRefreshLockSeparate', 'ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)', None,
     ('B-risk', 'Save under held refresh lock, 2s ctx', LB, 'S', '')),
    ('internal/auth/logins_test.go', 'TestRefreshLockSeparate', 'short, stop := context.WithTimeout(t.Context(), 100*time.Millisecond)', None,
     ('C', '100ms ctx on a lock held for the whole test: outcome fixed', '', '', '')),
    ('internal/auth/regular_test.go', 'TestLoadRefusesFIFO', 'case <-time.After(time.Second):', None,
     ('B-risk', 'FIFO load refused, 1s', LB, 'S', '')),
    ('internal/auth/store_windows_test.go', 'holdBriefly', 'time.Sleep(100 * time.Millisecond)', None,
     ('D', 'reader released after 100ms inside fsx replace retry window', 'synctest (fsx retry sleeps) or fsx retry hook', 'M', 'windows only')),
    ('internal/cli/acp_test.go', 'TestACPLoginOffersMenu', "e.ctx, cancel = context.WithTimeout(t.Context(), 15*time.Second) // a break that asks again ends here, not at the suite's timeout", None,
     ('B-ok', '15s ctx', '', '', '')),
    ('internal/cli/bench_test.go', 'BenchmarkLineSessionStart', 'time.Sleep(50 * time.Microsecond)', None,
     ('C', 'benchmark spin', '', '', '')),
    ('internal/cli/choice_test.go', 'TestProviderChoicesConcurrent', 'case <-time.After(5 * time.Second):', None,
     ('B-risk', "model choice did not wait for claude's listing", LB, 'S', '')),
    ('internal/cli/complete/builddir_0077_test.go', 'TestRemoveBuildDir_0077', 'case <-time.After(5 * time.Second):', None,
     ('B-risk', 'removeBuildDir stops after 20ms window', LB, 'S', '')),
    ('internal/cli/complete/builddir_test.go', 'removeBuildDir', 'deadline := time.Now().Add(window)', None,
     ('I', 'TestMain build-dir retry window', '', '', '')),
    ('internal/cli/complete/builddir_test.go', 'removeBuildDir', 'time.Sleep(pause)', None,
     ('I', 'TestMain build-dir pause', '', '', '')),
    ('internal/cli/editor/resize_test.go', 'TestReprintFramesKeepThePrompt', 'end := time.Now().Add(3 * time.Second)', None,
     ('B-risk', 'one reprint, 3s poll', ST, 'S', '')),
    ('internal/cli/editor/resize_test.go', 'TestReprintFramesKeepThePrompt', 'time.Sleep(100 * time.Millisecond)', None,
     ('A', 'sleep 100ms for first draw', ST, 'S', '')),
    ('internal/cli/editor/resize_test.go', 'TestReprintFramesKeepThePrompt', 'time.Sleep(5 * time.Millisecond)', None,
     ('C', 'poll interval', '', '', '')),
    ('internal/cli/editor/resize_test.go', 'TestReprintOnSettle', 'end := time.Now().Add(3 * time.Second)', None,
     ('B-risk', 'reprint at 43 cols, 3s poll', ST, 'S', '')),
    ('internal/cli/editor/resize_test.go', 'TestReprintOnSettle', 'time.Sleep(100 * time.Millisecond)', None,
     ('A', 'sleep 100ms for first draw before resize', ST, 'S', '')),
    ('internal/cli/editor/resize_test.go', 'TestReprintOnSettle', 'time.Sleep(5 * time.Millisecond)', None,
     ('C', 'poll interval', '', '', '')),
    ('internal/cli/editor/resize_test.go', 'TestResizesReprintOnce', 'time.Sleep(100 * time.Millisecond)', None,
     ('A', 'sleep 100ms for first draw', ST, 'S', '')),
    ('internal/cli/editor/resize_test.go', 'TestResizesReprintOnce', 'time.Sleep(40 * time.Millisecond)', None,
     ('D', 'resizes 40ms apart inside the settle period', 'synctest.Test (in-memory fixture) (editor settle timer editor.go:484)', 'S', '')),
    ('internal/cli/editor/resize_test.go', 'TestResizesReprintOnce', 'time.Sleep(600 * time.Millisecond)', None,
     ('D', '600ms past settle, then exactly 1 reprint', ST, 'S', '')),
    ('internal/cli/editor/resize_test.go', 'resizeRun', 'end := time.Now().Add(3 * time.Second)', None,
     ('B-risk', 'screen settles, 3s poll (resizeRun wait)', ST, 'S', '')),
    ('internal/cli/editor/resize_test.go', 'resizeRun', 'time.Sleep(20 * time.Millisecond)', None,
     ('A', 'typed-ahead key, 20ms, then reply: ordering by sleep', 'synctest.Test (in-memory fixture) (keyFeed channel; editor/keys_test.go precedent)', 'S', '')),
    ('internal/cli/editor/resize_test.go', 'resizeRun', 'time.Sleep(5 * time.Millisecond)', None,
     ('C', 'poll interval', '', '', '')),
    ('internal/cli/fileaccess_0092_test.go', 'noFurtherOffer', 'deadline := time.Now().Add(5 * time.Second)', None,
     ('B-risk', 'noFurtherOffer 5s (3 callers)', LB, 'S', '')),
    ('internal/cli/fileaccess_0092_test.go', 'noFurtherOffer', 'time.Sleep(5 * time.Millisecond)', None,
     ('C', 'poll interval', '', '', '')),
    ('internal/cli/firstrun_test.go', 'TestFirstRunTypeAheadDroppedBeforeRepeatedOffer', 'time.Sleep(300 * time.Millisecond)', None,
     ('A', 'provider menu shown once within 300ms', 'quiescence hook: the run is parked at the offer read', 'M', '')),
    ('internal/cli/firstrun_test.go', 'expect', 'deadline := time.Now().Add(5 * time.Second)', None,
     ('B-risk', 'expect 5s (29 callers)', LB, 'S', '')),
    ('internal/cli/firstrun_test.go', 'expect', 'time.Sleep(5 * time.Millisecond)', None,
     ('C', 'poll interval', '', '', '')),
    ('internal/cli/gated_unix_test.go', 'TestCancelableGiveUp', 'bounded, stop := context.WithTimeout(t.Context(), 3*time.Second)', None,
     ('B-risk', 'read after discard, 3s ctx', LB, 'S', '')),
    ('internal/cli/gated_unix_test.go', 'TestCancelableGiveUp', 'time.Sleep(100 * time.Millisecond)', 0,
     ('A', 'cancel 100ms after the question starts (ordering)', 'hook: GatedOptions/read-start signal', 'S', '')),
    ('internal/cli/gated_unix_test.go', 'TestCancelableGiveUp', 'time.Sleep(100 * time.Millisecond)', 1,
     ('A', '100ms between writes so the drop completes', 'drop-complete hook', 'S', '')),
    ('internal/cli/gated_unix_test.go', 'TestCancelableGiveUp', 'time.Sleep(100 * time.Millisecond)', 2,
     ('A', 'cancel 100ms after question starts', 'read-start hook', 'S', '')),
    ('internal/cli/gated_unix_test.go', 'TestCancelableGiveUp', 'time.Sleep(200 * time.Millisecond)', 0,
     ('A', 'no terminal read within 200ms', 'Read seam count after a sync point; synctest not usable (pipe fd)', 'M', 'unix build tag')),
    ('internal/cli/gated_unix_test.go', 'TestCancelableGiveUp', 'time.Sleep(200 * time.Millisecond)', 1,
     ('A', 'no wait returns within 200ms with bytes ready', 'Returned hook', 'M', '')),
    ('internal/cli/gated_unix_test.go', 'TestCancelableGiveUp', 'time.Sleep(50 * time.Millisecond)', None,
     ('A', 'settle 50ms before sampling', 'Returned hook', 'M', '')),
    ('internal/cli/gated_unix_test.go', 'TestCancelableTimedWait', 'bounded, stop := context.WithTimeout(t.Context(), 3*time.Second)', None,
     ('B-risk', 'next read, 3s ctx', LB, 'S', '')),
    ('internal/cli/gated_unix_test.go', 'TestCancelableTimedWait', 'ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)', None,
     ('C', '50ms timed wait with nothing to read: outcome fixed', '', '', '')),
    ('internal/cli/gated_unix_test.go', 'TestCancelableTimedWait', 'time.Sleep(150 * time.Millisecond)', None,
     ('A', 'no reads within 150ms after timed wait', 'Read seam count after sync point', 'S', '')),
    ('internal/cli/gated_unix_test.go', 'TestGatedRaceDropSize', 'bounded, stop := context.WithTimeout(t.Context(), 3*time.Second)', None,
     ('B-risk', 'next read, 3s ctx', LB, 'S', '')),
    ('internal/cli/gated_unix_test.go', 'TestPermissionTimedWaitOverLayer', "time.Sleep(300 * time.Millisecond) // after the Esc timer's wait ended", None,
     ('D', 'key written 300ms after Esc, past termkey.DefaultEscTimeout', 'new seam: permission.go Esc deadline clock (termkey.DefaultEscTimeout via context.WithTimeout)', 'M', '')),
    ('internal/cli/giveup_test.go', 'TestFlushAtGiveUp', 'time.Sleep(100 * time.Millisecond)', 0,
     ('A', 'cancel 100ms after ask starts (ordering)', 'sentIn read-start signal', 'S', '')),
    ('internal/cli/giveup_test.go', 'TestFlushAtGiveUp', 'time.Sleep(100 * time.Millisecond)', 1,
     ('A', 'loopback cancel 100ms after Input starts', 'Input-start signal', 'S', '')),
    ('internal/cli/giveup_test.go', 'TestFlushAtGiveUp', 'time.Sleep(100 * time.Millisecond)', 2,
     ('A', 'cancel 100ms after menu starts', 'read-start signal', 'S', '')),
    ('internal/cli/limit_test.go', 'slowDiscovery', 'case <-time.After(200 * time.Millisecond):', None,
     ('F', 'discovery 200ms latency so first call must wait', '', '', '')),
    ('internal/cli/line_test.go', 'spinUntil', 'time.Sleep(50 * time.Microsecond)', None,
     ('C', 'spinUntil, no deadline', '', '', '')),
    ('internal/cli/line_test.go', 'wait', 'case <-time.After(10 * time.Second):', None,
     ('B-ok', '', '', '', '')),
    ('internal/cli/login_test.go', 'TestEditorKeepsKeysTypedWithLogin', 'time.Sleep(300 * time.Millisecond)', None,
     ('A', 'menu took no typed-ahead keys within 300ms', 'quiescence hook', 'M', '')),
    ('internal/cli/login_test.go', 'TestFirstRunTypeAhead', 'time.Sleep(300 * time.Millisecond)', None,
     ('A', 'nothing follows key prompt within 300ms', 'quiescence hook (sign-in stub parked on its read)', 'M', '')),
    ('internal/cli/login_test.go', 'waitDone', 'case <-time.After(10 * time.Second):', None,
     ('B-ok', '', '', '', '')),
    ('internal/cli/modeldata_test.go', 'TestModelDataAttemptFile_0072', 'case <-time.After(10 * time.Second):', None,
     ('B-ok', '', '', '', '')),
    ('internal/cli/modeldata_test.go', 'TestModelDataConcurrentWriters_0072', 'case <-time.After(10 * time.Second):', None,
     ('B-ok', '', '', '', '')),
    ('internal/cli/modeldata_test.go', 'TestModelDataEngineNeverBlocks_0072', 'case <-time.After(10 * time.Second):', None,
     ('B-ok', '', '', '', '')),
    ('internal/cli/modeldata_test.go', 'TestModelDataEngineNeverBlocks_0072', 'case <-time.After(20 * time.Second):', None,
     ('B-ok', '', '', '', '')),
    ('internal/cli/modeldata_test.go', 'TestModelDataEngineNeverBlocks_0072', 'case <-time.After(5 * time.Second):', 0,
     ('B-risk', 'engine start did not wait for fetch', LB, 'S', '')),
    ('internal/cli/modeldata_test.go', 'TestModelDataEngineNeverBlocks_0072', 'case <-time.After(5 * time.Second):', 1,
     ('B-risk', 'read did not wait for engine fetch', LB, 'S', '')),
    ('internal/cli/modeldata_windows_test.go', 'TestModelDataHeldWindows_0072', 'time.AfterFunc(200*time.Millisecond, func() { _ = reader.Close() })', None,
     ('D', 'reader closed after 200ms inside the replace retry window', 'synctest or fsx retry hook', 'M', 'windows only')),
    ('internal/cli/modeldata_windows_test.go', 'TestModelDataHeldWindows_0072', 'time.AfterFunc(200*time.Millisecond, func() { _ = windows.CloseHandle(h) })', None,
     ('D', 'handle closed after 200ms inside the read retry window', 'synctest or fsx retry hook', 'M', 'windows only')),
    ('internal/cli/modeldatahandin_test.go', 'TestModelDataRefreshCost_0072', 'time.Sleep(10 * time.Millisecond)', None,
     ('A', 'GC frees document within 20x10ms', 'loop GC until released (go test -timeout)', 'S', '')),
    ('internal/cli/modeldatarun_test.go', 'TestModelDataRunEnd_0072', 'if got := time.Since(start); res.code != ExitOK || got < modelDataExitWait {', None,
     ('D', 'run waited at least modelDataExitWait (lower bound)', '', '', 'lower bound: load cannot fail it')),
    ('internal/cli/modeldatarun_test.go', 'TestModelsRefreshCmd_0072', 'left = time.Until(dl)', None,
     ('D', 'fetch ctx deadline left in (119s,120s]: 1s wall window', 'new seam: expose the timeout (mode.wait()) or inject now', 'S', '')),
    ('internal/cli/modeldatarun_test.go', 'runEndACPCommand', 'case <-time.After(10 * time.Second):', None,
     ('B-ok', '', '', '', '')),
    ('internal/cli/modeldatarun_test.go', 'runEndACPCommand', 'case <-time.After(20 * time.Second):', None,
     ('B-ok', '', '', '', '')),
    ('internal/cli/modeldatarun_test.go', 'waitClosed', 'case <-time.After(10 * time.Second):', None,
     ('B-ok', '', '', '', '')),
    ('internal/cli/modeldatarun_test.go', 'waitRecorded', 'deadline := time.Now().Add(10 * time.Second)', None,
     ('B-ok', '', '', '', '')),
    ('internal/cli/modeldatarun_test.go', 'waitRecorded', 'time.Sleep(10 * time.Millisecond)', None,
     ('C', 'poll interval', '', '', '')),
    ('internal/cli/modeldatatty_unix_test.go', 'runEndInteractiveCommand', 'case <-time.After(20 * time.Second):', None,
     ('B-ok', '', '', '', '')),
    ('internal/cli/modeldatatty_unix_test.go', 'waitForCount', 'deadline := time.Now().Add(within)', None,
     ('B-ok', 'waitForCount; callers pass 10-20s', '', '', '')),
    ('internal/cli/modeldatatty_unix_test.go', 'waitForCount', 'time.Sleep(20 * time.Millisecond)', None,
     ('C', 'poll interval', '', '', '')),
    ('internal/cli/models_test.go', 'TestEndListingsBound', 'took := time.Since(begin)', None,
     ('D', 'endListings took in [endListingsWait, 2s]', 'synctest.Test (in-memory fixture) or clock seam on models.go endListingsWait ctx', 'M', 'upper bound')),
    ('internal/cli/models_test.go', 'TestEndListingsWaits', 'case <-time.After(5 * time.Second):', None,
     ('B-risk', 'claude listing started', LB, 'S', '')),
    ('internal/cli/models_test.go', 'TestRunEndsListings', 'case <-time.After(5 * time.Second):', None,
     ('B-risk', 'fixture waits for claudeIn or 5s', 'block on claudeIn only', 'S', '')),
    ('internal/cli/models_test.go', 'TestRunEndsListings', 'time.Sleep(100 * time.Millisecond) // the unwind', None,
     ('A', 'fake lister unwinds 100ms; run must wait for it', 'release channel', 'S', '')),
    ('internal/cli/models_test.go', 'waitForWithin', 'for deadline := time.Now().Add(d); time.Now().Before(deadline); time.Sleep(5 * time.Millisecond) {', None,
     ('B-risk', 'waitFor 2s / waitForWithin (5+3 callers)', LB, 'S', '2s bound')),
    ('internal/cli/oauthsessions_test.go', 'TestEndListingsRefreshBound', 'ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)', None,
     ('B-risk', 'cleanup sessions.Wait 5s', LB, 'S', '')),
    ('internal/cli/oauthsessions_test.go', 'TestEndListingsRefreshBound', 'took := time.Since(begin)', None,
     ('D', 'endListings took in [refreshWaitBound 50ms, 2s]', 'T2: refreshWaitBound set to an hour', 'M', 'upper bound; re-mapped from T1 in P0 (R39: the test holds an httptest server, heldIssuer)')),
    ('internal/cli/oauthsessions_test.go', 'TestEndListingsWaitsForARefresh', 'case <-time.After(200 * time.Millisecond):', None,
     ('A', 'endListings must not return within 200ms', 'non-blocking check after hit sync point', 'S', '')),
    ('internal/cli/oauthsessions_test.go', 'TestEndListingsWaitsForARefresh', 'case <-time.After(5 * time.Second):', None,
     ('B-risk', 'endListings returns after release', LB, 'S', '')),
    ('internal/cli/oauthsessions_test.go', 'startRefresh', 'case <-time.After(5 * time.Second):', None,
     ('B-risk', 'refresh reached issuer (startRefresh)', LB, 'S', '')),
    ('internal/cli/print_test.go', 'waitUntil', 'deadline := time.Now().Add(5 * time.Second)', None,
     ('B-risk', 'waitUntil wrapper 5s (189 callers in internal/cli)', LB, 'S', 'largest single wrapper')),
    ('internal/cli/print_test.go', 'waitUntil', 'time.Sleep(5 * time.Millisecond)', None,
     ('C', 'poll interval', '', '', '')),
    ('internal/cli/readers_test.go', 'TestPermissionReadsTerminalInput', 'time.Sleep(100 * time.Millisecond)', None,
     ('A', 'withdraw 100ms after ask starts', 'read-start signal', 'S', '')),
    ('internal/cli/regular_test.go', 'within', 'case <-time.After(deadline):', None,
     ('B-risk', 'within wrapper (3 callers, 1s)', LB, 'S', '1s bound')),
    ('internal/cli/reprint_test.go', 'TestLateReprintGoesToTheEditor', 'time.Sleep(300 * time.Millisecond)', None,
     ('D', 'settle timer fires within 300ms before finish', ST, 'S', '')),
    ('internal/cli/reprint_test.go', 'TestLineSessionReprintsOnResize', 'time.Sleep(100 * time.Millisecond)', None,
     ('A', 'sleep 100ms after clear before reading lines', 'wait for reprint end marker', 'S', '')),
    ('internal/cli/reprint_test.go', 'TestLineSessionReprintsOnResize', 'time.Sleep(200 * time.Millisecond) // the next prompt drawn', None,
     ('A', 'sleep 200ms: next prompt drawn', 'wait for the prompt text (waitUntil)', 'S', '')),
    ('internal/cli/reprint_test.go', 'TestLineSessionReprintsWhatCameBefore', 'time.Sleep(100 * time.Millisecond)', None,
     ('A', 'sleep 100ms after clear', 'wait for reprint end marker', 'S', '')),
    ('internal/cli/reprint_test.go', 'TestLineSessionReprintsWhatCameBefore', 'time.Sleep(200 * time.Millisecond) // the next prompt drawn', None,
     ('A', 'sleep 200ms: next prompt drawn', 'wait for prompt text', 'S', '')),
    ('internal/cli/reprint_test.go', 'TestViewReprintsAtTheNextLineEnd', 'time.Sleep(300 * time.Millisecond)', None,
     ('D', 'no reprint within 300ms mid-line (view settle timer)', 'synctest.Test (in-memory fixture) (view.go:561 settle AfterFunc)', 'S', '')),
    ('internal/cli/sdkcache_test.go', 'TestEndListingsCacheBound', 'took := time.Since(begin)', None,
     ('D', 'endListings took in [endListingsWait, 2s]', 'synctest.Test (in-memory fixture) or clock seam', 'M', 'upper bound')),
    ('internal/cli/sdkcache_test.go', 'startFact', 'case <-time.After(5 * time.Second):', None,
     ('B-risk', 'lookup started background fetch (startFact)', LB, 'S', '')),
    ('internal/cli/sessions_test.go', 'mustRun', 'time.Sleep(5 * time.Millisecond)', None,
     ('D', '5ms so session files get distinct ms stamps', '', '', 'load only lengthens it; low risk')),
    ('internal/cli/signal_test.go', 'TestWatchSignalsMarksInterrupt', 'case <-time.After(2 * time.Second):', None,
     ('B-risk', 'console read again, 2s', LB, 'S', '')),
    ('internal/cli/term/cancelin_test.go', 'TestCancelableConcurrent', 'deadline := time.Now().Add(10 * time.Second)', None,
     ('B-ok', '10s collect bound', '', '', '')),
    ('internal/cli/term/cancelin_test.go', 'TestCancelableConcurrent', 'time.Sleep(10 * time.Millisecond)', None,
     ('C', 'poll interval', '', '', '')),
    ('internal/cli/term/cancelin_test.go', 'TestCancelableConcurrent', 'time.Sleep(time.Millisecond)', None,
     ('C', 'stress toggle', '', '', '')),
    ('internal/cli/term/cancelin_test.go', 'TestCancelableWait', 'case <-time.After(100 * time.Millisecond):', None,
     ('A', 'close must not return within 100ms during a read', 'non-blocking check after started', 'S', '')),
    ('internal/cli/term/cancelin_test.go', 'TestCancelableWait', 'case <-time.After(time.Second):', None,
     ('B-risk', 'close returns, 1s', LB, 'S', '')),
    ('internal/cli/term/cancelin_test.go', 'TestCancelableWait', 'time.Sleep(50 * time.Millisecond)', 0,
     ('A', 'sleep 50ms so the read is waiting before Close', 'wait-entered hook on Gated', 'S', '')),
    ('internal/cli/term/cancelin_test.go', 'TestCancelableWait', 'time.Sleep(50 * time.Millisecond)', 1,
     ('A', 'sleep 50ms so the read is waiting', 'wait-entered hook', 'S', '')),
    ('internal/cli/term/cancelin_test.go', 'TestCancelableWakePipe', 'case <-time.After(10 * time.Second):', None,
     ('B-ok', '', '', '', '')),
    ('internal/cli/term/cancelin_test.go', 'TestCancelableWakePipe', 'time.Sleep(50 * time.Millisecond)', None,
     ('A', 'sleep 50ms so the read waits before Stop', 'wait-entered hook', 'S', '')),
    ('internal/cli/term/cancelin_test.go', 'notWithin', 'case <-time.After(d):', None,
     ('A', 'notWithin: read still waiting after d (3 callers: 100/150/200ms)', 'Returned/Read seam counts after sync point', 'M', '')),
    ('internal/cli/term/cancelin_test.go', 'within', 'case <-time.After(d):', None,
     ('B-risk', 'within wrapper (9 callers, 2s)', LB, 'S', '')),
    ('internal/cli/term/consolein_test.go', 'TestConsoleWaitBound', 'time.Sleep(time.Until(start.Add(600 * time.Millisecond)))', None,
     ('D', 'sleep until start+600ms past MarkWait', ST, 'S', 'pairs with :272 window [100ms,500ms)')),
    ('internal/cli/term/consolein_test.go', 'TestConsoleWaitsForLateMark', 'case <-time.After(2 * time.Second):', None,
     ('B-risk', 'console read again, 2s', ST, 'S', '')),
    ('internal/cli/term/consolein_test.go', 'TestConsoleWaitsForLateMark', 'time.Sleep(30 * time.Millisecond)', None,
     ('D', 'late mark 30ms after read, inside MarkWait', 'synctest.Test (in-memory fixture) (stub console in memory; consolein.go:75 timer)', 'S', '')),
    ('internal/cli/term/consolein_test.go', 'give', 'case <-time.After(2 * time.Second):', None,
     ('B-risk', 'give 2s (15 callers)', ST, 'S', '')),
    ('internal/cli/term/consolein_test.go', 'result', 'case <-time.After(3 * time.Second):', None,
     ('B-risk', 'result 3s (11 callers)', ST, 'S', '')),
    ('internal/cli/term/consolein_test.go', 'waitStarted', 'case <-time.After(2 * time.Second):', None,
     ('B-risk', 'waitStarted 2s (14 callers)', ST, 'S', '')),
    ('internal/cli/term/flush_test.go', 'TestFlushInputOnAPipe', 'case <-time.After(5 * time.Second):', None,
     ('B-risk', 'FlushInput on pipe returns', LB, 'S', '')),
    ('internal/cli/term/resize_test.go', 'TestPollSizeNotices', 'case <-time.After(50 * time.Millisecond):', 0,
     ('A', 'no notice within 50ms while size stands still', 'synctest.Test (in-memory fixture) (pollSize: ticker + stub size func)', 'S', 'the macOS CI failure')),
    ('internal/cli/term/resize_test.go', 'TestPollSizeNotices', 'case <-time.After(50 * time.Millisecond):', 1,
     ('A', 'no second notice within 50ms', ST, 'S', '')),
    ('internal/cli/term/resize_test.go', 'TestPollSizeNotices', 'case <-time.After(time.Second):', None,
     ('B-risk', 'a resize noticed, 1s', ST, 'S', '')),
    ('internal/cli/term/resize_test.go', 'TestPollSizeNotices', 'time.Sleep(20 * time.Millisecond)', 0,
     ('D', '20ms between set() calls vs 5ms poll', ST, 'S', '')),
    ('internal/cli/term/resize_test.go', 'TestPollSizeNotices', 'time.Sleep(20 * time.Millisecond)', 1,
     ('D', '20ms after second set()', ST, 'S', '')),
    ('internal/cli/term/resize_unix_test.go', 'TestWatchResizeSignal', 'case <-time.After(2 * time.Second):', None,
     ('B-risk', 'SIGWINCH noticed, 2s', LB, 'S', 'real signal: synctest not usable')),
    ('internal/cli/terminput_test.go', 'TestAbandonedRead', 'bounded, stop := context.WithTimeout(t.Context(), 3*time.Second)', None,
     ('B-risk', 'next read 3s ctx', LB, 'S', '')),
    ('internal/cli/terminput_test.go', 'TestAbandonedRead', 'ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)', None,
     ('C', '50ms timed wait, nothing to read: outcome fixed', '', '', '')),
    ('internal/cli/terminput_test.go', 'TestAbandonedRead', 'time.Sleep(100 * time.Millisecond)', 0,
     ('A', '100ms between writes so the drop completes', 'drop-complete hook', 'S', '')),
    ('internal/cli/terminput_test.go', 'TestAbandonedRead', 'time.Sleep(100 * time.Millisecond)', 1,
     ('A', '100ms between writes', 'drop-complete hook', 'S', '')),
    ('internal/cli/terminput_test.go', 'TestAbandonedRead', 'time.Sleep(100 * time.Millisecond)', 2,
     ('A', '100ms between writes', 'drop-complete hook', 'S', '')),
    ('internal/cli/terminput_test.go', 'TestAbandonedRead', 'time.Sleep(100 * time.Millisecond)', 3,
     ('A', 'cancel 100ms after question starts', 'read-start hook', 'S', '')),
    ('internal/cli/terminput_test.go', 'TestAbandonedRead', 'time.Sleep(100 * time.Millisecond)', 4,
     ('A', '100ms between writes', 'drop-complete hook', 'S', '')),
    ('internal/cli/terminput_test.go', 'TestOwedLFAfterADelay', 'case <-time.After(5 * time.Second):', None,
     ('B-risk', 'line read, 5s', LB, 'S', '')),
    ('internal/cli/terminput_test.go', 'TestOwedLFAfterADelay', 'time.Sleep(700 * time.Millisecond)', None,
     ('A', 'sleep 700ms so the read waits for the owed LF', 'synctest.Test (in-memory fixture) (io.Pipe)', 'S', '')),
    ('internal/cli/terminput_test.go', 'giveUp', 'time.Sleep(100 * time.Millisecond)', None,
     ('A', 'giveUp: cancel 100ms after read starts (13 callers)', 'read-waiting hook in terminalInput', 'M', 'wrapper')),
    ('internal/cli/terminput_test.go', 'lineWithin', 'case <-time.After(d):', None,
     ('B-risk', 'lineWithin (13 callers, 3s)', LB, 'S', '')),
    ('internal/cli/testmain_test.go', 'answer', '_ = c.SetDeadline(time.Now().Add(5 * time.Second))', None,
     ('N', 'fixture conn SetDeadline', '', '', '')),
    ('internal/config/regular_test.go', 'within', 'case <-time.After(deadline):', None,
     ('B-risk', 'within wrapper (3 callers, 1s)', LB, 'S', '1s bound')),
    ('internal/filelock/lock_test.go', 'TestLockDeadline', 'took := time.Since(start)', None,
     ('D', 'gave up in [150ms, 690ms]', 'synctest or clock seam', 'M', 'upper bound 500ms slack')),
    ('internal/filelock/lock_test.go', 'TestLockOutlastsPiBudget', 'time.Sleep(300 * time.Millisecond)', None,
     ('D', 'held 300ms, EditPolicy outlasts it', 'synctest or clock seam', 'M', '')),
    ('internal/filelock/lock_test.go', 'TestLockRetries', 'time.Sleep(30 * time.Millisecond)', None,
     ('D', 'holder released after 30ms inside EditPolicy retry', 'synctest (flock non-blocking + lock.go:70 timer) or clock seam', 'M', '')),
    ('internal/fsx/createnew_0079_test.go', 'TestCreateNewTempRemoval_0079', 'case <-time.After(5 * time.Second):', None,
     ('B-risk', 'CreateNew stops retrying, 5s', LB, 'S', '')),
    ('internal/fsx/createnew_0079_test.go', 'TestCreateNewTempRemoval_0079', 'if elapsed := time.Since(start); elapsed > 2*time.Second {', None,
     ('D', 'returned <= 2s with 50ms window', ST, 'S', 'upper bound')),
    ('internal/fsx/glob_test.go', 'TestGlobLinear', 'if d := time.Since(start); d > 50*time.Millisecond {', None,
     ('A', 'glob match <= 50ms (linear-time claim)', 'new seam: step counter in the matcher, assert step bound', 'M', 'CPU timing; HIGH on loaded runners')),
    ('internal/fsx/lock_test.go', 'TestLockSerialises', 'case <-time.After(100 * time.Millisecond):', None,
     ('A', 'waiter must not acquire within 100ms while held', 'non-blocking check after waiter parked (hook)', 'S', '')),
    ('internal/fsx/lock_test.go', 'TestLockSerialises', 'case <-time.After(5 * time.Second):', 0,
     ('B-risk', 'other path lock not blocked', LB, 'S', '')),
    ('internal/fsx/lock_test.go', 'TestLockSerialises', 'case <-time.After(5 * time.Second):', 1,
     ('B-risk', 'waiter acquires after unlock', LB, 'S', '')),
    ('internal/fsx/ops_test.go', 'TestLockPair', 'case <-time.After(10 * time.Second):', None,
     ('B-ok', '', '', '', '')),
    ('internal/fsx/ops_test.go', 'TestLockPair', 'time.Sleep(time.Microsecond)', None,
     ('C', '1us hold in stress loop', '', '', '')),
    ('internal/fsx/regular_retry_test.go', 'TestReadRegularFileRetryLoop', 'elapsed := time.Since(start)', None,
     ('D', 'elapsed >= window (lower bound)', '', '', 'lower bound: load cannot fail it')),
    ('internal/fsx/regular_test.go', 'bounded', 'case <-time.After(deadline):', None,
     ('B-risk', 'bounded wrapper (6 callers: 10s x4, 2s x2)', LB, 'S', '')),
    ('internal/fsx/workspace_test.go', 'TestWriteIsAtomic', 'deadline := time.Now().Add(500 * time.Millisecond)', None,
     ('A', '500ms reader window looking for a torn read', 'count iterations, not time', 'S', 'can only false-pass')),
    ('internal/fsx/write_test.go', 'TestReplaceFileNotTransient', 'if elapsed := time.Since(start); elapsed > time.Second {', None,
     ('A', 'missing-file replace <= 1s vs renameWindow 5s', 'renameWindow=hour so the wrong path hangs', 'S', '')),
    ('internal/fsx/write_windows_test.go', 'TestReplaceFileGivesUp', 'elapsed := time.Since(start)', None,
     ('D', 'gave up after >= renameWindow (lower bound)', '', '', 'windows; lower bound')),
    ('internal/proctree/job_0087_windows_test.go', 'TestJobEnumerationFailsSafe_0087', 'time.Sleep(time.Millisecond)', None,
     ('C', 'spin on FakeClock pending (fake clock seam)', '', '', '')),
    ('internal/proctree/ladder_0087_linux_test.go', 'zmain', 'time.Sleep(time.Millisecond)', None,
     ('C', 'child polls for zombie state, 30s cap', '', '', '')),
    ('internal/proctree/ladder_0087_unix_test.go', 'init', 'case <-time.After(30 * time.Second):', None,
     ('B-ok', 'child exits 3 after 30s without SIGTERM', '', '', '')),
    ('internal/proctree/tree_test.go', 'gone', 'time.Sleep(100 * time.Millisecond)', None,
     ('B-risk', 'gone: pid exits within 5s (2 callers)', LB, 'S', '')),
    ('llm/provider/discover_test.go', 'RoundTrip', 'case <-time.After(w.delay):', None,
     ('F', 'listing latency w.delay', '', '', '')),
    ('llm/provider/list_test.go', 'TestListFallsBack', 'ctx, cancel := context.WithTimeout(t.Context(), 300*time.Millisecond)', None,
     ('C', '300ms ctx on a hung route: outcome fixed', '', '', '')),
    ('llm/provider/list_test.go', 'TestListFallsBack', 'if took := time.Since(start); l.Live || !slices.Equal(l.Models, Models("openai")) || ErrorKind(l.Err) != "timeout" || took > 2*time.Second {', None,
     ('A', 'timeout result within 2s of a 300ms ctx', 'synctest.Test (canned client is in-memory) so 300ms is virtual and the bound exact', 'S', '')),
    ('llm/provider/login_test.go', 'TestStoredLoginNamedForRefresh', 'for deadline := time.Now().Add(5 * time.Second); !listed() && time.Now().Before(deadline); {', None,
     ('B-risk', '5s poll for listing, proceeds', LB, 'S', '')),
    ('llm/provider/login_test.go', 'TestStoredLoginNamedForRefresh', 'time.Sleep(10 * time.Millisecond)', None,
     ('C', 'poll interval', '', '', '')),
    ('llm/provider/offline_test.go', 'TestRetrySettings', 'if took := time.Since(start); took < c.atLeast {', None,
     ('D', 'took >= atLeast (real retry waits, lower bound)', ST, 'M', 'lower bound; also slow')),
    ('llm/provider/retry_example_test.go', 'TestRetryBackoffInVirtualTime', 'if wall := time.Since(wallStart); wall >= 100*time.Millisecond {', None,
     ('A', 'whole synctest test under 100ms wall (0004-PLAN Phase 3 accept)', 'none: measures synctest itself; record must decide', 'S', 'upper bound 100ms on loaded runner')),
    ('llm/provider/sdkcache_test.go', 'TestOptionsCacheReachesTheSDK', 'case <-time.After(5 * time.Second):', None,
     ('B-risk', 'background fetch started', LB, 'S', '')),
    ('llm/provider/sessions_test.go', 'TestSessionsWait', 'case <-time.After(5 * time.Second):', None,
     ('B-risk', 'refresh reached issuer', LB, 'S', '')),
    ('llm/provider/sessions_test.go', 'TestSessionsWait', 'long, stop2 := context.WithTimeout(t.Context(), 5*time.Second)', None,
     ('B-risk', 'Wait after release, 5s', LB, 'S', '')),
    ('llm/provider/sessions_test.go', 'TestSessionsWait', 'short, stop := context.WithTimeout(t.Context(), 50*time.Millisecond)', None,
     ('C', '50ms ctx while refresh blocked: outcome fixed', '', '', '')),
    ('llm/provider/signin_test.go', 'LockRefresh', 'time.AfterFunc(h.releaseAfter, h.let)', None,
     ('F', 'fixture lock released after 300ms', '', '', '')),
    ('llm/provider/signin_test.go', 'LockRefresh', 'timer := time.NewTimer(h.window)', None,
     ('C', 'fixture lock window (10s safety / 200ms never-released: outcome fixed)', '', '', '')),
    ('llm/provider/signin_test.go', 'TestSignInAnotherDeviceEmptyPastes', 'ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)', None,
     ('B-risk', 'sign-in ctx 5s', LB, 'S', '')),
    ('llm/provider/signin_test.go', 'TestSignInCancelAtBrowserQuestion', 'ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)', None,
     ('B-risk', 'sign-in ctx 5s', LB, 'S', '')),
    ('llm/provider/signin_test.go', 'TestSignInGrokBrowser', 'case <-time.After(5 * time.Second):', None,
     ('A', 'paste input gives up after 5s unless ctx ends', 'block on ctx only', 'S', 'pairs with :259')),
    ('llm/provider/signin_test.go', 'TestSignInGrokBrowser', 'if s.inputs != 1 || time.Since(start) > 4*time.Second {', None,
     ('A', 'browser sign-in done within 4s, input read once', 'once :247 blocks on ctx only, a wrong path hangs and go test -timeout names it', 'S', '')),
    ('llm/provider/signin_test.go', 'TestSignInGrokBrowser', 't.Errorf("the paste prompt was read %d times in %s, want once, given up", s.inputs, time.Since(start))', None,
     ('N', 'message text', '', '', '')),
    ('llm/provider/signinrun_test.go', 'TestSignInRunKiloKeyVerified', 'time.AfterFunc(300*time.Millisecond, cancel)', None,
     ('C', 'cancel trigger after 300ms', '', '', '')),
    ('llm/provider/signinrun_test.go', 'TestSignInRunKiloKeyVerified', 'took := time.Since(start)', None,
     ('B-risk', 'cancel within 2s (:1189), stall is forever', LB, 'S', 'found by .Sub search at :1189')),
    ('llm/provider/signinrun_test.go', 'lateRenewals', 'case <-time.After(listingBound + time.Second):', None,
     ('D', 'renewal slower than listingBound (10s) + 1s; real 11s wait', 'T2 on S9, the go-llmprovider-sdk listing-bound seam (R40)', 'M', 'slow real wait; re-mapped from T1 (R39, R40: httptest server through http.DefaultTransport)')),
    ('llm/provider/stream_test.go', 'RoundTrip', 'case <-time.After(2 * time.Second):', None,
     ('B-risk', 'first event before rest, 2s', 'block on w.first only', 'S', '')),
    ('llm/provider/testmain_test.go', 'answer', '_ = c.SetDeadline(time.Now().Add(5 * time.Second))', None,
     ('N', 'fixture conn SetDeadline', '', '', '')),
    ('mcpclient/fixture_0087_test.go', 'mainThreadExited', 'time.Sleep(5 * time.Millisecond)', None,
     ('C', 'poll, no deadline', '', '', '')),
    ('mcpclient/fixture_0087_test.go', 'marked', 'time.Sleep(5 * time.Millisecond)', None,
     ('C', 'poll, no deadline', '', '', '')),
    ('mcpclient/fixture_0087_test.go', 'serve0087', 'time.Sleep(100 * time.Millisecond) // the answer goes first', None,
     ('A', "child exits 100ms after answering ('answer goes first')", 'exit after stdout flush/ack', 'S', 'child-side ordering')),
    ('mcpclient/holder_0087_linux_test.go', 'mainThreadExit', 'time.Sleep(time.Millisecond)', None,
     ('C', 'child polls, 30s cap', '', '', '')),
    ('mcpclient/holder_0087_windows_test.go', 'held', 'time.Sleep(5 * time.Millisecond)', None,
     ('C', 'poll interval', '', '', '')),
    ('mcpclient/manager_test.go', 'TestCallTimeout', 'if d := time.Since(begin); d > 3*time.Second {', None,
     ('A', '500ms tool timeout reported within 3s (tool sleeps 5s)', 'tool sleeps forever so the wrong path hangs', 'S', '')),
    ('mcpclient/mcptest/mcptest.go', 'NewServer', 'case <-time.After(time.Duration(in.MS) * time.Millisecond):', None,
     ('F', 'sleep tool: ms argument', '', '', '')),
    ('mcpclient/mcptest/mcptest.go', 'serveStdio', 'time.Sleep(d)', None,
     ('F', 'EnvDelay startup delay (used by mcp_test/settings_test)', '', '', '')),
    ('mcpclient/proc_test.go', 'TestStopGraceOption', 'if bound := stdinGrace - 100*time.Millisecond; time.Since(start) > bound {', None,
     ('D', 'Close <= stdinGrace-100ms (400ms) with 10ms options', 'proctree FakeClock (existing seam: mcpclient/proc.go:105,140)', 'M', 'HIGH: 400ms upper bound')),
    ('mcpclient/proc_test.go', 'TestStopGraceOption', 't.Fatalf("Close took %v, want under %v with 10 ms options (Pi\'s grace is %v)", time.Since(start), bound, stdinGrace)', None,
     ('N', 'message text', '', '', '')),
    ('mcpclient/proc_test.go', 'TestStopLeavesNoOrphan', 't.Logf("Close took %v", time.Since(start))', None,
     ('N', 'log', '', '', '')),
    ('mcpclient/proc_test.go', 'TestStopPoliteServer', 'if d := time.Since(start); d > time.Second {', None,
     ('D', 'polite server stopped <= 1s (grace 500ms)', 'proctree FakeClock', 'M', '')),
    ('mcpclient/proc_test.go', 'TestStopPoliteServer', 't.Logf("Close took %v", time.Since(start))', None,
     ('N', 'log', '', '', '')),
    ('mcpclient/proc_test.go', 'TestStopStubbornServer', 'case <-time.After(4 * time.Second):', None,
     ('B-risk', 'Close returns within 4s', 'proctree FakeClock (existing seam) for grace/KillGrace', 'M', '')),
    ('mcpclient/proc_test.go', 'TestStopStubbornServer', 'goneWithin(t, 4*time.Second-time.Since(start), map[string]int{"server": server, "child": child})', None,
     ('B-risk', '4s minus elapsed', 'FakeClock', 'M', '')),
    ('mcpclient/proc_test.go', 'TestStopStubbornServer', 't.Logf("Close took %v", time.Since(start))', None,
     ('N', 'log', '', '', '')),
    ('mcpclient/proc_test.go', 'goneWithin', 'deadline := time.Now().Add(d)', None,
     ('B-risk', 'goneWithin wrapper (1s, 2s, 4s)', 'FakeClock for the ladder, LB for the poll', 'S', '1s caller at :126')),
    ('mcpclient/proc_test.go', 'goneWithin', 'time.Sleep(20 * time.Millisecond)', None,
     ('C', 'poll interval', '', '', '')),
    ('mcpclient/regular_test.go', 'within', 'case <-time.After(deadline):', None,
     ('B-risk', 'within wrapper (2 callers, 1s)', LB, 'S', '1s bound')),
    ('mcpclient/stop_0087_z_test.go', 'awaitFile', 'time.Sleep(5 * time.Millisecond)', None,
     ('C', 'poll, no deadline', '', '', '')),
    ('permission/regular_test.go', 'within', 'case <-time.After(deadline):', None,
     ('B-risk', 'within wrapper (1 caller, 1s)', LB, 'S', '1s bound')),
    ('session/jsonl/crash_test.go', 'openUnlocked', 'deadline := time.Now().Add(5 * time.Second)', None,
     ('B-risk', 'reopen after kill, ErrLocked retried 5s (Windows lock release)', LB, 'S', '')),
    ('session/jsonl/crash_test.go', 'openUnlocked', 'time.Sleep(50 * time.Millisecond)', None,
     ('C', 'poll interval', '', '', '')),
    ('session/jsonl/fileclosed_0089_test.go', 'fileClosedFreeAtOnce', 'if err := fl.CloseBy(time.Now().Add(-time.Second), func(error) { lates.Add(1) }); err != nil {', None,
     ('N', 'deadline already past', '', '', '')),
    ('session/jsonl/fileclosed_0089_test.go', 'fileClosedHeldPastDeadline', 'closed <- fl.CloseBy(time.Now().Add(50*time.Millisecond), func(err error) { lates <- err })', None,
     ('C', 'CloseBy(now+50ms) while the write is held: outcome fixed', '', '', '')),
    ('subagent/pool_test.go', 'TestPool_0076', 'ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)', None,
     ('C', '20ms ctx on a full pool: outcome fixed', '', '', '')),
    ('subagent/pool_test.go', 'TestPool_0076', 'timed, stop := context.WithTimeout(context.Background(), 5*time.Second)', None,
     ('B-risk', 'fifth Acquire refused at once, 5s ctx', LB, 'S', '')),
    ('subagent/pool_test.go', 'cancelAndTurnTogether', 'probe, stop := context.WithTimeout(context.Background(), 5*time.Second)', None,
     ('B-risk', 'slot given on, 5s ctx', LB, 'S', '')),
    ('subagent/pool_test.go', 'waitFor', 'deadline := time.Now().Add(5 * time.Second)', None,
     ('B-risk', 'waitFor wrapper 5s (4 callers)', LB, 'S', '')),
    ('subagent/pool_test.go', 'waitFor', 'time.Sleep(time.Millisecond)', None,
     ('C', 'poll interval', '', '', '')),
    ('tool/builtin/fileops_test.go', 'TestCopyIntoItselfRealPath', 'ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)', None,
     ('B-risk', 'copy refused, 5s ctx', LB, 'S', '')),
    ('tool/builtin/fileops_test.go', 'TestMovesDoNotDeadlock', 'case <-time.After(20 * time.Second):', None,
     ('B-ok', '', '', '', '')),
    ('tool/builtin/read_test.go', 'runBounded', 'case <-time.After(deadline):', None,
     ('B-risk', 'runBounded wrapper (1s x3, 2s x1)', LB, 'S', '1s bound')),
    ('tool/builtin/read_test.go', 'runBounded', 'done <- outcome{r, err, time.Since(start)}', None,
     ('N', 'elapsed recorded', '', '', '')),
    ('tool/builtin/shell_test.go', 'TestBashCancel', 'if d := time.Since(start); d > 6*time.Second {', None,
     ('B-risk', 'cancel took <= 6s (sleep 30)', LB, 'S', '')),
    ('tool/builtin/shell_test.go', 'TestBashCancel', 'time.AfterFunc(200*time.Millisecond, cancel)', None,
     ('C', 'cancel trigger 200ms', '', '', '')),
    ('tool/builtin/shell_test.go', 'TestBashTimeoutStopsTheTree', 'if d := time.Since(start); d > 6*time.Second {', None,
     ('B-risk', 'timeout 1s stop took <= 6s (sleep 30)', 'proctree FakeClock (shell.go:103)', 'M', '')),
    ('tool/builtin/shell_test.go', 'TestBashTimeoutStopsTheTree', 'time.Sleep(3 * time.Second)', None,
     ('A', 'marker absent 3s after a 2s background writer', 'process-side: replace sleep 2 with a wait on a file the test never creates; check tree empty', 'M', 'real process')),
    ('acpserver/mcp_test.go', 'TestStartupWait', 'cfg := writeMCP(t, stdioEntry(t, "fx", map[string]string{mcptest.EnvDelay: "1500ms"}))', None,
     ('D', "EnvDelay 1500ms feeds TestStartupWait's startup-wait assertion", 'S6 hold file (R31); EnvDelay removed with its last user', 'M', "R13 (P0): joins TestStartupWait's D row, R31, P4")),
    ('acpserver/minioncanceltree_0089_test.go', 'TestMinionCancelEndsToolTree_0089', 'command := "trap \'\' TERM; exec sleep 20 3>" + strconv.Quote(h.path)', None,
     ('C', 'child-process lifetime; the test kills or cancels it', '', '', 'R13 child sleep (P0)')),
    ('acpserver/minioncanceltree_0089_windows_test.go', 'TestMinionCancelEndsToolTree_0089', 'command := fmt.Sprintf("exec 3<>/dev/tcp/127.0.0.1/%d; sleep 20", h.port())', None,
     ('C', 'child-process lifetime; the test kills or cancels it', '', '', 'R13 child sleep (P0)')),
    ('acpserver/notices_test.go', 'noticeMCP', 'env[mcptest.EnvDelay] = "1500ms"', None,
     ('A', 'notice expected only if the first prompt comes within 1.5 s (F8)', 'S6 hold file (R31); EnvDelay removed with its last user', 'M', 'R13 (P0): the three notices tests join R1 through S6, P4')),
    ('acpserver/prompt_test.go', 'TestCancelBlockedBash', 'model := llmtest.NewScript(llmtest.ToolCall("b1", "bash", toolArgs(t, map[string]string{"command": "sleep 30"})))', None,
     ('C', 'child-process lifetime; the test kills or cancels it', '', '', 'R13 child sleep (P0)')),
    ('acpserver/prompt_test.go', 'TestCancelBlockedBash', 'resp, err := prompt(t, c, id, "sleep")', None,
     ('N', 'a prompt text', '', '', 'R13 string (P0)')),
    ('acpserver/prompt_test.go', 'TestOnePromptAtATime', 'model := llmtest.NewScript(llmtest.ToolCall("b1", "bash", toolArgs(t, map[string]string{"command": "sleep 30"})))', None,
     ('C', 'child-process lifetime; the test kills or cancels it', '', '', 'R13 child sleep (P0)')),
    ('acpserver/settings_test.go', 'TestSessionSettingsApplied', 'cfg := writeMCP(t, stdioEntry(t, "fx", map[string]string{mcptest.EnvDelay: "5s"}))', None,
     ('D', 'EnvDelay 5s feeds TestSessionSettingsApplied', 'S6 hold file (R31); EnvDelay removed with its last user', 'M', "R13 (P0): joins TestSessionSettingsApplied's D row, R31, P4")),
    ('agent/agent_test.go', 'TestCancelDuringTool', 's := llmtest.NewScript(llmtest.ToolCall("b1", "bash", args(t, map[string]string{"command": "sleep 30"})))', None,
     ('C', 'child-process lifetime; the test kills or cancels it', '', '', 'R13 child sleep (P0)')),
    ('agent/agent_test.go', 'TestCancelDuringTool', 'for ev, err := range a.Run(ctx, tool.Env{Cwd: t.TempDir()}, nil, user("sleep")) {', None,
     ('N', 'a prompt text', '', '', 'R13 string (P0)')),
    ('internal/cli/line_test.go', 'TestLineSessionTurn', 'if !strings.Contains(h.stderr.String(), "0s") {', None,
     ('N', 'a duration or a word as data', '', '', 'R13 string (P0)')),
    ('internal/cli/render/status_test.go', 'TestStatusLine', '{"no size, no bar", 1500 * time.Millisecond, 10, 0, nil, glyph.Unicode(), "2s"},', None,
     ('N', 'a duration or a word as data', '', '', 'R13 string (P0)')),
    ('internal/config/resolve_test.go', 'TestDefaultsEqualCode', '{"maxTimeout", s.MaxTimeout().String(), "10m0s"},', None,
     ('N', 'a duration or a word as data', '', '', 'R13 string (P0)')),
    ('internal/config/resolve_test.go', 'TestDefaultsEqualCode', '{"startupWait", s.MCPStartupWait().String(), "10s"},', None,
     ('N', 'a duration or a word as data', '', '', 'R13 string (P0)')),
    ('internal/config/resolve_test.go', 'TestDefaultsEqualCode', '{"stopGrace", s.MCPStopGrace().String(), "500ms"},', None,
     ('N', 'a duration or a word as data', '', '', 'R13 string (P0)')),
    ('internal/config/resolve_test.go', 'TestDefaultsEqualCode', '{"stopTimeout", s.MCPStopTimeout().String(), "2s"},', None,
     ('N', 'a duration or a word as data', '', '', 'R13 string (P0)')),
    ('internal/proctree/ladder_0087_unix_test.go', '?', "const leftMember = `trap '' TERM; sleep 30 & exit 0`", None,
     ('C', 'child-process lifetime; the test kills or cancels it', '', '', 'R13 child sleep (P0)')),
    ('internal/proctree/ladder_0087_unix_test.go', 'TestSurvivorOfSIGKILLReported_0087', '_, tr := startWatched(t, "sleep", "30")', None,
     ('C', 'child-process lifetime; the test kills or cancels it', '', '', 'R13 child sleep (P0)')),
    ('internal/proctree/ladder_0087_unix_test.go', 'perMemberCase', 'cmd, tr := startWatched(t, "sleep", "30")', None,
     ('C', 'child-process lifetime; the test kills or cancels it', '', '', 'R13 child sleep (P0)')),
    ('llm/provider/cache_test.go', 'TestCacheWire', '{id: "claude", model: "claude-haiku-5-5", cache: llm.CacheShort, top: "5m", system: "5m"},', None,
     ('N', 'a duration or a word as data', '', '', 'R13 string (P0)')),
    ('llm/provider/cache_test.go', 'TestCacheWire', '{id: "claude", model: "claude-haiku-5-5", cache: llm.CacheLong, top: "1h", system: "1h"},', None,
     ('N', 'a duration or a word as data', '', '', 'R13 string (P0)')),
    ('llm/provider/cache_test.go', 'TestCacheWire', '{id: "kilo", model: "anthropic/claude-haiku-5.5", cache: llm.CacheShort, top: "5m", header: "X-KiloCode-TaskId", value: "sess-1"},', None,
     ('N', 'a duration or a word as data', '', '', 'R13 string (P0)')),
    ('llm/provider/cache_test.go', 'TestCacheWire', '{id: "opencode-zen", model: "claude-haiku-5-5", cache: llm.CacheLong, top: "1h", system: "1h", header: "x-opencode-session", value: "sess-1"},', None,
     ('N', 'a duration or a word as data', '', '', 'R13 string (P0)')),
    ('llm/provider/limit_test.go', 'TestWireLimits', 'geminiQuota("GenerateRequestsPerDayPerProjectPerModel-FreeTier", "120s"), llm.LimitDaily, "RESOURCE_EXHAUSTED",', None,
     ('N', 'a duration or a word as data', '', '', 'R13 string (P0)')),
    ('llm/provider/limit_test.go', 'TestWireLimits', 'geminiQuota("GenerateRequestsPerMinutePerProjectPerModel-FreeTier", "120s"), llm.LimitRate, "RESOURCE_EXHAUSTED",', None,
     ('N', 'a duration or a word as data', '', '', 'R13 string (P0)')),
    ('llm/provider/limit_test.go', 'TestWirePerDay', 'day := geminiQuota("GenerateRequestsPerDayPerProjectPerModel-FreeTier", "120s")', None,
     ('N', 'a duration or a word as data', '', '', 'R13 string (P0)')),
    ('llm/provider/wire_test.go', 'TestWireRateLimitResets', '{"openai", "gpt-6-luna", "x-ratelimit-reset-requests", func() string { return "90s" }, 90 * time.Second, 90 * time.Second},', None,
     ('N', 'a duration or a word as data', '', '', 'R13 string (P0)')),
    ('llm/provider/wire_test.go', 'TestWireRateLimitResets', '{"huggingface", "deepseek-ai/DeepSeek-V4-Flash-0731", "x-ratelimit-reset-requests", func() string { return "90s" }, 90 * time.Second, 90 * time.Second},', None,
     ('N', 'a duration or a word as data', '', '', 'R13 string (P0)')),
    ('mcpclient/fixture_0087_test.go', 'stall', 'time.Sleep(time.Millisecond)', None,
     ('C', "poll for the reader's flag, no deadline", '', '', 'added by e8e8691 (MADR F3); classified in P0')),
    ('mcpclient/manager_test.go', 'TestCallTimeout', 't.Fatalf("sleep = %+v", res)', None,
     ('N', 'a failure message', '', '', 'R13 string (P0)')),
    ('mcpclient/mcptest/mcptest.go', 'NewServer', 'mcp.AddTool(s, &mcp.Tool{Name: "sleep", Description: "Sleep, then answer."},', None,
     ('N', "the sleep tool's name; its wait is :86 (F)", '', '', 'R13 string (P0)')),
    ('mcpclient/mcptest/mcptest.go', 'ServeStdioIfAsked', 'case "sleep":', None,
     ('N', "the sleep mode's name; its wait is childLife (C)", '', '', 'R13 string (P0)')),
    ('mcpclient/stop_0087_z_test.go', '?', 'const heldCommand = `trap \'\' TERM; : > "$MARK"; sleep 30`', None,
     ('C', 'child-process lifetime; the test kills or cancels it', '', '', 'R13 child sleep (P0)')),
    ('tool/builtin/shell_0087_unix_test.go', '?', 'const heldMember = `(trap \'\' TERM; exec sleep 30 3>"$HELD") >/dev/null 2>&1 &`', None,
     ('C', 'child-process lifetime; the test kills or cancels it', '', '', 'R13 child sleep (P0)')),
    ('tool/builtin/shell_0087_unix_test.go', '?', 'const heldMemberFromBirth = `trap \'\' TERM; (exec sleep 30 3>"$HELD") >/dev/null 2>&1 &`', None,
     ('C', 'child-process lifetime; the test kills or cancels it', '', '', 'R13 child sleep (P0)')),
    ('tool/builtin/shell_test.go', 'TestBashTimeoutStopsTheTree', 'r := runBash(t, testOptions(t), env, map[string]any{"command": "(sleep 2; echo late > marker) & sleep 30", "timeout": 1})', None,
     ('A', "the 2 s background writer behind :96's 3 s window", 'process-side: the writer waits on a file the test never creates (P6 step 4)', 'M', 'R13 (P0): converted with the :96 site')),
    ('tool/builtin/shell_test.go', 'TestBashTermBeforeKill', 'runBash(t, testOptions(t), env, map[string]any{"command": "trap \'echo cleaned > trapped; exit 0\' TERM; sleep 30 & wait", "timeout": 1})', None,
     ('C', 'child-process lifetime; the test kills or cancels it', '', '', 'R13 child sleep (P0)')),
    ('internal/testwait/testwait_test.go', 'fireNow', 'deadline, ok := t.Deadline()', None,
     ('N', 'the deadline read to fix the fake now; no wait', '', '', "P0: the guard's own self-test")),
    ('internal/testwait/testwait_test.go', 'TestChildHangDumpsThenFails', 'out, err := runChild(t, "hang", "1h")', None,
     ('C', "the child's -test.timeout, a hang guard; its own timer fires at once", '', '', "P0: the guard's own self-test")),
    ('internal/testwait/testwait_test.go', 'TestChildAfterHangAndCleanup', 'out, err := runChild(t, "after-hang-and-cleanup", "1h")', None,
     ('C', "the child's -test.timeout, a hang guard; its own timers fire at once", '', '', "P0: the guard's own self-test")),
    ('internal/testwait/testwait_test.go', 'TestChildBubbleHang', 'out, err := runChild(t, "bubble-hang", "1h")', None,
     ('C', "the child's -test.timeout, a hang guard; the bubble's guard fires when the bubble blocks", '', '', "P0: the guard's own self-test")),
    ('internal/testwait/testwait_test.go', 'TestChildNewInBubble', 'out, err := runChild(t, "new-in-bubble", "1h")', None,
     ('C', "the child's -test.timeout, a hang guard; New fails at once on the misuse", '', '', "P0 pass 2: the guard's own self-test")),
]


@dataclass(frozen=True)
class Tables:
    """The hand-kept tables: the built-in ones, or a fixture's from --classes."""

    classes: list
    extra: list
    probe_files: frozenset
    t1_planned: frozenset
    keep: frozenset


def built_in() -> Tables:
    return Tables(CLASSES, EXTRA, PROBE_FILES, T1_PLANNED, KEEP)


def load_tables(path: str) -> Tables:
    """A JSON object: classes [[file, func, text, n, [class, waits, seam, size, note]]], extra [[file, text, class,
    waits, seam, size, note]], probe_files [file], t1_planned [[file, func]], keep [[file, func, text]]."""
    with open(path, encoding="utf-8") as fh:
        data = json.load(fh)
    return Tables(
        [(e[0], e[1], e[2], e[3], tuple(e[4])) for e in data.get("classes", [])],
        [tuple(e) for e in data.get("extra", [])],
        frozenset(data.get("probe_files", [])),
        frozenset(tuple(e) for e in data.get("t1_planned", [])),
        frozenset((e[0], e[1], norm(e[2])) for e in data.get("keep", [])),
    )


@dataclass
class Site:
    file: str
    line: int
    func: str
    tag: str
    kind: str
    dur: str
    heur: str
    text: str
    body: str
    cls: str = ""
    waits: str = ""
    seam: str = ""
    size: str = ""
    note: str = ""
    rec: str = ""
    source: str = ""


@dataclass
class GoFile:
    path: str
    raw: list[str]
    stripped: str
    lines: list[str]
    literals: list[tuple[int, str]]
    bubbles: list[tuple[int, int]]
    funcs: list[tuple[int, int, str]]
    tag: str = ""
    sites: list[Site] = field(default_factory=list)


def lex(src: str) -> tuple[str, list[tuple[int, str]]]:
    """Blank comments, strings and runes, keeping newlines and length; return the string literals by line."""
    out: list[str] = []
    lits: list[tuple[int, str]] = []
    i, n, line = 0, len(src), 1
    while i < n:
        c = src[i]
        if src.startswith("//", i):
            j = src.find("\n", i)
            j = n if j < 0 else j
            out.append(" " * (j - i))
        elif src.startswith("/*", i):
            j = src.find("*/", i + 2)
            j = n if j < 0 else j + 2
            out.append("".join(ch if ch == "\n" else " " for ch in src[i:j]))
        elif c == "`":
            j = src.find("`", i + 1)
            j = n if j < 0 else j + 1
            lits.append((line, src[i + 1 : j - 1]))
            out.append("".join(ch if ch == "\n" else " " for ch in src[i:j]))
        elif c in "\"'":
            j = i + 1
            while j < n and src[j] != c and src[j] != "\n":
                j += 2 if src[j] == "\\" else 1
            j = min(j + 1, n)
            if c == '"':
                lits.append((line, src[i + 1 : j - 1]))
            out.append(c + " " * (j - i - 2) + c if j - i >= 2 else " " * (j - i))
        else:
            out.append(c)
            j = i + 1
        line += src.count("\n", i, j)
        i = j
    return "".join(out), lits


def match_brace(s: str, open_idx: int) -> int:
    depth = 0
    for k in range(open_idx, len(s)):
        if s[k] == "{":
            depth += 1
        elif s[k] == "}":
            depth -= 1
            if depth == 0:
                return k
    return len(s) - 1


def line_of(s: str, idx: int) -> int:
    return s.count("\n", 0, idx) + 1


def bubbles(stripped: str) -> list[tuple[int, int]]:
    """Line ranges of the closures passed to synctest.Test or synctest.Run."""
    ranges = []
    for m in re.finditer(r"synctest\.(Test|Run)\(", stripped):
        f = stripped.find("func(", m.end())
        if f < 0:
            continue
        depth, k = 0, f + 4
        while k < len(stripped):
            if stripped[k] == "(":
                depth += 1
            elif stripped[k] == ")":
                depth -= 1
                if depth == 0:
                    break
            k += 1
        b = stripped.find("{", k)
        ranges.append((line_of(stripped, b), line_of(stripped, match_brace(stripped, b))))
    return ranges


def funcs(lines: list[str]) -> list[tuple[int, int, str]]:
    """(start, end, name) of the top-level funcs, in gofmt layout."""
    out, cur, start = [], None, 0
    for i, ln in enumerate(lines, 1):
        if ln.startswith("func "):
            m = re.match(r"func (?:\([^)]*\)\s*)?(\w+)", ln)
            cur, start = (m.group(1) if m else "?"), i
            if ln.rstrip().endswith("}"):
                out.append((start, i, cur))
                cur = None
        elif cur and ln.startswith("}"):
            out.append((start, i, cur))
            cur = None
    return out


def duration(text: str) -> float | None:
    m = DUR.search(text)
    if not m:
        return None
    if m.group(1):
        return float(m.group(1)) * UNIT[m.group(2)]
    return UNIT[m.group(3)]


def case_body(lines: list[str], i: int) -> list[str]:
    """The lines after a 'case <-time.After' up to the next case, default or closing brace."""
    body = []
    indent = len(lines[i - 1]) - len(lines[i - 1].lstrip("\t"))
    for ln in lines[i : i + 12]:
        ind = len(ln) - len(ln.lstrip("\t"))
        s = ln.strip()
        if ind <= indent and (s.startswith("case ") or s.startswith("default") or s.startswith("}")):
            break
        body.append(s)
    return body


def heuristic(kind: str, text: str, dur: float | None, body: list[str], in_bubble: bool) -> str:
    if in_bubble:
        return "X-synctest"
    if kind.startswith("context."):
        return "C" if dur is not None and dur >= 10 else "B?ctx"
    if kind == "After" and "case" in text:
        if any(FAILS.search(b) for b in body):
            return "B-ok" if dur is not None and dur >= 10 else "B-risk"
        return "A?window"
    if kind == "Sleep":
        return "A?sleep"
    if kind in ("Since", "Until", "Now().Add("):
        return "R-deadline"
    return "R-" + kind


def tag_of(path: str, src: str) -> str:
    m = re.search(r"^//go:build (.+)$", src, re.M)
    if m:
        return m.group(1).strip()
    base = os.path.basename(path)
    for t in ("_windows", "_linux", "_darwin", "_unix"):
        if t + "_test.go" in base or base.endswith(t + ".go"):
            return t[1:]
    return ""


def wanted(path: str) -> bool:
    if path.endswith("_test.go"):
        return True
    return os.path.basename(os.path.dirname(path)).endswith("test") and path.endswith(".go")


def norm(text: str) -> str:
    return " ".join(text.split())


def load(root: str, rel: str) -> GoFile:
    with open(os.path.join(root, rel), encoding="utf-8", errors="replace") as fh:
        src = fh.read()
    stripped, lits = lex(src)
    lines = stripped.split("\n")
    return GoFile(rel, src.split("\n"), stripped, lines, lits, bubbles(stripped), funcs(lines), tag_of(rel, src))


def func_at(gf: GoFile, line: int) -> str:
    return next((n for a, b, n in gf.funcs if a <= line <= b), "?")


def scan(gf: GoFile) -> None:
    seen: set[int] = set()

    def add(i: int, kind: str) -> None:
        if i in seen:
            return
        seen.add(i)
        raw = gf.raw[i - 1]
        dur = duration(raw)
        body = case_body(gf.raw, i) if kind == "After" else []
        inb = any(a <= i <= b for a, b in gf.bubbles)
        gf.sites.append(
            Site(gf.path, i, func_at(gf, i), gf.tag, kind, "" if dur is None else f"{dur:g}",
                 heuristic(kind, raw.strip(), dur, body, inb), raw.strip(), " | ".join(body)[:160])
        )

    for i, ln in enumerate(gf.lines, 1):
        m = SITE.search(ln)
        if m:
            g = m.group(0)
            if m.group(1):
                kind = m.group(1)
            elif m.group(2):
                kind = "context.With" + m.group(2) + (m.group(3) or "")
            else:
                kind = "t.Deadline" if "Deadline()" in g else "Now().Add("
            add(i, kind)
    for i, lit in gf.literals:
        if STRDUR.match(lit):
            add(i, "strdur")
        elif CHILD_SLEEP.search(lit):
            add(i, "childsleep")
    gf.sites.sort(key=lambda s: s.line)


def default_class(s: Site, probe_files: frozenset) -> tuple[str, str, str, str, str]:
    if s.file in probe_files:
        return ("P", "manual probe harness wait", "", "", "Makefile probe-*; not CI/preflight")
    if s.heur == "X-synctest":
        return ("X", "inside synctest.Test", "", "", "")
    dur = float(s.dur) if s.dur else None
    if s.heur == "R-deadline" and (FIXTURE.search(s.text) or (dur and dur >= 3600)):
        return ("N", "time value as data", "", "", "")
    if s.heur == "B-ok":
        return ("B-ok", s.body[:80], "", "", "")
    if s.heur == "C":
        return ("C", "ctx >= 10s", "", "", "")
    if s.heur == "B-risk" and dur and dur < 10:
        return ("B-risk", s.body[:80], LB, "S", "")
    if s.heur == "B-risk" and "defectBound" in s.text:
        return ("B-ok", s.body[:80], "", "", "defectBound = 20s (miniontask_0089_test.go:44)")
    if s.heur == "B-risk" and "closedBound" in s.text:
        return ("B-risk", s.body[:80], LB, "S", "closedBound = 5s (fileclosed_0089_test.go:17)")
    if s.heur == "A?sleep" and re.search(
        r"helperLife|holderLife|childLife|time\.Hour|time\.Minute|60 \* time\.Second", s.text
    ):
        return ("C", "child-process lifetime; the test kills it", "", "", "")
    if s.file == "internal/cli/editor/keys_test.go" and s.func == "feed":
        return ("X", "feed: its 3 callers are inside synctest.Test", "", "", "verified by caller")
    if s.file == "llm/provider/retry_example_test.go" and s.func == "streamWithRetry":
        return ("X", "streamWithRetry: its 3 callers are inside synctest.Test", "", "", "verified by caller")
    return ("UNREVIEWED", s.text[:80], "", "", s.heur)


def record_of(gf: GoFile, line: int, func: str) -> str:
    start = next((a for a, b, _ in gf.funcs if a <= line <= b), 1)
    found = None
    for i in range(max(1, start - 25), start):
        for m in REC.finditer(gf.raw[i - 1]):
            found = m.group(1)
    if found:
        return found
    for text in (func, os.path.basename(gf.path)):
        m = SUF.search(text)
        if m:
            return m.group(1)
    for i in range(start, min(len(gf.raw), line + 1)):
        m = REC.search(gf.raw[i - 1])
        if m:
            return m.group(1)
    return "?"


def class_index(entries: list) -> tuple[dict, dict]:
    whole: dict = {}
    nth: dict = {}
    for f, fn, tx, i, val in entries:
        key = (f, fn, norm(tx))
        if i is None:
            whole[key] = tuple(val)
        else:
            nth[(key, i)] = tuple(val)
    return whole, nth


def classify(files: dict[str, GoFile], tables: Tables) -> tuple[list[Site], list[str], set]:
    """Give every site its class; place the EXTRA sites. Returns the sites, the EXTRA problems and the used keys."""
    whole, nth = class_index(tables.classes)
    used: set = set()
    sites: list[Site] = []
    for gf in files.values():
        occ: collections.Counter = collections.Counter()
        for s in gf.sites:
            key = (s.file, s.func, norm(s.text))
            n = occ[key]
            occ[key] += 1
            val, src = None, "rule"
            if s.file not in tables.probe_files:
                if (key, n) in nth:
                    val, src = nth[(key, n)], "entry"
                    used.add((key, n))
                elif key in whole:
                    val, src = whole[key], "entry"
                    used.add((key, None))
            if val is None:
                val = default_class(s, tables.probe_files)
            s.cls, s.waits, s.seam, s.size, s.note = val
            s.source = src
            s.rec = record_of(gf, s.line, s.func)
            sites.append(s)
    problems = []
    for f, text, c, w, seam, z, note in tables.extra:
        gf = files.get(f)
        if gf is None:
            problems.append(f"EXTRA missing file: {f} `{text}`")
            continue
        hits = [i for i, ln in enumerate(gf.raw, 1) if text in ln]
        if len(hits) != 1:
            problems.append(f"EXTRA {'missing' if not hits else 'ambiguous'}: {f} `{text}` ({len(hits)} lines)")
            continue
        i = hits[0]
        if any(s.file == f and s.line == i for s in sites):
            continue
        fn = func_at(gf, i)
        sites.append(Site(f, i, fn, gf.tag, "compare", "", "compare", gf.raw[i - 1].strip(), "", c, w, seam, z,
                          note + " (comparison search)", record_of(gf, i, fn), "extra"))
    sites.sort(key=lambda s: (s.file, s.line))
    return sites, problems, used


def unused_entries(entries: list, used: set, scope: set[str] | None) -> list[str]:
    out = []
    for f, fn, tx, i, val in entries:
        if scope is not None and f not in scope:
            continue
        if ((f, fn, norm(tx)), i) not in used:
            out.append(f"{f} {fn} `{tx}`{'' if i is None else f' #{i}'} ({val[0]})")
    return out


def package_funcs(files: dict[str, GoFile]) -> dict[str, dict[str, str]]:
    """Per directory: plain function name -> stripped body, over the scanned files.

    Methods are left out: a call x.m( cannot be told apart by name from another type's m, so a method is
    reached through its receiver type instead (see r39)."""
    out: dict[str, dict[str, str]] = collections.defaultdict(dict)
    for gf in files.values():
        d = os.path.dirname(gf.path)
        for a, b, name in gf.funcs:
            if gf.lines[a - 1].startswith("func ("):
                continue
            out[d][name] = out[d].get(name, "") + "\n".join(gf.lines[a - 1 : b]) + "\n"
    return out


def io_path(name: str, body: dict[str, str], depth: int, seen: set[str], text: str | None = None) -> list[str]:
    """The chain from name (whose body is text, or body[name]) to a function that touches real I/O, or []."""
    if text is None:
        text = body.get(name, "")
    m = REAL_IO.search(text)
    if m:
        return [f"{name} ({m.group(0).rstrip('(')})"]
    if depth == 0:
        return []
    for callee in dict.fromkeys(CALL.findall(text)):
        if callee in body and callee not in seen:
            seen.add(callee)
            sub = io_path(callee, body, depth - 1, seen)
            if sub:
                return [name] + sub
    return []


def callers_of(name: str, body: dict[str, str], depth: int) -> set[str]:
    """Test functions that reach name through at most depth calls."""
    found, frontier = set(), {name}
    for _ in range(depth + 1):
        nxt = set()
        for fn, text in body.items():
            if fn in frontier or fn in found:
                continue
            if any(re.search(r"\b" + re.escape(f) + r"\b", text) for f in frontier):
                nxt.add(fn)
        found |= nxt
        frontier = nxt
        if not frontier:
            break
    return {f for f in found if f.startswith("Test")}


def planned_t1(s: Site, t1_planned: frozenset) -> bool:
    return s.cls in GATED and (s.seam.startswith("synctest") or (s.file, s.func) in t1_planned)


def receiver(gf: GoFile, line: int) -> str:
    """The receiver type of the method that holds line, or "" for a plain function."""
    start = next((a for a, b, _ in gf.funcs if a <= line <= b), 0)
    m = re.match(r"func \(\s*\w*\s*\*?(\w+)", gf.lines[start - 1]) if start else None
    return m.group(1) if m else ""


def r39(files: dict[str, GoFile], sites: list[Site], tables: Tables) -> tuple[list[str], list[str]]:
    """(violations in today's bubbles, flags on planned T1 sites)."""
    body = package_funcs(files)
    violations = []
    for gf in files.values():
        b = body[os.path.dirname(gf.path)]
        for a, e, name in gf.funcs:
            if not any(a <= x <= e for x, _ in gf.bubbles):
                continue
            chain = io_path(name, b, CALL_DEPTH, {name}, "\n".join(gf.lines[a - 1 : e]))
            if chain:
                violations.append(f"{gf.path} {name}: " + " -> ".join(chain))
    flags = []
    done: set[tuple[str, str]] = set()
    for s in sites:
        if not planned_t1(s, tables.t1_planned) or (s.file, s.func) in done:
            continue
        done.add((s.file, s.func))
        b = body[os.path.dirname(s.file)]
        recv = receiver(files[s.file], s.line)
        # A method is reached through its type, not its name (Run would match every t.Run).
        tests = {s.func} if s.func.startswith("Test") else callers_of(recv or s.func, b, CALL_DEPTH)
        if not recv:
            tests.add(s.func)
        for t in sorted(tests):
            chain = io_path(t, b, CALL_DEPTH, {t})
            if chain:
                flags.append(f"{s.file}:{s.line} {s.func} (test {t}): " + " -> ".join(chain))
                break
    return violations, flags


def recheck(files: dict[str, GoFile], sites: list[Site]) -> list[str]:
    out = []
    for s in sites:
        if s.cls == "X" and s.heur != "X-synctest" and "verified by caller" not in s.note and "verified" not in s.note:
            out.append(f"X not in a bubble: {s.file}:{s.line} {s.func} `{s.text}`")
        if s.cls == "C" and s.heur in ("B-risk", "B-ok"):
            out.append(f"C whose case fails the test: {s.file}:{s.line} {s.func} `{s.text}`")
    return out


def walk(root: str) -> list[str]:
    out = []
    for dp, dn, fn in os.walk(root):
        dn[:] = sorted(d for d in dn if d not in (".git", "vendor", "node_modules", "testdata"))
        for f in sorted(fn):
            rel = os.path.relpath(os.path.join(dp, f), root).replace(os.sep, "/")
            if wanted(rel):
                out.append(rel)
    return out


def table(fh, rows, cols) -> None:
    fh.write("| " + " | ".join(c for c, _ in cols) + " |\n")
    fh.write("|" + "|".join(" --- " for _ in cols) + "|\n")
    for r in rows:
        fh.write("| " + " | ".join(str(fn(r)).replace("|", "\\|") for _, fn in cols) + " |\n")
    fh.write("\n")


def write_md(path: str, sites: list[Site], violations, flags, checks, problems, unused) -> None:
    by = collections.Counter(s.cls for s in sites)
    cols = [("site", lambda s: f"{s.file}:{s.line}"), ("function", lambda s: s.func), ("tag", lambda s: s.tag),
            ("class", lambda s: s.cls), ("waits for", lambda s: s.waits), ("seam", lambda s: s.seam),
            ("size", lambda s: s.size), ("record", lambda s: s.rec), ("note", lambda s: s.note)]
    with open(path, "w", encoding="utf-8") as fh:
        fh.write("# Wall-clock test survey\n\nWritten by scripts/wallclock_survey.py (0095-MADR R37).\n\n")
        fh.write("## Totals by class\n\n")
        table(fh, [k for k in ORDER if by.get(k)] + ["total"],
              [("class", lambda k: k), ("sites", lambda k: len(sites) if k == "total" else by[k]),
               ("meaning", lambda k: MEANING.get(k, ""))])
        pk: dict = collections.defaultdict(collections.Counter)
        for s in sites:
            pk[os.path.dirname(s.file)][s.cls] += 1
        fh.write("## By package (A, D, B-risk)\n\n")
        table(fh, sorted((p for p in pk.items() if p[1]["A"] + p[1]["D"] + p[1]["B-risk"]),
                         key=lambda p: (-(p[1]["A"] * 100 + p[1]["D"] * 10 + p[1]["B-risk"]), p[0])),
              [("package", lambda p: p[0]), ("A", lambda p: p[1]["A"]), ("D", lambda p: p[1]["D"]),
               ("B-risk", lambda p: p[1]["B-risk"]), ("all sites", lambda p: sum(p[1].values()))])
        for title, keep in (("A and D sites", ("A", "D")), ("B-risk sites", ("B-risk",)),
                            ("UNREVIEWED sites", ("UNREVIEWED",))):
            rows = [s for s in sites if s.cls in keep]
            if rows:
                fh.write(f"## {title}\n\n")
                table(fh, rows, cols)
        for title, items in (("R39 violations (a bubble that holds real I/O)", violations),
                             ("R39 flags on planned T1 sites (re-map)", flags),
                             ("Re-check (R7, R11)", checks), ("EXTRA problems", problems),
                             ("Entries that matched no site", unused)):
            fh.write(f"## {title}\n\n")
            fh.write("".join(f"* {x}\n" for x in items) if items else "None.\n")
            fh.write("\n")
        fh.write("## All other sites (B-ok, C, F, N, I, P, X)\n\n")
        table(fh, [s for s in sites if s.cls not in ("A", "D", "B-risk", "UNREVIEWED")], cols)


def write_tsv(path: str, sites: list[Site]) -> None:
    names = ["file", "line", "func", "tag", "kind", "dur_s", "heuristic", "class", "source", "waits", "seam", "size",
             "record", "note", "text"]
    with open(path, "w", encoding="utf-8") as fh:
        fh.write("\t".join(names) + "\n")
        for s in sites:
            vals = [s.file, s.line, s.func, s.tag, s.kind, s.dur, s.heur, s.cls, s.source, s.waits, s.seam, s.size,
                    s.rec, s.note, s.text]
            fh.write("\t".join(str(v).replace("\t", " ") for v in vals) + "\n")


def parse_args(argv: list[str]) -> argparse.Namespace:
    p = argparse.ArgumentParser(description=__doc__.split("\n\n")[0])
    p.add_argument("--root", default=os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
    p.add_argument("--files", nargs="+", help="limit the report and --check to these files (root-relative)")
    p.add_argument("--md", help="write the full survey as Markdown")
    p.add_argument("--tsv", help="write one row per site")
    p.add_argument("--classes", help="a JSON object of tables in place of the built-in ones (see load_tables)")
    p.add_argument("--check", action="store_true", help="exit 1 on a gated site in scope (gate G6)")
    return p.parse_args(argv)


def main(argv: list[str]) -> int:
    if sys.version_info < (3, 12):
        print("wallclock_survey.py: Python 3.12 or later is required", file=sys.stderr)
        return 2
    args = parse_args(argv)
    root = os.path.abspath(args.root)
    if not os.path.isdir(root):
        print(f"wallclock_survey.py: no such directory: {root}", file=sys.stderr)
        return 2
    tables = load_tables(args.classes) if args.classes else built_in()
    files = {}
    for rel in walk(root):
        gf = load(root, rel)
        scan(gf)
        files[rel] = gf
    sites, problems, used = classify(files, tables)
    scope = None
    if args.files:
        scope = {f.replace(os.sep, "/") for f in args.files}
        missing = sorted(f for f in scope if f not in files)
        if missing:
            print("wallclock_survey.py: not a scanned file: " + ", ".join(missing), file=sys.stderr)
            return 2
    in_scope = [s for s in sites if scope is None or s.file in scope]
    violations, flags = r39(files, sites, tables)
    if scope is not None:
        violations = [v for v in violations if v.split(" ", 1)[0] in scope]
        flags = [f for f in flags if f.split(":", 1)[0] in scope]
        problems = [p for p in problems if any(f in p for f in scope)]
    checks = recheck(files, in_scope)
    unused = unused_entries(tables.classes, used, scope)
    by = collections.Counter(s.cls for s in in_scope)
    print(f"wallclock_survey: {len(in_scope)} sites in {len({s.file for s in in_scope})} files")
    for k in ORDER:
        if by.get(k):
            print(f"{k}\t{by[k]}")
    for title, items in (("R39 violation", violations), ("R39 flag", flags), ("re-check", checks),
                         ("EXTRA problem", problems), ("unused entry", unused)):
        for x in items:
            print(f"{title}: {x}")
    if args.md:
        write_md(args.md, in_scope, violations, flags, checks, problems, unused)
    if args.tsv:
        write_tsv(args.tsv, in_scope)
    if not args.check:
        return 0
    failed = False
    for s in in_scope:
        if s.cls in GATED and (s.file, s.func, norm(s.text)) not in tables.keep:
            print(f"FAIL {s.cls} {s.file}:{s.line} {s.func} `{s.text}`")
            failed = True
    for x in problems:
        print(f"FAIL {x}")
        failed = True
    for x in violations:
        print(f"FAIL R39 {x}")
        failed = True
    return 1 if failed else 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
