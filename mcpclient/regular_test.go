package mcpclient

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/maccavelli/gobble-cli/internal/fsx"
	"github.com/maccavelli/gobble-cli/internal/testwait"
)

// fifo makes a FIFO at p with mkfifo(1), or skips where the platform
// cannot make one (0037-PLAN C10).
func fifo(t *testing.T, p string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("Windows has no FIFOs")
	}
	if out, err := exec.CommandContext(t.Context(), "mkfifo", p).CombinedOutput(); err != nil { //nolint:gosec // G204: a test's temporary path
		t.Skipf("cannot make a FIFO here: %v %s", err, out)
	}
}

// returns runs f and waits until it returns; the hang guard names what when
// f stays blocked (0095-MADR R15).
func returns(t *testing.T, what string, f func()) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		defer close(done)
		f()
	}()
	testwait.For(t, what, done)
}

// Load and an edit refuse a FIFO as mcp.json at once; a missing file is no
// servers, and an edit creates it, as before (0037-MADR D10).
func TestConfigRefusesFIFO(t *testing.T) {
	dir := t.TempDir()
	if c := Load(filepath.Join(dir, "missing.json")); len(c.Servers) != 0 || len(c.Errors) != 0 {
		t.Errorf("Load of a missing file = %+v, want nothing", c)
	}
	created := filepath.Join(dir, "created.json")
	if _, err := Add(created, "a", []byte(`{"command": "x"}`)); err != nil {
		t.Errorf("Add to a missing file = %v", err)
	} else if _, err := os.Stat(created); err != nil {
		t.Errorf("Add to a missing file made none: %v", err)
	}
	path := filepath.Join(dir, "mcp.json")
	fifo(t, path)
	var c Config
	returns(t, "Load of a FIFO", func() { c = Load(path) })
	if len(c.Errors) != 1 || !strings.Contains(c.Errors[0], "not a regular file") {
		t.Errorf("Load of a FIFO: errors %q, want one naming \"not a regular file\"", c.Errors)
	}
	var err error
	returns(t, "an edit of a FIFO", func() { _, err = Add(path, "a", []byte(`{"command": "x"}`)) })
	if !errors.Is(err, fsx.ErrNotRegular) {
		t.Errorf("Add to a FIFO = %v, want fsx.ErrNotRegular", err)
	}
}
