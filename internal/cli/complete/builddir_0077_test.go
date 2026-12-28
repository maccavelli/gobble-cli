package complete

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/maccavelli/gobble-cli/internal/testwait"
)

// TestMain's removal of the build directory: nothing to remove keeps the
// run's code; a failure is reported and fails a passing run; an error the
// predicate calls retryable is tried again (0077-MADR L2, L3, L3b).
func TestRemoveBuildDir_0077(t *testing.T) {
	t.Run("none", func(t *testing.T) {
		var warn bytes.Buffer
		remove := func(string) error { t.Fatal("remove called with no directory"); return nil }
		for _, code := range []int{0, 1} {
			if got := removeBuildDir(code, "", remove, func(error) bool { return false }, time.Second, &warn); got != code {
				t.Errorf("code %d: got %d, want it unchanged", code, got)
			}
		}
	})
	t.Run("remove_fails", func(t *testing.T) {
		boom := errors.New("boom")
		for _, c := range []struct{ code, want int }{{0, 1}, {1, 1}, {2, 2}} {
			var warn bytes.Buffer
			got := removeBuildDir(c.code, "dir", func(string) error { return boom }, func(error) bool { return false }, time.Second, &warn)
			if got != c.want || !strings.Contains(warn.String(), "boom") {
				t.Errorf("code %d: got %d, warned %q; want %d and the error written", c.code, got, warn.String(), c.want)
			}
		}
	})
	t.Run("retries", func(t *testing.T) {
		held := errors.New("held by another process")
		calls := 0
		remove := func(string) error {
			calls++
			if calls <= 2 {
				return held
			}
			return nil
		}
		var warn bytes.Buffer
		got := removeBuildDir(0, "dir", remove, func(err error) bool { return errors.Is(err, held) }, time.Second, &warn)
		if got != 0 || calls != 3 || warn.Len() != 0 {
			t.Errorf("got %d after %d calls, warned %q; want 0 after 3, nothing written", got, calls, warn.String())
		}
	})
	t.Run("retry_bound", func(t *testing.T) {
		// An error that stays retryable is retried only until the window
		// ends; a removal with no bound would retry for ever, so it runs
		// in its own goroutine and the hang guard names the wait instead
		// of the test hanging (0095-MADR R5, T9).
		held := errors.New("held by another process")
		var warn bytes.Buffer
		done := make(chan int, 1)
		go func() {
			done <- removeBuildDir(0, "dir", func(string) error { return held }, func(error) bool { return true }, 20*time.Millisecond, &warn)
		}()
		if got := testwait.For(t, "removeBuildDir to stop retrying at its 20 ms window", done); got != 1 || !strings.Contains(warn.String(), "held by another process") {
			t.Errorf("got %d, warned %q; want 1 and the error written", got, warn.String())
		}
	})
}

// The sweep before a run: a build directory of this package older than a
// day goes; a younger one, a file, the other package's and another name
// stay; a removal that fails is written and the sweep goes on (0077-MADR
// L7 to L7d).
func TestSweepOldBuildDirs_0077(t *testing.T) {
	now := time.Now()
	old := now.Add(-buildDirMaxAge - time.Hour)
	mk := func(t *testing.T, root, name string, dir bool, at time.Time) string {
		t.Helper()
		p := filepath.Join(root, name)
		var err error
		if dir {
			err = os.Mkdir(p, 0o700)
		} else {
			err = os.WriteFile(p, nil, 0o600)
		}
		if err == nil {
			err = os.Chtimes(p, at, at)
		}
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	exists := func(p string) bool { _, err := os.Lstat(p); return err == nil }

	t.Run("old_removed_fresh_kept", func(t *testing.T) {
		root := t.TempDir()
		stale := mk(t, root, buildDirPrefix+"123", true, old)
		fresh := mk(t, root, buildDirPrefix+"456", true, now.Add(-time.Hour))
		var warn bytes.Buffer
		sweepOldBuildDirs(root, now, os.RemoveAll, &warn)
		if exists(stale) || !exists(fresh) || warn.Len() != 0 {
			t.Errorf("old left %v, fresh left %v, warned %q; want only the fresh one, nothing written", exists(stale), exists(fresh), warn.String())
		}
	})
	t.Run("others_kept", func(t *testing.T) {
		root := t.TempDir()
		kept := []string{
			mk(t, root, buildDirPrefix+"789", false, old),         // a file
			mk(t, root, "gobble-acp-test-123", true, old),         // the other package's
			mk(t, root, "gobble-other-123", true, old),            // another gobble name
			mk(t, root, "gobble-123", true, old),                  // gobble's prefix alone
			mk(t, root, buildDirPrefix+"12x", true, old),          // not os.MkdirTemp's digits
			mk(t, root, "magictools-config-tests-123", true, old), // another repository's
		}
		sweepOldBuildDirs(root, now, os.RemoveAll, &bytes.Buffer{})
		for _, p := range kept {
			if !exists(p) {
				t.Errorf("%s was removed; want it kept", filepath.Base(p))
			}
		}
	})
	t.Run("remove_fails", func(t *testing.T) {
		root := t.TempDir()
		a := mk(t, root, buildDirPrefix+"1", true, old)
		b := mk(t, root, buildDirPrefix+"2", true, old)
		var tried []string
		var warn bytes.Buffer
		sweepOldBuildDirs(root, now, func(p string) error { tried = append(tried, p); return errors.New("denied") }, &warn)
		if len(tried) != 2 || tried[0] != a || tried[1] != b || strings.Count(warn.String(), "denied") != 2 {
			t.Errorf("tried %q, warned %q; want both tried and both failures written", tried, warn.String())
		}
	})
}
