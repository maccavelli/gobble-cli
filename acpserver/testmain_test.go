package acpserver

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/maccavelli/gobble-cli/internal/fsx"
	"github.com/maccavelli/gobble-cli/mcpclient/mcptest"
)

// TestMain lets this test binary serve as the stdio MCP fixture, then sets
// the walk ceiling at its temp roots, GOTMPDIR's, where t.TempDir puts a
// directory when it is set, and os.TempDir()'s, so no host file above them
// changes a session's system prompt or skills (0053-MADR D2, A1). Before
// the run it sweeps build directories an earlier, killed run left, and
// after it removes this run's (0077-MADR L1, L7).
func TestMain(m *testing.M) {
	mcptest.ServeStdioIfAsked()
	sweepOldBuildDirs(os.TempDir(), time.Now(), os.RemoveAll, os.Stderr)
	if err := fsx.SetWalkCeiling(os.Getenv("GOTMPDIR"), os.TempDir()); err != nil {
		fmt.Fprintf(os.Stderr, "walk ceiling: %v\n", err)
		os.Exit(2)
	}
	if err := installTestModelData(); err != nil { // 0072-MADR M48
		fmt.Fprintf(os.Stderr, "model data: %v\n", err)
		os.Exit(2)
	}
	wait := closeWait
	code := removeBuildDir(m.Run(), buildDir, os.RemoveAll, fsx.IsTransient, removeWindow, os.Stderr)
	// A test that changes closeWait restores it, its restore registered before the
	// change (0076-MADR R403).
	if closeWait != wait {
		fmt.Fprintf(os.Stderr, "FAIL [R403] closeWait left at %v, want %v: a test changed it and did not restore it\n", closeWait, wait)
		code = max(code, 1)
	}
	os.Exit(code)
}

// The walks stop at the test binary's temp roots: TestMain set the ceiling
// (0053-MADR D2, A1).
func TestWalksBounded(t *testing.T) {
	var want []string
	for _, d := range []string{os.Getenv("GOTMPDIR"), os.TempDir()} {
		if d == "" {
			continue
		}
		abs, err := filepath.Abs(d)
		if err != nil {
			t.Fatal(err)
		}
		want = append(want, abs)
	}
	if got := fsx.WalkCeiling(); !slices.Equal(got, want) {
		t.Fatalf("walk ceiling %q, want %q: TestMain must call fsx.SetWalkCeiling (0053-MADR D2)", got, want)
	}
}
