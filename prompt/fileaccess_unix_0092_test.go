//go:build unix

package prompt

import (
	"os"
	"path/filepath"
	"testing"
)

// chmodUntilEnd sets path's mode, restored when the test ends.
func chmodUntilEnd(t *testing.T, path string, mode, restore os.FileMode) {
	t.Helper()
	if err := os.Chmod(path, mode); err != nil {
		t.Fatalf("FAIL setup: %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(path, restore) })
}

// K7d: the config directory's prompts/: the directory, an ignore file, a
// template that cannot be read, each one diagnostic with D1's text and the
// doctor command; an entry that cannot be checked for a cause that is not a
// permission names none; the other templates still load; the project's
// prompts keep today's behaviour (0092-MADR K7d, N2).
func TestConfigPromptsUnreadableFix(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("running as root: a mode does not refuse root, so no access-denied error can be made")
	}
	denied := ": access denied; " + doctorFix
	cases := []struct {
		label, path string
		setup       func(t *testing.T, dir string) string
		wants       []string
		forbids     []string
	}{
		{"directory", "", func(t *testing.T, dir string) string {
			chmodUntilEnd(t, dir, 0, 0o700)
			return dir
		}, []string{"cannot list ", denied}, nil},
		{"ignore-file", "", func(t *testing.T, dir string) string {
			p := filepath.Join(dir, ".gitignore")
			write(t, p, "x.md\n")
			chmodUntilEnd(t, p, 0, 0o600)
			return p
		}, []string{"cannot read ", denied}, nil},
		{"template", "", func(t *testing.T, dir string) string {
			p := filepath.Join(dir, "bad.md")
			write(t, p, "bad")
			chmodUntilEnd(t, p, 0, 0o600)
			return p
		}, []string{"cannot read ", denied}, nil},
		{"entry-not-a-permission", "", func(t *testing.T, dir string) string {
			p := filepath.Join(dir, "loop.md")
			if err := os.Symlink("loop.md", p); err != nil {
				t.Fatalf("FAIL setup: %v", err)
			}
			return p
		}, []string{"cannot read "}, []string{"gobble doctor"}},
	}
	for _, c := range cases {
		t.Run(c.label, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "prompts")
			write(t, filepath.Join(dir, "good.md"), "good")
			p := c.setup(t, dir)
			found, diags := LoadTemplateDirs([]TemplateDir{{Dir: dir, Config: true}})
			wantDiag(t, c.label, diags, p, append([]string{"cannot "}, c.wants...), c.forbids...)
			if c.label != "directory" && (len(found) != 1 || found[0].Name != "good") {
				t.Errorf("FAIL %s: templates %+v, want good.md still loaded", c.label, found)
			}
		})
	}
	t.Run("project", func(t *testing.T) {
		dir := filepath.Join(t.TempDir(), ".gobble", "prompts")
		p := filepath.Join(dir, "bad.md")
		write(t, p, "bad")
		chmodUntilEnd(t, p, 0, 0o600)
		_, diags := LoadTemplateDirs([]TemplateDir{{Dir: dir}})
		wantDiag(t, "project", diags, p, []string{"permission denied"}, "gobble doctor", "cannot read ")
		chmodUntilEnd(t, dir, 0, 0o700)
		if _, diags := LoadTemplates([]string{dir}); len(diags) != 0 {
			t.Errorf("FAIL project: an unreadable project directory gave %+v, want nothing, as today", diags)
		}
	})
}
