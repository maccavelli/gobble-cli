package acpserver

import (
	"log/slog"
	"slices"
	"strings"
	"testing"

	"github.com/maccavelli/gobble-cli/llm/llmtest"
)

// P6b's tests of a released run (0076-MADR Amendment 41): a background run
// whose end a claimant wrote while its minion's turn still runs. The turn is
// held by a model call that ignores its context (the holdDeaf fixture), as a
// tool that does not stop at a cancel holds it. Every wait is on an event; no
// test decides pass or fail by a deadline.

// A released run's turn is already cancelled: when the held call is let go
// after the claim, the minion's loop makes no model call and its turn ends
// cancelled, so the run spends at most the call that was in flight (R446).
func releasedNoCallAfterClaim(t *testing.T) {
	setCloseWait(t, 1)
	b := newBG(t, "R446", Options{}, bgCall("c1"), llmtest.Text("ok"))
	s2 := b.minion("s2", llmtest.ToolCall("r1", "read", `{"path":"x"}`), llmtest.Text("late"))
	release := s2.holdDeaf(1)
	defer release()
	done := b.promptAsync(t, "go")
	b.waitsFor(t, "R446", done)
	<-s2.reached(1)
	b.cancelRoot(t, "R446")
	answered(t, "R446", done) // the claim at the expiry ended the run
	release()                 // the held call returns a tool call: the loop looks at its context before it goes on
	b.untracked(t, "s2")
	if n := len(s2.Requests()); n != 1 {
		t.Errorf("[R446] the released minion made %d model call(s), want the one in flight at the cancel", n)
	}
	var roles []string
	last := ""
	for _, e := range storedEntries(t, b.a.store, "s2") {
		if e.Message != nil {
			roles = append(roles, e.Message.Role)
			last = e.Message.StopReason
		}
	}
	if want := []string{"user", "assistant"}; !slices.Equal(roles, want) || last != "aborted" {
		t.Errorf("[R446] the released minion's messages are %v, ending %q, want %v ending aborted: its turn ended cancelled with no tool run", roles, last, want)
	}
}

// A run stopped by the root's session/cancel while its turn is held: the
// root's turn returns within closeWait (T4); once the held call returns the
// run's own goroutine writes one end, cancelled, one report and one roll-up,
// and no "dropped" warning is logged, since no claimant wrote first (K6); the
// run is untracked and _gobble/clone of its id is served (R459, restated by
// 0089-MADR BR55 item (2), built in P5c).
func releasedTurnEndsAfterClaim(t *testing.T) {
	setCloseWait(t, 1)
	logs := &syncBuffer{}
	b := newBG(t, "R459", Options{Logger: slog.New(slog.NewTextHandler(logs, nil))}, bgCall("c1"), llmtest.Text("ok"))
	s2 := b.minion("s2", llmtest.Text("late"))
	release := s2.holdDeaf(1)
	defer release()
	done := b.promptAsync(t, "go")
	b.waitsFor(t, "R459", done)
	<-s2.reached(1)
	b.cancelRoot(t, "R459")
	answered(t, "R459", done)
	if b.a.trackedRun(b.root, "s2") == nil {
		t.Fatal("[R459] the stopped run is not tracked while its turn runs")
	}
	release()
	b.untracked(t, "s2")
	nodeEnded(t, "R459,BR55", b.root, "s2")
	if ends, reports, rolls := b.countsOf("s2"); ends != 1 || reports != 1 || rolls != 1 {
		t.Errorf("["+oneEndRows+"] %d end(s), %d report(s), %d roll-up(s) after the held call returned, want one of each", ends, reports, rolls)
	}
	if got := b.ends()["s2"]; got != string(statusCancelled) {
		t.Errorf("[R459,BR55,B12] the run's end is %q, want cancelled", got)
	}
	if n := strings.Count(logs.String(), "its end came after an earlier claimant wrote it; dropped"); n != 0 {
		t.Errorf("[R459,BR55,K6] %d warning(s) for a dropped end, want none: no claimant wrote first", n)
	}
	if _, err := b.c.Client.CallExtension(t.Context(), "_gobble/clone", map[string]any{"sessionId": "s2"}); err != nil {
		t.Errorf("[R459,R431] _gobble/clone of the minion after its turn was let go: %v, want it served", err)
	}
}

func TestMinionReleased_0076(t *testing.T) {
	t.Run("no_call_after_claim", releasedNoCallAfterClaim)
	t.Run("turn_ends_after_claim", releasedTurnEndsAfterClaim)
}
