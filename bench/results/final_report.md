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
- **Unified telemetry source**: fingerprint `369a6862d0f292b6` (working tree on top of commit `365ca69ae15879ec31e5e5dd4c26ebf03f37838e`), Go toolchains default `go1.27.3-X:nodwarf5` and SIMD `go1.27.3-X:simd`, Linux kernel `6.18.64-gentoo-r1-x86_64`; the documentation gate rejects any telemetry file whose commit, fingerprint, toolchain SIMD mode, or kernel differs.
- **CPU affinity**: goblin `2`; Python + CBC `2`; Python + SciPy `2`.
- **Python MILP reference**: PuLP `4.2.0`, `CBC devel (git:c1c171ec)` (`cbc`, SHA-256 `0be2af228dd0056d`, `ratioGap=1e-6`, `allowableGap=1e-6`).
- **Python LSAP reference**: SciPy `1.18.1` (`scipy.optimize.linear_sum_assignment`, C++ `rectangular_lsap`), NumPy `2.5.4`.
- **CBC subprocess spawn floor**: 7.39 ms median on a 1-variable MILP and 6.91 ms median on a 1-variable LP (measured separately for provenance; summary tables report unadjusted wall times and paired ratios without floor subtraction).
- **goblin `WithCBC()` backend**: COIN-OR CBC/CLP `devel` (commit `c1c171ec`, vendored in `third_party/Cbc` and built with `-O3 -DNDEBUG`), linked in-process through `cgo` when built with `-tags cbc` (`gb.WithCBC()`). Both Python `PuLP + CBC` and in-process `BackendCBC` run the same `c1c171ec` solver stack at matching `1e-6` relative and absolute MIP gap tolerances; untouched default settings map `MaxCutPasses` to `passC = 30` on `BackendCBC`, neither backend caps nodes by default, and both honor explicit `WithMaxNodes` and `WithMaxCutPasses` overrides.
<!-- END GENERATED:PROVENANCE -->

## 2. Aggregate Workload Tier Summary

Tier 1 micro-models are dominated by Python subprocess spawn overhead, and the planted-gap MAD family is constructed so that root heuristics close the gap without branching; the bold row isolates solver-dominated Tier 2 and Tier 3 non-planted MILPs across paired trial instances.

<!-- BEGIN GENERATED:TIER_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `Py / Go` GeoMean [Clustered 95% CI] | Pooled Trial `Py / Go` | Equal-Family `Go / CBC` | `Go` Trial (Med) Sum (ms) | `CBC` Trial (Med) Sum (ms) | `Py` Trial (Med) Sum (ms) | Per-Instance `Py / Go` Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Canonical micro-models (`N <= 26`, spawn-dominated) | 10 (110) | **401.54x** [179.34x-899.07x] | 401.54x | 0.05x | 8.7 (0.7) | 149.7 (14.0) | 1135.4 (105.8) | 574.64x [41.10x-3047.58x] |
| Tier 2: Target p90 MILPs (`30 <= N <= 84`) | 13 (143) | **19.40x** [11.71x-32.15x] | 19.40x | 0.19x | 549.7 (35.6) | 1709.6 (151.1) | 4451.0 (436.2) | 23.91x [1.34x-165.25x] |
| Tier 3: Large tail MILPs (`145 <= N <= 4036`) | 8 (40) | **9.43x** [4.48x-19.88x] | 9.43x | 0.27x | 907.3 (168.9) | 2523.3 (515.2) | 6282.6 (1089.3) | 9.22x [1.08x-69.93x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **12.62x** [7.30x-21.82x] | 13.98x | 0.22x | 1122.2 (154.5) | 2899.6 (376.5) | 6915.2 (1012.4) | 13.79x [1.34x-165.25x] |
| Tier 3 non-MAD MILPs | 4 (20) | **7.24x** [1.23x-42.71x] | 7.24x | 0.30x | 582.6 (119.7) | 1248.6 (230.3) | 2830.9 (609.0) | 4.93x [1.42x-69.93x] |
| Planted-gap MAD family (zero root LP gap by design) | 8 (64) | **25.38x** [11.14x-57.84x] | 33.32x | 0.18x | 335.6 (50.2) | 1345.7 (290.9) | 3928.7 (523.0) | 35.68x [1.08x-155.35x] |
| Random-weight MAD (negative controls) | 3 (33) | **16.53x** [0.79x-344.78x] | 16.53x | 0.19x | 317.7 (20.8) | 965.1 (94.8) | 2281.5 (252.8) | 16.20x [1.34x-114.83x] |
| All non-planted families (Tiers 1-3) | 23 (229) | **51.35x** [21.19x-124.43x] | 63.05x | 0.12x | 1130.1 (155.1) | 3036.9 (389.3) | 7940.2 (1108.3) | 46.63x [1.34x-3047.58x] |
| All 31 synthetic corpus families | 31 (293) | **42.81x** [21.77x-84.17x] | 54.85x | 0.13x | 1465.7 (205.3) | 4382.6 (680.2) | 11869.0 (1631.3) | 41.56x [1.08x-3047.58x] |
<!-- END GENERATED:TIER_SUMMARY_TABLE -->

### 2.1 Pure-Go vs. In-Process C++ CBC Aggregate Summary

Comparing `BackendGo` directly against in-process `BackendCBC` removes Python MPS formatting and subprocess spawn overhead across the same five workload subsets:

<!-- BEGIN GENERATED:CBC_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `BackendCBC / BackendGo` Total [Clustered 95% CI] | Equal-Family `BackendCBC / BackendGo` Solve [Clustered 95% CI] | `BackendGo` Trial (Med) Sum (ms) | `BackendCBC` Trial (Med) Sum (ms) | Per-Instance `CBC / Go` Total Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Micro-models (`N <= 26`) | 10 (110) | **21.13x** [8.54x-52.31x] | **40.78x** [12.75x-130.40x] | 8.7 (0.7) | 149.7 (14.0) | 16.67x [2.06x-137.97x] |
| Tier 2: Medium MILPs (`30 <= N <= 84`) | 13 (143) | **5.36x** [3.87x-7.44x] | **5.99x** [4.12x-8.70x] | 549.7 (35.6) | 1709.6 (151.1) | 5.38x [0.58x-42.69x] |
| Tier 3: Large MILPs (`145 <= N <= 4036`) | 8 (40) | **3.65x** [2.07x-6.43x] | **4.04x** [2.21x-7.41x] | 907.3 (168.9) | 2523.3 (515.2) | 3.65x [0.41x-13.32x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **4.58x** [3.08x-6.81x] | **4.79x** [3.12x-7.35x] | 1122.2 (154.5) | 2899.6 (376.5) | 5.30x [0.58x-42.69x] |
| All 31 synthetic families | 31 (293) | **7.56x** [5.01x-11.39x] | **10.05x** [5.94x-17.01x] | 1465.7 (205.3) | 4382.6 (680.2) | 6.55x [0.41x-137.97x] |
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
| `t1_std_lp` | 3 | 3 | **711.8x** [478.4x-967.3x] | 0.01 | 7.37 | 0.00 | 7.30 | 0.005 | 0.072 | `OK` |
| `t1_std_lp_max` | 3 | 3 | **680.5x** [538.1x-961.7x] | 0.01 | 6.65 | 0.00 | 6.60 | 0.005 | 0.059 | `OK` |
| `t1_std_mip` | 3 | 3 | **667.0x** [375.7x-1045.1x] | 0.01 | 7.91 | 0.01 | 7.83 | 0.006 | 0.065 | `OK` |
| `t1_mip_float_obj` | 3 | 3 | **1016.4x** [798.8x-1126.6x] | 0.01 | 7.86 | 0.00 | 7.79 | 0.003 | 0.068 | `OK` |
| `t1_whiskas` | 6 | 5 | **498.4x** [214.0x-659.4x] | 0.01 | 6.50 | 0.01 | 6.41 | 0.006 | 0.079 | `OK` |
| `t1_furniture` | 2 | 3 | **310.0x** [86.7x-1089.9x] | 0.02 | 8.87 | 0.02 | 8.81 | 0.004 | 0.065 | `OK` |
| `t1_knapsack_12` | 12 | 3 | **103.3x** [48.2x-332.3x] | 0.11 | 9.62 | 0.10 | 9.51 | 0.008 | 0.098 | `OK` |
| `t1_infeasible_mip` | 2 | 1 | **2422.5x** [1961.7x-3047.6x] | 0.00 | 6.93 | 0.00 | 6.87 | 0.003 | 0.057 | `OK` |
| `t1_mad_g2_i4` | 26 | 34 | **128.5x** [65.9x-155.3x] | 0.07 | 9.86 | 0.04 | 9.65 | 0.027 | 0.227 | `OK` |
| `t1_mad_rand_g2_i4` | 26 | 34 | **66.8x** [41.1x-114.8x] | 0.49 | 34.22 | 0.46 | 33.99 | 0.026 | 0.242 | `OK` |
| `t2_mkp_30` | 30 | 6 | **10.3x** [5.0x-15.4x] | 2.41 | 32.54 | 2.39 | 32.36 | 0.021 | 0.183 | `OK` |
| `t2_mkp_50` | 50 | 8 | **4.8x** [2.3x-27.5x] | 5.55 | 17.32 | 5.51 | 17.06 | 0.035 | 0.269 | `OK` |
| `t2_cflp_36` | 36 | 11 | **54.4x** [22.2x-165.2x] | 0.18 | 10.49 | 0.16 | 10.30 | 0.021 | 0.188 | `OK` |
| `t2_cflp_49` | 49 | 13 | **32.0x** [21.5x-46.6x] | 0.36 | 11.22 | 0.33 | 11.00 | 0.027 | 0.222 | `OK` |
| `t2_gap_45` | 45 | 13 | **19.9x** [4.6x-68.3x] | 1.07 | 15.53 | 1.04 | 15.32 | 0.023 | 0.214 | `OK` |
| `t2_lotsizing_48` | 48 | 32 | **12.1x** [5.0x-32.7x] | 3.56 | 70.54 | 3.53 | 70.28 | 0.028 | 0.249 | `OK` |
| `t2_binpack_44` | 44 | 14 | **12.6x** [5.6x-25.5x] | 1.14 | 14.68 | 1.11 | 14.46 | 0.025 | 0.217 | `OK` |
| `t2_setcover_50` | 50 | 20 | **54.0x** [6.4x-141.1x] | 0.19 | 12.52 | 0.15 | 12.20 | 0.036 | 0.320 | `OK` |
| `t2_mad_g2_i8` | 34 | 38 | **39.5x** [29.9x-49.0x] | 0.24 | 9.92 | 0.17 | 9.63 | 0.076 | 0.300 | `OK` |
| `t2_mad_g3_i9` | 54 | 54 | **54.6x** [43.0x-62.6x] | 0.19 | 10.79 | 0.13 | 10.24 | 0.054 | 0.429 | `OK` |
| `t2_mad_g4_i12` | 84 | 72 | **27.2x** [22.4x-37.1x] | 0.47 | 12.10 | 0.34 | 11.47 | 0.111 | 0.625 | `OK` |
| `t2_mad_rand_g2_i8` | 34 | 38 | **9.8x** [3.5x-27.5x] | 3.04 | 48.50 | 3.00 | 48.19 | 0.038 | 0.311 | `OK` |
| `t2_mad_rand_g3_i9` | 54 | 54 | **6.9x** [1.3x-28.7x] | 17.26 | 170.06 | 17.14 | 169.61 | 0.064 | 0.451 | `OK` |
| `t3_mkp_200` | 200 | 8 | **4.1x** [3.0x-5.0x] | 23.50 | 115.16 | 23.40 | 114.56 | 0.080 | 0.613 | `OK` |
| `t3_cflp_300` | 300 | 34 | **31.6x** [7.8x-69.9x] | 6.64 | 254.85 | 6.54 | 253.93 | 0.113 | 0.923 | `OK` |
| `t3_lotsizing_504` | 504 | 336 | **2.4x** [1.4x-4.2x] | 81.62 | 157.27 | 81.37 | 155.40 | 0.273 | 1.869 | `OK` |
| `t3_sched_1000` | 1000 | 100 | **8.8x** [4.1x-14.3x] | 7.97 | 81.70 | 7.66 | 78.69 | 0.305 | 2.853 | `OK` |
| `t3_mad_g5_i20` | 145 | 95 | **25.7x** [16.6x-31.9x] | 0.75 | 18.87 | 0.51 | 17.75 | 0.132 | 1.056 | `OK` |
| `t3_mad_g6_i30` | 234 | 120 | **16.1x** [9.6x-24.0x] | 1.08 | 19.27 | 0.84 | 17.50 | 0.354 | 1.774 | `OK` |
| `t3_mad_g10_i100` | 1090 | 250 | **5.7x** [1.1x-14.8x] | 8.86 | 63.06 | 7.79 | 55.26 | 1.124 | 8.434 | `OK` |
| `t3_mad_g4_i1000` | 4036 | 1060 | **9.7x** [4.3x-23.1x] | 38.50 | 379.10 | 31.07 | 343.69 | 4.907 | 35.761 | `OK` |
<!-- END GENERATED:FULL_PIPELINE_TABLE -->

## 4. Scalar vs. `GOEXPERIMENT=simd` Build

Ratios are geometric means of per-trial `scalar / SIMD` solve times over the same instances, with 95% t-intervals on the log ratios. "Reachable" is a necessary condition only: the AVX2 `Dot64`/`Axpy64`/`Scale64` paths need a slice of length at least 32, which requires `n + m >= 32`.

<!-- BEGIN GENERATED:SIMD_SUMMARY -->
- **Negative controls** (`n + m < 32`, no AVX2 kernel can run): 4 of 8 have a 95% interval excluding 1. Observed shifts on these micro-models reflect binary code layout and run-to-run variance under `GOEXPERIMENT=simd`, not vector execution.
- **Instances where AVX2 can run**: 7 faster, 1 slower, 15 with no detectable effect, out of 23.
<!-- END GENERATED:SIMD_SUMMARY -->

<!-- BEGIN GENERATED:SIMD_EFFECT_TABLE -->
| Problem ID | `n + m` | AVX2 `Dot64`/`Axpy64` reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `t1_std_lp` | 6 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.06x [1.01x-1.12x] | 0.004 | 0.004 | 11 |
| `t1_std_lp_max` | 6 | no (control) | identical source | 1.00x [0.94x-1.05x] | 0.004 | 0.004 | 11 |
| `t1_std_mip` | 6 | no (control) | identical source | 1.01x [0.97x-1.05x] | 0.005 | 0.006 | 11 |
| `t1_mip_float_obj` | 6 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.02x [1.01x-1.04x] | 0.004 | 0.004 | 11 |
| `t1_whiskas` | 11 | no (control) | identical source | 1.23x [0.92x-1.65x] | 0.006 | 0.005 | 11 |
| `t1_furniture` | 5 | no (control) | identical source | 1.03x [0.98x-1.09x] | 0.017 | 0.016 | 11 |
| `t1_knapsack_12` | 15 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.04x [1.02x-1.06x] | 0.104 | 0.100 | 11 |
| `t1_infeasible_mip` | 3 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.07x [1.04x-1.10x] | 0.000 | 0.000 | 11 |
| `t1_mad_g2_i4` | 60 | possible | SIMD faster | 1.04x [1.00x-1.07x] | 0.044 | 0.044 | 11 |
| `t1_mad_rand_g2_i4` | 60 | possible | no detectable effect | 0.99x [0.97x-1.02x] | 0.464 | 0.465 | 11 |
| `t2_mkp_30` | 36 | possible | no detectable effect | 0.98x [0.95x-1.02x] | 2.389 | 2.477 | 11 |
| `t2_mkp_50` | 58 | possible | SIMD faster | 1.03x [1.01x-1.05x] | 5.509 | 5.079 | 11 |
| `t2_cflp_36` | 47 | possible | SIMD faster | 1.06x [1.04x-1.09x] | 0.161 | 0.156 | 11 |
| `t2_cflp_49` | 62 | possible | no detectable effect | 0.99x [0.83x-1.17x] | 0.332 | 0.373 | 11 |
| `t2_gap_45` | 58 | possible | no detectable effect | 1.02x [0.97x-1.07x] | 1.042 | 0.855 | 11 |
| `t2_lotsizing_48` | 80 | possible | no detectable effect | 0.98x [0.92x-1.05x] | 3.532 | 3.622 | 11 |
| `t2_binpack_44` | 58 | possible | no detectable effect | 1.11x [0.98x-1.26x] | 1.109 | 0.981 | 11 |
| `t2_setcover_50` | 70 | possible | SIMD slower | 0.84x [0.79x-0.89x] | 0.149 | 0.181 | 11 |
| `t2_mad_g2_i8` | 72 | possible | SIMD faster | 1.36x [1.26x-1.46x] | 0.170 | 0.130 | 11 |
| `t2_mad_g3_i9` | 108 | possible | no detectable effect | 0.91x [0.79x-1.05x] | 0.132 | 0.152 | 11 |
| `t2_mad_g4_i12` | 156 | possible | SIMD faster | 1.14x [1.09x-1.20x] | 0.342 | 0.293 | 11 |
| `t2_mad_rand_g2_i8` | 72 | possible | no detectable effect | 0.98x [0.93x-1.02x] | 3.005 | 3.023 | 11 |
| `t2_mad_rand_g3_i9` | 108 | possible | no detectable effect | 0.99x [0.97x-1.01x] | 17.143 | 18.378 | 11 |
| `t3_mkp_200` | 208 | possible | no detectable effect | 1.06x [0.97x-1.16x] | 23.398 | 22.143 | 5 |
| `t3_cflp_300` | 334 | possible | no detectable effect | 0.97x [0.84x-1.13x] | 6.541 | 6.500 | 5 |
| `t3_lotsizing_504` | 840 | possible | SIMD faster | 1.03x [1.01x-1.05x] | 81.369 | 78.732 | 5 |
| `t3_sched_1000` | 1100 | possible | no detectable effect | 1.04x [0.91x-1.20x] | 7.659 | 7.543 | 5 |
| `t3_mad_g5_i20` | 240 | possible | no detectable effect | 1.19x [0.96x-1.48x] | 0.513 | 0.447 | 5 |
| `t3_mad_g6_i30` | 354 | possible | no detectable effect | 1.02x [0.93x-1.13x] | 0.840 | 0.876 | 5 |
| `t3_mad_g10_i100` | 1340 | possible | no detectable effect | 0.97x [0.83x-1.14x] | 7.789 | 7.480 | 5 |
| `t3_mad_g4_i1000` | 5096 | possible | SIMD faster | 1.12x [1.10x-1.15x] | 31.070 | 27.878 | 5 |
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
| `t1_std_mip` | **0.01** (1 / 0) | 0.00 (1 / 0) | 0.00 (1) | 0.01 (3) | 0.002 | 64.00 | 58.00 |
| `t1_mip_float_obj` | **0.00** (1 / 0) | 0.00 (1 / 0) | 0.00 (1) | 0.01 (3) | 0.002 | 64.95 | 58.90 |
| `t1_whiskas` | **0.01** (1 / 0) | 0.01 (1 / 0) | 0.01 (1) | 0.01 (1) | 0.004 | 0.52 | 0.52 |
| `t1_furniture` | **0.02** (1 / 0) | 0.01 (1 / 0) | 0.02 (1) | 0.01 (1) | 0.003 | 1075.00 | 1075.00 |
| `t1_knapsack_12` | **0.10** (1 / 8) | 0.12 (2 / 8) | 0.17 (18) | 0.25 (35) | 0.008 | 513.24 | 578.65 |
| `t1_infeasible_mip` | **0.00** (0 / 0) | 0.00 (0 / 0) | 0.00 (0) | 0.00 (0) | 0.001 | 0.00 | 1.50 |
| `t1_mad_g2_i4` | **0.04** (1 / 0) | 0.04 (1 / 0) | 0.05 (1) | 0.65 (4) | 0.088 | 2400.00 | 2400.00 |
| `t1_mad_rand_g2_i4` | **0.46** (2 / 0) | 0.60 (12 / 0) | 0.57 (12) | 0.80 (109) | 0.107 | 4601.00 | 4257.00 |
| `t2_mkp_30` | **2.39** (5 / 9) | 3.49 (40 / 9) | 1.27 (51) | 1.26 (61) | 0.029 | 1917.24 | 1966.92 |
| `t2_mkp_50` | **5.51** (1 / 4) | 15.32 (2 / 4) | 5.96 (118) | 5.41 (111) | 0.045 | 2620.01 | 2648.37 |
| `t2_cflp_36` | **0.16** (1 / 2) | 0.30 (3 / 2) | 0.25 (7) | 0.19 (7) | 0.029 | 801.17 | 781.97 |
| `t2_cflp_49` | **0.33** (1 / 10) | 0.61 (4 / 10) | 0.32 (9) | 0.30 (9) | 0.036 | 909.02 | 827.30 |
| `t2_gap_45` | **1.04** (1 / 9) | 0.45 (1 / 9) | 1.78 (41) | 2.09 (60) | 0.027 | 195.18 | 178.04 |
| `t2_lotsizing_48` | **3.53** (2 / 37) | 7.83 (25 / 37) | 3.38 (162) | 3.75 (199) | 0.061 | 2245.81 | 2052.34 |
| `t2_binpack_44` | **1.11** (2 / 6) | 1.50 (5 / 6) | 9.60 (772) | 29.97 (1941) | 0.030 | 30.32 | 29.30 |
| `t2_setcover_50` | **0.15** (1 / 6) | 0.37 (2 / 6) | 0.69 (6) | 0.66 (6) | 0.032 | 58.10 | 56.84 |
| `t2_mad_g2_i8` | **0.17** (1 / 0) | 0.87 (8 / 0) | 0.81 (8) | 0.76 (9) | 0.105 | 2400.00 | 2400.00 |
| `t2_mad_g3_i9` | **0.13** (1 / 0) | 0.12 (2 / 0) | 0.13 (2) | 2.78 (13) | 0.245 | 4800.00 | 4800.00 |
| `t2_mad_g4_i12` | **0.34** (1 / 0) | 3.46 (22 / 0) | 3.14 (22) | 5.40 (23) | 0.357 | 8000.00 | 8000.00 |
| `t2_mad_rand_g2_i8` | **3.00** (43 / 0) | 3.10 (112 / 0) | 3.08 (112) | 3.98 (45) | 0.165 | 5975.00 | 5894.00 |
| `t2_mad_rand_g3_i9` | **17.14** (196 / 0) | 33.03 (188 / 0) | 32.74 (188) | 85.33 (682) | 0.289 | 7720.00 | 6060.00 |
| `t3_mkp_200` | **23.40** (250 / 14) | 112.29 (1135 / 16) | 228.28 (5000, `NodeLimit`) | 212.55 (5000, `NodeLimit`) | 0.140 | 12906.80 | 12955.46 |
| `t3_cflp_300` | **6.54** (1 / 28) | 19.48 (54 / 34) | 9.25 (116) | 9.34 (118) | 0.176 | 2187.30 | 2081.53 |
| `t3_lotsizing_504` | **81.37** (2 / 206) | 119.87 (376 / 206) | 250.08 (2792, `TimeLimit`) | 250.02 (2905, `TimeLimit`) | 0.734 | 13120.44 | 10518.99 |
| `t3_sched_1000` | **7.66** (31 / 55) | 27.76 (87 / 53) | 250.03 (1692, `TimeLimit`) | 250.02 (1700, `TimeLimit`) | 0.226 | 46818.28 | 46971.09 |
| `t3_mad_g5_i20` | **0.51** (1 / 0) | 3.17 (17 / 0) | 2.90 (17) | 0.51 (1) | 0.659 | 12000.00 | 12000.00 |
| `t3_mad_g6_i30` | **0.84** (1 / 0) | 8.85 (58 / 0) | 8.45 (58) | 14.29 (74) | 1.658 | 16800.00 | 16800.00 |
| `t3_mad_g10_i100` | **7.79** (2 / 0) | 23.18 (25 / 0) | 20.74 (25) | 250.23 (153, `TimeLimit`) | 2.633 | 88000.00 | 88000.00 |
| `t3_mad_g4_i1000` | **31.07** (1 / 0) | 32.64 (2 / 0) | 31.32 (2) | 250.32 (9, `TimeLimit`) | 58.660 | 208000.00 | 208000.00 |
<!-- END GENERATED:FULL_CHECKPOINT_TABLE -->

## 6. Linear Sum Assignment (`goblin/assign` vs. `scipy.optimize.linear_sum_assignment`)

The 22-family synthetic Linear Sum Assignment corpus (`testdata/assign_corpus/manifest.json`; 11 randomized trials per family for Tiers 1-2 and 5 for Tier 3, 200 instances in total) compares pure-Go `assign.LinearSumFlat` against SciPy's C++ `rectangular_lsap` extension in warm state on bit-identical `float64` cost matrices, timing `linear_sum_assignment` without post-solve NumPy array gather overhead.

### 6.1 Aggregate LSAP Tier Summary

<!-- BEGIN GENERATED:ASSIGN_TIER_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `SciPy Solve / goblin` GeoMean [Clustered 95% CI] | Pooled Trial `SciPy Solve / goblin` | Equal-Family `SciPy Total / goblin` | `goblin` Solve Trial (Med) Sum (ms) | SciPy Solve Trial (Med) Sum (ms) | Per-Instance `SciPy Solve / goblin` Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Micro/Small (`N <= 32`) | 6 (66) | **1.52x** [1.23x-1.88x] | 1.52x | 4.66x | 0.211 (0.0189) | 0.311 (0.0286) | 1.57x [0.91x-2.70x] |
| Tier 2: Medium / Target p90 (`64 <= N <= 256`) | 9 (99) | **2.99x** [1.87x-4.77x] | 2.99x | 2.96x | 9.015 (0.792) | 32.412 (2.944) | 2.60x [1.15x-16.86x] |
| Tier 3: Large Tail (`500 <= N <= 2000`) | 7 (35) | **2.85x** [1.86x-4.37x] | 2.85x | 3.70x | 226.966 (43.982) | 956.239 (192.039) | 2.55x [1.50x-5.91x] |
| Square families ($m = n$) | 16 (146) | **2.75x** [2.02x-3.75x] | 2.69x | 3.85x | 231.416 (43.919) | 978.098 (193.061) | 2.33x [0.91x-16.86x] |
| Rectangular families ($m \neq n$, wide and tall) | 6 (54) | **1.80x** [1.30x-2.50x] | 1.69x | 3.00x | 4.776 (0.874) | 10.865 (1.950) | 1.92x [0.99x-2.66x] |
| Degenerate / structured (ties, rank-1, geometric, sparse) | 7 (65) | **2.29x** [1.14x-4.60x] | 2.42x | 2.92x | 35.271 (6.304) | 64.847 (10.997) | 1.85x [0.91x-16.86x] |
| **All 22 synthetic LSAP families** | 22 (200) | **2.45x** [1.92x-3.12x] | 2.37x | 3.60x | 236.192 (44.793) | 988.962 (195.011) | 2.05x [0.91x-16.86x] |
<!-- END GENERATED:ASSIGN_TIER_SUMMARY_TABLE -->

### 6.2 Full 22-Family LSAP Pipeline Comparison

<!-- BEGIN GENERATED:ASSIGN_PIPELINE_TABLE -->
| Problem ID | Shape ($m \times n$) | Family | Paired `SciPy Solve / goblin` | GoSolve Med (ms) | SciPySolve Med (ms) | GoTotal Med (ms) | SciPyTotal Med (ms) | Go Solve Mean $\pm$ SD (ms) | SciPy Solve Mean $\pm$ SD (ms) | Trial 0 Obj | Parity |
| :--- | :---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `a1_canon_4x4` | $4 \times 4$ | `canonical` | **2.07x** | 0.0004 | 0.0009 | 0.0005 | 0.0117 | $0.0005 \pm 0.0001$ | $0.0010 \pm 0.0002$ | 275.00 | `OK` |
| `a1_unif_10x10` | $10 \times 10$ | `uniform` | **1.50x** | 0.0015 | 0.0023 | 0.0018 | 0.0103 | $0.0016 \pm 0.0004$ | $0.0023 \pm 0.0005$ | 18107.93 | `OK` |
| `a1_ties_20x20` | $20 \times 20$ | `integer_ties` | **1.65x** | 0.0035 | 0.0062 | 0.0045 | 0.0151 | $0.0036 \pm 0.0010$ | $0.0060 \pm 0.0016$ | 4.00 | `OK` |
| `a1_wide_16x32` | $16 \times 32$ | `wide` | **1.20x** | 0.0036 | 0.0040 | 0.0049 | 0.0142 | $0.0033 \pm 0.0007$ | $0.0039 \pm 0.0008$ | 5044.66 | `OK` |
| `a1_tall_32x16` | $32 \times 16$ | `tall` | **1.23x** | 0.0036 | 0.0043 | 0.0049 | 0.0150 | $0.0036 \pm 0.0007$ | $0.0044 \pm 0.0008$ | 2840.65 | `OK` |
| `a1_sparse_24x24` | $24 \times 24$ | `sparse` | **1.64x** | 0.0063 | 0.0109 | 0.0102 | 0.0325 | $0.0066 \pm 0.0020$ | $0.0106 \pm 0.0018$ | 2261.00 | `OK` |
| `a2_unif_64x64` | $64 \times 64$ | `uniform` | **2.61x** | 0.0294 | 0.0701 | 0.0356 | 0.0952 | $0.0270 \pm 0.0068$ | $0.0692 \pm 0.0108$ | 16825.55 | `OK` |
| `a2_unif_100x100` | $100 \times 100$ | `uniform` | **3.17x** | 0.0541 | 0.175 | 0.0760 | 0.225 | $0.0563 \pm 0.0107$ | $0.177 \pm 0.0258$ | 15794.03 | `OK` |
| `a2_ties_100x100` | $100 \times 100$ | `integer_ties` | **2.11x** | 0.0472 | 0.0934 | 0.0691 | 0.141 | $0.0451 \pm 0.0033$ | $0.0956 \pm 0.0142$ | 1.00 | `OK` |
| `a2_geom_100x100` | $100 \times 100$ | `geometric` | **1.60x** | 0.139 | 0.217 | 0.166 | 0.254 | $0.147 \pm 0.0467$ | $0.230 \pm 0.0455$ | 610058.93 | `OK` |
| `a2_rank1_100x100` | $100 \times 100$ | `rank1` | **12.50x** | 0.0582 | 0.684 | 0.0741 | 0.757 | $0.0554 \pm 0.0087$ | $0.685 \pm 0.0257$ | 20173201.47 | `OK` |
| `a2_wide_80x200` | $80 \times 200$ | `wide` | **2.07x** | 0.0339 | 0.0684 | 0.0595 | 0.141 | $0.0338 \pm 0.0018$ | $0.0702 \pm 0.0082$ | 3410.92 | `OK` |
| `a2_tall_200x80` | $200 \times 80$ | `tall` | **1.98x** | 0.0392 | 0.0781 | 0.0742 | 0.149 | $0.0409 \pm 0.0088$ | $0.0802 \pm 0.0098$ | 4329.48 | `OK` |
| `a2_max_128x128` | $128 \times 128$ | `maximize` | **3.45x** | 0.0789 | 0.282 | 0.108 | 0.362 | $0.0820 \pm 0.0110$ | $0.283 \pm 0.0327$ | 1233885.41 | `OK` |
| `a2_unif_256x256` | $256 \times 256$ | `uniform` | **3.83x** | 0.312 | 1.276 | 0.433 | 1.669 | $0.332 \pm 0.0646$ | $1.257 \pm 0.125$ | 14858.73 | `OK` |
| `a3_unif_500x500` | $500 \times 500$ | `uniform` | **4.15x** | 1.229 | 5.243 | 1.615 | 8.084 | $1.303 \pm 0.193$ | $5.384 \pm 0.417$ | 16720.22 | `OK` |
| `a3_ties_500x500` | $500 \times 500$ | `integer_ties` | **1.75x** | 0.879 | 1.481 | 1.454 | 4.615 | $0.864 \pm 0.0515$ | $1.510 \pm 0.0618$ | 0.00 | `OK` |
| `a3_geom_500x500` | $500 \times 500$ | `geometric` | **1.67x** | 5.171 | 8.504 | 5.783 | 9.557 | $5.623 \pm 2.029$ | $9.200 \pm 2.634$ | 1396753.69 | `OK` |
| `a3_wide_250x1000` | $250 \times 1000$ | `wide` | **2.48x** | 0.351 | 0.817 | 0.725 | 3.815 | $0.342 \pm 0.0290$ | $0.848 \pm 0.0750$ | 2515.07 | `OK` |
| `a3_tall_1000x250` | $1000 \times 250$ | `tall` | **2.25x** | 0.443 | 0.979 | 0.869 | 3.945 | $0.434 \pm 0.0269$ | $0.975 \pm 0.0286$ | 2394.37 | `OK` |
| `a3_unif_1000x1000` | $1000 \times 1000$ | `uniform` | **4.85x** | 5.888 | 28.047 | 7.508 | 36.991 | $5.897 \pm 0.363$ | $28.645 \pm 2.208$ | 16203.23 | `OK` |
| `a3_unif_2000x2000` | $2000 \times 2000$ | `uniform` | **4.71x** | 30.020 | 146.968 | 41.085 | 194.844 | $30.931 \pm 4.353$ | $144.686 \pm 9.224$ | 16450.52 | `OK` |
<!-- END GENERATED:ASSIGN_PIPELINE_TABLE -->

### 6.3 LSAP Scalar vs. `GOEXPERIMENT=simd` (`AllAbsLE64`, `MinReducedSkip64`, `InitReducedRow64`, and `Min2ReducedRow64`)

<!-- BEGIN GENERATED:ASSIGN_SIMD_SUMMARY -->
- **Negative controls** (`max(rows, cols) < 32` with no `>= 8x8` tall transpose and either fused square `Minimize` non-sparse path or `rows * cols < 32`, so no AVX2 kernel runs): 1 of 3 have a 95% interval excluding 1.
- **Instances where AVX2 kernels run** (`max(rows, cols) >= 32`, tall `rows > cols` with `>= 8x8`, or fallback `AllAbsLE64`/`ValidateAndNegate64` at `rows * cols >= 32`): 17 faster, 0 slower, 2 with no detectable effect, out of 19.
<!-- END GENERATED:ASSIGN_SIMD_SUMMARY -->

<!-- BEGIN GENERATED:ASSIGN_SIMD_TABLE -->
| Problem ID | Shape ($m \times n$) | `max(m, n)` | AVX2 kernels reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | :---: | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `a1_canon_4x4` | $4 \times 4$ | 4 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.93x [0.90x-0.97x] | 0.0004 | 0.0005 | 11 |
| `a1_unif_10x10` | $10 \times 10$ | 10 | no (control) | identical source | 1.02x [0.98x-1.06x] | 0.0015 | 0.0015 | 11 |
| `a1_ties_20x20` | $20 \times 20$ | 20 | no (control) | identical source | 1.03x [0.93x-1.14x] | 0.0035 | 0.0035 | 11 |
| `a1_wide_16x32` | $16 \times 32$ | 32 | possible | SIMD faster | 1.04x [1.01x-1.08x] | 0.0036 | 0.0032 | 11 |
| `a1_tall_32x16` | $32 \times 16$ | 32 | possible | SIMD faster | 1.09x [1.03x-1.17x] | 0.0036 | 0.0032 | 11 |
| `a1_sparse_24x24` | $24 \times 24$ | 24 | possible | no detectable effect | 0.99x [0.97x-1.02x] | 0.0063 | 0.0061 | 11 |
| `a2_unif_64x64` | $64 \times 64$ | 64 | possible | SIMD faster | 1.29x [1.26x-1.31x] | 0.0294 | 0.0229 | 11 |
| `a2_unif_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.38x [1.21x-1.58x] | 0.0541 | 0.0403 | 11 |
| `a2_ties_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.67x [1.59x-1.76x] | 0.0472 | 0.0290 | 11 |
| `a2_geom_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.71x [1.63x-1.78x] | 0.139 | 0.0814 | 11 |
| `a2_rank1_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.19x [1.15x-1.24x] | 0.0582 | 0.0487 | 11 |
| `a2_wide_80x200` | $80 \times 200$ | 200 | possible | no detectable effect | 1.17x [0.98x-1.40x] | 0.0339 | 0.0279 | 11 |
| `a2_tall_200x80` | $200 \times 80$ | 200 | possible | SIMD faster | 1.29x [1.07x-1.56x] | 0.0392 | 0.0304 | 11 |
| `a2_max_128x128` | $128 \times 128$ | 128 | possible | SIMD faster | 1.41x [1.32x-1.51x] | 0.0789 | 0.0561 | 11 |
| `a2_unif_256x256` | $256 \times 256$ | 256 | possible | SIMD faster | 1.56x [1.46x-1.67x] | 0.312 | 0.206 | 11 |
| `a3_unif_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 1.74x [1.57x-1.92x] | 1.229 | 0.765 | 5 |
| `a3_ties_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.23x [1.98x-2.51x] | 0.879 | 0.380 | 5 |
| `a3_geom_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.59x [2.46x-2.73x] | 5.171 | 1.883 | 5 |
| `a3_wide_250x1000` | $250 \times 1000$ | 1000 | possible | SIMD faster | 1.54x [1.04x-2.29x] | 0.351 | 0.209 | 5 |
| `a3_tall_1000x250` | $1000 \times 250$ | 1000 | possible | SIMD faster | 1.65x [1.54x-1.77x] | 0.443 | 0.251 | 5 |
| `a3_unif_1000x1000` | $1000 \times 1000$ | 1000 | possible | SIMD faster | 1.64x [1.52x-1.75x] | 5.888 | 3.519 | 5 |
| `a3_unif_2000x2000` | $2000 \times 2000$ | 2000 | possible | SIMD faster | 1.49x [1.45x-1.53x] | 30.020 | 20.459 | 5 |
<!-- END GENERATED:ASSIGN_SIMD_TABLE -->

## 7. Production Binary Footprint and Linker Dead-Code Elimination

Standalone `CGO_ENABLED=0` binaries compiled across the four canonical `goblin/assign` and `goblin` build profiles (`bench/results/goblin_binary_size.json`), verifying that unreferenced `WithCertified`, `WithVIPRTrace`, `encoding/json`, and (in `goblin/assign`) `math/big` symbols are eliminated by the Go linker:

<!-- BEGIN GENERATED:BINARY_SIZE_TABLE -->
| Profile | Default Raw / Stripped (KiB) | `GOEXPERIMENT=simd` Raw / Stripped (KiB) | Stripped Delta vs. Default | `goblin` Text (KiB) | `math/big` Syms | `encoding/json` Syms | `VIPR` Syms | `Certif` Syms |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `assign` default (`LinearSum` + `SolveInto`) | 2822.8 / **1768.2** | 2858.1 / **1832.2** | baseline | 118.7 | `0` | `0` | `0` | `0` |
| `assign` certified (`+ assign.WithCertified(true)`) | 2942.9 / **1844.2** | 2980.7 / **1916.2** | +76.0 KiB (+4.3%) | 177.2 | `0` | `0` | `0` | `17` |
| `goblin` default (`Model.Solve`, `DefaultOptions`) | 5914.0 / **3784.2** | 5809.7 / **3804.2** | baseline | 1172.1 | `130` | `0` | `0` | `0` |
| `goblin` certified + VIPR (`+ WithCertified + WithVIPRTrace`) | 7436.4 / **4808.2** | 7298.9 / **4828.2** | +1024.0 KiB (+27.1%) | 1779.3 | `159` | `0` | `227` | `21` |
<!-- END GENERATED:BINARY_SIZE_TABLE -->

## 8. Combinatorial Group-Item Allocation (Automatic `Model.Solve` Dispatch vs. Pure Branch-and-Cut)

The 13-family combinatorial MAD corpus (`testdata/mad_corpus/manifest.json`; 131 randomized trials across the `pmad_base_g10_i2` base instance with exact Trial-0 optimum `24137`, 8 PMAD families across $G \in \{6, 10, 20\}$, $I \in \{4..12\}$, and $\lambda \in \{0.25, 1.0\}$, plus 4 random-weight controls) evaluates default `Model.Solve` (automatic algebraic MAD detection routed to `internal/mad`, alongside internal `StrategyDP` and `StrategyBruteForce` breakdowns when DFS states are at most `250,000`) against 250 ms-capped pure Branch-and-Cut (`WithCombinatorialSearch(false)` on `BackendGo`, in-process `BackendCBC`, and Python `PuLP + CBC` subprocess execution) with `1e-9` combinatorial parity and `[BestBound, Incumbent]` containment.

### 8.1 Aggregate Combinatorial MAD Summary

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Auto Trial (Med) Sum (ms) | DP Trial (Med) Sum (ms) | DFS Trial (Med) Sum (ms) | MILP Go Trial (Med) Sum (ms) [Opt] | In-Process CBC Trial (Med) Sum (ms) [Opt] | Python PuLP+CBC Trial (Med) Sum (ms) [Opt] | Equal-Family `MILP Go / Auto` [95% CI] | Equal-Family `CBC / Auto` [95% CI] | Equal-Family `Python / Auto` [95% CI] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| PMAD base (`G = 10, I = 2`) | 1 (11) | 0.381 (0.0335) | 0.103 (0.0093) | 1.020 (0.0914) | 912.9 (16.0) [8/11] | 729.0 (64.9) [11/11] | 1615.3 (181.3) [11/11] | **819.3x** | **1737.9x** | **3507.9x** |
| PMAD small & medium (`I <= 10`) | 6 (66) | 100.113 (9.068) | 97.454 (8.778) | 393.197 (35.500) [2/6] | 15662.5 (1500.7) [9/66] | 12779.6 (1166.9) [27/66] | 16003.5 (1453.9) [23/66] | **424.7x** [76.7x-2352.5x] | **307.1x** [81.3x-1159.9x] | **429.9x** [87.9x-2101.8x] |
| PMAD large (`I = 12`) | 2 (10) | 306.637 (61.232) | 305.466 (60.884) | skip (>250k) | 2502.1 (500.4) [0/10] | 2543.7 (508.2) [0/10] | 2767.9 (554.0) [0/10] | **8.7x** [0.1x-1049.1x] | **8.9x** [0.1x-950.5x] | **9.7x** [0.1x-729.1x] |
| Random-weight MAD controls (`I <= 12`) | 4 (44) | 5.117 (0.455) | 4.232 (0.383) | 297.869 (26.878) | 2231.7 (260.2) [39/44] | 3894.5 (372.4) [35/44] | 5058.9 (509.7) [34/44] | **122.9x** [23.0x-656.8x] | **600.8x** [288.2x-1252.8x] | **1179.8x** [516.9x-2692.5x] |
| **All 13 combinatorial MAD families** | 13 (131) | 412.248 (70.789) | 407.254 (70.054) | 692.086 (62.469) [7/13] | 21309.2 (2277.3) [56/131] | 19946.8 (2112.5) [73/131] | 25445.6 (2698.8) [68/131] | **167.9x** [53.9x-523.0x] | **250.2x** [85.0x-736.1x] | **384.5x** [112.5x-1313.4x] |
<!-- END GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->

### 8.2 Full 13-Family Combinatorial MAD Pipeline Comparison

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
| Problem ID | $G \times I \times T$ | $\lambda$ | Auto Strategy | Auto Med (ms) | DP Med (ms) | DFS Med (ms) | MILP Go 250 ms | In-Process CBC 250 ms | Python PuLP+CBC 250 ms | Trial 0 Obj | Parity |
| :--- | :---: | ---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `pmad_base_g10_i2` | $10 \times 2 \times 6$ | 1.00 | `DP` | 0.0335 | 0.0093 | 0.0914 | 15.99 (8/11 opt) | 64.89 (`Optimal`) | 181.26 (`Optimal`) | 24137.0 | `OK` |
| `pmad_g6_i6_lam025` | $6 \times 6 \times 6$ | 0.25 | `DP` | 0.111 | 0.0886 | 26.643 | 250.04 (5/11 opt) | 101.02 (`Optimal`) | 177.32 (`Optimal`) | 13259.5 | `OK` |
| `pmad_g6_i10_lam10` | $6 \times 10 \times 6$ | 1.00 | `DP` | 2.907 | 2.879 | skip (>250k) | 250.09 (`TimeLimit`) | 252.06 (1/11 opt) | 274.34 (`TimeLimit`) | 14018.0 | `OK` |
| `pmad_g6_i12_lam025` | $6 \times 12 \times 6$ | 0.25 | `DP` | 19.433 | 19.613 | skip (>250k) | 250.09 (`TimeLimit`) | 251.85 (`TimeLimit`) | 266.32 (`TimeLimit`) | 9787.0 | `OK` |
| `pmad_g10_i4_lam025` | $10 \times 4 \times 6$ | 0.25 | `DP` | 0.0625 | 0.0338 | 8.857 | 250.03 (4/11 opt) | 54.75 (`Optimal`) | 149.54 (`Optimal`) | 23954.0 | `OK` |
| `pmad_g10_i8_lam10` | $10 \times 8 \times 6$ | 1.00 | `DP` | 0.795 | 0.729 | skip (>250k) | 250.16 (`TimeLimit`) | 253.20 (2/11 opt) | 282.81 (`TimeLimit`) | 21928.0 | `OK` |
| `pmad_g10_i10_lam025` | $10 \times 10 \times 6$ | 0.25 | `DP` | 4.891 | 4.790 | skip (>250k) | 250.24 (`TimeLimit`) | 252.25 (1/11 opt) | 283.91 (1/11 opt) | 22570.0 | `OK` |
| `pmad_g20_i6_lam10` | $20 \times 6 \times 6$ | 1.00 | `DP` | 0.302 | 0.257 | skip (>250k) | 250.17 (`TimeLimit`) | 253.64 (1/11 opt) | 286.01 (`TimeLimit`) | 43530.0 | `OK` |
| `pmad_g20_i12_lam10` | $20 \times 12 \times 6$ | 1.00 | `DP` | 41.799 | 41.271 | skip (>250k) | 250.28 (`TimeLimit`) | 256.37 (`TimeLimit`) | 287.63 (`TimeLimit`) | 38256.0 | `OK` |
| `mad_comb_rand_g2_i4` | $2 \times 4 \times 6$ | 0.00 | `BruteForce` | 0.0153 | 0.0037 | 0.0023 | 0.52 (`Optimal`) | 10.64 (`Optimal`) | 35.06 (`Optimal`) | 4601.0 | `OK` |
| `mad_comb_rand_g2_i8` | $2 \times 8 \times 6$ | 0.00 | `BruteForce` | 0.0373 | 0.0316 | 0.0187 | 3.17 (`Optimal`) | 12.48 (`Optimal`) | 45.81 (`Optimal`) | 5975.0 | `OK` |
| `mad_comb_rand_g3_i9` | $3 \times 9 \times 6$ | 0.00 | `DP` | 0.0658 | 0.0433 | 0.249 | 18.22 (`Optimal`) | 97.90 (`Optimal`) | 165.37 (`Optimal`) | 7720.0 | `OK` |
| `mad_comb_rand_g4_i12` | $4 \times 12 \times 6$ | 0.00 | `DP` | 0.336 | 0.304 | 26.608 | 238.26 (6/11 opt) | 251.41 (2/11 opt) | 263.46 (1/11 opt) | 7905.0 | `OK` |
<!-- END GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
