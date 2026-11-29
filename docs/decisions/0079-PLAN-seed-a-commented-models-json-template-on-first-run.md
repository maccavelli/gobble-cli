---
status: complete
date: 2026-11-29
associated-madr: "0079-MADR-seed-a-commented-models-json-template-on-first-run.md"
---
<!-- markdownlint-disable MD013 MD024 MD033 MD036 MD060 -->

# Implement seeding a commented models.json template on first run

Associated MADR: [0079-MADR-seed-a-commented-models-json-template-on-first-run.md](0079-MADR-seed-a-commented-models-json-template-on-first-run.md)

*(2026-11-29: drafted while the MADR is `proposed` with O1 and O2 open. Nothing here runs until the owner rules them, accepts the MADR,
approves this PLAN and says `proceed`. Each open case's test and plant are listed under its options; the chosen one joins Phase 1.)*

*(2026-11-29, record pass 2: the owner ruled O1, O2 and J10b (MADR Amendment 1). "Amendment 1: added and changed steps" at the end joins
Phase 1; where it and the tables above differ, it governs. Still `proposed` until the owner approves it.)*

*(2026-11-29: approved. The owner, quoted exactly: **"Approve both and build now (Recommended)"**, the option's text: "One builder, 0078 then
0079 in the gobble tree; tests and plants, review, my gate, staged for your commit; they ship in v0.12.0." Built on `f49c42c` after 0078; the
PLAN is `in-progress`.)*

## Goal

The first run of a command that loads settings creates `models.json` beside `settings.yaml` from a commented template with no provider; gobble
behaves exactly as with no file until the user edits it; an existing models.json, of any kind, is never touched.

## Scope

### In scope

* `internal/cli/modelsjson_template.jsonc` (new, embedded): the MADR's template, byte for byte.
* `internal/cli/settings.go`: `ensureSettingsFile` seeds models.json independently of settings.yaml (J5, J6, J10 to J12).
* `internal/fsx`: `CreateNew(abs string, data []byte, mode fs.FileMode) error`, the temporary file, sync, hard link and removal of J8, returning
  an error that `errors.Is(err, fs.ErrExist)` when the name exists; and a test seam `SetBeforeLink(func()) (restore func())`, as
  `SetRename` (`internal/fsx/write.go:56`) is one. `internal/fsx` is internal: no exported API change.
* As O1 is ruled: `internal/cli/modelsjson.go` and `llm/catalog/modelsjson.go` (option 1's `Empty`).
* Tests: `internal/cli/modelsjson_0079_test.go`, `internal/fsx/createnew_0079_test.go`.
* Docs: the rows below.

### Out of scope

* MADR J15; follow-ups FU1 and FU2; any change to the models.json reader (J1: none is needed).
* Record 0077's staged work and the uncommitted 0076 files; this PLAN builds after the owner commits them.

## Implementation Steps

### Phase 0: re-ground

1. At the phase's base, confirm each line the MADR cites: `internal/cli/settings.go:163-191`; `internal/config/update.go:21-34`;
   `internal/cli/modelsjson.go:68-113`; `llm/catalog/modelsjson.go:121-197` and the nil checks at `:202`, `:344`, `:353`, `:361`, `:387`,
   `:406`, `:442`; `llm/provider/model.go:156-165`, `:183-197`, `:362-366`; `llm/provider/set.go:100`; `internal/cli/config.go:323-395`;
   `internal/cli/configpath.go:30-71`; `internal/cli/config_test.go:340-370`, `:403-408`; the sixteen `ensureSettingsFile` call sites (a count
   shown to find the definition first); `docs/guides/models-json.md:8-30`, `:134-136`, `:147-157`; `README.md:168-175`, `:270`;
   `docs/architecture.md:27-28`; and, read-only, Pi's `packages/coding-agent/src/utils/json.ts:2-6`, `core/model-config.ts:118-125`, `:169-205`
   at the checkout's commit, noting it if it is no longer `356d346e4`. Record any drift; a drift that changes a row is a deviation (stop).
2. Re-run the reader probe on a scratch clone (the MADR's F2): the template parses with no error, no diagnostic and zero providers; the block
   comment is refused.

### Phase 1: the template and the seeding

1. **Red.** Write the tests below. Run `go test ./internal/cli -run '_0079' -count=1` and `go test ./internal/fsx -run '_0079' -count=1` on
   this Mac (single packages). `TestFirstRunCreatesModelsJSON_0079` (both cases) and `TestSeedModelsJSONExisting_0079`'s `file` case (when
   written against the CLI, not the new helper) fail on their assertions at the base: no models.json is created. The tests that read the
   embedded template or use `fsx.CreateNew` or its seam are new API: they take their red from their plants. Quote each failing line.
2. **Code.**
   * `internal/cli/modelsjson_template.jsonc`: the MADR's template.
   * `internal/cli/settings.go`: `//go:embed modelsjson_template.jsonc` into `modelsJSONTemplate`; `ensureSettingsFile` becomes two steps
     after the directories resolve: settings.yaml as today, then `seedModelsJSON(d.Config)`, which is not skipped when settings.yaml exists.
     `seedModelsJSON` creates the config directory (`0o750`, as `lockSettings` does), calls `fsx.CreateNew(path, modelsJSONTemplate, mode)`
     (mode as O2 is ruled), returns silently on `fs.ErrExist`, and otherwise warns `create %s: %v` through `warnf`. The doc comment cites
     0079-MADR J5 to J12.
   * `internal/fsx`: `CreateNew` writes `data` to a temporary file beside `abs` (the existing temp-name helper, `write.go:239`), syncs it, calls
     the `beforeLink` seam, links it to `abs` with `os.Link`, and removes the temporary file on every path; an existing `abs` (a file, a
     directory, a symlink, a dangling symlink) fails the link with `fs.ErrExist`. `CreateNew` does not follow a symlink.
   * As O1 is ruled.
3. **Existing tests.** Run `go test ./internal/cli -count=1` and `go test ./internal/fsx -count=1` with the change. Every existing test passes
   unchanged; any that needs a change no row names is a stop (program rules).
4. **Plants** (table below), each on a scratch clone at the phase's change.
5. **Docs step** (rows below), then the gates.

### Tests (one per decided row)

| Row | Test | Asserts |
| :--- | :--- | :--- |
| J1 | `TestModelsJSONTemplate_0079/parses` | `catalog.ParseModelsJSON(modelsJSONTemplate, "", catalog.ProviderIDs())`: no error, no diagnostic; `ChatServers()` empty; `Models(id)`, `BaseURL(id)` and `Facts(id, "x")` empty for every provider id |
| J2 | `…/active_content` | `catalog.StripModelsJSON(modelsJSONTemplate)` with white space removed is exactly `{"providers":{}}` |
| J2 | `…/no_secret_or_command` | the file has no `"apiKey"`, no `"$schema"`, no `/*`, and no quoted string starting with `!` |
| J3 | `…/examples_parse` | the lines starting with two slashes and three spaces, uncommented and wrapped in `{"providers": {…}}`, parse with no error and no diagnostic; providers kept are `claude`, `kilo`, `openai`, `openrouter`; `ChatServers()` is `openrouter` alone |
| J4 | `TestModelsJSONTemplateValidates_0079` | a config home holding only the template: `config validate` exits 0 with no output |
| J5 | `TestFirstRunCreatesModelsJSON_0079/commands` | in a fresh home, each of `-p hi`, `acp`, `mcp list` exits 0 and leaves `models.json` equal to the template's bytes (as `TestFirstRunCreatesTemplate` does for settings) |
| J5, J16 | `TestReadOnlyCommandsCreateNothing` | unchanged and green |
| J6 | `TestFirstRunCreatesModelsJSON_0079/settings_present` | settings.yaml written first, models.json absent: `-p hi` creates models.json; settings.yaml's bytes unchanged |
| J7 | `TestSeedModelsJSONExisting_0079/{file,empty,dir,symlink,dangling}` | each existing form: after `-p hi`, the same bytes (or the same directory, or the same link target), the same mode and modification time; stderr has no `create <home>/models.json` line (the reader's own warning for a directory, `cannot be read`, is today's and is not asserted on) |
| J8 | `TestSeedModelsJSONRace_0079/appears_before_link` | with `fsx.SetBeforeLink` writing `other` to models.json: the file holds `other`; no warning; the config directory holds no temporary file |
| J8 | `TestSeedModelsJSONRace_0079/concurrent` | eight goroutines call `seedModelsJSON` on one directory: one models.json with the template's bytes; no warning; no temporary file |
| J10 | `TestSeedModelsJSONFails_0079/print` | a seam makes `CreateNew` fail with `planted`: `-p hi` exits 0; stderr has `create <home>/models.json: planted`; no temporary file |
| J11 | `…/acp` | the same failure under `acp`: stderr lacks it; the log file has it |
| J12 | `…/no_dirs` | `systemDirs` stubbed to fail: no warning names models.json; nothing is created |
| J13, J14, J17, J18 | covered by J1, J2, J4 and J5's tests | |
| — | `TestCreateNew_0079` (`internal/fsx`) | the helper alone: new file created with the bytes and mode asked; an existing file, directory, symlink and dangling symlink each give `fs.ErrExist` and are unchanged; no temporary file on any path |
| O1 opt 1 | `TestModelsJSONTemplateIsNoFile_0079` | if ruled: `loadModelsJSON` on the template returns `nil, nil` and logs nothing, as on a missing file |
| O1 opt 2 | `TestModelsJSONTemplateBehavesAsNoFile_0079` | if ruled: every accessor, `ModelInfoWith`, `CachedLimits` and `AddChatServers` give the same results for the template's parse as for `nil` |
| O2 opt 1 | `…/commands`' mode check | if ruled: the seeded file's permission bits are `0o600` where the system keeps them (not Windows) |

### Plants (each on a scratch clone, one production change, caught by its row's test)

| Plant | Change | Caught by |
| :--- | :--- | :--- |
| JP1 | the template gains a line `/* block */` | `…/parses` |
| JP2 | the template's `openrouter` example is left active inside `providers` | `…/active_content` |
| JP3 | the `openai` example gains `"apiKey": "!pass show openai"` | `…/no_secret_or_command` |
| JP4 | the `anthropic` example's `baseUrl` written `baseURL` | `…/examples_parse` |
| JP5 | `jsonDiagnostics` stops stripping models.json (`config.go`'s `if f.models` removed) | `TestModelsJSONTemplateValidates_0079` (the existing `TestConfigValidateJSONFiles` also fails: the same property) |
| JP6 | the `seedModelsJSON` call removed | `…/commands` |
| JP7 | `ConfigPathCmd.Run` calls `ensureSettingsFile` | `TestReadOnlyCommandsCreateNothing` |
| JP8 | seeding moved after the settings-exists early return | `…/settings_present` |
| JP9 | `seedModelsJSON` writes with `fsx.WriteFileMode` | `TestSeedModelsJSONExisting_0079/file` |
| JP10 | `CreateNew` renames the temporary file into place instead of linking | `…/appears_before_link` |
| JP11 | `fs.ErrExist` warned like any error | `…/appears_before_link`, `…/concurrent` |
| JP12 | a failure returns without warning | `TestSeedModelsJSONFails_0079/print` |
| JP13 | the warning written with `e.out.Warnf` instead of `warnf` | `…/acp` |
| JP14 | a `systemDirs` error warned | `…/no_dirs` |
| JP15 | `CreateNew` skips removing the temporary file after a failed link | `…/appears_before_link` (temporary file left) |

gobble has no `tools/plant.py`. Each plant is applied by a Python script in the scratch directory to a scratch clone at the phase's change, one
production change per plant, and the failing line is quoted in the execution record. No plant touches the shared tree.

### Docs rows to produce

* `docs/guides/models-json.md:8-13` — "Where it lives": gobble creates a commented models.json with no provider on its first run, beside
  settings.yaml; it changes nothing until edited; an existing file is never touched; the mode as O2 is ruled.
* `docs/guides/models-json.md:32` — "`//` comments and trailing commas are accepted, as in Pi" gains: block comments are not, and make the file
  ignored.
* `README.md:168-171` — one sentence: the first run creates a commented models.json with examples and no provider.
* `docs/architecture.md:27-28` — "created from an embedded template on the first run" names models.json beside settings.yaml, with no provider.
* `internal/cli/settings.go:163-165` — `ensureSettingsFile`'s doc comment names models.json.
* `docs/README.md` — this pair's index rows (the coordinator).
* Searched before the docs step: `README.md`, `docs/README.md`, `docs/architecture.md`, `docs/guides/`, `internal/cli/configpath.go`'s help
  text (unchanged, J15), `internal/config/settings.yaml`'s comments.

## Verification

* Exit criterion: no blocker, every decided row tested, every plant caught, the docs rows returned.
* Single packages on this Mac as in step 1; `make pre-add-check FILES="…"` over the staged Go files.
* Full gates, one heavy run per host at a time: `~/.agents/skills/available-dev-hosts/scripts/run-heavy -- go test -count=1 ./...` on this
  Mac; `scripts/run-on-host --need linux --race -- make preflight race` (the Linux machine, never WSL; a fallback to this Mac does not count);
  `scripts/run-on-host --need windows -- make preflight` (J7's symlink cases and J8's link on NTFS); `make check-test-isolation` through
  `run-heavy` (the seeding writes into each test's config home).
* `make check-records`, `make markdownlint`, and this pair linted on a scratch copy under the record profile; denyscan and the redact dry run
  on the staged set.
* `code-reviewer` on the staged code before the owner commits.

## Rollout and Rollback

Ships in the next gobble release. A user's first run after it gains models.json. Rollback is reverting the commit; files already seeded stay,
and read as no file (J4), so they need no clean-up.

## Amendment 1: added and changed steps (2026-11-29)

They join Phase 1 and map to MADR Amendment 1's rows.

1. **Scope added.** `llm/catalog/modelsjson.go`: `ParseModelsJSON` returns `nil, nil, nil` for a `providers` object with no key, its doc
   comment saying so and citing 0079-MADR J4a; `llm/catalog/modelsjson_0079_test.go`. No change in `loadModelsJSON`, `completionModelsJSON`
   or `jsonDiagnostics`: each gets "no file" through the helper.
2. **Code changed.** `seedModelsJSON` logs a failure through `e.logs.fileOnly().Warn("models.json", slog.String("message", "create "+path+":
   "+err.Error()), slog.String("file", path))` and never calls `warnf` (J10b, J22). `fsx.CreateNew` is called with `0o600` (J9a). The template's
   first line is J21's. Re-run the reader probe and the Pi-expression probe on the amended template (Phase 0 step 2).
3. **Phase 0 additions.** Re-ground `internal/cli/completion.go:139-153`, `internal/cli/config.go:96-107`, `:233`, `:249`, `:265`, `:311`,
   `:374-384`, `internal/cli/main.go:367`, `:411`, `:480-494`, `internal/cli/modelsjson.go:101-110`, `internal/fsx/write.go:250-257`.
4. **Tests changed.** `…/parses` asserts `nil, nil, nil` (J4a). `TestSeedModelsJSONFails_0079/print` and `…/acp` assert stderr has no line
   naming models.json and the log file has `msg=models.json` with `create <home>/models.json: planted` (J10b, J22). `…/commands` asserts mode
   `0o600` off Windows (J9a). The O1 and O2 option rows of the tests table are replaced by the rows below.
5. **Tests added.**

   | Row | Test | Asserts |
   | :--- | :--- | :--- |
   | J4a | `TestParseModelsJSONEmpty_0079` (`llm/catalog`) | `{"providers": {}}` and `// c\n{"providers": {},}` give `nil, nil, nil` (the template itself is `internal/cli`'s, tested there by `…/parses`); `{"providers": {"x": {}}}` stays non-nil with its diagnostic |
   | J4a | `TestModelsJSONTemplateIsNoFile_0079` | `loadModelsJSON` on the template returns `nil, nil` and logs nothing, as on a missing file |
   | J4a | `…/completion` | `completionModelsJSON()` is `nil` in a home holding the template |
   | J10b | `TestSeedModelsJSONFails_0079/readonly_existing_install` | settings.yaml present, the config directory `0o500`, `-p hi`: exit 0, stderr has no line naming models.json; off Windows and not as root, the log has the record |
   | J15a | `TestFirstRunCreatesModelsJSON_0079/config_writers_do_not_seed` | `config set steeringMode all` in a fresh home creates settings.yaml and no models.json |

   Red at the base: `TestParseModelsJSONEmpty_0079`'s two empty cases (today a non-nil result) and `…/completion` (today non-nil) fail on their
   assertions; `readonly_existing_install` and `config_writers_do_not_seed` pass at the base (nothing seeds yet) and take their red from JP13
   and JP19.
6. **Plants added or changed.**

   | Plant | Change | Caught by |
   | :--- | :--- | :--- |
   | JP12 | a failure returns without logging | `…/print` (the log lacks the record) |
   | JP13 | the failure written with `warnf` (stderr outside `acp`) | `…/print`, `…/readonly_existing_install` |
   | JP16 | `ParseModelsJSON`'s empty check removed | `TestParseModelsJSONEmpty_0079`, `TestModelsJSONTemplateIsNoFile_0079`, `…/completion` |
   | JP17 | the empty check moved from `ParseModelsJSON` into `loadModelsJSON` alone | `…/completion`, `TestParseModelsJSONEmpty_0079` |
   | JP18 | the seed written `0o644` | `…/commands` (mode) |
   | JP19 | `prepare` calls `seedModelsJSON` | `…/config_writers_do_not_seed` |
   | JP20 | the record labelled `settings` | `…/print` (`msg=models.json` missing) |

7. **Docs rows added.** `docs/guides/models-json.md:8-13` also says the file is owner-only, that a failure to create it is logged only, and,
   for Pi users, to replace the seeded file with a link to Pi's (remove it first) (J20); `:32` as before. The rollback note above is amended:
   after a revert, a seeded file reads as an empty file again, which behaves as none (MADR F4) but is not the same value.

## Execution record

### Build pass 1 (2026-11-29, on `f49c42c`, after 0078)

* **Phase 0, re-ground.** The cited lines hold at `f49c42c`, with two exceptions. The README moved down by two (`:168-175` is now `:170-177`).
  `internal/fsx/write.go` changed in `ed2e699`, but `tempName` is still at `:251`. Both probes were re-run on the amended template: gobble's
  reader gives 0 providers and no diagnostic; the port of Pi's parsing gives `{"providers": {}}`.
* **Red** (this Mac; the base-compilable tests, with the template file in place and no code). `TestFirstRunCreatesModelsJSON_0079/commands`
  and `/settings_present` fail with `no models.json: lstat …: no such file or directory`. `TestModelsJSONTemplateIsNoFile_0079/loader` fails
  with `the template = &{map[] map[]}, <nil>…; want nil, nil and none`, and `/completion` with `completion read the template as &{map[] map[]}`.
  `TestParseModelsJSONEmpty_0079` fails with `bare: &{map[] map[]}, [], <nil>; want nil, nil, nil`. The rest pass at the base, since nothing
  seeds yet, or are new API; they take their red from their plants.
* **Code.**
  * `internal/cli/modelsjson_template.jsonc`: the MADR's template with J21's first line.
  * `internal/cli/settings.go`: `modelsJSONTemplate` embedded; `ensureSettingsFile` split into `ensureGlobalSettings` and `seedModelsJSON`;
    the failure goes to `fileOnly`, labelled `models.json`.
  * `internal/fsx/createnew.go`: `CreateNew` and `SetBeforeLink`.
  * `llm/catalog/modelsjson.go`: an empty `providers` object returns `nil, nil, nil`.
* **Green.** 37 cases across `internal/cli`, `internal/fsx` and `llm/catalog`; the existing `TestReadOnlyCommandsCreateNothing` and
  `TestFirstRunCreatesTemplate` are unchanged and green.
* **Plants** (scratch clone; `<scratch>/g-perm-mj/plants.py`): JP1 to JP20, plus JP17b, JP10f, JP15f and JP16c (the same faults against
  `internal/fsx`'s and `llm/catalog`'s own tests). All 24 caught, each by its row's test.
* **The isolation proof.** Two pieces of evidence that no seeded file is left anywhere:
  * `make check-test-isolation` found 0 entries left in either temp root.
  * The owner's own config directory was checked by `stat` alone, before and after the full suite and the isolation run. Its models.json
    stayed 275 bytes, modified at 00:37, so no test seeded into it or touched it.
* **Docs rows.**
  * `docs/guides/models-json.md:15-23` — fixed: the first-run file, owner-only, an empty `providers` read as no file, an existing path
    untouched, failures logged only, and J20's note for Pi users.
  * `docs/guides/models-json.md:42` — fixed (block comments).
  * `README.md:177-179` — fixed.
  * `docs/architecture.md:28-30` — fixed.
  * `internal/cli/settings.go` — the doc comments, fixed.
  * `llm/catalog/modelsjson.go:150-160` — the doc comment, fixed.
  * `docs/README.md` — the index rows, fixed.
  * Searched: `README.md`, `docs/README.md`, `docs/architecture.md`, `docs/guides/`, `internal/cli/configpath.go` (unchanged, J15),
    `internal/config/settings.yaml`.

### Deviations

* **D1 (2026-11-29): the existence check and the directory moved into `fsx.CreateNew`.**
  * Found: `make pre-add-check` reported gosec G703 ("Path traversal via taint analysis") on `seedModelsJSON`'s `os.Lstat(path)` and
    `os.MkdirAll(dir, 0o750)`.
  * Decided: no suppression. `CreateNew` returns `fs.ErrExist` at once when something is at the path, and creates the missing directory
    (`0o750`). `seedModelsJSON` only calls it.
  * Behaviour is the same (J7, J8). `TestCreateNew_0079`'s `no_dir` case became `creates_dir` and `dir_fails` (a file where the directory
    should be).
  * Plant anchors changed: JP9 now replaces the `createModelsJSON` call with `fsx.WriteFileMode`; JP11 and JP18 follow the new lines.
  * No MADR fact changes.
* **D2 (2026-11-29): JP4 was not caught on the first run, and the test was strengthened.**
  * Found: `encoding/json/v2` matches field names exactly and ignores unknown members (`jsonx/jsonx.go:23-25`), so `baseURL` was silently
    dropped and the provider was still kept.
  * Decided: `…/examples_parse` now asserts what each example sets: claude's base URL, claude-haiku-5-5's window of 200000, openai's
    `my-finetune`, and z-ai/glm-5.3's `maxTokens` of 32000. Row J3 ("each … parses") now checks effects, not only that providers are kept.
  * JP4 was then caught: `claude's base URL ""`. This was the test's second pass, in the same build pass.
* **D3 (2026-11-29): test names.**
  * `readonly_existing_install` and `no_dirs` are under `TestSeedModelsJSONQuiet_0079`, not `TestSeedModelsJSONFails_0079`. They need no
    seam, so they sit in the file that builds at the base.
  * The log record is JSON, so the tests match `"msg":"models.json"`. The MADR's "msg=models.json" means that record.
  * JP17 is split into JP17 (the loader turns `nil` back into an empty value) and JP17b (completion does the same). The helper is
    `ParseModelsJSON` itself, so "moved into the loader alone" could not be one change.

### Gates

Shared with 0078; see the gate table in [0078-PLAN-clearer-error-for-misordered-permissions-commands.md](0078-PLAN-clearer-error-for-misordered-permissions-commands.md),
"Gates (pass 1)". Every gate exited 0, and the plants for the text gates were caught.

### Build pass 2 (2026-11-29)

The code review of pass 1 returned FIX REQUIRED; it found the production code correct on every row. Its items:

1. **`readonly_existing_install` checked stderr and the exit code only** (J10b also asks for the log record). The test now creates
   `<home>/logs` before the chmod, and asserts the `models.json` record when not on Windows and not running as root. JP12 (the failure not
   logged) is now caught by it as well as by `…/print`.
2. **Guide wording.** `docs/guides/models-json.md:17-18` now says the examples are like the ones below, without the `apiKey` command and with
   kilo's `maxTokens`.
3. **A failed removal after a successful link reported the create as failed.** `fsx.CreateNew` now retries the removal on a transient error
   within rename's window, and returns `fsx.ErrTempLeft` (the create succeeded) when the removal still fails. The seed logs that as
   `created <path>; temporary file left: …`. This is MADR Amendment 2's row J8b. Tests: `TestCreateNewTempRemoval_0079/{temp_left,
   transient_retried}` and `TestSeedModelsJSONTempLeft_0079`. Plants JP21, JP21f and JP22f. The removal subtests were split out of
   `TestCreateNew_0079`, because gocognit counted 55 against its limit of 50.
4. **Windows.** `make preflight` runs no package tests besides `archtest`, so `TestCreateNew_0079` had not run on the Windows laptop.
   Running `run-on-host --need windows -- go test ./internal/fsx/ ./internal/cli/ -run 'CreateNew|_0079' -count=1 -v` on the laptop found a
   test fault. The log is JSON, which escapes a Windows path's backslashes, so `TestSeedModelsJSONFails_0079` and
   `TestSeedModelsJSONTempLeft_0079` failed to match the path, although the record was right; for example
   `"message":"create C:\\Users\\…\\models.json: planted"`. The tests now decode each log line (`hasSeedRecord`). The second Windows run passed:
   `--- PASS: TestCreateNew_0079`, `--- PASS: TestCreateNewTempRemoval_0079`, every `_0079` test in `internal/cli`, and the symlink cases
   ran with none skipped.
5. Recorded as FU3 in 0078-PLAN (a backtick in a rule); not built.

**Plants, final tree.** 0078: PP1 to PP14, 14 of 14 caught. 0079: 27 of 27 caught (JP1 to JP22f). One plant was rewritten: JP22f, which at
first did not build (`declared and not used: deadline`), now keeps the condition and adds `|| true`.

**Gates, final tree.**

| Gate | Host | Exit |
| :--- | :--- | :--- |
| `make pre-add-check FILES=…` (13 Go files) | this Mac | 0 |
| `run-heavy -- go test -count=1 ./...` | this Mac | 0: 38 `ok`, 0 `FAIL` |
| `run-heavy -- make check-test-isolation` | this Mac | 0: "entries left in the temp roots: 0"; the owner's models.json unchanged (275 bytes, 00:37) |
| `run-on-host --need linux --race -- make preflight race` | the Linux machine | 0: "preflight passed", no data race |
| `run-on-host --need windows -- make preflight` | the Windows laptop | 0: "preflight passed" |
| `run-on-host --need windows -- go test ./internal/fsx/ ./internal/cli/ -run 'CreateNew\|_0079'` | the Windows laptop | 0 (the second run) |
| check-records, markdownlint (record profile, 4 files; repository profile, 64 files), denyscan, redact dry run with intent-to-add | scratch clone, this Mac | 0 each; each failed on its plant and passed restored |

### Build pass 3 (2026-11-29): deviation D4

* **Approval.** The owner, quoted exactly: **"Approve pass 3, then my gate and stage (Recommended)"**. A third build pass is a stop under the
  program rules, so it ran only on this ruling.
* **Found** by the delta check of pass 2. The code is correct, but J8b's path "still failing after the window → `ErrTempLeft`" had no test:
  with the deadline in `removeRetrying` (`internal/fsx/createnew.go:117`) removed, every test stayed green. On Windows that regression
  would hang startup.
* **Decided.** `TestCreateNewTempRemoval_0079/transient_forever`:
  * shortens `renameWindow` to 50 ms;
  * makes every removal return a planted transient error;
  * asserts `ErrTempLeft` wrapping that error, more than one removal, and a return within 2 s;
  * runs `CreateNew` in a goroutine and fails at 5 s, so a lost deadline fails the test instead of hanging it.
* **Plant JP23f** (the deadline disabled: `(false && time.Now().After(deadline))`) is caught:
  `CreateNew still retrying after 5 s (56 removals): the window is not bounding it`.
* **Every 0079 plant re-run:** 28 of 28 caught. `make pre-add-check`: 13 files clean.

### Shipped (2026-11-29)

* The work is commit `4749f8f`, with 0078's, released in gobble `v0.12.0`, which the owner tagged at `c447458`: the tag's CI run 46307831578 is green, `main`'s CI run 46305586819 is green at `c447458`, and the release is published with 7 assets (five binaries, the SPDX SBOM and `SHA256SUMS`).
* Every decided row is tested and every plant caught (28 of 28 after pass 3); every gate exited 0 (pass 2's table, `make
  pre-add-check` after pass 3); pass 3 ran on "Approve pass 3, then my gate and stage (Recommended)", the coordinator's gate
  before the owner's commit. The status is `complete`.
