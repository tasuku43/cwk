# Work Goal: Compare a source-preserving clean-body projection

- Status: Historical evidence; tested alternative not selected
- Retention: evidence
- Retention reason: Preserve the fixed comparison, raw agent observations and any benchmark defects that cannot be recovered from Git history.
- Governing contract: docs/00_theses.md Axioms 3–5 and docs/09_agent_readiness_validation.md
- Review/delete trigger: Revisit after a later presentation decision; delete only when the evidence is no longer needed to understand that decision.
- Owner: Main session
- Target: Original feedback #7
- Related ADRs: None

## Outcome

The outcome and unchecked criteria below describe the earlier proposed full
competition. The user requested removing unnecessary evaluation code; the
completed limited probe did not justify its tested alternative, and this packet
is retained as evidence rather than an active plan to build another runner.
Any future output replacement still follows the governing contract.

Compare the current message output with an alternative that adds typed clean-body text while preserving the exact source body and all existing relation facts. Record actual agent quality, exact reference use, trust behavior, tokens and costs using fixed synthetic data. Decide whether the alternative merits any public change; a failed or inconclusive comparison retains current output.

## Non-goals

- No provider I/O, private data, notification inference, mutation, release, or concurrent implementation.
- Do not build a general-purpose rendering or evaluation framework.
- Do not claim a benchmark winner or change the public contract if the complete governing comparison or quality floor is unmet.

## Acceptance criteria

- [ ] The fixture, exact prompts, scoring, candidates and budgets are fixed and reviewed before candidate code or measurements.
- [ ] Candidates use identical typed fixtures and semantics; preserve exact source bodies, source order, references, coverage and untrusted-data boundaries.
- [ ] Actual agents run sequentially against frozen candidate trees; raw outputs, usage, failures and limitations are retained.
- [ ] Reviews, focused tests and `task check` pass; the decision honestly distinguishes exploratory findings from authoritative evidence.
