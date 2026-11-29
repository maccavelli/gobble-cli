package complete

import (
	"os"
	"testing"
	"time"

	"github.com/maccavelli/gobble-cli/internal/fsx"
)

// TestMain sweeps build directories an earlier, killed run left, runs the
// tests, then removes the binary buildGobble built. It carries no build
// tag, so `make completion-shells` cleans up as a plain run does
// (0077-MADR L1, L7, L8).
func TestMain(m *testing.M) {
	sweepOldBuildDirs(os.TempDir(), time.Now(), os.RemoveAll, os.Stderr)
	os.Exit(removeBuildDir(m.Run(), buildDir, os.RemoveAll, fsx.IsTransient, removeWindow, os.Stderr))
}
