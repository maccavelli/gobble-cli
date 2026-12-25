---
status: accepted
date: 2026-10-18
decision-makers: repository owner
consulted: 0001-REPORT-go-port-feasibility.md, 0002-MADR-cli-acp-headless-mcp-v1.md, 0003-MADR-gobble-product-identity.md, 0004-MADR-go-module-architecture.md
informed: magic-cli-remote (companion command table), go-llmprovider-sdk, go-core-lib, go-tui-lib
---
# The v1 line carries every portable Pi capability, plus the ones Pi left to example extensions, tiered into a v1.0.0 gate, a v1.x train, and `exp/`

## Context and Problem Statement

[0002-MADR-cli-acp-headless-mcp-v1.md](0002-MADR-cli-acp-headless-mcp-v1.md)
cut v1 narrowly. Its scope was the Kong CLI, the ACP stdio agent, the MCP
client, and native slash commands. It put the Charm TUI, the package
manager, HTML export, and "anything else" out of v1. The owner has since
asked to include as much as possible in v1, to be creative, and to mine
the original Pi sources for features.

A survey of Pi at `312184edb` (see More Information for paths) found
three kinds of capability:

1. **Built in and portable.** These are:
   * the eight tools, with exact limits;
   * the agent loop with steering and follow-up queues;
   * retry, auto-compaction, and branch summaries;
   * session JSONL v3 with a tree, labels, and context edits;
   * settings with patch-merge rules;
   * `AGENTS.md`/`CLAUDE.md` discovery, `SYSTEM.md`/`APPEND_SYSTEM.md`,
     and a sectioned system prompt;
   * Agent Skills, and prompt templates with shell-style argument
     substitution;
   * an MCP client with OAuth and exposure modes, plus `tool_search`
     (BM25);
   * project trust, cache warming, image auto-resize, HTML export, and
     `!cmd` shell input.
2. **Shipped only as example extensions.** Subagents
   (`examples/extensions/subagent/`), a todo tool (`todo.ts`), plan mode
   (`plan-mode/`), git checkpoints (`git-checkpoint.ts`), a permission
   gate, protected paths, and a sandbox. Pi has no built-in permission
   prompts, no background jobs, and no file-level undo. Its docs say so.
3. **Language-bound.** The jiti TypeScript extension host, the TypeScript
   SDK and browser `pi-ai`, and codemode's QuickJS VM. Also the
   experimental second product (Chord, `pi-durable`, `pi-protocol`,
   `pi-server`).

magic-cli-remote's canonical vocabulary (its MADR 0023) has 30 commands.
0002 had to mark 18 of them `KindNone` because the handler did not exist:
`/undo`, `/redo`, `/diff`, `/ps`, `/stop`, `/review`, `/permissions`, and
others. Several of those handlers are exactly the kind-2 features above.

[0004-MADR-go-module-architecture.md](0004-MADR-go-module-architecture.md)
gives each capability a package, and `exp/` a home for unstable ones. The
problem: decide what the v1 line contains, and how to keep a wide scope
shippable.

## Decision Drivers

* Owner: include as much as possible in v1, and take ideas from Pi.
* The magic-cli-remote-native contract from 0002 is unchanged: advertise
  only what executes, and emit the ACP events mcremote consumes. Every
  canonical command that gobble can execute natively is one fewer
  `KindNone` on the phone.
* Pi compatibility where Pi's formats are data: session v3, `mcp.json`,
  `models.json`, `SKILL.md`, prompt templates, and settings key names. A
  Pi user's assets keep working (see
  [0003-MADR-gobble-product-identity.md](0003-MADR-gobble-product-identity.md)).
* Open standards over private extension APIs: MCP for tools, Agent Skills
  for procedures, `AGENTS.md` for instructions, exec hooks with JSON over
  stdio for policy, and ACP for every client.
* A release that can actually be tagged: a wide scope needs a gate subset,
  or `v1.0.0` never ships.

## Considered Options

* Tiered v1 line: a `1.0` gate, a `1.x` train, `exp/`, and an explicit out
  list
* Keep 0002's narrow v1; everything else is v2
* Everything in scope must pass the `v1.0.0` gate (no tiers)
* Full Pi parity including TypeScript extensions through an embedded JS
  runtime

## Decision Outcome

Chosen option: "Tiered v1 line: a `1.0` gate, a `1.x` train, `exp/`, and
an explicit out list". It puts nearly every Pi capability, and the
example-only ones, into the v1 line, and keeps `v1.0.0` reachable.

Tier definitions:

| Tier | Meaning |
|---|---|
| **1.0** | Must work, with its tests, for the `v1.0.0` tag. |
| **1.x** | Decided here. Lands in a `v1.N` minor release without a new MADR, and is advertised only when it works. |
| **exp** | Lives under `exp/`, off by default, enabled by a setting. No compatibility promise. A later MADR promotes or drops it. |
| **out** | Not in the v1 line. A later MADR may revisit. |

### Capability inventory

#### Agent core (`agent`, `compaction`)

| Capability | Tier | Behaviour (Pi source) |
|---|---|---|
| Turn loop with parallel tool batches | 1.0 | Preflight sequentially, execute concurrently, emit results in source order. A tool marked `sequential` makes its batch sequential (`agent/src/types.ts`). |
| Steering and follow-up queues | 1.0 | Steer is injected after the current tool calls finish. Follow-up is injected only when idle. Modes are `one-at-a-time` and `all`. Over ACP these are `_gobble/steer`, `_gobble/follow_up`, and `_gobble/clear_queue`. In the TUI, Enter while busy steers and Alt+Enter queues a follow-up (`agent.ts:134-320`). |
| Retry | 1.0 | Defaults: `enabled`, 3 retries, 2 s base, 60 s cap. Honours `Retry-After`. Classification is by typed error, not regex. Context overflow is never retried; it compacts instead (`ai/src/utils/retry.ts`). |
| Auto-compaction | 1.0 | Trigger when `contextTokens > contextWindow − reserveTokens` (16384). Keep 20000 recent tokens. Never cut at a tool result. The summary is iterative, and a split turn is handled. The summary format has Goal, Constraints, Progress, Decisions, Next Steps, Critical Context, and read/modified file lists. On overflow: compact once, then retry (`docs/compaction.md`). |
| Manual compaction | 1.0 | `/compact [instructions]` and `_gobble/compact`. Emits `usage_update`. |
| Thinking levels | 1.0 | `off`, `minimal`, `low`, `medium`, `high`, `xhigh`, `max`, with a per-model map and budgets (1024, 2048, 8192, 16384). Exposed as ACP config option category `thought_level`. |
| Branch summaries | 1.x | Summarise an abandoned path when navigating the tree (`compaction/branch-summarization.ts`). |
| Context edits | 1.x | `context_edit` entries omit or replace an earlier entry's model context. `_gobble/context_edit`. |
| Prompt-cache warming | 1.x | Refresh at 90% of the TTL when the expected saving is at least $0.05. Recorded as `usage{kind:"cache_warm"}` (`core/cache-warmer.ts`). |
| Provider server tools | 1.x | Pass through provider-hosted tools (web search, code execution) where the adapter's SDK exposes them, enabled per model in settings. |

#### Tools (`tool/builtin`, `tool/toolsearch`)

| Tool | Tier | Behaviour |
|---|---|---|
| `read` | 1.0 | `{path, offset?, limit?}`. Head truncation at 2000 lines or 50 KB, with continuation hints. Images (png, jpeg, gif, webp, bmp) are returned as image content and auto-resized to 2000×2000 and 4.5 MB of base64, keeping the smaller of PNG and JPEG. EXIF orientation is applied. A text note replaces the image for text-only models. Pure Go (`image/*`, `golang.org/x/image`). This decides report D8. *(2026-11-20, [0036-PLAN-adopt-go-llmprovider-sdk-new-capabilities.md](0036-PLAN-adopt-go-llmprovider-sdk-new-capabilities.md) P7: built. EXIF orientation is applied, then the result is at most 2000×2000 and 4.5 MB of base64, the smaller of PNG and JPEG. `golang.org/x/image/draw` has no Lanczos, so the scale is CatmullRom. An animated GIF sends its first frame. BMP, GIF and WebP are sent as PNG or JPEG. A text-only model gets the note and the file is not decoded. `images.autoResize` off sends an image unchanged when its base64 is under 4.5 MB, and the size note when it is not.)* |
| `write` | 1.0 | `{path, content}`. Creates parent directories. Goes through the client's `fs/write_text_file` when advertised. |
| `edit` | 1.0 | `{path, edits:[{oldText,newText}]}` multi-edit. Each `oldText` must be unique in the original, and edits must not overlap. Preserves BOM and CRLF. Falls back to fuzzy matching (NFKC, trailing whitespace, smart quotes, dashes, special spaces). Returns ACP `diff` content (`tools/edit.ts`, `edit-diff.ts`). |
| `bash` | 1.0 | `{command, timeout?, background?}`. Tail truncation at 2000 lines or 50 KB, with the full output in `gobble-bash-<id>.log`. The child runs in its own process group, and the whole tree is killed on cancel. Honours `shellPath` and `shellCommandPrefix`. Children see the 0003 environment markers. Uses a client terminal when that is advertised and enabled. |
| `powershell` | 1.0 (windows) | Same contract as `bash`, with a UTF-8 prefix. |
| `grep` | 1.0 | `{pattern, path?, glob?, ignoreCase?, literal?, context?, limit?=100}`. Pure Go: `regexp`, a gitignore-aware walk, and `doublestar` globs. Lines are capped at 500 characters. No ripgrep download. This decides report D13. *(2026-10-08, the owner's decision 2 of 0005-PLAN's entry "F1c made executable": globs are gobble's in-house engine in `internal/fsx`, shared with the gitignore matcher, with `{a,b}` added; `doublestar` is not required.)* |
| `find` | 1.0 | `{pattern, path?, limit?=1000}`. Pure Go, includes hidden files, respects `.gitignore`, and skips `.git` and `node_modules`. |
| `ls` | 1.0 | ~~`{path?, limit?=500}`. Sorted, with a `/` suffix on directories.~~ *(2026-10-08: replaced by `tree`; `read` lists one directory. See the amendment "native tools".)* |
| `tool_search` | 1.0 | BM25 over names, descriptions, and schema properties. Loaded tools are recorded in the transcript so they survive resume and fork (`extensions/tool-search/tool.ts`). *(2026-10-08, 0012-MADR D9, D11: ranked by an in-house BM25 in `tool/toolsearch`; found tools load with their families, and loads are append-only.)* |
| `todo` | 1.0 | `{todos:[{content,status,priority}]}`. Published as ACP `plan` updates and persisted as `custom{gobble.todo}`. `/todos`. Pi has this only as an example. |
| `task` (subagents) | 1.x | `{agent, prompt, description}`. Runs a child gobble session in-process through ACP, linked by `parentSession`. Progress is relayed as `tool_call_update`. Batches may run in parallel. Depth limit 1 by default. Agents are `agents/*.md` (frontmatter `name`, `description`, `model`, `thinking`, `tools`, `mode`; the body is the system prompt). Pi has this only as an example. *(2026-11-29: built as the `minion` tool, [0076-MADR](0076-MADR-minion-sub-agents-on-any-model-over-in-process-acp.md) O1 and O5.)* |
| `web_fetch` | 1.x | `{url, format: markdown|text|html, maxBytes?}`. HTML is converted to Markdown. Open-world: asks by default. |
| Background jobs | 1.x | `bash{background:true}` returns a job id. `job_output{id, since?}` and `job_kill{id}`. Jobs die when the session closes. Enables `/ps` and `/stop`. Pi has no equivalent. |
| MCP resource tools | 1.0 | `list_mcp_resources`, `list_mcp_resource_templates`, `read_mcp_resource` (`docs/mcp.md`). |
| Exposure modes | 1.0 | `direct`, `deferred` (loaded by `tool_search`), `hidden`. The Pi values `codemode` and `codemode-deferred` are accepted only when `exp/codemode` is enabled; otherwise they are read as `deferred`, with a warning. |
| Per-file mutation queue | 1.0 | Writes to the same real path are serialised; different files still run in parallel (`file-mutation-queue.ts`). |
| Workspace confinement | 1.0 | File tools open paths through `os.Root` over `cwd` plus ACP `additionalDirectories`. A path outside those roots requires a permission decision. |

#### Sessions (`session`, `session/jsonl`)

| Capability | Tier | Behaviour |
|---|---|---|
| JSONL v3 read and write | 1.0 | Every Pi entry type is supported: `message`, `model_change`, `thinking_level_change`, `usage`, `compaction`, `context_edit`, `branch_summary`, `custom`, `custom_message`, `label`, `session_info`. v1 and v2 files migrate when loaded. gobble-only data is stored as `custom{gobble.*}`, so the files stay valid v3. Unknown fields round-trip. This decides report D5 for sessions. |
| ACP session methods | 1.0 | `session/list`, `session/load`, `session/resume`, `session/close`. `session_info_update` carries names and titles. |
| Names, fork, clone | 1.0 | `/name`, `/fork [entry]`, `/clone`, and the matching `_gobble/*` methods. |
| Tree navigation and labels | 1.x | `/tree` prints the tree. `/tree <id>` moves the leaf, with a branch summary. `/label`. The TUI has a tree navigator. |
| Automatic titles | 1.x | After the first turn, a cheap model call sets `session_info.name` when it is empty. *(2026-10-18: brought into F5 by 0005-PLAN F5-5, the owner's split of F5 of 2026-10-16: at the first prompt, in the background, only with `smallModel` set.)* |
| Pi import | 1.x | `gobble session list --pi` and `gobble session import`, through the 0003 bridge. |
| Export | 1.x | `gobble session export --format jsonl|md|html` and `/export`. The HTML is self-contained, rendered server-side with a Go Markdown renderer, and needs no JavaScript. |
| Share | 1.x | `/share` through `gh gist create` when `gh` is present. There is no hosted gateway. |
| Archive and delete | 1.x | `/archive` hides a session from lists (`custom{gobble.archived}`). `/delete` removes the session file after an ACP permission request. `_gobble/delete`. The unstable ACP `session/delete` is advertised only under `acp.unstable`. *(2026-11-08, 0016-MADR D11: `session/delete` is stable, gated on `sessionCapabilities.delete`, in schema 1.25.0, which gobble speaks through acp-go-sdk2 `v1.34.2`; its unstable-only methods are `session/fork`, `document/*`, `nes/*`, `providers/*` and `mcp/message`.)* |

#### Context and prompts (`prompt`, `skill`, `command`)

| Capability | Tier | Behaviour |
|---|---|---|
| Context files | 1.0 | Per directory the first match wins: `AGENTS.override.md`, `AGENTS.md`, `CLAUDE.md`. Loaded from the config directory, then from `cwd` and each ancestor, with nested git worktrees de-duplicated. No trust is needed. `--no-context-files` disables it (`resource-loader.ts`). |
| `SYSTEM.md` and `APPEND_SYSTEM.md` | 1.0 | Replace or append to the default prompt. The trusted project copy wins over the user copy. |
| Sectioned system prompt | 1.0 | Named sections (`preamble`, `tools`, `rules`, `project_context`, `skills`, `cwd`, custom). ~~Section changes are stored as system-message patches, so the transcript replays exactly (`core/system-prompt.ts`).~~ *(Amendment of 2026-10-10, item 1: a baseline and its patches are kept in `custom{gobble.prompt}` entries, and a patch reaches the model as an appended message.)* |
| Agent Skills | 1.0 | `SKILL.md` frontmatter follows the agentskills.io spec. Discovery order: `.gobble/skills`, config `skills/`, `.agents/skills` from `cwd` up to the repo root, `~/.agents/skills`, then the Pi bridge. Only name, description, and location go into the prompt. `/skill:<name> [args]`. |
| Prompt templates | 1.0 | `prompts/*.md` with `description` and `argument-hint` frontmatter. Substitution supports `$1`, `$@`, `$ARGUMENTS`, `${1:-d}`, `${@:N}`, `${@:N:L}`, with shell-style quoting. Each template is a `/name` command. |
| `@` mentions | 1.0 | ~~`@path` in a prompt becomes an ACP `resource_link` or an embedded resource. Prompt capability `embeddedContext = true`, `image = true`.~~ *(Amendment of 2026-10-10, item 2: the agent expands `@path` in prompt text into a `<file>` block, and accepts embedded resource and `resource_link` blocks. `embeddedContext = true`; `image = false` until `llm` carries images.)* *(2026-11-20, [0036-PLAN-adopt-go-llmprovider-sdk-new-capabilities.md](0036-PLAN-adopt-go-llmprovider-sdk-new-capabilities.md) P7: an image `@path` in the agent's expansion is image content when the session's model takes images, prepared as `read` prepares one, and the text-only note otherwise. The CLI still sends an image `@path` as an ACP image block, [0008-MADR-native-cli-mode.md](0008-MADR-native-cli-mode.md) D4. `promptCapabilities.image` follows the configured default model, recorded on that record's D19 by this plan's P6.)* |
| MCP prompts as commands | 1.x | MCP `prompts/list` entries appear as `/mcp:<server>:<prompt>`. Pi does not do this. |
| Built-in templates | 1.x | `/review` reviews the working-tree diff. `/init` drafts an `AGENTS.md`. The `deep-research` skill uses `task` and `web_fetch`. |

#### Models, providers, auth (`llm`, `llm/provider/*`, `llm/catalog`, `internal/auth`)

| Capability | Tier | Behaviour |
|---|---|---|
| Anthropic Messages | 1.0 | `go-llmprovider-sdk` id `claude` (`llmprovider/providers/claude`). API key. Thinking and caching as that package sends them. |
| OpenAI Responses | 1.0 | SDK id `openai` (`llmprovider/providers/openai`), including the ChatGPT/Codex backend the package already has. API key or that backend's OAuth. *(2026-11-11: "API key or that backend's OAuth" now reads "API key, or the ChatGPT plan sign-in under gobble's own name", by [0052-MADR-finish-the-chatgpt-plan-sign-in-on-the-sdk-engine.md](0052-MADR-finish-the-chatgpt-plan-sign-in-on-the-sdk-engine.md) D7 (F55), accepted that day; the backend's Codex-client OAuth is not offered, by [0051-MADR-sign-in-through-acp-elicitation-on-the-sdk-auth-contract.md](0051-MADR-sign-in-through-acp-elicitation-on-the-sdk-auth-contract.md) D2's policy.)* |
| Google Gemini | 1.0 | SDK id `gemini` (`llmprovider/providers/gemini`, Interactions wire). |
| Grok (xAI) | 1.0 | SDK id `grok` (`llmprovider/providers/grok`, Responses wire). |
| Other named SDK providers | 1.0 as each implements `llmprovider.Provider` | Ids already in the SDK: `opencode-zen`, `opencode-go`, `huggingface`, `kilo`, `together`, `ollama`. On 2026-09-30 those five still use the old `Generate*` API (0015-PLAN S7). gobble does not wrap that old API; each id joins 1.0 when `providers.New` returns it. |
| Stream shape | 1.0 | gobble calls `llmprovider.Stream`. ~~Every moved provider sets `NativeStreaming` to `Unsupported`, so 1.0 ACP `session/update` text chunks are whole-message events synthesised from `Generate`, not token-by-token SSE.~~ A later SDK `Streamer` is picked up with no gobble API change. *(2026-10-11: every provider streams natively from SDK `v1.6.0`, so 1.0 text chunks arrive as the model writes them, through a retry the SDK applies before the first event. Amendment of 2026-10-11, item 3.)* |
| Unnamed OpenAI-compatible endpoints | 1.x | Groq, Cerebras, DeepSeek, OpenRouter, Fireworks, Mistral, LM Studio, llama.cpp server, vLLM. ~~The SDK has no generic Chat Completions constructor (`WithBaseURL` on `openai` would send the Responses wire). These land when the SDK adds a Chat Completions provider that takes a base URL, or adds those ids. gobble does not speak those wires itself.~~ *(2026-11-20, [0036-MADR-adopt-go-llmprovider-sdk-new-capabilities.md](0036-MADR-adopt-go-llmprovider-sdk-new-capabilities.md) D5: a models.json key that is neither a built-in nor a Pi alias, with `baseUrl` and `api` absent or `openai-completions`, is a Chat Completions server, built with `chatcompat` and chosen only when named. Any other unknown `api` is still skipped. `WithBaseURL` on `openai` still sends the Responses wire.)* |
| Bedrock, Vertex, Azure OpenAI | 1.x | Needs SDK support. gobble will not add `anthropic-sdk-go`, `openai-go/v3`, `google.golang.org/genai`, or `aws-sdk-go-v2` to speak them. |
| Subscription OAuth | 1.0 for ChatGPT/Codex through the SDK `openai` backend; ~~1.x for any other provider~~ *(2026-10-10: 1.0 for xAI Grok and Kilo too, through the SDK's flows, each after its terms check; any other, 1.x. Second amendment of this date, item 4.)* *(2026-10-14, the terms checks: ChatGPT stays 1.0, through OpenAI's Sign in with ChatGPT for open-source agents once go-llmprovider-sdk ships it, never Codex's client id; ~~xAI Grok is 1.x~~; Kilo's device login is 1.0. Amendment of 2026-10-14.)* *(2026-10-14, second: xAI Grok is 1.0 again, through the SDK's flows and the Grok CLI's client id, the owner's accepted risk. Second amendment of 2026-10-14.)* | Only for providers whose terms permit third-party clients. Each extra provider is checked and recorded in the PLAN before it lands. |
| go-llmprovider-sdk adapter | 1.0 | The only 1.0 provider implementation, in `llm/provider`. The "once it has a `go.mod` and public streaming" gate is withdrawn: the module exists, `Stream` exists, native per-token streaming does not. |
| Model catalog | 1.0 | Embedded snapshot in Pi's `Model` shape (context window, max tokens, cost tiers, input modalities, reasoning, thinking map, image input limits). `gobble models list|info`. The source is recorded in `NOTICE` if copied. *(2026-10-10: the snapshot is models.dev's, MIT, credited in `NOTICE`; second amendment of this date, item 2.)* |
| Catalog refresh | 1.x | `gobble models refresh` into the cache directory. *(2026-11-25: built by 0072-MADR-keep-a-refreshed-models-dev-copy-on-disk.md, Phase 2: `gobble models refresh [--force]` downloads models.dev's document into `<cache>/model-data/`, and a model call or a models command refreshes it in the background once it is `modelData.refreshHours` old.)* |
| `models.json` | 1.0 | Pi-compatible custom providers and models, with `modelOverrides`. `$ENV`, `${ENV}`, and `!command` values are resolved at request time. |
| Credential store | 1.0 | Precedence: `--api-key`, then ~~keyring (or the 0600 file)~~ *(2026-10-10: a Pi-style `auth.json`, 0600; the keyring is 1.x. Second amendment of this date, item 3.)*, then `models.json`, then environment or ambient credentials. `gobble auth login|logout|status|~~token~~|import --from-pi` *(2026-10-14: no `token`; amendment of 2026-10-14, item 4)*. ACP `authMethods` and `authenticate`/~~`logout`~~. *(2026-10-15, 0016-MADR amendment of 2026-10-15, A2: an `agent` method per provider, a `terminal` method when the client offers one, and no ACP `logout`.)* |

#### MCP (`mcpclient`)

| Capability | Tier | Behaviour |
|---|---|---|
| stdio and Streamable HTTP | 1.0 | Through the official go-sdk. SSE is rejected. Advertises `mcpCapabilities.http = true`, `sse = false`, `acp = false`. |
| `mcp.json` | 1.0 | Pi-compatible schema (`command`, `args`, `env`, `cwd`, `url`, `headers`, `oauth`, `timeout`, `enabled`, `exposure`, `toolExposure` globs) with `${ENV}` and `!command` values. Unioned with `session/new.mcpServers`; the session's names win. *(2026-10-08, 0012-MADR D7: a server with no `exposure` key is deferred.)* |
| Tool naming and output | 1.0 | `mcp__<server>__<tool>`, at most 64 characters, with a hash suffix on overflow. Output over 20 KB is middle-truncated, with the full text in a file. |
| Lifecycle | 1.0 | Start-up waits up to 10 s. HTTP 408, 429, and 5xx are retried twice; tool calls are never retried. `list_changed` is handled, and the server reconnects on its next use. For a stdio server, stop means close stdin, then SIGTERM, then SIGKILL to the process group. Roots are `cwd` plus the additional directories. Progress notifications reset the timeout. |
| OAuth | 1.0 | Discovery, dynamic client registration, PKCE, a loopback callback guarded by `CrossOriginProtection`, and manual paste. Tokens are kept in the secret store. |
| CLI | 1.0 | `gobble mcp add|remove|list|get|login|logout`. `/mcp [status|reconnect]`. *(2026-12-25: `/mcp status` and `/mcp reconnect` are built by 0093-MADR-mcp-reconnect-slash-command.md, the owner's ruling "Build /mcp status too".)* |
| Sampling and elicitation | 1.x | An MCP server's `sampling/createMessage` is served by the session's model after a permission request. Elicitation maps to ACP elicitation when the client advertises it (unstable), otherwise to `session/request_permission`. *(2026-11-08, 0016-MADR D11: ACP elicitation is stable, gated on the client's `elicitation.form` and `elicitation.url`, in schema 1.25.0, which gobble speaks through acp-go-sdk2 `v1.34.2`; its unstable-only methods are `session/fork`, `document/*`, `nes/*`, `providers/*` and `mcp/message`.)* |
| `gobble mcp serve` | 1.x | gobble as an MCP **server**. It exposes `gobble_run` (prompt to final text in a new session) and `gobble_session_prompt`, so any MCP host can delegate to gobble. *(2026-10-08, 0012-MADR D4: it also serves the native file tools, with the same schemas and rules.)* |

#### Clients and modes (`acpserver`, `acpclient`, `internal/cli`, `internal/tui`)

| Capability | Tier | Behaviour |
|---|---|---|
| `gobble acp` | 1.0 | The headless ACP agent, per 0002. |
| Print mode | 1.0 | `gobble -p "…"` or piped stdin. `--output-format text|json|stream-json`. `json` is one final object `{text, stopReason, usage, cost, sessionId}`. `stream-json` writes each ACP `session/update` params object as one JSONL line after a header line. The streaming vocabulary is ACP; there is no private event dialect. In non-interactive mode an `ask` decision resolves to deny unless `--yes` or mode `bypass` is set (Pi's "ask means skip"). *(2026-10-05, owner's decision, 0002-PLAN Phase 2: when `session/prompt` fails, `json` and `stream-json` still write the result object, with `stopReason` `"error"` and an added `error` string, and the process exits 1.)* |
| Enhanced terminal TUI | 1.0 | Selected explicitly. It is not the default, and a TTY with no prompt does not start it. The default is the native terminal CLI. An ACP client over `acpclient`. Core TUI is go-tui-lib on Charm v2. gobble does not reimplement core TUI. Where a core behaviour is not in the library yet, gobble waits rather than copying it. The mode includes, when the library provides them: <br>• streamed Markdown transcript; <br>• collapsible tool cards with diffs; <br>• permission dialog; <br>• model, thinking, and mode pickers; <br>• session picker; <br>• multi-line editor with history; <br>• slash and `@path` completion; <br>• `!cmd` and `!!cmd`; <br>• Esc to interrupt; <br>• steer and follow-up keys; <br>• Ctrl+G for the external editor; <br>• a footer with model, mode, context %, and cost. <br>Help, errors, `--version`, man pages, and completions belong to Kong in the native CLI. |
| TUI themes and keybindings | 1.x | Pi theme JSON and `keybindings.json` with Pi's action ids (`app.*`, `tui.*`) where the action exists. |
| Tree navigator, inline images | 1.x / exp | The tree navigator is 1.x. Kitty and iTerm2 inline images are exp. |
| Pi RPC shim | 1.x | `gobble rpc` speaks Pi's JSONL RPC (`docs/rpc-commands.md`) as an ACP client of an in-process agent. Existing Pi RPC clients work, and there is still one command API (0002's objection to dual protocols was two inventories; the shim is a translator with none of its own). Extension-UI records are out. |
| Shell completions and man pages | 1.0 | Through Kong. |

#### Safety and policy (`permission`, `checkpoint`)

| Capability | Tier | Behaviour |
|---|---|---|
| ACP modes | 1.0 | See the list after this table. |
| Rules | 1.0 | `permissions.allow`, `ask`, and `deny` patterns such as `bash(git status*)`, `edit(src/**)`, `mcp__github__*`, `web_fetch(domain:example.com)`. Deny beats ask, and ask beats allow. Defaults come from each tool's `readOnlyHint` and `destructiveHint`. *(2026-10-19, the owner's choice, 0005-PLAN "F6 re-made as five sub-phases": one ordered list, `permissions.rules`, of `allow`, `ask` and `deny` entries, the last match winning (choice 6), in place of three lists ranked by severity; gobble's limits apply after the rules.)* *(2026-10-19, the owner's choices, 0005-PLAN "F6-2 made executable", proposed: a pattern matches by the kind of tool, each path a file tool names relative to the project root through gobble's git-style globs, a shell tool's whole command, any other tool's name; an MCP tool asks by default whatever its hints say, so its `readOnlyHint` sets no default.)* *(2026-10-19, 0005-PLAN F6-2a, built: `permissions.rules` from the global file, a trusted project's and `--set`, joined in that order, each rule with its file and line; every call reaches the rules, a read-only built-in tool's among them, so a deny reaches a read; a path outside the workspace is an `external_directory` rule's, asking by default; a tool denied whole is hidden from the model and `tool_search`; each decision is logged with its rule and source; print mode's `--yes` allows once what a rule or the default asks.)* |
| Permission requests | 1.0 | ACP `session/request_permission` with `allow_once`, `allow_always`, `reject_once`, `reject_always`. `allow_always` writes a rule. `/permissions` lists and edits rules. *(2026-10-19, the owner's choice, 0005-PLAN "F6 re-made as five sub-phases": `allow_always` and `reject_always` are each offered in three scopes, this session, this project (kept in gobble's config directory) and everywhere (the global `settings.yaml`), and the person picks one.)* *(2026-10-19, 0005-PLAN F6-2b, built: eight options, `allow_once`, `allow_session`, `allow_project`, `allow_always` and the four rejects, each scope's rule matching the call's paths or command exactly; "once" alone when a limit asked, for a repeated call, or when a glob in the call keeps any rule from matching it alone; the project's answers in the config directory's `permissions.json`, applying trusted or not; everywhere's appended to the global `settings.yaml`; a reject's reason in the answer's `_meta.gobble.feedback`; the deciding rule in the question's `_meta.gobble.rule`; `/permissions` lists, removes and adds.)* |
| Project trust | 1.0 | Pi's order: flag, then hook, then the saved decision in `trust.json`, then `defaultProjectTrust`. `gobble trust|untrust`, `/trust`. Protects `.gobble/*` and the project `.agents/skills`. *(2026-10-19, 0005-PLAN F6-1, built: one decision a session for its project root, the root and its parents looked up in `trust.json` with the nearest winning (Pi); a project with nothing that needs trust is trusted; no decision is saved for home or a filesystem root (grok-build); only the line view can ask, and `ask` elsewhere is untrusted.)* |
| Protected paths | 1.0 | Built-in `deny` rules for `.git/**`, the gobble secret store, and `~/.ssh/**`. *(2026-10-19, the owner's choice, 0005-PLAN "F6-2 made executable", proposed: they deny writes, and reads there are rules like any other.)* *(2026-10-19, 0005-PLAN F6-2a, built: a write, edit, move, delete, copy or mkdir under any `.git`, under `~/.ssh`, or to the config directory's `auth.json`, `trust.json` or `permissions.json` is refused whatever the rules say; one to the config directory, a project's `.gobble/` or `.agents/skills/`, or any `AGENTS.md`, and every delete, is a question marked `_meta.gobble.limit` that `--yes` does not answer, unless a rule denies it.)* |
| Checkpoints | 1.x | See the paragraph after this table. `/undo`, `/redo`, and `/diff [turn]` then execute natively (Pi's `git-checkpoint.ts` idea, made exact). |
| OS sandbox for bash | exp | `exp/sandbox`: macOS Seatbelt profile, Linux Landlock. Opt-in. |

ACP modes:

* `default`: read-only tools allowed; edits and bash ask.
* `accept-edits`: edits allowed; bash asks.
* `plan`: read-only. Leaving plan mode goes through `request_permission`
  carrying the plan.
* `bypass`: no prompts, which is Pi's behaviour. It is advertised only
  when `permissions.allowBypass` is set.

A `current_mode_update` is emitted on every change.

*(2026-10-19, 0005-PLAN F6-4, built: the four modes, ids `default`, `accept-edits`, `plan` and `bypass`; accept-edits
allows `write`, `edit`, `move`, `copy` and `mkdir` where no rule of the user's decides, by the owner's choice of
2026-10-19, a delete, bash and an outside path still asking; bypass answers every question but gobble's limits', by the
owner's choice of the same day, a deny still refusing; plan's read-only ceiling over every rule; the mode not saved in
the session file; `--mode <id>` for a run's sessions.)*

Checkpoints:

* Before each mutating batch, the file contents that `edit` and `write`
  will change are journaled, which is exact.
* When the workspace is a git repository and `git` is on PATH, a
  shadow-index snapshot also covers changes made by bash. It uses its own
  `GIT_INDEX_FILE` and refs under the data directory, and it never touches
  the user's index, stash, or refs.

#### Extensibility (`hook`, packages, report D2/D7)

| Capability | Tier | Behaviour |
|---|---|---|
| Exec hooks | 1.0 | Configured under `hooks` in settings, and from project settings only when trusted. Each hook is `{event, match?, command[], timeout}`. The event is sent as JSON on stdin and a JSON outcome is read from stdout. Exit code 2 blocks, with stderr as the reason. Event names reuse Pi's: `session_start`, `session_shutdown`, `input`, `before_agent_start`, `tool_call`, `tool_result`, `session_before_compact`, `session_compact`, `turn_end`, `agent_settled`, `model_select`. |
| Go hooks | 1.0 | The same events as a `hook.Hook` passed to `gobble.New`, which gives embedders Pi's extension power in Go. `before_provider_request` is Go-only. |
| Packages | 1.x | `gobble pkg install|remove|list|update`. Sources are `git:<url>[@ref]`, a local path, or `https://…tar.gz#sha256=…`. A package bundles skills, prompts, agents, themes, hooks, an `mcp.json` fragment, and a `models.json` fragment, described by `gobble-package.json`. Pi packages with a `package.json` `pi` manifest load their skills, prompts, and themes; their TypeScript `extensions` are listed and skipped, with a warning. `packages.lock.json` pins the commit and sha256. Project packages need trust. This decides report D7. |
| OCI package source | exp | `oci://` through an ORAS-style client. |
| WASM tool plugins | exp | `exp/wasmtool`: WASI modules as tools under wazero, with no host filesystem unless granted. |
| Codemode | exp | `exp/codemode`: Pi's contract (`tools.*`, `text()`, `store/load`, `// @options:`) on `quickjs-wasi` under wazero, which is pure Go with CGO off. This decides report D3. |
| External ACP agents as subagents | exp | An `agents/*.md` entry with `acp: {command: […]}` makes `task` run another ACP agent binary as the child. gobble is then an ACP client too. |
| Virtual models and routing | exp | A setting-driven router maps a (model, thinking) pair to a physical model per request (`docs/virtual-models.md`). |

#### Observability and operations (`telemetry`, `internal/cli`)

| Capability | Tier | Behaviour |
|---|---|---|
| Structured logs | 1.0 | `slog` rolling files in the state directory, with redaction. `--log-level`. |
| Usage ledger | 1.0 | Every provider call is appended to `data/usage/*.jsonl` with provider, model, tokens, cost, and session. `/usage` shows the session and today. `gobble usage [--since] [--by model|provider|day]`. |
| OpenTelemetry | 1.x | GenAI semantic-convention spans (`invoke_agent`, `chat`, `execute_tool`) and token and duration metrics, exported over OTLP from the standard `OTEL_*` variables. Off by default. |
| Flight recorder | 1.x | `runtime/trace.FlightRecorder` ring. `gobble debug trace` and slow-turn automatic dumps. |
| `gobble doctor` | 1.0 | Checks directories, settings against the schema, provider credentials (a models list call), MCP start-up, `git` and shell presence, bridge sources, and terminal capabilities. `--json` output. |
| `/bug` | 1.x | A redacted diagnostic bundle (version, settings with secrets removed, the last N log lines, the session file on request). |
| No phone-home | 1.0 | gobble has no install telemetry, analytics, device id, or tracking id. Pi's `enableInstallTelemetry`, `enableAnalytics`, `trackingId`, and `deviceId` are ~~dropped on `config import`~~ never read: there is no `config import` *(2026-10-12, 0018-MADR D13)*. |

#### Distribution (report D9)

| Capability | Tier | Behaviour |
|---|---|---|
| GitHub releases | 1.0 | Six **raw binaries** named `gobble-<goos>-<goarch>[.exe]`, `SHA256SUMS`, SPDX SBOM extra asset, and provenance attestations, published by go-selfupdate-lib's reusable workflow (0004-PLAN Phase 4). Strict `vMAJOR.MINOR.PATCH` tags only. *(2026-10-13, 0019-MADR D12: five, since darwin/amd64 is not a target, by 0004-MADR's amendment of 2026-10-07.)* |
| `go install` | 1.0 | `go install github.com/maccavelli/gobble-cli/cmd/gobble@latest`. |
| Self-update | 1.0 | `gobble update [--check]` through `github.com/maccavelli/go-selfupdate-lib/selfupdate` at `v1.5.0` or later. gobble does not reimplement self-update. Product `gobble`. `Request.CheckOnly` for `--check`. `NewStandaloneInstaller`, `NewExactAssetSelector` for the six platforms *(five since 2026-10-07: darwin/amd64 is not a target, 0004-MADR amendment of that date)*, `NewGitHubSource` with the 0003-MADR User-Agent, `NewTextReporter` on stderr, `NewTerminalConfirmer`, `ExitCode` mapped to process status (0 current/declined/applied, 10 update available, 1 error). `--force` is `Request.Force`; `--yes` is `Request.Yes`. *(2026-11-09, [0048-MADR](0048-MADR-gobble-update-command.md) D8: superseded; built by [0048-PLAN](0048-PLAN-gobble-update-command.md), which composes `selfupdate.New` from the embedded release spec and takes the exact tag as `--release`.)* |
| Homebrew tap, container image | 1.x | A tap formula, and a `ko`-built distroless image for CI agents. |
| magic-cli-remote `KnownGoodVersion` | 1.0 | Published in the release notes for the companion Spec. |

### CLI surface

```
gobble [prompt…]                      native terminal CLI, the default; print mode with -p or piped stdin
gobble acp                            ACP agent on stdio
gobble rpc                            Pi JSONL RPC shim (1.x)
gobble session list|show|export|import|fork|rm|prune
gobble mcp add|remove|list|get|login|logout|serve
gobble auth login|logout|status|token|import
gobble models list|info|refresh
gobble config get|set|edit|path|validate|schema|import
gobble skills list|show|new
gobble prompts list
gobble agents list|show
gobble pkg install|remove|list|update          (1.x)
gobble tools list
gobble trust | untrust
gobble usage
gobble doctor
gobble update
gobble version
gobble debug trace                              (1.x)
gobble completion bash|zsh|fish|powershell
```

*(2026-10-12, [0018-MADR-configuration-surface.md](0018-MADR-configuration-surface.md) D12: `gobble config` also gains `unset`, `init` and `update`, for the YAML `settings.yaml` and its template, and `import` is dropped, by the owner (D13).)*

Global flags: `--model`, `--thinking`, `--mode`, `--cwd`, `--continue`,
`--resume <id>`, `--fork <id>`, `--tools`, `--no-context-files`,
`--no-skills`, `--no-pi-bridge`, `--approve`/`--no-approve` (project
trust), `--yes`, `--output-format`, `--api-key`, `--log-level`.
*(2026-10-10: `--api-key` takes `-`, reading the key from stdin; a literal is refused. Second amendment of this date, item 5.)*

### Slash commands over ACP

Advertised in `available_commands_update` only once the handler lands.
The rule from 0002 still applies: advertisement is a subset of the
handlers, and a test enforces it.

| Command | Tier |
|---|---|
| `/help`, `/compact [instr]`, `/usage`, `/context`, `/session`, `/status`, `/model [id]`, `/thinking [level]`, `/mode [id]`, `/plan`, `/name [name]`, `/fork [entry]`, `/clone`, `/todos`, `/mcp [status\|reconnect]` *(2026-12-25: built by 0093-MADR-mcp-reconnect-slash-command.md)*, `/permissions`, `/trust`, `/reload`, `/skill:<name>`, template commands | 1.0 |
| `/tree [id]`, `/label`, `/undo`, `/redo`, `/diff [turn]`, `/ps`, `/stop [job]`, `/review`, `/init`, `/agents`, `/export [path]`, `/share`, `/archive`, `/delete`, `/mcp:<server>:<prompt>` | 1.x |
| TUI only, never advertised: `/settings`, `/hotkeys`, `/quit`, `/copy`, `/new`, `/resume`, `/login`, `/logout`, `/theme`, `/changelog`, `/editor` *(2026-10-20, 0025-MADR D6: `/login` and `/logout` are the line session's own commands too, never advertised to ACP clients, which keep the terminal auth methods)* | 1.0 (TUI) |

### Companion `command.Table` target (magic-cli-remote `IDPi`)

This table supersedes the table in 0002-MADR's More Information as the
**target**. A row may be registered in magic-cli-remote only in the gobble
release whose `available_commands_update` contains the command. Until then
the 0002 row applies.

| Canonical | Kind | Mechanism | Tier |
|---|---|---|---|
| `help` | KindDaemon | daemon | — |
| `plan` | KindMode `plan` | `session/set_mode` | 1.0 |
| `mode` | KindMode | `session/set_mode` | 1.0 |
| `permissions` | KindNative | `/permissions` | 1.0 |
| `reviewer`, `approve` | KindNone | no separate reviewer or guardian | — |
| `model` | KindNative | `/model id`; becomes KindOp once the Spec routes `OpSetModel` through `session/set_config_option` | 1.0 |
| `thinking` | KindNative | `/thinking level`; becomes KindOp on the same condition | 1.0 |
| `context` | KindOp OpContext | last `usage_update` | 1.0 |
| `status` | KindNative | `/status` | 1.0 |
| `usage` | KindNative | `/usage` | 1.0 |
| `compact` | KindNative, then KindOp once the Compact hook exists | `/compact`, `_gobble/compact` | 1.0 |
| `clear`, `new`, `sessions` | KindDaemon | daemon | — |
| `goal`, `workflow`, `loop`, `fast`, `personality` | KindNone | no v1 equivalent | — |
| `deep-research` | KindNative | built-in skill through `/skill:deep-research` | 1.x |
| `review` | KindNative | `/review` | 1.x |
| `fork` | KindNative | `/fork` | 1.0 |
| `archive`, `delete` | KindNative | `/archive`, `/delete` | 1.x |
| `ps`, `stop` | KindNative | background jobs | 1.x |
| `diff`, `undo`, `redo` | KindNative | checkpoints | 1.x |

At full 1.x, 19 of the 30 canonical names execute natively or through a
mode or op. The other 11 are daemon-owned (4) or honestly `KindNone` (7).

### Out of the v1 line

TypeScript/jiti extensions and any JavaScript extension host; Pi's
TypeScript SDK and browser `pi-ai`; Chord, `pi-durable`, the Pico harness,
`pi-protocol` CBOR, `pi-server`, and `pi-client` (report D12); the
mcremote/mcrelay WebSocket; `_x.ai/*`; installing npm packages; the
Radius share gateway; install telemetry and analytics; the Codex
WebSocket transport; image-generation and classifier model types; Pi's
RPC extension-UI subprotocol; the special-purpose `/llama` command (the
compatible provider covers llama.cpp servers).

### Consequences

* Good, because nearly every Pi capability is in the v1 line. So are the
  ones Pi left to examples (subagents, todo, plan mode, checkpoints,
  permission gating), which become first-class and tested.
* Good, because magic-cli-remote gains 11 more canonical commands that
  execute natively (`/permissions`, `/status`, `/review`, `/archive`,
  `/delete`, `/ps`, `/stop`, `/diff`, `/undo`, `/redo`, `/deep-research`)
  compared with 0002's table, where 8 of the 30 names executed in the
  agent.
* Good, because every extensibility path is an open standard (MCP, Agent
  Skills, `AGENTS.md`, exec hooks over JSON on stdio, ACP) or a Go
  interface. Pi users' data assets carry over. Their TypeScript does not,
  and gobble says so.
* Good, because the tiers make `v1.0.0` a finite checklist, while 1.x
  items need no new decision to land.
* Neutral, because the TUI returns to v1 (0002 had excluded it). The
  import-boundary rules in 0004 keep Charm out of the agent core, and the
  TUI remains an ACP client.
* Neutral, because gobble adds permission prompts that Pi never had. Pi-like
  behaviour is one setting away (`bypass`). Remote users get approvals on
  the phone through ACP.
* Bad, because the scope is large. The 1.0 gate alone includes a TUI,
  four provider adapters, MCP with OAuth, and full session v3. Calendar
  time is long even with the tiers.
* Bad, because Pi parity details (the fuzzy edit, template quoting,
  compaction cut points) need golden tests against Pi's behaviour. Those
  tests have not been written, and some edge cases will differ until they
  are.

### Confirmation

* Each 1.0 row has at least one test named in
  [0005-PLAN-v1-feature-scope.md](0005-PLAN-v1-feature-scope.md). The
  release-gate phase lists them all and records their results.
* The advertisement-is-a-subset-of-handlers test (0002 Phase 6) runs
  against the final 1.0 command list.
* A Pi-fixture suite runs gobble against Pi's documented behaviour:
  * session v3 samples from `docs/session-format.md` round-trip;
  * template substitution cases from `docs/prompt-templates.md`;
  * edit uniqueness, overlap, and fuzzy cases;
  * truncation boundaries at 2000 lines, 50 KB, and 500 characters.
* A Pi-user smoke test: with a fake `~/.pi/agent` holding one skill, one
  template, one MCP server, and one session, `gobble` lists the skill, runs
  the template, connects the server, and imports the session. The
  `~/.pi` tree's hash is unchanged.
* `go list ./exp/...` packages are unreachable from stable and beta
  packages (0004 archtest rule 7).

## Pros and Cons of the Options

### Tiered v1 line: a `1.0` gate, a `1.x` train, `exp/`, and an explicit out list

* Good, because it satisfies "as much as possible" without an unshippable
  gate.
* Good, because each tier has a concrete meaning a reviewer can check.
* Bad, because 1.x items can linger. Mitigation: each has a PLAN phase and
  a status.

### Keep 0002's narrow v1; everything else is v2

* Good, because it gives the fastest `v1.0.0`.
* Bad, because it contradicts the owner's instruction.
* Bad, because v2 of a Go module means a new import path. Pushing features
  past v1 costs embedders an import migration, whereas minor releases
  inside v1 cost nothing.

### Everything in scope must pass the `v1.0.0` gate (no tiers)

* Good, because it is simple to state.
* Bad, because one slow item (codemode, WASM plugins, OAuth for a
  particular provider) would block every other feature's release.

### Full Pi parity including TypeScript extensions through an embedded JS runtime

Use goja or QuickJS under wazero to host jiti-style extensions against a
re-created `ExtensionAPI`.

* Good, because Pi's extension gallery would run.
* Bad, because the extension API imports `pi-tui`, `pi-ai`, and
  `typebox`, and receives Node's full permissions. Re-creating that
  surface in a JS host inside Go is the "JS host written in Go" that
  0001-REPORT F1 warns against.
* Bad, because it would take the calendar the tiers above spend on
  features.

## More Information

* Decides report D1 (the v1 line is the shipping `gobble` a user runs, plus
  a Go SDK), D2, D3 (exp), D5, D6, D7, D8, D9 (distribution), D12 (out),
  and D13. D4, D10, D14, D15, and D16 are in 0004-MADR. D11, D17, and D18
  are in 0003-MADR.
* Amends [0002-MADR-cli-acp-headless-mcp-v1.md](0002-MADR-cli-acp-headless-mcp-v1.md):
  its "What v1 is not" list and its companion table are superseded by this
  record. Its ACP-as-command-API decision stands.
* Implemented by [0005-PLAN-v1-feature-scope.md](0005-PLAN-v1-feature-scope.md),
  after 0004-PLAN and 0002-PLAN.

### Amendment (2026-09-30): shared libraries as they exist

Still `proposed`. Follows 0004-MADR's amendment of this date.

* The go-llmprovider-sdk adapter moves from 1.x to **1.0** and is the
  only 1.0 provider implementation. Official vendor LLM SDKs are out of
  1.0. The unnamed OpenAI-compatible long tail, and Bedrock / Vertex /
  Azure, stay **1.x** because the SDK does not speak them today.
* Grok (xAI) is 1.0 through the SDK's `grok` id, not through a gobble
  compat preset.
* ChatGPT/Codex subscription auth is 1.0 through the SDK `openai`
  backend; other subscription OAuth stays 1.x.
* `gobble update` uses `go-core-lib/selfupdate` `v1.1.0`, not
  `mcplib/selfupdate`. Release assets are raw binaries, not archives.
* Pi sources (at `312184edb`, under `packages/`):
  * tools: `coding-agent/src/core/tools/*.ts`, `truncate.ts`,
    `file-mutation-queue.ts`, `utils/image-resize-core.ts`;
  * agent loop: `agent/src/agent.ts`, `agent/src/types.ts`;
  * compaction and retry: `coding-agent/docs/compaction.md`,
    `ai/src/utils/retry.ts`;
  * sessions: `coding-agent/docs/session-format.md`;
  * settings: `coding-agent/src/core/settings-manager.ts`;
  * context and skills: `resource-loader.ts`, `core/system-prompt.ts`,
    `docs/skills.md`, `docs/prompt-templates.md`;
  * MCP: `mcp/src/`, `coding-agent/docs/mcp.md`;
  * providers: `ai/src/types.ts`, `docs/models.md`;
  * extensions: `core/extensions/types.ts`, `docs/extensions.md`;
  * RPC: `docs/rpc.md`, `docs/rpc-commands.md`;
  * example extensions: `coding-agent/examples/extensions/`;
  * cache warming: `core/cache-warmer.ts`;
  * trust: `core/project-trust.ts`, `docs/security.md`.

### Amendment (2026-10-01): native agent of magic-cli-remote

Still `proposed`. Follows the fourth amendment of
[0002-MADR-cli-acp-headless-mcp-v1.md](0002-MADR-cli-acp-headless-mcp-v1.md).

The capability inventory and slash-command tiers in this record stand.
The companion `command.Table` above remains the **target**. How an
`IDPi` Spec reaches those rows is now specified in 0002: `KindNative`
until `acpagent.Spec` parameterizes Compact / Fork / Rename / Usage /
SetModel / SetThinking / Undo; then `KindOp` against `_gobble/…` and
`session/set_config_option`. Grok vendor methods stay grok's.

Pi HEAD is still `312184edb` and still has no ACP. Plan mode,
permissions, todo, subagents, and checkpoints remain first-class Go
work in this inventory (Pi ships them only as example extensions).
Retry classification stays typed errors. Background jobs (`/ps`,
`/stop`) remain a 1.x addition; Pi bash has no `background` field.

Subagent progress stays `tool_call_update` on the parent session:
acpagent drops child-session ids on the same ACP connection
(magic-cli-remote MADR 0051 D6). *(2026-11-29: still so for a client without `subagents`; one that advertises it gets ACP child sessions, 0076-MADR O12.)*

### Amendment (2026-10-01, second): cross-repository assessment against code

Still `proposed`. Evidence was read in code:

* Pi at `312184edb` (paths under `packages/`);
* go-llmprovider-sdk at `940fee0`;
* go-core-lib at `v1.2.0`;
* magic-cli-remote at `772c041e`.

The tier model and the honest-advertisement rule are unchanged. Rows below either correct a fact or change a row's tier or behaviour. Each change is marked **(changed)**.

#### Pi facts corrected

| Row | Was | Pi's code says |
|---|---|---|
| Retry | "Honours `Retry-After`" as Pi behaviour | Pi's agent-level retry (`coding-agent/src/core/agent-session.ts:3664-3700`) is pure exponential back-off. Only `ai/src/utils/provider-retry.ts:23-63` reads `retry-after`, and it fails fast over 60 s. gobble honours `Retry-After` by design, not for parity. The schedule (3 retries, 2 s base, 60 s cap) is Pi's. |
| Auto-compaction | Summary sections "Goal, Constraints, Progress, Decisions, Next Steps, Critical Context" | Goal; Constraints & Preferences; Progress (Done / In Progress / Blocked); Key Decisions; Next Steps; Critical Context; then `<read-files>` and `<modified-files>` blocks. Branch summaries stop after Next Steps (`coding-agent/docs/compaction.md:236-273`). Tool results are cut to 2000 characters when serialised for the summary. |
| Context files | `AGENTS.override.md`, `AGENTS.md`, `CLAUDE.md` | Also `AGENTS.MD` and `CLAUDE.MD` (`core/resource-loader.ts:185`). |
| Sectioned system prompt | `preamble`, `tools`, `rules`, `project_context`, `skills`, `cwd`, custom | Also `docs` and `addendum`. `APPEND_SYSTEM.md` goes into `addendum`. Names match `^[a-z][a-z0-9_-]*$` (`core/system-prompt.ts:144-172`). |
| Prompt templates | the grammar list | Also `${@:-default}`. A template without `description` uses its first non-empty line. |
| Exposure modes | Pi values `codemode`, `codemode-deferred` | Pi's tool exposure set is `direct, model-only, codemode, deferred, hidden` (`core/extensions/types.ts:509`). Pi's **default MCP exposure is `codemode`** (`extensions/mcp/config.ts:109`), with a top-level `autoEnableCodemode`. **(changed)** gobble accepts `model-only` as `direct`. A bridged Pi server with no `exposure` key is `deferred` in gobble, and gobble then activates `tool_search` automatically (Pi warns instead). |
| `grep`, `find` | (Pi implementation not stated) | Pi spawns ripgrep (`rg --json --hidden`) and fd (`--glob --hidden --no-require-git`), auto-downloaded into `<agent>/bin` (`utils/tools-manager.ts:22-60`). gobble stays pure Go. Two differences are documented and tested: Pi's patterns are Rust-regex syntax and gobble's are RE2; and "skips `node_modules`" holds in Pi only through `.gitignore`. 0001-REPORT F12 ("application code plus `ignore`/`minimatch`") is wrong. |
| Default active tools | not stated | Pi activates `read, bash, edit, write`; grep, find and ls are off (`settings-manager.ts:213`; `cli/args.ts:455-457`), because they need the rg/fd download. **(changed)** gobble activates `read, bash, edit, write, grep, find, ls`, which are pure Go and need no download. `tool_search` is active when any tool is deferred. `defaultTools` patches apply as in Pi. |
| `task` frontmatter | `name, description, model, thinking, tools, mode` | Pi's example reads `name, description, tools, model`, has single / parallel / chain modes (at most 8 tasks, concurrency 4), and spawns `pi --mode json -p --no-session`. `thinking`, `mode` and the depth limit are gobble additions. |
| Provider server tools | presented beside Pi features | Pi's `Tool` type is function-only. This row is a gobble invention, and stays 1.x behind SDK support. |
| Context paragraph | "Its docs say so" (permission prompts, background jobs, undo) | Pi's docs state only the permission point (`coding-agent/README.md:42`, `docs/security.md:3`). The other two are true in code. |
| Model catalog | "Pi's generated catalog under MIT" (0005-PLAN F4.6) | `ai/src/providers/data/` is gitignored and absent at `312184edb`. It is generated from models.dev and OpenRouter. The snapshot's provenance is those sources, whose terms F4.6 must check. It is not Pi's MIT tree. |
| Subscription OAuth | (Pi flows not listed) | Pi has 9 flows (`ai/src/auth/oauth/load.ts:14-24`): Anthropic, OpenAI ChatGPT, OpenAI Codex, GitHub Copilot, OpenRouter, Kimi, Meta, xAI, Radius. Pi's Anthropic OAuth presents as Claude Code. That is the "terms" problem the row names. |
| Out list | "the Radius share gateway" | Radius is a model-routing **gateway provider** (the `pi-messages` API with OAuth). It also does share, `/bug` upload and an experimental session relay. All of it stays out. |
| TUI-only commands | includes `/theme`, `/editor` | Neither is a Pi command: Pi picks themes in `/settings` and opens the editor with Ctrl+G. They stay as gobble TUI commands. Pi's `/scoped-models` is added at **1.x (TUI)**. |
| Package count (0001-REPORT) | "fourteen packages plus a SQLite session backend" | 13 packages plus `session-backends/sqlite-node`. That backend serves harness format 4, which the shipping v3 `SessionManager` cannot use. |

Further 0001-REPORT errata are kept here rather than in the report, which records 2026-09-29's observation:

* F8's OAuth list: there is no Google OAuth.
* F8's wire-API list omits `azure-openai-responses`.
* F5's native clipboard: file paths are darwin-only; modifier state is darwin and win32 only.
* F7 "Node SEA": no build script was found; unverified.
* F12's built-in extensions are four: `llama.cpp`, `codemode`, `tool-search`, `mcp`.
* The `Settings` interface has no keybindings or MCP keys; those are separate files.

#### Sessions **(changed)**

* **Malformed lines are skipped with a diagnostic**, as in Pi (`session-manager.ts:355-370`). They do not fail the load.
  * A file whose header is unreadable fails closed with an ACP error.
  * gobble never rewrites a file on load.
  * 0005-PLAN F2's "corrupt line fails closed" accept is replaced.
* **The leaf is the last entry in file order**, as in Pi. "Leaf pointer" in F2 means the in-memory index. Moving the leaf becomes durable when the next entry is appended with that `parentId`.
* **Session files are created lazily**, at the first user or assistant message, as in Pi. `session/new` returns an id at once. `session/list` lists only sessions with a file, plus the live ones in this process.
* **Golden fixtures come from real Pi output.** `docs/session-format.md`'s samples are not valid JSON (`"usage":{...}`; ids such as `d4e5f6g7` are not hex).

#### Providers and models (from go-llmprovider-sdk `940fee0`) **(changed)**

* **The named SDK providers are all 1.0 now.** `opencode-zen`, `opencode-go`, `huggingface`, `kilo`, `together` and `ollama` implement `llmprovider.Provider`. "On 2026-09-30 those five still use the old `Generate*` API" was that day's fact. It was six ids in five packages.
* **Subscription OAuth.**
  * ChatGPT/Codex stays 1.0.
  * xAI Grok OAuth (browser and device) and Kilo device login exist in the SDK. They are **1.0 candidates**, each landing with a recorded terms check. *(2026-10-10: both are 1.0, after their terms checks. Second amendment of this date, item 4.)* *(2026-10-14: Grok is 1.x, Kilo 1.0, after the checks. Amendment of 2026-10-14.)* *(2026-10-14, second: Grok is 1.0 again. Second amendment of 2026-10-14.)*
  * Anthropic Max, Gemini and GitHub Copilot subscription logins are **out of the v1 line**. The SDK declines them by policy (its 0016-MADR D10), and gobble adds no vendor auth code of its own.
* **Thinking levels.** The SDK accepts efforts `low…xhigh` only. gobble's `minimal` and `max` map as 0004-MADR's map states, and `/thinking` reports the degradation.
* **Images.**
  * `read` returns image content only when the model accepts images **and** the SDK can send them.
  * Today the SDK cannot, so `read` always takes the text-note path.
  * ACP `promptCapabilities.image` is `false` until SDK image input lands.
* **Usage and cost are estimated until the SDK decodes usage** (its S9). *(2026-10-22: the SDK decodes it; `llm/provider` estimates, marked `Estimated`, only a reply that reports none.)* The usage ledger, `/usage`, `usage_update`, the footer and auto-compaction use the estimate, labelled as such.
* **Prompt-cache warming stays 1.x, and is blocked.**
  * The SDK sends no cache hints, and has one cached-token counter with no read/write split.
  * The row lands only once the SDK supports Claude `cache_control` and the split.
  * Pi's modes `off | streaming | idle` (default `streaming`, global-only setting) are the target behaviour.
    *(2026-10-13, 0021-MADR D2, D7: go-llmprovider-sdk `v1.12.0` sends cache hints and splits reads from writes, and gobble asks on every turn
    (0021-PLAN P2, `e385ca0`); warming now waits for 0005-PLAN F4-2's per-model cache TTL and prices.)*
* **`gobble doctor` and `gobble models list` never trigger billed model probes** (`WithModelProbes(false)`).

#### Self-update and distribution (from go-core-lib `v1.2.0`) **(changed)**

* **Surface.**
  * The command is `gobble update [--check] [--yes|-y] [--force] [--dry-run] [--json] ~~[--version vX.Y.Z]~~ [--release vX.Y.Z]`, which is the surface go-core-lib's 0004-MADR plans for `selfupdate/cli`.
    *(2026-11-06, [0008-MADR](0008-MADR-native-cli-mode.md) D21, the owner's decision: `--version` is gobble's root flag on every command, so the exact release is `--release`, filling `selfupdate/cli.Flags.Version`. The rest of the surface is the library's.)*
    *(2026-10-13, 0019-MADR D12: go-core-lib is go-selfupdate-lib, renamed 2026-10-02 in `v1.5.0`; `gobble update` binds the newest go-selfupdate-lib at 0005-PLAN F10.)*
  * These flags are local to `update`. The global `--yes` (permissions) never reaches `Request.Yes`.
  * `--json` writes `Result.Document()` to stdout; reporter text goes to stderr.
* **Paths through the library.**
  * `--check` uses `Checker.Check`, so it resolves no target and takes no lock.
  * Apply uses `RunWith`, with `NewVersionProber` on `gobble version --json` for the staged and post-install probes, and `NewImageVerifier`.
  * The TUI uses `Start` / `Stream`.
* **Pin.** The newest `v1.x` at F10, not "v1.1.0 current".
  *(2026-11-09, [0048-MADR](0048-MADR-gobble-update-command.md) D8: superseded; built by [0048-PLAN](0048-PLAN-gobble-update-command.md), at go-selfupdate-lib `v1.24.0`.)*
* **Install locations.**
  * selfupdate replaces only a regular, non-symlinked file under the home directory or an explicit allowed root, and it needs write access to that directory.
  * A Homebrew-managed binary (a symlink) is detected, and `gobble update` prints `brew upgrade gobble` instead.
    *(2026-11-09, [0048-MADR](0048-MADR-gobble-update-command.md) D8: superseded; built by [0048-PLAN](0048-PLAN-gobble-update-command.md). The owner put the Homebrew line out of its scope; it waits for the tap, 0005-PLAN X5.)*
  * On Windows, a known go-core-lib defect makes later updates fail with "Access is denied" while an old `gobble.exe` (for example a long-lived `gobble acp`) still runs (go-core-lib `0004-PLAN-h4-running-copy-end-to-end.md`). `gobble update` explains this, and `CleanupPending` at start-up treats it as benign.
    *(2026-10-13, 0019-MADR D12: fixed in go-selfupdate-lib `v1.5.1` (its 0010-MADR B5, B6); gobble pins `v1.15.2` (0019-PLAN P2, `e8181b5`).)*
* **No phone-home is kept.**
  * Update checks happen only on explicit `gobble update` or `gobble doctor`.
  * `gobble acp`, print mode and the TUI never check on their own.
  * `GH_TOKEN` / `GITHUB_TOKEN` are used when set, and a stale token fails with 401. Both behaviours are documented.
* **Agent self-modification.**
  * The default permission rule asks for `bash(gobble update*)`. *(2026-10-19, 0005-PLAN F6-3, built: with
    `powershell(gobble update*)`, in a defaults layer before the global file's rules, which a later rule may change.)*
  * `gobble update` refuses to apply when `AI_AGENT=gobble` is set, that is, when it runs inside gobble's own tool. `--check` is still allowed.
* **Release assets.**
  * The SPDX SBOM is generated by gobble's workflow. It is not in `SHA256SUMS`.
  * Release candidates are not tagged until go-core-lib `v1.3.0` channels are adopted.
    *(2026-10-13, 0019-MADR D12: go-core-lib is go-selfupdate-lib, renamed 2026-10-02 in `v1.5.0`.)*

#### Driven by mcremote (magic-cli-remote `0179-MADR-gobble-native-acp-provider.md`) **(changed)**

| Capability | Tier | Behaviour |
|---|---|---|
| Commands before the first prompt | 1.0 | `session/new` and `session/load` send `available_commands_update`, `current_mode_update` and a first `usage_update` before they return (0002 fifth amendment). |
| Prompt while busy | 1.0 | A `session/prompt` that arrives while a turn runs is queued as a follow-up (Pi's default `one-at-a-time`). With `_meta.gobble.streamingBehavior = "steer"` it is a steer. Each request is answered when its own turn ends, after retries, overflow compaction and the follow-ups it queued, which is Pi's `agent_settled`, not `agent_end`. |
| Ask the user | 1.x | An `ask_user{question, options[]}` tool over `session/request_permission` with custom options, which is the only question path mcremote relays. Free-text answers need ACP elicitation (unstable): **exp**. *(2026-11-08, 0016-MADR D11: ACP elicitation is stable in schema 1.25.0, which gobble speaks through acp-go-sdk2 `v1.34.2`; its unstable-only methods are `session/fork`, `document/*`, `nes/*`, `providers/*` and `mcp/message`, so free-text answers need not go to `exp/`.)* Pi has this only as an example (`examples/extensions/question.ts`). |
| Plan visible on the phone | 1.0 | Leaving plan mode also publishes the plan as an ACP `plan` update. mcremote cuts permission-card text to 400 runes until 0179 D5. |
| Status notifications | 1.x | `_gobble/status{kind: retry\|compaction\|cache_warm, …}`, modelled on Pi's `auto_retry_*` and `compaction_*` events. mcremote shows them once its Spec subscribes. |
| Readiness probe | 1.0 | `gobble auth check [--json]`, exit 0 (ready) / 1 (no credential) / 2 (error), as Pi does. `gobble doctor --json` is already 1.0. |
| Quiet, offline start | 1.0 | `gobble acp` makes no network call before `session/new`. `--offline` / `GOBBLE_OFFLINE=1` also disables catalog refresh and `web_fetch`. |
| Client terminal default | 1.0 | `tools.bash.useClientTerminal` defaults to `false`, because the phone shows only `"terminal <id>"`. |
| `/deep-research` alias | 1.x | Advertised with the skill. mcremote's command-name rule rejects `/skill:…`. |
| `bypass` on the phone | 1.0 | `permissions.allowBypass` defaults to `false`. mcremote marks `bypass` dangerous only after 0179 D7. *(2026-10-19, 0005-PLAN F6-4, built: global only, so a project's file cannot set it; `bypass` is offered and settable only with it, `--mode bypass` refused without it.)* |

The companion table in this record stays the **target**. magic-cli-remote 0179 D9 is the form it takes there. The `KindNative` rows for `fork`, `undo`, `redo`, `diff`, `compact` and `thinking` are safe only once 0179 D3 (strict fallback) has landed. Until then the default-fallback hazard (0002 fifth amendment) applies. The count "19 of 30 at full 1.x" holds under 0179.

#### CLI flags **(changed)**

* **Flags at 1.0, matching Pi's meaning:**
  * `--provider`, `--system-prompt`, `--append-system-prompt`;
  * `--no-session`, `--session <path|id>`, `--session-dir`;
  * `--no-tools`, `--exclude-tools`, `--offline`;
  * `@file` arguments.
* **Flags at 1.x:**
  * `--models` (scoped models), `--skill`, `--prompt-template`, `--no-prompt-templates`;
  * `-n/--name`, `--session-id <id>` (a caller-chosen id, which suits a daemon), `--verbose`.
* `--resume` with no id opens the session picker in the TUI.
* `--list-models` is an alias of `gobble models list`.
* **`--mode` stays gobble's ACP mode id.** Pi's `--mode text|json|rpc` maps to `--output-format text`, `--output-format stream-json` and `gobble rpc`. Pi's `--mode json` event vocabulary (`docs/json.md`) is **out**, because gobble's stream is ACP's.
* **Print mode is selected when a prompt is given and stdin or stdout is not a terminal**, as in Pi (`docs/cli.md:30`). The exit status is 1 on error or abort, 129 on SIGHUP, and 143 on SIGTERM (`modes/print-mode.ts:60,147`).

#### Bridge

The Pi bridge's additions (relocated installs, packages, JSONC `models.json`, tolerant session reads) are in 0003-MADR's amendment of this date.

**Skill discovery order (changed)**, aligned with Pi's precedence, which is project before user:

1. `.gobble/skills`;
2. project `.agents/skills`, from `cwd` up to the repo root (trusted);
3. config `skills/`;
4. `~/.agents/skills`;
5. the Pi bridge.

Under first-wins, a name collision now resolves the way Pi resolves it (`core/package-manager.ts:2477-2560`).

### Amendment (2026-10-02): provider, update and TUI delivery against sibling source

Still `proposed`. This follows the 2026-10-02 amendment of
[0004-MADR-go-module-architecture.md](0004-MADR-go-module-architecture.md).
Its source pins and paths are evidence for today's inventory, not dependency
pins in gobble (which still has no `go.mod`). Earlier dated observations and
the tier choices remain historical where this amendment supersedes a fact.

* **F4, usage and errors.** `go-llmprovider-sdk` at `67fc56e` has completed
  the S8 API removals, S8c auth extraction and S9 usage decoding in source.
  `llm/provider` reads `Response.Usage` (including cache reads), treating
  all-zero usage as unavailable and estimating that turn. A nonzero SDK
  usage is reported as given, including any zero components. The usage
  ledger, `usage_update`, `/usage`, footer, cost and auto-compaction
  distinguish reported and estimated
  values. Error mapping uses `*APIError` and the sentinels; the special
  `*RateLimitError` and `*IncompleteError` compatibility cases are retired.
  `llmprovider/auth` supplies OAuth and token-store contracts. This does
  not unblock image input, cache-write accounting, prompt-cache warming or
  native token streaming; the SDK still lacks those capabilities and a tag.
* **F4, configuration.** The SDK now makes environment reads opt-in. gobble
  resolves credentials (including `ANTHROPIC_API_KEY`) and catalog settings
  itself, then passes options explicitly. It does not call
  `ModelProbesFromEnv` or `catalog.OptionsFromEnv` by default. Billed model
  probes stay disabled through `WithModelProbes(false)`.
* **F10, self-update.** Self-update is `github.com/maccavelli/go-selfupdate-lib`.
  gobble does not reimplement self-update. gobble's 1.0 release and
  `gobble update` select stable tags only. F10 re-resolves a stable
  `v1.5.0` or later tag and checks the released `selfupdate`,
  `selfupdate/cli`, and `buildinfo` before binding them. `v1.3.0` added
  prerelease channels; gobble does not pass a channel. The `--check` path
  uses `Checker.Check`; apply uses `RunWith`, and a TUI may drive `Start`
  / `Stream` from the library. Adding a `--channel` option or publishing
  gobble prereleases is deferred to a later explicit decision.
* **F9, TUI.** The existing `go-tui-lib v0.1.0` packages cover reusable
  workspace layout, pane hosting, glyphs, themes and golden rendering.
  F9 uses a corrected tagged version of those packages after its known
  `v0.1.0` defects are checked. Core TUI is go-tui-lib. gobble does not
  reimplement core TUI. Where a core behaviour is not in the selected tag
  yet, F9 waits rather than copying it. Proposed sibling packages do not
  become a local copy. F9 remains a 1.0 feature. The enhanced terminal
  TUI is not the default mode.

### Source correction (2026-10-02): go-core-lib after v1.3.0

The F10 inventory above describes `v1.3.0`. `v1.3.1` is now the latest
released tag observed (`351bd6a5ffbd4b352cacc5234f4a8c504c3c1b69`);
it still exports `selfupdate` and `selfupdate/selfupdatetest`. A `buildinfo`
package exists at later development commit `bf7221a5408984299a8511eb98f8f06eadd133bd`,
after that tag. F10 does not presume the development package can be imported.
It rechecks the released surface and the local `internal/buildinfo` boundary
when selecting a tag. The stable-only gobble release decision is unchanged.

The provider SDK's observed `efd9c61` commit adds catalog and setup-wizard
work but leaves the F4-facing `Provider`, `Response`, `Usage`, `APIError` and
auth contracts unchanged from the `67fc56e` inventory above. It still has
no tag, so the F4 release gate is unchanged.

### Source correction (2026-10-03): go-core-lib is now go-selfupdate-lib

* **The rename.** go-core-lib was renamed go-selfupdate-lib on 2026-10-02:
  both the repository and the module path (go-selfupdate-lib
  `docs/decisions/0009-MADR-rename-to-go-selfupdate-lib.md`).
  * `github.com/maccavelli/go-core-lib` ends at `v1.4.1` (`58411f1`), which
    `go` reports as deprecated. Its tags, `v1.1.0` included, still resolve
    when pinned. `go get github.com/maccavelli/go-core-lib@latest` now
    fails with a path mismatch.
  * `github.com/maccavelli/go-selfupdate-lib` starts at `v1.5.0`
    (`6deaa524cfb28aad90bea97a6d9162e5b4257204`), with `v1.4.1`'s API.
    The older tags are not versions of the new path.
  * The reusable release workflow is
    `maccavelli/go-selfupdate-lib/.github/workflows/publish-selfupdate-release.yml`.
* **The released surface has grown since `v1.3.1`.** `v1.4.0` (`4d7b053`)
  added `buildinfo` and `selfupdate/cli`. `v1.5.0` exports both, with
  `selfupdate` and `selfupdate/selfupdatetest`. `buildinfo` is therefore
  released, no longer development-only as the 2026-10-02 correction
  observed. Its `-X` symbols are
  `github.com/maccavelli/go-selfupdate-lib/buildinfo.version` and `….kind`.
* **What it means for F10.** `gobble update` binds
  `github.com/maccavelli/go-selfupdate-lib/selfupdate`, at `v1.5.0` or
  later, in place of `go-core-lib/selfupdate`. The update surface this
  record plans is the one go-core-lib's 0004-MADR planned for
  `selfupdate/cli`, and that package is now released. F10 checks the
  released `selfupdate/cli` and `buildinfo` against this record's surface
  and gobble's `internal/buildinfo` before it binds either. This correction
  does not choose.
* **What does not change.** The stable-only release decision, and the rest
  of F10.

### Amendment (2026-10-07): the best of several harnesses, made gobble's own

**Why.** The owner asked why gobble was copying Pi, rather than using it as a baseline:

> Pi is also not the only agent harness we need to be looking at. Goose has good stuff. Kilo and opencode have good stuff. I want to use the best of what is already designed, but make gobble uniquely gobble.

F1a, as first built and staged, had copied Pi beyond what this record asked:
* Pi's message texts word for word, in place of gobble's own;
* Pi's quirks: an animated PNG read as text, a `sed` hint, JavaScript's `toFixed` rounding, line lengths counted in UTF-16 units, and a final newline counted as a line;
* a helper whose only job was to get Pi's sentence-style errors past Go's lint rules.

Earlier phases had set the precedent: 0002-PLAN copied Pi's MCP configuration messages and its compaction prompts word for word. This record's own Context leans the same way, with "the eight tools, with exact limits" and "golden tests against Pi's behaviour".

[0010-REPORT-harness-design-survey.md](../reports/0010-REPORT-harness-design-survey.md) surveyed opencode (`ecc4916`) and Kilo (`9b17c7d522`) across this record's whole line, beside Pi (`312184edb`). goose's CLI is already assessed in 0006-MADR.

**The rule (owner, 2026-10-07).**
1. **Reference harnesses.** Pi, opencode, Kilo and goose are all references. For each capability gobble takes the design it judges best, whichever harness has it, and the PLAN names the source and the reason.
2. **Compatibility only where something depends on it.**
   * the session JSONL that the read-only Pi bridge imports (0003-MADR);
   * the settings keys the bridge reads;
   * the `_gobble/` names already chosen (0002-PLAN Phase 7).

   Tool argument shapes are gobble's to choose (choice 1 below).
3. **gobble owns how a feature works, and every message.**
   * Messages follow gobble's style, `<tool> <path>: <what>; <how to fix>`, and keep what makes another harness's message useful, such as the offset to continue from.
   * A harness's runtime or implementation quirk is not copied.
   * Copying another harness's text needs a stated reason in the PLAN.
   * *(2026-10-18, [0022-MADR-gobble-voice-and-personalities.md](0022-MADR-gobble-voice-and-personalities.md) D13 and D16: a message a person reads may be led by one line in the session's personality; the message itself keeps gobble's style, and the text a model reads keeps it under every personality.)*
4. **Golden tests check behaviour,** such as which lines, which file content and which error case. A message is checked as gobble's own text. *(2026-10-18, 0022-MADR D17: a test checks the message as `boring` gives it, today's text, and a personality's variants by the facts rule.)*
5. **Exact behaviours and limits are defaults.** Where this record's rows give an exact source behaviour or limit (for example "Pi's normalisation order", "2000 lines or 50 KB"), they are defaults gobble keeps unless a choice below or a PLAN gives a reason to differ.

**The owner's choices, 2026-10-07,** with 0010-REPORT's section for the evidence:
1. **Tool shapes (§1).**
   * Pi's argument shapes stay: `path`, `offset`, `limit`, and multi-edit `edits[{oldText, newText}]` matched against the original. bash gains opencode's `workdir`.
   * `apply_patch`, the Codex-style envelope, is built in 1.0 (a fifth F1 sub-phase). Like opencode, gobble offers it to GPT-family models in place of edit and write.
2. **Edit matching (§1).**
   * The layers, in order: exact; then Pi's normalisation; then opencode's line-trimmed, indentation-flexible and escape-normalised strategies. Each needs a unique match.
   * opencode's guard refuses a fuzzy match much larger than `oldText`. Block anchors and Levenshtein scoring are left out as too loose.
   * opencode v2's compare-and-swap: the bytes read are checked again under the file's lock before the write.
3. **Read (§1).**
   * From opencode: line-numbered output (`N: text`), a 2000-character line cut, binary refusal, "did you mean" for a missing file, and directory reads.
   * From Kilo: a missing path is permission-checked before its absence is reported.
   * Nested `AGENTS.md` on read waits for F3.
4. **Formatters and LSP diagnostics after edits (§1)** are a new 1.x item, with their own MADR, because they need an LSP client. F1's edit result leaves room for a diagnostics block.
5. **Shell permissions (§1, §6).**
   * bash commands are parsed with `mvdan.cc/sh`, which this amendment names as a dependency for F6.
   * Each sub-command is its own pattern, and "always" is offered at a command-arity prefix.
   * Kilo's inert-operator masking applies; anything unparsed is a raw pattern, so it fails closed.
   * PowerShell, which has no Go parser, is one raw pattern.
   * The path arguments of file commands are resolved for the outside-workspace check.
   * *(2026-10-19, 0005-PLAN F6-3, built: `mvdan.cc/sh/v3` `v3.14.1`; every simple command at any depth a subject,
     leading assignments left out and an exec-affecting one kept as written; wrappers checked as written and unwrapped,
     and `bash -c '<literal>'` parsed to a depth of 8; an "always" at opencode's arity prefix, shown in the question's
     options, by the owner's choice of 2026-10-19; `cd`'s directories, file programs' operands and redirections' files
     resolved against the workdir for the outside check.)*
6. **The permission model (§6).**
   * opencode's rules: `{permission, pattern, allow|ask|deny}`, last match wins, no match asks. gobble's outside-root check becomes the `external_directory` rule.
   * Wholesale-denied tools are hidden from the model, and a rejection can carry feedback.
   * "Always" lasts the session, and later also applies as rules saved per project in gobble's configuration.
   * Kilo's hard ceilings for read-only modes, its protected configuration paths that always ask (gobble's own configuration, `AGENTS.md`), and provenance on every decision.
7. **Loop safety (§1, §2).**
   * opencode's doom-loop question and its invalid-call repair path.
   * Every Kilo circuit breaker:
     * three malformed calls end the turn;
     * three compactions per turn at most;
     * empty or reasoning-only responses are retried twice;
     * a missing finish reason ends the step.
   * Offline detection that does not spend retries, and a first-byte deadline.
   * *(2026-10-16, 0005-PLAN "F5 re-made as five sub-phases, F5-1 made executable": offline detection probes only the provider's own host, never Kilo's public ones. The first-byte deadline waits for F4-1b's live stream, since a buffered stream's first byte is its whole reply. The repeated-call question counts a turn's model calls together, where opencode's sees one reply. Retry's schedule stays the SDK's.)*
   * *(2026-11-07, accepted, amendment "F4-1b's record, and the first-byte deadline": F4-1b's live stream landed on 2026-10-22, by 0031-PLAN P2, short of one agent test. The first-byte deadline is met by go-llmprovider-sdk's own bounds, Kilo's at the same 300 s, and gobble adds none.)*
   * *(2026-10-18, the owner's choices, 0005-PLAN "F5-3 made executable: loop safety": the missing finish reason is not adopted, since gobble's loop ends a reply with no calls whatever its reason, and Kilo's breaker guards a loop that waited for "stop". A reply the service stops for safety or as a refusal ends the turn as ACP's refusal, an addition.)*
8. **Prompt-cache stability (§5).** F3 builds a frozen per-session context baseline, appends changes as messages, and keeps per-turn state out of the system prompt. Later phases follow the same rule.
9. **Compaction (§4).**
   * Pi's cut-point machinery stays (0002-PLAN Phase 6).
   * From opencode: its summary template with rolling updates, and its prune pass.
   * From Kilo: its proactive threshold, from an estimate anchored to the provider's token count; its empty-summary guard; its recovery from a too-large request; and the per-turn cap.
   * *(2026-10-16, the owner's choice, 0005-PLAN "F5 re-made as five sub-phases, F5-1 made executable": the threshold is Pi's, `window - reserveTokens`, on gobble's estimate, which is already anchored to the provider's count. Kilo's percentage is an option, off by default. The prune pass is behind a setting, off by default, as in opencode.)*
   * *(2026-10-18, the owner's choice, amendment "compaction, from six harnesses": four additions for F5-2 and five for F5-4; the recovery from a too-large request becomes goose's removal of tool results in steps.)*
   * Chunked summarising waits for a real need.
10. **Agents and modes (§6).** gobble keeps its two modes, default and plan. Custom agents, an ask mode and Kilo's plan follow-up are not adopted now.
11. **Models (§9).** Provider-neutral reasoning variants, mapped for each provider and offered over ACP as `thought_level`. A small-model role runs titles ~~and summaries~~ *(2026-10-18, 0005-PLAN F5-5, the owner's choice: titles only; summaries stay the session's model, as every surveyed harness keeps them)*. The catalog's data stays go-llmprovider-sdk's; gobble overlays limits or costs only where the SDK lacks them. *(2026-10-10: ~~the catalog's data stays go-llmprovider-sdk's~~ the SDK has no limits or costs, so the catalog is a models.dev snapshot; the small-model role is F5's. Second amendment of this date, items 2 and 6.)*
12. **Extras (§12).**
    * X2's checkpoints follow opencode's shadow git repository, which borrows the real repository's objects and keeps per-step trees and patches. Kilo's checks apply: validate before restore, report failed restores honestly, and time out on large repositories.
    * Project memory joins the 1.x train as a new item with its own MADR, on Kilo's design: a capped injected index, a recall tool, and capture that refuses transient, personal, secret and policy-shaped items.
    * Not chosen: a design for exp/sandbox, which stays as this record had it, and semantic code indexing, which is not in the line.

**What changes.**
* The rows of this record keep their capabilities. Where a row names a Pi behaviour that a choice above replaces, the choice wins.
* 0005-PLAN restructures F1 into five sub-phases, F1a–F1e. It reworks F1a before its commit, and notes the choices at F3, F4, F5, F6 and X2, and at the two new 1.x items.
* The word-for-word copies already committed are revisited when their package is next changed. These are mcpclient's configuration messages, compaction's prompts (whose wording affects summary quality, and which choice 9 revisits), and `_gobble/usage`'s text.

### Amendment (2026-10-08): native tools

**Why.** The owner asked whether gobble should give the model native tools for operations it would otherwise run through a shell, or rely on shell commands, or both. The owner then chose `copy` and `mkdir`, asked for five more tools drawn from Kilo, opencode, codex, goose, Pi and grok-build, and decided on 2026-10-08: "Add all proposed tools." [0011-REPORT-native-tools-survey.md](../reports/0011-REPORT-native-tools-survey.md) holds the evidence. Its 62 claims were each checked against the sources by a script, and the checks were seen to fail first. Claim ids below (B1, G1, …) are that report's.

**The rule (owner, 2026-10-08).** An operation is a native tool when at least one of these holds (0011-REPORT, "The rule"):
1. its shell spelling differs by OS (K8);
2. a permission check needs its exact paths;
3. a client or undo needs a structured result, through ACP's `move` and `delete` kinds (B1, B2) or X2's journal;
4. there is no shell equivalent.

Otherwise it stays a shell command. File status, diffs, git, checksums and archives stay in the shell, as they do in all six harnesses (A1–A6).

**The tools added.** Each is a gobble design. The sources say what it draws on.

1. **`move {from, to, overwrite?=false}`** renames or moves a file or a directory.
   * Both paths are `Confined`. Both are held under the per-path lock.
   * An existing `to` is refused unless `overwrite`.
   * A move across devices copies, then deletes.
   * Kind `move`.
   * Sources: no harness has it (A1–A6); ACP and gobble have the kind (B2).
2. **`delete {path, recursive?=false}`** removes a file, or a directory.
   * A non-empty directory needs `recursive`.
   * It refuses a workspace root, and a path outside the roots unless approved.
   * A delete always asks, under F6's rules, whatever an allow rule says.
   * Kind `delete`.
   * Sources: none has it (A1–A6); ACP and gobble have the kind (B1).
3. **`copy {from, to, overwrite?=false}`** copies a file, or a directory recursively.
   * It keeps permission bits.
   * It writes through `fsx` atomically, file by file.
   * An existing `to` is refused unless `overwrite`.
   * Kind `edit`, since it creates content.
4. **`mkdir {path}`** creates a directory and its parents. An existing directory is success. Kind `edit`.
5. **`tree {path?, depth?=2}`** is the layout of a directory.
   * It honours `.gitignore`, with F1c's in-house matcher.
   * It lists every first-level entry before it goes deeper, within an output budget (grok-build, K1, K2).
   * Each file shows its size from `stat`. goose counts lines, which means reading every file (G1–G3); that is left out.
   * It replaces the planned `ls` (B3): `read` already lists one directory, as opencode's does (O1, A7).
   * Read-only.
6. **`lsp {operation, path, line?, column?, query?}`** navigates code by symbol.
   * Operations: definition, references, hover, implementation, document symbols, workspace symbols (grok-build K3–K5; opencode O2).
   * It runs the language servers X7's diagnostics need, through one client (B5; grok-build K15).
   * Read-only, with deferred exposure.
7. **Process sessions** (codex X1–X4, X9–X11; grok-build K6, K7, K14; Kilo L1).
   * `bash` and `powershell` gain a yield window: a command still running when it ends returns a job id with its output so far.
   * `job_output {id, wait?}` reads more output, waiting up to `wait`.
   * `job_input {id, text}` writes to the job's input.
   * `job_kill {id}` stops its tree.
   * A finished job's result reaches the model as a notice, so it need not poll (K14).
   * Jobs are capped per session, run in a plain environment (`PAGER=cat`, X11), and end with the session.
   * This replaces 0005-PLAN X2 step 3's `bash{background:true}` plan (B4).
8. **`monitor {command, timeout?}`** runs a command and gives each output line to the model as an event, rate-limited (grok-build K11, K12). It is built on the job machinery. Deferred exposure.
9. **`notebook {path, operation, cell?, source?}`** reads a Jupyter notebook's cells and outputs, and edits, inserts or deletes a cell as JSON (Kilo L3, L6, L8).
   * Running cells (Kilo L7) needs a kernel, and waits for its own decision.
   * Deferred exposure.
10. **Documents in `read`**: text from PDF, DOCX, XLSX and PPTX files, within bounded ranges: PDF pages, sheet ranges with a cell cap (goose G4–G6; grok-build K9, K10; Kilo L4, L5). No tool is added, as grok-build and Kilo fold documents into read.
11. **`request_permissions {permissions, reason}`** asks the client for a scoped read, write or network grant, for the turn or the session, instead of failing (codex X5, X6). *(2026-10-19, 0005-PLAN F6-5, built: gobble has no sandbox, so a grant answers the permission questions about calls under its paths, a deny rule and gobble's limits still holding, by the owner's choice of that date; a request for network alone is answered that nothing in gobble restricts it; deferred, loaded by `tool_search` or by a declined call a grant could cover.)*

~~**Exposure.** These tools are direct: read, write, edit, `apply_patch` (for GPT-family models), grep, find, `tree`, move, delete, copy, mkdir, bash, powershell, the job tools and `request_permissions`. `lsp`, `monitor` and `notebook` are deferred, found through `tool_search` (B6; codex X7, X8, X12; grok-build K16), so the descriptions sent with every request stay few.~~

*(2026-10-08, superseded by [0012-MADR](0012-MADR-tool-schemas-descriptions-and-loading.md) D7.)* **Exposure.** Direct, on every request: read, write, edit (or `apply_patch` in place of write and edit for GPT-family models), grep, find, `tree`, move, delete, copy, mkdir, bash, powershell on Windows, `todo`, and `tool_search` whenever anything is deferred. The job tools join them when X2 builds them. Deferred, found through `tool_search`: `request_permissions` (also loaded when a call is refused for a permission), `lsp`, `monitor`, `notebook`, the three MCP resource tools, and every MCP server's tools unless `mcp.json` sets `exposure` to `direct`.

**Libraries.** None is chosen here.
* For the file operations, `tree`, the job tools without a terminal, `request_permissions` and DOCX and PPTX, the standard library is enough (`os`, `io/fs`, `archive/zip`, `encoding/xml`).
* Each library that a later step needs is named in that step's MADR before it is required, as AGENTS.md demands:
  * an LSP client (X7);
  * a pseudo-terminal for interactive jobs (X2);
  * a PDF text extractor and an XLSX reader (the document step).

**Where each lands** (0005-PLAN, entry "native tools placed"):
* **F1c:** move, delete, copy, mkdir and `tree`, with `ls` dropped;
* **F6:** `request_permissions`;
* **X2:** the process sessions and `monitor`, with its own MADR first;
* **X7:** `lsp`;
* **a new X8, "documents and notebooks":** `notebook` and documents in read.

**Consequences.**
* The line gains eleven tools or capabilities, and loses `ls`.
* Plan mode and undo can recognise moves and deletes by their kind, without parsing shell text.
* ~~The direct list is the 17 names under Exposure. Most models see 16 of them, all but `apply_patch`. GPT-family models see 15: `apply_patch` in place of edit and write. Those counts are for Windows; elsewhere there is no `powershell`, so one fewer. (The 17 are 13 named tools, the three job tools and `request_permissions`.) `lsp`, `monitor` and `notebook` are deferred. The planned todo, `tool_search` and MCP resource tools (F1d) are unchanged by this amendment.~~
* *(2026-10-08, 0012-MADR D7.)* The direct list is 14 names on Windows for most models and 13 for GPT-family models; elsewhere, without powershell, 13 and 12. The job tools add three when X2 builds them.

### Amendment (2026-10-08): tool schemas, descriptions and loading

**Why.** The owner asked on 2026-10-08 for the native tools' schemas, proposed JSON-RPC 2.0, Markdown descriptions, deferring every tool but `tool_search`, and bleve for BM25. [0011-REPORT](../reports/0011-REPORT-native-tools-survey.md) evaluated the proposal, and [0012-MADR](0012-MADR-tool-schemas-descriptions-and-loading.md) decides it.

**What changes here.**
* The Exposure paragraph of the native-tools amendment, and its direct-list consequence, are replaced by 0012-MADR D7. `request_permissions` is deferred; `todo` and `tool_search` are named direct.
* An MCP server with no `exposure` key is deferred (0012-MADR D7), extending the bridged-Pi rule of this record's Exposure modes notes.
* `gobble mcp serve` also serves the native file tools (0012-MADR D4).
* `tool_search` ranks with an in-house BM25 in `tool/toolsearch`, and bleve is not adopted for it (0012-MADR D11, D12).
* Tool schemas and descriptions follow 0012-MADR D1–D3 and D5.

### Amendment (2026-10-10): context, prompts, skills and templates, made executable

**Why.** 0005-PLAN F3 had no executable entry. Reading Pi at `312184edb` for it, and gobble's own records, showed four of this record's F3 rows were not buildable as written. The owner decided each of them on 2026-10-10. The facts were checked by a script in the session scratchpad (`q319_claims_f3.py`): 41 claims, all passing, and all 41 failed with the check inverted. Paths below are under Pi's `packages/coding-agent/src/core/` unless named otherwise.

**What changes here.**

1. **Where the sectioned prompt is kept.**
   - **Found:** Pi keeps a session's prompt in role-`system` message entries. The first carries the sections, and each later one is a patch of the changed sections, `null` removing one (`system-prompt.ts:204-216`; `ai/src/utils/transcript.ts:73-96`). gobble writes no system messages, and 0005-PLAN F2 decided that Pi's are kept and never sent.
   - **Decided:** gobble keeps its prompt in `custom{gobble.prompt}` entries:
     - a **baseline**, the sections in order, written at a session's first prompt;
     - a **patch** whenever the sections change, with `null` removing a section, as Pi's patches work.
   - The leading system prompt is the latest baseline on the path, and it stays fixed. A patch reaches the model as a message at its place in the history, framed as Pi frames a mid-conversation update (`ai/src/utils/text.ts:28-40`), so the cached prefix holds (choice 8 of the 2026-10-07 amendment).
   - A compaction writes a new baseline, which folds the patches in.
   - Pi's own system messages stay kept and unsent.
2. **`@` mentions.**
   - **Found:** magic-cli-remote sends only text, image and audio blocks, and gobble "parses `@path` in prompt text as well as accepting resource blocks" (0002-MADR, "Further contract facts"). `llm` sends no images until the SDK carries them (`llm/llm.go:20`). Advertising `image = true` would break this record's honest-advertisement rule.
   - **Decided:**
     - the agent expands `@path` in any prompt's text into Pi's `<file name="…">` block, through workspace confinement, for every client;
       *(Amended 2026-10-10, 0005-PLAN F3-4 deviation 1: ~~any prompt's text~~ every prompt's text but the CLI's composed first prompt, whose `@path` words the CLI has already expanded (0008-MADR D4) and which says so with `_meta.gobble.mentions: false`, so the files it attached and its stdin are not scanned; a queued message is expanded too, F3-4 deviation 2.)*
       *(Revisited the same day: ~~the CLI's composed first prompt~~ the text blocks the CLI marks `_meta.gobble.mentions: false`, its stdin and its attached files; its words are scanned, so a quoted `"explain @main.go"` is expanded.)*
     - it accepts embedded resource and `resource_link` blocks from editors;
     - it advertises `embeddedContext = true`, and `image = false` until `llm` carries images;
     - the CLI's `@path` arguments stay as 0008-MADR D4 has them.
3. **Files that need trust, before F6.**
   - **Found:** Pi loads a project's `SYSTEM.md` and `APPEND_SYSTEM.md`, its skills and its prompts only for a trusted project (`resource-loader.ts:1201-1227`; `package-manager.ts:2460-2521`). Context files need no trust. gobble's trust is F6.
   - **Decided:** until F6, those project files are found but not loaded, and a note names each. Context files and the copies in gobble's config directory load now.
4. **The `docs` section** is reserved, and gobble's default prompt has none until a release installs documentation beside the binary.
5. **Nested `AGENTS.md` on read** (choice 3 of the 2026-10-07 amendment, opencode's design; Pi has none):
   - each nested file is added once per session, to the first read that reaches it;
   - it is recorded in a `custom{gobble.context}` entry, so a resumed session does not add it again;
   - when a compaction drops that read, the file is added again at the next read that reaches it.
6. **The Pi bridge** stays 0005-PLAN F10's. F3's discovery lists it as its last source, empty until then.
7. **A library: `go.yaml.in/yaml/v3`,** v3.0.5, published 2026-07-26: the YAML organisation's continuation of `gopkg.in/yaml.v3`, pure Go. It parses `SKILL.md` and template frontmatter, as Pi parses frontmatter with YAML (`coding-agent/src/utils/frontmatter.ts`). It is required in the commit that first imports it (AGENTS.md, Dependencies). *(2026-10-12: [0018-MADR-configuration-surface.md](0018-MADR-configuration-surface.md) D3 also uses it for `settings.yaml`, through `internal/config`, so `internal/frontmatter` is no longer its one importer.)*

**Consequences.**

- A Pi session read by gobble gets gobble's prompt, never Pi's, and a gobble session read by Pi gets Pi's. Neither tool sees the other's prompt entries as context.
- A context-file edit during a session costs one appended message, not a cache break.
- Until F6, a project's own skills, prompts and system-prompt files do nothing. The note says why.
- `gobble skills list|show|new` and `gobble prompts list` (CLI surface) are not built by F3, whose steps do not name them.

### Amendment (2026-10-10, second): providers, catalog and auth, made executable

**Why.** 0005-PLAN F4 had no executable entry. Reading go-llmprovider-sdk at `v1.3.2`, Pi at `312184edb` and models.dev for it showed that several of this record's F4 rows could not be built as written. The owner decided each of them on 2026-10-10. The facts are in 0005-PLAN's entry "F4 made executable", checked by a script there.

**What changes here.**

1. ~~**The SDK pin is `v1.3.2`,** its latest tag; gobble builds and passes its tests on it unchanged.~~ *(2026-10-11: `v1.3.2` was not the latest tag; `v1.4.0` was tagged the day before. The pin is `v1.7.0`. Amendment of 2026-10-11, item 1.)*
2. **The catalog's data is a models.dev snapshot.**
   - **Found:** go-llmprovider-sdk has no context window, max output, cost or input modalities for any model at `v1.2.1` or `v1.3.2`. Its catalog is curated id lists and ranking, and its metadata carries reasoning efforts only. models.dev has all of them for every SDK provider but local Ollama, under the MIT licence.
     *(2026-10-13, 0019-MADR F9: superseded at go-llmprovider-sdk `v1.9.0`, whose `catalog.ModelInfo` carries limits and costs, with a caller's layer; F4-2 is re-made on it (0019-MADR D11).)*
   - **Decided:** an embedded, dated snapshot of models.dev's `api.json`, filtered to the SDK's providers and credited in `NOTICE`, in Pi's `Model` shape; `models.json` overlays it. Refresh stays 1.x. Choice 11's "the catalog's data stays go-llmprovider-sdk's" is replaced.
3. **Credentials live in a Pi-style `auth.json`.**
   - **Found:** the SDK has no keyring. It has a file token store and the `TokenStore` contract. Pi keeps every credential in one 0600 `auth.json`.
   - **Decided:** `<config>/auth.json` in Pi's shape, 0600, with a DACL on Windows, locked for every write, implementing the SDK's `TokenStore`. The OS keyring is 1.x. 0003-MADR's secrets row is amended to match.
4. **ChatGPT, Grok and Kilo logins are 1.0.**
   - **Found:** the SDK has browser and device flows for `openai` and `grok`, and a device flow for `kilo`. Their default client ids are the vendor CLIs' own.
   - **Decided:** all three are 1.0, each landing only after a recorded check of the vendor's terms for third-party clients. One the terms do not allow stays 1.x.
     *(2026-10-14: the checks are recorded; ChatGPT waits for the SDK's sign-in for agents, Grok is 1.x, Kilo is 1.0. Amendment of 2026-10-14.)* *(2026-10-14, second: Grok is 1.0. Second amendment of 2026-10-14.)*
5. **A one-run key is read from stdin.**
   - **Found:** Pi's `--api-key KEY` puts the key in argv, where process listings and shell history show it. The organisation's secrets rule forbids secrets in CLI arguments.
   - **Decided:** `--api-key -` reads the key from stdin, or a prompt on a terminal. A literal value is refused with the reason. `gobble auth login <provider> --api-key -` stores one the same way.
6. **The small-model role is F5's.**
   - **Found:** Pi has no small-model setting; its compaction and branch summaries use the session's model. gobble's first consumers of the role, summaries, are F5's.
   - **Decided:** F5 adds the role with them. F4 builds nothing for it.
7. **`--model` resolves by Pi's rules,** in Pi's words: an exact id, then a substring preferring an alias to a dated id, `:level` split from the last colon, and an unknown id under a known provider taken as a custom model.
8. **`--offline` waits for its first network consumer,** `web_fetch` in 0005-PLAN X3; at 1.0 gobble makes no catalog network call to switch off.
9. **ACP logins are terminal auth methods,** running `gobble auth login <provider>` in the client's terminal, where both browser and device flows work.

**Consequences.**

- `/usage`, cost and context use come from the snapshot, dated, so a newer model is unknown until a later snapshot or a `models.json` entry.
- A credential is a file on disk, protected by its permissions, not by the OS keyring, until 1.x.
- Scripts written for Pi's `--api-key KEY` must pipe the key instead.

### Amendment (2026-10-11): go-llmprovider-sdk `v1.7.0`

**Why.** The SDK released `v1.4.0` to `v1.7.0` between 2026-10-09 and 2026-10-11. The owner asked for them to be evaluated against F4, and decided each change on 2026-10-11. The facts are in 0005-PLAN's entry "F4-1 re-made for go-llmprovider-sdk `v1.7.0`", checked by a script there.

**What changes here.**

1. **The pin is `v1.7.0`, and each later F4 sub-phase takes the latest tag.**
   - **Found:** the second amendment of 2026-10-10, item 1, calls `v1.3.2` the latest tag. `v1.4.0` was tagged on 2026-10-09 at 17:54 UTC, so that was false when written. gobble builds and passes its tests on `v1.7.0` unchanged.
   - **Decided:** pin `v1.7.0`. Each later sub-phase pins the latest tag and re-checks F4's facts on it, and a fact that changed is a deviation.
2. **A failed tool result reaches the model as one.**
   - **Found:** `v1.7.0` adds `FunctionCallOutputItem.IsError`, sent where the wire has a field. gobble's adapter drops `llm`'s `IsError`.
   - **Decided:** the adapter sends it (0005-PLAN F4-1a).
3. **1.0 streams text as the model writes it, and the SDK retries before the first event.**
   - **Found:** from `v1.6.0` every built-in provider streams natively. `WithRetry` buffers, so text arrives only when the reply is whole. Its rules for what to retry, and how long to wait, are not exported. gobble reports the unwrapped provider's `NativeStreaming`, so it claims a live stream it does not deliver.
   - **Decided:** gobble reports the capabilities of the provider it calls (0005-PLAN F4-1a). It asks go-llmprovider-sdk for a `WithRetry` that streams: it retries a failure before the first event under its own rules, and passes every event through after it. gobble takes live text on the first release that has it (F4-1b). The stream-shape row is annotated to match.
4. **0012-MADR D3's opt-out is unblocked.** `v1.7.0` has `Tool.Strict *bool`. 0012-PLAN P7 follows F4-1a.

**Consequences.**

- Text shows as it is written over ACP and in the CLI, once F4-1b lands. Text shown before a failure is not kept in the history; the turn ends with the error.
- A retry can happen only before the first event. A failure after it ends the turn, since the text already shown cannot be withdrawn.
- F4-1b waits on a release of another repository. Until then, F4-1a's honest `NativeStreaming` is false.
- The SDK moves quickly. Taking its latest tag at each sub-phase keeps gobble on its fixes, at the cost of a re-check every time.

### Amendment (2026-10-14): the subscription logins' terms checks

**Why.** The second amendment of 2026-10-10, item 4, lets each subscription login land only after a recorded check of
the vendor's terms for third-party clients. 0005-PLAN F4-3b made the checks its first step. They were read on
2026-10-14, and the owner decided each login the same day. The URLs, the pages' dates and the quoted clauses are in
0005-PLAN's entry "F4-3b made executable".

**What changes here.**

1. **ChatGPT signs in as gobble, through OpenAI's flow for agents, once go-llmprovider-sdk ships it.**
   - **Found:** the SDK's ChatGPT logins use the Codex CLI's client id, which its own doc calls "borrowed". OpenAI's
     Sign in with ChatGPT terms (29 September 2026) say "Do not impersonate OpenAI, another application, or another
     open-source project", and to obtain tokens "only through OpenAI's supported sign-in flow". OpenAI documents that
     flow for open-source, locally hosted apps: dynamic registration under the app's own name. Pi has used it since
     2026-09-29. go-llmprovider-sdk has a live probe of it (its 0017-MADR D4) and no login.
   - **Decided:** ChatGPT stays 1.0, signed in through that flow alone, after go-llmprovider-sdk releases it. gobble
     does not use Codex's client id, and writes no OAuth code of its own.
2. ~~**xAI Grok's login is 1.x.**~~ *(2026-10-14, second: reversed by the owner; second amendment of 2026-10-14, item 1.)*
   - **Found:** xAI publishes no terms or registration for third-party clients of its subscription login. Its
     Acceptable Use Policy forbids "unauthorized automated or non-human means". It endorses one named agent,
     OpenCode. The Grok CLI obfuscates its client id in its binary.
   - **Decided:** 1.x, and back to the owner when xAI publishes terms for other clients.
3. **Kilo's device login is 1.0, and gives a key.**
   - **Found:** Kilo's terms (30 September 2026) let a user "use our Software, including our API, to make the Services
     available to your end users". The device login borrows no client id. It returns an opaque, long-lived token with
     no refresh, which Kilo's gateway takes as its API key.
   - **Decided:** 1.0. The token is stored as Kilo's `api_key` entry, escaped so that Pi's value grammar gives it back
     unchanged.
4. **No command prints a credential.**
   - **Found:** the Sign in with ChatGPT terms say "Do not provide general-purpose API access for other tools or
     unrelated requests". `gobble auth token` would print a bearer token for exactly that.
   - **Decided:** there is no `gobble auth token`. 0005-PLAN F4-3a decision 3 is amended to match.

**Consequences.**

- At F4-3b, the only login is Kilo's. ChatGPT users use an API key until the SDK ships the flow for agents.
- No OAuth session is stored, refreshed or used, so the SDK's `TokenStore` and `RefreshLocker` adapter waits for the
  ChatGPT login.
- An `oauth` entry in `auth.json` still owns its provider and fails closed.
- The ChatGPT login depends on another repository's release, as F4-1b does.

### Amendment (2026-10-14, second): Grok's login kept, ChatGPT's through OpenAI's path for third-party clients

**Why.** After the terms checks and the client-id probe of the amendment above, the owner decided on 2026-10-14
to keep subscription logins for both xAI Grok and ChatGPT. The facts are in 0005-PLAN's entries "F4-3b made
executable" and "F4-3b re-made: Grok's login kept".

**What changes here.**

1. **xAI Grok's login is 1.0, with the SDK's flows and the Grok CLI's client id.**
   - **Found:**
     - xAI publishes no terms for third-party clients of its subscription login, and none forbidding one. It
       endorses open-source agents: "Use your SuperGrok or X Premium subscription inside OpenCode", and "More
       open-source agents and integrations are coming soon" (x.ai, 21 May 2026).
     - The probe shows that a client id gobble chooses is refused as unregistered ("Unknown or disabled client"),
       and that `auth.x.ai` offers no registration endpoint. So the Grok CLI's id is the only one a third-party
       client can sign in with today.
   - **Decided:** the owner keeps the login. It uses go-llmprovider-sdk's browser and device flows with their
     default client id, the Grok CLI's.
   - **The accepted risk:**
     - xAI's Acceptable Use Policy forbids "unauthorized automated or non-human means", which it does not define.
     - The Grok CLI obfuscates its client id in its binary.
     - xAI may restrict the id at any time.
     - gobble moves to an id of its own once xAI offers registration.
2. **ChatGPT's login uses OpenAI's published path for third-party clients, and nothing else.**
   - **Unchanged from the amendment above, item 1:** Sign in with ChatGPT for open-source agents, registered under
     gobble's own name, and never Codex's client id.
   - **Found:** go-llmprovider-sdk has a probe of the flow and no login. The flow, its terms and the SDK's gaps are
     filed as go-llmprovider-sdk issue 2 and that repository's
     `docs/reports/0017-REPORT-openai-sign-in-for-agents.md`.
   - **Decided:** the ChatGPT login is its own sub-phase, F4-3d, made executable once the SDK releases the flow.

**Consequences.**

- At F4-3b, gobble stores, refreshes and uses OAuth sessions, for Grok. The SDK's `TokenStore` and
  `RefreshLocker` adapter is built there, not with the ChatGPT login.
- A Grok login can stop working without notice if xAI restricts the Grok CLI's client id. An API key still works
  then.
- The two subscription logins rest on different grounds. ChatGPT's follows OpenAI's terms for third-party clients.
  Grok's rests on xAI's silence and its endorsement of open-source agents.

### Amendment (2026-10-18): compaction, from six harnesses

**Why.** On 2026-10-17 the owner asked for gobble's proposed compaction to be assessed against Codex, grok-build, goose,
Pi, Kilo and opencode, and for what gobble could borrow from them. The survey is
[0005-REPORT-compaction-across-six-harnesses.md](../reports/0005-REPORT-compaction-across-six-harnesses.md). On 2026-10-18 the owner adopted its
recommendations ("proceed to implement recommendations, write the madr and plans").

**What changes here.** Choice 9, compaction, gains:

1. **From grok-build:** a failed automatic compaction pauses the automatic trigger. The pause lasts the rest of the turn
   when the cause may clear, and the session when retrying cannot fix it, until a compaction succeeds, the model
   changes, or automatic compaction is set on again. No other harness carries a failure across turns.
2. **From goose and Codex:** a threshold in tokens beside the percentage, off by default.
3. **From grok-build:** a summary far shorter than the history it summarises is refused and asked for once more, as an
   empty one is.
4. **From Codex and grok-build:** after a model switch, the previous model writes the summary, since it can still read
   the context the new one cannot.
5. **From goose, grok-build, Codex and opencode:** the request a split turn is working on is kept word for word, not
   paraphrased.
6. **From grok-build:** what gobble knows exactly, the todo list and plan mode, is rebuilt from the session after each
   compaction, not left to the summariser.
7. **From opencode v2 and grok-build:** the summary is framed as historical context and not instructions, a scratchpad
   is removed from it, and tags it echoes cannot close its wrapper.
8. **From goose and Kilo:** a summary request that is too large is sent again with tool results removed in steps, and
   the summariser is told that content was removed. This replaces Kilo's prune-and-retry as choice 9's "recovery from a
   too-large request".
9. **From grok-build:** the summary template gains a section for the user's messages, and a next step that quotes the
   latest instruction.

Items 1 to 4 are F5-2's, items 5 to 9 F5-4's (0005-PLAN, "Compaction from six harnesses: F5-2 amended, F5-4 refined").

**Left for later.** grok-build's two-pass summarising before the threshold, which needs its own record; Pi's per-model
compaction settings; Codex's compaction after a turn; grok-build's pointer from the summary to the full transcript.
Pi's cancel-or-replace hook before a compaction is how F7 builds the `session_before_compact` event it already lists.

**Not adopted.** Kilo's chunked summarising stays where choice 9 left it, waiting for a real need. goose's per-tool-pair
summaries cost a model call per pair, and are off by default in goose. Codex's server-side compaction serves OpenAI and
Azure only, and go-llmprovider-sdk has no such request. Codex's tool that lets the model reset its own context is not
taken. Media placeholders wait until gobble sends images.

**Consequences.**

- Good, because a session whose compaction cannot succeed stops paying for a summary at every call and every turn.
- Good, because the summary keeps the user's own words where they matter most: the request in progress, and the list of
  what was asked.
- Good, because text from old tool output that reaches a summary is replayed as history, not as an instruction.
- Bad, because F5-2 grows by two decisions and a setting, and F5-4 by four items, each with its tests.
- Bad, because a session paused for the session ends an overflowing turn without trying to compact, until the user acts.
  The turn's error says what to do.
- Neutral, because grok-build's 500-character floor and goose's removal steps are taken as their sources set them, not
  tuned for gobble's models.

### Amendment (2026-11-07): F4-1b's record, and the first-byte deadline (accepted)

*~~Proposed for the owner's approval~~ Accepted 2026-11-07 by the owner's "Q6. as recommended", from the owner's "write the pairs, … F4-1b, live streaming: it was waiting on a
go-llmprovider-sdk feature that shipped in v1.19.0. That's well behind the new pin, so it no longer waits on a pin."
(`main` at `f4c0775`, go-llmprovider-sdk pinned at `v1.28.0` by
[0035-PLAN-pin-current-sibling-releases-and-remove-gobble-copies.md](0035-PLAN-pin-current-sibling-releases-and-remove-gobble-copies.md)
P34).*

**What the investigation found.**

* **F4-1b is done.** It was carried out on 2026-10-22 by
  [0031-PLAN-sdk-current-releases-and-adoption.md](0031-PLAN-sdk-current-releases-and-adoption.md) P2, on
  go-llmprovider-sdk `v1.21.0`, under [0031-MADR-sdk-current-releases-and-adoption.md](0031-MADR-sdk-current-releases-and-adoption.md)
  D2 and D3. `llm/provider` wraps each provider with `WithStreamRetry` (`llm/provider/provider.go:214`), and
  `NativeStreaming` comes from the wrapped provider (`:272`). Its record (0031-PLAN, "P2 execution record") has
  `TestStreamIsLive`, `TestFailureAfterFirstDeltaNotRetried` and `TestProviderRetryReported` on each of the four wires
  the ten ids use, and the ten wire tests answering streamed requests as Server-Sent Events. Nothing of
  F4-1b waits on a pin.
* **One of F4-1b's tests was not added.** `TestMidStreamFailure` (`agent/agent_test.go`: a script yields
  `TextDelta{Text: "par"}`, then `llm.ErrUnavailable`; the collected events hold that delta, the error is
  `llm.ErrUnavailable`, and there is no `agent.Message` or `agent.End`) does not exist. 0031-PLAN P2's
  `TestNoResendAfterShown` (`agent/retry_test.go:286-308`) asserts the error and a single request, not the delta's
  delivery or the absence of a message and an end. `TestCutOffReply` covers the view, not the agent's events. The
  0005-PLAN amendment of this date adds it.
* **The first-byte deadline is the only item left waiting on F4-1b** (0005-PLAN F5-1 decision 7, "made with F4-1b's
  live stream"). It was not made when F4-1b landed, and no record says so; the waits listed in later records
  (0005-PLAN, F5-1 to F5-5's "Waiting, named") are as of their dates.
* **What Kilo's deadline does** (Kilo at `58072bd696`, 2026-11-07): `wrapFirstByte`
  (`packages/opencode/src/kilocode/provider/provider.ts:360-418`) bounds the wait for the response body's first byte,
  because "a provider can answer 200 with SSE headers and then never send data" and the connection timeout is cleared
  once headers arrive. Its bound is what is left of the request timeout, `REQUEST_TIMEOUT_MS = 300_000` (`:25`,
  `:336-341`). Once any data arrives, it passes the stream through untouched.
* **What go-llmprovider-sdk `v1.28.0` already bounds.** Its client gives a generation 300 s to its response headers
  (`llmprovider/internal/transport/transport.go:30-44`, `:82`). Every generation body, event stream or JSON, is read
  through a reader whose idle timer starts when the body does and is reset by each read; 300 s with no data cancels the
  request with `ErrIdleTimeout` (`internal/transport/reply.go:10-14`, `:70-76`). That error matches
  `llmprovider.ErrProviderUnavailable` (`internal/wire/post_test.go:110`), which gobble maps to `llm.ErrUnavailable`.
  So a 200 with headers and no data ends after 300 s, as Kilo's does. The SDK exports no option to shorten either
  bound; "callers wanting less set a context deadline" (`transport.go:39`), which bounds the whole reply, not its first
  byte.

**Considered options.**

* **A.** The SDK's bounds are the deadline. Record it, and close the wait. No code.
* **B.** gobble adds its own, shorter first-event deadline, a setting, by cancelling a call's context when no event has
  come.
* **C.** Ask go-llmprovider-sdk for a per-attempt first-event bound that `WithStreamRetry` retries, and adopt it on its
  tag.

**Chosen option: A** (accepted 2026-11-07, Q6), because the hang Kilo's deadline exists to stop cannot happen to gobble: the SDK
bounds both the wait for headers and the wait for the first byte after them, at Kilo's own 300 s.

- Good, because nothing is reimplemented that the SDK already does, as 0004-MADR asks of gobble's libraries.
- Good, because F5-1 decision 7's wait is closed on evidence, not left open in the records.
- Neutral, because the worst case is 300 s to headers and 300 s more to the first byte, where Kilo's counts both from
  the request. Neither is a hang.
- Bad, because a user cannot ask for less than 300 s. B would give that, but its cancellation is the caller's, which
  `WithStreamRetry` does not retry, so a stalled first attempt would end the turn where a retry might succeed. C gives
  it with the retry, and needs an SDK release.

**Q6. The first-byte deadline.** *Recommended: A.* Not chosen: B, for the retry it loses; C, unless the owner wants a
bound under 300 s, in which case C is filed as an issue and adopted on its tag, and B is not done.

*Answered 2026-11-07: "Q6. as recommended". A: the SDK's bounds are the first-byte deadline. 0005-PLAN's F4-1b-1
waits for the owner's word to execute.*
