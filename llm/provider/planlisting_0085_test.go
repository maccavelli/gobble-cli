package provider

import (
	"errors"
	"net/http"
	"testing"

	"github.com/maccavelli/gobble-cli/llm"
)

// 0085-MADR S12, S13: a ChatGPT plan session whose listing is not live, or
// is live and empty, offers no model, never gobble's static ones, and says
// why. An empty valid listing is ErrListedNone, whose kind word stays "other".
func TestPlanSessionFailedListingOffersNothing_0085(t *testing.T) {
	for _, c := range []struct {
		name   string
		status int
		body   string
		// returned: the SDK cannot renew the session (it has no refresh
		// token), so listWith returns the failure itself and no listing.
		returned bool
		check    func(t *testing.T, err error)
	}{
		{"401-after-renewal", http.StatusUnauthorized, `{"error":{"message":"expired","code":"token_expired"}}`, true, func(t *testing.T, err error) {
			if !errors.Is(err, llm.ErrAuth) {
				t.Errorf("err %v, want llm.ErrAuth", err)
			}
		}},
		{"403-not-eligible", http.StatusForbidden, `{"error":{"message":"no","code":"subscription_sharing_user_not_eligible"}}`, false, func(t *testing.T, err error) {
			if err == nil {
				t.Error("no error")
			}
		}},
		{"503-nothing-kept", http.StatusServiceUnavailable, `{"error":{"message":"down","code":"overloaded"}}`, false, func(t *testing.T, err error) {
			if err == nil {
				t.Error("no error")
			}
		}},
		{"unreadable-reply", http.StatusOK, `{"models":[{"slug":`, false, func(t *testing.T, err error) {
			if err == nil {
				t.Error("no error")
			}
		}},
		{"listed-none", http.StatusOK, `{"models":[]}`, false, func(t *testing.T, err error) {
			if !errors.Is(err, ErrListedNone) || !ListedNothing(err) {
				t.Errorf("err %v, want ErrListedNone", err)
			}
			if k := ErrorKind(err); k != "other" {
				t.Errorf("kind %q, want other", k)
			}
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			login := planLogin(t)
			_, o := cannedClient(map[string]route{openaiModels: {status: c.status, body: c.body}})
			o.ModelData = modelData(t, "{}")
			l, err := listWith(t.Context(), "openai", login.session("openai", nil, nil, nil), o)
			if c.returned {
				if err == nil || len(l.Models) != 0 || !errors.Is(err, llm.ErrAuth) {
					t.Fatalf("listing %+v err %v, want the auth failure and no models", l, err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if l.Live || len(l.Models) != 0 || l.Err == nil {
				t.Fatalf("listing live %t models %q err %v, want not live, no models and the failure", l.Live, l.Models, l.Err)
			}
			c.check(t, l.Err)
		})
	}
}

// An API key's failed listing keeps gobble's static fallback (0085-MADR
// S18), and its empty listing is errNothingListed, not ErrListedNone.
func TestKeyListingKeepsStaticFallback_0085(t *testing.T) {
	_, o := cannedClient(map[string]route{openaiModels: {status: http.StatusOK, body: `{"object":"list","data":[]}`}})
	o.ModelData = modelData(t, "{}")
	l, err := List(t.Context(), "openai", "sk-planted-0085", o)
	if err != nil {
		t.Fatal(err)
	}
	if l.Live || len(l.Models) == 0 || errors.Is(l.Err, ErrListedNone) || !ListedNothing(l.Err) {
		t.Fatalf("listing %+v, want the static models and the key's own empty-listing error", l)
	}
}
