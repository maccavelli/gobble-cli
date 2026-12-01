package config

import (
	"cmp"
	"fmt"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"go.yaml.in/yaml/v3"
)

// Layer is where a value came from, lowest precedence first (0018-MADR D2).
type Layer int

// The layers.
const (
	LayerDefault Layer = iota
	LayerGlobal
	LayerProject
	LayerSession // --set
)

func (l Layer) String() string {
	switch l {
	case LayerGlobal:
		return "global"
	case LayerProject:
		return "project"
	case LayerSession:
		return "--set"
	}
	return "default"
}

// Source is a value's file, line and layer.
type Source struct {
	Layer Layer
	File  string
	Line  int
}

// leaf is one key's value in one layer. A null leaf clears the key back to
// the layer below (0018-MADR D4).
type leaf struct {
	value any
	null  bool
	src   Source
}

// leaves walks a layer's root mapping against Keys and returns each valid
// key's value, with diagnostics for the rest (0018-MADR D7): a wrong type
// or rule falls back to the layer below, an unknown key is ignored and
// kept, a global-only key in a project is ignored, a credential is refused.
func leaves(file string, root *yaml.Node, layer Layer) (map[string]leaf, []Diagnostic) {
	out := map[string]leaf{}
	var ds []Diagnostic
	var walk func(m *yaml.Node, prefix string)
	walk = func(m *yaml.Node, prefix string) {
		for i := 0; i+1 < len(m.Content); i += 2 {
			k, v := m.Content[i], resolveAlias(m.Content[i+1])
			path := prefix + k.Value
			src := Source{Layer: layer, File: file, Line: k.Line}
			key, known := KeyOf(path)
			switch {
			case isCredentialPath(path):
				ds = append(ds, errorAt(file, k.Line, path, textCredential))
			case known && layer == LayerProject && key.Scope == ScopeGlobalOnly:
				ds = append(ds, warningAt(file, k.Line, path, textGlobalOnly))
			case known:
				if isNull(v) {
					out[path] = leaf{null: true, src: src}
					continue
				}
				if key.Kind == KindRules {
					rules, rds := convertRules(file, v, layer)
					ds = append(ds, rds...)
					out[path] = leaf{value: rules, src: src}
					continue
				}
				val, d := convert(key, v)
				if d != "" {
					ds = append(ds, errorAt(file, v.Line, path, d))
					continue
				}
				out[path] = leaf{value: val, src: src}
			case isGroup(path) && isNull(v):
				// A null group clears every key under it to the layer below.
			case isGroup(path) && v.Kind == yaml.MappingNode:
				walk(v, path+".")
			case isGroup(path):
				ds = append(ds, errorAt(file, v.Line, path, "want a mapping, have "+kindOf(v)))
			default:
				ds = append(ds, warningAt(file, k.Line, path, textUnknown))
			}
		}
	}
	walk(root, "")
	return out, ds
}

func resolveAlias(n *yaml.Node) *yaml.Node {
	for n.Kind == yaml.AliasNode && n.Alias != nil {
		n = n.Alias
	}
	return n
}

func isNull(n *yaml.Node) bool { return n.Kind == yaml.ScalarNode && n.ShortTag() == "!!null" }

// kindOf names a node's YAML kind for D7's "have …".
func kindOf(n *yaml.Node) string {
	switch n.Kind {
	case yaml.MappingNode:
		return "a mapping"
	case yaml.SequenceNode:
		return "a sequence"
	}
	switch n.ShortTag() {
	case "!!int":
		return "an integer"
	case "!!float":
		return "a number"
	case "!!bool":
		return "a boolean"
	case "!!null":
		return "null"
	}
	return "a string"
}

// convert checks a non-null node against its key and returns its Go value,
// or D7's text for why it cannot be used.
func convert(k Key, n *yaml.Node) (any, string) {
	switch k.Kind {
	case KindRules:
		rules, ds := convertRules("", n, LayerSession)
		if len(ds) > 0 {
			return nil, ds[0].Text
		}
		return rules, ""
	case KindBool:
		var b bool
		if n.Kind != yaml.ScalarNode || n.Decode(&b) != nil {
			return nil, "want a boolean, have " + kindOf(n)
		}
		return b, ""
	case KindInt:
		var v int64
		// A float such as 1.10 decodes into an int64 as 1, so the tag
		// decides (0018-PLAN P2).
		if n.Kind != yaml.ScalarNode || n.ShortTag() != "!!int" || n.Decode(&v) != nil {
			return nil, "want an integer, have " + kindOf(n)
		}
		if v < k.Min {
			return nil, fmt.Sprintf("must be at least %d", k.Min)
		}
		if k.Max != 0 && v > k.Max {
			return nil, fmt.Sprintf("must be at most %d", k.Max)
		}
		return v, ""
	case KindList:
		return convertList(k, n)
	}
	if n.Kind != yaml.ScalarNode {
		return nil, "want a string, have " + kindOf(n)
	}
	s := n.Value
	switch {
	case k.Kind == KindEnum && !slices.Contains(k.Enum, s):
		return nil, "must be one of " + enumList(k.Enum)
	case (k.Path == pathSessionDir || k.Path == pathWorktreeRoot) && s != "" && !isAbsOrHome(s):
		return nil, "must be an absolute path, or start with ~"
	case k.Path == pathSmallModel && s != "" && !smallModelValid(s):
		return nil, "must be provider/id, with one of " + strings.Join(modelProviders(), ", ")
	case k.Path == pathBudget && !budgetText.MatchString(s):
		return nil, textBudget
	case k.Path == pathMinionModel && !minionModelText.MatchString(s):
		return nil, "must be empty, a class (cheap, standard or strong), a model id, or provider/id"
	}
	return s, ""
}

// budgetText is subagents.budget's form: digits with an optional fraction,
// so never negative (0076-MADR R305).
var budgetText = regexp.MustCompile(`^\d+(\.\d+)?$`)

// textBudget is R305's refusal.
const textBudget = "must be a number of US dollars, such as 5 or 5.50, at least 0"

// minionModelText is subagents.model's form, which the schema gives too:
// empty, a price class or a bare id (no slash; R4 resolves a bare id at
// use), or provider/id with both parts non-empty, never with whitespace;
// the provider is not checked, since models.json may name any (0076-MADR
// R303, R309 as amended, R317). Whitespace is unicode.IsSpace's, written
// as literal characters, which Go's regexp and a JSON Schema pattern read
// alike, where \s differs between them (R320).
var minionModelText = regexp.MustCompile(`^([^` + spaceClass() + `/]+(/[^` + spaceClass() + `]+)?)?$`)

// spaceClass is unicode.IsSpace's characters, Unicode's White_Space, as the
// literal body of a character class (R320).
func spaceClass() string {
	var b strings.Builder
	for _, r := range unicode.White_Space.R16 {
		for c := rune(r.Lo); c <= rune(r.Hi); c += rune(r.Stride) {
			b.WriteRune(c)
		}
	}
	return b.String()
}

// convertList checks a list key's node: a sequence of non-empty strings,
// each a path.Match pattern for the pattern keys (0076-MADR R306, R309).
func convertList(k Key, n *yaml.Node) (any, string) {
	if n.Kind != yaml.SequenceNode {
		return nil, "want a list of strings, have " + kindOf(n)
	}
	out := make([]string, 0, len(n.Content))
	for i, item := range n.Content {
		item = resolveAlias(item)
		switch {
		case item.Kind != yaml.ScalarNode || item.ShortTag() != "!!str":
			return nil, fmt.Sprintf("item %d: want a non-empty string, have %s", i+1, kindOf(item))
		case item.Value == "":
			return nil, fmt.Sprintf("item %d: want a non-empty string, have an empty string", i+1)
		case (k.Path == pathMinionModels || k.Path == pathWorktreeInclude) && !validPattern(item.Value):
			return nil, fmt.Sprintf("item %d: %s is not a valid pattern", i+1, item.Value)
		}
		out = append(out, item.Value)
	}
	return out, ""
}

// validPattern reports whether path.Match takes p.
func validPattern(p string) bool {
	_, err := path.Match(p, "")
	return err == nil
}

// enumList is an enum's values for a message, the empty one as "".
func enumList(values []string) string {
	shown := make([]string, len(values))
	for i, v := range values {
		shown[i] = cmp.Or(v, `""`)
	}
	return strings.Join(shown, ", ")
}

// modelProviders are the providers a model setting may name:
// defaultProvider's, without its empty value.
func modelProviders() []string {
	k, _ := KeyOf("defaultProvider")
	return slices.DeleteFunc(slices.Clone(k.Enum), func(p string) bool { return p == "" })
}

// smallModelValid reports whether s is provider/id, its provider one of
// modelProviders and its id not empty (0005-PLAN F5-5 decision 1).
func smallModelValid(s string) bool {
	p, id, ok := strings.Cut(s, "/")
	return ok && strings.TrimSpace(id) != "" && slices.Contains(modelProviders(), p)
}

// isAbsOrHome reports whether p is absolute, or starts with ~ for the home
// directory.
func isAbsOrHome(p string) bool {
	return filepath.IsAbs(p) || p == "~" || strings.HasPrefix(p, "~/") || strings.HasPrefix(p, `~\`)
}
