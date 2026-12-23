package fsaccess

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

// registered is the role directories SetRoleDirs registered.
func registered() []string {
	roles.Lock()
	defer roles.Unlock()
	return slices.Clone(roles.dirs)
}

// withForeignOwner keeps the system's name and the real resolution, and
// reports every path's owner as owner, not the user: a file another account
// owns needs that account to make.
func withForeignOwner(t *testing.T, owner string) {
	t.Helper()
	old := inspect
	inspect = func(p string) facts { return facts{at: p, ownerKnown: true, owner: owner} }
	t.Cleanup(func() { inspect = old })
}

// mustResolve is p with every symlink on it resolved.
func mustResolve(t *testing.T, p string) string {
	t.Helper()
	r, err := filepath.EvalSymlinks(p)
	if err != nil {
		t.Fatalf("FAIL setup: resolve %s: %v", p, err)
	}
	return r
}

// RG1: SetRoleDirs refuses a role directory that resolves to a system tree
// or a volume root, and registers a normal one. A refused directory holds no
// path, so a fault below it names no command, and the fix says why; a
// normal one still gives the recursive chown of its resolved path on Unix
// (0092-MADR RG1).
func TestSetRoleDirsGuard(t *testing.T) {
	base := t.TempDir()
	normal := filepath.Join(base, "role")
	if err := os.Mkdir(normal, 0o700); err != nil {
		t.Fatalf("FAIL setup: %v", err)
	}
	type tc struct{ name, role, path, why string }
	var cases []tc
	if runtime.GOOS == windowsOS {
		root := filepath.VolumeName(base) + `\`
		sys := os.Getenv("SystemRoot")
		if sys == "" {
			t.Fatalf("FAIL setup: SystemRoot is not set")
		}
		sysRole := filepath.Join(sys, "gobble-0092-absent")
		cases = []tc{
			{"volume-root", root, filepath.Join(root, "gobble-0092-absent", "auth.json"), "the root of a volume"},
			{"system-root", sysRole, filepath.Join(sysRole, "auth.json"), "inside the system folder " + mustResolve(t, sys)},
		}
	} else {
		link := filepath.Join(base, "etc-link")
		if err := os.Symlink("/etc", link); err != nil {
			t.Fatalf("FAIL setup: %v", err)
		}
		etc := mustResolve(t, "/etc")
		cases = []tc{
			{"link-to-etc", link, filepath.Join(link, "gobble-0092-absent"), "inside the system folder " + etc},
			{"root", "/", filepath.Join(normal, "auth.json"), "the root of a volume"},
		}
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			withForeignOwner(t, "root")
			withRoleDirs(t, c.role)
			if got := registered(); len(got) != 0 {
				t.Fatalf("FAIL %s: registered %q, want it refused", c.name, got)
			}
			err := Explain(c.path, Read, denied(c.path))
			e, ok := errors.AsType[*Error](err)
			if !ok || !e.Cause.Permission() {
				t.Fatalf("FAIL %s: Explain: %#v, want a permission cause", c.name, err)
			}
			wantIn(t, c.name, e.Fix, " is in "+c.role+", which resolves to ", c.why,
				"gobble does not take that as one of its folders, so it gives no command for it")
			wantNotIn(t, c.name, err.Error(), "chown", "sudo", "doctor", "--fix")
		})
	}
	t.Run("normal", func(t *testing.T) {
		withForeignOwner(t, "root")
		withRoleDirs(t, normal)
		if got := registered(); !slices.Equal(got, []string{normal}) {
			t.Fatalf("FAIL normal: registered %q, want %q", got, normal)
		}
		p := filepath.Join(normal, "auth.json")
		e, ok := errors.AsType[*Error](Explain(p, Read, denied(p)))
		if !ok {
			t.Fatalf("FAIL normal: Explain did not return an *Error")
		}
		if runtime.GOOS == windowsOS {
			wantIn(t, "normal", e.Fix, doctorFix)
			return
		}
		want := `run sudo chown -R ` + shellWord(currentUser()) + ` ` + shellQuote(mustResolve(t, normal)) + `, then "gobble doctor permissions" to check`
		if e.Fix != want {
			t.Errorf("FAIL normal: fix\n got %s\nwant %s", e.Fix, want)
		}
	})
}

// RG1: CheckRoleDir, the one guard, refuses every tree of DR2's list and a
// path below it, each as it resolves, and a volume root; it allows a sibling
// that shares a tree's name as a prefix and a temporary directory. On Unix a
// directory that cannot be resolved, a link loop, is refused too
// (0092-MADR RG1, DR2).
func TestCheckRoleDirLists(t *testing.T) {
	for _, tree := range systemTrees() {
		for _, d := range []string{tree, filepath.Join(tree, "gobble")} {
			err := CheckRoleDir(d)
			re, ok := errors.AsType[*RoleDirError](err)
			if !ok || !strings.HasPrefix(re.Reason, "inside the system folder ") {
				t.Errorf("FAIL tree %s: CheckRoleDir = %v, want it refused as inside a system folder", d, err)
			}
		}
		if err := CheckRoleDir(tree + "etera"); err != nil {
			t.Errorf("FAIL sibling %setera: CheckRoleDir = %v, want nil", tree, err)
		}
	}
	root := string(filepath.Separator)
	if runtime.GOOS == windowsOS {
		root = filepath.VolumeName(t.TempDir()) + `\`
	}
	if re, ok := errors.AsType[*RoleDirError](CheckRoleDir(root)); !ok || re.Reason != "the root of a volume" {
		t.Errorf("FAIL volume-root %s: want it refused as the root of a volume", root)
	}
	if err := CheckRoleDir(t.TempDir()); err != nil {
		t.Errorf("FAIL temp: CheckRoleDir = %v, want nil", err)
	}
	if runtime.GOOS != windowsOS {
		base := t.TempDir()
		a, b := filepath.Join(base, "loop-a"), filepath.Join(base, "loop-b")
		if err := errors.Join(os.Symlink(b, a), os.Symlink(a, b)); err != nil {
			t.Fatalf("FAIL setup: %v", err)
		}
		if re, ok := errors.AsType[*RoleDirError](CheckRoleDir(a)); !ok || re.Reason != "cannot be resolved" {
			t.Errorf("FAIL loop: want it refused as one that cannot be resolved")
		}
	}
}

// RG2: a registered role directory that is later replaced by a link to a
// system tree holds nothing: the scope check applies the guard to each
// registered directory as it resolves now, so a path below it names no
// command, never the recursive chown of the system tree behind it
// (0092-MADR RG1, RG2). Unix: a directory link on Windows needs a privilege.
func TestSetRoleDirsGuardSwappedLink(t *testing.T) {
	if runtime.GOOS == windowsOS {
		t.Skip("a directory link on Windows needs a privilege; RG1's Windows cases pin the same guard")
	}
	role := filepath.Join(t.TempDir(), "role")
	if err := os.Mkdir(role, 0o700); err != nil {
		t.Fatalf("FAIL setup: %v", err)
	}
	withForeignOwner(t, "root")
	withRoleDirs(t, role)
	if got := registered(); !slices.Equal(got, []string{role}) {
		t.Fatalf("FAIL setup: registered %q, want %q", got, role)
	}
	p := filepath.Join(role, "auth.json")
	// Before the swap the folder holds the path: its recursive chown.
	e, ok := errors.AsType[*Error](Explain(p, Read, denied(p)))
	if !ok {
		t.Fatalf("FAIL setup: Explain did not return an *Error")
	}
	want := `run sudo chown -R ` + shellWord(currentUser()) + ` ` + shellQuote(mustResolve(t, role)) + `, then "gobble doctor permissions" to check`
	if e.Fix != want {
		t.Fatalf("FAIL setup: fix\n got %s\nwant %s", e.Fix, want)
	}
	// The swap: the registered folder is now a link to /etc.
	if err := os.Remove(role); err != nil {
		t.Fatalf("FAIL setup: %v", err)
	}
	if err := os.Symlink("/etc", role); err != nil {
		t.Fatalf("FAIL setup: %v", err)
	}
	err := Explain(p, Read, denied(p))
	if _, ok := errors.AsType[*Error](err); !ok {
		t.Fatalf("FAIL swapped-link: Explain: %#v, want an *Error", err)
	}
	wantNotIn(t, "swapped-link", err.Error(), "chown", "sudo", "doctor", "--fix", mustResolve(t, "/etc"))
}

// RG3: on macOS the data volume, /System/Volumes/Data, which /System holds,
// is where /home and every other firmlink points; a path on it is checked as
// the same entry without the volume's prefix, so a folder there is allowed
// while the data copy of any other system tree, and the volume's root, are
// refused, and /System itself still is. Another system has no such volume. The
// macOS rule through the seams, on any Unix (0092-MADR RG3).
func TestCheckRoleDirDataVolume(t *testing.T) {
	if runtime.GOOS == windowsOS {
		t.Skip("the macOS rule is read on Unix paths")
	}
	const dv = "/System/Volumes/Data"
	cases := []struct {
		name, sys, dir, reason string // reason "" means allowed
	}{
		{"data-volume-home", darwinOS, dv + "/home/gobble", ""},
		{"data-volume-users", darwinOS, dv + "/Users/alice/gobble", ""},
		{"system-library", darwinOS, "/System/Library/gobble", "inside the system folder /System"},
		{"data-volume-library", darwinOS, dv + "/Library/gobble", "inside the system folder /Library"},
		{"data-volume-usr", darwinOS, dv + "/usr/local/gobble", "inside the system folder /usr"},
		{"data-volume-root", darwinOS, dv, "the root of a volume"},
		{"other-system", "linux", dv + "/home/gobble", "inside the system folder /System"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			withSeams(t, facts{}, c.sys, "alice")
			err := CheckRoleDir(c.dir)
			if c.reason == "" {
				if err != nil {
					t.Errorf("FAIL %s: CheckRoleDir(%s) = %v, want it allowed", c.name, c.dir, err)
				}
				return
			}
			if re, ok := errors.AsType[*RoleDirError](err); !ok || re.Reason != c.reason {
				t.Errorf("FAIL %s: CheckRoleDir(%s) = %v, want it refused as %q", c.name, c.dir, err, c.reason)
			}
		})
	}
}

// RG3 on a macOS disk: /home resolves through the firmlink to the data
// volume and a folder under it is allowed and registered; /System/Library, the
// data volume's copies of /Library and of /etc (/private/etc) stay refused
// (0092-MADR RG3).
func TestCheckRoleDirMacDataVolume(t *testing.T) {
	if runtime.GOOS != darwinOS {
		t.Skip("macOS only: the real firmlinks")
	}
	const dv = "/System/Volumes/Data"
	if got := mustResolve(t, "/home"); !strings.HasPrefix(got, dv+"/") {
		t.Fatalf("FAIL setup: /home resolves to %s, want it on %s", got, dv)
	}
	home := "/home/gobble-0092-absent"
	if err := CheckRoleDir(home); err != nil {
		t.Errorf("FAIL mac-home: CheckRoleDir(%s) = %v, want it allowed", home, err)
	}
	withRoleDirs(t, home)
	if got := registered(); !slices.Equal(got, []string{home}) {
		t.Errorf("FAIL mac-home: registered %q, want %q", got, home)
	}
	for _, d := range []string{"/System/Library/gobble-0092-absent", dv + "/Library/gobble-0092-absent", dv + "/private/etc/gobble-0092-absent"} {
		if re, ok := errors.AsType[*RoleDirError](CheckRoleDir(d)); !ok || !strings.HasPrefix(re.Reason, "inside the system folder ") {
			t.Errorf("FAIL mac-refused %s: want it refused as inside a system folder", d)
		}
	}
}

// RG5: macOS file names ignore case, and filepath.EvalSymlinks keeps the
// case it was given, so a system tree spelled in another case is still that
// tree: compared by identity, each is refused as the tree it is, the data
// volume's copy too, and a link to "/PRIVATE/ETC" is refused by SetRoleDirs
// and not registered; /home on the data volume, spelled in another case,
// stays allowed (0092-MADR RG5, amending RG1 and RG3).
func TestCheckRoleDirMacCaseVariants(t *testing.T) {
	if runtime.GOOS != darwinOS {
		t.Skip("macOS only: a file system that ignores case, and the real firmlinks")
	}
	const leaf = "gobble-0092-absent"
	cases := []struct{ name, dir, tree string }{
		{"upper-library", "/LIBRARY/" + leaf, "/Library"},
		{"upper-usr", "/USR/local/" + leaf, "/usr"},
		{"lower-system-library", "/system/library/" + leaf, "/System"},
		{"upper-data-volume-library", "/SYSTEM/Volumes/Data/Library/" + leaf, "/Library"},
		{"upper-private-etc", "/PRIVATE/etc/" + leaf, mustResolve(t, "/etc")},
	}
	for _, c := range cases {
		err := CheckRoleDir(c.dir)
		if re, ok := errors.AsType[*RoleDirError](err); !ok || re.Reason != "inside the system folder "+c.tree {
			t.Errorf("FAIL %s: CheckRoleDir(%s) = %v, want it refused as inside the system folder %s", c.name, c.dir, err, c.tree)
		}
	}
	link := filepath.Join(t.TempDir(), "etc-upper")
	if err := os.Symlink("/PRIVATE/ETC", link); err != nil {
		t.Fatalf("FAIL setup: %v", err)
	}
	if re, ok := errors.AsType[*RoleDirError](CheckRoleDir(link)); !ok || !strings.HasPrefix(re.Reason, "inside the system folder ") {
		t.Errorf("FAIL link-upper-private-etc: CheckRoleDir(%s) = %v, want it refused as inside a system folder", link, re)
	}
	withForeignOwner(t, "root")
	withRoleDirs(t, link)
	if got := registered(); len(got) != 0 {
		t.Errorf("FAIL link-upper-private-etc: registered %q, want it refused", got)
	}
	p := filepath.Join(link, "auth.json")
	wantNotIn(t, "link-upper-private-etc", Explain(p, Read, denied(p)).Error(), "chown", "sudo", "doctor", "--fix")
	for _, home := range []string{"/HOME/" + leaf, "/SYSTEM/Volumes/Data/home/" + leaf} {
		if err := CheckRoleDir(home); err != nil {
			t.Errorf("FAIL upper-home: CheckRoleDir(%s) = %v, want it allowed", home, err)
		}
	}
}

// RG4: systemTrees follows the goos seam, as every system-dependent line of
// explain.go does: as Windows it is the absolute paths its four variables
// name, as any other system the Unix list, whatever the variables say
// (0092-MADR RG4).
func TestSystemTreesFollowTheSeam(t *testing.T) {
	base := t.TempDir()
	var want []string
	for _, v := range windowsSystemVars {
		p := filepath.Join(base, strings.NewReplacer("(", "", ")", "").Replace(v))
		t.Setenv(v, p)
		want = append(want, p)
	}
	withSeams(t, facts{}, windowsOS, "alice")
	if got := systemTrees(); !slices.Equal(got, want) {
		t.Errorf("FAIL as-windows: systemTrees = %q, want %q", got, want)
	}
	goos = "linux"
	if got := systemTrees(); !slices.Equal(got, unixSystemTrees) {
		t.Errorf("FAIL as-linux: systemTrees = %q, want the Unix list %q", got, unixSystemTrees)
	}
}
