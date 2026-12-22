//go:build windows

package fsaccess

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"
)

// The filtered-token harness of 0092-PLAN's Rules, "Elevated tests": the
// user's normal, non-elevated token is modelled by a restricted copy of the
// test's token (DISABLE_MAX_PRIVILEGE, Administrators deny-only, Medium
// integrity), impersonated on a locked OS thread. P0's probes built it.
// EV1's simulated administrator is asElevated. Both run with no privilege
// enabled, and check it (0092-MADR EV1a; TestMain disables them).

const adminsSID = "S-1-5-32-544"

var procCreateRestrictedToken = windows.NewLazySystemDLL("advapi32.dll").NewProc("CreateRestrictedToken")

const disableMaxPrivilege = 0x1

func admins(t *testing.T) *windows.SID {
	t.Helper()
	s, err := windows.StringToSid(adminsSID)
	if err != nil {
		t.Fatalf("FAIL setup: the Administrators SID: %v", err)
	}
	return s
}

// harnessToken is the filtered copy of the process token, as an
// impersonation token.
func harnessToken(t *testing.T) windows.Token {
	t.Helper()
	var proc windows.Token
	if err := windows.OpenProcessToken(windows.CurrentProcess(), windows.TOKEN_ALL_ACCESS, &proc); err != nil {
		t.Fatalf("FAIL harness: open the process token: %v", err)
	}
	defer proc.Close()
	disable := windows.SIDAndAttributes{Sid: admins(t)}
	var restricted windows.Token
	r, _, e := procCreateRestrictedToken.Call(uintptr(proc), disableMaxPrivilege,
		1, uintptr(unsafe.Pointer(&disable)), 0, 0, 0, 0, uintptr(unsafe.Pointer(&restricted)))
	if r == 0 {
		t.Fatalf("FAIL harness: CreateRestrictedToken: %v", e)
	}
	defer restricted.Close()
	medium, err := windows.CreateWellKnownSid(windows.WinMediumLabelSid)
	if err != nil {
		t.Fatalf("FAIL harness: the Medium label: %v", err)
	}
	label := windows.Tokenmandatorylabel{Label: windows.SIDAndAttributes{Sid: medium, Attributes: windows.SE_GROUP_INTEGRITY}}
	if err := windows.SetTokenInformation(restricted, windows.TokenIntegrityLevel,
		(*byte)(unsafe.Pointer(&label)), label.Size()); err != nil {
		t.Fatalf("FAIL harness: set Medium integrity: %v", err)
	}
	var imp windows.Token
	if err := windows.DuplicateTokenEx(restricted, windows.TOKEN_ALL_ACCESS, nil,
		windows.SecurityImpersonation, windows.TokenImpersonation, &imp); err != nil {
		t.Fatalf("FAIL harness: DuplicateTokenEx: %v", err)
	}
	t.Cleanup(func() { _ = imp.Close() })
	if m, err := imp.IsMember(admins(t)); err != nil || m {
		t.Fatalf("FAIL harness: Administrators is enabled in the harness token (member %v, %v)", m, err)
	}
	return imp
}

// asHarness runs fn on a locked OS thread impersonating h, after checking
// that the thread's token has no privilege enabled (0092-MADR EV1a).
func asHarness(t *testing.T, h windows.Token, fn func()) {
	t.Helper()
	runtime.LockOSThread()
	if err := windows.SetThreadToken(nil, h); err != nil {
		runtime.UnlockOSThread()
		t.Fatalf("FAIL harness: SetThreadToken: %v", err)
	}
	defer revert(t, "harness")
	noPrivileges(t, "harness thread")
	fn()
}

// asElevated runs fn as EV1's simulated "Run as administrator" token
// (0092-MADR EV1, EV1a): on a locked OS thread, a duplicate of the test's
// elevated token (ImpersonateSelf) whose default owner is Administrators, so
// what fn creates is owned by Administrators, with no privilege enabled. It
// skips, with the reason, when the test's token is not elevated.
func asElevated(t *testing.T, fn func()) {
	t.Helper()
	runtime.LockOSThread()
	if err := windows.ImpersonateSelf(windows.SecurityImpersonation); err != nil {
		runtime.UnlockOSThread()
		t.Fatalf("FAIL EV1: ImpersonateSelf: %v", err)
	}
	defer revert(t, "simulated administrator")
	var th windows.Token
	if err := windows.OpenThreadToken(windows.CurrentThread(), windows.TOKEN_ADJUST_DEFAULT|windows.TOKEN_QUERY,
		true, &th); err != nil {
		t.Fatalf("FAIL EV1: open the simulated administrator's token: %v", err)
	}
	defer th.Close()
	if !th.IsElevated() {
		t.Skip("the test's token is not elevated, so it cannot make Administrators an owner")
	}
	owner := tokenOwnerInfo{Owner: admins(t)}
	if err := windows.SetTokenInformation(th, windows.TokenOwner, (*byte)(unsafe.Pointer(&owner)),
		uint32(unsafe.Sizeof(owner))); err != nil {
		t.Fatalf("FAIL EV1: set the default owner to Administrators: %v", err)
	}
	if o := tokenOwner(t, th); o.String() != adminsSID {
		t.Fatalf("FAIL EV1: the simulated administrator's default owner is %s, not Administrators", o)
	}
	noPrivileges(t, "simulated administrator thread")
	fn()
}

// revert ends a thread's impersonation and unlocks it; a thread that cannot
// revert stays locked, so the runtime retires it.
func revert(t *testing.T, who string) {
	t.Helper()
	if err := windows.RevertToSelf(); err != nil {
		t.Errorf("FAIL %s: RevertToSelf: %v (the thread stays locked)", who, err)
		return
	}
	runtime.UnlockOSThread()
}

// tokenOwnerInfo is TOKEN_OWNER, which golang.org/x/sys/windows does not
// declare.
type tokenOwnerInfo struct {
	Owner *windows.SID
}

// tokenOwner is a copy of tok's default owner.
func tokenOwner(t *testing.T, tok windows.Token) *windows.SID {
	t.Helper()
	var n uint32
	_ = windows.GetTokenInformation(tok, windows.TokenOwner, nil, 0, &n)
	if n == 0 {
		t.Fatalf("FAIL EV1: TokenOwner: no size")
	}
	buf := make([]byte, n)
	if err := windows.GetTokenInformation(tok, windows.TokenOwner, &buf[0], n, &n); err != nil {
		t.Fatalf("FAIL EV1: TokenOwner: %v", err)
	}
	o, err := (*tokenOwnerInfo)(unsafe.Pointer(&buf[0])).Owner.Copy()
	if err != nil {
		t.Fatalf("FAIL EV1: copy the default owner: %v", err)
	}
	return o
}

// setSecurity writes sddl's owner and its DACL, protected, to path in one
// call, from the process token.
func setSecurity(path, sddl string) error {
	sd, err := windows.SecurityDescriptorFromString(sddl)
	if err != nil {
		return err
	}
	owner, _, err := sd.Owner()
	if err != nil {
		return err
	}
	dacl, _, err := sd.DACL()
	if err != nil {
		return err
	}
	return windows.SetNamedSecurityInfo(path, windows.SE_FILE_OBJECT,
		windows.OWNER_SECURITY_INFORMATION|windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION,
		owner, nil, dacl, nil)
}

// setDACL writes sddl's DACL, protected, to path, leaving its owner, from
// whatever token the calling thread runs as.
func setDACL(path, sddl string) error {
	sd, err := windows.SecurityDescriptorFromString(sddl)
	if err != nil {
		return err
	}
	dacl, _, err := sd.DACL()
	if err != nil {
		return err
	}
	return windows.SetNamedSecurityInfo(path, windows.SE_FILE_OBJECT,
		windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION, nil, nil, dacl, nil)
}

// EV1, EV1a: the process token, EV1's simulated administrator thread and the
// harness thread hold no enabled privilege, and the simulated administrator
// creates files Administrators owns.
func TestEV1ThreadsHaveNoPrivileges(t *testing.T) {
	var proc windows.Token
	if err := windows.OpenProcessToken(windows.CurrentProcess(), windows.TOKEN_QUERY, &proc); err != nil {
		t.Fatalf("FAIL EV1: open the process token: %v", err)
	}
	defer proc.Close()
	if on, err := enabledPrivileges(proc); err != nil || len(on) != 0 {
		t.Errorf("FAIL EV1: privileges enabled on the process token: %v (%v)", on, err)
	}
	p := filepath.Join(t.TempDir(), "created-elevated")
	asElevated(t, func() {
		if err := os.WriteFile(p, nil, 0o600); err != nil {
			t.Fatalf("FAIL EV1: create as the simulated administrator: %v", err)
		}
	})
	if o := ownerOf(t, p); o.String() != adminsSID {
		t.Errorf("FAIL EV1: a file the simulated administrator created is owned by %s, not Administrators", o)
	}
	asHarness(t, harnessToken(t), func() {})
}

// ownerOf is path's owner SID, read from the process token.
func ownerOf(t *testing.T, path string) *windows.SID {
	t.Helper()
	sd, err := windows.GetNamedSecurityInfo(path, windows.SE_FILE_OBJECT, windows.OWNER_SECURITY_INFORMATION)
	if err != nil {
		t.Fatalf("FAIL setup: read the owner of %s: %v", path, err)
	}
	o, _, err := sd.Owner()
	if err != nil {
		t.Fatalf("FAIL setup: the owner of %s: %v", path, err)
	}
	return o
}
