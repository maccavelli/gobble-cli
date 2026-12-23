package jsonl

import (
	"path/filepath"
	"runtime"
	"testing"

	"github.com/maccavelli/gobble-cli/session"
)

// K3b-g: the store lists its sessions by reading directories, not by a
// pattern built from its path, so a store directory whose name holds `[`,
// `*` or `?` is listed literally, as a name and not as a pattern. filepath.Glob,
// which the store used before, read such a path as a pattern and found nothing
// (0092-PLAN P3, pass 2; 0092-MADR K3b-g).
func TestStoreDirWithPatternCharactersListedLiterally(t *testing.T) {
	names := []string{"sessions[1]"}
	if runtime.GOOS != "windows" { // Windows file names cannot hold * or ?
		names = append(names, "sessions*", "sessions?", "[a-z]*sessions")
	}
	for _, name := range names {
		for _, flat := range []bool{false, true} {
			label := name + map[bool]string{false: "", true: "/flat"}[flat]
			t.Run(label, func(t *testing.T) {
				dir := filepath.Join(t.TempDir(), name)
				s := New(dir, Options{Flat: flat})
				if err := create(t, s, "s1", "/a").Close(); err != nil {
					t.Fatalf("FAIL setup: %v", err)
				}
				if n := countList(t, s, session.Filter{}); n != 1 {
					t.Errorf("FAIL list: %d sessions listed in %q, want 1", n, dir)
				}
				l, err := s.Open(t.Context(), "s1")
				if err != nil {
					t.Fatalf("FAIL find: Open(s1) in %q = %v, want the session", dir, err)
				}
				if err := l.Close(); err != nil {
					t.Errorf("FAIL close: %v", err)
				}
			})
		}
	}
}
