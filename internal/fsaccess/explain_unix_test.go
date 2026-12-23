//go:build unix

package fsaccess

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

func permissionErrno() error { return syscall.EACCES }
func diskFullErrno() error   { return syscall.ENOSPC }
func readOnlyFSErrno() error { return syscall.EROFS }

// testRealOwnership reads real owners: a file of the user's own refused by
// its mode, and a file below a directory the user cannot search. Both are
// the user's own entries, so the fix is the doctor command, not chown
// (0092-MADR D1, K1f). Another account's file needs root to make, so the
// owner case runs through the seam above.
func testRealOwnership(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("running as root: mode 000 does not refuse root, so no access-denied error can be made")
	}
	dir := t.TempDir()
	file := filepath.Join(dir, "auth.json")
	if err := os.WriteFile(file, []byte("{}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(file, 0); err != nil {
		t.Fatal(err)
	}
	locked := filepath.Join(dir, "state")
	if err := os.Mkdir(locked, 0o700); err != nil {
		t.Fatal(err)
	}
	inner := filepath.Join(locked, "history")
	if err := os.WriteFile(inner, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(locked, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(locked, 0o700) })
	for _, c := range []struct{ name, path, at string }{{"mode-000-file", file, file}, {"unsearchable-dir", inner, locked}} {
		t.Run(c.name, func(t *testing.T) {
			_, oerr := os.Open(c.path)
			if !errors.Is(oerr, os.ErrPermission) {
				t.Fatalf("FAIL %s: open: %v, want a permission error", c.name, oerr)
			}
			err := Explain(c.path, Read, oerr)
			e, ok := errors.AsType[*Error](err)
			if !ok || e.Cause != CauseDenied {
				t.Fatalf("FAIL %s: Explain: %#v, want CauseDenied", c.name, err)
			}
			if f := inspect(c.path); !f.ownerKnown || !f.ownerIsUser || f.at != c.at {
				t.Errorf("FAIL %s: the real lookup read %+v, want the user as owner of %s", c.name, f, c.at)
			}
			wantIn(t, c.name, err.Error(), "cannot read "+c.path+": access denied", `run "gobble doctor permissions --fix"`)
			wantNotIn(t, c.name, err.Error(), "chown", "administrator")
		})
	}
}

// rootOwnedFile is a regular file root owns, reached with no symlink as its
// last element, for SL1's links to point at.
func rootOwnedFile(t *testing.T) string {
	t.Helper()
	for _, c := range []string{"/etc/passwd", "/etc/hosts", "/bin/sh", "/usr/bin/env"} {
		fi, err := os.Lstat(c)
		if err != nil || !fi.Mode().IsRegular() {
			continue
		}
		if st, ok := fi.Sys().(*syscall.Stat_t); ok && st.Uid == 0 {
			return c
		}
	}
	t.Fatalf("FAIL setup: no root-owned regular file among the candidates")
	return ""
}

// SL1: a path that is a symlink is judged by its target's owner. A link to
// a root-owned file, directly or through a relative chain, names the target;
// a dangling link names the target and the directory above it whose owner was
// read; a link loop ends, judged by the last link read, which the user owns
// (0092-MADR SL1). The links lie in a registered role directory and lead out
// of gobble's folders, so none gets a chown (SL2, SL4); TestExplainLinkScope
// and TestExplainLinkScopeRealLinks cover the links inside them.
func TestExplainFollowsSymlink(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("running as root: root owns the links too, so a target's owner cannot be told from the link's")
	}
	target := rootOwnedFile(t)
	dir := t.TempDir()
	withRoleDirs(t, dir)
	link := func(name, dest string) string {
		p := filepath.Join(dir, name)
		if err := os.Symlink(dest, p); err != nil {
			t.Fatalf("FAIL setup: symlink %s -> %s: %v", p, dest, err)
		}
		return p
	}
	direct := link("auth.json", target)
	_ = link("chain-b", target)
	chain := link("history", "chain-b")
	absent := filepath.Join(filepath.Dir(target), "gobble-0092-absent")
	dangling := link("kept.json", absent)
	absentDir, err := filepath.EvalSymlinks(filepath.Dir(target))
	if err != nil {
		t.Fatalf("FAIL setup: resolve %s: %v", filepath.Dir(target), err)
	}
	for _, c := range []struct{ name, path, ownerOf, cause string }{
		{"absolute-link", direct, target, "it links to " + target + ", which is owned by root, not by you"},
		{"relative-chain", chain, target, "it links to " + target + ", which is owned by root, not by you"},
		{"dangling-link", dangling, absentDir, "it links to " + absent + "; " + absentDir + " is owned by root, not by you"},
	} {
		t.Run(c.name, func(t *testing.T) {
			err := Explain(c.path, Read, denied(c.path))
			e, ok := errors.AsType[*Error](err)
			if !ok || e.Cause != CauseOwner || e.Owner != "root" || e.OwnerOf != c.ownerOf {
				t.Fatalf("FAIL %s: Explain: %#v, want CauseOwner root read at %s", c.name, err, c.ownerOf)
			}
			// Every target here is a system path, outside gobble's folders
			// (the registered role directory that holds the link), so the
			// message names no command (0092-MADR SL2).
			wantIn(t, c.name, err.Error(), "cannot read "+c.path+": access denied: "+c.cause, outsideLinkFix)
			wantNotIn(t, c.name, err.Error(), "chown", "sudo", "--fix", "administrator", "doctor")
			if e.Fix != outsideLinkFix {
				t.Errorf("FAIL %s: fix %q, want %q", c.name, e.Fix, outsideLinkFix)
			}
		})
	}
	t.Run("link-loop", func(t *testing.T) {
		loop := link("loop-a", "loop-b")
		_ = link("loop-b", "loop-a")
		err := Explain(loop, Read, denied(loop))
		if e, ok := errors.AsType[*Error](err); !ok || e.Cause != CauseDenied {
			t.Fatalf("FAIL link-loop: Explain: %#v, want CauseDenied (the last link read is the user's)", err)
		}
	})
}

// SL5: a ".." after a component that is a link is taken as the system takes
// it. A link inside the role directory to a directory of the system's, with
// a leaf link "a/../<file>" through it, is read at the system's file, owned
// by root, and gets no command; the path "<role>/a/../<file>" itself is the
// system's file, outside every role directory, and gets no command; through
// a folder link inside the role directory, the one-entry chown names the
// resolved path (0092-MADR SL5).
func TestExplainDotDotThroughLink(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("running as root: root owns the links too, so a target's owner cannot be told from the link's")
	}
	target := rootOwnedFile(t)
	sysDir := filepath.Dir(target)
	entries, err := os.ReadDir(sysDir)
	if err != nil {
		t.Fatalf("FAIL setup: read %s: %v", sysDir, err)
	}
	sub := ""
	for _, en := range entries {
		if en.IsDir() {
			sub = filepath.Join(sysDir, en.Name())
			break
		}
	}
	if sub == "" {
		t.Fatalf("FAIL setup: no directory in %s", sysDir)
	}
	role := filepath.Join(t.TempDir(), "role")
	if err := os.MkdirAll(filepath.Join(role, "data", "inner"), 0o700); err != nil {
		t.Fatalf("FAIL setup: %v", err)
	}
	if err := os.WriteFile(filepath.Join(role, "data", "kept.json"), nil, 0o600); err != nil {
		t.Fatalf("FAIL setup: %v", err)
	}
	link := func(dest, name string) string {
		p := filepath.Join(role, name)
		if err := os.Symlink(dest, p); err != nil {
			t.Fatalf("FAIL setup: symlink %s -> %s: %v", p, dest, err)
		}
		return p
	}
	link(sub, "a")
	dd := link("a/../"+filepath.Base(target), "dd")
	link(filepath.Join(role, "data", "inner"), "b")
	dd2 := link("b/../kept.json", "dd2")
	withRoleDirs(t, role)
	sysFile := mustResolve(t, target)
	t.Run("link-dotdot-through-folder-link", func(t *testing.T) {
		err := Explain(dd, Read, denied(dd))
		e, ok := errors.AsType[*Error](err)
		if !ok || e.Cause != CauseOwner || e.Owner != "root" || e.OwnerOf != sysFile {
			t.Fatalf("FAIL link-dotdot-through-folder-link: Explain: %#v, want CauseOwner root read at %s", err, sysFile)
		}
		if e.Fix != outsideLinkFix {
			t.Errorf("FAIL link-dotdot-through-folder-link: fix %q, want %q", e.Fix, outsideLinkFix)
		}
		wantNotIn(t, "link-dotdot-through-folder-link", err.Error(), "chown", "sudo", "doctor")
	})
	t.Run("path-dotdot-through-folder-link", func(t *testing.T) {
		p := role + "/a/../" + filepath.Base(target)
		err := Explain(p, Read, denied(p))
		e, ok := errors.AsType[*Error](err)
		if !ok || e.Cause != CauseOwner || e.Owner != "root" {
			t.Fatalf("FAIL path-dotdot-through-folder-link: Explain: %#v, want CauseOwner root", err)
		}
		if want := outsidePathFix(p); e.Fix != want {
			t.Errorf("FAIL path-dotdot-through-folder-link: fix %q, want %q", e.Fix, want)
		}
		wantNotIn(t, "path-dotdot-through-folder-link", err.Error(), "chown", "sudo", "doctor")
	})
	t.Run("link-dotdot-inside", func(t *testing.T) {
		withRootOwner(t)
		err := Explain(dd2, Read, denied(dd2))
		e, ok := errors.AsType[*Error](err)
		if !ok || e.Cause != CauseOwner {
			t.Fatalf("FAIL link-dotdot-inside: Explain: %#v, want CauseOwner", err)
		}
		want := `run sudo chown ` + shellWord(userName()) + ` ` + shellQuote(mustResolve(t, filepath.Join(role, "data", "kept.json"))) +
			`, then "gobble doctor permissions" to check`
		if e.Fix != want {
			t.Errorf("FAIL link-dotdot-inside: fix\n got %s\nwant %s", e.Fix, want)
		}
	})
}

// withRootOwner keeps the real owner lookup, so links are followed on the
// disk, and reports each owner it reads as root's: a root-owned file inside
// a temporary directory needs root to make. The resolution stays the real
// one (0092-MADR SL3).
func withRootOwner(t *testing.T) {
	t.Helper()
	old := inspect
	inspect = func(p string) facts {
		f := inspectPath(p)
		if f.ownerKnown {
			f.owner, f.ownerIsUser = "root", false
		}
		return f
	}
	t.Cleanup(func() { inspect = old })
}

// SL3, SL4: real links on a temporary directory. A folder link inside the
// role directory that points outside, with a leaf link through it, direct or
// dangling, gets no command; one that points to another path inside gets the
// chown of the resolved path. The role directory is registered through a
// symlink to it (and on macOS the temporary directory is itself under /var,
// a link to /private/var), so the inside cases hold only when both sides are
// resolved. A link loop cannot be resolved and gets no command; nor does a
// path through a folder link that leads nowhere; a path below a directory the
// user may not search is still held; with no role directory registered
// nothing gets a command (0092-MADR SL3, SL4).
func TestExplainLinkScopeRealLinks(t *testing.T) {
	base := t.TempDir()
	mkdir := func(p string) {
		if err := os.MkdirAll(p, 0o700); err != nil {
			t.Fatalf("FAIL setup: mkdir %s: %v", p, err)
		}
	}
	file := func(p string) {
		if err := os.WriteFile(p, nil, 0o600); err != nil {
			t.Fatalf("FAIL setup: write %s: %v", p, err)
		}
	}
	link := func(dest, p string) {
		if err := os.Symlink(dest, p); err != nil {
			t.Fatalf("FAIL setup: symlink %s -> %s: %v", p, dest, err)
		}
	}
	roleReal, alias, outside := filepath.Join(base, "role.real"), filepath.Join(base, "role"), filepath.Join(base, "outside")
	mkdir(filepath.Join(roleReal, "data"))
	mkdir(filepath.Join(roleReal, "catalog"))
	mkdir(filepath.Join(outside, "ssh"))
	file(filepath.Join(outside, "hosts"))
	file(filepath.Join(roleReal, "data", "kept.json"))
	file(filepath.Join(roleReal, "secret.json"))
	file(filepath.Join(roleReal, "catalog", "list.json"))
	link("role.real", alias)
	link(outside, filepath.Join(roleReal, "sub"))
	link("sub/hosts", filepath.Join(roleReal, "auth.json"))
	link("sub/ssh/gone", filepath.Join(roleReal, "history"))
	link("data", filepath.Join(roleReal, "inner"))
	link("inner/kept.json", filepath.Join(roleReal, "kept.json"))
	link("inner/gone", filepath.Join(roleReal, "models.json"))
	link("secret.json", filepath.Join(roleReal, "token.json"))
	link("loop-b", filepath.Join(roleReal, "loop-a"))
	link("loop-a", filepath.Join(roleReal, "loop-b"))
	link(filepath.Join(base, "nowhere"), filepath.Join(roleReal, "dead"))
	// A directory the user may not search, as `sudo gobble` leaves a
	// root-owned 0o700 one: the held check walks past it (SL4).
	mkdir(filepath.Join(roleReal, "locked", "x"))
	if err := os.Chmod(filepath.Join(roleReal, "locked"), 0); err != nil {
		t.Fatalf("FAIL setup: chmod: %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(filepath.Join(roleReal, "locked"), 0o700) })
	resolved, err := filepath.EvalSymlinks(roleReal)
	if err != nil {
		t.Fatalf("FAIL setup: resolve %s: %v", roleReal, err)
	}
	chown := func(p string) string {
		return `run sudo chown ` + shellWord(userName()) + ` '` + p + `', then "gobble doctor permissions" to check`
	}
	chownR := func(p string) string {
		return `run sudo chown -R ` + shellWord(userName()) + ` '` + p + `', then "gobble doctor permissions" to check`
	}
	cases := []struct {
		// role is the directory registered, or "" for none; path is the one
		// gobble used; fix is the fix wanted.
		name, role, path, fix string
	}{
		{"folder-link-out-leaf-through-it", alias, filepath.Join(alias, "auth.json"), outsideLinkFix},
		{"folder-link-out-dangling-through-it", alias, filepath.Join(alias, "history"), outsideLinkFix},
		{"folder-link-in-leaf-through-it", alias, filepath.Join(alias, "kept.json"), chown(filepath.Join(resolved, "data", "kept.json"))},
		{"folder-link-in-dangling-through-it", alias, filepath.Join(alias, "models.json"), chown(filepath.Join(resolved, "data"))},
		{"role-dir-through-symlink-link-to-sibling", alias, filepath.Join(alias, "token.json"), chown(filepath.Join(resolved, "secret.json"))},
		{"role-dir-through-symlink-non-link", alias, filepath.Join(alias, "catalog", "list.json"), chownR(resolved)},
		{"non-link-through-folder-link-out", alias, filepath.Join(alias, "sub", "hosts"), outsidePathFix(filepath.Join(alias, "sub", "hosts"))},
		{"link-loop", resolved, filepath.Join(resolved, "loop-a"), outsideLinkFix},
		{"dangling-folder-link-on-the-way", alias, filepath.Join(alias, "dead", "x.json"), outsidePathFix(filepath.Join(alias, "dead", "x.json"))},
		{"unsearchable-dir-inside", alias, filepath.Join(alias, "locked", "x", "y.json"), chownR(resolved)},
		{"no-roles", "", filepath.Join(alias, "token.json"), outsidePathFix(filepath.Join(alias, "token.json"))},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if c.name == "unsearchable-dir-inside" && os.Geteuid() == 0 {
				t.Skip("running as root: mode 000 does not stop root searching a directory")
			}
			withRootOwner(t)
			if c.role == "" {
				withRoleDirs(t)
			} else {
				withRoleDirs(t, c.role)
			}
			err := Explain(c.path, Read, denied(c.path))
			e, ok := errors.AsType[*Error](err)
			if !ok || e.Cause != CauseOwner {
				t.Fatalf("FAIL %s: Explain: %#v, want CauseOwner", c.name, err)
			}
			if e.Fix != c.fix {
				t.Errorf("FAIL %s: fix\n got %s\nwant %s", c.name, e.Fix, c.fix)
			}
			if !strings.HasPrefix(c.fix, "run ") {
				wantNotIn(t, c.name, err.Error(), "chown", "sudo", "doctor")
			}
		})
	}
}
