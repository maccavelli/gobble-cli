---
status: accepted
date: 2026-12-08
decision-makers: repository owner
consulted: "gobble-cli at `e34ef07` (`main`), read-only, with other builders' uncommitted 0085 Phase 1 and 0076 P6 record work in the tree (none of it a file this record cites but the 0076 records, read as they stand); the prompt-queue research of 2026-12-07 (codex `88eff82bd7`, kilocode `6d09546fb0`, opencode `b79bab9157`, pi `356d346e4`, pi-go `3ff552f`, grok-build `2bdd1d6a`, qwen-code `36fc21f5d8`, goose `c546eaa1c`, acp-go-sdk2 `f263ee7`, magic-cli-remote `9ef916f4`); the ACP tool-calls page and the MCP 2025-11-25 elicitation and tasks pages, fetched 2026-12-07; google/jsonschema-go `v0.4.3` from the module cache"
informed: magic-cli-remote (its follow-up record, More Information); the coordinator (the proposed 0076 amendment, More Information)
---
<!-- markdownlint-disable MD013 MD024 MD033 MD036 MD060 -->

# A live prompt queue for everything that asks the user: schema-driven, ordered, batched, durable and session-aware

Associated PLAN: [0086-PLAN-live-prompt-queue-for-everything-that-asks-the-user.md](0086-PLAN-live-prompt-queue-for-everything-that-asks-the-user.md)

*(2026-12-08: `accepted`, on the owner's ruling, AskUserQuestion, quoted exactly with its label: **"Accept both (Recommended)"**,
after six record passes (Amendments A to E). Every row is decided or out of scope; none is open.)*

*(2026-12-08: Amendment A records the owner's rulings of 2026-12-07 and 2026-12-08 and the first review's findings; the record stays
`proposed` with the open rows it lists.)*

## Context and Problem Statement

Everything gobble asks a person goes out the moment it is asked, one request per question, with no notion of which question matters
more, which belong together, or what happens to an unanswered one when gobble stops. With background minions (0076 P6), several
sessions of one tree can ask at once, and the root's own questions can collide with its minions'. This record decides one queue for
every prompt gobble raises: its model, its JSON Schema, how it orders, batches and presents prompts over ACP, how it survives a
process death, and how a client that knows nothing of it keeps working. Lines are `e34ef07`'s unless another revision is named.

### The owner's words

2026-12-07, quoted exactly:

> consider a queue for both permissions prompts, and also open decisions questions. the root agent would present the permissions
> prompts as they are queued and if there are multiple in queue, the root agent could then prompt the user for multiple permission
> questions as a batch rather than 1 at a time sequentially. this would allow for prioritization of user prompts of any sort,
> ordering of prompts based on the ordering of the current work, allow to move root prompts ahead of minions prompts, and overall
> just provide a lot of very beneficial functionality and intelligence around how prompts are surfaced to users from either the root
> agent or the minions. let's do research around this. this could be a first class feature no other agent harness has today. the
> queue would also potentially be durable in the event of session loss, when resumed, the prompts would be retried. we need to design
> the queue to be effecient, clean, and agent/minion session_id aware. we should consider creating a standard jsonv2 schema for
> permissions prompts, and also questions/decisions prompts allowing the root agent to set attributes such as the ordering of the
> prompts, or whether to batch them, or what priority to assign them, etc. this needs to be its own design decision, and include its
> own madr/plan pair based on thorough research and design effort.

2026-12-07, on persistence and performance, quoted exactly:

> i want to ensure for the prompt queue feature/functionality we evaluate multiple options for persistence and performance. i am
> thinking a ring buffer in gobble is the best option, but i am not certain. evaluate multiple options from multiple angles here when
> we start our research for this.

2026-12-07, on a key-value store, quoted exactly:

> if we did add a key value store it would only be buntdb, as i already have experience supporting that. if adding a buntdb instance
> to gobble is even going to be considered we should also consider what other functionality it can provide across the gobble harness
> not just use it for one thing. if it can provide benefit across multiple items then it can be considered. evaluate what is built
> that would benefit by leveraging buntdb, and assess what is in the plans for future builds that would benefit from using it. if
> only the prompt queue is ever going to use it, remove it from scope.

And, relayed by the coordinator the same day: 0076's Q182 is ruled **interim**: the root's own questions share the minions' first
come, first served gate, and move to this design.

### Findings

* **F1. Six direct askers at the root.** Each calls `session/request_permission` on the client connection itself: a tool call's
  permission (`acpserver/question.go:147-191`, `acpPolicy.ask` at `:163-191`, built per prompt at `acpserver/agent.go:1065`), leaving
  plan mode (`acpserver/modes.go:297-305`), a path grant (`acpserver/grants.go:122-129`), the level-5 personality consent
  (`acpserver/personality.go:117-124`), workspace trust (`acpserver/trust.go:105-109`), and the minions' forwarder (F2). Sign-in is
  the one `elicitation/create` (`acpserver/authsignin.go:83`, `:407`), request-scoped because no session exists yet (0051-MADR U8).
  *(2026-12-16, Amendment F: at `3e16518` three of the six go through `askRoot`, and `acpPolicy.ask` is at `:165-193`, built at
  `agent.go:1098`.)*
* **F2. The minions' gate.** `minionClient.gate` is a channel of capacity 1 (`acpserver/minionclient.go:27-29`, `:46`): one forwarded
  question at a time, waiters served first come, first served (0076-MADR R86's fallback). A question resolves once, by the first of
  the client's answer, the run's cancel, the minion's own request ending, or the root no longer live (`:113-162`); one from a minion
  whose root is gone is answered `cancelled`, unsent (`:125-128`, R409). It goes under the root's id, the root-visible ancestor's
  call id (`:200-204`, `:221-226`, R371), its title prefixed with `[<agent>]` and a space, and `_meta.gobble.minion` set (`:205-215`, R48).
  *(2026-12-16, Amendment F: the gate is an `*askGate` type, not a bare channel, and the root's own questions now take it, R420.)*
* **F3. One prompt per session at a time.** *(2026-12-08, Amendment A: plus request-scoped askers, F13, AD14.)* A turn runs its tool calls one after another (`agent/agent.go:1036-1039`), so a session
  has at most one tool call, and so one prompt, waiting at once. A root runs at most `subagents.maxConcurrent` minions per level, 4 by
  default, with as many more waiting, which do not ask (`internal/config/keys.go:151`; `subagent/pool.go:96-103`, one root's pools,
  one per level), and nests at most `subagents.maxDepth`, 2 (`internal/config/keys.go:153`). So one root's tree holds at most
  1 + 2 × `maxConcurrent` open prompts: **9 at the defaults**. *(2026-12-16, Amendment F: the premise "a turn runs its tool calls one
  after another" holds at `3e16518` and changes at 0076 P7, which batches calls.)*
* **F4. Nothing is persisted, nothing times out.** No session entry type holds an open prompt (`session/session.go:26-59`). A
  forwarded question's lifetime is bounded by contexts only (`acpserver/minionclient.go:129-160`); 0076-MADR R79 rules out
  wall-clock timeouts for minions.
* **F5. The session store.** One JSONL file per session; `Open` takes the writer lock and reads the whole file
  (`session/jsonl/store.go:143-170`); an entry joins the log only once it is wholly on disk, one `write` of one line per append
  (`:353-390`, `:439-461`); a file is created only with the session's first user or assistant message, entries before it held in
  memory (`:366-375`); an older version's file is never written (`:343-351`). Appends are not synced: a process kill loses no entry
  `Append` returned for, power loss can lose the tail (0037-MADR D39); a crash harness kills a writer mid-append on every host
  (0037-MADR D40, `session/jsonl/crash_test.go`). The live session stamps each entry as the leaf's child and appends one at a time
  under `appendMu` (`acpserver/agent.go:836-850`). Custom entries of other types are kept verbatim (`session/session.go:24-25`);
  `gobble.prompt` is taken, for the system prompt (`:45-48`).
* **F6. Precedents for derived state.** The minion entries `gobble.minion` and `gobble.minion_end` (`acpserver/minionroll.go:21-22`)
  are read back at load to reconcile interrupted minions (`:303-332`), at the next live prompt.
* **F7. ACP.** `RequestPermissionRequest` has `sessionId`, `toolCall`, `options` and an open `_meta`, and no order, priority, batch or
  deadline member (acp-go-sdk2 `schema/schema.json:340`); `_meta`: "Implementations MUST NOT make assumptions about values at these
  keys". The `cancelled` outcome is owed to "all pending" requests at a turn's cancel (`:6699`), so several may be outstanding; the SDK
  runs each request on its own goroutine (acp-go-sdk2 `docs/architecture.md:617-621`) and sends `$/cancel_request` when a request's
  context ends. The tool-calls page: "Agents SHOULD NOT treat an outcome they don't recognize as approval." Elicitation forms are
  flat: string (single-select with `enum` or `oneOf`), number, integer, boolean, and a multi-select array
  (`ElicitationPropertySchema`, `schema.json:1598`); scope is a session (with an optional tool call) or a request (`:1499`, `:1526`);
  the answer is `accept{content}`, `decline` or `cancel` (`:6887`).
* **F8. No harness or spec has this.** No prompt in ACP, MCP elicitation or tasks, codex, opencode, kilocode, pi, grok-build,
  qwen-code or goose carries an order, priority or batch attribute; none lets a parent reorder its children's prompts or puts a root's
  ahead of a child's; none presents queued prompts together (codex's `request_user_input` puts up to three questions in one call,
  authored by the model). Only goose persists pending prompts and resumes them, derived from the conversation
  (`crates/goose/src/agents/state_machine/tool_confirmation.rs:97-145`, `services.rs:1120-1152`); grok-build states the opposite:
  "Pending interactions are requests, not notifications: they are never persisted." Qwen keeps 512 resolved ids in a FIFO to drop
  duplicate votes.
* **F9. magic-cli-remote.** Its daemon maps each `session/request_permission` to a `permission_request` with its own uuid and keeps
  every pending one in a map (`internal/provider/acpagent/session.go:2642-2698`, `:1463-1500`); a session-scoped form becomes a
  `question_request`, while a URL form, a request-scoped form or a form carrying `_meta` is declined (`elicitation.go:29-58`)
  *(2026-12-08, Amendment B, c2: wrong for `_meta`: magic records a notice and draws the form; it cancels a URL form, another mode, an
  empty request, a request-scoped form and a form with a required field it cannot draw)*. The
  phone shows the first pending of each kind, in insertion order (`apps/mobile/lib/data/chat/chat_models.dart:732`, `:738`). A
  neutrality test forbids provider names, gobble's among them, in that package (`neutral_test.go:16`), so `_meta.gobble.*` is not
  read there; the phone tells a minion's question only by its title prefix.
* **F10. gobble's own client.** The line session answers one request at a time through go-tui-lib's `ask`
  (`internal/cli/permission.go:185-247`), and refuses elicitation (`acpclient/conn.go:391-395`); print mode declines with the
  first reject option (`acpclient/conn.go:545-580`). The TUI mode is a package comment only (`internal/tui/doc.go`).
* **F11. A JSON Schema library is already required.** `github.com/google/jsonschema-go v0.4.3` (`go.mod:14`) validates draft
  2020-12 (its `doc.go`); gobble already commits a schema with a drift test (0018-MADR, `internal/config/testdata/settings.schema.json`).
  `acpext` imports only the standard library (`make check-acpext-deps`, 0042-MADR) and holds names, types and fixed lists
  (`acpext/doc.go:11-13`); `acpext/v0.7.0` is the latest tag, and no record names a later one.

## Decision Drivers

* The owner's request: one queue for permissions and questions, ordered, batched, root ahead of minions, attributes the root sets,
  durable across a session's loss, session-aware, a JSON Schema for its items.
* Plain ACP clients keep working: one standard request at a time, no extension needed. That is the protocol, not compatibility; no
  other backward-compatibility work is done.
* The bound of F3: at most 9 open prompts per root at the defaults. Correctness and durability decide; speed does not.
* One source of truth for what a session holds (F5, F6).
* No new dependency without a record that names it; no new package without amending 0004-MADR's map.
* Testable red first, with plants, on the three hosts.

## Considered Options

* **A. An agent-side queue with standard presentation**: gobble orders and journals every prompt; a plain client gets one standard
  request at a time in the queue's order; a client that offers `_meta.gobble.promptQueue` gets every ready prompt at once as standard
  requests, each tagged with its attributes and its batch in `_meta.gobble.prompt`.
* **B. A new extension protocol**: the same queue, but a batch goes to an offering client as one `_gobble/ask` request carrying the
  items, answered with an array of answers; plain clients as in A.
* **C. Standard only, batches folded into forms**: the same queue; a client with `elicitation.form` gets a batch as one form, one
  single-select property per permission; others one request at a time.
* **D. Client-driven**: gobble sends every prompt at once with its attributes and leaves ordering and batching to the client.

For the queue's structure and persistence, a decision of its own (Persistence and performance): **E1** an in-memory ring buffer;
**E2** ring buffers with a journal in the session file; **E3** a separate queue file; **E4** buntdb, removed from scope by the owner's rule; **E5** an ordered list with
a journal in the session file; **E6** pending prompts derived from the conversation.

For the schema's source of truth: **S-a** a hand-written schema file with hand-written Go types and a drift test; **S-b** the schema
generated from Go types (0018's pattern); **S-c** Go types generated from the schema.

## Decision Outcome

Chosen option: "A", because it is the only option that keeps every answer a standard ACP response (option ids, `_meta.gobble.feedback`,
"always" rules saved exactly as today, per-prompt withdrawal by `$/cancel_request`), gives an offering client real batches and
gobble's order, and leaves a plain client's bytes unchanged but for the order. B duplicates every answer path in a gobble-only method
that magic-cli-remote's neutral package cannot call; C loses the tool call a permission is about and is declined by magic today
(F9; *2026-12-08, Amendment B, c2: magic declines only what it cannot draw*); D makes ordering advisory everywhere and leaves a plain client with several requests at once. For the structure, E5 is
recommended (Q1); for the schema, S-a *(2026-12-08, Amendment A: S-c, by the owner's ruling, AD5)*.

### The queue's model

* **D1. One queue per root session.** A root and every minion of its tree, depth 1 and 2, share the root's queue. Two root sessions
  on one connection have two queues; nothing is queued across sessions (the phone's pending map is per session too, F9).
* **D2. Every asker enqueues.** The six askers of F1, the minions' forwarder among them, build an item and wait on it; the minions' gate
  (F2) is removed, and with it Q182's interim rule. Sign-in (0051) is not queued: it is request-scoped, before any session, its steps
  ordered by one flow, and its `authenticate` request does not survive the process, so nothing could be retried (I14).
* **D3. Items.** An item is one prompt: `kind` (`permission`, `plan_exit`, `grant`, `consent`, `trust`, `question`), the root's
  `session`, an `origin` (the asking session, its depth 0 to 2, a minion's agent and description), `priority` (`urgent`, `high`,
  `normal`, `low`), `order` (an integer, 0 first), `seq` (the root queue's arrival counter), `attempt` (1, then one more per re-ask),
  `batching` (`auto` or `alone`), its `title`, its tool call id, and for a question its questions. Its options are the request's own
  (F1), not the item's.
* **D4. Ids.** An item's id is the id of the `gobble.ask` entry that journals it in the root's file: 8 hex digits from the root's
  tree, never issued twice while the tree lives (0082-MADR BD2). A re-ask keeps the id and raises `attempt`. Producers never choose an
  id, so a duplicate can come only from a file (S9).
* **D5. Order.** Items are presented by the key (priority, depth, order, seq): `urgent` before `high` before `normal` before `low`;
  then the root (depth 0) before depth 1 before depth 2, which is "root prompts ahead of minions"; then `order`; then arrival. The
  defaults: every producer `normal`; the root's own items `order` 0; a minion's items its spawn number in the root (1 for the first
  minion), a depth-2 minion's its depth-1 parent's, so "the ordering of the current work" is the order the root dispatched it.
* **D6. No preemption, no aging.** An item already sent is never withdrawn for a higher one; the higher one goes next. A low item
  waits while higher ones keep arriving; F3 bounds how many can.
* **D7. The gather window.** When the presenter is idle and an item arrives, it waits 50 ms before choosing, so items raised together
  (a fan-out, a root question 10 ms behind a minion's) are ordered and batched together. A presenter that is busy does not wait.
* **D8. Batches.** For an offering client, at each presenter step the ready items, in key order, are cut into batches: a run of
  `auto` items of any kinds, at most 16, or one `alone` item. Every batch of the step is sent at once, each request carrying `_meta.gobble.prompt`
  with the item's attributes and `batch: {id, index, size}`. A batch never grows after it is sent; later items form a later batch.
  `trust` and `plan_exit` are `alone`. A batch is a presentation hint: each item is answered on its own, partly or wholly (N11).
* **D9. A plain client.** One item outstanding per root session, in key order; no batch, no window wait beyond D7's, and no
  `_meta.gobble.prompt`: its requests are byte-identical to today's but for their order.
* **D10. Questions (`ask_user`).** *(2026-12-08, Amendment A: the option counts, multi-select and "other" superseded by AD1 and AD2.)* A new tool, `ask_user`, offered to the root and, per Q6, to minions, raises one `question` item of
  one to four questions, each with a short header (12 characters), a text, two to six options (at most one marked recommended), and
  optionally multi-select or a free-text "other". It may set its item's `priority`, `order` and `batching`; a minion's priority is
  clamped to the ceiling its `minion` call set, `normal` by default (Q4, Q6). Presentation: a client with `elicitation.form` gets one
  session-scoped form per item, scoped to the `ask_user` call, one property per question (a single-select string with `oneOf` titles,
  a multi-select array, `<id>_other` a string); a client without it gets each single-select question as a `session/request_permission`
  (each choice `allow_once`, "Decline" `reject_once`), one at a time; a multi-select or "other" question to such a client is not
  sent, and the tool tells the model "this client cannot show this question; ask it in your reply". An elicitation to a client that
  did not offer the extension carries no `_meta`, since magic declines a form with one (F9). *(2026-12-08, Amendment B, c2: magic draws
  it; the form still carries none, needing none.)*
* **D11. Answers.** A permission's answer is today's: the option chosen, a reject's `_meta.gobble.feedback`, the rules "always"
  saves. A question's accepted content is checked against its form and returned to the model as one line per question,
  `<header>: <label>[, <label>…]`; a decline returns "The user declined to answer." An item settles once, by the first of the client's
  answer, its asker's withdrawal, or the session's close.
* **D12. Settle before release.** On an answer the item's `gobble.ask_settled` entry is appended, then its asker resumes. So an item
  the file shows open was never acted on: its tool call did not run. A kill between the answer and the append re-asks it (at least
  once); a kill after the append and before an "always" rule is saved loses that rule, which the record accepts.
* **D13. Cancellation and close.** An asker whose context ends withdraws its item: one still queued is removed unsent, one
  outstanding is withdrawn by the SDK's `$/cancel_request`; both settle `withdrawn`, and a late answer resolves nothing and saves no
  rule (0076-MADR R127). The root's `session/cancel` withdraws its turn's items and its tree's. `session/close` withdraws every item and
  writes each settle before the log closes. `Agent.Close`, at a quit or a lost connection, writes nothing: its open items stay open,
  to be retried (D15).
* **D14. Timeouts.** *(2026-12-08, Amendment A: confirmed by the owner, AD8.)* gobble sets none (R79's rule, extended to prompts). A client's own timeout answers `cancelled`, which settles the
  item `cancelled` and refuses its asker, as any cancel does.
* **D15. Durability.** `gobble.ask` (the item) is appended before the item is first sent; `gobble.ask_settled {id, attempt, outcome,
  option?, values?, feedback?}` when it settles. Both go to the root's file, a minion's items included. At `session/load` and
  `session/resume` the open items are those on the current path whose `session` is this session and which have no settle; a fork's or
  clone's copies name another session and are history (as 0076-MADR R399). What "retried" means is Q2. Custom entries are neither
  replayed to the client nor sent to the model (rows J13, J14).
* **D16. Failure.** A journal append that fails is logged at warn, and the item is still presented, or its asker still released: the
  live session works, that item loses its durability (as 0076-MADR Q185's first option). A session whose file is not yet written holds
  its entries in memory (F5) and a crash then leaves nothing to resume; an older version's file is never written, and its prompts are
  live only.
* **D17. Bounds.** A root's queue refuses a 65th open item as an error to its asker (a permission: a refusal), logged at error. F3
  makes 9 the default bound, so the cap catches only a defect.
* **D18. Concurrency.** One mutex per queue, never held across an append or a client call; one presenter goroutine per root queue,
  started with the first item and ended with the root; one settle latch per item. Journal appends go through `liveSession.append`
  and interleave with the turn's entries, each whole (0076-MADR R412).

### The JSON Schema

* **D19. Where it lives.** *(2026-12-08, Amendment A: S-a superseded by S-c, the generator, AD5.)* `acpext/promptqueue.schema.json`, draft 2020-12, `$id`
  `https://github.com/maccavelli/gobble-cli/acpext/promptqueue.schema.json`, embedded and returned by
  `acpext.PromptQueueSchema() []byte`, a new copy each call. It is the source of truth (S-a): the Go types in `acpext/prompt.go` are
  written to match it, flat as 0042-MADR's rule asks, and two tests hold them together: in `acpext`, by the standard library, the
  schema's property names equal the types' JSON names both ways; in the root module, google/jsonschema-go validates every golden frame
  and every item each producer builds. S-b is declined because `jsonschema.For` cannot state the enums, bounds, `maxContains` and
  `if`/`then` below without hand edits after it; S-c because a generator would be a dependency.
* **D20. Its definitions.** *(2026-12-08, Amendment A: amended by AD6.)* `Item`; `Question` (`id` `^[a-z][a-z0-9_]{0,31}$`, `header` at most 12, `text` 1 to 1000, `options` 2 to 6,
  `multiSelect`, `other`), `Option` (`value` `^[a-z0-9][a-z0-9_-]{0,31}$`, `label` 1 to 80, `description` at most 300, `recommended`),
  with `contains: {properties: {recommended: {const: true}}, required: [recommended]}` and `maxContains: 1` on `options`; `Origin`;
  `PromptMeta`, the `_meta.gobble.prompt` member, an `Item` without `questions` plus `batch`; `BatchSlot` (`id`, `index` from 0,
  `size` 1 to 16); `AskUserArgs`, the tool's input; and `Settled`, the journal's settle (not on the wire; `outcome` one of `answered`, `declined`, `cancelled`, `withdrawn`, `invalid`,
  `unsupported`, `interrupted`, `error`). `Item` requires `questions`
  when `kind` is `question` and forbids it otherwise (`if`/`then`/`else`). Every object is `additionalProperties: false` for what gobble
  writes; a reader ignores members it does not know (`acpext/doc.go:166-171`). What a schema cannot say is checked in code: unique
  question ids and option values (S5), `index` below `size` (S3).
* **D21. The offer and the contract.** *(2026-12-08, Amendment A: answered only when offered, AD12; the types generated, AD5.)* A client offers `clientCapabilities._meta.gobble.promptQueue: true`; gobble answers
  `agentCapabilities._meta.gobble.promptQueue: true`. Each member is decoded on its own; absent, false or malformed is no offer
  (0082-MADR W3a). `acpext` gains `MetaPrompt = "prompt"`, `PromptMeta`, `PromptOrigin`, `BatchSlot`, `Question`, `QuestionOption`,
  the kind, priority and batching words, the two `promptQueue` members, `PromptQueueSchema`, a doc section "The prompt queue", and
  `testdata/prompt_order.vectors.json`: ordered pairs of `PromptMeta` with the expected comparison, so a client orders as gobble does
  without importing behaviour. They ship in the next minor tag, `acpext/v0.8.0` unless another record takes that tag first.

### State table

| Row | Condition | Status | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- | :--- |
| O1 | The owner's request of 2026-12-07 (quoted above) | decided | this record: D1 to D21 | none (scope) | none |
| O2 | The owner's persistence-and-performance addition (quoted above) | decided | the section "Persistence and performance": six options, judged on fourteen angles; the choice is Q1 | none (scope) | none |
| O3 | The owner's buntdb rule (quoted above) | decided | applied against the persistence inventory: only the queue would use buntdb, so E4 is removed from scope ("buntdb under the owner's rule") | none (scope) | none |
| O4 | 0076 Q182, ruled interim: the root's questions share the minions' FIFO gate | decided | it holds until this record's P2 lands, which removes the gate (D2) | none: 0076 P6a builds and tests the interim rule | none |
| S1 | Every item each producer builds (the six askers of F1, the forwarder among them, and `ask_user`) | decided | it validates against `#/$defs/Item` (D19) | `TestAskSchema_0086/producers` | PS1: the forwarder omits `seq` |
| S2 | The schema's properties and `acpext`'s JSON names | decided *(2026-12-08, Amendment A: superseded by G1 to G3)* | equal both ways (D19) | `TestPromptSchemaTypes_0086` (acpext, stdlib) | PS2: `Order` tagged `rank` in Go only |
| S3 | Golden frames: a permission request and an elicitation with `_meta.gobble.prompt`, the offer, the answer; and `index` not below `size` | decided | strict round trip; each validates; `index >= size` refused by the presenter's own check | `TestFramesRoundTrip` (acpext) gains four frames; `TestAskSchema_0086/frames`; `TestAskBatch_0086/index_below_size` | PS3: `Attempt` given `omitzero` |
| S4 | `ask_user` arguments that fail the schema: 5 questions, 1 option, a label of 81 characters, priority `critical`, `multiSelect: "yes"` | decided | the call is refused with the validator's message; nothing queued, nothing journaled | `TestAskUser_0086/invalid_args` | PS4: arguments validated after the enqueue |
| S5 | `ask_user` with two questions of one id, or two options of one value | decided | refused, naming the duplicate | `…/duplicate_ids` | PS5: duplicates accepted |
| S6 | `ask_user` with two options marked recommended | decided *(2026-12-08, Amendment A: superseded by Y2)* | refused (`maxContains: 1`) | `…/two_recommended` | PS6: `maxContains` dropped from the schema |
| S7 | An item read back with a priority gobble does not know (a newer gobble's) | decided | ranked `normal`, kept verbatim, one warning | `TestAskJournal_0086/unknown_priority` | PS7: an unknown priority ranked `urgent` |
| S8 | A `gobble.ask` read back with an unknown kind, or data that does not decode or validate | decided | not re-asked, one warning naming its id; the other items rebuild | `…/unknown_kind`, `…/bad_data` | PS8: one bad entry aborts the rebuild |
| S9 | Two `gobble.ask` entries with one id, or two settles of one id | decided | the first of each holds; later ones are ignored with a warning | `…/duplicate_ids` | PS9: the last one wins |
| S10 | A settle naming no `gobble.ask` | decided | ignored with a warning | `…/orphan_settle` | PS10: the rebuild fails on it |
| S11 | A malformed offer (`"yes"`, an object, a string `_meta.gobble`) beside a valid sibling member | decided *(2026-12-08, Amendment A: and answered only when offered, GA1)* | no offer; the sibling holds; `initialize` succeeds (D21) | `TestPromptQueueOffer_0086/malformed` | PS11: the whole struct decoded at once |
| S12 | A selected `optionId` that is not among the request's options | decided | the asker is refused, the item settles `invalid`, one warning; never an approval (F7) | `TestAskAnswers_0086/unknown_option` | PS12: an unknown option taken as `allow_once` |
| S13 | An accepted form whose content does not match it (a value not offered with `other` false, a required field missing, a wrong type) | decided | settles `invalid`; the model is told "the client's answer did not match the question" | `…/invalid_form_content` | PS13: the content passed to the model unchecked |
| S14 | An answer after its item settled (after `$/cancel_request`, or a second one) | decided | resolves nothing and saves no rule (D13; R127) | `…/late_answer` | PS14: the late "always" saves its rule |
| S15 | A 65th open item in one root's queue | decided | refused as an error to its asker, logged at error (D17) | `TestAskQueue_0086/cap` | PS15: the cap unchecked |
| S16 | A minion's question when its root is gone or not live | decided | answered `cancelled`, unsent, not journaled (R409 kept) | `…/root_gone` | PS16: enqueued into the dead root's queue |
| S17 | A client that advertised `elicitation.form` refuses the request at run time (an error, "method not found") | decided | the item settles `unsupported`; the model is told as D10's degraded case says; no retry | `TestAskUser_0086/form_refused` | PS17: the refusal retried as a permission request |
| S18 | A minion's question whose header or text claims another origin ("[root] …") | decided | the form's message and every title of a minion's item carry its `[<agent>]` prefix and a space, as R48 does for its permissions | `…/minion_prefixed` | PS18: a minion's form sent unprefixed |
| I1 | The root's tool-call permission (`acpPolicy`) | decided | a `permission` item, depth 0, through the queue | `TestAskPaths_0086/root_permission` | PI1: `acpPolicy` sends directly |
| I2 | Leaving plan mode | decided | a `plan_exit` item, `alone` | `…/plan_exit` | PI2: `modes.go` sends directly |
| I3 | A path grant (`request_permissions`) | decided | a `grant` item | `…/grant` | PI3: `grants.go` sends directly |
| I4 | The level-5 personality consent | decided | a `consent` item | `…/consent` | PI4: `personality.go` sends directly |
| I5 | Workspace trust | decided | a `trust` item, `alone` | `…/trust` | PI5: `trust.go` sends directly |
| I6 | The root's `ask_user` | decided | a `question` item (D10) | `…/question` | none: new, red at the base |
| I7 | A depth-1 minion's question, foreground and background | decided *(2026-12-08, Amendment B: amended by the owner's clarification: checked against the root's grants, then a root prompt tagged with the minion, BD10, M11 to M13)* | a `permission` item, depth 1, its title prefix, call id and `_meta.gobble.minion` as today (R48, R371) | `…/minion_depth1_foreground`, `…/minion_depth1_background` | PI7: the forwarder keeps its own gate |
| I8 | A depth-2 minion's question | decided *(2026-12-08, Amendment B: as I7; queued at the root, not the depth-1 parent, M17)* | depth 2, the depth-1 ancestor's call id and `order` (D5) | `…/minion_depth2` | PI8: a depth-2 item given depth 1 |
| I9 | A client that did not offer the extension | decided | D9: one outstanding per root, in key order, no `_meta.gobble.prompt`; `session.golden` unchanged | `…/plain_client`; `TestSession`'s golden | PI9: the member sent unasked |
| I10 | A client that offered it | decided | D8: batches with `_meta.gobble.prompt` | `…/offering_client` | PI10: one at a time to an offering client |
| I11 | The line CLI and print mode before this record's CLI phase | decided *(2026-12-08, Amendment A: its plant PI11; the CLI phase is K1 to K14)* | a plain client: one at a time, in key order; print mode declines each in turn and never hangs | `…/line_cli_plain`, `…/print_declines`; the `internal/cli` suite | none: guards |
| I12 | The phone through magic-cli-remote, before its follow-up | decided | a plain client: one at a time; an elicitation with no `_meta` (D10); the minion told by its title prefix as today | `…/magic_rules` (an `acptest` client that declines a form carrying `_meta` and answers only the first pending) *(2026-12-08, Amendment B, c2: the client follows magic's real table: it draws a form with `_meta`, cancelling URL, other-mode, empty and request-scoped forms and a form with an undrawable required field)* | PI12: `_meta` added to a plain client's form |
| I13 | gobble's TUI mode | out of scope | no TUI client exists (`internal/tui/doc.go` only) | none | none |
| I14 | A sign-in elicitation (0051) during an open session prompt on one connection | decided | not queued; both outstanding; neither waits on the other (D2) | the `authsignin` suite as built (a guard) | none |
| I15 | Two root sessions on one connection | decided | two queues; a plain client may hold one item of each (D1) | `…/two_roots` | PI15: one queue per connection |
| I16 | A client that advertised `subagents` (0076 spec mode, P10a and P10b) | decided *(2026-12-08, Amendment B: "Spec mode stands, with metadata (Recommended)", Q3's option 1)* | BD10's grant check first (NB1), then a spec client's items at once under each asking session's id, with `_meta.gobble.prompt` when it offered the extension; the queue journals and settles them | `TestAskSpecMode_0086/at_once_with_meta`, `…/journaled` (PLAN P6), and Amendment C's M18, Y18 | PI16: spec items held to one at a time |
| N1 | The order key | decided | (priority, depth, order, seq), as D5 | `TestAskOrder_0086/key` (a table) | PN1: depth compared before priority |
| N2 | The defaults | decided | `normal`; root `order` 0; a minion its spawn number; a depth-2 minion its parent's (D5) | `…/defaults` | PN2: every minion `order` 0 |
| N3 | Attributes the root model sets | decided *(2026-12-08, Amendment B: "Attributes when asking (Recommended)", Q4's option 1, BD3)* | `ask_user`'s `priority`, `order` and `batching`; the `minion` call's `prompts: {priority, order}` for that minion's items, a minion's own priority clamped to it (BD3, Amendment C's BD11) | `TestAskUser_0086/attributes` (PLAN P4); `TestAskOrder_0086/minion_prompts_argument` (PLAN P5); Amendment C's Y17 | PN3: a minion's priority unclamped; PN3b: the `minion` call's `order` ignored |
| N4 | Order vectors for clients | decided | `acpext/testdata/prompt_order.vectors.json`; gobble's comparator agrees with every pair (D21) | `TestPromptOrderVectors_0086` (acpext: they parse; root: they agree) | PN4: the comparator's `seq` tiebreak reversed |
| N5 | A higher item arrives while a lower one is outstanding | decided | no preemption; the higher goes next (D6) | `…/no_preemption` | PN5: the outstanding item withdrawn |
| N6 | A root item arrives while minion items wait and one is outstanding at a plain client | decided | it goes next, ahead of the waiting minion items | `…/root_next` | PN6: first come, first served |
| N7 | Items raised within 50 ms of an idle presenter's first | decided | chosen and batched together (D7); a busy presenter does not wait | `…/window` (a clock seam) | PN7: no window |
| N8 | Batch formation for an offering client | decided | runs of `auto` items up to 16, an `alone` item by itself, all of a step sent at once, `{id, index, size}` on each (D8) | `TestAskBatch_0086/formation`, `…/cap_16`, `…/alone` | PN8: an `alone` item batched with others |
| N9 | Items arriving after a batch was sent | decided | a new batch; a sent batch never grows (D8) | `…/immutable` | PN9: the late item given the sent batch's id |
| N10 | A plain client | decided | never two items of one root outstanding (D9) | `TestAskPaths_0086/plain_one_at_a_time` | PN10: two sent |
| N11 | An offering client answers some items of a batch | decided | each settles alone; the rest stay outstanding | `TestAskBatch_0086/partial` | PN11: settling one settles its batch |
| N12 | A question to a client with `elicitation.form` | decided *(2026-12-08, Amendment A: superseded by Y4)* | one form per item, its properties as D10 | `TestAskUser_0086/form` (golden) | PN12: a multi-select sent as a string |
| N13 | A question to a client without it | decided *(2026-12-08, Amendment A: superseded by Y7)* | single-select as `session/request_permission`; a multi-select or "other" question not sent, the model told (D10) | `…/degrade` | PN13: a multi-select squeezed into permission options |
| A1 | A permission's answer | decided | as today: option, feedback, saved rules (D11) | the 0005, 0029 and 0076 permission suites, green (guards) | none |
| A2 | The order of settle and release | decided | the settle is appended before the asker resumes (D12) | `TestAskAnswers_0086/settle_before_release` (an append seam that records the order) | PA2: released first |
| A3 | A question accepted | decided | one line per question to the model (D11) | `…/question_accept` | PA3: the option values sent instead of labels |
| A4 | A question declined, by the form's `decline` or a degraded question's "Decline" option | decided | "The user declined to answer."; settles `declined` | `…/question_decline` | PA4: a decline returned as a cancel |
| A5 | A `cancelled` outcome, or an elicitation `cancel`, a client's timeout included | decided | settles `cancelled`; the asker refused as today (D14) | `…/cancelled` | PA5: a cancel taken as a reject with feedback |
| C1 | An asker's context ends while its item is queued | decided | removed, never sent, settles `withdrawn` (D13) | `TestAskCancel_0086/queued` | PC1: sent anyway |
| C2 | It ends while the item is outstanding | decided | `$/cancel_request`; settles `withdrawn` (D13) | `…/outstanding` | PC2: no withdrawal |
| C3 | A minion cancelled while its question waits (R127) | decided | as C1 and C2; 0076's R127 tests stay green | `…/minion_cancel`; `TestMinionQuestion_0076/late_always_after_cancel`; *(2026-12-08, Amendment C:)* `…/depth2_parent_cancel` | none: held by PC1, PC2; PC15 |
| C4 | The root's `session/cancel` | decided | its turn's items and its tree's withdrawn | `…/root_cancel` | PC4: only the root's own withdrawn |
| C5 | The root's `session/close` | decided | every item withdrawn, each settle written before the log closes | `…/close` | PC5: the log closed first |
| C6 | `Agent.Close` (a quit, a lost connection) | decided | nothing written; open items stay open (D13) | `…/agent_close_leaves_open` | PC6: settles written at `Agent.Close` |
| C7 | The process killed with items open | decided | on the next `Open` every acknowledged `gobble.ask` without a settle is open | `TestAskCrash_0086/killed_open` (0037 D40's re-run-and-kill harness) | PC7: `gobble.ask` appended after the send |
| C8 | The client's request fails (a transport error) | decided | the error returns to the asker as today (R373); settles `error` | `…/outer_error` | PC8: the failure answered `cancelled` |
| C9 | A journal append fails | decided | presented or released anyway, one warning (D16) | `…/append_failure` | PC9: the presentation blocked on the failed append |
| C10 | A wall-clock deadline on an item | decided | none (D14) | none: A5 holds a client's timeout | none |
| C11 | The root closes | decided | its presenter goroutine ends; none is left | `…/no_goroutine_left` | PC11: the presenter never stopped |
| C12 | An item while the root has no turn (a background minion asking after the root's turn would have ended) | decided | unreachable: the root's turn is held while a run of it is outstanding (0076 R83, R98, R408); an asker outside a turn, such as a `_gobble/*` request's consent, is queued and withdrawn by its own request's context | `TestAskCancel_0086/request_scoped_asker` | none: held by C1 |
| J1 | The journal's entries | decided | `gobble.ask` before the first send; `gobble.ask_settled` at the settle (D15) | `TestAskJournal_0086/entries` | PJ1: no settle entry |
| J2 | A minion's items | decided | journaled in the root's file | `…/minion_in_root_file` | PJ2: in the minion's file |
| J3 | An item's id | decided | its `gobble.ask` entry's id (D4) | `…/id_is_entry_id` | PJ3: a counter of its own |
| J4 | Load or resume with open items | decided | rebuilt from the entries on the current path with this session's id and no settle (D15) | `…/rebuild` | PJ4: the settle ignored |
| J5 | A fork's or clone's copies | decided | history: never re-asked | `…/fork_copy` | PJ5: a copy re-asked in the fork |
| J6 | Open items off the current path (after a navigation) | decided | not re-asked, not settled | `…/off_path` | PJ6: every branch's items re-asked |
| J7 | What "retried on resume" does | decided *(2026-12-08, Amendment B: "Re-ask at the next prompt (Recommended)", Q2's option 1, with BD7)* | BD7: at the next prompt that runs the model, after `claimTurn`, before its first model call, the open root items are re-asked (a fresh call id for a permission), the turn waits, a `cancelled` answer dismisses one, one note to the model | `TestAskResume_0086/reask_next_prompt`, `…/note_once`, `…/always_saved`, `…/dismissed` (PLAN P3); J17 to J19 | PJ7a: re-asked after the model call; PJ7b: the note sent twice |
| J8 | A minion's open items at load | decided *(2026-12-08, Amendment A: at the next live prompt, after `claimTurn`, not at the load, AD13)* | the minion no longer runs (0076 R380): settled `interrupted`, not re-asked, named to the root's model with the root's own (Q2) | `TestAskResume_0086/minion_stale` | PJ8: a dead minion's question re-asked |
| J9 | A kill between the answer and its settle; and after the settle, before an "always" rule's save | decided | re-asked; and not re-asked, the rule lost (D12) | `TestAskCrash_0086/answered_not_recorded`, `…/settled_rule_lost` (kill seams) | PJ9: the settle written after the release |
| J10 | A re-ask | decided | the same id, `attempt` one higher | `TestAskResume_0086/attempt` | PJ10: a new id at re-ask |
| J11 | A prompt before the session's file exists | decided | journaled in memory with the log; a crash leaves no session to resume (D16) | `TestAskJournal_0086/unwritten_session` | none: a guard on the store's rule |
| J12 | A session in an older version's file | decided | presented live, not journaled (D16) | `…/old_version` | PJ12: the append's refusal blocks the prompt |
| J13 | `session/load`'s replay | decided | no update for `gobble.ask` or its settle | `…/replay_silent` | PJ13: replayed as agent text |
| J14 | The history sent to the model | decided | holds no journal entry | `…/not_in_history` | PJ14: the entries turned into messages |
| J15 | A compaction between an item's `gobble.ask` and its settle | decided | both stay on the path; the rebuild pairs them | `…/across_compaction` | PJ15: the rebuild reads only entries after the last compaction |
| M1 | Fan-out: the root and eight minions asking at once | decided | each item once, in key order, under `-race` (D18) | `TestAskQueue_0086/fan_out` (g4, `-race -count=20`) | PM1: the insert outside the mutex |
| M2 | The settle latch: answer, withdrawal and close in every order | decided *(2026-12-08, Amendment A: plants PM2a and PM2b)* | exactly one settles | `…/latch` (a table of orders) | PM2: the latch checked after the append |
| M3 | Journal appends beside the turn's entries | decided | each whole; a reload's history equals the live one (R412) | `…/interleave` | none: held by `appendMu`, R412's PL412 |
| M4 | The queue's mutex and I/O | decided *(2026-12-08, Amendment A: both seams; plants PM4a and PM4b)* | never held across an append or a client call | `…/no_lock_across_io` (an append seam that blocks; a second enqueue completes) | PM4: the append under the mutex |
| M5 | Two open items from one session (unreachable today, F3; parallel tool calls would make it so) | decided | the queue assumes nothing per session: both are ordered by D5's key, `seq` last | `TestAskQueue_0086/two_from_one_session` | PM5: a session's second item replaces its first |
| R1 | 0076 R86's fallback and R102's "first come first served" | decided | become the queue's order; the amendment is proposed under More Information | the tests of P10 and P6 | none |
| R2 | 0076 R127, R371, R373, R409, R48 | decided | kept; their tests stay green | the 0076 question suites | none |
| R3 | 0076 R263: a question takes the CLI's open input | decided | unchanged; the question is the queue's head | 0076's `…/question_takes_prompt` | none |
| R4 | `acpext` | decided | D21's members in the next minor tag; P2 needs it before it builds | g13; `TestFramesRoundTrip` | PS3 |
| R5 | 0004's package map | decided | no new package: the queue is `acpserver`'s | g13 `make archtest` | none |
| R6 | 0037 D39 | decided | the journal is synced no more than any entry | none: a statement | none |
| R7 | magic-cli-remote | decided | a plain client until its own follow-up record; this record edits nothing there | none | none |
| R8 | 0085 Phase 2 and 0076 P6 in `acpserver/agent.go` | decided | the PLAN's P2 starts after both are committed and re-grounds | none: an entry gate | none |
| X1 | Item deadlines | out of scope | D14; a follow-up if a client needs one | none | none |
| X2 | The task board's position as `order` (0076 P7f) | out of scope | a follow-up after P7f; spawn order until then | none | none |
| X3 | Aging | out of scope | D6; F3 bounds the wait | none | none |
| X4 | One queue across sessions or connections | out of scope | D1 | none | none |
| X5 | A secret question | out of scope | `ask_user` has no secret field; credentials go through 0051 only | none | none |
| X6 | The queue proposed to ACP upstream | out of scope | a follow-up once it has run (More Information) | none | none |
| Q1 | The queue's structure and persistence | decided *(2026-12-08, Amendment B: "Sorted list + session journal (Recommended)", E5)* | E5: a sorted list per root, journalled in the root's session file | as M1 to M5 and J1 to J16 | as theirs |
| Q2 | What "retried on resume" does | decided *(2026-12-08, Amendment B: "Re-ask at the next prompt (Recommended)", J7, BD7)* | as J7 | as J7 | as J7 |
| Q3 | The queue and 0076's spec mode | decided *(2026-12-08, Amendment B: "Spec mode stands, with metadata (Recommended)", I16)* | as I16 | as I16 | as I16 |
| Q4 | What the root model can set | decided *(2026-12-08, Amendment B: "Attributes when asking (Recommended)", N3, BD3)* | as N3 | as N3 | as N3 |
| Q5 | The line CLI's batch view | decided *(2026-12-08, Amendment A: by the owner's card ruling, AD9)* | AD9 and BD9: the CLI's cards | as K1 to K19 | as theirs |
| Q6 | `ask_user` for minions | decided *(2026-12-08, Amendment B: "Root only", not the recommended option, BD2, Y12; Amendment C: superseded, BD11)* | Amendment C's BD11 (supersedes "Root only"): minions ask decisions through their root | as Y14 to Y18 and M7 | as theirs |

Rows: 108. Decided 92 (O1 to O4, S1 to S18, I1 to I12 and I14 to I15, N1 to N2 and N4 to N13, A1 to A5, C1 to C12, J1 to J6 and J8 to
J15, M1 to M5, R1 to R8); out of scope 7 (I13, X1 to X6); open 9: Q1 to Q6, and I16, N3 and J7, which point at Q3, Q4 and Q2. The
record is `proposed`. *(2026-12-08, Amendment A: recounted at its end.)* Rows S17, S18, C12, J15 and M5 were added by the review's question "which case is missing?".

### Consequences

* Good, because every prompt in a tree is ordered by one rule the client can read, the root's ahead of its minions'.
* Good, because an offering client gets real batches while every answer stays a standard response.
* Good, because a prompt open when gobble dies is in the file, and Q2 decides what is done with it.
* Neutral, because a plain client sees the same requests, one at a time as before, in a different order.
* Bad, because every prompt costs two journal lines in the root's file.
* Bad, because a multi-select or free-text question cannot reach a client that has neither the form capability nor the extension.

### Confirmation

The PLAN's phases: every decided row's test red at its base or from its plant; every plant caught; the gates of 0076-PLAN's set; the
schema validated by google/jsonschema-go and seen failing on a planted break; `code-reviewer` within two passes.

## Persistence and performance

### The load

At the defaults one root's tree holds at most 9 open prompts (F3); each item is about 1 to 3 KiB of JSON; prompts arrive at the pace
of tool calls and are answered at a person's pace, seconds to minutes. Ordering 9 items is nanoseconds whatever the structure. A
journal line is one `write` of a few KiB (F5), by estimate tens of microseconds; nothing on this path is hot. Load reads the whole file already
(`session/jsonl/store.go:158`), so rebuilding the queue is one pass over entries already in memory. **What the PLAN's P3 measures:**
`BenchmarkAskQueue_0086` (enqueue, order, settle, with the journal on a temporary file; ns/op and allocations) and the fan-out test's
enqueue-to-send latency over 1,000 rounds of nine askers; the record expects a p99 under 1 ms on this Mac, and the execution record
quotes the numbers. If the p99 is above 1 ms, P3 stops and the owner is asked.

### The options

* **E1. An in-memory ring buffer only**, fixed capacity: the owner's leading idea.
* **E2. Ring buffers, one per priority class, FIFO within a class, with a journal** of `gobble.ask` and `gobble.ask_settled` entries
  in the session file, rebuilt on load.
* **E3. An ordered list with a separate per-session queue file** (append-only JSONL, rewritten to its open items on each settle).
* **E4. buntdb** (`github.com/tidwall/buntdb`), an embedded key-value store with an append-only file, one per store. **Removed from
  scope** by the owner's rule ("buntdb under the owner's rule", below); kept in the table so its costs stay on record.
* **E5. An ordered list** (a slice kept sorted by D5's key; 9 items need no heap) **with E2's journal in the session file.**
* **E6. Derived from the conversation** (goose, F8): an open prompt is a tool call with no result and no recorded decision.

| Angle | E1 ring only | E2 rings per class + journal | E3 list + queue file | E4 buntdb | E5 list + journal | E6 derived |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| Durability and crash consistency | none: a kill loses every open prompt | a kill loses no acknowledged entry (0037-MADR D39, D40); power loss can lose the tail | as E5 for appends; a kill mid-rewrite needs a rename, so a torn rewrite is a new case | its own append-only file, synced each second by default (`buntdb.go:105-108`, `:152`); a second file to keep consistent with the session's | as E2 | as the session file, but the attributes and a question's text are not in it |
| Resume and replay | nothing to resume | rebuild in one pass over loaded entries | read a second file, reconcile it with the session file (a settle in one, a tool result in the other) | open the store, reconcile with the session file | as E2 | a call with no result may have been running, not asking: wrong re-asks |
| Idempotent retry; answered-not-recorded | none | D12's order in one file | two files: the answer's record and the tool's result can disagree after a kill | as E3 | D12's order in one file | none: no answer record |
| Order, priority, reorder, batch | FIFO fights D5; reorder is a copy | priority by class; depth, `order` and `seq` inside a class need a scan, and a withdrawal mid-ring (C1) a tombstone | sorted insert, O(n) with n at most 9 | ordered index by key, then the same in-memory list for presentation | sorted insert, O(n) with n at most 9 | none |
| Capacity, bounds, back-pressure | a full ring must drop, block or refuse | a full class ring refuses: a new failure mode F3 makes needless | D17's cap | D17's cap; the file grows until shrunk | D17's cap | unbounded |
| Hot-path latency | lowest | one line write | one line write, plus a rewrite per settle | a transaction and its sync | one line write | none |
| Concurrency | ring index under a mutex (several producers) | as E1, per class | one mutex; the file under its own lock | buntdb's own lock beside the queue's | one mutex, never across I/O (D18) | none |
| Multi-session, depth 2 | per root | per root, root's file | per root, one file per root | one store per process or per root; a store shared by sessions needs keys by session | per root, root's file | per session: a minion's calls are in its own file |
| One source of truth; fork and clone | n/a | one file; copies are history (J5) | two files; a fork must copy or drop the queue file | two stores; a fork must copy or drop keys | one file; copies are history | one file |
| Windows file semantics | n/a | the store's `O_APPEND` path, already tested on Windows (0037-MADR D37) | a rewrite-and-rename beside an open handle; a new extension, since `*.jsonl` is globbed as a session (`store.go:102-125`) | one process owns the file: buntdb has no cross-process lock, and mcp-buntdb's wrapper degrades every other process to memory | as E2 | as the store |
| Dependency and maintenance | none | none | none | a new module, a record naming it, `go.sum`, its upgrades | none | none |
| Testability | deterministic | deterministic; crash harness reused | a second crash harness | the store's behaviour under kill to prove | deterministic; crash harness reused (C7, J9) | needs a turn-resume model |
| The owner's ring buffer | is it | is it, per class | not used | not used | not used (below) | not used |
| Meets the request | no: not durable | yes, with costs inside a class | yes, with a second file | removed from scope by the owner's rule | yes | no: attributes and questions lost |

### Why not the ring buffer, and where it would fit

A ring buffer's strengths are a fixed allocation and cheap FIFO between one producer and one consumer. Here producers are many
(D18), the order is a four-part key, not arrival (D5), an item leaves from the middle when its asker withdraws (C1), and F3 already
bounds the size, so a fixed capacity adds a refusal no real load reaches. The one place a bounded ring earns its keep is remembering
settled ids to drop a late or duplicate answer, as qwen's 512-id FIFO does (F8); in option A no message from the client names an item
id, the SDK drops a response to a request it no longer holds, and D18's latch settles once, so no such memory is needed. Were option
B chosen, a ring of the last settled ids would be its dedup.

### buntdb under the owner's rule

The owner's rule: "if only the prompt queue is ever going to use it, remove it from scope." The coordinator's persistence inventory of
2026-12-07 (every file, entry and in-memory store gobble keeps, built or planned, at `e34ef07`'s records) was read against it. No
built or planned item but the queue would gain from buntdb, for three reasons that cover every item:

* **Session state belongs in the session file.** The minion entries (`acpserver/minionroll.go:15-24`), 0076 P6's reports, P7f and
  P7g's task board (`gobble.task` appended under the parent's append lock and rebuilt by replay), P7h's context resets and P14's restart
  all journal in the session's JSONL, by those records' decisions; sessions are Pi v3 JSONL by 0005-MADR ("Pi compatibility where Pi's
  formats are data: session v3"). Moving any of them, or the queue, to buntdb splits one session across two stores.
* **Shared state is shared across processes, and buntdb is not.** gobble runs several processes at once: the CLI, several `gobble
  acp`, `gobble auth`, completion, which is why a session file has a writer lock (`session/jsonl/store.go:151-156`) and
  `auth.json` a lock with a 30 s wait (`internal/auth/store.go:26-28`). Its cross-process files (auth, clients, host id, trust, permission rules,
  settings, kept listings, the models.dev copy, observations, recent models, refusals, history) are each a small file, locked or
  replaced whole. buntdb opens its file with no lock (`buntdb.go:161`); the fleet's wrapper, mcp-buntdb, gives one process the file and
  "all concurrent peer processes safely operate in memory" (its `README.md:22`), so a second gobble's writes would not be shared. The
  in-memory items (quota marks, the steering queue, 0076 P7b's claims, whose cross-process gap 0076 records as a follow-up) would need
  that sharing to gain anything.
* **The one keyed cache that asked has decided.** 0072-MADR weighed buntdb for the models.dev copy, at the owner's question, and chose
  "a JSON file written whole by a rename": "C adds a dependency and a file format for one document a rename already writes atomically".

So only the queue would use it, and E4 is removed from scope. Were a later record to make cross-process state shared through one
store, buntdb would come back there, under a record naming it; it would not be this queue's to bring in. Q1 compares the rest.

### Recommendation

E5: the order the request needs, one source of truth in the file gobble already writes, recovery and crash tests already built (F5,
F6), no dependency. Its cost is two custom entry types and the rule that copies are history. It is Q1's first option, for the owner,
since it sets the owner's leading idea aside.

## Pros and Cons of the Options

### A. An agent-side queue with standard presentation

* Good, because every answer stays a standard response, so `question.go`'s option, feedback and rule logic is unchanged (A1).
* Good, because a plain client's bytes are unchanged but for order (I9), and magic needs nothing to keep working (I12).
* Good, because each item is withdrawn on its own by the SDK's `$/cancel_request` (C2).
* Neutral, because a batch is a hint: a client may still answer item by item.
* Bad, because an offering client holds several requests at once and must group them by `batch.id`.

### B. A new extension protocol

* Good, because a batch is one message, answerable atomically.
* Bad, because every kind's answer is duplicated in a gobble-only shape, and per-item withdrawal needs a notification of its own.
* Bad, because magic-cli-remote's neutral package cannot call a gobble method (F9), so the follow-up grows.

### C. Standard only, batches folded into forms

* Good, because no extension at all.
* Bad, because a permission loses its tool call, diff and "always" options, and its feedback.
* Bad, because magic declines a form with `_meta` (F9), and gobble's own client refuses elicitation (F10). *(2026-12-08, Amendment B,
  c2: magic draws a form with `_meta`.)*

### D. Client-driven

* Good, because gobble sends at once and keeps no presenter.
* Bad, because a plain client holds several requests at once, and the root-first rule holds only where a client implements it.
* Bad, because durability is still gobble's to build.

### E1 to E6

As the table in "Persistence and performance".

### S-a. A hand-written schema, hand-written types, a drift test

*(2026-12-08, Amendment A: not chosen; the owner chose S-c, AD5.)*

* Good, because the schema says everything 2020-12 can, and `acpext` stays standard-library only.
* Bad, because two artefacts are written by hand; S2's test holds them together.

### S-b. The schema generated from Go types

* Good, because one artefact.
* Bad, because enums, bounds, `maxContains` and `if`/`then` are hand edits after generation.

### S-c. Go types generated from the schema

* Bad, because a generator is a new dependency, and its output must still be flat (0042-MADR). *(2026-12-08, Amendment A: no longer
  holds: the generator is this repository's own standard-library script, and it writes flat types, AD5.)*
* Good, because the schema is the one source, and drift is a gate (AD5; the owner's ruling, chosen).

## More Information

### Open cases

Each: three options, the recommended first, each with its cost.

* **Q1. The queue's structure and persistence (O2, O3).**
  1. *(Recommended)* E5: a sorted list per root and the journal in the root's session file. Cost: the owner's ring buffer is not
     used; two custom entry types; copies in a fork are history.
  2. E2: a ring buffer per priority class, FIFO within it, with the same journal. Cost: root-ahead-of-minion and `order` hold only
     between classes unless each pick scans the ring; a withdrawal leaves a tombstone; a full class ring is a new refusal.
  3. E3: a sorted list and a per-session queue file. Cost: two files to keep consistent after a kill; a rewrite-and-rename on
     Windows; a file extension the store's globs skip; forks must copy or drop it.
* **Q2. What "retried on resume" does (J7).** *(2026-12-08, Amendment A: its sub-cases are RA9.)*
  1. *(Recommended)* At the session's next `session/prompt`, before its first model call, every open root item is presented again
     (one batch for an offering client), and the turn waits for each to settle; a `cancelled` answer dismisses one. Each answer is
     recorded, an "always" saves its rule, and the model's first request carries one note: "While gobble was stopped you asked: …; the
     user answered: …. The call was not run; make it again if it is still needed.", with J8's minion items listed. Cost: the blocked
     call is not run for the model; one note message, entered as 0076's queued messages are.
  2. Resume the turn, as goose does: re-run the blocked call with the answer and continue the model loop with no prompt, through a new
     `_gobble/resume_turn`. Cost: a turn the client did not start is outside ACP's turn model; a large change to `Prompt`.
  3. Re-ask at once after `session/load` answers, outside any turn. Cost: a request outside a turn, which the phone clears at turn's
     end (F9) and other clients may not show.
* **Q3. The queue and 0076's spec mode (I16).** R86 sends a spec client's minion questions at once, each under its minion's id.
  1. *(Recommended)* R86 stands: a spec client gets every item at once under its session's id, each with `_meta.gobble.prompt` when it
     offered the extension, and orders them itself by the vectors (N4). Cost: root-first holds at a spec client only where it orders.
  2. The queue governs spec mode too: one at a time, or batches, under each minion's id. Cost: R86, an owner ruling (Q4 of 0076),
     is reopened; a spec client waits on gobble's order.
  3. Spec mode as R86, without `_meta.gobble.prompt`. Cost: a spec client cannot order as gobble would.
* **Q4. What the root model can set (N3).**
  1. *(Recommended)* Attributes on the calls that raise prompts: `ask_user`'s `priority`, `order` and `batching`; and on a `minion`
     call, `prompts: {priority, order}`, the ceiling and order of that minion's items. Cost: no reordering of items already waiting.
  2. Option 1, and a `prompts` tool that lists waiting items and re-ranks them. Cost: one more tool in every root request; a re-rank
     races the presenter; the model may churn the queue.
  3. None: gobble's defaults only (D5). Cost: the owner's "allowing the root agent to set attributes" is not met.
* **Q5. The line CLI's batch view.** *(2026-12-08, Amendment A: decided by the owner: cards, one at a time, AD9; the options below are history.)* It answers one request at a time through go-tui-lib's `ask` (F10).
  1. *(Recommended)* The line CLI offers the extension and draws a batch as one block: a header "N questions", then each item through
     `ask` in order, with one extra choice on each, "the same for the remaining N", and it gains `elicitation.form` for questions.
     Cost: composition in gobble, not copied behaviour; `ask`'s option rows grow by one.
  2. Wait for a batch view in go-tui-lib (a record there first); the CLI stays a plain client until then. Cost: no batches in the
     terminal until go-tui-lib ships it.
  3. The CLI stays a plain client. Cost: gobble's own client never shows the feature; questions beyond single-select never reach it.
* **Q6. `ask_user` for minions.**
  1. *(Recommended)* Offered to minions as to the root, a minion's priority clamped to its ceiling (Q4), `normal` by default. Cost: a
     minion can interrupt the user, within its ceiling.
  2. The root only; a minion asks through its report. Cost: a minion that needs a decision stops and reports, and its parent asks.
  3. Offered to minions, their items always `low`. Cost: a needed decision waits behind every other prompt.

### The proposed amendment to 0076, for the coordinator to carry

R86's fallback and R102's "first come, first served" become "in 0086-MADR's queue order (D5)"; Q182 closes when this record's P2
lands (O4); the minions' gate (`acpserver/minionclient.go:27-29`) is removed in that phase, which is 0086's, not 0076's. Spec mode
(R86's first half) waits on Q3.

### magic-cli-remote's follow-up

*(2026-12-08, Amendment A: the owner's requirements for it are AD7's R-M1 to R-M7; what gobble exposes is GA1 to GA9.)*

A record in that repository, its next free number, decides how it offers `_meta.gobble.promptQueue`, where the gobble-specific
reading lives so its neutrality test holds (F9), how its wire carries batch, priority and origin to the phone (its wire schema is
draft 2020-12 too), and how the phone draws a batch with per-item and all-at-once answers. Until then it is a plain client (I12).

### Follow-ups

The queue as an ACP proposal upstream (X6), once it has run; item deadlines (X1); the task board's position as `order` (X2).

### Evidence index

| Claim | Source |
| :--- | :--- |
| F1 | `acpserver/question.go:147-191`; `acpserver/agent.go:1065`; `acpserver/modes.go:297-305`; `acpserver/grants.go:122-129`; `acpserver/personality.go:117-124`; `acpserver/trust.go:105-109`; `acpserver/authsignin.go:83`, `:407` |
| F2 | `acpserver/minionclient.go:27-29`, `:46`, `:113-162`, `:125-128`, `:200-215`, `:221-226` |
| F3 | `agent/agent.go:1036-1039`; `internal/config/keys.go:151`, `:153`; `subagent/pool.go:96-103` |
| F4 | `session/session.go:26-59`; `acpserver/minionclient.go:129-160`; 0076-MADR R79 |
| F5 | `session/jsonl/store.go:143-170`, `:343-390`, `:439-461`; 0037-MADR D39, D40; `acpserver/agent.go:836-850`; `session/session.go:24-25`, `:45-48` |
| F6 | `acpserver/minionroll.go:21-22`, `:303-332` |
| F7 | acp-go-sdk2 `f263ee7` `schema/schema.json:340`, `:1499`, `:1526`, `:1598`, `:6699`, `:6887`; `docs/architecture.md:617-621`; ACP tool-calls page (2026-12-07) |
| F8 | the 2026-12-07 research: goose `tool_confirmation.rs:97-145`, `services.rs:1120-1152`; grok-build `pending_interaction.rs:1-7`; codex `request_user_input_spec.rs:11-70`; qwen-code `permissionMediator.ts:58-75` |
| F9 | magic-cli-remote `9ef916f4` `internal/provider/acpagent/session.go:1463-1500`, `:2642-2698`; `elicitation.go:29-58`; `neutral_test.go:16`; `apps/mobile/lib/data/chat/chat_models.dart:732`, `:738` |
| F10 | `internal/cli/permission.go:185-247`; `acpclient/conn.go:391-395`, `:545-580`; `internal/tui/doc.go` |
| F11 | `go.mod:14`; jsonschema-go `v0.4.3` `jsonschema/doc.go`; 0018-MADR; `acpext/doc.go:11-13`; `make check-acpext-deps`; `git tag -l 'acpext/*'` |
| E4's removal | the coordinator's persistence inventory of 2026-12-07 (sections A, B, D); `session/jsonl/store.go:151-156`; `internal/auth/store.go:26-28`; `acpserver/minionroll.go:15-24`; tidwall/buntdb `v1.4.0` `buntdb.go:105-108`, `:152`, `:161`; mcp-buntdb `README.md:22`; 0072-MADR Decision Outcome; 0005-MADR (Pi v3 sessions) |

## Amendment A, 2026-12-08 (record pass 2): the owner's rulings and the review

**Why.** The owner ruled on the design on 2026-12-07 and 2026-12-08, revising an earlier set of rulings, which this record does not use;
an independent review of the first pass returned three blockers, six ambiguous rows and smaller fixes. The review's ambiguous rows
are named RA4 to RA9 here (its A4 to A9), since this record's A4 and A5 are answer rows. Text above that this amendment
changes is annotated in place, not rewritten; where the two differ, this amendment holds.

### Owner rulings, 2026-12-07 and 2026-12-08

Relayed by the coordinator; the owner's words are quoted exactly where the coordinator quoted them.

* **On decisions:** "1. option one, recommended. 2. option two. 3. option three. 4. other, with text input capability for user input."
  Exactly three model-written options, at most one recommended and it listed first, and a fourth, always "Other…", with a free-text
  field.
* **On permissions:** the owner first asked for three options, then: "i want to keep the 8 choice permissions prompt options. but i want
  them presented in a clean, intuitive, user friendly manner." And: "Optional reason after Decline (Recommended)".
* **On the schema:** "S-c, it looks more complicated up front, but the most idiomatic and robust design is to implement a generator for
  this schema."
* **On plain clients:** "for clients (IDEs, other non magic-cli-remote consumers) these prompts should adhere to, and follow, ACP
  standard practice to ensure compatibility."
* **On magic-cli-remote:** "i want all possible additional functionality via the API, and enhanced prompt support on the phone app so
  it surfaces a chip in the UI with question(s) or permission ask(s) so the user can select their response from the options. if the
  user response is other, there should be a text input field on the bottom of the chip the user can type into, which will get sent back
  via session chat to gobble" … "in the phone app, these would be a popup card with the 3 options presented and a select "button" to
  allow the user to choose which." Later: "optimizing the phone app to support cards for permissions and decisions prompts with
  multiple choice capabilities and for decisions the 4, other field, with a text input on the card that gets passed back to the
  session".
* **On the line CLI:** the owner rejected a table-and-syntax summary ("not attractive to look at, and not intuitive to use") and accepted
  the card direction ("it seems better aligned yes, proceed"); the card mechanics go to go-tui-lib first ("go-tui-lib record, then
  gobble (Recommended)"), a record expected to be go-tui-lib's `0032`, drafted in parallel.
* **On time:** "for both permissions prompts and decision questions, there should be no timeout applied, they should pause work until
  the user selects."

### Further findings

* **F12. Today's permission question.** A tool call's question offers up to eight options, allow and reject × once, session, project,
  everywhere, with ACP's kinds (`acpserver/question.go:14-30`, `:56-85`); "always" answers save through `remember` to the session's
  layer, the project store `permissions.json` in gobble's config directory, or the global rules (`acpserver/rules.go:245-300`;
  `permission/store.go:18-20`). A reject's reason comes back in the response's `_meta.gobble.feedback` (`question.go:185-189`), which
  gobble's client sends from its `[f]` key (`internal/cli/permission.go:241-247`). The full title, the patterns an "always" saves and
  whether a "never" hides the tool ride in `_meta.gobble` (`question.go:98-145`).
* **F13. A request can ask while a turn runs.** `_gobble/set_personality` switches the voice inside its own request and may ask the
  level-5 consent there (`acpserver/personality.go:273-283`), beside a running turn's prompt. So F3's bound is 9 plus the requests in
  flight that ask, all under D17's cap of 64.
* **F14. The review's readings at `e34ef07`.** *(2026-12-16, Amendment F: `Agent.Close` now runs `endRuns` before `endTurns`, within one
  deadline, and its lines moved.)* A lost connection ends every turn through `endTurns` (`acpserver/agent.go:548-556`), whose
  contexts end the askers', and the SDK's connection context ends at the peer's disconnect (acp-go-sdk2 `v1.38.0` `connection.go:536-540`),
  so D13's withdrawals would write `withdrawn` before C6's "nothing written" can hold (B1). *(2026-12-08, Amendment B, c1: `endTurns`
  cancels only minion turns; the root's turn ends through its request's context; B1 keys on the connection's end.)* Only `RequestPermission` crosses the minion
  link: `minionClient` has no `CreateElicitation`, and the internal client advertises only `fs` and `terminal`
  (`acpserver/minion.go:68-71`), so a minion's item loses its kind, attributes and any form (B2). An "always" answer saves its rule
  (`question.go:156-177`) but nothing re-checks the items already waiting that the rule now covers (B3). magic-cli-remote answers
  `cancel` to a form it cannot draw (its `elicitation.go:41-60`, `:291`) (RA6).
* **F15. ACP elicitation can carry "Other" with text, by the standard.** An `ElicitationSchema` is an object of primitive properties: a
  string that is a single-select by `oneOf` of `EnumOption {const, title}`, with an optional `default`, and a plain string (acp-go-sdk2
  `schema/schema.json:1541`, `:1598`, `:1801`); the
  SDK keeps the properties' order (`PropertyOrder`), which magic reads. A form with a `choice` single-select of four titled values and
  an optional `other` string is within that subset. The subset has no conditional requirement, so "text required when Other" is
  gobble's check, not the form's.

### The amended decisions

* **AD1. Decision prompts (supersedes D10's option counts, multi-select and "other").** `ask_user` raises one `question` item per
  question (one to four questions a call), each with exactly three model-written options; at most one is recommended, and only the
  first may be (`prefixItems` for the first, `items: {not: recommended}` for the rest, which also bounds it at one). Every decision
  carries a fourth choice, "Other…", with free text, which the model does not write. *(2026-12-08, Amendment B: exactly one
  recommended, always first, BD1.)* Multi-select is gone. A call with other than
  three options, or a recommendation not first, is refused with a stated error, checked in code before the schema so the message is
  gobble's: "ask_user: each question needs exactly three options; it had N" and "ask_user: only the first option may be recommended;
  put the recommended option first".
* **AD2. A decision over ACP, by the standard (supersedes D10's form mapping).** To a client with `elicitation.form`: one
  session-scoped form per item, scoped to the `ask_user` call, with two properties in this order: `choice`, a string with `oneOf` of the
  three options and `{const: "other", title: "Other…"}`, required, its `default` the recommended option's value when there is one; and
  `other`, an optional string titled "Other…: your answer". Spec-standard by F15. `choice: "other"` returns "Other: <text>" to the model,
  or "The user chose Other and typed nothing." for an empty text; a text given with another choice is returned beside it,
  "<label> (the user added: <text>)". To a client without `elicitation.form`: one `session/request_permission` per item with the three
  options (kind `allow_once`) and "Decline" (`reject_once`), as `exit_plan_mode` already asks a decision (F1); "Other…" is not offered,
  since a standard permission request carries no text.
* **AD3. Permissions keep their eight choices (D11 confirmed; the owner's ruling).** A tool call's question stays 0029-MADR's eight
  options with their ACP kinds; `plan_exit`, `grant`, `consent` and `trust` keep theirs. The grid is presentation, a client's: the wire
  does not change. A Reject choice may carry a reason: a client that offered the extension sends it in `_meta.gobble.feedback`, as
  today's `[f]` does, and gobble returns it to the model as today; an empty reason is none. A plain client sends none, by the standard.
* **AD4. Plain clients get ACP's standard practice only (the owner's ruling).** Every request a plain client gets is a standard
  `session/request_permission` or a standard `elicitation/create`, answerable with no gobble member; whatever `_meta` it carries is
  ignorable (F7), and a plain client's form carries none (D10).
* **AD5. The generator (S-c; supersedes D19's S-a and S2's test).** `scripts/gen_promptq.py`, Python 3.12 standard library, reads
  `acpext/promptqueue.schema.json` and writes `acpext/prompt_gen.go` (the wire types and their words) and `acpserver/askjournal_gen.go`
  (the journal's `Settled`, whose definition carries `"x-go-package": "acpserver"`), each flat (0042-MADR), each headed
  `// Code generated by scripts/gen_promptq.py; DO NOT EDIT.`, then `gofmt` run by argument list. It accepts only the subset of JSON
  Schema the file uses (objects, strings with `enum` or `pattern`, integers with bounds, booleans, arrays, `$ref`, `prefixItems`,
  `if`/`then`/`else` read as documentation) and refuses anything else, naming its schema path. `--check` regenerates in memory and exits
  1 naming each file that differs. Chosen over a Go generator under `tools/` because the fleet's rule is Python standard library for
  tooling, magic-cli-remote's `scripts/wiregen.py` is the same pattern over the same draft (its phone side can follow it), and a Go
  generator would need a module or a `tool` requirement that reads one module's schema into another's types; the Python ignore rules
  are already in `.gitignore`.
* **AD6. The schema's definitions, amended (D20).** `Question` drops `multiSelect` and `other`; `options` is exactly three; the
  "Other…" choice is not in the item, being fixed. `Settled.outcome` gains `other`. `Option.recommended` holds only on the first.
* **AD7. The magic-cli-remote follow-up's requirements (the owner's ruling).** That record, magic-cli-remote's next free number, must:
  (R-M1) offer `_meta.gobble.promptQueue` and read every member AD10 lists, outside its neutral package; (R-M2) surface each permission
  ask and decision as a chip with its options selectable, a batch as one chip with each ask; (R-M3) draw a permission as a card with
  the eight choices and the optional reason field after a Reject; (R-M4) draw a decision as a popup card with the three options, the
  recommended first, a select button, and "Other…" with a text field at the bottom of the card; (R-M5) send the text back to gobble in
  the answer (AD11) and show it in the session chat as the user's words; (R-M6) apply no timeout to a gobble prompt (its
  `PermissionTimeout` off for them); (R-M7) show the asker, root or minion by name, from `origin`.
* **AD8. No timeout (the owner's ruling; D14 confirmed).** No prompt is settled by time. D7's window delays the choice of what to send,
  never an answer; `closeWait` bounds minion turns at a close, and a close withdraws prompts because the user closed, not because time
  passed; X1 stays out of scope. A client's own timeout (magic's, until R-M6) answers `cancelled`, which A5 handles as any cancel.
* **AD9. The line CLI's cards (the owner's ruling; decides Q5).** gobble's line client offers the extension and shows its prompts one
  at a time as cards while the agent is paused: a status line `⏸ Agent paused · N prompts need you ● ○ ○ ○`; each card headed
  `Permission · i of N` or `Decision · i of N` with the asker (the root, or the minion's name); ↑↓ (and ←→ inside the grid) move the
  highlight, digits pick (1 to 8 for a permission, 1 to 4 for a decision), Enter selects, Tab and Shift-Tab go to the next and previous
  prompt (a skipped one stays waiting), `?` shows the details (the full command or diff), Esc leaves the prompt unanswered and waiting
  (Tab returns to the first waiting card); the highlight starts on Allow · once, or on the recommended option; "Other…" turns its row
  into an inline text field (Enter submits, Esc goes back); a Reject choice opens a one-line `why? (enter to skip)` field; the last
  answer prints `✓ N answered · … ▶ agent resuming`. A permission is a 2×4 grid, columns once, session, project, everywhere, rows Allow
  and Reject, with `“Always” saves: <pattern>` under it from `_meta.gobble.saves`; when the grid is wider than the terminal it stacks
  into a list of eight. With no terminal or no raw mode, a numbered list answered by a typed digit. Ctrl+C cancels the turn as today
  (R84), withdrawing its prompts. The card's mechanics (the highlight cursor, the recommended default, the frame, the counter,
  next and previous, the details toggle) are go-tui-lib's, under its record `0032`; gobble composes them, as 0004-MADR asks. "Approve
  all K once" is Q7.
* **AD10. What gobble exposes (the owner's "all possible additional functionality via the API").** One row each, GA1 to GA9 below.
* **AD11. "Sent back via session chat."** The text of "Other…" travels in the answer: a decision's in the form's `other` property, a
  reject's reason in `_meta.gobble.feedback`. A chat message cannot carry it: `session/prompt` is refused while a turn runs (0076
  G2), and `_gobble/steer` would reach the model as a separate input after, or before, the answer it belongs to. The phone shows the
  text in the session chat (R-M5); gobble records it in the tool result, so every client's replay shows it.
* **AD12. The answer advertises `promptQueue` only to a client that offered it** (supersedes D21's unconditional answer;
  `acpext/types.go:14-16`'s `ToolOutputAppend` precedent).
* **AD13. J8, reworded (the review's RA8; 0076 R380: a load writes nothing).** A dead minion's open items are settled `interrupted`
  at the root's next live prompt, after `claimTurn`, not at the load.
* **AD14. F3's bound (the review).** 9 plus the request-scoped askers in flight (F13), under the cap of 64; M5's two-from-one-session
  case is reachable through `_gobble/set_personality` during a turn.

### Amended and new rows

Rows annotated in place: S2, S6, S11, N12, N13, I11, J8, M2, M4, Q5 (decided by AD9).

| Row | Condition | Status | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- | :--- |
| O5 | The owner's decision ruling (quoted above) | decided | AD1, AD2, AD6 | as Y1 to Y8 | as theirs |
| O6 | The owner's permission ruling (quoted above) | decided | AD3 | as W1 to W3 | as theirs |
| O7 | The owner's schema ruling (quoted above) | decided | AD5: S-c, the generator | as G1 to G5 | as theirs |
| O8 | The owner's plain-client ruling (quoted above) | decided | AD4 | as AC1, AC2 | as theirs |
| O9 | The owner's magic-cli-remote ruling (quoted above) | decided | AD7's requirements for that repository's follow-up; AD10's members | as GA1 to GA9 | as theirs |
| O10 | The owner's CLI ruling (quoted above) | decided | AD9; Q5 decided | as K1 to K14 | as theirs |
| O11 | The owner's time ruling (quoted above) | decided | AD8 | T1 | PT1 |
| Y1 | `ask_user` with two or four options on a question | decided | refused: "ask_user: each question needs exactly three options; it had N"; nothing queued | `TestAskUser_0086/option_count` | PY1: the count checked by the schema alone (the message generic) |
| Y2 | Two recommended options, or the recommended one not first | decided | refused: "ask_user: only the first option may be recommended; put the recommended option first" | `…/recommended_first` | PY2: a second option's `recommended` accepted |
| Y3 | One `ask_user` call with three questions | decided | three items, each settled alone; the call returns when all three have, each answer or its outcome in order | `…/one_item_per_question` | PY3: one item for the call |
| Y4 | A decision to a client with `elicitation.form` | decided | AD2's form: `choice` (four titled values, the recommended as `default`), then `other`; no `_meta` unless the client offered the extension | `…/form` (golden, validated against ACP's `ElicitationSchema`) | PY4: "Other…" sent as a third property |
| Y5 | `choice: "other"` with text, and with none | decided | "Other: <text>"; "The user chose Other and typed nothing."; settles `other` | `…/other_text`, `…/other_empty` | PY5: the text dropped |
| Y6 | A text given with another choice | decided | "<label> (the user added: <text>)" | `…/text_with_choice` | PY6: the text dropped |
| Y7 | A decision to a client without `elicitation.form` | decided *(2026-12-08, Amendment B: superseded by Y13, BD8)* | one `session/request_permission`: the three options `allow_once`, "Decline" `reject_once`, no "Other…" (AD2) | `…/no_form_client` | PY7: "Other…" offered as a permission option |
| Y8 | The model writes an option titled "Other" | decided | accepted as its own option; the fixed "Other…" is still added, its value `other` reserved (an option `value` of `other` is refused) | `…/other_reserved` | PY8: an option valued `other` accepted |
| W1 | A tool call's permission | decided | the eight options and kinds of 0029-MADR, unchanged on the wire (AD3) | the 0029 suites (a guard) | PW1: `allow_session` dropped |
| W2 | A Reject with a reason from an offering client, and an empty one | decided | the reason returned to the model as today; empty is none | `TestAskAnswers_0086/reject_reason`, `…/reject_reason_empty` | PW2: an empty reason sent as "" feedback text |
| W3 | A plain client's Reject | decided | no reason; the request and answer standard (AD4) | `…/plain_reject` | none: held by AC1's plant |
| AC1 | Every request a plain client gets | decided | standard `session/request_permission` or `elicitation/create`; answerable without any gobble member (AD4) | `TestAskPaths_0086/plain_standard_only` (an `acptest` client that reads no `_meta` answers every kind) | PAC1: a decision's answer read from `_meta` |
| AC2 | The decision form against ACP's schema | decided | validates as an `ElicitationSchema` (F15) | `TestAskUser_0086/form_is_acp_schema` (jsonschema-go against acp-go-sdk2's `schema.json` definition) | PAC2: `other` given a `oneOf` of objects |
| G1 | The generator over the committed schema | decided | writes the two `_gen.go` files, flat, `gofmt`ed, with the generated-code header (AD5) | `scripts/test_gen_promptq.py` (a FAIL-line harness): `emits_flat_types`, `header`, `deterministic` | PG1: a nested struct emitted |
| G2 | A schema construct outside the subset (`anyOf` at a property, `patternProperties`) | decided | refused, exit 1, naming its schema path | `…/refuses_unsupported` | PG2: an unknown keyword ignored |
| G3 | A hand edit of a generated file, or a schema change not regenerated | decided | `--check` exits 1 naming the file | `…/check_detects_drift`; `make check-promptq-gen` in `make preflight` | PG3: `--check` compares only file names |
| G4 | `x-go-package` on a definition | decided | the type goes to that package's `_gen.go`; any other value refused | `…/package_routing` | PG4: every type written to `acpext` |
| G5 | `acpext` after generation | decided | still standard library only | g13 `make check-acpext-deps` | none: held by that gate's own plant |
| GA1 | The offer and the answer | decided | `promptQueue` both ways, answered only when offered (AD12) | `TestPromptQueueOffer_0086/offered`, `…/not_offered_no_answer` | PGA1: answered unasked |
| GA2 | `_meta.gobble.prompt`'s item members | decided | `id`, `kind`, `priority`, `order`, `seq`, `attempt`, `batching`, `title`, `toolCallId` on every request to an offering client | `TestAskSchema_0086/frames` | PGA2: `attempt` omitted |
| GA3 | The asker | decided | `origin {session, depth, agent, description}`, beside `_meta.gobble.minion` for a minion | `…/origin` | PGA3: a depth-2 minion's origin given its parent's session |
| GA4 | A batch | decided | `batch {id, index, size}` (D8) | `TestAskBatch_0086/formation` | as PN8 |
| GA5 | A permission's details | decided | `_meta.gobble` `title`, `saves`, `hides`, `rule`, `limit`, as today (F12) | the 0029 suites (a guard) | PGA5: `saves` dropped for an offering client |
| GA6 | A Reject's reason | decided | `_meta.gobble.feedback` on the response (AD3) | as W2 | as PW2 |
| GA7 | A decision's "Other…" text | decided | the form's `other` property (AD2, AD11) | as Y5 | as PY5 |
| GA8 | The order and the schema for clients | decided | `acpext.PromptQueueSchema()` and `testdata/prompt_order.vectors.json` | as N4, S3 | as theirs |
| GA9 | The queue's state for an offering client | decided | every waiting prompt is sent (D8), so the client holds the whole queue; nothing else is needed | `TestAskBatch_0086/client_holds_queue` | PGA9: items past the first batch held back |
| K1 | The line CLI with prompts waiting | decided | one card at a time; the agent paused; the status line with N and its dots (AD9) | `TestCLIPromptCards_0086/one_at_a_time`, `…/status_line` (goldens) | PK1: two cards drawn |
| K2 | A card's header | decided | `Permission · i of N` or `Decision · i of N`, and the asker | `…/header` | PK2: the asker dropped for a minion |
| K3 | Keys | decided | AD9's keys; digits 1 to 8 and 1 to 4 | `…/keys` (a table) | PK3: a digit out of range taken as the last option |
| K4 | The highlight's start | decided | Allow · once; the recommended option, or the first when none is | `…/default_highlight` | PK4: the highlight on Reject |
| K5 | Tab past a prompt, then Esc | decided *(2026-12-08, Amendment B: "Tab returns to the first waiting" superseded by K19, BD9)* | skipped prompts stay waiting; Esc leaves the card's prompt waiting; Tab returns to the first waiting | `…/skip_and_escape` | PK5: a skipped prompt answered `cancelled` |
| K6 | "Other…" chosen, and Esc inside its field | decided | an inline field; Enter submits; Esc returns to the options | `…/other_field` | PK6: Esc submits the partial text |
| K7 | A Reject chosen | decided | `why? (enter to skip)`; Enter with nothing sends no reason | `…/reject_why` | PK7: the field skipped |
| K8 | The permission grid, and a narrow terminal | decided | 2×4 with `“Always” saves: <pattern>`; a list of eight when the grid is wider than the terminal | `…/grid`, `…/narrow` | PK8: the grid cut at the edge |
| K9 | No terminal, or no raw mode | decided | a numbered list; a typed digit answers *(2026-12-08, Amendment B: then one line of text for "Other…" and for a Reject's reason)* | `…/no_tty`, `…/no_tty_other` | PK9: the card drawn to a pipe |
| K10 | The last answer | decided | `✓ N answered · … ▶ agent resuming` | `…/closing_line` | PK10: no closing line |
| K11 | Ctrl+C while a card is shown | decided | the turn cancelled (R84); its prompts withdrawn; the cards close | `…/ctrl_c` | PK11: the card kept after the cancel |
| K12 | A prompt withdrawn while its card is shown (C2) | decided | the card closes with `withdrawn: <title>`; the next waiting card shows | `…/withdrawn_while_shown` | PK12: the card kept and its answer sent |
| K13 | The line CLI's offer | decided | it offers `promptQueue`; print mode does not, and declines as today | `…/offers`; `…/print_mode` | PK13: print mode offers |
| K14 | The card mechanics | decided | go-tui-lib's, under its record `0032`; the CLI phase needs its tag and moves gobble's pin to it in that phase | none: an entry gate | none |
| T1 | A prompt left waiting for a day | decided | still waiting; nothing settles by time (AD8) | `TestAskQueue_0086/no_time_settle` (the clock seam advanced 24 h) | PT1: a 10-minute deadline |
| C13 | An asker withdrawn inside D7's window | decided | never sent; settles `withdrawn` | `TestAskCancel_0086/withdrawn_in_window` | PC13: sent when the window ends |
| R9 | 0076 R98's `question_while_held` | decided | among R2's guards: a held turn's minion question goes through the queue | `TestMinionLifecycle_0076/question_while_held` | PR9: the queue paused while a turn is held |
| B1 | A lost connection or `Agent.Close` ends the turns and the askers' contexts before any "nothing written" can hold (F14) | decided *(2026-12-08, Amendment B: "Closing state on disconnect (Recommended)", keyed on the connection's end, c1; BD6, C14)* | BD6 | as C14 | as PC14 |
| B2 | A minion's item loses its kind, attributes and form across the internal link (F14) | decided *(2026-12-08, Amendment B: "Carry metadata on the link", not the recommended option, BD4; with the owner's clarification, the root's grant check runs before the enqueue, BD10)* | BD4, with BD10's check before the enqueue | as M6 to M10, S19 | as theirs |
| B3 | An "always" answer leaves waiting items it covers asking (F14) | decided *(2026-12-08, Amendment B: "Settle covered prompts (Recommended)", BD5, W4)* | BD5, widened by Amendment C's NB3 | as W4, W5 | as PW4, PW5 |
| RA4 | When `gobble.ask` is appended, and the id of an item not yet journalled | decided *(2026-12-08, Amendment B: "At enqueue, id first (Recommended)", J16)* | `gobble.ask` appended at enqueue, its id minted first | as J16 | as PJ16 |
| RA5 | P2 breaks 0076's `TestMinionQuestion_0076/root_and_minion_one_gate` (R420) | decided *(2026-12-08, Amendment B: "Rewrite it in 0086 P2 (Recommended)", R10)* | P2 rewrites the 0076 test and PL420 | as R10 | as R10 |
| RA6 | magic answers `cancel` to a form it cannot draw (F14), decisions now three options and "Other…" | decided *(2026-12-08, Amendment B: closed by correction c2: magic draws AD2's shape; `TestAskUser_0086/form_drawable_by_magic`, plant PRA6: an `anyOf` choice, which the fixture cancels)* | gobble sends only AD2's shape, which magic draws (c2) | `TestAskUser_0086/form_drawable_by_magic` | PRA6: an `anyOf` choice, which the fixture cancels |
| RA7 | A degraded `ask_user` with items partly answered | decided *(2026-12-08, Amendment B: "Each settles alone (Recommended)": each question an item, settled on its own; `TestAskUser_0086/siblings_independent`, plant PRA7: one decline settles its siblings)* | each question an item, settled on its own (Y3) | `TestAskUser_0086/siblings_independent` | PRA7: one decline settles its siblings |
| RA9 | Q2's sub-cases | decided *(2026-12-08, Amendment B: "Decide all three now (Recommended)", BD7, J17 to J19)* | BD7 | as J17 to J19 | as PJ17 to PJ19 |
| Q7 | "Approve all K once": when waiting permissions are alike | decided *(2026-12-08, Amendment B: "Same tool + same saved pattern (Recommended)", BD9, K16)* | BD9's "Approve all K once" | as K16 | as PK16 |

### Smaller fixes (no ruling needed)

* **M2 and M4 match the PLAN.** M2's plant is PM2a, "the latch checked after the release" (P2), and PM2b, "after the append" (P3). M4's
  test blocks both the send and the append seams; its plants are PM4a, "the send under the mutex" (P2), and PM4b, "the append under the
  mutex" (P3).
* **S3** gains PS3b: "the presenter's `index < size` check removed".
* **I12**'s plant splits: PI12a, "a second request sent while the first is pending" (P2, the permission half); PI12b, "`_meta` on a
  plain client's form" (P4).
* **N4**'s acpext half gets a test-only comparator in `acpext`'s `_test.go`, so PN4a, a flipped vector, is caught in P1, as P1's exit
  requires.
* **Guards get plants.** I11: PI11, "print mode's decline picks an allow option"; I14: PI14, "a sign-in elicitation queued behind a
  session prompt"; A1: PA1a, "an `allow_project` answer saved to the session layer", PA1b, "a reject's feedback dropped", PA1c,
  "`allow_session` saving nothing"; R2: PR2, "the forwarded title's `[<agent>]` prefix dropped"; R3: PR3, "the question that takes the
  open input is the oldest, not the queue's head"; R5: PR5, "the queue moved to a package of its own" (archtest refuses a package not
  in 0004's map).

### Follow-ups (not rows)

* magic-cli-remote requires `acpext` two minor tags behind gobble; its follow-up moves it.
* `_gobble/get_entries` returns `gobble.ask` and `gobble.ask_settled` entries raw, as it returns any custom entry.
* The journal is never trimmed; two lines a prompt (Consequences).

### Open cases, Amendment A

Each: three options, the recommended first, each with its cost.

* **B1. A lost connection or `Agent.Close` settles items `withdrawn` or `error`** (`acpserver/agent.go:1188`; acp-go-sdk2
  `connection.go:538-539`; `minion.go:200-201`; `agent.go:550-556`; against D13, C6, C8, J7, J8).
  1. *(Recommended)* *(2026-12-08, Amendment B, c1: keyed on the connection's end, its `Done`, not on its order against `endTurns`.)*
     The queue enters a closing state keyed on the connection's end before `endTurns`, so withdrawals and errors after
     it write nothing; C6 tested by a real disconnect. Cost: one state and its ordering against `endTurns`; a disconnect test per host.
  2. Accept settle-on-disconnect: durability for kills only. Cost: a lost connection, the phone's usual case, loses every open prompt.
  3. A re-askable `interrupted_open` outcome. Cost: a second open state every reader of the journal must know.
* **B2. Minion items lose kind, attributes and form capability across the internal link** (only `RequestPermission` crosses;
  `minionClient` has no `CreateElicitation`; the minion's `ClientCapabilities{Fs, Terminal}`, `minion.go:70`).
  1. *(Recommended)* Minion askers enqueue in-process into the root's queue through the link's handle, with rows for a minion's
     `plan_exit`, form and attributes. Cost: the minion's askers know they are a minion's; the link is bypassed for prompts.
  2. Carry `_meta.gobble.prompt` on the internal request, add `CreateElicitation` to `minionClient`, and pass the outer capabilities
     through. Cost: a second encoding of every item across the link; the internal client's capabilities follow the outer's.
  3. Minion items always `permission` and `auto`, questions single-select. Cost: a minion's decisions lose "Other…" and its
     attributes.
* **B3. An "always" answer does not settle waiting items it covers** (`question.go:156-177`).
  1. *(Recommended)* At a settle that saves a rule, re-run the permission engine over waiting permission items: queued ones removed
     unsent, sent ones withdrawn, each settled `by_rule`. Cost: a new outcome; an engine run per saving answer.
  2. Re-check only before sending. Cost: an item already sent stays on the client's screen though the rule answers it.
  3. Ask each as today. Cost: the user answers what they already answered.
* **RA4. When `gobble.ask` is appended, and the ids of unjournalled items.**
  1. *(Recommended)* Append at enqueue, with an id minted first; test `killed_queued_unsent`. Cost: a line for an item that may be
     withdrawn before it is ever shown.
  2. A queue-local id for unjournalled items. Cost: two id spaces.
  3. Append at send, accepting the loss. Cost: an item queued and not yet sent is lost at a kill.
* **RA5. P2 breaks 0076's `TestMinionQuestion_0076/root_and_minion_one_gate` (R420).**
  1. *(Recommended)* P2 rewrites it and PL420 to queue order, the 0076 amendment landing first. Cost: a 0076 test changed by this
     record's phase, under that amendment.
  2. Delete it. Cost: R420's interim behaviour goes untested before P2.
  3. Keep first come, first served between the root and minions. Cost: the owner's root-first ruling is not met.
* **RA6. magic answers `cancel` for forms it cannot draw** (its `elicitation.go:41-60`, `:291`); a decision is now three options and
  "Other…" with text.
  1. *(Recommended)* Pin form shapes to the subset magic draws (a titled `oneOf` string, a plain string), I12's fixture answering
     `cancel` for anything else, and magic's follow-up drawing the decision card (R-M4). Cost: no other form shapes until magic draws
     them.
  2. Tell the model "cancelled or could not be shown". Cost: the model cannot tell a user's cancel from a client's.
  3. Accept. Cost: a decision to the phone may be cancelled unseen.
* **RA7. A degraded `ask_user` with mixed or partly answered items.**
  1. *(Recommended)* Degrade whole items; one cancel or decline settles the item; given answers are returned. Cost: a call's answers
     arrive with gaps the model must read.
  2. Send what can be sent. Cost: the model gets answers to some questions and silence on others.
  3. Refuse multi-question items for plain clients. Cost: the model must ask one at a time there.
* **RA9. Q2's sub-cases** (belongs with Q2's options).
  1. *(Recommended)* A re-asked permission carries its original `toolCallId` and title, with `attempt` raised; only a prompt that runs
     the model loop triggers the re-ask (`/usage` and `/compact` do not); request-scoped items (the `set_personality` consent,
     `personality.go:273-283`) are not re-asked, their request being gone, and are settled `interrupted` and named in the note. Cost: a
     client sees a call id from an earlier process.
  2. A fresh synthetic `toolCallId`; any prompt triggers the re-ask. Cost: a `/usage` blocks behind old questions.
  3. As option 1, and request-scoped items re-asked too. Cost: a consent asked with no request waiting for it.
* **Q7. "Approve all K once" (AD9).** When several waiting permissions are alike, the card may add one choice.
  1. *(Recommended)* Alike means the same tool and the same `_meta.gobble.saves` patterns (the rule an "always" would save), K at least
     2; the choice answers each `allow_once`, each journalled on its own. Cost: one more row on the card; a rule to explain.
  2. Alike means the same tool only. Cost: "approve all" can approve different commands.
  3. No such choice. Cost: K answers for K alike prompts.

Rows after this amendment: 168. Decided 144, four of them superseded and kept for history (S2, S6, N12, N13); Q5 decided by AD9;
out of scope 7; open 17: Q1 to Q4, Q6, Q7, B1 to B3, RA4 to RA7 and RA9, and I16, N3 and J7, which point at Q3, Q4 and Q2. The
record stays `proposed`.

### Further evidence

| Claim | Source |
| :--- | :--- |
| F12 | `acpserver/question.go:14-30`, `:56-85`, `:98-145`, `:156-189`; `acpserver/rules.go:245-300`; `permission/store.go:18-20`; `internal/cli/permission.go:241-247` |
| F13 | `acpserver/personality.go:273-283` |
| F14 | `acpserver/agent.go:548-556`, `:1186-1190`; acp-go-sdk2 `v1.38.0` `connection.go:536-540`; `acpserver/minion.go:68-71`, `:198-202`; magic-cli-remote `elicitation.go:41-60`, `:291` |
| F15 | acp-go-sdk2 `f263ee7` `schema/schema.json:1541`, `:1598`, `:1801` (`StringPropertySchema`: `default`, `oneOf`), `EnumOption`; the SDK's `PropertyOrder` |
| AD5 | magic-cli-remote `scripts/wiregen.py` (2,079 lines, Python standard library, Go and Dart from one schema); gobble `.gitignore`'s Python rules |
| AD12 | `acpext/types.go:14-16` |

## Amendment B, 2026-12-08 (record pass 3): every open row ruled

**Why.** The delta review of Amendment A carried every finding, found three new cases (NR1 to NR3) and three corrections; the owner
then ruled every open row, in five rounds on 2026-12-08. Text above that this amendment changes is annotated in place; where the two
differ, this amendment holds. The record stays `proposed` until the owner accepts it.

### The owner's rulings

AskUserQuestion, 2026-12-08, each label quoted exactly.

| Ruled | Label | Decides |
| :--- | :--- | :--- |
| AD11 | **"Inside the answer, shown in chat (Recommended)"** | AD11 confirmed: the "Other…" text rides on the answer; the phone and the CLI also show it in the transcript as the user's reply; gobble records it in the tool result (Y9) |
| Multi-select | **"Pick one (Recommended)"** | one answer per decision; multi-select stays removed (Y10) |
| Recommendation | **"Required, always first (Recommended)"** | every decision marks exactly one option recommended, listed first; none is refused (BD1, Y11) |
| Q1 | **"Sorted list + session journal (Recommended)"** | E5 |
| Q2 | **"Re-ask at the next prompt (Recommended)"** | Q2's option 1 (J7) |
| Q3 | **"Spec mode stands, with metadata (Recommended)"** | Q3's option 1 (I16) |
| Q4 | **"Attributes when asking (Recommended)"** | Q4's option 1 (N3), as Q6 narrows it (BD3) |
| Q6 | **"Root only"** (not the recommended option; *2026-12-08, Amendment C: superseded by the owner's words, BD11*) | `ask_user` is the root's only; a minion that needs a decision stops and reports, and its parent asks; minion permission prompts are unaffected (Y12) |
| Q7 | **"Same tool + same saved pattern (Recommended)"** | K16 |
| B1 | **"Closing state on disconnect (Recommended)"** | C14, keyed on the connection's end (correction c1) |
| B2 | **"Carry metadata on the link"** (not the recommended option) | the transport: M6 to M10, S19, with the root's grant check before the enqueue (BD10) |
| QR1 | **"Never (Recommended)"** | only the deterministic grant check approves a minion's request; the root model never approves beyond the saved grants (QR1's row) |
| Minion permissions | **"Root agent may decide within its grants"**, after the owner's "i want to change minion permissions prompts so they work like decisions, they need to be surfaced through the root agent" | BD10, M11 to M17; one open row, QR1 |
| B3 | **"Settle covered prompts (Recommended)"** | W4 |
| RA4 | **"At enqueue, id first (Recommended)"** | J16 |
| RA5 | **"Rewrite it in 0086 P2 (Recommended)"** | R10 |
| RA7 | **"Each settles alone (Recommended)"** | RA7's row, with Y3 |
| RA9 | **"Decide all three now (Recommended)"** | J17 to J19 |
| NR1 | **"4th option 'Other (reply in chat)' (Recommended)"** | Y13 |
| NR2 | **"Fixed grid cells; list for others (Recommended)"** | K17, K18 |
| NR3 | **"Status line + Tab on empty line (Recommended)"** | K19 |

### Corrections (no ruling)

* **c1. B1's mechanism.** `endTurns` cancels only minion turns (`acpserver/minion.go:198-202`, `s.minion != nil`); the root's turn ends
  through its request's context (`acpserver/agent.go:1188`), which the SDK ends at the disconnect. F14's sentence and B1's option text
  ("before `endTurns`") are corrected: the closing state keys on the connection's end (its `Done` channel), not on its order against
  `endTurns`.
* **c2. magic does not cancel a form carrying `_meta`.** Its `CreateElicitation` records a decline notice for `_meta`
  (`internal/provider/acpagent/elicitation.go:60-62`; the notice, `session.go:2277`) and still draws the form; it cancels only a URL
  form, another mode, an empty request, a request-scoped form (`:41-58`) and a form with a required field it cannot draw (`:64-73`,
  `:291`). F9, D10's last sentence, Option C's con and I12's fixture are corrected to that table. AD4 still sends a plain client's form
  with no `_meta`: it needs none. RA6 closes: gobble sends only AD2's shape, which magic draws: `choice` to a choice field (`:220-224`),
  the optional `other` to a text field (`:230-233`), `default` honoured (`:251-253`), the properties' order kept (`:168`).
* **c3. RA7, narrowed:** each question of an `ask_user` call is its own item (Y3); RA7 is ruled on that basis.
* **Nits.** P1 names that `make preflight` on Windows needs `python3` on the path for `scripts/gen_promptq.py`. K9 gains
  `…/no_tty_other`: with no terminal, a digit and then one line of text, for "Other…" and for a Reject's reason.

### The amended decisions

* **BD1. A recommendation is required (amends AD1, AD2, AD6).** Every decision marks exactly one option recommended, the first:
  `prefixItems: [{required: [recommended], properties: {recommended: {const: true}}}]`, the rest `not` recommended. A call whose first
  option is not recommended, or that marks another, is refused: "ask_user: mark exactly one option recommended, and list it first".
  AD2's `default` is always the recommended option's value.
* **BD2. `ask_user` is the root's only (Q6).** *(2026-12-08, Amendment C: superseded by BD11, the owner's words: minions ask decisions
  through their root.)* It is not in a minion's tools; AD7's and D10's "and, per Q6, to minions" no longer
  holds.
* **BD3. Attributes when asking (Q4) for minions.** The `minion` call's `prompts: {priority, order}` sets the priority and order of that
  minion's permission items; with BD2 there is no minion question to clamp. They reach the queue as BD10 says. *(2026-12-08, Amendment
  C: a minion's `ask_user` priority is clamped to that ceiling, BD11.)*
* **BD4. Metadata on the link (B2).** *(The owner's clarification of 2026-12-08, BD10, keeps this transport and puts the root's grant
  check before the enqueue.)* The minion's own askers build their item as the root's do and send it on the internal request in
  `_meta.gobble.prompt`; `minionClient` reads it, keeps its kind and attributes, sets `origin` and depth itself, and enqueues it in the
  root's queue; `minionClient` gains `CreateElicitation`, forwarding a form the same way; the internal `initialize` passes the outer
  client's capabilities through, elicitation included (replacing `ClientCapabilities{Fs, Terminal}`, `acpserver/minion.go:68-71`).
* **BD5. Covered prompts settle (B3).** *(2026-12-08, Amendment C: on any change to the root's rules or session grants, BD13.)* When a settle saves a rule (any "always", allow or reject), the permission engine re-runs over
  the root queue's waiting permission items: each the new rule decides is removed unsent if queued, withdrawn if shown, and settled
  `by_rule` with the rule, journalled. Other roots' queues consult the engine at their next ask, as today. `Settled.outcome` gains
  `by_rule` and `expired`.
* **BD6. The closing state (B1).** When the connection's context ends, every queue of its sessions enters `closing` before any asker
  sees its context end; from then on a withdrawal or an error writes nothing, so open items stay open for Q2's re-ask. `Agent.Close`
  enters it the same way. `session/close` and `session/cancel` on a live connection still write `withdrawn`.
* **BD7. The re-ask (Q2, RA9).** At the next prompt that runs the model, after `claimTurn` and before the first model call: a re-asked
  permission carries a fresh `toolCallId`, with the original call's title and command shown; `/usage`, `/compact` and other prompts
  that run no model call do not trigger it; a request-scoped item (the `set_personality` consent, `acpserver/personality.go:273-283`)
  is settled `expired`, not re-asked, and the model is told once in the note. `expired` names a request that is gone, not a time.
* **BD8. Decisions without forms (NR1; supersedes Y7).** *(2026-12-08, Amendment D: a minion's, DD1.)* To a client without `elicitation.form`, a decision is one
  `session/request_permission` with the three options (`allow_once`) and "Other… (reply in chat)" (`reject_once`); choosing it returns
  "The user chose Other and will answer in their next message", settled `other`.
* **BD9. The CLI's grid and lists (NR2), its return path (NR3), "Approve all" (Q7).** A tool call's permission keeps the 2×4 grid with
  fixed cells: digits 1 to 4 are Allow once, session, project, everywhere, 5 to 8 Reject the same; a cell the question does not offer is
  blank and its digit ignored. Non-tool kinds (`plan_exit`, `grant`, `consent`, `trust`, the repeated call's two options, BD8's
  decision-as-permission) are a vertical list. Esc returns to the input with a persistent `⏸ N prompts need you · Tab on an empty
  line`; Tab on an empty line, or `/prompts`, reopens the cards; an arrival updates N and the dots in place and never replaces the card
  shown or takes the input (supersedes K5's "Tab returns to the first waiting"). Alike permissions, at least two waiting with the same
  tool and the same `_meta.gobble.saves` patterns, add one choice, "Approve all K once", which answers each `allow_once`, each
  journalled on its own.

* **BD10. A minion's permission goes to its root (the owner's clarification, 2026-12-08).** Quoted exactly: "i want to change minion
  permissions prompts so they work like decisions, they need to be surfaced through the root agent"; then, asked which meaning, the
  owner chose **"Root agent may decide within its grants"**: "The minion hands the need to the root agent; the root approves or
  declines on its own when the request falls within permissions you've already granted the root, and asks you only beyond them. Fewer
  prompts; the root can approve for its minions." So: a minion's permission request, at depth 1 or 2, never reaches the client
  directly; it goes to its root, carried on the link as BD4 says. Before it is enqueued, gobble's permission engine checks it against
  what the owner has granted the root: the root's rules as they stand now, session, project and everywhere (read live, as b37ba20 made
  them), and the root's session grants (turn grants are not inherited, b37ba20), under the minion's own mode, fixed at spawn (0076
  R369). The check is deterministic; the root model takes no part. A request the check decides is answered without asking, allowed by
  an allow rule or refused by a reject rule, journalled as settled `by_root_grant` with the rule, and the minion gets the answer as a
  standard permission response. A request beyond the grants becomes a root prompt tagged with the minion (`origin`: its agent,
  description and session id), ordered and answered through the queue as any root prompt; the answer goes back to the minion. An
  "always" answer to such a prompt saves its rule at the scope chosen in the root's layers, the session scope on the shared engine
  (0076 R47), so the root's later minions inherit it; B3's settle (BD5) then covers the minions' prompts waiting under it. Because the
  minion's engine already reads the root's rules and grants live, most requests within them never cross the link; the root's check
  catches a rule or grant saved since. A root in bypass at a minion's spawn gives that minion bypass, ceiling permitting, and it asks
  nothing; a root that enters bypass later does not approve for minions spawned before (R369: the mode is fixed at spawn).
  `Settled.outcome` gains `by_root_grant`. *(2026-12-08, Amendment C: such a request is journalled, `gobble.ask` then its settle,
  BD14; spec mode checks first too, BD12.)* Whether the root model may ever approve beyond the grants is QR1: never (ruled 2026-12-08).

### Rows ruled in place

Each open row is annotated in place with its ruling: Q1, Q2, Q3, Q4, Q6, Q7, B1, B2, B3, RA4, RA5, RA6, RA7, RA9, I16, N3, J7; I7
and I8 are amended by BD10.
Superseded in place: Y7 (by Y13), K5 (by K19), AD1's "at most one" (by BD1).

### New rows

| Row | Condition | Status | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- | :--- |
| O12 | The owner's rulings of 2026-12-08 (the table above), the clarification included | decided | BD1 to BD10; every open row ruled, QR1 included | as the rows below | as theirs |
| Y9 | "Other…" with text, in the tool result and the transcript | decided | the tool result holds "Other: <text>"; the CLI prints it as the user's reply; the phone's is R-M5 | `TestAskUser_0086/other_in_tool_result`; `TestCLIPromptCards_0086/other_echoed` | PY9: the text only in the journal |
| Y10 | A form answer with several values for `choice` (an array) | decided | settles `invalid` (S13); one answer per decision | `TestAskAnswers_0086/one_answer_only` | PY10: the first value taken |
| Y11 | A decision with no option recommended, or one not first | decided | refused: "ask_user: mark exactly one option recommended, and list it first" (BD1) | `TestAskUser_0086/recommended_required` | PY11: a decision with none accepted |
| Y12 | A minion's tools | decided *(2026-12-08, Amendment C: superseded by Y14, BD11)* | no `ask_user` (BD2) | `TestMinionTools_0086/no_ask_user` | PY12: `ask_user` offered to a minion |
| Y13 | A decision to a client without `elicitation.form` | decided | BD8: three `allow_once` options and "Other… (reply in chat)" (`reject_once`); its choice returns the next-message text, settled `other` | `TestAskUser_0086/no_form_client_other` | PY13: "Other" sent as `allow_once` |
| M6 | A minion's item across the link | decided | its kind, priority, order and batching kept from `_meta.gobble.prompt`; `origin` and depth set by `minionClient` (BD4) | `TestAskPaths_0086/minion_item_keeps_kind` | PM6: the member stripped at the link |
| M7 | A minion's form | decided | `minionClient.CreateElicitation` forwards it through the root's queue, under the root's id (BD4) | `…/minion_form_forwarded` (a synthetic form) *(2026-12-08, Amendment C: a real minion `ask_user`, `…/minion_ask_user_forwarded`)* | PM7: the form refused at the link |
| M8 | The internal `initialize` | decided | the outer client's capabilities passed through, elicitation included (BD4) | `TestMinionLink_0086/capabilities_pass_through` | PM8: only `fs` and `terminal` |
| M9 | A minion's `exit_plan_mode` | decided | a `plan_exit` item, `alone` | `TestAskPaths_0086/minion_plan_exit` | PM9: sent as a `permission` item |
| M10 | A minion started with `prompts: {priority, order}` | decided | its items carry them (BD3) | `…/minion_attributes` | PM10: the minion's items `normal` |
| S19 | A malformed `_meta.gobble.prompt` on an internal request | decided | the item is built as a `permission` with the defaults, one warning; never refused | `…/minion_bad_meta` | PS19: the question refused |
| W4 | A settle that saves a rule covering waiting items | decided | BD5: queued ones removed unsent, shown ones withdrawn, each settled `by_rule`, journalled | `TestAskAnswers_0086/always_settles_covered_queued`, `…/covered_shown_withdrawn`, `…/reject_always_covers` | PW4: covered items left waiting |
| C14 | The connection lost with a root item and a minion item outstanding | decided | BD6: nothing written; both open on reopen; re-asked as J7 | `TestAskCrash_0086/real_disconnect_minion_outstanding` (an `acptest` pair whose transport is closed) | PC14: the closing state never entered |
| J16 | An item queued and not yet shown when the process is killed | decided | its `gobble.ask` was appended at enqueue, its id minted first, so it is open on reopen | `TestAskCrash_0086/killed_queued_unsent` | PJ16: appended at send |
| J17 | A re-asked permission | decided | a fresh `toolCallId`; the original title and command shown (BD7) | `TestAskResume_0086/fresh_call_id` | PJ17: the old call id reused |
| J18 | `/usage` or `/compact` after a restart with items open | decided | no re-ask; the next prompt that runs the model re-asks (BD7) | `…/usage_no_reask` | PJ18: `/usage` blocked behind the re-ask |
| J19 | A request-scoped item open at the restart | decided | settled `expired`; the model told once (BD7) | `…/request_scoped_expired` | PJ19: the consent re-asked |
| R10 | 0076's `TestMinionQuestion_0076/root_and_minion_one_gate` and PL420 | decided | P2 rewrites both to queue order; a 0076 amendment, a pointer note on R420, lands first as P2's entry gate | the rewritten test | PL420, rewritten: the root's question sent after a waiting minion's |
| K15 | "Other…" text in the CLI transcript | decided | printed as the user's reply (Y9) | as Y9 | as PY9 |
| K16 | Two or more alike permissions waiting | decided | "Approve all K once" (BD9) | `TestCLIPromptCards_0086/approve_all_alike`, `…/not_alike` | PK16: alike by tool alone |
| K17 | A tool call's question with some cells absent | decided | the grid with blank cells; digits keep their cell; an absent digit ignored (BD9) | `…/grid_partial` | PK17: the cells packed left |
| K18 | Non-tool kinds | decided | a vertical list (BD9) | `…/non_grid_kinds` | PK18: drawn in the grid |
| M11 | A minion's permission request, depth 1 or 2 | decided | never sent to the client directly; checked at the root, then queued as a root prompt (BD10) | `TestAskPaths_0086/minion_via_root` | PM11: the minion's request sent to the client as before |
| M12 | The root's check decides it (an allow or reject rule saved since the minion's engine ran) | decided | answered without asking; settled `by_root_grant`, journalled with the rule; the minion gets the response | `…/minion_by_root_grant`, `…/minion_by_root_reject`; *(2026-12-08, Amendment C:)* `TestAskSpecMode_0086/minion_by_root_grant` | PM12: the check skipped, the user asked |
| M13 | A request beyond the root's grants | decided | a root prompt with `origin` naming the minion's agent, description and session id; the answer returned to the minion | `…/minion_beyond_grants`; *(2026-12-08, Amendment C:)* `TestAskSpecMode_0086/minion_beyond_grants_at_once` | PM13: the origin dropped |
| M14 | An "always" answer to a minion-surfaced prompt | decided | saved at the scope chosen in the root's layers; a later minion's like request is decided without asking | `…/minion_always_inherited` | PM14: saved in the minion's session layer only |
| M15 | The root's grants changed after a minion's spawn | decided | the check reads the root's current rules and session grants (turn grants excluded) under the minion's spawn mode | `…/current_grants_spawn_mode` | PM15: the grants as at spawn |
| M16 | A root in bypass, at spawn and after | decided | at spawn: the minion is bypass, ceiling permitting, and asks nothing; after: no approval for minions spawned before (R369) | `…/root_bypass_later` | PM16: the root's current mode applied |
| M17 | A depth-2 minion's request | decided | checked against the root's grants and queued at the root, not at its depth-1 parent | `…/minion_depth2_to_root` | PM17: checked against the depth-1 parent's |
| QR1 | May the root model approve a minion's request beyond the saved grants, on its own judgment? | decided *(2026-12-08: "Never (Recommended)")* | never: no tool, argument or message lets the root model answer a minion's prompt; only BD10's check answers without the user, and every request beyond it goes to the user | `TestAskPaths_0086/root_model_cannot_answer` (the root's offered tools hold none that settles a queue item; a root `ask_user` or tool call naming a waiting minion item's id or call id settles nothing, the item still waiting for the user) | PQR1: a settle path from the root's tool calls (a waiting minion item settled from the root's turn) |
| K19 | Esc, then a return; and an arrival while a card is shown | decided | BD9's status line and Tab or `/prompts`; N and the dots updated in place | `…/escape_then_return`, `…/arrival_while_shown` | PK19a: the line not kept; PK19b: the arrival replaces the card |

### QR1, ruled 2026-12-08: "Never (Recommended)"

* **QR1. The root model and a minion's request beyond the saved grants.** *(2026-12-08: ruled option 1; the options are history.)*
  1. *(Recommended)* Never: only the deterministic grant check (BD10); everything beyond it goes to the user. Cost: the user answers
     every request beyond the grants, as today.
  2. The root model may approve read-only tool requests on its own. Cost: a model's judgment approves; a misjudged "read-only" call
     runs unasked.
  3. The root model may approve any request within the root's current mode. Cost: the user's grants no longer bound what minions do;
     a model call per request.

### Further evidence

| Claim | Source |
| :--- | :--- |
| BD10 | gobble-cli `b37ba20` (a minion's mode fixed at spawn; only the root's session grants inherited; the root's rules read live); 0076-MADR R47, R369 |
| c1 | `acpserver/minion.go:198-202`; `acpserver/agent.go:1188` |
| c2 | magic-cli-remote `9ef916f4` `internal/provider/acpagent/elicitation.go:41-73`, `:168`, `:220-224`, `:230-233`, `:251-253`, `:291`; `session.go:2277` |

Rows after this amendment: 200. Decided 192, five of them superseded and kept for history (S2, S6, N12, N13, Y7); out of scope 7;
open 0 *(2026-12-08: QR1 ruled "Never (Recommended)")*. The record stays `proposed` until the owner accepts it after a delta check.

## Amendment C, 2026-12-08 (record pass 4): the delta review and minion decisions

**Why.** The delta review of Amendment B found three cases (NB1 to NB3) and nits; the owner ruled them on 2026-12-08, and answered
the minion-forms question in words that supersede Q6's "Root only". This is the record's fourth pass, a failure of the record (the
PLAN's Amendment C notes it). Text above that this amendment changes is annotated in place; where the two differ, this amendment holds.

### The owner's rulings

| Ruled | Label or words, quoted exactly | Decides |
| :--- | :--- | :--- |
| NB1 | **"Grant check, then spec delivery (Recommended)"** | BD12, M18 |
| NB3 | **"Sweep on any rule/grant change (Recommended)"** | BD13, W5 |
| Minion decisions | "minions can ask decisions, they just need to be surfaced via the root agent. as do permissions requests. the root asks on behalf of the minions, all requests are queue enabled, and prioritized by the root agent." | BD11, Y14 to Y18, M7's test; supersedes Q6's "Root only", BD2 and Y12 |
| Record pass 4 | **"Apply, confirm, accept (Recommended)"** | this amendment applied; acceptance stays the owner's word after its confirmation |

### The amended decisions

* **BD11. Minions ask decisions through their root (supersedes BD2, Y12 and Q6's ruling).** `ask_user` is offered to minions at
  depth 1 and 2. A minion's decision never reaches the client directly: it crosses the link as BD4 carries any item (a form through
  `minionClient.CreateElicitation`, M7), and becomes a root prompt tagged with the minion (its agent, description and session id) in
  the root's queue, answered by the user, the answer returned to the minion. BD10's grant check is for permissions only: a decision is
  never answered by it, and QR1's "Never" stands, so the root model answers none. The root prioritizes its minions' requests through
  the attributes it set (Q4): the `minion` call's `prompts: {priority, order}`; a minion's own `ask_user` priority is clamped to that
  ceiling, `normal` by default, and the tool result says so when it is.
* **BD12. Spec mode after the grant check (NB1; amends BD10 and Q3's row).** *(2026-12-08, Amendment D: stands for now; the owner will
  revisit it when 0076 builds spec mode, DD3.)* BD10's check runs in spec mode too. A permission it
  decides is answered as BD10 says; one beyond it, and every minion decision, is sent at once under the minion's id with
  `_meta.gobble.prompt` when the client offered the extension (R86 and R48 keep the presentation; the root decides the grants).
* **BD13. The sweep on any change (NB3; widens BD5).** BD5's sweep runs on every change to the root's rules or session grants: a
  settle that saves a rule, a `grant` item allowed (`addGrants`, `acpserver/grants.go:184`), and a `/permissions` addition (`addRule`,
  `acpserver/permissions.go:172`). A removal settles nothing, since a stricter rule cannot answer what is already waiting.
* **BD14. A root-grant decision is journalled (NB2, no ruling; amends BD10).** A request BD10's check decides is never queued, but it
  is journalled as `gobble.ask` and then its settle `by_root_grant`, so S10's rebuild finds the pair and warns of nothing.

### Rows amended in place

Q6, Y12 (superseded by Y14), C3 (gains `…/depth2_parent_cancel`), M7 (its test a real minion `ask_user`), M12 and M13 (each gains a
spec-mode test), I16, N3, J7 and the Q, B and RA rows' empty cells filled with pointers to their PLAN tests.

### New rows

| Row | Condition | Status | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- | :--- |
| O13 | The owner's rulings of Amendment C (the table above) | decided | BD11 to BD14 | as the rows below | as theirs |
| Y14 | A minion's tools, depth 1 and 2 | decided | `ask_user` offered (BD11) | `TestMinionTools_0086/ask_user_offered` | PY14: `ask_user` withheld from a depth-2 minion |
| Y15 | A minion's decision | decided *(2026-12-08, Amendment D: wording, DD4)* | never sent to the client directly, except at a spec client, through the root's queue after its checks (BD12); a root prompt tagged with the minion; the answer returned to it (BD11) | `TestAskPaths_0086/minion_decision_via_root` | PY15: the minion's form sent to the client under its own request |
| Y16 | A minion's decision that a saved rule would match | decided | never answered by the grant check; asked of the user | `…/minion_decision_not_by_grant` | PY16: the grant check applied to a decision |
| Y17 | A minion's `ask_user` asking `urgent` under a `normal` ceiling | decided | clamped to `normal`; the tool result says it was | `TestAskUser_0086/minion_priority_clamped` | PY17: the minion's priority taken as asked |
| Y18 | A minion's decision at a spec client | decided | sent at once under the minion's id with `_meta.gobble.prompt` when offered (BD12) | `TestAskSpecMode_0086/minion_decision_at_once` | PY18: held to the root's id |
| M18 | A minion's permission at a spec client | decided | BD10's check first; within the grants answered `by_root_grant`; beyond them sent at once under the minion's id with `_meta.gobble.prompt` (BD12) | `TestAskSpecMode_0086/minion_by_root_grant`, `…/minion_beyond_grants_at_once` | PM18: the spec request sent without the check |
| J20 | A request decided by the root's grant check, then a reload | decided | `gobble.ask` and its settle both in the file; the reload logs no S10 warning (BD14) | `TestAskJournal_0086/root_grant_journalled` | PJ20: the settle written without its `gobble.ask` |
| W5 | A `grant` item allowed, or a `/permissions` addition, covering waiting items | decided | BD13's sweep: queued ones removed unsent, shown ones withdrawn, each settled `by_rule` | `TestAskAnswers_0086/grant_settles_covered`, `…/permissions_add_settles_covered`, `…/removal_settles_nothing` | PW5: the sweep only after an "always" answer |
| C15 | A depth-2 minion's item when its depth-1 parent is cancelled | decided | withdrawn with the parent's tree (C3) | `TestAskCancel_0086/depth2_parent_cancel` | PC15: the depth-2 item left waiting |

Rows after this amendment: 210. Decided 203, six of them superseded and kept for history (S2, S6, N12, N13, Y7, Y12); out of scope 7;
open 0. The record stays `proposed` until the owner accepts it after this amendment's confirmation.

### Further evidence

| Claim | Source |
| :--- | :--- |
| BD13 | `acpserver/grants.go:184`; `acpserver/permissions.go:172`; `acpserver/rules.go:145-160` |

## Amendment D, 2026-12-08 (record pass 5): the confirmation of Amendment C

**Why.** The confirmation of Amendment C closed NB1 to NB3 and the nits, and found NC1, NC2 and a wording fix; the owner ruled them on
2026-12-08. This is the record's fifth pass, a failure of the record (the PLAN's Amendment D notes it). Text above that this amendment
changes is annotated in place.

### The owner's rulings

| Ruled | Label, quoted exactly | Decides |
| :--- | :--- | :--- |
| NC1 | **"Root relays it (Recommended)"** | DD1, Y19 |
| NC2 | **"Subject/Body/Details split (Recommended)"** | DD2, K20 |
| Spec mode against "the root asks on behalf of the minions" | **"Revisit with spec mode later"** | DD3: BD12, M18 and Y18 stand for now |
| Record pass 5 | **"Apply, confirm, accept (Recommended)"** | this amendment applied; acceptance stays the owner's word after its confirmation |

### The amended decisions

* **DD1. A minion's "Other… (reply in chat)" (NC1; amends BD8 for minions).** When a minion's decision is answered "Other… (reply in
  chat)" at a client without forms (Y13), the minion is told "The user will reply to your parent"; the root model gets a note naming
  the minion (agent, description, session id) and the question, and relays the user's next reply to that minion as a steer (0076
  R153's path). The minion does not wait for a message that may never come: its `ask_user` returns at once with that text.
* **DD2. The permission card's fields (NC2).** Subject: the tool's short title (for a shell call, "Run command"). Body: the full command
  or path, from `_meta.gobble.title`. `?` Details: the diff or the raw input. The `“Always” saves: <pattern>` line stays under the grid.
  This follows go-tui-lib's record `0032` (its A2: approved text goes in the Body; its `WithSubjectRows` cap). gobble's
  `internal/cli/permission.go:87` (`permissionQuestion`, which today builds the question's title) changes in P7.
* **DD3. Spec mode, to be revisited (the owner's ruling).** BD12, M18 and Y18 stand as recorded. *(2026-12-08: the owner will revisit
  them when 0076 builds spec mode, its P10a and P10b, against "the root asks on behalf of the minions"; this PLAN's P6 re-grounds
  against that ruling before it builds.)*
* **DD4. Y15's wording (no ruling).** "never sent to the client directly" reads "never sent to the client directly, except at a spec
  client, through the root's queue after its checks (BD12)".

### New rows

| Row | Condition | Status | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- | :--- |
| O14 | The owner's rulings of Amendment D (the table above) | decided | DD1 to DD4 | as the rows below | as theirs |
| Y19 | A minion's decision answered "Other… (reply in chat)" at a client without forms | decided *(2026-12-08, Amendment E: depth 2 and an ended minion, ED1, Y20, Y21)* | DD1: the minion told "The user will reply to your parent" at once; the root's note names the minion; the root relays the user's reply as a steer | `TestAskUser_0086/minion_other_reply_in_chat` | PY19: the minion waits for a message that never comes |
| K20 | A permission card's Subject, Body and Details | decided | DD2's split | `TestCLIPromptCards_0086/card_mapping` (golden) | PK20: the command put in the Subject |

Rows after this amendment: 213. Decided 206, six of them superseded and kept for history (S2, S6, N12, N13, Y7, Y12); out of scope 7;
open 0. The record stays `proposed` until the owner accepts it after this amendment's confirmation.

## Amendment E, 2026-12-08 (record pass 6): Y19's relay, and acceptance

**Why.** The confirmation of Amendment D found Y19's relay incomplete: 0076 R153's steer reaches only a running minion of the root's
own session, so not a depth-2 minion, nor a minion that ended before the user replied. The owner ruled it and accepted the record.
This is the record's sixth pass, a failure of the record (the PLAN notes it).

### The owner's rulings

| Ruled | Label, quoted exactly | Decides |
| :--- | :--- | :--- |
| Y19's gap | **"Relay via parent; resume if ended (Recommended)"** | ED1, Y20, Y21 |
| Acceptance | **"Accept both (Recommended)"** | this MADR `accepted`; its PLAN approved |

### The amended decision

* **ED1. Relaying a minion's "Other…" reply (amends DD1).** For a depth-2 minion, the root relays the user's reply through the depth-1
  parent: the root steers the depth-1 parent (R153), whose note names its own minion, and the parent relays it with its own
  `resume`/steer to that minion. For a minion that ended before the user replied, the root's note tells the root model to resume it
  (0076 P14's `resume`), with the reply as its prompt. The ended-minion case builds after 0076 P14, its entry gate.

### New rows

| Row | Condition | Status | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- | :--- |
| O15 | The owner's rulings of Amendment E (the table above) | decided | ED1; the record accepted | as the rows below | as theirs |
| Y20 | A depth-2 minion's "Other… (reply in chat)", then the user's reply | decided | relayed root → depth-1 parent → depth-2 minion, each by its own steer (ED1) | `TestAskUser_0086/minion_other_depth2_relay` | PY20: the root steers the depth-2 minion directly, which R153 refuses, and the reply is lost |
| Y21 | A minion that ended before the user replied | decided | the root's note tells the root model to resume it with the reply (ED1); built after 0076 P14 | `TestAskUser_0086/minion_other_ended_resume` | PY21: the note omits the resume, and the reply goes nowhere |

Rows after this amendment: 216. Decided 209, six of them superseded and kept for history (S2, S6, N12, N13, Y7, Y12); out of scope 7;
open 0. The record is `accepted` (2026-12-08).

## Amendment F, 2026-12-16: accuracy at `3e16518`, no decision changed

**Why.** The findings above were read at `e34ef07`. 0076 P6a (`cb50112`) and P6b (`fbf1679`), 0085 Phase 2 (`4123aa1`) and the go1.27.5
bump (`b39cbc9`) changed the code F1 to F6, F12 and F14 describe. This amendment records what is true at `3e16518` (`main`; no Go file has
changed since `fbf1679`). The status stays `accepted`; no decision, ruling or row is changed, added or removed; text above is annotated in
place, and where the two differ, this amendment holds. Every line below was read at `3e16518`.

### Facts changed

* **F1. Three askers go through `askRoot`; two still call the connection.** `acpPolicy.ask` (`acpserver/question.go:174`), leaving plan
  mode (`acpserver/modes.go:297`) and a path grant (`acpserver/grants.go:122`) call `a.askRoot` (`acpserver/minionbg.go:525-537`), 0076
  R420's interim: for a root that has a link, it takes the minions' gate before `conn.RequestPermission`. The level-5 consent
  (`acpserver/personality.go:117`) and workspace trust (`acpserver/trust.go:105`) still call the connection directly. The policy is built
  at `acpserver/agent.go:1098` and now carries `a` and `s`. D2's "every asker enqueues" is unchanged; `askRoot` is what P2 removes
  with the gate.
* **F2. The gate is a type.** `minionClient.gate` is an `*askGate` (`acpserver/minionclient.go:50`, `newAskGate()`; the type and its
  `acquire` and `release` at `:57-77`): a channel of capacity 1 and a `waiting` count. Its comment is at `:30-32`, not `:27-29`.
* **F3. Its premise changes at 0076 P7.** "A turn runs its tool calls one after another" holds at `3e16518` (`agent/agent.go:1150-1153`,
  `runTools`). 0076 P7 batches calls, so several of one session's calls can then ask at once: **F3's bound of one prompt per session
  and its 9 at the defaults, and M5's "unreachable today", must be re-checked when P7 lands.** The queue assumes nothing per session
  (M5, D18), so no decision depends on it and none changed. Warning, not a ruling: 0076 P7's batching may change the bound and so the
  premise of the cap of 64 (D17); re-check both then, and any change is a later amendment.
* **F14. `Agent.Close`'s order.** `Agent.Close` (`acpserver/agent.go:553-585`) runs `endRuns` over every link (`:574-576`), which writes
  each run's end and roll-up (0076 R137, R417), and then `endTurns` (`:577`), all within one `newDeadline(closeWait)` (`:572`). C6's
  "writes nothing" and BD6 are about ask settles only: `Agent.Close` writes minion end entries, and no ask settle.
  `endTurns(sessions, dl)` (`acpserver/minion.go:216`) still cancels only minion turns (`s.minion != nil`, `:220`), so correction c1 holds.

### Citations moved

Each cited at `3e16518`; the first column is the text above, read at `e34ef07`.

| Cited above | Now | What it is |
| :--- | :--- | :--- |
| `acpserver/agent.go:836-850` | `:864-883` | `append` (`:865-870`) now delegates to `appendEntry` (`:872-883`) |
| `acpserver/agent.go:548-556` | `:553-585` | `Agent.Close`; `endRuns` `:574-576`, `endTurns` `:577` (F14) |
| `acpserver/agent.go:1188` and `:1186-1190` | `:1258` and `:1256-1260` | `claimTurn`'s `turnCtx` |
| `acpserver/agent.go:1065` | `:1098` | the policy built per prompt (F1) |
| `acpserver/minion.go:68-71` | `:71-74` | the internal `initialize`'s `ClientCapabilities{Fs, Terminal}` |
| `acpserver/minion.go:198-202` | `:218-222` | `endTurns`'s `s.minion != nil` loop |
| `acpserver/minionroll.go:21-22` | `:24-25` | `gobble.minion`, `gobble.minion_end` |
| `acpserver/minionroll.go:15-24` | `:18-28` | the minion entries' constants block |
| `acpserver/minionroll.go:303-332` | `:317-366` | the reconciliation of interrupted minions (P6b grew it) |
| `acpserver/minionclient.go:27-29` | `:30-32` | the gate's comment |
| `acpserver/minionclient.go:46` | `:50`, type `:57-77` | the gate's construction (F2) |
| `acpserver/minionclient.go:113-162` | `:169-216` | `RequestPermission` |
| `acpserver/minionclient.go:125-128`, `:129-160` | `:181-184`, `:185-216` | R409's `cancelled`; the question's contexts |
| `acpserver/minionclient.go:200-215`, `:221-226` | `:254-269`, `:275-280` | the root's id and call id; title prefix and `_meta` |
| `subagent/pool.go:96-103` | `:147-154` | `Tree`, one root's pools |
| `agent/agent.go:1036-1039` | `:1150-1153` | `runTools` |
| `acpserver/question.go:163-191`, `:156-189`, `:147-191` | `:165-193`, `:158-191`, `:147-193` | `acpPolicy.ask`, `Decide`, the asker |

Not re-read here and left as written: the lines in `acpext`, `session`, `internal`, acp-go-sdk2 and magic-cli-remote that the Findings
cite, and the module cache's.

### The `acpext` tag is contended

D21's "`acpext/v0.8.0` unless another record takes that tag first" now has a contender: 0087's Q19 (`/ps`) also needs a next `acpext` minor
tag, and the latest is still `acpext/v0.7.0`. This record rules nothing on the order and nothing remains to settle: D21's rule decides it, and
[0087-MADR-identify-and-clean-up-stuck-and-orphaned-tool-runs-with-a-registry-and-supervisors.md](0087-MADR-identify-and-clean-up-stuck-and-orphaned-tool-runs-with-a-registry-and-supervisors.md)
R72 only applies it. Whichever record tags first takes `v0.8.0`; the other takes the next free minor tag, and P1's exit says so.

### The critical path

No 0086 phase is on the minion critical path. 0076 needs nothing from 0086 until 0086 P2 replaces R420's interim gate, which stands
until then; 0086 needs 0076 (P6a and P6b done; P10a and P10b, P11a and P11b, P14 not).

Rows: none added, none changed; the count above stands (216, decided 209, out of scope 7, open 0).
