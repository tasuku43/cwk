# Work Goal: Release v0.5.1

- Status: Active
- Retention: temporary
- Retention reason: None
- Governing contract: `docs/05_public_repository.md`, `docs/06_release.md`
- Review/delete trigger: Remove after the clean Homebrew rollout and durable evidence.
- Owner: Main session
- Target: v0.5.1
- Related ADRs: `docs/decisions/0004-shared-homebrew-tap.md`

## Outcome

Deliver the reviewed fix for fresh Homebrew tap validation through the ordinary immutable release and Formula workflow.

## Non-goals

- Change the v0.5.0 tag or its published assets.
- Claim Linux Homebrew support or native Windows arm64 execution.

## Acceptance criteria

- [ ] Review the exact annotated tag notes and release revision.
- [ ] Run all four required gates and verify an isolated host archive on that revision.
- [ ] Publish the annotated tag through Actions and verify all six archives and checksums.
- [ ] Verify the generated Formula PR, merge and a fresh isolated Homebrew tap and install.
- [ ] Withdraw the old v0.4.0 GitHub Release only after the replacement rollout succeeds, retain its Git tag and record the Go proxy/cache limitation durably.
- [ ] Promote unique rollout evidence and remove temporary release packets.
