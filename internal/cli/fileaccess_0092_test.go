//go:build unix

package cli

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/maccavelli/gobble-cli/acpclient/acptest"
	"github.com/maccavelli/gobble-cli/internal/fsaccess"
	"github.com/maccavelli/gobble-cli/internal/testwait"
	"github.com/maccavelli/gobble-cli/jsonx"
	"github.com/maccavelli/gobble-cli/llm"
	"github.com/maccavelli/gobble-cli/llm/provider"
)

// The credential and sign-in rows of 0092-MADR (P2): an auth.json gobble
// cannot read, write or parse is named with its path, its cause and, for a
// permission cause, the doctor command, on every surface; the first run
// does not loop on it; a sign-in is refused before the wizard. Unix makes
// the faults by mode (0o000, 0o500), so a test is skipped as root, which
// modes do not stop.

const doctorFix = `run "gobble doctor permissions --fix"`

// notRoot skips the test when it runs as root.
func notRoot(t *testing.T) {
	t.Helper()
	if os.Geteuid() == 0 {
		t.Skip("running as root: a mode does not refuse root, so no access-denied error can be made")
	}
}

// gobbleHome sets GOBBLE_HOME to a new temporary directory and returns it
// with its auth.json's path.
func gobbleHome(t *testing.T) (home, authFile string) {
	t.Helper()
	home = t.TempDir()
	t.Setenv("GOBBLE_HOME", home)
	return home, filepath.Join(home, "auth.json")
}

// withAuthFile writes data to path, then sets its mode, restored to 0o600
// when the test ends.
func withAuthFile(t *testing.T, path, data string, mode os.FileMode) {
	t.Helper()
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatalf("FAIL setup: %v", err)
	}
	if err := os.Chmod(path, mode); err != nil {
		t.Fatalf("FAIL setup: %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(path, 0o600) })
}

// readOnlyDir makes dir 0o500 until the test ends.
func readOnlyDir(t *testing.T, dir string) {
	t.Helper()
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatalf("FAIL setup: %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
}

// endInput closes w, the terminal pipe's write end, so a question asked
// before the check reads end of input and fails, never waits.
func endInput(t *testing.T, w *os.File) {
	t.Helper()
	if err := w.Close(); err != nil {
		t.Fatalf("FAIL setup: %v", err)
	}
}

// noFurtherOffer waits for the session's prompt, and fails the test,
// naming label, when the sign-in is offered more than offers times first:
// the session's input is then closed so it ends. A prompt that never comes
// fails through the hang guard (0095-MADR T9, R15; 2026-12-27, 0095-PLAN
// P2 step 7, in place of 5 s).
func noFurtherOffer(t *testing.T, h *lineHarness, label string, offers int) {
	t.Helper()
	n, exceeded := 0, false
	testwait.Until(t, "FAIL "+label+": the session's prompt", func() bool {
		if strings.Contains(h.stdout.String(), sessionPrompt) {
			return true
		}
		n = offerCount(h)
		exceeded = n > offers
		return exceeded
	})
	if exceeded {
		_ = h.keys.Close()
		_ = h.wait()
		t.Fatalf("FAIL %s: the sign-in was offered %d times before the prompt, want %d; stderr %q", label, n, offers, h.stderr)
	}
}

// mainHere runs Main over the GOBBLE_HOME the test set.
func mainHere(t *testing.T, args ...string) result {
	t.Helper()
	var out, errw bytes.Buffer
	code := Main(t.Context(), args, nil, &out, &errw)
	return result{code: code, stdout: out.String(), stderr: errw.String()}
}

// wizardCalls replaces signInWith with a recorder that fails, and returns
// how many times it was called.
func wizardCalls(t *testing.T) *int {
	t.Helper()
	n := new(int)
	replace(t, &signInWith, func(context.Context, string, provider.Prompter, provider.SignInOptions, provider.LoginStore) (provider.Credential, error) {
		*n++
		return provider.Credential{}, errors.New("the wizard ran")
	})
	return n
}

func wantHas(t *testing.T, label, s string, wants ...string) {
	t.Helper()
	for _, w := range wants {
		if !strings.Contains(s, w) {
			t.Errorf("FAIL %s: %q not in %q", label, w, s)
		}
	}
}

func wantHasNot(t *testing.T, label, s string, forbids ...string) {
	t.Helper()
	for _, f := range forbids {
		if strings.Contains(s, f) {
			t.Errorf("FAIL %s: %q in %q", label, f, s)
		}
	}
}

// K1b, K1f: an auth.json that exists and cannot be read (mode 000) is named
// with its path, the cause and the doctor command by auth status, gobble
// auth login, /login, gobble setup and /logout, and by the resolver's
// warning (0092-MADR K1b, K1f).
func TestAuthUnreadableNamesPathAndFix(t *testing.T) {
	notRoot(t)
	want := func(path string) []string { return []string{"cannot read " + path + ": access denied", doctorFix} }
	t.Run("auth-status", func(t *testing.T) {
		_, path := gobbleHome(t)
		withAuthFile(t, path, "{}\n", 0)
		r := mainHere(t, "auth", "status")
		// The resolver's warning is a log record on stderr, which quotes the
		// command's double quotes.
		wantHas(t, "auth-status", r.stderr, "cannot read "+path+": access denied", "gobble doctor permissions --fix")
	})
	t.Run("auth-login", func(t *testing.T) {
		_, path := gobbleHome(t)
		withAuthFile(t, path, "{}\n", 0)
		calls := wizardCalls(t)
		r := mainHere(t, "auth", "login", "grok", "--device")
		if r.code == ExitOK || *calls != 0 {
			t.Errorf("FAIL auth-login: exit %d, wizard called %d times; want a failure before the wizard", r.code, *calls)
		}
		wantHas(t, "auth-login", r.stderr, want(path)...)
	})
	t.Run("login-and-setup", func(t *testing.T) {
		calls := wizardCalls(t)
		e, w, stderr := pipeEnv(t)
		endInput(t, w)
		path := authPath()
		withAuthFile(t, path, "{}\n", 0)
		_, err := e.signIn(t.Context(), e.terminalQuestions(t.Context()), "")
		if err == nil || *calls != 0 {
			t.Fatalf("FAIL login: signIn = %v, wizard called %d times", err, *calls)
		}
		wantHas(t, "login", err.Error(), want(path)...)
		err = (&SetupCmd{}).Run(e)
		if err == nil {
			t.Fatalf("FAIL setup: no error")
		}
		wantHas(t, "setup", err.Error(), want(path)...)
		wantHasNot(t, "login-and-setup", stderr.String(), providerMenu)
	})
	t.Run("logout", func(t *testing.T) {
		e, w, _ := pipeEnv(t)
		endInput(t, w)
		path := authPath()
		withAuthFile(t, path, "{}\n", 0)
		_, err := e.signOut(t.Context(), e.terminalQuestions(t.Context()), "")
		if err == nil {
			t.Fatalf("FAIL logout: no error")
		}
		wantHas(t, "logout", err.Error(), want(path)...)
	})
	t.Run("resolver-warning", func(t *testing.T) {
		e, _, stderr := pipeEnv(t)
		e.logs.stderr = stderr // a terminal run: the log's warnings reach stderr
		path := authPath()
		withAuthFile(t, path, "{}\n", 0)
		e.credentials()
		wantHas(t, "resolver-warning", stderr.String(), "cannot read "+path+": access denied",
			"gobble doctor permissions --fix", "the file is not used")
	})
}

// X5: auth status --json puts D1's text in its error object, and nothing on
// stderr (0092-MADR X5).
func TestAuthStatusJSONUnreadableHasFix(t *testing.T) {
	notRoot(t)
	_, path := gobbleHome(t)
	withAuthFile(t, path, "{}\n", 0)
	r := mainHere(t, "auth", "status", "--json")
	var report struct {
		Error *struct {
			File    string `json:"file"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := jsonx.Unmarshal([]byte(r.stdout), &report); err != nil || report.Error == nil {
		t.Fatalf("FAIL json: stdout %q (%v), want an error object", r.stdout, err)
	}
	wantHas(t, "json", report.Error.Message, "cannot read "+path+": access denied", doctorFix)
	if r.stderr != "" {
		t.Errorf("FAIL json: stderr %q, want none", r.stderr)
	}
}

// X1: a sign-in on an unreadable auth.json is refused before any question,
// browser or device code: the wizard is not called (0092-MADR D5, X1).
func TestSignInRefusedBeforeWizardWhenAuthUnreadable(t *testing.T) {
	notRoot(t)
	calls := wizardCalls(t)
	e, w, stderr := pipeEnv(t)
	endInput(t, w)
	path := authPath()
	withAuthFile(t, path, "{}\n", 0)
	for _, c := range []struct {
		name string
		run  func() error
	}{
		{"signIn", func() error { _, err := e.signIn(t.Context(), e.terminalQuestions(t.Context()), ""); return err }},
		{"signInTo", func() error {
			return e.signInTo(t.Context(), unasked{out: e.out.err}, "grok", provider.SignInOptions{}, nil)
		}},
	} {
		err := c.run()
		if _, ok := errors.AsType[*fsaccess.Error](err); !ok {
			t.Errorf("FAIL %s: %v, want D1's error", c.name, err)
			continue
		}
		wantHas(t, c.name, err.Error(), "cannot read "+path+": access denied", doctorFix)
	}
	if *calls != 0 {
		t.Errorf("FAIL wizard: called %d times, want 0", *calls)
	}
	wantHasNot(t, "questions", stderr.String(), providerMenu)
}

// K1c: auth.json readable, its directory not writable: D5's check refuses
// the sign-in before the wizard with D1's error, the cause the user's own
// mode, so the doctor command (0092-MADR K1c, D5).
func TestSignInRefusedBeforeWizardWhenAuthUnwritable(t *testing.T) {
	notRoot(t)
	calls := wizardCalls(t)
	e, _, _ := pipeEnv(t)
	path := authPath()
	withAuthFile(t, path, "{}\n", 0o600)
	withAuthFile(t, path+".lock", "", 0o600) // a lock an earlier run left
	readOnlyDir(t, filepath.Dir(path))
	err := e.signInTo(t.Context(), unasked{out: e.out.err}, "grok", provider.SignInOptions{}, nil)
	if _, ok := errors.AsType[*fsaccess.Error](err); !ok || *calls != 0 {
		t.Fatalf("FAIL unwritable: %v, wizard called %d times; want D1's error before the wizard", err, *calls)
	}
	wantHas(t, "unwritable", err.Error(), "cannot write "+path+": access denied", doctorFix)
}

// K1a: D5's check neither opens nor creates an absent auth.json; a sign-in
// that is then declined leaves it absent (0092-MADR K1a).
func TestSignInCheckLeavesAbsentAuthAbsent(t *testing.T) {
	calls := wizardCalls(t)
	e, _, _ := pipeEnv(t)
	path := authPath()
	err := e.signInTo(t.Context(), unasked{out: e.out.err}, "grok", provider.SignInOptions{}, nil)
	if err == nil || *calls != 1 {
		t.Fatalf("FAIL absent: %v, wizard called %d times; want the wizard reached and its error", err, *calls)
	}
	if _, serr := os.Lstat(path); !errors.Is(serr, os.ErrNotExist) {
		t.Errorf("FAIL absent: %s after the check: %v, want it absent", path, serr)
	}
	entries, _ := os.ReadDir(filepath.Dir(path))
	for _, en := range entries {
		if strings.HasSuffix(en.Name(), ".tmp") {
			t.Errorf("FAIL absent: temporary file %s left", en.Name())
		}
	}
}

// K1h: an auth.json that is read but cannot be parsed: a sign-in is refused
// before the wizard with the parse error and no command, and the file is not
// overwritten (0092-MADR K1h).
func TestSignInRefusedWhenAuthCorrupt(t *testing.T) {
	calls := wizardCalls(t)
	e, w, _ := pipeEnv(t)
	endInput(t, w)
	path := authPath()
	const bad = "not json\n"
	withAuthFile(t, path, bad, 0o600)
	_, err := e.signIn(t.Context(), e.terminalQuestions(t.Context()), "")
	if err == nil || *calls != 0 {
		t.Fatalf("FAIL corrupt: %v, wizard called %d times; want the parse error before the wizard", err, *calls)
	}
	wantHas(t, "corrupt", err.Error(), path, "invalid auth.json")
	wantHasNot(t, "corrupt", err.Error(), "gobble doctor")
	if b, _ := os.ReadFile(path); string(b) != bad {
		t.Errorf("FAIL corrupt: auth.json now %q, want it unchanged", b)
	}
}

// X2, D2: auth.json becomes unwritable after the browser step: the save's
// error is D1's, says the sign-in was not saved, and the first run's loop
// ends there: the offer is not made again (0092-MADR X2, D2).
func TestSignInSaveFailsAfterBrowserEndsLoop(t *testing.T) {
	notRoot(t)
	h, _ := firstRunHarness(t, "\r")
	home := os.Getenv("GOBBLE_HOME")
	path := filepath.Join(home, "auth.json")
	replace(t, &signInWith, func(ctx context.Context, id string, _ provider.Prompter, _ provider.SignInOptions, store provider.LoginStore) (provider.Credential, error) {
		readOnlyDir(t, home) // after the browser step
		return provider.Credential{}, store.Save(ctx, id, &provider.Login{Access: "a", Refresh: "r"})
	})
	h.start(Prompt{})
	expect(t, h, "the provider menu", has(h, "Number [1]: "))
	h.press(strconv.Itoa(providerNumber("grok")) + "\r")
	expect(t, h, "the save's error", has(h, "Error: cannot write "+path+": access denied; "+doctorFix+"; the sign-in was not saved"))
	noFurtherOffer(t, h, "loop", 1)
	toPrompt(t, h)
	if n := offerCount(h); n != 1 {
		t.Errorf("FAIL loop: the offer was made %d times, want once", n)
	}
}

// X2b: the browser step issued a client, which clients.json keeps; the
// session's save fails, here on a directory at auth.json's path, so the
// config directory stays writable: the client is kept for the next
// sign-in, and the error says the sign-in was not saved (0092-MADR X2b).
func TestSignInPartialStateKeptClient(t *testing.T) {
	e, _, _ := pipeEnv(t)
	home := os.Getenv("GOBBLE_HOME")
	replace(t, &signInWith, func(ctx context.Context, id string, _ provider.Prompter, o provider.SignInOptions, store provider.LoginStore) (provider.Credential, error) {
		cs, ok := store.(provider.ClientStore)
		if !ok {
			return provider.Credential{}, errors.New("FAIL setup: the sign-in's store keeps no clients")
		}
		if err := cs.SaveClient(ctx, id, provider.ClientRecord{ClientID: "client-0092", HostID: o.HostID}); err != nil {
			return provider.Credential{}, err
		}
		if err := os.Mkdir(filepath.Join(home, "auth.json"), 0o700); err != nil {
			return provider.Credential{}, err
		}
		return provider.Credential{}, store.Save(ctx, id, &provider.Login{Access: "a", Refresh: "r"})
	})
	err := e.signInTo(t.Context(), unasked{out: e.out.err}, "grok", provider.SignInOptions{}, nil)
	if _, ok := errors.AsType[*fsaccess.Error](err); !ok {
		t.Fatalf("FAIL partial: %v, want D1's error", err)
	}
	wantHas(t, "partial", err.Error(), "the sign-in was not saved")
	b, rerr := os.ReadFile(filepath.Join(home, "clients.json"))
	if rerr != nil || !strings.Contains(string(b), "client-0092") {
		t.Errorf("FAIL partial: clients.json %q (%v), want the issued client kept", b, rerr)
	}
}

// K1c: a token refresh whose save fails is warned once per path per run,
// with D1's text; each save still returns its error to the SDK, which goes
// on with the session it holds (0092-MADR K1c, X6).
func TestRefreshSaveFailureWarnsOnce(t *testing.T) {
	notRoot(t)
	e, _, stderr := pipeEnv(t)
	e.logs.stderr = stderr // a terminal run: warnings reach stderr, not the log alone
	path := authPath()
	withAuthFile(t, path, "{}\n", 0o600)
	withAuthFile(t, path+".lock", "", 0o600)
	readOnlyDir(t, filepath.Dir(path))
	store := e.logins()
	for i := range 2 {
		if err := store.Save(t.Context(), "grok", &provider.Login{Access: "a" + strconv.Itoa(i), Refresh: "r"}); err == nil {
			t.Fatalf("FAIL refresh: save %d succeeded in a read-only directory", i)
		}
	}
	line := "cannot write " + path + ": access denied; " + doctorFix
	if n := strings.Count(stderr.String(), line); n != 1 {
		t.Errorf("FAIL refresh: the warning %q was printed %d times, want once; stderr %q", line, n, stderr)
	}
}

// K1b-fr-r: the line session's start with an unreadable auth.json opens the
// session, offers no sign-in, and shows one error block naming the path,
// the cause and the doctor command; a provider variable's key still works
// (0092-MADR K1b-fr-r, D2).
func TestLineStartUnreadableAuthOpensWithOneError(t *testing.T) {
	notRoot(t)
	for _, c := range []struct{ name, variable string }{{"no-variable", ""}, {"variable", "GEMINI_API_KEY"}} {
		t.Run(c.name, func(t *testing.T) {
			h := newLineHarness(t, &acptest.ScriptAgent{})
			if c.variable != "" {
				t.Setenv(c.variable, "key-0092")
			}
			path := filepath.Join(os.Getenv("GOBBLE_HOME"), "auth.json")
			withAuthFile(t, path, "{}\n", 0)
			h.noAnswer = true
			h.start(Prompt{})
			noFurtherOffer(t, h, c.name, 0)
			toPrompt(t, h)
			got := h.stderr.String()
			block := "Error: cannot read " + path + ": access denied; " + doctorFix
			if n := strings.Count(got, path); n != 1 || !strings.Contains(got, block) {
				t.Errorf("FAIL %s: the path is named %d times, want once, in %q; stderr %q", c.name, n, block, got)
			}
			wantHasNot(t, c.name, got, firstRunQuestion)
			if c.variable != "" {
				if !h.e.hasCredential("gemini") {
					t.Errorf("FAIL %s: the variable's key is not used", c.name)
				}
				wantHasNot(t, c.name, got, "no model credential")
			}
		})
	}
}

// K1h: the line session's start with an auth.json it cannot parse: one
// error block naming the path and the parse error, no command, no offer
// (0092-MADR K1h).
func TestLineStartCorruptAuthNoDoctor(t *testing.T) {
	h := newLineHarness(t, &acptest.ScriptAgent{})
	path := filepath.Join(os.Getenv("GOBBLE_HOME"), "auth.json")
	withAuthFile(t, path, "not json\n", 0o600)
	h.noAnswer = true
	h.start(Prompt{})
	noFurtherOffer(t, h, "corrupt", 0)
	toPrompt(t, h)
	got := h.stderr.String()
	if n := strings.Count(got, path); n != 1 || !strings.Contains(got, "Error: "+path+": invalid auth.json") {
		t.Errorf("FAIL corrupt: the path is named %d times, want once in the parse error; stderr %q", n, got)
	}
	wantHasNot(t, "corrupt", got, "gobble doctor", firstRunQuestion)
}

// A1: outside the first run, a no-credential or authentication message adds
// auth.json's error when the file exists and cannot be read: print mode,
// a line session's turn with a variable set for another provider, and an
// ACP prompt's no-credential error (0092-MADR A1).
func TestNoCredentialMessageNamesUnreadableAuth(t *testing.T) {
	notRoot(t)
	want := func(path string) []string {
		return []string{"no model credential", "cannot read " + path + ": access denied", doctorFix}
	}
	t.Run("print", func(t *testing.T) {
		_, path := gobbleHome(t)
		withAuthFile(t, path, "{}\n", 0)
		r := mainHere(t, "-p", "hi")
		if r.code != ExitAuth {
			t.Errorf("FAIL print: exit %d, want %d", r.code, ExitAuth)
		}
		wantHas(t, "print", r.stderr, want(path)...)
	})
	t.Run("line-with-a-variable", func(t *testing.T) {
		t.Setenv("OPENAI_API_KEY", "key-0092")
		e, _, _ := pipeEnv(t)
		path := authPath()
		withAuthFile(t, path, "{}\n", 0)
		e.pick.Provider, e.pick.Model = "anthropic", "claude-x"
		wantHas(t, "line-with-a-variable", e.authMessage(), want(path)...)
	})
	t.Run("acp-prompt", func(t *testing.T) {
		e, _, _ := pipeEnv(t)
		path := authPath()
		withAuthFile(t, path, "{}\n", 0)
		_, err := modelProvider(e)(nil, "", llm.Retry{})
		if !errors.Is(err, provider.ErrNoCredential) {
			t.Fatalf("FAIL acp-prompt: %v, want ErrNoCredential", err)
		}
		wantHas(t, "acp-prompt", err.Error(), want(path)...)
	})
}

// X10: an ACP client's sign-in on an unreadable auth.json fails with the
// store's own error, D1's text, not "sign-in failed (other)"; its kind is
// what llm.Kind gives it (0092-MADR X10, D4).
func TestACPSignInStoreFaultCarriesFix(t *testing.T) {
	notRoot(t)
	e, _, _ := pipeEnv(t)
	path := authPath()
	withAuthFile(t, path, "{}\n", 0)
	_, err := e.startSignIn(t.Context(), "grok", "device_code", false)
	if _, ok := errors.AsType[*fsaccess.Error](err); !ok {
		t.Fatalf("FAIL acp: %T %v, want D1's error", err, err)
	}
	wantHas(t, "acp", err.Error(), "cannot read "+path+": access denied", doctorFix)
	if got, want := provider.ErrorKind(err), llm.Kind(err); got != want || got != "other" {
		t.Errorf("FAIL acp: kind %q, llm.Kind %q; want both \"other\"", got, want)
	}
}

// X10k: the key an ACP device sign-in yields, stored through auth.SetKey,
// fails with D1's text, the path and the fix, as it is, not as a
// *SignInError that hides them (0092-MADR X10, D4). The sign-in itself is
// done: only the store's directory refuses.
func TestKeyRunReturnsStoreFault(t *testing.T) {
	notRoot(t)
	dir := t.TempDir()
	readOnlyDir(t, dir)
	path := filepath.Join(dir, "auth.json")
	r := &keyRun{SignInRun: keyResult{}, id: "kilo", path: path}
	_, err := r.Wait(t.Context())
	if _, ok := errors.AsType[*provider.SignInError](err); ok || err == nil {
		t.Fatalf("FAIL key-store-fault: %T %v, want the store's own error", err, err)
	}
	if _, ok := errors.AsType[*fsaccess.Error](err); !ok {
		t.Fatalf("FAIL key-store-fault: %T %v, want D1's error", err, err)
	}
	wantHas(t, "key-store-fault", err.Error(), path, "access denied", doctorFix)
}

// RD1: Main registers the four role directories, as appdirs resolves them,
// before any call site explains a fault (0092-MADR RD1).
func TestMainRegistersRoleDirs(t *testing.T) {
	base := t.TempDir()
	dirs := map[string]string{
		"GOBBLE_CONFIG_DIR": filepath.Join(base, "roaming", "gobble"),
		"GOBBLE_DATA_DIR":   filepath.Join(base, "local", "gobble", "data"),
		"GOBBLE_STATE_DIR":  filepath.Join(base, "local", "gobble", "state"),
		"GOBBLE_CACHE_DIR":  filepath.Join(base, "local", "gobble", "cache"),
	}
	t.Setenv("GOBBLE_HOME", "")
	for k, v := range dirs {
		t.Setenv(k, v)
	}
	fsaccess.SetRoleDirs()
	t.Cleanup(func() { fsaccess.SetRoleDirs() })
	if r := mainHere(t, "config", "path"); r.code != ExitOK {
		t.Fatalf("FAIL setup: config path exit %d: %s", r.code, r.stderr)
	}
	got := fsaccess.RoleDirs()
	for _, k := range []string{"GOBBLE_CONFIG_DIR", "GOBBLE_DATA_DIR", "GOBBLE_STATE_DIR", "GOBBLE_CACHE_DIR"} {
		found := false
		for _, d := range got {
			found = found || d == dirs[k]
		}
		if !found {
			t.Errorf("FAIL register: %s (%s) not registered; registered %q", k, dirs[k], got)
		}
	}
}
