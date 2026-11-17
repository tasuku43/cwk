# 0006: Add Windows arm64 release artifacts

- Status: Accepted
- Supersedes in part: [0004](0004-shared-homebrew-tap.md), only its five-target matrix statement

## Context

The distribution feedback identifies Windows arm64 as a missing platform. A local cross-build succeeded, but no Windows arm64 execution was observed. Existing stable Releases were published with five archives and must remain recoverable through their original schema.

## Decision

Future Releases add a sixth `windows/arm64` archive. Both reproducibility passes, architecture checks, package and workflow matrix, checksum generation, publication and recovery verification enforce the new exact target set. The previously published stable tags `v0.1.0`, `v0.1.1`, `v0.2.0` through `v0.2.4`, `v0.3.2`, and `v0.4.0` retain their exact five-archive recovery schema; all other stable releases require six. For either schema the checksum entries must name each expected archive exactly once and all digests must verify. The Homebrew macOS Formula and App trust boundary are unchanged.

## Consequences

Future releases require one additional cross-build in each package pass and one extra checksum and uploaded asset. A cross-build and archive check do not prove runtime behavior on Windows arm64. No existing Release or artifact changes, and this decision does not itself publish a new Release.
