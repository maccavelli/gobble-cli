package config

import (
	"strings"
	"testing"
)

// TestSubagentSettings_0089: subagents.enabled is the opt-in, false by
// default, and a trusted project's file sets it either way, with no warning
// (0089-MADR K5, BR139 as ruled, "As is"); the keys of features not built
// yet say so in the template and the schema (K9). The warning a non-default
// value gives is reported where the settings' diagnostics are, in
// internal/cli (its TestSubagentSettings_0089).
func TestSubagentSettings_0089(t *testing.T) {
	t.Run("project_can_opt_in", func(t *testing.T) {
		for _, c := range []struct {
			name, global, project string
			want                  bool
		}{
			{"over_unset", "", "subagents:\n  enabled: true\n", true},
			{"over_false", "subagents:\n  enabled: false\n", "subagents:\n  enabled: true\n", true},
			{"opt_out", "subagents:\n  enabled: true\n", "subagents:\n  enabled: false\n", false},
		} {
			r, ds := minionResolve(t, c.global, c.project)
			if got := minionValue(r, "subagents.enabled"); got != c.want || len(ds) != 0 {
				t.Errorf("[BR139] %s: subagents.enabled = %v with %v; want %v and no diagnostic", c.name, got, ds, c.want)
			}
		}
	})
	t.Run("default_off", func(t *testing.T) {
		r, _ := minionResolve(t, "", "")
		if got := minionValue(r, "subagents.enabled"); got != false {
			t.Errorf("[K5] subagents.enabled defaults to %v, want false", got)
		}
	})
	t.Run("unbuilt_keys_marked", func(t *testing.T) {
		for _, path := range []string{"subagents.isolation", "subagents.worktree.root", "subagents.worktree.include",
			"subagents.worktree.keepDays", "subagents.lockWaitMs", "subagents.resources", "subagents.tasks.max",
			"subagents.tasks.perMinion"} {
			k, ok := KeyOf(path)
			if !ok || !strings.Contains(k.Doc, "Not built yet") {
				t.Errorf("[K9] %s's doc %q does not say it is not built", path, k.Doc)
			}
		}
		if !strings.Contains(string(Template()), "are not built yet") {
			t.Error("[K9] the settings template does not say which subagents keys are not built")
		}
	})
}
