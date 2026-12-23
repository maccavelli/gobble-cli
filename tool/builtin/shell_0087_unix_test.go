//go:build unix

package builtin

import (
	"context"
	"errors"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/maccavelli/gobble-cli/internal/proctree"
	"github.com/maccavelli/gobble-cli/tool"
)

// events0087 records the steps proctree's trees take, in order.
type events0087 struct {
	mu   sync.Mutex
	cond *sync.Cond
	evs  []proctree.Event
}

func recordTrees(t *testing.T) *events0087 {
	t.Helper()
	r := &events0087{}
	r.cond = sync.NewCond(&r.mu)
	restore := proctree.SetHook(r.add)
	t.Cleanup(func() {
		restore()
		r.add(proctree.Event{Op: "test-end"})
	})
	return r
}

func (r *events0087) add(e proctree.Event) {
	r.mu.Lock()
	r.evs = append(r.evs, e)
	r.cond.Broadcast()
	r.mu.Unlock()
}

func (r *events0087) list() []proctree.Event {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.evs)
}

// driveGraces advances c past each grace a ladder begins, from now on.
func driveGraces(r *events0087, c *proctree.FakeClock) {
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

func at(evs []proctree.Event, op, sig string) int {
	return slices.IndexFunc(evs, func(e proctree.Event) bool { return e.Op == op && (sig == "" || e.Sig == sig) })
}

// laddered checks the group's SIGTERM, SIGCONT and SIGKILL, all before the
// reap.
func laddered(evs []proctree.Event) bool {
	order := []int{at(evs, "group", "SIGTERM"), at(evs, "group", "SIGCONT"), at(evs, "group", "SIGKILL"), at(evs, "reap", "")}
	return !slices.Contains(order, -1) && slices.IsSorted(order)
}

// heldPipe is a FIFO a test's helper process holds open for writing: its
// reading end reads end of file once every holder has ended.
type heldPipe struct {
	path   string
	opened chan int
}

// newHeldPipe makes the FIFO and starts opening its reading end, which
// returns once a holder has opened the other.
func newHeldPipe(t *testing.T) *heldPipe {
	t.Helper()
	h := &heldPipe{path: filepath.Join(t.TempDir(), "held"), opened: make(chan int, 1)}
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

// held waits until a holder has opened the FIFO. A command that ends before
// one has fails the test, tagged row, instead of leaving it waiting: the
// reading open is then freed by a non-blocking write open, and no wall-clock
// deadline decides.
func (h *heldPipe) held(t *testing.T, done <-chan shellOut, row string) int {
	t.Helper()
	var fd int
	select {
	case fd = <-h.opened:
	case <-done: // the ladder holds the command until the test drives its grace, so this is before any open
		h.free()
		t.Fatalf("[%s] the member never opened the FIFO", row)
	}
	if fd < 0 {
		t.Fatal("the FIFO could not be opened")
	}
	t.Cleanup(func() { _ = syscall.Close(fd) })
	return fd
}

// free ends the reading open of a FIFO no holder opened: a non-blocking
// write open succeeds once the reader is in its open, and the reader's
// descriptor is closed.
func (h *heldPipe) free() {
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

// ended reports, without waiting, whether the FIFO reads end of file: no
// holder has it open any more.
func ended(fd int) bool {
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

// heldMember is a member that ignores SIGTERM and holds the FIFO $HELD.
const heldMember = `(trap '' TERM; exec sleep 30 3>"$HELD") >/dev/null 2>&1 &`

// heldMemberFromBirth is the same member, but the shell ignores SIGTERM
// before it forks, so a ladder's SIGTERM cannot end the member ahead of its
// FIFO open; the shell that ends the command is left ignoring it too.
const heldMemberFromBirth = `trap '' TERM; (exec sleep 30 3>"$HELD") >/dev/null 2>&1 &`

func heldEnv(t *testing.T, h *heldPipe) tool.Env {
	t.Helper()
	return tool.Env{Cwd: t.TempDir(), Environ: []string{"HELD=" + h.path}}
}

func bashArgs(command string, timeout int) string {
	a := `{"command":` + strconv.Quote(command)
	if timeout > 0 {
		a += `,"timeout":` + strconv.Itoa(timeout)
	}
	return a + "}"
}

// A command that exits 0 leaving a member that ignores SIGTERM: the normal
// end ladders the group, SIGTERM, SIGCONT then SIGKILL, all before the
// reap, and the member's held pipe reads end of file (0087-MADR R7).
func TestNormalEndLaddersLeftMember_0087(t *testing.T) {
	needBash(t)
	c, r := fakeClock0087(t), recordTrees(t)
	h := newHeldPipe(t)
	done := runBashAsync(t.Context(), testOptions(t), heldEnv(t, h), bashArgs(heldMemberFromBirth+" exit 0", 0))
	fd := h.held(t, done, "R7")
	driveGraces(r, c) // only once the member holds the pipe
	out := <-done
	evs := r.list()
	if out.err != nil || out.r.IsError || !strings.HasSuffix(out.r.Text(), "[exit status 0]") {
		t.Fatalf("[R7] the command's result: %+v, %v", out.r, out.err)
	}
	if !laddered(evs) || !ended(fd) {
		t.Fatalf("[R7] the normal end did not ladder the member left (pipe ended %v): %v", ended(fd), evs)
	}
}

// A cancel ends the tree: the call returns the cancel, SIGTERM precedes
// SIGKILL, and a grandchild's held pipe reads end of file (0087-MADR R26).
func TestBashCancelEndsTree_0087(t *testing.T) {
	needBash(t)
	c, r := fakeClock0087(t), recordTrees(t)
	h := newHeldPipe(t)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	done := runBashAsync(ctx, testOptions(t), heldEnv(t, h), bashArgs(heldMember+" wait", 0))
	fd := h.held(t, done, "R26")
	driveGraces(r, c)
	cancel()
	out := <-done
	evs := r.list()
	if !errors.Is(out.err, context.Canceled) {
		t.Fatalf("[R26] err = %v, want context.Canceled", out.err)
	}
	if !laddered(evs) || !ended(fd) {
		t.Fatalf("[R26] the cancel did not end the tree (pipe ended %v): %v", ended(fd), evs)
	}
}

// The timeout ends the tree the same way: the result says so, and a
// grandchild's held pipe reads end of file (0087-MADR R27, as R26).
func TestBashTimeoutEndsTree_0087(t *testing.T) {
	needBash(t)
	c, r := fakeClock0087(t), recordTrees(t)
	h := newHeldPipe(t)
	done := runBashAsync(t.Context(), testOptions(t), heldEnv(t, h), bashArgs(heldMember+" wait", 1))
	fd := h.held(t, done, "R27,R26")
	c.WaitTimers(1)
	driveGraces(r, c)
	c.Advance(time.Second)
	out := <-done
	evs := r.list()
	if out.err != nil || !strings.HasSuffix(out.r.Text(), "[stopped after 1 s; give a larger timeout, at most 600]") {
		t.Fatalf("[R27,R26] the stopped command's result: %+v, %v", out.r, out.err)
	}
	if !laddered(evs) || !ended(fd) {
		t.Fatalf("[R27,R26] the timeout did not end the tree (pipe ended %v): %v", ended(fd), evs)
	}
}
