//go:build unix

package term

import (
	"errors"
	"io"
	"os"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"golang.org/x/sys/unix"

	"github.com/maccavelli/gobble-cli/internal/testwait"
)

// The cancellable reader of a POSIX terminal (0063-MADR D22; PLAN P2 steps
// 15 and 19, A41, A48, A52, A54; rows R125 to R127, R134, R138, R142, R145,
// R146, R148). A pipe stands in for the private descriptor: select(2)
// serves it as it serves a terminal.

// pipeGated is a Gated reader over a pipe's read end, made non-blocking,
// and the pipe's write end; it is stopped in t.Cleanup.
func pipeGated(t *testing.T, o GatedOptions) (*Gated, *os.File) {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	fd, err := unix.Dup(int(r.Fd()))
	if err != nil {
		t.Fatal(err)
	}
	_ = r.Close()
	if err := unix.SetNonblock(fd, true); err != nil {
		t.Fatal(err)
	}
	g, err := NewGated(fd, o)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = w.Close()
		g.Stop()
	})
	return g, w
}

// readResult is one Read's result.
type readResult struct {
	s   string
	err error
}

// readAsync reads g once in the background.
func readAsync(g *Gated) <-chan readResult {
	done := make(chan readResult, 1)
	go func() {
		b := make([]byte, 64)
		n, err := g.Read(b)
		done <- readResult{string(b[:n]), err}
	}()
	return done
}

// readOf is the read's result, through the hang guard (0095-MADR T9, R15).
func readOf(t *testing.T, done <-chan readResult) readResult {
	t.Helper()
	return testwait.For(t, "the read's return", done)
}

// stillWaiting fails when the read has returned: a check made at once,
// after an event that proves the read cannot return (0095-MADR T4).
func stillWaiting(t *testing.T, done <-chan readResult) {
	t.Helper()
	select {
	case r := <-done:
		t.Fatalf("the read returned %q, %v; want it still waiting", r.s, r.err)
	default:
	}
}

// waitEvent is one wait a Gated reader entered, told by its Waiting seam:
// the descriptors it waits on, and whether the wake pipe, its last
// descriptor, then held a byte. A wait on an empty wake pipe and no
// terminal data blocks until something is written.
type waitEvent struct {
	fds   []int
	woken bool
}

// gated reports whether the wait includes the terminal: the gate is open.
func (e waitEvent) gated() bool { return len(e.fds) == 2 }

// hooks gives a test a Gated reader's Waiting and Closed seams (0095-MADR
// R27, seam S2): each wait the reader enters, and each Close's report, on
// a channel, so a test proves a read's state by an event and never by a
// window of real time. A send that finds its channel full is dropped; no
// test enters that many.
type hooks struct {
	t      *testing.T
	waits  chan waitEvent
	closes chan bool
}

func newHooks(t *testing.T) *hooks {
	return &hooks{t: t, waits: make(chan waitEvent, 256), closes: make(chan bool, 256)}
}

// on is o with the hooks' seams set.
func (h *hooks) on(o GatedOptions) GatedOptions {
	o.Waiting = func(fds []int) {
		e := waitEvent{fds: append([]int(nil), fds...), woken: readable(h.t, fds[len(fds)-1])}
		select {
		case h.waits <- e:
		default:
		}
	}
	o.Closed = func(took bool) {
		select {
		case h.closes <- took:
		default:
		}
	}
	return o
}

// next is the next wait the reader enters, through the hang guard.
func (h *hooks) next(what string) waitEvent {
	h.t.Helper()
	return testwait.For(h.t, what, h.waits)
}

// gatedWait is the next wait the reader enters with the gate open, about
// to block: the wake pipe empty. Waits on the wake pipe alone before it
// are passed over.
func (h *hooks) gatedWait(what string) waitEvent {
	h.t.Helper()
	for {
		if e := h.next(what); e.gated() {
			if e.woken {
				h.t.Fatalf("%s: the read waits with a byte in the wake pipe; want it drained, so the wait blocks", what)
			}
			return e
		}
	}
}

// parkedClosed returns at the next wait the reader enters on the wake pipe
// alone, and checks it starts empty: with the gate closed, no byte on the
// terminal can make it return, and no wake is pending, so it blocks (rows
// R127, R145, R146). Waits on the terminal before it, entered before the
// gate closed, are passed over; nothing may wake the reader meanwhile.
func (h *hooks) parkedClosed(what string) {
	h.t.Helper()
	for {
		e := h.next(what)
		if e.gated() {
			continue
		}
		if e.woken {
			h.t.Fatalf("%s: the closed gate's wait starts with a byte in the wake pipe; want it drained, so it cannot spin", what)
		}
		return
	}
}

// blockedOnLock reports whether a goroutine running fn waits to lock a
// sync.Mutex, read from every goroutine's stack: the event that a call
// cannot finish before the lock's holder lets go.
func blockedOnLock(fn string) bool {
	buf := make([]byte, 1<<20)
	n := runtime.Stack(buf, true)
	for g := range strings.SplitSeq(string(buf[:n]), "\n\n") {
		if strings.Contains(g, fn) && strings.Contains(g, "(*Mutex).Lock") {
			return true
		}
	}
	return false
}

// readable reports whether fd has bytes to read now, by poll(2) with no
// wait; false, with the test marked failed, when that cannot be told.
func readable(t *testing.T, fd int) bool {
	fds := []unix.PollFd{{Fd: int32(fd), Events: unix.POLLIN}} //nolint:gosec // G115: a descriptor fits an int32
	for {
		n, err := unix.Poll(fds, 0)
		if errors.Is(err, unix.EINTR) {
			continue
		}
		if err != nil {
			t.Errorf("poll descriptor %d: %v", fd, err)
			return false
		}
		return n > 0 && fds[0].Revents&unix.POLLIN != 0
	}
}

// countingRead counts read(2) through the seam.
type countingRead struct{ n atomic.Int64 }

func (c *countingRead) read(fd int, p []byte) (int, error) {
	c.n.Add(1)
	return unix.Read(fd, p)
}

// A41 (rows R125 to R127, R134), with A52 (row R148).
func TestCancelableWait(t *testing.T) {
	// (2026-12-27, 0095-PLAN P2 step 1: each window became an event of the
	// Waiting and Closed seams, S2, then a check made at once.)
	t.Run("a read only after data, with the gate open", func(t *testing.T) {
		var c countingRead
		h := newHooks(t)
		g, w := pipeGated(t, h.on(GatedOptions{Read: c.read}))
		g.Open()
		done := readAsync(g)
		h.gatedWait("the read's wait on the terminal")
		stillWaiting(t, done)
		if n := c.n.Load(); n != 0 {
			t.Fatalf("%d reads before any data; want none", n)
		}
		if _, err := w.WriteString("abc"); err != nil {
			t.Fatal(err)
		}
		if r := readOf(t, done); r.s != "abc" || r.err != nil || c.n.Load() != 1 {
			t.Fatalf("read %q, %v after %d reads; want \"abc\" after one", r.s, r.err, c.n.Load())
		}
	})
	t.Run("a close before data reads nothing; what comes after is read whole after the next opening", func(t *testing.T) {
		var c countingRead
		h := newHooks(t)
		g, w := pipeGated(t, h.on(GatedOptions{Read: c.read}))
		g.Open()
		done := readAsync(g)
		h.gatedWait("the read's wait on the terminal")
		if g.Close() {
			t.Fatal("the close reported a read; none was made")
		}
		h.parkedClosed("the read's wait after the close")
		if _, err := w.WriteString("xyz"); err != nil {
			t.Fatal(err)
		}
		stillWaiting(t, done)
		if n := c.n.Load(); n != 0 {
			t.Fatalf("%d reads with the gate closed; want none", n)
		}
		g.Open()
		if r := readOf(t, done); r.s != "xyz" || r.err != nil {
			t.Fatalf("read %q, %v; want \"xyz\"", r.s, r.err)
		}
	})
	t.Run("a close wakes the wait and returns after the waiter left it", func(t *testing.T) {
		var returns atomic.Int64
		h := newHooks(t)
		g, _ := pipeGated(t, h.on(GatedOptions{Returned: func() { returns.Add(1) }}))
		g.Open()
		done := readAsync(g)
		h.gatedWait("the read's wait on the terminal")
		closed := make(chan bool, 1)
		go func() { closed <- g.Close() }()
		if took := testwait.For(t, "the close's return: the wait woken", closed); took {
			t.Fatal("the close reported a read; none was made")
		}
		if returns.Load() == 0 {
			t.Fatal("the close returned before the wait did")
		}
		if took := testwait.For(t, "the close's report", h.closes); took {
			t.Fatal("Closed was told of a read; none was made")
		}
		h.parkedClosed("the read's wait after the close")
		stillWaiting(t, done)
	})
	t.Run("a close during a read waits for it and reports it", closeDuringRead)
	t.Run("EINTR from the wait is retried", func(t *testing.T) {
		var calls atomic.Int64
		g, w := pipeGated(t, GatedOptions{Wait: func(fds []int) ([]bool, error) {
			if calls.Add(1) == 1 {
				return nil, unix.EINTR
			}
			return selectRead(fds)
		}})
		g.Open()
		done := readAsync(g)
		if _, err := w.WriteString("i"); err != nil {
			t.Fatal(err)
		}
		if r := readOf(t, done); r.s != "i" || r.err != nil {
			t.Fatalf("read %q, %v; want \"i\": EINTR retried", r.s, r.err)
		}
	})
	t.Run("EAGAIN returns to the wait", func(t *testing.T) {
		var calls atomic.Int64
		g, w := pipeGated(t, GatedOptions{Read: func(fd int, p []byte) (int, error) {
			if calls.Add(1) == 1 {
				return -1, unix.EAGAIN
			}
			return unix.Read(fd, p)
		}})
		g.Open()
		done := readAsync(g)
		if _, err := w.WriteString("e"); err != nil {
			t.Fatal(err)
		}
		if r := readOf(t, done); r.s != "e" || r.err != nil {
			t.Fatalf("read %q, %v; want \"e\" after EAGAIN", r.s, r.err)
		}
	})
	t.Run("EINTR from the read returns to the wait", eintrReadWaitsAgain)
	t.Run("the end of input is exactly (0, io.EOF)", func(t *testing.T) {
		g, w := pipeGated(t, GatedOptions{})
		g.Open()
		done := readAsync(g)
		_ = w.Close()
		r := readOf(t, done)
		if r.s != "" || r.err != io.EOF { //nolint:errorlint // exactly io.EOF, as inline.Reader keeps it
			t.Fatalf("read %q, %v; want exactly (0, io.EOF)", r.s, r.err)
		}
	})
}

// closeDuringRead is a case of TestCancelableWait: a close during a read
// waits for it and reports it. (2026-12-27, 0095-PLAN P2 step 1: the event
// is Close blocked on the reader's lock, read from the goroutines' stacks,
// in place of a 100 ms window; Closed, called just before Close returns,
// proves it returned after the read.)
func closeDuringRead(t *testing.T) {
	started, release := make(chan struct{}), make(chan struct{})
	var readDone atomic.Bool
	h := newHooks(t)
	g, w := pipeGated(t, h.on(GatedOptions{Read: func(fd int, p []byte) (int, error) {
		close(started)
		<-release
		n, err := unix.Read(fd, p)
		readDone.Store(true)
		return n, err
	}}))
	// A failure before the release still lets the read, and so Stop, end.
	var releaseOnce sync.Once
	letGo := func() { releaseOnce.Do(func() { close(release) }) }
	t.Cleanup(letGo)
	var closedAfterRead atomic.Bool
	inner := g.o.Closed
	g.o.Closed = func(took bool) {
		closedAfterRead.Store(readDone.Load())
		inner(took)
	}
	g.Open()
	done := readAsync(g)
	if _, err := w.WriteString("q"); err != nil {
		t.Fatal(err)
	}
	testwait.For(t, "the read(2) started", started)
	closed := make(chan bool, 1)
	go func() { closed <- g.Close() }()
	// The event: Close waits on the reader's lock, which the read holds,
	// or Close has returned, which is the defect.
	var returned bool
	testwait.Until(t, "the close blocked on the read, or returned", func() bool {
		select {
		case took := <-closed:
			closed <- took
			returned = true
			return true
		default:
		}
		return blockedOnLock("(*Gated).Close(")
	})
	if returned {
		t.Fatal("the close returned while a read was in progress")
	}
	letGo()
	if took := testwait.For(t, "the close's return", closed); !took {
		t.Fatal("the close did not report the read")
	}
	if !closedAfterRead.Load() {
		t.Fatal("the close finished before the read it waited for")
	}
	if r := readOf(t, done); r.s != "q" {
		t.Fatalf("read %q, %v; want \"q\"", r.s, r.err)
	}
}

// eintrReadWaitsAgain is A62 (row R153), a case of TestCancelableWait:
// EINTR from read(2) returns to the wait, as EAGAIN does; never an error and
// never the end of input.
func eintrReadWaitsAgain(t *testing.T) {
	var calls atomic.Int64
	g, w := pipeGated(t, GatedOptions{Read: func(fd int, p []byte) (int, error) {
		if calls.Add(1) == 1 {
			return -1, unix.EINTR
		}
		return unix.Read(fd, p)
	}})
	g.Open()
	done := readAsync(g)
	if _, err := w.WriteString("r"); err != nil {
		t.Fatal(err)
	}
	if r := readOf(t, done); r.s != "r" || r.err != nil || calls.Load() != 2 {
		t.Fatalf("read %q, %v after %d reads; want \"r\" after EINTR, then a read", r.s, r.err, calls.Load())
	}
}

// A52 (row R148): a hang-up reads 0, the end of input (above); EIO is the
// input's error.
func TestCancelableHangUp(t *testing.T) {
	t.Run("a hang-up's EIO is the read's error", func(t *testing.T) {
		g, w := pipeGated(t, GatedOptions{Read: func(int, []byte) (int, error) { return -1, unix.EIO }})
		g.Open()
		done := readAsync(g)
		if _, err := w.WriteString("h"); err != nil {
			t.Fatal(err)
		}
		if r := readOf(t, done); !errors.Is(r.err, unix.EIO) {
			t.Fatalf("read %q, %v; want EIO", r.s, r.err)
		}
	})
}

// A50's part here (row R138): a wait that fails falls back, once, to
// reading the fallback as built, and every close then reports a read.
func TestCancelableFallsBack(t *testing.T) {
	var told []error
	var mu sync.Mutex
	g, _ := pipeGated(t, GatedOptions{
		Wait:       func([]int) ([]bool, error) { return nil, unix.EBADF },
		Fallback:   strings.NewReader("fb1fb2"),
		OnFallback: func(err error) { mu.Lock(); told = append(told, err); mu.Unlock() },
	})
	g.Open()
	b := make([]byte, 3)
	for _, want := range []string{"fb1", "fb2"} {
		n, err := g.Read(b)
		if err != nil || string(b[:n]) != want {
			t.Fatalf("read %q, %v; want %q from the fallback", b[:n], err, want)
		}
	}
	mu.Lock()
	defer mu.Unlock()
	if len(told) != 1 || !errors.Is(told[0], unix.EBADF) {
		t.Fatalf("told %v; want the wait's error once", told)
	}
	if !g.Close() {
		t.Fatal("after the fallback a close must report a read (D13's drop)")
	}
}

// A54 (row R146): the wake pipe's ends are non-blocking and close-on-exec;
// closes with no waiter never block; Stop ends a waiting Read with io.EOF.
func TestCancelableWakePipe(t *testing.T) {
	h := newHooks(t)
	g, _ := pipeGated(t, h.on(GatedOptions{}))
	for _, fd := range []int{g.wakeR, g.wakeW} {
		fl, err := unix.FcntlInt(uintptr(fd), unix.F_GETFL, 0)
		if err != nil || fl&unix.O_NONBLOCK == 0 {
			t.Fatalf("wake pipe end %d: flags %#x, %v; want O_NONBLOCK", fd, fl, err)
		}
		fd2, err := unix.FcntlInt(uintptr(fd), unix.F_GETFD, 0)
		if err != nil || fd2&unix.FD_CLOEXEC == 0 {
			t.Fatalf("wake pipe end %d: descriptor flags %#x, %v; want FD_CLOEXEC", fd, fd2, err)
		}
	}
	closed := make(chan struct{})
	go func() {
		for range 70000 { // more than a pipe holds
			g.Close()
		}
		close(closed)
	}()
	testwait.For(t, "closes with no waiter, past a full wake pipe", closed)
	g.Open()
	done := readAsync(g)
	h.gatedWait("the read's wait on the terminal")
	g.Stop()
	if r := readOf(t, done); r.err != io.EOF { //nolint:errorlint // exactly io.EOF
		t.Fatalf("a stopped Read gave %q, %v; want io.EOF", r.s, r.err)
	}
}

// highDescriptor is a copy of fd at FD_SETSIZE plus off, closed in
// t.Cleanup. Go raises the open-files limit to the hard limit at start-up,
// so the copy fits; a copy that cannot be made fails the test.
func highDescriptor(t *testing.T, fd, off int) int {
	t.Helper()
	hi := unix.FD_SETSIZE + off
	if err := unix.Dup2(fd, hi); err != nil {
		t.Fatalf("copy descriptor %d to %d: %v", fd, hi, err)
	}
	t.Cleanup(func() { _ = unix.Close(hi) })
	return hi
}

// nonBlockingPipe is a pipe's read end as a descriptor, non-blocking when
// nb, and its write end; both are closed in t.Cleanup.
func nonBlockingPipe(t *testing.T, nb bool) (int, *os.File) {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	fd, err := unix.Dup(int(r.Fd()))
	if err != nil {
		t.Fatal(err)
	}
	_ = r.Close()
	if err := unix.SetNonblock(fd, nb); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = w.Close()
		_ = unix.Close(fd)
	})
	return fd, w
}

// A57 and A63 (rows R138, R154): NewGated refuses, with an error and never
// a panic, a wake pipe that cannot be made, a descriptor at or above
// FD_SETSIZE (the one given, or the wake pipe's read end), and a blocking
// descriptor.
func TestGatedRefusals(t *testing.T) {
	t.Run("the wake pipe cannot be made", func(t *testing.T) {
		fd, _ := nonBlockingPipe(t, true)
		g, err := NewGated(fd, GatedOptions{Pipe: func([]int) error { return unix.EMFILE }})
		if g != nil || !errors.Is(err, unix.EMFILE) {
			t.Fatalf("NewGated = %v, %v; want the wake pipe's error", g, err)
		}
	})
	t.Run("a descriptor at FD_SETSIZE", func(t *testing.T) {
		fd, _ := nonBlockingPipe(t, true)
		hi := highDescriptor(t, fd, 0)
		g, err := NewGated(hi, GatedOptions{})
		if g != nil || err == nil || !strings.Contains(err.Error(), "FD_SETSIZE") {
			t.Fatalf("NewGated(%d) = %v, %v; want it refused at FD_SETSIZE", hi, g, err)
		}
	})
	t.Run("the wake pipe's read end at FD_SETSIZE", func(t *testing.T) {
		fd, _ := nonBlockingPipe(t, true)
		g, err := NewGated(fd, GatedOptions{Pipe: func(p []int) error {
			if err := unix.Pipe(p); err != nil {
				return err
			}
			hi := unix.FD_SETSIZE + 1
			highDescriptor(t, p[0], 1)
			_ = unix.Close(p[0])
			p[0] = hi
			return nil
		}})
		if g != nil || err == nil || !strings.Contains(err.Error(), "FD_SETSIZE") {
			t.Fatalf("NewGated = %v, %v; want it refused at FD_SETSIZE", g, err)
		}
	})
	t.Run("a blocking descriptor", func(t *testing.T) {
		fd, _ := nonBlockingPipe(t, false)
		g, err := NewGated(fd, GatedOptions{})
		if g != nil || !errors.Is(err, errBlocking) {
			t.Fatalf("NewGated of a blocking pipe = %v, %v; want it refused", g, err)
		}
	})
}

// A48 (row R142): opens, closes and reads from several goroutines; every
// byte written is read once. Run under -race in P4 step 5.
func TestCancelableConcurrent(t *testing.T) {
	g, w := pipeGated(t, GatedOptions{})
	const total = 2000
	var got strings.Builder
	var gotMu sync.Mutex
	stop := make(chan struct{})
	var wg sync.WaitGroup
	wg.Go(func() {
		for {
			select {
			case <-stop:
				return
			default:
			}
			g.Open()
			time.Sleep(time.Millisecond)
			g.Close()
		}
	})
	wg.Go(func() {
		b := make([]byte, 7)
		for {
			n, err := g.Read(b)
			if err != nil {
				return
			}
			gotMu.Lock()
			got.Write(b[:n])
			full := got.Len() >= total
			gotMu.Unlock()
			if full {
				return
			}
		}
	})
	var want strings.Builder
	for i := range total {
		want.WriteByte(byte('a' + i%26))
	}
	if _, err := w.WriteString(want.String()); err != nil {
		t.Fatal(err)
	}
	testwait.Until(t, "every byte written read", func() bool {
		gotMu.Lock()
		defer gotMu.Unlock()
		return got.Len() >= total
	})
	close(stop)
	g.Open()
	_ = w.Close()
	wg.Wait()
	if s := got.String(); s != want.String() {
		t.Fatalf("read %d bytes; want the %d written, each once and in order", len(s), total)
	}
}
