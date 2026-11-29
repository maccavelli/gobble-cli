package cli

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// writePrivate syncs the file before the rename and the directory after it;
// a failed file sync removes the temporary file and leaves the target as it
// was; a failed directory sync is returned with the new content in place
// (0077-MADR W2 to W4; the owner's "Sync the file and its folder
// (Recommended)").
func TestWritePrivateSyncs_0077(t *testing.T) {
	setSyncs := func(t *testing.T, file func(*os.File) error, dir func(string) error) {
		t.Helper()
		oldFile, oldDir := syncPrivateFile, syncPrivateDir
		syncPrivateFile, syncPrivateDir = file, dir
		t.Cleanup(func() { syncPrivateFile, syncPrivateDir = oldFile, oldDir })
	}
	read := func(t *testing.T, p string) string {
		t.Helper()
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	entries := func(t *testing.T, dir string) int {
		t.Helper()
		es, err := os.ReadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		return len(es)
	}
	seed := func(t *testing.T) (string, string) {
		t.Helper()
		dir := t.TempDir()
		p := filepath.Join(dir, "recent.json")
		if err := os.WriteFile(p, []byte("old"), 0o600); err != nil {
			t.Fatal(err)
		}
		return dir, p
	}

	t.Run("order", func(t *testing.T) {
		dir, p := seed(t)
		var steps []string
		setSyncs(t, func(f *os.File) error {
			steps = append(steps, "file:"+read(t, p)) // the target is still the old content
			return f.Sync()
		}, func(d string) error {
			if d != dir {
				t.Errorf("directory sync of %s; want %s", d, dir)
			}
			steps = append(steps, "dir:"+read(t, p)) // the rename has happened
			return nil
		})
		if err := writePrivate(p, []byte("new")); err != nil {
			t.Fatal(err)
		}
		if len(steps) != 2 || steps[0] != "file:old" || steps[1] != "dir:new" {
			t.Errorf("steps %q; want [file:old dir:new]", steps)
		}
	})
	t.Run("file_sync_fails", func(t *testing.T) {
		dir, p := seed(t)
		boom := errors.New("file sync failed")
		setSyncs(t, func(*os.File) error { return boom }, func(string) error { t.Error("directory synced after a failed write"); return nil })
		if err := writePrivate(p, []byte("new")); !errors.Is(err, boom) {
			t.Errorf("error %v; want the file sync's", err)
		}
		if got, n := read(t, p), entries(t, dir); got != "old" || n != 1 {
			t.Errorf("target %q, %d entries; want the old content and no temporary file", got, n)
		}
	})
	t.Run("dir_sync_fails", func(t *testing.T) {
		dir, p := seed(t)
		boom := errors.New("directory sync failed")
		setSyncs(t, (*os.File).Sync, func(string) error { return boom })
		if err := writePrivate(p, []byte("new")); !errors.Is(err, boom) {
			t.Errorf("error %v; want the directory sync's", err)
		}
		if got, n := read(t, p), entries(t, dir); got != "new" || n != 1 {
			t.Errorf("target %q, %d entries; want the new content in place", got, n)
		}
	})
}
