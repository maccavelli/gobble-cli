package fsaccess

import (
	"errors"
	"path/filepath"
	"testing"
)

// X14, SL1, SL2: a symlink's target that another account owns and that lies
// inside gobble's folders is named, quoted for the shell like the role
// directory, in a chown of that one entry, not a recursive one (0092-MADR
// X14, SL1). The seam gives the target a double quote, a command substitution,
// a semicolon and a single quote.
func TestExplainChownFixShellSafeTarget(t *testing.T) {
	const roleDir = "/home/alice/.local/state/gobble"
	p := roleDir + "/history"
	target := filepath.FromSlash(roleDir + `/g"x $(echo injected); echo injected 'q/history`)
	quoted := filepath.FromSlash(`'` + roleDir + `/g"x $(echo injected); echo injected '\''q/history'`)
	withSeams(t, facts{at: target, target: target, ownerKnown: true, owner: "root"}, "linux", "alice")
	withRoleDirs(t, roleDir)
	err := Explain(p, Read, denied(p))
	e, ok := errors.AsType[*Error](err)
	if !ok || e.Cause != CauseOwner || e.Target != target {
		t.Fatalf("FAIL symlink-target: Explain: %#v, want CauseOwner with the target", err)
	}
	want := `run sudo chown alice ` + quoted + `, then "gobble doctor permissions" to check`
	if e.Fix != want {
		t.Errorf("FAIL symlink-target: fix\n got %s\nwant %s", e.Fix, want)
	}
	wantIn(t, "symlink-target", err.Error(), "it links to "+target+", which is owned by root, not by you")
	wantNotIn(t, "symlink-target", err.Error(), "chown -R")
}

// SL2, SL4: the one-entry chown is suggested only for a path inside gobble's
// folders: a registered role directory holds the link, and the path read. A
// link into a system path, or a dangling link whose parent is outside, names
// no command (0092-MADR SL2). A link no registered role directory holds,
// with none registered or outside them all, names no command either, and the
// text names the link as outside (0092-MADR SL4). The seam's resolution is
// lexical; TestExplainLinkScopeRealLinks resolves real links (SL3).
func TestExplainLinkScope(t *testing.T) {
	const (
		roleDir = "/home/alice/.local/state/gobble"
		outside = "link points outside gobble's folders: remove it, or point it at a path inside them"
	)
	cases := []struct {
		name string
		// roles are the registered role directories; link is the path gobble
		// used; at is the path whose owner was read; target is where the link
		// led. pathOutside is SL4's case: the link itself is outside.
		roles                       []string
		link, at, target            string
		wantFix, wantText, forbidIn []string
		pathOutside                 bool
	}{
		{
			name: "system-path-etc", roles: []string{roleDir},
			link: roleDir + "/auth.json", at: "/etc/passwd", target: "/etc/passwd",
			wantText: []string{"it links to /etc/passwd, which is owned by root, not by you", outside},
			forbidIn: []string{"chown", "sudo", "doctor"},
		},
		{
			name: "system-path-private-etc", roles: []string{roleDir},
			link: roleDir + "/catalog/kept.json", at: "/private/etc", target: "/private/etc/hosts",
			wantText: []string{"it links to /private/etc/hosts; /private/etc is owned by root, not by you", outside},
			forbidIn: []string{"chown", "sudo", "doctor"},
		},
		{
			name: "dangling-parent-outside", roles: []string{roleDir},
			link: roleDir + "/history", at: "/srv/shared", target: "/srv/shared/gone",
			wantText: []string{"it links to /srv/shared/gone; /srv/shared is owned by root, not by you", outside},
			forbidIn: []string{"chown", "sudo", "doctor"},
		},
		{
			name: "parent-of-role-dir-is-outside", roles: []string{roleDir},
			link: roleDir + "/history", at: "/home/alice/.local/state", target: "/home/alice/.local/state/gone",
			wantText: []string{outside}, forbidIn: []string{"chown", "sudo", "doctor"},
		},
		{
			name: "dot-dot-out-of-role-dir", roles: []string{roleDir},
			link: roleDir + "/history", at: "/home/alice/.local/state/gobble/../other", target: "/home/alice/.local/state/gobble/../other",
			wantText: []string{outside}, forbidIn: []string{"chown", "sudo", "doctor"},
		},
		{
			name: "sibling-sharing-the-prefix", roles: []string{roleDir},
			link: roleDir + "/history", at: roleDir + "-evil/real", target: roleDir + "-evil/real",
			wantText: []string{outside}, forbidIn: []string{"chown", "sudo", "doctor"},
		},
		{
			name: "no-roles-link-elsewhere", roles: nil,
			link: "/home/alice/g/auth.json", at: "/etc/passwd", target: "/etc/passwd",
			wantText:    []string{"/home/alice/g/auth.json is outside gobble's folders, so gobble gives no command for it"},
			forbidIn:    []string{"chown", "sudo", "doctor"},
			pathOutside: true,
		},
		{
			// SL4: with no role directory registered, nothing is held, not
			// even a target beside the link (no fallback to its own folder).
			name: "no-roles-link-to-sibling", roles: nil,
			link: "/home/alice/g/auth.json", at: "/home/alice/g/real.json", target: "/home/alice/g/real.json",
			wantText:    []string{"/home/alice/g/auth.json is outside gobble's folders, so gobble gives no command for it"},
			forbidIn:    []string{"chown", "sudo", "doctor"},
			pathOutside: true,
		},
		{
			// SL4: a link no registered role directory holds gets no command,
			// even when its target lies inside one.
			name: "link-outside-role-target-inside", roles: []string{roleDir},
			link: "/home/alice/elsewhere/auth.json", at: roleDir + "/real/auth.json", target: roleDir + "/real/auth.json",
			wantText:    []string{"/home/alice/elsewhere/auth.json is outside gobble's folders, so gobble gives no command for it"},
			forbidIn:    []string{"chown", "sudo", "doctor"},
			pathOutside: true,
		},
		{
			name: "inside-file", roles: []string{roleDir},
			link: roleDir + "/auth.json", at: roleDir + "/real/auth.json", target: roleDir + "/real/auth.json",
			wantFix:  []string{`run sudo chown alice '` + filepath.FromSlash(roleDir+"/real/auth.json") + `', then "gobble doctor permissions" to check`},
			forbidIn: []string{"outside", "chown -R"},
		},
		{
			name: "inside-dangling", roles: []string{roleDir},
			link: roleDir + "/history", at: roleDir + "/sub", target: roleDir + "/sub/gone",
			wantFix:  []string{`run sudo chown alice '` + filepath.FromSlash(roleDir+"/sub") + `', then "gobble doctor permissions" to check`},
			wantText: []string{"it links to " + filepath.FromSlash(roleDir+"/sub/gone") + "; " + filepath.FromSlash(roleDir+"/sub") + " is owned by root"},
			forbidIn: []string{"outside", "chown -R"},
		},
		{
			name: "inside-the-role-dir-itself", roles: []string{roleDir},
			link: roleDir + "/history", at: roleDir, target: roleDir + "/gone",
			wantFix:  []string{`run sudo chown alice '` + filepath.FromSlash(roleDir) + `', then "gobble doctor permissions" to check`},
			forbidIn: []string{"outside", "chown -R"},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			link, at, target := filepath.FromSlash(c.link), filepath.FromSlash(c.at), filepath.FromSlash(c.target)
			withSeams(t, facts{at: at, target: target, ownerKnown: true, owner: "root"}, "linux", "alice")
			roles := make([]string, len(c.roles))
			for i, r := range c.roles {
				roles[i] = filepath.FromSlash(r)
			}
			withRoleDirs(t, roles...)
			err := Explain(link, Read, denied(link))
			e, ok := errors.AsType[*Error](err)
			if !ok || e.Cause != CauseOwner || e.Target != target || e.OwnerOf != at {
				t.Fatalf("FAIL %s: Explain: %#v, want CauseOwner read at %s through the link to %s", c.name, err, at, target)
			}
			var wants []string
			for _, w := range append(append([]string{}, c.wantFix...), c.wantText...) {
				wants = append(wants, filepath.FromSlash(w))
			}
			wantIn(t, c.name, err.Error(), wants...)
			wantNotIn(t, c.name, err.Error(), c.forbidIn...)
			switch {
			case c.pathOutside && e.Fix != outsidePathFix(link):
				t.Errorf("FAIL %s: fix %q, want %q", c.name, e.Fix, outsidePathFix(link))
			case !c.pathOutside && len(c.wantFix) == 0 && e.Fix != outsideLinkFix:
				t.Errorf("FAIL %s: fix %q, want %q", c.name, e.Fix, outsideLinkFix)
			}
		})
	}
}

// SL4: a wrong-owner file that is not a link gets the recursive chown of the
// registered role directory that holds it, and no command when none does:
// with no role directory registered, outside every registered one, or beside
// one under a name that shares its prefix. The text names the path as
// outside gobble's folders (0092-MADR SL4, X12).
func TestExplainOwnerScope(t *testing.T) {
	const roleDir = "/home/alice/.local/state/gobble"
	cases := []struct {
		name, path string
		roles      []string
		inside     bool
	}{
		{name: "no-roles-file", path: "/home/alice/g/auth.json"},
		{name: "registered-file-outside", path: "/srv/other/auth.json", roles: []string{roleDir}},
		{name: "registered-sibling-sharing-the-prefix", path: roleDir + "-evil/auth.json", roles: []string{roleDir}},
		{name: "registered-file-inside", path: roleDir + "/catalog/kept.json", roles: []string{roleDir}, inside: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := filepath.FromSlash(c.path)
			withSeams(t, facts{ownerKnown: true, owner: "root"}, "linux", "alice")
			roles := make([]string, len(c.roles))
			for i, r := range c.roles {
				roles[i] = filepath.FromSlash(r)
			}
			withRoleDirs(t, roles...)
			err := Explain(p, Read, denied(p))
			e, ok := errors.AsType[*Error](err)
			if !ok || e.Cause != CauseOwner || e.Target != "" {
				t.Fatalf("FAIL %s: Explain: %#v, want CauseOwner with no link", c.name, err)
			}
			wantIn(t, c.name, err.Error(), "cannot read "+p+": owned by root, not by you")
			if c.inside {
				if e.Fix != chownFix(roleDir) {
					t.Errorf("FAIL %s: fix\n got %s\nwant %s", c.name, e.Fix, chownFix(roleDir))
				}
				return
			}
			wantIn(t, c.name, err.Error(), p+" is outside gobble's folders, so gobble gives no command for it")
			wantNotIn(t, c.name, err.Error(), "chown", "sudo", "doctor")
			if e.Fix != outsidePathFix(p) {
				t.Errorf("FAIL %s: fix %q, want %q", c.name, e.Fix, outsidePathFix(p))
			}
		})
	}
}
