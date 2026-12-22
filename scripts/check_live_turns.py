#!/usr/bin/env python3
"""The owner's live turns for 0031-PLAN P2 and 0036-PLAN P7.

Decided by docs/decisions/0091-MADR-reconcile-record-status-with-the-code.md (S37, S39 to S43, S47, S48; O1), built by
its PLAN's P5. The owner runs it on the macOS machine; an agent runs only --self-test (S39):

  python3 scripts/check_live_turns.py [--build] [--gobble PATH] [--out FILE] [--only CHECK,...]
                                      [--chat-server ID] [--claude-model ID] [--openai-model ID]
  python3 scripts/check_live_turns.py --self-test

Four checks, each a print-mode turn (`-p --output-format stream-json --no-session --no-context-files --no-skills
--personality boring`) in a fresh temporary working directory:

  streaming     a Claude turn streamed in at least three chunks, spread over at least 0.2 s, that counts to 40
  image-claude  a Claude turn that reads swatch.png with the read tool and names its colour after the read
  image-openai  the same on an OpenAI vision model
  chat-server   with --chat-server ID only: `models list --provider ID` has a data row, and its first model answers
                "ok"; that turn through the server shows it live (O1)

A model is --claude-model or --openai-model, else the first `models list --provider <p>` row whose images column
reads yes. A check with no credential for its provider, no such model, or no --chat-server is `not run` (S47).

It reads the commands' output in memory, never a credential file or an environment variable's value, and writes one
result file (default tmp/live-0091/check_live_turns.json under the repository root): verdicts, reasons from a fixed
list, counts, model ids, credential words, exit codes and timings; never a reply's text or a raw line (S40). Every
child leads a new session and is ended with its group, and its descendants' groups, on every path, a normal exit
included; a signal that arrives while a child starts or during its clean-up is deferred until the clean-up ends, and
only a wait on a child is interrupted at once (S41; O3; P5 pass 4). Exit 0 when every selected check
passes, 1 on any fail, 2 on any not run or inconclusive, a usage error, a missing binary, an interrupt, a script error,
or Windows (S42).

Python 3.12, standard library only; POSIX only.
"""

from __future__ import annotations

import argparse
import contextlib
import json
import os
import random
import re
import signal
import struct
import subprocess
import sys
import tempfile
import threading
import time
import zlib
from dataclasses import asdict, dataclass, field
from pathlib import Path
from typing import Callable

ROOT = Path(__file__).resolve().parent.parent
SCRIPT = "check_live_turns"
DEFAULT_OUT = ROOT / "tmp" / "live-0091" / f"{SCRIPT}.json"
CHECKS = ("streaming", "image-claude", "image-openai", "chat-server")
PROVIDER = {"streaming": "anthropic", "image-claude": "anthropic", "image-openai": "openai"}
COLOURS = {"red": (255, 0, 0), "green": (0, 255, 0), "blue": (0, 0, 255), "yellow": (255, 255, 0)}
HEADER = ["provider", "model", "context", "max-out", "thinking", "images"]
CELLS = re.compile(r" {2,}")
WORDS = re.compile(r"[a-z]+")
OK_WORD = re.compile(r"\bok\b")
MODEL_ID = re.compile(r"^[A-Za-z0-9._:@+/-]{1,120}$")
ENV_NAME = re.compile(r"^env: [A-Z][A-Z0-9_]*$")
PROMPT_STREAMING = "Count from 1 to 40, one number per line, and nothing else."
PROMPT_IMAGE = ("Use the read tool to open swatch.png in this directory, then reply with one word: the colour that "
                "fills it.")
PROMPT_OK = "Reply with the single word: ok"
PRINT_FLAGS = ["-p", "--output-format", "stream-json", "--no-session", "--no-context-files", "--no-skills",
               "--personality", "boring"]
OUTPUT_CAP = 16 * 1024 * 1024
REASONS = frozenset({
    "no credential", "no listed model takes images", "no chat server named", "gobble exited non-zero",
    "fewer than three chunks", "chunks not spread", "no 40 in the reply", "no read tool call", "read did not complete",
    "colour not named after the read", "another colour named", "no data row", "listing failed", "no ok in the reply",
    "timed out", "interrupted", "refused", "no binary", "build failed", "script error",
})


@dataclass(frozen=True)
class Bounds:
    """Every wait, in seconds (S41). The self-test scales them down."""

    command: float = 120.0
    prompt: float = 300.0
    build: float = 600.0
    leader: float = 15.0
    group: float = 3.0
    poll: float = 0.25


@dataclass
class Hooks:
    """The self-test's seams: its temporary directory, which bounds --gobble and holds GOBBLE_HOME (S39), its bounds,
    and where it sends the script a signal (S41, P5 pass 4). A run from the command line has none."""

    root: Path | None = None
    bounds: Bounds = field(default_factory=Bounds)
    signal_at: str | None = None

    @classmethod
    def from_json(cls, text: str) -> Hooks:
        """The hooks, or ValueError, TypeError, KeyError or AttributeError when text is malformed (S42)."""
        d = json.loads(text)
        signal_at = d.get("signal_at")
        if signal_at not in (None, "popen", "cleanup", "sweep"):
            raise ValueError("signal_at")
        return cls(root=Path(d["root"]) if d.get("root") else None, bounds=Bounds(**d.get("bounds", {})),
                   signal_at=signal_at)


class TimedOut(Exception):
    """A child ran past its bound."""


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
    SIGTERM once, "popen" (inside `Popen`, once the child exists) or "cleanup" (as a child's clean-up starts); or, at
    "sweep" (P5 pass 5), SIGINT to its whole process group once the clean-up's `ps` has started. The child's pid (the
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
    # The pipes are not closed here: each is its reader thread's, closed by that thread at its end. Closing one while
    # its reader is blocked waits on the reader's lock, so a stray process still holding the pipe would hang the run.


class _Lines:
    """A daemon thread that reads a pipe's lines into memory with the time each arrived, at most OUTPUT_CAP bytes,
    and closes the pipe at its end."""

    def __init__(self, stream):
        self.lines: list[tuple[float, str]] = []
        self.size = 0
        self.thread = threading.Thread(target=self._run, args=(stream,), daemon=True)
        self.thread.start()

    def _run(self, stream) -> None:
        quiet_thread()
        try:
            with contextlib.suppress(OSError, ValueError):
                for raw in iter(stream.readline, b""):
                    self.size += len(raw)
                    if self.size <= OUTPUT_CAP:
                        self.lines.append((time.monotonic(), raw.decode("utf-8", "replace").rstrip("\r\n")))
        finally:
            with contextlib.suppress(OSError):
                stream.close()


@dataclass
class Ran:
    code: int
    lines: list[tuple[float, str]]


def run_child(cmd: list[str], *, cwd: Path, env: dict[str, str] | None, bound: float, bounds: Bounds) -> Ran:
    """One command as a new session's leader, its output read in memory, ended on every path (S41). Only the wait is
    interruptible; a signal deferred elsewhere raises after the clean-up (P5 pass 4)."""
    proc = spawn(cmd, cwd=cwd, env=env, stdin=subprocess.DEVNULL, stdout=subprocess.PIPE, stderr=subprocess.PIPE,
                 start_new_session=True)
    watch = None
    try:
        watch = Watch(proc.pid, bounds.poll)
        out, err = _Lines(proc.stdout), _Lines(proc.stderr)
        try:
            with interruptible():
                proc.wait(timeout=bound)
        except subprocess.TimeoutExpired:
            raise TimedOut() from None
        out.thread.join(5)
        err.thread.join(5)
        return Ran(proc.returncode, out.lines)
    finally:
        _Seam.fire("cleanup", proc.pid)
        end_child(proc, bounds, watch)
        raise_pending()


# --- what a run observes ------------------------------------------------------------------------------------------

def updates(lines: list[tuple[float, str]]) -> list[tuple[float, dict]]:
    """stream-json's session/update params, each with its arrival time; header, result and other lines skipped."""
    out = []
    for at, line in lines:
        with contextlib.suppress(ValueError):
            obj = json.loads(line)
            if isinstance(obj, dict) and isinstance(obj.get("update"), dict):
                out.append((at, obj["update"]))
    return out


def result_text(lines: list[tuple[float, str]]) -> str | None:
    """The text of stream-json's last line, the result, or None."""
    for _, line in reversed(lines):
        with contextlib.suppress(ValueError):
            obj = json.loads(line)
            if isinstance(obj, dict) and obj.get("type") == "result" and isinstance(obj.get("text"), str):
                return obj["text"]
    return None


def chunk_text(update: dict) -> str | None:
    if update.get("sessionUpdate") != "agent_message_chunk":
        return None
    content = update.get("content")
    if isinstance(content, dict) and content.get("type") == "text" and isinstance(content.get("text"), str):
        return content["text"]
    return None


def data_rows(lines: list[tuple[float, str]], provider: str) -> list[list[str]]:
    """models list's data rows of provider: the lines after the header, up to the first blank line."""
    texts = [t for _, t in lines]
    rows: list[list[str]] = []
    for i, text in enumerate(texts):
        if CELLS.split(text.strip()) == HEADER:
            for row in texts[i + 1:]:
                if not row.strip():
                    break
                cells = CELLS.split(row.strip())
                if len(cells) == len(HEADER) and cells[0] == provider:
                    rows.append(cells)
            break
    return rows


def swatch_png(rgb: tuple[int, int, int], size: int = 64) -> bytes:
    """A size-by-size PNG of one colour, 8-bit RGB, written with zlib and struct."""
    def chunk(kind: bytes, data: bytes) -> bytes:
        return struct.pack(">I", len(data)) + kind + data + struct.pack(">I", zlib.crc32(kind + data) & 0xFFFFFFFF)
    raw = b"".join(b"\x00" + bytes(rgb) * size for _ in range(size))
    return (b"\x89PNG\r\n\x1a\n" + chunk(b"IHDR", struct.pack(">IIBBBBB", size, size, 8, 2, 0, 0, 0))
            + chunk(b"IDAT", zlib.compress(raw)) + chunk(b"IEND", b""))


def credential_words(words: object) -> str:
    """A provider's credential words as the result keeps them (0085-MADR S44): no secret, and nothing past a fixed
    shape, so no path or hint text is copied."""
    if not isinstance(words, str):
        return "unknown"
    if words.startswith("none"):
        return "none"
    if ENV_NAME.match(words) or words in ("auth.json: key", "runs on your machine, no key"):
        return words
    if words.startswith("auth.json: sign-in"):
        return "auth.json: sign-in"
    return "other"


def model_word(model: str) -> str:
    return model if MODEL_ID.match(model) else "withheld"


# --- the run ------------------------------------------------------------------------------------------------------

@dataclass
class Result:
    verdicts: dict[str, str] = field(default_factory=dict)
    reasons: dict[str, str] = field(default_factory=dict)
    counts: dict[str, int] = field(default_factory=dict)
    models: dict[str, str] = field(default_factory=dict)
    credentials: dict[str, str] = field(default_factory=dict)
    exits: dict[str, int] = field(default_factory=dict)
    timings: dict[str, float] = field(default_factory=dict)

    def give(self, check: str, verdict: str, reason: str | None = None) -> None:
        if reason is not None and reason not in REASONS:
            raise ValueError(f"reason not in the fixed list: {reason}")
        self.verdicts[check] = verdict
        if reason:
            self.reasons[check] = reason


class Run:
    """One run's commands, against one gobble, in one temporary working root."""

    def __init__(self, gobble: Path, env: dict[str, str] | None, work: Path, bounds: Bounds, result: Result,
                 args: argparse.Namespace):
        self.gobble, self.env, self.work, self.bounds, self.result, self.args = gobble, env, work, bounds, result, args
        self.creds: dict[str, str] = {}
        self.listings: dict[str, list[list[str]]] = {}

    def command(self, name: str, argv: list[str], cwd: Path | None = None, bound: float | None = None) -> Ran:
        started = time.monotonic()
        ran = run_child([str(self.gobble), *argv], cwd=cwd or self.work, env=self.env,
                        bound=self.bounds.command if bound is None else bound, bounds=self.bounds)
        self.result.exits[name] = ran.code
        self.result.timings[name] = round(time.monotonic() - started, 3)
        return ran

    def read_credentials(self) -> None:
        """providers --json: each provider's credential words (0085-MADR S44)."""
        ran = self.command("providers", ["providers", "--json"])
        if ran.code != 0:
            return
        with contextlib.suppress(ValueError):
            rows = json.loads("\n".join(t for _, t in ran.lines))
            for row in rows if isinstance(rows, list) else []:
                if isinstance(row, dict) and isinstance(row.get("id"), str):
                    self.creds[row["id"]] = row.get("credential")
                    self.result.credentials[row["id"]] = credential_words(row.get("credential"))

    def listing(self, provider: str) -> list[list[str]]:
        if provider not in self.listings:
            ran = self.command(f"models:{provider}", ["models", "list", "--provider", provider])
            self.listings[provider] = data_rows(ran.lines, provider) if ran.code == 0 else []
        return self.listings[provider]

    def model(self, provider: str, given: str | None) -> tuple[str, str | None]:
        """The check's --model value and, when it cannot run, why (S47)."""
        words = self.creds.get(provider)
        if not isinstance(words, str) or words.startswith("none"):
            return f"{provider}/", "no credential"
        if given:
            return (given if "/" in given else f"{provider}/{given}"), None
        rows = [r for r in self.listing(provider) if r[5] == "yes"]
        if not rows:
            return f"{provider}/", "no listed model takes images"
        return f"{provider}/{rows[0][1]}", None

    def turn(self, check: str, flags: list[str], prompt: str, cwd: Path) -> Ran:
        return self.command(check, [*PRINT_FLAGS, *flags, prompt], cwd=cwd, bound=self.bounds.prompt)

    def fresh_dir(self, check: str) -> Path:
        d = self.work / check
        d.mkdir()
        return d


def check_streaming(run: Run, check: str) -> None:
    model, why = run.model("anthropic", run.args.claude_model)
    if why:
        return run.result.give(check, "not run", why)
    run.result.models[check] = model_word(model)
    ran = run.turn(check, ["--no-tools", "--model", model], PROMPT_STREAMING, run.fresh_dir(check))
    chunks = [(at, text) for at, u in updates(ran.lines) if (text := chunk_text(u)) is not None]
    spread = chunks[-1][0] - chunks[0][0] if chunks else 0.0
    run.result.counts[f"{check}.chunks"] = len(chunks)
    run.result.timings[f"{check}.spread"] = round(spread, 3)
    if ran.code != 0:
        return run.result.give(check, "fail", "gobble exited non-zero")
    if len(chunks) < 3:
        return run.result.give(check, "fail", "fewer than three chunks")
    if spread < 0.2:
        return run.result.give(check, "fail", "chunks not spread")
    if "40" not in "".join(text for _, text in chunks):
        return run.result.give(check, "fail", "no 40 in the reply")
    run.result.give(check, "pass")


def check_image(run: Run, check: str) -> None:
    provider = PROVIDER[check]
    given = run.args.claude_model if provider == "anthropic" else run.args.openai_model
    model, why = run.model(provider, given)
    if why:
        return run.result.give(check, "not run", why)
    run.result.models[check] = model_word(model)
    cwd = run.fresh_dir(check)
    colour = random.choice(sorted(COLOURS))
    (cwd / "swatch.png").write_bytes(swatch_png(COLOURS[colour]))
    ran = run.turn(check, ["--tools", "read", "--model", model], PROMPT_IMAGE, cwd)
    ups = [u for _, u in updates(ran.lines)]
    read_at = next((i for i, u in enumerate(ups)
                    if u.get("sessionUpdate") == "tool_call" and u.get("kind") == "read"), None)
    done_at = None
    if read_at is not None:
        call = ups[read_at].get("toolCallId")
        done_at = next((i for i in range(read_at + 1, len(ups)) if ups[i].get("sessionUpdate") == "tool_call_update"
                        and ups[i].get("toolCallId") == call and ups[i].get("status") == "completed"), None)
    after = "".join(t for u in ups[(done_at + 1 if done_at is not None else len(ups)):]
                    if (t := chunk_text(u)) is not None)
    words = set(WORDS.findall(after.lower()))
    run.result.counts[f"{check}.updates"] = len(ups)
    if ran.code != 0:
        return run.result.give(check, "fail", "gobble exited non-zero")
    if read_at is None:
        return run.result.give(check, "fail", "no read tool call")
    if done_at is None:
        return run.result.give(check, "fail", "read did not complete")
    if colour not in words:
        return run.result.give(check, "fail", "colour not named after the read")
    if words & (set(COLOURS) - {colour}):
        return run.result.give(check, "fail", "another colour named")
    run.result.give(check, "pass")


def check_chat_server(run: Run, check: str) -> None:
    server = run.args.chat_server
    if not server:
        return run.result.give(check, "not run", "no chat server named")
    listing = run.command(f"models:{check}", ["models", "list", "--provider", server])
    if listing.code != 0:
        return run.result.give(check, "fail", "listing failed")
    rows = data_rows(listing.lines, server)
    run.result.counts[f"{check}.rows"] = len(rows)
    model = f"{server}/{rows[0][1] if rows else server}"
    if not rows:
        return run.result.give(check, "fail", "no data row")
    run.result.models[check] = model_word(model)
    ran = run.turn(check, ["--no-tools", "--model", model], PROMPT_OK, run.fresh_dir(check))
    text = result_text(ran.lines)
    if text is None:
        text = "".join(t for _, u in updates(ran.lines) if (t := chunk_text(u)) is not None)
    if ran.code != 0:
        return run.result.give(check, "fail", "gobble exited non-zero")
    if not OK_WORD.search(text.lower()):
        return run.result.give(check, "fail", "no ok in the reply")
    run.result.give(check, "pass")


CHECK_FUNCS: dict[str, Callable[[Run, str], None]] = {
    "streaming": check_streaming, "image-claude": check_image, "image-openai": check_image,
    "chat-server": check_chat_server,
}


def run_checks(args: argparse.Namespace, hooks: Hooks, selected: list[str], result: Result) -> int:
    """The run: the guard, the binary, the credentials, then each selected check. Returns the exit code."""
    gobble = Path(args.gobble) if args.gobble else ROOT / "bin" / "gobble"
    if hooks.root is not None and (args.build or not inside(gobble, hooks.root)):
        print("refused: under the self-test only an executable inside its temporary directory runs (S39)")
        for check in selected:
            result.give(check, "not run", "refused")
        return 2
    if args.build:
        print("building bin/gobble")
        try:
            built = run_child(["go", "build", "-o", str(gobble), "./cmd/gobble"], cwd=ROOT, env=None,
                              bound=hooks.bounds.build, bounds=hooks.bounds)
        except (TimedOut, OSError):
            built = Ran(-1, [])
        if built.code != 0:
            print("go build failed")
            for check in selected:
                result.give(check, "not run", "build failed")
            return 2
    if not (gobble.is_file() and os.access(gobble, os.X_OK)):
        print("no executable gobble at --gobble's path; build it, or pass --build")
        for check in selected:
            result.give(check, "not run", "no binary")
        return 2
    env = None
    if hooks.root is not None:
        home = hooks.root / "home"
        home.mkdir(exist_ok=True)
        env = dict(os.environ, GOBBLE_HOME=str(home))
    with tempfile.TemporaryDirectory(prefix="live-0091-") as work:
        run = Run(gobble, env, Path(work), hooks.bounds, result, args)
        try:
            run.read_credentials()
        except TimedOut:
            pass
        for check in selected:
            try:
                CHECK_FUNCS[check](run, check)
            except TimedOut:
                result.give(check, "inconclusive", "timed out")
    return exit_code(result.verdicts)


def write_result(out: Path, result: Result, selected: list[str], code: int) -> None:
    doc = {"script": SCRIPT, "version": 1, "platform": sys.platform, "selected": selected, "exit": code,
           **asdict(result)}
    out.parent.mkdir(parents=True, exist_ok=True)
    out.write_text(json.dumps(doc, indent=2, sort_keys=True) + "\n", encoding="utf-8")


def parse_args(argv: list[str] | None) -> argparse.Namespace:
    p = argparse.ArgumentParser(prog="check_live_turns.py", description=__doc__.split("\n\n")[0])
    p.add_argument("--gobble", help="the gobble to run (default: bin/gobble under the repository root)")
    p.add_argument("--build", action="store_true", help="first run go build -o bin/gobble ./cmd/gobble")
    p.add_argument("--out", help="the result file (default: tmp/live-0091/check_live_turns.json)")
    p.add_argument("--only", help="a comma-separated subset of: " + ", ".join(CHECKS))
    p.add_argument("--chat-server", help="a models.json Chat Completions server's id, for the chat-server check")
    p.add_argument("--claude-model", help="the Claude model for streaming and image-claude")
    p.add_argument("--openai-model", help="the OpenAI vision model for image-openai")
    p.add_argument("--self-test", action="store_true", help="run the self-test against a fake gobble")
    p.add_argument("--hooks", help=argparse.SUPPRESS)
    return p.parse_args(argv)


def main(argv: list[str] | None = None) -> int:
    try:
        args = parse_args(argv)
    except SystemExit as e:
        return 2 if e.code else 0
    if args.self_test:
        return self_test()
    if sys.platform == "win32":
        print("POSIX only: this script needs a POSIX system")
        return 2
    selected = list(CHECKS) if not args.only else [c.strip() for c in args.only.split(",") if c.strip()]
    if not selected or any(c not in CHECKS for c in selected) or len(set(selected)) != len(selected):
        print("usage: --only takes a comma-separated subset of: " + ", ".join(CHECKS) + ", each named once")
        return 2
    try:
        hooks = Hooks.from_json(args.hooks) if args.hooks else Hooks()
    except (ValueError, TypeError, KeyError, AttributeError):
        print("usage: --hooks is the self-test's own; its value is malformed")
        return 2
    if hooks.root is not None:
        _Seam.at, _Seam.root = hooks.signal_at, hooks.root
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
"""A stand-in gobble for check_live_turns.py's self-test. It reads scenario.json beside it."""
import json, os, signal, struct, subprocess, sys, time, zlib

HERE = os.path.dirname(os.path.abspath(__file__))
with open(os.path.join(HERE, "scenario.json")) as f:
    SC = json.load(f)
MARK = SC.get("marker", "")
COLOURS = {"red": (255, 0, 0), "green": (0, 255, 0), "blue": (0, 0, 255), "yellow": (255, 255, 0)}


def note(name, data):
    with open(os.path.join(HERE, name), "w") as f:
        json.dump(data, f)


def colour_of(path):
    data = open(path, "rb").read()
    i, idat = 8, b""
    while i < len(data):
        n = struct.unpack(">I", data[i:i + 4])[0]
        if data[i + 4:i + 8] == b"IDAT":
            idat += data[i + 8:i + 8 + n]
        i += 12 + n
    rgb = tuple(zlib.decompress(idat)[1:4])
    return next(k for k, v in COLOURS.items() if v == rgb)


def out(obj):
    sys.stdout.write((obj if isinstance(obj, str) else json.dumps(obj)) + "\n")
    sys.stdout.flush()


note("env-" + str(os.getpid()) + ".json", {"home": os.environ.get("GOBBLE_HOME", "")})
if SC.get("orphan_first"):  # P5 pass 5: a setsid'd child left behind, then long enough to be watched
    keep = [sys.executable, "-c", "import signal, time; signal.signal(signal.SIGTERM, signal.SIG_IGN); time.sleep(600)"]
    c = subprocess.Popen(keep, start_new_session=True, stdin=subprocess.DEVNULL, stdout=subprocess.DEVNULL,
                         stderr=subprocess.DEVNULL)
    note("orphan.json", {"pid": c.pid})
    time.sleep(1.0)
if SC.get("hang_all"):
    time.sleep(600)
args = sys.argv[1:]
if MARK:
    sys.stderr.write(MARK + " " + os.path.expanduser("~") + "\n")
    sys.stderr.flush()
if args[:2] == ["providers", "--json"]:
    out(json.dumps(SC["providers"], indent=2))
    sys.exit(SC.get("providers_exit", 0))
if args[:2] == ["models", "list"]:
    p = args[args.index("--provider") + 1]
    m = SC["models"].get(p)
    if m is None:
        sys.stderr.write("unknown provider\n")
        sys.exit(2)
    cells = [["provider", "model", "context", "max-out", "thinking", "images"]] + m.get("rows", [])
    widths = [max(len(r[i]) for r in cells) for i in range(6)]
    for r in cells:
        out("  ".join(c.ljust(w) for c, w in zip(r, widths)).rstrip())
    sys.exit(m.get("exit", 0))
if "-p" not in args:
    sys.exit(2)
prompt, model = args[-1], args[args.index("--model") + 1] if "--model" in args else ""
if prompt.startswith("Count"):
    key = "streaming"
elif prompt.startswith("Use the read"):
    key = "image-" + model.split("/")[0]
else:
    key = "ok"
T = SC["turns"].get(key, {})
note("started-" + key + ".json", {"pid": os.getpid()})
if T.get("tree"):
    keep = [sys.executable, "-c", "import signal, time; signal.signal(signal.SIGTERM, signal.SIG_IGN); time.sleep(600)"]
    a = subprocess.Popen(keep)
    b = subprocess.Popen(keep, start_new_session=True)
    note("tree.json", {"same_group": a.pid, "own_group": b.pid})
    signal.signal(signal.SIGTERM, signal.SIG_IGN)
if T.get("orphan"):
    keep = [sys.executable, "-c", "import signal, time; signal.signal(signal.SIGTERM, signal.SIG_IGN); time.sleep(600)"]
    c = subprocess.Popen(keep, start_new_session=True, stdin=subprocess.DEVNULL, stdout=subprocess.DEVNULL,
                         stderr=subprocess.DEVNULL)
    note("orphan.json", {"pid": c.pid})
    time.sleep(1.0)
if T.get("hang"):
    time.sleep(600)
colour = colour_of("swatch.png") if os.path.exists("swatch.png") else "red"
other = next(c for c in COLOURS if c != colour)
out({"type": "session", "id": "s1", "cwd": os.getcwd(), "timestamp": "2026-12-22T00:00:00Z"})
if MARK:
    out(MARK + " " + os.getcwd())
text = []
for ev in T.get("events", []):
    kind = ev[0]
    if kind == "chunk":
        if len(ev) > 2:
            time.sleep(ev[2])
        t = ev[1].replace("{colour}", colour).replace("{other}", other).replace("{mark}", MARK)
        text.append(t)
        out({"sessionId": "s1", "update": {"content": {"text": t, "type": "text"}, "sessionUpdate": "agent_message_chunk"}})
    elif kind == "read":
        out({"sessionId": "s1", "update": {"sessionUpdate": "tool_call", "toolCallId": "c1", "title": "read swatch.png",
                                            "kind": "read", "status": "pending"}})
    elif kind == "done":
        out({"sessionId": "s1", "update": {"sessionUpdate": "tool_call_update", "toolCallId": "c1",
                                            "status": "completed"}})
out({"type": "result", "text": "".join(text), "stopReason": "end_turn", "sessionId": "s1"})
if T.get("rm_root"):
    import shutil
    shutil.rmtree(os.path.dirname(os.getcwd()))
sys.exit(T.get("exit", 0))
'''

FAST = {"command": 10.0, "prompt": 10.0, "build": 10.0, "leader": 1.0, "group": 0.5}
CASE_BOUND = 60.0


def base_scenario() -> dict:
    """Every check passes."""
    nums = [str(n) for n in range(1, 41)]
    streaming = [["chunk", "\n".join(nums[i:i + 10]) + "\n", 0.08] for i in range(0, 40, 10)]
    image = [["chunk", "I will read it. "], ["read"], ["done"], ["chunk", "{colour}"]]
    return {
        "providers": [
            {"id": "anthropic", "name": "Anthropic", "credential": "env: ANTHROPIC_API_KEY", "signIn": "API key"},
            {"id": "openai", "name": "OpenAI", "credential": "auth.json: key", "signIn": "API key"},
            {"id": "grok", "name": "Grok", "credential": "none — gobble auth login grok", "signIn": "API key"},
        ],
        "models": {
            "anthropic": {"rows": [["anthropic", "claude-test", "200K", "64K", "yes", "yes"]]},
            "openai": {"rows": [["openai", "gpt-text", "128K", "16K", "no", "no"],
                                ["openai", "gpt-vision", "128K", "16K", "no", "yes"]]},
            "local": {"rows": [["local", "mine", "-", "-", "-", "-"]]},
        },
        "turns": {
            "streaming": {"events": streaming},
            "image-anthropic": {"events": image},
            "image-openai": {"events": [list(e) for e in image]},
            "ok": {"events": [["chunk", "ok"]]},
        },
    }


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

    def __init__(self, base: Path, scenario: dict):
        self.root = base
        self.fake_dir = base / "fake"
        self.fake_dir.mkdir()
        self.fake = self.fake_dir / "gobble"
        self.fake.write_text(FAKE.replace("__PYTHON__", sys.executable), encoding="utf-8")
        self.fake.chmod(0o755)
        (self.fake_dir / "scenario.json").write_text(json.dumps(scenario), encoding="utf-8")
        self.out = base / "out.json"

    def command(self, args: list[str], bounds: dict | None = None, gobble: Path | None = None,
                signal_at: str | None = None) -> list[str]:
        hooks = {"root": str(self.root), "bounds": bounds or FAST, "signal_at": signal_at}
        return [sys.executable, str(Path(__file__).resolve()), "--gobble", str(gobble or self.fake), "--out",
                str(self.out), "--hooks", json.dumps(hooks), *args]

    def run(self, args: list[str], bounds: dict | None = None, gobble: Path | None = None,
            during: Callable[[subprocess.Popen], None] | None = None, signal_at: str | None = None) -> Outcome:
        with contextlib.suppress(FileNotFoundError):
            self.out.unlink()
        proc = subprocess.Popen(self.command(args, bounds, gobble, signal_at), stdin=subprocess.DEVNULL,
                                stdout=subprocess.PIPE, stderr=subprocess.STDOUT, start_new_session=True)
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


def expect(o: Outcome, code: int, verdicts: dict[str, tuple[str, str | None]]) -> None:
    """The run's exit and each named check's verdict and reason."""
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


def case_streaming(t: Path) -> None:
    o = Tree(t, base_scenario()).run(["--only", "streaming"])
    expect(o, 0, {"streaming": ("pass", None)})


def case_streaming_one_chunk(t: Path) -> None:
    sc = base_scenario()
    sc["turns"]["streaming"]["events"] = [["chunk", "\n".join(str(n) for n in range(1, 41))]]
    o = Tree(t, sc).run(["--only", "streaming"])
    expect(o, 1, {"streaming": ("fail", "fewer than three chunks")})


def case_streaming_bunched(t: Path) -> None:
    sc = base_scenario()
    sc["turns"]["streaming"]["events"] = [["chunk", "1\n"], ["chunk", "2\n"], ["chunk", "3 to 40\n"]]
    o = Tree(t, sc).run(["--only", "streaming"])
    expect(o, 1, {"streaming": ("fail", "chunks not spread")})


def case_image(t: Path) -> None:
    o = Tree(t, base_scenario()).run(["--only", "image-claude,image-openai"])
    expect(o, 0, {"image-claude": ("pass", None), "image-openai": ("pass", None)})
    if o.doc["models"] != {"image-claude": "anthropic/claude-test", "image-openai": "openai/gpt-vision"}:
        raise CaseFailed(f"models {o.doc['models']}, want the first rows whose images column reads yes")


def case_image_wrong_colour(t: Path) -> None:
    sc = base_scenario()
    sc["turns"]["image-anthropic"]["events"][-1] = ["chunk", "{other}"]
    o = Tree(t, sc).run(["--only", "image-claude"])
    expect(o, 1, {"image-claude": ("fail", "colour not named after the read")})


def case_image_two_colours(t: Path) -> None:
    sc = base_scenario()
    sc["turns"]["image-anthropic"]["events"][-1] = ["chunk", "{colour} or {other}"]
    o = Tree(t, sc).run(["--only", "image-claude"])
    expect(o, 1, {"image-claude": ("fail", "another colour named")})


def case_image_colour_before_read(t: Path) -> None:
    sc = base_scenario()
    sc["turns"]["image-anthropic"]["events"] = [["chunk", "Probably {colour}. "], ["read"], ["done"],
                                                ["chunk", "Done."]]
    o = Tree(t, sc).run(["--only", "image-claude"])
    expect(o, 1, {"image-claude": ("fail", "colour not named after the read")})


def case_chat_server(t: Path) -> None:
    o = Tree(t, base_scenario()).run(["--only", "chat-server", "--chat-server", "local"])
    expect(o, 0, {"chat-server": ("pass", None)})
    if o.doc["models"].get("chat-server") != "local/mine":
        raise CaseFailed(f"model {o.doc['models'].get('chat-server')}, want local/mine")


def case_chat_server_not_listed(t: Path) -> None:
    sc = base_scenario()
    sc["models"]["local"]["rows"] = []
    o = Tree(t, sc).run(["--only", "chat-server", "--chat-server", "local"])
    expect(o, 1, {"chat-server": ("fail", "no data row")})


def case_chat_server_no_ok(t: Path) -> None:
    sc = base_scenario()
    sc["turns"]["ok"]["events"] = [["chunk", "fine, I am here"]]
    o = Tree(t, sc).run(["--only", "chat-server", "--chat-server", "local"])
    expect(o, 1, {"chat-server": ("fail", "no ok in the reply")})


def case_chat_server_absent(t: Path) -> None:
    o = Tree(t, base_scenario()).run([])
    expect(o, 2, {"streaming": ("pass", None), "image-claude": ("pass", None), "image-openai": ("pass", None),
                  "chat-server": ("not run", "no chat server named")})


def case_no_image_model(t: Path) -> None:
    sc = base_scenario()
    sc["models"]["openai"]["rows"] = [["openai", "gpt-text", "128K", "16K", "no", "no"]]
    o = Tree(t, sc).run(["--only", "image-openai,image-claude"])
    expect(o, 2, {"image-openai": ("not run", "no listed model takes images"), "image-claude": ("pass", None)})


def case_no_credential(t: Path) -> None:
    sc = base_scenario()
    sc["providers"][1]["credential"] = "none — gobble auth login openai"
    o = Tree(t, sc).run(["--only", "image-openai,streaming"])
    expect(o, 2, {"image-openai": ("not run", "no credential"), "streaming": ("pass", None)})
    if o.doc["credentials"].get("openai") != "none" or o.doc["credentials"].get("anthropic") != "env: ANTHROPIC_API_KEY":
        raise CaseFailed(f"credentials {o.doc['credentials']}")


MARKER = "MARKER-0091-7f3a"


def case_marker(t: Path) -> None:
    sc = base_scenario()
    sc["marker"] = MARKER
    for key in ("streaming", "image-anthropic", "image-openai", "ok"):
        sc["turns"][key]["events"].insert(0, ["chunk", "{mark} "])
    o = Tree(t, sc).run(["--chat-server", "local"])
    expect(o, 0, {c: ("pass", None) for c in CHECKS})
    if MARKER in o.raw:
        raise CaseFailed("the marker reached the result")


def case_no_paths(t: Path) -> None:
    sc = base_scenario()
    sc["marker"] = "paths"
    o = Tree(t, sc).run(["--chat-server", "local"])
    expect(o, 0, {c: ("pass", None) for c in CHECKS})
    for path in {str(Path.home()), str(t), str(t.resolve()), tempfile.gettempdir(),
                 os.path.realpath(tempfile.gettempdir())}:
        if path and path in o.raw:
            raise CaseFailed("a path reached the result")


def case_tree_cleanup(t: Path) -> None:
    sc = base_scenario()
    sc["turns"]["streaming"] = {"tree": True, "hang": True}
    tree = Tree(t, sc)
    o = tree.run(["--only", "streaming"], bounds=dict(FAST, prompt=2.0))
    expect(o, 2, {"streaming": ("inconclusive", "timed out")})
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
    sc = base_scenario()
    sc["turns"]["streaming"] = {"hang": True}
    tree = Tree(t, sc)

    def during(proc: subprocess.Popen) -> None:
        if wait_for(lambda: tree.read("started-streaming.json") is not None, 20.0):
            proc.send_signal(signal.SIGTERM)

    o = tree.run(["--only", "streaming,image-claude"], during=during)
    started = tree.read("started-streaming.json")
    if not started:
        raise CaseFailed("the fake never started")
    try:
        expect(o, 2, {"streaming": ("inconclusive", "interrupted"), "image-claude": ("inconclusive", "interrupted")})
        if not wait_for(lambda: not alive(started["pid"]), 3.0):
            raise CaseFailed("the fake outlived the interrupted run")
    finally:
        with contextlib.suppress(ProcessLookupError, PermissionError):
            os.killpg(started["pid"], signal.SIGKILL)


def case_timeout(t: Path) -> None:
    sc = base_scenario()
    sc["turns"]["streaming"] = {"hang": True}
    o = Tree(t, sc).run(["--only", "streaming,image-claude"], bounds=dict(FAST, prompt=1.5))
    expect(o, 2, {"streaming": ("inconclusive", "timed out"), "image-claude": ("pass", None)})


def case_exit_codes(t: Path) -> None:
    got = []
    for name, mutate, args in (
            ("pass", None, ["--only", "streaming"]),
            ("fail", "one-chunk", ["--only", "streaming"]),
            ("not-run", None, ["--only", "chat-server"])):
        sc = base_scenario()
        if mutate:
            sc["turns"]["streaming"]["events"] = [["chunk", "40"]]
        d = t / name
        d.mkdir()
        got.append(Tree(d, sc).run(args).code)
    if got != [0, 1, 2]:
        raise CaseFailed(f"exit codes {got}, want [0, 1, 2]")


def case_self_test_guard(t: Path) -> None:
    with tempfile.TemporaryDirectory(prefix="live-0091-outside-") as other:
        outside = Tree(Path(other), base_scenario())
        tree = Tree(t, base_scenario())
        o = tree.run(["--only", "streaming"], gobble=outside.fake)
        ran_outside = any(outside.fake_dir.glob("env-*.json"))
        if o.code != 2 or "refused" not in o.stdout or ran_outside:
            raise CaseFailed(f"an executable outside the temporary directory: exit {o.code}, ran {ran_outside}")
    o = tree.run(["--only", "streaming"])
    homes = [json.loads(p.read_text())["home"] for p in tree.fake_dir.glob("env-*.json")]
    if not homes or any(not h or not inside(Path(h), t) for h in homes):
        raise CaseFailed(f"GOBBLE_HOME in the children's environment: {homes}")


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
    """O3 (S41): SIGTERM to the script during the leader's grace, after the prompt's bound: the clean-up runs whole."""
    sc = base_scenario()
    sc["turns"]["streaming"] = {"tree": True, "hang": True}
    tree = Tree(t, sc)

    def during(proc: subprocess.Popen) -> None:
        if wait_for(lambda: tree.read("tree.json") is not None, 20.0):
            time.sleep(3.0)  # the prompt's bound ends at 1 s; the leader's grace runs from 1 s to 5 s
            proc.send_signal(signal.SIGTERM)

    o = tree.run(["--only", "streaming"], bounds=dict(FAST, prompt=1.0, leader=4.0), during=during)
    pids, started = tree.read("tree.json"), tree.read("started-streaming.json")
    if not pids or not started:
        raise CaseFailed("the fake never started its tree")
    pids = dict(pids, leader=started["pid"])
    gone = _all_gone(pids)
    expect(o, 2, {"streaming": ("inconclusive", "interrupted")})
    if not gone:
        raise CaseFailed(f"processes left after the run: {sorted(pids)}")


def case_orphan_after_exit(t: Path) -> None:
    """O3 (S41, sweep always): a setsid'd child left behind by a gobble that exits 0 is ended."""
    sc = base_scenario()
    sc["turns"]["streaming"]["orphan"] = True
    tree = Tree(t, sc)
    o = tree.run(["--only", "streaming"])
    orphan = tree.read("orphan.json")
    if not orphan:
        raise CaseFailed("the fake never started its orphan")
    gone = _all_gone({"orphan": orphan["pid"]})
    expect(o, 0, {"streaming": ("pass", None)})
    if not gone:
        raise CaseFailed("processes left after the run: the orphan")


def case_only_duplicate(t: Path) -> None:
    """O3 (S42): a name given twice to --only is a usage error, exit 2, and nothing runs."""
    tree = Tree(t, base_scenario())
    o = tree.run(["--only", "streaming,streaming"])
    ran = tree.read("started-streaming.json") is not None
    if o.code != 2 or "usage" not in o.stdout or ran:
        raise CaseFailed(f"--only streaming,streaming: exit {o.code}, usage named {'usage' in o.stdout}, ran {ran}")


def case_crash(t: Path) -> None:
    """O3 (S42): an unexpected exception exits 2, the result written, each check given no verdict `not run`."""
    sc = base_scenario()
    sc["turns"]["streaming"]["rm_root"] = True
    o = Tree(t, sc).run(["--only", "streaming,image-claude"])
    expect(o, 2, {"streaming": ("pass", None), "image-claude": ("not run", "script error")})
    if o.doc.get("exit") != 2:
        raise CaseFailed(f"the result's exit {o.doc.get('exit')}, want 2")


def case_streaming_exit(t: Path) -> None:
    sc = base_scenario()
    sc["turns"]["streaming"]["exit"] = 3
    o = Tree(t, sc).run(["--only", "streaming"])
    expect(o, 1, {"streaming": ("fail", "gobble exited non-zero")})


def case_streaming_no_40(t: Path) -> None:
    sc = base_scenario()
    nums = [str(n) for n in range(1, 40)]
    sc["turns"]["streaming"]["events"] = [["chunk", "\n".join(nums[i:i + 10]) + "\n", 0.08] for i in range(0, 39, 10)]
    o = Tree(t, sc).run(["--only", "streaming"])
    expect(o, 1, {"streaming": ("fail", "no 40 in the reply")})


def case_image_exit(t: Path) -> None:
    sc = base_scenario()
    sc["turns"]["image-anthropic"]["exit"] = 3
    o = Tree(t, sc).run(["--only", "image-claude"])
    expect(o, 1, {"image-claude": ("fail", "gobble exited non-zero")})


def case_image_no_read(t: Path) -> None:
    sc = base_scenario()
    sc["turns"]["image-anthropic"]["events"] = [["chunk", "{colour}"]]
    o = Tree(t, sc).run(["--only", "image-claude"])
    expect(o, 1, {"image-claude": ("fail", "no read tool call")})


def case_image_read_not_done(t: Path) -> None:
    sc = base_scenario()
    sc["turns"]["image-anthropic"]["events"] = [["chunk", "I will read it. "], ["read"], ["chunk", "{colour}"]]
    o = Tree(t, sc).run(["--only", "image-claude"])
    expect(o, 1, {"image-claude": ("fail", "read did not complete")})


def case_chat_server_exit(t: Path) -> None:
    sc = base_scenario()
    sc["turns"]["ok"]["exit"] = 3
    o = Tree(t, sc).run(["--only", "chat-server", "--chat-server", "local"])
    expect(o, 1, {"chat-server": ("fail", "gobble exited non-zero")})


def case_chat_server_listing_failed(t: Path) -> None:
    sc = base_scenario()
    sc["models"]["local"]["exit"] = 1
    o = Tree(t, sc).run(["--only", "chat-server", "--chat-server", "local"])
    expect(o, 1, {"chat-server": ("fail", "listing failed")})


def _signal_seam_case(t: Path, at: str) -> None:
    """S41 (P5 pass 4): SIGTERM to the script at the seam `at`, every gobble command hanging: the child the seam
    names is gone after the run, and each check is `inconclusive`, "interrupted"."""
    sc = base_scenario()
    sc["hang_all"] = True
    tree = Tree(t, sc)
    o = tree.run(["--only", "streaming,image-claude"], bounds=dict(FAST, command=1.0), signal_at=at)
    seam = tree.read(f"seam-{at}.json", top=True)
    if not seam:
        raise CaseFailed("the seam never fired")
    gone = _all_gone({"leader": seam["pid"]})
    expect(o, 2, {"streaming": ("inconclusive", "interrupted"), "image-claude": ("inconclusive", "interrupted")})
    if not gone:
        raise CaseFailed("processes left after the run: the leader")


def case_signal_at_popen(t: Path) -> None:
    """S41 (P5 pass 4): SIGTERM from inside a stub Popen, once the child exists."""
    _signal_seam_case(t, "popen")


def case_signal_at_cleanup(t: Path) -> None:
    """S41 (P5 pass 4): SIGTERM as the child's clean-up starts."""
    _signal_seam_case(t, "cleanup")


def case_signal_at_sweep(t: Path) -> None:
    """S41 (P5 pass 5): a terminal's Ctrl-C, SIGINT to the script's whole process group, while the clean-up's `ps` runs,
    after a gobble that exited leaving a setsid'd child behind: the child is gone after the run, and each check is
    `inconclusive`, "interrupted". The `ps` is in a group of its own, so the signal does not kill it."""
    sc = base_scenario()
    sc["orphan_first"] = True
    tree = Tree(t, sc)
    o = tree.run(["--only", "streaming,image-claude"], signal_at="sweep")
    seam, orphan = tree.read("seam-sweep.json", top=True), tree.read("orphan.json")
    if not seam or not orphan:
        raise CaseFailed("the seam never fired, or the fake never started its orphan")
    gone = _all_gone({"orphan": orphan["pid"]})
    expect(o, 2, {"streaming": ("inconclusive", "interrupted"), "image-claude": ("inconclusive", "interrupted")})
    if not gone:
        raise CaseFailed("processes left after the run: the orphan")


def case_hooks_malformed(t: Path) -> None:
    """S42 (P5 pass 4): a malformed hidden --hooks is a usage error, exit 2, and nothing runs."""
    tree = Tree(t, base_scenario())
    for label, bad in (("not JSON", "{not json"), ("a list", "[]"),
                       ("an unknown bound", json.dumps({"root": str(t), "bounds": {"nope": 1}}))):
        cmd = [sys.executable, str(Path(__file__).resolve()), "--gobble", str(tree.fake), "--out", str(tree.out),
               "--hooks", bad, "--only", "streaming"]
        r = subprocess.run(cmd, stdin=subprocess.DEVNULL, capture_output=True, timeout=CASE_BOUND, check=False)
        ran = any(tree.fake_dir.glob("env-*.json"))
        if r.returncode != 2 or b"usage" not in r.stdout or ran:
            raise CaseFailed(f"--hooks {label}: exit {r.returncode}, usage named {b'usage' in r.stdout}, ran {ran}")


CASES: dict[str, Callable[[Path], None]] = {
    "streaming": case_streaming,
    "streaming-one-chunk": case_streaming_one_chunk,
    "streaming-bunched": case_streaming_bunched,
    "image": case_image,
    "image-wrong-colour": case_image_wrong_colour,
    "image-two-colours": case_image_two_colours,
    "image-colour-before-read": case_image_colour_before_read,
    "chat-server": case_chat_server,
    "chat-server-not-listed": case_chat_server_not_listed,
    "chat-server-no-ok": case_chat_server_no_ok,
    "chat-server-absent": case_chat_server_absent,
    "no-image-model": case_no_image_model,
    "no-credential": case_no_credential,
    "marker": case_marker,
    "no-paths": case_no_paths,
    "tree-cleanup": case_tree_cleanup,
    "signal": case_signal,
    "timeout": case_timeout,
    "exit-codes": case_exit_codes,
    "self-test-guard": case_self_test_guard,
    "signal-during-cleanup": case_signal_during_cleanup,
    "orphan-after-exit": case_orphan_after_exit,
    "only-duplicate": case_only_duplicate,
    "crash": case_crash,
    "streaming-exit": case_streaming_exit,
    "streaming-no-40": case_streaming_no_40,
    "image-exit": case_image_exit,
    "image-no-read": case_image_no_read,
    "image-read-not-done": case_image_read_not_done,
    "chat-server-exit": case_chat_server_exit,
    "chat-server-listing-failed": case_chat_server_listing_failed,
    "signal-at-popen": case_signal_at_popen,
    "signal-at-cleanup": case_signal_at_cleanup,
    "signal-at-sweep": case_signal_at_sweep,
    "hooks-malformed": case_hooks_malformed,
}


def self_test() -> int:
    """Each case in a temporary directory of its own, against the fake; a case that misses prints FAIL and the run
    goes on (S42)."""
    if sys.platform == "win32":
        print("POSIX only: this script needs a POSIX system")
        return 2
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
