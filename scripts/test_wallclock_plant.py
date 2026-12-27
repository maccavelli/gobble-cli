#!/usr/bin/env python3
"""Self-test for scripts/wallclock_plant.py (0095-PLAN P0 step 4; 0095-MADR R37).

Runs the harness on scripts/testdata/wallclock/plant, a Go module copied to a
temporary directory: TestWindow gives its goroutine a 10 ms window, with about
8 ms of this host's unloaded work (sized by TestCalibrate) after a 300 ms
warm-up, and must FAIL under LP2; TestFixed waits for the same work with no window and must PASS
under LP1 and LP2. A test name go test does not find must FAIL, and bad usage
must exit 2. Each case prints PASS or FAIL with its name and the run goes on.

A real 10 ms window decides the first case, so this is a pre-push host step
(make check-wallclock-plant), never part of preflight or CI (0095-MADR R37,
amended 2026-12-27); scripts/check_wallclock_preflight.py keeps it out.

Usage: scripts/test_wallclock_plant.py   (exit 1 on any FAIL; needs go on PATH)
"""

from __future__ import annotations

import os
import re
import shutil
import subprocess
import sys
import tempfile

HERE = os.path.dirname(os.path.abspath(__file__))
PLANT = os.path.join(HERE, "wallclock_plant.py")
FIXTURE = os.path.join(HERE, "testdata", "wallclock", "plant")
UNITS_ENV = "WALLCLOCK_FIXTURE_UNITS"
WORK_NS = 8_000_000  # the window is 10 ms; LP2 leaves the work about a third of a CPU


def harness(repo: str, env: dict[str, str], *args: str) -> tuple[int, str]:
    proc = subprocess.run([sys.executable, "-B", PLANT, "--repo", repo, *args], env=env, capture_output=True,
                          text=True, check=False)
    return proc.returncode, proc.stdout + proc.stderr


def calibrate(repo: str) -> int:
    """Units of work that take WORK_NS on this host, unloaded."""
    proc = subprocess.run(["go", "test", "-count=1", "-timeout", "10m", "-run", "^TestCalibrate$", "-v", "."],
                          cwd=repo, capture_output=True, text=True, check=False)
    m = re.search(r"ns_per_million=(\d+)", proc.stdout)
    if proc.returncode != 0 or not m:
        raise RuntimeError(f"calibration failed (exit {proc.returncode}):\n{proc.stdout}{proc.stderr}")
    return max(1, WORK_NS * 1_000_000 // max(1, int(m.group(1))))


def case_window_fails_under_lp2(repo: str, env: dict[str, str]) -> list[str]:
    code, out = harness(repo, env, "--modes", "LP2", ".:TestWindow")
    if code == 1 and re.search(r"^FAIL LP2 \. TestWindow: .*10 ms window", out, re.M):
        return []
    return [f"exit {code}, want 1 with a FAIL LP2 line naming the window:\n{out}"]


def case_fixed_passes(repo: str, env: dict[str, str]) -> list[str]:
    code, out = harness(repo, env, "--lp1-count", "10", "--lp2-count", "10", ".:TestFixed")
    lines = out.splitlines()
    if code == 0 and "PASS LP1 . TestFixed" in lines and "PASS LP2 . TestFixed" in lines:
        return []
    return [f"exit {code}, want 0 with PASS LP1 and PASS LP2:\n{out}"]


def case_missing_test_fails(repo: str, env: dict[str, str]) -> list[str]:
    code, out = harness(repo, env, "--modes", "LP1", "--lp1-count", "1", ".:TestNoSuchTest", ".:TestFixed")
    if code == 1 and "FAIL LP1 . TestNoSuchTest: go test found no such test" in out and \
            "PASS LP1 . TestFixed" in out and "2 run, 1 passed, 1 failed" in out:
        return []
    return [f"exit {code}, want 1, the missing test failed and the next one run:\n{out}"]


def case_bad_usage(repo: str, env: dict[str, str]) -> list[str]:
    fails = []
    for args in (["--modes", "LP9", ".:TestFixed"], ["no-colon"]):
        code, out = harness(repo, env, *args)
        if code != 2:
            fails.append(f"{args}: exit {code}, want 2:\n{out}")
    return fails


CASES = [case_window_fails_under_lp2, case_fixed_passes, case_missing_test_fails, case_bad_usage]


def main() -> int:
    if shutil.which("go") is None:
        print("FAIL setup: go is not on PATH")
        return 1
    failed = 0
    with tempfile.TemporaryDirectory(prefix="wallclock-plant-") as tmp:
        repo = os.path.join(tmp, "plant")
        shutil.copytree(FIXTURE, repo)
        try:
            env = dict(os.environ, **{UNITS_ENV: str(calibrate(repo))})
        except RuntimeError as exc:
            print(f"FAIL setup: {exc}")
            return 1
        for case in CASES:
            name = case.__name__.removeprefix("case_")
            try:
                fails = case(repo, env)
            except Exception as exc:  # a case that cannot run is a FAIL, and the run goes on
                fails = [f"{type(exc).__name__}: {exc}"]
            if fails:
                failed += 1
                for f in fails:
                    print(f"FAIL {name}: {f}")
            else:
                print(f"PASS {name}")
    print(f"test_wallclock_plant: {len(CASES) - failed} passed, {failed} failed")
    return 1 if failed else 0


if __name__ == "__main__":
    sys.exit(main())
