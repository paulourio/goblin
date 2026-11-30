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
- **Unified telemetry source**: fingerprint `e6b940c403d75ab0` (working tree on top of commit `1f668f0a3028e5ed4ea149566b44ada20bd5e659`), Go toolchains default `go1.27.3-X:nodwarf5` and SIMD `go1.27.3-X:simd`, Linux kernel `6.18.64-gentoo-r1-x86_64`; the documentation gate rejects any telemetry file whose commit, fingerprint, toolchain SIMD mode, or kernel differs.
- **CPU affinity**: goblin `2`; Python + CBC `2`; Python + SciPy `2`.
- **Python MILP reference**: PuLP `4.2.0`, `CBC devel (git:c1c171ec)` (`cbc`, SHA-256 `0be2af228dd0056d`, `ratioGap=1e-6`, `allowableGap=1e-6`).
- **Python LSAP reference**: SciPy `1.18.1` (`scipy.optimize.linear_sum_assignment`, C++ `rectangular_lsap`), NumPy `2.5.4`.
- **CBC subprocess spawn floor**: 6.97 ms median on a 1-variable MILP and 6.60 ms median on a 1-variable LP (measured separately for provenance; summary tables report unadjusted wall times and paired ratios without floor subtraction).
- **goblin `WithCBC()` backend**: COIN-OR CBC/CLP `devel` (commit `c1c171ec`, vendored in `third_party/Cbc` and built with `-O3 -DNDEBUG`), linked in-process through `cgo` when built with `-tags cbc` (`gb.WithCBC()`). Both Python `PuLP + CBC` and in-process `BackendCBC` run the same `c1c171ec` solver stack at matching `1e-6` relative and absolute MIP gap tolerances; untouched default settings map `MaxCutPasses` to `passC = 30` on `BackendCBC`, neither backend caps nodes by default, and both honor explicit `WithMaxNodes` and `WithMaxCutPasses` overrides.
<!-- END GENERATED:PROVENANCE -->

## 2. Aggregate Workload Tier Summary

Tier 1 micro-models are dominated by Python subprocess spawn overhead, and the planted-gap MAD family is constructed so that root heuristics close the gap without branching; the bold row isolates solver-dominated Tier 2 and Tier 3 non-planted MILPs across paired trial instances.

<!-- BEGIN GENERATED:TIER_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `Py / Go` GeoMean [Clustered 95% CI] | Pooled Trial `Py / Go` | Equal-Family `Go / CBC` | `Go` Trial (Med) Sum (ms) | `CBC` Trial (Med) Sum (ms) | `Py` Trial (Med) Sum (ms) | Per-Instance `Py / Go` Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Canonical micro-models (`N <= 26`, spawn-dominated) | 10 (110) | **412.14x** [183.45x-925.90x] | 412.14x | 0.05x | 8.8 (0.7) | 148.6 (14.0) | 1108.0 (104.0) | 680.93x [41.41x-1713.83x] |
| Tier 2: Target p90 MILPs (`30 <= N <= 84`) | 13 (143) | **19.46x** [11.75x-32.23x] | 19.46x | 0.18x | 541.0 (36.2) | 1685.0 (150.9) | 4365.7 (423.0) | 23.46x [1.35x-163.56x] |
| Tier 3: Large tail MILPs (`145 <= N <= 4036`) | 8 (40) | **9.60x** [4.58x-20.14x] | 9.60x | 0.27x | 880.0 (164.7) | 2486.1 (506.2) | 6219.0 (1070.2) | 9.61x [1.07x-59.21x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **12.52x** [7.35x-21.32x] | 13.84x | 0.22x | 1101.6 (153.7) | 2862.1 (375.1) | 6813.4 (991.8) | 12.91x [1.35x-163.56x] |
| Tier 3 non-MAD MILPs | 4 (20) | **7.28x** [1.29x-41.01x] | 7.28x | 0.30x | 570.2 (118.3) | 1234.7 (229.0) | 2805.2 (600.9) | 5.10x [1.45x-59.21x] |
| Planted-gap MAD family (zero root LP gap by design) | 8 (64) | **26.03x** [11.54x-58.71x] | 34.10x | 0.18x | 320.4 (47.3) | 1321.4 (283.1) | 3881.7 (511.5) | 39.34x [1.07x-144.84x] |
| Random-weight MAD (negative controls) | 3 (33) | **16.48x** [0.78x-346.30x] | 16.48x | 0.19x | 316.7 (21.8) | 941.4 (95.1) | 2253.9 (249.0) | 16.31x [1.35x-118.39x] |
| All non-planted families (Tiers 1-3) | 23 (229) | **51.88x** [21.31x-126.32x] | 63.73x | 0.12x | 1109.4 (154.3) | 2998.4 (388.0) | 7810.9 (1085.7) | 46.84x [1.35x-1713.83x] |
| All 31 synthetic corpus families | 31 (293) | **43.42x** [22.03x-85.57x] | 55.60x | 0.13x | 1429.8 (201.7) | 4319.7 (671.1) | 11692.6 (1597.3) | 42.33x [1.07x-1713.83x] |
<!-- END GENERATED:TIER_SUMMARY_TABLE -->

### 2.1 Pure-Go vs. In-Process C++ CBC Aggregate Summary

Comparing `BackendGo` directly against in-process `BackendCBC` removes Python MPS formatting and subprocess spawn overhead across the same five workload subsets:

<!-- BEGIN GENERATED:CBC_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `BackendCBC / BackendGo` Total [Clustered 95% CI] | Equal-Family `BackendCBC / BackendGo` Solve [Clustered 95% CI] | `BackendGo` Trial (Med) Sum (ms) | `BackendCBC` Trial (Med) Sum (ms) | Per-Instance `CBC / Go` Total Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Micro-models (`N <= 26`) | 10 (110) | **21.89x** [9.64x-49.71x] | **42.54x** [13.58x-133.23x] | 8.8 (0.7) | 148.6 (14.0) | 15.62x [3.48x-141.08x] |
| Tier 2: Medium MILPs (`30 <= N <= 84`) | 13 (143) | **5.48x** [4.00x-7.51x] | **6.13x** [4.25x-8.83x] | 541.0 (36.2) | 1685.0 (150.9) | 5.77x [0.55x-42.85x] |
| Tier 3: Large MILPs (`145 <= N <= 4036`) | 8 (40) | **3.66x** [2.09x-6.42x] | **4.06x** [2.21x-7.47x] | 880.0 (164.7) | 2486.1 (506.2) | 3.58x [0.40x-14.40x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **4.61x** [3.13x-6.77x] | **4.83x** [3.18x-7.32x] | 1101.6 (153.7) | 2862.1 (375.1) | 5.10x [0.55x-42.85x] |
| All 31 synthetic families | 31 (293) | **7.72x** [5.19x-11.48x] | **10.30x** [6.09x-17.42x] | 1429.8 (201.7) | 4319.7 (671.1) | 6.98x [0.40x-141.08x] |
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
| `t1_std_lp` | 3 | 3 | **905.9x** [578.7x-1129.7x] | 0.01 | 6.98 | 0.00 | 6.91 | 0.003 | 0.067 | `OK` |
| `t1_std_lp_max` | 3 | 3 | **1008.5x** [703.3x-1254.7x] | 0.01 | 6.52 | 0.00 | 6.46 | 0.003 | 0.058 | `OK` |
| `t1_std_mip` | 3 | 3 | **920.6x** [734.1x-1039.5x] | 0.01 | 7.57 | 0.00 | 7.51 | 0.003 | 0.058 | `OK` |
| `t1_mip_float_obj` | 3 | 3 | **996.5x** [798.9x-1135.1x] | 0.01 | 7.79 | 0.00 | 7.73 | 0.003 | 0.063 | `OK` |
| `t1_whiskas` | 6 | 5 | **580.4x** [463.6x-659.3x] | 0.01 | 6.68 | 0.01 | 6.60 | 0.006 | 0.085 | `OK` |
| `t1_furniture` | 2 | 3 | **287.0x** [82.3x-1164.1x] | 0.02 | 8.05 | 0.02 | 7.99 | 0.004 | 0.060 | `OK` |
| `t1_knapsack_12` | 12 | 3 | **95.3x** [46.8x-259.3x] | 0.12 | 9.82 | 0.11 | 9.72 | 0.012 | 0.097 | `OK` |
| `t1_infeasible_mip` | 2 | 1 | **1349.7x** [896.2x-1713.8x] | 0.00 | 6.35 | 0.00 | 6.30 | 0.004 | 0.046 | `OK` |
| `t1_mad_g2_i4` | 26 | 34 | **117.8x** [70.2x-144.8x] | 0.08 | 10.11 | 0.05 | 9.89 | 0.030 | 0.228 | `OK` |
| `t1_mad_rand_g2_i4` | 26 | 34 | **66.8x** [41.4x-118.4x] | 0.48 | 34.18 | 0.46 | 33.94 | 0.026 | 0.235 | `OK` |
| `t2_mkp_30` | 30 | 6 | **10.2x** [5.2x-14.7x] | 2.42 | 28.31 | 2.40 | 28.12 | 0.020 | 0.175 | `OK` |
| `t2_mkp_50` | 50 | 8 | **5.0x** [2.6x-30.3x] | 5.16 | 17.27 | 5.13 | 17.00 | 0.031 | 0.260 | `OK` |
| `t2_cflp_36` | 36 | 11 | **56.0x** [23.5x-163.6x] | 0.18 | 9.95 | 0.16 | 9.76 | 0.019 | 0.181 | `OK` |
| `t2_cflp_49` | 49 | 13 | **30.9x** [19.0x-75.7x] | 0.40 | 10.87 | 0.36 | 10.65 | 0.041 | 0.217 | `OK` |
| `t2_gap_45` | 45 | 13 | **18.7x** [4.5x-69.9x] | 0.90 | 14.42 | 0.87 | 14.22 | 0.023 | 0.208 | `OK` |
| `t2_lotsizing_48` | 48 | 32 | **11.9x** [5.2x-31.4x] | 3.73 | 68.86 | 3.67 | 68.62 | 0.028 | 0.242 | `OK` |
| `t2_binpack_44` | 44 | 14 | **12.8x** [5.3x-24.0x] | 1.03 | 13.65 | 1.00 | 13.45 | 0.023 | 0.202 | `OK` |
| `t2_setcover_50` | 50 | 20 | **48.5x** [6.6x-144.2x] | 0.22 | 12.84 | 0.15 | 12.51 | 0.034 | 0.319 | `OK` |
| `t2_mad_g2_i8` | 34 | 38 | **48.3x** [22.3x-61.4x] | 0.20 | 9.87 | 0.14 | 9.57 | 0.046 | 0.295 | `OK` |
| `t2_mad_g3_i9` | 54 | 54 | **54.4x** [40.0x-65.0x] | 0.18 | 10.24 | 0.13 | 9.84 | 0.051 | 0.415 | `OK` |
| `t2_mad_g4_i12` | 84 | 72 | **26.5x** [22.9x-33.3x] | 0.47 | 11.99 | 0.33 | 11.34 | 0.123 | 0.612 | `OK` |
| `t2_mad_rand_g2_i8` | 34 | 38 | **9.8x** [3.5x-27.0x] | 3.00 | 47.89 | 2.97 | 47.57 | 0.037 | 0.310 | `OK` |
| `t2_mad_rand_g3_i9` | 54 | 54 | **6.8x** [1.3x-28.7x] | 18.35 | 166.90 | 18.16 | 166.46 | 0.065 | 0.436 | `OK` |
| `t3_mkp_200` | 200 | 8 | **4.2x** [3.2x-5.2x] | 23.28 | 114.52 | 23.20 | 113.92 | 0.081 | 0.602 | `OK` |
| `t3_cflp_300` | 300 | 34 | **30.5x** [7.5x-59.2x] | 6.34 | 249.16 | 6.24 | 248.24 | 0.100 | 0.915 | `OK` |
| `t3_lotsizing_504` | 504 | 336 | **2.5x** [1.5x-4.3x] | 80.71 | 155.86 | 80.49 | 154.00 | 0.220 | 1.874 | `OK` |
| `t3_sched_1000` | 1000 | 100 | **8.8x** [4.1x-14.8x] | 7.96 | 81.32 | 7.64 | 78.52 | 0.313 | 2.764 | `OK` |
| `t3_mad_g5_i20` | 145 | 95 | **27.1x** [15.1x-38.7x] | 0.55 | 18.87 | 0.43 | 17.73 | 0.123 | 1.103 | `OK` |
| `t3_mad_g6_i30` | 234 | 120 | **16.5x** [10.6x-24.1x] | 1.09 | 19.35 | 0.83 | 17.62 | 0.222 | 1.745 | `OK` |
| `t3_mad_g10_i100` | 1090 | 250 | **5.7x** [1.1x-15.4x] | 8.74 | 60.62 | 7.49 | 52.99 | 1.079 | 8.154 | `OK` |
| `t3_mad_g4_i1000` | 4036 | 1060 | **10.2x** [4.4x-23.8x] | 36.00 | 370.50 | 30.79 | 336.25 | 4.326 | 34.657 | `OK` |
<!-- END GENERATED:FULL_PIPELINE_TABLE -->

## 4. Scalar vs. `GOEXPERIMENT=simd` Build

Ratios are geometric means of per-trial `scalar / SIMD` solve times over the same instances, with 95% t-intervals on the log ratios. "Reachable" is a necessary condition only: the AVX2 `Dot64`/`Axpy64`/`Scale64` paths need a slice of length at least 32, which requires `n + m >= 32`.

<!-- BEGIN GENERATED:SIMD_SUMMARY -->
- **Negative controls** (`n + m < 32`, no AVX2 kernel can run): 4 of 8 have a 95% interval excluding 1. Observed shifts on these micro-models reflect binary code layout and run-to-run variance under `GOEXPERIMENT=simd`, not vector execution.
- **Instances where AVX2 can run**: 3 faster, 0 slower, 20 with no detectable effect, out of 23.
<!-- END GENERATED:SIMD_SUMMARY -->

<!-- BEGIN GENERATED:SIMD_EFFECT_TABLE -->
| Problem ID | `n + m` | AVX2 `Dot64`/`Axpy64` reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `t1_std_lp` | 6 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.88x [0.83x-0.94x] | 0.003 | 0.004 | 11 |
| `t1_std_lp_max` | 6 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.84x [0.74x-0.96x] | 0.003 | 0.004 | 11 |
| `t1_std_mip` | 6 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.85x [0.77x-0.94x] | 0.005 | 0.005 | 11 |
| `t1_mip_float_obj` | 6 | no (control) | identical source | 1.02x [0.99x-1.05x] | 0.004 | 0.004 | 11 |
| `t1_whiskas` | 11 | no (control) | identical source | 1.00x [0.99x-1.02x] | 0.005 | 0.005 | 11 |
| `t1_furniture` | 5 | no (control) | identical source | 1.01x [0.92x-1.10x] | 0.016 | 0.016 | 11 |
| `t1_knapsack_12` | 15 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.05x [1.02x-1.09x] | 0.106 | 0.101 | 11 |
| `t1_infeasible_mip` | 3 | no (control) | identical source | 1.03x [1.00x-1.07x] | 0.000 | 0.000 | 11 |
| `t1_mad_g2_i4` | 60 | possible | no detectable effect | 1.03x [0.97x-1.09x] | 0.048 | 0.046 | 11 |
| `t1_mad_rand_g2_i4` | 60 | possible | no detectable effect | 0.91x [0.76x-1.10x] | 0.458 | 0.483 | 11 |
| `t2_mkp_30` | 36 | possible | no detectable effect | 1.00x [0.98x-1.02x] | 2.399 | 2.363 | 11 |
| `t2_mkp_50` | 58 | possible | SIMD faster | 1.02x [1.01x-1.03x] | 5.131 | 5.007 | 11 |
| `t2_cflp_36` | 47 | possible | no detectable effect | 1.01x [0.98x-1.03x] | 0.162 | 0.156 | 11 |
| `t2_cflp_49` | 62 | possible | no detectable effect | 1.01x [0.95x-1.09x] | 0.359 | 0.374 | 11 |
| `t2_gap_45` | 58 | possible | no detectable effect | 1.01x [0.91x-1.11x] | 0.872 | 0.867 | 11 |
| `t2_lotsizing_48` | 80 | possible | no detectable effect | 0.99x [0.96x-1.03x] | 3.665 | 3.953 | 11 |
| `t2_binpack_44` | 58 | possible | no detectable effect | 1.01x [0.98x-1.05x] | 1.003 | 1.007 | 11 |
| `t2_setcover_50` | 70 | possible | no detectable effect | 1.09x [0.94x-1.26x] | 0.148 | 0.144 | 11 |
| `t2_mad_g2_i8` | 72 | possible | no detectable effect | 0.91x [0.82x-1.01x] | 0.140 | 0.158 | 11 |
| `t2_mad_g3_i9` | 108 | possible | no detectable effect | 1.02x [0.99x-1.04x] | 0.126 | 0.124 | 11 |
| `t2_mad_g4_i12` | 156 | possible | no detectable effect | 1.00x [0.95x-1.04x] | 0.331 | 0.332 | 11 |
| `t2_mad_rand_g2_i8` | 72 | possible | no detectable effect | 0.98x [0.96x-1.01x] | 2.965 | 3.144 | 11 |
| `t2_mad_rand_g3_i9` | 108 | possible | no detectable effect | 0.99x [0.96x-1.02x] | 18.159 | 17.073 | 11 |
| `t3_mkp_200` | 208 | possible | SIMD faster | 1.06x [1.04x-1.07x] | 23.197 | 21.745 | 5 |
| `t3_cflp_300` | 334 | possible | no detectable effect | 1.05x [0.94x-1.16x] | 6.241 | 6.395 | 5 |
| `t3_lotsizing_504` | 840 | possible | no detectable effect | 1.01x [0.99x-1.03x] | 80.488 | 79.333 | 5 |
| `t3_sched_1000` | 1100 | possible | no detectable effect | 0.99x [0.91x-1.09x] | 7.643 | 7.582 | 5 |
| `t3_mad_g5_i20` | 240 | possible | no detectable effect | 1.10x [0.90x-1.34x] | 0.432 | 0.430 | 5 |
| `t3_mad_g6_i30` | 354 | possible | no detectable effect | 1.00x [0.84x-1.20x] | 0.830 | 0.796 | 5 |
| `t3_mad_g10_i100` | 1340 | possible | no detectable effect | 1.00x [0.91x-1.09x] | 7.487 | 7.799 | 5 |
| `t3_mad_g4_i1000` | 5096 | possible | SIMD faster | 1.10x [1.07x-1.13x] | 30.786 | 27.405 | 5 |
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
| `t1_knapsack_12` | **0.11** (1 / 8) | 0.12 (2 / 8) | 0.18 (18) | 0.25 (35) | 0.008 | 513.24 | 578.65 |
| `t1_infeasible_mip` | **0.00** (0 / 0) | 0.00 (0 / 0) | 0.00 (0) | 0.00 (0) | 0.001 | 0.00 | 1.50 |
| `t1_mad_g2_i4` | **0.05** (1 / 0) | 0.05 (1 / 0) | 0.08 (1) | 0.60 (4) | 0.089 | 2400.00 | 2400.00 |
| `t1_mad_rand_g2_i4` | **0.46** (2 / 0) | 0.59 (12 / 0) | 0.59 (12) | 0.80 (109) | 0.107 | 4601.00 | 4257.00 |
| `t2_mkp_30` | **2.40** (5 / 9) | 3.24 (40 / 9) | 1.18 (51) | 1.09 (61) | 0.031 | 1917.24 | 1966.92 |
| `t2_mkp_50` | **5.13** (1 / 4) | 15.17 (2 / 4) | 5.91 (118) | 5.43 (111) | 0.045 | 2620.01 | 2648.37 |
| `t2_cflp_36` | **0.16** (1 / 2) | 0.25 (3 / 2) | 0.18 (7) | 0.19 (7) | 0.026 | 801.17 | 781.97 |
| `t2_cflp_49` | **0.36** (1 / 10) | 0.70 (4 / 10) | 0.36 (9) | 0.31 (9) | 0.039 | 909.02 | 827.30 |
| `t2_gap_45` | **0.87** (1 / 9) | 0.44 (1 / 9) | 1.87 (41) | 2.11 (60) | 0.029 | 195.18 | 178.04 |
| `t2_lotsizing_48` | **3.67** (2 / 37) | 7.19 (25 / 37) | 3.29 (162) | 3.88 (199) | 0.073 | 2245.81 | 2052.34 |
| `t2_binpack_44` | **1.00** (2 / 6) | 1.51 (5 / 6) | 9.21 (772) | 29.91 (1941) | 0.031 | 30.32 | 29.30 |
| `t2_setcover_50` | **0.15** (1 / 6) | 0.39 (2 / 6) | 0.71 (6) | 0.70 (6) | 0.035 | 58.10 | 56.84 |
| `t2_mad_g2_i8` | **0.14** (1 / 0) | 0.89 (8 / 0) | 0.77 (8) | 0.77 (9) | 0.114 | 2400.00 | 2400.00 |
| `t2_mad_g3_i9` | **0.13** (1 / 0) | 0.13 (2 / 0) | 0.13 (2) | 2.82 (13) | 0.253 | 4800.00 | 4800.00 |
| `t2_mad_g4_i12` | **0.33** (1 / 0) | 3.44 (22 / 0) | 3.18 (22) | 5.45 (23) | 0.376 | 8000.00 | 8000.00 |
| `t2_mad_rand_g2_i8` | **2.97** (43 / 0) | 3.32 (112 / 0) | 3.05 (112) | 3.86 (45) | 0.162 | 5975.00 | 5894.00 |
| `t2_mad_rand_g3_i9` | **18.16** (196 / 0) | 32.79 (188 / 0) | 32.73 (188) | 85.56 (682) | 0.283 | 7720.00 | 6060.00 |
| `t3_mkp_200` | **23.20** (250 / 14) | 109.21 (1135 / 16) | 227.30 (5000, `NodeLimit`) | 212.81 (5000, `NodeLimit`) | 0.128 | 12906.80 | 12955.46 |
| `t3_cflp_300` | **6.24** (1 / 28) | 19.32 (54 / 34) | 9.08 (116) | 9.30 (118) | 0.173 | 2187.30 | 2081.53 |
| `t3_lotsizing_504` | **80.49** (2 / 206) | 121.69 (376 / 206) | 250.08 (2796, `TimeLimit`) | 250.06 (2950, `TimeLimit`) | 0.715 | 13120.44 | 10518.99 |
| `t3_sched_1000` | **7.64** (31 / 55) | 27.48 (87 / 53) | 250.13 (1694, `TimeLimit`) | 250.10 (1724, `TimeLimit`) | 0.225 | 46818.28 | 46971.09 |
| `t3_mad_g5_i20` | **0.43** (1 / 0) | 3.11 (17 / 0) | 2.79 (17) | 0.51 (1) | 0.655 | 12000.00 | 12000.00 |
| `t3_mad_g6_i30` | **0.83** (1 / 0) | 8.79 (58 / 0) | 8.18 (58) | 13.98 (74) | 1.599 | 16800.00 | 16800.00 |
| `t3_mad_g10_i100` | **7.49** (2 / 0) | 22.20 (25 / 0) | 20.95 (25) | 250.13 (157, `TimeLimit`) | 2.579 | 88000.00 | 88000.00 |
| `t3_mad_g4_i1000` | **30.79** (1 / 0) | 33.35 (2 / 0) | 31.00 (2) | 250.03 (9, `TimeLimit`) | 56.973 | 208000.00 | 208000.00 |
<!-- END GENERATED:FULL_CHECKPOINT_TABLE -->

## 6. Linear Sum Assignment (`goblin/assign` vs. `scipy.optimize.linear_sum_assignment`)

The 22-family synthetic Linear Sum Assignment corpus (`testdata/assign_corpus/manifest.json`; 11 randomized trials per family for Tiers 1-2 and 5 for Tier 3, 200 instances in total) compares pure-Go `assign.LinearSumFlat` against SciPy's C++ `rectangular_lsap` extension in warm state on bit-identical `float64` cost matrices, timing `linear_sum_assignment` without post-solve NumPy array gather overhead.

### 6.1 Aggregate LSAP Tier Summary

<!-- BEGIN GENERATED:ASSIGN_TIER_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `SciPy Solve / goblin` GeoMean [Clustered 95% CI] | Pooled Trial `SciPy Solve / goblin` | Equal-Family `SciPy Total / goblin` | `goblin` Solve Trial (Med) Sum (ms) | SciPy Solve Trial (Med) Sum (ms) | Per-Instance `SciPy Solve / goblin` Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Micro/Small (`N <= 32`) | 6 (66) | **1.48x** [1.20x-1.82x] | 1.48x | 4.77x | 0.210 (0.0190) | 0.305 (0.0279) | 1.47x [0.99x-2.61x] |
| Tier 2: Medium / Target p90 (`64 <= N <= 256`) | 9 (99) | **2.98x** [1.86x-4.78x] | 2.98x | 2.98x | 9.045 (0.797) | 32.491 (2.923) | 2.58x [1.23x-15.79x] |
| Tier 3: Large Tail (`500 <= N <= 2000`) | 7 (35) | **2.82x** [1.82x-4.36x] | 2.82x | 3.58x | 224.801 (44.489) | 930.012 (188.055) | 2.50x [1.44x-6.13x] |
| Square families ($m = n$) | 16 (146) | **2.71x** [1.98x-3.72x] | 2.65x | 3.81x | 229.353 (44.472) | 952.086 (189.085) | 2.22x [0.99x-15.79x] |
| Rectangular families ($m \neq n$, wide and tall) | 6 (54) | **1.78x** [1.27x-2.49x] | 1.67x | 3.08x | 4.703 (0.832) | 10.723 (1.922) | 1.90x [1.03x-2.63x] |
| Degenerate / structured (ties, rank-1, geometric, sparse) | 7 (65) | **2.28x** [1.12x-4.62x] | 2.42x | 2.88x | 35.948 (6.456) | 64.072 (10.661) | 1.80x [0.99x-15.79x] |
| **All 22 synthetic LSAP families** | 22 (200) | **2.42x** [1.89x-3.10x] | 2.34x | 3.59x | 234.056 (45.305) | 962.809 (191.007) | 2.04x [0.99x-15.79x] |
<!-- END GENERATED:ASSIGN_TIER_SUMMARY_TABLE -->

### 6.2 Full 22-Family LSAP Pipeline Comparison

<!-- BEGIN GENERATED:ASSIGN_PIPELINE_TABLE -->
| Problem ID | Shape ($m \times n$) | Family | Paired `SciPy Solve / goblin` | GoSolve Med (ms) | SciPySolve Med (ms) | GoTotal Med (ms) | SciPyTotal Med (ms) | Go Solve Mean $\pm$ SD (ms) | SciPy Solve Mean $\pm$ SD (ms) | Trial 0 Obj | Parity |
| :--- | :---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `a1_canon_4x4` | $4 \times 4$ | `canonical` | **1.95x** | 0.0004 | 0.0009 | 0.0005 | 0.0111 | $0.0005 \pm 0.0001$ | $0.0009 \pm 0.0002$ | 275.00 | `OK` |
| `a1_unif_10x10` | $10 \times 10$ | `uniform` | **1.39x** | 0.0016 | 0.0022 | 0.0018 | 0.0099 | $0.0016 \pm 0.0004$ | $0.0022 \pm 0.0004$ | 18107.93 | `OK` |
| `a1_ties_20x20` | $20 \times 20$ | `integer_ties` | **1.67x** | 0.0036 | 0.0061 | 0.0056 | 0.0148 | $0.0036 \pm 0.0007$ | $0.0060 \pm 0.0016$ | 4.00 | `OK` |
| `a1_wide_16x32` | $16 \times 32$ | `wide` | **1.17x** | 0.0035 | 0.0039 | 0.0045 | 0.0143 | $0.0033 \pm 0.0006$ | $0.0039 \pm 0.0008$ | 5044.66 | `OK` |
| `a1_tall_32x16` | $32 \times 16$ | `tall` | **1.22x** | 0.0035 | 0.0043 | 0.0043 | 0.0147 | $0.0036 \pm 0.0007$ | $0.0044 \pm 0.0008$ | 2840.65 | `OK` |
| `a1_sparse_24x24` | $24 \times 24$ | `sparse` | **1.61x** | 0.0063 | 0.0105 | 0.0112 | 0.0319 | $0.0065 \pm 0.0017$ | $0.0103 \pm 0.0018$ | 2261.00 | `OK` |
| `a2_unif_64x64` | $64 \times 64$ | `uniform` | **2.63x** | 0.0279 | 0.0691 | 0.0341 | 0.0943 | $0.0261 \pm 0.0064$ | $0.0674 \pm 0.0098$ | 16825.55 | `OK` |
| `a2_unif_100x100` | $100 \times 100$ | `uniform` | **3.09x** | 0.0532 | 0.171 | 0.0777 | 0.221 | $0.0565 \pm 0.0109$ | $0.173 \pm 0.0237$ | 15794.03 | `OK` |
| `a2_ties_100x100` | $100 \times 100$ | `integer_ties` | **2.13x** | 0.0472 | 0.0918 | 0.0686 | 0.139 | $0.0445 \pm 0.0039$ | $0.0954 \pm 0.0150$ | 1.00 | `OK` |
| `a2_geom_100x100` | $100 \times 100$ | `geometric` | **1.60x** | 0.141 | 0.218 | 0.162 | 0.264 | $0.148 \pm 0.0460$ | $0.233 \pm 0.0440$ | 610058.93 | `OK` |
| `a2_rank1_100x100` | $100 \times 100$ | `rank1` | **12.69x** | 0.0575 | 0.678 | 0.0724 | 0.758 | $0.0548 \pm 0.0091$ | $0.686 \pm 0.0266$ | 20173201.47 | `OK` |
| `a2_wide_80x200` | $80 \times 200$ | `wide` | **2.02x** | 0.0352 | 0.0689 | 0.0628 | 0.142 | $0.0352 \pm 0.0024$ | $0.0712 \pm 0.0082$ | 3410.92 | `OK` |
| `a2_tall_200x80` | $200 \times 80$ | `tall` | **1.97x** | 0.0390 | 0.0777 | 0.0633 | 0.151 | $0.0405 \pm 0.0084$ | $0.0789 \pm 0.0068$ | 4329.48 | `OK` |
| `a2_max_128x128` | $128 \times 128$ | `maximize` | **3.46x** | 0.0813 | 0.281 | 0.104 | 0.359 | $0.0828 \pm 0.0109$ | $0.286 \pm 0.0320$ | 1233885.41 | `OK` |
| `a2_unif_256x256` | $256 \times 256$ | `uniform` | **3.83x** | 0.315 | 1.268 | 0.440 | 1.678 | $0.333 \pm 0.0632$ | $1.262 \pm 0.118$ | 14858.73 | `OK` |
| `a3_unif_500x500` | $500 \times 500$ | `uniform` | **4.09x** | 1.214 | 5.139 | 1.622 | 7.889 | $1.287 \pm 0.176$ | $5.233 \pm 0.393$ | 16720.22 | `OK` |
| `a3_ties_500x500` | $500 \times 500$ | `integer_ties` | **1.68x** | 0.878 | 1.452 | 1.440 | 4.357 | $0.868 \pm 0.0509$ | $1.461 \pm 0.0509$ | 0.00 | `OK` |
| `a3_geom_500x500` | $500 \times 500$ | `geometric` | **1.61x** | 5.322 | 8.205 | 5.946 | 9.983 | $5.754 \pm 2.132$ | $9.085 \pm 2.600$ | 1396753.69 | `OK` |
| `a3_wide_250x1000` | $250 \times 1000$ | `wide` | **2.44x** | 0.344 | 0.815 | 0.733 | 3.646 | $0.342 \pm 0.0274$ | $0.833 \pm 0.0615$ | 2515.07 | `OK` |
| `a3_tall_1000x250` | $1000 \times 250$ | `tall` | **2.31x** | 0.407 | 0.952 | 0.814 | 3.781 | $0.417 \pm 0.0170$ | $0.963 \pm 0.0309$ | 2394.37 | `OK` |
| `a3_unif_1000x1000` | $1000 \times 1000$ | `uniform` | **4.93x** | 5.868 | 27.589 | 7.397 | 36.770 | $5.700 \pm 0.362$ | $28.139 \pm 2.172$ | 16203.23 | `OK` |
| `a3_unif_2000x2000` | $2000 \times 2000$ | `uniform` | **4.60x** | 30.455 | 143.904 | 39.949 | 186.646 | $30.593 \pm 3.727$ | $140.289 \pm 9.809$ | 16450.52 | `OK` |
<!-- END GENERATED:ASSIGN_PIPELINE_TABLE -->

### 6.3 LSAP Scalar vs. `GOEXPERIMENT=simd` (`AllAbsLE64`, `MinReducedSkip64`, `InitReducedRow64`, and `Min2ReducedRow64`)

<!-- BEGIN GENERATED:ASSIGN_SIMD_SUMMARY -->
- **Negative controls** (`max(rows, cols) < 32` with no `>= 8x8` tall transpose and either fused square `Minimize` non-sparse path or `rows * cols < 32`, so no AVX2 kernel runs): 1 of 3 have a 95% interval excluding 1.
- **Instances where AVX2 kernels run** (`max(rows, cols) >= 32`, tall `rows > cols` with `>= 8x8`, or fallback `AllAbsLE64`/`ValidateAndNegate64` at `rows * cols >= 32`): 18 faster, 1 slower, 0 with no detectable effect, out of 19.
<!-- END GENERATED:ASSIGN_SIMD_SUMMARY -->

<!-- BEGIN GENERATED:ASSIGN_SIMD_TABLE -->
| Problem ID | Shape ($m \times n$) | `max(m, n)` | AVX2 kernels reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | :---: | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `a1_canon_4x4` | $4 \times 4$ | 4 | no (control) | identical source | 0.99x [0.94x-1.05x] | 0.0004 | 0.0004 | 11 |
| `a1_unif_10x10` | $10 \times 10$ | 10 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.08x [1.04x-1.12x] | 0.0016 | 0.0015 | 11 |
| `a1_ties_20x20` | $20 \times 20$ | 20 | no (control) | identical source | 1.00x [0.94x-1.06x] | 0.0036 | 0.0035 | 11 |
| `a1_wide_16x32` | $16 \times 32$ | 32 | possible | SIMD faster | 1.10x [1.08x-1.13x] | 0.0035 | 0.0032 | 11 |
| `a1_tall_32x16` | $32 \times 16$ | 32 | possible | SIMD faster | 1.15x [1.11x-1.19x] | 0.0035 | 0.0031 | 11 |
| `a1_sparse_24x24` | $24 \times 24$ | 24 | possible | SIMD slower | 0.97x [0.95x-0.99x] | 0.0063 | 0.0063 | 11 |
| `a2_unif_64x64` | $64 \times 64$ | 64 | possible | SIMD faster | 1.24x [1.18x-1.31x] | 0.0279 | 0.0228 | 11 |
| `a2_unif_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.36x [1.29x-1.45x] | 0.0532 | 0.0404 | 11 |
| `a2_ties_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.62x [1.56x-1.68x] | 0.0472 | 0.0283 | 11 |
| `a2_geom_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.76x [1.70x-1.83x] | 0.141 | 0.0791 | 11 |
| `a2_rank1_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.21x [1.17x-1.25x] | 0.0575 | 0.0471 | 11 |
| `a2_wide_80x200` | $80 \times 200$ | 200 | possible | SIMD faster | 1.34x [1.25x-1.44x] | 0.0352 | 0.0270 | 11 |
| `a2_tall_200x80` | $200 \times 80$ | 200 | possible | SIMD faster | 1.29x [1.25x-1.33x] | 0.0390 | 0.0298 | 11 |
| `a2_max_128x128` | $128 \times 128$ | 128 | possible | SIMD faster | 1.41x [1.34x-1.48x] | 0.0813 | 0.0572 | 11 |
| `a2_unif_256x256` | $256 \times 256$ | 256 | possible | SIMD faster | 1.64x [1.58x-1.69x] | 0.315 | 0.194 | 11 |
| `a3_unif_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 1.73x [1.67x-1.80x] | 1.214 | 0.687 | 5 |
| `a3_ties_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.47x [2.10x-2.91x] | 0.878 | 0.332 | 5 |
| `a3_geom_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.69x [2.56x-2.84x] | 5.322 | 1.854 | 5 |
| `a3_wide_250x1000` | $250 \times 1000$ | 1000 | possible | SIMD faster | 1.93x [1.71x-2.18x] | 0.344 | 0.166 | 5 |
| `a3_tall_1000x250` | $1000 \times 250$ | 1000 | possible | SIMD faster | 1.62x [1.56x-1.69x] | 0.407 | 0.247 | 5 |
| `a3_unif_1000x1000` | $1000 \times 1000$ | 1000 | possible | SIMD faster | 1.59x [1.47x-1.73x] | 5.868 | 3.481 | 5 |
| `a3_unif_2000x2000` | $2000 \times 2000$ | 2000 | possible | SIMD faster | 1.53x [1.46x-1.62x] | 30.455 | 20.082 | 5 |
<!-- END GENERATED:ASSIGN_SIMD_TABLE -->

## 7. Production Binary Footprint and Linker Dead-Code Elimination

Standalone `CGO_ENABLED=0` binaries compiled across the four canonical `goblin/assign` and `goblin` build profiles (`bench/results/goblin_binary_size.json`), verifying that unreferenced `WithCertified`, `WithVIPRTrace`, `encoding/json`, and (in `goblin/assign`) `math/big` symbols are eliminated by the Go linker:

<!-- BEGIN GENERATED:BINARY_SIZE_TABLE -->
| Profile | Default Raw / Stripped (KiB) | `GOEXPERIMENT=simd` Raw / Stripped (KiB) | Stripped Delta vs. Default | `goblin` Text (KiB) | `math/big` Syms | `encoding/json` Syms | `VIPR` Syms | `Certif` Syms |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `assign` default (`LinearSum` + `SolveInto`) | 2822.8 / **1768.2** | 2858.1 / **1832.2** | baseline | 118.7 | `0` | `0` | `0` | `0` |
| `assign` certified (`+ assign.WithCertified(true)`) | 2942.9 / **1844.2** | 2980.7 / **1916.2** | +76.0 KiB (+4.3%) | 177.2 | `0` | `0` | `0` | `17` |
| `goblin` default (`Model.Solve`, `DefaultOptions`) | 5928.5 / **3784.2** | 5811.6 / **3804.2** | baseline | 1174.0 | `130` | `0` | `0` | `0` |
| `goblin` certified + VIPR (`+ WithCertified + WithVIPRTrace`) | 7481.9 / **4828.2** | 7328.6 / **4848.2** | +1044.0 KiB (+27.6%) | 1790.2 | `159` | `0` | `236` | `22` |
<!-- END GENERATED:BINARY_SIZE_TABLE -->

## 8. Combinatorial Group-Item Allocation (Automatic `Model.Solve` Dispatch vs. Pure Branch-and-Cut)

The 13-family combinatorial MAD corpus (`testdata/mad_corpus/manifest.json`; 131 randomized trials across the `pmad_base_g10_i2` base instance with exact Trial-0 optimum `24137`, 8 PMAD families across $G \in \{6, 10, 20\}$, $I \in \{4..12\}$, and $\lambda \in \{0.25, 1.0\}$, plus 4 random-weight controls) evaluates default `Model.Solve` (automatic algebraic MAD detection routed to `internal/mad`, alongside internal `StrategyDP` and `StrategyBruteForce` breakdowns when DFS states are at most `250,000`) against 250 ms-capped pure Branch-and-Cut (`WithCombinatorialSearch(false)` on `BackendGo`, in-process `BackendCBC`, and Python `PuLP + CBC` subprocess execution) with `1e-9` combinatorial parity and `[BestBound, Incumbent]` containment.

### 8.1 Aggregate Combinatorial MAD Summary

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Auto Trial (Med) Sum (ms) | DP Trial (Med) Sum (ms) | DFS Trial (Med) Sum (ms) | MILP Go Trial (Med) Sum (ms) [Opt] | In-Process CBC Trial (Med) Sum (ms) [Opt] | Python PuLP+CBC Trial (Med) Sum (ms) [Opt] | Equal-Family `MILP Go / Auto` [95% CI] | Equal-Family `CBC / Auto` [95% CI] | Equal-Family `Python / Auto` [95% CI] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| PMAD base (`G = 10, I = 2`) | 1 (11) | 0.357 (0.0317) | 0.102 (0.0091) | 1.003 (0.0910) | 912.4 (16.2) [8/11] | 720.5 (65.1) [11/11] | 1602.5 (179.3) [11/11] | **861.8x** | **1831.2x** | **3707.9x** |
| PMAD small & medium (`I <= 10`) | 6 (66) | 97.878 (8.870) | 96.142 (8.763) | 390.713 (35.299) [2/6] | 15652.2 (1500.6) [9/66] | 12711.2 (1165.4) [28/66] | 15963.0 (1449.8) [23/66] | **428.1x** [79.1x-2317.1x] | **308.0x** [83.0x-1142.7x] | **432.7x** [90.2x-2075.6x] |
| PMAD large (`I = 12`) | 2 (10) | 303.285 (60.538) | 301.690 (60.020) | skip (>250k) | 2502.3 (500.3) [0/10] | 2542.5 (507.8) [0/10] | 2757.4 (550.6) [0/10] | **8.8x** [0.1x-944.9x] | **9.0x** [0.1x-845.1x] | **9.7x** [0.1x-679.9x] |
| Random-weight MAD controls (`I <= 12`) | 4 (44) | 4.897 (0.445) | 4.173 (0.377) | 292.648 (26.372) | 2206.9 (258.2) [39/44] | 3885.0 (373.0) [35/44] | 5021.3 (508.7) [34/44] | **124.9x** [23.4x-667.4x] | **621.4x** [289.3x-1334.8x] | **1212.5x** [526.4x-2792.9x] |
| **All 13 combinatorial MAD families** | 13 (131) | 406.417 (69.886) | 402.107 (69.169) | 684.364 (61.762) [7/13] | 21273.8 (2275.2) [56/131] | 19859.2 (2111.4) [74/131] | 25344.2 (2688.3) [68/131] | **170.2x** [54.8x-528.5x] | **254.4x** [86.2x-750.5x] | **390.8x** [114.2x-1338.0x] |
<!-- END GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->

### 8.2 Full 13-Family Combinatorial MAD Pipeline Comparison

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
| Problem ID | $G \times I \times T$ | $\lambda$ | Auto Strategy | Auto Med (ms) | DP Med (ms) | DFS Med (ms) | MILP Go 250 ms | In-Process CBC 250 ms | Python PuLP+CBC 250 ms | Trial 0 Obj | Parity |
| :--- | :---: | ---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `pmad_base_g10_i2` | $10 \times 2 \times 6$ | 1.00 | `DP` | 0.0317 | 0.0091 | 0.0910 | 16.16 (8/11 opt) | 65.12 (`Optimal`) | 179.27 (`Optimal`) | 24137.0 | `OK` |
| `pmad_g6_i6_lam025` | $6 \times 6 \times 6$ | 0.25 | `DP` | 0.112 | 0.0869 | 26.639 | 250.03 (5/11 opt) | 101.05 (`Optimal`) | 174.86 (`Optimal`) | 13259.5 | `OK` |
| `pmad_g6_i10_lam10` | $6 \times 10 \times 6$ | 1.00 | `DP` | 2.824 | 2.876 | skip (>250k) | 250.06 (`TimeLimit`) | 251.58 (1/11 opt) | 273.85 (`TimeLimit`) | 14018.0 | `OK` |
| `pmad_g6_i12_lam025` | $6 \times 12 \times 6$ | 0.25 | `DP` | 19.517 | 19.211 | skip (>250k) | 250.05 (`TimeLimit`) | 251.20 (`TimeLimit`) | 266.11 (`TimeLimit`) | 9787.0 | `OK` |
| `pmad_g10_i4_lam025` | $10 \times 4 \times 6$ | 0.25 | `DP` | 0.0649 | 0.0330 | 8.660 | 250.05 (4/11 opt) | 53.93 (`Optimal`) | 149.30 (`Optimal`) | 23954.0 | `OK` |
| `pmad_g10_i8_lam10` | $10 \times 8 \times 6$ | 1.00 | `DP` | 0.756 | 0.724 | skip (>250k) | 250.11 (`TimeLimit`) | 252.75 (3/11 opt) | 281.96 (`TimeLimit`) | 21928.0 | `OK` |
| `pmad_g10_i10_lam025` | $10 \times 10 \times 6$ | 0.25 | `DP` | 4.815 | 4.785 | skip (>250k) | 250.14 (`TimeLimit`) | 252.27 (1/11 opt) | 282.96 (1/11 opt) | 22570.0 | `OK` |
| `pmad_g20_i6_lam10` | $20 \times 6 \times 6$ | 1.00 | `DP` | 0.300 | 0.258 | skip (>250k) | 250.19 (`TimeLimit`) | 253.81 (1/11 opt) | 286.87 (`TimeLimit`) | 43530.0 | `OK` |
| `pmad_g20_i12_lam10` | $20 \times 12 \times 6$ | 1.00 | `DP` | 41.021 | 40.809 | skip (>250k) | 250.29 (`TimeLimit`) | 256.65 (`TimeLimit`) | 284.47 (`TimeLimit`) | 38256.0 | `OK` |
| `mad_comb_rand_g2_i4` | $2 \times 4 \times 6$ | 0.00 | `BruteForce` | 0.0138 | 0.0035 | 0.0022 | 0.52 (`Optimal`) | 10.48 (`Optimal`) | 34.31 (`Optimal`) | 4601.0 | `OK` |
| `mad_comb_rand_g2_i8` | $2 \times 8 \times 6$ | 0.00 | `BruteForce` | 0.0365 | 0.0311 | 0.0186 | 3.02 (`Optimal`) | 12.20 (`Optimal`) | 45.33 (`Optimal`) | 5975.0 | `OK` |
| `mad_comb_rand_g3_i9` | $3 \times 9 \times 6$ | 0.00 | `DP` | 0.0645 | 0.0431 | 0.248 | 17.32 (`Optimal`) | 99.01 (`Optimal`) | 165.57 (`Optimal`) | 7720.0 | `OK` |
| `mad_comb_rand_g4_i12` | $4 \times 12 \times 6$ | 0.00 | `DP` | 0.331 | 0.299 | 26.104 | 237.31 (6/11 opt) | 251.30 (2/11 opt) | 263.45 (1/11 opt) | 7905.0 | `OK` |
<!-- END GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
