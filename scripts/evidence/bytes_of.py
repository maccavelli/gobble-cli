#!/usr/bin/env python3
"""Print a file's size in bytes, trimmed of surrounding whitespace as gobble trims a section.

Usage: bytes_of.py FILE

An unreadable file prints a FAIL line and exits 1. An evidence row of
docs/decisions/0076-PLAN-minion-sub-agents-on-any-model-over-in-process-acp.md
(E21) runs this over scripts/evidence/inputs/coordinator-fallback-r240.txt.
"""

from __future__ import annotations

import sys
from pathlib import Path


def main(argv: list[str]) -> int:
    if len(argv) != 1:
        print(__doc__)
        return 2
    try:
        text = Path(argv[0]).read_text(encoding="utf-8")
    except (OSError, UnicodeDecodeError) as exc:
        print(f"FAIL {argv[0]}: {exc}")
        return 1
    print(f"{len(text.strip().encode('utf-8'))} bytes")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
