package provider

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/maccavelli/go-llmprovider-sdk/llmprovider"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/auth"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/catalog"
	"github.com/maccavelli/go-llmprovider-sdk/wizard"
)

// errStore is gobble's store's own error, as the store would give it: D1's
// text, which names the file and the fix.
var errStore = errors.New("cannot read /home/alice/.config/gobble/auth.json: access denied; run \"gobble doctor permissions --fix\"")

// X4 (0092-MADR D4): an error of gobble's LoginStore or ClientStore that the
// SDK's wizard meets, wrapped with %w as the wizard wraps it, is returned by
// SignIn as it is, not as a *SignInError, whose text would be "sign-in
// failed (other)": its path and fix reach the user. Each of the store's
// methods the wizard may call is one case.
func TestSignInReturnsStoreErrorUnwrapped(t *testing.T) {
	for _, c := range []struct {
		name string
		call func(context.Context, wizard.Options) error
	}{
		{"load", func(ctx context.Context, o wizard.Options) error {
			_, err := o.TokenStore.Load(ctx, llmprovider.ProviderID("openai"))
			return err
		}},
		{"save", func(ctx context.Context, o wizard.Options) error {
			return o.TokenStore.Save(ctx, llmprovider.ProviderID("openai"), &auth.OAuthSession{})
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			oldResolve := resolveCredential
			t.Cleanup(func() { resolveCredential = oldResolve })
			resolveCredential = func(ctx context.Context, _ wizard.Prompter, o wizard.Options, _ llmprovider.ProviderID) (wizard.Result, catalog.Catalog, error) {
				if err := c.call(ctx, o); err != nil {
					return wizard.Result{}, catalog.Catalog{}, fmt.Errorf("wizard: load the saved OpenAI session: %w", err)
				}
				return wizard.Result{}, catalog.Catalog{}, errors.New("FAIL setup: the store gave no error")
			}
			_, err := SignIn(t.Context(), "openai", &script{t: t}, SignInOptions{}, failingStore{})
			if _, ok := errors.AsType[*SignInError](err); ok {
				t.Fatalf("FAIL %s: SignIn returned a *SignInError (%v), want the store's error as it is", c.name, err)
			}
			if !errors.Is(err, errStore) || err.Error() != errStore.Error() {
				t.Fatalf("FAIL %s: SignIn = %v, want the store's own error %q", c.name, err, errStore)
			}
		})
	}
}

// failingStore is a LoginStore and a ClientStore whose every call fails with
// errStore.
type failingStore struct{}

func (failingStore) Load(context.Context, string) (*Login, error) { return nil, errStore }
func (failingStore) Save(context.Context, string, *Login) error   { return errStore }
func (failingStore) Delete(context.Context, string) error         { return errStore }
func (failingStore) LockRefresh(context.Context, string) (func(), error) {
	return nil, errStore
}
func (failingStore) LoadClient(context.Context, string) (ClientRecord, error) {
	return ClientRecord{}, errStore
}
func (failingStore) SaveClient(context.Context, string, ClientRecord) error { return errStore }

// faultAt is a ClientStore that works, but for the one call that fails with
// errStore.
type faultAt struct {
	memClients
	loadClient, save bool
}

func (f *faultAt) LoadClient(ctx context.Context, id string) (ClientRecord, error) {
	if f.loadClient {
		return ClientRecord{}, errStore
	}
	return f.memClients.LoadClient(ctx, id)
}

func (f *faultAt) Save(ctx context.Context, id string, l *Login) error {
	if f.save {
		return errStore
	}
	return f.memClients.Save(ctx, id, l)
}

// X10w and X10s (0092-MADR D4, X10): a fault of gobble's store that ends the
// sign-in's wait, in the run (the client load) or in gobble's save after the
// listing, reaches the caller as the store's own error, its path and fix
// intact, not as a *SignInError whose text is "sign-in failed (other)". The
// real engine against a plan issuer; each case fails with its site reverted.
func TestSignInRunReturnsStoreFaults(t *testing.T) {
	for _, c := range []struct {
		name  string
		store *faultAt
	}{
		{"wait", &faultAt{loadClient: true}},
		{"save", &faultAt{save: true}},
	} {
		t.Run(c.name, func(t *testing.T) {
			ti, o := planIssuer(t)
			o.Remote, o.HostID = true, "urn:uuid:11111111-2222-4333-8444-555555555555"
			run := startPlan(t, o, c.store)
			drive(t, ti, run, true, "oaiapp_issued1")
			_, err := run.Wait(t.Context())
			if err == nil {
				t.Fatalf("FAIL %s: the sign-in succeeded over a store that fails", c.name)
			}
			if _, ok := errors.AsType[*SignInError](err); ok {
				t.Fatalf("FAIL %s: Wait returned a *SignInError (%v), want the store's error as it is", c.name, err)
			}
			if err.Error() != errStore.Error() {
				t.Fatalf("FAIL %s: Wait = %v, want the store's own error %q", c.name, err, errStore)
			}
		})
	}
}
