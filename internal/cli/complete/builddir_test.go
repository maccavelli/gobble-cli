package complete

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// buildDirPrefix names the directory buildGobble builds into.
const buildDirPrefix = "gobble-complete-test-"

// buildDirMaxAge is how old a leftover build directory is before a later
// run removes it: the owner's "Sweep old leftovers at the next run
// (Recommended)" (0077-MADR L7).
const buildDirMaxAge = 24 * time.Hour

// removeWindow bounds the retries of a removal another process blocks, as
// fsx's rename and the testing package's own temp removal retry
// (0077-MADR L3b).
const removeWindow = 2 * time.Second

// buildDir is the directory buildGobble made, empty until it runs; TestMain
// removes it once every test has run (0077-MADR L1).
var buildDir string

// removeBuildDir removes dir, when buildGobble made one, and returns code,
// or 1 when code was 0 and the removal failed: a directory left behind
// fails the run (0077-MADR L1 to L3). An error retryable reports, one Windows
// gives while another process holds a file, is retried with growing pauses
// until window has passed (L3b). The failure is written to warn.
func removeBuildDir(code int, dir string, remove func(string) error, retryable func(error) bool, window time.Duration, warn io.Writer) int {
	if dir == "" {
		return code
	}
	deadline := time.Now().Add(window)
	pause := time.Millisecond
	for {
		err := remove(dir)
		if err == nil {
			return code
		}
		if !retryable(err) || time.Now().After(deadline) {
			fmt.Fprintf(warn, "remove the test binary's directory: %v\n", err)
			if code == 0 {
				return 1
			}
			return code
		}
		time.Sleep(pause)
		pause = min(2*pause, 100*time.Millisecond)
	}
}

// sweepOldBuildDirs removes each directory in root that buildGobble's
// os.MkdirTemp pattern names (buildDirPrefix and digits) and that was last
// changed more than buildDirMaxAge before now: a run killed before TestMain
// removed its own (0077-MADR L5, L7). A younger one, perhaps another run's,
// a file, and any other name are kept (L7b, L7c). A removal that fails is
// written to warn and the sweep goes on: the directory is not this run's
// (L7d).
func sweepOldBuildDirs(root string, now time.Time, remove func(string) error, warn io.Writer) {
	entries, err := os.ReadDir(root)
	if err != nil {
		fmt.Fprintf(warn, "sweep old test binaries in %s: %v\n", root, err)
		return
	}
	for _, e := range entries {
		digits, ok := strings.CutPrefix(e.Name(), buildDirPrefix)
		if !ok || digits == "" || strings.Trim(digits, "0123456789") != "" || !e.IsDir() {
			continue
		}
		info, err := e.Info()
		if errors.Is(err, fs.ErrNotExist) {
			continue // removed meanwhile, by another run's sweep
		}
		if err != nil {
			fmt.Fprintf(warn, "sweep old test binaries: %v\n", err)
			continue
		}
		if now.Sub(info.ModTime()) <= buildDirMaxAge {
			continue
		}
		if err := remove(filepath.Join(root, e.Name())); err != nil {
			fmt.Fprintf(warn, "sweep old test binaries: %v\n", err)
		}
	}
}
