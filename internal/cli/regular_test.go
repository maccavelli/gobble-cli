package cli

import (
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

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

// within runs f on its own goroutine and waits for it to return, through
// the hang guard: a read that blocks on a FIFO fails at the test's
// deadline, named what, with every goroutine's stack (0095-MADR R15, T9).
func within(t *testing.T, what string, f func()) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		defer close(done)
		f()
	}()
	testwait.For(t, what, done)
}

// models.json as a FIFO is refused at once and warned, naming the reason;
// a missing one is none, quietly, as before (0037-MADR D10).
func TestModelsJSONRefusesFIFO(t *testing.T) {
	e, warnings := modelEnv(t)
	dir := t.TempDir()
	if mj := e.readModelsJSON(filepath.Join(dir, "missing.json")); mj != nil || warnings.String() != "" {
		t.Errorf("a missing models.json = %v, warnings %q; want none of either", mj, warnings)
	}
	path := filepath.Join(dir, "models.json")
	fifo(t, path)
	within(t, "the read of a FIFO models.json", func() {
		if mj := e.readModelsJSON(path); mj != nil {
			t.Errorf("a FIFO models.json = %v, want none", mj)
		}
	})
	if !strings.Contains(warnings.String(), "not a regular file") {
		t.Errorf("warnings %q, want one naming \"not a regular file\"", warnings)
	}
}

// config validate reports a FIFO auth.json at once, as a file it could not
// read; with no files it reports nothing (TestConfigValidateExits), as
// before (0037-PLAN deviation 7).
func TestConfigValidateRefusesFIFO(t *testing.T) {
	c := newCfgEnv(t)
	path := filepath.Join(c.home, "auth.json")
	fifo(t, path)
	var r result
	within(t, "config validate over a FIFO auth.json", func() { r = c.run("config", "validate") })
	// D1's text names the path; a FIFO is not a permission cause, so no
	// command (0092-MADR D1, X7; 0092-PLAN P2 step 7).
	c.want(r, ExitFailure, path+": cannot read "+path+": not a regular file", "")
	if strings.Contains(r.stdout+r.stderr, "gobble doctor") {
		t.Errorf("config validate on a FIFO named the doctor command: %q", r.stdout+r.stderr)
	}
}

// Completion's models.json read returns at once on a FIFO, with no models,
// as on a missing file (0037-PLAN deviation 7).
func TestCompletionModelsJSONRefusesFIFO(t *testing.T) {
	home := t.TempDir()
	t.Setenv("GOBBLE_HOME", home)
	if mj := completionModelsJSON(); mj != nil {
		t.Errorf("no models.json = %v, want none", mj)
	}
	fifo(t, filepath.Join(home, "models.json"))
	within(t, "completion's read of a FIFO models.json", func() {
		if mj := completionModelsJSON(); mj != nil {
			t.Errorf("a FIFO models.json = %v, want none", mj)
		}
	})
}
