//go:build unix

package acpserver

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/maccavelli/gobble-cli/llm/llmtest"
)

// K7c, K7d: the session marks the config directory's skills/ and prompts/
// as the config directory's, so a file there gobble cannot read is noted,
// through the session's "prompt: a file was not used" warning, with D1's
// text: the path, the cause and the doctor command (0092-MADR K7c, K7d).
// Unix makes the fault by mode, so the test is skipped as root.
func TestConfigSkillsAndPromptsNoted(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("running as root: a mode does not refuse root, so no access-denied error can be made")
	}
	dir, cwd, cfg := t.TempDir(), t.TempDir(), t.TempDir()
	skill := filepath.Join(cfg, "skills", "bad", "SKILL.md")
	tmpl := filepath.Join(cfg, "prompts", "bad.md")
	for _, p := range []string{skill, tmpl} {
		writeFile(t, p, "---\ndescription: d\n---\n")
		if err := os.Chmod(p, 0); err != nil {
			t.Fatalf("FAIL setup: %v", err)
		}
		t.Cleanup(func() { _ = os.Chmod(p, 0o600) })
	}
	var logs bytes.Buffer
	c := promptAgent(t, dir, llmtest.NewScript(llmtest.Text("a")), PromptOptions{ConfigDir: cfg}, &logs)
	id := newSession(t, c, cwd, nil).SessionId
	if _, err := prompt(t, c, id, "one"); err != nil {
		t.Fatal(err)
	}
	got := logs.String()
	for _, w := range []struct{ label, path string }{{"skills", skill}, {"prompts", tmpl}} {
		if !strings.Contains(got, "cannot read "+w.path+": access denied") {
			t.Errorf("FAIL %s: no note with D1's text for %s in the log:\n%s", w.label, w.path, got)
		}
	}
	if !strings.Contains(got, "gobble doctor permissions --fix") {
		t.Errorf("FAIL doctor: the notes name no doctor command:\n%s", got)
	}
}
