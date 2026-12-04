package acpserver

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"time"

	acp "github.com/maccavelli/acp-go-sdk2"

	"github.com/maccavelli/gobble-cli/mcpclient"
	"github.com/maccavelli/gobble-cli/tool"
)

// DefaultStartupWait is how long a session's first prompt waits for MCP
// servers still connecting, as in Pi.
const DefaultStartupWait = 10 * time.Second

// MCPOptions configure the MCP servers sessions connect to (0002-PLAN
// Phase 5).
type MCPOptions struct {
	// Config is the mcp.json read at each session start; "" reads none.
	Config string
	// Off connects no server, from the file or the session: the CLI's
	// tool flags left no MCP tool selectable.
	Off bool
	// Allow reports whether an MCP tool, by its mcp__ name, is offered;
	// nil offers every one.
	Allow func(name string) bool
	// UserAgent is the User-Agent of HTTP requests (0003-MADR).
	UserAgent string
	// StartupWait bounds the first prompt's wait; zero is
	// DefaultStartupWait.
	StartupWait time.Duration
	// Getenv resolves the file's $NAME values; nil is os.Getenv.
	Getenv func(string) string
}

// liveMCP is a session's MCP servers and what has been reported of them.
// A minion's is its own, over its root's manager, which it never closes
// (0076-MADR R20, R353, R354).
type liveMCP struct {
	m        *mcpclient.Manager
	notes    []note // config errors and exposure notes, logged once
	waited   bool
	reported map[string]bool
	wait     time.Duration // the first prompt's start-up wait
	shared   bool          // m is a root's, which only the root's close closes
}

// mcpFor is a new session's MCP: a minion's is a liveMCP of its own over
// its root's manager, starting no server and reporting none of the root's
// notes again; any other session's starts its servers (0076-MADR R20,
// R353).
func (a *Agent) mcpFor(ctx context.Context, s *liveSession, info *minionInfo, servers []mcpclient.Server, notes []note, ss SessionSettings) *liveMCP {
	if info != nil {
		root := info.root.mcp
		if root == nil {
			return nil
		}
		return &liveMCP{m: root.m, reported: map[string]bool{}, wait: ss.MCPStartupWait, shared: true}
	}
	return a.startMCP(ctx, s.cwd, servers, notes, ss)
}

// note is one start-up diagnostic: a config error, or a server whose
// exposure settings are not applied yet.
type note struct {
	exposure bool
	text     string // the error, or the server's name
}

// mcpServers are a session's servers: the file's, in file order, with a
// server the session names the same replacing it in place, then the
// session's others in request order. An entry the agent does not offer is
// invalid params.
func (a *Agent) mcpServers(id acp.SessionId, req []acp.McpServer) ([]mcpclient.Server, []note, error) {
	if a.mcp.Off {
		return nil, nil, nil
	}
	var (
		servers []mcpclient.Server
		notes   []note
	)
	if a.mcp.Config != "" {
		c := mcpclient.Load(a.mcp.Config)
		servers = c.Servers
		for _, e := range c.Errors {
			notes = append(notes, note{text: e})
		}
	}
	for _, r := range req {
		s, err := sessionServer(r)
		if err != nil {
			return nil, nil, invalidParams(id, err.Error())
		}
		if i := slices.IndexFunc(servers, func(x mcpclient.Server) bool { return x.Name == s.Name }); i >= 0 {
			servers[i] = s
			continue
		}
		servers = append(servers, s)
	}
	for _, s := range servers {
		if s.Enabled && (s.Exposure != "" || len(s.ToolExposure) > 0) {
			notes = append(notes, note{exposure: true, text: s.Name})
		}
	}
	return servers, notes, nil
}

// sessionServer converts one ACP server. SSE and ACP-transport servers
// are not offered, so a client must not send them.
func sessionServer(r acp.McpServer) (mcpclient.Server, error) {
	switch {
	case r.Stdio != nil:
		env := make([]mcpclient.Pair, len(r.Stdio.Env))
		for i, e := range r.Stdio.Env {
			env[i] = mcpclient.Pair{Name: e.Name, Value: e.Value}
		}
		return mcpclient.SessionStdio(r.Stdio.Name, r.Stdio.Command, r.Stdio.Args, env)
	case r.Http != nil:
		headers := make([]mcpclient.Pair, len(r.Http.Headers))
		for i, h := range r.Http.Headers {
			headers[i] = mcpclient.Pair{Name: h.Name, Value: h.Value}
		}
		return mcpclient.SessionHTTP(r.Http.Name, r.Http.Url, headers)
	}
	// SSE and ACP servers never arrive: gobble does not advertise them, and
	// the SDK refuses an unadvertised transport first (0019-MADR D7).
	return mcpclient.Server{}, errors.New("an MCP server has no transport")
}

// startMCP starts a session's servers in the background, with the
// session's start-up wait and stop timings (0018-MADR D17).
func (a *Agent) startMCP(ctx context.Context, cwd string, servers []mcpclient.Server, notes []note, ss SessionSettings) *liveMCP {
	if len(servers) == 0 && len(notes) == 0 {
		return nil
	}
	m := mcpclient.Start(ctx, servers, mcpclient.Options{
		Cwd: cwd, ClientName: gobble, ClientVersion: a.version, UserAgent: a.mcp.UserAgent, Getenv: a.mcp.Getenv,
		StopGrace: ss.MCPStopGrace, StopTimeout: ss.MCPStopTimeout,
	})
	return &liveMCP{m: m, notes: notes, reported: map[string]bool{}, wait: ss.MCPStartupWait}
}

// tools are the MCP tools for a prompt, then the MCP resource tools while
// a connected server offers resources, each kept by the tool filter. The
// session's first prompt waits for servers still connecting, up to the
// start-up wait; then each problem is logged once, when first seen, and kept
// as a notice for a client that offered notices (0016-MADR D8).
func (a *Agent) mcpTools(ctx context.Context, s *liveSession) []tool.Tool {
	l := s.mcp
	if l == nil {
		return nil
	}
	first := !l.waited
	if first {
		l.waited = true
		wctx, cancel := context.WithTimeout(ctx, l.wait)
		if err := l.m.Wait(wctx); err != nil {
			a.logger.DebugContext(ctx, "mcp: start-up wait ended", slog.String("reason", err.Error()))
		}
		cancel()
		for _, n := range l.notes {
			if n.exposure {
				const msg = "mcp: exposure and toolExposure apply from 0005-PLAN F8; its tools are declared directly"
				a.logger.WarnContext(ctx, msg, slog.String("server", n.text))
				a.queueNotice(s, acp.NoticeSeverityWarning, msg, n.text)
			} else {
				a.logger.WarnContext(ctx, "mcp: config error", slog.String("error", n.text))
				a.queueNotice(s, acp.NoticeSeverityWarning, "mcp: config error", n.text)
			}
		}
	}
	for _, st := range l.m.Statuses() {
		if l.reported[st.Name] {
			continue
		}
		switch st.State {
		case mcpclient.StateFailed, mcpclient.StateNeedsAuth:
			l.reported[st.Name] = true
			line := mcpclient.FirstLine(st.Error)
			a.logger.WarnContext(ctx, "mcp: server needs attention", slog.String("server", st.Name),
				slog.String("state", string(st.State)), slog.String("error", line))
			a.queueNotice(s, acp.NoticeSeverityWarning, "mcp: server needs attention", st.Name+": "+string(st.State)+": "+line)
		case mcpclient.StateConnecting:
			if first {
				const msg = "mcp: server still connecting; its tools join a later prompt"
				a.logger.WarnContext(ctx, msg, slog.String("server", st.Name))
				a.queueNotice(s, acp.NoticeSeverityInfo, msg, st.Name)
			}
		}
	}
	tools := l.m.Tools(a.mcp.Allow)
	a.reportSchemas(ctx, s, tools)
	for _, t := range l.m.ResourceTools() {
		if a.mcp.Allow == nil || a.mcp.Allow(t.Spec().Name) {
			tools = append(tools, t)
		}
	}
	return tools
}

// schemaWarning is the title of the warning and notice for a tool whose
// root union gobble could not rewrite (0060-MADR D4).
const schemaWarning = "mcp: tool schema sent as the server gave it"

// reportSchemas tells of what the rule of 0060-MADR D2 did to the schemas of
// offered, the session's MCP tools after the tool filter, once per session
// for each tool: a debug record for a tool whose schema was rewritten, and
// for one it could not rewrite that some providers refuse, a warning record
// and, for a client that offered notices, a notice, naming the remedy (D4).
// A tool the session's permission rules hide is not sent, so it is not
// reported: that remedy ends the warning, as leaving the tool out does.
func (a *Agent) reportSchemas(ctx context.Context, s *liveSession, offered []tool.Tool) {
	l := s.mcp
	sent := map[string]bool{}
	for _, t := range visible(withDefaults(a.rulesOf(s), offered, a.modeOf(s)), offered) {
		sent[t.Spec().Name] = true
	}
	for _, n := range l.m.RewrittenTools(a.mcp.Allow) {
		key := "tool schema rewritten: " + n.Name
		if l.reported[key] || !sent[n.Name] {
			continue
		}
		l.reported[key] = true
		a.logger.DebugContext(ctx, "mcp: tool schema rewritten", slog.String("server", n.Server), slog.String("tool", n.Tool),
			slog.String("rule", "each branch of the root union typed object, with the root's object keywords"))
	}
	for _, n := range l.m.FlaggedTools(a.mcp.Allow) {
		key := "tool schema flagged: " + n.Name
		if l.reported[key] || !sent[n.Name] {
			continue
		}
		l.reported[key] = true
		remedy := "leave the tool out with --exclude-tools " + n.Name + ", or add a permission rule that denies it with no pattern"
		a.logger.WarnContext(ctx, schemaWarning, slog.String("server", n.Server), slog.String("tool", n.Tool),
			slog.String("reason", n.Reason), slog.String("remedy", remedy))
		a.queueNotice(s, acp.NoticeSeverityWarning, schemaWarning, n.Server+"/"+n.Tool+": "+n.Reason+". To avoid a refusal, "+remedy+".")
	}
}

// closeMCP closes a session's servers, but not a minion's, which are its
// root's (0076-MADR R354). A server's exit status is logged, not returned:
// closing the session has succeeded.
func (a *Agent) closeMCP(l *liveMCP) {
	if l == nil || l.shared {
		return
	}
	if err := l.m.Close(); err != nil {
		a.logger.Debug("mcp: close", slog.String("error", err.Error()))
	}
}
