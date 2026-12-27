package acpserver

import (
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	acp "github.com/maccavelli/acp-go-sdk2"

	"github.com/maccavelli/gobble-cli/llm/llmtest"
	"github.com/maccavelli/gobble-cli/session"
	"github.com/maccavelli/gobble-cli/subagent"
)

// TestMinionQueued_0089: a queued run (0089-MADR B2), and its progress on its
// parent's call, Queued while it waits for its slot and not after (A2, H12,
// BR136; P6).
func TestMinionQueued_0089(t *testing.T) {
	t.Run("cancelled_never_opens", queuedCancelledNeverOpens)
	t.Run("progress_queued", queuedProgressQueued)
	t.Run("slot_granted_leaves_queued", queuedSlotGrantedLeaves)
	t.Run("queued_cancelled_ends", queuedCancelledEnds)
}

// callUpdate is one session/update of a tool call as the client received it:
// its content's text for a progress, or its terminal status.
type callUpdate struct {
	text   string
	status acp.ToolCallStatus // "" for a progress
}

// callUpdates are the updates of the root's call id the outer client
// received, in order: each progress's text and each terminal status.
func (b *bgFixture) callUpdates(id acp.ToolCallId) []callUpdate {
	var out []callUpdate
	for _, n := range b.outer.Updates() {
		tc := n.Update.ToolCallUpdate
		if n.SessionId != b.root.id || tc == nil || tc.ToolCallId != id {
			continue
		}
		switch {
		case tc.Status != nil && (*tc.Status == acp.ToolCallStatusCompleted || *tc.Status == acp.ToolCallStatusFailed):
			out = append(out, callUpdate{status: *tc.Status})
		case tc.Status == nil && len(tc.Content) > 0 && tc.Content[0].Content != nil && tc.Content[0].Content.Content.Text != nil:
			out = append(out, callUpdate{text: tc.Content[0].Content.Content.Text.Text})
		}
	}
	return out
}

// isQueued says a progress's text shows its run Queued: its first line.
func isQueued(text string) bool {
	first, _, _ := strings.Cut(text, "\n")
	return first == "Queued"
}

// queuedRoot is a root on a level of one slot, s2 running outside any turn
// with its model call held, and the root's prompt, whose background call c1
// starts a minion that waits Queued for the slot; once it runs, its first
// model call is held. It returns once the bubble is still with that minion
// queued, and its id.
func queuedRoot(t *testing.T, row string) (b *bgFixture, done <-chan promptRes, letS2 func(), queued string) {
	t.Helper()
	b = newBG(t, row, Options{Subagents: SubagentLimits{MaxConcurrent: 1}}, bgCall("c1"), llmtest.Text("started"),
		llmtest.Text("got one"), llmtest.Text("got both"), llmtest.Text("more"))
	_, letS2 = heldS2(t, b)
	done = b.promptAsync(t, "go")
	synctest.Wait() // c1's minion waits for the slot s2 holds
	queued = spawnOfCall(b.root.log.Entries(), string(b.root.id), "c1")
	if n, ok := b.root.runs.Lookup(queued); queued == "" || !ok || n.State != subagent.Queued {
		t.Fatalf("[%s] c1's minion %q is in state %v (held %v), want it Queued behind s2", row, queued, n.State, ok)
	}
	// Its model, set before it opens: its first call held, so it takes no step
	// and the only progress after its slot is the slot's own.
	held := b.minion(queued, llmtest.Text("found"))
	t.Cleanup(held.holdCall(1))
	return b, done, letS2, queued
}

// queuedProgressQueued: while c1's minion waits for its slot, the client
// receives a progress on c1 whose first line is Queued (A2, H12; PLA2).
func queuedProgressQueued(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b, done, _, _ := queuedRoot(t, "A2") // s2's call is let go at cleanup, after the cancel
		ups := b.callUpdates("c1")
		if !slices.ContainsFunc(ups, func(u callUpdate) bool { return u.status == "" && isQueued(u.text) }) {
			t.Errorf("[A2,H12] c1's updates while its minion is queued are %+v, want a progress whose first line is Queued", ups)
		}
		b.cancelRoot(t, "A2")
		<-done
	})
}

// queuedSlotGrantedLeaves: once s2 ends and the slot comes, c1's minion
// opens and its first model call is held; the client receives a progress on
// c1 after its Queued one, and none after it shows Queued (BR136; PLBR136).
func queuedSlotGrantedLeaves(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b, done, letS2, _ := queuedRoot(t, "BR136")
		letS2()
		synctest.Wait()           // the slot granted, the minion's first call held
		time.Sleep(progressEvery) // on the bubble's clock: the throttle's timer fires and the held progress goes
		synctest.Wait()
		ups := b.callUpdates("c1")
		first := slices.IndexFunc(ups, func(u callUpdate) bool { return u.status == "" && isQueued(u.text) })
		if first < 0 {
			t.Fatalf("[BR136] c1's updates %+v hold no Queued progress", ups)
		}
		after := ups[first+1:]
		if !slices.ContainsFunc(after, func(u callUpdate) bool { return u.status == "" }) {
			t.Errorf("[BR136] c1's updates %+v: no progress after the slot came, want one that is not Queued", ups)
		}
		for _, u := range after {
			if u.status == "" && isQueued(u.text) {
				t.Errorf("[BR136] c1's updates %+v: Queued sent again after the slot came", ups)
			}
		}
		b.cancelRoot(t, "BR136")
		<-done
	})
}

// queuedCancelledEnds: c1's minion, queued, is cancelled by session/cancel on
// its id: it ends cancelled without opening, and c1's last update is its end,
// not Queued (BR136, B2).
func queuedCancelledEnds(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b, done, letS2, queued := queuedRoot(t, "BR136")
		cancelMinion(t, b.a, "BR136", queued)
		b.endedWith(t, "BR136", queued, statusCancelled)
		if b.session(acp.SessionId(queued)) != nil {
			t.Errorf("[BR136,B2] the queued run %s has a session, want none: it never opens", queued)
		}
		synctest.Wait()
		ups := b.callUpdates("c1")
		if len(ups) == 0 || ups[len(ups)-1].status == "" {
			t.Errorf("[BR136] c1's updates %+v: its last is not its end", ups)
		}
		letS2()
		answered(t, "BR136", done)
	})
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
