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
- **Unified telemetry source**: fingerprint `226fceb6c5dcabb1` (working tree on top of commit `0ae985065b6786326ceaa664d80a1dd44b32cf5b`), Go toolchains default `go1.27.3-X:nodwarf5` and SIMD `go1.27.3-X:simd`, Linux kernel `6.18.64-gentoo-r1-x86_64`; the documentation gate rejects any telemetry file whose commit, fingerprint, toolchain SIMD mode, or kernel differs.
- **CPU affinity**: goblin `2`; Python + CBC `2`; Python + SciPy `2`.
- **Python MILP reference**: PuLP `4.2.0`, `CBC devel (git:c1c171ec)` (`cbc`, SHA-256 `0be2af228dd0056d`, `ratioGap=1e-6`, `allowableGap=1e-6`).
- **Python LSAP reference**: SciPy `1.18.1` (`scipy.optimize.linear_sum_assignment`, C++ `rectangular_lsap`), NumPy `2.5.4`.
- **CBC subprocess spawn floor**: 7.13 ms median on a 1-variable MILP and 7.00 ms median on a 1-variable LP (measured separately for provenance; summary tables report unadjusted wall times and paired ratios without floor subtraction).
- **goblin `WithCBC()` backend**: COIN-OR CBC/CLP `devel` (commit `c1c171ec`, vendored in `third_party/Cbc` and built with `-O3 -DNDEBUG`), linked in-process through `cgo` when built with `-tags cbc` (`gb.WithCBC()`). Both Python `PuLP + CBC` and in-process `BackendCBC` run the same `c1c171ec` solver stack at matching `1e-6` relative and absolute MIP gap tolerances; untouched default settings map `MaxCutPasses` to `passC = 30` on `BackendCBC`, neither backend caps nodes by default, and both honor explicit `WithMaxNodes` and `WithMaxCutPasses` overrides.
<!-- END GENERATED:PROVENANCE -->

## 2. Aggregate Workload Tier Summary

Tier 1 micro-models are dominated by Python subprocess spawn overhead, and the planted-gap MAD family is constructed so that root heuristics close the gap without branching; the bold row isolates solver-dominated Tier 2 and Tier 3 non-planted MILPs across paired trial instances.

<!-- BEGIN GENERATED:TIER_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `Py / Go` GeoMean [Clustered 95% CI] | Pooled Trial `Py / Go` | Equal-Family `Go / CBC` | `Go` Trial (Med) Sum (ms) | `CBC` Trial (Med) Sum (ms) | `Py` Trial (Med) Sum (ms) | Per-Instance `Py / Go` Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Canonical micro-models (`N <= 26`, spawn-dominated) | 10 (110) | **404.02x** [178.40x-914.99x] | 404.02x | 0.05x | 8.7 (0.7) | 148.8 (13.8) | 1126.5 (105.0) | 610.11x [41.27x-2837.91x] |
| Tier 2: Target p90 MILPs (`30 <= N <= 84`) | 13 (143) | **19.85x** [11.76x-33.52x] | 19.85x | 0.18x | 547.0 (36.2) | 1687.8 (149.5) | 4413.2 (426.2) | 22.49x [1.23x-156.80x] |
| Tier 3: Large tail MILPs (`145 <= N <= 4036`) | 8 (40) | **9.48x** [4.55x-19.76x] | 9.48x | 0.27x | 896.1 (169.2) | 2524.1 (514.4) | 6300.4 (1078.1) | 9.46x [1.09x-70.45x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **12.48x** [7.31x-21.31x] | 13.76x | 0.22x | 1119.8 (158.1) | 2875.2 (377.3) | 6878.4 (997.0) | 13.19x [1.23x-156.80x] |
| Tier 3 non-MAD MILPs | 4 (20) | **7.34x** [1.24x-43.42x] | 7.34x | 0.30x | 581.8 (122.7) | 1245.7 (232.6) | 2835.7 (604.2) | 5.13x [1.42x-70.45x] |
| Planted-gap MAD family (zero root LP gap by design) | 8 (64) | **26.83x** [11.52x-62.53x] | 36.01x | 0.18x | 324.2 (47.3) | 1349.0 (287.8) | 3946.3 (517.4) | 45.28x [1.09x-156.34x] |
| Random-weight MAD (negative controls) | 3 (33) | **15.97x** [0.73x-347.62x] | 15.97x | 0.19x | 321.4 (21.9) | 945.1 (93.4) | 2269.9 (249.4) | 15.57x [1.23x-115.82x] |
| All non-planted families (Tiers 1-3) | 23 (229) | **51.24x** [21.09x-124.52x] | 62.82x | 0.12x | 1127.6 (158.8) | 3011.7 (390.0) | 7893.8 (1091.8) | 44.38x [1.23x-2837.91x] |
| All 31 synthetic corpus families | 31 (293) | **43.37x** [22.02x-85.40x] | 55.63x | 0.13x | 1451.8 (206.2) | 4360.7 (677.7) | 11840.1 (1609.3) | 44.79x [1.09x-2837.91x] |
<!-- END GENERATED:TIER_SUMMARY_TABLE -->

### 2.1 Pure-Go vs. In-Process C++ CBC Aggregate Summary

Comparing `BackendGo` directly against in-process `BackendCBC` removes Python MPS formatting and subprocess spawn overhead across the same five workload subsets:

<!-- BEGIN GENERATED:CBC_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `BackendCBC / BackendGo` Total [Clustered 95% CI] | Equal-Family `BackendCBC / BackendGo` Solve [Clustered 95% CI] | `BackendGo` Trial (Med) Sum (ms) | `BackendCBC` Trial (Med) Sum (ms) | Per-Instance `CBC / Go` Total Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Micro-models (`N <= 26`) | 10 (110) | **20.67x** [8.37x-51.04x] | **40.42x** [12.77x-127.94x] | 8.7 (0.7) | 148.8 (13.8) | 16.33x [2.74x-135.62x] |
| Tier 2: Medium MILPs (`30 <= N <= 84`) | 13 (143) | **5.51x** [4.00x-7.59x] | **6.13x** [4.22x-8.91x] | 547.0 (36.2) | 1687.8 (149.5) | 5.73x [0.51x-41.96x] |
| Tier 3: Large MILPs (`145 <= N <= 4036`) | 8 (40) | **3.64x** [2.08x-6.38x] | **4.09x** [2.21x-7.55x] | 896.1 (169.2) | 2524.1 (514.4) | 3.52x [0.40x-13.66x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **4.56x** [3.09x-6.71x] | **4.80x** [3.15x-7.31x] | 1119.8 (158.1) | 2875.2 (377.3) | 5.07x [0.51x-41.96x] |
| All 31 synthetic families | 31 (293) | **7.59x** [5.06x-11.37x] | **10.15x** [6.02x-17.10x] | 1451.8 (206.2) | 4360.7 (677.7) | 7.11x [0.40x-135.62x] |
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
| `t1_std_lp` | 3 | 3 | **704.4x** [481.2x-875.9x] | 0.01 | 7.02 | 0.00 | 6.95 | 0.005 | 0.069 | `OK` |
| `t1_std_lp_max` | 3 | 3 | **713.8x** [555.9x-1092.6x] | 0.01 | 7.10 | 0.00 | 7.03 | 0.005 | 0.068 | `OK` |
| `t1_std_mip` | 3 | 3 | **643.6x** [486.1x-934.7x] | 0.01 | 7.49 | 0.01 | 7.43 | 0.006 | 0.061 | `OK` |
| `t1_mip_float_obj` | 3 | 3 | **1008.7x** [828.0x-1198.3x] | 0.01 | 7.99 | 0.00 | 7.93 | 0.003 | 0.068 | `OK` |
| `t1_whiskas` | 6 | 5 | **583.0x** [390.0x-759.6x] | 0.01 | 6.71 | 0.01 | 6.64 | 0.006 | 0.086 | `OK` |
| `t1_furniture` | 2 | 3 | **299.4x** [85.7x-1168.6x] | 0.02 | 8.37 | 0.02 | 8.31 | 0.004 | 0.064 | `OK` |
| `t1_knapsack_12` | 12 | 3 | **102.3x** [52.9x-332.1x] | 0.11 | 9.42 | 0.10 | 9.33 | 0.008 | 0.098 | `OK` |
| `t1_infeasible_mip` | 2 | 1 | **2454.8x** [2186.8x-2837.9x] | 0.00 | 7.00 | 0.00 | 6.94 | 0.002 | 0.059 | `OK` |
| `t1_mad_g2_i4` | 26 | 34 | **122.4x** [65.1x-156.3x] | 0.08 | 10.14 | 0.05 | 9.92 | 0.028 | 0.231 | `OK` |
| `t1_mad_rand_g2_i4` | 26 | 34 | **66.1x** [41.3x-115.8x] | 0.49 | 33.76 | 0.46 | 33.52 | 0.028 | 0.239 | `OK` |
| `t2_mkp_30` | 30 | 6 | **10.5x** [5.3x-15.1x] | 2.47 | 29.67 | 2.44 | 29.48 | 0.019 | 0.189 | `OK` |
| `t2_mkp_50` | 50 | 8 | **5.1x** [2.6x-32.2x] | 5.24 | 17.53 | 5.20 | 17.26 | 0.035 | 0.267 | `OK` |
| `t2_cflp_36` | 36 | 11 | **55.3x** [22.5x-156.8x] | 0.18 | 10.46 | 0.16 | 10.27 | 0.020 | 0.180 | `OK` |
| `t2_cflp_49` | 49 | 13 | **31.8x** [19.8x-71.6x] | 0.41 | 11.21 | 0.37 | 10.98 | 0.035 | 0.220 | `OK` |
| `t2_gap_45` | 45 | 13 | **18.1x** [4.3x-70.0x] | 0.92 | 14.07 | 0.89 | 13.86 | 0.025 | 0.208 | `OK` |
| `t2_lotsizing_48` | 48 | 32 | **11.7x** [5.0x-31.6x] | 3.58 | 68.09 | 3.54 | 67.84 | 0.032 | 0.242 | `OK` |
| `t2_binpack_44` | 44 | 14 | **13.1x** [5.6x-24.7x] | 1.04 | 13.93 | 1.02 | 13.73 | 0.023 | 0.204 | `OK` |
| `t2_setcover_50` | 50 | 20 | **47.2x** [7.3x-126.7x] | 0.20 | 12.24 | 0.15 | 11.91 | 0.037 | 0.322 | `OK` |
| `t2_mad_g2_i8` | 34 | 38 | **61.8x** [52.6x-70.2x] | 0.17 | 10.44 | 0.13 | 10.14 | 0.035 | 0.303 | `OK` |
| `t2_mad_g3_i9` | 54 | 54 | **57.4x** [44.8x-70.6x] | 0.18 | 11.12 | 0.13 | 10.70 | 0.051 | 0.429 | `OK` |
| `t2_mad_g4_i12` | 84 | 72 | **27.5x** [20.7x-37.1x] | 0.45 | 11.84 | 0.33 | 11.20 | 0.113 | 0.626 | `OK` |
| `t2_mad_rand_g2_i8` | 34 | 38 | **9.1x** [3.8x-24.0x] | 3.97 | 47.21 | 3.88 | 46.92 | 0.046 | 0.307 | `OK` |
| `t2_mad_rand_g3_i9` | 54 | 54 | **6.8x** [1.2x-28.2x] | 17.41 | 168.42 | 17.33 | 167.98 | 0.071 | 0.438 | `OK` |
| `t3_mkp_200` | 200 | 8 | **4.3x** [3.3x-5.2x] | 23.27 | 115.84 | 23.18 | 115.23 | 0.090 | 0.611 | `OK` |
| `t3_cflp_300` | 300 | 34 | **31.9x** [7.5x-70.4x] | 6.50 | 250.31 | 6.39 | 249.39 | 0.116 | 0.919 | `OK` |
| `t3_lotsizing_504` | 504 | 336 | **2.4x** [1.4x-4.1x] | 84.32 | 156.61 | 84.05 | 154.74 | 0.242 | 1.886 | `OK` |
| `t3_sched_1000` | 1000 | 100 | **8.9x** [4.0x-15.0x] | 8.64 | 81.41 | 8.03 | 78.44 | 0.343 | 2.804 | `OK` |
| `t3_mad_g5_i20` | 145 | 95 | **24.0x** [18.8x-31.3x] | 0.80 | 18.81 | 0.53 | 17.69 | 0.252 | 1.039 | `OK` |
| `t3_mad_g6_i30` | 234 | 120 | **16.0x** [10.7x-23.0x] | 1.15 | 19.40 | 0.89 | 17.68 | 0.268 | 1.749 | `OK` |
| `t3_mad_g10_i100` | 1090 | 250 | **5.8x** [1.1x-15.3x] | 8.54 | 62.23 | 7.52 | 54.11 | 1.126 | 8.313 | `OK` |
| `t3_mad_g4_i1000` | 4036 | 1060 | **10.1x** [4.3x-24.4x] | 35.97 | 373.45 | 30.61 | 339.05 | 4.911 | 35.445 | `OK` |
<!-- END GENERATED:FULL_PIPELINE_TABLE -->

## 4. Scalar vs. `GOEXPERIMENT=simd` Build

Ratios are geometric means of per-trial `scalar / SIMD` solve times over the same instances, with 95% t-intervals on the log ratios. "Reachable" is a necessary condition only: the AVX2 `Dot64`/`Axpy64`/`Scale64` paths need a slice of length at least 32, which requires `n + m >= 32`.

<!-- BEGIN GENERATED:SIMD_SUMMARY -->
- **Negative controls** (`n + m < 32`, no AVX2 kernel can run): 3 of 8 have a 95% interval excluding 1. Observed shifts on these micro-models reflect binary code layout and run-to-run variance under `GOEXPERIMENT=simd`, not vector execution.
- **Instances where AVX2 can run**: 4 faster, 2 slower, 17 with no detectable effect, out of 23.
<!-- END GENERATED:SIMD_SUMMARY -->

<!-- BEGIN GENERATED:SIMD_EFFECT_TABLE -->
| Problem ID | `n + m` | AVX2 `Dot64`/`Axpy64` reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `t1_std_lp` | 6 | no (control) | identical source | 1.05x [0.97x-1.13x] | 0.004 | 0.004 | 11 |
| `t1_std_lp_max` | 6 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.20x [1.04x-1.37x] | 0.004 | 0.003 | 11 |
| `t1_std_mip` | 6 | no (control) | identical source | 1.10x [0.89x-1.37x] | 0.005 | 0.004 | 11 |
| `t1_mip_float_obj` | 6 | no (control) | identical source | 0.95x [0.83x-1.09x] | 0.004 | 0.004 | 11 |
| `t1_whiskas` | 11 | no (control) | identical source | 1.00x [0.98x-1.01x] | 0.005 | 0.005 | 11 |
| `t1_furniture` | 5 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.05x [1.01x-1.10x] | 0.016 | 0.015 | 11 |
| `t1_knapsack_12` | 15 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.93x [0.88x-0.97x] | 0.102 | 0.108 | 11 |
| `t1_infeasible_mip` | 3 | no (control) | identical source | 1.00x [0.95x-1.05x] | 0.000 | 0.000 | 11 |
| `t1_mad_g2_i4` | 60 | possible | SIMD slower | 0.93x [0.87x-0.99x] | 0.046 | 0.048 | 11 |
| `t1_mad_rand_g2_i4` | 60 | possible | SIMD slower | 0.99x [0.98x-1.00x] | 0.460 | 0.465 | 11 |
| `t2_mkp_30` | 36 | possible | no detectable effect | 0.96x [0.91x-1.01x] | 2.441 | 2.428 | 11 |
| `t2_mkp_50` | 58 | possible | no detectable effect | 1.01x [0.99x-1.02x] | 5.200 | 5.154 | 11 |
| `t2_cflp_36` | 47 | possible | no detectable effect | 1.00x [0.98x-1.01x] | 0.155 | 0.153 | 11 |
| `t2_cflp_49` | 62 | possible | no detectable effect | 0.98x [0.90x-1.08x] | 0.370 | 0.370 | 11 |
| `t2_gap_45` | 58 | possible | no detectable effect | 1.06x [0.93x-1.21x] | 0.885 | 0.885 | 11 |
| `t2_lotsizing_48` | 80 | possible | no detectable effect | 0.99x [0.97x-1.02x] | 3.543 | 3.556 | 11 |
| `t2_binpack_44` | 58 | possible | no detectable effect | 1.02x [0.98x-1.06x] | 1.020 | 1.028 | 11 |
| `t2_setcover_50` | 70 | possible | no detectable effect | 0.98x [0.91x-1.06x] | 0.148 | 0.158 | 11 |
| `t2_mad_g2_i8` | 72 | possible | no detectable effect | 1.04x [0.98x-1.10x] | 0.135 | 0.130 | 11 |
| `t2_mad_g3_i9` | 108 | possible | no detectable effect | 0.96x [0.87x-1.05x] | 0.125 | 0.129 | 11 |
| `t2_mad_g4_i12` | 156 | possible | SIMD faster | 1.11x [1.05x-1.18x] | 0.329 | 0.293 | 11 |
| `t2_mad_rand_g2_i8` | 72 | possible | no detectable effect | 1.04x [0.98x-1.10x] | 3.879 | 3.073 | 11 |
| `t2_mad_rand_g3_i9` | 108 | possible | no detectable effect | 1.02x [0.99x-1.04x] | 17.332 | 17.743 | 11 |
| `t3_mkp_200` | 208 | possible | SIMD faster | 1.07x [1.02x-1.11x] | 23.185 | 22.637 | 5 |
| `t3_cflp_300` | 334 | possible | no detectable effect | 1.02x [0.94x-1.09x] | 6.390 | 6.173 | 5 |
| `t3_lotsizing_504` | 840 | possible | SIMD faster | 1.06x [1.02x-1.10x] | 84.045 | 79.948 | 5 |
| `t3_sched_1000` | 1100 | possible | no detectable effect | 0.99x [0.90x-1.08x] | 8.025 | 8.372 | 5 |
| `t3_mad_g5_i20` | 240 | possible | no detectable effect | 1.13x [0.93x-1.36x] | 0.529 | 0.457 | 5 |
| `t3_mad_g6_i30` | 354 | possible | no detectable effect | 0.95x [0.74x-1.23x] | 0.885 | 0.812 | 5 |
| `t3_mad_g10_i100` | 1340 | possible | no detectable effect | 0.99x [0.87x-1.13x] | 7.523 | 7.776 | 5 |
| `t3_mad_g4_i1000` | 5096 | possible | SIMD faster | 1.09x [1.05x-1.14x] | 30.615 | 26.997 | 5 |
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
| `t1_knapsack_12` | **0.10** (1 / 8) | 0.12 (2 / 8) | 0.17 (18) | 0.24 (35) | 0.008 | 513.24 | 578.65 |
| `t1_infeasible_mip` | **0.00** (0 / 0) | 0.00 (0 / 0) | 0.00 (0) | 0.00 (0) | 0.001 | 0.00 | 1.50 |
| `t1_mad_g2_i4` | **0.05** (1 / 0) | 0.05 (1 / 0) | 0.09 (1) | 0.59 (4) | 0.087 | 2400.00 | 2400.00 |
| `t1_mad_rand_g2_i4` | **0.46** (2 / 0) | 0.59 (12 / 0) | 0.59 (12) | 0.82 (109) | 0.104 | 4601.00 | 4257.00 |
| `t2_mkp_30` | **2.44** (5 / 9) | 3.28 (40 / 9) | 1.19 (51) | 1.11 (61) | 0.030 | 1917.24 | 1966.92 |
| `t2_mkp_50` | **5.20** (1 / 4) | 15.10 (2 / 4) | 5.80 (118) | 5.32 (111) | 0.047 | 2620.01 | 2648.37 |
| `t2_cflp_36` | **0.16** (1 / 2) | 0.24 (3 / 2) | 0.18 (7) | 0.18 (7) | 0.027 | 801.17 | 781.97 |
| `t2_cflp_49` | **0.37** (1 / 10) | 0.70 (4 / 10) | 0.34 (9) | 0.34 (9) | 0.041 | 909.02 | 827.30 |
| `t2_gap_45` | **0.89** (1 / 9) | 0.44 (1 / 9) | 1.81 (41) | 2.14 (60) | 0.029 | 195.18 | 178.04 |
| `t2_lotsizing_48` | **3.54** (2 / 37) | 7.21 (25 / 37) | 3.27 (162) | 3.81 (199) | 0.069 | 2245.81 | 2052.34 |
| `t2_binpack_44` | **1.02** (2 / 6) | 1.52 (5 / 6) | 9.22 (772) | 29.84 (1941) | 0.032 | 30.32 | 29.30 |
| `t2_setcover_50` | **0.15** (1 / 6) | 0.43 (2 / 6) | 0.73 (6) | 0.71 (6) | 0.043 | 58.10 | 56.84 |
| `t2_mad_g2_i8` | **0.13** (1 / 0) | 0.89 (8 / 0) | 0.78 (8) | 0.77 (9) | 0.107 | 2400.00 | 2400.00 |
| `t2_mad_g3_i9` | **0.13** (1 / 0) | 0.15 (2 / 0) | 0.19 (2) | 2.86 (13) | 0.252 | 4800.00 | 4800.00 |
| `t2_mad_g4_i12` | **0.33** (1 / 0) | 3.50 (22 / 0) | 3.22 (22) | 5.57 (23) | 0.363 | 8000.00 | 8000.00 |
| `t2_mad_rand_g2_i8` | **3.88** (43 / 0) | 3.15 (112 / 0) | 3.07 (112) | 3.87 (45) | 0.159 | 5975.00 | 5894.00 |
| `t2_mad_rand_g3_i9` | **17.33** (196 / 0) | 33.16 (188 / 0) | 33.00 (188) | 86.83 (682) | 0.285 | 7720.00 | 6060.00 |
| `t3_mkp_200` | **23.18** (250 / 14) | 111.34 (1135 / 16) | 229.10 (5000, `NodeLimit`) | 209.47 (5000, `NodeLimit`) | 0.130 | 12906.80 | 12955.46 |
| `t3_cflp_300` | **6.39** (1 / 28) | 19.80 (54 / 34) | 10.23 (116) | 9.33 (118) | 0.182 | 2187.30 | 2081.53 |
| `t3_lotsizing_504` | **84.05** (2 / 206) | 121.47 (376 / 206) | 250.02 (2766, `TimeLimit`) | 250.02 (2889, `TimeLimit`) | 0.731 | 13120.44 | 10518.99 |
| `t3_sched_1000` | **8.03** (31 / 55) | 28.21 (87 / 53) | 250.03 (1715, `TimeLimit`) | 250.04 (1712, `TimeLimit`) | 0.227 | 46818.28 | 46971.09 |
| `t3_mad_g5_i20` | **0.53** (1 / 0) | 3.23 (17 / 0) | 2.92 (17) | 0.52 (1) | 0.666 | 12000.00 | 12000.00 |
| `t3_mad_g6_i30` | **0.89** (1 / 0) | 8.98 (58 / 0) | 8.47 (58) | 14.34 (74) | 1.591 | 16800.00 | 16800.00 |
| `t3_mad_g10_i100` | **7.52** (2 / 0) | 22.60 (25 / 0) | 20.23 (25) | 250.64 (154, `TimeLimit`) | 2.592 | 88000.00 | 88000.00 |
| `t3_mad_g4_i1000` | **30.61** (1 / 0) | 32.73 (2 / 0) | 30.89 (2) | 250.77 (9, `TimeLimit`) | 57.003 | 208000.00 | 208000.00 |
<!-- END GENERATED:FULL_CHECKPOINT_TABLE -->

## 6. Linear Sum Assignment (`goblin/assign` vs. `scipy.optimize.linear_sum_assignment`)

The 22-family synthetic Linear Sum Assignment corpus (`testdata/assign_corpus/manifest.json`; 11 randomized trials per family for Tiers 1-2 and 5 for Tier 3, 200 instances in total) compares pure-Go `assign.LinearSumFlat` against SciPy's C++ `rectangular_lsap` extension in warm state on bit-identical `float64` cost matrices, timing `linear_sum_assignment` without post-solve NumPy array gather overhead.

### 6.1 Aggregate LSAP Tier Summary

<!-- BEGIN GENERATED:ASSIGN_TIER_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `SciPy Solve / goblin` GeoMean [Clustered 95% CI] | Pooled Trial `SciPy Solve / goblin` | Equal-Family `SciPy Total / goblin` | `goblin` Solve Trial (Med) Sum (ms) | SciPy Solve Trial (Med) Sum (ms) | Per-Instance `SciPy Solve / goblin` Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Micro/Small (`N <= 32`) | 6 (66) | **1.51x** [1.20x-1.90x] | 1.51x | 4.63x | 0.212 (0.0191) | 0.328 (0.0284) | 1.49x [1.01x-4.67x] |
| Tier 2: Medium / Target p90 (`64 <= N <= 256`) | 9 (99) | **3.00x** [1.89x-4.76x] | 3.00x | 3.00x | 9.138 (0.800) | 32.755 (2.957) | 2.60x [1.26x-16.64x] |
| Tier 3: Large Tail (`500 <= N <= 2000`) | 7 (35) | **2.68x** [1.76x-4.09x] | 2.68x | 3.59x | 247.250 (49.142) | 964.838 (193.355) | 2.34x [1.41x-5.61x] |
| Square families ($m = n$) | 16 (146) | **2.70x** [1.99x-3.66x] | 2.66x | 3.80x | 251.514 (49.071) | 986.982 (194.364) | 2.29x [1.07x-16.64x] |
| Rectangular families ($m \neq n$, wide and tall) | 6 (54) | **1.75x** [1.28x-2.41x] | 1.67x | 3.04x | 5.087 (0.890) | 10.940 (1.976) | 1.91x [1.01x-2.58x] |
| Degenerate / structured (ties, rank-1, geometric, sparse) | 7 (65) | **2.28x** [1.14x-4.56x] | 2.43x | 2.91x | 36.017 (6.313) | 64.187 (10.902) | 1.80x [1.07x-16.64x] |
| **All 22 synthetic LSAP families** | 22 (200) | **2.40x** [1.89x-3.05x] | 2.35x | 3.58x | 256.600 (49.961) | 997.922 (196.340) | 2.07x [1.01x-16.64x] |
<!-- END GENERATED:ASSIGN_TIER_SUMMARY_TABLE -->

### 6.2 Full 22-Family LSAP Pipeline Comparison

<!-- BEGIN GENERATED:ASSIGN_PIPELINE_TABLE -->
| Problem ID | Shape ($m \times n$) | Family | Paired `SciPy Solve / goblin` | GoSolve Med (ms) | SciPySolve Med (ms) | GoTotal Med (ms) | SciPyTotal Med (ms) | Go Solve Mean $\pm$ SD (ms) | SciPy Solve Mean $\pm$ SD (ms) | Trial 0 Obj | Parity |
| :--- | :---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `a1_canon_4x4` | $4 \times 4$ | `canonical` | **2.01x** | 0.0004 | 0.0009 | 0.0005 | 0.0117 | $0.0005 \pm 0.0001$ | $0.0010 \pm 0.0002$ | 275.00 | `OK` |
| `a1_unif_10x10` | $10 \times 10$ | `uniform` | **1.42x** | 0.0017 | 0.0023 | 0.0019 | 0.0101 | $0.0016 \pm 0.0004$ | $0.0023 \pm 0.0005$ | 18107.93 | `OK` |
| `a1_ties_20x20` | $20 \times 20$ | `integer_ties` | **1.65x** | 0.0036 | 0.0060 | 0.0045 | 0.0149 | $0.0036 \pm 0.0007$ | $0.0060 \pm 0.0016$ | 4.00 | `OK` |
| `a1_wide_16x32` | $16 \times 32$ | `wide` | **1.16x** | 0.0037 | 0.0040 | 0.0049 | 0.0142 | $0.0034 \pm 0.0007$ | $0.0039 \pm 0.0008$ | 5044.66 | `OK` |
| `a1_tall_32x16` | $32 \times 16$ | `tall` | **1.22x** | 0.0035 | 0.0043 | 0.0050 | 0.0151 | $0.0037 \pm 0.0008$ | $0.0044 \pm 0.0008$ | 2840.65 | `OK` |
| `a1_sparse_24x24` | $24 \times 24$ | `sparse` | **1.79x** | 0.0062 | 0.0110 | 0.0101 | 0.0327 | $0.0065 \pm 0.0014$ | $0.0122 \pm 0.0059$ | 2261.00 | `OK` |
| `a2_unif_64x64` | $64 \times 64$ | `uniform` | **2.70x** | 0.0291 | 0.0711 | 0.0353 | 0.0966 | $0.0265 \pm 0.0066$ | $0.0701 \pm 0.0115$ | 16825.55 | `OK` |
| `a2_unif_100x100` | $100 \times 100$ | `uniform` | **3.27x** | 0.0534 | 0.178 | 0.0778 | 0.230 | $0.0552 \pm 0.0099$ | $0.180 \pm 0.0259$ | 15794.03 | `OK` |
| `a2_ties_100x100` | $100 \times 100$ | `integer_ties` | **2.09x** | 0.0482 | 0.0952 | 0.0700 | 0.145 | $0.0461 \pm 0.0051$ | $0.0967 \pm 0.0149$ | 1.00 | `OK` |
| `a2_geom_100x100` | $100 \times 100$ | `geometric` | **1.60x** | 0.138 | 0.217 | 0.162 | 0.258 | $0.149 \pm 0.0451$ | $0.233 \pm 0.0455$ | 610058.93 | `OK` |
| `a2_rank1_100x100` | $100 \times 100$ | `rank1` | **12.30x** | 0.0597 | 0.684 | 0.0747 | 0.765 | $0.0567 \pm 0.0089$ | $0.690 \pm 0.0250$ | 20173201.47 | `OK` |
| `a2_wide_80x200` | $80 \times 200$ | `wide` | **2.12x** | 0.0365 | 0.0746 | 0.0626 | 0.148 | $0.0358 \pm 0.0038$ | $0.0760 \pm 0.0081$ | 3410.92 | `OK` |
| `a2_tall_200x80` | $200 \times 80$ | `tall` | **2.00x** | 0.0405 | 0.0834 | 0.0656 | 0.158 | $0.0425 \pm 0.0085$ | $0.0843 \pm 0.0074$ | 4329.48 | `OK` |
| `a2_max_128x128` | $128 \times 128$ | `maximize` | **3.33x** | 0.0837 | 0.282 | 0.111 | 0.360 | $0.0856 \pm 0.0098$ | $0.285 \pm 0.0317$ | 1233885.41 | `OK` |
| `a2_unif_256x256` | $256 \times 256$ | `uniform` | **3.82x** | 0.311 | 1.273 | 0.444 | 1.710 | $0.333 \pm 0.0601$ | $1.263 \pm 0.120$ | 14858.73 | `OK` |
| `a3_unif_500x500` | $500 \times 500$ | `uniform` | **4.00x** | 1.253 | 5.159 | 1.663 | 7.806 | $1.323 \pm 0.185$ | $5.274 \pm 0.409$ | 16720.22 | `OK` |
| `a3_ties_500x500` | $500 \times 500$ | `integer_ties` | **1.62x** | 0.909 | 1.481 | 1.481 | 4.042 | $0.901 \pm 0.0501$ | $1.458 \pm 0.0550$ | 0.00 | `OK` |
| `a3_geom_500x500` | $500 \times 500$ | `geometric` | **1.62x** | 5.149 | 8.408 | 5.772 | 10.287 | $5.726 \pm 2.164$ | $9.096 \pm 2.572$ | 1396753.69 | `OK` |
| `a3_wide_250x1000` | $250 \times 1000$ | `wide` | **2.21x** | 0.358 | 0.821 | 0.753 | 3.788 | $0.383 \pm 0.0725$ | $0.838 \pm 0.0592$ | 2515.07 | `OK` |
| `a3_tall_1000x250` | $1000 \times 250$ | `tall` | **2.20x** | 0.448 | 0.989 | 0.834 | 4.125 | $0.446 \pm 0.0200$ | $0.979 \pm 0.0279$ | 2394.37 | `OK` |
| `a3_unif_1000x1000` | $1000 \times 1000$ | `uniform` | **4.54x** | 6.441 | 29.526 | 8.221 | 38.666 | $6.355 \pm 0.415$ | $28.871 \pm 2.145$ | 16203.23 | `OK` |
| `a3_unif_2000x2000` | $2000 \times 2000$ | `uniform` | **4.32x** | 34.584 | 146.971 | 41.733 | 195.097 | $34.315 \pm 6.507$ | $146.451 \pm 10.442$ | 16450.52 | `OK` |
<!-- END GENERATED:ASSIGN_PIPELINE_TABLE -->

### 6.3 LSAP Scalar vs. `GOEXPERIMENT=simd` (`AllAbsLE64`, `MinReducedSkip64`, `InitReducedRow64`, and `Min2ReducedRow64`)

<!-- BEGIN GENERATED:ASSIGN_SIMD_SUMMARY -->
- **Negative controls** (`max(rows, cols) < 32` with no `>= 8x8` tall transpose and either fused square `Minimize` non-sparse path or `rows * cols < 32`, so no AVX2 kernel runs): 2 of 3 have a 95% interval excluding 1.
- **Instances where AVX2 kernels run** (`max(rows, cols) >= 32`, tall `rows > cols` with `>= 8x8`, or fallback `AllAbsLE64`/`ValidateAndNegate64` at `rows * cols >= 32`): 18 faster, 0 slower, 1 with no detectable effect, out of 19.
<!-- END GENERATED:ASSIGN_SIMD_SUMMARY -->

<!-- BEGIN GENERATED:ASSIGN_SIMD_TABLE -->
| Problem ID | Shape ($m \times n$) | `max(m, n)` | AVX2 kernels reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | :---: | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `a1_canon_4x4` | $4 \times 4$ | 4 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.96x [0.92x-0.99x] | 0.0004 | 0.0005 | 11 |
| `a1_unif_10x10` | $10 \times 10$ | 10 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.05x [1.00x-1.11x] | 0.0017 | 0.0016 | 11 |
| `a1_ties_20x20` | $20 \times 20$ | 20 | no (control) | identical source | 0.99x [0.94x-1.05x] | 0.0036 | 0.0036 | 11 |
| `a1_wide_16x32` | $16 \times 32$ | 32 | possible | SIMD faster | 1.10x [1.07x-1.13x] | 0.0037 | 0.0033 | 11 |
| `a1_tall_32x16` | $32 \times 16$ | 32 | possible | SIMD faster | 1.15x [1.11x-1.18x] | 0.0035 | 0.0033 | 11 |
| `a1_sparse_24x24` | $24 \times 24$ | 24 | possible | no detectable effect | 0.97x [0.89x-1.05x] | 0.0062 | 0.0064 | 11 |
| `a2_unif_64x64` | $64 \times 64$ | 64 | possible | SIMD faster | 1.26x [1.19x-1.33x] | 0.0291 | 0.0226 | 11 |
| `a2_unif_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.28x [1.21x-1.35x] | 0.0534 | 0.0419 | 11 |
| `a2_ties_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.66x [1.57x-1.76x] | 0.0482 | 0.0292 | 11 |
| `a2_geom_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.72x [1.64x-1.80x] | 0.138 | 0.0813 | 11 |
| `a2_rank1_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.25x [1.18x-1.32x] | 0.0597 | 0.0468 | 11 |
| `a2_wide_80x200` | $80 \times 200$ | 200 | possible | SIMD faster | 1.30x [1.26x-1.34x] | 0.0365 | 0.0285 | 11 |
| `a2_tall_200x80` | $200 \times 80$ | 200 | possible | SIMD faster | 1.31x [1.25x-1.37x] | 0.0405 | 0.0308 | 11 |
| `a2_max_128x128` | $128 \times 128$ | 128 | possible | SIMD faster | 1.39x [1.32x-1.46x] | 0.0837 | 0.0581 | 11 |
| `a2_unif_256x256` | $256 \times 256$ | 256 | possible | SIMD faster | 1.56x [1.50x-1.62x] | 0.311 | 0.199 | 11 |
| `a3_unif_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 1.66x [1.57x-1.75x] | 1.253 | 0.744 | 5 |
| `a3_ties_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.44x [2.32x-2.57x] | 0.909 | 0.368 | 5 |
| `a3_geom_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.45x [2.32x-2.59x] | 5.149 | 1.989 | 5 |
| `a3_wide_250x1000` | $250 \times 1000$ | 1000 | possible | SIMD faster | 1.86x [1.61x-2.14x] | 0.358 | 0.214 | 5 |
| `a3_tall_1000x250` | $1000 \times 250$ | 1000 | possible | SIMD faster | 1.61x [1.51x-1.71x] | 0.448 | 0.267 | 5 |
| `a3_unif_1000x1000` | $1000 \times 1000$ | 1000 | possible | SIMD faster | 1.64x [1.54x-1.74x] | 6.441 | 3.767 | 5 |
| `a3_unif_2000x2000` | $2000 \times 2000$ | 2000 | possible | SIMD faster | 1.53x [1.34x-1.76x] | 34.584 | 21.154 | 5 |
<!-- END GENERATED:ASSIGN_SIMD_TABLE -->

## 7. Production Binary Footprint and Linker Dead-Code Elimination

Standalone `CGO_ENABLED=0` binaries compiled across the four canonical `goblin/assign` and `goblin` build profiles (`bench/results/goblin_binary_size.json`), verifying that unreferenced `WithCertified`, `WithVIPRTrace`, `encoding/json`, and (in `goblin/assign`) `math/big` symbols are eliminated by the Go linker:

<!-- BEGIN GENERATED:BINARY_SIZE_TABLE -->
| Profile | Default Raw / Stripped (KiB) | `GOEXPERIMENT=simd` Raw / Stripped (KiB) | Stripped Delta vs. Default | `goblin` Text (KiB) | `math/big` Syms | `encoding/json` Syms | `VIPR` Syms | `Certif` Syms |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `assign` default (`LinearSum` + `SolveInto`) | 2822.8 / **1768.2** | 2858.1 / **1832.2** | baseline | 118.7 | `0` | `0` | `0` | `0` |
| `assign` certified (`+ assign.WithCertified(true)`) | 2942.9 / **1844.2** | 2980.7 / **1916.2** | +76.0 KiB (+4.3%) | 177.2 | `0` | `0` | `0` | `17` |
| `goblin` default (`Model.Solve`, `DefaultOptions`) | 5929.5 / **3788.2** | 5811.6 / **3804.2** | baseline | 1173.7 | `130` | `0` | `0` | `0` |
| `goblin` certified + VIPR (`+ WithCertified + WithVIPRTrace`) | 7470.6 / **4828.2** | 7330.0 / **4848.2** | +1040.0 KiB (+27.5%) | 1789.9 | `159` | `0` | `236` | `22` |
<!-- END GENERATED:BINARY_SIZE_TABLE -->

## 8. Combinatorial Group-Item Allocation (Automatic `Model.Solve` Dispatch vs. Pure Branch-and-Cut)

The 13-family combinatorial MAD corpus (`testdata/mad_corpus/manifest.json`; 131 randomized trials across the `pmad_base_g10_i2` base instance with exact Trial-0 optimum `24137`, 8 PMAD families across $G \in \{6, 10, 20\}$, $I \in \{4..12\}$, and $\lambda \in \{0.25, 1.0\}$, plus 4 random-weight controls) evaluates default `Model.Solve` (automatic algebraic MAD detection routed to `internal/mad`, alongside internal `StrategyDP` and `StrategyBruteForce` breakdowns when DFS states are at most `250,000`) against 250 ms-capped pure Branch-and-Cut (`WithCombinatorialSearch(false)` on `BackendGo`, in-process `BackendCBC`, and Python `PuLP + CBC` subprocess execution) with `1e-9` combinatorial parity and `[BestBound, Incumbent]` containment.

### 8.1 Aggregate Combinatorial MAD Summary

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Auto Trial (Med) Sum (ms) | DP Trial (Med) Sum (ms) | DFS Trial (Med) Sum (ms) | MILP Go Trial (Med) Sum (ms) [Opt] | In-Process CBC Trial (Med) Sum (ms) [Opt] | Python PuLP+CBC Trial (Med) Sum (ms) [Opt] | Equal-Family `MILP Go / Auto` [95% CI] | Equal-Family `CBC / Auto` [95% CI] | Equal-Family `Python / Auto` [95% CI] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| PMAD base (`G = 10, I = 2`) | 1 (11) | 0.373 (0.0337) | 0.102 (0.0092) | 1.008 (0.0902) | 913.7 (16.2) [8/11] | 731.6 (64.9) [11/11] | 1624.7 (183.5) [11/11] | **834.3x** | **1782.5x** | **3607.3x** |
| PMAD small & medium (`I <= 10`) | 6 (66) | 99.278 (8.923) | 96.390 (8.777) | 394.055 (35.480) [2/6] | 15657.6 (1500.7) [9/66] | 12765.0 (1167.7) [27/66] | 16038.3 (1462.6) [23/66] | **426.5x** [77.6x-2344.7x] | **308.4x** [82.0x-1160.2x] | **433.1x** [89.0x-2108.8x] |
| PMAD large (`I = 12`) | 2 (10) | 307.746 (61.290) | 307.789 (60.923) | skip (>250k) | 2502.1 (500.4) [0/10] | 2548.9 (509.9) [0/10] | 2766.8 (553.2) [0/10] | **8.7x** [0.1x-872.2x] | **8.8x** [0.1x-803.3x] | **9.6x** [0.2x-602.5x] |
| Random-weight MAD controls (`I <= 12`) | 4 (44) | 5.043 (0.452) | 4.224 (0.381) | 295.952 (26.991) | 2223.6 (261.7) [39/44] | 3891.5 (375.1) [35/44] | 5066.4 (511.4) [34/44] | **119.5x** [21.6x-660.5x] | **587.2x** [280.0x-1231.4x] | **1159.5x** [534.9x-2513.6x] |
| **All 13 combinatorial MAD families** | 13 (131) | 412.440 (70.699) | 408.506 (70.090) | 691.015 (62.562) [7/13] | 21296.9 (2279.0) [56/131] | 19937.0 (2117.5) [73/131] | 25496.2 (2710.7) [68/131] | **166.7x** [53.3x-521.5x] | **249.2x** [84.7x-732.9x] | **384.1x** [112.5x-1310.9x] |
<!-- END GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->

### 8.2 Full 13-Family Combinatorial MAD Pipeline Comparison

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
| Problem ID | $G \times I \times T$ | $\lambda$ | Auto Strategy | Auto Med (ms) | DP Med (ms) | DFS Med (ms) | MILP Go 250 ms | In-Process CBC 250 ms | Python PuLP+CBC 250 ms | Trial 0 Obj | Parity |
| :--- | :---: | ---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `pmad_base_g10_i2` | $10 \times 2 \times 6$ | 1.00 | `DP` | 0.0337 | 0.0092 | 0.0902 | 16.23 (8/11 opt) | 64.86 (`Optimal`) | 183.47 (`Optimal`) | 24137.0 | `OK` |
| `pmad_g6_i6_lam025` | $6 \times 6 \times 6$ | 0.25 | `DP` | 0.112 | 0.0876 | 26.642 | 250.03 (5/11 opt) | 101.06 (`Optimal`) | 180.21 (`Optimal`) | 13259.5 | `OK` |
| `pmad_g6_i10_lam10` | $6 \times 10 \times 6$ | 1.00 | `DP` | 2.844 | 2.850 | skip (>250k) | 250.06 (`TimeLimit`) | 252.00 (1/11 opt) | 274.60 (`TimeLimit`) | 14018.0 | `OK` |
| `pmad_g6_i12_lam025` | $6 \times 12 \times 6$ | 0.25 | `DP` | 19.575 | 19.512 | skip (>250k) | 250.08 (`TimeLimit`) | 252.32 (`TimeLimit`) | 265.77 (`TimeLimit`) | 9787.0 | `OK` |
| `pmad_g10_i4_lam025` | $10 \times 4 \times 6$ | 0.25 | `DP` | 0.0624 | 0.0344 | 8.839 | 250.03 (4/11 opt) | 55.50 (`Optimal`) | 154.65 (`Optimal`) | 23954.0 | `OK` |
| `pmad_g10_i8_lam10` | $10 \times 8 \times 6$ | 1.00 | `DP` | 0.775 | 0.732 | skip (>250k) | 250.15 (`TimeLimit`) | 252.56 (3/11 opt) | 282.12 (`TimeLimit`) | 21928.0 | `OK` |
| `pmad_g10_i10_lam025` | $10 \times 10 \times 6$ | 0.25 | `DP` | 4.825 | 4.814 | skip (>250k) | 250.22 (`TimeLimit`) | 252.64 (1/11 opt) | 284.24 (1/11 opt) | 22570.0 | `OK` |
| `pmad_g20_i6_lam10` | $20 \times 6 \times 6$ | 1.00 | `DP` | 0.305 | 0.260 | skip (>250k) | 250.21 (`TimeLimit`) | 253.97 (`TimeLimit`) | 286.82 (`TimeLimit`) | 43530.0 | `OK` |
| `pmad_g20_i12_lam10` | $20 \times 12 \times 6$ | 1.00 | `DP` | 41.715 | 41.410 | skip (>250k) | 250.34 (`TimeLimit`) | 257.54 (`TimeLimit`) | 287.38 (`TimeLimit`) | 38256.0 | `OK` |
| `mad_comb_rand_g2_i4` | $2 \times 4 \times 6$ | 0.00 | `BruteForce` | 0.0162 | 0.0038 | 0.0022 | 0.54 (`Optimal`) | 10.82 (`Optimal`) | 34.96 (`Optimal`) | 4601.0 | `OK` |
| `mad_comb_rand_g2_i8` | $2 \times 8 \times 6$ | 0.00 | `BruteForce` | 0.0370 | 0.0312 | 0.0191 | 3.07 (`Optimal`) | 12.64 (`Optimal`) | 46.12 (`Optimal`) | 5975.0 | `OK` |
| `mad_comb_rand_g3_i9` | $3 \times 9 \times 6$ | 0.00 | `DP` | 0.0674 | 0.0445 | 0.258 | 17.77 (`Optimal`) | 100.69 (`Optimal`) | 166.38 (`Optimal`) | 7720.0 | `OK` |
| `mad_comb_rand_g4_i12` | $4 \times 12 \times 6$ | 0.00 | `DP` | 0.332 | 0.302 | 26.711 | 240.29 (6/11 opt) | 250.94 (2/11 opt) | 263.94 (1/11 opt) | 7905.0 | `OK` |
<!-- END GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
