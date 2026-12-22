package fsaccess

import (
	"errors"
	"io/fs"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
)

// X6: a fault met many times in a run, from many goroutines, through
// different errors and under different spellings of one path (a doubled
// separator, a "." element), is reported once per path; another path is
// reported on its own. Repeated under -race -count=50 with GOMAXPROCS=2
// (0092-PLAN P1).
func TestExplainReportsOncePerPath(t *testing.T) {
	dir := t.TempDir()
	paths := []string{filepath.Join(dir, "history"), filepath.Join(dir, "catalog")}
	sep := string(filepath.Separator)
	spell := func(p string, i int) string {
		switch i % 3 {
		case 1:
			return filepath.Dir(p) + sep + sep + filepath.Base(p)
		case 2:
			return filepath.Dir(p) + sep + "." + sep + filepath.Base(p)
		default:
			return p
		}
	}
	var (
		mu    sync.Mutex
		got   = map[string]int{}
		calls atomic.Int64
	)
	r := NewReporter(func(err error) {
		calls.Add(1)
		e, ok := errors.AsType[*Error](err)
		if !ok {
			t.Errorf("FAIL once: the sink got %T, want *Error", err)
			return
		}
		mu.Lock()
		got[filepath.Base(e.Path)]++
		mu.Unlock()
	})
	const workers, each = 8, 200
	var reported atomic.Int64
	var wg sync.WaitGroup
	start := make(chan struct{})
	for w := range workers {
		wg.Go(func() {
			<-start
			for i := range each {
				p := spell(paths[(w+i)%len(paths)], w+i/2)
				cause := fs.ErrNotExist
				if i%2 == 1 {
					cause = fs.ErrClosed
				}
				if r.Report(Explain(p, Write, &fs.PathError{Op: "write", Path: p, Err: cause})) {
					reported.Add(1)
				}
			}
		})
	}
	close(start)
	wg.Wait()
	if n := calls.Load(); n != int64(len(paths)) {
		t.Errorf("FAIL once: the sink was called %d times, want %d (one per path)", n, len(paths))
	}
	if n := reported.Load(); n != int64(len(paths)) {
		t.Errorf("FAIL once: Report returned true %d times, want %d", n, len(paths))
	}
	for _, p := range paths {
		if got[filepath.Base(p)] != 1 {
			t.Errorf("FAIL once: %s reported %d times, want 1", filepath.Base(p), got[filepath.Base(p)])
		}
	}
	if r.Report(nil) {
		t.Errorf("FAIL once: a nil error was reported")
	}
	var plain int
	pr := NewReporter(func(error) { plain++ })
	pr.Report(errors.New("not a path error"))
	pr.Report(errors.New("not a path error"))
	if plain != 1 {
		t.Errorf("FAIL once: an error that is not an *Error was reported %d times by its text, want 1", plain)
	}

	// Windows file names ignore case, so two spellings that differ only in
	// case are one path there and two on Unix (the system seam).
	t.Run("case-fold", func(t *testing.T) {
		for _, c := range []struct {
			sys  string
			want int
		}{{"windows", 1}, {"linux", 2}} {
			withSeams(t, facts{}, c.sys, "alice")
			n := 0
			cr := NewReporter(func(error) { n++ })
			for _, p := range []string{filepath.Join(dir, "Gobble", "History"), filepath.Join(dir, "gobble", "history")} {
				cr.Report(Explain(p, Write, &fs.PathError{Op: "write", Path: p, Err: fs.ErrNotExist}))
			}
			if n != c.want {
				t.Errorf("FAIL case-fold: on %s two spellings differing in case were reported %d times, want %d",
					c.sys, n, c.want)
			}
		}
	})
}
