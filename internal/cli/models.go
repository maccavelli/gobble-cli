package cli

import (
	"cmp"
	"context"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/maccavelli/gobble-cli/llm/provider"
)

// listModels lists a provider's models. TestMain replaces it with a lister
// that fails offline, so no test lists over the network (0020-MADR D7).
var listModels = provider.List

// listRetry is the least time between a failed listing and its retry
// (0020-MADR D3).
const listRetry = time.Minute

// errNoListingKey is a listing not made, because the provider's key did not
// resolve (0005-PLAN F4-3a deviation 3).
var errNoListingKey = errors.New("the provider's key did not resolve, so its models were not listed")

// errListingsEnded is a listing not made, because its run had ended its
// listings (0046-MADR D1).
var errListingsEnded = errors.New("the run has ended its listings, so its models were not listed")

// endListingsWait bounds how long endListings waits for a listing that does
// not end when cancelled (0046-MADR D1, Q1). Tests shorten it.
var endListingsWait = 6 * time.Second

// refreshWaitBound bounds how long endListings waits for a sign-in refresh
// in flight, so its rotation is saved: 60 s, the refresh lock's own wait,
// past a refresh's longest hold of 45.6 s (0046-MADR D8, Q3;
// internal/auth's refreshPolicy). It applies only while a refresh runs.
// Tests shorten it.
var refreshWaitBound = 60 * time.Second

// listingOwner holds a run's background listings: the goroutines that list,
// the context they list under, and whether something has promised to end
// them (0046-MADR D1, D2 as amended). mu guards the rest; once ended is set,
// group gains no goroutine, so its Wait cannot race an Add.
type listingOwner struct {
	mu     sync.Mutex
	group  sync.WaitGroup
	ctx    context.Context
	cancel context.CancelFunc
	owned  bool
	ended  bool
}

// unownedListing, when not nil, is called when a listing starts on a run
// nobody owns: TestMain records where (0046-MADR D2 as amended). It is nil
// in gobble itself.
var unownedListing func()

// listingCtx is the context the run's listings list under: the run's own,
// cancelled by endListings.
func (e *runEnv) listingCtx() context.Context {
	o := &e.lists
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.ctx == nil {
		o.ctx, o.cancel = context.WithCancel(cmp.Or[context.Context](e.ctx, context.Background()))
	}
	return o.ctx
}

// goListing runs f on the run's listing group, and reports false, running
// nothing, once endListings has run.
func (e *runEnv) goListing(f func()) bool {
	o := &e.lists
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.ended {
		return false
	}
	if !o.owned && unownedListing != nil {
		unownedListing()
	}
	o.group.Go(f)
	return true
}

// ownListings promises that the run's listings will be ended: by run, or by
// a test's cleanup, which then calls endListings.
func (e *runEnv) ownListings() {
	e.lists.mu.Lock()
	e.lists.owned = true
	e.lists.mu.Unlock()
}

// endListings ends the run's listings: none starts after it, the running
// ones are cancelled, and it waits for them; then it closes the run's SDK
// cache, which ends the background work the SDK started for the run
// (0046-MADR D7). Both share endListingsWait (Q4), after which it says which
// providers were still listing, and whether the cache's work was not seen to
// end. Last it waits for the run's OAuth sessions' refreshes, up to
// refreshWaitBound (D8, Q3), and says which were still refreshing. ctx is
// the caller's, which may already be done as the run ends; the waits keep
// its values and drop its cancellation.
func (e *runEnv) endListings(ctx context.Context) {
	o := &e.lists
	o.mu.Lock()
	if o.ended {
		o.mu.Unlock()
		return
	}
	o.ended = true
	if o.cancel != nil {
		o.cancel()
	}
	o.mu.Unlock()
	base := context.WithoutCancel(ctx)
	bounded, cancel := context.WithTimeout(base, endListingsWait)
	defer cancel()
	done := make(chan struct{})
	go func() {
		o.group.Wait()
		close(done)
	}()
	var still []string
	select {
	case <-done:
	case <-bounded.Done():
		still = e.stillListing()
	}
	cacheErr := e.cache.Close(bounded)
	if still != nil || cacheErr != nil {
		attrs := []any{slog.Any("providers", still)}
		if cacheErr != nil {
			attrs = append(attrs, slog.String("cache", "the SDK's background work was not seen to end"))
		}
		e.log().WarnContext(base, "model listings still running at the end of the run", attrs...)
	}
	refreshing, stop := context.WithTimeout(base, refreshWaitBound)
	defer stop()
	if err := e.sessions.Wait(refreshing); err != nil {
		e.log().WarnContext(base, "a sign-in refresh was still running at the end of the run; its rotated login may not be saved",
			slog.String("refreshing", err.Error()))
	}
}

// stillListing are the providers whose listing, first or retried, has not
// ended.
func (e *runEnv) stillListing() []string {
	e.listingsMu.Lock()
	defer e.listingsMu.Unlock()
	var ids []string
	for id, l := range e.listings {
		if !l.idle() {
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)
	return ids
}

// modelListing is the process's listing of one provider's models
// (0020-MADR D3): started once, waited for by the first reader, kept when
// live, and retried in the background at most once per listRetry when it
// failed.
type modelListing struct {
	fetch func() provider.Listing
	now   func() time.Time
	// spawn runs a listing's goroutine under its run's owner, or reports
	// that the run's listings have ended and it ran nothing (0046-MADR D1).
	spawn func(func()) bool
	once  sync.Once
	ready chan struct{} // closed when the first listing has ended

	mu       sync.Mutex
	result   provider.Listing
	at       time.Time // when result was listed
	retrying bool
	// attempts counts the listings ended; warned is the attempt last warned
	// of (0020-MADR D6).
	attempts, warned int

	// kept is the listing an earlier run kept on disk, shown while this
	// one runs (0025-MADR D4).
	kept kept
	// plan says the listing is made with a ChatGPT plan session, whose
	// models are the plan's own and never gobble's static ones (0085-MADR
	// S12). kind and fp name the credential the kept listing is keyed by
	// (S17).
	plan     bool
	kind, fp string
	// noDefaultOnce makes the run's "no model is offered" warning once.
	noDefaultOnce sync.Once
}

func newModelListing(fetch func() provider.Listing, now func() time.Time, spawn func(func()) bool) *modelListing {
	return &modelListing{fetch: fetch, now: now, spawn: spawn, ready: make(chan struct{})}
}

// idle reports whether l's first listing has ended and no retry runs.
func (l *modelListing) idle() bool {
	select {
	case <-l.ready:
	default:
		return false
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	return !l.retrying
}

// start begins the first listing, once. When the run's listings have
// ended, it lists here instead: fetch then answers at once, listing nothing.
func (l *modelListing) start() {
	l.once.Do(func() {
		first := func() {
			r := l.fetch()
			l.mu.Lock()
			l.result, l.at = r, l.now()
			l.attempts++
			l.mu.Unlock()
			close(l.ready)
		}
		if !l.spawn(first) {
			first()
		}
	})
}

// get waits for the first listing, starts a retry when the kept one failed
// listRetry or more ago, and returns the kept one.
func (l *modelListing) get() provider.Listing {
	l.start()
	<-l.ready
	l.mu.Lock()
	defer l.mu.Unlock()
	if !l.result.Live && !l.retrying && l.now().Sub(l.at) >= listRetry {
		l.retrying = l.spawn(l.retry) // none once the run's listings have ended
	}
	return l.result
}

// peek is the kept listing without waiting: ok is false while the first
// listing runs. It starts the listing, and a retry as get does.
func (l *modelListing) peek() (provider.Listing, bool) {
	l.start()
	select {
	case <-l.ready:
		return l.get(), true
	default:
		return provider.Listing{}, false
	}
}

// retry lists again and keeps the answer, live or not, with its time.
func (l *modelListing) retry() {
	r := l.fetch()
	l.mu.Lock()
	defer l.mu.Unlock()
	l.result, l.at, l.retrying = r, l.now(), false
	l.attempts++
}

// unwarned is the kept listing when it failed and its attempt was not yet
// warned of, which it now is: one warning per attempt (0020-MADR D6).
func (l *modelListing) unwarned() (provider.Listing, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if (l.result.Live && l.result.Source != sourceStale) || l.attempts == 0 || l.warned == l.attempts {
		return provider.Listing{}, false
	}
	l.warned = l.attempts
	return l.result, true
}

// warnListing warns that provider id's listing failed, once per attempt:
// the run's provider's, and each one gobble models list shows. Another
// provider's failure is a record in the log file and its state, not a line
// at start (0020-MADR D6; 0025-MADR D4).
func (e *runEnv) warnListing(id string, l *modelListing) {
	if r, ok := l.unwarned(); ok {
		e.log().WarnContext(e.ctx, listingWords(id, r, l.plan), slog.String("provider", id), slog.String("kind", provider.ErrorKind(r.Err))) //nolint:sloglint // the warning's words name the reason (0085-MADR S14)
	}
}

// listingWords is a degraded listing's warning and log record in gobble's
// words, never the provider's text (0085-MADR S14): a failed listing and its
// reason, a valid listing that listed no model, or a stale one with the time
// it was listed. A failed plan session's listing offers no models; any other
// credential's offers the models gobble knows.
func listingWords(id string, r provider.Listing, plan bool) string {
	_, reason, _ := listingState(id, r, time.Now(), plan)
	failed := strings.Join(slices.DeleteFunc([]string{"model listing failed", reason}, func(s string) bool { return s == "" }), " ")
	switch {
	case r.Live && r.Source == sourceStale:
		return failed + "; showing the models listed at " + r.FetchedAt.Local().Format("15:04")
	case provider.ListedNothing(r.Err):
		return "the listing lists no models"
	case plan:
		return failed + "; no models offered"
	}
	return failed + "; offering the models gobble knows"
}

// cachedListing is the listing this run already started for id, or none
// when it started no listing. It waits for the one it started.
func (e *runEnv) cachedListing(id string) provider.Listing {
	e.listingsMu.Lock()
	l := e.listings[id]
	e.listingsMu.Unlock()
	if l == nil {
		return provider.Listing{}
	}
	return l.get()
}

// modelListing is the listing of sel's models for this process, made with
// sel's credential. A failed listing is the static models, and a record in
// the log file names the provider and the failure's kind, never its text
// (0020-MADR D6); warnListing warns of it.
func (e *runEnv) modelListing(sel provider.Selection) *modelListing {
	e.listingsMu.Lock()
	defer e.listingsMu.Unlock()
	if l, ok := e.listings[sel.ID]; ok {
		return l
	}
	key := e.knownKey(sel.ID) // in Pi's order (0005-PLAN F4-3a)
	login := key == "" && e.knownLogin(sel.ID)
	o := e.providerOptions(sel.ID, provider.Options{ClientName: appName, ClientVersion: identity().Version})
	// The listing ranks by the current document: the refreshed copy, else the
	// built-in one (0071-MADR P6; 0072-MADR D7, M74). New and the sign-in
	// wizard get none.
	o.ModelData = provider.CurrentModelData()
	if login {
		o.Logins = e.logins() // a login lists as a key does (0005-PLAN F4-3b decision 9)
	}
	// The listing an earlier run kept is shown while this one runs, and
	// served after a transient failure (0025-MADR D4).
	kind, fp, plan := e.keptIdentity(sel.ID, key, login)
	k := readKept(sel.ID, kind, fp, time.Now(), e.reportCatalogFault)
	o.LastGood, o.LastGoodAt = k.usable, k.at
	// fallback is what a listing that was not made offers: gobble's static
	// models, and for a plan session none, since the plan refuses them
	// (0085-MADR S12).
	fallback := func() []string {
		if plan {
			return nil
		}
		return provider.Models(sel.ID)
	}
	l := newModelListing(func() provider.Listing {
		ctx := e.listingCtx()
		if ctx.Err() != nil { // the run's listings have ended (0046-MADR D1)
			return provider.Listing{Models: fallback(), Err: errListingsEnded}
		}
		if key == "" && !login && provider.CredentialVar(sel.ID) != "" { // Ollama takes no key (0025-MADR D5)
			// A key that did not resolve, already warned of, lists nothing: no
			// request goes without one (0005-PLAN F4-3a deviation 3).
			return provider.Listing{Models: fallback(), Err: errNoListingKey}
		}
		r, err := listModels(ctx, sel.ID, key, o)
		if err != nil {
			r = provider.Listing{Models: fallback(), Err: err}
		}
		if !r.Live || r.Source == sourceStale { // the log file's record; warnListing warns of the run's (0025-MADR D4)
			e.log().InfoContext(e.ctx, listingWords(sel.ID, r, plan), slog.String("provider", sel.ID), slog.String("kind", provider.ErrorKind(r.Err))) //nolint:sloglint // the record's words name the reason (0085-MADR S14)
		}
		if r.Live && r.Source == "live" {
			writeKept(sel.ID, kind, fp, r, e.reportCatalogFault)
		}
		return r
	}, time.Now, e.goListing)
	l.kept = k
	l.plan, l.kind, l.fp = plan, kind, fp
	if e.listings == nil {
		e.listings = map[string]*modelListing{}
	}
	e.listings[sel.ID] = l
	return l
}

// startModelListing starts every credentialed provider's listing, the run's
// first, so the first session rarely waits for it (0020-MADR D3) and the
// others' states are ready soon after (0025-MADR D4).
func (e *runEnv) startModelListing() {
	if sel, err := e.chooseWith(e.chosenProvider()); err == nil {
		e.modelListing(sel).start()
	}
	for _, id := range provider.KeyProviders() {
		if e.hasCredential(id) {
			e.modelListing(provider.Selection{ID: id}).start()
		}
	}
}

// models is the listed models and the default: the listing's first when it
// is live, else the static default (0020-MADR D4). List never gives a live
// listing with no model; the length check keeps a replaced lister from
// panicking here.
func models(sel provider.Selection, l provider.Listing) ([]string, string) {
	if l.Live && len(l.Models) > 0 {
		return slices.Clone(l.Models), l.Models[0]
	}
	return slices.Clone(l.Models), sel.Model
}
