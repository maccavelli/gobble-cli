//go:build unix

package logging

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// K6b: a log file gobble cannot open: the error the "no log file" warning
// shows carries D1's text, the path and the doctor command (0092-MADR K6b).
func TestStateFileErrorsCarryFix(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("running as root: a mode does not refuse root, so no access-denied error can be made")
	}
	path := filepath.Join(t.TempDir(), "logs", "gobble.log")
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatalf("FAIL setup: %v", err)
	}
	if err := os.WriteFile(path, nil, 0); err != nil {
		t.Fatalf("FAIL setup: %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(path, 0o600) })
	_, err := newRolling(path, nil, maxSize, time.Now, os.Rename)
	want := "cannot write " + path + `: access denied; run "gobble doctor permissions --fix"`
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("FAIL log: newRolling = %v, want %q in it", err, want)
	}
}
