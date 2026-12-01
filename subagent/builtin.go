package subagent

// builtinKind is a built-in definition's Source.Kind (R293).
const builtinKind = "built-in"

// builtins are the built-in agents, in the order the description lists
// them (0076-MADR R44): general, with the parent's tools and the inherited
// model, and explore, which searches read-only, without the context files,
// on smallModel when it is set and usable (Defaults.Small), else inherited.
func builtins() []Spec {
	return []Spec{
		{
			Name:        "general",
			Description: "any self-contained task, with your tools and your model",
			Source:      Source{Kind: builtinKind},
		},
		{
			Name:        "explore",
			Description: "read-only search and reading of files, on the small model when one is set",
			Tools:       []string{"read", "grep", "find", "tree"},
			Mode:        "plan",
			OmitContext: true,
			Source:      Source{Kind: builtinKind},
			small:       true,
		},
	}
}
