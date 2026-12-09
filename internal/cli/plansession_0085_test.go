package cli

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/maccavelli/gobble-cli/acpclient/acptest"
	"github.com/maccavelli/gobble-cli/acpext"
	"github.com/maccavelli/gobble-cli/acpserver"
	"github.com/maccavelli/gobble-cli/internal/auth"
	"github.com/maccavelli/gobble-cli/jsonx"
	"github.com/maccavelli/gobble-cli/llm"
	"github.com/maccavelli/gobble-cli/llm/llmtest"
	"github.com/maccavelli/gobble-cli/llm/provider"
)

// planAccountLogin is planLogin with an account id, as the platform's plan
// sign-in stores one.
func planAccountLogin(account string) *provider.Login {
	l := planLogin()
	l.AccountID = account
	return l
}

// savePlanSession stores a ChatGPT plan session of account as openai's login
// in the home GOBBLE_HOME names, and takes any API key out of the
// environment, so the run's credential is the session (0085-MADR F20).
func savePlanSession(t *testing.T, account string) {
	t.Helper()
	t.Setenv("OPENAI_API_KEY", "")
	if err := os.Unsetenv("OPENAI_API_KEY"); err != nil {
		t.Fatal(err)
	}
	if err := (auth.Logins{Path: authPath()}).Save(t.Context(), "openai", planAccountLogin(account)); err != nil {
		t.Fatal(err)
	}
}

// removePlanSession signs openai's session out, so the run's credential is
// the API key the test then sets: auth.json outranks the environment.
func removePlanSession(t *testing.T) {
	t.Helper()
	if err := (auth.Logins{Path: authPath()}).Delete(t.Context(), "openai"); err != nil {
		t.Fatal(err)
	}
}

// failingLister is a lister whose answer is a failed listing of kind c: an
// error returned, or the listing's own.
func failingLister(c string) func(context.Context, string, string, provider.Options) (provider.Listing, error) {
	return func(context.Context, string, string, provider.Options) (provider.Listing, error) {
		switch c {
		case "error":
			return provider.Listing{}, &llm.APIError{Status: 503, Err: llm.ErrUnavailable}
		case "offline":
			return provider.Listing{Err: fmt.Errorf("list: %w", llm.ErrOffline)}, nil
		case "unreadable":
			return provider.Listing{Err: fmt.Errorf("list: %w", llm.ErrIncomplete)}, nil
		case "empty":
			return provider.Listing{Err: provider.ErrListedNone}, nil
		}
		return provider.Listing{}, errors.New("unknown case " + c)
	}
}

// 0085-MADR S12, S14: a plan session whose listing failed, with nothing kept,
// is `no listing`: not usable, with gobble's reason, and no model offered.
func TestPickerPlanSessionFailedListingUnusable_0085(t *testing.T) {
	for _, c := range []struct{ name, reason string }{
		{"error", "(HTTP 503)"},
		{"offline", "(offline)"},
		{"unreadable", "(unreadable listing)"},
		{"empty", "(lists no models)"},
	} {
		t.Run(c.name, func(t *testing.T) {
			e, _ := modelEnv(t)
			savePlanSession(t, "acct-a")
			withLister(t, failingLister(c.name))
			ch := settled(t, e)
			p := byID(ch)["openai"]
			if p.State != acpserver.StateNoListing || p.State.Usable() || p.Reason != c.reason || len(p.Models) != 0 {
				t.Fatalf("openai: state %q reason %q usable %t models %q, want no listing, %q, not usable, no models",
					p.State, p.Reason, p.State.Usable(), p.Models, c.reason)
			}
			if len(ch.Models) != 0 || ch.Default != "" {
				t.Errorf("the choice offers models %q default %q, want none", ch.Models, ch.Default)
			}
		})
	}
}

// 0085-MADR S14: each degraded listing's warning and log record name the
// reason in gobble's words, never the provider's text or the static list.
func TestListingWarningNamesTheReason_0085(t *testing.T) {
	at := time.Date(2026, 12, 8, 9, 30, 0, 0, time.Local)
	for _, c := range []struct {
		name   string
		plan   bool
		lister func(context.Context, string, string, provider.Options) (provider.Listing, error)
		want   []string
	}{
		{"failed plan", true, failingLister("offline"), []string{"model listing failed (offline); no models offered", "kind=offline"}},
		{"failed key", false, failingLister("offline"), []string{"model listing failed (offline); offering the models gobble knows", "kind=offline"}},
		{"empty", true, failingLister("empty"), []string{"the listing lists no models"}},
		{"stale", false, func(context.Context, string, string, provider.Options) (provider.Listing, error) {
			return provider.Listing{Live: true, Source: "stale", Models: []string{"gpt-a"}, FetchedAt: at}, nil
		}, []string{"model listing failed; showing the models listed at 09:30"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			e, warnings := modelEnv(t)
			if c.plan {
				savePlanSession(t, "acct-a")
			} else {
				t.Setenv("OPENAI_API_KEY", "test-only")
			}
			withLister(t, c.lister)
			settled(t, e)
			e.modelChoice()
			dirs, _, err := systemDirs()
			if err != nil {
				t.Fatal(err)
			}
			if err := e.logs.close(); err != nil {
				t.Fatal(err)
			}
			logged, err := os.ReadFile(filepath.Join(dirs.State, "logs", "gobble.log"))
			if err != nil {
				t.Fatal(err)
			}
			w := warnings.String()
			for _, want := range append([]string{"provider=openai"}, c.want...) {
				if !strings.Contains(w, want) {
					t.Errorf("warnings %q lack %q", w, want)
				}
			}
			if strings.Contains(w, "curated static list") || strings.Contains(string(logged), "curated static list") {
				t.Errorf("the old text is back: warnings %q, log %q", w, logged)
			}
			if !strings.Contains(string(logged), c.want[0]) {
				t.Errorf("the log lacks %q:\n%s", c.want[0], logged)
			}
		})
	}
}

// 0085-MADR S16: while a plan session's listing runs, with nothing kept of
// that kind and account, openai is `listing` with no models; a run on it with
// no listing and no --model has no default, and says so, naming --model.
func TestPickerPlanSessionWhileListing_0085(t *testing.T) {
	t.Run("while listing", func(t *testing.T) {
		e, _ := modelEnv(t)
		savePlanSession(t, "acct-a")
		t.Setenv("ANTHROPIC_API_KEY", "test-only")
		e.pick = modelPick{Provider: "claude"}
		release := make(chan struct{})
		withLister(t, func(ctx context.Context, id, _ string, _ provider.Options) (provider.Listing, error) {
			if id == "openai" {
				select {
				case <-release:
				case <-ctx.Done():
				}
				return provider.Listing{}, errors.New("released")
			}
			return provider.Listing{Live: true, Source: "live", Models: []string{"c1"}, FetchedAt: time.Now()}, nil
		})
		p := byID(e.modelChoice())["openai"]
		close(release)
		settled(t, e)
		if p.State != acpserver.StateListing || len(p.Models) != 0 {
			t.Fatalf("openai while listing: state %q models %q, want listing and none", p.State, p.Models)
		}
	})
	t.Run("run default", func(t *testing.T) {
		for _, c := range []struct {
			name, model, wantDefault string
		}{{"no model", "", ""}, {"--model", "gpt-x", "gpt-x"}} {
			t.Run(c.name, func(t *testing.T) {
				e, warnings := modelEnv(t)
				savePlanSession(t, "acct-a")
				e.pick = modelPick{Provider: "openai", Model: c.model}
				withLister(t, failingLister("offline"))
				e.modelChoice() // a second choice warns no more than the first
				ch := e.modelChoice()
				if ch.Default != c.wantDefault {
					t.Errorf("default %q, want %q", ch.Default, c.wantDefault)
				}
				if c.model == "" && len(ch.Models) != 0 {
					t.Errorf("models %q, want none", ch.Models)
				}
				if said := strings.Count(warnings.String(), noModelOffered); said != map[bool]int{true: 1, false: 0}[c.model == ""] {
					t.Errorf("warnings %q say %q %d times, want once with no model and never with --model", warnings.String(), noModelOffered, said)
				}
			})
		}
	})
}

// 0085-MADR S31: a plan session that is not usable carries no known models,
// on any surface; an API key's refused listing still does.
func TestPickerPlanSessionNoKnownModels_0085(t *testing.T) {
	t.Run("plan", func(t *testing.T) {
		e, _ := modelEnv(t)
		savePlanSession(t, "acct-a")
		withLister(t, failingLister("offline"))
		if p := byID(settled(t, e))["openai"]; len(p.Known) != 0 {
			t.Fatalf("openai's known models %q, want none", p.Known)
		}
	})
	t.Run("key rejected", func(t *testing.T) {
		e, _ := modelEnv(t)
		t.Setenv("OPENAI_API_KEY", "test-only")
		withLister(t, func(context.Context, string, string, provider.Options) (provider.Listing, error) {
			return provider.Listing{}, &llm.APIError{Status: 401, Err: llm.ErrAuth}
		})
		if p := byID(settled(t, e))["openai"]; !slices.Equal(p.Known, provider.KnownModels("openai")) {
			t.Fatalf("openai's known models %q, want the known models of a refused key", p.Known)
		}
	})
}

// 0085-MADR S15: models list shows a plan session's rows from its live
// listing alone, and with none a line naming the state and reason.
func TestModelsListPlanSessionShowsOnlyThePlan_0085(t *testing.T) {
	static := provider.KnownModels("openai")
	t.Run("live", func(t *testing.T) {
		c := newCfgEnv(t)
		savePlanSession(t, "acct-a")
		withLister(t, (&liveLister{ids: []string{"plan-only-1", "plan-only-2"}}).list)
		r := c.run("models", "list")
		if r.code != ExitOK || !strings.Contains(r.stdout, "plan-only-1") || !strings.Contains(r.stdout, "plan-only-2") {
			t.Fatalf("exit %d, stdout %q, want the plan's models", r.code, r.stdout)
		}
		for _, id := range static {
			if strings.Contains(r.stdout, " "+id+" ") {
				t.Errorf("a static id %s is listed:\n%s", id, r.stdout)
			}
		}
	})
	t.Run("no listing", func(t *testing.T) {
		c := newCfgEnv(t)
		savePlanSession(t, "acct-a")
		withLister(t, failingLister("offline"))
		r := c.run("models", "list")
		for _, id := range static {
			if strings.Contains(r.stdout, id) {
				t.Errorf("a static id %s is listed:\n%s", id, r.stdout)
			}
		}
		if !strings.Contains(r.stdout, "openai") || !strings.Contains(r.stdout, "no listing (offline)") {
			t.Errorf("stdout %q, want one line naming openai, its state and its reason", r.stdout)
		}
	})
}

// listedWith lists provider id through e with its credential, once, and
// returns the options the lister was handed.
func listedWith(t *testing.T, e *runEnv, models []string) provider.Options {
	t.Helper()
	var handed provider.Options
	withLister(t, func(_ context.Context, id, _ string, o provider.Options) (provider.Listing, error) {
		handed = o
		return provider.Listing{Live: true, Source: "live", Models: models, Usable: models, FetchedAt: time.Now()}, nil
	})
	e.modelListing(provider.Selection{ID: "openai"}).get()
	return handed
}

// keptNames are the files <cache>/catalog holds.
func keptNames(t *testing.T) []string {
	t.Helper()
	dirs, _, err := systemDirs()
	if err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(filepath.Join(dirs.Cache, "catalog"))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, en := range entries {
		names = append(names, en.Name())
	}
	return names
}

// 0085-MADR S17, S32: a kept listing is keyed by provider, credential kind
// and an account fingerprint, which no file name spells out; a session with no
// account keeps nothing.
func TestKeptListingByKindAndAccount_0085(t *testing.T) {
	t.Run("kind-switch", func(t *testing.T) {
		modelEnv(t)
		t.Setenv("OPENAI_API_KEY", "sk-secret-key")
		listedWith(t, envHere(t), []string{"key-1"})         // an API key's listing is kept
		savePlanSession(t, "sk-secret-key")                  // an account id that is the key's own text: only the kind tells them apart
		got := listedWith(t, envHere(t), []string{"plan-1"}) // a plan session is handed none of it
		if len(got.LastGood) != 0 {
			t.Fatalf("the plan session was handed the key's kept listing %q", got.LastGood)
		}
		if again := listedWith(t, envHere(t), []string{"plan-1"}); !slices.Equal(again.LastGood, []string{"plan-1"}) {
			t.Errorf("the same session's next run was handed %q, want its own kept listing", again.LastGood)
		}
		removePlanSession(t)
		t.Setenv("OPENAI_API_KEY", "sk-secret-key")
		if back := listedWith(t, envHere(t), []string{"key-2"}); !slices.Equal(back.LastGood, []string{"key-1"}) {
			t.Errorf("the key's next run was handed %q, want its own kept listing", back.LastGood)
		}
	})
	t.Run("account-switch", func(t *testing.T) {
		modelEnv(t)
		savePlanSession(t, "acct-a")
		listedWith(t, envHere(t), []string{"a-1"})
		savePlanSession(t, "acct-b")
		if got := listedWith(t, envHere(t), []string{"b-1"}); len(got.LastGood) != 0 {
			t.Fatalf("account b was handed account a's kept listing %q", got.LastGood)
		}
		savePlanSession(t, "acct-a")
		if got := listedWith(t, envHere(t), []string{"a-2"}); !slices.Equal(got.LastGood, []string{"a-1"}) {
			t.Errorf("account a was handed %q, want its own kept listing", got.LastGood)
		}
		for _, name := range keptNames(t) {
			if strings.Contains(name, "acct-") || strings.Contains(name, "sk-") {
				t.Errorf("kept file %s spells an account id or a key", name)
			}
		}
	})
	t.Run("no-account", func(t *testing.T) {
		modelEnv(t)
		savePlanSession(t, "")
		listedWith(t, envHere(t), []string{"n-1"})
		if got := listedWith(t, envHere(t), []string{"n-2"}); len(got.LastGood) != 0 {
			t.Fatalf("a session with no account was handed %q", got.LastGood)
		}
		if names := keptNames(t); len(names) != 0 {
			t.Fatalf("a session with no account kept %q", names)
		}
	})
}

// resolveEnv is a run whose listing, when asked, answers live with ids.
func resolveEnv(t *testing.T, ids []string) *runEnv {
	t.Helper()
	e, _ := modelEnv(t)
	withLister(t, (&liveLister{ids: ids}).list)
	return e
}

// 0085-MADR S37, S39: with a plan session as openai's credential, --model and
// models info resolve against its listing first, so a listed slug wins over a
// static id; with an API key the plan's kept listing is never consulted.
func TestPickModelPlanSessionUsesListing_0085(t *testing.T) {
	listed := []string{"plan-sol-9", "plan-luna-9"}
	t.Run("--model", func(t *testing.T) {
		e := resolveEnv(t, listed)
		savePlanSession(t, "acct-a")
		got, err := e.pickModel(&ModelFlags{Provider: "openai", Model: "sol"})
		if err != nil || got.Provider != "openai" || got.Model != "plan-sol-9" {
			t.Fatalf("pickModel = %+v, %v, want openai/plan-sol-9", got, err)
		}
	})
	t.Run("models info", func(t *testing.T) {
		c := newCfgEnv(t)
		savePlanSession(t, "acct-a")
		withLister(t, (&liveLister{ids: listed}).list)
		r := c.run("models", "info", "openai/sol")
		if r.code != ExitOK || !strings.Contains(r.stdout, "plan-sol-9") {
			t.Fatalf("exit %d, stdout %q, stderr %q, want the listed slug", r.code, r.stdout, r.stderr)
		}
	})
	t.Run("kept listing first", func(t *testing.T) {
		modelEnv(t)
		savePlanSession(t, "acct-a")
		listedWith(t, envHere(t), listed) // kept on disk
		withLister(t, func(context.Context, string, string, provider.Options) (provider.Listing, error) {
			return provider.Listing{}, errors.New("the listing is not reached")
		})
		got, err := envHere(t).pickModel(&ModelFlags{Provider: "openai", Model: "sol"})
		if err != nil || got.Model != "plan-sol-9" {
			t.Fatalf("pickModel = %+v, %v, want the kept listing's slug", got, err)
		}
	})
	t.Run("api-key", func(t *testing.T) {
		modelEnv(t)
		savePlanSession(t, "acct-a")
		listedWith(t, envHere(t), listed) // a plan listing kept on disk
		removePlanSession(t)
		t.Setenv("OPENAI_API_KEY", "sk-test-only")
		withLister(t, func(context.Context, string, string, provider.Options) (provider.Listing, error) {
			return provider.Listing{}, errors.New("the listing is not reached")
		})
		got, err := envHere(t).pickModel(&ModelFlags{Provider: "openai", Model: "sol"})
		if err != nil || !slices.Contains(provider.KnownModels("openai"), got.Model) {
			t.Fatalf("pickModel = %+v, %v, want a static id with an API key", got, err)
		}
	})
}

// 0085-MADR S38: an exact openai/<id> that no listing holds is taken as given
// with a plan session, with no custom-id warning, whether or not the listing
// answered.
func TestPickModelPlanSessionExactCustomNoWarning_0085(t *testing.T) {
	for _, c := range []struct {
		name   string
		lister func(context.Context, string, string, provider.Options) (provider.Listing, error)
	}{
		{"listed", (&liveLister{ids: []string{"plan-sol-9"}}).list},
		{"no listing", failingLister("offline")},
	} {
		t.Run(c.name, func(t *testing.T) {
			e, _ := modelEnv(t)
			savePlanSession(t, "acct-a")
			withLister(t, c.lister)
			got, err := e.pickModel(&ModelFlags{Model: "openai/custom-x"})
			if err != nil || got.Provider != "openai" || got.Model != "custom-x" {
				t.Fatalf("pickModel = %+v, %v, want openai/custom-x", got, err)
			}
			if warned := e.out.err.(*bytes.Buffer).String(); warned != "" {
				t.Errorf("warnings %q, want none", warned)
			}
		})
	}
}

// 0085-MADR S38: a custom id of another provider keeps Pi's warning with a
// plan session.
func TestPickModelPlanSessionKeepsOtherCustomWarning_0085(t *testing.T) {
	e, _ := modelEnv(t)
	savePlanSession(t, "acct-a")
	withLister(t, (&liveLister{ids: []string{"plan-sol-9"}}).list)
	if got, err := e.pickModel(&ModelFlags{Model: "claude/custom-y"}); err != nil || got.Provider != "claude" || got.Model != "custom-y" {
		t.Fatalf("pickModel = %+v, %v, want claude/custom-y", got, err)
	}
	if warned := e.out.err.(*bytes.Buffer).String(); !strings.Contains(warned, `Model "custom-y" not found for provider "claude"`) {
		t.Errorf("warnings %q, want Pi's custom-id warning", warned)
	}
}

// 0085-MADR S38 (pass 2): an empty pattern names no model: "openai/" and
// "openai/:high" are refused, not resolved to the placeholder a plan session
// with no listing holds.
func TestPickModelPlanSessionEmptyPattern_0085(t *testing.T) {
	for _, model := range []string{"openai/", "openai/:high"} {
		t.Run(model, func(t *testing.T) {
			e, _ := modelEnv(t)
			savePlanSession(t, "acct-a")
			withLister(t, failingLister("offline"))
			got, err := e.pickModel(&ModelFlags{Model: model})
			if err == nil || !strings.Contains(err.Error(), "not found") || got.Model != "" {
				t.Fatalf("pickModel(%q) = %+v, %v, want a not-found error and no model", model, got, err)
			}
		})
	}
}

// 0085-MADR S37 (pass 2): a --model that names another provider asks nothing of
// openai's plan listing; one that names none, or openai, does.
func TestPickModelOtherProviderMakesNoListing_0085(t *testing.T) {
	for _, c := range []struct {
		name  string
		flags ModelFlags
		calls int64
	}{
		{"claude prefix", ModelFlags{Model: "claude/x"}, 0},
		{"--provider claude", ModelFlags{Provider: "claude", Model: "x"}, 0},
		{"no provider named", ModelFlags{Model: "sol"}, 1},
		{"openai prefix", ModelFlags{Model: "openai/sol"}, 1},
	} {
		t.Run(c.name, func(t *testing.T) {
			e, _ := modelEnv(t)
			savePlanSession(t, "acct-a")
			l := &liveLister{ids: []string{"plan-sol-9"}}
			withLister(t, l.list)
			if _, err := e.pickModel(&c.flags); err != nil {
				t.Fatal(err)
			}
			if n := l.calls.Load(); n != c.calls {
				t.Fatalf("%d listings for %+v, want %d", n, c.flags, c.calls)
			}
		})
	}
}

// 0085-MADR S37, S38 (pass 3): a models.json chat server is a named provider
// too: with a plan session, --model local/custom-z keeps Pi's custom-id
// warning and asks nothing of openai's listing.
func TestPickModelPlanSessionChatServerNamed_0085(t *testing.T) {
	for _, flags := range []ModelFlags{{Model: "local/custom-z"}, {Provider: "local", Model: "custom-z"}} {
		t.Run(flags.Provider+flags.Model, func(t *testing.T) {
			c := newCfgEnv(t)
			c.write(filepath.Join(c.home, "models.json"),
				`{"providers": {"local": {"api": "openai-completions", "baseUrl": "http://127.0.0.1:1/v1", "models": [{"id": "known-1"}]}}}`)
			savePlanSession(t, "acct-a")
			l := &liveLister{ids: []string{"plan-sol-9"}}
			withLister(t, l.list)
			e := envHere(t)
			got, err := e.pickModel(&flags)
			if err != nil || got.Provider != "local" || got.Model != "custom-z" {
				t.Fatalf("pickModel = %+v, %v, want local/custom-z", got, err)
			}
			if warned := e.out.err.(*bytes.Buffer).String(); !strings.Contains(warned, `Model "custom-z" not found for provider "local"`) {
				t.Errorf("warnings %q, want Pi's custom-id warning", warned)
			}
			if n := l.calls.Load(); n != 0 {
				t.Errorf("%d listings of openai for a --model naming local, want 0", n)
			}
		})
	}
}

// 0085-MADR S12: providers --check and the start choice read a plan
// session's failed listing as `no listing`, which is not usable.
func TestProvidersCheckPlanSessionNoListing_0085(t *testing.T) {
	t.Run("providers --check", func(t *testing.T) {
		c := newCfgEnv(t)
		savePlanSession(t, "acct-a")
		withLister(t, failingLister("offline"))
		r := c.run("providers", "--check")
		if !strings.Contains(r.stdout, "no listing (offline)") {
			t.Fatalf("stdout %q, want openai's state no listing with its reason", r.stdout)
		}
	})
	t.Run("start", func(t *testing.T) {
		e, _ := modelEnv(t)
		savePlanSession(t, "acct-a")
		withLister(t, failingLister("offline"))
		if why := e.unusable("openai"); why != "no listing (offline)" {
			t.Fatalf("unusable = %q, want no listing (offline)", why)
		}
	})
}

// 0085-MADR S20: a limit that waits for a reset says what to do, in gobble's
// words, under the limit line.
func TestQuotaActions_0085(t *testing.T) {
	const key = "Wait for the reset, or use an API key: gobble auth login "
	for _, c := range []struct {
		name    string
		session *provider.Login // the provider's signed-in session; nil, an API key in the environment
		d       acpext.ErrorData
		want    string // the limit line, then the action line, or the limit line alone
		absent  string // advice that must not be shown
	}{
		{"openai plan, session", planAccountLogin("acct-a"), acpext.ErrorData{Provider: "openai", Kind: acpext.KindQuota, Limit: acpext.LimitPlan},
			"Plan usage limit on openai\n" + key + "openai --method api-key\n", ""},
		{"grok daily, session", grokLogin(), acpext.ErrorData{Provider: "grok", Kind: acpext.KindQuota, Limit: acpext.LimitDaily},
			"Daily quota on grok\n" + key + "grok --method api-key\n", ""},
		{"openai weekly, session", planAccountLogin("acct-a"), acpext.ErrorData{Provider: "openai", Kind: acpext.KindQuota, Limit: acpext.LimitWeekly},
			"Weekly quota on openai\n" + key + "openai --method api-key\n", ""},
		{"openai monthly, session", planAccountLogin("acct-a"), acpext.ErrorData{Provider: "openai", Kind: acpext.KindQuota, Limit: acpext.LimitMonthly},
			"Monthly quota on openai\n" + key + "openai --method api-key\n", ""},
		{"openai plan, key", nil, acpext.ErrorData{Provider: "openai", Kind: acpext.KindQuota, Limit: acpext.LimitPlan},
			"Plan usage limit on openai\n", key},
		{"credits, key", nil, acpext.ErrorData{Provider: "openai", Kind: acpext.KindQuota, Limit: acpext.LimitCredits},
			"Credits used up on openai\nAdd credits, or use another provider\n", key},
	} {
		t.Run(c.name, func(t *testing.T) {
			c.d.Error = "the provider's own message"
			b, err := jsonx.Marshal(c.d)
			if err != nil {
				t.Fatal(err)
			}
			agent := &acptest.ScriptAgent{Turns: []acptest.Turn{{ErrCode: -32603, ErrMessage: "Internal error", ErrData: string(b)}}}
			h := newLineHarness(t, agent) // sets the run's home
			if c.session != nil {
				t.Setenv("OPENAI_API_KEY", "")
				if err := os.Unsetenv("OPENAI_API_KEY"); err != nil {
					t.Fatal(err)
				}
				if err := (auth.Logins{Path: authPath()}).Save(t.Context(), c.d.Provider, c.session); err != nil {
					t.Fatal(err)
				}
			} else {
				t.Setenv("OPENAI_API_KEY", "sk-test-only")
			}
			h.start(Prompt{})
			h.press("one\r")
			waitUntil(t, func() bool { return strings.Contains(h.stderr.String(), "Error: ") })
			h.press("\x04")
			if err := h.wait(); err != nil {
				t.Fatal(err)
			}
			if got := h.stderr.String(); !strings.Contains(got, "Error: the provider's own message\n"+c.want) {
				t.Fatalf("stderr %q, want the message, then %q", got, c.want)
			}
			if got := h.stderr.String(); c.absent != "" && strings.Contains(got, c.absent) {
				t.Errorf("stderr %q gives key advice to a credential that is no sign-in", got)
			}
		})
	}
}

// 0085-MADR S16: a defaultModel setting naming a model gobble knows is not
// the default of a plan session with no listing: the plan refuses the known
// models.
func TestPickerPlanSessionIgnoresDefaultModelSetting_0085(t *testing.T) {
	known := provider.KnownModels("openai")
	e := settingsEnv(t, "defaultProvider=openai", "defaultModel="+known[0])
	savePlanSession(t, "acct-a")
	withLister(t, failingLister("offline"))
	if c := e.modelChoice(); c.Default != "" || len(c.Models) != 0 {
		t.Fatalf("model choice %+v, want no default and no model", c)
	}
}

// 0085-MADR S37: models.json's own openai models stay in a plan session's
// set, beside its listing.
func TestPickModelPlanSessionKeepsModelsJSON_0085(t *testing.T) {
	c := newCfgEnv(t)
	c.write(filepath.Join(c.home, "models.json"), customDoc)
	savePlanSession(t, "acct-a")
	withLister(t, (&liveLister{ids: []string{"plan-sol-9"}}).list)
	got, err := envHere(t).pickModel(&ModelFlags{Provider: "openai", Model: "custom"})
	if err != nil || got.Model != "custom-1" {
		t.Fatalf("pickModel = %+v, %v, want models.json's custom-1", got, err)
	}
}

// 0085-MADR S15: a plan session with no listing shows its line after another
// provider's rows.
func TestModelsListPlanSessionLineAfterRows_0085(t *testing.T) {
	c := newCfgEnv(t)
	savePlanSession(t, "acct-a")
	t.Setenv("ANTHROPIC_API_KEY", "test-only")
	withLister(t, func(ctx context.Context, id, key string, o provider.Options) (provider.Listing, error) {
		if id == "openai" {
			return failingLister("offline")(ctx, id, key, o)
		}
		return (&liveLister{ids: []string{"claude-listed-1"}}).list(ctx, id, key, o)
	})
	r := c.run("models", "list")
	table, line, ok := strings.Cut(r.stdout, "\nopenai: ")
	if !ok || !strings.Contains(table, "claude-listed-1") || strings.TrimSpace(line) != "no listing (offline)" {
		t.Fatalf("stdout %q, want claude's rows, then the openai line", r.stdout)
	}
}

// The helpers 0085 adds keep to their words: a session with no login has no
// account to key by; a kind is a file name's word; the first list that holds
// an id wins.
func TestKeptHelpers_0085(t *testing.T) {
	modelEnv(t)
	e := envHere(t)
	if kind, fp, plan := e.keptIdentity("grok", "", true); kind != "session" || fp != "" || plan {
		t.Errorf("keptIdentity with no login = %q %q %t, want session, no fingerprint, not a plan", kind, fp, plan)
	}
	if got := keptKindWord("Grok/../x"); got != "grok____x" {
		t.Errorf("keptKindWord = %q, want grok____x", got)
	}
	if got := firstNonEmpty(nil, []string{"a"}, []string{"b"}); !slices.Equal(got, []string{"a"}) {
		t.Errorf("firstNonEmpty = %q, want [a]", got)
	}
	if got := firstNonEmpty(nil, []string{}); got != nil {
		t.Errorf("firstNonEmpty of empty lists = %q, want none", got)
	}
}

// 0085-MADR S34: a plan limit's refusal prints no credit-or-rate note, though
// its call asked for an output limit.
func TestLineShowsNoCreditNoteForPlanLimit_0085(t *testing.T) {
	t.Setenv("OPENAI_API_KEY", "sk-test-only")
	msg := "llmprovider: quota exhausted: openai subscription_sharing_usage_limit_exceeded: The usage limit has been reached"
	refused := &llm.APIError{Status: 429, Provider: "openai", Code: "subscription_sharing_usage_limit_exceeded", Limit: llm.LimitPlan,
		Err: fmt.Errorf("%w: %s", llm.ErrQuota, msg), Retryable: new(false)}
	h := newModelHarness(t, llmtest.NewScript(llmtest.Turn{Err: refused}), t.TempDir())
	h.start(Prompt{})
	h.press("one\r")
	waitUntil(t, func() bool { return strings.Contains(h.stderr.String(), "Plan usage limit on openai") })
	h.press("\x04")
	if err := h.wait(); err != nil {
		t.Fatal(err)
	}
	got := h.stderr.String()
	if strings.Contains(got, "gobble asked for") {
		t.Errorf("stderr %q prints the output-limit note", got)
	}
	// The run's credential is an API key, so no advice to use one.
	if !strings.Contains(got, "Plan usage limit on openai\n") || strings.Contains(got, "Wait for the reset") {
		t.Errorf("stderr %q lacks the limit line, or advises a key to a key", got)
	}
}
