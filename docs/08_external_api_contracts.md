# External API Contracts

This document defines the small set of cross-project contracts supplied for API-backed CLIs. It does not turn an upstream API into the public CLI and does not provide a universal HTTP client. The product remains a set of user outcomes; transport is an implementation detail behind those outcomes.

## Boundary: template decisions versus derived decisions

| Area | Fixed by this template | Decided by the derived project |
|---|---|---|
| Public surface | Commands describe user outcomes; catalog metadata is complete and machine-validated behind bounded text help | Which outcomes, commands, aliases, and compatibility promises exist |
| Discovery and action | Discovery emits opaque references; action consumes an exact reference without rediscovery or transformation | Reference kinds, filters, ambiguity rules, and task-specific workflows |
| Authentication | PAT-only secret-free requirements and session metadata, a fail-closed application gate, an ephemeral binding issued only by infrastructure and passed unchanged through task ports, exact record revalidation before I/O, typed failures, and zero downstream calls on rejection | Any future method, persistence, expiry, refresh/cache, tenant/account selection, login UX, or revocation requires a new product and security decision |
| Future OAuth implementation | OAuth is not supplied by the current core; a future proposal must keep reviewed protocol machinery behind infrastructure | Whether OAuth is justified and which reviewed adapter/library is acceptable; see [ADR 0001](decisions/0001-oauth-library-boundary.md) |
| Effects | `read`, `create`, or `write`; a create binds one opaque parent/scope input, a write binds one matching opaque existing-target input plus optional parent, generic impact is explicit, and policy is injected at one application boundary | Confirmation, approval, dry-run, OS authentication, authorization reuse, and domain-specific impact |
| Pagination | Opaque cursor envelope, explicit budgets, loop detection, cancellation, complete-or-no-result traversal, and a JSON-only public-page contract with a top-level completion cursor | Exhaustive versus public paged behavior, page size, ordering/snapshot semantics, limits, and user overrides |
| Calls | Finite timeout, attempt count, and upstream idempotency are explicit; unsafe mutation retry is rejected | Vendor error classification, retry/backoff budget, idempotency-key support, and endpoint-specific timeouts |
| Failures | Stable kind/code/retryability/next-action model | Product-specific codes and commands that resolve a failure |
| Schemas | Wire DTOs stay in infrastructure; drift is tested with publishable fixtures | Schema source, update cadence, unknown-field policy, compatibility window, and fixture license |
| Capabilities | Public catalog entries are finite and validated; unsupported work is recorded rather than exposed accidentally | Upstream coverage, deferred/internal capabilities, owners, rollout order, and explicit non-goals |
| Output | Declared format, fields, types, completeness, terminal escaping, and contract tests | Which human and machine formats are stable and the bounded size/streaming policy |
| Release | One gate, public-boundary checks, byte-for-byte reproducible archives for identical pinned inputs, checksums, and immutable release intent | Supported platforms, signing/provenance, package managers, cadence, and long-term support |

The template side of this table fixes vocabulary, validation, and enforcement points; it does not silently choose the derived-side settings. The derived side is not a gap: it is where the product thesis and security model must become concrete before the corresponding live capability is enabled.

## Authentication and credential flow

Read [Authentication](07_authentication.md) before adding a network adapter. Application code receives only a validated, secret-free session description and passes its non-serialized ephemeral binding unchanged into the task port. Infrastructure resolves that binding and revalidates the exact private authentication record at I/O time. The PAT and authorization header remain inside infrastructure. Other credential methods are future work rather than dormant current-core behavior.

Authentication is a precondition, not a transport error to discover after a write. A failed or mismatched requirement must produce zero downstream API calls. Authentication and permission are different failure kinds: reauthentication is not presented as a remedy for a valid identity that lacks authorization.

A non-nil catalog authentication requirement means the command uses the template application gate. The catalog must declare the gate's complete standard fault set with exact code, kind, retryability, and command-valid recovery actions; validation rejects omissions before dispatch. Provider-specific authentication, rate-limit, unavailable, or unsupported faults are additional derived-project declarations rather than replacements for that base set.

### Chatwork PAT-only contract

Every fixed Chatwork API-task requirement admits exactly `pat` and identifies
`CWK_API_TOKEN` as its sole credential input. No selector is required because
there is no second method. Missing or malformed token input fails during
process-local adapter construction and makes zero provider task requests.

Infrastructure retains the token behind the exact ephemeral binding admitted
by the application gate, resolves that binding immediately before I/O, and
attaches the token only as `x-chatworktoken` to the fixed Chatwork API origin.
Every request also carries `User-Agent: cwk/<version>`. The lazy CLI adapter
factory passes its selected `Version` scalar to infrastructure; when release metadata was not injected, only validated build information for the exact cwk module can supply it. Infrastructure accepts
only `dev` or a release-compatible SemVer value without leading `v` or build
metadata, bounded to 128 ASCII bytes, with numeric components and numeric
prerelease identifiers following SemVer's no-leading-zero rule. Invalid values
silently use `cwk/dev`; the untrusted input is not echoed. The shared
authenticated task execution path sets the same header for `/me` identity
checks, reads, mutations, and uploads. This metadata does not alter the API
origin, request mapping, redirect behavior, token binding, or timeout and
attempt policy.

The CLI accepts no token argv, persistent configuration, credential-store,
login, status, logout, callback, browser, profile, or client-registration
surface. `CWK_AUTH_METHOD` is not a public input, and its ambient value cannot
change adapter selection or recovery.

The internal catalog contract declares the required PAT method and token
environment prerequisite. Runtime `chatwork_token_missing` and
`chatwork_token_invalid` faults publish stable classification, enumerate the
sole inspected environment source plus unsupported configuration/keychain
sources, and recover through exact command `doctor`; no error depends on a
public agent-contract dump or points to an authentication lifecycle command.
The offline doctor check reports only source/state metadata. Synthetic adapter
tests pin the exact header/destination, token redaction, binding isolation, and
zero-call failure behavior.

## Pagination and completeness

`domain/page` defines a one-page envelope with an opaque cursor. `app/pagination.Drain` owns exhaustive traversal and requires explicit page, item, and page-size budgets.

An exhaustive command follows this contract:

1. Forward each cursor byte-for-byte; never decode, trim, reconstruct, or expose a resource URL as a replacement.
2. Stop only when the adapter returns an empty next cursor.
3. Detect repeated cursors and finite-budget exhaustion.
4. Honor the same cancellation context on every page.
5. Reject a page containing more items than the requested page size; the page size is a per-response memory bound, not only an upstream hint.
6. Validate every page and domain item before presentation.
7. Return the complete result or an error with no partial result.

`complete` and `paged` are different public contracts:

- `complete` means the command owns exhaustive traversal. It uses the bounded drain behavior above, exposes no pagination binding, and returns the whole declared result or no result.
- `paged` means one successful invocation returns one complete public page, not an exhaustive collection. Its `AgentContract.Pagination` binds exactly one optional cursor argument or flag to exactly one top-level string cursor field. That field is always emitted beside `schema_version` and the collection envelope; `CommandOutput.Fields` continue to describe only items inside the envelope. Both cursor endpoints carry the same dedicated opaque reference kind, and no other command, input, or output may use that cursor kind. The typed `completion: "empty_cursor"` rule makes the empty string the only completion marker; omission, JSON `null`, and a non-string value are contract failures, not completion.

Paged commands support only JSON and use JSON as their default. This keeps every successful presentation self-describing and prevents a text or TSV page without a completion marker from looking exhaustive. Catalog validation rejects a missing paged binding, a binding on complete output, any other output format, a required or non-CLI cursor input, an invalid or colliding top-level cursor field, a missing or unknown completion rule, non-opaque cursors, kind mismatch, and extra cursor candidates. Renderer fixture checks require the top-level cursor to be present and string-typed. Internal `AgentContract` validation derives the same-command continuation workflow, while the successful JSON page carries the cursor an agent passes back without trimming, decoding, or guessing. A declared page is not an incomplete successful output; silently truncating that page, omitting its continuation cursor, or reaching a local limit without a cursor is a contract failure.

A finite application-owned projection over one already complete bounded task
result is not provider pagination. It may expose SCIM-derived one-based
`start-index` and maximum `count` selection only when output also retains the
upstream source bound and selection provenance. A locally derived next start
index is a rank continuation hint, not an opaque provider cursor or snapshot
guarantee, and does not change the catalog result from `complete` to `paged`.

## Timeout, retry, and idempotency

`domain/apicall.Policy` is declared per adapter operation:

- `Timeout` is finite.
- `MaxAttempts` includes the initial call and is at least one.
- `Idempotency` is `safe`, `keyed`, or `unsafe`; the zero value is invalid.
- A keyed operation has one opaque key per logical operation and reuses it across transport attempts.
- A mutation with more than one attempt is valid only when the upstream operation is safe or keyed.

The application mutation invoker calls its action once. Any proven-safe transport retry happens inside the adapter and does not repeat policy, confirmation, or logical intent construction. An adapter may retry only typed retryable failures, must respect only the provider's documented and validated timing signal, and must not sleep past context cancellation or its overall budget. `Retry-After` is not a universal fallback when the provider contract names another header.

Read-only application services recheck cancellation immediately after a port returns and suppress the result when a port ignored cancellation. Because exhaustive pagination returns no partial result, every `operation_canceled` path in its drain is retryable and matches the catalog's common read cancellation contract.

For Chatwork read transport failures, use timeout-specific Japanese wording
only when `errors.Is(ctx.Err(), context.DeadlineExceeded)` or
`errors.Is(err, context.DeadlineExceeded)` is true. Keep the existing
`operation_canceled` kind, code, retryability, and exit mapping. Actual caller
cancellation keeps cancellation wording, and any other transport/I/O failure
remains `chatwork_unavailable`. Mutations keep the existing phase-dependent
pre-dispatch and unknown-outcome taxonomy regardless of deadlines.

Mutation semantics are phase-sensitive. Before the action call, `execution.Invoker` guarantees zero mutation attempts, so its common `operation_canceled` fault is retryable. Once the action is called, cancellation does not prove that the provider rejected or rolled back the effect. A valid structured adapter fault is authoritative even when its private cause is `context.Canceled` or `context.DeadlineExceeded`; the invoker returns a detached `fault.PublicCopy` and preserves its kind, code, and retryability. Any other action error, including a raw cancellation, becomes non-retryable `contract/unclassified_mutation_outcome` because the invoker cannot infer whether the effect occurred. That common fault must point only to an exact read-only reconciliation command. A nil action error is a confirmed success and is not overwritten by cancellation observed after confirmation.

The adapter contract must distinguish a request that was not sent, a confirmed result, and an unknown outcome when the provider makes that distinction possible. An unknown mutation outcome is non-retryable by default and points to an exact read/discover command that reconciles the target before another write. Do not translate cancellation into permission to repeat an unsafe action.

Chatwork uses `chatwork_mutation_not_dispatched` only when infrastructure has
observed cancellation at a provable pre-dispatch boundary: adapter entry,
request/body-file construction, or the final context check immediately before
`http.Do`. The fault is retryable and points to the same exact command because
the adapter has not called `Do`; it is never inferred from a timeout, a
post-`Do` cancellation, an HTTP trace, or a generic application cancellation.
The owned production transport additionally reports retryable
`chatwork_mutation_connection_failed` only for its same-operation marked dial
failure with no acquired connection on any attempt and an uncanceled request
context. A marker or missing trace alone is insufficient, and alternate
transports cannot establish this proof. All other transport or response uncertainty remains non-retryable
`chatwork_mutation_outcome_unknown`. A validated nil-error mutation result is
confirmed success and survives cancellation observed afterward. Read tasks
continue to suppress results when cancellation is observed after their port
returns.

The template does not select a backoff formula or universal numeric ceiling because vendor limits and latency budgets differ. A derived security/product contract records the maximum accepted timeout and attempt count, formula, jitter source, caps, and tests; user configuration above those bounds must fail rather than create an effectively unbounded call.

For message update timestamps, retain absence or null distinctly from a numeric value; Chatwork documents `update_time` as the last update Unix seconds and zero at posting ([provider documentation](https://developer.chatwork.com/docs/webhook)). Wrong JSON types, including strings and fractions, retain the existing strict response decoding failure rather than becoming missing. Only positive values are projected as `update-time`; missing, null, zero and negative values do not establish an edit or its absence.

Chatwork's first implementation chooses no automatic transport retry: every read and mutation has `MaxAttempts: 1`. Metadata, reads, and non-upload mutations have a 20-second request timeout; upload has 60 seconds. A successful provider body is limited to 8 MiB and an error body to 64 KiB. The application/CLI boundary limits a complete output to 16 MiB and an aggregate list to 10,000 items; upload file input is limited to 5 MiB. A message create/update body is independently limited to nonempty valid UTF-8 of at most 65,535 bytes. `GET /my/tasks`, `GET /rooms/{room_id}/messages`, `GET /rooms/{room_id}/tasks`, `GET /rooms/{room_id}/files`, and `GET /incoming_requests` retain the provider's documented maximum of 100 items instead of using the larger aggregate ceiling. Crossing any bound yields no partial successful result; in particular, a message response above its declared coverage fails before local selection can hide it.

`messages resources` composes those existing `GET /rooms/{room_id}/files` and
`GET /rooms/{room_id}/tasks` reads. It issues only the selected source reads,
sequentially in files, `status=open`, then `status=done` order for `--kind all`,
with the same validated binding and caller context. Each response retains its
own 100-item provider window; application joins only exact
same-room typed `message_id` values. Any selected source fault or cancellation
fails the whole task without partial output, and its false completeness does
not prove absence. Status windows are not atomic: a task transitioning between
reads can appear in both or neither; matches stay in their respective windows.
With explicit `--task-candidates`, the task adds one exact
`GET /rooms/{room_id}/messages/{message_id}` read. It compares only the
observed complete task-done body shape and assignee text with typed done-task
records; any resulting reference is copied from the task record and remains
an unverified candidate. No match does not prove absence. Without this opt-in
the additional message read is not made.

`messages send` and `messages update` require exactly one of literal `--body`
or `--body-file`; the literal `-` selects injected stdin. The CLI consumes
stdin with a 65,536-byte limited reader. A file path remains typed task data
through the application boundary and is dereferenced only by infrastructure's
injected context-carrying regular-file reader while constructing the reviewed
form request. Production pipe stdin is cancellation-aware without an abandoned
reader, and the body-file read stops at 65,536 bytes rather than using the
larger upload budget. Newlines,
Chatwork notation, and shell metacharacters are opaque body bytes, not command
syntax. Empty, oversized, NUL-containing, invalid UTF-8, or unreadable input
returns a declared non-retryable `invalid_input` fault before provider HTTP,
without copying the body, path, or private read failure into the public error.

The reviewed official [Chatwork message-notation guide](https://developer.chatwork.com/docs/message-notation)
(checked 2026-11-07) defines `[To:{account_id}]` and allows multiple To tags. It defines reply as
`[rp aid={account_id} to={room_id}-{message_id}]`. `messages send --to` accepts
up to 100 unique canonical account refs in caller order and emits one To tag
for each. `--reply-to` accepts one exact message ref; the application reads
`GET /rooms/{room_id}/messages/{message_id}` in the selected room to obtain the
sender account, then infrastructure appends that exact reply tag after all To
tags. Both calls use one validated auth binding and caller context. Without
`--reply-to`, send makes no message GET. The original body is appended without
notation parsing or rewriting, so caller-written tags remain and may repeat a
typed tag. The final form `body`—including generated tags—must be 1..65,535
UTF-8 bytes before POST dispatch. This remains within the official
[message-post body contract](https://developer.chatwork.com/reference/post-rooms-room_id-messages)
(checked 2026-11-07); it requires a 1..65,535 body string. The endpoint and
one-attempt policy are unchanged.

When both `--reply-to` and `--body-file` are present, the application asks the
same authenticated infrastructure adapter to read and validate the file once
before the reply GET. The returned value is an opaque one-use handle bound to
that client, authentication binding, and exact send source. The application
cannot inspect its bytes or read the path; after the exact GET it passes the
handle back to the same adapter, which consumes it without a second file read.
Missing, unreadable, empty, invalid-UTF-8, or raw oversized file input fails
before any provider call. An oversized final prefix may be found after the
reply GET but is still rejected before POST.

For Chatwork `429`, the authoritative general timing signal is
`x-ratelimit-reset`, whose official value is Unix seconds. The adapter accepts
exactly one strict decimal value only when it is in the future and at most five
minutes from both the local response time and a valid HTTP `Date`; an absent or
invalid `Date` cannot make an otherwise current value invalid. When `Date` is
valid, the displayed delay is `reset-Date`; otherwise it is derived from the
local response time. It ignores `Retry-After`. Missing, duplicate, malformed,
expired, or farther reset values yield unknown timing. The official combined room limit for message and task
creation is 10 requests per 10 seconds. Only those two tasks with an exact
bounded JSON envelope containing the single documented error `Rate limit for
message posting per room exceeded.` select a 10-second wait; all other bodies
fall back to validated general timing or unknown. Provider bodies never enter
the public fault.

Primary sources: Chatwork's
[endpoint/rate-limit reference](https://developer.chatwork.com/ja/docs/endpoints),
[message-create reference](https://developer.chatwork.com/reference/post-rooms-room_id-messages),
and [task-create reference](https://developer.chatwork.com/reference/post-rooms-room_id-tasks).

Catalog and runtime faults distinguish operation semantics. Read `429` uses
`chatwork_rate_limited`, `retryable: true`, and the same exact read task as its
next action. Mutation `429` uses `chatwork_mutation_rate_limited`,
`retryable: false`, and scoped help as its next action. A mutation may still
carry validated `retry_after` as advisory evidence without authorizing replay;
there is no automatic retry and `MaxAttempts` remains one.

CLI task interpretation maps an omitted window or explicit
`messages list --window recent` to `ForceRecent=true`; explicit
`--window changes` maps to false.
Infrastructure therefore sends `force=1` for the normal latest bounded window
and omits `force` only for the explicitly requested provider differential
window. Neither mode claims complete room history.

The message-list status is interpreted together with Chatwork's official
limitation headers. `204` without `chatwork-message-limitation` means zero
items for that invocation; `200` plus exact `true` is a partially restricted
window, and `204` plus exact `true` is a fully restricted window. Exact-message
`404` plus exact `true` is a permission restriction; without it, the same
status is not-found. The summary header is never public or semantic. Its
presence without the limitation header, duplicate/non-`true` limitation
values, and limitation on any undocumented status are contract faults. A
`true` limitation remains authoritative when summary prose is absent, so a
secondary provider omission cannot silently make an incomplete result look
complete.

Body notation is decoded independently from wire/result validity. Complete
official To, reply, and quote forms become typed facts; quote author/time do
not become a message edge. A complete code region is skipped as literal body
data. If a recognized form is malformed, unclosed, or contradictory, the
adapter retains the original valid UTF-8 body, returns no parsed relation
subset for that message, and marks its relation set unknown. It continues the
rest of the list. Invalid JSON, identity, UTF-8, and fixed response bounds
remain strict whole-response failures.

The same notation scan may supply an internal ordered `MessageBodySegments`
representation: text and quoted content retain their exact source spans, code
retains its complete literal region, and reviewed addressing and quote wrappers
are recorded as removed spans. Domain validation checks that supplied spans
cover the separately retained source body without overlap or gaps and that
quote metadata agrees with typed quote relations. Unknown notation supplies no
partial segments. This internal representation does not itself change the
public body projection or establish a system-notification event.

The official notation guide describes `[info]` as a general formatting form;
it is not proof that a message is provider-generated. The documented message,
file and task contracts consulted here do not establish a grammar connecting
notification text to creation, completion or editing events. `messages
resources` can report bounded file/task associations by their typed message
references, but those associations do not classify an event or prove its
action. A dedicated test account observed task-added, task-done, task-reverted,
task-edited and file-uploaded body shapes, and an ordinary post reproduced a task-added
shape exactly. A narrowly scoped optional body-pattern candidate may label
observed forms as unverified text shapes only. It never establishes a provider
event, origin, resource reference, or action; unknown shapes remain unlabeled.

After the infrastructure parser returns typed quote metadata, application may
compare its exact author reference and complete Unix timestamp with messages
from the same original bounded source window. It records every same-room match
in provider order as a `source-window` candidate with `identity=unproven`, a
canonical message reference, and an optional source sequence only while the
candidate remains visible. A unique match remains unresolved; it is not an
exact message identity, reply edge, or reason for another API request. No
match in an available returned source window without an access limitation is
`no-window-candidate`; missing timestamp is
`missing-timestamp`; unavailable source and zero matches under partial access
are `unknown`. Matching is computed once before local selection/delivery, and
the existing source coverage/access evidence remains authoritative. Exact-only
message show does not add a list request; show replies/around reuse their
already-declared recent read.

Primary sources: Chatwork's
[message-list reference](https://developer.chatwork.com/reference/get-rooms-room_id-messages),
[exact-message reference](https://developer.chatwork.com/reference/get-rooms-room_id-messages-message_id),
[limitation notice](https://developer.chatwork.com/changelog/2022-09-06-notice),
and [notation guide](https://developer.chatwork.com/docs/message-notation).

`members find --query` is an application-owned projection of the existing
complete `GET /rooms/{room_id}/members` response. The provider request remains
identical to `members list`: one room path and no query parameter. Application
preserves source order, filters typed display names by exact case-sensitive
substring, and returns every canonical candidate with query/source-count
provenance. Infrastructure must reject or remain unreachable for a leaked
`members.find` provider task or nonempty member query.

`rooms list --query` is an application-owned projection of one complete
`GET /rooms` response. The provider request remains the ordinary rooms list
with no query parameter. Application scans Unicode rune windows with simple
case folding, preserves provider order, and returns every canonical candidate
with query/source-count/candidate-count/completeness provenance. It performs no
Unicode or whitespace normalization, trim, ranking, multi-rune case expansion,
or automatic selection. Infrastructure rejects or remains unreachable for a
leaked room query. This case-insensitive contract does not change the exact
case-sensitive `members find` contract.

Every consuming `--room <room-id>` remains an exact action input: a
leading-zero-free positive decimal of 1 through 32 digits emitted as
`room_ref`. Names, `rid...`, `chatwork-room:...`, and browser URLs fail before
adapter access; neither CLI nor infrastructure resolves or normalizes them.

`messages list --sender`, `--contains`, `--since`, `--until`, `--on`,
`--start-index`, `--count`, and `--context` are application-owned selection
inputs over the single bounded message-list response. `--contains` accepts at
most 100 nonempty, valid UTF-8 terms of at most 1,024 bytes; terms are exact,
case-sensitive literal substrings of typed message bodies and use OR. Sender
and period predicates are additional AND conditions. No term is trimmed,
normalized, parsed as Chatwork notation, or forwarded as provider search.
`--resolve-relations` is a separate
application-owned exact-read budget over every unique canonical reply target.
Start index and count accept 1 through 100; count alone defaults start index to
1. Since is inclusive and until exclusive; both are whole-second RFC3339 with
explicit offsets. `--on` is their mutually exclusive fixed-`Asia/Tokyo`
calendar shorthand for an exact day, `today`, or `yesterday`; relative words
resolve once to concrete bounds through an injected command clock. Exact-sender
OR, body-term OR, and period membership form the candidate predicate using AND
between predicate groups; typed `send_time` then establishes
newest-first candidate rank, with later provider position breaking equal-time
ties; the one-based start index and requested maximum count select primary
anchors; direct typed reply context runs last and may increase displayed count
beyond the requested count. For an active sender, contains, period, or index selection,
omitted context means `replies`; exact `none` opts out, and context without a
primary selection is rejected before authentication with named alternatives.
Membership selection does not reorder the
provider records or their original sequences. Selection inputs never become
Chatwork query parameters, reduce provider response bytes, or retrieve older
history. Adapter request construction rejects them if they cross the
application port boundary; application clears them before the provider call,
and the one list request continues to use only the
documented `force` query. There is no provider cursor,
offset, count, or pagination. The provider's 100-message ceiling is exposed
separately as `source-limit`; candidate count, applied start index, requested
count, actual items per page, optional next start index, and anchors belong to
selection provenance. The one-based/count vocabulary derives from SCIM index
pagination, but separate calls remain stateless over separate Chatwork results
and source mutations can shift ranks. Invalid ranks, ambiguous dates,
offset-free/fractional timestamps, conflicting selectors, and empty or reversed
periods, empty/invalid/overlong terms, or excess terms fail before authentication
or provider I/O. The output selection record preserves exact `contains` terms
and states `context=none|replies`; a non-anchor shown under `replies` is added
context rather than a term match. This metadata change intentionally updates
previous filtered `context=none` outputs to preserve the caller's explicit opt-out.

`messages show --context replies` composes two documented reads rather than
adding an upstream query: one exact `GET /rooms/{room_id}/messages/{message_id}`
followed by one `GET /rooms/{room_id}/messages?force=1` using the same context
and authentication binding. The second response remains bounded by the
documented 100-message ceiling and its access-limitation header. Application
selects direct children only from typed same-room reply edges whose exact
target is the anchor and preserves their provider positions. It clears
`MessageFilter` and `MessageRelationFetchLimit` before both adapter calls.
It then rebinds reply-resolution state to only the visible anchor and children,
so another recent-window message is not labeled resolved unless parent
resolution emits the corresponding context.
`--resolve-relations` counts only subsequent unique exact parent-target reads;
zero still permits the fixed child-source read. Omitted context and `none` make
only the exact request. Neither call performs body search, child pagination, or
arbitrary history traversal.

`messages show --around N` uses the same two documented endpoints and the same
force-recent response when present. The exact anchor is matched by its exact
canonical reference in the returned at-most-100 sequence. Only then are up to
N original provider positions on each side included. The result preserves the
source limit, completeness, and access limitation; absence from an unrestricted
source is `outside-window`, while restricted access makes position `unknown`.
No API query is synthesized from time or message ID, and adjacency is not a
reply relation. If `--context replies` is also requested, the direct children
are selected from this same response. Around state is application-local and is
cleared before each adapter call.

The catalog-declared deprecated `messages list --limit` spelling binds to the
same typed input as `--count` for at least two minor releases. It never crosses
the application boundary as a second field or reaches the provider; successful
use emits the migration warning on stderr. Conflicting alias/canonical inputs
and other invalid flags fail before authentication/I/O. Did-you-mean output is
diagnostic only and never rewrites the request.

The relation budget accepts 0..100, defaults to five at the public CLI, and is
also removed before infrastructure. Application walks explicit same-room reply
parents breadth-first in first-reference order. A parent already present in the
original list response is supplemental source context and costs no request; an
absent unique parent permits one exact `GET /rooms/{room_id}/messages/{message_id}`.
A fetched/source context parent may enqueue its own explicit same-room parent,
while duplicate and cyclic IDs are visited once. Thus one public list task makes
exactly one list request plus at most N exact-message requests, each with the
pinned one-attempt and 20-second read policy. It never searches, follows To or
quote metadata, crosses rooms, or pages arbitrary history. Exact results are
bound to the requested room/message. Not-found and restricted become typed
target outcomes; other failures abort the entire task without partial success.

For keyed mutation retry, create one key only after the complete logical intent and payload have been validated. Reuse that key for transport attempts of the same logical operation, never reuse it for a different target or payload, and never regenerate it merely because the transport result is uncertain. Adapter tests must prove same-operation reuse and cross-operation separation; `apicall.Policy` validates the generic declaration but cannot infer provider-specific key binding.

## Side-effect and impact boundary

Every command has an `operation.Effect`. A mutation also declares:

- a canonical `TargetRef`;
- a catalog `MutationContract` that binds its structured opaque inputs to the target roles;
- impact cardinality: one, many, or unbounded;
- whether it sends notifications;
- whether it changes access;
- whether it is destructive.

Each impact dimension uses an explicit declaration; omitted values fail closed. Product-specific effects such as message recipients, visibility transitions, file sharing, or workflow triggers belong to a derived domain type and may make the policy stricter.

The binding rules distinguish an object that does not exist yet from an existing object being changed. A reference-bound `create` declares exactly one `parent_input`, consumes that input as an opaque parent or scope reference, and declares no `target_id_input`. A reference-bound `write` declares `target_id_input` as an opaque reference whose kind equals `TargetKind`; it may also declare a distinct opaque `parent_input`. `target_inputs` contains exactly those named roles. A command-bound local singleton instead declares a fixed target with matching kind, explicit empty `target_inputs`, and no input roles; the effect determines create scope versus write target. Missing roles, extra or duplicate inputs, non-reference inputs, invalid fixed scope, and target-kind mismatches fail catalog validation before any mutation policy or adapter call.

`app/execution.Invoker` snapshots and validates command, effect, target, and impact; applies an injected policy; checks cancellation; then calls one logical mutation action. It deliberately does not decide whether policy means human approval, dry-run, OS authentication, role authorization, or another mechanism.

For Chatwork, the injected policy has three finite decisions. Ordinary creates and updates need no extra flag after exact references, payload, effect, target, and impact validate. Room creation, room-member replacement, invite-link creation/update, and incoming-request acceptance require exact `--confirm=access-change`. Room leave/delete, message deletion, invite-link deletion, and incoming-request rejection require exact `--confirm=destructive`. The flag is invocation-local typed policy input, not reusable approval. Failure to supply the required exact value makes zero provider calls.

The official `POST /rooms` form has no owner/account field. Public
`rooms create --account` therefore binds the create scope only as an exact
same-credential precondition: after confirmation, the private PAT binding must
return the same `account_id` from `GET /me` before the room POST is constructed.
The transport repeats that stored-account/request-account equality check before
I/O, so generic or mismatched bindings fail closed even outside the CLI path.
The requested administrators remain membership inputs and do not prove PAT
identity. An identity mismatch or preflight failure makes zero room-create
calls and cannot be classified as an unknown room mutation outcome. The
official 1--255 character name bound and icon enum are also validated before
authentication.

The official invite-link PUT exposes `code`, `need_acceptance`, and
`description`. Since omitted code generates a random value, approval has a
documented default, and description omission is not documented as preserve,
cwk models the operation as complete replacement. Domain and adapter require
exactly one explicit code or regeneration, plus explicit approval and nonempty
description. The form always includes approval/description and omits code only
for regeneration. Code accepts only the official 1--50 character
`[A-Za-z0-9_-]` language. No read/merge, URL decoding, empty-description clear,
or partial update is supported.

Primary sources: Chatwork's
[room-create reference](https://developer.chatwork.com/reference/post-rooms),
[`GET /me` reference](https://developer.chatwork.com/reference/get-me), and
[invite-link update reference](https://developer.chatwork.com/reference/put-rooms-room_id-link).

All Chatwork mutations are unsafe for automatic retry under this first contract because the provider snapshot supplies no CLI-owned idempotency guarantee. An unknown outcome after `http.Do` begins is non-retryable and its catalog fault names a read-only reconciliation command. That command may inspect the target or parent scope but cannot call a create/write task.

The catalog recovery for an unknown message send is `messages reconcile-send`.
It validates the body before provider I/O, performs an optional exact reply GET,
then one `GET /me` and one `GET /rooms/{room_id}/messages?force=1`, in that
order under the same context and binding. Missing, invalid or failed account
identity stops the task before the window GET. No POST is possible. The matcher
compares the complete expanded send bytes and returns booleans; the application
returns only candidates whose exact typed sender equals the current account,
while source count still covers the complete fetched window. A body file is
read once before provider I/O and held in a one-use zeroed matcher. The current
account lookup is not evidence of the original send account; past identical
posts, changed account, propagation delay, history bounds, access restriction,
edits/deletions, changed file or reply author prevent a known outcome.

The feedback-driven reassessment retains the 20-second ordinary mutation limit and the one-attempt policy. The observed slow historical calls do not establish whether increasing the timeout would improve the outcome; the retained synthetic timing observation in [mutation-timeout evidence](work/mutation-timeout-evidence/context.md) tests local timeout wiring, not Chatwork delivery. `chatwork_mutation_not_dispatched` proves only the documented pre-`Do` cancellation cases. The separately marked and traced production dial-failure proof above identifies a limited post-`Do` connection failure; other connection-related failures remain unknown. The reconciliation task exposes matching candidates and window coverage, not a definitive sent/not-sent verdict. Revisiting timeouts requires evidence rather than a guess from elapsed time.

## Failure and recovery contract

`domain/fault.Error` provides stable recovery metadata:

- `kind`: broad recovery class;
- `code`: stable project-specific identifier;
- `retryable`: whether repeating the same logical command can be correct;
- `retry_after`, which is a validated delay when known; an unproved rate limit
  renders text `unknown`/JSON `null`, while a non-rate fault renders text
  `none`/JSON `null`;
- `next_actions`: exact commands that can resolve or investigate the failure;
- a human message that is useful but not required for machine classification.

The common kinds cover invalid input, authentication, permission, not found, ambiguity, policy rejection, rate limiting, temporary unavailability, cancellation, unsupported capability, contract failure, and internal failure. An upstream error is mapped once at the infrastructure/application boundary. `fault.PublicCopy` extracts and validates a structured fault while discarding outer wrappers and its private cause; public boundaries use that helper before testing generic cancellation, so a deadline cause cannot erase a more precise valid classification. A malformed typed fault remains a contract failure. Raw upstream bodies and credential-bearing errors are never public output.

Chatwork 403 errors may add the fixed Japanese possibility that the caller is
not a member only for a task with an explicit room target or scope. Other
targets keep the general permission message; provider response text is never
used. A catalog-known mutation confirmation refusal may state only the exact
expected `--confirm=access-change` or `--confirm=destructive` value, without
echoing supplied argv or a private cause.

## Wire schemas and drift

An API adapter owns wire DTOs and maps them into domain values. Do not reuse SDK or generated wire types as public output or application input.

For every remotely decoded shape, commit the smallest legally publishable fixtures that exercise:

- a minimal valid response;
- additional unknown fields;
- required-field absence or null;
- unknown enum values;
- malformed or oversized content;
- a representative error envelope.

Record fixture provenance, schema/version, checksum, license, and whether it was synthesized. A generator is pinned, deterministic, and unable to register a public command or relax an effect automatically. Schema drift fails a contract test and becomes a reviewed product/security decision when it changes capability, output, or impact.

Chatwork task results retain independent presence of `limit_time` and `limit_type`; missing or JSON null means unknown, not zero or `none`, while a JSON type violation fails decoding. The archived official [Chatwork RAML](https://github.com/chatwork/api/blob/master/RAML/api-ja.raml) lists both fields and `none`/`date`/`time`; JST conversion is cwk presentation policy and does not claim provider date-only timezone semantics.

## Chatwork semantic-output boundary

Chatwork message responses cross two distinct compatibility boundaries:

1. infrastructure validates the reviewed provider wire shape and parses supported Chatwork notation into typed semantic facts;
2. a presentation candidate projects those facts without changing the semantic answer, canonical identity, bounds, or trust classification.

Neither boundary exposes raw upstream JSON as the product model. A wire-field addition does not automatically become public output, and a notation parser update cannot silently create a new public relationship type. A declared message body may contain raw Chatwork notation as untrusted external text, but presentation does not publish that notation as a separate semantic record or reinterpret it.

The first message-context semantic fixture must declare:

- the exact room reference producer and consumer;
- whether the upstream request returns a latest window, a differential window, or another bounded snapshot;
- the maximum messages, bytes, and provider calls;
- stable ordering and duplicate handling;
- explicit To, ordered one-or-many reply, and quote mapping rules, including scalar/list projection and malformed-set handling;
- behavior when a reply parent is outside the returned window;
- task-relevant completeness, coverage, uncertainty, and canonical references;
- rate-limit, authentication, permission, notation uncertainty,
  malformed-response/response-bound, and incomplete-context outcomes.

An internally complete semantic result over a partial upstream window is still partial room context. Every eligible presentation must make that answer recoverable. A zero exit status means the declared bounded result was produced completely; it does not claim that all room history was retrieved.

A supported evaluation outcome must consume each candidate directly. If its acceptance transcript uses `jq`, a custom join, Chatwork-tag parsing, or an undocumented follow-up request, that candidate is ineligible or the capability's stated outcome is too broad. Candidate C (`cwk-context-capsule/1`) remains the tested first-stable baseline. A P-derived task projection (`cwk-task-projection/1`) was selected through an explicit owner compatibility decision after Competition 1 was inconclusive and hardened beyond the frozen candidate, not as its benchmark winner. The current default is its further reviewed headerless subtraction.

The current projection is subtractive: it publishes only catalog-declared task fields, exact canonical references, task-relevant bounds/completeness/uncertainty, and external-text trust framing. It defines no in-band schema/task preamble or display aliases and does not add a standalone provider coverage record, provider/wire fields, raw notation as derived semantics, empty optional shells, or helpful non-contract defaults. Moving from C to the P-derived projection and then to the headerless default are breaking pre-1.0 text migrations; semantic task contracts and canonical-reference identity remain governed independently. Competition raw runs, scoring defects, and audit findings remain evidence and cannot be rewritten to manufacture a winner claim.

## Capability and coverage discipline

The command catalog is the only registry of public commands. Do not create a second dispatcher from an OpenAPI document, SDK, or capability ledger.

The first complete Chatwork implementation maintains a fixed upstream operation snapshot for coverage evidence. It is not a dispatcher or public command list: entries contain reviewed method/path identity and capability ownership only. Each capability still has one ledger status:

- `public`: linked to exactly one catalog task or one documented composed workflow;
- `internal`: required by an implementation but not a user task;
- `deferred`: deliberately unsupported, with a reason or prerequisite;
- `excluded`: outside the thesis or security boundary.

Generation may update evidence about upstream operations, but it cannot promote a capability to `public`, select an effect, or invent an impact declaration. Those are reviewed product decisions.

For the 2026-07-18 Chatwork snapshot, completion means exactly 32 documented REST operations map to public task capabilities and every Chatwork-backed public capability maps back to at least one of those operations. A later provider operation is outside this work until a reviewed snapshot update changes the finite coverage universe.

## Adapter completion checklist

Before an external adapter is complete, prove:

1. Required authentication is declared and no secret crosses into application/domain/output.
2. The same context reaches every call; canceled reads emit no result, and mutation outcome uncertainty never enables an unsafe retry.
3. Timeout, response-size, pagination, and traversal budgets are finite.
4. Retryability and idempotency are explicit; unsafe mutation retry fails validation.
5. Wire fixtures cover drift and hostile data; terminal projection escapes control characters.
6. Every failure maps to a stable kind/code and useful next action.
7. Discovery returns canonical opaque references and action forwards them unchanged.
8. Missing or mismatched mutation bindings, malformed runtime targets, policy denial, auth failure, and cancellation each make zero mutation attempts.
9. Success output matches its declared schema and is emitted only when complete.
10. `task check`, `task security`, and any adapter-specific contract test pass.
