package acpserver

import (
	"cmp"
	"context"
	"encoding/base64"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	mathbig "math/big"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode"
	"unicode/utf8"
	"uuid"

	acp "github.com/maccavelli/acp-go-sdk2"
	"github.com/maccavelli/gobble-cli/acpext"

	"github.com/maccavelli/gobble-cli/agent"
	"github.com/maccavelli/gobble-cli/command"
	"github.com/maccavelli/gobble-cli/compaction"
	"github.com/maccavelli/gobble-cli/internal/fsx"
	"github.com/maccavelli/gobble-cli/jsonx"
	"github.com/maccavelli/gobble-cli/llm"
	"github.com/maccavelli/gobble-cli/llm/catalog"
	"github.com/maccavelli/gobble-cli/llm/provider"
	"github.com/maccavelli/gobble-cli/permission"
	"github.com/maccavelli/gobble-cli/personality"
	sysprompt "github.com/maccavelli/gobble-cli/prompt"
	"github.com/maccavelli/gobble-cli/session"
	"github.com/maccavelli/gobble-cli/session/jsonl"
	"github.com/maccavelli/gobble-cli/subagent"
	"github.com/maccavelli/gobble-cli/tool"
	"github.com/maccavelli/gobble-cli/tool/builtin"
)

// gobble is the agent's name, and the _meta key of gobble's own members.
const gobble = acpext.MetaKey

// closeWait is session/close's one deadline for its root's turn and its
// runs, past which a run is abandoned and sealed out of the log (0005-PLAN
// F4-3c-1; 0089-MADR L3, MR2). It also bounds a cancelled turn's wait for
// its runs and a cancelled foreground call's wait for its run (T4, T5), and
// each terminal release, from its own send (BR111, BR114, BR123, BR124). The
// input's end ends each of those waits at once (L22).
var closeWait = 5 * time.Second

// exitWait is Agent.Close's one deadline for every tree, shorter than the
// grace gobble's CLI gives its in-process runner (acpclient's Start:
// closeTimeout / 2), so with a deaf run Serve returns inside the runner's
// first step and the CLI's close sees no error (0089-MADR L21, MR2).
var exitWait = 1500 * time.Millisecond

// keyReason is the reason member of an error's data, acpext.ErrorData's
// Reason, by which the tests read a refusal.
const keyReason = "reason"

// errData is d as an error's JSON-RPC data: its members sorted, each
// invalid UTF-8 byte written as U+FFFD, as jsonx.Strings wrote the maps it
// replaces (0039-MADR D14; 0042-MADR A3). A struct of strings cannot fail
// to encode under jsonx's options; if it did, the data says why.
func errData(d acpext.ErrorData) jsontext.Value {
	b, err := jsonx.Value(d)
	if err != nil {
		return jsonx.Strings(map[string]string{keyReason: err.Error()})
	}
	return b
}

// ErrNoProvider is a prompt's error when Options.Provider is nil.
var ErrNoProvider = errors.New("acpserver: no model provider configured")

// Options configure an Agent.
type Options struct {
	// Version is agentInfo.version: SemVer on every build (0008-MADR D19
	// item 1), as internal/buildinfo reports it.
	Version string
	// NewID makes session ids. The default is a UUIDv7.
	NewID func() string
	// Provider builds the model provider. It is called on the first prompt,
	// so initialize and session/new need no credential and make no network
	// call (0008-MADR D19 item 6). An error matching llm.ErrAuth answers the
	// prompt with auth_required. It is called once per session, with the
	// session's ACP id, so each session has its own provider and session id
	// (0021-MADR D4), and with the session's retry settings (0005-PLAN F5-1).
	// data is the session's models.dev document, nil for none, which the
	// provider is built with (0072-MADR D17, D19, M86, "Builders take the
	// document (Recommended)"); initialize's image check, which has no
	// session, passes the current one.
	Provider func(data *provider.ModelData, sessionID string, retry llm.Retry) (llm.Provider, error)
	// Models is the model choice offered as the model config option. Nil
	// offers none.
	Models func() ModelChoice
	// ProviderFor builds provider id's model for a session switched to it,
	// with the session's document, id and retry settings (0025-MADR D1;
	// 0072-MADR M86). Nil offers no switch to another provider.
	ProviderFor func(data *provider.ModelData, id, sessionID string, retry llm.Retry) (llm.Provider, error)
	// Remember is told each model the user chooses, as a provider/model ref,
	// by /model or the model option, for the recent models (0025-MADR D3).
	// Nil remembers nothing.
	Remember func(ref string)
	// SaveRefusal records a learned reasoning refusal for provider id
	// (0036-MADR D4). Nil records none.
	SaveRefusal func(providerID string, refusal llm.ReasoningRefusal)
	// CredentialGeneration is provider id's credential generation, which
	// advances when its credential changes, by a sign-in or a sign-out; a
	// mark a refused turn set holds only while the generation is the one
	// it was set under (0025-MADR D4, D6). Nil keeps a mark for the
	// agent's life.
	CredentialGeneration func(id string) uint64
	// PlanConsent is provider id's background-use consent, read now from the
	// stored session: whether it is a session that needs the consent, and
	// whether the user granted it. It is asked at each title and each
	// automatic compaction, so a withdrawal applies from the next request in
	// every process; an error is no grant, and nothing is made (0052-MADR
	// D2). Nil gates nothing.
	PlanConsent func(id string) (ConsentState, error)
	// SearchModels is the SDK's matcher over a provider's models, for /model
	// with words (0025-MADR D5). Nil matches words in each ref and name.
	SearchModels func(provider string, models []string, query string) []string
	// ModelInfo is what the catalog knows of a provider's model: its levels,
	// window and price (0005-PLAN F4-2a), read from data, the session's
	// models.dev document; nil is the current one, as for a read no session
	// makes (0072-MADR D19, M80, "Hooks take the session's document
	// (Recommended)"). Nil knows nothing, so every model offers default and
	// off to xhigh, with no window and no price (0074-MADR R25).
	ModelInfo func(data *provider.ModelData, provider, model string) llm.Model
	// ModelData is the process's current models.dev document, nil while
	// there is none: each session takes it when it is created, loaded or
	// forked and keeps it until it ends; a session that began with none
	// takes the first one there is and keeps it (0072-MADR D19, M60, M61).
	// Nil gives every session none.
	ModelData func() *provider.ModelData
	// ModelDataLine is /context's and /session's line for a session's
	// document, nil for none, after the output limit's line (0072-MADR D12,
	// M37). Nil shows no line.
	ModelDataLine func(data *provider.ModelData) string
	// Discover reads every source of a provider's model's limits, so that
	// ModelInfo then reads what the service states. It is started in the
	// background, with a context the session's close cancels, when a
	// session's model is set (new, loaded or resumed, its title model too)
	// and on a model switch; each call waits for its own model's: a turn,
	// /compact and _gobble/compact for the session's model, the title in
	// the background for the title model's; a cancel ends that wait with
	// the call. Its context ends after 10 seconds, and a call waits no
	// longer whether it returns or not; a close waits for it to return, up
	// to the wait a close gives a title. It may be called concurrently, for
	// several sessions and models. Its error is logged at debug. Nil
	// discovers nothing (0066-MADR D1, D2, S8, S40; 0071-MADR P37, P40).
	// data is the session's models.dev document, nil for none, which the
	// discovery reads, as every lookup for the session does (0072-MADR D17,
	// its ninth addition).
	Discover func(ctx context.Context, data *provider.ModelData, provider, model string) error
	// SaveObservation records a cap a service stated for providerID's model
	// when it refused a call's output limit, which the call (a turn's, a
	// summary's or a title's) was sent again at, for later runs; CallOutput a
	// completed call's output tokens, as the service reported them, which drop
	// a saved cap of its model they exceed; model is the one a cap learned for
	// the call's model was saved under, else the call's. Nil records nothing
	// (0066-MADR D7; 0071-MADR P19, P25, P34, P43, P49, P52).
	SaveObservation func(providerID string, o llm.LimitObservation)
	CallOutput      func(providerID, model string, outputTokens int)
	// CachedLimits are a provider's model's limits as they are cached now:
	// it must start no request. The model option's descriptions read it,
	// with the session's document, as ModelInfo takes it. Nil describes
	// nothing (0066-MADR D6, S19; 0071-MADR P46; 0072-MADR M80).
	CachedLimits func(data *provider.ModelData, provider, model string) llm.Limits
	// Override is the run's own model and thinking level, which win over
	// every session's, new, forked, loaded or resumed (0005-PLAN F4-2c).
	// Zero leaves each session its own.
	Override Override
	// Tools are the agent's tools. Nil is builtin.Tools(); an empty, non-nil
	// slice is none.
	Tools []tool.Tool
	// NoRequestPermissions leaves request_permissions out of every session,
	// as the tool flags may (0005-PLAN F6-5 deviation 1).
	NoRequestPermissions bool
	// Store keeps sessions. Nil keeps them in memory.
	Store session.Store
	// Now is the clock entries are stamped with. Nil is time.Now.
	Now func() time.Time
	// MCP configures the MCP servers sessions connect to.
	MCP MCPOptions
	// Subagents are the minion limits read once at process start (0076-MADR
	// R312): subagents.maxConcurrent and subagents.maxDepth.
	Subagents SubagentLimits
	// Compaction is /compact's settings. Zero is Pi's defaults
	// (compaction.DefaultSettings).
	Compaction compaction.Settings
	// Logger receives diagnostics, such as MCP servers that need attention.
	// Nil discards them; Serve passes its own.
	Logger *slog.Logger
	// Prompt configures the system prompt (0005-PLAN F3-1).
	Prompt PromptOptions
	// Settings gives a session's settings when it starts, by its working
	// directory (0018-MADR D17). Nil is today's defaults.
	Settings func(cwd string) SessionSettings
	// Auth is what ACP authentication offers (0016-MADR A2). Zero offers
	// nothing.
	Auth AuthOptions
	// SaveSetting writes a key's value to the global settings, as gobble
	// config set does, for _gobble/set_auto_retry (0005-PLAN F5-1 decision
	// 6). Nil writes nothing.
	SaveSetting func(path, value string) error
	// Personalities are the personalities a session may take, the
	// built-ins and the user's (0022-PLAN P3). Nil is the built-ins.
	Personalities *personality.Set
	// CompactionPrompts are the user's compaction prompts; empty ones are
	// gobble's (0005-PLAN F5-4 decision 8).
	CompactionPrompts compaction.Prompts
	// Title is the small model that names a new session from its first
	// prompt; zero names none (0005-PLAN F5-5).
	Title TitleOptions
	// Trust is /trust's store; zero saves nothing (0005-PLAN F6-1).
	Trust TrustOptions
	// Permissions are where rules are saved (0005-PLAN F6-2b).
	Permissions PermissionOptions

	// treeHooks, set only by tests of this package, are the hooks each
	// root's tree is made with at the root's open, so a test passes them
	// before it opens a root; nil outside tests, where nothing can set it
	// (0089-MADR BR35, BR61a's 2026-12-23 amendment).
	treeHooks *subagent.Hooks
	// onNew, set only by tests of this package, is given the Agent New made,
	// before it is served, so a test of Serve sets the Agent's own test hooks
	// (0089-PLAN "Timing"); nil outside tests.
	onNew func(*Agent)
}

// Agent is gobble's acp.Agent.
type Agent struct {
	// AgentRefusals answers the gated methods gobble does not offer,
	// session/delete and logout, "method not found"; its own CloseSession,
	// ListSessions and ResumeSession take precedence (0014-MADR D3,
	// 0016-MADR A2; 0035-MADR D8).
	acp.AgentRefusals

	version  string
	newID    func() string
	provider func(data *provider.ModelData, sessionID string, retry llm.Retry) (llm.Provider, error)
	// providerFor builds another provider for a switched session.
	providerFor   func(data *provider.ModelData, id, sessionID string, retry llm.Retry) (llm.Provider, error)
	models        func() ModelChoice
	rememberModel func(ref string)
	saveRefusal   func(providerID string, refusal llm.ReasoningRefusal)
	// saveObservation and callOutput are Options.SaveObservation and
	// Options.CallOutput; cachedLimits Options.CachedLimits (0071-MADR P43,
	// P46).
	saveObservation func(providerID string, o llm.LimitObservation)
	callOutput      func(providerID, model string, outputTokens int)
	cachedLimits    func(data *provider.ModelData, provider, model string) llm.Limits
	// modelData and dataLine are Options.ModelData and Options.ModelDataLine
	// (0072-MADR D19, D12).
	modelData func() *provider.ModelData
	dataLine  func(data *provider.ModelData) string
	// savedAs is, by provider/model asked, the model a cap learned for
	// such a request was saved under, when that is another (0071-PLAN's
	// review deviation of 2026-11-25, R6); guarded by mu.
	savedAs map[string]string
	search  func(provider string, models []string, query string) []string
	// marksMu guards marks, the providers a turn saw refused (0025-MADR D4).
	marksMu sync.Mutex
	marks   map[string]mark
	// credGen is Options.CredentialGeneration; planConsent
	// Options.PlanConsent.
	credGen     func(id string) uint64
	planConsent func(id string) (ConsentState, error)
	info        func(data *provider.ModelData, provider, model string) llm.Model
	discover    func(ctx context.Context, data *provider.ModelData, provider, model string) error
	override    Override
	tools       []tool.Tool
	noGrants    bool
	byName      map[string]tool.Tool
	store       session.Store
	now         func() time.Time
	mcp         MCPOptions
	logger      *slog.Logger
	prompt      PromptOptions
	// compaction is /compact's settings, the fallback of each session's.
	compaction compaction.Settings
	settings   func(cwd string) SessionSettings
	auth       AuthOptions
	save       func(path, value string) error
	// personalities are the personalities sessions may take.
	personalities *personality.Set
	// compactionPrompts are the user's compaction prompts.
	compactionPrompts compaction.Prompts
	// titles is the small model that names sessions.
	titles TitleOptions
	// trust is /trust's store.
	trust TrustOptions
	perms PermissionOptions

	mu sync.Mutex
	// outer is the peer *Agent serves itself: the connection Serve or
	// SetConnection binds, and what its client offers at initialize, its
	// files and terminals among them (0005-PLAN F1d-3). Another connection
	// is served by an endpoint with a peer of its own (0076-MADR R88).
	outer *peer
	// sessions are every peer's live root sessions, one map (0076-MADR R88);
	// a minion's session is in its root's set, liveSession.minions (0089-MADR
	// BR38, BR61a).
	sessions map[acp.SessionId]*liveSession
	// unlisted are the stored sessions session/list leaves out, each
	// logged once (0019-MADR D5).
	unlisted map[acp.SessionId]bool
	// signing is the method of each provider's running sign-in, one at a
	// time (0051-MADR D4).
	signing map[string]string
	// insultsAccepted says the user agreed to a level-5 personality in this
	// process (0022-MADR D10).
	insultsAccepted bool
	// limits are Options.Subagents, each zero its default (0076-MADR R325).
	limits SubagentLimits
	// treeHooks are Options.treeHooks, the hooks each root's tree is made
	// with at the root's open (0089-MADR BR35, BR61a); nil outside tests.
	treeHooks *subagent.Hooks
	// beforeMinionEnd, set only by tests, runs on a run's goroutine at its
	// Ending entry, after its node's move into Ending and before its end's
	// writes (0089-MADR BR37).
	beforeMinionEnd func(*minionRun)
	// afterMinionSpend, set only by tests, runs on a run's goroutine once its
	// root's tree has taken the run's final spend, before its node's End, with
	// the spend taken (0089-MADR BR50).
	afterMinionSpend func(*minionRun, subagent.Spend)
	// afterMinionWait, set only by tests before any turn, runs on a batch's
	// wait goroutine as the offered minion tool's wait returns, with the
	// call's id and its result: a halted run's report, which enters no message
	// once the consumer has stopped, is read there (0089-MADR T6).
	afterMinionWait func(call string, res tool.Result)
	// closed says the Agent has closed.
	closed bool
	// closingRoots are the roots whose session/close is under way, or ended
	// with its tree not yet drained, each keyed by its own *liveSession with
	// its close's entry: added in the section that takes the root out of
	// sessions, removed by whichever of the close's step (8) and the tree's
	// drain hook runs second, each deleting only its own entry; taken whole
	// by Close (0089-MADR L26, BR66).
	closingRoots map[*liveSession]*closingEntry
	// abandoned are the runs a close's deadline abandoned in this process, by
	// id, until each ends (0089-MADR L3, L14).
	abandoned map[acp.SessionId]bool
	// beforeClose, afterRemove and afterSeal, set only by tests, run at
	// closeSessionOn's entry, after its step (1), and after its step (5)
	// (0089-PLAN "Timing").
	beforeClose func(acp.SessionId)
	afterRemove func(*liveSession)
	afterSeal   func(*liveSession)
	// beforeShutdown, set only by tests, runs in stopRoot, a close's step
	// (2), after step (1) has marked the root's runs closed and before
	// Tree.Shutdown (0089-MADR BR86).
	beforeShutdown func(*liveSession)
	// beforeEntry and afterEntry, set only by tests, run around a start's
	// spawn entry, under its guard (0089-MADR L4, L11); afterOpen, on a
	// background run's goroutine once openMinion has returned its session and
	// before writeOpened (W1); beforeBind, on either run's goroutine once its
	// session is open (a background run's, once its opened mark has landed)
	// and before the run binds it (BR77).
	beforeEntry func(acp.SessionId)
	afterEntry  func(acp.SessionId)
	afterOpen   func(acp.SessionId)
	beforeBind  func(acp.SessionId)
	// afterEndWritten, set only by tests, runs on a run goroutine, background
	// or foreground, after its end's writes (landed, or refused by a seal) and
	// its own close, before its node's spend and End (0089-MADR BR55).
	afterEndWritten func(*minionRun)
	// closedMCP, set only by tests, runs inside a root's MCP once-guard, as
	// its servers close (0089-MADR L24).
	closedMCP func(*liveSession)
	// afterNodeEnd, set only by tests, runs on a run's goroutine right after
	// its node's End and before the rest of its Ending tail (0089-MADR BR89);
	// its binding has already left (BR71, BR80).
	afterNodeEnd func(*minionRun)
	// afterInboxFinished, set only by tests, runs on a background run's
	// goroutine between its ticket's Inbox.Finished and its done's close, so a
	// test holds a run there (0089-MADR BR115).
	afterInboxFinished func(*minionRun)
	// afterCloseRelease, set only by tests, runs on a root close's release
	// goroutine for a minion's terminals once every release of them has ended
	// (0089-MADR BR114): those goroutines may outlive the close, so a leg that
	// ends before them waits on it (BR113's rule).
	afterCloseRelease func(acp.SessionId)
	// afterMinionTurn, set only by tests, runs on a background run's goroutine
	// once its turn has returned (or its claim was refused), before the run
	// reads its stop and moves its node into Ending: T4's afterTurn
	// (0089-MADR T4; 0089-PLAN "Timing").
	afterMinionTurn func(*minionRun)
	// beforeMinionClaim, set only by tests, runs as a direct minion turn
	// begins its claim, between the minion's open and the claim (0089-MADR
	// BR17).
	beforeMinionClaim func(*liveSession)
	// inputEnded is closed once, by endConnection, when the connection's
	// input has ended: the waits under way then end at once (0089-MADR L22,
	// MR2, MR14). outerConn is the connection SetAgentConnection stored, whose
	// Done Serve's watcher reads (MR15); under mu.
	inputEnded chan struct{}
	endOnce    sync.Once
	outerConn  *acp.AgentSideConnection
	// beforeCancel, beforeClaim, afterClaim, beforePublish and
	// beforeAgentClose, set only by tests, run at Cancel's entry, at
	// claimTurn's entry, between claimTurn's claim and Tree.BeginTurn, at
	// newSessionOn's and open's publish into sessions, and at Close's entry
	// (0089-PLAN "Timing"); watcherWoke, at Serve's watcher once it woke and
	// before it calls endConnection.
	beforeCancel     func(acp.SessionId)
	beforeClaim      func(acp.SessionId)
	afterClaim       func(acp.SessionId)
	beforePublish    func(acp.SessionId)
	beforeAgentClose func()
	watcherWoke      func()
}

// closingEntry is a closing root's entry in Agent.closingRoots: done, its
// close's step (8) has run; drained, its tree's drain hook has (0089-MADR
// L26).
type closingEntry struct {
	done, drained bool
}

// liveSession is one open session: its log, the context rebuilt from it, the
// model and thinking chosen, and the cancel of its running turn.
type liveSession struct {
	id acp.SessionId
	// peer is the peer that opened or loaded the session: its connection
	// carries the session's updates and requests, and its client's
	// capabilities route the session's files and terminals (0076-MADR R88).
	peer *peer
	cwd  string
	// dirs are the client's additional directories: workspace roots after
	// cwd (0005-MADR "Confinement").
	dirs    []string
	log     session.Log
	history []llm.Message
	// tree is the session's entries and its leaf, which the next entry
	// follows (0005-PLAN F2-2).
	tree  *session.Tree
	model string
	// providerID is the provider of model, the session's own: the run's
	// until the user switches (0025-MADR D1); "" is the run's.
	providerID string
	// provider is the session's own model provider, built on its first
	// use with the session's id; cache is the hint its turns send
	// (0021-MADR D3, D4).
	provider llm.Provider
	// data is the session's models.dev document, nil for none, taken at its
	// start and kept (0072-MADR D19; dataOf); builtWith is the one provider
	// was built with, under the agent's mu (D22).
	data      atomic.Pointer[provider.ModelData]
	builtWith *provider.ModelData
	cache     llm.CacheRetention
	think     string
	cancel    context.CancelFunc
	// idle is closed when the running turn releases; nil with no turn
	// (0005-PLAN F4-3c-1).
	idle chan struct{}
	// claims counts the turns this session has claimed, under Agent.mu: a
	// minion's roll-up tells a turn that ended from one never claimed
	// (0076-MADR R388).
	claims int
	// runs is a root's tree of minion runs, made with the root at its open,
	// before it is published, and never replaced; a minion's is nil
	// (0089-MADR BR33, BR61a).
	runs *subagent.Tree
	// minionConn, a root's, under Agent.mu, is its minions' one client side,
	// which every minion's peer carries, made at its first minion's start or
	// open while the root is live and taken by the root's close; nil before
	// and after (0089-MADR BR15, BR16, BR61a). minions, a root's, under
	// Agent.mu, are the minion sessions it opened, at both depths, by id,
	// from their open until they are closed; made with minionConn and taken
	// with it (BR38, BR55, BR61a).
	minionConn *minionConn
	minions    map[acp.SessionId]*liveSession
	mcp        *liveMCP
	mode       string
	used       int // the context's tokens, as the last usage_update said
	// outLimit is the output limit the session's last model call asked for,
	// under the agent's mu; zero before its first (0071-MADR D4, D10). Once
	// the call's done event reports what it carried, it is that: the wire's
	// tokens with gobble's basis, "none" for a call that carried none, or
	// the SDK's own basis raw as "sdk:<basis>"; raisedFrom is gobble's value
	// when a thinking budget raised it; outFailed says the call failed after
	// asking it (0071-MADR P22, P31, P32).
	outLimit   llm.OutputLimit
	raisedFrom int
	outFailed  bool
	// said are the notes kept once per session, by kind and provider/model,
	// and notes those not yet said, which the next turn says before its
	// reply, under the agent's mu (0066-MADR D10; 0071-MADR P19, V7). sdkBasis
	// are the provider/model refs whose raw SDK basis was logged (P31).
	said     map[string]bool
	notes    []string
	sdkBasis map[string]bool
	// userOver are the provider/model refs whose models.json maxTokens a
	// service's stated cap held, already said, under the agent's mu
	// (0071-MADR P28).
	userOver map[string]bool
	// disc is the session's discovery of its models' limits (0071-MADR
	// P37).
	disc  discovery
	queue *queue
	// compaction is /compact's settings, from the session's settings.
	compaction compaction.Settings
	// retry is the session's retry settings; retryAbort, while a turn
	// runs, ends its waits when closed, and is nil once closed or with no
	// turn; waiting says a wait is under way (0005-PLAN F5-1).
	retry      llm.Retry
	retryAbort chan struct{}
	// warned is the warnings this session has already logged, shared by
	// the Agent each prompt builds (0036-MADR D3).
	warned  *agent.WarningLog
	waiting bool
	// autoCompactOff turns the automatic compaction off; pause, while it is
	// not pauseNone, pauses its trigger after a failure, which pauseErr
	// gives (0005-PLAN F5-2 decisions 10 and 11). The pause is not saved.
	autoCompactOff bool
	// noAutoResize is images.autoResize off. Zero resizes (0036-MADR D8).
	noAutoResize bool
	pause        acpext.CompactionPause
	pauseErr     string
	// streaming and compacting say what the running turn is: a model turn,
	// or a compaction (_gobble/get_state).
	streaming, compacting bool
	// appendMu serialises append: session/set_config_option writes while a
	// turn writes (0002-PLAN Phase 7, deviation 4).
	appendMu sync.Mutex
	// sealed is set as the session's log closes, without waiting for
	// appendMu; an append checks it under appendMu and is refused once it is
	// set, before the log is reached (0089-MADR E9, PR1, BR62).
	sealed atomic.Bool
	// noted are the prompt diagnostics logged for the session, once each.
	noted map[string]bool
	// notices are the diagnostics kept to send as notices with the
	// session's next start frames or prompt, under the agent's mu
	// (0016-MADR D8).
	notices []acp.SessionUpdate
	// templates are the prompt templates found when the session started
	// (startFrames; 0005-PLAN F3-3).
	templates []sysprompt.Template
	// voice speaks the session's messages; nil is boring (0022-PLAN P1). A
	// switch changes it under Agent.mu (0022-PLAN P3).
	voice *personality.Voice
	// insultsAccepted is the bombasticAccepted setting the session started
	// with (0022-MADR D10).
	insultsAccepted bool
	// client is the client's system prompt, from the request that opened
	// the session or its path's last gobble.system_prompt entry, fixed
	// before the session is live; zero is none (0054-MADR D7).
	client systemPromptData
	// titleTried says the session's title was tried; titleCancel and
	// titleDone stop a title still running and tell when it stopped
	// (0005-PLAN F5-5). nameMu makes a name's check and its write one step,
	// for the title and setName.
	titleTried  bool
	titleCancel context.CancelFunc
	titleDone   chan struct{}
	nameMu      sync.Mutex
	// root is the session's project root, trust whether it is trusted, and
	// project a trusted project's overrides, all fixed when the session
	// starts; trustNoted says an untrusted project's notice was sent
	// (0005-PLAN F6-1).
	root       string
	trust      permission.TrustDecision
	project    ProjectOverrides
	trustNoted bool
	// allowBypass offers the bypass mode, from the settings at the start
	// (0005-PLAN F6-4 decision 2).
	allowBypass bool
	// subagents are the session's minion settings, from its settings at the
	// start (0076-MADR R312).
	subagents SubagentSettings
	// minion makes the session a minion; nil for any other (0076-MADR R18).
	// It is set before the session is live and never changes.
	minion *minionInfo
	// inbox holds the reports of the session's finished background minions
	// until its turn takes them (0076-MADR R83, R428); reports are the ones
	// not delivered yet, as they are in the file, and out the updates of the
	// running turn, or of the last one, both under the Agent's mu.
	inbox   *subagent.Inbox
	reports []reportRef
	out     *updates
	// turnReq is the requestKey of the running turn's prompt, recorded by
	// claimTurn and cleared at its release, by which the observer matches a
	// $/cancel_request; turnBegun is the running turn's stop signal once
	// claimTurn has begun it (Tree.BeginTurn), nil before and after;
	// cancelEarly says a cancel came between claimTurn's claim and its
	// signal. All under the Agent's mu (0089-MADR T14, MR14, MR15).
	turnReq     string
	turnBegun   *subagent.StopSignal
	cancelEarly bool
	// abandon, a root's, made at its open, is closed once when a close's
	// deadline abandons any of its runs: a run's Ending join ends on it
	// (0089-MADR B16, "The stop signal").
	abandon     chan struct{}
	abandonOnce sync.Once
	// closeOnce closes the session once, whichever close comes first, its
	// error kept in closeErr for every caller: a root's two closers, or a
	// minion's own close and its root's (0089-MADR L5, L16, L23); mcpOnce
	// closes a root's MCP servers once, whichever of its close, its tree's
	// drain hook and Close comes first (L13, L24).
	closeOnce sync.Once
	closeErr  error
	mcpOnce   sync.Once
	// grants are the user's request_permissions grants, the turn's and the
	// session's, under mu, replaced rather than changed in place (F6-5).
	grants []grant
	// rules is the session's rule engine, built when it starts; its
	// layers change as answers and /permissions add and remove rules,
	// under mu (0005-PLAN F6-2b decision E).
	rules permission.Engine
}

var (
	_ acp.Agent       = (*Agent)(nil)
	_ acp.AgentLoader = (*Agent)(nil)
)

// savedRefusal is the turn's saver for provider id, or nil when the run
// records none (0036-MADR D4).
func savedRefusal(a *Agent, id string) func(llm.ReasoningRefusal) {
	if a.saveRefusal == nil {
		return nil
	}
	return func(r llm.ReasoningRefusal) { a.saveRefusal(id, r) }
}

// warningLog is the session's warning log, created on the first prompt.
func (s *liveSession) warningLog() *agent.WarningLog {
	if s.warned == nil {
		s.warned = &agent.WarningLog{}
	}
	return s.warned
}

// New returns an Agent. Bind it to its connection with SetConnection before
// the first request, so it can send session updates.
func New(opts Options) *Agent {
	a := &Agent{version: opts.Version, newID: opts.NewID, provider: opts.Provider, providerFor: opts.ProviderFor, models: opts.Models, info: opts.ModelInfo,
		discover: opts.Discover, saveObservation: opts.SaveObservation, callOutput: opts.CallOutput, cachedLimits: opts.CachedLimits,
		modelData: opts.ModelData, dataLine: opts.ModelDataLine,
		rememberModel: opts.Remember, saveRefusal: opts.SaveRefusal, search: opts.SearchModels, credGen: opts.CredentialGeneration,
		planConsent: opts.PlanConsent,
		override:    opts.Override, tools: opts.Tools, noGrants: opts.NoRequestPermissions, store: opts.Store, now: opts.Now, mcp: opts.MCP, logger: opts.Logger, prompt: opts.Prompt,
		settings: opts.Settings, auth: opts.Auth, save: opts.SaveSetting, personalities: opts.Personalities, compactionPrompts: opts.CompactionPrompts, titles: opts.Title,
		trust: opts.Trust, perms: opts.Permissions, outer: &peer{}, sessions: map[acp.SessionId]*liveSession{},
		limits: subagentLimits(opts.Subagents), treeHooks: opts.treeHooks, inputEnded: make(chan struct{})}
	if opts.onNew != nil {
		opts.onNew(a)
	}
	if a.logger == nil {
		a.logger = slog.New(slog.DiscardHandler)
	}
	a.compaction = opts.Compaction
	if a.compaction == (compaction.Settings{}) {
		a.compaction = compaction.DefaultSettings
	}
	if a.newID == nil {
		a.newID = func() string { return uuid.NewV7().String() }
	}
	if a.tools == nil {
		a.tools = builtin.Tools()
	}
	if a.store == nil {
		a.store = session.NewMemoryStore()
	}
	if a.now == nil {
		a.now = time.Now
	}
	if a.models == nil {
		a.models = func() ModelChoice { return ModelChoice{} }
	}
	if a.info == nil {
		a.info = func(_ *provider.ModelData, id, model string) llm.Model { return llm.Model{Provider: id, ID: model} }
	}
	a.byName = map[string]tool.Tool{}
	for _, t := range a.tools {
		a.byName[t.Spec().Name] = t
	}
	return a
}

// Close ends the connection's sessions (0089-MADR "Closes and app exit",
// L5, L6, L13, L15, L24, L26): under Agent.mu it takes the live roots and
// the closing ones (Agent.closingRoots) at once, sets closed and marks each
// root's bound runs closed (minionConn.markClosed, BR86); it shuts
// every root's tree down with CauseExit and stops each of its runs; it
// waits for every tree's snapshot within one deadline for all, abandoning
// the runs still going (K6); then each root is closed as a session/close's
// step (5) closes it, once (L5's once-guard), and its MCP servers through
// their once-guard (L24). Serve calls it when the connection ends. It
// returns only log-close errors: an abandoned run is none (L15). The one
// deadline is exitWait (L21, MR2); a run a session/close already abandoned
// is not waited for again (Tree.Wait, BR88). The test hook beforeAgentClose
// runs at its entry.
func (a *Agent) Close() error {
	if hook := a.beforeAgentClose; hook != nil {
		hook()
	}
	a.mu.Lock()
	roots := slices.Collect(maps.Values(a.sessions))
	for s := range a.closingRoots {
		roots = append(roots, s)
	}
	a.sessions, a.closingRoots = map[acp.SessionId]*liveSession{}, nil
	a.closed = true
	for _, s := range roots {
		if c := s.minionConn; c != nil {
			c.markClosed() // BR86: in the section that takes the roots
		}
	}
	a.mu.Unlock()
	// Every tree is shut at once, before any wait (L6); Tree.mu is taken
	// with Agent.mu free: the two are never nested.
	snaps := make([][]*subagent.Node, len(roots))
	var turns []minionTurn
	for i, s := range roots {
		snaps[i] = a.stopRoot(s, subagent.CauseExit)
		turns = append(turns, a.cancelMinionTurns(s)...)
	}
	bound := exitWait
	dl := newDeadline(bound)
	defer dl.stop()
	a.awaitMinionTurns(turns, dl, bound)
	for i, s := range roots {
		a.abandonRest(s, s.runs.Wait(snaps[i], dl.c))
	}
	var errs []error
	for _, s := range roots {
		errs = append(errs, a.closeRoot(s, dl.at))
		a.closeRootMCP(s)
	}
	return errors.Join(errs...)
}

// closeLive ends a session no longer in the sessions map: its discovery, its
// MCP servers and its title, then its log.
func (a *Agent) closeLive(s *liveSession) error { return a.closeLiveKeep(s, false) }

// closeLiveKeep is closeLive, its MCP servers left open with keep: a
// minion's, which are its root's (0089-MADR L23).
func (a *Agent) closeLiveKeep(s *liveSession, keep bool) error {
	return a.closeLiveBy(s, keep, time.Time{})
}

// closeOnce runs closeLiveBy on s once, whichever of its closers comes
// first, and gives each the first one's error (0089-MADR L5, L16, L23).
func (a *Agent) closeOnce(s *liveSession, keep bool, at time.Time) error {
	s.closeOnce.Do(func() { s.closeErr = a.closeLiveBy(s, keep, at) })
	return s.closeErr
}

// stopRoot is a root close's step (2), session/close's or Close's: the
// root's tree shut down with c, which closes the root's turn signal and
// every run's and fences out new starts, then each run bound in the root's
// minionConn stopped through its binding with the close's cause, so it ends
// interrupted (0089-MADR L2, L4, L11, B13); a run bound later is stopped as
// it is bound. Step (1), or Close's section, has already marked the runs
// closed (BR86); the test hook beforeShutdown runs first. It returns the
// snapshot to wait on.
func (a *Agent) stopRoot(root *liveSession, c subagent.Cause) []*subagent.Node {
	if hook := a.beforeShutdown; hook != nil {
		hook(root)
	}
	snap := root.runs.Shutdown(c)
	a.mu.Lock()
	conn := root.minionConn
	a.mu.Unlock()
	if conn != nil {
		conn.stopRuns()
	}
	return snap
}

// minionTurn is a minion's claimed turn a root's close cancelled: its
// session's id and its idle channel, closed as the turn releases.
type minionTurn struct {
	id   acp.SessionId
	idle chan struct{}
}

// cancelMinionTurns cancels the claimed turn of each minion session in
// root's set, a run's or a direct one's, and returns them, so a root's close
// waits for them within its one deadline before it closes their sessions
// (0076-MADR R331, R421; kept under 0089-MADR M8).
func (a *Agent) cancelMinionTurns(root *liveSession) []minionTurn {
	a.mu.Lock()
	defer a.mu.Unlock()
	var out []minionTurn
	for _, m := range root.minions {
		if m.cancel != nil {
			m.cancel()
			out = append(out, minionTurn{m.id, m.idle})
		}
	}
	return out
}

// awaitMinionTurns waits for turns until dl, whose bound is waited, and names
// each that did not release in a warning (0076-MADR R337).
func (a *Agent) awaitMinionTurns(turns []minionTurn, dl *deadline, waited time.Duration) {
	waitMinionTurns(turns, dl)
	a.warnMinionTurns(turns, waited)
}

// waitMinionTurns waits for turns until dl, naming none.
func waitMinionTurns(turns []minionTurn, dl *deadline) {
	for _, r := range turns {
		select {
		case <-r.idle:
		case <-dl.c:
			return
		}
	}
}

// minionTurnsReleased says every turn of turns has released.
func minionTurnsReleased(turns []minionTurn) bool {
	for _, r := range turns {
		if !chanClosed(r.idle) {
			return false
		}
	}
	return true
}

// warnMinionTurns names each turn of turns that did not release in a
// warning, with waited, the bound of its caller's wait: exitWait for
// Agent.Close's, closeWait for a session/close's (0076-MADR R337; 0089-MADR
// BR120).
func (a *Agent) warnMinionTurns(turns []minionTurn, waited time.Duration) {
	for _, r := range turns {
		if !chanClosed(r.idle) {
			a.logger.Warn("minion: a closing minion's turn did not release in time; closing its log",
				slog.String("session", string(r.id)), slog.Duration("waited", waited))
		}
	}
}

// abandonRest is a close's step (4) for root's runs that its deadline
// abandoned: each logged by id, kept in Agent.abandoned until it ends, and
// its own log sealed, so every log it would write to refuses its writes
// (0089-MADR L3, RS5, K6). A run not yet bound to its session is marked
// abandoned, and seals its session as it binds it (BR77).
func (a *Agent) abandonRest(root *liveSession, nodes []*subagent.Node) {
	if len(nodes) == 0 {
		return
	}
	a.mu.Lock()
	conn := root.minionConn
	if a.abandoned == nil {
		a.abandoned = map[acp.SessionId]bool{}
	}
	for _, n := range nodes {
		a.abandoned[acp.SessionId(n.ID)] = true
	}
	a.mu.Unlock()
	if root.abandon != nil {
		root.abandonOnce.Do(func() { close(root.abandon) }) // ends each Ending join (B16)
	}
	for _, n := range nodes {
		a.logger.Warn("minion: its run did not end by its root's close's deadline; abandoned",
			slog.String("session", n.ID), slog.String("root", string(root.id)))
		if conn == nil {
			continue
		}
		if run := conn.runOf(acp.SessionId(n.ID)); run != nil {
			run.abandon()
		}
	}
}

// closeRoot is a root close's step (5), once (L5): the root's minionConn and
// minions taken; each minion's terminals released (R21), an abandoned,
// still-going run's included (0089-MADR BR70), then each minion closed but
// for one whose run is abandoned and still going, whose session its run's own
// Ending closes (L16, RS4); then the root sealed and its log closed, waiting
// for a write in flight only until at (BR62). The minions' step is bounded by
// the close's one deadline: their terminals released off the close's path,
// each minion's on a goroutine of its own under the conn's own context and
// each release bounded by closeWait from its send, waited for only until at,
// so every release is sent even when at is past, and the close still answers
// by its deadline (BR114, BR91, L3); each minion's log closed by at. Its MCP
// servers are step (6)'s.
func (a *Agent) closeRoot(s *liveSession, at time.Time) error {
	a.mu.Lock()
	c := s.minionConn
	minions := slices.Collect(maps.Values(s.minions))
	s.minionConn, s.minions = nil, nil
	left := map[acp.SessionId]bool{}
	for id := range a.abandoned {
		left[id] = true
	}
	a.mu.Unlock()
	if c != nil {
		wait := closeWait // read here: the releases outlive the close (BR113, BR114)
		var released []<-chan struct{}
		for _, m := range minions {
			if done := c.releaseOffClose(m.id, wait); done != nil { // R21, BR70, BR114
				released = append(released, done)
			}
		}
		awaitBy(released, at)
	}
	var errs []error
	for _, m := range minions {
		if left[m.id] {
			continue
		}
		errs = append(errs, a.closeOnce(m, true, at))
	}
	errs = append(errs, a.closeOnce(s, true, at))
	if hook := a.afterSeal; hook != nil {
		hook(s)
	}
	return errors.Join(errs...)
}

// closeRootMCP closes root's MCP servers once, whichever of its close's step
// (6), its tree's drain hook and Close comes first (0089-MADR L13, L24).
func (a *Agent) closeRootMCP(root *liveSession) {
	root.mcpOnce.Do(func() {
		if hook := a.closedMCP; hook != nil {
			hook(root)
		}
		a.closeMCP(root.mcp)
	})
}

// drained is root's tree's drain hook, on a goroutine of its own, run when
// its tree is closing and its last run has ended: it marks the root's
// close's entry drained and, when the close's step (8) has already run,
// deletes it, by its own key, and closes the root's MCP servers; with no
// entry of its own (Close has taken the set, or no close is under way) it
// does nothing (0089-MADR L13, L26, MR15).
func (a *Agent) drained(root *liveSession) {
	a.mu.Lock()
	e := a.closingRoots[root]
	closeNow := false
	if e != nil {
		e.drained = true
		if e.done {
			delete(a.closingRoots, root)
			closeNow = true
		}
	}
	a.mu.Unlock()
	if closeNow {
		a.closeRootMCP(root)
	}
}

// closeLiveBy is closeLiveKeep whose log close waits for the log's writer
// only until at, when at is set and the log can (0089-MADR BR62): a
// root's at its session/close, with the close's deadline. The session is
// sealed first, without waiting for an append in flight, so no append after
// it reaches the log (E9, PR1).
func (a *Agent) closeLiveBy(s *liveSession, keep bool, at time.Time) error {
	a.endDiscovery(s)
	if !keep {
		a.closeMCP(s.mcp)
	}
	a.closeTitle(s)
	s.sealed.Store(true)
	return a.closeLogBy(s, at)
}

// logCloserBy is a log whose close can wait for its writer until a
// deadline: session/jsonl's (0089-MADR BR62).
type logCloserBy interface {
	CloseBy(at time.Time, late func(error)) error
}

// closeLogBy closes s's log; with at set and a log that can, the close waits
// for a write in flight only until at, after which the log closes once that
// write returns. That deferral is no close error: one warning names the
// session, and a late close's error, when there is one, is logged with it
// (0089-MADR BR62, L3, L15).
func (a *Agent) closeLogBy(s *liveSession, at time.Time) error {
	cb, ok := s.log.(logCloserBy)
	if !ok || at.IsZero() {
		return s.log.Close()
	}
	err := cb.CloseBy(at, func(err error) {
		if err != nil {
			a.logger.Warn("session/close: the session's log closed late with an error",
				slog.String("session", string(s.id)), slog.String("error", err.Error()))
		}
	})
	if errors.Is(err, jsonl.ErrCloseDeferred) {
		a.logger.Warn("session/close: a write to the session's log was still running at the close's deadline; the log closes when that write returns",
			slog.String("session", string(s.id)))
		return nil
	}
	return err
}

// SetConnection binds the agent's outer peer to the connection it answers
// on, for a connection built without SetAgentConnection's call.
func (a *Agent) SetConnection(c *acp.AgentSideConnection) { a.bind(a.outer, c) }

// SetAgentConnection is SetConnection, which the SDK's constructor calls
// before it starts reading, so no request finds the agent unbound
// (0016-MADR A1).
//
// It also stores c, whose Done Serve's watcher reads (0089-MADR T14, MR15).
func (a *Agent) SetAgentConnection(c *acp.AgentSideConnection) {
	a.mu.Lock()
	a.outerConn = c
	a.mu.Unlock()
	a.SetConnection(c)
}

// endConnection is the connection's end, once (0089-MADR L22, MR14, T14):
// inputEnded closed, so the waits under way end at once, then every root's
// tree, live or closing, shut down with CauseExit and its runs stopped, so
// every signal closes before the SDK ends the handlers' contexts. The input
// wrapper calls it at its input's end, on the SDK's reader, and Serve's
// watcher at its context's end or the connection's Done. It does not block:
// it takes Agent.mu, then each Tree.mu, never nested, and a Shutdown only
// starts the drain hook.
func (a *Agent) endConnection() {
	a.endOnce.Do(func() {
		a.mu.Lock()
		if a.inputEnded != nil {
			close(a.inputEnded)
		}
		roots := slices.Collect(maps.Values(a.sessions))
		for s := range a.closingRoots {
			roots = append(roots, s)
		}
		a.mu.Unlock()
		for _, s := range roots {
			a.stopRoot(s, subagent.CauseExit)
		}
	})
}

// connectionDone is the Done of the connection SetAgentConnection stored, nil
// before one is (0089-MADR MR15).
func (a *Agent) connectionDone() <-chan struct{} {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.outerConn == nil {
		return nil
	}
	return a.outerConn.Done()
}

var _ acp.AgentConnAware = (*Agent)(nil)

// Capabilities is what is implemented, and nothing more: loading, listing,
// resuming and closing sessions, a client's system prompt in append mode
// alone (0054-MADR D7, Q2), and MCP servers over stdio and streamable HTTP.
// Image input is set by Initialize from the default model (0036-MADR D8).
// Audio stays off. Embedded context is on.
func Capabilities() (acp.AgentCapabilities, error) {
	meta, err := jsonx.SetMember(nil, gobble, acpext.CapabilitiesMeta{Extensions: extensionNames()})
	if err != nil {
		return acp.AgentCapabilities{}, err
	}
	return acp.AgentCapabilities{
		LoadSession:     true,
		McpCapabilities: acp.McpCapabilities{Http: true},
		// Resource blocks are read (0005-PLAN F3-4). Initialize sets image
		// from the default model (0036-MADR D8).
		PromptCapabilities: acp.PromptCapabilities{EmbeddedContext: true},
		SessionCapabilities: acp.SessionCapabilities{
			AdditionalDirectories: &acp.SessionAdditionalDirectoriesCapabilities{},
			Close:                 &acp.SessionCloseCapabilities{},
			List:                  &acp.SessionListCapabilities{},
			Resume:                &acp.SessionResumeCapabilities{},
			// No Mode: append alone, so the SDK refuses override.
			SystemPrompt: &acp.SessionSystemPromptCapabilities{},
		},
		// gobble's extension methods, as ACP's extensibility page has custom
		// capabilities advertised (0002-PLAN Phase 7).
		Meta: meta,
	}, nil
}

// Initialize answers the handshake. It makes no network call (0008-MADR
// D19 item 6).
func (a *Agent) Initialize(ctx context.Context, p acp.InitializeRequest) (acp.InitializeResponse, error) {
	return a.initializeOn(ctx, a.outer, p)
}

// initializeOn is Initialize on peer pr's connection: what its client offers
// is pr's alone (0076-MADR R88).
func (a *Agent) initializeOn(_ context.Context, pr *peer, p acp.InitializeRequest) (acp.InitializeResponse, error) {
	caps, err := Capabilities()
	if err != nil {
		return acp.InitializeResponse{}, acp.NewInternalError(errData(acpext.ErrorData{Reason: err.Error()}))
	}
	caps.PromptCapabilities.Image = a.promptImage()
	a.mu.Lock()
	pr.client = p.ClientCapabilities
	a.mu.Unlock()
	title := gobble
	return acp.InitializeResponse{
		ProtocolVersion:   acp.ProtocolVersionNumber,
		AgentInfo:         &acp.Implementation{Name: gobble, Title: &title, Version: a.version},
		AgentCapabilities: caps,
		AuthMethods:       a.authMethods(p.ClientCapabilities.Auth.Terminal),
	}, nil
}

func invalidParams(id acp.SessionId, reason string) error {
	return acp.NewInvalidParams(errData(acpext.ErrorData{Reason: reason, SessionID: string(id)}))
}

// NewSession opens a session in the client's working directory. Its file is
// written with its first message. _meta.gobble may choose the id, fork an
// existing session, and name it (0002-PLAN Phase 4); a system prompt
// replaces a fork's (0054-MADR D7).
func (a *Agent) NewSession(ctx context.Context, p acp.NewSessionRequest) (acp.NewSessionResponse, error) {
	return a.newSessionOn(ctx, a.outer, p)
}

// newSessionOn is NewSession on peer pr's connection: the session is pr's
// (0076-MADR R88). A client's _meta.gobble.minion is an unknown member,
// ignored: the session is ordinary (0089-MADR BR22, R19's outcome now).
func (a *Agent) newSessionOn(ctx context.Context, pr *peer, p acp.NewSessionRequest) (acp.NewSessionResponse, error) {
	return a.createSession(ctx, pr, p, readNewSessionMeta(p.Meta), nil)
}

// createSession is newSessionOn's body, given its _meta.gobble read; with mo
// set, it is the minion path the direct open takes, with no wire: the
// marked header naming the parent, the minion's first entry, a thinking
// entry for a level not default, the publish into its root's holder only
// while the parent is live, discovery and the start frames through the
// minion's peer's conn (0089-MADR BR20, BR38; 0076-MADR R18's steps, R124,
// R328, R331). A new session's id is refused while any session or any root's
// tree holds it (L25); a minion's own run's node holds its id, so the minion
// path checks the sessions only.
func (a *Agent) createSession(ctx context.Context, pr *peer, p acp.NewSessionRequest, meta newSessionMeta, mo *minionOpen) (acp.NewSessionResponse, error) {
	var info *minionInfo
	if mo != nil {
		info = mo.info
	}
	id := session.ID(a.newID())
	if meta.SessionID != "" {
		id = session.ID(meta.SessionID)
		if !session.ValidID(id) {
			return acp.NewSessionResponse{}, invalidParams(acp.SessionId(id), "a session id is letters, digits, '.', '_' and '-', starting and ending with a letter or digit")
		}
	}
	dirs, err := additionalDirs(acp.SessionId(id), p.AdditionalDirectories)
	if err != nil {
		return acp.NewSessionResponse{}, err
	}
	// Checked before the store is touched, so a refusal writes nothing.
	client, err := clientPrompt(acp.SessionId(id), p.SystemPrompt)
	if err != nil {
		return acp.NewSessionResponse{}, err
	}
	servers, notes, err := a.mcpServers(acp.SessionId(id), p.McpServers)
	if err != nil {
		return acp.NewSessionResponse{}, err
	}
	var forked []session.Entry
	h := session.Header{Type: session.TypeHeader, Version: session.Version, ID: id, Timestamp: session.Timestamp(a.now()), Cwd: p.Cwd}
	if info != nil {
		h.Unknown = session.MinionMark           // a minion's file is marked (0076-MADR R336)
		h.ParentSession = string(info.parent.id) // its parent's id, never a path (R133)
	}
	if meta.ForkFrom != "" {
		src, entries, _, err := a.store.Read(ctx, session.ID(meta.ForkFrom))
		if err != nil {
			return acp.NewSessionResponse{}, invalidParams(acp.SessionId(meta.ForkFrom), fmt.Sprintf("cannot fork: %v", err))
		}
		h.ParentSession = string(src.ID)
		if pf, ok := a.store.(interface{ PathOf(session.ID) string }); ok {
			h.ParentSession = pf.PathOf(src.ID)
		}
		forked = entries
	}
	held, queued := a.sessionFor(acp.SessionId(id))
	if held != nil || queued && info == nil {
		return acp.NewSessionResponse{}, invalidParams(acp.SessionId(id), "a session with this id is open")
	}
	log, err := a.store.Create(ctx, h)
	if errors.Is(err, session.ErrExists) {
		return acp.NewSessionResponse{}, invalidParams(acp.SessionId(id), "a session with this id exists")
	}
	if err != nil {
		return acp.NewSessionResponse{}, acp.NewInternalError(errData(acpext.ErrorData{Reason: err.Error()}))
	}
	ss := a.sessionSettings(p.Cwd)
	// The run's override starts a new session, as defaultThinkingLevel does;
	// a fork's history is set to it after its restore (0005-PLAN F4-2c).
	s := &liveSession{id: acp.SessionId(id), peer: pr, cwd: p.Cwd, dirs: dirs, log: log, tree: session.NewTree(nil),
		think: cmp.Or(a.override.Thinking, ss.Thinking), model: cmp.Or(a.override.Model, a.models().Default), mode: a.startMode(ss.AllowBypass),
		allowBypass: ss.AllowBypass, subagents: ss.Subagents,
		queue: sessionQueue(ss), inbox: subagent.NewInbox(), compaction: ss.Compaction, cache: cacheOf(ss.CacheRetention), retry: ss.Retry,
		autoCompactOff: ss.AutoCompactionOff, noAutoResize: ss.NoAutoResize, voice: a.voiceOf(ss), insultsAccepted: ss.BombasticAccepted,
		root: ss.ProjectRoot, trust: ss.Trust, project: projectOf(ss.Project),
		rules: engineOf(ss, p.Cwd, a.storedRules(cmp.Or(ss.ProjectRoot, p.Cwd)))}
	if info != nil {
		a.asMinion(s, mo.job, info, ss) // its parent's document among the rest (0076-MADR R355)
		// Its first entry, before any other (R64, R374).
		e, err := customEntry(customMinion, minionFirst{ParentSession: string(info.parent.id), ParentCall: mo.job.ParentCall,
			Agent: mo.job.Spec.Name, Depth: mo.job.Depth, Provider: a.provOf(s), Model: s.model})
		if err == nil {
			err = s.append(ctx, a.now(), e)
		}
		if err != nil {
			return acp.NewSessionResponse{}, errors.Join(acp.NewInternalError(errData(acpext.ErrorData{Reason: err.Error()})), log.Close())
		}
	} else {
		a.takeModelData(s) // its document, kept for its life (0072-MADR D19)
	}
	if len(forked) > 0 {
		for _, e := range forked {
			if err := log.Append(ctx, e); err != nil {
				return acp.NewSessionResponse{}, errors.Join(acp.NewInternalError(errData(acpext.ErrorData{Reason: err.Error()})), log.Close())
			}
		}
		a.restore(s, forked)
		if err := a.applyOverride(ctx, s); err != nil {
			return acp.NewSessionResponse{}, errors.Join(err, log.Close())
		}
	} else if s.think != thinkingDefault {
		// A new session records a starting level other than default, so a
		// resume, whose fallback is default, keeps it (0074-MADR R26).
		if err := s.append(ctx, a.now(), session.Entry{Type: session.TypeThinkingLevelChange, ThinkingLevel: s.think}); err != nil {
			return acp.NewSessionResponse{}, errors.Join(acp.NewInternalError(errData(acpext.ErrorData{Reason: err.Error()})), log.Close())
		}
	}
	if err := a.takeSystemPrompt(ctx, s, client); err != nil {
		return acp.NewSessionResponse{}, errors.Join(acp.NewInternalError(errData(acpext.ErrorData{Reason: err.Error()})), log.Close())
	}
	if meta.Name != "" {
		if err := s.append(ctx, a.now(), session.Entry{Type: session.TypeSessionInfo, Name: new(oneLine(meta.Name))}); err != nil {
			return acp.NewSessionResponse{}, errors.Join(acp.NewInternalError(errData(acpext.ErrorData{Reason: err.Error()})), log.Close())
		}
	}
	s.mcp = a.mcpFor(ctx, s, info, servers, notes, ss)
	// The model and provider discovery starts for are read before the
	// session is published, while no other request can reach it
	// (0071-PLAN Phase 2b's review, R5).
	startModel, startProvider := s.model, a.provOf(s)
	if info == nil {
		s.runs = a.newRunTree(ctx, s) // a root's tree, made with it at its open (0089-MADR BR61a)
		if hook := a.beforePublish; hook != nil {
			hook(s.id)
		}
	}
	a.mu.Lock()
	// A minion whose parent closed while it was being made is not published:
	// the parent's close has already swept its minions. The parent is the
	// root at depth 1 (0076-MADR R331; the Agent's close takes every
	// session), and a minion closed with its own minions at depth 2, which a
	// root's close takes too (R335).
	if info != nil && (info.root.minionConn == nil || !a.liveLocked(info.parent)) {
		a.mu.Unlock()
		return acp.NewSessionResponse{}, errors.Join(invalidParams(s.id, "minion: parent "+string(info.parent.id)+" closed"), a.closeLive(s))
	}
	ended := false
	if info != nil {
		info.root.minions[s.id] = s // its root keeps it until it is closed (0089-MADR BR38, BR61a)
	} else {
		a.sessions[s.id] = s
		ended = chanClosed(a.inputEnded)
	}
	a.mu.Unlock()
	if ended { // published after endConnection: shut down at once (0089-MADR T14, MR15)
		a.stopRoot(s, subagent.CauseExit)
	}
	a.discoverModels(ctx, s, startProvider, startModel, true)
	if err := a.startFrames(ctx, a.connOf(s), s); err != nil {
		return acp.NewSessionResponse{}, err
	}
	return acp.NewSessionResponse{SessionId: s.id, ConfigOptions: a.configOptions(s), Modes: modeState(s.mode, s.allowBypass)}, nil
}

// oneLine is a name on one line, trimmed, as Pi stores one
// (session-manager.ts appendSessionInfo).
func oneLine(s string) string {
	return strings.TrimSpace(strings.NewReplacer("\r\n", " ", "\r", " ", "\n", " ").Replace(s))
}

// restore rebuilds a session's tree, context and choices from its entries,
// its leaf on the last of them. The saved model is kept only when its
// provider is the current one; the saved personality, when one has its
// name (0022-MADR D6); the saved client's system prompt always (0054-MADR
// D7).
func (a *Agent) restore(s *liveSession, entries []session.Entry) {
	s.tree = session.NewTree(entries)
	st := replayPath(entries, s.tree.Path())
	s.history, s.think, s.client = st.history, st.thinking, st.systemPrompt
	// The session goes on with the provider it last used, the run's or one
	// it switched to, while that one is usable (0025-MADR D1).
	choice := a.choice()
	prov := canonicalProvider(st.provider)
	switch {
	case st.model == "":
	case choice.Provider == "" || prov == "" || prov == choice.Provider:
		s.model = st.model
	case slices.ContainsFunc(choice.providerList(), func(p ProviderChoice) bool { return p.ID == prov && p.State.Usable() }):
		s.providerID, s.model = prov, st.model
	default:
		a.logger.Warn("model: the session's provider is not usable; the session goes on with the run's",
			slog.String("provider", prov), slog.String("model", st.model))
	}
	if st.personality != "" {
		v, err := a.newVoice(s, st.personality)
		if err != nil {
			a.logger.Warn("personality: the session's is not kept", slog.String("error", err.Error()))
			return
		}
		s.voice = v
	}
}

// append stamps an entry as a child of the tree's leaf, writes it, and only
// then adds it to the tree as the leaf, one append at a time.
func (s *liveSession) append(ctx context.Context, now time.Time, e session.Entry) error {
	_, err := s.appendEntry(ctx, now, e)
	return err
}

// appendEntry is append, giving the entry as written, with its id.
func (s *liveSession) appendEntry(ctx context.Context, now time.Time, e session.Entry) (session.Entry, error) {
	s.appendMu.Lock()
	defer s.appendMu.Unlock()
	if s.sealed.Load() { // its log is closed or closing: nothing reaches it (0089-MADR E9, PR1)
		return session.Entry{}, fmt.Errorf("session %s is closed: the entry was not written", s.id)
	}
	e = s.tree.Next(e)
	e.Timestamp = session.Timestamp(now)
	if err := s.log.Append(ctx, e); err != nil {
		return session.Entry{}, err
	}
	s.tree.Add(e)
	return e, nil
}

// state is the session's replay state along its tree's path.
func (s *liveSession) state() state { return replayPath(s.tree.Entries(), s.tree.Path()) }

// replayFile sets the session's history to the file's: what a load of the
// file would give the model. A prompt that fails with entries written that
// the live history lacks calls it on its way out, so the session's next
// request is the request a reload would send (0037-MADR D15). It runs only
// on a failure.
func (a *Agent) replayFile(s *liveSession) {
	st := s.state()
	a.mu.Lock()
	s.history = st.history
	a.mu.Unlock()
}

// appendFailed is a failed append as an ACP error: a session whose file
// gobble does not rewrite, an older version's, is invalid request with
// session.ErrOldVersion's text (0005-PLAN F2); any other failure is
// internal.
func appendFailed(err error) error {
	if old, ok := errors.AsType[*session.ErrOldVersion](err); ok {
		return acp.NewInvalidRequest(errData(acpext.ErrorData{Reason: old.Error()}))
	}
	return acp.NewInternalError(errData(acpext.ErrorData{Reason: err.Error()}))
}

// turnTools are the tools s's turn offers, and its MCP servers' among them:
// the agent's, the MCP servers', exit_plan_mode in plan mode and
// request_permissions, less the rules' hidden ones; a minion's are only
// those it was given at spawn (0076-MADR R22, N4).
func (a *Agent) turnTools(ctx context.Context, conn clientConn, s *liveSession) (tools, mcpTools []tool.Tool) {
	mcpTools = a.mcpTools(ctx, s)
	tools = append(a.toolsOf(s), mcpTools...)
	if a.modeOf(s) == modePlan {
		tools = append(tools, exitPlan{a: a, conn: conn, s: s})
	}
	// request_permissions, deferred until a declined call or tool_search
	// loads it (0005-PLAN F6-5; 0012-MADR D9).
	if !a.noGrants {
		tools = append(tools, requestPermissions{a: a, conn: conn, s: s})
	}
	// The rules' hidden tools are neither sent nor found by tool_search
	// (0005-PLAN F6-2 decision 6).
	tools = visible(withDefaults(a.rulesOf(s), mcpTools, a.modeOf(s)), tools)
	if s.minion != nil {
		tools = onlyTools(tools, s.minion.tools)
	}
	return tools, mcpTools
}

// Prompt runs one turn of the session: the model, and the tools it asks
// for, streamed as session updates. One prompt runs at a time per session.
// Each message is written before the update that reports it is sent
// (0008-MADR D19 item 6).
func (a *Agent) Prompt(ctx context.Context, p acp.PromptRequest) (acp.PromptResponse, error) {
	return a.promptOn(ctx, a.outer, p)
}

// promptParts is a prompt's text read as a command, or a template or skill
// to expand.
type promptParts struct {
	text, name, args, expanded string
	isCommand, isExpanded      bool
}

// parsePrompt reads a prompt's text: a skill, or a template, is expanded
// into the user's message, as Pi expands them; any other command runs, a
// built-in or unknown. No template has a built-in's name (Agent.templates),
// so a built-in wins (0005-PLAN F3-2, F3-3). A minion's prompt, its brief,
// is its task's text: never a command, a template or a skill (0076-MADR
// R366).
func (a *Agent) parsePrompt(s *liveSession, text string) promptParts {
	pp := promptParts{text: text}
	if s.minion != nil {
		return pp
	}
	pp.name, pp.args, pp.isCommand = command.Parse(text)
	if pp.isCommand {
		// The text as Parse reads it, from its "/".
		pp.text = strings.TrimLeftFunc(text, unicode.IsSpace)
	}
	pp.expanded, pp.isExpanded = a.expand(s, pp.text)
	return pp
}

// promptOn is Prompt asked by peer pr: a minion's id is refused from any
// peer (0076-MADR R148, R333; 0089-MADR K3). It is the session lookup,
// the turn's claim, and runTurn over the session's peer's connection
// (0076-MADR R88; 0089-MADR CC1).
func (a *Agent) promptOn(ctx context.Context, pr *peer, p acp.PromptRequest) (acp.PromptResponse, error) {
	if err := a.refuseMinion(pr, p.SessionId); err != nil {
		return acp.PromptResponse{}, err
	}
	s, err := a.sessionOrRefusal(p.SessionId)
	if err != nil {
		return acp.PromptResponse{}, err
	}
	conn := a.connOf(s) // the session's peer's (0076-MADR R88)
	turnCtx, release, err := a.claimTurn(ctx, s)
	if err != nil {
		return acp.PromptResponse{}, err
	}
	defer release()
	return a.runTurn(turnCtx, s, p, conn)
}

// runTurn runs one claimed turn of session s on prompt p: turnCtx is the
// context claimTurn returned, and every update, question, file and terminal
// call the turn makes goes through conn (0089-MADR CC3). startTitle and
// reconcileMinions still send through Agent.connOf, which for a root is
// conn (BR11). The updates and the writer keep turnCtx's values only, so
// what they send outlives its cancel.
func (a *Agent) runTurn(turnCtx context.Context, s *liveSession, p acp.PromptRequest, conn clientConn) (acp.PromptResponse, error) {
	// A minion it spawned that a process left unended is rolled up first
	// (0076-MADR R131, R380).
	a.reconcileMinions(context.WithoutCancel(turnCtx), s)
	a.noteTrust(turnCtx, conn, s)
	pp := a.parsePrompt(s, promptText(p.Prompt))
	text, name, args, isCommand, expanded, isExpanded := pp.text, pp.name, pp.args, pp.isCommand, pp.expanded, pp.isExpanded
	// A session at level 5 asks first, unless the prompt chooses the voice
	// (0022-MADR D10).
	if !isCommand || isExpanded || (name != cmdPersonality && name != cmdHumor) {
		if err := a.settleVoice(turnCtx, conn, s); err != nil {
			if turnCtx.Err() != nil {
				return cancelled(s)
			}
			return acp.PromptResponse{}, err
		}
	}
	if isCommand && !isExpanded {
		return a.runCommand(turnCtx, s, conn, name, args)
	}
	// A new session's first prompt names it, alongside the turn
	// (0005-PLAN F5-5 decision 4).
	if a.titleWanted(s) {
		a.startTitle(turnCtx, s, text)
	}
	model, err := a.sessionProvider(s)
	if err != nil {
		return acp.PromptResponse{}, a.promptErr(a.provOf(s), err)
	}
	abort := make(chan struct{})
	a.mu.Lock()
	s.streaming = true
	history := s.history
	retry := s.retry
	s.retryAbort, s.waiting = abort, false
	if s.pause == acpext.PauseTurn { // a turn's pause ends with it (0005-PLAN F5-2 decision 11)
		s.pause, s.pauseErr = pauseNone, ""
	}
	a.mu.Unlock()
	defer func() {
		a.mu.Lock()
		s.streaming = false
		s.retryAbort, s.waiting = nil, false
		a.mu.Unlock()
		a.endTurnGrants(s) // a turn's grants end with it (F6-5 decision 4)
	}()

	prompt := userMessage(p.Prompt)
	if isExpanded {
		prompt = llm.Message{Role: llm.RoleUser, Content: []llm.Content{{Type: llm.ContentText, Text: expanded}}}
	}
	// The files come first, then the text, as Pi's CLI orders them. An image
	// @path is image content when the model takes images (0036-MADR D8). The
	// prompt's text is then one block, joined as the user entry joins it, so
	// the live session sends the bytes a resumed one sends from the entry
	// (0005-PLAN F3-4; 0037-MADR D42).
	chosen, think := a.choices(s)
	files, pics := promptAttachments(p.Prompt, s.cwd, fsx.Workspace{Roots: s.env().Roots}, takesImages(a.modelOf(s, a.providerID(s, model), chosen), model), !s.noAutoResize)
	if files != "" {
		prompt.Content = append([]llm.Content{{Type: llm.ContentText, Text: files}}, prompt.Content...)
	}
	prompt.Content = append(prompt.Content, pics...)
	prompt = asEntry(prompt)
	think = catalog.Clamp(a.levelsOf(s, a.provOf(s), chosen), think) // as thought_level shows it
	w := writer{a: a, s: s, ctx: context.WithoutCancel(turnCtx), provider: a.providerID(s, model), model: chosen, written: map[string]bool{}}
	// The system prompt's baseline or patch comes before the user's message,
	// as Pi puts a system patch before it (0005-PLAN F3-1).
	system, update := a.writePrompt(&w, s)
	if w.err != nil {
		// No replay: the one append before this exit failed whole, and the
		// history takes the patch's update only after it, so the file holds
		// nothing the history lacks (0037-PLAN P2a).
		return acp.PromptResponse{}, appendFailed(w.err)
	}
	if update != nil {
		history = append(slices.Clip(history), *update)
		a.mu.Lock()
		s.history = append(s.history, *update)
		a.mu.Unlock()
	}
	w.add(session.Entry{Type: session.TypeMessage, Message: userEntryMessage(prompt, session.Timestamp(a.now()))})
	if w.err != nil {
		// No replay: the user entry failed whole, and the history holds the
		// patch's update exactly as the file's patch entry does, so the file
		// holds nothing the history lacks (0037-PLAN P2a). The exit after
		// the gobble.tools entry replays, where the file holds the prompt.
		return acp.PromptResponse{}, appendFailed(w.err)
	}
	tools, mcpTools := a.turnTools(turnCtx, conn, s)
	tools = a.withMinionTool(s, tools)
	loaded := loadedTools(s.tree.Path())
	if fresh := startLoads(tools, loaded); len(fresh) > 0 {
		w.addEntry(toolsEntry(fresh, ""))
		if w.err != nil {
			a.replayFile(s) // the file holds the prompt
			return acp.PromptResponse{}, appendFailed(w.err)
		}
		loaded = append(loaded, fresh...)
	}
	auto := &autoCompaction{a: a, s: s, provider: model, providerID: w.provider}
	limits := &turnLimits{a: a, s: s, provider: w.provider, model: chosen}
	// The text the live error shows, as promptErrorNoted builds it: the
	// limit's line, and a workspace's advice in place of the service's words
	// (0070-MADR D2, Q10).
	w.errText = func(err error) string { return errorData(a.provOf(s), limitLine(err, limits.last, chosen)).Error }
	called, cuts := a.turnProvider(model, w.provider, limits)
	cfg := agent.Config{
		Provider: called,
		Tools:    tools,
		Model:    chosen,
		Thinking: think,
		Policy:   planPolicy{a: a, s: s, mcp: mcpTools, inner: &acpPolicy{a: a, s: s, conn: conn, session: p.SessionId}},
		Queue:    s.queue,
		// The reports of background minions, and the wait for them (R83).
		Background: a.backgroundOf(s),
		Search:     searchFor(tools),
		Loaded:     loaded,
		System:     system,
		Cache:      s.cache,
		// The session's retry settings, as the turn starts (0005-PLAN F5-1).
		Retry:       &retry,
		RetryAbort:  abort,
		Compact:     auto.compact,
		Logger:      a.logger,
		Warned:      s.warningLog(),
		SaveRefusal: savedRefusal(a, w.provider),
		OutputLimit: limits.limit,
		// A minion's tool-call limit, none for a root (0089-MADR H5).
		MaxToolCalls: maxToolCallsOf(s),
		// A cap a service stated, which the call was sent again at, is
		// learned (0071-MADR P19).
		SaveObservation: func(o llm.LimitObservation) { a.learnedCap(s, w.provider, chosen, o) },
	}
	out := newUpdates(turnCtx, conn, p.SessionId)
	a.mu.Lock()
	s.out = out // a background minion's call is held open on it (R91)
	a.mu.Unlock()
	cfg.Progress = out.progress // a running call's progress, a minion's (0076-MADR R58)
	auto.out = out
	a.sendNotices(out, s) // the start-up and MCP diagnostics, as notices (0016-MADR D8)
	// The first call waits for its model's discovery (0066-MADR D1;
	// 0071-MADR P40), before the turn reads its model's facts, image input
	// and efforts included; cancelled meanwhile, the turn ends before any call.
	a.waitTurnDiscovery(turnCtx, s, w.provider, chosen)
	if turnCtx.Err() != nil {
		return a.cancelledWaiting(s, w.provider, w.model, prompt)
	}
	cfg.Efforts = effortsOf(a.modelOf(s, w.provider, chosen)) // after discovery (0074-MADR R22, R24)
	ag := agent.New(cfg)
	var last llm.Usage
	env := s.env()
	env.Images = takesImages(a.modelOf(s, w.provider, chosen), model)
	env.Environ = markers(string(s.id), a.fileOf(s), w.provider, chosen, think)
	env.Instructions = a.instructions(s)
	client := a.clientOf(s)
	if conn != nil && client.Fs.ReadTextFile && client.Fs.WriteTextFile {
		env.Files = clientFiles{conn: conn, session: p.SessionId}
	}
	if conn != nil && client.Terminal {
		env.Terminal = clientTerminal{conn: conn, session: p.SessionId, created: out.terminal}
	}
	out.locate(tools, env)
	// sayCut tells the user that the limit cut a tool call after the reply's
	// text, and the call was dropped: an agent message after the text, live
	// only (0071-MADR P29; 0065-MADR D7, D8).
	sayCut := func() {
		out.send(acp.UpdateAgentMessageText("\n\n" + a.voice(s).Text(personality.TurnStopMaxTokensTool,
			personality.Args{argModel: chosen})))
	}
	turnStart := a.now()
	var appendErr error // a failed append, which stops the loop before the turn settles
	for ev, err := range ag.Run(turnCtx, env, history, prompt) {
		if err != nil {
			out.flush()
			// The file holds the prompt, and every message and tool result
			// the turn wrote before its failure, a compaction's rebuilt
			// history included: the live session takes what a reload would
			// (0005-PLAN F5-2 decision 3; 0037-MADR D15).
			a.replayFile(s)
			a.markFailure(a.provOf(s), err)
			// The provider's mark is set before the hold: neither the held
			// response nor its cancel clears it (0076-MADR R407).
			return a.settleTurn(turnCtx, s, out, acp.PromptResponse{}, promptErrorNoted(a.provOf(s), limitLine(err, limits.last, chosen), creditNote(err, limits.last, chosen), a.signedIn(a.provOf(s))))
		}
		w.report = false
		w.event(ev)
		if w.err != nil {
			out.flush()
			a.replayFile(s) // the file holds the entries written before the failed one
			// The consumer stops here, so a batch's started calls are halted and
			// joined before the turn settles and holds its response (0089-MADR
			// T6, T3, MR14).
			appendErr = appendFailed(w.err)
			break
		}
		if _, ok := ev.(agent.Message); ok && s.minion != nil {
			a.noteRunningSpend(s) // a running minion's spend so far, which the budget counts (0089-MADR A6, H9)
		}
		limits.sayNote(out)
		a.sayNotes(out, s)
		if r, ok := ev.(agent.Retry); ok {
			a.mu.Lock()
			s.waiting = r.Phase == agent.RetryStart
			a.mu.Unlock()
		}
		echo := true
		if _, ok := ev.(agent.Queued); ok {
			echo = relayQueued(out, w.report, cuts, sayCut)
		}
		if echo {
			out.event(ev, &last)
		}
		if end, ok := ev.(agent.End); ok {
			a.markAnswered(a.provOf(s), end.StopReason, turnStart)
			if end.StopReason == agent.StopMaxTokens && cuts.take() {
				sayCut()
			}
			msgs := stamped(end.Messages, llm.Origin{Provider: w.provider, Model: w.model}, end.StopReason == agent.StopCancelled)
			a.mu.Lock()
			s.history = append(s.history, msgs...)
			a.mu.Unlock()
			used := int(last.InputTokens + last.OutputTokens)
			a.setUsed(s, used)
			out.send(a.contextUpdate(s, used))
			if err := out.failure(); err != nil {
				return a.settleTurn(turnCtx, s, out, acp.PromptResponse{}, err)
			}
			//lint:ignore SA1019 acp-go-sdk2 keeps this unstable-schema name under v1 (0035-MADR D6)
			resp := acp.PromptResponse{StopReason: acp.StopReason(end.StopReason), Usage: acpUsage(end.Usage)} //nolint:staticcheck // as the lint:ignore above
			resp, err := withTurnMetaAsked(s, resp, end.StopReason == agent.StopCancelled, limits.shown, limits.failed)
			return a.settleTurn(turnCtx, s, out, resp, err)
		}
	}
	if appendErr != nil {
		return a.settleTurn(turnCtx, s, out, acp.PromptResponse{}, appendErr) // its progress ends before the response (R401, ACP-22)
	}
	resp, err := withTurnMetaAsked(s, acp.PromptResponse{StopReason: acp.StopReasonCancelled}, true, limits.shown, limits.failed)
	return a.settleTurn(turnCtx, s, out, resp, err)
}

// relayQueued is what a queued message does before its echo: queued messages
// carry the turn on after a call the limit cut while it wrote a tool call, so
// the notice comes first, after the reply's text (0071-MADR P36, "Show the
// notice anyway (Recommended)"). It says whether the message is echoed as the
// user's text: a minion's report is not (0076-MADR R145).
func relayQueued(out *updates, report bool, cuts *cutWatch, sayCut func()) (echo bool) {
	if cuts.take() {
		out.flush()
		sayCut()
	}
	if report {
		out.flush()
		return false
	}
	return true
}

// markAnswered lifts provider id's mark when a turn that began at started ended
// without error: a cancelled turn proved nothing of its provider, and a turn
// that began before the mark leaves it (0085-MADR S35, as amended by the code
// review of 2026-12-08).
func (a *Agent) markAnswered(id string, stop agent.StopReason, started time.Time) {
	if stop != agent.StopCancelled {
		a.clearMark(id, started)
	}
}

// cancelledWaiting ends a turn cancelled while its first call waited for
// discovery: the prompt, already written, joins the live history as a
// cancelled turn's does, and no limit was computed, recorded or noted
// (0066-MADR S40; 0071-PLAN Phase 2b's review).
func (a *Agent) cancelledWaiting(s *liveSession, providerID, model string, prompt llm.Message) (acp.PromptResponse, error) {
	msgs := stamped([]llm.Message{prompt}, llm.Origin{Provider: providerID, Model: model}, true)
	a.mu.Lock()
	s.history = append(s.history, msgs...)
	a.mu.Unlock()
	return withTurnMeta(s, acp.PromptResponse{StopReason: acp.StopReasonCancelled}, true, llm.OutputLimit{})
}

// claimTurn makes the caller's work the session's one running turn, or
// refuses it while another runs, before any Tree method (0089-MADR T14,
// MR15). The check and the claim are one section of a.mu (0002-PLAN Phase 7,
// deviation 2), which records the prompt's request id by requestKey
// (turnReq); then, a.mu released, a root's turn signal is begun
// (Tree.BeginTurn); a second section stores it and reads cancelEarly, a
// cancel handled between the two. A cancel then, or one handled before the
// claim, read from the context's cause in the claim's section (a
// session/cancel, acp.ErrPromptCancelled, or a $/cancel_request the observer
// could not match, context.Canceled), closes the new signal through
// cancelTurn (MR14's path 3 and 5; BR103). session/cancel cancels the returned
// context; release frees the turn, clears turnReq and ends the signal. The
// test hooks beforeClaim and afterClaim run at its entry and between the
// claim and BeginTurn.
func (a *Agent) claimTurn(ctx context.Context, s *liveSession) (context.Context, func(), error) {
	if hook := a.beforeClaim; hook != nil {
		hook(s.id)
	}
	turnCtx, cancel := context.WithCancel(ctx)
	req := ""
	if id, ok := acp.RequestIDFromContext(ctx); ok {
		req = requestKey(id)
	}
	a.mu.Lock()
	if s.cancel != nil {
		a.mu.Unlock()
		cancel()
		return nil, nil, acp.NewInvalidRequest(errData(acpext.ErrorData{SessionID: string(s.id), Reason: "a prompt is already running"}))
	}
	// The context's cause, read once, before the claim, in the claim's own
	// section (0089-MADR BR103): a session/cancel the SDK handled first
	// (acp.ErrPromptCancelled) or a $/cancel_request (context.Canceled), each
	// of which the SDK records on the context before it calls Agent.Cancel or
	// the observer. One that comes after this section finds the claim, and
	// reaches the turn through cancelEarly or its signal.
	cause := context.Cause(ctx)
	cancelled := errors.Is(cause, acp.ErrPromptCancelled) || errors.Is(cause, context.Canceled)
	idle := make(chan struct{})
	s.cancel, s.idle = cancel, idle
	s.claims++
	s.turnReq, s.turnBegun, s.cancelEarly = req, nil, false
	a.mu.Unlock()
	if hook := a.afterClaim; hook != nil {
		hook(s.id)
	}
	var sig *subagent.StopSignal
	if s.runs != nil {
		sig = s.runs.BeginTurn()
	}
	a.mu.Lock()
	s.turnBegun = sig
	early := s.cancelEarly
	a.mu.Unlock()
	if early || cancelled {
		a.cancelTurn(s, subagent.CauseTurn)
	}
	return turnCtx, func() {
		a.mu.Lock()
		s.cancel, s.idle = nil, nil
		s.turnReq, s.turnBegun, s.cancelEarly = "", nil, false
		a.mu.Unlock()
		if sig != nil {
			s.runs.EndTurn(sig)
		}
		cancel()
		close(idle)
	}, nil
}

// requestKey is a JSON-RPC id's key, by value, not by its bytes: a number by
// its exact rational value, so 7 and 7.0 match, a string by its text, null as
// null, so a $/cancel_request that spells the prompt's id differently still
// matches it (0089-MADR T14, MR15). An id that does not decode is keyed by
// its bytes.
func requestKey(id []byte) string {
	raw := strings.TrimSpace(string(id))
	switch {
	case raw == "null":
		return "null"
	case strings.HasPrefix(raw, `"`):
		var s string
		if jsonx.Unmarshal([]byte(raw), &s) == nil {
			return "str:" + s
		}
	default:
		if r, ok := new(mathbig.Rat).SetString(raw); ok {
			return "num:" + r.RatString()
		}
	}
	return "raw:" + raw
}

// observe is Serve's connection observer: a $/cancel_request the client sent
// stops the live root turn whose recorded request id has its requestKey,
// through cancelTurn with CauseTurn, as session/cancel does; one that matches
// no live turn, the turn released or its id not yet recorded, stops nothing
// (0089-MADR T14, MR14's path 5, MR15). It runs on the SDK's reader and does
// not block: cancelTurn takes only Agent.mu, Tree.mu and the signals' locks.
func (a *Agent) observe(o acp.Observation) {
	if o.Kind != acp.ObservedCancelReceived || o.ID == nil {
		return
	}
	key := requestKey(o.ID)
	a.mu.Lock()
	var s *liveSession
	for _, r := range a.sessions {
		if r.turnReq != "" && r.turnReq == key { // turnReq alone: the release clears it (T14, BR109)
			s = r
			break
		}
	}
	a.mu.Unlock()
	if s != nil {
		a.cancelTurn(s, subagent.CauseTurn)
	}
}

// cancelTurn is Cancel's body for a root's turn (0089-MADR MR1, T4, T14):
// with no turn signal yet but a claim made, cancelEarly is set, which the
// claim's second section reads; the root's tree's Stop of the root's id with
// c closes the current turn's signal and every run's, before any context;
// then each stopped run is cancelled through its binding, and the turn's
// context last.
func (a *Agent) cancelTurn(s *liveSession, c subagent.Cause) {
	a.mu.Lock()
	if s.cancel != nil && s.turnBegun == nil {
		s.cancelEarly = true
	}
	cancel := s.cancel
	conn := s.minionConn
	a.mu.Unlock()
	if s.runs != nil {
		s.runs.Stop(string(s.id), c)
	}
	if conn != nil {
		conn.cancelStopped()
	}
	if cancel != nil {
		cancel()
	}
}

// clearedMeta empties a cancelled turn's queues into the response's
// _meta.gobble.cleared, so a client can restore the text, as Pi's terminal
// does (owner's decision of 2026-10-07). It is nil when both were empty.
func clearedMeta(s *liveSession) (map[string]any, error) {
	return turnMeta(s, true, llm.OutputLimit{})
}

// turnMeta is a turn's response _meta: with cancelled, the session's
// queues emptied into _meta.gobble.cleared; and the output limit of the
// turn's last model call as _meta.gobble.outputLimit, which a turn with no
// call carries none of (0071-MADR D10); a call that carried no limit
// carries {0, "none"} (P35). It is nil when there is neither.
func turnMeta(s *liveSession, cancelled bool, lim llm.OutputLimit) (map[string]any, error) {
	return turnMetaAsked(s, cancelled, lim, false)
}

// turnMetaAsked is turnMeta with asked: the last call failed, and lim is
// what it asked for, marked asked: true (0071-MADR P32).
func turnMetaAsked(s *liveSession, cancelled bool, lim llm.OutputLimit, asked bool) (map[string]any, error) {
	var g turnGobble
	if cancelled {
		if steering, followUp := s.queue.clear(); len(steering) > 0 || len(followUp) > 0 {
			g.Cleared = &clearedQueues{FollowUp: followUp, Steering: steering}
		}
	}
	if lim.Basis != "" {
		g.OutputLimit = &limitMeta{Tokens: lim.Tokens, Basis: lim.Basis, Asked: asked}
	}
	if g.Cleared == nil && g.OutputLimit == nil {
		return nil, nil
	}
	return jsonx.SetMember(nil, gobble, g)
}

// withCleared is resp with the session's queues emptied into its
// _meta.gobble.cleared, for a cancelled turn.
func withCleared(s *liveSession, resp acp.PromptResponse) (acp.PromptResponse, error) {
	return withTurnMeta(s, resp, true, llm.OutputLimit{})
}

// withTurnMeta is resp with turnMeta's _meta.
func withTurnMeta(s *liveSession, resp acp.PromptResponse, cancelled bool, lim llm.OutputLimit) (acp.PromptResponse, error) {
	return withTurnMetaAsked(s, resp, cancelled, lim, false)
}

// withTurnMetaAsked is resp with turnMetaAsked's _meta.
func withTurnMetaAsked(s *liveSession, resp acp.PromptResponse, cancelled bool, lim llm.OutputLimit, asked bool) (acp.PromptResponse, error) {
	meta, err := turnMetaAsked(s, cancelled, lim, asked)
	if err != nil {
		return acp.PromptResponse{}, acp.NewInternalError(errData(acpext.ErrorData{Reason: err.Error()}))
	}
	resp.Meta = meta
	return resp, nil
}

// turnGobble is a turn's _meta.gobble (0039-MADR D15): a cancelled turn's
// cleared queues, an empty queue being [], as queue.clear gives it and v1
// wrote it; and the last call's output limit, {tokens, basis}
// (0071-MADR D10).
type turnGobble struct {
	Cleared     *clearedQueues `json:"cleared,omitzero"`
	OutputLimit *limitMeta     `json:"outputLimit,omitzero"`
}

// limitMeta is _meta.gobble.outputLimit: the last call's tokens and basis,
// and asked: true when that call failed, so the tokens are what it asked
// for (0071-MADR D10, P32).
type limitMeta struct {
	Tokens int            `json:"tokens"`
	Basis  llm.LimitBasis `json:"basis"`
	Asked  bool           `json:"asked,omitzero"`
}

// clearedQueues are the queues' texts.
type clearedQueues struct {
	FollowUp []string `json:"followUp"`
	Steering []string `json:"steering"`
}

// providerID names the provider assistant messages record: the model
// choice's, else the provider's own id.
func (a *Agent) providerID(s *liveSession, p llm.Provider) string {
	if id := a.provOf(s); id != "" {
		return id
	}
	return p.ID()
}

// customTools is the custom entry recording tools a load added: a
// tool_search call's, or the session's start. Its data is {loaded}, the
// names in load order (0005-PLAN F1d-2).
const customTools = "gobble.tools"

// sessionStartFamilies are the deferred families loaded at the first prompt
// that has them, rather than left behind tool_search (0012-MADR D9): the
// MCP resource tools, which exist only while a server offers resources.
var sessionStartFamilies = []string{builtin.ResourceFamily}

type toolsData struct {
	Loaded []string `json:"loaded"`
	// CallID is the call whose result made the load; "" for a load at
	// session start, and for every entry gobble wrote before 0012-MADR D18.
	CallID string `json:"callId,omitzero"`
}

// toolsEntry records a load, with the call whose result made it, or ""
// for none (0012-MADR D18).
func toolsEntry(names []string, callID string) (session.Entry, error) {
	data, err := jsonx.Value(toolsData{Loaded: names, CallID: callID})
	return session.Entry{Type: session.TypeCustom, CustomType: customTools, Data: data}, err
}

// loadedTools are the tools path's gobble.tools entries loaded, in load
// order, each once: the start of a prompt loads them again (0012-MADR D9).
func loadedTools(path []session.Entry) []string {
	var out []string
	for _, e := range path {
		if e.Type != session.TypeCustom || e.CustomType != customTools {
			continue
		}
		var d toolsData
		if jsonx.Unmarshal(e.Data, &d) != nil {
			continue
		}
		for _, n := range d.Loaded {
			if !slices.Contains(out, n) {
				out = append(out, n)
			}
		}
	}
	return out
}

// searchFor is tool_search when tools hold a deferred tool outside the
// session-start families, loaded or not, and nil otherwise: such a tool was
// behind the search at the first prompt or loaded by a call since, so the
// search stays, while one of those families loads before the first request
// and leaves the search nothing to find (0012-MADR D19).
func searchFor(tools []tool.Tool) tool.Tool {
	for _, t := range tools {
		if s := t.Spec(); s.Exposure == tool.ExposureDeferred && !slices.Contains(sessionStartFamilies, s.Family) {
			return builtin.ToolSearch()
		}
	}
	return nil
}

// startLoads are the deferred tools of a session-start family that are not
// loaded yet, in tools' order.
func startLoads(tools []tool.Tool, loaded []string) []string {
	var out []string
	for _, t := range tools {
		s := t.Spec()
		if s.Exposure == tool.ExposureDeferred && slices.Contains(sessionStartFamilies, s.Family) && !slices.Contains(loaded, s.Name) {
			out = append(out, s.Name)
		}
	}
	return out
}

// writer records one turn's messages as they complete.
type writer struct {
	a        *Agent
	s        *liveSession
	ctx      context.Context
	provider string
	model    string
	written  map[string]bool // tool calls whose result is written
	err      error
	// errText is a failed call's error as the live error shows it, which its
	// entry keeps as errorMessage (0070-MADR D2, Q10); nil is the error's own
	// text.
	errText func(error) string
	// held is a failed call's append error: the turn's error that follows it
	// is answered, not this one, which ends the prompt only if the turn goes
	// on instead (0070-MADR D5).
	held error
	// report says the last event was a queued background report, whose entry
	// carries its delivered mark (0076-MADR R422).
	report bool
}

func (w *writer) add(e session.Entry) {
	if w.err == nil {
		w.err = w.s.append(w.ctx, w.a.now(), e)
	}
}

// fail keeps err as the writer's error, as add keeps an append's: the first
// one ends the prompt (0039-MADR D7).
func (w *writer) fail(err error) {
	if w.err == nil {
		w.err = err
	}
}

// failedEntry writes m, a failed call's message, in Pi's shape: stopReason
// error, with the error the user saw (0070-MADR D2, D4, Q10). When its append
// fails, the error is logged at warn and held: the turn's error that follows
// is the one answered (D5).
func (w *writer) failedEntry(m *session.Message, failure error) {
	m.StopReason, m.ErrorMessage = piError, failure.Error()
	if w.errText != nil {
		m.ErrorMessage = w.errText(failure)
	}
	if w.err != nil {
		return
	}
	if err := w.s.append(w.ctx, w.a.now(), session.Entry{Type: session.TypeMessage, Message: m}); err != nil {
		w.a.logger.WarnContext(w.ctx, "session: a failed call's entry was not written", slog.String("session", string(w.s.id)),
			slog.String("error", err.Error()))
		w.held = err
	}
}

// addEntry adds e, or keeps err when building e failed.
func (w *writer) addEntry(e session.Entry, err error) {
	if err != nil {
		w.fail(err)
		return
	}
	w.add(e)
}

// event writes what ev completes: a queued user message as it enters, the
// assistant message of a model call, each tool result before its terminal
// update, followed by its plan as a gobble.todo entry when it has one, and
// at the end the results of calls a cancel cut short.
func (w *writer) event(ev agent.Event) {
	if w.held != nil {
		// The turn went on after a failed call's entry was lost: the append's
		// error ends the prompt now (0070-MADR D5).
		w.fail(w.held)
		return
	}
	ts := func() string { return session.Timestamp(w.a.now()) }
	switch ev := ev.(type) {
	case agent.Queued:
		e := session.Entry{Type: session.TypeMessage, Message: userEntryMessage(ev.Message, ts())}
		if ref, ok := w.a.takeRef(w.s, userText(ev.Message)); ok {
			// The entry that delivers a background report names its entry's id
			// beside the minion's session (R422).
			if mark, err := jsonx.Marshal(markMember{MinionReport: &reportMark{Session: ref.session, Report: ref.entry}}); err == nil {
				e.Unknown = mark
			}
			w.report = true
		}
		w.add(e)
	case agent.Message:
		m, err := assistantEntryMessage(ev, w.provider, w.model, w.a.modelOf(w.s, w.provider, w.model), ts())
		if err != nil || ev.Err == nil {
			w.addEntry(session.Entry{Type: session.TypeMessage, Message: m}, err)
			return
		}
		w.failedEntry(m, ev.Err)
	case agent.ToolEnd:
		w.written[ev.Call.ID] = true
		w.add(session.Entry{Type: session.TypeMessage, Message: toolResultWithImages(ev.Call.ID, ev.Call.Name, ev.Result, ts())})
		if ev.Result.Plan != nil {
			w.addEntry(todoEntry(ev.Result.Plan))
		}
		if len(ev.Result.Instructions) > 0 {
			w.addEntry(contextEntry(ev.Result.Instructions))
		}
	case agent.Loaded:
		w.addEntry(toolsEntry(ev.Names, ev.CallID))
	case agent.End:
		for _, m := range ev.Messages {
			for _, c := range m.Content {
				if c.Type == llm.ContentToolResult && !w.written[c.ToolCallID] {
					w.written[c.ToolCallID] = true
					w.add(session.Entry{Type: session.TypeMessage, Message: toolResultMessage(c.ToolCallID, c.ToolName, c.Text, c.IsError, ts())})
				}
			}
		}
	}
}

// sessionProvider builds s's provider on first use, with s's document and
// id, and keeps it for the session (0021-MADR D4; 0072-MADR D17, M86). A
// failed build is not kept. A session that began with none is rebuilt once,
// when it takes its first document: its next prompt or compaction builds
// with it, and a call under way keeps the provider it took; a session that
// holds a document keeps its provider through every refresh (0072-MADR D22,
// M71).
func (a *Agent) sessionProvider(s *liveSession) (llm.Provider, error) {
	data := a.dataOf(s)
	a.mu.Lock()
	defer a.mu.Unlock()
	if s.provider != nil && s.builtWith == data {
		return s.provider, nil
	}
	build := a.provider
	if id := s.providerID; id != "" && id != a.models().Provider { // a switched session's (0025-MADR D1)
		if a.providerFor == nil {
			return nil, ErrNoProvider
		}
		build = func(d *provider.ModelData, sid string, retry llm.Retry) (llm.Provider, error) {
			return a.providerFor(d, id, sid, retry)
		}
	}
	if build == nil {
		return nil, ErrNoProvider
	}
	p, err := build(data, string(s.id), s.retry)
	if err != nil {
		return nil, err
	}
	s.provider, s.builtWith = p, data
	return p, nil
}

// currentData is the process's current document, nil for none or with no
// hook: what a read no session makes is built with (0072-MADR M86).
func (a *Agent) currentData() *provider.ModelData {
	if a.modelData == nil {
		return nil
	}
	return a.modelData()
}

// userMessage is the prompt's text, and its images, as one user message
// (0036-MADR D8). An image block's data is base64.
func userMessage(blocks []acp.ContentBlock) llm.Message {
	m := llm.Message{Role: llm.RoleUser}
	for _, b := range blocks {
		switch {
		case b.Text != nil:
			m.Content = append(m.Content, llm.Content{Type: llm.ContentText, Text: b.Text.Text})
		case b.Image != nil && b.Image.Data != "":
			data, err := base64.StdEncoding.DecodeString(b.Image.Data)
			if err != nil {
				continue
			}
			m.Content = append(m.Content, llm.Content{Type: llm.ContentImage, MediaType: b.Image.MimeType, Data: data})
		}
	}
	return m
}

// promptImage reports whether initialize advertises image input. The
// configured default model's facts decide: input holding image, or input
// known without it. Unknown facts follow the provider, and a provider that
// cannot be built advertises nothing. The call does not fail the handshake
// (0036-MADR D8; 0008-MADR D19).
func (a *Agent) promptImage() bool {
	choice := a.models()
	info := a.modelOf(nil, choice.Provider, cmp.Or(a.override.Model, choice.Default)) // no session: the current document
	if slices.Contains(info.Input, "image") {
		return true
	}
	if len(info.Input) > 0 {
		return false
	}
	if a.provider == nil {
		return false
	}
	p, err := a.provider(a.currentData(), "", llm.Retry{Off: true}) // no session: the current document
	if err != nil || p == nil {
		return false
	}
	return p.Capabilities().ImageInput
}

// promptText is the prompt's text blocks, as its user message joins them.
func promptText(blocks []acp.ContentBlock) string {
	var parts []string
	for _, b := range blocks {
		if b.Text != nil {
			parts = append(parts, b.Text.Text)
		}
	}
	return strings.Join(parts, "\n\n")
}

// Cancel stops the session's running turn, a root's or an opened minion's,
// found by sessionFor (0076-MADR R60; 0089-MADR B31). The SDK also cancels
// the prompt's context; the turn then ends with the cancelled stop reason.
// An id with a node in a root's tree and no session, a queued or admitted
// run (L25), is stopped with CauseUser through Tree.Stop, then its run is
// cancelled through its binding, which ends its slot wait or its open
// (0089-MADR BR46, B2's outcome).
//
// It is the only source of the user's causes (0089-MADR MR1, T4, T14): a
// root's id stops its turn and every run it owns with CauseTurn
// (cancelTurn), whether or not a turn is claimed (a late cancel, path 3); a
// minion's id stops that run and its subtree only with CauseUser, then
// cancels them through their bindings and the minion's own claimed turn.
// The test hook beforeCancel runs at its entry.
func (a *Agent) Cancel(_ context.Context, p acp.CancelNotification) error {
	if hook := a.beforeCancel; hook != nil {
		hook(p.SessionId)
	}
	s, queued := a.sessionFor(p.SessionId)
	if s != nil && s.minion == nil {
		a.cancelTurn(s, subagent.CauseTurn)
		return nil
	}
	if s != nil {
		root := s.minion.root
		root.runs.Stop(string(s.id), subagent.CauseUser)
		a.mu.Lock()
		conn, cancel := root.minionConn, s.cancel
		a.mu.Unlock()
		if conn != nil {
			conn.cancelStopped()
		}
		if cancel != nil {
			cancel()
		}
		return nil
	}
	if queued {
		a.cancelQueued(p.SessionId)
	}
	return nil
}

// cancelQueued stops the run whose node id a root's tree holds with no
// session: Tree.Stop records CauseUser on its signal and closes it, then its
// root's cancelStopped, as the session path's, cancels it through its
// binding, which ends its wait, and marks a background run's ticket Stopping
// and wakes its parent's inbox, so a turn waiting on it re-reads its count
// at the cancel (0089-MADR BR46, BR126).
func (a *Agent) cancelQueued(id acp.SessionId) {
	roots, conns := a.holders()
	for i, root := range roots {
		tree := root.runs
		if _, ok := tree.Lookup(string(id)); !ok {
			continue
		}
		tree.Stop(string(id), subagent.CauseUser)
		conns[i].cancelStopped()
		return
	}
}

// sessionFor is the live session id names: a root, from the sessions map,
// or a minion, live or ended, from its root's holder, which keeps it from
// its open until it is closed (0089-MADR BR38, BR43). An id neither holds
// that a root's tree holds is a run with no session yet, queued or admitted,
// reported as queued (L25); an id none holds is neither (L9).
func (a *Agent) sessionFor(id acp.SessionId) (s *liveSession, queued bool) {
	a.mu.Lock()
	if s := a.sessions[id]; s != nil {
		a.mu.Unlock()
		return s, false
	}
	var trees []*subagent.Tree
	for _, root := range a.sessions {
		if m := root.minions[id]; m != nil {
			a.mu.Unlock()
			return m, false
		}
		if root.minionConn != nil {
			trees = append(trees, root.runs)
		}
	}
	a.mu.Unlock()
	// Tree.mu is taken with Agent.mu free: the two are never nested.
	for _, t := range trees {
		if _, ok := t.Lookup(string(id)); ok {
			return nil, true
		}
	}
	return nil, false
}

// sessionOrRefusal is sessionFor's session, or the request's refusal:
// -32602 "the minion has not started" for a run with no session yet (L25),
// "unknown session" for an id nothing holds (L9).
func (a *Agent) sessionOrRefusal(id acp.SessionId) (*liveSession, error) {
	s, queued := a.sessionFor(id)
	switch {
	case s != nil:
		return s, nil
	case queued:
		return nil, invalidParams(id, "the minion has not started")
	}
	return nil, invalidParams(id, "unknown session")
}

// holders are the live roots with a minionConn, and those conns, read under
// Agent.mu (0089-MADR BR61a).
func (a *Agent) holders() ([]*liveSession, []*minionConn) {
	a.mu.Lock()
	defer a.mu.Unlock()
	var roots []*liveSession
	var conns []*minionConn
	for _, s := range a.sessions {
		if s.minionConn != nil {
			roots, conns = append(roots, s), append(conns, s.minionConn)
		}
	}
	return roots, conns
}

// liveLocked says s is still the live session of its id: a root in the
// sessions map, a minion in its root's set. a.mu is held.
func (a *Agent) liveLocked(s *liveSession) bool {
	if s.minion == nil {
		return a.sessions[s.id] == s
	}
	root := s.minion.root
	return root.minionConn != nil && root.minions[s.id] == s
}

// open opens a stored session for writing, rebuilds it, takes the client's
// system prompt when it differs from the stored one (0054-MADR D7), and
// starts its MCP servers. The session is peer pr's (0076-MADR R88).
func (a *Agent) open(ctx context.Context, pr *peer, id acp.SessionId, cwd string, extra []string, req []acp.McpServer, sp *acp.SystemPrompt) (*liveSession, error) {
	dirs, err := additionalDirs(id, extra)
	if err != nil {
		return nil, err
	}
	client, err := clientPrompt(id, sp)
	if err != nil {
		return nil, err
	}
	// An id any session or any root's tree holds is not opened again: no
	// session takes a minion's id (0089-MADR L25).
	if held, queued := a.sessionFor(id); held != nil || queued {
		return nil, acp.NewInvalidRequest(errData(acpext.ErrorData{SessionID: string(id), Reason: "the session is already open"}))
	}
	servers, notes, err := a.mcpServers(id, req)
	if err != nil {
		return nil, err
	}
	log, err := a.store.Open(ctx, session.ID(id))
	if err != nil {
		if locked, ok := errors.AsType[*session.ErrLocked](err); ok {
			return nil, acp.NewInvalidRequest(errData(acpext.ErrorData{SessionID: string(id), Reason: locked.Error()}))
		}
		return nil, invalidParams(id, err.Error())
	}
	// A minion's file, marked when it was made, is reached only through its
	// parent, whichever process made it (0076-MADR R336).
	if log.Header().Minion() {
		return nil, errors.Join(minionRefusal(id), log.Close())
	}
	ss := a.sessionSettings(cwd)
	// The history's thinking level wins: restore sets it (0018-MADR D17).
	s := &liveSession{id: id, peer: pr, cwd: cwd, dirs: dirs, log: log, think: thinkingDefault, model: a.models().Default, mode: a.startMode(ss.AllowBypass),
		allowBypass: ss.AllowBypass, subagents: ss.Subagents,
		queue: sessionQueue(ss), inbox: subagent.NewInbox(), compaction: ss.Compaction, cache: cacheOf(ss.CacheRetention), retry: ss.Retry,
		autoCompactOff: ss.AutoCompactionOff, noAutoResize: ss.NoAutoResize, voice: a.voiceOf(ss), insultsAccepted: ss.BombasticAccepted,
		root: ss.ProjectRoot, trust: ss.Trust, project: projectOf(ss.Project),
		rules: engineOf(ss, cwd, a.storedRules(cmp.Or(ss.ProjectRoot, cwd)))}
	a.takeModelData(s) // the document current at its load or resume (0072-MADR D19)
	a.restore(s, log.Entries())
	a.seedReports(s, log.Entries()) // a load's undelivered reports, once (R428)
	if err := a.takeSystemPrompt(ctx, s, client); err != nil {
		return nil, errors.Join(appendFailed(err), log.Close())
	}
	// The run's override wins over the history's choice (0005-PLAN F4-2c).
	if err := a.applyOverride(ctx, s); err != nil {
		return nil, errors.Join(err, log.Close())
	}
	s.mcp = a.startMCP(ctx, cwd, servers, notes, ss)
	s.runs = a.newRunTree(ctx, s) // a root's tree, made with it at its open (0089-MADR BR61a)
	if hook := a.beforePublish; hook != nil {
		hook(id)
	}
	a.mu.Lock()
	a.sessions[id] = s
	ended := chanClosed(a.inputEnded)
	a.mu.Unlock()
	if ended { // published after endConnection: shut down at once (0089-MADR T14, MR15)
		a.stopRoot(s, subagent.CauseExit)
	}
	model, _ := a.choices(s)
	a.discoverModels(ctx, s, a.provOf(s), model, true)
	return s, nil
}

// LoadSession opens a stored session and replays it compactly (0008-MADR
// D19 item 5), then sends the usage snapshot, before answering.
func (a *Agent) LoadSession(ctx context.Context, p acp.LoadSessionRequest) (acp.LoadSessionResponse, error) {
	return a.loadSessionOn(ctx, a.outer, p)
}

// loadSessionOn is LoadSession on peer pr's connection: the session is pr's
// (0076-MADR R88); a minion's id from any peer is refused
// (R148, R333).
func (a *Agent) loadSessionOn(ctx context.Context, pr *peer, p acp.LoadSessionRequest) (acp.LoadSessionResponse, error) {
	if err := a.refuseMinion(pr, p.SessionId); err != nil {
		return acp.LoadSessionResponse{}, err
	}
	s, err := a.open(ctx, pr, p.SessionId, p.Cwd, p.AdditionalDirectories, p.McpServers, p.SystemPrompt)
	if err != nil {
		return acp.LoadSessionResponse{}, err
	}
	conn := a.connOf(s)
	out := newUpdates(ctx, conn, s.id)
	st := s.state()
	for _, u := range replayUpdates(st, a.byName, s.cwd, a.offersCompaction(s)) {
		out.send(u)
	}
	if out.err != nil {
		return acp.LoadSessionResponse{}, out.err
	}
	if err := a.startFrames(ctx, conn, s); err != nil {
		return acp.LoadSessionResponse{}, err
	}
	meta, err := resumedMeta(st)
	if err != nil {
		return acp.LoadSessionResponse{}, acp.NewInternalError(errData(acpext.ErrorData{Reason: err.Error()}))
	}
	return acp.LoadSessionResponse{ConfigOptions: a.configOptions(s), Modes: modeState(s.mode, s.allowBypass), Meta: meta}, nil
}

// resumedMeta is a resumed session's _meta.gobble: its title (the name,
// else the first prompt) and the number of user and assistant messages on
// its path, which ACP's SessionInfo does not carry (0002-PLAN Phase 4,
// deviation of 2026-10-06).
func resumedMeta(st state) (map[string]any, error) {
	title, n := st.name, 0
	for _, e := range st.messages {
		switch e.Message.Role {
		case session.RoleUser:
			n++
			if title == "" {
				title = e.Message.Text()
			}
		case session.RoleAssistant:
			n++
		}
	}
	return jsonx.SetMember(nil, gobble, resumedGobble{Messages: n, Title: cutTitle(title)})
}

// resumedGobble is a resumed session's _meta.gobble (0039-MADR D15).
type resumedGobble struct {
	Messages int    `json:"messages"`
	Title    string `json:"title"`
}

// ResumeSession opens a stored session with no replay.
func (a *Agent) ResumeSession(ctx context.Context, p acp.ResumeSessionRequest) (acp.ResumeSessionResponse, error) {
	return a.resumeSessionOn(ctx, a.outer, p)
}

// resumeSessionOn is ResumeSession on peer pr's connection: the session is
// pr's (0076-MADR R88); a minion's id from any peer is
// refused (R148, R333).
func (a *Agent) resumeSessionOn(ctx context.Context, pr *peer, p acp.ResumeSessionRequest) (acp.ResumeSessionResponse, error) {
	if err := a.refuseMinion(pr, p.SessionId); err != nil {
		return acp.ResumeSessionResponse{}, err
	}
	s, err := a.open(ctx, pr, p.SessionId, p.Cwd, p.AdditionalDirectories, p.McpServers, p.SystemPrompt)
	if err != nil {
		return acp.ResumeSessionResponse{}, err
	}
	if err := a.startFrames(ctx, a.connOf(s), s); err != nil {
		return acp.ResumeSessionResponse{}, err
	}
	meta, err := resumedMeta(s.state())
	if err != nil {
		return acp.ResumeSessionResponse{}, acp.NewInternalError(errData(acpext.ErrorData{Reason: err.Error()}))
	}
	return acp.ResumeSessionResponse{ConfigOptions: a.configOptions(s), Modes: modeState(s.mode, s.allowBypass),
		Meta: meta}, nil
}

// ListSessions lists the sessions with a file, and the live ones of this
// process without one yet, newest first. A stored session the SDK's rule
// refuses, a cwd not absolute on this host, is left out and logged once,
// so the rest still list (0019-MADR D5); a live session's cwd came through
// the SDK, so it is always absolute.
func (a *Agent) ListSessions(ctx context.Context, p acp.ListSessionsRequest) (acp.ListSessionsResponse, error) {
	f := session.Filter{}
	if p.Cwd != nil {
		f.Cwd = *p.Cwd
	}
	// A minion session is not listed (0076-MADR R332, R65): its file names
	// its parent, and a live one is in its root's holder, not in the
	// sessions map the live loop below reads (0089-MADR F8).
	seen := map[acp.SessionId]bool{}
	out := []acp.SessionInfo{}
	for sum, err := range a.store.List(ctx, f) {
		if err != nil {
			return acp.ListSessionsResponse{}, acp.NewInternalError(errData(acpext.ErrorData{Reason: err.Error()}))
		}
		info := sessionInfo(sum)
		if sum.Parent != "" { // a stored minion's file, from before this process too (R65)
			continue
		}
		if err := info.Validate(); err != nil {
			a.notListed(ctx, info, err)
			continue
		}
		seen[info.SessionId] = true
		out = append(out, info)
	}
	a.mu.Lock()
	for id, s := range a.sessions {
		if !seen[id] && (f.Cwd == "" || s.cwd == f.Cwd) {
			out = append(out, acp.SessionInfo{SessionId: id, Cwd: s.cwd, AdditionalDirectories: s.dirs})
		}
	}
	a.mu.Unlock()
	return acp.ListSessionsResponse{Sessions: out}, nil
}

// notListed logs, once per session, a stored session session/list leaves
// out.
func (a *Agent) notListed(ctx context.Context, info acp.SessionInfo, err error) {
	a.mu.Lock()
	logged := a.unlisted[info.SessionId]
	if a.unlisted == nil {
		a.unlisted = map[acp.SessionId]bool{}
	}
	a.unlisted[info.SessionId] = true
	a.mu.Unlock()
	if !logged {
		a.logger.WarnContext(ctx, "session: not listed: its cwd is not absolute on this host",
			slog.String("session", string(info.SessionId)), slog.String("cwd", info.Cwd), slog.String("reason", err.Error()))
	}
}

// additionalDirs checks a client's additional directories: each must be
// absolute, as the ACP schema requires. They are kept cleaned.
func additionalDirs(id acp.SessionId, dirs []string) ([]string, error) {
	out := make([]string, 0, len(dirs))
	for _, d := range dirs {
		if !filepath.IsAbs(d) {
			return nil, invalidParams(id, fmt.Sprintf("additional directory %q is not an absolute path", d))
		}
		out = append(out, filepath.Clean(d))
	}
	return out, nil
}

// env is a call's context: the working directory, and the workspace roots,
// cwd first and then the additional directories.
func (s *liveSession) env() tool.Env {
	var roots []string
	if s.cwd != "" {
		roots = append(roots, s.cwd)
	}
	return tool.Env{Cwd: s.cwd, Roots: append(roots, s.dirs...), NoAutoResize: s.noAutoResize}
}

// takesImages is whether a model accepts an image: its facts' input holds
// image, or the facts are unknown and the provider takes images
// (0036-MADR D8).
func takesImages(info llm.Model, p llm.Provider) bool {
	if slices.Contains(info.Input, "image") {
		return true
	}
	if len(info.Input) > 0 {
		return false
	}
	return p != nil && p.Capabilities().ImageInput
}

// markers are the 0003-MADR markers a session's commands see: AI_AGENT, and
// the session, its file, the provider, the model and the thinking level.
// An empty value is left out.
func markers(id, file, providerID, model, think string) []string {
	out := []string{"AI_AGENT=gobble"}
	for _, kv := range [][2]string{
		{"GOBBLE_SESSION_ID", id}, {"GOBBLE_SESSION_FILE", file}, {"GOBBLE_PROVIDER", providerID},
		{"GOBBLE_MODEL", model}, {"GOBBLE_THINKING_LEVEL", think},
	} {
		if kv[1] != "" {
			out = append(out, kv[0]+"="+kv[1])
		}
	}
	return out
}

// sessionInfo is a list row: the name, else the first prompt cut to 60
// runes, and the last activity.
func sessionInfo(sum session.Summary) acp.SessionInfo {
	info := acp.SessionInfo{SessionId: acp.SessionId(sum.ID), Cwd: sum.Cwd}
	title := sum.Name
	if title == "" {
		title = sum.First
	}
	if title != "" {
		if utf8.RuneCountInString(title) > maxTitle {
			title = cutTitle(title)
		}
		info.Title = &title
	}
	if !sum.Modified.IsZero() {
		info.UpdatedAt = new(sum.Modified.UTC().Format(time.RFC3339))
	}
	return info
}

// CloseSession closes the session's log, releasing its writer lock.
func (a *Agent) CloseSession(ctx context.Context, p acp.CloseSessionRequest) (acp.CloseSessionResponse, error) {
	return a.closeSessionOn(ctx, a.outer, p)
}

// closeSessionOn is CloseSession asked by peer pr: a minion's id is refused
// from a client (0076-MADR R148, R333); a minion is closed only by its run's
// own Ending or with its root (0089-MADR BR61d, L16, L23).
func (a *Agent) closeSessionOn(ctx context.Context, pr *peer, p acp.CloseSessionRequest) (acp.CloseSessionResponse, error) {
	if err := a.refuseMinion(pr, p.SessionId); err != nil {
		return acp.CloseSessionResponse{}, err
	}
	if err := a.closeSessionID(ctx, p.SessionId); err != nil {
		return acp.CloseSessionResponse{}, err
	}
	return acp.CloseSessionResponse{}, nil
}

// closeSessionID is a root's session/close, its steps as 0089-MADR "Closes
// and app exit" numbers them: (1) under Agent.mu, in one section, the root
// taken out of the sessions map and added to Agent.closingRoots under its
// own *liveSession (L26, BR66), its minionConn marked closing and the runs
// bound in it marked closed (BR86); (2) its tree shut down with CauseClose and
// its runs stopped (stopRoot); (3) one deadline, closeWait, for the root
// turn's idle and the snapshot's done (L18, R421); (4) the runs not done
// abandoned (abandonRest; K6, L3); (5) the root's minions and its log
// closed, once (closeRoot; L5); (6) its MCP servers closed now when its tree
// drained, else by its drain hook or Close, once (L13, L24); (7) 0087's
// scopes are 0087's; (8) its entry marked done, and deleted, by its own key,
// when the drain hook has marked it drained. The test hooks beforeClose,
// afterRemove and afterSeal run at its entry, after step (1) and after step
// (5); beforeShutdown, in step (2) before Tree.Shutdown.
func (a *Agent) closeSessionID(ctx context.Context, id acp.SessionId) error {
	if hook := a.beforeClose; hook != nil {
		hook(id)
	}
	a.mu.Lock()
	s, ok := a.sessions[id]
	var e *closingEntry
	var idle chan struct{}
	if ok {
		delete(a.sessions, id)
		e = &closingEntry{}
		if a.closingRoots == nil {
			a.closingRoots = map[*liveSession]*closingEntry{}
		}
		a.closingRoots[s] = e
		idle = s.idle
		if c := s.minionConn; c != nil {
			c.markClosed() // BR86: before any run can find its root gone
		}
	}
	a.mu.Unlock()
	if !ok {
		return invalidParams(id, "unknown session")
	}
	if hook := a.afterRemove; hook != nil {
		hook(s)
	}
	snap := a.stopRoot(s, subagent.CauseClose)
	turns := a.cancelMinionTurns(s)
	// The SDK has cancelled a running prompt; its last entries are written
	// before the log closes (0016-MADR A1). The root's turn, its minions'
	// turns and its runs share one deadline (0076-MADR R421; 0089-MADR L18).
	dl := newDeadline(closeWait)
	defer dl.stop()
	// The input's end ends the wait: the close stops after its step (3), its
	// root left in closingRoots for Close, which runs steps (4) to (8) within
	// exitWait (0089-MADR L22, L26).
	wait, release := eitherDeadline(dl, a.inputEnded)
	defer release()
	if idle != nil {
		select {
		case <-idle:
		case <-wait.c:
			if !chanClosed(a.inputEnded) {
				a.logger.WarnContext(ctx, "session/close: the running turn did not release in time; closing its log",
					slog.String("session", string(id)), slog.Duration("waited", closeWait))
			}
		}
	}
	// The wait marks nothing (Tree.Await, BR100): when the input's end, not
	// the close's own deadline, ended it with the root's turn, a minion's
	// turn or a run still going, the close stops after its step (3), so
	// Close's Tree.Wait waits for those runs and abandons the ones still
	// going (L22, BR102). Only the close's own deadline abandons here.
	waitMinionTurns(turns, wait)
	pending := s.runs.Await(snap, wait.c)
	if chanClosed(a.inputEnded) && !chanClosed(dl.c) &&
		(idle != nil && !chanClosed(idle) || !minionTurnsReleased(turns) || len(pending) > 0) {
		return nil // given over to Close at the input's end (L22): nothing abandoned or closed here
	}
	a.warnMinionTurns(turns, closeWait)
	left := s.runs.Wait(snap, dl.c)
	a.abandonRest(s, left)
	err := a.closeRoot(s, dl.at)
	a.mu.Lock()
	e.done = true
	drained := e.drained || len(left) == 0
	if drained && a.closingRoots[s] == e {
		delete(a.closingRoots, s)
	}
	a.mu.Unlock()
	if drained {
		a.closeRootMCP(s)
	}
	if err != nil {
		return acp.NewInternalError(errData(acpext.ErrorData{Reason: err.Error()}))
	}
	return nil
}

// SetSessionConfigOption sets the model or the thinking level for the
// session's next prompt, and records the change (model_change,
// thinking_level_change).
func (a *Agent) SetSessionConfigOption(ctx context.Context, p acp.SetSessionConfigOptionRequest) (acp.SetSessionConfigOptionResponse, error) {
	return a.setConfigOptionOn(ctx, a.outer, p)
}

// setConfigOptionOn is SetSessionConfigOption asked by peer pr: a minion's
// id is refused from any peer (0076-MADR R148, R333; 0089-MADR K3).
func (a *Agent) setConfigOptionOn(ctx context.Context, pr *peer, p acp.SetSessionConfigOptionRequest) (acp.SetSessionConfigOptionResponse, error) {
	v := p.ValueId
	if v == nil {
		return acp.SetSessionConfigOptionResponse{}, acp.NewInvalidParams(errData(acpext.ErrorData{Reason: "only select options are offered"}))
	}
	if err := a.refuseMinion(pr, v.SessionId); err != nil {
		return acp.SetSessionConfigOptionResponse{}, err
	}
	s, err := a.sessionOrRefusal(v.SessionId)
	if err != nil {
		return acp.SetSessionConfigOptionResponse{}, err
	}
	opts, err := a.setConfig(ctx, s, string(v.ConfigId), string(v.Value))
	if se, ok := errors.AsType[*switchError](err); ok {
		return acp.SetSessionConfigOptionResponse{}, invalidParams(s.id, se.Error())
	}
	if err != nil {
		return acp.SetSessionConfigOptionResponse{}, err
	}
	return acp.SetSessionConfigOptionResponse{ConfigOptions: opts}, nil
}
