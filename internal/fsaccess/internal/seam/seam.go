// Package seam holds the one test seam of fsaccess that another package's
// tests reach: the owner every path is reported to have. It is under
// fsaccess's internal directory, so only fsaccess and fsaccesstest can
// import it (0092-PLAN P3, pass 2).
// Stability: internal
package seam

import "sync"

var (
	mu    sync.RWMutex
	owner string
	set   bool
)

// Owner is the account every path is reported as owned by, and whether a
// test set one.
func Owner() (string, bool) {
	mu.RLock()
	defer mu.RUnlock()
	return owner, set
}

// SetOwner makes every path owned by name, and returns a function that
// restores what was set before.
func SetOwner(name string) (restore func()) {
	mu.Lock()
	prevOwner, prevSet := owner, set
	owner, set = name, true
	mu.Unlock()
	return func() {
		mu.Lock()
		owner, set = prevOwner, prevSet
		mu.Unlock()
	}
}
