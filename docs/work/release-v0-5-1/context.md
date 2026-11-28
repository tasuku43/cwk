# Context

The v0.5.0 Release and six checksummed archives were published successfully and an existing Homebrew installation upgraded. A fresh Homebrew 7.0.11 tap failed Linux-variant Formula validation. The v0.5.0 release packet records this failure and the tag-note heading cleanup discrepancy.

The reviewed fix `8c96c64` declares macOS support, selects the architecture-specific archive in a Formula that is readable on Linux, and adds separately simulated Linux read checks. It passed focused tests, `task check`, `task release:check`, and an isolated Homebrew 7 read/audit/install probe using v0.5.0 archives. The successor release must repeat verification on its exact tag commit and actual published Formula.

A Git tag created from Markdown notes must use `--cleanup=verbatim` so heading lines are not discarded. Verify the resulting annotation byte-for-byte against the reviewed notes before pushing it.
