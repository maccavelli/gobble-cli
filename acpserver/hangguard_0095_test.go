package acpserver

import (
	"context"
	"testing"
	"time"

	"github.com/maccavelli/gobble-cli/internal/testwait"
)

// guardProbe is a testing.TB through which outerGuard asks testwait.New for
// t's hang guard: New reports a call on a synctest bubble's clock through
// Fatalf, which guardProbe swallows, and returns nil.
type guardProbe struct{ testing.TB }

func (guardProbe) Helper() {}

func (guardProbe) Fatalf(string, ...any) {}

func (p guardProbe) Deadline() (time.Time, bool) {
	if d, ok := p.TB.(interface{ Deadline() (time.Time, bool) }); ok {
		return d.Deadline()
	}
	return time.Time{}, false
}

// outerGuard is t's hang guard, or nil when t runs inside a synctest bubble,
// where testwait.New cannot read its deadline (0095-MADR R41 (7)). A fixture
// that may be made inside a bubble, such as connectConcurrent's cleanup,
// waits with no limit of its own there, and synctest reports a bubble
// blocked for good, with every goroutine's stack.
func outerGuard(t testing.TB) *testwait.Guard {
	return testwait.New(guardProbe{TB: t})
}

// waitEvent is testwait.For for a helper that tests call both outside and
// inside synctest bubbles: through t's hang guard outside a bubble; inside
// one, where no guard can be made from t (0095-MADR R41 (7)), with no limit
// of its own, and synctest reports a bubble blocked for good, with every
// goroutine's stack.
func waitEvent[T any](t *testing.T, what string, ch <-chan T) T {
	t.Helper()
	if g := outerGuard(t); g != nil {
		return g.For(t, what, ch)
	}
	return <-ch
}

// waitContext is testwait.Context for such a helper: through t's hang guard
// outside a bubble; inside one, a context that only its cancel ends.
func waitContext(t *testing.T, what string) (context.Context, context.CancelFunc) {
	t.Helper()
	if g := outerGuard(t); g != nil {
		return g.Context(t, what)
	}
	return context.WithCancel(context.Background())
}

// waitCond is testwait.Until for such a helper: through t's hang guard
// outside a bubble; inside one, a check every testwait.PollInterval of the
// bubble's clock with no limit of its own.
func waitCond(t *testing.T, what string, cond func() bool) {
	t.Helper()
	if g := outerGuard(t); g != nil {
		g.Until(t, what, cond)
		return
	}
	for !cond() {
		time.Sleep(testwait.PollInterval)
	}
}
