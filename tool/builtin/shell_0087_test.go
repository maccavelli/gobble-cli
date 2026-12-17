package builtin

import (
	"context"
	"encoding/json/jsontext"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/maccavelli/gobble-cli/internal/proctree"
	"github.com/maccavelli/gobble-cli/tool"
)

func fakeClock0087(t *testing.T) *proctree.FakeClock {
	t.Helper()
	c := &proctree.FakeClock{}
	t.Cleanup(proctree.SetClock(c))
	return c
}

// runBashAsync runs bash with args on ctx and returns its result when it
// ends.
func runBashAsync(ctx context.Context, o Options, env tool.Env, args string) <-chan shellOut {
	done := make(chan shellOut, 1)
	go func() {
		r, err := bashWith(o).Run(ctx, tool.Call{Name: "bash", Args: jsontext.Value(args)}, env)
		done <- shellOut{r, err}
	}()
	return done
}

type shellOut struct {
	r   tool.Result
	err error
}

// silentTerminal is a client whose terminal answers the create and then
// nothing it is not told to: each request after it waits for its context,
// and says on its channel that it came.
type silentTerminal struct {
	exits                 bool // WaitForExit answers exit 0 at once
	answersKill           bool // terminal/kill is answered at once
	kill, output, release chan struct{}
}

func newSilentTerminal(exits bool) *silentTerminal {
	return &silentTerminal{exits: exits, kill: make(chan struct{}, 1), output: make(chan struct{}, 1), release: make(chan struct{}, 1)}
}

func (*silentTerminal) Create(context.Context, tool.TerminalRequest) (string, error) {
	return "t1", nil
}

func (s *silentTerminal) WaitForExit(ctx context.Context, _ string) (tool.TerminalExit, error) {
	if s.exits {
		code := 0
		return tool.TerminalExit{Code: &code}, nil
	}
	<-ctx.Done()
	return tool.TerminalExit{}, ctx.Err()
}

func (s *silentTerminal) Output(ctx context.Context, _ string) (tool.TerminalOutput, error) {
	return tool.TerminalOutput{}, s.held(ctx, s.output)
}

func (s *silentTerminal) Kill(ctx context.Context, _ string) error {
	if s.answersKill {
		s.kill <- struct{}{}
		return nil
	}
	return s.held(ctx, s.kill)
}

func (s *silentTerminal) Release(ctx context.Context, _ string) error {
	return s.held(ctx, s.release)
}

func (*silentTerminal) held(ctx context.Context, came chan struct{}) error {
	select {
	case came <- struct{}{}:
	default:
	}
	<-ctx.Done()
	return ctx.Err()
}

// graces advances c by proctree.KillGrace once n timers are pending, and
// counts it.
func graces(c *proctree.FakeClock, n int, count *int) {
	c.WaitTimers(n)
	c.Advance(proctree.KillGrace)
	*count++
}

func terminalRun(t *testing.T, ctx context.Context, term tool.Terminal, args string) <-chan shellOut {
	t.Helper()
	needBash(t)
	o := testOptions(t)
	o.UseClientTerminal = true
	return runBashAsync(ctx, o, tool.Env{Cwd: t.TempDir(), Terminal: term}, args)
}

// A client terminal that stops answering after the create: a cancel during
// the exit wait, and a cancel during a normal exit's output read, each
// return within three graces, and the release is still sent (0087-MADR
// R9).
func TestTerminalBoundedAfterCancel_0087(t *testing.T) {
	t.Run("exit_wait", func(t *testing.T) {
		c := fakeClock0087(t)
		term := newSilentTerminal(false)
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		done := terminalRun(t, ctx, term, `{"command":"sleep 30"}`)
		cancel()
		n := 0
		<-term.kill
		graces(c, 2, &n) // the command's timeout and the kill's bound
		<-term.release
		graces(c, 1, &n)
		out := <-done
		if !errors.Is(out.err, context.Canceled) || n > 3 {
			t.Fatalf("[R9] after %d graces: %+v, %v", n, out.r, out.err)
		}
	})
	t.Run("output_read", func(t *testing.T) {
		c := fakeClock0087(t)
		term := newSilentTerminal(true)
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		done := terminalRun(t, ctx, term, `{"command":"true"}`)
		<-term.output
		cancel()
		n := 0
		graces(c, 2, &n) // the command's timeout and the read's bound
		<-term.release
		graces(c, 1, &n)
		out := <-done
		if !errors.Is(out.err, context.Canceled) || n > 3 {
			t.Fatalf("[R9] after %d graces: %+v, %v", n, out.r, out.err)
		}
	})
}

// The same bounds at the command's timeout (0087-MADR R9).
func TestTerminalTimeoutBounded_0087(t *testing.T) {
	c := fakeClock0087(t)
	term := newSilentTerminal(false)
	done := terminalRun(t, t.Context(), term, `{"command":"sleep 30","timeout":1}`)
	c.WaitTimers(1)
	c.Advance(time.Second)
	n := 0
	<-term.kill
	graces(c, 1, &n)
	<-term.release
	graces(c, 1, &n)
	out := <-done
	if out.err != nil || !out.r.IsError || !strings.Contains(out.r.Text(), "the client's terminal did not stop the command") || n > 3 {
		t.Fatalf("[R9] after %d graces: %+v, %v", n, out.r, out.err)
	}
	// A kill answered, then nothing: the exit comes from the output read,
	// with no wait of its own, so the read and the release are the bounds.
	t.Run("kill_answered", func(t *testing.T) {
		c := fakeClock0087(t)
		term := newSilentTerminal(false)
		term.answersKill = true
		done := terminalRun(t, t.Context(), term, `{"command":"sleep 30","timeout":1}`)
		c.WaitTimers(1)
		c.Advance(time.Second)
		n := 0
		<-term.kill
		<-term.output
		graces(c, 1, &n)
		<-term.release
		graces(c, 1, &n)
		out := <-done
		if out.err != nil || !out.r.IsError || !strings.Contains(out.r.Text(), "[stopped after 1 s") || n > 2 {
			t.Fatalf("[R9] after %d graces: %+v, %v", n, out.r, out.err)
		}
	})
}
