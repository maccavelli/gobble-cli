package cli

import (
	"reflect"
	"testing"
	"time"

	"github.com/maccavelli/gobble-cli/acpserver"
	"github.com/maccavelli/gobble-cli/internal/config"
)

// defaultSubagents are the subagents keys' defaults as a session takes
// them (0076-MADR R230, R312).
var defaultSubagents = acpserver.SubagentSettings{
	Enabled: true, Models: []string{}, MaxToolCalls: 50, Budget: "0", Isolation: "auto", WorktreeInclude: []string{},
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
