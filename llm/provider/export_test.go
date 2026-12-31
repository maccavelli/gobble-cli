package provider

import (
	"testing"

	"github.com/maccavelli/go-llmprovider-sdk/llmprovider"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/auth"
)

// The first two functions are for the external test package, provider_test,
// and for it alone. Its test must run a Login through internal/auth's Logins
// and auth.json, and internal/auth imports this package, so an in-package test
// cannot import it (an import cycle) while the external one cannot reach
// session or loginOf, which are unexported. They expose those two; being a
// _test file, this adds nothing to the built package (0052-PLAN P2-2,
// deviation 2). The two hooks' helpers after them are for in-package tests
// (0095-MADR R44, R45).

// The names differ from session's and loginOf's by more than capitalization,
// which revive's confusing-naming refuses.

// SDKSessionOf is l as the SDK's session for provider id, with no store.
func SDKSessionOf(l *Login, id string) *auth.OAuthSession { return l.session(id, nil, nil, nil) }

// LoginFromSDKSession is the SDK session s as a Login.
func LoginFromSDKSession(s *auth.OAuthSession) *Login { return loginOf(s) }

// Each hook's helper restores the production value, nil, when the test ends.
// No test in this package runs in parallel, so a package variable is safe.

// setListOptions makes every listing the test runs carry opts after its own
// options, so that an option given here wins (S10).
func setListOptions(t *testing.T, opts ...llmprovider.Option) {
	t.Helper()
	testListOptions = opts
	t.Cleanup(func() { testListOptions = nil })
}

// setVerifyOptions makes every Kilo key check the test runs carry opts after
// the run's own options (S12).
func setVerifyOptions(t *testing.T, opts ...llmprovider.Option) {
	t.Helper()
	testVerifyOptions = opts
	t.Cleanup(func() { testVerifyOptions = nil })
}

// setSessionHook makes a sign-in call fn with its session before the listing
// check (S11).
func setSessionHook(t *testing.T, fn func(*auth.OAuthSession)) {
	t.Helper()
	testSessionHook = fn
	t.Cleanup(func() { testSessionHook = nil })
}
