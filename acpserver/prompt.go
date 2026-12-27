package acpserver

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	acp "github.com/maccavelli/acp-go-sdk2"
	"github.com/maccavelli/gobble-cli/acpext"

	"github.com/maccavelli/gobble-cli/agent"
	"github.com/maccavelli/gobble-cli/jsonx"
	"github.com/maccavelli/gobble-cli/llm"
	"github.com/maccavelli/gobble-cli/permission"
	"github.com/maccavelli/gobble-cli/tool"
)

const (
	// maxTitle and maxSummary are the phone-legible bounds of a tool call's
	// title, in runes, and its first content block, in bytes (0008-MADR D19
	// item 3).
	maxTitle   = 60
	maxSummary = 400

	allowOnce  acp.PermissionOptionId = "allow_once"
	rejectOnce acp.PermissionOptionId = "reject_once"
)

// updates sends one turn's session updates. Text and thoughts are
// coalesced; anything else flushes both first, so the order on the wire is
// the order of events.
type updates struct {
	conn    clientConn
	ctx     context.Context
	session acp.SessionId
	text    *coalescer
	thought *coalescer
	err     error
	// tools and env name a call's locations at tool_call (tool.Locator).
	tools map[string]tool.Tool
	env   tool.Env
	// running is the call running now, and terms the client terminal each
	// call created, which its updates carry (0005-PLAN F1d-3).
	running acp.ToolCallId
	terms   map[acp.ToolCallId]string
	// mu makes each send one step, and guards calls and err against a
	// running call's progress, sent from another goroutine, a minion's
	// runner's (0076-MADR R58). Code that runs only between tool calls on
	// the turn's goroutine, such as a compaction's report, reads err
	// directly: no progress is sent then.
	mu    sync.Mutex
	calls map[acp.ToolCallId]*callProgress
	// held are the calls a background minion keeps open: their terminal status
	// waits for the report (0076-MADR R91); sealed says the turn has answered,
	// after which nothing is sent (ACP-22).
	held   map[acp.ToolCallId]heldState
	sealed bool
}

// callProgress is one running call's progress: when its last update went,
// and the newest one held back while the next may not go yet (R58).
type callProgress struct {
	last    time.Time
	pending *tool.Progress
	timer   *time.Timer
	// ended is set as the call ends: nothing is sent for it after that.
	ended bool
}

// progressEvery is how often one call's progress is sent at most (R58).
const progressEvery = 250 * time.Millisecond

func newUpdates(ctx context.Context, conn clientConn, id acp.SessionId) *updates {
	u := &updates{conn: conn, ctx: context.WithoutCancel(ctx), session: id, terms: map[acp.ToolCallId]string{},
		calls: map[acp.ToolCallId]*callProgress{}}
	u.text = newCoalescer(func(s string) { u.send(acp.UpdateAgentMessageText(s)) })
	u.thought = newCoalescer(func(s string) { u.send(acp.UpdateAgentThoughtText(s)) })
	return u
}

func (u *updates) send(su acp.SessionUpdate) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.sendLocked(su)
}

// sendLocked is send with u.mu held.
func (u *updates) sendLocked(su acp.SessionUpdate) {
	if u.err != nil || u.conn == nil || u.sealed {
		return
	}
	u.err = u.conn.SessionUpdate(u.ctx, acp.SessionNotification{SessionId: u.session, Update: su})
}

// progress is a running call's progress, a minion's steps as the call's
// content, its last lines: sent at once when the call's last went at least
// progressEvery ago, else held, the newest only, until then. No minion id
// goes on the wire (0076-MADR R58).
func (u *updates) progress(call tool.Call, p tool.Progress) {
	u.mu.Lock()
	defer u.mu.Unlock()
	id := acp.ToolCallId(call.ID)
	cp := u.calls[id]
	if cp == nil {
		cp = &callProgress{}
		u.calls[id] = cp
	}
	if cp.ended {
		return
	}
	wait := progressEvery - time.Since(cp.last)
	if cp.timer == nil && wait <= 0 {
		cp.last = time.Now()
		u.sendLocked(progressUpdate(id, p))
		return
	}
	if cp.timer == nil {
		cp.timer = time.AfterFunc(wait, func() { u.flushProgress(id, cp) })
	}
	cp.pending = &p
}

// flushProgress sends the progress entry cp holds for call id, unless cp is
// no longer the call's entry: the call has ended, and its mark replaced it.
// A timer is made with its update held, so cp holds one.
func (u *updates) flushProgress(id acp.ToolCallId, cp *callProgress) {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.calls[id] != cp {
		return
	}
	cp.last, cp.timer = time.Now(), nil
	u.sendLocked(progressUpdate(id, *cp.pending))
	cp.pending = nil
}

// endProgress marks call id's progress ended as the call ends, so nothing
// goes after its result: neither a held update, whose timer still to fire
// finds its entry replaced, nor progress that arrives late, as a cancelled
// minion's last step can. The mark stays for the turn, one per call.
func (u *updates) endProgress(id acp.ToolCallId) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.calls[id] = &callProgress{ended: true}
}

// progressUpdate is a call's progress as its content: the last lines, after
// the line Queued while a minion waits for its slot (0076-MADR R474;
// 0089-MADR A2, H12, "ACP projection").
func progressUpdate(id acp.ToolCallId, p tool.Progress) acp.SessionUpdate {
	lines := p.Lines
	if p.Queued {
		lines = append([]string{queuedLine}, lines...)
	}
	return acp.UpdateToolCall(id, acp.WithUpdateContent([]acp.ToolCallContent{acp.ToolContent(acp.TextBlock(strings.Join(lines, "\n")))}))
}

// queuedLine is a queued minion's line on its parent's call (0076-MADR R474).
const queuedLine = "Queued"

// notify sends an extension notification about the session, as send sends
// an update: once one fails, nothing more is sent. gobble encodes params
// with encoding/json/v2, and the SDK splices them (0039-MADR D13); an
// encode error is kept as a send's is, and nothing is sent.
func (u *updates) notify(method string, params any) {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.err != nil || u.conn == nil || u.sealed {
		return
	}
	v, err := jsonx.Value(params)
	if err != nil {
		u.err = fmt.Errorf("%s: %w", method, err)
		return
	}
	u.err = u.conn.NotifyExtension(u.ctx, method, v)
}

func (u *updates) flush() {
	u.thought.flush()
	u.text.flush()
}

// event translates one agent event.
func (u *updates) event(ev agent.Event, last *llm.Usage) {
	switch ev := ev.(type) {
	case agent.TextDelta:
		u.thought.flush()
		u.text.add(ev.Text)
	case agent.ThinkingDelta:
		u.text.flush()
		u.thought.add(ev.Text)
	case agent.ToolStart:
		u.flush()
		opts := []acp.ToolCallStartOpt{acp.WithStartKind(toolKind(ev.Spec.Kind)),
			acp.WithStartStatus(acp.ToolCallStatusPending), acp.WithStartRawInput(jsonx.Splice(ev.Call.Args))}
		if l, ok := u.tools[ev.Call.Name].(tool.Locator); ok {
			if locs := acpLocations(l.Locations(ev.Call, u.env)); len(locs) > 0 {
				opts = append(opts, acp.WithStartLocations(locs))
			}
		}
		u.send(acp.StartToolCall(acp.ToolCallId(ev.Call.ID), cutTitle(ev.Title), opts...))
	case agent.Retry:
		u.flush()
		u.notify(acpext.MethodRetry, acpext.RetryNotice{SessionID: string(u.session), Phase: acpext.Phase(ev.Phase), Cause: acpext.RetryCause(ev.Cause),
			Attempt: ev.Attempt, MaxAttempts: ev.MaxAttempts, DelayMs: ev.Delay.Milliseconds(), Error: ev.Err,
			RetryAfterMs: ev.RetryAfter.Milliseconds(), ServerDirected: ev.ServerDirected, Code: ev.Code, HTTPStatus: ev.Status})
	case agent.ToolRun:
		u.flush()
		u.running = acp.ToolCallId(ev.Call.ID)
		u.send(acp.UpdateToolCall(u.running, acp.WithUpdateStatus(acp.ToolCallStatusInProgress)))
	case agent.ToolEnd:
		u.flush()
		id := acp.ToolCallId(ev.Call.ID)
		if u.toolEnded(id) {
			// A background minion's call stays in progress, with its progress,
			// until the minion's report completes it (R91).
			u.running = ""
			return
		}
		u.finishCall(id, ev.Result)
		u.running = ""
		if ev.Result.Plan != nil {
			u.send(planUpdate(ev.Result.Plan))
		}
	case agent.Usage:
		*last = ev.Usage
	case agent.Queued:
		u.flush()
		u.send(acp.UpdateUserMessageText(promptTextOf(ev.Message)))
	case agent.End:
		u.flush()
	}
}

// finishCall sends call id's terminal status with its result's content, alone
// in its update (0008-MADR D19 item 2), and no progress after it.
func (u *updates) finishCall(id acp.ToolCallId, res tool.Result) {
	status := acp.ToolCallStatusCompleted
	if res.IsError {
		status = acp.ToolCallStatusFailed
	}
	u.endProgress(id)
	content := resultContent(res)
	u.mu.Lock()
	term := u.terms[id] // under the lock: a held call completes from a goroutine of its own
	u.mu.Unlock()
	if term != "" {
		content = append([]acp.ToolCallContent{acp.ToolTerminalRef(term)}, content...)
	}
	opts := []acp.ToolCallUpdateOpt{acp.WithUpdateStatus(status), acp.WithUpdateContent(content)}
	if locs := acpLocations(res.Locations); len(locs) > 0 {
		opts = append(opts, acp.WithUpdateLocations(locs))
	}
	u.send(acp.UpdateToolCall(id, opts...))
}

// hold keeps call id open past its ToolEnd: a background minion's call, which
// completes with the report (R91).
func (u *updates) hold(id acp.ToolCallId) {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.held == nil {
		u.held = map[acp.ToolCallId]heldState{}
	}
	u.held[id] = heldRunning
}

// heldState is where a held call is: its tool still running, ended and
// waiting for the report, or already completed by the report, which came
// before the tool's end.
type heldState int

const (
	heldRunning heldState = iota + 1
	heldOpen
	heldDone
)

// isHeld says call id is open on account of a background minion: its report
// has not completed it.
func (u *updates) isHeld(id acp.ToolCallId) bool {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.held[id] == heldRunning || u.held[id] == heldOpen
}

// toolEnded is called as call id's tool ends, and says the call is not
// completed with its result: it stays open for the report, or the report
// completed it already (R91).
func (u *updates) toolEnded(id acp.ToolCallId) bool {
	u.mu.Lock()
	defer u.mu.Unlock()
	switch u.held[id] {
	case heldRunning:
		u.held[id] = heldOpen
		return true
	case heldDone:
		delete(u.held, id)
		return true
	}
	return false
}

// completeHeld completes a held call with res, once; a call not held, or
// completed already, is left (R91). A report that comes before the tool's end
// completes the call at once, and the tool's end then adds nothing.
func (u *updates) completeHeld(id acp.ToolCallId, res tool.Result) {
	u.mu.Lock()
	switch u.held[id] {
	case heldOpen:
		delete(u.held, id)
	case heldRunning:
		u.held[id] = heldDone
	default:
		u.mu.Unlock()
		return
	}
	u.mu.Unlock()
	u.finishCall(id, res)
}

// failure is the error that stopped the updates, read under the lock: a
// background minion's call completes from its own goroutine (R91).
func (u *updates) failure() error {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.err
}

// fail stops the updates with err, unless they stopped already.
func (u *updates) fail(err error) {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.err == nil {
		u.err = err
	}
}

// seal ends the turn's updates: nothing is sent after its response (ACP-22).
func (u *updates) seal() {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.sealed = true
}

// sealed says the updates are sealed.
func (u *updates) isSealed() bool {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.sealed
}

// locate gives the updates the turn's tools and environment, so each
// call's tool_call names its locations.
func (u *updates) locate(tools []tool.Tool, env tool.Env) {
	u.tools = make(map[string]tool.Tool, len(tools))
	for _, t := range tools {
		u.tools[t.Spec().Name] = t
	}
	u.env = env
}

// terminal attaches a client terminal to the running call, so the client
// shows it live; the call's last update carries it too.
func (u *updates) terminal(id string) {
	if u.running == "" {
		return
	}
	u.mu.Lock()
	u.terms[u.running] = id
	u.mu.Unlock()
	u.send(acp.UpdateToolCall(u.running, acp.WithUpdateContent([]acp.ToolCallContent{acp.ToolTerminalRef(id)})))
}

// acpLocations are locations as ACP's, a line of 0 left out.
func acpLocations(locs []tool.Location) []acp.ToolCallLocation {
	out := make([]acp.ToolCallLocation, 0, len(locs))
	for _, l := range locs {
		loc := acp.ToolCallLocation{Path: l.Path}
		loc.Line = line(l.Line)
		out = append(out, loc)
	}
	return out
}

// promptTextOf is a user message's text blocks, joined as its entry joins
// them (userEntryMessage).
func promptTextOf(m llm.Message) string {
	var texts []string
	for _, c := range m.Content {
		if c.Type == llm.ContentText {
			texts = append(texts, c.Text)
		}
	}
	return strings.Join(texts, "\n\n")
}

func toolKind(k tool.Kind) acp.ToolKind {
	if k == "" {
		return acp.ToolKind(tool.KindOther)
	}
	return acp.ToolKind(k)
}

// resultContent is a finished call's content: a self-contained summary of at
// most maxSummary bytes first, then the diffs, then the output.
func resultContent(r tool.Result) []acp.ToolCallContent {
	text := r.Text()
	sum := r.Summary
	if sum == "" {
		sum, _, _ = strings.Cut(strings.TrimSpace(text), "\n")
	}
	out := []acp.ToolCallContent{acp.ToolContent(acp.TextBlock(cutBytes(sum, maxSummary)))}
	for _, d := range r.Diffs {
		if d.OldText != nil {
			out = append(out, acp.ToolDiffContent(d.Path, d.NewText, *d.OldText))
		} else {
			out = append(out, acp.ToolDiffContent(d.Path, d.NewText))
		}
	}
	if len(r.Diffs) == 0 && text != "" && text != sum {
		out = append(out, acp.ToolContent(acp.TextBlock(text)))
	}
	return out
}

// planUpdate is a tool's plan as ACP's plan update, one entry per item in
// order. An empty plan is an update with no entries, which clears the
// client's plan.
func planUpdate(plan []tool.PlanItem) acp.SessionUpdate {
	entries := make([]acp.PlanEntry, len(plan))
	for i, it := range plan {
		entries[i] = acp.PlanEntry{Content: it.Content, Status: acp.PlanEntryStatus(it.Status), Priority: acp.PlanEntryPriority(it.Priority)}
	}
	return acp.UpdatePlan(entries...)
}

// cutTitle is a title on one line, at most maxTitle runes.
func cutTitle(s string) string { return cutTo(s, maxTitle) }

// cutTo is s on one line, cut to n runes.
func cutTo(s string, n int) string {
	s = strings.Join(strings.Fields(s), " ")
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return string([]rune(s)[:n-1]) + "…"
}

// ruleTitle is a permission request's title: the call's, and for a
// repeated call's question what it asks about, the call's cut to leave it
// room (0005-PLAN F5-3 decision 1).
func ruleTitle(r permission.Rule) string {
	if r.Repeated == 0 {
		return cutTitle(r.Title)
	}
	suffix := fmt.Sprintf(" (the same call %d times in a row)", r.Repeated)
	return cutTo(r.Title, maxTitle-utf8.RuneCountInString(suffix)) + suffix
}

// cutBytes is s cut to n bytes on a rune boundary.
func cutBytes(s string, n int) string {
	if len(s) <= n {
		return s
	}
	cut := n - len("…")
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return s[:cut] + "…"
}

// workspaceAdvice is what a turn refused for want of an Anthropic workspace
// says (0035-MADR D5).
const workspaceAdvice = "claude needs an Anthropic workspace for this key: run /login, or gobble auth login claude --api-key - --workspace ID"

// promptError is the JSON-RPC error of a failed turn on provider's model:
// auth_required for a missing or refused credential, otherwise an internal
// error, each carrying errorData (0049-MADR D7).
func promptError(provider string, err error) error {
	return promptErrorNoted(provider, err, "", false)
}

// promptErr is promptError with the key advice a signed-in session earns
// (0085-MADR S20; code review pass 3).
func (a *Agent) promptErr(id string, err error) error {
	return promptErrorNoted(id, err, "", a.signedIn(id))
}

// promptErrorNoted is promptError with the error data's outputLimitNote set
// to note when it is not empty (0071-MADR D8 (d), creditNote); session says
// provider's credential is a signed-in session (0085-MADR S20).
func promptErrorNoted(provider string, err error, note string, session bool) error {
	ed := errorData(provider, err)
	ed.OutputLimitNote = note
	d := errData(ed)
	if errors.Is(err, llm.ErrAuth) && !errors.Is(err, llm.ErrWorkspace) {
		return acp.NewAuthRequired(d)
	}
	re := acp.NewInternalError(d)
	// The reply's own text says what to do about a spent limit, beside the
	// data, whose error text stays the failure's (0085-MADR S20).
	if action := QuotaAction(provider, ed.Limit, session); action != "" {
		re.Message += ": " + action
	}
	return re
}

// errorData is a failed turn's error data: its message, provider and kind,
// and from an *llm.APIError in the chain what the service said: its status,
// code and message, the wait it asked for, when the limit lifts, whether a
// retry can succeed, the tries made when more than one, and which limit it
// was (0049-MADR D7). A refusal for want of a workspace says workspaceAdvice
// and not the service's words (0035-MADR D5).
func errorData(provider string, err error) acpext.ErrorData {
	d := acpext.ErrorData{Error: err.Error(), Provider: provider, Kind: acpext.ErrorKind(llm.Kind(err))}
	if ce, ok := errors.AsType[*llm.ConsentError](err); ok {
		d.Consent = ce.Consent
	}
	if errors.Is(err, llm.ErrWorkspace) {
		d.Error = workspaceAdvice
		return d
	}
	ae, ok := errors.AsType[*llm.APIError](err)
	if !ok {
		return d
	}
	d.HTTPStatus, d.Code, d.ProviderMessage = ae.Status, ae.Code, ae.Message
	d.RetryAfterMs = ae.RetryAfter.Milliseconds()
	if !ae.ResetAt.IsZero() {
		d.ResetAt = ae.ResetAt.UTC().Truncate(time.Second).Format(time.RFC3339)
	}
	d.Retryable = ae.Retryable
	if ae.Attempts >= 2 {
		d.Attempts = ae.Attempts
	}
	d.Limit = acpext.LimitScope(ae.Limit)
	// The window as the provider stated it, in whole minutes (0049-MADR Q9).
	if ae.Window > 0 {
		d.WindowMinutes = int(ae.Window / time.Minute)
	}
	return d
}

// acpUsage is the turn's usage for the prompt response.
//
//lint:ignore SA1019 acp-go-sdk2 keeps this unstable-schema name under v1 (0035-MADR D6)
func acpUsage(u llm.Usage) *acp.Usage { //nolint:staticcheck // as the lint:ignore above
	//lint:ignore SA1019 acp-go-sdk2 keeps this unstable-schema name under v1 (0035-MADR D6)
	out := &acp.Usage{InputTokens: count(u.InputTokens), OutputTokens: count(u.OutputTokens), TotalTokens: count(u.InputTokens + u.OutputTokens)} //nolint:staticcheck // as the lint:ignore above
	if u.ReasoningTokens > 0 {
		out.ThoughtTokens = new(count(u.ReasoningTokens))
	}
	if u.CacheReadTokens > 0 {
		out.CachedReadTokens = new(count(u.CacheReadTokens))
	}
	if u.CacheWriteTokens > 0 {
		out.CachedWriteTokens = new(count(u.CacheWriteTokens))
	}
	return out
}

// contextUpdate is a usage_update of used tokens: the session model's
// window as its size, 0 when unknown, and the session's cost in USD when the
// model is priced (0005-PLAN F4-2a) and no usage it sums has an unknown cost,
// which leaves the whole unknown (0076-MADR R379, W38).
func (a *Agent) contextUpdate(s *liveSession, used int) acp.SessionUpdate {
	model, _ := a.choices(s)
	info := a.modelOf(s, a.provOf(s), model)
	up := acp.UpdateUsage(count(int64(used)), count(int64(info.ContextWindow)))
	if tot := sessionTotals(s.log.Entries()); info.Priced && !tot.costUnknown {
		up.UsageUpdate.Cost = &acp.Cost{Amount: tot.cost, Currency: "USD"}
	}
	return up
}

// count is a token count as ACP's: a negative count, which no provider
// should report, is 0 rather than wrapped (0014-PLAN C4).
func count(n int64) uint64 {
	if n < 0 {
		return 0
	}
	return uint64(n)
}

// line is a location's line as ACP's: none for 0, a negative line or one
// past ACP's range, rather than a wrapped one (0014-PLAN C4).
func line(n int) *uint32 {
	if n <= 0 || n > math.MaxUint32 {
		return nil
	}
	return new(uint32(n))
}
