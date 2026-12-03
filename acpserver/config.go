package acpserver

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"slices"
	"time"

	acp "github.com/maccavelli/acp-go-sdk2"

	"github.com/maccavelli/gobble-cli/compaction"
	"github.com/maccavelli/gobble-cli/jsonx"
	"github.com/maccavelli/gobble-cli/llm"
	"github.com/maccavelli/gobble-cli/llm/catalog"
	"github.com/maccavelli/gobble-cli/llm/provider"
	"github.com/maccavelli/gobble-cli/permission"
	"github.com/maccavelli/gobble-cli/personality"
	"github.com/maccavelli/gobble-cli/session"
)

// Config option ids, which are also their categories (0008-MADR D19 item 4).
const (
	configModel    = "model"
	configThinking = "thought_level"
)

// thinkingOff is the level of a session that asks for no reasoning.
const thinkingOff = "off"

// thinkingDefault is the level that sends no reasoning setting: a new
// session's when its settings name none, and a replayed session's when its
// file records none (0074-MADR R25, R26).
const thinkingDefault = "default"

// cacheShort is a session's cacheRetention when its settings name none
// (0021-MADR D3).
const cacheShort = "short"

// cacheOf is a cacheRetention setting's hint: none asks for nothing; short
// and long are llm's values, as any other is, for the SDK to refuse
// (0021-MADR D1, D3).
func cacheOf(setting string) llm.CacheRetention {
	if setting == "none" {
		return llm.CacheNone
	}
	return llm.CacheRetention(setting)
}

// modelOf is what the catalog knows of providerID's model, read from s's
// document; nil s reads the current one (0072-MADR D19, M80).
func (a *Agent) modelOf(s *liveSession, providerID, model string) llm.Model {
	return a.info(a.dataOf(s), providerID, model)
}

// levelsOf are the thinking levels providerID's model offers: default, then
// its own by Pi's rule (catalog.Levels); a model the catalog does not know
// offers default and off to xhigh (0074-MADR R25).
func (a *Agent) levelsOf(s *liveSession, providerID, model string) []string {
	return catalog.Levels(a.modelOf(s, providerID, model))
}

// provOf is s's provider: the one it switched to, or the run's
// (0025-MADR D1). a.mu must not be held.
func (a *Agent) provOf(s *liveSession) string {
	a.mu.Lock()
	id := s.providerID
	a.mu.Unlock()
	return cmpOr(id, a.models().Provider)
}

// SessionSettings are the settings a session takes when it starts
// (0018-MADR D16, D17). A zero field takes the agent's default.
type SessionSettings struct {
	// SteeringMode and FollowUpMode are the queue modes: one-at-a-time or
	// all.
	SteeringMode, FollowUpMode string
	// Thinking is a new session's level; a loaded or resumed session keeps
	// its history's.
	Thinking string
	// CacheRetention is the prompt cache the session's turns ask for:
	// none, short or long (0021-MADR D3).
	CacheRetention string
	// Compaction is the compaction settings, /compact's and the automatic
	// trigger's (0005-PLAN F5-2).
	Compaction compaction.Settings
	// AutoCompactionOff turns automatic compaction off, the trigger and the
	// overflow's recovery; zero is on (0005-PLAN F5-2 decision 8).
	AutoCompactionOff bool
	// MCPStartupWait bounds the first prompt's wait for MCP servers.
	MCPStartupWait time.Duration
	// MCPStopGrace and MCPStopTimeout are a stdio server's stop timings;
	// zero leaves mcpclient's own.
	MCPStopGrace, MCPStopTimeout time.Duration
	// Retry is the session's retry settings (0005-PLAN F5-1). Settings never
	// give a zero one, whose base delay is none.
	Retry llm.Retry
	// Personality is the session's personality, by name: one of
	// Options.Personalities, or one of boring's names; empty is boring
	// (0022-MADR D1, D17).
	Personality string
	// BombasticAccepted says the user has agreed to a level-5 personality,
	// so it is not asked (0022-MADR D10).
	BombasticAccepted bool
	// ProjectRoot is the session's project root, and Trust whether it is
	// trusted, with the step that decided; zero is not trusted, told no
	// one (0005-PLAN F6-1 decisions 1 and 2).
	ProjectRoot string
	Trust       permission.TrustDecision
	// Project is a trusted project's own overrides; nil is none
	// (decision 8).
	Project *ProjectOverrides
	// Rules are the permission rules of the global settings file, a
	// trusted project's and --set, in that order, each with its source
	// (0005-PLAN F6-2 decisions 2 and 4).
	Rules []permission.Spec
	// AllowBypass offers the bypass mode (0005-PLAN F6-4 decision 2).
	AllowBypass bool
	// NoAutoResize is images.autoResize off. Zero resizes (0036-MADR D8).
	NoAutoResize bool
	// Subagents are the session's minion settings (0076-MADR R312).
	Subagents SubagentSettings
	// Home and ConfigDir place gobble's protected paths, ~/.ssh and the
	// config directory's files (decision 5); "" is the user's home and
	// PromptOptions.ConfigDir.
	Home, ConfigDir string
}

// SubagentLimits are the minion settings read once at process start
// (0076-MADR R312).
type SubagentLimits struct {
	// MaxConcurrent minions run at once at each level; the hand-off gives at
	// least 1 (R311).
	MaxConcurrent int
	// MaxDepth is 1 or 2.
	MaxDepth int
}

// SubagentSettings are a session's minion settings, as the subagents.*
// keys give them (0076-MADR R35, R230, R308, R312).
type SubagentSettings struct {
	Enabled bool
	// Model is the provider/model, bare id or class a minion runs on when
	// neither its call nor its agent names one; empty is the parent's.
	Model string
	// Models are the owner's patterns and ProjectModels a trusted
	// project's: a model must match both lists, an empty one matching
	// every model (R308).
	Models, ProjectModels []string
	MaxToolCalls          int
	// Budget is US dollars as checked text, digits with an optional
	// fraction; "0" is off (R305).
	Budget    string
	Isolation string
	// WorktreeRoot is as written, ~ unexpanded; empty is gobble's state
	// directory.
	WorktreeRoot     string
	WorktreeInclude  []string
	WorktreeKeepDays int
	LockWait         time.Duration
	Resources        []string
	TasksMax         int
	TasksPerMinion   int
}

// withSubagentDefaults is s with each zero field the settings' loader
// refuses given its default; a zero it accepts, enabled false, keepDays 0
// or lockWaitMs 0, is kept (0076-MADR R325).
func withSubagentDefaults(s SubagentSettings) SubagentSettings {
	d := subagentDefaults
	s.MaxToolCalls = cmp.Or(s.MaxToolCalls, d.MaxToolCalls)
	s.Budget = cmp.Or(s.Budget, d.Budget)
	s.Isolation = cmp.Or(s.Isolation, d.Isolation)
	s.TasksMax = cmp.Or(s.TasksMax, d.TasksMax)
	s.TasksPerMinion = cmp.Or(s.TasksPerMinion, d.TasksPerMinion)
	return s
}

// subagentLimits are l with each zero field its default, the settings'
// (subagentdefaults_gen.go; 0076-MADR R325, R334).
func subagentLimits(l SubagentLimits) SubagentLimits {
	d := subagentLimitDefaults
	return SubagentLimits{MaxConcurrent: cmp.Or(l.MaxConcurrent, d.MaxConcurrent), MaxDepth: cmp.Or(l.MaxDepth, d.MaxDepth)}
}

// sessionSettings are the settings for a session in cwd: Options.Settings',
// each zero field filled from today's defaults, Options.Compaction and
// MCPOptions.StartupWait among them, so a partial value never mixes
// defaults. A nil Options.Settings is today's defaults.
func (a *Agent) sessionSettings(cwd string) SessionSettings {
	var s SessionSettings
	if a.settings != nil {
		s = a.settings(cwd)
	} else {
		s.Subagents = subagentDefaults
	}
	s.Subagents = withSubagentDefaults(s.Subagents)
	s.SteeringMode = cmp.Or(s.SteeringMode, queueOneAtATime)
	s.FollowUpMode = cmp.Or(s.FollowUpMode, queueOneAtATime)
	s.Thinking = cmp.Or(s.Thinking, thinkingDefault)
	s.CacheRetention = cmp.Or(s.CacheRetention, cacheShort)
	s.Compaction.ReserveTokens = cmp.Or(s.Compaction.ReserveTokens, a.compaction.ReserveTokens)
	s.Compaction.KeepRecentTokens = cmp.Or(s.Compaction.KeepRecentTokens, a.compaction.KeepRecentTokens)
	s.MCPStartupWait = cmp.Or(s.MCPStartupWait, a.mcp.StartupWait, DefaultStartupWait)
	if s.Retry == (llm.Retry{}) {
		s.Retry = llm.DefaultRetry
	}
	if home, err := os.UserHomeDir(); s.Home == "" && err == nil { // none places no ~/.ssh
		s.Home = home
	}
	s.ConfigDir = cmp.Or(s.ConfigDir, a.prompt.ConfigDir)
	return s
}

// voiceOf is the session's voice: its settings' personality, or boring,
// with a log line, for a name no personality has (0022-PLAN P2).
func (a *Agent) voiceOf(ss SessionSettings) *personality.Voice {
	set := a.personalities
	if ss.Project != nil && ss.Project.Personalities != nil {
		set = ss.Project.Personalities
	}
	v, err := set.New(personality.Options{Name: ss.Personality})
	if err != nil {
		a.logger.Warn("personality", slog.String("error", err.Error()))
		return nil
	}
	return v
}

// sessionQueue is a session's queues in its settings' modes (0018-PLAN P5
// deviation 18).
func sessionQueue(ss SessionSettings) *queue {
	q := newQueue()
	q.setSteeringMode(ss.SteeringMode)
	q.setFollowUpMode(ss.FollowUpMode)
	return q
}

// ModelChoice is the models a session may choose from: the provider's id,
// its curated models, and the default. A zero ModelChoice offers no model
// option.
type ModelChoice struct {
	Provider string
	Models   []string
	Default  string
	// Providers are every provider with its state and models, the session's
	// among them (0025-MADR D1, D4). Empty is Provider's alone, live.
	Providers []ProviderChoice
	// Recent are the user's recent models as provider/model refs, newest
	// first (0025-MADR D3).
	Recent []string
}

// configOptions are s's config options: model, when there are models to
// choose, grouped (0025-MADR D5), and thought_level, the model's levels
// with the session's clamped to them, each a select with a category (D19
// item 4). a.mu must not be held.
func (a *Agent) configOptions(s *liveSession) []acp.SessionConfigOption {
	model, thinking := a.choices(s)
	prov := a.provOf(s)
	var out []acp.SessionConfigOption
	if picks := a.choice().picks(); len(picks) > 0 {
		out = append(out, modelOption(refOf(prov, model), picks, func(p, m string) *string { return a.describeModel(s, p, m) }))
	}
	levels := a.levelsOf(s, prov, model)
	return append(out, selectOption(configThinking, "Thinking", acp.SessionConfigOptionCategoryThoughtLevel,
		catalog.Clamp(levels, thinking), levels))
}

func selectOption(id, name string, category acp.SessionConfigOptionCategory, current string, values []string) acp.SessionConfigOption {
	opts := make(acp.SessionConfigSelectOptionsUngrouped, len(values))
	for i, v := range values {
		opts[i] = acp.SessionConfigSelectOption{Name: v, Value: acp.SessionConfigValueId(v)}
	}
	return acp.SessionConfigOption{Select: &acp.SessionConfigOptionSelect{
		Id: acp.SessionConfigId(id), Name: name, Category: &category, Type: "select",
		CurrentValue: acp.SessionConfigValueId(current),
		Options:      acp.SessionConfigSelectOptions{Ungrouped: &opts},
	}}
}

// modelOption is the model option, grouped as /model lists it: the recent
// models, then each usable provider's, its values provider/model refs
// (0025-MADR D1, D5), each described by describe (0066-MADR D6).
func modelOption(current string, picks []pick, describe func(provider, model string) *string) acp.SessionConfigOption {
	var groups acp.SessionConfigSelectOptionsGrouped
	for _, p := range picks {
		if len(groups) == 0 || groups[len(groups)-1].Name != p.section {
			gid := p.provider // a group's id is its provider's, or recent
			if p.section == sectionRecent {
				gid = "recent"
			}
			groups = append(groups, acp.SessionConfigSelectGroup{Group: acp.SessionConfigGroupId(gid), Name: p.section})
		}
		ref := refOf(p.provider, p.model)
		g := &groups[len(groups)-1]
		g.Options = append(g.Options, acp.SessionConfigSelectOption{Name: ref, Value: acp.SessionConfigValueId(ref),
			Description: describe(p.provider, p.model)})
	}
	category := acp.SessionConfigOptionCategoryModel
	return acp.SessionConfigOption{Select: &acp.SessionConfigOptionSelect{
		Id: acp.SessionConfigId(configModel), Name: "Model", Category: &category, Type: "select",
		CurrentValue: acp.SessionConfigValueId(current),
		Options:      acp.SessionConfigSelectOptions{Grouped: &groups},
	}}
}

// describeModel is a model option's description, "context N · max-out M",
// each "unknown" when not known, from Options.CachedLimits, which starts no
// request; nil with no hook (0066-MADR D6, S19; 0071-MADR P46). The window is
// Window, else Input; the output a turn's, StreamedOutput, else Output. It
// reads s's document (0072-MADR M80).
func (a *Agent) describeModel(s *liveSession, providerID, model string) *string {
	if a.cachedLimits == nil {
		return nil
	}
	l := a.cachedLimits(a.dataOf(s), providerID, model)
	window, out := l.Window, l.StreamedOutput
	if !window.Known {
		window = l.Input
	}
	if !out.Known {
		out = l.Output
	}
	count := func(f llm.LimitFact) string {
		if !f.Known || f.Tokens <= 0 {
			return "unknown"
		}
		return thousands(int64(f.Tokens))
	}
	d := "context " + count(window) + " · max-out " + count(out)
	return &d
}

// setConfig sets the model or the thinking level from the session's next
// prompt and records the change (model_change, thinking_level_change)
// before anything reports it. A new model clamps the session's level to its
// own, recorded only when that changes it, as Pi does (0005-PLAN F4-2a). It
// is the one path of set_config_option, /model and /thinking.
func (a *Agent) setConfig(ctx context.Context, s *liveSession, id, value string) ([]acp.SessionConfigOption, error) {
	choice := a.choice()
	model, think := a.choices(s)
	cur := a.provOf(s)
	var entries []session.Entry
	switch id {
	case configModel:
		// A value is a provider/model ref, or the session provider's bare id;
		// another provider's model switches the session to it, its provider
		// built first, so a failure leaves the session as it was (0025-MADR
		// D1).
		prov, m := cur, value
		ps := choice.providerList()
		if p, mm, ok := splitRef(value, ps); ok && p != "" {
			prov, m = p, mm
		}
		if i := slices.IndexFunc(ps, func(x ProviderChoice) bool { return x.ID == prov }); i >= 0 && !ps[i].State.Usable() {
			return nil, &switchError{ref: refOf(prov, m), err: errors.New(joinReason(string(ps[i].State), ps[i].Reason))}
		}
		if !slices.Contains(a.modelsOf(prov), m) {
			return nil, invalidParams(s.id, fmt.Sprintf("unknown model %q", value))
		}
		var built llm.Provider
		var builtWith *provider.ModelData
		if prov != cur {
			var err error
			if built, builtWith, err = a.buildProvider(s, prov); err != nil {
				return nil, &switchError{ref: refOf(prov, m), err: err}
			}
		}
		clamped := catalog.Clamp(a.levelsOf(s, prov, m), think)
		a.mu.Lock()
		if m != s.model || prov != cur { // a new model's window may fit (0005-PLAN F5-2 decision 11)
			s.pause, s.pauseErr = pauseNone, ""
		}
		if prov != cur {
			s.providerID, s.provider, s.builtWith = prov, built, builtWith
		}
		s.model, s.think = m, clamped
		a.mu.Unlock()
		a.discoverModels(ctx, s, prov, m, false) // a model switch discovers; a thinking change does not (0066-MADR D2)
		value = refOf(prov, m)
		entries = append(entries, session.Entry{Type: session.TypeModelChange, Provider: prov, ModelID: m})
		if clamped != think {
			entries = append(entries, session.Entry{Type: session.TypeThinkingLevelChange, ThinkingLevel: clamped})
		}
	case configThinking:
		if !slices.Contains(a.levelsOf(s, cur, model), value) {
			return nil, invalidParams(s.id, fmt.Sprintf("unknown thinking level %q", value))
		}
		a.mu.Lock()
		s.think = value
		a.mu.Unlock()
		entries = append(entries, session.Entry{Type: session.TypeThinkingLevelChange, ThinkingLevel: value})
	default:
		return nil, invalidParams(s.id, fmt.Sprintf("unknown config option %q", id))
	}
	for _, e := range entries {
		if err := s.append(ctx, a.now(), e); err != nil {
			return nil, appendFailed(err)
		}
	}
	if id == configModel && a.rememberModel != nil {
		a.rememberModel(value)
	}
	return a.configOptions(s), nil
}

// switchError is a switch to another provider's model that could not be
// made: the provider is not usable, or could not be built (0025-MADR D1).
type switchError struct {
	ref string
	err error
}

func (e *switchError) Error() string { return fmt.Sprintf("Cannot switch to %s: %v", e.ref, e.err) }

func (e *switchError) Unwrap() error { return e.err }

// buildProvider builds provider id's model for s, with s's document, which
// it returns beside it: the run's through Provider, another through
// ProviderFor (0025-MADR D1; 0072-MADR M86).
func (a *Agent) buildProvider(s *liveSession, id string) (llm.Provider, *provider.ModelData, error) {
	data := a.dataOf(s)
	a.mu.Lock()
	retry := s.retry
	a.mu.Unlock()
	var p llm.Provider
	var err error
	switch {
	case id == a.models().Provider && a.provider != nil:
		p, err = a.provider(data, string(s.id), retry)
	case id == a.models().Provider, a.providerFor == nil:
		return nil, nil, ErrNoProvider
	default:
		p, err = a.providerFor(data, id, string(s.id), retry)
	}
	return p, data, err
}

// Override is a run's own model and thinking level, --model's and
// --thinking's, which win over every session the agent opens (0005-PLAN
// F4-2c). Provider is the model's provider; an empty field is not given.
type Override struct {
	Provider, Model, Thinking string
	// Mode is a session's mode at its start, --mode's; a mode the session
	// does not offer starts it in default (0005-PLAN F6-4 decisions 6, 7).
	Mode string
}

// applyOverride sets a session its history restored to the agent's
// Override, and records each change as /model and /thinking record one. A
// model that differs is set; then the level is Thinking clamped to the
// model's, or, with no Thinking, the session's own clamped when the model
// changed, as Pi clamps it (agent-session.ts:2527-2549). A zero Override
// does nothing.
func (a *Agent) applyOverride(ctx context.Context, s *liveSession) error {
	o := a.override
	if o == (Override{}) {
		return nil
	}
	model, think := a.choices(s)
	var entries []session.Entry
	prov := a.provOf(s)
	changed := o.Model != "" && (o.Model != model || o.Provider != "" && o.Provider != prov)
	if changed {
		model, prov = o.Model, cmpOr(o.Provider, prov)
		entries = append(entries, session.Entry{Type: session.TypeModelChange, Provider: o.Provider, ModelID: model})
	}
	level := think
	switch {
	case o.Thinking != "":
		level = catalog.Clamp(a.levelsOf(s, prov, model), o.Thinking)
	case changed:
		level = catalog.Clamp(a.levelsOf(s, prov, model), think)
	}
	if level != think {
		entries = append(entries, session.Entry{Type: session.TypeThinkingLevelChange, ThinkingLevel: level})
	}
	a.mu.Lock()
	if changed && prov != cmpOr(s.providerID, a.models().Provider) {
		s.providerID, s.provider = prov, nil // the run's model, --model's (0025-MADR D1)
	}
	s.model, s.think = model, level
	a.mu.Unlock()
	for _, e := range entries {
		if err := s.append(ctx, a.now(), e); err != nil {
			return appendFailed(err)
		}
	}
	return nil
}

// choices is the session's model and thinking level. setConfig changes them
// from any request's goroutine, so both are read under a.mu (0002-PLAN
// Phase 7, deviation 1).
func (a *Agent) choices(s *liveSession) (model, think string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return s.model, s.think
}

// newSessionMeta is session/new's _meta.gobble: a chosen session id, a
// session to fork, and a name (0002-PLAN Phase 4, owner's decision of
// 2026-10-06).
type newSessionMeta struct {
	SessionID, ForkFrom, Name string
}

func readNewSessionMeta(meta map[string]any) newSessionMeta {
	g, _ := jsonx.Member[map[string]any](meta, gobble) //nolint:errcheck // absent or not an object is none
	str := func(k string) string {
		s, _ := jsonx.Member[string](g, k) //nolint:errcheck // absent or not a string is none
		return s
	}
	return newSessionMeta{SessionID: str("sessionId"), ForkFrom: str("forkFrom"), Name: str("name")}
}

// minionMember is session/new's _meta.gobble.minion as it was sent, and
// whether it was sent at all, whatever its shape (0076-MADR R19, R328).
func minionMember(meta map[string]any) (any, bool) {
	g, _ := jsonx.Member[map[string]any](meta, gobble) // absent or not an object is none
	v, ok := g[metaMinion]
	return v, ok
}

// parseTimestamp reads an entry timestamp, or gives the zero time.
func parseTimestamp(ts string) time.Time {
	t, err := time.Parse(time.RFC3339, ts)
	if err != nil {
		return time.Time{}
	}
	return t
}
