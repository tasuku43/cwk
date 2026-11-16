# Work Goal: Compare message body projections

- Status: Design
- Retention: evidence
- Retention reason: Preserve frozen experiment protocol, raw agent observations, and defects, including an inconclusive result; these are not recoverable from source history alone.
- Governing contract: docs/00_theses.md Axiom 4 and docs/09_agent_readiness_validation.md
- Review/delete trigger: Review after a successor comparison or presentation decision; delete only when raw evidence is no longer needed to evaluate that decision.
- Owner: Main session
- Target: Original feedback #7
- Related ADRs: None

## Outcome

Run a narrow exploratory comparison of current raw-body projection against a small typed-segment presentation on identical synthetic message facts, with pinned agents, answers, costs and limitations. This two-message corpus is not an authoritative replacement competition and cannot justify a public presentation change.

## Non-goals

- Infer notification event types, use private messages or call Chatwork.
- Change the public renderer or build a general evaluation framework.
- Run candidate implementations concurrently or edit the measured trees during evaluation.

## Acceptance criteria

- [ ] Freeze corpus, prompts, answer key, scoring, agents, accounting, repetitions and candidate boundaries before experimental code.
- [ ] Implement candidates sequentially in isolated worktrees from the same base; freeze commits and run identical semantic fixture tests.
- [ ] Run agents sequentially against fixed candidate outputs, retain raw results, costs and limitations, and record an honest decision.
- [ ] Independent Luna max reviews, focused tests and task check pass before the experiment decisions are committed.
