package cli

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/maccavelli/gobble-cli/internal/fsx"
	"github.com/maccavelli/gobble-cli/jsonx"
	"github.com/maccavelli/gobble-cli/llm/catalog"
)

// The template is read as no file, sets nothing active, holds no key, no
// command and no block comment, and each of its examples parses when
// uncommented (0079-MADR J1 to J3, J4a, J21).
func TestModelsJSONTemplate_0079(t *testing.T) {
	t.Run("parses", func(t *testing.T) {
		mj, diags, err := catalog.ParseModelsJSON(modelsJSONTemplate, "", catalog.ProviderIDs())
		if mj != nil || diags != nil || err != nil {
			t.Fatalf("%v, %q, %v; want nil, nil, nil", mj, diags, err)
		}
	})
	t.Run("active_content", func(t *testing.T) {
		active := strings.Join(strings.Fields(string(catalog.StripModelsJSON(modelsJSONTemplate))), "")
		if active != `{"providers":{}}` {
			t.Fatalf("active content %q", active)
		}
	})
	t.Run("no_secret_or_command", func(t *testing.T) {
		text := string(modelsJSONTemplate)
		for _, bad := range []string{`"apiKey"`, `"$schema"`, "/*"} {
			if strings.Contains(text, bad) {
				t.Errorf("the template holds %s", bad)
			}
		}
		if m := regexp.MustCompile(`"![^"]*"`).FindString(text); m != "" {
			t.Errorf("the template holds a command value %s", m)
		}
		if !strings.HasPrefix(text, "// gobble's models.json, in Pi's schema. gobble created it because none was here.\n") {
			t.Errorf("first line: %q", strings.SplitN(text, "\n", 2)[0])
		}
	})
	t.Run("examples_parse", func(t *testing.T) {
		var body []string
		for line := range strings.SplitSeq(string(modelsJSONTemplate), "\n") {
			if rest, ok := strings.CutPrefix(line, "//   "); ok {
				body = append(body, rest)
			}
		}
		doc := "{\"providers\": {\n" + strings.Join(body, "\n") + "\n}}"
		mj, diags, err := catalog.ParseModelsJSON([]byte(doc), "", catalog.ProviderIDs())
		if err != nil || len(diags) != 0 || mj == nil {
			t.Fatalf("examples: %v, %q, %v", mj, diags, err)
		}
		// Each example does what its comment says.
		if got := mj.BaseURL("claude"); got != "https://llm-proxy.example/anthropic/v1" {
			t.Errorf("claude's base URL %q", got)
		}
		if f, ok := mj.Facts("claude", "claude-haiku-5-5"); !ok || f.ContextWindow == nil || *f.ContextWindow != 200000 {
			t.Errorf("claude-haiku-5-5's window: %v, %v", f.ContextWindow, ok)
		}
		if !slices.Contains(mj.Models("openai"), "my-finetune") {
			t.Errorf("openai's models %q lack my-finetune", mj.Models("openai"))
		}
		if f, ok := mj.Facts("kilo", "z-ai/glm-5.3"); !ok || f.MaxTokens == nil || *f.MaxTokens != 32000 {
			t.Errorf("z-ai/glm-5.3's maxTokens: %v, %v", f.MaxTokens, ok)
		}
		var chat []string
		for _, s := range mj.ChatServers() {
			chat = append(chat, s.ID)
		}
		if !slices.Equal(chat, []string{"openrouter"}) {
			t.Errorf("Chat Completions servers %q, want openrouter", chat)
		}
	})
}

// failSeed makes every seed fail with "planted".
func failSeed(t *testing.T) {
	t.Helper()
	old := createModelsJSON
	createModelsJSON = func(string, []byte, os.FileMode) error { return errors.New("planted") }
	t.Cleanup(func() { createModelsJSON = old })
}

// logOf is home's log file, or "" when there is none.
func logOf(t *testing.T, home string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(home, "logs", "gobble.log"))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	return string(b)
}

// hasSeedRecord reports whether home's log file holds a record labelled
// models.json whose message contains every one of wants. Each line is
// decoded, so a path's characters are compared as written, not as JSON
// escapes them (a Windows path's backslashes).
func hasSeedRecord(t *testing.T, home string, wants ...string) bool {
	t.Helper()
	for line := range strings.SplitSeq(logOf(t, home), "\n") {
		var rec struct {
			Msg     string `json:"msg"`
			Message string `json:"message"`
		}
		if line == "" || jsonx.Unmarshal([]byte(line), &rec) != nil || rec.Msg != "models.json" {
			continue
		}
		if !slices.ContainsFunc(wants, func(w string) bool { return !strings.Contains(rec.Message, w) }) {
			return true
		}
	}
	return false
}

// noTemps0079 fails the test when dir holds a temporary models.json.
func noTemps0079(t *testing.T, dir string) {
	t.Helper()
	des, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, de := range des {
		if strings.HasPrefix(de.Name(), ".models.json.") {
			t.Errorf("temporary file left: %s", de.Name())
		}
	}
}

// A failed seed is logged to the log file only, labelled models.json, and
// never shown, under -p and under acp; the run goes on (0079-MADR J10b, J22).
func TestSeedModelsJSONFails_0079(t *testing.T) {
	for name, args := range map[string][]string{"print": {"-p", "hi"}, "acp": {"acp"}} {
		t.Run(name, func(t *testing.T) {
			withAgent(t, agent0079(2))
			failSeed(t)
			c := newCfgEnv(t)
			r := c.run(args...)
			if r.code != ExitOK {
				t.Fatalf("exit %d, stderr %q", r.code, r.stderr)
			}
			noSeedingLine(t, r.stderr)
			// D1's text in the record (0092-MADR K5c; 0092-PLAN P3 step 10).
			want := "cannot create " + filepath.Join(c.home, "models.json") + ": planted"
			if !hasSeedRecord(t, c.home, want) {
				t.Errorf("the log lacks a models.json record with %q:\n%s", want, logOf(t, c.home))
			}
			missing(t, filepath.Join(c.home, "models.json"))
		})
	}
}

// A seed whose temporary file cannot be removed has still created
// models.json: nothing is shown, and the log names the file left as a
// leftover, not as a failed create (0079-PLAN build pass 2, review item 3).
func TestSeedModelsJSONTempLeft_0079(t *testing.T) {
	withAgent(t, agent0079(2))
	t.Cleanup(fsx.SetRemoveTemp(func(string) error { return errors.New("planted: access is denied") }, func(error) bool { return false }))
	c := newCfgEnv(t)
	r := c.run("-p", "hi")
	if r.code != ExitOK {
		t.Fatalf("exit %d, stderr %q", r.code, r.stderr)
	}
	noSeedingLine(t, r.stderr)
	if got, err := os.ReadFile(filepath.Join(c.home, "models.json")); err != nil || string(got) != string(modelsJSONTemplate) {
		t.Fatalf("models.json %q, %v; want the template", got, err)
	}
	want := "created " + filepath.Join(c.home, "models.json") + "; temporary file left: "
	if !hasSeedRecord(t, c.home, want, "planted: access is denied") {
		t.Errorf("the log lacks a leftover record with %q:\n%s", want, logOf(t, c.home))
	}
}

// A models.json another gobble creates while this one seeds is kept, with
// nothing shown or logged and no temporary file left; eight seeds at once
// leave one file, the template (0079-MADR J8, J8a).
func TestSeedModelsJSONRace_0079(t *testing.T) {
	t.Run("appears_before_link", func(t *testing.T) {
		e, warnings := modelEnv(t)
		home := os.Getenv("GOBBLE_HOME")
		path := filepath.Join(home, "models.json")
		t.Cleanup(fsx.SetBeforeLink(func() {
			if err := os.WriteFile(path, []byte("other"), 0o600); err != nil {
				t.Error(err)
			}
		}))
		e.seedModelsJSON(home)
		if got, err := os.ReadFile(path); err != nil || string(got) != "other" {
			t.Errorf("read %q, %v; want the other file's", got, err)
		}
		if warnings.String() != "" || strings.Contains(logOf(t, home), "create ") {
			t.Errorf("shown %q or logged:\n%s", warnings, logOf(t, home))
		}
		noTemps0079(t, home)
	})
	t.Run("concurrent", func(t *testing.T) {
		e, warnings := modelEnv(t)
		home := os.Getenv("GOBBLE_HOME")
		var wg sync.WaitGroup
		for range 8 {
			wg.Go(func() { e.seedModelsJSON(home) })
		}
		wg.Wait()
		if got, err := os.ReadFile(filepath.Join(home, "models.json")); err != nil || string(got) != string(modelsJSONTemplate) {
			t.Errorf("read %q, %v; want the template", got, err)
		}
		if warnings.String() != "" || strings.Contains(logOf(t, home), "create ") {
			t.Errorf("shown %q or logged:\n%s", warnings, logOf(t, home))
		}
		noTemps0079(t, home)
	})
}
