#!/usr/bin/env python3
"""Rebuild gobble's fallback coordinator text from dotfiles 0035-MADR and measure it.

Usage: fallback_text.py MADR_PATH OUT_PATH

Reads the fenced fallback draft under "### gobble's built-in fallback", applies
Amendment 2's Reports change, writes the result to OUT_PATH, and prints the
byte counts before and after (trimmed, UTF-8). A missing file, a missing
draft or an anchor not found exactly once prints a FAIL line and exits 1.

An evidence row of docs/decisions/0076-PLAN-minion-sub-agents-on-any-model-over-in-process-acp.md
(E14) runs this with OUT_PATH in an empty temporary directory.
"""

from __future__ import annotations

import sys
from pathlib import Path

OLD_REPORTS = "The user sees each minion's own words in chat, and its questions come from the minion itself."
NEW_REPORTS = (
    "If the report's framing says the user has seen it in full, the minion spoke in chat under its own "
    "header: do not repeat it. Its questions come from the minion itself."
)
DROPPED = " Do not repeat what chat shows."


def draft(madr: str) -> str:
    """The fenced draft under the fallback heading; ValueError when there is none."""
    lines = madr.splitlines()
    try:
        start = next(i for i, ln in enumerate(lines) if ln.startswith("### gobble's built-in fallback"))
        open_at = next(i for i in range(start, len(lines)) if lines[i].startswith("```markdown"))
        close_at = next(i for i in range(open_at + 1, len(lines)) if lines[i] == "```")
    except StopIteration:
        raise ValueError("no fenced draft under the heading \"### gobble's built-in fallback\"") from None
    return "\n".join(lines[open_at + 1 : close_at]).strip()


def main(argv: list[str]) -> int:
    if len(argv) != 2:
        print(__doc__)
        return 2
    try:
        text = draft(Path(argv[0]).read_text(encoding="utf-8"))
    except (OSError, UnicodeDecodeError, ValueError) as exc:
        print(f"FAIL {argv[0]}: {exc}")
        return 1
    before = len(text.encode("utf-8"))
    for needle in (OLD_REPORTS, DROPPED):
        count = text.count(needle)
        if count != 1:
            print(f"FAIL anchor {needle!r} found {count} times")
            return 1
    amended = text.replace(OLD_REPORTS, NEW_REPORTS, 1).replace(DROPPED, "", 1)
    after = len(amended.encode("utf-8"))
    try:
        Path(argv[1]).write_text(amended + "\n", encoding="utf-8")
    except OSError as exc:
        print(f"FAIL {argv[1]}: {exc}")
        return 1
    print(f"draft {before} bytes; amended {after} bytes")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
