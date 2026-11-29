---
status: accepted
date: 2026-11-29
decision-makers: repository owner
consulted: "gobble at `04a46c8`; Pi at `356d346e4` (read-only)"
informed: none
---
<!-- markdownlint-disable MD013 MD024 MD033 MD036 MD060 -->

# Seed a commented models.json template on first run

Associated PLAN: [0079-PLAN-seed-a-commented-models-json-template-on-first-run.md](0079-PLAN-seed-a-commented-models-json-template-on-first-run.md)

*(2026-11-29, Amendment 1, record pass 2: the missing-cases review and the owner's rulings on O1, O2 and J10b: a failed seed is logged only;
an empty-providers file is no file in every reader; the file is owner-only. J8 is corrected, J15 widened, the template's first line changed,
and the log label decided. No row is open. See "Amendment 1" at the end. The text above it is unchanged but for dated annotations.)*

*(2026-11-29: accepted. The owner, quoted exactly: **"Approve both and build now (Recommended)"**, the option's text: "One builder, 0078 then
0079 in the gobble tree; tests and plants, review, my gate, staged for your commit; they ship in v0.12.0.")*

## Context and Problem Statement

`settings.yaml` is created from a commented template on the first run, so a new user sees every setting without reading a guide
([0018-MADR-configuration-surface.md](0018-MADR-configuration-surface.md) D9). `models.json` has no such file: a user has to find
`docs/guides/models-json.md` to learn it exists and what it holds.

### The owner's ruling

Quoted exactly: **"Seed a commented template on first run (Recommended)"**. The option's text: "Like settings.yaml: create models.json on first
run with commented examples and no active providers, so behaviour is unchanged until you edit it. Needs a check that gobble's reader accepts
the comments and treats the template exactly like no file."

### What gobble does, checked at `04a46c8`

* **F1. Settings seeding.** `ensureSettingsFile` (`internal/cli/settings.go:163-181`) resolves the directories (an error returns silently,
  `:167-170`), returns when the file exists (`:172-174`), calls `config.Init` (`internal/config/update.go:21-34`: the settings lock, a stat,
  `fsx.WriteFileMode(file, Template(), 0o644)`), and on failure returns silently if another gobble created the file (`:176-178`), else warns
  `create <file>: <error>` through `warnf` (`:179`). `warnf` (`:185-191`) logs only under `gobble acp`, whose stdio is the protocol, and warns
  on stderr otherwise (0018-MADR D7). It is called by the commands that load settings: `chat.go:26`, `acp.go:31`, `mcp.go:41`, `:198`, `:227`,
  `modelscmd.go:45`, `:77`, `:110`, `providerscmd.go:37`, `login.go:373`, `auth.go:88`, `:346`, `:501`, `:524`, `:732`, `piimport.go:101`.
  `TestFirstRunCreatesTemplate` (`internal/cli/config_test.go:340-352`) and `TestReadOnlyCommandsCreateNothing` (`:354-370`) pin both sides.
* **F2. The reader accepts `//` comments and trailing commas today.** `ParseModelsJSON` (`llm/catalog/modelsjson.go:158-197`) decodes
  `stripJSON(data)` strictly (`:160`). `stripJSON` (`:134-148`) removes a BOM, every `//` comment outside a string (`jsonComments`, `:123-124`)
  and every trailing comma (`trailingCommas`, `:125`), "as Pi removes them". A file with no `providers` object is an error (`:163-165`).
  **Block comments are not read**: a probe on a scratch clone at `04a46c8` parsed `/* c */ {"providers": {}}` to
  `models.json: jsontext: invalid character '/' at start of value`, and the draft template below to no error, no diagnostic, zero providers
  and no Chat Completions server. So the reader needs no change for a template that uses `//` comments only.
* **F3. No file is nil.** `loadModelsJSON` (`internal/cli/modelsjson.go:95-113`) returns `nil, nil` for a missing file (`:97-99`), and the
  process caches one read per path (`modelsJSONOnce`, `:68-83`). A parsed file is a non-nil `*catalog.ModelsJSON` even with no providers, and
  its diagnostics are logged (`:109-111`).
* **F4. nil and empty differ in one place.** Every accessor answers a nil receiver as "nothing" (`llm/catalog/modelsjson.go:202`, `:344`,
  `:353`, `:361`, `:387`, `:406`, `:442`), and so does `AddChatServers` (`llm/provider/set.go:100`). But `lookupLayers`
  (`llm/provider/model.go:156-165`) adds a `models.json` layer to every SDK lookup when `mj` is not nil, and `modelInfoFrom` (`:183-197`)
  takes a different branch (`:186-188`). An empty file's layer answers "not found" for every model (`:362-366`), so the results should match, but no test
  says so.
* **F5. Validation.** `gobble config validate` reads models.json as gobble reads it, stripped first, then strictly
  (`internal/cli/config.go:323-330`, `:360-395`); `TestConfigValidateJSONFiles` already finds `// c\n{"providers": {}}` clean
  (`internal/cli/config_test.go:403-408`).
* **F6. `gobble config path`** prints the four directories, `settings:` and `project:` only, and "creates nothing"
  (`internal/cli/configpath.go:30-33`, `:48-71`). The guide tells the reader to find models.json through its `config:` line
  (`docs/guides/models-json.md:10-11`), which stays true.
* **F7. Pi.** Pi reads `models.json` from its own agent directory (`<gitrepos>/pi` `packages/coding-agent/src/config.ts:659-661`), not
  gobble's config directory, so a gobble template never reaches Pi unless the user copies or links it. If they do: Pi strips with
  `stripJsonComments` (`packages/coding-agent/src/utils/json.ts:2-6`), the same two expressions as gobble's (`modelsjson.go:123-125`), so
  `//` comments and trailing commas only; `JSON.parse` follows (`core/model-config.ts:185`); the schema requires a `providers` record and
  allows an empty one (`:118-125`); a missing file and an empty `providers` both give an empty provider map (`:176`, `:201-205`). A scratch
  port of Pi's expressions (`<scratch>/g-perm-mj/pi_probe.py`) parsed the draft template to `{"providers": {}}`.
* **F8. File modes.** `settings.yaml` is written `0o644` (`update.go:33`). models.json may come to hold a literal `apiKey` or a token in a
  header (`docs/guides/models-json.md:147-157`, "Values"), as `auth.json` holds keys.
* **F9. The docs.** The guide says "With no file, gobble uses its curated models…" (`docs/guides/models-json.md:11-13`); the README's models
  paragraph (`README.md:168-175`) and the config-directory row (`:270`); `docs/architecture.md:27-28` says settings are created "from an
  embedded template on the first run".

## Decision Drivers

* The ruling: like settings.yaml; commented examples; no active provider; behaviour unchanged until edited; the reader checked.
* An existing file is never touched, whatever it is.
* A first run must not fail, or print on `gobble acp`'s stdout, because a file could not be created.
* The template must read the same in Pi, whose schema gobble follows.

## Considered Options

* **A. Seed an embedded template whenever models.json is missing, beside settings.yaml, from the same call.**
* **B. Seed only when settings.yaml is created** (a literal "first run").
* **C. Do not seed; extend `gobble config init` to write it on request.**

## Decision Outcome

Chosen option: "A. Seed an embedded template whenever models.json is missing, beside settings.yaml, from the same call", because the ruling says
"Like settings.yaml", and settings.yaml is created whenever it is missing by any command that loads settings (F1). B would never seed an
existing install, so the users who already have settings never see the template. C is not the ruling.

Two cases the ruling does not settle are open (O1, O2), so the record is `proposed`. *(2026-11-29: the owner ruled both; Amendment 1. The
template's first line below is superseded by row J21.)*

### The template

Embedded with `//go:embed` from `internal/cli/modelsjson_template.jsonc`, unexported, and written byte for byte:

```jsonc
// gobble's models.json, in Pi's schema. gobble created it on its first run.
// It sets nothing: "providers" below is empty, so gobble behaves exactly as
// it does with no file. gobble reads this file once, when it starts, so
// restart gobble after you edit it. The guide is docs/guides/models-json.md
// in gobble's source.
//
// Comments that start with two slashes, and trailing commas, are read as Pi
// reads them. Block comments are not: a file with one is ignored whole.
//
// To use an example, copy its lines inside "providers" and remove the
// leading slashes.
//
// Point Claude at a proxy (Claude's base URL includes /v1), add a header
// from an environment variable, and correct one model's context window:
//   "anthropic": {
//     "baseUrl": "https://llm-proxy.example/anthropic/v1",
//     "headers": {"X-Team": "$TEAM_ID"},
//     "modelOverrides": {"claude-haiku-5-5": {"contextWindow": 200000}},
//   },
//
// A Chat Completions server: any other key with a baseUrl and no api.
// gobble chooses it only when --model, defaultProvider or the picker names it.
//   "openrouter": {"baseUrl": "https://openrouter.ai/api/v1"},
//
// Add a model gobble does not list:
//   "openai": {"models": [{"id": "my-finetune", "contextWindow": 32000}]},
//
// Ask for a lower output limit for one model:
//   "kilo": {"modelOverrides": {"z-ai/glm-5.3": {"maxTokens": 32000}}},
//
// An apiKey or a header value may name an environment variable ($NAME) or,
// starting with an exclamation mark, run a command; the guide's "Values"
// section has both. This file sets neither.
{
  "providers": {
  }
}
```

The examples are the guide's (`docs/guides/models-json.md:17-30`, `:134-136`), less the guide's `apiKey` command, so no line of the file, active
or commented, holds a key, a command or a real host. On the probe clone the examples, uncommented inside `providers`, parsed to providers
`claude`, `kilo`, `openai` and `openrouter` (a Chat Completions server) with no error and no diagnostic.

### State table

| Row | Condition | Status | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- | :--- |
| J1 | Does the reader accept the template's comments? | decided | yes, today (F2): `//` comments and trailing commas; the template uses no block comment. No reader change | `TestModelsJSONTemplate_0079/parses`: `ParseModelsJSON(template)` gives no error, no diagnostic, and an `*ModelsJSON` with no provider and no Chat Completions server *(2026-11-29, Amendment 1: under row J4a it returns `nil, nil, nil`; the test asserts that)* | JP1 |
| J2 | The template's active content | decided | exactly `{"providers":{}}` once stripped by `catalog.StripModelsJSON` and with white space removed; no `apiKey` key anywhere in the file; no quoted value starting with `!` anywhere; no `$schema` | `…/active_content`, `…/no_secret_or_command` | JP2, JP3 |
| J3 | The examples | decided | each line starting with two slashes and three spaces, uncommented and wrapped in `{"providers": {…}}`, parses with no error and no diagnostic, keeping `claude`, `openrouter` (as a Chat Completions server), `openai` and `kilo` | `…/examples_parse` | JP4 |
| J4 | The template is exactly no file (the ruling's check) | **open (O1)** for how "exactly" is met *(2026-11-29: decided, Amendment 1, row J4a)*; decided that `gobble config validate` reports nothing on it | | `TestModelsJSONTemplateValidates_0079`: a home holding only the template validates with exit 0 and no output | JP5 |
| J5 | Which commands seed | decided | the ones that create settings.yaml (F1's call sites), from inside `ensureSettingsFile`; the read-only commands (`version`, `completion`, `config path`, `config get`, `config validate`, `config schema`) create nothing, as 0018-MADR D9 has it | `TestFirstRunCreatesModelsJSON_0079` (`-p hi`, `acp`, `mcp list`: the file is the template's bytes); `TestReadOnlyCommandsCreateNothing`, unchanged | JP6, JP7 |
| J6 | settings.yaml exists, models.json does not (an existing install) | decided | models.json is created; the two are independent ("Like settings.yaml": created whenever missing) | `…/settings_present` | JP8 |
| J7 | models.json exists in any form: a file (any bytes, an empty one), a directory, a symlink, a dangling symlink | decided | never touched: same bytes, mode and modification time; no seeding warning (a directory still gets the reader's own `cannot be read` warning, as today) | `TestSeedModelsJSONExisting_0079` (`file`, `empty`, `dir`, `symlink`, `dangling`; the symlink cases use the repository's skip when the system cannot create one, as `internal/fsx/write_test.go:15-19` does) | JP9 |
| J8 | A race with another gobble | decided | the template is written to a temporary file in the config directory, synced, then hard-linked to `models.json`; a link that fails because the name exists is silent (the other gobble's file is kept), and the temporary file is removed on every path. A reader never sees a partial file. A file system with no hard links fails the link: J10 applies, and there is no file, which is today's behaviour *(2026-11-29, Amendment 1: corrected by row J8a: "J10 applies" printed a warning, which is not today's behaviour, and "removed on every path" does not hold for a killed process)* | `TestSeedModelsJSONRace_0079/appears_before_link` (a test seam creates the file between write and link: its bytes are kept, no warning, no temporary file left); `…/concurrent` (eight goroutines seed one home: one file, the template's bytes, no warning, no temporary file left) | JP10, JP11 |
| J9 | The file's mode | **open (O2)** *(2026-11-29: decided, Amendment 1, row J9a)* | | | |
| J10 | A failure (the directory cannot be created, the write or the link fails) | decided *(2026-11-29: superseded by row J10b, log only)* | a warning, `create <config>/models.json: <error>`, through `warnf`; the run goes on and its exit code is unchanged; no temporary file is left | `TestSeedModelsJSONFails_0079/print` (a seam fails the write: `-p hi` exits 0, stderr has the line) | JP12 |
| J11 | A failure under `gobble acp` | decided *(2026-11-29: folded into row J10b)* | the warning goes to the log only, as `warnf` does for settings (F1) | `…/acp` (stderr lacks the line; the log has it) | JP13 |
| J12 | The directories cannot be resolved | decided | nothing is created and nothing is warned, as for settings (`settings.go:167-170`); the command reports the directories' error itself | `…/no_dirs` (a `systemDirs` stub that fails: no warning naming models.json) | JP14 |
| J13 | Seeding after this process has already read models.json | decided | harmless whatever the order at a call site (not checked at all sixteen): the cached read is "no file", which J4 makes equal to the template | covered by J4's test | none |
| J14 | Pi (F7) | decided | no impact: Pi does not read gobble's directory; a copied template reads in Pi as an empty provider map, as no file does. The Pi checkout is read-only, so no Pi run: J1 and J2's tests pin the two properties Pi's reader needs (`//` comments only; an empty `providers` record) | J1, J2's tests | none |
| J15 | `gobble config init`, `config path` | out of scope | `config init` writes settings.yaml only (an explicit command); `config path` creates nothing and prints no models.json line (F6). Follow-up FU1 *(2026-11-29: widened by row J15a)* | none | |
| J16 | Completion reads models.json (`internal/cli/completion.go:139-146`) | decided | it never seeds (read-only, J5) | `TestReadOnlyCommandsCreateNothing`'s `completion bash`, unchanged | none |
| J17 | Where the template lives | decided | `internal/cli/modelsjson_template.jsonc`, embedded, unexported: no exported API change (O1 option 1 adds one; see there) | J1 to J3's tests read the embedded bytes | none |
| J18 | Line endings | decided | LF, as `.gitattributes` keeps every text file; the embedded bytes are written unchanged on every system | J5's test compares bytes | none |
| J19 | Docs | decided | the guide `:8-13` ("Where it lives") says gobble creates a commented file with no providers on its first run, which changes nothing until edited, and that an existing file is never touched; the README `:168-175` the same in one sentence; `docs/architecture.md:27-28` names models.json beside settings.yaml; `settings.go`'s doc comment | the PLAN's docs rows | |

### Open cases

**O1. How the template is "exactly like no file" (J4, F3, F4).** The template parses to a non-nil, empty `*ModelsJSON`; no file is `nil`.
They behave the same by inspection (F4), but they are not the same value.

1. **Make them the same value (Recommended).** `loadModelsJSON` returns `nil, nil` when the parsed file keeps no provider and no Chat
   Completions server, after logging its diagnostics. It needs an exported `(*catalog.ModelsJSON).Empty() bool` in `llm/catalog`, a public
   package (an exported addition, recorded here). Test `TestModelsJSONTemplateIsNoFile_0079`: `loadModelsJSON` on the template returns
   `nil, nil` and logs nothing, as on a missing file; plant: the check removed. Cost: one exported method; a user's own file whose every
   provider is skipped also becomes `nil`, which by F4 changes nothing they can see.
2. **Prove it by behaviour, no code change.** A test compares the template's parse with `nil` on every accessor for each provider id, on
   `ModelInfoWith` and `CachedLimits` for a set of models, and on `AddChatServers`. Cost: no production change; the proof is only as wide as
   the test's list, and a later accessor could differ unnoticed.
3. **Both.** Cost: option 1's method and option 2's wider test.

**O2. The file's mode (J9, F8).**

1. **Owner-only, `0o600` (Recommended).** The file can come to hold a literal key, as `auth.json` does. Windows ignores the bits. Test: the
   seeded file's permission bits are `0o600` where the system keeps them; plant: `0o644`. Cost: differs from settings.yaml's `0o644`; a user who
   shares the file with another account must change it.
2. **`0o644`, like settings.yaml.** Cost: a key the user writes into it later is readable by other local accounts until they change the mode.
3. **`0o600`, and warn when an existing models.json that holds a literal `apiKey` is readable by others.** Cost: new behaviour beyond the
   ruling, with its own rows.

### Consequences

* Good, because a new user, and an existing one on their next run, finds a commented models.json with working examples beside settings.yaml.
* Good, because nothing changes until the user edits it (J4) and an existing file is never touched (J7).
* Neutral, because a deleted models.json comes back on the next run, as a deleted settings.yaml does.
* Bad, because the config directory gains a file most users never edit.

### Confirmation

The PLAN's tests, one per decided row, each with a plant on a scratch clone that its row's test catches; `make check-records`; the docs rows.

## Pros and Cons of the Options

### A. Seed whenever missing, beside settings

* Good, because it is the ruling's "Like settings.yaml", and existing installs get it too.
* Bad, because a user who deletes it gets it back.

### B. Seed only with settings

* Good, because a deleted models.json stays deleted.
* Bad, because no existing install ever sees the template.

### C. `gobble config init` only

* Good, because nothing appears unasked.
* Bad, because it is not the ruling.

## More Information

* Follow-ups, not built here: **FU1.** `gobble config path` could print a `models:` line. **FU2.** A `gobble config update`-style refresh of
  the template's comments when the guide's examples change; today the template is written once and never updated.
* Records: [0018-MADR-configuration-surface.md](0018-MADR-configuration-surface.md) D7, D9; 0005-PLAN F4-2b (models.json); 0039-PLAN deviation 5
  (models.json validated as JSONC); 0045-MADR D5 (no file is no error).

## Amendment 1 (2026-11-29): the owner's rulings and the missing-cases review

The missing-cases review returned NOT YET. The owner's rulings, relayed by the coordinator, quoted exactly:

* J10b, a failed seed: **"Log only, never on screen (Recommended)"**.
* O1: **"Readers treat an empty file as no file (Recommended)"**. The option's text: "The loader, shell completion and `config validate` all
  turn an empty-providers file into 'no file' (one shared helper), with tests and plants."
* O2: **"Owner-only (0600) (Recommended)"**.

### Facts added, checked at `04a46c8`

* **F10. The three readers.** `loadModelsJSON` (`internal/cli/modelsjson.go:104`), `completionModelsJSON` (`internal/cli/completion.go:139-153`,
  its parse at `:148`) and `jsonDiagnostics` (`internal/cli/config.go:374-384`, its parse at `:384`) each call `catalog.ParseModelsJSON`. So do
  test fixtures in `llm/catalog` and `llm/provider`, none with an empty `providers` object.
* **F11. A file-only log.** `lazyLog.fileOnly` (`internal/cli/main.go:480-494`) is "a logger over the log file's handler alone …: a record given
  to it never reaches stderr. With no log file it writes nothing"; the auth migration uses it (`:411`). `e.log()` (`:367`) can reach stderr.
* **F12. The `config` writers.** `config set`, `unset`, `edit` and `update` create a missing settings.yaml through `prepare`
  (`internal/cli/config.go:96-107`, called at `:233`, `:249`, `:265`, `:311`), which calls `config.Init`, not `ensureSettingsFile`.
* **F13. The temporary name** is `.<name>.gobble-<12 hex>.tmp` beside the file (`internal/fsx/write.go:250-257`, `tempName`).

### Added rows

| Row | Condition | Status | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- | :--- |
| J4a | An empty-providers file, the template among them (supersedes J4's open part) | decided (the owner: "Readers treat an empty file as no file (Recommended)") | the one shared helper is `catalog.ParseModelsJSON` itself: a file whose `providers` object has no key returns `nil, nil, nil`, so the loader returns `nil, nil` as for no file and logs nothing, completion returns `nil`, and `config validate` reports nothing (its strict syntax pass still runs first, so a broken template is still reported). A file whose providers are all skipped keeps today's non-nil result and its diagnostics. The function's signature is unchanged; its documented contract changes (an exported package's function), recorded here | `TestParseModelsJSONEmpty_0079` (`llm/catalog`: the template and `{"providers": {}}` give `nil, nil, nil`; `{"providers": {"x": {}}}` stays non-nil with its diagnostic); `TestModelsJSONTemplateIsNoFile_0079` (`loadModelsJSON` on the template: `nil, nil`, the log empty, as on a missing file); `…/completion` (`completionModelsJSON()` is `nil` in a home holding the template); `TestModelsJSONTemplateValidates_0079` | JP16, JP17 |
| J8a | The race and its leftovers (corrects J8) | decided | as J8, but a failure, a file system with no hard links among them, follows J10b: logged only, no file, nothing on screen, which is today's screen. The temporary file is removed on every path the process survives; a process killed between the write and the removal leaves one `.models.json.gobble-<hex>.tmp` (F13), which no reader opens and the next seed does not reuse | J8's tests | JP10, JP11, JP15 |
| J9a | The file's mode (supersedes J9) | decided (the owner: "Owner-only (0600) (Recommended)") | `0o600`; Windows ignores the bits | `TestFirstRunCreatesModelsJSON_0079/commands` asserts `0o600` where the system keeps permission bits (not Windows) | JP18 |
| J10b | A failed seed, in every mode (supersedes J10, folds J11) | decided (the owner: "Log only, never on screen (Recommended)") | logged through `e.logs.fileOnly()` (F11) at warn, never on stderr, under `-p`, the line session, `acp` and every other seeding command; the run goes on, its exit code unchanged | `TestSeedModelsJSONFails_0079/print` (a seam fails the write: `-p hi` exits 0, stderr has no line naming models.json, the log file has the record); `…/acp` (the same under `acp`); `…/readonly_existing_install` (settings.yaml present, the config directory `0o500`, `-p hi`: stderr clean; where the system enforces the mode, not Windows and not as root, the log has the record; elsewhere the seed succeeds, and stderr is clean either way) | JP12, JP13 |
| J15a | `config set`, `unset`, `edit`, `update` (widens J15) | decided | they create settings.yaml through `config.Init` (F12) and never seed models.json; `config init` and `config path` as J15 | `TestFirstRunCreatesModelsJSON_0079/config_writers_do_not_seed` (`config set steeringMode all` in a fresh home: settings.yaml created, no models.json) | JP19 |
| J20 | Pi users who link Pi's models.json into gobble's config directory | decided | docs: the guide says to replace the seeded file with the link (remove it first), since gobble never touches an existing path (J7), so a link made before gobble's first run is kept as it is | the PLAN's docs rows | |
| J21 | The template's first line (supersedes the block's first line) | decided | `// gobble's models.json, in Pi's schema. gobble created it because none was here.` | J1 to J3's tests (the embedded bytes) | |
| J22 | The log record's label | decided | message `models.json`, not `settings` (which `warnf` uses), with attributes `message` (`create <path>: <error>`) and `file` (the path), as `loadModelsJSON` labels its records (`internal/cli/modelsjson.go:101`, `:106`) | J10b's tests match `msg=models.json` and the `create` text | JP20 |

### Consequences, added

* Neutral, because a config directory kept in a Git repository (a dotfiles checkout, or a symlink into one) shows the seeded models.json as
  untracked until the user commits or ignores it.

No row is open. The record stays `proposed` until the owner accepts it. *(2026-11-29: accepted; see the dated line at the top.)*

## Amendment 2 (2026-11-29): the code review of build pass 1

The review returned FIX REQUIRED; it found the production code correct on every row. One of its items changes what J8a asserts, so it is a
row here. The coordinator relayed the item as the fix to make; no new owner ruling was needed.

| Row | Condition | Status | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- | :--- |
| J8b | The link succeeded, but the temporary file cannot be removed (amends J8a's "removed on every path the process survives") | decided | the removal is retried on a transient error until rename's window passes (`internal/fsx/write.go:216`, as `rename` retries); if it still fails, the create has succeeded: `fsx.CreateNew` returns an error wrapping `fsx.ErrTempLeft` that names the file left, and the seed logs it to the log file only, labelled `models.json`, as `created <path>; temporary file left: <tmp>: <error>`. Nothing is shown and nothing counts as a failed create. A failed removal on a failed create is joined to that create's error, as before | `TestCreateNewTempRemoval_0079/{temp_left,transient_retried}` (`internal/fsx`); `TestSeedModelsJSONTempLeft_0079` (`internal/cli`) *(2026-11-29, build pass 3: also `…/transient_forever`, the window bounding a transient error that never clears; 0079-PLAN D4)* | JP21, JP21f, JP22f *(and JP23f)* |

J10b's test `readonly_existing_install` now also asserts the log record when not on Windows and not running as root, as the row already said
(plant JP12 is caught by it).
