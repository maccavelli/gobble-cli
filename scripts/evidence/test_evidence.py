#!/usr/bin/env python3
"""Test the evidence helpers beside this file, and plant a fault in each.

Usage:
  scripts/evidence/test_evidence.py [--scripts DIR]
  scripts/evidence/test_evidence.py --plants

Without --plants, every case runs against the helpers in DIR (default: this
directory) and each failure prints a FAIL line naming its case; the run goes
on and exits 1 if any case failed. With --plants, each plant is one change to
a copy of one helper in a temporary directory; the cases run against that copy
and the plant is CAUGHT only if a named case fails. A plant no case catches is
a FAIL, and the exit status is 1.

The helpers serve docs/decisions/0076-PLAN-minion-sub-agents-on-any-model-over-in-process-acp.md's
evidence rows (E14, E21, E22, E28) and its re-ground of citations.
"""

from __future__ import annotations

import argparse
import hashlib
import shutil
import subprocess
import sys
import tempfile
from collections.abc import Callable
from dataclasses import dataclass
from pathlib import Path

HERE = Path(__file__).resolve().parent
INPUT = HERE / "inputs" / "coordinator-fallback-r240.txt"
# The bytes of the input as it stood in the session scratch directory, 2026-11-29 (E21: 1731 bytes trimmed).
INPUT_SHA256 = "cfb5e0aa7d2a8754a5497cb3f59920810e54e1277e9e2ca4b1ef21c5780e190a"

GIT = ["git", "-c", "user.name=t", "-c", "user.email=t@example.invalid", "-c", "commit.gpgsign=false",
       "-c", "core.hooksPath=/dev/null"]

MADR = """# Title

### gobble's built-in fallback

```markdown
Intro.
The user sees each minion's own words in chat, and its questions come from the minion itself. Do not repeat what chat shows.
Outro.
```
"""


@dataclass
class Run:
    rc: int
    out: str


def run_script(scripts: Path, name: str, *args: str) -> Run:
    proc = subprocess.run([sys.executable, "-I", str(scripts / name), *args], capture_output=True, text=True,
                          check=False)
    return Run(proc.returncode, proc.stdout + proc.stderr)


def git(repo: Path, *args: str) -> str:
    proc = subprocess.run([*GIT, "-C", str(repo), *args], capture_output=True, text=True, check=True)
    return proc.stdout.strip()


def expect(cond: bool, why: str) -> str | None:
    return None if cond else why


# Cases return None, or why they failed.

def case_lines_range(scripts: Path, tmp: Path) -> str | None:
    (tmp / "a.txt").write_text("one\ntwo\nthree\nfour\n", encoding="utf-8")
    r = run_script(scripts, "lines.py", str(tmp), "a.txt:2-3")
    return expect(r.rc == 0 and r.out == "== a.txt:2-3\n    2  two\n    3  three\n", f"exit {r.rc}, output {r.out!r}")


def case_lines_single(scripts: Path, tmp: Path) -> str | None:
    (tmp / "a.txt").write_text("one\ntwo\n", encoding="utf-8")
    r = run_script(scripts, "lines.py", str(tmp), "a.txt:2")
    return expect(r.rc == 0 and "    2  two" in r.out, f"exit {r.rc}, output {r.out!r}")


def case_lines_missing(scripts: Path, tmp: Path) -> str | None:
    (tmp / "a.txt").write_text("one\ntwo\n", encoding="utf-8")
    r = run_script(scripts, "lines.py", str(tmp), "gone.txt:1", "a.txt:1")
    if not (r.rc == 1 and r.out.startswith("FAIL gone.txt:1") and "    1  one" in r.out):
        return f"a missing file: want exit 1, a FAIL line and the next spec printed; exit {r.rc}, output {r.out!r}"
    r = run_script(scripts, "lines.py", str(tmp), "a.txt:9")
    return expect(r.rc == 1 and r.out.startswith("FAIL a.txt:9"),
                  f"a range past the end: want exit 1 and a FAIL line; exit {r.rc}, output {r.out!r}")


def case_bytes_trimmed(scripts: Path, tmp: Path) -> str | None:
    (tmp / "b.txt").write_text("\n  héllo  \n\n", encoding="utf-8")
    r = run_script(scripts, "bytes_of.py", str(tmp / "b.txt"))
    return expect(r.rc == 0 and r.out == "6 bytes\n", f"want '6 bytes' (trimmed, UTF-8); exit {r.rc}, output {r.out!r}")


def case_bytes_missing(scripts: Path, tmp: Path) -> str | None:
    r = run_script(scripts, "bytes_of.py", str(tmp / "absent.txt"))
    return expect(r.rc == 1 and r.out.startswith("FAIL "), f"exit {r.rc}, output {r.out!r}")


def case_input_digest_and_size(scripts: Path, tmp: Path) -> str | None:
    digest = hashlib.sha256(INPUT.read_bytes()).hexdigest()
    if digest != INPUT_SHA256:
        return f"the committed input's sha256 is {digest}, want {INPUT_SHA256}"
    r = run_script(scripts, "bytes_of.py", str(INPUT))
    return expect(r.rc == 0 and r.out == "1731 bytes\n", f"E21 wants 1731 bytes; exit {r.rc}, output {r.out!r}")


def case_fallback_amends(scripts: Path, tmp: Path) -> str | None:
    madr = tmp / "madr.md"
    out = tmp / "out.md"
    madr.write_text(MADR, encoding="utf-8")
    r = run_script(scripts, "fallback_text.py", str(madr), str(out))
    text = out.read_text(encoding="utf-8") if out.exists() else ""
    ok = (r.rc == 0 and "amended" in r.out and "If the report's framing says the user has seen it in full" in text
          and "Do not repeat what chat shows." not in text and text.startswith("Intro.\n") and text.endswith("Outro.\n"))
    return expect(ok, f"exit {r.rc}, output {r.out!r}, text {text!r}")


def case_fallback_anchor_missing(scripts: Path, tmp: Path) -> str | None:
    madr = tmp / "madr.md"
    out = tmp / "out.md"
    madr.write_text(MADR.replace(" Do not repeat what chat shows.", ""), encoding="utf-8")
    r = run_script(scripts, "fallback_text.py", str(madr), str(out))
    return expect(r.rc == 1 and r.out.startswith("FAIL anchor") and not out.exists(),
                  f"want exit 1, a FAIL anchor line and no output file; exit {r.rc}, output {r.out!r}")


def case_fallback_no_draft(scripts: Path, tmp: Path) -> str | None:
    madr = tmp / "madr.md"
    madr.write_text("# Title\n", encoding="utf-8")
    r = run_script(scripts, "fallback_text.py", str(madr), str(tmp / "out.md"))
    return expect(r.rc == 1 and r.out.startswith("FAIL "), f"exit {r.rc}, output {r.out!r}")


def make_repo(tmp: Path) -> tuple[Path, str]:
    """A repository with a base commit and a HEAD commit that moves, drops and keeps lines."""
    repo = tmp / "repo"
    repo.mkdir()
    git(repo, "init", "-q", "-b", "main")
    base = "alpha\nbeta\ngamma\ndelta\nepsilon\ndup\nzeta\ndup\n"
    (repo / "f.go").write_text(base, encoding="utf-8")
    (repo / "g.go").write_text("only\n", encoding="utf-8")
    git(repo, "add", "-A")
    git(repo, "commit", "-q", "-m", "base")
    rev = git(repo, "rev-parse", "HEAD")
    # HEAD: two lines inserted above gamma (moved), delta deleted (gone), g.go deleted (gone file).
    (repo / "f.go").write_text("alpha\nbeta\nnew1\nnew2\ngamma\nepsilon\ndup\nzeta\ndup\n", encoding="utf-8")
    (repo / "g.go").unlink()
    git(repo, "add", "-A")
    git(repo, "commit", "-q", "-m", "head")
    return repo, rev


def case_reground_verdicts(scripts: Path, tmp: Path) -> str | None:
    repo, base = make_repo(tmp)
    tsv = tmp / "cites.tsv"
    tsv.write_text(
        "# label\tbase\tpath\tline\n"
        f"HELD1\t{base}\tf.go\t1\n"
        f"MOVED1\t{base}\tf.go\t3\n"
        f"MOVEDR\t{base}\tf.go\t3-5\n"
        f"GONE1\t{base}\tf.go\t4\n"
        f"GONEF\t{base}\tg.go\t1\n"
        f"BADREV\t0000000000000000000000000000000000000000\tf.go\t1\n"
        f"G5\t{base}\tf.go\t1\n",
        encoding="utf-8")
    r = run_script(scripts, "reground.py", str(tsv), "--repo", str(repo))
    want = ["HELD HELD1 f.go:1 -> :1 ", "MOVED MOVED1 f.go:3 -> :5 ", "MOVED MOVEDR f.go:3-5 -> :5-6 ",
            "GONE GONE1 f.go:4 ", "GONE GONEF g.go:1 file absent", "FAIL BADREV f.go:1 not at "]
    for w in want:
        if not any(ln.startswith(w) for ln in r.out.splitlines()):
            return f"no line starting {w!r}; output {r.out!r}"
    if "reground: 7 cites: 2 held, 2 moved, 2 gone, 1 fail" not in r.out:
        return f"summary line wrong; output {r.out!r}"
    return expect(r.rc == 1, f"a FAIL cite wants exit 1, got {r.rc}")


def case_reground_ambiguous_and_skip(scripts: Path, tmp: Path) -> str | None:
    repo, base = make_repo(tmp)
    tsv = tmp / "cites.tsv"
    tsv.write_text(f"AMB\t{base}\tf.go\t6\nG9\t{base}\tf.go\t1\n", encoding="utf-8")
    r = run_script(scripts, "reground.py", str(tsv), "--repo", str(repo), "--skip-index-rows")
    amb = next((ln for ln in r.out.splitlines() if ln.startswith("MOVED AMB ")), "")
    ok = (r.rc == 0 and "(ambiguous: 2 matches)" in amb and "-> :7 " in amb and "G9" not in r.out
          and "reground: 1 cites: 0 held, 1 moved, 0 gone, 0 fail" in r.out)
    return expect(ok, f"want AMB moved to the nearer line 7, ambiguous, G9 skipped, exit 0; exit {r.rc}, output {r.out!r}")


def case_reground_bad_row(scripts: Path, tmp: Path) -> str | None:
    tsv = tmp / "cites.tsv"
    tsv.write_text("only\ttwo\n", encoding="utf-8")
    r = run_script(scripts, "reground.py", str(tsv), "--repo", str(tmp))
    return expect(r.rc == 1 and "FAIL bad row: only\ttwo" in r.out, f"exit {r.rc}, output {r.out!r}")


def case_reground_list_parses(scripts: Path, tmp: Path) -> str | None:
    rows = [ln for ln in (HERE / "reground-cites-0076.tsv").read_text(encoding="utf-8").splitlines()
            if ln and not ln.startswith("#")]
    bad = [ln for ln in rows if len(ln.split("\t")) != 4]
    index_rows = [ln for ln in rows if ln.split("\t")[0].startswith("G") and ln.split("\t")[0][1:].isdigit()]
    return expect(len(rows) == 87 and not bad and len(index_rows) == 17,
                  f"want 87 four-column cites, 17 of them index rows; got {len(rows)}, {len(bad)} malformed, "
                  f"{len(index_rows)} index rows")


CASES: dict[str, Callable[[Path, Path], str | None]] = {
    "lines-range": case_lines_range,
    "lines-single": case_lines_single,
    "lines-missing": case_lines_missing,
    "bytes-trimmed": case_bytes_trimmed,
    "bytes-missing": case_bytes_missing,
    "input-digest-and-size": case_input_digest_and_size,
    "fallback-amends": case_fallback_amends,
    "fallback-anchor-missing": case_fallback_anchor_missing,
    "fallback-no-draft": case_fallback_no_draft,
    "reground-verdicts": case_reground_verdicts,
    "reground-ambiguous-and-skip": case_reground_ambiguous_and_skip,
    "reground-bad-row": case_reground_bad_row,
    "reground-list-parses": case_reground_list_parses,
}


def run_cases(scripts: Path) -> list[str]:
    """The names of the failing cases, each reported as a FAIL line."""
    failed: list[str] = []
    for name, fn in CASES.items():
        with tempfile.TemporaryDirectory() as td:
            try:
                why = fn(scripts, Path(td))
            except Exception as exc:  # noqa: BLE001  a case that crashes is a failing case
                why = f"raised {type(exc).__name__}: {exc}"
        if why is not None:
            print(f"FAIL {name}: {why}")
            failed.append(name)
    return failed


# Each plant: helper, the text replaced (exactly once), its replacement, and the cases that must catch it.
PLANTS = [
    ("lines-off-by-one", "lines.py", "for i in range(start, min(end, len(lines)) + 1):",
     "for i in range(start, min(end, len(lines))):", ["lines-range"]),
    ("lines-missing-exit-0", "lines.py", 'print(f"FAIL {spec}: {exc}")\n            rc = 1\n            continue\n        if start',
     'print(f"FAIL {spec}: {exc}")\n            continue\n        if start', ["lines-missing"]),
    ("bytes-untrimmed", "bytes_of.py", "text.strip().encode", "text.encode", ["bytes-trimmed", "input-digest-and-size"]),
    ("bytes-no-fail", "bytes_of.py", "except (OSError, UnicodeDecodeError) as exc:", "except UnicodeDecodeError as exc:",
     ["bytes-missing"]),
    ("fallback-keeps-dropped", "fallback_text.py", '.replace(DROPPED, "", 1)', ".replace(DROPPED, DROPPED, 1)",
     ["fallback-amends"]),
    ("fallback-skips-anchor-check", "fallback_text.py", "if count != 1:", "if count < 0:", ["fallback-anchor-missing"]),
    ("reground-everything-held", "reground.py", 'status = "HELD" if (ns == start', 'status = "HELD" if (True or ns == start',
     ["reground-verdicts", "reground-ambiguous-and-skip"]),
    ("reground-gone-as-moved", "reground.py", "    if ns is None:\n        return f\"GONE {label}",
     "    if ns is None and hs:\n        return f\"GONE {label}", ["reground-verdicts"]),
    ("reground-fail-exit-0", "reground.py", 'return 1 if counts["FAIL"] else 0', "return 0",
     ["reground-verdicts", "reground-bad-row"]),
]


def run_plants() -> int:
    bad = 0
    for name, helper, old, new, cases in PLANTS:
        with tempfile.TemporaryDirectory() as td:
            copy = Path(td) / "scripts"
            shutil.copytree(HERE, copy, ignore=shutil.ignore_patterns("__pycache__"))
            src = (copy / helper).read_text(encoding="utf-8")
            if src.count(old) != 1:
                print(f"FAIL plant {name}: anchor found {src.count(old)} times in {helper}")
                bad += 1
                continue
            (copy / helper).write_text(src.replace(old, new, 1), encoding="utf-8")
            print(f"-- plant {name} in {helper}")
            failed = run_cases(copy)
        missing = [c for c in cases if c not in failed]
        if missing:
            print(f"FAIL plant {name}: not caught by {', '.join(missing)}")
            bad += 1
        else:
            print(f"CAUGHT {name}: {', '.join(failed)}")
    return 1 if bad else 0


def main(argv: list[str]) -> int:
    ap = argparse.ArgumentParser(description="Test the evidence helpers.")
    ap.add_argument("--scripts", type=Path, default=HERE, help="the helpers' directory (default: this one)")
    ap.add_argument("--plants", action="store_true", help="plant a fault in a copy of each helper; each must be caught")
    args = ap.parse_args(argv)
    if args.plants:
        return run_plants()
    failed = run_cases(args.scripts.resolve())
    print(f"test_evidence: {len(CASES)} cases, {len(failed)} failed")
    return 1 if failed else 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
