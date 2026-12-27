package auth

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"testing/synctest"
	"time"

	"github.com/maccavelli/gobble-cli/internal/testwait"
	"github.com/maccavelli/gobble-cli/llm/provider"
)

// A login saved through Logins loads back as it was, and a provider with no
// oauth entry has none (0005-PLAN F4-3b decision 3).
func TestLoginsLoadSave(t *testing.T) {
	l := Logins{Path: filepath.Join(t.TempDir(), "auth.json")}
	in := &provider.Login{Access: "a", Refresh: "r", Expires: time.UnixMilli(1781000000000), Issuer: "https://auth.x.ai",
		ClientID: "cid", AccountID: "acct", TokenURL: "https://auth.x.ai/oauth2/token", FedRAMP: true,
		Kind: "chatgpt_plan", Consents: "background_use"}
	if err := l.Save(t.Context(), "grok", in); err != nil {
		t.Fatal(err)
	}
	got, err := l.Load(t.Context(), "grok")
	if err != nil || got == nil || *got != *in {
		t.Fatalf("Load: %v, %v; want %v", got, err, in)
	}
	if err := SetKey(t.Context(), l.Path, "openai", "k", ""); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"openai", "kilo"} {
		if got, err := l.Load(t.Context(), id); got != nil || err != nil {
			t.Errorf("Load(%s): %v, %v; want none", id, got, err)
		}
	}
	if err := l.Delete(t.Context(), "grok"); err != nil {
		t.Fatal(err)
	}
	if got, err := l.Load(t.Context(), "grok"); got != nil || err != nil {
		t.Errorf("after Delete: %v, %v", got, err)
	}
}

// A refresh's lock is its own: a Save while it is held, as the SDK's refresh
// makes, does not wait for it; a second refresh does (0005-PLAN F4-3b
// decision 4).
func TestRefreshLockSeparate(t *testing.T) {
	l := Logins{Path: filepath.Join(t.TempDir(), "auth.json")}
	unlock, err := l.LockRefresh(t.Context(), "grok")
	if err != nil {
		t.Fatal(err)
	}
	defer unlock()
	// No bound of its own: the hang guard ends the context at the test's own
	// deadline, naming the wait, if a Save waited behind the refresh lock
	// (0095-MADR T9, R5).
	ctx, cancel := testwait.Context(t, "Save and the other provider's lock while the refresh lock is held")
	defer cancel()
	if err := l.Save(ctx, "grok", &provider.Login{Access: "a", Refresh: "r"}); err != nil {
		t.Fatalf("Save while the refresh lock is held: %v", err)
	}
	short, stop := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer stop()
	if second, err := l.LockRefresh(short, "grok"); err == nil {
		second()
		t.Error("a second refresh lock was taken while the first was held")
	}
	if other, err := l.LockRefresh(ctx, "kilo"); err != nil {
		t.Errorf("another provider's refresh lock: %v", err)
	} else {
		other()
	}
}

// A refresh waits for another's lock past the longest the SDK holds it:
// three attempts of 15 s, with 200 ms and 400 ms between them
// (go-llmprovider-sdk's 0068-MADR D3), so a waiter does not give up on a
// refresh that is still running.
func TestRefreshWaitOutlastsAHold(t *testing.T) {
	const longestHold = 3*15*time.Second + 200*time.Millisecond + 400*time.Millisecond
	if refreshPolicy.Deadline <= longestHold {
		t.Errorf("refreshPolicy.Deadline = %v, want more than a refresh's longest hold, %v", refreshPolicy.Deadline, longestHold)
	}
}

// The SDK tries the refresh lock once with a context already done before it
// saves a new sign-in (go-llmprovider-sdk v1.32.0, 0082-MADR): a lock nobody
// holds is given at once (0068-MADR V2; a guard, plant P9).
func TestLogins_LockRefreshFreeWithDoneContext(t *testing.T) {
	l := Logins{Path: filepath.Join(t.TempDir(), "auth.json")}
	done, cancel := context.WithCancel(t.Context())
	cancel()
	unlock, err := l.LockRefresh(done, "grok")
	if err != nil || unlock == nil {
		t.Fatalf("a free lock with a done context: %v; want it taken", err)
	}
	unlock()
}

// A lock another process holds, tried with a context already done, fails at
// once with an error that wraps the context's, which is how the SDK tells a
// held lock (auth.RefreshLocker; 0068-MADR V3; a guard, plant P10).
//
// "At once" is no virtual time at all (0095-MADR R3, R25, T1): the call runs in
// a synctest bubble, where the retry timer is virtual and flock does not
// block, so the bubble settles. A lock that waited its policy out instead of
// seeing the done context would take 60 s of virtual time and return no
// context error; it runs behind the hang guard, made before the bubble, so a
// call that never returned is named.
func TestLogins_LockRefreshHeldWithDoneContext(t *testing.T) {
	l := Logins{Path: filepath.Join(t.TempDir(), "auth.json")}
	g := testwait.New(t)
	synctest.Test(t, func(t *testing.T) {
		unlock, err := l.LockRefresh(t.Context(), "grok")
		if err != nil {
			t.Fatal(err)
		}
		defer unlock()
		done, cancel := context.WithCancel(t.Context())
		cancel()
		start := time.Now()
		type result struct {
			unlock func()
			err    error
		}
		got := make(chan result, 1)
		go func() {
			second, err := l.LockRefresh(done, "grok")
			got <- result{second, err}
		}()
		r := g.For(t, "the second LockRefresh to return", got)
		if r.err == nil {
			r.unlock()
			t.Fatal("a held lock was taken")
		}
		if took := time.Since(start); !errors.Is(r.err, context.Canceled) || took != 0 {
			t.Errorf("a held lock with a done context: %v after %s of virtual time; want an error wrapping context.Canceled, with no wait", r.err, took)
		}
	})
}
