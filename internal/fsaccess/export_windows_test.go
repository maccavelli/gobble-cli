//go:build windows

package fsaccess

// The EV1 harness, for this package's external tests (package
// fsaccess_test), which reach the packages that import fsaccess: the real
// layout's sessions and config files (0092-MADR K3f, K5e; 0092-PLAN P3).
// TestMain's EV1a check covers them, since they run in this test binary.
var (
	AsElevated   = asElevated
	AsHarness    = asHarness
	HarnessToken = harnessToken
	OwnerOf      = ownerOf
	SetDACL      = setDACL
	SetSecurity  = setSecurity
)

// AdminsSID is BUILTIN\Administrators' SID.
const AdminsSID = adminsSID
