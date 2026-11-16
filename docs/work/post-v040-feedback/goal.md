# Work Goal: Resolve remaining feedback after v0.4.0

- Status: Active
- Retention: temporary
- Retention reason: None
- Governing contract: `docs/00_theses.md` through `docs/04_harness.md`, and `docs/07_authentication.md` through `docs/09_agent_readiness_validation.md` for external tasks
- Review/delete trigger: Promote durable decisions and remove after remaining work is complete
- Owner: Main session
- Target: Outstanding items in the original cwk feedback
- Related ADRs: None

## Outcome

Resolve the remaining observable problems from the feedback in a sequence of small, independently reviewed and tested changes. Keep uncertain provider facts explicitly uncertain.

## Non-goals

- Publish another release, change external accounts, or automatically resend mutations.
- Build a new evaluation platform or claim a single exploratory run is a comparative result.
- Infer system event kinds or successful delivery without sufficient evidence.

## Acceptance criteria

- [ ] Each selected issue has a clear outcome, compatible contract and proportionate tests.
- [ ] The main session implements one unit at a time; each unit gets a fresh read-only Luna max review, fixes and verification before its own commit.
- [ ] Where a fact cannot be established, preserve an explicit limitation and document the evidence rather than presenting an inference as fact.
- [ ] Run `task check` for changes; run other required gates where applicable and distinguish intermediate checks from final validation.
- [ ] Measure actual agent tasks using fixed source and synthetic data; record prompts, observed calls, result quality and limits without changing code during a run.
