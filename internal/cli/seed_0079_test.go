package cli

import (
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/maccavelli/gobble-cli/acpclient/acptest"
)

// template0079 is the models.json template as it is kept in the source,
// read from beside this file, so a test of the seeded bytes compares them
// with the source and not with the variable the code writes.
func template0079(t *testing.T) []byte {
	t.Helper()
	_, here, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("no caller")
	}
	data, err := os.ReadFile(filepath.Join(filepath.Dir(here), "modelsjson_template.jsonc"))
	if err != nil {
		t.Fatalf("the template: %v", err)
	}
	return data
}

// seededModelsJSON is home's models.json, failing the test when there is
// none.
func seededModelsJSON(t *testing.T, home string) (string, fs.FileInfo) {
	t.Helper()
	path := filepath.Join(home, "models.json")
	fi, err := os.Lstat(path)
	if err != nil {
		t.Fatalf("no models.json: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data), fi
}

// noSeedingLine fails the test when stderr names the seeding of models.json:
// "create <home>/models.json: …", however it is printed. The reader's own
// warnings ("cannot be read", for a directory) are today's and not matched.
func noSeedingLine(t *testing.T, stderr string) {
	t.Helper()
	for line := range strings.SplitSeq(stderr, "\n") {
		if strings.Contains(line, "create ") && strings.Contains(line, "models.json") {
			t.Errorf("stderr names the seeding: %q", line)
		}
	}
}

// agent0079 is a script agent that answers n turns, one per run of -p.
func agent0079(n int) *acptest.ScriptAgent {
	turns := make([]acptest.Turn, n)
	for i := range turns {
		turns[i] = acptest.Turn{Updates: []string{chunk("ok")}}
	}
	return &acptest.ScriptAgent{Turns: turns}
}

// The first run of chat, acp and mcp creates models.json from the template,
// owner-only, beside settings.yaml and whether or not settings.yaml exists;
// the config commands that write settings.yaml do not seed it (0079-MADR J5,
// J6, J9a, J15a, J18).
func TestFirstRunCreatesModelsJSON_0079(t *testing.T) {
	want := string(template0079(t))
	withAgent(t, agent0079(16))
	t.Run("commands", func(t *testing.T) {
		for _, args := range [][]string{{"-p", "hi"}, {"acp"}, {"mcp", "list"}} {
			c := newCfgEnv(t)
			r := c.run(args...)
			if r.code != ExitOK {
				t.Fatalf("%v: exit %d, stderr %q", args, r.code, r.stderr)
			}
			got, fi := seededModelsJSON(t, c.home)
			if got != want {
				t.Fatalf("%v: models.json is not the template:\n%s", args, got)
			}
			if runtime.GOOS != "windows" && fi.Mode().Perm() != 0o600 {
				t.Errorf("%v: mode %v, want 0600", args, fi.Mode().Perm())
			}
			noSeedingLine(t, r.stderr)
		}
	})
	t.Run("settings_present", func(t *testing.T) {
		c := newCfgEnv(t)
		settings := "steeringMode: all\n"
		c.write(c.global(), settings)
		if r := c.run("-p", "hi"); r.code != ExitOK {
			t.Fatalf("exit %d, stderr %q", r.code, r.stderr)
		}
		if got, _ := seededModelsJSON(t, c.home); got != want {
			t.Fatalf("models.json is not the template:\n%s", got)
		}
		if c.read(c.global()) != settings {
			t.Errorf("settings.yaml changed: %q", c.read(c.global()))
		}
	})
	t.Run("config_writers_do_not_seed", func(t *testing.T) {
		c := newCfgEnv(t)
		c.want(c.run("config", "set", "steeringMode", "all"), ExitOK, "", "")
		if _, err := os.Stat(c.global()); err != nil {
			t.Fatalf("settings.yaml was not created: %v", err)
		}
		missing(t, filepath.Join(c.home, "models.json"))
	})
}

// An existing models.json, of any kind, is never touched, and no seeding
// line is printed (0079-MADR J7).
func TestSeedModelsJSONExisting_0079(t *testing.T) {
	withAgent(t, agent0079(16))
	old := time.Now().Add(-time.Hour).Truncate(time.Second)
	check := func(t *testing.T, c *cfgEnv, path string, before fs.FileInfo, body string) {
		t.Helper()
		r := c.run("-p", "hi")
		noSeedingLine(t, r.stderr)
		after, err := os.Lstat(path)
		if err != nil {
			t.Fatalf("gone: %v", err)
		}
		if after.Mode() != before.Mode() || !after.ModTime().Equal(before.ModTime()) {
			t.Errorf("changed: mode %v → %v, mtime %v → %v", before.Mode(), after.Mode(), before.ModTime(), after.ModTime())
		}
		if body != "" || after.Mode().IsRegular() {
			if got := c.read(path); got != body {
				t.Errorf("bytes %q, want %q", got, body)
			}
		}
	}
	regular := func(t *testing.T, body string) {
		c := newCfgEnv(t)
		path := filepath.Join(c.home, "models.json")
		c.write(path, body)
		if err := os.Chmod(path, 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(path, old, old); err != nil {
			t.Fatal(err)
		}
		before, err := os.Lstat(path)
		if err != nil {
			t.Fatal(err)
		}
		check(t, c, path, before, body)
	}
	t.Run("file", func(t *testing.T) {
		regular(t, "{\"providers\": {\"openrouter\": {\"baseUrl\": \"https://x.example/v1\"}}}\n")
	})
	t.Run("empty", func(t *testing.T) { regular(t, "") })
	t.Run("dir", func(t *testing.T) {
		c := newCfgEnv(t)
		path := filepath.Join(c.home, "models.json")
		if err := os.MkdirAll(path, 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(path, old, old); err != nil {
			t.Fatal(err)
		}
		before, err := os.Lstat(path)
		if err != nil {
			t.Fatal(err)
		}
		check(t, c, path, before, "")
		if des, err := os.ReadDir(path); err != nil || len(des) != 0 {
			t.Errorf("the directory holds %v (%v)", des, err)
		}
	})
	link := func(t *testing.T, target string) {
		c := newCfgEnv(t)
		path := filepath.Join(c.home, "models.json")
		if err := os.Symlink(target, path); err != nil {
			t.Skipf("cannot create a symlink here: %v", err)
		}
		before, err := os.Lstat(path)
		if err != nil {
			t.Fatal(err)
		}
		r := c.run("-p", "hi")
		noSeedingLine(t, r.stderr)
		after, err := os.Lstat(path)
		if err != nil || after.Mode()&fs.ModeSymlink == 0 {
			t.Fatalf("no longer a symlink: %v, %v", after, err)
		}
		if got, err := os.Readlink(path); err != nil || got != target || !after.ModTime().Equal(before.ModTime()) {
			t.Errorf("link now %q (%v), want %q unchanged", got, err, target)
		}
		if _, err := os.Stat(target); err == nil {
			if got := c.read(target); got != "{\"providers\": {}}\n" {
				t.Errorf("the target changed: %q", got)
			}
		}
	}
	t.Run("symlink", func(t *testing.T) {
		target := filepath.Join(t.TempDir(), "pi-models.json")
		if err := os.WriteFile(target, []byte("{\"providers\": {}}\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		link(t, target)
	})
	t.Run("dangling", func(t *testing.T) { link(t, filepath.Join(t.TempDir(), "not-yet.json")) })
}

// A seeding failure on an existing install, whose config directory cannot be
// written, prints nothing (0079-MADR J10b); a home whose directories cannot
// be resolved gets no models.json and no line naming it (J12).
func TestSeedModelsJSONQuiet_0079(t *testing.T) {
	withAgent(t, agent0079(16))
	t.Run("readonly_existing_install", func(t *testing.T) {
		c := newCfgEnv(t)
		c.write(c.global(), "steeringMode: all\n")
		// The log directory exists, so the log file can be written while
		// the config directory cannot.
		if err := os.MkdirAll(filepath.Join(c.home, "logs"), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(c.home, 0o500); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if err := os.Chmod(c.home, 0o700); err != nil { //nolint:gosec // G302: a test's own temporary directory
				t.Error(err)
			}
		})
		r := c.run("-p", "hi")
		if r.code != ExitOK {
			t.Fatalf("exit %d, stderr %q", r.code, r.stderr)
		}
		noSeedingLine(t, r.stderr)
		// Where the system enforces the mode (not Windows, not as root),
		// the seed fails, and the failure is in the log file (J10b).
		if runtime.GOOS != "windows" && os.Geteuid() != 0 {
			// D1's text in the record (0092-MADR K5c; 0092-PLAN P3 step 10).
			want := "cannot create " + filepath.Join(c.home, "models.json") + ": "
			if !hasSeedRecord(t, c.home, want) {
				t.Errorf("the log lacks a models.json record with %q:\n%s", want, logOf(t, c.home))
			}
		}
	})
	t.Run("no_dirs", func(t *testing.T) {
		c := newCfgEnv(t)
		t.Setenv("GOBBLE_HOME", "relative")
		r := c.run("-p", "hi")
		noSeedingLine(t, r.stderr)
		missing(t, filepath.Join(c.dir, "relative", "models.json"))
		missing(t, filepath.Join(c.dir, "models.json"))
	})
}

// models.json's readers treat the template, and any file whose providers
// object is empty, as no file (0079-MADR J4, J4a).
func TestModelsJSONTemplateIsNoFile_0079(t *testing.T) {
	tmpl := template0079(t)
	t.Run("loader", func(t *testing.T) {
		e, warnings := modelEnv(t)
		path := filepath.Join(t.TempDir(), "models.json")
		if err := os.WriteFile(path, tmpl, 0o600); err != nil {
			t.Fatal(err)
		}
		mj, err := e.loadModelsJSON(path)
		if mj != nil || err != nil || warnings.String() != "" {
			t.Errorf("the template = %v, %v, warnings %q; want nil, nil and none", mj, err, warnings)
		}
	})
	t.Run("completion", func(t *testing.T) {
		home := t.TempDir()
		t.Setenv("GOBBLE_HOME", home)
		if err := os.WriteFile(filepath.Join(home, "models.json"), tmpl, 0o600); err != nil {
			t.Fatal(err)
		}
		if mj := completionModelsJSON(); mj != nil {
			t.Errorf("completion read the template as %v, want none", mj)
		}
	})
}

// config validate finds nothing in a home holding only the template
// (0079-MADR J4, J4a).
func TestModelsJSONTemplateValidates_0079(t *testing.T) {
	c := newCfgEnv(t)
	c.write(filepath.Join(c.home, "models.json"), string(template0079(t)))
	if r := c.run("config", "validate"); r.code != ExitOK || r.stdout != "" {
		t.Fatalf("validate: exit %d, stdout %q", r.code, r.stdout)
	}
}
