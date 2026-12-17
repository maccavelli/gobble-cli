//go:build unix

package mcpclient

import (
	"errors"
	"path/filepath"
	"syscall"
	"testing"
)

// holder is the FIFO the fixture's holder holds open for writing: its
// reading end reads end of file once the holder has ended.
type holder struct {
	path   string
	opened chan int
	fd     int
}

func newHolder(t *testing.T) *holder {
	t.Helper()
	h := &holder{path: filepath.Join(t.TempDir(), "held"), opened: make(chan int, 1), fd: -1}
	if err := syscall.Mkfifo(h.path, 0o600); err != nil {
		t.Fatal(err)
	}
	go func() {
		fd, err := syscall.Open(h.path, syscall.O_RDONLY|syscall.O_CLOEXEC, 0)
		for errors.Is(err, syscall.EINTR) { // a signal, such as the runtime's preemption
			fd, err = syscall.Open(h.path, syscall.O_RDONLY|syscall.O_CLOEXEC, 0)
		}
		if err != nil {
			fd = -1
		}
		h.opened <- fd
	}()
	return h
}

func (h *holder) env() []Pair { return []Pair{{Name: fxHeld, Value: h.path}} }

// held waits until the holder has opened the FIFO.
func (h *holder) held(t *testing.T) {
	t.Helper()
	if h.fd = <-h.opened; h.fd < 0 {
		t.Fatal("the FIFO could not be opened")
	}
	t.Cleanup(func() { _ = syscall.Close(h.fd) })
}

// awaitEnd waits until the FIFO reads end of file.
func (h *holder) awaitEnd() bool {
	if err := syscall.SetNonblock(h.fd, false); err != nil {
		return false
	}
	buf := make([]byte, 64)
	for {
		n, err := syscall.Read(h.fd, buf)
		if errors.Is(err, syscall.EINTR) {
			continue
		}
		switch {
		case err != nil:
			return false
		case n == 0:
			return true
		}
	}
}

// ended reports, without waiting, whether the FIFO reads end of file.
func (h *holder) ended() bool {
	if err := syscall.SetNonblock(h.fd, true); err != nil {
		return false
	}
	buf := make([]byte, 64)
	for {
		n, err := syscall.Read(h.fd, buf)
		if errors.Is(err, syscall.EINTR) {
			continue
		}
		switch {
		case err != nil:
			return false
		case n == 0:
			return true
		}
	}
}
