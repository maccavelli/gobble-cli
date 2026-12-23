//go:build unix

package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The global settings rows of 0092-MADR (P3): settings.yaml gobble cannot
// read, lock or create is named with its path, the cause and the doctor
// command. Unix makes the faults by mode, so each test is skipped as root.

const doctorFix = `run "gobble doctor permissions --fix"`

func notRoot(t *testing.T) {
	t.Helper()
	if os.Geteuid() == 0 {
		t.Skip("running as root: a mode does not refuse root, so no access-denied error can be made")
	}
}

func modeUntilEnd(t *testing.T, path string, mode, restore os.FileMode) {
	t.Helper()
	if err := os.Chmod(path, mode); err != nil {
		t.Fatalf("FAIL setup: %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(path, restore) })
}

func wantText(t *testing.T, label, got string, wants ...string) {
	t.Helper()
	for _, w := range wants {
		if !strings.Contains(got, w) {
			t.Errorf("FAIL %s: %q not in %q", label, w, got)
		}
	}
}

// K5b: a settings.yaml that exists and cannot be read is an error
// diagnostic with D1's text: the path, the cause and the doctor command
// (0092-MADR K5b).
func TestSettingsUnreadableDiagnosticFix(t *testing.T) {
	notRoot(t)
	file := filepath.Join(t.TempDir(), "settings.yaml")
	if err := os.WriteFile(file, []byte("theme: dark\n"), 0o600); err != nil {
		t.Fatalf("FAIL setup: %v", err)
	}
	modeUntilEnd(t, file, 0, 0o600)
	_, ds := readLayer(file, LayerGlobal)
	if len(ds) != 1 || ds[0].Severity != SeverityError {
		t.Fatalf("FAIL diagnostic: %+v, want one error", ds)
	}
	wantText(t, "diagnostic", ds[0].Text, "cannot read "+file+": access denied; "+doctorFix)
}

// K5c: gobble config set on a settings.yaml it cannot lock, read or write,
// or whose directory it cannot create, fails with D1's error naming that
// path and the doctor command (0092-MADR K5c, L3).
func TestConfigSetDeniedNamesFix(t *testing.T) {
	notRoot(t)
	t.Run("lock", func(t *testing.T) {
		dir := t.TempDir()
		file := filepath.Join(dir, "settings.yaml")
		if err := Init(file); err != nil {
			t.Fatalf("FAIL setup: %v", err)
		}
		if err := os.Remove(file + ".lock"); err != nil {
			t.Fatalf("FAIL setup: %v", err)
		}
		modeUntilEnd(t, dir, 0o500, 0o700)
		wantText(t, "lock", errText(Set(file, "shellPath", "/bin/sh")), "cannot lock "+file+".lock: access denied; "+doctorFix)
	})
	t.Run("write", func(t *testing.T) {
		dir := t.TempDir()
		file := filepath.Join(dir, "settings.yaml")
		if err := Init(file); err != nil {
			t.Fatalf("FAIL setup: %v", err)
		}
		modeUntilEnd(t, dir, 0o500, 0o700)
		wantText(t, "write", errText(Set(file, "shellPath", "/bin/sh")), "cannot write "+file+": access denied; "+doctorFix)
	})
	t.Run("read", func(t *testing.T) {
		file := filepath.Join(t.TempDir(), "settings.yaml")
		if err := Init(file); err != nil {
			t.Fatalf("FAIL setup: %v", err)
		}
		modeUntilEnd(t, file, 0, 0o600)
		wantText(t, "read", errText(Set(file, "shellPath", "/bin/sh")), "cannot read "+file+": access denied; "+doctorFix)
	})
	t.Run("mkdir", func(t *testing.T) {
		parent := t.TempDir()
		modeUntilEnd(t, parent, 0o500, 0o700)
		dir := filepath.Join(parent, "gobble")
		wantText(t, "mkdir", errText(Set(filepath.Join(dir, "settings.yaml"), "shellPath", "/bin/sh")), "cannot create "+dir+": access denied; "+doctorFix)
	})
}

func errText(err error) string {
	if err == nil {
		return "<nil>"
	}
	return err.Error()
}
