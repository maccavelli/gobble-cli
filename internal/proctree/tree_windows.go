//go:build windows

package proctree

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"sync"
	"sync/atomic"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Prepare needs nothing on Windows: the tree is a Job object, joined after
// Start.
func Prepare(*exec.Cmd) {}

// Tree is the Job object a command runs in. It kills on close, so the tree
// also dies with gobble.
type Tree struct {
	job      windows.Handle
	leader   windows.Handle // the leader, opened by Attach with SYNCHRONIZE: End waits on it (0087-MADR R100)
	pid      int
	once     sync.Once
	released atomic.Bool // the job's handle is closed: End waits on the leader alone (R100)

	cmd     *exec.Cmd     // the command Watch was given; nil after Attach
	exit    chan struct{} // closed once the leader has exited
	endOnce sync.Once
	report  Report
}

// killOnClose is the limit every tree's job carries: the job, and every
// process in it, ends when its last handle closes.
const killOnClose = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE

// Attach puts a started process in a new kill-on-close Job object. A child
// the process starts before this runs escapes the job (0002-PLAN Phase 8,
// owner's decision 2). The tree keeps a handle on the process, which End
// waits on and closes; the caller still reaps the process (0087-MADR R100).
func Attach(p *os.Process) (*Tree, error) {
	job, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return nil, fmt.Errorf("proctree: create a job object: %w", err)
	}
	info := &windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION{
		BasicLimitInformation: windows.JOBOBJECT_BASIC_LIMIT_INFORMATION{LimitFlags: killOnClose},
	}
	if err := jsys.setLimits(job, info); err != nil {
		_ = windows.CloseHandle(job) //nolint:errcheck // the attach fails with err
		return nil, fmt.Errorf("proctree: set the job object's limits: %w", err)
	}
	access := uint32(windows.PROCESS_SET_QUOTA | windows.PROCESS_TERMINATE | windows.SYNCHRONIZE)
	h, err := windows.OpenProcess(access, false, uint32(p.Pid)) //nolint:gosec // G115: a pid fits in uint32
	if err != nil {
		_ = windows.CloseHandle(job) //nolint:errcheck // as above
		return nil, fmt.Errorf("proctree: open the process: %w", err)
	}
	if err := windows.AssignProcessToJobObject(job, h); err != nil {
		_ = windows.CloseHandle(h)   //nolint:errcheck // as above
		_ = windows.CloseHandle(job) //nolint:errcheck // as above
		return nil, fmt.Errorf("proctree: assign the process to its job object: %w", err)
	}
	return &Tree{job: job, leader: h, pid: p.Pid}, nil
}

// setLimits sets a job's extended limits. Its callers call it through
// jsys, a function value, so info escapes to the heap:
// SetInformationJobObject is a Go wrapper taking a uintptr, and a stack
// copy moved before the call reached the system would leave the address
// stale.
func setLimits(job windows.Handle, info *windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION) error {
	_, err := windows.SetInformationJobObject(job, windows.JobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(info)), uint32(unsafe.Sizeof(*info))) //nolint:gosec // G103: the Win32 call takes the struct's address
	return err
}

// Terminate ends the whole tree: Windows has no graceful signal for one.
func (t *Tree) Terminate() {
	_ = jsys.terminate(t.job) //nolint:errcheck // a job already empty is the goal
}

// Kill ends the whole tree.
func (t *Tree) Kill() { t.Terminate() }

// Watch is the tree of a started command: Attach's job, and a wait on the
// leader's process handle that does not reap it, so End reaps through
// cmd.Wait after the job is terminated.
func Watch(cmd *exec.Cmd) (*Tree, error) {
	t, err := Attach(cmd.Process)
	if err != nil {
		return nil, err
	}
	t.cmd, t.exit = cmd, make(chan struct{})
	go func() {
		_, _ = windows.WaitForSingleObject(t.leader, windows.INFINITE) //nolint:errcheck // a failed wait is read as the exit
		_ = windows.CloseHandle(t.leader)                              //nolint:errcheck // a Watch tree's End waits on Exit, not on this handle
		close(t.exit)
		emit(Event{Op: "exit", Pid: t.pid}) // once Exit is closed
	}()
	return t, nil
}

// Exit is closed once the leader has exited, before it is reaped.
func (t *Tree) Exit() <-chan struct{} { return t.exit }

// End ends the tree (0087-MADR R4, R97): the job is frozen, so no process
// starts in it; its members are listed and a handle is opened on each that
// is still the job's; the job is terminated; then End waits, on the clock
// set, up to WaitDelay, for every member and the leader to have exited.
// What remains is named in Survivors and waited for off the call, where a
// Watch tree's leader is then reaped (R92). A freeze or a listing that
// fails is reported in ListErr, and End then waits the whole WaitDelay; a
// member that cannot be opened is named in NoHandle (R99). An Attach tree's
// leader is never reaped. After Release, End waits on the leader alone
// (R100). A second End returns the first's report.
func (t *Tree) End(time.Duration) Report {
	t.endOnce.Do(func() {
		if t.released.Load() {
			t.report = t.endLeader()
			return
		}
		t.report = t.endJob()
	})
	return t.report
}

// endJob freezes, lists, terminates and waits on the job's members (R97,
// R99, R100).
func (t *Tree) endJob() Report {
	var r Report
	hs, failSafe := t.snapshot(&r)
	if jsys.snapped != nil {
		jsys.snapped()
	}
	emit(Event{Op: "job", Pid: t.pid})
	t.Terminate()
	members := waitAll(handles(hs))
	leader := t.leaderGone()
	timer := NewTimer(WaitDelay)
	defer timer.Stop()
	emit(Event{Op: "wait", Pid: t.pid})
	for m, l, due := members, leader, false; !due && (failSafe || m != nil || l != nil); {
		select {
		case <-m:
			m = nil
		case <-l:
			l = nil
		case <-timer.C():
			due = true
		}
	}
	ended := t.leaderLeft(leader, hs)
	if !ended {
		r.Survivors = addPid(r.Survivors, t.pid)
	}
	for _, x := range hs {
		if !jsys.signalled(x.h) {
			ended = false
			r.Survivors = addPid(r.Survivors, x.pid)
		}
	}
	if ended {
		<-members // every handle is signalled: its wait is returning
		<-leader
		t.finish(hs, &r)
		return r
	}
	go func() {
		<-members
		<-leader
		t.finish(hs, nil)
	}()
	return r
}

// held is a member of the job and the handle End waits on.
type held struct {
	pid int
	h   windows.Handle
}

func handles(hs []held) []windows.Handle {
	out := make([]windows.Handle, len(hs))
	for i, x := range hs {
		out[i] = x.h
	}
	return out
}

// snapshot freezes the job, so a start in it fails with
// ERROR_NOT_ENOUGH_QUOTA, lists its members, and opens each that is still
// the job's (R97). A failed freeze or listing is reported and makes the
// wait fail safe; a member that cannot be opened is named (R99).
func (t *Tree) snapshot(r *Report) (hs []held, failSafe bool) {
	frozen := &windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION{
		BasicLimitInformation: windows.JOBOBJECT_BASIC_LIMIT_INFORMATION{
			LimitFlags:         killOnClose | windows.JOB_OBJECT_LIMIT_ACTIVE_PROCESS,
			ActiveProcessLimit: 1,
		},
	}
	emit(Event{Op: "freeze", Pid: t.pid})
	if err := jsys.setLimits(t.job, frozen); err != nil {
		r.ListErr = fmt.Errorf("proctree: freeze the job: %w", err)
		failSafe = true
	}
	emit(Event{Op: "list", Pid: t.pid})
	pids, err := listJob(t.job)
	if err != nil {
		r.ListErr = errors.Join(r.ListErr, fmt.Errorf("proctree: list the job: %w", err))
		failSafe = true
	}
	for _, pid := range pids {
		h, err := jsys.open(pid)
		if err != nil {
			r.NoHandle = addPid(r.NoHandle, pid)
			continue
		}
		if in, err := jsys.inJob(h, t.job); err != nil || !in {
			jsys.close(h) // no longer the job's: a pid reused since the listing
			continue
		}
		emit(Event{Op: "snapshot", Pid: pid})
		hs = append(hs, held{pid: pid, h: h})
	}
	return hs, failSafe
}

// listJob lists the job's process IDs. A list that does not fit grows to
// the count the query reports, and is queried again until it fits (R99).
func listJob(job windows.Handle) ([]int, error) {
	const word = unsafe.Sizeof(uintptr(0))
	const head = 8 / word // NumberOfAssignedProcesses and NumberOfProcessIdsInList, two DWORDs
	for n := 64; ; {
		buf := make([]uintptr, head+uintptr(n))
		err := jsys.query(job, windows.JobObjectBasicProcessIdList, unsafe.Pointer(&buf[0]), uint32(uintptr(len(buf))*word)) //nolint:gosec // G115: a small size
		counts := (*[2]uint32)(unsafe.Pointer(&buf[0]))                                                                      //nolint:gosec // G103: the list's header
		assigned, listed := int(counts[0]), min(int(counts[1]), n)
		if errors.Is(err, windows.ERROR_MORE_DATA) {
			if assigned > n {
				n = assigned
			} else {
				n *= 2
			}
			continue
		}
		if err != nil {
			return nil, err
		}
		pids := make([]int, listed)
		for i := range listed {
			pids[i] = int(buf[head+uintptr(i)]) //nolint:gosec // G115: a pid
		}
		return pids, nil
	}
}

// maxWait is the most handles one WaitForMultipleObjects takes
// (MAXIMUM_WAIT_OBJECTS).
const maxWait = 64

// waitAll is closed once every handle is signalled: one wait per batch of
// maxWait, each in a goroutine of its own (R97).
func waitAll(hs []windows.Handle) <-chan struct{} {
	done := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < len(hs); i += maxWait {
		batch := hs[i:min(i+maxWait, len(hs))]
		wg.Go(func() { jsys.wait(batch) })
	}
	go func() {
		wg.Wait()
		close(done)
	}()
	return done
}

// leaderGone is closed once the leader has exited: a Watch tree's Exit,
// an Attach tree's wait on the handle Attach keeps.
func (t *Tree) leaderGone() <-chan struct{} {
	if t.exit != nil {
		return t.exit
	}
	return waitAll([]windows.Handle{t.leader})
}

// leaderLeft reports whether the leader has exited: its wait has returned,
// or its handle is signalled, the leader's own for an Attach tree, its
// member handle for a Watch tree, whose wait may not have returned yet.
func (t *Tree) leaderLeft(leader <-chan struct{}, hs []held) bool {
	select {
	case <-leader:
		return true
	default:
	}
	if t.exit == nil {
		return jsys.signalled(t.leader)
	}
	for _, x := range hs {
		if x.pid == t.pid {
			return jsys.signalled(x.h)
		}
	}
	return false
}

// finish closes what End held, once the members and the leader are gone:
// the members' handles, and then a Watch tree's leader is reaped, an Attach
// tree's handle closed. r, when given, takes the reap's error.
func (t *Tree) finish(hs []held, r *Report) {
	for _, x := range hs {
		jsys.close(x.h)
	}
	if t.cmd == nil {
		jsys.close(t.leader)
		return
	}
	emit(Event{Op: "reap", Pid: t.pid})
	err := t.cmd.Wait()
	if r != nil {
		r.Err = err
	}
}

// endLeader is End after Release: the job's handle is closed, so there is
// nothing to freeze, list or terminate, and End waits on the leader alone,
// up to WaitDelay, naming it if it remains (R100, R92).
func (t *Tree) endLeader() Report {
	var r Report
	leader := t.leaderGone()
	timer := NewTimer(WaitDelay)
	defer timer.Stop()
	select {
	case <-leader:
		t.finish(nil, &r)
		return r
	case <-timer.C():
	}
	if t.leaderLeft(leader, nil) {
		<-leader
		t.finish(nil, &r)
		return r
	}
	r.Survivors = []int{t.pid}
	go func() {
		<-leader
		t.finish(nil, nil)
	}()
	return r
}

// Release closes the job, which ends what is still in it. End after it
// waits on the leader alone (R100).
func (t *Tree) Release() {
	t.once.Do(func() {
		t.released.Store(true)
		_ = windows.CloseHandle(t.job) //nolint:errcheck // nothing to do on failure
	})
}

var procIsProcessInJob = windows.NewLazySystemDLL("kernel32.dll").NewProc("IsProcessInJob")

// jobOps are the calls End makes on the system, a seam this package's
// tests replace.
type jobOps struct {
	setLimits func(job windows.Handle, info *windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION) error
	query     func(job windows.Handle, class int32, info unsafe.Pointer, size uint32) error
	open      func(pid int) (windows.Handle, error)
	inJob     func(h, job windows.Handle) (bool, error)
	terminate func(job windows.Handle) error
	wait      func(hs []windows.Handle) // returns once every handle is signalled
	signalled func(h windows.Handle) bool
	close     func(h windows.Handle)
	snapped   func() // between the snapshot and the terminate; nil but in a test
}

var jsys = jobOps{
	setLimits: setLimits,
	query: func(job windows.Handle, class int32, info unsafe.Pointer, size uint32) error {
		return windows.QueryInformationJobObject(job, class, uintptr(info), size, nil)
	},
	open: func(pid int) (windows.Handle, error) {
		access := uint32(windows.SYNCHRONIZE | windows.PROCESS_QUERY_LIMITED_INFORMATION)
		return windows.OpenProcess(access, false, uint32(pid)) //nolint:gosec // G115: a pid fits in uint32
	},
	inJob: func(h, job windows.Handle) (bool, error) {
		var in int32
		r, _, err := procIsProcessInJob.Call(uintptr(h), uintptr(job), uintptr(unsafe.Pointer(&in))) //nolint:gosec // G103: the Win32 call's out parameter
		if r == 0 {
			return false, err
		}
		return in != 0, nil
	},
	terminate: func(job windows.Handle) error { return windows.TerminateJobObject(job, 1) },
	wait: func(hs []windows.Handle) {
		if _, err := windows.WaitForMultipleObjects(hs, true, windows.INFINITE); err == nil {
			return
		}
		for _, h := range hs { // the batch's wait failed: each on its own
			_, _ = windows.WaitForSingleObject(h, windows.INFINITE) //nolint:errcheck // a failed wait is read as the end
		}
	},
	signalled: func(h windows.Handle) bool {
		ev, err := windows.WaitForSingleObject(h, 0)
		return err == nil && ev == windows.WAIT_OBJECT_0
	},
	close: func(h windows.Handle) { _ = windows.CloseHandle(h) }, //nolint:errcheck // a handle only
}
