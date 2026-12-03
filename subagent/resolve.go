package subagent

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/maccavelli/gobble-cli/internal/modelmatch"
	"github.com/maccavelli/gobble-cli/llm/catalog"
)

// modelsTool is the discovery tool R6's refusal names (R92).
const modelsTool = "minion_models"

// maxCloseMatches is how many close matches R6's refusal names (R295).
const maxCloseMatches = 3

// refusal is an error the model reads as it is, sentences and all, in the
// minion tool's words.
type refusal string

func (r refusal) Error() string { return string(r) }

// refusef is a refusal formatted as fmt.Sprintf formats.
func refusef(format string, args ...any) error {
	return refusal(fmt.Sprintf(format, args...))
}

// Resolve applies O4's precedence over the usable models, bounded by
// Allowed. It is pure. The call's model is used or refused (R2 to R9); the
// definition's, smallModel for the built-in explore (R292), and the
// setting's are used when they can be, else fall through; the parent's is
// last, refused when it cannot be used (R8). Thinking is the call's, the
// definition's, the parent's level when the model is the parent's, else
// the model's default, clamped to the model's levels (R10, R11).
func Resolve(req Request, spec Spec, d Defaults, usable []Choice) (Resolved, error) {
	choice, source, err := resolveModel(req, spec, d, usable)
	if err != nil {
		return Resolved{}, err
	}
	level := cmp.Or(req.Thinking, spec.Thinking)
	if level == "" && choice.Ref == d.Parent {
		level = d.ParentThinking
	}
	return Resolved{Ref: choice.Ref, Thinking: catalog.Clamp(choice.Levels, level), Source: source}, nil
}

// resolveModel is the choice O4's precedence gives, and its source.
func resolveModel(req Request, spec Spec, d Defaults, usable []Choice) (Choice, string, error) {
	if req.Model != "" {
		c, err := pick(req.Model, d, usable)
		return c, "call", err
	}
	if spec.small && d.Small != "" {
		if c, err := pick(d.Small, d, usable); err == nil {
			return c, "definition", nil
		}
	} else if spec.Model != "" && spec.Model != "inherit" {
		if c, err := pick(spec.Model, d, usable); err == nil {
			return c, "definition", nil
		}
	}
	if d.Setting != "" {
		if c, err := pick(d.Setting, d, usable); err == nil {
			return c, "setting", nil
		}
	}
	c, err := pick(refText(d.Parent), d, usable)
	return c, "parent", err
}

// pick is the choice name names, provider/model or a bare id, when it is
// usable, can call tools and is allowed; otherwise the refusal (R4 to R9).
// A name with a slash whose prefix is a known provider, an alias or another
// case included, always names that provider (R300, R302): unknown there is
// R6, the provider unusable R7. Only a
// prefix that is no known provider lets the whole name be tried as a bare
// id, since some providers' ids hold a slash (kilo's meta-llama/llama-5).
func pick(name string, d Defaults, usable []Choice) (Choice, error) {
	var found []Choice
	bare := func() {
		for _, c := range usable {
			if c.Ref.Model == name {
				found = append(found, c)
			}
		}
	}
	if prefix, model, ok := strings.Cut(name, "/"); ok {
		provider, known := providerOf(prefix, d)
		for _, c := range usable {
			if c.Ref.Provider == provider && c.Ref.Model == model {
				found = append(found, c)
			}
		}
		if len(found) == 0 && !known {
			bare()
		}
		if len(found) == 0 && !slices.ContainsFunc(usable, func(c Choice) bool { return c.Ref.Provider == provider }) {
			state := cmp.Or(d.States[provider], "not configured")
			return Choice{}, refusef("Provider %s is not usable (%s). Usable providers: %s.",
				provider, state, strings.Join(providersOf(usable), ", "))
		}
	} else {
		bare()
	}
	switch {
	case len(found) == 0:
		return Choice{}, unknownModel(name, usable)
	case len(found) > 1:
		refs := make([]string, len(found))
		for i, c := range found {
			refs[i] = refText(c.Ref)
		}
		slices.Sort(refs)
		return Choice{}, refusef("Model %s is on several providers: %s. Name one.", name, strings.Join(refs, ", "))
	}
	c := found[0]
	if !c.Tools {
		return Choice{}, refusef("%s cannot call tools, so it cannot run a minion.", refText(c.Ref))
	}
	if !allowed(c.Ref, d.Allowed) {
		return Choice{}, refusef("Model %s is not allowed by subagents.models (%s).", refText(c.Ref), strings.Join(d.Allowed, ", "))
	}
	if !allowed(c.Ref, d.ProjectAllowed) {
		return Choice{}, refusef("Model %s is not allowed by the project's subagents.models (%s).", refText(c.Ref),
			strings.Join(d.ProjectAllowed, ", "))
	}
	return c, nil
}

// unknownModel is R6's refusal: up to three close matches among the
// tool-calling choices, whose model id contains the one asked for or is
// contained in it, without regard to case, as read's didYouMean (R295).
func unknownModel(name string, usable []Choice) error {
	_, want, ok := strings.Cut(name, "/")
	if !ok {
		want = name
	}
	want = strings.ToLower(want)
	sorted := slices.Clone(usable)
	slices.SortFunc(sorted, func(a, b Choice) int { return strings.Compare(refText(a.Ref), refText(b.Ref)) })
	var matches []string
	for _, c := range sorted {
		got := strings.ToLower(c.Ref.Model)
		if want == "" || got == "" || !c.Tools {
			continue
		}
		if strings.Contains(got, want) || strings.Contains(want, got) {
			matches = append(matches, refText(c.Ref))
		}
		if len(matches) == maxCloseMatches {
			break
		}
	}
	if len(matches) == 0 {
		return refusef("Unknown model %s. Search with %s.", name, modelsTool)
	}
	return refusef("Unknown model %s. Close matches: %s. Search with %s.", name, strings.Join(matches, ", "), modelsTool)
}

// allowed reports whether ref matches one of patterns by modelmatch.Match,
// the rule internal/config's allowlist shares; no patterns allow every
// model (R8, R296, R316, R321).
func allowed(ref Ref, patterns []string) bool {
	if len(patterns) == 0 {
		return true
	}
	text := refText(ref)
	return slices.ContainsFunc(patterns, func(p string) bool { return modelmatch.Match(p, text) })
}

// providerOf is the provider a name's prefix names, and whether it is one
// gobble knows (R300): an id or alias llm/catalog reads, without case
// (R302); else, without case, a configured provider Defaults.States lists,
// which holds every one, usable or not (R303). An unknown prefix is
// returned as it is.
func providerOf(prefix string, d Defaults) (string, bool) {
	if id, ok := catalog.ProviderID(prefix); ok {
		return id, true
	}
	for _, id := range slices.Sorted(maps.Keys(d.States)) {
		if strings.EqualFold(id, prefix) {
			return id, true
		}
	}
	return prefix, false
}

// providersOf is the usable providers, sorted, each once.
func providersOf(usable []Choice) []string {
	var out []string
	for _, c := range usable {
		if !slices.Contains(out, c.Ref.Provider) {
			out = append(out, c.Ref.Provider)
		}
	}
	slices.Sort(out)
	return out
}

// refText is ref as provider/model.
func refText(ref Ref) string { return ref.Provider + "/" + ref.Model }
