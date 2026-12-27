package editor

import (
	"context"
	"fmt"
	"io"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/maccavelli/go-tui-lib/v2/inline"
	"github.com/maccavelli/go-tui-lib/v2/inline/inlinetest"
	"github.com/maccavelli/go-tui-lib/v2/transcript"
	"github.com/maccavelli/gobble-cli/internal/testwait"
)

// lockedScreen is a screen the editor's goroutine draws on while the test
// reads it.
type lockedScreen struct {
	mu sync.Mutex
	s  *inlinetest.Screen
}

func (l *lockedScreen) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.s.Write(p)
}

func (l *lockedScreen) look() (lines []string, row, col int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return trimmedLines(l.s), l.s.Row, l.s.Col
}

func (l *lockedScreen) resize(columns int, how inline.Reflow) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.s.Resize(columns, how)
}

// keyFeed is stdin fed by the test, and by the screen's replies to cursor
// queries, as a terminal's are.
type keyFeed struct{ ch chan string }

func (k *keyFeed) Read(p []byte) (int, error) {
	s, ok := <-k.ch
	if !ok {
		return 0, io.EOF
	}
	return copy(p, s), nil
}

// resizeText is long enough for four rows at 80 columns, its last row
// longer than 43 columns, so the cursor's column after a narrowing to 43
// tells a cut row from a re-wrapped one.
var resizeText = strings.Repeat("words fill ", 25) + "the last row of the prompt here"

// resizeRun types resizeText on a screen 80 columns wide below a header,
// narrows the screen to 43 columns as how says, sends the resize notice,
// and waits for the screen to show the line laid out at 43: below the
// header when the header can still be on screen (wantTop false), else from
// the screen's first row. It fails the test if that never shows.
//
// It runs inside a synctest bubble with the Guard its test made before it
// (0095-MADR T1, R41 (6) to (8)): the editor's timers run on the bubble's
// clock, and every wait for the screen is the guard's Until, which ends a
// screen that never shows at the hang deadline, with no real time deciding.
func resizeRun(t *testing.T, g *testwait.Guard, how inline.Reflow, answer, wantTop bool, during string) {
	t.Helper()
	ls := &lockedScreen{s: newScreen(80, 20)}
	if _, err := ls.Write([]byte("header\r\n")); err != nil {
		t.Fatal(err)
	}
	keys := &keyFeed{ch: make(chan string, 16)}
	replies := make(chan string, 1)
	if answer {
		ls.s.Answer = func(reply string) { keys.ch <- reply }
		if during != "" { // typed after the query, before the reply
			ls.s.Answer = func(reply string) {
				keys.ch <- during
				replies <- reply // the test sends it once the editor has taken the key
			}
		}
	}
	var width atomic.Int64
	width.Store(80)
	resize := make(chan struct{}, 1)
	ctx, cancel := context.WithCancel(t.Context())
	e := New(inline.NewReader(keys), ls, io.Discard, Options{Width: func() int { return int(width.Load()) },
		Height: func() int { return 20 }, Resize: resize})
	done := make(chan struct{})
	go func() {
		_, _ = e.ReadPrompt(ctx)
		close(done)
	}()
	defer func() {
		cancel()
		<-done
		close(keys.ch) // the input's reader goroutine ends with the bubble
	}()
	keys.ch <- resizeText
	before, brow, bcol := laidOut("> ", resizeText, 80)
	if last := before[len(before)-1]; len(last) < 44 {
		t.Fatalf("the test's text: its last row at 80 is %d columns, want more than 43", len(last))
	}
	var seen string
	defer func() {
		if t.Failed() {
			t.Logf("the last screen looked at: %s", seen)
		}
	}()
	wait := func(what string, want []string, top, row, col int) {
		t.Helper()
		g.Until(t, fmt.Sprintf("%s: %q from row %d, the cursor at (%d, %d)", what, want, top, row, col), func() bool {
			synctest.Wait() // the editor has drawn what it will, and waits
			lines, r, c := ls.look()
			seen = fmt.Sprintf("%q, cursor (%d, %d)", lines, r, c)
			return slices.Equal(lines[top:top+len(want)], want) && slices.Equal(lines[top+len(want):], make([]string, len(lines)-top-len(want))) &&
				r == row && c == col
		})
	}
	wait("the line drawn at 80", before, 1, 1+brow, bcol)
	ls.resize(43, how)
	width.Store(43)
	resize <- struct{}{}
	if during != "" {
		// The editor asked for the cursor and took the key typed meanwhile;
		// only then does the reply come, so the key waits with the report.
		reply := g.For(t, "the editor's cursor query", replies)
		synctest.Wait()
		keys.ch <- reply
	}
	after, arow, acol := laidOut("> ", resizeText+during, 43)
	top := 1
	if wantTop {
		top = 0
	}
	wait("the line laid out at 43 after the resize", after, top, top+arow, acol)
}

// resizeBubble runs f in a synctest bubble with a Guard made before it.
func resizeBubble(t *testing.T, f func(t *testing.T, g *testwait.Guard)) {
	t.Helper()
	g := testwait.New(t)
	synctest.Test(t, func(t *testing.T) { f(t, g) })
}

// A resize redraws the line at the new width at once, with no key, in each
// kind of terminal 0030-PLAN P1 measured: rows re-wrapped and the cursor
// moved down; rows re-wrapped and the cursor kept on its row, the top
// pushed above the screen (drawn from the screen's first row); rows cut
// (0030-MADR D2, as amended).
func TestResizeRedrawsAtOnce(t *testing.T) {
	t.Setenv("XTERM_VERSION", "")
	t.Run("re-wrapped, the cursor down", func(t *testing.T) {
		resizeBubble(t, func(t *testing.T, g *testwait.Guard) { resizeRun(t, g, inline.ReflowDown, true, false, "") })
	})
	t.Run("re-wrapped, the cursor kept", func(t *testing.T) {
		resizeBubble(t, func(t *testing.T, g *testwait.Guard) { resizeRun(t, g, inline.ReflowKeepRow, true, true, "") })
	})
	t.Run("cut, told by the cursor's column", func(t *testing.T) {
		resizeBubble(t, func(t *testing.T, g *testwait.Guard) { resizeRun(t, g, inline.ReflowCut, true, false, "") })
	})
}

// A terminal that does not answer the cursor query is redrawn as one that
// re-wraps, once the wait is over.
func TestResizeWithoutAReply(t *testing.T) {
	t.Setenv("XTERM_VERSION", "")
	resizeBubble(t, func(t *testing.T, g *testwait.Guard) { resizeRun(t, g, inline.ReflowDown, false, false, "") })
}

// Keys typed while the cursor report is awaited wait with it, and are put
// in the line once it is drawn again at the new width; drawn before, they
// would be drawn where the line no longer is.
func TestKeysTypedWhileTheReportIsAwaited(t *testing.T) {
	t.Setenv("XTERM_VERSION", "")
	resizeBubble(t, func(t *testing.T, g *testwait.Guard) { resizeRun(t, g, inline.ReflowDown, true, false, " and more") })
}

// reprintSession runs an editor on a screen 80 columns wide whose earlier
// output is "old output", with a go-tui-lib Transcript as Reprint, holding
// one piece drawn as "history at <width>"; it types hello world and
// returns what the test needs to resize it.
type reprintSession struct {
	ls       *lockedScreen
	keys     *keyFeed
	width    atomic.Int64
	resize   chan struct{}
	reprints atomic.Int64
	written  strings.Builder
	mu       sync.Mutex
}

func (r *reprintSession) Write(p []byte) (int, error) {
	r.mu.Lock()
	r.written.Write(p)
	r.mu.Unlock()
	return r.ls.Write(p)
}

// untilScreen waits, with g's hang guard, for ok to hold of the screen once
// the editor has drawn what it will and waits; a screen that never shows is
// logged with the failure. It runs inside a bubble.
func (r *reprintSession) untilScreen(t *testing.T, g *testwait.Guard, what string, ok func(lines []string, row, col int) bool) {
	t.Helper()
	var seen string
	defer func() {
		if t.Failed() {
			t.Logf("the last screen looked at: %s", seen)
		}
	}()
	g.Until(t, what, func() bool {
		synctest.Wait()
		lines, row, col := r.ls.look()
		seen = fmt.Sprintf("%q, cursor (%d, %d)", lines, row, col)
		return ok(lines, row, col)
	})
}

// startReprint starts the session inside a bubble: its first draw is done
// when synctest.Wait returns, and the cleanup closes the key feed so the
// input's reader goroutine ends with the bubble.
func startReprint(t *testing.T) *reprintSession {
	t.Helper()
	r := &reprintSession{ls: &lockedScreen{s: newScreen(80, 10)}, keys: &keyFeed{ch: make(chan string, 16)},
		resize: make(chan struct{}, 1)}
	r.width.Store(80)
	r.ls.s.Answer = func(reply string) { r.keys.ch <- reply }
	if _, err := r.ls.Write([]byte("old output\r\n")); err != nil {
		t.Fatal(err)
	}
	tr := transcript.NewTranscript()
	tr.Resize(80, time.Now())
	tr.AddDrawn(func(width int) string {
		return "history at " + string(rune('0'+width/10)) + string(rune('0'+width%10)) + "\n"
	})
	ctx, cancel := context.WithCancel(t.Context())
	e := New(inline.NewReader(r.keys), r, io.Discard, Options{Width: func() int { return int(r.width.Load()) }, Resize: r.resize,
		Reprint: countedReprints{tr, &r.reprints}})
	done := make(chan struct{})
	go func() {
		_, _ = e.ReadPrompt(ctx)
		close(done)
	}()
	t.Cleanup(func() {
		cancel()
		<-done
		close(r.keys.ch)
	})
	r.keys.ch <- "hello world"
	return r
}

// countedReprints is a Transcript that counts the reprints it gives.
type countedReprints struct {
	*transcript.Transcript
	n *atomic.Int64
}

func (c countedReprints) HandleTimeout(now time.Time, idle bool) string {
	out := c.Transcript.HandleTimeout(now, idle)
	if out != "" {
		c.n.Add(1)
	}
	return out
}

func (r *reprintSession) narrow(columns int) {
	r.ls.resize(columns, inline.ReflowDown)
	r.width.Store(int64(columns))
	r.resize <- struct{}{}
}

// Once resizes settle, the screen and its scrollback are cleared and the
// conversation written again at the new width, then the line, as one
// synchronized update (0030-MADR D3).
func TestReprintOnSettle(t *testing.T) {
	t.Setenv("XTERM_VERSION", "")
	g := testwait.New(t)
	synctest.Test(t, func(t *testing.T) {
		r := startReprint(t)
		synctest.Wait() // the first draw
		r.narrow(43)
		want := []string{"history at 43", "> hello world"}
		r.untilScreen(t, g, fmt.Sprintf("the screen to show %q, the cursor at (1, 13)", want), func(lines []string, row, col int) bool {
			return slices.Equal(lines[:2], want) && slices.Equal(lines[2:], make([]string, 8)) && row == 1 && col == 13
		})
		r.mu.Lock()
		out := r.written.String()
		r.mu.Unlock()
		before, after, found := strings.Cut(out, "\x1b[3J")
		if !found || strings.LastIndex(before, "\x1b[?2026h") < strings.LastIndex(before, "\x1b[?2026l") ||
			strings.Index(after, "\x1b[?2026l") < strings.Index(after, "> hello world") {
			t.Fatalf("the reprint did not clear the scrollback and draw the line inside one synchronized update: %q", out)
		}
	})
}

// The reprint and the prompt are written as one synchronized update: at
// the end of every frame a terminal presents, each ?2026l, the prompt's
// row is on the screen, so it never disappears for a frame (0035-MADR D14
// step 5b; go-tui-lib v2.9.0's recipe, region.Print).
func TestReprintFramesKeepThePrompt(t *testing.T) {
	t.Setenv("XTERM_VERSION", "")
	g := testwait.New(t)
	synctest.Test(t, func(t *testing.T) {
		r := startReprint(t)
		synctest.Wait() // the first draw
		r.mu.Lock()
		before := r.written.String()
		r.mu.Unlock()
		r.narrow(43)
		r.untilScreen(t, g, "one reprint, the screen showing the history at 43 and the prompt", func(lines []string, _, _ int) bool {
			return r.reprints.Load() == 1 && slices.Equal(lines[:2], []string{"history at 43", "> hello world"})
		})
		r.mu.Lock()
		after := r.written.String()[len(before):]
		r.mu.Unlock()
		s := newScreen(80, 10)
		if _, err := s.Write([]byte("old output\r\n" + before)); err != nil {
			t.Fatal(err)
		}
		s.Resize(43, inline.ReflowDown)
		frames := strings.SplitAfter(after, "\x1b[?2026l")
		if len(frames) < 2 {
			t.Fatalf("no synchronized frame after the resize: %q", after)
		}
		for i, f := range frames[:len(frames)-1] {
			if _, err := s.Write([]byte(f)); err != nil {
				t.Fatal(err)
			}
			if lines := trimmedLines(s); !slices.Contains(lines, "> hello world") {
				t.Fatalf("frame %d of %d ends without the prompt: %q\nframe %q", i+1, len(frames)-1, lines, f)
			}
		}
	})
}

// Resizes made one after another, each before the last settled, reprint
// once (0030-MADR D3).
func TestResizesReprintOnce(t *testing.T) {
	t.Setenv("XTERM_VERSION", "")
	synctest.Test(t, func(t *testing.T) {
		r := startReprint(t)
		synctest.Wait() // the first draw
		// Virtual time: the resizes come 40 ms apart, inside the settle
		// period, and the settle ends well before the last sleep does.
		for _, w := range []int{70, 60, 50} {
			r.narrow(w)
			time.Sleep(40 * time.Millisecond)
		}
		time.Sleep(600 * time.Millisecond)
		synctest.Wait()
		if n := r.reprints.Load(); n != 1 {
			t.Fatalf("%d reprints, want 1", n)
		}
	})
}

// The editor gives the transcript what it leaves on the screen: the
// header, and each line sent, drawn at whatever width it is asked for
// (0030-MADR D4).
func TestShownLines(t *testing.T) {
	var shown []func(int) string
	s := newScreen(80, 6)
	onScreen(t, s, strings.NewReader("alpha beta gamma\r"), Options{
		Header: func() string { return "proj" },
		Shown:  func(_ int, at func(int) string) { shown = append(shown, at) },
	})
	var got []string
	for _, at := range shown {
		got = append(got, at(12))
	}
	want := []string{"proj\n", "> alpha beta\n  gamma\n"}
	if !slices.Equal(got, want) {
		t.Fatalf("shown at 12: %q, want %q", got, want)
	}
}

// A cursor report typed, or arriving late, is no key: nothing of it is put
// in the line.
func TestCursorReportIsNoText(t *testing.T) {
	s := newScreen(40, 4)
	subs := onScreen(t, s, strings.NewReader("ab\x1b[12;40Rcd\r"), Options{})
	if !slices.Equal(subs, []string{"abcd"}) {
		t.Fatalf("sent %q, want [abcd]", subs)
	}
}
