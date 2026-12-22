---
status: in-progress
date: 2026-12-22
associated-madr: "0031-MADR-sdk-current-releases-and-adoption.md"
---
<!-- markdownlint-disable MD013 MD024 MD033 MD036 MD060 -->

# Implement the current SDK releases, and hand back to them what gobble does that they now do

Associated MADR: [0031-MADR-sdk-current-releases-and-adoption.md](0031-MADR-sdk-current-releases-and-adoption.md)

## Goal

gobble pins go-llmprovider-sdk `v1.21.0` (or the tag Q1 settles) and acp-go-sdk2 `v1.20.0`; replies stream live with
the SDK's retry; provider retries are shown; the ACP connection ends after its handlers; and gobble's copies of what the
SDKs do are gone (MADR D1–D8). What D9 leaves is named, not done.

*(2026-10-25: D1's pin is go-llmprovider-sdk `v1.22.2`, go-selfupdate-lib `v1.22.0`, acp-go-sdk2 `v1.20.0`.
acp-go-sdk2's newest tag is `v1.21.0`, which ships D9's update-variant helpers (issue 11). gobble does not pin it
in this plan; that is [gobble-cli#5](https://github.com/maccavelli/gobble-cli/issues/5).)*

*(2026-10-29: the pins are unchanged. The newest tags are acp-go-sdk2 `v1.26.0`, go-llmprovider-sdk `v1.24.1`,
go-selfupdate-lib `v1.22.3` and go-tui-lib/v2 `v2.6.1` (0031-MADR D1's note of this date).
[gobble-cli#6](https://github.com/maccavelli/gobble-cli/issues/6) retargets acp-go-sdk2 to `v1.25.0`, and
`0035-MADR-pin-current-sibling-releases-and-remove-gobble-copies.md` (proposed) to `v1.26.0`. This plan pins
none of them.)*

## Scope

- **In:**
  - `go.mod`, `go.sum`;
  - `llm/llm.go`, `llm/doc.go`, `llm/provider` (`provider.go`, `login.go`), `llm/catalog` (`Price`);
  - `agent` (the turn's retries, a provider retry cause), `acpserver`, `acpclient`, `acpclient/acptest`;
  - `internal/cli`: the view (a cut-off reply, the provider's retry), `login.go`, `auth.go`, `modelscmd.go`, and the
    sign-in's prompter;
  - their tests;
  - records: this pair; dated notes in 0005-PLAN (F4-1b and the waits on the SDK), 0016-MADR (D4, D5), 0023-MADR and
    0023-PLAN (the pins), 0025-MADR and 0025-PLAN (deviation 6, P6); `docs/architecture.md`; `docs/README.md`.
- **Out:** everything in MADR D9; image input and the other things the SDKs lack; 0029-PLAN; the Windows job-object
  race in `internal/proctree`, for its own record.
  *(2026-10-29: image input and most of "the other things the SDKs lack" shipped in go-llmprovider-sdk `v1.23.0`
  (0031-MADR's note of this date). Adopting them is
  [0036-MADR-adopt-go-llmprovider-sdk-new-capabilities.md](0036-MADR-adopt-go-llmprovider-sdk-new-capabilities.md), after
  `0035-MADR-pin-current-sibling-releases-and-remove-gobble-copies.md` pins the tag. They stay out of this plan.)*

## Order

0030-PLAN P5 first commits its deviation 6 and the captures it can make, and leaves its mid-reply capture to this
plan's P2 (a dated deviation in 0030-PLAN). Then P1 to P5 here, in order; then 0029-PLAN.

**Q3, the order.** As above (recommended); or this plan after 0029-PLAN, the mid-reply capture waiting until then.
The owner's answer, 2026-10-22: "0030 P5, then 0031, then 0029". The tag is `v1.21.0` (MADR Q1), and P4 is in
(MADR Q2). This plan stays `proposed` until the owner approves its execution.

## Implementation Steps

### P1 — the pins (D1)

1. `make check-libs` for go-llmprovider-sdk at the tag Q1 settles and for acp-go-sdk2 at `v1.20.0`: the scratch
   clone, `apidiff`, the libraries' tests and `govulncheck`. Each report's result goes in the execution record.
2. `go get github.com/maccavelli/go-llmprovider-sdk@<tag> github.com/maccavelli/acp-go-sdk2@v1.20.0`, `go mod tidy`.
   No code change is expected; one that is needed is a deviation.
3. Records: `docs/architecture.md`'s pin table; `docs/README.md`; a dated note in 0023-MADR's table and 0023-PLAN
   that the pins moved here.
4. Gates (below). Commit.

### P1a — the current pins (D1's amendment of 2026-10-23)

*Added 2026-10-23, approved by the owner's "Proceed" that day. It runs after P5 and before P4, which it unblocks.*

1. `make check-libs` for go-llmprovider-sdk at `v1.22.0`, go-selfupdate-lib at `v1.17.2` and acp-go-sdk2 at
   `v1.20.0`. Its results go in the execution record. *(This step ran before approval, read-only on scratch clones;
   see P1a's record.)*
2. `go get github.com/maccavelli/go-llmprovider-sdk@v1.22.0 github.com/maccavelli/go-selfupdate-lib@v1.17.2`, then
   `go mod tidy`. No code change is expected; a change that turns out to be needed is a deviation.
3. `.github/workflows/ci.yml`: move the `build` and `release` jobs' `uses:` from `adc2c757… # v1.17.0` to
   `036289ecc701d84c7749f4950a57a154c1af2cf4 # v1.17.2`, the commit that `v1.17.2^{}` names (0023-MADR A2).
4. Records:
   - `docs/architecture.md`'s pin table and `README.md`'s stack;
   - a dated note in 0023-MADR (A1, A2) and in 0023-PLAN that the go-selfupdate-lib pin moved here;
   - a note in this plan's P4 that its hold is lifted;
   - `docs/README.md`.
5. Gates, as P1's (Verification). Commit.

P1a leaves out two things:

- go-tui-lib, for the reason D1's amendment gives;
- P4 itself, which resumes only at the owner's word.

### P1b — go-llmprovider-sdk `v1.22.2` and go-selfupdate-lib `v1.22.0` (D1's second amendment)

*Added 2026-10-23, revised 2026-10-24 to the owner's versions, and approved by the owner's "committed, proceed" that day. It runs before P4b.*

1. `make check-libs` for go-llmprovider-sdk at `v1.22.2` and go-selfupdate-lib at `v1.22.0`. *(This step ran before
   approval, read-only on scratch clones; see P1b's record.)*
2. `go get github.com/maccavelli/go-llmprovider-sdk@v1.22.2 github.com/maccavelli/go-selfupdate-lib@v1.22.0`, then
   `go mod tidy`. No code change and no other module's move is expected; either is a deviation.
3. `.github/workflows/ci.yml`: move the `build` and `release` jobs' `uses:` from `036289ec… # v1.17.2` to
   `84805563ed252df384f59ced45a3daf529702ab4 # v1.22.0`, the commit that `v1.22.0^{}` names (0023-MADR A2).
4. Records:
   - `docs/architecture.md`'s pin table and `README.md`'s stack;
   - a dated note in 0023-MADR (A1, A2) and in 0023-PLAN that the pins moved again here;
   - D1's second amendment, accepted;
   - `docs/README.md`.
5. Gates, as P1's (Verification), with the P4a sign-in tests run four times, since the wizard changed under them.
   Commit.

P1b leaves out:

- `gobble update`, which would use `DefaultHTTPClient`: it is 0005-PLAN F10 step 4, a feature of its own;
- go-tui-lib, still unrequired, and acp-go-sdk2, already at its newest tag.

### P2 — live streaming, a cut-off reply, provider retries (D2–D4)

1. **Tests first,** each seen failing on the current code or a stub, on an `httptest` server streaming Server-Sent
   Events in the providers' own wire format (as `llm/provider/wire_test.go` does), never a real service:
   - the adapter reports `NativeStreaming` for a `Supported` provider and not for OpenCode;
   - a turn's first text delta reaches the agent's consumer before the server has sent its last event;
   - a failure before the first delta is retried, and the turn's text is shown once;
   - a failure after the first delta is not retried by the SDK or by the agent's offline and empty-reply retries:
     the server sees one request, the turn ends with the error, and the text is shown once;
   - a provider retry reaches the turn as a retry of the provider's cause, with its attempt, delay and error class;
   - the view shows a reply cut off by an error with the text already drawn and one line saying it was cut off.
2. **The code:** `WithStreamRetry` with `notify` in `llm/provider/provider.go`; `NativeStreaming` from the wrapper;
   a provider retry event in `llm` and a `RetryProvider` cause in `agent`, the notice carried from `notify` to the
   call through its context; the agent marks a call that has yielded text or thinking and does not resend it; the
   view's cut-off line; `llm/llm.go` and `llm/doc.go` say what is now true.
3. **0030-PLAN P5's capture of a resize mid-reply,** on macOS, the Linux machine and the Windows laptop, through its
   scratch tools, the stub streaming over two seconds: the narrowing lands between the reply's first and last bytes,
   and the check passes.
4. **Negatives,** one at a time on a scratch copy: `WithRetry` back (buffered); the resend after a delta allowed; the
   notice dropped; the cut-off line missing.
5. Records: 0005-PLAN's F4-1b and "issue 3" waits noted as done here; `docs/README.md`'s waits. Gates. Commit.

### P3 — the ACP connection's end, and its constants (D5, D6)

1. **Tests first:**
   - `acpclient.Conn.Close` does not return while a `SessionUpdate` handler still runs, and returns within its
     timeout when one never ends;
   - `acpserver.Serve` returns the input's error when the input fails, and nil at its end;
   - `acptest`'s cleanup fails a test whose handler outlives the connection.
2. **The code:** `Wait` and `Err` in `Serve`, `Conn.Close` and `acptest`, each bounded; the SDK's error codes and
   discriminators for the literals 0031-MADR names; `acpserver/binary_test.go` on `agentproc`.
3. **Negatives:** `Wait` dropped from `Close`; `Err` ignored in `Serve`; a literal code changed.
4. Records: 0016-MADR D4 and D5 noted as carried out here. Gates. Commit.

### P4 — the SDK's credential step (D7; only if Q2 keeps it here)

*(2026-10-22, deviation 3: P4 waits for three go-llmprovider-sdk changes, and its code lives in `llm/provider`;
see P3's record.)* *(2026-10-23: the three changes ship in go-llmprovider-sdk `v1.22.0`, pinned by P1a; the hold
is lifted, and P4 resumes at the owner's word.)*

1. **Tests first,** every sign-in against an `httptest` server and a scripted `wizard.Prompter`; no test opens a
   browser, reaches a real sign-in, or writes outside a temporary `GOBBLE_HOME`:
   - `/login`, `gobble auth login` and the first-run offer each ask through gobble's prompter and save to
     `auth.json` in its shape, for a key, Grok's browser and device sign-ins, Kilo's device sign-in (saved as a key)
     and the ChatGPT plan sign-in;
   - no endpoint is asked; the methods gobble does not offer are not listed;
   - a refused key is asked again, and its notice carries the class and status, not the service's text;
   - gobble's model picker, not the wizard's, chooses the model.
2. **The code:** a `wizard.Prompter` over the line session; the three entry points on `ResolveCredential`; the parts
   of `internal/cli/login.go` and `auth.go` the wizard replaces, removed; OpenAI's sign-in no longer refused, with
   the terms the SDK's `auth` package names honoured.
3. **Negatives:** `KiloDeviceKey` off (a session saved); `NoEndpointPrompt` off (an endpoint asked); the store
   bypassed.
4. Records: 0025-MADR deviation 6 and 0025-PLAN P6 noted as superseded by this phase. Gates. Commit.

*(2026-10-23, deviation 5: the steps above are replaced by P4a and P4b below; see deviation 5's entry.)*

#### P4a — the existing sign-ins through the wizard

1. **Tests first,** each seen failing on the unchanged code or a stub. No test opens a browser, reaches a real
   sign-in or writes outside a temporary `GOBBLE_HOME`.
   - **Where they run:** `llm/provider`'s tests use its in-process issuer (`login_test.go`), reached through an HTTP
     client that sends every request to it, and a scripted prompter.
   - **`SignIn` offers only gobble's methods for each provider:**
     - Grok: the API key, the browser and the device sign-ins, without its token paste or its CLI import;
     - Kilo: the API key and the device sign-in;
     - OpenAI: the API key alone, since the ChatGPT plan is P4b.
   - **A forced method asks no menu.**
   - **Grok's browser sign-in:**
     - it saves the session to the store;
     - with a prompter that gives up a read, it returns after the callback with no Enter;
     - under `NoPastePrompt` the prompter is never read.
   - **Grok's device sign-in** gives `ShowDeviceCode` the URL, the code and a non-zero expiry, then saves the session.
   - **Kilo's device sign-in** returns the token as a key marked as the device's, and saves no session.
   - **A typed key the listing refuses** is asked again, up to three times. Neither the notice nor the returned
     error carries the service's text. An empty key ends the sign-in.
   - **In `internal/cli`:**
     - `/login`, `gobble setup` and the first-run offer save `auth.json` in its shape, through the wizard;
     - `gobble auth login --json` emits `device_code` with `expires`, `browser_url` and `saved`, and reads nothing.
2. **The code:**
   - **`llm/provider`:** a `Prompter` interface of gobble's, and `SignIn` over `wizard.ResolveCredential`, with:
     - `TokenStore` from the login store;
     - `KiloDeviceKey`;
     - `NoEndpointPrompt`;
     - `SkipMethods` computed per provider;
     - `Discover`, its listing with gobble's client name and no model metadata;
     - `ShowDeviceCode`, `NoPastePrompt` and `OpenURL` from the caller.
   - **`internal/cli`:**
     - `questions` implements the prompter, `InputContext` included;
     - `signIn`, `typedKey` and `loginWith` go through `SignIn`;
     - `signInMethods` comes from the methods `SignIn` offers;
     - `BrowserLogin`, `DeviceLogin` and `KeyLogin` are removed once nothing calls them.
   - **Kept:**
     - `--api-key -`, a key from stdin with no menu and no check;
     - `gobble auth logout`, gobble's own words and revocation;
     - gobble's provider menu, with its credential words;
     - `HasLogin` and `HasKeyLogin`, which still decide which stored logins gobble uses.
3. **Negatives,** one at a time on a scratch copy:
   - the per-provider `SkipMethods` dropped, so OpenAI's browser sign-in is offered;
   - `ShowDeviceCode` unwired, so the `device_code` event is missing;
   - `NoPastePrompt` off under `--json`, so the prompter is read;
   - `InputContext` removed, so the sign-in waits for an Enter.
4. **Records:**
   - 0025-MADR deviation 6 noted as superseded by P4a;
   - `docs/architecture.md`;
   - `docs/README.md`.

   Then the gates, and a commit.

#### P4b — the ChatGPT plan sign-in (0025-PLAN P6, 0005-PLAN F4-3d)

1. **Measure first,** as 0025-PLAN P6 step 1 says:
   - the SDK's `LoginChatGPTPlan` and `OAuthSession.PlanUsage`;
   - the OpenAI provider under a plan session;
   - the wizard offering the plan with `AgentName` set;
   - OpenAI's terms page read again, with its date recorded.

   A difference from 0031-MADR D7 is a deviation.
2. **Tests first,** against a scripted issuer:
   - `/login openai` and `--method chatgpt-plan` offer the plan and the API key only;
   - the plan session's fields (`Resource`, `Scope`, `IDToken`, `HostID`) go through `provider.Login`, `auth.Entry`
     and the store, and back unchanged;
   - the OpenAI provider is built with the session;
   - a second sign-in reuses the client;
   - the consent is asked once and saved, and without it no title or automatic compaction request is made under the
     plan.
3. **The code:**
   - `AgentName` "gobble";
   - `HasLogin` true for an OpenAI plan session;
   - the refusal in `loginWith` removed;
   - the consent setting, with its schema and template entry.
4. **Records:**
   - 0025-PLAN P6 and 0005-PLAN F4-3d noted as done here;
   - 0005-MADR's ChatGPT row;
   - `README.md`;
   - `docs/README.md`.

   Then the gates, and a commit.
5. **Live check** by the owner's own sign-in, `gobble auth login openai --method chatgpt-plan`, then one turn on a
   plan model. It is recorded without any credential.

*Amended 2026-11-10 (the MADR's D7 amendment of this date; P4b-Q1 (a), Q2 (a), Q3 (b), Q4 (a), answered the same
day). The steps above stand as P4b's intent, carried out as P4b-1 and P4b-2 below. Under Q3 (b), P4b-2 runs as one
root phase, and one commit, with 0049-PLAN P5b. P4b-2 step 2's pin serves both, and that phase's gates, record and
live check cover both. Its record is written in both PLANs, each for its own steps.*

#### P4b-1 — acpext: openai's entry (rides on `acpext/v0.4.0`)

1. **C1.** `HEAD` is after `6cee0af`, and `acpext/v0.4.0` is not yet tagged. If the owner has tagged it, this is a
   deviation: the entry then needs `v0.5.0` (P4b-Q3 (c)).
2. `acpext/auth.go`: openai's entry becomes `{ID: "openai", Name: "OpenAI", Command: "gobble auth login openai",
   Login: true}`. Its doc says that a `Login` provider may also take a key, through the same command's menu.
3. `acpext/auth_test.go`'s `TestAuthProviders` wants the new entry. Seen failing on a scratch copy against the old one.
4. apidiff from `acpext/v0.3.0`, together with 0049-PLAN P5a's change: compatible, since no exported type changes, and
   the list's value is the contract's data. `acpext/doc.go`'s "Versions" paragraph already says a client takes what it
   does not know.
5. The root is not changed. It still requires acpext `v0.3.0`, so `TestAcpextAuthProvidersAreTheRegistry` passes
   unchanged.
6. Gates (C6), acpext's tests on the Linux machine and the Windows laptop. Staged; the owner commits, pushes, and tags
   **this** commit `acpext/v0.4.0`, in `v0.3.0`'s form.

##### P4b-1 record (2026-11-10)

C1: `HEAD` `34365d6` (P4b's re-scope), `origin/main` `6cee0af`, the tree clean; acpext `v0.3.0` required, and no
`acpext/v0.4*` tag locally or on origin. No deviation.

1. **`acpext/auth.go`:** openai's entry is `{ID: "openai", Name: "OpenAI", Command: "gobble auth login openai",
   Login: true}`. `AuthProvider`'s doc says a provider with a sign-in may still take a key through its command, as
   OpenAI's offers its ChatGPT plan sign-in and its API key.
2. **`acpext/auth_test.go`:** `TestAuthProviders` wants the new entry. `go -C acpext test` ok. The root, still on
   `v0.3.0` from the proxy, passes `TestAcpextAuthProvidersAreTheRegistry` unchanged.
3. **Seen failing** (C2), `p4b1_0031_breaks.py`, a scratch copy of the module per case, `GOPROXY=off`. The control
   passed; `cases not as expected: 0`. Each break fails `TestAuthProviders` at `auth_test.go:27`:
   * `auth.go` before P4b-1, with the test: `{ID:openai Name:OpenAI Command:gobble auth login openai --api-key -
     Login:false}`;
   * `Login` set but the key's command kept: `… --api-key - Login:true}`;
   * the bare command with `Login` unset: `… Command:gobble auth login openai Login:false}`.
4. **apidiff** from `acpext/v0.3.0`, taking P5a's and this change together: `-incompatible` empty, and "Compatible
   changes: - ErrorData.WindowMinutes: added". The entry is the list's data, not an exported type, so apidiff does not
   see it. `TestAuthProviders` holds it, and the root's registry test will hold it at P4b-2's pin.
5. **Not changed:** the root and its guides. `docs/guides/credentials.md` and `choosing-a-model.md` describe the root's
   behaviour, and P4b-2 updates them.
6. **Gates** (C6):
   * `make pre-add-check FILES="acpext/auth.go acpext/auth_test.go"`: `2 file(s) clean (gofmt, golint,
     govulncheck)`. `make check-acpext-deps`: `ok`.
   * macOS: `make preflight` exit 0, `preflight passed`; `make race` exit 0, 39 ok.
   * The Linux machine and the Windows laptop (`TMP`/`TEMP` set), a scratch copy each: acpext's tests ok; `go test
     -count=1 ./...` 38 ok; `-race` 38 ok; on each host, exit 0 and no `FAIL`.
   * `make check-records markdownlint` after this record: exit 0. The identifier scan of the diff (the local account
     name, the dev hosts' names, the org's mail domain, and real-machine home and temporary paths): nothing found.
7. **The owner's, not done here:** the commit and its push, then the annotated tag `acpext/v0.4.0` on **this** commit,
   in `acpext/v0.3.0`'s form, and its push. P4b-2 with 0049-PLAN P5b starts when
   `go list -m github.com/maccavelli/gobble-cli/acpext@v0.4.0` succeeds through the proxy.

#### P4b-2 — the root: the plan sign-in, and the pin to `acpext/v0.4.0`

*Superseded 2026-11-10, and not carried out as written.* The owner's Q6 folds P4b-2 into
`0051-PLAN-sign-in-through-acp-elicitation-on-the-sdk-auth-contract.md` and
`0052-PLAN-finish-the-chatgpt-plan-sign-in-on-the-sdk-engine.md`. Both are `proposed` and not yet committed, so they
are named without links. Steps 1 to 10 map there:

- step 1's measurement is redone against the SDK minor that carries go-llmprovider-sdk's 0074 and 0075;
- step 2's pin is 0051-PLAN P2 and P4 (acpext `v0.5.0`);
- step 3, the store, is 0052-PLAN P1 and P2;
- step 4, the sign-in (`HasLogin("openai")`, the menus, and `gobble acp --login openai` offering the plan and the API
  key), is 0051-PLAN P4 and P7 with 0052-PLAN P3 and P4;
- steps 5 and 6, the provider and the consent, are 0052-PLAN P3 and P4;
- step 7's tests are those PLANs' tables;
- step 8's records are 0052-PLAN P4 and P6;
- step 10's live check is 0052-PLAN P6's L5. Its 0049-PLAN P5b part is P5b-1 (0049-PLAN, landed now) and P5b-2
  (0051-PLAN P4 step 1).

The work is archived on the local branch `wip/0031-p4b2-chatgpt-plan` *(2026-11-29, 0077-MADR B1: the branch was deleted on 2026-11-28; `1406bd6` is kept by the annotated tag `archive/wip-0031-p4b2`, here and on origin.)* (`1406bd6`) and as a patch, and is cleared from
`main`'s tree. This is 0052-PLAN's Deviation 1, of 2026-11-11.

1. **Measure first**, as step 1 above says, against go-llmprovider-sdk `v1.29.0`:
   - `LoginChatGPTPlan`'s options and errors;
   - the wizard's offer with `AgentName`;
   - the openai provider's requests under a plan session (the Responses API, billed to the plan);
   - what `InputCode` is asked for;
   - OpenAI's terms page, read again, with its date recorded.

   A difference from the MADR's D7 amendment is a deviation.
2. **The gate:** `go list -m github.com/maccavelli/gobble-cli/acpext@v0.4.0` succeeds through the proxy, then
   `go get` and `go mod tidy` for that line alone.
3. **The store.** `provider.Login`, `auth.Entry` and `sdkStore` carry `Resource`, `Scope`, `IDToken` and `HostID`.
   `auth.json` writes them under names of gobble's, and keeps every other member's bytes. The `String` and `LogValue`
   of `Login` show none of the secrets, `IDToken` included.
4. **The sign-in.**
   - `methodIDs` gains `chatgpt-plan` → `llmprovider.AuthChatGPTPlan`. `Methods("openai")` is `api-key` and
     `chatgpt-plan`, and the wizard still skips the two ChatGPT sign-ins that sign in as another app.
   - `wizard.Options.AgentName` is `"gobble"`.
   - `HasLogin("openai")` is true for gobble's stored plan session.
   - `loginWith`'s refusal is removed.
   - `gobble acp --login openai` offers the plan and the API key.
   - Under P4b-Q4 (a), `InputCode` reads the pasted callback URL in both terminals.
5. **The provider.** An openai provider with a stored plan session is built on it, through the SDK. A second sign-in
   passes `Previous`, so no second client is registered.
6. **Consent** (P4b-Q2 (a)). A setting, its schema and its template entry, asked once at the plan sign-in. Without
   it, under a plan session, no title request (`smallModel`) and no automatic compaction are made; a manual `/compact`
   is.
7. **Tests**, against a scripted issuer, each seen failing on a scratch copy:
   - the menus offer the plan and the key only;
   - the four fields go through `Login`, `Entry` and the store and back unchanged, and appear in no log;
   - the provider is built with the session;
   - a second sign-in reuses the client;
   - the consent is asked once and saved, and without it no title or automatic compaction request is made;
   - `TestAcpextAuthProvidersAreTheRegistry` passes against `v0.4.0`;
   - `gobble acp --login openai` signs in with a pasted callback URL.
8. **Records:** 0025-PLAN P6 and 0005-PLAN F4-3d noted as done here; 0005-MADR's ChatGPT row; `README.md`;
   `docs/guides/credentials.md`; `docs/architecture.md`'s acpext requirement row at `v0.4.0`; `docs/README.md`.
9. Gates (C6). Staged; the owner commits.
10. **Live check** by the owner, as step 5 above, recorded without any credential. ~~Then 0049-PLAN P5b runs on the
    pinned `v0.4.0`, and #3 can close.~~ *(Q3 (b): 0049-PLAN P5b's steps 2 to 8 are in this same phase and commit;
    after it, #3 can close.)*

##### P4b-2 record (2026-11-10, in progress)

C1: `HEAD` `d6c10a5` (P4b-1), equal to `origin/main`, the tree clean. acpext `v0.3.0` and go-llmprovider-sdk `v1.29.0`
are required. `acpext/v0.4.0` is an annotated tag that peels to `d6c10a5`, and the proxy serves it
(`github.com/maccavelli/gobble-cli/acpext v0.4.0`, after four tries).

**Step 1, measured** (go-llmprovider-sdk `v1.29.0`, read in the module cache):

- `LoginChatGPTPlan` (`llmprovider/auth/oauth_plan.go:94`):
  - it refuses a blank `AgentName`, and a `Previous` that is not a plan session with an issued client, as
    `ErrInvalidRequest`;
  - it refuses a grant without `chatgpt.tokens.use.direct` as `ErrNotPermitted`;
  - the browser flow has a timeout, and `InputCode` races the loopback listener.
- The wizard (`wizard/auth.go`):
  - it offers `AuthChatGPTPlan` only with `AgentName` set (`:80-92`);
  - `resolveChatGPTPlan` (`:258-299`) loads the stored OpenAI session and passes it as `Previous` when it is a plan
    session;
  - with none, it first asks OpenAI's notice, "You're using your ChatGPT plan: … Continue?";
  - its paste prompt is "Paste the redirected URL if the browser does not return" unless `NoPastePrompt` is set
    (`:747-771`).
- The openai provider sends a plan session's requests to the platform's Responses API (`providers/openai/openai.go:1-4`).

**Deviation 1 (2026-11-10), the terms page.**
- **What was found.** Step 1 asked for OpenAI's terms page to be read again. It answered HTTP 403 to an automated
  fetch. The developer page, `developers.openai.com/siwc/token-sharing-open-source` (undated), loaded. It scopes plan
  usage to open-source and locally hosted apps, and says each host keeps its own opaque host id.
- **The owner's reading.** The owner chose to read the page and record it, and pasted its text: "Sign in with ChatGPT
  Terms", effective 2026-11-04.
- **The answers.** Three points the spec had not settled were put to the owner, and the owner answered:
  - §1 storage: own host only, disclosed;
  - §2.3: a privacy notice at sign-in;
  - §2.4: the consent is a setting, named in the notice.
- **The phone sign-in.** The owner asked for the Codex-like phone sign-in. It was answered as the browser flow with a
  pasted callback URL, since the device-code flow is the Codex client's.
- **What changes here.** All of this is recorded in the MADR's D7 amendment ("The terms, read 2026-11-10"). Steps 4
  and 6 gain:
  - **the notice**, shown before the browser opens, through gobble's `Prompter`, by gobble's own code before it calls
    the wizard. It names the stored items, where they are, that they go only to OpenAI, how to remove them, that the
    host must be the user's own and the file not copied, and how to turn the background consent off;
  - **the guide**, `docs/guides/credentials.md`: the same, and the phone flow, step by step;
  - **a test** that the notice is shown before any browser URL, and that it names `gobble auth logout openai` and the
    consent setting.

  No other file is added to the phase.

**Closed 2026-11-10, not completed.** The owner chose to fold P4b-2 into the redesign (Q6 of magic-cli-remote's
`docs/reports/0245-REPORT-non-api-key-auth-across-magic-gobble-and-the-sdk.md`). What was built was archived on
2026-11-11 on the local branch `wip/0031-p4b2-chatgpt-plan` (`1406bd6`), and as a patch whose SHA-256 is
`8b89cbb7dc2da2d3caddb5f8148eede5084c668247ba510a0ce3cd8c08b71063`, then cleared from `main`'s tree. 0052-PLAN P1
takes its parts from there.

Deviation 1's reading of the terms is kept. The MADR's supersession of 2026-11-10 says which of its answers change.
Not done here: steps 2 to 10.

### P5 — the smaller copies, and the records (D8)

*(2026-10-22, deviation 4: the search alone, and the records; see P5's record.)*

1. **Tests first:** `gobble models --search` finds what `catalog.Search` finds; `Price` equals `ModelCost.RatesFor`
   on tiered and flat models; a reply's usage counts `CacheWrite1hTokens`; `HasLogin` and `HasKeyLogin` follow the
   registry's `AuthMethods`.
2. **The code:** each replaced by the SDK's; `binary_test.go` already moved in P3.
3. **Records:** the stale waits on the SDK, each with a dated note (0005-PLAN's cache-write accounting, 0005-MADR's
   estimated usage, 0012-PLAN P7, 0004-MADR's `NativeStreaming` line); `docs/architecture.md`; `docs/README.md`;
   this plan complete.
4. Gates. Commit.

## Verification

- Every new test seen failing first, its failure quoted in the record; negatives on a scratch copy, one at a time.
- Each phase:
  - the pre-add check on its Go files;
  - on macOS, the Linux machine and the Windows laptop: the tests, the race detector, `make preflight` (on the
    copies, to `verify-build-metadata`), `make check-records markdownlint`, `make perf`, and `make probe-conhost` on
    the laptop.
- P1: `make check-libs`'s reports for both tags.
- P2: the mid-reply capture on all three hosts; the owner's live turn against a real provider.
- No test reaches a real service, a browser or a real sign-in.

## Rollout and Rollback

One commit per phase. Reverting P2 restores buffered replies and silent provider retries. Reverting P3 restores the
old connection end. Reverting P4 restores gobble's own sign-in, and `auth.json` stays readable by both, since its shape
does not change. Reverting P1 needs every later phase reverted first, since they use the new tags' names.

## Execution record

Approved by the owner's "Commit to main, then proceed", 2026-10-22, after the MADR's answers were recorded and
0030-PLAN P5 was committed (`3ec6761`).

### P1 execution record (2026-10-22)

1. **`make check-libs`** (`scripts/check_libs.py --lib … --tag …`), each on a scratch clone:
   - go-llmprovider-sdk, pinned `v1.17.0`, checking `v1.21.0`: get and tidy, version, modules, build, vet for linux,
     darwin and windows, test, api, govulncheck and advisories all `ok`; "0 failing checks".
   - acp-go-sdk2, pinned `v1.16.3`, checking `v1.20.0`: the same twelve checks `ok`; "0 failing checks".
2. **The pins:** `go get github.com/maccavelli/go-llmprovider-sdk@v1.21.0 github.com/maccavelli/acp-go-sdk2@v1.20.0`,
   `go mod tidy`. `go.mod`: the two lines (`v1.17.0` → `v1.21.0`, `v1.16.3` → `v1.20.0`); `go.sum`: those modules'
   four lines; no other module moved. No code changed: `go build ./...` and the tests passed as they were.
3. **Records:** `docs/architecture.md`'s pin table; `README.md`'s stack; dated notes in 0023-MADR (A1), 0023-PLAN
   (its "not done here") and `docs/README.md`'s 0005-PLAN entry, that the pins moved here and F4-1b is P2.
4. **Gates:**
   - The pre-add check on every tracked Go file: `577 file(s) clean (gofmt, golint, govulncheck)`.
   - macOS: `make preflight`, `preflight passed`; the tests and the race detector, 36 packages ok each.
   - The Linux machine and the Windows laptop, on a copy of the tree: the tests and the race detector, 36 packages
     ok on each; `make preflight` reached `apidiff` (golangci-lint `0 issues.`, govulncheck "No vulnerabilities
     found.") and stopped at `verify-build-metadata`, as the copies are not git checkouts.
   - `make check-records markdownlint`: exit 0 on each host.
   - The Windows laptop, `make probe-conhost`: `--- PASS: TestConhost`.
   - `make perf`, each within three times its baseline: macOS ReplyRender 32.7 µs, Reprint 9.67 ms,
     LineSessionStart 924 µs, KeyDraw 1.52 µs; the Linux machine 95.8 µs, 23.1 ms, 2.64 ms, 3.98 µs; the Windows
     laptop 29.8 µs, 7.81 ms, 4.99 ms, 1.09 µs.

**P1 complete, 2026-10-22.**

### P2 execution record (2026-10-22)

**A correction to step 1, 2026-10-22.** Step 1 says the tests stream "as `llm/provider/wire_test.go` does". It does
not: its canned wire answers JSON, which is all a buffered provider asks for. A probe on a scratch copy, with
`WithStreamRetry` in place of `WithRetry`, failed eleven `llm/provider` tests: ten wire tests with "stream ended
before" each wire's last event (`response.completed`, `message_stop`, `interaction.completed`, `[DONE]`), and
`TestNewReportsRetryCapabilities`, which asserts the buffering this phase removes. The agent's and the CLI's tests
passed unchanged. So the canned wire now answers each request in the form it asks for: JSON when it is not
streamed, and, when it is, the same reply as the wire's Server-Sent Events (`llm/provider/wire_sse_test.go`), the
empty-answer and refusal cases included. The converted tests pass on the buffered code before any change, and pass
streamed. There was no choice for the owner here: no route but the tests' conversion keeps the tree correct.

**Deviation 1, 2026-10-22, decided by the owner** ("Keep the re-run; guard failures only"). The agent's guard, as
MADR D3 first worded it ("a call that has yielded text or thinking is not sent again by the agent's offline or
empty-reply retries"), failed four cases of `TestEmptyReplyRunsAgain` (`agent/retry_test.go:201`, `:225`, `:238`,
`:254`): a reply that completes with thinking alone is empty by 0005-PLAN F5-1 decision 4, and is run again. The
guard now applies to a call that fails after showing text or thinking; a completed thinking-only reply is run again
as before. 0031-MADR D3 is amended; F5-1 and its tests are unchanged.

**Deviation 2, 2026-10-22, decided by the owner** ("Cause is the class"). 0005-PLAN F5-1 decision 5 planned the
SDK's retries to reach a client as `_gobble/retry` with `cause` `provider`; step 2 built them with the failure's
class as the cause, which the view's existing line shows ("retrying: rate-limited (attempt 1 of 3)"). The class it
is: 0031-MADR D4 is amended, 0005-PLAN's line is annotated, and the comments in `agent/event.go` and
`acpclient/update.go` that listed two causes now say the set is open.

1. **Tests first,** each seen failing on the buffered code, with `llm.ProviderRetry` added as a stub nothing
   produced:
   - `llm/provider/stream_test.go`, on canned wires for OpenAI, Claude, Gemini and Together, one per wire:
     - `TestStreamIsLive`: the wire holds the rest of the reply until the first text delta reaches the caller, or
       2 s pass. Failed on every wire: `stream: … invalid character 'e' looking for beginning of value (streamed
       false)`, the buffered provider asking for no stream.
     - `TestFailureAfterFirstDeltaNotRetried`: the stream cut after its first delta. Failed with `text ""`.
     - `TestProviderRetryReported`: a 503, then the stream. Failed as the others did.
     - `TestNewReportsRetryCapabilities`, turned round: `openai: native streaming false, want true`, and the same
       for Claude; OpenCode's best-effort stays false.
   - `agent/retry_test.go`:
     - `TestNoResendAfterShown/offline_after_text`: the half-shown text was sent again after an offline wait,
       `after 2 requests`;
     - `TestNoResendAfterShown/empty_after_thinking`: an empty-answer error after thinking, sent again;
     - `TestProviderRetryShown`: `retries []`.
   - `internal/cli/cutoff_test.go`, `TestCutOffReply`: `mid-reply` failed, `the cut-off line shown false, want
     true`; `before any reply` and `after a tool ran` passed, and stay as guards.
2. **The code:**
   - `llm/provider/provider.go`: `WithStreamRetry(p, policyOf(r), notice)`. `notice` hands each `RetryNotice` to a
     hook the call puts in its context; the hook yields `llm.ProviderRetry` (attempt, of how many, the wait, and
     `FailureKind`'s class) before the call's events, and a caller that stops there cancels the wait.
     `NativeStreaming` comes from the wrapped provider.
   - `agent/agent.go`: the reply marks `shown` once text or thinking is yielded. A call that fails after that ends
     the turn with its error and is not sent again by the offline, empty-reply or overflow resends (deviation 1). A
     `ProviderRetry` is a `Retry` start of its class (deviation 2), ended when the call's events begin or it ends.
   - `internal/cli/view.go` and `line.go`: the view marks a reply or thinking drawn last, cleared by a tool call
     or a plan; when the prompt fails, `cutOff` writes "(the reply was cut off)", dimmed, on its own line before the
     status line and the error, and keeps it for a reprint.
   - `llm/doc.go`, `llm/llm.go`: what is now true of the stream.
3. **The capture of a resize mid-reply** (0030-PLAN P5's, deviation 7 there), with 0030-PLAN P5's scratch tools,
   gobble built from this tree, the stub streaming over 2.2 s:

   | Host | Narrowing | Check | Narrowed at byte, within the reply's |
   |---|---|---|---|
   | macOS | re-wraps, cursor down | ok: 1 reply of 32 rows | 415, of 365–2024 |
   | macOS | re-wraps, cursor kept | ok | 421, of 397–2055 |
   | macOS | cuts | ok | 403, of 379–2037 |
   | The Linux machine | re-wraps, cursor down | ok | 800, of 776–2725 |
   | The Linux machine | re-wraps, cursor kept | ok | 829, of 805–2768 |
   | The Linux machine | cuts | ok | 844, of 794–2757 |
   | The Windows laptop | Windows' own | ok | 764, of 740–3393 |

   The mid-prompt captures were run again with streaming, and all seven passed. The timing probe of 0030-PLAN P5's
   deviation 7, which then saw the whole reply 12 ms after Enter, now saw its first text at 78 ms and its last at
   2.224 s, with the stub's stream running 0.004–2.215 s.
4. **Negatives,** one at a time on a scratch copy:
   - **The buffering `WithRetry` back:** `TestNewReportsRetryCapabilities` (`openai: native streaming false, want
     true`) and `TestStreamIsLive` (`streamed false`).
   - **The provider's notices dropped:** `TestProviderRetryReported`, `retries [], want one: attempt 1 of 3,
     unavailable, with its wait`.
   - **A resend allowed after text was shown:** `TestNoResendAfterShown`, `after 2 requests`.
   - **The provider's retry not shown by the agent:** `TestProviderRetryShown`, an end with no start.
   - **The cut-off line missing:** `TestCutOffReply`, `the cut-off line shown false, want true`.
   - **A tool not ending the reply:** `TestCutOffReply`, `the cut-off line shown true, want false`.

   Six mutations, six failures; the restored copy passed.
5. **Records:** 0031-MADR D3 and D4 amended (deviations 1 and 2); dated notes in 0005-PLAN (decision 3, F4-1b;
   F5-1 decision 5, issue 3), in `docs/README.md`'s 0005 entry, and in 0030-PLAN P5's deviation 7.

**Found by the gates and fixed in the phase:** `perfsprint`'s string concatenation in a loop, twice, and
`staticcheck`'s QF1001, all in the new tests.

**Gates:**

- The pre-add check on the seventeen changed `.go` files: `17 file(s) clean (gofmt, golint, govulncheck)`.
- macOS: `make preflight`, `preflight passed`; the tests and the race detector, 36 packages ok each.
- The Linux machine and the Windows laptop, on a copy of the tree: the tests and the race detector, 36 packages ok on
  each; `make preflight` reached `apidiff` (golangci-lint `0 issues.`, govulncheck "No vulnerabilities found.") and
  stopped at `verify-build-metadata`, as the copies are not git checkouts.
- `make check-records markdownlint`: exit 0 on each host.
- The Windows laptop, `make probe-conhost`: `--- PASS: TestConhost`.
- `make perf`, each within three times its baseline: macOS ReplyRender 32.9 µs, Reprint 9.39 ms, LineSessionStart
  827 µs, KeyDraw 1.54 µs; the Linux machine 123 µs, 28.4 ms, 3.24 ms, 5.09 µs; the Windows laptop 29.5 µs, 7.73 ms,
  5.13 ms, 1.10 µs.

**Not done, for the owner:** a live turn against a real provider, which the plan's verification asks the owner to
take; the owner's look at 0030-PLAN P5 is also still to come. P2 is committed with the rest of its steps done.

### P3 execution record (2026-10-22)

1. **Tests first,** each seen failing on the old code. `acpclient`'s and `acptest`'s close timeouts became package
   variables, with no change in behaviour, so a test can shorten them.
   - `acpclient/close_test.go`:
     - `TestCloseWaitsForHandlers`: a session's update handler takes 300 ms. Failed with "Close returned while a
       session update was still being handled".
     - `TestCloseBoundedWhenAHandlerHangs`: one never returns, the timeout set to 300 ms. Failed with `Close: <nil>,
       want an error saying the handlers did not stop`.
   - `acpserver/serve_test.go`, `TestServeReportsABrokenInput`: a reader that fails. Failed with `Serve over a broken
     input: <nil>, want its error`; at the input's end, nil, as before.
   - `acpclient/acptest/cleanup_test.go`, `TestCleanupWaitsForHandlers`: `Connect`'s cleanup run by a stand-in
     `testing.TB`. Its first draft hung the agent's prompt handler, which the old cleanup already caught, since a
     prompt handler holds the agent's reader and `Done` never closed; it proved nothing of `Wait`. The test now hangs
     the client's `session/update` handler, which runs off the reader. The old cleanup then reported `[]`: "the
     cleanup passed with the client's update handler still running". (A draft that awaited the prompt itself never
     returned, since a prompt's answer waits for its update to be handled; it was stopped, and its test binary was
     checked gone.)
2. **The code:**
   - `acpserver.Serve` waits for the connection's handlers (`Wait`, at most `endWait`, 5 s), then returns `Err()`
     unless the input ended or this side closed it; on `ctx`, the same after `Close`.
   - `acpclient.Conn.Close`, after the agent stops and the connection closes, waits for its handlers, at most
     `closeTimeout`, and says so when they do not stop. On the agent's own timeout it now closes the connection too.
   - `acptest`: `Connect`'s cleanup waits on each connection's `Wait`, bounded; `ScriptAgent.Serve` waits for its
     handlers before it returns.
   - The constants (0016-MADR D4 and D5): `authRequiredCode` and the `-32600` and `-32602` literals give way to
     `acp.ErrorCodeAuthenticationRequired`, `ErrorCodeInvalidRequest` and `ErrorCodeInvalidParams`; the five
     hand-written discriminators go (`acpserver/modes.go`, `commands.go` three times, `prompt.go`). No golden file
     changed. Three of the five are in `acpserver/testdata/session.golden`; `config_option_update` is read off the
     wire by `internal/cli/models_test.go`, and `session_info_update` by `acpserver/commands_test.go`.
   - `acpserver/binary_test.go` (MADR D8, moved here as the plan says) runs `gobble acp` through
     `agentproc.Command{Grace: 2 * time.Second, OutputTap: …}`; `Close` returning nil is the exit of status 0 within
     2 s that 0008-MADR D19 item 6 asks for.
3. **Negatives,** one at a time on a scratch copy:
   - **`Wait` dropped from `Close`:** both close tests fail ("Close returned while a session update was still being
     handled"; "Close: <nil>").
   - **`Err` ignored in `Serve`:** `Serve over a broken input: <nil>, want its error`.
   - **`acptest`'s cleanup waiting on `Done` alone:** "the cleanup reported []".
   - **The invalid-params code swapped:** `TestInvalidParamsCarriesReason`, `want ErrInvalidSession naming the
     refused cwd`.
   - **The auth-required code swapped:** `TestAuthRequired`, `want ErrAuthRequired`.

   Five mutations, five failures; the restored copy passed.
4. **Records:** dated notes on 0016-MADR D4 and D5; `docs/architecture.md`'s `acpclient/acptest` row.

**Found by the gates and fixed in the phase:** `modernize`'s `slices.Backward`, in the new cleanup test.

**Gates:**

- The pre-add check on the thirteen changed `.go` files: `13 file(s) clean (gofmt, golint, govulncheck)`.
- macOS: `make preflight`, `preflight passed`; the tests and the race detector, 36 packages ok each.
- The Linux machine and the Windows laptop, on a copy of the tree: the tests and the race detector, 36 packages ok on
  each; `make preflight` reached `apidiff` (golangci-lint `0 issues.`, govulncheck "No vulnerabilities found.") and
  stopped at `verify-build-metadata`, as the copies are not git checkouts.
- `make check-records markdownlint`: exit 0 on each host.
- The Windows laptop, `make probe-conhost`: `--- PASS: TestConhost`.
- `make perf`, each within three times its baseline: macOS ReplyRender 32.2 µs, Reprint 9.50 ms, LineSessionStart
  842 µs, KeyDraw 1.52 µs; the Linux machine 130 µs, 29.7 ms, 3.63 ms, 5.12 µs; the Windows laptop 29.7 µs, 7.76 ms,
  4.69 ms, 1.11 µs.

**P3 complete, 2026-10-22.**

### Deviation 3, 2026-10-22, decided by the owner ("B: hold P4 for 3 SDK gaps")

Before P4's first test, a read of the wizard at `v1.21.0` against gobble's sign-in found:

- **Where:** step 2's "a `wizard.Prompter` over the line session" would put a go-llmprovider-sdk import in
  `internal/cli`, which 0004-MADR rule 4 forbids (`internal/archtest/check.go:250`). The wizard's caller belongs
  in `llm/provider`, behind a prompter interface of gobble's.
- **`gobble auth login --json`:** its `device_code` event (URL, code, expiry; 0005-PLAN F4-3c decision 6) has
  no source but the text of a notice, `Open %s and enter code %s` (`wizard/auth.go:656`), with no expiry; and a
  browser sign-in always starts a paste prompt, which a sign-in with no terminal can neither answer nor leave.
- **On a terminal:** after a browser sign-in the wizard waits for Enter ("Browser sign-in finished; press Enter
  to continue", `wizard/auth.go:739-753`), and an empty paste ends the sign-in, where gobble's keeps waiting.
- **The ChatGPT plan sign-in** needs the plan session's four fields carried by `provider.Login`, `auth.Entry`
  and the store, and the consent to background use 0025-PLAN P6 step 2 names.

The owner chose to hold P4 until the SDK has a structured device-code hook carrying the verification URL, the code and its expiry; an option that starts no paste prompt, for a sign-in with no terminal; and no wait for Enter once a browser sign-in has finished. Every sign-in path then goes
through the wizard, the ChatGPT plan sign-in with it, and none is kept twice. Filed at the owner's word ("file the
SDK requests in the SDK repo as issues, then proceed") as go-llmprovider-sdk issues 6 (the device code and its expiry
as data), 7 (a browser sign-in with no paste prompt) and 8 (no wait for Enter). P5 goes ahead meanwhile. 0031-MADR D7
is amended. Nothing of P4 was written.

### P5 execution record (2026-10-22)

**Deviation 4, 2026-10-22, decided by the owner** ("Search only; the rest noted"). Read against the code, step 1's
four adoptions were uneven:

- `gobble models --search` can use the SDK's search: `provider.Search` already wraps `catalog.Search`
  (`llm/provider/list.go:52`) for the ACP picker, while `internal/cli/modelscmd.go` kept Pi's fuzzy match beside it.
- `llm/catalog.Price` is called from `acpserver/history.go:114`; neither package may import go-llmprovider-sdk
  (0004-MADR rule 4). `archtest` would allow `acpserver` to import `llm/provider`, but calling `RatesFor` that way
  needs a conversion from `llm.ModelCost`, more code than the four-line tier loop it would replace.
- The SDK counts `CacheWrite1hTokens`, but `ModelRates` has one cache-write rate, so counting them would change no
  figure gobble shows.
- The registry's `AuthMethods` lists methods gobble does not offer (OpenAI's browser and Codex sign-ins), so
  `HasLogin` and `HasKeyLogin` would still need gobble's list; D7's `SkipMethods` replaces them, and D7 waits.

The search is P5's; the rest is noted in 0031-MADR D8's amendment. The binary test moved to `agentproc` in P3.

1. **Tests first:** `TestModelsSearchIsTheSDKs` (`internal/cli/modelscmd_test.go`), in place of `TestFuzzyMatch`,
   Pi's matcher's: for eight searches over two providers' models, the rows `searchModels` keeps are those
   `provider.Search` finds per provider, and a blank search keeps every row. On Pi's matcher it failed:
   `search "6gpt": ["openai/gpt-6-astra" "openai/gpt-6-luna"], want the SDK's []` and `search "openai luna":
   ["openai/gpt-6-luna"], want the SDK's []`. Those two are the change a user sees: a search with letters and digits
   swapped, or with a provider's name among its words, no longer finds the model; `--provider` names the provider.
2. **The code:** `searchModels` groups the rows by provider and keeps those `provider.Search` finds; Pi's
   `fuzzyMatch`, `subsequence` and their patterns go. The table is sorted after the search, as before, so only which
   rows are kept changes. `TestModelsList`'s searches pass unchanged.
3. **Records,** the waits on the SDK that no longer hold, each with a dated note: 0005-PLAN's cache-write
   accounting (twice), 0005-MADR's estimated usage, 0012-PLAN's strict flag, 0004-MADR's `NativeStreaming`;
   `docs/architecture.md`'s `llm/provider` row, on the streaming retry.
4. **Negatives,** on a scratch copy: **the search ignored** fails `TestModelsList` and `TestModelsSearchIsTheSDKs`;
   **the SDK's matches kept by id alone** (not by provider and id) fails both. The restored copy passed.

**Gates:**

- The pre-add check on the two changed `.go` files: `2 file(s) clean (gofmt, golint, govulncheck)`.
- macOS: `make preflight`, `preflight passed`; the tests and the race detector, 36 packages ok each; `make perf`
  passed (ReplyRender 32.4 µs, Reprint 9.74 ms, LineSessionStart 876 µs, KeyDraw 1.54 µs).
- The Linux machine and the Windows laptop, on a copy of the tree: the tests and the race detector, 36 packages ok on
  each; `make preflight` reached `apidiff` (golangci-lint `0 issues.`, govulncheck "No vulnerabilities found.") and
  stopped at `verify-build-metadata`, as the copies are not git checkouts; `make check-records markdownlint`, exit 0.
- The Windows laptop: `make probe-conhost`, `--- PASS: TestConhost`; `make perf` passed (28.9 µs, 7.80 ms, 4.73 ms,
  1.10 µs).
- **The Linux machine's `make perf` failed in the gate run:** `LineSessionStart: 8.963211ms per op, more than 3 times
  its baseline 2.9ms`, with every benchmark there at two to three times its usual time (ReplyRender 261 µs, Reprint
  64.3 ms, KeyDraw 9.06 µs). None of them touches the model search. The machine was loaded (load average 3 on four
  cores) by another project's test run, started there at the same time and not this session's, which was left
  alone. Run again alone in the same copy, `make perf` passed (ReplyRender 235 µs, Reprint 56.0 ms,
  LineSessionStart 6.08 ms, KeyDraw 10.1 µs), still slowed. HEAD before P5 (`ea04387`), run on the same machine
  under the same load a minute later, was as slow (192 µs, 59.0 ms, 5.76 ms, 8.66 µs). The slowdown is the
  machine's, not P5's; the gate passed on the second run.

**P4 waits** for go-llmprovider-sdk issues 6, 7 and 8 (deviation 3). This plan stays in progress until then: P1, P2,
P3 and P5 are done, and the owner's live turn (P2) and look (0030-PLAN P5) are still to come.

### P1a record (2026-10-23)

The owner asked: "Ensure gobble pins current versions of the go-llmprovider-sdk, go-selfupdate-lib, go-tui-lib, and
acp-go-sdk2 dependencies". The newest tags, from `git ls-remote --tags`:

| Library | Pinned | Newest | CI on the tag |
| :--- | :--- | :--- | :--- |
| go-llmprovider-sdk | `v1.21.0` | `v1.22.0` | success |
| go-selfupdate-lib | `v1.17.0` | `v1.17.2` (`v1.17.2^{}` = `036289ecc701d84c7749f4950a57a154c1af2cf4`) | success |
| acp-go-sdk2 | `v1.20.0` | `v1.20.0` | — |
| go-tui-lib | not required | `v0.12.0` | — |

Step 1, run before approval on scratch clones, outside the tree (`scripts/check_libs.py --lib … --tag …`):

- **go-llmprovider-sdk,** pinned `v1.21.0`, checking `v1.22.0`, and **go-selfupdate-lib,** pinned `v1.17.0`,
  checking `v1.17.2`: each passed its twelve checks, "0 failing checks". The checks were get and tidy, version,
  modules, build, vet for linux, darwin and windows, test, api, govulncheck and advisories.
- **acp-go-sdk2** at `v1.20.0`: the same checks passed; for api, "pinned at v1.20.0; nothing to compare".

Approved by the owner's "Proceed", 2026-10-23.

2. **The pins:** `go get github.com/maccavelli/go-llmprovider-sdk@v1.22.0
   github.com/maccavelli/go-selfupdate-lib@v1.17.2`, then `go mod tidy`:
   - `go` printed "upgraded … v1.21.0 => v1.22.0" and "upgraded … v1.17.0 => v1.17.2".
   - `go.mod` changed in those two lines, and `go.sum` in those modules' four lines. No other module moved.
   - No code changed.
3. **The workflows:** `.github/workflows/ci.yml`'s `build` and `release` jobs use
   `036289ecc701d84c7749f4950a57a154c1af2cf4 # v1.17.2`, and `adc2c757` no longer appears in the file.
4. **Records:**
   - `docs/architecture.md`'s pin table and `README.md`'s stack;
   - dated notes in 0023-MADR (A1 and A2) and in 0023-PLAN;
   - P4's note that its hold is lifted;
   - 0031-MADR D1's amendment, accepted;
   - `docs/README.md`.
5. **Gates:**
   - **The pre-add check**, on every tracked Go file: `583 file(s) clean (gofmt, golint, govulncheck)`.
   - **macOS:**
     - `make preflight`: `preflight passed`;
     - the tests and the race detector: 36 packages ok each;
     - `make perf` passed: ReplyRender 32.7 µs, Reprint 9.64 ms, LineSessionStart 891 µs, KeyDraw 1.56 µs.
   - **The Linux machine and the Windows laptop,** each on a copy of the tree:
     - the tests and the race detector: 36 packages ok on each;
     - `make preflight` reached `apidiff` (golangci-lint `0 issues.`, govulncheck "No vulnerabilities found.") and
       stopped at `verify-build-metadata`, as the copies are not git checkouts;
     - `make check-records markdownlint`: exit 0 on each.
   - **The Windows laptop:** `make probe-conhost` gave `--- PASS: TestConhost`.
   - **`make perf` on the remote hosts,** each within three times its baseline:
     - the Linux machine: 142 µs, 34.4 ms, 4.07 ms, 5.39 µs;
     - the Windows laptop: 28.8 µs, 7.77 ms, 4.98 ms, 1.11 µs.
   - **The release workflows** at `v1.17.2` are first run by CI after the owner pushes.

**P1a complete, 2026-10-23.** go-tui-lib is still unrequired, as D1's amendment says. P4 waits only for the owner's
word.

### P1b record (2026-10-24)

The owner asked: "assess the acp-go-sdk2, go-llmprovider-sdk, go-selfupdate-lib, and go-tui-lib versions and ensure we
are pinning the current versions and using the fullest featuresets possible". The first draft, of 2026-10-23, took
go-selfupdate-lib `v1.19.0`; the owner corrected it on 2026-10-24: "go-selfupdate-lib is v1.22.0,
go-llmprovider-sdk is v1.22.2". The newest tags, from each repository's tags:

| Library | Pinned | Newest | CI on the tag |
| :--- | :--- | :--- | :--- |
| go-llmprovider-sdk | `v1.22.0` | `v1.22.2` | success |
| go-selfupdate-lib | `v1.17.2` | `v1.22.0` (`v1.22.0^{}` = `84805563ed252df384f59ced45a3daf529702ab4`) | success |
| acp-go-sdk2 | `v1.20.0` | `v1.20.0` | — |
| go-tui-lib | not required | `v0.12.0` | — |

Step 1, run before approval on scratch clones, outside the tree (`scripts/check_libs.py --lib … --tag …`):

- **go-llmprovider-sdk,** pinned `v1.22.0`, checking `v1.22.2`: each of the twelve checks "ok", "0 failing checks;
  scratch removed".
- **go-selfupdate-lib,** pinned `v1.17.2`, checking `v1.22.0`: the same.

The owner committed this amendment as `d30fd3c` and approved P1b: "committed, proceed", 2026-10-24.

2. **The pins:** `go get github.com/maccavelli/go-llmprovider-sdk@v1.22.2
   github.com/maccavelli/go-selfupdate-lib@v1.22.0`, then `go mod tidy`:
   - `go` printed "upgraded … v1.22.0 => v1.22.2" and "upgraded … v1.17.2 => v1.22.0".
   - `go.mod` changed in those two lines, and `go.sum` in those modules' four lines. No other module moved.
   - No code changed.
3. **The workflows:** `.github/workflows/ci.yml`'s `build` and `release` jobs use
   `84805563ed252df384f59ced45a3daf529702ab4 # v1.22.0`, and `036289ec` no longer appears in the file.
4. **Records:**
   - `docs/architecture.md`'s pin table and `README.md`'s stack;
   - dated notes in 0023-MADR (A1 and A2) and in 0023-PLAN;
   - 0031-MADR D1's second amendment, accepted;
   - `docs/README.md`.
5. **Gates:**
   - **The sign-in tests,** four runs of `go test -count=1 -run
     'TestSignIn|TestLogin|TestAuthLogin|TestACPLogin|TestQuestionsPrompter' ./llm/provider/ ./internal/cli/`: each
     passed. A `-v` run listed the 19 tests the pattern selects, each `--- PASS`.
   - **The pre-add check**, on every tracked Go file: `585 file(s) clean (gofmt, golint, govulncheck)`.
   - **macOS:**
     - `make preflight`: `preflight passed`;
     - the tests and the race detector: 36 packages ok each;
     - `make perf` passed: ReplyRender 33.8 µs, Reprint 10.0 ms, LineSessionStart 956 µs, KeyDraw 1.56 µs.
   - **The Linux machine and the Windows laptop,** each on a copy of the tree:
     - the tests and the race detector: 36 packages ok on each;
     - `make preflight` passed golangci-lint (`0 issues.`) and govulncheck ("No vulnerabilities found."), then stopped
       at `verify-build-metadata`, as the copies are not git checkouts;
     - `make check-records markdownlint`: exit 0 on each.
   - **The Windows laptop:** `make probe-conhost` gave `--- PASS: TestConhost`.
   - **`make perf` on the remote hosts,** each passing `TestPerfBudget`:
     - the Linux machine: 189 µs, 39.1 ms, 4.72 ms, 7.29 µs;
     - the Windows laptop: 29.4 µs, 7.70 ms, 4.35 ms, 1.10 µs.
   - **The identifier scan** of the ten changed files: 0 hits.
   - **The release workflows** at `v1.22.0` are first run by CI after the owner pushes.

**P1b complete, 2026-10-24.** No test reaches a real sign-in, so the wizard's fixes are seen by the owner's own
sign-in, with P4a's. What is still to come in this plan: P4b, the ChatGPT plan sign-in, at the owner's word.

### Deviation 5, 2026-10-23, decided by the owner ("Split: P4a, then P4b")

At the owner's "proceed with p4", before any test, the wizard at `v1.22.0` was read against P4's steps and gobble's
sign-in code (`internal/cli/login.go`, `auth.go`, `prompt.go`; `llm/provider/login.go`). Nothing was written before
the owner chose. The findings:

- **Step 2's prompter "over the line session" in `internal/cli`** would import go-llmprovider-sdk there, which
  0004-MADR rule 4 forbids. Deviation 3 already moved the wizard's caller to `llm/provider`, behind a prompter
  interface of gobble's. `questions` (`internal/cli/prompt.go`) implements that interface.
- **The three new hooks** are not named in P4:
  - `ShowDeviceCode` is the source for `auth login --json`'s `device_code` event, with its expiry;
  - `NoPastePrompt` serves `--json` and a run with no terminal;
  - `InputerContext` lets the line session give up the paste prompt, since `questions` reads through
    `editor.Reader.ReadContext`.
- **`SkipMethods` leaves a method out of every provider's menu** (`wizard/auth.go:73-86`). At `v1.22.0`:
  - OpenAI offers `api_key`, `browser_oauth`, `device_code`, `token_stdin`, `import_vendor_cli` and
    `chatgpt_plan`;
  - Grok offers the same without `chatgpt_plan`;
  - Kilo offers `api_key` and `device_code`.

  OpenAI's browser sign-in (the Codex client) must go while Grok's stays. So gobble keeps its own provider menu and
  passes `ResolveCredential` each provider's id with that provider's skips.
- **A forced method,** as `--method` and `--device` force one, is every other method skipped. The wizard still asks
  a menu of one non-key method (`wizard/auth.go:167-197`), and `questions.choose` already answers a menu of one
  itself.
- **The wizard's returned errors** begin "wizard:" and wrap the service's error, whose text it does not show in a
  notice (`refusalError`, `wizard/configure.go:461`). gobble keeps printing its own message and the failure's class.
- **The wizard asks to keep a saved session** only with `Options.Existing` of kind OAuth (`wizard/auth.go`,
  `keepExistingOAuth`). gobble passes none, so a sign-in always starts fresh, as it does today.
- **The ChatGPT plan sign-in,** which D7 brings in, is 0025-PLAN P6's whole scope. It takes about as much work as
  the rest of P4:
  - the plan session's four extra fields through `provider.Login`, `auth.Entry` and the store;
  - the OpenAI provider built from a plan session;
  - the consent to background use;
  - a live sign-in by the owner.

The owner chose to split P4, as recommended:

- **P4a** moves the existing sign-ins onto the wizard.
- **P4b** adds the ChatGPT plan.
- Each phase has its own commit, and each reverts on its own.

P4's steps are annotated, and P4a and P4b replace them. 0031-MADR D7 is amended.

### P4a execution record (2026-10-23)

1. **Tests first.**
   - **`llm/provider/signin_test.go`:** `TestSignInMethods`, `TestSignInMenu`, `TestSignInGrokBrowser`,
     `TestSignInDevice` and `TestSignInRefusedKeys`.
     - They run against `login_test.go`'s issuer, which now answers as xAI's own (`origin`) and lists models by key.
       It is reached through `toIssuer`, an HTTP client that sends every request to it.
     - On a stub `SignIn` all five failed: `Methods(grok) = [], want ["api-key" "browser" "device"]`, and
       `provider: SignIn is not written yet` for each of the other four.
   - **`internal/cli`:** the tests drive one seam, `signInWith`, in place of `browserLogin`, `deviceLogin` and
     `keyLogin`. TestMain's `noSignIn` replaces it, and `TestNoBrowserOrSignIn` checks that.
     - New: `TestQuestionsPrompter` and `TestLoginAsksThroughQuestions`.
     - Rewritten: `TestLoginSlash`, `TestLoginMenuAndRefusals`, `TestAuthLoginGrok`, `TestAuthLoginKilo`,
       `TestAuthLoginJSON`, `TestAuthLoginMethod` and `TestACPLogin`.
     - Removed: `TestLoginUncheckedKey` and `TestLoginGrokDevice`. The note they checked, and the menu, are now the
       wizard's, and `llm/provider` tests them.
   - **Removed with their code:** `TestGrokDeviceLogin`, `TestGrokBrowserLogin` and `TestKeyLogin`.
2. **The code.**
   - **`llm/provider/signin.go`:**
     - the types: `Prompter`, `Choice`, `SignInOptions`, `Credential` and `SignInError`;
     - `Methods` and `SignIn`, over `wizard.ResolveCredential`;
     - `wizardPrompter`, the wizard's `Prompter` and `InputerContext`, which answers a menu of one itself.
   - **`llm/provider/login.go`:** `BrowserLogin`, `DeviceLogin`, `KeyLogin` and `device` are gone. `LoginOptions`
     keeps the client `Logout` uses.
   - **`internal/cli`:**
     - `prompter` (over `questions`) and `unasked` are the two prompters;
     - `questions` reads with a context passed down (`inputContext`, `lineContext`, `fill(ctx)`);
     - `signIn` and `loginWith` go through `signInTo`;
     - `methodOf` reads `provider.Methods`;
     - `typedKey`, `signInMethods`, `pastedRedirect` and `showLoginURL` are gone, and `openLoginURL` opens the URL
       the wizard has shown.
   - **Kept:** `--api-key -`, `gobble auth logout`, gobble's provider menu, `HasLogin` and `HasKeyLogin`.
3. **Found while running:**
   - **The SDK caches an issuer's signing keys by its URL.** Test issuers that answer as `https://auth.x.ai` with
     fresh keys failed with "oauth: id_token rejected: bad signature" in 5 of 6 runs of `TestSignInDevice`. Every
     test issuer now signs with one key (`issuerKey`), and four runs of the package then passed.
   - **The first "InputContext removed" mutation** hung until its 120 s timeout instead of failing. The scripted
     paste now answers an Enter after 5 s, and the test requires the sign-in back within 4 s.
   - **The first gate run** found seven lint findings:
     - five `revive` confusing-naming (`Choose` beside `choose`): the prompter moved to its own type, `prompter`;
     - one `contextcheck` on `Input`: the read's context is now passed down;
     - one `modernize` embedlit in the test.

     The second run passed.
4. **Negatives,** one at a time on a scratch copy; each failed its tests, and the restored copy passed:
   - **The per-provider skips dropped:** grok's menu showed five methods, adding "Paste an xAI API key" and "Use
     the Grok CLI login (~/.grok/auth.json)", and OpenAI asked a menu.
   - **`ShowDeviceCode` unwired:** `shown []`, and `ShowDeviceCode's error: <nil>`.
   - **`NoPastePrompt` off in the wizard:** the paste prompt was asked.
   - **`NoPaste` off under `--json`:** `a paste was offered with no terminal: [true true]`, and `--json true on a
     terminal: <nil>, paste offered [true]`.
   - **`InputContext` removed:** `the paste prompt was read 1 times in 5.018135667s, want once, given up`.
   - **An empty secret not cancelled:** `an empty secret: <nil>, want cancelled`.
   - **`Input` ignores its context:** `an ended context: <nil>`.
   - **A device key stored unescaped:** kilo's entry resolved through a command.
   - **The public listing's note dropped:** stderr lacked "Kilo Gateway lists its models without a key, so the key
     was not checked."
5. **Records:**
   - 0025-MADR deviation 6, noted as superseded by 0031-MADR D7;
   - `docs/architecture.md`: the CLI mode and `llm/provider`'s row;
   - `docs/README.md`.
6. **Gates:**
   - The pre-add check on the eleven changed `.go` files: `11 file(s) clean (gofmt, golint, govulncheck)`.
   - **macOS:**
     - `make preflight`: `preflight passed`;
     - the tests and the race detector: 36 packages ok each;
     - `make perf` passed: ReplyRender 32.8 µs, Reprint 9.57 ms, LineSessionStart 827 µs, KeyDraw 1.50 µs.
   - **The Linux machine and the Windows laptop,** each on a copy of the tree:
     - the tests and the race detector: 36 packages ok on each;
     - `make preflight` passed golangci-lint (`0 issues.`) and govulncheck ("No vulnerabilities found."), then stopped
       at `verify-build-metadata`, as the copies are not git checkouts;
     - `make check-records markdownlint`: exit 0.
   - **The Windows laptop:** `make probe-conhost` gave `--- PASS: TestConhost`.
   - **`make perf` on the remote hosts:**
     - the Linux machine: 117 µs, 28.0 ms, 3.65 ms, 4.77 µs;
     - the Windows laptop: 29.1 µs, 7.73 ms, 3.73 ms, 1.09 µs.

**P4a complete, 2026-10-23.** What is still to come: P4b, the ChatGPT plan sign-in, at the owner's word; and a live
sign-in by the owner to Grok or Kilo through the wizard, since no test reaches a real sign-in.

### Status, 2026-10-29

Read against the repository that day, at `ccd8aa8`:

- **Done:** P1, P2, P3, P5, P1a, P4a and P1b.
- **To come:** P4b, the ChatGPT plan sign-in, at the owner's word. `internal/cli/auth.go:192` still refuses
  OpenAI's login. P4b needs no newer tag: `auth.LoginChatGPTPlan` is in the pinned `v1.22.2`
  (`llmprovider/auth/oauth_plan.go:94`).
- **Not recorded in this plan:**
  - the owner's live turn against a real provider (P2);
  - the owner's live sign-in to Grok or Kilo through the wizard (P4a, P1b);
  - the owner's look at [0030-PLAN-resize-and-performance.md](0030-PLAN-resize-and-performance.md) P5.
- **P4b and the newer tags:**
  - If P4b runs after go-llmprovider-sdk moves to `v1.24.1`, the offline row the move needs (0031-MADR D1's note
    of this date) belongs to the record that moves the pin,
    `0035-MADR-pin-current-sibling-releases-and-remove-gobble-copies.md` (its D3), not to P4b.
  - P4b and phase P1 of
    [0036-PLAN-adopt-go-llmprovider-sdk-new-capabilities.md](0036-PLAN-adopt-go-llmprovider-sdk-new-capabilities.md)
    both change `SignIn` (`llm/provider/signin.go`). Whichever lands second rebases on the first.
- This plan stays `in-progress`.

### Live checks (0091), 2026-12-22

By `0091-MADR-reconcile-record-status-with-the-code.md` S19, S36 and S37, from the owner's ruling "provide guidance for what i
need to run, or script it for me." (Q1, 2026-12-22). No check is waived. Every other phase is done or superseded (P4b-2 by the
0051 and 0052 PLANs; 0052-PLAN is `complete`). This PLAN stays `in-progress` and closes by S45 on the owner's reported results.

| Outstanding check | How it is run | Pass |
| :--- | :--- | :--- |
| P2's live turn against a real provider, streamed (`:445`, `:584-585`) | scripted: `scripts/check_live_turns.py`, check `streaming` (0091-PLAN P5; not yet built), the owner's run | S37: exit 0, at least three `agent_message_chunk` updates spread over at least 0.2 s, the joined text holding "40" |
| a live sign-in to Grok or Kilo through the wizard (P4a, P1b; `:957-958`, `:970`) | guided: the sign-in is the owner's hands in a browser or on a device page; the owner's guide, `docs/guides/owner-live-checks.md`, section "0031: a sign-in" (0091-PLAN P6; not yet written) | the sign-in exits 0, the provider's credential reads "auth.json: sign-in", and a one-word reply says ok |
