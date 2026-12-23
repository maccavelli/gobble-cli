package cli

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/maccavelli/gobble-cli/llm"
	"github.com/maccavelli/gobble-cli/llm/catalog"
	"github.com/maccavelli/gobble-cli/llm/provider"
)

// modelPick is what --provider, --model and --thinking chose for the run
// (0005-PLAN F4-2c): the model's provider and id, and the thinking level;
// each empty when not given.
type modelPick struct {
	Provider, Model, Thinking string
}

// pickModel resolves --provider and --model by Pi's rules over the offline
// model set, with Pi's warning for a custom id. --thinking wins over a
// ":level" suffix. A resolution error is a usage error.
func (e *runEnv) pickModel(f *ModelFlags) (modelPick, error) {
	if f.Model == "" {
		return modelPick{Thinking: f.Thinking}, nil
	}
	res, err := e.resolveModel(f.Provider, f.Model, f.Thinking)
	if err != nil {
		return modelPick{}, usageErrorf("%v", err)
	}
	if res.Warning != "" {
		e.out.Warnf("%s", res.Warning)
	}
	e.rememberModel(res.Model.Provider + "/" + res.Model.ID) // --model chooses too (0025-MADR D3)
	return modelPick{Provider: res.Model.Provider, Model: res.Model.ID, Thinking: cmp.Or(f.Thinking, res.Level)}, nil
}

// planTombstone is the one openai model a plan session's set holds when its
// listing gave none: it keeps "openai" a provider the resolver knows, so an
// exact openai/<id> is taken as given (0085-MADR S38), and its id is one no
// pattern can match.
const planTombstone = "\x00"

// planProvider is the provider whose credential can be a ChatGPT plan session.
const planProvider = "openai"

// resolveModel is catalog.ResolveModel over the offline set (0005-PLAN F4-2c).
// When openai's credential is a ChatGPT plan session, openai's models in the
// set are the plan's own: the kept listing of that kind and account, else the
// run's live listing, never gobble's static ones, so a listed slug wins; an
// exact openai/<id> that matches nothing is taken as given with no custom-id
// warning (0085-MADR S37, S38). An API key's resolution is unchanged (S39).
func (e *runEnv) resolveModel(prov, model, thinking string) (catalog.Resolution, error) {
	mj := e.modelsJSON()
	set := offlineModels(e.ctx, mj)
	var ids []string
	var plan bool
	if named := e.namedProvider(prov, model); named == "" || named == planProvider {
		// Another provider's --model asks nothing of openai's listing (pass 2).
		ids, plan = e.planListed()
	}
	if plan {
		set = slices.DeleteFunc(set, func(m llm.Model) bool { return m.Provider == planProvider })
		for _, id := range append(slices.Clone(ids), mj.Models(planProvider)...) {
			set = append(set, provider.ModelInfoContext(e.ctx, planProvider, "", id, mj))
		}
		if !slices.ContainsFunc(set, func(m llm.Model) bool { return m.Provider == planProvider }) {
			set = append(set, llm.Model{Provider: planProvider, ID: planTombstone})
		}
	}
	res, err := catalog.ResolveModel(prov, model, thinking, set, e.hasCredential)
	if err == nil && res.Model.ID == planTombstone {
		// An empty pattern ("openai/", "openai/:high") matches everything, the
		// placeholder included; it names no model, so nothing is chosen
		// (0085-MADR S38 takes an id as given, and "" is none).
		//lint:ignore ST1005 Pi's own words for a model not found, capitalised (0005-PLAN F4-2c; 0085-MADR S38)
		return catalog.Resolution{}, fmt.Errorf("Model %q not found. Use --list-models to see available models.", model) //nolint:staticcheck,revive // as the lint:ignore above
	}
	if plan && err == nil && res.Custom && res.Model.Provider == planProvider {
		res.Warning = ""
	}
	return res, err
}

// namedProvider is the provider --provider or an id/ prefix of --model names,
// as gobble's id for it, a models.json chat server's included, or "" when none
// is named.
func (e *runEnv) namedProvider(prov, model string) string {
	name := prov
	if name == "" {
		before, _, ok := strings.Cut(model, "/")
		if !ok {
			return ""
		}
		name = before
	}
	if id, ok := catalog.ProviderID(name); ok {
		return id
	}
	for _, s := range e.modelsJSON().ChatServers() {
		if strings.EqualFold(s.ID, name) {
			return s.ID
		}
	}
	return ""
}

// planListed are the ids openai's plan session lists, and whether openai's
// credential is such a session: the kept listing of its kind and account,
// else the run's live listing, which the SDK bounds at 10 s.
func (e *runEnv) planListed() ([]string, bool) {
	// chooseWith fails for a provider with no credential (llm/provider/ambient.go:43-44).
	sel, err := e.chooseWith(planProvider)
	if err != nil {
		return nil, false
	}
	l := e.modelListing(sel)
	if !l.plan {
		return nil, false
	}
	if ids := firstNonEmpty(l.kept.usable, l.kept.models); len(ids) > 0 {
		return ids, true
	}
	if r := l.get(); r.Live {
		return firstNonEmpty(r.Usable, r.Models), true
	}
	return nil, true
}

// firstNonEmpty is the first of lists that holds an id, or nil.
func firstNonEmpty(lists ...[]string) []string {
	for _, l := range lists {
		if len(l) > 0 {
			return l
		}
	}
	return nil
}

// offlineModels is the offline model set (0005-PLAN F4-2c decision 2): each
// key provider's known models, then models.json's, each with what the
// catalog knows of it, and no request made; ctx bounds the lookups.
func offlineModels(ctx context.Context, mj *catalog.ModelsJSON) []llm.Model {
	var out []llm.Model
	for _, p := range provider.KeyProviders() {
		for _, id := range withModelsJSON(provider.KnownModels(p), mj, p) {
			out = append(out, provider.ModelInfoContext(ctx, p, "", id, mj))
		}
	}
	for _, srv := range mj.ChatServers() {
		for _, id := range mj.Models(srv.ID) {
			out = append(out, provider.ModelInfoContext(ctx, srv.ID, "", id, mj))
		}
	}
	return out
}

// chosenProvider is the run's provider: --model's, else where the run
// starts, by the defaultProvider setting, the recent models or the registry's
// order (0025-MADR D3); empty with no credential and no setting.
func (e *runEnv) chosenProvider() string { return cmp.Or(e.pick.Provider, e.startProvider()) }

// defaultModel is the defaultModel setting as provider id's new-session
// model: used with defaultProvider when ids, the model choice, or the
// offline set holds it; otherwise "", with one warning. --model leaves it
// unread (0005-PLAN F4-2c decision 7).
func (e *runEnv) defaultModel(id string, ids []string) string {
	s := e.processSettings("").Settings
	if s.DefaultModel == "" || e.pick.Model != "" {
		return ""
	}
	switch {
	case s.DefaultProvider == "":
		e.defaultModelOnce.Do(func() { e.warnf("defaultModel %s is ignored: it needs defaultProvider", s.DefaultModel) })
	case slices.Contains(ids, s.DefaultModel) || slices.Contains(withModelsJSON(provider.KnownModels(id), e.modelsJSON(), id), s.DefaultModel):
		return s.DefaultModel
	default:
		e.defaultModelOnce.Do(func() {
			e.warnf("defaultModel %s is not a model of %s that gobble knows, so a new session starts with its first listed model", s.DefaultModel, id)
		})
	}
	return ""
}

// noCredentialMessage names the variable the run's provider needs: --model's,
// the defaultProvider setting's, or, with neither, the variables the
// ambient provider reads; and, when auth.json exists but could not be read
// or parsed, its error, which names the path and the fix (0092-MADR A1).
func (e *runEnv) noCredentialMessage() string {
	return e.noCredentialVars() + e.authJSONSuffix()
}

// authJSONSuffix is "; " and auth.json's error when the run's resolver has
// no auth.json although the file exists, else "" (0092-MADR A1).
func (e *runEnv) authJSONSuffix() string {
	if err := e.authJSONError(); err != nil {
		return "; " + err.Error()
	}
	return ""
}

// noCredentialVars is noCredentialMessage without auth.json's error.
func (e *runEnv) noCredentialVars() string {
	if v := provider.CredentialVar(e.pick.Provider); v != "" {
		return "no model credential: --model is " + e.pick.Provider + "/" + e.pick.Model + "; set " + v
	}
	if preferred := e.defaultProvider(); preferred != "" {
		if v := provider.CredentialVar(preferred); v != "" {
			return "no model credential: defaultProvider is " + preferred + "; set " + v
		}
	}
	return "no model credential: set one of " + strings.Join(provider.CredentialVars(), ", ")
}
