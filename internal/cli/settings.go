package cli

import (
	_ "embed" // the models.json template
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"time"

	"github.com/maccavelli/gobble-cli/acpserver"
	"github.com/maccavelli/gobble-cli/compaction"
	"github.com/maccavelli/gobble-cli/internal/config"
	"github.com/maccavelli/gobble-cli/internal/fsaccess"
	"github.com/maccavelli/gobble-cli/internal/fsx"
	"github.com/maccavelli/gobble-cli/llm"
	"github.com/maccavelli/gobble-cli/permission"
)

// processOnce holds the process settings, resolved once a run.
type processOnce struct {
	once sync.Once
	r    config.Resolved
}

// parseOverrides parses each --set PATH=VALUE (0018-MADR D10). An error is
// a usage error, in ParseOverride's words.
func parseOverrides(args []string) ([]config.Override, error) {
	out := make([]config.Override, 0, len(args))
	for _, a := range args {
		o, err := config.ParseOverride(a)
		if err != nil {
			return nil, usageErrorf("%v", err)
		}
		out = append(out, o)
	}
	return out, nil
}

// settingsOptions are Resolve's options for cwd: the global file, cwd's
// project file, applied when the project is trusted (0005-PLAN F6-1), and
// --set.
func (e *runEnv) settingsOptions(cwd string) (config.Options, error) {
	d, _, err := systemDirs()
	if err != nil {
		return config.Options{}, failf("%v", err)
	}
	trusted := func(string) bool {
		_, d := e.projectTrust(cwd)
		return d.Trusted
	}
	return config.Options{ConfigDir: d.Config, Cwd: cwd, Overrides: e.overrides, Trusted: trusted}, nil
}

// processSettings are the process keys' settings (0018-MADR D16): resolved
// once, for the first cwd asked, and cached, so their diagnostics print
// once a run. `gobble acp` asks with "", which reads no project file.
func (e *runEnv) processSettings(cwd string) config.Resolved {
	e.process.once.Do(func() {
		e.process.r = e.resolveSettings(cwd, config.ReadProcess, e.warnf)
	})
	return e.process.r
}

// sessionSettings are the session keys' settings for a session in cwd,
// resolved each time a session starts; their diagnostics go to the log.
func (e *runEnv) sessionSettings(cwd string) config.Resolved {
	return e.resolveSettings(cwd, config.ReadSession, func(format string, args ...any) {
		e.log().Warn("settings", slog.String("message", fmt.Sprintf(format, args...)))
	})
}

// resolveSettings resolves read's keys for cwd, reporting each diagnostic;
// without a config directory it is the defaults.
func (e *runEnv) resolveSettings(cwd string, read config.Read, report func(string, ...any)) config.Resolved {
	opts, err := e.settingsOptions(cwd)
	if err != nil {
		return config.Resolved{Settings: config.Defaults()}
	}
	opts.Read = read
	r, ds := config.Resolve(opts)
	for _, d := range ds {
		report("%s", d)
	}
	warnUnbuilt(r, report)
	return r
}

// unbuiltKeys are the subagents keys of features not built yet, which the
// settings still read: each says "not built" in the template (0089-MADR K9,
// H4).
var unbuiltKeys = []string{"subagents.isolation", "subagents.worktree.root", "subagents.worktree.include",
	"subagents.worktree.keepDays", "subagents.lockWaitMs", "subagents.resources", "subagents.tasks.max",
	"subagents.tasks.perMinion"}

// unbuiltWarned are the unbuilt keys already warned of, once per process.
var unbuiltWarned sync.Map

// warnUnbuilt reports each unbuilt key that r sets to a value other than
// its default, naming the key and the file that set it, once per process
// (0089-MADR K9, H4).
func warnUnbuilt(r config.Resolved, report func(string, ...any)) {
	defaults := config.Defaults()
	for _, path := range unbuiltKeys {
		got, ok := r.Settings.Value(path)
		want, _ := defaults.Value(path)
		if !ok || reflect.DeepEqual(got, want) {
			continue
		}
		if _, said := unbuiltWarned.LoadOrStore(path, true); said {
			continue
		}
		from := r.Origins[path].File
		if from == "" {
			from = "the settings"
		}
		report("%s: %s: not built yet: gobble reads it and does nothing with it", from, path)
	}
}

// toSession is a session's settings as acpserver takes them (0018-MADR
// D17): compaction is complete, so it never mixes defaults (0005-PLAN F5-2
// decision 8); the personality is the setting's, dry by default
// (0022-PLAN P2's deviation 1, P3), which agentOptions resolves.
func toSession(s config.Settings) acpserver.SessionSettings {
	return acpserver.SessionSettings{
		SteeringMode: s.SteeringMode, FollowUpMode: s.FollowUpMode, Thinking: s.DefaultThinkingLevel,
		CacheRetention: s.CacheRetention,
		Compaction: compaction.Settings{
			ReserveTokens: int(s.Compaction.ReserveTokens), KeepRecentTokens: int(s.Compaction.KeepRecentTokens),
			ThresholdPercent: int(s.Compaction.ThresholdPercent), ThresholdTokens: int(s.Compaction.ThresholdTokens),
		},
		MCPStartupWait: s.MCPStartupWait(), MCPStopGrace: s.MCPStopGrace(), MCPStopTimeout: s.MCPStopTimeout(),
		Retry: retryOf(s.Retry), AutoCompactionOff: !s.Compaction.Enabled, NoAutoResize: !s.Images.AutoResize, Personality: s.Personality,
		BombasticAccepted: s.BombasticAccepted, Rules: rulesOf(s.Permissions.Rules), AllowBypass: s.Permissions.AllowBypass,
		Subagents: subagentsOf(s.Subagents),
	}
}

// subagentsOf are a session's minion settings as acpserver takes them
// (0076-MADR R312).
func subagentsOf(s config.SubagentsSettings) acpserver.SubagentSettings {
	return acpserver.SubagentSettings{
		Enabled: s.Enabled, Model: s.Model, Models: s.Models, ProjectModels: s.ProjectModels,
		MaxToolCalls: int(s.MaxToolCalls), Budget: s.Budget, Isolation: s.Isolation,
		WorktreeRoot: s.Worktree.Root, WorktreeInclude: s.Worktree.Include, WorktreeKeepDays: int(s.Worktree.KeepDays),
		LockWait: time.Duration(s.LockWaitMs) * time.Millisecond, Resources: s.Resources,
		TasksMax: int(s.Tasks.Max), TasksPerMinion: int(s.Tasks.PerMinion),
	}
}

// subagentLimitsOf are the process's minion limits as acpserver takes
// them; maxConcurrent's 0 is 1 (0076-MADR R311, R312).
func subagentLimitsOf(s config.SubagentsSettings) acpserver.SubagentLimits {
	return acpserver.SubagentLimits{MaxConcurrent: max(1, int(s.MaxConcurrent)), MaxDepth: int(s.MaxDepth)}
}

// rulesOf are the settings' permission rules as the engine takes them, each
// with its file, line and layer (0005-PLAN F6-2 decisions 2 and 12).
// Resolve has checked each, so one that does not parse is a bug, left out.
func rulesOf(rules []config.PermissionRule) []permission.Spec {
	var out []permission.Spec
	for _, r := range rules {
		effect, text := r.Effect()
		s, err := permission.ParseSpec(permission.Mode(effect), text)
		if err != nil {
			continue
		}
		s.Source = permission.RuleSource{Layer: r.Source.Layer.String(), File: r.Source.File, Line: r.Source.Line}
		out = append(out, s)
	}
	return out
}

// retryOf is the retry settings as a session takes them (0005-PLAN F5-1).
func retryOf(r config.Retry) llm.Retry {
	ms := func(n int64) time.Duration { return time.Duration(n) * time.Millisecond }
	return llm.Retry{Off: !r.Enabled, MaxRetries: int(r.MaxRetries), BaseDelay: ms(r.BaseDelayMs), MaxDelay: ms(r.MaxDelayMs),
		OfflineWait: ms(r.OfflineWaitMs), AfterCut: r.RetryAfterCut}
}

// expandHome expands a leading ~ to the home directory, as the path keys
// allow (0018-MADR D14); without a home directory the path is unchanged.
func expandHome(p string) string {
	rest, ok := strings.CutPrefix(p, "~")
	if !ok || (rest != "" && rest[0] != '/' && rest[0] != '\\') {
		return p
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return p
	}
	return filepath.Join(home, rest)
}

// resolveAddDirs makes each --add-dir absolute against base (the --cwd
// directory, or the working directory for ""), and checks it is a
// directory (0018-MADR D14).
func resolveAddDirs(base string, dirs []string) ([]string, error) {
	out := make([]string, 0, len(dirs))
	for _, d := range dirs {
		abs, err := resolvePath(base, d)
		if err != nil {
			return nil, usageErrorf("--add-dir %s: %v", d, err)
		}
		if fi, err := os.Stat(abs); err != nil || !fi.IsDir() {
			return nil, usageErrorf("--add-dir %s: not a directory", d)
		}
		out = append(out, abs)
	}
	return out, nil
}

// modelsJSONTemplate is the commented models.json a first run creates: no
// provider, so it reads as no file (0079-MADR "The template", J21).
//
//go:embed modelsjson_template.jsonc
var modelsJSONTemplate []byte

// createModelsJSON is fsx.CreateNew; tests replace it to make a seed fail.
var createModelsJSON = fsx.CreateNew

// ensureSettingsFile creates <config>/settings.yaml from the template when
// it is missing (0018-MADR D9), as the first run of a command that loads
// settings does; a failure is a warning, and the run goes on. Then, whether
// or not settings.yaml was there, it creates <config>/models.json from its
// template when nothing is at that path (0079-MADR J5, J6).
func (e *runEnv) ensureSettingsFile() {
	d, _, err := systemDirs()
	if err != nil {
		return // the command reports the directories' error itself
	}
	e.ensureGlobalSettings(config.GlobalFile(d.Config))
	e.seedModelsJSON(d.Config)
}

// ensureGlobalSettings creates file, the global settings.yaml, from the
// template when it is missing; a failure is a warning (0018-MADR D9).
func (e *runEnv) ensureGlobalSettings(file string) {
	if _, err := os.Stat(file); !errors.Is(err, fs.ErrNotExist) {
		return
	}
	if err := config.Init(file); err != nil {
		if _, serr := os.Stat(file); serr == nil {
			return // another gobble created it first
		}
		if _, ok := errors.AsType[*fsaccess.Error](err); ok {
			e.warnf("%v", err) // D1's text names the file (0092-MADR K5c)
			return
		}
		e.warnf("create %s: %v", file, err)
	}
}

// seedModelsJSON creates dir/models.json from modelsJSONTemplate, owner-only,
// when nothing is at that path: never over an existing file, directory or
// symlink, and silently when it is there already or another gobble creates
// it first. A failure is logged to the log file only, never shown, labelled
// models.json (0079-MADR J7, J8a, J9a, J10b, J22); so is a temporary file
// left behind by a seed that succeeded, which is not a failure.
func (e *runEnv) seedModelsJSON(dir string) {
	path := filepath.Join(dir, "models.json")
	err := createModelsJSON(path, modelsJSONTemplate, 0o600)
	if errors.Is(err, fs.ErrExist) {
		err = nil // there already, or another gobble created it first
	}
	if err == nil || e.logs == nil {
		return
	}
	// D1's text in the record, still log-only (0092-MADR K5c; 0079-MADR J7).
	message := fsaccess.Explain(path, fsaccess.Create, err).Error()
	if errors.Is(err, fsx.ErrTempLeft) {
		message = "created " + path + "; " + err.Error()
	}
	e.logs.fileOnly().Warn("models.json", slog.String("message", message), slog.String("file", path))
}

// warnf warns on stderr, or under `gobble acp`, whose stdio is the
// protocol, in the log only (0018-MADR D7).
func (e *runEnv) warnf(format string, args ...any) {
	if e.logs != nil && e.logs.stderr == nil {
		e.log().Warn("settings", slog.String("message", fmt.Sprintf(format, args...)))
		return
	}
	e.out.Warnf(format, args...)
}
