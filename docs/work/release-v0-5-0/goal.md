# Work Goal: Release v0.5.0

- Status: Active
- Retention: temporary
- Retention reason: None
- Governing contract: `docs/05_public_repository.md`, `docs/06_release.md`
- Review/delete trigger: Remove after release and Homebrew rollout evidence are recorded.
- Owner: Main session
- Target: v0.5.0
- Related ADRs: `docs/decisions/0004-shared-homebrew-tap.md`, `docs/decisions/0006-windows-arm64-release.md`

## Outcome

Deliver the reviewed post-v0.4.0 feedback changes through the normal stable release and Homebrew workflow, with compatibility changes and provider limitations visible.

## Why now

The published v0.4.0 predates the task, message, discovery and distribution improvements. A new minor version signals changed pre-1.0 output contracts. The user requested a fresh version rather than reusing v0.4.0 and authorized withdrawing the old GitHub Release after feedback work.

## Non-goals

- Reuse or move the published v0.4.0 Git tag or claim provider notification identity from message text.
- Claim native Windows arm64 execution, notarization or signing without evidence.

## Acceptance criteria

- [ ] Review the exact release commit and annotated notes, and run all four required gates on it.
- [ ] Verify an isolated host archive installation and version before tagging.
- [ ] Push the reviewed main history using a lease, then publish the new annotated tag through Actions.
- [ ] Check the six archives, checksums, workflow, Formula PR and clean Homebrew installation.
- [ ] Withdraw the old v0.4.0 GitHub Release only after the replacement is working; preserve its Git tag and document the Go module cache limitation.
- [ ] Remove this temporary packet after recording rollout evidence.

## Governing documents

- Thesis: `docs/00_theses.md`
- Product and security: `docs/01_product_contract.md`, `docs/03_security_model.md`
- Publication: `docs/05_public_repository.md`, `docs/06_release.md`

## Completion definition

The new release and Homebrew rollout are verified, the previous GitHub Release is withdrawn as requested, and the temporary packet is removed after durable evidence is recorded.
