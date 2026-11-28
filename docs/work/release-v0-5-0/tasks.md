# Tasks

- [x] Fresh independent review of preparation and notes; addressed findings and obtained a new review.
- [x] Commit preparation; verified `77867c29fac882e03bb88eb22b1fa3631929e55f` with `task check`, `task security`, `task release:check`, and `task public:check`.
- [x] Built and extracted a macOS arm64 archive in an isolated location; version and contents matched the candidate commit.
- [x] Pushed the reviewed commit with an explicit lease and the annotated tag; Actions succeeded and all six release checksums matched.
- [ ] Formula PR 65 merged and an existing installation upgraded, but a clean Homebrew tap fails Linux-variant validation. Fix and verify the fresh-tap path in a successor release.
- [ ] Withdraw the v0.4.0 GitHub Release, retain its tag, and record the withdrawal and Go module/proxy cache limitation durably in `docs/06_release.md` before removing this packet.
- [ ] Promote rollout evidence and remove this temporary packet.
