package acpserver

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	acp "github.com/maccavelli/acp-go-sdk2"

	"github.com/maccavelli/gobble-cli/llm/llmtest"
	"github.com/maccavelli/gobble-cli/session"
	"github.com/maccavelli/gobble-cli/session/jsonl"
)

// P5d's reconcile (0089-MADR "Persistence and reconcile"; 0089-PLAN P5d): at a
// root's live prompt, each spawn with no end, no live node and no abandoned
// run is rolled up from its file and ended, a depth-1 file's own unended
// spawns first, into that file; a run a close abandoned is left until its
// node ends. Every wait is on an event or a hook; no clock decides a pass.

// TestMinionReconcile_0089: reconcile after a crash, a queued spawn with no
// file, depth first, a locked depth-1 file, and a run abandoned and still
// running when its root is loaded again (0089-MADR L10, L14, E2, E3, BR128,
// BR129).
func TestMinionReconcile_0089(t *testing.T) {
	t.Run("after_crash", reconcileAfterCrash)
	t.Run("no_file", reconcileNoFile)
	t.Run("recursive", func(t *testing.T) {
		t.Run("depth_first", reconcileDepthFirst)
		t.Run("depth1_locked", reconcileDepth1Locked)
		t.Run("depth1_open_fails", reconcileDepth1OpenFails) // P5d pass 3 (BR131's 2026-12-26 note)
	})
	t.Run("abandoned_still_running", func(t *testing.T) {
		t.Run("ended_then_reconciled", func(t *testing.T) { reconcileAbandoned(t, false) })
		t.Run("held_after_own_close", func(t *testing.T) { reconcileAbandoned(t, true) })
	})
}

// crashedTree builds, in a first Agent over st, the files a killed process
// leaves: root s1 spawned minion s2 and s2 spawned s3 at depth 2, each minion
// prompted once, no end written for either. That Agent is then closed, which
// writes no end for a minion opened outside a run.
func crashedTree(t *testing.T, row string, st session.Store) {
	t.Helper()
	f := minionRoot(t, row, Options{ModelInfo: pricedInfo, Store: st, Logger: slog.New(slog.DiscardHandler)}, llmtest.Text("ok"))
	f.mu.Lock()
	f.scripts["s2"] = llmtest.NewScript(usageTurn("part", 2000, 200))
	f.scripts["s3"] = llmtest.NewScript(usageTurn("deep", 300, 30))
	f.mu.Unlock()
	f.rootPrompt(t, row)
	job := minionJob("read")
	ms2 := f.open(t, row, f.root, job, "s2")
	if err := f.a.writeSpawn(t.Context(), f.root, job, ms2); err != nil {
		t.Fatalf("[%s] s2's spawn entry: %v", row, err)
	}
	f.prompt(t, row, "s2")
	deep := minionJob("read")
	deep.Depth = 2
	ms3 := f.open(t, row, ms2, deep, "s3")
	if err := f.a.writeSpawn(t.Context(), ms2, deep, ms3); err != nil {
		t.Fatalf("[%s] s3's spawn entry in s2's file: %v", row, err)
	}
	f.prompt(t, row, "s3")
	if err := f.a.Close(); err != nil {
		t.Fatalf("[%s] close: %v", row, err)
	}
}

// endStatuses are the statuses of entries' ends of minion id, in order.
func endStatuses(entries []session.Entry, id string) []string {
	var out []string
	for _, e := range customs[minionEnd](entries, customMinionEnd) {
		if e.Session == id {
			out = append(out, e.Status)
		}
	}
	return out
}

// reportStatuses are the statuses of entries' reports of minion id, in order.
func reportStatuses(entries []session.Entry, id string) []string {
	var out []string
	for _, r := range customs[minionReport](entries, customMinionReport) {
		if r.Session == id {
			out = append(out, r.Status)
		}
	}
	return out
}

// abandonedIn says a's Agent.abandoned holds run id, read under a.mu.
func abandonedIn(a *Agent, id acp.SessionId) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.abandoned[id]
}

// oneInterrupted is the one-end list a reconcile leaves.
var oneInterrupted = []string{statusInterrupted}

// reconcileAfterCrash: the files a killed process left, root s1 with s2
// unended and s2's with s3 unended; a load writes nothing; the root's next
// live prompt ends s2 in s1's file and s3 in s2's, each interrupted
// (0089-MADR L10, E1, R67; the recursion is E3's).
func reconcileAfterCrash(t *testing.T) {
	st := newRollStore()
	crashedTree(t, "L10", st)
	before := map[string]int{"s1": len(storedEntries(t, st, "s1")), "s2": len(storedEntries(t, st, "s2"))}
	_, c := reopened(t, "L10", st, &syncBuffer{})
	loadRoot(t, "L10", c, rootCwd(t, st))
	for _, id := range []string{"s1", "s2"} {
		if got := len(storedEntries(t, st, id)); got != before[id] {
			t.Errorf("[L10,R67] the load wrote %d entries into %s's file, want none", got-before[id], id)
		}
	}
	if _, err := prompt(t, c, "s1", "next"); err != nil {
		t.Fatalf("[L10] the root's prompt: %v", err)
	}
	if got := endStatuses(storedEntries(t, st, "s1"), "s2"); !slices.Equal(got, oneInterrupted) {
		t.Errorf("[L10,E1] after the prompt the root's file holds the end(s) %q of s2, want one, interrupted", got)
	}
	if got := endStatuses(storedEntries(t, st, "s2"), "s3"); !slices.Equal(got, oneInterrupted) {
		t.Errorf("[L10,E3] after the prompt s2's file holds the end(s) %q of s3, want one, interrupted: the crash's depth-2 spawn reconciled too", got)
	}
}

// reconcileNoFile: a background spawn written as it was queued, never opened,
// so no file, when the process ended; the root's next live prompt ends it
// interrupted with a roll-up of nothing and an interrupted report, and warns
// of no unreadable file (0089-MADR E2, R415).
func reconcileNoFile(t *testing.T) {
	st := newRollStore()
	f := rollRoot(t, "E2", st, &syncBuffer{}, llmtest.Text("ok"))
	f.rootPrompt(t, "E2")
	if err := f.a.writeSpawnAt(t.Context(), f.root, bgJob(), "s2"); err != nil {
		t.Fatalf("[E2] s2's spawn entry: %v", err)
	}
	if err := f.a.Close(); err != nil {
		t.Fatalf("[E2] close: %v", err)
	}
	logs := &syncBuffer{}
	_, c := reopened(t, "E2", st, logs)
	loadRoot(t, "E2", c, rootCwd(t, st))
	if _, err := prompt(t, c, "s1", "next"); err != nil {
		t.Fatalf("[E2] the root's prompt: %v", err)
	}
	es := storedEntries(t, st, "s1")
	if got := endStatuses(es, "s2"); !slices.Equal(got, oneInterrupted) {
		t.Fatalf("[E2] the queued spawn s2 has the end(s) %q, want one, interrupted", got)
	}
	ups := rollUpsOf(es, "s2")
	if len(ups) != 1 || ups[0].Usage == nil || ups[0].Usage.Input != 0 || ups[0].Usage.Output != 0 {
		t.Errorf("[E2] the queued spawn s2 has %d roll-up(s), want one of nothing: %+v", len(ups), ups)
	}
	if got := reportStatuses(es, "s2"); !slices.Equal(got, oneInterrupted) {
		t.Errorf("[E2,R415] the queued spawn s2 has the report(s) %q, want one, interrupted", got)
	}
	if n := len(logLines(logs, "cannot be read")); n != 0 {
		t.Errorf("[E2,R415] %d warning(s) of an unreadable file for a spawn that never opened, want none:\n%s", n, logs.String())
	}
}

// reconcileDepthFirst: the crash's files; the root's next live prompt
// reconciles s3 into s2's file, its roll-up then its end, before it rolls s2
// up into the root's: s2's roll-up is not marked estimated and counts s3's
// roll-up, so it equals s2's file's totals after the reconcile (0089-MADR E3,
// E8, R378).
func reconcileDepthFirst(t *testing.T) {
	st := newRollStore()
	crashedTree(t, "E3", st)
	_, c := reopened(t, "E3", st, &syncBuffer{})
	loadRoot(t, "E3", c, rootCwd(t, st))
	if _, err := prompt(t, c, "s1", "next"); err != nil {
		t.Fatalf("[E3] the root's prompt: %v", err)
	}
	mine := storedEntries(t, st, "s2")
	roll, end := -1, -1
	for i, e := range mine {
		if m, ok := markOf(e); ok && m.Session == "s3" {
			roll = i
		}
		if e.Type == session.TypeCustom && e.CustomType == customMinionEnd && strings.Contains(string(e.Data), `"s3"`) {
			end = i
		}
	}
	if roll < 0 || end < 0 || roll > end {
		t.Fatalf("[E3,E8] s2's file holds s3's roll-up at %d and its end at %d, want both, the roll-up first", roll, end)
	}
	ups := rollUpsOf(storedEntries(t, st, "s1"), "s2")
	if len(ups) != 1 || ups[0].Usage == nil {
		t.Fatalf("[E3] the root's file holds %d roll-up(s) of s2, want one", len(ups))
	}
	if estimatedRoll(ups[0]) {
		t.Errorf("[E3] s2's roll-up is marked estimated: its depth-2 s3 was not reconciled into its file first")
	}
	if got, want := ups[0].Usage.Input, sessionTotals(mine).input; got != want {
		t.Errorf("[E3] s2's roll-up counts %d input tokens, want %d, its file's with s3's roll-up: s2 was rolled up before s3", got, want)
	}
}

// reconcileDepth1Locked: the crash's files on a session/jsonl store; the
// test holds s2's file's writer lock through Store.Open, as another process
// would. The root's next live prompt writes nothing for s2 or s3 and warns
// once, naming the holder's pid; with the lock released, the prompt after
// writes s3's end into s2's file, then s2's roll-up and end into the root's
// (0089-MADR BR129, E3).
func reconcileDepth1Locked(t *testing.T) {
	st := jsonl.New(t.TempDir(), jsonl.Options{})
	crashedTree(t, "BR129", st)
	logs := &syncBuffer{}
	_, c := reopened(t, "BR129", st, logs)
	loadRoot(t, "BR129", c, rootCwd(t, st))
	held, err := st.Open(t.Context(), "s2")
	if err != nil {
		t.Fatalf("[BR129] hold s2's file: %v", err)
	}
	var once sync.Once
	release := func() {
		once.Do(func() {
			if err := held.Close(); err != nil {
				t.Errorf("[BR129] release s2's file: %v", err)
			}
		})
	}
	t.Cleanup(release)
	if _, err := prompt(t, c, "s1", "next"); err != nil {
		t.Fatalf("[BR129] the root's prompt: %v", err)
	}
	if got, ups := endStatuses(storedEntries(t, st, "s1"), "s2"), rollUpsOf(storedEntries(t, st, "s1"), "s2"); len(got) != 0 || len(ups) != 0 {
		t.Errorf("[E3,BR129] s2 ended while its file was locked (end(s) %q, %d roll-up(s)); want unended until the lock is free", got, len(ups))
	}
	if got := endStatuses(storedEntries(t, st, "s2"), "s3"); len(got) != 0 {
		t.Errorf("[BR129] s3 has the end(s) %q in s2's locked file, want none", got)
	}
	if lines := logLines(logs, "locked by another holder"); len(lines) != 1 || !strings.Contains(lines[0], "pid=") {
		t.Errorf("[BR129] the warning(s) of the locked file %q, want one naming the holder's pid", lines)
	}
	release()
	if _, err := prompt(t, c, "s1", "again"); err != nil {
		t.Fatalf("[BR129] the root's second prompt: %v", err)
	}
	if got := endStatuses(storedEntries(t, st, "s2"), "s3"); !slices.Equal(got, oneInterrupted) {
		t.Errorf("[E3,BR129] with the lock free s2's file holds the end(s) %q of s3, want one, interrupted", got)
	}
	if got := endStatuses(storedEntries(t, st, "s1"), "s2"); !slices.Equal(got, oneInterrupted) {
		t.Errorf("[E3,BR129] with the lock free the root's file holds the end(s) %q of s2, want one, interrupted", got)
	}
	if ups := rollUpsOf(storedEntries(t, st, "s1"), "s2"); len(ups) != 1 || estimatedRoll(ups[0]) {
		t.Errorf("[E3,BR129] with the lock free the root's file holds %d roll-up(s) of s2, want one, not estimated", len(ups))
	}
}

// openFailStore is a rollStore whose Store.Open of the session failOpen names
// fails with an error that is not session.ErrLocked, once failOpen is set.
type openFailStore struct {
	*rollStore
	failOpen atomic.Pointer[session.ID]
}

func (s *openFailStore) Open(ctx context.Context, id session.ID) (session.Log, error) {
	if p := s.failOpen.Load(); p != nil && *p == id {
		return nil, errors.New("open refused")
	}
	return s.rollStore.Open(ctx, id)
}

// reconcileDepth1OpenFails: the crash's files; s2's file then refuses
// Store.Open with an error that is not session.ErrLocked. The root's next
// live prompt warns once that s2's file cannot be opened, writes nothing into
// it, and rolls s2 up from it as it stands, marked estimated since it still
// holds s3's unended spawn, then ends s2 interrupted: R378's mark where E3's
// depth-first writes could not be made (0089-MADR BR131, BR129, E3, R378).
func reconcileDepth1OpenFails(t *testing.T) {
	st := &openFailStore{rollStore: newRollStore()}
	crashedTree(t, "BR131", st)
	before := storedEntries(t, st, "s2")
	id := session.ID("s2")
	st.failOpen.Store(&id)
	logs := &syncBuffer{}
	_, c := reopened(t, "BR131", st, logs)
	loadRoot(t, "BR131", c, rootCwd(t, st))
	if _, err := prompt(t, c, "s1", "next"); err != nil {
		t.Fatalf("[BR131] the root's prompt: %v", err)
	}
	if got := len(storedEntries(t, st, "s2")); got != len(before) {
		t.Errorf("[BR131,BR129] the root's prompt wrote %d entries into s2's file, whose open failed; want none", got-len(before))
	}
	es := storedEntries(t, st, "s1")
	ups := rollUpsOf(es, "s2")
	if len(ups) != 1 || !estimatedRoll(ups[0]) {
		t.Errorf("[BR131,R378] the root's file holds %d roll-up(s) of s2 (estimated %v); want one, estimated: s2's file still holds s3's unended spawn",
			len(ups), len(ups) == 1 && estimatedRoll(ups[0]))
	}
	if got := endStatuses(es, "s2"); !slices.Equal(got, oneInterrupted) {
		t.Errorf("[BR131] the root's file holds the end(s) %q of s2, want one, interrupted", got)
	}
	if lines := logLines(logs, "cannot be opened"); len(lines) != 1 || !strings.Contains(lines[0], "session=s2") {
		t.Errorf("[BR129] the warning(s) of s2's unopenable file %q, want one naming s2", lines)
	}
}

// reconcileAbandoned: a background run s2 whose tool is deaf to its cancel is
// abandoned at its root's close's deadline; the root is loaded again while
// s2 still runs, and its prompt writes no end of s2 (L14). Let go, s2 ends
// its node, which takes its id out of Agent.abandoned (BR128), and the next
// prompt writes one end of s2, interrupted. Held is the variant
// held_after_own_close: s2, let go, is held at the hook afterEndWritten, its
// own close done and its node not yet ended; a prompt then writes no end
// either. In a testing/synctest bubble: the close's deadline is on the fake
// clock (0089-MADR L14, BR128, T10).
func reconcileAbandoned(t *testing.T, held bool) {
	synctest.Test(t, func(t *testing.T) {
		st := newRollStore()
		setCloseWait(t, 50*time.Millisecond)
		b := newBG(t, "L14", Options{Store: st}, llmtest.Text("ok"), llmtest.Text("again"), llmtest.Text("more"))
		b.hold.deaf = true
		var letTool sync.Once
		release := func() { letTool.Do(func() { close(b.hold.release) }) }
		t.Cleanup(release)
		atHook, letHook := make(chan struct{}), make(chan struct{})
		var letOnce sync.Once
		letHookOn := func() { letOnce.Do(func() { close(letHook) }) }
		t.Cleanup(letHookOn)
		if held {
			b.a.afterEndWritten = func(r *minionRun) { // set before the run starts
				if r.id == "s2" {
					close(atHook)
					<-letHook
				}
			}
		}
		b.minion("s2", llmtest.ToolCall("h1", "hold", `{}`), llmtest.Text("late"))
		run, err := (&minionTask{a: b.a, parent: b.root}).Start(t.Context(), holdJob(), nil)
		if err != nil {
			t.Fatalf("[L14] start: %v", err)
		}
		<-b.hold.entered
		closeReturns(t, "L14", b.closeAsync(t), "it waited for the deaf tool past its deadline")
		if !abandonedIn(b.a, "s2") {
			t.Fatal("[L14] s2 is not in Agent.abandoned after its root's close")
		}
		loadRoot(t, "L14", b.c, rootCwd(t, st))
		if _, err := prompt(t, b.c, "s1", "next"); err != nil {
			t.Fatalf("[L14] the reloaded root's prompt: %v", err)
		}
		if got := endStatuses(storedEntries(t, st, "s1"), "s2"); len(got) != 0 {
			t.Fatalf("[L14] the reloaded root's prompt wrote the end(s) %q of s2 while its abandoned run still runs, want none", got)
		}
		release()
		if held {
			waitClosed(t, "BR128", atHook, "s2, let go, never reached its tail's hook after its own close")
			if _, err := prompt(t, b.c, "s1", "again"); err != nil {
				t.Fatalf("[BR128] the reloaded root's second prompt: %v", err)
			}
			if got := endStatuses(storedEntries(t, st, "s1"), "s2"); len(got) != 0 {
				t.Fatalf("[L14,BR128] the reloaded root's prompt wrote the end(s) %q of s2 with its own close done and its node not ended, want none",
					got)
			}
			letHookOn()
		}
		<-run.Done()
		nodeEnded(t, "L14,BR128", b.root, "s2")
		synctest.Wait() // the run's whole tail is over
		if abandonedIn(b.a, "s2") {
			t.Errorf("[BR128] s2 is still in Agent.abandoned after its node ended")
		}
		if _, err := prompt(t, b.c, "s1", "more"); err != nil {
			t.Fatalf("[L14] the reloaded root's last prompt: %v", err)
		}
		if got := endStatuses(storedEntries(t, st, "s1"), "s2"); !slices.Equal(got, oneInterrupted) {
			t.Errorf("[L14,BR128] the abandoned run ended and the next prompt wrote the end(s) %q for it, want one, interrupted", got)
		}
	})
}
