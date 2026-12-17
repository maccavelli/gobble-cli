package proctree

import (
	"bytes"
	"errors"
	"fmt"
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

// listGroup lists the live members of group pgid through /proc, zombies
// dropped (0087-MADR R67).
func listGroup(pgid int) ([]member, error) {
	d, err := os.Open("/proc")
	if err != nil {
		return nil, err
	}
	names, err := d.Readdirnames(-1)
	_ = d.Close() //nolint:errcheck // a directory read only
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
		if err != nil || st.pgid != pgid || st.zombie {
			continue
		}
		uid, err := readUID(pid)
		if err != nil {
			continue
		}
		st.uid = uid
		out = append(out, st.member)
	}
	return out, nil
}

type procStat struct {
	member
	zombie bool
}

// readStat reads a process's group, state and start time from
// /proc/<pid>/stat (proc(5): fields 3, 5 and 22).
func readStat(pid int) (procStat, error) {
	b, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	if err != nil {
		return procStat{}, err
	}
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
		return procStat{}, err
	}
	start, err := strconv.ParseUint(string(f[19]), 10, 64)
	if err != nil {
		return procStat{}, err
	}
	st := procStat{zombie: f[0][0] == 'Z' || f[0][0] == 'X'}
	st.pid, st.pgid, st.start = pid, pgid, start
	return st, nil
}

// readUID is a process's real user, the first of its status Uid line.
func readUID(pid int) (uint32, error) {
	b, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/status")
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
// (0087-MADR R83).
func signalMember(m member, sig syscall.Signal) {
	fd, err := unix.PidfdOpen(m.pid, 0)
	if err != nil {
		return
	}
	defer unix.Close(fd) //nolint:errcheck // a handle only
	st, err := readStat(m.pid)
	emit(Event{Op: "recheck", Pid: m.pid})
	if err != nil || st.zombie || st.pgid != m.pgid || st.start != m.start {
		return
	}
	emit(Event{Op: "member", Pid: m.pid, Sig: sigName(sig)})
	_ = unix.PidfdSendSignal(fd, sig, nil, 0) //nolint:errcheck // a member gone since is the goal
}
