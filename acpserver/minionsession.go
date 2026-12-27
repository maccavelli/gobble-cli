package acpserver

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"runtime"
	"slices"

	acp "github.com/maccavelli/acp-go-sdk2"

	sysprompt "github.com/maccavelli/gobble-cli/prompt"
	"github.com/maccavelli/gobble-cli/subagent"
	"github.com/maccavelli/gobble-cli/tool"
)

// minionInfo is what makes a session a minion, fixed when it opens
// (0076-MADR R328; 0089-MADR BR20).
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

// minionRefusal is the refusal of a request naming minion id from a client:
// a client reaches a minion only through its parent (0076-MADR R148, R333,
// R336).
func minionRefusal(id acp.SessionId) error {
	return invalidParams(id, "session "+string(id)+" is a minion: reach it through its parent")
}

// minionOpen is what newSessionOn's minion path is given by the direct open:
// the job and its checked minion (0089-MADR BR20).
type minionOpen struct {
	job  subagent.Job
	info *minionInfo
}

// refuseTracked refuses -32602 a fork or clone of a minion session whose run
// is still live, queued or running, read from its root's tree (trackedRun):
// it is forked or cloned once it ends (0076-MADR R431, Q196; 0089-MADR T8).
// Any other session is served.
func (a *Agent) refuseTracked(s *liveSession) error {
	if s.minion == nil || a.trackedRun(s.minion.root, string(s.id)) == nil {
		return nil
	}
	return invalidParams(s.id, "session "+string(s.id)+" is a minion whose run is in progress: fork or clone it after it ends")
}

// errNoTools is R13's refusal.
var errNoTools = errors.New("the minion would run with no tools")

// minionInfoOf is job's minion, id, under parent, checked as the link's
// session/new checked it, now an internal guard of the job (0089-MADR BR20):
// a live parent that is root, a live root, or one of its minions, at depth 1
// or 2, with tools; a job on a provider other than the run's needs
// ProviderFor; a known ceiling (0076-MADR R327, R328, R368). A refusal is
// -32602 with the same reasons.
func (a *Agent) minionInfoOf(root, parent *liveSession, job subagent.Job, id acp.SessionId) (*minionInfo, error) {
	a.mu.Lock()
	parentLive, rootLive := a.liveLocked(parent), a.sessions[root.id] == root
	a.mu.Unlock()
	// under: root is a live root, and parent is it or one of its minions.
	under := rootLive && root.minion == nil && (parent == root || parent.minion != nil && parent.minion.root == root)
	var err error
	switch provider := job.Model.Ref.Provider; {
	case !parentLive:
		err = fmt.Errorf("minion: unknown parent session %s", parent.id)
	case !under:
		err = fmt.Errorf("minion: parent %s is neither root %s nor one of its minions", parent.id, root.id)
	case job.Depth != 1 && job.Depth != 2:
		err = fmt.Errorf("minion: depth must be 1 or 2, have %d", job.Depth)
	case len(job.Tools) == 0:
		err = fmt.Errorf("minion: %w", errNoTools)
	case provider != "" && provider != a.models().Provider && a.providerFor == nil:
		err = fmt.Errorf("minion: provider %s cannot be built in this run: no provider switch is offered", provider)
	case !knownCeiling(job.Mode):
		err = fmt.Errorf("minion: unknown mode %q", job.Mode)
	}
	if err != nil {
		return nil, invalidParams(id, err.Error())
	}
	return &minionInfo{root: root, parent: parent, call: job.ParentCall, depth: job.Depth, agent: job.Spec.Name,
		description: job.Request.Description, ceiling: job.Mode, tools: job.Tools, omitContext: job.Spec.OmitContext,
		body: job.Spec.Prompt}, nil
}

// asMinion makes s, a new session, the minion of job: the job's model and
// level, never the run's override (R326), on the job's provider (R327),
// with no voice (R23) and the preamble's tool-call cap. It takes its
// parent's document, which a parent with none takes then too (R88, R355),
// and its parent's live retry (R358) and compaction (R357) settings. Its
// mode is fixed now, from its parent's and its ceiling, never the run's
// start mode (R94, R368).
func (a *Agent) asMinion(s *liveSession, job subagent.Job, info *minionInfo, ss SessionSettings) {
	info.maxToolCalls = ss.Subagents.MaxToolCalls
	s.minion, s.voice = info, nil
	s.model, s.think = job.Model.Ref.Model, cmp.Or(job.Model.Thinking, thinkingDefault)
	if job.Model.Ref.Provider != a.models().Provider {
		s.providerID = job.Model.Ref.Provider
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

// openMinion opens job's minion session, id, under parent, directly: what
// the link's session/new did, with no wire (0089-MADR BR20). The root's
// minionConn is taken, or made for a live root (BR23, BR61a); the job is
// checked (minionInfoOf); the session is made by newSessionOn's minion path,
// with the parent's cwd and additional directories, no system prompt and no
// name (0076-MADR R126, R328), on a peer of its own whose conn is the root's
// minionConn and whose client offers the root's files and terminal alone,
// read now (0089-MADR BR15, BR16). It returns the session, read from the
// root's set.
func (a *Agent) openMinion(ctx context.Context, parent *liveSession, job subagent.Job, id acp.SessionId) (*liveSession, error) {
	root := parent
	if parent.minion != nil {
		root = parent.minion.root
	}
	c, err := a.connFor(ctx, root)
	if err != nil {
		return nil, err
	}
	info, err := a.minionInfoOf(root, parent, job, id)
	if err != nil {
		return nil, err
	}
	caps := a.clientOf(root)
	pr := &peer{conn: c, client: acp.ClientCapabilities{Fs: caps.Fs, Terminal: caps.Terminal}}
	req := acp.NewSessionRequest{Cwd: parent.cwd, AdditionalDirectories: parent.dirs, McpServers: []acp.McpServer{}}
	resp, err := a.createSession(ctx, pr, req, newSessionMeta{SessionID: string(id)}, &minionOpen{job: job, info: info})
	if err != nil {
		return nil, err
	}
	a.mu.Lock()
	s := root.minions[resp.SessionId] // its root keeps it (0089-MADR BR38, BR61a)
	a.mu.Unlock()
	if s == nil {
		return nil, fmt.Errorf("minion: session %s closed as it opened", resp.SessionId)
	}
	return s, nil
}

// minionTools are the tools a minion of parent may have: the parent's
// prompt tools after visible(…) (G19), less todo, exit_plan_mode and
// request_permissions (G17, G18); then the definition's disallowedTools
// removed; then only its tools kept, when it names any (0076-MADR R22). The
// minion tool's name is kept, for the definition's filter, when parent is a
// root that offers it and subagents.maxDepth is 2, so a depth-1 minion is
// offered minion only when its definition allows it; a depth-2 minion's set
// never holds it (0076-MADR R32; 0089-MADR A5, BR138). A set with no tool
// but minion is R13's refusal, as an empty one: the minion tool is no tool
// to do the task with.
func (a *Agent) minionTools(ctx context.Context, parent *liveSession, spec subagent.Spec) ([]string, error) {
	offered, _ := a.turnTools(ctx, a.connOf(parent), parent)
	candidates := make([]string, 0, len(offered)+1)
	for _, t := range offered {
		candidates = append(candidates, t.Spec().Name)
	}
	if parent.minion == nil && a.offersMinions(parent) && a.limits.MaxDepth == 2 {
		candidates = append(candidates, minionToolName)
	}
	var names []string
	for _, n := range candidates {
		switch {
		case n == todoTool, n == exitPlanTool, n == requestPermissionsTool:
		case slices.Contains(spec.DisallowedTools, n):
		case spec.Tools != nil && !slices.Contains(spec.Tools, n):
		default:
			names = append(names, n)
		}
	}
	if len(names) == 0 || slices.Equal(names, []string{minionToolName}) {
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
