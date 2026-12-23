package builtin

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/google/jsonschema-go/jsonschema"

	"github.com/maccavelli/gobble-cli/internal/proctree"
	"github.com/maccavelli/gobble-cli/jsonx"
	"github.com/maccavelli/gobble-cli/tool"
)

const (
	// defaultTimeout is a command's timeout when the model gives none
	// (0005-PLAN F1b, owner's decision 2 of 2026-10-07). A stopped command's
	// grace between SIGTERM and SIGKILL (owner's decision 3), and how long
	// its output pipes stay open after, are proctree.KillGrace and
	// proctree.WaitDelay (0087-MADR, the pass-5 note).
	defaultTimeout = 2 * time.Minute
)

// shellIn is what bash and powershell take.
type shellIn struct {
	Command string `json:"command" jsonschema:"the command to run, in this shell's own syntax"`
	Timeout int    `json:"timeout,omitzero" jsonschema:"seconds before the command, and everything it started, is stopped"`
	Workdir string `json:"workdir,omitzero" jsonschema:"the directory to run in, relative to the working directory or absolute; use this instead of cd"`
}

// markerKeys are the 0003-MADR session markers. A command's environment
// has them for its own session, never ones inherited from a gobble that
// started this one.
var markerKeys = []string{"AI_AGENT", "GOBBLE_SESSION_ID", "GOBBLE_SESSION_FILE", "GOBBLE_PROVIDER", "GOBBLE_MODEL", "GOBBLE_THINKING_LEVEL"}

// shell is one way to run a command: the program and its arguments.
type shell struct {
	name string                        // the tool's name, for errors
	find func() (string, error)        // the program
	args func(command string) []string // its arguments
}

// shellSchema publishes a non-empty command and the timeout's bounds and
// default, the maximum from o (0012-MADR D2 rules 6 and 8).
func shellSchema(o Options) tool.Option {
	return tool.WithSchema(func(s *jsonschema.Schema) {
		nonEmpty(s, "command")
		bound(s, "timeout", 1, int(o.MaxTimeout/time.Second), int(defaultTimeout/time.Second))
	})
}

// runShell runs in.Command with sh as a process tree, in the working
// directory or in.Workdir, with the call's markers in its environment. It
// ends the tree, at its cancel, its timeout or its own exit, through
// proctree's ladder: SIGTERM, then SIGKILL after proctree.KillGrace if
// anything is left. A cancel is ctx's error, which the agent reports as
// such.
func runShell(ctx context.Context, sh shell, o Options, in shellIn, env tool.Env) (tool.Result, error) {
	if strings.TrimSpace(in.Command) == "" {
		return tool.Result{}, fmt.Errorf("%s: the command is empty; send the command to run", sh.name)
	}
	program, err := sh.find()
	if err != nil {
		return tool.Result{}, err
	}
	dir, err := workdir(env, sh.name, in.Workdir)
	if err != nil {
		return tool.Result{}, err
	}
	timeout := commandTimeout(in.Timeout, o.MaxTimeout)
	if sh.name == nameBash && o.UseClientTerminal && env.Terminal != nil {
		return runTerminal(ctx, env.Terminal, sh, o, program, dir, in, env, timeout)
	}

	out := &spill{dir: o.OutputDir, report: o.ReportOutput}
	// Not CommandContext: on cancel that kills only the leader, and the
	// runner stops the whole tree itself (stop).
	cmd := exec.Command(program, sh.args(in.Command)...) //nolint:gosec,noctx // G204: the model's command, behind the session's approval; noctx: as above
	cmd.Dir = dir
	cmd.Env = childEnv(os.Environ(), env.Environ)
	w := &detachable{w: out}
	cmd.Stdout, cmd.Stderr = w, w
	cmd.WaitDelay = proctree.WaitDelay
	proctree.Prepare(cmd)
	if err := cmd.Start(); err != nil {
		return tool.Result{}, fmt.Errorf("%s: %w", sh.name, err)
	}
	tree, err := proctree.Watch(cmd)
	if err != nil {
		_ = cmd.Process.Kill() //nolint:errcheck // the call fails with err
		_ = cmd.Wait()         //nolint:errcheck // as above
		return tool.Result{}, fmt.Errorf("%s: %w", sh.name, err)
	}

	timer := proctree.NewTimer(timeout)
	defer timer.Stop()
	stopped := false
	select {
	case <-tree.Exit():
	case <-ctx.Done():
		stopped = true
	case <-timer.C():
		stopped = true
	}
	// One ladder at every end (0087-MADR R7, R26, R27): what the command
	// left running ends with it; background commands are 0005-PLAN X2's.
	rep := tree.End(proctree.KillGrace)
	tree.Release()
	// The reap may go on off the call, where exec may still copy output
	// (R84): what comes after the end is dropped.
	w.detach()
	out.close()
	if stopped && ctx.Err() != nil {
		return tool.Result{}, context.Cause(ctx)
	}
	r, err := shellResult(sh.name, out, rep.Err, stopped, timeout, o.MaxTimeout)
	if err == nil && len(rep.Survivors) > 0 {
		r = withNote(r, rep.String())
	}
	return r, err
}

// detachable is a command's output writer until detach: from then on what
// is written is dropped, so the result is read while exec may still copy
// (0087-MADR R84: the reap continues off the call).
type detachable struct {
	mu sync.Mutex
	w  io.Writer
}

func (d *detachable) Write(p []byte) (int, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.w == nil {
		return len(p), nil
	}
	return d.w.Write(p)
}

func (d *detachable) detach() {
	d.mu.Lock()
	d.w = nil
	d.mu.Unlock()
}

// withNote adds a line to a result's text for what the stop could not do,
// and makes it an error result.
func withNote(r tool.Result, note string) tool.Result {
	n := tool.ErrorResult(r.Text() + "\n[" + note + "]")
	n.Summary = r.Summary
	return n
}

// commandTimeout is the timeout the model asked for, in seconds, or
// defaultTimeout when it asked for none, and never more than maxTimeout.
func commandTimeout(seconds int, maxTimeout time.Duration) time.Duration {
	t := defaultTimeout
	if seconds > 0 {
		t = time.Duration(seconds) * time.Second
	}
	return min(t, maxTimeout)
}

// shellResult is what the model reads: the output's tail, a notice naming
// the whole output's file when it was cut, and a status line.
func shellResult(name string, out *spill, runErr error, stopped bool, timeout, maxTimeout time.Duration) (tool.Result, error) {
	status := 0
	if exit, ok := errors.AsType[*exec.ExitError](runErr); ok {
		status = exit.ExitCode()
	} else if runErr != nil && !stopped && !errors.Is(runErr, exec.ErrWaitDelay) {
		return tool.Result{}, fmt.Errorf("%s: %w", name, runErr)
	}
	return outputResult(out, status, stopped, "", timeout, maxTimeout), nil
}

// outputResult is shellResult's text from the command's status: the
// output's tail, a notice naming the whole output's file when it was cut,
// note when there is one, and a status line.
func outputResult(out *spill, status int, stopped bool, note string, timeout, maxTimeout time.Duration) tool.Result {
	// Windows programs end lines with CRLF; the model reads them as LF. The
	// saved file keeps the bytes as written.
	t := truncateTail(strings.ReplaceAll(string(out.mem), "\r\n", "\n"), maxLines, maxBytes)
	var b strings.Builder
	if t.truncated() || out.file != nil {
		whole := "the whole output could not be saved: " + errText(out.err)
		if out.err == nil && out.cut {
			whole = fmt.Sprintf("the output is in %s; the file holds the first %d MiB", out.path, spillCap>>20)
		} else if out.err == nil && out.path != "" {
			whole = "the whole output is in " + out.path
		} else if out.err == nil {
			whole = "the whole output was not saved"
		}
		fmt.Fprintf(&b, "(output cut: the last %s of %d are shown; %s)\n", count(t.outputLines, "line", "lines"), out.lines(), whole)
	}
	if note != "" {
		b.WriteString(note + "\n")
	}
	b.WriteString(strings.TrimSuffix(t.content, "\n"))
	if b.Len() > 0 {
		b.WriteString("\n")
	}
	if stopped {
		fmt.Fprintf(&b, "[stopped after %d s; give a larger timeout, at most %d]", int(timeout.Seconds()), int(maxTimeout.Seconds()))
		r := tool.ErrorResult(b.String())
		r.Summary = summary(fmt.Sprintf("stopped after %d s", int(timeout.Seconds())))
		return r
	}
	fmt.Fprintf(&b, "[exit status %d]", status)
	r := tool.TextResult(b.String())
	r.IsError = status != 0
	first, _, _ := strings.Cut(strings.TrimSpace(t.content), "\n")
	r.Summary = summary(strings.TrimSpace(fmt.Sprintf("exit status %d: %s", status, first)))
	return r
}

// terminalOutputLimit is the output a client's terminal is asked to keep:
// far more than the model is shown, so a long command's output is saved
// whole, up to it, as a local run's is (0005-PLAN F1d-3).
const terminalOutputLimit = 4 << 20

// runTerminal runs bash in the client's terminal: it creates the terminal,
// waits for the command to exit, and on cancel or the timeout kills it
// (terminal/kill); then it reads the output and releases the terminal. The
// result is a local run's: the same tail, file and status line. Every
// request made after the cancel or the timeout carries its own bound of
// proctree.KillGrace, so the call returns within three of them whatever the
// client does (0087-MADR R9); the command may run on in the client.
func runTerminal(ctx context.Context, term tool.Terminal, sh shell, o Options, program, dir string, in shellIn, env tool.Env, timeout time.Duration) (tool.Result, error) {
	bg := context.WithoutCancel(ctx)
	id, err := term.Create(ctx, tool.TerminalRequest{Command: program, Args: sh.args(in.Command), Cwd: dir, Env: env.Environ, OutputByteLimit: terminalOutputLimit})
	if err != nil {
		return tool.Result{}, fmt.Errorf("%s: the client's terminal: %w", sh.name, err)
	}
	defer func() {
		rctx, cancel := graceContext(bg, nil)
		defer cancel()
		_ = term.Release(rctx, id) //nolint:errcheck // the call's result stands; the client frees what it can
	}()
	type exited struct {
		exit tool.TerminalExit
		err  error
	}
	wctx, wcancel := context.WithCancel(bg)
	defer wcancel()
	done := make(chan exited, 1)
	go func() {
		e, err := term.WaitForExit(wctx, id)
		done <- exited{e, err}
	}()
	timer := proctree.NewTimer(timeout)
	defer timer.Stop()
	var res exited
	stopped := false
	select {
	case res = <-done:
	case <-ctx.Done():
		stopped = true
	case <-timer.C():
		stopped = true
	}
	// After a stop: terminal/kill, the output read and the release, each
	// bounded from its own start, so three graces in all; the exit is read
	// from the output, with no wait of its own. On a normal exit the output
	// read is bounded from a cancel that comes while it waits.
	var octx context.Context
	var ocancel context.CancelFunc
	if stopped {
		kctx, kcancel := graceContext(bg, nil)
		err := term.Kill(kctx, id)
		kcancel()
		if err != nil {
			return tool.Result{}, fmt.Errorf("%s: the client's terminal did not stop the command: %w", sh.name, err)
		}
		if ctx.Err() != nil {
			return tool.Result{}, context.Cause(ctx)
		}
		select {
		case res = <-done:
		default:
		}
		octx, ocancel = graceContext(bg, nil)
	} else {
		if res.err != nil {
			return tool.Result{}, fmt.Errorf("%s: the client's terminal: %w", sh.name, res.err)
		}
		octx, ocancel = graceContext(bg, ctx.Done())
	}
	output, err := term.Output(octx, id)
	ocancel()
	status, note := 0, ""
	switch {
	case err != nil && ctx.Err() != nil:
		return tool.Result{}, context.Cause(ctx)
	case err != nil && !stopped:
		return tool.Result{}, fmt.Errorf("%s: the client's terminal: %w", sh.name, err)
	case err != nil:
		note = "[the client's terminal did not return the output]"
	case res.exit == (tool.TerminalExit{}) && output.Exit != nil:
		res.exit = *output.Exit
	}
	out := &spill{dir: o.OutputDir, report: o.ReportOutput}
	_, _ = out.Write([]byte(output.Output)) //nolint:errcheck // spill records its own error
	out.close()
	switch {
	case res.exit.Code != nil:
		status = *res.exit.Code
	case res.exit.Signal != "":
		status = 1
		note = strings.TrimSpace("[ended by signal " + res.exit.Signal + "] " + note)
	}
	if output.Truncated {
		note = strings.TrimSpace(note + " (the client's terminal kept only the end of the output)")
	}
	return outputResult(out, status, stopped, note, timeout, o.MaxTimeout), nil
}

// graceContext is parent, cancelled proctree.KillGrace after after is
// closed, or after now when after is nil (0087-MADR R9). Its cancel stops
// the timer at once.
func graceContext(parent context.Context, after <-chan struct{}) (context.Context, context.CancelFunc) {
	c, cancel := context.WithCancel(parent)
	bound := func(g proctree.Timer) {
		defer g.Stop()
		select {
		case <-g.C():
			cancel()
		case <-c.Done():
		}
	}
	if after == nil {
		g := proctree.NewTimer(proctree.KillGrace)
		go bound(g)
		return c, func() {
			g.Stop()
			cancel()
		}
	}
	go func() {
		select {
		case <-after:
			bound(proctree.NewTimer(proctree.KillGrace))
		case <-c.Done():
		}
	}()
	return c, cancel
}

func errText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

// workdir is the directory a command runs in: the working directory, or the
// model's workdir resolved against it, which must be a directory.
func workdir(env tool.Env, name, wd string) (string, error) {
	if wd == "" {
		return env.Cwd, nil
	}
	abs := resolve(env, wd)
	info, err := workspace(env).Stat(abs)
	if err != nil {
		return "", fmt.Errorf("%s: workdir %s: %w", name, shown(env, wd), unwrapPath(err))
	}
	if !info.IsDir() {
		return "", fmt.Errorf("%s: workdir %s is not a directory", name, shown(env, wd))
	}
	return abs, nil
}

// childEnv is base without inherited session markers, then extra. On
// Windows names compare without regard to case, as the environment does.
func childEnv(base, extra []string) []string {
	out := slices.DeleteFunc(slices.Clone(base), func(kv string) bool {
		k, _, _ := strings.Cut(kv, "=")
		return slices.ContainsFunc(markerKeys, func(m string) bool { return sameKey(k, m) })
	})
	return append(out, extra...)
}

func sameKey(a, b string) bool {
	if runtime.GOOS == goosWindows {
		return strings.EqualFold(a, b)
	}
	return a == b
}

// shellDescribe titles a call "run <command>".
func shellDescribe(c tool.Call, _ tool.Env) string {
	var a shellIn
	if err := jsonx.Unmarshal(c.Args, &a); err != nil || a.Command == "" {
		return "run ?"
	}
	return title("run " + a.Command)
}

// bashSubject is a bash call's simple commands, each with the pattern an
// "always" saves, or its whole command when it must be raw (0005-PLAN F6-3
// decisions 2 to 6).
func bashSubject(c tool.Call, env tool.Env) tool.Subject {
	var a shellIn
	if err := jsonx.Unmarshal(c.Args, &a); err != nil {
		return tool.Subject{}
	}
	sc := parseShell(a.Command)
	s := tool.Subject{Commands: sc.subjects, Saves: sc.saves}
	// The files it writes, resolved against its workdir as bashOutside
	// resolves its paths (0037-MADR D3).
	at := env
	if a.Workdir != "" {
		at.Cwd = resolve(env, a.Workdir)
	}
	for _, w := range sc.writes {
		if p := resolve(at, w); !slices.Contains(s.Writes, p) {
			s.Writes = append(s.Writes, p)
		}
	}
	return s
}

// powershellSubject is a PowerShell call's whole command, one raw subject:
// gobble has no parser for it (decision 8).
func powershellSubject(c tool.Call, _ tool.Env) tool.Subject {
	var a shellIn
	if err := jsonx.Unmarshal(c.Args, &a); err != nil {
		return tool.Subject{}
	}
	return tool.Subject{Commands: []string{strings.TrimSpace(a.Command)}, Saves: []string{""}}
}

// shellOutside is the Confined answer of PowerShell: its workdir, when it
// is outside the roots.
func shellOutside(c tool.Call, env tool.Env) []string {
	var a shellIn
	if err := jsonx.Unmarshal(c.Args, &a); err != nil {
		return nil
	}
	return outsideOf(workspace(env), env, a.Workdir)
}

// bashOutside is bash's: its workdir, and each directory its cd names, each
// file operand of a file program and each redirection's file, resolved
// against the workdir, ~ at the home directory (fsx.Resolve), when it is
// outside the roots (decision 7).
func bashOutside(c tool.Call, env tool.Env) []string {
	var a shellIn
	if err := jsonx.Unmarshal(c.Args, &a); err != nil {
		return nil
	}
	ws := workspace(env)
	out := outsideOf(ws, env, a.Workdir)
	at := env
	if a.Workdir != "" {
		at.Cwd = resolve(env, a.Workdir)
	}
	for _, p := range parseShell(a.Command).paths {
		for _, o := range outsideOf(ws, at, p) {
			if !slices.Contains(out, o) {
				out = append(out, o)
			}
		}
	}
	return out
}
