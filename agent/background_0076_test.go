package agent_test

import (
	"context"
	"encoding/json/jsontext"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/maccavelli/gobble-cli/agent"
	"github.com/maccavelli/gobble-cli/llm"
	"github.com/maccavelli/gobble-cli/llm/llmtest"
	"github.com/maccavelli/gobble-cli/tool"
)

// fakeBackground is a Background whose reports the test decides: pending is
// what Take gives, and each Wait gives the next entry of waits, finishing one
// task, none once they are used. It never blocks, and so needs no clock.
type fakeBackground struct {
	outstanding int
	pending     []llm.Message
	waits       [][]llm.Message
	waited      int
	restored    []llm.Message
	onWait      func() // called inside Wait, before it answers
	// onOutstanding is called once inside Outstanding, before it answers: a
	// run that finishes between the loop's poll and its count.
	onOutstanding func()
}

func (b *fakeBackground) Outstanding() int {
	if f := b.onOutstanding; f != nil {
		b.onOutstanding = nil
		f()
	}
	return b.outstanding
}

func (b *fakeBackground) Take() []llm.Message {
	out := b.pending
	b.pending = nil
	return out
}

func (b *fakeBackground) Wait(context.Context) []llm.Message {
	b.waited++
	if b.onWait != nil {
		b.onWait()
	}
	if len(b.waits) == 0 {
		return nil
	}
	out := b.waits[0]
	b.waits = b.waits[1:]
	if len(out) > 0 {
		b.outstanding--
	}
	return out
}

func (b *fakeBackground) Restore(msgs []llm.Message) { b.restored = append(b.restored, msgs...) }

// A turn with no Background ends on every end path as it always did, with no
// wait and no poll for reports (R395). The test never names a Background: a
// loop that waited on a nil one would panic.
func TestRunWithoutBackground_0076(t *testing.T) {
	run := func(t *testing.T, cfg agent.Config, during func(agent.Event, context.CancelFunc)) (agent.End, error) {
		t.Helper()
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		var end agent.End
		for ev, err := range agent.New(cfg).Run(ctx, tool.Env{}, nil, user("go")) {
			if err != nil {
				return end, err
			}
			if during != nil {
				during(ev, cancel)
			}
			if e, ok := ev.(agent.End); ok {
				end = e
			}
		}
		return end, nil
	}
	endsAs := func(t *testing.T, row string, end agent.End, err error, want agent.StopReason) {
		t.Helper()
		if err != nil || end.StopReason != want {
			t.Errorf("[%s] the turn ended %q (%v), want %q", row, end.StopReason, err, want)
		}
	}
	t.Run("max_turn_requests", func(t *testing.T) {
		var ran []int
		s := llmtest.NewScript(calls("ping", "a", `{"n":1}`), llmtest.Text("never"))
		end, err := run(t, agent.Config{Provider: s, Tools: []tool.Tool{ping("ping", &ran)}, MaxCalls: 1}, nil)
		endsAs(t, "R395", end, err, agent.StopMaxTurnRequests)
	})
	t.Run("compaction_fails", func(t *testing.T) {
		boom := errors.New("compaction failed")
		s := llmtest.NewScript(llmtest.Text("never"))
		_, err := run(t, agent.Config{Provider: s, Compact: func(context.Context, bool, jsontext.Value) (*agent.Compacted, error) { return nil, boom }}, nil)
		if !errors.Is(err, boom) {
			t.Errorf("[R395] the turn failed with %v, want the compaction's error", err)
		}
	})
	t.Run("cancelled", func(t *testing.T) {
		s := llmtest.NewScript(llmtest.Text("cut off"))
		end, err := run(t, agent.Config{Provider: s}, func(ev agent.Event, cancel context.CancelFunc) {
			if _, ok := ev.(agent.Message); ok {
				cancel()
			}
		})
		endsAs(t, "R395", end, err, agent.StopCancelled)
	})
	t.Run("cancelled_after_tools", func(t *testing.T) {
		var ran []int
		s := llmtest.NewScript(calls("ping", "a", `{"n":1}`), llmtest.Text("never"))
		end, err := run(t, agent.Config{Provider: s, Tools: []tool.Tool{ping("ping", &ran)}}, func(ev agent.Event, cancel context.CancelFunc) {
			if _, ok := ev.(agent.ToolEnd); ok {
				cancel()
			}
		})
		endsAs(t, "R395", end, err, agent.StopCancelled)
	})
	t.Run("halted", func(t *testing.T) {
		var ran []int
		s := llmtest.NewScript(calls("ping", "a", `{"n":1}`, "b", `{"n":1}`, "c", `{"n":1}`), llmtest.Text("never"))
		end, err := run(t, agent.Config{Provider: s, Tools: []tool.Tool{ping("ping", &ran)}, Policy: &asker{}}, nil)
		endsAs(t, "R395", end, err, agent.StopEndTurn)
		if s.Remaining() != 1 {
			t.Errorf("[R395] a halted turn made another call: %d left, want 1", s.Remaining())
		}
	})
	t.Run("bad_arguments", func(t *testing.T) {
		var ran []int
		s := llmtest.NewScript(calls("ping", "a", `{"n":"x"}`, "b", `{"n":"y"}`), calls("ping", "c", `{"n":"z"}`, "d", `{"n":"w"}`), llmtest.Text("never"))
		if _, err := run(t, agent.Config{Provider: s, Tools: []tool.Tool{ping("ping", &ran)}}, nil); err == nil {
			t.Error("[R395] repeated bad arguments ended the turn with no error")
		}
	})
	for _, c := range []struct {
		name string
		turn llmtest.Turn
		want agent.StopReason
	}{
		{"end_turn", llmtest.Text("done"), agent.StopEndTurn},
		{"max_tokens", llmtest.Turn{Events: []llm.Event{llm.TextDelta{Text: "cut"}, llm.Done{StopReason: llm.StopMaxTokens}}}, agent.StopMaxTokens},
		{"refusal", llmtest.Turn{Events: []llm.Event{llm.TextDelta{Text: "no"}, llm.Done{StopReason: llm.StopRefusal}}}, agent.StopRefusal},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := llmtest.NewScript(c.turn, llmtest.Text("never"))
			q := &fakeQueue{}
			end, err := run(t, agent.Config{Provider: s, Queue: q}, nil)
			endsAs(t, "R395", end, err, c.want)
			if s.Remaining() != 1 || q.polls != 2 {
				t.Errorf("[R395] %d turn(s) left, %d steering polls; want one call, the polls the prompt's and the reply's only", s.Remaining(), q.polls)
			}
		})
	}
}

// requestTexts are the texts of a request's messages after its system prompt.
func requestTexts(req *llm.Request) []string {
	var out []string
	for _, m := range req.Messages {
		if m.Role == llm.RoleSystem {
			continue
		}
		var text strings.Builder
		for _, c := range m.Content {
			text.WriteString(c.Text)
		}
		out = append(out, text.String())
	}
	return out
}

func TestBackgroundLoop_0076(t *testing.T) {
	// A turn that would end with a task outstanding waits, with no model
	// call, and goes on with the report it is given (R83).
	t.Run("turn_waits", func(t *testing.T) {
		bg := &fakeBackground{outstanding: 1, waits: [][]llm.Message{{user("report A")}}}
		s := llmtest.NewScript(llmtest.Text("started it"), llmtest.Text("got it"))
		a := agent.New(agent.Config{Provider: s, Background: bg})
		_, end, err := collect(t.Context(), t, a, tool.Env{}, "go")
		if err != nil || end.StopReason != agent.StopEndTurn || bg.waited != 1 {
			t.Fatalf("[R83] end %q, %v, waited %d; want end_turn after one wait", end.StopReason, err, bg.waited)
		}
		reqs := s.Requests()
		if len(reqs) != 2 || !slices.Equal(requestTexts(reqs[1])[len(requestTexts(reqs[1]))-1:], []string{"report A"}) {
			t.Errorf("[R83] the second request holds %q, want it to end with the report", requestTexts(reqs[len(reqs)-1]))
		}
	})
	// A run that finishes after the loop's poll and before its count of what is
	// outstanding, or while a wait is woken with nothing, has its report read in
	// that turn, not left for the next (R83, R411).
	t.Run("finished_between_poll_and_count", func(t *testing.T) {
		bg := &fakeBackground{outstanding: 1}
		bg.onOutstanding = func() { bg.pending, bg.outstanding = []llm.Message{user("late report")}, 0 }
		s := llmtest.NewScript(llmtest.Text("started it"), llmtest.Text("got it"))
		_, end, err := collect2(t, s, agent.Config{Background: bg})
		if err != nil || end.StopReason != agent.StopEndTurn || len(s.Requests()) != 2 {
			t.Fatalf("[R411] end %q, %v, %d request(s); want the report read by a second call in the same turn", end.StopReason, err, len(s.Requests()))
		}
		if last := requestTexts(s.Requests()[1]); last[len(last)-1] != "late report" {
			t.Errorf("[R411] the second request holds %q, want the report last", last)
		}
	})
	t.Run("finished_during_wake", func(t *testing.T) {
		bg := &fakeBackground{outstanding: 1, waits: [][]llm.Message{nil}}
		bg.onWait = func() { bg.pending, bg.outstanding = []llm.Message{user("late report")}, 0 }
		s := llmtest.NewScript(llmtest.Text("started it"), llmtest.Text("got it"))
		_, end, err := collect2(t, s, agent.Config{Background: bg})
		if err != nil || end.StopReason != agent.StopEndTurn || len(s.Requests()) != 2 {
			t.Fatalf("[R411] end %q, %v, %d request(s); want the report read by a second call in the same turn", end.StopReason, err, len(s.Requests()))
		}
		if last := requestTexts(s.Requests()[1]); last[len(last)-1] != "late report" {
			t.Errorf("[R411] the second request holds %q, want the report last", last)
		}
	})
	// A wake with nothing in it polls again and waits again while a task is
	// outstanding (R426); no model call is made for it.
	t.Run("empty_wake_waits_again", func(t *testing.T) {
		bg := &fakeBackground{outstanding: 1, waits: [][]llm.Message{nil, {user("report")}}}
		s := llmtest.NewScript(llmtest.Text("one"), llmtest.Text("two"))
		_, end, err := collect(t.Context(), t, agent.New(agent.Config{Provider: s, Background: bg}), tool.Env{}, "go")
		if err != nil || end.StopReason != agent.StopEndTurn || bg.waited != 2 || len(s.Requests()) != 2 {
			t.Errorf("[R426] end %q, %v, waited %d, %d request(s); want two waits and two calls", end.StopReason, err, bg.waited, len(s.Requests()))
		}
	})
	// A wake that brings a steer ends the wait with that steer as the next
	// message (R426).
	t.Run("steer_ends_wait", func(t *testing.T) {
		bg := &fakeBackground{outstanding: 1}
		q := &fakeQueue{}
		bg.onWait = func() { q.steering, bg.outstanding = []llm.Message{user("change course")}, 0 }
		s := llmtest.NewScript(llmtest.Text("one"), llmtest.Text("two"))
		_, end, err := collect2(t, s, agent.Config{Background: bg, Queue: q})
		if err != nil || end.StopReason != agent.StopEndTurn || bg.waited != 1 {
			t.Fatalf("[R426] end %q, %v, waited %d", end.StopReason, err, bg.waited)
		}
		if last := requestTexts(s.Requests()[1]); last[len(last)-1] != "change course" {
			t.Errorf("[R426] the second request holds %q, want the steer last", last)
		}
	})
	// max_tokens waits as an end_turn does; a refusal does not (R418, R98).
	t.Run("max_tokens_waits_refusal_holds", func(t *testing.T) {
		cut := llmtest.Turn{Events: []llm.Event{llm.TextDelta{Text: "cut"}, llm.Done{StopReason: llm.StopMaxTokens}}}
		bg := &fakeBackground{outstanding: 1, waits: [][]llm.Message{{user("report")}}}
		s := llmtest.NewScript(cut, llmtest.Text("finished"))
		_, end, err := collect2(t, s, agent.Config{Background: bg})
		if err != nil || end.StopReason != agent.StopEndTurn || bg.waited != 1 {
			t.Errorf("[R418] a cut reply: end %q, %v, waited %d; want it to wait and go on", end.StopReason, err, bg.waited)
		}
		refusal := llmtest.Turn{Events: []llm.Event{llm.TextDelta{Text: "no"}, llm.Done{StopReason: llm.StopRefusal}}}
		bg = &fakeBackground{outstanding: 1, waits: [][]llm.Message{{user("report")}}}
		s = llmtest.NewScript(refusal, llmtest.Text("never"))
		_, end, err = collect2(t, s, agent.Config{Background: bg})
		if err != nil || end.StopReason != agent.StopRefusal || bg.waited != 0 {
			t.Errorf("[R98] a refusal: end %q, %v, waited %d; want it to end, for the caller to hold", end.StopReason, err, bg.waited)
		}
	})
	// A halted turn ends without a poll or a wait: the caller holds it (R418).
	t.Run("halt_does_not_wait", func(t *testing.T) {
		var ran []int
		bg := &fakeBackground{outstanding: 1, waits: [][]llm.Message{{user("report")}}, pending: []llm.Message{user("early")}}
		s := llmtest.NewScript(calls("ping", "a", `{"n":1}`, "b", `{"n":1}`, "c", `{"n":1}`), llmtest.Text("never"))
		a := agent.New(agent.Config{Provider: s, Tools: []tool.Tool{ping("ping", &ran)}, Policy: &asker{}, Background: bg})
		_, end, err := collect(t.Context(), t, a, tool.Env{}, "go")
		if err != nil || end.StopReason != agent.StopEndTurn || bg.waited != 0 || s.Remaining() != 1 {
			t.Errorf("[R418] end %q, %v, waited %d, %d turn(s) left; want a halt that ends the turn with no wait", end.StopReason, err, bg.waited, s.Remaining())
		}
	})
	// The turn's cancel ends a wait: the turn is cancelled, and what the wait
	// took goes back (R84).
	t.Run("cancel_ends_wait", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		bg := &fakeBackground{outstanding: 1, waits: [][]llm.Message{{user("late report")}}}
		bg.onWait = cancel
		s := llmtest.NewScript(llmtest.Text("one"), llmtest.Text("never"))
		_, end, err := collect(ctx, t, agent.New(agent.Config{Provider: s, Background: bg}), tool.Env{}, "go")
		if err != nil || end.StopReason != agent.StopCancelled || len(bg.restored) != 1 {
			t.Errorf("[R84] end %q, %v, restored %d; want cancelled, the report given back", end.StopReason, err, len(bg.restored))
		}
	})
}

// Reports taken at a poll, and the user's steering with them, enter after the
// compaction the next call makes, reports first and the user's words last, so
// no summary holds a report (R118, R138).
func TestBackgroundCompaction_0076(t *testing.T) {
	t.Run("report_after_compaction", func(t *testing.T) {
		var ran []int
		bg := &fakeBackground{}
		q := &fakeQueue{}
		cp := &compactor{answers: []compactAnswer{{}, {compacted: summary}}}
		s := llmtest.NewScript(calls("ping", "a", `{"n":1}`), llmtest.Text("done"))
		a := agent.New(agent.Config{Provider: s, Tools: []tool.Tool{ping("ping", &ran)}, Queue: q, Background: bg, Compact: cp.compact})
		var queuedAt []int
		var queued []string
		for ev, err := range a.Run(t.Context(), tool.Env{}, nil, user("go")) {
			if err != nil {
				t.Fatal(err)
			}
			switch ev := ev.(type) {
			case agent.ToolEnd:
				bg.pending = []llm.Message{user("report one"), user("report two")}
				q.steering = []llm.Message{user("user words")}
			case agent.Queued:
				queuedAt = append(queuedAt, len(cp.asks))
				queued = append(queued, ev.Message.Content[0].Text)
			}
		}
		if !slices.Equal(queued, []string{"report one", "report two", "user words"}) {
			t.Fatalf("[R118] the messages entered as %q, want the reports, then the user's words", queued)
		}
		if !slices.Equal(queuedAt, []int{2, 2, 2}) {
			t.Errorf("[R138] they entered after compaction ask %v, want all after the second ask, the compaction before the call that reads them", queuedAt)
		}
		want := []string{"SUMMARY", "report one", "report two", "user words"}
		if got := requestTexts(s.Requests()[1]); !slices.Equal(got, want) {
			t.Errorf("[R138] the request after the compaction holds %q, want %q", got, want)
		}
	})
	// A turn that ends before it reads what it held gives the reports back and
	// records the user's messages (R138).
	t.Run("held_given_back", func(t *testing.T) {
		var ran []int
		bg := &fakeBackground{}
		q := &fakeQueue{}
		boom := errors.New("compaction failed")
		cp := &compactor{answers: []compactAnswer{{}, {err: boom}}}
		s := llmtest.NewScript(calls("ping", "a", `{"n":1}`), llmtest.Text("never"))
		a := agent.New(agent.Config{Provider: s, Tools: []tool.Tool{ping("ping", &ran)}, Queue: q, Background: bg, Compact: cp.compact})
		var queued []string
		var failure error
		for ev, err := range a.Run(t.Context(), tool.Env{}, nil, user("go")) {
			if err != nil {
				failure = err
				break
			}
			switch ev := ev.(type) {
			case agent.ToolEnd:
				bg.pending = []llm.Message{user("report")}
				q.steering = []llm.Message{user("user words")}
			case agent.Queued:
				queued = append(queued, ev.Message.Content[0].Text)
			}
		}
		if !errors.Is(failure, boom) || len(bg.restored) != 1 || !slices.Equal(queued, []string{"user words"}) {
			t.Errorf("[R138] failure %v, restored %d, user messages entered %q; want the report given back and the user's words recorded", failure, len(bg.restored), queued)
		}
	})
}

// collect2 runs a turn of cfg over s.
func collect2(t *testing.T, s *llmtest.Script, cfg agent.Config) ([]agent.Event, agent.End, error) {
	t.Helper()
	cfg.Provider = s
	return collect(t.Context(), t, agent.New(cfg), tool.Env{}, "go")
}
