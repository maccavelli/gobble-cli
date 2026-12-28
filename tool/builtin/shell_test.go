package builtin

import (
	"context"
	"encoding/json/jsontext"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/maccavelli/gobble-cli/internal/proctree"
	"github.com/maccavelli/gobble-cli/internal/testwait"
	"github.com/maccavelli/gobble-cli/tool"
)

func needBash(t *testing.T) {
	t.Helper()
	if _, err := findBash(); err != nil {
		t.Skipf("no usable bash: %v", err)
	}
}

// testOptions are the defaults with the output kept in a test directory.
func testOptions(t *testing.T) Options {
	t.Helper()
	return Options{OutputDir: t.TempDir()}.withDefaults()
}

func runBash(t *testing.T, o Options, env tool.Env, args map[string]any) tool.Result {
	t.Helper()
	return call(t, bashWith(o), env, args)
}

func TestBash(t *testing.T) {
	needBash(t)
	o, env := testOptions(t), tool.Env{Cwd: t.TempDir()}
	if r := runBash(t, o, env, map[string]any{"command": "echo hi"}); r.IsError || r.Text() != "hi\n[exit status 0]" || r.Summary != "exit status 0: hi" {
		t.Fatalf("echo = %+v, text %q", r, r.Text())
	}
	if r := runBash(t, o, env, map[string]any{"command": "echo no >&2; exit 3"}); !r.IsError || r.Text() != "no\n[exit status 3]" {
		t.Fatalf("failing command = %q, isError %v", r.Text(), r.IsError)
	}
	if err := os.Mkdir(filepath.Join(env.Cwd, "sub"), 0o750); err != nil {
		t.Fatal(err)
	}
	if r := runBash(t, o, env, map[string]any{"command": `basename "$PWD"`, "workdir": "sub"}); r.Text() != "sub\n[exit status 0]" {
		t.Fatalf("workdir = %q", r.Text())
	}
	if r := runBash(t, o, env, map[string]any{"command": "true", "workdir": "missing"}); !r.IsError || !strings.HasPrefix(r.Text(), "bash: workdir missing: ") {
		t.Fatalf("missing workdir = %q", r.Text())
	}
	o.ShellCommandPrefix = "X=from-the-prefix"
	if r := runBash(t, o, env, map[string]any{"command": "echo $X"}); r.Text() != "from-the-prefix\n[exit status 0]" {
		t.Fatalf("prefix = %q", r.Text())
	}
}

// A command sees its own session's markers, never ones inherited from a
// gobble that started this one.
func TestBashMarkers(t *testing.T) {
	needBash(t)
	t.Setenv("GOBBLE_SESSION_ID", "the-parent's")
	t.Setenv("GOBBLE_MODEL", "inherited")
	env := tool.Env{Cwd: t.TempDir(), Environ: []string{"AI_AGENT=gobble", "GOBBLE_SESSION_ID=s1"}}
	r := runBash(t, testOptions(t), env, map[string]any{"command": `echo "$AI_AGENT $GOBBLE_SESSION_ID [$GOBBLE_MODEL]"`})
	if r.Text() != "gobble s1 []\n[exit status 0]" {
		t.Fatalf("markers = %q", r.Text())
	}
}

func TestCommandTimeout(t *testing.T) {
	for _, tc := range []struct {
		seconds int
		want    time.Duration
	}{{0, 120 * time.Second}, {5, 5 * time.Second}, {9999, 600 * time.Second}} {
		if got := commandTimeout(tc.seconds, defaultMaxTimeout); got != tc.want {
			t.Errorf("commandTimeout(%d) = %v, want %v", tc.seconds, got, tc.want)
		}
	}
}

// The timeout stops the command and what it started. The command's timeout
// runs on a fake clock, which the test moves once the background subshell
// has started; the subshell waits for a file the test never creates, so
// only the stop ends it. The stop then ends the whole tree: proctree reaps
// the command before the call returns, which it does only once the tree is
// empty, and the result names no survivor (0095-PLAN P6 step 4).
func TestBashTimeoutStopsTheTree(t *testing.T) {
	needBash(t)
	c := fakeClock0087(t)
	reaped := make(chan struct{})
	var once sync.Once
	t.Cleanup(proctree.SetHook(func(e proctree.Event) {
		if e.Op == "reap" {
			once.Do(func() { close(reaped) })
		}
	}))
	env := tool.Env{Cwd: t.TempDir()}
	done := runBashAsync(t.Context(), testOptions(t), env, `{"command":"(: > started; until [ -e never ]; do sleep 1; done) & sleep 30","timeout":1}`)
	timed := make(chan struct{})
	go func() {
		c.WaitTimers(1)
		close(timed)
	}()
	testwait.For(t, "the command's timeout timer", timed)
	testwait.Until(t, "the background subshell to start", func() bool {
		_, err := os.Stat(filepath.Join(env.Cwd, "started"))
		return err == nil
	})
	select {
	case out := <-done:
		t.Fatalf("the command ended before its timeout: %+v, %v", out.r, out.err)
	default:
	}
	c.Advance(time.Second)
	out := testwait.For(t, "the stopped command's result", done)
	if out.err != nil || !out.r.IsError || !strings.HasSuffix(out.r.Text(), "[stopped after 1 s; give a larger timeout, at most 600]") {
		t.Fatalf("stopped command = %q, %v", out.r.Text(), out.err)
	}
	select {
	case <-reaped:
	default:
		t.Fatal("the call returned before the stop reaped the command: the tree was not empty")
	}
	if strings.Contains(out.r.Text(), "did not exit after SIGKILL") {
		t.Fatalf("the stop left the tree running: %q", out.r.Text())
	}
}

// SIGTERM comes first, so a command's trap can clean up before the kill.
func TestBashTermBeforeKill(t *testing.T) {
	needBash(t)
	if runtime.GOOS == "windows" {
		t.Skip("Windows has no signal for a tree; its Job object ends it at once")
	}
	env := tool.Env{Cwd: t.TempDir()}
	runBash(t, testOptions(t), env, map[string]any{"command": "trap 'echo cleaned > trapped; exit 0' TERM; sleep 30 & wait", "timeout": 1})
	if b, err := os.ReadFile(filepath.Join(env.Cwd, "trapped")); err != nil || string(b) != "cleaned\n" { //nolint:gosec // test file
		t.Fatalf("the TERM trap did not run: %q, %v", b, err)
	}
}

// A cancelled context stops the command and ends the call. The command waits
// for a file the test never creates, so only the stop can end it: a cancel
// that left it running leaves the call to the hang guard, which fails the test
// (0095-PLAN P6 step 4).
func TestBashCancel(t *testing.T) {
	needBash(t)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	env := tool.Env{Cwd: t.TempDir()}
	done := runBashAsync(ctx, testOptions(t), env, `{"command":": > started; until [ -e never ]; do sleep 1; done"}`)
	testwait.Until(t, "the command to start", func() bool {
		_, err := os.Stat(filepath.Join(env.Cwd, "started"))
		return err == nil
	})
	cancel()
	if out := testwait.For(t, "the cancelled command's end", done); !errors.Is(out.err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", out.err)
	}
}

// A long output gives the model its tail and the file holding all of it.
func TestBashLongOutput(t *testing.T) {
	needBash(t)
	o := testOptions(t)
	r := runBash(t, o, tool.Env{Cwd: t.TempDir()}, map[string]any{"command": `for i in $(seq 1 3000); do echo "line $i"; done`})
	text := r.Text()
	head, rest, _ := strings.Cut(text, "\n")
	const lead = "(output cut: the last 2000 lines of 3000 are shown; the whole output is in "
	if !strings.HasPrefix(head, lead) || !strings.HasSuffix(rest, "line 3000\n[exit status 0]") || strings.Contains(rest, "line 1000\n") {
		t.Fatalf("output starts %q and ends %q", head, rest[max(0, len(rest)-40):])
	}
	path := strings.TrimSuffix(strings.TrimPrefix(head, lead), ")")
	if filepath.Dir(path) != o.OutputDir || !strings.HasPrefix(filepath.Base(path), "gobble-bash-") {
		t.Fatalf("log %s is not a gobble-bash log in %s", path, o.OutputDir)
	}
	b, err := os.ReadFile(path) //nolint:gosec // the log the tool named
	if err != nil || strings.Count(string(b), "\n") != 3000 || !strings.HasPrefix(string(b), "line 1\n") {
		t.Fatalf("log has %d lines, %v", strings.Count(string(b), "\n"), err)
	}
}

func TestSweep(t *testing.T) {
	dir := t.TempDir()
	now := time.Now()
	files := map[string]time.Duration{
		"gobble-bash-old.log": 8 * 24 * time.Hour,
		"gobble-bash-new.log": 6 * 24 * time.Hour,
		"other.txt":           8 * 24 * time.Hour,
	}
	for name, age := range files {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(p, now.Add(-age), now.Add(-age)); err != nil {
			t.Fatal(err)
		}
	}
	sweep(dir, now, outputKeep)
	for name, keep := range map[string]bool{"gobble-bash-old.log": false, "gobble-bash-new.log": true, "other.txt": true} {
		_, err := os.Stat(filepath.Join(dir, name))
		if (err == nil) != keep {
			t.Errorf("%s: kept %v, want %v", name, err == nil, keep)
		}
	}
}

// read may open the output directory without asking; write still asks.
func TestOutputDirIsAReadRoot(t *testing.T) {
	o := testOptions(t)
	cwd := t.TempDir()
	env := tool.Env{Cwd: cwd, Roots: []string{cwd}}
	c := tool.Call{Args: jsontext.Value(`{"path":` + quoteJSON(filepath.Join(o.OutputDir, "gobble-bash-1.log")) + `}`)}
	if got := readWith(o).(tool.Confined).Outside(c, env); got != nil {
		t.Fatalf("read asks about the output directory: %q", got)
	}
	if got := Write().(tool.Confined).Outside(c, env); len(got) != 1 {
		t.Fatalf("write does not ask about the output directory: %q", got)
	}
}

func TestPowerShell(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("powershell is a Windows tool")
	}
	if _, err := findPowerShell(); err != nil {
		t.Skip(err)
	}
	o, env := testOptions(t), tool.Env{Cwd: t.TempDir()}
	ps := powershellWith(o)
	if r := call(t, ps, env, map[string]any{"command": "Write-Output hi"}); r.IsError || r.Text() != "hi\n[exit status 0]" {
		t.Fatalf("Write-Output = %q", r.Text())
	}
	if r := call(t, ps, env, map[string]any{"command": "Write-Output ([char]0x00e9)"}); r.Text() != "é\n[exit status 0]" {
		t.Fatalf("non-ASCII output = %q", r.Text())
	}
}

func quoteJSON(s string) string {
	b, err := jsontext.AppendQuote(nil, s)
	if err != nil {
		panic(err)
	}
	return string(b)
}

// The timeout cap's default is internal/config's tools.bash.maxTimeoutMs
// (600000): a change here, or there, fails one of the two tests (0018-PLAN
// P2 deviation 5).
func TestDefaultMaxTimeout(t *testing.T) {
	if defaultMaxTimeout != 10*time.Minute {
		t.Fatalf("defaultMaxTimeout %v; internal/config's tools.bash.maxTimeoutMs says 10m", defaultMaxTimeout)
	}
}

// A command whose output is not valid UTF-8 gives a result with U+FFFD for
// each invalid byte, where it panicked (0039-MADR defect 1; Confirmation 2).
func TestBashInvalidUTF8Output(t *testing.T) {
	needBash(t)
	o, env := testOptions(t), tool.Env{Cwd: t.TempDir()}
	r := runBash(t, o, env, map[string]any{"command": `printf 'a\377b\n'`})
	if !strings.Contains(r.Text(), "a\uFFFDb") {
		t.Fatalf("bash = %+v, text %q; want U+FFFD for the invalid byte", r, r.Text())
	}
}
