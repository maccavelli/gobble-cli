package jsonl

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/maccavelli/gobble-cli/session"
)

// closedBound fails a leg whose append or close does not return; no result
// is decided by it.
const closedBound = 5 * time.Second

// A closed log is never reopened, created or written: an append after its
// close is refused before any write (0089-MADR BR60, E9); a close with a
// deadline waits for a stuck write only until it, and the write's log
// closes once the write returns (BR62).
func TestFileLogClosed_0089(t *testing.T) {
	t.Run("written", fileClosedWritten)
	t.Run("unwritten", fileClosedUnwritten)
	t.Run("held_past_deadline", fileClosedHeldPastDeadline)
	t.Run("free_closes_at_once", fileClosedFreeAtOnce)
}

// written: an append after Close is refused; the file's bytes are
// unchanged and its lock free.
func fileClosedWritten(t *testing.T) {
	dir := t.TempDir()
	s := New(dir, Options{Flat: true})
	l := create(t, s, "s1", "/w")
	path := l.(*fileLog).path
	if err := l.Close(); err != nil {
		t.Fatalf("[BR60] close: %v", err)
	}
	before := readBytes(t, path)
	if err := l.Append(t.Context(), model("bbbb0002", "bbbb0001")); err == nil {
		t.Error("[BR60] an append after Close was taken; want refused")
	}
	if after := readBytes(t, path); !bytes.Equal(before, after) {
		t.Errorf("[BR60] the file changed after Close:\nbefore %q\nafter  %q", before, after)
	}
	l2, err := New(dir, Options{Flat: true}).Open(t.Context(), "s1")
	if err != nil {
		t.Fatalf("[BR60] the lock is held after Close: %v", err)
	}
	if err := l2.Close(); err != nil {
		t.Fatal(err)
	}
}

// unwritten: a log never written refuses a user message after Close, and
// makes no file and no lock.
func fileClosedUnwritten(t *testing.T) {
	dir := t.TempDir()
	s := New(dir, Options{Flat: true})
	l, err := s.Create(t.Context(), header("s1", "/w"))
	if err != nil {
		t.Fatal(err)
	}
	if err := l.Close(); err != nil {
		t.Fatalf("[BR60] close: %v", err)
	}
	if err := l.Append(t.Context(), userEntry("bbbb0001", "", "first prompt")); err == nil {
		t.Error("[BR60] a first message after Close was taken; want refused")
	}
	if got := files(t, dir); len(got) != 0 {
		t.Errorf("[BR60] Close then an append made %v; want no file and no lock", got)
	}
}

// heldWrite holds the log's next write at its beforeWrite hook: entered
// closes when the write is held, under the log's mutex, and the write goes
// on when release closes.
type heldWrite struct {
	entered, release chan struct{}
	once             atomic.Bool
}

func holdNextWrite(l *fileLog) *heldWrite {
	h := &heldWrite{entered: make(chan struct{}), release: make(chan struct{})}
	l.beforeWrite = func() {
		if h.once.CompareAndSwap(false, true) {
			close(h.entered)
			<-h.release
		}
	}
	return h
}

// held_past_deadline: a written log whose append's write is held; CloseBy
// gives up at its deadline while the write is held, a later append is
// refused at once, the lock stays held until the write returns, and late
// then runs once with the close's error.
func fileClosedHeldPastDeadline(t *testing.T) {
	dir := t.TempDir()
	s := New(dir, Options{Flat: true})
	l := create(t, s, "s1", "/w")
	fl := l.(*fileLog)
	h := holdNextWrite(fl)
	released := false
	release := func() {
		if !released {
			released = true
			close(h.release)
		}
	}
	t.Cleanup(release)

	appended := make(chan error, 1)
	go func() { appended <- l.Append(t.Context(), model("bbbb0002", "bbbb0001")) }()
	<-h.entered // the write holds the log's mutex

	lates := make(chan error, 2)
	closed := make(chan error, 1)
	go func() {
		closed <- fl.CloseBy(time.Now().Add(50*time.Millisecond), func(err error) { lates <- err })
	}()
	select {
	case err := <-closed:
		if !errors.Is(err, ErrCloseDeferred) {
			t.Fatalf("[BR62] CloseBy past its deadline gave %v; want ErrCloseDeferred", err)
		}
	case <-time.After(closedBound):
		t.Fatal("[BR62] CloseBy did not return while the write was held")
	}
	select {
	case <-h.release:
		t.Fatal("[BR62] the write was let go before CloseBy returned")
	default: // still held: CloseBy returned at its deadline, not at the write's end
	}

	later := make(chan error, 1)
	go func() { later <- l.Append(t.Context(), model("bbbb0003", "bbbb0002")) }()
	select {
	case err := <-later:
		if !errors.Is(err, errLogClosed) {
			t.Errorf("[BR62,BR60] an append after CloseBy gave %v; want refused as closed", err)
		}
	case <-time.After(closedBound):
		release()
		t.Fatal("[BR62,BR60] an append after CloseBy waited behind the held write; want refused at once")
	}
	if l2, err := New(dir, Options{Flat: true}).Open(t.Context(), "s1"); err == nil {
		_ = l2.Close()
		t.Error("[BR62] Store.Open took the id while the write was held; want refused")
	} else if _, ok := errors.AsType[*session.ErrLocked](err); !ok {
		t.Errorf("[BR62] Store.Open while the write is held: %v; want ErrLocked", err)
	}

	release()
	if err := <-appended; err != nil {
		t.Errorf("[BR62] the held append returned %v; want nil (it was past both checks)", err)
	}
	select {
	case err := <-lates:
		if err != nil {
			t.Errorf("[BR62] late got %v; want nil", err)
		}
	case <-time.After(closedBound):
		t.Fatal("[BR62] late never ran after the write was let go")
	}
	l2, err := New(dir, Options{Flat: true}).Open(t.Context(), "s1")
	if err != nil {
		t.Fatalf("[BR62] Store.Open after late: %v; want the lock free", err)
	}
	if err := l2.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-lates:
		t.Errorf("[BR62] late ran twice (second %v)", err)
	default:
	}
	b := readBytes(t, fl.path)
	if !bytes.Contains(b, []byte(`"bbbb0002"`)) || bytes.Contains(b, []byte(`"bbbb0003"`)) {
		t.Errorf("[BR62] the file holds %q; want the held line and no line after it", b)
	}
}

// free_closes_at_once: no write held and the deadline already past:
// CloseBy closes at once and returns nil, the lock is free at its return,
// and late is never called.
func fileClosedFreeAtOnce(t *testing.T) {
	dir := t.TempDir()
	s := New(dir, Options{Flat: true})
	l := create(t, s, "s1", "/w")
	fl := l.(*fileLog)
	var lates atomic.Int32
	if err := fl.CloseBy(time.Now().Add(-time.Second), func(error) { lates.Add(1) }); err != nil {
		t.Fatalf("[BR62] CloseBy of a free log: %v; want nil", err)
	}
	l2, err := New(dir, Options{Flat: true}).Open(t.Context(), "s1")
	if err != nil {
		t.Fatalf("[BR62] Store.Open at CloseBy's return: %v; want the lock free", err)
	}
	if err := l2.Close(); err != nil {
		t.Fatal(err)
	}
	if n := lates.Load(); n != 0 {
		t.Errorf("[BR62] late ran %d times for a close in time; want never", n)
	}
	if _, err := os.Stat(filepath.Join(dir, filepath.Base(fl.path))); err != nil {
		t.Errorf("[BR62] the file is gone after CloseBy: %v", err)
	}
}
