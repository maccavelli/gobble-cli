#!/usr/bin/env python3
"""The owner's live check of a ChatGPT plan sign-in, for issue #20 (0085-MADR S25 to S27, S43 to S78).

The owner runs it, signed in with the plan, in a shell with no OPENAI_API_KEY; an agent runs only --self-test (S55):

  python3 scripts/check_plan_session.py [--gobble PATH] [--out FILE]
  python3 scripts/check_plan_session.py --self-test

On Windows: python scripts\\check_plan_session.py --gobble bin\\gobble.exe.

It runs gobble's one-shot commands in S45's order, then one prompt over `gobble acp` (S59 to S67), reads the records
gobble's log gained during the run (S48, S49), and writes one result file of allowlisted fields and verdicts (S54):
listing pass or fail; quota pass, fail or not reached; title pass, fail, not eligible or not reached; not run or
inconclusive where it cannot judge. Exit 0, 1 or 2 (S53). It reads no credential file and passes no credential.
It prints the result's path and the verdicts.

Python 3.12 or later, standard library only, on macOS, Linux and native Windows (S70). No pseudo-terminal (F38).
"""

from __future__ import annotations

import _thread
import argparse
import contextlib
import io
import json
import os
import queue
import re
import shutil
import signal
import subprocess
import sys
import tempfile
import threading
import time
from concurrent.futures import ThreadPoolExecutor
from dataclasses import asdict, dataclass, field
from pathlib import Path
from typing import Callable

# --- production -------------------------------------------------------------------------------------------------

MIN_PYTHON = (3, 12)
WINDOWS = sys.platform == "win32"
PLATFORM = "windows" if WINDOWS else "darwin" if sys.platform == "darwin" else "linux"
ROOT = Path(__file__).resolve().parent.parent
DEFAULT_OUT = ROOT / "tmp" / "live-0085" / "plan-session.json"
SIGN_IN = "auth.json: sign-in"
CONSENT = "chatgpt_plan.background_use"
HEADER = ["provider", "model", "context", "max-out", "thinking", "images"]
PROMPT_TEXT = "Reply with the single word: ok"
ACTION_WORDS = "Wait for the reset, or use an API key"
NOT_NAMED = "title: the session was not named"
LISTING_FAILED = "model listing failed"
STDERR_CAP = 64 * 1024
OUTPUT_CAP = 16 * 1024 * 1024
SLICE = 0.2  # a Windows wait's slice: a wait there does not see Ctrl-Break until it returns (S73)
VERDICTS = ("listing", "quota", "title")
CELLS = re.compile(r" {2,}")  # models list's columns are two spaces apart; a cell may hold one space


@dataclass(frozen=True)
class Bounds:
    """Every wait, in seconds: S52's commands, S61's ACP waits, S67's ending. The self-test scales them down."""

    command: float = 120.0
    initialize: float = 30.0
    new: float = 60.0
    prompt: float = 300.0
    title: float = 60.0
    close: float = 20.0
    exit: float = 20.0
    leader: float = 15.0
    group: float = 3.0
    job: float = 10.0  # S72: the wait for the job's processes to exit, after its termination
    tail: float = 0.5


@dataclass
class Hooks:
    """The self-test's seams (S69): its temporary directory, which bounds every --gobble and is GOBBLE_HOME's
    parent; its bounds; and the faults it injects. A run from the command line has none."""

    root: Path | None = None
    bounds: Bounds = field(default_factory=Bounds)
    version: tuple[int, ...] | None = None
    spawn: Callable[[list[str]], None] | None = None
    fail_job: bool = False
    zero_identity: bool = False
    interrupt_in_title_wait: bool = False
    log_fault: str = ""  # "check", "tail" or "final": the log read that raises, as one renamed between stat and open
    stall_except: str = ""  # "inconclusive" or "interrupted": the except clause of run() that sleeps before it fills
    stall_seconds: float = 1.5
    job_busy: int = 0  # S72's seam: Job.active() reports a count above 0 for this many polls; a negative value, always
    job_query_fails: bool = False  # S72's seam: the job's query fails (Job.active() then reads 0)
    job_trace: Path | None = None  # S72's seam: a file the job's steps are noted in, one `<monotonic s> <step>` a line

    @property
    def job_seam(self) -> bool:
        """Whether the run is given a stand-in job on POSIX, where there is no Job object (S72)."""
        return bool(self.job_busy) or self.job_query_fails

    @classmethod
    def from_json(cls, text: str) -> Hooks:
        d = json.loads(text)
        return cls(root=Path(d["root"]) if d.get("root") else None, bounds=Bounds(**d.get("bounds", {})),
                   version=tuple(d["version"]) if d.get("version") else None, fail_job=bool(d.get("fail_job")),
                   zero_identity=bool(d.get("zero_identity")),
                   interrupt_in_title_wait=bool(d.get("interrupt_in_title_wait")),
                   log_fault=str(d.get("log_fault", "")), stall_except=str(d.get("stall_except", "")),
                   stall_seconds=float(d.get("stall_seconds", 1.5)), job_busy=int(d.get("job_busy", 0)),
                   job_query_fails=bool(d.get("job_query_fails")),
                   job_trace=Path(d["job_trace"]) if d.get("job_trace") else None)


class Inconclusive(Exception):
    """A verdict the run cannot give. Its text is the script's words, never gobble's output."""


class Interrupted(Exception):
    """SIGTERM, or SIGBREAK on Windows, raised into the ending path (S67, S73)."""


def resolve_gobble(given: str | None) -> Path:
    """--gobble's path: bin/gobble by default, bin\\gobble.exe on Windows, where a path with no suffix gains .exe
    when that file exists (S70)."""
    if given is None:
        return ROOT / "bin" / ("gobble.exe" if WINDOWS else "gobble")
    path = Path(given)
    if WINDOWS and not path.suffix and path.with_name(path.name + ".exe").is_file():
        return path.with_name(path.name + ".exe")
    return path


def inside(path: Path, root: Path) -> bool:
    """Whether path is under root, compared resolved and case-folded, so a case or a short name does not defeat
    it (S69, S74)."""
    p = os.path.normcase(str(Path(path).resolve()))
    r = os.path.normcase(str(Path(root).resolve()))
    return p.startswith(r.rstrip(os.sep) + os.sep)


def exit_code(verdicts: dict[str, str | None]) -> int:
    """S53: 1 when a verdict is fail; else 2 when one is not run or inconclusive; else 0."""
    values = list(verdicts.values())
    if "fail" in values:
        return 1
    if any(v in ("not run", "inconclusive", None) for v in values):
        return 2
    return 0


def split_lines(data: bytes) -> tuple[list[str], bytes]:
    """data's complete lines, decoded as UTF-8, each with one trailing carriage return stripped (S76), and the
    incomplete rest."""
    *lines, rest = data.split(b"\n")
    out = []
    for raw in lines:
        if raw.endswith(b"\r"):
            raw = raw[:-1]
        out.append(raw.decode("utf-8", "replace"))
    return out, rest


def get(q: queue.Queue, timeout: float):
    """One blocking read of q up to timeout, or None. On Windows it returns after a slice at most, so the caller's
    wait sees an interrupt (S73)."""
    try:
        return q.get(timeout=min(timeout, SLICE) if WINDOWS else max(timeout, 0))
    except queue.Empty:
        return None


def wait_proc(proc: subprocess.Popen, timeout: float) -> bool:
    """Whether proc ended within timeout; on Windows in slices, as get."""
    deadline = time.monotonic() + timeout
    while True:
        remaining = deadline - time.monotonic()
        if remaining <= 0:
            return proc.poll() is not None
        try:
            proc.wait(timeout=min(remaining, SLICE) if WINDOWS else remaining)
            return True
        except subprocess.TimeoutExpired:
            if not WINDOWS:
                return False


class Drain:
    """A thread that reads a pipe to its end into memory, keeping at most cap bytes, so a full pipe never blocks
    gobble (S54, S59). What it keeps is never written."""

    def __init__(self, stream, cap: int):
        self.data, self.cap = bytearray(), cap
        self.thread = threading.Thread(target=self._run, args=(stream,), daemon=True)
        self.thread.start()

    def _run(self, stream) -> None:
        try:
            for chunk in iter(lambda: stream.read1(65536), b""):
                room = self.cap - len(self.data)
                if room > 0:
                    self.data += chunk[:room]
        except (OSError, ValueError):
            pass

    def join(self, timeout: float) -> None:
        self.thread.join(timeout)


# --- the platform's process code: S67 on POSIX, S71 to S73 on Windows ---------------------------------------------

def _start_posix(cmd: list[str], **kw) -> subprocess.Popen:
    """A child that leads a new session, so its group is its own (S67)."""
    return subprocess.Popen(cmd, start_new_session=True, **kw)


def _start_windows(cmd: list[str], **kw) -> subprocess.Popen:
    """A child in a new process group: a console Ctrl-Break aimed at the script's group does not reach it (S71)."""
    return subprocess.Popen(cmd, creationflags=subprocess.CREATE_NEW_PROCESS_GROUP, **kw)


def _descendant_groups(leader: int) -> list[int]:
    """The process groups of leader's descendants, other than its own, from one `ps` snapshot (S67)."""
    try:
        out = subprocess.run(["ps", "-A", "-o", "pid=,ppid=,pgid="], stdin=subprocess.DEVNULL,
                             capture_output=True, timeout=10, check=False).stdout
    except (OSError, subprocess.TimeoutExpired):
        return []
    children: dict[int, list[int]] = {}
    groups: dict[int, int] = {}
    for line in out.decode("ascii", "replace").splitlines():
        parts = line.split()
        if len(parts) != 3 or not all(p.isdigit() for p in parts):
            continue
        pid, ppid, pgid = (int(p) for p in parts)
        children.setdefault(ppid, []).append(pid)
        groups[pid] = pgid
    found: list[int] = []
    seen: set[int] = set()
    todo = list(children.get(leader, []))
    while todo:
        pid = todo.pop()
        if pid in seen:
            continue
        seen.add(pid)
        pgid = groups.get(pid, leader)
        if pgid != leader and pgid not in found:
            found.append(pgid)
        todo.extend(children.get(pid, []))
    return found


def _group_alive(pgid: int) -> bool:
    try:
        os.killpg(pgid, 0)
    except (ProcessLookupError, PermissionError):
        return False
    return True


def _end_group(pgid: int, grace: float) -> None:
    """SIGTERM to a group that still exists, grace, then SIGKILL (S67)."""
    if not _group_alive(pgid):
        return
    with contextlib.suppress(ProcessLookupError, PermissionError):
        os.killpg(pgid, signal.SIGTERM)
    deadline = time.monotonic() + grace
    while time.monotonic() < deadline and _group_alive(pgid):
        time.sleep(0.05)
    with contextlib.suppress(ProcessLookupError, PermissionError):
        os.killpg(pgid, signal.SIGKILL)


class Job:
    """One kill-on-close Job object for every child of a run (S72), through ctypes from the standard library."""

    def __init__(self, hooks: Hooks | None = None) -> None:
        hooks = hooks or Hooks()  # the self-test's seams (S72); a run from the command line has none
        self.busy, self.query_fails, self.trace = hooks.job_busy, hooks.job_query_fails, hooks.job_trace
        self._open()

    def note(self, step: str) -> None:
        """Test-only: one line in the trace file, when the self-test asked for one."""
        if self.trace is not None:
            with open(self.trace, "a", encoding="utf-8") as f:
                f.write(f"{time.monotonic():.3f} {step}\n")

    def _open(self) -> None:
        import ctypes
        from ctypes import wintypes

        class BasicLimits(ctypes.Structure):
            _fields_ = [("PerProcessUserTimeLimit", ctypes.c_int64), ("PerJobUserTimeLimit", ctypes.c_int64),
                        ("LimitFlags", wintypes.DWORD), ("MinimumWorkingSetSize", ctypes.c_size_t),
                        ("MaximumWorkingSetSize", ctypes.c_size_t), ("ActiveProcessLimit", wintypes.DWORD),
                        ("Affinity", ctypes.c_size_t), ("PriorityClass", wintypes.DWORD),
                        ("SchedulingClass", wintypes.DWORD)]

        class IoCounters(ctypes.Structure):
            _fields_ = [(name, ctypes.c_uint64) for name in (
                "ReadOperationCount", "WriteOperationCount", "OtherOperationCount", "ReadTransferCount",
                "WriteTransferCount", "OtherTransferCount")]

        class ExtendedLimits(ctypes.Structure):
            _fields_ = [("BasicLimitInformation", BasicLimits), ("IoInfo", IoCounters),
                        ("ProcessMemoryLimit", ctypes.c_size_t), ("JobMemoryLimit", ctypes.c_size_t),
                        ("PeakProcessMemoryUsed", ctypes.c_size_t), ("PeakJobMemoryUsed", ctypes.c_size_t)]

        k = ctypes.WinDLL("kernel32", use_last_error=True)
        k.CreateJobObjectW.argtypes = [ctypes.c_void_p, wintypes.LPCWSTR]
        k.CreateJobObjectW.restype = wintypes.HANDLE
        k.SetInformationJobObject.argtypes = [wintypes.HANDLE, ctypes.c_int, ctypes.POINTER(ExtendedLimits),
                                              wintypes.DWORD]
        k.SetInformationJobObject.restype = wintypes.BOOL
        k.AssignProcessToJobObject.argtypes = [wintypes.HANDLE, wintypes.HANDLE]
        k.AssignProcessToJobObject.restype = wintypes.BOOL
        k.TerminateJobObject.argtypes = [wintypes.HANDLE, wintypes.UINT]
        k.TerminateJobObject.restype = wintypes.BOOL
        k.CloseHandle.argtypes = [wintypes.HANDLE]
        k.CloseHandle.restype = wintypes.BOOL
        k.QueryInformationJobObject.argtypes = [wintypes.HANDLE, ctypes.c_int, ctypes.c_void_p, wintypes.DWORD,
                                                ctypes.c_void_p]
        k.QueryInformationJobObject.restype = wintypes.BOOL

        class Accounting(ctypes.Structure):  # JOBOBJECT_BASIC_ACCOUNTING_INFORMATION
            _fields_ = [("TotalUserTime", ctypes.c_int64), ("TotalKernelTime", ctypes.c_int64),
                        ("ThisPeriodTotalUserTime", ctypes.c_int64), ("ThisPeriodTotalKernelTime", ctypes.c_int64),
                        ("TotalPageFaultCount", wintypes.DWORD), ("TotalProcesses", wintypes.DWORD),
                        ("ActiveProcesses", wintypes.DWORD), ("TotalTerminatedProcesses", wintypes.DWORD)]

        self._accounting = Accounting
        self._ctypes, self._k = ctypes, k
        self.handle = k.CreateJobObjectW(None, None)
        if not self.handle:
            raise ctypes.WinError(ctypes.get_last_error())
        info = ExtendedLimits()
        info.BasicLimitInformation.LimitFlags = 0x2000  # JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
        if not k.SetInformationJobObject(self.handle, 9, ctypes.byref(info), ctypes.sizeof(info)):  # extended limits
            err = ctypes.get_last_error()
            k.CloseHandle(self.handle)
            raise ctypes.WinError(err)

    def assign(self, proc: subprocess.Popen) -> None:
        if not self._k.AssignProcessToJobObject(self.handle, int(proc._handle)):
            raise self._ctypes.WinError(self._ctypes.get_last_error())

    def _count(self) -> int | None:
        """The query's active process count, or None when the query fails (the self-test's seam makes it fail)."""
        if self.query_fails:
            return None
        info = self._accounting()
        if not self._k.QueryInformationJobObject(self.handle, 1, self._ctypes.byref(info), self._ctypes.sizeof(info),
                                                 None):
            return None
        return int(info.ActiveProcesses)

    def _terminate(self) -> None:
        self._k.TerminateJobObject(self.handle, 1)

    def _close(self) -> None:
        self._k.CloseHandle(self.handle)

    def active(self) -> int:
        """The job's active process count. A query that fails reads 0 (S72): nothing more can be learned, a count
        read as busy would only make the wait run out its bound for nothing, and the removal's own retry still covers
        a handle released late. The self-test's seam lifts a successful count to 1 for `busy` polls (always when
        negative)."""
        n = self._count()
        if n is None:
            n = 0
        elif self.busy:
            if self.busy > 0:
                self.busy -= 1
            n = max(n, 1)
        self.note(f"active {n}")
        return n

    def end(self, wait: float = 0.0) -> None:
        """TerminateJobObject, then a bounded wait until the job has no active process (a terminated process leaves
        the job a moment later, and the working directory is not free before), then the handle closed."""
        if self.handle:
            self.note("terminate")
            self._terminate()
            deadline = time.monotonic() + wait
            while self.active() > 0 and time.monotonic() < deadline:
                time.sleep(0.05)
            self.note("closed")
            self._close()
            self.handle = None


class StandInJob(Job):
    """Test-only (S72's seam): the job's wait on POSIX, where there is no Job object. It ends nothing and counts 0
    until the seam says otherwise; it exists only when the self-test's hooks ask for it."""

    def _open(self) -> None:
        self.handle = 1

    def assign(self, proc: subprocess.Popen) -> None:
        pass

    def _count(self) -> int | None:
        return None if self.query_fails else 0

    def _terminate(self) -> None:
        pass

    def _close(self) -> None:
        pass


# --- the log's window: S48, S49, S75 ------------------------------------------------------------------------------

class LogWindow:
    """The bytes gobble's log gained after open(): read by opening the file, reading, and closing it, so no handle
    is held between reads (S75). A changed identity, a smaller size or a file gone away is a roll (S48)."""

    def __init__(self, path: Path, zero_identity: bool = False, fault: str = ""):
        self.path, self.zero, self.fault = path, zero_identity, fault
        self.closing = False  # set before the run's last read (_final)
        self.identity: tuple[int, int] | None = None
        self.offset = 0
        self.partial = b""
        self.records: list[dict] = []
        self.skipped = 0
        self.rolled = False
        self.identity_unavailable = False
        self.lock = threading.Lock()

    def _stat(self):
        try:
            return os.stat(self.path)
        except OSError:
            return None

    def _identity(self, st) -> tuple[int, int]:
        ident = (0, 0) if self.zero else (st.st_dev, st.st_ino)
        if ident == (0, 0):
            self.identity_unavailable = True  # compared by size alone (S75)
        return ident

    def open(self) -> None:
        st = self._stat()
        if st is not None:
            self.identity, self.offset = self._identity(st), st.st_size

    def _fault(self) -> None:
        """The self-test's seam (S53): the read named by Hooks.log_fault raises, once, where it meets the file."""
        if not self.fault:
            return
        main = threading.current_thread() is threading.main_thread()
        where = ("final" if self.closing else "check") if main else "tail"
        if where == self.fault:
            self.fault = ""
            raise FileNotFoundError(2, "the self-test's fault: the log went away between stat and open")

    def read(self) -> list[dict]:
        with self.lock:
            if self.rolled:
                return []
            st = self._stat()
            if st is None:
                self.rolled = self.identity is not None
                return []
            self._fault()
            ident = self._identity(st)
            if self.identity is None:
                self.identity = ident  # absent at the start: its identity is taken when it first appears
            elif ident != self.identity or st.st_size < self.offset:
                self.rolled = True
                return []
            if st.st_size == self.offset:
                return []
            with open(self.path, "rb") as f:
                f.seek(self.offset)
                data = f.read()
            self.offset += len(data)
            lines, self.partial = split_lines(self.partial + data)
            new = []
            for line in lines:
                if not line.strip():
                    continue
                try:
                    rec = json.loads(line)
                except ValueError:
                    rec = None
                if isinstance(rec, dict):
                    new.append(rec)
                else:
                    self.skipped += 1
            self.records.extend(new)
            return new


# --- the ACP client: S59 to S66 -----------------------------------------------------------------------------------

class Client:
    """JSON-RPC 2.0 to `gobble acp` over its pipes: one reader thread puts each standard-output line on a queue; the
    caller's thread alone writes, answers the agent's requests, and keeps S63's and S64's notifications."""

    def __init__(self, proc: subprocess.Popen):
        self.proc = proc
        self.q: queue.Queue = queue.Queue()
        self.next_id = 1
        self.pending: set[int] = set()
        self.answers: dict[int, dict] = {}
        self.session = ""
        self.eof = False
        self.prompt_sent = False
        self.prompting = False
        self.retry_notices = 0
        self.dropped_answers = 0
        self.dropped_notifications = 0
        self.agent_requests = 0
        self.title_rule: tuple[str, str] | None = None
        self.title_event: tuple | None = None
        self.cancelled_titles = 0
        self.done_titles = 0
        self.stderr = Drain(proc.stderr, STDERR_CAP)
        self.tail_stop = threading.Event()
        self.pull_lock = threading.Lock()
        self.rolled_sent = False
        threading.Thread(target=self._read, daemon=True).start()

    def _read(self) -> None:
        try:
            for raw in iter(self.proc.stdout.readline, b""):
                lines, _ = split_lines(raw if raw.endswith(b"\n") else raw + b"\n")
                for line in lines:
                    self._parse(line)
        except (OSError, ValueError):
            pass
        self.q.put(("eof",))

    def _parse(self, line: str) -> None:
        if not line.strip():
            return
        try:
            msg = json.loads(line)
        except ValueError:
            self.q.put(("fault", "a standard-output line that is not JSON"))
            return
        if not isinstance(msg, dict) or msg.get("jsonrpc") != "2.0":
            self.q.put(("fault", "a message whose jsonrpc is not 2.0"))
            return
        self.q.put(("msg", msg))

    def pull(self, log: LogWindow) -> bool:
        """Reads the log's new records onto the queue (S63's (b), (c)). Every read of the window during the session
        goes through here, from the tail thread or the caller's, under one lock, so each record reaches the queue
        once and in the order read. False once the log has rolled."""
        with self.pull_lock:
            for rec in log.read():
                self.q.put(("log", rec))
            if log.rolled:
                if not self.rolled_sent:
                    self.rolled_sent = True
                    self.q.put(("rolled",))
                return False
        return True

    def start_tail(self, log: LogWindow, interval: float) -> None:
        """A thread that pulls the log's new records every interval. An error it meets is a fault on the queue, so
        the caller's wait ends inconclusive rather than waiting on a reader that has died (S53)."""
        def tail() -> None:
            while not self.tail_stop.wait(interval):
                try:
                    if not self.pull(log):
                        return
                except Exception as e:  # the tail's error: a fault the caller raises (S53)
                    self.q.put(("fault", f"the log could not be read ({type(e).__name__})"))
                    return
        threading.Thread(target=tail, daemon=True).start()

    def send(self, msg: dict) -> None:
        data = json.dumps(msg, separators=(",", ":")).encode("utf-8") + b"\n"  # \n alone, on every platform (S76)
        try:
            self.proc.stdin.write(data)
            self.proc.stdin.flush()
        except (OSError, ValueError):
            raise Inconclusive("gobble's standard input closed") from None

    def request(self, method: str, params: dict, bound: float, eof_ok: bool = False) -> dict:
        rid = self.next_id
        self.next_id += 1
        self.pending.add(rid)
        self.send({"jsonrpc": "2.0", "id": rid, "method": method, "params": params})
        self.pump(lambda: rid in self.answers, bound, method, eof_ok=eof_ok)
        return self.answers.get(rid, {})

    def pump(self, done: Callable[[], bool], bound: float, what: str, eof_ok: bool = False,
             timeout_ok: bool = False) -> bool:
        """Reads the queue until done(), each read one blocking get with the time left (S61)."""
        deadline = time.monotonic() + bound
        while not done():
            remaining = deadline - time.monotonic()
            if remaining <= 0:
                if timeout_ok:
                    return False
                raise Inconclusive(f"no answer to {what} within {bound:g} s")
            item = get(self.q, remaining)
            if item is None:
                continue
            if item[0] == "eof":
                self.eof = True
                if eof_ok:
                    return False
                raise Inconclusive("gobble's standard output ended before the answer to " + what)
            self._handle(item)
        return True

    def _handle(self, item: tuple) -> None:
        kind = item[0]
        if kind == "fault":
            raise Inconclusive(item[1])
        if kind == "log":
            self._on_log(item[1])
            return
        if kind == "rolled":
            if self.title_rule is not None:
                self._title(("rolled",))
            return
        msg = item[1]
        if "method" in msg and "id" in msg:
            self._answer_agent(msg)
        elif "method" in msg:
            self._notification(msg)
        elif "id" in msg and type(msg["id"]) is int and msg["id"] in self.pending:
            self.pending.discard(msg["id"])
            self.answers[msg["id"]] = msg
        else:
            self.dropped_answers += 1

    def _answer_agent(self, msg: dict) -> None:
        """S65: a permission request is answered cancelled, so nothing is ever allowed; any other, -32601. The id
        is echoed exactly as given, string or number (S60)."""
        self.agent_requests += 1
        if msg["method"] == "session/request_permission":
            reply = {"jsonrpc": "2.0", "id": msg["id"], "result": {"outcome": {"outcome": "cancelled"}}}
        else:
            reply = {"jsonrpc": "2.0", "id": msg["id"], "error": {"code": -32601, "message": "Method not found"}}
        self.send(reply)

    def _notification(self, msg: dict) -> None:
        params = msg.get("params") if isinstance(msg.get("params"), dict) else {}
        sid = params.get("sessionId")
        if msg["method"] == "session/update" and sid == self.session and self.prompt_sent:
            update = params.get("update") if isinstance(params.get("update"), dict) else {}
            if update.get("sessionUpdate") == "session_info_update" and isinstance(update.get("title"), str):
                self._title(("update",))
                return
        if msg["method"] == "_gobble/retry" and sid == self.session and self.prompting:
            self.retry_notices += 1
            return
        self.dropped_notifications += 1

    def _on_log(self, rec: dict) -> None:
        if not self.prompt_sent or self.title_rule is None:
            return
        if rec.get("session") != self.session:
            return
        if rec.get("msg") == NOT_NAMED:
            self._title(("not-named",))
            return
        provider, model = self.title_rule
        if (rec.get("msg") == "model call" and rec.get("background") is True and rec.get("provider") == provider
                and rec.get("model") == model):
            outcome = rec.get("outcome")
            if outcome == "error":
                self._title(("record", rec))  # only a failed call is S63's (b) (owner, 2026-12-22)
            elif outcome == "cancelled":
                self.cancelled_titles += 1  # counted, never judged (S50)
            else:
                self.done_titles += 1  # a call that succeeded, after retries or not: counted, never judged (S63)

    def _title(self, event: tuple) -> None:
        if self.title_event is None:
            self.title_event = event

    def stop(self) -> None:
        self.tail_stop.set()


# --- the check: S43 to S78 ----------------------------------------------------------------------------------------

def _row(rows, key: str, value: str) -> dict:
    if isinstance(rows, list):
        for r in rows:
            if isinstance(r, dict) and r.get(key) == value:
                return r
    return {}


def _word(value) -> str | None:
    """A short word from gobble's JSON (a kind, a limit, a code), or None."""
    return value if isinstance(value, str) and len(value) <= 80 else None


class Check:
    """One run: S45's commands, the session, the verdicts and the result file."""

    def __init__(self, gobble: Path, out: Path, hooks: Hooks):
        self.gobble, self.out, self.hooks, self.bounds = gobble, out, hooks, hooks.bounds
        self.verdicts: dict[str, str | None] = dict.fromkeys(VERDICTS)
        self.reasons: dict[str, str] = {}
        self.result: dict = {"schema": 1, "platform": PLATFORM, "tempDirKept": False}
        self.env = dict(os.environ)  # inherited unchanged (S59)
        if hooks.root is not None:
            self.env["GOBBLE_HOME"] = str(Path(hooks.root) / "gobble-home")  # the self-test's state alone (S69)
        self.tmp: Path | None = None
        self.job: Job | None = None
        self.job_failed = False
        self.live: list[subprocess.Popen] = []
        self.log: LogWindow | None = None
        self.acp: subprocess.Popen | None = None
        self.client: Client | None = None
        self.close_advertised = False
        self.log_based: set[str] = set()
        self.ending = False
        self.tree_cleanup = ""
        self.tree_failed = False

    def give(self, name: str, verdict: str, reason: str = "") -> None:
        if self.verdicts[name] is None:
            self.verdicts[name] = verdict
            if reason:
                self.reasons[name] = reason

    def fill(self, verdict: str, reason: str) -> None:
        for name in VERDICTS:
            self.give(name, verdict, reason)

    def run(self) -> int:
        self.result["openaiKeyInEnv"] = "OPENAI_API_KEY" in os.environ  # its presence alone, never its value (S43)
        old = self._install_signals()
        try:
            try:
                try:
                    self.tmp = Path(tempfile.mkdtemp(prefix="gobble-0085-")).resolve()  # as gobble's getcwd names it
                    if WINDOWS or self.hooks.job_seam:
                        self._make_job()
                    self._check()
                except Inconclusive as e:
                    self._stall("inconclusive")
                    self.fill("inconclusive", str(e))
                except (Interrupted, KeyboardInterrupt):
                    self._stall("interrupted")
                    self.fill("inconclusive", "interrupted")
                except Exception as e:  # any other error: inconclusive, its type alone, the result still written (S53)
                    self.fill("inconclusive", f"unexpected error ({type(e).__name__})")
                finally:
                    self.ending = True  # from here an interrupt is ignored, so the ending runs to its end (S67, S73)
                    self._end()
            except (Interrupted, KeyboardInterrupt):
                # an interrupt raised inside an except clause above, before the ending began: the ending has run in
                # the finally, and the run still reaches _final and _write (S67)
                self.fill("inconclusive", "interrupted")
            self._final()
            code = exit_code(self.verdicts)
            if self.tree_failed and code == 0:
                code = 2
            self._write(code)
            self._print()
            return code
        finally:
            for signum, handler in old.items():
                signal.signal(signum, handler)

    def _stall(self, clause: str) -> None:
        """The self-test's seam (S67): the named except clause of run() sleeps before it fills, widening the gap in
        which an interrupt can land, then leaves a marker beside the result. An interrupt that cuts the sleep short
        leaves none."""
        if self.hooks.stall_except == clause:
            self.out.parent.mkdir(parents=True, exist_ok=True)
            time.sleep(self.hooks.stall_seconds)
            (self.out.parent / "stalled.marker").write_text(clause, encoding="utf-8")

    def _install_signals(self) -> dict:
        """SIGINT (Ctrl-C) raises KeyboardInterrupt, and SIGTERM, and SIGBREAK on Windows, raise Interrupted, into
        the ending path; once the ending has begun, each is ignored, until the result is written (S67, S73)."""
        old: dict = {}
        if threading.current_thread() is not threading.main_thread():
            return old
        names = ["SIGINT", "SIGTERM"] + (["SIGBREAK"] if WINDOWS else [])
        for name in names:
            signum = getattr(signal, name)
            old[signum] = signal.signal(signum, self._on_signal)
        return old

    def _on_signal(self, signum, frame) -> None:
        if self.ending:
            return  # a second interrupt, after the first was raised or during the ending: ignored (S67)
        self.ending = True  # set before the raise, so no interrupt lands between it and the ending (S67)
        if signum == signal.SIGINT:
            raise KeyboardInterrupt
        raise Interrupted(signal.Signals(signum).name)

    # -- the one-shot commands (S45) --

    def _make_job(self) -> None:
        try:
            if self.hooks.fail_job:
                raise OSError("the self-test refused the job")
            self.job = Job(self.hooks) if WINDOWS else StandInJob(self.hooks)
        except OSError:
            self.job, self.job_failed = None, True

    def _start(self, args: list[str], stdin) -> subprocess.Popen:
        cmd = [str(self.gobble), *args]
        if self.hooks.root is not None:
            cmd = [sys.executable, *cmd]  # the self-test's fake gobble is a Python script (S69)
        kw = dict(stdin=stdin, stdout=subprocess.PIPE, stderr=subprocess.PIPE, cwd=self.tmp, env=self.env)
        try:
            if self.hooks.spawn is not None:
                self.hooks.spawn(args)
            proc = _start_windows(cmd, **kw) if WINDOWS else _start_posix(cmd, **kw)
        except OSError as e:
            raise Inconclusive(f"gobble {args[0]} could not start ({type(e).__name__})") from None
        self.live.append(proc)
        if self.job is not None:
            try:
                self.job.assign(proc)  # before any byte is sent, so no descendant exists yet to escape it (S72)
            except OSError:
                self.job_failed = True
        return proc

    def _oneshot(self, args: list[str]) -> bytes:
        proc = self._start(args, stdin=subprocess.DEVNULL)  # never the owner's console (S77)
        out, err = Drain(proc.stdout, OUTPUT_CAP), Drain(proc.stderr, STDERR_CAP)
        if not wait_proc(proc, self.bounds.command):
            self._end_tree(proc)
            raise Inconclusive(f"gobble {' '.join(args)} did not end within {self.bounds.command:g} s")
        out.join(self.bounds.command)
        err.join(self.bounds.command)
        self._end_tree(proc)
        if proc.returncode != 0:
            raise Inconclusive(f"gobble {' '.join(args)} exited {proc.returncode}")
        return bytes(out.data)

    def _json(self, args: list[str]):
        try:
            return json.loads(self._oneshot(args).decode("utf-8"))
        except (UnicodeDecodeError, ValueError):
            raise Inconclusive(f"gobble {' '.join(args)} printed no JSON") from None

    def _listed(self, text: bytes) -> list[str]:
        """S46: openai's model ids from models list's rows, under F26's header."""
        lines, rest = split_lines(text + b"\n")
        rows = [CELLS.split(line.strip(" ")) for line in lines if line.strip()]
        if not rows or rows[0] != HEADER:
            raise Inconclusive("models list's header is not the one this script reads")
        return [r[1] for r in rows[1:] if len(r) > 1 and r[0] == "openai"]

    def _check(self) -> None:
        words = _row(self._json(["providers", "--json"]), "id", "openai").get("credential", "")
        self.result["credential"] = words if isinstance(words, str) else ""
        if not isinstance(words, str) or not words.startswith(SIGN_IN):
            self.fill("not run", "openai's credential is not a plan sign-in")
            return
        auth = self._json(["auth", "status", "--json"])
        small = self._json(["config", "get", "smallModel", "--json"])
        paths = self._json(["config", "path", "--json"])
        state = paths.get("state") if isinstance(paths, dict) else None
        if not isinstance(state, str) or not state:
            raise Inconclusive("config path --json named no state directory")
        self.log = LogWindow(Path(state) / "logs" / "gobble.log", self.hooks.zero_identity, self.hooks.log_fault)
        self.log.open()
        checked = _row(self._json(["providers", "--check", "--json"]), "id", "openai")
        ids = self._listed(self._oneshot(["models", "list", "--provider", "openai"]))
        self.log.read()
        self._judge_listing(checked, ids)
        if self.verdicts["listing"] != "pass":
            self.fill("not run", "the listing did not pass")
            return
        rule = self._eligibility(auth, small, ids)
        self._session(ids[0], rule)

    def _judge_listing(self, row: dict, ids: list[str]) -> None:
        """S25 as S58 leaves it: openai's state live, no listing failure record for openai, and openai's rows."""
        failures = [r for r in self.log.records
                    if str(r.get("msg", "")).startswith(LISTING_FAILED) and r.get("provider") == "openai"]
        self.result["listing"] = {"state": _word(row.get("state")) or "", "reason": _word(row.get("reason")) or "",
                                  "rows": len(ids), "ids": [i for i in ids if _word(i)],
                                  "failureRecord": bool(failures)}
        self.log_based.add("listing")
        problems = []
        if row.get("state") != "live":
            problems.append("openai's listing state is not live")
        if failures:
            problems.append("the log has a model listing failed record for openai")
        if not ids:
            problems.append("models list shows no openai row")
        self.give("listing", "fail" if problems else "pass", "; ".join(problems))

    def _eligibility(self, auth, small, ids: list[str]) -> tuple[str, str] | None:
        """S26, F17: the title is judged only when smallModel names openai, the background consent is granted,
        and the small model is listed."""
        value = small if isinstance(small, str) else ""
        provider, _, model = value.partition("/")
        row = _row(auth.get("providers") if isinstance(auth, dict) else None, "provider", "openai")
        consents = row.get("consents") if isinstance(row.get("consents"), dict) else {}
        consent = consents.get(CONSENT) == "granted"
        listed = model in ids
        eligible = provider == "openai" and consent and listed
        self.result["title"] = {"smallModel": _word(value) or "", "consent": consent, "listed": listed,
                                "eligible": eligible}
        return (provider, model) if eligible else None

    # -- the session (S59 to S66) --

    def _session(self, model: str, rule: tuple[str, str] | None) -> None:
        self.result["prompt"] = {"model": model}
        self.acp = self._start(["acp", "--model", "openai/" + model], stdin=subprocess.PIPE)
        c = self.client = Client(self.acp)
        c.start_tail(self.log, self.bounds.tail)
        init = c.request("initialize", {"protocolVersion": 1, "clientCapabilities": {
            "fs": {"readTextFile": False, "writeTextFile": False}, "terminal": False}}, self.bounds.initialize)
        self._refused(init, "initialize")
        result = init.get("result") if isinstance(init.get("result"), dict) else {}
        if result.get("protocolVersion") != 1:
            raise Inconclusive("initialize answered a protocolVersion other than 1")
        caps = result.get("agentCapabilities") if isinstance(result.get("agentCapabilities"), dict) else {}
        session_caps = caps.get("sessionCapabilities") if isinstance(caps.get("sessionCapabilities"), dict) else {}
        self.close_advertised = isinstance(session_caps.get("close"), dict)
        new = c.request("session/new", {"cwd": str(self.tmp), "mcpServers": []}, self.bounds.new)
        self._refused(new, "session/new")
        sid = (new.get("result") or {}).get("sessionId") if isinstance(new.get("result"), dict) else None
        if not isinstance(sid, str) or not sid:
            raise Inconclusive("session/new answered no sessionId")
        c.session, c.title_rule = sid, rule
        c.prompt_sent = c.prompting = True
        answer = c.request("session/prompt", {"sessionId": sid, "prompt": [{"type": "text", "text": PROMPT_TEXT}]},
                           self.bounds.prompt)
        c.prompting = False
        self._judge_quota(answer, sid, model)
        if rule is None:
            self.give("title", "not eligible", "smallModel, the background consent or the listing rule it out")
            return
        if c.title_event is None:
            if self.hooks.interrupt_in_title_wait:
                threading.Timer(0.2, _thread.interrupt_main).start()
            c.pump(lambda: c.title_event is not None, self.bounds.title, "the title", timeout_ok=True)
        self._judge_title(answer)

    @staticmethod
    def _refused(answer: dict, method: str) -> None:
        """S66: an error answer to initialize or session/new, named by its code alone."""
        if "error" in answer:
            err = answer["error"] if isinstance(answer["error"], dict) else {}
            code = err.get("code") if type(err.get("code")) is int else "none"
            raise Inconclusive(f"{method} answered an error, code {code}")

    def _judge_quota(self, answer: dict, sid: str, model: str) -> None:
        """S62, S64, S51: the refusal read from the wire and from the prompt's call record."""
        c, p = self.client, self.result["prompt"]
        c.pull(self.log)  # the prompt's record is written before its answer; a title record read here is queued too
        self.log_based.add("quota")
        records = [r for r in self.log.records if r.get("msg") == "model call" and r.get("session") == sid
                   and r.get("provider") == "openai" and r.get("model") == model and r.get("background") is False]
        p["records"] = len(records)
        if "result" in answer:
            p["answered"] = True
            if any(r.get("outcome") == "error" for r in records):
                self.give("quota", "inconclusive", "the prompt was answered, but a call record for it failed")
            else:
                self.give("quota", "not reached", "the plan answered the prompt")
            return
        err = answer.get("error") if isinstance(answer.get("error"), dict) else {}
        data = err.get("data") if isinstance(err.get("data"), dict) else {}
        attempts = data.get("attempts") if type(data.get("attempts")) is int else None
        p.update(answered=False, kind=_word(data.get("kind")), limit=_word(data.get("limit")),
                 code=_word(data.get("code")), attempts=attempts, noteSet=bool(data.get("outputLimitNote")),
                 actionWords=ACTION_WORDS in str(err.get("message", "")), retryNotices=c.retry_notices)
        if len(records) > 1:
            self.give("quota", "inconclusive", "more than one call record matches the prompt")
            return
        if not records:
            self.give("quota", "inconclusive", "the log has no call record for the prompt")
            return
        rec = records[0]
        retries = rec.get("retries", 0)  # a call refused before the network records none: it made no retry
        p.update(recordKind=_word(rec.get("kind")), recordRetries=retries if type(retries) is int else None)
        problems = []
        if data.get("kind") != "quota":
            problems.append("the error's kind is not quota")
        if data.get("limit") != "plan":
            problems.append("the error's limit is not plan")
        if data.get("attempts") not in (None, 1):
            problems.append("the error counts more than one attempt")
        if p["noteSet"]:
            problems.append("the error carries an output-limit note")
        if not p["actionWords"]:
            problems.append("the error's message has no action words")
        if rec.get("kind") != "quota":
            problems.append("the call record's kind is not quota")
        if retries != 0:
            problems.append("the call record's retries is not 0")
        if c.retry_notices:
            problems.append("a _gobble/retry notice came for the prompt")
        self.give("quota", "fail" if problems else "pass", "; ".join(problems))

    def _judge_title(self, answer: dict) -> None:
        """S63: the first title event, against whether the plan refused the prompt."""
        c, t = self.client, self.result["title"]
        t["cancelledRecords"], t["doneRecords"] = c.cancelled_titles, c.done_titles
        event = c.title_event
        refused = "result" not in answer
        if event is None:
            self.log_based.add("title")
            if refused and c.done_titles:
                # the plan is spent and the title's call only ever logged `done`: it succeeded after a retry, which
                # the refusal S63 looks for contradicts, so nothing can be judged (owner, 2026-12-22)
                self.give("title", "inconclusive", f"the title's call only succeeded, after a retry, and no refusal "
                          f"came within {self.bounds.title:g} s")
            else:
                self.give("title", "fail", f"no title answer within {self.bounds.title:g} s")
        elif event[0] == "rolled":
            self.log_based.add("title")
        elif event[0] == "not-named":
            self.log_based.add("title")
            self.give("title", "inconclusive", "the title was not named")
        elif event[0] == "update":
            t["source"] = "update"
            if refused:
                self.give("title", "inconclusive", "the title was answered while the prompt was refused")
            else:
                self.give("title", "not reached", "the plan answered the title")
        else:
            self.log_based.add("title")
            rec = event[1]
            retries = rec.get("retries", 0)
            t.update(source="record", kind=_word(rec.get("kind")), retries=retries if type(retries) is int else None)
            if not refused:
                self.give("title", "fail", f"the title's call failed while the prompt was answered: {t['kind']}")
            elif rec.get("kind") == "quota" and retries == 0:
                self.give("title", "pass")
            else:
                self.give("title", "fail", f"the title's call: kind {t['kind']}, retries {t['retries']}")

    # -- the ending: one path for every exit (S67, S72, S73) --

    def _end(self) -> None:
        self._end_session()
        for proc in list(self.live):
            self._end_tree(proc)
        if self.job is not None:
            self.job.end(self.bounds.job)
            self.job = None
        if self.tree_failed:
            self.fill("inconclusive", "tree not ended")
        if self.tmp is not None:
            self._remove_tmp()  # last, after the tree and the job are gone

    def _remove_tmp(self) -> None:
        """S72: on Windows a process the job ended releases the directory a moment later (its count reads 0 first), so
        a removal that fails is tried again, for the job's bound; one that still fails is `tempDirKept`, never an error.
        The job's wait and this retry each have the bound, so the job's wait and the removal's retry together can take
        twice it (S72)."""
        if self.hooks.job_trace is not None:
            with open(self.hooks.job_trace, "a", encoding="utf-8") as f:
                f.write(f"{time.monotonic():.3f} remove\n")
        deadline = time.monotonic() + (self.bounds.job if WINDOWS else 0.0)
        while True:
            try:
                shutil.rmtree(self.tmp)
                return
            except FileNotFoundError:
                if not self.tmp.exists():
                    return
            except OSError:
                pass
            if time.monotonic() >= deadline:
                self.result["tempDirKept"] = True
                return
            time.sleep(0.1)

    def _end_session(self) -> None:
        proc, c = self.acp, self.client
        if proc is None:
            return
        try:
            if c is not None and c.session and self.close_advertised and not c.eof and proc.poll() is None:
                c.request("session/close", {"sessionId": c.session}, self.bounds.close, eof_ok=True)
        except Inconclusive:
            pass
        with contextlib.suppress(OSError, ValueError):
            proc.stdin.close()
        wait_proc(proc, self.bounds.exit)
        self._end_tree(proc)
        if c is not None:
            c.stop()

    def _end_tree(self, proc: subprocess.Popen) -> None:
        if WINDOWS:
            self._end_tree_windows(proc)
        else:
            self._end_tree_posix(proc)
        if proc in self.live:
            self.live.remove(proc)

    def _end_tree_posix(self, proc: subprocess.Popen) -> None:
        """S67: a snapshot of the leader's descendants; SIGTERM to the leader alone, so gobble's own ladder ends its
        MCP servers and tool runs (F36); then SIGKILL to its group; then each other group the snapshot found."""
        if proc.poll() is not None:
            return
        groups = _descendant_groups(proc.pid)
        with contextlib.suppress(ProcessLookupError):
            os.kill(proc.pid, signal.SIGTERM)
        wait_proc(proc, self.bounds.leader)
        with contextlib.suppress(ProcessLookupError, PermissionError):
            os.killpg(proc.pid, signal.SIGKILL)
        proc.wait()
        for pgid in groups:
            _end_group(pgid, self.bounds.group)
        self.tree_cleanup = self.tree_cleanup or "group"

    def _end_tree_windows(self, proc: subprocess.Popen) -> None:
        """S72: TerminateProcess (no SIGTERM and no ladder, F39), then the job ends the rest; with no job,
        taskkill /T /F."""
        if proc.poll() is not None:
            return
        if self.job_failed:
            self.tree_cleanup = "taskkill"
            try:
                rc = subprocess.run(["taskkill", "/T", "/F", "/PID", str(proc.pid)], stdin=subprocess.DEVNULL,
                                    stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL, timeout=30,
                                    check=False).returncode
            except (OSError, subprocess.TimeoutExpired):
                rc = -1
            if not wait_proc(proc, self.bounds.leader) and rc != 0:
                self.tree_failed = True
            return
        proc.terminate()
        wait_proc(proc, self.bounds.leader)
        self.tree_cleanup = self.tree_cleanup or "job"

    # -- the result --

    def _final(self) -> None:
        if self.log is not None:
            self.log.closing = True
            unread = ""
            try:
                self.log.read()
            except Exception as e:  # the last read failed: no roll can be ruled out (S48, S53)
                unread = f"the log could not be read at the end ({type(e).__name__}); run again"
            if self.log.rolled or unread:
                for name in sorted(self.log_based):  # every log-based verdict (S48)
                    self.verdicts[name] = "inconclusive"
                    self.reasons[name] = unread or "the log rolled during the run; run again"
        self.fill("inconclusive", "not judged")

    def _write(self, code: int) -> None:
        c = self.client
        self.result.update(verdicts=dict(self.verdicts), reasons=dict(self.reasons), exit=code,
                           treeCleanup=self.tree_cleanup)
        if self.log is not None:
            self.result["log"] = {"records": len(self.log.records), "skippedLines": self.log.skipped,
                                  "rolled": self.log.rolled, "identityUnavailable": self.log.identity_unavailable}
        if c is not None:
            self.result["acp"] = {"agentRequests": c.agent_requests, "droppedAnswers": c.dropped_answers,
                                  "droppedNotifications": c.dropped_notifications}
        self.out.parent.mkdir(parents=True, exist_ok=True)
        self.out.write_bytes((json.dumps(self.result, indent=2, sort_keys=True) + "\n").encode("utf-8"))

    def _print(self) -> None:
        shown = self.out
        with contextlib.suppress(ValueError):
            shown = self.out.relative_to(Path.cwd())
        print(f"result: {shown}")
        for name in VERDICTS:
            print(f"{name}: {self.verdicts[name]}")


def main(argv: list[str] | None = None, *, hooks: Hooks | None = None) -> int:
    hooks = hooks or Hooks()
    if (hooks.version or tuple(sys.version_info[:2])) < MIN_PYTHON:
        print("check_plan_session.py needs Python 3.12 or later")
        return 2
    parser = argparse.ArgumentParser(prog="check_plan_session.py", description=__doc__.splitlines()[0])
    parser.add_argument("--gobble", help="gobble's binary (default bin/gobble, bin\\gobble.exe on Windows)")
    parser.add_argument("--out", help="the result file (default tmp/live-0085/plan-session.json)")
    parser.add_argument("--self-test", action="store_true", help="test the script against a fake gobble")
    try:
        args = parser.parse_args(argv)
    except SystemExit as e:
        return 0 if e.code == 0 else 2
    if args.self_test:
        if args.gobble or args.out:
            print("--self-test takes no other flag")
            return 2
        return self_test()
    gobble = resolve_gobble(args.gobble).absolute()
    if hooks.root is not None and not inside(gobble, hooks.root):
        print("not the fake: the self-test refuses " + gobble.name)
        return 2
    if not gobble.is_file():
        print(f"gobble not found: {gobble}")
        return 2
    out = Path(args.out).absolute() if args.out else DEFAULT_OUT
    return Check(gobble, out, hooks).run()


# --- self-test ----------------------------------------------------------------------------------------------------

SCRIPT = Path(os.path.abspath(__file__))
MARKER = "MARKER-0085-7f3a9c"
KEY_VALUE = "sk-0085-fake-key-value"
SID = "sess-0085"
PLAN_MODEL = "gpt-6.2-sol"
SMALL = "gpt-mini"
SELFTEST_BOUNDS = Bounds(command=8, initialize=8, new=8, prompt=3, title=2, close=3, exit=2, leader=1, group=0.5,
                         tail=0.05)
CASE_BOUND = 45.0
ALL = ("darwin", "linux", "windows")
POSIX = ("darwin", "linux")
WIN = ("windows",)
ORDER = [["providers", "--json"], ["auth", "status", "--json"], ["config", "get", "smallModel", "--json"],
         ["config", "path", "--json"], ["providers", "--check", "--json"], ["models", "list", "--provider", "openai"],
         ["acp", "--model", "openai/" + PLAN_MODEL]]
PROMPT_RECORD = {"time": "2026-12-22T10:00:00Z", "level": "INFO", "msg": "model call", "session": "$SID",
                 "provider": "openai", "model": "$MODEL", "background": False, "retries": 0, "outcome": "error",
                 "kind": "quota", "status": 0, "code": "subscription_sharing_usage_limit_exceeded"}
TITLE_RECORD = dict(PROMPT_RECORD, background=True, model=SMALL)
DONE_TITLE_RECORD = {k: v for k, v in TITLE_RECORD.items() if k not in ("kind", "status", "code")}
DONE_TITLE_RECORD.update(outcome="done", retries=1, retry_kinds=["unavailable"], stop="stop")  # a call that succeeded
LISTING_RECORD = {"time": "2026-12-22T10:00:00Z", "level": "WARN", "msg": "model listing failed (HTTP 503); no models "
                  "offered", "provider": "openai", "kind": "unavailable"}
NOT_NAMED_RECORD = {"time": "2026-12-22T10:00:00Z", "level": "WARN", "msg": NOT_NAMED, "session": "$SID",
                    "error": "llm: quota " + MARKER}
QUOTA_ERROR = {"code": -32603, "message": "Internal error: " + ACTION_WORDS + ": gobble auth login openai --method "
               "api-key", "data": {"kind": "quota", "limit": "plan", "code": "subscription_sharing_usage_limit_exceeded",
                                   "attempts": 1, "error": "llm: quota " + MARKER, "providerMessage": MARKER,
                                   "provider": "openai", "sessionId": "$SID"}}
BOOT = ("import importlib.util, sys\n"
        "spec = importlib.util.spec_from_file_location('check_plan_session', sys.argv[1])\n"
        "m = importlib.util.module_from_spec(spec)\n"
        "sys.modules['check_plan_session'] = m\n"
        "spec.loader.exec_module(m)\n"
        "sys.exit(m.main(sys.argv[3:], hooks=m.Hooks.from_json(sys.argv[2])))\n")

# The fake gobble: canned one-shot outputs, a canned log, and in `acp` mode a JSON-RPC agent that answers from its
# scenario. It records each argument list, each ACP message, and the raw bytes it was sent.
FAKE = r'''
import json, os, signal, subprocess, sys, threading, time
from pathlib import Path

HERE = Path(__file__).resolve().parent
SC = json.loads((HERE / "scenario.json").read_text(encoding="utf-8"))
WIN = sys.platform == "win32"
ARGS = sys.argv[1:]
NOTE_LOCK, LOG_LOCK, OUT_LOCK = threading.Lock(), threading.Lock(), threading.Lock()
GRAND = (
    "import os, signal, sys, time\n"
    "if sys.argv[2] == 'own' and hasattr(os, 'setpgid'):\n"
    "    os.setpgid(0, 0)\n"
    "for name in ('SIGTERM', 'SIGBREAK', 'SIGINT'):\n"
    "    if hasattr(signal, name):\n"
    "        signal.signal(getattr(signal, name), signal.SIG_IGN)\n"
    "open(sys.argv[1] + '.tmp', 'w').write(str(os.getpid()))\n"
    "os.replace(sys.argv[1] + '.tmp', sys.argv[1])\n"
    "while True:\n"
    "    time.sleep(0.2)\n"
)


def note(obj):
    obj["t"] = time.time()
    with NOTE_LOCK:
        with open(HERE / "calls.jsonl", "a", encoding="utf-8") as f:
            f.write(json.dumps(obj) + "\n")


def fill(value, sid, model):
    if isinstance(value, str):
        return value.replace("$SID", sid).replace("$MODEL", model)
    if isinstance(value, list):
        return [fill(v, sid, model) for v in value]
    if isinstance(value, dict):
        return {k: fill(v, sid, model) for k, v in value.items()}
    return value


def log_path():
    return Path(SC["state"]) / "logs" / "gobble.log"


def write_log(lines, sid="", model=""):
    if not lines:
        return  # an absent log stays absent until a record is written (S48)
    path = log_path()
    path.parent.mkdir(parents=True, exist_ok=True)
    end = b"\r\n" if SC.get("crlf_log") else b"\n"
    with LOG_LOCK:
        with open(path, "ab") as f:
            for line in lines:
                text = line if isinstance(line, str) else json.dumps(fill(line, sid, model))
                f.write(text.encode("utf-8") + end)


LAST_OS_ERROR: dict = {}  # the last OSError retrying() met: for a diagnostic note, never an assertion


def retrying(fn):
    for _ in range(40):
        try:
            fn()
            return True
        except OSError as e:
            LAST_OS_ERROR.update(winerror=getattr(e, "winerror", None), errno=e.errno)
            time.sleep(0.05)
    return False


def roll(pad):
    """A roll with no gap: the old file linked aside, then a larger new file put in its place."""
    path = log_path()
    new = path.with_name("gobble.new")
    with open(new, "wb") as f:
        for i in range(pad):
            f.write(json.dumps({"level": "INFO", "msg": "padding", "n": i, "pad": "x" * 64}).encode() + b"\n")
    with LOG_LOCK:
        ok = retrying(lambda: os.link(path, path.with_name("gobble-1.log"))) and retrying(lambda: os.replace(new, path))
    note({"event": "roll", "ok": ok})


def endless():
    while True:
        time.sleep(0.2)


def start_tree():
    flags = {"creationflags": subprocess.CREATE_NEW_PROCESS_GROUP} if WIN else {}
    files = [HERE / "grand.pid"]
    quiet = dict(stdin=subprocess.DEVNULL, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    subprocess.Popen([sys.executable, "-c", GRAND, str(files[0]), "own"], **quiet, **flags)
    if not WIN:
        files.append(HERE / "mate.pid")
        subprocess.Popen([sys.executable, "-c", GRAND, str(files[1]), "mate"], **quiet)
    deadline = time.monotonic() + 10
    while time.monotonic() < deadline and not all(f.exists() for f in files):
        time.sleep(0.02)


def oneshot():
    key = " ".join(ARGS)
    note({"argv": ARGS, "home": os.environ.get("GOBBLE_HOME", ""), "cwd": os.getcwd(),
          "keyEnv": "OPENAI_API_KEY" in os.environ})
    sys.stderr.buffer.write(SC.get("stderr", "").encode("utf-8"))
    sys.stderr.buffer.flush()
    if SC.get("stdin_read"):
        sys.stdin.buffer.read()
        note({"stdinRead": key})
    time.sleep(SC.get("sleep", {}).get(key, 0))
    write_log(SC.get("log_on", {}).get(key, []))
    sys.stdout.buffer.write(SC["outputs"].get(key, "").encode("utf-8"))
    sys.stdout.buffer.flush()
    sys.exit(SC.get("exits", {}).get(key, 0))


def acp():
    a = SC["acp"]
    note({"argv": ARGS, "home": os.environ.get("GOBBLE_HOME", ""), "cwd": os.getcwd(),
          "keyEnv": "OPENAI_API_KEY" in os.environ})
    sys.stderr.buffer.write(SC.get("stderr", "").encode("utf-8"))
    sys.stderr.buffer.flush()
    (HERE / "fake.pid").write_text(str(os.getpid()))
    if a.get("ignore_term") and not WIN:
        signal.signal(signal.SIGTERM, signal.SIG_IGN)
    if a.get("sigbreak_marker") and WIN:
        signal.signal(signal.SIGBREAK, lambda *_: (HERE / "sigbreak.marker").write_text("x"))
    end = b"\r\n" if a.get("crlf") else b"\n"
    sid = a.get("session_id", "sess-0085")
    model = ARGS[2].split("/", 1)[1] if len(ARGS) > 2 and "/" in ARGS[2] else ""
    out = sys.stdout.buffer
    closed = threading.Event()
    replies = {}
    cv = threading.Condition()
    threads = []

    def send(obj):
        with OUT_LOCK:
            out.write(json.dumps(obj).encode("utf-8") + end)
            out.flush()

    def step(s):
        if "log" in s:
            write_log(s["log"], sid, model)
        elif "notify" in s:
            send({"jsonrpc": "2.0", "method": s["notify"], "params": fill(s.get("params", {}), sid, model)})
        elif "title_update" in s:
            send({"jsonrpc": "2.0", "method": "session/update", "params": {"sessionId": s.get("session", sid),
                  "update": {"sessionUpdate": "session_info_update", "title": s["title_update"]}}})
            note({"event": "title_update"})
        elif "request" in s:
            send({"jsonrpc": "2.0", "id": s["id"], "method": s["request"], "params": s.get("params", {})})
            key = json.dumps(s["id"])
            with cv:
                cv.wait_for(lambda: key in replies, timeout=10)
        elif "junk" in s:
            with OUT_LOCK:
                out.write(s["junk"].encode("utf-8") + end)
                out.flush()
        elif "exit" in s:
            note({"event": "exit"})
            os._exit(s["exit"])
        elif "delay" in s:
            closed.wait(s["delay"])
        elif "title_log" in s:
            rec = dict(s["title_log"])
            if closed.is_set():
                rec["outcome"] = "cancelled"
                rec.pop("kind", None)
            write_log([rec], sid, model)
            note({"event": "title_record", "outcome": rec.get("outcome")})
        elif "rename_log" in s:
            ok = retrying(lambda: os.replace(log_path(), log_path().with_name("gobble-1.log")))
            note({"event": "rename", "ok": ok, **({} if ok else {"last_error": dict(LAST_OS_ERROR)})})
        elif "roll" in s:
            roll(s["roll"])

    def prompt(pid):
        for s in a.get("before_answer", []):
            step(s)
        ans = a.get("answer")
        if ans is None:
            note({"event": "unanswered"})
            return
        msg = {"jsonrpc": "2.0", "id": pid}
        msg.update(fill(ans, sid, model))
        send(msg)
        note({"event": "answered"})
        (HERE / "answered.marker").write_text("x")
        for s in a.get("after_answer", []):
            step(s)

    raw = open(HERE / "acp-in.bin", "ab")
    for line in iter(sys.stdin.buffer.readline, b""):
        raw.write(line)
        raw.flush()
        try:
            msg = json.loads(line)
        except ValueError:
            note({"event": "bad-line"})
            continue
        if "method" not in msg:
            note({"reply": msg})
            with cv:
                replies[json.dumps(msg.get("id"))] = msg
                cv.notify_all()
            continue
        m = msg["method"]
        note({"method": m, "params": msg.get("params"), "id": msg.get("id")})
        if m == "initialize":
            if a.get("init_error"):
                send({"jsonrpc": "2.0", "id": msg["id"], "error": a["init_error"]})
                continue
            caps = {"loadSession": True, "sessionCapabilities": {"list": {}}}
            if a.get("close", True):
                caps["sessionCapabilities"]["close"] = {}
            send({"jsonrpc": "2.0", "id": msg["id"], "result": {"protocolVersion": a.get("protocolVersion", 1),
                  "agentCapabilities": caps, "agentInfo": {"name": "gobble"}}})
        elif m == "session/new":
            if a.get("new_error"):
                send({"jsonrpc": "2.0", "id": msg["id"], "error": a["new_error"]})
                continue
            if a.get("tree"):
                start_tree()
            send({"jsonrpc": "2.0", "id": msg["id"], "result": {"sessionId": sid}})
        elif m == "session/prompt":
            t = threading.Thread(target=prompt, args=(msg["id"],), daemon=True)
            threads.append(t)
            t.start()
        elif m == "session/close":
            closed.set()
            send({"jsonrpc": "2.0", "id": msg["id"], "result": {}})
        else:
            send({"jsonrpc": "2.0", "id": msg["id"], "error": {"code": -32601, "message": "Method not found"}})
    note({"event": "eof"})
    if a.get("ignore_eof"):
        endless()
    closed.set()
    for t in threads:
        t.join(5)


if ARGS[:1] == ["acp"]:
    acp()
else:
    oneshot()
'''


class CaseFailed(Exception):
    pass


@dataclass
class Case:
    name: str
    fn: Callable
    platforms: tuple[str, ...] = ALL
    inline: bool = False


@dataclass
class Outcome:
    rc: int | None
    output: str
    result: dict | None
    text: str
    calls: list[dict]
    run_dir: Path

    def argvs(self) -> list[list[str]]:
        return [c["argv"] for c in self.calls if "argv" in c]

    def methods(self) -> list[str]:
        return [c["method"] for c in self.calls if "method" in c]

    def index(self, pred: Callable[[dict], bool]) -> int:
        return next((i for i, c in enumerate(self.calls) if pred(c)), -1)


def table(ids: list[str], crlf: bool = False, header: list[str] | None = None) -> str:
    rows = [header or HEADER] + [["openai", i, "272,000", "128,000", "low, high", "yes"] for i in ids]
    rows.append(["claude", "claude-x", "200,000", "64,000", "yes", "yes"])
    widths = [max(len(r[i]) for r in rows) for i in range(len(rows[0]))]
    end = "\r\n" if crlf else "\n"
    return "".join("  ".join(c.ljust(w) for c, w in zip(r, widths)).rstrip(" ") + end for r in rows)


def base_scenario(state: Path) -> dict:
    """A plan sign-in with its limit spent, an eligible title, and markers where nothing may be copied from."""
    openai = {"id": "openai", "name": "OpenAI " + MARKER, "credential": SIGN_IN + ", expires in 9 days",
              "signIn": "API key; Sign in with your ChatGPT plan " + MARKER}
    claude = {"id": "claude", "name": "Claude", "credential": "none - gobble auth login claude", "signIn": "API key"}
    auth = {"providers": [{"provider": "openai", "source": "auth.json", "authType": "oauth", "usable": True,
                           "expires": MARKER, "sessionKind": "chatgpt_plan", "consents": {CONSENT: "granted"}}]}
    dirs = {"config": str(state.parent / "config"), "data": str(state.parent / "data"), "state": str(state),
            "cache": str(state.parent / "cache"), "settings": str(state.parent / "config" / "settings.yaml"),
            "project": ""}
    other = {"time": "2026-12-22T10:00:00Z", "level": "INFO", "msg": "model listing failed (HTTP 401)",
             "provider": "claude", "kind": "auth", "error": MARKER}
    return {
        "state": str(state),
        "stderr": "Warning: " + MARKER + "\n",
        "outputs": {
            "providers --json": json.dumps([claude, openai], indent=2) + "\n",
            "auth status --json": json.dumps(auth, indent=2) + "\n",
            "config get smallModel --json": json.dumps("openai/" + SMALL) + "\n",
            "config path --json": json.dumps(dirs) + "\n",
            "providers --check --json": json.dumps([dict(claude, state="no credential"),
                                                    dict(openai, state="live")], indent=2) + "\n",
            "models list --provider openai": table([PLAN_MODEL, SMALL]),
        },
        "log_on": {"providers --check --json": [other]},
        "prelog": [dict(PROMPT_RECORD, session=SID, model=PLAN_MODEL),
                   dict(LISTING_RECORD, msg="model listing failed (offline); no models offered")],
        "acp": {"session_id": SID, "before_answer": [{"log": [PROMPT_RECORD]}], "answer": {"error": QUOTA_ERROR},
                "after_answer": [{"delay": 0.2}, {"title_log": TITLE_RECORD}]},
    }


def unspent(sc: dict) -> dict:
    sc["acp"].update(before_answer=[], answer={"result": {"stopReason": "end_turn"}},
                     after_answer=[{"delay": 0.2}, {"title_update": "A greeting"}])
    return sc


def tree(sc: dict) -> dict:
    """The fake leaves a grandchild in a group of its own and ignores the end of its standard input."""
    sc["acp"].update(tree=True, ignore_eof=True, ignore_term=True)
    return sc


def wait_for(path: Path, timeout: float) -> bool:
    deadline = time.monotonic() + timeout
    while time.monotonic() < deadline:
        if path.exists():
            return True
        time.sleep(0.02)
    return False


def _alive(pid: int) -> bool:
    if WINDOWS:
        out = subprocess.run(["tasklist", "/FI", f"PID eq {pid}", "/NH"], stdin=subprocess.DEVNULL,
                             capture_output=True, check=False).stdout.decode("ascii", "replace")
        return str(pid) in out.split()
    try:
        os.kill(pid, 0)
    except ProcessLookupError:
        return False
    except PermissionError:
        return True
    return True


def _gone(pids: list[int], timeout: float, group: bool = False) -> list[int]:
    """The pids (process groups, with group) still there after timeout."""
    deadline = time.monotonic() + timeout
    while True:
        left = [p for p in pids if (_group_alive(p) if group else _alive(p))]
        if not left or time.monotonic() >= deadline:
            return left
        time.sleep(0.05)


class T:
    """One case: its directory, a run per scenario, and the checks."""

    def __init__(self, name: str, root: Path):
        self.name, self.root, self.n = name, root, 0
        self.rd = root

    def check(self, cond: bool, why: str) -> None:
        if not cond:
            raise CaseFailed(why)

    def scenario(self, state: Path | None = None) -> dict:
        self.n += 1
        self.rd = self.root / f"r{self.n}"
        (self.rd / "fake").mkdir(parents=True)
        return base_scenario(state or self.rd / "state")

    def pids(self) -> dict[str, int]:
        out = {}
        for name in ("fake", "grand", "mate"):
            p = self.rd / "fake" / f"{name}.pid"
            with contextlib.suppress(OSError, ValueError):
                out[name] = int(p.read_text())
        return out

    def run(self, sc: dict, *, hooks: dict | None = None, env: dict | None = None, stdin_pipe: bool = False,
            during: Callable | None = None, gobble: str | None = None, bounds: dict | None = None) -> Outcome:
        fake = self.rd / "fake" / "gobble.py"
        fake.write_text(FAKE, encoding="utf-8")
        (self.rd / "fake" / "scenario.json").write_text(json.dumps(sc), encoding="utf-8")
        if sc.get("prelog"):
            log = Path(sc["state"]) / "logs" / "gobble.log"
            log.parent.mkdir(parents=True, exist_ok=True)
            log.write_bytes("".join(json.dumps(r) + "\n" for r in sc["prelog"]).encode("utf-8"))
        out = self.rd / "out" / "result.json"
        h = {"root": str(self.root), "bounds": dict(asdict(SELFTEST_BOUNDS), **(bounds or {}))}
        h.update(hooks or {})
        cmd = [sys.executable, "-c", BOOT, str(SCRIPT), json.dumps(h), "--gobble", gobble or str(fake), "--out",
               str(out)]
        child_env = {k: v for k, v in os.environ.items() if k not in ("OPENAI_API_KEY", "GOBBLE_HOME")}
        child_env.update(env or {})
        kw = {"creationflags": subprocess.CREATE_NEW_PROCESS_GROUP} if WINDOWS else {"start_new_session": True}
        log_file = self.rd / "script-out.txt"
        with open(log_file, "wb") as lf:
            p = subprocess.Popen(cmd, stdin=subprocess.PIPE if stdin_pipe else subprocess.DEVNULL, stdout=lf,
                                 stderr=subprocess.STDOUT, cwd=self.rd, env=child_env, **kw)
            try:
                if during is not None:
                    during(p)
                rc = p.wait(timeout=CASE_BOUND)
            except subprocess.TimeoutExpired:
                self._kill(p)
                rc = None
            finally:
                if p.stdin is not None:
                    with contextlib.suppress(OSError):
                        p.stdin.close()
        output = log_file.read_bytes().decode("utf-8", "replace")
        if "not the fake" in output:
            raise CaseFailed("not the fake")
        text = out.read_bytes().decode("utf-8") if out.exists() else ""
        result = json.loads(text) if text else None
        calls_file = self.rd / "fake" / "calls.jsonl"
        calls = [json.loads(line) for line in calls_file.read_text(encoding="utf-8").splitlines()
                 ] if calls_file.exists() else []
        if rc is None:
            raise CaseFailed(f"the script did not end within the self-test's own bound, {CASE_BOUND:g} s")
        return Outcome(rc, output, result, text, calls, self.rd)

    @staticmethod
    def _kill(p: subprocess.Popen) -> None:
        if WINDOWS:
            p.kill()
        else:
            with contextlib.suppress(OSError):
                os.killpg(p.pid, signal.SIGKILL)
        p.wait()

    def expect(self, o: Outcome, rc: int, **verdicts: str) -> None:
        if o.result is None:
            last = o.output.strip().splitlines()[-1:] or [""]
            raise CaseFailed(f"no result file; exit {o.rc}; output {last[0][:200]!r}")
        got, reasons = o.result.get("verdicts", {}), o.result.get("reasons", {})
        for name, want in verdicts.items():
            self.check(got.get(name) == want, f"{name} {got.get(name)!r} ({reasons.get(name, '')}), want {want!r}")
        self.check(o.rc == rc, f"exit {o.rc}, want {rc}")

    def cleanup(self) -> None:
        """Ends whatever a run left behind: a fake, its grandchild, its group mate."""
        for d in sorted(self.root.glob("r*")):
            for name in ("fake", "grand", "mate"):
                with contextlib.suppress(OSError, ValueError):
                    pid = int((d / "fake" / f"{name}.pid").read_text())
                    if WINDOWS:
                        subprocess.run(["taskkill", "/F", "/PID", str(pid)], stdin=subprocess.DEVNULL,
                                       capture_output=True, check=False)
                    else:
                        for kill in (os.killpg, os.kill):
                            with contextlib.suppress(OSError):
                                kill(pid, signal.SIGKILL)


def _inproc(argv: list[str], hooks: Hooks) -> tuple[int, str]:
    buf = io.StringIO()
    with contextlib.redirect_stdout(buf):
        rc = main(argv, hooks=hooks)
    return rc, buf.getvalue()


# -- the cases: one or more per row, as the PLAN's step 3.1 names them --

def case_plan(t: T) -> None:
    """S44 (a suffix after the words), S45's order and working directory, S58, S69's GOBBLE_HOME."""
    sc = t.scenario()
    sc["outputs"]["models list --provider openai"] = table([PLAN_MODEL, SMALL, "gpt-static-9"])
    o = t.run(sc)
    t.expect(o, 0, listing="pass", quota="pass", title="pass")
    t.check(o.result["listing"]["ids"] == [PLAN_MODEL, SMALL, "gpt-static-9"], f"ids {o.result['listing']['ids']}")
    t.check(o.argvs() == ORDER, f"commands {o.argvs()}")
    cwds = {c["cwd"] for c in o.calls if "argv" in c}
    t.check(len(cwds) == 1 and str(o.run_dir) not in cwds, f"working directories {sorted(cwds)}")
    t.check(not Path(next(iter(cwds))).exists(), "the run's temporary directory was not removed")
    homes = {c["home"] for c in o.calls if "argv" in c}
    t.check(len(homes) == 1 and inside(Path(next(iter(homes))) / "x", t.root), f"GOBBLE_HOME {sorted(homes)}")


def case_env_key_set(t: T) -> None:
    """S43: the variable's presence is recorded, never its value, and the run proceeds."""
    o = t.run(t.scenario(), env={"OPENAI_API_KEY": KEY_VALUE})
    t.expect(o, 0, listing="pass", quota="pass", title="pass")
    t.check(o.result.get("openaiKeyInEnv") is True, f"openaiKeyInEnv {o.result.get('openaiKeyInEnv')!r}")
    t.check(KEY_VALUE not in o.text and KEY_VALUE not in o.output, "the variable's value was written")


def case_env_key(t: T) -> None:
    """S44, S25: a credential that is not the plan sign-in: not run, its words recorded, nothing further run."""
    sc = t.scenario()
    rows = json.loads(sc["outputs"]["providers --json"])
    rows[1]["credential"] = "env: OPENAI_API_KEY"
    sc["outputs"]["providers --json"] = json.dumps(rows)
    o = t.run(sc)
    t.expect(o, 2, listing="not run", quota="not run", title="not run")
    t.check(o.result.get("credential") == "env: OPENAI_API_KEY", f"credential {o.result.get('credential')!r}")
    t.check(o.argvs() == ORDER[:1], f"commands after not run: {o.argvs()}")


def case_listing_fail(t: T) -> None:
    """S45, S25: a failed listing ends the run before the prompt; a failure record alone fails it too."""
    sc = t.scenario()
    rows = json.loads(sc["outputs"]["providers --check --json"])
    rows[1].update(state="no listing", reason="(HTTP 503)")
    sc["outputs"]["providers --check --json"] = json.dumps(rows)
    sc["log_on"]["models list --provider openai"] = [LISTING_RECORD]
    sc["outputs"]["models list --provider openai"] = table([])
    o = t.run(sc)
    t.expect(o, 1, listing="fail", quota="not run", title="not run")
    t.check(["acp", "--model", "openai/" + PLAN_MODEL] not in o.argvs(), "the prompt ran after a failed listing")
    sc = t.scenario()
    sc["log_on"]["models list --provider openai"] = [LISTING_RECORD]
    o = t.run(sc)
    t.expect(o, 1, listing="fail", quota="not run", title="not run")


def case_header_changed(t: T) -> None:
    """S46: a header row other than F26's is inconclusive."""
    sc = t.scenario()
    sc["outputs"]["models list --provider openai"] = table([PLAN_MODEL, SMALL],
                                                           header=["provider", "model", "window", "max-out",
                                                                   "thinking", "images"])
    o = t.run(sc)
    t.expect(o, 2, listing="inconclusive", quota="inconclusive", title="inconclusive")


def case_log_rolled(t: T) -> None:
    """S48: the log rolled during the run, into a larger file: every log-based verdict inconclusive."""
    sc = t.scenario()
    sc["acp"]["after_answer"] = [{"roll": 40}, {"delay": 0.2}, {"title_log": TITLE_RECORD}]
    o = t.run(sc)
    t.check(any(c.get("event") == "roll" and c.get("ok") for c in o.calls), "the fake could not roll the log")
    t.expect(o, 2, listing="inconclusive", quota="inconclusive", title="inconclusive")


def case_log_junk_line(t: T) -> None:
    """S48: a line that is not JSON is skipped and counted."""
    sc = t.scenario()
    sc["acp"]["before_answer"] = [{"log": ["this line is not JSON", PROMPT_RECORD]}]
    o = t.run(sc)
    t.expect(o, 0, listing="pass", quota="pass", title="pass")
    t.check(o.result["log"]["skippedLines"] == 1, f"skippedLines {o.result['log']['skippedLines']}")


def case_log_absent(t: T) -> None:
    """S48: a log absent at the start is offset 0, its identity taken when it appears."""
    sc = t.scenario()
    sc["prelog"] = []
    sc["log_on"] = {}
    o = t.run(sc)
    t.expect(o, 0, listing="pass", quota="pass", title="pass")
    t.check(o.result["log"]["records"] >= 2, f"records {o.result['log']['records']}: the window missed the log")


def case_two_prompt_records(t: T) -> None:
    """S49: more than one record matching the prompt's is inconclusive."""
    sc = t.scenario()
    sc["acp"]["before_answer"] = [{"log": [PROMPT_RECORD, PROMPT_RECORD]}]
    o = t.run(sc)
    t.expect(o, 2, listing="pass", quota="inconclusive")


def case_title_record(t: T) -> None:
    """S49: the title's record is smallModel's background call; another background call is not it."""
    sc = t.scenario()
    decoy = dict(TITLE_RECORD, model=PLAN_MODEL, kind="unavailable", retries=3)
    sc["acp"]["after_answer"] = [{"delay": 0.1}, {"log": [decoy]}, {"delay": 0.2}, {"title_log": TITLE_RECORD}]
    o = t.run(sc)
    t.expect(o, 0, title="pass")


def case_title_eligible(t: T) -> None:
    """S26: smallModel names openai, the consent is granted and the small model is listed: judged."""
    o = t.run(t.scenario())
    t.expect(o, 0, title="pass")
    title = o.result["title"]
    t.check(title.get("eligible") is True and title.get("consent") is True and title.get("listed") is True,
            f"title {title}")


def case_title_not_eligible(t: T) -> None:
    """S26, S63: not eligible, three ways; the session is closed with no wait."""
    for how in ("consent", "provider", "listed"):
        sc = t.scenario()
        sc["acp"]["after_answer"] = [{"delay": 1.0}, {"title_log": TITLE_RECORD}]
        if how == "consent":
            auth = json.loads(sc["outputs"]["auth status --json"])
            auth["providers"][0]["consents"] = {}
            sc["outputs"]["auth status --json"] = json.dumps(auth)
        elif how == "provider":
            sc["outputs"]["config get smallModel --json"] = json.dumps("claude/" + SMALL)
        else:
            sc["outputs"]["models list --provider openai"] = table([PLAN_MODEL])
        o = t.run(sc)
        t.expect(o, 0, quota="pass", title="not eligible")
        closed = o.index(lambda c: c.get("method") == "session/close")
        record = o.index(lambda c: c.get("event") == "title_record")
        t.check(closed >= 0 and (record < 0 or closed < record), f"{how}: the session was not closed at once")


def case_quota(t: T) -> None:
    """S62: the refusal's wire checks; each that fails is a quota fail, the reason naming which."""
    for name, change, words in (
            ("limit", {"limit": "window"}, "the error's limit is not plan"),
            ("attempts", {"attempts": 2}, "the error counts more than one attempt"),
            ("note", {"outputLimitNote": "gobble asked for 32,000 tokens"}, "the error carries an output-limit note"),
            ("kind", {"kind": "auth"}, "the error's kind is not quota")):
        sc = t.scenario()
        err = json.loads(json.dumps(QUOTA_ERROR))
        err["data"].update(change)
        sc["acp"]["answer"] = {"error": err}
        o = t.run(sc)
        t.expect(o, 1, listing="pass", quota="fail")
        reason = o.result["reasons"].get("quota", "")
        t.check(reason == words, f"{name}: reason {reason!r}, want {words!r}")  # names the check, and it alone


def case_quota_retried(t: T) -> None:
    """S64, S26: the prompt's record says retries 1: fail, the reason naming it."""
    sc = t.scenario()
    sc["acp"]["before_answer"] = [{"log": [dict(PROMPT_RECORD, retries=1)]}]
    o = t.run(sc)
    t.expect(o, 1, quota="fail")
    t.check("retries" in o.result["reasons"].get("quota", ""), f"reason {o.result['reasons'].get('quota')!r}")


def case_quota_notice_only(t: T) -> None:
    """S64: one _gobble/retry for the session, the record saying retries 0: fail, the reason naming the notice."""
    sc = t.scenario()
    notice = {"sessionId": "$SID", "phase": "start", "cause": "unavailable", "attempt": 1, "maxAttempts": 3}
    sc["acp"]["before_answer"] = [{"notify": "_gobble/retry", "params": dict(notice, sessionId="another")},
                                  {"notify": "_gobble/retry", "params": notice}, {"log": [PROMPT_RECORD]}]
    o = t.run(sc)
    t.expect(o, 1, quota="fail")
    t.check("notice" in o.result["reasons"].get("quota", ""), f"reason {o.result['reasons'].get('quota')!r}")


def case_unspent(t: T) -> None:
    """S27, S51, S63: the plan answers: quota not reached; the title's update: not reached."""
    o = t.run(unspent(t.scenario()))
    t.expect(o, 0, listing="pass", quota="not reached", title="not reached")


def case_answered_failed_record(t: T) -> None:
    """S79: the prompt is answered, but a failed call record for it is in the log (a resend after a cut): inconclusive."""
    sc = unspent(t.scenario())
    sc["acp"]["before_answer"] = [{"log": [dict(PROMPT_RECORD, kind="unavailable", code="")]}]
    o = t.run(sc)
    t.expect(o, 2, listing="pass", quota="inconclusive", title="not reached")
    t.check("call record" in o.result["reasons"].get("quota", ""), f"reason {o.result['reasons'].get('quota')!r}")


def case_timeout(t: T) -> None:
    """S52, S61: a one-shot command and a session/prompt that do not end are inconclusive within their bounds."""
    sc = t.scenario()
    sc["sleep"] = {"providers --check --json": 60}
    o = t.run(sc)
    t.expect(o, 2, listing="inconclusive", quota="inconclusive", title="inconclusive")
    sc = t.scenario()
    sc["acp"]["answer"] = None
    o = t.run(sc)
    t.expect(o, 2, listing="pass", quota="inconclusive", title="inconclusive")


def case_exit_codes(t: T) -> None:
    """S53: the exit code of each verdict set."""
    table_ = [((("pass", "pass", "pass")), 0), (("pass", "not reached", "not reached"), 0),
              (("pass", "pass", "not eligible"), 0), (("fail", "not run", "not run"), 1), (("pass", "fail", "pass"), 1),
              (("pass", "inconclusive", "fail"), 1), (("not run", "not run", "not run"), 2),
              (("inconclusive", "inconclusive", "inconclusive"), 2), (("pass", "pass", "inconclusive"), 2)]
    for values, want in table_:
        got = exit_code(dict(zip(VERDICTS, values)))
        t.check(got == want, f"{values}: exit {got}, want {want}")


def case_marker(t: T) -> None:
    """S54: nothing from gobble's output, log or ACP error text reaches the result."""
    sc = t.scenario()
    sc["acp"]["before_answer"] = [{"log": [PROMPT_RECORD, {"level": "WARN", "msg": "settings", "message": MARKER}]}]
    o = t.run(sc)
    t.expect(o, 0, quota="pass")
    t.check(MARKER not in o.text, "the marker reached the result")
    t.check("providerMessage" not in o.text and '"message"' not in o.text, "an error's text field reached the result")


def case_no_paths(t: T) -> None:
    """S54, S74: no state path, temporary directory or working directory in the result."""
    o = t.run(t.scenario())
    t.expect(o, 0, quota="pass")
    cwd = next((c["cwd"] for c in o.calls if "cwd" in c), "")
    for path in (str(o.run_dir / "state"), str(t.root), cwd, tempfile.gettempdir()):
        t.check(not path or path not in o.text, "a path reached the result")


def case_acp_methods(t: T) -> None:
    """S59, S60: the argument list; the four methods in order with their params; close only when advertised."""
    o = t.run(t.scenario())
    t.expect(o, 0, title="pass")
    t.check(o.argvs()[-1] == ["acp", "--model", "openai/" + PLAN_MODEL], f"acp argv {o.argvs()[-1:]}")
    t.check(o.methods() == ["initialize", "session/new", "session/prompt", "session/close"], f"methods {o.methods()}")
    got = {c["method"]: c for c in o.calls if "method" in c}
    cwd = o.argvs() and next(c["cwd"] for c in o.calls if c.get("argv", [""])[0] == "acp")
    t.check([got[m]["id"] for m in o.methods()] == [1, 2, 3, 4], "request ids are not 1 to 4")
    t.check(got["initialize"]["params"] == {"protocolVersion": 1, "clientCapabilities": {
        "fs": {"readTextFile": False, "writeTextFile": False}, "terminal": False}}, "initialize's params")
    t.check(got["session/new"]["params"] == {"cwd": cwd, "mcpServers": []}, "session/new's params")
    t.check(got["session/prompt"]["params"] == {"sessionId": SID, "prompt": [{"type": "text", "text": PROMPT_TEXT}]},
            "session/prompt's params")
    t.check(got["session/close"]["params"] == {"sessionId": SID}, "session/close's params")
    record = o.index(lambda c: c.get("event") == "title_record")
    closed = o.index(lambda c: c.get("method") == "session/close")
    t.check(0 <= record < closed, "session/close came before the title's record")
    sc = t.scenario()
    sc["acp"]["close"] = False
    o = t.run(sc)
    t.expect(o, 0, title="pass")
    t.check("session/close" not in o.methods(), "session/close sent though not advertised")


def case_quota_no_action(t: T) -> None:
    """S62: no action words in the error's message: fail."""
    sc = t.scenario()
    err = json.loads(json.dumps(QUOTA_ERROR))
    err["message"] = "Internal error"
    sc["acp"]["answer"] = {"error": err}
    o = t.run(sc)
    t.expect(o, 1, quota="fail")


def case_title_refused(t: T) -> None:
    """S63 (b): the title's refusal, quota and retries 0, after the prompt's answer: pass."""
    sc = t.scenario()
    sc["acp"]["after_answer"] = [{"delay": 0.4}, {"title_log": TITLE_RECORD}]
    o = t.run(sc)
    t.expect(o, 0, quota="pass", title="pass")


def case_title_never(t: T) -> None:
    """S63: no title event within the bound: fail."""
    sc = t.scenario()
    sc["acp"]["after_answer"] = []
    o = t.run(sc)
    t.expect(o, 1, quota="pass", title="fail")
    t.check("no title answer" in o.result["reasons"].get("title", ""), "the reason does not name the bound")


def case_title_before_answer(t: T) -> None:
    """S63: the title's update before the prompt's answer counts, and there is no wait."""
    sc = unspent(t.scenario())
    sc["acp"].update(before_answer=[{"title_update": "A greeting"}], after_answer=[])
    o = t.run(sc)
    t.expect(o, 0, quota="not reached", title="not reached")
    answered = next(c["t"] for c in o.calls if c.get("event") == "answered")
    closed = next((c["t"] for c in o.calls if c.get("method") == "session/close"), answered + 99)
    t.check(closed - answered < SELFTEST_BOUNDS.title * 0.75, f"closed {closed - answered:.2f} s after the answer")


def case_title_record_before_answer(t: T) -> None:
    """S63 (b): the title's refusal record written before the prompt's answer counts, whichever thread reads it:
    the tail during the prompt, or the quota judge's read after the answer (a tail interval above the title's bound)."""
    for name, steps, tail in (("tail", [{"log": [PROMPT_RECORD]}, {"title_log": TITLE_RECORD}, {"delay": 0.5}], None),
                              ("judge", [{"log": [PROMPT_RECORD]}, {"title_log": TITLE_RECORD}], 30.0)):
        sc = t.scenario()
        sc["acp"].update(before_answer=steps, after_answer=[])
        o = t.run(sc, bounds={"tail": tail} if tail else None)
        try:
            t.expect(o, 0, quota="pass", title="pass")
        except CaseFailed as e:
            raise CaseFailed(f"{name}: {e}") from None
        t.check(o.result["title"].get("source") == "record", f"{name}: title {o.result['title']}")


def case_title_done_after_retry(t: T) -> None:
    """S63 (b), the owner's ruling of 2026-12-22: a title record whose outcome is done, after a retry, is a success,
    counted and never judged; the title's outcome is the event that follows it."""
    done = DONE_TITLE_RECORD
    for name, answered, then, want in (("spent", False, {"log": [TITLE_RECORD]}, "pass"),
                                       ("answered", True, {"title_update": "A greeting"}, "not reached")):
        sc = unspent(t.scenario()) if answered else t.scenario()
        sc["acp"]["after_answer"] = [{"delay": 0.1}, {"log": [done]}, {"delay": 0.3}, then]
        o = t.run(sc)
        try:
            t.expect(o, 0, title=want)
        except CaseFailed as e:
            raise CaseFailed(f"{name}: {e}") from None
        t.check(o.result["title"].get("doneRecords") == 1, f"{name}: doneRecords {o.result['title']}")


def case_title_done_only(t: T) -> None:
    """S63, the owner's ruling of 2026-12-22, "Inconclusive; fix minors, commit (Recommended)": with the plan spent
    and the title's call logging only `done` records, nothing refused and nothing named, the title is
    `inconclusive` at the bound, not `fail`. With the plan answering, the same silence stays `fail`: a slow title
    is #20's symptom."""
    for name, answered, want, code, words in (("spent", False, "inconclusive", 2, "only succeeded"),
                                               ("answered", True, "fail", 1, "no title answer")):
        sc = unspent(t.scenario()) if answered else t.scenario()
        sc["acp"]["after_answer"] = [{"delay": 0.1}, {"log": [DONE_TITLE_RECORD]}]
        o = t.run(sc)
        try:
            t.expect(o, code, quota="not reached" if answered else "pass", title=want)
            reason = o.result["reasons"].get("title", "")
            t.check(words in reason, f"reason {reason!r}, want it to hold {words!r}")
            t.check(o.result["title"].get("doneRecords") == 1, f"doneRecords {o.result['title']}")
        except CaseFailed as e:
            raise CaseFailed(f"{name}: {e}") from None


def case_title_not_named(t: T) -> None:
    """S63 (c): only the Warn record: inconclusive, its error text never kept."""
    sc = t.scenario()
    sc["acp"]["after_answer"] = [{"delay": 0.2}, {"log": [NOT_NAMED_RECORD]}]
    o = t.run(sc)
    t.expect(o, 2, quota="pass", title="inconclusive")
    t.check(MARKER not in o.text, "the Warn record's error text reached the result")


def case_title_other_session(t: T) -> None:
    """S63, S49: a title record of another session is not this one's."""
    sc = t.scenario()
    sc["acp"]["after_answer"] = [{"delay": 0.1}, {"log": [dict(TITLE_RECORD, session="another")]}]
    o = t.run(sc)
    t.expect(o, 1, quota="pass", title="fail")


def case_acp_agent_requests(t: T) -> None:
    """S65, S60: a permission request is answered cancelled, an fs request -32601, each id echoed as given."""
    sc = t.scenario()
    sc["acp"]["before_answer"] = [
        {"request": "session/request_permission", "id": "perm-1", "params": {"sessionId": SID, "options": []}},
        {"request": "fs/read_text_file", "id": 7, "params": {"sessionId": SID, "path": "x"}},
        {"log": [PROMPT_RECORD]}]
    o = t.run(sc)
    t.expect(o, 0, quota="pass")
    replies = {json.dumps(c["reply"].get("id")): c["reply"] for c in o.calls if "reply" in c}
    perm, fs = replies.get('"perm-1"'), replies.get("7")
    t.check(perm is not None and perm.get("result") == {"outcome": {"outcome": "cancelled"}},
            f"permission reply {perm}")
    t.check(fs is not None and (fs.get("error") or {}).get("code") == -32601, f"fs reply {fs}")


def case_acp_fault(t: T) -> None:
    """S66: a junk line, an early end, a session/new error: inconclusive, the reason naming the fault."""
    for name, change, word in (("junk", {"before_answer": [{"junk": "this is not JSON"}, {"log": [PROMPT_RECORD]}]},
                                "not JSON"),
                               ("early-exit", {"before_answer": [{"exit": 0}]}, "ended"),
                               ("new-error", {"new_error": {"code": -32602, "message": MARKER}}, "-32602")):
        sc = t.scenario()
        sc["acp"].update(change)
        o = t.run(sc)
        t.expect(o, 2, listing="pass", quota="inconclusive", title="inconclusive")
        t.check(word in o.result["reasons"].get("quota", ""), f"{name}: reason {o.result['reasons'].get('quota')!r}")
        t.check(MARKER not in o.text, f"{name}: the error's message reached the result")


def case_unexpected_error(t: T) -> None:
    """S53: an error the script does not expect, here the log gone between a read's stat and its open, is
    inconclusive, named by its type alone, and the result is written: on the main thread, on the tail's, and at
    the last read, where no roll can then be ruled out."""
    none = ("inconclusive",) * 3
    for fault, verdicts, field, words in (
            ("check", none, "listing", "unexpected error (FileNotFoundError)"),
            ("tail", ("pass",) + none[1:], "quota", "the log could not be read (FileNotFoundError)"),
            ("final", none, "quota", "the log could not be read at the end (FileNotFoundError); run again")):
        sc = t.scenario()
        if fault == "tail":  # the tail's first read comes while the prompt is still unanswered
            sc["acp"]["before_answer"] = [{"delay": 0.5}, {"log": [PROMPT_RECORD]}]
        o = t.run(sc, hooks={"log_fault": fault})
        try:
            t.expect(o, 2, **dict(zip(VERDICTS, verdicts)))
        except CaseFailed as e:
            raise CaseFailed(f"{fault}: {e}") from None
        reason = o.result["reasons"].get(field, "")
        t.check(reason == words, f"{fault}: reason {reason!r}, want {words!r}")


def case_self_test_guard(t: T) -> None:
    """S69, S74: an executable outside the self-test's directory is refused before any process starts."""
    started: list = []

    def spawn(args: list[str]) -> None:
        started.append(args)
        raise OSError("the self-test refuses to start a process here")

    binary = Path(os.path.abspath(__file__)).parents[1] / "bin" / ("gobble.exe" if WINDOWS else "gobble")
    paths = [str(binary)] + ([str(binary).upper()] if WINDOWS else [])
    for path in paths:
        rc, out = _inproc(["--gobble", path, "--out", str(t.root / "guard.json")],
                          Hooks(root=t.root, bounds=SELFTEST_BOUNDS, spawn=spawn))
        t.check("not the fake" in out and rc == 2 and not started, f"{path}: not refused ({rc}, {started})")
    if WINDOWS:
        sc = t.scenario()
        o = t.run(sc, gobble=str(t.rd / "fake" / "gobble.py").swapcase())
        t.expect(o, 0, listing="pass")


def case_python_version(t: T) -> None:
    """S70: an older Python ends at once, exit 2, no process started."""
    started: list = []
    rc, out = _inproc(["--out", str(t.root / "v.json")],
                      Hooks(root=t.root, bounds=SELFTEST_BOUNDS, version=(3, 11), spawn=started.append))
    t.check(rc == 2 and "needs Python 3.12" in out and not started, f"exit {rc}, output {out.strip()!r}")


def case_skip_counted(t: T) -> None:
    """S78: a case of the other platform prints its SKIP line, and the summary counts it."""
    other = next(p for p in ALL if p != PLATFORM)
    cases = [Case("mine", lambda _t: None, (PLATFORM,)), Case("theirs", lambda _t: None, (other,))]
    buf = io.StringIO()
    run_cases(cases, PLATFORM, buf, lambda c: f"PASS {c.name}", workers=1)
    lines = buf.getvalue().splitlines()
    t.check(f"SKIP theirs: {PLATFORM}" in lines, f"no SKIP line: {lines}")
    t.check(lines[-1] == "self-test: 1 passed, 0 failed, 1 skipped", f"summary {lines[-1:]}")


# POSIX: S67's ending of the tree, and its signals.

def _posix_tree_gone(t: T, o: Outcome) -> None:
    pids = t.pids()
    t.check({"fake", "grand", "mate"} <= set(pids), f"the fake's tree did not start: {pids}")
    left = _gone([pids["fake"], pids["grand"]], 3, group=True)
    t.check(not left, f"process groups left: {left}")
    t.check(not _gone([pids["mate"]], 3), "the leader's group mate was left")


def case_acp_tree_cleanup(t: T) -> None:
    """S67: the leader ignores SIGTERM and its input's end; its grandchild leads a group of its own."""
    o = t.run(tree(t.scenario()))
    t.expect(o, 0, quota="pass", title="pass")
    _posix_tree_gone(t, o)


def case_acp_signal(t: T) -> None:
    """S67: SIGTERM to the script during the title's wait: exit 2, the tree gone, the result written."""
    sc = tree(t.scenario())
    sc["acp"]["after_answer"] = []

    def during(p: subprocess.Popen) -> None:
        if wait_for(t.rd / "fake" / "answered.marker", 15):
            time.sleep(0.3)
            os.kill(p.pid, signal.SIGTERM)

    o = t.run(sc, during=during, bounds={"title": 20})
    t.expect(o, 2, quota="pass", title="inconclusive")
    t.check(o.result["reasons"].get("title") == "interrupted", f"reason {o.result['reasons'].get('title')!r}")
    _posix_tree_gone(t, o)


def case_acp_double_sigint(t: T) -> None:
    """S67: SIGINT during the title's wait, and a second SIGINT during the ending, which it does not cut short:
    exit 2, the result written, the tree gone."""
    sc = tree(t.scenario())
    sc["acp"]["after_answer"] = []

    def during(p: subprocess.Popen) -> None:
        if wait_for(t.rd / "fake" / "answered.marker", 15):
            time.sleep(0.3)
            os.kill(p.pid, signal.SIGINT)
            time.sleep(1.0)  # inside the ending: the exit wait (2 s), then the leader's (5 s)
            os.kill(p.pid, signal.SIGINT)

    o = t.run(sc, during=during, bounds={"title": 20, "leader": 5})
    t.expect(o, 2, quota="pass", title="inconclusive")
    t.check(o.result["reasons"].get("title") == "interrupted", f"reason {o.result['reasons'].get('title')!r}")
    _posix_tree_gone(t, o)


def case_acp_except_clause_sigint(t: T) -> None:
    """S67, the delta review's widened-gap probe: an interrupt that lands after the first exception is raised and
    before the ending begins. Leg `second`: SIGINT in the title's wait, the interrupted clause stalled 1.5 s, a
    second SIGINT 1.0 s later, in that clause: it is ignored, so the clause runs to its end (the marker). Leg
    `inside`: an Inconclusive raised by session/new, its clause stalled, a SIGINT in the clause: the ending and the
    result are still reached."""
    sc = tree(t.scenario())
    sc["acp"]["after_answer"] = []

    def second(p: subprocess.Popen) -> None:
        if wait_for(t.rd / "fake" / "answered.marker", 15):
            time.sleep(0.3)
            os.kill(p.pid, signal.SIGINT)
            time.sleep(1.0)  # inside the stalled clause, 0.5 s before it ends
            os.kill(p.pid, signal.SIGINT)

    o = t.run(sc, during=second, bounds={"title": 20, "leader": 5}, hooks={"stall_except": "interrupted"})
    try:
        t.expect(o, 2, quota="pass", title="inconclusive")
        t.check((t.rd / "out" / "stalled.marker").exists(), "the second SIGINT cut the except clause short")
        _posix_tree_gone(t, o)
    except CaseFailed as e:
        raise CaseFailed(f"second: {e}") from None
    sc = t.scenario()
    sc["acp"]["new_error"] = {"code": -32602, "message": "refused"}

    def inside(p: subprocess.Popen) -> None:
        calls = t.rd / "fake" / "calls.jsonl"
        deadline = time.monotonic() + 15
        while time.monotonic() < deadline and not (calls.exists() and "session/new" in calls.read_text("utf-8")):
            time.sleep(0.02)
        time.sleep(0.5)  # inside the clause's stall
        os.kill(p.pid, signal.SIGINT)

    o = t.run(sc, during=inside, hooks={"stall_except": "inconclusive"})
    try:
        t.expect(o, 2, listing="pass", quota="inconclusive", title="inconclusive")
        t.check(o.result["reasons"].get("quota") == "interrupted", f"reason {o.result['reasons'].get('quota')!r}")
        t.check(not (t.rd / "out" / "stalled.marker").exists(), "the interrupt did not land in the stalled clause")
    except CaseFailed as e:
        raise CaseFailed(f"inside: {e}") from None


# Windows: S71 to S77.

def _win_tree_gone(t: T, timeout: float = 5) -> None:
    pids = t.pids()
    t.check({"fake", "grand"} <= set(pids), f"the fake's tree did not start: {pids}")
    left = _gone([pids["fake"], pids["grand"]], timeout)
    t.check(not left, f"processes left: {left}")


def _break_during(t: T) -> Callable:
    def during(p: subprocess.Popen) -> None:
        if wait_for(t.rd / "fake" / "answered.marker", 15):
            time.sleep(0.3)
            os.kill(p.pid, signal.CTRL_BREAK_EVENT)
    return during


def case_acp_new_group(t: T) -> None:
    """S71: a Ctrl-Break at the script's group does not reach gobble acp."""
    sc = t.scenario()
    sc["acp"].update(after_answer=[], sigbreak_marker=True)
    o = t.run(sc, during=_break_during(t), bounds={"title": 20})
    t.expect(o, 2, quota="pass", title="inconclusive")
    t.check(not (t.rd / "fake" / "sigbreak.marker").exists(), "gobble acp received the script's Ctrl-Break")


def case_acp_tree_cleanup_win(t: T) -> None:
    """S72: the leader ignores its input's end; its grandchild is in a group of its own: the job ends both."""
    o = t.run(tree(t.scenario()))
    t.expect(o, 0, quota="pass", title="pass")
    t.check(o.result.get("treeCleanup") == "job", f"treeCleanup {o.result.get('treeCleanup')!r}")
    _win_tree_gone(t)


def case_job_fallback(t: T) -> None:
    """S72: no job: taskkill /T /F ends the tree."""
    o = t.run(tree(t.scenario()), hooks={"fail_job": True})
    t.expect(o, 0, quota="pass", title="pass")
    t.check(o.result.get("treeCleanup") == "taskkill", f"treeCleanup {o.result.get('treeCleanup')!r}")
    _win_tree_gone(t)


def case_acp_signal_win(t: T) -> None:
    """S73: Ctrl-Break during the title's wait: exit 2, the result written, the tree gone."""
    sc = tree(t.scenario())
    sc["acp"]["after_answer"] = []
    o = t.run(sc, during=_break_during(t), bounds={"title": 20})
    t.expect(o, 2, quota="pass", title="inconclusive")
    _win_tree_gone(t)


def case_acp_double_break_win(t: T) -> None:
    """S67, S73: a Ctrl-Break during the title's wait, and a second 1.0 s later, inside the ending (its exit wait is
    2 s): the second does not cut the ending short. Exit 2, the result written, the ending complete: the job ended
    the tree and the working directory is removed."""
    sc = tree(t.scenario())
    sc["acp"]["after_answer"] = []

    def during(p: subprocess.Popen) -> None:
        if wait_for(t.rd / "fake" / "answered.marker", 15):
            time.sleep(0.3)
            os.kill(p.pid, signal.CTRL_BREAK_EVENT)
            time.sleep(1.0)
            os.kill(p.pid, signal.CTRL_BREAK_EVENT)

    o = t.run(sc, during=during, bounds={"title": 20, "leader": 5})
    t.expect(o, 2, quota="pass", title="inconclusive")
    t.check(o.result["reasons"].get("title") == "interrupted", f"reason {o.result['reasons'].get('title')!r}")
    t.check(o.result.get("treeCleanup") == "job", f"treeCleanup {o.result.get('treeCleanup')!r}: the ending was cut short")
    cwd = next((c["cwd"] for c in o.calls if "cwd" in c), "")
    t.check(cwd and not Path(cwd).exists(), "the run's working directory was not removed: the ending was cut short")
    _win_tree_gone(t)


def _job_steps(trace: Path) -> list[tuple[float, str]]:
    """The job's steps as the run noted them: (monotonic seconds, step)."""
    check_text = trace.read_text(encoding="utf-8") if trace.exists() else ""
    return [(float(a), b) for a, b in (line.split(" ", 1) for line in check_text.splitlines())]


def case_job_wait(t: T) -> None:
    """S72: the job's handle is closed, and the removal started, only after the job's count reached 0. The seam holds
    the count above 0 for 3 polls (0.05 s apart): the wait must see all three and the 0 that follows. On POSIX the
    run has a stand-in job; on Windows the real one, whose own count may stay above 0 a poll longer."""
    trace = t.root / "job-trace.txt"
    o = t.run(t.scenario(), hooks={"job_busy": 3, "job_trace": str(trace)}, bounds={"job": 5})
    t.expect(o, 0, quota="pass", title="pass")
    steps = _job_steps(trace)
    names = [s for _, s in steps]
    t.check(len(names) >= 7 and names[0] == "terminate" and names[-2:] == ["closed", "remove"],
            f"the job's steps {names}")
    t.check(names[-3] == "active 0", f"the handle closed with no count of 0 before it: {names}")
    waits = names[1:-3]
    t.check(len(waits) >= 3 and all(s.startswith("active ") and s != "active 0" for s in waits),
            f"the wait did not see the count above 0 three times: {names}")
    t.check(steps[-2][0] - steps[0][0] >= 0.14, f"the wait took {steps[-2][0] - steps[0][0]:.2f} s, under 3 polls")


def case_job_wait_bounded(t: T) -> None:
    """S72: with the count stuck above 0 the wait gives up at its bound (Bounds.job, 1.5 s here), not before and not
    never: the run still writes its result, the handle is closed without a count of 0, and the removal follows."""
    trace = t.root / "job-trace.txt"
    o = t.run(t.scenario(), hooks={"job_busy": -1, "job_trace": str(trace)}, bounds={"job": 1.5})
    t.expect(o, 0, quota="pass", title="pass")
    steps = _job_steps(trace)
    names = [s for _, s in steps]
    t.check(names and names[0] == "terminate" and names[-2:] == ["closed", "remove"], f"the job's steps {names[:3]}")
    t.check("active 0" not in names, "the count read 0 with the seam holding it above 0")
    gap = steps[-2][0] - steps[0][0]
    t.check(1.4 <= gap <= 6.0, f"the wait lasted {gap:.2f} s, its bound being 1.5 s")


def case_job_query_fails(t: T) -> None:
    """S72: a failed query reads 0 (nothing more can be learned), so the wait ends at once, even with the seam holding
    the count above 0 and a 5 s bound: the job is closed, and the removal's own retry covers a late handle."""
    trace = t.root / "job-trace.txt"
    o = t.run(t.scenario(), hooks={"job_busy": -1, "job_query_fails": True, "job_trace": str(trace)},
              bounds={"job": 5})
    t.expect(o, 0, quota="pass", title="pass")
    steps = _job_steps(trace)
    names = [s for _, s in steps]
    t.check(names == ["terminate", "active 0", "closed", "remove"], f"the job's steps {names}")
    t.check(steps[2][0] - steps[0][0] < 2.0, f"the wait lasted {steps[2][0] - steps[0][0]:.2f} s on a failed query")


def case_acp_interrupt_win(t: T) -> None:
    """S73: Ctrl-C (interrupt_main) during the title's wait: exit 2, the result written, the tree gone."""
    sc = tree(t.scenario())
    sc["acp"]["after_answer"] = []
    o = t.run(sc, hooks={"interrupt_in_title_wait": True}, bounds={"title": 20})
    t.expect(o, 2, quota="pass", title="inconclusive")
    _win_tree_gone(t)


def case_acp_hard_kill_win(t: T) -> None:
    """S73: the script killed outright: the job's kill-on-close ends the tree; no result file."""
    sc = tree(t.scenario())
    sc["acp"]["after_answer"] = []

    def during(p: subprocess.Popen) -> None:
        if wait_for(t.rd / "fake" / "answered.marker", 15):
            time.sleep(0.3)
            p.kill()

    o = t.run(sc, during=during, bounds={"title": 20})
    t.check(o.result is None, "a result file was written")
    _win_tree_gone(t, 15)


def case_windows_paths(t: T) -> None:
    """S74, S70: a state path with spaces and backslashes is read whole and kept out of the result; the defaults."""
    t.scenario()
    sc = base_scenario(t.rd / "C" / "Users" / "fake user" / "AppData" / "Local" / "gobble" / "state")
    o = t.run(sc)
    t.expect(o, 0, listing="pass", quota="pass", title="pass")
    t.check("fake user" not in o.text and "AppData" not in o.text, "the state path reached the result")
    root = Path(os.path.abspath(__file__)).parents[1]
    t.check(DEFAULT_OUT == root / "tmp" / "live-0085" / "plan-session.json", f"the default result {DEFAULT_OUT}")
    t.check(resolve_gobble(None) == ROOT / "bin" / "gobble.exe", f"the default gobble {resolve_gobble(None)}")
    (t.root / "g.exe").write_bytes(b"")
    t.check(resolve_gobble(str(t.root / "g")).name == "g.exe", "a path with no suffix did not gain .exe")


def case_log_no_held_handle(t: T) -> None:
    """S75: the log can be renamed while the script reads it."""
    sc = t.scenario()
    sc["acp"]["after_answer"] = [{"rename_log": True}, {"delay": 0.2}, {"title_log": TITLE_RECORD}]
    o = t.run(sc)
    renames = [c for c in o.calls if c.get("event") == "rename"]
    t.check(any(c.get("ok") for c in renames),
            f"the log could not be renamed (last error, per rename: {[c.get('last_error') for c in renames]})")


def case_log_identity_zero(t: T) -> None:
    """S75: an identity that reads zero is compared by size alone, and recorded."""
    o = t.run(t.scenario(), hooks={"zero_identity": True})
    t.expect(o, 0, listing="pass", quota="pass", title="pass")
    t.check(o.result["log"]["identityUnavailable"] is True, "identityUnavailable not recorded")


def case_crlf_acp(t: T) -> None:
    """S76: JSON-RPC lines ending \\r\\n."""
    sc = t.scenario()
    sc["acp"]["crlf"] = True
    o = t.run(sc)
    t.expect(o, 0, listing="pass", quota="pass", title="pass")


def case_crlf_log(t: T) -> None:
    """S76: log lines ending \\r\\n."""
    sc = t.scenario()
    sc["crlf_log"] = True
    o = t.run(sc)
    t.expect(o, 0, listing="pass", quota="pass", title="pass")


def case_crlf_table(t: T) -> None:
    """S76, S46: models list's rows ending \\r\\n."""
    sc = t.scenario()
    sc["outputs"]["models list --provider openai"] = table([PLAN_MODEL, SMALL], crlf=True)
    o = t.run(sc)
    t.expect(o, 0, listing="pass", quota="pass", title="pass")


def case_acp_methods_bytes(t: T) -> None:
    """S76: the bytes gobble acp is sent hold no carriage return."""
    o = t.run(t.scenario())
    t.expect(o, 0, quota="pass")
    raw = (o.run_dir / "fake" / "acp-in.bin").read_bytes()
    t.check(raw and b"\r" not in raw, "a carriage return was sent")


def case_no_console_read(t: T) -> None:
    """S77: a one-shot command's standard input is not the script's."""
    sc = t.scenario()
    sc["stdin_read"] = True
    o = t.run(sc, stdin_pipe=True)
    t.expect(o, 0, listing="pass", quota="pass", title="pass")
    t.check(len([c for c in o.calls if "stdinRead" in c]) == 6, "a one-shot command did not read its input")


CASES = [
    Case("plan", case_plan), Case("env-key-set", case_env_key_set), Case("env-key", case_env_key),
    Case("listing-fail", case_listing_fail), Case("header-changed", case_header_changed),
    Case("log-rolled", case_log_rolled), Case("log-junk-line", case_log_junk_line),
    Case("log-absent", case_log_absent), Case("two-prompt-records", case_two_prompt_records),
    Case("title-record", case_title_record), Case("title-eligible", case_title_eligible),
    Case("title-not-eligible", case_title_not_eligible), Case("quota", case_quota),
    Case("quota-retried", case_quota_retried), Case("quota-notice-only", case_quota_notice_only),
    Case("unspent", case_unspent), Case("answered-failed-record", case_answered_failed_record),
    Case("timeout", case_timeout), Case("exit-codes", case_exit_codes, inline=True),
    Case("marker", case_marker), Case("no-paths", case_no_paths), Case("acp-methods", case_acp_methods),
    Case("quota-no-action", case_quota_no_action), Case("title-refused", case_title_refused),
    Case("title-never", case_title_never), Case("title-before-answer", case_title_before_answer),
    Case("title-record-before-answer", case_title_record_before_answer),
    Case("title-done-after-retry", case_title_done_after_retry),
    Case("title-done-only", case_title_done_only),
    Case("title-not-named", case_title_not_named), Case("title-other-session", case_title_other_session),
    Case("acp-agent-requests", case_acp_agent_requests), Case("acp-fault", case_acp_fault),
    Case("unexpected-error", case_unexpected_error),
    Case("self-test-guard", case_self_test_guard, inline=True),
    Case("python-version", case_python_version, inline=True), Case("skip-counted", case_skip_counted, inline=True),
    Case("acp-tree-cleanup", case_acp_tree_cleanup, POSIX), Case("acp-signal", case_acp_signal, POSIX),
    Case("acp-double-sigint", case_acp_double_sigint, POSIX),
    Case("acp-except-clause-sigint", case_acp_except_clause_sigint, POSIX),
    Case("job-wait", case_job_wait), Case("job-wait-bounded", case_job_wait_bounded),
    Case("job-query-fails", case_job_query_fails),
    Case("acp-new-group", case_acp_new_group, WIN), Case("acp-tree-cleanup-win", case_acp_tree_cleanup_win, WIN),
    Case("job-fallback", case_job_fallback, WIN), Case("acp-signal-win", case_acp_signal_win, WIN),
    Case("acp-double-break-win", case_acp_double_break_win, WIN),
    Case("acp-interrupt-win", case_acp_interrupt_win, WIN), Case("acp-hard-kill-win", case_acp_hard_kill_win, WIN),
    Case("windows-paths", case_windows_paths, WIN), Case("log-no-held-handle", case_log_no_held_handle, WIN),
    Case("log-identity-zero", case_log_identity_zero, WIN), Case("crlf-acp", case_crlf_acp, WIN),
    Case("crlf-log", case_crlf_log, WIN), Case("crlf-table", case_crlf_table, WIN),
    Case("acp-methods-bytes", case_acp_methods_bytes, WIN), Case("no-console-read", case_no_console_read, WIN),
]


def _run_case(case: Case) -> str:
    root = Path(tempfile.mkdtemp(prefix=f"cps-{case.name}-"))
    t = T(case.name, root)
    try:
        case.fn(t)
        return f"PASS {case.name}"
    except CaseFailed as e:
        return f"FAIL {case.name}: {' '.join(str(e).split())}"
    except Exception as e:  # a case's own fault is its FAIL line, and the run goes on
        return f"FAIL {case.name}: {type(e).__name__}: {' '.join(str(e).split())}"
    finally:
        t.cleanup()
        shutil.rmtree(root, ignore_errors=True)


def run_cases(cases: list[Case], platform: str, out, runner: Callable[[Case], str], workers: int = 6) -> int:
    """Runs this platform's cases, the inline ones first in this thread, and prints one line per case in order:
    PASS, FAIL <case>: <why>, or SKIP <case>: <platform> (S78); then the counts. Returns the failures."""
    mine = [c for c in cases if platform in c.platforms]
    skipped = [c for c in cases if platform not in c.platforms]
    lines: dict[str, str] = {}
    for c in skipped:
        lines[c.name] = f"SKIP {c.name}: {platform}"
    for c in mine:
        if c.inline:
            lines[c.name] = runner(c)
    pooled = [c for c in mine if not c.inline]
    with ThreadPoolExecutor(max_workers=max(1, workers)) as pool:
        for c, line in zip(pooled, pool.map(runner, pooled)):
            lines[c.name] = line
    failed = sum(1 for c in mine if lines[c.name].startswith("FAIL"))
    for c in cases:
        if c.name in lines:
            print(lines[c.name], file=out)
    print(f"self-test: {len(mine) - failed} passed, {failed} failed, {len(skipped)} skipped", file=out)
    return failed


def _console() -> None:
    """Windows: a console the cases' processes share, so a Ctrl-Break can be aimed at one's group."""
    import ctypes
    k = ctypes.WinDLL("kernel32", use_last_error=True)
    if not k.GetConsoleWindow():
        k.AllocConsole()


def self_test() -> int:
    print(f"check_plan_session self-test: {PLATFORM}, Python {sys.version.split()[0]}", flush=True)
    if WINDOWS:
        _console()
    failed = run_cases(CASES, PLATFORM, sys.stdout, _run_case)
    return 1 if failed else 0


if __name__ == "__main__":
    sys.exit(main())
