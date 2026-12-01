// Package modelmatch reads a subagents.models pattern against a model's
// provider/model: the one rule internal/config's allowlist and subagent's
// Resolve share (0076-MADR R296, R316, R321).
// Stability: internal
//
// It imports only the standard library (archtest rule 13).
package modelmatch

import (
	"path"
	"strings"
)

// Match reports whether pattern admits ref, provider/model. A pattern
// ending in /* admits every ref under its head, slashes included, the head
// matched by path.Match against as many of the ref's segments; any other
// pattern is path.Match on the whole ref. A malformed pattern admits
// nothing.
func Match(pattern, ref string) bool {
	if head, ok := strings.CutSuffix(pattern, "/*"); ok {
		n := strings.Count(head, "/") + 1
		parts := strings.SplitN(ref, "/", n+1)
		if len(parts) <= n || parts[n] == "" {
			return false
		}
		pattern, ref = head, strings.Join(parts[:n], "/")
	}
	matched, err := path.Match(pattern, ref)
	return err == nil && matched
}
