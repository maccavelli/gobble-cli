package llmtest

import (
	"maps"

	"github.com/maccavelli/gobble-cli/llm"
)

// Router gives each session its own Script, so concurrent sessions, such
// as a parent and its minions, play their own turns (0076-PLAN P4a).
type Router struct {
	scripts map[string]*Script
}

// NewRouter routes each session id in scripts to its Script.
func NewRouter(scripts map[string]*Script) *Router {
	return &Router{scripts: maps.Clone(scripts)}
}

// For is the Script of sessionID; a session with none gets an empty
// Script, whose first Stream call yields ErrExhausted, so a request the
// test did not script fails it.
func (r *Router) For(sessionID string) llm.Provider {
	if s, ok := r.scripts[sessionID]; ok {
		return s
	}
	return NewScript()
}
