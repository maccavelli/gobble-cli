package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"os"
	"path/filepath"
	"strings"

	xterm "golang.org/x/term"

	"github.com/maccavelli/gobble-cli/acpserver"
	"github.com/maccavelli/gobble-cli/internal/auth"
	"github.com/maccavelli/gobble-cli/internal/fsaccess"
	"github.com/maccavelli/gobble-cli/llm/provider"
)

// planConsent is provider id's background-use consent, read from auth.json
// now: acpserver asks it at each title and each automatic compaction, so a
// withdrawal applies from the next request (0052-MADR D2).
func (e *runEnv) planConsent(id string) (acpserver.ConsentState, error) {
	st, err := provider.PlanConsent(id, auth.Logins{Path: authPath()})
	return acpserver.ConsentState{Consent: st.Consent, Plan: st.Plan, Granted: st.Granted}, err
}

// authPath is <config>/auth.json, or "" when the config directory cannot be
// resolved (0003-MADR; 0005-PLAN F4-3a).
func authPath() string {
	dirs, _, err := systemDirs()
	if err != nil {
		return ""
	}
	return filepath.Join(dirs.Config, "auth.json")
}

// credentials is the run's credential resolver, built when first needed:
// --api-key's key (set by setRuntimeKey), auth.json, models.json's keys and
// the providers' variables, in Pi's order. A file that cannot be read is
// not used, with one warning (0005-PLAN F4-3a).
func (e *runEnv) credentials() *auth.Resolver {
	e.credsBuild.Lock()
	defer e.credsBuild.Unlock()
	if e.creds == nil {
		e.creds = e.newResolver(map[string]string{})
	}
	return e.creds
}

// newResolver is a resolver over the files as they are now, with runtime
// as --api-key's keys.
func (e *runEnv) newResolver(runtime map[string]string) *auth.Resolver {
	mj := e.modelsJSON()
	r := &auth.Resolver{
		Runtime:       runtime,
		ModelsJSONKey: mj.APIKey,
		Var:           provider.CredentialVar,
		LookupEnv:     os.LookupEnv,
		Run:           func(command string) (string, error) { return e.runCommand(e.ctx, command) },
		Accepts:       auth.AcceptsLogin,
	}
	e.authErr = nil
	if path := authPath(); path != "" {
		f, err := auth.Load(path)
		if err != nil {
			// D1's text: the path, the cause and the fix (0092-MADR K1b). The
			// line session shows it as its one error block at start, so there
			// it goes to the log file alone (0092-MADR K1b-fr-r).
			logger := e.log()
			if e.inLine && e.logs != nil {
				logger = e.logs.fileOnly()
			}
			logger.Warn("auth.json", slog.String("message", err.Error()+"; the file is not used"))
			e.authErr = err
		} else {
			r.File = f
		}
	}
	return r
}

// authJSONError is why the run's resolver has no auth.json although the
// file exists: it could not be read or parsed (0045-MADR D5).
func (e *runEnv) authJSONError() error {
	e.credentials()
	e.credsBuild.Lock()
	defer e.credsBuild.Unlock()
	return e.authErr
}

// refreshCredentials reads the credentials again after a sign-in or a
// sign-out changed provider id's: the resolver, with --api-key's keys kept;
// the keys resolved for lookups; id's listing, which lists again with the
// new credential; and where a run starts. id's generation advances, so a
// mark a refused turn set under the old credential no longer holds
// (0025-MADR D4, D6).
func (e *runEnv) refreshCredentials(id string) {
	e.credsBuild.Lock()
	runtime := map[string]string{}
	if e.creds != nil {
		maps.Copy(runtime, e.creds.Runtime)
	}
	e.creds = e.newResolver(runtime)
	e.credsBuild.Unlock()
	e.credsMu.Lock()
	e.knownKeys = nil
	delete(e.credWarned, id)
	if e.credGen == nil {
		e.credGen = map[string]uint64{}
	}
	e.credGen[id]++
	e.credsMu.Unlock()
	e.listingsMu.Lock()
	delete(e.listings, id)
	e.listingsMu.Unlock()
	e.sessions.Drop(id) // the next use loads the new login (0046-MADR D8)
	e.restart()
}

// credentialGeneration is provider id's credential generation, which a
// sign-in or a sign-out advances (0025-MADR D4).
func (e *runEnv) credentialGeneration(id string) uint64 {
	e.credsMu.Lock()
	defer e.credsMu.Unlock()
	return e.credGen[id]
}

// setRuntimeKey is --api-key's key for provider id, for this run alone.
func (e *runEnv) setRuntimeKey(id, key string) { e.credentials().Runtime[id] = key }

// credential is provider id's credential, resolved now. A resolution error
// is warned once per provider, and is no credential.
func (e *runEnv) credential(id string) (auth.Credential, bool) {
	c, ok, err := e.credentials().Credential(id)
	if err != nil {
		e.credsMu.Lock()
		defer e.credsMu.Unlock()
		if !e.credWarned[id] {
			if e.credWarned == nil {
				e.credWarned = map[string]bool{}
			}
			e.credWarned[id] = true
			e.log().Warn("credentials", slog.String("message", err.Error()))
		}
		return auth.Credential{}, false
	}
	return c, ok
}

// knownKey is provider id's key for what only informs, such as a model's
// facts and the model listing: resolved once per provider, so a command is
// not run for every lookup.
func (e *runEnv) knownKey(id string) string { return e.known(id).Key }

// knownWorkspace is provider id's stored workspace, resolved as knownKey
// resolves its key (0035-MADR D5).
func (e *runEnv) knownWorkspace(id string) string { return e.known(id).Workspace }

// known is provider id's credential, resolved once per provider.
func (e *runEnv) known(id string) auth.Credential {
	e.credsMu.Lock()
	if c, ok := e.knownKeys[id]; ok {
		e.credsMu.Unlock()
		return c
	}
	e.credsMu.Unlock()
	c, _ := e.credential(id)
	e.credsMu.Lock()
	defer e.credsMu.Unlock()
	if e.knownKeys == nil {
		e.knownKeys = map[string]auth.Credential{}
	}
	e.knownKeys[id] = c
	return c
}

// knownLogin reports whether provider id's credential is a stored OAuth
// login, which the provider loads from logins itself: no command runs to
// find one (0005-PLAN F4-3b).
func (e *runEnv) knownLogin(id string) bool {
	c, ok, err := e.credentials().Credential(id)
	return err == nil && ok && c.Login
}

// logins is auth.json's OAuth logins, or nil when the config directory
// cannot be resolved (0005-PLAN F4-3b). A save that fails on a file fault,
// a token refresh's included, is warned once per path per run with D1's
// text; the SDK keeps the session and goes on (0092-MADR K1c, X6).
func (e *runEnv) logins() provider.LoginStore {
	if path := authPath(); path != "" {
		return reportingLogins{Path: path, report: e.reportFileFault}
	}
	return nil
}

// reportingLogins is auth.json's logins whose failed saves are reported.
type reportingLogins struct {
	auth.Logins
	report func(error)
}

func (r reportingLogins) Save(ctx context.Context, id string, l *provider.Login) error {
	err := r.Logins.Save(ctx, id, l)
	if _, ok := errors.AsType[*fsaccess.Error](err); ok {
		r.report(err)
	}
	return err
}

// reportFileFault warns err, a file fault D1 explained, once per path per
// run: on stderr, or under `gobble acp` in the log alone (0092-MADR X6, X11).
func (e *runEnv) reportFileFault(err error) {
	e.fileFaultsOnce.Do(func() {
		e.fileFaults = fsaccess.NewReporter(func(err error) { e.warnf("%v", err) })
	})
	e.fileFaults.Report(err)
}

// credentialKey is the provider's key for building it, resolved now, as
// provider.AmbientWith takes one; "" and true for a login.
func (e *runEnv) credentialKey(id string) (string, bool) {
	c, ok := e.credential(id)
	return c.Key, ok
}

// hasCredential reports whether provider id has a credential, without
// running a command (auth.Resolver.Has).
func (e *runEnv) hasCredential(id string) bool {
	_, ok := e.credentials().Has(id)
	return ok
}

// readAPIKey is --api-key -'s key for provider id: on a terminal it asks,
// without echo; otherwise it is stdin, all of it, trimmed (0005-PLAN F4-3a
// decision 7).
func (e *runEnv) readAPIKey(id string) (string, error) {
	if e.stdin == nil {
		return "", usageErrorf("--api-key -: there is no stdin to read the key from")
	}
	var key string
	if e.out.caps.In {
		if _, err := fmt.Fprintf(e.out.err, "API key for %s: ", id); err != nil {
			return "", fmt.Errorf("write stderr: %w", err)
		}
		b, err := xterm.ReadPassword(int(e.stdin.Fd())) //nolint:gosec // G115: a terminal's descriptor fits an int
		if _, werr := fmt.Fprintln(e.out.err); werr != nil {
			return "", fmt.Errorf("write stderr: %w", werr)
		}
		if err != nil {
			return "", failf("--api-key -: %v", err)
		}
		key = string(b)
	} else {
		b, err := io.ReadAll(io.LimitReader(e.stdin, 64<<10))
		if err != nil {
			return "", failf("--api-key -: %v", err)
		}
		key = string(b)
	}
	if key = strings.TrimSpace(key); key == "" {
		return "", usageErrorf("--api-key -: no key was given")
	}
	return key, nil
}

// authMessage is what the CLI says when the agent answers auth_required:
// that the run's provider rejected its key, naming where the key came from,
// and nothing of the provider's text, which may hold part of the key; that
// the key could not be resolved, naming the command or variable; or, with
// no key, noCredentialMessage (0005-PLAN F4-3a deviations 1 and 3). A
// login has its own sentence (0005-PLAN F4-3b decision 8).
func (e *runEnv) authMessage() string {
	sel, err := e.chooseWith(e.chosenProvider())
	if err != nil {
		return e.noCredentialMessage()
	}
	src, _ := e.credentials().Has(sel.ID)
	c, ok, err := e.credentials().Credential(sel.ID)
	switch {
	case ok && c.Login:
		return provider.LoginRejected(sel.ID)
	case err != nil:
		return fmt.Sprintf("%s's API key from %s could not be resolved: %v", sel.ID, src, err) + e.authJSONSuffix()
	case ok:
		return sel.ID + " rejected the API key from " + string(src) + e.authJSONSuffix()
	}
	return e.noCredentialMessage()
}
