#!/usr/bin/env python3
"""Re-ground path:line citations from a base commit to HEAD.

Usage: reground.py CITES_TSV [--repo DIR] [--head REV] [--skip-index-rows]

CITES_TSV rows are: label, base, path, start[-end] (tab separated; blank lines
and lines starting with # are skipped). For each, the cited range's first and
last lines are read at base and searched, stripped, in the same file at HEAD
(or --head). One line is printed per cite:

  HELD LABEL path:range -> :range | `first line`
  MOVED ...                          the range now sits elsewhere
  GONE ...                           the first line, or the file, is not at HEAD
  FAIL ...                           the cite cannot be read at its base

A first line found more than once is marked "(ambiguous: N matches)" and the
match nearest the old line is used. A closing line "reground: ..." counts each
word. The exit status is 1 when any cite is FAIL or a row is malformed, else 0:
MOVED and GONE are the result, not a failure of the run.

--skip-index-rows leaves out the labels of the form G<number>: the rows of the
Evidence index that go-shared's check_claims.py reads with --rev (0076-PLAN,
"Re-ground first"). scripts/evidence/reground-cites-0076.tsv is the list for
docs/decisions/0076-PLAN-minion-sub-agents-on-any-model-over-in-process-acp.md.
"""

from __future__ import annotations

import argparse
import re
import subprocess
import sys
from collections import Counter

INDEX_LABEL = re.compile(r"G\d+")


def show(repo: str, rev: str, path: str) -> list[str] | None:
    """The file's lines at rev, or None when git cannot show it."""
    proc = subprocess.run(
        ["git", "-C", repo, "show", f"{rev}:{path}"], capture_output=True, text=True, check=False
    )
    if proc.returncode != 0:
        return None
    return proc.stdout.split("\n")


def find_all(lines: list[str], text: str) -> list[int]:
    return [i + 1 for i, line in enumerate(lines) if line.strip() == text]


def nearest(cands: list[int], want: int) -> int | None:
    return min(cands, key=lambda c: abs(c - want)) if cands else None


def check(repo: str, head: str, label: str, base: str, path: str, rng: str) -> str:
    a, _, b = rng.partition("-")
    start = int(a)
    end = int(b) if b else start
    old = show(repo, base, path)
    new = show(repo, head, path)
    if old is None:
        return f"FAIL {label} {path}:{rng} not at {base}"
    if new is None:
        return f"GONE {label} {path}:{rng} file absent at {head}"
    if start < 1 or end < start or end > len(old):
        return f"FAIL {label} {path}:{rng} beyond {base}'s {len(old)} lines"
    s_text = old[start - 1].strip()
    e_text = old[end - 1].strip()
    hs = find_all(new, s_text)
    he = find_all(new, e_text)
    ns = nearest(hs, start)
    ne = nearest(he, end + ((ns - start) if ns else 0))
    if ns is None:
        return f"GONE {label} {path}:{rng} @{base} first line `{s_text[:70]}` not found at {head}"
    new_rng = f"{ns}" if start == end else f"{ns}-{ne if ne else '?'}"
    status = "HELD" if (ns == start and (start == end or ne == end)) else "MOVED"
    amb = f" (ambiguous: {len(hs)} matches)" if len(hs) > 1 else ""
    return f"{status} {label} {path}:{rng} -> :{new_rng}{amb} | `{s_text[:80]}`"


def run(tsv: str, repo: str, head: str, skip_index: bool) -> int:
    counts: Counter[str] = Counter()
    try:
        with open(tsv, encoding="utf-8") as fh:
            rows = fh.read().split("\n")
    except OSError as exc:
        print(f"FAIL {tsv}: {exc}")
        return 1
    for raw in rows:
        if not raw or raw.startswith("#"):
            continue
        parts = raw.split("\t")
        if len(parts) != 4:
            print(f"FAIL bad row: {raw}")
            counts["FAIL"] += 1
            continue
        if skip_index and INDEX_LABEL.fullmatch(parts[0]):
            continue
        try:
            line = check(repo, head, *parts)
        except ValueError as exc:
            line = f"FAIL {parts[0]} {exc}"
        print(line)
        counts[line.split(" ", 1)[0]] += 1
    total = sum(counts.values())
    print(
        f"reground: {total} cites: {counts['HELD']} held, {counts['MOVED']} moved, "
        f"{counts['GONE']} gone, {counts['FAIL']} fail"
    )
    return 1 if counts["FAIL"] else 0


def main(argv: list[str]) -> int:
    ap = argparse.ArgumentParser(description="Re-ground path:line citations from a base commit to HEAD.")
    ap.add_argument("cites", metavar="CITES_TSV")
    ap.add_argument("--repo", default=".", help="the git checkout the cites name (default: the current directory)")
    ap.add_argument("--head", default="HEAD", help="the revision to find each cite at (default: HEAD)")
    ap.add_argument("--skip-index-rows", action="store_true", help="leave out labels of the form G<number>")
    args = ap.parse_args(argv)
    return run(args.cites, args.repo, args.head, args.skip_index_rows)


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
