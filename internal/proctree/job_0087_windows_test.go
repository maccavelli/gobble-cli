package proctree

import (
	"bufio"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

// jobHelper selects what the test binary does when it is run as one of
// R4's helpers: "parent" waits for a line on stdin, then starts a
// "grandchild" sharing its stdout and says "ready"; "holder" starts a
// "grandchild" as a tree of its own, in its own job, and says "ready";
// "grandchild" sleeps. A grandchild holds the stdout pipe it inherited.
const jobHelper = "GOBBLE_PROCTREE_0087_JOB"

// helperLife is how long a helper sleeps: past any test's timeout, so that
// only the job can end it before the test fails.
const helperLife = 10 * time.Minute

func init() {
	switch os.Getenv(jobHelper) {
	case "parent":
		_, _ = bufio.NewReader(os.Stdin).ReadString('\n')
		gc := grandchild()
		if gc.Start() != nil {
			os.Exit(2)
		}
		os.Stdout.WriteString("ready\n")
		_ = gc.Wait()
		os.Exit(0)
	case "holder":
		gc := grandchild()
		Prepare(gc)
		if gc.Start() != nil {
			os.Exit(2)
		}
		if _, err := Attach(gc.Process); err != nil {
			os.Exit(3)
		}
		os.Stdout.WriteString("ready\n")
		time.Sleep(helperLife)
		os.Exit(0)
	case "grandchild":
		os.Stdout.WriteString("gc " + strconv.Itoa(os.Getpid()) + "\n")
		time.Sleep(helperLife)
		os.Exit(0)
	}
}

// grandchildOf reads the helper's lines until both its "ready" and its
// grandchild's "gc <pid>" have come, and returns the grandchild's pid.
func grandchildOf(t *testing.T, br *bufio.Reader) int {
	t.Helper()
	pid, ready := 0, false
	for pid == 0 || !ready {
		line, err := br.ReadString('\n')
		if err != nil {
			t.Fatalf("[R4] the helper's output ended: %q, %v", line, err)
		}
		if rest, ok := strings.CutPrefix(strings.TrimSpace(line), "gc "); ok {
			pid, _ = strconv.Atoi(rest)
		}
		ready = ready || line == "ready\n"
	}
	return pid
}

// running reports whether pid is a running process.
func running(pid int) bool {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid))
	if err != nil {
		return false
	}
	defer windows.CloseHandle(h)
	var code uint32
	return windows.GetExitCodeProcess(h, &code) == nil && code == 259 // STILL_ACTIVE
}

func grandchild() *exec.Cmd {
	gc := exec.Command(os.Args[0]) //nolint:noctx // the grandchild outlives any context, which is the point
	gc.Env = append(os.Environ(), jobHelper+"=grandchild")
	gc.Stdout = os.Stdout
	return gc
}

// startHelper starts the test binary as helper mode with its stdout a pipe
// whose reading end the test keeps: it reads end of file once every
// process holding the writing end has ended.
func startHelper(t *testing.T, mode string) (*exec.Cmd, *os.File) {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(os.Args[0]) //nolint:noctx // stopped by the test itself
	cmd.Env = append(os.Environ(), jobHelper+"="+mode)
	cmd.Stdout = w
	// Not the package's directory: a helper that outlives a failed test must
	// not hold it open.
	cmd.Dir = os.TempDir()
	return cmd, r
}

// A stop terminates the job, which ends a grandchild the leader started
// after it joined: the grandchild's held pipe reads end of file (0087-MADR
// R4).
func TestJobEndsGrandchild_0087(t *testing.T) {
	cmd, r := startHelper(t, "parent")
	in, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	Prepare(cmd)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	_ = cmd.Stdout.(*os.File).Close()
	tr, err := Watch(cmd)
	if err != nil {
		t.Fatal(err)
	}
	defer tr.Release()
	if _, err := io.WriteString(in, "go\n"); err != nil {
		t.Fatal(err)
	}
	br := bufio.NewReader(r)
	if gc := grandchildOf(t, br); !running(gc) {
		t.Fatalf("[R4] the grandchild %d is not running before the stop", gc)
	}
	tr.End(KillGrace)
	if _, err := io.Copy(io.Discard, br); err != nil {
		t.Fatalf("[R4] reading to end of file: %v", err)
	}
}

// gobble's death closes its job handle, and the kill-on-close job ends the
// tree: a helper holding a job is killed hard, and its grandchild's held
// pipe reads end of file (0087-MADR R4).
func TestJobDiesWithGobble_0087(t *testing.T) {
	cmd, r := startHelper(t, "holder")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	_ = cmd.Stdout.(*os.File).Close()
	br := bufio.NewReader(r)
	if gc := grandchildOf(t, br); !running(gc) {
		t.Fatalf("[R4] the grandchild %d is not running before the helper's death", gc)
	}
	if err := cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	_ = cmd.Wait()
	if _, err := io.Copy(io.Discard, br); err != nil {
		t.Fatalf("[R4] reading to end of file: %v", err)
	}
}
