//go:build !windows

package mcpclient

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// K5b: an unreadable mcp.json is one error that names the file once: D1's
// text already starts with `cannot read <path>:`, so Load adds no path of
// its own (0092-MADR K5b, D1; 0092-PLAN P3, pass 2).
func TestLoadUnreadableNamesPathOnce(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root reads a mode-000 file")
	}
	path := filepath.Join(t.TempDir(), "mcp.json")
	if err := os.WriteFile(path, []byte("{}\n"), 0o600); err != nil {
		t.Fatalf("FAIL setup: %v", err)
	}
	if err := os.Chmod(path, 0); err != nil {
		t.Fatalf("FAIL setup: %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(path, 0o600) }) //nolint:errcheck // best effort, in a temporary directory

	errs := Load(path).Errors
	if len(errs) != 1 {
		t.Fatalf("FAIL count: %d errors, want 1: %q", len(errs), errs)
	}
	if n := strings.Count(errs[0], path); n != 1 {
		t.Errorf("FAIL once: the path appears %d times in %q, want 1", n, errs[0])
	}
	if want := "cannot read " + path + ": access denied"; !strings.HasPrefix(errs[0], want) {
		t.Errorf("FAIL text: %q does not start with D1's %q", errs[0], want)
	}
}
