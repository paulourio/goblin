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
- **Unified telemetry source**: fingerprint `78aba1aa1cfe1973` (working tree on top of commit `6346bc005df49868257e80ecd870c75e0a94d55e`), Go toolchains default `go1.27.3-X:nodwarf5` and SIMD `go1.27.3-X:simd`, Linux kernel `6.18.64-gentoo-r1-x86_64`; the documentation gate rejects any telemetry file whose commit, fingerprint, toolchain SIMD mode, or kernel differs.
- **CPU affinity**: goblin `12`; Python + CBC `12`; Python + SciPy `12`.
- **Python MILP reference**: PuLP `4.2.0`, `CBC devel (git:c1c171ec)` (`cbc`, SHA-256 `0be2af228dd0056d`, `ratioGap=1e-6`, `allowableGap=1e-6`).
- **Python LSAP reference**: SciPy `1.18.1` (`scipy.optimize.linear_sum_assignment`, C++ `rectangular_lsap`), NumPy `2.5.4`.
- **CBC subprocess spawn floor**: 7.69 ms median on a 1-variable MILP and 6.66 ms median on a 1-variable LP (measured separately for provenance; summary tables report unadjusted wall times and paired ratios without floor subtraction).
- **goblin `WithCBC()` backend**: COIN-OR CBC/CLP `devel` (commit `c1c171ec`, vendored in `third_party/Cbc` and built with `-O3 -DNDEBUG`), linked in-process through `cgo` when built with `-tags cbc` (`gb.WithCBC()`). Both Python `PuLP + CBC` and in-process `BackendCBC` run the same `c1c171ec` solver stack at matching `1e-6` relative and absolute MIP gap tolerances; untouched default settings map `MaxCutPasses` to `passC = 30` on `BackendCBC`, neither backend caps nodes by default, and both honor explicit `WithMaxNodes` and `WithMaxCutPasses` overrides.
<!-- END GENERATED:PROVENANCE -->

## 2. Aggregate Workload Tier Summary

Tier 1 micro-models are dominated by Python subprocess spawn overhead, and the planted-gap MAD family is constructed so that root heuristics close the gap without branching; the bold row isolates solver-dominated Tier 2 and Tier 3 non-planted MILPs across paired trial instances.

<!-- BEGIN GENERATED:TIER_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `Py / Go` GeoMean [Clustered 95% CI] | Pooled Trial `Py / Go` | Equal-Family `Go / CBC` | `Go` Trial (Med) Sum (ms) | `CBC` Trial (Med) Sum (ms) | `Py` Trial (Med) Sum (ms) | Per-Instance `Py / Go` Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Canonical micro-models (`N <= 26`, spawn-dominated) | 10 (110) | **405.98x** [180.95x-910.89x] | 405.98x | 0.05x | 9.0 (0.8) | 150.0 (14.2) | 1179.2 (110.5) | 558.24x [40.60x-2852.97x] |
| Tier 2: Target p90 MILPs (`30 <= N <= 84`) | 13 (143) | **20.06x** [12.09x-33.26x] | 20.06x | 0.18x | 554.2 (37.1) | 1745.7 (153.8) | 4499.0 (435.9) | 24.49x [1.35x-161.26x] |
| Tier 3: Large tail MILPs (`145 <= N <= 4036`) | 8 (40) | **9.80x** [4.57x-21.01x] | 9.80x | 0.27x | 893.9 (166.1) | 2506.2 (509.5) | 6361.3 (1101.0) | 9.54x [1.08x-64.36x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **12.75x** [7.47x-21.78x] | 14.11x | 0.21x | 1122.8 (155.4) | 2931.7 (380.1) | 6977.9 (1015.8) | 13.23x [1.35x-161.26x] |
| Tier 3 non-MAD MILPs | 4 (20) | **7.39x** [1.29x-42.42x] | 7.39x | 0.30x | 577.6 (119.1) | 1246.0 (231.3) | 2860.8 (614.5) | 5.31x [1.42x-64.36x] |
| Planted-gap MAD family (zero root LP gap by design) | 8 (64) | **27.55x** [11.80x-64.34x] | 36.52x | 0.17x | 326.2 (47.8) | 1332.6 (284.4) | 3998.1 (531.5) | 38.41x [1.08x-174.76x] |
| Random-weight MAD (negative controls) | 3 (33) | **16.14x** [0.80x-327.00x] | 16.14x | 0.19x | 324.7 (22.5) | 984.4 (96.7) | 2295.8 (254.2) | 15.61x [1.35x-108.61x] |
| All non-planted families (Tiers 1-3) | 23 (229) | **51.77x** [21.42x-125.10x] | 63.48x | 0.12x | 1130.9 (156.1) | 3069.2 (393.2) | 8041.3 (1115.9) | 51.40x [1.35x-2852.97x] |
| All 31 synthetic corpus families | 31 (293) | **43.99x** [22.43x-86.28x] | 56.26x | 0.13x | 1457.2 (203.9) | 4401.9 (677.6) | 12039.4 (1647.4) | 41.12x [1.08x-2852.97x] |
<!-- END GENERATED:TIER_SUMMARY_TABLE -->

### 2.1 Pure-Go vs. In-Process C++ CBC Aggregate Summary

Comparing `BackendGo` directly against in-process `BackendCBC` removes Python MPS formatting and subprocess spawn overhead across the same five workload subsets:

<!-- BEGIN GENERATED:CBC_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `BackendCBC / BackendGo` Total [Clustered 95% CI] | Equal-Family `BackendCBC / BackendGo` Solve [Clustered 95% CI] | `BackendGo` Trial (Med) Sum (ms) | `BackendCBC` Trial (Med) Sum (ms) | Per-Instance `CBC / Go` Total Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Micro-models (`N <= 26`) | 10 (110) | **20.29x** [8.24x-49.93x] | **39.82x** [12.55x-126.38x] | 9.0 (0.8) | 150.0 (14.2) | 17.04x [1.71x-137.92x] |
| Tier 2: Medium MILPs (`30 <= N <= 84`) | 13 (143) | **5.64x** [4.08x-7.81x] | **6.33x** [4.34x-9.25x] | 554.2 (37.1) | 1745.7 (153.8) | 5.76x [0.58x-45.25x] |
| Tier 3: Large MILPs (`145 <= N <= 4036`) | 8 (40) | **3.68x** [2.03x-6.67x] | **4.07x** [2.18x-7.61x] | 893.9 (166.1) | 2506.2 (509.5) | 3.63x [0.39x-14.22x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **4.69x** [3.15x-7.00x] | **4.93x** [3.20x-7.59x] | 1122.8 (155.4) | 2931.7 (380.1) | 5.27x [0.58x-45.25x] |
| All 31 synthetic families | 31 (293) | **7.64x** [5.10x-11.43x] | **10.23x** [6.08x-17.21x] | 1457.2 (203.9) | 4401.9 (677.6) | 6.91x [0.39x-137.92x] |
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
| `t1_std_lp` | 3 | 3 | **707.3x** [443.2x-1064.9x] | 0.01 | 8.38 | 0.01 | 8.31 | 0.006 | 0.078 | `OK` |
| `t1_std_lp_max` | 3 | 3 | **732.4x** [481.0x-1336.5x] | 0.01 | 7.38 | 0.00 | 7.31 | 0.006 | 0.071 | `OK` |
| `t1_std_mip` | 3 | 3 | **638.0x** [461.8x-858.0x] | 0.01 | 7.89 | 0.01 | 7.83 | 0.006 | 0.063 | `OK` |
| `t1_mip_float_obj` | 3 | 3 | **1040.6x** [787.8x-1220.8x] | 0.01 | 9.39 | 0.00 | 9.31 | 0.004 | 0.077 | `OK` |
| `t1_whiskas` | 6 | 5 | **574.7x** [451.2x-754.3x] | 0.01 | 6.82 | 0.01 | 6.73 | 0.006 | 0.091 | `OK` |
| `t1_furniture` | 2 | 3 | **291.4x** [84.0x-1135.4x] | 0.02 | 8.33 | 0.02 | 8.25 | 0.004 | 0.062 | `OK` |
| `t1_knapsack_12` | 12 | 3 | **101.9x** [51.4x-268.3x] | 0.12 | 10.08 | 0.11 | 9.99 | 0.009 | 0.102 | `OK` |
| `t1_infeasible_mip` | 2 | 1 | **2327.4x** [1440.8x-2853.0x] | 0.00 | 6.73 | 0.00 | 6.68 | 0.002 | 0.057 | `OK` |
| `t1_mad_g2_i4` | 26 | 34 | **138.2x** [69.3x-174.8x] | 0.07 | 10.40 | 0.04 | 10.17 | 0.027 | 0.235 | `OK` |
| `t1_mad_rand_g2_i4` | 26 | 34 | **64.4x** [40.6x-108.6x] | 0.50 | 35.10 | 0.47 | 34.86 | 0.029 | 0.244 | `OK` |
| `t2_mkp_30` | 30 | 6 | **9.9x** [5.1x-15.1x] | 2.63 | 28.62 | 2.61 | 28.44 | 0.020 | 0.180 | `OK` |
| `t2_mkp_50` | 50 | 8 | **5.3x** [2.6x-32.2x] | 5.26 | 18.23 | 5.23 | 17.95 | 0.033 | 0.271 | `OK` |
| `t2_cflp_36` | 36 | 11 | **55.2x** [23.3x-161.3x] | 0.18 | 10.15 | 0.15 | 9.96 | 0.020 | 0.185 | `OK` |
| `t2_cflp_49` | 49 | 13 | **31.7x** [12.5x-91.0x] | 0.41 | 11.21 | 0.38 | 10.97 | 0.030 | 0.223 | `OK` |
| `t2_gap_45` | 45 | 13 | **20.0x** [4.5x-65.9x] | 0.89 | 16.68 | 0.86 | 16.44 | 0.026 | 0.215 | `OK` |
| `t2_lotsizing_48` | 48 | 32 | **11.9x** [5.0x-32.9x] | 3.65 | 70.13 | 3.61 | 69.89 | 0.034 | 0.254 | `OK` |
| `t2_binpack_44` | 44 | 14 | **14.3x** [5.8x-28.3x] | 1.05 | 14.77 | 1.03 | 14.56 | 0.024 | 0.216 | `OK` |
| `t2_setcover_50` | 50 | 20 | **49.7x** [4.5x-131.9x] | 0.19 | 12.49 | 0.15 | 12.17 | 0.038 | 0.324 | `OK` |
| `t2_mad_g2_i8` | 34 | 38 | **58.7x** [53.7x-66.3x] | 0.18 | 10.35 | 0.13 | 10.03 | 0.044 | 0.310 | `OK` |
| `t2_mad_g3_i9` | 54 | 54 | **40.0x** [28.2x-60.3x] | 0.27 | 10.75 | 0.16 | 10.30 | 0.099 | 0.437 | `OK` |
| `t2_mad_g4_i12` | 84 | 72 | **35.8x** [31.9x-40.8x] | 0.38 | 13.43 | 0.29 | 12.73 | 0.080 | 0.649 | `OK` |
| `t2_mad_rand_g2_i8` | 34 | 38 | **9.6x** [3.5x-27.2x] | 3.07 | 47.96 | 3.03 | 47.65 | 0.043 | 0.305 | `OK` |
| `t2_mad_rand_g3_i9` | 54 | 54 | **6.8x** [1.4x-28.2x] | 18.91 | 171.11 | 18.84 | 170.65 | 0.070 | 0.440 | `OK` |
| `t3_mkp_200` | 200 | 8 | **4.3x** [3.3x-5.6x] | 24.03 | 118.11 | 23.87 | 117.48 | 0.098 | 0.637 | `OK` |
| `t3_cflp_300` | 300 | 34 | **31.3x** [7.4x-64.4x] | 6.55 | 253.05 | 6.44 | 252.11 | 0.115 | 0.929 | `OK` |
| `t3_lotsizing_504` | 504 | 336 | **2.5x** [1.4x-4.5x] | 79.99 | 161.29 | 79.75 | 159.38 | 0.252 | 1.927 | `OK` |
| `t3_sched_1000` | 1000 | 100 | **9.0x** [4.1x-14.6x] | 8.57 | 82.04 | 8.02 | 79.05 | 0.326 | 2.817 | `OK` |
| `t3_mad_g5_i20` | 145 | 95 | **31.7x** [23.8x-38.6x] | 0.58 | 18.75 | 0.44 | 17.63 | 0.131 | 1.069 | `OK` |
| `t3_mad_g6_i30` | 234 | 120 | **15.5x** [10.6x-23.1x] | 1.21 | 19.79 | 0.83 | 18.02 | 0.371 | 1.804 | `OK` |
| `t3_mad_g10_i100` | 1090 | 250 | **5.7x** [1.1x-14.6x] | 9.29 | 62.57 | 7.76 | 54.82 | 1.274 | 8.511 | `OK` |
| `t3_mad_g4_i1000` | 4036 | 1060 | **10.2x** [4.4x-24.5x] | 35.85 | 385.44 | 30.68 | 349.07 | 4.755 | 36.369 | `OK` |
<!-- END GENERATED:FULL_PIPELINE_TABLE -->

## 4. Scalar vs. `GOEXPERIMENT=simd` Build

Ratios are geometric means of per-trial `scalar / SIMD` solve times over the same instances, with 95% t-intervals on the log ratios. "Reachable" is a necessary condition only: the AVX2 `Dot64`/`Axpy64`/`Scale64` paths need a slice of length at least 32, which requires `n + m >= 32`.

<!-- BEGIN GENERATED:SIMD_SUMMARY -->
- **Negative controls** (`n + m < 32`, no AVX2 kernel can run): 4 of 8 have a 95% interval excluding 1. Observed shifts on these micro-models reflect binary code layout and run-to-run variance under `GOEXPERIMENT=simd`, not vector execution.
- **Instances where AVX2 can run**: 5 faster, 1 slower, 17 with no detectable effect, out of 23.
<!-- END GENERATED:SIMD_SUMMARY -->

<!-- BEGIN GENERATED:SIMD_EFFECT_TABLE -->
| Problem ID | `n + m` | AVX2 `Dot64`/`Axpy64` reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `t1_std_lp` | 6 | no (control) | identical source | 1.27x [0.96x-1.69x] | 0.005 | 0.004 | 11 |
| `t1_std_lp_max` | 6 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.26x [1.07x-1.48x] | 0.004 | 0.003 | 11 |
| `t1_std_mip` | 6 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.26x [1.13x-1.39x] | 0.006 | 0.005 | 11 |
| `t1_mip_float_obj` | 6 | no (control) | identical source | 1.07x [0.98x-1.17x] | 0.004 | 0.004 | 11 |
| `t1_whiskas` | 11 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.03x [1.01x-1.05x] | 0.005 | 0.006 | 11 |
| `t1_furniture` | 5 | no (control) | identical source | 1.03x [0.96x-1.11x] | 0.017 | 0.017 | 11 |
| `t1_knapsack_12` | 15 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.05x [1.02x-1.07x] | 0.108 | 0.103 | 11 |
| `t1_infeasible_mip` | 3 | no (control) | identical source | 1.04x [1.00x-1.07x] | 0.000 | 0.000 | 11 |
| `t1_mad_g2_i4` | 60 | possible | SIMD slower | 0.93x [0.86x-1.00x] | 0.044 | 0.047 | 11 |
| `t1_mad_rand_g2_i4` | 60 | possible | SIMD faster | 1.04x [1.02x-1.05x] | 0.473 | 0.459 | 11 |
| `t2_mkp_30` | 36 | possible | no detectable effect | 1.05x [1.00x-1.10x] | 2.613 | 2.371 | 11 |
| `t2_mkp_50` | 58 | possible | no detectable effect | 1.00x [0.99x-1.02x] | 5.229 | 5.137 | 11 |
| `t2_cflp_36` | 47 | possible | no detectable effect | 1.02x [1.00x-1.04x] | 0.155 | 0.160 | 11 |
| `t2_cflp_49` | 62 | possible | no detectable effect | 1.02x [0.82x-1.27x] | 0.379 | 0.358 | 11 |
| `t2_gap_45` | 58 | possible | no detectable effect | 0.98x [0.88x-1.09x] | 0.861 | 0.872 | 11 |
| `t2_lotsizing_48` | 80 | possible | no detectable effect | 1.02x [0.98x-1.06x] | 3.615 | 3.568 | 11 |
| `t2_binpack_44` | 58 | possible | no detectable effect | 0.98x [0.94x-1.02x] | 1.027 | 1.006 | 11 |
| `t2_setcover_50` | 70 | possible | no detectable effect | 0.96x [0.83x-1.12x] | 0.152 | 0.198 | 11 |
| `t2_mad_g2_i8` | 72 | possible | SIMD faster | 1.06x [1.03x-1.09x] | 0.134 | 0.131 | 11 |
| `t2_mad_g3_i9` | 108 | possible | no detectable effect | 1.14x [0.95x-1.38x] | 0.159 | 0.127 | 11 |
| `t2_mad_g4_i12` | 156 | possible | no detectable effect | 0.99x [0.96x-1.02x] | 0.293 | 0.297 | 11 |
| `t2_mad_rand_g2_i8` | 72 | possible | no detectable effect | 0.98x [0.92x-1.04x] | 3.033 | 3.739 | 11 |
| `t2_mad_rand_g3_i9` | 108 | possible | SIMD faster | 1.02x [1.00x-1.05x] | 18.842 | 17.200 | 11 |
| `t3_mkp_200` | 208 | possible | no detectable effect | 1.08x [0.99x-1.17x] | 23.873 | 21.772 | 5 |
| `t3_cflp_300` | 334 | possible | no detectable effect | 1.05x [0.94x-1.17x] | 6.438 | 6.195 | 5 |
| `t3_lotsizing_504` | 840 | possible | no detectable effect | 1.02x [0.99x-1.06x] | 79.752 | 80.372 | 5 |
| `t3_sched_1000` | 1100 | possible | no detectable effect | 0.98x [0.88x-1.09x] | 8.022 | 7.592 | 5 |
| `t3_mad_g5_i20` | 240 | possible | no detectable effect | 1.02x [0.97x-1.07x] | 0.437 | 0.435 | 5 |
| `t3_mad_g6_i30` | 354 | possible | SIMD faster | 1.08x [1.01x-1.15x] | 0.828 | 0.810 | 5 |
| `t3_mad_g10_i100` | 1340 | possible | no detectable effect | 0.98x [0.89x-1.08x] | 7.763 | 7.703 | 5 |
| `t3_mad_g4_i1000` | 5096 | possible | SIMD faster | 1.09x [1.06x-1.13x] | 30.678 | 27.540 | 5 |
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
| `t1_std_lp` | **0.01** (1 / 0) | 0.00 (1 / 0) | 0.00 (1) | 0.00 (1) | 0.002 | 54.00 | 54.00 |
| `t1_std_lp_max` | **0.00** (1 / 0) | 0.00 (1 / 0) | 0.00 (1) | 0.00 (1) | 0.002 | 80.00 | 80.00 |
| `t1_std_mip` | **0.01** (1 / 0) | 0.01 (1 / 0) | 0.01 (1) | 0.01 (3) | 0.002 | 64.00 | 58.00 |
| `t1_mip_float_obj` | **0.00** (1 / 0) | 0.00 (1 / 0) | 0.00 (1) | 0.01 (3) | 0.002 | 64.95 | 58.90 |
| `t1_whiskas` | **0.01** (1 / 0) | 0.01 (1 / 0) | 0.01 (1) | 0.00 (1) | 0.004 | 0.52 | 0.52 |
| `t1_furniture` | **0.02** (1 / 0) | 0.01 (1 / 0) | 0.01 (1) | 0.01 (1) | 0.003 | 1075.00 | 1075.00 |
| `t1_knapsack_12` | **0.11** (1 / 8) | 0.12 (2 / 8) | 0.16 (18) | 0.25 (35) | 0.009 | 513.24 | 578.65 |
| `t1_infeasible_mip` | **0.00** (0 / 0) | 0.00 (0 / 0) | 0.00 (0) | 0.00 (0) | 0.001 | 0.00 | 1.50 |
| `t1_mad_g2_i4` | **0.04** (1 / 0) | 0.04 (1 / 0) | 0.05 (1) | 0.67 (4) | 0.095 | 2400.00 | 2400.00 |
| `t1_mad_rand_g2_i4` | **0.47** (2 / 0) | 0.61 (12 / 0) | 0.57 (12) | 0.85 (109) | 0.109 | 4601.00 | 4257.00 |
| `t2_mkp_30` | **2.61** (5 / 9) | 3.29 (40 / 9) | 1.21 (51) | 1.12 (61) | 0.029 | 1917.24 | 1966.92 |
| `t2_mkp_50` | **5.23** (1 / 4) | 15.19 (2 / 4) | 5.83 (118) | 5.38 (111) | 0.048 | 2620.01 | 2648.37 |
| `t2_cflp_36` | **0.15** (1 / 2) | 0.24 (3 / 2) | 0.18 (7) | 0.19 (7) | 0.027 | 801.17 | 781.97 |
| `t2_cflp_49` | **0.38** (1 / 10) | 0.65 (4 / 10) | 0.34 (9) | 0.31 (9) | 0.039 | 909.02 | 827.30 |
| `t2_gap_45` | **0.86** (1 / 9) | 0.46 (1 / 9) | 1.81 (41) | 2.12 (60) | 0.029 | 195.18 | 178.04 |
| `t2_lotsizing_48` | **3.61** (2 / 37) | 7.33 (25 / 37) | 3.37 (162) | 3.73 (199) | 0.061 | 2245.81 | 2052.34 |
| `t2_binpack_44` | **1.03** (2 / 6) | 1.50 (5 / 6) | 9.32 (772) | 30.10 (1941) | 0.029 | 30.32 | 29.30 |
| `t2_setcover_50` | **0.15** (1 / 6) | 0.38 (2 / 6) | 0.69 (6) | 0.66 (6) | 0.032 | 58.10 | 56.84 |
| `t2_mad_g2_i8` | **0.13** (1 / 0) | 1.00 (8 / 0) | 0.83 (8) | 0.78 (9) | 0.108 | 2400.00 | 2400.00 |
| `t2_mad_g3_i9` | **0.16** (1 / 0) | 0.12 (2 / 0) | 0.13 (2) | 2.79 (13) | 0.251 | 4800.00 | 4800.00 |
| `t2_mad_g4_i12` | **0.29** (1 / 0) | 3.57 (22 / 0) | 3.28 (22) | 5.47 (23) | 0.365 | 8000.00 | 8000.00 |
| `t2_mad_rand_g2_i8` | **3.03** (43 / 0) | 3.12 (112 / 0) | 3.08 (112) | 4.59 (45) | 0.168 | 5975.00 | 5894.00 |
| `t2_mad_rand_g3_i9` | **18.84** (196 / 0) | 35.70 (188 / 0) | 32.85 (188) | 86.76 (682) | 0.297 | 7720.00 | 6060.00 |
| `t3_mkp_200` | **23.87** (250 / 14) | 112.81 (1135 / 16) | 231.31 (5000, `NodeLimit`) | 210.50 (5000, `NodeLimit`) | 0.134 | 12906.80 | 12955.46 |
| `t3_cflp_300` | **6.44** (1 / 28) | 19.48 (54 / 34) | 9.29 (116) | 9.47 (118) | 0.175 | 2187.30 | 2081.53 |
| `t3_lotsizing_504` | **79.75** (2 / 206) | 121.93 (376 / 206) | 250.09 (2788, `TimeLimit`) | 250.02 (2885, `TimeLimit`) | 0.743 | 13120.44 | 10518.99 |
| `t3_sched_1000` | **8.02** (31 / 55) | 28.73 (87 / 53) | 250.08 (1662, `TimeLimit`) | 250.11 (1735, `TimeLimit`) | 0.229 | 46818.28 | 46971.09 |
| `t3_mad_g5_i20` | **0.44** (1 / 0) | 3.26 (17 / 0) | 2.94 (17) | 0.55 (1) | 0.678 | 12000.00 | 12000.00 |
| `t3_mad_g6_i30` | **0.83** (1 / 0) | 9.55 (58 / 0) | 8.37 (58) | 14.22 (74) | 1.589 | 16800.00 | 16800.00 |
| `t3_mad_g10_i100` | **7.76** (2 / 0) | 22.33 (25 / 0) | 21.25 (25) | 250.04 (157, `TimeLimit`) | 2.657 | 88000.00 | 88000.00 |
| `t3_mad_g4_i1000` | **30.68** (1 / 0) | 32.64 (2 / 0) | 31.10 (2) | 250.03 (9, `TimeLimit`) | 58.013 | 208000.00 | 208000.00 |
<!-- END GENERATED:FULL_CHECKPOINT_TABLE -->

## 6. Linear Sum Assignment (`goblin/assign` vs. `scipy.optimize.linear_sum_assignment`)

The 22-family synthetic Linear Sum Assignment corpus (`testdata/assign_corpus/manifest.json`; 11 randomized trials per family for Tiers 1-2 and 5 for Tier 3, 200 instances in total) compares pure-Go `assign.LinearSumFlat` against SciPy's C++ `rectangular_lsap` extension in warm state on bit-identical `float64` cost matrices, timing `linear_sum_assignment` without post-solve NumPy array gather overhead.

### 6.1 Aggregate LSAP Tier Summary

<!-- BEGIN GENERATED:ASSIGN_TIER_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `SciPy Solve / goblin` GeoMean [Clustered 95% CI] | Pooled Trial `SciPy Solve / goblin` | Equal-Family `SciPy Total / goblin` | `goblin` Solve Trial (Med) Sum (ms) | SciPy Solve Trial (Med) Sum (ms) | Per-Instance `SciPy Solve / goblin` Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Micro/Small (`N <= 32`) | 6 (66) | **1.58x** [1.25x-1.99x] | 1.58x | 5.03x | 0.213 (0.0195) | 0.331 (0.0303) | 1.64x [1.06x-2.78x] |
| Tier 2: Medium / Target p90 (`64 <= N <= 256`) | 9 (99) | **3.29x** [2.13x-5.08x] | 3.29x | 3.34x | 9.304 (0.828) | 35.833 (3.276) | 2.95x [1.27x-15.93x] |
| Tier 3: Large Tail (`500 <= N <= 2000`) | 7 (35) | **2.90x** [1.91x-4.40x] | 2.90x | 3.86x | 227.923 (44.235) | 959.797 (188.686) | 2.51x [1.54x-5.83x] |
| Square families ($m = n$) | 16 (146) | **2.89x** [2.14x-3.90x] | 2.83x | 4.12x | 232.523 (44.230) | 984.545 (189.969) | 2.40x [1.15x-15.93x] |
| Rectangular families ($m \neq n$, wide and tall) | 6 (54) | **1.93x** [1.33x-2.80x] | 1.85x | 3.40x | 4.917 (0.853) | 11.416 (2.024) | 2.18x [1.06x-4.14x] |
| Degenerate / structured (ties, rank-1, geometric, sparse) | 7 (65) | **2.43x** [1.24x-4.75x] | 2.57x | 3.13x | 36.086 (6.320) | 68.828 (11.532) | 1.93x [1.25x-15.93x] |
| **All 22 synthetic LSAP families** | 22 (200) | **2.59x** [2.04x-3.29x] | 2.53x | 3.91x | 237.440 (45.083) | 995.961 (191.992) | 2.28x [1.06x-15.93x] |
<!-- END GENERATED:ASSIGN_TIER_SUMMARY_TABLE -->

### 6.2 Full 22-Family LSAP Pipeline Comparison

<!-- BEGIN GENERATED:ASSIGN_PIPELINE_TABLE -->
| Problem ID | Shape ($m \times n$) | Family | Paired `SciPy Solve / goblin` | GoSolve Med (ms) | SciPySolve Med (ms) | GoTotal Med (ms) | SciPyTotal Med (ms) | Go Solve Mean $\pm$ SD (ms) | SciPy Solve Mean $\pm$ SD (ms) | Trial 0 Obj | Parity |
| :--- | :---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `a1_canon_4x4` | $4 \times 4$ | `canonical` | **2.12x** | 0.0005 | 0.0009 | 0.0006 | 0.0121 | $0.0005 \pm 0.0001$ | $0.0010 \pm 0.0002$ | 275.00 | `OK` |
| `a1_unif_10x10` | $10 \times 10$ | `uniform` | **1.52x** | 0.0017 | 0.0026 | 0.0019 | 0.0110 | $0.0017 \pm 0.0004$ | $0.0025 \pm 0.0005$ | 18107.93 | `OK` |
| `a1_ties_20x20` | $20 \times 20$ | `integer_ties` | **1.77x** | 0.0036 | 0.0065 | 0.0046 | 0.0162 | $0.0035 \pm 0.0007$ | $0.0064 \pm 0.0017$ | 4.00 | `OK` |
| `a1_wide_16x32` | $16 \times 32$ | `wide` | **1.21x** | 0.0037 | 0.0042 | 0.0047 | 0.0155 | $0.0034 \pm 0.0006$ | $0.0041 \pm 0.0008$ | 5044.66 | `OK` |
| `a1_tall_32x16` | $32 \times 16$ | `tall` | **1.26x** | 0.0037 | 0.0045 | 0.0052 | 0.0162 | $0.0038 \pm 0.0009$ | $0.0048 \pm 0.0009$ | 2840.65 | `OK` |
| `a1_sparse_24x24` | $24 \times 24$ | `sparse` | **1.78x** | 0.0062 | 0.0116 | 0.0102 | 0.0342 | $0.0064 \pm 0.0015$ | $0.0113 \pm 0.0020$ | 2261.00 | `OK` |
| `a2_unif_64x64` | $64 \times 64$ | `uniform` | **2.78x** | 0.0284 | 0.0753 | 0.0347 | 0.103 | $0.0272 \pm 0.0079$ | $0.0733 \pm 0.0111$ | 16825.55 | `OK` |
| `a2_unif_100x100` | $100 \times 100$ | `uniform` | **3.38x** | 0.0553 | 0.190 | 0.0723 | 0.244 | $0.0573 \pm 0.0126$ | $0.192 \pm 0.0267$ | 15794.03 | `OK` |
| `a2_ties_100x100` | $100 \times 100$ | `integer_ties` | **2.30x** | 0.0498 | 0.111 | 0.0732 | 0.174 | $0.0473 \pm 0.0041$ | $0.109 \pm 0.0160$ | 1.00 | `OK` |
| `a2_geom_100x100` | $100 \times 100$ | `geometric` | **1.72x** | 0.143 | 0.239 | 0.157 | 0.284 | $0.156 \pm 0.0505$ | $0.262 \pm 0.0562$ | 610058.93 | `OK` |
| `a2_rank1_100x100` | $100 \times 100$ | `rank1` | **12.35x** | 0.0625 | 0.724 | 0.0804 | 0.804 | $0.0591 \pm 0.0089$ | $0.722 \pm 0.0218$ | 20173201.47 | `OK` |
| `a2_wide_80x200` | $80 \times 200$ | `wide` | **2.34x** | 0.0379 | 0.0882 | 0.0641 | 0.177 | $0.0390 \pm 0.0083$ | $0.0900 \pm 0.0103$ | 3410.92 | `OK` |
| `a2_tall_200x80` | $200 \times 80$ | `tall` | **2.72x** | 0.0385 | 0.112 | 0.0632 | 0.205 | $0.0408 \pm 0.0087$ | $0.110 \pm 0.0126$ | 4329.48 | `OK` |
| `a2_max_128x128` | $128 \times 128$ | `maximize` | **3.78x** | 0.0830 | 0.318 | 0.108 | 0.401 | $0.0837 \pm 0.0105$ | $0.317 \pm 0.0463$ | 1233885.41 | `OK` |
| `a2_unif_256x256` | $256 \times 256$ | `uniform` | **4.14x** | 0.330 | 1.419 | 0.441 | 1.984 | $0.336 \pm 0.0504$ | $1.382 \pm 0.129$ | 14858.73 | `OK` |
| `a3_unif_500x500` | $500 \times 500$ | `uniform` | **4.38x** | 1.225 | 5.469 | 1.679 | 8.563 | $1.297 \pm 0.140$ | $5.671 \pm 0.534$ | 16720.22 | `OK` |
| `a3_ties_500x500` | $500 \times 500$ | `integer_ties` | **1.89x** | 0.888 | 1.591 | 1.443 | 4.975 | $0.869 \pm 0.0457$ | $1.639 \pm 0.110$ | 0.00 | `OK` |
| `a3_geom_500x500` | $500 \times 500$ | `geometric` | **1.72x** | 5.167 | 8.850 | 5.763 | 9.958 | $5.750 \pm 2.182$ | $9.682 \pm 2.821$ | 1396753.69 | `OK` |
| `a3_wide_250x1000` | $250 \times 1000$ | `wide` | **2.32x** | 0.360 | 0.851 | 0.749 | 3.989 | $0.374 \pm 0.0812$ | $0.854 \pm 0.0493$ | 2515.07 | `OK` |
| `a3_tall_1000x250` | $1000 \times 250$ | `tall` | **2.32x** | 0.409 | 0.964 | 0.818 | 4.006 | $0.418 \pm 0.0188$ | $0.970 \pm 0.0283$ | 2394.37 | `OK` |
| `a3_unif_1000x1000` | $1000 \times 1000$ | `uniform` | **4.81x** | 5.944 | 28.020 | 7.490 | 37.113 | $5.914 \pm 0.332$ | $28.494 \pm 2.234$ | 16203.23 | `OK` |
| `a3_unif_2000x2000` | $2000 \times 2000$ | `uniform` | **4.70x** | 30.242 | 142.941 | 40.802 | 191.253 | $30.964 \pm 4.153$ | $144.650 \pm 10.826$ | 16450.52 | `OK` |
<!-- END GENERATED:ASSIGN_PIPELINE_TABLE -->

### 6.3 LSAP Scalar vs. `GOEXPERIMENT=simd` (`AllAbsLE64`, `MinReducedSkip64`, `InitReducedRow64`, and `Min2ReducedRow64`)

<!-- BEGIN GENERATED:ASSIGN_SIMD_SUMMARY -->
- **Negative controls** (`max(rows, cols) < 32` with no `>= 8x8` tall transpose and either fused square `Minimize` non-sparse path or `rows * cols < 32`, so no AVX2 kernel runs): 1 of 3 have a 95% interval excluding 1.
- **Instances where AVX2 kernels run** (`max(rows, cols) >= 32`, tall `rows > cols` with `>= 8x8`, or fallback `AllAbsLE64`/`ValidateAndNegate64` at `rows * cols >= 32`): 18 faster, 0 slower, 1 with no detectable effect, out of 19.
<!-- END GENERATED:ASSIGN_SIMD_SUMMARY -->

<!-- BEGIN GENERATED:ASSIGN_SIMD_TABLE -->
| Problem ID | Shape ($m \times n$) | `max(m, n)` | AVX2 kernels reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | :---: | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `a1_canon_4x4` | $4 \times 4$ | 4 | no (control) | identical source | 0.96x [0.90x-1.02x] | 0.0005 | 0.0005 | 11 |
| `a1_unif_10x10` | $10 \times 10$ | 10 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.11x [1.08x-1.14x] | 0.0017 | 0.0015 | 11 |
| `a1_ties_20x20` | $20 \times 20$ | 20 | no (control) | identical source | 0.96x [0.87x-1.06x] | 0.0036 | 0.0036 | 11 |
| `a1_wide_16x32` | $16 \times 32$ | 32 | possible | SIMD faster | 1.09x [1.06x-1.12x] | 0.0037 | 0.0034 | 11 |
| `a1_tall_32x16` | $32 \times 16$ | 32 | possible | SIMD faster | 1.13x [1.09x-1.18x] | 0.0037 | 0.0033 | 11 |
| `a1_sparse_24x24` | $24 \times 24$ | 24 | possible | no detectable effect | 0.93x [0.86x-1.01x] | 0.0062 | 0.0063 | 11 |
| `a2_unif_64x64` | $64 \times 64$ | 64 | possible | SIMD faster | 1.24x [1.16x-1.32x] | 0.0284 | 0.0231 | 11 |
| `a2_unif_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.40x [1.30x-1.51x] | 0.0553 | 0.0423 | 11 |
| `a2_ties_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.53x [1.24x-1.89x] | 0.0498 | 0.0302 | 11 |
| `a2_geom_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.63x [1.29x-2.06x] | 0.143 | 0.0848 | 11 |
| `a2_rank1_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.28x [1.21x-1.34x] | 0.0625 | 0.0471 | 11 |
| `a2_wide_80x200` | $80 \times 200$ | 200 | possible | SIMD faster | 1.43x [1.25x-1.62x] | 0.0379 | 0.0274 | 11 |
| `a2_tall_200x80` | $200 \times 80$ | 200 | possible | SIMD faster | 1.29x [1.16x-1.44x] | 0.0385 | 0.0307 | 11 |
| `a2_max_128x128` | $128 \times 128$ | 128 | possible | SIMD faster | 1.37x [1.26x-1.48x] | 0.0830 | 0.0577 | 11 |
| `a2_unif_256x256` | $256 \times 256$ | 256 | possible | SIMD faster | 1.62x [1.51x-1.74x] | 0.330 | 0.190 | 11 |
| `a3_unif_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 1.78x [1.63x-1.95x] | 1.225 | 0.730 | 5 |
| `a3_ties_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.42x [2.26x-2.59x] | 0.888 | 0.353 | 5 |
| `a3_geom_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.65x [2.59x-2.71x] | 5.167 | 1.895 | 5 |
| `a3_wide_250x1000` | $250 \times 1000$ | 1000 | possible | SIMD faster | 1.69x [1.27x-2.26x] | 0.360 | 0.213 | 5 |
| `a3_tall_1000x250` | $1000 \times 250$ | 1000 | possible | SIMD faster | 1.57x [1.47x-1.67x] | 0.409 | 0.256 | 5 |
| `a3_unif_1000x1000` | $1000 \times 1000$ | 1000 | possible | SIMD faster | 1.65x [1.56x-1.74x] | 5.944 | 3.500 | 5 |
| `a3_unif_2000x2000` | $2000 \times 2000$ | 2000 | possible | SIMD faster | 1.52x [1.47x-1.57x] | 30.242 | 19.818 | 5 |
<!-- END GENERATED:ASSIGN_SIMD_TABLE -->

## 7. Production Binary Footprint and Linker Dead-Code Elimination

Standalone `CGO_ENABLED=0` binaries compiled across the four canonical `goblin/assign` and `goblin` build profiles (`bench/results/goblin_binary_size.json`), verifying that unreferenced `WithCertified`, `WithVIPRTrace`, `encoding/json`, and (in `goblin/assign`) `math/big` symbols are eliminated by the Go linker:

<!-- BEGIN GENERATED:BINARY_SIZE_TABLE -->
| Profile | Default Raw / Stripped (KiB) | `GOEXPERIMENT=simd` Raw / Stripped (KiB) | Stripped Delta vs. Default | `goblin` Text (KiB) | `math/big` Syms | `encoding/json` Syms | `VIPR` Syms | `Certif` Syms |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `assign` default (`LinearSum` + `SolveInto`) | 2822.8 / **1768.2** | 2858.1 / **1832.2** | baseline | 118.7 | `0` | `0` | `0` | `0` |
| `assign` certified (`+ assign.WithCertified(true)`) | 2942.9 / **1844.2** | 2980.7 / **1916.2** | +76.0 KiB (+4.3%) | 177.2 | `0` | `0` | `0` | `17` |
| `goblin` default (`Model.Solve`, `DefaultOptions`) | 5921.1 / **3780.2** | 5805.6 / **3800.2** | baseline | 1170.8 | `130` | `0` | `0` | `0` |
| `goblin` certified + VIPR (`+ WithCertified + WithVIPRTrace`) | 7424.2 / **4800.2** | 7286.4 / **4820.2** | +1020.0 KiB (+27.0%) | 1775.4 | `159` | `0` | `225` | `21` |
<!-- END GENERATED:BINARY_SIZE_TABLE -->

## 8. Combinatorial Group-Item Allocation (Automatic `Model.Solve` Dispatch vs. Pure Branch-and-Cut)

The 13-family combinatorial MAD corpus (`testdata/mad_corpus/manifest.json`; 131 randomized trials across the `pmad_base_g10_i2` base instance with exact Trial-0 optimum `24137`, 8 PMAD families across $G \in \{6, 10, 20\}$, $I \in \{4..12\}$, and $\lambda \in \{0.25, 1.0\}$, plus 4 random-weight controls) evaluates default `Model.Solve` (automatic algebraic MAD detection routed to `internal/mad`, alongside internal `StrategyDP` and `StrategyBruteForce` breakdowns when DFS states are at most `250,000`) against 250 ms-capped pure Branch-and-Cut (`WithCombinatorialSearch(false)` on `BackendGo`, in-process `BackendCBC`, and Python `PuLP + CBC` subprocess execution) with `1e-9` combinatorial parity and `[BestBound, Incumbent]` containment.

### 8.1 Aggregate Combinatorial MAD Summary

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Auto Trial (Med) Sum (ms) | DP Trial (Med) Sum (ms) | DFS Trial (Med) Sum (ms) | MILP Go Trial (Med) Sum (ms) [Opt] | In-Process CBC Trial (Med) Sum (ms) [Opt] | Python PuLP+CBC Trial (Med) Sum (ms) [Opt] | Equal-Family `MILP Go / Auto` [95% CI] | Equal-Family `CBC / Auto` [95% CI] | Equal-Family `Python / Auto` [95% CI] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| PMAD base (`G = 10, I = 2`) | 1 (11) | 0.371 (0.0323) | 0.104 (0.0095) | 1.022 (0.0931) | 912.1 (16.2) [8/11] | 732.7 (65.0) [11/11] | 1621.8 (184.5) [11/11] | **832.1x** | **1799.6x** | **3614.0x** |
| PMAD small & medium (`I <= 10`) | 6 (66) | 99.914 (9.011) | 97.932 (8.819) | 393.832 (35.607) [2/6] | 15668.2 (1500.5) [9/66] | 12772.2 (1166.5) [27/66] | 16012.9 (1455.7) [23/66] | **429.0x** [76.7x-2399.9x] | **310.5x** [81.4x-1184.1x] | **434.1x** [88.1x-2138.1x] |
| PMAD large (`I = 12`) | 2 (10) | 308.008 (61.505) | 306.454 (61.142) | skip (>250k) | 2501.9 (500.4) [0/10] | 2540.9 (507.8) [0/10] | 2757.7 (550.8) [0/10] | **8.7x** [0.1x-977.8x] | **8.8x** [0.1x-872.5x] | **9.6x** [0.1x-695.9x] |
| Random-weight MAD controls (`I <= 12`) | 4 (44) | 5.037 (0.458) | 4.297 (0.385) | 295.253 (26.892) | 2212.9 (257.7) [39/44] | 3893.0 (373.4) [35/44] | 5047.7 (510.6) [34/44] | **119.8x** [21.3x-673.7x] | **601.1x** [278.0x-1299.8x] | **1158.5x** [528.9x-2537.8x] |
| **All 13 combinatorial MAD families** | 13 (131) | 413.329 (71.006) | 408.787 (70.355) | 690.107 (62.592) [7/13] | 21295.1 (2274.8) [56/131] | 19938.8 (2112.7) [73/131] | 25440.1 (2701.5) [68/131] | **167.3x** [53.2x-526.0x] | **251.9x** [85.1x-745.7x] | **384.3x** [112.3x-1315.5x] |
<!-- END GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->

### 8.2 Full 13-Family Combinatorial MAD Pipeline Comparison

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
| Problem ID | $G \times I \times T$ | $\lambda$ | Auto Strategy | Auto Med (ms) | DP Med (ms) | DFS Med (ms) | MILP Go 250 ms | In-Process CBC 250 ms | Python PuLP+CBC 250 ms | Trial 0 Obj | Parity |
| :--- | :---: | ---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `pmad_base_g10_i2` | $10 \times 2 \times 6$ | 1.00 | `DP` | 0.0323 | 0.0095 | 0.0931 | 16.20 (8/11 opt) | 65.00 (`Optimal`) | 184.50 (`Optimal`) | 24137.0 | `OK` |
| `pmad_g6_i6_lam025` | $6 \times 6 \times 6$ | 0.25 | `DP` | 0.111 | 0.0875 | 26.917 | 250.03 (5/11 opt) | 101.09 (`Optimal`) | 177.24 (`Optimal`) | 13259.5 | `OK` |
| `pmad_g6_i10_lam10` | $6 \times 10 \times 6$ | 1.00 | `DP` | 2.875 | 2.900 | skip (>250k) | 250.06 (`TimeLimit`) | 252.11 (1/11 opt) | 274.52 (`TimeLimit`) | 14018.0 | `OK` |
| `pmad_g6_i12_lam025` | $6 \times 12 \times 6$ | 0.25 | `DP` | 19.642 | 19.422 | skip (>250k) | 250.14 (`TimeLimit`) | 251.19 (`TimeLimit`) | 266.17 (`TimeLimit`) | 9787.0 | `OK` |
| `pmad_g10_i4_lam025` | $10 \times 4 \times 6$ | 0.25 | `DP` | 0.0621 | 0.0337 | 8.690 | 250.06 (4/11 opt) | 53.81 (`Optimal`) | 149.74 (`Optimal`) | 23954.0 | `OK` |
| `pmad_g10_i8_lam10` | $10 \times 8 \times 6$ | 1.00 | `DP` | 0.764 | 0.732 | skip (>250k) | 250.11 (`TimeLimit`) | 252.90 (3/11 opt) | 282.51 (`TimeLimit`) | 21928.0 | `OK` |
| `pmad_g10_i10_lam025` | $10 \times 10 \times 6$ | 0.25 | `DP` | 4.886 | 4.806 | skip (>250k) | 250.16 (`TimeLimit`) | 252.37 (1/11 opt) | 284.83 (1/11 opt) | 22570.0 | `OK` |
| `pmad_g20_i6_lam10` | $20 \times 6 \times 6$ | 1.00 | `DP` | 0.312 | 0.260 | skip (>250k) | 250.11 (`TimeLimit`) | 254.26 (`TimeLimit`) | 286.81 (`TimeLimit`) | 43530.0 | `OK` |
| `pmad_g20_i12_lam10` | $20 \times 12 \times 6$ | 1.00 | `DP` | 41.863 | 41.720 | skip (>250k) | 250.30 (`TimeLimit`) | 256.59 (`TimeLimit`) | 284.58 (`TimeLimit`) | 38256.0 | `OK` |
| `mad_comb_rand_g2_i4` | $2 \times 4 \times 6$ | 0.00 | `BruteForce` | 0.0160 | 0.0038 | 0.0022 | 0.52 (`Optimal`) | 10.68 (`Optimal`) | 34.43 (`Optimal`) | 4601.0 | `OK` |
| `mad_comb_rand_g2_i8` | $2 \times 8 \times 6$ | 0.00 | `BruteForce` | 0.0376 | 0.0319 | 0.0188 | 3.10 (`Optimal`) | 12.37 (`Optimal`) | 46.20 (`Optimal`) | 5975.0 | `OK` |
| `mad_comb_rand_g3_i9` | $3 \times 9 \times 6$ | 0.00 | `DP` | 0.0661 | 0.0447 | 0.254 | 17.17 (`Optimal`) | 99.39 (`Optimal`) | 166.16 (`Optimal`) | 7720.0 | `OK` |
| `mad_comb_rand_g4_i12` | $4 \times 12 \times 6$ | 0.00 | `DP` | 0.338 | 0.304 | 26.617 | 236.87 (6/11 opt) | 250.95 (2/11 opt) | 263.80 (1/11 opt) | 7905.0 | `OK` |
<!-- END GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
