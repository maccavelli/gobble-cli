package acpext_test

import (
	"bytes"
	jsonv1 "encoding/json"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/maccavelli/gobble-cli/acpext"
)

// frame is one recorded frame in testdata: what gobble sent or, for a
// params frame, what it decodes, and the acpext type it is.
type frame struct {
	method string     // the method it belongs to, or "" for error data
	value  func() any // a new value of its type
}

func of[T any]() func() any { return func() any { return new(T) } }

// frames are the testdata files (0042-PLAN P1 step 4, deviation 1). The
// results, notices, errors and the advertisement were captured from
// acpserver; the params were written from its JSON tags.
var frames = map[string]frame{
	"capabilities.meta.json": {"initialize", of[acpext.CapabilitiesMeta]()},

	"session.params.json":          {acpext.MethodClone, of[acpext.SessionParams]()},
	"message.params.json":          {acpext.MethodSteer, of[acpext.MessageParams]()},
	"mode.params.json":             {acpext.MethodSetSteeringMode, of[acpext.ModeParams]()},
	"compact.params.json":          {acpext.MethodCompact, of[acpext.CompactParams]()},
	"enabled.params.json":          {acpext.MethodSetAutoRetry, of[acpext.EnabledParams]()},
	"set_session_name.params.json": {acpext.MethodSetSessionName, of[acpext.SetSessionNameParams]()},
	"fork.params.json":             {acpext.MethodFork, of[acpext.ForkParams]()},
	"get_entries.params.json":      {acpext.MethodGetEntries, of[acpext.GetEntriesParams]()},
	"set_personality.params.json":  {acpext.MethodSetPersonality, of[acpext.SetPersonalityParams]()},

	"steer.result.json":                   {acpext.MethodSteer, of[acpext.QueuedResult]()},
	"follow_up.result.json":               {acpext.MethodFollowUp, of[acpext.QueuedResult]()},
	"clear_queue.result.json":             {acpext.MethodClearQueue, of[acpext.ClearedResult]()},
	"compact.result.json":                 {acpext.MethodCompact, of[acpext.CompactResult]()},
	"usage.result.json":                   {acpext.MethodUsage, of[acpext.UsageResult]()},
	"fork.result.json":                    {acpext.MethodFork, of[acpext.ForkResult]()},
	"clone.result.json":                   {acpext.MethodClone, of[acpext.CloneResult]()},
	"get_state.result.json":               {acpext.MethodGetState, of[acpext.StateResult]()},
	"get_messages.result.json":            {acpext.MethodGetMessages, of[acpext.MessagesResult]()},
	"get_entries.result.json":             {acpext.MethodGetEntries, of[acpext.EntriesResult]()},
	"get_last_assistant_text.result.json": {acpext.MethodGetLastAssistantText, of[acpext.TextResult]()},
	"get_session_stats.result.json":       {acpext.MethodGetSessionStats, of[acpext.SessionStats]()},
	"get_fork_messages.result.json":       {acpext.MethodGetForkMessages, of[acpext.ForkMessagesResult]()},
	"set_personality.result.json":         {acpext.MethodSetPersonality, of[acpext.PersonalityResult]()},

	"retry.start.notice.json":       {acpext.MethodRetry, of[acpext.RetryNotice]()},
	"retry.end.notice.json":         {acpext.MethodRetry, of[acpext.RetryNotice]()},
	"compaction.start.notice.json":  {acpext.MethodCompaction, of[acpext.CompactionNotice]()},
	"compaction.end.notice.json":    {acpext.MethodCompaction, of[acpext.CompactionNotice]()},
	"compaction.paused.notice.json": {acpext.MethodCompaction, of[acpext.CompactionNotice]()},
	"personality.notice.json":       {acpext.MethodPersonality, of[acpext.PersonalityNotice]()},

	// A provider retry's start with what the provider said (0049-MADR D2);
	// written from the JSON tags, as 0049-PLAN P3 sends it.
	"retry.start.provider.notice.json": {acpext.MethodRetry, of[acpext.RetryNotice]()},

	// CompactionMeta rides in ACP's compaction_update, under _meta.gobble
	// (0016-MADR D9, P3-Q3); written from its JSON tags, as P3c sends it.
	"compaction.meta.start.json":  {"", of[acpext.CompactionMeta]()},
	"compaction.meta.end.json":    {"", of[acpext.CompactionMeta]()},
	"compaction.meta.paused.json": {"", of[acpext.CompactionMeta]()},

	"authenticate.error.json":   {"", of[acpext.ErrorData]()},
	"prompt-auth.error.json":    {"", of[acpext.ErrorData]()},
	"invalid-params.error.json": {"", of[acpext.ErrorData]()},
	"mid-turn.error.json":       {"", of[acpext.ErrorData]()},

	// A failed turn's data (0049-MADR D1, D7), written from the JSON tags, as
	// 0049-PLAN P3 sends it: a free-tier limit, a wait over the cap, and a
	// failure after retries.
	"prompt-quota.error.json":         {"", of[acpext.ErrorData]()},
	"prompt-rate-over-cap.error.json": {"", of[acpext.ErrorData]()},
	"prompt-after-retries.error.json": {"", of[acpext.ErrorData]()},
	// A plan limit whose service stated a 7-day window: limit weekly, and the
	// window's length in windowMinutes (0049-MADR Q8, Q9).
	"prompt-weekly.error.json": {"", of[acpext.ErrorData]()},
	// A turn refused because a consent is not granted: kind not_permitted,
	// and consent, the consent's id (0051-MADR D7).
	"prompt-plan-consent.error.json": {"", of[acpext.ErrorData]()},
	// A credit failure of a call that asked for an output limit: the limit
	// asked for and how to ask for less, in outputLimitNote, written from its
	// JSON tag (gobble-cli 0071-MADR D8 (d), L42).
	"prompt-output-limit-note.error.json": {"", of[acpext.ErrorData]()},

	// The value of _meta.gobble on an authenticate request (0051-MADR D4,
	// D7), written from its JSON tags.
	"authenticate-meta.request.json": {"authenticate", of[acpext.AuthenticateMeta]()},

	// Minions (0076-PLAN P3), written from the JSON tags: _meta.gobble.minion
	// with every member set; SessionStats with its minions; a held turn's
	// outcome, an error and a stop reason; a failed minion's
	// _meta.gobble.error; and the two methods, each a whole JSON-RPC message
	// so the method's name is held too.
	"minion.meta.json":                      {"", of[acpext.MinionMeta]()},
	"get_session_stats.minions.result.json": {acpext.MethodGetSessionStats, of[acpext.SessionStats]()},
	"held_outcome.error.meta.json":          {"", of[acpext.HeldOutcome]()},
	"held_outcome.stop.meta.json":           {"", of[acpext.HeldOutcome]()},
	"minion_error.meta.json":                {"", of[acpext.MinionError]()},
	"turn_waiting.notice.json":              {acpext.MethodTurnWaiting, of[message[acpext.TurnWaiting]]()},
	"cancel_minion.request.json":            {acpext.MethodCancelMinion, of[message[acpext.CancelMinion]]()},

	// Live tool output and the coalescing window (0081-MADR and 0082-MADR
	// AD10, carried into 0076-PLAN P3), written from the JSON tags: the
	// client's offer, gobble's answer to it, an append and a stop marker.
	"client_capabilities.meta.json":     {"initialize", of[acpext.ClientCapabilitiesMeta]()},
	"capabilities.offers.meta.json":     {"initialize", of[acpext.CapabilitiesMeta]()},
	"tool_output.append.update.json":    {"session/update", of[toolCallUpdate]()},
	"tool_output.cancelled.update.json": {"session/update", of[toolCallUpdate]()},
}

// message is a whole JSON-RPC request or notification whose params are P.
type message[P any] struct {
	JSONRPC string `json:"jsonrpc"`
	ID      int64  `json:"id,omitzero"`
	Method  string `json:"method"`
	Params  P      `json:"params"`
}

func (m *message[P]) wireMethod() string { return m.Method }

// toolCallUpdate is a tool_call_update that carries only its call's id and
// _meta.gobble, as 0081-MADR D5 sends an append.
type toolCallUpdate struct {
	ToolCallID string `json:"toolCallId"`
	Meta       struct {
		Gobble acpext.ToolOutputMeta `json:"gobble"`
	} `json:"_meta"`
}

// rows names the row of gobble-cli's records a frame asserts, so that a
// failure begins with it, as 0076-PLAN's "Row tags" asks: whole is the
// frame's row, and members gives a top-level member a row of its own, which
// a failure in that member names instead. A frame with neither is
// untagged.
type rows struct {
	whole   string
	members map[string]string
}

// frameRows are the tagged frames. MinionMeta's members are R63's but for
// those R106, R196 and R268 added; parentSession stays R63's, as 0076-PLAN
// P3's PL63 plants it. capabilities.meta.json offers nothing, so it holds
// AD10's two members to their omitzero (0081-MADR CD9).
var frameRows = map[string]rows{
	"minion.meta.json": {"R63", map[string]string{
		"model": "R106", "depth": "R106", "workspace": "R196", "queued": "R268",
	}},
	"get_session_stats.minions.result.json": {whole: "R70"},
	"held_outcome.error.meta.json":          {whole: "R147"},
	"held_outcome.stop.meta.json":           {whole: "R147"},
	"minion_error.meta.json":                {whole: "R149"},
	"turn_waiting.notice.json":              {whole: "R143"},
	"cancel_minion.request.json":            {whole: "R280"},
	"client_capabilities.meta.json":         {whole: "AD10"},
	"capabilities.offers.meta.json":         {whole: "AD10"},
	"tool_output.append.update.json":        {whole: "AD10"},
	"tool_output.cancelled.update.json":     {whole: "AD10"},
	"capabilities.meta.json":                {members: map[string]string{"toolOutputAppend": "AD10", "coalesce": "AD10"}},
}

// tag is the prefix of a failure in member, "" for the whole frame.
func (r rows) tag(member string) string {
	row := r.members[member]
	if row == "" {
		row = r.whole
	}
	if row == "" {
		return ""
	}
	return "[" + row + "] "
}

// members are a JSON object's top-level members, or nil when it is not one.
func members(b []byte) map[string]jsontext.Value {
	var m map[string]jsontext.Value
	if jsonv2.Unmarshal(b, &m) != nil {
		return nil
	}
	return m
}

// decodeTags are the tags of a frame that c cannot decode: each top-level
// member that c cannot decode alone names its row.
func (r rows) decodeTags(raw []byte, f frame, c codec) []string {
	var tags []string
	for k, v := range members(raw) {
		one, err := jsonv2.Marshal(map[string]jsontext.Value{k: v})
		if err == nil && c.decode(one, f.value()) == nil {
			continue
		}
		tags = append(tags, r.tag(k))
	}
	return distinct(tags, r)
}

// diffTags are the tags of a frame that encodes back as got, not want:
// each top-level member that differs, or is in one alone, names its row.
func (r rows) diffTags(got, want []byte) []string {
	g, w := members(got), members(want)
	var tags []string
	for k, v := range w {
		if !bytes.Equal(g[k], v) {
			tags = append(tags, r.tag(k))
		}
	}
	for k := range g {
		if _, ok := w[k]; !ok {
			tags = append(tags, r.tag(k))
		}
	}
	return distinct(tags, r)
}

// distinct sorts tags and drops repeats; none at all is the whole frame's.
func distinct(tags []string, r rows) []string {
	if len(tags) == 0 {
		return []string{r.tag("")}
	}
	slices.Sort(tags)
	return slices.Compact(tags)
}

// emptyResults are the requests whose result is {}, which has no type.
var emptyResults = []string{
	acpext.MethodSetSteeringMode, acpext.MethodSetFollowUpMode, acpext.MethodSetSessionName,
	acpext.MethodSetAutoRetry, acpext.MethodAbortRetry, acpext.MethodSetAutoCompaction,
	acpext.MethodCancelMinion, // 0076-PLAN P3 pass 2: no result is named, so {}, as abort_retry's
}

// codec is one of the two encoders a client may use. Each decode rejects a
// member its type lacks, as magic-cli-remote's fixture test does (its
// 0179-MADR D11 item 9), so a frame with a member acpext does not name
// fails here first.
type codec struct {
	name   string
	decode func([]byte, any) error
	encode func(any) ([]byte, error)
}

var codecs = []codec{
	{"encoding/json", func(b []byte, v any) error {
		d := jsonv1.NewDecoder(bytes.NewReader(b))
		d.DisallowUnknownFields()
		return d.Decode(v)
	}, jsonv1.Marshal},
	{"encoding/json/v2", func(b []byte, v any) error {
		return jsonv2.Unmarshal(b, v, jsonv2.RejectUnknownMembers(true))
	}, func(v any) ([]byte, error) { return jsonv2.Marshal(v) }},
}

func canonical(t *testing.T, b []byte) []byte {
	t.Helper()
	v := jsontext.Value(slices.Clone(b))
	if err := v.Canonicalize(); err != nil {
		t.Fatalf("canonicalize %s: %v", b, err)
	}
	return v
}

// Every recorded frame decodes into its acpext type, with no member left
// over, and encodes back to the same JSON, compared canonically, under both
// encoders (0042-MADR Confirmation 8). A whole JSON-RPC message names its
// method as acpext does. A tagged frame's failure begins with its row
// (frameRows).
func TestFramesRoundTrip(t *testing.T) {
	for name := range frameRows {
		if _, ok := frames[name]; !ok {
			t.Errorf("frameRows tags %s, which is not a frame", name)
		}
	}
	for name, f := range frames {
		raw, err := os.ReadFile(filepath.Join("testdata", name))
		if err != nil {
			t.Fatal(err)
		}
		want := canonical(t, raw)
		r := frameRows[name]
		for _, c := range codecs {
			v := f.value()
			if err := c.decode(raw, v); err != nil {
				for _, tag := range r.decodeTags(raw, f, c) {
					t.Errorf("%s%s, %s: decode: %v", tag, name, c.name, err)
				}
				continue
			}
			b, err := c.encode(v)
			if err != nil {
				t.Errorf("%s%s, %s: encode: %v", r.tag(""), name, c.name, err)
				continue
			}
			if got := canonical(t, b); !bytes.Equal(got, want) {
				for _, tag := range r.diffTags(got, want) {
					t.Errorf("%s%s, %s: encodes back as\n%s\nwant\n%s", tag, name, c.name, got, want)
				}
			}
			if m, ok := v.(interface{ wireMethod() string }); ok && m.wireMethod() != f.method {
				t.Errorf("%s%s, %s: the frame's method is %q, acpext names it %q", r.tag("method"), name, c.name,
					m.wireMethod(), f.method)
			}
		}
	}
}

// FuzzMinionMeta_0076: a MinionMeta decoded, encoded and decoded again is
// the same value, and encodes to the same bytes, under both encoders; no
// input panics (0076-PLAN P3).
func FuzzMinionMeta_0076(f *testing.F) {
	seed, err := os.ReadFile(filepath.Join("testdata", "minion.meta.json"))
	if err != nil {
		f.Fatal(err)
	}
	f.Add(seed)
	f.Add([]byte(`{"session":"m-1","agent":"a","description":"d","model":"p/m","depth":1,"parentSession":"s"}`))
	f.Add([]byte(`{"workspace":null,"queued":false}`))
	f.Add([]byte(`{"workspace":{},"depth":-1}`))
	f.Add([]byte(`{"session":"é😀","workspace":{"kind":"shared"}}`))
	f.Fuzz(func(t *testing.T, b []byte) {
		for _, c := range codecs {
			var first acpext.MinionMeta
			if c.decode(b, &first) != nil {
				continue
			}
			enc, err := c.encode(first)
			if err != nil {
				t.Fatalf("[R63] %s: encode %+v: %v", c.name, first, err)
			}
			var second acpext.MinionMeta
			if err := c.decode(enc, &second); err != nil {
				t.Fatalf("[R63] %s: %s does not decode again: %v", c.name, enc, err)
			}
			again, err := c.encode(second)
			if err != nil {
				t.Fatalf("[R63] %s: encode %+v again: %v", c.name, second, err)
			}
			if !reflect.DeepEqual(first, second) || !bytes.Equal(enc, again) {
				t.Fatalf("[R63] %s: %s decodes and encodes again as %s", c.name, enc, again)
			}
		}
	})
}

// The frames are the testdata files, every one, and they cover every
// method: each request's result or its {}, each notification, and the
// advertisement.
func TestFramesCoverEveryMethod(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("testdata", "*.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		if _, ok := frames[filepath.Base(f)]; !ok {
			t.Errorf("%s has no entry in frames", f)
		}
	}
	if len(files) != len(frames) {
		t.Errorf("%d testdata files, %d frames", len(files), len(frames))
	}
	covered := map[string]bool{}
	for name, f := range frames {
		if strings.HasSuffix(name, ".result.json") || strings.HasSuffix(name, ".notice.json") {
			covered[f.method] = true
		}
	}
	for _, m := range emptyResults {
		covered[m] = true
	}
	for _, m := range slices.Concat(acpext.Requests(), acpext.Notifications()) {
		if !covered[m] {
			t.Errorf("%s has no recorded result or notice", m)
		}
	}
}

// The advertisement recorded from initialize is Requests.
func TestCapabilitiesMetaIsRequests(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("testdata", "capabilities.meta.json"))
	if err != nil {
		t.Fatal(err)
	}
	var meta acpext.CapabilitiesMeta
	if err := jsonv2.Unmarshal(raw, &meta, jsonv2.RejectUnknownMembers(true)); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(meta.Extensions, acpext.Requests()) {
		t.Errorf("initialize advertised %q, Requests %q", meta.Extensions, acpext.Requests())
	}
}

// ErrorData's members are written in sorted order, as gobble writes the
// maps it builds today, so data built from it has the same bytes.
func TestErrorDataSortedMembers(t *testing.T) {
	retryable := false
	b, err := jsonv2.Marshal(acpext.ErrorData{Attempts: 3, Code: "c", Command: "c",
		Consent: "chatgpt_plan.background_use", Error: "e", HTTPStatus: 429, Kind: acpext.KindQuota, Limit: acpext.LimitFreeTier,
		OutputLimitNote: "n", Provider: "p", ProviderMessage: "m", Reason: "r",
		ResetAt: "2026-11-09T14:05:00Z", RetryAfterMs: 5601000, Retryable: &retryable, SessionID: "s",
		WindowMinutes: 10080})
	if err != nil {
		t.Fatal(err)
	}
	const want = `{"attempts":3,"code":"c","command":"c","consent":"chatgpt_plan.background_use","error":"e","httpStatus":429,"kind":"quota","limit":"free_tier",` +
		`"outputLimitNote":"n","provider":"p","providerMessage":"m","reason":"r","resetAt":"2026-11-09T14:05:00Z","retryAfterMs":5601000,` +
		`"retryable":false,"sessionId":"s","windowMinutes":10080}`
	if string(b) != want {
		t.Errorf("ErrorData encodes as %s, want %s", b, want)
	}
}

// The kinds and the limit scopes are 0049-MADR's names, D3's and D1's, so
// that gobble's own mapping can be held to them.
func TestKindsAndLimits(t *testing.T) {
	kinds := []acpext.ErrorKind{acpext.KindWorkspace, acpext.KindQuota, acpext.KindRateLimited,
		acpext.KindContextOverflow, acpext.KindEmptyReply, acpext.KindIncomplete, acpext.KindAuth,
		acpext.KindNotPermitted, acpext.KindOffline, acpext.KindUnavailable, acpext.KindUnsupported,
		acpext.KindTimeout, acpext.KindCanceled, acpext.KindOther, acpext.KindDenied, acpext.KindExpired,
		acpext.KindInvalidRequest, acpext.KindInvalidProvider}
	wantKinds := []string{"workspace", "quota", "rate_limited", "context_overflow", "empty_answer", "incomplete", "auth",
		"not_permitted", "offline", "unavailable", "unsupported", "timeout", "canceled", "other", "denied", "expired",
		"invalid_request", "invalid_provider"}
	for i, k := range kinds {
		if string(k) != wantKinds[i] {
			t.Errorf("kind %d is %q, want %q", i, k, wantKinds[i])
		}
	}
	limits := []acpext.LimitScope{acpext.LimitRate, acpext.LimitWindow, acpext.LimitDaily, acpext.LimitWeekly,
		acpext.LimitMonthly, acpext.LimitCredits, acpext.LimitFreeTier, acpext.LimitPlan}
	wantLimits := []string{"rate", "window", "daily", "weekly", "monthly", "credits", "free_tier", "plan"}
	for i, l := range limits {
		if string(l) != wantLimits[i] {
			t.Errorf("limit %d is %q, want %q", i, l, wantLimits[i])
		}
	}
	// Where a kind is also a retry cause, the name is the same (0049-MADR D3).
	for _, c := range []acpext.RetryCause{acpext.RetryOffline, acpext.RetryEmptyReply, acpext.RetryWorkspace,
		acpext.RetryQuota, acpext.RetryRateLimited, acpext.RetryAuth, acpext.RetryNotPermitted,
		acpext.RetryUnavailable, acpext.RetryTimeout, acpext.RetryCanceled, acpext.RetryOther} {
		if !slices.Contains(kinds, acpext.ErrorKind(c)) {
			t.Errorf("retry cause %q has no kind of the same name", c)
		}
	}
}
