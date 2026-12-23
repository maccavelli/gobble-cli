package acpserver

import (
	"context"
	"sync"
	"testing"

	acp "github.com/maccavelli/acp-go-sdk2"

	"github.com/maccavelli/gobble-cli/session"
)

// sealStore is a store whose logs count the appends that reach them after
// their Close (0089-MADR E9, PR1).
type sealStore struct {
	session.Store
	mu   sync.Mutex
	logs map[session.ID]*sealLog
}

// sealLog is a log that counts the appends reaching it after its Close.
type sealLog struct {
	session.Log
	mu         sync.Mutex
	closed     bool
	afterClose int
}

func (s *sealStore) Create(ctx context.Context, h session.Header) (session.Log, error) {
	l, err := s.Store.Create(ctx, h)
	if err != nil {
		return nil, err
	}
	sl := &sealLog{Log: l}
	s.mu.Lock()
	s.logs[h.ID] = sl
	s.mu.Unlock()
	return sl, nil
}

func (s *sealStore) log(id session.ID) *sealLog {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.logs[id]
}

func (l *sealLog) Append(ctx context.Context, e session.Entry) error {
	l.mu.Lock()
	if l.closed {
		l.afterClose++
	}
	l.mu.Unlock()
	return l.Log.Append(ctx, e)
}

func (l *sealLog) Close() error {
	l.mu.Lock()
	l.closed = true
	l.mu.Unlock()
	return l.Log.Close()
}

// reached is the number of appends that reached the log after its Close.
func (l *sealLog) reached() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.afterClose
}

// TestSealedLog_0089: an append to a closed session's log is refused by the
// session's seal before it reaches the log, so a closed log is never
// reopened or written (0089-MADR E9, PR1).
func TestSealedLog_0089(t *testing.T) {
	t.Run("append_after_close_refused", func(t *testing.T) {
		st := &sealStore{Store: session.NewMemoryStore(), logs: map[session.ID]*sealLog{}}
		f := startMinions(t, "E9", Options{Store: st}, acp.ClientCapabilities{}, acp.NewSessionRequest{})
		if err := f.root.append(t.Context(), f.a.now(), session.Entry{Type: session.TypeSessionInfo, Name: new("before")}); err != nil {
			t.Fatalf("[E9] an append before the close: %v", err)
		}
		if _, err := f.c.Client.CloseSession(t.Context(), acp.CloseSessionRequest{SessionId: f.root.id}); err != nil {
			t.Fatalf("[E9] close the root: %v", err)
		}
		l := st.log(session.ID(f.root.id))
		if l == nil {
			t.Fatal("[E9] the root's log was not made by the store")
		}
		before := len(f.root.tree.Entries())
		err := f.root.append(context.WithoutCancel(t.Context()), f.a.now(), session.Entry{Type: session.TypeSessionInfo, Name: new("after")})
		if err == nil {
			t.Error("[E9] an append after the close succeeded, want it refused")
		}
		if n := l.reached(); n != 0 {
			t.Errorf("[E9] %d append(s) reached the closed log, want none: the seal refuses before the log", n)
		}
		if after := len(f.root.tree.Entries()); after != before {
			t.Errorf("[E9] the session's tree gained %d entr(ies) after its close, want none", after-before)
		}
	})
}
