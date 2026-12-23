package cli

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/maccavelli/gobble-cli/acpserver"
	"github.com/maccavelli/gobble-cli/internal/appdirs"
	"github.com/maccavelli/gobble-cli/internal/fsaccess"
	"github.com/maccavelli/gobble-cli/internal/fsx"
	"github.com/maccavelli/gobble-cli/jsonx"
	"github.com/maccavelli/gobble-cli/llm/catalog"
	"github.com/maccavelli/gobble-cli/llm/provider"
)

// recentKept is how many recent models recent-models.json keeps (0025-MADR
// D3).
const recentKept = 10

// recentFileName is the recent models' file in the state directory; not
// models.json, gobble's custom models file, which shares the directory when
// GOBBLE_HOME is set (0025-PLAN deviation 4).
const recentFileName = "recent-models.json"

// lastGoodLimit is how old a kept listing may be to be shown, the SDK's own
// limit for WithLastGood (0041-MADR D6 of go-llmprovider-sdk).
const lastGoodLimit = 24 * time.Hour

// providerChoices are every key provider, in registry order, with its state
// and models (0025-MADR D4). run is the run's provider, whose models are
// runModels and whose listing a session waits for; the others are read as
// they stand, a listing still running shown by its kept listing, stale, or
// its static models.
func (e *runEnv) providerChoices(run string, runModels []string) []acpserver.ProviderChoice {
	var out []acpserver.ProviderChoice
	for _, id := range provider.KeyProviders() {
		p := acpserver.ProviderChoice{ID: id, Label: provider.Label(id), Source: e.credentialWords(id), Methods: signInWords(id)}
		if !e.hasCredential(id) {
			p.State = acpserver.StateNoCredential
			p.Reason = fmt.Sprintf("— set %s, or %s", provider.CredentialVar(id), e.signInHint(id))
			out = append(out, withKnown(p, false))
			continue
		}
		l := e.modelListing(provider.Selection{ID: id})
		if id == run {
			p.State, p.Reason, p.Age = listingState(id, l.get(), time.Now(), l.plan)
			p.Models = runModels
			out = append(out, withKnown(p, l.plan))
			continue
		}
		r, ok := l.peek()
		switch {
		case ok:
			p.State, p.Reason, p.Age = listingState(id, r, time.Now(), l.plan)
			if p.State.Usable() {
				p.Models = r.Models
			}
		case len(l.kept.models) > 0:
			p.State, p.Models, p.Age = acpserver.StateStale, l.kept.models, time.Since(l.kept.at)
		default:
			p.State = acpserver.StateListing
			if !l.plan { // a plan session's menu is the plan's own, never gobble's (0085-MADR S16)
				p.Models = provider.Models(id)
			}
		}
		out = append(out, withKnown(p, l.plan))
	}
	for _, srv := range e.modelsJSON().ChatServers() {
		out = append(out, e.chatProviderChoice(srv, run, runModels))
	}
	return out
}

// chatProviderChoice is a Chat Completions server in the picker, under its
// models.json label. It needs no credential (0036-MADR D5).
func (e *runEnv) chatProviderChoice(srv catalog.ChatServer, run string, runModels []string) acpserver.ProviderChoice {
	p := acpserver.ProviderChoice{ID: srv.ID, Label: srv.Label}
	l := e.modelListing(provider.Selection{ID: srv.ID})
	if srv.ID == run {
		p.State, p.Reason, p.Age = listingState(srv.ID, l.get(), time.Now(), false)
		p.Models = runModels
		return withKnown(p, false)
	}
	r, ok := l.peek()
	switch {
	case ok:
		p.State, p.Reason, p.Age = listingState(srv.ID, r, time.Now(), false)
		if p.State.Usable() {
			p.Models = r.Models
		}
	case len(l.kept.models) > 0:
		p.State, p.Models, p.Age = acpserver.StateStale, l.kept.models, time.Since(l.kept.at)
	default:
		p.State = acpserver.StateListing
	}
	return withKnown(p, false)
}

// withKnown is p with the models gobble knows of it when it offers none, for
// /models (0025-MADR D5); a plan session shows none, on any surface, since
// the plan refuses them (0085-MADR S31, which narrows 0025-MADR D5).
func withKnown(p acpserver.ProviderChoice, plan bool) acpserver.ProviderChoice {
	if !p.State.Usable() && !plan {
		p.Known = provider.KnownModels(p.ID)
	}
	return p
}

// listingState is a listing's state, reason and age: a live listing's, a
// stale one's with its age, a public one's not checked; a failed one's by
// its error (0025-MADR D4, deviation 1).
func listingState(id string, r provider.Listing, now time.Time, plan bool) (acpserver.ProviderState, string, time.Duration) {
	switch {
	case r.Live && r.Source == sourceStale:
		return acpserver.StateStale, "", now.Sub(r.FetchedAt)
	case r.Live && provider.PublicListing(id):
		return acpserver.StateNotChecked, "", 0
	case r.Live:
		return acpserver.StateLive, "", 0
	}
	state, reason := acpserver.StateOf(id, r.Err)
	if plan && state == acpserver.StateNotListed {
		// A plan session never offers the static menu, which the plan
		// refuses: `no listing` is not usable (0085-MADR S12).
		state = acpserver.StateNoListing
	}
	return state, reason, 0
}

// recentFile is recent-models.json's shape.
type recentFile struct {
	Recent []string `json:"recent"`
}

// recentMu guards the recent models, read once from recent-models.json, and its
// writes (0025-MADR D3).
var recentMu sync.Mutex

// recentModels are the recent models, newest first: recent-models.json's, read
// once a process; an unreadable file is none, with a warning.
func (e *runEnv) recentModels() []string {
	recentMu.Lock()
	defer recentMu.Unlock()
	return slices.Clone(e.loadRecent())
}

// loadRecent reads recent-models.json once; recentMu is held.
func (e *runEnv) loadRecent() []string {
	if e.recentLoaded {
		return e.recent
	}
	e.recentLoaded = true
	path, err := stateFile(recentFileName)
	if err != nil {
		return nil
	}
	b, err := os.ReadFile(path) //nolint:gosec // G304: the state directory's own recent-models.json
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	var f recentFile
	if err != nil {
		err = fsaccess.Explain(path, fsaccess.Read, err) // 0092-MADR K6b
	} else {
		err = jsonx.UnmarshalStrict(b, &f)
	}
	if err != nil {
		e.warnFile(recentFileName, err, "; the recent models are not read")
		return nil
	}
	e.recent = f.Recent
	return e.recent
}

// rememberModel puts ref first among the recent models, ten kept, each
// once, and writes recent-models.json owner-only; a failed write is a warning.
func (e *runEnv) rememberModel(ref string) {
	recentMu.Lock()
	defer recentMu.Unlock()
	recent := slices.DeleteFunc(slices.Clone(e.loadRecent()), func(r string) bool { return r == ref })
	recent = append([]string{ref}, recent...)
	if len(recent) > recentKept {
		recent = recent[:recentKept]
	}
	e.recent = recent
	path, err := stateFile(recentFileName)
	if err == nil {
		var b []byte
		if b, err = jsonx.MarshalStrict(recentFile{Recent: recent}, jsontext.WithIndent("  ")); err == nil {
			err = writePrivate(path, append(b, '\n'))
		}
	}
	if err != nil {
		e.warnFile(recentFileName, err, "")
	}
}

// warnFile warns of err, met on the state or cache file label names, with
// suffix after it. A file fault D1 explained is warned once per path per run,
// on stderr or under `gobble acp` in the log alone (0092-MADR K6b, X6, X11);
// any other error, as a file that does not parse, is warned as before.
func (e *runEnv) warnFile(label string, err error, suffix string) {
	if _, ok := errors.AsType[*fsaccess.Error](err); ok {
		e.reportFileFault(fmt.Errorf("%s: %w%s", label, err, suffix))
		return
	}
	e.out.Warnf("%s: %v%s", label, err, suffix)
}

// reportCatalogFault reports the first fault of the kept listings in a run,
// a read or a write, with D1's text; the others in the same run are not
// repeated: once per run for the catalog directory (0092-MADR K4b-r, K4c-r).
func (e *runEnv) reportCatalogFault(err error) {
	e.catalogFaultOnce.Do(func() { e.reportFileFault(err) })
}

// stateFile is name in the state directory, which it creates owner-only.
func stateFile(name string) (string, error) {
	dirs, _, err := systemDirs()
	if err != nil {
		return "", err
	}
	if err := appdirs.EnsurePrivateDir(dirs.State); err != nil {
		return "", err
	}
	return filepath.Join(dirs.State, name), nil
}

// keptListing is a provider's listing kept on disk: its models, its usable
// ids for WithLastGood, and when it was read (0025-MADR D4).
type keptListing struct {
	Models    []string  `json:"models"`
	Usable    []string  `json:"usable"`
	FetchedAt time.Time `json:"fetchedAt"`
}

// kept is a listing read from disk, for display and WithLastGood.
type kept struct {
	models, usable []string
	at             time.Time
}

// keptKey is the kept listing's kind for an API key, and keptSession the
// kind of a session whose kind the SDK states none.
const (
	keptKey     = "key"
	keptSession = "session"
)

// sourceStale is a listing's Source when it is the last good listing served after a
// transient failure (0025-MADR D4).
const sourceStale = "stale"

// keptFingerprint is the first 16 hex characters of SHA-256 over kind, a NUL
// and secret, the account id of a session or an API key: it names a kept
// listing without spelling either (0085-MADR S17).
func keptFingerprint(kind, secret string) string {
	sum := sha256.Sum256([]byte(kind + "\x00" + secret))
	return hex.EncodeToString(sum[:])[:16]
}

// keptIdentity is the credential a listing of provider id is made with, as
// its kept listing is keyed: its kind (keptKey, or the session's kind) and
// the fingerprint of its key or account, "" for a session with no account,
// which keeps nothing (0085-MADR S17, S32); and whether it is a ChatGPT plan
// session (S12). key is the resolved API key, "" when login is true.
func (e *runEnv) keptIdentity(id, key string, login bool) (kind, fp string, plan bool) {
	if !login {
		return keptKey, keptFingerprint(keptKey, key), false
	}
	kind = keptSession
	var l *provider.Login
	if store := e.logins(); store != nil {
		l, _ = store.Load(e.ctx, id) //nolint:errcheck // an unreadable login keeps and shows nothing
	}
	if k := provider.SessionKindOf(id, l); k != "" {
		kind = k
	}
	if l != nil && l.AccountID != "" {
		fp = keptFingerprint(kind, l.AccountID)
	}
	return kind, fp, provider.PlanKind(kind)
}

// errNoKeptFile is a kept listing with no file: the session has no account to
// key it by (0085-MADR S32).
var errNoKeptFile = errors.New("a session with no account keeps no listing")

// keptKindWord is kind as a file name's word: lowercase letters, digits and
// underscores, whatever the stored kind holds.
func keptKindWord(kind string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '_' {
			return r
		}
		return '_'
	}, strings.ToLower(kind))
}

// catalogPath is <cache>/catalog/<id>.<kind>.<fp>.json, kind being keptKey or
// the session's kind and fp the fingerprint of the key or account
// (keptFingerprint); nothing is created. A session with no account has an
// empty fp and no path (0085-MADR S17, S32).
func catalogPath(id, kind, fp string) (string, error) {
	if fp == "" {
		return "", errNoKeptFile
	}
	dirs, _, err := systemDirs()
	if err != nil {
		return "", err
	}
	return filepath.Join(dirs.Cache, "catalog", id+"."+keptKindWord(kind)+"."+fp+".json"), nil
}

// catalogFile is catalogPath, its directory created, for a write.
func catalogFile(id, kind, fp string) (string, error) {
	path, err := catalogPath(id, kind, fp)
	if err != nil {
		return "", err
	}
	if err := appdirs.EnsurePrivateDir(filepath.Dir(path)); err != nil {
		return "", err
	}
	return path, nil
}

// readKept is provider id's kept listing for the credential kind and fp name,
// when one exists within a day. It creates nothing (0046-MADR D6). A file that
// exists and cannot be read is passed to report, when it is not nil, as D1's
// error; the live listing is unaffected (0092-MADR K4b).
func readKept(id, kind, fp string, now time.Time, report func(error)) kept {
	path, err := catalogPath(id, kind, fp)
	if err != nil {
		return kept{}
	}
	b, err := os.ReadFile(path) //nolint:gosec // G304: the cache directory's own catalog/<id>.json
	if err != nil {
		if !errors.Is(err, fs.ErrNotExist) && report != nil {
			report(fsaccess.Explain(path, fsaccess.Read, err))
		}
		return kept{}
	}
	var k keptListing
	if jsonx.UnmarshalStrict(b, &k) != nil || k.FetchedAt.IsZero() || now.Sub(k.FetchedAt) > lastGoodLimit {
		return kept{}
	}
	return kept{models: k.Models, usable: k.Usable, at: k.FetchedAt}
}

// writeKept keeps a live listing on disk for the next run. The listing
// itself succeeded, so a failure does not fail it: a file fault, the
// directory's included, is passed to report, when it is not nil, as D1's
// error (0092-MADR K4c, K4d).
func writeKept(id, kind, fp string, r provider.Listing, report func(error)) {
	path, err := catalogFile(id, kind, fp)
	if err == nil {
		var b []byte
		if b, err = jsonx.MarshalStrict(keptListing{Models: r.Models, Usable: r.Usable, FetchedAt: r.FetchedAt}); err == nil {
			err = writePrivate(path, b)
		}
	}
	if _, ok := errors.AsType[*fsaccess.Error](err); ok && report != nil {
		report(err)
	}
}

// The syncs writePrivate makes: seams a test replaces to record or fail
// them (0077-MADR W2 to W4).
var (
	syncPrivateFile = (*os.File).Sync
	syncPrivateDir  = fsx.SyncDirectory
)

// writePrivate replaces path with data through a temporary file in its
// directory, which os.CreateTemp opens owner-only. The file is synced before
// the rename and the directory after it, so the new content outlasts a
// crash; a failed file sync removes the temporary file, and a failed
// directory sync, after the rename, is returned, as fsx's atomic writes do.
// A rename Windows refuses is not retried (0077-MADR W2 to W5, the owner's
// "Sync the file and its folder").
//
// A failure is D1's error naming path: the temporary file beside it and the
// rename are path's own write (0092-MADR K4c, K6b).
func writePrivate(path string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".*.tmp")
	if err != nil {
		return fsaccess.Explain(path, fsaccess.Write, err)
	}
	name := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		return errors.Join(fsaccess.Explain(path, fsaccess.Write, err), tmp.Close(), os.Remove(name))
	}
	if err := syncPrivateFile(tmp); err != nil {
		return errors.Join(fsaccess.Explain(path, fsaccess.Write, err), tmp.Close(), os.Remove(name))
	}
	if err := tmp.Close(); err != nil {
		return errors.Join(fsaccess.Explain(path, fsaccess.Write, err), os.Remove(name))
	}
	if err := os.Rename(name, path); err != nil {
		return errors.Join(fsaccess.Explain(path, fsaccess.Replace, err), os.Remove(name))
	}
	if err := syncPrivateDir(filepath.Dir(path)); err != nil {
		return fsaccess.Explain(path, fsaccess.Write, err)
	}
	return nil
}
