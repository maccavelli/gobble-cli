package provider_test

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"

	"github.com/maccavelli/gobble-cli/agent"
	"github.com/maccavelli/gobble-cli/llm"
	"github.com/maccavelli/gobble-cli/llm/provider"
	"github.com/maccavelli/gobble-cli/tool"
)

// The tests of 0073-MADR Amendment 1: what go-llmprovider-sdk v1.34.0's
// Responses stream does to a turn, through gobble's adapter and agent. Each
// stream is this file's own, in the shapes of the SDK's 0092 tests
// (llmprovider/internal/wire/responses/terminal_0092_test.go and
// llmprovider/providers/terminal_log_0092_test.go at v1.34.0); none is a
// recorded one. From Amendment 4 they run on v1.35.0, whose events carry
// the item key the adapter matches message items by.

// fixedStream answers every request with one Responses stream, counting
// the requests.
type fixedStream struct {
	body string
	mu   sync.Mutex
	n    int
}

func (f *fixedStream) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.Body != nil {
		_, _ = io.Copy(io.Discard, r.Body) //nolint:errcheck // not read here
	}
	f.mu.Lock()
	f.n++
	f.mu.Unlock()
	return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": {"text/event-stream"}},
		Body: io.NopCloser(strings.NewReader(f.body)), Request: r}, nil
}

func (f *fixedStream) requests() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.n
}

// rEvent is one Responses event of kind with its other fields.
func rEvent(kind, fields string) string { return sseEvent(kind, `{"type":"`+kind+`"`+fields+`}`) }

func rCreated() string {
	return rEvent("response.created", `,"response":{"id":"r","model":"gpt-6-luna","status":"in_progress","output":[]}`)
}

func rCompleted(output ...string) string {
	return rEvent("response.completed", `,"response":{"id":"r","model":"gpt-6-luna","status":"completed","output":[`+
		strings.Join(output, ",")+`],"usage":{"input_tokens":3,"output_tokens":5}}`)
}

func rAdded(i int, item string) string {
	return rEvent("response.output_item.added", fmt.Sprintf(`,"output_index":%d,"item":%s`, i, item))
}

func rDone(i int, item string) string {
	return rEvent("response.output_item.done", fmt.Sprintf(`,"output_index":%d,"item":%s`, i, item))
}

func rDelta(i int, text string) string {
	return rEvent("response.output_text.delta", fmt.Sprintf(`,"output_index":%d,"content_index":0,"delta":%q`, i, text))
}

func rMsgAdded(id string) string {
	return `{"id":"` + id + `","type":"message","role":"assistant","status":"in_progress","content":[]}`
}

func rMsg(id, text string) string {
	return `{"id":"` + id + `","type":"message","role":"assistant","status":"completed","content":[{"type":"output_text","text":"` + text + `"}]}`
}

// turnOutcome is what one turn of an agent over the openai adapter gave.
type turnOutcome struct {
	deltas  []string // each agent.TextDelta's text
	stored  []string // the End's assistant texts
	retries int      // agent.Retry starts of cause cut
	stop    agent.StopReason
	err     error
}

// openaiTurn runs one turn of an agent, with the session's default retry,
// over the openai adapter answering with wire.
func openaiTurn(t *testing.T, wire http.RoundTripper) turnOutcome {
	t.Helper()
	p, err := provider.New("openai", provider.Options{APIKey: "k", Model: "gpt-6-luna", HTTPClient: &http.Client{Transport: wire},
		Retry: &llm.Retry{}})
	if err != nil {
		t.Fatal(err)
	}
	rt := llm.DefaultRetry
	a := agent.New(agent.Config{Provider: p, Model: "gpt-6-luna", Retry: &rt})
	prompt := llm.Message{Role: llm.RoleUser, Content: []llm.Content{{Type: llm.ContentText, Text: "hi"}}}
	var o turnOutcome
	for ev, err := range a.Run(t.Context(), tool.Env{}, nil, prompt) {
		if err != nil {
			o.err = err
			break
		}
		switch ev := ev.(type) {
		case agent.TextDelta:
			o.deltas = append(o.deltas, ev.Text)
		case agent.Retry:
			if ev.Phase == agent.RetryStart && ev.Cause == agent.RetryCut {
				o.retries++
			}
		case agent.End:
			o.stop = ev.StopReason
			for _, m := range ev.Messages {
				if m.Role != llm.RoleAssistant || m.Origin.Failed {
					continue
				}
				for _, c := range m.Content {
					if c.Type == llm.ContentText {
						o.stored = append(o.stored, c.Text)
					}
				}
			}
		}
	}
	return o
}

// A stream that shows text and then completes with a call announced and
// never delivered is llm.ErrUnavailable naming item_not_finished, and the
// turn sends the same call again 3 times, then fails with it: 4 requests
// (0073-MADR S9, the owner's "Keep up to 3 retries"; 0070-MADR D12).
func TestItemNotFinishedRetriedByTurn_0073(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		call := `{"id":"fc_1","type":"function_call","status":"in_progress","call_id":"call_1","name":"read","arguments":""}`
		wire := &fixedStream{body: rCreated() + rAdded(0, rMsgAdded("msg_1")) + rDelta(0, "half") + rDone(0, rMsg("msg_1", "half")) +
			rAdded(1, call) + rCompleted(rMsg("msg_1", "half"))}
		o := openaiTurn(t, wire)
		if !errors.Is(o.err, llm.ErrUnavailable) || !strings.Contains(o.err.Error(), "item_not_finished") {
			t.Fatalf("err %v; want llm.ErrUnavailable naming item_not_finished", o.err)
		}
		if n := wire.requests(); n != 4 || o.retries != 3 {
			t.Fatalf("%d requests, %d cut retries; want 4 requests after 3 cut retries", n, o.retries)
		}
	})
}

// A message the SDK took whole from the terminal response, with no delta,
// is shown and stored once; so is a second message taken so after a first
// that streamed (0073-MADR S10, the owner's "Yes, show recovered text
// (Recommended)"), whatever its text, since it is told by its item key and
// not by its text (S16, the owner's "Match by item, not text"); and so is
// one whose only delta was empty (S18).
func TestTerminalMessageShown_0073(t *testing.T) {
	for _, c := range []struct {
		name, body string
		want       string
	}{
		{"only_in_terminal", rCreated() + rAdded(0, rMsgAdded("msg_1")) + rCompleted(rMsg("msg_1", "Hello")), "Hello"},
		{"second_only_in_terminal", rCreated() + rAdded(0, rMsgAdded("msg_1")) + rDelta(0, "One.") + rDone(0, rMsg("msg_1", "One.")) +
			rAdded(1, rMsgAdded("msg_2")) + rCompleted(rMsg("msg_1", "One."), rMsg("msg_2", "Two.")), "One.Two."},
		{"inside_earlier_text", rCreated() + rAdded(0, rMsgAdded("msg_1")) + rDelta(0, "Done. One.") + rDone(0, rMsg("msg_1", "Done. One.")) +
			rAdded(1, rMsgAdded("msg_2")) + rCompleted(rMsg("msg_1", "Done. One."), rMsg("msg_2", "One.")), "Done. One.One."},
		{"empty_delta_then_terminal", rCreated() + rAdded(0, rMsgAdded("msg_1")) + rDelta(0, "") + rCompleted(rMsg("msg_1", "Hello")), "Hello"},
	} {
		t.Run(c.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) { // an empty reply's reruns wait on the bubble's clock
				o := openaiTurn(t, &fixedStream{body: c.body})
				if o.err != nil || o.stop != agent.StopEndTurn {
					t.Fatalf("err %v, stop %q; want the turn to end well", o.err, o.stop)
				}
				if got := strings.Join(o.deltas, ""); got != c.want {
					t.Errorf("shown %q (%q), want %q once", got, o.deltas, c.want)
				}
				if got := strings.Join(o.stored, ""); got != c.want {
					t.Errorf("stored %q, want %q once", got, c.want)
				}
			})
		})
	}
}

// A message whose text came as deltas is never shown again by its item: a
// normal stream's .done, a message whose .done never came taken from the
// terminal, and one so taken after a later message that was delivered
// (0073-MADR S11), its deltas short of its text included (S13 as restated in
// Amendment 4): the item carries its deltas' key.
func TestTerminalMessageNotDuplicated_0073(t *testing.T) {
	for _, c := range []struct {
		name, body string
		want       []string
	}{
		{"done", rCreated() + rAdded(0, rMsgAdded("msg_1")) + rDelta(0, "Hello") + rDone(0, rMsg("msg_1", "Hello")) +
			rCompleted(rMsg("msg_1", "Hello")), []string{"Hello"}},
		{"taken_after_deltas", rCreated() + rAdded(0, rMsgAdded("msg_1")) + rDelta(0, "Hello") + rCompleted(rMsg("msg_1", "Hello")),
			[]string{"Hello"}},
		{"taken_after_short_deltas", rCreated() + rAdded(0, rMsgAdded("msg_1")) + rDelta(0, "Hel") + rCompleted(rMsg("msg_1", "Hello")),
			[]string{"Hel"}},
		{"taken_after_a_later_message", rCreated() + rAdded(0, rMsgAdded("msg_1")) + rDelta(0, "One.") + rAdded(1, rMsgAdded("msg_2")) +
			rDelta(1, "Two.") + rDone(1, rMsg("msg_2", "Two.")) + rCompleted(rMsg("msg_1", "One."), rMsg("msg_2", "Two.")),
			[]string{"One.", "Two."}},
		{"short_then_a_later_message", rCreated() + rAdded(0, rMsgAdded("msg_1")) + rDelta(0, "Hel") + rAdded(1, rMsgAdded("msg_2")) +
			rDelta(1, "Two.") + rDone(1, rMsg("msg_2", "Two.")) + rCompleted(rMsg("msg_1", "Hello"), rMsg("msg_2", "Two.")),
			[]string{"Hel", "Two."}},
	} {
		t.Run(c.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				o := openaiTurn(t, &fixedStream{body: c.body})
				if o.err != nil || !slices.Equal(o.deltas, c.want) {
					t.Fatalf("shown %q, err %v; want %q", o.deltas, o.err, c.want)
				}
				if got, want := strings.Join(o.stored, ""), strings.Join(c.want, ""); got != want {
					t.Errorf("stored %q, want %q", got, want)
				}
			})
		})
	}
}

// A Responses answer the limit cut after text, with a call announced with
// no call_id and never finished: the text, one tool_call_cut warning and
// max_tokens, the inputs of the turn's cut watch (0073-MADR S14; 0071-MADR
// P29).
func TestCutCallWithNoCallID_0073(t *testing.T) {
	call := `{"id":"fc_1","type":"function_call","status":"in_progress","name":"read","arguments":""}`
	// The call comes first, so the message's .done, which has no call_id,
	// follows it: before v1.34.0 that .done dropped the call silently.
	body := rCreated() + rAdded(0, call) + rAdded(1, rMsgAdded("msg_1")) + rDelta(1, "Let me read it.") + rDone(1, rMsg("msg_1", "Let me read it.")) +
		rEvent("response.incomplete", `,"response":{"id":"r","model":"gpt-6-luna","status":"incomplete",`+
			`"incomplete_details":{"reason":"max_output_tokens"},"output":[`+rMsg("msg_1", "Let me read it.")+`],`+
			`"usage":{"input_tokens":3,"output_tokens":5}}`)
	p, err := provider.New("openai", provider.Options{APIKey: "k", Model: "gpt-6-luna",
		HTTPClient: &http.Client{Transport: &fixedStream{body: body}}, Retry: &llm.Retry{Off: true}})
	if err != nil {
		t.Fatal(err)
	}
	req := &llm.Request{Model: "gpt-6-luna", MaxTokens: 1024,
		Messages: []llm.Message{{Role: llm.RoleUser, Content: []llm.Content{{Type: llm.ContentText, Text: "hi"}}}}}
	var text string
	var warnings []string
	var stops []llm.StopReason
	for ev, err := range p.Stream(t.Context(), req) {
		if err != nil {
			t.Fatal(err)
		}
		switch ev := ev.(type) {
		case llm.TextDelta:
			text += ev.Text
		case llm.Warning:
			warnings = append(warnings, ev.Kind)
		case llm.Done:
			stops = append(stops, ev.StopReason)
		}
	}
	if text != "Let me read it." || !slices.Equal(warnings, []string{llm.WarningToolCallCut}) || !slices.Equal(stops, []llm.StopReason{llm.StopMaxTokens}) {
		t.Fatalf("text %q, warnings %q, stops %q; want the text, one %s, max_tokens", text, warnings, stops, llm.WarningToolCallCut)
	}
}
