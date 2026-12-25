package acpserver

import (
	"fmt"
	"net"
	"slices"
	"sync"
	"testing"

	acp "github.com/maccavelli/acp-go-sdk2"
	"golang.org/x/sys/windows"

	"github.com/maccavelli/gobble-cli/internal/proctree"
	"github.com/maccavelli/gobble-cli/llm/llmtest"
	"github.com/maccavelli/gobble-cli/tool/builtin"
)

// A minion's deaf tool process at the user's cancel of the minion, Windows'
// half (0089-MADR B25, L17; 0087-MADR R4, R97 as built in its P1): the tool's
// job is terminated while its leader still runs, the call returns, and the
// run ends by its cause. Windows has no graceful signal, so the ladder is the
// job's: frozen, listed, each member held, terminated, waited for, then the
// leader reaped. proctree's clock is a fake one never advanced, so neither
// the tool's timeout nor End's WaitDelay can fire: only the members' end
// returns End. Every wait is on an event (the tool's connection accepted, the
// run's done), so no wall-clock deadline decides the leg.

// treeSteps records the steps proctree's trees take, in order.
type treeSteps struct {
	mu  sync.Mutex
	evs []proctree.Event
}

// recordTreeSteps sets proctree's hook for the test.
func recordTreeSteps(t *testing.T) *treeSteps {
	t.Helper()
	r := &treeSteps{}
	t.Cleanup(proctree.SetHook(r.add))
	return r
}

func (r *treeSteps) add(e proctree.Event) {
	r.mu.Lock()
	r.evs = append(r.evs, e)
	r.mu.Unlock()
}

func (r *treeSteps) list() []proctree.Event {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.evs)
}

// stepAt is the index of the first step op of pid (0 for any), or -1.
func stepAt(evs []proctree.Event, op string, pid int) int {
	return slices.IndexFunc(evs, func(e proctree.Event) bool { return e.Op == op && (pid == 0 || e.Pid == pid) })
}

// terminatedJob says the steps hold the tool's job terminated while its
// leader was still a member: the leader held in the snapshot, then the job
// terminated, then the leader reaped (0087-MADR R97). A leader that ended on
// its own is no longer the job's at the snapshot, so it is not held.
func terminatedJob(evs []proctree.Event) bool {
	j := stepAt(evs, "job", 0)
	if j < 0 {
		return false
	}
	leader := evs[j].Pid
	held, reaped := stepAt(evs, "snapshot", leader), stepAt(evs, "reap", leader)
	return held >= 0 && held < j && reaped > j
}

// snapshotted are the pids the job's snapshot held.
func snapshotted(evs []proctree.Event) []int {
	var pids []int
	for _, e := range evs {
		if e.Op == "snapshot" {
			pids = append(pids, e.Pid)
		}
	}
	return pids
}

// stillRunning are the pids of ps that are running processes.
func stillRunning(ps []int) []int {
	var out []int
	for _, pid := range ps {
		h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid)) //nolint:gosec // G115: a pid fits in uint32
		if err != nil {
			continue // gone
		}
		var code uint32
		if windows.GetExitCodeProcess(h, &code) == nil && code == 259 { // STILL_ACTIVE
			out = append(out, pid)
		}
		_ = windows.CloseHandle(h) //nolint:errcheck // a query handle only
	}
	return out
}

// heldConn is a loopback listener the tool's process connects to: its accept
// returns once the process runs and holds the connection.
type heldConn struct {
	ln       net.Listener
	accepted chan net.Conn
}

func newHeldConn(t *testing.T) *heldConn {
	t.Helper()
	ln, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	h := &heldConn{ln: ln, accepted: make(chan net.Conn, 1)}
	t.Cleanup(func() { _ = ln.Close() })
	go func() {
		c, err := ln.Accept()
		if err != nil {
			close(h.accepted)
			return
		}
		h.accepted <- c
	}()
	return h
}

func (h *heldConn) port() int { return h.ln.Addr().(*net.TCPAddr).Port }

// held waits until the tool's process has connected, or its run has ended
// first, which fails the test, tagged row.
func (h *heldConn) held(t *testing.T, done <-chan struct{}, row string) {
	t.Helper()
	select {
	case c, ok := <-h.accepted:
		if !ok {
			t.Fatalf("[%s] the listener failed before the tool's process connected", row)
		}
		t.Cleanup(func() { _ = c.Close() })
	case <-done:
		t.Fatalf("[%s] the tool's process never connected", row)
	}
}

// TestMinionCancelEndsToolTree_0089: a background minion's bash call runs a
// shell that holds a loopback connection and sleeps; the user's cancel of the
// minion (Agent.Cancel naming it, CauseUser) terminates the call's job while
// its leader still runs, before the reap; no process the job held is left
// running; the call returns, and the run ends cancelled, its cause's status
// (0089-MADR B25, L17; PLB25).
func TestMinionCancelEndsToolTree_0089(t *testing.T) {
	// The bash tool's own rule (0089-MADR BR119): its finder refuses
	// System32's bash.exe, the WSL launcher, and prefers Git for Windows'
	// bash; with neither usable the tool would fail the call, not B25, so the
	// leg skips, naming the tool's reason.
	if _, err := builtin.BashPath(builtin.Options{}); err != nil {
		t.Skipf("[B25,BR119] no bash the bash tool runs: %v", err)
	}
	t.Cleanup(proctree.SetClock(&proctree.FakeClock{})) // never advanced
	steps := recordTreeSteps(t)
	h := newHeldConn(t)
	b := newBG(t, "B25", Options{})
	command := fmt.Sprintf("exec 3<>/dev/tcp/127.0.0.1/%d; sleep 20", h.port())
	b.minion("s2", bashCall(t, "b1", command), llmtest.Text("stopped"))
	job := bgJob()
	job.Tools, job.ParentCall = []string{"bash"}, ""
	job.Request.Description = "look"
	started, err := (&minionTask{a: b.a, parent: b.root}).Start(t.Context(), job, nil)
	if err != nil {
		t.Fatalf("[B25] start s2: %v", err)
	}
	run := started.(*minionRun)
	t.Cleanup(func() {
		if t.Failed() {
			if reqs := b.probeOf("s2").Requests(); len(reqs) > 1 {
				t.Logf("s2's bash call's result: %s", lastToolResult(reqs[1]))
			}
		}
	})
	h.held(t, run.Done(), "B25")
	if err := b.a.Cancel(t.Context(), acp.CancelNotification{SessionId: "s2"}); err != nil {
		t.Fatalf("[B25] the user's cancel of s2: %v", err)
	}
	<-run.Done()
	evs := steps.list()
	if !terminatedJob(evs) {
		t.Errorf("[B25,L17] the cancel did not terminate the tool's job while its leader ran (the leader held, the job terminated, then the reap): %v", evs)
	}
	if left := stillRunning(snapshotted(evs)); len(left) > 0 {
		t.Errorf("[B25,L17] the job's processes %v still run after the call returned: its tree did not end", left)
	}
	b.endedWith(t, "B25", "s2", statusCancelled)
}
