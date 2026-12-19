# SPEC: Phase 3 — 黎曼猜想前 10,000 零点认证与 Lehmer 对检测

## 1. Context & Goal
- Problem: Phase 1/2 已完成前 1,000 个非平凡零点认证，但固定步长扫描在更大高度面临紧邻零点对（如 #6709/#6710 首个 Lehmer 对，间距 ~0.0377）漏检风险，且缺少格拉姆块（Gram Block）统计与自适应细分能力。
- Goal: 实现 `pkg/gramblock`、`pkg/lehmer`、`pkg/certify` 三个模块，在 `[0, 9878.0]` 区间内并发自适应扫描并严格通过图灵方法认证全部 10,000 个非平凡零点，同时检出首个 Lehmer 紧邻零点对。

## 2. Requirements (EARS)
- REQ-01: WHEN calling `gramblock.PartitionBlocks(nMin, nMax)`, THE SYSTEM SHALL partition `[g_nMin, g_nMax]` into consecutive Gram blocks bounded by good Gram points and count Gram law failures accurately (42 failures in `0..1000`, first failure at `g_126`).
- REQ-02: WHEN calling `lehmer.RefineBlock(lo, hi, expectedZeros, tol)`, THE SYSTEM SHALL adaptively subdivide `[lo, hi]` until all `expectedZeros` sign-change roots are isolated (including close Lehmer pairs with gap < 0.04) and refined to `tol`.
- REQ-03: WHEN calling `lehmer.FindClosestPairs(zeros, topK)`, THE SYSTEM SHALL return the `topK` tightest consecutive zero pairs ordered by gap ascending with `PeakAbsZ = max|Z(t)|` on `(Lower, Upper)`.
- REQ-04: WHEN calling `certify.CertifyRange(9878.0, workers)`, THE SYSTEM SHALL concurrently scan Gram blocks, certify exact zero count 10,000 via `turing.VerifyRange`, verify the 10,000th zero `~9877.782654`, and report the Lehmer pair near `7005.0629 / 7005.1006` without data races.

## 3. Acceptance Criteria (BDD)
| ID | Scenario | Given | When | Then |
| :--- | :--- | :--- | :--- | :--- |
| AC-01 | Gram block partition | `nMin=124, nMax=128` | `PartitionBlocks(124, 128)` | Contains length-2 block `[125, 127]` wrapping bad `g_126` |
| AC-02 | Lehmer adaptive refine | `[7004.5, 7005.6]` | `RefineBlock` with expected zeros | Isolates both `7005.06288` and `7005.10056` |
| AC-03 | 10,000 zero certification | `tMax=9878.0, workers=4` | `CertifyRange(9878.0, 4)` | `Certified=true`, `ZeroCount=10000`, `ClosestPair.Index=6708`, `-race` clean |
