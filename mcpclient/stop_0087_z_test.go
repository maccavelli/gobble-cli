package mcpclient

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/maccavelli/gobble-cli/agent"
	"github.com/maccavelli/gobble-cli/internal/proctree"
	"github.com/maccavelli/gobble-cli/llm"
	"github.com/maccavelli/gobble-cli/llm/llmtest"
	"github.com/maccavelli/gobble-cli/tool"
	"github.com/maccavelli/gobble-cli/tool/builtin"
)

// This file's tests run after stop_0087_test.go's, R10's first.

func needBash(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("no bash")
	}
}

// heldCommand ignores SIGTERM, and marks $MARK once it does.
const heldCommand = `trap '' TERM; : > "$MARK"; sleep 30`

func awaitFile(path string) {
	for {
		if _, err := os.Stat(path); err == nil {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// Each ladder's grace is its kind's: a command's SIGKILL comes KillGrace
// after its SIGTERM, a server's its own StopTimeout after (0087-MADR R54).
func TestLadderGracePerKind_0087(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix: a Windows job has no grace")
	}
	t.Run("command", func(t *testing.T) {
		needBash(t)
		c, r := fakeClock(t), recordTrees(t)
		mark := filepath.Join(t.TempDir(), "mark")
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		done := make(chan error, 1)
		go func() {
			_, err := builtin.Bash().Run(ctx, tool.Call{ID: "c1", Name: "bash", Args: []byte(`{"command":` + strconv.Quote(heldCommand) + `}`)},
				tool.Env{Cwd: t.TempDir(), Environ: []string{"MARK=" + mark}})
			done <- err
		}()
		awaitFile(mark)
		cancel()
		r.await("grace", "")
		c.Advance(proctree.KillGrace - time.Nanosecond)
		c.WaitTimers(2) // the command's timeout, and the grace not yet passed
		if at(r.list(), "group", "SIGKILL") >= 0 {
			t.Fatalf("[R54] a command's SIGKILL before KillGrace: %v", r.list())
		}
		c.Advance(time.Nanosecond)
		r.await("group", "SIGKILL")
		<-done
	})
	t.Run("server", func(t *testing.T) {
		c, r, got := fakeClock(t), recordTrees(t), steps(t)
		const stopTimeout = 10 * time.Second
		f := start0087(t, Options{StopTimeout: stopTimeout}, fxStay+"=1", fxIgnoreTerm+"=1")
		closed := make(chan error, 1)
		go func() { closed <- f.m.Close() }()
		untilStopTree(c, got) // the pending timer is then the stop's grace
		c.Advance(proctree.KillGrace)
		c.WaitTimers(1)
		if at(r.list(), "group", "SIGKILL") >= 0 {
			t.Fatalf("[R54] a server's SIGKILL at KillGrace, before its StopTimeout of %v: %v", stopTimeout, r.list())
		}
		c.Advance(stopTimeout - proctree.KillGrace)
		if err := <-closed; err != nil {
			t.Fatal(err)
		}
		if at(r.list(), "group", "SIGKILL") < 0 {
			t.Fatalf("[R54] no SIGKILL at the server's StopTimeout: %v", r.list())
		}
	})
}

// quietTerminal is a client whose terminal answers the create and then
// nothing: each request waits for its context and says that it came.
type quietTerminal struct{ kill, release chan struct{} }

func (*quietTerminal) Create(context.Context, tool.TerminalRequest) (string, error) {
	return "t1", nil
}

func (*quietTerminal) WaitForExit(ctx context.Context, _ string) (tool.TerminalExit, error) {
	<-ctx.Done()
	return tool.TerminalExit{}, ctx.Err()
}

func (*quietTerminal) Output(ctx context.Context, _ string) (tool.TerminalOutput, error) {
	<-ctx.Done()
	return tool.TerminalOutput{}, ctx.Err()
}

func (q *quietTerminal) Kill(ctx context.Context, _ string) error { return came(ctx, q.kill) }

func (q *quietTerminal) Release(ctx context.Context, _ string) error {
	return came(ctx, q.release)
}

func came(ctx context.Context, ch chan struct{}) error {
	select {
	case ch <- struct{}{}:
	default:
	}
	<-ctx.Done()
	return ctx.Err()
}

// returnsOf is a tool that marks when its Run returns.
type returnsOf struct {
	tool.Tool
	mark func(string)
}

func (w returnsOf) Run(ctx context.Context, c tool.Call, env tool.Env) (tool.Result, error) {
	r, err := w.Tool.Run(ctx, c, env)
	w.mark("run-returned")
	return r, err
}

// A held shell, client terminal and MCP call each return within their own
// bound after a cancel, on the fake clock, and the loop's ToolEnd follows
// each Run's return: the loop is unchanged (0087-MADR R15).
func TestEveryKindReturnsAfterCancel_0087(t *testing.T) {
	for _, kind := range []string{"shell", "terminal", "mcp"} {
		t.Run(kind, func(t *testing.T) {
			var c *proctree.FakeClock // set after the fixture, so the server's stop at cleanup runs on the real clock
			r := recordTrees(t)
			var tl tool.Tool
			env := tool.Env{Cwd: t.TempDir()}
			var args string
			var bound func(cancel context.CancelFunc) // the cancel, then the kind's bound on the clock
			switch kind {
			case "shell":
				needBash(t)
				mark := filepath.Join(t.TempDir(), "mark")
				tl, args, env.Environ = builtin.Bash(), `{"command":`+strconv.Quote(heldCommand)+`}`, []string{"MARK=" + mark}
				bound = func(cancel context.CancelFunc) {
					awaitFile(mark)
					cancel()
					if runtime.GOOS != "windows" { // a Windows job is terminated with no grace
						r.await("grace", "")
						c.Advance(proctree.KillGrace)
					}
				}
			case "terminal":
				needBash(t)
				q := &quietTerminal{kill: make(chan struct{}, 1), release: make(chan struct{}, 1)}
				env.Terminal = q
				tools := builtin.ToolsWith(builtin.Options{UseClientTerminal: true, OutputDir: t.TempDir()})
				tl, args = byName(t, tools, "bash"), `{"command":"sleep 30"}`
				bound = func(cancel context.CancelFunc) {
					cancel()
					<-q.kill
					c.WaitTimers(2) // the command's timeout, and the kill's bound
					c.Advance(proctree.KillGrace)
					<-q.release
					c.WaitTimers(1)
					c.Advance(proctree.KillGrace)
				}
			case "mcp":
				f := start0087(t, Options{})
				t.Cleanup(func() { _ = f.m.Close() })
				tl, args = byName(t, f.m.Tools(nil), "mcp__fx__hold"), `{}`
				bound = func(cancel context.CancelFunc) {
					f.marked("hold")
					cancel()
				}
			}
			c = fakeClock(t)
			var mu sync.Mutex
			var order []string
			mark := func(s string) {
				mu.Lock()
				order = append(order, s)
				mu.Unlock()
			}
			s := llmtest.NewScript(llmtest.ToolCall("c1", tl.Spec().Name, args))
			a := agent.New(agent.Config{Provider: s, Tools: []tool.Tool{returnsOf{tl, mark}}})
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			prompt := llm.Message{Role: llm.RoleUser, Content: []llm.Content{{Type: llm.ContentText, Text: "run it"}}}
			for ev, err := range a.Run(ctx, env, nil, prompt) {
				if err != nil {
					break
				}
				switch ev.(type) {
				case agent.ToolRun:
					go bound(cancel)
				case agent.ToolEnd:
					mark("tool-end")
				}
			}
			mu.Lock()
			got := slices.Clone(order)
			mu.Unlock()
			if rr, te := slices.Index(got, "run-returned"), slices.Index(got, "tool-end"); rr < 0 || te < 0 || rr > te {
				t.Fatalf("[R15] %s: the loop's ToolEnd does not follow Run's return: %q", kind, got)
			}
		})
	}
}
