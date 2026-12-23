//go:build unix

package auth

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// X10l (0092-MADR X10, K1, F12): a refresh lock that cannot be made is D1's
// error for the lock file, its path, the cause and the fix, not a label
// without them. The directory refuses.
func TestLogins_LockRefreshNamesFileAndFix(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("running as root: a mode does not refuse root, so no access-denied error can be made")
	}
	dir := t.TempDir()
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatalf("FAIL setup: %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
	l := Logins{Path: filepath.Join(dir, "auth.json")}
	release, err := l.LockRefresh(t.Context(), "grok")
	if err == nil {
		release()
		t.Fatalf("FAIL lock-fault: the lock was made in a read-only directory")
	}
	lock := l.Path + ".grok.refresh.lock"
	for _, w := range []string{"cannot lock " + lock + ": access denied", `run "gobble doctor permissions --fix"`} {
		if !strings.Contains(err.Error(), w) {
			t.Errorf("FAIL lock-fault: %q not in %q", w, err.Error())
		}
	}
}

// K6s: clients.json, host-id and the auth.json backup, the files secured one
// by one, each name themselves in D1's text, never "auth.json:" for another
// file (0092-MADR K6s, D1). Unix makes the faults by mode, so the test is
// skipped as root.
func TestSecuredFilesNameThemselves(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("running as root: a mode does not refuse root, so no access-denied error can be made")
	}
	const fix = `run "gobble doctor permissions --fix"`
	check := func(name string, err error, wants ...string) {
		t.Helper()
		if err == nil {
			t.Errorf("FAIL %s: no error", name)
			return
		}
		for _, w := range append(wants, fix) {
			if !strings.Contains(err.Error(), w) {
				t.Errorf("FAIL %s: %q not in %q", name, w, err.Error())
			}
		}
		if strings.Contains(err.Error(), "auth.json:") {
			t.Errorf("FAIL %s: %q names auth.json", name, err.Error())
		}
	}
	chmod := func(t *testing.T, p string, mode os.FileMode, back os.FileMode) {
		t.Helper()
		if err := os.Chmod(p, mode); err != nil {
			t.Fatalf("FAIL setup: %v", err)
		}
		t.Cleanup(func() { _ = os.Chmod(p, back) })
	}
	write := func(t *testing.T, p, data string) {
		t.Helper()
		if err := os.WriteFile(p, []byte(data), 0o600); err != nil {
			t.Fatalf("FAIL setup: %v", err)
		}
	}
	t.Run("clients.json-read", func(t *testing.T) {
		p := filepath.Join(t.TempDir(), "clients.json")
		write(t, p, "{}\n")
		chmod(t, p, 0, 0o600)
		_, err := Clients{Path: p}.Load(context.Background(), "grok")
		check("clients.json-read", err, "cannot read "+p+": access denied")
	})
	t.Run("clients.json-write", func(t *testing.T) {
		dir := t.TempDir()
		p := filepath.Join(dir, "clients.json")
		write(t, p, "{}\n")
		write(t, p+".lock", "")
		chmod(t, dir, 0o500, 0o700)
		err := Clients{Path: p}.Save(context.Background(), "grok", ClientRecord{ClientID: "c"})
		check("clients.json-write", err, "cannot write "+p+": access denied")
	})
	t.Run("host-id-read", func(t *testing.T) {
		dir := t.TempDir()
		p := filepath.Join(dir, hostIDFile)
		write(t, p, "urn:uuid:0\n")
		chmod(t, p, 0, 0o600)
		_, err := HostID(dir)
		check("host-id-read", err, "cannot read "+p+": access denied")
	})
	t.Run("host-id-write", func(t *testing.T) {
		dir := t.TempDir()
		write(t, filepath.Join(dir, hostIDLock), "")
		chmod(t, dir, 0o500, 0o700)
		_, err := HostID(dir)
		check("host-id-write", err, "cannot write "+filepath.Join(dir, hostIDFile)+": access denied")
	})
	t.Run("backup", func(t *testing.T) {
		dir := t.TempDir()
		target := filepath.Join(dir, "auth.json")
		write(t, target, "{}\n")
		chmod(t, dir, 0o500, 0o700)
		at := time.Date(2026, 12, 22, 0, 0, 0, 0, time.UTC)
		_, err := MigrateOptions{Now: func() time.Time { return at }}.backup(target, []byte("{}\n"))
		backup := filepath.Join(dir, "auth.json.bak-20261222T000000Z")
		if err == nil || !strings.Contains(err.Error(), "cannot create "+backup+": access denied") || !strings.Contains(err.Error(), fix) {
			t.Errorf("FAIL backup: %v, want D1's error naming %s", err, backup)
		}
	})
}
