package acpserver

import (
	"context"
	"iter"
	"testing"

	acp "github.com/maccavelli/acp-go-sdk2"

	"github.com/maccavelli/gobble-cli/llm"
	"github.com/maccavelli/gobble-cli/llm/llmtest"
	"github.com/maccavelli/gobble-cli/session"
)

// A title refused with a smaller cap stated, after it reported tokens, and
// sent again writes one usage entry per call: the first call's, kept across
// the resend, then the second's (0077-MADR U5).
func TestTitleUsageEachAttempt_0077(t *testing.T) {
	refused := observedTurn("s1", 100)
	refused.Events = []llm.Event{llm.Usage{InputTokens: 7, OutputTokens: 1}}
	small := llmtest.NewScript(refused, llmtest.Text("A title"))
	h := newTitleHarness(t, t.TempDir(), llmtest.NewScript(llmtest.Text("ok")), small)
	id := newSession(t, h.c, t.TempDir(), nil).SessionId
	if _, err := prompt(t, h.c, id, "Name this session"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool { return h.titleEnded(id) })
	es := h.usageEntries(id)
	if len(es) != 2 {
		t.Fatalf("%d usage entries; want the refused call's and the resent call's", len(es))
	}
	if es[0].Usage.Input != 7 || es[0].Usage.Output != 1 || es[1].Usage.Input != 10 || es[1].Usage.Output != int64(len("A title")) {
		t.Errorf("entries' usage %+v, %+v; want the first call's 7 and 1, then the second's 10 and 7", es[0].Usage, es[1].Usage)
	}
}

// usageThenWait is a title model that reports usage, then answers nothing
// until its context ends.
type usageThenWait struct {
	llm.Provider
	streaming chan struct{}
}

func (u usageThenWait) Stream(ctx context.Context, _ *llm.Request) iter.Seq2[llm.Event, error] {
	return func(yield func(llm.Event, error) bool) {
		if !yield(llm.Usage{InputTokens: 9, OutputTokens: 2}, nil) {
			return
		}
		close(u.streaming)
		<-ctx.Done()
		yield(nil, ctx.Err())
	}
}

// A session closed while its title streams, after the title reported
// tokens, still has the title's usage entry: closeTitle waits for the title,
// which writes it before the log closes (0077-MADR U6).
func TestTitleUsageOnClose_0077(t *testing.T) {
	small := usageThenWait{Provider: llmtest.NewScript(), streaming: make(chan struct{})}
	h := newTitleHarness(t, t.TempDir(), llmtest.NewScript(llmtest.Text("ok")), small)
	id := newSession(t, h.c, t.TempDir(), nil).SessionId
	if _, err := prompt(t, h.c, id, "do the work"); err != nil {
		t.Fatal(err)
	}
	<-small.streaming
	h.ag.mu.Lock()
	s := h.ag.sessions[id]
	h.ag.mu.Unlock()
	if _, err := h.c.Client.CloseSession(t.Context(), acp.CloseSessionRequest{SessionId: id}); err != nil {
		t.Fatal(err)
	}
	s.appendMu.Lock()
	var es []session.Entry
	for _, e := range s.tree.Entries() {
		if e.Type == session.TypeUsage {
			es = append(es, e)
		}
	}
	s.appendMu.Unlock()
	if len(es) != 1 || es[0].Kind != usageKindTitle || es[0].Usage.Input != 9 || es[0].Usage.Output != 2 {
		t.Errorf("usage entries %+v; want the title's, input 9, output 2", es)
	}
}
