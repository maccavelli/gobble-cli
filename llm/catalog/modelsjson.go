package catalog

import (
	"bytes"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/maccavelli/gobble-cli/jsonx"
	"github.com/maccavelli/gobble-cli/llm"
)

// ModelsJSON is a parsed models.json, in Pi's schema: per provider, a base
// URL, headers, models to add and overrides of models' facts (0005-PLAN
// F4-2b). Its providers are the ones gobble can use, by their SDK ids.
type ModelsJSON struct {
	providers map[string]mjProvider
	// chat are the keys kept as Chat Completions servers (0036-MADR D5).
	chat map[string]bool
}

// ChatServer is a models.json provider gobble does not build, kept as a
// Chat Completions server (0036-MADR D5). Label is its name, or its key.
type ChatServer struct {
	ID, Label, BaseURL string
}

// The fields of Pi's schema gobble reads; a field it does not use is kept
// raw, so that its presence can be reported.
type (
	mjFile struct {
		Providers *map[string]mjProvider `json:"providers"`
	}
	mjProvider struct {
		Name           *string            `json:"name"`
		BaseURL        string             `json:"baseUrl"`
		APIKey         *string            `json:"apiKey"`
		API            string             `json:"api"`
		Headers        map[string]string  `json:"headers"`
		Models         []mjModel          `json:"models"`
		ModelOverrides map[string]mjModel `json:"modelOverrides"`
		Compat         jsontext.Value     `json:"compat"`
		OAuth          jsontext.Value     `json:"oauth"`
		AuthHeader     *bool              `json:"authHeader"`
	}
	mjModel struct {
		ID               string             `json:"id"`
		Name             *string            `json:"name"`
		API              string             `json:"api"`
		BaseURL          string             `json:"baseUrl"`
		Reasoning        *bool              `json:"reasoning"`
		ThinkingLevelMap map[string]*string `json:"thinkingLevelMap"`
		Input            *[]string          `json:"input"`
		Cost             *mjCost            `json:"cost"`
		ContextWindow    *int               `json:"contextWindow"`
		MaxTokens        *int               `json:"maxTokens"`
		Headers          map[string]string  `json:"headers"`
		InputLimits      jsontext.Value     `json:"inputLimits"`
		PromptCache      jsontext.Value     `json:"promptCache"`
		SamplingParams   jsontext.Value     `json:"samplingParams"`
		Compat           jsontext.Value     `json:"compat"`
	}
	mjCost struct {
		Input      *float64  `json:"input"`
		Output     *float64  `json:"output"`
		CacheRead  *float64  `json:"cacheRead"`
		CacheWrite *float64  `json:"cacheWrite"`
		Tiers      *[]mjTier `json:"tiers"`
	}
	mjTier struct {
		InputTokensAbove int     `json:"inputTokensAbove"`
		Input            float64 `json:"input"`
		Output           float64 `json:"output"`
		CacheRead        float64 `json:"cacheRead"`
		CacheWrite       float64 `json:"cacheWrite"`
	}
)

// Pi's names for the wires the SDK speaks.
const (
	apiResponses   = "openai-responses"
	apiMessages    = "anthropic-messages"
	apiGoogle      = "google-generative-ai"
	apiCompletions = "openai-completions"
)

// providerAPIs are Pi's names for the wires a built-in speaks: an api a
// models.json entry may name for it. An id the caller passes that is not
// here takes models.json only with no api (0036-MADR D2).
var providerAPIs = map[string][]string{
	"openai":       {apiResponses},
	"grok":         {apiResponses},
	"claude":       {apiMessages},
	"gemini":       {apiGoogle},
	"huggingface":  {apiCompletions},
	"kilo":         {apiCompletions},
	"together":     {apiCompletions},
	"ollama":       {apiCompletions},
	"opencode-zen": {apiMessages, apiGoogle, apiCompletions, apiResponses},
	"opencode-go":  {apiMessages, apiGoogle, apiCompletions, apiResponses},
}

// piAliases are Pi's provider ids that name an SDK id (0004-MADR's table).
var piAliases = map[string]string{"anthropic": "claude", "google": "gemini", "xai": "grok"}

// ProviderIDs are the built-ins whose wires providerAPIs names, sorted.
// models.json may also name an id the caller passes that is not among them.
func ProviderIDs() []string { return slices.Sorted(maps.Keys(providerAPIs)) }

// Pi's defaults for a model models.json defines (provider-composer.ts); the
// output cap is gobble's assumed one (0071-MADR D1, Q2).
const (
	defaultWindow    = 128000
	defaultMaxTokens = llm.AssumedMaxTokens
)

// jsonComments and trailingCommas are Pi's stripJsonComments: each leaves
// string literals as they are.
var (
	jsonComments   = regexp.MustCompile(`"(?:\\.|[^"\\])*"|//[^\n]*`)
	trailingCommas = regexp.MustCompile(`"(?:\\.|[^"\\])*"|,(\s*[}\]])`)
)

// StripModelsJSON is data as gobble reads a models.json: a BOM, // comments
// and trailing commas removed, as Pi removes them. Every newline is kept, so
// a line counted in the result is the file's (0039-PLAN deviation 5).
func StripModelsJSON(data []byte) []byte { return stripJSON(data) }

// stripJSON removes a BOM, // comments and trailing commas, as Pi does.
func stripJSON(data []byte) []byte {
	data = bytes.TrimPrefix(data, []byte("\uFEFF"))
	data = jsonComments.ReplaceAllFunc(data, func(m []byte) []byte {
		if m[0] == '"' {
			return m
		}
		return nil
	})
	return trailingCommas.ReplaceAllFunc(data, func(m []byte) []byte {
		if m[0] == '"' {
			return m
		}
		return m[1:]
	})
}

// ParseModelsJSON reads a models.json. ids are the provider ids the caller
// builds; a key among them, or a Pi alias of one, is kept. A file that is
// not JSON, has no providers object, or has a field of the wrong type is an
// error, and is ignored whole, as Pi ignores it. Otherwise each provider
// gobble cannot use is skipped, and each is named in a diagnostic, as is
// each field gobble does not use. sdk is the SDK's version, for the
// diagnostics. An id in ids that providerAPIs does not name is kept only
// with no api (0036-MADR D2). A file whose providers object is empty, such
// as the template gobble creates, is nil, with no diagnostic and no error:
// every reader treats it as no file (0079-MADR J4a).
func ParseModelsJSON(data []byte, sdk string, ids []string) (*ModelsJSON, []string, error) {
	var f mjFile
	if err := jsonx.UnmarshalStrict(stripJSON(data), &f); err != nil {
		return nil, nil, fmt.Errorf("models.json: %w", err)
	}
	if f.Providers == nil {
		return nil, nil, errors.New("models.json: providers: required")
	}
	if len(*f.Providers) == 0 {
		return nil, nil, nil
	}
	if err := checkDefinitions(*f.Providers); err != nil {
		return nil, nil, err
	}
	mj := &ModelsJSON{providers: map[string]mjProvider{}}
	var diags []string
	for _, key := range slices.Sorted(maps.Keys(*f.Providers)) {
		p := (*f.Providers)[key]
		id := key
		if alias, isAlias := piAliases[key]; isAlias {
			id = alias
			if _, both := (*f.Providers)[alias]; both {
				diags = append(diags, fmt.Sprintf("provider %q: %q is also given, and is used; %q is skipped", key, alias, key))
				continue
			}
		}
		if reason := unusable(id, p, sdk, ids); reason != "" {
			diags = append(diags, fmt.Sprintf("provider %q: %s; skipped", key, reason))
			continue
		}
		if unused := unusedFields(p); len(unused) > 0 {
			diags = append(diags, fmt.Sprintf("provider %q: %s not used by gobble; ignored", key, strings.Join(unused, ", ")))
		}
		if chatServer(id, p, ids) {
			if mj.chat == nil {
				mj.chat = map[string]bool{}
			}
			mj.chat[id] = true
		}
		mj.providers[id] = p
	}
	return mj, diags, nil
}

// ChatServers are the providers kept as Chat Completions servers, by key
// (0036-MADR D5).
func (mj *ModelsJSON) ChatServers() []ChatServer {
	if mj == nil || len(mj.chat) == 0 {
		return nil
	}
	out := make([]ChatServer, 0, len(mj.chat))
	for _, id := range slices.Sorted(maps.Keys(mj.chat)) {
		p := mj.providers[id]
		label := id
		if p.Name != nil && *p.Name != "" {
			label = *p.Name
		}
		out = append(out, ChatServer{ID: id, Label: label, BaseURL: p.BaseURL})
	}
	return out
}

// checkDefinitions is Pi's schema for what a definition requires: an id,
// and, with a cost, all four rates. A breach ignores the file.
func checkDefinitions(providers map[string]mjProvider) error {
	for _, key := range slices.Sorted(maps.Keys(providers)) {
		for i, m := range providers[key].Models {
			at := fmt.Sprintf("models.json: providers.%s.models.%d", key, i)
			if m.ID == "" {
				return fmt.Errorf("%s.id: required", at)
			}
			if c := m.Cost; c != nil && (c.Input == nil || c.Output == nil || c.CacheRead == nil || c.CacheWrite == nil) {
				return fmt.Errorf("%s.cost: input, output, cacheRead and cacheWrite are required", at)
			}
		}
	}
	return nil
}

// unusable is why gobble cannot use p as provider id, or "". ids are the
// provider ids the caller builds.
func unusable(id string, p mjProvider, sdk string, ids []string) string {
	apis, wired := providerAPIs[id]
	switch {
	case !slices.Contains(ids, id):
		if reason := unknownProvider(id, p, sdk, ids); reason != "" {
			return reason
		}
	case p.API != "" && !wireAllows(wired, apis, p.API):
		return apiReason(id, "", p.API, wired, apis, sdk)
	case p.BaseURL == "" && len(p.Headers) == 0 && len(p.Compat) == 0 && len(p.ModelOverrides) == 0 && len(p.Models) == 0 &&
		p.APIKey == nil && len(p.OAuth) == 0 && p.AuthHeader == nil:
		return `must specify "baseUrl", "headers", "compat", "modelOverrides", or "models"`
	}
	for _, m := range p.Models {
		switch {
		case m.API != "" && !wireAllows(wired, apis, m.API):
			return apiReason(id, m.ID, m.API, wired, apis, sdk)
		case m.ContextWindow != nil && *m.ContextWindow <= 0:
			return fmt.Sprintf("model %q: invalid contextWindow", m.ID)
		case m.MaxTokens != nil && *m.MaxTokens <= 0:
			return fmt.Sprintf("model %q: invalid maxTokens", m.ID)
		}
	}
	return ""
}

// unknownProvider is why a key the caller does not build is skipped, or ""
// when it is kept as a Chat Completions server (0036-MADR D5). A built-in,
// a key with no base URL, and a key whose api is not the Chat Completions
// wire are skipped. The last says gobble has no generic wire for that api.
func unknownProvider(id string, p mjProvider, sdk string, ids []string) string {
	if chatServer(id, p, ids) {
		return ""
	}
	if _, builtin := providerAPIs[id]; !builtin && p.BaseURL != "" && p.API != "" && p.API != apiCompletions {
		return fmt.Sprintf("gobble has no generic wire for api %q", p.API)
	}
	return fmt.Sprintf("not a provider go-llmprovider-sdk %s builds (one of %s)", sdk, joinIDs(ids))
}

// chatServer reports whether id, which the caller does not build, is a Chat
// Completions server: a base URL, and an api that is openai-completions or
// absent (0036-MADR D5).
func chatServer(id string, p mjProvider, ids []string) bool {
	if slices.Contains(ids, id) {
		return false
	}
	if _, builtin := providerAPIs[id]; builtin {
		return false
	}
	return p.BaseURL != "" && (p.API == "" || p.API == apiCompletions)
}

// wireAllows reports whether api is one this provider may name. A provider
// the wire table does not name may name none.
func wireAllows(wired bool, apis []string, api string) bool {
	return wired && slices.Contains(apis, api)
}

// apiReason is why provider id, or its model, may not name api.
func apiReason(id, model, api string, wired bool, apis []string, sdk string) string {
	if model != "" {
		if !wired {
			return fmt.Sprintf("model %q: api %q: %s is not in the wire table, so models.json names no api", model, api, id)
		}
		return fmt.Sprintf("model %q: api %q is not %s's wire (%s)", model, api, id, strings.Join(apis, ", "))
	}
	if !wired {
		return fmt.Sprintf("api %q: %s is not in the wire table, so models.json names no api", api, id)
	}
	return fmt.Sprintf("api %q is not %s's wire (%s) in go-llmprovider-sdk %s", api, id, strings.Join(apis, ", "), sdk)
}

// joinIDs is ids sorted, each once, as a diagnostic lists them.
func joinIDs(ids []string) string {
	listed := slices.Clone(ids)
	slices.Sort(listed)
	return strings.Join(slices.Compact(listed), ", ")
}

// unusedFields are the fields of p gobble does not use, named as Pi names
// them, sorted.
func unusedFields(p mjProvider) []string {
	set := map[string]bool{}
	mark := func(name string, present bool) {
		if present {
			set[name] = true
		}
	}
	mark("compat", len(p.Compat) > 0)
	mark("oauth", len(p.OAuth) > 0)
	mark("authHeader", p.AuthHeader != nil)
	models := slices.Collect(maps.Values(p.ModelOverrides))
	for _, m := range p.Models {
		mark("models[].baseUrl", m.BaseURL != "")
		models = append(models, m)
	}
	for _, m := range models {
		mark("compat", len(m.Compat) > 0)
		mark("inputLimits", len(m.InputLimits) > 0)
		mark("promptCache", len(m.PromptCache) > 0)
		mark("samplingParams", len(m.SamplingParams) > 0)
	}
	return slices.Sorted(maps.Keys(set))
}

// BaseURL is provider id's base URL, or "".
func (mj *ModelsJSON) BaseURL(id string) string {
	if mj == nil {
		return ""
	}
	return mj.providers[id].BaseURL
}

// APIKey is provider id's apiKey as written, in Pi's value grammar, or ""
// (0005-PLAN F4-3a).
func (mj *ModelsJSON) APIKey(id string) string {
	if mj == nil || mj.providers[id].APIKey == nil {
		return ""
	}
	return *mj.providers[id].APIKey
}

// Models are the ids of the models provider id defines, in order, each once.
func (mj *ModelsJSON) Models(id string) []string {
	if mj == nil {
		return nil
	}
	var ids []string
	for _, m := range mj.providers[id].Models {
		if !slices.Contains(ids, m.ID) {
			ids = append(ids, m.ID)
		}
	}
	return ids
}

// definition is the last models[] entry of provider p for model, as Pi's
// upsert keeps the last.
func (p mjProvider) definition(model string) (mjModel, bool) {
	for _, m := range slices.Backward(p.Models) {
		if m.ID == model {
			return m, true
		}
	}
	return mjModel{}, false
}

// HasHeaders reports whether provider id has any header: its own, an
// override's or a definition's.
func (mj *ModelsJSON) HasHeaders(id string) bool {
	if mj == nil {
		return false
	}
	p := mj.providers[id]
	if len(p.Headers) > 0 {
		return true
	}
	for _, m := range p.ModelOverrides {
		if len(m.Headers) > 0 {
			return true
		}
	}
	return slices.ContainsFunc(p.Models, func(m mjModel) bool { return len(m.Headers) > 0 })
}

// Headers are model's raw header values on provider id, in Pi's order: the
// provider's, then the override's, then the definition's, a later one
// winning. They are resolved per request (ResolveValue).
func (mj *ModelsJSON) Headers(id, model string) map[string]string {
	if mj == nil {
		return nil
	}
	p := mj.providers[id]
	out := map[string]string{}
	maps.Copy(out, p.Headers)
	maps.Copy(out, p.ModelOverrides[model].Headers)
	if d, ok := p.definition(model); ok {
		maps.Copy(out, d.Headers)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// Facts are what models.json says of one model, each nil where it says
// nothing. Tiers replace a model's; LevelMap is its merged thinkingLevelMap,
// a null value turning a level off. MaxTokensStated reports a maxTokens the
// file states, an entry's or an override's, not Pi's default
// (0071-MADR D1).
type Facts struct {
	Name                                                 *string
	Reasoning                                            *bool
	Input                                                *[]string
	ContextWindow, MaxTokens                             *int
	MaxTokensStated                                      bool
	CostInput, CostOutput, CostCacheRead, CostCacheWrite *float64
	Tiers                                                *[]llm.CostTier
	LevelMap                                             map[string]*string
}

// Facts are model's facts on provider id: a models[] entry's, every field
// set with Pi's defaults, then its modelOverrides entry's over them; false
// when models.json says nothing of it.
func (mj *ModelsJSON) Facts(id, model string) (Facts, bool) {
	if mj == nil {
		return Facts{}, false
	}
	p, ok := mj.providers[id]
	if !ok {
		return Facts{}, false
	}
	var f Facts
	d, defined := p.definition(model)
	if defined {
		f = definedFacts(d)
	}
	o, overridden := p.ModelOverrides[model]
	if overridden {
		f.override(o)
	}
	return f, defined || overridden
}

// definedFacts are a models[] entry's facts, with Pi's defaults for what it
// leaves out.
func definedFacts(d mjModel) Facts {
	f := Facts{Name: new(d.ID), Reasoning: new(false), Input: new([]string{"text"}), ContextWindow: new(defaultWindow),
		MaxTokens: new(defaultMaxTokens), CostInput: new(0.0), CostOutput: new(0.0), CostCacheRead: new(0.0),
		CostCacheWrite: new(0.0), Tiers: new([]llm.CostTier{})}
	f.override(d)
	return f
}

// override sets each field m gives, a cost rate by rate, and merges its
// thinkingLevelMap over f's.
func (f *Facts) override(m mjModel) {
	set := func(dst **int, v *int) {
		if v != nil {
			*dst = new(*v)
		}
	}
	if m.Name != nil {
		f.Name = new(*m.Name)
	}
	if m.Reasoning != nil {
		f.Reasoning = new(*m.Reasoning)
	}
	if m.Input != nil {
		f.Input = new(slices.Clone(*m.Input))
	}
	set(&f.ContextWindow, m.ContextWindow)
	set(&f.MaxTokens, m.MaxTokens)
	f.MaxTokensStated = f.MaxTokensStated || m.MaxTokens != nil
	if c := m.Cost; c != nil {
		for _, r := range []struct {
			dst **float64
			v   *float64
		}{
			{&f.CostInput, c.Input}, {&f.CostOutput, c.Output}, {&f.CostCacheRead, c.CacheRead}, {&f.CostCacheWrite, c.CacheWrite},
		} {
			if r.v != nil {
				*r.dst = new(*r.v)
			}
		}
		if c.Tiers != nil {
			tiers := make([]llm.CostTier, len(*c.Tiers))
			for i, t := range *c.Tiers {
				tiers[i] = llm.CostTier{Above: t.InputTokensAbove, Input: t.Input, Output: t.Output, CacheRead: t.CacheRead, CacheWrite: t.CacheWrite}
			}
			f.Tiers = &tiers
		}
	}
	if len(m.ThinkingLevelMap) > 0 {
		if f.LevelMap == nil {
			f.LevelMap = map[string]*string{}
		}
		maps.Copy(f.LevelMap, m.ThinkingLevelMap)
	}
}
