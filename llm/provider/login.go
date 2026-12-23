package provider

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/maccavelli/go-llmprovider-sdk/llmprovider"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/auth"
)

// Login is a stored OAuth login: a subscription session's tokens, when its
// access token expires, and the SDK session's own fields (0005-PLAN F4-3b).
// Format a *Login: its String and LogValue never show a token.
type Login struct {
	Access, Refresh                       string
	Expires                               time.Time
	Issuer, ClientID, AccountID, TokenURL string
	FedRAMP                               bool
	// Resource, Scope, IDToken and HostID are a ChatGPT plan session's:
	// the resource its tokens are for, which marks it; its granted scopes;
	// its last ID token, a secret String never shows; and the host id its
	// client was registered with (0031-MADR D7, amended 2026-11-10).
	Resource, Scope, IDToken, HostID string
	// Kind and Consents are the SDK session's kind and recorded consents,
	// stored as the SDK gives them (0052-PLAN P2-1).
	Kind, Consents string
}

// String renders the login without its tokens.
func (l *Login) String() string {
	if l == nil {
		return "Login(nil)"
	}
	return fmt.Sprintf("Login{Issuer:%s ClientID:%s AccountID:%s TokenURL:%s FedRAMP:%t Expires:%s}",
		l.Issuer, l.ClientID, l.AccountID, l.TokenURL, l.FedRAMP, l.Expires.Format(time.RFC3339))
}

// LogValue renders the login for slog, without its tokens.
func (l *Login) LogValue() slog.Value { return slog.StringValue(l.String()) }

// LoginStore keeps OAuth logins, one per provider: Load gives nil and no
// error for a provider with none. LockRefresh serialises one provider's
// refreshes across processes, and must not be the lock Save takes: a
// refresh saves while it holds it (0005-PLAN F4-3b decision 4).
type LoginStore interface {
	Load(ctx context.Context, id string) (*Login, error)
	Save(ctx context.Context, id string, l *Login) error
	Delete(ctx context.Context, id string) error
	LockRefresh(ctx context.Context, id string) (unlock func(), err error)
}

// LoginOptions configure a logout: HTTPClient replaces the SDK's client,
// for tests.
type LoginOptions struct {
	HTTPClient *http.Client
	// ClientName and ClientVersion name the application to the identity
	// provider, as Options' do: the revocation, and the discovery before it,
	// lead their User-Agent with them. Empty names the SDK (0051-MADR D9,
	// N7).
	ClientName, ClientVersion string
}

// DeviceCode is what a device login shows: where to go, the code to enter
// there, and when the code expires.
type DeviceCode struct {
	URL, Code string
	Expires   time.Time
}

// PiLogin is Pi's stored login for provider id as gobble's. Pi keeps no
// issuer or client id, so Grok's takes the SDK's, which are the ones Pi
// signs in with; a refresh sends them (0005-PLAN F4-3c decision 7). Any
// other id is false: gobble imports no other login.
func PiLogin(id, access, refresh string, expires time.Time) (*Login, bool) {
	if !ImportsPiLogin(id) {
		return nil, false
	}
	return &Login{
		Access: access, Refresh: refresh, Expires: expires,
		Issuer: auth.DefaultGrokOAuthIssuer, ClientID: auth.DefaultGrokOAuthClientID,
	}, true
}

// LoginRejected is what gobble says when provider id refuses its stored
// login, or the login cannot be refreshed: nothing of the provider's text
// (0005-PLAN F4-3b decision 8).
func LoginRejected(id string) string {
	return id + " rejected the OAuth login in auth.json; sign in again with gobble auth login " + id
}

// Logout revokes provider id's stored login when gobble accepts its kind
// and the method that signed it in, as the stored session's kind names it,
// is revocable (never another application's session), then
// deletes any login from store, whether or not revocation succeeded: the SDK leaves the stored copy to its
// caller (0005-PLAN F4-3b decision 7). revoke is revocation's error; err is
// the store's. The session it revokes is given o's ClientName and
// ClientVersion as its identity before the revocation, so the revocation and
// the discovery before it name the application (0051-MADR D9, N7).
func Logout(ctx context.Context, id string, o LoginOptions, store LoginStore) (revoke, err error) {
	l, err := store.Load(ctx, id)
	if err != nil {
		return nil, err
	}
	if m, ok := storedMethod(id, l); ok && m.Revocable {
		s := l.session(id, nil, o.HTTPClient, nil)
		s.UseIdentity(auth.Identity{Name: o.ClientName, Version: o.ClientVersion})
		if rerr := auth.RevokeOAuthSession(ctx, s); rerr != nil {
			revoke = mapError(rerr)
		}
	}
	return revoke, store.Delete(ctx, id)
}

// session is l as the SDK's session for provider id, saving each rotation
// to store when it is not nil. Kind becomes the SDK's auth.SessionKind and
// Consents, which the SDK keeps as a string, is copied (0052-PLAN P2-2).
func (l *Login) session(id string, store LoginStore, client *http.Client, logger *slog.Logger) *auth.OAuthSession {
	s := &auth.OAuthSession{
		Provider: llmprovider.ProviderID(id), Access: l.Access, Refresh: l.Refresh, Expiry: l.Expires,
		Issuer: l.Issuer, ClientID: l.ClientID, AccountID: l.AccountID, FedRAMP: l.FedRAMP, TokenURL: l.TokenURL,
		Resource: l.Resource, Scope: l.Scope, IDToken: l.IDToken, HostID: l.HostID,
		Kind: auth.SessionKind(l.Kind), Consents: l.Consents,
		HTTPClient: client, Logger: logger,
	}
	if store != nil {
		s.Store = sdkStore{store}
	}
	return s
}

// loginOf is the SDK session s as a Login, with its Kind and Consents, so a
// refresh's save keeps both (0052-PLAN P2-2).
func loginOf(s *auth.OAuthSession) *Login {
	return &Login{
		Access: s.Access, Refresh: s.Refresh, Expires: s.Expiry,
		Issuer: s.Issuer, ClientID: s.ClientID, AccountID: s.AccountID, TokenURL: s.TokenURL, FedRAMP: s.FedRAMP,
		Resource: s.Resource, Scope: s.Scope, IDToken: s.IDToken, HostID: s.HostID,
		Kind: string(s.Kind), Consents: s.Consents,
	}
}

// sdkStore is a LoginStore as the SDK's TokenStore and RefreshLocker
// (0005-PLAN F4-3b decision 4).
type sdkStore struct{ s LoginStore }

func (a sdkStore) Load(ctx context.Context, p llmprovider.ProviderID) (*auth.OAuthSession, error) {
	l, err := a.s.Load(ctx, string(p))
	if err != nil || l == nil {
		return nil, err
	}
	return l.session(string(p), a.s, nil, nil), nil
}

func (a sdkStore) Save(ctx context.Context, p llmprovider.ProviderID, s *auth.OAuthSession) error {
	return a.s.Save(ctx, string(p), loginOf(s))
}

func (a sdkStore) Delete(ctx context.Context, p llmprovider.ProviderID) error {
	return a.s.Delete(ctx, string(p))
}

func (a sdkStore) LockRefresh(ctx context.Context, p llmprovider.ProviderID) (func(), error) {
	return a.s.LockRefresh(ctx, string(p))
}

// ClientRecord is the OAuth client a provider issued this installation, and
// the host id it was registered with: gobble's own type, which the SDK's
// auth.ClientRecord is read from and written to (0052-MADR D5).
type ClientRecord struct{ ClientID, HostID string }

// ClientStore is what a LoginStore also implements when it keeps the issued
// clients apart from the sessions, so that a sign-out leaves them
// (0052-MADR D5; internal/auth's ClientLogins). The methods are named so
// that one type can be both a LoginStore and a ClientStore.
type ClientStore interface {
	// LoadClient is provider id's record; the zero record when there is
	// none.
	LoadClient(ctx context.Context, id string) (ClientRecord, error)
	// SaveClient keeps provider id's record; the zero record removes it.
	SaveClient(ctx context.Context, id string, r ClientRecord) error
}

// sdkClientStore is an sdkStore whose LoginStore is also a ClientStore, so
// it is the SDK's auth.ClientStore too: the wizard and signin.Start take the
// client store from the token store only by that assertion (go-llmprovider-sdk
// 0075-MADR D7).
type sdkClientStore struct {
	sdkStore
	c ClientStore
}

func (a sdkClientStore) LoadClient(ctx context.Context, p llmprovider.ProviderID) (auth.ClientRecord, error) {
	r, err := a.c.LoadClient(ctx, string(p))
	return auth.ClientRecord{ClientID: r.ClientID, HostID: r.HostID}, err
}

func (a sdkClientStore) SaveClient(ctx context.Context, p llmprovider.ProviderID, r auth.ClientRecord) error {
	return a.c.SaveClient(ctx, string(p), ClientRecord{ClientID: r.ClientID, HostID: r.HostID})
}

// tokenStore is store as the SDK's token store: an auth.ClientStore as well
// exactly when store is a ClientStore (0051-PLAN P6 step 1a).
func tokenStore(store LoginStore) auth.TokenStore {
	if c, ok := store.(ClientStore); ok {
		return sdkClientStore{sdkStore{store}, c}
	}
	return sdkStore{store}
}

var (
	_ auth.TokenStore    = sdkStore{}
	_ auth.RefreshLocker = sdkStore{}
	_ auth.ClientStore   = sdkClientStore{}
	_ auth.RefreshLocker = sdkClientStore{}
	_ LoginStore         = ownStore{}
	_ ClientStore        = ownClientStore{}
)

// ownStore is a sign-in's store: each error of the caller's LoginStore is an
// *ownError, so the sign-in returns it as it is, with the path, the cause
// and the fix gobble's store gave it, not as a *SignInError that hides them
// (0092-MADR D4, X4, X10).
type ownStore struct{ s LoginStore }

func (o ownStore) Load(ctx context.Context, id string) (*Login, error) {
	l, err := o.s.Load(ctx, id)
	return l, own(err)
}

func (o ownStore) Save(ctx context.Context, id string, l *Login) error {
	return own(o.s.Save(ctx, id, l))
}

func (o ownStore) Delete(ctx context.Context, id string) error { return own(o.s.Delete(ctx, id)) }

func (o ownStore) LockRefresh(ctx context.Context, id string) (func(), error) {
	unlock, err := o.s.LockRefresh(ctx, id)
	return unlock, own(err)
}

// ownClientStore is an ownStore whose LoginStore is also a ClientStore, its
// errors the caller's own too.
type ownClientStore struct {
	ownStore
	c ClientStore
}

func (o ownClientStore) LoadClient(ctx context.Context, id string) (ClientRecord, error) {
	r, err := o.c.LoadClient(ctx, id)
	return r, own(err)
}

func (o ownClientStore) SaveClient(ctx context.Context, id string, r ClientRecord) error {
	return own(o.c.SaveClient(ctx, id, r))
}

// ownStoreOf is store as a sign-in's store, a ClientStore exactly when store
// is one (0092-MADR D4).
func ownStoreOf(store LoginStore) LoginStore {
	if c, ok := store.(ClientStore); ok {
		return ownClientStore{ownStore{store}, c}
	}
	return ownStore{store}
}

// own is err as the caller's own error; nil for nil.
func own(err error) error {
	if err == nil {
		return nil
	}
	return &ownError{err}
}
