//go:build windows

package fsaccess_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/windows"

	"github.com/maccavelli/gobble-cli/internal/appdirs"
	"github.com/maccavelli/gobble-cli/internal/fsaccess"
)

const windowsFixEnd = `run "gobble doctor permissions --fix"`

// K4d, K6c: on Windows, EnsurePrivateDir's refusal of a directory another
// account owns is D1's error naming the owner, with the fix to run from an
// administrator terminal; it is a refusal, never a repair. The directory is
// made by EV1's simulated administrator, so Administrators owns it on every
// host, the CI runner's too (0092-MADR K4d, K6c; 0092-PLAN P3, pass 2).
func TestEnsurePrivateDirForeignOwnerFixWindows(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "state")
	fsaccess.AsElevated(t, func() {
		if err := os.Mkdir(dir, 0o700); err != nil {
			t.Fatalf("FAIL setup: the elevated run's directory: %v", err)
		}
	})
	adminOwned(t, dir)
	fsaccess.AsHarness(t, fsaccess.HarnessToken(t), func() {
		err := appdirs.EnsurePrivateDir(dir)
		if err == nil {
			t.Fatalf("FAIL foreign-owner: EnsurePrivateDir(%s) = nil, want a refusal", dir)
		}
		got := err.Error()
		for _, w := range []string{
			"cannot write " + dir + ": owned by ",
			"Administrators",
			", not by you; " + windowsFixEnd + " from an administrator terminal opened as your own account (Run as administrator)",
		} {
			if !strings.Contains(got, w) {
				t.Errorf("FAIL foreign-owner: EnsurePrivateDir(%s) = %q, want %q in it", dir, got, w)
			}
		}
		if strings.Contains(got, "not owned by current user") {
			t.Errorf("FAIL foreign-owner: %q still has the old text", got)
		}
	})
	// A refusal never repairs: the owner is still Administrators.
	adminOwned(t, dir)
}

// K6b: when the private DACL cannot be written, EnsurePrivateDir returns
// D1's error naming the directory, with the doctor command, as the owner's
// own change of the DACL is refused: the directory is the user's, and an
// OWNER RIGHTS entry grants the owner read alone, which takes away the
// owner's implicit right to change the DACL (0092-MADR K6b; 0092-PLAN P3,
// pass 2).
func TestEnsurePrivateDirDACLFailureFix(t *testing.T) {
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		t.Fatalf("FAIL setup: token user: %v", err)
	}
	sid := user.User.Sid.String()
	dir := filepath.Join(t.TempDir(), "state")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatalf("FAIL setup: %v", err)
	}
	const read = "0x120089"
	if err := fsaccess.SetSecurity(dir, "O:"+sid+"D:P(A;OICI;"+read+";;;OW)(A;OICI;"+read+";;;"+sid+")"); err != nil {
		t.Fatalf("FAIL setup: the directory's read-only DACL: %v", err)
	}
	err = appdirs.EnsurePrivateDir(dir)
	if err == nil {
		t.Fatalf("FAIL dacl: EnsurePrivateDir(%s) = nil, want the DACL write refused", dir)
	}
	want := "cannot write " + dir + ": access denied; " + windowsFixEnd
	if got := err.Error(); got != want {
		t.Errorf("FAIL dacl: EnsurePrivateDir(%s) = %q, want %q", dir, got, want)
	}
}
