# Context

The latest public GitHub Release and Homebrew Formula are v0.4.0. The local main history was rewritten at the owner's request and differs from the published main; a backup branch retains the pre-rewrite history. The old v0.4.0 tag must remain unchanged because Go module proxies and checksum databases may retain it. Withdrawing the GitHub Release does not retract copies or cached Go modules.

The test-account scheduled read-only smoke succeeded on the published default branch; it is distinct from verification of the release commit. Real-agent observations and their limitations are recorded in `docs/09_agent_readiness_validation.md`. Provider notification-shaped text can be imitated, so candidates remain unverified. There is no current cwk-specific user guidance to compare as a settings-present condition.

The release adds Windows arm64 archives, but native Windows arm64 execution has not been observed. Binaries are not signed or notarized. The unrelated untracked brand concepts are outside the release commit and must be preserved.
