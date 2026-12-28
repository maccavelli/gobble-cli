package mcptest

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/maccavelli/gobble-cli/internal/testwait"
)

// heldExit runs a held server (0095-MADR R31) whose hold file never comes,
// with the given bounds, and returns its exit code. A server that waits
// forever fails the test at the hang guard, not at go test's own timeout.
func heldExit(t *testing.T, life time.Duration, parentGone func() bool) int {
	t.Helper()
	t.Setenv(EnvHold, filepath.Join(t.TempDir(), "never"))
	t.Setenv(EnvFail, "")
	t.Setenv(EnvMarker, "")
	t.Setenv(EnvStarts, "")
	done := make(chan int, 1)
	go func() { done <- serveHeld(life, parentGone) }()
	return testwait.For(t, "the held server to give up", done)
}

// TestHeldServerGivesUpWhenItsParentDies: a test that crashes or times out
// before it releases the hold leaves no hold file, and the child must end,
// non-zero and without serving, once its parent is gone, however long its
// life bound still has to run.
func TestHeldServerGivesUpWhenItsParentDies(t *testing.T) {
	if got := heldExit(t, time.Hour, func() bool { return true }); got != holdGaveUp {
		t.Fatalf("exit code %d, want %d (gave up, did not serve)", got, holdGaveUp)
	}
}

// TestHeldServerGivesUpAfterItsLife: with the parent alive and no hold file,
// the child ends, non-zero and without serving, once childLife has passed.
// The life here is zero, so it has passed on the first check; no clock
// decides the outcome.
func TestHeldServerGivesUpAfterItsLife(t *testing.T) {
	if got := heldExit(t, 0, func() bool { return false }); got != holdGaveUp {
		t.Fatalf("exit code %d, want %d (gave up, did not serve)", got, holdGaveUp)
	}
}

// TestHoldFileReleasesTheServer: once the hold file exists, the wait returns
// true and the server goes on to serve, whatever its bounds say.
func TestHoldFileReleasesTheServer(t *testing.T) {
	path := filepath.Join(t.TempDir(), "hold")
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if why := awaitFile(path, time.Hour, func() bool { return false }); why != "" {
		t.Fatalf("awaitFile gave up (%s) with the hold file present", why)
	}
	if why := awaitFile(path, 0, func() bool { return true }); why != "" {
		t.Fatalf("awaitFile gave up (%s) with the hold file present and its bounds passed", why)
	}
}

// TestParentWatchSeesALiveParent: the process that runs this test was
// started by go test, which is alive, so the watch does not report it gone.
func TestParentWatchSeesALiveParent(t *testing.T) {
	gone, release := parentWatch()
	if gone() {
		t.Error("parentWatch reported the live parent gone")
	}
	if err := release(); err != nil {
		t.Errorf("releasing the parent watch: %v", err)
	}
}
