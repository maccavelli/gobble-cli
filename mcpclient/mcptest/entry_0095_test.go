package mcptest

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/maccavelli/gobble-cli/internal/testwait"
)

// envMiddle set to "1" makes this test binary the middle parent of
// TestHeldServerGivesUpWhenItsParentExits: it starts the held server through
// the real entry point, waits for its marker, then exits.
const envMiddle = "GOBBLE_MCPTEST_MIDDLE"

func TestMain(m *testing.M) {
	if os.Getenv(envMiddle) == "1" {
		os.Exit(middleParent())
	}
	ServeStdioIfAsked()
	os.Exit(m.Run())
}

// middleParent starts this binary as the stdio fixture, through
// ServeStdioIfAsked, with its stderr on this process's stderr, and returns
// once the fixture's marker exists: the fixture writes it after it has taken
// its parent watch, so the watch holds this process. It returns non-zero if
// the fixture exits first.
func middleParent() int {
	exe, err := os.Executable()
	if err != nil {
		fmt.Fprintln(os.Stderr, "mcptest middle parent:", err)
		return 2
	}
	child := exec.Command(exe) //nolint:gosec,noctx // G204: the test binary itself; the child outlives this process, which is the point
	child.Env = append(os.Environ(), envMiddle+"=", EnvServe+"=stdio")
	child.Stderr = os.Stderr
	if err := child.Start(); err != nil {
		fmt.Fprintln(os.Stderr, "mcptest middle parent:", err)
		return 2
	}
	exited := make(chan error, 1)
	go func() { exited <- child.Wait() }()
	marker := os.Getenv(EnvMarker)
	for {
		if _, err := os.Stat(marker); err == nil { //nolint:gosec // G703: the test names the marker file
			return 0
		}
		select {
		case err := <-exited:
			fmt.Fprintln(os.Stderr, "mcptest middle parent: the held server exited before its marker:", err)
			return 3
		default:
		}
		time.Sleep(holdPoll)
	}
}

// TestHeldServerGivesUpWhenItsParentExits runs the held server (0095-MADR
// R31) through the real entry point, ServeStdioIfAsked, under a middle
// parent that exits once the server has taken its parent watch. The hold
// file never comes, so the server must give up, naming its parent's death,
// and end, which closes the stderr pipe the test reads to its end. A server
// that waits on fails at the hang guard; one whose watch does not see the
// death gives up only when childLife passes, naming that instead.
func TestHeldServerGivesUpWhenItsParentExits(t *testing.T) {
	dir := t.TempDir()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = r.Close() })
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	mid := exec.Command(exe) //nolint:gosec,noctx // G204: the test binary itself, as the middle parent
	mid.Env = append(os.Environ(),
		envMiddle+"=1",
		EnvServe+"=",
		EnvHold+"="+filepath.Join(dir, "never"),
		EnvMarker+"="+filepath.Join(dir, "marker"),
		EnvFail+"=",
		EnvStarts+"=",
		EnvStubborn+"=",
		EnvOrphan+"=",
	)
	mid.Stderr = w
	startErr := mid.Start()
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if startErr != nil {
		t.Fatal(startErr)
	}
	exited := make(chan error, 1)
	go func() { exited <- mid.Wait() }()
	waited := false
	t.Cleanup(func() {
		if waited {
			return
		}
		if err := mid.Process.Kill(); err != nil && !errors.Is(err, os.ErrProcessDone) {
			t.Errorf("stopping the middle parent: %v", err)
		}
	})
	err = testwait.For(t, "the middle parent to exit once the held server took its parent watch", exited)
	waited = true
	if err != nil {
		t.Fatalf("the middle parent: %v", err)
	}
	out := make(chan string, 1)
	go func() {
		b, err := io.ReadAll(r)
		if err != nil {
			b = fmt.Appendf(b, "\n(reading the pipe: %v)", err)
		}
		out <- string(b)
	}()
	got := testwait.For(t, "the held server's stderr to end", out)
	if want := gaveUpLine(gaveUpParent); !strings.Contains(got, want) {
		t.Fatalf("the held server's stderr was %q, want the line %q", got, want)
	}
}
