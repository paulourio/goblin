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
- **Unified telemetry source**: fingerprint `61036dbb54f1d261` (working tree on top of commit `3f9322965be88b19e2b058d24d1247d5230c87de`), Go toolchains default `go1.27.3-X:nodwarf5` and SIMD `go1.27.3-X:simd`, Linux kernel `6.18.64-gentoo-r1-x86_64`; the documentation gate rejects any telemetry file whose commit, fingerprint, toolchain SIMD mode, or kernel differs.
- **CPU affinity**: goblin `12`; Python + CBC `12`; Python + SciPy `12`.
- **Python MILP reference**: PuLP `4.2.0`, `CBC devel (git:c1c171ec)` (`cbc`, SHA-256 `0be2af228dd0056d`, `ratioGap=1e-6`, `allowableGap=1e-6`).
- **Python LSAP reference**: SciPy `1.18.1` (`scipy.optimize.linear_sum_assignment`, C++ `rectangular_lsap`), NumPy `2.5.4`.
- **CBC subprocess spawn floor**: 6.45 ms median on a 1-variable MILP and 6.00 ms median on a 1-variable LP (measured separately for provenance; summary tables report unadjusted wall times and paired ratios without floor subtraction).
- **goblin `WithCBC()` backend**: COIN-OR CBC/CLP `devel` (commit `c1c171ec`, vendored in `third_party/Cbc` and built with `-O3 -DNDEBUG`), linked in-process through `cgo` when built with `-tags cbc` (`gb.WithCBC()`). Both Python `PuLP + CBC` and in-process `BackendCBC` run the same `c1c171ec` solver stack at matching `1e-6` relative and absolute MIP gap tolerances; untouched default settings map `MaxCutPasses` to `passC = 30` on `BackendCBC`, neither backend caps nodes by default, and both honor explicit `WithMaxNodes` and `WithMaxCutPasses` overrides.
<!-- END GENERATED:PROVENANCE -->

## 2. Aggregate Workload Tier Summary

Tier 1 micro-models are dominated by Python subprocess spawn overhead, and the planted-gap MAD family is constructed so that root heuristics close the gap without branching; the bold row isolates solver-dominated Tier 2 and Tier 3 non-planted MILPs across paired trial instances.

<!-- BEGIN GENERATED:TIER_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `Py / Go` GeoMean [Clustered 95% CI] | Pooled Trial `Py / Go` | Equal-Family `Go / CBC` | `Go` Trial (Med) Sum (ms) | `CBC` Trial (Med) Sum (ms) | `Py` Trial (Med) Sum (ms) | Per-Instance `Py / Go` Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Canonical micro-models (`N <= 26`, spawn-dominated) | 10 (110) | **365.67x** [165.91x-805.94x] | 365.67x | 0.05x | 8.8 (0.7) | 145.3 (13.6) | 1048.2 (98.6) | 522.00x [40.51x-2456.76x] |
| Tier 2: Target p90 MILPs (`30 <= N <= 84`) | 13 (143) | **18.82x** [11.52x-30.75x] | 18.82x | 0.18x | 532.8 (34.8) | 1677.0 (150.1) | 4257.2 (411.1) | 22.32x [1.33x-147.28x] |
| Tier 3: Large tail MILPs (`145 <= N <= 4036`) | 8 (40) | **9.64x** [4.51x-20.59x] | 9.64x | 0.27x | 871.2 (164.9) | 2469.0 (499.6) | 6125.5 (1049.9) | 9.64x [1.08x-59.47x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **12.45x** [7.30x-21.22x] | 13.75x | 0.22x | 1085.9 (152.3) | 2839.3 (370.5) | 6671.3 (969.7) | 13.25x [1.33x-147.28x] |
| Tier 3 non-MAD MILPs | 4 (20) | **7.25x** [1.28x-40.93x] | 7.25x | 0.30x | 563.1 (118.4) | 1220.5 (225.4) | 2750.7 (588.6) | 5.24x [1.42x-59.47x] |
| Planted-gap MAD family (zero root LP gap by design) | 8 (64) | **24.96x** [11.20x-55.58x] | 32.03x | 0.18x | 319.1 (47.4) | 1318.9 (280.3) | 3817.1 (500.9) | 35.70x [1.08x-154.40x] |
| Random-weight MAD (negative controls) | 3 (33) | **16.11x** [0.80x-325.73x] | 16.11x | 0.19x | 311.7 (20.7) | 945.7 (95.2) | 2214.1 (244.3) | 14.61x [1.33x-112.05x] |
| All non-planted families (Tiers 1-3) | 23 (229) | **49.12x** [20.68x-116.66x] | 60.02x | 0.12x | 1093.7 (153.0) | 2972.5 (382.9) | 7613.8 (1058.6) | 47.25x [1.33x-2456.76x] |
| All 31 synthetic corpus families | 31 (293) | **41.24x** [21.31x-79.81x] | 52.33x | 0.13x | 1412.8 (200.4) | 4291.4 (663.2) | 11431.0 (1559.5) | 38.76x [1.08x-2456.76x] |
<!-- END GENERATED:TIER_SUMMARY_TABLE -->

### 2.1 Pure-Go vs. In-Process C++ CBC Aggregate Summary

Comparing `BackendGo` directly against in-process `BackendCBC` removes Python MPS formatting and subprocess spawn overhead across the same five workload subsets:

<!-- BEGIN GENERATED:CBC_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `BackendCBC / BackendGo` Total [Clustered 95% CI] | Equal-Family `BackendCBC / BackendGo` Solve [Clustered 95% CI] | `BackendGo` Trial (Med) Sum (ms) | `BackendCBC` Trial (Med) Sum (ms) | Per-Instance `CBC / Go` Total Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Micro-models (`N <= 26`) | 10 (110) | **20.73x** [8.57x-50.11x] | **40.39x** [12.88x-126.69x] | 8.8 (0.7) | 145.3 (13.6) | 16.10x [2.88x-129.27x] |
| Tier 2: Medium MILPs (`30 <= N <= 84`) | 13 (143) | **5.46x** [3.95x-7.55x] | **6.17x** [4.24x-8.96x] | 532.8 (34.8) | 1677.0 (150.1) | 5.38x [0.58x-43.97x] |
| Tier 3: Large MILPs (`145 <= N <= 4036`) | 8 (40) | **3.73x** [2.08x-6.67x] | **4.14x** [2.22x-7.69x] | 871.2 (164.9) | 2469.0 (499.6) | 3.64x [0.39x-13.29x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **4.64x** [3.14x-6.84x] | **4.87x** [3.20x-7.43x] | 1085.9 (152.3) | 2839.3 (370.5) | 5.06x [0.58x-43.97x] |
| All 31 synthetic families | 31 (293) | **7.61x** [5.09x-11.38x] | **10.20x** [6.07x-17.15x] | 1412.8 (200.4) | 4291.4 (663.2) | 6.63x [0.39x-129.27x] |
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
| `t1_std_lp` | 3 | 3 | **612.8x** [408.1x-769.2x] | 0.01 | 6.03 | 0.00 | 5.98 | 0.005 | 0.045 | `OK` |
| `t1_std_lp_max` | 3 | 3 | **624.8x** [510.2x-931.4x] | 0.01 | 6.06 | 0.00 | 6.01 | 0.005 | 0.045 | `OK` |
| `t1_std_mip` | 3 | 3 | **568.2x** [421.4x-834.2x] | 0.01 | 7.18 | 0.01 | 7.13 | 0.006 | 0.049 | `OK` |
| `t1_mip_float_obj` | 3 | 3 | **913.6x** [800.9x-1037.0x] | 0.01 | 7.34 | 0.00 | 7.29 | 0.003 | 0.057 | `OK` |
| `t1_whiskas` | 6 | 5 | **527.5x** [413.0x-609.9x] | 0.01 | 6.22 | 0.01 | 6.15 | 0.006 | 0.070 | `OK` |
| `t1_furniture` | 2 | 3 | **268.5x** [73.1x-1020.7x] | 0.02 | 7.54 | 0.02 | 7.49 | 0.004 | 0.048 | `OK` |
| `t1_knapsack_12` | 12 | 3 | **97.1x** [48.6x-300.0x] | 0.11 | 8.99 | 0.10 | 8.91 | 0.008 | 0.085 | `OK` |
| `t1_infeasible_mip` | 2 | 1 | **2104.5x** [1769.8x-2456.8x] | 0.00 | 5.99 | 0.00 | 5.96 | 0.003 | 0.038 | `OK` |
| `t1_mad_g2_i4` | 26 | 34 | **115.6x** [62.4x-154.4x] | 0.08 | 9.63 | 0.05 | 9.40 | 0.027 | 0.227 | `OK` |
| `t1_mad_rand_g2_i4` | 26 | 34 | **64.3x** [40.5x-112.1x] | 0.49 | 33.59 | 0.46 | 33.36 | 0.029 | 0.234 | `OK` |
| `t2_mkp_30` | 30 | 6 | **10.3x** [5.3x-14.6x] | 2.38 | 27.38 | 2.36 | 27.20 | 0.019 | 0.176 | `OK` |
| `t2_mkp_50` | 50 | 8 | **4.9x** [2.4x-28.3x] | 5.00 | 15.88 | 4.98 | 15.66 | 0.031 | 0.243 | `OK` |
| `t2_cflp_36` | 36 | 11 | **54.3x** [22.3x-147.3x] | 0.18 | 9.85 | 0.16 | 9.66 | 0.019 | 0.175 | `OK` |
| `t2_cflp_49` | 49 | 13 | **28.0x** [18.5x-71.1x] | 0.43 | 10.48 | 0.37 | 10.28 | 0.048 | 0.201 | `OK` |
| `t2_gap_45` | 45 | 13 | **19.1x** [4.2x-63.3x] | 0.88 | 13.89 | 0.86 | 13.70 | 0.022 | 0.197 | `OK` |
| `t2_lotsizing_48` | 48 | 32 | **11.8x** [5.2x-26.7x] | 3.60 | 67.41 | 3.57 | 67.18 | 0.029 | 0.235 | `OK` |
| `t2_binpack_44` | 44 | 14 | **13.3x** [5.5x-26.2x] | 1.01 | 13.74 | 0.99 | 13.54 | 0.022 | 0.200 | `OK` |
| `t2_setcover_50` | 50 | 20 | **51.6x** [7.2x-140.7x] | 0.20 | 11.77 | 0.15 | 11.49 | 0.036 | 0.309 | `OK` |
| `t2_mad_g2_i8` | 34 | 38 | **40.1x** [34.0x-45.0x] | 0.24 | 9.15 | 0.16 | 8.88 | 0.070 | 0.281 | `OK` |
| `t2_mad_g3_i9` | 54 | 54 | **50.9x** [35.3x-64.2x] | 0.18 | 9.74 | 0.12 | 9.35 | 0.052 | 0.391 | `OK` |
| `t2_mad_g4_i12` | 84 | 72 | **23.5x** [18.9x-32.7x] | 0.48 | 11.09 | 0.35 | 10.48 | 0.138 | 0.579 | `OK` |
| `t2_mad_rand_g2_i8` | 34 | 38 | **9.6x** [3.5x-25.4x] | 3.03 | 46.42 | 2.97 | 46.12 | 0.042 | 0.298 | `OK` |
| `t2_mad_rand_g3_i9` | 54 | 54 | **6.8x** [1.3x-29.0x] | 17.19 | 164.28 | 17.12 | 163.85 | 0.061 | 0.431 | `OK` |
| `t3_mkp_200` | 200 | 8 | **4.3x** [3.2x-5.4x] | 23.79 | 112.08 | 23.71 | 111.49 | 0.100 | 0.606 | `OK` |
| `t3_cflp_300` | 300 | 34 | **30.4x** [7.8x-59.5x] | 6.68 | 244.80 | 6.52 | 243.89 | 0.114 | 0.900 | `OK` |
| `t3_lotsizing_504` | 504 | 336 | **2.5x** [1.4x-4.3x] | 80.19 | 152.73 | 79.85 | 150.90 | 0.233 | 1.860 | `OK` |
| `t3_sched_1000` | 1000 | 100 | **8.7x** [4.0x-14.8x] | 7.78 | 78.98 | 7.48 | 76.08 | 0.318 | 2.757 | `OK` |
| `t3_mad_g5_i20` | 145 | 95 | **30.9x** [24.7x-36.4x] | 0.58 | 17.77 | 0.44 | 16.66 | 0.145 | 1.054 | `OK` |
| `t3_mad_g6_i30` | 234 | 120 | **15.6x** [10.4x-22.7x] | 1.04 | 18.39 | 0.83 | 16.60 | 0.268 | 1.753 | `OK` |
| `t3_mad_g10_i100` | 1090 | 250 | **5.6x** [1.1x-13.5x] | 8.57 | 60.22 | 7.30 | 52.00 | 1.245 | 8.194 | `OK` |
| `t3_mad_g4_i1000` | 4036 | 1060 | **10.1x** [4.4x-24.1x] | 36.22 | 364.90 | 29.98 | 330.65 | 4.654 | 34.476 | `OK` |
<!-- END GENERATED:FULL_PIPELINE_TABLE -->

## 4. Scalar vs. `GOEXPERIMENT=simd` Build

Ratios are geometric means of per-trial `scalar / SIMD` solve times over the same instances, with 95% t-intervals on the log ratios. "Reachable" is a necessary condition only: the AVX2 `Dot64`/`Axpy64`/`Scale64` paths need a slice of length at least 32, which requires `n + m >= 32`.

<!-- BEGIN GENERATED:SIMD_SUMMARY -->
- **Negative controls** (`n + m < 32`, no AVX2 kernel can run): 5 of 8 have a 95% interval excluding 1. Observed shifts on these micro-models reflect binary code layout and run-to-run variance under `GOEXPERIMENT=simd`, not vector execution.
- **Instances where AVX2 can run**: 5 faster, 4 slower, 14 with no detectable effect, out of 23.
<!-- END GENERATED:SIMD_SUMMARY -->

<!-- BEGIN GENERATED:SIMD_EFFECT_TABLE -->
| Problem ID | `n + m` | AVX2 `Dot64`/`Axpy64` reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `t1_std_lp` | 6 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.13x [1.02x-1.24x] | 0.004 | 0.004 | 11 |
| `t1_std_lp_max` | 6 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.17x [1.03x-1.33x] | 0.004 | 0.003 | 11 |
| `t1_std_mip` | 6 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.24x [1.07x-1.43x] | 0.006 | 0.005 | 11 |
| `t1_mip_float_obj` | 6 | no (control) | identical source | 0.99x [0.95x-1.03x] | 0.004 | 0.004 | 11 |
| `t1_whiskas` | 11 | no (control) | identical source | 0.96x [0.89x-1.05x] | 0.005 | 0.006 | 11 |
| `t1_furniture` | 5 | no (control) | identical source | 0.88x [0.76x-1.00x] | 0.016 | 0.020 | 11 |
| `t1_knapsack_12` | 15 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.83x [0.77x-0.89x] | 0.102 | 0.127 | 11 |
| `t1_infeasible_mip` | 3 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.65x [0.48x-0.88x] | 0.000 | 0.000 | 11 |
| `t1_mad_g2_i4` | 60 | possible | no detectable effect | 0.89x [0.63x-1.25x] | 0.048 | 0.065 | 11 |
| `t1_mad_rand_g2_i4` | 60 | possible | SIMD faster | 1.02x [1.00x-1.05x] | 0.461 | 0.452 | 11 |
| `t2_mkp_30` | 36 | possible | SIMD slower | 0.98x [0.96x-1.00x] | 2.355 | 2.370 | 11 |
| `t2_mkp_50` | 58 | possible | no detectable effect | 0.99x [0.96x-1.02x] | 4.977 | 5.012 | 11 |
| `t2_cflp_36` | 47 | possible | no detectable effect | 1.01x [0.99x-1.04x] | 0.161 | 0.148 | 11 |
| `t2_cflp_49` | 62 | possible | SIMD faster | 1.21x [1.16x-1.27x] | 0.371 | 0.315 | 11 |
| `t2_gap_45` | 58 | possible | no detectable effect | 0.95x [0.90x-1.02x] | 0.857 | 0.844 | 11 |
| `t2_lotsizing_48` | 80 | possible | SIMD slower | 0.97x [0.95x-0.99x] | 3.573 | 3.834 | 11 |
| `t2_binpack_44` | 58 | possible | no detectable effect | 1.00x [0.97x-1.03x] | 0.991 | 1.009 | 11 |
| `t2_setcover_50` | 70 | possible | SIMD slower | 0.91x [0.85x-0.97x] | 0.150 | 0.172 | 11 |
| `t2_mad_g2_i8` | 72 | possible | SIMD faster | 1.23x [1.18x-1.29x] | 0.156 | 0.128 | 11 |
| `t2_mad_g3_i9` | 108 | possible | SIMD slower | 0.87x [0.79x-0.96x] | 0.124 | 0.154 | 11 |
| `t2_mad_g4_i12` | 156 | possible | SIMD faster | 1.18x [1.13x-1.24x] | 0.350 | 0.291 | 11 |
| `t2_mad_rand_g2_i8` | 72 | possible | no detectable effect | 0.99x [0.97x-1.02x] | 2.970 | 3.151 | 11 |
| `t2_mad_rand_g3_i9` | 108 | possible | no detectable effect | 1.00x [0.98x-1.01x] | 17.124 | 16.948 | 11 |
| `t3_mkp_200` | 208 | possible | SIMD faster | 1.04x [1.03x-1.06x] | 23.710 | 22.687 | 5 |
| `t3_cflp_300` | 334 | possible | no detectable effect | 1.04x [0.98x-1.10x] | 6.522 | 6.035 | 5 |
| `t3_lotsizing_504` | 840 | possible | no detectable effect | 1.01x [0.97x-1.05x] | 79.853 | 77.259 | 5 |
| `t3_sched_1000` | 1100 | possible | no detectable effect | 1.03x [0.87x-1.22x] | 7.475 | 7.395 | 5 |
| `t3_mad_g5_i20` | 240 | possible | no detectable effect | 0.89x [0.73x-1.10x] | 0.436 | 0.463 | 5 |
| `t3_mad_g6_i30` | 354 | possible | no detectable effect | 1.06x [0.99x-1.13x] | 0.828 | 0.795 | 5 |
| `t3_mad_g10_i100` | 1340 | possible | no detectable effect | 0.98x [0.85x-1.14x] | 7.300 | 7.449 | 5 |
| `t3_mad_g4_i1000` | 5096 | possible | no detectable effect | 1.07x [1.00x-1.14x] | 29.983 | 29.522 | 5 |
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
| `t1_whiskas` | **0.01** (1 / 0) | 0.00 (1 / 0) | 0.00 (1) | 0.00 (1) | 0.003 | 0.52 | 0.52 |
| `t1_furniture` | **0.02** (1 / 0) | 0.01 (1 / 0) | 0.01 (1) | 0.01 (1) | 0.003 | 1075.00 | 1075.00 |
| `t1_knapsack_12` | **0.10** (1 / 8) | 0.12 (2 / 8) | 0.17 (18) | 0.25 (35) | 0.008 | 513.24 | 578.65 |
| `t1_infeasible_mip` | **0.00** (0 / 0) | 0.00 (0 / 0) | 0.00 (0) | 0.00 (0) | 0.001 | 0.00 | 1.50 |
| `t1_mad_g2_i4` | **0.05** (1 / 0) | 0.05 (1 / 0) | 0.06 (1) | 0.59 (4) | 0.091 | 2400.00 | 2400.00 |
| `t1_mad_rand_g2_i4` | **0.46** (2 / 0) | 0.57 (12 / 0) | 0.56 (12) | 0.78 (109) | 0.103 | 4601.00 | 4257.00 |
| `t2_mkp_30` | **2.36** (5 / 9) | 3.19 (40 / 9) | 1.17 (51) | 2.28 (61) | 0.030 | 1917.24 | 1966.92 |
| `t2_mkp_50` | **4.98** (1 / 4) | 14.90 (2 / 4) | 5.77 (118) | 5.27 (111) | 0.043 | 2620.01 | 2648.37 |
| `t2_cflp_36` | **0.16** (1 / 2) | 0.30 (3 / 2) | 0.19 (7) | 0.18 (7) | 0.027 | 801.17 | 781.97 |
| `t2_cflp_49` | **0.37** (1 / 10) | 0.62 (4 / 10) | 0.35 (9) | 0.29 (9) | 0.038 | 909.02 | 827.30 |
| `t2_gap_45` | **0.86** (1 / 9) | 0.41 (1 / 9) | 1.77 (41) | 2.24 (60) | 0.030 | 195.18 | 178.04 |
| `t2_lotsizing_48` | **3.57** (2 / 37) | 7.12 (25 / 37) | 3.30 (162) | 3.94 (199) | 0.061 | 2245.81 | 2052.34 |
| `t2_binpack_44` | **0.99** (2 / 6) | 1.48 (5 / 6) | 10.20 (772) | 29.36 (1941) | 0.032 | 30.32 | 29.30 |
| `t2_setcover_50` | **0.15** (1 / 6) | 0.37 (2 / 6) | 0.67 (6) | 0.64 (6) | 0.033 | 58.10 | 56.84 |
| `t2_mad_g2_i8` | **0.16** (1 / 0) | 0.86 (8 / 0) | 0.76 (8) | 0.77 (9) | 0.112 | 2400.00 | 2400.00 |
| `t2_mad_g3_i9` | **0.12** (1 / 0) | 0.12 (2 / 0) | 0.13 (2) | 2.79 (13) | 0.248 | 4800.00 | 4800.00 |
| `t2_mad_g4_i12` | **0.35** (1 / 0) | 3.39 (22 / 0) | 3.16 (22) | 5.42 (23) | 0.365 | 8000.00 | 8000.00 |
| `t2_mad_rand_g2_i8` | **2.97** (43 / 0) | 3.08 (112 / 0) | 3.03 (112) | 4.09 (45) | 0.165 | 5975.00 | 5894.00 |
| `t2_mad_rand_g3_i9` | **17.12** (196 / 0) | 32.35 (188 / 0) | 32.29 (188) | 84.78 (682) | 0.279 | 7720.00 | 6060.00 |
| `t3_mkp_200` | **23.71** (250 / 14) | 108.27 (1135 / 16) | 225.43 (5000, `NodeLimit`) | 205.00 (5000, `NodeLimit`) | 0.132 | 12906.80 | 12955.46 |
| `t3_cflp_300` | **6.52** (1 / 28) | 19.39 (54 / 34) | 9.16 (116) | 9.25 (118) | 0.182 | 2187.30 | 2081.53 |
| `t3_lotsizing_504` | **79.85** (2 / 206) | 118.25 (376 / 206) | 250.08 (2843, `TimeLimit`) | 250.05 (2851, `TimeLimit`) | 0.717 | 13120.44 | 10518.99 |
| `t3_sched_1000` | **7.48** (31 / 55) | 28.27 (87 / 53) | 250.13 (1732, `TimeLimit`) | 250.02 (1761, `TimeLimit`) | 0.248 | 46818.28 | 46971.09 |
| `t3_mad_g5_i20` | **0.44** (1 / 0) | 3.15 (17 / 0) | 2.83 (17) | 0.51 (1) | 0.647 | 12000.00 | 12000.00 |
| `t3_mad_g6_i30` | **0.83** (1 / 0) | 9.47 (58 / 0) | 8.14 (58) | 13.95 (74) | 1.546 | 16800.00 | 16800.00 |
| `t3_mad_g10_i100` | **7.30** (2 / 0) | 21.53 (25 / 0) | 19.92 (25) | 250.11 (161, `TimeLimit`) | 2.631 | 88000.00 | 88000.00 |
| `t3_mad_g4_i1000` | **29.98** (1 / 0) | 31.67 (2 / 0) | 30.70 (2) | 250.95 (9, `TimeLimit`) | 56.566 | 208000.00 | 208000.00 |
<!-- END GENERATED:FULL_CHECKPOINT_TABLE -->

## 6. Linear Sum Assignment (`goblin/assign` vs. `scipy.optimize.linear_sum_assignment`)

The 22-family synthetic Linear Sum Assignment corpus (`testdata/assign_corpus/manifest.json`; 11 randomized trials per family for Tiers 1-2 and 5 for Tier 3, 200 instances in total) compares pure-Go `assign.LinearSumFlat` against SciPy's C++ `rectangular_lsap` extension in warm state on bit-identical `float64` cost matrices, timing `linear_sum_assignment` without post-solve NumPy array gather overhead.

### 6.1 Aggregate LSAP Tier Summary

<!-- BEGIN GENERATED:ASSIGN_TIER_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `SciPy Solve / goblin` GeoMean [Clustered 95% CI] | Pooled Trial `SciPy Solve / goblin` | Equal-Family `SciPy Total / goblin` | `goblin` Solve Trial (Med) Sum (ms) | SciPy Solve Trial (Med) Sum (ms) | Per-Instance `SciPy Solve / goblin` Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Micro/Small (`N <= 32`) | 6 (66) | **1.52x** [1.20x-1.93x] | 1.52x | 4.61x | 0.205 (0.0186) | 0.304 (0.0281) | 1.53x [0.97x-2.75x] |
| Tier 2: Medium / Target p90 (`64 <= N <= 256`) | 9 (99) | **2.90x** [1.82x-4.63x] | 2.90x | 2.94x | 9.412 (0.805) | 32.240 (2.922) | 2.60x [0.29x-14.60x] |
| Tier 3: Large Tail (`500 <= N <= 2000`) | 7 (35) | **2.76x** [1.78x-4.26x] | 2.76x | 3.59x | 222.397 (44.339) | 913.698 (180.446) | 2.36x [1.48x-6.06x] |
| Square families ($m = n$) | 16 (146) | **2.70x** [1.99x-3.67x] | 2.65x | 3.78x | 227.057 (44.261) | 935.535 (181.463) | 2.34x [0.29x-14.60x] |
| Rectangular families ($m \neq n$, wide and tall) | 6 (54) | **1.73x** [1.25x-2.38x] | 1.63x | 2.97x | 4.958 (0.902) | 10.708 (1.933) | 1.90x [0.97x-2.55x] |
| Degenerate / structured (ties, rank-1, geometric, sparse) | 7 (65) | **2.22x** [1.12x-4.37x] | 2.34x | 2.83x | 36.223 (6.188) | 64.162 (10.835) | 1.80x [0.29x-14.60x] |
| **All 22 synthetic LSAP families** | 22 (200) | **2.39x** [1.88x-3.05x] | 2.32x | 3.54x | 232.015 (45.163) | 946.243 (183.396) | 2.02x [0.29x-14.60x] |
<!-- END GENERATED:ASSIGN_TIER_SUMMARY_TABLE -->

### 6.2 Full 22-Family LSAP Pipeline Comparison

<!-- BEGIN GENERATED:ASSIGN_PIPELINE_TABLE -->
| Problem ID | Shape ($m \times n$) | Family | Paired `SciPy Solve / goblin` | GoSolve Med (ms) | SciPySolve Med (ms) | GoTotal Med (ms) | SciPyTotal Med (ms) | Go Solve Mean $\pm$ SD (ms) | SciPy Solve Mean $\pm$ SD (ms) | Trial 0 Obj | Parity |
| :--- | :---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `a1_canon_4x4` | $4 \times 4$ | `canonical` | **2.11x** | 0.0004 | 0.0010 | 0.0005 | 0.0114 | $0.0005 \pm 0.0001$ | $0.0010 \pm 0.0002$ | 275.00 | `OK` |
| `a1_unif_10x10` | $10 \times 10$ | `uniform` | **1.48x** | 0.0016 | 0.0023 | 0.0018 | 0.0101 | $0.0016 \pm 0.0004$ | $0.0023 \pm 0.0005$ | 18107.93 | `OK` |
| `a1_ties_20x20` | $20 \times 20$ | `integer_ties` | **1.71x** | 0.0035 | 0.0061 | 0.0052 | 0.0148 | $0.0035 \pm 0.0008$ | $0.0060 \pm 0.0016$ | 4.00 | `OK` |
| `a1_wide_16x32` | $16 \times 32$ | `wide` | **1.15x** | 0.0036 | 0.0038 | 0.0052 | 0.0140 | $0.0033 \pm 0.0007$ | $0.0038 \pm 0.0008$ | 5044.66 | `OK` |
| `a1_tall_32x16` | $32 \times 16$ | `tall` | **1.21x** | 0.0034 | 0.0042 | 0.0043 | 0.0148 | $0.0035 \pm 0.0007$ | $0.0043 \pm 0.0008$ | 2840.65 | `OK` |
| `a1_sparse_24x24` | $24 \times 24$ | `sparse` | **1.66x** | 0.0061 | 0.0106 | 0.0101 | 0.0315 | $0.0063 \pm 0.0016$ | $0.0104 \pm 0.0018$ | 2261.00 | `OK` |
| `a2_unif_64x64` | $64 \times 64$ | `uniform` | **2.70x** | 0.0295 | 0.0706 | 0.0354 | 0.0956 | $0.0262 \pm 0.0068$ | $0.0688 \pm 0.0104$ | 16825.55 | `OK` |
| `a2_unif_100x100` | $100 \times 100$ | `uniform` | **3.21x** | 0.0525 | 0.176 | 0.0711 | 0.224 | $0.0550 \pm 0.0130$ | $0.175 \pm 0.0246$ | 15794.03 | `OK` |
| `a2_ties_100x100` | $100 \times 100$ | `integer_ties` | **1.79x** | 0.0467 | 0.0990 | 0.0678 | 0.147 | $0.0731 \pm 0.0956$ | $0.0967 \pm 0.0127$ | 1.00 | `OK` |
| `a2_geom_100x100` | $100 \times 100$ | `geometric` | **1.60x** | 0.140 | 0.216 | 0.159 | 0.260 | $0.147 \pm 0.0464$ | $0.230 \pm 0.0448$ | 610058.93 | `OK` |
| `a2_rank1_100x100` | $100 \times 100$ | `rank1` | **11.72x** | 0.0591 | 0.678 | 0.0755 | 0.757 | $0.0581 \pm 0.0065$ | $0.677 \pm 0.0167$ | 20173201.47 | `OK` |
| `a2_wide_80x200` | $80 \times 200$ | `wide` | **2.02x** | 0.0353 | 0.0681 | 0.0616 | 0.138 | $0.0345 \pm 0.0029$ | $0.0698 \pm 0.0079$ | 3410.92 | `OK` |
| `a2_tall_200x80` | $200 \times 80$ | `tall` | **1.88x** | 0.0408 | 0.0804 | 0.0651 | 0.152 | $0.0434 \pm 0.0093$ | $0.0803 \pm 0.0072$ | 4329.48 | `OK` |
| `a2_max_128x128` | $128 \times 128$ | `maximize` | **3.49x** | 0.0808 | 0.279 | 0.104 | 0.351 | $0.0818 \pm 0.0107$ | $0.285 \pm 0.0351$ | 1233885.41 | `OK` |
| `a2_unif_256x256` | $256 \times 256$ | `uniform` | **3.74x** | 0.321 | 1.256 | 0.446 | 1.657 | $0.337 \pm 0.0577$ | $1.249 \pm 0.116$ | 14858.73 | `OK` |
| `a3_unif_500x500` | $500 \times 500$ | `uniform` | **3.94x** | 1.242 | 5.080 | 1.646 | 7.661 | $1.325 \pm 0.212$ | $5.189 \pm 0.379$ | 16720.22 | `OK` |
| `a3_ties_500x500` | $500 \times 500$ | `integer_ties` | **1.70x** | 0.860 | 1.481 | 1.418 | 4.178 | $0.866 \pm 0.0543$ | $1.466 \pm 0.0512$ | 0.00 | `OK` |
| `a3_geom_500x500` | $500 \times 500$ | `geometric` | **1.61x** | 5.073 | 8.344 | 5.326 | 10.196 | $5.745 \pm 2.019$ | $9.122 \pm 2.617$ | 1396753.69 | `OK` |
| `a3_wide_250x1000` | $250 \times 1000$ | `wide` | **2.35x** | 0.359 | 0.814 | 0.718 | 3.804 | $0.353 \pm 0.0282$ | $0.829 \pm 0.0584$ | 2515.07 | `OK` |
| `a3_tall_1000x250` | $1000 \times 250$ | `tall` | **2.14x** | 0.461 | 0.963 | 0.830 | 3.824 | $0.452 \pm 0.0231$ | $0.965 \pm 0.0357$ | 2394.37 | `OK` |
| `a3_unif_1000x1000` | $1000 \times 1000$ | `uniform` | **4.86x** | 5.815 | 27.712 | 7.818 | 36.149 | $5.749 \pm 0.462$ | $27.914 \pm 2.170$ | 16203.23 | `OK` |
| `a3_unif_2000x2000` | $2000 \times 2000$ | `uniform` | **4.60x** | 30.531 | 136.053 | 38.834 | 179.510 | $29.989 \pm 3.726$ | $137.254 \pm 9.871$ | 16450.52 | `OK` |
<!-- END GENERATED:ASSIGN_PIPELINE_TABLE -->

### 6.3 LSAP Scalar vs. `GOEXPERIMENT=simd` (`AllAbsLE64`, `MinReducedSkip64`, `InitReducedRow64`, and `Min2ReducedRow64`)

<!-- BEGIN GENERATED:ASSIGN_SIMD_SUMMARY -->
- **Negative controls** (`max(rows, cols) < 32` with no `>= 8x8` tall transpose and either fused square `Minimize` non-sparse path or `rows * cols < 32`, so no AVX2 kernel runs): 1 of 3 have a 95% interval excluding 1.
- **Instances where AVX2 kernels run** (`max(rows, cols) >= 32`, tall `rows > cols` with `>= 8x8`, or fallback `AllAbsLE64`/`ValidateAndNegate64` at `rows * cols >= 32`): 15 faster, 0 slower, 4 with no detectable effect, out of 19.
<!-- END GENERATED:ASSIGN_SIMD_SUMMARY -->

<!-- BEGIN GENERATED:ASSIGN_SIMD_TABLE -->
| Problem ID | Shape ($m \times n$) | `max(m, n)` | AVX2 kernels reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | :---: | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `a1_canon_4x4` | $4 \times 4$ | 4 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.93x [0.89x-0.98x] | 0.0004 | 0.0005 | 11 |
| `a1_unif_10x10` | $10 \times 10$ | 10 | no (control) | identical source | 1.02x [0.98x-1.06x] | 0.0016 | 0.0015 | 11 |
| `a1_ties_20x20` | $20 \times 20$ | 20 | no (control) | identical source | 0.88x [0.75x-1.02x] | 0.0035 | 0.0036 | 11 |
| `a1_wide_16x32` | $16 \times 32$ | 32 | possible | no detectable effect | 1.04x [0.94x-1.14x] | 0.0036 | 0.0033 | 11 |
| `a1_tall_32x16` | $32 \times 16$ | 32 | possible | no detectable effect | 1.08x [0.95x-1.22x] | 0.0034 | 0.0035 | 11 |
| `a1_sparse_24x24` | $24 \times 24$ | 24 | possible | no detectable effect | 0.90x [0.79x-1.01x] | 0.0061 | 0.0068 | 11 |
| `a2_unif_64x64` | $64 \times 64$ | 64 | possible | SIMD faster | 1.21x [1.16x-1.28x] | 0.0295 | 0.0230 | 11 |
| `a2_unif_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.22x [1.18x-1.27x] | 0.0525 | 0.0428 | 11 |
| `a2_ties_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.92x [1.27x-2.91x] | 0.0467 | 0.0294 | 11 |
| `a2_geom_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.65x [1.58x-1.73x] | 0.140 | 0.0847 | 11 |
| `a2_rank1_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.29x [1.20x-1.38x] | 0.0591 | 0.0466 | 11 |
| `a2_wide_80x200` | $80 \times 200$ | 200 | possible | SIMD faster | 1.28x [1.23x-1.33x] | 0.0353 | 0.0279 | 11 |
| `a2_tall_200x80` | $200 \times 80$ | 200 | possible | no detectable effect | 1.01x [0.58x-1.77x] | 0.0408 | 0.0332 | 11 |
| `a2_max_128x128` | $128 \times 128$ | 128 | possible | SIMD faster | 1.36x [1.22x-1.53x] | 0.0808 | 0.0566 | 11 |
| `a2_unif_256x256` | $256 \times 256$ | 256 | possible | SIMD faster | 1.58x [1.52x-1.65x] | 0.321 | 0.197 | 11 |
| `a3_unif_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 1.59x [1.35x-1.87x] | 1.242 | 0.767 | 5 |
| `a3_ties_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.38x [2.26x-2.52x] | 0.860 | 0.359 | 5 |
| `a3_geom_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.55x [2.40x-2.70x] | 5.073 | 1.955 | 5 |
| `a3_wide_250x1000` | $250 \times 1000$ | 1000 | possible | SIMD faster | 1.84x [1.69x-2.00x] | 0.359 | 0.202 | 5 |
| `a3_tall_1000x250` | $1000 \times 250$ | 1000 | possible | SIMD faster | 1.67x [1.55x-1.79x] | 0.461 | 0.259 | 5 |
| `a3_unif_1000x1000` | $1000 \times 1000$ | 1000 | possible | SIMD faster | 1.50x [1.38x-1.64x] | 5.815 | 3.978 | 5 |
| `a3_unif_2000x2000` | $2000 \times 2000$ | 2000 | possible | SIMD faster | 1.36x [1.26x-1.48x] | 30.531 | 22.702 | 5 |
<!-- END GENERATED:ASSIGN_SIMD_TABLE -->

## 7. Production Binary Footprint and Linker Dead-Code Elimination

Standalone `CGO_ENABLED=0` binaries compiled across the four canonical `goblin/assign` and `goblin` build profiles (`bench/results/goblin_binary_size.json`), verifying that unreferenced `WithCertified`, `WithVIPRTrace`, `encoding/json`, and (in `goblin/assign`) `math/big` symbols are eliminated by the Go linker:

<!-- BEGIN GENERATED:BINARY_SIZE_TABLE -->
| Profile | Default Raw / Stripped (KiB) | `GOEXPERIMENT=simd` Raw / Stripped (KiB) | Stripped Delta vs. Default | `goblin` Text (KiB) | `math/big` Syms | `encoding/json` Syms | `VIPR` Syms | `Certif` Syms |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `assign` default (`LinearSum` + `SolveInto`) | 2822.7 / **1768.2** | 2858.1 / **1832.2** | baseline | 118.7 | `0` | `0` | `0` | `0` |
| `assign` certified (`+ assign.WithCertified(true)`) | 2942.9 / **1844.2** | 2980.7 / **1916.2** | +76.0 KiB (+4.3%) | 177.2 | `0` | `0` | `0` | `17` |
| `goblin` default (`Model.Solve`, `DefaultOptions`) | 5925.1 / **3784.2** | 5810.5 / **3804.2** | baseline | 1172.3 | `130` | `0` | `0` | `0` |
| `goblin` certified + VIPR (`+ WithCertified + WithVIPRTrace`) | 7462.0 / **4816.2** | 7305.2 / **4832.2** | +1032.0 KiB (+27.3%) | 1783.8 | `159` | `0` | `228` | `21` |
<!-- END GENERATED:BINARY_SIZE_TABLE -->

## 8. Combinatorial Group-Item Allocation (Automatic `Model.Solve` Dispatch vs. Pure Branch-and-Cut)

The 13-family combinatorial MAD corpus (`testdata/mad_corpus/manifest.json`; 131 randomized trials across the `pmad_base_g10_i2` base instance with exact Trial-0 optimum `24137`, 8 PMAD families across $G \in \{6, 10, 20\}$, $I \in \{4..12\}$, and $\lambda \in \{0.25, 1.0\}$, plus 4 random-weight controls) evaluates default `Model.Solve` (automatic algebraic MAD detection routed to `internal/mad`, alongside internal `StrategyDP` and `StrategyBruteForce` breakdowns when DFS states are at most `250,000`) against 250 ms-capped pure Branch-and-Cut (`WithCombinatorialSearch(false)` on `BackendGo`, in-process `BackendCBC`, and Python `PuLP + CBC` subprocess execution) with `1e-9` combinatorial parity and `[BestBound, Incumbent]` containment.

### 8.1 Aggregate Combinatorial MAD Summary

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Auto Trial (Med) Sum (ms) | DP Trial (Med) Sum (ms) | DFS Trial (Med) Sum (ms) | MILP Go Trial (Med) Sum (ms) [Opt] | In-Process CBC Trial (Med) Sum (ms) [Opt] | Python PuLP+CBC Trial (Med) Sum (ms) [Opt] | Equal-Family `MILP Go / Auto` [95% CI] | Equal-Family `CBC / Auto` [95% CI] | Equal-Family `Python / Auto` [95% CI] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| PMAD base (`G = 10, I = 2`) | 1 (11) | 0.369 (0.0345) | 0.104 (0.0092) | 0.990 (0.0878) | 909.6 (16.1) [8/11] | 709.8 (64.4) [11/11] | 1591.0 (179.1) [11/11] | **830.2x** | **1751.8x** | **3563.7x** |
| PMAD small & medium (`I <= 10`) | 6 (66) | 97.494 (8.839) | 95.553 (8.619) | 391.176 (35.464) [2/6] | 15650.1 (1500.5) [9/66] | 12703.4 (1162.3) [29/66] | 15949.4 (1449.8) [23/66] | **436.8x** [79.0x-2416.7x] | **313.9x** [83.3x-1183.1x] | **440.9x** [90.3x-2153.2x] |
| PMAD large (`I = 12`) | 2 (10) | 303.870 (60.466) | 302.376 (60.485) | skip (>250k) | 2502.3 (500.5) [0/10] | 2551.2 (510.1) [0/10] | 2761.9 (551.8) [0/10] | **8.8x** [0.1x-1109.9x] | **9.0x** [0.1x-964.0x] | **9.8x** [0.1x-781.3x] |
| Random-weight MAD controls (`I <= 12`) | 4 (44) | 4.996 (0.446) | 4.192 (0.381) | 292.827 (26.425) | 2206.8 (258.7) [39/44] | 3867.9 (371.4) [35/44] | 4989.1 (506.4) [34/44] | **121.4x** [23.2x-636.8x] | **600.9x** [288.6x-1251.4x] | **1161.5x** [519.6x-2596.4x] |
| **All 13 combinatorial MAD families** | 13 (131) | 406.728 (69.785) | 402.224 (69.494) | 684.993 (61.976) [7/13] | 21268.7 (2275.7) [56/131] | 19832.3 (2108.2) [75/131] | 25291.4 (2687.0) [68/131] | **169.9x** [54.4x-530.5x] | **253.4x** [86.3x-744.4x] | **388.1x** [113.9x-1322.4x] |
<!-- END GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->

### 8.2 Full 13-Family Combinatorial MAD Pipeline Comparison

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
| Problem ID | $G \times I \times T$ | $\lambda$ | Auto Strategy | Auto Med (ms) | DP Med (ms) | DFS Med (ms) | MILP Go 250 ms | In-Process CBC 250 ms | Python PuLP+CBC 250 ms | Trial 0 Obj | Parity |
| :--- | :---: | ---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `pmad_base_g10_i2` | $10 \times 2 \times 6$ | 1.00 | `DP` | 0.0345 | 0.0092 | 0.0878 | 16.05 (8/11 opt) | 64.42 (`Optimal`) | 179.07 (`Optimal`) | 24137.0 | `OK` |
| `pmad_g6_i6_lam025` | $6 \times 6 \times 6$ | 0.25 | `DP` | 0.112 | 0.0874 | 26.841 | 250.03 (5/11 opt) | 98.65 (`Optimal`) | 176.79 (`Optimal`) | 13259.5 | `OK` |
| `pmad_g6_i10_lam10` | $6 \times 10 \times 6$ | 1.00 | `DP` | 2.843 | 2.860 | skip (>250k) | 250.09 (`TimeLimit`) | 252.00 (1/11 opt) | 273.69 (`TimeLimit`) | 14018.0 | `OK` |
| `pmad_g6_i12_lam025` | $6 \times 12 \times 6$ | 0.25 | `DP` | 19.201 | 19.270 | skip (>250k) | 250.12 (`TimeLimit`) | 251.94 (`TimeLimit`) | 265.89 (`TimeLimit`) | 9787.0 | `OK` |
| `pmad_g10_i4_lam025` | $10 \times 4 \times 6$ | 0.25 | `DP` | 0.0607 | 0.0324 | 8.622 | 250.03 (4/11 opt) | 52.61 (`Optimal`) | 147.61 (`Optimal`) | 23954.0 | `OK` |
| `pmad_g10_i8_lam10` | $10 \times 8 \times 6$ | 1.00 | `DP` | 0.753 | 0.711 | skip (>250k) | 250.09 (`TimeLimit`) | 252.46 (3/11 opt) | 282.15 (`TimeLimit`) | 21928.0 | `OK` |
| `pmad_g10_i10_lam025` | $10 \times 10 \times 6$ | 0.25 | `DP` | 4.771 | 4.671 | skip (>250k) | 250.17 (`TimeLimit`) | 252.29 (1/11 opt) | 283.48 (1/11 opt) | 22570.0 | `OK` |
| `pmad_g20_i6_lam10` | $20 \times 6 \times 6$ | 1.00 | `DP` | 0.299 | 0.258 | skip (>250k) | 250.14 (`TimeLimit`) | 254.29 (2/11 opt) | 286.08 (`TimeLimit`) | 43530.0 | `OK` |
| `pmad_g20_i12_lam10` | $20 \times 12 \times 6$ | 1.00 | `DP` | 41.265 | 41.214 | skip (>250k) | 250.36 (`TimeLimit`) | 258.16 (`TimeLimit`) | 285.89 (`TimeLimit`) | 38256.0 | `OK` |
| `mad_comb_rand_g2_i4` | $2 \times 4 \times 6$ | 0.00 | `BruteForce` | 0.0142 | 0.0036 | 0.0022 | 0.51 (`Optimal`) | 10.52 (`Optimal`) | 34.18 (`Optimal`) | 4601.0 | `OK` |
| `mad_comb_rand_g2_i8` | $2 \times 8 \times 6$ | 0.00 | `BruteForce` | 0.0370 | 0.0312 | 0.0186 | 3.12 (`Optimal`) | 12.28 (`Optimal`) | 44.70 (`Optimal`) | 5975.0 | `OK` |
| `mad_comb_rand_g3_i9` | $3 \times 9 \times 6$ | 0.00 | `DP` | 0.0649 | 0.0433 | 0.248 | 17.35 (`Optimal`) | 97.29 (`Optimal`) | 164.00 (`Optimal`) | 7720.0 | `OK` |
| `mad_comb_rand_g4_i12` | $4 \times 12 \times 6$ | 0.00 | `DP` | 0.330 | 0.303 | 26.156 | 237.68 (6/11 opt) | 251.31 (2/11 opt) | 263.50 (1/11 opt) | 7905.0 | `OK` |
<!-- END GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
