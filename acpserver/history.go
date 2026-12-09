package acpserver

import (
	"encoding/base64"
	"encoding/json/jsontext"
	"fmt"
	"strings"

	acp "github.com/maccavelli/acp-go-sdk2"
	"github.com/maccavelli/gobble-cli/acpext"

	"github.com/maccavelli/gobble-cli/agent"
	"github.com/maccavelli/gobble-cli/compaction"
	"github.com/maccavelli/gobble-cli/jsonx"
	"github.com/maccavelli/gobble-cli/llm"
	"github.com/maccavelli/gobble-cli/llm/catalog"
	"github.com/maccavelli/gobble-cli/session"
	"github.com/maccavelli/gobble-cli/tool"
)

// sdkAPI is the api an assistant message names: the SDK gobble speaks
// through (0002-PLAN Phase 4 amendment).
const sdkAPI = "go-llmprovider-sdk"

// reasoning is llm/provider's provider data for a reasoning block or a tool
// call's signature.
type reasoning struct {
	Text      string `json:"text,omitzero"`
	Signature string `json:"signature,omitzero"`
	Encrypted string `json:"encrypted,omitzero"`
	Format    string `json:"format,omitzero"`
}

// reasoningValue is r's JSON: jsonx.Fields writes what Marshal writes for
// reasoning's omitzero strings, and cannot fail (0039-PLAN deviation 1).
func reasoningValue(r reasoning) jsontext.Value {
	return jsonx.Fields(jsonx.Field{Name: "text", Value: r.Text}, jsonx.Field{Name: "signature", Value: r.Signature},
		jsonx.Field{Name: "encrypted", Value: r.Encrypted}, jsonx.Field{Name: "format", Value: r.Format})
}

// gobbleMember is a block's extra member holding gobble's own data, which Pi
// ignores.
type gobbleMember struct {
	Gobble jsontext.Value `json:"gobble,omitzero"`
}

// extra is v under a block's gobble member. It fails only when v holds a
// jsontext.Value that is not JSON (0039-MADR D7).
func extra(v any) (jsontext.Value, error) {
	g, err := jsonx.Value(v)
	if err != nil {
		return nil, err
	}
	return jsonx.Value(gobbleMember{Gobble: g})
}

func ms(ts string) int64 {
	return parseTimestamp(ts).UnixMilli()
}

// userText is m's text blocks joined as a user entry holds them: with a
// blank line between. The entry and the live prompt share this one join, so
// the model gets the same bytes live and after a load (0037-MADR D42).
func userText(m llm.Message) string {
	var texts []string
	for _, c := range m.Content {
		if c.Type == llm.ContentText {
			texts = append(texts, c.Text)
		}
	}
	return strings.Join(texts, "\n\n")
}

// asEntry is the user message m as its entry gives it back: its text blocks
// one block, joined by userText. A message of one block or none is m, and so
// is one that holds an image, which stays where it was (0036-MADR D8).
func asEntry(m llm.Message) llm.Message {
	if len(m.Content) < 2 || messageHasImage(m) {
		return m
	}
	m.Content = []llm.Content{{Type: llm.ContentText, Text: userText(m)}}
	return m
}

// userEntryMessage is a prompt as Pi's user message: one text is a string.
// A message that holds an image is its blocks, the image's bytes base64
// (0036-MADR D8).
func userEntryMessage(m llm.Message, ts string) *session.Message {
	if !messageHasImage(m) {
		return &session.Message{Role: session.RoleUser, Content: jsonx.Quote(userText(m)), Timestamp: ms(ts)}
	}
	var blocks []session.Block
	for _, c := range m.Content {
		switch c.Type {
		case llm.ContentText:
			blocks = append(blocks, session.Block{Type: session.BlockText, Text: c.Text})
		case llm.ContentImage:
			blocks = append(blocks, session.Block{Type: session.BlockImage, MimeType: c.MediaType,
				Data: base64.StdEncoding.EncodeToString(c.Data)})
		}
	}
	msg := &session.Message{Role: session.RoleUser, Timestamp: ms(ts)}
	if err := msg.SetBlocks(blocks); err != nil {
		return &session.Message{Role: session.RoleUser, Content: jsonx.Quote(userText(m)), Timestamp: ms(ts)}
	}
	return msg
}

// messageHasImage reports whether m holds an image.
func messageHasImage(m llm.Message) bool {
	for _, c := range m.Content {
		if c.Type == llm.ContentImage {
			return true
		}
	}
	return false
}

// assistantEntryMessage is an assistant message in Pi's shape, its usage
// priced as info's (0005-PLAN F4-2a).
func assistantEntryMessage(ev agent.Message, provider, model string, info llm.Model, ts string) (*session.Message, error) {
	var blocks []session.Block
	for _, c := range ev.Message.Content {
		switch c.Type {
		case llm.ContentThinking:
			b := session.Block{Type: session.BlockThinking, Thinking: c.Text}
			var r reasoning
			if len(c.ProviderData) > 0 && jsonx.Unmarshal(c.ProviderData, &r) == nil {
				b.ThinkingSignature = r.Signature
				if r.Encrypted != "" && r.Signature == "" {
					b.ThinkingSignature, b.Redacted = r.Encrypted, r.Text == ""
				}
				u, err := extra(c.ProviderData)
				if err != nil {
					return nil, err
				}
				b.Unknown = u
			}
			blocks = append(blocks, b)
		case llm.ContentText:
			blocks = append(blocks, session.Block{Type: session.BlockText, Text: c.Text})
		case llm.ContentToolCall:
			b := session.Block{Type: session.BlockToolCall, ID: c.ToolCallID, Name: c.ToolName}
			var obj map[string]any
			if jsonx.Unmarshal([]byte(c.ToolArgs), &obj) == nil && obj != nil {
				b.Arguments = jsontext.Value(c.ToolArgs)
			} else {
				b.Arguments = jsontext.Value("{}")
				u, err := extra(map[string]string{"rawArguments": c.ToolArgs})
				if err != nil {
					return nil, err
				}
				b.Unknown = u
			}
			var r reasoning
			if len(c.ProviderData) > 0 && jsonx.Unmarshal(c.ProviderData, &r) == nil {
				b.ThoughtSignature = r.Signature
			}
			blocks = append(blocks, b)
		}
	}
	m := &session.Message{Role: session.RoleAssistant, API: sdkAPI, Provider: provider, Model: model,
		Usage: pricedUsage(ev.Usage, info), StopReason: piStop(ev.StopReason), Timestamp: ms(ts)}
	if err := m.SetBlocks(blocks); err != nil {
		return nil, err
	}
	return m, nil
}

// pricedUsage is piUsage with its cost by Pi's rule at m's price; zero when
// m has none (catalog.Price).
func pricedUsage(u llm.Usage, m llm.Model) *session.Usage {
	out := piUsage(u)
	c := catalog.Price(m, out.Input, out.Output, out.CacheRead, out.CacheWrite)
	out.Cost = session.Cost{Input: c.Input, Output: c.Output, CacheRead: c.CacheRead, CacheWrite: c.CacheWrite, Total: c.Total}
	return out
}

// imageContent is a message's image blocks as model content (0036-MADR D8).
func imageContent(blocks []session.Block) []llm.Content {
	var out []llm.Content
	for _, b := range blocks {
		if b.Type != session.BlockImage {
			continue
		}
		data, err := base64.StdEncoding.DecodeString(b.Data)
		if err != nil {
			continue
		}
		out = append(out, llm.Content{Type: llm.ContentImage, MediaType: b.MimeType, Data: data})
	}
	return out
}

// toolResultMessage is one tool call's result in Pi's shape.
func toolResultMessage(id, name, text string, isError bool, ts string) *session.Message {
	m := &session.Message{Role: session.RoleToolResult, ToolCallID: id, ToolName: name, IsError: new(isError), Timestamp: ms(ts)}
	m.SetText(text)
	return m
}

// toolResultWithImages is toolResultMessage with the result's images after
// its text, so a resumed session sends them again (0036-MADR D8).
func toolResultWithImages(id, name string, res tool.Result, ts string) *session.Message {
	m := toolResultMessage(id, name, res.Text(), res.IsError, ts)
	if len(res.Images) == 0 {
		return m
	}
	blocks, err := m.Blocks()
	if err != nil {
		return m
	}
	for _, im := range res.Images {
		blocks = append(blocks, session.Block{Type: session.BlockImage, MimeType: im.MediaType,
			Data: base64.StdEncoding.EncodeToString(im.Data)})
	}
	if err := m.SetBlocks(blocks); err != nil {
		return toolResultMessage(id, name, res.Text(), res.IsError, ts)
	}
	return m
}

func piUsage(u llm.Usage) *session.Usage {
	// Pi's input is the uncached input; llm's InputTokens, as the SDK's,
	// includes cache reads and writes (0019-MADR D2, F13).
	in := max(0, u.InputTokens-u.CacheReadTokens-u.CacheWriteTokens)
	out := &session.Usage{Input: in, Output: u.OutputTokens, CacheRead: u.CacheReadTokens, CacheWrite: u.CacheWriteTokens,
		Reasoning: u.ReasoningTokens, TotalTokens: u.InputTokens + u.OutputTokens}
	if u.Estimated {
		out.Unknown = jsontext.Value(`{"estimated":true}`)
	}
	return out
}

// piStop is llm's stop reason as Pi names it.
// piAborted and piError are Pi's stop reasons for a turn the user ended and
// one that failed, neither replayed (0025-MADR D2).
const (
	piAborted = "aborted"
	piError   = "error"
)

func piStop(s llm.StopReason) string {
	switch s {
	case llm.StopToolUse:
		return "toolUse"
	case llm.StopMaxTokens:
		return "length"
	case "":
		return piAborted
	}
	return "stop"
}

// state is what a session's entries say: the context messages, the model
// and thinking chosen, the name, and the last call's usage.
type state struct {
	history         []llm.Message
	provider, model string
	thinking, name  string
	lastUsed        int64
	results         map[string]*session.Message // tool call id → its result
	messages        []session.Entry             // the path's message entries
	context         []compaction.Projected      // the entries the model sees, and their messages
	path            []session.Entry
	todos           []tool.PlanItem     // the path's last todo list
	personality     string              // the path's last gobble.personality, or ""
	loads           map[string][]string // tool call id → what its result loaded (0012-MADR D18)
	systemPrompt    systemPromptData    // the path's last gobble.system_prompt, or zero (0054-MADR D7)
}

// replayState reads entries: model_change, thinking_level_change and the
// assistant messages along the active path set the choices, as Pi's
// buildSessionContext reads them (session-manager.ts :418-433); the name is
// Pi's (session.Name); and the history is the path's model context, which
// starts at the newest compaction's summary when there is one, with every
// entry type's messages and context edits applied as Pi applies them
// (compaction.Project), converted as Pi converts them (compaction.Convert,
// 0005-PLAN F2). The leaf is the last entry, as a load puts it.
func replayState(entries []session.Entry) state {
	return replayPath(entries, session.Path(entries))
}

// replayPath is replayState along path, a live session's: its tree's path
// from wherever its leaf is (0005-PLAN F2-2). A path with no thinking-level
// entry is at default, which sends what such a session sent when it ran
// (0074-MADR R26: "Fallback 'default'; new sessions record their start
// level (Recommended)").
func replayPath(entries, path []session.Entry) state {
	st := state{results: map[string]*session.Message{}, thinking: thinkingDefault, name: session.Name(entries), path: path,
		loads: map[string][]string{}}
	for _, e := range st.path {
		switch e.Type {
		case session.TypeModelChange:
			st.provider, st.model = e.Provider, e.ModelID
		case session.TypeThinkingLevelChange:
			st.thinking = e.ThinkingLevel
		case session.TypeCustom:
			if todos, ok := todosOf(e); ok {
				st.todos = todos
			}
			if name, ok := personalityOf(e); ok {
				st.personality = name
			}
			if sp, ok := systemPromptOf(e); ok {
				st.systemPrompt = sp
			}
			if id, names, ok := loadOf(e); ok {
				st.loads[id] = append(st.loads[id], names...)
			}
		case session.TypeMessage:
			if e.Message == nil {
				continue
			}
			st.messages = append(st.messages, e)
			if e.Message.Role == session.RoleAssistant && e.Message.Provider != "" {
				st.provider, st.model = e.Message.Provider, e.Message.Model
			}
		}
	}
	st.context = compaction.Project(compaction.Context(st.path))
	for _, p := range st.context {
		for _, m := range p.Messages {
			if m.Role == session.RoleToolResult {
				st.results[m.ToolCallID] = m
			}
			if c := compaction.Convert(m); c != nil {
				st.addMessage(c)
			}
		}
	}
	return st
}

func (st *state) addMessage(m *session.Message) {
	blocks, err := m.Blocks()
	if err != nil {
		return
	}
	switch m.Role {
	case session.RoleUser:
		var c []llm.Content
		for _, b := range blocks {
			switch b.Type {
			case session.BlockText:
				c = append(c, llm.Content{Type: llm.ContentText, Text: b.Text})
			case session.BlockImage:
				data, err := base64.StdEncoding.DecodeString(b.Data)
				if err != nil {
					continue
				}
				c = append(c, llm.Content{Type: llm.ContentImage, MediaType: b.MimeType, Data: data})
			}
		}
		st.history = append(st.history, llm.Message{Role: llm.RoleUser, Content: c})
	case session.RoleAssistant:
		if m.Usage != nil {
			st.lastUsed = m.Usage.Input + m.Usage.Output
		}
		st.history = append(st.history, llm.Message{Role: llm.RoleAssistant, Content: assistantContent(blocks),
			Origin: llm.Origin{Provider: canonicalProvider(m.Provider), Model: m.Model, Failed: m.StopReason == piError || m.StopReason == piAborted}})
	case session.RoleToolResult:
		c := llm.Content{Type: llm.ContentToolResult, ToolCallID: m.ToolCallID, ToolName: m.ToolName, Text: m.Text(), IsError: m.IsError != nil && *m.IsError,
			Loads: st.loads[m.ToolCallID]}
		content := append([]llm.Content{c}, imageContent(blocks)...)
		// Consecutive results are one tool message, as the agent sends them.
		if n := len(st.history); n > 0 && st.history[n-1].Role == llm.RoleTool {
			st.history[n-1].Content = append(st.history[n-1].Content, content...)
			return
		}
		st.history = append(st.history, llm.Message{Role: llm.RoleTool, Content: content})
	}
}

// loadOf is a gobble.tools entry's call id and the tools its result
// loaded. ok is false for any other entry, and for a load that names no
// call: one at session start, or one written before 0012-MADR D18, whose
// tools the adapter then sends as ordinary ones (D17).
func loadOf(e session.Entry) (id string, names []string, ok bool) {
	if e.Type != session.TypeCustom || e.CustomType != customTools {
		return "", nil, false
	}
	var d toolsData
	if jsonx.Unmarshal(e.Data, &d) != nil || d.CallID == "" {
		return "", nil, false
	}
	return d.CallID, d.Loaded, true
}

func assistantContent(blocks []session.Block) []llm.Content {
	var out []llm.Content
	for _, b := range blocks {
		var g gobbleMember
		if len(b.Unknown) > 0 {
			_ = jsonx.Unmarshal(b.Unknown, &g) //nolint:errcheck // no gobble member is none
		}
		switch b.Type {
		case session.BlockThinking:
			data := g.Gobble
			if len(data) == 0 && (b.ThinkingSignature != "" || b.Redacted) {
				r := reasoning{Text: b.Thinking, Signature: b.ThinkingSignature}
				if b.Redacted {
					r = reasoning{Encrypted: b.ThinkingSignature}
				}
				data = reasoningValue(r)
			}
			out = append(out, llm.Content{Type: llm.ContentThinking, Text: b.Thinking, ProviderData: data})
		case session.BlockText:
			out = append(out, llm.Content{Type: llm.ContentText, Text: b.Text})
		case session.BlockToolCall:
			args := string(b.Arguments)
			var raw struct {
				RawArguments string `json:"rawArguments"`
			}
			if len(g.Gobble) > 0 && jsonx.Unmarshal(g.Gobble, &raw) == nil && raw.RawArguments != "" {
				args = raw.RawArguments
			}
			c := llm.Content{Type: llm.ContentToolCall, ToolCallID: b.ID, ToolName: b.Name, ToolArgs: args}
			if b.ThoughtSignature != "" {
				c.ProviderData = reasoningValue(reasoning{Signature: b.ThoughtSignature})
			}
			out = append(out, c)
		}
	}
	return out
}

// replayUpdates is session/load's compact replay (0008-MADR D19 item 5) of
// what the model sees: a compaction as one agent_message_chunk with its
// summary, one user_message_chunk per user message, one
// agent_message_chunk per assistant message with its whole text, and one
// tool_call per call in its final state; a shown custom message and a bash
// execution the model sees as one user_message_chunk each, and a branch
// summary as one agent_message_chunk (0005-PLAN F2); then the path's last
// todo list as a plan, unless it is empty (0005-PLAN F1d-1). The
// session-start frames follow them, sent by the caller. With rows, for a
// client that offered session.compaction, a compaction is instead one
// completed compaction_update (0016-MADR D9).
func replayUpdates(st state, tools map[string]tool.Tool, cwd string, rows bool) []acp.SessionUpdate {
	out := replayHistory(st, tools, cwd, rows)
	if len(st.todos) > 0 {
		out = append(out, planUpdate(st.todos))
	}
	return out
}

func replayHistory(st state, tools map[string]tool.Tool, cwd string, rows bool) []acp.SessionUpdate {
	var out []acp.SessionUpdate
	for _, p := range st.context {
		for _, m := range p.Messages {
			if rows && m.Role == session.RoleCompactionSummary {
				if u, ok := replayCompaction(p.Entry); ok {
					out = append(out, u)
					continue
				}
			}
			out = append(out, replayMessage(p.Entry, m, st, tools, cwd)...)
		}
	}
	return out
}

// replayCompaction is the compaction entry e as the live compaction ended:
// completed, by the entry's id, with its summary and its tokens before
// under _meta.gobble (0016-MADR P3-Q1 to P3-Q3). It is false only when the
// _meta does not encode, and the replay then shows the text.
func replayCompaction(e session.Entry) (acp.SessionUpdate, bool) {
	u := completedUpdate(acp.CompactionId(e.ID), e.Summary)
	var meta acpext.CompactionMeta
	if e.TokensBefore != nil {
		meta.TokensBefore = *e.TokensBefore
	}
	return u, withMeta(u, meta) == nil
}

// replayMessage is one projected message's replay. A custom message whose
// display is not true, and a bash execution excluded from the context, are
// not shown, as Pi hides them.
func replayMessage(e session.Entry, m *session.Message, st state, tools map[string]tool.Tool, cwd string) []acp.SessionUpdate {
	if _, report := reportMarkOf(e); report {
		return nil // a minion's report is no user text; it is replayed as a message in spec mode (R427, R145)
	}
	switch m.Role {
	case session.RoleCompactionSummary:
		return []acp.SessionUpdate{acp.UpdateAgentMessageText(compactedText(e))}
	case session.RoleBranchSummary:
		return []acp.SessionUpdate{acp.UpdateAgentMessageText("Branch summary:\n\n" + m.Summary)}
	case session.RoleBashExecution:
		if m.ExcludeFromContext != nil && *m.ExcludeFromContext {
			return nil
		}
		return []acp.SessionUpdate{acp.UpdateUserMessageText(compaction.BashText(m))}
	case session.RoleCustom:
		if m.Display == nil || !*m.Display {
			return nil
		}
	}
	blocks, err := m.Blocks()
	if err != nil {
		return nil
	}
	var out []acp.SessionUpdate
	switch m.Role {
	case session.RoleUser, session.RoleCustom:
		if t := m.Text(); t != "" {
			out = append(out, acp.UpdateUserMessageText(t))
		}
	case session.RoleAssistant:
		t := assistantText(blocks)
		if t != "" {
			out = append(out, acp.UpdateAgentMessageText(t))
		}
		if m.StopReason == piError {
			// Pi's line for a failed call, on its own paragraph after its text,
			// or alone (0070-MADR D8).
			line := "Error: " + m.ErrorMessage
			if t != "" {
				line = "\n\n" + line
			}
			out = append(out, acp.UpdateAgentMessageText(line))
		}
		for _, b := range blocks {
			if b.Type == session.BlockToolCall {
				out = append(out, replayToolCall(b, st.results[b.ID], tools, cwd))
			}
		}
	}
	return out
}

// compactedText is a compaction as the client shows it.
func compactedText(e session.Entry) string {
	var before int64
	if e.TokensBefore != nil {
		before = *e.TokensBefore
	}
	return fmt.Sprintf("Compacted from %d tokens:\n\n%s", before, e.Summary)
}

func assistantText(blocks []session.Block) string {
	var parts []string
	for _, b := range blocks {
		if b.Type == session.BlockText && b.Text != "" {
			parts = append(parts, b.Text)
		}
	}
	return strings.Join(parts, "")
}

// replayToolCall is a call in its final state: completed or failed by its
// result, or failed when it has none (the turn was cut short).
func replayToolCall(b session.Block, result *session.Message, tools map[string]tool.Tool, cwd string) acp.SessionUpdate {
	call := tool.Call{ID: b.ID, Name: b.Name, Args: b.Arguments}
	title, kind := b.Name, acp.ToolKind(tool.KindOther)
	if t, ok := tools[b.Name]; ok {
		kind = toolKind(t.Spec().Kind)
		if d, ok := t.(tool.Describer); ok {
			title = d.Describe(call, tool.Env{Cwd: cwd})
		}
	}
	status, text := acp.ToolCallStatusFailed, "no result was recorded"
	if result != nil {
		text = result.Text()
		if result.IsError == nil || !*result.IsError {
			status = acp.ToolCallStatusCompleted
		}
	}
	return acp.StartToolCall(acp.ToolCallId(b.ID), cutTitle(title), acp.WithStartKind(kind), acp.WithStartStatus(status),
		acp.WithStartRawInput(jsonx.Splice(b.Arguments)),
		acp.WithStartContent([]acp.ToolCallContent{acp.ToolContent(acp.TextBlock(cutBytes(firstLine(text), maxSummary)))}))
}

// todoData is a gobble.todo entry's data: the list a todo call left.
type todoData struct {
	Todos []tool.PlanItem `json:"todos"`
}

// todoEntry records a call's plan, which is not nil (tool.Result.Plan). An
// empty plan is written as [], so the entry says the list was cleared.
func todoEntry(plan []tool.PlanItem) (session.Entry, error) {
	data, err := jsonx.Value(todoData{Todos: plan})
	return session.Entry{Type: session.TypeCustom, CustomType: session.CustomTodo, Data: data}, err
}

// todosOf is the list a gobble.todo entry holds, and whether it holds one.
func todosOf(e session.Entry) ([]tool.PlanItem, bool) {
	if e.Type != session.TypeCustom || e.CustomType != session.CustomTodo {
		return nil, false
	}
	var d todoData
	if err := jsonx.Unmarshal(e.Data, &d); err != nil {
		return nil, false
	}
	return d.Todos, true
}

// todosText is the todo list as /todos prints it: [x] completed, [>] in
// progress and [ ] pending, one item per line.
func todosText(plan []tool.PlanItem, none string) string {
	if len(plan) == 0 {
		return none
	}
	lines := make([]string, len(plan))
	for i, it := range plan {
		mark := "[ ]"
		switch it.Status {
		case tool.PlanCompleted:
			mark = "[x]"
		case tool.PlanInProgress:
			mark = "[>]"
		}
		lines[i] = mark + " " + it.Content
	}
	return strings.Join(lines, "\n")
}

func firstLine(s string) string {
	line, _, _ := strings.Cut(strings.TrimSpace(s), "\n")
	return line
}
