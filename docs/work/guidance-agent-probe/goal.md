# Work Goal: Compare guidance using safe synthetic tasks

- Status: Design
- Retention: evidence
- Retention reason: Retain frozen prompts, raw agent events, observed tool use and limitations for an explicitly inconclusive proxy comparison.
- Governing contract: docs/00_theses.md and docs/09_agent_readiness_validation.md
- Review/delete trigger: Revisit when the actual current guidance and a representative end-to-end task fixture are available; remove if the retained raw probe no longer informs that assessment.
- Owner: Main session
- Target: Post-v0.4.0 feedback historical-guidance-proxy / proxy-omitted comparison
- Related ADRs: None

## Outcome

Record limited actual-agent observations against one fixed cwk build, with and without an injected synthetic reconstruction of historical guidance described in the supplied feedback. Exact current user-specific guidance was not available locally; never label the proxy as the user's actual current settings.

## Non-goals

- Read or write real Chatwork data, send a message, perform a live provider request, modify the user's settings, or claim representative productivity or token savings.
- Build a general evaluation platform, modify the measured tree during runs, or use these results to change a public presentation contract.

## Acceptance criteria

- [ ] Pin the source commit, prompts, profile, model, safety controls, repetitions, answer key and measurements before agent runs.
- [ ] Build the production CLI at that commit and run synthetic tasks sequentially using only allowed local help and link resolution; record failures and attempted unsafe commands.
- [ ] Distinguish a reconstructed historical guidance proxy from real current user settings and record that context reading and sending are planned rather than executed.
- [ ] Fresh Luna max reviews, relevant gates, raw evidence and a separate commit.
