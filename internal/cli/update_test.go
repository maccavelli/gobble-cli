package cli

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/flate"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"

	lib "github.com/maccavelli/go-selfupdate-lib/buildinfo"
	"github.com/maccavelli/go-selfupdate-lib/selfupdate"
	"github.com/maccavelli/go-selfupdate-lib/selfupdate/archive"
	"github.com/maccavelli/go-selfupdate-lib/selfupdate/selfupdatetest"

	"github.com/maccavelli/gobble-cli/internal/buildinfo"
	"github.com/maccavelli/gobble-cli/jsonx"
)

// testBinary is this test binary's bytes: an executable image for the
// running platform, which the unpacker's image check accepts (0083-MADR
// G5).
var testBinary = sync.OnceValues(func() ([]byte, error) {
	p, err := os.Executable()
	if err != nil {
		return nil, err
	}
	return os.ReadFile(p)
})

// updateFixture serves gobble's releases on loopback and points the
// updater at them: its API, a target file under a scratch home, and a
// probe that records what it ran (0048-MADR D7).
type updateFixture struct {
	srv    *selfupdatetest.GitHubServer
	gobble string // GOBBLE_HOME
	target string // the file an install replaces
	old    []byte // target's bytes before the run
	// probeVersion is what the probe prints as "version".
	probeVersion string

	mu     sync.Mutex
	probed []string
}

// runningPlatform reports whether the running platform is a release target.
func runningPlatform(t *testing.T) bool {
	t.Helper()
	spec, err := releaseSpec()
	if err != nil {
		t.Fatal(err)
	}
	return slices.Contains(spec.Targets(), selfupdate.Platform{OS: runtime.GOOS, Arch: runtime.GOARCH})
}

// runningTarget is the running platform as a release target.
func runningTarget() selfupdate.Platform {
	return selfupdate.Platform{OS: runtime.GOOS, Arch: runtime.GOARCH}
}

// programName is the program's name inside goos's archive: gobble, or
// gobble.exe on Windows (0083-MADR G3).
func programName(goos string) string {
	if goos == "windows" {
		return updateProduct + ".exe"
	}
	return updateProduct
}

// archiveName is the running platform's archive as 0083-MADR G2 names it.
func archiveName() string {
	ext := ".tar.gz"
	if runtime.GOOS == "windows" {
		ext = ".zip"
	}
	return updateProduct + "-" + runtime.GOOS + "-" + runtime.GOARCH + ext
}

// archiveRelease is release tag as the release workflow packs it from the
// embedded spec (0083-MADR G1 to G4): each target's archive, named by
// spec.AssetName in spec.FormatFor's format, and SHA256SUMS over the
// archives. The running platform's archive holds body as gobble[.exe];
// every other archive, and the running platform's when body is nil, holds
// a few bytes of text.
func archiveRelease(t *testing.T, tag string, body []byte) selfupdatetest.ReleaseSpec {
	t.Helper()
	return archiveReleaseWith(t, tag, body, programName(runtime.GOOS), "")
}

// archiveReleaseWith is archiveRelease with the running platform's program
// stored as member, and, when sum is not empty, sum as that archive's
// digest in SHA256SUMS.
func archiveReleaseWith(t *testing.T, tag string, body []byte, member, sum string) selfupdatetest.ReleaseSpec {
	t.Helper()
	spec, err := releaseSpec()
	if err != nil {
		t.Fatal(err)
	}
	rel := selfupdatetest.ReleaseSpec{Tag: tag, Immutable: true}
	var sums strings.Builder
	for _, p := range spec.Targets() {
		f, ok := spec.FormatFor(p)
		if !ok {
			t.Fatalf("the release spec packs %s/%s as a bare binary, not an archive (packaging %q)", p.OS, p.Arch, spec.Packaging)
		}
		name, err := spec.AssetName(updateProduct, p)
		if err != nil {
			t.Fatal(err)
		}
		prog, content := programName(p.OS), []byte("gobble "+tag+" "+p.OS+"/"+p.Arch+"\n")
		running := p == runningTarget()
		if running {
			prog = member
			if body != nil {
				content = body
			}
		}
		b := packArchive(t, f, prog, content)
		digest := sha256Hex(b)
		if running && sum != "" {
			digest = sum
		}
		sums.WriteString(digest + "  " + name + "\n")
		rel.Assets = append(rel.Assets, selfupdatetest.AssetSpec{Name: name, Body: b})
	}
	rel.Assets = append(rel.Assets, selfupdatetest.AssetSpec{Name: "SHA256SUMS", Body: []byte(sums.String())})
	return rel
}

// packArchive is an archive in format f whose one member is body, named
// member, with mode 0755, as the release workflow packs a program
// (0083-MADR G3). It compresses fast: the bytes, not the ratio, matter.
func packArchive(t *testing.T, f archive.Format, member string, body []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	switch f {
	case archive.TarGz:
		zw, err := gzip.NewWriterLevel(&buf, gzip.BestSpeed)
		if err != nil {
			t.Fatal(err)
		}
		tw := tar.NewWriter(zw)
		if err := tw.WriteHeader(&tar.Header{Typeflag: tar.TypeReg, Name: member, Mode: 0o755, Size: int64(len(body))}); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write(body); err != nil {
			t.Fatal(err)
		}
		if err := tw.Close(); err != nil {
			t.Fatal(err)
		}
		if err := zw.Close(); err != nil {
			t.Fatal(err)
		}
	case archive.Zip:
		zw := zip.NewWriter(&buf)
		zw.RegisterCompressor(zip.Deflate, func(w io.Writer) (io.WriteCloser, error) {
			return flate.NewWriter(w, flate.BestSpeed)
		})
		h := &zip.FileHeader{Name: member, Method: zip.Deflate}
		h.SetMode(0o755)
		w, err := zw.CreateHeader(h)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write(body); err != nil {
			t.Fatal(err)
		}
		if err := zw.Close(); err != nil {
			t.Fatal(err)
		}
	default:
		t.Fatalf("the release spec names format %q, which this fixture does not write", f)
	}
	return buf.Bytes()
}

// releaseIdentity makes the running identity a release build of version v.
func releaseIdentity(t *testing.T, v string) {
	t.Helper()
	old := identity
	t.Cleanup(func() { identity = old })
	identity = func() buildinfo.Info {
		return buildinfo.Info{Version: strings.TrimPrefix(v, "v"), Release: true, Go: "1.27.3",
			OS: runtime.GOOS, Arch: runtime.GOARCH, Lib: lib.Info{Version: v, Kind: lib.KindRelease}}
	}
}

// newUpdateFixture serves releases, runs as release current, and installs
// to a file under a scratch home, outside the network guard's reach.
func newUpdateFixture(t *testing.T, current string, releases ...selfupdatetest.ReleaseSpec) *updateFixture {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("GH_TOKEN", "")
	t.Setenv("GITHUB_TOKEN", "")
	t.Setenv("AI_AGENT", "")
	releaseIdentity(t, current)
	name := "gobble"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	f := &updateFixture{
		srv:    selfupdatetest.NewGitHubServer(t, updateOwner, updateRepo, releases...),
		gobble: t.TempDir(),
		target: filepath.Join(home, ".local", "bin", name),
		old:    []byte("gobble " + current + "\n"),
	}
	if err := os.MkdirAll(filepath.Dir(f.target), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(f.target, f.old, 0o755); err != nil { //nolint:gosec // an executable's mode
		t.Fatal(err)
	}
	old := updaterDeps
	t.Cleanup(func() { updaterDeps = old })
	updaterDeps = updateDeps{
		apiBase:  f.srv.APIBase,
		client:   f.srv.Client,
		target:   selfupdate.TargetPolicy{ExecutablePath: f.target},
		probeRun: f.probe,
	}
	return f
}

func (f *updateFixture) probe(_ context.Context, path string, _ []string, stdout io.Writer) error {
	f.mu.Lock()
	f.probed = append(f.probed, path)
	v := f.probeVersion
	f.mu.Unlock()
	_, err := io.WriteString(stdout, `{"name":"gobble","version":"`+v+`"}`+"\n")
	return err
}

// probes is the paths the probe ran on, in order.
func (f *updateFixture) probes() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.probed)
}

// installed is the target's path with symlinks resolved, as the installer
// names it to the probe.
func (f *updateFixture) installed(t *testing.T) string {
	t.Helper()
	p, err := filepath.EvalSymlinks(f.target)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func (f *updateFixture) run(t *testing.T, args ...string) result {
	t.Helper()
	return runIn(t, f.gobble, append([]string{"update"}, args...)...)
}

// unchanged fails the test when the target's bytes changed.
func (f *updateFixture) unchanged(t *testing.T) {
	t.Helper()
	b, err := os.ReadFile(f.target)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(b, f.old) {
		t.Fatalf("target changed: %d bytes", len(b))
	}
}

func TestUpdateHelp(t *testing.T) {
	r := runMain(t, nil, "update", "--help")
	if r.code != ExitOK {
		t.Fatalf("exit %d, stderr %q", r.code, r.stderr)
	}
	for _, want := range []string{"--check", "--yes", "-y", "--force", "--dry-run", "--json", "--release=vX.Y.Z", "Exit status:"} {
		if !strings.Contains(r.stdout, want) {
			t.Errorf("help lacks %q:\n%s", want, r.stdout)
		}
	}
	if strings.Contains(r.stdout, "--channel") {
		t.Errorf("help offers --channel:\n%s", r.stdout)
	}
	k, err := newParser(&Root{}, &bytes.Buffer{}, &bytes.Buffer{})
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, c := range k.Model.Children {
		if c.Name == "update" {
			for _, fl := range c.Flags {
				names = append(names, fl.Name)
			}
		}
	}
	slices.Sort(names)
	if want := []string{"check", "dry-run", "force", "json", "release", "yes"}; !slices.Equal(names, want) {
		t.Errorf("update's own flags %v, want %v", names, want)
	}
}

func TestUpdateCheck(t *testing.T) {
	f := newUpdateFixture(t, "v0.3.1", archiveRelease(t, "v0.3.1", nil), archiveRelease(t, "v0.4.0", nil))
	r := f.run(t, "--check")
	if r.code != ExitUpdateAvailable || r.stdout != "" || !strings.Contains(r.stderr, "gobble: update available: v0.3.1 -> v0.4.0\n") {
		t.Fatalf("exit %d, stdout %q, stderr %q", r.code, r.stdout, r.stderr)
	}
	f.unchanged(t)

	f = newUpdateFixture(t, "v0.4.0", archiveRelease(t, "v0.3.1", nil), archiveRelease(t, "v0.4.0", nil))
	r = f.run(t, "--check")
	if r.code != ExitOK || r.stdout != "" || !strings.Contains(r.stderr, "gobble: up to date (v0.4.0)\n") {
		t.Fatalf("exit %d, stdout %q, stderr %q", r.code, r.stdout, r.stderr)
	}
}

func TestUpdateJSON(t *testing.T) {
	f := newUpdateFixture(t, "v0.3.1", archiveRelease(t, "v0.4.0", nil))
	r := f.run(t, "--check", "--json")
	lines := strings.Split(strings.TrimSuffix(r.stdout, "\n"), "\n")
	var last struct {
		Kind     string `json:"kind"`
		ExitCode int    `json:"exit_code"`
	}
	for _, l := range lines {
		var v map[string]any
		if err := jsonx.Unmarshal([]byte(l), &v); err != nil {
			t.Fatalf("not a JSON line: %q: %v", l, err)
		}
	}
	if err := jsonx.Unmarshal([]byte(lines[len(lines)-1]), &last); err != nil {
		t.Fatal(err)
	}
	if r.code != ExitUpdateAvailable || last.Kind != "result" || last.ExitCode != r.code {
		t.Fatalf("exit %d, last line %+v, stdout %q", r.code, last, r.stdout)
	}
}

func TestUpdateContradiction(t *testing.T) {
	f := newUpdateFixture(t, "v0.3.1", archiveRelease(t, "v0.4.0", nil))
	for _, extra := range []string{"--yes", "--force", "--dry-run"} {
		r := f.run(t, "--check", extra)
		if r.code != ExitUsage || !strings.Contains(r.stderr, "contradictory") {
			t.Errorf("--check %s: exit %d, stderr %q", extra, r.code, r.stderr)
		}
	}
	if n := len(f.srv.Requests()); n != 0 {
		t.Errorf("the server saw %d requests", n)
	}
}

func TestUpdateRelease(t *testing.T) {
	f := newUpdateFixture(t, "v0.1.0", archiveRelease(t, "v0.2.0", nil), archiveRelease(t, "v0.3.0", nil))
	if r := f.run(t, "--check"); r.code != ExitUpdateAvailable || !strings.Contains(r.stderr, "v0.1.0 -> v0.3.0\n") {
		t.Fatalf("latest: exit %d, stderr %q", r.code, r.stderr)
	}
	if r := f.run(t, "--check", "--release", "v0.2.0"); r.code != ExitUpdateAvailable || !strings.Contains(r.stderr, "v0.1.0 -> v0.2.0\n") {
		t.Fatalf("--release v0.2.0: exit %d, stderr %q", r.code, r.stderr)
	}
}

// An update from an archive release installs the program inside it,
// probed staged and then installed (0083-MADR G3, G5).
func TestUpdateApplyArchive_0083(t *testing.T) {
	if !runningPlatform(t) {
		t.Skipf("%s/%s is not a release target", runtime.GOOS, runtime.GOARCH)
	}
	bin, err := testBinary()
	if err != nil {
		t.Fatal(err)
	}
	f := newUpdateFixture(t, "v0.3.1", archiveRelease(t, "v0.4.0", bin))
	f.probeVersion = "0.4.0"
	r := f.run(t, "--yes")
	if r.code != ExitOK || !strings.Contains(r.stderr, "gobble: updated v0.3.1 -> v0.4.0\n") {
		t.Fatalf("exit %d, stderr %q", r.code, r.stderr)
	}
	got, err := os.ReadFile(f.target)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, bin) {
		t.Fatalf("target is %d bytes, not the release's %d", len(got), len(bin))
	}
	installed, err := filepath.EvalSymlinks(f.target)
	if err != nil {
		t.Fatal(err)
	}
	f.mu.Lock()
	probed := slices.Clone(f.probed)
	f.mu.Unlock()
	if len(probed) < 2 || probed[0] == installed || probed[len(probed)-1] != installed {
		t.Fatalf("probed %q; want the staged file, then %q", probed, installed)
	}
}

// An archive whose gobble is not an executable for the platform is
// refused by the unpacker (0083-MADR G5).
func TestUpdateArchiveBadImage_0083(t *testing.T) {
	if !runningPlatform(t) {
		t.Skipf("%s/%s is not a release target", runtime.GOOS, runtime.GOARCH)
	}
	f := newUpdateFixture(t, "v0.3.1", archiveRelease(t, "v0.4.0", []byte("#!/bin/sh\necho not gobble\n")))
	f.probeVersion = "0.4.0"
	r := f.run(t, "--yes")
	if r.code != ExitFailure || !strings.Contains(r.stderr, "update failed: ") || !strings.Contains(r.stderr, "integrity") {
		t.Fatalf("exit %d, stderr %q", r.code, r.stderr)
	}
	f.unchanged(t)
}

func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// A release with no archive for the running platform, such as v0.12.0's
// bare binaries, is refused, naming the archive; going back to one is done
// by hand (0083-MADR G10).
func TestUpdateRefusesBareRelease_0083(t *testing.T) {
	if !runningPlatform(t) {
		t.Skipf("%s/%s is not a release target", runtime.GOOS, runtime.GOARCH)
	}
	bin, err := testBinary()
	if err != nil {
		t.Fatal(err)
	}
	rel := selfupdatetest.NewRelease(updateProduct, "v0.4.0", []selfupdate.Platform{runningTarget()},
		func(selfupdate.Platform) []byte { return bin })
	f := newUpdateFixture(t, "v0.3.1", rel)
	f.probeVersion = "0.4.0"
	r := f.run(t, "--yes")
	if r.code != ExitFailure || !strings.Contains(r.stderr, "update failed: ") ||
		!strings.Contains(r.stderr, `"`+archiveName()+`"`) || !strings.Contains(r.stderr, "unsupported platform") {
		t.Fatalf("exit %d, stderr %q", r.code, r.stderr)
	}
	f.unchanged(t)
}

// An archive whose SHA256SUMS line is another file's digest is refused
// before it is unpacked (0083-MADR G4).
func TestUpdateArchiveChecksum_0083(t *testing.T) {
	if !runningPlatform(t) {
		t.Skipf("%s/%s is not a release target", runtime.GOOS, runtime.GOARCH)
	}
	bin, err := testBinary()
	if err != nil {
		t.Fatal(err)
	}
	other := sha256Hex([]byte("another file\n"))
	f := newUpdateFixture(t, "v0.3.1", archiveReleaseWith(t, "v0.4.0", bin, programName(runtime.GOOS), other))
	f.probeVersion = "0.4.0"
	r := f.run(t, "--yes")
	if r.code != ExitFailure || !strings.Contains(r.stderr, "update failed: ") || !strings.Contains(r.stderr, "integrity") {
		t.Fatalf("exit %d, stderr %q", r.code, r.stderr)
	}
	f.unchanged(t)
}

// An archive holding the program under its download's name, and nothing
// named gobble[.exe], holds no program (0083-MADR G5).
func TestUpdateArchiveWrongMember_0083(t *testing.T) {
	if !runningPlatform(t) {
		t.Skipf("%s/%s is not a release target", runtime.GOOS, runtime.GOARCH)
	}
	bin, err := testBinary()
	if err != nil {
		t.Fatal(err)
	}
	member := selfupdate.ExactAssetName(updateProduct, runningTarget())
	f := newUpdateFixture(t, "v0.3.1", archiveReleaseWith(t, "v0.4.0", bin, member, ""))
	f.probeVersion = "0.4.0"
	r := f.run(t, "--yes")
	if r.code != ExitFailure || !strings.Contains(r.stderr, "update failed: ") || !strings.Contains(r.stderr, "holds no program") {
		t.Fatalf("exit %d, stderr %q", r.code, r.stderr)
	}
	f.unchanged(t)
}

// A dry run downloads, checks and unpacks the archive and probes the
// staged program, and installs nothing (0083-MADR G5); its JSON names the
// archive it unpacks (G17).
func TestUpdateDryRunArchive_0083(t *testing.T) {
	if !runningPlatform(t) {
		t.Skipf("%s/%s is not a release target", runtime.GOOS, runtime.GOARCH)
	}
	bin, err := testBinary()
	if err != nil {
		t.Fatal(err)
	}
	t.Run("text", func(t *testing.T) {
		f := newUpdateFixture(t, "v0.3.1", archiveRelease(t, "v0.4.0", bin))
		f.probeVersion = "0.4.0"
		r := f.run(t, "--dry-run", "--yes")
		if r.code != ExitOK {
			t.Fatalf("exit %d, stderr %q", r.code, r.stderr)
		}
		f.unchanged(t)
		if probed := f.probes(); len(probed) != 1 || probed[0] == f.installed(t) {
			t.Fatalf("probed %q; want the staged file once", probed)
		}
	})
	t.Run("json", func(t *testing.T) {
		f := newUpdateFixture(t, "v0.3.1", archiveRelease(t, "v0.4.0", bin))
		f.probeVersion = "0.4.0"
		r := f.run(t, "--dry-run", "--yes", "--json")
		if r.code != ExitOK {
			t.Fatalf("exit %d, stdout %q, stderr %q", r.code, r.stdout, r.stderr)
		}
		type line struct {
			Kind  string `json:"kind"`
			Asset string `json:"asset"`
		}
		var lines []line
		for l := range strings.Lines(r.stdout) {
			var v line
			if err := jsonx.Unmarshal([]byte(l), &v); err != nil {
				t.Fatalf("not a JSON line: %q: %v", l, err)
			}
			lines = append(lines, v)
		}
		if !slices.Contains(lines, line{Kind: "unpacking", Asset: archiveName()}) {
			t.Errorf("no unpacking line for %s in %q", archiveName(), r.stdout)
		}
		if len(lines) == 0 || lines[len(lines)-1].Kind != "result" {
			t.Errorf("the last line is not the result: %q", r.stdout)
		}
		f.unchanged(t)
	})
}

// An update replaces the running file under its own name, such as a
// download's, and makes no gobble beside it (0083-MADR G7).
func TestUpdateKeepsName_0083(t *testing.T) {
	if !runningPlatform(t) {
		t.Skipf("%s/%s is not a release target", runtime.GOOS, runtime.GOARCH)
	}
	bin, err := testBinary()
	if err != nil {
		t.Fatal(err)
	}
	f := newUpdateFixture(t, "v0.3.1", archiveRelease(t, "v0.4.0", bin))
	f.probeVersion = "0.4.0"
	dir := filepath.Dir(f.target)
	if err := os.Remove(f.target); err != nil {
		t.Fatal(err)
	}
	f.target = filepath.Join(dir, selfupdate.ExactAssetName(updateProduct, runningTarget()))
	if err := os.WriteFile(f.target, f.old, 0o755); err != nil { //nolint:gosec // an executable's mode
		t.Fatal(err)
	}
	updaterDeps.target.ExecutablePath = f.target
	r := f.run(t, "--yes")
	if r.code != ExitOK || !strings.Contains(r.stderr, "gobble: updated v0.3.1 -> v0.4.0\n") {
		t.Fatalf("exit %d, stderr %q", r.code, r.stderr)
	}
	got, err := os.ReadFile(f.target)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, bin) {
		t.Fatalf("%s is %d bytes, not the release's %d", f.target, len(got), len(bin))
	}
	for _, name := range []string{"gobble", "gobble.exe"} {
		if _, err := os.Lstat(filepath.Join(dir, name)); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("%s is beside %s (%v)", name, f.target, err)
		}
	}
	if probed := f.probes(); len(probed) == 0 || probed[len(probed)-1] != f.installed(t) {
		t.Fatalf("probed %q; want %q last", probed, f.installed(t))
	}
}

func TestUpdateAgentGuard(t *testing.T) {
	f := newUpdateFixture(t, "v0.3.1", archiveRelease(t, "v0.4.0", nil))
	t.Setenv("AI_AGENT", "gobble")
	for _, args := range [][]string{nil, {"--yes"}, {"--dry-run"}, {"--yes", "--force"}} {
		r := f.run(t, args...)
		if r.code != ExitFailure || r.stderr != "Error: "+agentRefusal+"\n" {
			t.Errorf("%v: exit %d, stderr %q", args, r.code, r.stderr)
		}
	}
	if n := len(f.srv.Requests()); n != 0 {
		t.Fatalf("the server saw %d requests", n)
	}
	f.unchanged(t)
	if r := f.run(t, "--check"); r.code != ExitUpdateAvailable {
		t.Fatalf("--check: exit %d, stderr %q", r.code, r.stderr)
	}
}

func TestUpdateSymlink(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("a symlink needs privileges on Windows")
	}
	if !runningPlatform(t) {
		t.Skipf("%s/%s is not a release target", runtime.GOOS, runtime.GOARCH)
	}
	bin, err := testBinary()
	if err != nil {
		t.Fatal(err)
	}
	f := newUpdateFixture(t, "v0.3.1", archiveRelease(t, "v0.4.0", bin))
	f.probeVersion = "0.4.0"
	link := filepath.Join(filepath.Dir(f.target), "gobble-link")
	if err := os.Symlink(f.target, link); err != nil {
		t.Fatal(err)
	}
	updaterDeps.target.ExecutablePath = link
	r := f.run(t, "--yes")
	// The library names the link and its target; gobble's hint names neither,
	// and is not D6's (0048-MADR A2-3).
	if r.code != ExitFailure || !strings.Contains(r.stderr, "refusing to update through a symlink") ||
		!strings.Contains(r.stderr, link+" links to ") || !strings.Contains(r.stderr, symlinkHint) ||
		strings.Contains(r.stderr, "Install gobble there") {
		t.Fatalf("exit %d, stderr %q", r.code, r.stderr)
	}
	f.unchanged(t)
}

// A binary outside the home directory gets D6's hint, naming it.
func TestUpdateOutsideHome(t *testing.T) {
	if !runningPlatform(t) {
		t.Skipf("%s/%s is not a release target", runtime.GOOS, runtime.GOARCH)
	}
	bin, err := testBinary()
	if err != nil {
		t.Fatal(err)
	}
	f := newUpdateFixture(t, "v0.3.1", archiveRelease(t, "v0.4.0", bin))
	f.probeVersion = "0.4.0"
	f.target = filepath.Join(t.TempDir(), filepath.Base(f.target))
	if err := os.WriteFile(f.target, f.old, 0o755); err != nil { //nolint:gosec // an executable's mode
		t.Fatal(err)
	}
	updaterDeps.target.ExecutablePath = f.target
	r := f.run(t, "--yes")
	if r.code != ExitFailure || !strings.Contains(r.stderr, "outside allowed roots") ||
		!strings.Contains(r.stderr, "hint: ") || !strings.Contains(r.stderr, f.target+" is not one") ||
		strings.Contains(r.stderr, symlinkHint) {
		t.Fatalf("exit %d, stderr %q", r.code, r.stderr)
	}
	f.unchanged(t)
}

// The probe looks for what `gobble version --json` prints (0048-MADR Q5).
func TestUpdateProbeWant(t *testing.T) {
	if got, want := probeWant("v0.4.0"), `"version":"0.4.0"`; got != want {
		t.Fatalf("probeWant(v0.4.0) = %q, want %q", got, want)
	}
	releaseIdentity(t, "v0.4.0")
	r := runMain(t, nil, "version", "--json")
	if r.code != ExitOK || !strings.Contains(r.stdout, probeWant("v0.4.0")) {
		t.Fatalf("exit %d, stdout %q lacks %q", r.code, r.stdout, probeWant("v0.4.0"))
	}
}
