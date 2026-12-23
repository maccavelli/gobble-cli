package prompt

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The <config> prompt inputs of 0092-MADR (P3, K7a, K7b, K7d): a file of the
// config directory that exists and cannot be used is one diagnostic with
// D1's text, the path and, for a permission cause, the doctor command; a
// project's keeps today's text (N2).

const doctorFix = `run "gobble doctor permissions --fix"`

// refuse makes the seam *seam refuse the path named name, whatever its
// case, in dir with err, until the test ends.
func refuse[T any](t *testing.T, seam *func(string) (T, error), dir, name string, err error) {
	t.Helper()
	old := *seam
	*seam = func(p string) (T, error) {
		if strings.EqualFold(filepath.Base(p), name) && filepath.Dir(p) == dir {
			var zero T
			return zero, &fs.PathError{Op: "open", Path: p, Err: err}
		}
		return old(p)
	}
	t.Cleanup(func() { *seam = old })
}

func wantDiag(t *testing.T, label string, diags []Diagnostic, path string, wants []string, forbids ...string) {
	t.Helper()
	var got []Diagnostic
	for _, d := range diags {
		if d.Path == path {
			got = append(got, d)
		}
	}
	if len(got) != 1 {
		t.Fatalf("FAIL %s: %d diagnostics for %s, want 1: %+v", label, len(got), path, diags)
	}
	for _, w := range wants {
		if !strings.Contains(got[0].Message, w) {
			t.Errorf("FAIL %s: %q not in %q", label, w, got[0].Message)
		}
	}
	for _, f := range forbids {
		if strings.Contains(got[0].Message, f) {
			t.Errorf("FAIL %s: %q in %q", label, f, got[0].Message)
		}
	}
}

// errIO is a cause that is not a permission.
var errIO = errors.New("input/output error")

// K7a: the config directory's context file refused at its stat or its read
// is one diagnostic with D1's text and the doctor command; a cause that is
// not a permission names none; the next candidate still loads; a project's
// file with the same fault keeps today's text (0092-MADR K7a, N2).
func TestConfigContextFileUnreadableFix(t *testing.T) {
	const name = "AGENTS.override.md"
	cases := []struct {
		label   string
		seam    func(t *testing.T, dir string)
		wants   []string
		forbids []string
	}{
		{"read-denied", func(t *testing.T, dir string) { refuse(t, &readFile, dir, name, os.ErrPermission) },
			[]string{": access denied; " + doctorFix}, nil},
		{"stat-denied", func(t *testing.T, dir string) { refuse(t, &stat, dir, name, os.ErrPermission) },
			[]string{": access denied; " + doctorFix}, nil},
		{"stat-not-a-permission", func(t *testing.T, dir string) { refuse(t, &stat, dir, name, errIO) },
			[]string{": input/output error"}, []string{"gobble doctor"}},
	}
	for _, c := range cases {
		t.Run(c.label, func(t *testing.T) {
			cfg, cwd := t.TempDir(), t.TempDir()
			write(t, filepath.Join(cfg, name), "override")
			write(t, filepath.Join(cfg, "CLAUDE.md"), "claude")
			c.seam(t, cfg)
			files, diags := ContextFiles(cfg, cwd)
			if len(files) == 0 || files[0].Content != "claude" {
				t.Errorf("FAIL %s: files %v, want the config directory's CLAUDE.md first", c.label, paths(files))
			}
			p := filepath.Join(cfg, name)
			wantDiag(t, c.label, diags, p, append([]string{"cannot read " + p}, c.wants...), c.forbids...)
		})
	}
	t.Run("project", func(t *testing.T) {
		cfg, cwd := t.TempDir(), t.TempDir()
		write(t, filepath.Join(cwd, name), "project")
		refuse(t, &readFile, cwd, name, os.ErrPermission)
		_, diags := ContextFiles(cfg, cwd)
		wantDiag(t, "project", diags, filepath.Join(cwd, name), []string{"could not read: "}, "gobble doctor", "cannot read ")
	})
}

// K7b: the config directory's SYSTEM.md or APPEND_SYSTEM.md that exists
// and cannot be read: gobble's own text is used, and one diagnostic names
// the path and the doctor command; an absent one gives none (0092-MADR K7b).
func TestConfigSystemFilesUnreadableFix(t *testing.T) {
	for _, name := range []string{"SYSTEM.md", "APPEND_SYSTEM.md"} {
		t.Run(name, func(t *testing.T) {
			cfg := t.TempDir()
			write(t, filepath.Join(cfg, name), "mine")
			refuse(t, &readFile, cfg, name, os.ErrPermission)
			system, appended, waiting := SystemFiles(cfg, t.TempDir(), false)
			if system != "" || appended != "" {
				t.Errorf("FAIL %s: texts %q, %q, want none (gobble's own used)", name, system, appended)
			}
			p := filepath.Join(cfg, name)
			wantDiag(t, name, waiting, p, []string{"cannot read " + p + ": access denied; " + doctorFix})
		})
	}
	t.Run("absent", func(t *testing.T) {
		if _, _, waiting := SystemFiles(t.TempDir(), t.TempDir(), false); len(waiting) != 0 {
			t.Errorf("FAIL absent: diagnostics %+v, want none", waiting)
		}
	})
}
