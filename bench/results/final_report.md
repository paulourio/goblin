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
- **Unified telemetry source**: fingerprint `2d4227e68968c867` (working tree on top of commit `5fcbede7bbf3d302e6fb2ef10035fd3164a49d38`), Go toolchains default `go1.27.3-X:nodwarf5` and SIMD `go1.27.3-X:simd`, Linux kernel `6.18.64-gentoo-r1-x86_64`; the documentation gate rejects any telemetry file whose commit, fingerprint, toolchain SIMD mode, or kernel differs.
- **CPU affinity**: goblin `4`; Python + CBC `4`; Python + SciPy `4`.
- **Python MILP reference**: PuLP `4.2.0`, `CBC devel (git:c1c171ec)` (`cbc`, SHA-256 `0be2af228dd0056d`, `ratioGap=1e-6`, `allowableGap=1e-6`).
- **Python LSAP reference**: SciPy `1.18.1` (`scipy.optimize.linear_sum_assignment`, C++ `rectangular_lsap`), NumPy `2.5.4`.
- **CBC subprocess spawn floor**: 7.14 ms median on a 1-variable MILP and 6.27 ms median on a 1-variable LP (measured separately for provenance; summary tables report unadjusted wall times and paired ratios without floor subtraction).
- **goblin `WithCBC()` backend**: COIN-OR CBC/CLP `devel` (commit `c1c171ec`, vendored in `third_party/Cbc` and built with `-O3 -DNDEBUG`), linked in-process through `cgo` when built with `-tags cbc` (`gb.WithCBC()`). Both Python `PuLP + CBC` and in-process `BackendCBC` run the same `c1c171ec` solver stack at matching `1e-6` relative and absolute MIP gap tolerances; untouched default settings map `MaxCutPasses` to `passC = 30` on `BackendCBC`, neither backend caps nodes by default, and both honor explicit `WithMaxNodes` and `WithMaxCutPasses` overrides.
<!-- END GENERATED:PROVENANCE -->

## 2. Aggregate Workload Tier Summary

Tier 1 micro-models are dominated by Python subprocess spawn overhead, and the planted-gap MAD family is constructed so that root heuristics close the gap without branching; the bold row isolates solver-dominated Tier 2 and Tier 3 non-planted MILPs across paired trial instances.

<!-- BEGIN GENERATED:TIER_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `Py / Go` GeoMean [Clustered 95% CI] | Pooled Trial `Py / Go` | Equal-Family `Go / CBC` | `Go` Trial (Med) Sum (ms) | `CBC` Trial (Med) Sum (ms) | `Py` Trial (Med) Sum (ms) | Per-Instance `Py / Go` Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Canonical micro-models (`N <= 26`, spawn-dominated) | 10 (110) | **334.21x** [150.97x-739.84x] | 334.21x | 0.06x | 9.9 (0.8) | 148.2 (14.0) | 1175.4 (109.9) | 555.31x [29.38x-1218.61x] |
| Tier 2: Target p90 MILPs (`30 <= N <= 84`) | 13 (143) | **19.53x** [11.84x-32.19x] | 19.53x | 0.19x | 569.1 (36.7) | 1697.9 (152.8) | 4589.3 (439.4) | 25.07x [1.30x-160.48x] |
| Tier 3: Large tail MILPs (`145 <= N <= 4036`) | 8 (40) | **9.58x** [4.37x-21.00x] | 9.58x | 0.29x | 938.8 (176.6) | 2492.4 (505.9) | 6559.2 (1114.3) | 9.64x [1.06x-71.51x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **12.47x** [7.21x-21.57x] | 13.81x | 0.23x | 1178.1 (165.9) | 2875.8 (376.0) | 7198.5 (1027.8) | 12.56x [1.30x-160.48x] |
| Tier 3 non-MAD MILPs | 4 (20) | **7.17x** [1.08x-47.81x] | 7.17x | 0.32x | 618.7 (130.1) | 1237.9 (228.3) | 2991.6 (623.1) | 5.27x [1.39x-71.51x] |
| Planted-gap MAD family (zero root LP gap by design) | 8 (64) | **25.56x** [11.95x-54.65x] | 33.12x | 0.19x | 331.0 (47.5) | 1326.9 (283.8) | 4056.5 (535.5) | 33.97x [1.06x-164.69x] |
| Random-weight MAD (negative controls) | 3 (33) | **16.74x** [0.74x-380.98x] | 16.74x | 0.20x | 335.9 (21.7) | 949.6 (96.0) | 2415.0 (258.9) | 15.16x [1.30x-123.17x] |
| All non-planted families (Tiers 1-3) | 23 (229) | **47.72x** [20.35x-111.91x] | 58.21x | 0.13x | 1186.8 (166.7) | 3011.6 (388.9) | 8267.4 (1128.1) | 45.20x [1.30x-1218.61x] |
| All 31 synthetic corpus families | 31 (293) | **40.62x** [21.25x-77.63x] | 51.46x | 0.14x | 1517.8 (214.1) | 4338.5 (672.6) | 12323.8 (1663.6) | 38.69x [1.06x-1218.61x] |
<!-- END GENERATED:TIER_SUMMARY_TABLE -->

### 2.1 Pure-Go vs. In-Process C++ CBC Aggregate Summary

Comparing `BackendGo` directly against in-process `BackendCBC` removes Python MPS formatting and subprocess spawn overhead across the same five workload subsets:

<!-- BEGIN GENERATED:CBC_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `BackendCBC / BackendGo` Total [Clustered 95% CI] | Equal-Family `BackendCBC / BackendGo` Solve [Clustered 95% CI] | `BackendGo` Trial (Med) Sum (ms) | `BackendCBC` Trial (Med) Sum (ms) | Per-Instance `CBC / Go` Total Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Micro-models (`N <= 26`) | 10 (110) | **17.00x** [7.67x-37.68x] | **38.05x** [12.54x-115.42x] | 9.9 (0.8) | 148.2 (14.0) | 12.28x [1.82x-129.45x] |
| Tier 2: Medium MILPs (`30 <= N <= 84`) | 13 (143) | **5.28x** [3.86x-7.21x] | **5.95x** [4.10x-8.64x] | 569.1 (36.7) | 1697.9 (152.8) | 5.50x [0.48x-40.79x] |
| Tier 3: Large MILPs (`145 <= N <= 4036`) | 8 (40) | **3.46x** [1.94x-6.19x] | **3.88x** [2.05x-7.34x] | 938.8 (176.6) | 2492.4 (505.9) | 3.62x [0.38x-12.11x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **4.38x** [2.94x-6.53x] | **4.63x** [2.99x-7.18x] | 1178.1 (165.9) | 2875.8 (376.0) | 4.83x [0.48x-40.79x] |
| All 31 synthetic families | 31 (293) | **6.90x** [4.77x-10.00x] | **9.69x** [5.80x-16.20x] | 1517.8 (214.1) | 4338.5 (672.6) | 6.60x [0.38x-129.45x] |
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
| `t1_std_lp` | 3 | 3 | **860.3x** [576.3x-1046.6x] | 0.01 | 7.50 | 0.00 | 7.43 | 0.004 | 0.069 | `OK` |
| `t1_std_lp_max` | 3 | 3 | **932.3x** [653.9x-1218.6x] | 0.01 | 7.20 | 0.00 | 7.14 | 0.004 | 0.067 | `OK` |
| `t1_std_mip` | 3 | 3 | **822.4x** [507.4x-1111.7x] | 0.01 | 7.69 | 0.00 | 7.63 | 0.004 | 0.059 | `OK` |
| `t1_mip_float_obj` | 3 | 3 | **1004.7x** [689.2x-1156.6x] | 0.01 | 8.36 | 0.00 | 8.29 | 0.004 | 0.072 | `OK` |
| `t1_whiskas` | 6 | 5 | **542.9x** [257.8x-711.4x] | 0.01 | 7.78 | 0.01 | 7.67 | 0.006 | 0.101 | `OK` |
| `t1_furniture` | 2 | 3 | **231.7x** [77.7x-474.6x] | 0.03 | 8.09 | 0.02 | 8.04 | 0.006 | 0.055 | `OK` |
| `t1_knapsack_12` | 12 | 3 | **66.6x** [29.4x-158.7x] | 0.15 | 8.86 | 0.14 | 8.77 | 0.018 | 0.087 | `OK` |
| `t1_infeasible_mip` | 2 | 1 | **474.7x** [211.4x-1061.7x] | 0.01 | 6.32 | 0.00 | 6.28 | 0.009 | 0.043 | `OK` |
| `t1_mad_g2_i4` | 26 | 34 | **93.8x** [52.7x-164.7x] | 0.10 | 9.64 | 0.06 | 9.44 | 0.034 | 0.219 | `OK` |
| `t1_mad_rand_g2_i4` | 26 | 34 | **70.4x** [48.3x-123.2x] | 0.51 | 38.44 | 0.48 | 38.12 | 0.028 | 0.247 | `OK` |
| `t2_mkp_30` | 30 | 6 | **9.6x** [4.3x-14.4x] | 2.50 | 29.44 | 2.48 | 29.27 | 0.025 | 0.179 | `OK` |
| `t2_mkp_50` | 50 | 8 | **5.2x** [2.4x-27.6x] | 5.29 | 19.35 | 5.26 | 19.07 | 0.034 | 0.266 | `OK` |
| `t2_cflp_36` | 36 | 11 | **55.6x** [22.6x-160.5x] | 0.18 | 10.50 | 0.16 | 10.29 | 0.019 | 0.184 | `OK` |
| `t2_cflp_49` | 49 | 13 | **30.7x** [18.7x-76.5x] | 0.41 | 11.28 | 0.36 | 11.05 | 0.045 | 0.219 | `OK` |
| `t2_gap_45` | 45 | 13 | **18.8x** [4.3x-69.9x] | 0.93 | 15.75 | 0.90 | 15.41 | 0.024 | 0.223 | `OK` |
| `t2_lotsizing_48` | 48 | 32 | **11.7x** [5.0x-31.0x] | 4.11 | 69.31 | 4.06 | 69.06 | 0.032 | 0.251 | `OK` |
| `t2_binpack_44` | 44 | 14 | **14.5x** [6.1x-26.1x] | 1.03 | 15.83 | 1.00 | 15.61 | 0.025 | 0.221 | `OK` |
| `t2_setcover_50` | 50 | 20 | **46.2x** [7.2x-123.2x] | 0.28 | 12.79 | 0.17 | 12.44 | 0.055 | 0.337 | `OK` |
| `t2_mad_g2_i8` | 34 | 38 | **61.5x** [48.3x-78.3x] | 0.17 | 11.27 | 0.14 | 10.94 | 0.035 | 0.316 | `OK` |
| `t2_mad_g3_i9` | 54 | 54 | **36.3x** [27.7x-43.7x] | 0.28 | 10.67 | 0.16 | 10.24 | 0.100 | 0.424 | `OK` |
| `t2_mad_g4_i12` | 84 | 72 | **32.4x** [30.1x-34.9x] | 0.40 | 12.72 | 0.32 | 12.06 | 0.081 | 0.642 | `OK` |
| `t2_mad_rand_g2_i8` | 34 | 38 | **9.8x** [3.5x-26.1x] | 3.32 | 49.28 | 3.28 | 48.97 | 0.043 | 0.315 | `OK` |
| `t2_mad_rand_g3_i9` | 54 | 54 | **6.8x** [1.3x-28.4x] | 17.83 | 171.22 | 17.75 | 170.77 | 0.072 | 0.454 | `OK` |
| `t3_mkp_200` | 200 | 8 | **4.4x** [3.2x-5.3x] | 23.31 | 117.51 | 23.22 | 116.91 | 0.085 | 0.635 | `OK` |
| `t3_cflp_300` | 300 | 34 | **33.7x** [8.6x-71.5x] | 6.97 | 264.62 | 6.75 | 263.66 | 0.103 | 0.973 | `OK` |
| `t3_lotsizing_504` | 504 | 336 | **2.0x** [1.4x-2.9x] | 91.84 | 159.89 | 91.43 | 157.99 | 0.350 | 1.886 | `OK` |
| `t3_sched_1000` | 1000 | 100 | **8.8x** [3.9x-15.0x] | 7.95 | 81.07 | 7.65 | 78.16 | 0.332 | 2.778 | `OK` |
| `t3_mad_g5_i20` | 145 | 95 | **25.4x** [18.8x-34.8x] | 0.84 | 19.79 | 0.53 | 18.55 | 0.296 | 1.100 | `OK` |
| `t3_mad_g6_i30` | 234 | 120 | **17.6x** [9.4x-24.8x] | 1.09 | 20.25 | 0.85 | 18.38 | 0.384 | 1.851 | `OK` |
| `t3_mad_g10_i100` | 1090 | 250 | **5.9x** [1.1x-12.9x] | 8.43 | 63.41 | 7.52 | 55.69 | 1.072 | 8.568 | `OK` |
| `t3_mad_g4_i1000` | 4036 | 1060 | **10.2x** [4.4x-24.1x] | 36.15 | 387.75 | 31.01 | 350.06 | 5.261 | 36.297 | `OK` |
<!-- END GENERATED:FULL_PIPELINE_TABLE -->

## 4. Scalar vs. `GOEXPERIMENT=simd` Build

Ratios are geometric means of per-trial `scalar / SIMD` solve times over the same instances, with 95% t-intervals on the log ratios. "Reachable" is a necessary condition only: the AVX2 `Dot64`/`Axpy64`/`Scale64` paths need a slice of length at least 32, which requires `n + m >= 32`.

<!-- BEGIN GENERATED:SIMD_SUMMARY -->
- **Negative controls** (`n + m < 32`, no AVX2 kernel can run): 5 of 8 have a 95% interval excluding 1. Observed shifts on these micro-models reflect binary code layout and run-to-run variance under `GOEXPERIMENT=simd`, not vector execution.
- **Instances where AVX2 can run**: 11 faster, 1 slower, 11 with no detectable effect, out of 23.
<!-- END GENERATED:SIMD_SUMMARY -->

<!-- BEGIN GENERATED:SIMD_EFFECT_TABLE -->
| Problem ID | `n + m` | AVX2 `Dot64`/`Axpy64` reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `t1_std_lp` | 6 | no (control) | identical source | 0.92x [0.79x-1.07x] | 0.004 | 0.005 | 11 |
| `t1_std_lp_max` | 6 | no (control) | identical source | 0.86x [0.73x-1.01x] | 0.003 | 0.004 | 11 |
| `t1_std_mip` | 6 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.86x [0.78x-0.94x] | 0.005 | 0.005 | 11 |
| `t1_mip_float_obj` | 6 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.03x [1.02x-1.04x] | 0.004 | 0.004 | 11 |
| `t1_whiskas` | 11 | no (control) | identical source | 1.07x [1.00x-1.16x] | 0.006 | 0.005 | 11 |
| `t1_furniture` | 5 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.19x [1.03x-1.37x] | 0.019 | 0.016 | 11 |
| `t1_knapsack_12` | 15 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.31x [1.22x-1.40x] | 0.138 | 0.105 | 11 |
| `t1_infeasible_mip` | 3 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.44x [1.36x-1.53x] | 0.000 | 0.000 | 11 |
| `t1_mad_g2_i4` | 60 | possible | SIMD faster | 1.32x [1.04x-1.67x] | 0.062 | 0.045 | 11 |
| `t1_mad_rand_g2_i4` | 60 | possible | no detectable effect | 1.04x [1.00x-1.07x] | 0.483 | 0.464 | 11 |
| `t2_mkp_30` | 36 | possible | no detectable effect | 1.04x [0.96x-1.12x] | 2.480 | 2.415 | 11 |
| `t2_mkp_50` | 58 | possible | SIMD faster | 1.03x [1.00x-1.06x] | 5.257 | 5.143 | 11 |
| `t2_cflp_36` | 47 | possible | SIMD faster | 1.02x [1.00x-1.04x] | 0.160 | 0.165 | 11 |
| `t2_cflp_49` | 62 | possible | SIMD faster | 1.15x [1.09x-1.21x] | 0.361 | 0.316 | 11 |
| `t2_gap_45` | 58 | possible | SIMD faster | 1.10x [1.02x-1.18x] | 0.900 | 0.860 | 11 |
| `t2_lotsizing_48` | 80 | possible | no detectable effect | 1.02x [0.94x-1.10x] | 4.062 | 3.599 | 11 |
| `t2_binpack_44` | 58 | possible | no detectable effect | 0.97x [0.92x-1.02x] | 1.003 | 1.041 | 11 |
| `t2_setcover_50` | 70 | possible | SIMD faster | 1.08x [1.04x-1.11x] | 0.166 | 0.149 | 11 |
| `t2_mad_g2_i8` | 72 | possible | SIMD slower | 0.87x [0.76x-0.99x] | 0.140 | 0.164 | 11 |
| `t2_mad_g3_i9` | 108 | possible | SIMD faster | 1.30x [1.18x-1.42x] | 0.165 | 0.124 | 11 |
| `t2_mad_g4_i12` | 156 | possible | no detectable effect | 0.95x [0.90x-1.01x] | 0.316 | 0.337 | 11 |
| `t2_mad_rand_g2_i8` | 72 | possible | SIMD faster | 1.09x [1.00x-1.19x] | 3.279 | 3.080 | 11 |
| `t2_mad_rand_g3_i9` | 108 | possible | SIMD faster | 1.05x [1.02x-1.09x] | 17.753 | 17.310 | 11 |
| `t3_mkp_200` | 208 | possible | SIMD faster | 1.06x [1.01x-1.12x] | 23.224 | 21.722 | 5 |
| `t3_cflp_300` | 334 | possible | no detectable effect | 1.07x [0.95x-1.20x] | 6.754 | 6.307 | 5 |
| `t3_lotsizing_504` | 840 | possible | no detectable effect | 1.23x [0.94x-1.62x] | 91.427 | 78.771 | 5 |
| `t3_sched_1000` | 1100 | possible | no detectable effect | 1.00x [0.97x-1.03x] | 7.650 | 7.617 | 5 |
| `t3_mad_g5_i20` | 240 | possible | no detectable effect | 1.07x [0.94x-1.22x] | 0.525 | 0.477 | 5 |
| `t3_mad_g6_i30` | 354 | possible | no detectable effect | 0.97x [0.80x-1.18x] | 0.846 | 0.860 | 5 |
| `t3_mad_g10_i100` | 1340 | possible | no detectable effect | 0.99x [0.86x-1.14x] | 7.517 | 7.755 | 5 |
| `t3_mad_g4_i1000` | 5096 | possible | SIMD faster | 1.06x [1.02x-1.11x] | 31.011 | 27.953 | 5 |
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
| `t1_whiskas` | **0.01** (1 / 0) | 0.01 (1 / 0) | 0.01 (1) | 0.01 (1) | 0.004 | 0.52 | 0.52 |
| `t1_furniture` | **0.02** (1 / 0) | 0.01 (1 / 0) | 0.02 (1) | 0.01 (1) | 0.003 | 1075.00 | 1075.00 |
| `t1_knapsack_12` | **0.14** (1 / 8) | 0.15 (2 / 8) | 0.19 (18) | 0.30 (35) | 0.010 | 513.24 | 578.65 |
| `t1_infeasible_mip` | **0.00** (0 / 0) | 0.00 (0 / 0) | 0.00 (0) | 0.00 (0) | 0.002 | 0.00 | 1.50 |
| `t1_mad_g2_i4` | **0.06** (1 / 0) | 0.05 (1 / 0) | 0.05 (1) | 0.56 (4) | 0.085 | 2400.00 | 2400.00 |
| `t1_mad_rand_g2_i4` | **0.48** (2 / 0) | 0.62 (12 / 0) | 0.59 (12) | 0.89 (109) | 0.111 | 4601.00 | 4257.00 |
| `t2_mkp_30` | **2.48** (5 / 9) | 3.35 (40 / 9) | 1.27 (51) | 1.15 (61) | 0.029 | 1917.24 | 1966.92 |
| `t2_mkp_50` | **5.26** (1 / 4) | 15.82 (2 / 4) | 6.04 (118) | 5.53 (111) | 0.047 | 2620.01 | 2648.37 |
| `t2_cflp_36` | **0.16** (1 / 2) | 0.26 (3 / 2) | 0.19 (7) | 0.20 (7) | 0.028 | 801.17 | 781.97 |
| `t2_cflp_49` | **0.36** (1 / 10) | 0.71 (4 / 10) | 0.34 (9) | 0.33 (9) | 0.039 | 909.02 | 827.30 |
| `t2_gap_45` | **0.90** (1 / 9) | 0.47 (1 / 9) | 1.89 (41) | 2.21 (60) | 0.031 | 195.18 | 178.04 |
| `t2_lotsizing_48` | **4.06** (2 / 37) | 7.31 (25 / 37) | 3.86 (162) | 4.09 (199) | 0.062 | 2245.81 | 2052.34 |
| `t2_binpack_44` | **1.00** (2 / 6) | 1.57 (5 / 6) | 9.38 (772) | 45.14 (1941) | 0.029 | 30.32 | 29.30 |
| `t2_setcover_50` | **0.17** (1 / 6) | 0.36 (2 / 6) | 0.70 (6) | 0.73 (6) | 0.035 | 58.10 | 56.84 |
| `t2_mad_g2_i8` | **0.14** (1 / 0) | 0.92 (8 / 0) | 0.81 (8) | 0.81 (9) | 0.111 | 2400.00 | 2400.00 |
| `t2_mad_g3_i9` | **0.16** (1 / 0) | 0.13 (2 / 0) | 0.14 (2) | 3.30 (13) | 0.275 | 4800.00 | 4800.00 |
| `t2_mad_g4_i12` | **0.32** (1 / 0) | 3.93 (22 / 0) | 3.58 (22) | 5.80 (23) | 0.370 | 8000.00 | 8000.00 |
| `t2_mad_rand_g2_i8` | **3.28** (43 / 0) | 4.27 (112 / 0) | 3.18 (112) | 4.00 (45) | 0.159 | 5975.00 | 5894.00 |
| `t2_mad_rand_g3_i9` | **17.75** (196 / 0) | 34.49 (188 / 0) | 34.75 (188) | 86.44 (682) | 0.291 | 7720.00 | 6060.00 |
| `t3_mkp_200` | **23.22** (250 / 14) | 111.32 (1135 / 16) | 250.06 (3495, `TimeLimit`) | 218.20 (5000, `NodeLimit`) | 0.131 | 12906.80 | 12955.46 |
| `t3_cflp_300` | **6.75** (1 / 28) | 20.61 (54 / 34) | 9.39 (116) | 9.95 (118) | 0.185 | 2187.30 | 2081.53 |
| `t3_lotsizing_504` | **91.43** (2 / 206) | 118.24 (376 / 206) | 250.02 (2823, `TimeLimit`) | 250.07 (2772, `TimeLimit`) | 0.783 | 13120.44 | 10518.99 |
| `t3_sched_1000` | **7.65** (31 / 55) | 27.90 (87 / 53) | 250.11 (1702, `TimeLimit`) | 250.12 (1687, `TimeLimit`) | 0.238 | 46818.28 | 46971.09 |
| `t3_mad_g5_i20` | **0.53** (1 / 0) | 3.25 (17 / 0) | 2.87 (17) | 0.52 (1) | 0.658 | 12000.00 | 12000.00 |
| `t3_mad_g6_i30` | **0.85** (1 / 0) | 9.33 (58 / 0) | 8.44 (58) | 15.08 (74) | 1.663 | 16800.00 | 16800.00 |
| `t3_mad_g10_i100` | **7.52** (2 / 0) | 24.39 (25 / 0) | 20.06 (25) | 250.18 (154, `TimeLimit`) | 2.663 | 88000.00 | 88000.00 |
| `t3_mad_g4_i1000` | **31.01** (1 / 0) | 33.03 (2 / 0) | 31.47 (2) | 250.09 (9, `TimeLimit`) | 58.664 | 208000.00 | 208000.00 |
<!-- END GENERATED:FULL_CHECKPOINT_TABLE -->

## 6. Linear Sum Assignment (`goblin/assign` vs. `scipy.optimize.linear_sum_assignment`)

The 22-family synthetic Linear Sum Assignment corpus (`testdata/assign_corpus/manifest.json`; 11 randomized trials per family for Tiers 1-2 and 5 for Tier 3, 200 instances in total) compares pure-Go `assign.LinearSumFlat` against SciPy's C++ `rectangular_lsap` extension in warm state on bit-identical `float64` cost matrices, timing `linear_sum_assignment` without post-solve NumPy array gather overhead.

### 6.1 Aggregate LSAP Tier Summary

<!-- BEGIN GENERATED:ASSIGN_TIER_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `SciPy Solve / goblin` GeoMean [Clustered 95% CI] | Pooled Trial `SciPy Solve / goblin` | Equal-Family `SciPy Total / goblin` | `goblin` Solve Trial (Med) Sum (ms) | SciPy Solve Trial (Med) Sum (ms) | Per-Instance `SciPy Solve / goblin` Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Micro/Small (`N <= 32`) | 6 (66) | **1.42x** [1.20x-1.68x] | 1.42x | 4.34x | 0.214 (0.0191) | 0.308 (0.0281) | 1.47x [0.41x-2.61x] |
| Tier 2: Medium / Target p90 (`64 <= N <= 256`) | 9 (99) | **2.95x** [1.84x-4.72x] | 2.95x | 2.99x | 9.254 (0.805) | 32.348 (2.922) | 2.51x [1.06x-15.33x] |
| Tier 3: Large Tail (`500 <= N <= 2000`) | 7 (35) | **2.83x** [1.85x-4.33x] | 2.83x | 3.64x | 224.626 (44.563) | 930.550 (183.682) | 2.52x [1.46x-6.15x] |
| Square families ($m = n$) | 16 (146) | **2.68x** [1.95x-3.68x] | 2.61x | 3.78x | 229.357 (44.540) | 952.475 (184.704) | 2.18x [0.41x-15.33x] |
| Rectangular families ($m \neq n$, wide and tall) | 6 (54) | **1.75x** [1.24x-2.46x] | 1.63x | 2.92x | 4.737 (0.847) | 10.731 (1.929) | 1.89x [1.01x-2.64x] |
| Degenerate / structured (ties, rank-1, geometric, sparse) | 7 (65) | **2.30x** [1.15x-4.60x] | 2.43x | 2.85x | 35.614 (6.271) | 64.529 (10.955) | 1.80x [1.09x-15.33x] |
| **All 22 synthetic LSAP families** | 22 (200) | **2.38x** [1.86x-3.06x] | 2.30x | 3.52x | 234.094 (45.387) | 963.206 (186.632) | 2.04x [0.41x-15.33x] |
<!-- END GENERATED:ASSIGN_TIER_SUMMARY_TABLE -->

### 6.2 Full 22-Family LSAP Pipeline Comparison

<!-- BEGIN GENERATED:ASSIGN_PIPELINE_TABLE -->
| Problem ID | Shape ($m \times n$) | Family | Paired `SciPy Solve / goblin` | GoSolve Med (ms) | SciPySolve Med (ms) | GoTotal Med (ms) | SciPyTotal Med (ms) | Go Solve Mean $\pm$ SD (ms) | SciPy Solve Mean $\pm$ SD (ms) | Trial 0 Obj | Parity |
| :--- | :---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `a1_canon_4x4` | $4 \times 4$ | `canonical` | **1.48x** | 0.0005 | 0.0009 | 0.0006 | 0.0117 | $0.0008 \pm 0.0008$ | $0.0009 \pm 0.0002$ | 275.00 | `OK` |
| `a1_unif_10x10` | $10 \times 10$ | `uniform` | **1.42x** | 0.0016 | 0.0023 | 0.0019 | 0.0103 | $0.0016 \pm 0.0004$ | $0.0023 \pm 0.0005$ | 18107.93 | `OK` |
| `a1_ties_20x20` | $20 \times 20$ | `integer_ties` | **1.69x** | 0.0036 | 0.0060 | 0.0052 | 0.0149 | $0.0035 \pm 0.0007$ | $0.0060 \pm 0.0016$ | 4.00 | `OK` |
| `a1_wide_16x32` | $16 \times 32$ | `wide` | **1.14x** | 0.0036 | 0.0037 | 0.0054 | 0.0139 | $0.0034 \pm 0.0006$ | $0.0038 \pm 0.0008$ | 5044.66 | `OK` |
| `a1_tall_32x16` | $32 \times 16$ | `tall` | **1.22x** | 0.0035 | 0.0042 | 0.0053 | 0.0153 | $0.0037 \pm 0.0008$ | $0.0044 \pm 0.0008$ | 2840.65 | `OK` |
| `a1_sparse_24x24` | $24 \times 24$ | `sparse` | **1.66x** | 0.0064 | 0.0109 | 0.0103 | 0.0319 | $0.0064 \pm 0.0016$ | $0.0106 \pm 0.0019$ | 2261.00 | `OK` |
| `a2_unif_64x64` | $64 \times 64$ | `uniform` | **2.70x** | 0.0281 | 0.0704 | 0.0342 | 0.0958 | $0.0261 \pm 0.0064$ | $0.0691 \pm 0.0104$ | 16825.55 | `OK` |
| `a2_unif_100x100` | $100 \times 100$ | `uniform` | **3.23x** | 0.0522 | 0.173 | 0.0707 | 0.222 | $0.0544 \pm 0.0117$ | $0.175 \pm 0.0264$ | 15794.03 | `OK` |
| `a2_ties_100x100` | $100 \times 100$ | `integer_ties` | **2.12x** | 0.0472 | 0.0981 | 0.0692 | 0.146 | $0.0455 \pm 0.0034$ | $0.0969 \pm 0.0129$ | 1.00 | `OK` |
| `a2_geom_100x100` | $100 \times 100$ | `geometric` | **1.62x** | 0.140 | 0.217 | 0.148 | 0.254 | $0.147 \pm 0.0457$ | $0.232 \pm 0.0451$ | 610058.93 | `OK` |
| `a2_rank1_100x100` | $100 \times 100$ | `rank1` | **12.41x** | 0.0599 | 0.683 | 0.0764 | 0.758 | $0.0560 \pm 0.0079$ | $0.689 \pm 0.0279$ | 20173201.47 | `OK` |
| `a2_wide_80x200` | $80 \times 200$ | `wide` | **1.95x** | 0.0351 | 0.0676 | 0.0616 | 0.142 | $0.0366 \pm 0.0085$ | $0.0704 \pm 0.0080$ | 3410.92 | `OK` |
| `a2_tall_200x80` | $200 \times 80$ | `tall` | **1.85x** | 0.0401 | 0.0770 | 0.0645 | 0.150 | $0.0433 \pm 0.0099$ | $0.0787 \pm 0.0069$ | 4329.48 | `OK` |
| `a2_max_128x128` | $128 \times 128$ | `maximize` | **3.47x** | 0.0797 | 0.279 | 0.103 | 0.356 | $0.0807 \pm 0.0089$ | $0.280 \pm 0.0307$ | 1233885.41 | `OK` |
| `a2_unif_256x256` | $256 \times 256$ | `uniform` | **3.62x** | 0.322 | 1.257 | 0.422 | 1.668 | $0.352 \pm 0.0824$ | $1.250 \pm 0.122$ | 14858.73 | `OK` |
| `a3_unif_500x500` | $500 \times 500$ | `uniform` | **3.95x** | 1.229 | 5.088 | 1.639 | 7.776 | $1.332 \pm 0.226$ | $5.223 \pm 0.388$ | 16720.22 | `OK` |
| `a3_ties_500x500` | $500 \times 500$ | `integer_ties` | **1.74x** | 0.864 | 1.478 | 1.433 | 4.135 | $0.847 \pm 0.0378$ | $1.470 \pm 0.0580$ | 0.00 | `OK` |
| `a3_geom_500x500` | $500 \times 500$ | `geometric` | **1.64x** | 5.151 | 8.463 | 5.366 | 9.509 | $5.708 \pm 2.126$ | $9.160 \pm 2.667$ | 1396753.69 | `OK` |
| `a3_wide_250x1000` | $250 \times 1000$ | `wide` | **2.48x** | 0.345 | 0.830 | 0.726 | 3.838 | $0.341 \pm 0.0315$ | $0.844 \pm 0.0498$ | 2515.07 | `OK` |
| `a3_tall_1000x250` | $1000 \times 250$ | `tall` | **2.31x** | 0.420 | 0.946 | 0.803 | 3.819 | $0.415 \pm 0.0216$ | $0.956 \pm 0.0317$ | 2394.37 | `OK` |
| `a3_unif_1000x1000` | $1000 \times 1000$ | `uniform` | **4.95x** | 5.806 | 27.586 | 7.478 | 36.405 | $5.731 \pm 0.410$ | $28.359 \pm 2.113$ | 16203.23 | `OK` |
| `a3_unif_2000x2000` | $2000 \times 2000$ | `uniform` | **4.62x** | 30.749 | 139.291 | 38.597 | 183.312 | $30.552 \pm 4.716$ | $140.098 \pm 10.122$ | 16450.52 | `OK` |
<!-- END GENERATED:ASSIGN_PIPELINE_TABLE -->

### 6.3 LSAP Scalar vs. `GOEXPERIMENT=simd` (`AllAbsLE64`, `MinReducedSkip64`, `InitReducedRow64`, and `Min2ReducedRow64`)

<!-- BEGIN GENERATED:ASSIGN_SIMD_SUMMARY -->
- **Negative controls** (`max(rows, cols) < 32` with no `>= 8x8` tall transpose and either fused square `Minimize` non-sparse path or `rows * cols < 32`, so no AVX2 kernel runs): 1 of 3 have a 95% interval excluding 1.
- **Instances where AVX2 kernels run** (`max(rows, cols) >= 32`, tall `rows > cols` with `>= 8x8`, or fallback `AllAbsLE64`/`ValidateAndNegate64` at `rows * cols >= 32`): 18 faster, 1 slower, 0 with no detectable effect, out of 19.
<!-- END GENERATED:ASSIGN_SIMD_SUMMARY -->

<!-- BEGIN GENERATED:ASSIGN_SIMD_TABLE -->
| Problem ID | Shape ($m \times n$) | `max(m, n)` | AVX2 kernels reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | :---: | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `a1_canon_4x4` | $4 \times 4$ | 4 | no (control) | identical source | 1.25x [0.80x-1.95x] | 0.0005 | 0.0005 | 11 |
| `a1_unif_10x10` | $10 \times 10$ | 10 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.06x [1.03x-1.10x] | 0.0016 | 0.0015 | 11 |
| `a1_ties_20x20` | $20 \times 20$ | 20 | no (control) | identical source | 0.94x [0.85x-1.03x] | 0.0036 | 0.0036 | 11 |
| `a1_wide_16x32` | $16 \times 32$ | 32 | possible | SIMD faster | 1.11x [1.08x-1.14x] | 0.0036 | 0.0031 | 11 |
| `a1_tall_32x16` | $32 \times 16$ | 32 | possible | SIMD faster | 1.11x [1.06x-1.16x] | 0.0035 | 0.0032 | 11 |
| `a1_sparse_24x24` | $24 \times 24$ | 24 | possible | SIMD slower | 0.91x [0.85x-0.98x] | 0.0064 | 0.0071 | 11 |
| `a2_unif_64x64` | $64 \times 64$ | 64 | possible | SIMD faster | 1.23x [1.19x-1.27x] | 0.0281 | 0.0232 | 11 |
| `a2_unif_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.29x [1.20x-1.39x] | 0.0522 | 0.0428 | 11 |
| `a2_ties_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.46x [1.18x-1.82x] | 0.0472 | 0.0303 | 11 |
| `a2_geom_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.53x [1.21x-1.94x] | 0.140 | 0.0861 | 11 |
| `a2_rank1_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.21x [1.17x-1.26x] | 0.0599 | 0.0482 | 11 |
| `a2_wide_80x200` | $80 \times 200$ | 200 | possible | SIMD faster | 1.31x [1.15x-1.49x] | 0.0351 | 0.0279 | 11 |
| `a2_tall_200x80` | $200 \times 80$ | 200 | possible | SIMD faster | 1.35x [1.15x-1.57x] | 0.0401 | 0.0305 | 11 |
| `a2_max_128x128` | $128 \times 128$ | 128 | possible | SIMD faster | 1.33x [1.20x-1.48x] | 0.0797 | 0.0592 | 11 |
| `a2_unif_256x256` | $256 \times 256$ | 256 | possible | SIMD faster | 1.63x [1.43x-1.85x] | 0.322 | 0.200 | 11 |
| `a3_unif_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 1.84x [1.66x-2.04x] | 1.229 | 0.724 | 5 |
| `a3_ties_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.34x [2.14x-2.56x] | 0.864 | 0.356 | 5 |
| `a3_geom_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.64x [2.48x-2.81x] | 5.151 | 1.876 | 5 |
| `a3_wide_250x1000` | $250 \times 1000$ | 1000 | possible | SIMD faster | 1.54x [1.14x-2.09x] | 0.345 | 0.217 | 5 |
| `a3_tall_1000x250` | $1000 \times 250$ | 1000 | possible | SIMD faster | 1.55x [1.47x-1.63x] | 0.420 | 0.263 | 5 |
| `a3_unif_1000x1000` | $1000 \times 1000$ | 1000 | possible | SIMD faster | 1.57x [1.47x-1.67x] | 5.806 | 3.701 | 5 |
| `a3_unif_2000x2000` | $2000 \times 2000$ | 2000 | possible | SIMD faster | 1.49x [1.42x-1.55x] | 30.749 | 20.847 | 5 |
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
| PMAD base (`G = 10, I = 2`) | 1 (11) | 0.362 (0.0334) | 0.105 (0.0092) | 1.006 (0.0893) | 910.8 (16.3) [8/11] | 725.0 (66.1) [11/11] | 1605.3 (179.5) [11/11] | **838.6x** | **1816.9x** | **3650.4x** |
| PMAD small & medium (`I <= 10`) | 6 (66) | 100.229 (8.970) | 97.900 (8.763) | 412.734 (36.920) [2/6] | 15765.8 (1500.6) [9/66] | 12893.9 (1180.8) [26/66] | 16031.7 (1469.5) [23/66] | **421.6x** [76.2x-2333.1x] | **307.5x** [81.2x-1165.1x] | **424.1x** [87.4x-2057.8x] |
| PMAD large (`I = 12`) | 2 (10) | 304.046 (60.587) | 303.652 (60.569) | skip (>250k) | 2502.5 (500.5) [0/10] | 2540.1 (507.9) [0/10] | 2767.4 (552.0) [0/10] | **8.8x** [0.1x-1056.0x] | **9.0x** [0.1x-948.3x] | **9.8x** [0.1x-757.0x] |
| Random-weight MAD controls (`I <= 12`) | 4 (44) | 4.942 (0.450) | 4.225 (0.382) | 308.542 (26.817) | 2241.3 (259.9) [39/44] | 3881.9 (371.6) [35/44] | 5081.1 (513.2) [34/44] | **124.4x** [22.7x-682.5x] | **610.9x** [293.9x-1270.0x] | **1206.9x** [546.3x-2666.1x] |
| **All 13 combinatorial MAD families** | 13 (131) | 409.579 (70.041) | 405.883 (69.723) | 722.281 (63.826) [7/13] | 21420.4 (2277.2) [56/131] | 20040.9 (2126.4) [72/131] | 25485.4 (2714.1) [68/131] | **168.4x** [54.1x-524.5x] | **252.7x** [85.6x-746.1x] | **386.4x** [113.0x-1321.3x] |
<!-- END GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->

### 8.2 Full 13-Family Combinatorial MAD Pipeline Comparison

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
| Problem ID | $G \times I \times T$ | $\lambda$ | Auto Strategy | Auto Med (ms) | DP Med (ms) | DFS Med (ms) | MILP Go 250 ms | In-Process CBC 250 ms | Python PuLP+CBC 250 ms | Trial 0 Obj | Parity |
| :--- | :---: | ---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `pmad_base_g10_i2` | $10 \times 2 \times 6$ | 1.00 | `DP` | 0.0334 | 0.0092 | 0.0893 | 16.26 (8/11 opt) | 66.06 (`Optimal`) | 179.46 (`Optimal`) | 24137.0 | `OK` |
| `pmad_g6_i6_lam025` | $6 \times 6 \times 6$ | 0.25 | `DP` | 0.112 | 0.0893 | 28.076 | 250.06 (5/11 opt) | 114.73 (`Optimal`) | 178.29 (`Optimal`) | 13259.5 | `OK` |
| `pmad_g6_i10_lam10` | $6 \times 10 \times 6$ | 1.00 | `DP` | 2.852 | 2.863 | skip (>250k) | 250.09 (`TimeLimit`) | 251.99 (1/11 opt) | 274.89 (`TimeLimit`) | 14018.0 | `OK` |
| `pmad_g6_i12_lam025` | $6 \times 12 \times 6$ | 0.25 | `DP` | 19.344 | 19.072 | skip (>250k) | 250.08 (`TimeLimit`) | 251.31 (`TimeLimit`) | 266.54 (`TimeLimit`) | 9787.0 | `OK` |
| `pmad_g10_i4_lam025` | $10 \times 4 \times 6$ | 0.25 | `DP` | 0.0647 | 0.0334 | 8.844 | 250.03 (4/11 opt) | 55.29 (`Optimal`) | 163.72 (`Optimal`) | 23954.0 | `OK` |
| `pmad_g10_i8_lam10` | $10 \times 8 \times 6$ | 1.00 | `DP` | 0.766 | 0.730 | skip (>250k) | 250.11 (`TimeLimit`) | 252.87 (1/11 opt) | 282.07 (`TimeLimit`) | 21928.0 | `OK` |
| `pmad_g10_i10_lam025` | $10 \times 10 \times 6$ | 0.25 | `DP` | 4.858 | 4.787 | skip (>250k) | 250.15 (`TimeLimit`) | 252.07 (1/11 opt) | 284.17 (1/11 opt) | 22570.0 | `OK` |
| `pmad_g20_i6_lam10` | $20 \times 6 \times 6$ | 1.00 | `DP` | 0.317 | 0.260 | skip (>250k) | 250.15 (`TimeLimit`) | 253.86 (1/11 opt) | 286.41 (`TimeLimit`) | 43530.0 | `OK` |
| `pmad_g20_i12_lam10` | $20 \times 12 \times 6$ | 1.00 | `DP` | 41.243 | 41.496 | skip (>250k) | 250.39 (`TimeLimit`) | 256.62 (`TimeLimit`) | 285.42 (`TimeLimit`) | 38256.0 | `OK` |
| `mad_comb_rand_g2_i4` | $2 \times 4 \times 6$ | 0.00 | `BruteForce` | 0.0150 | 0.0038 | 0.0022 | 0.50 (`Optimal`) | 10.53 (`Optimal`) | 34.96 (`Optimal`) | 4601.0 | `OK` |
| `mad_comb_rand_g2_i8` | $2 \times 8 \times 6$ | 0.00 | `BruteForce` | 0.0359 | 0.0305 | 0.0189 | 3.13 (`Optimal`) | 12.10 (`Optimal`) | 46.28 (`Optimal`) | 5975.0 | `OK` |
| `mad_comb_rand_g3_i9` | $3 \times 9 \times 6$ | 0.00 | `DP` | 0.0656 | 0.0436 | 0.252 | 17.41 (`Optimal`) | 98.00 (`Optimal`) | 167.37 (`Optimal`) | 7720.0 | `OK` |
| `mad_comb_rand_g4_i12` | $4 \times 12 \times 6$ | 0.00 | `DP` | 0.333 | 0.304 | 26.544 | 238.86 (6/11 opt) | 250.96 (2/11 opt) | 264.56 (1/11 opt) | 7905.0 | `OK` |
<!-- END GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
