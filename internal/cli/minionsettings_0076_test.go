package cli

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/maccavelli/gobble-cli/acpserver"
	"github.com/maccavelli/gobble-cli/internal/config"
)

// defaultSubagents are the subagents keys' defaults as a session takes
// them (0076-MADR R230, R312); enabled is false from 0089's P6 (0089-MADR
// K5).
var defaultSubagents = acpserver.SubagentSettings{
	Enabled: false, Models: []string{}, MaxToolCalls: 50, Budget: "0", Isolation: "auto", WorktreeInclude: []string{},
	WorktreeKeepDays: 7, LockWait: 120 * time.Second, Resources: []string{}, TasksMax: 40, TasksPerMinion: 5,
}

// minionOverrides sets e's --set values and drops its cached process
// settings, which modelEnv read, so both reads take them.
func minionOverrides(t *testing.T, e *runEnv, sets ...string) {
	t.Helper()
	for _, s := range sets {
		o, err := config.ParseOverride(s)
		if err != nil {
			t.Fatalf("[R312] ParseOverride(%q): %v", s, err)
		}
		e.overrides = append(e.overrides, o)
	}
	e.process = processOnce{}
}

func TestMinionSettingsCarried_0076(t *testing.T) {
	t.Run("carried", func(t *testing.T) {
		e, _ := modelEnv(t)
		minionOverrides(t, e, "subagents.maxConcurrent=3", "subagents.maxDepth=1", "subagents.enabled=false",
			"subagents.model=openai/gpt-5.5", "subagents.models=[openai/*]", "subagents.maxToolCalls=7", "subagents.budget=2.50",
			"subagents.isolation=shared", "subagents.worktree.root=~/wt", "subagents.worktree.include=[.env]",
			"subagents.worktree.keepDays=3", "subagents.lockWaitMs=1500", "subagents.resources=[db]",
			"subagents.tasks.max=9", "subagents.tasks.perMinion=2")
		o := e.agentOptions()
		if got, want := o.Subagents, (acpserver.SubagentLimits{MaxConcurrent: 3, MaxDepth: 1}); got != want {
			t.Errorf("[R312] Options.Subagents = %+v, want %+v", got, want)
		}
		got := o.Settings(t.TempDir()).Subagents
		want := acpserver.SubagentSettings{
			Enabled: false, Model: "openai/gpt-5.5", Models: []string{"openai/*"}, MaxToolCalls: 7, Budget: "2.50",
			Isolation: "shared", WorktreeRoot: "~/wt", WorktreeInclude: []string{".env"}, WorktreeKeepDays: 3,
			LockWait: 1500 * time.Millisecond, Resources: []string{"db"}, TasksMax: 9, TasksPerMinion: 2,
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("[R312] SessionSettings.Subagents = %+v, want %+v", got, want)
		}
		s := config.Defaults()
		s.Subagents.ProjectModels = []string{"claude/*"}
		if got := toSession(s).Subagents.ProjectModels; !reflect.DeepEqual(got, []string{"claude/*"}) {
			t.Errorf("[R312] a project's models reached the session as %#v, want [claude/*]", got)
		}
	})
	t.Run("max_concurrent_0_is_1", func(t *testing.T) {
		e, _ := modelEnv(t)
		minionOverrides(t, e, "subagents.maxConcurrent=0")
		if got := e.agentOptions().Subagents.MaxConcurrent; got != 1 {
			t.Errorf("[R311] maxConcurrent 0 reached acpserver as %d, want 1", got)
		}
	})
}

// TestSubagentSettings_0089: a key of a feature not built yet, set to a
// value other than its default, warns once per process, naming the key; its
// default, set or not, says nothing (0089-MADR K9, H4). The settings
// warning lives where the settings' diagnostics are reported, so its legs
// are here; the config package's legs are in its minionsettings_0089_test.go.
func TestSubagentSettings_0089(t *testing.T) {
	resolve := func(t *testing.T, sets ...string) []string {
		t.Helper()
		unbuiltWarned.Clear()
		t.Cleanup(unbuiltWarned.Clear)
		e, _ := modelEnv(t)
		minionOverrides(t, e, sets...)
		var said []string
		report := func(format string, args ...any) { said = append(said, fmt.Sprintf(format, args...)) }
		for range 3 { // three sessions start in one process
			e.resolveSettings(t.TempDir(), config.ReadSession, report)
		}
		return said
	}
	t.Run("unbuilt_key_warns_once", func(t *testing.T) {
		said := resolve(t, "subagents.isolation=shared", "subagents.tasks.perMinion=2")
		for _, key := range []string{"subagents.isolation", "subagents.tasks.perMinion"} {
			n := 0
			for _, s := range said {
				if strings.Contains(s, key+": not built yet") {
					n++
				}
			}
			if n != 1 {
				t.Errorf("[K9,H4] %s warned %d times over three sessions, want once naming it: %q", key, n, said)
			}
		}
	})
	t.Run("default_silent", func(t *testing.T) {
		for _, sets := range [][]string{nil, {"subagents.isolation=auto", "subagents.lockWaitMs=120000"}} {
			if said := resolve(t, sets...); slices.ContainsFunc(said, func(s string) bool { return strings.Contains(s, "not built") }) {
				t.Errorf("[K9] the defaults (%q) warned: %q, want nothing", sets, said)
			}
		}
	})
}
