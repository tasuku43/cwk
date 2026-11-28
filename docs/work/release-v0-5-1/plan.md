# Plan

1. Review notes and packet; commit the candidate and fix its exact SHA as the sole tag target without amending that commit.
2. On that exact revision, before modifying the packet, run `task check`, `task security`, `task release:check`, `task public:check`, and an isolated host archive installation. Then record the SHA and results in the work record without changing the tag target.
3. Confirm the remote main and tag state, push the reviewed commits normally, create an annotated tag using `--cleanup=verbatim`, verify its exact notes and push it.
4. Observe Actions, independently verify all published archive digests and Formula PR, and test a fresh Homebrew tap and installation in isolation.
5. After rollout, withdraw the v0.4.0 GitHub Release as requested, preserve its Git tag, document the module-cache limit, and remove temporary packets.
