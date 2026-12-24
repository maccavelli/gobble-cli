package acpserver

import (
	"bytes"
	"context"
	"maps"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	acp "github.com/maccavelli/acp-go-sdk2"

	"github.com/maccavelli/gobble-cli/acpext"
	"github.com/maccavelli/gobble-cli/jsonx"
	"github.com/maccavelli/gobble-cli/llm"
	"github.com/maccavelli/gobble-cli/llm/llmtest"
	"github.com/maccavelli/gobble-cli/session"
	"github.com/maccavelli/gobble-cli/session/jsonl"
	"github.com/maccavelli/gobble-cli/subagent"
)

// 0089 P4's tests: each run a node of its root's tree, minion sessions out of
// the Agent's sessions and found through the trees and the roots' holders
// (0089-MADR L8, L9, L25, T8, E6, BR33, BR38 to BR42, BR45, BR46), and pass
// 6's claims, spend and windows (BR50 to BR53), and pass 7's (BR50's wait,
// BR54). Every wait
// is on an event; a bound of the test's own only turns a defect's hang into a
// FAIL naming its row.

// liveMinion is a root whose background minion s2 is live: its session
// open and its turn's model call held until the returned release.
func liveMinion(t *testing.T, row string, opts Options) (*bgFixture, *minionRun, func()) {
	t.Helper()
	b := newBG(t, row, opts, llmtest.Text("ok"))
	s2 := b.minion("s2", llmtest.Text("found"))
	release := s2.holdCall(1)
	t.Cleanup(release)
	run := b.startRun(t, b.root, 1)
	waitClosed(t, row, s2.reached(1), "the minion's model call never began")
	return b, run, release
}

// endedMinion is a root whose foreground minion's run has ended, its session
// not closed (0089-MADR BR38): the minion's id.
func endedMinion(t *testing.T, row string) (*minionFixture, acp.SessionId) {
	t.Helper()
	f := minionRoot(t, row, Options{})
	run, err := (&minionTask{a: f.a, parent: f.root}).Start(t.Context(), minionJob("read"), nil)
	if err != nil {
		t.Fatalf("[%s] start: %v", row, err)
	}
	waitClosed(t, row, run.Done(), "the run never ended")
	id := acp.SessionId(run.Session())
	if f.session(id) == nil {
		t.Fatalf("[%s] the ended minion %s is not reachable", row, id)
	}
	return f, id
}

// extParams are each _gobble/ method's params for session id: those a method
// needs beyond its session, and nothing a refusal would read first.
func extParams(method string, id acp.SessionId) map[string]any {
	p := map[string]any{"sessionId": string(id)}
	switch method {
	case acpext.MethodSteer, acpext.MethodFollowUp:
		p["message"] = "look again"
	case acpext.MethodSetSteeringMode, acpext.MethodSetFollowUpMode:
		p["mode"] = queueAll
	case acpext.MethodSetSessionName:
		p["name"] = "x"
	case acpext.MethodFork:
		p["entryId"] = "x"
	case acpext.MethodSetAutoRetry, acpext.MethodSetAutoCompaction:
		p["enabled"] = false
	case acpext.MethodSetPersonality:
		p["name"] = "dry"
	}
	return p
}

// minionSessionMethods are the six session/* requests R148 refuses for a minion's
// id, each called on id.
func minionSessionMethods(ctx context.Context, c *acp.ClientSideConnection, cwd string, id acp.SessionId) map[string]func() error {
	return map[string]func() error{
		"session/prompt": func() error {
			_, err := c.Prompt(ctx, acp.PromptRequest{SessionId: id, Prompt: []acp.ContentBlock{acp.TextBlock("x")}})
			return err
		},
		"session/load": func() error {
			_, err := c.LoadSession(ctx, acp.LoadSessionRequest{SessionId: id, Cwd: cwd, McpServers: []acp.McpServer{}})
			return err
		},
		"session/resume": func() error {
			_, err := c.ResumeSession(ctx, acp.ResumeSessionRequest{SessionId: id, Cwd: cwd})
			return err
		},
		"session/set_mode": func() error {
			_, err := c.SetSessionMode(ctx, acp.SetSessionModeRequest{SessionId: id, ModeId: modePlan})
			return err
		},
		"session/set_config_option": func() error {
			_, err := c.SetSessionConfigOption(ctx, acp.SetSessionConfigOptionRequest{ValueId: &acp.SetSessionConfigOptionValueId{
				SessionId: id, ConfigId: configThinking, Value: "low"}})
			return err
		},
		"session/close": func() error {
			_, err := c.CloseSession(ctx, acp.CloseSessionRequest{SessionId: id})
			return err
		},
	}
}

// rootOnly are the five methods the scope table makes root-only (BR40).
var rootOnly = []string{acpext.MethodCompact, acpext.MethodSetSessionName, acpext.MethodSetAutoRetry,
	acpext.MethodSetAutoCompaction, acpext.MethodSetPersonality}

// queueGroup are the five queue methods (BR41).
var queueGroup = []string{acpext.MethodSteer, acpext.MethodFollowUp, acpext.MethodClearQueue,
	acpext.MethodSetSteeringMode, acpext.MethodSetFollowUpMode}

// TestMinionClientLimits_0089: a client request naming a minion's id
// (0089-MADR L8, L9, L25, BR38 to BR42, BR46).
func TestMinionClientLimits_0089(t *testing.T) {
	t.Run("live", clientLimitsLive)
	t.Run("unknown_id", func(t *testing.T) {
		t.Run("never_opened", clientLimitsNeverOpened)
		t.Run("closed", clientLimitsClosed)
	})
	t.Run("ended_reachable", clientLimitsEndedReachable)
	t.Run("queue_after_end", clientLimitsQueueAfterEnd)
	t.Run("queued_id", clientLimitsQueuedID)
}

// clientLimitsLive: on a live minion's id the six session/* of R148 are
// refused "a minion's session", the five root-only _gobble/* are refused with
// R431's text, the fifteen others are served but fork and clone, refused "in
// progress" while the run is live (T8), and session/cancel stops it (L8,
// BR42).
func clientLimitsLive(t *testing.T) {
	b, run, _ := liveMinion(t, "L8", Options{})
	ctx, c := t.Context(), b.c.Client
	for method, call := range minionSessionMethods(ctx, c, b.root.cwd, "s2") {
		code, reason := rpcRefusal(t, "L8", call())
		if code != -32602 || !strings.Contains(reason, "is a minion") {
			t.Errorf("[L8] %s on a live minion's id: %d %q, want -32602 naming it a minion", method, code, reason)
		}
	}
	for _, method := range slices.Sorted(maps.Keys(extensions)) {
		_, err := c.CallExtension(ctx, method, extParams(method, "s2"))
		switch {
		case slices.Contains(rootOnly, method):
			code, reason := rpcRefusal(t, "L8", err)
			if code != -32602 || !strings.Contains(reason, "session s2 is a minion: reach it through its parent") {
				t.Errorf("[L8,BR42] %s on a live minion: %d %q, want R431's refusal", method, code, reason)
			}
		case method == acpext.MethodFork || method == acpext.MethodClone:
			code, reason := rpcRefusal(t, "L8", err)
			if code != -32602 || !strings.Contains(reason, "whose run is in progress") {
				t.Errorf("[L8,T8] %s on a live minion: %d %q, want refused in progress", method, code, reason)
			}
		case err != nil:
			t.Errorf("[L8,BR42] %s on a live minion: %v, want it served", method, err)
		}
	}
	if s := b.session("s2"); s == nil || s.queue.pending() == 0 {
		t.Errorf("[L8] the live minion's queue holds nothing after steer and follow_up were served: live %v", s != nil)
	}
	mustExt(t, b.c, acpext.MethodClearQueue, map[string]any{"sessionId": "s2"}) // nothing left for its turn to read
	if err := c.Cancel(ctx, acp.CancelNotification{SessionId: "s2"}); err != nil {
		t.Fatalf("[L8] session/cancel of the minion: %v", err)
	}
	waitClosed(t, "L8", run.Done(), "session/cancel of a live minion's id did not stop it")
	if o := run.Outcome(); o.Status != statusCancelled {
		t.Errorf("[L8] the cancelled minion's outcome %+v, want cancelled", o)
	}
}

// unknownRefused asserts that a request naming id is refused -32602 "unknown
// session" (L9).
func unknownRefused(t *testing.T, row string, f *minionFixture, id acp.SessionId) {
	t.Helper()
	_, err := f.c.Client.CallExtension(t.Context(), acpext.MethodGetState, map[string]any{"sessionId": string(id)})
	if code, reason := rpcRefusal(t, row, err); code != -32602 || !strings.Contains(reason, "unknown session") {
		t.Errorf("[%s] _gobble/get_state of %s: %d %q, want -32602 unknown session", row, id, code, reason)
	}
	_, err = f.c.Client.Prompt(t.Context(), acp.PromptRequest{SessionId: id, Prompt: []acp.ContentBlock{acp.TextBlock("x")}})
	if code, reason := rpcRefusal(t, row, err); code != -32602 || !strings.Contains(reason, "unknown session") {
		t.Errorf("[%s] session/prompt of %s: %d %q, want -32602 unknown session", row, id, code, reason)
	}
}

// clientLimitsNeverOpened: an id no session and no tree ever held (L9).
func clientLimitsNeverOpened(t *testing.T) {
	f := startMinions(t, "L9", Options{}, acp.ClientCapabilities{}, acp.NewSessionRequest{})
	f.open(t, "L9", f.root, minionJob("read"), "m1") // the root's holder and tree exist
	unknownRefused(t, "L9", f, "m9")
}

// clientLimitsClosed: a minion closed is unknown (L9, BR38); restated by
// 0089-MADR BR61d (2), its closer is its root's session/close (BR55).
func clientLimitsClosed(t *testing.T) {
	f := startMinions(t, "L9", Options{}, acp.ClientCapabilities{}, acp.NewSessionRequest{})
	f.open(t, "L9", f.root, minionJob("read"), "m1")
	if _, err := f.c.Client.CallExtension(t.Context(), acpext.MethodGetState, map[string]any{"sessionId": "m1"}); err != nil {
		t.Fatalf("[L9] _gobble/get_state of the open minion: %v, want it served before its close", err)
	}
	if _, err := f.c.Client.CloseSession(t.Context(), acp.CloseSessionRequest{SessionId: f.root.id}); err != nil {
		t.Fatalf("[L9] close m1's root: %v", err)
	}
	setCleared(t, "L9,BR55", f.a, f.root) // 0089-MADR BR74
	unknownRefused(t, "L9", f, "m1")
}

// clientLimitsEndedReachable: a minion whose run has ended, not closed, is
// reachable through its root's holder (BR38).
func clientLimitsEndedReachable(t *testing.T) {
	f, id := endedMinion(t, "BR38")
	for _, method := range []string{acpext.MethodGetState, acpext.MethodClone} {
		if _, err := f.c.Client.CallExtension(t.Context(), method, extParams(method, id)); err != nil {
			t.Errorf("[BR38] %s of the ended minion %s: %v, want it served", method, id, err)
		}
	}
}

// clientLimitsQueueAfterEnd: the queue group is refused on a minion whose run
// has ended, its queue unchanged (BR41).
func clientLimitsQueueAfterEnd(t *testing.T) {
	f, id := endedMinion(t, "BR41")
	want := "session " + string(id) + " is a minion whose run has ended: nothing would read its queue"
	for _, method := range queueGroup {
		_, err := f.c.Client.CallExtension(t.Context(), method, extParams(method, id))
		if code, reason := rpcRefusal(t, "BR41", err); code != -32602 || !strings.Contains(reason, want) {
			t.Errorf("[BR41] %s on the ended minion: %d %q, want -32602 %q", method, code, reason, want)
		}
	}
	if s := f.session(id); s == nil || s.queue.pending() != 0 {
		t.Errorf("[BR41] the ended minion's queue changed")
	}
}

// stopRecord is one stop the tree's onStop hook saw.
type stopRecord struct {
	id     string
	cause  subagent.Cause
	closed bool
}

// stopLog records the tree's stops (0089-MADR BR35's seam).
type stopLog struct {
	mu    sync.Mutex
	stops []stopRecord
}

func (l *stopLog) hooks() *subagent.Hooks {
	return &subagent.Hooks{OnStop: func(id string, c subagent.Cause, closed bool) {
		l.mu.Lock()
		defer l.mu.Unlock()
		l.stops = append(l.stops, stopRecord{id, c, closed})
	}}
}

func (l *stopLog) all() []stopRecord {
	l.mu.Lock()
	defer l.mu.Unlock()
	return slices.Clone(l.stops)
}

// clientLimitsQueuedID: an id whose run is queued, with a node and no
// session (L25, BR46).
func clientLimitsQueuedID(t *testing.T) {
	stops := &stopLog{}
	// The hooks are passed before the root opens (0089-MADR BR61a's
	// 2026-12-23 amendment).
	b := newBG(t, "L25", Options{Subagents: SubagentLimits{MaxConcurrent: 1}, treeHooks: stops.hooks()}, llmtest.Text("ok"))
	s2 := b.minion("s2", llmtest.Text("found"))
	t.Cleanup(s2.holdCall(1))
	first := b.startRun(t, b.root, 1)
	waitClosed(t, "L25", s2.reached(1), "the running minion's model call never began")
	queued := b.startRun(t, b.root, 1) // queued behind s2
	qid := queued.id
	if n, ok := b.root.runs.Lookup(string(qid)); !ok || n.State != subagent.Queued {
		t.Fatalf("[L25] s3's node %+v (held %v), want it Queued", n, ok)
	}
	ctx, c := t.Context(), b.c.Client
	t.Run("r148_method", func(t *testing.T) {
		_, err := c.Prompt(ctx, acp.PromptRequest{SessionId: qid, Prompt: []acp.ContentBlock{acp.TextBlock("x")}})
		if code, reason := rpcRefusal(t, "L25", err); code != -32602 || !strings.Contains(reason, "is a minion") {
			t.Errorf("[L25] session/prompt of a queued minion's id: %d %q, want -32602 naming it a minion", code, reason)
		}
	})
	t.Run("get_session_stats", func(t *testing.T) {
		_, err := c.CallExtension(ctx, acpext.MethodGetSessionStats, map[string]any{"sessionId": string(qid)})
		if code, reason := rpcRefusal(t, "L25", err); code != -32602 || !strings.Contains(reason, "the minion has not started") {
			t.Errorf("[L25] _gobble/get_session_stats of a queued minion's id: %d %q, want -32602 the minion has not started", code, reason)
		}
	})
	t.Run("session_load", func(t *testing.T) {
		_, err := c.LoadSession(ctx, acp.LoadSessionRequest{SessionId: qid, Cwd: b.root.cwd, McpServers: []acp.McpServer{}})
		if code, reason := rpcRefusal(t, "L25", err); code != -32602 || !strings.Contains(reason, "is a minion") {
			t.Errorf("[L25] session/load of a queued minion's id: %d %q, want -32602 naming it a minion", code, reason)
		}
		if b.session(qid) != nil {
			t.Error("[L25] session/load opened a session with a queued minion's id")
		}
	})
	t.Run("session_cancel", func(t *testing.T) {
		if err := c.Cancel(ctx, acp.CancelNotification{SessionId: qid}); err != nil {
			t.Fatalf("[BR46] session/cancel of the queued minion: %v", err)
		}
		waitClosed(t, "BR46", queued.Done(), "session/cancel of a queued minion's id did not stop it")
		if got := stops.all(); !slices.Equal(got, []stopRecord{{string(qid), subagent.CauseUser, true}}) {
			t.Errorf("[BR46] onStop recorded %+v, want only s3's signal closed with CauseUser", got)
		}
		if o := queued.Outcome(); o.Status != statusCancelled {
			t.Errorf("[BR46] the queued minion's outcome %+v, want cancelled (B2)", o)
		}
		if ends, _, rolls := b.countsOf(string(qid)); ends != 1 || rolls != 1 || b.ends()[string(qid)] != string(statusCancelled) {
			t.Errorf("[BR46] s3: %d end(s) %v, %d roll-up(s); want one end cancelled and one roll-up (B2)", ends, b.ends(), rolls)
		}
		if ups := rollUpsOf(b.root.log.Entries(), string(qid)); len(ups) != 1 || ups[0].Usage == nil || ups[0].Usage.TotalTokens != 0 {
			t.Errorf("[BR46] s3's roll-up %+v, want one roll-up of nothing (B2)", ups)
		}
		if _, _, _, err := b.a.store.Read(ctx, session.ID(qid)); err == nil || b.session(qid) != nil {
			t.Errorf("[BR46] the cancelled queued minion has a file (%v) or a session; want neither (B2)", err)
		}
		if n, ok := b.root.runs.Lookup("s2"); !ok || n.Stopping || chanClosed(first.Done()) {
			t.Errorf("[BR46] the running minion s2 was touched: node %+v (held %v), done %v", n, ok, chanClosed(first.Done()))
		}
	})
}

// TestExtensionScopes_0089: one table of the twenty _gobble/* methods'
// scopes, which extSession reads (0089-MADR BR39, BR40).
func TestExtensionScopes_0089(t *testing.T) {
	t.Run("covers_every_method", func(t *testing.T) {
		if got, want := slices.Sorted(maps.Keys(extScopes)), slices.Sorted(maps.Keys(extensions)); !slices.Equal(got, want) {
			t.Errorf("[BR39] extScopes' methods %q, want extensions' %q", got, want)
		}
	})
	t.Run("as_ruled", func(t *testing.T) {
		for method := range extensions {
			want := scopeRootOrMinion
			if slices.Contains(rootOnly, method) {
				want = scopeRootOnly
			}
			if got, ok := extScopes[method]; !ok || got != want {
				t.Errorf("[BR40] %s's scope %v (listed %v), want %v", method, got, ok, want)
			}
		}
	})
}

// TestMinionFork_0089: a fork or clone of a minion whose run is live is
// refused, read from the tree; once the run ends it is served (0089-MADR T8).
func TestMinionFork_0089(t *testing.T) {
	t.Run("refused_while_running", func(t *testing.T) {
		b, run, release := liveMinion(t, "T8", Options{})
		for _, method := range []string{acpext.MethodFork, acpext.MethodClone} {
			_, err := b.c.Client.CallExtension(t.Context(), method, extParams(method, "s2"))
			if code, reason := rpcRefusal(t, "T8", err); code != -32602 || !strings.Contains(reason, "whose run is in progress") {
				t.Errorf("[T8] %s of a running minion: %d %q, want -32602 in progress", method, code, reason)
			}
		}
		release()
		waitClosed(t, "T8", run.Done(), "the run never ended")
		b.untracked(t, "s2")
		if _, err := b.c.Client.CallExtension(t.Context(), acpext.MethodClone, extParams(acpext.MethodClone, "s2")); err != nil {
			t.Errorf("[T8] _gobble/clone of the minion once its run ended: %v, want it served", err)
		}
	})
}

// TestMinionUsageLine_0089: a run's state in /usage is read from the tree
// (0089-MADR E6, BR34, BR37, BR45).
func TestMinionUsageLine_0089(t *testing.T) {
	// A run held at its Ending entry, before its end's writes, is stopping.
	t.Run("stopping_from_tree", func(t *testing.T) {
		b := newBG(t, "E6", Options{}, llmtest.Text("ok"))
		b.minion("s2", llmtest.Text("found it"))
		hold, inHook := make(chan struct{}), make(chan struct{})
		var once, closeHold sync.Once
		b.a.beforeMinionEnd = func(*minionRun) { once.Do(func() { close(inHook) }); <-hold }
		t.Cleanup(func() { closeHold.Do(func() { close(hold) }) })
		b.startRun(t, b.root, 1)
		waitClosed(t, "E6", inHook, "the run never reached its Ending entry")
		if n, ok := b.root.runs.Lookup("s2"); !ok || n.State != subagent.Ending {
			t.Errorf("[E6] s2's node %+v (held %v), want it in Ending", n, ok)
		}
		text, _ := usageExtText(t, b)
		if l := lineOf(blockOf(text), "s2"); !strings.Contains(l, statusStopping) {
			t.Errorf("[E6] the run held in Ending before its end's writes shows %q, want stopping", l)
		}
		closeHold.Do(func() { close(hold) })
		b.untracked(t, "s2")
	})
	// A run past its end's write shows its end's status, its node still in
	// Ending in the window before its End and its untrack (BR45).
	t.Run("end_written_shows_status", func(t *testing.T) {
		b := newBG(t, "BR45", Options{}, llmtest.Text("ok"))
		b.minion("s2", llmtest.Text("found it"))
		hold, inHook := make(chan struct{}), make(chan struct{})
		var once, closeHold sync.Once
		b.a.afterEndWritten = func(*minionRun) { once.Do(func() { close(inHook) }); <-hold }
		t.Cleanup(func() { closeHold.Do(func() { close(hold) }) })
		b.startRun(t, b.root, 1)
		waitClosed(t, "BR45", inHook, "the run never reached the window after its end")
		if n, ok := b.root.runs.Lookup("s2"); !ok || n.State != subagent.Ending {
			t.Errorf("[BR45] s2's node %+v (held %v), want it found in Ending after its end's write", n, ok)
		}
		text, _ := usageExtText(t, b)
		if l := lineOf(blockOf(text), "s2"); !strings.Contains(l, "  completed  ") {
			t.Errorf("[BR45] the run past its end's write shows %q, want completed", l)
		}
		closeHold.Do(func() { close(hold) })
		b.untracked(t, "s2")
	})
}

// TestMinionStandIn_0089: a stand-in node, which has no run binding, is no
// run of a root's close (0089-MADR BR43, its 2026-12-22 note on C15).
func TestMinionStandIn_0089(t *testing.T) {
	// A root closed while its depth-1 minion's stand-in is live, with an hour
	// of closeWait: nothing waits for the stand-in, and no end is written for
	// its id.
	t.Run("close_sweeps_no_stand_in", func(t *testing.T) {
		old := closeWait
		closeWait = time.Hour
		t.Cleanup(func() { closeWait = old })
		f := startMinions(t, "BR43", Options{}, acp.ClientCapabilities{}, acp.NewSessionRequest{})
		m1 := f.open(t, "BR43", f.root, minionJob("read"), "m1")
		f.standIn(t, "BR43", m1)
		if _, live := f.root.runs.Lookup("m1"); !live {
			t.Fatal("[BR43] the stand-in for m1 is not live before the root's close")
		}
		closed := make(chan error, 1)
		go func() {
			_, err := f.c.Client.CloseSession(context.WithoutCancel(t.Context()), acp.CloseSessionRequest{SessionId: f.root.id})
			closed <- err
		}()
		select {
		case err := <-closed:
			if err != nil {
				t.Fatalf("[BR43] the root's close: %v", err)
			}
		case <-time.After(defectBound):
			t.Fatalf("[BR43] the root's close with a live stand-in did not return within %v under a closeWait of %v: it waited for the stand-in",
				defectBound, closeWait)
		}
		for _, e := range customs[minionEnd](f.root.log.Entries(), customMinionEnd) {
			if e.Session == "m1" {
				t.Errorf("[BR43] the root's close wrote an end for the stand-in's id m1: %+v", e)
			}
		}
	})
}

// TestMinionEndGap_0089: a start in the window between a background run's
// Done and its node's Tree.End, at a level of one: the ended run's place is
// held until its Tree.End, so the start is queued, or refused when the
// level's queue is full (0089-MADR BR52; BR34, BR45, A3, A14).
func TestMinionEndGap_0089(t *testing.T) {
	t.Run("start_queued", endGapStartQueued)
	t.Run("start_refused_queue_full", endGapStartRefused)
}

// inGap holds minion s2's background run of b at hook afterEndWritten and
// returns it once it is there: its Done closed, its node in Ending.
func inGap(t *testing.T, row string, b *bgFixture, start func() *minionRun) (*minionRun, func()) {
	t.Helper()
	hold, inHook := make(chan struct{}), make(chan struct{})
	var once, closeHold sync.Once
	b.a.afterEndWritten = func(r *minionRun) {
		if r.id == "s2" {
			once.Do(func() { close(inHook) })
			<-hold
		}
	}
	release := func() { closeHold.Do(func() { close(hold) }) }
	t.Cleanup(release)
	run := start()
	waitClosed(t, row, inHook, "s2 never reached the window after its end")
	if !chanClosed(run.Done()) {
		t.Fatalf("[%s] s2's Done is open at hook afterEndWritten, want it closed before its Tree.End", row)
	}
	if n, ok := b.root.runs.Lookup("s2"); !ok || n.State != subagent.Ending {
		t.Fatalf("[%s] s2's node %+v (held %v) at hook afterEndWritten, want it in Ending", row, n, ok)
	}
	return run, release
}

// endGapStartQueued: s2 in the window, a start is queued behind its held
// place, makes no model call, and starts once s2's node has ended.
func endGapStartQueued(t *testing.T) {
	b := newBG(t, "BR52", Options{Subagents: SubagentLimits{MaxConcurrent: 1}}, llmtest.Text("ok"))
	b.minion("s2", llmtest.Text("found"))
	_, release := inGap(t, "BR52", b, func() *minionRun { return b.startRun(t, b.root, 1) })
	next := b.startRun(t, b.root, 1)
	id := string(next.id)
	if n, ok := b.root.runs.Lookup(id); !ok || n.State != subagent.Queued {
		t.Errorf("[BR52,BR34] the start in the window: %s's node %+v (held %v), want it Queued behind s2's held place", id, n, ok)
	}
	if held := heldIDs(b.root, id); !slices.Equal(held, []string{"s2", id}) {
		t.Errorf("[BR52,A14] the tree holds %v in the window, want s2 (Ending) and %s (Queued)", held, id)
	}
	if got := len(b.probeOf(id).Requests()); got != 0 {
		t.Errorf("[BR52,BR34] %s made %d model call(s) while s2's place was held, want none", id, got)
	}
	release()
	waitClosed(t, "BR52", next.Done(), "the queued start never ran once s2's node ended")
	if o := next.Outcome(); o.Status != "completed" {
		t.Errorf("[BR52] %s's outcome %+v, want completed once it had s2's place", id, o)
	}
}

// endGapStartRefused: s2 in the window with s3 queued behind it, a start is
// refused with A3's text: the level's one slot and its one queue place are
// both held. Once s2's node ends, s3 runs.
func endGapStartRefused(t *testing.T) {
	b := newBG(t, "BR52", Options{Subagents: SubagentLimits{MaxConcurrent: 1}}, llmtest.Text("ok"))
	s2 := b.minion("s2", llmtest.Text("found"))
	letS2 := s2.holdCall(1)
	t.Cleanup(letS2)
	var queued *minionRun
	_, release := inGap(t, "BR52", b, func() *minionRun {
		run := b.startRun(t, b.root, 1)
		<-s2.reached(1)
		queued = b.startRun(t, b.root, 1) // queued behind s2's running turn
		if n, ok := b.root.runs.Lookup(string(queued.id)); !ok || n.State != subagent.Queued {
			t.Fatalf("[BR52] %s's node %+v (held %v), want it Queued behind s2", queued.id, n, ok)
		}
		letS2()
		return run
	})
	job := bgJob()
	job.ParentCall = ""
	_, err := (&minionTask{a: b.a, parent: b.root}).Start(t.Context(), job, nil)
	if err == nil || !strings.Contains(err.Error(), "Minion limit reached: 1 running and 1 waiting") {
		t.Errorf("[BR52,A3] a start in the window with the queue full gave %v, want R140's refusal", err)
	}
	release()
	waitClosed(t, "BR52", queued.Done(), "the queued run never ran once s2's node ended")
	if o := queued.Outcome(); o.Status != "completed" {
		t.Errorf("[BR52] %s's outcome %+v, want completed", queued.id, o)
	}
}

// TestMinionCloseClaims_0089: what a root's close claims (0089-MADR BR51,
// BR53; R137, R416).
func TestMinionCloseClaims_0089(t *testing.T) {
	t.Run("foreground_opening", closeClaimsForegroundOpening)
	t.Run("spawn_fails_in_close", func(t *testing.T) {
		t.Run("background", closeClaimsSpawnFails(true))
		t.Run("foreground", closeClaimsSpawnFails(false))
	})
	t.Run("spawn_held_past_deadline", func(t *testing.T) {
		t.Run("background", closeClaimsSpawnHeld(true))
		t.Run("foreground", closeClaimsSpawnHeld(false))
		t.Run("background_released", closeClaimsSpawnReleased(true))
		t.Run("foreground_released", closeClaimsSpawnReleased(false))
	})
	t.Run("start_window", closeClaimsStartWindow)
	t.Run("start_window_parent_call", closeClaimsStartWindowParentCall)
}

// closeClaimsStartWindowParentCall: BR54's window with the parent's call held
// (0089-MADR BR59): a root turn in flight whose background minion call c1
// starts a run held at the tree hook AfterCommit; the root's close, its
// closeWait past, sweeps the run and returns. Let go, the start returns the
// run, which sees its stop's cause and ends without opening (L11); the seal
// refuses its report's append and the report is delivered from memory (B19,
// BR29); its own end completes c1 on the root's turn's updates (R91, restated
// by BR69 to the turn side: c1 no longer held) and finishes its ticket (R425:
// none outstanding, its one report pending).
func closeClaimsStartWindowParentCall(t *testing.T) {
	entered, letGo := make(chan struct{}), make(chan struct{})
	var once, letOnce sync.Once
	let := func() { letOnce.Do(func() { close(letGo) }) }
	b := newBG(t, "BR59", Options{treeHooks: &subagent.Hooks{AfterCommit: func(string) {
		once.Do(func() {
			close(entered)
			<-letGo
		})
	}}}, bgCall("c1"), llmtest.Text("ok"))
	setCloseWait(t, 1)
	t.Cleanup(let)
	b.minion("s2", llmtest.Text("must not run"))
	done := b.promptAsync(t, "go")
	waitClosed(t, "BR59", entered, "the minion call's start never reached hook AfterCommit")
	closeReturns(t, "BR59", b.closeAsync(t), "it waited for the run held in its start")
	setCloseWait(t, time.Hour) // the turn's expiry, made at the run's start, does not claim it
	let()
	select {
	case <-done:
	case <-time.After(defectBound):
		t.Fatal("[BR59] the root's prompt never answered once the start was let go")
	}
	nodeEnded(t, "BR59", b.root, "s2")
	if n := len(b.probeOf("s2").Requests()); n != 0 {
		t.Errorf("[BR59,L11] the run stopped in its start made %d model call(s), want none: it never opens", n)
	}
	if _, reports, _ := b.countsOf("s2"); reports != 0 {
		t.Errorf("[BR59] the sealed root's file holds %d report(s) of the run, want none: delivered from memory", reports)
	}
	// BR69: the root's turn, cancelled by the close (L18), may answer before the
	// run's own end, so the client's final update of c1 is not asserted; the
	// completion the run's own end makes on the turn's updates is.
	out := b.a.outOf(b.root)
	if out == nil {
		t.Fatal("[BR59,R91] the root's turn has no updates once the run's node has ended")
	}
	if !out.isSealed() {
		t.Errorf("[BR59,ACP-22] the root's turn's updates are not sealed once the turn has answered and the run's node has ended")
	}
	if out.isHeld("c1") {
		t.Errorf("[BR59,R91] the minion call c1 is still held on the turn's updates once the run's node has ended, want it completed by the run's own end")
	}
	if outstanding, pending := b.root.inbox.Outstanding(), b.root.inbox.Pending(); outstanding != 0 || pending != 1 {
		t.Errorf("[BR59,R425] the root's inbox has %d ticket(s) outstanding and %d report(s) pending; want none outstanding and the run's one report pending",
			outstanding, pending)
	}
}

// openHoldStore is a rollStore whose Create of the log of id waits, deaf to
// its context, until release closes: a minion's open held (0089-MADR BR51).
type openHoldStore struct {
	*rollStore
	id               session.ID
	entered, release chan struct{}
	once             sync.Once
}

func (s *openHoldStore) Create(ctx context.Context, h session.Header) (session.Log, error) {
	if h.ID == s.id {
		s.once.Do(func() { close(s.entered) })
		<-s.release
	}
	return s.rollStore.Create(ctx, h)
}

// closeAsync sends the root's close on a goroutine of its own; its answer
// arrives on the returned channel.
func (b *bgFixture) closeAsync(t *testing.T) <-chan error {
	t.Helper()
	done := make(chan error, 1)
	go func() {
		_, err := b.c.Client.CloseSession(context.WithoutCancel(t.Context()), acp.CloseSessionRequest{SessionId: b.root.id})
		done <- err
	}()
	return done
}

// closeReturns waits up to the file's defectBound for the close's answer.
func closeReturns(t *testing.T, row string, done <-chan error, why string) {
	t.Helper()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("[%s] the root's close: %v", row, err)
		}
	case <-time.After(defectBound):
		t.Fatalf("[%s] the root's close did not return within %v under a closeWait of %v: %s", row, defectBound, closeWait, why)
	}
}

// closeClaimsForegroundOpening: restated by 0089-MADR BR57 onto W1 and K6: a
// foreground run whose open is held, deaf, at the close's deadline is
// abandoned, not claimed: the close, its closeWait past, returns while the
// open is held; the root's file holds no end and no roll-up of the run at its
// return, and none once the open is let go and the run's Done has closed.
func closeClaimsForegroundOpening(t *testing.T) {
	st := &openHoldStore{rollStore: newRollStore(), id: "s2", entered: make(chan struct{}), release: make(chan struct{})}
	var letGo sync.Once
	open := func() { letGo.Do(func() { close(st.release) }) }
	t.Cleanup(open)
	b := newBG(t, "W1", Options{Store: st}, llmtest.Text("ok"))
	setCloseWait(t, 1) // the close's deadline is past when it is sent
	run := spawnMinion(t, "W1", b.minionFixture, b.root, minionJob("read"))
	if run.Session() != "s2" {
		t.Fatalf("[W1] the foreground run took id %s, want s2", run.Session())
	}
	waitClosed(t, "W1", st.entered, "the foreground run's open never began")
	closeReturns(t, "W1,K6", b.closeAsync(t), "it waited for the opening run")
	if ends, reports, rolls := b.countsOf("s2"); ends+reports+rolls != 0 {
		t.Errorf("[W1,K6] at the close's answer the root's file holds %d end(s), %d report(s), %d roll-up(s) of the opening run, want none",
			ends, reports, rolls)
	}
	open()
	waitRun(t, "W1", run)
	nodeEnded(t, "W1,BR72", b.root, run.Session()) // the run's tail, which reads closeWait (BR72)
	if ends, reports, rolls := b.countsOf("s2"); ends+reports+rolls != 0 {
		t.Errorf("[W1,E9] once the run ended the sealed root's file holds %d end(s), %d report(s), %d roll-up(s) of it, want none",
			ends, reports, rolls)
	}
}

// spawnHold arms st to hold the next spawn entry's append until the returned
// release, then fail it: entered closes when the append is held (0089-MADR
// BR53).
type spawnHold struct {
	entered, release chan struct{}
	id               string
	letGo            sync.Once
}

// let lets the held append go, once.
func (h *spawnHold) let() { h.letGo.Do(func() { close(h.release) }) }

func holdSpawn(t *testing.T, b *bgFixture, st *rollStore) *spawnHold {
	t.Helper()
	h := &spawnHold{entered: make(chan struct{}), release: make(chan struct{})}
	var once sync.Once
	t.Cleanup(h.let)
	spawn := func(e session.Entry) bool {
		var sp minionSpawn
		return e.CustomType == customMinion && jsonx.Unmarshal(e.Data, &sp) == nil && sp.Session != ""
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	st.before = func(e session.Entry) {
		if !spawn(e) {
			return
		}
		once.Do(func() {
			var sp minionSpawn
			_ = jsonx.Unmarshal(e.Data, &sp)
			h.id = sp.Session
			close(h.entered)
		})
		<-h.release
	}
	st.failAppend = spawn
	return h
}

// startAsync starts job under the root on a goroutine of its own; its error
// arrives on the returned channel.
func (b *bgFixture) startAsync(t *testing.T, job subagent.Job) <-chan error {
	t.Helper()
	out := make(chan error, 1)
	go func() {
		_, err := (&minionTask{a: b.a, parent: b.root}).Start(context.WithoutCancel(t.Context()), job, nil)
		out <- err
	}()
	return out
}

// jobOf is a background or a foreground job of the general agent.
func jobOf(background bool) subagent.Job {
	if background {
		job := bgJob()
		job.ParentCall = ""
		return job
	}
	return minionJob("read")
}

// nothingOf asserts the root's file holds no report, roll-up or end of id and
// its inbox no ticket or report (0089-MADR BR53, A9).
func nothingOf(t *testing.T, row string, b *bgFixture, id string) {
	t.Helper()
	if ends, reports, rolls := b.countsOf(id); ends+reports+rolls != 0 {
		t.Errorf("[%s] the root's file holds %d end(s), %d report(s), %d roll-up(s) of %s, whose spawn was never written; want none",
			row, ends, reports, rolls, id)
	}
	if out, pending := b.root.inbox.Outstanding(), b.root.inbox.Pending(); out != 0 || pending != 0 {
		t.Errorf("[%s] the root's inbox: %d outstanding, %d pending, want none", row, out, pending)
	}
}

// closeClaimsSpawnFails: a root's close whose sweep takes a run while its
// spawn's append is held; the append then fails: the start fails with the
// append's error alone, the close, its closeWait an hour, returns at once,
// and nothing of the run is written (0089-MADR BR53, A9). Restated by BR57:
// the leg waits for the run's stop at the tree hook OnStop, passed before the
// root opens, in place of the holder's question-stop channel.
func closeClaimsSpawnFails(background bool) func(*testing.T) {
	return func(t *testing.T) {
		st := newRollStore()
		stopped := make(chan struct{})
		var once sync.Once
		hooks := &subagent.Hooks{OnStop: func(string, subagent.Cause, bool) { once.Do(func() { close(stopped) }) }}
		b := newBG(t, "BR53", Options{Store: st, treeHooks: hooks}, llmtest.Text("ok"))
		setCloseWait(t, time.Hour)
		h := holdSpawn(t, b, st)
		started := b.startAsync(t, jobOf(background))
		waitClosed(t, "BR53", h.entered, "the spawn's append was never held")
		closing := b.closeAsync(t)
		waitClosed(t, "BR53", stopped, "the close's shutdown never stopped the run whose spawn is held")
		h.let()
		if err := <-started; err == nil || !strings.Contains(err.Error(), "append refused") {
			t.Errorf("[BR53,A9] the start = %v, want the append's error", err)
		}
		closeReturns(t, "BR53", closing, "it waited for the run whose spawn failed")
		nothingOf(t, "BR53", b, h.id)
	}
}

// closeClaimsSpawnHeld: the close's deadline passes while the spawn's append
// is still held: the close returns while it is held, having written nothing
// of the run; the append then fails and the start fails with its error
// (0089-MADR BR53).
func closeClaimsSpawnHeld(background bool) func(*testing.T) {
	return func(t *testing.T) {
		st := newRollStore()
		b := newBG(t, "BR53", Options{Store: st}, llmtest.Text("ok"))
		setCloseWait(t, 1)
		h := holdSpawn(t, b, st)
		started := b.startAsync(t, jobOf(background))
		waitClosed(t, "BR53", h.entered, "the spawn's append was never held")
		closeReturns(t, "BR53", b.closeAsync(t), "the spawn's append is held, and it waited for it")
		nothingOf(t, "BR53", b, h.id)
		h.let()
		if err := <-started; err == nil || !strings.Contains(err.Error(), "append refused") {
			t.Errorf("[BR53,A9] the start = %v, want the append's error", err)
		}
		nothingOf(t, "BR53", b, h.id)
	}
}

// heldSpawnStore is a session/jsonl store whose logs hold the first spawn
// entry's append in a session.Log wrapper of the test's: after the seal's
// check (liveSession.appendEntry) and before fileLog.Append (0089-MADR BR60).
type heldSpawnStore struct {
	session.Store
	h    *spawnHold
	once sync.Once
}

func (s *heldSpawnStore) wrap(l session.Log, err error) (session.Log, error) {
	if err != nil {
		return nil, err
	}
	return &heldSpawnLog{Log: l, s: s}, nil
}

func (s *heldSpawnStore) Create(ctx context.Context, h session.Header) (session.Log, error) {
	return s.wrap(s.Store.Create(ctx, h))
}

func (s *heldSpawnStore) Open(ctx context.Context, id session.ID) (session.Log, error) {
	return s.wrap(s.Store.Open(ctx, id))
}

// heldSpawnLog holds the store's first spawn append until its hold is let go,
// then appends it to the file's log; its close is the file log's, its
// deadline kept (BR62).
type heldSpawnLog struct {
	session.Log
	s *heldSpawnStore
}

func (l *heldSpawnLog) Append(ctx context.Context, e session.Entry) error {
	var sp minionSpawn
	if e.CustomType == customMinion && jsonx.Unmarshal(e.Data, &sp) == nil && sp.Session != "" {
		l.s.once.Do(func() {
			l.s.h.id = sp.Session
			close(l.s.h.entered)
			<-l.s.h.release
		})
	}
	return l.Log.Append(ctx, e)
}

func (l *heldSpawnLog) CloseBy(at time.Time, late func(error)) error {
	if cb, ok := l.Log.(logCloserBy); ok {
		return cb.CloseBy(at, late)
	}
	return l.Close()
}

// closeClaimsSpawnReleased: BR60's legs. The root on a session/jsonl store in
// the test's temporary directory, its file written by one answered prompt;
// the spawn's append held after the seal's check and before fileLog.Append;
// the close, its deadline past, returns while it is held, having written
// nothing of the run; the append is let go and refused by the closed log; the
// start fails with the refusal (A9); the root's file's bytes after the release
// equal its bytes at the close's return, and Store.Open of the root's id
// succeeds (no lock held) (0089-MADR BR60, BR57).
func closeClaimsSpawnReleased(background bool) func(*testing.T) {
	return func(t *testing.T) {
		files := jsonl.New(t.TempDir(), jsonl.Options{})
		h := &spawnHold{entered: make(chan struct{}), release: make(chan struct{})}
		t.Cleanup(h.let)
		st := &heldSpawnStore{Store: files, h: h}
		b := newBG(t, "BR60", Options{Store: st}, llmtest.Text("ok"))
		if _, err := prompt(t, b.c, b.root.id, "go"); err != nil {
			t.Fatalf("[BR60] the root's prompt: %v", err)
		}
		path := files.PathOf(session.ID(b.root.id))
		setCloseWait(t, 1)
		started := b.startAsync(t, jobOf(background))
		waitClosed(t, "BR60", h.entered, "the spawn's append was never held")
		closeReturns(t, "BR60", b.closeAsync(t), "the spawn's append is held, and it waited for it")
		nothingOf(t, "BR60", b, h.id)
		atClose, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("[BR60] the root's file at the close's answer: %v", err)
		}
		h.let()
		if err := <-started; err == nil || !strings.Contains(err.Error(), "the log is closed") {
			t.Errorf("[BR60,A9] the start = %v, want the closed log's refusal", err)
		}
		after, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("[BR60] the root's file after the release: %v", err)
		}
		if !bytes.Equal(after, atClose) {
			t.Errorf("[BR60] the root's file changed after the released append: %d bytes at the close, %d after", len(atClose), len(after))
		}
		l, err := files.Open(t.Context(), session.ID(b.root.id))
		if err != nil {
			t.Fatalf("[BR60] Store.Open of the closed root %s: %v, want its writer lock free", b.root.id, err)
		}
		_ = l.Close()
	}
}

// spendLog records the final spend each run's node reported, at hook
// Agent.afterMinionSpend (0089-MADR BR50).
type spendLog struct {
	mu    sync.Mutex
	spent map[string]subagent.Spend
	ended map[string]chan struct{}
}

// watchSpend sets b's hook afterMinionSpend to a new spendLog.
func watchSpend(b *bgFixture) *spendLog {
	l := &spendLog{spent: map[string]subagent.Spend{}, ended: map[string]chan struct{}{}}
	b.a.afterMinionSpend = func(r *minionRun, s subagent.Spend) {
		l.mu.Lock()
		defer l.mu.Unlock()
		l.spent[string(r.id)] = s
		close(l.endedLocked(string(r.id)))
	}
	return l
}

// endedLocked is id's channel, made when there is none; l.mu is held.
func (l *spendLog) endedLocked(id string) chan struct{} {
	if l.ended[id] == nil {
		l.ended[id] = make(chan struct{})
	}
	return l.ended[id]
}

// of waits until run id's node has reported its spend, and returns it.
func (l *spendLog) of(t *testing.T, row, id string) subagent.Spend {
	t.Helper()
	l.mu.Lock()
	ch := l.endedLocked(id)
	l.mu.Unlock()
	waitClosed(t, row, ch, "the run's node never reported its final spend")
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.spent[id]
}

// spentTurn is a model call that spends 1000 input and 100 output tokens and
// calls read.
func spentTurn() llmtest.Turn {
	return llmtest.Turn{Events: []llm.Event{llm.ToolCallDone{ID: "r1", Name: "read", Args: `{"path":"x"}`}, llm.Usage{InputTokens: 1000, OutputTokens: 100},
		llm.Done{StopReason: llm.StopToolUse}}}
}

// spendIsRollUp asserts that the spend minion id's node reported is the cost
// of its one roll-up in the root's file, above zero (0089-MADR BR50).
func spendIsRollUp(t *testing.T, row string, b *bgFixture, l *spendLog, id string) {
	t.Helper()
	got := l.of(t, row, id)
	ups := rollUpsOf(b.root.log.Entries(), id)
	if len(ups) != 1 || ups[0].Usage == nil {
		t.Fatalf("[%s] %d roll-up(s) of %s, want one", row, len(ups), id)
	}
	want := subagent.Spend{Cost: ups[0].Usage.Cost.Total}
	if want.Cost <= 0 {
		t.Fatalf("[%s] %s's roll-up costs %v, want the first call's spend in it", row, id, want.Cost)
	}
	if got != want {
		t.Errorf("[%s] %s's node reported a spend of %+v at its end, want its roll-up's %+v", row, id, got, want)
	}
}

// TestMinionSpend_0089: the final spend a run's node reports before its
// Tree.End is its own roll-up's, an abandoned run's included (0089-MADR BR50,
// BR47, BR58). Restated by BR57: background_close and foreground_close onto
// P5b's close; background_expiry, background_close_wait and
// foreground_close_wait retired with the claimant (claimRun's close claim,
// minionRun.keptSpend).
func TestMinionSpend_0089(t *testing.T) {
	t.Run("own_end", spendOwnEnd)
	t.Run("background_close", spendAbandonedByClose(false))
	t.Run("foreground_close", spendAbandonedByClose(true))
}

// spendOwnEnd: a background run that ends by itself reports its own roll-up's
// cost.
func spendOwnEnd(t *testing.T) {
	b := newBG(t, "BR50", Options{ModelInfo: pricedInfo}, llmtest.Text("ok"))
	b.minion("s2", spentTurn(), usageTurn("found", 1000, 100))
	l := watchSpend(b)
	run := b.startRun(t, b.root, 1)
	waitRun(t, "BR50", run)
	spendIsRollUp(t, "BR50", b, l, "s2")
}

// spendAbandonedByClose: a priced minion that spent in its first call has its
// second call held, deaf; the root's close, its closeWait past, returns while
// the call is held, and the root's file then holds no roll-up and no end of
// the run (no claimant writes, K6). Once the call is let go, the run's own
// goroutine ends, the seal refuses its roll-up and end (E9), and the spend its
// node reports is above zero and equals the cost of its own roll-up, reckoned
// from its session, which stays readable (BR55, BR58).
func spendAbandonedByClose(fg bool) func(*testing.T) {
	return func(t *testing.T) {
		b := newBG(t, "BR58", Options{ModelInfo: pricedInfo}, llmtest.Text("ok"))
		s2 := b.minion("s2", spentTurn(), usageTurn("late", 1000, 100))
		release, bounded := deafBound(t, s2, 2)
		l := watchSpend(b)
		var run subagent.Run
		if fg {
			setCloseWait(t, time.Hour) // the foreground goroutine reads it at its start
			run = spawnMinion(t, "BR58", b.minionFixture, b.root, minionJob("read"))
		} else {
			run = b.startRun(t, b.root, 1)
		}
		<-s2.reached(2)
		ms := b.session("s2")
		if ms == nil {
			t.Fatal("[BR58] s2's session is not open while its second call is held")
		}
		setCloseWait(t, 1)
		closeReturns(t, "BR58,L3", b.closeAsync(t), "it waited for the deaf run")
		if bounded() {
			t.Fatal("[BR58,L3] the close returned only once the test's own bound let the deaf call go")
		}
		if ends, _, rolls := b.countsOf("s2"); ends != 0 || rolls != 0 {
			t.Errorf("[BR57,K6] the root's file holds %d end(s) and %d roll-up(s) of the abandoned run at the close's answer, want none", ends, rolls)
		}
		release()
		waitRun(t, "BR58", run)
		nodeEnded(t, "BR58,BR72", b.root, run.Session()) // the run's tail, which reads closeWait (BR72)
		got := l.of(t, "BR58", "s2")
		if ends, _, rolls := b.countsOf("s2"); ends != 0 || rolls != 0 {
			t.Errorf("[BR58,E9] the sealed root's file holds %d end(s) and %d roll-up(s) of the abandoned run after its end, want none", ends, rolls)
		}
		want := spendOf(b.a.runRollUp(b.root, ms, "general", false))
		if want.Cost <= 0 {
			t.Fatalf("[BR58] s2's own roll-up costs %v, want the first call's spend in it", want.Cost)
		}
		if got != want {
			t.Errorf("[BR58] the abandoned run's node reported a spend of %+v at its end, want its own roll-up's %+v", got, want)
		}
	}
}

// closeClaimsStartWindow: a background start held at the tree hook
// AfterCommit, its node committed and its run bound, its start not yet
// whole; the root's close, its deadline past, sweeps it and returns. Let go,
// the start returns the run, which ends; its ticket is finished, with its one
// report (0089-MADR BR54; 0076-MADR R425).
func closeClaimsStartWindow(t *testing.T) {
	entered, letGo := make(chan struct{}), make(chan struct{})
	var once, letOnce sync.Once
	let := func() { letOnce.Do(func() { close(letGo) }) }
	// The hooks are passed before the root opens (0089-MADR BR61a's
	// 2026-12-23 amendment).
	b := newBG(t, "BR54", Options{treeHooks: &subagent.Hooks{AfterCommit: func(string) {
		once.Do(func() {
			close(entered)
			<-letGo
		})
	}}}, llmtest.Text("ok"))
	setCloseWait(t, 1)
	t.Cleanup(let)
	type started struct {
		run subagent.Run
		err error
	}
	out := make(chan started, 1)
	go func() {
		run, err := (&minionTask{a: b.a, parent: b.root}).Start(context.WithoutCancel(t.Context()), jobOf(true), nil)
		out <- started{run, err}
	}()
	waitClosed(t, "BR54", entered, "the start never reached hook AfterCommit")
	closeReturns(t, "BR54", b.closeAsync(t), "it waited for the run held in its start")
	let()
	var got started
	select {
	case got = <-out:
	case <-time.After(defectBound):
		t.Fatalf("[BR54] the start did not return within %v once let go", defectBound)
	}
	if got.err != nil {
		t.Fatalf("[BR54] the start = %v, want its run", got.err)
	}
	waitRun(t, "BR54", got.run)
	nodeEnded(t, "BR54,BR72", b.root, got.run.Session()) // the run's tail, which reads closeWait (BR72)
	if outstanding, pending := b.root.inbox.Outstanding(), b.root.inbox.Pending(); outstanding != 0 || pending != 1 {
		t.Errorf("[BR54,R425] once the run ended the root's inbox has %d ticket(s) outstanding and %d report(s) pending; want none "+
			"outstanding and the run's one report pending", outstanding, pending)
	}
}
