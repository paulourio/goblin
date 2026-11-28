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
- **Unified telemetry source**: fingerprint `441e40da3b2ac021` (commit `ef1e048b98832c97d2512d079248e4830d5e9e07`), Go toolchains default `go1.27.3-X:nodwarf5` and SIMD `go1.27.3-X:simd`, Linux kernel `6.18.64-gentoo-r1-x86_64`; the documentation gate rejects any telemetry file whose commit, fingerprint, toolchain SIMD mode, or kernel differs.
- **CPU affinity**: goblin `6`; Python + CBC `6`; Python + SciPy `6`.
- **Python MILP reference**: PuLP `4.2.0`, `CBC devel (git:c1c171ec)` (`cbc`, SHA-256 `0be2af228dd0056d`, `ratioGap=1e-6`, `allowableGap=1e-6`).
- **Python LSAP reference**: SciPy `1.18.1` (`scipy.optimize.linear_sum_assignment`, C++ `rectangular_lsap`), NumPy `2.5.4`.
- **CBC subprocess spawn floor**: 8.05 ms median on a 1-variable MILP and 7.26 ms median on a 1-variable LP (measured separately for provenance; summary tables report unadjusted wall times and paired ratios without floor subtraction).
- **goblin `WithCBC()` backend**: COIN-OR CBC/CLP `devel` (commit `c1c171ec`, vendored in `third_party/Cbc` and built with `-O3 -DNDEBUG`), linked in-process through `cgo` when built with `-tags cbc` (`gb.WithCBC()`). Both Python `PuLP + CBC` and in-process `BackendCBC` run the same `c1c171ec` solver stack at matching `1e-6` relative and absolute MIP gap tolerances; untouched default settings map `MaxCutPasses` to `passC = 30` and `MaxNodes` to unlimited on `BackendCBC`, while honoring explicit `WithMaxNodes` and `WithMaxCutPasses` overrides.
<!-- END GENERATED:PROVENANCE -->

## 2. Aggregate Workload Tier Summary

Tier 1 micro-models are dominated by Python subprocess spawn overhead, and the planted-gap MAD family is constructed so that root heuristics close the gap without branching; the bold row isolates solver-dominated Tier 2 and Tier 3 non-planted MILPs across paired trial instances.

<!-- BEGIN GENERATED:TIER_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `Py / Go` GeoMean [Clustered 95% CI] | Pooled Trial `Py / Go` | Equal-Family `Go / CBC` | `Go` Trial (Med) Sum (ms) | `CBC` Trial (Med) Sum (ms) | `Py` Trial (Med) Sum (ms) | Per-Instance `Py / Go` Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Canonical micro-models (`N <= 26`, spawn-dominated) | 10 (110) | **384.07x** [177.39x-831.58x] | 384.07x | 0.05x | 9.5 (0.8) | 156.4 (14.7) | 1290.1 (120.1) | 589.32x [42.86x-2652.05x] |
| Tier 2: Target p90 MILPs (`30 <= N <= 84`) | 13 (143) | **20.44x** [12.24x-34.15x] | 20.44x | 0.18x | 570.6 (38.7) | 1780.7 (159.1) | 4728.4 (456.1) | 26.28x [1.40x-174.01x] |
| Tier 3: Large tail MILPs (`145 <= N <= 4036`) | 8 (40) | **9.67x** [4.55x-20.58x] | 9.67x | 0.26x | 938.4 (175.3) | 2768.3 (544.0) | 6565.6 (1123.2) | 9.70x [1.04x-64.02x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **12.89x** [7.48x-22.21x] | 14.34x | 0.21x | 1165.3 (164.0) | 3060.3 (400.8) | 7291.7 (1045.0) | 12.98x [1.40x-174.01x] |
| Tier 3 non-MAD MILPs | 4 (20) | **7.24x** [1.28x-40.90x] | 7.24x | 0.29x | 604.4 (126.2) | 1339.8 (246.9) | 2966.7 (625.3) | 5.14x [1.45x-64.02x] |
| Planted-gap MAD family (zero root LP gap by design) | 8 (64) | **26.78x** [11.90x-60.30x] | 35.21x | 0.18x | 344.6 (50.0) | 1502.5 (303.5) | 4118.7 (545.1) | 35.26x [1.04x-150.53x] |
| Random-weight MAD (negative controls) | 3 (33) | **16.61x** [0.74x-371.56x] | 16.61x | 0.19x | 334.9 (23.4) | 1006.6 (101.1) | 2448.9 (270.5) | 15.15x [1.40x-116.57x] |
| All non-planted families (Tiers 1-3) | 23 (229) | **51.35x** [21.55x-122.34x] | 63.05x | 0.12x | 1173.8 (164.8) | 3202.9 (414.3) | 8465.4 (1154.4) | 48.60x [1.40x-2652.05x] |
| All 31 synthetic corpus families | 31 (293) | **43.41x** [22.38x-84.18x] | 55.51x | 0.14x | 1518.4 (214.8) | 4705.5 (717.8) | 12584.1 (1699.4) | 41.25x [1.04x-2652.05x] |
<!-- END GENERATED:TIER_SUMMARY_TABLE -->

### 2.1 Pure-Go vs. In-Process C++ CBC Aggregate Summary

Comparing `BackendGo` directly against in-process `BackendCBC` removes Python MPS formatting and subprocess spawn overhead across the same five workload subsets:

<!-- BEGIN GENERATED:CBC_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `BackendCBC / BackendGo` Total [Clustered 95% CI] | Equal-Family `BackendCBC / BackendGo` Solve [Clustered 95% CI] | `BackendGo` Trial (Med) Sum (ms) | `BackendCBC` Trial (Med) Sum (ms) | Per-Instance `CBC / Go` Total Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Micro-models (`N <= 26`) | 10 (110) | **18.35x** [8.02x-42.00x] | **39.54x** [12.58x-124.32x] | 9.5 (0.8) | 156.4 (14.7) | 15.01x [2.91x-107.34x] |
| Tier 2: Medium MILPs (`30 <= N <= 84`) | 13 (143) | **5.52x** [4.03x-7.56x] | **6.17x** [4.29x-8.88x] | 570.6 (38.7) | 1780.7 (159.1) | 5.81x [0.59x-41.55x] |
| Tier 3: Large MILPs (`145 <= N <= 4036`) | 8 (40) | **3.80x** [2.13x-6.78x] | **4.18x** [2.25x-7.75x] | 938.4 (175.3) | 2768.3 (544.0) | 3.76x [0.39x-13.10x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **4.66x** [3.17x-6.86x] | **4.88x** [3.22x-7.41x] | 1165.3 (164.0) | 3060.3 (400.8) | 5.16x [0.59x-41.55x] |
| All 31 synthetic families | 31 (293) | **7.39x** [5.07x-10.76x] | **10.16x** [6.07x-17.01x] | 1518.4 (214.8) | 4705.5 (717.8) | 6.78x [0.39x-107.34x] |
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
| `t1_std_lp` | 3 | 3 | **773.8x** [593.5x-876.8x] | 0.01 | 8.02 | 0.00 | 7.94 | 0.006 | 0.075 | `OK` |
| `t1_std_lp_max` | 3 | 3 | **813.8x** [554.0x-1171.8x] | 0.01 | 8.35 | 0.00 | 8.27 | 0.006 | 0.080 | `OK` |
| `t1_std_mip` | 3 | 3 | **745.0x** [537.2x-1022.0x] | 0.01 | 9.00 | 0.01 | 8.92 | 0.006 | 0.075 | `OK` |
| `t1_mip_float_obj` | 3 | 3 | **811.7x** [601.6x-1017.0x] | 0.01 | 9.33 | 0.01 | 9.25 | 0.006 | 0.081 | `OK` |
| `t1_whiskas` | 6 | 5 | **501.0x** [419.3x-648.2x] | 0.02 | 7.80 | 0.01 | 7.69 | 0.008 | 0.108 | `OK` |
| `t1_furniture` | 2 | 3 | **277.6x** [82.2x-715.1x] | 0.03 | 9.52 | 0.02 | 9.44 | 0.006 | 0.074 | `OK` |
| `t1_knapsack_12` | 12 | 3 | **104.1x** [48.8x-304.7x] | 0.13 | 11.06 | 0.11 | 10.95 | 0.012 | 0.113 | `OK` |
| `t1_infeasible_mip` | 2 | 1 | **1639.1x** [851.6x-2652.1x] | 0.00 | 7.56 | 0.00 | 7.49 | 0.004 | 0.067 | `OK` |
| `t1_mad_g2_i4` | 26 | 34 | **111.0x** [72.7x-150.5x] | 0.09 | 10.78 | 0.05 | 10.53 | 0.031 | 0.243 | `OK` |
| `t1_mad_rand_g2_i4` | 26 | 34 | **69.6x** [42.9x-116.6x] | 0.51 | 38.71 | 0.48 | 38.46 | 0.030 | 0.254 | `OK` |
| `t2_mkp_30` | 30 | 6 | **10.1x** [5.3x-15.0x] | 2.46 | 29.25 | 2.44 | 29.07 | 0.024 | 0.188 | `OK` |
| `t2_mkp_50` | 50 | 8 | **5.3x** [2.5x-30.4x] | 5.35 | 19.04 | 5.32 | 18.76 | 0.033 | 0.282 | `OK` |
| `t2_cflp_36` | 36 | 11 | **55.5x** [22.4x-174.0x] | 0.21 | 10.97 | 0.18 | 10.78 | 0.020 | 0.195 | `OK` |
| `t2_cflp_49` | 49 | 13 | **38.6x** [23.1x-98.9x] | 0.37 | 12.21 | 0.34 | 11.96 | 0.025 | 0.239 | `OK` |
| `t2_gap_45` | 45 | 13 | **20.3x** [4.1x-74.2x] | 0.92 | 15.37 | 0.90 | 15.16 | 0.025 | 0.226 | `OK` |
| `t2_lotsizing_48` | 48 | 32 | **12.1x** [5.2x-27.5x] | 4.40 | 73.42 | 4.37 | 73.15 | 0.033 | 0.265 | `OK` |
| `t2_binpack_44` | 44 | 14 | **14.0x** [5.6x-27.2x] | 1.05 | 14.79 | 1.02 | 14.57 | 0.024 | 0.227 | `OK` |
| `t2_setcover_50` | 50 | 20 | **49.0x** [6.2x-141.1x] | 0.25 | 12.89 | 0.18 | 12.56 | 0.039 | 0.334 | `OK` |
| `t2_mad_g2_i8` | 34 | 38 | **63.8x** [57.7x-71.9x] | 0.18 | 11.42 | 0.14 | 11.09 | 0.040 | 0.332 | `OK` |
| `t2_mad_g3_i9` | 54 | 54 | **39.5x** [32.6x-48.1x] | 0.29 | 11.46 | 0.17 | 10.99 | 0.111 | 0.453 | `OK` |
| `t2_mad_g4_i12` | 84 | 72 | **33.9x** [31.2x-35.9x] | 0.40 | 13.48 | 0.31 | 12.80 | 0.085 | 0.676 | `OK` |
| `t2_mad_rand_g2_i8` | 34 | 38 | **9.5x** [3.5x-25.8x] | 3.74 | 51.31 | 3.65 | 50.97 | 0.054 | 0.333 | `OK` |
| `t2_mad_rand_g3_i9` | 54 | 54 | **6.9x** [1.4x-28.5x] | 19.12 | 180.49 | 19.05 | 180.02 | 0.071 | 0.477 | `OK` |
| `t3_mkp_200` | 200 | 8 | **4.2x** [3.2x-5.3x] | 25.97 | 118.53 | 25.88 | 117.87 | 0.093 | 0.632 | `OK` |
| `t3_cflp_300` | 300 | 34 | **30.7x** [7.4x-64.0x] | 6.77 | 257.00 | 6.66 | 256.05 | 0.121 | 0.983 | `OK` |
| `t3_lotsizing_504` | 504 | 336 | **2.5x** [1.4x-4.4x] | 84.83 | 165.54 | 84.57 | 163.58 | 0.262 | 1.956 | `OK` |
| `t3_sched_1000` | 1000 | 100 | **8.6x** [4.0x-14.5x] | 8.59 | 84.23 | 8.21 | 81.16 | 0.387 | 2.942 | `OK` |
| `t3_mad_g5_i20` | 145 | 95 | **28.9x** [23.2x-34.4x] | 0.65 | 18.85 | 0.48 | 17.67 | 0.162 | 1.113 | `OK` |
| `t3_mad_g6_i30` | 234 | 120 | **17.2x** [10.5x-22.7x] | 1.20 | 20.24 | 0.92 | 18.34 | 0.253 | 1.827 | `OK` |
| `t3_mad_g10_i100` | 1090 | 250 | **5.7x** [1.0x-14.0x] | 9.43 | 64.86 | 8.16 | 56.36 | 1.286 | 8.761 | `OK` |
| `t3_mad_g4_i1000` | 4036 | 1060 | **9.9x** [4.2x-23.5x] | 37.82 | 393.97 | 32.55 | 356.35 | 5.113 | 37.518 | `OK` |
<!-- END GENERATED:FULL_PIPELINE_TABLE -->

## 4. Scalar vs. `GOEXPERIMENT=simd` Build

Ratios are geometric means of per-trial `scalar / SIMD` solve times over the same instances, with 95% t-intervals on the log ratios. "Reachable" is a necessary condition only: the AVX2 `Dot64`/`Axpy64`/`Scale64` paths need a slice of length at least 32, which requires `n + m >= 32`.

<!-- BEGIN GENERATED:SIMD_SUMMARY -->
- **Negative controls** (`n + m < 32`, no AVX2 kernel can run): 5 of 8 have a 95% interval excluding 1. Observed shifts on these micro-models reflect binary code layout and run-to-run variance under `GOEXPERIMENT=simd`, not vector execution.
- **Instances where AVX2 can run**: 0 faster, 6 slower, 17 with no detectable effect, out of 23.
<!-- END GENERATED:SIMD_SUMMARY -->

<!-- BEGIN GENERATED:SIMD_EFFECT_TABLE -->
| Problem ID | `n + m` | AVX2 `Dot64`/`Axpy64` reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `t1_std_lp` | 6 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.10x [1.01x-1.19x] | 0.004 | 0.004 | 11 |
| `t1_std_lp_max` | 6 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.18x [1.03x-1.35x] | 0.004 | 0.003 | 11 |
| `t1_std_mip` | 6 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.22x [1.10x-1.35x] | 0.006 | 0.005 | 11 |
| `t1_mip_float_obj` | 6 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.14x [1.01x-1.27x] | 0.005 | 0.005 | 11 |
| `t1_whiskas` | 11 | no (control) | identical source | 0.98x [0.97x-1.00x] | 0.007 | 0.007 | 11 |
| `t1_furniture` | 5 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.95x [0.93x-0.98x] | 0.017 | 0.018 | 11 |
| `t1_knapsack_12` | 15 | no (control) | identical source | 0.98x [0.96x-1.01x] | 0.114 | 0.120 | 11 |
| `t1_infeasible_mip` | 3 | no (control) | identical source | 0.96x [0.91x-1.02x] | 0.000 | 0.000 | 11 |
| `t1_mad_g2_i4` | 60 | possible | no detectable effect | 1.01x [0.96x-1.06x] | 0.053 | 0.051 | 11 |
| `t1_mad_rand_g2_i4` | 60 | possible | SIMD slower | 0.96x [0.93x-0.98x] | 0.483 | 0.508 | 11 |
| `t2_mkp_30` | 36 | possible | SIMD slower | 0.96x [0.95x-0.97x] | 2.440 | 2.612 | 11 |
| `t2_mkp_50` | 58 | possible | SIMD slower | 0.97x [0.96x-0.99x] | 5.322 | 5.475 | 11 |
| `t2_cflp_36` | 47 | possible | no detectable effect | 1.02x [0.99x-1.04x] | 0.182 | 0.173 | 11 |
| `t2_cflp_49` | 62 | possible | no detectable effect | 0.99x [0.96x-1.01x] | 0.343 | 0.342 | 11 |
| `t2_gap_45` | 58 | possible | no detectable effect | 1.00x [0.98x-1.01x] | 0.896 | 0.939 | 11 |
| `t2_lotsizing_48` | 80 | possible | no detectable effect | 0.98x [0.94x-1.02x] | 4.373 | 4.565 | 11 |
| `t2_binpack_44` | 58 | possible | SIMD slower | 0.95x [0.93x-0.98x] | 1.022 | 1.132 | 11 |
| `t2_setcover_50` | 70 | possible | no detectable effect | 0.97x [0.90x-1.04x] | 0.179 | 0.158 | 11 |
| `t2_mad_g2_i8` | 72 | possible | no detectable effect | 1.01x [0.99x-1.04x] | 0.140 | 0.137 | 11 |
| `t2_mad_g3_i9` | 108 | possible | no detectable effect | 1.10x [0.99x-1.24x] | 0.166 | 0.153 | 11 |
| `t2_mad_g4_i12` | 156 | possible | no detectable effect | 1.01x [0.97x-1.05x] | 0.310 | 0.310 | 11 |
| `t2_mad_rand_g2_i8` | 72 | possible | no detectable effect | 1.02x [0.95x-1.10x] | 3.648 | 3.250 | 11 |
| `t2_mad_rand_g3_i9` | 108 | possible | SIMD slower | 0.98x [0.97x-1.00x] | 19.047 | 18.242 | 11 |
| `t3_mkp_200` | 208 | possible | no detectable effect | 1.03x [0.97x-1.09x] | 25.880 | 23.472 | 5 |
| `t3_cflp_300` | 334 | possible | no detectable effect | 1.02x [0.93x-1.12x] | 6.659 | 7.387 | 5 |
| `t3_lotsizing_504` | 840 | possible | no detectable effect | 0.99x [0.97x-1.01x] | 84.565 | 84.059 | 5 |
| `t3_sched_1000` | 1100 | possible | no detectable effect | 0.97x [0.88x-1.08x] | 8.208 | 8.396 | 5 |
| `t3_mad_g5_i20` | 240 | possible | SIMD slower | 0.90x [0.81x-0.99x] | 0.478 | 0.548 | 5 |
| `t3_mad_g6_i30` | 354 | possible | no detectable effect | 1.02x [0.99x-1.05x] | 0.920 | 0.912 | 5 |
| `t3_mad_g10_i100` | 1340 | possible | no detectable effect | 0.97x [0.83x-1.12x] | 8.157 | 8.117 | 5 |
| `t3_mad_g4_i1000` | 5096 | possible | no detectable effect | 1.04x [0.94x-1.15x] | 32.549 | 29.795 | 5 |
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
| `t1_std_mip` | **0.01** (1 / 0) | 0.01 (1 / 0) | 0.01 (1) | 0.01 (3) | 0.002 | 64.00 | 58.00 |
| `t1_mip_float_obj` | **0.01** (1 / 0) | 0.01 (1 / 0) | 0.01 (1) | 0.01 (3) | 0.002 | 64.95 | 58.90 |
| `t1_whiskas` | **0.01** (1 / 0) | 0.01 (1 / 0) | 0.01 (1) | 0.01 (1) | 0.004 | 0.52 | 0.52 |
| `t1_furniture` | **0.02** (1 / 0) | 0.01 (1 / 0) | 0.02 (1) | 0.02 (1) | 0.003 | 1075.00 | 1075.00 |
| `t1_knapsack_12` | **0.11** (1 / 8) | 0.13 (2 / 8) | 0.18 (18) | 0.27 (35) | 0.009 | 513.24 | 578.65 |
| `t1_infeasible_mip` | **0.00** (0 / 0) | 0.00 (0 / 0) | 0.00 (0) | 0.00 (0) | 0.001 | 0.00 | 1.50 |
| `t1_mad_g2_i4` | **0.05** (1 / 0) | 0.04 (1 / 0) | 0.05 (1) | 0.68 (4) | 0.097 | 2400.00 | 2400.00 |
| `t1_mad_rand_g2_i4` | **0.48** (2 / 0) | 0.61 (12 / 0) | 0.59 (12) | 0.88 (109) | 0.112 | 4601.00 | 4257.00 |
| `t2_mkp_30` | **2.44** (5 / 9) | 3.44 (40 / 9) | 1.26 (51) | 1.14 (61) | 0.031 | 1917.24 | 1966.92 |
| `t2_mkp_50` | **5.32** (1 / 4) | 16.24 (2 / 4) | 6.58 (118) | 5.67 (111) | 0.047 | 2620.01 | 2648.37 |
| `t2_cflp_36` | **0.18** (1 / 2) | 0.25 (3 / 2) | 0.19 (7) | 0.20 (7) | 0.029 | 801.17 | 781.97 |
| `t2_cflp_49` | **0.34** (1 / 10) | 0.64 (4 / 10) | 0.34 (9) | 0.32 (9) | 0.037 | 909.02 | 827.30 |
| `t2_gap_45` | **0.90** (1 / 9) | 0.46 (1 / 9) | 1.91 (41) | 2.21 (60) | 0.030 | 195.18 | 178.04 |
| `t2_lotsizing_48` | **4.37** (2 / 37) | 7.73 (25 / 37) | 3.74 (162) | 3.91 (199) | 0.066 | 2245.81 | 2052.34 |
| `t2_binpack_44` | **1.02** (2 / 6) | 1.80 (5 / 6) | 9.50 (772) | 31.57 (1941) | 0.030 | 30.32 | 29.30 |
| `t2_setcover_50` | **0.18** (1 / 6) | 0.38 (2 / 6) | 0.71 (6) | 0.66 (6) | 0.034 | 58.10 | 56.84 |
| `t2_mad_g2_i8` | **0.14** (1 / 0) | 0.95 (8 / 0) | 0.80 (8) | 0.76 (9) | 0.107 | 2400.00 | 2400.00 |
| `t2_mad_g3_i9` | **0.17** (1 / 0) | 0.17 (2 / 0) | 0.14 (2) | 3.01 (13) | 0.281 | 4800.00 | 4800.00 |
| `t2_mad_g4_i12` | **0.31** (1 / 0) | 3.59 (22 / 0) | 3.36 (22) | 5.74 (23) | 0.381 | 8000.00 | 8000.00 |
| `t2_mad_rand_g2_i8` | **3.65** (43 / 0) | 3.20 (112 / 0) | 3.19 (112) | 4.07 (45) | 0.167 | 5975.00 | 5894.00 |
| `t2_mad_rand_g3_i9` | **19.05** (196 / 0) | 36.22 (188 / 0) | 36.15 (188) | 88.30 (682) | 0.302 | 7720.00 | 6060.00 |
| `t3_mkp_200` | **25.88** (250 / 14) | 115.66 (1135 / 16) | 239.51 (5000, `NodeLimit`) | 218.40 (5000, `NodeLimit`) | 0.141 | 12906.80 | 12955.46 |
| `t3_cflp_300` | **6.66** (1 / 28) | 20.26 (54 / 34) | 9.76 (116) | 9.83 (118) | 0.186 | 2187.30 | 2081.53 |
| `t3_lotsizing_504` | **84.57** (2 / 206) | 128.92 (376 / 206) | 250.05 (2625, `TimeLimit`) | 250.02 (2781, `TimeLimit`) | 0.786 | 13120.44 | 10518.99 |
| `t3_sched_1000` | **8.21** (31 / 55) | 30.47 (87 / 53) | 250.10 (1602, `TimeLimit`) | 250.11 (1615, `TimeLimit`) | 0.254 | 46818.28 | 46971.09 |
| `t3_mad_g5_i20` | **0.48** (1 / 0) | 3.50 (17 / 0) | 3.73 (17) | 0.56 (1) | 0.690 | 12000.00 | 12000.00 |
| `t3_mad_g6_i30` | **0.92** (1 / 0) | 9.36 (58 / 0) | 9.49 (58) | 15.22 (74) | 1.728 | 16800.00 | 16800.00 |
| `t3_mad_g10_i100` | **8.16** (2 / 0) | 23.87 (25 / 0) | 21.49 (25) | 250.25 (153, `TimeLimit`) | 2.757 | 88000.00 | 88000.00 |
| `t3_mad_g4_i1000` | **32.55** (1 / 0) | 35.30 (2 / 0) | 32.99 (2) | 251.35 (9, `TimeLimit`) | 61.238 | 208000.00 | 208000.00 |
<!-- END GENERATED:FULL_CHECKPOINT_TABLE -->

## 6. Linear Sum Assignment (`goblin/assign` vs. `scipy.optimize.linear_sum_assignment`)

The 22-family synthetic Linear Sum Assignment corpus (`testdata/assign_corpus/manifest.json`; 11 randomized trials per family for Tiers 1-2 and 5 for Tier 3, 200 instances in total) compares pure-Go `assign.LinearSumFlat` against SciPy's C++ `rectangular_lsap` extension in warm state on bit-identical `float64` cost matrices, timing `linear_sum_assignment` without post-solve NumPy array gather overhead.

### 6.1 Aggregate LSAP Tier Summary

<!-- BEGIN GENERATED:ASSIGN_TIER_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `SciPy Solve / goblin` GeoMean [Clustered 95% CI] | Pooled Trial `SciPy Solve / goblin` | Equal-Family `SciPy Total / goblin` | `goblin` Solve Trial (Med) Sum (ms) | SciPy Solve Trial (Med) Sum (ms) | Per-Instance `SciPy Solve / goblin` Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Micro/Small (`N <= 32`) | 6 (66) | **1.46x** [1.20x-1.78x] | 1.46x | 4.46x | 0.237 (0.0207) | 0.332 (0.0304) | 1.48x [0.76x-3.46x] |
| Tier 2: Medium / Target p90 (`64 <= N <= 256`) | 9 (99) | **2.99x** [1.89x-4.73x] | 2.99x | 2.75x | 9.745 (0.862) | 35.033 (3.168) | 2.61x [1.09x-16.94x] |
| Tier 3: Large Tail (`500 <= N <= 2000`) | 7 (35) | **2.77x** [1.80x-4.27x] | 2.77x | 3.62x | 246.241 (48.816) | 1023.063 (201.797) | 2.47x [1.43x-5.91x] |
| Square families ($m = n$) | 16 (146) | **2.70x** [1.98x-3.68x] | 2.64x | 3.66x | 250.893 (48.774) | 1046.688 (202.890) | 2.36x [0.76x-16.94x] |
| Rectangular families ($m \neq n$, wide and tall) | 6 (54) | **1.75x** [1.26x-2.44x] | 1.65x | 2.86x | 5.330 (0.925) | 11.740 (2.105) | 1.86x [0.90x-2.77x] |
| Degenerate / structured (ties, rank-1, geometric, sparse) | 7 (65) | **2.22x** [1.12x-4.41x] | 2.35x | 2.70x | 38.820 (6.778) | 68.973 (11.694) | 1.80x [0.76x-16.94x] |
| **All 22 synthetic LSAP families** | 22 (200) | **2.40x** [1.88x-3.06x] | 2.33x | 3.43x | 256.223 (49.699) | 1058.428 (204.995) | 2.06x [0.76x-16.94x] |
<!-- END GENERATED:ASSIGN_TIER_SUMMARY_TABLE -->

### 6.2 Full 22-Family LSAP Pipeline Comparison

<!-- BEGIN GENERATED:ASSIGN_PIPELINE_TABLE -->
| Problem ID | Shape ($m \times n$) | Family | Paired `SciPy Solve / goblin` | GoSolve Med (ms) | SciPySolve Med (ms) | GoTotal Med (ms) | SciPyTotal Med (ms) | Go Solve Mean $\pm$ SD (ms) | SciPy Solve Mean $\pm$ SD (ms) | Trial 0 Obj | Parity |
| :--- | :---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `a1_canon_4x4` | $4 \times 4$ | `canonical` | **1.90x** | 0.0005 | 0.0009 | 0.0006 | 0.0117 | $0.0005 \pm 0.0001$ | $0.0010 \pm 0.0004$ | 275.00 | `OK` |
| `a1_unif_10x10` | $10 \times 10$ | `uniform` | **1.46x** | 0.0018 | 0.0025 | 0.0020 | 0.0109 | $0.0018 \pm 0.0004$ | $0.0025 \pm 0.0005$ | 18107.93 | `OK` |
| `a1_ties_20x20` | $20 \times 20$ | `integer_ties` | **1.64x** | 0.0038 | 0.0066 | 0.0056 | 0.0163 | $0.0040 \pm 0.0015$ | $0.0065 \pm 0.0017$ | 4.00 | `OK` |
| `a1_wide_16x32` | $16 \times 32$ | `wide` | **1.18x** | 0.0037 | 0.0042 | 0.0056 | 0.0152 | $0.0036 \pm 0.0007$ | $0.0042 \pm 0.0008$ | 5044.66 | `OK` |
| `a1_tall_32x16` | $32 \times 16$ | `tall` | **1.18x** | 0.0037 | 0.0046 | 0.0056 | 0.0161 | $0.0041 \pm 0.0010$ | $0.0047 \pm 0.0009$ | 2840.65 | `OK` |
| `a1_sparse_24x24` | $24 \times 24$ | `sparse` | **1.54x** | 0.0071 | 0.0116 | 0.0120 | 0.0348 | $0.0075 \pm 0.0029$ | $0.0112 \pm 0.0020$ | 2261.00 | `OK` |
| `a2_unif_64x64` | $64 \times 64$ | `uniform` | **2.71x** | 0.0310 | 0.0762 | 0.0450 | 0.104 | $0.0282 \pm 0.0071$ | $0.0745 \pm 0.0106$ | 16825.55 | `OK` |
| `a2_unif_100x100` | $100 \times 100$ | `uniform` | **3.27x** | 0.0578 | 0.186 | 0.0901 | 0.242 | $0.0585 \pm 0.0089$ | $0.191 \pm 0.0286$ | 15794.03 | `OK` |
| `a2_ties_100x100` | $100 \times 100$ | `integer_ties` | **2.11x** | 0.0512 | 0.100 | 0.0904 | 0.153 | $0.0490 \pm 0.0045$ | $0.104 \pm 0.0152$ | 1.00 | `OK` |
| `a2_geom_100x100` | $100 \times 100$ | `geometric` | **1.58x** | 0.152 | 0.234 | 0.178 | 0.284 | $0.164 \pm 0.0478$ | $0.255 \pm 0.0489$ | 610058.93 | `OK` |
| `a2_rank1_100x100` | $100 \times 100$ | `rank1` | **11.72x** | 0.0663 | 0.736 | 0.0861 | 0.820 | $0.0635 \pm 0.0120$ | $0.732 \pm 0.0190$ | 20173201.47 | `OK` |
| `a2_wide_80x200` | $80 \times 200$ | `wide` | **1.94x** | 0.0383 | 0.0756 | 0.0733 | 0.153 | $0.0402 \pm 0.0064$ | $0.0778 \pm 0.0097$ | 3410.92 | `OK` |
| `a2_tall_200x80` | $200 \times 80$ | `tall` | **2.04x** | 0.0413 | 0.0853 | 0.0703 | 0.164 | $0.0435 \pm 0.0109$ | $0.0874 \pm 0.0090$ | 4329.48 | `OK` |
| `a2_max_128x128` | $128 \times 128$ | `maximize` | **3.56x** | 0.0851 | 0.306 | 0.116 | 0.396 | $0.0882 \pm 0.0151$ | $0.312 \pm 0.0332$ | 1233885.41 | `OK` |
| `a2_unif_256x256` | $256 \times 256$ | `uniform` | **3.90x** | 0.339 | 1.368 | 0.451 | 1.812 | $0.350 \pm 0.0642$ | $1.352 \pm 0.130$ | 14858.73 | `OK` |
| `a3_unif_500x500` | $500 \times 500$ | `uniform` | **3.75x** | 1.333 | 5.570 | 2.107 | 8.429 | $1.520 \pm 0.291$ | $5.635 \pm 0.415$ | 16720.22 | `OK` |
| `a3_ties_500x500` | $500 \times 500$ | `integer_ties` | **1.69x** | 0.935 | 1.584 | 1.539 | 4.406 | $0.931 \pm 0.0523$ | $1.574 \pm 0.0618$ | 0.00 | `OK` |
| `a3_geom_500x500` | $500 \times 500$ | `geometric` | **1.61x** | 5.563 | 9.021 | 5.868 | 11.039 | $6.198 \pm 2.326$ | $9.782 \pm 2.817$ | 1396753.69 | `OK` |
| `a3_wide_250x1000` | $250 \times 1000$ | `wide` | **2.44x** | 0.369 | 0.892 | 0.792 | 4.121 | $0.372 \pm 0.0285$ | $0.906 \pm 0.0624$ | 2515.07 | `OK` |
| `a3_tall_1000x250` | $1000 \times 250$ | `tall` | **2.16x** | 0.469 | 1.044 | 0.911 | 4.400 | $0.493 \pm 0.0678$ | $1.059 \pm 0.0434$ | 2394.37 | `OK` |
| `a3_unif_1000x1000` | $1000 \times 1000$ | `uniform` | **4.98x** | 6.192 | 30.434 | 8.584 | 41.208 | $6.149 \pm 0.250$ | $30.689 \pm 2.505$ | 16203.23 | `OK` |
| `a3_unif_2000x2000` | $2000 \times 2000$ | `uniform` | **4.64x** | 33.956 | 153.253 | 42.793 | 213.504 | $33.586 \pm 4.253$ | $154.967 \pm 9.523$ | 16450.52 | `OK` |
<!-- END GENERATED:ASSIGN_PIPELINE_TABLE -->

### 6.3 LSAP Scalar vs. `GOEXPERIMENT=simd` (`AllAbsLE64`, `MinReducedSkip64`, `InitReducedRow64`, and `Min2ReducedRow64`)

<!-- BEGIN GENERATED:ASSIGN_SIMD_SUMMARY -->
- **Negative controls** (`max(rows, cols) < 32` with no `>= 8x8` tall transpose and either fused square `Minimize` non-sparse path or `rows * cols < 32`, so no AVX2 kernel runs): 2 of 3 have a 95% interval excluding 1.
- **Instances where AVX2 kernels run** (`max(rows, cols) >= 32`, tall `rows > cols` with `>= 8x8`, or fallback `AllAbsLE64`/`ValidateAndNegate64` at `rows * cols >= 32`): 15 faster, 0 slower, 4 with no detectable effect, out of 19.
<!-- END GENERATED:ASSIGN_SIMD_SUMMARY -->

<!-- BEGIN GENERATED:ASSIGN_SIMD_TABLE -->
| Problem ID | Shape ($m \times n$) | `max(m, n)` | AVX2 kernels reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | :---: | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `a1_canon_4x4` | $4 \times 4$ | 4 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.93x [0.88x-0.98x] | 0.0005 | 0.0005 | 11 |
| `a1_unif_10x10` | $10 \times 10$ | 10 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.04x [1.00x-1.08x] | 0.0018 | 0.0017 | 11 |
| `a1_ties_20x20` | $20 \times 20$ | 20 | no (control) | identical source | 0.98x [0.94x-1.01x] | 0.0038 | 0.0040 | 11 |
| `a1_wide_16x32` | $16 \times 32$ | 32 | possible | no detectable effect | 0.99x [0.84x-1.18x] | 0.0037 | 0.0036 | 11 |
| `a1_tall_32x16` | $32 \times 16$ | 32 | possible | SIMD faster | 1.13x [1.09x-1.17x] | 0.0037 | 0.0035 | 11 |
| `a1_sparse_24x24` | $24 \times 24$ | 24 | possible | no detectable effect | 1.02x [0.95x-1.10x] | 0.0071 | 0.0069 | 11 |
| `a2_unif_64x64` | $64 \times 64$ | 64 | possible | SIMD faster | 1.23x [1.20x-1.26x] | 0.0310 | 0.0249 | 11 |
| `a2_unif_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.33x [1.23x-1.44x] | 0.0578 | 0.0449 | 11 |
| `a2_ties_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.47x [1.20x-1.81x] | 0.0512 | 0.0323 | 11 |
| `a2_geom_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.72x [1.55x-1.92x] | 0.152 | 0.0862 | 11 |
| `a2_rank1_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.27x [1.16x-1.40x] | 0.0663 | 0.0499 | 11 |
| `a2_wide_80x200` | $80 \times 200$ | 200 | possible | no detectable effect | 1.24x [0.94x-1.64x] | 0.0383 | 0.0304 | 11 |
| `a2_tall_200x80` | $200 \times 80$ | 200 | possible | no detectable effect | 0.95x [0.55x-1.65x] | 0.0413 | 0.0320 | 11 |
| `a2_max_128x128` | $128 \times 128$ | 128 | possible | SIMD faster | 1.34x [1.20x-1.49x] | 0.0851 | 0.0623 | 11 |
| `a2_unif_256x256` | $256 \times 256$ | 256 | possible | SIMD faster | 1.60x [1.54x-1.66x] | 0.339 | 0.208 | 11 |
| `a3_unif_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 1.93x [1.61x-2.32x] | 1.333 | 0.775 | 5 |
| `a3_ties_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.49x [2.32x-2.67x] | 0.935 | 0.363 | 5 |
| `a3_geom_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.70x [2.61x-2.80x] | 5.563 | 2.022 | 5 |
| `a3_wide_250x1000` | $250 \times 1000$ | 1000 | possible | SIMD faster | 1.55x [1.13x-2.13x] | 0.369 | 0.231 | 5 |
| `a3_tall_1000x250` | $1000 \times 250$ | 1000 | possible | SIMD faster | 1.68x [1.38x-2.03x] | 0.469 | 0.285 | 5 |
| `a3_unif_1000x1000` | $1000 \times 1000$ | 1000 | possible | SIMD faster | 1.52x [1.46x-1.58x] | 6.192 | 4.120 | 5 |
| `a3_unif_2000x2000` | $2000 \times 2000$ | 2000 | possible | SIMD faster | 1.39x [1.24x-1.57x] | 33.956 | 25.679 | 5 |
<!-- END GENERATED:ASSIGN_SIMD_TABLE -->

## 7. Production Binary Footprint and Linker Dead-Code Elimination

Standalone `CGO_ENABLED=0` binaries compiled across the four canonical `goblin/assign` and `goblin` build profiles (`bench/results/goblin_binary_size.json`), verifying that unreferenced `WithCertified`, `WithVIPRTrace`, `encoding/json`, and (in `goblin/assign`) `math/big` symbols are eliminated by the Go linker:

<!-- BEGIN GENERATED:BINARY_SIZE_TABLE -->
| Profile | Default Raw / Stripped (KiB) | `GOEXPERIMENT=simd` Raw / Stripped (KiB) | Stripped Delta vs. Default | `goblin` Text (KiB) | `math/big` Syms | `encoding/json` Syms | `VIPR` Syms | `Certif` Syms |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `assign` default (`LinearSum` + `SolveInto`) | 2822.8 / **1768.2** | 2858.1 / **1832.2** | baseline | 118.7 | `0` | `0` | `0` | `0` |
| `assign` certified (`+ assign.WithCertified(true)`) | 2942.9 / **1844.2** | 2980.6 / **1916.2** | +76.0 KiB (+4.3%) | 177.2 | `0` | `0` | `0` | `17` |
| `goblin` default (`Model.Solve`, `DefaultOptions`) | 5920.9 / **3780.2** | 5805.0 / **3800.2** | baseline | 1170.7 | `130` | `0` | `0` | `0` |
| `goblin` certified + VIPR (`+ WithCertified + WithVIPRTrace`) | 7405.8 / **4788.2** | 7264.0 / **4804.2** | +1008.0 KiB (+26.7%) | 1765.0 | `159` | `0` | `220` | `20` |
<!-- END GENERATED:BINARY_SIZE_TABLE -->

## 8. Combinatorial Group-Item Allocation (Automatic `Model.Solve` Dispatch vs. Pure Branch-and-Cut)

The 13-family combinatorial MAD corpus (`testdata/mad_corpus/manifest.json`; 131 randomized trials across the `pmad_base_g10_i2` base instance with exact Trial-0 optimum `24137`, 8 PMAD families across $G \in \{6, 10, 20\}$, $I \in \{4..12\}$, and $\lambda \in \{0.25, 1.0\}$, plus 4 random-weight controls) evaluates default `Model.Solve` (automatic algebraic MAD detection routed to `internal/mad`, alongside internal `StrategyDP` and `StrategyBruteForce` breakdowns when DFS states are at most `250,000`) against 250 ms-capped pure Branch-and-Cut (`WithCombinatorialSearch(false)` on `BackendGo`, in-process `BackendCBC`, and Python `PuLP + CBC` subprocess execution) with `1e-9` combinatorial parity and `[BestBound, Incumbent]` containment.

### 8.1 Aggregate Combinatorial MAD Summary

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Auto Trial (Med) Sum (ms) | DP Trial (Med) Sum (ms) | DFS Trial (Med) Sum (ms) | MILP Go Trial (Med) Sum (ms) [Opt] | In-Process CBC Trial (Med) Sum (ms) [Opt] | Python PuLP+CBC Trial (Med) Sum (ms) [Opt] | Equal-Family `MILP Go / Auto` [95% CI] | Equal-Family `CBC / Auto` [95% CI] | Equal-Family `Python / Auto` [95% CI] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| PMAD base (`G = 10, I = 2`) | 1 (11) | 0.377 (0.0343) | 0.108 (0.0099) | 1.068 (0.0969) | 922.4 (17.5) [8/11] | 771.7 (68.3) [11/11] | 1820.2 (207.0) [11/11] | **857.1x** | **1856.3x** | **3980.1x** |
| PMAD small & medium (`I <= 10`) | 6 (66) | 106.680 (9.649) | 103.198 (9.383) | 418.104 (37.711) [2/6] | 15759.9 (1500.6) [9/66] | 12972.6 (1177.9) [25/66] | 16311.3 (1483.0) [23/66] | **398.8x** [71.8x-2215.7x] | **293.8x** [76.8x-1123.1x] | **411.2x** [82.1x-2059.6x] |
| PMAD large (`I = 12`) | 2 (10) | 337.454 (68.262) | 333.845 (66.463) | skip (>250k) | 2502.3 (500.3) [0/10] | 2547.2 (508.8) [0/10] | 2771.1 (555.0) [0/10] | **7.9x** [0.1x-806.6x] | **8.1x** [0.1x-739.7x] | **8.8x** [0.1x-556.3x] |
| Random-weight MAD controls (`I <= 12`) | 4 (44) | 5.334 (0.483) | 4.555 (0.408) | 311.825 (28.270) | 2281.9 (273.1) [38/44] | 4023.3 (385.1) [34/44] | 5178.5 (525.7) [34/44] | **116.6x** [19.3x-705.9x] | **585.6x** [267.3x-1282.8x] | **1095.7x** [494.0x-2430.3x] |
| **All 13 combinatorial MAD families** | 13 (131) | 449.844 (78.428) | 441.706 (76.265) | 730.997 (66.078) [7/13] | 21466.5 (2291.6) [55/131] | 20314.9 (2140.1) [70/131] | 26081.1 (2770.7) [68/131] | **158.5x** [50.0x-502.7x] | **240.7x** [80.1x-723.5x] | **366.2x** [105.1x-1275.9x] |
<!-- END GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->

### 8.2 Full 13-Family Combinatorial MAD Pipeline Comparison

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
| Problem ID | $G \times I \times T$ | $\lambda$ | Auto Strategy | Auto Med (ms) | DP Med (ms) | DFS Med (ms) | MILP Go 250 ms | In-Process CBC 250 ms | Python PuLP+CBC 250 ms | Trial 0 Obj | Parity |
| :--- | :---: | ---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `pmad_base_g10_i2` | $10 \times 2 \times 6$ | 1.00 | `DP` | 0.0343 | 0.0099 | 0.0969 | 17.51 (8/11 opt) | 68.32 (`Optimal`) | 206.98 (`Optimal`) | 24137.0 | `OK` |
| `pmad_g6_i6_lam025` | $6 \times 6 \times 6$ | 0.25 | `DP` | 0.119 | 0.0933 | 28.356 | 250.04 (5/11 opt) | 108.79 (`Optimal`) | 199.39 (`Optimal`) | 13259.5 | `OK` |
| `pmad_g6_i10_lam10` | $6 \times 10 \times 6$ | 1.00 | `DP` | 3.048 | 3.080 | skip (>250k) | 250.12 (`TimeLimit`) | 251.83 (`TimeLimit`) | 274.51 (`TimeLimit`) | 14018.0 | `OK` |
| `pmad_g6_i12_lam025` | $6 \times 12 \times 6$ | 0.25 | `DP` | 22.189 | 21.767 | skip (>250k) | 250.06 (`TimeLimit`) | 251.86 (`TimeLimit`) | 267.12 (`TimeLimit`) | 9787.0 | `OK` |
| `pmad_g10_i4_lam025` | $10 \times 4 \times 6$ | 0.25 | `DP` | 0.0695 | 0.0360 | 9.355 | 250.04 (4/11 opt) | 57.49 (`Optimal`) | 157.10 (`Optimal`) | 23954.0 | `OK` |
| `pmad_g10_i8_lam10` | $10 \times 8 \times 6$ | 1.00 | `DP` | 0.837 | 0.782 | skip (>250k) | 250.12 (`TimeLimit`) | 253.16 (2/11 opt) | 282.48 (`TimeLimit`) | 21928.0 | `OK` |
| `pmad_g10_i10_lam025` | $10 \times 10 \times 6$ | 0.25 | `DP` | 5.240 | 5.111 | skip (>250k) | 250.16 (`TimeLimit`) | 252.23 (1/11 opt) | 283.05 (1/11 opt) | 22570.0 | `OK` |
| `pmad_g20_i6_lam10` | $20 \times 6 \times 6$ | 1.00 | `DP` | 0.335 | 0.281 | skip (>250k) | 250.16 (`TimeLimit`) | 254.36 (`TimeLimit`) | 286.47 (`TimeLimit`) | 43530.0 | `OK` |
| `pmad_g20_i12_lam10` | $20 \times 12 \times 6$ | 1.00 | `DP` | 46.074 | 44.696 | skip (>250k) | 250.29 (`TimeLimit`) | 256.94 (`TimeLimit`) | 287.84 (`TimeLimit`) | 38256.0 | `OK` |
| `mad_comb_rand_g2_i4` | $2 \times 4 \times 6$ | 0.00 | `BruteForce` | 0.0185 | 0.0042 | 0.0023 | 0.58 (`Optimal`) | 12.10 (`Optimal`) | 37.29 (`Optimal`) | 4601.0 | `OK` |
| `mad_comb_rand_g2_i8` | $2 \times 8 \times 6$ | 0.00 | `BruteForce` | 0.0407 | 0.0340 | 0.0202 | 3.40 (`Optimal`) | 14.77 (`Optimal`) | 47.94 (`Optimal`) | 5975.0 | `OK` |
| `mad_comb_rand_g3_i9` | $3 \times 9 \times 6$ | 0.00 | `DP` | 0.0699 | 0.0473 | 0.273 | 19.08 (`Optimal`) | 106.98 (`Optimal`) | 175.90 (`Optimal`) | 7720.0 | `OK` |
| `mad_comb_rand_g4_i12` | $4 \times 12 \times 6$ | 0.00 | `DP` | 0.353 | 0.323 | 27.974 | 250.06 (5/11 opt) | 251.23 (1/11 opt) | 264.62 (1/11 opt) | 7905.0 | `OK` |
<!-- END GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
