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
- **Unified telemetry source**: fingerprint `79ae59bb44c115ef` (working tree on top of commit `0fceeee95dd96ee9e920c5b4681bd630dd840a32`), Go toolchains default `go1.27.3-X:nodwarf5` and SIMD `go1.27.3-X:simd`, Linux kernel `6.18.64-gentoo-r1-x86_64`; the documentation gate rejects any telemetry file whose commit, fingerprint, toolchain SIMD mode, or kernel differs.
- **CPU affinity**: goblin `4`; Python + CBC `4`; Python + SciPy `4`.
- **Python MILP reference**: PuLP `4.2.0`, `CBC devel (git:c1c171ec)` (`cbc`, SHA-256 `0be2af228dd0056d`, `ratioGap=1e-6`, `allowableGap=1e-6`).
- **Python LSAP reference**: SciPy `1.18.1` (`scipy.optimize.linear_sum_assignment`, C++ `rectangular_lsap`), NumPy `2.5.4`.
- **CBC subprocess spawn floor**: 7.97 ms median on a 1-variable MILP and 7.72 ms median on a 1-variable LP (measured separately for provenance; summary tables report unadjusted wall times and paired ratios without floor subtraction).
- **goblin `WithCBC()` backend**: COIN-OR CBC/CLP `devel` (commit `c1c171ec`, vendored in `third_party/Cbc` and built with `-O3 -DNDEBUG`), linked in-process through `cgo` when built with `-tags cbc` (`gb.WithCBC()`). Both Python `PuLP + CBC` and in-process `BackendCBC` run the same `c1c171ec` solver stack at matching `1e-6` relative and absolute MIP gap tolerances; untouched default settings map `MaxCutPasses` to `passC = 30` on `BackendCBC`, neither backend caps nodes by default, and both honor explicit `WithMaxNodes` and `WithMaxCutPasses` overrides.
<!-- END GENERATED:PROVENANCE -->

## 2. Aggregate Workload Tier Summary

Tier 1 micro-models are dominated by Python subprocess spawn overhead, and the planted-gap MAD family is constructed so that root heuristics close the gap without branching; the bold row isolates solver-dominated Tier 2 and Tier 3 non-planted MILPs across paired trial instances.

<!-- BEGIN GENERATED:TIER_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `Py / Go` GeoMean [Clustered 95% CI] | Pooled Trial `Py / Go` | Equal-Family `Go / CBC` | `Go` Trial (Med) Sum (ms) | `CBC` Trial (Med) Sum (ms) | `Py` Trial (Med) Sum (ms) | Per-Instance `Py / Go` Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Canonical micro-models (`N <= 26`, spawn-dominated) | 10 (110) | **435.86x** [191.86x-990.18x] | 435.86x | 0.05x | 8.7 (0.7) | 149.0 (14.0) | 1199.5 (112.4) | 610.36x [41.92x-3069.80x] |
| Tier 2: Target p90 MILPs (`30 <= N <= 84`) | 13 (143) | **20.38x** [12.10x-34.31x] | 20.38x | 0.17x | 551.5 (35.9) | 1743.4 (155.1) | 4521.7 (438.9) | 24.54x [1.33x-173.21x] |
| Tier 3: Large tail MILPs (`145 <= N <= 4036`) | 8 (40) | **9.87x** [4.58x-21.26x] | 9.87x | 0.26x | 889.7 (167.9) | 2544.2 (515.5) | 6358.1 (1092.2) | 9.36x [1.09x-63.89x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **12.93x** [7.46x-22.41x] | 14.36x | 0.21x | 1117.1 (154.9) | 2949.6 (383.5) | 6998.2 (1013.5) | 13.40x [1.33x-173.21x] |
| Tier 3 non-MAD MILPs | 4 (20) | **7.34x** [1.29x-41.91x] | 7.34x | 0.30x | 575.1 (119.9) | 1267.5 (233.5) | 2858.5 (608.6) | 5.41x [1.46x-63.89x] |
| Planted-gap MAD family (zero root LP gap by design) | 8 (64) | **27.64x** [11.90x-64.18x] | 36.39x | 0.17x | 325.0 (48.9) | 1350.3 (288.2) | 3999.1 (528.6) | 39.81x [1.09x-171.73x] |
| Random-weight MAD (negative controls) | 3 (33) | **16.53x** [0.76x-361.26x] | 16.53x | 0.19x | 322.9 (21.4) | 963.5 (95.9) | 2320.3 (256.1) | 15.31x [1.33x-117.26x] |
| All non-planted families (Tiers 1-3) | 23 (229) | **53.94x** [21.96x-132.51x] | 66.48x | 0.11x | 1124.9 (155.6) | 3086.2 (396.3) | 8080.3 (1115.0) | 51.99x [1.33x-3069.80x] |
| All 31 synthetic corpus families | 31 (293) | **45.39x** [22.87x-90.10x] | 58.28x | 0.13x | 1449.9 (204.5) | 4436.5 (684.5) | 12079.4 (1643.6) | 44.44x [1.09x-3069.80x] |
<!-- END GENERATED:TIER_SUMMARY_TABLE -->

### 2.1 Pure-Go vs. In-Process C++ CBC Aggregate Summary

Comparing `BackendGo` directly against in-process `BackendCBC` removes Python MPS formatting and subprocess spawn overhead across the same five workload subsets:

<!-- BEGIN GENERATED:CBC_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `BackendCBC / BackendGo` Total [Clustered 95% CI] | Equal-Family `BackendCBC / BackendGo` Solve [Clustered 95% CI] | `BackendGo` Trial (Med) Sum (ms) | `BackendCBC` Trial (Med) Sum (ms) | Per-Instance `CBC / Go` Total Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Micro-models (`N <= 26`) | 10 (110) | **20.94x** [8.54x-51.33x] | **40.24x** [12.78x-126.72x] | 8.7 (0.7) | 149.0 (14.0) | 16.95x [2.07x-136.81x] |
| Tier 2: Medium MILPs (`30 <= N <= 84`) | 13 (143) | **5.78x** [4.11x-8.15x] | **6.44x** [4.35x-9.51x] | 551.5 (35.9) | 1743.4 (155.1) | 5.82x [0.54x-46.14x] |
| Tier 3: Large MILPs (`145 <= N <= 4036`) | 8 (40) | **3.80x** [2.11x-6.83x] | **4.17x** [2.25x-7.75x] | 889.7 (167.9) | 2544.2 (515.5) | 3.65x [0.39x-13.19x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **4.81x** [3.20x-7.23x] | **5.04x** [3.25x-7.83x] | 1117.1 (154.9) | 2949.6 (383.5) | 5.29x [0.54x-46.14x] |
| All 31 synthetic families | 31 (293) | **7.86x** [5.24x-11.78x] | **10.40x** [6.19x-17.46x] | 1449.9 (204.5) | 4436.5 (684.5) | 7.41x [0.39x-136.81x] |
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
| `t1_std_lp` | 3 | 3 | **752.6x** [524.1x-948.1x] | 0.01 | 7.58 | 0.00 | 7.50 | 0.005 | 0.073 | `OK` |
| `t1_std_lp_max` | 3 | 3 | **708.4x** [407.0x-1079.0x] | 0.01 | 7.15 | 0.00 | 7.08 | 0.005 | 0.068 | `OK` |
| `t1_std_mip` | 3 | 3 | **723.5x** [504.5x-1141.0x] | 0.01 | 8.69 | 0.01 | 8.62 | 0.006 | 0.072 | `OK` |
| `t1_mip_float_obj` | 3 | 3 | **1067.4x** [470.7x-1336.5x] | 0.01 | 8.94 | 0.00 | 8.87 | 0.003 | 0.080 | `OK` |
| `t1_whiskas` | 6 | 5 | **658.7x** [472.2x-847.6x] | 0.01 | 7.35 | 0.01 | 7.25 | 0.005 | 0.099 | `OK` |
| `t1_furniture` | 2 | 3 | **341.6x** [92.8x-1227.2x] | 0.02 | 9.12 | 0.02 | 9.05 | 0.004 | 0.068 | `OK` |
| `t1_knapsack_12` | 12 | 3 | **110.2x** [52.0x-319.3x] | 0.11 | 10.28 | 0.10 | 10.07 | 0.008 | 0.103 | `OK` |
| `t1_infeasible_mip` | 2 | 1 | **2670.0x** [2033.4x-3069.8x] | 0.00 | 7.22 | 0.00 | 7.16 | 0.002 | 0.063 | `OK` |
| `t1_mad_g2_i4` | 26 | 34 | **132.9x** [73.9x-171.7x] | 0.08 | 10.91 | 0.05 | 10.67 | 0.027 | 0.238 | `OK` |
| `t1_mad_rand_g2_i4` | 26 | 34 | **68.4x** [41.9x-117.3x] | 0.49 | 35.21 | 0.46 | 34.95 | 0.027 | 0.243 | `OK` |
| `t2_mkp_30` | 30 | 6 | **9.8x** [4.9x-14.5x] | 2.49 | 29.28 | 2.47 | 29.10 | 0.026 | 0.178 | `OK` |
| `t2_mkp_50` | 50 | 8 | **5.2x** [2.6x-32.1x] | 5.32 | 18.53 | 5.29 | 18.27 | 0.031 | 0.264 | `OK` |
| `t2_cflp_36` | 36 | 11 | **56.1x** [24.4x-173.2x] | 0.18 | 10.36 | 0.16 | 10.18 | 0.020 | 0.184 | `OK` |
| `t2_cflp_49` | 49 | 13 | **37.3x** [21.4x-102.0x] | 0.36 | 11.74 | 0.34 | 11.52 | 0.023 | 0.225 | `OK` |
| `t2_gap_45` | 45 | 13 | **20.8x** [4.8x-61.1x] | 0.89 | 15.58 | 0.87 | 15.36 | 0.021 | 0.215 | `OK` |
| `t2_lotsizing_48` | 48 | 32 | **12.1x** [5.1x-32.2x] | 3.61 | 71.03 | 3.59 | 70.78 | 0.029 | 0.252 | `OK` |
| `t2_binpack_44` | 44 | 14 | **13.5x** [4.4x-26.4x] | 1.02 | 15.08 | 1.00 | 14.87 | 0.022 | 0.212 | `OK` |
| `t2_setcover_50` | 50 | 20 | **53.3x** [6.6x-132.3x] | 0.19 | 12.39 | 0.15 | 12.07 | 0.038 | 0.322 | `OK` |
| `t2_mad_g2_i8` | 34 | 38 | **53.1x** [36.4x-77.8x] | 0.22 | 10.63 | 0.15 | 10.32 | 0.037 | 0.309 | `OK` |
| `t2_mad_g3_i9` | 54 | 54 | **54.8x** [44.4x-68.8x] | 0.18 | 10.85 | 0.13 | 10.42 | 0.049 | 0.426 | `OK` |
| `t2_mad_g4_i12` | 84 | 72 | **28.4x** [23.3x-34.1x] | 0.49 | 12.58 | 0.34 | 11.96 | 0.122 | 0.640 | `OK` |
| `t2_mad_rand_g2_i8` | 34 | 38 | **9.7x** [3.3x-27.3x] | 3.32 | 48.54 | 3.20 | 48.24 | 0.041 | 0.311 | `OK` |
| `t2_mad_rand_g3_i9` | 54 | 54 | **6.8x** [1.3x-29.1x] | 17.59 | 172.34 | 17.52 | 171.90 | 0.068 | 0.445 | `OK` |
| `t3_mkp_200` | 200 | 8 | **4.3x** [3.1x-5.6x] | 24.21 | 118.29 | 24.13 | 117.63 | 0.085 | 0.641 | `OK` |
| `t3_cflp_300` | 300 | 34 | **31.4x** [7.6x-63.9x] | 6.38 | 249.78 | 6.27 | 248.85 | 0.125 | 0.923 | `OK` |
| `t3_lotsizing_504` | 504 | 336 | **2.5x** [1.5x-4.4x] | 81.19 | 158.03 | 80.86 | 156.16 | 0.253 | 1.873 | `OK` |
| `t3_sched_1000` | 1000 | 100 | **8.6x** [4.0x-15.0x] | 8.17 | 82.51 | 7.86 | 79.57 | 0.329 | 2.779 | `OK` |
| `t3_mad_g5_i20` | 145 | 95 | **32.6x** [25.5x-36.7x] | 0.57 | 19.07 | 0.44 | 17.92 | 0.125 | 1.034 | `OK` |
| `t3_mad_g6_i30` | 234 | 120 | **16.0x** [9.0x-24.9x] | 1.14 | 19.61 | 0.83 | 17.70 | 0.266 | 1.763 | `OK` |
| `t3_mad_g10_i100` | 1090 | 250 | **5.8x** [1.1x-14.6x] | 8.64 | 62.88 | 7.57 | 54.77 | 1.143 | 8.342 | `OK` |
| `t3_mad_g4_i1000` | 4036 | 1060 | **10.3x** [4.5x-24.4x] | 37.57 | 382.05 | 31.55 | 346.32 | 4.237 | 36.158 | `OK` |
<!-- END GENERATED:FULL_PIPELINE_TABLE -->

## 4. Scalar vs. `GOEXPERIMENT=simd` Build

Ratios are geometric means of per-trial `scalar / SIMD` solve times over the same instances, with 95% t-intervals on the log ratios. "Reachable" is a necessary condition only: the AVX2 `Dot64`/`Axpy64`/`Scale64` paths need a slice of length at least 32, which requires `n + m >= 32`.

<!-- BEGIN GENERATED:SIMD_SUMMARY -->
- **Negative controls** (`n + m < 32`, no AVX2 kernel can run): 4 of 8 have a 95% interval excluding 1. Observed shifts on these micro-models reflect binary code layout and run-to-run variance under `GOEXPERIMENT=simd`, not vector execution.
- **Instances where AVX2 can run**: 2 faster, 3 slower, 18 with no detectable effect, out of 23.
<!-- END GENERATED:SIMD_SUMMARY -->

<!-- BEGIN GENERATED:SIMD_EFFECT_TABLE -->
| Problem ID | `n + m` | AVX2 `Dot64`/`Axpy64` reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `t1_std_lp` | 6 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.17x [1.04x-1.31x] | 0.004 | 0.003 | 11 |
| `t1_std_lp_max` | 6 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.25x [1.07x-1.45x] | 0.004 | 0.003 | 11 |
| `t1_std_mip` | 6 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.14x [1.06x-1.23x] | 0.005 | 0.005 | 11 |
| `t1_mip_float_obj` | 6 | no (control) | identical source | 1.14x [0.88x-1.47x] | 0.004 | 0.004 | 11 |
| `t1_whiskas` | 11 | no (control) | identical source | 0.94x [0.88x-1.01x] | 0.005 | 0.005 | 11 |
| `t1_furniture` | 5 | no (control) | identical source | 0.99x [0.97x-1.01x] | 0.016 | 0.017 | 11 |
| `t1_knapsack_12` | 15 | no (control) | identical source | 0.99x [0.98x-1.00x] | 0.101 | 0.104 | 11 |
| `t1_infeasible_mip` | 3 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.94x [0.91x-0.99x] | 0.000 | 0.000 | 11 |
| `t1_mad_g2_i4` | 60 | possible | no detectable effect | 0.94x [0.89x-1.00x] | 0.047 | 0.047 | 11 |
| `t1_mad_rand_g2_i4` | 60 | possible | SIMD slower | 0.84x [0.81x-0.87x] | 0.465 | 0.520 | 11 |
| `t2_mkp_30` | 36 | possible | SIMD faster | 1.06x [1.01x-1.12x] | 2.471 | 2.399 | 11 |
| `t2_mkp_50` | 58 | possible | no detectable effect | 0.99x [0.93x-1.04x] | 5.291 | 5.162 | 11 |
| `t2_cflp_36` | 47 | possible | SIMD slower | 0.88x [0.86x-0.90x] | 0.164 | 0.179 | 11 |
| `t2_cflp_49` | 62 | possible | no detectable effect | 0.97x [0.86x-1.09x] | 0.336 | 0.335 | 11 |
| `t2_gap_45` | 58 | possible | no detectable effect | 0.96x [0.91x-1.01x] | 0.869 | 0.899 | 11 |
| `t2_lotsizing_48` | 80 | possible | no detectable effect | 1.01x [0.96x-1.06x] | 3.585 | 3.612 | 11 |
| `t2_binpack_44` | 58 | possible | no detectable effect | 1.05x [0.96x-1.15x] | 1.003 | 1.004 | 11 |
| `t2_setcover_50` | 70 | possible | SIMD slower | 0.96x [0.93x-1.00x] | 0.146 | 0.163 | 11 |
| `t2_mad_g2_i8` | 72 | possible | no detectable effect | 0.92x [0.79x-1.08x] | 0.153 | 0.164 | 11 |
| `t2_mad_g3_i9` | 108 | possible | no detectable effect | 1.01x [0.98x-1.04x] | 0.131 | 0.125 | 11 |
| `t2_mad_g4_i12` | 156 | possible | no detectable effect | 0.97x [0.89x-1.06x] | 0.340 | 0.351 | 11 |
| `t2_mad_rand_g2_i8` | 72 | possible | no detectable effect | 0.99x [0.96x-1.03x] | 3.205 | 3.136 | 11 |
| `t2_mad_rand_g3_i9` | 108 | possible | no detectable effect | 1.02x [0.99x-1.04x] | 17.523 | 17.350 | 11 |
| `t3_mkp_200` | 208 | possible | SIMD faster | 1.05x [1.01x-1.09x] | 24.127 | 22.101 | 5 |
| `t3_cflp_300` | 334 | possible | no detectable effect | 1.00x [0.90x-1.12x] | 6.273 | 6.671 | 5 |
| `t3_lotsizing_504` | 840 | possible | no detectable effect | 1.00x [0.97x-1.02x] | 80.862 | 80.700 | 5 |
| `t3_sched_1000` | 1100 | possible | no detectable effect | 1.00x [0.94x-1.06x] | 7.863 | 8.055 | 5 |
| `t3_mad_g5_i20` | 240 | possible | no detectable effect | 0.85x [0.70x-1.03x] | 0.437 | 0.519 | 5 |
| `t3_mad_g6_i30` | 354 | possible | no detectable effect | 1.01x [0.84x-1.21x] | 0.826 | 0.853 | 5 |
| `t3_mad_g10_i100` | 1340 | possible | no detectable effect | 0.98x [0.91x-1.06x] | 7.571 | 7.584 | 5 |
| `t3_mad_g4_i1000` | 5096 | possible | no detectable effect | 1.07x [0.96x-1.20x] | 31.554 | 28.316 | 5 |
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
| `t1_whiskas` | **0.01** (1 / 0) | 0.00 (1 / 0) | 0.00 (1) | 0.00 (1) | 0.004 | 0.52 | 0.52 |
| `t1_furniture` | **0.02** (1 / 0) | 0.01 (1 / 0) | 0.02 (1) | 0.01 (1) | 0.003 | 1075.00 | 1075.00 |
| `t1_knapsack_12` | **0.10** (1 / 8) | 0.12 (2 / 8) | 0.17 (18) | 0.25 (35) | 0.008 | 513.24 | 578.65 |
| `t1_infeasible_mip` | **0.00** (0 / 0) | 0.00 (0 / 0) | 0.00 (0) | 0.00 (0) | 0.001 | 0.00 | 1.50 |
| `t1_mad_g2_i4` | **0.05** (1 / 0) | 0.04 (1 / 0) | 0.09 (1) | 0.60 (4) | 0.089 | 2400.00 | 2400.00 |
| `t1_mad_rand_g2_i4` | **0.46** (2 / 0) | 0.58 (12 / 0) | 0.56 (12) | 0.81 (109) | 0.106 | 4601.00 | 4257.00 |
| `t2_mkp_30` | **2.47** (5 / 9) | 3.31 (40 / 9) | 1.20 (51) | 1.11 (61) | 0.029 | 1917.24 | 1966.92 |
| `t2_mkp_50` | **5.29** (1 / 4) | 15.22 (2 / 4) | 5.92 (118) | 5.39 (111) | 0.045 | 2620.01 | 2648.37 |
| `t2_cflp_36` | **0.16** (1 / 2) | 0.25 (3 / 2) | 0.18 (7) | 0.19 (7) | 0.027 | 801.17 | 781.97 |
| `t2_cflp_49` | **0.34** (1 / 10) | 0.62 (4 / 10) | 0.34 (9) | 0.31 (9) | 0.039 | 909.02 | 827.30 |
| `t2_gap_45` | **0.87** (1 / 9) | 0.51 (1 / 9) | 1.98 (41) | 2.18 (60) | 0.029 | 195.18 | 178.04 |
| `t2_lotsizing_48` | **3.59** (2 / 37) | 7.50 (25 / 37) | 3.56 (162) | 3.69 (199) | 0.063 | 2245.81 | 2052.34 |
| `t2_binpack_44` | **1.00** (2 / 6) | 1.51 (5 / 6) | 9.89 (772) | 30.13 (1941) | 0.030 | 30.32 | 29.30 |
| `t2_setcover_50` | **0.15** (1 / 6) | 0.37 (2 / 6) | 0.67 (6) | 0.69 (6) | 0.031 | 58.10 | 56.84 |
| `t2_mad_g2_i8` | **0.15** (1 / 0) | 0.94 (8 / 0) | 0.86 (8) | 0.87 (9) | 0.112 | 2400.00 | 2400.00 |
| `t2_mad_g3_i9` | **0.13** (1 / 0) | 0.13 (2 / 0) | 0.14 (2) | 2.87 (13) | 0.252 | 4800.00 | 4800.00 |
| `t2_mad_g4_i12` | **0.34** (1 / 0) | 3.49 (22 / 0) | 3.24 (22) | 5.81 (23) | 0.376 | 8000.00 | 8000.00 |
| `t2_mad_rand_g2_i8` | **3.20** (43 / 0) | 3.30 (112 / 0) | 3.13 (112) | 3.86 (45) | 0.157 | 5975.00 | 5894.00 |
| `t2_mad_rand_g3_i9` | **17.52** (196 / 0) | 32.96 (188 / 0) | 32.96 (188) | 85.37 (682) | 0.297 | 7720.00 | 6060.00 |
| `t3_mkp_200` | **24.13** (250 / 14) | 111.99 (1135 / 16) | 229.27 (5000, `NodeLimit`) | 216.23 (5000, `NodeLimit`) | 0.130 | 12906.80 | 12955.46 |
| `t3_cflp_300` | **6.27** (1 / 28) | 20.09 (54 / 34) | 9.20 (116) | 9.29 (118) | 0.171 | 2187.30 | 2081.53 |
| `t3_lotsizing_504` | **80.86** (2 / 206) | 120.24 (376 / 206) | 250.06 (2797, `TimeLimit`) | 250.01 (2907, `TimeLimit`) | 0.715 | 13120.44 | 10518.99 |
| `t3_sched_1000` | **7.86** (31 / 55) | 28.92 (87 / 53) | 250.12 (1676, `TimeLimit`) | 250.12 (1688, `TimeLimit`) | 0.231 | 46818.28 | 46971.09 |
| `t3_mad_g5_i20` | **0.44** (1 / 0) | 3.16 (17 / 0) | 2.90 (17) | 0.52 (1) | 0.651 | 12000.00 | 12000.00 |
| `t3_mad_g6_i30` | **0.83** (1 / 0) | 9.80 (58 / 0) | 8.38 (58) | 14.19 (74) | 1.583 | 16800.00 | 16800.00 |
| `t3_mad_g10_i100` | **7.57** (2 / 0) | 22.31 (25 / 0) | 19.86 (25) | 250.19 (155, `TimeLimit`) | 2.715 | 88000.00 | 88000.00 |
| `t3_mad_g4_i1000` | **31.55** (1 / 0) | 33.60 (2 / 0) | 31.33 (2) | 250.61 (9, `TimeLimit`) | 59.317 | 208000.00 | 208000.00 |
<!-- END GENERATED:FULL_CHECKPOINT_TABLE -->

## 6. Linear Sum Assignment (`goblin/assign` vs. `scipy.optimize.linear_sum_assignment`)

The 22-family synthetic Linear Sum Assignment corpus (`testdata/assign_corpus/manifest.json`; 11 randomized trials per family for Tiers 1-2 and 5 for Tier 3, 200 instances in total) compares pure-Go `assign.LinearSumFlat` against SciPy's C++ `rectangular_lsap` extension in warm state on bit-identical `float64` cost matrices, timing `linear_sum_assignment` without post-solve NumPy array gather overhead.

### 6.1 Aggregate LSAP Tier Summary

<!-- BEGIN GENERATED:ASSIGN_TIER_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `SciPy Solve / goblin` GeoMean [Clustered 95% CI] | Pooled Trial `SciPy Solve / goblin` | Equal-Family `SciPy Total / goblin` | `goblin` Solve Trial (Med) Sum (ms) | SciPy Solve Trial (Med) Sum (ms) | Per-Instance `SciPy Solve / goblin` Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Micro/Small (`N <= 32`) | 6 (66) | **1.51x** [1.21x-1.87x] | 1.51x | 4.51x | 0.211 (0.0190) | 0.307 (0.0280) | 1.50x [0.88x-2.69x] |
| Tier 2: Medium / Target p90 (`64 <= N <= 256`) | 9 (99) | **2.97x** [1.86x-4.73x] | 2.97x | 2.98x | 9.031 (0.801) | 32.286 (2.932) | 2.51x [1.18x-15.63x] |
| Tier 3: Large Tail (`500 <= N <= 2000`) | 7 (35) | **2.81x** [1.81x-4.35x] | 2.81x | 3.66x | 227.286 (44.913) | 938.557 (185.332) | 2.45x [1.47x-5.62x] |
| Square families ($m = n$) | 16 (146) | **2.74x** [2.01x-3.73x] | 2.68x | 3.80x | 231.625 (44.868) | 960.533 (186.380) | 2.29x [0.88x-15.63x] |
| Rectangular families ($m \neq n$, wide and tall) | 6 (54) | **1.75x** [1.28x-2.40x] | 1.66x | 2.99x | 4.904 (0.866) | 10.617 (1.912) | 1.88x [1.03x-2.53x] |
| Degenerate / structured (ties, rank-1, geometric, sparse) | 7 (65) | **2.26x** [1.13x-4.53x] | 2.39x | 2.83x | 35.326 (6.226) | 64.095 (10.811) | 1.79x [0.88x-15.63x] |
| **All 22 synthetic LSAP families** | 22 (200) | **2.42x** [1.90x-3.10x] | 2.35x | 3.56x | 236.528 (45.734) | 971.150 (188.292) | 2.06x [0.88x-15.63x] |
<!-- END GENERATED:ASSIGN_TIER_SUMMARY_TABLE -->

### 6.2 Full 22-Family LSAP Pipeline Comparison

<!-- BEGIN GENERATED:ASSIGN_PIPELINE_TABLE -->
| Problem ID | Shape ($m \times n$) | Family | Paired `SciPy Solve / goblin` | GoSolve Med (ms) | SciPySolve Med (ms) | GoTotal Med (ms) | SciPyTotal Med (ms) | Go Solve Mean $\pm$ SD (ms) | SciPy Solve Mean $\pm$ SD (ms) | Trial 0 Obj | Parity |
| :--- | :---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `a1_canon_4x4` | $4 \times 4$ | `canonical` | **2.08x** | 0.0004 | 0.0009 | 0.0005 | 0.0114 | $0.0005 \pm 0.0001$ | $0.0009 \pm 0.0002$ | 275.00 | `OK` |
| `a1_unif_10x10` | $10 \times 10$ | `uniform` | **1.48x** | 0.0016 | 0.0023 | 0.0018 | 0.0100 | $0.0016 \pm 0.0004$ | $0.0023 \pm 0.0005$ | 18107.93 | `OK` |
| `a1_ties_20x20` | $20 \times 20$ | `integer_ties` | **1.60x** | 0.0036 | 0.0059 | 0.0055 | 0.0146 | $0.0037 \pm 0.0009$ | $0.0059 \pm 0.0016$ | 4.00 | `OK` |
| `a1_wide_16x32` | $16 \times 32$ | `wide` | **1.18x** | 0.0035 | 0.0040 | 0.0047 | 0.0140 | $0.0033 \pm 0.0006$ | $0.0039 \pm 0.0008$ | 5044.66 | `OK` |
| `a1_tall_32x16` | $32 \times 16$ | `tall` | **1.24x** | 0.0034 | 0.0042 | 0.0044 | 0.0145 | $0.0035 \pm 0.0007$ | $0.0043 \pm 0.0008$ | 2840.65 | `OK` |
| `a1_sparse_24x24` | $24 \times 24$ | `sparse` | **1.63x** | 0.0063 | 0.0106 | 0.0110 | 0.0315 | $0.0066 \pm 0.0021$ | $0.0105 \pm 0.0017$ | 2261.00 | `OK` |
| `a2_unif_64x64` | $64 \times 64$ | `uniform` | **2.66x** | 0.0282 | 0.0709 | 0.0344 | 0.0964 | $0.0262 \pm 0.0064$ | $0.0682 \pm 0.0099$ | 16825.55 | `OK` |
| `a2_unif_100x100` | $100 \times 100$ | `uniform` | **3.23x** | 0.0526 | 0.171 | 0.0786 | 0.219 | $0.0537 \pm 0.0095$ | $0.173 \pm 0.0250$ | 15794.03 | `OK` |
| `a2_ties_100x100` | $100 \times 100$ | `integer_ties` | **2.17x** | 0.0477 | 0.102 | 0.0692 | 0.149 | $0.0451 \pm 0.0041$ | $0.0990 \pm 0.0183$ | 1.00 | `OK` |
| `a2_geom_100x100` | $100 \times 100$ | `geometric` | **1.56x** | 0.137 | 0.214 | 0.163 | 0.250 | $0.149 \pm 0.0418$ | $0.228 \pm 0.0457$ | 610058.93 | `OK` |
| `a2_rank1_100x100` | $100 \times 100$ | `rank1` | **12.16x** | 0.0592 | 0.687 | 0.0777 | 0.763 | $0.0571 \pm 0.0099$ | $0.684 \pm 0.0197$ | 20173201.47 | `OK` |
| `a2_wide_80x200` | $80 \times 200$ | `wide` | **2.05x** | 0.0349 | 0.0695 | 0.0613 | 0.144 | $0.0343 \pm 0.0032$ | $0.0703 \pm 0.0080$ | 3410.92 | `OK` |
| `a2_tall_200x80` | $200 \times 80$ | `tall` | **1.91x** | 0.0393 | 0.0763 | 0.0647 | 0.149 | $0.0414 \pm 0.0082$ | $0.0781 \pm 0.0066$ | 4329.48 | `OK` |
| `a2_max_128x128` | $128 \times 128$ | `maximize` | **3.44x** | 0.0803 | 0.274 | 0.110 | 0.350 | $0.0823 \pm 0.0112$ | $0.282 \pm 0.0337$ | 1233885.41 | `OK` |
| `a2_unif_256x256` | $256 \times 256$ | `uniform` | **3.81x** | 0.322 | 1.267 | 0.441 | 1.685 | $0.332 \pm 0.0621$ | $1.252 \pm 0.119$ | 14858.73 | `OK` |
| `a3_unif_500x500` | $500 \times 500$ | `uniform` | **4.21x** | 1.189 | 5.191 | 1.599 | 7.986 | $1.269 \pm 0.177$ | $5.322 \pm 0.393$ | 16720.22 | `OK` |
| `a3_ties_500x500` | $500 \times 500$ | `integer_ties` | **1.73x** | 0.863 | 1.477 | 1.412 | 4.409 | $0.857 \pm 0.0395$ | $1.485 \pm 0.0614$ | 0.00 | `OK` |
| `a3_geom_500x500` | $500 \times 500$ | `geometric` | **1.64x** | 5.109 | 8.315 | 5.713 | 10.116 | $5.633 \pm 2.037$ | $9.073 \pm 2.593$ | 1396753.69 | `OK` |
| `a3_wide_250x1000` | $250 \times 1000$ | `wide` | **2.41x** | 0.353 | 0.800 | 0.737 | 3.743 | $0.343 \pm 0.0253$ | $0.825 \pm 0.0648$ | 2515.07 | `OK` |
| `a3_tall_1000x250` | $1000 \times 250$ | `tall` | **2.12x** | 0.431 | 0.957 | 0.803 | 3.901 | $0.457 \pm 0.0894$ | $0.954 \pm 0.0310$ | 2394.37 | `OK` |
| `a3_unif_1000x1000` | $1000 \times 1000$ | `uniform` | **4.93x** | 5.653 | 27.938 | 7.381 | 36.520 | $5.702 \pm 0.130$ | $28.198 \pm 2.262$ | 16203.23 | `OK` |
| `a3_unif_2000x2000` | $2000 \times 2000$ | `uniform` | **4.57x** | 31.315 | 140.653 | 41.423 | 184.951 | $31.197 \pm 4.358$ | $141.856 \pm 9.666$ | 16450.52 | `OK` |
<!-- END GENERATED:ASSIGN_PIPELINE_TABLE -->

### 6.3 LSAP Scalar vs. `GOEXPERIMENT=simd` (`AllAbsLE64`, `MinReducedSkip64`, `InitReducedRow64`, and `Min2ReducedRow64`)

<!-- BEGIN GENERATED:ASSIGN_SIMD_SUMMARY -->
- **Negative controls** (`max(rows, cols) < 32` with no `>= 8x8` tall transpose and either fused square `Minimize` non-sparse path or `rows * cols < 32`, so no AVX2 kernel runs): 1 of 3 have a 95% interval excluding 1.
- **Instances where AVX2 kernels run** (`max(rows, cols) >= 32`, tall `rows > cols` with `>= 8x8`, or fallback `AllAbsLE64`/`ValidateAndNegate64` at `rows * cols >= 32`): 18 faster, 0 slower, 1 with no detectable effect, out of 19.
<!-- END GENERATED:ASSIGN_SIMD_SUMMARY -->

<!-- BEGIN GENERATED:ASSIGN_SIMD_TABLE -->
| Problem ID | Shape ($m \times n$) | `max(m, n)` | AVX2 kernels reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | :---: | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `a1_canon_4x4` | $4 \times 4$ | 4 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.93x [0.88x-0.98x] | 0.0004 | 0.0005 | 11 |
| `a1_unif_10x10` | $10 \times 10$ | 10 | no (control) | identical source | 0.97x [0.80x-1.18x] | 0.0016 | 0.0016 | 11 |
| `a1_ties_20x20` | $20 \times 20$ | 20 | no (control) | identical source | 1.00x [0.94x-1.07x] | 0.0036 | 0.0035 | 11 |
| `a1_wide_16x32` | $16 \times 32$ | 32 | possible | SIMD faster | 1.10x [1.06x-1.14x] | 0.0035 | 0.0032 | 11 |
| `a1_tall_32x16` | $32 \times 16$ | 32 | possible | SIMD faster | 1.08x [1.01x-1.15x] | 0.0034 | 0.0032 | 11 |
| `a1_sparse_24x24` | $24 \times 24$ | 24 | possible | no detectable effect | 0.98x [0.96x-1.01x] | 0.0063 | 0.0062 | 11 |
| `a2_unif_64x64` | $64 \times 64$ | 64 | possible | SIMD faster | 1.29x [1.25x-1.32x] | 0.0282 | 0.0222 | 11 |
| `a2_unif_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.30x [1.26x-1.34x] | 0.0526 | 0.0408 | 11 |
| `a2_ties_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.65x [1.61x-1.69x] | 0.0477 | 0.0289 | 11 |
| `a2_geom_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.76x [1.62x-1.91x] | 0.137 | 0.0804 | 11 |
| `a2_rank1_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.22x [1.17x-1.27x] | 0.0592 | 0.0492 | 11 |
| `a2_wide_80x200` | $80 \times 200$ | 200 | possible | SIMD faster | 1.29x [1.25x-1.33x] | 0.0349 | 0.0275 | 11 |
| `a2_tall_200x80` | $200 \times 80$ | 200 | possible | SIMD faster | 1.31x [1.24x-1.38x] | 0.0393 | 0.0306 | 11 |
| `a2_max_128x128` | $128 \times 128$ | 128 | possible | SIMD faster | 1.35x [1.27x-1.43x] | 0.0803 | 0.0579 | 11 |
| `a2_unif_256x256` | $256 \times 256$ | 256 | possible | SIMD faster | 1.57x [1.49x-1.65x] | 0.322 | 0.195 | 11 |
| `a3_unif_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 1.63x [1.51x-1.76x] | 1.189 | 0.733 | 5 |
| `a3_ties_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.41x [2.27x-2.56x] | 0.863 | 0.350 | 5 |
| `a3_geom_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.58x [2.45x-2.71x] | 5.109 | 1.891 | 5 |
| `a3_wide_250x1000` | $250 \times 1000$ | 1000 | possible | SIMD faster | 1.82x [1.70x-1.95x] | 0.353 | 0.200 | 5 |
| `a3_tall_1000x250` | $1000 \times 250$ | 1000 | possible | SIMD faster | 1.66x [1.27x-2.16x] | 0.431 | 0.262 | 5 |
| `a3_unif_1000x1000` | $1000 \times 1000$ | 1000 | possible | SIMD faster | 1.57x [1.48x-1.66x] | 5.653 | 3.559 | 5 |
| `a3_unif_2000x2000` | $2000 \times 2000$ | 2000 | possible | SIMD faster | 1.53x [1.48x-1.58x] | 31.315 | 20.695 | 5 |
<!-- END GENERATED:ASSIGN_SIMD_TABLE -->

## 7. Production Binary Footprint and Linker Dead-Code Elimination

Standalone `CGO_ENABLED=0` binaries compiled across the four canonical `goblin/assign` and `goblin` build profiles (`bench/results/goblin_binary_size.json`), verifying that unreferenced `WithCertified`, `WithVIPRTrace`, `encoding/json`, and (in `goblin/assign`) `math/big` symbols are eliminated by the Go linker:

<!-- BEGIN GENERATED:BINARY_SIZE_TABLE -->
| Profile | Default Raw / Stripped (KiB) | `GOEXPERIMENT=simd` Raw / Stripped (KiB) | Stripped Delta vs. Default | `goblin` Text (KiB) | `math/big` Syms | `encoding/json` Syms | `VIPR` Syms | `Certif` Syms |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `assign` default (`LinearSum` + `SolveInto`) | 2822.8 / **1768.2** | 2858.1 / **1832.2** | baseline | 118.7 | `0` | `0` | `0` | `0` |
| `assign` certified (`+ assign.WithCertified(true)`) | 2942.9 / **1844.2** | 2980.7 / **1916.2** | +76.0 KiB (+4.3%) | 177.2 | `0` | `0` | `0` | `17` |
| `goblin` default (`Model.Solve`, `DefaultOptions`) | 5928.5 / **3784.2** | 5811.6 / **3804.2** | baseline | 1174.0 | `130` | `0` | `0` | `0` |
| `goblin` certified + VIPR (`+ WithCertified + WithVIPRTrace`) | 7475.5 / **4828.2** | 7327.8 / **4848.2** | +1044.0 KiB (+27.6%) | 1790.9 | `159` | `0` | `235` | `21` |
<!-- END GENERATED:BINARY_SIZE_TABLE -->

## 8. Combinatorial Group-Item Allocation (Automatic `Model.Solve` Dispatch vs. Pure Branch-and-Cut)

The 13-family combinatorial MAD corpus (`testdata/mad_corpus/manifest.json`; 131 randomized trials across the `pmad_base_g10_i2` base instance with exact Trial-0 optimum `24137`, 8 PMAD families across $G \in \{6, 10, 20\}$, $I \in \{4..12\}$, and $\lambda \in \{0.25, 1.0\}$, plus 4 random-weight controls) evaluates default `Model.Solve` (automatic algebraic MAD detection routed to `internal/mad`, alongside internal `StrategyDP` and `StrategyBruteForce` breakdowns when DFS states are at most `250,000`) against 250 ms-capped pure Branch-and-Cut (`WithCombinatorialSearch(false)` on `BackendGo`, in-process `BackendCBC`, and Python `PuLP + CBC` subprocess execution) with `1e-9` combinatorial parity and `[BestBound, Incumbent]` containment.

### 8.1 Aggregate Combinatorial MAD Summary

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Auto Trial (Med) Sum (ms) | DP Trial (Med) Sum (ms) | DFS Trial (Med) Sum (ms) | MILP Go Trial (Med) Sum (ms) [Opt] | In-Process CBC Trial (Med) Sum (ms) [Opt] | Python PuLP+CBC Trial (Med) Sum (ms) [Opt] | Equal-Family `MILP Go / Auto` [95% CI] | Equal-Family `CBC / Auto` [95% CI] | Equal-Family `Python / Auto` [95% CI] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| PMAD base (`G = 10, I = 2`) | 1 (11) | 0.387 (0.0349) | 0.102 (0.0093) | 1.008 (0.0907) | 912.2 (16.6) [8/11] | 730.8 (64.4) [11/11] | 1599.0 (177.1) [11/11] | **802.5x** | **1717.5x** | **3397.6x** |
| PMAD small & medium (`I <= 10`) | 6 (66) | 102.267 (9.022) | 96.254 (8.737) | 392.096 (35.920) [2/6] | 15653.0 (1500.6) [9/66] | 12747.8 (1163.9) [28/66] | 16015.2 (1466.9) [23/66] | **425.3x** [76.1x-2376.8x] | **306.9x** [80.4x-1171.3x] | **431.2x** [87.1x-2134.0x] |
| PMAD large (`I = 12`) | 2 (10) | 304.751 (60.705) | 302.236 (60.230) | skip (>250k) | 2502.1 (500.4) [0/10] | 2538.0 (508.0) [0/10] | 2757.9 (550.1) [0/10] | **8.8x** [0.1x-999.5x] | **8.9x** [0.1x-919.0x] | **9.7x** [0.1x-716.0x] |
| Random-weight MAD controls (`I <= 12`) | 4 (44) | 4.982 (0.454) | 4.228 (0.380) | 294.350 (26.485) | 2212.6 (257.7) [39/44] | 3890.8 (373.3) [35/44] | 4999.5 (502.7) [34/44] | **122.2x** [22.2x-671.5x] | **599.9x** [278.5x-1292.1x] | **1145.7x** [536.8x-2445.2x] |
| **All 13 combinatorial MAD families** | 13 (131) | 412.388 (70.215) | 402.820 (69.357) | 687.454 (62.496) [7/13] | 21279.8 (2275.3) [56/131] | 19907.5 (2109.6) [74/131] | 25371.7 (2696.8) [68/131] | **167.5x** [53.6x-523.0x] | **249.8x** [84.8x-736.1x] | **380.7x** [111.9x-1294.6x] |
<!-- END GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->

### 8.2 Full 13-Family Combinatorial MAD Pipeline Comparison

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
| Problem ID | $G \times I \times T$ | $\lambda$ | Auto Strategy | Auto Med (ms) | DP Med (ms) | DFS Med (ms) | MILP Go 250 ms | In-Process CBC 250 ms | Python PuLP+CBC 250 ms | Trial 0 Obj | Parity |
| :--- | :---: | ---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `pmad_base_g10_i2` | $10 \times 2 \times 6$ | 1.00 | `DP` | 0.0349 | 0.0093 | 0.0907 | 16.56 (8/11 opt) | 64.39 (`Optimal`) | 177.14 (`Optimal`) | 24137.0 | `OK` |
| `pmad_g6_i6_lam025` | $6 \times 6 \times 6$ | 0.25 | `DP` | 0.112 | 0.0865 | 27.091 | 250.02 (5/11 opt) | 98.93 (`Optimal`) | 192.29 (`Optimal`) | 13259.5 | `OK` |
| `pmad_g6_i10_lam10` | $6 \times 10 \times 6$ | 1.00 | `DP` | 2.880 | 2.859 | skip (>250k) | 250.06 (`TimeLimit`) | 251.91 (1/11 opt) | 274.05 (`TimeLimit`) | 14018.0 | `OK` |
| `pmad_g6_i12_lam025` | $6 \times 12 \times 6$ | 0.25 | `DP` | 19.434 | 19.224 | skip (>250k) | 250.10 (`TimeLimit`) | 251.88 (`TimeLimit`) | 265.72 (`TimeLimit`) | 9787.0 | `OK` |
| `pmad_g10_i4_lam025` | $10 \times 4 \times 6$ | 0.25 | `DP` | 0.0635 | 0.0335 | 8.829 | 250.08 (4/11 opt) | 54.03 (`Optimal`) | 147.32 (`Optimal`) | 23954.0 | `OK` |
| `pmad_g10_i8_lam10` | $10 \times 8 \times 6$ | 1.00 | `DP` | 0.762 | 0.732 | skip (>250k) | 250.13 (`TimeLimit`) | 252.84 (3/11 opt) | 281.99 (`TimeLimit`) | 21928.0 | `OK` |
| `pmad_g10_i10_lam025` | $10 \times 10 \times 6$ | 0.25 | `DP` | 4.900 | 4.770 | skip (>250k) | 250.11 (`TimeLimit`) | 252.37 (1/11 opt) | 284.81 (1/11 opt) | 22570.0 | `OK` |
| `pmad_g20_i6_lam10` | $20 \times 6 \times 6$ | 1.00 | `DP` | 0.305 | 0.257 | skip (>250k) | 250.20 (`TimeLimit`) | 253.85 (1/11 opt) | 286.43 (`TimeLimit`) | 43530.0 | `OK` |
| `pmad_g20_i12_lam10` | $20 \times 12 \times 6$ | 1.00 | `DP` | 41.271 | 41.005 | skip (>250k) | 250.33 (`TimeLimit`) | 256.10 (`TimeLimit`) | 284.39 (`TimeLimit`) | 38256.0 | `OK` |
| `mad_comb_rand_g2_i4` | $2 \times 4 \times 6$ | 0.00 | `BruteForce` | 0.0173 | 0.0040 | 0.0022 | 0.57 (`Optimal`) | 10.74 (`Optimal`) | 33.51 (`Optimal`) | 4601.0 | `OK` |
| `mad_comb_rand_g2_i8` | $2 \times 8 \times 6$ | 0.00 | `BruteForce` | 0.0380 | 0.0315 | 0.0188 | 3.16 (`Optimal`) | 12.29 (`Optimal`) | 45.18 (`Optimal`) | 5975.0 | `OK` |
| `mad_comb_rand_g3_i9` | $3 \times 9 \times 6$ | 0.00 | `DP` | 0.0645 | 0.0430 | 0.247 | 17.62 (`Optimal`) | 98.47 (`Optimal`) | 160.78 (`Optimal`) | 7720.0 | `OK` |
| `mad_comb_rand_g4_i12` | $4 \times 12 \times 6$ | 0.00 | `DP` | 0.334 | 0.302 | 26.217 | 236.35 (6/11 opt) | 251.80 (2/11 opt) | 263.18 (1/11 opt) | 7905.0 | `OK` |
<!-- END GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
