// Package fsaccesstest is fsaccess's test support: what a test of another
// package needs to make a file another account owns, which it cannot do
// without that account. No non-test code may import it (archtest rule 14).
// Stability: internal
package fsaccesstest

import "github.com/maccavelli/gobble-cli/internal/fsaccess/internal/seam"

// SetForeignOwner makes the owner lookup report every path as owned by
// owner, an account that is not the user, keeping the system's name and the
// real resolution, and returns a function that restores what was set
// before. The swap is guarded by a mutex (0092-MADR K2d, K3e, K5d, L3;
// 0092-PLAN P3, pass 2).
func SetForeignOwner(owner string) (restore func()) {
	return seam.SetOwner(owner)
}
