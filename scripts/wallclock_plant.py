#!/usr/bin/env python3
"""Run named Go tests under the load plants LP1 and LP2 (0095-MADR Confirmation, R37).

Decided by docs/decisions/0095-MADR-wall-clock-free-tests.md and built in
docs/decisions/0095-PLAN-wall-clock-free-tests.md, P0 steps 3 and 4.

Usage:
  python3 scripts/wallclock_plant.py [--repo DIR] [--modes LP1,LP2] [--lp1-count 50] [--lp2-count 20]
                                     [--timeout 30m] [--race] PKG:TEST [PKG:TEST ...]

  LP1  GOMAXPROCS=1, go test -count=<lp1-count> (50)
  LP2  go test -count=<lp2-count> (20) beside twice as many busy processes as the host has CPUs

Each PKG:TEST runs alone (-run '^TEST$', a subtest as '^TEST$/^SUB$' when TEST holds a slash) in each mode,
with the explicit -timeout that 0095-MADR R41 asks of every gate. One line is printed per test and mode:

  PASS LP1 ./internal/cli/term TestPollSizeNotices
  FAIL LP2 ./internal/cli/term TestPollSizeNotices: resize_test.go:48: two resizes ... gave two notices

and the run goes on after a failure. A test go test does not find is a FAIL, never a PASS. The last line
counts them: "wallclock_plant: N run, P passed, F failed".

Exit status: 0 when every case passed, 1 when any failed, 2 on bad usage or a Python older than 3.12.
LP3 and the defect plants are not run here: they are planted on a scratch clone through go-shared's
scripts/plant.py (0095-PLAN, "Plants").
"""

from __future__ import annotations

import argparse
import os
import re
import subprocess
import sys
from collections.abc import Iterator
from contextlib import contextmanager

MODES = ("LP1", "LP2")
NO_TESTS = "no tests to run"
FAIL_LINE = re.compile(r"^\s+\S+\.go:\d+: |^--- FAIL|^panic: |^FAIL\s")
BUSY = "while True:\n    pass\n"


def run_pattern(test: str) -> str:
    return "/".join(f"^{re.escape(part)}$" for part in test.split("/"))


@contextmanager
def busy(n: int) -> Iterator[list[subprocess.Popen]]:
    """n processes that each spin a CPU until the block ends."""
    procs: list[subprocess.Popen] = []
    try:
        for _ in range(n):
            procs.append(subprocess.Popen([sys.executable, "-B", "-c", BUSY], stdin=subprocess.DEVNULL,
                                          stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL))
        yield procs
    finally:
        for p in procs:
            p.kill()
        for p in procs:
            p.wait()


def go_test(repo: str, pkg: str, test: str, count: int, timeout: str, race: bool,
            env: dict[str, str]) -> tuple[int, str]:
    cmd = ["go", "test", "-count", str(count), "-timeout", timeout, "-run", run_pattern(test)]
    if race:
        cmd.append("-race")
    cmd.append(pkg)
    proc = subprocess.run(cmd, cwd=repo, env=env, capture_output=True, text=True, check=False)
    return proc.returncode, proc.stdout + proc.stderr


def verdict(code: int, out: str) -> str | None:
    """None for a pass, else the failure's first lines."""
    if code == 0 and NO_TESTS not in out:
        return None
    if NO_TESTS in out:
        return "go test found no such test"
    lines = [ln.strip() for ln in out.splitlines() if FAIL_LINE.search(ln)]
    return "; ".join(lines[:3]) or f"go test exited {code}"


def parse_target(arg: str) -> tuple[str, str]:
    pkg, sep, test = arg.rpartition(":")
    if not sep or not pkg or not test:
        raise ValueError(f"not PKG:TEST: {arg!r}")
    return pkg, test


def parse_args(argv: list[str]) -> argparse.Namespace:
    p = argparse.ArgumentParser(description=__doc__.split("\n\n")[0])
    p.add_argument("--repo", default=os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
    p.add_argument("--modes", default="LP1,LP2")
    p.add_argument("--lp1-count", type=int, default=50)
    p.add_argument("--lp2-count", type=int, default=20)
    p.add_argument("--timeout", default="30m")
    p.add_argument("--race", action="store_true")
    p.add_argument("targets", nargs="+", metavar="PKG:TEST")
    return p.parse_args(argv)


def main(argv: list[str]) -> int:
    if sys.version_info < (3, 12):
        print("wallclock_plant.py: Python 3.12 or later is required", file=sys.stderr)
        return 2
    args = parse_args(argv)
    modes = [m.strip() for m in args.modes.split(",") if m.strip()]
    bad = [m for m in modes if m not in MODES]
    if bad or not modes:
        print(f"wallclock_plant.py: unknown mode(s) {bad}; want LP1 and/or LP2", file=sys.stderr)
        return 2
    try:
        targets = [parse_target(a) for a in args.targets]
    except ValueError as exc:
        print(f"wallclock_plant.py: {exc}", file=sys.stderr)
        return 2
    passed = failed = 0
    for mode in modes:
        env = dict(os.environ)
        count = args.lp1_count
        if mode == "LP1":
            env["GOMAXPROCS"] = "1"
        else:
            count = args.lp2_count
        spinners = 2 * (os.cpu_count() or 1) if mode == "LP2" else 0
        with busy(spinners):
            for pkg, test in targets:
                code, out = go_test(args.repo, pkg, test, count, args.timeout, args.race, env)
                why = verdict(code, out)
                if why is None:
                    passed += 1
                    print(f"PASS {mode} {pkg} {test}", flush=True)
                else:
                    failed += 1
                    print(f"FAIL {mode} {pkg} {test}: {why}", flush=True)
    print(f"wallclock_plant: {passed + failed} run, {passed} passed, {failed} failed")
    return 1 if failed else 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
