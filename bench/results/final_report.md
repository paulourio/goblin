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
- **Unified telemetry source**: fingerprint `b8af2fbb2059466c` (working tree on top of commit `403d901ba08c7802738bd5299d16fa9f67faa783`), Go toolchains default `go1.27.3-X:nodwarf5` and SIMD `go1.27.3-X:simd`, Linux kernel `6.18.64-gentoo-r1-x86_64`; the documentation gate rejects any telemetry file whose commit, fingerprint, toolchain SIMD mode, or kernel differs.
- **CPU affinity**: goblin `10`; Python + CBC `10`; Python + SciPy `10`.
- **Python MILP reference**: PuLP `4.2.0`, `CBC devel (git:c1c171ec)` (`cbc`, SHA-256 `0be2af228dd0056d`, `ratioGap=1e-6`, `allowableGap=1e-6`).
- **Python LSAP reference**: SciPy `1.18.1` (`scipy.optimize.linear_sum_assignment`, C++ `rectangular_lsap`), NumPy `2.5.4`.
- **CBC subprocess spawn floor**: 8.29 ms median on a 1-variable MILP and 7.31 ms median on a 1-variable LP (measured separately for provenance; summary tables report unadjusted wall times and paired ratios without floor subtraction).
- **goblin `WithCBC()` backend**: COIN-OR CBC/CLP `devel` (commit `c1c171ec`, vendored in `third_party/Cbc` and built with `-O3 -DNDEBUG`), linked in-process through `cgo` when built with `-tags cbc` (`gb.WithCBC()`). Both Python `PuLP + CBC` and in-process `BackendCBC` run the same `c1c171ec` solver stack at matching `1e-6` relative and absolute MIP gap tolerances; untouched default settings map `MaxCutPasses` to `passC = 30` on `BackendCBC`, neither backend caps nodes by default, and both honor explicit `WithMaxNodes` and `WithMaxCutPasses` overrides.
<!-- END GENERATED:PROVENANCE -->

## 2. Aggregate Workload Tier Summary

Tier 1 micro-models are dominated by Python subprocess spawn overhead, and the planted-gap MAD family is constructed so that root heuristics close the gap without branching; the bold row isolates solver-dominated Tier 2 and Tier 3 non-planted MILPs across paired trial instances.

<!-- BEGIN GENERATED:TIER_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `Py / Go` GeoMean [Clustered 95% CI] | Pooled Trial `Py / Go` | Equal-Family `Go / CBC` | `Go` Trial (Med) Sum (ms) | `CBC` Trial (Med) Sum (ms) | `Py` Trial (Med) Sum (ms) | Per-Instance `Py / Go` Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Canonical micro-models (`N <= 26`, spawn-dominated) | 10 (110) | **339.56x** [163.97x-703.18x] | 339.56x | 0.06x | 9.6 (0.8) | 151.4 (14.2) | 1173.8 (109.2) | 480.09x [41.73x-1809.26x] |
| Tier 2: Target p90 MILPs (`30 <= N <= 84`) | 13 (143) | **19.96x** [12.02x-33.16x] | 19.96x | 0.19x | 553.0 (35.7) | 1721.0 (154.5) | 4538.1 (437.7) | 24.38x [1.39x-172.40x] |
| Tier 3: Large tail MILPs (`145 <= N <= 4036`) | 8 (40) | **9.20x** [4.55x-18.60x] | 9.20x | 0.28x | 929.1 (174.1) | 2674.6 (543.4) | 6679.1 (1138.5) | 9.35x [1.08x-57.87x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **12.62x** [7.42x-21.47x] | 13.98x | 0.22x | 1138.6 (159.0) | 2965.3 (389.4) | 7113.2 (1033.1) | 13.01x [1.39x-172.40x] |
| Tier 3 non-MAD MILPs | 4 (20) | **7.28x** [1.28x-41.22x] | 7.28x | 0.30x | 595.1 (124.2) | 1301.4 (239.8) | 2957.9 (629.6) | 5.09x [1.42x-57.87x] |
| Planted-gap MAD family (zero root LP gap by design) | 8 (64) | **25.36x** [11.18x-57.51x] | 33.97x | 0.19x | 344.6 (50.8) | 1442.8 (309.6) | 4221.2 (553.6) | 42.31x [1.08x-150.68x] |
| Random-weight MAD (negative controls) | 3 (33) | **16.24x** [0.83x-317.01x] | 16.24x | 0.19x | 321.8 (21.1) | 968.0 (98.1) | 2322.0 (254.3) | 16.11x [1.39x-107.24x] |
| All non-planted families (Tiers 1-3) | 23 (229) | **48.10x** [20.78x-111.34x] | 58.62x | 0.13x | 1147.1 (159.8) | 3104.3 (402.4) | 8169.7 (1131.8) | 49.22x [1.39x-1809.26x] |
| All 31 synthetic corpus families | 31 (293) | **40.77x** [21.44x-77.52x] | 52.04x | 0.14x | 1491.7 (210.6) | 4547.1 (712.0) | 12391.0 (1685.4) | 43.24x [1.08x-1809.26x] |
<!-- END GENERATED:TIER_SUMMARY_TABLE -->

### 2.1 Pure-Go vs. In-Process C++ CBC Aggregate Summary

Comparing `BackendGo` directly against in-process `BackendCBC` removes Python MPS formatting and subprocess spawn overhead across the same five workload subsets:

<!-- BEGIN GENERATED:CBC_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `BackendCBC / BackendGo` Total [Clustered 95% CI] | Equal-Family `BackendCBC / BackendGo` Solve [Clustered 95% CI] | `BackendGo` Trial (Med) Sum (ms) | `BackendCBC` Trial (Med) Sum (ms) | Per-Instance `CBC / Go` Total Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Micro-models (`N <= 26`) | 10 (110) | **17.34x** [7.51x-40.05x] | **37.77x** [12.08x-118.08x] | 9.6 (0.8) | 151.4 (14.2) | 15.01x [2.27x-113.89x] |
| Tier 2: Medium MILPs (`30 <= N <= 84`) | 13 (143) | **5.39x** [3.99x-7.29x] | **5.99x** [4.20x-8.56x] | 553.0 (35.7) | 1721.0 (154.5) | 5.96x [0.57x-42.95x] |
| Tier 3: Large MILPs (`145 <= N <= 4036`) | 8 (40) | **3.51x** [2.07x-5.96x] | **3.88x** [2.20x-6.83x] | 929.1 (174.1) | 2674.6 (543.4) | 3.58x [0.40x-11.59x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **4.54x** [3.13x-6.59x] | **4.80x** [3.18x-7.25x] | 1138.6 (159.0) | 2965.3 (389.4) | 5.21x [0.57x-42.95x] |
| All 31 synthetic families | 31 (293) | **7.04x** [4.85x-10.22x] | **9.70x** [5.81x-16.19x] | 1491.7 (210.6) | 4547.1 (712.0) | 6.76x [0.40x-113.89x] |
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
| `t1_std_lp` | 3 | 3 | **688.7x** [538.7x-851.2x] | 0.01 | 7.05 | 0.00 | 6.98 | 0.005 | 0.063 | `OK` |
| `t1_std_lp_max` | 3 | 3 | **593.6x** [364.8x-828.0x] | 0.01 | 6.84 | 0.00 | 6.78 | 0.007 | 0.060 | `OK` |
| `t1_std_mip` | 3 | 3 | **642.2x** [477.9x-758.9x] | 0.01 | 8.02 | 0.01 | 7.96 | 0.006 | 0.064 | `OK` |
| `t1_mip_float_obj` | 3 | 3 | **724.6x** [532.0x-909.8x] | 0.01 | 7.91 | 0.00 | 7.84 | 0.006 | 0.068 | `OK` |
| `t1_whiskas` | 6 | 5 | **434.9x** [253.6x-767.1x] | 0.02 | 7.07 | 0.01 | 7.00 | 0.009 | 0.093 | `OK` |
| `t1_furniture` | 2 | 3 | **260.7x** [81.0x-808.0x] | 0.03 | 9.25 | 0.02 | 9.18 | 0.006 | 0.070 | `OK` |
| `t1_knapsack_12` | 12 | 3 | **102.1x** [51.8x-254.6x] | 0.12 | 10.52 | 0.11 | 10.41 | 0.013 | 0.111 | `OK` |
| `t1_infeasible_mip` | 2 | 1 | **1331.1x** [1002.0x-1809.3x] | 0.01 | 6.94 | 0.00 | 6.88 | 0.005 | 0.057 | `OK` |
| `t1_mad_g2_i4` | 26 | 34 | **109.0x** [59.9x-150.7x] | 0.09 | 10.51 | 0.06 | 10.24 | 0.035 | 0.252 | `OK` |
| `t1_mad_rand_g2_i4` | 26 | 34 | **63.8x** [41.7x-107.2x] | 0.52 | 35.11 | 0.49 | 34.86 | 0.028 | 0.244 | `OK` |
| `t2_mkp_30` | 30 | 6 | **10.1x** [5.0x-15.0x] | 2.69 | 28.90 | 2.67 | 28.72 | 0.023 | 0.187 | `OK` |
| `t2_mkp_50` | 50 | 8 | **5.2x** [2.5x-31.1x] | 5.25 | 18.33 | 5.19 | 18.05 | 0.032 | 0.280 | `OK` |
| `t2_cflp_36` | 36 | 11 | **56.8x** [23.5x-172.4x] | 0.19 | 10.66 | 0.16 | 10.45 | 0.021 | 0.190 | `OK` |
| `t2_cflp_49` | 49 | 13 | **36.7x** [21.9x-91.3x] | 0.35 | 11.47 | 0.32 | 11.24 | 0.024 | 0.230 | `OK` |
| `t2_gap_45` | 45 | 13 | **18.4x** [4.5x-64.9x] | 0.91 | 15.41 | 0.88 | 15.18 | 0.024 | 0.223 | `OK` |
| `t2_lotsizing_48` | 48 | 32 | **11.9x** [5.2x-31.6x] | 3.56 | 71.43 | 3.53 | 71.09 | 0.034 | 0.257 | `OK` |
| `t2_binpack_44` | 44 | 14 | **13.8x** [5.5x-28.3x] | 1.08 | 15.11 | 1.06 | 14.88 | 0.023 | 0.229 | `OK` |
| `t2_setcover_50` | 50 | 20 | **41.5x** [6.6x-94.3x] | 0.23 | 12.99 | 0.17 | 12.64 | 0.070 | 0.338 | `OK` |
| `t2_mad_g2_i8` | 34 | 38 | **56.6x** [49.9x-63.3x] | 0.18 | 10.53 | 0.15 | 10.22 | 0.037 | 0.301 | `OK` |
| `t2_mad_g3_i9` | 54 | 54 | **52.6x** [41.6x-65.0x] | 0.20 | 11.19 | 0.15 | 10.73 | 0.052 | 0.449 | `OK` |
| `t2_mad_g4_i12` | 84 | 72 | **28.9x** [22.6x-36.5x] | 0.44 | 12.52 | 0.35 | 11.86 | 0.080 | 0.656 | `OK` |
| `t2_mad_rand_g2_i8` | 34 | 38 | **9.7x** [3.5x-25.6x] | 3.13 | 49.08 | 3.09 | 48.72 | 0.041 | 0.325 | `OK` |
| `t2_mad_rand_g3_i9` | 54 | 54 | **7.0x** [1.4x-29.0x] | 17.47 | 170.08 | 17.36 | 169.62 | 0.063 | 0.459 | `OK` |
| `t3_mkp_200` | 200 | 8 | **4.3x** [3.2x-5.2x] | 23.74 | 118.38 | 23.66 | 117.71 | 0.080 | 0.660 | `OK` |
| `t3_cflp_300` | 300 | 34 | **30.7x** [8.3x-57.9x] | 6.86 | 263.90 | 6.63 | 262.91 | 0.109 | 0.962 | `OK` |
| `t3_lotsizing_504` | 504 | 336 | **2.5x** [1.4x-4.4x] | 85.07 | 162.73 | 84.81 | 160.73 | 0.229 | 2.018 | `OK` |
| `t3_sched_1000` | 1000 | 100 | **8.7x** [4.1x-15.0x] | 8.53 | 84.60 | 8.15 | 81.35 | 0.351 | 3.042 | `OK` |
| `t3_mad_g5_i20` | 145 | 95 | **22.2x** [14.5x-35.2x] | 0.91 | 19.74 | 0.64 | 18.51 | 0.265 | 1.135 | `OK` |
| `t3_mad_g6_i30` | 234 | 120 | **14.0x** [8.8x-17.4x] | 1.35 | 20.31 | 0.92 | 18.47 | 0.393 | 1.927 | `OK` |
| `t3_mad_g10_i100` | 1090 | 250 | **5.8x** [1.1x-12.0x] | 8.87 | 65.46 | 7.92 | 57.06 | 1.176 | 9.295 | `OK` |
| `t3_mad_g4_i1000` | 4036 | 1060 | **10.2x** [4.5x-25.2x] | 38.76 | 403.35 | 31.72 | 363.87 | 5.075 | 40.018 | `OK` |
<!-- END GENERATED:FULL_PIPELINE_TABLE -->

## 4. Scalar vs. `GOEXPERIMENT=simd` Build

Ratios are geometric means of per-trial `scalar / SIMD` solve times over the same instances, with 95% t-intervals on the log ratios. "Reachable" is a necessary condition only: the AVX2 `Dot64`/`Axpy64`/`Scale64` paths need a slice of length at least 32, which requires `n + m >= 32`.

<!-- BEGIN GENERATED:SIMD_SUMMARY -->
- **Negative controls** (`n + m < 32`, no AVX2 kernel can run): 4 of 8 have a 95% interval excluding 1. Observed shifts on these micro-models reflect binary code layout and run-to-run variance under `GOEXPERIMENT=simd`, not vector execution.
- **Instances where AVX2 can run**: 3 faster, 2 slower, 18 with no detectable effect, out of 23.
<!-- END GENERATED:SIMD_SUMMARY -->

<!-- BEGIN GENERATED:SIMD_EFFECT_TABLE -->
| Problem ID | `n + m` | AVX2 `Dot64`/`Axpy64` reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `t1_std_lp` | 6 | no (control) | identical source | 1.00x [0.93x-1.07x] | 0.005 | 0.005 | 11 |
| `t1_std_lp_max` | 6 | no (control) | identical source | 1.02x [0.99x-1.05x] | 0.004 | 0.004 | 11 |
| `t1_std_mip` | 6 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.22x [1.09x-1.38x] | 0.005 | 0.005 | 11 |
| `t1_mip_float_obj` | 6 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.23x [1.07x-1.41x] | 0.005 | 0.004 | 11 |
| `t1_whiskas` | 11 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.10x [1.02x-1.20x] | 0.007 | 0.006 | 11 |
| `t1_furniture` | 5 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.14x [1.03x-1.25x] | 0.020 | 0.017 | 11 |
| `t1_knapsack_12` | 15 | no (control) | identical source | 1.02x [0.99x-1.05x] | 0.109 | 0.109 | 11 |
| `t1_infeasible_mip` | 3 | no (control) | identical source | 1.03x [0.93x-1.14x] | 0.000 | 0.000 | 11 |
| `t1_mad_g2_i4` | 60 | possible | no detectable effect | 0.93x [0.79x-1.10x] | 0.057 | 0.056 | 11 |
| `t1_mad_rand_g2_i4` | 60 | possible | SIMD slower | 0.83x [0.80x-0.88x] | 0.492 | 0.557 | 11 |
| `t2_mkp_30` | 36 | possible | no detectable effect | 1.03x [0.98x-1.08x] | 2.667 | 2.565 | 11 |
| `t2_mkp_50` | 58 | possible | no detectable effect | 0.99x [0.97x-1.01x] | 5.191 | 5.367 | 11 |
| `t2_cflp_36` | 47 | possible | no detectable effect | 1.00x [0.96x-1.04x] | 0.164 | 0.173 | 11 |
| `t2_cflp_49` | 62 | possible | SIMD slower | 0.91x [0.87x-0.96x] | 0.324 | 0.364 | 11 |
| `t2_gap_45` | 58 | possible | no detectable effect | 1.00x [0.98x-1.02x] | 0.882 | 0.871 | 11 |
| `t2_lotsizing_48` | 80 | possible | no detectable effect | 0.98x [0.91x-1.05x] | 3.528 | 4.223 | 11 |
| `t2_binpack_44` | 58 | possible | no detectable effect | 1.02x [0.95x-1.09x] | 1.056 | 1.014 | 11 |
| `t2_setcover_50` | 70 | possible | no detectable effect | 0.95x [0.87x-1.04x] | 0.171 | 0.194 | 11 |
| `t2_mad_g2_i8` | 72 | possible | no detectable effect | 1.04x [0.98x-1.11x] | 0.147 | 0.141 | 11 |
| `t2_mad_g3_i9` | 108 | possible | no detectable effect | 0.99x [0.89x-1.09x] | 0.149 | 0.135 | 11 |
| `t2_mad_g4_i12` | 156 | possible | no detectable effect | 1.05x [0.97x-1.15x] | 0.348 | 0.318 | 11 |
| `t2_mad_rand_g2_i8` | 72 | possible | no detectable effect | 0.96x [0.88x-1.05x] | 3.087 | 3.801 | 11 |
| `t2_mad_rand_g3_i9` | 108 | possible | no detectable effect | 0.99x [0.97x-1.01x] | 17.362 | 17.492 | 11 |
| `t3_mkp_200` | 208 | possible | SIMD faster | 1.06x [1.00x-1.12x] | 23.662 | 23.751 | 5 |
| `t3_cflp_300` | 334 | possible | no detectable effect | 1.00x [0.97x-1.04x] | 6.633 | 6.344 | 5 |
| `t3_lotsizing_504` | 840 | possible | SIMD faster | 1.03x [1.01x-1.05x] | 84.812 | 82.225 | 5 |
| `t3_sched_1000` | 1100 | possible | no detectable effect | 1.04x [0.93x-1.17x] | 8.147 | 8.523 | 5 |
| `t3_mad_g5_i20` | 240 | possible | no detectable effect | 1.28x [1.00x-1.64x] | 0.639 | 0.488 | 5 |
| `t3_mad_g6_i30` | 354 | possible | no detectable effect | 1.14x [0.91x-1.43x] | 0.923 | 0.901 | 5 |
| `t3_mad_g10_i100` | 1340 | possible | no detectable effect | 0.97x [0.87x-1.08x] | 7.917 | 8.102 | 5 |
| `t3_mad_g4_i1000` | 5096 | possible | SIMD faster | 1.09x [1.03x-1.15x] | 31.722 | 29.526 | 5 |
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
| `t1_std_mip` | **0.01** (1 / 0) | 0.01 (1 / 0) | 0.00 (1) | 0.01 (3) | 0.002 | 64.00 | 58.00 |
| `t1_mip_float_obj` | **0.00** (1 / 0) | 0.01 (1 / 0) | 0.01 (1) | 0.01 (3) | 0.002 | 64.95 | 58.90 |
| `t1_whiskas` | **0.01** (1 / 0) | 0.01 (1 / 0) | 0.01 (1) | 0.00 (1) | 0.003 | 0.52 | 0.52 |
| `t1_furniture` | **0.02** (1 / 0) | 0.01 (1 / 0) | 0.02 (1) | 0.01 (1) | 0.003 | 1075.00 | 1075.00 |
| `t1_knapsack_12` | **0.11** (1 / 8) | 0.13 (2 / 8) | 0.18 (18) | 0.25 (35) | 0.009 | 513.24 | 578.65 |
| `t1_infeasible_mip` | **0.00** (0 / 0) | 0.00 (0 / 0) | 0.00 (0) | 0.00 (0) | 0.002 | 0.00 | 1.50 |
| `t1_mad_g2_i4` | **0.06** (1 / 0) | 0.04 (1 / 0) | 0.05 (1) | 0.55 (4) | 0.089 | 2400.00 | 2400.00 |
| `t1_mad_rand_g2_i4` | **0.49** (2 / 0) | 0.62 (12 / 0) | 0.59 (12) | 0.84 (109) | 0.111 | 4601.00 | 4257.00 |
| `t2_mkp_30` | **2.67** (5 / 9) | 3.36 (40 / 9) | 1.21 (51) | 1.14 (61) | 0.029 | 1917.24 | 1966.92 |
| `t2_mkp_50` | **5.19** (1 / 4) | 15.81 (2 / 4) | 6.17 (118) | 5.48 (111) | 0.047 | 2620.01 | 2648.37 |
| `t2_cflp_36` | **0.16** (1 / 2) | 0.27 (3 / 2) | 0.19 (7) | 0.18 (7) | 0.029 | 801.17 | 781.97 |
| `t2_cflp_49` | **0.32** (1 / 10) | 0.63 (4 / 10) | 0.32 (9) | 0.30 (9) | 0.036 | 909.02 | 827.30 |
| `t2_gap_45` | **0.88** (1 / 9) | 0.43 (1 / 9) | 1.87 (41) | 2.24 (60) | 0.029 | 195.18 | 178.04 |
| `t2_lotsizing_48` | **3.53** (2 / 37) | 7.44 (25 / 37) | 3.39 (162) | 3.83 (199) | 0.064 | 2245.81 | 2052.34 |
| `t2_binpack_44` | **1.06** (2 / 6) | 1.54 (5 / 6) | 9.43 (772) | 30.67 (1941) | 0.031 | 30.32 | 29.30 |
| `t2_setcover_50` | **0.17** (1 / 6) | 0.42 (2 / 6) | 0.72 (6) | 0.72 (6) | 0.046 | 58.10 | 56.84 |
| `t2_mad_g2_i8` | **0.15** (1 / 0) | 0.94 (8 / 0) | 0.84 (8) | 0.80 (9) | 0.110 | 2400.00 | 2400.00 |
| `t2_mad_g3_i9` | **0.15** (1 / 0) | 0.17 (2 / 0) | 0.17 (2) | 3.20 (13) | 0.255 | 4800.00 | 4800.00 |
| `t2_mad_g4_i12` | **0.35** (1 / 0) | 3.47 (22 / 0) | 3.29 (22) | 5.56 (23) | 0.361 | 8000.00 | 8000.00 |
| `t2_mad_rand_g2_i8` | **3.09** (43 / 0) | 3.17 (112 / 0) | 3.07 (112) | 3.88 (45) | 0.171 | 5975.00 | 5894.00 |
| `t2_mad_rand_g3_i9` | **17.36** (196 / 0) | 33.60 (188 / 0) | 33.49 (188) | 87.23 (682) | 0.296 | 7720.00 | 6060.00 |
| `t3_mkp_200` | **23.66** (250 / 14) | 113.22 (1135 / 16) | 234.63 (5000, `NodeLimit`) | 215.68 (5000, `NodeLimit`) | 0.132 | 12906.80 | 12955.46 |
| `t3_cflp_300` | **6.63** (1 / 28) | 19.79 (54 / 34) | 9.35 (116) | 9.84 (118) | 0.188 | 2187.30 | 2081.53 |
| `t3_lotsizing_504` | **84.81** (2 / 206) | 126.53 (376 / 206) | 250.02 (2697, `TimeLimit`) | 250.04 (2797, `TimeLimit`) | 0.774 | 13120.44 | 10518.99 |
| `t3_sched_1000` | **8.15** (31 / 55) | 28.94 (87 / 53) | 250.12 (1643, `TimeLimit`) | 250.15 (1642, `TimeLimit`) | 0.240 | 46818.28 | 46971.09 |
| `t3_mad_g5_i20` | **0.64** (1 / 0) | 3.36 (17 / 0) | 3.02 (17) | 0.56 (1) | 0.693 | 12000.00 | 12000.00 |
| `t3_mad_g6_i30` | **0.92** (1 / 0) | 9.53 (58 / 0) | 8.68 (58) | 14.62 (74) | 1.695 | 16800.00 | 16800.00 |
| `t3_mad_g10_i100` | **7.92** (2 / 0) | 24.10 (25 / 0) | 20.61 (25) | 250.40 (153, `TimeLimit`) | 2.874 | 88000.00 | 88000.00 |
| `t3_mad_g4_i1000` | **31.72** (1 / 0) | 34.68 (2 / 0) | 37.52 (2) | 250.12 (9, `TimeLimit`) | 60.324 | 208000.00 | 208000.00 |
<!-- END GENERATED:FULL_CHECKPOINT_TABLE -->

## 6. Linear Sum Assignment (`goblin/assign` vs. `scipy.optimize.linear_sum_assignment`)

The 22-family synthetic Linear Sum Assignment corpus (`testdata/assign_corpus/manifest.json`; 11 randomized trials per family for Tiers 1-2 and 5 for Tier 3, 200 instances in total) compares pure-Go `assign.LinearSumFlat` against SciPy's C++ `rectangular_lsap` extension in warm state on bit-identical `float64` cost matrices, timing `linear_sum_assignment` without post-solve NumPy array gather overhead.

### 6.1 Aggregate LSAP Tier Summary

<!-- BEGIN GENERATED:ASSIGN_TIER_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `SciPy Solve / goblin` GeoMean [Clustered 95% CI] | Pooled Trial `SciPy Solve / goblin` | Equal-Family `SciPy Total / goblin` | `goblin` Solve Trial (Med) Sum (ms) | SciPy Solve Trial (Med) Sum (ms) | Per-Instance `SciPy Solve / goblin` Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Micro/Small (`N <= 32`) | 6 (66) | **1.53x** [1.18x-1.98x] | 1.53x | 4.65x | 0.219 (0.0190) | 0.318 (0.0290) | 1.54x [0.65x-2.79x] |
| Tier 2: Medium / Target p90 (`64 <= N <= 256`) | 9 (99) | **3.05x** [1.87x-4.96x] | 3.05x | 2.99x | 9.296 (0.802) | 34.489 (3.126) | 2.66x [1.22x-18.53x] |
| Tier 3: Large Tail (`500 <= N <= 2000`) | 7 (35) | **2.73x** [1.77x-4.19x] | 2.73x | 3.62x | 260.106 (52.563) | 1049.362 (212.722) | 2.41x [1.42x-5.81x] |
| Square families ($m = n$) | 16 (146) | **2.77x** [2.02x-3.79x] | 2.73x | 3.86x | 264.531 (52.468) | 1073.086 (213.872) | 2.36x [1.04x-18.53x] |
| Rectangular families ($m \neq n$, wide and tall) | 6 (54) | **1.73x** [1.25x-2.41x] | 1.63x | 2.94x | 5.090 (0.915) | 11.083 (2.005) | 1.87x [0.65x-2.56x] |
| Degenerate / structured (ties, rank-1, geometric, sparse) | 7 (65) | **2.35x** [1.13x-4.92x] | 2.52x | 2.98x | 37.341 (6.602) | 67.390 (11.338) | 1.86x [1.04x-18.53x] |
| **All 22 synthetic LSAP families** | 22 (200) | **2.44x** [1.90x-3.13x] | 2.38x | 3.58x | 269.621 (53.384) | 1084.168 (215.877) | 2.05x [0.65x-18.53x] |
<!-- END GENERATED:ASSIGN_TIER_SUMMARY_TABLE -->

### 6.2 Full 22-Family LSAP Pipeline Comparison

<!-- BEGIN GENERATED:ASSIGN_PIPELINE_TABLE -->
| Problem ID | Shape ($m \times n$) | Family | Paired `SciPy Solve / goblin` | GoSolve Med (ms) | SciPySolve Med (ms) | GoTotal Med (ms) | SciPyTotal Med (ms) | Go Solve Mean $\pm$ SD (ms) | SciPy Solve Mean $\pm$ SD (ms) | Trial 0 Obj | Parity |
| :--- | :---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `a1_canon_4x4` | $4 \times 4$ | `canonical` | **2.23x** | 0.0004 | 0.0010 | 0.0005 | 0.0123 | $0.0005 \pm 0.0001$ | $0.0011 \pm 0.0002$ | 275.00 | `OK` |
| `a1_unif_10x10` | $10 \times 10$ | `uniform` | **1.51x** | 0.0016 | 0.0024 | 0.0018 | 0.0104 | $0.0016 \pm 0.0004$ | $0.0024 \pm 0.0005$ | 18107.93 | `OK` |
| `a1_ties_20x20` | $20 \times 20$ | `integer_ties` | **1.66x** | 0.0035 | 0.0061 | 0.0045 | 0.0156 | $0.0040 \pm 0.0016$ | $0.0063 \pm 0.0014$ | 4.00 | `OK` |
| `a1_wide_16x32` | $16 \times 32$ | `wide` | **1.12x** | 0.0037 | 0.0041 | 0.0050 | 0.0144 | $0.0036 \pm 0.0010$ | $0.0040 \pm 0.0008$ | 5044.66 | `OK` |
| `a1_tall_32x16` | $32 \times 16$ | `tall` | **1.21x** | 0.0037 | 0.0044 | 0.0051 | 0.0152 | $0.0037 \pm 0.0009$ | $0.0045 \pm 0.0008$ | 2840.65 | `OK` |
| `a1_sparse_24x24` | $24 \times 24$ | `sparse` | **1.66x** | 0.0062 | 0.0109 | 0.0104 | 0.0323 | $0.0064 \pm 0.0016$ | $0.0106 \pm 0.0018$ | 2261.00 | `OK` |
| `a2_unif_64x64` | $64 \times 64$ | `uniform` | **2.48x** | 0.0293 | 0.0737 | 0.0378 | 0.103 | $0.0309 \pm 0.0136$ | $0.0719 \pm 0.0108$ | 16825.55 | `OK` |
| `a2_unif_100x100` | $100 \times 100$ | `uniform` | **3.28x** | 0.0570 | 0.185 | 0.0764 | 0.238 | $0.0562 \pm 0.0062$ | $0.185 \pm 0.0269$ | 15794.03 | `OK` |
| `a2_ties_100x100` | $100 \times 100$ | `integer_ties` | **2.27x** | 0.0478 | 0.103 | 0.0721 | 0.152 | $0.0460 \pm 0.0035$ | $0.105 \pm 0.0149$ | 1.00 | `OK` |
| `a2_geom_100x100` | $100 \times 100$ | `geometric` | **1.73x** | 0.138 | 0.237 | 0.178 | 0.295 | $0.150 \pm 0.0452$ | $0.257 \pm 0.0639$ | 610058.93 | `OK` |
| `a2_rank1_100x100` | $100 \times 100$ | `rank1` | **14.03x** | 0.0603 | 0.786 | 0.0756 | 0.868 | $0.0567 \pm 0.0079$ | $0.789 \pm 0.0311$ | 20173201.47 | `OK` |
| `a2_wide_80x200` | $80 \times 200$ | `wide` | **2.00x** | 0.0365 | 0.0697 | 0.0630 | 0.142 | $0.0355 \pm 0.0032$ | $0.0713 \pm 0.0079$ | 3410.92 | `OK` |
| `a2_tall_200x80` | $200 \times 80$ | `tall` | **1.95x** | 0.0404 | 0.0813 | 0.0674 | 0.153 | $0.0423 \pm 0.0084$ | $0.0814 \pm 0.0073$ | 4329.48 | `OK` |
| `a2_max_128x128` | $128 \times 128$ | `maximize` | **3.38x** | 0.0838 | 0.281 | 0.110 | 0.363 | $0.0855 \pm 0.0122$ | $0.287 \pm 0.0309$ | 1233885.41 | `OK` |
| `a2_unif_256x256` | $256 \times 256$ | `uniform` | **3.81x** | 0.309 | 1.309 | 0.455 | 1.725 | $0.342 \pm 0.0622$ | $1.287 \pm 0.119$ | 14858.73 | `OK` |
| `a3_unif_500x500` | $500 \times 500$ | `uniform` | **4.11x** | 1.242 | 5.397 | 1.672 | 8.245 | $1.336 \pm 0.202$ | $5.456 \pm 0.413$ | 16720.22 | `OK` |
| `a3_ties_500x500` | $500 \times 500$ | `integer_ties` | **1.64x** | 0.941 | 1.511 | 1.496 | 4.339 | $0.926 \pm 0.0421$ | $1.517 \pm 0.0456$ | 0.00 | `OK` |
| `a3_geom_500x500` | $500 \times 500$ | `geometric` | **1.61x** | 5.406 | 8.684 | 5.650 | 10.837 | $5.963 \pm 2.209$ | $9.391 \pm 2.699$ | 1396753.69 | `OK` |
| `a3_wide_250x1000` | $250 \times 1000$ | `wide` | **2.35x** | 0.374 | 0.835 | 0.758 | 4.270 | $0.370 \pm 0.0382$ | $0.868 \pm 0.0741$ | 2515.07 | `OK` |
| `a3_tall_1000x250` | $1000 \times 250$ | `tall` | **2.16x** | 0.457 | 1.010 | 0.886 | 4.313 | $0.460 \pm 0.0254$ | $0.993 \pm 0.0322$ | 2394.37 | `OK` |
| `a3_unif_1000x1000` | $1000 \times 1000$ | `uniform` | **4.57x** | 6.714 | 29.753 | 8.697 | 39.159 | $6.606 \pm 0.530$ | $30.216 \pm 2.525$ | 16203.23 | `OK` |
| `a3_unif_2000x2000` | $2000 \times 2000$ | `uniform` | **4.47x** | 37.430 | 165.532 | 44.861 | 214.565 | $36.361 \pm 5.225$ | $161.431 \pm 9.853$ | 16450.52 | `OK` |
<!-- END GENERATED:ASSIGN_PIPELINE_TABLE -->

### 6.3 LSAP Scalar vs. `GOEXPERIMENT=simd` (`AllAbsLE64`, `MinReducedSkip64`, `InitReducedRow64`, and `Min2ReducedRow64`)

<!-- BEGIN GENERATED:ASSIGN_SIMD_SUMMARY -->
- **Negative controls** (`max(rows, cols) < 32` with no `>= 8x8` tall transpose and either fused square `Minimize` non-sparse path or `rows * cols < 32`, so no AVX2 kernel runs): 0 of 3 have a 95% interval excluding 1.
- **Instances where AVX2 kernels run** (`max(rows, cols) >= 32`, tall `rows > cols` with `>= 8x8`, or fallback `AllAbsLE64`/`ValidateAndNegate64` at `rows * cols >= 32`): 16 faster, 1 slower, 2 with no detectable effect, out of 19.
<!-- END GENERATED:ASSIGN_SIMD_SUMMARY -->

<!-- BEGIN GENERATED:ASSIGN_SIMD_TABLE -->
| Problem ID | Shape ($m \times n$) | `max(m, n)` | AVX2 kernels reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | :---: | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `a1_canon_4x4` | $4 \times 4$ | 4 | no (control) | identical source | 0.95x [0.90x-1.00x] | 0.0004 | 0.0005 | 11 |
| `a1_unif_10x10` | $10 \times 10$ | 10 | no (control) | identical source | 0.99x [0.94x-1.03x] | 0.0016 | 0.0016 | 11 |
| `a1_ties_20x20` | $20 \times 20$ | 20 | no (control) | identical source | 0.93x [0.72x-1.22x] | 0.0035 | 0.0037 | 11 |
| `a1_wide_16x32` | $16 \times 32$ | 32 | possible | no detectable effect | 1.13x [1.00x-1.28x] | 0.0037 | 0.0034 | 11 |
| `a1_tall_32x16` | $32 \times 16$ | 32 | possible | SIMD faster | 1.14x [1.09x-1.19x] | 0.0037 | 0.0032 | 11 |
| `a1_sparse_24x24` | $24 \times 24$ | 24 | possible | SIMD slower | 0.93x [0.90x-0.96x] | 0.0062 | 0.0066 | 11 |
| `a2_unif_64x64` | $64 \times 64$ | 64 | possible | SIMD faster | 1.36x [1.18x-1.57x] | 0.0293 | 0.0233 | 11 |
| `a2_unif_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.26x [1.10x-1.43x] | 0.0570 | 0.0434 | 11 |
| `a2_ties_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.60x [1.50x-1.72x] | 0.0478 | 0.0305 | 11 |
| `a2_geom_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.68x [1.61x-1.75x] | 0.138 | 0.0883 | 11 |
| `a2_rank1_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.21x [1.15x-1.29x] | 0.0603 | 0.0478 | 11 |
| `a2_wide_80x200` | $80 \times 200$ | 200 | possible | no detectable effect | 1.13x [0.97x-1.31x] | 0.0365 | 0.0304 | 11 |
| `a2_tall_200x80` | $200 \times 80$ | 200 | possible | SIMD faster | 1.25x [1.05x-1.48x] | 0.0404 | 0.0321 | 11 |
| `a2_max_128x128` | $128 \times 128$ | 128 | possible | SIMD faster | 1.30x [1.09x-1.55x] | 0.0838 | 0.0577 | 11 |
| `a2_unif_256x256` | $256 \times 256$ | 256 | possible | SIMD faster | 1.55x [1.44x-1.66x] | 0.309 | 0.218 | 11 |
| `a3_unif_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 1.63x [1.54x-1.74x] | 1.242 | 0.752 | 5 |
| `a3_ties_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.44x [2.14x-2.77x] | 0.941 | 0.380 | 5 |
| `a3_geom_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.53x [2.34x-2.72x] | 5.406 | 2.058 | 5 |
| `a3_wide_250x1000` | $250 \times 1000$ | 1000 | possible | SIMD faster | 1.87x [1.69x-2.07x] | 0.374 | 0.210 | 5 |
| `a3_tall_1000x250` | $1000 \times 250$ | 1000 | possible | SIMD faster | 1.59x [1.40x-1.79x] | 0.457 | 0.295 | 5 |
| `a3_unif_1000x1000` | $1000 \times 1000$ | 1000 | possible | SIMD faster | 1.63x [1.43x-1.84x] | 6.714 | 3.927 | 5 |
| `a3_unif_2000x2000` | $2000 \times 2000$ | 2000 | possible | SIMD faster | 1.41x [1.26x-1.57x] | 37.430 | 24.262 | 5 |
<!-- END GENERATED:ASSIGN_SIMD_TABLE -->

## 7. Production Binary Footprint and Linker Dead-Code Elimination

Standalone `CGO_ENABLED=0` binaries compiled across the four canonical `goblin/assign` and `goblin` build profiles (`bench/results/goblin_binary_size.json`), verifying that unreferenced `WithCertified`, `WithVIPRTrace`, `encoding/json`, and (in `goblin/assign`) `math/big` symbols are eliminated by the Go linker:

<!-- BEGIN GENERATED:BINARY_SIZE_TABLE -->
| Profile | Default Raw / Stripped (KiB) | `GOEXPERIMENT=simd` Raw / Stripped (KiB) | Stripped Delta vs. Default | `goblin` Text (KiB) | `math/big` Syms | `encoding/json` Syms | `VIPR` Syms | `Certif` Syms |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `assign` default (`LinearSum` + `SolveInto`) | 2822.7 / **1768.2** | 2858.1 / **1832.2** | baseline | 118.7 | `0` | `0` | `0` | `0` |
| `assign` certified (`+ assign.WithCertified(true)`) | 2942.9 / **1844.2** | 2980.7 / **1916.2** | +76.0 KiB (+4.3%) | 177.2 | `0` | `0` | `0` | `17` |
| `goblin` default (`Model.Solve`, `DefaultOptions`) | 6060.7 / **3868.2** | 5941.2 / **3888.2** | baseline | 1223.4 | `131` | `0` | `0` | `0` |
| `goblin` certified + VIPR (`+ WithCertified + WithVIPRTrace`) | 7650.5 / **4944.2** | 7501.6 / **4964.2** | +1076.0 KiB (+27.8%) | 1861.0 | `160` | `0` | `242` | `21` |
<!-- END GENERATED:BINARY_SIZE_TABLE -->

## 8. Combinatorial Group-Item Allocation (Automatic `Model.Solve` Dispatch vs. Pure Branch-and-Cut)

The 13-family combinatorial MAD corpus (`testdata/mad_corpus/manifest.json`; 131 randomized trials across the `pmad_base_g10_i2` base instance with exact Trial-0 optimum `24137`, 8 PMAD families across $G \in \{6, 10, 20\}$, $I \in \{4..12\}$, and $\lambda \in \{0.25, 1.0\}$, plus 4 random-weight controls) evaluates default `Model.Solve` (automatic algebraic MAD detection routed to `internal/mad`, alongside internal `StrategyDP` and `StrategyBruteForce` breakdowns when DFS states are at most `250,000`) against 250 ms-capped pure Branch-and-Cut (`WithCombinatorialSearch(false)` on `BackendGo`, in-process `BackendCBC`, and Python `PuLP + CBC` subprocess execution) with `1e-9` combinatorial parity and `[BestBound, Incumbent]` containment.

### 8.1 Aggregate Combinatorial MAD Summary

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Auto Trial (Med) Sum (ms) | DP Trial (Med) Sum (ms) | DFS Trial (Med) Sum (ms) | MILP Go Trial (Med) Sum (ms) [Opt] | In-Process CBC Trial (Med) Sum (ms) [Opt] | Python PuLP+CBC Trial (Med) Sum (ms) [Opt] | Equal-Family `MILP Go / Auto` [95% CI] | Equal-Family `CBC / Auto` [95% CI] | Equal-Family `Python / Auto` [95% CI] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| PMAD base (`G = 10, I = 2`) | 1 (11) | 0.382 (0.0340) | 0.111 (0.0093) | 1.019 (0.0925) | 915.3 (17.0) [8/11] | 744.1 (66.6) [11/11] | 1663.4 (186.7) [11/11] | **818.2x** | **1776.5x** | **3610.8x** |
| PMAD small & medium (`I <= 10`) | 6 (66) | 94.449 (8.579) | 92.485 (8.399) | 398.412 (35.930) [2/6] | 15677.7 (1500.7) [9/66] | 12847.3 (1171.8) [27/66] | 16192.9 (1470.2) [23/66] | **435.0x** [81.6x-2318.8x] | **316.8x** [86.7x-1158.1x] | **445.7x** [94.0x-2114.0x] |
| PMAD large (`I = 12`) | 2 (10) | 292.151 (58.039) | 290.279 (57.767) | skip (>250k) | 2501.5 (500.3) [0/10] | 2552.3 (509.3) [0/10] | 2779.3 (556.0) [0/10] | **9.2x** [0.1x-1314.2x] | **9.4x** [0.1x-1156.1x] | **10.2x** [0.1x-907.6x] |
| Random-weight MAD controls (`I <= 12`) | 4 (44) | 4.858 (0.439) | 4.202 (0.372) | 298.478 (26.987) | 2227.3 (261.1) [39/44] | 3920.6 (374.5) [35/44] | 5104.7 (516.4) [34/44] | **124.2x** [22.3x-690.9x] | **610.6x** [273.2x-1364.5x] | **1197.8x** [529.8x-2708.1x] |
| **All 13 combinatorial MAD families** | 13 (131) | 391.839 (67.091) | 387.077 (66.547) | 697.909 (63.009) [7/13] | 21321.9 (2279.1) [56/131] | 20064.3 (2122.2) [73/131] | 25740.4 (2729.4) [68/131] | **171.6x** [55.7x-529.1x] | **257.7x** [88.5x-750.6x] | **397.1x** [117.7x-1340.4x] |
<!-- END GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->

### 8.2 Full 13-Family Combinatorial MAD Pipeline Comparison

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
| Problem ID | $G \times I \times T$ | $\lambda$ | Auto Strategy | Auto Med (ms) | DP Med (ms) | DFS Med (ms) | MILP Go 250 ms | In-Process CBC 250 ms | Python PuLP+CBC 250 ms | Trial 0 Obj | Parity |
| :--- | :---: | ---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `pmad_base_g10_i2` | $10 \times 2 \times 6$ | 1.00 | `DP` | 0.0340 | 0.0093 | 0.0925 | 17.02 (8/11 opt) | 66.58 (`Optimal`) | 186.74 (`Optimal`) | 24137.0 | `OK` |
| `pmad_g6_i6_lam025` | $6 \times 6 \times 6$ | 0.25 | `DP` | 0.113 | 0.0857 | 26.995 | 250.03 (5/11 opt) | 103.02 (`Optimal`) | 183.17 (`Optimal`) | 13259.5 | `OK` |
| `pmad_g6_i10_lam10` | $6 \times 10 \times 6$ | 1.00 | `DP` | 2.679 | 2.716 | skip (>250k) | 250.10 (`TimeLimit`) | 252.44 (1/11 opt) | 275.38 (`TimeLimit`) | 14018.0 | `OK` |
| `pmad_g6_i12_lam025` | $6 \times 12 \times 6$ | 0.25 | `DP` | 18.314 | 18.237 | skip (>250k) | 250.09 (`TimeLimit`) | 252.06 (`TimeLimit`) | 267.79 (`TimeLimit`) | 9787.0 | `OK` |
| `pmad_g10_i4_lam025` | $10 \times 4 \times 6$ | 0.25 | `DP` | 0.0634 | 0.0334 | 8.935 | 250.07 (4/11 opt) | 55.50 (`Optimal`) | 153.60 (`Optimal`) | 23954.0 | `OK` |
| `pmad_g10_i8_lam10` | $10 \times 8 \times 6$ | 1.00 | `DP` | 0.765 | 0.717 | skip (>250k) | 250.17 (`TimeLimit`) | 253.20 (3/11 opt) | 283.95 (`TimeLimit`) | 21928.0 | `OK` |
| `pmad_g10_i10_lam025` | $10 \times 10 \times 6$ | 0.25 | `DP` | 4.650 | 4.585 | skip (>250k) | 250.21 (`TimeLimit`) | 252.91 (1/11 opt) | 285.29 (1/11 opt) | 22570.0 | `OK` |
| `pmad_g20_i6_lam10` | $20 \times 6 \times 6$ | 1.00 | `DP` | 0.308 | 0.262 | skip (>250k) | 250.15 (`TimeLimit`) | 254.77 (`TimeLimit`) | 288.83 (`TimeLimit`) | 43530.0 | `OK` |
| `pmad_g20_i12_lam10` | $20 \times 12 \times 6$ | 1.00 | `DP` | 39.725 | 39.529 | skip (>250k) | 250.19 (`TimeLimit`) | 257.21 (`TimeLimit`) | 288.22 (`TimeLimit`) | 38256.0 | `OK` |
| `mad_comb_rand_g2_i4` | $2 \times 4 \times 6$ | 0.00 | `BruteForce` | 0.0148 | 0.0039 | 0.0022 | 0.56 (`Optimal`) | 10.64 (`Optimal`) | 35.58 (`Optimal`) | 4601.0 | `OK` |
| `mad_comb_rand_g2_i8` | $2 \times 8 \times 6$ | 0.00 | `BruteForce` | 0.0399 | 0.0314 | 0.0184 | 3.19 (`Optimal`) | 12.61 (`Optimal`) | 46.03 (`Optimal`) | 5975.0 | `OK` |
| `mad_comb_rand_g3_i9` | $3 \times 9 \times 6$ | 0.00 | `DP` | 0.0664 | 0.0436 | 0.256 | 17.42 (`Optimal`) | 99.85 (`Optimal`) | 170.07 (`Optimal`) | 7720.0 | `OK` |
| `mad_comb_rand_g4_i12` | $4 \times 12 \times 6$ | 0.00 | `DP` | 0.318 | 0.293 | 26.710 | 239.88 (6/11 opt) | 251.43 (2/11 opt) | 264.70 (1/11 opt) | 7905.0 | `OK` |
<!-- END GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
