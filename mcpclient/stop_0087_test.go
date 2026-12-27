package mcpclient

import (
	"context"
	"encoding/json/jsontext"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/maccavelli/gobble-cli/internal/proctree"
	"github.com/maccavelli/gobble-cli/tool"
)

// The tests here run in this order on purpose: a plant that holds an MCP
// call holds R10's test first, the row whose plant it is.

// An MCP server's call timeout is 60 s unless configured (0087-MADR R53).
func TestMCPDefaultTimeout_0087(t *testing.T) {
	if DefaultTimeout != 60*time.Second {
		t.Fatalf("[R53] DefaultTimeout %v, want 60s", DefaultTimeout)
	}
}

type ranCall struct {
	r   tool.Result
	err error
}

func runAsync(ctx context.Context, tl tool.Tool, args string) <-chan ranCall {
	done := make(chan ranCall, 1)
	go func() {
		r, err := tl.Run(ctx, tool.Call{ID: "c1", Name: tl.Spec().Name, Args: jsontext.Value(args)}, tool.Env{})
		done <- ranCall{r, err}
	}()
	return done
}

// A cancelled MCP call returns the cancel's cause at once while the server
// still holds the request it read; a resource read the same (0087-MADR
// R10, R12).
func TestMCPCallCancel_0087(t *testing.T) {
	f := start0087(t, Options{})
	t.Cleanup(func() { _ = f.m.Close() })
	// No timeout of its own ends the held request: only the cancel can.
	f.m.conns[0].server.Timeout = time.Hour
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	done := runAsync(ctx, byName(t, f.m.Tools(nil), "mcp__fx__hold"), `{}`)
	f.marked("hold")
	cancel()
	if got := <-done; !errors.Is(got.err, context.Canceled) {
		t.Fatalf("[R10] the cancelled call returned %+v, %v", got.r, got.err)
	}
	t.Run("resource_read", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		read := make(chan error, 1)
		go func() {
			_, err := f.m.ReadResource(ctx, "fx", "hold://r")
			read <- err
		}()
		f.marked("read")
		cancel()
		if err := <-read; !errors.Is(err, context.Canceled) {
			t.Fatalf("[R12,R10] the cancelled read returned %v", err)
		}
	})
}

// blockedWrite stalls the server, gates its stdin, and starts a request
// larger than any pipe through call, which returns its outcome. Once the
// write has begun, end cancels or times out the request; then the gate
// opens, so the write blocks on a server that reads nothing, and the clock
// passes KillGrace once the request's first byte is in the pipe.
func blockedWrite(t *testing.T, f *fixture0087, c *proctree.FakeClock, call func() error, end func()) error {
	t.Helper()
	if r := call0087(t, byName(t, f.m.Tools(nil), "mcp__fx__stall"), `{}`); r.IsError {
		t.Fatalf("stall: %s", r.Text())
	}
	f.h.held(t)
	g := f.gate(t)
	done := make(chan error, 1)
	go func() { done <- call() }()
	<-g.begun
	end()
	c.WaitTimers(1) // the stop armed on the request's end
	close(g.gate)
	// A read the server began before its stall returns this byte, not
	// stdin's end, so the stop's close cannot end the server before its
	// StopGrace (0087-MADR R11, the amendment of 2026-12-26).
	g.firstByte()
	driveGraces(t, recordTrees(t), c)
	c.Advance(proctree.KillGrace)
	stopGrace(c) // the server holds the first byte and reads no more, so it does not exit on stdin's end
	return <-done
}

func call0087(t *testing.T, tl tool.Tool, args string) tool.Result {
	t.Helper()
	r, err := tl.Run(t.Context(), tool.Call{ID: "c0", Name: tl.Spec().Name, Args: jsontext.Value(args)}, tool.Env{})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func bigArgs() string {
	return `{"data":"` + strings.Repeat("x", bigRequest) + `"}`
}

// checkStopped waits for the stop the call began to finish, then checks
// its order, close-stdin then stop-tree on every OS, and that the server's
// tree has ended without the server reading stdin's end. The call returns
// once the close wakes its write; Close waits for that stop.
func checkStopped(t *testing.T, row string, got func() []string, f *fixture0087) {
	t.Helper()
	if err := f.m.Close(); err != nil {
		t.Fatal(err)
	}
	if got := got(); !slices.Equal(got, []string{"close-stdin", "stop-tree"}) {
		t.Fatalf("[%s] the stop's steps %q, want close-stdin then stop-tree", row, got)
	}
	if !f.h.awaitEnd() {
		t.Fatalf("[%s] the server's tree has not ended", row)
	}
	if _, err := os.Stat(filepath.Join(f.marks, "stdin-end")); err == nil {
		t.Fatalf("[%s] the server read stdin's end: the stop closed stdin before the request's first byte", row)
	}
}

// A call blocked writing to a server that stopped reading returns its
// cancel once KillGrace has passed: the server is stopped, stdin first,
// and its tree ends, on every OS (0087-MADR R11); a resource read the same
// (R12).
func TestMCPBlockedWriteStopsServer_0087(t *testing.T) {
	t.Run("tool", func(t *testing.T) {
		c, got := fakeClock(t), steps(t)
		f := start0087(t, Options{})
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		tl := byName(t, f.m.Tools(nil), "mcp__fx__big")
		var res tool.Result
		err := blockedWrite(t, f, c, func() error {
			var err error
			res, err = tl.Run(ctx, tool.Call{ID: "c1", Name: tl.Spec().Name, Args: jsontext.Value(bigArgs())}, tool.Env{})
			return err
		}, cancel)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("[R11] the blocked call returned %+v, %v", res, err)
		}
		checkStopped(t, "R11", got, f)
	})
	t.Run("resource", func(t *testing.T) {
		c, got := fakeClock(t), steps(t)
		f := start0087(t, Options{})
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		err := blockedWrite(t, f, c, func() error {
			_, err := f.m.ReadResource(ctx, "fx", "big://"+strings.Repeat("x", bigRequest))
			return err
		}, cancel)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("[R12,R11] the blocked read returned %v", err)
		}
		checkStopped(t, "R12,R11", got, f)
	})
}

// The same at the call's timeout: the result says it timed out (0087-MADR
// R11).
func TestMCPBlockedWriteTimeout_0087(t *testing.T) {
	c, got := fakeClock(t), steps(t)
	f := start0087(t, Options{})
	tl := byName(t, f.m.Tools(nil), "mcp__fx__big")
	// The call's own deadline, on the real clock: the write it gates begins
	// long before it, and the stop is armed when it passes.
	f.m.conns[0].server.Timeout = 2 * time.Second
	var res tool.Result
	err := blockedWrite(t, f, c, func() error {
		var err error
		res, err = tl.Run(t.Context(), tool.Call{ID: "c1", Name: tl.Spec().Name, Args: jsontext.Value(bigArgs())}, tool.Env{})
		return err
	}, func() {})
	if err != nil || !res.IsError || !strings.Contains(res.Text(), "timed out") {
		t.Fatalf("[R11] the blocked call at its timeout returned %+v, %v", res, err)
	}
	checkStopped(t, "R11", got, f)
}

// A server whose child ignores SIGTERM: once Close returns, the child has
// ended, SIGTERM having preceded SIGKILL (0087-MADR R13). The tree is gone
// once every thread of the child has exited: a child whose main thread has
// exited while its other threads hold the FIFO (Linux, R94), and a child of
// many threads, whose main thread can exit before them when it is killed
// (R95).
func TestMCPStopEndsTree_0087(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix: Windows terminates the job (R4)")
	}
	stopEndsTree(t, "R13")
	if runtime.GOOS == "linux" { // exit(2) ends one thread only on Linux
		t.Run("main_thread_exited", func(t *testing.T) {
			stopEndsTree(t, "R13,R94", fxHolderMode+"=main_thread_exited")
		})
	}
	t.Run("multithreaded_holder", func(t *testing.T) {
		stopEndsTree(t, "R13,R95", fxHolderMode+"=multithreaded")
	})
}

// stopEndsTree runs TestMCPStopEndsTree_0087's case with the holder's
// environment env added, its failures tagged row.
func stopEndsTree(t *testing.T, row string, env ...string) {
	t.Helper()
	c, r, got := fakeClock(t), recordTrees(t), steps(t)
	env = append([]string{fxStay + "=1", fxHolderAtStart + "=1", fxHolderTerm + "=1"}, env...)
	pids := ""
	if slices.Contains(env, fxHolderMode+"=main_thread_exited") {
		pids = filepath.Join(t.TempDir(), "pid")
		env = append(env, fxPids+"="+pids)
	}
	f := start0087(t, Options{StopTimeout: 5 * time.Second}, env...)
	f.h.held(t)
	if pids != "" {
		mainThreadExited(t, row, pids)
	}
	closed := make(chan error, 1)
	go func() { closed <- f.m.Close() }()
	untilStopTree(c, got) // the server stays after stdin's end
	// The grace passes only once the server has exited on SIGTERM (the
	// event comes once its exit is seen), so only the member it left
	// decides whether the ladder goes on to SIGKILL.
	r.await("exit", "")
	c.WaitTimers(1)
	c.Advance(time.Hour)
	if err := <-closed; err != nil {
		t.Fatal(err)
	}
	evs := r.list()
	if k, term := at(evs, "group", "SIGKILL"), at(evs, "group", "SIGTERM"); term < 0 || k < term || !f.h.ended() {
		t.Fatalf("[%s] the server's child outlived its stop: %v", row, evs)
	}
}

// A server that exits by itself, leaving a child that ignores SIGTERM: it
// is stopped at once, with no Close, and its stop ladders the group all
// the same, then reaps it (0087-MADR R7, R13).
func TestMCPServerExitLaddersMembers_0087(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix: Windows terminates the job (R4)")
	}
	c, r := fakeClock(t), recordTrees(t)
	// The holder also holds the server's stdout, so the connection sees no
	// end of file: only the stop at the server's exit can end it.
	f := start0087(t, Options{}, fxHolderAtStart+"=1", fxHolderTerm+"=1", fxHolderStdout+"=1")
	t.Cleanup(func() { _ = f.m.Close() })
	f.h.held(t)
	driveGraces(t, r, c)
	cn := f.m.conns[0]
	cn.mu.Lock()
	server := cn.stdio.cmd.Process.Pid // the server's own pid, not a late event of an earlier test's tree
	cn.mu.Unlock()
	// The server exits only once its answer is written (0095-PLAN P6 step 2).
	if r := call0087(t, byName(t, f.m.Tools(nil), "mcp__fx__exit"), `{}`); r.IsError || r.Text() != exitAnswer {
		t.Fatalf("[R1] the exit tool's answer was lost: %+v", r)
	}
	// The reap ends the ladder; a stop that sends SIGTERM twice, as built,
	// has ended without one.
	r.awaitFunc(func(evs []proctree.Event) bool {
		evs = of(evs, server)
		return at(evs, "reap", "") >= 0 || terms(evs) >= 2
	})
	if evs := of(r.list(), server); !laddered(evs) || !f.h.ended() {
		t.Fatalf("[R7,R13] the exited server's member was not laddered: %v", evs)
	}
}

func terms(evs []proctree.Event) int {
	n := 0
	for _, e := range evs {
		if e.Op == "group" && e.Sig == "SIGTERM" {
			n++
		}
	}
	return n
}
