//go:build unix

package appdirs

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// K4d, K6c: EnsurePrivateDir's refusal of a directory another account owns
// carries D1's text, naming the owner; it is a refusal, never a repair. A
// directory it cannot create is D1's error with the doctor command
// (0092-MADR K4d, K6b, K6c). /usr is root's on every Unix this runs on; no
// role directory is registered, so the fix gives no command for it (SL4).
func TestEnsurePrivateDirForeignOwnerFix(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("running as root: root owns /usr, and a mode does not refuse root")
	}
	err := EnsurePrivateDir("/usr")
	for _, w := range []string{"cannot write /usr: owned by root, not by you", "/usr is outside gobble's folders, so gobble gives no command for it"} {
		if err == nil || !strings.Contains(err.Error(), w) {
			t.Errorf("FAIL foreign-owner: EnsurePrivateDir(/usr) = %v, want %q in it", err, w)
		}
	}
	parent := t.TempDir()
	if err := os.Chmod(parent, 0o500); err != nil {
		t.Fatalf("FAIL setup: %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(parent, 0o700) })
	dir := filepath.Join(parent, "state")
	want := "cannot create " + dir + `: access denied; run "gobble doctor permissions --fix"`
	if err := EnsurePrivateDir(dir); err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("FAIL mkdir: EnsurePrivateDir = %v, want %q in it", err, want)
	}
}
