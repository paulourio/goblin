# `goblin` vs. Python (`PuLP + COIN-OR CBC`) Benchmark Report

## 1. Experimental Setup and Provenance

```bash
go run ./cmd/goblin-bench -check-docs
```

<!-- BEGIN GENERATED:HOST_HARDWARE_BULLET -->
- **CPU**: `13th Gen Intel(R) Core(TM) i9-13900K` (`x86_64`, 30 online logical CPUs exposed by `lscpu`, avx2).
<!-- END GENERATED:HOST_HARDWARE_BULLET -->
- **Default pure-Go backend**: default `go build` (`BackendGo`, scalar kernels). All headline `goblin (Go)` timings use that build.
- **Experimental SIMD build**: `GOEXPERIMENT=simd`, which dispatches AVX2 kernels for slices of length 32 or more; see section 4.
- **Optional C++ backend**: `gb.WithCBC()` (`BackendCBC`, built with `-tags cbc`), driving in-process COIN-OR CBC/CLP (`c1c171ec`) through `cgo`.
- **Python baseline**: Python + `PuLP` + `COIN-OR CBC` (`c1c171ec`, `threads=1`, `ratioGap=1e-6`, `allowableGap=1e-6`) subprocess. Its solve time includes MPS writing, process spawn, and `.sol` parsing.
- **Synthetic corpus and public validation**: 31 synthetic LP and MILP families across 3 tiers (`testdata/corpus/*.json` and `testdata/corpus/trials/*.jsonl`; 11 distinct randomized trial instances per family for Tiers 1-2 and 5 for Tier 3, 293 instances in total), measured in warm state, complemented by 20 held-out public Netlib LP and MIPLIB 3.0 MILP instances solved to optimality plus a 25-node dual-bound check on `coinor_capplan1` with cuts and heuristics disabled (`WithCuts(false)`, `WithHeuristics(false)`, `WithMaxNodes(25)`, `public_benchmarks_test.go`).

<!-- BEGIN GENERATED:PROVENANCE -->
- **Unified telemetry source**: fingerprint `904ada1695d7ca9a` (working tree on top of commit `d1524f77c96050181a8dd8ad250486f5041d7c61`), Go toolchains default `go1.27.3-X:nodwarf5` and SIMD `go1.27.3-X:simd`, Linux kernel `6.18.64-gentoo-r1-x86_64`; the documentation gate rejects any telemetry file whose commit, fingerprint, toolchain SIMD mode, or kernel differs.
- **CPU affinity**: goblin `8`; Python + CBC `8`; Python + SciPy `8`.
- **Python MILP reference**: PuLP `4.2.0`, `CBC devel (git:c1c171ec)` (`cbc`, SHA-256 `0be2af228dd0056d`, `ratioGap=1e-6`, `allowableGap=1e-6`).
- **Python LSAP reference**: SciPy `1.18.1` (`scipy.optimize.linear_sum_assignment`, C++ `rectangular_lsap`), NumPy `2.5.4`.
- **CBC subprocess spawn floor**: 6.67 ms median on a 1-variable MILP and 6.41 ms median on a 1-variable LP (measured separately for provenance; summary tables report unadjusted wall times and paired ratios without floor subtraction).
- **goblin `WithCBC()` backend**: COIN-OR CBC/CLP `devel` (commit `c1c171ec`, vendored in `third_party/Cbc` and built with `-O3 -DNDEBUG`), linked in-process through `cgo` when built with `-tags cbc` (`gb.WithCBC()`). Both Python `PuLP + CBC` and in-process `BackendCBC` run the same `c1c171ec` solver stack at matching `1e-6` relative and absolute MIP gap tolerances; untouched default settings map `MaxCutPasses` to `passC = 30` on `BackendCBC`, neither backend caps nodes by default, and both honor explicit `WithMaxNodes` and `WithMaxCutPasses` overrides.
<!-- END GENERATED:PROVENANCE -->

## 2. Aggregate Workload Tier Summary

Tier 1 micro-models are dominated by Python subprocess spawn overhead, and the planted-gap MAD family is constructed so that root heuristics close the gap without branching; the bold row isolates solver-dominated Tier 2 and Tier 3 non-planted MILPs across paired trial instances.

<!-- BEGIN GENERATED:TIER_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `Py / Go` GeoMean [Clustered 95% CI] | Pooled Trial `Py / Go` | Equal-Family `Go / CBC` | `Go` Trial (Med) Sum (ms) | `CBC` Trial (Med) Sum (ms) | `Py` Trial (Med) Sum (ms) | Per-Instance `Py / Go` Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Canonical micro-models (`N <= 26`, spawn-dominated) | 10 (110) | **348.00x** [151.47x-799.51x] | 348.00x | 0.05x | 10.1 (0.8) | 149.4 (14.0) | 1117.9 (104.8) | 561.61x [23.53x-1702.55x] |
| Tier 2: Target p90 MILPs (`30 <= N <= 84`) | 13 (143) | **18.96x** [11.67x-30.79x] | 18.96x | 0.19x | 550.6 (36.0) | 1712.5 (152.7) | 4410.1 (427.8) | 24.77x [1.36x-127.85x] |
| Tier 3: Large tail MILPs (`145 <= N <= 4036`) | 8 (40) | **9.56x** [4.64x-19.72x] | 9.56x | 0.27x | 909.4 (170.3) | 2611.9 (534.2) | 6521.2 (1115.0) | 9.28x [1.11x-56.20x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **12.23x** [7.34x-20.40x] | 13.44x | 0.22x | 1124.8 (156.2) | 2925.5 (383.5) | 6929.8 (1010.8) | 12.85x [1.36x-127.85x] |
| Tier 3 non-MAD MILPs | 4 (20) | **7.34x** [1.31x-40.96x] | 7.34x | 0.30x | 583.2 (121.1) | 1270.7 (235.7) | 2876.0 (615.1) | 5.39x [1.42x-56.20x] |
| Planted-gap MAD family (zero root LP gap by design) | 8 (64) | **24.13x** [11.92x-48.82x] | 30.90x | 0.19x | 337.2 (50.2) | 1411.1 (304.5) | 4109.9 (542.0) | 34.31x [1.11x-150.57x] |
| Random-weight MAD (negative controls) | 3 (33) | **16.44x** [0.78x-345.10x] | 16.44x | 0.19x | 322.1 (21.1) | 968.9 (96.5) | 2293.4 (252.9) | 15.93x [1.36x-119.19x] |
| All non-planted families (Tiers 1-3) | 23 (229) | **48.69x** [20.54x-115.44x] | 59.38x | 0.12x | 1132.9 (156.9) | 3062.7 (396.4) | 7939.4 (1105.6) | 43.24x [1.36x-1702.55x] |
| All 31 synthetic corpus families | 31 (293) | **40.62x** [21.11x-78.18x] | 51.48x | 0.14x | 1470.1 (207.1) | 4473.8 (700.9) | 12049.2 (1647.6) | 35.84x [1.11x-1702.55x] |
<!-- END GENERATED:TIER_SUMMARY_TABLE -->

### 2.1 Pure-Go vs. In-Process C++ CBC Aggregate Summary

Comparing `BackendGo` directly against in-process `BackendCBC` removes Python MPS formatting and subprocess spawn overhead across the same five workload subsets:

<!-- BEGIN GENERATED:CBC_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `BackendCBC / BackendGo` Total [Clustered 95% CI] | Equal-Family `BackendCBC / BackendGo` Solve [Clustered 95% CI] | `BackendGo` Trial (Med) Sum (ms) | `BackendCBC` Trial (Med) Sum (ms) | Per-Instance `CBC / Go` Total Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Micro-models (`N <= 26`) | 10 (110) | **18.78x** [8.14x-43.35x] | **39.26x** [12.25x-125.82x] | 10.1 (0.8) | 149.4 (14.0) | 15.71x [2.64x-127.85x] |
| Tier 2: Medium MILPs (`30 <= N <= 84`) | 13 (143) | **5.36x** [3.97x-7.22x] | **6.03x** [4.22x-8.62x] | 550.6 (36.0) | 1712.5 (152.7) | 5.63x [0.57x-33.45x] |
| Tier 3: Large MILPs (`145 <= N <= 4036`) | 8 (40) | **3.66x** [2.12x-6.34x] | **4.08x** [2.23x-7.46x] | 909.4 (170.3) | 2611.9 (534.2) | 3.85x [0.40x-12.05x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **4.51x** [3.10x-6.54x] | **4.77x** [3.17x-7.18x] | 1124.8 (156.2) | 2925.5 (383.5) | 5.09x [0.57x-33.45x] |
| All 31 synthetic families | 31 (293) | **7.28x** [4.98x-10.65x] | **9.98x** [5.94x-16.78x] | 1470.1 (207.1) | 4473.8 (700.9) | 6.62x [0.40x-127.85x] |
<!-- END GENERATED:CBC_SUMMARY_TABLE -->

## 3. End-to-End Pipeline Comparison (`JSON -> Solution`)

Pipeline stages measured per instance (median across randomized trials after warmup, plus paired per-trial speedup range):
1. **Prep (`t_parse + t_build` vs. `t_parse + t_compile`)**: JSON unmarshaling and PuLP model construction in Python (MPS writing `t_format` is recorded separately and timed inside `t_solve`) vs. streaming `FromPuLPJSONBytes` plus `Model.Compile()` matrix assembly in Go.
2. **Solve (`t_solve`)**: CBC subprocess execution and `.sol` parsing (Python) vs. in-memory `gb.SolveCompiled` (Go).
3. **Total (`t_total`)**: Complete end-to-end latency from raw JSON bytes to verified primal solution.

The Parity column is computed by `bench.CheckParity`: canonical and per-trial statuses and objectives across all 293 instances for `scalar`, `simd`, and `cbc` must match CBC within a relative tolerance of 1e-5, and `ValidateTelemetryAgainstCorpus` rejects the telemetry otherwise.

<!-- BEGIN GENERATED:FULL_PIPELINE_TABLE -->
| Problem ID | Vars | Rows | Paired `Py / Go` [Min-Max] | GoTotal Med (ms) | PyTotal Med (ms) | GoSolve Med (ms) | PySolve Med (ms) | GoPrep (ms) | PyPrep (ms) | Parity |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `t1_std_lp` | 3 | 3 | **696.8x** [511.8x-972.3x] | 0.01 | 6.72 | 0.00 | 6.66 | 0.005 | 0.055 | `OK` |
| `t1_std_lp_max` | 3 | 3 | **908.9x** [592.5x-1136.6x] | 0.01 | 6.41 | 0.00 | 6.35 | 0.004 | 0.052 | `OK` |
| `t1_std_mip` | 3 | 3 | **1015.7x** [867.7x-1289.3x] | 0.01 | 8.53 | 0.00 | 8.46 | 0.004 | 0.073 | `OK` |
| `t1_mip_float_obj` | 3 | 3 | **789.0x** [555.9x-1018.0x] | 0.01 | 7.77 | 0.00 | 7.71 | 0.005 | 0.061 | `OK` |
| `t1_whiskas` | 6 | 5 | **468.5x** [368.9x-604.3x] | 0.02 | 6.70 | 0.01 | 6.63 | 0.007 | 0.079 | `OK` |
| `t1_furniture` | 2 | 3 | **217.2x** [72.5x-603.5x] | 0.03 | 7.73 | 0.02 | 7.68 | 0.006 | 0.047 | `OK` |
| `t1_knapsack_12` | 12 | 3 | **94.2x** [45.6x-249.1x] | 0.13 | 10.14 | 0.11 | 10.03 | 0.011 | 0.105 | `OK` |
| `t1_infeasible_mip` | 2 | 1 | **1189.6x** [699.9x-1702.5x] | 0.01 | 6.24 | 0.00 | 6.21 | 0.005 | 0.038 | `OK` |
| `t1_mad_g2_i4` | 26 | 34 | **67.5x** [23.5x-150.6x] | 0.10 | 9.95 | 0.06 | 9.74 | 0.036 | 0.222 | `OK` |
| `t1_mad_rand_g2_i4` | 26 | 34 | **66.7x** [41.8x-119.2x] | 0.49 | 34.58 | 0.46 | 34.33 | 0.028 | 0.246 | `OK` |
| `t2_mkp_30` | 30 | 6 | **9.8x** [5.2x-13.9x] | 2.64 | 28.38 | 2.62 | 28.20 | 0.022 | 0.185 | `OK` |
| `t2_mkp_50` | 50 | 8 | **5.1x** [2.5x-29.9x] | 5.18 | 17.14 | 5.14 | 16.87 | 0.032 | 0.275 | `OK` |
| `t2_cflp_36` | 36 | 11 | **44.1x** [18.6x-121.0x] | 0.25 | 10.09 | 0.23 | 9.89 | 0.025 | 0.178 | `OK` |
| `t2_cflp_49` | 49 | 13 | **30.1x** [18.3x-76.3x] | 0.42 | 10.91 | 0.36 | 10.69 | 0.050 | 0.217 | `OK` |
| `t2_gap_45` | 45 | 13 | **19.7x** [4.4x-69.7x] | 0.90 | 15.33 | 0.87 | 15.10 | 0.023 | 0.216 | `OK` |
| `t2_lotsizing_48` | 48 | 32 | **12.1x** [4.9x-31.6x] | 3.61 | 69.30 | 3.57 | 69.03 | 0.029 | 0.270 | `OK` |
| `t2_binpack_44` | 44 | 14 | **12.0x** [4.4x-21.9x] | 1.24 | 14.97 | 1.19 | 14.69 | 0.036 | 0.224 | `OK` |
| `t2_setcover_50` | 50 | 20 | **46.1x** [6.1x-127.8x] | 0.24 | 11.25 | 0.17 | 10.91 | 0.039 | 0.300 | `OK` |
| `t2_mad_g2_i8` | 34 | 38 | **53.8x** [50.8x-60.9x] | 0.18 | 9.78 | 0.14 | 9.49 | 0.042 | 0.279 | `OK` |
| `t2_mad_g3_i9` | 54 | 54 | **41.0x** [34.6x-48.2x] | 0.25 | 10.32 | 0.16 | 9.88 | 0.092 | 0.421 | `OK` |
| `t2_mad_g4_i12` | 84 | 72 | **31.9x** [28.6x-34.7x] | 0.38 | 12.02 | 0.30 | 11.38 | 0.077 | 0.643 | `OK` |
| `t2_mad_rand_g2_i8` | 34 | 38 | **9.7x** [3.6x-26.7x] | 3.32 | 49.07 | 3.22 | 48.75 | 0.042 | 0.328 | `OK` |
| `t2_mad_rand_g3_i9` | 54 | 54 | **6.9x** [1.4x-28.8x] | 17.34 | 169.27 | 17.28 | 168.79 | 0.063 | 0.476 | `OK` |
| `t3_mkp_200` | 200 | 8 | **4.3x** [3.2x-5.6x] | 23.58 | 117.57 | 23.50 | 116.93 | 0.093 | 0.644 | `OK` |
| `t3_cflp_300` | 300 | 34 | **30.3x** [7.9x-56.2x] | 6.52 | 254.65 | 6.34 | 253.67 | 0.180 | 0.966 | `OK` |
| `t3_lotsizing_504` | 504 | 336 | **2.5x** [1.4x-4.3x] | 82.85 | 159.78 | 82.63 | 157.81 | 0.237 | 1.952 | `OK` |
| `t3_sched_1000` | 1000 | 100 | **8.9x** [4.1x-14.9x] | 8.11 | 83.08 | 7.77 | 79.95 | 0.332 | 2.955 | `OK` |
| `t3_mad_g5_i20` | 145 | 95 | **24.9x** [20.5x-34.5x] | 0.77 | 19.23 | 0.51 | 18.08 | 0.279 | 1.084 | `OK` |
| `t3_mad_g6_i30` | 234 | 120 | **16.3x** [6.5x-23.7x] | 1.06 | 19.94 | 0.82 | 18.10 | 0.229 | 1.833 | `OK` |
| `t3_mad_g10_i100` | 1090 | 250 | **5.8x** [1.1x-14.6x] | 9.13 | 65.47 | 7.62 | 56.22 | 1.289 | 9.020 | `OK` |
| `t3_mad_g4_i1000` | 4036 | 1060 | **10.2x** [4.6x-24.8x] | 38.32 | 395.27 | 31.36 | 356.99 | 4.802 | 38.675 | `OK` |
<!-- END GENERATED:FULL_PIPELINE_TABLE -->

## 4. Scalar vs. `GOEXPERIMENT=simd` Build

Ratios are geometric means of per-trial `scalar / SIMD` solve times over the same instances, with 95% t-intervals on the log ratios. "Reachable" is a necessary condition only: the AVX2 `Dot64`/`Axpy64`/`Scale64` paths need a slice of length at least 32, which requires `n + m >= 32`.

<!-- BEGIN GENERATED:SIMD_SUMMARY -->
- **Negative controls** (`n + m < 32`, no AVX2 kernel can run): 2 of 8 have a 95% interval excluding 1. Observed shifts on these micro-models reflect binary code layout and run-to-run variance under `GOEXPERIMENT=simd`, not vector execution.
- **Instances where AVX2 can run**: 6 faster, 2 slower, 15 with no detectable effect, out of 23.
<!-- END GENERATED:SIMD_SUMMARY -->

<!-- BEGIN GENERATED:SIMD_EFFECT_TABLE -->
| Problem ID | `n + m` | AVX2 `Dot64`/`Axpy64` reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `t1_std_lp` | 6 | no (control) | identical source | 0.90x [0.77x-1.05x] | 0.004 | 0.005 | 11 |
| `t1_std_lp_max` | 6 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.82x [0.73x-0.92x] | 0.003 | 0.004 | 11 |
| `t1_std_mip` | 6 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.75x [0.62x-0.91x] | 0.005 | 0.006 | 11 |
| `t1_mip_float_obj` | 6 | no (control) | identical source | 0.91x [0.80x-1.03x] | 0.004 | 0.005 | 11 |
| `t1_whiskas` | 11 | no (control) | identical source | 0.97x [0.90x-1.04x] | 0.006 | 0.007 | 11 |
| `t1_furniture` | 5 | no (control) | identical source | 1.06x [0.96x-1.17x] | 0.018 | 0.016 | 11 |
| `t1_knapsack_12` | 15 | no (control) | identical source | 1.03x [0.99x-1.06x] | 0.114 | 0.107 | 11 |
| `t1_infeasible_mip` | 3 | no (control) | identical source | 1.02x [0.96x-1.10x] | 0.000 | 0.000 | 11 |
| `t1_mad_g2_i4` | 60 | possible | no detectable effect | 1.52x [0.84x-2.75x] | 0.060 | 0.050 | 11 |
| `t1_mad_rand_g2_i4` | 60 | possible | SIMD slower | 0.85x [0.83x-0.88x] | 0.458 | 0.536 | 11 |
| `t2_mkp_30` | 36 | possible | no detectable effect | 1.03x [0.95x-1.11x] | 2.622 | 2.429 | 11 |
| `t2_mkp_50` | 58 | possible | no detectable effect | 0.99x [0.95x-1.02x] | 5.143 | 5.320 | 11 |
| `t2_cflp_36` | 47 | possible | SIMD faster | 1.10x [1.01x-1.19x] | 0.233 | 0.163 | 11 |
| `t2_cflp_49` | 62 | possible | no detectable effect | 0.88x [0.66x-1.18x] | 0.357 | 0.351 | 11 |
| `t2_gap_45` | 58 | possible | no detectable effect | 0.98x [0.92x-1.04x] | 0.873 | 0.875 | 11 |
| `t2_lotsizing_48` | 80 | possible | no detectable effect | 0.98x [0.96x-1.00x] | 3.572 | 3.590 | 11 |
| `t2_binpack_44` | 58 | possible | no detectable effect | 0.98x [0.91x-1.06x] | 1.194 | 1.028 | 11 |
| `t2_setcover_50` | 70 | possible | SIMD faster | 1.04x [1.00x-1.09x] | 0.172 | 0.175 | 11 |
| `t2_mad_g2_i8` | 72 | possible | SIMD slower | 0.82x [0.76x-0.89x] | 0.137 | 0.169 | 11 |
| `t2_mad_g3_i9` | 108 | possible | SIMD faster | 1.17x [1.10x-1.25x] | 0.159 | 0.128 | 11 |
| `t2_mad_g4_i12` | 156 | possible | no detectable effect | 0.94x [0.87x-1.01x] | 0.300 | 0.309 | 11 |
| `t2_mad_rand_g2_i8` | 72 | possible | no detectable effect | 1.00x [0.99x-1.01x] | 3.215 | 3.245 | 11 |
| `t2_mad_rand_g3_i9` | 108 | possible | no detectable effect | 1.00x [0.98x-1.02x] | 17.277 | 18.600 | 11 |
| `t3_mkp_200` | 208 | possible | SIMD faster | 1.04x [1.02x-1.05x] | 23.500 | 22.358 | 5 |
| `t3_cflp_300` | 334 | possible | no detectable effect | 1.06x [0.90x-1.25x] | 6.343 | 6.310 | 5 |
| `t3_lotsizing_504` | 840 | possible | SIMD faster | 1.02x [1.01x-1.03x] | 82.627 | 81.234 | 5 |
| `t3_sched_1000` | 1100 | possible | no detectable effect | 0.98x [0.92x-1.04x] | 7.768 | 7.775 | 5 |
| `t3_mad_g5_i20` | 240 | possible | no detectable effect | 1.13x [0.98x-1.30x] | 0.506 | 0.449 | 5 |
| `t3_mad_g6_i30` | 354 | possible | no detectable effect | 1.15x [0.88x-1.49x] | 0.821 | 0.829 | 5 |
| `t3_mad_g10_i100` | 1340 | possible | no detectable effect | 0.99x [0.96x-1.02x] | 7.616 | 7.941 | 5 |
| `t3_mad_g4_i1000` | 5096 | possible | SIMD faster | 1.09x [1.06x-1.11x] | 31.362 | 28.279 | 5 |
<!-- END GENERATED:SIMD_EFFECT_TABLE -->

## 5. Solver-Core Checkpoint Progression (default pure-Go backend)

Progression across checkpoints on pre-compiled `CompiledProblem` instances:
- **CP2/3 (Root LP)**: Revised Dual and Two-Phase Primal Simplex.
- **CP4 (Base B&B)**: Branch-and-Bound with pseudocost/strong branching (`Presolve=off, Cuts=off, Heuristics=off`).
- **CP5 (+Presolve)**: Savelsbergh bound tightening, GCD reduction, and node propagation (`Presolve=on, Cuts=off, Heuristics=off`).
- **CP6 (+Cuts)**: GMI, lifted 0-1 knapsack covers, flow/VUB and $(l, S)$ cuts, single-row and multi-row MIR cuts, and globally valid in-tree cuts (`Presolve=on, Cuts=on, Heuristics=off`).
- **CP7 (Full `goblin`)**: Full Branch-and-Cut with Propagated Rounding, Root Sub-MIP, and Fractional Diving (`Presolve=on, Cuts=on, Heuristics=on`).

<!-- BEGIN GENERATED:FULL_CHECKPOINT_TABLE -->
| Problem ID | CP7 Full (ms / nodes / cuts) | CP6 +Cuts (ms / nodes / cuts) | CP5 +Presolve (ms / nodes) | CP4 Base (ms / nodes) | Root LP (ms) | Trial 0 Obj | Root LP Obj |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `t1_std_lp` | **0.00** (1 / 0) | 0.00 (1 / 0) | 0.00 (1) | 0.00 (1) | 0.002 | 54.00 | 54.00 |
| `t1_std_lp_max` | **0.00** (1 / 0) | 0.00 (1 / 0) | 0.00 (1) | 0.00 (1) | 0.002 | 80.00 | 80.00 |
| `t1_std_mip` | **0.00** (1 / 0) | 0.00 (1 / 0) | 0.00 (1) | 0.01 (3) | 0.002 | 64.00 | 58.00 |
| `t1_mip_float_obj` | **0.00** (1 / 0) | 0.00 (1 / 0) | 0.00 (1) | 0.01 (3) | 0.002 | 64.95 | 58.90 |
| `t1_whiskas` | **0.01** (1 / 0) | 0.01 (1 / 0) | 0.01 (1) | 0.01 (1) | 0.004 | 0.52 | 0.52 |
| `t1_furniture` | **0.02** (1 / 0) | 0.01 (1 / 0) | 0.02 (1) | 0.01 (1) | 0.003 | 1075.00 | 1075.00 |
| `t1_knapsack_12` | **0.11** (1 / 8) | 0.12 (2 / 8) | 0.17 (18) | 0.26 (35) | 0.009 | 513.24 | 578.65 |
| `t1_infeasible_mip` | **0.00** (0 / 0) | 0.00 (0 / 0) | 0.00 (0) | 0.00 (0) | 0.001 | 0.00 | 1.50 |
| `t1_mad_g2_i4` | **0.06** (1 / 0) | 0.04 (1 / 0) | 0.06 (1) | 0.54 (4) | 0.085 | 2400.00 | 2400.00 |
| `t1_mad_rand_g2_i4` | **0.46** (2 / 0) | 0.59 (12 / 0) | 0.58 (12) | 0.83 (109) | 0.110 | 4601.00 | 4257.00 |
| `t2_mkp_30` | **2.62** (5 / 9) | 3.30 (40 / 9) | 1.20 (51) | 1.10 (61) | 0.030 | 1917.24 | 1966.92 |
| `t2_mkp_50` | **5.14** (1 / 4) | 15.18 (2 / 4) | 5.88 (118) | 5.37 (111) | 0.044 | 2620.01 | 2648.37 |
| `t2_cflp_36` | **0.23** (1 / 2) | 0.28 (3 / 2) | 0.19 (7) | 0.22 (7) | 0.029 | 801.17 | 781.97 |
| `t2_cflp_49` | **0.36** (1 / 10) | 0.63 (4 / 10) | 0.34 (9) | 0.30 (9) | 0.035 | 909.02 | 827.30 |
| `t2_gap_45` | **0.87** (1 / 9) | 0.44 (1 / 9) | 2.66 (41) | 2.14 (60) | 0.028 | 195.18 | 178.04 |
| `t2_lotsizing_48` | **3.57** (2 / 37) | 7.25 (25 / 37) | 3.37 (162) | 3.73 (199) | 0.062 | 2245.81 | 2052.34 |
| `t2_binpack_44` | **1.19** (2 / 6) | 1.66 (5 / 6) | 9.52 (772) | 29.90 (1941) | 0.030 | 30.32 | 29.30 |
| `t2_setcover_50` | **0.17** (1 / 6) | 0.38 (2 / 6) | 0.68 (6) | 0.65 (6) | 0.033 | 58.10 | 56.84 |
| `t2_mad_g2_i8` | **0.14** (1 / 0) | 0.88 (8 / 0) | 0.77 (8) | 0.76 (9) | 0.109 | 2400.00 | 2400.00 |
| `t2_mad_g3_i9` | **0.16** (1 / 0) | 0.13 (2 / 0) | 0.13 (2) | 2.89 (13) | 0.262 | 4800.00 | 4800.00 |
| `t2_mad_g4_i12` | **0.30** (1 / 0) | 3.58 (22 / 0) | 4.55 (22) | 5.63 (23) | 0.367 | 8000.00 | 8000.00 |
| `t2_mad_rand_g2_i8` | **3.22** (43 / 0) | 4.19 (112 / 0) | 3.12 (112) | 3.91 (45) | 0.161 | 5975.00 | 5894.00 |
| `t2_mad_rand_g3_i9` | **17.28** (196 / 0) | 33.23 (188 / 0) | 32.95 (188) | 86.81 (682) | 0.291 | 7720.00 | 6060.00 |
| `t3_mkp_200` | **23.50** (250 / 14) | 111.34 (1135 / 16) | 230.88 (5000, `NodeLimit`) | 212.18 (5000, `NodeLimit`) | 0.136 | 12906.80 | 12955.46 |
| `t3_cflp_300` | **6.34** (1 / 28) | 19.70 (54 / 34) | 9.40 (116) | 9.52 (118) | 0.191 | 2187.30 | 2081.53 |
| `t3_lotsizing_504` | **82.63** (2 / 206) | 121.11 (376 / 206) | 250.09 (2754, `TimeLimit`) | 250.03 (2845, `TimeLimit`) | 0.750 | 13120.44 | 10518.99 |
| `t3_sched_1000` | **7.77** (31 / 55) | 28.22 (87 / 53) | 250.05 (1686, `TimeLimit`) | 250.02 (1709, `TimeLimit`) | 0.240 | 46818.28 | 46971.09 |
| `t3_mad_g5_i20` | **0.51** (1 / 0) | 3.22 (17 / 0) | 2.83 (17) | 0.52 (1) | 0.667 | 12000.00 | 12000.00 |
| `t3_mad_g6_i30` | **0.82** (1 / 0) | 9.95 (58 / 0) | 8.44 (58) | 14.44 (74) | 1.635 | 16800.00 | 16800.00 |
| `t3_mad_g10_i100` | **7.62** (2 / 0) | 22.80 (25 / 0) | 20.91 (25) | 250.40 (153, `TimeLimit`) | 2.705 | 88000.00 | 88000.00 |
| `t3_mad_g4_i1000` | **31.36** (1 / 0) | 33.29 (2 / 0) | 34.16 (2) | 250.03 (9, `TimeLimit`) | 59.948 | 208000.00 | 208000.00 |
<!-- END GENERATED:FULL_CHECKPOINT_TABLE -->

## 6. Linear Sum Assignment (`goblin/assign` vs. `scipy.optimize.linear_sum_assignment`)

The 22-family synthetic Linear Sum Assignment corpus (`testdata/assign_corpus/manifest.json`; 11 randomized trials per family for Tiers 1-2 and 5 for Tier 3, 200 instances in total) compares pure-Go `assign.LinearSumFlat` against SciPy's C++ `rectangular_lsap` extension in warm state on bit-identical `float64` cost matrices, timing `linear_sum_assignment` without post-solve NumPy array gather overhead.

### 6.1 Aggregate LSAP Tier Summary

<!-- BEGIN GENERATED:ASSIGN_TIER_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `SciPy Solve / goblin` GeoMean [Clustered 95% CI] | Pooled Trial `SciPy Solve / goblin` | Equal-Family `SciPy Total / goblin` | `goblin` Solve Trial (Med) Sum (ms) | SciPy Solve Trial (Med) Sum (ms) | Per-Instance `SciPy Solve / goblin` Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Micro/Small (`N <= 32`) | 6 (66) | **1.55x** [1.15x-2.09x] | 1.55x | 4.94x | 0.222 (0.0192) | 0.325 (0.0289) | 1.53x [0.69x-16.40x] |
| Tier 2: Medium / Target p90 (`64 <= N <= 256`) | 9 (99) | **2.89x** [1.80x-4.63x] | 2.89x | 2.70x | 9.821 (0.820) | 32.848 (2.974) | 2.49x [1.00x-16.06x] |
| Tier 3: Large Tail (`500 <= N <= 2000`) | 7 (35) | **2.77x** [1.79x-4.29x] | 2.77x | 3.58x | 248.250 (47.742) | 1018.457 (202.301) | 2.40x [1.40x-6.13x] |
| Square families ($m = n$) | 16 (146) | **2.73x** [2.01x-3.70x] | 2.67x | 3.67x | 253.299 (47.688) | 1040.627 (203.325) | 2.29x [0.70x-16.40x] |
| Rectangular families ($m \neq n$, wide and tall) | 6 (54) | **1.73x** [1.24x-2.40x] | 1.62x | 3.03x | 4.994 (0.893) | 11.003 (1.978) | 1.86x [0.69x-2.60x] |
| Degenerate / structured (ties, rank-1, geometric, sparse) | 7 (65) | **2.23x** [1.11x-4.48x] | 2.37x | 2.68x | 36.810 (6.432) | 65.761 (11.037) | 1.83x [0.70x-16.06x] |
| **All 22 synthetic LSAP families** | 22 (200) | **2.41x** [1.89x-3.07x] | 2.34x | 3.49x | 258.293 (48.581) | 1051.629 (205.304) | 2.03x [0.69x-16.40x] |
<!-- END GENERATED:ASSIGN_TIER_SUMMARY_TABLE -->

### 6.2 Full 22-Family LSAP Pipeline Comparison

<!-- BEGIN GENERATED:ASSIGN_PIPELINE_TABLE -->
| Problem ID | Shape ($m \times n$) | Family | Paired `SciPy Solve / goblin` | GoSolve Med (ms) | SciPySolve Med (ms) | GoTotal Med (ms) | SciPyTotal Med (ms) | Go Solve Mean $\pm$ SD (ms) | SciPy Solve Mean $\pm$ SD (ms) | Trial 0 Obj | Parity |
| :--- | :---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `a1_canon_4x4` | $4 \times 4$ | `canonical` | **2.53x** | 0.0005 | 0.0010 | 0.0006 | 0.0126 | $0.0005 \pm 0.0001$ | $0.0015 \pm 0.0013$ | 275.00 | `OK` |
| `a1_unif_10x10` | $10 \times 10$ | `uniform` | **1.49x** | 0.0017 | 0.0024 | 0.0019 | 0.0103 | $0.0016 \pm 0.0004$ | $0.0024 \pm 0.0005$ | 18107.93 | `OK` |
| `a1_ties_20x20` | $20 \times 20$ | `integer_ties` | **1.62x** | 0.0035 | 0.0062 | 0.0045 | 0.0155 | $0.0038 \pm 0.0011$ | $0.0061 \pm 0.0016$ | 4.00 | `OK` |
| `a1_wide_16x32` | $16 \times 32$ | `wide` | **1.15x** | 0.0035 | 0.0039 | 0.0044 | 0.0143 | $0.0035 \pm 0.0010$ | $0.0040 \pm 0.0008$ | 5044.66 | `OK` |
| `a1_tall_32x16` | $32 \times 16$ | `tall` | **1.19x** | 0.0037 | 0.0044 | 0.0047 | 0.0154 | $0.0038 \pm 0.0008$ | $0.0045 \pm 0.0008$ | 2840.65 | `OK` |
| `a1_sparse_24x24` | $24 \times 24$ | `sparse` | **1.66x** | 0.0063 | 0.0110 | 0.0113 | 0.0326 | $0.0070 \pm 0.0030$ | $0.0111 \pm 0.0025$ | 2261.00 | `OK` |
| `a2_unif_64x64` | $64 \times 64$ | `uniform` | **2.56x** | 0.0284 | 0.0700 | 0.0416 | 0.0954 | $0.0275 \pm 0.0071$ | $0.0688 \pm 0.0105$ | 16825.55 | `OK` |
| `a2_unif_100x100` | $100 \times 100$ | `uniform` | **3.17x** | 0.0562 | 0.175 | 0.0871 | 0.224 | $0.0556 \pm 0.0061$ | $0.177 \pm 0.0282$ | 15794.03 | `OK` |
| `a2_ties_100x100` | $100 \times 100$ | `integer_ties` | **1.93x** | 0.0480 | 0.0937 | 0.0882 | 0.141 | $0.0507 \pm 0.0141$ | $0.0964 \pm 0.0142$ | 1.00 | `OK` |
| `a2_geom_100x100` | $100 \times 100$ | `geometric` | **1.64x** | 0.141 | 0.219 | 0.166 | 0.271 | $0.149 \pm 0.0460$ | $0.239 \pm 0.0492$ | 610058.93 | `OK` |
| `a2_rank1_100x100` | $100 \times 100$ | `rank1` | **12.26x** | 0.0611 | 0.686 | 0.0806 | 0.761 | $0.0569 \pm 0.0091$ | $0.690 \pm 0.0214$ | 20173201.47 | `OK` |
| `a2_wide_80x200` | $80 \times 200$ | `wide` | **1.91x** | 0.0357 | 0.0694 | 0.0643 | 0.143 | $0.0381 \pm 0.0103$ | $0.0715 \pm 0.0079$ | 3410.92 | `OK` |
| `a2_tall_200x80` | $200 \times 80$ | `tall` | **1.91x** | 0.0410 | 0.0791 | 0.0659 | 0.155 | $0.0427 \pm 0.0091$ | $0.0807 \pm 0.0090$ | 4329.48 | `OK` |
| `a2_max_128x128` | $128 \times 128$ | `maximize` | **3.48x** | 0.0814 | 0.289 | 0.105 | 0.369 | $0.0837 \pm 0.0122$ | $0.290 \pm 0.0308$ | 1233885.41 | `OK` |
| `a2_unif_256x256` | $256 \times 256$ | `uniform` | **3.49x** | 0.327 | 1.291 | 0.453 | 1.707 | $0.389 \pm 0.191$ | $1.273 \pm 0.124$ | 14858.73 | `OK` |
| `a3_unif_500x500` | $500 \times 500$ | `uniform` | **4.10x** | 1.234 | 5.250 | 1.611 | 8.058 | $1.311 \pm 0.193$ | $5.342 \pm 0.384$ | 16720.22 | `OK` |
| `a3_ties_500x500` | $500 \times 500$ | `integer_ties` | **1.62x** | 0.912 | 1.492 | 1.493 | 4.132 | $0.924 \pm 0.0868$ | $1.495 \pm 0.0535$ | 0.00 | `OK` |
| `a3_geom_500x500` | $500 \times 500$ | `geometric` | **1.63x** | 5.260 | 8.528 | 5.467 | 10.379 | $5.851 \pm 2.186$ | $9.364 \pm 2.821$ | 1396753.69 | `OK` |
| `a3_wide_250x1000` | $250 \times 1000$ | `wide` | **2.39x** | 0.372 | 0.838 | 0.756 | 3.773 | $0.360 \pm 0.0364$ | $0.859 \pm 0.0597$ | 2515.07 | `OK` |
| `a3_tall_1000x250` | $1000 \times 250$ | `tall` | **2.22x** | 0.438 | 0.983 | 0.840 | 3.769 | $0.445 \pm 0.0189$ | $0.988 \pm 0.0275$ | 2394.37 | `OK` |
| `a3_unif_1000x1000` | $1000 \times 1000$ | `uniform` | **4.83x** | 6.049 | 28.780 | 7.804 | 38.254 | $6.054 \pm 0.535$ | $29.227 \pm 2.301$ | 16203.23 | `OK` |
| `a3_unif_2000x2000` | $2000 \times 2000$ | `uniform` | **4.53x** | 33.477 | 156.429 | 44.849 | 199.941 | $34.706 \pm 4.237$ | $156.416 \pm 10.588$ | 16450.52 | `OK` |
<!-- END GENERATED:ASSIGN_PIPELINE_TABLE -->

### 6.3 LSAP Scalar vs. `GOEXPERIMENT=simd` (`AllAbsLE64`, `MinReducedSkip64`, `InitReducedRow64`, and `Min2ReducedRow64`)

<!-- BEGIN GENERATED:ASSIGN_SIMD_SUMMARY -->
- **Negative controls** (`max(rows, cols) < 32` with no `>= 8x8` tall transpose and either fused square `Minimize` non-sparse path or `rows * cols < 32`, so no AVX2 kernel runs): 0 of 3 have a 95% interval excluding 1.
- **Instances where AVX2 kernels run** (`max(rows, cols) >= 32`, tall `rows > cols` with `>= 8x8`, or fallback `AllAbsLE64`/`ValidateAndNegate64` at `rows * cols >= 32`): 18 faster, 0 slower, 1 with no detectable effect, out of 19.
<!-- END GENERATED:ASSIGN_SIMD_SUMMARY -->

<!-- BEGIN GENERATED:ASSIGN_SIMD_TABLE -->
| Problem ID | Shape ($m \times n$) | `max(m, n)` | AVX2 kernels reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | :---: | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `a1_canon_4x4` | $4 \times 4$ | 4 | no (control) | identical source | 1.03x [0.98x-1.09x] | 0.0005 | 0.0005 | 11 |
| `a1_unif_10x10` | $10 \times 10$ | 10 | no (control) | identical source | 1.02x [0.97x-1.08x] | 0.0017 | 0.0015 | 11 |
| `a1_ties_20x20` | $20 \times 20$ | 20 | no (control) | identical source | 1.02x [0.93x-1.13x] | 0.0035 | 0.0037 | 11 |
| `a1_wide_16x32` | $16 \times 32$ | 32 | possible | SIMD faster | 1.16x [1.06x-1.28x] | 0.0035 | 0.0032 | 11 |
| `a1_tall_32x16` | $32 \times 16$ | 32 | possible | SIMD faster | 1.22x [1.07x-1.38x] | 0.0037 | 0.0030 | 11 |
| `a1_sparse_24x24` | $24 \times 24$ | 24 | possible | no detectable effect | 1.00x [0.93x-1.08x] | 0.0063 | 0.0063 | 11 |
| `a2_unif_64x64` | $64 \times 64$ | 64 | possible | SIMD faster | 1.30x [1.22x-1.38x] | 0.0284 | 0.0229 | 11 |
| `a2_unif_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.34x [1.17x-1.55x] | 0.0562 | 0.0413 | 11 |
| `a2_ties_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.80x [1.59x-2.03x] | 0.0480 | 0.0292 | 11 |
| `a2_geom_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.72x [1.66x-1.78x] | 0.141 | 0.0844 | 11 |
| `a2_rank1_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.23x [1.18x-1.28x] | 0.0611 | 0.0471 | 11 |
| `a2_wide_80x200` | $80 \times 200$ | 200 | possible | SIMD faster | 1.26x [1.03x-1.54x] | 0.0357 | 0.0284 | 11 |
| `a2_tall_200x80` | $200 \times 80$ | 200 | possible | SIMD faster | 1.31x [1.11x-1.55x] | 0.0410 | 0.0304 | 11 |
| `a2_max_128x128` | $128 \times 128$ | 128 | possible | SIMD faster | 1.38x [1.24x-1.54x] | 0.0814 | 0.0563 | 11 |
| `a2_unif_256x256` | $256 \times 256$ | 256 | possible | SIMD faster | 1.67x [1.43x-1.93x] | 0.327 | 0.207 | 11 |
| `a3_unif_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 1.68x [1.59x-1.77x] | 1.234 | 0.739 | 5 |
| `a3_ties_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.49x [2.34x-2.64x] | 0.912 | 0.357 | 5 |
| `a3_geom_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.49x [2.35x-2.63x] | 5.260 | 2.084 | 5 |
| `a3_wide_250x1000` | $250 \times 1000$ | 1000 | possible | SIMD faster | 1.82x [1.72x-1.94x] | 0.372 | 0.212 | 5 |
| `a3_tall_1000x250` | $1000 \times 250$ | 1000 | possible | SIMD faster | 1.66x [1.56x-1.75x] | 0.438 | 0.270 | 5 |
| `a3_unif_1000x1000` | $1000 \times 1000$ | 1000 | possible | SIMD faster | 1.62x [1.51x-1.73x] | 6.049 | 3.837 | 5 |
| `a3_unif_2000x2000` | $2000 \times 2000$ | 2000 | possible | SIMD faster | 1.55x [1.47x-1.63x] | 33.477 | 22.388 | 5 |
<!-- END GENERATED:ASSIGN_SIMD_TABLE -->

## 7. Production Binary Footprint and Linker Dead-Code Elimination

Standalone `CGO_ENABLED=0` binaries compiled across the four canonical `goblin/assign` and `goblin` build profiles (`bench/results/goblin_binary_size.json`), verifying that unreferenced `WithCertified`, `WithVIPRTrace`, `encoding/json`, and (in `goblin/assign`) `math/big` symbols are eliminated by the Go linker:

<!-- BEGIN GENERATED:BINARY_SIZE_TABLE -->
| Profile | Default Raw / Stripped (KiB) | `GOEXPERIMENT=simd` Raw / Stripped (KiB) | Stripped Delta vs. Default | `goblin` Text (KiB) | `math/big` Syms | `encoding/json` Syms | `VIPR` Syms | `Certif` Syms |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `assign` default (`LinearSum` + `SolveInto`) | 2822.7 / **1768.2** | 2858.1 / **1832.2** | baseline | 118.7 | `0` | `0` | `0` | `0` |
| `assign` certified (`+ assign.WithCertified(true)`) | 2942.9 / **1844.2** | 2980.8 / **1916.2** | +76.0 KiB (+4.3%) | 177.2 | `0` | `0` | `0` | `17` |
| `goblin` default (`Model.Solve`, `DefaultOptions`) | 5946.9 / **3796.2** | 5830.3 / **3816.2** | baseline | 1177.5 | `130` | `0` | `0` | `0` |
| `goblin` certified + VIPR (`+ WithCertified + WithVIPRTrace`) | 7513.2 / **4852.2** | 7363.9 / **4872.2** | +1056.0 KiB (+27.8%) | 1801.9 | `159` | `0` | `237` | `21` |
<!-- END GENERATED:BINARY_SIZE_TABLE -->

## 8. Combinatorial Group-Item Allocation (Automatic `Model.Solve` Dispatch vs. Pure Branch-and-Cut)

The 13-family combinatorial MAD corpus (`testdata/mad_corpus/manifest.json`; 131 randomized trials across the `pmad_base_g10_i2` base instance with exact Trial-0 optimum `24137`, 8 PMAD families across $G \in \{6, 10, 20\}$, $I \in \{4..12\}$, and $\lambda \in \{0.25, 1.0\}$, plus 4 random-weight controls) evaluates default `Model.Solve` (automatic algebraic MAD detection routed to `internal/mad`, alongside internal `StrategyDP` and `StrategyBruteForce` breakdowns when DFS states are at most `250,000`) against 250 ms-capped pure Branch-and-Cut (`WithCombinatorialSearch(false)` on `BackendGo`, in-process `BackendCBC`, and Python `PuLP + CBC` subprocess execution) with `1e-9` combinatorial parity and `[BestBound, Incumbent]` containment.

### 8.1 Aggregate Combinatorial MAD Summary

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Auto Trial (Med) Sum (ms) | DP Trial (Med) Sum (ms) | DFS Trial (Med) Sum (ms) | MILP Go Trial (Med) Sum (ms) [Opt] | In-Process CBC Trial (Med) Sum (ms) [Opt] | Python PuLP+CBC Trial (Med) Sum (ms) [Opt] | Equal-Family `MILP Go / Auto` [95% CI] | Equal-Family `CBC / Auto` [95% CI] | Equal-Family `Python / Auto` [95% CI] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| PMAD base (`G = 10, I = 2`) | 1 (11) | 0.366 (0.0334) | 0.104 (0.0092) | 1.022 (0.0923) | 913.8 (16.5) [8/11] | 732.9 (65.7) [11/11] | 1641.8 (183.5) [11/11] | **849.6x** | **1823.9x** | **3719.8x** |
| PMAD small & medium (`I <= 10`) | 6 (66) | 93.660 (8.472) | 90.902 (8.270) | 397.396 (36.034) [2/6] | 15670.6 (1500.8) [9/66] | 12808.4 (1170.3) [27/66] | 16151.5 (1468.0) [23/66] | **436.2x** [82.1x-2316.9x] | **316.8x** [87.3x-1149.4x] | **445.9x** [94.6x-2100.6x] |
| PMAD large (`I = 12`) | 2 (10) | 288.850 (57.872) | 287.218 (57.561) | skip (>250k) | 2502.3 (500.5) [0/10] | 2556.5 (511.8) [0/10] | 2773.3 (552.7) [0/10] | **9.3x** [0.1x-1381.5x] | **9.5x** [0.1x-1171.4x] | **10.3x** [0.1x-954.8x] |
| Random-weight MAD controls (`I <= 12`) | 4 (44) | 4.916 (0.442) | 4.119 (0.371) | 298.380 (27.069) | 2221.1 (260.6) [39/44] | 3896.3 (373.3) [35/44] | 5091.8 (513.9) [34/44] | **121.1x** [20.6x-711.9x] | **597.5x** [282.7x-1263.2x] | **1180.6x** [561.0x-2484.6x] |
| **All 13 combinatorial MAD families** | 13 (131) | 387.792 (66.819) | 382.343 (66.211) | 696.798 (63.196) [7/13] | 21307.8 (2278.4) [56/131] | 19994.1 (2121.1) [73/131] | 25658.4 (2718.1) [68/131] | **171.4x** [55.4x-530.1x] | **257.1x** [88.8x-744.3x] | **397.0x** [118.1x-1333.7x] |
<!-- END GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->

### 8.2 Full 13-Family Combinatorial MAD Pipeline Comparison

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
| Problem ID | $G \times I \times T$ | $\lambda$ | Auto Strategy | Auto Med (ms) | DP Med (ms) | DFS Med (ms) | MILP Go 250 ms | In-Process CBC 250 ms | Python PuLP+CBC 250 ms | Trial 0 Obj | Parity |
| :--- | :---: | ---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `pmad_base_g10_i2` | $10 \times 2 \times 6$ | 1.00 | `DP` | 0.0334 | 0.0092 | 0.0923 | 16.51 (8/11 opt) | 65.67 (`Optimal`) | 183.51 (`Optimal`) | 24137.0 | `OK` |
| `pmad_g6_i6_lam025` | $6 \times 6 \times 6$ | 0.25 | `DP` | 0.111 | 0.0865 | 27.172 | 250.02 (5/11 opt) | 102.57 (`Optimal`) | 180.92 (`Optimal`) | 13259.5 | `OK` |
| `pmad_g6_i10_lam10` | $6 \times 10 \times 6$ | 1.00 | `DP` | 2.672 | 2.662 | skip (>250k) | 250.09 (`TimeLimit`) | 252.16 (1/11 opt) | 275.62 (`TimeLimit`) | 14018.0 | `OK` |
| `pmad_g6_i12_lam025` | $6 \times 12 \times 6$ | 0.25 | `DP` | 17.994 | 18.134 | skip (>250k) | 250.23 (`TimeLimit`) | 252.13 (`TimeLimit`) | 266.42 (`TimeLimit`) | 9787.0 | `OK` |
| `pmad_g10_i4_lam025` | $10 \times 4 \times 6$ | 0.25 | `DP` | 0.0642 | 0.0337 | 8.862 | 250.08 (4/11 opt) | 55.33 (`Optimal`) | 153.03 (`Optimal`) | 23954.0 | `OK` |
| `pmad_g10_i8_lam10` | $10 \times 8 \times 6$ | 1.00 | `DP` | 0.748 | 0.707 | skip (>250k) | 250.16 (`TimeLimit`) | 253.20 (3/11 opt) | 284.32 (`TimeLimit`) | 21928.0 | `OK` |
| `pmad_g10_i10_lam025` | $10 \times 10 \times 6$ | 0.25 | `DP` | 4.562 | 4.523 | skip (>250k) | 250.20 (`TimeLimit`) | 252.47 (1/11 opt) | 285.69 (1/11 opt) | 22570.0 | `OK` |
| `pmad_g20_i6_lam10` | $20 \times 6 \times 6$ | 1.00 | `DP` | 0.313 | 0.259 | skip (>250k) | 250.21 (`TimeLimit`) | 254.56 (`TimeLimit`) | 288.42 (`TimeLimit`) | 43530.0 | `OK` |
| `pmad_g20_i12_lam10` | $20 \times 12 \times 6$ | 1.00 | `DP` | 39.878 | 39.427 | skip (>250k) | 250.23 (`TimeLimit`) | 259.67 (`TimeLimit`) | 286.33 (`TimeLimit`) | 38256.0 | `OK` |
| `mad_comb_rand_g2_i4` | $2 \times 4 \times 6$ | 0.00 | `BruteForce` | 0.0167 | 0.0038 | 0.0022 | 0.53 (`Optimal`) | 10.71 (`Optimal`) | 35.59 (`Optimal`) | 4601.0 | `OK` |
| `mad_comb_rand_g2_i8` | $2 \times 8 \times 6$ | 0.00 | `BruteForce` | 0.0363 | 0.0303 | 0.0186 | 3.14 (`Optimal`) | 12.34 (`Optimal`) | 45.69 (`Optimal`) | 5975.0 | `OK` |
| `mad_comb_rand_g3_i9` | $3 \times 9 \times 6$ | 0.00 | `DP` | 0.0669 | 0.0431 | 0.253 | 17.92 (`Optimal`) | 98.80 (`Optimal`) | 167.89 (`Optimal`) | 7720.0 | `OK` |
| `mad_comb_rand_g4_i12` | $4 \times 12 \times 6$ | 0.00 | `DP` | 0.322 | 0.294 | 26.795 | 239.04 (6/11 opt) | 251.50 (2/11 opt) | 264.68 (1/11 opt) | 7905.0 | `OK` |
<!-- END GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
