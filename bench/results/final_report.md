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
- **Unified telemetry source**: fingerprint `2d1d18590a689103` (working tree on top of commit `b6669bd0a0d6565d9f0665e4c64f468c07d11c5c`), Go toolchains default `go1.27.3-X:nodwarf5` and SIMD `go1.27.3-X:simd`, Linux kernel `6.18.64-gentoo-r1-x86_64`; the documentation gate rejects any telemetry file whose commit, fingerprint, toolchain SIMD mode, or kernel differs.
- **CPU affinity**: goblin `2`; Python + CBC `2`; Python + SciPy `2`.
- **Python MILP reference**: PuLP `4.2.0`, `CBC devel (git:c1c171ec)` (`cbc`, SHA-256 `0be2af228dd0056d`, `ratioGap=1e-6`, `allowableGap=1e-6`).
- **Python LSAP reference**: SciPy `1.18.1` (`scipy.optimize.linear_sum_assignment`, C++ `rectangular_lsap`), NumPy `2.5.4`.
- **CBC subprocess spawn floor**: 6.39 ms median on a 1-variable MILP and 6.02 ms median on a 1-variable LP (measured separately for provenance; summary tables report unadjusted wall times and paired ratios without floor subtraction).
- **goblin `WithCBC()` backend**: COIN-OR CBC/CLP `devel` (commit `c1c171ec`, vendored in `third_party/Cbc` and built with `-O3 -DNDEBUG`), linked in-process through `cgo` when built with `-tags cbc` (`gb.WithCBC()`). Both Python `PuLP + CBC` and in-process `BackendCBC` run the same `c1c171ec` solver stack at matching `1e-6` relative and absolute MIP gap tolerances; untouched default settings map `MaxCutPasses` to `passC = 30` on `BackendCBC`, neither backend caps nodes by default, and both honor explicit `WithMaxNodes` and `WithMaxCutPasses` overrides.
<!-- END GENERATED:PROVENANCE -->

## 2. Aggregate Workload Tier Summary

Tier 1 micro-models are dominated by Python subprocess spawn overhead, and the planted-gap MAD family is constructed so that root heuristics close the gap without branching; the bold row isolates solver-dominated Tier 2 and Tier 3 non-planted MILPs across paired trial instances.

<!-- BEGIN GENERATED:TIER_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `Py / Go` GeoMean [Clustered 95% CI] | Pooled Trial `Py / Go` | Equal-Family `Go / CBC` | `Go` Trial (Med) Sum (ms) | `CBC` Trial (Med) Sum (ms) | `Py` Trial (Med) Sum (ms) | Per-Instance `Py / Go` Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Canonical micro-models (`N <= 26`, spawn-dominated) | 10 (110) | **395.45x** [176.34x-886.82x] | 395.45x | 0.05x | 8.7 (0.7) | 143.7 (13.4) | 1049.0 (98.6) | 649.81x [39.66x-2048.91x] |
| Tier 2: Target p90 MILPs (`30 <= N <= 84`) | 13 (143) | **19.28x** [11.63x-31.96x] | 19.28x | 0.18x | 530.4 (34.7) | 1635.5 (147.0) | 4234.7 (409.3) | 23.35x [1.30x-159.83x] |
| Tier 3: Large tail MILPs (`145 <= N <= 4036`) | 8 (40) | **9.75x** [4.56x-20.88x] | 9.75x | 0.26x | 862.9 (161.6) | 2441.8 (497.3) | 6074.2 (1045.6) | 9.93x [1.09x-72.57x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **12.35x** [7.28x-20.93x] | 13.57x | 0.22x | 1078.6 (150.8) | 2792.2 (365.8) | 6641.4 (965.7) | 12.41x [1.30x-159.83x] |
| Tier 3 non-MAD MILPs | 4 (20) | **7.41x** [1.25x-43.74x] | 7.41x | 0.29x | 556.5 (116.8) | 1211.8 (223.4) | 2745.7 (586.7) | 5.32x [1.46x-72.57x] |
| Planted-gap MAD family (zero root LP gap by design) | 8 (64) | **26.30x** [11.87x-58.29x] | 34.41x | 0.17x | 315.7 (45.6) | 1297.0 (279.6) | 3766.2 (498.2) | 36.09x [1.09x-127.78x] |
| Random-weight MAD (negative controls) | 3 (33) | **16.07x** [0.79x-325.29x] | 16.07x | 0.19x | 310.5 (20.3) | 920.5 (93.3) | 2208.7 (243.2) | 15.17x [1.30x-109.14x] |
| All non-planted families (Tiers 1-3) | 23 (229) | **50.78x** [20.98x-122.94x] | 62.14x | 0.12x | 1086.4 (151.5) | 2924.0 (378.1) | 7591.6 (1055.3) | 41.72x [1.30x-2048.91x] |
| All 31 synthetic corpus families | 31 (293) | **42.85x** [21.87x-83.96x] | 54.61x | 0.13x | 1402.1 (197.1) | 4221.0 (657.7) | 11357.8 (1553.5) | 41.56x [1.09x-2048.91x] |
<!-- END GENERATED:TIER_SUMMARY_TABLE -->

### 2.1 Pure-Go vs. In-Process C++ CBC Aggregate Summary

Comparing `BackendGo` directly against in-process `BackendCBC` removes Python MPS formatting and subprocess spawn overhead across the same five workload subsets:

<!-- BEGIN GENERATED:CBC_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `BackendCBC / BackendGo` Total [Clustered 95% CI] | Equal-Family `BackendCBC / BackendGo` Solve [Clustered 95% CI] | `BackendGo` Trial (Med) Sum (ms) | `BackendCBC` Trial (Med) Sum (ms) | Per-Instance `CBC / Go` Total Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Micro-models (`N <= 26`) | 10 (110) | **21.91x** [9.64x-49.81x] | **42.13x** [13.56x-130.96x] | 8.7 (0.7) | 143.7 (13.4) | 15.12x [3.79x-140.13x] |
| Tier 2: Medium MILPs (`30 <= N <= 84`) | 13 (143) | **5.52x** [4.03x-7.57x] | **6.11x** [4.24x-8.80x] | 530.4 (34.7) | 1635.5 (147.0) | 5.75x [0.54x-43.94x] |
| Tier 3: Large MILPs (`145 <= N <= 4036`) | 8 (40) | **3.80x** [2.10x-6.88x] | **4.14x** [2.20x-7.79x] | 862.9 (161.6) | 2441.8 (497.3) | 3.72x [0.40x-14.38x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **4.61x** [3.12x-6.80x] | **4.83x** [3.17x-7.35x] | 1078.6 (150.8) | 2792.2 (365.8) | 4.97x [0.54x-43.94x] |
| All 31 synthetic families | 31 (293) | **7.82x** [5.26x-11.62x] | **10.30x** [6.11x-17.39x] | 1402.1 (197.1) | 4221.0 (657.7) | 7.33x [0.40x-140.13x] |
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
| `t1_std_lp` | 3 | 3 | **850.5x** [538.3x-1011.2x] | 0.01 | 6.17 | 0.00 | 6.13 | 0.003 | 0.048 | `OK` |
| `t1_std_lp_max` | 3 | 3 | **985.9x** [660.8x-1349.0x] | 0.01 | 6.16 | 0.00 | 6.11 | 0.003 | 0.047 | `OK` |
| `t1_std_mip` | 3 | 3 | **848.9x** [512.3x-1023.5x] | 0.01 | 7.09 | 0.00 | 7.04 | 0.003 | 0.049 | `OK` |
| `t1_mip_float_obj` | 3 | 3 | **957.4x** [803.1x-1140.9x] | 0.01 | 7.28 | 0.00 | 7.22 | 0.003 | 0.057 | `OK` |
| `t1_whiskas` | 6 | 5 | **550.5x** [402.3x-679.2x] | 0.01 | 6.19 | 0.01 | 6.12 | 0.006 | 0.069 | `OK` |
| `t1_furniture` | 2 | 3 | **283.1x** [81.6x-1029.8x] | 0.02 | 7.57 | 0.02 | 7.52 | 0.003 | 0.048 | `OK` |
| `t1_knapsack_12` | 12 | 3 | **98.5x** [48.9x-337.6x] | 0.11 | 8.58 | 0.10 | 8.51 | 0.008 | 0.080 | `OK` |
| `t1_infeasible_mip` | 2 | 1 | **1327.7x** [1018.1x-2048.9x] | 0.00 | 6.32 | 0.00 | 6.28 | 0.004 | 0.044 | `OK` |
| `t1_mad_g2_i4` | 26 | 34 | **104.8x** [68.7x-127.8x] | 0.08 | 9.03 | 0.05 | 8.82 | 0.030 | 0.199 | `OK` |
| `t1_mad_rand_g2_i4` | 26 | 34 | **64.2x** [39.7x-109.1x] | 0.49 | 34.22 | 0.46 | 33.98 | 0.029 | 0.235 | `OK` |
| `t2_mkp_30` | 30 | 6 | **10.0x** [5.2x-14.1x] | 2.39 | 28.20 | 2.37 | 28.01 | 0.019 | 0.163 | `OK` |
| `t2_mkp_50` | 50 | 8 | **4.8x** [2.4x-27.7x] | 5.10 | 16.27 | 5.08 | 16.04 | 0.028 | 0.237 | `OK` |
| `t2_cflp_36` | 36 | 11 | **53.7x** [21.7x-159.8x] | 0.18 | 9.31 | 0.16 | 9.14 | 0.018 | 0.170 | `OK` |
| `t2_cflp_49` | 49 | 13 | **31.8x** [18.2x-77.6x] | 0.42 | 10.62 | 0.37 | 10.39 | 0.030 | 0.206 | `OK` |
| `t2_gap_45` | 45 | 13 | **18.1x** [4.2x-66.5x] | 0.88 | 14.21 | 0.86 | 14.02 | 0.025 | 0.194 | `OK` |
| `t2_lotsizing_48` | 48 | 32 | **11.8x** [5.1x-28.9x] | 3.97 | 67.81 | 3.92 | 67.58 | 0.031 | 0.241 | `OK` |
| `t2_binpack_44` | 44 | 14 | **13.0x** [5.2x-24.0x] | 1.04 | 13.20 | 1.01 | 13.01 | 0.021 | 0.190 | `OK` |
| `t2_setcover_50` | 50 | 20 | **42.7x** [5.5x-122.1x] | 0.21 | 10.36 | 0.17 | 10.05 | 0.038 | 0.288 | `OK` |
| `t2_mad_g2_i8` | 34 | 38 | **57.6x** [50.6x-67.6x] | 0.16 | 9.29 | 0.13 | 9.01 | 0.032 | 0.273 | `OK` |
| `t2_mad_g3_i9` | 54 | 54 | **44.2x** [26.5x-56.7x] | 0.22 | 9.75 | 0.15 | 9.35 | 0.065 | 0.393 | `OK` |
| `t2_mad_g4_i12` | 84 | 72 | **31.5x** [29.1x-34.0x] | 0.36 | 11.25 | 0.29 | 10.65 | 0.070 | 0.583 | `OK` |
| `t2_mad_rand_g2_i8` | 34 | 38 | **9.5x** [3.6x-24.8x] | 3.05 | 46.46 | 3.00 | 46.19 | 0.041 | 0.295 | `OK` |
| `t2_mad_rand_g3_i9` | 54 | 54 | **6.8x** [1.3x-28.7x] | 16.74 | 162.53 | 16.65 | 162.11 | 0.058 | 0.427 | `OK` |
| `t3_mkp_200` | 200 | 8 | **4.3x** [3.1x-5.6x] | 23.14 | 113.30 | 23.05 | 112.71 | 0.084 | 0.591 | `OK` |
| `t3_cflp_300` | 300 | 34 | **32.6x** [7.6x-72.6x] | 6.24 | 244.19 | 6.11 | 243.29 | 0.107 | 0.889 | `OK` |
| `t3_lotsizing_504` | 504 | 336 | **2.5x** [1.5x-4.3x] | 79.57 | 152.06 | 79.34 | 150.24 | 0.208 | 1.821 | `OK` |
| `t3_sched_1000` | 1000 | 100 | **8.8x** [3.9x-14.6x] | 7.89 | 77.19 | 7.56 | 74.34 | 0.332 | 2.762 | `OK` |
| `t3_mad_g5_i20` | 145 | 95 | **29.7x** [23.4x-35.2x] | 0.58 | 16.85 | 0.44 | 15.83 | 0.140 | 1.024 | `OK` |
| `t3_mad_g6_i30` | 234 | 120 | **16.0x** [10.3x-22.9x] | 1.08 | 17.66 | 0.86 | 15.97 | 0.217 | 1.658 | `OK` |
| `t3_mad_g10_i100` | 1090 | 250 | **5.8x** [1.1x-12.2x] | 8.26 | 61.19 | 7.21 | 52.93 | 1.069 | 8.077 | `OK` |
| `t3_mad_g4_i1000` | 4036 | 1060 | **9.9x** [4.4x-23.8x] | 34.88 | 363.16 | 29.69 | 329.82 | 4.774 | 33.585 | `OK` |
<!-- END GENERATED:FULL_PIPELINE_TABLE -->

## 4. Scalar vs. `GOEXPERIMENT=simd` Build

Ratios are geometric means of per-trial `scalar / SIMD` solve times over the same instances, with 95% t-intervals on the log ratios. "Reachable" is a necessary condition only: the AVX2 `Dot64`/`Axpy64`/`Scale64` paths need a slice of length at least 32, which requires `n + m >= 32`.

<!-- BEGIN GENERATED:SIMD_SUMMARY -->
- **Negative controls** (`n + m < 32`, no AVX2 kernel can run): 4 of 8 have a 95% interval excluding 1. Observed shifts on these micro-models reflect binary code layout and run-to-run variance under `GOEXPERIMENT=simd`, not vector execution.
- **Instances where AVX2 can run**: 6 faster, 2 slower, 15 with no detectable effect, out of 23.
<!-- END GENERATED:SIMD_SUMMARY -->

<!-- BEGIN GENERATED:SIMD_EFFECT_TABLE -->
| Problem ID | `n + m` | AVX2 `Dot64`/`Axpy64` reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `t1_std_lp` | 6 | no (control) | identical source | 1.04x [0.96x-1.11x] | 0.003 | 0.003 | 11 |
| `t1_std_lp_max` | 6 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.92x [0.88x-0.97x] | 0.003 | 0.003 | 11 |
| `t1_std_mip` | 6 | no (control) | identical source | 1.04x [0.90x-1.21x] | 0.004 | 0.005 | 11 |
| `t1_mip_float_obj` | 6 | no (control) | identical source | 1.01x [0.99x-1.02x] | 0.004 | 0.004 | 11 |
| `t1_whiskas` | 11 | no (control) | identical source | 0.94x [0.86x-1.04x] | 0.005 | 0.006 | 11 |
| `t1_furniture` | 5 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.85x [0.74x-0.99x] | 0.016 | 0.019 | 11 |
| `t1_knapsack_12` | 15 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.83x [0.78x-0.88x] | 0.102 | 0.127 | 11 |
| `t1_infeasible_mip` | 3 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.77x [0.73x-0.82x] | 0.000 | 0.000 | 11 |
| `t1_mad_g2_i4` | 60 | possible | no detectable effect | 0.84x [0.58x-1.22x] | 0.046 | 0.065 | 11 |
| `t1_mad_rand_g2_i4` | 60 | possible | SIMD faster | 1.02x [1.00x-1.04x] | 0.455 | 0.468 | 11 |
| `t2_mkp_30` | 36 | possible | no detectable effect | 1.01x [0.99x-1.03x] | 2.367 | 2.316 | 11 |
| `t2_mkp_50` | 58 | possible | SIMD faster | 1.02x [1.00x-1.03x] | 5.075 | 4.948 | 11 |
| `t2_cflp_36` | 47 | possible | no detectable effect | 0.98x [0.95x-1.01x] | 0.155 | 0.151 | 11 |
| `t2_cflp_49` | 62 | possible | SIMD faster | 1.11x [1.03x-1.19x] | 0.369 | 0.318 | 11 |
| `t2_gap_45` | 58 | possible | no detectable effect | 0.99x [0.94x-1.05x] | 0.857 | 0.867 | 11 |
| `t2_lotsizing_48` | 80 | possible | no detectable effect | 1.00x [0.97x-1.03x] | 3.917 | 3.740 | 11 |
| `t2_binpack_44` | 58 | possible | SIMD slower | 0.91x [0.84x-0.98x] | 1.013 | 1.102 | 11 |
| `t2_setcover_50` | 70 | possible | no detectable effect | 1.06x [0.98x-1.13x] | 0.175 | 0.153 | 11 |
| `t2_mad_g2_i8` | 72 | possible | SIMD slower | 0.87x [0.81x-0.94x] | 0.131 | 0.150 | 11 |
| `t2_mad_g3_i9` | 108 | possible | SIMD faster | 1.13x [1.06x-1.21x] | 0.146 | 0.122 | 11 |
| `t2_mad_g4_i12` | 156 | possible | no detectable effect | 0.85x [0.66x-1.09x] | 0.287 | 0.295 | 11 |
| `t2_mad_rand_g2_i8` | 72 | possible | no detectable effect | 1.01x [0.99x-1.03x] | 3.002 | 2.953 | 11 |
| `t2_mad_rand_g3_i9` | 108 | possible | no detectable effect | 1.01x [1.00x-1.02x] | 16.653 | 16.558 | 11 |
| `t3_mkp_200` | 208 | possible | SIMD faster | 1.06x [1.02x-1.10x] | 23.052 | 21.106 | 5 |
| `t3_cflp_300` | 334 | possible | no detectable effect | 0.97x [0.84x-1.13x] | 6.114 | 5.970 | 5 |
| `t3_lotsizing_504` | 840 | possible | SIMD faster | 1.01x [1.00x-1.02x] | 79.343 | 78.605 | 5 |
| `t3_sched_1000` | 1100 | possible | no detectable effect | 0.99x [0.85x-1.16x] | 7.563 | 7.767 | 5 |
| `t3_mad_g5_i20` | 240 | possible | no detectable effect | 0.93x [0.85x-1.02x] | 0.438 | 0.476 | 5 |
| `t3_mad_g6_i30` | 354 | possible | no detectable effect | 1.01x [0.91x-1.12x] | 0.859 | 0.859 | 5 |
| `t3_mad_g10_i100` | 1340 | possible | no detectable effect | 1.00x [0.88x-1.13x] | 7.213 | 7.291 | 5 |
| `t3_mad_g4_i1000` | 5096 | possible | no detectable effect | 1.05x [0.96x-1.14x] | 29.689 | 30.069 | 5 |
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
| `t1_whiskas` | **0.01** (1 / 0) | 0.00 (1 / 0) | 0.01 (1) | 0.00 (1) | 0.003 | 0.52 | 0.52 |
| `t1_furniture` | **0.02** (1 / 0) | 0.01 (1 / 0) | 0.01 (1) | 0.01 (1) | 0.003 | 1075.00 | 1075.00 |
| `t1_knapsack_12` | **0.10** (1 / 8) | 0.12 (2 / 8) | 0.16 (18) | 0.25 (35) | 0.008 | 513.24 | 578.65 |
| `t1_infeasible_mip` | **0.00** (0 / 0) | 0.00 (0 / 0) | 0.00 (0) | 0.00 (0) | 0.001 | 0.00 | 1.50 |
| `t1_mad_g2_i4` | **0.05** (1 / 0) | 0.05 (1 / 0) | 0.07 (1) | 0.60 (4) | 0.092 | 2400.00 | 2400.00 |
| `t1_mad_rand_g2_i4` | **0.46** (2 / 0) | 0.57 (12 / 0) | 0.55 (12) | 0.79 (109) | 0.105 | 4601.00 | 4257.00 |
| `t2_mkp_30` | **2.37** (5 / 9) | 3.21 (40 / 9) | 1.17 (51) | 2.10 (61) | 0.030 | 1917.24 | 1966.92 |
| `t2_mkp_50` | **5.08** (1 / 4) | 14.88 (2 / 4) | 5.70 (118) | 5.36 (111) | 0.044 | 2620.01 | 2648.37 |
| `t2_cflp_36` | **0.16** (1 / 2) | 0.24 (3 / 2) | 0.18 (7) | 0.18 (7) | 0.027 | 801.17 | 781.97 |
| `t2_cflp_49` | **0.37** (1 / 10) | 0.67 (4 / 10) | 0.34 (9) | 0.32 (9) | 0.037 | 909.02 | 827.30 |
| `t2_gap_45` | **0.86** (1 / 9) | 0.41 (1 / 9) | 1.75 (41) | 2.10 (60) | 0.029 | 195.18 | 178.04 |
| `t2_lotsizing_48` | **3.92** (2 / 37) | 7.04 (25 / 37) | 3.20 (162) | 3.56 (199) | 0.060 | 2245.81 | 2052.34 |
| `t2_binpack_44` | **1.01** (2 / 6) | 1.67 (5 / 6) | 8.88 (772) | 28.77 (1941) | 0.027 | 30.32 | 29.30 |
| `t2_setcover_50` | **0.17** (1 / 6) | 0.40 (2 / 6) | 0.68 (6) | 0.65 (6) | 0.032 | 58.10 | 56.84 |
| `t2_mad_g2_i8` | **0.13** (1 / 0) | 0.88 (8 / 0) | 0.75 (8) | 0.75 (9) | 0.104 | 2400.00 | 2400.00 |
| `t2_mad_g3_i9` | **0.15** (1 / 0) | 0.14 (2 / 0) | 0.14 (2) | 2.79 (13) | 0.259 | 4800.00 | 4800.00 |
| `t2_mad_g4_i12` | **0.29** (1 / 0) | 3.35 (22 / 0) | 3.12 (22) | 5.29 (23) | 0.338 | 8000.00 | 8000.00 |
| `t2_mad_rand_g2_i8` | **3.00** (43 / 0) | 3.14 (112 / 0) | 3.01 (112) | 3.82 (45) | 0.160 | 5975.00 | 5894.00 |
| `t2_mad_rand_g3_i9` | **16.65** (196 / 0) | 32.15 (188 / 0) | 31.57 (188) | 82.77 (682) | 0.277 | 7720.00 | 6060.00 |
| `t3_mkp_200` | **23.05** (250 / 14) | 107.84 (1135 / 16) | 224.57 (5000, `NodeLimit`) | 203.66 (5000, `NodeLimit`) | 0.125 | 12906.80 | 12955.46 |
| `t3_cflp_300` | **6.11** (1 / 28) | 18.59 (54 / 34) | 9.00 (116) | 9.09 (118) | 0.165 | 2187.30 | 2081.53 |
| `t3_lotsizing_504` | **79.34** (2 / 206) | 117.54 (376 / 206) | 250.05 (2915, `TimeLimit`) | 250.08 (2982, `TimeLimit`) | 0.699 | 13120.44 | 10518.99 |
| `t3_sched_1000` | **7.56** (31 / 55) | 28.50 (87 / 53) | 250.08 (1732, `TimeLimit`) | 250.14 (1760, `TimeLimit`) | 0.243 | 46818.28 | 46971.09 |
| `t3_mad_g5_i20` | **0.44** (1 / 0) | 3.38 (17 / 0) | 2.78 (17) | 0.52 (1) | 0.660 | 12000.00 | 12000.00 |
| `t3_mad_g6_i30` | **0.86** (1 / 0) | 8.79 (58 / 0) | 8.11 (58) | 13.91 (74) | 1.535 | 16800.00 | 16800.00 |
| `t3_mad_g10_i100` | **7.21** (2 / 0) | 23.02 (25 / 0) | 19.02 (25) | 250.33 (161, `TimeLimit`) | 2.548 | 88000.00 | 88000.00 |
| `t3_mad_g4_i1000` | **29.69** (1 / 0) | 31.75 (2 / 0) | 30.43 (2) | 250.06 (9, `TimeLimit`) | 56.203 | 208000.00 | 208000.00 |
<!-- END GENERATED:FULL_CHECKPOINT_TABLE -->

## 6. Linear Sum Assignment (`goblin/assign` vs. `scipy.optimize.linear_sum_assignment`)

The 22-family synthetic Linear Sum Assignment corpus (`testdata/assign_corpus/manifest.json`; 11 randomized trials per family for Tiers 1-2 and 5 for Tier 3, 200 instances in total) compares pure-Go `assign.LinearSumFlat` against SciPy's C++ `rectangular_lsap` extension in warm state on bit-identical `float64` cost matrices, timing `linear_sum_assignment` without post-solve NumPy array gather overhead.

### 6.1 Aggregate LSAP Tier Summary

<!-- BEGIN GENERATED:ASSIGN_TIER_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `SciPy Solve / goblin` GeoMean [Clustered 95% CI] | Pooled Trial `SciPy Solve / goblin` | Equal-Family `SciPy Total / goblin` | `goblin` Solve Trial (Med) Sum (ms) | SciPy Solve Trial (Med) Sum (ms) | Per-Instance `SciPy Solve / goblin` Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Micro/Small (`N <= 32`) | 6 (66) | **1.46x** [1.17x-1.83x] | 1.46x | 4.38x | 0.213 (0.0186) | 0.299 (0.0278) | 1.49x [0.76x-2.87x] |
| Tier 2: Medium / Target p90 (`64 <= N <= 256`) | 9 (99) | **2.89x** [1.80x-4.64x] | 2.89x | 2.71x | 9.058 (0.817) | 31.432 (2.853) | 2.56x [0.89x-16.12x] |
| Tier 3: Large Tail (`500 <= N <= 2000`) | 7 (35) | **2.88x** [1.87x-4.45x] | 2.88x | 3.63x | 211.487 (41.644) | 908.709 (180.907) | 2.61x [1.49x-5.93x] |
| Square families ($m = n$) | 16 (146) | **2.69x** [1.96x-3.69x] | 2.62x | 3.59x | 216.231 (41.670) | 929.899 (181.888) | 2.24x [0.76x-16.12x] |
| Rectangular families ($m \neq n$, wide and tall) | 6 (54) | **1.76x** [1.23x-2.53x] | 1.64x | 2.91x | 4.527 (0.809) | 10.541 (1.900) | 1.85x [0.85x-2.65x] |
| Degenerate / structured (ties, rank-1, geometric, sparse) | 7 (65) | **2.21x** [1.10x-4.45x] | 2.33x | 2.67x | 34.793 (5.978) | 62.746 (10.535) | 1.78x [0.76x-16.12x] |
| **All 22 synthetic LSAP families** | 22 (200) | **2.40x** [1.87x-3.08x] | 2.31x | 3.39x | 220.758 (42.479) | 940.440 (183.787) | 2.03x [0.76x-16.12x] |
<!-- END GENERATED:ASSIGN_TIER_SUMMARY_TABLE -->

### 6.2 Full 22-Family LSAP Pipeline Comparison

<!-- BEGIN GENERATED:ASSIGN_PIPELINE_TABLE -->
| Problem ID | Shape ($m \times n$) | Family | Paired `SciPy Solve / goblin` | GoSolve Med (ms) | SciPySolve Med (ms) | GoTotal Med (ms) | SciPyTotal Med (ms) | Go Solve Mean $\pm$ SD (ms) | SciPy Solve Mean $\pm$ SD (ms) | Trial 0 Obj | Parity |
| :--- | :---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `a1_canon_4x4` | $4 \times 4$ | `canonical` | **2.00x** | 0.0004 | 0.0009 | 0.0005 | 0.0115 | $0.0005 \pm 0.0001$ | $0.0009 \pm 0.0001$ | 275.00 | `OK` |
| `a1_unif_10x10` | $10 \times 10$ | `uniform` | **1.45x** | 0.0016 | 0.0023 | 0.0018 | 0.0099 | $0.0016 \pm 0.0004$ | $0.0023 \pm 0.0005$ | 18107.93 | `OK` |
| `a1_ties_20x20` | $20 \times 20$ | `integer_ties` | **1.62x** | 0.0035 | 0.0058 | 0.0043 | 0.0145 | $0.0036 \pm 0.0010$ | $0.0058 \pm 0.0015$ | 4.00 | `OK` |
| `a1_wide_16x32` | $16 \times 32$ | `wide` | **1.15x** | 0.0034 | 0.0037 | 0.0044 | 0.0136 | $0.0032 \pm 0.0006$ | $0.0037 \pm 0.0007$ | 5044.66 | `OK` |
| `a1_tall_32x16` | $32 \times 16$ | `tall` | **1.16x** | 0.0035 | 0.0042 | 0.0056 | 0.0144 | $0.0037 \pm 0.0009$ | $0.0042 \pm 0.0008$ | 2840.65 | `OK` |
| `a1_sparse_24x24` | $24 \times 24$ | `sparse` | **1.56x** | 0.0062 | 0.0108 | 0.0110 | 0.0315 | $0.0068 \pm 0.0025$ | $0.0102 \pm 0.0019$ | 2261.00 | `OK` |
| `a2_unif_64x64` | $64 \times 64$ | `uniform` | **2.63x** | 0.0298 | 0.0699 | 0.0426 | 0.0956 | $0.0264 \pm 0.0066$ | $0.0680 \pm 0.0107$ | 16825.55 | `OK` |
| `a2_unif_100x100` | $100 \times 100$ | `uniform` | **3.14x** | 0.0542 | 0.170 | 0.0845 | 0.216 | $0.0532 \pm 0.0057$ | $0.168 \pm 0.0241$ | 15794.03 | `OK` |
| `a2_ties_100x100` | $100 \times 100$ | `integer_ties` | **1.97x** | 0.0476 | 0.0909 | 0.0860 | 0.137 | $0.0494 \pm 0.0151$ | $0.0956 \pm 0.0163$ | 1.00 | `OK` |
| `a2_geom_100x100` | $100 \times 100$ | `geometric` | **1.52x** | 0.139 | 0.213 | 0.155 | 0.247 | $0.154 \pm 0.0539$ | $0.226 \pm 0.0455$ | 610058.93 | `OK` |
| `a2_rank1_100x100` | $100 \times 100$ | `rank1` | **12.15x** | 0.0581 | 0.668 | 0.0767 | 0.741 | $0.0554 \pm 0.0093$ | $0.665 \pm 0.0191$ | 20173201.47 | `OK` |
| `a2_wide_80x200` | $80 \times 200$ | `wide` | **2.00x** | 0.0339 | 0.0668 | 0.0583 | 0.136 | $0.0340 \pm 0.0038$ | $0.0680 \pm 0.0075$ | 3410.92 | `OK` |
| `a2_tall_200x80` | $200 \times 80$ | `tall` | **1.86x** | 0.0393 | 0.0751 | 0.0740 | 0.145 | $0.0415 \pm 0.0071$ | $0.0764 \pm 0.0068$ | 4329.48 | `OK` |
| `a2_max_128x128` | $128 \times 128$ | `maximize` | **3.34x** | 0.0806 | 0.270 | 0.110 | 0.342 | $0.0822 \pm 0.0100$ | $0.275 \pm 0.0340$ | 1233885.41 | `OK` |
| `a2_unif_256x256` | $256 \times 256$ | `uniform` | **3.74x** | 0.334 | 1.229 | 0.436 | 1.619 | $0.328 \pm 0.0544$ | $1.216 \pm 0.120$ | 14858.73 | `OK` |
| `a3_unif_500x500` | $500 \times 500$ | `uniform` | **4.11x** | 1.228 | 5.056 | 1.641 | 7.617 | $1.253 \pm 0.148$ | $5.133 \pm 0.341$ | 16720.22 | `OK` |
| `a3_ties_500x500` | $500 \times 500$ | `integer_ties` | **1.71x** | 0.855 | 1.430 | 1.421 | 4.034 | $0.841 \pm 0.0434$ | $1.440 \pm 0.0516$ | 0.00 | `OK` |
| `a3_geom_500x500` | $500 \times 500$ | `geometric` | **1.64x** | 4.869 | 8.116 | 5.343 | 8.914 | $5.526 \pm 2.002$ | $8.904 \pm 2.594$ | 1396753.69 | `OK` |
| `a3_wide_250x1000` | $250 \times 1000$ | `wide` | **2.51x** | 0.331 | 0.794 | 0.686 | 3.603 | $0.324 \pm 0.0302$ | $0.812 \pm 0.0557$ | 2515.07 | `OK` |
| `a3_tall_1000x250` | $1000 \times 250$ | `tall` | **2.40x** | 0.398 | 0.956 | 0.801 | 3.737 | $0.400 \pm 0.0206$ | $0.961 \pm 0.0294$ | 2394.37 | `OK` |
| `a3_unif_1000x1000` | $1000 \times 1000$ | `uniform` | **4.91x** | 5.648 | 27.366 | 7.451 | 35.821 | $5.702 \pm 0.260$ | $28.040 \pm 2.286$ | 16203.23 | `OK` |
| `a3_unif_2000x2000` | $2000 \times 2000$ | `uniform` | **4.86x** | 28.315 | 137.189 | 35.982 | 178.013 | $28.251 \pm 3.912$ | $136.452 \pm 8.185$ | 16450.52 | `OK` |
<!-- END GENERATED:ASSIGN_PIPELINE_TABLE -->

### 6.3 LSAP Scalar vs. `GOEXPERIMENT=simd` (`AllAbsLE64`, `MinReducedSkip64`, `InitReducedRow64`, and `Min2ReducedRow64`)

<!-- BEGIN GENERATED:ASSIGN_SIMD_SUMMARY -->
- **Negative controls** (`max(rows, cols) < 32` with no `>= 8x8` tall transpose and either fused square `Minimize` non-sparse path or `rows * cols < 32`, so no AVX2 kernel runs): 1 of 3 have a 95% interval excluding 1.
- **Instances where AVX2 kernels run** (`max(rows, cols) >= 32`, tall `rows > cols` with `>= 8x8`, or fallback `AllAbsLE64`/`ValidateAndNegate64` at `rows * cols >= 32`): 18 faster, 0 slower, 1 with no detectable effect, out of 19.
<!-- END GENERATED:ASSIGN_SIMD_SUMMARY -->

<!-- BEGIN GENERATED:ASSIGN_SIMD_TABLE -->
| Problem ID | Shape ($m \times n$) | `max(m, n)` | AVX2 kernels reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | :---: | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `a1_canon_4x4` | $4 \times 4$ | 4 | no (control) | identical source | 0.80x [0.55x-1.18x] | 0.0004 | 0.0005 | 11 |
| `a1_unif_10x10` | $10 \times 10$ | 10 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.11x [1.07x-1.14x] | 0.0016 | 0.0014 | 11 |
| `a1_ties_20x20` | $20 \times 20$ | 20 | no (control) | identical source | 0.98x [0.94x-1.02x] | 0.0035 | 0.0035 | 11 |
| `a1_wide_16x32` | $16 \times 32$ | 32 | possible | SIMD faster | 1.09x [1.06x-1.12x] | 0.0034 | 0.0032 | 11 |
| `a1_tall_32x16` | $32 \times 16$ | 32 | possible | SIMD faster | 1.19x [1.11x-1.27x] | 0.0035 | 0.0030 | 11 |
| `a1_sparse_24x24` | $24 \times 24$ | 24 | possible | no detectable effect | 1.00x [0.95x-1.04x] | 0.0062 | 0.0065 | 11 |
| `a2_unif_64x64` | $64 \times 64$ | 64 | possible | SIMD faster | 1.27x [1.23x-1.32x] | 0.0298 | 0.0232 | 11 |
| `a2_unif_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.30x [1.20x-1.41x] | 0.0542 | 0.0412 | 11 |
| `a2_ties_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.81x [1.51x-2.16x] | 0.0476 | 0.0281 | 11 |
| `a2_geom_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.78x [1.57x-2.03x] | 0.139 | 0.0797 | 11 |
| `a2_rank1_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.23x [1.16x-1.30x] | 0.0581 | 0.0459 | 11 |
| `a2_wide_80x200` | $80 \times 200$ | 200 | possible | SIMD faster | 1.25x [1.20x-1.32x] | 0.0339 | 0.0281 | 11 |
| `a2_tall_200x80` | $200 \times 80$ | 200 | possible | SIMD faster | 1.30x [1.05x-1.61x] | 0.0393 | 0.0303 | 11 |
| `a2_max_128x128` | $128 \times 128$ | 128 | possible | SIMD faster | 1.40x [1.29x-1.51x] | 0.0806 | 0.0565 | 11 |
| `a2_unif_256x256` | $256 \times 256$ | 256 | possible | SIMD faster | 1.58x [1.49x-1.67x] | 0.334 | 0.194 | 11 |
| `a3_unif_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 1.64x [1.54x-1.75x] | 1.228 | 0.726 | 5 |
| `a3_ties_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.33x [2.15x-2.53x] | 0.855 | 0.348 | 5 |
| `a3_geom_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.44x [2.33x-2.55x] | 4.869 | 1.974 | 5 |
| `a3_wide_250x1000` | $250 \times 1000$ | 1000 | possible | SIMD faster | 1.68x [1.64x-1.72x] | 0.331 | 0.200 | 5 |
| `a3_tall_1000x250` | $1000 \times 250$ | 1000 | possible | SIMD faster | 1.47x [1.44x-1.51x] | 0.398 | 0.263 | 5 |
| `a3_unif_1000x1000` | $1000 \times 1000$ | 1000 | possible | SIMD faster | 1.48x [1.31x-1.67x] | 5.648 | 4.016 | 5 |
| `a3_unif_2000x2000` | $2000 \times 2000$ | 2000 | possible | SIMD faster | 1.43x [1.37x-1.50x] | 28.315 | 20.495 | 5 |
<!-- END GENERATED:ASSIGN_SIMD_TABLE -->

## 7. Production Binary Footprint and Linker Dead-Code Elimination

Standalone `CGO_ENABLED=0` binaries compiled across the four canonical `goblin/assign` and `goblin` build profiles (`bench/results/goblin_binary_size.json`), verifying that unreferenced `WithCertified`, `WithVIPRTrace`, `encoding/json`, and (in `goblin/assign`) `math/big` symbols are eliminated by the Go linker:

<!-- BEGIN GENERATED:BINARY_SIZE_TABLE -->
| Profile | Default Raw / Stripped (KiB) | `GOEXPERIMENT=simd` Raw / Stripped (KiB) | Stripped Delta vs. Default | `goblin` Text (KiB) | `math/big` Syms | `encoding/json` Syms | `VIPR` Syms | `Certif` Syms |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `assign` default (`LinearSum` + `SolveInto`) | 2822.8 / **1768.2** | 2858.1 / **1832.2** | baseline | 118.7 | `0` | `0` | `0` | `0` |
| `assign` certified (`+ assign.WithCertified(true)`) | 2942.9 / **1844.2** | 2980.7 / **1916.2** | +76.0 KiB (+4.3%) | 177.2 | `0` | `0` | `0` | `17` |
| `goblin` default (`Model.Solve`, `DefaultOptions`) | 5928.2 / **3784.2** | 5811.6 / **3804.2** | baseline | 1174.0 | `130` | `0` | `0` | `0` |
| `goblin` certified + VIPR (`+ WithCertified + WithVIPRTrace`) | 7487.9 / **4832.2** | 7334.0 / **4852.2** | +1048.0 KiB (+27.7%) | 1791.3 | `162` | `0` | `233` | `21` |
<!-- END GENERATED:BINARY_SIZE_TABLE -->

## 8. Combinatorial Group-Item Allocation (Automatic `Model.Solve` Dispatch vs. Pure Branch-and-Cut)

The 13-family combinatorial MAD corpus (`testdata/mad_corpus/manifest.json`; 131 randomized trials across the `pmad_base_g10_i2` base instance with exact Trial-0 optimum `24137`, 8 PMAD families across $G \in \{6, 10, 20\}$, $I \in \{4..12\}$, and $\lambda \in \{0.25, 1.0\}$, plus 4 random-weight controls) evaluates default `Model.Solve` (automatic algebraic MAD detection routed to `internal/mad`, alongside internal `StrategyDP` and `StrategyBruteForce` breakdowns when DFS states are at most `250,000`) against 250 ms-capped pure Branch-and-Cut (`WithCombinatorialSearch(false)` on `BackendGo`, in-process `BackendCBC`, and Python `PuLP + CBC` subprocess execution) with `1e-9` combinatorial parity and `[BestBound, Incumbent]` containment.

### 8.1 Aggregate Combinatorial MAD Summary

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Auto Trial (Med) Sum (ms) | DP Trial (Med) Sum (ms) | DFS Trial (Med) Sum (ms) | MILP Go Trial (Med) Sum (ms) [Opt] | In-Process CBC Trial (Med) Sum (ms) [Opt] | Python PuLP+CBC Trial (Med) Sum (ms) [Opt] | Equal-Family `MILP Go / Auto` [95% CI] | Equal-Family `CBC / Auto` [95% CI] | Equal-Family `Python / Auto` [95% CI] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| PMAD base (`G = 10, I = 2`) | 1 (11) | 0.364 (0.0329) | 0.0997 (0.0090) | 0.979 (0.0881) | 909.4 (16.3) [8/11] | 712.0 (63.5) [11/11] | 1584.0 (178.7) [11/11] | **843.0x** | **1777.7x** | **3589.4x** |
| PMAD small & medium (`I <= 10`) | 6 (66) | 97.173 (8.816) | 94.720 (8.609) | 385.996 (35.017) [2/6] | 15630.6 (1500.8) [9/66] | 12690.4 (1162.7) [27/66] | 15898.1 (1443.4) [23/66] | **434.6x** [79.3x-2380.2x] | **311.8x** [83.5x-1163.6x] | **437.4x** [90.8x-2107.8x] |
| PMAD large (`I = 12`) | 2 (10) | 299.641 (60.027) | 297.345 (59.501) | skip (>250k) | 2501.7 (500.3) [0/10] | 2542.5 (507.8) [0/10] | 2758.8 (551.1) [0/10] | **8.9x** [0.1x-1040.4x] | **9.1x** [0.1x-918.9x] | **9.9x** [0.1x-726.7x] |
| Random-weight MAD controls (`I <= 12`) | 4 (44) | 4.843 (0.440) | 4.157 (0.381) | 291.119 (26.266) | 2193.5 (255.4) [39/44] | 3851.7 (371.0) [35/44] | 5083.3 (513.2) [34/44] | **126.5x** [24.3x-658.5x] | **632.7x** [306.8x-1304.6x] | **1247.7x** [538.6x-2890.2x] |
| **All 13 combinatorial MAD families** | 13 (131) | 402.021 (69.316) | 396.322 (68.500) | 678.094 (61.371) [7/13] | 21235.3 (2272.9) [56/131] | 19796.5 (2105.0) [73/131] | 25324.2 (2686.4) [68/131] | **172.1x** [55.4x-534.4x] | **257.2x** [87.4x-757.4x] | **396.1x** [115.7x-1356.2x] |
<!-- END GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->

### 8.2 Full 13-Family Combinatorial MAD Pipeline Comparison

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
| Problem ID | $G \times I \times T$ | $\lambda$ | Auto Strategy | Auto Med (ms) | DP Med (ms) | DFS Med (ms) | MILP Go 250 ms | In-Process CBC 250 ms | Python PuLP+CBC 250 ms | Trial 0 Obj | Parity |
| :--- | :---: | ---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `pmad_base_g10_i2` | $10 \times 2 \times 6$ | 1.00 | `DP` | 0.0329 | 0.0090 | 0.0881 | 16.30 (8/11 opt) | 63.51 (`Optimal`) | 178.72 (`Optimal`) | 24137.0 | `OK` |
| `pmad_g6_i6_lam025` | $6 \times 6 \times 6$ | 0.25 | `DP` | 0.110 | 0.0878 | 26.473 | 250.03 (5/11 opt) | 100.01 (`Optimal`) | 172.54 (`Optimal`) | 13259.5 | `OK` |
| `pmad_g6_i10_lam10` | $6 \times 10 \times 6$ | 1.00 | `DP` | 2.772 | 2.817 | skip (>250k) | 250.08 (`TimeLimit`) | 251.68 (1/11 opt) | 273.80 (`TimeLimit`) | 14018.0 | `OK` |
| `pmad_g6_i12_lam025` | $6 \times 12 \times 6$ | 0.25 | `DP` | 19.315 | 19.100 | skip (>250k) | 250.15 (`TimeLimit`) | 251.57 (`TimeLimit`) | 265.09 (`TimeLimit`) | 9787.0 | `OK` |
| `pmad_g10_i4_lam025` | $10 \times 4 \times 6$ | 0.25 | `DP` | 0.0598 | 0.0330 | 8.543 | 250.04 (4/11 opt) | 52.31 (`Optimal`) | 145.73 (`Optimal`) | 23954.0 | `OK` |
| `pmad_g10_i8_lam10` | $10 \times 8 \times 6$ | 1.00 | `DP` | 0.757 | 0.716 | skip (>250k) | 250.14 (`TimeLimit`) | 252.85 (3/11 opt) | 282.55 (`TimeLimit`) | 21928.0 | `OK` |
| `pmad_g10_i10_lam025` | $10 \times 10 \times 6$ | 0.25 | `DP` | 4.817 | 4.696 | skip (>250k) | 250.26 (`TimeLimit`) | 252.10 (1/11 opt) | 283.19 (1/11 opt) | 22570.0 | `OK` |
| `pmad_g20_i6_lam10` | $20 \times 6 \times 6$ | 1.00 | `DP` | 0.301 | 0.259 | skip (>250k) | 250.27 (`TimeLimit`) | 253.80 (`TimeLimit`) | 285.62 (`TimeLimit`) | 43530.0 | `OK` |
| `pmad_g20_i12_lam10` | $20 \times 12 \times 6$ | 1.00 | `DP` | 40.712 | 40.401 | skip (>250k) | 250.20 (`TimeLimit`) | 256.21 (`TimeLimit`) | 286.02 (`TimeLimit`) | 38256.0 | `OK` |
| `mad_comb_rand_g2_i4` | $2 \times 4 \times 6$ | 0.00 | `BruteForce` | 0.0133 | 0.0033 | 0.0022 | 0.51 (`Optimal`) | 10.81 (`Optimal`) | 32.77 (`Optimal`) | 4601.0 | `OK` |
| `mad_comb_rand_g2_i8` | $2 \times 8 \times 6$ | 0.00 | `BruteForce` | 0.0337 | 0.0306 | 0.0185 | 2.96 (`Optimal`) | 12.33 (`Optimal`) | 44.26 (`Optimal`) | 5975.0 | `OK` |
| `mad_comb_rand_g3_i9` | $3 \times 9 \times 6$ | 0.00 | `DP` | 0.0637 | 0.0439 | 0.244 | 16.84 (`Optimal`) | 96.91 (`Optimal`) | 172.58 (`Optimal`) | 7720.0 | `OK` |
| `mad_comb_rand_g4_i12` | $4 \times 12 \times 6$ | 0.00 | `DP` | 0.330 | 0.303 | 26.001 | 235.11 (6/11 opt) | 250.91 (2/11 opt) | 263.59 (1/11 opt) | 7905.0 | `OK` |
<!-- END GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
