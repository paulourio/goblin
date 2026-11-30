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
- **Unified telemetry source**: fingerprint `a62448cc190e31bc` (working tree on top of commit `5dab82823882c44761987fc3e07cd201eb8e2f38`), Go toolchains default `go1.27.3-X:nodwarf5` and SIMD `go1.27.3-X:simd`, Linux kernel `6.18.64-gentoo-r1-x86_64`; the documentation gate rejects any telemetry file whose commit, fingerprint, toolchain SIMD mode, or kernel differs.
- **CPU affinity**: goblin `2`; Python + CBC `2`; Python + SciPy `2`.
- **Python MILP reference**: PuLP `4.2.0`, `CBC devel (git:c1c171ec)` (`cbc`, SHA-256 `0be2af228dd0056d`, `ratioGap=1e-6`, `allowableGap=1e-6`).
- **Python LSAP reference**: SciPy `1.18.1` (`scipy.optimize.linear_sum_assignment`, C++ `rectangular_lsap`), NumPy `2.5.4`.
- **CBC subprocess spawn floor**: 6.98 ms median on a 1-variable MILP and 6.74 ms median on a 1-variable LP (measured separately for provenance; summary tables report unadjusted wall times and paired ratios without floor subtraction).
- **goblin `WithCBC()` backend**: COIN-OR CBC/CLP `devel` (commit `c1c171ec`, vendored in `third_party/Cbc` and built with `-O3 -DNDEBUG`), linked in-process through `cgo` when built with `-tags cbc` (`gb.WithCBC()`). Both Python `PuLP + CBC` and in-process `BackendCBC` run the same `c1c171ec` solver stack at matching `1e-6` relative and absolute MIP gap tolerances; untouched default settings map `MaxCutPasses` to `passC = 30` on `BackendCBC`, neither backend caps nodes by default, and both honor explicit `WithMaxNodes` and `WithMaxCutPasses` overrides.
<!-- END GENERATED:PROVENANCE -->

## 2. Aggregate Workload Tier Summary

Tier 1 micro-models are dominated by Python subprocess spawn overhead, and the planted-gap MAD family is constructed so that root heuristics close the gap without branching; the bold row isolates solver-dominated Tier 2 and Tier 3 non-planted MILPs across paired trial instances.

<!-- BEGIN GENERATED:TIER_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `Py / Go` GeoMean [Clustered 95% CI] | Pooled Trial `Py / Go` | Equal-Family `Go / CBC` | `Go` Trial (Med) Sum (ms) | `CBC` Trial (Med) Sum (ms) | `Py` Trial (Med) Sum (ms) | Per-Instance `Py / Go` Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Canonical micro-models (`N <= 26`, spawn-dominated) | 10 (110) | **408.43x** [185.36x-899.93x] | 408.43x | 0.05x | 8.8 (0.7) | 150.7 (14.2) | 1115.3 (104.7) | 674.14x [40.94x-1780.91x] |
| Tier 2: Target p90 MILPs (`30 <= N <= 84`) | 13 (143) | **19.97x** [11.86x-33.62x] | 19.97x | 0.18x | 544.3 (35.9) | 1697.9 (152.1) | 4405.5 (427.9) | 23.95x [1.20x-163.23x] |
| Tier 3: Large tail MILPs (`145 <= N <= 4036`) | 8 (40) | **9.82x** [4.55x-21.22x] | 9.82x | 0.27x | 881.5 (163.0) | 2520.9 (514.0) | 6248.2 (1073.8) | 9.66x [1.05x-71.46x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **12.54x** [7.35x-21.40x] | 13.82x | 0.22x | 1105.2 (153.0) | 2886.8 (379.1) | 6848.9 (997.2) | 13.24x [1.20x-163.23x] |
| Tier 3 non-MAD MILPs | 4 (20) | **7.41x** [1.26x-43.66x] | 7.41x | 0.29x | 569.5 (117.8) | 1247.1 (231.9) | 2817.6 (602.8) | 5.27x [1.43x-71.46x] |
| Planted-gap MAD family (zero root LP gap by design) | 8 (64) | **27.58x** [12.04x-63.18x] | 36.53x | 0.17x | 321.5 (46.0) | 1344.4 (288.1) | 3916.8 (514.9) | 38.99x [1.05x-144.36x] |
| Random-weight MAD (negative controls) | 3 (33) | **16.03x** [0.75x-341.09x] | 16.03x | 0.19x | 319.0 (21.5) | 950.5 (95.5) | 2259.1 (249.2) | 13.78x [1.20x-112.42x] |
| All non-planted families (Tiers 1-3) | 23 (229) | **51.80x** [21.36x-125.63x] | 63.52x | 0.12x | 1113.0 (153.7) | 3025.1 (392.1) | 7852.2 (1091.5) | 46.50x [1.20x-1780.91x] |
| All 31 synthetic corpus families | 31 (293) | **44.02x** [22.42x-86.46x] | 56.29x | 0.13x | 1434.6 (199.6) | 4369.5 (680.2) | 11769.0 (1606.4) | 43.57x [1.05x-1780.91x] |
<!-- END GENERATED:TIER_SUMMARY_TABLE -->

### 2.1 Pure-Go vs. In-Process C++ CBC Aggregate Summary

Comparing `BackendGo` directly against in-process `BackendCBC` removes Python MPS formatting and subprocess spawn overhead across the same five workload subsets:

<!-- BEGIN GENERATED:CBC_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `BackendCBC / BackendGo` Total [Clustered 95% CI] | Equal-Family `BackendCBC / BackendGo` Solve [Clustered 95% CI] | `BackendGo` Trial (Med) Sum (ms) | `BackendCBC` Trial (Med) Sum (ms) | Per-Instance `CBC / Go` Total Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Micro-models (`N <= 26`) | 10 (110) | **21.78x** [9.67x-49.05x] | **43.06x** [13.87x-133.73x] | 8.8 (0.7) | 150.7 (14.2) | 15.94x [3.64x-136.22x] |
| Tier 2: Medium MILPs (`30 <= N <= 84`) | 13 (143) | **5.55x** [4.07x-7.56x] | **6.23x** [4.31x-9.00x] | 544.3 (35.9) | 1697.9 (152.1) | 5.71x [0.54x-41.47x] |
| Tier 3: Large MILPs (`145 <= N <= 4036`) | 8 (40) | **3.76x** [2.10x-6.74x] | **4.15x** [2.23x-7.72x] | 881.5 (163.0) | 2520.9 (514.0) | 3.83x [0.40x-14.64x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **4.60x** [3.14x-6.74x] | **4.88x** [3.21x-7.43x] | 1105.2 (153.0) | 2886.8 (379.1) | 4.98x [0.54x-41.47x] |
| All 31 synthetic families | 31 (293) | **7.80x** [5.27x-11.56x] | **10.46x** [6.19x-17.67x] | 1434.6 (199.6) | 4369.5 (680.2) | 7.31x [0.40x-136.22x] |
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
| `t1_std_lp` | 3 | 3 | **910.5x** [671.8x-1071.4x] | 0.01 | 6.60 | 0.00 | 6.54 | 0.003 | 0.059 | `OK` |
| `t1_std_lp_max` | 3 | 3 | **990.3x** [714.1x-1246.5x] | 0.01 | 6.42 | 0.00 | 6.36 | 0.003 | 0.056 | `OK` |
| `t1_std_mip` | 3 | 3 | **878.2x** [676.4x-1099.6x] | 0.01 | 7.50 | 0.00 | 7.44 | 0.003 | 0.059 | `OK` |
| `t1_mip_float_obj` | 3 | 3 | **942.9x** [681.5x-1062.9x] | 0.01 | 7.77 | 0.00 | 7.71 | 0.003 | 0.064 | `OK` |
| `t1_whiskas` | 6 | 5 | **543.6x** [409.7x-661.8x] | 0.01 | 6.30 | 0.01 | 6.23 | 0.006 | 0.075 | `OK` |
| `t1_furniture` | 2 | 3 | **315.8x** [91.1x-1127.2x] | 0.02 | 9.04 | 0.02 | 8.97 | 0.004 | 0.068 | `OK` |
| `t1_knapsack_12` | 12 | 3 | **105.5x** [56.5x-318.5x] | 0.12 | 10.28 | 0.11 | 10.10 | 0.009 | 0.102 | `OK` |
| `t1_infeasible_mip` | 2 | 1 | **1280.4x** [973.3x-1780.9x] | 0.00 | 6.79 | 0.00 | 6.73 | 0.005 | 0.058 | `OK` |
| `t1_mad_g2_i4` | 26 | 34 | **113.7x** [66.9x-144.4x] | 0.08 | 10.35 | 0.05 | 10.12 | 0.032 | 0.231 | `OK` |
| `t1_mad_rand_g2_i4` | 26 | 34 | **65.6x** [40.9x-112.4x] | 0.48 | 33.61 | 0.46 | 33.37 | 0.029 | 0.238 | `OK` |
| `t2_mkp_30` | 30 | 6 | **10.1x** [5.2x-14.5x] | 2.38 | 27.83 | 2.36 | 27.64 | 0.019 | 0.178 | `OK` |
| `t2_mkp_50` | 50 | 8 | **5.1x** [2.6x-32.0x] | 5.18 | 18.01 | 5.14 | 17.74 | 0.032 | 0.262 | `OK` |
| `t2_cflp_36` | 36 | 11 | **56.9x** [23.8x-163.2x] | 0.19 | 10.48 | 0.17 | 10.26 | 0.020 | 0.186 | `OK` |
| `t2_cflp_49` | 49 | 13 | **31.4x** [18.4x-78.1x] | 0.42 | 11.13 | 0.37 | 10.90 | 0.033 | 0.217 | `OK` |
| `t2_gap_45` | 45 | 13 | **18.8x** [4.3x-69.1x] | 0.93 | 15.29 | 0.91 | 15.08 | 0.026 | 0.210 | `OK` |
| `t2_lotsizing_48` | 48 | 32 | **11.7x** [5.0x-30.6x] | 3.79 | 69.41 | 3.73 | 69.17 | 0.032 | 0.242 | `OK` |
| `t2_binpack_44` | 44 | 14 | **13.4x** [5.6x-26.3x] | 1.05 | 14.46 | 1.02 | 14.24 | 0.024 | 0.209 | `OK` |
| `t2_setcover_50` | 50 | 20 | **45.9x** [6.8x-119.9x] | 0.23 | 12.23 | 0.15 | 11.89 | 0.038 | 0.327 | `OK` |
| `t2_mad_g2_i8` | 34 | 38 | **62.1x** [55.9x-68.9x] | 0.17 | 10.48 | 0.13 | 10.18 | 0.036 | 0.303 | `OK` |
| `t2_mad_g3_i9` | 54 | 54 | **50.9x** [29.6x-69.4x] | 0.18 | 11.07 | 0.13 | 10.64 | 0.056 | 0.433 | `OK` |
| `t2_mad_g4_i12` | 84 | 72 | **32.2x** [29.1x-37.7x] | 0.38 | 11.97 | 0.30 | 11.37 | 0.082 | 0.619 | `OK` |
| `t2_mad_rand_g2_i8` | 34 | 38 | **9.3x** [3.6x-24.6x] | 3.67 | 48.59 | 3.58 | 48.28 | 0.047 | 0.308 | `OK` |
| `t2_mad_rand_g3_i9` | 54 | 54 | **6.8x** [1.2x-28.7x] | 17.36 | 166.98 | 17.29 | 166.54 | 0.073 | 0.437 | `OK` |
| `t3_mkp_200` | 200 | 8 | **4.3x** [3.2x-5.5x] | 23.81 | 115.41 | 23.72 | 114.79 | 0.109 | 0.620 | `OK` |
| `t3_cflp_300` | 300 | 34 | **32.6x** [8.1x-71.5x] | 6.34 | 250.70 | 6.24 | 249.79 | 0.109 | 0.926 | `OK` |
| `t3_lotsizing_504` | 504 | 336 | **2.5x** [1.4x-4.5x] | 79.61 | 155.77 | 79.36 | 153.92 | 0.251 | 1.861 | `OK` |
| `t3_sched_1000` | 1000 | 100 | **8.7x** [4.1x-14.7x] | 8.05 | 80.93 | 7.69 | 77.96 | 0.338 | 2.804 | `OK` |
| `t3_mad_g5_i20` | 145 | 95 | **30.6x** [21.0x-39.4x] | 0.57 | 19.43 | 0.44 | 18.29 | 0.134 | 1.050 | `OK` |
| `t3_mad_g6_i30` | 234 | 120 | **16.6x** [10.7x-24.9x] | 1.02 | 19.32 | 0.80 | 17.50 | 0.223 | 1.804 | `OK` |
| `t3_mad_g10_i100` | 1090 | 250 | **5.6x** [1.1x-12.6x] | 8.51 | 61.05 | 7.48 | 53.44 | 1.715 | 8.324 | `OK` |
| `t3_mad_g4_i1000` | 4036 | 1060 | **10.1x** [4.5x-24.4x] | 35.04 | 371.21 | 29.94 | 336.80 | 4.363 | 35.571 | `OK` |
<!-- END GENERATED:FULL_PIPELINE_TABLE -->

## 4. Scalar vs. `GOEXPERIMENT=simd` Build

Ratios are geometric means of per-trial `scalar / SIMD` solve times over the same instances, with 95% t-intervals on the log ratios. "Reachable" is a necessary condition only: the AVX2 `Dot64`/`Axpy64`/`Scale64` paths need a slice of length at least 32, which requires `n + m >= 32`.

<!-- BEGIN GENERATED:SIMD_SUMMARY -->
- **Negative controls** (`n + m < 32`, no AVX2 kernel can run): 4 of 8 have a 95% interval excluding 1. Observed shifts on these micro-models reflect binary code layout and run-to-run variance under `GOEXPERIMENT=simd`, not vector execution.
- **Instances where AVX2 can run**: 2 faster, 1 slower, 20 with no detectable effect, out of 23.
<!-- END GENERATED:SIMD_SUMMARY -->

<!-- BEGIN GENERATED:SIMD_EFFECT_TABLE -->
| Problem ID | `n + m` | AVX2 `Dot64`/`Axpy64` reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `t1_std_lp` | 6 | no (control) | identical source | 0.89x [0.71x-1.11x] | 0.003 | 0.004 | 11 |
| `t1_std_lp_max` | 6 | no (control) | identical source | 0.95x [0.89x-1.01x] | 0.003 | 0.003 | 11 |
| `t1_std_mip` | 6 | no (control) | identical source | 0.91x [0.80x-1.03x] | 0.004 | 0.005 | 11 |
| `t1_mip_float_obj` | 6 | no (control) | identical source | 1.06x [0.98x-1.14x] | 0.004 | 0.004 | 11 |
| `t1_whiskas` | 11 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.95x [0.92x-0.99x] | 0.005 | 0.005 | 11 |
| `t1_furniture` | 5 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.88x [0.82x-0.94x] | 0.016 | 0.019 | 11 |
| `t1_knapsack_12` | 15 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.83x [0.77x-0.90x] | 0.106 | 0.128 | 11 |
| `t1_infeasible_mip` | 3 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.74x [0.65x-0.85x] | 0.000 | 0.000 | 11 |
| `t1_mad_g2_i4` | 60 | possible | no detectable effect | 0.89x [0.64x-1.24x] | 0.049 | 0.067 | 11 |
| `t1_mad_rand_g2_i4` | 60 | possible | no detectable effect | 1.01x [0.99x-1.04x] | 0.456 | 0.458 | 11 |
| `t2_mkp_30` | 36 | possible | no detectable effect | 0.99x [0.95x-1.03x] | 2.358 | 2.412 | 11 |
| `t2_mkp_50` | 58 | possible | no detectable effect | 0.99x [0.96x-1.02x] | 5.141 | 5.057 | 11 |
| `t2_cflp_36` | 47 | possible | no detectable effect | 1.01x [0.99x-1.04x] | 0.166 | 0.150 | 11 |
| `t2_cflp_49` | 62 | possible | no detectable effect | 0.98x [0.91x-1.07x] | 0.374 | 0.377 | 11 |
| `t2_gap_45` | 58 | possible | no detectable effect | 1.00x [0.96x-1.04x] | 0.908 | 0.857 | 11 |
| `t2_lotsizing_48` | 80 | possible | no detectable effect | 1.03x [0.99x-1.06x] | 3.727 | 3.577 | 11 |
| `t2_binpack_44` | 58 | possible | SIMD slower | 0.94x [0.89x-0.99x] | 1.021 | 1.082 | 11 |
| `t2_setcover_50` | 70 | possible | no detectable effect | 0.96x [0.85x-1.09x] | 0.146 | 0.183 | 11 |
| `t2_mad_g2_i8` | 72 | possible | no detectable effect | 0.97x [0.93x-1.01x] | 0.132 | 0.134 | 11 |
| `t2_mad_g3_i9` | 108 | possible | no detectable effect | 0.91x [0.79x-1.06x] | 0.128 | 0.159 | 11 |
| `t2_mad_g4_i12` | 156 | possible | no detectable effect | 1.01x [0.98x-1.04x] | 0.296 | 0.296 | 11 |
| `t2_mad_rand_g2_i8` | 72 | possible | no detectable effect | 1.03x [0.98x-1.08x] | 3.583 | 3.063 | 11 |
| `t2_mad_rand_g3_i9` | 108 | possible | no detectable effect | 1.00x [0.96x-1.04x] | 17.288 | 17.169 | 11 |
| `t3_mkp_200` | 208 | possible | SIMD faster | 1.05x [1.03x-1.06x] | 23.723 | 23.070 | 5 |
| `t3_cflp_300` | 334 | possible | no detectable effect | 0.97x [0.86x-1.09x] | 6.236 | 6.578 | 5 |
| `t3_lotsizing_504` | 840 | possible | no detectable effect | 1.01x [1.00x-1.01x] | 79.358 | 78.970 | 5 |
| `t3_sched_1000` | 1100 | possible | no detectable effect | 1.01x [0.95x-1.07x] | 7.695 | 7.918 | 5 |
| `t3_mad_g5_i20` | 240 | possible | no detectable effect | 0.94x [0.85x-1.04x] | 0.437 | 0.485 | 5 |
| `t3_mad_g6_i30` | 354 | possible | no detectable effect | 0.99x [0.67x-1.47x] | 0.802 | 0.814 | 5 |
| `t3_mad_g10_i100` | 1340 | possible | no detectable effect | 0.96x [0.86x-1.07x] | 7.477 | 7.612 | 5 |
| `t3_mad_g4_i1000` | 5096 | possible | SIMD faster | 1.09x [1.01x-1.17x] | 29.935 | 27.725 | 5 |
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
| `t1_furniture` | **0.02** (1 / 0) | 0.01 (1 / 0) | 0.02 (1) | 0.01 (1) | 0.003 | 1075.00 | 1075.00 |
| `t1_knapsack_12` | **0.11** (1 / 8) | 0.13 (2 / 8) | 0.17 (18) | 0.25 (35) | 0.008 | 513.24 | 578.65 |
| `t1_infeasible_mip` | **0.00** (0 / 0) | 0.00 (0 / 0) | 0.00 (0) | 0.00 (0) | 0.001 | 0.00 | 1.50 |
| `t1_mad_g2_i4` | **0.05** (1 / 0) | 0.05 (1 / 0) | 0.08 (1) | 0.60 (4) | 0.088 | 2400.00 | 2400.00 |
| `t1_mad_rand_g2_i4` | **0.46** (2 / 0) | 0.58 (12 / 0) | 0.58 (12) | 0.79 (109) | 0.107 | 4601.00 | 4257.00 |
| `t2_mkp_30` | **2.36** (5 / 9) | 3.31 (40 / 9) | 1.17 (51) | 1.09 (61) | 0.033 | 1917.24 | 1966.92 |
| `t2_mkp_50` | **5.14** (1 / 4) | 15.17 (2 / 4) | 5.87 (118) | 5.35 (111) | 0.045 | 2620.01 | 2648.37 |
| `t2_cflp_36` | **0.17** (1 / 2) | 0.24 (3 / 2) | 0.18 (7) | 0.19 (7) | 0.026 | 801.17 | 781.97 |
| `t2_cflp_49` | **0.37** (1 / 10) | 0.69 (4 / 10) | 0.37 (9) | 0.34 (9) | 0.039 | 909.02 | 827.30 |
| `t2_gap_45` | **0.91** (1 / 9) | 0.57 (1 / 9) | 1.82 (41) | 2.15 (60) | 0.031 | 195.18 | 178.04 |
| `t2_lotsizing_48` | **3.73** (2 / 37) | 7.28 (25 / 37) | 3.35 (162) | 3.89 (199) | 0.063 | 2245.81 | 2052.34 |
| `t2_binpack_44` | **1.02** (2 / 6) | 1.50 (5 / 6) | 9.19 (772) | 29.92 (1941) | 0.032 | 30.32 | 29.30 |
| `t2_setcover_50` | **0.15** (1 / 6) | 0.40 (2 / 6) | 0.72 (6) | 0.69 (6) | 0.035 | 58.10 | 56.84 |
| `t2_mad_g2_i8` | **0.13** (1 / 0) | 0.91 (8 / 0) | 0.81 (8) | 0.79 (9) | 0.110 | 2400.00 | 2400.00 |
| `t2_mad_g3_i9` | **0.13** (1 / 0) | 0.14 (2 / 0) | 0.13 (2) | 2.83 (13) | 0.259 | 4800.00 | 4800.00 |
| `t2_mad_g4_i12` | **0.30** (1 / 0) | 3.51 (22 / 0) | 3.16 (22) | 5.80 (23) | 0.365 | 8000.00 | 8000.00 |
| `t2_mad_rand_g2_i8` | **3.58** (43 / 0) | 3.15 (112 / 0) | 3.06 (112) | 3.88 (45) | 0.158 | 5975.00 | 5894.00 |
| `t2_mad_rand_g3_i9` | **17.29** (196 / 0) | 33.05 (188 / 0) | 33.19 (188) | 86.98 (682) | 0.296 | 7720.00 | 6060.00 |
| `t3_mkp_200` | **23.72** (250 / 14) | 108.75 (1135 / 16) | 226.36 (5000, `NodeLimit`) | 209.53 (5000, `NodeLimit`) | 0.132 | 12906.80 | 12955.46 |
| `t3_cflp_300` | **6.24** (1 / 28) | 18.78 (54 / 34) | 9.50 (116) | 9.14 (118) | 0.171 | 2187.30 | 2081.53 |
| `t3_lotsizing_504` | **79.36** (2 / 206) | 119.77 (376 / 206) | 250.06 (2794, `TimeLimit`) | 250.10 (2911, `TimeLimit`) | 0.773 | 13120.44 | 10518.99 |
| `t3_sched_1000` | **7.69** (31 / 55) | 27.32 (87 / 53) | 250.13 (1739, `TimeLimit`) | 250.13 (1752, `TimeLimit`) | 0.244 | 46818.28 | 46971.09 |
| `t3_mad_g5_i20` | **0.44** (1 / 0) | 3.13 (17 / 0) | 2.81 (17) | 0.51 (1) | 0.653 | 12000.00 | 12000.00 |
| `t3_mad_g6_i30` | **0.80** (1 / 0) | 8.98 (58 / 0) | 8.98 (58) | 14.53 (74) | 1.593 | 16800.00 | 16800.00 |
| `t3_mad_g10_i100` | **7.48** (2 / 0) | 22.36 (25 / 0) | 20.88 (25) | 250.17 (157, `TimeLimit`) | 2.584 | 88000.00 | 88000.00 |
| `t3_mad_g4_i1000` | **29.94** (1 / 0) | 32.62 (2 / 0) | 31.32 (2) | 251.02 (9, `TimeLimit`) | 57.206 | 208000.00 | 208000.00 |
<!-- END GENERATED:FULL_CHECKPOINT_TABLE -->

## 6. Linear Sum Assignment (`goblin/assign` vs. `scipy.optimize.linear_sum_assignment`)

The 22-family synthetic Linear Sum Assignment corpus (`testdata/assign_corpus/manifest.json`; 11 randomized trials per family for Tiers 1-2 and 5 for Tier 3, 200 instances in total) compares pure-Go `assign.LinearSumFlat` against SciPy's C++ `rectangular_lsap` extension in warm state on bit-identical `float64` cost matrices, timing `linear_sum_assignment` without post-solve NumPy array gather overhead.

### 6.1 Aggregate LSAP Tier Summary

<!-- BEGIN GENERATED:ASSIGN_TIER_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `SciPy Solve / goblin` GeoMean [Clustered 95% CI] | Pooled Trial `SciPy Solve / goblin` | Equal-Family `SciPy Total / goblin` | `goblin` Solve Trial (Med) Sum (ms) | SciPy Solve Trial (Med) Sum (ms) | Per-Instance `SciPy Solve / goblin` Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Micro/Small (`N <= 32`) | 6 (66) | **1.52x** [1.20x-1.92x] | 1.52x | 4.50x | 0.214 (0.0192) | 0.312 (0.0285) | 1.57x [0.84x-2.99x] |
| Tier 2: Medium / Target p90 (`64 <= N <= 256`) | 9 (99) | **2.88x** [1.77x-4.70x] | 2.88x | 2.71x | 9.323 (0.816) | 32.616 (2.958) | 2.55x [0.85x-16.41x] |
| Tier 3: Large Tail (`500 <= N <= 2000`) | 7 (35) | **2.86x** [1.87x-4.37x] | 2.86x | 3.82x | 232.244 (46.718) | 961.738 (192.213) | 2.53x [1.52x-6.13x] |
| Square families ($m = n$) | 16 (146) | **2.73x** [2.00x-3.73x] | 2.66x | 3.67x | 236.969 (46.703) | 983.814 (193.245) | 2.14x [0.85x-16.41x] |
| Rectangular families ($m \neq n$, wide and tall) | 6 (54) | **1.74x** [1.24x-2.43x] | 1.62x | 2.99x | 4.811 (0.850) | 10.853 (1.954) | 1.81x [0.84x-2.58x] |
| Degenerate / structured (ties, rank-1, geometric, sparse) | 7 (65) | **2.24x** [1.12x-4.49x] | 2.36x | 2.75x | 35.761 (6.339) | 65.521 (11.038) | 1.79x [0.85x-16.41x] |
| **All 22 synthetic LSAP families** | 22 (200) | **2.41x** [1.88x-3.09x] | 2.33x | 3.47x | 241.781 (47.553) | 994.667 (195.199) | 2.02x [0.84x-16.41x] |
<!-- END GENERATED:ASSIGN_TIER_SUMMARY_TABLE -->

### 6.2 Full 22-Family LSAP Pipeline Comparison

<!-- BEGIN GENERATED:ASSIGN_PIPELINE_TABLE -->
| Problem ID | Shape ($m \times n$) | Family | Paired `SciPy Solve / goblin` | GoSolve Med (ms) | SciPySolve Med (ms) | GoTotal Med (ms) | SciPyTotal Med (ms) | Go Solve Mean $\pm$ SD (ms) | SciPy Solve Mean $\pm$ SD (ms) | Trial 0 Obj | Parity |
| :--- | :---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `a1_canon_4x4` | $4 \times 4$ | `canonical` | **2.12x** | 0.0005 | 0.0010 | 0.0005 | 0.0117 | $0.0005 \pm 0.0001$ | $0.0010 \pm 0.0002$ | 275.00 | `OK` |
| `a1_unif_10x10` | $10 \times 10$ | `uniform` | **1.47x** | 0.0017 | 0.0024 | 0.0018 | 0.0103 | $0.0016 \pm 0.0004$ | $0.0024 \pm 0.0004$ | 18107.93 | `OK` |
| `a1_ties_20x20` | $20 \times 20$ | `integer_ties` | **1.71x** | 0.0035 | 0.0061 | 0.0045 | 0.0148 | $0.0035 \pm 0.0007$ | $0.0061 \pm 0.0016$ | 4.00 | `OK` |
| `a1_wide_16x32` | $16 \times 32$ | `wide` | **1.20x** | 0.0035 | 0.0038 | 0.0044 | 0.0140 | $0.0033 \pm 0.0007$ | $0.0040 \pm 0.0010$ | 5044.66 | `OK` |
| `a1_tall_32x16` | $32 \times 16$ | `tall` | **1.17x** | 0.0037 | 0.0043 | 0.0054 | 0.0148 | $0.0038 \pm 0.0010$ | $0.0044 \pm 0.0008$ | 2840.65 | `OK` |
| `a1_sparse_24x24` | $24 \times 24$ | `sparse` | **1.61x** | 0.0064 | 0.0109 | 0.0112 | 0.0324 | $0.0067 \pm 0.0022$ | $0.0106 \pm 0.0019$ | 2261.00 | `OK` |
| `a2_unif_64x64` | $64 \times 64$ | `uniform` | **2.62x** | 0.0293 | 0.0693 | 0.0413 | 0.0937 | $0.0267 \pm 0.0069$ | $0.0682 \pm 0.0104$ | 16825.55 | `OK` |
| `a2_unif_100x100` | $100 \times 100$ | `uniform` | **3.41x** | 0.0522 | 0.183 | 0.0833 | 0.237 | $0.0521 \pm 0.0051$ | $0.179 \pm 0.0256$ | 15794.03 | `OK` |
| `a2_ties_100x100` | $100 \times 100$ | `integer_ties` | **1.89x** | 0.0486 | 0.0945 | 0.0873 | 0.142 | $0.0525 \pm 0.0197$ | $0.0961 \pm 0.0145$ | 1.00 | `OK` |
| `a2_geom_100x100` | $100 \times 100$ | `geometric` | **1.52x** | 0.144 | 0.217 | 0.172 | 0.271 | $0.155 \pm 0.0470$ | $0.231 \pm 0.0422$ | 610058.93 | `OK` |
| `a2_rank1_100x100` | $100 \times 100$ | `rank1` | **12.27x** | 0.0600 | 0.683 | 0.0778 | 0.761 | $0.0567 \pm 0.0098$ | $0.687 \pm 0.0202$ | 20173201.47 | `OK` |
| `a2_wide_80x200` | $80 \times 200$ | `wide` | **1.82x** | 0.0366 | 0.0693 | 0.0639 | 0.141 | $0.0402 \pm 0.0127$ | $0.0711 \pm 0.0081$ | 3410.92 | `OK` |
| `a2_tall_200x80` | $200 \times 80$ | `tall` | **1.86x** | 0.0411 | 0.0805 | 0.0694 | 0.152 | $0.0441 \pm 0.0105$ | $0.0810 \pm 0.0091$ | 4329.48 | `OK` |
| `a2_max_128x128` | $128 \times 128$ | `maximize` | **3.38x** | 0.0823 | 0.284 | 0.111 | 0.362 | $0.0843 \pm 0.0128$ | $0.284 \pm 0.0320$ | 1233885.41 | `OK` |
| `a2_unif_256x256` | $256 \times 256$ | `uniform` | **3.80x** | 0.322 | 1.277 | 0.447 | 1.673 | $0.336 \pm 0.0492$ | $1.269 \pm 0.123$ | 14858.73 | `OK` |
| `a3_unif_500x500` | $500 \times 500$ | `uniform` | **4.18x** | 1.225 | 5.255 | 1.631 | 8.156 | $1.286 \pm 0.148$ | $5.363 \pm 0.413$ | 16720.22 | `OK` |
| `a3_ties_500x500` | $500 \times 500$ | `integer_ties` | **1.73x** | 0.888 | 1.498 | 1.434 | 4.441 | $0.867 \pm 0.0518$ | $1.500 \pm 0.0536$ | 0.00 | `OK` |
| `a3_geom_500x500` | $500 \times 500$ | `geometric` | **1.68x** | 5.188 | 8.528 | 5.440 | 10.653 | $5.681 \pm 2.118$ | $9.338 \pm 2.799$ | 1396753.69 | `OK` |
| `a3_wide_250x1000` | $250 \times 1000$ | `wide` | **2.47x** | 0.350 | 0.822 | 0.742 | 3.948 | $0.339 \pm 0.0269$ | $0.839 \pm 0.0583$ | 2515.07 | `OK` |
| `a3_tall_1000x250` | $1000 \times 250$ | `tall` | **2.32x** | 0.416 | 0.974 | 0.820 | 4.130 | $0.422 \pm 0.0278$ | $0.979 \pm 0.0295$ | 2394.37 | `OK` |
| `a3_unif_1000x1000` | $1000 \times 1000$ | `uniform` | **4.91x** | 6.027 | 28.578 | 7.767 | 37.811 | $5.888 \pm 0.406$ | $28.936 \pm 2.192$ | 16203.23 | `OK` |
| `a3_unif_2000x2000` | $2000 \times 2000$ | `uniform` | **4.57x** | 32.625 | 146.557 | 42.797 | 190.675 | $31.964 \pm 4.174$ | $145.392 \pm 9.905$ | 16450.52 | `OK` |
<!-- END GENERATED:ASSIGN_PIPELINE_TABLE -->

### 6.3 LSAP Scalar vs. `GOEXPERIMENT=simd` (`AllAbsLE64`, `MinReducedSkip64`, `InitReducedRow64`, and `Min2ReducedRow64`)

<!-- BEGIN GENERATED:ASSIGN_SIMD_SUMMARY -->
- **Negative controls** (`max(rows, cols) < 32` with no `>= 8x8` tall transpose and either fused square `Minimize` non-sparse path or `rows * cols < 32`, so no AVX2 kernel runs): 1 of 3 have a 95% interval excluding 1.
- **Instances where AVX2 kernels run** (`max(rows, cols) >= 32`, tall `rows > cols` with `>= 8x8`, or fallback `AllAbsLE64`/`ValidateAndNegate64` at `rows * cols >= 32`): 17 faster, 0 slower, 2 with no detectable effect, out of 19.
<!-- END GENERATED:ASSIGN_SIMD_SUMMARY -->

<!-- BEGIN GENERATED:ASSIGN_SIMD_TABLE -->
| Problem ID | Shape ($m \times n$) | `max(m, n)` | AVX2 kernels reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | :---: | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `a1_canon_4x4` | $4 \times 4$ | 4 | no (control) | identical source | 0.97x [0.91x-1.04x] | 0.0005 | 0.0004 | 11 |
| `a1_unif_10x10` | $10 \times 10$ | 10 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.05x [1.01x-1.09x] | 0.0017 | 0.0016 | 11 |
| `a1_ties_20x20` | $20 \times 20$ | 20 | no (control) | identical source | 0.95x [0.86x-1.05x] | 0.0035 | 0.0037 | 11 |
| `a1_wide_16x32` | $16 \times 32$ | 32 | possible | no detectable effect | 1.02x [0.90x-1.16x] | 0.0035 | 0.0033 | 11 |
| `a1_tall_32x16` | $32 \times 16$ | 32 | possible | SIMD faster | 1.19x [1.10x-1.28x] | 0.0037 | 0.0032 | 11 |
| `a1_sparse_24x24` | $24 \times 24$ | 24 | possible | no detectable effect | 0.99x [0.93x-1.05x] | 0.0064 | 0.0063 | 11 |
| `a2_unif_64x64` | $64 \times 64$ | 64 | possible | SIMD faster | 1.26x [1.22x-1.31x] | 0.0293 | 0.0233 | 11 |
| `a2_unif_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.24x [1.09x-1.40x] | 0.0522 | 0.0416 | 11 |
| `a2_ties_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.89x [1.54x-2.32x] | 0.0486 | 0.0289 | 11 |
| `a2_geom_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.79x [1.68x-1.92x] | 0.144 | 0.0804 | 11 |
| `a2_rank1_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.24x [1.19x-1.29x] | 0.0600 | 0.0485 | 11 |
| `a2_wide_80x200` | $80 \times 200$ | 200 | possible | SIMD faster | 1.48x [1.26x-1.73x] | 0.0366 | 0.0275 | 11 |
| `a2_tall_200x80` | $200 \times 80$ | 200 | possible | SIMD faster | 1.37x [1.17x-1.61x] | 0.0411 | 0.0303 | 11 |
| `a2_max_128x128` | $128 \times 128$ | 128 | possible | SIMD faster | 1.41x [1.25x-1.58x] | 0.0823 | 0.0577 | 11 |
| `a2_unif_256x256` | $256 \times 256$ | 256 | possible | SIMD faster | 1.48x [1.19x-1.83x] | 0.322 | 0.206 | 11 |
| `a3_unif_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 1.69x [1.55x-1.85x] | 1.225 | 0.708 | 5 |
| `a3_ties_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.40x [2.28x-2.52x] | 0.888 | 0.363 | 5 |
| `a3_geom_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.57x [2.43x-2.71x] | 5.188 | 1.901 | 5 |
| `a3_wide_250x1000` | $250 \times 1000$ | 1000 | possible | SIMD faster | 1.77x [1.63x-1.91x] | 0.350 | 0.201 | 5 |
| `a3_tall_1000x250` | $1000 \times 250$ | 1000 | possible | SIMD faster | 1.58x [1.50x-1.67x] | 0.416 | 0.254 | 5 |
| `a3_unif_1000x1000` | $1000 \times 1000$ | 1000 | possible | SIMD faster | 1.63x [1.55x-1.72x] | 6.027 | 3.709 | 5 |
| `a3_unif_2000x2000` | $2000 \times 2000$ | 2000 | possible | SIMD faster | 1.37x [1.25x-1.51x] | 32.625 | 22.819 | 5 |
<!-- END GENERATED:ASSIGN_SIMD_TABLE -->

## 7. Production Binary Footprint and Linker Dead-Code Elimination

Standalone `CGO_ENABLED=0` binaries compiled across the four canonical `goblin/assign` and `goblin` build profiles (`bench/results/goblin_binary_size.json`), verifying that unreferenced `WithCertified`, `WithVIPRTrace`, `encoding/json`, and (in `goblin/assign`) `math/big` symbols are eliminated by the Go linker:

<!-- BEGIN GENERATED:BINARY_SIZE_TABLE -->
| Profile | Default Raw / Stripped (KiB) | `GOEXPERIMENT=simd` Raw / Stripped (KiB) | Stripped Delta vs. Default | `goblin` Text (KiB) | `math/big` Syms | `encoding/json` Syms | `VIPR` Syms | `Certif` Syms |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `assign` default (`LinearSum` + `SolveInto`) | 2822.7 / **1768.2** | 2858.1 / **1832.2** | baseline | 118.7 | `0` | `0` | `0` | `0` |
| `assign` certified (`+ assign.WithCertified(true)`) | 2942.9 / **1844.2** | 2980.7 / **1916.2** | +76.0 KiB (+4.3%) | 177.2 | `0` | `0` | `0` | `17` |
| `goblin` default (`Model.Solve`, `DefaultOptions`) | 5929.0 / **3784.2** | 5811.8 / **3804.2** | baseline | 1174.0 | `130` | `0` | `0` | `0` |
| `goblin` certified + VIPR (`+ WithCertified + WithVIPRTrace`) | 7463.7 / **4828.2** | 7328.0 / **4848.2** | +1044.0 KiB (+27.6%) | 1790.2 | `159` | `0` | `236` | `22` |
<!-- END GENERATED:BINARY_SIZE_TABLE -->

## 8. Combinatorial Group-Item Allocation (Automatic `Model.Solve` Dispatch vs. Pure Branch-and-Cut)

The 13-family combinatorial MAD corpus (`testdata/mad_corpus/manifest.json`; 131 randomized trials across the `pmad_base_g10_i2` base instance with exact Trial-0 optimum `24137`, 8 PMAD families across $G \in \{6, 10, 20\}$, $I \in \{4..12\}$, and $\lambda \in \{0.25, 1.0\}$, plus 4 random-weight controls) evaluates default `Model.Solve` (automatic algebraic MAD detection routed to `internal/mad`, alongside internal `StrategyDP` and `StrategyBruteForce` breakdowns when DFS states are at most `250,000`) against 250 ms-capped pure Branch-and-Cut (`WithCombinatorialSearch(false)` on `BackendGo`, in-process `BackendCBC`, and Python `PuLP + CBC` subprocess execution) with `1e-9` combinatorial parity and `[BestBound, Incumbent]` containment.

### 8.1 Aggregate Combinatorial MAD Summary

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Auto Trial (Med) Sum (ms) | DP Trial (Med) Sum (ms) | DFS Trial (Med) Sum (ms) | MILP Go Trial (Med) Sum (ms) [Opt] | In-Process CBC Trial (Med) Sum (ms) [Opt] | Python PuLP+CBC Trial (Med) Sum (ms) [Opt] | Equal-Family `MILP Go / Auto` [95% CI] | Equal-Family `CBC / Auto` [95% CI] | Equal-Family `Python / Auto` [95% CI] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| PMAD base (`G = 10, I = 2`) | 1 (11) | 0.387 (0.0323) | 0.108 (0.0093) | 1.004 (0.0905) | 911.3 (16.0) [8/11] | 728.3 (65.1) [11/11] | 1599.8 (181.3) [11/11] | **802.8x** | **1732.3x** | **3457.3x** |
| PMAD small & medium (`I <= 10`) | 6 (66) | 98.476 (8.914) | 96.266 (8.720) | 390.478 (35.751) [2/6] | 15641.7 (1500.6) [9/66] | 12727.3 (1164.3) [28/66] | 15974.1 (1453.2) [23/66] | **431.2x** [78.1x-2381.7x] | **310.6x** [82.7x-1167.0x] | **436.2x** [89.3x-2130.9x] |
| PMAD large (`I = 12`) | 2 (10) | 306.522 (61.525) | 304.809 (60.919) | skip (>250k) | 2502.0 (500.3) [0/10] | 2547.7 (508.2) [0/10] | 2762.7 (552.3) [0/10] | **8.7x** [0.1x-991.6x] | **8.9x** [0.1x-880.7x] | **9.6x** [0.1x-705.5x] |
| Random-weight MAD controls (`I <= 12`) | 4 (44) | 5.028 (0.454) | 4.239 (0.386) | 294.628 (26.724) | 2219.4 (258.1) [39/44] | 3888.4 (372.5) [35/44] | 5042.5 (510.3) [34/44] | **118.6x** [20.1x-697.6x] | **584.4x** [268.3x-1272.8x] | **1143.0x** [527.3x-2477.9x] |
| **All 13 combinatorial MAD families** | 13 (131) | 410.413 (70.925) | 405.422 (70.034) | 686.109 (62.565) [7/13] | 21274.4 (2275.1) [56/131] | 19891.6 (2110.2) [74/131] | 25379.1 (2697.1) [68/131] | **166.9x** [53.2x-523.9x] | **249.3x** [84.9x-731.8x] | **382.7x** [112.6x-1301.1x] |
<!-- END GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->

### 8.2 Full 13-Family Combinatorial MAD Pipeline Comparison

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
| Problem ID | $G \times I \times T$ | $\lambda$ | Auto Strategy | Auto Med (ms) | DP Med (ms) | DFS Med (ms) | MILP Go 250 ms | In-Process CBC 250 ms | Python PuLP+CBC 250 ms | Trial 0 Obj | Parity |
| :--- | :---: | ---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `pmad_base_g10_i2` | $10 \times 2 \times 6$ | 1.00 | `DP` | 0.0323 | 0.0093 | 0.0905 | 16.02 (8/11 opt) | 65.10 (`Optimal`) | 181.28 (`Optimal`) | 24137.0 | `OK` |
| `pmad_g6_i6_lam025` | $6 \times 6 \times 6$ | 0.25 | `DP` | 0.111 | 0.0864 | 26.922 | 250.03 (5/11 opt) | 99.27 (`Optimal`) | 176.24 (`Optimal`) | 13259.5 | `OK` |
| `pmad_g6_i10_lam10` | $6 \times 10 \times 6$ | 1.00 | `DP` | 2.834 | 2.832 | skip (>250k) | 250.09 (`TimeLimit`) | 252.27 (1/11 opt) | 274.86 (`TimeLimit`) | 14018.0 | `OK` |
| `pmad_g6_i12_lam025` | $6 \times 12 \times 6$ | 0.25 | `DP` | 19.664 | 19.323 | skip (>250k) | 250.06 (`TimeLimit`) | 251.75 (`TimeLimit`) | 266.14 (`TimeLimit`) | 9787.0 | `OK` |
| `pmad_g10_i4_lam025` | $10 \times 4 \times 6$ | 0.25 | `DP` | 0.0635 | 0.0333 | 8.828 | 250.03 (4/11 opt) | 53.88 (`Optimal`) | 150.02 (`Optimal`) | 23954.0 | `OK` |
| `pmad_g10_i8_lam10` | $10 \times 8 \times 6$ | 1.00 | `DP` | 0.760 | 0.728 | skip (>250k) | 250.13 (`TimeLimit`) | 252.62 (3/11 opt) | 282.21 (`TimeLimit`) | 21928.0 | `OK` |
| `pmad_g10_i10_lam025` | $10 \times 10 \times 6$ | 0.25 | `DP` | 4.841 | 4.782 | skip (>250k) | 250.16 (`TimeLimit`) | 252.59 (1/11 opt) | 283.16 (1/11 opt) | 22570.0 | `OK` |
| `pmad_g20_i6_lam10` | $20 \times 6 \times 6$ | 1.00 | `DP` | 0.304 | 0.257 | skip (>250k) | 250.17 (`TimeLimit`) | 253.71 (1/11 opt) | 286.74 (`TimeLimit`) | 43530.0 | `OK` |
| `pmad_g20_i12_lam10` | $20 \times 12 \times 6$ | 1.00 | `DP` | 41.860 | 41.596 | skip (>250k) | 250.28 (`TimeLimit`) | 256.44 (`TimeLimit`) | 286.12 (`TimeLimit`) | 38256.0 | `OK` |
| `mad_comb_rand_g2_i4` | $2 \times 4 \times 6$ | 0.00 | `BruteForce` | 0.0176 | 0.0039 | 0.0023 | 0.52 (`Optimal`) | 10.52 (`Optimal`) | 35.26 (`Optimal`) | 4601.0 | `OK` |
| `mad_comb_rand_g2_i8` | $2 \times 8 \times 6$ | 0.00 | `BruteForce` | 0.0382 | 0.0316 | 0.0187 | 3.13 (`Optimal`) | 12.50 (`Optimal`) | 44.99 (`Optimal`) | 5975.0 | `OK` |
| `mad_comb_rand_g3_i9` | $3 \times 9 \times 6$ | 0.00 | `DP` | 0.0657 | 0.0434 | 0.252 | 17.58 (`Optimal`) | 98.37 (`Optimal`) | 166.35 (`Optimal`) | 7720.0 | `OK` |
| `mad_comb_rand_g4_i12` | $4 \times 12 \times 6$ | 0.00 | `DP` | 0.333 | 0.307 | 26.450 | 236.86 (6/11 opt) | 251.15 (2/11 opt) | 263.72 (1/11 opt) | 7905.0 | `OK` |
<!-- END GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
