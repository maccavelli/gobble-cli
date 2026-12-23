//go:build unix

package skill

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// K7c: the config directory's skills/: the directory, an ignore file, a
// subdirectory, a SKILL.md that cannot be read, each one diagnostic with
// D1's text and the doctor command; an entry that cannot be checked for a
// cause that is not a permission names none; the other skills still load;
// the same fault in a project's source keeps today's behaviour (0092-MADR
// K7c, N2). Unix makes the faults by mode, so the test is skipped as root.
func TestConfigSkillsUnreadableFix(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("running as root: a mode does not refuse root, so no access-denied error can be made")
	}
	const denied = `: access denied; run "gobble doctor permissions --fix"`
	chmod := func(t *testing.T, p string, mode, restore os.FileMode) {
		t.Helper()
		if err := os.Chmod(p, mode); err != nil {
			t.Fatalf("FAIL setup: %v", err)
		}
		t.Cleanup(func() { _ = os.Chmod(p, restore) })
	}
	cases := []struct {
		label   string
		setup   func(t *testing.T, dir string) string
		wants   []string
		forbids []string
	}{
		{"directory", func(t *testing.T, dir string) string { chmod(t, dir, 0, 0o700); return dir },
			[]string{"cannot list ", denied}, nil},
		{"ignore-file", func(t *testing.T, dir string) string {
			p := filepath.Join(dir, ".gitignore")
			writeFile(t, p, "x\n")
			chmod(t, p, 0, 0o600)
			return p
		}, []string{"cannot read ", denied}, nil},
		{"subdirectory", func(t *testing.T, dir string) string {
			p := filepath.Join(dir, "sub")
			writeFile(t, filepath.Join(p, "SKILL.md"), "---\ndescription: d\n---\n")
			chmod(t, p, 0, 0o700)
			return p
		}, []string{"cannot list ", denied}, nil},
		{"skill-md", func(t *testing.T, dir string) string {
			p := filepath.Join(dir, "bad", "SKILL.md")
			writeFile(t, p, "---\ndescription: d\n---\n")
			chmod(t, p, 0, 0o600)
			return p
		}, []string{"cannot read ", denied}, nil},
		{"entry-not-a-permission", func(t *testing.T, dir string) string {
			p := filepath.Join(dir, "loop")
			if err := os.Symlink("loop", p); err != nil {
				t.Fatalf("FAIL setup: %v", err)
			}
			return p
		}, []string{"cannot read "}, []string{"gobble doctor"}},
	}
	for _, c := range cases {
		t.Run(c.label, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "skills")
			writeFile(t, filepath.Join(dir, "good", "SKILL.md"), "---\ndescription: good\n---\n")
			p := c.setup(t, dir)
			found, diags := Load([]Source{{Dir: dir, Config: true}})
			var mine []Diagnostic
			for _, d := range diags {
				if d.Path == p {
					mine = append(mine, d)
				}
			}
			if len(mine) != 1 {
				t.Fatalf("FAIL %s: %d diagnostics for %s, want 1: %+v", c.label, len(mine), p, diags)
			}
			for _, w := range c.wants {
				if !strings.Contains(mine[0].Message, w) {
					t.Errorf("FAIL %s: %q not in %q", c.label, w, mine[0].Message)
				}
			}
			for _, f := range c.forbids {
				if strings.Contains(mine[0].Message, f) {
					t.Errorf("FAIL %s: %q in %q", c.label, f, mine[0].Message)
				}
			}
			if c.label != "directory" && (len(found) != 1 || found[0].Name != "good") {
				t.Errorf("FAIL %s: skills %v, want good still loaded", c.label, names(found))
			}
		})
	}
	t.Run("project", func(t *testing.T) {
		dir := filepath.Join(t.TempDir(), ".gobble", "skills")
		p := filepath.Join(dir, "bad", "SKILL.md")
		writeFile(t, p, "---\ndescription: d\n---\n")
		chmod(t, p, 0, 0o600)
		_, diags := Load([]Source{{Dir: dir}})
		if len(diags) != 1 || !strings.Contains(diags[0].Message, "permission denied") ||
			strings.Contains(diags[0].Message, "gobble doctor") || strings.Contains(diags[0].Message, "cannot read ") {
			t.Errorf("FAIL project: %+v, want today's one diagnostic, the system's text", diags)
		}
		chmod(t, dir, 0, 0o700)
		if _, diags := Load([]Source{{Dir: dir}}); len(diags) != 0 {
			t.Errorf("FAIL project: an unreadable project directory gave %+v, want nothing, as today", diags)
		}
	})
}
