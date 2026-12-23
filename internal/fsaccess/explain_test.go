package fsaccess

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// withSeams replaces the owner lookup with f, the system with sys and the
// user's login name with user for the test's length. Its paths are made up,
// not on this disk, so the resolution of symlinks before a scope check is
// lexical here (the path cleaned); TestExplainLinkScopeRealLinks keeps the
// real one (0092-MADR SL3). Tests that use it do not run in parallel.
func withSeams(t *testing.T, f facts, sys, user string) {
	t.Helper()
	oldInspect, oldGOOS, oldUser, oldResolve := inspect, goos, currentUser, resolve
	inspect = func(p string) facts {
		if f.at == "" {
			f.at = p
		}
		return f
	}
	goos, currentUser = sys, func() string { return user }
	resolve = func(p string, _ bool) (string, bool) { return filepath.Clean(p), true }
	t.Cleanup(func() { inspect, goos, currentUser, resolve = oldInspect, oldGOOS, oldUser, oldResolve })
}

// withRoleDirs records dirs as the role directories for the test's length.
func withRoleDirs(t *testing.T, dirs ...string) {
	t.Helper()
	SetRoleDirs(dirs...)
	t.Cleanup(func() { SetRoleDirs() })
}

// denied is an access-denied error for path, as os.Open returns it.
func denied(path string) error {
	return &fs.PathError{Op: "open", Path: path, Err: permissionErrno()}
}

func wantIn(t *testing.T, label, msg string, wants ...string) {
	t.Helper()
	for _, w := range wants {
		if !strings.Contains(msg, w) {
			t.Errorf("FAIL %s: %q not in %q", label, w, msg)
		}
	}
}

func wantNotIn(t *testing.T, label, msg string, forbids ...string) {
	t.Helper()
	for _, f := range forbids {
		if strings.Contains(msg, f) {
			t.Errorf("FAIL %s: %q in %q", label, f, msg)
		}
	}
}

const (
	unixState = "/home/alice/.local/state/gobble"
	adminTerm = "from an administrator terminal opened as your own account (Run as administrator)"
)

// chownFix is Unix's foreign-owner fix for roleDir, single-quoted for the
// shell (0092-MADR X14). The seam replaces the system's name only; paths are
// the host's, so a Windows host spells a Unix role directory with its own
// separator.
func chownFix(roleDir string) string {
	return `run sudo chown -R alice '` + filepath.FromSlash(roleDir) + `', then "gobble doctor permissions" to check`
}

// K1d, U1: a path another account owns names that owner and the ownership
// fix, the doctor command from an administrator terminal on Windows, sudo
// chown of the role directory on Unix (0092-MADR D1, X12). The seam runs on
// every system; testRealOwnership reads a real owner on this one.
func TestExplainOwnership(t *testing.T) {
	cases := []struct {
		name, sys, path, owner string
		roles                  []string
		wants, forbids         []string
	}{
		{
			name: "K1d-windows-administrators", sys: "windows",
			path: `C:\Users\alice\AppData\Roaming\gobble\auth.json`, owner: `BUILTIN\Administrators`,
			wants: []string{
				`cannot read C:\Users\alice\AppData\Roaming\gobble\auth.json`,
				`owned by BUILTIN\Administrators, not by you`, `run "gobble doctor permissions --fix" ` + adminTerm,
			},
			forbids: []string{"sudo", "chown"},
		},
		{
			name: "K1d-unix-root", sys: "linux",
			path: unixState + "/history", owner: "root", roles: []string{unixState},
			wants: []string{
				"cannot read " + unixState + "/history", "owned by root, not by you",
				chownFix(unixState),
			},
			forbids: []string{"--fix", "administrator"},
		},
		{
			// U1: a role variable pointing at another account's directory.
			name: "U1-unix-role-dir-of-another-account", sys: "darwin",
			path: "/Users/bob/gobble-state/catalog/kept.json", owner: "bob",
			roles: []string{"/Users/alice/.config/gobble", "/Users/bob/gobble-state"},
			wants: []string{
				"owned by bob, not by you",
				chownFix("/Users/bob/gobble-state"),
			},
			forbids: []string{"administrator"},
		},
		{
			name: "U1-windows-another-account", sys: "windows",
			path: `D:\shared\gobble\state\history`, owner: `DESKTOP\bob`,
			wants:   []string{`owned by DESKTOP\bob, not by you`, `run "gobble doctor permissions --fix" ` + adminTerm},
			forbids: []string{"chown"},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			withSeams(t, facts{ownerKnown: true, owner: c.owner}, c.sys, "alice")
			withRoleDirs(t, c.roles...)
			err := Explain(c.path, Read, denied(c.path))
			e, ok := errors.AsType[*Error](err)
			if !ok {
				t.Fatalf("FAIL %s: Explain returned %T, want *Error", c.name, err)
			}
			if e.Cause != CauseOwner || e.Owner != c.owner {
				t.Errorf("FAIL %s: cause %d owner %q, want CauseOwner %q", c.name, e.Cause, e.Owner, c.owner)
			}
			wantIn(t, c.name, err.Error(), c.wants...)
			wantNotIn(t, c.name, err.Error(), c.forbids...)
		})
	}
	t.Run("absent-path-names-its-directory", func(t *testing.T) {
		dir := filepath.Join(string(filepath.Separator), "srv", "gobble")
		withSeams(t, facts{at: dir, ownerKnown: true, owner: "root"}, "linux", "alice")
		withRoleDirs(t, dir)
		p := filepath.Join(dir, "auth.json")
		msg := Explain(p, Create, denied(p)).Error()
		wantIn(t, "absent", msg, "cannot create "+p, "access denied: "+dir+" is owned by root, not by you")
	})
	t.Run("real", testRealOwnership)
}

// X7: a cause that is not a permission names the cause and no command, even
// when the owner is another account.
func TestExplainNonPermissionCause(t *testing.T) {
	withSeams(t, facts{ownerKnown: true, owner: "root"}, goos, "alice")
	p := filepath.Join(t.TempDir(), "history")
	cases := []struct {
		name  string
		err   error
		cause Cause
		want  string
	}{
		{"disk-full", &fs.PathError{Op: "write", Path: p, Err: diskFullErrno()}, CauseDiskFull, "the disk is full"},
		{"read-only-fs", &fs.PathError{Op: "open", Path: p, Err: readOnlyFSErrno()}, CauseReadOnlyFS, "the file system is read-only"},
		{"not-exist", &fs.PathError{Op: "open", Path: p, Err: fs.ErrNotExist}, CauseOther, fs.ErrNotExist.Error()},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := Explain(p, Write, c.err)
			e, ok := errors.AsType[*Error](err)
			if !ok {
				t.Fatalf("FAIL %s: Explain returned %T, want *Error", c.name, err)
			}
			if e.Cause != c.cause || e.Cause.Permission() || e.Fix != "" {
				t.Errorf("FAIL %s: cause %d permission %v fix %q; want cause %d, no fix", c.name, e.Cause,
					e.Cause.Permission(), e.Fix, c.cause)
			}
			wantIn(t, c.name, err.Error(), "cannot write "+p+": "+c.want)
			wantNotIn(t, c.name, err.Error(), "gobble doctor", "chown", "owned by")
		})
	}
}

// X8: the message names the path, the cause and the fix, never the file's
// contents, whatever the cause.
func TestExplainHasNoContents(t *testing.T) {
	const secret = "sk-test-SECRET-0092-do-not-print"
	p := filepath.Join(t.TempDir(), "auth.json")
	if err := os.WriteFile(p, []byte(`{"openai":{"type":"api_key","key":"`+secret+`"}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, f := range []facts{{ownerKnown: true, ownerIsUser: true}, {ownerKnown: true, owner: "root"}, {}} {
		for _, sys := range []string{"linux", "windows"} {
			withSeams(t, f, sys, "alice")
			for _, err := range []error{denied(p), &fs.PathError{Op: "write", Path: p, Err: diskFullErrno()}} {
				msg := Explain(p, Read, err).Error()
				wantIn(t, "contents", msg, p)
				wantNotIn(t, "contents", msg, secret, "api_key")
			}
		}
	}
}

// X13: Explain wraps the original error, so errors.Is and errors.As match it
// through D1's text.
func TestExplainWrapsError(t *testing.T) {
	withSeams(t, facts{ownerKnown: true, owner: "root"}, goos, "alice")
	p := filepath.Join(t.TempDir(), "auth.json")
	perm := Explain(p, Read, denied(p))
	if !errors.Is(perm, fs.ErrPermission) {
		t.Errorf("FAIL wraps: errors.Is(%v, fs.ErrPermission) is false", perm)
	}
	if !errors.Is(perm, permissionErrno()) {
		t.Errorf("FAIL wraps: errors.Is(%v, the system's access-denied code) is false", perm)
	}
	if pe, ok := errors.AsType[*fs.PathError](perm); !ok || pe.Path != p {
		t.Errorf("FAIL wraps: errors.As *fs.PathError on %v: %v", perm, ok)
	}
	missing := Explain(p, Read, &fs.PathError{Op: "open", Path: p, Err: fs.ErrNotExist})
	if !errors.Is(missing, fs.ErrNotExist) {
		t.Errorf("FAIL wraps: errors.Is(%v, fs.ErrNotExist) is false", missing)
	}
	if Explain(p, Read, nil) != nil {
		t.Errorf("FAIL wraps: Explain of a nil error is not nil")
	}
	again := Explain(p, Write, perm)
	first, _ := errors.AsType[*Error](perm)
	if e, _ := errors.AsType[*Error](again); first == nil || e != first || again.Error() != perm.Error() {
		t.Errorf("FAIL wraps: an explained error is explained again: %v", again)
	}

	// A caller's wrapping of an explained error is kept, text and chain.
	wrapped := fmt.Errorf("save history: %w", perm)
	got := Explain(p, Write, wrapped)
	if got == nil || got.Error() != wrapped.Error() {
		t.Errorf("FAIL wraps-wrapper: Explain(%q) = %v, want the wrapper's text unchanged", wrapped, got)
	}
	if !errors.Is(got, fs.ErrPermission) || !errors.Is(got, first) {
		t.Errorf("FAIL wraps-wrapper: errors.Is through the wrapper lost the chain: %v", got)
	}

	// A join holding an explained error keeps its other errors.
	other := errors.New("flush the log: disk quota")
	joined := errors.Join(perm, other)
	got = Explain(p, Write, joined)
	if got == nil || got.Error() != joined.Error() {
		t.Errorf("FAIL wraps-join: Explain(join) = %v, want the join's text unchanged", got)
	}
	if !errors.Is(got, other) || !errors.Is(got, fs.ErrPermission) {
		t.Errorf("FAIL wraps-join: errors.Is(%v, the other error) or fs.ErrPermission is false", got)
	}
}

// X14: Unix's chown fix single-quotes the role directory, so a path holding
// a double quote, a command substitution, a semicolon or a single quote is
// one word when the command is pasted; a login name a shell would split is
// quoted too.
func TestExplainChownFixShellSafe(t *testing.T) {
	roleDir := `/home/alice/g"x $(echo injected); echo injected 'q`
	quoted := `'/home/alice/g"x $(echo injected); echo injected '\''q'`
	p := roleDir + "/history"
	for _, c := range []struct{ name, user, wantUser string }{
		{"plain-user", "alice", "alice"},
		{"user-with-backslash", `corp\alice`, `'corp\alice'`},
	} {
		t.Run(c.name, func(t *testing.T) {
			withSeams(t, facts{ownerKnown: true, owner: "root"}, "linux", c.user)
			withRoleDirs(t, roleDir)
			e, ok := errors.AsType[*Error](Explain(p, Read, denied(p)))
			if !ok {
				t.Fatalf("FAIL %s: Explain did not return an *Error", c.name)
			}
			want := `run sudo chown -R ` + c.wantUser + ` ` + filepath.FromSlash(quoted) + `, then "gobble doctor permissions" to check`
			if e.Fix != want {
				t.Errorf("FAIL %s: fix\n got %s\nwant %s", c.name, e.Fix, want)
			}
		})
	}
}

// X12: a permission or ownership fault names the doctor command, with the
// administrator terminal for a Windows owner fault; Unix's foreign owner
// names sudo chown and the doctor's check; no cause names icacls, attrib or
// chmod; a cause that is not a permission names no command.
func TestExplainNamesDoctor(t *testing.T) {
	const roleDir = "/home/alice/.cache/gobble"
	p := roleDir + "/catalog/kept.json"
	// Registered on the real disk, as before RG1: on macOS /home is a link
	// into the data volume, which RG1 allows (0092-MADR RG3).
	withRoleDirs(t, roleDir)
	never := []string{"icacls", "attrib", "chmod", "setowner"}
	cases := []struct {
		name, sys, action string
		f                 facts
		err               error
		wants, forbids    []string
	}{
		{"windows-owner", "windows", Read, facts{ownerKnown: true, owner: `BUILTIN\Administrators`}, denied(p),
			[]string{`run "gobble doctor permissions --fix" ` + adminTerm}, []string{"chown"}},
		{"windows-owner-unknown", "windows", Read, facts{}, denied(p),
			[]string{"its owner cannot be read", "gobble ran as administrator once", `run "gobble doctor permissions --fix" ` + adminTerm},
			[]string{"chown"}},
		{"windows-read-only", "windows", Write, facts{ownerKnown: true, ownerIsUser: true, readOnly: true}, denied(p),
			[]string{"the file is read-only", `run "gobble doctor permissions --fix"`}, []string{"administrator", "chown"}},
		{"windows-denied", "windows", Read, facts{ownerKnown: true, ownerIsUser: true}, denied(p),
			[]string{"access denied", `run "gobble doctor permissions --fix"`}, []string{"administrator", "chown"}},
		{"windows-replace-own-file", "windows", Replace, facts{ownerKnown: true, ownerIsUser: true}, denied(p),
			[]string{"cannot replace " + p + ": another program may be holding it"}, []string{"gobble doctor", "chown"}},
		{"unix-mode", "linux", Read, facts{ownerKnown: true, ownerIsUser: true}, denied(p),
			[]string{"access denied", `run "gobble doctor permissions --fix"`}, []string{"administrator", "chown"}},
		{"unix-replace-own-file", "darwin", Replace, facts{ownerKnown: true, ownerIsUser: true}, denied(p),
			[]string{"cannot replace " + p + ": access denied", `run "gobble doctor permissions --fix"`}, []string{"holding"}},
		{"unix-owner", "darwin", Lock, facts{ownerKnown: true, owner: "root"}, denied(p),
			[]string{chownFix(roleDir)},
			[]string{"--fix", "administrator"}},
		{"disk-full", "windows", Write, facts{ownerKnown: true, owner: "root"},
			&fs.PathError{Op: "write", Path: p, Err: diskFullErrno()}, []string{"the disk is full"}, []string{"gobble doctor"}},
		{"read-only-fs", "linux", Write, facts{ownerKnown: true, owner: "root"},
			&fs.PathError{Op: "open", Path: p, Err: readOnlyFSErrno()}, []string{"the file system is read-only"},
			[]string{"gobble doctor", "chown"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			withSeams(t, c.f, c.sys, "alice")
			msg := Explain(p, c.action, c.err).Error()
			wantIn(t, c.name, msg, append([]string{"cannot " + c.action + " " + p + ": "}, c.wants...)...)
			wantNotIn(t, c.name, msg, append(c.forbids, never...)...)
		})
	}
}
