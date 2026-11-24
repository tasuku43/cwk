---
name: add-capability
description: >
  Use when adding or changing a user-visible CLI command, workflow, integration,
  side effect, output contract, or external adapter. Guides thesis alignment,
  layer ownership, tests, documentation, and repository gates.
---

# Add a CLI Capability

Read `docs/00_theses.md` before designing the change. A capability is complete
only when its user outcome, safety boundary, discoverability, and verification
are explicit.

## 1. Define the user outcome

Write one sentence describing what the user can accomplish. Prefer task language
over an upstream API resource or implementation name.

Confirm:

- the capability belongs in this CLI;
- an existing command cannot express it naturally;
- input ambiguity has a deterministic resolution or is surfaced to the user;
- stdout, stderr, exit status, and machine-readable output are predictable;
- all side effects and external destinations are named.
- a supported agent outcome can be completed without `jq`, `grep`, a custom
  join/parser, raw provider-notation interpretation, source inspection, or an
  exploratory external call;
- the command's stable capability ID is `public` in `.harness/capabilities.json`, or the upstream capability remains explicitly `internal`, `deferred`, or `excluded` with a reason.

If the thesis does not decide a design trade-off, update the thesis or an
architecture decision before implementation.

For relationship-rich Chatwork reads, define the outcome's typed semantic
result and answer key before presentation. Raw provider JSON plus documented
post-processing does not complete the outcome. Candidate C
(`cwk-context-capsule/1`) remains the first-stable baseline. The P-derived
`cwk-task-projection/1` was selected by an explicit owner compatibility decision
after an inconclusive competition, not as its benchmark winner. The current
default is its further reviewed headerless subtraction. Its renderer starts
directly with the task result and emits only catalog-declared task fields, exact
canonical references, task-relevant bounds/completeness/uncertainty, and
external-text trust framing. The accepted `messages list` specialization emits
one fixed positional schema, one document-local actor dictionary, and flat
provider-order records; the second record field remains the exact canonical
message reference. The reviewed contacts, rooms, members, personal-task,
room-task, file, and contact-request lists likewise emit one trust/schema
prelude and positional provider-order records, but no aliases. Required
canonical positions do not shift; optional suffixes are final, and an absent
file-message reference remains the literal `absent`. Do not add a global
schema/task preamble, standalone provider coverage record, aliases outside the
reviewed message dictionary, raw provider notation as semantic structure, wire
extras, empty optional shells, or non-contract defaults. Record a repeated
external pipeline as thesis evidence.
Compare materially different future presentation candidates in
isolated worktrees under the protocol in
`docs/09_agent_readiness_validation.md` before replacing the current default,
and retain inconclusive raw results and benchmark defects.

For local message-link discovery, accept only the reviewed exact ASCII
`https://www.chatwork.com/#!rid<R>-<M>` form with canonical 1..32 digit
positive decimal references and a 95-byte total maximum. Emit the two exact
references and state that target existence and access were not verified; never
fetch, normalize, decode, or echo the supplied link. This configurable read
requires no PAT or provider call and must not expand command selection. Keep
root help and reference-flow tests aligned with the active resolver and show
leaves, and keep action inputs restricted to the emitted references.

For a requested shareable message link, `messages link` consumes previously discovered exact room and message references and locally emits only the reviewed fixed link form with existence and access unverified. It makes no provider or authentication call and never changes command selection.

Separate discovery from action. Discovery commands may accept ambiguity and
must return stable, opaque IDs. Acting commands accept one opaque ID or another
explicitly unique selector; they must not guess among candidates. Record each
ID producer, its output field, and every consumer so contract tests can prove
that users and agents can pass the value through unchanged.

## 2. Place responsibilities in the four layers

- `internal/domain`: domain types, invariants, and pure policy.
- `internal/app`: a use case and consumer-owned ports.
- `internal/infra`: external systems and concrete port adapters.
- `internal/cli`: argument parsing, composition, help, and rendering.

Domain code imports no outer layer. Application code does not import
infrastructure or CLI code. Infrastructure code does not import application or
CLI code. The CLI is the composition root. `tools/archlint` enforces this
contract from the module path reported by `go list`.

Keep policy out of transport adapters and presentation code. Inject clocks,
filesystems, environment reads, network clients, and side-effect executors at
the narrowest useful boundary.

For relationship-aware output, infrastructure parses reviewed provider
notation into typed facts, domain owns relation and coverage invariants,
application selects and assembles the bounded outcome result, and CLI owns only
presentation. Do not let a renderer infer relations or let an adapter choose
public output. Candidate-specific grammars and helpers must not leak into the
shared semantic layers.

An observed notification-shaped body may yield an optional typed body-pattern
candidate, explicitly unverified because an ordinary sender can imitate it.
Do not treat it as provider origin, an event, a resource reference, or an I/O
trigger. Skip quoted/code content and unknown segmentation; retain the body.

When a recurring read needs filtering, prefer the smallest finite typed task
input that can state the supported outcome. Apply it once to the typed bounded
result in application, clear local-only fields before the provider port, and
return enough metadata to distinguish matches from added context without
reparsing presentation. Preserve source order/sequence and canonical references;
name matching, raw-body inference, hidden additional calls, and an unbounded
"related" mode are not acceptable shortcuts. For message reply context, test
the exact hop bound and prove To/quote/raw notation cannot expand it.

For quote metadata, keep the provider quote relation unresolved and model
candidate evidence separately. Compute candidates once against the whole
original bounded source before filtering or byte delivery; require exact
same-room, canonical author reference, and whole Unix timestamp equality. Keep
candidate references canonical, preserve source order, label the scope
`source-window`, and always label identity unproven. A unique observed match is
still unresolved and never creates a reply edge, fetch target, or provider
call. Missing timestamps, multiple matches, unavailable sources, and partial
sources without matches retain distinct unresolved/ambiguous/unknown states.
Keep source coverage/access visible; exact-only `messages show` has no recent
candidate source, while replies/around must reuse their existing bounded read.
Filtered or byte-limited output may remove a candidate's optional sequence
when its target is hidden, but must retain its canonical reference and original
match state.

When the supported outcome begins with an external display name, keep name
matching in a discover command rather than accepting it in a reference-bound
act input. A reviewed local candidate filter may reuse one complete typed
provider collection after clearing the query before the port. It must preserve
source order, return every match with canonical references and explicit
query/source/candidate metadata, visibly escape external names, and never
auto-select even a unique result. Test zero, unique, and ambiguous candidates
plus direct reuse of the chosen reference by the next command.

For the reviewed room-name workflow, extend `rooms list` with an optional
application-owned `--query`: perform one complete rooms provider read, clear the
query before the port, then use Unicode simple-case-folded rune-window
substring matching. Preserve provider order and every candidate with canonical
references and query/source/candidate/completeness metadata. Do not normalize
Unicode or whitespace, trim, rank, expand one rune to several, leak a provider
query, or auto-select. `members find` deliberately retains its exact
case-sensitive substring contract. A consuming `--room <room-id>` accepts only
the returned leading-zero-free positive decimal of 1 through 32 digits; names,
`rid...`, kind-prefixed text, and browser URLs are rejected rather than
resolved by an act command.

For the reviewed Chatwork message index selection, declare optional one-based
`--start-index <index>` and maximum `--count <count>` with the inclusive range
1..100; count alone defaults start index to 1. Exact-sender OR and exact
case-sensitive body-substring OR predicates combine with period membership by
AND, then typed-time newest-first ranking applies; later provider position
breaks equal-time ties, then index/count select primary anchors. Direct typed
reply context follows and may increase displayed count beyond the requested
count. For an active sender, contains, period, or index selection, omitted context defaults to `replies`; exact
`--context none` opts out, and context without a primary selection must fail
before authentication while naming the invalid flag and alternatives. Preserve provider
order and original source sequences in output. Keep candidate count, applied
start index, requested count, actual items per page, and optional next start
index separate from provider `source-limit=100`. Preserve exact ordered
`--contains` terms in selection metadata, including duplicates; validate 1..100
nonempty valid UTF-8 terms of at most 1,024 bytes before authentication. Match
typed `Message.Body` with `strings.Contains` without trimming, case folding,
Unicode normalization, or Chatwork-notation parsing; never pass the terms to the
provider. Safely quote the exact terms in text output. This SCIM-derived vocabulary
still makes one provider request using only documented `force`; it is not a
provider query parameter, cursor, offset, or page and does not promise snapshot
stability across calls. Reject invalid values before authentication/I/O and
reject a provider result above declared coverage before local selection can
hide it.

For the reviewed Chatwork message period selection, declare optional inclusive
`--since <RFC3339>`, exclusive `--until <RFC3339>`, or their mutually exclusive
`--on <YYYY-MM-DD|today|yesterday>` shorthand. Exact bounds require an explicit
offset and whole seconds. `--on` uses the fixed `Asia/Tokyo` calendar; resolve
an injected clock once and carry only the effective concrete day/zone and
half-open Unix bounds into the typed request/result. Exact-sender OR, body-term
OR, and period membership form the candidate predicate using AND between
predicate groups before typed-time rank/index/count;
direct reply context follows by default and may add an out-of-period record;
explicit `none` opts out. Clear every period field before the one `force`-only provider
call, retain `source-limit=100`, and never claim fewer response bytes, provider
date filtering, pagination, or older-history access. Reject ambiguous dates,
offset-free or fractional timestamps, conflicting selectors, and empty or
reversed intervals before authentication/I/O. Use fixed clocks in tests.

For the reviewed Chatwork reply-relation closure, declare optional
`--resolve-relations <count>` in 0..100 with public default five and zero as the
explicit opt-out. After local selection, traverse only typed explicit
same-room reply edges in breadth-first first-reference order. Preserve every
explicit reply in provider order, reuse unique targets from the original
source without spending a slot; otherwise make at most one
exact read per unique target, and enqueue the same relation kind from attached
context until the budget is consumed. Use a visited set for duplicates and
cycles. Preserve supplemental context outside source sequences, publish fetch
limit/attempts and source/fetched/not-found/restricted/budget-exhausted target
evidence, and bind every exact result to the requested room/message. Retain
only reviewed not-found/restricted target outcomes; abort without partial
success on other faults. Clear the budget before every adapter call and prove
that To, quotes, names, times, prose, and cross-room references never expand it.

For the reviewed exact-message direct-reply workflow, omitted context and exact
`none` keep one exact read. Explicit `messages show --context replies` performs
that exact read first and one declared force-recent list read in the same room,
caller context, and authentication binding. Select provider-order children only
when a typed same-room reply edge targets the anchor; preserve canonical child
references, source sequences/count/limit/completeness/access limitation, and
never infer from To, quote, body, name, or time. Keep this typed child context
separate from the exact anchor and from outgoing parent-chain resolution. The
fixed list read does not consume `--resolve-relations`; zero disables only
additional exact parent reads. Reset source-window relation state and resolve
again against only the visible anchor and children so hidden recent targets do
not retain a false resolved claim. Clear all local context/budget fields before
each adapter call and test zero/many children, incomplete/restricted sources,
parent/child coexistence, and omitted/none call counts.

For explicit `messages show --around N`, validate N in 0..100 before
authentication and preserve whether zero was explicitly requested. Perform
the exact anchor read first, then one bounded force-recent list read; share that
read with direct-reply context. Include neighbors only when the exact anchor
occurs in the source, using its original provider positions and at most N on
each side. Publish typed in-window/outside-window/unknown anchor state,
requested/actual counts, side positions, source count/limit/completeness, and
access limitation. Do not infer neighbors for an absent or access-uncertain
anchor, do not infer reply edges from adjacency, and deduplicate child/around
overlap by canonical reference while preserving real typed edges. This fixed
list read does not charge the outgoing exact-parent budget; explicit context
`none` remains valid and omitted context behavior stays unchanged. Test zero,
boundaries, overlap, restricted/outside sources, hostile text, canonical
references, exact-first ordering, one shared list call, and zero external
post-processing.

For the reviewed message presentation budget, keep `--max-bytes` entirely in
CLI/presentation state and validate 1..16,777,216 before authentication. Plan the
longest newest-first primary-anchor prefix after the complete typed result is
assembled, while rendering provider order and keeping each message, direct reply
context, and reachable relation closure atomic. Count the final delivery line
and newline inside the hard budget. Publish delivered `output-items`, always-
present eligible `output-total-items`, and incomplete `output-next-start-index`.
When the original selection used `--count`, also publish
`output-next-count=<remaining>` and require the continuation to replace the old
count so it cannot expand the original slice. Keep provider and selection
completeness distinct. A fixed envelope or first unit that cannot fit returns a
typed zero-stdout fault; omission preserves the established bytes.

For the optional `messages list --max-body-bytes`, keep the 0..65,535 cap in
CLI/presentation state and remove it before constructing the application
request. Apply it after typed contains/anchor/context selection, quote matching,
and relation resolution to every body record that will actually be emitted,
including in-window reply context and supplemental relation context. Measure
raw UTF-8 bytes and keep the longest complete-rune prefix before structural
escaping. Affected records state `body-truncated=true` and the original
`original-body-bytes`; this is not source, selection, or delivery
incompleteness. Zero is valid. Combined with `--max-bytes`, measure the escaped
final projection after this body cap. Invalid, signed, malformed, overflow, or
out-of-range values must fail before authentication/provider I/O. Omission
preserves the existing output byte for byte.

For optional `messages list --jst` and `messages show --jst`, keep the flag in
CLI/presentation state and remove it before constructing the typed request.
Preserve the existing Unix send-time field; append a conditional
`send-time-jst` field with a fixed `+09:00` offset, without host-zone lookup or
timezone database dependency. Check the signed seconds against the local
four-digit year bounds before conversion, and render out-of-range values as
`unavailable`. Include emitted reply, around, and relation-context messages;
do not add timestamps to quote candidates or reachability boundaries. Carry
the option through any final `--max-bytes` redraw and keep omission byte-for-
byte compatible. Test fixed offsets, bounds and int64 extremes, ambient-zone
independence, all emitted message contexts, omitted output, and combined byte
budgets.

For Chatwork message create/update body sources, make literal `--body`,
`--body -`, and `--body-file` one exact XOR. CLI owns a bounded injected stdin
read; infrastructure alone dereferences the user-selected file through an
injected context-carrying regular-file reader. Keep production pipe/terminal
descriptor I/O in infrastructure: use bounded readiness polling on Unix and
exact synchronous-reader cancellation plus join on Windows, without closing a
caller-owned descriptor or abandoning a reader. Reject non-regular body paths
and stop body-file reads at 65,536 bytes rather than
the upload ceiling. Validate nonempty UTF-8, NUL absence, and the 65,535-byte limit
before provider I/O. Never expose a body, path, or private read error in a public
fault, and never grant domain or application unrestricted filesystem access.

For Chatwork `messages send`, keep typed delivery intent separate from the
`--room` create parent. Repeat `--to <account-ref>` up to 100 times, preserve
input order, and reject duplicates before reading stdin, authenticating, or
calling the provider. Accept one optional `--reply-to <message-ref>`; when set,
the application performs one exact same-room message read with the same caller
context and validated secret-free binding as the send, then verifies the exact
message/room and sender account. Do not issue that read when `--reply-to` is
absent. Infrastructure serializes recipients as `[To:{account_id}]` in input
order, then the reply as `[rp aid={account_id} to={room_id}-{message_id}]`,
then one ASCII space and the original body. Do not parse, normalize, or remove
matching notation the caller already wrote; document that typed and manual
tags can duplicate. Resolve literal/stdin/file body input first, then enforce
the final expanded body's nonempty UTF-8, NUL-free 65,535-byte bound before
POST. For a reply send using `--body-file`, infrastructure must first read and
validate the file once through its bounded regular-file reader before the reply
GET, then pass an opaque one-use handle through the application back to the
same adapter; the application receives neither filesystem access nor body
bytes, and the path is never reread. Invalid/missing/unreadable/oversized source
must make zero GET and POST calls. A final prefix-overflow discovered after
the reply read must still make zero POST calls. Any reply-read, match,
cancellation, body-file, or final-body failure before dispatch must remain
provably pre-dispatch; after POST dispatch may have begun, retain the
non-retryable unknown-outcome/read-only-reconciliation contract.

For message-period reachability, derive an oldest boundary only from a
nonempty, unrestricted `recent` typed source with valid send times. Classify a
requested period as within, partially outside, wholly outside, or unknown.
Differential, empty, limited, and unprovable sources stay unknown. Never turn a
wholly older period into an ordinary empty-day claim or imply provider
pagination/complete room history.

For the reviewed message-window default, omitted or explicit
`--window recent` selects the latest bounded provider window; only explicit
`--window changes` selects differential retrieval. Keep both modes at one
provider request with the same 100-message source ceiling. Catalog help must
name the default, and runtime tests must cover omission plus both explicit
values without moving this default into infrastructure.

## 3. Declare the operation contract

For every external action, specify:

- effect: read, create, or write; unknown is never executable;
- target, scope, and all generic impact dimensions (cardinality, notification, access change, destructive);
- for a reference-bound create, exactly one required argument/flag opaque `parent_input`, no `target_id_input`, and no other `target_inputs`;
- for a reference-bound write, one required argument/flag opaque `target_id_input` whose reference kind equals `TargetKind`, plus an optional distinct opaque parent role whose input is required when present; `target_inputs` contains only those bound roles;
- for the exceptional command-bound target, one catalog-declared fixed `tool_local` singleton with a stable kind/ID/description, an explicitly empty `target_inputs`, and no `parent_input` or `target_id_input`; never use this for a remote, provider-owned, user-selected, or potentially multiple target;
- validation performed before the external boundary;
- finite timeout, pagination/completeness, maximum attempts, and upstream idempotency behavior;
- whether each flag is repeatable as a structured catalog fact; parsing and
  bounded text help must consume the same declaration rather than a parallel
  command-specific flag registry;
- whether exactly one member of an otherwise optional flag group is required;
  declare that group once on `CommandSpec` so parsing, namespace help, and
  exact-help required-one-of labels cannot drift;
- whether a compatibility spelling is a deprecated alias, which one canonical
  input it binds, the finite minimum-minor lifetime, its exact stderr warning,
  and its conflict rule; never implement an alias as a second application input;
- whether a finite command-path compatibility spelling is owned by the
  canonical `CommandSpec.DeprecatedAliases`; never add a router-side alias
  registry or a second handler/intent identity. Normalize it only against the
  active view so a hidden canonical path cannot leak, and make canonical/alias
  help selectors symmetric in space and dotted forms;
- which derived policy applies at `app/execution.Invoker`; do not make the template assume approval, confirmation, OS authentication, or dry-run;
- audit-safe fields and secret fields;
- allowed network destination.

Route all equivalent effects through one central enforcement boundary. A new
command must not create a second raw transport or bypass validation.

For the fixed Chatwork first implementation, use the checked policy in
`.harness/chatwork_api_v2.json`: one attempt; 20-second metadata/read and
non-upload timeout; 60-second upload timeout; 8 MiB success, 64 KiB provider
error, 16 MiB output, 10,000-item aggregate, documented 100-item endpoint, and
5 MiB upload ceilings. Ordinary exact creates/updates need no extra
confirmation. The reviewed access-changing operation set requires exact
`--confirm=access-change`; the reviewed destructive set requires exact
`--confirm=destructive`. Unknown mutation outcomes are non-retryable and name
only an exact read-only reconciliation task. Runtime code uses typed constants
and tests rather than reading the harness manifest dynamically.

For Chatwork reads, identify a timeout only when the context or transport error
matches `context.DeadlineExceeded`; keep the existing `operation_canceled`
kind/code/exit and use fixed timeout wording. Caller cancellation keeps
cancellation wording and ordinary I/O failure remains `chatwork_unavailable`.
Do not change the mutation's phase-dependent outcome classification. A
`mutation_rejected` message may state the exact expected confirmation only for
catalog-known `access-change` or `destructive`; never echo the provided value
or private cause. Keep 403 membership guidance fixed and limited to tasks with
a selected room target or scope.

## 4. Update the command catalog

Add the command to the canonical catalog and derive dispatch and help from that
entry. Complete its `AgentContract`: stable capability ID, user outcome,
described inputs and allowed values, formats, fields/types/descriptions,
completeness, non-auth prerequisites, optional secret-free authentication
requirement, stable faults with exact next commands, and mutation contract when
applicable. Nil collections mean unknown and are invalid; use explicit empty
collections for known none.

This product also derives a user-selected operation scope from the complete
catalog. For each new leaf, deliberately declare whether it is configurable;
do not infer that choice from namespace, effect, or provider ownership. The
complete `DefaultCatalog` remains the capability/API/release contract, while a
saved exact-path allowlist controls which configurable tasks this `cwk` process
will dispatch. A saved profile keeps a newly added configurable command off until selected;
missing profile state exposes only the local control plane and returns
`command_selection_required` for a known configurable path until `config` is
saved. In this product keep `help`, `doctor`, `version`, and the single exact
`config` write always-on; only Chatwork task leaves are selectable. Validate the active view
so visible required-reference consumers retain a reachable visible producer
and visible recovery actions resolve inside the view; do not silently
auto-enable a dependency. Text help, trailing-help normalization,
workflows, recoveries, and routing must all consume the same active view.
For a saved valid profile, an exact disabled canonical command, its catalog-
declared alias, and exact scoped/trailing help return non-retryable
`command_disabled` before handler or provider work. The error identifies the
canonical path and asks in Japanese for the user to enable it through
`config`. A bare exact catalog namespace is a catalog-derived help selector,
equivalent to `help <namespace>`. With a saved profile it shows active details
and disabled names only; unsafe selection storage uses the marked static-help
fallback, and an unconfigured profile keeps `command_selection_required` for a
known namespace. Other unknown or incomplete paths remain `unknown_command`.
Root and namespace help may list disabled canonical names in a separate
name-only section, but usage, examples, workflows, and typo suggestions stay
active-only.
Do not apply this saved-profile outcome to the unconfigured state, which keeps
`command_selection_required`, or to unsafe selection state, whose static-help
fallback remains read-only.
If persisted selection state is invalid, do not render the always-on control
plane as though it were a deliberate empty root view. Keep config-scoped help
reachable, distinguish repairable serialized content from unsafe or
inaccessible storage, and route the latter to external repair plus read-only
`doctor` diagnostics. Malformed serialized content may enter the explicit
`config` repair selector, but it still writes only after Enter. Existing
profiles may normalize only the two formerly selectable exact paths `doctor`
and `version`; do not generalize that compatibility rule to arbitrary always-on
paths. Cancellation can promise an unchanged profile only before the save
action; after replacement is attempted, use the `doctor` fingerprint for
uncertain-outcome reconciliation, and never overwrite confirmed success with
late cancellation.

Keep confirmed `config` success human-facing: report enabled, disabled, and
changed counts in natural Japanese, add cleanup only when nonzero, and do not
repeat internal key/value labels or the reconciliation fingerprint. The
candidate fingerprint belongs to an uncertain-save fault; the actual
source/fingerprint belongs to read-only `doctor`. This split must remain exact
in catalog fields, golden output, and readiness evidence.

Keep the terminal boundary layered. `config` is a fixed-`tool_local` write, not
a read command with a hidden save. CLI owns the pure selector model, key
semantics, catalog-derived rows, viewport, and presentation. Infrastructure
alone imports `golang.org/x/term` and owns terminal detection, raw/alternate
screen modes, sizing, and restoration. Require interactive stdin and stdout;
non-TTY input fails before persistence. Up/Down and Space change only a draft;
accept ASCII Space and fragmented UTF-8 U+3000 full-width space as the same
toggle so a Japanese input method does not make the advertised key inert. On
Enter, validate active-view closure and the fixed-target request, restore the
terminal, then invoke save; a restoration failure must make zero save calls.
Quit, Escape, EOF, terminal closure, and pre-save cancellation leave the last
saved profile unchanged on every graceful path.

Every selector row keeps a textual `[read]`, `[create]`, or `[write]` badge.
Cyan, yellow, and magenta may supplement those badges, but color is never
effect truth or authority and red is not used as a generic write cue. Pad the
badge field to the longest visible label so exact command paths align across
effects. Add ANSI only after terminal-safe text projection and width truncation
so hostile text cannot author terminal structure and color bytes do not consume
display width.

Treat this selection as an operation-scope boundary for dispatch through the
current `cwk` process. Do not claim adversarial OS security or human identity:
the same OS user can edit or delete the preference, automate terminal input,
change the configuration base, install another executable, or use the PAT
outside `cwk`. Enabling a command does not grant Chatwork authority; retain its
PAT, exact-reference, effect/intent, provider-permission, and confirmation
contracts independently. Keep command-selection state free of credentials and
provider data and separate from authentication configuration.

For `complete` output, do not declare a pagination binding. For deliberately
`paged` output, declare `AgentContract.Pagination` with the exact optional
cursor argument/flag and exact top-level string cursor output field. The cursor
is emitted beside `schema_version` and the JSON envelope; `CommandOutput.Fields`
describe only values inside the envelope. Both cursor endpoints must use one
dedicated opaque reference kind, and no extra input or output may reuse that
cursor kind. A paged command supports only JSON and defaults to JSON. Pass the
emitted cursor back unchanged. Declare the only supported completion rule,
`completion: "empty_cursor"`, and emit the top-level cursor on every successful
page. An empty string is complete; omission, JSON `null`, and non-string values
are contract failures. Do not use `paged` to make silent truncation or a local
traversal limit look successful.

For a mutation, fill `MutationContract` from required argument or flag inputs rather than
maintaining an informal target description. Treat a missing or unbound role,
optional or non-CLI target, duplicate or extra target input, non-reference input, or target-kind mismatch as
a catalog error. Do not defer that ambiguity to command parsing, policy, or the
adapter.

Do not hand-maintain `ProducedRef` or `ConsumedRef`. Reference compatibility,
workflows, and next actions derive from structured input/output reference kinds.
An act command must require at least one opaque reference unless its exact path
declares the one fixed `tool_local` singleton described above. A fixed-target
act command produces and consumes no target references. Give semantically
different references different kinds; sharing a kind declares them
interchangeable across every matching field/input edge. Ensure required
reference chains lead back to a command that can run without an unresolved
required reference rather than forming a closed cycle.
Keep root help as a catalog-derived navigation projection: directly runnable
single-word commands plus one entry per top-level namespace. Namespace help
must emit each visible leaf's complete usage line, required flags, and required
one-of flag groups so one lookup is enough to begin invocation. Each displayed
selector must round-trip through the same catalog rather than a separate help
registry.

Use the required catalog Summary as concise per-leaf outcome metadata in root
help. Validate it as nonempty, terminal-safe, single-line text of at most 192
encoded bytes; keep Japanese as the default-catalog language contract while
allowing synthetic test catalogs to use other languages. Derive namespace
outcomes from active leaves only, de-duplicate identical summaries, show no
more than three outcomes, and report the remaining distinct count with the
exact namespace-help route. A disabled-only namespace stays name-only and an
unconfigured root remains control-only. The link-discovery guide appears only
when the active catalog contains messages resolve-link and points to its exact
--help selector; a separate show route requires active messages show. When only
resolve-link is active, root help asks a person to enable show via config without
enabling it automatically. Marked static fallback projects the full catalog and
does not assert active selection. Measure normal and marked static-fallback root
output in encoded bytes; do not invent a root-wide hard limit or shorten catalog
text. The exact-help 2,048-byte limit remains separate.

Exact text help derives from `AgentContract.Inputs` and is capped at 2,048
encoded bytes. It contains only one usage line, each flag's name/type/
required, required-one-of, or optional state and the complete one-line catalog
description, combination constraints, and at most two catalog-backed examples
whose steps remain visible. When needed, remove optional examples from the end
until the complete projection fits; never shorten descriptions or constraints.
Reject the catalog when the complete no-example projection exceeds 2,048 bytes. Do not publish
complete input/output schemas, authentication, failures, mutation facts, or
workflows as a help contract. Keep that metadata complete for internal catalog
validation and runtime structured errors. Validate the minimum exact-help
projection in both full and active views.
Validate every projected input name
as terminal structure. The retired `help ... --format agent` form must fail
explicitly with `--help` migration guidance; data-command `--format json`
remains independent.

For unknown flags, derive a deterministic did-you-mean suggestion from the
selected command's declared canonical flags and deprecated aliases. Name the
invalid input and fail; never rewrite argv, choose a target, authenticate, or
execute the suggestion automatically. The reviewed `messages list --limit`
alias binds to `--count` for at least two minor releases and succeeds with the
exact stderr migration warning.

Task-specific error hints must use the resolved active catalog. Mention an
exact alternate help path only while that path is active, never echo an
argument value, and keep the structured `next_action` on its catalog-declared
recovery. For the Chatwork CLI, `messages list --query` points to the bounded,
local `--contains` filter and `help messages list`; `--around` and `--message`
on that task point to `help messages show` only when `messages show` is active.
`members list --query` points to `help members find` only when that task is
active. Exact `messages search` may give bounded `--contains` guidance only
when `messages list` is active. `help tasks` derives only the active
`room-tasks` and `personal-tasks` namespaces: one active choice names exact
namespace help, two choices point to root help, and none gives generic root
help. Unconfigured selection remains a `command_selection_required` fault;
unsafe static-help fallback and saved disabled paths do not create task hints.
Chatwork commands without a declared `--format` reject it, explain that
success output is text, and direct JSON error formatting to the global
`--error-format json`. Keep `doctor --format json` independent.

Keep every recovery `command` executable under the template's small grammar:
use one exact catalog path, or `help` plus an exact path/canonical namespace.
Do not append flags, values, or guessed selectors. If a derived product needs a
fixed argument-bearing recovery, introduce a typed argument contract and
parser-aware validation before publishing it.

Add bidirectional contract tests so every public catalog entry has a dispatch,
help, and fixture, and no removed or internal entry remains exposed. For JSON,
compare the executable schema version, envelope, and item keys with
`CommandOutput`; do not accept a declaration-only or renderer-only change.

Keep command paths disjoint from their word-boundary namespaces. Match argv
`Required` flags to bracketed versus non-bracketed usage syntax and keep a
written `a|b` list exactly aligned with `AllowedValues`; do not apply this
grammar to stdin, environment, or configuration inputs. Declare the common
cancellation/output failures and, for mutations, every standard invoker
contract or policy failure before exposing the command.

Treat mutation cancellation by phase. Before the action, `operation_canceled`
is retryable because the invoker proves zero attempts. After the action begins,
return a valid structured adapter fault for a known classification and let the
invoker strip its private cause. Never return a raw cancellation as proof that
the write did not happen. Unclassified post-action errors become non-retryable
`unclassified_mutation_outcome`; declare that code in the mutation catalog and
point its next action only to an exact read/discover reconciliation command.

For Chatwork send recovery, `messages reconcile-send` accepts the same room,
body source, ordered To refs and optional reply ref. Validate body-file once in
infrastructure before provider I/O. Under the same context and binding, use at
most one exact reply GET, one current-account GET and one latest-window read in
that order; fail before list if identity is absent or invalid. The matcher uses
the full send-expanded bytes and remains client/request/binding-bound, one-use
and zeroed. Return only exact matches from the current account with an always-present `account_ref`, matching candidate `sender_ref`,
canonical message refs, author, time and full-window/access bounds. The original
send account is not proven: identical past posts, changed account, delay,
bounded history, access, edits/deletions, changed input or reply author keep
the outcome unknown. No POST, retry, body or path disclosure is permitted.

## 5. Add authentication and API boundaries only when needed

Read `docs/07_authentication.md` and `docs/08_external_api_contracts.md` for an
external API capability.

- Keep raw PATs, OAuth tokens, refresh material, token sources, authorization
  headers, and credential-store handles inside `internal/infra`.
- Use `app/authn.Gate` with a secret-free requirement/session and prove auth,
  permission, mismatch, and cancellation failures make zero downstream calls.
- Treat non-nil `AgentContract.Authentication` as a binding to that gate. Declare
  every standard gate fault with its exact code, kind, and retryability, plus
  each provider-specific pass-through fault and a command-valid recovery action;
  catalog validation rejects an incomplete standard set before dispatch.
- Make each authenticated application task port accept `authn.BindingID`.
  Pass the ID from the validated `Session` unchanged; the infrastructure
  adapter resolves that process-local binding and revalidates or refreshes the
  exact private authentication record immediately before I/O. Never pass an
  OAuth client, token source, PAT wrapper, authenticated transport, provider
  SDK type, or credential-store handle into application code.
- Call `authn.NewBindingID` only from production infrastructure. Architecture
  lint rejects issuance in domain, application, CLI, and command packages, so
  argv or configuration values cannot be promoted into authentication bindings.
- Treat gate expiry as admission metadata rather than a lease. Keep refresh
  thresholds, reuse, cache/storage, account selection, and approval policy in
  the derived security model, while making stale or mismatched bindings fail
  before a provider task request.
- Do not implement OAuth protocol machinery. Add a reviewed OAuth library only
  in a derived project whose accepted security model selects OAuth.
- For this Chatwork implementation, follow the PAT-only decision that
  supersedes `docs/decisions/0002-chatwork-oauth-public-client.md`.
  `CWK_API_TOKEN` is the sole command-process credential source. Do not accept
  it through argv, persist it, add a credential-method selector, or retain an
  OAuth fallback.
- Resolve the PAT into one private infrastructure record, issue only a
  secret-free process-local binding, and revalidate that exact record before
  attaching `x-chatworktoken` to the fixed API destination. Missing or invalid
  token input makes zero provider task requests.
- For a bounded client `User-Agent`, pass the CLI's injected version lazily as
  a scalar to infrastructure. Validate it there as `dev` or release-compatible
  SemVer of at most 128 ASCII bytes before forming `cwk/<version>`; use a safe
  fixed fallback for invalid input and never echo that input. Set the header on
  the shared authenticated execution path without changing destination or
  authentication policy.
- Make one-page adapters return an opaque cursor envelope. Use bounded
  complete traversal, or declare a paged public result with the catalog-bound
  optional cursor input and next-cursor output.
- Keep wire DTOs in infrastructure. Add publishable fixtures under `testdata`
  and bind their path, digest, provenance, and license in
  `.harness/schemas.json`.
- Map provider failures once into stable `fault.Error` values. Never expose a
  raw response body or cause.

For command-selection storage, classify only directly observed owned-directory or preference-file symlinks with their distinct path-free faults and doctor reasons. Preserve generic unsafe outcomes for ambiguous failures, allowed configuration-home aliases, non-destructive recovery, and static help fallback.

For message update timestamps, project positive provider seconds as optional `update-time` on every message-bearing route. Omission for zero, absent, null, or negative values is inconclusive; do not infer edit history or move canonical positions.

## 6. Test at each boundary

Add the smallest set that proves the capability:

- domain tests for invariants and edge cases;
- application tests with fake ports for ordering and failure behavior;
- adapter contract tests for exact requests and bounded responses;
- CLI tests from argv through stdout, stderr, exit code, and captured effects;
- rejection tests proving invalid input causes zero external calls;
- catalog tests rejecting missing, extra, duplicate, optional, non-CLI, non-opaque, and reference-kind-mismatched mutation bindings;
- catalog tests rejecting optional act references and closed required-reference cycles;
- authentication/policy/cancellation tests proving zero downstream mutation;
- mutation outcome tests proving structured deadline/cancellation causes retain their typed classification, unstructured post-action errors are non-retryable, confirmed success is not overwritten, and reconciliation cannot point to a mutation;
- authentication-binding tests with simultaneous accounts/authorities,
  missing, stale, wrong-account, and cross-session IDs, typed-nil task ports,
  expiry races, refresh identity mismatch/failure, and zero unintended provider
  task requests;
- Chatwork PAT tests proving that `CWK_API_TOKEN` is the sole source, that no
  method selector or fallback exists, and that missing, malformed, canceled,
  or mismatched bindings make zero provider task requests;
- authentication secret-canary tests that include PAT values, authorization
  headers, provider bodies, stdout, stderr, structured faults, logs, snapshots,
  fixtures, and test diagnostics;
- User-Agent tests for strict version validation/fallback, lazy CLI version
  passage, and exact header use across authenticated task routes;
- pagination tests for empty, one, many, repeated-cursor, budget, and mid-page failure paths;
- catalog tests rejecting missing, extra, required, non-string, non-opaque, and
  reference-kind-mismatched public cursor bindings;
- hostile-output tests for ESC/newline, bidi and zero-width format characters, U+2028/U+2029, pre-existing backslashes, JSON-looking and prompt-like printable data, oversized content, and writer failure;
- tests proving structural escaping does not claim to filter semantic instructions and does not change an opaque reference;
- regression fixtures for stable TSV/JSON output and structured error output.
- presentation-independent semantic fixtures and exact answer keys for
  To/reply/quote relations, missing references, coverage, canonical action
  references, and hostile text;
- quote-candidate tests for exact and near author/timestamp matches, multiple
  candidates, missing/out-of-window/partial/unknown sources, source order,
  filtering and byte truncation, preserved unresolved counts, optional-sequence
  removal, no reply inference, and zero quote-triggered I/O;
- negative relationship tests proving that To, quotes, display names, time
  proximity, and indentation-looking text do not fabricate reply edges;
- canonical-reference round trips that reject presentation-derived shorthand
  unless a separate typed contract explicitly defines it;
- reviewed collection tests for schema/trust on empty results, provider order,
  one physical line per item, hostile quoted text, stable required positions,
  final optional suffixes, and the `files list` to `files show` round trip;
- for task deadline reads, preserve independent provider seconds/type presence,
  distinguish explicit `none` from unknown and unavailable, render only valid
  date/time deadlines in fixed JST, and keep catalog schemas, canonical ref
  positions, compatibility and synthetic negative fixtures aligned;
- for `room-tasks create --limit`, preserve the existing positive Unix-seconds
  input and accept only strict whole-second RFC3339 with explicit `Z` or a
  numeric `±HH:MM` zone as the additive alternative. Convert once in CLI to
  positive Unix seconds before the domain/provider boundary. Reject fractional,
  offset-free/unknown-offset, invalid calendar/offset, nonpositive, and
  overflowing values before authentication or provider I/O. Keep
  `--limit-type` independent and unchanged; prove equivalent offset spellings
  produce the same request seconds and exact existing provider form;
- for `messages resources`, use only typed same-room file/task message
  references, read requested files before open then done tasks, expose
  count/limit/complete and unknown absence per non-atomic status window, retain
  duplicates across windows, preserve canonical follow-up references, and
  return no partial result after a source failure. Never infer resource kind or
  message existence from body notation;
- opt-in completion-task candidates may compare the observed completion-body
  shape with typed done tasks after one exact message read. Keep every match
  unverified and provider-referenced; do not claim an event, identity or absence;
- a no-post-processing agent transcript, the historical candidate-C baseline,
  and the current headerless task-projection contract, including its fixed
  positional message schema and subtractive-field rules; any future replacement
  uses a presentation competition that pins candidates,
  agent/model versions, prompts, repetitions, answer scoring, token accounting,
  quality floor, latency, benchmark-defect reporting, and raw result retention;
- finite-filter tests proving exact canonical inputs, OR/AND semantics,
  invalid combinations before I/O, provider-call count, selection bounds,
  typed-time ranking and deterministic ties, start/count continuation without
  repeated ranks, source-order preservation,
  source/candidate/start/requested-count/items-per-page/next-start distinction,
  context allowed beyond requested primary count, context-hop limits,
  over-coverage source rejection,
  match/context distinction, and no inference from presentation or external
  text;
- retained baseline fixtures for the candidate-C first contract and active
  golden fixtures for the current task projection; future replacements receive
  active compatibility fixtures only after reviewed evidence and an explicit
  compatibility decision;
- command-scope tests proving a new configurable leaf stays off in a saved
  profile, is absent from the unconfigured control-only view, participates in active
  reference/recovery closure, and has no disabled usage/examples/workflows in
  active help or typo suggestions. Saved-profile exact disabled paths and
  aliases return `command_disabled`; namespace help may expose disabled names
  separately without details. Prove disabled dispatch performs zero handler,
  PAT, or provider calls. Prove a bare exact namespace uses catalog-derived
  help without provider setup in saved and unsafe-selection states, and keeps
  `command_selection_required` when unconfigured; disabled-only namespaces
  expose names only, and unknown/incomplete non-namespace paths remain
  `unknown_command`. Re-enabling retains the leaf's independent
  authentication, reference, permission, and mutation-confirmation policy. For this product also prove single-command routing, always-on
  `help`/`doctor`/`version`/`config`, exact legacy normalization, non-TTY
  rejection, fragmented arrow input, bounded hostile-text-safe frames, textual
  effect badges independent of color, validate-restore-save ordering, zero-save
  restoration failure, and read-only doctor fingerprint reconciliation.

Tests must use temporary directories, fixed clocks, fake credentials, and local
test servers. They must not require a developer account or live network.

## 7. Keep claims enforceable

Update the claim-to-enforcement table in `docs/04_harness.md` when a safety claim
changes. Update architecture and operating documentation when a boundary
changes. Do not rely on prose alone when a lint, type, test, or workflow can
enforce the rule.

Run:

```sh
./scripts/check.sh fast
./scripts/check.sh full
./scripts/check.sh security
```

Before public release, also confirm `./scripts/check.sh public` passes with
`profile: ready` in `.harness/project.json`.

## 8. Validate the agent journey

Replay the relevant scenario from `docs/09_agent_readiness_validation.md`.
Record how many invocations were needed to discover the task, where each input
came from, whether output passed unchanged into the next task, and whether each
failure selected a next command without prose interpretation. Extra command
guesses are thesis/product evidence, not an agent workaround to document.
Also record the external post-processing count, provider-call count and bounds,
semantic answer accuracy, canonical references, candidate worktree/commit,
agent/model versions, repetitions, and per-run byte, token, tool-step, and
latency measurements. A supported scenario with a nonzero external
post-processing count is incomplete, claims an outcome that is too broad, or
has an ineligible presentation candidate.

## 9. Feed implementation learning back into the thesis

Implementation is an iterative design probe. When code or tests reveal a new
constraint, do not leave the decision only in a local comment. Revisit the
thesis, refine it when the lesson is general, then propagate that decision into
architecture documentation, the command catalog, typed contracts, tests,
linters, and this skill. The repository should become less ambiguous after
each capability is added.
