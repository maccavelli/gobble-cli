#!/usr/bin/env python3
"""Self-test for check_test_isolation.parse_events (0053-MADR amendment A3).

A failing subtest must be reported under its own Test/sub name with its
file:line output, so a CI failure names it. Each case prints a FAIL line and
the run goes on; a plant that drops subtest events must be caught.

Usage: scripts/test_check_test_isolation.py   (exit 1 on any FAIL)
"""

from __future__ import annotations

import json
import os
import sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import check_test_isolation as cti  # noqa: E402

PKG = "example.com/m/internal/cli"


def ev(action: str, test: str = "", output: str = "") -> str:
    d = {"Action": action, "Package": PKG}
    if test:
        d["Test"] = test
    if output:
        d["Output"] = output
    return json.dumps(d)


FIXTURE = [
    ev("run", "TestParent"),
    ev("run", "TestParent/slow"),
    ev("output", "TestParent/slow", "    run_test.go:42: took 2.1s, limit 2s\n"),
    ev("fail", "TestParent/slow"),
    ev("run", "TestParent/ok"),
    ev("pass", "TestParent/ok"),
    ev("run", "TestParent/deep"),
    ev("run", "TestParent/deep/inner"),
    ev("output", "TestParent/deep/inner", "        deep_test.go:7: boom\n"),
    ev("fail", "TestParent/deep/inner"),
    ev("fail", "TestParent/deep"),
    ev("output", "TestParent", "    top_test.go:3: parent line\n"),
    ev("fail", "TestParent"),
    ev("run", "TestPlain"),
    ev("pass", "TestPlain"),
    ev("fail"),
]


def check(parse) -> list[str]:
    """FAIL lines for what parse gets wrong on FIXTURE."""
    got = parse(FIXTURE, "root").get(PKG, {})
    fails = []
    want = {
        "TestParent": "top_test.go:3",
        "TestParent/slow": "run_test.go:42",
        "TestParent/deep/inner": "deep_test.go:7",
    }
    for test, loc in want.items():
        if test not in got:
            fails.append(f"FAIL fixture: {test} is not reported as failing")
        elif not any(loc in l for l in got[test]):
            fails.append(f"FAIL fixture: {test} reported without its {loc} line")
    if "TestParent/ok" in got or "TestPlain" in got:
        fails.append("FAIL fixture: a passing test is reported as failing")
    return fails


def plant_drop_subtests(events, name):
    """The old behaviour: subtest events are not looked at."""
    return cti.parse_events([e for e in events if "/" not in json.loads(e).get("Test", "")], name)


def main() -> int:
    bad = 0
    for line in check(cti.parse_events):
        print(line)
        bad += 1
    if not check(plant_drop_subtests):
        print("FAIL plant: dropping subtest events was not caught")
        bad += 1
    print("test_check_test_isolation: " + ("FAILED" if bad else "ok"))
    return 1 if bad else 0


if __name__ == "__main__":
    sys.exit(main())
