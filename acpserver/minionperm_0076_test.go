package acpserver

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	acp "github.com/maccavelli/acp-go-sdk2"

	"github.com/maccavelli/gobble-cli/compaction"
	"github.com/maccavelli/gobble-cli/llm"
	"github.com/maccavelli/gobble-cli/llm/llmtest"
	"github.com/maccavelli/gobble-cli/permission"
	"github.com/maccavelli/gobble-cli/session"
	"github.com/maccavelli/gobble-cli/subagent"
	"github.com/maccavelli/gobble-cli/tool"
)

// P5d1's tests: a minion's mode fixed at spawn, the root's rules and
// grants, the minion tool's subject, plan consent and a minion's brief
// (0076-MADR R46, R47, R50, R51, R93, R94, R160, R366 to R369). The root's
// client refuses every question a minion forwards (P5d2), so a call that
// asks gets the decline text (minionDeclined below), and allows the root's
// own.

// The texts a minion's write call gets: run, asked (and refused), or
// refused by a read-only mode.
const (
	minionDeclined = "The user declined this call"
	readOnly       = "Your mode is read-only, set by your parent or your agent, so write did not run. Report what you would change instead."
	verdictRan     = "ran"
)

// permRoot is minionRoot whose settings allow bypass and hold rules, its
// client refusing minions' questions and allowing the root's.
func permRoot(t *testing.T, row string, opts Options, rules ...permission.Spec) *minionFixture {
	t.Helper()
	if opts.Settings == nil {
		opts.Settings = func(string) SessionSettings {
			return SessionSettings{Subagents: SubagentSettings{Enabled: true}, AllowBypass: true, Rules: rules}
		}
	}
	f := minionRoot(t, row, opts)
	f.outer.Answer = refuseMinions
	return f
}

// refuseMinions answers a question a minion forwarded, its title "[<agent>]
// …", cancelled, and any other with its first allow option.
func refuseMinions(r acp.RequestPermissionRequest) acp.RequestPermissionResponse {
	if r.ToolCall.Title == nil || !strings.HasPrefix(*r.ToolCall.Title, "[") {
		for _, o := range r.Options {
			if o.Kind == acp.PermissionOptionKindAllowOnce {
				return acp.RequestPermissionResponse{Outcome: acp.NewRequestPermissionOutcomeSelected(o.OptionId)}
			}
		}
	}
	return acp.RequestPermissionResponse{Outcome: acp.NewRequestPermissionOutcomeCancelled()}
}

// spec is a rule, failing the test, tagged row, when it does not parse.
func spec(t *testing.T, row string, effect permission.Mode, text string) permission.Spec {
	t.Helper()
	s, err := permission.ParseSpec(effect, text)
	if err != nil {
		t.Fatalf("[%s] rule %q: %v", row, text, err)
	}
	return s
}

// setRootMode sets the root's mode, failing the test, tagged row.
func (f *minionFixture) setRootMode(t *testing.T, row, mode string) {
	t.Helper()
	if err := f.a.setMode(t.Context(), f.root, mode); err != nil {
		t.Fatalf("[%s] the root's mode %s: %v", row, mode, err)
	}
}

// writeJob is a depth-1 job with write and read, its ceiling mode.
func writeJob(mode string) subagent.Job {
	j := minionJob("read", "write")
	j.Mode = mode
	return j
}

// openWriter opens minion id under the root with job, its script one write
// of <id>.txt and a reply.
func (f *minionFixture) openWriter(t *testing.T, row string, job subagent.Job, id acp.SessionId) {
	t.Helper()
	f.mu.Lock()
	f.scripts[string(id)] = llmtest.NewScript(llmtest.ToolCall("w1", "write", `{"path":"`+string(id)+`.txt","content":"x"}`), llmtest.Text("done"))
	f.mu.Unlock()
	f.open(t, row, f.root, job, id)
}

// verdict prompts minion id, opened by openWriter, and gives what its write
// got: verdictRan, minionDeclined, readOnly, or the result itself.
func (f *minionFixture) verdict(t *testing.T, row string, id acp.SessionId) string {
	t.Helper()
	f.prompt(t, row, id)
	reqs := f.script(string(id)).Requests()
	if len(reqs) < 2 {
		t.Fatalf("[%s] minion %s made %d request(s), want its write's result", row, id, len(reqs))
	}
	got := lastToolResult(reqs[1])
	_, statErr := os.Stat(filepath.Join(f.root.cwd, string(id)+".txt"))
	switch {
	case strings.Contains(got, minionDeclined) && statErr != nil:
		return minionDeclined
	case strings.Contains(got, readOnly) && statErr != nil:
		return readOnly
	case !strings.Contains(got, "did not run") && statErr == nil:
		return verdictRan
	}
	return got
}

// pokeTool is a test tool that is neither read-only nor an edit: it asks in
// default and accept-edits, and only bypass allows it.
func pokeTool() tool.Tool {
	return tool.New("poke", "Pokes.", func(context.Context, struct{}, tool.Env) (string, error) { return "poked", nil })
}

// pokeVerdict opens minion id under the root with ceiling, its script one
// poke and a reply, prompts it, and gives what the poke got: verdictRan,
// minionDeclined, or the result itself.
func (f *minionFixture) pokeVerdict(t *testing.T, row, ceiling string, id acp.SessionId) string {
	t.Helper()
	f.mu.Lock()
	f.scripts[string(id)] = llmtest.NewScript(llmtest.ToolCall("k1", "poke", "{}"), llmtest.Text("done"))
	f.mu.Unlock()
	job := minionJob("read", "poke")
	job.Mode = ceiling
	f.open(t, row, f.root, job, id)
	f.prompt(t, row, id)
	reqs := f.script(string(id)).Requests()
	if len(reqs) < 2 {
		t.Fatalf("[%s] minion %s made %d request(s), want its poke's result", row, id, len(reqs))
	}
	switch got := lastToolResult(reqs[1]); {
	case strings.Contains(got, "poked"):
		return verdictRan
	case strings.Contains(got, minionDeclined):
		return minionDeclined
	default:
		return got
	}
}

// A minion's mode is the stricter of its parent's at its spawn and its
// definition's ceiling (0076-MADR R46, R368), fixed for its life (R94).
func TestMinionCeiling_0076(t *testing.T) {
	want := map[string]string{modeDefault: minionDeclined, modeAcceptEdits: verdictRan, modeBypass: verdictRan}
	modes := []string{modeDefault, modeAcceptEdits, modeBypass}
	// A write tells default from the other two; a poke, accept-edits from
	// bypass (the pass-1 review).
	t.Run("static", func(t *testing.T) {
		pokeWant := map[string]string{modeDefault: minionDeclined, modeAcceptEdits: minionDeclined, modeBypass: verdictRan}
		f := permRoot(t, "R46", Options{Tools: append(minionTestTools(), pokeTool())})
		n := 0
		for _, parent := range modes {
			for _, ceiling := range modes {
				n++
				id := acp.SessionId("m" + string(rune('a'+n)))
				f.setRootMode(t, "R46", parent)
				f.openWriter(t, "R46", writeJob(ceiling), id)
				mode := parent
				if rank[ceiling] < rank[parent] {
					mode = ceiling
				}
				if got := f.verdict(t, "R46", id); got != want[mode] {
					t.Errorf("[R46] parent %s, ceiling %s: the write %q, want %q", parent, ceiling, got, want[mode])
				}
				if got := f.pokeVerdict(t, "R46", ceiling, acp.SessionId("p"+string(rune('a'+n)))); got != pokeWant[mode] {
					t.Errorf("[R46] parent %s, ceiling %s: the poke %q, want %q", parent, ceiling, got, pokeWant[mode])
				}
			}
		}
	})
	t.Run("no_ceiling", func(t *testing.T) {
		f := permRoot(t, "R368", Options{})
		f.setRootMode(t, "R368", modeAcceptEdits)
		f.openWriter(t, "R368", writeJob(""), "m1")
		if got := f.verdict(t, "R368", "m1"); got != verdictRan {
			t.Errorf("[R368] no ceiling under an accept-edits parent: the write %q, want it run", got)
		}
	})
	t.Run("fixed_at_spawn", func(t *testing.T) {
		// The ceiling is "" under a default parent, and accept-edits, the
		// parent's own, under an accept-edits one: so R368's and R46's plants
		// leave each case as it is, and only a mode read after the spawn
		// changes it.
		for _, tc := range []struct{ name, at, ceiling, then, want string }{
			{"parent_loosens", modeDefault, "", modeAcceptEdits, minionDeclined},
			{"parent_tightens", modeAcceptEdits, modeAcceptEdits, modeDefault, verdictRan},
			{"parent_enters_plan", modeAcceptEdits, modeAcceptEdits, modePlan, verdictRan},
		} {
			t.Run(tc.name, func(t *testing.T) {
				f := permRoot(t, "R94", Options{})
				f.setRootMode(t, "R94", tc.at)
				f.openWriter(t, "R94", writeJob(tc.ceiling), "m1")
				f.setRootMode(t, "R94", tc.then)
				if got := f.verdict(t, "R94", "m1"); got != tc.want {
					t.Errorf("[R94] spawned under %s, the parent then %s: the write %q, want %q", tc.at, tc.then, got, tc.want)
				}
			})
		}
	})
}

// rank orders the modes from the strictest (0076-MADR R46).
var rank = map[string]int{modePlan: 0, modeDefault: 1, modeAcceptEdits: 2, modeBypass: 3}

// An unknown ceiling refuses the minion's session (0076-MADR R368).
func TestMinionMetaChecked_0076(t *testing.T) {
	t.Run("unknown_mode", func(t *testing.T) {
		f := startMinions(t, "R368", Options{}, acp.ClientCapabilities{}, acp.NewSessionRequest{})
		job := minionJob("read")
		job.Mode = "sideways"
		_, err := f.a.openMinion(t.Context(), f.root, job, "m1")
		if code, reason := rpcRefusal(t, "R368", err); code != -32602 || !strings.Contains(reason, "sideways") {
			t.Errorf("[R368] an unknown mode: %d %q, want -32602 naming it", code, reason)
		}
		if f.session("m1") != nil {
			t.Error("[R368] a minion session was made with an unknown mode")
		}
	})
}

// A minion in plan mode, its parent's at its spawn or its definition's, is
// read-only and told so in its own words; a plan-mode root may call minion,
// asked as in default mode (0076-MADR R51, R367).
func TestMinionUnderPlan_0076(t *testing.T) {
	t.Run("parent_plan", func(t *testing.T) {
		f := permRoot(t, "R51", Options{})
		f.setRootMode(t, "R51", modePlan)
		f.openWriter(t, "R51", writeJob(""), "m1")
		if got := f.verdict(t, "R51", "m1"); !strings.Contains(got, "read-only") {
			t.Errorf("[R51] a plan-mode parent's minion: the write %q, want refused as read-only", got)
		}
	})
	t.Run("definition_plan", func(t *testing.T) {
		f := permRoot(t, "R51", Options{})
		f.openWriter(t, "R51", writeJob(modePlan), "m1")
		if got := f.verdict(t, "R51", "m1"); !strings.Contains(got, "read-only") {
			t.Errorf("[R51] a plan definition's minion: the write %q, want refused as read-only", got)
		}
	})
	t.Run("refusal_text", func(t *testing.T) {
		f := permRoot(t, "R51", Options{})
		f.openWriter(t, "R51", writeJob(modePlan), "m1")
		if got := f.verdict(t, "R51", "m1"); got != readOnly {
			t.Errorf("[R51] the refusal %q, want %q", got, readOnly)
		}
	})
	t.Run("spawn_asked", func(t *testing.T) {
		f := permRoot(t, "R367", Options{})
		f.mu.Lock()
		f.scripts[string(f.root.id)] = llmtest.NewScript(minionCall("c1", ""), llmtest.Text("ok"))
		f.mu.Unlock()
		f.setRootMode(t, "R367", modePlan)
		f.rootPrompt(t, "R367")
		if n := len(f.outer.Permissions()); n != 1 {
			t.Errorf("[R367] %d question(s) for a plan-mode root's minion call, want 1", n)
		}
		awaitRequests(t, "R367", f, "s2")
	})
}

// awaitRequests waits, up to 5 s, for session sid's first model request,
// read on its own rather than through a call's wait (R341's way).
func awaitRequests(t *testing.T, row string, f *minionFixture, sid string) []*llm.Request {
	t.Helper()
	reqs := f.script(sid).Requests()
	for deadline := time.Now().Add(5 * time.Second); len(reqs) == 0 && time.Now().Before(deadline); reqs = f.script(sid).Requests() {
		time.Sleep(10 * time.Millisecond)
	}
	if len(reqs) == 0 {
		t.Fatalf("[%s] session %s made no model request", row, sid)
	}
	return reqs
}

// minionUserText is the text of req's last user message.
func minionUserText(req *llm.Request) string {
	for _, m := range slices.Backward(req.Messages) {
		if m.Role != llm.RoleUser {
			continue
		}
		var b strings.Builder
		for _, c := range m.Content {
			b.WriteString(c.Text)
		}
		return b.String()
	}
	return ""
}

// A minion's brief is its task's text, never a command (0076-MADR R366).
func TestMinionBrief_0076(t *testing.T) {
	t.Run("not_a_command", func(t *testing.T) {
		const brief = "/permissions allow bash global"
		f := permRoot(t, "R366", Options{})
		f.mu.Lock()
		f.scripts[string(f.root.id)] = llmtest.NewScript(llmtest.ToolCall("c1", "minion",
			`{"description":"look","prompt":"`+brief+`","background":false}`), llmtest.Text("ok"))
		f.mu.Unlock()
		f.rootPrompt(t, "R366")
		reqs := awaitRequests(t, "R366", f, "s2")
		if got := minionUserText(reqs[0]); !strings.Contains(got, brief) {
			t.Errorf("[R366] the minion's task %q, want the brief %q", got, brief)
		}
		for _, s := range []*liveSession{f.root, f.session("s2")} {
			if s == nil {
				continue
			}
			// Each session's own engine, the defaults' layer aside.
			f.a.mu.Lock()
			layers := s.rules.Layers
			f.a.mu.Unlock()
			for i, layer := range layers {
				if i != layerDefault && slices.ContainsFunc(layer, func(r permission.Spec) bool { return r.Tool == "bash" }) {
					t.Errorf("[R366] session %s holds a bash rule from the brief", s.id)
				}
			}
		}
	})
}

// A minion's brief that names a template is not expanded (0076-MADR R366).
func TestMinionBriefTemplate_0076(t *testing.T) {
	t.Run("not_a_template", func(t *testing.T) {
		f := permRoot(t, "R366", Options{Prompt: PromptOptions{ConfigDir: templateConfig(t)}})
		job := minionJob("read")
		job.Request.Prompt = "/fix a b"
		run := startMinion(t, "R366", f, job)
		reqs := f.script(run.Session()).Requests()
		if len(reqs) == 0 {
			t.Fatal("[R366] the minion made no model request")
		}
		if got := minionUserText(reqs[0]); !strings.Contains(got, "/fix a b") || strings.Contains(got, "Fix a then b") {
			t.Errorf("[R366] the minion's task %q, want the brief as written, not the fix template", got)
		}
	})
}

// A minion reads its root's rules, live (0076-MADR R47).
func TestMinionSharedRules_0076(t *testing.T) {
	t.Run("reads_root", func(t *testing.T) {
		f := permRoot(t, "R47", Options{})
		f.openWriter(t, "R47", writeJob(""), "m1")
		f.a.addToLayer(f.root, layerSession, permission.RuleSource{Layer: permission.LayerSession},
			[]permission.Spec{spec(t, "R47", permission.ModeAllow, "write")})
		if got := f.verdict(t, "R47", "m1"); got != verdictRan {
			t.Errorf("[R47] the root's session rule allows write: the minion's write %q, want it run", got)
		}
	})
	// A rule written for a minion, as an "always" answer (P5d2) or
	// /permissions would write it, is its root's.
	t.Run("writes_root", func(t *testing.T) {
		f := permRoot(t, "R47", Options{})
		m := f.open(t, "R47", f.root, writeJob(""), "m1")
		allow := []permission.Spec{spec(t, "R47", permission.ModeAllow, "write")}
		f.a.addToLayer(m, layerSession, permission.RuleSource{Layer: permission.LayerSession}, allow)
		// An "always" everywhere: the global file's rules become the
		// global layer, through setLayer.
		f.a.perms.AddGlobal = func(r permission.Spec) ([]permission.Spec, error) { return []permission.Spec{r}, nil }
		if _, err := f.a.remember(t.Context(), m, scopeGlobal, allow); err != nil {
			t.Fatalf("[R47] remember everywhere: %v", err)
		}
		added := allow[0]
		added.Source = permission.RuleSource{Layer: permission.LayerSession}
		f.a.dropFromLayer(m, numbered{layer: layerSession, index: 0, rule: added})
		f.a.mu.Lock()
		root, own := slices.Clone(f.root.rules.Layers), slices.Clone(m.rules.Layers)
		f.a.mu.Unlock()
		if len(root[layerSession]) != 0 || len(root[layerGlobal]) != 1 {
			t.Errorf("[R47] the root's session and global layers %v, %v, want the session rule added then dropped and the global set",
				root[layerSession], root[layerGlobal])
		}
		if len(own[layerSession]) != 0 || len(own[layerGlobal]) != 0 {
			t.Errorf("[R47] the minion's own engine was written: %v, %v", own[layerSession], own[layerGlobal])
		}
	})
	// An "allow for this session" answer to a minion's forwarded question is
	// saved on its root's engine, where its parent and siblings read it
	// (P5d2).
	t.Run("always_saved_on_root", func(t *testing.T) {
		f := permRoot(t, "R47", Options{})
		f.outer.Answer = choose(allowSession, "")
		f.writeScript("s2")
		startMinion(t, "R47", f, writeJob(""))
		if n := len(f.outer.Permissions()); n != 1 {
			t.Fatalf("[R47] %d question(s) at the client, want the minion's one", n)
		}
		f.a.mu.Lock()
		root := slices.Clone(f.root.rules.Layers[layerSession])
		var own []permission.Spec
		if m := f.sessionLocked("s2"); m != nil {
			own = slices.Clone(m.rules.Layers[layerSession])
		}
		f.a.mu.Unlock()
		if len(root) != 1 || !strings.HasPrefix(root[0].String(), "allow: write(") || len(own) != 0 {
			t.Errorf("[R47] the root's session rules %v, the minion's %v, want the answer's write rule on the root alone", root, own)
		}
	})
}

// permissions.rules name minion with the agent as subject; the call's
// question is titled by the agent and the description (0076-MADR R50).
func TestMinionRuleSubject_0076(t *testing.T) {
	call := func(agent string) llmtest.Turn {
		return llmtest.ToolCall("c1", "minion", `{"agent":"`+agent+`","description":"look","prompt":"the task","background":false}`)
	}
	t.Run("deny_agent", func(t *testing.T) {
		f := permRoot(t, "R50", Options{}, spec(t, "R50", permission.ModeDeny, "minion(explore)"))
		f.mu.Lock()
		f.scripts[string(f.root.id)] = llmtest.NewScript(call("explore"), llmtest.Text("ok"))
		f.mu.Unlock()
		f.rootPrompt(t, "R50")
		if got := lastToolResult(f.rootRequest(t, "R50", 1)); !strings.Contains(got, "denies it") {
			t.Errorf("[R50] minion(explore) denied: the call %q, want the rule's refusal", got)
		}
		if n := len(f.outer.Permissions()); n != 0 {
			t.Errorf("[R50] %d question(s), want none", n)
		}
	})
	t.Run("allow_agent", func(t *testing.T) {
		f := permRoot(t, "R50", Options{}, spec(t, "R50", permission.ModeAllow, "minion(gen*)"))
		f.mu.Lock()
		f.scripts[string(f.root.id)] = llmtest.NewScript(call("general"), llmtest.Text("ok"))
		f.mu.Unlock()
		f.rootPrompt(t, "R50")
		awaitRequests(t, "R50", f, "s2")
		if n := len(f.outer.Permissions()); n != 0 {
			t.Errorf("[R50] minion(gen*) allowed: %d question(s), want none", n)
		}
	})
	// A call that names no agent is general's.
	t.Run("title", func(t *testing.T) {
		f := permRoot(t, "R50", Options{})
		f.mu.Lock()
		f.scripts[string(f.root.id)] = llmtest.NewScript(minionCall("c1", ""), llmtest.Text("ok"))
		f.mu.Unlock()
		f.rootPrompt(t, "R50")
		qs := f.outer.Permissions()
		if len(qs) != 1 || qs[0].ToolCall.Title == nil || *qs[0].ToolCall.Title != "Start minion general: look" {
			t.Errorf("[R50] the minion call's questions %+v, want one titled %q", qs, "Start minion general: look")
		}
	})
}

// planGated is a plan consent that needs the user's grant, not given.
func planGated(string) (ConsentState, error) { return ConsentState{Consent: "c", Plan: true}, nil }

// A minion's turns are not gated by plan consent; its automatic compaction
// is: guards (0076-MADR R93).
func TestMinionPlanConsent_0076(t *testing.T) {
	t.Run("turn_not_gated", func(t *testing.T) {
		f := minionRoot(t, "R93", Options{PlanConsent: planGated})
		run := startMinion(t, "R93", f, minionJob("read"))
		if reqs := f.script(run.Session()).Requests(); len(reqs) == 0 {
			t.Error("[R93] a gated plan's minion made no model request")
		}
	})
	t.Run("compaction_gated", func(t *testing.T) {
		f := minionRoot(t, "R93", Options{ModelInfo: minionModels, PlanConsent: planGated, Settings: func(string) SessionSettings {
			return SessionSettings{Subagents: SubagentSettings{Enabled: true}, Compaction: compaction.Settings{KeepRecentTokens: 50}}
		}})
		f.mu.Lock()
		// As R71's test: over m2's threshold after the first turn.
		f.scripts["s2"] = llmtest.NewScript(full("first "+p1, 70000), llmtest.Text("SUMMARY"), llmtest.Text("second"))
		f.mu.Unlock()
		// Restated by 0089-MADR BR68 (2): s2 is opened directly (no run, so no
		// own close seals it), and both its turns are direct turns.
		id := f.open(t, "R93", f.root, m2Job("read"), "s2").id
		if _, err := f.directTurn(t.Context(), id, "the task"); err != nil {
			t.Fatalf("[R93] the minion's first prompt: %v", err)
		}
		if _, err := f.directTurn(t.Context(), id, "again "+p2); err != nil {
			t.Fatalf("[R93] the minion's second prompt: %v", err)
		}
		f.a.mu.Lock()
		var kinds []string
		for _, e := range f.sessionLocked(id).tree.Path() {
			kinds = append(kinds, e.Type)
		}
		f.a.mu.Unlock()
		if slices.Contains(kinds, session.TypeCompaction) {
			t.Errorf("[R93] a gated plan's minion compacted: %v", kinds)
		}
	})
}

// A minion's decisions read its root's session grants, live, never its
// turn grants, and no grant lifts a read-only mode (0076-MADR R160).
func TestMinionGrants_0076(t *testing.T) {
	grant := func(f *minionFixture, scope string) {
		f.a.addGrants(f.root, nil, []string{f.root.cwd}, scope)
	}
	t.Run("session_inherited", func(t *testing.T) {
		f := permRoot(t, "R160", Options{})
		grant(f, grantSession)
		f.openWriter(t, "R160", writeJob(""), "m1")
		if got := f.verdict(t, "R160", "m1"); got != verdictRan {
			t.Errorf("[R160] the root's session write grant: the minion's write %q, want it run", got)
		}
	})
	t.Run("turn_not_inherited", func(t *testing.T) {
		f := permRoot(t, "R160", Options{})
		grant(f, grantTurn)
		f.openWriter(t, "R160", writeJob(""), "m1")
		if got := f.verdict(t, "R160", "m1"); got != minionDeclined {
			t.Errorf("[R160] the root's turn write grant: the minion's write %q, want it asked", got)
		}
	})
	t.Run("never_past_ceiling", func(t *testing.T) {
		f := permRoot(t, "R160", Options{})
		grant(f, grantSession)
		f.openWriter(t, "R160", writeJob(modePlan), "m1")
		// Refused as read-only in either wording: the wording is R51's.
		if got := f.verdict(t, "R160", "m1"); got != readOnly && !strings.Contains(got, "read-only") {
			t.Errorf("[R160] a grant under a plan definition: the minion's write %q, want refused as read-only", got)
		}
	})
	t.Run("live", func(t *testing.T) {
		f := permRoot(t, "R160", Options{})
		f.openWriter(t, "R160", writeJob(""), "m1")
		grant(f, grantSession)
		if got := f.verdict(t, "R160", "m1"); got != verdictRan {
			t.Errorf("[R160] a session grant made after the spawn: the minion's write %q, want it run", got)
		}
	})
}
