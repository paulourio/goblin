# `goblin` vs. Python (`PuLP + COIN-OR CBC`) Benchmark Report

## 1. Experimental Setup and Provenance

```bash
go run ./cmd/goblin-bench -check-docs
```

- **CPU**: `13th Gen Intel(R) Core(TM) i9-13900K` (x86_64, 30 logical CPUs exposed by `lscpu`, AVX2 + FMA).
- **Default pure-Go backend**: default `go build` (`BackendGo`, scalar kernels). All headline `goblin (Go)` timings use that build.
- **Experimental SIMD build**: `GOEXPERIMENT=simd`, which dispatches AVX2 kernels for slices of length 32 or more; see section 4.
- **Optional C++ backend**: `gb.WithCBC()` (`BackendCBC`, built with `-tags cbc`), driving in-process COIN-OR CBC/CLP (`c1c171ec`) through `cgo`.
- **Python baseline**: Python + `PuLP` + `COIN-OR CBC` (`c1c171ec`, `threads=1`, `ratioGap=1e-6`, `allowableGap=1e-6`) subprocess. Its solve time includes MPS writing, process spawn, and `.sol` parsing.
- **Synthetic corpus and public validation**: 31 synthetic LP and MILP families across 3 tiers (`testdata/corpus/*.json` and `testdata/corpus/trials/*.jsonl`; 11 distinct randomized trial instances per family for Tiers 1-2 and 5 for Tier 3, 293 instances in total), measured in warm state, complemented by 20 held-out public Netlib LP and MIPLIB 3.0 MILP instances solved to optimality plus a 25-node dual-bound check on `coinor_capplan1` with cuts and heuristics disabled (`WithCuts(false)`, `WithHeuristics(false)`, `WithMaxNodes(25)`, `public_benchmarks_test.go`).

<!-- BEGIN GENERATED:PROVENANCE -->
- **Unified telemetry source**: fingerprint `3774c96049ebde64` (working tree on top of commit `8e8e53e9eac956b71a2e31df79e173c88da0fc99`), Go toolchains default `go1.27.3-X:nodwarf5` and SIMD `go1.27.3-X:simd`, Linux kernel `6.18.64-gentoo-r1-x86_64`; the documentation gate rejects any telemetry file whose commit, fingerprint, toolchain SIMD mode, or kernel differs.
- **CPU affinity**: goblin `8`; Python + CBC `8`; Python + SciPy `8`.
- **Python MILP reference**: PuLP `4.2.0`, `CBC devel (git:c1c171ec)` (`cbc`, SHA-256 `0be2af228dd0056d`, `ratioGap=1e-6`, `allowableGap=1e-6`).
- **Python LSAP reference**: SciPy `1.18.1` (`scipy.optimize.linear_sum_assignment`, C++ `rectangular_lsap`), NumPy `2.5.4`.
- **CBC subprocess spawn floor**: 6.67 ms median on a 1-variable MILP and 6.47 ms median on a 1-variable LP (measured separately for provenance; summary tables report unadjusted wall times and paired ratios without floor subtraction).
- **goblin `WithCBC()` backend**: COIN-OR CBC/CLP `devel` (commit `c1c171ec`, vendored in `third_party/Cbc` and built with `-O3 -DNDEBUG`), linked in-process through `cgo` when built with `-tags cbc` (`gb.WithCBC()`). Both Python `PuLP + CBC` and in-process `BackendCBC` run the same `c1c171ec` solver stack at matching `1e-6` relative and absolute MIP gap tolerances; untouched default settings map `MaxCutPasses` to `passC = 30` on `BackendCBC`, neither backend caps nodes by default, and both honor explicit `WithMaxNodes` and `WithMaxCutPasses` overrides.
<!-- END GENERATED:PROVENANCE -->

## 2. Aggregate Workload Tier Summary

Tier 1 micro-models are dominated by Python subprocess spawn overhead, and the planted-gap MAD family is constructed so that root heuristics close the gap without branching; the bold row isolates solver-dominated Tier 2 and Tier 3 non-planted MILPs across paired trial instances.

<!-- BEGIN GENERATED:TIER_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `Py / Go` GeoMean [Clustered 95% CI] | Pooled Trial `Py / Go` | Equal-Family `Go / CBC` | `Go` Trial (Med) Sum (ms) | `CBC` Trial (Med) Sum (ms) | `Py` Trial (Med) Sum (ms) | Per-Instance `Py / Go` Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Canonical micro-models (`N <= 26`, spawn-dominated) | 10 (110) | **371.21x** [165.89x-830.66x] | 371.21x | 0.05x | 9.4 (0.8) | 149.2 (14.0) | 1131.7 (105.4) | 575.25x [33.42x-1875.86x] |
| Tier 2: Target p90 MILPs (`30 <= N <= 84`) | 13 (143) | **19.10x** [11.66x-31.28x] | 19.10x | 0.19x | 552.5 (36.1) | 1706.8 (151.1) | 4427.8 (425.9) | 22.63x [1.32x-166.12x] |
| Tier 3: Large tail MILPs (`145 <= N <= 4036`) | 8 (40) | **9.72x** [4.57x-20.68x] | 9.72x | 0.27x | 893.7 (169.0) | 2521.7 (512.3) | 6330.0 (1090.3) | 9.31x [1.06x-70.66x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **12.39x** [7.33x-20.96x] | 13.65x | 0.22x | 1117.7 (156.5) | 2898.0 (377.2) | 6904.1 (1003.8) | 12.57x [1.32x-166.12x] |
| Tier 3 non-MAD MILPs | 4 (20) | **7.35x** [1.26x-42.74x] | 7.35x | 0.30x | 575.1 (121.3) | 1249.0 (231.0) | 2842.9 (610.8) | 5.20x [1.44x-70.66x] |
| Planted-gap MAD family (zero root LP gap by design) | 8 (64) | **25.36x** [11.74x-54.81x] | 32.73x | 0.19x | 329.7 (48.7) | 1343.0 (287.3) | 3963.8 (522.2) | 36.81x [1.06x-132.69x] |
| Random-weight MAD (negative controls) | 3 (33) | **16.04x** [0.77x-334.33x] | 16.04x | 0.19x | 321.8 (21.4) | 962.0 (95.0) | 2267.7 (249.0) | 14.45x [1.32x-115.14x] |
| All non-planted families (Tiers 1-3) | 23 (229) | **49.70x** [20.81x-118.71x] | 60.72x | 0.12x | 1125.9 (157.2) | 3034.6 (390.0) | 7925.6 (1099.4) | 42.44x [1.32x-1875.86x] |
| All 31 synthetic corpus families | 31 (293) | **41.78x** [21.54x-81.02x] | 53.05x | 0.14x | 1455.6 (205.9) | 4377.7 (677.4) | 11889.5 (1621.6) | 41.57x [1.06x-1875.86x] |
<!-- END GENERATED:TIER_SUMMARY_TABLE -->

### 2.1 Pure-Go vs. In-Process C++ CBC Aggregate Summary

Comparing `BackendGo` directly against in-process `BackendCBC` removes Python MPS formatting and subprocess spawn overhead across the same five workload subsets:

<!-- BEGIN GENERATED:CBC_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `BackendCBC / BackendGo` Total [Clustered 95% CI] | Equal-Family `BackendCBC / BackendGo` Solve [Clustered 95% CI] | `BackendGo` Trial (Med) Sum (ms) | `BackendCBC` Trial (Med) Sum (ms) | Per-Instance `CBC / Go` Total Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Micro-models (`N <= 26`) | 10 (110) | **19.34x** [8.76x-42.73x] | **39.91x** [13.51x-117.87x] | 9.4 (0.8) | 149.2 (14.0) | 13.71x [2.97x-134.91x] |
| Tier 2: Medium MILPs (`30 <= N <= 84`) | 13 (143) | **5.32x** [3.89x-7.28x] | **6.07x** [4.18x-8.80x] | 552.5 (36.1) | 1706.8 (151.1) | 5.58x [0.56x-45.25x] |
| Tier 3: Large MILPs (`145 <= N <= 4036`) | 8 (40) | **3.65x** [2.08x-6.38x] | **4.11x** [2.21x-7.64x] | 893.7 (169.0) | 2521.7 (512.3) | 3.55x [0.39x-14.59x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **4.53x** [3.09x-6.65x] | **4.80x** [3.15x-7.32x] | 1117.7 (156.5) | 2898.0 (377.2) | 5.09x [0.56x-45.25x] |
| All 31 synthetic families | 31 (293) | **7.32x** [5.01x-10.70x] | **10.08x** [6.06x-16.76x] | 1455.6 (205.9) | 4377.7 (677.4) | 6.89x [0.39x-134.91x] |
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
| `t1_std_lp` | 3 | 3 | **888.0x** [652.7x-1110.3x] | 0.01 | 6.98 | 0.00 | 6.91 | 0.003 | 0.066 | `OK` |
| `t1_std_lp_max` | 3 | 3 | **1075.6x** [758.7x-1472.6x] | 0.01 | 7.81 | 0.00 | 7.73 | 0.004 | 0.075 | `OK` |
| `t1_std_mip` | 3 | 3 | **920.6x** [592.2x-1078.5x] | 0.01 | 8.01 | 0.00 | 7.95 | 0.004 | 0.069 | `OK` |
| `t1_mip_float_obj` | 3 | 3 | **985.0x** [660.0x-1173.6x] | 0.01 | 7.62 | 0.00 | 7.56 | 0.003 | 0.069 | `OK` |
| `t1_whiskas` | 6 | 5 | **533.4x** [326.9x-692.6x] | 0.01 | 6.75 | 0.01 | 6.66 | 0.006 | 0.089 | `OK` |
| `t1_furniture` | 2 | 3 | **284.0x** [78.8x-1020.1x] | 0.02 | 7.92 | 0.02 | 7.87 | 0.004 | 0.056 | `OK` |
| `t1_knapsack_12` | 12 | 3 | **83.1x** [33.4x-201.3x] | 0.14 | 9.80 | 0.12 | 9.70 | 0.015 | 0.102 | `OK` |
| `t1_infeasible_mip` | 2 | 1 | **725.9x** [275.7x-1875.9x] | 0.01 | 6.71 | 0.00 | 6.66 | 0.005 | 0.057 | `OK` |
| `t1_mad_g2_i4` | 26 | 34 | **96.6x** [68.4x-132.7x] | 0.10 | 9.80 | 0.07 | 9.55 | 0.032 | 0.238 | `OK` |
| `t1_mad_rand_g2_i4` | 26 | 34 | **65.0x** [39.8x-115.1x] | 0.50 | 34.01 | 0.47 | 33.77 | 0.027 | 0.241 | `OK` |
| `t2_mkp_30` | 30 | 6 | **10.1x** [4.5x-14.6x] | 2.53 | 29.33 | 2.50 | 29.15 | 0.025 | 0.183 | `OK` |
| `t2_mkp_50` | 50 | 8 | **5.3x** [2.6x-32.5x] | 5.14 | 17.98 | 5.11 | 17.72 | 0.032 | 0.266 | `OK` |
| `t2_cflp_36` | 36 | 11 | **56.0x** [23.6x-166.1x] | 0.17 | 9.97 | 0.15 | 9.80 | 0.019 | 0.182 | `OK` |
| `t2_cflp_49` | 49 | 13 | **30.7x** [18.2x-82.7x] | 0.43 | 10.96 | 0.38 | 10.74 | 0.037 | 0.222 | `OK` |
| `t2_gap_45` | 45 | 13 | **19.9x** [4.8x-74.4x] | 0.89 | 15.06 | 0.86 | 14.85 | 0.024 | 0.212 | `OK` |
| `t2_lotsizing_48` | 48 | 32 | **12.0x** [4.8x-31.7x] | 3.63 | 69.01 | 3.60 | 68.77 | 0.031 | 0.245 | `OK` |
| `t2_binpack_44` | 44 | 14 | **11.9x** [5.1x-21.7x] | 1.25 | 14.48 | 1.21 | 14.25 | 0.037 | 0.212 | `OK` |
| `t2_setcover_50` | 50 | 20 | **41.7x** [6.3x-93.1x] | 0.26 | 11.20 | 0.18 | 10.89 | 0.050 | 0.313 | `OK` |
| `t2_mad_g2_i8` | 34 | 38 | **44.1x** [22.6x-56.3x] | 0.22 | 9.61 | 0.15 | 9.32 | 0.060 | 0.291 | `OK` |
| `t2_mad_g3_i9` | 54 | 54 | **54.3x** [41.0x-61.9x] | 0.18 | 11.01 | 0.13 | 10.58 | 0.061 | 0.431 | `OK` |
| `t2_mad_g4_i12` | 84 | 72 | **27.1x** [21.1x-35.4x] | 0.47 | 12.27 | 0.33 | 11.64 | 0.123 | 0.633 | `OK` |
| `t2_mad_rand_g2_i8` | 34 | 38 | **9.3x** [3.6x-25.4x] | 3.27 | 48.09 | 3.18 | 47.79 | 0.047 | 0.308 | `OK` |
| `t2_mad_rand_g3_i9` | 54 | 54 | **6.8x** [1.3x-29.3x] | 17.64 | 166.93 | 17.57 | 166.49 | 0.065 | 0.440 | `OK` |
| `t3_mkp_200` | 200 | 8 | **4.2x** [3.2x-5.5x] | 24.13 | 116.29 | 24.00 | 115.68 | 0.094 | 0.621 | `OK` |
| `t3_cflp_300` | 300 | 34 | **32.0x** [7.9x-70.7x] | 7.57 | 254.56 | 7.26 | 253.64 | 0.114 | 0.920 | `OK` |
| `t3_lotsizing_504` | 504 | 336 | **2.5x** [1.4x-4.3x] | 81.56 | 158.15 | 81.30 | 156.23 | 0.245 | 1.920 | `OK` |
| `t3_sched_1000` | 1000 | 100 | **8.7x** [4.0x-14.7x] | 8.06 | 81.80 | 7.74 | 78.89 | 0.363 | 2.826 | `OK` |
| `t3_mad_g5_i20` | 145 | 95 | **28.8x** [17.8x-38.2x] | 0.58 | 21.35 | 0.45 | 20.30 | 0.136 | 1.180 | `OK` |
| `t3_mad_g6_i30` | 234 | 120 | **16.4x** [9.4x-25.3x] | 1.13 | 19.83 | 0.83 | 18.03 | 0.260 | 1.803 | `OK` |
| `t3_mad_g10_i100` | 1090 | 250 | **5.8x** [1.1x-14.5x] | 8.59 | 62.25 | 7.55 | 54.33 | 1.128 | 8.479 | `OK` |
| `t3_mad_g4_i1000` | 4036 | 1060 | **10.0x** [4.5x-24.1x] | 37.38 | 376.08 | 30.37 | 341.38 | 4.656 | 35.734 | `OK` |
<!-- END GENERATED:FULL_PIPELINE_TABLE -->

## 4. Scalar vs. `GOEXPERIMENT=simd` Build

Ratios are geometric means of per-trial `scalar / SIMD` solve times over the same instances, with 95% t-intervals on the log ratios. "Reachable" is a necessary condition only: the AVX2 `Dot64`/`Axpy64`/`Scale64` paths need a slice of length at least 32, which requires `n + m >= 32`.

<!-- BEGIN GENERATED:SIMD_SUMMARY -->
- **Negative controls** (`n + m < 32`, no AVX2 kernel can run): 2 of 8 have a 95% interval excluding 1. Observed shifts on these micro-models reflect binary code layout and run-to-run variance under `GOEXPERIMENT=simd`, not vector execution.
- **Instances where AVX2 can run**: 7 faster, 0 slower, 16 with no detectable effect, out of 23.
<!-- END GENERATED:SIMD_SUMMARY -->

<!-- BEGIN GENERATED:SIMD_EFFECT_TABLE -->
| Problem ID | `n + m` | AVX2 `Dot64`/`Axpy64` reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `t1_std_lp` | 6 | no (control) | identical source | 1.06x [0.90x-1.24x] | 0.004 | 0.003 | 11 |
| `t1_std_lp_max` | 6 | no (control) | identical source | 1.01x [0.96x-1.05x] | 0.003 | 0.003 | 11 |
| `t1_std_mip` | 6 | no (control) | identical source | 0.99x [0.93x-1.06x] | 0.005 | 0.005 | 11 |
| `t1_mip_float_obj` | 6 | no (control) | identical source | 1.01x [1.00x-1.03x] | 0.004 | 0.004 | 11 |
| `t1_whiskas` | 11 | no (control) | identical source | 0.98x [0.96x-1.00x] | 0.005 | 0.005 | 11 |
| `t1_furniture` | 5 | no (control) | identical source | 1.03x [1.00x-1.06x] | 0.016 | 0.015 | 11 |
| `t1_knapsack_12` | 15 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.18x [1.10x-1.26x] | 0.118 | 0.102 | 11 |
| `t1_infeasible_mip` | 3 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.54x [1.14x-2.09x] | 0.000 | 0.000 | 11 |
| `t1_mad_g2_i4` | 60 | possible | SIMD faster | 1.28x [1.03x-1.59x] | 0.067 | 0.049 | 11 |
| `t1_mad_rand_g2_i4` | 60 | possible | no detectable effect | 0.98x [0.95x-1.01x] | 0.469 | 0.467 | 11 |
| `t2_mkp_30` | 36 | possible | no detectable effect | 1.02x [0.98x-1.05x] | 2.499 | 2.437 | 11 |
| `t2_mkp_50` | 58 | possible | no detectable effect | 1.01x [0.99x-1.03x] | 5.109 | 5.112 | 11 |
| `t2_cflp_36` | 47 | possible | no detectable effect | 1.00x [0.96x-1.03x] | 0.153 | 0.160 | 11 |
| `t2_cflp_49` | 62 | possible | no detectable effect | 1.03x [0.97x-1.09x] | 0.380 | 0.369 | 11 |
| `t2_gap_45` | 58 | possible | no detectable effect | 1.00x [0.98x-1.01x] | 0.862 | 0.861 | 11 |
| `t2_lotsizing_48` | 80 | possible | no detectable effect | 0.98x [0.94x-1.03x] | 3.601 | 3.666 | 11 |
| `t2_binpack_44` | 58 | possible | SIMD faster | 1.12x [1.06x-1.18x] | 1.207 | 1.018 | 11 |
| `t2_setcover_50` | 70 | possible | no detectable effect | 0.96x [0.89x-1.04x] | 0.178 | 0.194 | 11 |
| `t2_mad_g2_i8` | 72 | possible | SIMD faster | 1.10x [1.02x-1.19x] | 0.146 | 0.133 | 11 |
| `t2_mad_g3_i9` | 108 | possible | SIMD faster | 1.06x [1.00x-1.11x] | 0.128 | 0.121 | 11 |
| `t2_mad_g4_i12` | 156 | possible | no detectable effect | 1.02x [0.97x-1.08x] | 0.334 | 0.328 | 11 |
| `t2_mad_rand_g2_i8` | 72 | possible | no detectable effect | 0.98x [0.93x-1.04x] | 3.176 | 3.909 | 11 |
| `t2_mad_rand_g3_i9` | 108 | possible | no detectable effect | 1.01x [0.99x-1.02x] | 17.571 | 17.272 | 11 |
| `t3_mkp_200` | 208 | possible | SIMD faster | 1.06x [1.01x-1.12x] | 24.005 | 21.958 | 5 |
| `t3_cflp_300` | 334 | possible | no detectable effect | 1.02x [0.91x-1.13x] | 7.260 | 6.162 | 5 |
| `t3_lotsizing_504` | 840 | possible | no detectable effect | 1.00x [0.98x-1.03x] | 81.297 | 79.347 | 5 |
| `t3_sched_1000` | 1100 | possible | no detectable effect | 0.99x [0.96x-1.02x] | 7.741 | 7.642 | 5 |
| `t3_mad_g5_i20` | 240 | possible | no detectable effect | 0.97x [0.89x-1.05x] | 0.445 | 0.466 | 5 |
| `t3_mad_g6_i30` | 354 | possible | no detectable effect | 1.00x [0.88x-1.14x] | 0.826 | 0.837 | 5 |
| `t3_mad_g10_i100` | 1340 | possible | SIMD faster | 1.01x [1.00x-1.02x] | 7.553 | 7.464 | 5 |
| `t3_mad_g4_i1000` | 5096 | possible | SIMD faster | 1.08x [1.05x-1.12x] | 30.371 | 27.587 | 5 |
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
| `t1_whiskas` | **0.01** (1 / 0) | 0.00 (1 / 0) | 0.00 (1) | 0.00 (1) | 0.003 | 0.52 | 0.52 |
| `t1_furniture` | **0.02** (1 / 0) | 0.01 (1 / 0) | 0.01 (1) | 0.01 (1) | 0.003 | 1075.00 | 1075.00 |
| `t1_knapsack_12` | **0.12** (1 / 8) | 0.15 (2 / 8) | 0.21 (18) | 0.29 (35) | 0.009 | 513.24 | 578.65 |
| `t1_infeasible_mip` | **0.00** (0 / 0) | 0.00 (0 / 0) | 0.00 (0) | 0.00 (0) | 0.002 | 0.00 | 1.50 |
| `t1_mad_g2_i4` | **0.07** (1 / 0) | 0.04 (1 / 0) | 0.05 (1) | 0.54 (4) | 0.085 | 2400.00 | 2400.00 |
| `t1_mad_rand_g2_i4` | **0.47** (2 / 0) | 0.59 (12 / 0) | 0.57 (12) | 0.81 (109) | 0.107 | 4601.00 | 4257.00 |
| `t2_mkp_30` | **2.50** (5 / 9) | 3.46 (40 / 9) | 1.21 (51) | 1.11 (61) | 0.029 | 1917.24 | 1966.92 |
| `t2_mkp_50` | **5.11** (1 / 4) | 15.21 (2 / 4) | 5.88 (118) | 5.45 (111) | 0.045 | 2620.01 | 2648.37 |
| `t2_cflp_36` | **0.15** (1 / 2) | 0.24 (3 / 2) | 0.18 (7) | 0.19 (7) | 0.026 | 801.17 | 781.97 |
| `t2_cflp_49` | **0.38** (1 / 10) | 0.68 (4 / 10) | 0.34 (9) | 0.31 (9) | 0.038 | 909.02 | 827.30 |
| `t2_gap_45` | **0.86** (1 / 9) | 0.45 (1 / 9) | 1.83 (41) | 2.13 (60) | 0.030 | 195.18 | 178.04 |
| `t2_lotsizing_48` | **3.60** (2 / 37) | 7.30 (25 / 37) | 3.34 (162) | 3.73 (199) | 0.063 | 2245.81 | 2052.34 |
| `t2_binpack_44` | **1.21** (2 / 6) | 1.52 (5 / 6) | 9.29 (772) | 29.91 (1941) | 0.030 | 30.32 | 29.30 |
| `t2_setcover_50` | **0.18** (1 / 6) | 0.44 (2 / 6) | 0.77 (6) | 0.71 (6) | 0.034 | 58.10 | 56.84 |
| `t2_mad_g2_i8` | **0.15** (1 / 0) | 0.91 (8 / 0) | 0.78 (8) | 0.76 (9) | 0.108 | 2400.00 | 2400.00 |
| `t2_mad_g3_i9` | **0.13** (1 / 0) | 0.13 (2 / 0) | 0.13 (2) | 2.81 (13) | 0.254 | 4800.00 | 4800.00 |
| `t2_mad_g4_i12` | **0.33** (1 / 0) | 3.49 (22 / 0) | 3.21 (22) | 5.53 (23) | 0.375 | 8000.00 | 8000.00 |
| `t2_mad_rand_g2_i8` | **3.18** (43 / 0) | 3.15 (112 / 0) | 3.10 (112) | 3.92 (45) | 0.159 | 5975.00 | 5894.00 |
| `t2_mad_rand_g3_i9` | **17.57** (196 / 0) | 33.07 (188 / 0) | 33.20 (188) | 86.62 (682) | 0.290 | 7720.00 | 6060.00 |
| `t3_mkp_200` | **24.00** (250 / 14) | 111.25 (1135 / 16) | 229.46 (5000, `NodeLimit`) | 210.61 (5000, `NodeLimit`) | 0.140 | 12906.80 | 12955.46 |
| `t3_cflp_300` | **7.26** (1 / 28) | 19.42 (54 / 34) | 9.30 (116) | 10.05 (118) | 0.179 | 2187.30 | 2081.53 |
| `t3_lotsizing_504` | **81.30** (2 / 206) | 122.32 (376 / 206) | 250.09 (2785, `TimeLimit`) | 250.08 (2904, `TimeLimit`) | 0.808 | 13120.44 | 10518.99 |
| `t3_sched_1000` | **7.74** (31 / 55) | 27.86 (87 / 53) | 250.09 (1704, `TimeLimit`) | 250.12 (1724, `TimeLimit`) | 0.226 | 46818.28 | 46971.09 |
| `t3_mad_g5_i20` | **0.45** (1 / 0) | 3.20 (17 / 0) | 2.87 (17) | 0.52 (1) | 0.671 | 12000.00 | 12000.00 |
| `t3_mad_g6_i30` | **0.83** (1 / 0) | 10.07 (58 / 0) | 8.47 (58) | 14.29 (74) | 1.587 | 16800.00 | 16800.00 |
| `t3_mad_g10_i100` | **7.55** (2 / 0) | 22.28 (25 / 0) | 20.79 (25) | 250.48 (154, `TimeLimit`) | 2.652 | 88000.00 | 88000.00 |
| `t3_mad_g4_i1000` | **30.37** (1 / 0) | 32.93 (2 / 0) | 31.40 (2) | 250.97 (9, `TimeLimit`) | 57.360 | 208000.00 | 208000.00 |
<!-- END GENERATED:FULL_CHECKPOINT_TABLE -->

## 6. Linear Sum Assignment (`goblin/assign` vs. `scipy.optimize.linear_sum_assignment`)

The 22-family synthetic Linear Sum Assignment corpus (`testdata/assign_corpus/manifest.json`; 11 randomized trials per family for Tiers 1-2 and 5 for Tier 3, 200 instances in total) compares pure-Go `assign.LinearSumFlat` against SciPy's C++ `rectangular_lsap` extension in warm state on bit-identical `float64` cost matrices, timing `linear_sum_assignment` without post-solve NumPy array gather overhead.

### 6.1 Aggregate LSAP Tier Summary

<!-- BEGIN GENERATED:ASSIGN_TIER_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `SciPy Solve / goblin` GeoMean [Clustered 95% CI] | Pooled Trial `SciPy Solve / goblin` | Equal-Family `SciPy Total / goblin` | `goblin` Solve Trial (Med) Sum (ms) | SciPy Solve Trial (Med) Sum (ms) | Per-Instance `SciPy Solve / goblin` Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Micro/Small (`N <= 32`) | 6 (66) | **1.55x** [1.21x-2.00x] | 1.55x | 4.61x | 0.215 (0.0193) | 0.319 (0.0293) | 1.56x [0.96x-3.91x] |
| Tier 2: Medium / Target p90 (`64 <= N <= 256`) | 9 (99) | **2.98x** [1.86x-4.78x] | 2.98x | 2.97x | 9.104 (0.809) | 32.752 (2.966) | 2.66x [1.10x-15.78x] |
| Tier 3: Large Tail (`500 <= N <= 2000`) | 7 (35) | **2.82x** [1.82x-4.37x] | 2.82x | 3.58x | 229.509 (46.647) | 949.231 (191.087) | 2.50x [1.51x-6.14x] |
| Square families ($m = n$) | 16 (146) | **2.79x** [2.06x-3.78x] | 2.74x | 3.85x | 233.909 (46.611) | 971.419 (192.118) | 2.37x [1.12x-15.78x] |
| Rectangular families ($m \neq n$, wide and tall) | 6 (54) | **1.74x** [1.25x-2.43x] | 1.63x | 2.88x | 4.919 (0.865) | 10.883 (1.964) | 1.90x [0.96x-2.77x] |
| Degenerate / structured (ties, rank-1, geometric, sparse) | 7 (65) | **2.28x** [1.14x-4.57x] | 2.42x | 2.86x | 35.747 (6.260) | 64.728 (10.912) | 1.83x [1.12x-15.78x] |
| **All 22 synthetic LSAP families** | 22 (200) | **2.45x** [1.92x-3.13x] | 2.38x | 3.55x | 238.828 (47.476) | 982.302 (194.082) | 2.09x [0.96x-15.78x] |
<!-- END GENERATED:ASSIGN_TIER_SUMMARY_TABLE -->

### 6.2 Full 22-Family LSAP Pipeline Comparison

<!-- BEGIN GENERATED:ASSIGN_PIPELINE_TABLE -->
| Problem ID | Shape ($m \times n$) | Family | Paired `SciPy Solve / goblin` | GoSolve Med (ms) | SciPySolve Med (ms) | GoTotal Med (ms) | SciPyTotal Med (ms) | Go Solve Mean $\pm$ SD (ms) | SciPy Solve Mean $\pm$ SD (ms) | Trial 0 Obj | Parity |
| :--- | :---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `a1_canon_4x4` | $4 \times 4$ | `canonical` | **2.19x** | 0.0005 | 0.0011 | 0.0006 | 0.0123 | $0.0005 \pm 0.0001$ | $0.0011 \pm 0.0002$ | 275.00 | `OK` |
| `a1_unif_10x10` | $10 \times 10$ | `uniform` | **1.64x** | 0.0016 | 0.0025 | 0.0019 | 0.0105 | $0.0016 \pm 0.0004$ | $0.0026 \pm 0.0003$ | 18107.93 | `OK` |
| `a1_ties_20x20` | $20 \times 20$ | `integer_ties` | **1.66x** | 0.0037 | 0.0063 | 0.0048 | 0.0155 | $0.0037 \pm 0.0008$ | $0.0062 \pm 0.0016$ | 4.00 | `OK` |
| `a1_wide_16x32` | $16 \times 32$ | `wide` | **1.14x** | 0.0038 | 0.0041 | 0.0050 | 0.0143 | $0.0035 \pm 0.0007$ | $0.0040 \pm 0.0008$ | 5044.66 | `OK` |
| `a1_tall_32x16` | $32 \times 16$ | `tall` | **1.21x** | 0.0036 | 0.0044 | 0.0052 | 0.0151 | $0.0038 \pm 0.0008$ | $0.0045 \pm 0.0008$ | 2840.65 | `OK` |
| `a1_sparse_24x24` | $24 \times 24$ | `sparse` | **1.69x** | 0.0062 | 0.0110 | 0.0101 | 0.0326 | $0.0064 \pm 0.0016$ | $0.0106 \pm 0.0018$ | 2261.00 | `OK` |
| `a2_unif_64x64` | $64 \times 64$ | `uniform` | **2.70x** | 0.0284 | 0.0708 | 0.0344 | 0.0965 | $0.0261 \pm 0.0065$ | $0.0692 \pm 0.0108$ | 16825.55 | `OK` |
| `a2_unif_100x100` | $100 \times 100$ | `uniform` | **3.29x** | 0.0525 | 0.175 | 0.0681 | 0.225 | $0.0539 \pm 0.0117$ | $0.176 \pm 0.0262$ | 15794.03 | `OK` |
| `a2_ties_100x100` | $100 \times 100$ | `integer_ties` | **2.11x** | 0.0473 | 0.0941 | 0.0708 | 0.143 | $0.0457 \pm 0.0031$ | $0.0969 \pm 0.0138$ | 1.00 | `OK` |
| `a2_geom_100x100` | $100 \times 100$ | `geometric` | **1.60x** | 0.143 | 0.218 | 0.150 | 0.255 | $0.148 \pm 0.0471$ | $0.231 \pm 0.0445$ | 610058.93 | `OK` |
| `a2_rank1_100x100` | $100 \times 100$ | `rank1` | **12.33x** | 0.0601 | 0.682 | 0.0829 | 0.759 | $0.0565 \pm 0.0099$ | $0.686 \pm 0.0206$ | 20173201.47 | `OK` |
| `a2_wide_80x200` | $80 \times 200$ | `wide` | **1.89x** | 0.0351 | 0.0738 | 0.0596 | 0.148 | $0.0398 \pm 0.0139$ | $0.0722 \pm 0.0079$ | 3410.92 | `OK` |
| `a2_tall_200x80` | $200 \times 80$ | `tall` | **1.98x** | 0.0396 | 0.0799 | 0.0638 | 0.155 | $0.0415 \pm 0.0084$ | $0.0812 \pm 0.0091$ | 4329.48 | `OK` |
| `a2_max_128x128` | $128 \times 128$ | `maximize` | **3.53x** | 0.0799 | 0.284 | 0.105 | 0.362 | $0.0823 \pm 0.0079$ | $0.291 \pm 0.0325$ | 1233885.41 | `OK` |
| `a2_unif_256x256` | $256 \times 256$ | `uniform` | **3.84x** | 0.323 | 1.288 | 0.429 | 1.703 | $0.334 \pm 0.0536$ | $1.273 \pm 0.124$ | 14858.73 | `OK` |
| `a3_unif_500x500` | $500 \times 500$ | `uniform` | **4.18x** | 1.194 | 5.197 | 1.620 | 7.961 | $1.274 \pm 0.144$ | $5.307 \pm 0.382$ | 16720.22 | `OK` |
| `a3_ties_500x500` | $500 \times 500$ | `integer_ties` | **1.70x** | 0.891 | 1.489 | 1.500 | 4.307 | $0.877 \pm 0.0545$ | $1.487 \pm 0.0544$ | 0.00 | `OK` |
| `a3_geom_500x500` | $500 \times 500$ | `geometric` | **1.64x** | 5.108 | 8.412 | 5.322 | 9.315 | $5.700 \pm 2.002$ | $9.190 \pm 2.646$ | 1396753.69 | `OK` |
| `a3_wide_250x1000` | $250 \times 1000$ | `wide` | **2.46x** | 0.350 | 0.822 | 0.730 | 3.867 | $0.343 \pm 0.0283$ | $0.843 \pm 0.0596$ | 2515.07 | `OK` |
| `a3_tall_1000x250` | $1000 \times 250$ | `tall` | **2.20x** | 0.433 | 0.981 | 0.840 | 3.964 | $0.445 \pm 0.0371$ | $0.977 \pm 0.0303$ | 2394.37 | `OK` |
| `a3_unif_1000x1000` | $1000 \times 1000$ | `uniform` | **4.94x** | 5.781 | 28.217 | 7.445 | 37.404 | $5.803 \pm 0.433$ | $28.657 \pm 2.204$ | 16203.23 | `OK` |
| `a3_unif_2000x2000` | $2000 \times 2000$ | `uniform` | **4.58x** | 32.890 | 145.970 | 41.564 | 189.847 | $31.460 \pm 4.217$ | $143.384 \pm 9.534$ | 16450.52 | `OK` |
<!-- END GENERATED:ASSIGN_PIPELINE_TABLE -->

### 6.3 LSAP Scalar vs. `GOEXPERIMENT=simd` (`AllAbsLE64`, `MinReducedSkip64`, `InitReducedRow64`, and `Min2ReducedRow64`)

<!-- BEGIN GENERATED:ASSIGN_SIMD_SUMMARY -->
- **Negative controls** (`max(rows, cols) < 32` with no `>= 8x8` tall transpose and either fused square `Minimize` non-sparse path or `rows * cols < 32`, so no AVX2 kernel runs): 0 of 3 have a 95% interval excluding 1.
- **Instances where AVX2 kernels run** (`max(rows, cols) >= 32`, tall `rows > cols` with `>= 8x8`, or fallback `AllAbsLE64`/`ValidateAndNegate64` at `rows * cols >= 32`): 18 faster, 1 slower, 0 with no detectable effect, out of 19.
<!-- END GENERATED:ASSIGN_SIMD_SUMMARY -->

<!-- BEGIN GENERATED:ASSIGN_SIMD_TABLE -->
| Problem ID | Shape ($m \times n$) | `max(m, n)` | AVX2 kernels reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | :---: | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `a1_canon_4x4` | $4 \times 4$ | 4 | no (control) | identical source | 1.00x [0.93x-1.07x] | 0.0005 | 0.0005 | 11 |
| `a1_unif_10x10` | $10 \times 10$ | 10 | no (control) | identical source | 0.99x [0.95x-1.03x] | 0.0016 | 0.0016 | 11 |
| `a1_ties_20x20` | $20 \times 20$ | 20 | no (control) | identical source | 0.95x [0.89x-1.01x] | 0.0037 | 0.0038 | 11 |
| `a1_wide_16x32` | $16 \times 32$ | 32 | possible | SIMD faster | 1.07x [1.04x-1.10x] | 0.0038 | 0.0035 | 11 |
| `a1_tall_32x16` | $32 \times 16$ | 32 | possible | SIMD faster | 1.06x [1.01x-1.11x] | 0.0036 | 0.0033 | 11 |
| `a1_sparse_24x24` | $24 \times 24$ | 24 | possible | SIMD slower | 0.89x [0.85x-0.93x] | 0.0062 | 0.0067 | 11 |
| `a2_unif_64x64` | $64 \times 64$ | 64 | possible | SIMD faster | 1.16x [1.12x-1.20x] | 0.0284 | 0.0247 | 11 |
| `a2_unif_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.21x [1.11x-1.31x] | 0.0525 | 0.0446 | 11 |
| `a2_ties_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.35x [1.05x-1.72x] | 0.0473 | 0.0319 | 11 |
| `a2_geom_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.48x [1.14x-1.91x] | 0.143 | 0.0899 | 11 |
| `a2_rank1_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.15x [1.09x-1.22x] | 0.0601 | 0.0503 | 11 |
| `a2_wide_80x200` | $80 \times 200$ | 200 | possible | SIMD faster | 1.35x [1.12x-1.63x] | 0.0351 | 0.0282 | 11 |
| `a2_tall_200x80` | $200 \times 80$ | 200 | possible | SIMD faster | 1.30x [1.16x-1.47x] | 0.0396 | 0.0314 | 11 |
| `a2_max_128x128` | $128 \times 128$ | 128 | possible | SIMD faster | 1.28x [1.21x-1.36x] | 0.0799 | 0.0636 | 11 |
| `a2_unif_256x256` | $256 \times 256$ | 256 | possible | SIMD faster | 1.53x [1.43x-1.64x] | 0.323 | 0.204 | 11 |
| `a3_unif_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 1.64x [1.49x-1.81x] | 1.194 | 0.798 | 5 |
| `a3_ties_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 1.84x [1.05x-3.23x] | 0.891 | 0.406 | 5 |
| `a3_geom_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.53x [2.32x-2.75x] | 5.108 | 1.904 | 5 |
| `a3_wide_250x1000` | $250 \times 1000$ | 1000 | possible | SIMD faster | 1.76x [1.63x-1.91x] | 0.350 | 0.204 | 5 |
| `a3_tall_1000x250` | $1000 \times 250$ | 1000 | possible | SIMD faster | 1.63x [1.52x-1.75x] | 0.433 | 0.253 | 5 |
| `a3_unif_1000x1000` | $1000 \times 1000$ | 1000 | possible | SIMD faster | 1.64x [1.59x-1.70x] | 5.781 | 3.514 | 5 |
| `a3_unif_2000x2000` | $2000 \times 2000$ | 2000 | possible | SIMD faster | 1.55x [1.48x-1.62x] | 32.890 | 21.287 | 5 |
<!-- END GENERATED:ASSIGN_SIMD_TABLE -->

## 7. Production Binary Footprint and Linker Dead-Code Elimination

Standalone `CGO_ENABLED=0` binaries compiled across the four canonical `goblin/assign` and `goblin` build profiles (`bench/results/goblin_binary_size.json`), verifying that unreferenced `WithCertified`, `WithVIPRTrace`, `encoding/json`, and (in `goblin/assign`) `math/big` symbols are eliminated by the Go linker:

<!-- BEGIN GENERATED:BINARY_SIZE_TABLE -->
| Profile | Default Raw / Stripped (KiB) | `GOEXPERIMENT=simd` Raw / Stripped (KiB) | Stripped Delta vs. Default | `goblin` Text (KiB) | `math/big` Syms | `encoding/json` Syms | `VIPR` Syms | `Certif` Syms |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `assign` default (`LinearSum` + `SolveInto`) | 2822.7 / **1768.2** | 2858.1 / **1832.2** | baseline | 118.7 | `0` | `0` | `0` | `0` |
| `assign` certified (`+ assign.WithCertified(true)`) | 2943.0 / **1844.2** | 2980.7 / **1916.2** | +76.0 KiB (+4.3%) | 177.2 | `0` | `0` | `0` | `17` |
| `goblin` default (`Model.Solve`, `DefaultOptions`) | 5936.2 / **3796.2** | 5831.1 / **3816.2** | baseline | 1178.4 | `130` | `0` | `0` | `0` |
| `goblin` certified + VIPR (`+ WithCertified + WithVIPRTrace`) | 7510.3 / **4848.2** | 7357.0 / **4864.2** | +1052.0 KiB (+27.7%) | 1799.9 | `159` | `0` | `237` | `21` |
<!-- END GENERATED:BINARY_SIZE_TABLE -->

## 8. Combinatorial Group-Item Allocation (Automatic `Model.Solve` Dispatch vs. Pure Branch-and-Cut)

The 13-family combinatorial MAD corpus (`testdata/mad_corpus/manifest.json`; 131 randomized trials across the `pmad_base_g10_i2` base instance with exact Trial-0 optimum `24137`, 8 PMAD families across $G \in \{6, 10, 20\}$, $I \in \{4..12\}$, and $\lambda \in \{0.25, 1.0\}$, plus 4 random-weight controls) evaluates default `Model.Solve` (automatic algebraic MAD detection routed to `internal/mad`, alongside internal `StrategyDP` and `StrategyBruteForce` breakdowns when DFS states are at most `250,000`) against 250 ms-capped pure Branch-and-Cut (`WithCombinatorialSearch(false)` on `BackendGo`, in-process `BackendCBC`, and Python `PuLP + CBC` subprocess execution) with `1e-9` combinatorial parity and `[BestBound, Incumbent]` containment.

### 8.1 Aggregate Combinatorial MAD Summary

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Auto Trial (Med) Sum (ms) | DP Trial (Med) Sum (ms) | DFS Trial (Med) Sum (ms) | MILP Go Trial (Med) Sum (ms) [Opt] | In-Process CBC Trial (Med) Sum (ms) [Opt] | Python PuLP+CBC Trial (Med) Sum (ms) [Opt] | Equal-Family `MILP Go / Auto` [95% CI] | Equal-Family `CBC / Auto` [95% CI] | Equal-Family `Python / Auto` [95% CI] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| PMAD base (`G = 10, I = 2`) | 1 (11) | 0.402 (0.0334) | 0.111 (0.0095) | 1.014 (0.0899) | 914.4 (16.4) [8/11] | 729.6 (65.0) [11/11] | 1624.1 (180.6) [11/11] | **794.9x** | **1698.7x** | **3432.6x** |
| PMAD small & medium (`I <= 10`) | 6 (66) | 94.081 (8.532) | 91.383 (8.314) | 398.404 (36.120) [2/6] | 15670.2 (1500.5) [9/66] | 12758.2 (1166.5) [27/66] | 16029.9 (1458.4) [23/66] | **430.2x** [82.4x-2245.6x] | **310.7x** [86.7x-1113.4x] | **436.0x** [94.4x-2013.4x] |
| PMAD large (`I = 12`) | 2 (10) | 288.855 (57.833) | 287.080 (57.329) | skip (>250k) | 2502.4 (500.4) [0/10] | 2545.0 (508.2) [0/10] | 2758.9 (551.0) [0/10] | **9.3x** [0.1x-1319.9x] | **9.5x** [0.1x-1208.0x] | **10.3x** [0.1x-945.5x] |
| Random-weight MAD controls (`I <= 12`) | 4 (44) | 4.883 (0.437) | 4.065 (0.369) | 299.875 (27.126) | 2222.0 (261.0) [39/44] | 3889.5 (373.5) [35/44] | 5043.2 (510.1) [34/44] | **124.1x** [22.0x-699.3x] | **610.9x** [292.6x-1275.5x] | **1194.2x** [551.4x-2586.3x] |
| **All 13 combinatorial MAD families** | 13 (131) | 388.220 (66.836) | 382.638 (66.020) | 699.293 (63.336) [7/13] | 21309.0 (2278.3) [56/131] | 19922.3 (2113.1) [73/131] | 25456.2 (2700.1) [68/131] | **170.6x** [55.8x-521.7x] | **254.9x** [88.4x-735.2x] | **391.5x** [117.1x-1308.4x] |
<!-- END GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->

### 8.2 Full 13-Family Combinatorial MAD Pipeline Comparison

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
| Problem ID | $G \times I \times T$ | $\lambda$ | Auto Strategy | Auto Med (ms) | DP Med (ms) | DFS Med (ms) | MILP Go 250 ms | In-Process CBC 250 ms | Python PuLP+CBC 250 ms | Trial 0 Obj | Parity |
| :--- | :---: | ---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `pmad_base_g10_i2` | $10 \times 2 \times 6$ | 1.00 | `DP` | 0.0334 | 0.0095 | 0.0899 | 16.41 (8/11 opt) | 64.96 (`Optimal`) | 180.63 (`Optimal`) | 24137.0 | `OK` |
| `pmad_g6_i6_lam025` | $6 \times 6 \times 6$ | 0.25 | `DP` | 0.112 | 0.0852 | 27.234 | 250.02 (5/11 opt) | 100.70 (`Optimal`) | 179.44 (`Optimal`) | 13259.5 | `OK` |
| `pmad_g6_i10_lam10` | $6 \times 10 \times 6$ | 1.00 | `DP` | 2.712 | 2.673 | skip (>250k) | 250.10 (`TimeLimit`) | 252.13 (1/11 opt) | 275.16 (`TimeLimit`) | 14018.0 | `OK` |
| `pmad_g6_i12_lam025` | $6 \times 12 \times 6$ | 0.25 | `DP` | 18.018 | 17.794 | skip (>250k) | 250.13 (`TimeLimit`) | 252.17 (`TimeLimit`) | 265.84 (`TimeLimit`) | 9787.0 | `OK` |
| `pmad_g10_i4_lam025` | $10 \times 4 \times 6$ | 0.25 | `DP` | 0.0664 | 0.0337 | 8.886 | 250.03 (4/11 opt) | 54.19 (`Optimal`) | 150.67 (`Optimal`) | 23954.0 | `OK` |
| `pmad_g10_i8_lam10` | $10 \times 8 \times 6$ | 1.00 | `DP` | 0.752 | 0.707 | skip (>250k) | 250.09 (`TimeLimit`) | 252.93 (3/11 opt) | 282.43 (`TimeLimit`) | 21928.0 | `OK` |
| `pmad_g10_i10_lam025` | $10 \times 10 \times 6$ | 0.25 | `DP` | 4.581 | 4.555 | skip (>250k) | 250.10 (`TimeLimit`) | 252.54 (1/11 opt) | 284.05 (1/11 opt) | 22570.0 | `OK` |
| `pmad_g20_i6_lam10` | $20 \times 6 \times 6$ | 1.00 | `DP` | 0.309 | 0.259 | skip (>250k) | 250.19 (`TimeLimit`) | 253.97 (`TimeLimit`) | 286.63 (`TimeLimit`) | 43530.0 | `OK` |
| `pmad_g20_i12_lam10` | $20 \times 12 \times 6$ | 1.00 | `DP` | 39.815 | 39.534 | skip (>250k) | 250.27 (`TimeLimit`) | 256.00 (`TimeLimit`) | 285.14 (`TimeLimit`) | 38256.0 | `OK` |
| `mad_comb_rand_g2_i4` | $2 \times 4 \times 6$ | 0.00 | `BruteForce` | 0.0159 | 0.0037 | 0.0021 | 0.52 (`Optimal`) | 10.61 (`Optimal`) | 35.03 (`Optimal`) | 4601.0 | `OK` |
| `mad_comb_rand_g2_i8` | $2 \times 8 \times 6$ | 0.00 | `BruteForce` | 0.0348 | 0.0305 | 0.0187 | 3.12 (`Optimal`) | 13.25 (`Optimal`) | 44.73 (`Optimal`) | 5975.0 | `OK` |
| `mad_comb_rand_g3_i9` | $3 \times 9 \times 6$ | 0.00 | `DP` | 0.0646 | 0.0431 | 0.256 | 17.57 (`Optimal`) | 98.19 (`Optimal`) | 166.87 (`Optimal`) | 7720.0 | `OK` |
| `mad_comb_rand_g4_i12` | $4 \times 12 \times 6$ | 0.00 | `DP` | 0.321 | 0.291 | 26.850 | 239.75 (6/11 opt) | 251.42 (2/11 opt) | 263.47 (1/11 opt) | 7905.0 | `OK` |
<!-- END GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
