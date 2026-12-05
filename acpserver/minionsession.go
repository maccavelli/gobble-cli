package acpserver

import (
	"cmp"
	"context"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"runtime"
	"slices"

	acp "github.com/maccavelli/acp-go-sdk2"

	"github.com/maccavelli/gobble-cli/jsonx"
	sysprompt "github.com/maccavelli/gobble-cli/prompt"
	"github.com/maccavelli/gobble-cli/session"
	"github.com/maccavelli/gobble-cli/subagent"
	"github.com/maccavelli/gobble-cli/tool"
)

// metaMinion is minionNewMeta's member of _meta.gobble on the internal
// session/new (0076-MADR R18), the name acpext's MinionMeta takes on the
// wire to a client.
const metaMinion = "minion"

// minionNewMeta is _meta.gobble.minion on a minion link's session/new: the
// minion's session id, chosen by the runner (R124), where it sits, and the
// job it runs (0076-MADR R18, R328). It never leaves the process: the outer
// peer's is refused (R19). background, placement and task arrive with P6,
// P7c and P7f.
type minionNewMeta struct {
	Session     string   `json:"session,omitzero"`
	Root        string   `json:"root"`
	Parent      string   `json:"parent"`
	ParentCall  string   `json:"parentCall,omitzero"`
	Depth       int      `json:"depth"`
	Agent       string   `json:"agent,omitzero"`
	Description string   `json:"description,omitzero"`
	Provider    string   `json:"provider,omitzero"`
	Model       string   `json:"model,omitzero"`
	Thinking    string   `json:"thinking,omitzero"`
	Tools       []string `json:"tools"`
	Mode        string   `json:"mode,omitzero"`
	OmitContext bool     `json:"omitContext,omitzero"`
	Body        string   `json:"body,omitzero"`
}

// minionInfo is what makes a session a minion, fixed when it opens
// (0076-MADR R18, R328).
type minionInfo struct {
	root, parent *liveSession
	call         string // the parent's minion tool call
	depth        int    // 1 or 2
	agent        string
	description  string
	ceiling      string   // the definition's mode; the effective mode is read at each decision (R94)
	tools        []string // fixed at spawn (N4)
	omitContext  bool
	body         string // the definition's instructions
	maxToolCalls int    // subagents.maxToolCalls, for the preamble
}

// minionMark is the member a minion's session header carries,
// "gobble": {"minion": true}: session.Header keeps it among its unknown
// members, and Pi's reader ignores it. A file without it, every file
// written before 0076-MADR R336, is no minion's.
var minionMark = jsontext.Value(`{"gobble":{"minion":true}}`)

// markedMinion says h carries minionMark.
func markedMinion(h session.Header) bool {
	var m struct {
		Gobble struct {
			Minion bool `json:"minion"`
		} `json:"gobble"`
	}
	return jsonx.Unmarshal(h.Unknown, &m) == nil && m.Gobble.Minion
}

// minionRefusal is the refusal of a request naming minion id from any peer
// but a minion link (0076-MADR R148, R333, R336).
func minionRefusal(id acp.SessionId) error {
	return invalidParams(id, "session "+string(id)+" is a minion: reach it through its parent")
}

// errNoTools is R13's refusal.
var errNoTools = errors.New("the minion would run with no tools")

// readMinion reads and checks the internal session/new's minion member: it
// must decode, name a live parent that is the live root it names or one of
// that root's minions, at depth 1 or 2, with tools; a job on a provider
// other than the run's needs ProviderFor (0076-MADR R327, R328). Its error
// is the refusal's reason.
func (a *Agent) readMinion(v any) (minionNewMeta, *minionInfo, error) {
	m, ok := jsonx.Member[minionNewMeta](map[string]any{metaMinion: v}, metaMinion)
	if !ok {
		return m, nil, errors.New("minion: _meta.gobble.minion is not a minion's description")
	}
	a.mu.Lock()
	root, parent := a.sessions[acp.SessionId(m.Root)], a.sessions[acp.SessionId(m.Parent)]
	a.mu.Unlock()
	// under: root is a live root, and parent is it or one of its minions.
	under := root != nil && root.minion == nil && parent != nil && (parent == root || parent.minion != nil && parent.minion.root == root)
	switch {
	case parent == nil:
		return m, nil, fmt.Errorf("minion: unknown parent session %s", m.Parent)
	case !under:
		return m, nil, fmt.Errorf("minion: parent %s is neither root %s nor one of its minions", m.Parent, m.Root)
	case m.Depth != 1 && m.Depth != 2:
		return m, nil, fmt.Errorf("minion: depth must be 1 or 2, have %d", m.Depth)
	case len(m.Tools) == 0:
		return m, nil, fmt.Errorf("minion: %w", errNoTools)
	case m.Provider != "" && m.Provider != a.models().Provider && a.providerFor == nil:
		return m, nil, fmt.Errorf("minion: provider %s cannot be built in this run: no provider switch is offered", m.Provider)
	case !knownCeiling(m.Mode):
		return m, nil, fmt.Errorf("minion: unknown mode %q", m.Mode)
	}
	return m, &minionInfo{root: root, parent: parent, call: m.ParentCall, depth: m.Depth, agent: m.Agent, description: m.Description,
		ceiling: m.Mode, tools: m.Tools, omitContext: m.OmitContext, body: m.Body}, nil
}

// asMinion makes s, a new session, the minion m describes: the job's model
// and level, never the run's override (R326), on the job's provider (R327),
// with no voice (R23) and the preamble's tool-call cap. It takes its
// parent's document, which a parent with none takes then too (R88, R355),
// and its parent's live retry (R358) and compaction (R357) settings. Its
// mode is fixed now, from its parent's and its ceiling, never the run's
// start mode (R94, R368).
func (a *Agent) asMinion(s *liveSession, m minionNewMeta, info *minionInfo, ss SessionSettings) {
	info.maxToolCalls = ss.Subagents.MaxToolCalls
	s.minion, s.voice = info, nil
	s.model, s.think = m.Model, cmp.Or(m.Thinking, thinkingDefault)
	if m.Provider != a.models().Provider {
		s.providerID = m.Provider
	}
	if d := a.dataOf(info.parent); d != nil {
		s.data.Store(d)
	}
	p := info.parent
	a.mu.Lock()
	defer a.mu.Unlock()
	s.retry = p.retry
	s.compaction, s.autoCompactOff = p.compaction, p.autoCompactOff
	s.mode = minionMode(p.mode, info.ceiling)
}

// openMinion opens job's minion session, id, under parent, through the
// root's link: a session/new whose _meta.gobble.minion describes it, with
// the parent's cwd and additional directories and no system prompt
// (0076-MADR R18, R126, R328). It returns the session.
func (a *Agent) openMinion(ctx context.Context, parent *liveSession, job subagent.Job, id acp.SessionId) (*liveSession, error) {
	root := parent
	if parent.minion != nil {
		root = parent.minion.root
	}
	l, err := a.linkFor(ctx, root)
	if err != nil {
		return nil, err
	}
	m := minionNewMeta{Session: string(id), Root: string(root.id), Parent: string(parent.id), ParentCall: job.ParentCall,
		Depth: job.Depth, Agent: job.Spec.Name, Description: job.Request.Description, Provider: job.Model.Ref.Provider,
		Model: job.Model.Ref.Model, Thinking: job.Model.Thinking, Tools: job.Tools, Mode: job.Mode,
		OmitContext: job.Spec.OmitContext, Body: job.Spec.Prompt}
	req := acp.NewSessionRequest{Cwd: parent.cwd, AdditionalDirectories: parent.dirs, McpServers: []acp.McpServer{},
		Meta: map[string]any{gobble: map[string]any{metaMinion: m}}}
	resp, err := l.conn.NewSession(ctx, req)
	if err != nil {
		return nil, err
	}
	a.mu.Lock()
	s := a.sessions[resp.SessionId]
	a.mu.Unlock()
	if s == nil {
		return nil, fmt.Errorf("minion: session %s closed as it opened", resp.SessionId)
	}
	return s, nil
}

// minionTools are the tools a minion of parent may have: the parent's
// prompt tools after visible(…) (G19), less todo, exit_plan_mode and
// request_permissions (G17, G18); then the definition's disallowedTools
// removed; then only its tools kept, when it names any (0076-MADR R22). An
// empty set is R13's refusal. Depth 2's removals are P7's (R32).
func (a *Agent) minionTools(ctx context.Context, parent *liveSession, spec subagent.Spec) ([]string, error) {
	offered, _ := a.turnTools(ctx, a.connOf(parent), parent)
	var names []string
	for _, t := range offered {
		n := t.Spec().Name
		switch {
		case n == todoTool, n == exitPlanTool, n == requestPermissionsTool:
		case slices.Contains(spec.DisallowedTools, n):
		case spec.Tools != nil && !slices.Contains(spec.Tools, n):
		default:
			names = append(names, n)
		}
	}
	if len(names) == 0 {
		return nil, errNoTools
	}
	return names, nil
}

// todoTool is the built-in todo list, which no minion has (0017-MADR D15).
const todoTool = "todo"

// onlyTools are tools with only the names in names, in tools' order.
func onlyTools(tools []tool.Tool, names []string) []tool.Tool {
	var out []tool.Tool
	for _, t := range tools {
		if slices.Contains(names, t.Spec().Name) {
			out = append(out, t)
		}
	}
	return out
}

// minionSections are a minion's system prompt sections (0076-MADR R324):
// prompt.BuildMinion's, from the session's own minionInfo, its cwd and the
// context files unless omitContext. Each diagnostic is logged once.
func (a *Agent) minionSections(s *liveSession) []sysprompt.Section {
	o, info := a.prompt, s.minion
	var files []sysprompt.File
	if !o.NoContextFiles && !info.omitContext {
		f, diags := sysprompt.ContextFiles(o.ConfigDir, s.cwd)
		files = f
		a.note(s, diags)
	}
	return sysprompt.BuildMinion(sysprompt.MinionOptions{MaxToolCalls: info.maxToolCalls,
		CanNest: info.depth == 1 && a.limits.MaxDepth == 2, Body: info.body, Tools: info.tools, ContextFiles: files,
		Cwd: cmp.Or(o.cwd, s.cwd), GOOS: cmp.Or(o.GOOS, runtime.GOOS)})
}
