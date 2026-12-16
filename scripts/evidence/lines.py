#!/usr/bin/env python3
"""Print line ranges of files, each range headed by path:start-end.

Usage: lines.py ROOT SPEC [SPEC ...]

SPEC is path:start-end or path:line, relative to ROOT. A missing file, a
range past the end or a malformed SPEC prints a FAIL line and goes on; the
exit status is 1 when any SPEC failed.

An evidence row of docs/decisions/0076-PLAN-minion-sub-agents-on-any-model-over-in-process-acp.md
(E22, E28) runs this against a module-cache directory.
"""

from __future__ import annotations

import sys
from pathlib import Path


def parse(spec: str) -> tuple[str, int, int]:
    path, _, rng = spec.rpartition(":")
    if not path:
        raise ValueError("no path before the colon")
    if "-" in rng:
        a, b = rng.split("-", 1)
        return path, int(a), int(b)
    return path, int(rng), int(rng)


def main(argv: list[str]) -> int:
    if len(argv) < 2:
        print(__doc__)
        return 2
    root = Path(argv[0])
    rc = 0
    for spec in argv[1:]:
        try:
            path, start, end = parse(spec)
        except ValueError as exc:
            print(f"FAIL {spec}: {exc}")
            rc = 1
            continue
        try:
            lines = (root / path).read_text(encoding="utf-8", errors="replace").splitlines()
        except OSError as exc:
            print(f"FAIL {spec}: {exc}")
            rc = 1
            continue
        if start < 1 or start > len(lines):
            print(f"FAIL {spec}: file has {len(lines)} lines")
            rc = 1
            continue
        print(f"== {path}:{start}-{end}")
        for i in range(start, min(end, len(lines)) + 1):
            print(f"{i:5d}  {lines[i - 1][:220]}")
    return rc


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
