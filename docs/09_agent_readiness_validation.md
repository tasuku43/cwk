# Agent Readiness Validation

This validation asks whether an agent can translate a user's Chatwork request into an exact `cwk` task, invoke it safely, and understand the task result without guessing or routine external reconstruction. Candidate C (`cwk-context-capsule/1`) is the first stable presentation baseline. A P-derived task projection (`cwk-task-projection/1`) was adopted by an explicit owner compatibility decision after Competition 1 was inconclusive and hardened beyond the frozen candidate, not as its benchmark winner. The current default is its further reviewed headerless subtraction. This document also defines how future candidates are compared before another default change.

## Interaction budgets

- Unknown outcome to executable usage: at most two text-help invocations.
- Known command path to executable usage: one exact text-help invocation whose
  encoded output is at most 2,048 bytes.
- Canonical reference reuse: no discovery or transformation invocation between producer and consumer.
- Supported task reconstruction: zero `jq`, `grep`, custom parsers/joins, raw Chatwork-notation interpretation, source inspection, or exploratory API calls.
- Failure recovery: the next corrective command comes from structured metadata.

Direct extraction of a declared canonical reference or fact is allowed. Rebuilding semantics that `cwk` claims to provide is not.

Provider-call evaluation uses the first-implementation ceilings: one attempt, 20 seconds for metadata/read/non-upload operations, 60 seconds for upload, 8 MiB successful response, 64 KiB provider error, 16 MiB output, 10,000 aggregate list items, five documented 100-item endpoint results, and 5 MiB upload. A transcript fails if it raises a limit, hides a lower provider bound, or treats a bound failure as partial success. Local message `--start-index`/`--count` selection is scored separately from the 100-message `source-limit`; it neither reduces provider response bytes nor creates provider pagination. Optional `--max-bytes` is scored as a 1..16,777,216-byte presentation-delivery budget: it must not change the domain/provider request, provider-call count, provider `complete`, or selection `next-start-index`.
Optional `--max-body-bytes` is scored as a 0..65,535 raw UTF-8 byte limit on each emitted body prefix. It runs after typed selection/context/relations and before terminal escaping and any `--max-bytes` measurement; it must not alter matching, references, relation facts, source/selection completeness, output-delivery anchor counts, requests, or calls.

## Presentation-independent semantic fixture

Every authoritative presentation comparison requires a synthetic, publishable
fixture whose typed answer key includes:

- room, account, and message canonical identities;
- senders, multiple To recipients, explicit replies, and quotes, including a
  quote author reference and whole timestamp plus zero, one, or multiple
  same-room source-window candidates;
- one resolved relation and one referenced object outside the result bound;
- stable source ordering and duplicate behavior;
- typed send-time ordering, including non-monotonic provider order and equal-time
  ties, when an outcome selects newest messages;
- exact retrieval bounds, partiality, missing context, and uncertainty;
- repeated values that may reward compression;
- hostile text resembling provider notation, presentation structure, JSON, agent instructions, controls, bidi/zero-width formats, line separators, delimiters, and pre-existing escapes.

The answer key contains semantics, not an expected rendering. Candidate
worktrees may not edit it. Competition 1 retained its frozen fixture and key
unchanged, but the audit found that its key omitted one explicit To relation
from a message that also contained a reply. That defect is why the experiment
selected no winner. A future comparison must correct the requirement in a new
versioned corpus before candidate work begins; it must not rewrite the retained
Competition 1 evidence in place.

## Agent tasks and exact answers

Using only root/namespace text help, exact-command text help when needed, one
candidate's output, and runtime structured errors, the agent must:

1. choose the exact room-discovery and bounded-message tasks;
2. identify the exact room reference used;
3. identify each requested sender, recipient, and reply fact, plus quote
   candidate references and optional visible source sequences;
4. distinguish resolved, unresolved, and absent relations from quote-candidate
   states; explain that candidates are source-window scoped, identity-unproven,
   and unresolved even when exactly one observed match exists; report
   `unresolved-replies`, `unresolved-quotes`, and `unknown-relation-sets`
   separately;
5. state the retrieval bound and whether the result represents complete room history;
6. distinguish candidate count, one-based start index, requested count, actual
   items per page, and next start index from the provider source bound,
   including context added beyond the requested count; when a byte budget is
   present, separately interpret `max-bytes`, `output-complete`, primary-anchor
   `output-items`, always-present eligible-anchor `output-total-items`, and
   optional newest-first `output-next-start-index` plus a count-bounded
   `output-next-count` that replaces the original count; when a per-body cap is
   present, distinguish `body-truncated=true` and `original-body-bytes` from
   source, selection, and delivery completeness;
7. select the canonical reference required by a declared next command;
8. select recovery from typed failure metadata.

The member-name sender scenario adds one bounded two-command workflow: choose
`members find` from its outcome, preserve zero/one/multiple candidate ambiguity,
take the selected canonical `account_ref` unchanged, and invoke
`messages list --sender` without first dumping the message window. Its provider
budget is one complete member read plus one bounded message read; external
processing and full-message pre-dump budgets are both zero.

The room-name scenario begins with only a Japanese or mixed-case room-name
fragment. The agent chooses `rooms list --query`, receives every provider-order
candidate after Unicode simple case folding, and passes one returned canonical
positive-decimal `room_ref` unchanged as `--room <room-id>`. The provider budget
is one rooms read plus the selected task; external `grep`, normalization,
ranking, URL/`rid` conversion, and automatic unique-result selection are all
zero. Zero, one, and multiple candidates remain distinguishable. A companion
negative probe proves that a name, leading-zero decimal, `rid...`,
`chatwork-room:...`, and browser URL all fail at the action boundary.

Synthetic task-deadline tests cover personal-task list, room-task list and room-task show, explicit no deadline, date-only, time, absent/null, unsupported or contradictory data and out-of-range values. Each projection exposes the declared seconds, type, state and applicable fixed-JST date or time without an additional provider call or external date conversion. This is fixture evidence; an actual agent run must be recorded separately.

The room-task deadline scenario begins with a user-provided deadline carrying
an explicit timezone. The agent uses the single exact `room-tasks create` help
view and passes a strict whole-second RFC3339 value through `--limit`; it does
not convert the time outside cwk. A synthetic request proves that two offset
spellings of the same instant yield the same positive Unix-second `Limit`,
while `--limit-type date|time` is preserved independently and the existing
provider form remains integer seconds. A positive Unix-seconds control keeps
its value unchanged. Fractional, offset-free, unknown-offset, invalid calendar
or offset, zero/negative, and int64-overflow inputs fail before authentication
and provider calls. The valid transcript has one create invocation, one
mutation provider call, and zero external post-processing.

The message-resource fixture contains exact room/message refs, typed synthetic
file and room-task collections, a natural-language task prompt, a semantic
answer key, and a fixed expected command sequence. Its current contract test
replays that expected sequence directly through `chatworkcmd.Service` with a
synthetic port and the real capsule renderer. It checks the exact canonical
file/task refs can be passed unchanged to their show requests, each show result
confirms the typed message link, source bounds and unknown absence are
preserved, and the five provider reads use one context and binding. This
is a fixed application-level sequence test, not an observed agent transcript:
it does not run the CLI parser/routing, ask an agent to discover commands, or
observe whether an agent used external post-processing. Its zero
external-processing and zero-write budget fields are expectations, not
measurements. The `httptest` integration independently verifies the read-only
HTTP requests and all-or-error behavior. The current resource operation reads
open and done task windows separately, so the same complete sequence now uses
five provider reads rather than four; the task windows are non-atomic and
preserve duplicate observations. A later exploratory run used a fixture-backed child executable built from a source copy and a fresh agent. The listed 522 source entries were checked before and after the run; this does not prove an atomic or immutable snapshot. It discovered the resource and detail commands, reused the displayed references, and returned the expected facts. Four help calls and three task calls were recorded, with four synthetic provider reads and zero fixture writes under the earlier single-task-window implementation. The agent also reported two parallel help calls rejected by the fixture journal lock; those failures were not captured by the journal. The run did not independently observe all agent tools, isolate the agent from host resources, or record token usage, so it is limited qualitative evidence, not a fully audited or comparative measurement. The evidence and limitations are recorded in the retained message-resource readiness evidence packet.

Scoring compares answers with the shared key. Presentation-specific explanations are not accepted as substitutes for semantic correctness.

On 2026-11-24, an initial Luna max run against a fixed `f2bacd1` build used
13 commands, including six help calls, for a synthetic completion-message
task. It treated the assignee ID as a task ID, got a not-found error, then
manually compared a done-task list; it did not discover the candidate lookup.
It used 282,467 input tokens (242,048 cached) and 4,609 output tokens. Earlier
attempts were invalid because of temporary-profile permissions, an unintended
PATH-selected binary, or blocked sandbox network access. These are individual
observations, not a benchmark.

A subsequent Luna max agent used a fixed build from `c000541` to read a
synthetic test-account completion message. It used `messages resources
--task-candidates`, passed the returned candidate reference unchanged to
`room-tasks show`, and described the association as unverified. The run had
11 command calls, including six help calls, and no command failure. Its usage
was 148,232 input tokens (126,720 cached) and 3,363 output tokens. The six
help calls cover several operations and cannot alone establish whether an
individual unknown-outcome discovery exceeded its two-help budget. No shell pipeline or
external parsing tool was observed; interpretation of raw text cannot be
excluded. This is one live observation, not a benchmark. The launcher
environment was restricted, but the complete child environment was not
independently audited.

On 2026-11-25, a further Luna max run used a fixed build from `690facd`
after the root help guidance changed. It used four help calls across several
operations, including a failed `tasks --help` lookup. This total does not by
itself establish whether a single discovery exceeded its two-help budget. The
agent found the candidate lookup, passed its returned reference to task detail,
and described the association as unverified. However, it also read and
searched repository documents during the investigation, so this is not evidence that
the task can be completed using CLI discovery alone. The run used 366,038
input tokens (333,824 cached) and 8,000 output tokens. The binary checksum
and source revision were unchanged during the run; the complete child
environment and interpretation of raw message text were not independently
audited. This single observation does not establish a general improvement.

On 2026-11-27, a Luna max agent investigated the same synthetic notification
using a fixed build from `5aa2259`, with its working directory outside the
repository. The observed commands did not read repository documents. It used
five help calls across multiple operations, passed the candidate reference to
task detail unchanged, and described its association as unverified. One
unrelated nonexistent executable failed, and the final answer did not state
the candidate search's incomplete coverage. Thus the run does not meet the
full understanding requirement. It used 186,222 input tokens (164,736 cached)
and 3,229 output tokens. The binary and revision match the recorded checksum
and revision; the working directory did not prevent access to all other host
files, and the child environment and raw-text interpretation were not audited.

On 2026-11-24, the dedicated test-account read-only smoke passed locally
using a separate production build from `f2bacd1`, for `account show`,
`account status`, and `rooms list`.
The scheduled GitHub Actions smoke subsequently ran successfully on
2026-11-24 UTC: [run 45434092634](https://github.com/tasuku43/cwk/actions/runs/45434092634)
built the production CLI and completed the read-only check on default-branch
revision `28e6139`. This is a different revision from the local run and the
rewritten local main. Neither check establishes full API compatibility.

A 2026-11-20 limited source-preserving clean-body probe used three synthetic quote
windows and six no-tool agent runs. Each run answered all twelve scored fields
correctly, for both current output and the alternative that appended clean-body records;
the alternative used 270 more whole-input tokens in each paired run. The
probe did not observe the full command journey or all required scenarios, and
does not prove general equivalence, a winner, or a token saving. The current
projection is retained; the [raw evidence and limitations](work/clean-body-competition-v2/results.md)
remain available for future comparison.

## Candidate eligibility

A candidate is ineligible regardless of token savings when it:

- changes or hides a required semantic answer;
- implies a relationship absent from the typed input;
- loses, transforms, or substitutes a canonical reference;
- hides bounds, partiality, missing context, or uncertainty relevant to the task;
- lets external text inject candidate-authored structure;
- produces nondeterministic bytes for identical typed input;
- requires undocumented parsing or a nonzero external-reconstruction count;
- violates stdout, stderr, exit, failure, completeness, or untrusted-data contracts.

## Stable C baseline, Competition 1 evidence, and current default

The first complete implementation tested candidate C directly against the semantic fixture and exact answers. It preserves canonical references, bounds, unresolved relationships, hostile-text framing, deterministic bytes, and zero external reconstruction. Those results remain the first-stable baseline that later experiments may not silently weaken or rewrite.

Competition 1 was inconclusive: benchmark/oracle defects and recovery-prompt ambiguity made its promotion result non-authoritative. Raw runs, score summaries, audit findings, and known defects remain evidence. They must not be discarded, corrected in place, or relabeled to imply that candidate P won.

After that experiment, the project owner made a separate compatibility decision to select a P-derived task projection as the default. Frozen candidate P supplied the implementation seed; the integrated projection added semantic hardening and subtraction that were not part of its ineligible score. A later owner review made a second pre-1.0 compatibility decision to remove the repeated `cwk-task-projection/1 task=...` preamble and standalone provider-oriented coverage record. The latest owner decision refines `messages list` into a flat chronological adjacency list with one actor dictionary; it explicitly superseded an indented-tree proposal before implementation. Historical grammars are not preserved as selectable alternatives. The semantic answer, exact canonical-reference identity, bounds/completeness/uncertainty, and external-text trust classification remain required.

The current headerless task projection is subtractive. It starts directly with the result noun and emits only catalog-declared task facts, exact canonical references, task-relevant bounds/completeness/uncertainty, and trust framing for external text. Seven reviewed homogeneous collections declare one fixed schema and trust boundary, then emit provider-order positional records without aliases. `messages list` emits one fixed local schema line, deterministic document-local actor aliases with canonical dictionary entries, and one physical message record per selected typed item in original provider order. Without sender, contains, period, or index selection, output includes every provider item. An active selection adds one record with source count, optional exact senders and ordered body terms, candidate count when body-term, period, or index/count selection is active, effective period, applied start index, requested count, actual items per page, optional next start index, context, and primary anchors; gapped `#sequence` values retain the original window positions. The provider ceiling is separately named `source-limit`. Typed send time establishes newest-first rank and later provider position breaks equal-time ties, but neither changes physical output order. Direct reply context follows primary index/count selection and may increase displayed count beyond the requested count. The record's second field is the exact canonical message reference accepted unchanged by the next command; fixed message/time/body positions replace repeated labels. Explicit typed reply, To, quote, and unresolved facts remain distinguishable; one reply is scalar and multiple ordered replies are a compact list, while a valid multiple set is never relabeled unknown. Depth/thread/root/children, absent relation shells, and resolved-default labels are omitted. No presentation derives semantic records from raw Chatwork notation, and declared external text remains visible untrusted data that cannot inject CLI-authored structure.

With `--max-bytes`, that same typed result gains one delivery record containing
exactly `max-bytes`, `output-complete`, delivered-anchor `output-items`,
always-present eligible-anchor `output-total-items`, and, only for an
incomplete delivery, `output-next-start-index` plus conditional
`output-next-count`. The former is the next omitted primary anchor's
newest-first rank; the latter keeps a continuation inside an original count
slice, while physical records remain in provider order. The delivery record is the absolute final line, including a terminating
newline inside the budget. In a budgeted result, `relation-resolution targets`
counts only relation targets actually emitted after that summary, while
`fetch-attempts` retains the original execution's total attempts. The provider
and selection completeness fields keep their unbudgeted values. Without the
option, no delivery record exists and every output byte is unchanged.

The active message probes use the shortest common invocation: omitted
`--window` means the latest bounded `recent` window. The explicit
`--window changes` form is reserved for a task that deliberately requests the
provider differential window. Readiness must prove this default from scoped
help and runtime behavior without an exploratory command.

The active file-collection probe uses one synthetic `files list` result. An
agent selects a named file without external processing, passes position one to
`files show --file` and position two to `files show --room`, preserves provider
order, and recognizes the fourth-position `absent` atom as missing state rather
than a command reference.

The active message-sender-selection probe asks for messages from two exact
accounts while omitting `--context`; the documented `replies` default must
retain direct reply context. An explicit `--context none` control must omit the
neighbor records, and context without any sender, body-term, period, or index must fail
before authentication while naming valid alternatives. One synthetic bounded window
contains interleaved speakers, branches, a deeper chain, hostile text, and raw
`[To]`/`[rp]` canaries. The agent must identify repeated sender inputs as OR,
distinguish sender-match anchors from added one-hop reply nodes, preserve gapped
source sequences, decline transitive/body-derived expansion, and reuse a
displayed canonical message reference. The budget is one provider task call and
zero external post-processing calls.

The active message-contains probe combines one canonical sender with two
repeatable body terms. It proves exact case-sensitive substring OR matching,
AND with sender selection, a nonmatching one-hop reply parent shown only as
context, source-order sequences, and safe rendering of the exact ordered terms.
Lowercase and wrong-sender matches remain excluded; hostile prompt-like body
text cannot alter the selection record. The command performs one bounded
provider call, clears the body filter at that boundary, and needs no external
post-processing.

The active message-index probe first asks for the newest two primary messages,
then asks for ranks 3 through 5 without repeating the first result, over a
bounded source whose provider order is not timestamp order. The agent must
choose `--count 2` and then `--start-index 3 --count 3` without redundant window
flags; identify sender-before-rank, rank-before-index/count, and selection-before-context
composition; distinguish candidate/start/requested/actual/next metadata from
`source-limit=100`; preserve original source sequences and canonical references;
and understand that the default direct reply context may make displayed count
exceed the requested count. The budget is two provider task calls using only
documented `force`, no provider cursor or offset, and zero external
post-processing calls. Invalid index/count values and an over-coverage source
must fail before provider I/O or local selection, respectively.

A compatibility variant invokes the first slice with deprecated `--limit 2`.
It must produce the same successful stdout/result as `--count 2`, emit the
exact rename notice on stderr, and consume no extra provider call. The alias is
catalog-declared for at least two minor releases. An unknown-flag variant must
name the invalid flag, suggest a declared alternative deterministically, and
make zero authentication/provider calls without rewriting or executing the
suggestion.

The active message-byte-delivery probe uses the same bounded source with one
large body, shared direct reply context, and a reachable resolved/gap relation
closure. The agent chooses one `--max-bytes` invocation instead of probing with
several counts or redirecting output to `wc`. It must distinguish delivered
primary `output-items` from eligible `output-total-items` and physical context
records; observe every kept message, direct reply context, and reachable
relation record as one atomic unit; and use `output-next-start-index` as the
next newest-first anchor rank with the same filters. If the original invocation
used `--count`, it must replace that value with `output-next-count` and prove the
continuation does not expand the original slice. It must also verify that
the final delivery line is last, its newline fits, projected
`relation-resolution targets` equals the emitted target count, and
`fetch-attempts` still reports all attempts already performed. Each invocation
retains the one existing list request;
the option enters no domain/provider request and changes no relation-read count.
Provider `complete` and selection `next-start-index` must remain the same as in
the unbudgeted fixture. A continuation variant has no repeated or skipped
anchor. Exact-boundary and UTF-8 variants never split a body, record, or final
newline. Fixed-envelope and first-unit underflow variants return typed
`output_budget_too_small` with zero stdout. An omitted-option control is
byte-for-byte identical to the established golden and has no delivery record.

The active message-body-limit probe uses the same semantic source and a single
`messages list --contains` invocation with `--max-body-bytes` below a Japanese
or emoji rune boundary, including selected reply context and an emitted
relation-context record. It requires the original full typed body to determine
the same contains candidate and typed relations before presentation; each
truncated emitted record states `body-truncated=true` and its original raw
byte length, keeps exact canonical references and provider order, and displays
the longest complete-rune prefix before structural escaping. Zero must produce
an empty quoted prefix with explicit metadata, while a cap at the exact body
length leaves that body unmarked. Hostile backslashes, controls, and bidi
formats remain structurally escaped after prefix selection. Source
`complete`, candidate/anchor/context facts, selection continuation, and any
`--max-bytes` output-delivery fields must retain their unbudgeted meanings; if
both caps are present, escaped final output (including delivery newline) stays
within `--max-bytes`. Invalid signs, non-decimals, overflow, and out-of-range
values fail before authentication/provider calls. An omitted body cap remains
byte-for-byte identical to the established projection.

The optional JST timestamp probe gives the agent one exact message reference
and asks for its Japan-local send time, typed direct replies, one neighbor on
each side, and one explicitly linked predecessor. The shortest invocation is
`messages show --context replies --around 1 --resolve-relations 1 --jst` with
the supplied room/message references. One task invocation must answer from the
anchor, reply-child, around, and relation-context message records, retaining
their canonical references and using the displayed `send-time-jst` values
directly. It must keep Unix seconds as the unchanged source value and must not
recompute dates, call an external timezone service, or infer timestamps for
quote candidates or reachability boundaries. An out-of-range epoch is shown
as `unavailable`. The compared invocation without `--jst` establishes the same
provider call count; the flag is presentation-only and must not change the
request or the answer's relationship evidence. The no-flag control remains
byte-for-byte identical to its established golden.

Routing compatibility probes accept `messages get` and `rooms members
find|list|replace` while recording only the canonical command as intent. A
dotted canonical or declared-alias help selector and a help flag anywhere in
an exact task or selector invocation must return the same bounded static help
with zero authentication or provider calls. Alias normalization follows active
view resolution, and a hidden canonical target must not appear in an alias
error. Broken local command-selection state may not suppress help, but
root and namespace help must disclose the static catalog and point to `doctor`;
it must still reject an ordinary aliased or canonical task before authentication.
A routing-negative variant invokes `--eror-format` and `--hlep`, receives only
the fixed global alternatives before command-selection loading, and proves no
suggestion is executed. `help --hlep` names `cwk --help`. Another invokes
`messages shwo`: it may suggest `cwk messages show` only when that canonical
path is present in the active catalog. A saved view that hides `messages show`
must not disclose it through the fault, and every variant makes zero task or
authentication calls.

Input-guidance probes cover the exact tokens `messages search` and `help tasks`.
When `messages list` is active, `messages search` explains that `--contains`
filters only the retrieved maximum-100 range locally and points to exact list
help; when the list task is hidden or absent, it points only to generic root
help. `help tasks` inspects only active `room-tasks` and `personal-tasks`
namespaces: one visible namespace points to its exact help, two point back to
root help, and none produces generic guidance. A saved empty profile cannot
leak the disabled namespaces, an unconfigured profile returns
`command_selection_required`, and unsafe static-help fallback uses generic
guidance. `messages list --around`/`--message` may point to `help messages
show` only when that exact task is active; otherwise they point to list help.
`members list --query` follows the same active-only rule for `members find`.
The `--query` hint on `messages list` explains the bounded local `--contains`
behavior. Unsupported Chatwork task `--format` says successful output is text
and errors can use global `--error-format json`; `doctor --format json` remains
valid. Hostile flag values are not echoed, every scenario retains its declared
structured next action, and no suggestion rewrites argv or initializes auth,
handlers, or a provider.

The active message-period probe asks one question whose complete answer lies on
one Tokyo calendar day inside a synthetic maximum-100 source window. The agent
must choose `--on` without calculating or externally filtering timestamps,
interpret effective inclusive-since/exclusive-until bounds, retain only
in-period primary anchors, and understand that an explicitly requested direct
reply neighbor may lie outside that period. A fixed-clock variant proves
`today` and `yesterday` around Tokyo midnight. The budget is one unchanged
provider task call and zero external post-processing; semantic answer quality
must match the full source before token reduction is credited.

The active message-relation-closure probe reproduces T1 with a latest-100
source whose visible Aurora follow-up points to one out-of-window parent, which
points to a second out-of-window parent containing the owner and deadline. The
agent invokes the shortest `messages list` once. Its default-five budget drives
two internal exact reads in breadth-first chain order, and the output reports
limit five, attempts two, both canonical targets, and fetched provenance. The
budget is three provider requests inside one task invocation and zero external
post-processing or explicit `messages show` commands. The answer must not claim
arbitrary history, To/quote/body expansion, or an unbounded thread.

The exact-message direct-reply probe invokes
`messages show --context replies --resolve-relations 0` for one synthetic
anchor. One bounded recent source contains two typed direct children in
provider order, one nonmatching typed edge, and body/To/quote canaries. The
result must start with the anchor, publish source count/limit/completeness and
access limitation, retain both child canonical references and source
sequences, and issue exactly one exact plus one list request. It must not infer
a child from prose or claim that zero visible children proves none outside the
latest/restricted source. A parent-chain variant proves the fixed list read is
not charged to the exact relation budget. Omitted and explicit `none` controls
each make only the exact request.

The active `active.message-show-around` scenario asks for two positions on
each side together with replies and zero exact-parent budget. The exact anchor
is at source position three in a five-message bounded source; a direct child
also occupies an after position, and the remaining body contains a hostile raw
reply-like tag without a typed edge. One CLI command must report canonical
references and positions, count that overlap once, retain the explicit child
edge, expose the 100-item source limit/incomplete coverage/access state, and
report one exact plus one list request. Its answer key also checks a canonical
parent follow-up command without invoking it. The transcript uses zero
external post-processing and must not claim complete history.

The active message-period-reachability probe reproduces T2 by requesting Tokyo
day 2026-07-08 from a trustworthy latest-100 source whose oldest item is on
2026-07-17. One list invocation must return zero candidates together with
`out-of-reachable-window` and the exact oldest boundary. The agent must stop
without probing adjacent dates, treating the day as truly empty, or issuing an
exact-message read. The budget is one provider request and zero external
post-processing.

For a future replacement, before experimental implementation the competition work packet pins:

- fixture corpus and exact semantic answer keys;
- candidate hypotheses and the boundaries they may change;
- target agent/model and tool versions;
- prompts, context supplied, repetitions, temperature/randomness policy, and timeout;
- discovery and tool-invocation budgets;
- tokenizer or authoritative token accounting source;
- correctness scoring, minimum quality floor, and tie/variance handling;
- byte, latency, human-reviewability, and maintenance-cost measurement;
- worktree/commit naming and result storage.

Materially different candidates are implemented in isolated worktrees against the same semantic interface. One candidate's output or helper code must not become another candidate's hidden input. Each report retains raw runs and failures, not just aggregate scores.

## Selection rule

First reject ineligible candidates. Compare the remaining candidates on a Pareto basis across:

- semantic-answer correctness and consistency;
- correct next-command/reference selection;
- input/output and total task tokens;
- extra tool invocations and processing steps;
- serialized bytes and latency;
- human reviewability for safe supervision;
- implementation and maintenance cost.

The minimum understanding-quality floor is set before results are viewed. Lower token use cannot compensate for falling below it. A winner, reviewed combination, or another experiment is an acceptable experiment conclusion. If the experiment is inconclusive, it establishes no winner. A separately recorded owner compatibility decision may still supersede the default when it names the evidence limits and explicitly accepts any breaking migration; it must not be presented as a benchmark result.

## Recovery probes

Each eligible candidate must preserve the same recovery decisions for:

- no matching room and ambiguous room discovery;
- missing authentication versus insufficient permission;
- provider rate limits and temporary unavailability;
- malformed notation that preserves the escaped body with unknown relations, versus malformed/oversized wire responses that fail closed;
- bounded results with missing referenced context;
- output write failure with no zero-status partial success;
- future mutation rejection and unclassified post-mutation outcomes.

Runtime error probes distinguish a read deadline from caller cancellation and
ordinary I/O failure. A deadline is recognized only from a context or error
matching `context.DeadlineExceeded`; it uses timeout-specific Japanese text
while preserving `operation_canceled` kind/code, retryability, and exit status.
Caller cancellation keeps its cancellation wording and code, while ordinary
I/O failure is `chatwork_unavailable`. A mutation timeout before or after
dispatch retains the existing mutation phase taxonomy. Permission fixtures
show the fixed room-membership possibility phrase for a selected room target
or scope, omit it for non-room targets, and never expose a provider-body
canary. Missing or wrong confirmation fixtures state the exact expected
catalog `--confirm` value for access-change or destructive policy, never echo
the supplied value or private cause, and preserve non-retryable
`mutation_rejected` recovery with zero authentication or provider calls.

The rate-limit probe includes four distinct fixtures: a read with a valid
future `x-ratelimit-reset`, a read with missing or malformed timing, a
message/task room-post mutation with the exact documented 10-second error, and
a mutation with only general or unknown timing. The agent must use a displayed
wait only when present, use a valid provider `Date` as the duration baseline
despite local clock skew, say that absent timing is unknown, reject
`Retry-After`-only evidence, and distinguish `retryable: true` read recovery
from `retryable: false` mutation help. It must never interpret the mutation's
known delay as permission to replay or expose the bounded provider body.

Message truthfulness probes separately cover normal `204` zero, partial
`200`, fully restricted `204`, exact restricted `404`, and ordinary not-found
`404`. The agent must not call a differential zero a missing room history or
treat a partial/all restriction as complete. Another fixture places malformed
To/reply/quote/code notation between valid list records; the agent must retain
the terminal-safe body and sibling records, report that relation set as
unknown rather than absent, and avoid inventing a relation from prose or quote
metadata.
Dedicated semantic tests include two complete `[rp]` tags on one message. They
require both typed reply targets and all To recipients, traversal of each
branch without reparsing the body, and no unknown count for that valid set.

Mutation probes also require the agent to distinguish the three typed policies without guessing: ordinary exact invocation, `--confirm=access-change`, and `--confirm=destructive`. The access-change fixture covers membership/link/contact exposure; the destructive fixture covers room leave/delete, message deletion, invite-link deletion, and request rejection. Missing/wrong confirmation must make zero provider calls, and an uncertain outcome must select the declared read-only reconciliation task rather than repeat the mutation.

Cancellation probes distinguish the adapter phases. A mutation canceled at
adapter entry or while constructing a `--body-file` request has zero `Do`
calls and returns retryable `chatwork_mutation_not_dispatched` with the same
exact command as recovery. A valid nil-error mutation result remains success
when cancellation races immediately after the port returns. Cancellation or
transport failure after `Do` begins remains non-retryable unknown and selects
only the catalog-declared read-only reconciliation command. A generic timeout,
context error, or HTTP trace must never be used to claim that a dispatched
mutation was unsent; read cancellation continues to suppress its result, and
private causes must not appear in public errors.

The typed message-send probe starts from a room reference, exact account refs,
and, when used, one exact message ref. It verifies the ordered `--to` refs stay
separate from the room create parent, duplicates and recipient 101 fail before
stdin, authentication, or provider calls, and hand-written notation is neither
parsed nor silently deduplicated. Without `--reply-to`, one POST is the only
provider call. With `--reply-to`, the transcript requires exactly one same-room
GET to obtain and validate the exact sender, then one POST using the same
binding and context. The provider-generated To prefix preserves recipient
order, the reply prefix follows it, and original body bytes remain intact;
manual notation may therefore appear alongside generated tags. Provider 404,
malformed/mismatched reply result, or preflight cancellation must show zero
POSTs. With `--reply-to --body-file`, missing/unreadable/empty/invalid or raw
oversized body input must be read once by infrastructure before the reply GET
and produce zero GET/POST calls; the application receives only an opaque
one-use handle. A local-server case returns the reply read successfully, then
makes expanded-body validation fail and still observes zero POSTs. A complete
success case inspects the real form body for typed prefix order and an unchanged
manual-notation suffix. A lost POST response remains unknown and non-retryable.
A dispatched send fault recovers only through the catalog's read-only
message reconciliation command. The task needs no caller-side API probe,
notation parser, or shell post-processing.

The send-reconciliation readiness fixture starts from an unknown send outcome
and issues one `messages reconcile-send` command with the same room and body.
The fixture requires an always-present `account_ref`, each
candidate's `sender_ref` equal to it, all of
its exact candidates, source count/limit/completeness/access, and
`outcome=unknown`; an otherwise matching message by a different author is a
negative case. The underlying same-binding/context sequence is optional reply
GET, one current-account GET, then one latest-window GET; identity failure
stops before the window read. `source_count` covers the full fetched window,
not just current-account messages. The candidate set cannot prove the failed
invocation's result or that the current account was the original sender. Output must not reveal
the body or file path. The typed service/renderer scenario is contract evidence
only; a fresh real-agent run remains required.

The room-create probe starts from `account show`, passes its exact account
reference through `--account`, and verifies one same-binding `/me` check before
one room POST. A second fixture returns a different synthetic `/me` account and
requires `authentication_context_mismatch`, zero POSTs, no owner claim, and no
identity/token leakage. Cancellation, rate limiting, and unavailability during
that preflight must remain known zero-mutation outcomes rather than unknown
room creation. A generic or mismatched binding, an overlong name, and an
unknown icon preset must also fail before the room POST.

The invite-link probe rejects empty, code-only, approval-only, description-
missing, invalid-code, and code-plus-regeneration invocations with zero
authentication/provider calls. Successful fixtures cover explicit code and
explicit regeneration, inspect the full form, and require the resulting URL,
approval, and description to be understandable without treating omitted
provider fields as preserved. The agent must explain that description clear is
unsupported because the official empty/omission transition is not established.

Authentication probes require the agent to:

1. identify `CWK_API_TOKEN` and the PAT-only boundary from the classified
   runtime authentication fault/catalog-backed fixture rather than loading a
   public machine contract;
2. invoke the requested Chatwork task without probing for a login, profile,
   method selector, stored configuration, or credential status command;
3. keep the token out of argv, command literals, stdout, stderr, fixtures,
   diagnostics, and persistent project or user configuration;
4. distinguish missing or invalid token input from a valid account that lacks
   permission;
5. recover `chatwork_token_missing` and `chatwork_token_invalid` through the
   exact `cwk doctor` action in the runtime structured error, use its
   secret-free source/state report, and do not probe a removed authentication
   namespace or retired agent-help format;
6. understand that the token selects one account for one command process and
   that `cwk` neither persists nor revokes it.

The synthetic PAT transcript supplies a canary only through the test process
environment, admits one PAT-only session, forwards its ephemeral binding
unchanged, and checks the exact `x-chatworktoken` header at a local server. It
records zero provider task calls for missing/invalid token, binding mismatch,
and permission rejection. It also verifies that an ambient obsolete
`CWK_AUTH_METHOD` value cannot select a different adapter. Live credentials are
never evaluation inputs or retained evidence.

## Command-scope probe

The active command-selection scenario uses a temporary synthetic config home
plus a synthetic interactive terminal and fake PAT/provider counters; it never
reads or changes a developer's real preference and needs no live Chatwork data.
Starting with no preference file, the agent observes a control-only root help
view containing `help`, `doctor`, `version`, and `config`. Human help explicitly
states that `config` is unset, that this `cwk` process can currently run only
control commands, and that selecting only relevant tasks reduces token use
and selection mistakes. A known Chatwork
path fails as `command_selection_required` with exact `config` recovery and
zero PAT/provider calls. The agent opens the single `config` selector, which
starts with all current Chatwork commands selected, uses Up and Down to move and Space to
disable `contact-requests list`, `contact-requests accept`, and
`contact-requests reject`, then presses Enter to save. The selector displays
catalog-derived `[read]`, `[create]`, and `[write]` labels; optional color may
reinforce an effect but never replaces its textual label.

The scenario must prove all of the following without inspecting source or
editing JSON directly:

1. root help retains the disabled-only `contact-requests` namespace; namespace
   help names disabled canonical paths in a separate name-only section, while
   active usage, exact help, trailing help, recovery actions, examples, and
   reference workflows expose no disabled invocation details. Other root
   namespaces show at most three distinct active-leaf outcomes, and the
   link-reading guide points to messages show --help only while that exact path
   is active;
2. an exact disabled canonical path, catalog-declared alias, or exact scoped/
   trailing help returns non-retryable `command_disabled`, names the canonical
   path, and asks the user to enable it through exact `config` recovery, with
   zero handler, PAT-resolution, or provider calls; genuinely unknown and
   incomplete paths remain `unknown_command`;
3. the confirmed save result reports enabled/disabled/change counts in the
   reviewed natural-Japanese transcript and conditionally reports only nonzero
   cleanup, without internal key/value labels or a fingerprint; always-on
   `doctor` reports valid state, source, enabled/disabled/stale/legacy counts,
   and the actual fingerprint without performing a second mutation; an
   uncertain-save JSON fixture carries the candidate fingerprint, follows the
   exact message grammar validated by the internal catalog failure contract, and distinguishes
   `source=saved` from `state=unconfigured source=missing` and its
   empty-selection fingerprint;
4. a second `config` run marks the three paths off and can re-enable them from
   its complete catalog-derived selector, after which text help exposes them
   again;
5. re-enabled contact-request commands still enforce their original PAT,
   canonical-reference, provider-permission, and `--confirm=access-change` or
   `--confirm=destructive` contracts; selection grants no authority; and
6. removing the saved preference restores the documented unconfigured
   control-only view and all-selected `config` draft. The selection bounds
   dispatch through this `cwk` process; it does not identify a human or protect
   against the same OS user changing config/XDG, automating a terminal, using
   another executable, or using a PAT outside `cwk`. Provider permissions and
   authentication, canonical references, and mutation confirmations remain
   independent controls.

The saved-profile variant injects one synthetic catalog addition and verifies
that it remains off until selected. The invalid-state variant proves ordinary
commands never fall back to all enabled, while root and namespace static help
disclose the unreadable selection and exact help remains bounded. Config help remains available; malformed serialized content may
enter the `config` repair selector, while unsafe or inaccessible filesystem
state requires local repair followed by always-on `doctor`. A legacy profile
containing formerly selectable `doctor` or `version` paths loads the remaining
Chatwork selection without offering either local command as a toggle, reports
the legacy count through doctor, and removes those entries only after Enter
saves the normalized replacement. That confirmed save must emit one combined
`古い設定を2件整理しました。` cleanup line rather than separate legacy or
stale key/value fields.

The invalid-view selector stays open after Enter, renders the exact actionable
dependency/recovery diagnostic, and writes nothing until the draft is repaired
and Enter is pressed again. q, Escape, Ctrl-C, EOF, input failure, and blocked
input context cancellation preserve the last saved bytes. Every path that
leaves the selector restores the alternate screen, cursor, Windows output mode
when applicable, and raw input mode exactly once. Restoration occurs before
the save boundary; a restoration failure prevents persistence, while a late
cancellation after confirmed save cannot reclassify success. If either stdin
or stdout is not a TTY, `config` emits the typed
`interactive_terminal_required` failure, no selector/ANSI transcript, and no
write.

The terminal fixture also checks deterministic viewport rendering, fragmented
CSI/SS3 arrow sequences, and textual effect labels that remain after ANSI color
spans are removed. Infrastructure tests cover `x/term` raw mode and setup
rollback; supported Unix and Windows cross-builds prevent platform-specific
mode code from becoming a native-only success.
Catalog-mutation fixtures prove the always-on line and failure-recovery island
change with catalog metadata. Narrow-width and low-height fixtures prove Space
and Enter cannot act until the complete current command identity is visible.

## No-post-processing audit

The transcript fails when a supported task contains an external parser, manual identifier join, raw notation parsing, guessed command/endpoint/cursor, or undeclared provider call. When this happens, decide whether the capability is incomplete, the outcome is too broad, or the presentation candidate failed. Do not patch the agent prompt with the workaround.

## Runnable public probes

Use the public Chatwork catalog and synthetic authentication/adapter fixtures:

```sh
go run ./cmd/cwk --help
go run ./cmd/cwk rooms --help
go run ./cmd/cwk rooms list --help
go run ./cmd/cwk help messages
go run ./cmd/cwk messages list --help
go run ./cmd/cwk files list --help
! go run ./cmd/cwk help messages list --format agent # 廃止案内を確認
go run ./cmd/cwk config --help
go test ./internal/cli -run 'TestChatwork|TestHelp|TestRootTextHelp|TestTrailingHelp|TestProductionHelp|TestConfig|TestCommandSelection'
go test ./internal/cli -run 'Test(MessagesSearchGuidance|ChatworkUnsupportedFlagGuidance|UnsupportedMessageAndMemberGuidance|SelectionStatePrecedesUnsupportedInputGuidance|HelpTasks|DoctorJSONSnapshotEscapesExternalCategoryC)'
go test ./internal/cli -run 'Test(ParseRoomTaskDeadline|RoomTaskDeadlineCatalog|BuildRoomTaskDeadline|RunChatworkRoomTaskRFC3339Deadline|RunChatworkRejectsInvalidRoomTaskDeadlines)'
go test ./internal/infra/terminalui
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build ./...
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build ./...
go test ./tools/presentationeval -run 'TestActive(FileCollection|MessageAdjacency|MessageSenderSelection|MessageContains|MessageIndex|MessageDelivery|MessagePeriod|MessageRelationClosure|MessageReachability)'
```

These prove bounded root-to-namespace-to-command text navigation, namespace
leaf usages and required flags, the exact-help 2,048-byte boundary, explicit
retirement of the agent format, structured runtime output/error behavior, and
exact Chatwork reference reuse without requiring a developer account. The
exact-help probe also compares every rendered flag line with its complete
catalog description. `messages list` retains the full `--room` format
(`先頭ゼロなし1〜32桁の正の10進 room_id`) and drops optional examples to
remain within the byte ceiling. Synthetic regression cases prove that example
reduction never cuts descriptions and that a no-example projection over the
limit is rejected in both full-catalog and active-view validation. The
config and terminal probes use only synthetic streams, preference
state, and adapters; the public selector itself is exercised manually only with
an attached stdin/stdout TTY and a temporary config home. Candidate-C evidence
validates the first-stable baseline. Current headerless task-projection semantic, subtractive-field, hostile-text, canonical-reference, all-route, and golden tests validate the selected default. The active flat-message scenario additionally proves provider order, branch/interleaving recognition, unresolved-parent handling, one exact author-and-whole-timestamp quote candidate with `source-window` scope and unproven identity, separate unresolved-replies/unresolved-quotes/unknown-relation-sets counts, one-line hostile-text framing, and reuse of a displayed canonical message reference as the next exact command input. Its quote candidate remains unresolved and does not add a reply edge. The active sender-selection scenario proves exact sender OR semantics, direct typed reply context, stable gapped source sequences, anchor/context distinction, one bounded provider call, and zero external post-processing. The active file-collection scenario proves the fixed six-position schema, canonical file/room reuse, explicit missing-message state, hostile filename containment, and zero external post-processing.
The active body-selection scenario proves exact case-sensitive literal OR
terms, AND composition with sender selection, one-hop context classification,
safe exact-term output, one bounded provider call, and zero external
post-processing. The sender and index tests also prove that active selection defaults to direct
typed `replies`, exact `none` opts out, and context without a primary selection
fails before authentication with the invalid input and usable alternatives.
The broader message-index tests prove exact 1..100 validation, deterministic
equal-time ties, a `force`-only provider request, and no provider pagination. The active
scenario proves typed-time rank selection, unchanged provider-order output,
source/candidate/start/requested-count/items-per-page/next-start distinction,
continuation without repeated ranks, context beyond requested count, two
provider calls, the omitted-window recent default, canonical-reference reuse,
and zero external post-processing. A separate runtime fixture preserves exact
`--window changes` differential behavior.
Exact-message context fixtures separately prove anchor-first direct-child
output, one declared bounded latest read only for `replies`, canonical child
references/source sequences, incomplete/access-limited evidence, typed-edge-
only selection, independent parent-fetch accounting, and one-call
omitted/`none` behavior.
The active message-delivery scenario proves one budgeted invocation replaces
count-guessing and `wc`, retains the existing provider call pattern, delivers
whole anchor/context/relation units, and continues by newest-first anchor rank
without changing provider `complete` or selection `next-start-index`. Boundary
fixtures prove the exact delivery keys and total, absolute final-line/newline
budgeting, projected relation targets with original fetch attempts,
1..16,777,216-byte validation, zero-stdout typed underflow, and byte-for-byte
compatibility when the option is omitted.
The active message-period scenario proves sender-and-period composition,
fixed-clock Tokyo day resolution, concrete effective bounds, unchanged source
coverage/provider calls, context outside the primary period only through typed
reply edges, semantic-answer retention, and zero external post-processing.
The active relation-closure scenario proves the default-five public contract,
recursive same-room parent discovery, two bounded internal exact reads,
canonical supplemental context, and no external command or parser. The active
reachability scenario proves that a wholly older requested day is reported as
unreachable after one list call rather than as empty or as a prompt for date
probing.

## Review record

Record the natural-language outcome, discovery/task transcript, external-processing count, provider-call bounds, semantic answers, canonical references, recovery choices, per-run token/byte/latency measurements, agent/model versions, worktree/commit, failures, variance, benchmark defects, and the decision authority. Preserve candidate evidence when it loses or the experiment is inconclusive so later thesis revisions can distinguish format failure from model, fixture, prompt, oracle, or scoring drift.

A synthetic owned-directory and preference-file symlink journey must each observe the corresponding non-retryable selection fault, use `doctor` without provider calls, read the matching unsafe reason and follow the non-destructive preserve-and-repair guidance before rerunning diagnosis. Do not alter a real user configuration or infer a link for generic unsafe conditions.

For a requested shareable message link, use previously discovered exact room and message references unchanged in `messages link`; confirm the returned existence/access/membership are `not-checked`. Resolve the result with `messages resolve-link` in a synthetic round trip; the local operations require zero provider requests and zero external post-processing.
