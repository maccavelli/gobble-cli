package builtin

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/maccavelli/gobble-cli/internal/fsx"
	"github.com/maccavelli/gobble-cli/tool"
)

const (
	// maxLines and maxBytes bound what a read or a command's output gives
	// the model (0005-MADR, Tools).
	maxLines = 2000
	maxBytes = 50 * 1024
	// maxSummary is a summary's length in bytes (0008-MADR D19 item 3).
	maxSummary = 400
)

// Options configure the built-in tools. Until gobble has a settings file
// they are set in Go by an embedder or by gobble's CLI (0005-PLAN F1,
// owner's decision 2 of 2026-10-07).
type Options struct {
	// ShellPath is the bash to run. Empty finds one: on Windows Git's bash,
	// elsewhere bash on PATH.
	ShellPath string
	// ShellCommandPrefix runs before every bash command, on a line of its
	// own, such as "set -euo pipefail" or a source of an environment file.
	ShellCommandPrefix string
	// MaxTimeout caps a command's timeout. Zero is 10 minutes.
	MaxTimeout time.Duration
	// OutputDir holds the whole output of commands too long to show, as
	// gobble-bash-<id>.log files kept 7 days. read may open files there
	// without asking. Empty is gobble-output in the OS temp directory.
	OutputDir string
	// ReportOutput, when set, is told a failure to write a command's whole
	// output to OutputDir, as D1's error; the model is told it too
	// (0092-MADR K6b, K6b-r).
	ReportOutput func(error)
	// UseClientTerminal runs bash in the client's terminal when the client
	// offers terminals (tool.Env.Terminal), so the user can watch it
	// (0005-PLAN F1d-3). Off, or with no client terminal, bash runs here.
	UseClientTerminal bool
	// Descriptions are the user's description templates, by tool name,
	// each in place of the built-in's when it passes CheckDescription
	// (0022-MADR D15).
	Descriptions map[string]string
}

// goosWindows is runtime.GOOS on Windows.
const goosWindows = "windows"

// The names the shell's parsing and interception compare (0005-PLAN F6-3):
// bash's, mkdir's, and the file tools' path argument.
const (
	nameBash  = "bash"
	nameMkdir = "mkdir"
	keyPath   = "path"
)

// defaultMaxTimeout is MaxTimeout's zero value.
const defaultMaxTimeout = 10 * time.Minute

func (o Options) withDefaults() Options {
	if o.MaxTimeout <= 0 {
		o.MaxTimeout = defaultMaxTimeout
	}
	if o.OutputDir == "" {
		o.OutputDir = filepath.Join(os.TempDir(), "gobble-output")
	}
	return o
}

// ToolsWith returns the built-in tools configured by o, in 0012-MADR D7's
// order: read, write, edit, grep, find, tree, move, delete, copy, mkdir
// and bash, and on Windows powershell; each with the user's description
// when o has one that passes CheckDescription.
func ToolsWith(o Options) []tool.Tool {
	o = o.withDefaults()
	ts := []tool.Tool{readWith(o), Write(), Edit(), Grep(), Find(), Tree(), Move(), Delete(), Copy(), Mkdir(), Todo(), bashWith(o)}
	if runtime.GOOS == goosWindows {
		ts = append(ts, powershellWith(o))
	}
	return redescribe(ts, o)
}

// Tools is ToolsWith the default options.
func Tools() []tool.Tool {
	return ToolsWith(Options{})
}

// Names are the built-in tools' names, in Tools' order.
func Names() []string {
	ts := Tools()
	names := make([]string, len(ts))
	for i, t := range ts {
		names[i] = t.Spec().Name
	}
	return names
}

// title is s on one line, whole: acpserver cuts the title a client sees,
// and a permission question shows it all (0029-MADR D3, as amended).
func title(s string) string { return strings.Join(strings.Fields(s), " ") }

// summary is s cut to maxSummary bytes on a rune boundary.
func summary(s string) string {
	if len(s) <= maxSummary {
		return s
	}
	cut := maxSummary - len("…")
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return s[:cut] + "…"
}

// count is n with its noun: "1 line", "3 lines".
func count(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return strconv.Itoa(n) + " " + many
}

func countLines(s string) int {
	if s == "" {
		return 0
	}
	return strings.Count(strings.TrimSuffix(s, "\n"), "\n") + 1
}

// textIO reads and writes a call's text files: through the client
// (tool.Env.Files) when it offers them and the path is inside the
// workspace roots, so the call sees the client's unsaved changes; else
// through the workspace (0005-PLAN F1d-3). Confinement is the workspace's
// either way: a path is opened through it, or its parent made through it,
// before the client is asked, and that refuses a path that leaves the
// roots, a symbolic link's included. A file read is a regular file, so a
// FIFO is refused rather than waited on (0037-MADR D7).
type textIO struct {
	ctx   context.Context
	ws    fsx.Workspace
	files tool.TextFiles
}

// textIOFor is abs's textIO for a call.
func textIOFor(ctx context.Context, env tool.Env, ws fsx.Workspace, abs string) textIO {
	t := textIO{ctx: ctx, ws: ws}
	if env.Files != nil && !(fsx.Workspace{Roots: roots(env)}).Outside(abs) {
		t.files = env.Files
	}
	return t
}

func (t textIO) read(abs string) ([]byte, error) {
	f, err := t.ws.OpenRegular(abs)
	if err != nil {
		return nil, err
	}
	if t.files == nil {
		defer f.Close() //nolint:errcheck // read-only
		return io.ReadAll(f)
	}
	f.Close() //nolint:errcheck,gosec // opened only to check it is a regular file
	s, err := t.files.ReadTextFile(t.ctx, abs)
	return []byte(s), err
}

func (t textIO) write(abs string, data []byte) error {
	if t.files == nil {
		return t.ws.WriteFile(abs, data)
	}
	if _, err := t.ws.Stat(abs); err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		if err := t.ws.MkdirAll(filepath.Dir(abs)); err != nil {
			return err
		}
	}
	return t.files.WriteTextFile(t.ctx, abs, string(data))
}

// argLocations are a call's locations (tool.Locator): the absolute paths
// its arguments under keys name, in that order, each with no line.
// pathSubject is the rules' subject of a tool whose paths are its keys'
// arguments, resolved; with none given, the working directory, as grep,
// find and tree default to it (0005-PLAN F6-2 decision 3).
func pathSubject(keys ...string) func(tool.Call, tool.Env) tool.Subject {
	return func(c tool.Call, env tool.Env) tool.Subject {
		var paths []string
		for _, k := range keys {
			if p := argString(c, k); p != "" {
				paths = append(paths, resolve(env, p))
			}
		}
		if len(paths) == 0 && env.Cwd != "" {
			paths = []string{env.Cwd}
		}
		return tool.Subject{Paths: paths}
	}
}

func argLocations(keys ...string) func(tool.Call, tool.Env) []tool.Location {
	return func(c tool.Call, env tool.Env) []tool.Location {
		var out []tool.Location
		for _, k := range keys {
			if p := argString(c, k); p != "" {
				out = append(out, tool.Location{Path: resolve(env, p)})
			}
		}
		return out
	}
}
