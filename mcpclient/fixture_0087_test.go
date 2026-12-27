package mcpclient

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/maccavelli/gobble-cli/internal/proctree"
)

// The 0087 fixture's environment. fx0087 is "server" (the fixture serves
// MCP on stdio) or "holder" (it holds the FIFO fxHeld and sleeps).
const (
	fx0087          = "GOBBLE_MCPCLIENT_0087"
	fxStay          = "GOBBLE_0087_STAY"            // "1": the server stays after stdin ends
	fxIgnoreTerm    = "GOBBLE_0087_IGNORE_TERM"     // "1": the server ignores SIGTERM
	fxHolderAtStart = "GOBBLE_0087_HOLDER_AT_START" // "1": the server starts its holder at once
	fxHolderTerm    = "GOBBLE_0087_HOLDER_IGNORES"  // "1": the holder ignores SIGTERM
	fxHolderStdout  = "GOBBLE_0087_HOLDER_STDOUT"   // "1": the holder holds the server's stdout
	fxHeld          = "GOBBLE_0087_HELD"            // the FIFO the holder holds (Unix)
	fxPids          = "GOBBLE_0087_PIDS"            // a file the holder writes its pid to
	fxMarks         = "GOBBLE_0087_MARKS"           // a directory the server marks each held request in
	fxHolderMode    = "GOBBLE_0087_HOLDER_MODE"     // "main_thread_exited" or "multithreaded": hold0087's
	holderLife      = 60 * time.Second
	bigRequest      = 4 << 20 // larger than any pipe's buffer
	holderThreads   = 8       // the threads the multithreaded holder spins (0087-MADR R95)
)

// exitMainThread ends the holder's main thread alone, once its other
// thread is ready to say so through ready; it does not return. Linux sets
// it (holder_0087_linux_test.go): its exit(2) ends one thread.
var exitMainThread func(ready func())

func init() {
	switch os.Getenv(fx0087) {
	case "server":
		os.Exit(serve0087())
	case "holder":
		hold0087()
		os.Exit(0)
	}
}

// stallReader is the server's stdin until stall: from then on no read
// returns, as a server that stopped reading. A read begun before the stall
// still returns, and the stall waits for one to be in flight, so that it
// always is; the server marks "stdin-end" when a read fails: a server that
// stopped reading saw stdin's end only if the close came before the
// request's first byte (0087-MADR R11, the amendment of 2026-12-26).
type stallReader struct {
	stalled atomic.Bool
	reading atomic.Bool // a read has passed the stall's check and not returned
}

func (r *stallReader) Read(p []byte) (int, error) {
	if r.stalled.Load() {
		select {}
	}
	r.reading.Store(true)
	n, err := os.Stdin.Read(p)
	r.reading.Store(false)
	if err != nil {
		mark("stdin-end")
	}
	return n, err
}

// stall stops the reads, once go-sdk's reader has a read in flight: the
// client sends nothing until the stall's answer, so that read is still
// waiting when the next request comes.
func (r *stallReader) stall() {
	for !r.reading.Load() {
		time.Sleep(time.Millisecond)
	}
	r.stalled.Store(true)
}

func serve0087() int {
	if os.Getenv(fxIgnoreTerm) == "1" {
		signal.Ignore(syscall.SIGTERM)
	}
	if os.Getenv(fxHolderAtStart) == "1" {
		if err := startHolder(); err != nil {
			return 5
		}
	}
	in := &stallReader{}
	out := &answerWriter{sent: make(chan struct{})}
	s := mcp.NewServer(&mcp.Implementation{Name: "gobble-0087", Version: "1.0.0"}, nil)
	mcp.AddTool(s, &mcp.Tool{Name: "hold", Description: "Hold the call."},
		func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
			mark("hold")
			<-ctx.Done()
			return nil, nil, ctx.Err()
		})
	mcp.AddTool(s, &mcp.Tool{Name: "stall", Description: "Stop reading stdin."},
		func(context.Context, *mcp.CallToolRequest, struct{}) (*mcp.CallToolResult, any, error) {
			in.stall()
			if err := startHolder(); err != nil {
				return nil, nil, err
			}
			return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: "stalled"}}}, nil, nil
		})
	mcp.AddTool(s, &mcp.Tool{Name: "exit", Description: "Exit once the answer is sent."},
		func(context.Context, *mcp.CallToolRequest, struct{}) (*mcp.CallToolResult, any, error) {
			go func() {
				<-out.sent // the answer goes first: it is in the pipe (0095-PLAN P6 step 2)
				os.Exit(0)
			}()
			return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: exitAnswer}}}, nil, nil
		})
	mcp.AddTool(s, &mcp.Tool{Name: "big", Description: "Take a large argument."},
		func(context.Context, *mcp.CallToolRequest, struct {
			Data string `json:"data"`
		}) (*mcp.CallToolResult, any, error) {
			return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: "ok"}}}, nil, nil
		})
	s.AddResource(&mcp.Resource{URI: "hold://r", Name: "held"},
		func(ctx context.Context, _ *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
			mark("read")
			<-ctx.Done()
			return nil, ctx.Err()
		})
	err := s.Run(context.Background(), &mcp.IOTransport{Reader: io.NopCloser(in), Writer: out})
	if os.Getenv(fxStay) == "1" {
		time.Sleep(holderLife) // stdin has ended; this server stays
	}
	if err != nil {
		return 1
	}
	return 0
}

// exitAnswer is the text of the exit tool's answer, which no other message
// of the server holds.
const exitAnswer = "exit-0087: the server exits once this answer is written"

// answerWriter is the server's stdout. It closes sent once a write that
// holds the exit tool's answer has returned: go-sdk writes each message,
// newline and all, in one Write, and a write to a pipe that has returned is
// in the pipe, which the server's exit does not take back, so the server
// exits once its answer is flushed and acknowledged by the write, with no
// window of real time (0095-PLAN P6 step 2).
type answerWriter struct {
	sent chan struct{}
	once sync.Once
}

func (w *answerWriter) Write(p []byte) (int, error) {
	n, err := os.Stdout.Write(p)
	if err == nil && bytes.Contains(p, []byte(exitAnswer)) {
		w.once.Do(func() { close(w.sent) })
	}
	return n, err
}

func (*answerWriter) Close() error { return os.Stdout.Close() }

// mark records that the server holds a request of kind.
func mark(kind string) {
	if d := os.Getenv(fxMarks); d != "" {
		_ = os.WriteFile(filepath.Join(d, kind), nil, 0o600)
	}
}

// startHolder starts this binary as the holder, a child of the server.
func startHolder() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	c := exec.Command(exe) //nolint:noctx // the holder outlives any context, which is the point
	c.Env = append(os.Environ(), fx0087+"=holder")
	if os.Getenv(fxHolderStdout) == "1" {
		c.Stdout = os.Stdout // the server's stdout, held past its exit
	}
	return c.Start()
}

// hold0087 holds the FIFO fxHeld and sleeps. Its mode, fxHolderMode:
// "main_thread_exited" ends its main thread alone, its other threads
// holding the FIFO, and writes its pid only once its stat says so (Linux,
// 0087-MADR R94); "multithreaded" spins holderThreads locked threads, so
// that its main thread can exit before them when it is killed (R95).
func hold0087() {
	if os.Getenv(fxHolderTerm) == "1" {
		signal.Ignore(syscall.SIGTERM)
	}
	if os.Getenv(fxHolderMode) == "multithreaded" { // its threads spin before it opens the FIFO the test waits on
		var locked sync.WaitGroup
		locked.Add(holderThreads)
		for range holderThreads {
			go func() {
				runtime.LockOSThread()
				locked.Done()
				for {
					runtime.Gosched()
				}
			}()
		}
		locked.Wait()
	}
	if p := os.Getenv(fxHeld); p != "" {
		f, err := os.OpenFile(p, os.O_WRONLY, 0)
		if err != nil {
			os.Exit(4)
		}
		defer f.Close()
	}
	if os.Getenv(fxHolderMode) == "main_thread_exited" {
		if exitMainThread == nil {
			os.Exit(6)
		}
		exitMainThread(func() {
			p := os.Getenv(fxPids)
			_ = os.WriteFile(p+".tmp", fmt.Appendf(nil, "%d", os.Getpid()), 0o600)
			_ = os.Rename(p+".tmp", p) // whole, for the test that reads it
		})
	}
	if p := os.Getenv(fxPids); p != "" {
		_ = os.WriteFile(p, fmt.Appendf(nil, "%d", os.Getpid()), 0o600)
	}
	time.Sleep(holderLife)
}

// procState reads a process's state and thread count from one read of
// /proc/<pid>/stat (proc(5): fields 3 and 20). Linux only.
func procState(pid int) (state byte, threads int, err error) {
	b, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	if err != nil {
		return 0, 0, err
	}
	_, rest, ok := bytes.CutLast(b, []byte(")"))
	f := bytes.Fields(rest)
	if !ok || len(f) < 18 {
		return 0, 0, fmt.Errorf("/proc/%d/stat: %q", pid, b)
	}
	threads, err = strconv.Atoi(string(f[17]))
	return f[0][0], threads, err
}

// mainThreadExited waits for the main_thread_exited holder's pid in the
// file pids, then reads its stat: Z with two threads or more, or the test
// fails, never skips (0087-MADR R94).
func mainThreadExited(t *testing.T, row, pids string) {
	t.Helper()
	pid := 0
	for pid == 0 {
		b, err := os.ReadFile(pids)
		if err == nil {
			if pid, err = strconv.Atoi(string(b)); err != nil {
				t.Fatalf("[%s] the holder's pid file reads %q", row, b)
			}
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if st, n, err := procState(pid); err != nil || st != 'Z' || n < 2 {
		t.Fatalf("[%s] the holder's stat reads %c with %d threads (%v), not Z with 2 or more", row, st, n, err)
	}
}

// fixture0087 is a connected 0087 fixture and what its test watches.
type fixture0087 struct {
	m     *Manager
	marks string
	h     *holder
}

// start0087 connects the 0087 fixture with the environment given, a
// holder watched by the test, and options o.
func start0087(t *testing.T, o Options, env ...string) *fixture0087 {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	f := &fixture0087{marks: t.TempDir(), h: newHolder(t)}
	s := Server{Name: "fx", Command: exe, Timeout: DefaultTimeout, Enabled: true, Literal: true,
		Env: []Pair{{Name: fx0087, Value: "server"}, {Name: fxMarks, Value: f.marks}}}
	s.Env = append(s.Env, f.h.env()...)
	for _, kv := range env {
		k, v, _ := strings.Cut(kv, "=")
		s.Env = append(s.Env, Pair{Name: k, Value: v})
	}
	f.m = Start(t.Context(), []Server{s}, o)
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	if err := f.m.Wait(ctx); err != nil {
		t.Fatal(err)
	}
	if st := f.m.Statuses()[0]; st.State != StateConnected {
		t.Fatalf("fixture %s: %s", st.State, st.Error)
	}
	return f
}

// marked waits until the server holds a request of kind.
func (f *fixture0087) marked(kind string) {
	for {
		if _, err := os.Stat(filepath.Join(f.marks, kind)); err == nil {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// gatedStdin is the server's stdin with a gate on a large write: the write
// says it has begun, then waits for the gate before it is made. Once the
// gate is open it puts its first byte in the pipe when the test asks
// (firstByte), or once stdin has closed, says so, and writes the rest; so
// a test that does not ask always meets the close before the first byte,
// which is what makes the plant that drops firstByte deterministic
// (0087-MADR R11, the amendment of 2026-12-26).
type gatedStdin struct {
	io.WriteCloser
	begun     chan struct{}
	gate      chan struct{}
	asked     chan struct{} // the test waits for the first byte
	first     chan struct{} // the first byte is in the pipe, or its write failed
	closed    chan struct{} // stdin has closed
	once      sync.Once
	firstOnce sync.Once
	closeOnce sync.Once
}

func (g *gatedStdin) Write(p []byte) (int, error) {
	if len(p) < bigRequest {
		return g.WriteCloser.Write(p)
	}
	g.once.Do(func() { close(g.begun) })
	<-g.gate
	select {
	case <-g.asked:
	case <-g.closed:
	}
	n, err := g.WriteCloser.Write(p[:1])
	g.firstOnce.Do(func() { close(g.first) })
	if err != nil {
		return n, err
	}
	m, err := g.WriteCloser.Write(p[1:])
	return n + m, err
}

// Close closes the server's stdin, then says so.
func (g *gatedStdin) Close() error {
	err := g.WriteCloser.Close()
	g.closeOnce.Do(func() { close(g.closed) })
	return err
}

// firstByte asks the gated write for its first byte and waits until it is
// in the pipe. Call it once the gate is open.
func (g *gatedStdin) firstByte() {
	close(g.asked)
	<-g.first
}

// gate puts a gate on the server's stdin. Call it with no request in
// flight.
func (f *fixture0087) gate(t *testing.T) *gatedStdin {
	t.Helper()
	c := f.m.conns[0]
	c.mu.Lock()
	s := c.stdio.stop.Load()
	c.mu.Unlock()
	g := &gatedStdin{WriteCloser: s.stdin, begun: make(chan struct{}), gate: make(chan struct{}),
		asked: make(chan struct{}), first: make(chan struct{}), closed: make(chan struct{})}
	s.stdin = g
	return g
}

// steps records the stops' steps for the test.
func steps(t *testing.T) func() []string {
	t.Helper()
	var mu sync.Mutex
	var got []string
	rec := func(s string) {
		mu.Lock()
		got = append(got, s)
		mu.Unlock()
	}
	stopStep.Store(&rec)
	t.Cleanup(func() { stopStep.Store(nil) })
	return func() []string {
		mu.Lock()
		defer mu.Unlock()
		return slices.Clone(got)
	}
}

// trees records the steps proctree's trees take.
type trees struct {
	mu   sync.Mutex
	cond *sync.Cond
	evs  []proctree.Event
}

func recordTrees(t *testing.T) *trees {
	t.Helper()
	r := &trees{}
	r.cond = sync.NewCond(&r.mu)
	restore := proctree.SetHook(func(e proctree.Event) {
		r.mu.Lock()
		r.evs = append(r.evs, e)
		r.cond.Broadcast()
		r.mu.Unlock()
	})
	t.Cleanup(restore)
	return r
}

func (r *trees) list() []proctree.Event {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.evs)
}

// awaitFunc blocks until the events recorded satisfy done.
func (r *trees) awaitFunc(done func([]proctree.Event) bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for !done(r.evs) {
		r.cond.Wait()
	}
}

// await blocks until an event op with sig ("" for any) is recorded.
func (r *trees) await(op, sig string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for at(r.evs, op, sig) < 0 {
		r.cond.Wait()
	}
}

func at(evs []proctree.Event, op, sig string) int {
	return slices.IndexFunc(evs, func(e proctree.Event) bool { return e.Op == op && (sig == "" || e.Sig == sig) })
}

// of is the events of the tree whose leader is pid.
func of(evs []proctree.Event, pid int) []proctree.Event {
	return slices.DeleteFunc(slices.Clone(evs), func(e proctree.Event) bool { return e.Pid != pid })
}

func laddered(evs []proctree.Event) bool {
	order := []int{at(evs, "group", "SIGTERM"), at(evs, "group", "SIGCONT"), at(evs, "group", "SIGKILL"), at(evs, "reap", "")}
	return !slices.Contains(order, -1) && slices.IsSorted(order)
}

// fakeClock sets a fake clock for the test.
func fakeClock(t *testing.T) *proctree.FakeClock {
	t.Helper()
	c := &proctree.FakeClock{}
	t.Cleanup(proctree.SetClock(c))
	return c
}

// driveGraces advances c past each grace a ladder begins, so that no other
// row's plant holds a test on the clock; the wait after a SIGKILL is left
// to the processes' real end.
func driveGraces(t *testing.T, r *trees, c *proctree.FakeClock) {
	t.Helper()
	stop := make(chan struct{})
	t.Cleanup(func() {
		close(stop)
		r.mu.Lock()
		r.cond.Broadcast()
		r.mu.Unlock()
	})
	go func() {
		r.mu.Lock()
		defer r.mu.Unlock()
		for i := 0; ; i++ {
			for i >= len(r.evs) {
				select {
				case <-stop:
					return
				default:
				}
				r.cond.Wait()
			}
			if r.evs[i].Op == "grace" {
				r.mu.Unlock()
				c.Advance(time.Hour)
				r.mu.Lock()
			}
		}
	}()
}

// untilStopTree advances c past StopGrace until the tree's stop has begun,
// whatever the order of the stop's steps; the timer then pending is the
// tree's own, which the caller or driveGraces advances.
func untilStopTree(c *proctree.FakeClock, got func() []string) {
	for {
		c.WaitTimers(1)
		if slices.Contains(got(), "stop-tree") {
			return
		}
		c.Advance(time.Hour)
	}
}

// stopGrace advances c past a stop's StopGrace, once it is the one timer
// pending.
func stopGrace(c *proctree.FakeClock) {
	c.WaitTimers(1)
	c.Advance(time.Hour)
}
