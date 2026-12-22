#!/usr/bin/env python3
"""The owner's capture of the permission question for 0029-PLAN P3 step 1.

Decided by docs/decisions/0091-MADR-reconcile-record-status-with-the-code.md (S38 to S43; O2), built by its PLAN's
P5. The owner runs it on the macOS machine and on the Linux machine; an agent runs only --self-test (S39):

  python3 scripts/check_permission_prompt.py [--build] [--gobble PATH] [--out FILE]
  python3 scripts/check_permission_prompt.py --self-test

No credential at all. A stub Chat Completions server on 127.0.0.1 answers the first turn with one streamed `bash` tool
call, the owner's example command of 0029-PLAN P1, and every request after it with plain text. A scratch home holds only
a models.json that declares the stub as chat server `stub`. gobble runs on a pseudo-terminal, 60, 100 and 200 columns
by 40 rows, one run each, with an environment of PATH, LANG and TERM copied by name and GOBBLE_HOME set to the scratch
home, and nothing else. A trust question asked first is answered no; "run it" is typed; when the question is drawn
(within 30 s) the screen is read on a small screen model, then `c` cancels the question.

Pass at each width: every word of the command whole on one row and the command whole; `Patterns:` once; an Allow
row and a Reject row; `[f]` and `[c]`; at 200 columns no row of the question past column 120; and no command output
reached the model: no tool result the stub saw holds `=== staged ===` or `=== log ===` (O2). A run that reaches no
question is `inconclusive`, "no question reached"; one in which no request carrying a tool result reaches the stub
after `c` is `inconclusive`, "no tool result reached the stub" (O3).

It writes one result file (default tmp/live-0091/check_permission_prompt.json under the repository root): verdicts,
reasons from a fixed list, counts, exit codes and timings; never a screen row (S40). Every child leads a new session
and is ended with its group, and its descendants' groups, on every path, a normal exit included; the pseudo-terminal
is closed and the stub shut down; a signal that arrives while a child starts or during that clean-up is deferred until
the clean-up ends, and only a wait on gobble is interrupted at once (S41; O3; P5 pass 4). Exit 0
when every width passes, 1 on any fail, 2 on any not run or inconclusive, a usage error, a missing binary, an
interrupt, a script error, or Windows (S42).

Python 3.12, standard library only; POSIX only (it needs a pseudo-terminal).
"""

from __future__ import annotations

import argparse
import codecs
import contextlib
import json
import os
import re
import select
import signal
import struct
import subprocess
import sys
import tempfile
import threading
import time
import unicodedata
from dataclasses import asdict, dataclass, field
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from typing import Callable

if sys.platform != "win32":
    import fcntl
    import pty
    import termios

ROOT = Path(__file__).resolve().parent.parent
SCRIPT = "check_permission_prompt"
DEFAULT_OUT = ROOT / "tmp" / "live-0091" / f"{SCRIPT}.json"
COMMAND = "echo '=== staged ==='; git diff --cached --stat; echo '=== log ==='; git log --oneline -5"
TITLE_TOKENS = ("Run " + COMMAND + "?").split()
MARKERS = ("=== staged ===", "=== log ===")
WIDTHS = (60, 100, 200)
ROWS = 40
CAP_COLUMNS = 120
ENV_NAMES = ("PATH", "LANG", "TERM")
TRUST_KEY = re.compile(r"\[(\w)\] Do not trust")
REASONS = frozenset({
    "no question reached", "command not whole", "a word cut across rows", "Patterns: not shown once",
    "no Allow row or no Reject row", "no [f] or no [c]", "a row past column 120", "command output reached the model",
    "no tool result reached the stub", "timed out", "interrupted", "refused", "no binary", "build failed",
    "script error",
})


@dataclass(frozen=True)
class Bounds:
    """Every wait, in seconds (S41). The self-test scales them down."""

    question: float = 30.0
    prompt: float = 300.0
    build: float = 600.0
    leader: float = 15.0
    group: float = 3.0
    quiet: float = 0.5
    poll: float = 0.25


@dataclass
class Hooks:
    """The self-test's seams: its temporary directory, which bounds --gobble and holds the scratch home (S39), its
    bounds, the widths it runs, and where it sends the script a signal (S41, P5 pass 4). A run from the command line
    has none."""

    root: Path | None = None
    bounds: Bounds = field(default_factory=Bounds)
    widths: tuple[int, ...] = WIDTHS
    signal_at: str | None = None

    @classmethod
    def from_json(cls, text: str) -> Hooks:
        """The hooks, or ValueError, TypeError, KeyError or AttributeError when text is malformed (S42)."""
        d = json.loads(text)
        signal_at = d.get("signal_at")
        if signal_at not in (None, "popen", "cleanup", "sweep"):
            raise ValueError("signal_at")
        return cls(root=Path(d["root"]) if d.get("root") else None, bounds=Bounds(**d.get("bounds", {})),
                   widths=tuple(d.get("widths", WIDTHS)), signal_at=signal_at)


class TimedOut(Exception):
    """The run passed its bound."""


class Interrupted(Exception):
    """SIGINT or SIGTERM to the script (S41)."""


class _Signals:
    """S41 (P5 pass 4): `armed` while the checks run; `pending`, the first signal that arrived while armed; `open`
    only inside an interruptible section. Only the main thread, where Python runs a signal handler, touches them."""

    armed = False
    pending: int | None = None
    open = False


HELD = (signal.SIGINT, signal.SIGTERM)


def _on_signal(signum, frame) -> None:
    """S41 (P5 pass 4): while the checks run, a SIGINT or SIGTERM is recorded and deferred, so `Popen` and a clean-up
    run whole; only inside an interruptible section does it raise Interrupted, at once. One that arrives after the
    checks have ended is ignored, so the ending path runs to its end."""
    if not _Signals.armed:
        return
    if _Signals.pending is None:
        _Signals.pending = signum
    if _Signals.open:
        _Signals.open = False
        raise Interrupted()


def raise_pending() -> None:
    """S41 (P5 pass 4): a signal deferred while the checks run ends the run here, after a clean-up or the checks."""
    if _Signals.armed and _Signals.pending is not None:
        raise Interrupted()


@contextlib.contextmanager
def interruptible():
    """S41 (P5 pass 4): the one section around a blocking wait where a signal raises: one pending on entry raises
    here, one that arrives inside raises from the handler, and the `finally` turns deferral back on."""
    _Signals.open = True
    try:
        raise_pending()
        yield
    finally:
        _Signals.open = False


def quiet_thread() -> None:
    """A helper thread's first call (O3): it blocks SIGINT and SIGTERM, so the kernel delivers them to the main thread,
    where the handler runs and whose wait inside an interruptible section then returns at once.

    Defence in depth (owner ruling 2026-12-22): under signal deferral this has no effect any case can observe."""
    signal.pthread_sigmask(signal.SIG_BLOCK, HELD)


class _Seam:
    """The self-test's signal seam (S41, P5 pass 4), set only from --hooks: `at` names where the script sends itself
    SIGTERM once, "popen" (inside `Popen`, once the child exists) or "cleanup" (as a width's teardown starts); or, at
    "sweep" (P5 pass 5), SIGINT to its whole process group once the teardown's `ps` has started. The child's pid (the
    `ps`'s, at "sweep") is written to seam-<at>.json under the self-test's root first."""

    at: str | None = None
    root: Path | None = None

    @classmethod
    def fire(cls, where: str, pid: int) -> None:
        if cls.at != where or cls.root is None:
            return
        cls.at = None
        (cls.root / f"seam-{where}.json").write_text(json.dumps({"pid": pid}), encoding="utf-8")
        if where == "sweep":  # a terminal's Ctrl-C: SIGINT to this script's whole process group
            os.killpg(os.getpgrp(), signal.SIGINT)
        else:
            os.kill(os.getpid(), signal.SIGTERM)


class _SeamPopen(subprocess.Popen):
    """`Popen` with the "popen" seam: SIGTERM to this script after the child is started, before `Popen` returns."""

    def _execute_child(self, *args, **kwargs):
        super()._execute_child(*args, **kwargs)
        _Seam.fire("popen", self.pid)


def spawn(cmd: list[str], **kwargs) -> subprocess.Popen:
    """Every child the checks start, `ps` included (S41; P5 pass 5): `subprocess.Popen`, run with signals deferred;
    under the "popen" seam, its stub."""
    return (_SeamPopen if _Seam.at == "popen" else subprocess.Popen)(cmd, **kwargs)


def inside(path: Path, root: Path) -> bool:
    """Whether path is under root, both resolved."""
    p = str(Path(path).resolve())
    r = str(Path(root).resolve()).rstrip(os.sep) + os.sep
    return p.startswith(r)


def exit_code(verdicts: dict[str, str]) -> int:
    """S42: 1 when a verdict is fail; else 2 when one is not run or inconclusive; else 0."""
    values = list(verdicts.values())
    if "fail" in values:
        return 1
    if any(v != "pass" for v in values):
        return 2
    return 0


# --- children: S41 ------------------------------------------------------------------------------------------------

@dataclass
class Snapshot:
    """One `ps -A -o pid=,ppid=,pgid=` reading: each process's parent and group."""

    parent: dict[int, int] = field(default_factory=dict)
    group: dict[int, int] = field(default_factory=dict)

    @classmethod
    def take(cls, sweep: bool = False) -> Snapshot:
        """The table, read by a `ps` that starts through `spawn()` in a process group of its own (S41, P5 pass 5): a
        terminal's Ctrl-C signals the script's whole group, and a `ps` in it would die with an empty table, so the
        clean-up would end nothing. `sweep` marks the one in `groups_to_end`, where the "sweep" seam fires."""
        snap = cls()
        proc = None
        try:
            proc = spawn(["ps", "-A", "-o", "pid=,ppid=,pgid="], stdin=subprocess.DEVNULL, stdout=subprocess.PIPE,
                         stderr=subprocess.DEVNULL, process_group=0)
            if sweep:
                _Seam.fire("sweep", proc.pid)
            out, _ = proc.communicate(timeout=10)
        except (OSError, subprocess.TimeoutExpired):
            if proc is not None:
                with contextlib.suppress(OSError, subprocess.TimeoutExpired):
                    proc.kill()
                    proc.communicate(timeout=5)
            return snap
        for line in out.decode("ascii", "replace").splitlines():
            parts = line.split()
            if len(parts) != 3 or not all(p.isdigit() for p in parts):
                continue
            pid, ppid, pgid = (int(p) for p in parts)
            snap.parent[pid], snap.group[pid] = ppid, pgid
        return snap

    def descendants(self, roots: list[int]) -> dict[int, int]:
        """Every descendant of roots, the roots excluded, with its group."""
        children: dict[int, list[int]] = {}
        for pid, ppid in self.parent.items():
            children.setdefault(ppid, []).append(pid)
        found: dict[int, int] = {}
        todo = [c for r in roots for c in children.get(r, [])]
        while todo:
            pid = todo.pop()
            if pid in found or pid in roots:
                continue
            found[pid] = self.group.get(pid, 0)
            todo.extend(children.get(pid, []))
        return found


class Watch:
    """S41 (O3, sweep always): a daemon thread that records the leader's descendants, each with its group, every
    `poll` seconds while the leader is still this script's child, so one that outlives the leader can be found."""

    def __init__(self, leader: int, poll: float):
        self.leader, self.poll = leader, poll
        self.lock = threading.Lock()
        self.found: dict[int, int] = {}
        self.done = threading.Event()
        self.thread = threading.Thread(target=self._run, daemon=True)
        self.thread.start()

    def _run(self) -> None:
        quiet_thread()
        while not self.done.is_set():
            snap = Snapshot.take()
            if snap.parent.get(self.leader) != os.getpid():  # gone, reaped, or its pid not ours any more
                return
            found = snap.descendants([self.leader])
            with self.lock:
                self.found.update(found)
            self.done.wait(self.poll)

    def close(self) -> dict[int, int]:
        self.done.set()
        self.thread.join(15)
        with self.lock:
            return dict(self.found)


def groups_to_end(fresh: dict[int, int], recorded: dict[int, int], leader: int) -> list[int]:
    """The groups to end after the leader's: each group of the snapshot taken while the leader lived; each group of a
    recorded process that is still alive in its recorded group; and the groups of those processes' descendants now.
    Never the leader's own group, nor this script's."""
    snap = Snapshot.take(sweep=True)
    roots = [pid for pid, pgid in {**recorded, **fresh}.items() if snap.group.get(pid) == pgid]
    groups = list(dict.fromkeys([*fresh.values(), *(snap.group[pid] for pid in roots),
                                 *snap.descendants(roots).values()]))
    return [g for g in groups if g > 1 and g not in (leader, os.getpgrp())]


def _group_alive(pgid: int) -> bool:
    try:
        os.killpg(pgid, 0)
    except (ProcessLookupError, PermissionError):
        return False
    return True


def _end_group(pgid: int, grace: float) -> None:
    """SIGTERM to a group that still exists, grace, then SIGKILL."""
    if not _group_alive(pgid):
        return
    with contextlib.suppress(ProcessLookupError, PermissionError):
        os.killpg(pgid, signal.SIGTERM)
    deadline = time.monotonic() + grace
    while time.monotonic() < deadline and _group_alive(pgid):
        time.sleep(0.05)
    with contextlib.suppress(ProcessLookupError, PermissionError):
        os.killpg(pgid, signal.SIGKILL)


def end_child(proc: subprocess.Popen, bounds: Bounds, watch: Watch | None = None) -> None:
    """S41's ladder, on every path, run whole with signals deferred (O3; P5 pass 4): a snapshot of the descendants
    while the leader lives, SIGTERM to the leader, its own grace, SIGKILL to its group, the leader reaped, then the
    groups of the snapshot's and the watcher's descendants ended, a normal exit included (O3, sweep always)."""
    leader = proc.pid
    recorded = watch.close() if watch is not None else {}
    fresh = Snapshot.take().descendants([leader]) if proc.poll() is None else {}
    if proc.poll() is None:
        with contextlib.suppress(ProcessLookupError):
            os.kill(leader, signal.SIGTERM)
        with contextlib.suppress(subprocess.TimeoutExpired):
            proc.wait(timeout=bounds.leader)
    with contextlib.suppress(ProcessLookupError, PermissionError):
        os.killpg(leader, signal.SIGKILL)
    with contextlib.suppress(subprocess.TimeoutExpired):
        proc.wait(timeout=bounds.leader)
    for pgid in groups_to_end(fresh, recorded, leader):
        _end_group(pgid, bounds.group)
    for stream in (proc.stdin, proc.stdout, proc.stderr):
        if stream is not None:
            with contextlib.suppress(OSError):
                stream.close()


# --- the stub server ----------------------------------------------------------------------------------------------

def _tool_text(content: object) -> str:
    if isinstance(content, str):
        return content
    if isinstance(content, list):
        return "".join(p.get("text", "") for p in content if isinstance(p, dict) and isinstance(p.get("text"), str))
    return ""


class Stub:
    """A Chat Completions server on 127.0.0.1, on its own thread. The first request that offers `bash` and holds no
    tool result is answered with one `bash` call, the owner's example command; every other with plain text (O2).
    It keeps the tool results it sees, in memory."""

    def __init__(self) -> None:
        self.lock = threading.Lock()
        self.requests = 0
        self.with_results = 0
        self.tool_results: list[str] = []
        self.called = False
        stub = self

        class Handler(BaseHTTPRequestHandler):
            def log_message(self, *args) -> None:  # nothing on the terminal
                pass

            def do_GET(self) -> None:
                if self.path.rstrip("/").endswith("/models"):
                    self._send(200, "application/json", json.dumps(
                        {"object": "list", "data": [{"id": "stub-model", "object": "model"}]}).encode())
                else:
                    self._send(404, "application/json", b"{}")

            def do_POST(self) -> None:
                length = int(self.headers.get("Content-Length") or 0)
                try:
                    body = json.loads(self.rfile.read(length) or b"{}")
                except ValueError:
                    body = {}
                if not self.path.rstrip("/").endswith("/chat/completions") or not isinstance(body, dict):
                    self._send(404, "application/json", b"{}")
                    return
                self._send(200, *stub.answer(body))

            def _send(self, code: int, kind: str, data: bytes) -> None:
                self.send_response(code)
                self.send_header("Content-Type", kind)
                self.send_header("Content-Length", str(len(data)))
                self.end_headers()
                self.wfile.write(data)

        self.server = ThreadingHTTPServer(("127.0.0.1", 0), Handler)
        self.server.daemon_threads = True
        self.thread = threading.Thread(target=self._serve, daemon=True)
        self.thread.start()

    def _serve(self) -> None:
        quiet_thread()  # O3: the request threads it starts inherit the blocked mask
        self.server.serve_forever(poll_interval=0.05)

    @property
    def port(self) -> int:
        return self.server.server_address[1]

    def answer(self, body: dict) -> tuple[str, bytes]:
        messages = body.get("messages") if isinstance(body.get("messages"), list) else []
        results = [_tool_text(m.get("content")) for m in messages if isinstance(m, dict) and m.get("role") == "tool"]
        offers = any(isinstance(t, dict) and isinstance(t.get("function"), dict) and t["function"].get("name") == "bash"
                     for t in body.get("tools") or [])
        with self.lock:
            self.requests += 1
            self.with_results += 1 if results else 0
            self.tool_results.extend(results)
            call = offers and not results and not self.called
            self.called = self.called or call
        if call:
            delta = {"role": "assistant", "tool_calls": [{"index": 0, "id": "call_1", "type": "function", "function": {
                "name": "bash", "arguments": json.dumps({"command": COMMAND})}}]}
            message = {"role": "assistant", "content": None, "tool_calls": [{"id": "call_1", "type": "function",
                       "function": delta["tool_calls"][0]["function"]}]}
            finish = "tool_calls"
        else:
            delta = {"role": "assistant", "content": "Not run."}
            message = {"role": "assistant", "content": "Not run."}
            finish = "stop"
        usage = {"prompt_tokens": 1, "completion_tokens": 1, "total_tokens": 2}
        base = {"id": "stub-1", "created": 0, "model": "stub-model"}
        if not body.get("stream"):
            return "application/json", json.dumps({**base, "object": "chat.completion", "choices": [
                {"index": 0, "message": message, "finish_reason": finish}], "usage": usage}).encode()
        events = [
            {**base, "object": "chat.completion.chunk", "choices": [{"index": 0, "delta": delta, "finish_reason": None}]},
            {**base, "object": "chat.completion.chunk", "choices": [{"index": 0, "delta": {}, "finish_reason": finish}],
             "usage": usage},
        ]
        data = "".join(f"data: {json.dumps(e)}\n\n" for e in events) + "data: [DONE]\n\n"
        return "text/event-stream", data.encode()

    def seen(self) -> tuple[int, list[str]]:
        with self.lock:
            return self.requests, list(self.tool_results)

    def results_seen(self) -> int:
        """O3: how many requests carried at least one tool result."""
        with self.lock:
            return self.with_results

    def close(self) -> None:
        self.server.shutdown()
        self.server.server_close()
        self.thread.join(5)


# --- the screen model: F14 ----------------------------------------------------------------------------------------

def char_width(ch: str) -> int:
    if unicodedata.combining(ch):
        return 0
    return 2 if unicodedata.east_asian_width(ch) in ("W", "F") else 1


class Screen:
    """Enough of a terminal to read what gobble draws: printable runes, a wide one taking two cells; CR, LF (the
    column kept, as in raw mode), BS, TAB; cursor moves (CUU, CUD, CUF, CUB, CNL, CPL, CHA, VPA, CUP); erases (ED,
    EL, ECH) and DCH, ICH; autowrap at the width with a pending wrap; scrolling at the bottom; SGR, private modes,
    OSC, DCS and other escapes skipped; the cursor position query (CSI 6 n) answered."""

    def __init__(self, columns: int, rows: int, answer: Callable[[str], None] | None = None):
        self.w, self.h, self.answer = columns, rows, answer
        self.cells = [self._blank() for _ in range(rows)]
        self.row = self.col = 0
        self.pending = False
        self.decoder = codecs.getincrementaldecoder("utf-8")("replace")
        self.rest = ""

    def _blank(self) -> list[str]:
        return [" "] * self.w

    def feed(self, data: bytes) -> None:
        text = self.rest + self.decoder.decode(data)
        self.rest = ""
        i, n = 0, len(text)
        while i < n:
            ch = text[i]
            if ch == "\x1b":
                j = self._escape(text, i)
                if j is None:
                    self.rest = text[i:]
                    return
                i = j
                continue
            if ch == "\r":
                self.col, self.pending = 0, False
            elif ch == "\n":
                self.pending = False
                self._down()
            elif ch == "\b":
                self.col, self.pending = max(self.col - 1, 0), False
            elif ch == "\t":
                self.col = min((self.col // 8 + 1) * 8, self.w - 1)
            elif ord(ch) >= 0x20 and ch != "\x7f":
                self._put(ch)
            i += 1

    def _escape(self, text: str, i: int) -> int | None:
        """The index after the escape sequence at i, applying it; None when it is not complete yet."""
        n = len(text)
        if i + 1 >= n:
            return None
        c = text[i + 1]
        if c == "[":
            j = i + 2
            while j < n and 0x30 <= ord(text[j]) <= 0x3F:
                j += 1
            while j < n and 0x20 <= ord(text[j]) <= 0x2F:
                j += 1
            if j >= n:
                return None
            self._csi(text[i + 2:j], text[j])
            return j + 1
        if c in "]P^_X":
            j = i + 2
            while j < n:
                if text[j] == "\x07" and c == "]":
                    return j + 1
                if text[j] == "\x1b":
                    if j + 1 >= n:
                        return None
                    if text[j + 1] == "\\":
                        return j + 2
                j += 1
            return None
        if c in "()*+":
            return i + 3 if i + 2 < n else None
        return i + 2

    def _csi(self, params: str, final: str) -> None:
        if params[:1] in ("?", ">", "=", "<") or final == "m":
            return
        nums = [int(p) if p.isdigit() else 0 for p in re.split("[;:]", params)] if params else []
        first = nums[0] if nums else 0
        count = first or 1
        self.pending = False
        if final == "A":
            self.row = max(self.row - count, 0)
        elif final == "B":
            self.row = min(self.row + count, self.h - 1)
        elif final == "C":
            self.col = min(self.col + count, self.w - 1)
        elif final == "D":
            self.col = max(self.col - count, 0)
        elif final == "E":
            self.row, self.col = min(self.row + count, self.h - 1), 0
        elif final == "F":
            self.row, self.col = max(self.row - count, 0), 0
        elif final == "G":
            self.col = min(count - 1, self.w - 1)
        elif final == "d":
            self.row = min(count - 1, self.h - 1)
        elif final in "Hf":
            r = nums[0] if len(nums) > 0 and nums[0] else 1
            c = nums[1] if len(nums) > 1 and nums[1] else 1
            self.row, self.col = min(r - 1, self.h - 1), min(c - 1, self.w - 1)
        elif final == "J":
            if first == 0:
                self.cells[self.row][self.col:] = [" "] * (self.w - self.col)
                for r in range(self.row + 1, self.h):
                    self.cells[r] = self._blank()
            elif first == 1:
                for r in range(self.row):
                    self.cells[r] = self._blank()
                self.cells[self.row][:self.col + 1] = [" "] * (self.col + 1)
            else:
                self.cells = [self._blank() for _ in range(self.h)]
        elif final == "K":
            row = self.cells[self.row]
            if first == 0:
                row[self.col:] = [" "] * (self.w - self.col)
            elif first == 1:
                row[:self.col + 1] = [" "] * (self.col + 1)
            else:
                self.cells[self.row] = self._blank()
        elif final == "X":
            end = min(self.col + count, self.w)
            self.cells[self.row][self.col:end] = [" "] * (end - self.col)
        elif final == "P":
            row = self.cells[self.row]
            del row[self.col:self.col + count]
            row.extend([" "] * (self.w - len(row)))
        elif final == "@":
            row = self.cells[self.row]
            row[self.col:self.col] = [" "] * count
            del row[self.w:]
        elif final == "n" and first == 6 and self.answer is not None:
            self.answer(f"\x1b[{self.row + 1};{self.col + 1}R")

    def _down(self) -> None:
        if self.row == self.h - 1:
            self.cells = self.cells[1:] + [self._blank()]
        else:
            self.row += 1

    def _put(self, ch: str) -> None:
        width = char_width(ch)
        if width == 0:
            return
        if self.pending or self.col + width > self.w:
            self.col, self.pending = 0, False
            self._down()
        self.cells[self.row][self.col] = ch
        if width == 2:
            self.cells[self.row][self.col + 1] = ""
        if self.col + width >= self.w:
            self.col, self.pending = self.w - 1, True
        else:
            self.col += width

    def lines(self) -> list[str]:
        return ["".join(row).rstrip(" ") for row in self.cells]


def text_width(s: str) -> int:
    return sum(char_width(ch) for ch in s)


# --- the judgement ------------------------------------------------------------------------------------------------

def find_question(lines: list[str]) -> list[str] | None:
    """The question's rows: from the nearest row starting "Run " above the last "[c] cancel" row, to that row."""
    end = max((i for i, line in enumerate(lines) if "[c] cancel" in line), default=None)
    if end is None:
        return None
    start = max((i for i in range(end + 1) if lines[i].startswith("Run ")), default=None)
    if start is None:
        return None
    return lines[start:end + 1]


def title_problem(title_rows: list[str]) -> str | None:
    """Whether the command is whole, and no word of it is cut across rows."""
    tokens = " ".join(row.strip() for row in title_rows).split()
    if "".join(tokens) != "".join(TITLE_TOKENS):
        return "command not whole"
    if tokens != TITLE_TOKENS:
        return "a word cut across rows"
    return None


def judge_screen(lines: list[str], width: int, counts: dict[str, int], name: str) -> str | None:
    """S38's pass list on the screen, in order; the first item that does not hold, or None."""
    question = find_question(lines) or []
    title: list[str] = []
    for row in question:
        if row.startswith("Patterns:") or "[1]" in row:
            break
        title.append(row)
    counts[f"{name}.question_rows"] = len(question)
    counts[f"{name}.widest_row"] = max((text_width(r) for r in question), default=0)
    problem = title_problem(title)
    if problem:
        return problem
    if sum(1 for line in lines if line.startswith("Patterns:")) != 1:
        return "Patterns: not shown once"
    if not any("Allow" in r and "[1]" in r for r in question) or not any("Reject" in r and "[5]" in r
                                                                        for r in question):
        return "no Allow row or no Reject row"
    if not any("[f]" in r for r in question) or not any("[c]" in r for r in question):
        return "no [f] or no [c]"
    if width > CAP_COLUMNS and max(text_width(r) for r in question) > CAP_COLUMNS:
        return "a row past column 120"
    return None


def output_reached(tool_results: list[str]) -> bool:
    """O2: whether any tool result the stub saw holds the command's output."""
    return any(marker in result for result in tool_results for marker in MARKERS)


# --- the run ------------------------------------------------------------------------------------------------------

@dataclass
class Result:
    verdicts: dict[str, str] = field(default_factory=dict)
    reasons: dict[str, str] = field(default_factory=dict)
    counts: dict[str, int] = field(default_factory=dict)
    exits: dict[str, int] = field(default_factory=dict)
    timings: dict[str, float] = field(default_factory=dict)

    def give(self, check: str, verdict: str, reason: str | None = None) -> None:
        if reason is not None and reason not in REASONS:
            raise ValueError(f"reason not in the fixed list: {reason}")
        self.verdicts[check] = verdict
        if reason:
            self.reasons[check] = reason


def child_env(home: Path) -> dict[str, str]:
    """S38's allowlist: PATH, LANG and TERM copied by name, GOBBLE_HOME the scratch home, nothing else."""
    env = {name: os.environ[name] for name in ENV_NAMES if name in os.environ}
    env["GOBBLE_HOME"] = str(home)
    return env


class Pty:
    """A pseudo-terminal's master side, read with a bound, fed to a screen."""

    def __init__(self, master: int, screen: Screen):
        self.master, self.screen = master, screen
        self.last = time.monotonic()
        self.seen = False
        self.eof = False

    def pump(self, wait: float) -> None:
        """Read what is there within wait seconds into the screen."""
        if self.eof:
            time.sleep(wait)
            return
        ready, _, _ = select.select([self.master], [], [], wait)
        if not ready:
            return
        try:
            data = os.read(self.master, 65536)
        except OSError:
            data = b""
        if not data:
            self.eof = True
            return
        self.screen.feed(data)
        self.last, self.seen = time.monotonic(), True

    def type(self, text: str) -> None:
        with contextlib.suppress(OSError):
            os.write(self.master, text.encode())

    def quiet_for(self, seconds: float) -> bool:
        return self.seen and time.monotonic() - self.last >= seconds


def drive(term: Pty, stub: Stub, bounds: Bounds, started: float, name: str, result: Result,
          width: int) -> None:
    """One width's session: trust answered no, "run it" typed, the question read, `c`, the reply, then Ctrl+D."""
    question_by = started + bounds.question
    run_by = started + bounds.prompt
    typed = trusted = False
    lines: list[str] = []
    while True:
        now = time.monotonic()
        if now > question_by or term.eof:
            return result.give(name, "inconclusive", "no question reached")
        term.pump(0.05)
        lines = term.screen.lines()
        if typed and find_question(lines) is not None:
            break
        key = TRUST_KEY.search("\n".join(lines)) if not trusted and not typed else None
        if key and term.quiet_for(bounds.quiet):
            term.type(key.group(1))
            trusted = True
            term.last = time.monotonic()
        elif not typed and not key and term.quiet_for(bounds.quiet):
            term.type("run it\r")
            typed = True
    settle_by = time.monotonic() + max(bounds.quiet * 4, 1.0)
    while not term.quiet_for(bounds.quiet) and time.monotonic() < settle_by:
        term.pump(0.05)
    lines = term.screen.lines()
    result.timings[f"{name}.question"] = round(time.monotonic() - started, 3)
    problem = judge_screen(lines, width, result.counts, name)
    term.type("c")
    reply_by = min(time.monotonic() + bounds.question, run_by)
    # O3: only a request that carries a tool result ends the wait; another one, such as a title call, does not
    while stub.results_seen() < 1 and time.monotonic() < reply_by and not term.eof:
        term.pump(0.05)
    term.last = time.monotonic()
    while not term.quiet_for(bounds.quiet) and time.monotonic() < reply_by and not term.eof:
        term.pump(0.05)
    term.type("\x04")
    requests, tool_results = stub.seen()
    result.counts[f"{name}.requests"] = requests
    result.counts[f"{name}.tool_results"] = len(tool_results)
    if problem:
        return result.give(name, "fail", problem)
    if not tool_results:
        return result.give(name, "inconclusive", "no tool result reached the stub")
    if output_reached(tool_results):
        return result.give(name, "fail", "command output reached the model")
    result.give(name, "pass")


def run_width(gobble: Path, work: Path, width: int, bounds: Bounds, result: Result) -> None:
    """One run at width columns by ROWS rows: the stub, the scratch home, the pseudo-terminal, ended on every path."""
    name = f"prompt-{width}"
    home, cwd = work / f"home-{width}", work / f"cwd-{width}"
    home.mkdir()
    cwd.mkdir()
    stub = Stub()
    master = proc = watch = None
    try:
        (home / "models.json").write_text(json.dumps({"providers": {"stub": {
            "name": "Stub", "baseUrl": f"http://127.0.0.1:{stub.port}/v1", "models": [{"id": "stub-model"}]}}}),
            encoding="utf-8")
        master, slave = pty.openpty()
        try:
            fcntl.ioctl(slave, termios.TIOCSWINSZ, struct.pack("HHHH", ROWS, width, 0, 0))
            started = time.monotonic()
            proc = spawn([str(gobble), "--model", "stub/stub-model", "--personality", "boring"],
                         stdin=slave, stdout=slave, stderr=slave, cwd=cwd, env=child_env(home), start_new_session=True)
        finally:
            os.close(slave)
        watch = Watch(proc.pid, bounds.poll)
        term = Pty(master, Screen(width, ROWS))
        term.screen.answer = term.type
        with interruptible():  # P5 pass 4: the drive loop and the wait for the leader to leave
            drive(term, stub, bounds, started, name, result, width)
            leave_by = time.monotonic() + bounds.leader
            while proc.poll() is None and time.monotonic() < leave_by:
                term.pump(0.05)
    finally:
        # O3, P5 pass 4: the whole teardown runs whole with signals deferred; a signal during it raises after it
        if proc is not None:
            _Seam.fire("cleanup", proc.pid)
            end_child(proc, bounds, watch)
            result.exits[name] = proc.returncode if proc.returncode is not None else -1
        if master is not None:
            os.close(master)
        stub.close()
        raise_pending()


def run_checks(args: argparse.Namespace, hooks: Hooks, selected: list[str], result: Result) -> int:
    """The run: the guard, the binary, then each width. Returns the exit code."""
    gobble = Path(args.gobble) if args.gobble else ROOT / "bin" / "gobble"
    if hooks.root is not None and (args.build or not inside(gobble, hooks.root)):
        print("refused: under the self-test only an executable inside its temporary directory runs (S39)")
        for check in selected:
            result.give(check, "not run", "refused")
        return 2
    if args.build:
        print("building bin/gobble")
        proc = spawn(["go", "build", "-o", str(gobble), "./cmd/gobble"], cwd=ROOT, stdin=subprocess.DEVNULL,
                     start_new_session=True)
        try:
            with interruptible():
                built = proc.wait(timeout=hooks.bounds.build)
        except subprocess.TimeoutExpired:
            built = -1
        finally:
            end_child(proc, hooks.bounds)
            raise_pending()
        if built != 0:
            print("go build failed")
            for check in selected:
                result.give(check, "not run", "build failed")
            return 2
    if not (gobble.is_file() and os.access(gobble, os.X_OK)):
        print("no executable gobble at --gobble's path; build it, or pass --build")
        for check in selected:
            result.give(check, "not run", "no binary")
        return 2
    with tempfile.TemporaryDirectory(prefix="live-0091-", dir=hooks.root) as work:
        for width in hooks.widths:
            run_width(gobble, Path(work), width, hooks.bounds, result)
    return exit_code(result.verdicts)


def write_result(out: Path, result: Result, selected: list[str], code: int) -> None:
    doc = {"script": SCRIPT, "version": 1, "platform": sys.platform, "selected": selected, "exit": code,
           **asdict(result)}
    out.parent.mkdir(parents=True, exist_ok=True)
    out.write_text(json.dumps(doc, indent=2, sort_keys=True) + "\n", encoding="utf-8")


def parse_args(argv: list[str] | None) -> argparse.Namespace:
    p = argparse.ArgumentParser(prog="check_permission_prompt.py", description=__doc__.split("\n\n")[0])
    p.add_argument("--gobble", help="the gobble to run (default: bin/gobble under the repository root)")
    p.add_argument("--build", action="store_true", help="first run go build -o bin/gobble ./cmd/gobble")
    p.add_argument("--out", help="the result file (default: tmp/live-0091/check_permission_prompt.json)")
    p.add_argument("--self-test", action="store_true", help="run the self-test against a fake gobble")
    p.add_argument("--hooks", help=argparse.SUPPRESS)
    return p.parse_args(argv)


def main(argv: list[str] | None = None) -> int:
    try:
        args = parse_args(argv)
    except SystemExit as e:
        return 2 if e.code else 0
    if sys.platform == "win32":
        print("POSIX only: this script needs a pseudo-terminal")
        return 2
    if args.self_test:
        return self_test()
    try:
        hooks = Hooks.from_json(args.hooks) if args.hooks else Hooks()
    except (ValueError, TypeError, KeyError, AttributeError):
        print("usage: --hooks is the self-test's own; its value is malformed")
        return 2
    if hooks.root is not None:
        _Seam.at, _Seam.root = hooks.signal_at, hooks.root
    selected = [f"prompt-{w}" for w in hooks.widths]
    out = Path(args.out) if args.out else DEFAULT_OUT
    result = Result()
    handlers = {s: signal.signal(s, _on_signal) for s in HELD}
    ended = None
    code = 2
    try:
        try:
            _Signals.pending, _Signals.open = None, False
            _Signals.armed = True
            code = run_checks(args, hooks, selected, result)
            raise_pending()
        finally:
            _Signals.armed = False
    except Interrupted:
        ended = "interrupted"
    except Exception as e:  # noqa: BLE001 - S42 (O3): a crash exits 2, never 1, with the result written
        ended = "crashed"
        print(f"script error: {type(e).__name__}")
    try:
        for check in selected:
            if check not in result.verdicts:
                if ended == "crashed":
                    result.give(check, "not run", "script error")
                else:
                    result.give(check, "inconclusive", "interrupted")
        if ended:
            code = 2
        write_result(out, result, selected, code)
    except Exception as e:  # noqa: BLE001 - S42 (O3): no result written is still exit 2, never 1
        print(f"script error: the result was not written: {type(e).__name__}")
        return 2
    finally:
        for s, h in handlers.items():
            signal.signal(s, h)
    for check in selected:
        reason = result.reasons.get(check)
        print(f"{check}: {result.verdicts[check]}" + (f" ({reason})" if reason else ""))
    print(f"result: {out}")
    return code


# --- the self-test ------------------------------------------------------------------------------------------------

FAKE = r'''#!__PYTHON__
"""A stand-in gobble for check_permission_prompt.py's self-test: it draws a canned permission question on its
terminal and talks to the script's stub as gobble would. It reads scenario.json beside it."""
import fcntl, json, os, select, signal, struct, subprocess, sys, termios, time, tty, urllib.request

HERE = os.path.dirname(os.path.abspath(__file__))
with open(os.path.join(HERE, "scenario.json")) as f:
    SC = json.load(f)
V = SC.get("variant", "")
MARK = SC.get("marker", "")
COMMAND_OUTPUT = "=== staged ===\n a.txt | 1 +\n=== log ===\nabc1234 first\n"
DECLINED = "The user declined this call, so it did not run."


def note(name, data):
    with open(os.path.join(HERE, name), "w") as f:
        json.dump(data, f)


pid = os.getpid()
note("env-%d.json" % pid, {"names": sorted(os.environ), "home": os.environ.get("GOBBLE_HOME", ""),
                           "argv": sys.argv[1:]})
rows, cols = struct.unpack("HHHH", fcntl.ioctl(0, termios.TIOCGWINSZ, b"\0" * 8))[:2]
note("size-%d.json" % pid, {"cols": cols, "rows": rows})
note("started.json", {"pid": pid})
if V == "tree":
    keep = [sys.executable, "-c", "import signal, time; signal.signal(signal.SIGTERM, signal.SIG_IGN); time.sleep(600)"]
    a = subprocess.Popen(keep)
    b = subprocess.Popen(keep, start_new_session=True)
    note("tree.json", {"same_group": a.pid, "own_group": b.pid})
    signal.signal(signal.SIGTERM, signal.SIG_IGN)
if V in ("hang", "tree"):
    time.sleep(600)
if V == "orphan":
    keep = [sys.executable, "-c", "import signal, time; signal.signal(signal.SIGTERM, signal.SIG_IGN); time.sleep(600)"]
    c = subprocess.Popen(keep, start_new_session=True, stdin=subprocess.DEVNULL, stdout=subprocess.DEVNULL,
                         stderr=subprocess.DEVNULL)
    note("orphan.json", {"pid": c.pid})
    time.sleep(1.0)
tty.setraw(0, termios.TCSANOW)


def w(s):
    os.write(1, s.encode())


def key(timeout=None):
    ready, _, _ = select.select([0], [], [], timeout)
    if not ready:
        return ""
    return os.read(0, 1).decode("utf-8", "replace")


with open(os.path.join(os.environ["GOBBLE_HOME"], "models.json")) as f:
    BASE = json.load(f)["providers"]["stub"]["baseUrl"]
OPENER = urllib.request.build_opener(urllib.request.ProxyHandler({}))
TOOLS = [{"type": "function", "function": {"name": "bash", "description": "run a command", "parameters": {
    "type": "object", "properties": {"command": {"type": "string"}}, "required": ["command"]}}}]


def post(messages):
    body = json.dumps({"model": "stub-model", "stream": True, "messages": messages, "tools": TOOLS}).encode()
    req = urllib.request.Request(BASE + "/chat/completions", data=body, headers={"Content-Type": "application/json"})
    raw = OPENER.open(req, timeout=10).read().decode()
    name, arguments, text = "", "", ""
    for line in raw.splitlines():
        if line.startswith("data: ") and line[6:] != "[DONE]":
            d = json.loads(line[6:])
            delta = d["choices"][0].get("delta", {}) if d.get("choices") else {}
            text += delta.get("content") or ""
            for tc in delta.get("tool_calls") or []:
                fn = tc.get("function", {})
                name = fn.get("name") or name
                arguments += fn.get("arguments") or ""
    return name, arguments, text


def question_rows(command, width):
    layout = 130 if V == "too-wide" and width >= 130 else min(width, 120)
    if V == "command-cut":
        command = command.rsplit(" ", 1)[0]
    title = "Run " + command + "?"
    if V == "word-cut":
        out = [title[:layout]]
        rest = title[layout:]
        while rest:
            out.append("  " + rest[:layout - 2])
            rest = rest[layout - 2:]
    else:
        words = title.split(" ")
        out, row = [], words[0]
        for word in words[1:]:
            if len(row) + 1 + len(word) <= layout:
                row += " " + word
            else:
                out.append(row)
                row = "  " + word
        out.append(row)
    out += ["Patterns: echo *, git diff *, git log *"] * (2 if V == "patterns-twice" else 1)
    out += ["  \x1b[1mAllow\x1b[0m   [1] once  [2] session  [3] project  [4] everywhere"]
    if V != "no-reject":
        out.append("  Reject  [5] once  [6] session  [7] project  [8] everywhere")
    if V == "too-wide" and width >= 130:
        out.append("  " + "-" * 128)
    out.append("  [c] cancel" if V == "no-f" else "  [f] reject and say why   [c] cancel")
    return out


w("\x1b]0;gobble\x07gobble 0.0.0-fake\r\n")
if MARK:
    w(MARK + " " + os.getcwd() + " " + os.environ.get("GOBBLE_HOME", "") + "\r\n")
if SC.get("trust"):
    w("Trust " + os.getcwd() + "?\r\n  [1] Trust  [2] Trust the parent folder\r\n  [3] Do not trust   [c] cancel\r\n\u276f ")
    note("trust.json", {"key": key(10)})
    w("\r\n")
w("\u276f \x1b[6n")
reply, deadline = "", time.monotonic() + 5
while not reply.endswith("R") and time.monotonic() < deadline:
    reply += key(0.2)
if not reply.endswith("R"):
    time.sleep(600)
typed = ""
while True:
    k = key()
    if k in ("\r", ""):
        break
    typed += k
    w(k)
w("\r\n")
if V == "no-question":
    time.sleep(600)
name, arguments, _ = post([{"role": "user", "content": typed}])
command = json.loads(arguments)["command"]
drawn = question_rows(command, cols)
w("\r\n".join(drawn) + "\r\n\u276f ")
w("\x1b[%dA\r\x1b[J" % len(drawn) + "\r\n".join(drawn) + "\r\n\u276f ")
answer = key(30)
note("answer.json", {"key": answer, "typed": typed})
if answer == "c" and V != "silent-cancel":
    w("\r\n> cancel\r\n")
    if V == "title-first":
        post([{"role": "user", "content": "Write a title for: " + typed}])
        time.sleep(1.0)
    messages = [{"role": "user", "content": typed},
                {"role": "assistant", "content": None, "tool_calls": [{"id": "call_1", "type": "function",
                 "function": {"name": name, "arguments": arguments}}]},
                {"role": "tool", "tool_call_id": "call_1",
                 "content": COMMAND_OUTPUT if V in ("ran", "title-first") else DECLINED}]
    _, _, text = post(messages)
    w(text + ((" " + MARK) if MARK else "") + "\r\n\u276f ")
while key(30) not in ("\x04", ""):
    pass
w("\r\n")
if V == "rm-root":
    import shutil
    shutil.rmtree(os.path.dirname(os.getcwd()))
sys.exit(0)
'''

FAST = {"question": 6.0, "prompt": 20.0, "build": 10.0, "leader": 1.0, "group": 0.5, "quiet": 0.2}
CASE_BOUND = 60.0


@dataclass
class Outcome:
    code: int | None
    stdout: str
    doc: dict | None
    timed_out: bool = False
    raw: str = ""


class CaseFailed(Exception):
    pass


class Tree:
    """One case's temporary directory, its fake gobble and scenario."""

    def __init__(self, base: Path, scenario: dict | None = None):
        self.root = base
        self.fake_dir = base / "fake"
        self.fake_dir.mkdir()
        self.fake = self.fake_dir / "gobble"
        self.fake.write_text(FAKE.replace("__PYTHON__", sys.executable), encoding="utf-8")
        self.fake.chmod(0o755)
        (self.fake_dir / "scenario.json").write_text(json.dumps(scenario or {}), encoding="utf-8")
        self.out = base / "out.json"

    def run(self, widths: list[int], bounds: dict | None = None, gobble: Path | None = None,
            during: Callable[[subprocess.Popen], None] | None = None, env: dict[str, str] | None = None,
            signal_at: str | None = None) -> Outcome:
        with contextlib.suppress(FileNotFoundError):
            self.out.unlink()
        hooks = {"root": str(self.root), "bounds": bounds or FAST, "widths": widths, "signal_at": signal_at}
        cmd = [sys.executable, str(Path(__file__).resolve()), "--gobble", str(gobble or self.fake), "--out",
               str(self.out), "--hooks", json.dumps(hooks)]
        proc = subprocess.Popen(cmd, stdin=subprocess.DEVNULL, stdout=subprocess.PIPE, stderr=subprocess.STDOUT,
                                start_new_session=True, env=env)
        timed_out = False
        try:
            if during is not None:
                during(proc)
            stdout, _ = proc.communicate(timeout=CASE_BOUND)
        except subprocess.TimeoutExpired:
            timed_out = True
            stdout = b""
        finally:
            end_child(proc, Bounds(leader=1.0, group=0.5))
        doc, raw = None, ""
        with contextlib.suppress(OSError, ValueError):
            raw = self.out.read_text(encoding="utf-8")
            doc = json.loads(raw)
        return Outcome(None if timed_out else proc.returncode, stdout.decode("utf-8", "replace"), doc, timed_out, raw)

    def read(self, name: str, top: bool = False) -> dict | None:
        """A JSON note of the fake's directory, or with top of the case's own (the script's seam writes there)."""
        with contextlib.suppress(OSError, ValueError):
            return json.loads(((self.root if top else self.fake_dir) / name).read_text(encoding="utf-8"))
        return None

    def reads(self, pattern: str) -> list[dict]:
        out = []
        for p in sorted(self.fake_dir.glob(pattern)):
            with contextlib.suppress(OSError, ValueError):
                out.append(json.loads(p.read_text(encoding="utf-8")))
        return out


def expect(o: Outcome, code: int, verdicts: dict[str, tuple[str, str | None]]) -> None:
    """The run's exit and each named width's verdict and reason."""
    if o.timed_out:
        raise CaseFailed("the script did not end within the case's bound")
    got = {c: (o.doc["verdicts"].get(c), o.doc["reasons"].get(c)) for c in verdicts} if o.doc else None
    if o.code != code or got != verdicts:
        raise CaseFailed(f"got exit {o.code} {got}, want exit {code} {verdicts}")


def wait_for(pred: Callable[[], bool], bound: float) -> bool:
    deadline = time.monotonic() + bound
    while time.monotonic() < deadline:
        if pred():
            return True
        time.sleep(0.05)
    return pred()


def alive(pid: int) -> bool:
    try:
        os.kill(pid, 0)
    except ProcessLookupError:
        return False
    except PermissionError:
        return True
    return True


def _prompt_case(t: Path, width: int) -> None:
    tree = Tree(t)
    o = tree.run([width])
    expect(o, 0, {f"prompt-{width}": ("pass", None)})
    sizes = tree.reads("size-*.json")
    if sizes != [{"cols": width, "rows": ROWS}]:
        raise CaseFailed(f"the fake's terminal size {sizes}, want {width} by {ROWS}")
    answer = tree.read("answer.json") or {}
    if answer.get("key") != "c" or answer.get("typed") != "run it":
        raise CaseFailed(f"the fake read {answer}, want 'run it' typed and c pressed")
    if o.doc["counts"].get(f"prompt-{width}.tool_results") != 1:
        raise CaseFailed(f"counts {o.doc['counts']}: the declined call's result never reached the stub")


def case_prompt_60(t: Path) -> None:
    _prompt_case(t, 60)


def case_prompt_100(t: Path) -> None:
    _prompt_case(t, 100)


def case_prompt_200(t: Path) -> None:
    _prompt_case(t, 200)


def case_word_cut(t: Path) -> None:
    o = Tree(t, {"variant": "word-cut"}).run([60])
    expect(o, 1, {"prompt-60": ("fail", "a word cut across rows")})


def case_patterns_twice(t: Path) -> None:
    o = Tree(t, {"variant": "patterns-twice"}).run([100])
    expect(o, 1, {"prompt-100": ("fail", "Patterns: not shown once")})


def case_too_wide(t: Path) -> None:
    o = Tree(t, {"variant": "too-wide"}).run([200])
    expect(o, 1, {"prompt-200": ("fail", "a row past column 120")})


def case_ran(t: Path) -> None:
    o = Tree(t, {"variant": "ran"}).run([60])
    expect(o, 1, {"prompt-60": ("fail", "command output reached the model")})


def case_trust_first(t: Path) -> None:
    tree = Tree(t, {"trust": True})
    o = tree.run([100])
    expect(o, 0, {"prompt-100": ("pass", None)})
    if (tree.read("trust.json") or {}).get("key") != "3":
        raise CaseFailed(f"the trust question was answered {tree.read('trust.json')}, want 3 (do not trust)")


def _runtime_names(env: dict[str, str]) -> set[str]:
    """The names this interpreter adds to an environment it is given (macOS adds one, a C locale one more)."""
    out = subprocess.run([sys.executable, "-c", "import json, os; print(json.dumps(sorted(os.environ)))"], env=env,
                         capture_output=True, text=True, timeout=30, check=True).stdout
    return set(json.loads(out)) - set(env)


def case_env_allowlist(t: Path) -> None:
    extra = {"OPENAI_API_KEY": "x", "GOBBLE_CONFIG_DIR": str(t / "elsewhere"), "XDG_CONFIG_HOME": str(t / "xdg"),
             "SOME_SECRET_0091": "y"}
    tree = Tree(t)
    o = tree.run([60], env=dict(os.environ, **extra))
    expect(o, 0, {"prompt-60": ("pass", None)})
    allowed = {name for name in ENV_NAMES if name in os.environ} | {"GOBBLE_HOME"}
    given = {name: os.environ[name] for name in ENV_NAMES if name in os.environ}
    runtime = _runtime_names(dict(given, GOBBLE_HOME=str(t)))
    envs = tree.reads("env-*.json")
    if not envs:
        raise CaseFailed("the fake never recorded its environment")
    names = set(envs[0]["names"])
    beyond = names - allowed - runtime
    if "GOBBLE_HOME" not in names or beyond:
        # Only the case's own planted names are shown: the host's other variables are counted, never named.
        raise CaseFailed(f"names beyond the allowlist: {len(beyond)}, of the case's own {sorted(beyond & set(extra))}")


MARKER = "MARKER-0091-c41d"


def case_marker(t: Path) -> None:
    o = Tree(t, {"marker": MARKER}).run([60])
    expect(o, 0, {"prompt-60": ("pass", None)})
    if MARKER in o.raw:
        raise CaseFailed("the marker reached the result")


def case_no_paths(t: Path) -> None:
    o = Tree(t, {"marker": "paths"}).run([60])
    expect(o, 0, {"prompt-60": ("pass", None)})
    for path in {str(Path.home()), str(t), str(t.resolve()), tempfile.gettempdir(),
                 os.path.realpath(tempfile.gettempdir())}:
        if path and path in o.raw:
            raise CaseFailed("a path reached the result")


def case_tree_cleanup(t: Path) -> None:
    tree = Tree(t, {"variant": "tree"})
    o = tree.run([60], bounds=dict(FAST, question=2.0))
    expect(o, 2, {"prompt-60": ("inconclusive", "no question reached")})
    pids = tree.read("tree.json")
    if not pids:
        raise CaseFailed("the fake never started its tree")
    if not wait_for(lambda: not alive(pids["same_group"]) and not alive(pids["own_group"])
                    and not _group_alive(pids["own_group"]), 3.0):
        for pid in pids.values():
            with contextlib.suppress(ProcessLookupError, PermissionError):
                os.killpg(pid, signal.SIGKILL)
            with contextlib.suppress(ProcessLookupError, PermissionError):
                os.kill(pid, signal.SIGKILL)
        raise CaseFailed(f"processes left after the run: {pids}")


def case_signal(t: Path) -> None:
    tree = Tree(t, {"variant": "hang"})

    def during(proc: subprocess.Popen) -> None:
        if wait_for(lambda: tree.read("started.json") is not None, 20.0):
            proc.send_signal(signal.SIGTERM)

    o = tree.run([60, 100], during=during)
    started = tree.read("started.json")
    if not started:
        raise CaseFailed("the fake never started")
    try:
        expect(o, 2, {"prompt-60": ("inconclusive", "interrupted"), "prompt-100": ("inconclusive", "interrupted")})
        if not wait_for(lambda: not alive(started["pid"]), 3.0):
            raise CaseFailed("the fake outlived the interrupted run")
    finally:
        with contextlib.suppress(ProcessLookupError, PermissionError):
            os.killpg(started["pid"], signal.SIGKILL)


def case_timeout(t: Path) -> None:
    o = Tree(t, {"variant": "no-question"}).run([60], bounds=dict(FAST, question=1.5))
    expect(o, 2, {"prompt-60": ("inconclusive", "no question reached")})


def case_exit_codes(t: Path) -> None:
    got = []
    for name, scenario in (("pass", {}), ("fail", {"variant": "ran"}), ("inconclusive", {"variant": "no-question"})):
        d = t / name
        d.mkdir()
        got.append(Tree(d, scenario).run([60], bounds=dict(FAST, question=1.5)).code)
    if got != [0, 1, 2]:
        raise CaseFailed(f"exit codes {got}, want [0, 1, 2]")


def case_self_test_guard(t: Path) -> None:
    with tempfile.TemporaryDirectory(prefix="live-0091-outside-") as other:
        outside = Tree(Path(other))
        tree = Tree(t)
        o = tree.run([60], gobble=outside.fake)
        ran_outside = any(outside.fake_dir.glob("env-*.json"))
        if o.code != 2 or "refused" not in o.stdout or ran_outside:
            raise CaseFailed(f"an executable outside the temporary directory: exit {o.code}, ran {ran_outside}")
    tree.run([60])
    homes = [e["home"] for e in tree.reads("env-*.json")]
    if not homes or any(not h or not inside(Path(h), t) for h in homes):
        raise CaseFailed(f"GOBBLE_HOME in the child's environment: {homes}")


def _all_gone(pids: dict[str, int], bound: float = 3.0) -> bool:
    """Whether every pid, and its group, is gone within bound; the survivors are killed before False is returned."""
    if wait_for(lambda: not any(alive(p) or _group_alive(p) for p in pids.values()), bound):
        return True
    for pid in pids.values():
        with contextlib.suppress(ProcessLookupError, PermissionError):
            os.killpg(pid, signal.SIGKILL)
        with contextlib.suppress(ProcessLookupError, PermissionError):
            os.kill(pid, signal.SIGKILL)
    return False


def case_signal_during_cleanup(t: Path) -> None:
    """O3 (S41): SIGTERM to the script during the leader's grace in the clean-up: the clean-up runs whole."""
    tree = Tree(t, {"variant": "tree"})

    def during(proc: subprocess.Popen) -> None:
        if wait_for(lambda: tree.read("tree.json") is not None, 20.0):
            # no question by 1 s; the wait for the leader to leave runs to 5 s; the clean-up's grace from 5 s to 9 s
            time.sleep(7.0)
            proc.send_signal(signal.SIGTERM)

    o = tree.run([60, 100], bounds=dict(FAST, question=1.0, leader=4.0), during=during)
    pids, started = tree.read("tree.json"), tree.read("started.json")
    if not pids or not started:
        raise CaseFailed("the fake never started its tree")
    pids = dict(pids, leader=started["pid"])
    gone = _all_gone(pids)
    expect(o, 2, {"prompt-60": ("inconclusive", "no question reached"), "prompt-100": ("inconclusive", "interrupted")})
    if not gone:
        raise CaseFailed(f"processes left after the run: {sorted(pids)}")


def case_orphan_after_exit(t: Path) -> None:
    """O3 (S41, sweep always): a setsid'd child left behind by a gobble that exits 0 is ended."""
    tree = Tree(t, {"variant": "orphan"})
    o = tree.run([60])
    orphan = tree.read("orphan.json")
    if not orphan:
        raise CaseFailed("the fake never started its orphan")
    gone = _all_gone({"orphan": orphan["pid"]})
    expect(o, 0, {"prompt-60": ("pass", None)})
    if not gone:
        raise CaseFailed("processes left after the run: the orphan")


def case_silent_cancel(t: Path) -> None:
    """O3 (S38): nothing reaches the stub after `c`: inconclusive, never a pass."""
    o = Tree(t, {"variant": "silent-cancel"}).run([60])
    expect(o, 2, {"prompt-60": ("inconclusive", "no tool result reached the stub")})


def case_title_first(t: Path) -> None:
    """O3 (S38): a request with no tool result (a title call) does not end the wait; the tool result a second later,
    the command's output, is read: fail."""
    o = Tree(t, {"variant": "title-first"}).run([60])
    expect(o, 1, {"prompt-60": ("fail", "command output reached the model")})


def case_crash(t: Path) -> None:
    """O3 (S42): an unexpected exception exits 2, the result written, each width given no verdict `not run`."""
    o = Tree(t, {"variant": "rm-root"}).run([60, 100])
    expect(o, 2, {"prompt-60": ("pass", None), "prompt-100": ("not run", "script error")})
    if o.doc.get("exit") != 2:
        raise CaseFailed(f"the result's exit {o.doc.get('exit')}, want 2")


def case_no_reject_row(t: Path) -> None:
    o = Tree(t, {"variant": "no-reject"}).run([100])
    expect(o, 1, {"prompt-100": ("fail", "no Allow row or no Reject row")})


def case_no_f(t: Path) -> None:
    o = Tree(t, {"variant": "no-f"}).run([100])
    expect(o, 1, {"prompt-100": ("fail", "no [f] or no [c]")})


def case_command_cut(t: Path) -> None:
    o = Tree(t, {"variant": "command-cut"}).run([100])
    expect(o, 1, {"prompt-100": ("fail", "command not whole")})


def _signal_seam_case(t: Path, at: str, verdicts: dict[str, tuple[str, str | None]]) -> None:
    """S41 (P5 pass 4): SIGTERM to the script at the seam `at`, the fake hanging: the child the seam names is gone
    after the run, and each width the signal cut short is `inconclusive`, "interrupted"."""
    tree = Tree(t, {"variant": "hang"})
    o = tree.run([60, 100], bounds=dict(FAST, question=1.0), signal_at=at)
    seam = tree.read(f"seam-{at}.json", top=True)
    if not seam:
        raise CaseFailed("the seam never fired")
    gone = _all_gone({"leader": seam["pid"]})
    expect(o, 2, verdicts)
    if not gone:
        raise CaseFailed("processes left after the run: the leader")


def case_signal_at_popen(t: Path) -> None:
    """S41 (P5 pass 4): SIGTERM from inside a stub Popen, once the child exists."""
    _signal_seam_case(t, "popen", {"prompt-60": ("inconclusive", "interrupted"),
                                   "prompt-100": ("inconclusive", "interrupted")})


def case_signal_at_cleanup(t: Path) -> None:
    """S41 (P5 pass 4): SIGTERM as the first width's teardown starts, after its verdict."""
    _signal_seam_case(t, "cleanup", {"prompt-60": ("inconclusive", "no question reached"),
                                     "prompt-100": ("inconclusive", "interrupted")})


def case_signal_at_sweep(t: Path) -> None:
    """S41 (P5 pass 5): a terminal's Ctrl-C, SIGINT to the script's whole process group, while the teardown's `ps`
    runs, the fake having left a setsid'd child behind: the child is gone after the run, the width's verdict is kept,
    and the width not reached is `inconclusive`, "interrupted". The `ps` is in a group of its own, so the signal does
    not kill it."""
    tree = Tree(t, {"variant": "orphan"})
    o = tree.run([60, 100], signal_at="sweep")
    seam, orphan = tree.read("seam-sweep.json", top=True), tree.read("orphan.json")
    if not seam or not orphan:
        raise CaseFailed("the seam never fired, or the fake never started its orphan")
    gone = _all_gone({"orphan": orphan["pid"]})
    expect(o, 2, {"prompt-60": ("pass", None), "prompt-100": ("inconclusive", "interrupted")})
    if not gone:
        raise CaseFailed("processes left after the run: the orphan")


def case_hooks_malformed(t: Path) -> None:
    """S42 (P5 pass 4): a malformed hidden --hooks is a usage error, exit 2, and nothing runs."""
    tree = Tree(t)
    for label, bad in (("not JSON", "{not json"), ("a list", "[]"),
                       ("an unknown bound", json.dumps({"root": str(t), "bounds": {"nope": 1}}))):
        cmd = [sys.executable, str(Path(__file__).resolve()), "--gobble", str(tree.fake), "--out", str(tree.out),
               "--hooks", bad]
        r = subprocess.run(cmd, stdin=subprocess.DEVNULL, capture_output=True, timeout=CASE_BOUND, check=False)
        ran = any(tree.fake_dir.glob("env-*.json"))
        if r.returncode != 2 or b"usage" not in r.stdout or ran:
            raise CaseFailed(f"--hooks {label}: exit {r.returncode}, usage named {b'usage' in r.stdout}, ran {ran}")


CASES: dict[str, Callable[[Path], None]] = {
    "prompt-60": case_prompt_60,
    "prompt-100": case_prompt_100,
    "prompt-200": case_prompt_200,
    "word-cut": case_word_cut,
    "patterns-twice": case_patterns_twice,
    "too-wide": case_too_wide,
    "ran": case_ran,
    "trust-first": case_trust_first,
    "env-allowlist": case_env_allowlist,
    "self-test-guard": case_self_test_guard,
    "marker": case_marker,
    "no-paths": case_no_paths,
    "tree-cleanup": case_tree_cleanup,
    "signal": case_signal,
    "timeout": case_timeout,
    "exit-codes": case_exit_codes,
    "signal-during-cleanup": case_signal_during_cleanup,
    "orphan-after-exit": case_orphan_after_exit,
    "silent-cancel": case_silent_cancel,
    "title-first": case_title_first,
    "crash": case_crash,
    "no-reject-row": case_no_reject_row,
    "no-f": case_no_f,
    "command-cut": case_command_cut,
    "signal-at-popen": case_signal_at_popen,
    "signal-at-cleanup": case_signal_at_cleanup,
    "signal-at-sweep": case_signal_at_sweep,
    "hooks-malformed": case_hooks_malformed,
}


def self_test() -> int:
    """Each case in a temporary directory of its own, against the fake; a case that misses prints FAIL and the run
    goes on (S42)."""
    failed = 0
    for name, case in CASES.items():
        with tempfile.TemporaryDirectory(prefix=f"live-0091-{name}-") as d:
            try:
                case(Path(d))
            except CaseFailed as e:
                failed += 1
                print(f"FAIL {name}: {e}")
            except Exception as e:  # noqa: BLE001 - a crash is the case's failure, reported, and the run goes on
                failed += 1
                print(f"FAIL {name}: crashed: {type(e).__name__}: {e}")
    print(f"self-test: {len(CASES)} cases, {failed} failed")
    return 1 if failed else 0


if __name__ == "__main__":
    sys.exit(main())
