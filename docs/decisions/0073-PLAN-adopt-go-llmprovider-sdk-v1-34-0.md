---
status: complete
date: 2026-11-29
associated-madr: "0073-MADR-adopt-go-llmprovider-sdk-v1-34-0.md"
---
<!-- markdownlint-disable MD013 MD024 MD033 MD036 MD060 -->

# Implement Adopting go-llmprovider-sdk v1.34.0 for gobble v0.12.0

Associated MADR: [0073-MADR-adopt-go-llmprovider-sdk-v1-34-0.md](0073-MADR-adopt-go-llmprovider-sdk-v1-34-0.md)

*(2026-11-28, deviation 3: the adoption target is now go-llmprovider-sdk `v1.35.0`, under the owner's "Hold v0.12.0 for SDK v1.35.0";
`v1.34.0` in the title, the goal and the steps above deviation 3 is the pass-1 and pass-2 target, kept as history.)*

*(2026-11-27: the owner's instruction, quoted in the MADR, is the approval: bump, docs, gates, green CI, then tag `v0.12.0`. The agent stages,
commits and tags nothing; the coordinator stages, the owner commits, pushes and tags.)*

## Goal

`go.mod` requires go-llmprovider-sdk `v1.34.0`, the docs that name the pin say so, every gate passes, and the tree is ready for the owner's
commit and the `v0.12.0` tag.

## Scope

### In scope

* `go.mod`, `go.sum` (the pin, plus what `go mod tidy` demands).
* `README.md:186`, `docs/architecture.md:202`, `docs/README.md` (this pair's index rows).
* A gobble test that turns red at the bump, under MADR row S3 only.

### Out of scope

* `acpext/go.mod` (MADR S2), ~~any gobble code change (S4)~~ *(2026-11-27, deviation 1: `llm/provider/provider.go`'s message item, S10 to S12, is now in scope)*, release notes in the tree (S7), the tag (S8).

## Implementation Steps

1. **Re-ground.** Re-read F1 to F9's lines at HEAD; the tree is clean at `68cc159`.
2. **Bump.** `go get github.com/maccavelli/go-llmprovider-sdk@v1.34.0`, then `go mod tidy`; `go -C acpext mod tidy -diff` shows nothing.
3. **Tests.** `go test -count=1 ./...` through `run-heavy`. A failure goes by MADR S3.
4. **Docs.** The two pin lines; the index rows.
5. **Gates** (Verification).

## Verification

| Gate | Where |
| --- | --- |
| `make pre-add-check` | this Mac, through `run-heavy` |
| `go test -count=1 ./...` | this Mac, through `run-heavy` |
| `make check-test-isolation` | this Mac, through `run-heavy` |
| `make preflight` | this Mac, the Linux machine and the Windows laptop, through `run-on-host` |
| `make race` | the Linux machine (never WSL), through `run-on-host --race` |
| `make probe-conpty` | the Windows laptop, through `run-on-host` |
| `make check-records`, `make markdownlint` | this Mac |
| SDK `tools/denyscan.py --root <repo> --changed` | this Mac |
| the disclosure hook's `redact` (dry run) | this Mac |

Exit: no blocker, every MADR row tested or out of scope as stated, every gate exit 0.

## Rollout and Rollback

The owner commits, pushes, waits for CI green on `main`, then tags `v0.12.0`; the release job publishes it with GitHub's generated notes. Rollback
before the tag: revert the commit. After a published release: the next release, as `docs/guides/developing.md` "When a release goes wrong" says.

## Execution record

### Pass 1 (2026-11-27)

* Step 1: the tree was clean at `68cc159` (`v0.11.0`); F1 to F9 held as cited.
* Step 2: `go.mod` go-llmprovider-sdk `v1.33.0` → `v1.34.0`; `go.sum` two lines changed; `authcontract` stays `v0.1.0`; `go -C acpext mod tidy -diff`
  printed nothing (exit 0).
* Step 3: no gobble test failed at `v1.34.0`; MADR row S3 was not reached, so no test changed and no plant was needed.
* Step 4: `README.md:186`, `docs/architecture.md:202` now say `v1.34.0`; `docs/README.md` gains this pair's two rows. Searched README, `docs/`
  guides and architecture, and `internal/config/settings.yaml` for the SDK version, reasoning display, 16 MiB and cut-call wording: no other
  line is made false (the `tool_call_cut` sentences in `docs/architecture.md` still hold; a whole `{}` call is not a cut one).

| Gate | Host | Exit |
| --- | --- | --- |
| `go test -count=1 ./...` (`run-heavy`) | this Mac | 0 (38 packages ok) |
| `make pre-add-check` (`run-heavy`) | this Mac | 0 (810 files: gofmt, golangci-lint, govulncheck) |
| `make check-test-isolation` (`run-heavy`) | this Mac | 0 |
| `make preflight` (`run-on-host --need darwin`) | this Mac | 0 |
| `make preflight` (`run-on-host --need linux --race`) | the Linux machine, natively | 0 |
| `make preflight` (`run-on-host --need windows`) | the Windows laptop, no fallback | 0 |
| `make race` (`run-on-host --need linux --race`) | the Linux machine, not WSL | 0 (both modules) |
| `make probe-conpty` (`run-on-host --need windows`) | the Windows laptop | 0 (25 cases pass, 0 fail) |
| `make check-records` | this Mac | 0 |
| `make markdownlint` (inside each preflight) | three hosts | 0 |
| SDK `tools/denyscan.py --root <repo> --changed` | this Mac | 0 (0 hits in 7 files) |
| disclosure hook `redact` (dry run) | this Mac | 0 (would edit 0 files) |

Not done, by scope: no commit, stage or tag (the owner's); CI and the `v0.12.0` tag follow the owner's commit.

### Deviation 1 (2026-11-27): the review of pass 1

* **Found:** the code review of pass 1 returned FIX REQUIRED. The pin was right; the MADR's C1 ("display only"), C6 (the recovered text
  "now arrives", when gobble ignores a message item) and C7 (no word of the turn's cut retries) were wrong, C13 (the SDK's Debug line) was
  missing, C4 and C5 were unchecked, and S4 named a test file that does not exist.
* **Decision:** the owner, relayed by the coordinator: C7 **"Keep up to 3 retries"**; C6 **"Yes, show recovered text (Recommended)"**.
  Recorded as 0073-MADR Amendment 1, rows S9 to S15.
* **Scope added:** `llm/provider/provider.go` (the message item, S10 to S12); `llm/provider/sdk134_test.go` (new: S9, S10, S11, S14);
  `docs/architecture.md:113` (C13; S10); `llm/doc.go` (the SDK mapping's item line, S10).
* **Plants** run on a scratch clone, never in the tree.

### Pass 2 (2026-11-27)

* `llm/provider/provider.go`: a `MessageItem` is yielded as `llm.TextDelta` when `recovered` holds (assistant, non-empty, no delta text
  since the last message item, its text not in the reply's delta text); the bytes since the last message item are counted in `streamed`.
* Red: `TestTerminalMessageShown_0073` failed at pass 1's tree, both cases: `only_in_terminal` "err the provider gave no usable reply 3
  times: llm: empty reply"; `second_only_in_terminal` `shown "One." (["One."]), want "One.Two." once` and `stored "One."`. S9 and S14 pin
  the SDK's change: each fails at `v1.33.0` (scratch copy, pin moved back): S9 `err <nil>; want llm.ErrUnavailable naming item_not_finished`;
  S14 `text "Let me read it.", warnings [], stops ["max_tokens"]`. S14's first shape (the call announced after the message's `.done`)
  passed at `v1.33.0` and was not the fixed case; the call now comes first, so the message's `.done` follows it.
* Plants, each on its own scratch copy, each caught by its row's test and by no other 0073 test:

| Plant | Caught by | Failing line |
| --- | --- | --- |
| S10: `recovered` returns false (the item ignored again) | `TestTerminalMessageShown_0073` | "err the provider gave no usable reply 3 times: llm: empty reply, stop \"\"; want the turn to end well" |
| S11: the `streamed == 0` term dropped | `TestTerminalMessageNotDuplicated_0073` | `shown ["Hel" "Hello"], err <nil>; want ["Hel"]` |
| S11: the delta-text term dropped | `TestTerminalMessageNotDuplicated_0073` | `shown ["One." "Two." "One."], err <nil>; want ["One." "Two."]` |
| S9: `accidental` without `llm.ErrUnavailable` (`agent/agent.go`) | `TestItemNotFinishedRetriedByTurn_0073` | `1 requests, 0 cut retries; want 4 requests after 3 cut retries` |

* Docs: `docs/architecture.md:113` (S10, S11; C13), `llm/doc.go:17-19`.

| Gate | Host | Exit |
| --- | --- | --- |
| `go test -count=1 ./...` (`run-heavy`) | this Mac | 0 (38 packages ok) |
| `make pre-add-check` (`run-heavy`) | this Mac | 0 (810 files) |
| `make check-test-isolation` (`run-heavy`) | this Mac | 0 |
| `make preflight` (`run-on-host`) | this Mac; the Linux machine, natively; the Windows laptop, no fallback | 0, 0, 0 |
| `make race` (`run-on-host --need linux --race`) | the Linux machine, not WSL | 0 |
| `make probe-conpty` (`run-on-host --need windows`) | the Windows laptop | 0 (25 pass, 0 fail) |
| `make check-records`; markdownlint (in each preflight) | this Mac; three hosts | 0 |
| denyscan `--changed` (0 hits in 10 files); disclosure `redact` dry run (0 files) | this Mac | 0, 0 |

### Deviation 2 (2026-11-27): "Match by item, not text", stopped before code

* **Found:** the coordinator's delta check of pass 2 passed and its gate was green. It then found that S10's text guard skips a recovered
  message whose text appears inside earlier streamed text ("Done. One." streamed, "One." only in the terminal response).
* **Decision:** the owner, quoted exactly: **"Match by item, not text"**. This authorises pass 3, which re-points S11's two plants and adds
  a plant for the item key.
* **Stopped before any code:** the SDK's `Event` and `MessageItem` carry no item id or output index (0073-MADR F16), so no item key exists
  to match by. Recorded as 0073-MADR Amendment 2, row S16 open; the MADR is `proposed`. Three resolutions go to the owner. The tree holds
  pass 2's code and tests, unchanged. The F11 and S11 wording about the `Generate` fallback is corrected in the MADR.

### Hold (2026-11-27): "Hold v0.12.0 for SDK v1.35.0"

The owner, quoted exactly: **"Hold v0.12.0 for SDK v1.35.0"** (0073-MADR Amendment 3, S17). 0073 waits on a go-llmprovider-sdk release,
`v1.35.0`, that carries item identity on text deltas and message items; gobble then bumps to `v1.35.0` instead of `v1.34.0`. Pass 3 runs
on that release: S16's probe is the red test, the item-key plant is added, and S11's two plants are re-pointed. The tree stays as pass 2
left it until then.

### Deviation 3 (2026-11-28): the hold is met; pass 3 on go-llmprovider-sdk v1.35.0

Recorded before any code.

* **Found:** go-llmprovider-sdk `v1.35.0` is released, tagged on `89b6242` (2026-11-28) with its CI green, as the coordinator relays. It
  carries `Event.ItemKey` (SDK 0097-MADR): within one stream, each text delta and the `EventItem` of the message item it builds share a
  non-empty key, on every built-in provider and on `Stream`'s fallback.
* **Authority:** the owner's rulings already given, quoted exactly: **"Hold v0.12.0 for SDK v1.35.0"** (0073-MADR S17) and **"Match by
  item, not text"** (0073-MADR Amendment 2). Together they authorise this pass; no new ruling is needed. The adoption target is now
  `v1.35.0` (0073-MADR Amendment 4); the files keep their names.
* ~~Step 2: `go get github.com/maccavelli/go-llmprovider-sdk@v1.34.0`~~ *(2026-11-28)*: `go get github.com/maccavelli/go-llmprovider-sdk@v1.35.0`,
  then `go mod tidy`; `go -C acpext mod tidy -diff` shows nothing.
* **Scope added:** `llm/provider/provider.go` (S10's text guard replaced by the item-key guard: S16, S11, S18);
  `llm/provider/sdk134_test.go` (S16's probe and S18's case in `TestTerminalMessageShown_0073`; S13's restated case in
  `TestTerminalMessageNotDuplicated_0073`; the file keeps its name); `llm/doc.go` and `docs/architecture.md:113` (the guard);
  `README.md:186` and `docs/architecture.md:202` (`v1.35.0`); `docs/README.md` (this pair's rows).
* **Red first:** at the base (pass 2's tree with the pin at `v1.35.0`), S16's probe and S13's restated case fail on their assertions.
* **Plants**, with the SDK's `tools/plant.py --root <gobble>` on a scratch clone, each caught by its own row's test alone: S10 (the item
  ignored again, unchanged); S11 re-pointed (the key check dropped; only the latest message item's keys remembered); S16 new (the item key
  ignored: every delta keys one shared key); S18 new (an empty delta counted); S9 unchanged.
* **Not in this pass:** gobble's own mapping of `off` to `EffortNone` and of `minimal` to `EffortMinimal` belongs to 0074-MADR and is next
  (0073-MADR C18).

### Pass 3 (2026-11-28)

* Step 1: HEAD is `31d4624` (report 0075, committed after `68cc159`); the tree held pass 2's 0073 work and the untracked 0074 and 0076
  records, which this pass leaves as they are. F1 to F9 hold; F17 to F22 were read for Amendment 4.
* Step 2: `go.mod` go-llmprovider-sdk `v1.34.0` → `v1.35.0` (`v1.33.0` → `v1.35.0` against `HEAD`); `go.sum` two lines changed;
  `authcontract` stays `v0.1.0`; `go get`, `go mod tidy` and `go -C acpext mod tidy -diff` exit 0, 0, 0, the last printing nothing.
* Impact: C1 to C13 re-checked against `[v1.35.0]`, none restated; C14 to C22 added (0073-MADR Amendment 4). No `v1.35.0` behaviour
  changes gobble in a way no record decides.
* Red, at the base (pass 2's guard, pinned at `v1.35.0`), `go test -count=1 -run '_0073$' ./llm/provider/`, exit 1:
  `inside_earlier_text`: `shown "Done. One." (["Done. One."]), want "Done. One.One." once` and `stored "Done. One.", want "Done. One.One."
  once`; `short_then_a_later_message`: `shown ["Hel" "Two." "Hello"], err <nil>; want ["Hel" "Two."]`. `empty_delta_then_terminal`
  passed at the base, as pass 2's guard also ignored an empty delta; its red is its plant.
* Code: `llm/provider/provider.go`: `keyed`, a set per attempt, takes the `ItemKey` of each non-empty text delta; a `MessageItem` is
  yielded as `llm.TextDelta` when `recovered(it, keyed[ev.ItemKey])`: assistant, non-empty, key not keyed. `streamed` and the text
  check are gone. Green: the four 0073 tests and their 11 cases pass.
* Plants, SDK `tools/plant.py --root <gobble>` on a scratch clone, `go test -count=1 -run '_0073$' ./llm/provider/`; all 6 caught:

| Plant | Caught by | Failing line |
| --- | --- | --- |
| S10: `recovered` returns false | `TestTerminalMessageShown_0073` (all four cases) | `only_in_terminal`: "err the provider gave no usable reply 3 times: llm: empty reply, stop \"\"; want the turn to end well" |
| S11: the key check dropped | `TestTerminalMessageNotDuplicated_0073` (`done`, `taken_after_deltas`, and the rest); also two of `TestTerminalMessageShown_0073`'s cases, which stream a first message | `shown ["Hello" "Hello"], err <nil>; want ["Hello"]` |
| S11: only the latest message item's keys remembered (`clear(keyed)` after each message item) | `TestTerminalMessageNotDuplicated_0073` alone | `taken_after_a_later_message`: `shown ["One." "Two." "One."], err <nil>; want ["One." "Two."]` |
| S16: the item key ignored, any delta counting for every item (`recovered(it, len(keyed) > 0)`) | `TestTerminalMessageShown_0073` alone | `inside_earlier_text`: `shown "Done. One." (["Done. One."]), want "Done. One.One." once` |
| S18: an empty delta counted | `TestTerminalMessageShown_0073` alone | `empty_delta_then_terminal`: "err the provider gave no usable reply 3 times: llm: empty reply, stop \"\"; want the turn to end well" |
| S9: `accidental` without `llm.ErrUnavailable` (`agent/agent.go`) | `TestItemNotFinishedRetriedByTurn_0073` alone | `1 requests, 0 cut retries; want 4 requests after 3 cut retries` |

* S11's key-check plant also fails two of S10's cases: with one term left, dropping it repeats every streamed message, and those two
  cases stream one before the recovered one.
* Docs: `README.md:186` and `docs/architecture.md:202` (`v1.35.0`); `docs/architecture.md:113` and `llm/doc.go:17-21` (the item guard);
  `docs/README.md:163-164` (this pair). `docs/architecture.md:113`'s C13 sentence, "from go-llmprovider-sdk `v1.34.0`", stays true.

| Gate | Host | Exit |
| --- | --- | --- |
| `go test -count=1 ./...` (`run-heavy`) | this Mac | 0 (38 packages ok) |
| `make pre-add-check` (`run-heavy`) | this Mac | 0 (810 files: gofmt, golangci-lint, govulncheck) |
| `make check-test-isolation` (`run-heavy`) | this Mac | 0 (0 files written above the temp roots) |
| `make preflight` (`run-on-host --need darwin`) | this Mac | 0 (markdownlint: 60 files, 0 issues) |
| `make preflight` (`run-on-host --need linux --race`) | the Linux machine, natively (WSL excluded as a race target) | 0 |
| `make race` (`run-on-host --need linux --race`) | the Linux machine, not WSL | 0 |
| `make preflight` (`run-on-host --need windows`) | the Windows laptop, no fallback | 0 |
| `make probe-conpty` (`run-on-host --need windows`) | the Windows laptop | 0 (25 pass, 0 fail) |
| `make check-records` | this Mac | 0 |
| SDK `tools/denyscan.py --root <repo> --changed` | this Mac | 0 (0 hits in 14 files) |
| disclosure hook `redact` (dry run) | this Mac | 0 (would edit 0 files) |

Not done, by scope: no stage, commit or tag (the coordinator stages; the owner commits, pushes and tags `v0.12.0` after CI is green).

### Shipped (2026-11-29)

* The work is commit `c62ba0b` (go-llmprovider-sdk `v1.35.0`, the item guard, its tests and docs), released in gobble `v0.12.0`, which the owner tagged at `c447458`: the tag's CI run 46307831578 is green, `main`'s CI run 46305586819 is green at `c447458`, and the release is published with 7 assets (five binaries, the SPDX SBOM and `SHA256SUMS`).
* Every acceptance item holds: no blocker; every MADR row tested or out of scope as stated (pass 3); every gate exit 0 (pass 3's
  table); CI green on `main`, then the tag ("Rollout and Rollback"). The status is `complete`.
