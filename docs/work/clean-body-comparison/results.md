# Exploratory result: inconclusive

On 2026-11-17, the base was `8fb066e`; isolated candidate A was `72a597a` and candidate B was `f16e325`. Their worktrees were clean and unchanged during sequential measurement. The shared semantic fixture and the identical record oracle passed for both. Candidate emitter diffs and exact UTF-8 outputs are retained in `evidence/`. Candidate B is only an experimental test-local implementation; no public renderer was changed.

| Measure | Current A | Typed-body probe B |
| --- | ---: | ---: |
| Output bytes | 599 | 560 |
| Renderer time, one observation | 144,458 ns | 139,458 ns |
| Strict correct answers | 0/3 | 1/3 |
| Input tokens per run | 17,235 | 17,215 |
| Input tokens minus blank control | 196 | 176 |
| Agent tool calls | 0 | 0 |
| Agent elapsed ms | 12,138; 10,810; 12,132 | 12,976; 12,645; 17,468 |

The blank-control input was 17,039 tokens. Token counts are `turn.completed.usage` from `codex-cli 0.164.0` using `gpt-6-luna` at `max`; cached and output counts, raw responses, statuses and per-run timing are retained unmodified. The agent elapsed medians were 12,132 ms for A and 12,976 ms for B; three runs do not support a latency conclusion. The renderer timings are single noisy observations, not a latency comparison. The experiment's strict quality floor was not met by either candidate. The 39-byte and 20-input-token differences describe this fixture and control only; they are not general savings or a benchmark win.

Five of six candidate runs returned the displayed `account-ref:` label as part of at least one requested reference; B3 additionally included the unresolved `?` marker in the quoted author. One run returned both exact numeric references. Every run kept the code-only To from becoming a recipient and declined to prove the quote identity or the malformed relation. The prompt said to retain the displayed reference/value unchanged, while the expected key required only the numeric opaque reference; this can reasonably have encouraged copying display labels. The probe thus has a prompt/answer-key ambiguity as well as a genuine next-command reference-reuse risk. The protocol and key remain unchanged in the retained record; no post-hoc correction or rescoring is claimed.

This corpus has only two synthetic messages and lacks the comprehensive relationship, hostile-output, and recovery coverage required for a public presentation competition. Candidate B also omits the exact original body when semantic segments are known, which prevents workflows needing source fidelity. No public-output compatibility decision is justified by these results. Retain the current public projection. Notification classification remains unimplemented without authoritative event grammar; `messages resources` only provides a bounded typed file/task relation lookup and does not identify notification events.

## Audit details and deviations

Per-run correct fields were A1=9/11, B1=9/11, A2=9/11, B2=11/11, A3=9/11, B3=9/11. The two mismatches in each failed run are `recipient_ref` and `quote_author_ref`; the other nine fields match exactly. This is the original strict scoring, without stripping labels.

The test-local oracle checked the specified refs, relation labels and selected text fragments, but did **not** assert the ordinary `確認: ` text and searched quoted/new/code strings across the whole output instead of the first record. Both retained outputs visibly contain `確認: ` in the first record; nevertheless the oracle's pass alone does not prove ordinary-text preservation or record association. This is an experiment defect, not a basis for changing the frozen protocol or rerunning selected results.

The actual emitter command in each candidate worktree set `CWK_EXPERIMENT_OUTPUT` to its `/tmp/cwk-clean-body-evidence/a.txt` or `b.txt`, and ran `go test ./tools/presentationeval -run '^TestCleanBody(FixturePreservesSemanticAnswersAndUncertainty|Probe)$' -count=1 -v`; unlike the shorter command in the protocol, it also ran the shared fixture test in the same invocation. Both tests passed in each tree. The original emitter console transcript was not saved as a standalone file; the timing values above were transcribed from the observed tool output, and this is a reproducibility limitation. Agent argv was `codex exec --skip-git-repo-check --sandbox read-only -m gpt-6-luna -c 'model_reasoning_effort="max"' --json -`, with the exact pinned prompt plus `\n出力:\n` and candidate output on stdin; cwd was the same empty `/tmp/cwk-clean-body-agent-cwd` for every run. Executions used Go `go1.26.11 darwin/arm64` and `codex-cli 0.164.0`. The tool emitted warnings in retained stderr; they did not prevent the recorded responses.

Full commits: base `8fb066e3259a65595b3d7b5ad95969b6fbdd0c11`; A `72a597ab61c6f4cac8c096b28aa28f0206d93d80`; B `f16e3259ac74426b0fc2c732eac4708b62b3df7d`. Hashes below were independently computed **after** measurement from the preserved, unchanged artifacts, not recorded by the emitter during the run:

| Artifact | Bytes | SHA-256 |
| --- | ---: | --- |
| A output | 599 | `59569a118274b792b3d47f9ac06ba79e6d5c41fa0a285780cd98ed19a7849202` |
| B output | 560 | `26bc13238db000d6cd080571e1dc25ee3dbe1089b4bdfa586a0f0808ca2b2682` |
| A emitter | 1,755 | `bdc8c0aaff6d55c7ec76d27b1b8847b874fbadb9ca796a63f1144ddc2c85994c` |
| B emitter | 2,300 | `004e1b4b198a834f9a4ea89e16f6c17ec9e4a8b91019e6301fa9a8a373caf1c1` |
| Shared fixture source | 2,886 | `156292deb19fe01a39493a54a67e0ad84e330840be819e075ad1040032b6137f` |

The [JSONL hash manifest](evidence/jsonl-sha256.txt) was computed after measurement from the preserved raw events.
