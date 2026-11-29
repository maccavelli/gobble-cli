package acpserver

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/maccavelli/gobble-cli/acpclient/acptest"
	"github.com/maccavelli/gobble-cli/llm/llmtest"
	"github.com/maccavelli/gobble-cli/permission"
)

// fullAuto0078 is permissions.full_auto, boring's words (0078-MADR "The
// replies").
const fullAuto0078 = "For full auto, set permissions.allowBypass: true in the global settings (gobble config set " +
	"permissions.allowBypass true), then /mode bypass in a new session: it asks nothing, but deny rules and gobble's limits " +
	"still hold. /permissions allow * global instead allows every tool in every project, unless a project's or the session's " +
	"own rule says otherwise, and within gobble's limits."

// usage0078 is permissions.usage, unchanged.
const usage0078 = "/permissions lists the rules; /permissions remove N removes one; " +
	"/permissions allow|ask|deny RULE [session|project|global] adds one, to the session by default."

// misordered0078 is the whole reply to a scope written first: the command
// in order, in a code span, a blank line, the full-auto line (0078-MADR P4
// to P6, P18).
func misordered0078(command string) string {
	return "The scope goes last: `/permissions " + command + "`.\n\n" + fullAuto0078 + "\n"
}

// usageReply0078 is the reply to any other wrong form (P8a).
const usageReply0078 = usage0078 + "\n\n" + fullAuto0078 + "\n"

// permissions0078 is a session whose /permissions can add to every scope,
// and how to run a command in it.
func permissions0078(t *testing.T) (run func(string) string, global *globalFile) {
	t.Helper()
	cwd := t.TempDir()
	global = &globalFile{}
	perms := PermissionOptions{Store: permission.RuleStore{Path: filepath.Join(t.TempDir(), permission.PermissionsFile)},
		AddGlobal: global.add, RemoveGlobal: global.remove}
	client := &acptest.Client{}
	c := answersAgent(t, llmtest.NewScript(), client, SessionSettings{}, perms, nil)
	id := openSession(t, c, cwd)
	return func(text string) string {
		t.Helper()
		got, _ := slash(t, c, client, id, text)
		return got
	}, global
}

// A scope written first is answered with the command in order and how to
// get full auto, and adds nothing; every form that works today works the
// same (0078-MADR P3 to P9, P17 to P20, Amendment 1).
func TestPermissionsMisordered_0078(t *testing.T) {
	// unchanged runs each input and checks the reply and that no rule was added.
	unchanged := func(t *testing.T, run func(string) string, cases map[string]string) {
		t.Helper()
		before := run("/permissions")
		for in, want := range cases {
			if got := run("/permissions " + in); got != want {
				t.Errorf("%s:\n got %q\nwant %q", in, got, want)
			}
		}
		if after := run("/permissions"); after != before {
			t.Errorf("a rule was added:\nbefore %q\nafter  %q", before, after)
		}
	}
	t.Run("allow_star_global", func(t *testing.T) {
		run, global := permissions0078(t)
		if got := run("/permissions allow * global"); got != "Added allow: * (settings.yaml:10 (global)).\n" {
			t.Fatalf("reply %q", got)
		}
		if texts := global.texts(); !slices.Equal(texts, []string{"allow: *"}) {
			t.Fatalf("global rules %q", texts)
		}
		write := permission.Rule{Tool: "write", Kind: permission.SubjectPath, Subjects: []string{filepath.Join(t.TempDir(), "x.go")}}
		if v := (permission.Engine{}).Evaluate(write); v.Effect != permission.ModeAsk {
			t.Fatalf("with no rule, write is %s, want ask", v.Effect)
		}
		if v := (permission.Engine{Layers: [][]permission.Spec{global.rules}}).Evaluate(write); v.Effect != permission.ModeAllow {
			t.Fatalf("with allow *, write is %s, want allow", v.Effect)
		}
	})
	t.Run("scope_effect_rule", func(t *testing.T) {
		run, _ := permissions0078(t)
		unchanged(t, run, map[string]string{
			"global allow bash(git *)": misordered0078("allow bash(git *) global"),
			"project deny read(.env)":  misordered0078("deny read(.env) project"),
			"session ask x y":          misordered0078("ask x y session"),
		})
	})
	t.Run("scope_effect", func(t *testing.T) {
		run, _ := permissions0078(t)
		unchanged(t, run, map[string]string{
			"global allow": misordered0078("allow RULE global"),
			"project deny": misordered0078("deny RULE project"),
		})
	})
	t.Run("scope_only", func(t *testing.T) {
		run, _ := permissions0078(t)
		unchanged(t, run, map[string]string{"global": misordered0078("allow|ask|deny RULE global")})
	})
	t.Run("scope_unknown", func(t *testing.T) {
		run, _ := permissions0078(t)
		unchanged(t, run, map[string]string{
			"global frob x": misordered0078("allow|ask|deny RULE global"),
			"project frob":  misordered0078("allow|ask|deny RULE project"),
		})
	})
	t.Run("scope_both_ends", func(t *testing.T) {
		run, _ := permissions0078(t)
		unchanged(t, run, map[string]string{
			"global allow x global":  misordered0078("allow x global"),
			"global allow x project": misordered0078("allow x global"),
			"global allow global":    misordered0078("allow RULE global"),
		})
	})
	t.Run("effect_scope", func(t *testing.T) {
		run, _ := permissions0078(t)
		unchanged(t, run, map[string]string{
			"allow global": misordered0078("allow RULE global"),
			"deny project": misordered0078("deny RULE project"),
			"ask session":  misordered0078("ask RULE session"),
		})
	})
	t.Run("usage_has_full_auto", func(t *testing.T) {
		run, _ := permissions0078(t)
		unchanged(t, run, map[string]string{
			"frob": usageReply0078, "bypass": usageReply0078, "allow": usageReply0078, "remove": usageReply0078,
		})
	})
	t.Run("two_stars", func(t *testing.T) {
		run, _ := permissions0078(t)
		unchanged(t, run, map[string]string{"global allow bash(rm * *)": misordered0078("allow bash(rm * *) global")})
	})
	t.Run("scope_remove", func(t *testing.T) {
		run, _ := permissions0078(t)
		unchanged(t, run, map[string]string{"global remove 1": usageReply0078, "project remove": usageReply0078})
	})
	t.Run("case_sensitive", func(t *testing.T) {
		run, _ := permissions0078(t)
		for _, in := range []string{"Global allow x", "ALLOW x"} {
			got := run("/permissions " + in)
			if got != usageReply0078 || strings.Contains(got, "The scope goes last") {
				t.Errorf("%s: %q, want the usage reply", in, got)
			}
		}
	})
	t.Run("dry_speaks_boring", func(t *testing.T) {
		run, _ := permissions0078(t)
		if got := run("/personality dry"); !strings.Contains(got, "dry") {
			t.Fatalf("/personality dry: %q", got)
		}
		if got := run("/permissions global allow bash(git *)"); got != misordered0078("allow bash(git *) global") {
			t.Fatalf("under dry: %q", got)
		}
	})
}
