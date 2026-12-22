//go:build windows

package fsaccess

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/windows"

	"github.com/maccavelli/gobble-cli/internal/fsx"
)

func permissionErrno() error { return windows.ERROR_ACCESS_DENIED }
func diskFullErrno() error   { return windows.ERROR_DISK_FULL }
func readOnlyFSErrno() error { return windows.ERROR_WRITE_PROTECT }

// ownerOnly013 is 0.13.0's private DACL for a file (internal/appdirs
// security_windows.go:29, without the inheritance flags a file does not use):
// OWNER RIGHTS and SYSTEM only, so a file Administrators owns is closed to
// the user's normal token (0092-MADR F2, F24).
const ownerOnly013 = "D:P(A;;FA;;;OW)(A;;FA;;;SY)"

// testRealOwnership reads real owners on scratch files: the user's own file;
// a file with the read-only attribute, refused a write; a file Administrators
// owns under 0.13.0's DACL, read by EV1's simulated administrator (the owner
// is named) and by the harness token (the owner cannot be read). Every step
// runs with no privilege enabled (0092-MADR EV1a, TestMain).
func testRealOwnership(t *testing.T) {
	me, err := tokenUser()
	if err != nil {
		t.Fatalf("FAIL setup: the token user: %v", err)
	}
	dir := t.TempDir()

	t.Run("user-owned", func(t *testing.T) {
		p := filepath.Join(dir, "history")
		if err := os.WriteFile(p, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		if f := inspect(p); !f.ownerKnown || !f.ownerIsUser || f.owner == "" || f.readOnly {
			t.Fatalf("FAIL user-owned: the real lookup read %+v, want the user as owner, no read-only attribute", f)
		}
		msg := Explain(p, Read, denied(p)).Error()
		wantIn(t, "user-owned", msg, "cannot read "+p+": access denied", `run "gobble doctor permissions --fix"`)
		wantNotIn(t, "user-owned", msg, "administrator", "owned by")
	})

	t.Run("read-only-attribute", func(t *testing.T) {
		p := filepath.Join(dir, "settings.yaml")
		if err := os.WriteFile(p, []byte("a: 1\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(p, 0o400); err != nil { // sets FILE_ATTRIBUTE_READONLY
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(p, 0o600) })
		_, werr := os.OpenFile(p, os.O_WRONLY, 0)
		if !errors.Is(werr, windows.ERROR_ACCESS_DENIED) {
			t.Fatalf("FAIL read-only-attribute: open for writing: %v, want access denied", werr)
		}
		err := Explain(p, Write, werr)
		if e, ok := errors.AsType[*Error](err); !ok || e.Cause != CauseReadOnly {
			t.Fatalf("FAIL read-only-attribute: Explain: %#v, want CauseReadOnly", err)
		}
		wantIn(t, "read-only-attribute", err.Error(), "the file is read-only", `run "gobble doctor permissions --fix"`)
		wantNotIn(t, "read-only-attribute", err.Error(), "attrib", "administrator")
	})

	t.Run("administrators-owned", func(t *testing.T) {
		p := filepath.Join(dir, "auth.json")
		adminsName := sidName(admins(t))
		// Created by EV1's simulated administrator, with no privilege
		// enabled (0092-MADR EV1, EV1a), then given 0.13.0's file DACL.
		asElevated(t, func() {
			if err := os.WriteFile(p, []byte("{}\n"), 0o600); err != nil {
				t.Fatalf("FAIL administrators-owned: create as the simulated administrator: %v", err)
			}
			t.Cleanup(func() {
				if err := setSecurity(p, "O:"+me.String()+"D:P(A;;FA;;;"+me.String()+")"); err != nil {
					t.Errorf("cleanup: give %s back to the user: %v", p, err)
				}
			})
			if err := setDACL(p, ownerOnly013); err != nil {
				t.Fatalf("FAIL administrators-owned: apply 0.13.0's DACL: %v", err)
			}
			// The elevated side's owner is checked first (0092-MADR EV1).
			if o := ownerOf(t, p); o.String() != adminsSID {
				t.Fatalf("FAIL administrators-owned: the owner is %s, not Administrators (the simulation did not take)", o)
			}
			err := Explain(p, Read, denied(p))
			e, ok := errors.AsType[*Error](err)
			if !ok || e.Cause != CauseOwner || e.Owner != adminsName {
				t.Fatalf("FAIL administrators-owned: Explain: %#v, want CauseOwner %q", err, adminsName)
			}
			wantIn(t, "administrators-owned", err.Error(), "owned by "+adminsName+", not by you",
				`run "gobble doctor permissions --fix" `+adminTerm)
			wantNotIn(t, "administrators-owned", err.Error(), "icacls", "chown")
		})

		asHarness(t, harnessToken(t), func() {
			_, oerr := os.Open(p)
			if !errors.Is(oerr, windows.ERROR_ACCESS_DENIED) {
				t.Errorf("FAIL owner-unreadable: the harness token's open: %v, want access denied", oerr)
				return
			}
			err := Explain(p, Read, oerr)
			if e, ok := errors.AsType[*Error](err); !ok || e.Cause != CauseOwnerUnknown {
				t.Errorf("FAIL owner-unreadable: Explain: %#v, want CauseOwnerUnknown", err)
				return
			}
			wantIn(t, "owner-unreadable", err.Error(), "cannot read "+p+": access denied, and its owner cannot be read",
				"gobble ran as administrator once", `run "gobble doctor permissions --fix" `+adminTerm)
			wantNotIn(t, "owner-unreadable", err.Error(), "icacls", "owned by")
		})
	})
}

// K1g, K6f: a file the user owns, held open by another program without
// delete sharing, cannot be replaced after fsx's retries, and a log held
// open exclusively cannot be appended to; each says another program may be
// holding it and names no command (0092-MADR D1, F18).
func TestReplaceHeldSaysAnotherProgram(t *testing.T) {
	dir := t.TempDir()
	hold := func(t *testing.T, p string, share uint32) {
		t.Helper()
		name, err := windows.UTF16PtrFromString(p)
		if err != nil {
			t.Fatal(err)
		}
		h, err := windows.CreateFile(name, windows.GENERIC_READ, share, nil, windows.OPEN_EXISTING,
			windows.FILE_ATTRIBUTE_NORMAL, 0)
		if err != nil {
			t.Fatalf("FAIL setup: hold %s: %v", p, err)
		}
		t.Cleanup(func() { _ = windows.CloseHandle(h) })
	}
	cases := []struct {
		name, file, action string
		share              uint32
	}{
		{"K1g-auth.json-replace", "auth.json", Replace, windows.FILE_SHARE_READ | windows.FILE_SHARE_WRITE},
		{"K6f-log-replace", "gobble.log", Replace, windows.FILE_SHARE_READ | windows.FILE_SHARE_WRITE},
		{"K6f-log-append", "gobble.1.log", Write, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := filepath.Join(dir, c.file)
			if err := os.WriteFile(p, []byte("{}\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			hold(t, p, c.share)
			var ferr error
			if c.action == Replace {
				tmp := p + ".tmp"
				if err := os.WriteFile(tmp, []byte("{\"new\":true}\n"), 0o600); err != nil {
					t.Fatal(err)
				}
				ferr = fsx.ReplaceFile(tmp, p)
			} else {
				f, err := os.OpenFile(p, os.O_WRONLY|os.O_APPEND, 0)
				if err == nil {
					_ = f.Close()
				}
				ferr = err
			}
			if ferr == nil {
				t.Fatalf("FAIL %s: the %s of a held file succeeded; the case needs a refusal", c.name, c.action)
			}
			t.Logf("%s: the system's error: %v", c.name, ferr)
			if f := inspect(p); !f.ownerIsUser {
				t.Fatalf("FAIL %s: the held file is not the user's (%+v)", c.name, f)
			}
			err := Explain(p, c.action, ferr)
			if e, ok := errors.AsType[*Error](err); !ok || e.Cause != CauseHeld || e.Fix != "" {
				t.Fatalf("FAIL %s: Explain: %#v, want CauseHeld with no fix", c.name, err)
			}
			wantIn(t, c.name, err.Error(), "cannot "+c.action+" "+p+": another program may be holding it")
			wantNotIn(t, c.name, err.Error(), "gobble doctor", "administrator", "owned by", "icacls")
		})
	}
}
