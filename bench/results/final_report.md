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
- **Unified telemetry source**: fingerprint `441e40da3b2ac021` (working tree on top of commit `a203263ec53188138b1672ada1d97c0593e86b20`), Go toolchains default `go1.27.3-X:nodwarf5` and SIMD `go1.27.3-X:simd`, Linux kernel `6.18.64-gentoo-r1-x86_64`; the documentation gate rejects any telemetry file whose commit, fingerprint, toolchain SIMD mode, or kernel differs.
- **CPU affinity**: goblin `2`; Python + CBC `2`; Python + SciPy `2`.
- **Python MILP reference**: PuLP `4.2.0`, `CBC devel (git:c1c171ec)` (`cbc`, SHA-256 `0be2af228dd0056d`, `ratioGap=1e-6`, `allowableGap=1e-6`).
- **Python LSAP reference**: SciPy `1.18.1` (`scipy.optimize.linear_sum_assignment`, C++ `rectangular_lsap`), NumPy `2.5.4`.
- **CBC subprocess spawn floor**: 6.64 ms median on a 1-variable MILP and 6.04 ms median on a 1-variable LP (measured separately for provenance; summary tables report unadjusted wall times and paired ratios without floor subtraction).
- **goblin `WithCBC()` backend**: COIN-OR CBC/CLP `devel` (commit `c1c171ec`, vendored in `third_party/Cbc` and built with `-O3 -DNDEBUG`), linked in-process through `cgo` when built with `-tags cbc` (`gb.WithCBC()`). Both Python `PuLP + CBC` and in-process `BackendCBC` run the same `c1c171ec` solver stack at matching `1e-6` relative and absolute MIP gap tolerances; untouched default settings map `MaxCutPasses` to `passC = 30` and `MaxNodes` to unlimited on `BackendCBC`, while honoring explicit `WithMaxNodes` and `WithMaxCutPasses` overrides.
<!-- END GENERATED:PROVENANCE -->

## 2. Aggregate Workload Tier Summary

Tier 1 micro-models are dominated by Python subprocess spawn overhead, and the planted-gap MAD family is constructed so that root heuristics close the gap without branching; the bold row isolates solver-dominated Tier 2 and Tier 3 non-planted MILPs across paired trial instances.

<!-- BEGIN GENERATED:TIER_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `Py / Go` GeoMean [Clustered 95% CI] | Pooled Trial `Py / Go` | Equal-Family `Go / CBC` | `Go` Trial (Med) Sum (ms) | `CBC` Trial (Med) Sum (ms) | `Py` Trial (Med) Sum (ms) | Per-Instance `Py / Go` Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Canonical micro-models (`N <= 26`, spawn-dominated) | 10 (110) | **300.03x** [136.97x-657.22x] | 300.03x | 0.06x | 9.5 (0.8) | 151.4 (14.0) | 1018.5 (95.4) | 424.14x [29.24x-1193.50x] |
| Tier 2: Target p90 MILPs (`30 <= N <= 84`) | 13 (143) | **18.66x** [11.28x-30.88x] | 18.66x | 0.18x | 526.1 (35.1) | 1674.2 (149.1) | 4149.7 (402.4) | 22.35x [1.28x-154.17x] |
| Tier 3: Large tail MILPs (`145 <= N <= 4036`) | 8 (40) | **9.78x** [4.57x-20.93x] | 9.78x | 0.26x | 858.5 (163.5) | 2500.3 (509.6) | 6022.4 (1036.1) | 9.59x [1.09x-58.73x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **12.00x** [7.13x-20.21x] | 13.16x | 0.21x | 1080.1 (154.3) | 2849.8 (371.2) | 6550.5 (955.0) | 12.67x [1.28x-154.17x] |
| Tier 3 non-MAD MILPs | 4 (20) | **7.28x** [1.28x-41.45x] | 7.28x | 0.29x | 562.4 (119.9) | 1232.8 (227.0) | 2731.0 (582.1) | 5.17x [1.40x-58.73x] |
| Planted-gap MAD family (zero root LP gap by design) | 8 (64) | **25.66x** [12.09x-54.44x] | 32.96x | 0.17x | 305.6 (44.4) | 1337.5 (288.7) | 3714.6 (492.1) | 36.01x [1.09x-135.63x] |
| Random-weight MAD (negative controls) | 3 (33) | **15.81x** [0.79x-315.62x] | 15.81x | 0.19x | 307.3 (20.9) | 942.2 (93.8) | 2177.0 (239.7) | 16.07x [1.28x-106.17x] |
| All non-planted families (Tiers 1-3) | 23 (229) | **44.64x** [19.43x-102.59x] | 53.99x | 0.12x | 1088.5 (155.0) | 2988.4 (384.1) | 7476.0 (1041.9) | 45.03x [1.28x-1193.50x] |
| All 31 synthetic corpus families | 31 (293) | **38.70x** [20.58x-72.77x] | 48.47x | 0.13x | 1394.1 (199.4) | 4325.8 (672.8) | 11190.7 (1533.9) | 38.37x [1.09x-1193.50x] |
<!-- END GENERATED:TIER_SUMMARY_TABLE -->

### 2.1 Pure-Go vs. In-Process C++ CBC Aggregate Summary

Comparing `BackendGo` directly against in-process `BackendCBC` removes Python MPS formatting and subprocess spawn overhead across the same five workload subsets:

<!-- BEGIN GENERATED:CBC_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `BackendCBC / BackendGo` Total [Clustered 95% CI] | Equal-Family `BackendCBC / BackendGo` Solve [Clustered 95% CI] | `BackendGo` Trial (Med) Sum (ms) | `BackendCBC` Trial (Med) Sum (ms) | Per-Instance `CBC / Go` Total Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Micro-models (`N <= 26`) | 10 (110) | **18.02x** [8.11x-40.06x] | **39.16x** [13.13x-116.76x] | 9.5 (0.8) | 151.4 (14.0) | 13.42x [3.31x-140.77x] |
| Tier 2: Medium MILPs (`30 <= N <= 84`) | 13 (143) | **5.63x** [4.14x-7.67x] | **6.25x** [4.35x-8.96x] | 526.1 (35.1) | 1674.2 (149.1) | 5.84x [0.60x-40.66x] |
| Tier 3: Large MILPs (`145 <= N <= 4036`) | 8 (40) | **3.86x** [2.14x-6.94x] | **4.23x** [2.26x-7.89x] | 858.5 (163.5) | 2500.3 (509.6) | 3.73x [0.38x-13.83x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **4.66x** [3.18x-6.82x] | **4.88x** [3.23x-7.37x] | 1080.1 (154.3) | 2849.8 (371.2) | 5.35x [0.60x-40.66x] |
| All 31 synthetic families | 31 (293) | **7.43x** [5.15x-10.73x] | **10.21x** [6.17x-16.90x] | 1394.1 (199.4) | 4325.8 (672.8) | 7.16x [0.38x-140.77x] |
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
| `t1_std_lp` | 3 | 3 | **769.2x** [525.2x-1013.7x] | 0.01 | 6.23 | 0.00 | 6.19 | 0.004 | 0.049 | `OK` |
| `t1_std_lp_max` | 3 | 3 | **819.4x** [390.2x-1193.5x] | 0.01 | 6.20 | 0.00 | 6.16 | 0.004 | 0.047 | `OK` |
| `t1_std_mip` | 3 | 3 | **794.0x** [607.6x-954.6x] | 0.01 | 7.09 | 0.00 | 7.03 | 0.004 | 0.048 | `OK` |
| `t1_mip_float_obj` | 3 | 3 | **879.7x** [698.7x-1008.2x] | 0.01 | 6.95 | 0.00 | 6.90 | 0.003 | 0.056 | `OK` |
| `t1_whiskas` | 6 | 5 | **409.8x** [311.5x-603.0x] | 0.02 | 6.30 | 0.01 | 6.22 | 0.008 | 0.070 | `OK` |
| `t1_furniture` | 2 | 3 | **209.2x** [71.2x-525.8x] | 0.03 | 7.49 | 0.02 | 7.44 | 0.006 | 0.048 | `OK` |
| `t1_knapsack_12` | 12 | 3 | **63.3x** [29.2x-128.2x] | 0.15 | 8.66 | 0.14 | 8.58 | 0.020 | 0.078 | `OK` |
| `t1_infeasible_mip` | 2 | 1 | **455.5x** [172.3x-980.1x] | 0.01 | 5.98 | 0.00 | 5.94 | 0.011 | 0.038 | `OK` |
| `t1_mad_g2_i4` | 26 | 34 | **86.3x** [51.4x-135.6x] | 0.10 | 8.54 | 0.06 | 8.35 | 0.034 | 0.190 | `OK` |
| `t1_mad_rand_g2_i4` | 26 | 34 | **62.9x** [39.8x-106.2x] | 0.49 | 31.97 | 0.46 | 31.77 | 0.027 | 0.222 | `OK` |
| `t2_mkp_30` | 30 | 6 | **9.6x** [4.6x-13.8x] | 2.35 | 28.26 | 2.33 | 28.11 | 0.018 | 0.157 | `OK` |
| `t2_mkp_50` | 50 | 8 | **4.9x** [2.3x-27.0x] | 5.03 | 17.17 | 4.99 | 16.89 | 0.033 | 0.237 | `OK` |
| `t2_cflp_36` | 36 | 11 | **50.6x** [22.1x-154.2x] | 0.17 | 9.38 | 0.15 | 9.21 | 0.021 | 0.159 | `OK` |
| `t2_cflp_49` | 49 | 13 | **32.6x** [19.6x-88.8x] | 0.34 | 9.22 | 0.31 | 9.03 | 0.024 | 0.179 | `OK` |
| `t2_gap_45` | 45 | 13 | **16.5x** [4.4x-45.4x] | 0.91 | 13.56 | 0.89 | 13.34 | 0.028 | 0.197 | `OK` |
| `t2_lotsizing_48` | 48 | 32 | **11.6x** [4.9x-29.5x] | 3.90 | 64.78 | 3.84 | 64.54 | 0.031 | 0.241 | `OK` |
| `t2_binpack_44` | 44 | 14 | **11.7x** [4.6x-22.3x] | 1.06 | 12.33 | 1.03 | 12.15 | 0.025 | 0.182 | `OK` |
| `t2_setcover_50` | 50 | 20 | **42.3x** [6.2x-121.6x] | 0.18 | 10.46 | 0.15 | 10.17 | 0.037 | 0.287 | `OK` |
| `t2_mad_g2_i8` | 34 | 38 | **54.6x** [48.6x-58.2x] | 0.16 | 8.74 | 0.13 | 8.47 | 0.034 | 0.261 | `OK` |
| `t2_mad_g3_i9` | 54 | 54 | **45.0x** [30.7x-62.9x] | 0.24 | 9.88 | 0.15 | 9.47 | 0.073 | 0.409 | `OK` |
| `t2_mad_g4_i12` | 84 | 72 | **29.6x** [23.2x-35.8x] | 0.37 | 10.88 | 0.29 | 10.28 | 0.077 | 0.585 | `OK` |
| `t2_mad_rand_g2_i8` | 34 | 38 | **9.2x** [3.1x-26.5x] | 3.00 | 44.33 | 2.96 | 44.05 | 0.039 | 0.290 | `OK` |
| `t2_mad_rand_g3_i9` | 54 | 54 | **6.9x** [1.3x-28.5x] | 17.42 | 163.45 | 17.36 | 163.00 | 0.059 | 0.437 | `OK` |
| `t3_mkp_200` | 200 | 8 | **4.3x** [3.2x-5.4x] | 22.92 | 108.92 | 22.85 | 108.34 | 0.082 | 0.618 | `OK` |
| `t3_cflp_300` | 300 | 34 | **30.7x** [7.8x-58.7x] | 6.18 | 236.45 | 6.08 | 235.55 | 0.119 | 0.897 | `OK` |
| `t3_lotsizing_504` | 504 | 336 | **2.4x** [1.4x-4.2x] | 83.03 | 157.29 | 82.82 | 155.39 | 0.231 | 1.881 | `OK` |
| `t3_sched_1000` | 1000 | 100 | **8.8x** [4.2x-14.4x] | 7.76 | 79.41 | 7.47 | 76.39 | 0.317 | 2.821 | `OK` |
| `t3_mad_g5_i20` | 145 | 95 | **31.1x** [23.7x-37.2x] | 0.55 | 17.80 | 0.43 | 16.71 | 0.133 | 1.011 | `OK` |
| `t3_mad_g6_i30` | 234 | 120 | **16.1x** [9.3x-21.3x] | 1.00 | 17.47 | 0.78 | 15.83 | 0.280 | 1.669 | `OK` |
| `t3_mad_g10_i100` | 1090 | 250 | **5.8x** [1.1x-14.8x] | 8.09 | 60.34 | 7.11 | 52.34 | 1.062 | 7.914 | `OK` |
| `t3_mad_g4_i1000` | 4036 | 1060 | **10.2x** [4.3x-24.4x] | 33.95 | 358.42 | 29.71 | 326.24 | 4.342 | 33.098 | `OK` |
<!-- END GENERATED:FULL_PIPELINE_TABLE -->

## 4. Scalar vs. `GOEXPERIMENT=simd` Build

Ratios are geometric means of per-trial `scalar / SIMD` solve times over the same instances, with 95% t-intervals on the log ratios. "Reachable" is a necessary condition only: the AVX2 `Dot64`/`Axpy64`/`Scale64` paths need a slice of length at least 32, which requires `n + m >= 32`.

<!-- BEGIN GENERATED:SIMD_SUMMARY -->
- **Negative controls** (`n + m < 32`, no AVX2 kernel can run): 3 of 8 have a 95% interval excluding 1. Observed shifts on these micro-models reflect binary code layout and run-to-run variance under `GOEXPERIMENT=simd`, not vector execution.
- **Instances where AVX2 can run**: 2 faster, 9 slower, 12 with no detectable effect, out of 23.
<!-- END GENERATED:SIMD_SUMMARY -->

<!-- BEGIN GENERATED:SIMD_EFFECT_TABLE -->
| Problem ID | `n + m` | AVX2 `Dot64`/`Axpy64` reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `t1_std_lp` | 6 | no (control) | identical source | 1.05x [0.87x-1.25x] | 0.004 | 0.004 | 11 |
| `t1_std_lp_max` | 6 | no (control) | identical source | 0.99x [0.95x-1.02x] | 0.003 | 0.003 | 11 |
| `t1_std_mip` | 6 | no (control) | identical source | 0.99x [0.85x-1.15x] | 0.005 | 0.005 | 11 |
| `t1_mip_float_obj` | 6 | no (control) | identical source | 0.96x [0.87x-1.04x] | 0.004 | 0.004 | 11 |
| `t1_whiskas` | 11 | no (control) | identical source | 1.04x [0.94x-1.16x] | 0.007 | 0.006 | 11 |
| `t1_furniture` | 5 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.11x [1.02x-1.20x] | 0.019 | 0.017 | 11 |
| `t1_knapsack_12` | 15 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.23x [1.17x-1.30x] | 0.135 | 0.114 | 11 |
| `t1_infeasible_mip` | 3 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.51x [1.09x-2.10x] | 0.000 | 0.000 | 11 |
| `t1_mad_g2_i4` | 60 | possible | no detectable effect | 1.04x [0.76x-1.43x] | 0.055 | 0.048 | 11 |
| `t1_mad_rand_g2_i4` | 60 | possible | SIMD slower | 0.86x [0.83x-0.89x] | 0.461 | 0.503 | 11 |
| `t2_mkp_30` | 36 | possible | no detectable effect | 0.99x [0.96x-1.01x] | 2.332 | 2.431 | 11 |
| `t2_mkp_50` | 58 | possible | no detectable effect | 0.95x [0.87x-1.04x] | 4.989 | 4.922 | 11 |
| `t2_cflp_36` | 47 | possible | SIMD slower | 0.80x [0.71x-0.91x] | 0.155 | 0.195 | 11 |
| `t2_cflp_49` | 62 | possible | SIMD slower | 0.82x [0.76x-0.88x] | 0.311 | 0.370 | 11 |
| `t2_gap_45` | 58 | possible | no detectable effect | 1.10x [0.99x-1.21x] | 0.887 | 0.895 | 11 |
| `t2_lotsizing_48` | 80 | possible | no detectable effect | 1.00x [0.95x-1.04x] | 3.837 | 3.525 | 11 |
| `t2_binpack_44` | 58 | possible | SIMD faster | 1.06x [1.03x-1.09x] | 1.035 | 0.965 | 11 |
| `t2_setcover_50` | 70 | possible | no detectable effect | 1.11x [0.91x-1.36x] | 0.146 | 0.153 | 11 |
| `t2_mad_g2_i8` | 72 | possible | SIMD slower | 0.77x [0.66x-0.89x] | 0.126 | 0.150 | 11 |
| `t2_mad_g3_i9` | 108 | possible | no detectable effect | 1.09x [1.00x-1.19x] | 0.150 | 0.126 | 11 |
| `t2_mad_g4_i12` | 156 | possible | SIMD slower | 0.90x [0.82x-1.00x] | 0.287 | 0.331 | 11 |
| `t2_mad_rand_g2_i8` | 72 | possible | no detectable effect | 1.01x [0.97x-1.05x] | 2.959 | 2.927 | 11 |
| `t2_mad_rand_g3_i9` | 108 | possible | SIMD slower | 0.98x [0.96x-0.99x] | 17.362 | 16.897 | 11 |
| `t3_mkp_200` | 208 | possible | no detectable effect | 1.02x [0.97x-1.07x] | 22.846 | 21.456 | 5 |
| `t3_cflp_300` | 334 | possible | SIMD slower | 0.93x [0.89x-0.98x] | 6.077 | 6.868 | 5 |
| `t3_lotsizing_504` | 840 | possible | no detectable effect | 1.01x [0.99x-1.04x] | 82.824 | 79.007 | 5 |
| `t3_sched_1000` | 1100 | possible | SIMD slower | 0.98x [0.97x-1.00x] | 7.469 | 7.636 | 5 |
| `t3_mad_g5_i20` | 240 | possible | no detectable effect | 0.97x [0.83x-1.14x] | 0.426 | 0.420 | 5 |
| `t3_mad_g6_i30` | 354 | possible | SIMD faster | 1.04x [1.01x-1.07x] | 0.783 | 0.778 | 5 |
| `t3_mad_g10_i100` | 1340 | possible | SIMD slower | 0.92x [0.89x-0.96x] | 7.113 | 7.469 | 5 |
| `t3_mad_g4_i1000` | 5096 | possible | no detectable effect | 1.06x [0.96x-1.16x] | 29.714 | 26.933 | 5 |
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
| `t1_mip_float_obj` | **0.00** (1 / 0) | 0.01 (1 / 0) | 0.01 (1) | 0.01 (3) | 0.002 | 64.95 | 58.90 |
| `t1_whiskas` | **0.01** (1 / 0) | 0.01 (1 / 0) | 0.01 (1) | 0.00 (1) | 0.003 | 0.52 | 0.52 |
| `t1_furniture` | **0.02** (1 / 0) | 0.01 (1 / 0) | 0.02 (1) | 0.01 (1) | 0.003 | 1075.00 | 1075.00 |
| `t1_knapsack_12` | **0.14** (1 / 8) | 0.15 (2 / 8) | 0.20 (18) | 0.29 (35) | 0.009 | 513.24 | 578.65 |
| `t1_infeasible_mip` | **0.00** (0 / 0) | 0.00 (0 / 0) | 0.00 (0) | 0.00 (0) | 0.003 | 0.00 | 1.50 |
| `t1_mad_g2_i4` | **0.06** (1 / 0) | 0.04 (1 / 0) | 0.05 (1) | 0.58 (4) | 0.086 | 2400.00 | 2400.00 |
| `t1_mad_rand_g2_i4` | **0.46** (2 / 0) | 0.57 (12 / 0) | 0.57 (12) | 0.77 (109) | 0.104 | 4601.00 | 4257.00 |
| `t2_mkp_30` | **2.33** (5 / 9) | 3.21 (40 / 9) | 1.23 (51) | 1.07 (61) | 0.030 | 1917.24 | 1966.92 |
| `t2_mkp_50` | **4.99** (1 / 4) | 15.27 (2 / 4) | 5.86 (118) | 6.21 (111) | 0.043 | 2620.01 | 2648.37 |
| `t2_cflp_36` | **0.15** (1 / 2) | 0.24 (3 / 2) | 0.18 (7) | 0.18 (7) | 0.027 | 801.17 | 781.97 |
| `t2_cflp_49` | **0.31** (1 / 10) | 0.63 (4 / 10) | 0.31 (9) | 0.30 (9) | 0.034 | 909.02 | 827.30 |
| `t2_gap_45` | **0.89** (1 / 9) | 0.41 (1 / 9) | 1.77 (41) | 2.14 (60) | 0.028 | 195.18 | 178.04 |
| `t2_lotsizing_48` | **3.84** (2 / 37) | 7.30 (25 / 37) | 3.40 (162) | 3.90 (199) | 0.059 | 2245.81 | 2052.34 |
| `t2_binpack_44` | **1.03** (2 / 6) | 1.64 (5 / 6) | 9.15 (772) | 29.80 (1941) | 0.029 | 30.32 | 29.30 |
| `t2_setcover_50` | **0.15** (1 / 6) | 0.39 (2 / 6) | 0.65 (6) | 0.65 (6) | 0.030 | 58.10 | 56.84 |
| `t2_mad_g2_i8` | **0.13** (1 / 0) | 0.91 (8 / 0) | 0.87 (8) | 0.73 (9) | 0.105 | 2400.00 | 2400.00 |
| `t2_mad_g3_i9` | **0.15** (1 / 0) | 0.13 (2 / 0) | 0.14 (2) | 2.74 (13) | 0.241 | 4800.00 | 4800.00 |
| `t2_mad_g4_i12` | **0.29** (1 / 0) | 3.39 (22 / 0) | 3.08 (22) | 5.33 (23) | 0.364 | 8000.00 | 8000.00 |
| `t2_mad_rand_g2_i8` | **2.96** (43 / 0) | 3.10 (112 / 0) | 2.94 (112) | 3.95 (45) | 0.162 | 5975.00 | 5894.00 |
| `t2_mad_rand_g3_i9` | **17.36** (196 / 0) | 31.68 (188 / 0) | 32.06 (188) | 85.62 (682) | 0.278 | 7720.00 | 6060.00 |
| `t3_mkp_200` | **22.85** (250 / 14) | 105.60 (1135 / 16) | 221.92 (5000, `NodeLimit`) | 205.58 (5000, `NodeLimit`) | 0.131 | 12906.80 | 12955.46 |
| `t3_cflp_300` | **6.08** (1 / 28) | 18.71 (54 / 34) | 8.84 (116) | 8.95 (118) | 0.177 | 2187.30 | 2081.53 |
| `t3_lotsizing_504` | **82.82** (2 / 206) | 118.53 (376 / 206) | 250.02 (2822, `TimeLimit`) | 250.06 (3025, `TimeLimit`) | 0.730 | 13120.44 | 10518.99 |
| `t3_sched_1000` | **7.47** (31 / 55) | 27.61 (87 / 53) | 250.03 (1741, `TimeLimit`) | 250.11 (1775, `TimeLimit`) | 0.218 | 46818.28 | 46971.09 |
| `t3_mad_g5_i20` | **0.43** (1 / 0) | 3.02 (17 / 0) | 2.71 (17) | 0.49 (1) | 0.643 | 12000.00 | 12000.00 |
| `t3_mad_g6_i30` | **0.78** (1 / 0) | 9.02 (58 / 0) | 8.00 (58) | 13.54 (74) | 1.518 | 16800.00 | 16800.00 |
| `t3_mad_g10_i100` | **7.11** (2 / 0) | 21.88 (25 / 0) | 19.49 (25) | 250.22 (161, `TimeLimit`) | 2.692 | 88000.00 | 88000.00 |
| `t3_mad_g4_i1000` | **29.71** (1 / 0) | 31.71 (2 / 0) | 29.42 (2) | 250.19 (9, `TimeLimit`) | 55.388 | 208000.00 | 208000.00 |
<!-- END GENERATED:FULL_CHECKPOINT_TABLE -->

## 6. Linear Sum Assignment (`goblin/assign` vs. `scipy.optimize.linear_sum_assignment`)

The 22-family synthetic Linear Sum Assignment corpus (`testdata/assign_corpus/manifest.json`; 11 randomized trials per family for Tiers 1-2 and 5 for Tier 3, 200 instances in total) compares pure-Go `assign.LinearSumFlat` against SciPy's C++ `rectangular_lsap` extension in warm state on bit-identical `float64` cost matrices, timing `linear_sum_assignment` without post-solve NumPy array gather overhead.

### 6.1 Aggregate LSAP Tier Summary

<!-- BEGIN GENERATED:ASSIGN_TIER_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `SciPy Solve / goblin` GeoMean [Clustered 95% CI] | Pooled Trial `SciPy Solve / goblin` | Equal-Family `SciPy Total / goblin` | `goblin` Solve Trial (Med) Sum (ms) | SciPy Solve Trial (Med) Sum (ms) | Per-Instance `SciPy Solve / goblin` Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Micro/Small (`N <= 32`) | 6 (66) | **1.30x** [1.11x-1.53x] | 1.30x | 4.24x | 0.234 (0.0210) | 0.309 (0.0281) | 1.27x [0.88x-2.15x] |
| Tier 2: Medium / Target p90 (`64 <= N <= 256`) | 9 (99) | **2.80x** [1.74x-4.51x] | 2.80x | 2.84x | 9.356 (0.829) | 31.886 (2.883) | 2.53x [1.06x-15.26x] |
| Tier 3: Large Tail (`500 <= N <= 2000`) | 7 (35) | **2.68x** [1.71x-4.22x] | 2.68x | 3.42x | 220.553 (43.574) | 926.492 (186.992) | 2.37x [1.42x-5.67x] |
| Square families ($m = n$) | 16 (146) | **2.52x** [1.81x-3.51x] | 2.44x | 3.59x | 225.002 (43.516) | 948.186 (188.027) | 2.02x [0.88x-15.26x] |
| Rectangular families ($m \neq n$, wide and tall) | 6 (54) | **1.64x** [1.18x-2.28x] | 1.55x | 2.82x | 5.141 (0.908) | 10.501 (1.876) | 1.79x [0.92x-2.53x] |
| Degenerate / structured (ties, rank-1, geometric, sparse) | 7 (65) | **2.10x** [1.03x-4.28x] | 2.22x | 2.65x | 36.328 (6.360) | 63.142 (10.733) | 1.60x [0.88x-15.26x] |
| **All 22 synthetic LSAP families** | 22 (200) | **2.24x** [1.73x-2.90x] | 2.16x | 3.36x | 230.142 (44.424) | 958.688 (189.903) | 1.87x [0.88x-15.26x] |
<!-- END GENERATED:ASSIGN_TIER_SUMMARY_TABLE -->

### 6.2 Full 22-Family LSAP Pipeline Comparison

<!-- BEGIN GENERATED:ASSIGN_PIPELINE_TABLE -->
| Problem ID | Shape ($m \times n$) | Family | Paired `SciPy Solve / goblin` | GoSolve Med (ms) | SciPySolve Med (ms) | GoTotal Med (ms) | SciPyTotal Med (ms) | Go Solve Mean $\pm$ SD (ms) | SciPy Solve Mean $\pm$ SD (ms) | Trial 0 Obj | Parity |
| :--- | :---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `a1_canon_4x4` | $4 \times 4$ | `canonical` | **1.50x** | 0.0006 | 0.0008 | 0.0007 | 0.0110 | $0.0006 \pm 0.0001$ | $0.0009 \pm 0.0003$ | 275.00 | `OK` |
| `a1_unif_10x10` | $10 \times 10$ | `uniform` | **1.21x** | 0.0020 | 0.0024 | 0.0023 | 0.0103 | $0.0020 \pm 0.0005$ | $0.0024 \pm 0.0004$ | 18107.93 | `OK` |
| `a1_ties_20x20` | $20 \times 20$ | `integer_ties` | **1.38x** | 0.0044 | 0.0060 | 0.0068 | 0.0148 | $0.0043 \pm 0.0009$ | $0.0060 \pm 0.0016$ | 4.00 | `OK` |
| `a1_wide_16x32` | $16 \times 32$ | `wide` | **1.08x** | 0.0037 | 0.0038 | 0.0048 | 0.0138 | $0.0035 \pm 0.0006$ | $0.0038 \pm 0.0007$ | 5044.66 | `OK` |
| `a1_tall_32x16` | $32 \times 16$ | `tall` | **1.14x** | 0.0038 | 0.0043 | 0.0063 | 0.0151 | $0.0039 \pm 0.0009$ | $0.0044 \pm 0.0008$ | 2840.65 | `OK` |
| `a1_sparse_24x24` | $24 \times 24$ | `sparse` | **1.58x** | 0.0065 | 0.0108 | 0.0107 | 0.0321 | $0.0068 \pm 0.0021$ | $0.0105 \pm 0.0019$ | 2261.00 | `OK` |
| `a2_unif_64x64` | $64 \times 64$ | `uniform` | **2.49x** | 0.0318 | 0.0699 | 0.0382 | 0.0974 | $0.0287 \pm 0.0079$ | $0.0697 \pm 0.0114$ | 16825.55 | `OK` |
| `a2_unif_100x100` | $100 \times 100$ | `uniform` | **3.04x** | 0.0561 | 0.173 | 0.0722 | 0.221 | $0.0578 \pm 0.0131$ | $0.174 \pm 0.0245$ | 15794.03 | `OK` |
| `a2_ties_100x100` | $100 \times 100$ | `integer_ties` | **1.89x** | 0.0497 | 0.0927 | 0.0732 | 0.139 | $0.0506 \pm 0.0101$ | $0.0949 \pm 0.0133$ | 1.00 | `OK` |
| `a2_geom_100x100` | $100 \times 100$ | `geometric` | **1.49x** | 0.148 | 0.212 | 0.157 | 0.250 | $0.155 \pm 0.0468$ | $0.226 \pm 0.0438$ | 610058.93 | `OK` |
| `a2_rank1_100x100` | $100 \times 100$ | `rank1` | **11.82x** | 0.0614 | 0.683 | 0.0793 | 0.761 | $0.0589 \pm 0.0100$ | $0.688 \pm 0.0188$ | 20173201.47 | `OK` |
| `a2_wide_80x200` | $80 \times 200$ | `wide` | **1.87x** | 0.0361 | 0.0693 | 0.0709 | 0.141 | $0.0381 \pm 0.0097$ | $0.0697 \pm 0.0075$ | 3410.92 | `OK` |
| `a2_tall_200x80` | $200 \times 80$ | `tall` | **1.85x** | 0.0406 | 0.0783 | 0.0655 | 0.149 | $0.0429 \pm 0.0091$ | $0.0782 \pm 0.0068$ | 4329.48 | `OK` |
| `a2_max_128x128` | $128 \times 128$ | `maximize` | **3.31x** | 0.0845 | 0.275 | 0.116 | 0.350 | $0.0847 \pm 0.0090$ | $0.280 \pm 0.0319$ | 1233885.41 | `OK` |
| `a2_unif_256x256` | $256 \times 256$ | `uniform` | **3.67x** | 0.320 | 1.230 | 0.446 | 1.642 | $0.334 \pm 0.0458$ | $1.218 \pm 0.117$ | 14858.73 | `OK` |
| `a3_unif_500x500` | $500 \times 500$ | `uniform` | **3.87x** | 1.295 | 4.966 | 2.008 | 7.536 | $1.339 \pm 0.172$ | $5.168 \pm 0.414$ | 16720.22 | `OK` |
| `a3_ties_500x500` | $500 \times 500$ | `integer_ties` | **1.60x** | 0.905 | 1.438 | 1.493 | 3.924 | $0.896 \pm 0.0475$ | $1.428 \pm 0.0459$ | 0.00 | `OK` |
| `a3_geom_500x500` | $500 \times 500$ | `geometric` | **1.59x** | 5.185 | 8.290 | 5.741 | 9.099 | $5.763 \pm 2.127$ | $8.945 \pm 2.521$ | 1396753.69 | `OK` |
| `a3_wide_250x1000` | $250 \times 1000$ | `wide` | **2.36x** | 0.349 | 0.799 | 0.757 | 3.653 | $0.349 \pm 0.0251$ | $0.822 \pm 0.0549$ | 2515.07 | `OK` |
| `a3_tall_1000x250` | $1000 \times 250$ | `tall` | **1.94x** | 0.475 | 0.921 | 0.941 | 3.637 | $0.485 \pm 0.0704$ | $0.934 \pm 0.0282$ | 2394.37 | `OK` |
| `a3_unif_1000x1000` | $1000 \times 1000$ | `uniform` | **4.64x** | 6.126 | 28.235 | 7.937 | 36.863 | $6.197 \pm 0.284$ | $28.791 \pm 2.536$ | 16203.23 | `OK` |
| `a3_unif_2000x2000` | $2000 \times 2000$ | `uniform` | **4.81x** | 29.239 | 142.343 | 38.822 | 186.222 | $29.083 \pm 3.645$ | $139.210 \pm 10.450$ | 16450.52 | `OK` |
<!-- END GENERATED:ASSIGN_PIPELINE_TABLE -->

### 6.3 LSAP Scalar vs. `GOEXPERIMENT=simd` (`AllAbsLE64`, `MinReducedSkip64`, `InitReducedRow64`, and `Min2ReducedRow64`)

<!-- BEGIN GENERATED:ASSIGN_SIMD_SUMMARY -->
- **Negative controls** (`max(rows, cols) < 32` with no `>= 8x8` tall transpose and either fused square `Minimize` non-sparse path or `rows * cols < 32`, so no AVX2 kernel runs): 2 of 3 have a 95% interval excluding 1.
- **Instances where AVX2 kernels run** (`max(rows, cols) >= 32`, tall `rows > cols` with `>= 8x8`, or fallback `AllAbsLE64`/`ValidateAndNegate64` at `rows * cols >= 32`): 16 faster, 1 slower, 2 with no detectable effect, out of 19.
<!-- END GENERATED:ASSIGN_SIMD_SUMMARY -->

<!-- BEGIN GENERATED:ASSIGN_SIMD_TABLE -->
| Problem ID | Shape ($m \times n$) | `max(m, n)` | AVX2 kernels reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | :---: | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `a1_canon_4x4` | $4 \times 4$ | 4 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.15x [1.08x-1.22x] | 0.0006 | 0.0005 | 11 |
| `a1_unif_10x10` | $10 \times 10$ | 10 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.25x [1.22x-1.28x] | 0.0020 | 0.0016 | 11 |
| `a1_ties_20x20` | $20 \times 20$ | 20 | no (control) | identical source | 1.08x [0.93x-1.25x] | 0.0044 | 0.0039 | 11 |
| `a1_wide_16x32` | $16 \times 32$ | 32 | possible | SIMD faster | 1.07x [1.04x-1.10x] | 0.0037 | 0.0035 | 11 |
| `a1_tall_32x16` | $32 \times 16$ | 32 | possible | SIMD faster | 1.09x [1.05x-1.13x] | 0.0038 | 0.0034 | 11 |
| `a1_sparse_24x24` | $24 \times 24$ | 24 | possible | SIMD slower | 0.92x [0.88x-0.96x] | 0.0065 | 0.0068 | 11 |
| `a2_unif_64x64` | $64 \times 64$ | 64 | possible | SIMD faster | 1.29x [1.20x-1.39x] | 0.0318 | 0.0243 | 11 |
| `a2_unif_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.35x [1.25x-1.46x] | 0.0561 | 0.0441 | 11 |
| `a2_ties_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.60x [1.24x-2.07x] | 0.0497 | 0.0298 | 11 |
| `a2_geom_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.69x [1.62x-1.76x] | 0.148 | 0.0858 | 11 |
| `a2_rank1_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.22x [1.17x-1.28x] | 0.0614 | 0.0497 | 11 |
| `a2_wide_80x200` | $80 \times 200$ | 200 | possible | no detectable effect | 0.94x [0.48x-1.84x] | 0.0361 | 0.0296 | 11 |
| `a2_tall_200x80` | $200 \times 80$ | 200 | possible | no detectable effect | 1.23x [1.00x-1.51x] | 0.0406 | 0.0311 | 11 |
| `a2_max_128x128` | $128 \times 128$ | 128 | possible | SIMD faster | 1.34x [1.22x-1.46x] | 0.0845 | 0.0591 | 11 |
| `a2_unif_256x256` | $256 \times 256$ | 256 | possible | SIMD faster | 1.55x [1.48x-1.63x] | 0.320 | 0.206 | 11 |
| `a3_unif_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 1.72x [1.63x-1.82x] | 1.295 | 0.788 | 5 |
| `a3_ties_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.19x [1.76x-2.71x] | 0.905 | 0.408 | 5 |
| `a3_geom_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.56x [2.49x-2.62x] | 5.185 | 1.959 | 5 |
| `a3_wide_250x1000` | $250 \times 1000$ | 1000 | possible | SIMD faster | 1.80x [1.53x-2.13x] | 0.349 | 0.189 | 5 |
| `a3_tall_1000x250` | $1000 \times 250$ | 1000 | possible | SIMD faster | 1.76x [1.44x-2.16x] | 0.475 | 0.284 | 5 |
| `a3_unif_1000x1000` | $1000 \times 1000$ | 1000 | possible | SIMD faster | 1.76x [1.72x-1.81x] | 6.126 | 3.471 | 5 |
| `a3_unif_2000x2000` | $2000 \times 2000$ | 2000 | possible | SIMD faster | 1.51x [1.46x-1.56x] | 29.239 | 19.361 | 5 |
<!-- END GENERATED:ASSIGN_SIMD_TABLE -->

## 7. Production Binary Footprint and Linker Dead-Code Elimination

Standalone `CGO_ENABLED=0` binaries compiled across the four canonical `goblin/assign` and `goblin` build profiles (`bench/results/goblin_binary_size.json`), verifying that unreferenced `WithCertified`, `WithVIPRTrace`, `encoding/json`, and (in `goblin/assign`) `math/big` symbols are eliminated by the Go linker:

<!-- BEGIN GENERATED:BINARY_SIZE_TABLE -->
| Profile | Default Raw / Stripped (KiB) | `GOEXPERIMENT=simd` Raw / Stripped (KiB) | Stripped Delta vs. Default | `goblin` Text (KiB) | `math/big` Syms | `encoding/json` Syms | `VIPR` Syms | `Certif` Syms |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `assign` default (`LinearSum` + `SolveInto`) | 2822.8 / **1768.2** | 2858.1 / **1832.2** | baseline | 118.7 | `0` | `0` | `0` | `0` |
| `assign` certified (`+ assign.WithCertified(true)`) | 2942.9 / **1844.2** | 2980.6 / **1916.2** | +76.0 KiB (+4.3%) | 177.2 | `0` | `0` | `0` | `17` |
| `goblin` default (`Model.Solve`, `DefaultOptions`) | 5920.7 / **3780.2** | 5805.0 / **3800.2** | baseline | 1170.7 | `130` | `0` | `0` | `0` |
| `goblin` certified + VIPR (`+ WithCertified + WithVIPRTrace`) | 7405.6 / **4788.2** | 7264.0 / **4804.2** | +1008.0 KiB (+26.7%) | 1765.0 | `159` | `0` | `220` | `20` |
<!-- END GENERATED:BINARY_SIZE_TABLE -->

## 8. Combinatorial Group-Item Allocation (Automatic `Model.Solve` Dispatch vs. Pure Branch-and-Cut)

The 13-family combinatorial MAD corpus (`testdata/mad_corpus/manifest.json`; 131 randomized trials across the `pmad_base_g10_i2` base instance with exact Trial-0 optimum `24137`, 8 PMAD families across $G \in \{6, 10, 20\}$, $I \in \{4..12\}$, and $\lambda \in \{0.25, 1.0\}$, plus 4 random-weight controls) evaluates default `Model.Solve` (automatic algebraic MAD detection routed to `internal/mad`, alongside internal `StrategyDP` and `StrategyBruteForce` breakdowns when DFS states are at most `250,000`) against 250 ms-capped pure Branch-and-Cut (`WithCombinatorialSearch(false)` on `BackendGo`, in-process `BackendCBC`, and Python `PuLP + CBC` subprocess execution) with `1e-9` combinatorial parity and `[BestBound, Incumbent]` containment.

### 8.1 Aggregate Combinatorial MAD Summary

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Auto Trial (Med) Sum (ms) | DP Trial (Med) Sum (ms) | DFS Trial (Med) Sum (ms) | MILP Go Trial (Med) Sum (ms) [Opt] | In-Process CBC Trial (Med) Sum (ms) [Opt] | Python PuLP+CBC Trial (Med) Sum (ms) [Opt] | Equal-Family `MILP Go / Auto` [95% CI] | Equal-Family `CBC / Auto` [95% CI] | Equal-Family `Python / Auto` [95% CI] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| PMAD base (`G = 10, I = 2`) | 1 (11) | 0.390 (0.0348) | 0.103 (0.0091) | 0.997 (0.0898) | 911.2 (16.8) [8/11] | 722.2 (66.3) [11/11] | 1592.2 (181.2) [11/11] | **787.6x** | **1678.7x** | **3375.2x** |
| PMAD small & medium (`I <= 10`) | 6 (66) | 98.140 (8.853) | 95.011 (8.582) | 388.192 (35.190) [2/6] | 15648.2 (1500.6) [9/66] | 12663.1 (1163.1) [29/66] | 15900.7 (1445.2) [23/66] | **430.5x** [78.7x-2354.0x] | **307.8x** [82.8x-1144.5x] | **432.9x** [90.0x-2082.4x] |
| PMAD large (`I = 12`) | 2 (10) | 299.550 (59.382) | 297.851 (58.862) | skip (>250k) | 2501.9 (500.4) [0/10] | 2546.7 (509.3) [0/10] | 2752.0 (549.5) [0/10] | **8.9x** [0.1x-1038.0x] | **9.1x** [0.1x-923.5x] | **9.8x** [0.1x-741.1x] |
| Random-weight MAD controls (`I <= 12`) | 4 (44) | 5.009 (0.444) | 4.198 (0.379) | 292.526 (26.677) | 2196.7 (255.7) [39/44] | 3845.7 (368.5) [35/44] | 4982.7 (501.1) [34/44] | **123.6x** [23.6x-646.6x] | **612.7x** [307.1x-1222.2x] | **1198.2x** [550.2x-2609.5x] |
| **All 13 combinatorial MAD families** | 13 (131) | 403.089 (68.714) | 397.164 (67.832) | 681.714 (61.956) [7/13] | 21258.1 (2273.4) [56/131] | 19777.7 (2107.1) [75/131] | 25227.7 (2677.0) [68/131] | **169.3x** [54.7x-523.7x] | **252.2x** [86.4x-736.1x] | **387.4x** [114.2x-1313.8x] |
<!-- END GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->

### 8.2 Full 13-Family Combinatorial MAD Pipeline Comparison

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
| Problem ID | $G \times I \times T$ | $\lambda$ | Auto Strategy | Auto Med (ms) | DP Med (ms) | DFS Med (ms) | MILP Go 250 ms | In-Process CBC 250 ms | Python PuLP+CBC 250 ms | Trial 0 Obj | Parity |
| :--- | :---: | ---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `pmad_base_g10_i2` | $10 \times 2 \times 6$ | 1.00 | `DP` | 0.0348 | 0.0091 | 0.0898 | 16.76 (8/11 opt) | 66.29 (`Optimal`) | 181.19 (`Optimal`) | 24137.0 | `OK` |
| `pmad_g6_i6_lam025` | $6 \times 6 \times 6$ | 0.25 | `DP` | 0.113 | 0.0871 | 26.572 | 250.03 (5/11 opt) | 98.45 (`Optimal`) | 173.17 (`Optimal`) | 13259.5 | `OK` |
| `pmad_g6_i10_lam10` | $6 \times 10 \times 6$ | 1.00 | `DP` | 2.791 | 2.769 | skip (>250k) | 250.11 (`TimeLimit`) | 251.76 (1/11 opt) | 274.16 (`TimeLimit`) | 14018.0 | `OK` |
| `pmad_g6_i12_lam025` | $6 \times 12 \times 6$ | 0.25 | `DP` | 19.076 | 18.933 | skip (>250k) | 250.11 (`TimeLimit`) | 251.75 (`TimeLimit`) | 265.19 (`TimeLimit`) | 9787.0 | `OK` |
| `pmad_g10_i4_lam025` | $10 \times 4 \times 6$ | 0.25 | `DP` | 0.0654 | 0.0338 | 8.618 | 250.05 (4/11 opt) | 53.30 (`Optimal`) | 146.86 (`Optimal`) | 23954.0 | `OK` |
| `pmad_g10_i8_lam10` | $10 \times 8 \times 6$ | 1.00 | `DP` | 0.753 | 0.704 | skip (>250k) | 250.11 (`TimeLimit`) | 252.94 (3/11 opt) | 281.99 (`TimeLimit`) | 21928.0 | `OK` |
| `pmad_g10_i10_lam025` | $10 \times 10 \times 6$ | 0.25 | `DP` | 4.826 | 4.728 | skip (>250k) | 250.13 (`TimeLimit`) | 252.71 (1/11 opt) | 283.59 (1/11 opt) | 22570.0 | `OK` |
| `pmad_g20_i6_lam10` | $20 \times 6 \times 6$ | 1.00 | `DP` | 0.304 | 0.260 | skip (>250k) | 250.13 (`TimeLimit`) | 253.92 (2/11 opt) | 285.46 (`TimeLimit`) | 43530.0 | `OK` |
| `pmad_g20_i12_lam10` | $20 \times 12 \times 6$ | 1.00 | `DP` | 40.307 | 39.929 | skip (>250k) | 250.26 (`TimeLimit`) | 257.54 (`TimeLimit`) | 284.35 (`TimeLimit`) | 38256.0 | `OK` |
| `mad_comb_rand_g2_i4` | $2 \times 4 \times 6$ | 0.00 | `BruteForce` | 0.0139 | 0.0035 | 0.0021 | 0.57 (`Optimal`) | 10.70 (`Optimal`) | 33.17 (`Optimal`) | 4601.0 | `OK` |
| `mad_comb_rand_g2_i8` | $2 \times 8 \times 6$ | 0.00 | `BruteForce` | 0.0334 | 0.0300 | 0.0177 | 2.94 (`Optimal`) | 12.00 (`Optimal`) | 45.31 (`Optimal`) | 5975.0 | `OK` |
| `mad_comb_rand_g3_i9` | $3 \times 9 \times 6$ | 0.00 | `DP` | 0.0649 | 0.0427 | 0.244 | 16.44 (`Optimal`) | 94.85 (`Optimal`) | 159.59 (`Optimal`) | 7720.0 | `OK` |
| `mad_comb_rand_g4_i12` | $4 \times 12 \times 6$ | 0.00 | `DP` | 0.332 | 0.303 | 26.413 | 235.71 (6/11 opt) | 250.91 (2/11 opt) | 263.02 (1/11 opt) | 7905.0 | `OK` |
<!-- END GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
