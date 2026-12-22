#!/usr/bin/env python3
"""Check docs/README.md's record rows against the records themselves.

Decided by docs/decisions/0091-MADR-reconcile-record-status-with-the-code.md (S22 to S35), built by its PLAN's P1.
scripts/check_records.py validates names, pairing, placement and links; it does not compare a row's status with its
record's `status:`, and it does not check that the index covers the records. This script does both.

Usage:
  python3 scripts/check_record_status.py [--root DIR]
  python3 scripts/check_record_status.py --self-test

Reads docs/README.md, the file names under docs/decisions/, and each MADR or PLAN row's linked record, under --root
(default: the repository root, two levels above this script). Reads nothing else and writes nothing.

One line per problem, `FAIL <record file name> <why>`, then `rows=<n> fail=<n> skipped=<n>` (rows: MADR and PLAN rows
compared; skipped: REPORT and GATES rows). Exit 0 with no FAIL, 1 with any FAIL, 2 when docs/README.md cannot be read
or an argument is wrong. `--self-test` builds each case in a temporary directory, prints `FAIL <case>: <why>` for each
case that does not give its expected lines and exit, goes on, and exits 1 if any failed, else 0.

Python 3.12, standard library only.
"""

from __future__ import annotations

import argparse
import contextlib
import io
import os
import posixpath
import re
import sys
import tempfile
from dataclasses import dataclass, field
from pathlib import Path

REPO = Path(__file__).resolve().parent.parent
RECORD_RE = re.compile(r"^(\d{4})-(MADR|PLAN|REPORT|GATES)-(.+)\.md$")
NUMBER_RE = re.compile(r"^\d{4}$")
LINK_RE = re.compile(r"^\[.*?\]\(([^)\s]+)\)")
WORD_RE = re.compile(r"^(in[ -]progress|[a-z][a-z-]*)")
KINDS = ("MADR", "PLAN", "REPORT", "GATES")
KIND_SET = {
    "MADR": {"proposed", "accepted", "rejected", "deprecated", "superseded"},
    "PLAN": {"proposed", "in-progress", "complete", "superseded"},
}
ALL_STATUS = KIND_SET["MADR"] | KIND_SET["PLAN"]
SPELLINGS = {"in progress": "in-progress", "completed": "complete"}


@dataclass
class Row:
    number: str
    kind: str
    link: str
    status: str


def normalize(word: str) -> str:
    word = word.lower()
    return SPELLINGS.get(word, word.replace(" ", "-"))


def lead_word(cell: str) -> str | None:
    """The first status word of a cell, after any leading struck spans; None when there is none."""
    text = cell.strip()
    while text.startswith("~~"):
        end = text.find("~~", 2)
        if end < 0:
            return None
        text = text[end + 2:].lstrip()
    match = WORD_RE.match(text.lower())
    if not match:
        return None
    return normalize(match.group(1))


def read_rows(text: str) -> list[Row]:
    """The index's rows: cells split on `|`; Number, Kind, Record (a link) and the cell after it, the status."""
    rows = []
    for line in text.splitlines():
        line = line.strip()
        if not line.startswith("|"):
            continue
        cells = [cell.strip() for cell in line.strip("|").split("|")]
        if len(cells) < 3 or not NUMBER_RE.match(cells[0]) or cells[1] not in KINDS:
            continue
        link = LINK_RE.match(cells[2])
        if not link:
            continue
        rows.append(Row(cells[0], cells[1], link.group(1), cells[3] if len(cells) > 3 else ""))
    return rows


def record_status(text: str) -> str | None:
    """The first word of the front matter's `status:`; None when there is no front matter or no status."""
    lines = text.lstrip("\ufeff").splitlines()
    if not lines or lines[0].strip() != "---":
        return None
    status = None
    for line in lines[1:]:
        if line.strip() == "---":
            return status
        if status is None and line.startswith("status:"):
            status = lead_word(line[len("status:"):].strip().strip("\"'"))
    return None  # the block never closes: what follows is body, not front matter


def link_path(link: str) -> str:
    """The record's path relative to --root: README links are relative to docs/."""
    return posixpath.normpath(posixpath.join("docs", link.split("#", 1)[0]))


def compare(root: Path, row: Row) -> str | None:
    """One problem for a MADR or PLAN row, as the text after `FAIL <name> `; None when the row agrees."""
    rel = link_path(row.link)
    name = posixpath.basename(rel)
    try:
        if posixpath.isabs(rel) or rel.startswith(".."):
            return "record unreadable: outside the root"
        text = (root / rel).read_text(encoding="utf-8")
    except (OSError, ValueError):
        return f"record unreadable: {rel}"
    recorded = record_status(text)
    if recorded is None:
        return "record has no status"
    if recorded not in KIND_SET[row.kind]:
        return f"{recorded} is not a {row.kind} status"
    shown = lead_word(row.status)
    if shown is None or shown not in ALL_STATUS:
        return "no status word"
    if shown != recorded:
        return f"readme={shown} record={recorded}"
    return None


def coverage(root: Path, rows: list[Row]) -> list[str]:
    """Index coverage: lines `<name> <why>` for unindexed, twice-indexed and mislabelled records."""
    out = []
    seen: dict[str, int] = {}
    for row in rows:
        rel = link_path(row.link)
        name = posixpath.basename(rel)
        found = RECORD_RE.match(name)
        if not found or (found.group(1), found.group(2)) != (row.number, row.kind):
            out.append(f"{name} row says {row.number} {row.kind}")
        if row.kind in KIND_SET:
            seen[rel] = seen.get(rel, 0) + 1
    for rel, count in seen.items():
        if count > 1:
            out.append(f"{posixpath.basename(rel)} indexed twice")
    try:
        names = sorted(os.listdir(root / "docs" / "decisions"))
    except OSError:
        names = []
    for name in names:
        found = RECORD_RE.match(name)
        if found and found.group(2) in KIND_SET and f"docs/decisions/{name}" not in seen:
            out.append(f"{name} not indexed")
    return out


def run(root: Path) -> tuple[int, list[str]]:
    try:
        text = (root / "docs" / "README.md").read_text(encoding="utf-8")
    except (OSError, ValueError):
        return 2, ["ERROR docs/README.md cannot be read"]
    rows = read_rows(text)
    out = []
    compared = skipped = 0
    for row in rows:
        if row.kind not in KIND_SET:
            skipped += 1
            continue
        compared += 1
        problem = compare(root, row)
        if problem:
            out.append(f"FAIL {posixpath.basename(link_path(row.link))} {problem}")
    out.extend(f"FAIL {line}" for line in coverage(root, rows))
    fails = sum(1 for line in out if line.startswith("FAIL "))
    out.append(f"rows={compared} fail={fails} skipped={skipped}")
    return (1 if fails else 0), out


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description=__doc__.split("\n", 1)[0])
    parser.add_argument("--root", type=Path, default=REPO, help="repository root (default: this script's)")
    parser.add_argument("--self-test", action="store_true", help="run the built-in cases")
    args = parser.parse_args(argv)
    if args.self_test:
        return self_test()
    code, lines = run(args.root)
    for line in lines:
        print(line)
    return code


# ---- self-test -------------------------------------------------------------------------------------------------

@dataclass
class Case:
    name: str
    rows: list[str]
    files: dict[str, str]
    want: list[str]
    code: int
    extra: object = field(default=None)


def fm(status: str | None, body: str = "# t\n") -> str:
    if status is None:
        return "---\ndate: 2026-01-01\n---\n" + body
    return f"---\nstatus: {status}\ndate: 2026-01-01\n---\n{body}"


def row(num: str, kind: str, name: str, status: str) -> str:
    folder = "reports" if kind in ("REPORT", "GATES") else "decisions"
    return f"| {num} | {kind} | [Title {num}]({folder}/{name}) | {status} |"


def summary(rows: int, fail: int, skipped: int = 0) -> str:
    return f"rows={rows} fail={fail} skipped={skipped}"


A = "0001-PLAN-a.md"
B = "0001-PLAN-b.md"


def build(root: Path, rows: list[str], files: dict[str, str]) -> None:
    (root / "docs" / "decisions").mkdir(parents=True)
    (root / "docs" / "reports").mkdir()
    head = "# Docs\n\n| Number | Kind | Record | Status |\n| :--- | :--- | :--- | :--- |\n"
    (root / "docs" / "README.md").write_text(head + "\n".join(rows) + "\n", encoding="utf-8")
    for rel, content in files.items():
        (root / "docs" / rel).write_text(content, encoding="utf-8")


def snapshot(root: Path) -> dict[str, bytes | None]:
    out: dict[str, bytes | None] = {}
    for path in sorted(root.rglob("*")):
        out[path.relative_to(root).as_posix()] = path.read_bytes() if path.is_file() else None
    return out


def cases() -> list[Case]:
    d = "decisions/"
    return [
        Case("match", [row("0001", "PLAN", A, "complete 2026-01-01 (done)")], {d + A: fm("complete")},
             [summary(1, 0)], 0),
        Case("drift", [row("0001", "PLAN", A, "in-progress"), row("0001", "PLAN", B, "in-progress")],
             {d + A: fm("complete"), d + B: fm("in-progress")},
             [f"FAIL {A} readme=in-progress record=complete", summary(2, 1)], 1),
        Case("spellings",
             [row("0001", "PLAN", A, "in progress (x)"), row("0001", "PLAN", B, "completed (y)"),
              row("0002", "PLAN", "0002-PLAN-c.md", "In-Progress")],
             {d + A: fm("in-progress"), d + B: fm("complete"), d + "0002-PLAN-c.md": fm("in progress")},
             [summary(3, 0)], 0),
        Case("struck",
             [row("0001", "PLAN", A, "~~implemented~~ complete (x)"),
              row("0001", "PLAN", B, "~~proposed 2026-01-01~~ ~~approved~~ in progress")],
             {d + A: fm("complete"), d + B: fm("in-progress")}, [summary(2, 0)], 0),
        Case("superseded-by", [row("0001", "PLAN", A, "superseded 2026-01-01 (by 0099)")],
             {d + A: fm("superseded by 0099-PLAN-z.md")}, [summary(1, 0)], 0),
        Case("not-a-status", [row("0001", "PLAN", A, "approved 2026-12-16"), "| 0001 | PLAN | [t](decisions/0001-PLAN-b.md) |"],
             {d + A: fm("in-progress"), d + B: fm("in-progress")},
             [f"FAIL {A} no status word", f"FAIL {B} no status word", summary(2, 2)], 1),
        Case("no-front-matter",
             [row("0001", "PLAN", A, "complete"), row("0001", "PLAN", B, "complete"),
              row("0001", "PLAN", "0001-PLAN-c.md", "complete")],
             {d + A: "# no front matter\n", d + B: fm(None),
              d + "0001-PLAN-c.md": "---\nstatus: complete\n# the block never closes\nstatus: complete\n"},
             [f"FAIL {A} record has no status", f"FAIL {B} record has no status",
              "FAIL 0001-PLAN-c.md record has no status", summary(3, 3)], 1),
        Case("status-cell",
             [f"| 0001 | PLAN | [Title](decisions/{A}) (renamed) | complete 2026-01-01 | an extra column |",
              f"| 0001 | PLAN | [Title](decisions/{B}) | in-progress | complete |"],
             {d + A: fm("complete"), d + B: fm("in-progress")}, [summary(2, 0)], 0),
        Case("missing-file", [row("0001", "PLAN", A, "complete")], {},
             [f"FAIL {A} record unreadable: docs/decisions/{A}", summary(1, 1)], 1),
        Case("report-skipped",
             [row("0001", "REPORT", "0001-REPORT-r.md", "observation"),
              row("0002", "GATES", "0002-GATES-g.md", "observation"), row("0001", "PLAN", A, "complete")],
             {d + A: fm("complete"), "reports/0001-REPORT-r.md": fm("draft")}, [summary(1, 0, 2)], 0),
        Case("unindexed", [row("0001", "PLAN", A, "complete")], {d + A: fm("complete"), d + B: fm("complete")},
             [f"FAIL {B} not indexed", summary(1, 1)], 1),
        Case("twice", [row("0001", "PLAN", A, "complete"), row("0001", "PLAN", A, "complete")],
             {d + A: fm("complete")}, [f"FAIL {A} indexed twice", summary(2, 1)], 1),
        Case("row-mismatch", [row("0002", "MADR", A, "accepted")], {d + A: fm("accepted")},
             [f"FAIL {A} row says 0002 MADR", summary(1, 1)], 1),
        Case("kind-set", [row("0001", "PLAN", A, "accepted")], {d + A: fm("accepted")},
             [f"FAIL {A} accepted is not a PLAN status", summary(1, 1)], 1),
    ]


def run_case(case: Case) -> str | None:
    with tempfile.TemporaryDirectory() as tmp:
        root = Path(tmp)
        build(root, case.rows, case.files)
        code, lines = run(root)
        if (code, lines) != (case.code, case.want):
            return f"got exit {code} {lines!r}, want exit {case.code} {case.want!r}"
        if case.name == "missing-file" and any(tmp in line for line in lines):
            return "the output holds an absolute path"
    return None


def run_reads_only() -> str | None:
    with tempfile.TemporaryDirectory() as tmp:
        root = Path(tmp)
        c = "0002-PLAN-c.md"
        build(root, [row("0001", "PLAN", A, "complete"), row("0002", "PLAN", c, "complete")],
              {"decisions/" + A: fm("complete"), "decisions/" + c: fm("in-progress")})
        before = snapshot(root)
        code, lines = run(root)
        after = snapshot(root)
        if code != 1 or lines[-1:] != [summary(2, 1)]:
            return f"the run's summary is {lines[-1:]!r}"
        if before != after:
            return f"the tree changed: {sorted(set(before) ^ set(after)) or 'file bytes'}"
    return None


def run_abs_link() -> str | None:
    """A link that resolves outside --root is refused and never read, and its path is not printed (S22, S30)."""
    with tempfile.TemporaryDirectory() as tmp, tempfile.TemporaryDirectory() as outside:
        target = Path(outside) / A
        target.write_text(fm("complete"), encoding="utf-8")
        parent = os.path.relpath(target, Path(tmp) / "docs").replace(os.sep, "/")
        root = Path(tmp)
        build(root, [f"| 0001 | PLAN | [Title]({target.as_posix()}) | complete |",
                     f"| 0001 | PLAN | [Title]({parent}) | complete |"], {})
        code, lines = run(root)
        want = [f"FAIL {A} record unreadable: outside the root"] * 2
        want.append(summary(2, 2))
        if (code, lines) != (1, want):
            return f"got exit {code} {lines!r}, want exit 1 {want!r}"
        if any(tmp in line or outside in line for line in lines):
            return "the output holds an absolute path"
    return None


def run_crash_goes_on() -> str | None:
    """A check that raises is a failed case and the run goes on to the next (S32)."""
    def boom() -> str | None:
        raise RuntimeError("x")
    failed, lines = run_checks([("boom", boom), ("bad", lambda: "why"), ("fine", lambda: None)])
    want = ["FAIL boom: crashed: RuntimeError: x", "FAIL bad: why", "self-test: 3 cases, 2 failed"]
    if (failed, lines) != (2, want):
        return f"got {failed} {lines!r}, want 2 {want!r}"
    return None


def run_exit_codes() -> str | None:
    with tempfile.TemporaryDirectory() as tmp:
        root = Path(tmp)
        build(root, [row("0001", "PLAN", A, "complete")], {"decisions/" + A: fm("complete")})
        codes = {"clean": _call(["--root", tmp])}
        (root / "docs" / "decisions" / A).write_text(fm("in-progress"), encoding="utf-8")
        codes["fail"] = _call(["--root", tmp])
        (root / "docs" / "README.md").unlink()
        codes["no-readme"] = _call(["--root", tmp])
        codes["bad-arg"] = _call(["--bogus"])
    want = {"clean": 0, "fail": 1, "no-readme": 2, "bad-arg": 2}
    return None if codes == want else f"exit codes {codes}, want {want}"


def _call(argv: list[str]) -> int:
    with contextlib.redirect_stdout(io.StringIO()), contextlib.redirect_stderr(io.StringIO()):
        try:
            return main(argv)
        except SystemExit as exc:
            return int(exc.code or 0)


def run_checks(checks: list) -> tuple[int, list[str]]:
    """Run each (name, check); a check that returns a reason or raises is a failed case, and the run goes on."""
    failed = 0
    lines = []
    for name, check in checks:
        try:
            why = check()
        except Exception as exc:  # a crashing case is a failed case, and the run goes on
            why = f"crashed: {type(exc).__name__}: {exc}"
        if why:
            failed += 1
            lines.append(f"FAIL {name}: {why}")
    lines.append(f"self-test: {len(checks)} cases, {failed} failed")
    return failed, lines


def self_test() -> int:
    checks = [(case.name, (lambda c=case: run_case(c))) for case in cases()]
    checks += [("reads-only", run_reads_only), ("abs-link", run_abs_link), ("crash-goes-on", run_crash_goes_on),
               ("exit-codes", run_exit_codes)]
    failed, lines = run_checks(checks)
    for line in lines:
        print(line)
    return 1 if failed else 0


if __name__ == "__main__":
    sys.exit(main())
