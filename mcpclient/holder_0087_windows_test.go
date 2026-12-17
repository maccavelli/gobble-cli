//go:build windows

package mcpclient

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

// holder is the fixture's holder process, which writes its pid to a file:
// a wait on its handle shows its end, where Unix reads a FIFO's.
type holder struct {
	pids string
	h    windows.Handle
}

func newHolder(t *testing.T) *holder {
	t.Helper()
	return &holder{pids: filepath.Join(t.TempDir(), "pid")}
}

func (h *holder) env() []Pair { return []Pair{{Name: fxPids, Value: h.pids}} }

// held waits until the holder has written its pid, and opens it.
func (h *holder) held(t *testing.T) {
	t.Helper()
	for {
		b, err := os.ReadFile(h.pids)
		if pid, perr := strconv.Atoi(string(b)); err == nil && perr == nil {
			hd, err := windows.OpenProcess(windows.SYNCHRONIZE, false, uint32(pid))
			if err != nil {
				t.Fatal(err)
			}
			h.h = hd
			t.Cleanup(func() { _ = windows.CloseHandle(hd) })
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// ended waits for the holder's end, which the job's termination makes.
func (h *holder) ended() bool { return h.awaitEnd() }

// awaitEnd waits for the holder's end.
func (h *holder) awaitEnd() bool {
	ev, err := windows.WaitForSingleObject(h.h, windows.INFINITE)
	return err == nil && ev == windows.WAIT_OBJECT_0
}
