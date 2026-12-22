//go:build windows

package fsaccess

import (
	"errors"
	"path/filepath"
	"sync"

	"golang.org/x/sys/windows"
)

// tokenUser is the SID of the process token's user, read once. The pseudo
// handle needs no open, so it is read whatever token the calling thread is
// impersonating; that token's user is the same account.
var tokenUser = sync.OnceValues(func() (*windows.SID, error) {
	u, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return nil, err
	}
	return u.User.Sid.Copy()
})

// inspectPath reads the owner of path, or, when path does not exist, of the
// nearest directory above it, and the read-only attribute of a file. An owner
// that cannot be read (the token lacks READ_CONTROL) is ownerKnown false
// (0092-MADR D1).
func inspectPath(path string) facts {
	p := path
	for {
		sd, err := windows.GetNamedSecurityInfo(p, windows.SE_FILE_OBJECT, windows.OWNER_SECURITY_INFORMATION)
		if err == nil {
			return ownerFacts(p, path, sd)
		}
		if !errors.Is(err, windows.ERROR_FILE_NOT_FOUND) && !errors.Is(err, windows.ERROR_PATH_NOT_FOUND) {
			return facts{at: p}
		}
		parent := filepath.Dir(p)
		if parent == p {
			return facts{at: p}
		}
		p = parent
	}
}

// ownerFacts is the owner read from sd, for p, the path inspected for path.
func ownerFacts(p, path string, sd *windows.SECURITY_DESCRIPTOR) facts {
	owner, _, err := sd.Owner()
	if err != nil || owner == nil {
		return facts{at: p}
	}
	f := facts{at: p, ownerKnown: true, owner: sidName(owner)}
	if me, err := tokenUser(); err == nil {
		f.ownerIsUser = owner.Equals(me)
	}
	if p == path {
		f.readOnly = readOnlyFile(path)
	}
	return f
}

// sidName is the account a SID names, DOMAIN\name, or the SID when it does
// not resolve.
func sidName(s *windows.SID) string {
	acct, dom, _, err := s.LookupAccount("")
	if err != nil || acct == "" {
		return s.String()
	}
	if dom == "" {
		return acct
	}
	return dom + `\` + acct
}

// readOnlyFile reports the read-only attribute on a file; a directory's is
// not a permission (Windows ignores it there).
func readOnlyFile(path string) bool {
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return false
	}
	attrs, err := windows.GetFileAttributes(p)
	if err != nil {
		return false
	}
	return attrs&windows.FILE_ATTRIBUTE_READONLY != 0 && attrs&windows.FILE_ATTRIBUTE_DIRECTORY == 0
}

// userName is the token user's account name. The Windows fix names the doctor
// command, not the user (0092-MADR X12); this is for the Unix text's seam.
func userName() string {
	me, err := tokenUser()
	if err != nil {
		return "<user>"
	}
	return sidName(me)
}

// isDiskFull reports a disk with no space left.
func isDiskFull(err error) bool {
	return errors.Is(err, windows.ERROR_DISK_FULL) || errors.Is(err, windows.ERROR_HANDLE_DISK_FULL)
}

// isReadOnlyFS reports write-protected media.
func isReadOnlyFS(err error) bool { return errors.Is(err, windows.ERROR_WRITE_PROTECT) }

// isHeld reports a file another program holds open: a sharing or lock
// violation (0092-MADR F18, K1g).
func isHeld(err error) bool {
	return errors.Is(err, windows.ERROR_SHARING_VIOLATION) || errors.Is(err, windows.ERROR_LOCK_VIOLATION)
}
