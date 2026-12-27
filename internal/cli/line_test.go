package cli

import (
	"cmp"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/maccavelli/go-tui-lib/v2/inline"

	"github.com/maccavelli/gobble-cli/acpclient/acptest"
	"github.com/maccavelli/gobble-cli/internal/cli/term"
	"github.com/maccavelli/gobble-cli/internal/cli/term/termtest"
	"github.com/maccavelli/gobble-cli/internal/testwait"
	"github.com/maccavelli/gobble-cli/llm/llmtest"
	"github.com/maccavelli/gobble-cli/llm/provider"
	"github.com/maccavelli/gobble-cli/personality"
)

// lineHarness runs a line session over a pipe, with raw mode stubbed and
// stdout and stderr captured.
type lineHarness struct {
	t              testing.TB
	agent          *acptest.ScriptAgent
	e              *runEnv
	keys           io.WriteCloser
	cwd            string
	voice          *personality.Voice // the session's lines; nil is boring
	stdout, stderr *syncBuffer
	done           chan error
	// answer is pressed for the sign-in offered when no provider has a
	// credential; "" declines it (0025-MADR D7), with "n" and enter.
	answer string
	// enter is the line end the harness's questions are answered with,
	// "\r" unless a test sets it: a POSIX terminal's cooked Enter is "\n",
	// a Windows console's line read gives "\r\n" (0063-PLAN P1 step 2).
	enter string
	// noAnswer leaves the first offer unanswered, for a test that answers
	// it itself.
	noAnswer bool
	// flushes gives the session's terminal input the flush a terminal's
	// has, through termFlush, which the test stubs (0063-PLAN P2, A24, A29).
	flushes bool
	// tty, when set, is the session's input in place of the pipe: a
	// terminal's queue, which a stubbed termFlush can empty.
	tty *ttyQueue
	// tell gives the session's terminal input the warning writer the
	// process's has, so a queued fallback warning is written before a
	// question's text (0063-MADR D23, row R156; P2b build pass 2).
	tell bool

	mu             sync.Mutex
	raws, restores int
	// cookedReads counts the reads of stdin started out of raw mode.
	cookedReads int
	// pressed and taken count the bytes written to the session's input and
	// read from it; parked is stderr as it was at each read that started
	// with nothing pressed left to take, so it blocks until the next press
	// (0095-MADR R32, seam S7).
	pressed, taken int
	parked         []string
	// resize is the session's resize notice, sent by a test; noResize runs
	// the session as off a terminal, with none.
	resize   chan struct{}
	noResize bool
	// termWidth, when set, is the terminal's width the session reads.
	termWidth func() int
	// ls is the session started.
	ls *lineSession
}

// rawCheckedInput is the session's stdin, counting the reads started while
// the terminal is out of raw mode.
type rawCheckedInput struct {
	h *lineHarness
	r io.Reader
}

func (c *rawCheckedInput) Read(p []byte) (int, error) {
	c.h.mu.Lock()
	if c.h.raws == c.h.restores {
		c.h.cookedReads++
	}
	if c.h.nothingPressedLocked() {
		c.h.parked = append(c.h.parked, c.h.stderr.String())
	}
	c.h.mu.Unlock()
	n, err := c.r.Read(p)
	c.h.mu.Lock()
	c.h.taken += n
	c.h.mu.Unlock()
	return n, err
}

// nothingPressedLocked reports whether no byte pressed waits to be read:
// a terminal's queue empty (a flush drops what it holds), or every byte
// written to the pipe taken. h.mu is held.
func (h *lineHarness) nothingPressedLocked() bool {
	if h.tty != nil {
		return h.tty.queued() == 0
	}
	return h.taken == h.pressed
}

// pressedKeys is the session's input's write end, counting what is
// written before it is written, so a read that starts with all of it taken
// is known to block (0095-MADR R32, seam S7).
type pressedKeys struct {
	h *lineHarness
	w io.WriteCloser
}

func (k *pressedKeys) Write(p []byte) (int, error) {
	k.h.mu.Lock()
	k.h.pressed += len(p)
	k.h.mu.Unlock()
	n, err := k.w.Write(p)
	if n < len(p) {
		k.h.mu.Lock()
		k.h.pressed -= len(p) - n
		k.h.mu.Unlock()
	}
	return n, err
}

func (k *pressedKeys) Close() error { return k.w.Close() }

// parkedAt waits, through the hang guard, for the first read of the
// session's input that started with nothing pressed left to take, so that
// it blocks until the next press, at a point where stderr held want, and
// returns stderr as it was then. Whatever the session writes before that
// read is in it: the session writes before it asks for the read (0095-MADR
// R32, seam S7, T4).
func (h *lineHarness) parkedAt(want string) string {
	h.t.Helper()
	var at string
	testwait.Until(h.t, "the session blocked in a read after "+strconv.Quote(want), func() bool {
		h.mu.Lock()
		defer h.mu.Unlock()
		for _, s := range h.parked {
			if strings.Contains(s, want) {
				at = s
				return true
			}
		}
		return false
	})
	return at
}

// ttyQueue is a terminal's input queue: what is written waits there until
// a read takes it, never blocking the writer, and flush empties it, as
// tcflush or FlushConsoleInputBuffer empty a terminal's (0063-MADR D12).
type ttyQueue struct {
	mu     sync.Mutex
	more   *sync.Cond
	buf    []byte
	closed bool
}

func newTTYQueue() *ttyQueue {
	q := &ttyQueue{}
	q.more = sync.NewCond(&q.mu)
	return q
}

func (q *ttyQueue) Write(p []byte) (int, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.closed {
		return 0, io.ErrClosedPipe
	}
	q.buf = append(q.buf, p...)
	q.more.Broadcast()
	return len(p), nil
}

func (q *ttyQueue) Read(p []byte) (int, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	for len(q.buf) == 0 && !q.closed {
		q.more.Wait()
	}
	if len(q.buf) == 0 {
		return 0, io.EOF
	}
	n := copy(p, q.buf)
	q.buf = q.buf[n:]
	return n, nil
}

func (q *ttyQueue) Close() error {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.closed = true
	q.more.Broadcast()
	return nil
}

// queued is how many bytes wait in the queue.
func (q *ttyQueue) queued() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return len(q.buf)
}

// flush drops what waits in the queue.
func (q *ttyQueue) flush() {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.buf = nil
}

func newLineHarness(t testing.TB, agent *acptest.ScriptAgent) *lineHarness {
	t.Helper()
	t.Setenv("GOBBLE_HOME", t.TempDir())
	withAgent(t, agent)
	h := &lineHarness{t: t, agent: agent, stdout: &syncBuffer{}, stderr: &syncBuffer{}, done: make(chan error, 1)}
	caps := term.Caps{In: true, Out: term.Stream{TTY: true, Width: 80}, Err: term.Stream{Width: 80}}
	out := &Output{out: h.stdout, err: h.stderr, caps: caps}
	h.e = &runEnv{ctx: t.Context(), out: out, logs: &lazyLog{out: out}, intr: &interrupts{}, now: time.Now}
	t.Cleanup(func() {
		if err := h.e.logs.close(); err != nil {
			t.Error(err)
		}
	})
	ownListings(t, h.e)
	return h
}

// newModelHarness is a line harness over gobble's own agent, on the
// scripted model, in cwd.
func newModelHarness(t *testing.T, s *llmtest.Script, cwd string) *lineHarness {
	t.Helper()
	t.Setenv("GOBBLE_HOME", t.TempDir())
	withModel(t, s)
	h := &lineHarness{t: t, cwd: cwd, stdout: &syncBuffer{}, stderr: &syncBuffer{}, done: make(chan error, 1)}
	caps := term.Caps{In: true, Out: term.Stream{TTY: true, Width: 80}, Err: term.Stream{Width: 80}}
	out := &Output{out: h.stdout, err: h.stderr, caps: caps}
	h.e = &runEnv{ctx: t.Context(), out: out, logs: &lazyLog{out: out}, intr: &interrupts{}, now: time.Now}
	t.Cleanup(func() {
		if err := h.e.logs.close(); err != nil {
			t.Error(err)
		}
	})
	ownListings(t, h.e)
	return h
}

// start runs the session with first as the composed first prompt. With
// no provider's credential set, it answers the sign-in the session offers
// first with answer, declining it unless a test set it (0025-MADR D7), so
// the session goes on as it did before the offer.
func (h *lineHarness) start(first Prompt) {
	var keysR io.Reader
	var keysW io.WriteCloser
	if h.tty != nil {
		keysR, keysW = h.tty, h.tty
	} else {
		keysR, keysW = io.Pipe()
	}
	h.keys = &pressedKeys{h: h, w: keysW}
	cwd := h.cwd
	if cwd == "" {
		cwd = acptest.Abs("/work")
	}
	h.resize = make(chan struct{}, 1)
	// The pipe reaches the session as the process's one terminal input
	// (0063-PLAN P2 step 6); with flushes set, it flushes through termFlush,
	// which the test stubs, as a terminal's does.
	var flush func() error
	if h.flushes {
		flush = h.e.flushTerminal
	}
	h.e.termIn = newTerminalInput(inline.NewReader(&rawCheckedInput{h: h, r: keysR}), flush)
	if h.tell {
		h.e.termIn.tell = h.e.tellWaitWarn
	}
	ls := &lineSession{e: h.e, cwd: cwd, base: cwd, raw: h.raw, voice: h.voice,
		resize: h.resize, termWidth: h.termWidth}
	if h.noResize {
		ls.resize = nil
	}
	h.ls = ls
	offered := !slices.ContainsFunc(provider.KeyProviders(), h.e.hasCredential)
	go func() { h.done <- ls.run(first) }()
	h.t.Cleanup(func() { keysW.Close() }) //nolint:errcheck,gosec // test cleanup
	if offered && !h.noAnswer {
		h.press(cmp.Or(h.answer, "n"+h.enterKey()))
	}
}

// enterKey is the line end the harness answers a question with.
func (h *lineHarness) enterKey() string { return cmp.Or(h.enter, "\r") }

func (h *lineHarness) raw() (func() error, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.raws++
	return func() error {
		h.mu.Lock()
		defer h.mu.Unlock()
		h.restores++
		return nil
	}, nil
}

func (h *lineHarness) press(s string) {
	h.t.Helper()
	if _, err := io.WriteString(h.keys, s); err != nil {
		h.t.Fatal(err)
	}
}

// wait returns the session's error once it ends, through the hang guard
// (0095-MADR T9, R6; 2026-12-27, 0095-PLAN P2, in place of 10 s): a session
// that never ends fails naming the wait, with stdout and stderr logged.
func (h *lineHarness) wait() error {
	h.t.Helper()
	select {
	case err := <-h.done:
		return err
	default:
	}
	g := testwait.New(h.t)
	ctx, cancel := g.Context(h.t, "the line session's end")
	defer cancel()
	select {
	case err := <-h.done:
		return err
	case <-ctx.Done():
		h.t.Fatalf("the line session did not end; stdout %q, stderr %q", h.stdout.String(), h.stderr.String())
		return nil
	}
}

// A prompt is one turn; Ctrl+D on an empty line ends the session with
// session/close, and every raw mode entered is restored.
func TestLineSessionTurn(t *testing.T) {
	agent := &acptest.ScriptAgent{Turns: []acptest.Turn{{Updates: []string{chunk("reply-1\n")}}}}
	h := newLineHarness(t, agent)
	h.start(Prompt{})
	h.press("hello\r")
	waitUntil(t, func() bool { return strings.Contains(h.stdout.String(), "reply-1") })
	h.press("\x04")
	if err := h.wait(); err != nil {
		t.Fatalf("session ended with %v", err)
	}
	if got := strings.Join(agent.Methods(), ","); got != "initialize,session/new,session/prompt,session/close" {
		t.Fatalf("methods %s", got)
	}
	if p := agent.Prompts(); len(p) != 1 || !strings.Contains(p[0], `"text":"hello"`) {
		t.Fatalf("prompts %q", p)
	}
	h.mu.Lock()
	raws, restores := h.raws, h.restores
	h.mu.Unlock()
	if raws != 2 || restores != 2 {
		t.Fatalf("raw mode entered %d times and restored %d; want 2 and 2 (start, after the turn)", raws, restores)
	}
	if !strings.Contains(h.stderr.String(), "0s") {
		t.Fatalf("no status line on stderr: %q", h.stderr.String())
	}
}

// Stdin is read only when the editor or a question asks. Out of raw mode,
// only the sign-in question's answer is read: never ahead, after the
// answer or during a turn, where on Windows the read would stay a line
// read once raw mode is back (0027-MADR D5, as amended for P5).
func TestLineSessionReadsOnlyWhenAsked(t *testing.T) {
	for _, p := range provider.KeyProviders() {
		t.Setenv(provider.CredentialVar(p), "")
	}
	agent := &acptest.ScriptAgent{Turns: []acptest.Turn{{Updates: []string{chunk("reply-1\n")}}}}
	h := newLineHarness(t, agent)
	if slices.ContainsFunc(provider.KeyProviders(), h.e.hasCredential) {
		t.Fatal("a provider has a credential; the sign-in question is not offered")
	}
	h.start(Prompt{})
	h.press("hello\r")
	waitUntil(t, func() bool { return strings.Contains(h.stdout.String(), "reply-1") })
	h.press("\x04")
	if err := h.wait(); err != nil {
		t.Fatalf("session ended with %v", err)
	}
	h.mu.Lock()
	cooked := h.cookedReads
	h.mu.Unlock()
	if cooked != 1 {
		t.Fatalf("%d reads of stdin started out of raw mode; want 1, the sign-in question's", cooked)
	}
}

// A resize at the prompt that narrows the terminal asks it where its
// cursor is, and on the reply draws the line again, with no key pressed
// (0030-MADR D1, D2). One that leaves the width as it was asks nothing:
// go-tui-lib's region redraws only at a new width (0035-PLAN P17).
func TestLineSessionRedrawsOnResize(t *testing.T) {
	h := newLineHarness(t, &acptest.ScriptAgent{})
	var width atomic.Int64
	width.Store(80)
	h.termWidth = func() int { return int(width.Load()) }
	h.start(Prompt{})
	waitUntil(t, func() bool { return strings.Contains(h.stdout.String(), "> ") })
	width.Store(60)
	h.resize <- struct{}{}
	waitUntil(t, func() bool { return strings.Contains(h.stdout.String(), "\x1b[6n") })
	n := len(h.stdout.String())
	h.press("\x1b[3;3R")
	waitUntil(t, func() bool { return strings.Contains(h.stdout.String()[n:], "\r\x1b[J") })
	h.press("\x04")
	if err := h.wait(); err != nil {
		t.Fatal(err)
	}
}

// modeLog is stdout and stderr in one, as a terminal shows them, noting
// for each write whether the terminal was in raw mode.
type modeLog struct {
	h      *lineHarness
	mu     sync.Mutex
	writes []string
	raw    []bool
}

func (m *modeLog) Write(p []byte) (int, error) {
	m.h.mu.Lock()
	raw := m.h.raws > m.h.restores
	m.h.mu.Unlock()
	m.mu.Lock()
	defer m.mu.Unlock()
	m.writes = append(m.writes, string(p))
	m.raw = append(m.raw, raw)
	return len(p), nil
}

func (m *modeLog) String() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return strings.Join(m.writes, "")
}

// After a second Ctrl+C, the goodbye has a row of its own below the last
// prompt, and is written with raw mode and bracketed paste already off, so
// its line end is a real one (0027-MADR D3, as amended for P5).
func TestGoodbyeOnItsOwnRow(t *testing.T) {
	h := newLineHarness(t, &acptest.ScriptAgent{})
	dry := dryVoice(t)
	h.voice = dry
	h.e.out.caps.Err.TTY = true
	log := &modeLog{h: h}
	h.e.out.out, h.e.out.err = log, log
	h.start(Prompt{})
	h.press("\x03")
	h.press("\x03")
	if err := h.wait(); err != nil {
		t.Fatalf("session ended with %v", err)
	}
	goodbyes := dry.Variants(personality.SessionGoodbye, nil)
	log.mu.Lock()
	at := slices.IndexFunc(log.writes, func(w string) bool {
		return slices.ContainsFunc(goodbyes, func(g string) bool { return strings.Contains(w, g) })
	})
	var before string
	var raw bool
	if at >= 0 {
		before, raw = strings.Join(log.writes[:at], ""), log.raw[at]
	}
	log.mu.Unlock()
	if at < 0 {
		t.Fatalf("no goodbye in %q", log.String())
	}
	if raw {
		t.Error("the goodbye was written in raw mode")
	}
	if strings.LastIndex(before, "\x1b[?2004l") < strings.LastIndex(before, "\x1b[?2004h") {
		t.Error("the goodbye was written with bracketed paste on")
	}
	lines := screenOf(log.String(), 80).Lines()
	if !slices.ContainsFunc(lines, func(l string) bool { return slices.Contains(goodbyes, l) }) {
		for len(lines) > 0 && lines[len(lines)-1] == "" {
			lines = lines[:len(lines)-1]
		}
		t.Errorf("no row holds the goodbye alone: %q", lines)
	}
}

// Nothing but initialize reaches the agent before the first prompt (D5).
func TestLineSessionNoSessionBeforePrompt(t *testing.T) {
	agent := &acptest.ScriptAgent{}
	h := newLineHarness(t, agent)
	h.start(Prompt{})
	waitUntil(t, func() bool { return strings.Contains(h.stdout.String(), "> ") })
	if got := strings.Join(agent.Methods(), ","); got != "initialize" {
		t.Fatalf("before any prompt the agent received %s; want only initialize", got)
	}
	if !strings.Contains(h.stderr.String(), "Warning: no model credential: set one of ") {
		t.Fatalf("stderr %q lacks the credential warning (D1)", h.stderr.String())
	}
	h.press("\x04")
	if err := h.wait(); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(agent.Methods(), ","); got != "initialize" {
		t.Fatalf("a session with no prompt sent %s", got)
	}
}

// The composed input is the first turn.
func TestLineSessionFirstPrompt(t *testing.T) {
	agent := &acptest.ScriptAgent{Turns: []acptest.Turn{{}}}
	h := newLineHarness(t, agent)
	h.start(Prompt{Text: "fix the test"})
	waitUntil(t, func() bool { return len(agent.Prompts()) == 1 })
	if t.Failed() { // waitUntil reports; stop before indexing no prompt (0019-MADR D8)
		t.FailNow()
	}
	h.press("\x04")
	if err := h.wait(); err != nil {
		t.Fatal(err)
	}
	if p := agent.Prompts(); !strings.Contains(p[0], `"text":"fix the test"`) {
		t.Fatalf("prompts %q", p)
	}
}

// Ctrl+C during a turn sends session/cancel and returns to the prompt
// (D5); the session then goes on.
func TestLineSessionCancel(t *testing.T) {
	agent := &acptest.ScriptAgent{Turns: []acptest.Turn{{WaitCancel: true}, {Updates: []string{chunk("after")}}}}
	h := newLineHarness(t, agent)
	h.start(Prompt{})
	h.press("wait\r")
	waitUntil(t, func() bool { return len(agent.Prompts()) == 1 })
	if !h.e.intr.take() {
		t.Fatal("the running turn did not take the interrupt")
	}
	waitUntil(t, func() bool { return strings.Contains(h.stderr.String(), "cancelled") })
	h.press("again\r")
	waitUntil(t, func() bool { return strings.Contains(h.stdout.String(), "after") })
	h.press("\x04")
	if err := h.wait(); err != nil {
		t.Fatal(err)
	}
	if n := agent.Cancels(); n != 1 {
		t.Fatalf("%d session/cancel sent, want 1", n)
	}
	if h.e.intr.take() {
		t.Fatal("an interrupt was taken with no turn running")
	}
}

// spinUntil yields until cond holds; it decides nothing by time, and a
// condition that never holds is go test's timeout's to name.
func spinUntil(cond func() bool) {
	for !cond() {
		runtime.Gosched()
		time.Sleep(50 * time.Microsecond)
	}
}

// Until P11b gives a turn that only waits on its minions a prompt of its own
// (R143), the line CLI shows it as running and reads no input; Ctrl+C
// cancels it, which ends the minions, and no steer or follow-up is sent
// (0076-MADR R404). The agent here holds a turn open until session/cancel, as
// a turn waiting on a background minion is held, and sends nothing but its
// updates.
func TestLineWaitingTurnInterim_0076(t *testing.T) {
	agent := &acptest.ScriptAgent{Turns: []acptest.Turn{{WaitCancel: true}, {Updates: []string{chunk("after")}}}}
	h := newLineHarness(t, agent)
	h.start(Prompt{})
	h.press("start a minion\r")
	spinUntil(func() bool { return len(agent.Prompts()) == 1 })
	if !h.e.intr.take() {
		t.Fatal("[R404] the waiting turn did not take the interrupt: it is not shown as running")
	}
	spinUntil(func() bool { return agent.Cancels() == 1 })
	spinUntil(func() bool { return strings.Contains(h.stderr.String(), "cancelled") })
	h.press("again\r")
	spinUntil(func() bool { return strings.Contains(h.stdout.String(), "after") })
	h.press("\x04")
	if err := <-h.done; err != nil {
		t.Fatal(err)
	}
	if n := agent.Cancels(); n != 1 {
		t.Errorf("[R404] %d session/cancel sent by the interrupt, want 1", n)
	}
	for _, m := range agent.Methods() {
		if strings.HasPrefix(m, "_gobble/") {
			t.Errorf("[R404] the CLI sent %s while its turn waited, want no steer or follow-up", m)
		}
	}
}

// A turn refused for want of a credential names the variables, and the
// session goes on.
func TestLineSessionNoCredential(t *testing.T) {
	agent := &acptest.ScriptAgent{Turns: []acptest.Turn{{ErrCode: -32000, ErrMessage: "Authentication required"}}}
	h := newLineHarness(t, agent)
	h.start(Prompt{})
	h.press("hi\r")
	waitUntil(t, func() bool { return strings.Contains(h.stderr.String(), "Error: no model credential: set one of ") })
	h.press("\x04")
	if err := h.wait(); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(h.stderr.String(), "-32000") {
		t.Fatalf("the raw JSON-RPC error reached the user: %q", h.stderr.String())
	}
}

// A turn's error is printed and the session goes on.
func TestLineSessionTurnError(t *testing.T) {
	agent := &acptest.ScriptAgent{Turns: []acptest.Turn{{ErrCode: -32603, ErrMessage: "provider down"}, {Updates: []string{chunk("fine")}}}}
	h := newLineHarness(t, agent)
	h.start(Prompt{})
	h.press("one\r")
	waitUntil(t, func() bool { return strings.Contains(h.stderr.String(), "provider down") })
	h.press("two\r")
	waitUntil(t, func() bool { return strings.Contains(h.stdout.String(), "fine") })
	h.press("\x04")
	if err := h.wait(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(h.stderr.String(), "Error: session/prompt:") {
		t.Fatalf("stderr %q", h.stderr.String())
	}
}

// The line session draws the repository's name and branch above each new
// prompt, at start and after a turn; outside a repository, the directory's
// name alone (0024-MADR D8).
func TestPromptHeader(t *testing.T) {
	root := t.TempDir()
	proj := filepath.Join(root, "proj")
	writeFile(t, filepath.Join(proj, ".git", "HEAD"), "ref: refs/heads/main\n")
	sub := filepath.Join(proj, "sub")
	if err := os.MkdirAll(sub, 0o750); err != nil {
		t.Fatal(err)
	}
	plain := filepath.Join(root, "plainname")
	if err := os.MkdirAll(plain, 0o750); err != nil {
		t.Fatal(err)
	}
	for cwd, want := range map[string]string{sub: "proj (main)", plain: "plainname"} {
		h := newLineHarness(t, &acptest.ScriptAgent{Turns: []acptest.Turn{{Updates: []string{chunk("fine")}}}})
		h.cwd = cwd
		h.start(Prompt{})
		h.press("hi\r")
		// Checked on the screen (0027-PLAN P4, deviation 3): the header's
		// row, each directly above a prompt's.
		above := func() int {
			lines, n := screenOf(h.stdout.String(), 80).Lines(), 0
			for i := 0; i+1 < len(lines); i++ {
				if lines[i] == want && strings.HasPrefix(lines[i+1], ">") {
					n++
				}
			}
			return n
		}
		waitUntil(t, func() bool { return above() == 2 })
		h.press("\x04")
		if err := h.wait(); err != nil {
			t.Fatal(err)
		}
	}
}

// The line session gives the editor the terminal's width: a long prompt on
// a 100-column terminal breaks at column 100, not 80 (0024-MADR D9).
func TestPromptWidth(t *testing.T) {
	h := newLineHarness(t, &acptest.ScriptAgent{Turns: []acptest.Turn{{Updates: []string{chunk("fine")}}}})
	h.e.out.caps.Out.Width = 100
	h.start(Prompt{})
	h.press(strings.Repeat("b", 150) + "\r")
	waitUntil(t, func() bool { return strings.Contains(h.stdout.String(), "fine") })
	h.press("\x04")
	if err := h.wait(); err != nil {
		t.Fatal(err)
	}
	// Checked on the screen (0027-PLAN P4, deviation 3).
	lines := screenOf(h.stdout.String(), 100).Lines()
	i := slices.IndexFunc(lines, func(l string) bool { return strings.HasPrefix(l, "> b") })
	if i < 0 || i+1 == len(lines) || lines[i] != "> "+strings.Repeat("b", 98) || lines[i+1] != "  "+strings.Repeat("b", 52) {
		t.Fatalf("want a first row of 100 columns, the rest below it: screen %q", lines)
	}
}

// screenOf is what out shows on a terminal width columns wide: what the
// editor draws in raw mode, and the rest, written with \n alone, as output
// processing shows it.
func screenOf(out string, width int) *termtest.Screen {
	s := termtest.New(width, 400)
	s.Cooked = true
	_, _ = s.Write([]byte(out))
	return s
}
