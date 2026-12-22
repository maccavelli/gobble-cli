package fsaccess

import (
	"errors"
	"path/filepath"
	"strings"
	"sync"
)

// Reporter passes each path's fault to its sink once per run, however often
// it is met (0092-MADR X6). It is safe for concurrent use.
type Reporter struct {
	mu   sync.Mutex
	seen map[string]struct{}
	sink func(error)
}

// NewReporter returns a Reporter that passes the first fault of each path to
// sink.
func NewReporter(sink func(error)) *Reporter {
	return &Reporter{seen: map[string]struct{}{}, sink: sink}
}

// Report passes err to the sink when its path has not been reported in this
// run, and reports whether it did. The path is an *Error's, compared as
// pathKey gives it; an error that is not one is keyed by its text. A nil err
// is not reported.
func (r *Reporter) Report(err error) bool {
	if err == nil {
		return false
	}
	key := err.Error()
	if e, ok := errors.AsType[*Error](err); ok {
		key = pathKey(e.Path)
	}
	r.mu.Lock()
	_, done := r.seen[key]
	if !done {
		r.seen[key] = struct{}{}
	}
	r.mu.Unlock()
	if done {
		return false
	}
	r.sink(err)
	return true
}

// pathKey is path as the once-per-path check compares it: cleaned, so
// "/a//b" and "/a/./b" are one path, and on Windows, whose file names ignore
// case, case-folded (0092-MADR X6).
func pathKey(path string) string {
	p := filepath.Clean(path)
	if goos == windowsOS {
		p = strings.ToLower(p)
	}
	return p
}
