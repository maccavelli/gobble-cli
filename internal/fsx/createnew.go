package fsx

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

// ErrTempLeft marks a CreateNew that created its file but could not remove
// its temporary file: the create succeeded, and the error names the file
// left behind (0079-PLAN build pass 2, review item 3).
var ErrTempLeft = errors.New("temporary file left")

// beforeLink runs after CreateNew's temporary file is written and synced,
// before it is linked into place; tests replace it to make a file appear in
// that window (0079-MADR J8).
var beforeLink = func() {}

// removeTemp removes CreateNew's temporary file, and removeTransient says
// whether its error is one a retry can outlast; tests replace both.
var (
	removeTemp      = os.Remove
	removeTransient = transient
)

// SetBeforeLink makes f run in CreateNew's window between the write and
// the link, and returns a function that restores the previous one. For
// tests.
func SetBeforeLink(f func()) (restore func()) {
	old := beforeLink
	beforeLink = f
	return func() { beforeLink = old }
}

// SetRemoveTemp makes remove CreateNew's removal of its temporary file, and
// isTransient its test of which errors to retry, and returns a function
// that restores the previous ones. For tests.
func SetRemoveTemp(remove func(string) error, isTransient func(error) bool) (restore func()) {
	oldRemove, oldTransient := removeTemp, removeTransient
	removeTemp, removeTransient = remove, isTransient
	return func() { removeTemp, removeTransient = oldRemove, oldTransient }
}

// CreateNew creates abs holding data, with mode, only when nothing is
// there: data is written to a temporary file beside abs and synced, then
// hard-linked to abs, so a reader never sees part of it, and a file,
// directory or symlink (a dangling one too) already at abs, or put there
// meanwhile, is left as it is and the error is fs.ErrExist. A file system
// with no hard links fails the link (0079-MADR J8, J8a). Something already
// at abs returns at once, before any write; abs's directory is created
// (0o750) when missing.
//
// The temporary file is removed on every path the process survives, a
// transient error retried as rename retries one. When abs was created but
// the temporary file could not be removed, the create has succeeded and
// the error wraps ErrTempLeft, naming the file left; on a failed create a
// failed removal is joined to the create's error.
func CreateNew(abs string, data []byte, mode fs.FileMode) error {
	if _, err := os.Lstat(abs); err == nil {
		return fmt.Errorf("%s: %w", abs, fs.ErrExist)
	}
	if err := os.MkdirAll(filepath.Dir(abs), 0o750); err != nil {
		return err
	}
	tmp, err := tempName(abs)
	if err != nil {
		return err
	}
	if err := writeTemp(tmp, data, mode); err != nil {
		return errors.Join(err, removeRetrying(tmp))
	}
	beforeLink()
	if err := os.Link(tmp, abs); err != nil {
		if errors.Is(err, fs.ErrExist) {
			err = fmt.Errorf("%s: %w", abs, fs.ErrExist)
		}
		return errors.Join(err, removeRetrying(tmp))
	}
	if err := removeRetrying(tmp); err != nil {
		return fmt.Errorf("%w: %s: %w", ErrTempLeft, tmp, err)
	}
	return nil
}

// writeTemp writes data to tmp, a new file, synced, with mode exactly.
func writeTemp(tmp string, data []byte, mode fs.FileMode) error {
	f, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode) //nolint:gosec // G304: the caller's own path, beside abs
	if err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		return errors.Join(err, f.Close())
	}
	if err := f.Sync(); err != nil {
		return errors.Join(err, f.Close())
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Chmod(tmp, mode) // the umask may have narrowed it
}

// removeRetrying removes tmp, retrying a transient error with growing
// pauses until renameWindow has passed, as rename does; a file already gone
// is removed.
func removeRetrying(tmp string) error {
	deadline := time.Now().Add(renameWindow)
	pause := time.Millisecond
	for {
		err := removeTemp(tmp)
		if err == nil || errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		if !removeTransient(err) || time.Now().After(deadline) {
			return err
		}
		time.Sleep(pause)
		pause = min(2*pause, 100*time.Millisecond)
	}
}
