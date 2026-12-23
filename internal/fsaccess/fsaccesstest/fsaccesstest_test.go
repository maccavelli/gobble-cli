package fsaccesstest_test

import (
	"io/fs"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/maccavelli/gobble-cli/internal/fsaccess"
	"github.com/maccavelli/gobble-cli/internal/fsaccess/fsaccesstest"
)

func explained(t *testing.T) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "file")
	return fsaccess.Explain(p, fsaccess.Read, fs.ErrPermission).Error()
}

// The hook makes every path foreign-owned, and its restore puts back what
// was set before it, nested or not (0092-PLAN P3, pass 2).
func TestSetForeignOwnerRestores(t *testing.T) {
	restoreOuter := fsaccesstest.SetForeignOwner("outer-account")
	if got := explained(t); !strings.Contains(got, "outer-account") {
		t.Errorf("FAIL set: %q does not name the foreign owner outer-account", got)
	}
	restoreInner := fsaccesstest.SetForeignOwner("inner-account")
	if got := explained(t); !strings.Contains(got, "inner-account") {
		t.Errorf("FAIL nested: %q does not name inner-account", got)
	}
	restoreInner()
	if got := explained(t); !strings.Contains(got, "outer-account") {
		t.Errorf("FAIL restore-inner: %q does not name outer-account again", got)
	}
	restoreOuter()
	if got := explained(t); strings.Contains(got, "outer-account") || strings.Contains(got, "inner-account") {
		t.Errorf("FAIL restore-outer: %q still names a foreign owner", got)
	}
}

// Setting, reading and restoring from several goroutines is race-free; the
// race detector is this test's judge, so it is run with -race.
func TestSetForeignOwnerConcurrent(t *testing.T) {
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for range 50 {
				restore := fsaccesstest.SetForeignOwner("racer")
				_ = fsaccess.Explain("x", fsaccess.Read, fs.ErrPermission)
				restore()
			}
		})
	}
	wg.Wait()
}
