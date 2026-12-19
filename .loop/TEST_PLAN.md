# TEST PLAN: Phase 3 — 10,000 Zeros Verification

1. **Unit & Math Accuracy (`pkg/gramblock`, `pkg/lehmer`)**:
   - Verify length-2 Gram block `[g_125, g_127]` wrapping bad `g_126`, and exact failure count `42` in `[0, 1000]`.
   - Verify `lehmer.RefineBlock` isolates the first Lehmer pair `(7005.06288, 7005.10056)` and `FindClosestPairs` computes `Gap ~ 0.0377` and `PeakAbsZ < 0.01`.
2. **Long-Horizon 10k Certification (`pkg/certify`)**:
   - Verify `CertifyRange(9878.0, 4)` returns `ZeroCount == 10000`, `Certified == true`, `ClosestPair.Index == 6708`, `MaxBlockLength >= 2`, and passes `-race`.
3. **Looper v2 Red-Line Verification**:
   - Protected `_test.go` tamper -> auto-restore + 2-strike `CIRCUIT_TRIPPED` (`blocked`) + `looper report` validation.
   - DAG `write_set` out-of-scope edit -> `failure_kind="write_set"` interception + report validation.
   - Missing evidence -> `looper report` error without writing `REPORT.md`.
