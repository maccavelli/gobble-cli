package mcpclient

import (
	"cmp"
	"context"
	"io"
	"os/exec"
	"sync"
	"sync/atomic"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/maccavelli/gobble-cli/internal/proctree"
)

// Pi's stop timings (pkg-stdio.ts): the grace after stdin closes, and the
// wait after SIGTERM before SIGKILL. They are the defaults of
// Options.StopGrace and Options.StopTimeout (0018-MADR D17).
const (
	stdinGrace   = 500 * time.Millisecond
	closeTimeout = 2 * time.Second
)

// stdioTransport runs a stdio MCP server as Pi does (0002-PLAN Phase 8): in
// its own process tree, a process group on Unix and a Job object on
// Windows, so stopping it stops what it started too. The JSON-RPC is the
// go-sdk's IOTransport over its pipes. grace and timeout are the stop
// timings; zero is Pi's. stop is the server's stopper once it has started.
type stdioTransport struct {
	cmd            *exec.Cmd
	grace, timeout time.Duration
	stop           atomic.Pointer[stopper]
}

var _ mcp.Transport = (*stdioTransport)(nil)

// Connect starts the server and connects to it over stdin and stdout.
func (t *stdioTransport) Connect(ctx context.Context) (mcp.Connection, error) {
	stdout, err := t.cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	stdin, err := t.cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	t.cmd.WaitDelay = proctree.WaitDelay
	proctree.Prepare(t.cmd)
	if err := t.cmd.Start(); err != nil {
		return nil, err
	}
	tr, err := proctree.Watch(t.cmd)
	if err != nil {
		// A server gobble could not stop does not run.
		_ = t.cmd.Process.Kill() //nolint:errcheck // the connection fails with err
		_ = t.cmd.Wait()         //nolint:errcheck // as above
		return nil, err
	}
	s := &stopper{stdin: stdin, tree: tr, grace: cmp.Or(t.grace, stdinGrace), timeout: cmp.Or(t.timeout, closeTimeout)}
	t.stop.Store(s)
	// A server that exits by itself is stopped at once: what it left running
	// ends with it (0087-MADR R7), and its reap closes the pipes, so a
	// descendant holding its stdout cannot keep the connection open.
	go func() {
		<-tr.Exit()
		_ = s.Close() //nolint:errcheck // the stop of a server already gone
	}()
	// The connection closes by closing stdin, not stdout (as the go-sdk's
	// CommandTransport does).
	return (&mcp.IOTransport{Reader: io.NopCloser(stdout), Writer: s}).Connect(ctx)
}

// stopper is the server's stdin. Closing it stops the server as Pi does,
// in one order on every OS (0087-MADR R11, R13): stdin closes; after grace,
// or at once once the server has exited, the tree ends through proctree's
// ladder with timeout as its grace (on Windows, its job terminated), which
// also ends what the server left running (R7).
type stopper struct {
	stdin          io.WriteCloser
	tree           *proctree.Tree
	grace, timeout time.Duration
	once           sync.Once
	err            error
}

// stopStep records each step of a stop, "close-stdin" then "stop-tree",
// for a test (0087-MADR R11); unset outside one.
var stopStep atomic.Pointer[func(step string)]

func step(s string) {
	if f := stopStep.Load(); f != nil {
		(*f)(s)
	}
}

func (s *stopper) Write(p []byte) (int, error) { return s.stdin.Write(p) }

// Close stops the server. It returns stdin's close error only: an exit by
// signal is the asked-for outcome.
func (s *stopper) Close() error {
	s.once.Do(func() {
		s.err = s.stdin.Close()
		step("close-stdin")
		g := proctree.NewTimer(s.grace)
		select {
		case <-s.tree.Exit():
		case <-g.C():
		}
		g.Stop()
		step("stop-tree")
		s.tree.End(s.timeout)
		s.tree.Release()
	})
	return s.err
}

// stopServer stops the connection's stdio server, if it has one, as Close
// does: the stop of a call blocked writing to a server that stopped
// reading (0087-MADR R11).
func (c *conn) stopServer() {
	c.mu.Lock()
	st := c.stdio
	c.mu.Unlock()
	if st == nil {
		return
	}
	if s := st.stop.Load(); s != nil {
		_ = s.Close() //nolint:errcheck // the call reports its own cancel or timeout
	}
}

// guardCall arms the stop of a call made on ctx: once ctx is done, by its
// cancel or its timeout, the server is stopped if the call has not
// returned proctree.KillGrace later (0087-MADR R11, R12). The returned
// func, called when the call returns, disarms it.
func (c *conn) guardCall(ctx context.Context) (disarm func()) {
	returned := make(chan struct{})
	stopAfter := context.AfterFunc(ctx, func() {
		g := proctree.NewTimer(proctree.KillGrace)
		defer g.Stop()
		select {
		case <-g.C():
			c.stopServer()
		case <-returned:
		}
	})
	return func() {
		stopAfter()
		close(returned)
	}
}
