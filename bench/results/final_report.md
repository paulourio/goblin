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
- **Unified telemetry source**: fingerprint `4489c6191102dd28` (working tree on top of commit `b3c9aa34a78703b54506276bb9093337865c7152`), Go toolchains default `go1.27.3-X:nodwarf5` and SIMD `go1.27.3-X:simd`, Linux kernel `6.18.64-gentoo-r1-x86_64`; the documentation gate rejects any telemetry file whose commit, fingerprint, toolchain SIMD mode, or kernel differs.
- **CPU affinity**: goblin `4`; Python + CBC `4`; Python + SciPy `4`.
- **Python MILP reference**: PuLP `4.2.0`, `CBC devel (git:c1c171ec)` (`cbc`, SHA-256 `0be2af228dd0056d`, `ratioGap=1e-6`, `allowableGap=1e-6`).
- **Python LSAP reference**: SciPy `1.18.1` (`scipy.optimize.linear_sum_assignment`, C++ `rectangular_lsap`), NumPy `2.5.4`.
- **CBC subprocess spawn floor**: 7.05 ms median on a 1-variable MILP and 6.31 ms median on a 1-variable LP (measured separately for provenance; summary tables report unadjusted wall times and paired ratios without floor subtraction).
- **goblin `WithCBC()` backend**: COIN-OR CBC/CLP `devel` (commit `c1c171ec`, vendored in `third_party/Cbc` and built with `-O3 -DNDEBUG`), linked in-process through `cgo` when built with `-tags cbc` (`gb.WithCBC()`). Both Python `PuLP + CBC` and in-process `BackendCBC` run the same `c1c171ec` solver stack at matching `1e-6` relative and absolute MIP gap tolerances; untouched default settings map `MaxCutPasses` to `passC = 30` on `BackendCBC`, neither backend caps nodes by default, and both honor explicit `WithMaxNodes` and `WithMaxCutPasses` overrides.
<!-- END GENERATED:PROVENANCE -->

## 2. Aggregate Workload Tier Summary

Tier 1 micro-models are dominated by Python subprocess spawn overhead, and the planted-gap MAD family is constructed so that root heuristics close the gap without branching; the bold row isolates solver-dominated Tier 2 and Tier 3 non-planted MILPs across paired trial instances.

<!-- BEGIN GENERATED:TIER_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `Py / Go` GeoMean [Clustered 95% CI] | Pooled Trial `Py / Go` | Equal-Family `Go / CBC` | `Go` Trial (Med) Sum (ms) | `CBC` Trial (Med) Sum (ms) | `Py` Trial (Med) Sum (ms) | Per-Instance `Py / Go` Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Canonical micro-models (`N <= 26`, spawn-dominated) | 10 (110) | **388.85x** [175.65x-860.81x] | 388.85x | 0.05x | 8.8 (0.8) | 151.1 (14.1) | 1105.8 (103.7) | 551.19x [41.88x-2594.29x] |
| Tier 2: Target p90 MILPs (`30 <= N <= 84`) | 13 (143) | **19.65x** [11.79x-32.75x] | 19.65x | 0.18x | 545.0 (36.6) | 1690.8 (151.8) | 4372.2 (422.4) | 24.06x [1.35x-175.81x] |
| Tier 3: Large tail MILPs (`145 <= N <= 4036`) | 8 (40) | **9.72x** [4.57x-20.65x] | 9.72x | 0.27x | 879.0 (162.8) | 2510.6 (510.6) | 6206.3 (1067.0) | 9.56x [1.07x-59.43x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **12.54x** [7.32x-21.48x] | 13.87x | 0.22x | 1102.6 (152.8) | 2879.8 (379.2) | 6809.7 (988.4) | 12.80x [1.35x-175.81x] |
| Tier 3 non-MAD MILPs | 4 (20) | **7.26x** [1.29x-40.75x] | 7.26x | 0.30x | 566.6 (116.9) | 1246.9 (232.3) | 2801.2 (598.5) | 5.11x [1.44x-59.43x] |
| Planted-gap MAD family (zero root LP gap by design) | 8 (64) | **26.78x** [11.88x-60.35x] | 35.10x | 0.17x | 322.4 (46.8) | 1334.2 (284.4) | 3875.7 (511.0) | 36.91x [1.07x-152.15x] |
| Random-weight MAD (negative controls) | 3 (33) | **15.99x** [0.75x-339.29x] | 15.99x | 0.19x | 319.7 (22.5) | 949.2 (96.0) | 2266.8 (249.9) | 15.40x [1.35x-112.55x] |
| All non-planted families (Tiers 1-3) | 23 (229) | **50.58x** [21.04x-121.58x] | 61.99x | 0.12x | 1110.4 (153.5) | 3018.4 (392.2) | 7808.5 (1082.1) | 50.03x [1.35x-2594.29x] |
| All 31 synthetic corpus families | 31 (293) | **42.92x** [22.01x-83.72x] | 54.74x | 0.13x | 1432.8 (200.2) | 4352.5 (676.6) | 11684.2 (1593.2) | 42.34x [1.07x-2594.29x] |
<!-- END GENERATED:TIER_SUMMARY_TABLE -->

### 2.1 Pure-Go vs. In-Process C++ CBC Aggregate Summary

Comparing `BackendGo` directly against in-process `BackendCBC` removes Python MPS formatting and subprocess spawn overhead across the same five workload subsets:

<!-- BEGIN GENERATED:CBC_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `BackendCBC / BackendGo` Total [Clustered 95% CI] | Equal-Family `BackendCBC / BackendGo` Solve [Clustered 95% CI] | `BackendGo` Trial (Med) Sum (ms) | `BackendCBC` Trial (Med) Sum (ms) | Per-Instance `CBC / Go` Total Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Micro-models (`N <= 26`) | 10 (110) | **21.25x** [8.51x-53.11x] | **41.82x** [13.11x-133.44x] | 8.8 (0.8) | 151.1 (14.1) | 16.61x [2.08x-138.45x] |
| Tier 2: Medium MILPs (`30 <= N <= 84`) | 13 (143) | **5.55x** [4.02x-7.66x] | **6.18x** [4.26x-8.96x] | 545.0 (36.6) | 1690.8 (151.8) | 5.58x [0.56x-43.34x] |
| Tier 3: Large MILPs (`145 <= N <= 4036`) | 8 (40) | **3.74x** [2.11x-6.62x] | **4.12x** [2.24x-7.58x] | 879.0 (162.8) | 2510.6 (510.6) | 3.73x [0.39x-12.68x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **4.65x** [3.14x-6.89x] | **4.87x** [3.19x-7.43x] | 1102.6 (152.8) | 2879.8 (379.2) | 5.02x [0.56x-43.34x] |
| All 31 synthetic families | 31 (293) | **7.73x** [5.13x-11.64x] | **10.31x** [6.09x-17.45x] | 1432.8 (200.2) | 4352.5 (676.6) | 7.06x [0.39x-138.45x] |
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
| `t1_std_lp` | 3 | 3 | **585.5x** [373.1x-843.5x] | 0.01 | 6.45 | 0.00 | 6.39 | 0.005 | 0.054 | `OK` |
| `t1_std_lp_max` | 3 | 3 | **715.5x** [546.0x-1083.9x] | 0.01 | 6.75 | 0.00 | 6.69 | 0.005 | 0.065 | `OK` |
| `t1_std_mip` | 3 | 3 | **646.8x** [489.0x-890.1x] | 0.01 | 7.55 | 0.01 | 7.50 | 0.006 | 0.059 | `OK` |
| `t1_mip_float_obj` | 3 | 3 | **983.1x** [795.0x-1102.1x] | 0.01 | 7.67 | 0.00 | 7.61 | 0.003 | 0.061 | `OK` |
| `t1_whiskas` | 6 | 5 | **514.1x** [396.4x-650.4x] | 0.01 | 6.57 | 0.01 | 6.49 | 0.006 | 0.079 | `OK` |
| `t1_furniture` | 2 | 3 | **313.4x** [86.8x-1053.9x] | 0.02 | 8.35 | 0.02 | 8.27 | 0.003 | 0.061 | `OK` |
| `t1_knapsack_12` | 12 | 3 | **104.5x** [53.5x-314.8x] | 0.11 | 9.62 | 0.10 | 9.53 | 0.008 | 0.097 | `OK` |
| `t1_infeasible_mip` | 2 | 1 | **2231.8x** [1698.2x-2594.3x] | 0.00 | 6.33 | 0.00 | 6.29 | 0.002 | 0.046 | `OK` |
| `t1_mad_g2_i4` | 26 | 34 | **120.6x** [65.6x-152.1x] | 0.07 | 10.02 | 0.05 | 9.81 | 0.027 | 0.223 | `OK` |
| `t1_mad_rand_g2_i4` | 26 | 34 | **65.5x** [41.9x-112.5x] | 0.49 | 34.42 | 0.47 | 34.18 | 0.026 | 0.242 | `OK` |
| `t2_mkp_30` | 30 | 6 | **9.8x** [5.0x-14.5x] | 2.41 | 28.50 | 2.39 | 28.32 | 0.021 | 0.178 | `OK` |
| `t2_mkp_50` | 50 | 8 | **5.1x** [2.6x-28.4x] | 5.18 | 16.97 | 5.15 | 16.71 | 0.029 | 0.262 | `OK` |
| `t2_cflp_36` | 36 | 11 | **53.3x** [22.0x-175.8x] | 0.17 | 9.67 | 0.15 | 9.50 | 0.020 | 0.173 | `OK` |
| `t2_cflp_49` | 49 | 13 | **35.7x** [19.3x-96.4x] | 0.35 | 11.15 | 0.32 | 10.93 | 0.023 | 0.217 | `OK` |
| `t2_gap_45` | 45 | 13 | **20.1x** [4.4x-72.9x] | 0.88 | 14.74 | 0.85 | 14.54 | 0.022 | 0.208 | `OK` |
| `t2_lotsizing_48` | 48 | 32 | **11.6x** [5.0x-30.6x] | 3.58 | 67.85 | 3.55 | 67.61 | 0.028 | 0.240 | `OK` |
| `t2_binpack_44` | 44 | 14 | **12.7x** [5.4x-25.7x] | 1.05 | 13.89 | 1.03 | 13.70 | 0.021 | 0.200 | `OK` |
| `t2_setcover_50` | 50 | 20 | **48.5x** [5.8x-145.7x] | 0.22 | 11.57 | 0.19 | 11.25 | 0.037 | 0.319 | `OK` |
| `t2_mad_g2_i8` | 34 | 38 | **55.9x** [47.5x-72.4x] | 0.18 | 9.68 | 0.13 | 9.39 | 0.040 | 0.288 | `OK` |
| `t2_mad_g3_i9` | 54 | 54 | **41.9x** [28.9x-50.7x] | 0.24 | 10.65 | 0.15 | 10.22 | 0.078 | 0.420 | `OK` |
| `t2_mad_g4_i12` | 84 | 72 | **32.6x** [29.4x-37.7x] | 0.38 | 12.21 | 0.30 | 11.60 | 0.080 | 0.617 | `OK` |
| `t2_mad_rand_g2_i8` | 34 | 38 | **9.2x** [3.5x-24.7x] | 3.41 | 47.70 | 3.33 | 47.39 | 0.049 | 0.306 | `OK` |
| `t2_mad_rand_g3_i9` | 54 | 54 | **6.8x** [1.4x-28.8x] | 18.59 | 167.83 | 18.41 | 167.39 | 0.068 | 0.437 | `OK` |
| `t3_mkp_200` | 200 | 8 | **4.3x** [3.3x-5.4x] | 22.80 | 115.07 | 22.71 | 114.47 | 0.078 | 0.623 | `OK` |
| `t3_cflp_300` | 300 | 34 | **30.4x** [7.8x-59.4x] | 6.34 | 248.44 | 6.24 | 247.52 | 0.099 | 0.913 | `OK` |
| `t3_lotsizing_504` | 504 | 336 | **2.5x** [1.4x-4.3x] | 79.83 | 155.19 | 79.60 | 153.34 | 0.236 | 1.861 | `OK` |
| `t3_sched_1000` | 1000 | 100 | **8.7x** [4.0x-14.8x] | 7.96 | 79.85 | 7.66 | 76.95 | 0.306 | 2.765 | `OK` |
| `t3_mad_g5_i20` | 145 | 95 | **29.6x** [22.8x-37.0x] | 0.58 | 18.11 | 0.46 | 17.01 | 0.131 | 1.092 | `OK` |
| `t3_mad_g6_i30` | 234 | 120 | **16.8x** [10.3x-22.0x] | 1.05 | 19.15 | 0.82 | 17.27 | 0.276 | 1.734 | `OK` |
| `t3_mad_g10_i100` | 1090 | 250 | **5.7x** [1.1x-14.4x] | 8.49 | 61.89 | 7.44 | 54.09 | 1.062 | 8.185 | `OK` |
| `t3_mad_g4_i1000` | 4036 | 1060 | **10.0x** [4.4x-23.7x] | 35.78 | 369.31 | 30.34 | 334.53 | 4.342 | 34.681 | `OK` |
<!-- END GENERATED:FULL_PIPELINE_TABLE -->

## 4. Scalar vs. `GOEXPERIMENT=simd` Build

Ratios are geometric means of per-trial `scalar / SIMD` solve times over the same instances, with 95% t-intervals on the log ratios. "Reachable" is a necessary condition only: the AVX2 `Dot64`/`Axpy64`/`Scale64` paths need a slice of length at least 32, which requires `n + m >= 32`.

<!-- BEGIN GENERATED:SIMD_SUMMARY -->
- **Negative controls** (`n + m < 32`, no AVX2 kernel can run): 1 of 8 have a 95% interval excluding 1. Observed shifts on these micro-models reflect binary code layout and run-to-run variance under `GOEXPERIMENT=simd`, not vector execution.
- **Instances where AVX2 can run**: 3 faster, 1 slower, 19 with no detectable effect, out of 23.
<!-- END GENERATED:SIMD_SUMMARY -->

<!-- BEGIN GENERATED:SIMD_EFFECT_TABLE -->
| Problem ID | `n + m` | AVX2 `Dot64`/`Axpy64` reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `t1_std_lp` | 6 | no (control) | identical source | 1.03x [0.92x-1.15x] | 0.005 | 0.004 | 11 |
| `t1_std_lp_max` | 6 | no (control) | identical source | 1.01x [0.99x-1.02x] | 0.004 | 0.004 | 11 |
| `t1_std_mip` | 6 | no (control) | identical source | 1.00x [0.99x-1.02x] | 0.005 | 0.006 | 11 |
| `t1_mip_float_obj` | 6 | no (control) | identical source | 0.98x [0.93x-1.03x] | 0.004 | 0.004 | 11 |
| `t1_whiskas` | 11 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.97x [0.94x-0.99x] | 0.005 | 0.006 | 11 |
| `t1_furniture` | 5 | no (control) | identical source | 0.95x [0.88x-1.02x] | 0.016 | 0.017 | 11 |
| `t1_knapsack_12` | 15 | no (control) | identical source | 1.01x [0.99x-1.03x] | 0.102 | 0.101 | 11 |
| `t1_infeasible_mip` | 3 | no (control) | identical source | 0.98x [0.92x-1.05x] | 0.000 | 0.000 | 11 |
| `t1_mad_g2_i4` | 60 | possible | no detectable effect | 1.03x [1.00x-1.07x] | 0.046 | 0.044 | 11 |
| `t1_mad_rand_g2_i4` | 60 | possible | no detectable effect | 1.01x [0.99x-1.03x] | 0.469 | 0.462 | 11 |
| `t2_mkp_30` | 36 | possible | SIMD faster | 1.06x [1.00x-1.11x] | 2.395 | 2.395 | 11 |
| `t2_mkp_50` | 58 | possible | no detectable effect | 1.01x [0.99x-1.04x] | 5.150 | 5.069 | 11 |
| `t2_cflp_36` | 47 | possible | no detectable effect | 1.01x [1.00x-1.02x] | 0.155 | 0.155 | 11 |
| `t2_cflp_49` | 62 | possible | no detectable effect | 0.91x [0.83x-1.00x] | 0.324 | 0.376 | 11 |
| `t2_gap_45` | 58 | possible | SIMD slower | 0.95x [0.90x-1.00x] | 0.855 | 0.866 | 11 |
| `t2_lotsizing_48` | 80 | possible | no detectable effect | 1.01x [0.93x-1.10x] | 3.550 | 3.826 | 11 |
| `t2_binpack_44` | 58 | possible | no detectable effect | 1.01x [0.94x-1.08x] | 1.025 | 1.041 | 11 |
| `t2_setcover_50` | 70 | possible | no detectable effect | 0.94x [0.77x-1.15x] | 0.186 | 0.146 | 11 |
| `t2_mad_g2_i8` | 72 | possible | no detectable effect | 1.05x [0.99x-1.10x] | 0.134 | 0.131 | 11 |
| `t2_mad_g3_i9` | 108 | possible | no detectable effect | 1.08x [0.99x-1.19x] | 0.149 | 0.133 | 11 |
| `t2_mad_g4_i12` | 156 | possible | SIMD faster | 1.01x [1.00x-1.02x] | 0.301 | 0.298 | 11 |
| `t2_mad_rand_g2_i8` | 72 | possible | no detectable effect | 1.01x [0.98x-1.04x] | 3.329 | 3.592 | 11 |
| `t2_mad_rand_g3_i9` | 108 | possible | no detectable effect | 1.01x [0.99x-1.03x] | 18.408 | 16.980 | 11 |
| `t3_mkp_200` | 208 | possible | SIMD faster | 1.03x [1.02x-1.05x] | 22.712 | 21.759 | 5 |
| `t3_cflp_300` | 334 | possible | no detectable effect | 1.07x [0.96x-1.18x] | 6.245 | 6.098 | 5 |
| `t3_lotsizing_504` | 840 | possible | no detectable effect | 1.01x [0.98x-1.03x] | 79.596 | 78.193 | 5 |
| `t3_sched_1000` | 1100 | possible | no detectable effect | 1.03x [0.99x-1.07x] | 7.664 | 7.427 | 5 |
| `t3_mad_g5_i20` | 240 | possible | no detectable effect | 0.93x [0.75x-1.16x] | 0.456 | 0.514 | 5 |
| `t3_mad_g6_i30` | 354 | possible | no detectable effect | 1.00x [0.92x-1.08x] | 0.821 | 0.826 | 5 |
| `t3_mad_g10_i100` | 1340 | possible | no detectable effect | 0.97x [0.86x-1.10x] | 7.441 | 7.805 | 5 |
| `t3_mad_g4_i1000` | 5096 | possible | no detectable effect | 1.07x [0.93x-1.23x] | 30.343 | 27.460 | 5 |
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
| `t1_whiskas` | **0.01** (1 / 0) | 0.00 (1 / 0) | 0.01 (1) | 0.00 (1) | 0.003 | 0.52 | 0.52 |
| `t1_furniture` | **0.02** (1 / 0) | 0.01 (1 / 0) | 0.01 (1) | 0.01 (1) | 0.003 | 1075.00 | 1075.00 |
| `t1_knapsack_12` | **0.10** (1 / 8) | 0.12 (2 / 8) | 0.17 (18) | 0.25 (35) | 0.008 | 513.24 | 578.65 |
| `t1_infeasible_mip` | **0.00** (0 / 0) | 0.00 (0 / 0) | 0.00 (0) | 0.00 (0) | 0.001 | 0.00 | 1.50 |
| `t1_mad_g2_i4` | **0.05** (1 / 0) | 0.04 (1 / 0) | 0.05 (1) | 0.60 (4) | 0.088 | 2400.00 | 2400.00 |
| `t1_mad_rand_g2_i4` | **0.47** (2 / 0) | 0.60 (12 / 0) | 0.56 (12) | 0.81 (109) | 0.106 | 4601.00 | 4257.00 |
| `t2_mkp_30` | **2.39** (5 / 9) | 3.27 (40 / 9) | 1.20 (51) | 1.11 (61) | 0.029 | 1917.24 | 1966.92 |
| `t2_mkp_50` | **5.15** (1 / 4) | 15.04 (2 / 4) | 5.87 (118) | 5.40 (111) | 0.045 | 2620.01 | 2648.37 |
| `t2_cflp_36` | **0.15** (1 / 2) | 0.25 (3 / 2) | 0.18 (7) | 0.19 (7) | 0.026 | 801.17 | 781.97 |
| `t2_cflp_49` | **0.32** (1 / 10) | 0.68 (4 / 10) | 0.33 (9) | 0.30 (9) | 0.038 | 909.02 | 827.30 |
| `t2_gap_45` | **0.85** (1 / 9) | 0.55 (1 / 9) | 1.80 (41) | 2.13 (60) | 0.029 | 195.18 | 178.04 |
| `t2_lotsizing_48` | **3.55** (2 / 37) | 7.20 (25 / 37) | 3.28 (162) | 3.68 (199) | 0.061 | 2245.81 | 2052.34 |
| `t2_binpack_44` | **1.03** (2 / 6) | 1.59 (5 / 6) | 9.33 (772) | 29.61 (1941) | 0.029 | 30.32 | 29.30 |
| `t2_setcover_50` | **0.19** (1 / 6) | 0.37 (2 / 6) | 0.68 (6) | 0.66 (6) | 0.048 | 58.10 | 56.84 |
| `t2_mad_g2_i8` | **0.13** (1 / 0) | 0.89 (8 / 0) | 0.77 (8) | 0.77 (9) | 0.109 | 2400.00 | 2400.00 |
| `t2_mad_g3_i9` | **0.15** (1 / 0) | 0.12 (2 / 0) | 0.12 (2) | 2.79 (13) | 0.257 | 4800.00 | 4800.00 |
| `t2_mad_g4_i12` | **0.30** (1 / 0) | 3.53 (22 / 0) | 3.19 (22) | 5.69 (23) | 0.366 | 8000.00 | 8000.00 |
| `t2_mad_rand_g2_i8` | **3.33** (43 / 0) | 3.09 (112 / 0) | 3.04 (112) | 3.84 (45) | 0.159 | 5975.00 | 5894.00 |
| `t2_mad_rand_g3_i9` | **18.41** (196 / 0) | 32.60 (188 / 0) | 33.75 (188) | 84.22 (682) | 0.289 | 7720.00 | 6060.00 |
| `t3_mkp_200` | **22.71** (250 / 14) | 110.67 (1135 / 16) | 227.24 (5000, `NodeLimit`) | 210.71 (5000, `NodeLimit`) | 0.133 | 12906.80 | 12955.46 |
| `t3_cflp_300` | **6.24** (1 / 28) | 19.32 (54 / 34) | 9.19 (116) | 9.29 (118) | 0.179 | 2187.30 | 2081.53 |
| `t3_lotsizing_504` | **79.60** (2 / 206) | 120.93 (376 / 206) | 250.09 (2801, `TimeLimit`) | 250.01 (2913, `TimeLimit`) | 0.724 | 13120.44 | 10518.99 |
| `t3_sched_1000` | **7.66** (31 / 55) | 28.09 (87 / 53) | 250.12 (1684, `TimeLimit`) | 250.11 (1715, `TimeLimit`) | 0.238 | 46818.28 | 46971.09 |
| `t3_mad_g5_i20` | **0.46** (1 / 0) | 3.16 (17 / 0) | 2.80 (17) | 0.51 (1) | 0.655 | 12000.00 | 12000.00 |
| `t3_mad_g6_i30` | **0.82** (1 / 0) | 10.06 (58 / 0) | 8.32 (58) | 14.17 (74) | 1.582 | 16800.00 | 16800.00 |
| `t3_mad_g10_i100` | **7.44** (2 / 0) | 21.88 (25 / 0) | 20.60 (25) | 250.10 (155, `TimeLimit`) | 2.599 | 88000.00 | 88000.00 |
| `t3_mad_g4_i1000` | **30.34** (1 / 0) | 31.95 (2 / 0) | 30.87 (2) | 250.54 (9, `TimeLimit`) | 57.513 | 208000.00 | 208000.00 |
<!-- END GENERATED:FULL_CHECKPOINT_TABLE -->

## 6. Linear Sum Assignment (`goblin/assign` vs. `scipy.optimize.linear_sum_assignment`)

The 22-family synthetic Linear Sum Assignment corpus (`testdata/assign_corpus/manifest.json`; 11 randomized trials per family for Tiers 1-2 and 5 for Tier 3, 200 instances in total) compares pure-Go `assign.LinearSumFlat` against SciPy's C++ `rectangular_lsap` extension in warm state on bit-identical `float64` cost matrices, timing `linear_sum_assignment` without post-solve NumPy array gather overhead.

### 6.1 Aggregate LSAP Tier Summary

<!-- BEGIN GENERATED:ASSIGN_TIER_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `SciPy Solve / goblin` GeoMean [Clustered 95% CI] | Pooled Trial `SciPy Solve / goblin` | Equal-Family `SciPy Total / goblin` | `goblin` Solve Trial (Med) Sum (ms) | SciPy Solve Trial (Med) Sum (ms) | Per-Instance `SciPy Solve / goblin` Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Micro/Small (`N <= 32`) | 6 (66) | **1.51x** [1.24x-1.83x] | 1.51x | 4.89x | 0.211 (0.0187) | 0.311 (0.0284) | 1.50x [0.89x-2.52x] |
| Tier 2: Medium / Target p90 (`64 <= N <= 256`) | 9 (99) | **2.98x** [1.87x-4.74x] | 2.98x | 2.99x | 9.118 (0.801) | 32.593 (2.948) | 2.56x [1.12x-15.62x] |
| Tier 3: Large Tail (`500 <= N <= 2000`) | 7 (35) | **2.81x** [1.80x-4.39x] | 2.81x | 3.63x | 223.277 (44.167) | 948.944 (190.735) | 2.42x [1.49x-6.16x] |
| Square families ($m = n$) | 16 (146) | **2.74x** [2.00x-3.74x] | 2.67x | 3.91x | 227.618 (44.096) | 970.966 (191.756) | 2.23x [0.89x-15.62x] |
| Rectangular families ($m \neq n$, wide and tall) | 6 (54) | **1.76x** [1.30x-2.38x] | 1.66x | 2.99x | 4.988 (0.890) | 10.881 (1.956) | 1.88x [1.05x-2.54x] |
| Degenerate / structured (ties, rank-1, geometric, sparse) | 7 (65) | **2.27x** [1.14x-4.53x] | 2.41x | 2.96x | 35.976 (6.514) | 65.080 (11.012) | 1.82x [0.89x-15.62x] |
| **All 22 synthetic LSAP families** | 22 (200) | **2.43x** [1.90x-3.10x] | 2.35x | 3.63x | 232.606 (44.986) | 981.847 (193.712) | 2.05x [0.89x-15.62x] |
<!-- END GENERATED:ASSIGN_TIER_SUMMARY_TABLE -->

### 6.2 Full 22-Family LSAP Pipeline Comparison

<!-- BEGIN GENERATED:ASSIGN_PIPELINE_TABLE -->
| Problem ID | Shape ($m \times n$) | Family | Paired `SciPy Solve / goblin` | GoSolve Med (ms) | SciPySolve Med (ms) | GoTotal Med (ms) | SciPyTotal Med (ms) | Go Solve Mean $\pm$ SD (ms) | SciPy Solve Mean $\pm$ SD (ms) | Trial 0 Obj | Parity |
| :--- | :---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `a1_canon_4x4` | $4 \times 4$ | `canonical` | **1.96x** | 0.0005 | 0.0009 | 0.0006 | 0.0117 | $0.0005 \pm 0.0001$ | $0.0010 \pm 0.0001$ | 275.00 | `OK` |
| `a1_unif_10x10` | $10 \times 10$ | `uniform` | **1.44x** | 0.0016 | 0.0024 | 0.0019 | 0.0102 | $0.0016 \pm 0.0004$ | $0.0023 \pm 0.0005$ | 18107.93 | `OK` |
| `a1_ties_20x20` | $20 \times 20$ | `integer_ties` | **1.65x** | 0.0035 | 0.0061 | 0.0044 | 0.0150 | $0.0036 \pm 0.0009$ | $0.0061 \pm 0.0017$ | 4.00 | `OK` |
| `a1_wide_16x32` | $16 \times 32$ | `wide` | **1.20x** | 0.0034 | 0.0038 | 0.0044 | 0.0140 | $0.0033 \pm 0.0006$ | $0.0039 \pm 0.0008$ | 5044.66 | `OK` |
| `a1_tall_32x16` | $32 \times 16$ | `tall` | **1.26x** | 0.0036 | 0.0044 | 0.0047 | 0.0151 | $0.0036 \pm 0.0007$ | $0.0045 \pm 0.0008$ | 2840.65 | `OK` |
| `a1_sparse_24x24` | $24 \times 24$ | `sparse` | **1.65x** | 0.0061 | 0.0108 | 0.0100 | 0.0325 | $0.0065 \pm 0.0021$ | $0.0105 \pm 0.0020$ | 2261.00 | `OK` |
| `a2_unif_64x64` | $64 \times 64$ | `uniform` | **2.72x** | 0.0278 | 0.0718 | 0.0339 | 0.0984 | $0.0260 \pm 0.0062$ | $0.0694 \pm 0.0105$ | 16825.55 | `OK` |
| `a2_unif_100x100` | $100 \times 100$ | `uniform` | **3.25x** | 0.0533 | 0.175 | 0.0742 | 0.223 | $0.0549 \pm 0.0114$ | $0.177 \pm 0.0257$ | 15794.03 | `OK` |
| `a2_ties_100x100` | $100 \times 100$ | `integer_ties` | **2.12x** | 0.0478 | 0.0944 | 0.0696 | 0.141 | $0.0450 \pm 0.0039$ | $0.0962 \pm 0.0140$ | 1.00 | `OK` |
| `a2_geom_100x100` | $100 \times 100$ | `geometric` | **1.60x** | 0.139 | 0.220 | 0.158 | 0.266 | $0.149 \pm 0.0448$ | $0.233 \pm 0.0439$ | 610058.93 | `OK` |
| `a2_rank1_100x100` | $100 \times 100$ | `rank1` | **12.19x** | 0.0612 | 0.687 | 0.0768 | 0.765 | $0.0572 \pm 0.0094$ | $0.688 \pm 0.0197$ | 20173201.47 | `OK` |
| `a2_wide_80x200` | $80 \times 200$ | `wide` | **2.04x** | 0.0357 | 0.0697 | 0.0615 | 0.144 | $0.0350 \pm 0.0028$ | $0.0714 \pm 0.0078$ | 3410.92 | `OK` |
| `a2_tall_200x80` | $200 \times 80$ | `tall` | **1.90x** | 0.0406 | 0.0796 | 0.0759 | 0.153 | $0.0427 \pm 0.0096$ | $0.0799 \pm 0.0070$ | 4329.48 | `OK` |
| `a2_max_128x128` | $128 \times 128$ | `maximize` | **3.41x** | 0.0821 | 0.276 | 0.109 | 0.352 | $0.0833 \pm 0.0111$ | $0.284 \pm 0.0329$ | 1233885.41 | `OK` |
| `a2_unif_256x256` | $256 \times 256$ | `uniform` | **3.81x** | 0.313 | 1.274 | 0.453 | 1.672 | $0.336 \pm 0.0653$ | $1.265 \pm 0.126$ | 14858.73 | `OK` |
| `a3_unif_500x500` | $500 \times 500$ | `uniform` | **4.06x** | 1.235 | 5.233 | 1.598 | 7.983 | $1.318 \pm 0.221$ | $5.305 \pm 0.351$ | 16720.22 | `OK` |
| `a3_ties_500x500` | $500 \times 500$ | `integer_ties` | **1.68x** | 0.884 | 1.492 | 1.474 | 4.231 | $0.886 \pm 0.0508$ | $1.490 \pm 0.0514$ | 0.00 | `OK` |
| `a3_geom_500x500` | $500 \times 500$ | `geometric` | **1.64x** | 5.373 | 8.501 | 5.971 | 9.634 | $5.735 \pm 2.076$ | $9.252 \pm 2.691$ | 1396753.69 | `OK` |
| `a3_wide_250x1000` | $250 \times 1000$ | `wide` | **2.31x** | 0.368 | 0.828 | 0.755 | 3.801 | $0.368 \pm 0.0440$ | $0.847 \pm 0.0563$ | 2515.07 | `OK` |
| `a3_tall_1000x250` | $1000 \times 250$ | `tall` | **2.21x** | 0.439 | 0.970 | 1.061 | 3.925 | $0.443 \pm 0.0391$ | $0.978 \pm 0.0274$ | 2394.37 | `OK` |
| `a3_unif_1000x1000` | $1000 \times 1000$ | `uniform` | **5.02x** | 5.757 | 28.223 | 7.375 | 40.926 | $5.677 \pm 0.329$ | $28.526 \pm 2.289$ | 16203.23 | `OK` |
| `a3_unif_2000x2000` | $2000 \times 2000$ | `uniform` | **4.78x** | 30.111 | 145.488 | 39.665 | 195.514 | $30.229 \pm 4.378$ | $143.391 \pm 8.811$ | 16450.52 | `OK` |
<!-- END GENERATED:ASSIGN_PIPELINE_TABLE -->

### 6.3 LSAP Scalar vs. `GOEXPERIMENT=simd` (`AllAbsLE64`, `MinReducedSkip64`, `InitReducedRow64`, and `Min2ReducedRow64`)

<!-- BEGIN GENERATED:ASSIGN_SIMD_SUMMARY -->
- **Negative controls** (`max(rows, cols) < 32` with no `>= 8x8` tall transpose and either fused square `Minimize` non-sparse path or `rows * cols < 32`, so no AVX2 kernel runs): 1 of 3 have a 95% interval excluding 1.
- **Instances where AVX2 kernels run** (`max(rows, cols) >= 32`, tall `rows > cols` with `>= 8x8`, or fallback `AllAbsLE64`/`ValidateAndNegate64` at `rows * cols >= 32`): 18 faster, 1 slower, 0 with no detectable effect, out of 19.
<!-- END GENERATED:ASSIGN_SIMD_SUMMARY -->

<!-- BEGIN GENERATED:ASSIGN_SIMD_TABLE -->
| Problem ID | Shape ($m \times n$) | `max(m, n)` | AVX2 kernels reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | :---: | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `a1_canon_4x4` | $4 \times 4$ | 4 | no (control) | identical source | 0.96x [0.91x-1.00x] | 0.0005 | 0.0005 | 11 |
| `a1_unif_10x10` | $10 \times 10$ | 10 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.07x [1.03x-1.11x] | 0.0016 | 0.0015 | 11 |
| `a1_ties_20x20` | $20 \times 20$ | 20 | no (control) | identical source | 0.98x [0.95x-1.00x] | 0.0035 | 0.0036 | 11 |
| `a1_wide_16x32` | $16 \times 32$ | 32 | possible | SIMD faster | 1.08x [1.06x-1.11x] | 0.0034 | 0.0032 | 11 |
| `a1_tall_32x16` | $32 \times 16$ | 32 | possible | SIMD faster | 1.13x [1.11x-1.15x] | 0.0036 | 0.0031 | 11 |
| `a1_sparse_24x24` | $24 \times 24$ | 24 | possible | SIMD slower | 0.94x [0.90x-0.99x] | 0.0061 | 0.0062 | 11 |
| `a2_unif_64x64` | $64 \times 64$ | 64 | possible | SIMD faster | 1.24x [1.20x-1.28x] | 0.0278 | 0.0226 | 11 |
| `a2_unif_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.29x [1.26x-1.32x] | 0.0533 | 0.0418 | 11 |
| `a2_ties_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.63x [1.57x-1.69x] | 0.0478 | 0.0294 | 11 |
| `a2_geom_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.73x [1.66x-1.79x] | 0.139 | 0.0808 | 11 |
| `a2_rank1_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.25x [1.18x-1.33x] | 0.0612 | 0.0464 | 11 |
| `a2_wide_80x200` | $80 \times 200$ | 200 | possible | SIMD faster | 1.27x [1.23x-1.31x] | 0.0357 | 0.0281 | 11 |
| `a2_tall_200x80` | $200 \times 80$ | 200 | possible | SIMD faster | 1.30x [1.26x-1.34x] | 0.0406 | 0.0313 | 11 |
| `a2_max_128x128` | $128 \times 128$ | 128 | possible | SIMD faster | 1.37x [1.33x-1.42x] | 0.0821 | 0.0576 | 11 |
| `a2_unif_256x256` | $256 \times 256$ | 256 | possible | SIMD faster | 1.58x [1.52x-1.65x] | 0.313 | 0.200 | 11 |
| `a3_unif_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 1.60x [1.38x-1.86x] | 1.235 | 0.759 | 5 |
| `a3_ties_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.42x [2.23x-2.61x] | 0.884 | 0.366 | 5 |
| `a3_geom_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.50x [2.33x-2.68x] | 5.373 | 1.960 | 5 |
| `a3_wide_250x1000` | $250 \times 1000$ | 1000 | possible | SIMD faster | 1.87x [1.80x-1.94x] | 0.368 | 0.205 | 5 |
| `a3_tall_1000x250` | $1000 \times 250$ | 1000 | possible | SIMD faster | 1.59x [1.34x-1.89x] | 0.439 | 0.267 | 5 |
| `a3_unif_1000x1000` | $1000 \times 1000$ | 1000 | possible | SIMD faster | 1.43x [1.38x-1.48x] | 5.757 | 3.895 | 5 |
| `a3_unif_2000x2000` | $2000 \times 2000$ | 2000 | possible | SIMD faster | 1.44x [1.38x-1.50x] | 30.111 | 20.724 | 5 |
<!-- END GENERATED:ASSIGN_SIMD_TABLE -->

## 7. Production Binary Footprint and Linker Dead-Code Elimination

Standalone `CGO_ENABLED=0` binaries compiled across the four canonical `goblin/assign` and `goblin` build profiles (`bench/results/goblin_binary_size.json`), verifying that unreferenced `WithCertified`, `WithVIPRTrace`, `encoding/json`, and (in `goblin/assign`) `math/big` symbols are eliminated by the Go linker:

<!-- BEGIN GENERATED:BINARY_SIZE_TABLE -->
| Profile | Default Raw / Stripped (KiB) | `GOEXPERIMENT=simd` Raw / Stripped (KiB) | Stripped Delta vs. Default | `goblin` Text (KiB) | `math/big` Syms | `encoding/json` Syms | `VIPR` Syms | `Certif` Syms |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `assign` default (`LinearSum` + `SolveInto`) | 2822.7 / **1768.2** | 2858.1 / **1832.2** | baseline | 118.7 | `0` | `0` | `0` | `0` |
| `assign` certified (`+ assign.WithCertified(true)`) | 2942.9 / **1844.2** | 2980.6 / **1916.2** | +76.0 KiB (+4.3%) | 177.2 | `0` | `0` | `0` | `17` |
| `goblin` default (`Model.Solve`, `DefaultOptions`) | 5928.6 / **3784.2** | 5811.6 / **3804.2** | baseline | 1174.0 | `130` | `0` | `0` | `0` |
| `goblin` certified + VIPR (`+ WithCertified + WithVIPRTrace`) | 7466.5 / **4828.2** | 7328.3 / **4848.2** | +1044.0 KiB (+27.6%) | 1790.8 | `159` | `0` | `236` | `21` |
<!-- END GENERATED:BINARY_SIZE_TABLE -->

## 8. Combinatorial Group-Item Allocation (Automatic `Model.Solve` Dispatch vs. Pure Branch-and-Cut)

The 13-family combinatorial MAD corpus (`testdata/mad_corpus/manifest.json`; 131 randomized trials across the `pmad_base_g10_i2` base instance with exact Trial-0 optimum `24137`, 8 PMAD families across $G \in \{6, 10, 20\}$, $I \in \{4..12\}$, and $\lambda \in \{0.25, 1.0\}$, plus 4 random-weight controls) evaluates default `Model.Solve` (automatic algebraic MAD detection routed to `internal/mad`, alongside internal `StrategyDP` and `StrategyBruteForce` breakdowns when DFS states are at most `250,000`) against 250 ms-capped pure Branch-and-Cut (`WithCombinatorialSearch(false)` on `BackendGo`, in-process `BackendCBC`, and Python `PuLP + CBC` subprocess execution) with `1e-9` combinatorial parity and `[BestBound, Incumbent]` containment.

### 8.1 Aggregate Combinatorial MAD Summary

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Auto Trial (Med) Sum (ms) | DP Trial (Med) Sum (ms) | DFS Trial (Med) Sum (ms) | MILP Go Trial (Med) Sum (ms) [Opt] | In-Process CBC Trial (Med) Sum (ms) [Opt] | Python PuLP+CBC Trial (Med) Sum (ms) [Opt] | Equal-Family `MILP Go / Auto` [95% CI] | Equal-Family `CBC / Auto` [95% CI] | Equal-Family `Python / Auto` [95% CI] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| PMAD base (`G = 10, I = 2`) | 1 (11) | 0.386 (0.0340) | 0.102 (0.0093) | 1.004 (0.0904) | 912.7 (16.7) [8/11] | 725.3 (64.9) [11/11] | 1599.7 (178.1) [11/11] | **799.9x** | **1712.4x** | **3423.7x** |
| PMAD small & medium (`I <= 10`) | 6 (66) | 98.148 (8.855) | 95.925 (8.708) | 390.470 (35.583) [2/6] | 15649.6 (1500.7) [9/66] | 12715.6 (1164.4) [29/66] | 15940.3 (1449.8) [23/66] | **430.6x** [78.6x-2358.3x] | **310.0x** [82.9x-1158.9x] | **434.4x** [89.8x-2101.3x] |
| PMAD large (`I = 12`) | 2 (10) | 306.092 (60.785) | 303.303 (60.375) | skip (>250k) | 2502.3 (500.4) [0/10] | 2546.2 (509.1) [0/10] | 2768.3 (553.3) [0/10] | **8.8x** [0.1x-1024.8x] | **8.9x** [0.1x-909.0x] | **9.7x** [0.1x-698.7x] |
| Random-weight MAD controls (`I <= 12`) | 4 (44) | 4.979 (0.452) | 4.176 (0.378) | 293.292 (26.460) | 2212.0 (258.8) [39/44] | 3869.8 (372.5) [35/44] | 5032.1 (508.8) [34/44] | **123.7x** [22.6x-677.4x] | **598.3x** [287.3x-1246.0x] | **1177.1x** [550.8x-2515.4x] |
| **All 13 combinatorial MAD families** | 13 (131) | 409.605 (70.126) | 403.506 (69.471) | 684.766 (62.133) [7/13] | 21276.6 (2276.6) [56/131] | 19856.8 (2110.9) [75/131] | 25340.4 (2690.0) [68/131] | **169.0x** [54.3x-526.3x] | **250.7x** [85.5x-735.4x] | **385.4x** [113.4x-1309.9x] |
<!-- END GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->

### 8.2 Full 13-Family Combinatorial MAD Pipeline Comparison

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
| Problem ID | $G \times I \times T$ | $\lambda$ | Auto Strategy | Auto Med (ms) | DP Med (ms) | DFS Med (ms) | MILP Go 250 ms | In-Process CBC 250 ms | Python PuLP+CBC 250 ms | Trial 0 Obj | Parity |
| :--- | :---: | ---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `pmad_base_g10_i2` | $10 \times 2 \times 6$ | 1.00 | `DP` | 0.0340 | 0.0093 | 0.0904 | 16.70 (8/11 opt) | 64.91 (`Optimal`) | 178.09 (`Optimal`) | 24137.0 | `OK` |
| `pmad_g6_i6_lam025` | $6 \times 6 \times 6$ | 0.25 | `DP` | 0.112 | 0.0878 | 26.851 | 250.02 (5/11 opt) | 99.88 (`Optimal`) | 174.59 (`Optimal`) | 13259.5 | `OK` |
| `pmad_g6_i10_lam10` | $6 \times 10 \times 6$ | 1.00 | `DP` | 2.800 | 2.861 | skip (>250k) | 250.07 (`TimeLimit`) | 251.96 (1/11 opt) | 274.62 (`TimeLimit`) | 14018.0 | `OK` |
| `pmad_g6_i12_lam025` | $6 \times 12 \times 6$ | 0.25 | `DP` | 19.530 | 19.273 | skip (>250k) | 250.10 (`TimeLimit`) | 251.81 (`TimeLimit`) | 265.95 (`TimeLimit`) | 9787.0 | `OK` |
| `pmad_g10_i4_lam025` | $10 \times 4 \times 6$ | 0.25 | `DP` | 0.0626 | 0.0332 | 8.731 | 250.06 (4/11 opt) | 53.87 (`Optimal`) | 148.13 (`Optimal`) | 23954.0 | `OK` |
| `pmad_g10_i8_lam10` | $10 \times 8 \times 6$ | 1.00 | `DP` | 0.753 | 0.725 | skip (>250k) | 250.11 (`TimeLimit`) | 252.39 (3/11 opt) | 281.96 (`TimeLimit`) | 21928.0 | `OK` |
| `pmad_g10_i10_lam025` | $10 \times 10 \times 6$ | 0.25 | `DP` | 4.825 | 4.741 | skip (>250k) | 250.20 (`TimeLimit`) | 252.11 (1/11 opt) | 284.00 (1/11 opt) | 22570.0 | `OK` |
| `pmad_g20_i6_lam10` | $20 \times 6 \times 6$ | 1.00 | `DP` | 0.302 | 0.260 | skip (>250k) | 250.22 (`TimeLimit`) | 254.19 (2/11 opt) | 286.54 (`TimeLimit`) | 43530.0 | `OK` |
| `pmad_g20_i12_lam10` | $20 \times 12 \times 6$ | 1.00 | `DP` | 41.255 | 41.102 | skip (>250k) | 250.32 (`TimeLimit`) | 257.26 (`TimeLimit`) | 287.30 (`TimeLimit`) | 38256.0 | `OK` |
| `mad_comb_rand_g2_i4` | $2 \times 4 \times 6$ | 0.00 | `BruteForce` | 0.0162 | 0.0037 | 0.0022 | 0.52 (`Optimal`) | 10.37 (`Optimal`) | 34.93 (`Optimal`) | 4601.0 | `OK` |
| `mad_comb_rand_g2_i8` | $2 \times 8 \times 6$ | 0.00 | `BruteForce` | 0.0348 | 0.0309 | 0.0184 | 3.08 (`Optimal`) | 12.33 (`Optimal`) | 45.13 (`Optimal`) | 5975.0 | `OK` |
| `mad_comb_rand_g3_i9` | $3 \times 9 \times 6$ | 0.00 | `DP` | 0.0665 | 0.0436 | 0.249 | 17.21 (`Optimal`) | 98.70 (`Optimal`) | 165.56 (`Optimal`) | 7720.0 | `OK` |
| `mad_comb_rand_g4_i12` | $4 \times 12 \times 6$ | 0.00 | `DP` | 0.335 | 0.300 | 26.191 | 238.03 (6/11 opt) | 251.14 (2/11 opt) | 263.18 (1/11 opt) | 7905.0 | `OK` |
<!-- END GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
