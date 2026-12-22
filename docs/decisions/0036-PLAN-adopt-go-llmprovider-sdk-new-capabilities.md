---
status: in-progress
date: 2026-12-22
associated-madr: "0036-MADR-adopt-go-llmprovider-sdk-new-capabilities.md"
---
<!-- markdownlint-disable MD013 MD024 MD033 MD036 MD060 -->

# Implement adopting what go-llmprovider-sdk v1.23.0 and v1.24.0 added

Associated MADR: [0036-MADR-adopt-go-llmprovider-sdk-new-capabilities.md](0036-MADR-adopt-go-llmprovider-sdk-new-capabilities.md)

## Goal

- `llm/provider` builds the SDK's registry once, and a run's providers include the Chat Completions servers
  models.json names.
- The SDK's warnings are logged, and learned reasoning refusals are kept across runs.
- A live listing is searched by its facts.
- Images reach the model from the ACP prompt, `read`, MCP and `@path`, as 0005-MADR and 0008-MADR D19 specify.
- [gobble-cli#4](https://github.com/maccavelli/gobble-cli/issues/4)'s items 6 and 7 are done. Its other items are
  carried as the MADR's reconciliation table says.

## Scope

- **In:**
  - `llm` (`event.go`, `llm.go`, `doc.go`);
  - `llm/provider` (`provider.go`, `ambient.go`, `list.go`, `model.go`, `signin.go`, a new file for the run's set);
  - `llm/catalog` (`modelsjson.go`);
  - `agent` (warnings, tool-result images);
  - `tool` (`Result`, `Env`), `tool/builtin` (`read.go`, `sniff.go`, a new image preparation file);
  - `mcpclient/tool.go`;
  - `acpserver` (`agent.go`, `mentions.go`, `history.go`);
  - `acpclient` (an image `@path`);
  - `internal/cli` (the set's construction, `agent.go`, `models.go`, `modelscmd.go`, `choice.go`, `login.go`, the
    refusals file, `images.autoResize`);
  - `internal/config` (the key);
  - their tests;
  - `go.mod` and `go.sum` (`golang.org/x/image`, in P7 only);
  - records and docs: this pair; dated notes in 0005-MADR, 0008-MADR, 0018-MADR and 0031-MADR; `docs/architecture.md`;
    `docs/guides/models-json.md`; `docs/guides/choosing-a-model.md`; `README.md`; `docs/README.md`.
- **Out:** everything in MADR D9, and so everything `0035-MADR-pin-current-sibling-releases-and-remove-gobble-copies.md`
  decides.

## Order

- **Before P1:** gobble requires go-llmprovider-sdk `v1.24.1` with 0035's D3 row and D4 changes (MADR D1). P0 checks
  it. *(2026-11-06: `v1.24.1` or later; met at `v1.26.1`, see P0's record of that date.)* *(2026-11-20: met again at
  `v1.31.0`, the latest published tag. See P0's record of that date. P1 has not started.)*
- **The phases:**
  - P1 first;
  - P2 before P3, and before P6, whose dropped-image warning it carries;
  - P4 after P1;
  - P5 after P1;
  - P6 before P7.
  - P4 and P5 do not depend on each other, nor on P2 or P3.
- **Questions:** this plan assumes the MADR's recommended answers. Each answer that differs amends this plan before
  the phase it changes:
  - Q1 "no" drops P3;
  - Q2 "ambient too" changes P4's step on the choice;
  - Q3 moves P7, or P6 and P7, to a later record;
  - Q4 "registry first" moves P1 ahead of P0.

  *(2026-10-29: the owner chose the recommended answer to each of Q1–Q4. The MADR records them, under "The owner's
  answers". So no step above changes: P3 stays, P4 keeps its servers to being named, P6 and P7 stay, and P0 comes
  first.)*
- **The index:** `docs/README.md` holds the other session's uncommitted 0035 row. The owner chose on 2026-10-29 that
  this pair's index rows wait until that row is committed, so this session stages none of that file's changes.
  *(2026-11-06: that row is committed, and this pair's rows are in `docs/README.md`.)*
- **Status:** this plan stays `proposed` until the owner approves execution. Q1–Q4 are answered (above).
  *(2026-10-29: approved by the owner's "committed, proceed"; `in-progress`, waiting at P0. See P0's record.)*

## Implementation Steps

Every test below is first seen failing on the code as it stands, or on a stub, and its failure is quoted in the
execution record. Every planted break runs on a scratch copy, never in the tree. No test reaches a real service: each
serves its own replies, as `llm/provider/wire_test.go` and `wire_sse_test.go` do, or uses the SDK's `llmtest.Fake`,
which `provider_test.go` already imports.

### P0 — the precondition (MADR D1)

*(Amended 2026-11-06, to the tree as it is: 0035's go-llmprovider-sdk phases have landed and the pin has moved past
`v1.24.1`, so step 1 reads the floor, not an exact tag, and steps 4 and 5 are added. The MADR's D1 note of that date
says why.)*

1. `go list -m github.com/maccavelli/go-llmprovider-sdk` prints ~~`v1.24.1`~~ `v1.24.1` or later: the tag
   `0035-MADR-pin-current-sibling-releases-and-remove-gobble-copies.md` D1 names last.
2. `go test -run TestWireOffline ./llm/provider/` passes.
3. `git grep -n sdkEmptyAnswer` and `git grep -n 'func offline'` find nothing in `llm/provider`, as 0035's D4 has it.
4. **The SDK's surface,** read at the pinned tag in the module cache or a clone: each name in the MADR's table "What
   the SDK added that gobble does not use" is still exported, `Response.Warnings` and its three kinds,
   `ReasoningRefusal` and `WithReasoningRefusals`, `chatcompat.New`, `WithID`, `Descriptor` and `Discover`,
   `Catalog.Search` and `Match.Why`, `ImageItem` and `Capabilities.Images`. And `git grep` over gobble's `*.go` finds
   none of them used, other than the package function `catalog.Search` the MADR names as today's search.
5. **The citations.** The MADR's and this plan's line numbers in gobble were measured at `ccd8aa8`. Each phase reads
   its own again at its start, and records the lines it found. A line that has moved is not a deviation; a fact that no
   longer holds is.
6. If any of steps 1 to 4 fails, stop: the MADR is amended (D1) before P1. Nothing is written in P0 but its record.

### P1 — one registry, and models.json's table from it (D2)

1. **Tests first:**
   - `llm/provider`, `TestRegistryBuiltOnce`: `testing.AllocsPerRun` of `Label("together")` and of
     `CredentialVar("openai")` is at most 2. Today it is about 85, from the registry each call builds.
   - `llm/provider`, `TestSetHoldsBuiltIns`: a nil set and the built-ins' set give the same ids, labels and methods.
   - `llm/catalog`, `TestModelsJSONTakesTheCallersIDs`: `ParseModelsJSON` given an id set that includes `newprov`
     keeps `"newprov": {"baseUrl": …}` with no `api`, and still checks Pi's wire names for the built-ins the table
     names. Today the hard-coded table skips `newprov`.
2. **The code:**
   - `llm/provider`:
     - `builtins = sync.OnceValue(providers.Default)`, read by every function in `ambient.go` and by `signin.go`;
     - the run's set type, with `IDs`, `Descriptor`, and `register` for P4. A nil set is `builtins()`.
     - `Options` and `SignInOptions` carry the set.
   - `llm/catalog`: `ParseModelsJSON` takes the SDK ids from its caller. `providerAPIs` keeps Pi's wire names only.
   - `internal/cli`: the set built once per run, beside `e.modelsJSON()`, and passed down.
   *(2026-11-20, the MADR's re-ground.)* `New` (`provider.go:238`) calls `providers.New`, which builds a registry of
   its own. It uses the once-built registry's `New` instead. The wizard's `Registry` (`signin.go:346`) is the run's
   set when the run has one, and the built-ins otherwise. `SignIn` is read as it stands, including the options
   0051-PLAN and 0052-PLAN added. The picker's search is `SearchModels: provider.Search` at `internal/cli/agent.go:97`,
   not `choice.go`.
3. **Planted breaks:**
   - `Label` back on `providers.Default()`: `TestRegistryBuiltOnce` fails;
   - the parser keyed by the old table: `TestModelsJSONTakesTheCallersIDs` fails.
4. **Records:** `docs/architecture.md`'s `llm/provider` and `llm/catalog` rows. Gates. Commit.

### P2 — the SDK's warnings (D3)

*(2026-11-04, from `0012-MADR-tool-schemas-descriptions-and-loading.md` D21, proposed: once gobble defers tools natively, `WarningDeferralEmulated` is expected on every request on most wires. If `0012-PLAN-native-tool-deferral.md` P4 has landed first, this phase logs that kind at Debug, once per session and model, and its other kinds as written. If this phase lands first, that plan's P4 adds it.)*

*(2026-11-20: 0012-PLAN's native deferral has landed, so the condition is settled. `deferral_emulated` is logged at
Debug, once per session and model. The SDK's `warning.go` at `v1.31.0` has six kinds. This phase names
`effort_degraded`, `reasoning_learned` and `image_dropped`, logs `deferral_emulated` at Debug, and logs
`forced_tool_choice_degraded` and `forced_tool_choice_learned` at Warn like any other kind. It does not persist the
forced-choice warning. `EventDone` is `provider.go:426`.)*

1. **Tests first:**
   - `llm/provider`, `TestWarningsYielded`: `Wrap` of an `llmtest.Fake` replying with `Warnings` of
     `effort_degraded` and an unknown kind yields two `llm.Warning` events, each with its kind, model and detail,
     before `Usage` and `Done`.
   - `agent`, `TestWarningLoggedOnce`: two turns that each warn `effort_degraded` for one model give one Warn record.
     A different model, or a different kind, gives another.
2. **The code:**
   - `llm.Warning` in the sealed set, and the kinds gobble names (`WarningEffortDegraded`, `WarningReasoningLearned`,
     `WarningImageDropped`) as `llm` constants;
   - the adapter's `EventDone` case yields them;
   - the agent logs them, deduplicated per session;
   - `llm/doc.go`'s mapping table gains the row;
   - each switch over `llm.Event` in gobble gains the case or ignores it.
3. **Planted breaks:**
   - the yield removed: `TestWarningsYielded` fails;
   - the deduplication removed: `TestWarningLoggedOnce` fails.
4. **Records:** `llm/doc.go`. Gates, with `apidiff` reporting `llm.Warning` as compatible. Commit.

### P3 — learned refusals across runs (D4; dropped if Q1 is no)

1. **Tests first:**
   - `internal/cli`, `TestRefusalsSaved`: a turn whose response warns `reasoning_learned` with `Refused`
     `{Model: m, Effort: high}` leaves that refusal in the state directory's file, once, however many turns repeat it.
   - `llm/provider`, `TestRefusalsPassedBack`: on a canned wire, `New` with a saved refusal for `openai`'s model `m`
     at `high` sends `m` a lower effort, never `high`, on its first request.
   - `TestRefusalsFileUnreadable`: a corrupt file is ignored with one warning, and the provider is built.
2. **The code:**
   - `Options.Refusals`, passed to `WithReasoningRefusals`;
   - the file in the state directory beside `recent-models.json`, written atomically, deduplicated, capped per
     provider;
   - P2's warning handler saves `reasoning_learned` refusals.
3. **Planted breaks:**
   - the option not passed: `TestRefusalsPassedBack` sees `high`;
   - no deduplication: `TestRefusalsSaved` sees two.
4. **Records:** `docs/architecture.md`, the state directory's files. Gates. Commit.

### P4 — Chat Completions servers from models.json (D5)

1. **Tests first:**
   - `llm/catalog`, `TestModelsJSONChatServer`:
     - `"local": {"baseUrl": "http://127.0.0.1:1/v1"}` is kept as a Chat Completions server, with `name` as its
       label;
     - `api: "openai-completions"` is kept;
     - `api: "anthropic-messages"` on an unknown key is skipped with the new reason;
     - a key with no `baseUrl` is skipped as today.
   - `llm/provider`, `TestChatServerStreams`: against an `httptest` server speaking Chat Completions over Server-Sent
     Events, a set holding `local` builds it with `New("local", …)`, and the text streams.
     - With no key the request has no `Authorization` header.
     - With models.json's `apiKey` resolved, it is `Bearer <key>`.
   - `TestChatServerLists`: `List("local", …)` returns the server's `/v1/models` ids, with models.json's models among
     the known ones.
   - `TestChatServerNotAmbient`:
     - `ChooseWith` with no `defaultProvider` never picks `local`;
     - with `defaultProvider: local` it does;
     - `--model local/m` resolves.
   - `internal/cli`: the picker lists `local` under its label, and `gobble models --provider local` lists its models.
2. **The code:**
   - `llm/catalog`: the kept servers, and `name` used;
   - `llm/provider`: the set registers each with `chatcompat.Descriptor` and a factory of `chatcompat.New(WithID,
     WithBaseURL)`;
   - `New`, `List` and `ModelInfo` resolve the id through the set;
   - `ChooseWith` and `KeyProviders` keep to key-taking built-ins, and an id that is named resolves through the set;
   - `internal/cli`: each server's credential, as for any id: `auth.json`, then models.json's `apiKey`.
   *(2026-11-20.)* A Chat Completions id is listed with `catalog.List`, `chatcompat.WithID` and its base URL, or with
   `ListCatalog` once the provider is built. `catalog.WithProfile` and `catalog.WithLimit` are not sent: the SDK
   refuses both for an id that is not built in (`catalog/lister.go`, `v1.25.0`). `listWith`'s `WithProfile` stays on
   the built-ins.
3. **Planted breaks:**
   - the server not registered: `TestChatServerStreams` fails with an unknown provider;
   - ambient picking allowed: `TestChatServerNotAmbient` fails;
   - the bearer header dropped: `TestChatServerStreams` fails.
4. **Records:** `docs/guides/models-json.md`, where its `openrouter` example becomes a working server and the skip
   text is reworded; a dated note in 0005-MADR's unnamed-endpoints row. Gates. Commit.

### P5 — the facts search (D6)

1. **Tests first:**
   - `llm/provider`, `TestListingSearchByFacts`: a listing from a canned wire and a test models.dev document
     (`ModelMetadataURL`). `vision` finds the models whose input holds image, and `200k` those whose window is at
     least 200,000. `provider.Search` over the same ids finds neither.
   - `internal/cli`: `gobble models --search vision` and the picker's search return the listing's matches first, then
     the id matches among the models the listing does not hold.
2. **The code:**
   - `Listing` keeps its `catalog.Catalog`, unexported;
   - `provider.SearchListing(l Listing, query string) []string`, a name for the phase to confirm;
   - `internal/cli`'s listing cache hands its `Listing` to both searches;
   - `provider.Search` stays.
   *(2026-11-20.)* The two callers are `SearchModels: provider.Search` (`internal/cli/agent.go:97`) and
   `searchModels` (`internal/cli/modelscmd.go:209`). `choice.go` no longer holds the search.
3. **Planted break:** the listing search replaced by the id search: `TestListingSearchByFacts` fails.
4. **Records:** `docs/guides/choosing-a-model.md`, the search's words. Gates. Commit.

### P6 — images in the adapter and the ACP prompt (D7; D8's ACP part)

1. **Tests first:**
   - `llm/provider`, `TestImagesToRequest`, through an `llmtest.Fake` with `Images: Supported`:
     - a user message's `ContentImage` is an `ImageItem` in place;
     - a tool message's image is an `ImageItem` right after its `FunctionCallOutputItem`;
     - the fake's recorded request shows both.
   - `TestImageWires`: on canned wires for `claude`, `openai`, `gemini` and a Chat Completions server, each request
     holds the image where the MADR's probe table says.
   - `TestCapabilitiesImageInput`: `ImageInput` follows `Capabilities.Images`.
   - `TestTextOnlyModelImage`: a model whose facts say text only ends the turn with an error matching
     `llm.ErrUnsupported`, and sends nothing.
   - `acpserver`:
     - `TestCapabilitiesAreHonest`: `image` is true for a default model that takes images, and false for a text-only
       one. Today's assertion that it is false is turned round.
     - `TestPromptImage`: an ACP image block reaches the provider.
     - `TestHistoryImageRoundTrip`: `session.BlockImage` round-trips through `history.go`.
     - `session.golden` unchanged.
2. **The code:**
   - `toRequest`'s image cases, and `Capabilities`. *(2026-11-20.)* A tool message's `ImageItem` is inserted immediately
     after its `FunctionCallOutputItem`. The `ToolLoadItem`s 0012-MADR appends stay after the image. The tool-result
     case is `provider.go:587`.
   - `llm.go`'s comment;
   - `userMessage`, and `promptFiles` keeping image blocks;
   - `history.go` both ways;
   - `initialize`'s `promptCapabilities.image` from the configured default model.
3. **Planted breaks:**
   - the image dropped from `toRequest`: `TestImagesToRequest` fails;
   - the image put before the tool output: `TestImageWires` fails on Messages;
   - `image` advertised for a text-only default: `TestCapabilitiesAreHonest` fails.
4. **Records:** a dated note in 0008-MADR D19, that `promptCapabilities.image` follows the default model from here.
   Gates. Commit.

### P7 — images from `read`, MCP and `@path` (D8)

1. **Tests first:**
   - `tool/builtin`, `TestReadImage`:
     - a 3000×1000 PNG on a session whose model takes images returns one image, at most 2000 wide;
     - a JPEG with EXIF orientation 6 returns it turned;
     - a BMP returns a PNG;
     - a GIF returns its first frame as PNG or JPEG;
     - the base64 is at most 4.5 MB;
     - on a text-only model, the note.
   - `TestReadImageBroken`: a truncated PNG is an error naming the file, never a panic.
   - `mcpclient`, `TestMCPImageResult`: an `*mcp.ImageContent` result becomes image content, prepared the same way.
   - `agent`, `TestToolResultImage`: a tool result's images reach the request after its output.
   - `acpclient` / `internal/cli`: an image `@path` is sent as an ACP image block when the agent advertises images,
     and `ErrImagesUnsupported` otherwise. The agent's `@path` expansion does the same.
   - `internal/config`: `images.autoResize` is in the schema and template, default true. Off sends a small image
     unchanged, and one over 4.5 MB as the note.
2. **The code:**
   - `tool.Result.Images` and `tool.Env.Images`, both additions;
   - the image preparation, with `golang.org/x/image` added in this commit;
   - `read`, `mcpclient`, the agent's tool messages;
   - the CLI's `@path`;
   - the configuration key.
3. **Planted breaks:**
   - no resize: `TestReadImage` fails on the width;
   - EXIF ignored: it fails on the orientation;
   - a BMP sent as BMP: it fails;
   - the MCP image left as a note: `TestMCPImageResult` fails.
4. **Records:**
   - dated notes: 0005-MADR's `read` row and its `@` mentions, done here; 0018-MADR F11, `images.autoResize`
     unparked;
   - `docs/architecture.md`, `README.md`;
   - this plan `complete` once the owner's live checks are recorded or declined;
   - #4 closed when the owner asks in that turn.

   Gates. Commit.

## Verification

- Every new test seen failing first, its failure quoted. Planted breaks on a scratch copy, one at a time, each failing
  its test, and the restored copy passing.
- **Each phase:**
  - `make pre-add-check` on its Go files;
  - on macOS, the Linux machine and the Windows laptop: the tests, the race detector, `make preflight` (on the copies,
    to `verify-build-metadata`), `make check-records markdownlint`, and `make perf` within its budget;
  - `make probe-conhost` on the laptop.
- `apidiff` (in `make preflight`) reports only compatible changes to `llm` and `tool`.
- `internal/archtest` still refuses a go-llmprovider-sdk import outside `llm/provider`.
- `go mod tidy` is clean at every commit, and `golang.org/x/image` appears only from P7.
- The identifier scan of each phase's staged files finds no host name, account name or real-machine path.
- No test reaches a real service, a browser or a real sign-in.
- **Live, by the owner, billed and optional:**
  - one image turn on Claude and one on an OpenAI vision model, each with an image after a tool result;
  - one Chat Completions server's listing and turn.

  Each is recorded without any credential.

## Rollout and Rollback

One commit per phase. Reverting a phase reverts what it did:

| Revert | Restores |
| :--- | :--- |
| P7 | the image note, and `golang.org/x/image` leaves `go.mod` |
| P6 | text-only requests, and `image: false` |
| P5 | the search by id |
| P4 | the skip of unknown models.json keys |
| P3 | relearning in each process; the refusals file is left unread |
| P2 | silent warnings |
| P1 | the per-call registry |

P4 and P5 need P1; P3 needs P2; P7 needs P6. A later phase is reverted before the one it needs. No phase changes a
stored file's shape gobble already reads: `auth.json` and the session format are unchanged, and the refusals file is
new.

## Execution record

Approved by the owner's "committed, proceed", 2026-10-29. Q1–Q4 were answered the same day.

### P0 record (2026-10-29): waiting for 0035's go-llmprovider-sdk phases

P0's checks, run in the tree at `ccd8aa8`:

1. `go list -m github.com/maccavelli/go-llmprovider-sdk`: `github.com/maccavelli/go-llmprovider-sdk v1.22.2`, not
   `v1.24.1`. **Fails.**
2. `go test -count=1 -run TestWireOffline ./llm/provider/`: `ok`. It passes because the pin has not moved; at `v1.24.1`
   it fails without 0035's D3 row (0036-MADR, "How this was measured").
3. `git grep` finds `sdkEmptyAnswer` (`llm/provider/provider.go:523`) and `func offline` (`:548`): 0035's D4 is not
   in. **Fails.**

As step 4 says, P0 stops there, and nothing of P1 is written.

What P0 waits for: `0035-MADR-pin-current-sibling-releases-and-remove-gobble-copies.md` is now `accepted`. Its PLAN,
`0035-PLAN-pin-current-sibling-releases-and-remove-gobble-copies.md`, is `proposed`, written by another session, and,
like the MADR, not committed on this date. That PLAN moves go-llmprovider-sdk in its P4 (the pin and the offline row)
and P5 (the copies go). Both come after its P0–P3: the records, the docs, `check-libs`, and go-selfupdate-lib. Each of
its phases starts on the owner's word.

**The owner's choice, 2026-10-29** ("Record the wait"), of three put:

- the others were to amend this record to carry the pin and the copies itself, which would duplicate 0035-PLAN's P4
  and P5 in the same files;
- or to run P1 first on `v1.22.2`, reversing Q4's answer.

P0 runs again once 0035-PLAN's P5 has landed. MADR D1 is unchanged: the wait is the one it decided.

Found at the same check: the owner's "committed" had not landed. `HEAD` was still `ccd8aa8`, the reflog's last entry
was 08:29 that day, and this pair and the 0031 notes were still staged.

### P0 record, run again (2026-11-06): the precondition is met

On the owner's "update and fix 0036 P0 to current reality". Run in the tree at `d1d6a73`, equal to `origin/main`,
with the steps as amended that day.

1. `go list -m github.com/maccavelli/go-llmprovider-sdk`: `v1.26.1`, the tag 0035-MADR D1 names last as accepted. It
   is `v1.24.1` or later. **Met.** If 0035-PLAN's P32 lands first, it is `v1.27.0`, which a scratch clone showed
   changes none of this record's names (step 4) and none of gobble's tests.
2. `go test -count=1 -run TestWireOffline ./llm/provider/`: `ok … llm/provider 0.805s`. The test is in
   `llm/provider/offline_test.go:25`, and passes at a pin past `v1.24.1` because 0035's D3 row is in. **Met.**
3. `git grep -n sdkEmptyAnswer -- llm/provider` and `git grep -n 'func offline' -- llm/provider`: both exit 1, nothing
   found. 0035-PLAN's P4 (`bd79d2a`) and P5 (`43649b8`) landed on 2026-10-30. **Met.**
4. **The SDK's surface,** by `git grep` in a clone of go-llmprovider-sdk at `v1.26.1` and at `v1.27.0`, each with the
   same locations: `WarningEffortDegraded`, `WarningReasoningLearned`, `WarningImageDropped`
   (`llmprovider/warning.go:28`, `:34`, `:38`) and `Response.Warnings` (`llmprovider/item.go:140`);
   `ReasoningRefusal` (`refusal.go:32`) and `WithReasoningRefusals` (`:47`); `chatcompat.New`
   (`providers/chatcompat/chatcompat.go:174`, `:170` at `v1.24.1`), `WithID` (`:140`, was `:136`), `Descriptor`
   (`descriptor.go:9`) and `Discover` (`discover.go:65`, was `:63`); `Catalog.Search` (`catalog/search.go:205`) and
   `Match.Why` (`catalog/model_matcher.go:44`); `ImageItem` (`item.go:79`) and `Capabilities.Images`
   (`capabilities.go:48`). `git grep` over gobble's `*.go` for `Warnings`, `ReasoningRefusal`, `ImageItem`,
   `chatcompat` and `.Why` finds none; `.Search(` finds `catalog.Search` (`llm/provider/list.go:54`) and gobble's own
   tool search alone. **Met.**
5. **The citations,** spot-read, each fact unchanged and some lines moved since `ccd8aa8`: the adapter's `EventDone`
   is at `llm/provider/provider.go:348` (was `:337`); `ambient.go` still calls `providers.Default().Descriptors()` at
   `:49`, `:61`, `:81`, `:93`, `:103`, `:152` and `:163`, and `signin.go` passes `providers.Default()` at `:177` (was
   `:174`); models.json's skip message is `llm/catalog/modelsjson.go:201` (was `:196`); `toRequest`'s last case is
   `ContentToolResult` at `provider.go:486` (was `:443`), with no `ContentImage` case; `llm.Capabilities.ImageInput`'s
   comment (`llm/llm.go:45`) now names 0035-MADR D18 and 0036-MADR D7; `read`'s note is `tool/builtin/read.go:48`
   (was `:31`); MCP's `[image … omitted]` is `mcpclient/tool.go:153` (was `:159`). P1 to P7 read theirs again (step 5).

So P0 is met, and P1 may start on the owner's word. Nothing of P1 is written here. 0035-PLAN's P32 and this plan's P1
share only `README.md` and `docs/architecture.md`, on different lines, so either may land first and the second
rebases.

### P0 record, run again (2026-11-20): the precondition still holds at v1.31.0

On the owner's request to evaluate this pair against the code and the SDK's current tag, and to bring the records up
to date. Run in the tree at `32bc0e7`, equal to `origin/main`, except one unrelated uncommitted edit in
`0063-MADR-one-shared-terminal-input-so-the-key-prompt-waits.md`, which these checks do not read. The SDK was read at
tag `v1.31.0`, commit `0fbb761` (2026-11-14). Nothing of P1 is written.

1. `go list -m github.com/maccavelli/go-llmprovider-sdk`: `github.com/maccavelli/go-llmprovider-sdk v1.31.0`. It is
   `v1.24.1` or later. **Met.** `v1.31.0` is the latest published tag. The SDK's `main` is ahead of the tag; the diff
   of this record's files from the tag to that `main` is empty.
2. `go test -count=1 -run TestWireOffline ./llm/provider/`: `ok github.com/maccavelli/gobble-cli/llm/provider 0.668s`.
   The test is `llm/provider/offline_test.go:25`. **Met.**
3. `git grep -n sdkEmptyAnswer -- llm/provider` and `git grep -n 'func offline' -- llm/provider`: both exit 1, nothing
   found. **Met.**
4. **The SDK's surface,** by `git grep` at `v1.31.0`. The names P0 listed on 2026-11-06 are still exported at the same
   lines: `WarningEffortDegraded`, `WarningReasoningLearned`, `WarningImageDropped` (`llmprovider/warning.go:28`,
   `:34`, `:38`); `ReasoningRefusal` (`refusal.go:32`) and `WithReasoningRefusals` (`:47`); `chatcompat.New`
   (`providers/chatcompat/chatcompat.go:174`), `WithID` (`:140`), `Descriptor` (`descriptor.go:9`) and `Discover`
   (`discover.go:65`); `Catalog.Search` (`catalog/search.go:205`) and `Match.Why` (`catalog/model_matcher.go:44`);
   `ImageItem` (`item.go:79`) and `Capabilities.Images` (`capabilities.go:48`). The same file also declares
   `WarningForcedChoiceDegraded` (`warning.go:12`), `WarningForcedChoiceLearned` (`:17`) and `WarningDeferralEmulated`
   (`:23`). `git grep` over gobble's `*.go` for `ReasoningRefusal`, `ImageItem`, `chatcompat`,
   `WithReasoningRefusals` and `WarningImageDropped` finds none. **Met.** The MADR's re-ground of this date records
   what those extra kinds change in P2, and what `catalog.Lister` changes in P4. Neither fails this step.
5. **The citations.** The facts of 2026-11-06 hold. Lines that moved are in the MADR's re-ground: `EventDone` is
   `provider.go:426`, the wizard registry is `signin.go:346`, `ContentToolResult` is `provider.go:587`, and the MCP
   image note is `mcpclient/tool.go:166`. `New` also rebuilds a registry, through `providers.New` at
   `provider.go:238`. A moved line is not a deviation.

So P0 is met at `v1.31.0`, and P1 may start on the owner's word. Nothing of P1 is written here.

### P1 record (2026-11-20): one registry, and models.json's ids from the caller

On the owner's `proceed`. The lines at the start of the phase, before the edit, were the re-ground's: `ambient.go`
called `providers.Default().Descriptors()` at `:49`, `:61`, `:81`, `:93`, `:103`, `:152` and `:163`; `New` called
`providers.New` at `provider.go:238`; the wizard took `Registry: providers.Default()` at `signin.go:346`;
`ParseModelsJSON` was `func ParseModelsJSON(data []byte, sdk string)` at `llm/catalog/modelsjson.go:144`.

1. **Tests first, seen failing.**
   - `TestRegistryBuiltOnce`: `Label` and `CredentialVar` each allocated 85 times a call. The test wants at most 2.
   - `TestSetHoldsBuiltIns`: the package did not compile. `undefined: Set` and `undefined: NewSet`.
   - `TestModelsJSONTakesTheCallersIDs`: the package did not compile. `too many arguments in call to
     ParseModelsJSON`, have `([]byte, string, []string)`, want `([]byte, string)`.
2. **The code, then the same tests passing.**
   - `llm/provider/set.go`: `builtins = sync.OnceValue(providers.Default)` at `:12`. `Descriptors` copies every
     descriptor, so a lookup that called it each time would still allocate. The descriptors are copied once
     (`builtinDescs`, `:16`), which is what keeps `Label` and `CredentialVar` inside the bound. `ambient.go` reads
     that copy at `:48`, `:60`, `:80`, `:92`, `:102`, `:151` and `:162`.
   - `Set` has `IDs`, `Descriptor` and unexported `register`. A nil `*Set` is the built-ins. `NewSet` builds a
     registry of its own for the run, so a later `register` cannot change the process's built-ins.
     `TestRegisterStaysOnTheRun` pins that. The phase's three tests do not call `register`, and an uncalled
     unexported function would fail staticcheck.
   - `Options.Set` is `provider.go:94`. `SignInOptions` embeds `Options`, so it carries the set. `New` calls
     `o.Set.registry().New` at `provider.go:240`. The wizard's registry is `o.Set.registry()` at `signin.go:346`.
   - `ParseModelsJSON(data []byte, sdk string, ids []string)` is `llm/catalog/modelsjson.go:149`. `providerAPIs`
     keeps Pi's wire names. An id in `ids` that the table does not name is kept only with no `api`.
   - `internal/cli` builds the set once per run in `providerSet` (`internal/cli/modelsjson.go:42`), beside
     `modelsJSON`. `providerOptions` sets `o.Set` at `:153`. `loadModelsJSON` passes `e.providerSet().IDs()`.
     `modelProvider` and the model-info hook set `Set` in `agent.go`. Completion has no run, so it passes the
     built-ins' ids, `(*provider.Set)(nil).IDs()`. Config validate passes the run's ids.
   - `List` and `ModelInfo` already take `Options`, which now has `Set`. Neither reads it: both call the SDK by
     provider id, and that call has no registry. `Methods` has no options parameter and still reads the built-ins,
     which is what a nil set is. A run whose set holds more than the built-ins is P4.
3. **Planted breaks,** on scratch copies, applied with `go test -overlay`, so the tree was not edited.
   - `Label` scanning `providers.Default().Descriptors()`: `TestRegistryBuiltOnce` failed, `Label allocates 85
     times a call, want at most 2`.
   - `unusable` skipping an id the wire table does not name, even when the caller passed it:
     `TestModelsJSONTakesTheCallersIDs` failed, `newprov base ""`, with a diagnostic that skips `newprov`.
4. **Checks.** `go test -count=1 ./llm/provider/` passed (`ok`, 80.021s). `go test -count=1 ./llm/catalog/` passed
   (`ok`, 0.226s). `go test -count=1 ./internal/cli/` passed (`ok`, 48.086s). `docs/architecture.md`'s
   `llm/provider` and `llm/catalog` rows describe the phase. `ParseModelsJSON` gained a parameter, which is an
   incompatible change for an external caller of the beta package `llm/catalog`. Every caller in this module was
   updated. The first `make preflight`, on a Linux dev host, failed at golangci-lint: perfsprint on
   `fmt.Errorf` in `llm/provider/set.go`. That call is `errors.New`. The next `make preflight`, on a Windows
   dev host, exited 0 (`preflight passed`): gofmt, `go mod tidy`, pre-add-check, `go vet`, staticcheck for
   linux, darwin and windows, golangci-lint (0 issues), govulncheck, archtest, `apidiff` (no-op below
   v1.0.0), verify-build-metadata, check-records and markdownlint (0 issues).

P2 to P7 have not started. The pre-existing uncommitted edit of
`0063-MADR-one-shared-terminal-input-so-the-key-prompt-waits.md` is not part of this phase.

### P2 record (2026-11-20): the SDK's warnings

1. **Tests first,** seen failing to compile.
   - `TestWarningsYielded`: `undefined: llm.Warning`.
   - `TestWarningLoggedOnce`: `undefined: llm.Warning`, and `unknown field Logger in struct literal of type agent.Config`.
2. **The code:**
   - `llm.Warning` is `llm/event.go:79`, with `WarningEffortDegraded`, `WarningReasoningLearned`,
     `WarningImageDropped` and `WarningDeferralEmulated`. The phase's note names the first three. The fourth is the
     kind this phase logs at Debug, so the agent compares a named constant (0012-MADR D21). `llm/doc.go` maps `done`
     onto one `Warning` for each of the response's warnings, then `Usage`, then `Done`.
   - `EventDone` (`llm/provider/provider.go:428`) calls `yieldWarnings` (`:504`), which yields those warnings before
     usage and done. The helper keeps `attempt` within the complexity limit. `Kind` is the SDK's string, so an
     unknown kind passes through. The log message is the constant `model warning`; kind, model and detail are
     attributes.
   - The agent logs them in `note` (`agent/warning.go:39`). `Config.Logger` is `agent.go:75` and `Config.Warned` is
     `:79`. A nil `Warned` is the Agent's own log, so two turns of one Agent share it. `acpserver` builds an Agent
     per prompt and passes the session's log (`acpserver/agent.go:329`, set at `:780`) with the run's logger.
   - `deferral_emulated` is Debug. Every other kind, including the two forced-choice kinds and an unknown kind, is
     Warn. Nothing is saved. `TestDeferralLoggedAtDebug` pins the Debug rule beside `TestWarningLoggedOnce`.
   - `compaction/compaction.go` and `acpserver/title.go` leave `llm.Warning` unmatched. An empty case fails revive's
     `empty-block` rule, and an unmatched type is ignored. The test switches do the same.
3. **Planted breaks,** on scratch copies, applied with `go test -overlay`, so the tree was not edited.
   - The yield removed: `TestWarningsYielded` failed, `warnings []` in a text, usage and done stream.
   - The deduplication removed: `TestWarningLoggedOnce` failed, `after two turns of one model: 2 Warn records, want 1`.
4. **Checks.** `go test -count=1 ./llm/` passed (`ok`, 0.451s). `go test -count=1 ./llm/provider/` passed (`ok`,
   80.004s). `go test -count=1 ./agent/` passed (`ok`, 0.516s). `go test -count=1 ./compaction/` passed (`ok`,
   0.663s). `go test -count=1 -run '^$' ./acpserver/` compiled and ran no tests (`ok`, 0.718s). `docs/architecture.md`'s
   `agent`, `llm` and `llm/provider` rows describe the phase. `make apidiff` is a no-op below v1.0.0, so it does not
   report `llm.Warning`. The change adds a type to the stable package `llm`. The first `make preflight`, on a
   Windows dev host, failed at golangci-lint: gocognit on `(*adapter).attempt` (52, over 50) and sloglint on a
   log message that was not a constant. The yield moved to `yieldWarnings`, and the message is `model warning`.
   The next `make preflight`, on a Linux dev host, exited 0 (`preflight passed`): gofmt, `go mod tidy`,
   pre-add-check, `go vet`, staticcheck for linux, darwin and windows, golangci-lint (0 issues), govulncheck,
   archtest, `apidiff` (no-op below v1.0.0), verify-build-metadata, check-records and markdownlint (0 issues).

P3 to P7 have not started. The pre-existing uncommitted edit of
`0063-MADR-one-shared-terminal-input-so-the-key-prompt-waits.md` is not part of this phase.

### P3 record (2026-11-20): learned refusals across runs

1. **Tests first,** seen failing to compile.
   - `internal/cli` `TestRefusalsSaved`: `unknown field Refused` and `undefined: llm.ReasoningRefusal`.
   - `llm/provider` `TestRefusalsPassedBack`: `unknown field Refusals`.
   - `TestRefusalsFileUnreadable`: `undefined: refusalFileName`.
2. **The code:**
   - `llm.ReasoningRefusal` is `llm/event.go:79`. `llm.Warning.Refused` is `:92`. `llm` does not import the SDK.
   - `Options.Refusals` is `llm/provider/provider.go:98`. `New` passes a non-empty list to `WithReasoningRefusals`
     (`:234`). `yieldWarnings` (`:511`) copies the SDK's refusal onto the warning (`refusalOf`, `:524`).
   - The file is `<state>/reasoning-refusals.json` (`internal/cli/refusal.go:17`), beside `recent-models.json`,
     one list per provider. It is written atomically and owner-only, the way `recent-models.json` is. A refusal
     is kept once. Each provider's list keeps ten, the same bound `recent-models.json` keeps (`refusalsKept`,
     `:21`); the MADR says bounded and does not name the number. `providerOptions` passes that provider's list
     (`internal/cli/modelsjson.go:158`). A file that cannot be read warns once and is none, and the provider is
     still built.
   - P2's `note` (`agent/warning.go:40`) saves a `reasoning_learned` refusal on every sighting, before the
     log-once gate, so a repeated turn still reaches the file and the file's own deduplication is what keeps it
     once. `Config.SaveRefusal` is `agent/agent.go:82`. `acpserver` binds it to the session's provider
     (`savedRefusal`, `acpserver/agent.go:334`, set at `:794`). The CLI sets it (`internal/cli/agent.go:98`).
     A forced-choice warning is still logged at Warn and is not saved. `ProbeReasoning` is not called.
3. **Planted breaks,** on scratch copies, applied with `go test -overlay`, so the tree was not edited.
   - The option not passed: `TestRefusalsPassedBack` failed, `first request effort "high", want a lower effort, never high`.
   - No deduplication: `TestRefusalsSaved` failed, `saved 2 refusals of m at high, want 1`.
4. **Checks.** `go test -count=1 ./llm/` passed (`ok`, 0.363s). `go test -count=1 ./llm/provider/` passed (`ok`,
   79.916s). `go test -count=1 ./agent/` passed (`ok`, 0.550s). `go test -count=1 ./internal/cli/` passed (`ok`,
   47.745s). `go test -count=1 -run '^$' ./acpserver/` compiled and ran no tests (`ok`, 0.710s). `docs/architecture.md`'s
   `agent`, `llm`, `llm/provider` and `internal/cli` rows describe the phase, including `<state>/reasoning-refusals.json`.
   `make preflight`, on a Windows dev host, exited 0 (`preflight passed`): gofmt, `go mod tidy`, pre-add-check,
   `go vet`, staticcheck for linux, darwin and windows, golangci-lint (0 issues), govulncheck, archtest, `apidiff`
   (no-op below v1.0.0), verify-build-metadata, check-records and markdownlint (0 issues in 59 files).

P4 to P7 have not started. The pre-existing uncommitted edit of
`0063-MADR-one-shared-terminal-input-so-the-key-prompt-waits.md` is not part of this phase.

### P4 record (2026-11-20): Chat Completions servers from models.json

1. **Tests first,** seen failing before the code.
   - `llm/catalog` `TestModelsJSONChatServer`: `ChatServer` and `ChatServers` undefined.
   - `llm/provider`: `AddChatServers` undefined, and `ChooseWith` called with a set, a function and a string where it
     took a function and a string.
   - `internal/cli` `TestChatServerPickerAndModels`: `picker label "", want Local`.
   - `TestParseModelsJSON`'s `mystery` entry is now `{}`. With a `baseUrl` and no `api` it would be kept, so the
     unknown-key assertion would no longer describe a skip. `TestModelsJSONLoad`'s skipped provider now sets
     `api` to `anthropic-messages` and a `baseUrl`, so the warning still names `provider "mystery"`.
2. **The code:**
   - `ChatServer` is `llm/catalog/modelsjson.go:27`. `chatServer` (`:278`) keeps a key that is not a caller id and
     not a wire-table built-in when `baseUrl` is set and `api` is empty or `openai-completions`. `unknownProvider`
     (`:265`) skips any other unknown api with `gobble has no generic wire for api %q`, and a key with no base URL
     with the not-a-provider reason. `ChatServers` (`:200`) returns them sorted by id. The label is `name` when set
     (`:207`), else the key. `name` is no longer an unused field.
   - `AddChatServers` (`llm/provider/set.go:99`) registers each on the run's set with `chatcompat.Descriptor` and a
     factory of `chatcompat.New`, `WithID` and `WithBaseURL`. A server already on the set is left. The built-in set
     takes none. `listChat` (`llm/provider/list.go:120`) lists through `catalog.List` with `chatOptions`
     (`set.go:138`) and does not send `WithProfile`, `WithLimit` or `WithLastGood`. `ModelInfoWith`
     (`llm/provider/model.go:78`) appends the same options (`:81`).
   - `ChooseWith` (`llm/provider/ambient.go:39`) takes the run's set. A preferred id that is a server on that set is
     chosen with or without a credential (`:48`). An empty preference still scans only key-taking built-ins (`:53`).
     `KeyProviders` and `Providers` stay the built-ins. `Choose` passes a nil set.
   - The CLI registers the servers once per run (`bindChat`, `internal/cli/modelsjson.go:117`, `chatOnce` at
     `internal/cli/main.go:249`). `chooseWith` (`modelsjson.go:49`) reads models.json first, then calls `ChooseWith`.
     The picker adds one choice per server (`internal/cli/choice.go:77`). `knownProvider`
     (`internal/cli/modelscmd.go:32`) accepts one, and `printModels` lists it when `--provider` names it (`:81`).
     `offlineModels` includes each server's models.json models (`internal/cli/modelflags.go:49`). A credential is
     the same path as any id. `New` adds `WithAPIKey` only when a key is set (`llm/provider/provider.go:219`), so a
     request with no key has no `Authorization` header. `Discover` is not called.
3. **Planted breaks,** on scratch copies, applied with `go test -overlay`, so the tree was not edited.
   - The server not registered: `TestChatServerStreams` failed, `key "": provider local: llmprovider: no provider "local" in the registry: llmprovider: invalid provider id`.
   - Ambient picking allowed: `TestChatServerNotAmbient` failed, `no defaultProvider: {ID:local Model: EnvVar:}, <nil>; want it never to pick local`.
   - The bearer header dropped: `TestChatServerStreams` failed, `key: "POST /v1/chat/completions ", want Bearer sk-test`.
4. **Checks.** `go test -count=1 ./llm/catalog/` passed (`ok`, 0.279s). `go test -count=1 ./llm/provider/` passed
   (`ok`, 79.714s). `go test -count=1 ./internal/cli/` passed (`ok`, 47.441s). `docs/guides/models-json.md` treats
   the `openrouter` example as a Chat Completions server and rewords the skip. 0005-MADR's unnamed-endpoints row
   has the dated note. `docs/architecture.md`'s `llm/catalog`, `llm/provider` and `internal/cli` rows describe the
   phase. `make preflight`, on a Linux dev host, exited 0 (`preflight passed`): gofmt, `go mod tidy`, pre-add-check,
   `go vet`, staticcheck for linux, darwin and windows, golangci-lint (0 issues), govulncheck, check-acpext-deps,
   fix-check, archtest, `apidiff` (no-op below v1.0.0), verify-build-metadata, check-records, check-icon and
   markdownlint (0 issues in 59 files).

### Deviation 1 (2026-11-20): P4's stream test does not use httptest

* **Found** while writing `TestChatServerStreams`. The plan says an httptest server. The SDK fetches model metadata
  from a URL that is not that server, and `httptest.Server.Client` does not send other hosts there. A metadata
  fetch would dial out.
* **Decision.** The test uses an in-package `RoundTripper`, `chatWire`, which records the method, path and
  `Authorization` and answers `/chat/completions`, `/models` and every other path. `ModelMetadataURL` is a URL on
  `127.0.0.1` that the transport answers. No dial. The assertions are the plan's: the text is `hello`, no key sends
  no `Authorization` header, and a key sends `Bearer` plus that key.
* *(2026-11-20 correction, from the review recorded under "Verification gaps" below: `TestChatServerStreams` sets no
  `ModelMetadataURL` (`llm/provider/chatserver_test.go:75-76`). It makes no metadata fetch because `New` passes
  `WithoutModelMetadata` (`llm/provider/provider.go:215`). The `127.0.0.1` `ModelMetadataURL` is set by
  `TestChatServerLists` (`:120`). The `chatWire` transport and the stream test's assertions are as written above.)*

P5 to P7 have not started. The pre-existing uncommitted edit of
`0063-MADR-one-shared-terminal-input-so-the-key-prompt-waits.md` is not part of this phase.

### P5 record (2026-11-20): the facts search

1. **Tests first,** seen failing before the code.
   - `llm/provider` `TestListingSearchByFacts`: `undefined: SearchListing`.
   - `internal/cli` `TestModelsSearchListsFactsFirst`: `models list vision: exit 0, ids ["aaa-vision"]`, the id
     match only.
2. **The code.** The owner confirmed the three choices the phase asked: the name is `SearchListing`, as the plan
   wrote; a non-empty search is not sorted again, so the listing's matches come first and a list with no search
   words stays sorted; the CLI test calls `provider.List` through a canned `RoundTripper` and a local
   `ModelMetadataURL`. `Listing` keeps the SDK catalog unexported (`catalog`, `llm/provider/list.go:42`; `held`,
   `:43`). `List` stores both on a live built-in (`:139`) and `listChat` on a live Chat Completions server
   (`:163`). `SearchListing` is `:71`. `HasCatalog` (`:85`) is how a caller tells that listing from one a test
   marks live with no catalog, which stays `provider.Search`. `provider.Search` is unchanged. `Match.Why` is not
   shown. The picker's `SearchModels` (`internal/cli/agent.go:99`) reads the run's cached listing
   (`cachedListing`, `internal/cli/models.go:283`). `searchModels` (`internal/cli/modelscmd.go:214`) and that
   callback both use `listedSearch` (`:241`). `printModels` sorts only when the search is empty (`:137`). The
   numbered picker keeps its order.
3. **Planted break,** on a scratch copy, applied with `go test -overlay`, so the tree was not edited. The listing
   search replaced by the id search: `TestListingSearchByFacts` failed, `vision [], want the model whose input holds image`.
   The same test then passed on the tree.
4. **Checks.** Package tests on the session host: `go test -count=1 ./llm/provider/` passed (`ok`, 79.634s) and
   `go test -count=1 ./internal/cli/` passed (`ok`, 47.055s), both before the guide and the records.
   `docs/guides/choosing-a-model.md` says what a search word matches, and its `luna` and `sonnet` examples are
   the search's order. `make pre-add-check` reported 695 files clean. markdownlint reported 0 issues in 59
   files. `scripts/check_records.py --check-all` exited 0. `make preflight` exited 0 (`preflight passed`):
   gofmt, `go mod tidy`, pre-add-check, `go vet`, staticcheck for linux, darwin and windows, golangci-lint
   (0 issues), govulncheck, check-acpext-deps, fix-check, archtest, `apidiff` (no-op below v1.0.0),
   verify-build-metadata, check-records, check-icon and markdownlint (0 issues in 59 files). The fleet copy
   did not match the tree, so that run was the session host under the heavy queue.

P6 and P7 have not started. The pre-existing uncommitted edit of
`0063-MADR-one-shared-terminal-input-so-the-key-prompt-waits.md` is not part of this phase.

### P6 record (2026-11-20): images in the adapter and the ACP prompt

1. **Tests first,** seen failing before the code.
   - `llm/provider` `TestImagesToRequest`: `user items around the image: [{Role:user Text:look} {Role:user Text:please} {CallID:s1 Name:tool_search Arguments:{"query":"permissions"} Signature:} {CallID:s1 Output:Loaded request_permissions. IsError:false} {CallID:s1 Name:request_permissions}]`.
   - `TestImageWires` on claude, openai, gemini and the Chat Completions server: `body has no image bytes`.
   - `TestCapabilitiesImageInput`: `ImageInput false, want true` for supported and for best effort.
   - `TestTextOnlyModelImage`: `err <nil>, want llm.ErrUnsupported`.
   - `acpserver` `TestCapabilitiesAreHonest`: `image false audio false, want image true and audio false` for a default that takes images, and the same for unknown facts on a provider that takes images.
   - `TestPromptImage`: `session/prompt: capability promptCapabilities.image not advertised: prompt[1]`.
   - `TestHistoryImageRoundTrip`: `history [{Role:user Content:[{Type:text Text:look ...}]}], want the text and the image`.
2. **The code.** `toRequest` appends an `ImageItem` for a user image and, in a tool message, immediately after the `FunctionCallOutputItem`, then the loads. `Capabilities.ImageInput` is true when `Images` is not `Unsupported`. A text-only model is the SDK's refusal, through `Wrap` of a provider given a text-only layer: `llm.ErrUnsupported`, and the canned transport saw no request. No production option was added for that layer. An ACP image block becomes `ContentImage` bytes. `asEntry` leaves a message that holds an image unchanged, so the image stays where it was. A text-only user entry stays one quoted string. `promptCapabilities.image` follows the default model's facts, and when those facts are unknown it follows the provider. That build uses retry off, is not kept for a session, and an error does not fail `initialize`. `TestSessionProvidersHaveTheirIDs` and `TestRetrySettingsReachSession` record that build. `session.golden` is unchanged. Audio stays false.
3. **Planted breaks,** one at a time, on a scratch copy, applied with `go test -overlay`, so the tree was not edited.
   - The image dropped from `toRequest`: `TestImagesToRequest` failed with the same user-items line as before the code.
   - The image put before the tool output: `TestImageWires` failed on Messages, `"type":"tool_result" at 256, "type":"image" at 198`.
   - `image` advertised for a text-only default: `TestCapabilitiesAreHonest` failed, `image true audio false, want both false`.
   The same tests then passed on the tree.
4. **Checks.** Package tests on the session host, before the records: `go test -count=1 ./llm/provider/` passed (`ok`, 79.636s) and `go test -count=1 ./acpserver/` passed (`ok`, 35.683s). `make preflight` exited 0 (`preflight passed`) on a Windows dev host: gofmt, `go mod tidy`, pre-add-check (307 files clean, no vulnerabilities), `go vet`, staticcheck for linux, darwin and windows, golangci-lint (0 issues in both modules), govulncheck, check-acpext-deps, fix-check, archtest, `apidiff` (no-op below v1.0.0), verify-build-metadata, check-records, check-icon and markdownlint (0 issues in 59 files).

P7 has not started.

### P7 record (2026-11-20): images from `read`, MCP and `@path`

1. **Tests first,** seen failing before the code.
   - `tool/builtin` `TestReadImage`, `TestReadImageBroken` and `TestReadImageAutoResize`: `unknown field Images in struct literal of type tool.Env`; `r.Images undefined`; `undefined: tool.Image`.
   - `mcpclient` `TestMCPImageResult`: `undefined: preparedResult`; `unknown field Images`; `undefined: tool.ImageNotSent`.
   - `agent` `TestToolResultImage`: `r.Images undefined`; `undefined: tool.Image`.
   - `acpserver` `TestMentionImage` on a model that takes images: `image <nil>, want the file as png or jpeg`. The text-only subtest passed.
   - `internal/config` `TestImagesAutoResize`: `Defaults().Images undefined`.
2. **The code.** `tool.Result` carries images and `tool.Env` says whether the model takes them and whether resize is off. The notes are Pi's text-only sentence, the size sentence, and a convert sentence. `read` returns the text-only note without decoding when the model does not take images. Otherwise `PrepareImage` applies EXIF orientation and sends the smaller of PNG and JPEG within 2000×2000 and 4.5 MB of base64. `golang.org/x/image/draw` has no Lanczos, so the scale is CatmullRom. An animated GIF sends its first frame. BMP, GIF and WebP are sent as PNG or JPEG. `images.autoResize` off sends the bytes unchanged when the base64 is under 4.5 MB, and the size note when it is not. An MCP image result is prepared the same way, or replaced by the same note. A tool result that is not an error appends its images after its output. The agent's `@path` expansion does the same for a model that takes images. An ACP image block already in the prompt is not prepared again. The CLI still sends an image `@path` as an ACP image block. `images.autoResize` is a key, default true, read per session. The key is pinned by `TestImagesAutoResize`; the behaviour by `TestReadImageAutoResize`. `golang.org/x/image` v0.45.0 is required from this phase, and imported only by `tool/builtin`. v0.43.0 is GO-2026-6222, fixed in v0.45.0. The repeated PNG and JPEG type strings are `mimePNG` and `mimeJPEG`.
3. **Planted breaks,** one at a time, on a scratch copy, applied with `go test -overlay`, so the tree was not edited.
   - No resize: `TestReadImage` failed, `wide png width 3000, want 2000`.
   - EXIF orientation 6 left unchanged: `TestReadImage` failed, `oriented jpeg bounds (0,0)-(16,8), want 8x16`.
   - A BMP sent as BMP: `TestReadImage` failed, `MediaType:image/bmp`.
   - The MCP image left as the text-only note: `TestMCPImageResult` failed, `0 images`, with the note after `see`.
   The same tests then passed on the tree: `go test -count=1 ./tool/builtin/ -run 'TestReadImage$|TestReadImageBroken|TestReadImageAutoResize'` (`ok`, 0.511s), `go test -count=1 ./mcpclient/ -run TestMCPImageResult` (`ok`, 0.221s), `go test -count=1 ./agent/ -run TestToolResultImage` (`ok`, 0.187s), `go test -count=1 ./acpserver/ -run TestMentionImage` (`ok`, 0.379s) and `go test -count=1 ./internal/config/ -run TestImagesAutoResize` (`ok`, 0.235s).
4. **Records.** Dated notes on 0005-MADR's `read` row and its `@` mentions, and on 0018-MADR F11, the parked row and D19: `images.autoResize` is unparked. `docs/architecture.md` and `README.md` say what the code does. The owner's live checks are not recorded and not declined, so this plan stays in progress. Issue #4 is not closed.
5. **Checks.** The first `make pre-add-check` failed: goconst on the repeated PNG and JPEG type strings, and govulncheck GO-2026-6222 in `golang.org/x/image` v0.43.0, fixed in v0.45.0. After `mimePNG`, `mimeJPEG` and v0.45.0, the session host reported 696 files clean and no vulnerabilities. The image tests passed again (`ok`, 0.976s). `make preflight` exited 0 (`preflight passed`) on a Linux dev host: gofmt, `go mod tidy`, pre-add-check (700 files clean, no vulnerabilities), `go vet`, staticcheck for linux, darwin and windows, golangci-lint (0 issues in both modules), govulncheck, check-acpext-deps, fix-check, archtest, `apidiff` (no-op below v1.0.0), verify-build-metadata, check-records, check-icon and markdownlint (0 issues in 59 files). The identifier scan of the diff found no host name, account name or real-machine path.

The owner's live checks remain: one image turn on Claude and one on an OpenAI vision model, each with an image after a tool result, and one Chat Completions server's listing and turn. Each is recorded without any credential.

### Verification gaps (2026-11-20): P1 to P5's tests are weaker than these records say

A read-only review at `b6d0fc5` found tests that pass whatever the code they name does. Each point was confirmed again
at `09a6adf`; line numbers are those at `09a6adf`. No phase's status changes here, and nothing in the tree outside the
records changes until the owner approves the step below (approved 2026-11-20; see the entry at the end of this section).

* **G1 (P4, `TestChatServerLists`).** P4 step 1 says the listing returns the server's ids "with models.json's models
  among the known ones". The test's second check (`llm/provider/chatserver_test.go:127-129`) reads
  `mj.Models("local")`, the parser's output, not the listing nor any list built from it, so it cannot fail if the
  listing's caller drops models.json's models. The merge is in `internal/cli`, not in `llm/provider`: `printModels`
  joins `withModelsJSON(…)` and the live listing (`internal/cli/modelscmd.go:115-123`).
  `TestChatServerPickerAndModels` (`internal/cli/chatserver_test.go:24-26`) checks models.json's `mine` but not the
  listing's `listed-1` beside it.
* **G2 (P4, `TestChatServerNotAmbient`).** "`--model local/m` resolves" (`chatserver_test.go:144`) calls
  `ResolveModel` with a list the test builds by hand. Neither the run's set nor the CLI's path is exercised: the CLI
  resolves `--model` over `offlineModels` (`internal/cli/modelflags.go:28`), which adds each server's models.json
  models (`:49-53`). The review's further point, that `chatserver_test.go:100` is near-vacuous, does not hold: a
  `chatWire` entry ends in a space exactly when `Authorization` is empty, so `:100` fails on any non-empty
  `Authorization` value, and `:103` only on one holding `Bearer`.
* **G3 (P3, `TestRefusalsFileUnreadable`).** One provider build (`internal/cli/refusal_test.go:86`). "Warns once" is
  never tried across a second build in the run, which is what `loadRefusals`' guard (`internal/cli/refusal.go:45`)
  is for.
* **G4 (P2, the per-session warning log).** `acpserver` gives each prompt's Agent the session's log
  (`acpserver/agent.go:345`, `warningLog`; passed at `:800`). No test runs two prompts in one session;
  `TestWarningLoggedOnce` (`agent/warning_test.go:49`) covers one Agent only, and no `acpserver` test names the log.
* **G5 (Deviation 1's record).** Corrected beside it above.
* **G6 (P5, `listedSearch`).** Built in this plan's P5 (`365159e`), `internal/cli/modelscmd.go:241`. It returns the
  listing's own matches first, then id matches only among the models the listing does not hold. A model the listing
  holds is found by an id-only query only through `SearchListing`, which ranks ids as well as facts (the SDK's
  `Catalog.Search`, `llmprovider/catalog/search.go:192-205` at `v1.31.0`). No test runs an id-only query against a
  model the listing holds: `TestModelsSearchListsFactsFirst` (`internal/cli/modelscmd_test.go:202`) searches `vision`
  only.

#### Test-only step (proposed 2026-11-20; approved 2026-11-20, see the entry below)

Tests only; no production code changes. Each plant is one change to production code, made on a scratch copy (or with
`go test -overlay`) and never on the tree, that must turn the test red; the test must pass on the unplanted copy.
Exit criterion: no blocker, every gap tested, plants caught.

| Gap | The test must assert | Plant that must turn it red |
| --- | --- | --- |
| G1 | `gobble models list --provider local`, with models.json's `local` holding `mine` and a live listing of `listed-1`, prints both ids. `TestChatServerLists`' parser check (`:127-129`) is relabelled as a parser check, or moved to `llm/catalog`. | The live-listing merge loop in `printModels` (`internal/cli/modelscmd.go:117-123`) removed: `listed-1` is missing. A second plant, `withModelsJSON(…)` replaced by `provider.KnownModels(sel.ID)` at `:115`: `mine` is missing. |
| G2 | Through the CLI, with models.json's `local` holding model `m`, `--model local/m` resolves to provider `local` and model `m` (through `pickModel`, `internal/cli/modelflags.go:28`, or `gobble models info local/m`). | The `mj.ChatServers()` loop in `offlineModels` (`internal/cli/modelflags.go:49-53`) removed: `--model local/m` fails to resolve. |
| G3 | Two provider builds in one run, with a corrupt `reasoning-refusals.json`, print `Warning: reasoning-refusals.json` once. | The `refusalsLoaded` guard in `loadRefusals` (`internal/cli/refusal.go:45-47`) removed: two warnings. |
| G4 | An `acpserver` session whose provider warns `effort_degraded` for one model on two prompts gives one Warn record; a second session gives its own. | `warningLog` (`acpserver/agent.go:345-349`) returns a new `agent.WarningLog` on every call: two Warn records in one session. |
| G6 | `gobble models list gpt-6-astra` (or the picker's `SearchModels`) over a live listing that holds `gpt-6-astra` returns it, once. | `listedSearch`'s listing loop (`internal/cli/modelscmd.go`, the `provider.SearchListing` loop after `:241`) removed: the held model is not returned. This plant also turns `TestModelsSearchListsFactsFirst` red; the new test is the one that pins the id route. |

#### Approval of the test-only step (2026-11-20)

* The owner, relayed by the coordinator, approved the test-only step above (gaps G1 to G4 and G6) on 2026-11-20:
  "Approve; build with 0064 P2 (Recommended)".
* It is built alongside 0064-PLAN's phase P2, after the owner commits the records. Test files only: no production code
  changes, and each plant is made on a scratch copy, never on the tree.
* A new test that exposes a real defect in production code stops the step and goes to the owner; the step does not fix
  the defect, loosen the test or skip it.
* The step has not been started. The plan's status stays `in-progress`.

#### Execution record of the test-only step, build pass 1 (2026-11-20)

The step was built from `f7677e2`; the last bullet of the approval entry above ("has not been started") is superseded
by this entry. Test files only: no production file changed. Each plant was applied to a scratch export of `HEAD` with
the new test files copied over, one at a time, the production file restored before the next. Failure lines are the
test's own first line; each output is a saved file in the session's scratch directory.

| Gap | Test, and where it lives | Plant, and the first line of the failure |
| --- | --- | --- |
| G1 | `TestChatServerModelsListMerges`, `internal/cli/chatserver_test.go`: models.json's `local` holds `mine`, the live listing holds `listed-1`; `models list --provider local` runs through `Main` and the ids of the `local` rows, sorted, must be `[listed-1 mine]`. | The live-listing merge loop in `printModels` removed: `local's ids ["mine"], want models.json's mine and the listing's listed-1, each once`. `withModelsJSON(…)` replaced by `provider.KnownModels(sel.ID)`: `local's ids ["listed-1"], want …`. |
| G2 | `TestChatServerModelFlagResolves`, `internal/cli/chatserver_test.go`: with models.json's `local` holding `m`, `pickModel` on `--model local/m` gives provider `local`, model `m`, and `gobble models info local/m` through `Main` prints `provider  local` then `model     m`. | The `mj.ChatServers()` loop in `offlineModels` removed: `--model local/m: Model "local/m" not found. Use --list-models to see available models.` |
| G3 | `TestRefusalsFileUnreadableWarnsOncePerRun`, `internal/cli/refusal_test.go`: a corrupt `reasoning-refusals.json`, two `modelProvider(e)` builds in one run, exactly one `Warning: reasoning-refusals.json` on stderr. | The `refusalsLoaded` guard in `loadRefusals` removed: `2 warnings across two builds, want 1`. |
| G4 | `TestSessionWarningLogIsPerSession`, `acpserver/warninglog_test.go`: a scripted provider warns `effort_degraded` for one model on every turn; two prompts in session one give one `model warning` Warn record, a prompt in a second session makes two. | `warningLog` returning a new `agent.WarningLog` on every call: `after two prompts of one session: 2 Warn records, want 1`. |
| G6 | `TestModelsSearchFindsHeldModelByID`, `internal/cli/modelscmd_test.go`: over the fact-carrying listing that holds `gpt-6-astra`, `gobble models list gpt-6-astra` has exactly one `openai` row of it, and the picker's `SearchModels` returns it once. | The `provider.SearchListing` loop in `listedSearch` removed (`_ = want` kept so it compiles): `models list gpt-6-astra: exit 0, 0 rows of it, want 1`. |

* G1's old parser check (`TestChatServerLists`, `llm/provider/chatserver_test.go`) stays where it is and is relabelled:
  its comment and its failure text now say it is a parser check, and its comment names
  `TestChatServerModelsListMerges` as the test of the merge. The assertion is unchanged.
* All five new tests, and `TestChatServerLists`, pass on the unplanted tree. `internal/cli`, `acpserver` and
  `llm/provider` each pass in full; `gofmt -l`, `go vet` and `golangci-lint` are clean on the three packages.
* G6's plant was not run against `TestModelsSearchListsFactsFirst`; the entry above says it also turns that test red,
  and this pass did not check it. The independent review (2026-11-20) ran that plant against it and saw it go red: `modelscmd_test.go:216: models list vision: exit 0, ids ["aaa-vision"]`.
* No defect was found in production code, and the stop rule was not used. Nothing outside the test files and this
  record changed; `docs/README.md`'s 0036 row is left to the coordinator.

#### Independent review of the test-only step, build pass 1 (2026-11-20)

* Verdict: PASS on the first build pass. No blocker; every gap G1 to G4 and G6 has a test that pins its row; every plant was caught.
* The reviewer applied each plant on its own scratch copy of `f7677e2` plus the five test files, without the builder's script: G1 (both plants), G2, G3, G4 and G6 each turned the gap's test red with the failure text recorded above.
* The five new tests ran with `-count=20` in their packages: exit 0. Full single-package runs of `llm/provider`, `internal/cli` and `acpserver`: exit 0. `gofmt -l`, `go vet` and golangci-lint v2.15.0 on the three packages: clean.
* No production Go file changed. The tests use temp homes, fake keys and loopback or in-memory transports only.
* Not shown separately: that the second assertion of G2 (`models info`) and of G6 (the picker's `SearchModels`) fails on its own under the plant; the first assertion fails first. No `-race` run was made.
* ~~The plan stays `in-progress`: P6 and P7 are not started.~~ *(2026-12-22: struck, 0091-MADR S6; see "Correction (0091)"
  at the end of this file. The plan stays `in-progress` for the owner's live checks.)*
* Landed in `93ecb5e` (the owner's commit, 2026-11-20). CI run `44830571357` on that commit: `validate` green on ubuntu-24.04, macos-15 and windows-2025, and `test-isolation` green.

### Correction (0091), 2026-12-22: P6 and P7 are started and built

By `0091-MADR-reconcile-record-status-with-the-code.md` S6 and S18. The entry above ends "The plan stays `in-progress`: P6 and
P7 are not started." (`:779`), struck there in place. That sentence was true when the
test-only step's review was written and was never corrected. P6's record is at `:650` and P7's at `:670`, both before it, and
their tests exist at HEAD: `llm/provider/image_test.go:52`, `tool/builtin/read_test.go:160`, `mcpclient/image_test.go:15`,
`agent/agent_test.go:128`, `acpserver/prompt_test.go:142` and `internal/config/image_test.go:11` (read at `3ef5b4d`). The PLAN
stays `in-progress` for the reason `:685` and `:688` give: the owner's live checks, below.

### Live checks (0091), 2026-12-22

By `0091-MADR-reconcile-record-status-with-the-code.md` S18, S36, S37 and S48, from the owner's ruling "provide guidance for what
i need to run, or script it for me." (Q1, 2026-12-22). No check is waived. P7 step 4 reads "complete once the owner's live
checks are recorded or declined" (`:291`); they are recorded, not declined, so this PLAN stays `in-progress` and closes by S45.
All three are scripted, by `scripts/check_live_turns.py` (0091-PLAN P5; not yet built), the owner's run, one command, each
recorded without any credential (`:688`):

| Outstanding check (`:688`) | Script check | Pass (S37) |
| :--- | :--- | :--- |
| one image turn on Claude, the image after a tool result | `image-claude` | exit 0, a `read` tool call and its completed update, and the reply's words after that update name the drawn colour and none of the others |
| one image turn on an OpenAI vision model, the same | `image-openai` | as above |
| one Chat Completions server's listing and turn | `chat-server`, with `--chat-server <id>` | `providers --check --json` gives the server the state `live`, `models list --provider <id>` has a data row, and its first model answers "ok" |

If the owner runs no Chat Completions server, `chat-server` is `not run`, and by S48 (Q3, "Stay open, named (Recommended)") this
PLAN stays `in-progress` with the entry "Built; open: chat-server, not run: <reason>" and the same words in its row; the check
stays in the script for a later run.
