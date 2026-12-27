// Package fixture is scripts/test_wallclock_plant.py's fixture (0095-PLAN
// P0 step 4): TestWindow gives a goroutine 10 ms of real time, so CPU load
// fails it; TestFixed is the same work waited for with no window.
package fixture

import (
	"fmt"
	"os"
	"strconv"
	"testing"
	"time"
)

// unitsEnv is how many units of work the goroutine does; the self-test
// sets it from TestCalibrate to about 8 ms of this host's unloaded time
// (WORK_NS in scripts/test_wallclock_plant.py).
const unitsEnv = "WALLCLOCK_FIXTURE_UNITS"

var sink uint64

func work(units int) {
	h := uint64(14695981039346656037)
	for i := range units {
		h ^= uint64(i)
		h *= 1099511628211
	}
	sink += h
}

// warm spins for d before the windowed work, so that the test process has
// spent CPU as the busy processes have: a scheduler that favours a process
// that has just woken (macOS does) then shares the CPU with them, and LP2's
// load reaches the window.
func warm(d time.Duration) {
	for end := time.Now().Add(d); time.Now().Before(end); {
		work(10_000)
	}
}

func units(t *testing.T) int {
	n, err := strconv.Atoi(os.Getenv(unitsEnv))
	if err != nil || n <= 0 {
		t.Fatalf("%s=%q: want a positive count", unitsEnv, os.Getenv(unitsEnv))
	}
	return n
}

// TestCalibrate prints the fewest nanoseconds per million units over a few
// runs, for the self-test to size the work.
func TestCalibrate(t *testing.T) {
	best := time.Duration(1 << 62)
	for range 7 {
		start := time.Now()
		work(1_000_000)
		if d := time.Since(start); d < best {
			best = d
		}
	}
	fmt.Printf("ns_per_million=%d\n", best.Nanoseconds())
}

func TestWindow(t *testing.T) {
	n := units(t)
	warm(300 * time.Millisecond)
	done := make(chan struct{})
	go func() {
		work(n)
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(10 * time.Millisecond):
		t.Fatal("the work did not end within the 10 ms window")
	}
}

func TestFixed(t *testing.T) {
	n := units(t)
	warm(300 * time.Millisecond)
	done := make(chan struct{})
	go func() {
		work(n)
		close(done)
	}()
	<-done
}
