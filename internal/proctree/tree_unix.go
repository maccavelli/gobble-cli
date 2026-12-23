//go:build unix

package proctree

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"sync"
	"syscall"
	"time"
)

// Prepare makes cmd start in its own process group, so a signal to the
// group reaches what it starts, such as the children of npx or of a shell.
// Call it before Start.
func Prepare(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}

// Tree is a started command's process group.
type Tree struct {
	proc *os.Process
	cmd  *exec.Cmd     // the command Watch was given; nil after Attach
	exit chan struct{} // closed once the leader has exited, unreaped

	// mu orders every signal to the leader or its group before the reap,
	// so none follows it (0087-MADR R39, R40).
	mu     sync.Mutex
	reaped bool

	// watchErr is a failed watch of the leader's exit, read as its exit.
	// waited and waitErr are the Wait a Unix gobble does not release makes
	// in watchExit (tree_other.go). Each is set before exit is closed.
	watchErr error
	waited   bool
	waitErr  error

	endOnce sync.Once
	report  Report
}

// Attach is the tree of a process started after Prepare.
func Attach(p *os.Process) (*Tree, error) { return &Tree{proc: p}, nil }

// Watch is the tree of a command started after Prepare: its leader's exit
// is watched without reaping it (Linux waitid with WNOWAIT, darwin a
// kqueue NOTE_EXIT), so End can signal the group before cmd.Wait reaps
// (0087-MADR R40, R66). The caller reaps only through End.
func Watch(cmd *exec.Cmd) (*Tree, error) {
	t := &Tree{proc: cmd.Process, cmd: cmd, exit: make(chan struct{})}
	go func() {
		t.watchErr = watchExit(t)
		close(t.exit)
		emit(Event{Op: "exit", Pid: t.proc.Pid}) // once Exit is closed
	}()
	return t, nil
}

// Exit is closed once the leader has exited, before it is reaped.
func (t *Tree) Exit() <-chan struct{} { return t.exit }

// Terminate asks the tree to stop (SIGTERM).
func (t *Tree) Terminate() { t.signal(syscall.SIGTERM, nil) }

// Kill stops the tree at once (SIGKILL).
func (t *Tree) Kill() { t.signal(syscall.SIGKILL, nil) }

// Release frees what Attach holds. A process group holds nothing.
func (*Tree) Release() {}

// End ends the tree, whichever way its leader went, with one ladder
// (0087-MADR R7): SIGTERM, then SIGCONT, to the group (R62); a wait, up to
// grace, while the leader or a member that has not ended remains (R67,
// R93), a group it cannot list counting as live (R82); SIGKILL to the
// group; then the reap, after the last group signal (R40). What is still
// there WaitDelay after the SIGKILL is reported and reaped off the call
// (R84). A second End returns the first's report and signals nothing
// (R39).
func (t *Tree) End(grace time.Duration) Report {
	t.endOnce.Do(func() {
		if t.cmd == nil {
			t.Terminate()
			return
		}
		select {
		case <-t.exit:
			if t.waited { // a Unix gobble does not release keeps the old order (R38)
				t.signal(syscall.SIGTERM, nil)
				t.report = Report{Err: t.reap()}
				return
			}
		default:
		}
		t.report = t.ladder(grace)
	})
	return t.report
}

func (t *Tree) ladder(grace time.Duration) Report {
	var r Report
	pg := t.proc.Pid
	t.signal(syscall.SIGTERM, &r)
	t.signal(syscall.SIGCONT, &r)
	if !t.waitEmpty(pg, grace, "grace", &r, false) {
		t.signal(syscall.SIGKILL, &r)
		if !t.waitEmpty(pg, WaitDelay, "wait", &r, true) {
			r.Survivors = t.survivors(pg)
			go t.reapWhenGone(pg)
			return r
		}
	}
	r.Err = t.reap()
	return r
}

// waitEmpty waits up to d, on the clock set, until the leader has exited
// and the group's listing shows no live member (R67): of any user during
// the grace; of gobble's own after the SIGKILL (R84), where the live
// members of another user are named (R83). A listing that fails counts as
// live (R82). It looks once more when d has passed, so a group that
// emptied by then is not signalled again. It reports whether the group
// emptied.
func (t *Tree) waitEmpty(pg int, d time.Duration, op string, r *Report, afterKill bool) bool {
	empty := func() bool {
		select {
		case <-t.exit:
		default:
			return false
		}
		if t.waited { // a Unix gobble does not release: the leader's exit decides (R38)
			return true
		}
		if afterKill {
			return t.emptyAfterKill(pg, r)
		}
		return t.emptyInGrace(pg, r)
	}
	if empty() {
		return true
	}
	timer := NewTimer(d)
	defer timer.Stop()
	emit(Event{Op: op, Pid: pg})
	for poll := time.Millisecond; ; poll = min(2*poll, 50*time.Millisecond) {
		wait := time.NewTimer(poll)
		select {
		case <-timer.C():
			wait.Stop()
			return empty()
		case <-wait.C:
		}
		if empty() {
			return true
		}
	}
}

// emptyInGrace reports whether the group, its leader exited, lists no live
// member of any user (R67). A listing that fails is live (R82), and so is a
// member that could not be read (R98).
func (t *Tree) emptyInGrace(pg int, r *Report) bool {
	ms, err := sys.list(pg)
	if err != nil {
		listErr(r, err)
		return false
	}
	for _, m := range ms {
		if m.err != nil {
			listErr(r, m.err)
		}
	}
	return len(ms) == 0
}

// emptyAfterKill reports whether the group, its leader exited, lists no
// live member of gobble's user (R84), naming the members of another user a
// group signal may have skipped (R83). A listing that fails leaves the
// leader's exit to decide (R82). A member that could not be read, of no
// known user, is live (R98).
func (t *Tree) emptyAfterKill(pg int, r *Report) bool {
	ms, err := sys.list(pg)
	if err != nil {
		listErr(r, err)
		return true
	}
	empty := true
	for _, m := range ms {
		switch {
		case m.err != nil:
			listErr(r, m.err)
			empty = false
		case sys.own(m.uid):
			empty = false
		default:
			r.Unsignalled = addPid(r.Unsignalled, m.pid)
		}
	}
	return empty
}

// listErr keeps the first reason the group, or a member of it, could not
// be listed (R82, R98).
func listErr(r *Report, err error) {
	if r.ListErr == nil {
		r.ListErr = err
	}
}

// survivors are the leader, if it has not exited, and the live members of
// gobble's own user, after SIGKILL and WaitDelay. A member that could not
// be read is named by the report's ListErr instead (R98).
func (t *Tree) survivors(pg int) []int {
	var out []int
	select {
	case <-t.exit:
	default:
		out = append(out, pg)
	}
	ms, _ := sys.list(pg) //nolint:errcheck // a failed listing names no member; the report has its error
	for _, m := range ms {
		if m.err == nil && sys.own(m.uid) {
			out = addPid(out, m.pid)
		}
	}
	return out
}

// reapWhenGone reaps the leader off the call once it has exited and no
// live member of gobble's user is listed (R84); a member that could not be
// read, of no known user, does not hold it (R98).
func (t *Tree) reapWhenGone(pg int) {
	<-t.exit
	for poll := time.Millisecond; ; poll = min(2*poll, 100*time.Millisecond) {
		ms, err := sys.list(pg)
		if err != nil || !slices.ContainsFunc(ms, func(m member) bool { return m.err == nil && sys.own(m.uid) }) {
			break
		}
		time.Sleep(poll)
	}
	_ = t.reap() //nolint:errcheck // the call has returned; its report named the survivors
}

// reap marks the leader reaped, under the lock every signal takes, then
// waits for it (R39, R40).
func (t *Tree) reap() error {
	<-t.exit
	t.mu.Lock()
	t.reaped = true
	emit(Event{Op: "reap", Pid: t.proc.Pid})
	t.mu.Unlock()
	err := t.waitErr
	if !t.waited {
		err = t.cmd.Wait()
	}
	if t.watchErr != nil {
		err = errors.Join(fmt.Errorf("proctree: watching pid %d: %w", t.proc.Pid, t.watchErr), err)
	}
	return err
}

// signal signals the group, under the lock the reap takes, never after it.
// A group with no process gets the leader's own signal, through its
// process, as Pi falls back to the direct child (pkg-stdio.ts
// killProcessTree). A group signal refused with EPERM falls back to each
// member gobble may signal (R41, R83); r, when given, names the rest.
func (t *Tree) signal(sig syscall.Signal, r *Report) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.reaped {
		return
	}
	name := sigName(sig)
	emit(Event{Op: "group", Pid: t.proc.Pid, Sig: name})
	err := sys.killGroup(t.proc.Pid, sig)
	switch {
	case err == nil:
	case errors.Is(err, syscall.EPERM):
		t.perMember(sig, r)
	default:
		emit(Event{Op: "leader", Pid: t.proc.Pid, Sig: name})
		_ = t.proc.Signal(sig) //nolint:errcheck // a process already gone is the goal
	}
}

// perMember lists the group, the processes that have ended dropped; none
// left is success (R67, R93). Each member of gobble's user is re-read at
// once and signalled only while it is still that process; the others are
// named. A member that could not be read is never signalled by its pid; the
// report's ListErr names it (R98).
func (t *Tree) perMember(sig syscall.Signal, r *Report) {
	if r == nil {
		r = &Report{}
	}
	ms, err := sys.list(t.proc.Pid)
	if err != nil {
		listErr(r, err)
		return
	}
	for _, m := range ms {
		if m.err != nil {
			listErr(r, m.err)
			continue
		}
		if !sys.own(m.uid) {
			r.Unsignalled = addPid(r.Unsignalled, m.pid)
			continue
		}
		signalMember(m, sig)
	}
}

// member is a live process of a group: its pid, its group, its real user
// and its start time, in the kernel's own units. err, when set, is why the
// process could not be read: it counts as live, and its group and user are
// unknown (0087-MADR R98).
type member struct {
	pid, pgid int
	uid       uint32
	start     uint64
	err       error
}

// sysOps are the calls the ladder makes on the system, a seam this
// package's tests replace.
type sysOps struct {
	killGroup func(pgid int, sig syscall.Signal) error
	list      func(pgid int) ([]member, error) // live members, the ended dropped (R93)
	own       func(uid uint32) bool
}

var sys = sysOps{
	killGroup: func(pgid int, sig syscall.Signal) error { return syscall.Kill(-pgid, sig) },
	list:      listGroup,
	own:       func(uid uint32) bool { return int(uid) == os.Getuid() || int(uid) == os.Geteuid() },
}

func sigName(sig syscall.Signal) string {
	switch sig {
	case syscall.SIGTERM:
		return "SIGTERM"
	case syscall.SIGCONT:
		return "SIGCONT"
	case syscall.SIGKILL:
		return "SIGKILL"
	}
	return sig.String()
}
