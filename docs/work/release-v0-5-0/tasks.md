# Tasks

- [x] Fresh independent review of preparation and notes; addressed findings and obtained a new review.
- [ ] Commit preparation; verify exact commit using `task check`, `task security`, `task release:check`, and `task public:check`.
- [ ] Build and install a host archive in an isolated location; verify version and contents.
- [ ] Record the remote main object ID and push with an explicit `--force-with-lease=refs/heads/main:<confirmed-oid>`, then push the annotated tag; observe Actions and verify the release assets and checksums.
- [ ] Verify Homebrew Formula PR and clean install.
- [ ] Withdraw the v0.4.0 GitHub Release, retain its tag, and record the withdrawal and Go module/proxy cache limitation durably in `docs/06_release.md` before removing this packet.
- [ ] Promote rollout evidence and remove this temporary packet.
