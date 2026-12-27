package fsx

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/maccavelli/gobble-cli/internal/testwait"
)

var (
	// errHeld stands for a sharing violation: the only error the loop test's
	// predicate retries.
	errHeld = errors.New("held")
	// errOther is an open error the loop does not retry.
	errOther = errors.New("other")
)

// setReadSeams replaces ReadRegularFile's open, its predicate (errHeld
// only) and its window for one test, and puts them back after it.
func setReadSeams(t *testing.T, open openFunc, window time.Duration) {
	t.Helper()
	oldOpen, oldRetriable, oldWindow := openFile, retriable, readWindow
	openFile = open
	retriable = func(err error) bool { return errors.Is(err, errHeld) }
	readWindow = window
	t.Cleanup(func() { openFile, retriable, readWindow = oldOpen, oldRetriable, oldWindow })
}

// ReadRegularFile retries an open the predicate calls retriable until the
// window passes, returns the last error then, and returns any other error
// at once, a not-exist among them (0067-MADR R1, R2, R4, R5, R6).
func TestReadRegularFileRetryLoop(t *testing.T) {
	p := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(p, []byte("hello"), 0o600); err != nil {
		t.Fatal(err)
	}
	// Each step is one call's result: an error, or nil for the real open.
	// The last step repeats. A held step's error carries its call's number,
	// so the test can tell the last error from the first.
	//
	// Each case runs in a synctest bubble (0095-MADR R4, T1), so the retry
	// pauses are virtual and the wait is exact: the pauses are 1, 2, 4, 8, 16
	// and 32 ms, and the loop gives up at the first attempt past the window,
	// which for 50 ms is the seventh, at 63 ms. A loop that skipped its
	// pauses, or gave up early, would miss the exact wait (R4's lower bound
	// no longer lets load supply the elapsed time).
	cases := []struct {
		name      string
		steps     []error
		window    time.Duration
		wantCalls int
		wantWait  time.Duration // virtual time from the call to its return
		want      error
	}{
		{"released inside the window", []error{errHeld, errHeld, nil}, 5 * time.Second, 3, 3 * time.Millisecond, nil},
		{"held past the window", []error{errHeld}, 50 * time.Millisecond, 7, 63 * time.Millisecond, errHeld},
		{"held then gone", []error{errHeld, fs.ErrNotExist}, 5 * time.Second, 2, time.Millisecond, fs.ErrNotExist},
		{"held then another error", []error{errHeld, errOther}, 5 * time.Second, 2, time.Millisecond, errOther},
		{"another error first", []error{errOther}, 5 * time.Second, 1, 0, errOther},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			g := testwait.New(t)
			calls := 0
			// ended is set when the bubble's test ends, and lets go a
			// ReadRegularFile the hang guard gave up on (a window that
			// bounded nothing): its next open then fails with an error the
			// loop does not retry, so it cannot keep the bubble alive.
			var ended atomic.Bool
			setReadSeams(t, func(name string, flag int, perm fs.FileMode) (*os.File, error) {
				if ended.Load() {
					return nil, &fs.PathError{Op: "open", Path: name, Err: errOther}
				}
				calls++
				step := c.steps[min(calls, len(c.steps))-1]
				switch {
				case step == nil:
					return os.OpenFile(name, flag, perm) //nolint:gosec // G304: the test's temp file
				case errors.Is(step, errHeld):
					return nil, &fs.PathError{Op: "open", Path: name, Err: fmt.Errorf("%w %d", errHeld, calls)}
				}
				return nil, &fs.PathError{Op: "open", Path: name, Err: step}
			}, c.window)
			synctest.Test(t, func(t *testing.T) {
				go func() { <-t.Context().Done(); ended.Store(true) }()
				var data []byte
				done := make(chan error, 1)
				start := time.Now()
				go func() {
					var err error
					data, err = ReadRegularFile(p, ConfigLimit)
					done <- err
				}()
				err := g.For(t, "ReadRegularFile to return", done)
				elapsed := time.Since(start)
				switch {
				case c.want == nil && (err != nil || string(data) != "hello"):
					t.Errorf("ReadRegularFile = %q, %v; want the content", data, err)
				case c.want != nil && !errors.Is(err, c.want):
					t.Errorf("ReadRegularFile error = %v; want %v", err, c.want)
				}
				if calls != c.wantCalls {
					t.Errorf("open called %d times; want %d", calls, c.wantCalls)
				}
				if elapsed != c.wantWait {
					t.Errorf("ReadRegularFile took %v of virtual time; want exactly %v", elapsed, c.wantWait)
				}
				if c.window < time.Second {
					if want := fmt.Sprintf("%v %d", errHeld, calls); err == nil || !errors.Is(err, errHeld) || !strings.HasSuffix(err.Error(), want) {
						t.Errorf("error after the window = %v; want the last one, %q", err, want)
					}
				}
			})
		})
	}
}
