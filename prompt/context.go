package prompt

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/maccavelli/gobble-cli/internal/fsaccess"
	"github.com/maccavelli/gobble-cli/internal/fsx"
)

// File is one context file: its path and its text.
type File struct {
	Path, Content string
}

// Diagnostic is a file gobble found and did not use, and why.
type Diagnostic struct {
	Path, Message string
	// Winner is what a name collision kept in the file's place, or "".
	Winner string
}

// candidates are a directory's context-file names, the first found winning
// (Pi's resource-loader.ts:185).
var candidates = []string{"AGENTS.override.md", "AGENTS.md", "AGENTS.MD", "CLAUDE.md", "CLAUDE.MD"}

// TrustNote is the diagnostic of a project file that loads only for a
// trusted project, logged for each one an untrusted project holds back
// (0005-PLAN F6-1 decision 9).
const TrustNote = "not loaded: the project is not trusted (gobble trust, or /trust)"

// readFile is the context files' reader, and stat their stat; tests replace
// them.
var (
	readFile = os.ReadFile
	stat     = os.Stat
)

// configFault is the diagnostic of a file in the config directory that
// exists and cannot be used: D1's text, the path, the cause and, for a
// permission cause, the fix (0092-MADR K7a, K7b).
func configFault(path, action string, err error) Diagnostic {
	return Diagnostic{Path: path, Message: fsaccess.Explain(path, action, err).Error()}
}

// fromDir is dir's context file, or none: the first candidate that is a
// regular file. One that cannot be read is a diagnostic, and the next is
// tried. In the config directory, config, a candidate that cannot be
// checked, or read, is a diagnostic with D1's text; a project's keeps
// today's (0092-MADR K7a, N2).
func fromDir(dir string, config bool) (File, []Diagnostic, bool) {
	var diags []Diagnostic
	for _, name := range candidates {
		p := filepath.Join(dir, name)
		info, err := stat(p)
		if err != nil && config && !errors.Is(err, fs.ErrNotExist) {
			diags = append(diags, configFault(p, fsaccess.Read, err))
		}
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		b, err := readFile(p)
		if err != nil {
			if config {
				diags = append(diags, configFault(p, fsaccess.Read, err))
			} else {
				diags = append(diags, Diagnostic{Path: p, Message: "could not read: " + err.Error()})
			}
			continue
		}
		return File{Path: p, Content: string(bytes.TrimPrefix(b, []byte("\ufeff")))}, diags, true
	}
	return File{}, diags, false
}

// ContextFiles are the context files for cwd, as Pi's
// loadProjectContextFiles finds them (resource-loader.ts:232-270): the
// config directory's, then each directory's from the filesystem root down
// to cwd, a path seen twice kept once, and the main repository's file left
// out where a nested worktree has its own. No trust is needed. The walk
// stops below a test binary's walk ceiling (fsx.SetWalkCeiling, 0053-MADR
// D1), which no other code sets.
func ContextFiles(configDir, cwd string) ([]File, []Diagnostic) {
	var out []File
	var diags []Diagnostic
	seen := map[string]bool{}
	if configDir != "" {
		f, d, ok := fromDir(configDir, true)
		diags = append(diags, d...)
		if ok {
			out, seen[f.Path] = append(out, f), true
		}
	}
	shadowed := shadowedFile(cwd)
	var ancestors []File
	for dir := filepath.Clean(cwd); ; {
		if fsx.AtWalkCeiling(dir) {
			break
		}
		f, d, ok := fromDir(dir, false)
		diags = append(diags, d...)
		if ok && !seen[f.Path] && (shadowed == "" || canonical(f.Path) != shadowed) {
			ancestors, seen[f.Path] = append([]File{f}, ancestors...), true
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return append(out, ancestors...), diags
}

// canonical is p with its links resolved, or p itself.
func canonical(p string) string {
	if r, err := filepath.EvalSymlinks(p); err == nil {
		return r
	}
	return p
}

// shadowedFile is the main repository's context file that a nested linked
// worktree's own copy shadows, canonical, or "" (Pi's
// findShadowedContextFile, resource-loader.ts:214-230): only for a worktree
// under the main repository's root, whose root is checked out from it.
func shadowedFile(cwd string) string {
	repoDir, commonGitDir, ok := fsx.GitRepo(cwd)
	if !ok {
		return ""
	}
	common := canonical(commonGitDir)
	worktree := canonical(repoDir)
	main := filepath.Dir(common)
	if !strings.HasPrefix(worktree, main+string(filepath.Separator)) {
		return ""
	}
	if canonical(filepath.Join(main, ".git")) != common {
		return ""
	}
	f, _, ok := fromDir(worktree, false)
	if !ok {
		return ""
	}
	return filepath.Join(main, filepath.Base(f.Path))
}

// renderContext is Pi's project context (system-prompt.ts:72-79).
func renderContext(files []File) string {
	parts := []string{"Project-specific instructions and guidelines:"}
	for _, f := range files {
		parts = append(parts, Instruction(f))
	}
	return strings.Join(parts, "\n\n")
}

// Instruction is one context file as the model reads it, Pi's
// <project_instructions> block.
func Instruction(f File) string {
	return `<project_instructions path="` + f.Path + `">` + "\n" + f.Content + "\n</project_instructions>"
}

// Nested are the context files in each directory below cwd, down to the
// one holding path, root-most first (opencode's instructions on read,
// 0005-MADR choice 3). cwd's own, and its ancestors', are already in the
// project context. A path outside cwd has none.
func Nested(cwd, path string) []File {
	cwd = filepath.Clean(cwd)
	rel, err := filepath.Rel(cwd, filepath.Dir(path))
	if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return nil
	}
	var out []File
	dir := cwd
	for part := range strings.SplitSeq(rel, string(filepath.Separator)) {
		dir = filepath.Join(dir, part)
		if f, _, ok := fromDir(dir, false); ok {
			out = append(out, f)
		}
	}
	return out
}

// SystemFiles are SYSTEM.md's and APPEND_SYSTEM.md's texts: a trusted
// project's own copy under .gobble, each winning over the config
// directory's (0005-MADR's row; 0005-PLAN F6-1 decision 8); an untrusted
// project's copies are held back, each with a note (Pi's
// resource-loader.ts:1201-1227; 0005-MADR, amendment of 2026-10-10, item 3).
//
// The config directory's copy that exists and cannot be read is no text,
// gobble's own then used, and a diagnostic with D1's text among waiting's,
// which the session warns of once (0092-MADR K7b).
func SystemFiles(configDir, cwd string, trusted bool) (system, appended string, waiting []Diagnostic) {
	read := func(dir, name string) string {
		if dir == "" {
			return ""
		}
		p := filepath.Join(dir, name)
		b, err := readFile(p)
		if err != nil {
			if !errors.Is(err, fs.ErrNotExist) {
				waiting = append(waiting, configFault(p, fsaccess.Read, err))
			}
			return ""
		}
		return string(bytes.TrimPrefix(b, []byte("\ufeff")))
	}
	system, appended = read(configDir, "SYSTEM.md"), read(configDir, "APPEND_SYSTEM.md")
	for _, f := range []struct {
		name string
		text *string
	}{{"SYSTEM.md", &system}, {"APPEND_SYSTEM.md", &appended}} {
		p := filepath.Join(cwd, ".gobble", f.name)
		if _, err := os.Stat(p); errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if !trusted {
			waiting = append(waiting, Diagnostic{Path: p, Message: TrustNote})
			continue
		}
		if b, err := readFile(p); err == nil {
			*f.text = string(bytes.TrimPrefix(b, []byte("\ufeff")))
		}
	}
	return system, appended, waiting
}
