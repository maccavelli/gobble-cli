package proctree

import (
	"bufio"
	"errors"
	"io"
	"os"
	"os/exec"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// jobHelper selects what the test binary does when it is run as one of
// R4's helpers: "parent" waits for a line on stdin, then starts a
// "grandchild" sharing its stdout and says "ready"; "holder" starts a
// "grandchild" as a tree of its own, in its own job, and says "ready";
// "grandchild" sleeps. A grandchild holds the stdout pipe it inherited.
// R97's: "mtparent" is "parent" whose grandchild is an "mtgrandchild",
// which spins threads first; "spawner" is "parent" that, on each later
// "spawn" line, starts one more grandchild and says "started <pid>", or
// "refused <errno>" when the start fails.
const jobHelper = "GOBBLE_PROCTREE_0087_JOB"

// helperLife is how long a helper sleeps: past any test's timeout, so that
// only the job can end it before the test fails.
const helperLife = 10 * time.Minute

func init() {
	switch os.Getenv(jobHelper) {
	case "parent":
		_, _ = bufio.NewReader(os.Stdin).ReadString('\n')
		gc := grandchild()
		if gc.Start() != nil {
			os.Exit(2)
		}
		os.Stdout.WriteString("ready\n")
		_ = gc.Wait()
		os.Exit(0)
	case "holder":
		gc := grandchild()
		Prepare(gc)
		if gc.Start() != nil {
			os.Exit(2)
		}
		if _, err := Attach(gc.Process); err != nil {
			os.Exit(3)
		}
		os.Stdout.WriteString("ready\n")
		time.Sleep(helperLife)
		os.Exit(0)
	case "grandchild":
		os.Stdout.WriteString("gc " + strconv.Itoa(os.Getpid()) + "\n")
		time.Sleep(helperLife)
		os.Exit(0)
	case "mtparent":
		_, _ = bufio.NewReader(os.Stdin).ReadString('\n')
		gc := grandchild()
		gc.Env = append(os.Environ(), jobHelper+"=mtgrandchild")
		if gc.Start() != nil {
			os.Exit(2)
		}
		os.Stdout.WriteString("ready\n")
		_ = gc.Wait()
		os.Exit(0)
	case "mtgrandchild":
		spinThreads(8)
		os.Stdout.WriteString("gc " + strconv.Itoa(os.Getpid()) + "\n")
		time.Sleep(helperLife)
		os.Exit(0)
	case "spawner":
		spawner()
	}
}

// spinThreads starts n goroutines, each locked to a thread of its own and
// spinning, and returns once every one holds its thread.
func spinThreads(n int) {
	var locked sync.WaitGroup
	locked.Add(n)
	for range n {
		go func() {
			runtime.LockOSThread()
			locked.Done()
			for {
				runtime.Gosched()
			}
		}()
	}
	locked.Wait()
}

func spawner() {
	in := bufio.NewReader(os.Stdin)
	_, _ = in.ReadString('\n')
	if grandchild().Start() != nil {
		os.Exit(2)
	}
	os.Stdout.WriteString("ready\n")
	for {
		if _, err := in.ReadString('\n'); err != nil {
			time.Sleep(helperLife)
			os.Exit(0)
		}
		gc := grandchild()
		var errno windows.Errno
		switch err := gc.Start(); {
		case err == nil:
			os.Stdout.WriteString("started " + strconv.Itoa(gc.Process.Pid) + "\n")
		case errors.As(err, &errno):
			os.Stdout.WriteString("refused " + strconv.Itoa(int(errno)) + "\n")
		default:
			os.Stdout.WriteString("refused " + err.Error() + "\n")
		}
	}
}

// grandchildOf reads the helper's lines until both its "ready" and its
// grandchild's "gc <pid>" have come, and returns the grandchild's pid.
func grandchildOf(t *testing.T, br *bufio.Reader) int {
	t.Helper()
	pid, ready := 0, false
	for pid == 0 || !ready {
		line, err := br.ReadString('\n')
		if err != nil {
			t.Fatalf("[R4] the helper's output ended: %q, %v", line, err)
		}
		if rest, ok := strings.CutPrefix(strings.TrimSpace(line), "gc "); ok {
			pid, _ = strconv.Atoi(rest)
		}
		ready = ready || line == "ready\n"
	}
	return pid
}

// running reports whether pid is a running process.
func running(pid int) bool {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid))
	if err != nil {
		return false
	}
	defer windows.CloseHandle(h)
	var code uint32
	return windows.GetExitCodeProcess(h, &code) == nil && code == 259 // STILL_ACTIVE
}

func grandchild() *exec.Cmd {
	gc := exec.Command(os.Args[0]) //nolint:noctx // the grandchild outlives any context, which is the point
	gc.Env = append(os.Environ(), jobHelper+"=grandchild")
	gc.Stdout = os.Stdout
	return gc
}

// startHelper starts the test binary as helper mode with its stdout a pipe
// whose reading end the test keeps: it reads end of file once every
// process holding the writing end has ended.
func startHelper(t *testing.T, mode string) (*exec.Cmd, *os.File) {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(os.Args[0]) //nolint:noctx // stopped by the test itself
	cmd.Env = append(os.Environ(), jobHelper+"="+mode)
	cmd.Stdout = w
	// Not the package's directory: a helper that outlives a failed test must
	// not hold it open.
	cmd.Dir = os.TempDir()
	return cmd, r
}

// A stop terminates the job, which ends a grandchild the leader started
// after it joined: the grandchild's held pipe reads end of file (0087-MADR
// R4).
func TestJobEndsGrandchild_0087(t *testing.T) {
	cmd, r := startHelper(t, "parent")
	in, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	Prepare(cmd)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	_ = cmd.Stdout.(*os.File).Close()
	tr, err := Watch(cmd)
	if err != nil {
		t.Fatal(err)
	}
	defer tr.Release()
	if _, err := io.WriteString(in, "go\n"); err != nil {
		t.Fatal(err)
	}
	br := bufio.NewReader(r)
	if gc := grandchildOf(t, br); !running(gc) {
		t.Fatalf("[R4] the grandchild %d is not running before the stop", gc)
	}
	tr.End(KillGrace)
	if _, err := io.Copy(io.Discard, br); err != nil {
		t.Fatalf("[R4] reading to end of file: %v", err)
	}
}

// gobble's death closes its job handle, and the kill-on-close job ends the
// tree: a helper holding a job is killed hard, and its grandchild's held
// pipe reads end of file (0087-MADR R4).
func TestJobDiesWithGobble_0087(t *testing.T) {
	cmd, r := startHelper(t, "holder")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	_ = cmd.Stdout.(*os.File).Close()
	br := bufio.NewReader(r)
	if gc := grandchildOf(t, br); !running(gc) {
		t.Fatalf("[R4] the grandchild %d is not running before the helper's death", gc)
	}
	if err := cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	_ = cmd.Wait()
	if _, err := io.Copy(io.Discard, br); err != nil {
		t.Fatalf("[R4] reading to end of file: %v", err)
	}
}

// winRecorder records every event a tree emits, in order.
type winRecorder struct {
	mu   sync.Mutex
	cond *sync.Cond
	evs  []Event
}

func recordWin(t *testing.T) *winRecorder {
	t.Helper()
	r := &winRecorder{}
	r.cond = sync.NewCond(&r.mu)
	t.Cleanup(SetHook(r.add))
	return r
}

func (r *winRecorder) add(e Event) {
	r.mu.Lock()
	r.evs = append(r.evs, e)
	r.cond.Broadcast()
	r.mu.Unlock()
}

func (r *winRecorder) events() []Event {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.evs)
}

// first blocks until an event matching one of ops (and pid, when not 0) is
// recorded, and returns it.
func (r *winRecorder) first(pid int, ops ...string) Event {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i := 0; ; i++ {
		for i >= len(r.evs) {
			r.cond.Wait()
		}
		if e := r.evs[i]; slices.Contains(ops, e.Op) && (pid == 0 || e.Pid == pid) {
			return e
		}
	}
}

func has(evs []Event, op string, pid int) bool {
	return slices.ContainsFunc(evs, func(e Event) bool { return e.Op == op && (pid == 0 || e.Pid == pid) })
}

// winClock sets a fake clock for the test.
func winClock(t *testing.T) *FakeClock {
	t.Helper()
	c := &FakeClock{}
	t.Cleanup(SetClock(c))
	return c
}

// pending is how many timers of c are pending.
func pending(c *FakeClock) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.timers)
}

// withJobOps replaces End's system calls for the test.
func withJobOps(t *testing.T, change func(*jobOps)) {
	t.Helper()
	old := jsys
	change(&jsys)
	t.Cleanup(func() { jsys = old })
}

// endAsync runs End in a goroutine; the channel gives its report.
func endAsync(tr *Tree) <-chan Report {
	done := make(chan Report, 1)
	go func() { done <- tr.End(KillGrace) }()
	return done
}

var procPeekNamedPipe = windows.NewLazySystemDLL("kernel32.dll").NewProc("PeekNamedPipe")

// pipeBroken reports, without waiting, whether every writer of the pipe
// has closed it: PeekNamedPipe fails with ERROR_BROKEN_PIPE. The test has
// read what the helpers wrote.
func pipeBroken(r *os.File) bool {
	var avail uint32
	ok, _, err := procPeekNamedPipe.Call(r.Fd(), 0, 0, 0, uintptr(unsafe.Pointer(&avail)), 0)
	return ok == 0 && errors.Is(err, windows.ERROR_BROKEN_PIPE)
}

// track is the tree of a started command: Attach's when attach is set,
// else Watch's.
func track(cmd *exec.Cmd, attach bool) (*Tree, error) {
	if attach {
		return Attach(cmd.Process)
	}
	return Watch(cmd)
}

// startParent starts the helper mode, a parent, as a tree (Watch, or
// Attach when attach is set), has it start its grandchild once the tree
// holds it, and returns the command, the tree, the pipe's reading end, its
// reader, the helper's stdin and the grandchild's pid.
func startParent(t *testing.T, mode string, attach bool) (*exec.Cmd, *Tree, *os.File, *bufio.Reader, io.Writer, int) {
	t.Helper()
	cmd, r := startHelper(t, mode)
	in, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	Prepare(cmd)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	_ = cmd.Stdout.(*os.File).Close()
	tr, err := track(cmd, attach)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(tr.Release)
	if _, err := io.WriteString(in, "go\n"); err != nil {
		t.Fatal(err)
	}
	br := bufio.NewReader(r)
	gc := grandchildOf(t, br)
	if !running(gc) {
		t.Fatalf("the grandchild %d is not running", gc)
	}
	return cmd, tr, r, br, in, gc
}

// End waits for every member of the job, not for the job's counters: once
// End returns, a multithreaded grandchild holding a pipe has closed it,
// with no wait (0087-MADR R97; run with -count=50).
func TestJobEndWaitsForMembers_0087(t *testing.T) {
	winClock(t) // never advanced: only the members' end returns End
	_, tr, r, _, _, _ := startParent(t, "mtparent", false)
	tr.End(KillGrace)
	if !pipeBroken(r) {
		t.Fatal("[R97] a member's pipe is open once End returned")
	}
}

// The job is frozen before its snapshot: a start in it between the
// snapshot and the terminate fails with ERROR_NOT_ENOUGH_QUOTA, and the
// snapshot is the whole job (0087-MADR R97).
func TestJobFreezeRefusesLateChild_0087(t *testing.T) {
	r := recordWin(t)
	cmd, tr, _, br, in, gc := startParent(t, "spawner", false)
	var said string
	withJobOps(t, func(o *jobOps) {
		o.snapped = func() {
			if _, err := io.WriteString(in, "spawn\n"); err != nil {
				said = err.Error()
				return
			}
			for !strings.HasPrefix(said, "started") && !strings.HasPrefix(said, "refused") {
				line, err := br.ReadString('\n')
				if err != nil {
					said = err.Error()
					return
				}
				said = strings.TrimSpace(line)
			}
		}
	})
	tr.End(KillGrace)
	if want := "refused " + strconv.Itoa(int(windows.ERROR_NOT_ENOUGH_QUOTA)); said != want {
		t.Fatalf("[R97] a start after the snapshot said %q, want %q", said, want)
	}
	var snapped []int
	for _, e := range r.events() {
		if e.Op == "snapshot" {
			snapped = append(snapped, e.Pid)
		}
	}
	slices.Sort(snapped)
	want := []int{cmd.Process.Pid, gc}
	slices.Sort(want)
	if !slices.Equal(snapped, want) {
		t.Fatalf("[R97] the snapshot holds %v, want the whole job %v", snapped, want)
	}
}

// End's wait for the leader after the terminate is bounded by WaitDelay:
// a leader still running is named, and reaped once it exits (0087-MADR
// R92).
func TestWindowsEndBoundedAfterTerminate_0087(t *testing.T) {
	c, r := winClock(t), recordWin(t)
	withJobOps(t, func(o *jobOps) { o.terminate = func(windows.Handle) error { return nil } })
	cmd, _ := startHelper(t, "grandchild")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	_ = cmd.Stdout.(*os.File).Close()
	tr, err := Watch(cmd)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(tr.Release)
	done := endAsync(tr)
	c.WaitTimers(1)
	select {
	case rep := <-done:
		t.Fatalf("[R92] End returned before WaitDelay: %+v", rep)
	default:
	}
	c.Advance(WaitDelay)
	if rep := <-done; !slices.Contains(rep.Survivors, cmd.Process.Pid) {
		t.Fatalf("[R92] the leader still running is not named: %+v", rep)
	}
	if err := cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	r.first(cmd.Process.Pid, "reap") // the reap follows the leader's exit, off the call
}

// A member still running WaitDelay after the terminate is named in
// Survivors (0087-MADR R97).
func TestJobMemberSurvivorNamed_0087(t *testing.T) {
	c := winClock(t)
	withJobOps(t, func(o *jobOps) { o.terminate = func(windows.Handle) error { return nil } })
	_, tr, _, _, _, gc := startParent(t, "parent", false)
	done := endAsync(tr)
	c.WaitTimers(1)
	c.Advance(WaitDelay)
	if rep := <-done; !slices.Contains(rep.Survivors, gc) {
		t.Fatalf("[R97] the member %d still running is not named: %+v", gc, rep)
	}
}

// fakeJob is a job of fake members for End: each pid's handle is the pid
// itself, signalled once the test releases it.
type fakeJob struct {
	mu       sync.Mutex
	cond     *sync.Cond
	pids     []int
	deny     int // the pid OpenProcess refuses, if any
	released map[windows.Handle]bool
	opened   []int
	waited   []windows.Handle // the handles of every wait that returned
	freeze   error
	list     error
}

// withFakeJob makes End's system calls a fake job of pids.
func withFakeJob(t *testing.T, pids ...int) *fakeJob {
	t.Helper()
	f := &fakeJob{pids: pids, released: map[windows.Handle]bool{}}
	f.cond = sync.NewCond(&f.mu)
	withJobOps(t, func(o *jobOps) {
		*o = jobOps{
			setLimits: func(windows.Handle, *windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION) error { return f.freeze },
			query:     f.query,
			open: func(pid int) (windows.Handle, error) {
				f.mu.Lock()
				defer f.mu.Unlock()
				if pid == f.deny {
					return 0, windows.ERROR_ACCESS_DENIED
				}
				f.opened = append(f.opened, pid)
				return windows.Handle(pid), nil
			},
			inJob:     func(windows.Handle, windows.Handle) (bool, error) { return true, nil },
			terminate: func(windows.Handle) error { return nil },
			wait: func(hs []windows.Handle) {
				f.mu.Lock()
				defer f.mu.Unlock()
				for slices.ContainsFunc(hs, func(h windows.Handle) bool { return !f.released[h] }) {
					f.cond.Wait()
				}
				f.waited = append(f.waited, hs...)
			},
			signalled: func(h windows.Handle) bool {
				f.mu.Lock()
				defer f.mu.Unlock()
				return f.released[h]
			},
			close: func(windows.Handle) {},
		}
	})
	return f
}

// query answers JobObjectBasicProcessIdList into the buffer it is given,
// with ERROR_MORE_DATA when the pids do not all fit.
func (f *fakeJob) query(_ windows.Handle, _ int32, info unsafe.Pointer, size uint32) error {
	if f.list != nil {
		return f.list
	}
	const word = unsafe.Sizeof(uintptr(0))
	buf := unsafe.Slice((*uintptr)(info), uintptr(size)/word)
	head := 8 / word
	n := min(len(buf)-int(head), len(f.pids))
	counts := (*[2]uint32)(info)
	counts[0], counts[1] = uint32(len(f.pids)), uint32(n)
	for i := range n {
		buf[head+uintptr(i)] = uintptr(f.pids[i])
	}
	if n < len(f.pids) {
		return windows.ERROR_MORE_DATA
	}
	return nil
}

func (f *fakeJob) release(pids ...int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, p := range pids {
		f.released[windows.Handle(p)] = true
	}
	f.cond.Broadcast()
}

func (f *fakeJob) record() (opened []int, waited []windows.Handle) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.opened), slices.Clone(f.waited)
}

// fakeTree is a Watch tree of the fake job whose leader, its first member,
// has exited; its command was never started, so its reap is a no-op. It
// is never released: its job handle is not a real one.
func fakeTree(leader int) *Tree {
	exit := make(chan struct{})
	close(exit)
	return &Tree{job: windows.Handle(1), pid: leader, cmd: &exec.Cmd{}, exit: exit}
}

// members are the pids from..to.
func members(from, to int) []int {
	var ps []int
	for p := from; p <= to; p++ {
		ps = append(ps, p)
	}
	return ps
}

// End waits on every member, in batches of 64 handles: with 70 members it
// returns only once the 70th has ended, and names it alone when it is held
// past WaitDelay (0087-MADR R97).
func TestJobEndWaitsBeyond64_0087(t *testing.T) {
	const leader, last = 101, 170
	t.Run("returns_after_the_70th", func(t *testing.T) {
		winClock(t) // never advanced
		f := withFakeJob(t, members(leader, last)...)
		f.release(members(leader, last-1)...)
		done := endAsync(fakeTree(leader))
		f.release(last)
		rep := <-done
		opened, waited := f.record()
		if len(opened) != last-leader+1 {
			t.Fatalf("[R99] %d of the job's %d members were listed", len(opened), last-leader+1)
		}
		if !slices.Contains(waited, windows.Handle(last)) || len(rep.Survivors) != 0 {
			t.Fatalf("[R97] End returned without waiting on the 70th member (waited %v): %+v", waited, rep)
		}
	})
	t.Run("held_past_WaitDelay", func(t *testing.T) {
		c := winClock(t)
		f := withFakeJob(t, members(leader, last)...)
		f.release(members(leader, last-1)...)
		done := endAsync(fakeTree(leader))
		c.WaitTimers(1)
		c.Advance(WaitDelay)
		rep := <-done
		if opened, _ := f.record(); len(opened) != last-leader+1 {
			t.Fatalf("[R99] %d of the job's %d members were listed", len(opened), last-leader+1)
		}
		if !slices.Equal(rep.Survivors, []int{last}) {
			t.Fatalf("[R97] want the 70th member alone named, held past WaitDelay: %+v", rep)
		}
	})
}

// A pid list that does not fit is queried again in a buffer grown to the
// count reported, so every member is listed and waited on (0087-MADR R99).
func TestJobPidListGrows_0087(t *testing.T) {
	const leader, last = 101, 170
	winClock(t)
	f := withFakeJob(t, members(leader, last)...)
	f.release(members(leader, last)...)
	rep := fakeTree(leader).End(KillGrace)
	opened, waited := f.record()
	for _, p := range members(leader, last) {
		if !slices.Contains(opened, p) {
			t.Fatalf("[R99] member %d was not listed (%d listed): %+v", p, len(opened), rep)
		}
		if !slices.Contains(waited, windows.Handle(p)) { // the wait on each is R97's
			t.Fatalf("[R99,R97] member %d was listed and not waited on: %+v", p, rep)
		}
	}
}

// A freeze or a listing that fails is reported, the job is still
// terminated, and End waits the whole WaitDelay before it returns
// (0087-MADR R99).
func TestJobEnumerationFailsSafe_0087(t *testing.T) {
	const leader = 101
	for _, step := range []string{"freeze", "list"} {
		t.Run(step, func(t *testing.T) {
			c, r := winClock(t), recordWin(t)
			f := withFakeJob(t, members(leader, leader+2)...)
			if step == "freeze" {
				f.freeze = windows.ERROR_ACCESS_DENIED
			} else {
				f.list = windows.ERROR_ACCESS_DENIED
			}
			f.release(members(leader, leader+2)...)
			done := endAsync(fakeTree(leader))
			for pending(c) == 0 { // End's timer, or End's return
				select {
				case rep := <-done:
					t.Fatalf("[R99] End returned before WaitDelay after a failed %s: %+v", step, rep)
				default:
					time.Sleep(time.Millisecond)
				}
			}
			c.Advance(WaitDelay)
			rep := <-done
			if rep.ListErr == nil || !strings.Contains(rep.ListErr.Error(), step) {
				t.Fatalf("[R99] the failed %s is not in ListErr: %+v", step, rep)
			}
			if !has(r.events(), "job", leader) {
				t.Fatalf("[R99] the job was not terminated after a failed %s: %v", step, r.events())
			}
		})
	}
}

// A member that cannot be opened is named in NoHandle; the others are
// waited on (0087-MADR R99).
func TestJobMemberNoHandleNamed_0087(t *testing.T) {
	const leader, denied = 101, 102
	winClock(t)
	f := withFakeJob(t, leader, denied, 103)
	f.deny = denied
	f.release(leader, denied, 103)
	rep := fakeTree(leader).End(KillGrace)
	if !slices.Equal(rep.NoHandle, []int{denied}) {
		t.Fatalf("[R99] the member that could not be opened is not named: %+v", rep)
	}
	_, waited := f.record()
	if slices.Contains(waited, windows.Handle(denied)) {
		t.Fatalf("[R99] the member that could not be opened was waited on: %v", waited)
	}
	if !slices.Contains(waited, windows.Handle(103)) { // the wait on each is R97's
		t.Fatalf("[R99,R97] the members waited on are %v", waited)
	}
}

// An Attach tree's End waits on its members, the leader among them, and
// never reaps the leader: once it returns, a grandchild's pipe is closed
// (0087-MADR R100).
func TestAttachEndWaitsForMembers_0087(t *testing.T) {
	winClock(t)
	r := recordWin(t)
	cmd, tr, rd, _, _, _ := startParent(t, "mtparent", true)
	tr.End(KillGrace)
	if !pipeBroken(rd) {
		t.Fatal("[R100,R97] a member's pipe is open once an Attach tree's End returned") // R97's wait, on an Attach tree
	}
	if has(r.events(), "reap", cmd.Process.Pid) { // an earlier test's reap off the call may come too
		t.Fatalf("[R100] an Attach tree's End reaped: %v", r.events())
	}
	var exit *exec.ExitError
	if err := cmd.Wait(); err != nil && !errors.As(err, &exit) {
		t.Fatalf("[R100] the caller's own reap failed: %v", err)
	}
}

// After Release, End freezes, lists and terminates nothing: it waits on
// the leader alone, and returns once the leader has exited, not WaitDelay
// later; a Watch tree's leader is reaped, an Attach tree's is not
// (0087-MADR R100).
func TestEndAfterReleaseWaitsLeaderOnly_0087(t *testing.T) {
	for _, attach := range []bool{false, true} {
		name := map[bool]string{false: "watch", true: "attach"}[attach]
		t.Run(name, func(t *testing.T) {
			winClock(t) // never advanced
			r := recordWin(t)
			cmd, _ := startHelper(t, "grandchild")
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			_ = cmd.Stdout.(*os.File).Close()
			tr, err := track(cmd, attach)
			if err != nil {
				t.Fatal(err)
			}
			tr.Release() // the job's last handle: its processes end
			var rep Report
			go func() {
				rep = tr.End(KillGrace)
				r.add(Event{Op: "end-returned"})
			}()
			if e := r.first(0, "freeze", "list", "job", "end-returned"); e.Op != "end-returned" {
				t.Fatalf("[R100] End after Release took the step %q: %v", e.Op, r.events())
			}
			if rep.ListErr != nil {
				t.Fatalf("[R100] End after Release reported a listing: %+v", rep)
			}
			if reaped := has(r.events(), "reap", cmd.Process.Pid); reaped == attach {
				t.Fatalf("[R100] a %s tree's leader reaped %v after Release: %v", name, reaped, r.events())
			}
			if attach {
				_ = cmd.Wait() //nolint:errcheck // the caller's reap; the job ended the process
			}
		})
	}
}
