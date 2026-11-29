package cli

import (
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"github.com/maccavelli/gobble-cli/acpserver"
	"github.com/maccavelli/gobble-cli/internal/appdirs"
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
			out = append(out, withKnown(p))
			continue
		}
		l := e.modelListing(provider.Selection{ID: id})
		if id == run {
			p.State, p.Reason, p.Age = listingState(id, l.get(), time.Now())
			p.Models = runModels
			out = append(out, withKnown(p))
			continue
		}
		r, ok := l.peek()
		switch {
		case ok:
			p.State, p.Reason, p.Age = listingState(id, r, time.Now())
			if p.State.Usable() {
				p.Models = r.Models
			}
		case len(l.kept.models) > 0:
			p.State, p.Models, p.Age = acpserver.StateStale, l.kept.models, time.Since(l.kept.at)
		default:
			p.State, p.Models = acpserver.StateListing, provider.Models(id)
		}
		out = append(out, withKnown(p))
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
		p.State, p.Reason, p.Age = listingState(srv.ID, l.get(), time.Now())
		p.Models = runModels
		return withKnown(p)
	}
	r, ok := l.peek()
	switch {
	case ok:
		p.State, p.Reason, p.Age = listingState(srv.ID, r, time.Now())
		if p.State.Usable() {
			p.Models = r.Models
		}
	case len(l.kept.models) > 0:
		p.State, p.Models, p.Age = acpserver.StateStale, l.kept.models, time.Since(l.kept.at)
	default:
		p.State = acpserver.StateListing
	}
	return withKnown(p)
}

// withKnown is p with the models gobble knows of it when it offers none, for
// /models (0025-MADR D5).
func withKnown(p acpserver.ProviderChoice) acpserver.ProviderChoice {
	if !p.State.Usable() {
		p.Known = provider.KnownModels(p.ID)
	}
	return p
}

// listingState is a listing's state, reason and age: a live listing's, a
// stale one's with its age, a public one's not checked; a failed one's by
// its error (0025-MADR D4, deviation 1).
func listingState(id string, r provider.Listing, now time.Time) (acpserver.ProviderState, string, time.Duration) {
	switch {
	case r.Live && r.Source == "stale":
		return acpserver.StateStale, "", now.Sub(r.FetchedAt)
	case r.Live && provider.PublicListing(id):
		return acpserver.StateNotChecked, "", 0
	case r.Live:
		return acpserver.StateLive, "", 0
	}
	state, reason := acpserver.StateOf(id, r.Err)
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
	if err == nil {
		err = jsonx.UnmarshalStrict(b, &f)
	}
	if err != nil {
		e.out.Warnf("%s: %v; the recent models are not read", recentFileName, err)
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
		e.out.Warnf("%s: %v", recentFileName, err)
	}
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

// catalogPath is <cache>/catalog/<id>.json; nothing is created.
func catalogPath(id string) (string, error) {
	dirs, _, err := systemDirs()
	if err != nil {
		return "", err
	}
	return filepath.Join(dirs.Cache, "catalog", id+".json"), nil
}

// catalogFile is catalogPath, its directory created, for a write.
func catalogFile(id string) (string, error) {
	path, err := catalogPath(id)
	if err != nil {
		return "", err
	}
	if err := appdirs.EnsurePrivateDir(filepath.Dir(path)); err != nil {
		return "", err
	}
	return path, nil
}

// readKept is provider id's kept listing, when one exists within a day. It
// creates nothing (0046-MADR D6).
func readKept(id string, now time.Time) kept {
	path, err := catalogPath(id)
	if err != nil {
		return kept{}
	}
	b, err := os.ReadFile(path) //nolint:gosec // G304: the cache directory's own catalog/<id>.json
	if err != nil {
		return kept{}
	}
	var k keptListing
	if jsonx.UnmarshalStrict(b, &k) != nil || k.FetchedAt.IsZero() || now.Sub(k.FetchedAt) > lastGoodLimit {
		return kept{}
	}
	return kept{models: k.Models, usable: k.Usable, at: k.FetchedAt}
}

// writeKept keeps a live listing on disk for the next run; a failure is
// not reported, since the listing itself succeeded.
func writeKept(id string, r provider.Listing) {
	path, err := catalogFile(id)
	if err != nil {
		return
	}
	b, err := jsonx.MarshalStrict(keptListing{Models: r.Models, Usable: r.Usable, FetchedAt: r.FetchedAt})
	if err != nil {
		return
	}
	_ = writePrivate(path, b) //nolint:errcheck // a kept listing is a convenience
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
func writePrivate(path string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	name := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		return errors.Join(err, tmp.Close(), os.Remove(name))
	}
	if err := syncPrivateFile(tmp); err != nil {
		return errors.Join(err, tmp.Close(), os.Remove(name))
	}
	if err := tmp.Close(); err != nil {
		return errors.Join(err, os.Remove(name))
	}
	if err := os.Rename(name, path); err != nil {
		return errors.Join(err, os.Remove(name))
	}
	return syncPrivateDir(filepath.Dir(path))
}
