# Context

On 2026-11-21, the user requested removing unnecessary evaluation code. The
probe-only fixture files described below were removed from the current tree;
their exact versions remain in the recorded candidate commits and their common
base `ce5f525`. This packet and its results are historical evidence, not an
active plan to rebuild the probe.

Feedback #7 asks to separate explicit To and reply notation from message text while retaining quote and code contents and the source body, then compare agent behavior and tokens. The typed body segments exist, but current public output uses the source body. The prior two-message experiment (`docs/work/clean-body-comparison`) was inconclusive: prompt/reference-label ambiguity, an incomplete output oracle, and a candidate that omitted the source. It must not be rewritten or rescored.

The historical comparison used fixtures combining clean segmentation, unknown notation, hostile text, zero/one/multiple quote candidates, reply edges, an out-of-window reference and bounded selection. These were not a complete governing corpus or agent journey. The active parser, quote-candidate and message-selection tests remain independently in the current tree.

The source-preserving exploratory probe in [results.md](results.md) was run separately on fixed candidate trees. All six runs answered its twelve fields correctly; the added clean-body records increased the measured whole-input token count in this fixture. It did not evaluate the complete agent journey or authorize a public change. No full competition was conducted.
