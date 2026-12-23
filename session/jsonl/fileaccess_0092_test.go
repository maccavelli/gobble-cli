//go:build unix

package jsonl

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/maccavelli/gobble-cli/internal/fsaccess"
	"github.com/maccavelli/gobble-cli/internal/fsaccess/fsaccesstest"
	"github.com/maccavelli/gobble-cli/session"
)

// The session rows of 0092-MADR (P3): a session file, directory or lock
// gobble cannot use is named with its path, the cause and, for a permission
// cause, the doctor command; a session directory that cannot be listed is
// reported, not skipped silently. Unix makes the faults by mode, so each test
// is skipped as root, which modes do not stop.

const doctorFix = `run "gobble doctor permissions --fix"`

func notRoot(t *testing.T) {
	t.Helper()
	if os.Geteuid() == 0 {
		t.Skip("running as root: a mode does not refuse root, so no access-denied error can be made")
	}
}

// chmodUntilEnd sets path's mode, restored to restore when the test ends.
func chmodUntilEnd(t *testing.T, path string, mode, restore os.FileMode) {
	t.Helper()
	if err := os.Chmod(path, mode); err != nil {
		t.Fatalf("FAIL setup: %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(path, restore) })
}

// foreignOwner registers dir as gobble's role directory and makes every path
// read as owned by root, until the test ends: a file another account owns
// needs that account to make. It returns the pieces of the chown of dir,
// resolved, the fix names.
func foreignOwner(t *testing.T, dir string) (chown []string) {
	t.Helper()
	fsaccess.SetRoleDirs(dir)
	restore := fsaccesstest.SetForeignOwner("root")
	t.Cleanup(func() { restore(); fsaccess.SetRoleDirs() })
	r, err := filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatalf("FAIL setup: %v", err)
	}
	return []string{"run sudo chown -R ", " '" + r + "', then \"gobble doctor permissions\" to check"}
}

func wantIn(t *testing.T, label, s string, wants ...string) {
	t.Helper()
	for _, w := range wants {
		if !strings.Contains(s, w) {
			t.Errorf("FAIL %s: %q not in %q", label, w, s)
		}
	}
}

func wantNotIn(t *testing.T, label, s string, forbids ...string) {
	t.Helper()
	for _, f := range forbids {
		if strings.Contains(s, f) {
			t.Errorf("FAIL %s: %q in %q", label, f, s)
		}
	}
}

// written is a session of id in cwd, written and closed; its file's path.
func written(t *testing.T, s *Store, id session.ID, cwd string) string {
	t.Helper()
	l := create(t, s, id, cwd)
	path := l.(*fileLog).path
	if err := l.Close(); err != nil {
		t.Fatalf("FAIL setup: %v", err)
	}
	return path
}

// K3b, K3b-r: a session directory that cannot be listed is reported once
// per listing with D1's text, naming it and the doctor command; the other
// directories' sessions are still listed, and --resume's find goes on. A
// store directory that is a file is a cause that is not a permission: named,
// no command (0092-MADR K3b, K3b-r, X7).
func TestListReportsUnreadableSessionDir(t *testing.T) {
	notRoot(t)
	dir := t.TempDir()
	var reported []error
	s := New(dir, Options{Report: func(err error) { reported = append(reported, err) }})
	written(t, s, "s1", "/a")
	hidden := filepath.Dir(written(t, s, "s2", "/b"))
	chmodUntilEnd(t, hidden, 0, 0o700)
	if n := countList(t, s, session.Filter{}); n != 1 {
		t.Errorf("FAIL list: %d sessions listed, want 1 (the readable directory's)", n)
	}
	if len(reported) != 1 {
		t.Fatalf("FAIL list: %d reports, want 1: %v", len(reported), reported)
	}
	wantIn(t, "list", reported[0].Error(), "cannot list "+hidden+": access denied", doctorFix)
	if _, ok := errors.AsType[*fsaccess.Error](reported[0]); !ok {
		t.Errorf("FAIL list: the report is %T, want D1's *fsaccess.Error", reported[0])
	}
	reported = nil
	if _, err := s.Open(t.Context(), "s1"); err != nil {
		t.Errorf("FAIL find: Open(s1) = %v, want the readable session", err)
	}
	if len(reported) != 1 {
		t.Errorf("FAIL find: %d reports, want 1 for the unreadable directory", len(reported))
	}
	t.Run("store-dir-is-a-file", func(t *testing.T) {
		file := filepath.Join(t.TempDir(), "sessions")
		if err := os.WriteFile(file, nil, 0o600); err != nil {
			t.Fatalf("FAIL setup: %v", err)
		}
		var got []error
		s := New(file, Options{Report: func(err error) { got = append(got, err) }})
		if n := countList(t, s, session.Filter{}); n != 0 || len(got) != 1 {
			t.Fatalf("FAIL not-a-directory: %d listed, %d reports, want 0 and 1", n, len(got))
		}
		wantIn(t, "not-a-directory", got[0].Error(), "cannot list "+file+": ")
		wantNotIn(t, "not-a-directory", got[0].Error(), "gobble doctor")
	})
}

// K3c, K3e: a session file that cannot be read: Open and Read return D1's
// error, its path, the cause and the doctor command; another account's
// file names the chown of the role directory (0092-MADR K3c, K3e).
func TestOpenDeniedNamesPathAndFix(t *testing.T) {
	notRoot(t)
	dir := t.TempDir()
	s := New(dir, Options{})
	path := written(t, s, "s1", "/a")
	chmodUntilEnd(t, path, 0, 0o600)
	_, err := s.Open(t.Context(), "s1")
	wantIn(t, "open", errText(err), "cannot read "+path+": access denied; "+doctorFix)
	_, _, _, err = s.Read(t.Context(), "s1")
	wantIn(t, "read", errText(err), "cannot read "+path+": access denied; "+doctorFix)
	t.Run("owner", func(t *testing.T) {
		chown := foreignOwner(t, dir)
		_, _, _, err := s.Read(t.Context(), "s1")
		wantIn(t, "owner", errText(err), append([]string{"cannot read " + path + ": owned by root, not by you"}, chown...)...)
	})
}

// K3d: a session gobble cannot create or append to: the turn's error is
// D1's, naming the directory, the lock or the file (0092-MADR K3d).
func TestCreateDeniedNamesPathAndFix(t *testing.T) {
	notRoot(t)
	t.Run("mkdir", func(t *testing.T) {
		dir := t.TempDir()
		chmodUntilEnd(t, dir, 0o500, 0o700)
		s := New(dir, Options{})
		l, err := s.Create(t.Context(), header("s1", "/a"))
		if err != nil {
			t.Fatalf("FAIL setup: %v", err)
		}
		err = l.Append(t.Context(), userEntry("bbbb0001", "", "first prompt"))
		wantIn(t, "mkdir", errText(err), "cannot create "+filepath.Join(dir, EncodeCwd("/a"))+": access denied; "+doctorFix)
	})
	t.Run("create", func(t *testing.T) {
		dir := t.TempDir()
		s := New(dir, Options{Flat: true})
		chmodUntilEnd(t, dir, 0o500, 0o700)
		l, err := s.Create(t.Context(), header("s1", "/a"))
		if err != nil {
			t.Fatalf("FAIL setup: %v", err)
		}
		err = l.Append(t.Context(), userEntry("bbbb0001", "", "first prompt"))
		wantIn(t, "create", errText(err), "cannot lock "+filepath.Join(dir, FileName(header("s1", "/a")))+".lock: access denied; "+doctorFix)
	})
	t.Run("append", func(t *testing.T) {
		dir := t.TempDir()
		s := New(dir, Options{})
		path := written(t, s, "s1", "/a")
		chmodUntilEnd(t, path, 0o400, 0o600)
		l, err := s.Open(t.Context(), "s1")
		if err != nil {
			t.Fatalf("FAIL setup: %v", err)
		}
		t.Cleanup(func() { _ = l.Close() })
		err = l.Append(t.Context(), userEntry("bbbb0002", "bbbb0001", "second"))
		wantIn(t, "append", errText(err), "cannot write "+path+": access denied; "+doctorFix)
	})
}

// L3: a session's lock gobble cannot open (a stale lock an elevated run or
// another account left): Open's error is D1's naming the lock and the fix,
// and the lock is never deleted; another account's lock names the chown
// (0092-MADR L3).
func TestLockDeniedNamesPathAndFix(t *testing.T) {
	notRoot(t)
	dir := t.TempDir()
	s := New(dir, Options{})
	lock := written(t, s, "s1", "/a") + ".lock"
	chmodUntilEnd(t, lock, 0, 0o600)
	_, err := s.Open(t.Context(), "s1")
	wantIn(t, "lock", errText(err), "cannot lock "+lock+": access denied; "+doctorFix)
	if _, serr := os.Lstat(lock); serr != nil {
		t.Errorf("FAIL lock-kept: the lock is gone after the refusal: %v", serr)
	}
	t.Run("owner", func(t *testing.T) {
		chown := foreignOwner(t, dir)
		_, err := s.Open(t.Context(), "s1")
		wantIn(t, "owner", errText(err), append([]string{"cannot lock " + lock + ": owned by root, not by you"}, chown...)...)
	})
}

func errText(err error) string {
	if err == nil {
		return "<nil>"
	}
	return err.Error()
}
