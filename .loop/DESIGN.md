# DESIGN: Phase 3 — Gram Block + Lehmer Adaptive 10k Certifier

## Architecture
- `pkg/gramblock`: Builds on `pkg/gram` (`GramPoint`, `IsGoodGramPoint`). Finds consecutive good Gram point intervals `[g_start, g_end]` (Gram blocks) and counts Gram law failures.
- `pkg/lehmer`: Builds on `pkg/zeta` and `pkg/root`. Provides `RefineBlock` (adaptive step-halving root isolation) and `FindClosestPairs` (scans consecutive gaps and samples `max|Z(t)|` inside each gap).
- `pkg/certify`: Combines `pkg/gramblock`, `pkg/lehmer`, `pkg/finder`, and `pkg/turing`. Partitions `[0, tMax]` into Gram blocks, dispatches blocks across a bounded worker pool, adaptively refines any block whose root count falls short, merges sorted unique zeros, certifies completeness with `turing.VerifyRange`, and extracts the tightest Lehmer pair.
