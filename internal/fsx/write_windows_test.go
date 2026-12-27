package fsx

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"testing/synctest"
	"time"

	"golang.org/x/sys/windows"

	"github.com/maccavelli/gobble-cli/internal/testwait"
)

// A replace refused for the whole window, by a reader holding the target
// with os.Open, gives up after the window with the refusal, and leaves the
// temporary file to its caller (0067-MADR X2, D4; 0067-PLAN deviation 1).
func TestReplaceFileGivesUp(t *testing.T) {
	dir := t.TempDir()
	name, tmp := filepath.Join(dir, "auth.json"), filepath.Join(dir, ".auth.json.tmp")
	for _, p := range []string{name, tmp} {
		if err := os.WriteFile(p, []byte(filepath.Base(p)), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	old := renameWindow
	renameWindow = 50 * time.Millisecond
	t.Cleanup(func() { renameWindow = old })
	reader, err := os.Open(name) //nolint:gosec // G304: the test's temp file
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close() //nolint:errcheck // read-only
	// In a synctest bubble (0095-MADR R4, T1): the retry pauses are virtual
	// (1, 2, 4, 8, 16 and 32 ms), the refused renames return at once, and the
	// loop gives up at the first attempt past the 50 ms window, at exactly
	// 63 ms. A replace that gave up early or skipped its pauses would miss
	// that exact wait, and load cannot supply the elapsed time. The guard is
	// made before the bubble (R41 (6)).
	g := testwait.New(t)
	synctest.Test(t, func(t *testing.T) {
		// Closing the reader when the bubble's test ends lets go a
		// ReplaceFile the hang guard gave up on (a window that bounded
		// nothing): its next rename succeeds, so it cannot keep the bubble
		// alive.
		t.Cleanup(func() { reader.Close() }) //nolint:errcheck,gosec // read-only
		start := time.Now()
		done := make(chan error, 1)
		go func() { done <- ReplaceFile(tmp, name) }()
		err := g.For(t, "ReplaceFile to give up", done)
		elapsed := time.Since(start)
		if !errors.Is(err, windows.ERROR_ACCESS_DENIED) {
			t.Fatalf("ReplaceFile under a reader = %v; want Access is denied", err)
		}
		if elapsed != 63*time.Millisecond {
			t.Errorf("ReplaceFile gave up after %v of virtual time; want exactly 63ms, the first attempt past the %v window", elapsed, renameWindow)
		}
		if _, err := os.Stat(tmp); err != nil {
			t.Errorf("the temporary file: %v; want it left for the caller", err)
		}
	})
}
