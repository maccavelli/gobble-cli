package jsonltest_test

import (
	"encoding/json/jsontext"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/maccavelli/gobble-cli/session"
	"github.com/maccavelli/gobble-cli/session/jsonl"
	"github.com/maccavelli/gobble-cli/session/jsonl/jsonltest"
)

func entry(id, parent string) session.Entry {
	e := session.Entry{Type: session.TypeMessage, ID: id, Timestamp: "2024-12-03T14:00:01.000Z",
		Message: &session.Message{Role: session.RoleUser, Content: jsontext.Value(`"x"`), Timestamp: 1733234401000}}
	if parent != "" {
		e.ParentID = &parent
	}
	return e
}

// writtenLog is a log of a store in a new directory, its file made by a
// first message, so each later append is a write.
func writtenLog(t *testing.T, id session.ID) (session.Log, string) {
	t.Helper()
	dir := t.TempDir()
	l, err := jsonl.New(dir, jsonl.Options{Flat: true}).Create(t.Context(),
		session.Header{Type: session.TypeHeader, Version: session.Version, ID: id, Timestamp: "2024-12-03T14:00:00.000Z", Cwd: "/w"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = l.Close() })
	if err := l.Append(t.Context(), entry("e0", "")); err != nil {
		t.Fatal(err)
	}
	return l, dir
}

// The hook sees a written log's write with its file's path; nested sets
// restore in order, and after the last restore no hook runs (0089-MADR
// BR63).
func TestSetBeforeWriteRestores(t *testing.T) {
	l, dir := writtenLog(t, "s1")
	var seen []string
	restoreOuter := jsonltest.SetBeforeWrite(func(p string) { seen = append(seen, "outer:"+p) })
	if err := l.Append(t.Context(), entry("e1", "e0")); err != nil {
		t.Fatal(err)
	}
	restoreInner := jsonltest.SetBeforeWrite(func(p string) { seen = append(seen, "inner:"+p) })
	if err := l.Append(t.Context(), entry("e2", "e1")); err != nil {
		t.Fatal(err)
	}
	restoreInner()
	if err := l.Append(t.Context(), entry("e3", "e2")); err != nil {
		t.Fatal(err)
	}
	restoreOuter()
	if err := l.Append(t.Context(), entry("e4", "e3")); err != nil {
		t.Fatal(err)
	}
	if len(seen) != 3 {
		t.Fatalf("FAIL [BR63] the hook ran %d times, %q; want outer, inner, outer", len(seen), seen)
	}
	for i, want := range []string{"outer:", "inner:", "outer:"} {
		p, ok := strings.CutPrefix(seen[i], want)
		if !ok || filepath.Dir(p) != dir || !strings.HasSuffix(p, "_s1.jsonl") {
			t.Errorf("FAIL [BR63] write %d's hook got %q; want %s and the file of s1 in %s", i+1, seen[i], want, dir)
		}
	}
}

// Setting, writing and restoring from several goroutines is race-free; the
// race detector is this test's judge, so it is run with -race.
func TestSetBeforeWriteConcurrent(t *testing.T) {
	// The goroutines' restores interleave; this outer one, last, puts back
	// what was set before the test.
	defer jsonltest.SetBeforeWrite(nil)()
	var wg sync.WaitGroup
	for g := range 4 {
		l, _ := writtenLog(t, session.ID("s"+string(rune('1'+g))))
		wg.Go(func() {
			prev := "e0"
			for i := range 25 {
				restore := jsonltest.SetBeforeWrite(func(string) {})
				id := prev + "x"
				if err := l.Append(t.Context(), entry(id, prev)); err != nil {
					t.Errorf("FAIL [BR63] append %d: %v", i, err)
				}
				prev = id
				restore()
			}
		})
	}
	wg.Wait()
}
