package acpserver

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"os/exec"
	"sync"

	acp "github.com/maccavelli/acp-go-sdk2"
)

// ServeOptions configure Serve.
type ServeOptions struct {
	Agent  Options
	Logger *slog.Logger // nil discards the connection's diagnostics
}

// Serve runs gobble's agent over in and out, the stdio of `gobble acp`,
// through the SDK's ServeAgent. It returns nil when in reaches end of file
// and the connection ended cleanly, as acp.EndedCleanly says (a close a
// notification overflow made is not clean), the connection's error
// otherwise, and context.Cause(ctx) when ctx is done first, after a
// graceful shutdown that answers a prompt in flight cancelled; each once the
// connection's handlers have returned, or 5 s have passed (0031-MADR D5;
// 0035-MADR D11). The agent closes after. Nothing but JSON-RPC is written
// to out.
//
// Every path that ends the connection ends the agent's trees first
// (0089-MADR T14, MR14, MR15): in is wrapped, so its end of file or read
// error calls Agent.endConnection before the SDK reads it; a watcher, on a
// goroutine of its own, calls it at the first of ctx's end, the stored
// connection's Done and ServeAgent's return (served), and Serve joins it
// before Agent.Close. The client's $/cancel_request reaches the agent through
// the connection's observer (Agent.observe).
func Serve(ctx context.Context, in io.Reader, out io.Writer, opts ServeOptions) error {
	logger := opts.Logger
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	if opts.Agent.Logger == nil {
		opts.Agent.Logger = logger
	}
	agent := New(opts.Agent)
	bound := make(chan struct{})  // closed at the input wrapper's first Read: the connection is stored
	served := make(chan struct{}) // closed when ServeAgent returns
	watched := make(chan struct{})
	go func() {
		defer close(watched)
		agent.watch(ctx, bound, served)
	}()
	input := &endingReader{r: in, a: agent, bound: bound}
	// The logger goes in at construction: the connection starts reading in
	// inside the constructor, so a later SetLogger would race with it. A
	// client's bare stdio MCP command is resolved on PATH before the SDK
	// checks it, by the SDK's ResolveStdioCommands (0019-MADR D6). The
	// constructor binds the agent through SetAgentConnection before it
	// reads. Every prompt reaches the agent, whose claimTurn refuses a
	// second while one runs, rather than the SDK cancelling the first
	// (0016-MADR A1; 0089-MADR T14's second_prompt_refused).
	err := acp.ServeAgent(ctx, agent, input, out, acp.WithLogger(logger),
		acp.WithInboundRewrite(acp.ResolveStdioCommands(exec.LookPath)),
		acp.WithPromptOverlapPolicy(acp.PromptOverlapConcurrent),
		acp.WithObserver(agent.observe))
	close(served)
	<-watched
	return errors.Join(err, agent.Close())
}

// watch is Serve's watcher (0089-MADR "Goroutines", MR15): once the input
// wrapper has stored the connection (bound), it waits for the first of ctx's
// end, the stored connection's Done and served, then runs the test hook
// watcherWoke and calls endConnection, and returns.
func (a *Agent) watch(ctx context.Context, bound, served <-chan struct{}) {
	select {
	case <-bound:
	case <-ctx.Done():
	case <-served:
	}
	select {
	case <-ctx.Done():
	case <-a.connectionDone():
	case <-served:
	}
	if hook := a.watcherWoke; hook != nil {
		hook()
	}
	a.endConnection()
}

// endingReader is Serve's input: at its first Read it closes bound, and at
// its end of file or read error it calls Agent.endConnection before it
// returns the end to the SDK (0089-MADR L22, MR14's path 7).
type endingReader struct {
	r     io.Reader
	a     *Agent
	bound chan struct{}
	once  sync.Once
}

// Close closes the wrapped input when it can be closed, as the SDK closes
// an input it was given at its shutdown (0016-MADR A1).
func (e *endingReader) Close() error {
	if c, ok := e.r.(io.Closer); ok {
		return c.Close()
	}
	return nil
}

func (e *endingReader) Read(p []byte) (int, error) {
	e.once.Do(func() { close(e.bound) })
	n, err := e.r.Read(p)
	if err != nil {
		e.a.endConnection()
	}
	return n, err
}
