//go:build linux || darwin

package cli

import (
	"bytes"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/maccavelli/gobble-cli/internal/testwait"
	"github.com/maccavelli/gobble-cli/llm/llmtest"
)

func init() { interactiveEndCase = runEndInteractiveCommand }

// M28's interactive case, command-level: the interactive CLI itself, Main on
// a pseudo-terminal in this process, with the real trigger: a prompt's model
// call starts a refresh whose fetch blocks; Ctrl+D at the next prompt ends
// the run, which exits at once, not waiting for its refresh, and the
// refresh is recorded canceled (0072-MADR D20, M28, M84; the PLAN's Phase 2
// pass 2, R4). Windows' twin is the conpty test's, on the Windows laptop.
// modelDataExitWait is an hour, so an exit that waited for the refresh
// would hang, and the hang guard names the wait (0095-MADR R23, T2).
func runEndInteractiveCommand(t *testing.T) {
	newDataRun(t)
	realTrigger(t)
	withModel(t, llmtest.NewScript(llmtest.Text("done")))
	t.Setenv("OPENAI_API_KEY", "sk-test-only") // a credential: no first-run sign-in offer
	old := modelDataExitWait
	modelDataExitWait = time.Hour
	t.Cleanup(func() { modelDataExitWait = old })
	started := fetchBlocks(t)
	master, slave, err := openDataPty()
	if err != nil {
		t.Skipf("no pseudo-terminal here: %v", err)
	}
	t.Cleanup(func() {
		_ = master.Close() //nolint:errcheck // test cleanup
		_ = slave.Close()  //nolint:errcheck // test cleanup
	})
	screen := &ptyScreen{}
	go screen.drain(master)
	t.Cleanup(func() {
		if t.Failed() {
			t.Logf("the screen:\n%s", screen.text())
		}
	})
	exited, code := make(chan struct{}, 1), make(chan int, 1)
	go func() {
		c := Main(t.Context(), []string{"--approve", "--cwd", t.TempDir()}, slave, slave, slave)
		exited <- struct{}{}
		code <- c
	}()
	screen.waitForCount(t, "the first prompt", "> ", 1)
	if _, err := master.WriteString("hello\r"); err != nil {
		t.Fatal(err)
	}
	waitClosed(t, started, "the model call's refresh")
	// The next prompt is the "> " drawn after the reply: the line session
	// drops what was typed during the turn before it draws the prompt, and
	// the echo of "hello" redraws a "> " before the reply, so a count of
	// prompts can be met while the turn still runs and Ctrl+D is dropped
	// (0095-MADR R1, T4).
	screen.waitAfter(t, "the next prompt, after the reply", "done", "> ")
	if _, err := master.WriteString("\x04"); err != nil { // Ctrl+D at an empty prompt ends the session
		t.Fatal(err)
	}
	testwait.For(t, "the interactive CLI's exit after Ctrl+D, not waiting for its refresh", exited)
	if c := <-code; c != ExitOK {
		t.Errorf("exit %d after Ctrl+D; want 0", c)
	}
	dirs, _, err := systemDirs()
	if err != nil {
		t.Fatal(err)
	}
	_, attemptPath := modelDataPaths(dirs)
	waitRecorded(t, attemptPath)
}

// ptyScreen keeps what the terminal shows, read from its master.
type ptyScreen struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (s *ptyScreen) drain(master *os.File) {
	b := make([]byte, 4096)
	for {
		n, err := master.Read(b)
		s.mu.Lock()
		s.buf.Write(b[:n])
		s.mu.Unlock()
		if err != nil {
			return
		}
	}
}

func (s *ptyScreen) text() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.buf.String()
}

// waitForCount waits until the screen holds want n times, through the hang
// guard, which names what (0095-MADR R6, T9).
func (s *ptyScreen) waitForCount(t *testing.T, what, want string, n int) {
	t.Helper()
	testwait.Until(t, what, func() bool { return strings.Count(s.text(), want) >= n })
}

// waitAfter waits until the screen holds want after the first after, through
// the hang guard, which names what (0095-MADR R6, T9).
func (s *ptyScreen) waitAfter(t *testing.T, what, after, want string) {
	t.Helper()
	testwait.Until(t, what, func() bool {
		text := s.text()
		i := strings.Index(text, after)
		return i >= 0 && strings.Contains(text[i+len(after):], want)
	})
}
