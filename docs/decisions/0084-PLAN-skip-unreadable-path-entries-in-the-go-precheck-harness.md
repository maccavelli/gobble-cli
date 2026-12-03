---
status: complete
date: 2026-12-03
associated-madr: "0084-MADR-skip-unreadable-path-entries-in-the-go-precheck-harness.md"
---
<!-- markdownlint-disable MD013 MD024 MD033 MD036 MD060 -->

# Implement skipping unreadable PATH entries in the go-precheck harness

Associated MADR: [0084-MADR-skip-unreadable-path-entries-in-the-go-precheck-harness.md](0084-MADR-skip-unreadable-path-entries-in-the-go-precheck-harness.md)

*(2026-12-03: approved with the MADR on the owner's ruling, quoted exactly: **"Approve; build now (Recommended)"**; O1 ruled the same day, **"One stderr line with a count, no entry names (Recommended)"**.)*

## Goal

`scripts/check_go_precheck.py` no longer raises on a `PATH` entry the host cannot resolve, so `make preflight` passes `check-go-precheck` on
the Windows laptop; a readable entry is handled as before.

## Scope

### In scope

* `scripts/check_go_precheck.py`: `_same_dir` (skip on `OSError`), a record of skipped entries, the note at the end of `main` (per O1), the
  `p1` to `p7` tests, a `--path-tests` mode, and the helper plants HP1, HP2, HP4a, HP4b and HP6 (named HP so they do not collide with the shell-script plants PL1 to PL7), which `--self-test` also runs.
* `docs/README.md`: this pair's index rows. `AGENTS.md`, "Pre-add checks": one sentence if the harness's description there needs it.

### Out of scope

* MADR R3 and R10; `scripts/go-precheck.sh`; any gate after `check-go-precheck`.

## Implementation Steps

### Phase 0: re-ground and gate on O1

1. Confirm at HEAD the MADR's lines in `scripts/check_go_precheck.py` (`:84-98`, `:101-102`, `:322-337`, `:363-371`, `:466`) and
   `Makefile:207`, `:262-263`. On the laptop (`run-on-host --need windows`, one command), run
   `python3 -c "import ntpath, inspect; print(inspect.getsource(ntpath))"` into a scratch file and read `realpath`'s tolerated Windows error
   codes; record that 448 is not among them (MADR F1).
2. ~~Do not start Phase 1 until O1 is answered and the MADR is `accepted`.~~ O1 answered and the MADR accepted 2026-12-03.

### Phase 1: the skip, red first

1. **Tests first.** Add `p1` to `p7` (below) and `--path-tests`, which runs only them and exits 1 on a failure, reporting every failure as a
   `FAIL <case>` line. Each simulates the error by patching `os.path.realpath` (a wrapper that raises `OSError` for named entries and calls
   the real function for the rest), so it needs no Windows host. Run them against the unchanged helper: `p1`, `p2`, `p4`, `p5`, `p7` red with
   the `OSError`, `p6` green.
2. **Code.** `_same_dir` resolves each side in a `try` that catches `OSError`; on failure it records the entry in a module-level set and
   returns false. `main` prints the note, on standard error, after the run in both modes, when the set is non-empty (O1 option 1: count only).
3. **Green.** `--path-tests`, then `make check-go-precheck` (the existing `T1` to `T9` and plants unchanged), on this Mac.
4. **Plants** (on scratch copies of the harness, one change each, never the tree): each must turn `--path-tests` red; a plant not caught
   fails `--self-test`.
5. **Docs rows**, then the gates.

### Tests (one per decided row)

| Row | Test | Asserts |
| :--- | :--- | :--- |
| R1 | `p1_skip_one_unreadable` | with one of three entries patched to raise, `_without_gofmt` raises nothing, keeps that entry, and removes the readable gofmt directory |
| R2 | `p2_any_oserror` | `OSError(errno.EACCES, ...)`, `OSError(errno.ELOOP, ...)` and `OSError(448, "x")` are each skipped |
| R4 | `p4_note_counts_and_hides_the_entry` | two failing entries give a line holding `2` and neither entry's text; none gives no line; the exit status is unchanged |
| R5 | `p5_all_unreadable` | every `realpath` raising: `_without_gofmt` returns the entries unchanged; `run_case(no_gofmt=True)` over those entries raises `HarnessError` with today's message (a `PATH` holding no gofmt) |
| R6 | `p6_readable_unchanged` | two spellings of one directory equal, two directories not equal, a nonexistent entry does not raise; `T1` to `T8b` and `t8_second_gofmt` green |
| R7 | `p7_find_bashes_keeps_unresolvable` | two existing candidate paths whose `realpath` raises are both kept (`find_bashes` gained an `extra` argument, default `("/bin/bash",)`, so the test does not depend on `/bin/bash`; see Deviation 2) |
| R9 | the laptop gate | `make preflight` on the laptop passes `check-go-precheck` |

### Plants

| Plant | Change (scratch copy of the harness) | Caught by |
| :--- | :--- | :--- |
| HP1 | `_resolve`'s `except OSError` made one that never matches (the error escapes) | `p1`, `p5`, `p7` |
| HP2 | `except PermissionError` in place of `except OSError` | `p2` |
| HP4a | the note prints each skipped entry | `p4` |
| HP4b | the note removed | `p4` |
| HP6 | `_same_dir` always false | `p6` (`t8_second_gofmt` too, in `--self-test`) |

Before relying on a test, show it red once on its plant, and say so in the execution record, with what the failure looked like.

## Verification

* `python3 scripts/check_go_precheck.py --path-tests`; `make check-go-precheck`.
* `make pre-add-check` (the harness is Python, so gofmt has no file; the run confirms the wrapper accepts it).
* `make preflight` on this Mac through `run-heavy`, and on the Windows laptop through `run-on-host --need windows` (R9). Any failure there
  after `check-go-precheck` is reported to the owner, not fixed under this record.
* `make check-records`; `make markdownlint`; denyscan and the disclosure guard's `redact` dry run on a scratch clone, with the new files
  intent-to-add.

## Rollout and Rollback

A harness-only change, staged and committed by the owner. Rollback is reverting the commit; no product code depends on it.

## Execution record

### Phase 0 (2026-12-03)

* HEAD's lines read and hold (`scripts/check_go_precheck.py:84-98`, `:101-102`, `:322-337`, `:363-371`; `Makefile:207`, `:262-263`).
* **Deviation 1 (2026-12-03).** Step 1 said to read `ntpath.realpath`'s tolerated codes on the laptop and assumed Python 3.12. The laptop runs
  Python 3.14.10, whose `realpath` source was read (`run-on-host --need windows`, `inspect.getsource`), and the source does not by itself show
  whether 448 escapes. The base harness's `--self-test` was run there instead and reproduced the failure: `OSError: [WinError 448]` through
  `ntpath.realpath` and `_getfinalpathname_nonstrict`, at `_same_dir:102`, under `_without_gofmt` from `T8`. MADR F1 is amended to say so.

### Phase 1, pass 1 (2026-12-03)

| Step | Command | Result |
| :--- | :--- | :--- |
| red | `python3 -I <scratch copy with the base _same_dir> --path-tests` | exit 1: `FAIL p1_skip_one_unreadable: PermissionError: [Errno 13] denied`; `p2` the same; `FAIL p4_...: OSError: [Errno 448] untrusted mount point`; `p5` and `p7` the same; `ok p6_readable_unchanged` |
| green | `python3 scripts/check_go_precheck.py --path-tests` | exit 0, six `ok` |
| Mac, full | `run-heavy -- python3 scripts/check_go_precheck.py --self-test` | before the p7 change (below): exit 0, T1 to T8b, `t8_second_gofmt`, p1 to p7 and every plant caught (HP1 by p1, p5, p7; HP2 by p2; HP4a, HP4b by p4; HP6 by p6; PL1 to PL7 as before). After it: see pass 2 |
| laptop | `run-on-host --need windows -- make -k check-go-precheck check-icon markdownlint`, scratch clone | `check-go-precheck` printed `check_go_precheck: skipped 1 PATH entries the host cannot resolve` and failed on one thing: `plant HP1: NOT caught (still green: p7_find_bashes_keeps_unresolvable)`; `check-icon` and `markdownlint` ok |

* **Deviation 2 (2026-12-03).** p7 passed vacuously on Windows: it relied on `/bin/bash`, which Windows lacks, so `find_bashes` had one
  candidate and never called `_same_dir`. `find_bashes` gained a second argument, `extra`, defaulting to `("/bin/bash",)` (production
  behaviour unchanged, its one caller passes one argument), and p7 now passes it two existing temp files. Added to the phase's scope.
* **Deviation 3 (2026-12-03).** The helper plants are named HP1 to HP6 (HP1, HP2, HP4a, HP4b, HP6), not PL*, which the shell-script plants already
  use. MADR and PLAN tables updated.

### Phase 1, pass 2 (2026-12-03)

| Step | Command | Result |
| :--- | :--- | :--- |
| laptop, harness | `run-on-host --need windows -- make -k check-go-precheck check-icon markdownlint`, scratch clone | all three pass: p1 to p7 ok; HP1 (p1, p5, p7), HP2, HP4a, HP4b, HP6 each caught on Windows; the note line printed |
| laptop, preflight | `run-on-host --need windows -- make preflight`, scratch clone at HEAD plus the 0084 files | exit 0, "preflight passed": gofmt, go mod tidy, pre-add-check, go vet, staticcheck, golangci-lint, govulncheck, check-acpext-deps, fix-check, archtest, apidiff, verify-build-metadata, check-records, check-go-precheck, check-icon, markdownlint each ok |
| Mac, full, after the p7 change | `run-heavy -- python3 scripts/check_go_precheck.py --self-test` (ticket `20261203T191600Z-60194-f723`, 2934 s in the queue, 8 s run) | exit 0, "self-test: ok": T1 to T8b and `t8_second_gofmt` ok, p1 to p7 ok, HP1 (p1, p5, p7), HP2, HP4a, HP4b, HP6 and PL1 to PL7 caught (T9 and PL7 n/a: no bash older than 4.4 on this Mac, as before) |
| review | `code-reviewer`, one pass | pass with notes, no Critical or Important: p5's `run_case` half is a tautology (comment added, MADR note); the count includes bash paths (MADR review note) |

Findings outside this record, reported to the owner and not fixed: an earlier laptop preflight run on a scratch clone stopped at
`check-records` with `AttributeError: 'function' object has no attribute 'isspace'` (`scripts/check_records.py:143`). It did not recur: on the
clean HEAD, `check_records.py --check-all` passed with plain `python3` and with `python3 -I`; on the 0084 files it passed three times, plain
twice and with `-I` once; and the full laptop preflight above passed. An intermittent laptop-Python 3.14.10 fault, not a shadowing module.
A preflight of the shared tree stopped at gofmt drift in the other builder's `acpserver/minionshare_0076_test.go`.
