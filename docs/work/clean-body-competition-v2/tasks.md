# Tasks

These are historical planning items. The limited probe is complete, its tested
alternative was not selected, and the probe-only fixtures have been removed.
Unchecked items do not request a new implementation or runner.

- [x] Identify the source-preserving alternative and retain the prior failed experiment unchanged.
- [ ] Complete the versioned shared corpus and independent answer keys.
- [ ] Freeze exact agent prompt, scoring and execution budgets; obtain a fresh read-only review before candidate implementation.
- [ ] Prepare and freeze candidate trees sequentially; validate identical semantic facts and record-local source retention.
- [ ] Run agents sequentially on frozen trees and record raw results, costs, defects and a conservative decision.
- [ ] Obtain a new independent review, fix any findings, run gates and commit.
- [x] Review and freeze the explicitly limited source-preserving exploratory probe in `exploratory.md` before implementing its candidates; keep its evidence separate from the full competition.
- [x] Run the limited probe on fixed candidate trees, record raw results and retain the current public projection.
- [x] Review the limited probe evidence with a fresh read-only Luna max agent, fix findings and rerun the required gate before committing its report.
