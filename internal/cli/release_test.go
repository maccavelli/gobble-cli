package cli

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/maccavelli/go-selfupdate-lib/selfupdate"
	"github.com/maccavelli/go-selfupdate-lib/selfupdate/archive"
	"github.com/maccavelli/go-selfupdate-lib/selfupdate/releasespec"
)

// The release spec the build workflow reads (0004-PLAN Phase 4, amendment
// of 2026-10-07) parses, and says what was decided: one product with its
// identity command, five archive targets with no darwin/amd64, tar.gz on
// darwin and linux and zip on windows, each holding gobble or gobble.exe
// (0083-MADR G1, G2), the SBOM as the one extra from the extras artifact,
// and stable tags only. The updater embeds the same file (0048-MADR D2).
func TestReleaseSpec_0083(t *testing.T) {
	b, err := os.ReadFile("selfupdate-release.json")
	if err != nil {
		t.Fatal(err)
	}
	spec, err := releasespec.Parse(b)
	if err != nil {
		t.Fatal(err)
	}
	darwinArm64 := selfupdate.Platform{OS: "darwin", Arch: "arm64"}
	linuxAmd64 := selfupdate.Platform{OS: "linux", Arch: "amd64"}
	linuxArm64 := selfupdate.Platform{OS: "linux", Arch: "arm64"}
	windowsAmd64 := selfupdate.Platform{OS: "windows", Arch: "amd64"}
	windowsArm64 := selfupdate.Platform{OS: "windows", Arch: "arm64"}

	// G1: archive packaging, the library's default format for each OS.
	t.Run("formats", func(t *testing.T) {
		p, err := spec.Product("gobble")
		if err != nil {
			t.Fatal(err)
		}
		if p.Package != "./cmd/gobble" || !slices.Equal(p.IdentityArgs, []string{"version", "--identity"}) || len(p.Tags) != 0 || len(spec.Products) != 1 {
			t.Fatalf("products %+v", spec.Products)
		}
		want := []selfupdate.Platform{darwinArm64, linuxAmd64, linuxArm64, windowsAmd64, windowsArm64}
		if got := spec.Targets(); !slices.Equal(got, want) {
			t.Fatalf("targets %v, want %v", got, want)
		}
		if len(spec.PrereleaseChannels) != 0 {
			t.Fatalf("prerelease channels %v; gobble update selects stable tags only (0005-MADR)", spec.PrereleaseChannels)
		}
		if spec.Packaging != releasespec.PackagingArchive {
			t.Fatalf("packaging %q, want archive", spec.Packaging)
		}
		for _, sp := range spec.Platforms {
			if sp.Format != "" {
				t.Errorf("%s/%s sets format %q; the library's default is decided", sp.OS, sp.Arch, sp.Format)
			}
		}
		for p, want := range map[selfupdate.Platform]archive.Format{
			darwinArm64: archive.TarGz, linuxAmd64: archive.TarGz, linuxArm64: archive.TarGz,
			windowsAmd64: archive.Zip, windowsArm64: archive.Zip,
		} {
			if got, ok := spec.FormatFor(p); !ok || got != want {
				t.Errorf("format for %s/%s is %q (%v), want %q", p.OS, p.Arch, got, ok, want)
			}
		}
	})

	// G2, G9: the five asset names, with no version.
	t.Run("names", func(t *testing.T) {
		for p, want := range map[selfupdate.Platform]string{
			darwinArm64:  "gobble-darwin-arm64.tar.gz",
			linuxAmd64:   "gobble-linux-amd64.tar.gz",
			linuxArm64:   "gobble-linux-arm64.tar.gz",
			windowsAmd64: "gobble-windows-amd64.zip",
			windowsArm64: "gobble-windows-arm64.zip",
		} {
			if got, err := spec.AssetName("gobble", p); err != nil || got != want {
				t.Errorf("asset for %s/%s is %q (%v), want %q", p.OS, p.Arch, got, err, want)
			}
		}
	})

	// G4: the SBOM is the one extra, from the extras artifact.
	t.Run("extras", func(t *testing.T) {
		if len(spec.Extras) != 1 || spec.Extras[0].Name != "gobble.spdx.json" || spec.Extras[0].Path != "" {
			t.Fatalf("extras %+v, want gobble.spdx.json from the extras artifact", spec.Extras)
		}
	})

	// 0094-MADR S1, S14, S24: the installer block turns on both generated
	// installers, named gobble with the GOBBLE prefix, and runs no hooks.
	t.Run("installer", func(t *testing.T) {
		if spec.Installer == nil {
			t.Fatal("the spec has no installer block; the release would ship no install.sh or install.ps1 (0094-MADR S1)")
		}
		want := []string{releasespec.InstallerScript, releasespec.InstallerPowerShell}
		if got := spec.InstallerScripts(); !slices.Equal(got, want) {
			t.Errorf("installer scripts %v, want %v (0094-MADR S1)", got, want)
		}
		if n := len(spec.Installer.Hooks); n != 0 {
			t.Errorf("installer hooks %+v; gobble runs none (0094-MADR S14)", spec.Installer.Hooks)
		}
		if got := spec.InstallerName("gobble-cli"); got != "gobble" {
			t.Errorf("installer name %q, want gobble (0094-MADR S24)", got)
		}
		if spec.Installer.EnvPrefix != "" {
			t.Errorf("installer env_prefix %q; the prefix comes from the name (0094-MADR S24)", spec.Installer.EnvPrefix)
		}
		if got, err := spec.InstallerEnvPrefix("gobble-cli"); err != nil || got != "GOBBLE" {
			t.Errorf("installer env prefix %q (%v), want GOBBLE (0094-MADR S24)", got, err)
		}
	})

	// 0094-MADR S24: the installers' variables are theirs alone; no gobble
	// code outside tests reads one.
	t.Run("installer-env", func(t *testing.T) {
		names := []string{"GOBBLE_VERSION", "GOBBLE_INSTALL_DIR", "GOBBLE_NO_HOOKS", "GOBBLE_NO_PATH_UPDATE"}
		for _, hit := range goFilesNaming(t, filepath.Join("..", ".."), names) {
			t.Errorf("%s; the installers own that variable (0094-MADR S24)", hit)
		}
	})
}

// goFilesNaming walks root for .go files that are not tests, skipping
// hidden directories and testdata, and returns "<path> holds <name>" for each
// file that holds one of names.
func goFilesNaming(t *testing.T, root string, names []string) []string {
	t.Helper()
	var hits []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if path != root && (strings.HasPrefix(d.Name(), ".") || d.Name() == "testdata") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		b, err := os.ReadFile(path) //nolint:gosec // a source file of this module
		if err != nil {
			return err
		}
		for _, name := range names {
			if bytes.Contains(b, []byte(name)) {
				hits = append(hits, path+" holds "+name)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return hits
}
