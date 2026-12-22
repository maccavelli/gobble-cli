//go:build windows

package fsaccess

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"
)

// EV1a (0092-MADR): every privilege is disabled before any test, as a real
// "Run as administrator" token holds them, so no elevated step passes only
// because the SSH session's token had a privilege such as
// SeTakeOwnershipPrivilege or SeRestorePrivilege enabled. The threads the
// tests impersonate on are duplicates of this token, and check it again
// (noPrivileges).
func TestMain(m *testing.M) {
	if err := disableAllPrivileges(); err != nil {
		fmt.Println("FAIL EV1:", err)
		os.Exit(1)
	}
	os.Exit(m.Run())
}

// disableAllPrivileges disables every privilege on the process token and
// reports an error when one is still enabled afterwards.
func disableAllPrivileges() error {
	var tok windows.Token
	if err := windows.OpenProcessToken(windows.CurrentProcess(),
		windows.TOKEN_ADJUST_PRIVILEGES|windows.TOKEN_QUERY, &tok); err != nil {
		return fmt.Errorf("open the process token: %w", err)
	}
	defer tok.Close()
	if err := windows.AdjustTokenPrivileges(tok, true, nil, 0, nil, nil); err != nil {
		return fmt.Errorf("disable every privilege on the process token: %w", err)
	}
	on, err := enabledPrivileges(tok)
	if err != nil {
		return fmt.Errorf("read the process token's privileges: %w", err)
	}
	if len(on) != 0 {
		return fmt.Errorf("privileges enabled on the process token: %s", strings.Join(on, ", "))
	}
	return nil
}

// enabledPrivileges names the privileges enabled on tok.
func enabledPrivileges(tok windows.Token) ([]string, error) {
	var n uint32
	_ = windows.GetTokenInformation(tok, windows.TokenPrivileges, nil, 0, &n)
	if n == 0 {
		return nil, errors.New("TokenPrivileges: no size")
	}
	buf := make([]byte, n)
	if err := windows.GetTokenInformation(tok, windows.TokenPrivileges, &buf[0], n, &n); err != nil {
		return nil, err
	}
	tp := (*windows.Tokenprivileges)(unsafe.Pointer(&buf[0]))
	var on []string
	for _, p := range tp.AllPrivileges() {
		if p.Attributes&windows.SE_PRIVILEGE_ENABLED != 0 {
			on = append(on, privilegeName(p.Luid))
		}
	}
	return on, nil
}

var procLookupPrivilegeName = windows.NewLazySystemDLL("advapi32.dll").NewProc("LookupPrivilegeNameW")

// privilegeName is a privilege's name, or its LUID when it does not resolve.
func privilegeName(l windows.LUID) string {
	size := uint32(128)
	buf := make([]uint16, size)
	r, _, _ := procLookupPrivilegeName.Call(0, uintptr(unsafe.Pointer(&l)), uintptr(unsafe.Pointer(&buf[0])),
		uintptr(unsafe.Pointer(&size)))
	if r == 0 {
		return fmt.Sprintf("luid %d:%d", l.HighPart, l.LowPart)
	}
	return windows.UTF16ToString(buf[:size])
}

// noPrivileges fails the test when the calling thread's token, which who
// names, has any privilege enabled (EV1a).
func noPrivileges(t *testing.T, who string) {
	t.Helper()
	var th windows.Token
	if err := windows.OpenThreadToken(windows.CurrentThread(), windows.TOKEN_QUERY, true, &th); err != nil {
		t.Fatalf("FAIL EV1: open the %s's token: %v", who, err)
	}
	defer th.Close()
	on, err := enabledPrivileges(th)
	if err != nil {
		t.Fatalf("FAIL EV1: read the %s's privileges: %v", who, err)
	}
	if len(on) != 0 {
		t.Fatalf("FAIL EV1: privileges enabled on the %s: %s", who, strings.Join(on, ", "))
	}
}
