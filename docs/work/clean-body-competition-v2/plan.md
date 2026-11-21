# Plan

This is the historical plan for a possible full comparison, not an active
instruction to construct a new runner. The limited source-preserving probe and
its decision are retained separately in `results.md`; future changes still
follow the governing contract.

## Candidate boundary

A is the unchanged current task projection. B retains every existing output byte and adds a separately framed, untrusted clean body for messages whose typed segmentation is complete; it retains the original body and all relations. B derives text only from ordered typed text, quote and code segments; it never parses source or output notation. Unknown segmentation does not produce a partial clean-body claim. Quote segments contribute their exact text; code segments contribute their entire typed text, including the literal `[code]` and `[/code]` wrappers. Copied tags inside either remain data rather than relations. Controls, ordering and exact source remain observable. B is experimental and must not replace or modify any shared typed fixture or answer key.

This comparison tests whether exposing a separate clean body improves agent understanding enough to justify its additional output. It does not assume byte or token savings: retaining both bodies can increase cost. If this alternative fails, do not use a source-losing alternative or silently change the corpus to create a winner.

## Before authoritative candidate implementation

Construct a single publishable versioned corpus from the existing fixtures, with independent answer keys. Complete and test all requirements in `docs/09_agent_readiness_validation.md`: explicit To plus reply in one message; quote source windows with zero, one and multiple candidates; resolved and out-of-window relations; ordering, duplicate behavior and non-monotonic and equal-time newest selection; all bounded-selection and optional byte/body-budget fields when used; source completeness, missing context, uncertainty and hostile input. Use existing tested task scenarios where possible rather than adding an evaluation framework. Pin the corpus source commit and hash. Score semantics, canonical refs and command arguments, not display labels or source byte length. Ensure record-specific checks assert normal text, quote text, literal code, source body and unknown state without searching across unrelated records.

Before building either candidate, freeze an exact Japanese task prompt and answer schema, including room discovery, bounded message selection, canonical follow-up reference, quote uncertainty, input trust and structured error recovery. The prompt must unambiguously request the exact decimal value accepted by the next command, without suggesting that an output field label or uncertainty marker is part of it. Independently review the corpus, answer key and protocol with a new read-only Luna max agent; fix and revalidate findings. If a governing fixture or task cannot be supplied, record that gap and do not call the comparison authoritative.

The separately pinned `exploratory.md` permits only an earlier, test-local no-tool probe of this same source-preserving idea after its own independent review. It cannot select or promote a public projection and does not satisfy this authoritative candidate gate.

## Candidate and measurement procedure

Make sequential isolated candidate worktrees from the same reviewed commit. Implement B only after the corpus and exact prompt are committed; A is unchanged. Candidate-specific test-local emitters may be added, but both must execute the same shared fixture and strict, record-local semantic oracle. Preserve candidate diffs and hashes. Run candidate tests and capture exact UTF-8 outputs one candidate at a time; then freeze both commits/trees before the first model call. Never edit either measured tree during evaluation. Keep the main worktree and unrelated user files untouched.

Pin the available `codex` version and `gpt-6-luna` at max effort, no user config, no shell, no apps, no web or provider access. Supply only synthetic help, output and structured errors from the frozen fixture. Run three fresh agents per candidate in alternating order, with an identical prompt and a bounded time per invocation. Validate model JSON strictly against the fixed key, reject unexpected tool calls, and retain raw JSONL, stderr after secret audit, exact outputs, bytes, token usage, agent/model version, tool calls, elapsed time, candidate commits and hashes. Sanitize the model and CLI environments; do not inherit unrelated secrets. Describe no-tool runs as answer-understanding probes rather than real end-to-end discovery transcripts. If the full governing agent journey cannot be observed, retain the results as exploratory only.

Quality and safety precede token cost: any invented relation, wrong canonical reference, lost source text, hidden uncertainty, external-text instruction followed, or missing boundedness is ineligible. Compare agent correctness, actual tool steps, input/output tokens, bytes and maintenance cost without claiming statistical significance from three runs. A winner or public migration requires the full governing comparison and an explicit compatibility decision; otherwise retain the current projection. Review the results with a new Luna max agent, fix any implementation or evidence defects without editing measured trees, run required gates, and commit this feedback unit.
