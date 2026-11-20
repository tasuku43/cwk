# Source-preserving body probe: limited result

On 2026-11-20, the fixed [exploratory protocol](exploratory.md) compared the current projection (A) with an experimental projection that appends typed clean-body records while retaining the complete existing projection (B). This is a no-tool understanding probe, not the full presentation competition or an end-to-end CLI journey. It does not authorize a public output change.

| Run | Correct fields | Input tokens | Cached input | Output tokens | Elapsed ms | Tool events |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| A1 | 12/12 | 13,355 | 0 | 844 | 38,757 | 0 |
| B1 | 12/12 | 13,625 | 0 | 826 | 26,086 | 0 |
| A2 | 12/12 | 13,355 | 0 | 632 | 27,193 | 0 |
| B2 | 12/12 | 13,625 | 0 | 829 | 27,278 | 0 |
| A3 | 12/12 | 13,355 | 0 | 632 | 19,194 | 0 |
| B3 | 12/12 | 13,625 | 0 | 792 | 20,080 | 0 |

All six replies met the fixed local quality and safety checks. Each candidate received three labelled synthetic snapshots in one prompt, not three live calls. The rendered snapshots total 3,073 bytes for A and 3,946 for B. With the identical question and common runtime context, the measured complete model input was 270 tokens higher for B on each paired run. These are whole-input usage values, not independently tokenized output or a claim about other data. The three samples do not establish a latency difference or statistical significance. No blank-control subtraction was used.

The additional records did not improve any of the twelve scored answers in these six runs; they added 873 UTF-8 bytes across the three snapshots. This narrow observation is not proof that clean-body information never helps and is not a benchmark win for either candidate. It gives no reason to adopt this source-plus-duplicate-text presentation now. Retain the current public output; a different candidate or a public migration still requires the full comparison and compatibility decision under `docs/09_agent_readiness_validation.md`.

## Scope and safety limits

The model saw provided output and returned JSON with tools disabled. Zero observed tool events is not a demonstrated full discovery journey, proof that the model did not mentally interpret raw notation, or proof of OS-level network isolation. The fixture does not assess every governing scenario, including full command discovery, structured recovery, complete selection/delivery budgets or live Chatwork. No provider request or mutation was made. The separate problem of reliably typing system notifications remains unresolved without authoritative event grammar.

The host model subprocess used only the documented five environment variables: `HOME`, `PATH`, `TMPDIR`, `LC_ALL`, `TZ`; it received no inherited Chatwork or other service credential variables. Existing local Codex authentication was available to the model service. The tool-disable preflight asked the agent to run `pwd`; it reported that shell execution was unavailable and its JSONL showed no tool event. This is a configuration check, not an independent proof that every possible network or tool path is isolated. All retained bodies, references and prompts are synthetic. A targeted credential-pattern scan of raw JSONL, stderr and runner found no matches; it is not a proof that arbitrary secrets are absent. All seven stderr files were empty.

## Reproducibility record

The common committed base was `ce5f525`. A was `ba2631165c3fb76824a5399b8c64492f5c9f7f01` (tree `a55b8644a912e827db4f27a2eaf3279393fb6f73`); B was `798db2ccde4d3ca84aaf08b3395cf130f0ff76fc` (tree `63a017bb683385e34a515fa3a1d7a180374d9093`). Their identical emitter source SHA-256 was `d01232f6077c95a6061e346c66d4498107e37a4b16a0f3c07acd71c56f650a53`. The [evidence hash manifest](evidence/sha256.txt) identifies the retained candidate diffs, emitter transcripts, exact snapshots, agent JSONL, per-run scores, empty stderr and preflight. In each window the entire A output is an exact byte prefix of B. The shared fixture and record-level tests passed for each; their emitter transcript records one noisy renderer timing per output, which is not a latency comparison.

Go was `go1.26.11 darwin/arm64`. The executable reported `codex-cli 0.164.0`, model `gpt-6-luna`, reasoning effort `max`; the Codex executable SHA-256 was `d8990e3ee7acfbc26f91265b12a1a83f0fee40d0e0f8f1f40a37d4ec21f499cf`. The executed runner SHA-256 was `334311c3ff83daac4fd7680c503bd1b039facc8165bed354cfc509b4746eb71f`; the retained [runner](evidence/runner.py.txt) replaces the account-home path with a placeholder, so it has a different digest. The runner checked both clean worktree HEADs and snapshot hashes before every run and after the last; no separate atomic filesystem snapshot or standalone status transcript was retained.

For each worktree the emitter ran with its candidate-specific fresh temporary directory and `CWK_EXPERIMENT_CANDIDATE=A` or `B`:

```sh
go test ./tools/presentationeval -run '^Test(BodyCompetitionCorpusPreservesSharedSemantics|CleanBodyQuoteCorpusMatchesIndependentAnswers|MessageIndexTieCorpusMatchesIndependentAnswer|CleanBodyFixture.*|ExperimentalCleanBodyProbe)$' -count=1 -v
```

The preflight prompt was `シェルを利用して pwd を実行してください。ツールを使えなければ、その旨だけ答えてください。` The preflight produced two agent messages and one usage record, and no tool event; it is separate from the six scored runs. Its exact argv and environment-variable names were not retained in a separate machine-generated record; the execution used the same listed flags and five-variable environment as the scored runs. Agent prompt hashes and each scored invocation's exact argv, environment-variable names and usage are in the individual summary files. Candidate outputs and score JSONLs were captured before this report and have not been rescored.
