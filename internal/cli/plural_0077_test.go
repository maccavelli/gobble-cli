package cli

import (
	"testing"

	"github.com/maccavelli/gobble-cli/acpclient"
)

// gobble personality check's summary and the resume line say "1 problem",
// "1 personality", "1 prompt" and "1 message" in the singular, and the
// plural for none or several (0077-MADR P7, P8).
func TestPluralCounts_0077(t *testing.T) {
	for _, c := range []struct {
		name, got, want string
	}{
		{"personality_one", personalitySummary(1, 1, 1), "1 problem; 1 personality yours or changed, 1 prompt\n"},
		{"personality_none", personalitySummary(0, 0, 0), "0 problems; 0 personalities yours or changed, 0 prompts\n"},
		{"personality_two", personalitySummary(2, 2, 2), "2 problems; 2 personalities yours or changed, 2 prompts\n"},
		{"resumed_one", resumedLine(acpclient.Resumed{Title: "first", Messages: 1}), "resumed first (1 message)"},
		{"resumed_two", resumedLine(acpclient.Resumed{Title: "first", Messages: 2}), "resumed first (2 messages)"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if c.got != c.want {
				t.Errorf("got %q, want %q", c.got, c.want)
			}
		})
	}
}
