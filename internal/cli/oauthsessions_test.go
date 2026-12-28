package cli

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"errors"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/maccavelli/gobble-cli/internal/testwait"
	"github.com/maccavelli/gobble-cli/llm"
	"github.com/maccavelli/gobble-cli/llm/catalog"
	"github.com/maccavelli/gobble-cli/llm/provider"
)

// issuerOnly answers a request for issuer, a test's token endpoint, with
// token, in memory, and every other request with an error: a listing gives
// the static models and nothing reaches the network. The SDK gives a
// session with no client the listing's (go-llmprovider-sdk
// catalog/discovery.go:291, UseDefaultHTTPClient), so a refresh started by
// a listing goes through it. It opens no socket, so a test over it may run
// in a synctest bubble (0095-MADR R39).
type issuerOnly struct {
	issuer string
	token  func(*http.Request) (*http.Response, error)
}

func (t issuerOnly) RoundTrip(r *http.Request) (*http.Response, error) {
	if t.token != nil && t.issuer != "" && r.URL.Host == t.issuer {
		return t.token(r)
	}
	return nil, errors.New("no network in tests")
}

// heldToken is a token endpoint, served in memory, whose refresh waits for
// release, then rotates the refresh token to "refresh-2"; hit is closed by
// the first refresh.
type heldToken struct {
	url      string
	hit      chan struct{}
	released chan struct{}
	first    sync.Once
	once     sync.Once
}

// heldIssuer is a heldToken at issuer.test, released in t's cleanup, so a
// failed test never leaves the refresh waiting.
func heldIssuer(t *testing.T) *heldToken {
	t.Helper()
	h := &heldToken{url: "https://issuer.test/oauth2/token", hit: make(chan struct{}), released: make(chan struct{})}
	t.Cleanup(h.release)
	return h
}

func (h *heldToken) release() { h.once.Do(func() { close(h.released) }) }

// serve is the token endpoint: it waits for release, or for the request's
// context, which ends the request as a dropped connection does.
func (h *heldToken) serve(r *http.Request) (*http.Response, error) {
	h.first.Do(func() { close(h.hit) })
	select {
	case <-h.released:
	case <-r.Context().Done():
		return nil, r.Context().Err()
	}
	body, err := json.Marshal(map[string]any{"access_token": "access-2", "refresh_token": "refresh-2", "expires_in": 3600})
	if err != nil {
		return nil, err
	}
	return &http.Response{StatusCode: http.StatusOK, Status: "200 OK", Proto: "HTTP/1.1", ProtoMajor: 1, ProtoMinor: 1,
		Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(bytes.NewReader(body)),
		ContentLength: int64(len(body)), Request: r}, nil
}

// storeGrok saves a Grok login in e's auth.json, expired when expired.
func storeGrok(t *testing.T, e *runEnv, tokenURL string, expired bool) {
	t.Helper()
	exp := time.Now().Add(time.Hour)
	if expired {
		exp = time.Now().Add(-time.Hour)
	}
	if err := e.logins().Save(t.Context(), "grok", &provider.Login{Access: "access-1", Refresh: "refresh-1", Expires: exp,
		ClientID: "cid", TokenURL: tokenURL}); err != nil {
		t.Fatal(err)
	}
}

// listGrok lists Grok with the run's options and its stored login, as the
// run's listing does, through issuerOnly, whose token endpoint is h (none
// when nil): the run's session for Grok is held, and a token is asked for
// under ctx.
func listGrok(ctx context.Context, e *runEnv, tokenURL string, h *heldToken) {
	tr := issuerOnly{}
	if u, err := url.Parse(tokenURL); err == nil && h != nil {
		tr = issuerOnly{issuer: u.Host, token: h.serve}
	}
	o := e.providerOptions("grok", provider.Options{Logins: e.logins(), HTTPClient: &http.Client{Transport: tr}})
	_, _ = provider.List(ctx, "grok", "", o)
}

// Every provider.Options the run builds carries the run's sessions, as it
// carries its cache (0046-MADR D8).
func TestRunOptionsCarryTheSessions(t *testing.T) {
	e, _ := modelEnv(t)
	want := &e.sessions
	var built []*provider.Sessions
	old := ambientProvider
	ambientProvider = func(_ func(string) (string, bool), _ string, o provider.Options) (llm.Provider, provider.Selection, error) {
		built = append(built, o.Sessions)
		return nil, provider.Selection{}, errors.New("recorded")
	}
	t.Cleanup(func() { ambientProvider = old })
	_, _ = modelProvider(e)(nil, "s1", llm.DefaultRetry) // no credential: no provider is chosen
	t.Setenv("OPENAI_API_KEY", "test-only")
	e.refreshCredentials("openai")
	_, _ = modelProvider(e)(nil, "s2", llm.DefaultRetry)
	_, _ = providerFor(e)(nil, "openai", "s3", llm.DefaultRetry)
	if len(built) != 3 {
		t.Errorf("%d providers built, want 3", len(built))
	}
	for i, s := range built {
		if s != want {
			t.Errorf("provider %d built with sessions %p, want the run's %p", i, s, want)
		}
	}
	if s := e.providerOptions("openai", provider.Options{}).Sessions; s != want {
		t.Errorf("providerOptions' sessions %p, want the run's %p", s, want)
	}
	oldFacts := modelFacts
	var facts *provider.Sessions
	modelFacts = func(o provider.Options, id, model string, _ *catalog.ModelsJSON) llm.Model {
		facts = o.Sessions
		return llm.Model{Provider: id, ID: model}
	}
	t.Cleanup(func() { modelFacts = oldFacts })
	_ = e.agentOptions().ModelInfo(nil, "openai", "gpt-5-nano")
	if facts != want {
		t.Errorf("the ModelInfo hook's sessions %p, want the run's %p", facts, want)
	}
}

// A sign-in's refreshCredentials drops the provider's held session, so the
// run's next use loads the new login (0046-MADR D8).
func TestRefreshCredentialsDropsTheSession(t *testing.T) {
	e, _ := modelEnv(t)
	storeGrok(t, e, "https://auth.test/oauth2/token", false)
	listGrok(t.Context(), e, "https://auth.test/oauth2/token", nil)
	if held := e.sessions.Held(); !slices.Equal(held, []string{"grok"}) {
		t.Fatalf("held %q after a Grok listing, want [grok]", held)
	}
	e.refreshCredentials("grok")
	if held := e.sessions.Held(); len(held) != 0 {
		t.Fatalf("held %q after refreshCredentials(grok), want none", held)
	}
}

// startRefresh holds the run's Grok session with an expired login and
// starts its refresh, which blocks at the issuer, h; the caller that asked
// stops waiting, and the refresh goes on. It waits through g, the hang
// guard, made before the test's synctest bubble (0095-MADR R15, R41 (6)).
func startRefresh(t *testing.T, g *testwait.Guard, e *runEnv, h *heldToken) {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	listed := make(chan struct{})
	go func() {
		defer close(listed)
		listGrok(ctx, e, h.url, h)
	}()
	g.For(t, "a refresh to reach the issuer", h.hit)
	cancel()
	g.For(t, "the listing that started the refresh to return", listed)
}

// endListings waits for a sign-in refresh in flight, so its rotation is
// saved before the run ends (0046-MADR D8). In a synctest bubble, over the
// in-memory issuer: once every goroutine is blocked, endListings is still
// waiting, which is checked at that point, with no window; refreshWaitBound
// is an hour, so only the refresh's end can end its wait (0095-MADR R2, R3,
// T1, T2, T4).
func TestEndListingsWaitsForARefresh(t *testing.T) {
	g := testwait.New(t)
	synctest.Test(t, func(t *testing.T) {
		e, _ := modelEnv(t)
		old := refreshWaitBound
		refreshWaitBound = time.Hour
		t.Cleanup(func() { refreshWaitBound = old })
		h := heldIssuer(t)
		storeGrok(t, e, h.url, true)
		startRefresh(t, g, e, h)
		ended := make(chan struct{})
		go func() {
			defer close(ended)
			e.endListings(t.Context())
		}()
		synctest.Wait()
		select {
		case <-ended:
			t.Fatal("endListings returned while the refresh was blocked at the issuer")
		default:
		}
		h.release()
		g.For(t, "endListings' return once the refresh could end", ended)
		if l, err := e.logins().Load(t.Context(), "grok"); err != nil || l == nil || l.Refresh != "refresh-2" {
			t.Fatalf("stored Grok login %v (%v) after endListings, want the rotated refresh token, refresh-2", l, err)
		}
	})
}

// A refresh that does not end holds endListings for refreshWaitBound at
// most, and the Warn record names the provider and says its rotation may
// not be saved (0046-MADR D8, Q3). In a synctest bubble, over the in-memory
// issuer, so the bound is exact virtual time (0095-MADR R3, R25, T1); the
// bound is shorter than the SDK's own 15 s refresh attempt, so the refresh
// is still held when it ends.
func TestEndListingsRefreshBound(t *testing.T) {
	g := testwait.New(t)
	synctest.Test(t, func(t *testing.T) {
		e, warnings := modelEnv(t)
		old := refreshWaitBound
		refreshWaitBound = 50 * time.Millisecond
		t.Cleanup(func() { refreshWaitBound = old })
		h := heldIssuer(t)
		storeGrok(t, e, h.url, true)
		t.Cleanup(func() { // ends the refresh before the home is removed
			h.release()
			ctx, cancel := g.Context(t, "the refresh's end once released")
			defer cancel()
			if err := e.sessions.Wait(ctx); err != nil {
				t.Error(err)
			}
		})
		startRefresh(t, g, e, h)
		begin := time.Now()
		e.endListings(t.Context())
		took := time.Since(begin)
		if took != refreshWaitBound {
			t.Errorf("endListings took %s, want the refresh bound, %s", took, refreshWaitBound)
		}
		if w := warnings.String(); !strings.Contains(w, "its rotated login may not be saved") || !strings.Contains(w, "grok") {
			t.Errorf("warnings %q, want the record naming grok", w)
		}
	})
}
