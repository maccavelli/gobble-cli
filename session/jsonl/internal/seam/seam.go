// Package seam holds the one test seam of session/jsonl that another
// package's tests reach: a hook run before a written log's write, under the
// log's mutex. It is under session/jsonl's internal directory, so only
// session/jsonl and jsonltest can import it (0089-MADR BR63).
// Stability: internal
package seam

import "sync"

var (
	mu          sync.RWMutex
	beforeWrite func(path string)
)

// BeforeWrite is the hook a written log runs before each write, with its
// file's path; nil when no test set one.
func BeforeWrite() func(path string) {
	mu.RLock()
	defer mu.RUnlock()
	return beforeWrite
}

// SetBeforeWrite makes hook run before each write of a written log, and
// returns a function that restores what was set before.
func SetBeforeWrite(hook func(path string)) (restore func()) {
	mu.Lock()
	prev := beforeWrite
	beforeWrite = hook
	mu.Unlock()
	return func() {
		mu.Lock()
		beforeWrite = prev
		mu.Unlock()
	}
}
