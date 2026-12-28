//go:build unix

// Unix only (0089-MADR BR122): the leg freezes the MCP server with SIGSTOP,
// which Windows does not have. The stop B27 decides is mcpclient's, the same
// code on every OS; Windows' stop paths are covered by 0087's job tests (its
// R97 and R100 legs).

package acpserver

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	acp "github.com/maccavelli/acp-go-sdk2"

	"github.com/maccavelli/gobble-cli/internal/proctree"
	"github.com/maccavelli/gobble-cli/llm/llmtest"
	"github.com/maccavelli/gobble-cli/mcpclient/mcptest"
)

// A minion's MCP call deaf after its cancel (0089-MADR B27; 0087-MADR R11).
// The minion's MCP servers are its root's, one manager shared (0076-MADR R20,
// R353): a call still blocked proctree.KillGrace after its cancel stops the
// server, the root's own, so a sibling's call on it fails too, and its next
// use is as after any server exit. The call is made deaf as 0087's are: the
// server stops reading (here it is stopped with SIGSTOP), and the request is
// larger than any pipe holds, so its write blocks. The grace and the stop's
// ladder are on proctree's fake clock; every wait is on an event or a state
// read until it holds; the one bound of the test's own, on the call's return
// (BR121), only names a defect. Unix: SIGSTOP (BR122).

// bigEchoArgs are an echo call's arguments larger than any pipe holds.
func bigEchoArgs() string {
	return `{"text":"` + strings.Repeat("x", 4<<20) + `"}`
}

// serverPid reads the stubborn fixture's pid from the file it writes before
// it serves, "<server pid> <child pid>".
func serverPid(t *testing.T, path string) int {
	t.Helper()
	b, err := os.ReadFile(path) //nolint:gosec // the test's own file
	if err != nil {
		t.Fatalf("[B27] the MCP server's pids: %v", err)
	}
	f := strings.Fields(string(b))
	if len(f) == 0 {
		t.Fatalf("[B27] the MCP server's pids file is empty")
	}
	pid, err := strconv.Atoi(f[0])
	if err != nil {
		t.Fatalf("[B27] the MCP server's pid %q: %v", f[0], err)
	}
	return pid
}

// mcpWriteBlocked says some goroutine is blocked writing an MCP tool call's
// request: its stack holds mcpclient's tool call and a write parked on the
// poller.
func mcpWriteBlocked() bool {
	buf := make([]byte, 1<<22)
	buf = buf[:runtime.Stack(buf, true)]
	for g := range bytes.SplitSeq(buf, []byte("\n\n")) {
		if bytes.Contains(g, []byte("mcpclient.(*mcpTool).Run")) && bytes.Contains(g, []byte("waitWrite")) {
			return true
		}
	}
	return false
}

// callReturned says the MCP tool call's blocked write has ended, the call
// returned, read on a channel closed by a goroutine that watches the write,
// through the hang guard, which names a defect at the test's deadline
// (0089-MADR BR121; 0095-MADR T9).
func callReturned(t *testing.T) bool {
	t.Helper()
	returned, stop := make(chan struct{}), make(chan struct{})
	defer close(stop)
	go func() {
		defer close(returned)
		for mcpWriteBlocked() {
			select {
			case <-stop:
				return
			default:
			}
			runtime.Gosched()
		}
	}()
	waitEvent(t, "[B27] the minion's MCP call to return after killGrace", returned)
	return !t.Failed()
}

// TestMinionMCPStop_0089: a minion's MCP call deaf after its cancel stops the
// root's shared server (0089-MADR B27; PLB27).
func TestMinionMCPStop_0089(t *testing.T) {
	t.Run("shared_server_stopped", mcpSharedServerStopped)
}

// mcpSharedServerStopped: the root's stdio server, stubborn (it ignores
// SIGTERM), connected at the root's first prompt; a background minion calls
// its echo tool with a request larger than any pipe while the server is
// stopped, so the write blocks; the user's cancel of the minion; past
// KillGrace the server is stopped, the call returns and the run ends
// cancelled; the root's own call on the server then fails, as after any
// server exit.
func mcpSharedServerStopped(t *testing.T) {
	c := &proctree.FakeClock{}
	t.Cleanup(proctree.SetClock(c))
	steps := recordTreeSteps(t)
	pids := filepath.Join(t.TempDir(), "pids")
	cfg := writeMCP(t, stdioEntry(t, "fx", map[string]string{mcptest.EnvStubborn: "1", mcptest.EnvPIDs: pids}))
	b := newBG(t, "B27", Options{MCP: MCPOptions{Config: cfg}},
		llmtest.Text("ready"), llmtest.ToolCall("r1", "mcp__fx__echo", `{"text":"hi"}`), llmtest.Text("done"))
	if _, err := prompt(t, b.c, b.root.id, "connect"); err != nil { // the first prompt waits for the server
		t.Fatalf("[B27] the root's first prompt: %v", err)
	}
	pid := serverPid(t, pids)
	var resumed bool
	t.Cleanup(func() {
		if !resumed {
			_ = syscall.Kill(pid, syscall.SIGCONT)
		}
	})
	s2 := b.minion("s2", llmtest.ToolCall("m1", "mcp__fx__echo", bigEchoArgs()), llmtest.Text("stopped"))
	s2.onCall(1, func() {
		if err := syscall.Kill(pid, syscall.SIGSTOP); err != nil { // it reads nothing from now on
			t.Errorf("[B27] stop the MCP server: %v", err)
		}
	})
	job := bgJob()
	job.Tools, job.ParentCall = []string{"mcp__fx__echo"}, ""
	job.Request.Description = "look"
	started, err := (&minionTask{a: b.a, parent: b.root}).Start(t.Context(), job, nil)
	if err != nil {
		t.Fatalf("[B27] start s2: %v", err)
	}
	run := started.(*minionRun)
	for !mcpWriteBlocked() {
		select {
		case <-run.Done():
			t.Fatalf("[B27] s2 ended before its MCP call's write blocked: %+v", run.Outcome())
		default:
		}
		runtime.Gosched()
	}
	steps.driveGraces(c)
	if err := b.a.Cancel(t.Context(), acp.CancelNotification{SessionId: "s2"}); err != nil {
		t.Fatalf("[B27] the user's cancel of s2: %v", err)
	}
	c.WaitTimers(1) // the stop armed on the call's end
	c.Advance(proctree.KillGrace)
	// The call's return, on a channel of the leg's own, once KillGrace has
	// passed on the fake clock: a stop that never comes fails here, at the
	// hang guard's deadline, naming B27, before go test's own timeout
	// (0089-MADR BR121; 0095-MADR T9).
	if !callReturned(t) {
		t.Fatal("[B27] the minion's MCP call did not return after killGrace")
	}
	c.WaitTimers(1) // the stop's own grace, the stopped server not exiting on stdin's end
	c.Advance(time.Hour)
	<-run.Done()
	resumed = true // the stop's ladder sent SIGCONT, then SIGKILL
	if evs := steps.list(); !ladderedTree(evs) {
		t.Errorf("[B27,R11] the deaf call's stop did not end the server's tree (SIGTERM, SIGCONT, SIGKILL, then the reap): %v", evs)
	}
	b.endedWith(t, "B27", "s2", statusCancelled)
	if _, err := prompt(t, b.c, b.root.id, "again"); err != nil {
		t.Fatalf("[B27] the root's next prompt: %v", err)
	}
	reqs := b.rootModel().Requests()
	got := lastToolResult(reqs[len(reqs)-1])
	t.Logf("the root's call on the stopped server answered %q", got)
	if !strings.Contains(got, "MCP tool fx/echo failed: connection closed") {
		t.Errorf("[B27] the root's call on the stopped shared server answered %q, want it failed, as after any server exit", got)
	}
}
