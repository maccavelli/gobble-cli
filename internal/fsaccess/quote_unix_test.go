//go:build unix

package fsaccess

import (
	"os/exec"
	"testing"
)

// X14: what the fix text quotes is one word to a real POSIX shell, which
// prints it back unchanged and runs nothing it holds.
func TestShellQuoteRoundTrips(t *testing.T) {
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Fatalf("FAIL setup: no sh on this Unix host: %v", err)
	}
	for _, s := range []string{
		`/home/alice/g"x $(echo injected); echo injected 'q`,
		"/home/alice/a b\tc\nd",
		"/home/alice/`id`/$HOME/*",
		"",
		`corp\alice`,
	} {
		out, err := exec.CommandContext(t.Context(), sh, "-c", "printf '%s' "+shellQuote(s)).Output()
		if err != nil {
			t.Errorf("FAIL round-trip %q: sh: %v", s, err)
			continue
		}
		if string(out) != s {
			t.Errorf("FAIL round-trip %q: sh printed %q", s, out)
		}
		if w := shellWord(s); w != s && w != shellQuote(s) {
			t.Errorf("FAIL round-trip %q: shellWord gave %q, neither bare nor quoted", s, w)
		}
	}
}
