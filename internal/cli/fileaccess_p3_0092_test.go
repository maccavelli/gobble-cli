//go:build unix

package cli

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/maccavelli/gobble-cli/internal/cli/editor"
	"github.com/maccavelli/gobble-cli/internal/fsaccess"
	"github.com/maccavelli/gobble-cli/internal/fsaccess/fsaccesstest"
	"github.com/maccavelli/gobble-cli/llm"
	"github.com/maccavelli/gobble-cli/llm/provider"
	"github.com/maccavelli/gobble-cli/mcpclient"
	"github.com/maccavelli/gobble-cli/permission"
)

// The other files' rows of 0092-MADR (P3): history, the kept listings, the
// global config files, models.json's reads and the other state files name
// their path, the cause and, for a permission cause, the doctor command; a
// fault gobble can run without is warned once per path per run on the
// terminal (Q4), and under `gobble acp` in the log alone (X11). Unix makes
// the faults by mode, so each test is skipped as root.

// termEnv is a terminal run's env over a new GOBBLE_HOME: its warnings reach
// stderr, which it returns with the home.
func termEnv(t *testing.T) (e *runEnv, stderr *syncBuffer, home string) {
	t.Helper()
	e, _, stderr = pipeEnv(t)
	e.logs.stderr = stderr
	return e, stderr, os.Getenv("GOBBLE_HOME")
}

// ownedByRoot registers home's role directories and makes every path read
// as owned by root until the test ends; it returns what the fix names: the
// chown of home, resolved.
func ownedByRoot(t *testing.T, home string) []string {
	t.Helper()
	registerRoleDirs()
	restore := fsaccesstest.SetForeignOwner("root")
	t.Cleanup(func() { restore(); fsaccess.SetRoleDirs() })
	r, err := filepath.EvalSymlinks(home)
	if err != nil {
		t.Fatalf("FAIL setup: %v", err)
	}
	return []string{"owned by root, not by you", "run sudo chown -R ", " '" + r + "', then \"gobble doctor permissions\" to check"}
}

// nonEmptyDir makes a directory at path holding one file: a rename onto it
// fails with a cause that is not a permission.
func nonEmptyDir(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(path, 0o700); err != nil {
		t.Fatalf("FAIL setup: %v", err)
	}
	if err := os.WriteFile(filepath.Join(path, "x"), nil, 0o600); err != nil {
		t.Fatalf("FAIL setup: %v", err)
	}
}

// K2b, K2d: a history gobble cannot read: the "no history" warning carries
// D1's text, the path and the doctor command, or for another account's
// file the chown; the session runs without it (0092-MADR K2b, K2d).
func TestHistoryOpenDeniedWarnsWithFix(t *testing.T) {
	notRoot(t)
	for _, owner := range []bool{false, true} {
		name := map[bool]string{false: "denied", true: "owner"}[owner]
		t.Run(name, func(t *testing.T) {
			e, stderr, home := termEnv(t)
			path := filepath.Join(home, "history")
			withAuthFile(t, path, "one\n", 0)
			want := []string{"no history: cannot read " + path + ": access denied; " + doctorFix}
			if owner {
				want = append([]string{"no history: cannot read " + path + ": "}, ownedByRoot(t, home)...)
			}
			if h := (&lineSession{e: e}).history(); h != nil {
				t.Errorf("FAIL %s: a history %T, want none", name, h)
			}
			wantHas(t, name, stderr.String(), want...)
		})
	}
}

// K2c, K2c-r: a history save that fails is warned once per path per run,
// naming the path and the doctor command; a cause that is not a permission
// (the file's place taken by a directory) names no command; the session
// goes on (0092-MADR K2c, K2c-r, X7).
func TestHistorySaveFailureReported(t *testing.T) {
	notRoot(t)
	t.Run("denied", func(t *testing.T) {
		e, stderr, home := termEnv(t)
		h := (&lineSession{e: e}).history()
		if h == nil {
			t.Fatalf("FAIL setup: no history; stderr %q", stderr)
		}
		readOnlyDir(t, home)
		h.Add("one")
		h.Add("two")
		line := "cannot write " + filepath.Join(home, "history") + ": access denied; " + doctorFix
		if n := strings.Count(stderr.String(), line); n != 1 {
			t.Errorf("FAIL denied: %q warned %d times, want once; stderr %q", line, n, stderr)
		}
	})
	t.Run("not-a-permission", func(t *testing.T) {
		e, stderr, home := termEnv(t)
		h := (&lineSession{e: e}).history()
		if h == nil {
			t.Fatalf("FAIL setup: no history; stderr %q", stderr)
		}
		path := filepath.Join(home, "history")
		nonEmptyDir(t, path)
		h.Add("one")
		h.Add("two")
		if n := strings.Count(stderr.String(), "cannot replace "+path+": "); n != 1 {
			t.Errorf("FAIL not-a-permission: warned %d times, want once; stderr %q", n, stderr)
		}
		wantHasNot(t, "not-a-permission", stderr.String(), "gobble doctor")
	})
}

// K4b, K4b-r: a kept listing gobble cannot read is reported once per run
// for the catalog directory, however many providers meet it, with the path
// and the doctor command; nothing is kept for the listing; a file whose
// place a directory took names no command (0092-MADR K4b, K4b-r, X7).
func TestKeptListingDeniedReported(t *testing.T) {
	notRoot(t)
	t.Run("denied", func(t *testing.T) {
		e, stderr, _ := termEnv(t)
		fp := keptFingerprint(keptKey, "k")
		var first string
		for _, id := range []string{"claude", "openai"} {
			path, err := catalogFile(id, keptKey, fp)
			if err != nil {
				t.Fatalf("FAIL setup: %v", err)
			}
			withAuthFile(t, path, "{}\n", 0)
			if first == "" {
				first = path
			}
			if k := readKept(id, keptKey, fp, clock(), e.reportCatalogFault); k.models != nil {
				t.Errorf("FAIL denied: %s kept %q, want nothing", id, k.models)
			}
		}
		wantHas(t, "denied", stderr.String(), "cannot read "+first+": access denied; "+doctorFix)
		if n := strings.Count(stderr.String(), "gobble doctor"); n != 1 {
			t.Errorf("FAIL denied: %d reports, want one for the run; stderr %q", n, stderr)
		}
	})
	t.Run("not-a-permission", func(t *testing.T) {
		e, stderr, _ := termEnv(t)
		fp := keptFingerprint(keptKey, "k")
		path, err := catalogFile("claude", keptKey, fp)
		if err != nil {
			t.Fatalf("FAIL setup: %v", err)
		}
		nonEmptyDir(t, path)
		readKept("claude", keptKey, fp, clock(), e.reportCatalogFault)
		wantHas(t, "not-a-permission", stderr.String(), "cannot read "+path+": ")
		wantHasNot(t, "not-a-permission", stderr.String(), "gobble doctor")
	})
}

// K4c, K4c-r: a kept listing gobble cannot write is reported once per run,
// with the path and the doctor command; a cause that is not a permission
// names no command (0092-MADR K4c, K4c-r, X7).
func TestKeptListingWriteDeniedReported(t *testing.T) {
	notRoot(t)
	listing := provider.Listing{Live: true, Source: "live", Models: []string{"m1"}, FetchedAt: clock()}
	t.Run("denied", func(t *testing.T) {
		e, stderr, _ := termEnv(t)
		fp := keptFingerprint(keptKey, "k")
		path, err := catalogFile("claude", keptKey, fp)
		if err != nil {
			t.Fatalf("FAIL setup: %v", err)
		}
		readOnlyDir(t, filepath.Dir(path))
		writeKept("claude", keptKey, fp, listing, e.reportCatalogFault)
		writeKept("openai", keptKey, fp, listing, e.reportCatalogFault)
		wantHas(t, "denied", stderr.String(), "cannot write "+path+": access denied; "+doctorFix)
		if n := strings.Count(stderr.String(), "gobble doctor"); n != 1 {
			t.Errorf("FAIL denied: %d reports, want one for the run; stderr %q", n, stderr)
		}
	})
	t.Run("not-a-permission", func(t *testing.T) {
		e, stderr, _ := termEnv(t)
		fp := keptFingerprint(keptKey, "k")
		path, err := catalogFile("claude", keptKey, fp)
		if err != nil {
			t.Fatalf("FAIL setup: %v", err)
		}
		nonEmptyDir(t, path)
		writeKept("claude", keptKey, fp, listing, e.reportCatalogFault)
		wantHas(t, "not-a-permission", stderr.String(), "cannot replace "+path+": ")
		wantHasNot(t, "not-a-permission", stderr.String(), "gobble doctor")
	})
}

// K5b, K5d: permissions.json, trust.json and the global mcp.json, each
// unreadable: its error carries D1's text, the path and the doctor command,
// or another account's the chown (0092-MADR K5b, K5d).
func TestGlobalConfigFilesUnreadableFix(t *testing.T) {
	notRoot(t)
	loads := map[string]func(path string) string{
		permission.PermissionsFile: func(p string) string { _, err := permission.RuleStore{Path: p}.Load(); return errString(err) },
		permission.TrustFile:       func(p string) string { _, err := permission.TrustStore{Path: p}.Load(); return errString(err) },
		"mcp.json":                 func(p string) string { return strings.Join(mcpclient.Load(p).Errors, "\n") },
	}
	for name, load := range loads {
		for _, owner := range []bool{false, true} {
			label := name + map[bool]string{false: "", true: "/owner"}[owner]
			t.Run(label, func(t *testing.T) {
				_, _, home := termEnv(t)
				path := filepath.Join(home, name)
				withAuthFile(t, path, "{}\n", 0)
				want := []string{"cannot read " + path + ": access denied; " + doctorFix}
				if owner {
					want = append([]string{"cannot read " + path + ": "}, ownedByRoot(t, home)...)
				}
				wantHas(t, label, load(path), want...)
			})
		}
	}
}

func errString(err error) string {
	if err == nil {
		return "<nil>"
	}
	return err.Error()
}

// K5c: the template's warning, when settings.yaml cannot be created,
// carries D1's text: the lock it could not make and the doctor command
// (0092-MADR K5c).
func TestSettingsTemplateWarningFix(t *testing.T) {
	notRoot(t)
	e, stderr, home := termEnv(t)
	readOnlyDir(t, home)
	file := filepath.Join(home, "settings.yaml")
	e.ensureGlobalSettings(file)
	wantHas(t, "template", stderr.String(), "cannot lock "+file+".lock: access denied; "+doctorFix)
}

// K5c: the models.json seed's failure stays in the log file alone, with
// D1's text (0092-MADR K5c; 0079-MADR J7).
func TestModelsJSONSeedLogFix(t *testing.T) {
	notRoot(t)
	e, stderr, home := termEnv(t)
	if err := os.MkdirAll(filepath.Join(home, "logs"), 0o750); err != nil {
		t.Fatalf("FAIL setup: %v", err)
	}
	readOnlyDir(t, home)
	e.seedModelsJSON(home)
	path := filepath.Join(home, "models.json")
	if !hasSeedRecord(t, home, "cannot create "+path+": access denied; "+doctorFix) {
		t.Errorf("FAIL seed: the log lacks D1's record for %s:\n%s", path, logOf(t, home))
	}
	wantHasNot(t, "seed", stderr.String(), "models.json")
}

// K5g: an unreadable models.json is named with its path and the doctor
// command by the run's warning, config validate, and auth status, text and
// --json (0092-MADR K5g, X5).
func TestModelsJSONUnreadableNamesFix(t *testing.T) {
	notRoot(t)
	e, _, home := termEnv(t)
	path := filepath.Join(home, "models.json")
	withAuthFile(t, path, "{}\n", 0)
	want := "cannot read " + path + ": access denied; " + doctorFix
	_, err := e.loadModelsJSON(path)
	wantHas(t, "warning", errString(err), want)
	if !hasSeedRecord(t, home, "cannot be read, so it is ignored: "+want) {
		t.Errorf("FAIL warning: the log lacks the warning %q:\n%s", want, logOf(t, home))
	}
	r := mainHere(t, "config", "validate")
	wantHas(t, "config-validate", r.stdout+r.stderr, want)
	// The text form shows it as the run's warning, its quotes escaped.
	r = mainHere(t, "auth", "status")
	wantHas(t, "auth-status", r.stdout+r.stderr, "cannot read "+path+": access denied", "gobble doctor permissions --fix")
	r = mainHere(t, "auth", "status", "--json")
	wantHas(t, "auth-status-json", r.stdout, "cannot read "+path+": access denied", "gobble doctor permissions --fix")
}

// K5g: shell completion stays silent on an unreadable models.json: its
// output is the shell's candidate list (0092-MADR K5g).
func TestCompletionModelsJSONUnreadableQuiet(t *testing.T) {
	notRoot(t)
	_, _, home := termEnv(t)
	withAuthFile(t, filepath.Join(home, "models.json"), "{}\n", 0)
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("FAIL setup: %v", err)
	}
	old := os.Stderr
	os.Stderr = w
	mj := completionModelsJSON()
	os.Stderr = old
	if err := w.Close(); err != nil {
		t.Fatalf("FAIL setup: %v", err)
	}
	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("FAIL setup: %v", err)
	}
	if mj != nil || len(out) != 0 {
		t.Errorf("FAIL completion: models %v, stderr %q; want none and nothing", mj, out)
	}
}

// K6b: the other state files' warnings and errors carry D1's text, the path
// and the doctor command, each warned once per path per run (0092-MADR K6b,
// X6).
func TestStateFileErrorsCarryFix(t *testing.T) {
	notRoot(t)
	cases := []struct {
		name string
		run  func(t *testing.T, e *runEnv, home string) (got, want string)
	}{
		{"recent-read", func(t *testing.T, e *runEnv, home string) (string, string) {
			p := filepath.Join(home, recentFileName)
			withAuthFile(t, p, "{}\n", 0)
			e.loadRecent()
			return "", recentFileName + ": cannot read " + p + ": access denied; " + doctorFix + "; the recent models are not read"
		}},
		{"recent-write", func(t *testing.T, e *runEnv, home string) (string, string) {
			readOnlyDir(t, home)
			e.rememberModel("openai/m1")
			e.recentLoaded = false
			e.rememberModel("openai/m2")
			return "", recentFileName + ": cannot write " + filepath.Join(home, recentFileName) + ": access denied; " + doctorFix
		}},
		{"refusals-read", func(t *testing.T, e *runEnv, home string) (string, string) {
			p := filepath.Join(home, refusalFileName)
			withAuthFile(t, p, "{}\n", 0)
			e.loadRefusals()
			return "", refusalFileName + ": cannot read " + p + ": access denied; " + doctorFix + "; the reasoning refusals are not read"
		}},
		{"refusals-write", func(t *testing.T, e *runEnv, home string) (string, string) {
			readOnlyDir(t, home)
			e.rememberRefusal("openai", llm.ReasoningRefusal{Model: "m1", Effort: "high"})
			e.rememberRefusal("openai", llm.ReasoningRefusal{Model: "m2", Effort: "high"})
			return "", refusalFileName + ": cannot write " + filepath.Join(home, refusalFileName) + ": access denied; " + doctorFix
		}},
		{"observations-read", func(t *testing.T, e *runEnv, home string) (string, string) {
			p := filepath.Join(home, observationFileName)
			withAuthFile(t, p, "{}\n", 0)
			e.loadObservations()
			return "", observationFileName + ": cannot read " + p + ": access denied; " + doctorFix + "; the saved output caps are not read"
		}},
		{"observations-write", func(t *testing.T, e *runEnv, home string) (string, string) {
			readOnlyDir(t, home)
			e.writeObservations(nil)
			e.writeObservations(nil)
			return "", observationFileName + ": cannot write " + filepath.Join(home, observationFileName) + ": access denied; " + doctorFix
		}},
		{"edit-temp", func(t *testing.T, e *runEnv, home string) (string, string) {
			readOnlyDir(t, home)
			_, err := editor.Compose(t.Context(), func(string) string { return "true" }, "", home, "x", func(*exec.Cmd) error { return nil })
			return errString(err), "compose: cannot create " + home + ": access denied; " + doctorFix
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e, stderr, home := termEnv(t)
			got, want := c.run(t, e, home)
			if got != "" {
				wantHas(t, c.name, got, want)
				return
			}
			if n := strings.Count(stderr.String(), want); n != 1 {
				t.Errorf("FAIL %s: %q warned %d times, want once; stderr %q", c.name, want, n, stderr)
			}
		})
	}
}

// X11: under `gobble acp`, whose stdio is the protocol, a warning of a file
// gobble can run without goes to the log file alone (0092-MADR X11).
func TestACPWarningsLogOnly(t *testing.T) {
	notRoot(t)
	e, _, stderr := pipeEnv(t) // no terminal stderr: an ACP run's
	home := os.Getenv("GOBBLE_HOME")
	fp := keptFingerprint(keptKey, "k")
	path, err := catalogFile("claude", keptKey, fp)
	if err != nil {
		t.Fatalf("FAIL setup: %v", err)
	}
	readOnlyDir(t, filepath.Dir(path))
	writeKept("claude", keptKey, fp, provider.Listing{Live: true, Source: "live", Models: []string{"m1"}, FetchedAt: clock()}, e.reportCatalogFault)
	if stderr.String() != "" {
		t.Errorf("FAIL acp: stderr %q, want nothing", stderr)
	}
	if err := e.logs.close(); err != nil {
		t.Fatalf("FAIL setup: %v", err)
	}
	wantHas(t, "acp", logOf(t, home), "cannot write "+path+": access denied")
}
