#!/usr/bin/env python3
"""Self-test for scripts/wallclock_survey.py (0095-PLAN P0 step 4; 0095-MADR R37, R13, R39).

Runs the survey over scripts/testdata/wallclock/survey, a fixture tree with one
site of each class and its own tables (classes.json), and over copies of it
with one thing changed: lines moved, a socket planted in a bubble, an EXTRA
site taken away, a file using context.WithTimeoutCause and WithDeadlineCause
added. Each case prints PASS or FAIL with its name and the run goes
on; a broken fixture class must turn the totals case red.

Usage: scripts/test_wallclock_survey.py   (exit 1 on any FAIL)
"""

from __future__ import annotations

import csv
import json
import os
import shutil
import subprocess
import sys
import tempfile

HERE = os.path.dirname(os.path.abspath(__file__))
SURVEY = os.path.join(HERE, "wallclock_survey.py")
FIXTURE = os.path.join(HERE, "testdata", "wallclock", "survey")
SITES = "pkg/sites_test.go"
CLEAN = "pkg/clean_test.go"

WANT_TOTALS = {"A": 3, "D": 2, "B-risk": 2, "B-ok": 1, "C": 2, "F": 2, "N": 1, "I": 1, "P": 1, "X": 2,
               "UNREVIEWED": 1}


def run(root: str, *extra: str) -> tuple[int, str]:
    cmd = [sys.executable, "-B", SURVEY, "--root", root, "--classes", os.path.join(root, "classes.json"), *extra]
    proc = subprocess.run(cmd, capture_output=True, text=True, check=False)
    return proc.returncode, proc.stdout + proc.stderr


def totals(out: str) -> dict[str, int]:
    got = {}
    for line in out.splitlines():
        name, sep, n = line.partition("\t")
        if sep and n.isdigit():
            got[name] = int(n)
    return got


def copy_fixture(tmp: str) -> str:
    dst = os.path.join(tmp, "survey")
    shutil.copytree(FIXTURE, dst)
    return dst


def edit(path: str, old: str, new: str) -> None:
    with open(path, encoding="utf-8") as fh:
        text = fh.read()
    if text.count(old) != 1:
        raise RuntimeError(f"{path}: {old!r} is not there exactly once")
    with open(path, "w", encoding="utf-8") as fh:
        fh.write(text.replace(old, new))


def tsv_rows(path: str) -> list[dict[str, str]]:
    with open(path, encoding="utf-8") as fh:
        return list(csv.DictReader(fh, delimiter="\t"))


def case_totals(tmp: str) -> list[str]:
    code, out = run(FIXTURE)
    fails = []
    if code != 0:
        fails.append(f"exit {code} without --check:\n{out}")
    if totals(out) != WANT_TOTALS:
        fails.append(f"totals {totals(out)}, want {WANT_TOTALS}")
    return fails


def case_kinds(tmp: str) -> list[str]:
    """R13: a string duration and a child's sleep are sites; --tsv and --md are written."""
    tsv, md = os.path.join(tmp, "sites.tsv"), os.path.join(tmp, "survey.md")
    run(FIXTURE, "--tsv", tsv, "--md", md)
    fails = []
    rows = tsv_rows(tsv) if os.path.exists(tsv) else []
    kinds = {(r["func"], r["kind"]): r["class"] for r in rows}
    if kinds.get(("TestEnv", "strdur")) != "F" or kinds.get(("TestEnv", "childsleep")) != "C":
        fails.append(f"TestEnv's string duration and child sleep: {kinds}")
    if len(rows) != sum(WANT_TOTALS.values()):
        fails.append(f"{len(rows)} TSV rows, want {sum(WANT_TOTALS.values())}")
    if not os.path.exists(md) or "## Totals by class" not in open(md, encoding="utf-8").read():
        fails.append("no Markdown survey written")
    return fails


def case_moved_lines(tmp: str) -> list[str]:
    """R37: classes follow (file, function, text), not line numbers."""
    root = copy_fixture(tmp)
    edit(os.path.join(root, SITES), "func TestWindow(", "// moved\n// moved\n// moved\n\nfunc TestWindow(")
    tsv = os.path.join(tmp, "moved.tsv")
    code, out = run(root, "--tsv", tsv)
    fails = []
    if totals(out) != WANT_TOTALS:
        fails.append(f"totals after moving lines {totals(out)}, want {WANT_TOTALS}")
    lines = {r["func"]: int(r["line"]) for r in tsv_rows(tsv) if r["func"] == "TestWindow"}
    if lines.get("TestWindow", 0) < 22:
        fails.append(f"TestWindow's site did not move: {lines}")
    if "unused entry" in out:
        fails.append(f"an entry matched no site after the move:\n{out}")
    return fails


def case_occurrence(tmp: str) -> list[str]:
    """Two sites with the same text in one function take their own classes by occurrence."""
    tsv = os.path.join(tmp, "twice.tsv")
    run(FIXTURE, "--tsv", tsv)
    got = [r["class"] for r in tsv_rows(tsv) if r["func"] == "TestTwice"]
    return [] if got == ["B-risk", "A"] else [f"TestTwice classes {got}, want ['B-risk', 'A']"]


def case_r39_planned(tmp: str) -> list[str]:
    """R39: a planned T1 site whose test reaches a socket through a helper is flagged."""
    _, out = run(FIXTURE)
    want = "R39 flag: pkg/sites_test.go:103 TestPlanned (test TestPlanned): TestPlanned -> listen (net.)"
    fails = [] if want in out else [f"missing {want!r} in:\n{out}"]
    if "R39 violation" in out:
        fails.append(f"a violation in the clean fixture:\n{out}")
    return fails


def case_r39_plant(tmp: str) -> list[str]:
    """R39's plant: a socket planted in a T1 test makes the survey flag it, and --check fail on it."""
    root = copy_fixture(tmp)
    edit(os.path.join(root, CLEAN), "<-ch\n", "<-ch\n\t\t_ = httptest.NewServer(nil)\n")
    code, out = run(root, "--check", "--files", CLEAN)
    want = "R39 violation: pkg/clean_test.go TestCleanBubble: TestCleanBubble (httptest.)"
    fails = [] if want in out else [f"missing {want!r} in:\n{out}"]
    if code != 1 or "FAIL R39 pkg/clean_test.go TestCleanBubble" not in out:
        fails.append(f"--check exit {code}, want 1 with a FAIL R39 line:\n{out}")
    return fails


def case_check(tmp: str) -> list[str]:
    """Gate G6: --check fails on a gated site in scope and passes a file with none."""
    fails = []
    code, out = run(FIXTURE, "--check")
    for want in ("FAIL A pkg/sites_test.go:", "FAIL D ", "FAIL B-risk ", "FAIL B-ok ", "FAIL UNREVIEWED "):
        if want not in out:
            fails.append(f"--check over the fixture lacks {want!r}")
    if code != 1:
        fails.append(f"--check over the fixture: exit {code}, want 1")
    code, out = run(FIXTURE, "--check", "--files", CLEAN)
    if code != 0 or "FAIL" in out:
        fails.append(f"--check over {CLEAN}: exit {code}, want 0:\n{out}")
    return fails


def case_keep(tmp: str) -> list[str]:
    """A site a ruling keeps passes --check."""
    root = copy_fixture(tmp)
    tables_path = os.path.join(root, "classes.json")
    with open(tables_path, encoding="utf-8") as fh:
        tables = json.load(fh)
    tables["keep"] = [["pkg/sites_test.go", "TestStray", "time.Sleep(3 * time.Millisecond)"]]
    with open(tables_path, "w", encoding="utf-8") as fh:
        json.dump(tables, fh)
    _, out = run(root, "--check")
    return [] if "FAIL UNREVIEWED" not in out and "FAIL A " in out else [f"KEEP not honoured:\n{out}"]


def case_extra_missing(tmp: str) -> list[str]:
    """An EXTRA site that is gone is reported, and fails --check."""
    root = copy_fixture(tmp)
    edit(os.path.join(root, SITES), "if took > 100*time.Millisecond {", "if took > 200*time.Millisecond {")
    code, out = run(root, "--check", "--files", SITES)
    if code == 1 and "FAIL EXTRA missing: pkg/sites_test.go `took > 100*time.Millisecond`" in out:
        return []
    return [f"exit {code}, want 1 with the EXTRA problem:\n{out}"]


CAUSE_TEST = """package pkg

import (
\t"context"
\t"errors"
\t"testing"
\t"time"
)

func TestCause(t *testing.T) {
\tctx, cancel := context.WithTimeoutCause(context.Background(), time.Second, errors.New("slow"))
\tdefer cancel()
\tctx, stop := context.WithDeadlineCause(ctx, time.Unix(0, 0), errors.New("late"))
\tdefer stop()
\t<-ctx.Done()
}
"""


def case_cause(tmp: str) -> list[str]:
    """context.WithTimeoutCause and WithDeadlineCause are sites, of their own kinds, beside WithTimeout."""
    root = copy_fixture(tmp)
    with open(os.path.join(root, "pkg", "cause_test.go"), "w", encoding="utf-8") as fh:
        fh.write(CAUSE_TEST)
    tsv = os.path.join(tmp, "cause.tsv")
    code, out = run(root, "--tsv", tsv)
    rows = tsv_rows(tsv) if os.path.exists(tsv) else []
    got = [(r["line"], r["kind"]) for r in rows if r["func"] == "TestCause"]
    want = [("11", "context.WithTimeoutCause"), ("13", "context.WithDeadlineCause")]
    fails = [] if got == want else [f"TestCause sites {got}, want {want}"]
    if code != 0:
        fails.append(f"exit {code}:\n{out}")
    return fails


def case_bad_files(tmp: str) -> list[str]:
    code, out = run(FIXTURE, "--files", "pkg/nosuch_test.go")
    return [] if code == 2 and "not a scanned file" in out else [f"exit {code} for an unknown --files:\n{out}"]


CASES = [case_totals, case_kinds, case_moved_lines, case_occurrence, case_r39_planned, case_r39_plant, case_check,
         case_keep, case_extra_missing, case_cause, case_bad_files]


def main() -> int:
    failed = 0
    for case in CASES:
        with tempfile.TemporaryDirectory(prefix="wallclock-survey-") as tmp:
            try:
                fails = case(tmp)
            except Exception as exc:  # a case that cannot run is a FAIL, and the run goes on
                fails = [f"{type(exc).__name__}: {exc}"]
        name = case.__name__.removeprefix("case_")
        if fails:
            failed += 1
            for f in fails:
                print(f"FAIL {name}: {f}")
        else:
            print(f"PASS {name}")
    print(f"test_wallclock_survey: {len(CASES) - failed} passed, {failed} failed")
    return 1 if failed else 0


if __name__ == "__main__":
    sys.exit(main())
