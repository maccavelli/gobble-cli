package proctree

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strconv"
	"syscall"

	"golang.org/x/sys/unix"
)

// watchExit returns once the leader has exited, leaving it unreaped:
// waitid with WNOWAIT (0087-MADR R40).
func watchExit(t *Tree) error {
	var info unix.Siginfo
	for {
		err := unix.Waitid(unix.P_PID, t.proc.Pid, &info, unix.WEXITED|unix.WNOWAIT, nil)
		if !errors.Is(err, unix.EINTR) {
			return err
		}
	}
}

// procFS is the /proc the listing and the re-check read: the names of its
// entries, and a process's stat and status files. It is a test seam;
// production reads /proc.
var procFS = struct {
	names  func() ([]string, error)
	stat   func(pid int) ([]byte, error)
	status func(pid int) ([]byte, error)
}{
	names: func() ([]string, error) {
		d, err := os.Open("/proc")
		if err != nil {
			return nil, err
		}
		defer d.Close() //nolint:errcheck // a directory read only
		return d.Readdirnames(-1)
	},
	stat:   func(pid int) ([]byte, error) { return os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat") },
	status: func(pid int) ([]byte, error) { return os.ReadFile("/proc/" + strconv.Itoa(pid) + "/status") },
}

// listGroup lists the live members of group pgid through /proc, the
// processes that have ended dropped (0087-MADR R67, R93). A process whose
// stat or status cannot be read for a reason other than its end (ENOENT,
// ESRCH) is listed as live, of an unknown group and user, with the error
// that names it (R98).
func listGroup(pgid int) ([]member, error) {
	names, err := procFS.names()
	if err != nil {
		return nil, err
	}
	var out []member
	for _, name := range names {
		pid, err := strconv.Atoi(name)
		if err != nil {
			continue
		}
		st, err := readStat(pid)
		if err != nil {
			if !gone(err) {
				out = append(out, member{pid: pid, err: fmt.Errorf("proctree: pid %d: %w", pid, err)})
			}
			continue
		}
		if st.pgid != pgid || st.ended {
			continue
		}
		uid, err := readUID(pid)
		if err != nil {
			if !gone(err) {
				st.err = fmt.Errorf("proctree: pid %d: %w", pid, err)
				out = append(out, st.member)
			}
			continue
		}
		st.uid = uid
		out = append(out, st.member)
	}
	return out, nil
}

// gone reports whether a read of a process's /proc file failed because the
// process has gone: only ENOENT or ESRCH says so (0087-MADR R98).
func gone(err error) bool {
	return errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ESRCH)
}

type procStat struct {
	member
	state   byte  // the main thread's state, field 3
	threads int64 // num_threads, field 20
	ended   bool  // every thread has exited (R93)
}

// readStat reads a process's group, state, thread count and start time
// from one read of /proc/<pid>/stat (proc(5): fields 3, 5, 20 and 22), so
// that whether it has ended is decided from one view of it (0087-MADR R93).
func readStat(pid int) (procStat, error) {
	b, err := procFS.stat(pid)
	if err != nil {
		return procStat{}, err
	}
	return parseStat(pid, b)
}

// parseStat parses the contents of /proc/<pid>/stat.
func parseStat(pid int, b []byte) (procStat, error) {
	_, rest, ok := bytes.CutLast(b, []byte(")"))
	if !ok {
		return procStat{}, fmt.Errorf("proctree: /proc/%d/stat: no command field", pid)
	}
	f := bytes.Fields(rest)
	if len(f) < 20 {
		return procStat{}, fmt.Errorf("proctree: /proc/%d/stat: %d fields", pid, len(f))
	}
	pgid, err := strconv.Atoi(string(f[2]))
	if err != nil {
		return procStat{}, fmt.Errorf("proctree: /proc/%d/stat: the group: %w", pid, err)
	}
	threads, err := strconv.ParseInt(string(f[17]), 10, 64)
	if err != nil {
		return procStat{}, fmt.Errorf("proctree: /proc/%d/stat: num_threads: %w", pid, err)
	}
	start, err := strconv.ParseUint(string(f[19]), 10, 64)
	if err != nil {
		return procStat{}, fmt.Errorf("proctree: /proc/%d/stat: the start time: %w", pid, err)
	}
	st := procStat{state: f[0][0], threads: threads}
	st.ended = ended(st.state, st.threads)
	st.pid, st.pgid, st.start = pid, pgid, start
	return st, nil
}

// ended reports whether a process has ended: every one of its threads has
// exited. Its stat's state is its main thread's, which reads Z while its
// other threads still run and hold its descriptors, so a Z or X counts only
// with num_threads 1 or less, from the same read (0087-MADR R93, R94, R95).
func ended(state byte, threads int64) bool {
	return (state == 'Z' || state == 'X') && threads <= 1
}

// readUID is a process's real user, the first of its status Uid line.
func readUID(pid int) (uint32, error) {
	b, err := procFS.status(pid)
	if err != nil {
		return 0, err
	}
	for line := range bytes.Lines(b) {
		if rest, ok := bytes.CutPrefix(line, []byte("Uid:")); ok {
			f := bytes.Fields(rest)
			if len(f) == 0 {
				break
			}
			u, err := strconv.ParseUint(string(f[0]), 10, 32)
			return uint32(u), err //nolint:gosec // G115: parsed to 32 bits
		}
	}
	return 0, fmt.Errorf("proctree: /proc/%d/status: no Uid line", pid)
}

// signalMember signals one member of gobble's user through a pidfd: the
// handle opened, the member's group and start time re-read while it is
// held, and the signal sent on it, so it cannot reach a reused pid
// (0087-MADR R83). A member whose main thread has exited while its other
// threads run has not ended, and is signalled: the signal reaches those
// threads (R93, R96).
func signalMember(m member, sig syscall.Signal) {
	fd, err := unix.PidfdOpen(m.pid, 0)
	if err != nil {
		return
	}
	defer unix.Close(fd) //nolint:errcheck // a handle only
	st, err := readStat(m.pid)
	emit(Event{Op: "recheck", Pid: m.pid})
	if err != nil || st.ended || st.pgid != m.pgid || st.start != m.start {
		return
	}
	emit(Event{Op: "member", Pid: m.pid, Sig: sigName(sig)})
	_ = unix.PidfdSendSignal(fd, sig, nil, 0) //nolint:errcheck // a member gone since is the goal
}
