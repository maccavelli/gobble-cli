#!/usr/bin/env python3
"""Check that make preflight does not run the load-plant self-test (0095-MADR R37, amended 2026-12-27).

scripts/test_wallclock_plant.py passes only if a real 10 ms window fails under
CPU load, so a wall clock decides it. It is a pre-push host step
(make check-wallclock-plant; 0095-PLAN, Verification), never part of
preflight, which CI runs on every OS. This expands make -n preflight, which
prints every command that preflight and the targets it calls would run,
without running them, and fails if the plant self-test is among them, or a
recipe line that names its target, check-wallclock-plant. make -n recurses
only through a line that names $(MAKE); a literal `make check-wallclock-plant`
line is printed, not followed, so its target's name is what shows (amended in
0095-PLAN P0 pass 4). As a control, the survey's self-test, which preflight
does run, must be there.

Each case prints PASS or FAIL with its name, and the run goes on.

Usage: scripts/check_wallclock_preflight.py [--make MAKE]   (exit 1 on any FAIL)
"""

from __future__ import annotations

import argparse
import os
import re
import shutil
import subprocess
import sys

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
PLANT_SELF_TEST = "test_wallclock_plant.py"
# The plant self-test's target, as a whole word: check-wallclock-plants or
# precheck-wallclock-plant is another name.
PLANT_TARGET = re.compile(r"(?<![\w-])check-wallclock-plant(?![\w-])")
CONTROL = "test_wallclock_survey.py"
# A make that runs this check passes its flags down through these; the dry
# run is a make of its own, started clean.
MAKE_ENV = frozenset({"MAKEFLAGS", "MFLAGS", "MAKELEVEL", "MAKEOVERRIDES"})
TAIL = 2000  # how much of the dry run's output a failure shows


def dry_run(make: str) -> tuple[int, str]:
    """make -n preflight's exit status and its output."""
    env = {k: v for k, v in os.environ.items() if k not in MAKE_ENV}
    proc = subprocess.run([make, "--no-print-directory", "-n", "preflight"], cwd=ROOT, env=env,
                          capture_output=True, text=True, encoding="utf-8", errors="replace", check=False)
    return proc.returncode, proc.stdout + proc.stderr


def case_control(code: int, out: str) -> list[str]:
    """The dry run worked and reached the survey's self-test."""
    if code != 0:
        return [f"make -n preflight exited {code}; the end of its output:\n{out[-TAIL:]}"]
    if CONTROL not in out:
        return [f"make -n preflight does not list {CONTROL}, which preflight runs; the end of its output:\n"
                f"{out[-TAIL:]}"]
    return []


def case_no_plant(code: int, out: str) -> list[str]:
    """Preflight does not run the plant self-test, directly or through a target it calls.

    A line that names the self-test, or the target check-wallclock-plant, counts: make -n follows a $(MAKE)
    line to the self-test, but only prints a literal make line.
    """
    hits = [ln.strip() for ln in out.splitlines() if PLANT_SELF_TEST in ln or PLANT_TARGET.search(ln)]
    if hits:
        return [f"preflight runs the plant self-test, which a wall clock decides: {hits}"]
    return []


CASES = [case_control, case_no_plant]


def main(argv: list[str] | None = None) -> int:
    ap = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    ap.add_argument("--make", default="make", help="the make to dry-run (default make)")
    args = ap.parse_args(argv)
    if shutil.which(args.make) is None:
        print(f"FAIL setup: {args.make} is not on PATH")
        return 1
    code, out = dry_run(args.make)
    failed = 0
    for case in CASES:
        name = case.__name__.removeprefix("case_")
        fails = case(code, out)
        if fails:
            failed += 1
            for f in fails:
                print(f"FAIL {name}: {f}")
        else:
            print(f"PASS {name}")
    print(f"check_wallclock_preflight: {len(CASES) - failed} passed, {failed} failed")
    return 1 if failed else 0


if __name__ == "__main__":
    sys.exit(main())
