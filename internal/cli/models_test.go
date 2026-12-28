package cli

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/maccavelli/gobble-cli/acpclient"
	"github.com/maccavelli/gobble-cli/internal/testwait"
	"github.com/maccavelli/gobble-cli/llm"
	"github.com/maccavelli/gobble-cli/llm/llmtest"
	"github.com/maccavelli/gobble-cli/llm/provider"
	"github.com/maccavelli/gobble-cli/personality"
)

// withLister replaces listModels for one test.
func withLister(t *testing.T, fn func(context.Context, string, string, provider.Options) (provider.Listing, error)) {
	t.Helper()
	old := listModels
	listModels = fn
	t.Cleanup(func() { listModels = old })
}

// liveLister answers every listing live with ids, and counts the calls and
// what each named.
type liveLister struct {
	ids   []string
	calls atomic.Int64
	mu    sync.Mutex
	got   []string // "id key" per call
}

func (l *liveLister) list(_ context.Context, id, key string, _ provider.Options) (provider.Listing, error) {
	l.calls.Add(1)
	l.mu.Lock()
	l.got = append(l.got, id+" "+key)
	l.mu.Unlock()
	return provider.Listing{Live: true, Models: slices.Clone(l.ids)}, nil
}

// modelEnv is a runEnv as `gobble acp` builds one, in a fresh home, with
// warnings written to the returned buffer.
func modelEnv(t *testing.T) (*runEnv, *syncBuffer) {
	t.Helper()
	t.Setenv("GOBBLE_HOME", t.TempDir())
	t.Chdir(t.TempDir())
	warnings := &syncBuffer{}
	out := &Output{out: &bytes.Buffer{}, err: &bytes.Buffer{}}
	e := &runEnv{ctx: t.Context(), out: out, logs: &lazyLog{out: out, stderr: warnings}}
	t.Cleanup(func() {
		if err := e.logs.close(); err != nil {
			t.Error(err)
		}
	})
	ownListings(t, e)
	e.processSettings("")
	return e, warnings
}

// ownListings makes t own e's listings: they end, and are waited for, in
// t's cleanup, before its home is removed or its log closed, since it is
// registered after both (0046-MADR D2 as amended).
func ownListings(t testing.TB, e *runEnv) {
	e.ownListings()
	t.Cleanup(func() {
		e.endListings(t.Context()) // done by now; endListings drops the cancellation
		// The model data refresh is the run's too: ended, and waited for
		// here, so none outlives the test's home (0072-MADR D20).
		e.endModelData()
		e.modelData.group.Wait()
	})
}

// The tests' lister fails offline, so no test lists over the network
// (0020-MADR D7).
func TestListerIsOffline(t *testing.T) {
	if _, err := listModels(t.Context(), "openai", "k", provider.Options{}); !errors.Is(err, errOfflineList) {
		t.Fatalf("listModels gave %v, want the offline lister's error", err)
	}
}

// The model choice is the listing's, its first the default, listed with the
// chosen provider's credential (0020-MADR D3, D4).
func TestModelChoiceFromListing(t *testing.T) {
	e, _ := modelEnv(t)
	t.Setenv("OPENAI_API_KEY", "test-only")
	l := &liveLister{ids: []string{"gpt-6-astra", "gpt-6-luna", "gpt-5-mini"}}
	withLister(t, l.list)
	c := e.modelChoice()
	if c.Provider != "openai" || c.Default != "gpt-6-astra" || !slices.Equal(c.Models, l.ids) {
		t.Fatalf("model choice %+v, want openai's listing with gpt-6-astra the default", c)
	}
	if !slices.Equal(l.got, []string{"openai test-only"}) {
		t.Fatalf("listed %q, want openai with its key once", l.got)
	}
}

// One listing serves the process: the agent's start and every model choice,
// from any goroutine (0020-MADR D3).
func TestModelChoiceListsOnce(t *testing.T) {
	e, _ := modelEnv(t)
	t.Setenv("OPENAI_API_KEY", "test-only")
	l := &liveLister{ids: []string{"gpt-6-luna"}}
	withLister(t, l.list)
	e.agentOptions()
	var wg sync.WaitGroup
	for range 5 {
		wg.Go(func() { e.modelChoice() })
	}
	wg.Wait()
	if n := l.calls.Load(); n != 1 {
		t.Fatalf("%d listings, want 1", n)
	}
}

// A failed listing offers the static models and default, and its warning
// names the provider and the failure's kind, never its text, in the warning
// stream or the log file (0020-MADR D4, D6).
func TestModelChoiceFallsBack(t *testing.T) {
	e, warnings := modelEnv(t)
	t.Setenv("OPENAI_API_KEY", "test-only")
	withLister(t, func(context.Context, string, string, provider.Options) (provider.Listing, error) {
		return provider.Listing{}, fmt.Errorf("%w: Incorrect API key provided: sk-pl***nt", llm.ErrAuth)
	})
	static := provider.Models("openai")
	if c := e.modelChoice(); c.Provider != "openai" || c.Default != static[0] || !slices.Equal(c.Models, static) {
		t.Fatalf("model choice %+v, want openai's static models", c)
	}
	dirs, _, err := systemDirs()
	if err != nil {
		t.Fatal(err)
	}
	logged, err := os.ReadFile(filepath.Join(dirs.State, "logs", "gobble.log"))
	if err != nil {
		t.Fatal(err)
	}
	w := warnings.String()
	// The words are gobble's, with the state's reason (0085-MADR S14).
	for _, want := range []string{"model listing failed — gobble auth login openai; offering the models gobble knows", "provider=openai", "kind=auth"} {
		if !strings.Contains(w, want) {
			t.Errorf("warnings %q lack %q", w, want)
		}
	}
	if strings.Contains(w, "sk-pl") || strings.Contains(string(logged), "sk-pl") {
		t.Fatalf("the failure's text reached the warnings or the log:\n%s\n%s", w, logged)
	}
}

// A failed listing is retried in the background, once a minute at most, and
// a live one is kept (0020-MADR D3).
func TestModelListingRetries(t *testing.T) {
	var now atomic.Int64 // seconds since the start
	start := time.Now()
	fake := func() time.Time { return start.Add(time.Duration(now.Load()) * time.Second) }
	var fetches, spawned atomic.Int64
	release := make(chan struct{})
	var group sync.WaitGroup // the listing's goroutines, ended before the test (0046-MADR D2)
	t.Cleanup(group.Wait)
	// A failure before the release lets a retry go first, so group.Wait,
	// which runs after this, does not hang and hide the failure.
	var released sync.Once
	releaseRetry := func() { released.Do(func() { close(release) }) }
	t.Cleanup(releaseRetry)
	l := newModelListing(func() provider.Listing {
		if fetches.Add(1) == 1 {
			return provider.Listing{Models: []string{"static"}}
		}
		<-release
		return provider.Listing{Live: true, Models: []string{"listed"}}
	}, fake, func(f func()) bool { spawned.Add(1); group.Go(f); return true })

	// A retry runs in its own goroutine, which get starts through spawn,
	// under its lock, before it returns: one not spawned when get has
	// returned never starts, so "none started" is known at once, with no
	// window (0095-MADR R2, T4). The first listing is the one spawn.
	noRetry := func(when string) {
		t.Helper()
		if n, f := spawned.Load(), fetches.Load(); n != 1 || f != 1 {
			t.Fatalf("%d spawned and %d fetches %s, want the first listing alone", n, f, when)
		}
	}
	if r := l.get(); r.Live {
		t.Fatalf("first get %+v, want the failed listing", r)
	}
	noRetry("at the start")
	now.Store(59)
	l.get()
	noRetry("at 59 s")
	now.Store(60)
	if r := l.get(); r.Live {
		t.Fatalf("get at 60 s %+v, want the failed listing while the retry runs", r)
	}
	l.get()
	testwait.Until(t, "the retry's fetch after 60 s", func() bool { return fetches.Load() == 2 })
	l.get() // a second get while the retry runs starts none
	releaseRetry()
	testwait.Until(t, "the retry's live listing kept", func() bool { return l.get().Live })
	now.Store(3600)
	if r := l.get(); !r.Live || fetches.Load() != 2 {
		t.Fatalf("an hour on: %+v after %d fetches, want the kept live listing after 2", r, fetches.Load())
	}
}

// endListings cancels a run's listings and returns once they have ended: a
// listing waiting on its context answers, and keeps its file, before it
// returns. A listing started after it calls no lister (0046-MADR D1).
func TestEndListingsWaits(t *testing.T) {
	e, _ := modelEnv(t)
	t.Setenv("ANTHROPIC_API_KEY", "test-only")
	t.Setenv("OPENAI_API_KEY", "test-only")
	var calls atomic.Int64
	started := make(chan struct{}, 1)
	withLister(t, func(ctx context.Context, id, _ string, _ provider.Options) (provider.Listing, error) {
		calls.Add(1)
		started <- struct{}{}
		<-ctx.Done()
		return provider.Listing{Live: true, Source: "live", Models: []string{id + "-late"}, FetchedAt: time.Now()}, nil
	})
	l := e.modelListing(provider.Selection{ID: "claude"})
	l.start()
	testwait.For(t, "claude's listing to start", started)
	e.endListings(t.Context())
	if !l.idle() {
		t.Fatal("endListings returned while claude's listing ran")
	}
	path, err := catalogFile("claude", keptKey, keptFingerprint(keptKey, "test-only"))
	if err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(path); err != nil || !strings.Contains(string(b), "claude-late") {
		t.Fatalf("claude's kept listing %q (%v), want the listing's answer, written before endListings returned", b, err)
	}
	after := e.modelListing(provider.Selection{ID: "openai"})
	after.start()
	if r := after.get(); calls.Load() != 1 || !errors.Is(r.Err, errListingsEnded) {
		t.Fatalf("a listing after endListings: %+v after %d lister calls, want errListingsEnded and 1 call", r, calls.Load())
	}
}

// A listing that ignores its cancellation holds endListings for
// endListingsWait at most, and is named in a Warn record (0046-MADR D1, Q1).
// It runs in a synctest bubble, so the bound is exact virtual time
// (0095-MADR R3, R25, T1).
func TestEndListingsBound(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		e, warnings := modelEnv(t)
		t.Setenv("ANTHROPIC_API_KEY", "test-only")
		old := endListingsWait
		endListingsWait = 50 * time.Millisecond // not the default, so a bound that ignores it fails
		t.Cleanup(func() { endListingsWait = old })
		release, started := make(chan struct{}), make(chan struct{}, 1)
		withLister(t, func(context.Context, string, string, provider.Options) (provider.Listing, error) {
			started <- struct{}{}
			<-release // the context is ignored
			return provider.Listing{}, errors.New("released")
		})
		l := e.modelListing(provider.Selection{ID: "claude"})
		l.start()
		<-started
		begin := time.Now()
		e.endListings(t.Context())
		took := time.Since(begin)
		close(release)
		synctest.Wait()
		if !l.idle() {
			t.Fatal("claude's listing did not end once released")
		}
		if took != endListingsWait {
			t.Errorf("endListings took %s, want the bound, %s", took, endListingsWait)
		}
		if w := warnings.String(); !strings.Contains(w, "model listings still running at the end of the run") || !strings.Contains(w, "claude") {
			t.Errorf("warnings %q, want the record naming claude", w)
		}
	})
}

// A run ends its background listings before Main returns: claude's, which
// lists until it is cancelled and then unwinds, as a request does, while
// openai is the run's provider. Main's own context is cancelled as it
// returns, so only the run's wait can see the unwind end (0046-MADR D1).
// The unwind is held until the test has seen Main wait for it, then
// released (0095-MADR R1, T4, T5); endListingsWait is an hour, so only
// claude's end can end that wait (T2).
func TestRunEndsListings(t *testing.T) {
	withModel(t, llmtest.NewScript(llmtest.Text("fine")))
	home := t.TempDir()
	t.Chdir(t.TempDir())
	t.Setenv("OPENAI_API_KEY", "test-only")
	t.Setenv("ANTHROPIC_API_KEY", "test-only")
	t.Setenv("GOBBLE_HOME", home)
	old := endListingsWait
	endListingsWait = time.Hour
	t.Cleanup(func() { endListingsWait = old })
	claudeIn, unwind := make(chan struct{}), make(chan struct{})
	var once sync.Once
	var returned atomic.Bool
	begun, stop := testwait.Context(t, "claude's listing to begin")
	defer stop()
	withLister(t, func(ctx context.Context, id, _ string, _ provider.Options) (provider.Listing, error) {
		if id == "claude" {
			once.Do(func() { close(claudeIn) })
			<-ctx.Done()
			<-unwind // the unwind, held until the test releases it
			returned.Store(true)
			return provider.Listing{}, ctx.Err()
		}
		select { // the run waits for openai's listing, so claude's has begun before the run can end
		case <-claudeIn:
		case <-begun.Done():
		}
		return provider.Listing{Live: true, Source: "live", Models: []string{id + "-1"}, FetchedAt: time.Now()}, nil
	})
	done := make(chan result, 1)
	go func() {
		var out, errw bytes.Buffer
		code := Main(t.Context(), []string{"-p", "hi"}, nil, &out, &errw)
		done <- result{code: code, stdout: out.String(), stderr: errw.String()}
	}()
	testwait.Until(t, "the run's end waiting for claude's listing", func() bool {
		return len(done) > 0 || parkedIn("(*runEnv).endListings(")
	})
	select {
	case r := <-done:
		t.Fatalf("Main returned (exit %d, stderr %q) with claude's listing still unwinding", r.code, r.stderr)
	default:
	}
	close(unwind)
	r := testwait.For(t, "Main's return once claude's listing ended", done)
	if r.code != ExitOK {
		t.Fatalf("exit %d, stderr %q", r.code, r.stderr)
	}
	// openai-1 is a model no source states a limit for: S10's line, in the
	// terminal's default personality, comes before the reply (0071-MADR
	// P45, the owner's "Expect the new output (Recommended)").
	if r.stdout != "Nothing states openai-1's output limit, so gobble assumes 16,384 tokens, fitted to the window. "+
		"Set maxTokens for openai-1 in models.json to change that.\n\nfine\n" {
		t.Fatalf("stdout %q", r.stdout)
	}
	if !returned.Load() {
		t.Fatal("Main returned with claude's listing still running")
	}
}

// parkedIn reports whether a goroutine is blocked in a select whose frame,
// the first below the runtime's, is fn (for example
// "(*runEnv).endListings("), read from every goroutine's stack: the event
// that a call waits there and cannot return before what it waits for ends
// (0095-MADR R2, T4).
func parkedIn(fn string) bool {
	buf := make([]byte, 1<<20)
	for {
		n := runtime.Stack(buf, true)
		if n < len(buf) {
			buf = buf[:n]
			break
		}
		buf = make([]byte, 2*len(buf))
	}
	for g := range strings.SplitSeq(string(buf), "\n\n") {
		lines := strings.Split(g, "\n")
		if len(lines) < 2 || !strings.Contains(lines[0], "[select") {
			continue
		}
		for _, l := range lines[1:] {
			if strings.HasPrefix(l, "\t") || strings.HasPrefix(l, "runtime.") {
				continue
			}
			if strings.Contains(l, fn) {
				return true
			}
			break
		}
	}
	return false
}

// With no credential there is no model choice and no listing (0020-MADR D3).
func TestNoCredentialNoListing(t *testing.T) {
	e, _ := modelEnv(t)
	l := &liveLister{ids: []string{"x"}}
	withLister(t, l.list)
	e.agentOptions()
	if c := e.modelChoice(); c.Provider != "" || c.Models != nil || c.Default != "" {
		t.Fatalf("model choice %+v, want none", c)
	}
	if n := l.calls.Load(); n != 0 {
		t.Fatalf("%d listings without a credential, want 0", n)
	}
}

// The ACP model option offers the listed models, past the static six;
// /model takes any of them, and the next request names it (0020-MADR D5;
// issue 1). It runs the agent gobble's modes run, through acpclient, since
// internal/cli may not import the SDK (archtest rule 2; 0020-PLAN P2
// deviation 4); set_config_option reaches the same setConfig, which
// acpserver's TestConfigOptionsPersist covers.
func TestModelOptionOffersListedModels(t *testing.T) {
	e, _ := modelEnv(t)
	t.Setenv("OPENAI_API_KEY", "test-only")
	listed := []string{"gpt-6-luna", "gpt-5.6-luna", "gpt-4.1-mini", "gpt-5.6-terra", "gpt-6.1-sol", "gpt-6-astra", "gpt-5-nano", "gpt-5-mini"}
	withLister(t, (&liveLister{ids: listed}).list)
	script := llmtest.NewScript(llmtest.Text("ok"))
	withModel(t, script)
	// replies reads the config_option_update from its params, which the
	// connection is asked for (0039-PLAN deviation 11).
	conn, err := e.startAgentWith(t.Context(), nil, true, false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := conn.Close(); err != nil {
			t.Error(err)
		}
	})
	var mu sync.Mutex
	var updates []acpclient.Update
	s, err := conn.NewSession(t.Context(), t.TempDir(), func(u acpclient.Update) {
		mu.Lock()
		updates = append(updates, u)
		mu.Unlock()
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Prompt(t.Context(), acpclient.Prompt{Text: "/model gpt-5-nano"}); err != nil {
		t.Fatal(err)
	}
	said, offered, current := replies(&mu, updates)
	// gobble's sessions speak dry (0022-PLAN P2): the reply is one of its
	// variants, whole.
	dry, err := personality.New(personality.Options{Name: personality.Dry})
	if err != nil {
		t.Fatal(err)
	}
	if want := dry.Variants(personality.ModelSet, personality.Args{"model": "openai/gpt-5-nano"}); !slices.Contains(want, said) {
		t.Fatalf("/model gpt-5-nano answered %q, want one of %q", said, want)
	}
	var refs []string // the option's values are provider/model refs (0025-MADR D1)
	for _, m := range listed {
		refs = append(refs, "openai/"+m)
	}
	if !slices.Equal(offered, refs) || current != "openai/gpt-5-nano" {
		t.Fatalf("model option offers %q with %q current, want %q with openai/gpt-5-nano", offered, current, refs)
	}
	if _, err := s.Prompt(t.Context(), acpclient.Prompt{Text: "x"}); err != nil {
		t.Fatal(err)
	}
	if reqs := script.Requests(); len(reqs) != 1 || reqs[0].Model != "gpt-5-nano" {
		t.Fatalf("%d requests, want one naming gpt-5-nano", len(reqs))
	}
}

// configUpdate is the part of a config_option_update's params the test
// reads.
type configUpdate struct {
	Update struct {
		SessionUpdate string `json:"sessionUpdate"`
		ConfigOptions []struct {
			ID           string `json:"id"`
			CurrentValue string `json:"currentValue"`
			// Options are values, or groups of them (0025-MADR D5).
			Options []struct {
				Value   string `json:"value"`
				Group   string `json:"group"`
				Options []struct {
					Value string `json:"value"`
				} `json:"options"`
			} `json:"options"`
		} `json:"configOptions"`
	} `json:"update"`
}

// replies is the agent's text, and the model option of the last
// config_option_update: its values, the recent group's left out, and its
// current value.
func replies(mu *sync.Mutex, updates []acpclient.Update) (said string, offered []string, current string) {
	mu.Lock()
	defer mu.Unlock()
	var text strings.Builder
	for _, u := range updates {
		if u.Kind == acpclient.KindAgentText {
			text.WriteString(u.Text)
		}
		var c configUpdate
		if u.Kind != acpclient.KindOther || json.Unmarshal(u.Params, &c) != nil || c.Update.SessionUpdate != "config_option_update" {
			continue
		}
		for _, o := range c.Update.ConfigOptions {
			if o.ID == "model" {
				offered, current = nil, o.CurrentValue
				for _, v := range o.Options {
					if v.Group == "" {
						offered = append(offered, v.Value)
					}
					if v.Group != "recent" {
						for _, g := range v.Options {
							offered = append(offered, g.Value)
						}
					}
				}
			}
		}
	}
	return text.String(), offered, current
}
