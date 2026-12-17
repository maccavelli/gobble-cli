//go:build unix && !linux && !darwin

package proctree

import (
	"errors"
	"syscall"
)

// watchExit waits for the leader through Wait on a Unix that gobble does
// not release (0087-MADR R38): such a build keeps the old order, the
// reap before the group signal.
func watchExit(t *Tree) error {
	t.waitErr = t.cmd.Wait()
	t.waited = true
	return nil
}

// listGroup cannot list a group here; the ladder fails safe (0087-MADR
// R82).
func listGroup(int) ([]member, error) { return nil, errors.ErrUnsupported }

func signalMember(member, syscall.Signal) {}
