package config

import (
	"reflect"
	"testing"
)

// testModelAllowed checks R308's intersection: a model must match a pattern
// of the owner's list and one of a trusted project's, an empty or absent
// list matching every model.
func testModelAllowed(t *testing.T, global string) {
	t.Helper()
	r, _ := minionResolve(t, global, "subagents:\n  models: [claude/*, gemini/*]\n")
	if got := r.Settings.Subagents.ProjectModels; !reflect.DeepEqual(got, []string{"claude/*", "gemini/*"}) {
		t.Errorf("[R308] the project's list is %#v, want it kept apart", got)
	}
	for ref, want := range map[string]bool{"claude/x": true, "openai/x": false, "gemini/x": false} {
		if got := r.Settings.Subagents.ModelAllowed(ref); got != want {
			t.Errorf("[R308] global [openai/* claude/*], project [claude/* gemini/*]: %s allowed %v, want %v", ref, got, want)
		}
	}
	r, _ = minionResolve(t, global, "subagents:\n  models: []\n")
	for ref, want := range map[string]bool{"claude/x": true, "openai/x": true, "gemini/x": false} {
		if got := r.Settings.Subagents.ModelAllowed(ref); got != want {
			t.Errorf("[R308] a project's [] under [openai/* claude/*]: %s allowed %v, want %v", ref, got, want)
		}
	}
	r, _ = minionResolve(t, "", "subagents:\n  models: [claude/*]\n")
	for ref, want := range map[string]bool{"claude/x": true, "openai/x": false} {
		if got := r.Settings.Subagents.ModelAllowed(ref); got != want {
			t.Errorf("[R308] no owner's list, project [claude/*]: %s allowed %v, want %v", ref, got, want)
		}
	}
}
