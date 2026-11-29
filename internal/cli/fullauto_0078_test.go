package cli

import (
	"strings"
	"testing"

	"github.com/maccavelli/gobble-cli/personality"
)

// The command boring's full-auto line names works: it sets
// permissions.allowBypass in a fresh home, and the setting reads back true
// (0078-MADR P12). The command is taken from the line itself, so the words
// and the command cannot drift apart.
func TestFullAutoCommand_0078(t *testing.T) {
	boring, err := personality.New(personality.Options{Name: personality.Boring})
	if err != nil {
		t.Fatal(err)
	}
	line := boring.Text(personality.PermissionsFullAuto, nil)
	_, after, ok := strings.Cut(line, "(gobble ")
	command, _, closed := strings.Cut(after, ")")
	if !ok || !closed {
		t.Fatalf("no (gobble …) command in %q", line)
	}
	c := newCfgEnv(t)
	if r := c.run(strings.Fields(command)...); r.code != ExitOK {
		t.Fatalf("gobble %s: exit %d, stderr %q", command, r.code, r.stderr)
	}
	c.want(c.run("config", "get", "permissions.allowBypass"), ExitOK, "true\n", "")
}
