package fsx

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/maccavelli/gobble-cli/internal/testwait"
)

// noTemps fails the test when dir holds a temporary file of CreateNew's.
func noTemps(t *testing.T, dir string) {
	t.Helper()
	des, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, de := range des {
		if strings.HasSuffix(de.Name(), ".tmp") {
			t.Errorf("temporary file left: %s", de.Name())
		}
	}
}

// CreateNew creates a new file with the bytes and mode asked; an existing
// file, directory, symlink or dangling symlink gives fs.ErrExist and is
// left as it is; a file that appears between the write and the link is
// kept; no temporary file is left on any path (0079-MADR J7, J8, J8a).
func TestCreateNew_0079(t *testing.T) {
	data := []byte("// t\n{\"providers\": {}}\n")
	t.Run("new", func(t *testing.T) {
		dir := t.TempDir()
		p := filepath.Join(dir, "models.json")
		if err := CreateNew(p, data, 0o600); err != nil {
			t.Fatal(err)
		}
		got, err := os.ReadFile(p)
		if err != nil || string(got) != string(data) {
			t.Fatalf("read %q, %v", got, err)
		}
		if fi, err := os.Stat(p); err != nil || (runtime.GOOS != "windows" && fi.Mode().Perm() != 0o600) {
			t.Errorf("mode %v, %v; want 0600", fi.Mode(), err)
		}
		noTemps(t, dir)
	})
	exists := func(t *testing.T, make func(p string)) {
		t.Helper()
		dir := t.TempDir()
		p := filepath.Join(dir, "models.json")
		make(p)
		before, err := os.Lstat(p)
		if err != nil {
			t.Fatal(err)
		}
		if err := CreateNew(p, data, 0o600); !errors.Is(err, fs.ErrExist) {
			t.Fatalf("err %v, want fs.ErrExist", err)
		}
		after, err := os.Lstat(p)
		if err != nil || after.Mode() != before.Mode() || after.Size() != before.Size() || !after.ModTime().Equal(before.ModTime()) {
			t.Errorf("changed: %v → %v (%v)", before, after, err)
		}
		noTemps(t, dir)
	}
	t.Run("file", func(t *testing.T) {
		exists(t, func(p string) {
			if err := os.WriteFile(p, []byte("mine"), 0o644); err != nil { //nolint:gosec // G306: a test's own file
				t.Fatal(err)
			}
		})
	})
	t.Run("dir", func(t *testing.T) {
		exists(t, func(p string) {
			if err := os.Mkdir(p, 0o750); err != nil {
				t.Fatal(err)
			}
		})
	})
	t.Run("symlink", func(t *testing.T) {
		target := filepath.Join(t.TempDir(), "target")
		if err := os.WriteFile(target, []byte("theirs"), 0o600); err != nil {
			t.Fatal(err)
		}
		exists(t, func(p string) { symlink(t, target, p) })
	})
	t.Run("dangling", func(t *testing.T) {
		exists(t, func(p string) { symlink(t, filepath.Join(t.TempDir(), "absent"), p) })
	})
	t.Run("appears_before_link", func(t *testing.T) {
		dir := t.TempDir()
		p := filepath.Join(dir, "models.json")
		t.Cleanup(SetBeforeLink(func() {
			if err := os.WriteFile(p, []byte("other"), 0o600); err != nil {
				t.Error(err)
			}
		}))
		if err := CreateNew(p, data, 0o600); !errors.Is(err, fs.ErrExist) {
			t.Fatalf("err %v, want fs.ErrExist", err)
		}
		if got, err := os.ReadFile(p); err != nil || string(got) != "other" {
			t.Errorf("read %q, %v; want the other file's", got, err)
		}
		noTemps(t, dir)
	})
	t.Run("creates_dir", func(t *testing.T) {
		p := filepath.Join(t.TempDir(), "absent", "models.json")
		if err := CreateNew(p, data, 0o600); err != nil {
			t.Fatal(err)
		}
		if got, err := os.ReadFile(p); err != nil || string(got) != string(data) {
			t.Fatalf("read %q, %v", got, err)
		}
	})
	t.Run("dir_fails", func(t *testing.T) {
		dir := t.TempDir()
		blocker := filepath.Join(dir, "file")
		if err := os.WriteFile(blocker, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		if err := CreateNew(filepath.Join(blocker, "models.json"), data, 0o600); err == nil || errors.Is(err, fs.ErrExist) {
			t.Fatalf("err %v, want a failure that is not fs.ErrExist", err)
		}
		noTemps(t, dir)
	})
}

// CreateNew's removal of its temporary file: a removal that keeps failing
// after the link leaves the create succeeded, the file there and the error
// wrapping ErrTempLeft and naming the temporary file; a transient error is
// retried until it clears (0079-PLAN build pass 2, review item 3).
func TestCreateNewTempRemoval_0079(t *testing.T) {
	data := []byte("// t\n{\"providers\": {}}\n")
	t.Run("temp_left", func(t *testing.T) {
		denied := errors.New("planted: access is denied")
		t.Cleanup(SetRemoveTemp(func(string) error { return denied }, func(error) bool { return false }))
		p := filepath.Join(t.TempDir(), "models.json")
		err := CreateNew(p, data, 0o600)
		if !errors.Is(err, ErrTempLeft) || !errors.Is(err, denied) || !strings.Contains(err.Error(), ".models.json.gobble-") {
			t.Fatalf("err %v, want ErrTempLeft naming the temporary file", err)
		}
		if got, rerr := os.ReadFile(p); rerr != nil || string(got) != string(data) {
			t.Fatalf("read %q, %v; want the created file", got, rerr)
		}
	})
	t.Run("transient_retried", func(t *testing.T) {
		busy := errors.New("planted: in use")
		calls := 0
		t.Cleanup(SetRemoveTemp(func(name string) error {
			calls++
			if calls < 3 {
				return busy
			}
			return os.Remove(name)
		}, func(err error) bool { return errors.Is(err, busy) }))
		dir := t.TempDir()
		if err := CreateNew(filepath.Join(dir, "models.json"), data, 0o600); err != nil {
			t.Fatalf("err %v, want nil after the retries", err)
		}
		if calls != 3 {
			t.Errorf("%d removals, want 3", calls)
		}
		noTemps(t, dir)
	})
	// A transient error that never clears is retried only until the window
	// passes, then the create reports ErrTempLeft (0079-MADR J8b). It runs in
	// a synctest bubble (0095-MADR T1, R25): the retry sleeps are virtual, so
	// the retries are exact. With a 50 ms window the pauses are 1, 2, 4, 8,
	// 16 and 32 ms, 63 ms in all, and the removal is tried 7 times, the last
	// at 63 ms, the first attempt past the window. A window that did not
	// bound the loop would never let it end, and the hang guard would name
	// the wait. The guard is made before the bubble (0095-MADR R41 (6)).
	t.Run("transient_forever", func(t *testing.T) {
		old := renameWindow
		renameWindow = 50 * time.Millisecond
		t.Cleanup(func() { renameWindow = old })
		busy := errors.New("planted: in use for ever")
		var calls atomic.Int32
		p := filepath.Join(t.TempDir(), "models.json")
		g := testwait.New(t)
		synctest.Test(t, func(t *testing.T) {
			// The removal stub is set inside the bubble so that it can see
			// the bubble's test end: a CreateNew the hang guard has given up
			// on (a window that bounded nothing) is let go, by a removal
			// that succeeds, and does not keep the bubble alive for ever.
			t.Cleanup(SetRemoveTemp(func(string) error {
				calls.Add(1)
				if t.Context().Err() != nil {
					return fs.ErrNotExist // gone: the loop counts that as removed
				}
				return busy
			}, func(err error) bool { return errors.Is(err, busy) }))
			done := make(chan error, 1)
			start := time.Now()
			go func() { done <- CreateNew(p, data, 0o600) }()
			err := g.For(t, "CreateNew to stop retrying the removal", done)
			if elapsed := time.Since(start); elapsed != 63*time.Millisecond {
				t.Errorf("returned after %v of virtual time, want 63ms: the pauses up to the first attempt past the 50 ms window", elapsed)
			}
			if !errors.Is(err, ErrTempLeft) || !errors.Is(err, busy) {
				t.Errorf("err %v, want ErrTempLeft wrapping the transient error", err)
			}
			if n := calls.Load(); n != 7 {
				t.Errorf("%d removals, want 7", n)
			}
		})
	})
}
