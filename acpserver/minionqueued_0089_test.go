package acpserver

import (
	"testing"
	"testing/synctest"

	"github.com/maccavelli/gobble-cli/llm/llmtest"
	"github.com/maccavelli/gobble-cli/session"
	"github.com/maccavelli/gobble-cli/subagent"
)

// TestMinionQueued_0089: a queued run (0089-MADR B2; A2's progress leg is
// P6's).
func TestMinionQueued_0089(t *testing.T) {
	t.Run("cancelled_never_opens", queuedCancelledNeverOpens)
}

// queuedCancelledNeverOpens: on a level of one slot, s2 runs, its model call
// held, and a second background run waits Queued for the slot; the user's
// cancel of the queued run's id closes its signal with CauseUser, and it ends
// cancelled without opening: one end, a roll-up of nothing, no session, no
// file, no opened mark and no model call (0089-MADR B2, BR8, L25; PLB2). It
// runs in a testing/synctest bubble, so "Queued" is read once the bubble is
// still.
func queuedCancelledNeverOpens(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		st := newRollStore()
		stops := &stopLog{}
		b := newBG(t, "B2", Options{Store: st, Subagents: SubagentLimits{MaxConcurrent: 1}, treeHooks: stops.hooks()})
		b.fallback = []llmtest.Turn{llmtest.Text("must not run")}
		heldS2(t, b)
		queued := b.startRun(t, b.root, 1)
		id := queued.Session()
		synctest.Wait() // the queued run waits for its slot
		if n, ok := b.root.runs.Lookup(id); !ok || n.State != subagent.Queued {
			t.Fatalf("[B2] %s is in state %v (held %v) on a level whose one slot is taken, want Queued", id, n.State, ok)
		}
		cancelMinion(t, b.a, "B2", id)
		endedOnce(t, "B2", b, queued, statusCancelled)
		if got := causes(stops, id); len(got) == 0 || got[0] != subagent.CauseUser {
			t.Errorf("[B2] onStop recorded %v for %s, want its signal closed with CauseUser", got, id)
		}
		if b.session(queued.id) != nil {
			t.Errorf("[B2] the queued run %s has a session, want none: it never opens", id)
		}
		if _, _, _, err := st.Read(t.Context(), session.ID(id)); err == nil {
			t.Errorf("[B2] the store holds a file of %s, want none: it never opens", id)
		}
		if n, calls := b.openedMarks(id), len(b.probeOf(id).Requests()); n != 0 || calls != 0 {
			t.Errorf("[B2] %s has %d opened mark(s) and made %d model call(s), want none", id, n, calls)
		}
		if _, _, rolls := b.countsOf(id); rolls != 1 {
			t.Errorf("[B2] %d roll-up(s) of %s, want one, of nothing", rolls, id)
		}
	})
}
