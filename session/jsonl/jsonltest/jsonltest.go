// Package jsonltest is session/jsonl's test support: what a test of another
// package needs to hold a session file's write while the log's mutex is
// held, which it cannot reach otherwise. No non-test code may import it
// (archtest rule 15).
// Stability: internal
package jsonltest

import "github.com/maccavelli/gobble-cli/session/jsonl/internal/seam"

// SetBeforeWrite makes hook run before each write to a session file the
// store has already written, with that file's path, under the log's mutex,
// so a hook that blocks holds the append and every other use of that log;
// it returns a function that restores what was set before. The swap is
// guarded by a mutex (0089-MADR BR62, BR63).
func SetBeforeWrite(hook func(path string)) (restore func()) {
	return seam.SetBeforeWrite(hook)
}
