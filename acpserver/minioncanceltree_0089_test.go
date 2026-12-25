//go:build unix

package acpserver

import (
	"errors"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"sync"
	"syscall"
	"testing"
	"time"

	acp "github.com/maccavelli/acp-go-sdk2"

	"github.com/maccavelli/gobble-cli/internal/proctree"
	"github.com/maccavelli/gobble-cli/llm/llmtest"
)

// A minion's deaf tool process at the user's cancel of the minion (0089-MADR
// B25, L17; 0087-MADR R7, R26, R27 as built in its P1). Unix: the ladder's
// SIGTERM, SIGCONT, grace and SIGKILL end the tree, the call returns, and the
// run ends by its cause. The ladder's grace is on proctree's fake clock,
// advanced only once a ladder has begun one; every wait is on an event (the
// tree's steps through proctree's hook, the held FIFO, the run's done), so
// no wall-clock deadline decides the leg. This file is Unix's half; the
// Windows half (the job terminated) is the record's to place.

// treeSteps records the steps proctree's trees take, in order.
type treeSteps struct {
	mu   sync.Mutex
	cond *sync.Cond
	evs  []proctree.Event
}

// recordTreeSteps sets proctree's hook for the test.
func recordTreeSteps(t *testing.T) *treeSteps {
	t.Helper()
	r := &treeSteps{}
	r.cond = sync.NewCond(&r.mu)
	restore := proctree.SetHook(r.add)
	t.Cleanup(func() {
		restore()
		r.add(proctree.Event{Op: "test-end"})
	})
	return r
}

func (r *treeSteps) add(e proctree.Event) {
	r.mu.Lock()
	r.evs = append(r.evs, e)
	r.cond.Broadcast()
	r.mu.Unlock()
}

func (r *treeSteps) list() []proctree.Event {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.evs)
}

// driveGraces advances c past each grace a ladder begins, from now on, until
// the test ends.
func (r *treeSteps) driveGraces(c *proctree.FakeClock) {
	go func() {
		r.mu.Lock()
		defer r.mu.Unlock()
		for i := 0; ; i++ {
			for i >= len(r.evs) {
				r.cond.Wait()
			}
			switch r.evs[i].Op {
			case "test-end":
				return
			case "grace":
				r.mu.Unlock()
				c.Advance(time.Hour)
				r.mu.Lock()
			}
		}
	}()
}

// stepAt is the index of the first step op with sig ("" for any), or -1.
func stepAt(evs []proctree.Event, op, sig string) int {
	return slices.IndexFunc(evs, func(e proctree.Event) bool { return e.Op == op && (sig == "" || e.Sig == sig) })
}

// ladderedTree says the steps hold the group's SIGTERM, SIGCONT and SIGKILL,
// in that order, all before the reap (0087-MADR R26).
func ladderedTree(evs []proctree.Event) bool {
	order := []int{stepAt(evs, "group", "SIGTERM"), stepAt(evs, "group", "SIGCONT"), stepAt(evs, "group", "SIGKILL"), stepAt(evs, "reap", "")}
	return !slices.Contains(order, -1) && slices.IsSorted(order)
}

// heldFIFO is a FIFO the tool's process holds open for writing: its reading
// end reads end of file once every holder has ended.
type heldFIFO struct {
	path   string
	opened chan int
}

// newHeldFIFO makes the FIFO and starts opening its reading end, which
// returns once a holder has opened the other.
func newHeldFIFO(t *testing.T) *heldFIFO {
	t.Helper()
	h := &heldFIFO{path: filepath.Join(t.TempDir(), "held"), opened: make(chan int, 1)}
	if err := syscall.Mkfifo(h.path, 0o600); err != nil {
		t.Fatal(err)
	}
	go func() {
		fd, err := syscall.Open(h.path, syscall.O_RDONLY|syscall.O_CLOEXEC, 0)
		for errors.Is(err, syscall.EINTR) { // a signal, such as the runtime's preemption
			fd, err = syscall.Open(h.path, syscall.O_RDONLY|syscall.O_CLOEXEC, 0)
		}
		if err != nil {
			fd = -1
		}
		h.opened <- fd
	}()
	return h
}

// held waits until the tool's process has opened the FIFO, or its run has
// ended first, which fails the test, tagged row; the reading open is then
// freed by a non-blocking write open, so no wall-clock deadline decides.
func (h *heldFIFO) held(t *testing.T, done <-chan struct{}, row string) int {
	t.Helper()
	var fd int
	select {
	case fd = <-h.opened:
	case <-done:
		h.free()
		t.Fatalf("[%s] the tool's process never opened the FIFO", row)
	}
	if fd < 0 {
		t.Fatal("the FIFO could not be opened")
	}
	t.Cleanup(func() { _ = syscall.Close(fd) })
	return fd
}

// free ends a reading open no holder made.
func (h *heldFIFO) free() {
	for {
		select {
		case fd := <-h.opened:
			if fd >= 0 {
				_ = syscall.Close(fd)
			}
			return
		default:
		}
		w, err := syscall.Open(h.path, syscall.O_WRONLY|syscall.O_NONBLOCK|syscall.O_CLOEXEC, 0)
		if err == nil {
			_ = syscall.Close(w)
		}
		runtime.Gosched()
	}
}

// fifoEnded reports, without waiting, whether the FIFO reads end of file: no
// holder has it open any more.
func fifoEnded(fd int) bool {
	if err := syscall.SetNonblock(fd, true); err != nil {
		return false
	}
	buf := make([]byte, 64)
	for {
		n, err := syscall.Read(fd, buf)
		if errors.Is(err, syscall.EINTR) {
			continue
		}
		switch {
		case err != nil:
			return false // EAGAIN: a holder is still there
		case n == 0:
			return true
		}
	}
}

// TestMinionCancelEndsToolTree_0089: a background minion's bash call runs a
// shell that ignores SIGTERM and holds a FIFO through the process it execs;
// the user's cancel of the minion (Agent.Cancel naming it, CauseUser) ends
// the call's tree through the ladder, SIGTERM, SIGCONT, the grace, then
// SIGKILL, before the reap; the FIFO reads end of file; the call returns, and
// the run ends cancelled, its cause's status (0089-MADR B25, L17; PLB25).
func TestMinionCancelEndsToolTree_0089(t *testing.T) {
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skipf("no bash: %v", err)
	}
	c := &proctree.FakeClock{}
	t.Cleanup(proctree.SetClock(c))
	steps := recordTreeSteps(t)
	h := newHeldFIFO(t)
	b := newBG(t, "B25", Options{})
	// The shell ignores SIGTERM before it execs, so the process that holds
	// the FIFO ignores it too: only the ladder's SIGKILL ends it.
	command := "trap '' TERM; exec sleep 20 3>" + strconv.Quote(h.path)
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
	fd := h.held(t, run.Done(), "B25")
	steps.driveGraces(c)
	if err := b.a.Cancel(t.Context(), acp.CancelNotification{SessionId: "s2"}); err != nil {
		t.Fatalf("[B25] the user's cancel of s2: %v", err)
	}
	<-run.Done()
	evs := steps.list()
	if !ladderedTree(evs) {
		t.Errorf("[B25,L17] the cancel did not ladder the tool's tree (SIGTERM, SIGCONT, SIGKILL, then the reap): %v", evs)
	}
	if !fifoEnded(fd) {
		t.Errorf("[B25,L17] the tool's process still holds the FIFO after the call returned: its tree did not end")
	}
	b.endedWith(t, "B25", "s2", statusCancelled)
}
