//go:build unix

package builtin

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// K6b, K6b-r: a command's whole output that cannot be kept in the output
// directory: the model is told D1's text, the path and the doctor command,
// and the run's report is told it once (0092-MADR K6b, K6b-r).
func TestStateFileErrorsCarryFix(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("running as root: a mode does not refuse root, so no access-denied error can be made")
	}
	parent := t.TempDir()
	dir := filepath.Join(parent, "output")
	if err := os.Mkdir(dir, 0o500); err != nil {
		t.Fatalf("FAIL setup: %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
	var reported []error
	out := &spill{dir: dir, report: func(err error) { reported = append(reported, err) }}
	line := []byte(strings.Repeat("x", 99) + "\n")
	for range 2 * maxLines {
		_, _ = out.Write(line) //nolint:errcheck // spill records its own error
	}
	out.close()
	want := "cannot create " + dir + `: access denied; run "gobble doctor permissions --fix"`
	if out.err == nil || !strings.Contains(out.err.Error(), want) {
		t.Errorf("FAIL output: the spill's error %v, want %q in it", out.err, want)
	}
	if len(reported) != 1 || !strings.Contains(reported[0].Error(), want) {
		t.Errorf("FAIL output: reported %v, want the one error %q", reported, want)
	}
	r := outputResult(out, 0, false, "", time.Second, time.Minute)
	if got := string(r.Output); !strings.Contains(got, "the whole output could not be saved: cannot create "+dir+": access denied") {
		t.Errorf("FAIL output: the model is told %s, want D1's text", got)
	}
}
