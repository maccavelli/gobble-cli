---
status: accepted
date: 2026-12-03
decision-makers: repository owner
consulted: "gobble at `8fdb51a` (the failure was already present there); `scripts/check_go_precheck.py` and `Makefile` read at HEAD"
informed: none
---
<!-- markdownlint-disable MD013 MD024 MD033 MD036 MD060 -->

# Skip PATH entries the host cannot resolve in the go-precheck harness

Associated PLAN: [0084-PLAN-skip-unreadable-path-entries-in-the-go-precheck-harness.md](0084-PLAN-skip-unreadable-path-entries-in-the-go-precheck-harness.md)

*(2026-12-03: drafted on the owner's ruling of 2026-12-02, quoted exactly with its label: **"Make the script skip unreadable PATH entries, under its own record (Recommended)"**. The option's text: "Robust on any host; a small gobble record and fix." The ruling is the decision to skip. 2026-12-03: accepted, and the PLAN approved, on the owner's rulings, quoted exactly: O1, **"One stderr line with a count, no entry names (Recommended)"**, with "Exit status unchanged; nothing identifying printed."; and the PLAN, **"Approve; build now (Recommended)"**, with "Files don't overlap P5c's; separate builder." Every row is decided or out of scope; none is open.)*

## Context and Problem Statement

On the owner's Windows laptop, `make preflight` stops at `check-go-precheck` (`Makefile:207`, `:262-263`, which runs
`python3 scripts/check_go_precheck.py --self-test`). One entry of the laptop's `PATH` is a mount point Windows will not traverse, and the
harness raises `OSError` (`WinError 448`) on it. The failure is in the harness, not in `scripts/go-precheck.sh`, which it tests, and it was
present at base `8fdb51a`. Line numbers are HEAD's.

### Findings

* **F1. The call.** `_same_dir` (`scripts/check_go_precheck.py:101-102`) is
  `os.path.normcase(os.path.realpath(a)) == os.path.normcase(os.path.realpath(b))`. On Windows, `ntpath.realpath` (non-strict)
  tolerates only some Windows error codes. *Amended 2026-12-03 (PLAN Phase 0, run on the laptop):* the laptop's Python is 3.14.10, not 3.12; the
  base harness's `--self-test` there ends in the traceback `OSError: [WinError 448] The path cannot be traversed because it contains an
  untrusted mount point`, raised through `ntpath.realpath` and `_getfinalpathname_nonstrict` at `_same_dir`'s first `realpath` call
  (`:102`), under `_without_gofmt` from `T8`. The entry is a program-install `bin` directory of the laptop's account (not quoted here). So 448 is
  not tolerated there, shown by the failure itself rather than by reading the stdlib.
  Elsewhere `posixpath.realpath` does not raise on a missing or unreadable entry in non-strict mode, so macOS and Linux never meet this.
* **F2. Every `PATH` entry goes through it.** `_without_gofmt` (`:94-98`) calls `_same_dir(p, g)` for every entry `p` of the base `PATH`, so
  one unresolvable entry stops the case that hides gofmt (`T8`, `T8b`, through `run_case(no_gofmt=True)`, `:142-154`).
  `t8_second_gofmt` (`:322-337`) calls it at `:333` over the same `PATH`.
* **F3. A second caller, not a `PATH` entry.** `find_bashes` (`:363-371`) calls `_same_dir(exe, o)` at `:367` over bash paths that
  `shutil.which` or `os.path.exists` already found. It shares the helper, so it shares the fix.
* **F4. `shutil.which` is not the failing call.** `_gofmt_dirs` (`:84-91`) runs `shutil.which("gofmt", path=p)` per entry; `shutil.which` uses
  `os.path.exists` and `os.access`, which return false rather than raise. An unreadable entry therefore never lands in `_gofmt_dirs`'s
  result, so only `_same_dir`'s `realpath` can fail.
* **F5. Nothing else resolves a `PATH` entry.** `ROOT` and `script.resolve()` (`:43`, `:466`) resolve the repository's own paths, not `PATH`.

## Decision Drivers

* The owner's ruling: the harness skips unreadable `PATH` entries.
* An entry that cannot be resolved cannot hold the gofmt the harness is hiding (F4), so skipping it never leaves a gofmt visible.
* A readable entry's handling must not change.
* The repository's identifier rule: nothing committed carries an account name or real-machine path. A `PATH` entry on a laptop typically
  holds the account name, and harness output ends up in execution records.

## Considered Options

* **A. Treat an entry whose `realpath` raises `OSError` as not equal to anything, and say once, without naming it, that entries were
  skipped** (the ruling).
* **B. The same, with no note.**
* **C. Catch only specific errors (`PermissionError`, `winerror == 448`).**

## Decision Outcome

Chosen option: "A", because it is the owner's ruling, `OSError` is the one base class under which every host's "cannot resolve this path"
arrives (a named code would fail on the next code a host raises, which is how this failure arose), and a count-only note shows that a skip
happened without printing a `PATH` entry (O1 holds the alternatives).

### State table

| Row | Condition | Status | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- | :--- |
| R1 | One `PATH` entry's `realpath` raises `OSError` among readable entries | decided | `_same_dir` returns false for any pair holding it; `_without_gofmt` keeps the entry and still removes every readable gofmt directory; no exception | `p1_skip_one_unreadable` | HP1: `_resolve`'s `except OSError` made one that never matches (the tests fail with the `OSError`) |
| R2 | Which errors count | decided | `OSError` and subclasses, whatever the errno or winerror. Not `ValueError` or others (R3) | `p2_any_oserror`: `EACCES`, `ELOOP` and a plain `OSError(448, ...)` each skipped | HP2: `except PermissionError` in place of `OSError` (the `ELOOP` and plain cases fail) |
| R3 | A non-`OSError` exception from `realpath` (for example `ValueError`) | out of scope | propagates; a `PATH` from the environment cannot hold a NUL, the only source, and a bug elsewhere should not be swallowed | none | none |
| R4 | Is the skip reported | decided (O1 ruled 2026-12-03, count only) | once at the end of `main`, on standard error, one line `check_go_precheck: skipped N PATH entries the host cannot resolve`, with N the number of distinct entries; no entry text; none when N is 0; exit status unchanged | `p4_note_counts_and_hides_the_entry`: with two patched-to-fail entries the line holds `2` and neither entry's text; with none, no line | HP4a: the note prints each entry (the test's text check fails); HP4b: the note is dropped (the test fails) |
| R5 | Every entry is unreadable | decided | no crash from `_same_dir`; `_without_gofmt` returns the entries unchanged; `_gofmt_dirs` is empty (F4), so a `no_gofmt` case ends in today's `HarnessError`, "gofmt is not on PATH; the harness needs the real one", exit 2. That message is true: no gofmt is reachable | `p5_all_unreadable` (every `realpath` patched to fail; a `PATH` holding no gofmt gives the harness error) | none: HP1 turns it red |
| R6 | A readable entry | decided | unchanged: two spellings of one directory are equal, different directories are not, and `T8`, `T8b`, `t8_second_gofmt` and `find_bashes` give the results they give today | `p6_readable_unchanged`, plus the existing `T1` to `T8b` and `t8_second_gofmt` | HP6: `_same_dir` always false (`p6_readable_unchanged` fails; `t8_second_gofmt` fails in `--self-test` too) |
| R7 | `find_bashes` meets an unresolvable bash path (F3) | decided | the path is treated as distinct and kept; the list is built as before | `p7_find_bashes_keeps_unresolvable` | none: HP1 also turns it red |
| R8 | A missing or empty `PATH` entry | decided | unchanged: empty entries are already dropped (`:91`, `:98`); a missing directory resolves without raising (F1) | `p6_readable_unchanged` (a nonexistent entry) | none |
| R9 | The harness is run on the laptop | decided | `make preflight` passes `check-go-precheck`. Gates that follow it are not this record's: a new failure there is a finding for the owner | the PLAN's laptop gate | none |
| R10 | `scripts/go-precheck.sh`, the harness's other production surface | out of scope | the script reads no `PATH` entry beyond `command -v`; the failure was never in it | none | none |

*The plants.* The harness's existing plants edit the shell script under test. This change is to the harness's own helper, so its plants edit
a scratch copy of `check_go_precheck.py` and run the copy's `--path-tests` mode (PLAN, Phase 1), which must exit 1.

*Review note, 2026-12-03 (code-reviewer, verdict pass with notes).* The count N includes an unresolvable bash path (R7) as well as a `PATH`
entry; the note's wording is kept as the owner ruled it. A host where an entry's `realpath` fails but `shutil.which` still sees a gofmt in it
would keep that directory visible (R1's "keep"); `T8` would then fail with "exit 2 expected" and the note's count is the clue. No such host is
known (F4); changing it needs an amendment to R1 and R5.

### Consequences

* Good, because the harness runs on any host whatever its `PATH` holds, and the cause is fixed where it arose.
* Good, because a skip is visible without printing an account name.
* Neutral, because an unreadable entry stays on the `PATH` handed to the cases; it cannot hold a tool the cases need (F4).
* Bad, because `OSError` is broad: a real fault in `realpath` on a readable entry is skipped and noted rather than failing. The note's
  count is the signal.

### Confirmation

The PLAN's gates: every decided row's test green; each plant caught; `make check-go-precheck` and `make preflight` on this Mac;
`make preflight` on the Windows laptop reaching and passing `check-go-precheck`; `make check-records`; `make markdownlint`.

## Pros and Cons of the Options

### A. Skip on `OSError`, with a count-only note

* Good, because it covers every code a host can raise, and the skip is visible.
* Good, because the note carries no identifier.
* Neutral, because a reader cannot tell which entry from the note.

### B. Skip on `OSError`, no note

* Good, because it is the smallest change.
* Bad, because a host whose every entry is skipped fails later with a message that does not say why.

### C. Catch specific errors

* Bad, because the next host or Python release raises another code and the gate stops again; it is the failure this record exists to end.

## More Information

### Open decision for the owner

**O1. The note (R4). Ruled 2026-12-03: option 1.** The options, recommended first:

1. **Count only (Recommended).** One stderr line with the number of entries skipped, no names. No account name reaches output that gets
   pasted into records.
2. **Name each entry.** Easier to find the offending mount point; the entry is printed to the terminal only, never committed by the tool, but
   it would carry the account name into anything the owner pastes.
3. **No note.** Smallest change; a host skipping everything fails later without saying why (R5).

### Evidence index

| Claim | Source |
| :--- | :--- |
| The helper and its callers | `scripts/check_go_precheck.py:101-102`, `:94-98`, `:322-337`, `:363-371` |
| The gate | `Makefile:207`, `:262-263`; `AGENTS.md`, "Pre-add checks" |
| The Windows `realpath` behaviour | PLAN Phase 0: the base harness's `--self-test` run on the laptop (Python 3.14.10), 2026-12-03 |
| The failure | the owner's report: `WinError 448` at `make preflight`, base `8fdb51a` |
