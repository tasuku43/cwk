# Plan

1. Review this packet and exact annotated tag notes, keeping the product surface small.
2. Commit the release preparation, then validate that exact revision with all four required gates and an isolated host archive installation.
3. Check the remote main and version are unchanged; record its exact object ID and push reviewed history with `--force-with-lease=refs/heads/main:<confirmed-oid>`, create and push the annotated tag, then observe Release Actions and artifacts.
4. Verify the Formula PR, its merger and a clean Homebrew installation before recording rollout. Withdraw the old GitHub Release only after the replacement succeeds; retain its Git tag.
5. Promote unique rollout evidence as appropriate and remove this temporary packet.
