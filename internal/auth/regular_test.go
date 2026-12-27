package auth

import (
	"errors"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/maccavelli/gobble-cli/internal/fsx"
	"github.com/maccavelli/gobble-cli/internal/testwait"
)

// auth.json as a FIFO is refused at once, naming the file; a missing one is
// empty, as before (0037-MADR D10).
func TestLoadRefusesFIFO(t *testing.T) {
	dir := t.TempDir()
	if f, err := Load(filepath.Join(dir, "missing.json")); err != nil || len(f.members) != 0 {
		t.Errorf("Load of a missing file = %v, %v; want empty, nil", f, err)
	}
	if runtime.GOOS == "windows" {
		t.Skip("Windows has no FIFOs")
	}
	path := filepath.Join(dir, "auth.json")
	if out, err := exec.CommandContext(t.Context(), "mkfifo", path).CombinedOutput(); err != nil { //nolint:gosec // G204: a test's temporary path
		t.Skipf("cannot make a FIFO here: %v %s", err, out)
	}
	done := make(chan error, 1)
	go func() {
		_, err := Load(path)
		done <- err
	}()
	// The hang guard waits until the test's own deadline: a Load that opened
	// the FIFO blocking would never return (0095-MADR T9, R5).
	err := testwait.For(t, "Load of a FIFO to refuse it", done)
	// D1's text names the path, and a FIFO is not a permission cause, so
	// no command (0092-MADR D1, X7; 0092-PLAN P2 step 7).
	if !errors.Is(err, fsx.ErrNotRegular) || !strings.HasPrefix(err.Error(), "cannot read "+path+": ") ||
		strings.Contains(err.Error(), "gobble doctor") {
		t.Errorf("Load of a FIFO = %v, want fsx.ErrNotRegular naming %s, with no command", err, path)
	}
}
