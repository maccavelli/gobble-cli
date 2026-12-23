//go:build windows

package fsaccess_test

import (
	"encoding/json/jsontext"
	"os"
	"path/filepath"
	"testing"

	"github.com/maccavelli/gobble-cli/internal/config"
	"github.com/maccavelli/gobble-cli/internal/fsaccess"
	"github.com/maccavelli/gobble-cli/permission"
	"github.com/maccavelli/gobble-cli/session"
	"github.com/maccavelli/gobble-cli/session/jsonl"
)

// The real layout's two directories that are not private (0092-PLAN,
// Scope): <tmp>\local\gobble\data and <tmp>\roaming\gobble, under parents
// that are not private, never GOBBLE_HOME.
func realLayout(t *testing.T) (data, cfg string) {
	t.Helper()
	root := t.TempDir()
	data = filepath.Join(root, "local", "gobble", "data")
	cfg = filepath.Join(root, "roaming", "gobble")
	for _, d := range []string{data, cfg} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatalf("FAIL setup: %v", err)
		}
	}
	return data, cfg
}

// adminOwned fails the test, before anything else is asserted, when path is
// not owned by Administrators: the simulated creator did not take (EV1).
func adminOwned(t *testing.T, paths ...string) {
	t.Helper()
	for _, p := range paths {
		if o := fsaccess.OwnerOf(t, p); o.String() != fsaccess.AdminsSID {
			t.Fatalf("FAIL EV1: %s is owned by %s, not Administrators (the simulation did not take)", p, o)
		}
	}
}

func header(id session.ID) session.Header {
	return session.Header{Type: session.TypeHeader, Version: session.Version, ID: id, Timestamp: "2026-12-22T10:00:00.000Z", Cwd: `C:\work`}
}

func userEntry(id, text string) session.Entry {
	return session.Entry{Type: session.TypeMessage, ID: id, Timestamp: "2026-12-22T10:00:01.000Z",
		Message: &session.Message{Role: session.RoleUser, Content: jsontext.Value(`"` + text + `"`), Timestamp: 1}}
}

// K3f: in the default layout a session directory, its .jsonl and its
// .jsonl.lock that an elevated run creates are owned by Administrators, and
// inherit <data>'s entry for the user, so the user's normal run lists,
// opens, reads, appends, locks and creates beside them (0092-MADR K3f; P0
// pass 2, probe 3.6).
func TestSessionUsableAfterElevatedCreate(t *testing.T) {
	data, _ := realLayout(t)
	sessions := filepath.Join(data, "sessions")
	var file string
	fsaccess.AsElevated(t, func() {
		l, err := jsonl.New(sessions, jsonl.Options{}).Create(t.Context(), header("s1"))
		if err == nil {
			err = l.Append(t.Context(), userEntry("e1", "first"))
		}
		if err == nil {
			err = l.Close()
		}
		if err != nil {
			t.Fatalf("FAIL setup: the elevated run's session: %v", err)
		}
		file = jsonl.New(sessions, jsonl.Options{}).PathOf("s1")
	})
	adminOwned(t, filepath.Dir(file), file, file+".lock")
	fsaccess.AsHarness(t, fsaccess.HarnessToken(t), func() {
		s := jsonl.New(sessions, jsonl.Options{Report: func(err error) { t.Errorf("FAIL K3f: reported %v", err) }})
		n := 0
		for _, err := range s.List(t.Context(), session.Filter{}) {
			if err != nil {
				t.Errorf("FAIL K3f: list: %v", err)
			}
			n++
		}
		if n != 1 {
			t.Errorf("FAIL K3f: %d sessions listed, want 1", n)
		}
		l, err := s.Open(t.Context(), "s1")
		if err != nil {
			t.Fatalf("FAIL K3f: open: %v", err)
		}
		if err := l.Append(t.Context(), userEntry("e2", "second")); err != nil {
			t.Errorf("FAIL K3f: append: %v", err)
		}
		if err := l.Close(); err != nil {
			t.Errorf("FAIL K3f: close: %v", err)
		}
		l2, err := s.Create(t.Context(), header("s2"))
		if err == nil {
			err = l2.Append(t.Context(), userEntry("e1", "beside"))
		}
		if err == nil {
			err = l2.Close()
		}
		if err != nil {
			t.Errorf("FAIL K3f: create beside: %v", err)
		}
	})
}

// K5e: settings.yaml with its lock, permissions.json and models.json that an
// elevated run creates in the config directory, which is not private, are
// owned by Administrators and inherit its entry for the user, so the user's
// normal run reads, locks and rewrites them and creates trust.json beside
// them (0092-MADR K5e; P0 pass 2, probe 3.6).
func TestConfigUsableAfterElevatedCreate(t *testing.T) {
	_, cfg := realLayout(t)
	project := t.TempDir() // a project the rules and the trust name
	settings := filepath.Join(cfg, "settings.yaml")
	rules := permission.RuleStore{Path: filepath.Join(cfg, permission.PermissionsFile)}
	models := filepath.Join(cfg, "models.json")
	fsaccess.AsElevated(t, func() {
		if err := config.Init(settings); err != nil {
			t.Fatalf("FAIL setup: the elevated run's settings.yaml: %v", err)
		}
		if _, err := rules.Add(t.Context(), project, permission.Spec{Effect: permission.ModeAllow, Tool: "bash", Pattern: "ls"}); err != nil {
			t.Fatalf("FAIL setup: the elevated run's permissions.json: %v", err)
		}
		if err := os.WriteFile(models, []byte("{}\n"), 0o600); err != nil {
			t.Fatalf("FAIL setup: the elevated run's models.json: %v", err)
		}
	})
	adminOwned(t, settings, settings+".lock", rules.Path, models)
	fsaccess.AsHarness(t, fsaccess.HarnessToken(t), func() {
		if err := config.Set(settings, "shellPath", `C:\bin\sh.exe`); err != nil {
			t.Errorf("FAIL K5e: config set: %v", err)
		}
		if _, err := rules.Load(); err != nil {
			t.Errorf("FAIL K5e: permissions.json: %v", err)
		}
		f, err := os.OpenFile(models, os.O_WRONLY|os.O_APPEND, 0)
		if err == nil {
			_, err = f.WriteString("\n")
			err = joinClose(err, f)
		}
		if err != nil {
			t.Errorf("FAIL K5e: models.json append: %v", err)
		}
		trust := permission.TrustStore{Path: filepath.Join(cfg, permission.TrustFile)}
		if _, err := trust.Save(t.Context(), project, true); err != nil {
			t.Errorf("FAIL K5e: trust.json beside them: %v", err)
		}
	})
}

func joinClose(err error, f *os.File) error {
	if cerr := f.Close(); err == nil {
		return cerr
	}
	return err
}
