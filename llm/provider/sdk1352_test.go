package provider

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/auth"

	"github.com/maccavelli/gobble-cli/llm"
)

// The boundary tests of 0085-MADR (go-llmprovider-sdk v1.35.2): what the
// SDK's 0100-MADR fixes, held at gobble's seam, through New and listWith. The
// streams are built here in the shape of the SDK's fixtures (nestedPair), not
// copied from them, and the plan listing is synthetic, as the SDK's is: no
// document covers its slugs.

// planLimitMessage and planLimitStream are the stream go-llmprovider-sdk#14
// captured from a plan session whose Subscription Sharing limit was spent:
// an error event with the error nested, then response.failed with the same
// object (the SDK's NE1 fixture, testdata/nested-error-0100).
const planLimitMessage = "The ChatGPT user has reached their Subscription Sharing usage limit. " +
	"Ask the user to try again after their usage limit resets or use an API key instead."

var planLimitStream = nestedPair("subscription_sharing_usage_limit_exceeded", planLimitMessage)

// nestedPair is the issue's stream for one error object: an error event
// nesting it, then response.failed holding the same.
func nestedPair(code, message string) string {
	object := fmt.Sprintf(`{"message":%q,"type":"invalid_request_error","param":null,"code":%q}`, message, code)
	return sse("error", `{"type":"error","sequence_number":3,"error":`+object+`}`) +
		sse("response.failed", `{"type":"response.failed","sequence_number":4,"response":{"error":`+object+`}}`)
}

// nestedOutcome is the end of one call through New for openai with a key,
// retries on at millisecond delays: its error, and the retry notices and
// requests that came before it.
type nestedOutcome struct {
	err     error
	notices []llm.ProviderRetry
	wire    *cannedWire
}

func nestedCall(t *testing.T, stream string) nestedOutcome {
	t.Helper()
	w := &cannedWire{status: http.StatusOK, stream: stream}
	p, err := New("openai", Options{APIKey: "k", Model: "gpt-6-luna", HTTPClient: &http.Client{Transport: w},
		Retry: &llm.Retry{MaxRetries: 3, BaseDelay: time.Millisecond, MaxDelay: time.Millisecond}})
	if err != nil {
		t.Fatal(err)
	}
	req := wireRequest()
	req.Model = "gpt-6-luna"
	assumedLimit(req)
	out := nestedOutcome{wire: w}
	for ev, err := range p.Stream(t.Context(), req) {
		if err != nil {
			out.err = err
			break
		}
		if pr, ok := ev.(llm.ProviderRetry); ok {
			out.notices = append(out.notices, pr)
		}
	}
	return out
}

// requests is the count of requests the call made.
func (o nestedOutcome) requests() int {
	paths, _ := o.wire.requests()
	return len(paths)
}

// 0085-MADR S4, S5: the issue's stream is a terminal quota with OpenAI's
// code and message, and a plan limit, not an outage (v1.35.2, SDK NE1).
func TestNestedStreamErrorIsQuota_0085(t *testing.T) {
	o := nestedCall(t, planLimitStream)
	ae, ok := errors.AsType[*llm.APIError](o.err)
	if !ok {
		t.Fatalf("err %v, want an *llm.APIError", o.err)
	}
	if !errors.Is(o.err, llm.ErrQuota) || errors.Is(o.err, llm.ErrUnavailable) || ErrorKind(o.err) != "quota" {
		t.Errorf("err %v kind %q, want llm.ErrQuota, kind quota, not llm.ErrUnavailable", o.err, ErrorKind(o.err))
	}
	if ae.Code != "subscription_sharing_usage_limit_exceeded" || ae.Message != planLimitMessage ||
		ae.Retryable == nil || *ae.Retryable {
		t.Errorf("code %q message %q retryable %v, want the nested code and message, not retryable", ae.Code, ae.Message, ae.Retryable)
	}
	if ae.Limit != llm.LimitPlan {
		t.Errorf("limit %q, want %q", ae.Limit, llm.LimitPlan)
	}
}

// 0085-MADR S6: the same stream with retries on is one request and no
// notice; the retry is the SDK's, deciding by the error's Retryable.
func TestNestedStreamQuotaNotRetried_0085(t *testing.T) {
	o := nestedCall(t, planLimitStream)
	if o.requests() != 1 || len(o.notices) != 0 {
		kinds := make([]string, len(o.notices))
		for i, n := range o.notices {
			kinds[i] = n.Kind
		}
		t.Fatalf("%d requests and notices of kind %q, want one request and no notice", o.requests(), kinds)
	}
}

// 0085-MADR S40: a nested context overflow takes the overflow path, not a
// retry (SDK D1, NE9).
func TestNestedContextOverflowIsOverflow_0085(t *testing.T) {
	o := nestedCall(t, nestedPair("context_length_exceeded", "Your input exceeds the context window of this model."))
	if !errors.Is(o.err, llm.ErrContextOverflow) || ErrorKind(o.err) != "context_overflow" || o.requests() != 1 {
		t.Fatalf("err %v kind %q after %d requests, want llm.ErrContextOverflow, kind context_overflow, one request",
			o.err, ErrorKind(o.err), o.requests())
	}
}

// 0085-MADR S41: a nested insufficient_quota on a key is a credits quota,
// not retried.
func TestNestedInsufficientQuotaIsCredits_0085(t *testing.T) {
	o := nestedCall(t, nestedPair("insufficient_quota", "You exceeded your current quota."))
	ae, ok := errors.AsType[*llm.APIError](o.err)
	if !errors.Is(o.err, llm.ErrQuota) || !ok || ae.Limit != llm.LimitCredits || o.requests() != 1 {
		t.Fatalf("err %v (%+v) after %d requests, want llm.ErrQuota with limit %q after one request",
			o.err, ae, o.requests(), llm.LimitCredits)
	}
}

// planSlugs are the visible slugs of the synthetic plan listing, in its
// order (the SDK's testdata/session-listing-0100/plan-models.json): issue #14
// gives only the count, 12 entries with 10 visible, and the first slug.
var planSlugs = []string{"gpt-6.2-sol", "gpt-6.2-sol-mini", "gpt-6.1-sol", "gpt-6.2-luna", "codex-sol-mini",
	"gpt-6.1-luna", "gpt-6.2-nova", "gpt-6.1-nova", "gpt-6-astra", "gpt-5.6-sol"}

// planListing is that listing: twelve entries, two hidden, each with a
// display name and a window.
func planListing() string {
	var b strings.Builder
	b.WriteString(`{"models":[`)
	entries := slices.Clone(planSlugs)
	entries = slices.Insert(entries, 6, "gpt-6-sol")
	entries = slices.Insert(entries, 10, "gpt-6-legacy")
	for i, slug := range entries {
		if i > 0 {
			b.WriteString(",")
		}
		visibility := "list"
		if slug == "gpt-6-sol" || slug == "gpt-6-legacy" {
			visibility = "hide"
		}
		fmt.Fprintf(&b, `{"slug":%q,"visibility":%q,"display_name":"Plan %s","context_window":272000}`, slug, visibility, slug)
	}
	b.WriteString(`]}`)
	return b.String()
}

// planLogin is a ChatGPT plan session's login with an access token and an
// account id each run's own, valid through the test, with no refresh token:
// the SDK keys a session's listing by both, so no run reads another's.
func planLogin(t *testing.T) *Login {
	t.Helper()
	run := metadataRuns.Add(1)
	return &Login{Access: fmt.Sprintf("plan-%d-%d", os.Getpid(), run), AccountID: fmt.Sprintf("acct-%d-%d", os.Getpid(), run),
		Expires: time.Now().Add(time.Hour), Issuer: auth.DefaultOpenAIIssuer, Resource: "https://api.openai.com/v1",
		Kind: string(auth.SessionChatGPTPlan)}
}

// 0085-MADR S8: a plan session lists its own models, live, in the listing's
// order, from one request with the session's bearer token.
func TestPlanSessionListsLive_0085(t *testing.T) {
	login := planLogin(t)
	c, o := cannedClient(map[string]route{openaiModels: {status: http.StatusOK, body: planListing()}})
	o.ModelData = modelData(t, "{}")
	l, err := listWith(t.Context(), "openai", login.session("openai", nil, nil, nil), o)
	if err != nil {
		t.Fatal(err)
	}
	if !l.Live || l.Source != "live" || l.Err != nil {
		t.Fatalf("listing live %t source %q err %v, want live, source live, no error", l.Live, l.Source, l.Err)
	}
	if !slices.Equal(l.Usable, planSlugs) || len(l.Models) == 0 || l.Models[0] != "gpt-6.2-sol" {
		t.Errorf("usable %q models %q, want the 10 visible slugs in order, led by gpt-6.2-sol", l.Usable, l.Models)
	}
	for _, hidden := range []string{"gpt-6-sol", "gpt-6-legacy"} {
		if slices.Contains(l.Models, hidden) || slices.Contains(l.Usable, hidden) {
			t.Errorf("hidden slug %s is offered", hidden)
		}
	}
	seen, auths := c.requests()
	if len(seen) != 1 || auths[0] != "Bearer "+login.Access {
		t.Errorf("requests %q with %q, want one with the session's bearer token", seen, auths)
	}
}

// 0085-MADR S9: gobble looks a model up with the session, never its token as
// a key, so the listing's display name reaches the model's name (the SDK's
// hand-off, FS1, FS5).
func TestPlanSessionLookupUsesSession_0085(t *testing.T) {
	login := planLogin(t)
	_, o := cannedClient(map[string]route{openaiModels: {status: http.StatusOK, body: planListing()}})
	o.ModelData = modelData(t, "{}")
	o.Logins = &memLogins{logins: map[string]*Login{"openai": login}}
	if _, err := listWith(t.Context(), "openai", login.session("openai", nil, nil, nil), o); err != nil {
		t.Fatal(err)
	}
	m := ModelInfoWith(o, "openai", "gpt-6.2-sol", nil)
	if m.Name != "Plan gpt-6.2-sol" {
		t.Fatalf("name %q, want the listing's display name", m.Name)
	}
}
