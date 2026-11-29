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
- **Unified telemetry source**: fingerprint `b4abe55608958e7c` (working tree on top of commit `5cdbb03a4930c44c379e35e4988d85bf5c6fa635`), Go toolchains default `go1.27.3-X:nodwarf5` and SIMD `go1.27.3-X:simd`, Linux kernel `6.18.64-gentoo-r1-x86_64`; the documentation gate rejects any telemetry file whose commit, fingerprint, toolchain SIMD mode, or kernel differs.
- **CPU affinity**: goblin `12`; Python + CBC `12`; Python + SciPy `12`.
- **Python MILP reference**: PuLP `4.2.0`, `CBC devel (git:c1c171ec)` (`cbc`, SHA-256 `0be2af228dd0056d`, `ratioGap=1e-6`, `allowableGap=1e-6`).
- **Python LSAP reference**: SciPy `1.18.1` (`scipy.optimize.linear_sum_assignment`, C++ `rectangular_lsap`), NumPy `2.5.4`.
- **CBC subprocess spawn floor**: 8.25 ms median on a 1-variable MILP and 7.20 ms median on a 1-variable LP (measured separately for provenance; summary tables report unadjusted wall times and paired ratios without floor subtraction).
- **goblin `WithCBC()` backend**: COIN-OR CBC/CLP `devel` (commit `c1c171ec`, vendored in `third_party/Cbc` and built with `-O3 -DNDEBUG`), linked in-process through `cgo` when built with `-tags cbc` (`gb.WithCBC()`). Both Python `PuLP + CBC` and in-process `BackendCBC` run the same `c1c171ec` solver stack at matching `1e-6` relative and absolute MIP gap tolerances; untouched default settings map `MaxCutPasses` to `passC = 30` on `BackendCBC`, neither backend caps nodes by default, and both honor explicit `WithMaxNodes` and `WithMaxCutPasses` overrides.
<!-- END GENERATED:PROVENANCE -->

## 2. Aggregate Workload Tier Summary

Tier 1 micro-models are dominated by Python subprocess spawn overhead, and the planted-gap MAD family is constructed so that root heuristics close the gap without branching; the bold row isolates solver-dominated Tier 2 and Tier 3 non-planted MILPs across paired trial instances.

<!-- BEGIN GENERATED:TIER_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `Py / Go` GeoMean [Clustered 95% CI] | Pooled Trial `Py / Go` | Equal-Family `Go / CBC` | `Go` Trial (Med) Sum (ms) | `CBC` Trial (Med) Sum (ms) | `Py` Trial (Med) Sum (ms) | Per-Instance `Py / Go` Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Canonical micro-models (`N <= 26`, spawn-dominated) | 10 (110) | **468.88x** [201.52x-1090.94x] | 468.88x | 0.04x | 9.0 (0.8) | 176.5 (16.0) | 1291.1 (120.6) | 742.57x [40.61x-3063.77x] |
| Tier 2: Target p90 MILPs (`30 <= N <= 84`) | 13 (143) | **20.27x** [12.02x-34.19x] | 20.27x | 0.16x | 569.8 (37.0) | 2050.5 (172.4) | 4639.8 (445.7) | 26.03x [1.37x-173.12x] |
| Tier 3: Large tail MILPs (`145 <= N <= 4036`) | 8 (40) | **9.27x** [4.38x-19.59x] | 9.27x | 0.26x | 912.2 (169.4) | 2758.4 (558.6) | 6299.1 (1081.0) | 9.39x [1.06x-69.25x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **12.72x** [7.27x-22.23x] | 14.18x | 0.19x | 1152.9 (159.6) | 3452.2 (437.5) | 7076.6 (1014.2) | 13.35x [1.37x-173.12x] |
| Tier 3 non-MAD MILPs | 4 (20) | **7.05x** [1.19x-41.71x] | 7.05x | 0.26x | 592.6 (123.4) | 1472.7 (271.3) | 2832.9 (603.8) | 4.91x [1.45x-69.25x] |
| Planted-gap MAD family (zero root LP gap by design) | 8 (64) | **26.63x** [11.29x-62.83x] | 35.71x | 0.17x | 330.1 (46.9) | 1371.6 (294.8) | 3984.0 (523.5) | 36.40x [1.06x-172.84x] |
| Random-weight MAD (negative controls) | 3 (33) | **16.33x** [0.76x-348.91x] | 16.33x | 0.17x | 333.7 (21.6) | 1135.9 (104.9) | 2353.9 (257.8) | 16.23x [1.37x-114.90x] |
| All non-planted families (Tiers 1-3) | 23 (229) | **55.01x** [21.90x-138.20x] | 68.24x | 0.10x | 1161.0 (160.3) | 3613.8 (452.2) | 8245.9 (1123.8) | 48.69x [1.37x-3063.77x] |
| All 31 synthetic corpus families | 31 (293) | **45.62x** [22.58x-92.18x] | 59.23x | 0.12x | 1491.0 (207.2) | 4985.4 (747.0) | 12230.0 (1647.3) | 41.31x [1.06x-3063.77x] |
<!-- END GENERATED:TIER_SUMMARY_TABLE -->

### 2.1 Pure-Go vs. In-Process C++ CBC Aggregate Summary

Comparing `BackendGo` directly against in-process `BackendCBC` removes Python MPS formatting and subprocess spawn overhead across the same five workload subsets:

<!-- BEGIN GENERATED:CBC_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `BackendCBC / BackendGo` Total [Clustered 95% CI] | Equal-Family `BackendCBC / BackendGo` Solve [Clustered 95% CI] | `BackendGo` Trial (Med) Sum (ms) | `BackendCBC` Trial (Med) Sum (ms) | Per-Instance `CBC / Go` Total Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Micro-models (`N <= 26`) | 10 (110) | **24.72x** [10.34x-59.12x] | **48.09x** [15.35x-150.69x] | 9.0 (0.8) | 176.5 (16.0) | 20.46x [2.75x-164.78x] |
| Tier 2: Medium MILPs (`30 <= N <= 84`) | 13 (143) | **6.27x** [4.54x-8.66x] | **7.02x** [4.85x-10.16x] | 569.8 (37.0) | 2050.5 (172.4) | 6.63x [0.59x-46.64x] |
| Tier 3: Large MILPs (`145 <= N <= 4036`) | 8 (40) | **3.88x** [2.12x-7.13x] | **4.35x** [2.27x-8.30x] | 912.2 (169.4) | 2758.4 (558.6) | 3.74x [0.39x-23.27x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **5.31x** [3.49x-8.06x] | **5.57x** [3.56x-8.72x] | 1152.9 (159.6) | 3452.2 (437.5) | 5.99x [0.59x-46.64x] |
| All 31 synthetic families | 31 (293) | **8.63x** [5.71x-13.03x] | **11.54x** [6.79x-19.62x] | 1491.0 (207.2) | 4985.4 (747.0) | 7.67x [0.39x-164.78x] |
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
| `t1_std_lp` | 3 | 3 | **910.4x** [613.2x-1128.6x] | 0.01 | 8.76 | 0.00 | 8.68 | 0.005 | 0.083 | `OK` |
| `t1_std_lp_max` | 3 | 3 | **895.3x** [603.9x-1393.4x] | 0.01 | 8.59 | 0.00 | 8.51 | 0.005 | 0.079 | `OK` |
| `t1_std_mip` | 3 | 3 | **744.3x** [334.4x-1063.3x] | 0.01 | 9.83 | 0.01 | 9.75 | 0.006 | 0.077 | `OK` |
| `t1_mip_float_obj` | 3 | 3 | **1297.7x** [1106.8x-1468.1x] | 0.01 | 10.32 | 0.00 | 10.22 | 0.004 | 0.087 | `OK` |
| `t1_whiskas` | 6 | 5 | **733.6x** [550.3x-884.3x] | 0.01 | 8.57 | 0.01 | 8.47 | 0.006 | 0.105 | `OK` |
| `t1_furniture` | 2 | 3 | **330.3x** [87.6x-1142.6x] | 0.02 | 9.83 | 0.02 | 9.76 | 0.004 | 0.069 | `OK` |
| `t1_knapsack_12` | 12 | 3 | **115.8x** [56.9x-366.1x] | 0.11 | 10.88 | 0.10 | 10.77 | 0.008 | 0.107 | `OK` |
| `t1_infeasible_mip` | 2 | 1 | **2531.5x** [2038.8x-3063.8x] | 0.00 | 7.37 | 0.00 | 7.31 | 0.003 | 0.063 | `OK` |
| `t1_mad_g2_i4` | 26 | 34 | **138.5x** [72.3x-172.8x] | 0.08 | 11.02 | 0.05 | 10.78 | 0.028 | 0.237 | `OK` |
| `t1_mad_rand_g2_i4` | 26 | 34 | **66.3x** [40.6x-114.9x] | 0.51 | 35.43 | 0.48 | 35.18 | 0.030 | 0.246 | `OK` |
| `t2_mkp_30` | 30 | 6 | **9.7x** [4.7x-16.0x] | 2.57 | 29.33 | 2.55 | 29.13 | 0.023 | 0.183 | `OK` |
| `t2_mkp_50` | 50 | 8 | **4.9x** [2.5x-28.5x] | 5.46 | 17.37 | 5.41 | 17.11 | 0.035 | 0.271 | `OK` |
| `t2_cflp_36` | 36 | 11 | **59.6x** [24.2x-173.1x] | 0.19 | 11.79 | 0.17 | 11.59 | 0.022 | 0.193 | `OK` |
| `t2_cflp_49` | 49 | 13 | **40.7x** [24.6x-94.2x] | 0.36 | 12.64 | 0.34 | 12.39 | 0.026 | 0.233 | `OK` |
| `t2_gap_45` | 45 | 13 | **19.5x** [4.4x-62.5x] | 0.93 | 16.08 | 0.90 | 15.84 | 0.032 | 0.226 | `OK` |
| `t2_lotsizing_48` | 48 | 32 | **11.9x** [5.2x-28.6x] | 4.31 | 72.95 | 4.23 | 72.71 | 0.039 | 0.256 | `OK` |
| `t2_binpack_44` | 44 | 14 | **14.6x** [6.1x-27.7x] | 1.07 | 15.42 | 1.05 | 15.21 | 0.025 | 0.218 | `OK` |
| `t2_setcover_50` | 50 | 20 | **45.5x** [6.6x-123.8x] | 0.23 | 12.52 | 0.18 | 12.19 | 0.042 | 0.321 | `OK` |
| `t2_mad_g2_i8` | 34 | 38 | **63.1x** [50.9x-74.0x] | 0.17 | 11.08 | 0.13 | 10.75 | 0.037 | 0.317 | `OK` |
| `t2_mad_g3_i9` | 54 | 54 | **39.0x** [31.7x-45.7x] | 0.29 | 11.29 | 0.17 | 10.85 | 0.108 | 0.452 | `OK` |
| `t2_mad_g4_i12` | 84 | 72 | **33.7x** [31.4x-38.5x] | 0.39 | 12.88 | 0.31 | 12.21 | 0.082 | 0.649 | `OK` |
| `t2_mad_rand_g2_i8` | 34 | 38 | **10.0x** [3.7x-29.0x] | 3.27 | 49.90 | 3.19 | 49.58 | 0.043 | 0.325 | `OK` |
| `t2_mad_rand_g3_i9` | 54 | 54 | **6.5x** [1.4x-25.9x] | 17.78 | 172.47 | 17.71 | 172.02 | 0.075 | 0.457 | `OK` |
| `t3_mkp_200` | 200 | 8 | **4.0x** [3.1x-5.2x] | 25.59 | 114.03 | 25.50 | 113.42 | 0.089 | 0.617 | `OK` |
| `t3_cflp_300` | 300 | 34 | **31.6x** [7.8x-69.3x] | 6.86 | 254.14 | 6.74 | 253.22 | 0.124 | 0.921 | `OK` |
| `t3_lotsizing_504` | 504 | 336 | **2.4x** [1.5x-4.3x] | 82.56 | 154.94 | 82.34 | 153.09 | 0.289 | 1.950 | `OK` |
| `t3_sched_1000` | 1000 | 100 | **8.1x** [3.8x-13.7x] | 8.42 | 80.65 | 8.06 | 77.70 | 0.368 | 2.794 | `OK` |
| `t3_mad_g5_i20` | 145 | 95 | **24.5x** [17.6x-34.0x] | 0.81 | 19.50 | 0.53 | 18.32 | 0.281 | 1.123 | `OK` |
| `t3_mad_g6_i30` | 234 | 120 | **16.5x** [10.4x-23.8x] | 1.09 | 19.55 | 0.85 | 17.69 | 0.235 | 1.792 | `OK` |
| `t3_mad_g10_i100` | 1090 | 250 | **5.4x** [1.1x-12.0x] | 8.62 | 61.91 | 7.59 | 53.81 | 1.097 | 8.316 | `OK` |
| `t3_mad_g4_i1000` | 4036 | 1060 | **10.0x** [4.4x-24.2x] | 35.45 | 376.29 | 30.82 | 341.85 | 4.489 | 35.786 | `OK` |
<!-- END GENERATED:FULL_PIPELINE_TABLE -->

## 4. Scalar vs. `GOEXPERIMENT=simd` Build

Ratios are geometric means of per-trial `scalar / SIMD` solve times over the same instances, with 95% t-intervals on the log ratios. "Reachable" is a necessary condition only: the AVX2 `Dot64`/`Axpy64`/`Scale64` paths need a slice of length at least 32, which requires `n + m >= 32`.

<!-- BEGIN GENERATED:SIMD_SUMMARY -->
- **Negative controls** (`n + m < 32`, no AVX2 kernel can run): 0 of 8 have a 95% interval excluding 1. Observed shifts on these micro-models reflect binary code layout and run-to-run variance under `GOEXPERIMENT=simd`, not vector execution.
- **Instances where AVX2 can run**: 2 faster, 7 slower, 14 with no detectable effect, out of 23.
<!-- END GENERATED:SIMD_SUMMARY -->

<!-- BEGIN GENERATED:SIMD_EFFECT_TABLE -->
| Problem ID | `n + m` | AVX2 `Dot64`/`Axpy64` reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `t1_std_lp` | 6 | no (control) | identical source | 0.99x [0.96x-1.03x] | 0.004 | 0.004 | 11 |
| `t1_std_lp_max` | 6 | no (control) | identical source | 0.99x [0.97x-1.01x] | 0.004 | 0.004 | 11 |
| `t1_std_mip` | 6 | no (control) | identical source | 1.13x [0.95x-1.34x] | 0.006 | 0.005 | 11 |
| `t1_mip_float_obj` | 6 | no (control) | identical source | 0.98x [0.94x-1.02x] | 0.004 | 0.004 | 11 |
| `t1_whiskas` | 11 | no (control) | identical source | 0.99x [0.97x-1.00x] | 0.005 | 0.005 | 11 |
| `t1_furniture` | 5 | no (control) | identical source | 0.94x [0.87x-1.02x] | 0.016 | 0.017 | 11 |
| `t1_knapsack_12` | 15 | no (control) | identical source | 0.98x [0.95x-1.01x] | 0.102 | 0.108 | 11 |
| `t1_infeasible_mip` | 3 | no (control) | identical source | 0.99x [0.95x-1.03x] | 0.000 | 0.000 | 11 |
| `t1_mad_g2_i4` | 60 | possible | no detectable effect | 1.03x [0.99x-1.07x] | 0.047 | 0.045 | 11 |
| `t1_mad_rand_g2_i4` | 60 | possible | SIMD slower | 0.93x [0.92x-0.95x] | 0.480 | 0.523 | 11 |
| `t2_mkp_30` | 36 | possible | SIMD faster | 1.04x [1.01x-1.07x] | 2.552 | 2.569 | 11 |
| `t2_mkp_50` | 58 | possible | no detectable effect | 0.99x [0.97x-1.00x] | 5.406 | 5.371 | 11 |
| `t2_cflp_36` | 47 | possible | no detectable effect | 1.01x [0.98x-1.05x] | 0.166 | 0.169 | 11 |
| `t2_cflp_49` | 62 | possible | SIMD slower | 0.83x [0.80x-0.86x] | 0.338 | 0.402 | 11 |
| `t2_gap_45` | 58 | possible | no detectable effect | 0.98x [0.91x-1.06x] | 0.900 | 0.939 | 11 |
| `t2_lotsizing_48` | 80 | possible | no detectable effect | 1.00x [0.95x-1.05x] | 4.231 | 3.730 | 11 |
| `t2_binpack_44` | 58 | possible | SIMD slower | 0.92x [0.87x-0.98x] | 1.049 | 1.181 | 11 |
| `t2_setcover_50` | 70 | possible | no detectable effect | 1.10x [0.97x-1.24x] | 0.178 | 0.158 | 11 |
| `t2_mad_g2_i8` | 72 | possible | SIMD slower | 0.80x [0.76x-0.84x] | 0.135 | 0.171 | 11 |
| `t2_mad_g3_i9` | 108 | possible | SIMD faster | 1.26x [1.13x-1.40x] | 0.165 | 0.138 | 11 |
| `t2_mad_g4_i12` | 156 | possible | SIMD slower | 0.87x [0.84x-0.90x] | 0.306 | 0.356 | 11 |
| `t2_mad_rand_g2_i8` | 72 | possible | SIMD slower | 0.94x [0.92x-0.97x] | 3.191 | 3.346 | 11 |
| `t2_mad_rand_g3_i9` | 108 | possible | no detectable effect | 1.02x [0.98x-1.07x] | 17.711 | 18.110 | 11 |
| `t3_mkp_200` | 208 | possible | no detectable effect | 1.04x [0.97x-1.12x] | 25.496 | 23.564 | 5 |
| `t3_cflp_300` | 334 | possible | no detectable effect | 0.95x [0.87x-1.04x] | 6.743 | 7.416 | 5 |
| `t3_lotsizing_504` | 840 | possible | no detectable effect | 0.96x [0.91x-1.02x] | 82.344 | 85.845 | 5 |
| `t3_sched_1000` | 1100 | possible | SIMD slower | 0.69x [0.63x-0.76x] | 8.056 | 12.201 | 5 |
| `t3_mad_g5_i20` | 240 | possible | no detectable effect | 1.02x [0.80x-1.30x] | 0.528 | 0.487 | 5 |
| `t3_mad_g6_i30` | 354 | possible | no detectable effect | 0.87x [0.75x-1.02x] | 0.847 | 0.902 | 5 |
| `t3_mad_g10_i100` | 1340 | possible | no detectable effect | 0.89x [0.73x-1.08x] | 7.592 | 8.332 | 5 |
| `t3_mad_g4_i1000` | 5096 | possible | no detectable effect | 0.76x [0.54x-1.07x] | 30.818 | 50.082 | 5 |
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
| `t1_mad_g2_i4` | **0.05** (1 / 0) | 0.04 (1 / 0) | 0.05 (1) | 0.57 (4) | 0.089 | 2400.00 | 2400.00 |
| `t1_mad_rand_g2_i4` | **0.48** (2 / 0) | 0.60 (12 / 0) | 0.60 (12) | 0.84 (109) | 0.115 | 4601.00 | 4257.00 |
| `t2_mkp_30` | **2.55** (5 / 9) | 3.35 (40 / 9) | 1.26 (51) | 1.16 (61) | 0.030 | 1917.24 | 1966.92 |
| `t2_mkp_50` | **5.41** (1 / 4) | 15.76 (2 / 4) | 6.05 (118) | 5.89 (111) | 0.049 | 2620.01 | 2648.37 |
| `t2_cflp_36` | **0.17** (1 / 2) | 0.26 (3 / 2) | 0.19 (7) | 0.20 (7) | 0.027 | 801.17 | 781.97 |
| `t2_cflp_49` | **0.34** (1 / 10) | 0.65 (4 / 10) | 0.33 (9) | 0.31 (9) | 0.038 | 909.02 | 827.30 |
| `t2_gap_45` | **0.90** (1 / 9) | 0.47 (1 / 9) | 1.86 (41) | 2.11 (60) | 0.029 | 195.18 | 178.04 |
| `t2_lotsizing_48` | **4.23** (2 / 37) | 8.20 (25 / 37) | 3.45 (162) | 3.99 (199) | 0.065 | 2245.81 | 2052.34 |
| `t2_binpack_44` | **1.05** (2 / 6) | 1.54 (5 / 6) | 9.40 (772) | 30.84 (1941) | 0.029 | 30.32 | 29.30 |
| `t2_setcover_50` | **0.18** (1 / 6) | 0.38 (2 / 6) | 0.70 (6) | 0.73 (6) | 0.035 | 58.10 | 56.84 |
| `t2_mad_g2_i8` | **0.13** (1 / 0) | 0.88 (8 / 0) | 0.79 (8) | 0.79 (9) | 0.115 | 2400.00 | 2400.00 |
| `t2_mad_g3_i9` | **0.17** (1 / 0) | 0.14 (2 / 0) | 0.13 (2) | 3.05 (13) | 0.278 | 4800.00 | 4800.00 |
| `t2_mad_g4_i12` | **0.31** (1 / 0) | 3.49 (22 / 0) | 3.20 (22) | 5.63 (23) | 0.379 | 8000.00 | 8000.00 |
| `t2_mad_rand_g2_i8` | **3.19** (43 / 0) | 3.97 (112 / 0) | 3.07 (112) | 3.89 (45) | 0.158 | 5975.00 | 5894.00 |
| `t2_mad_rand_g3_i9` | **17.71** (196 / 0) | 34.11 (188 / 0) | 34.95 (188) | 90.02 (682) | 0.305 | 7720.00 | 6060.00 |
| `t3_mkp_200` | **25.50** (250 / 14) | 114.44 (1135 / 16) | 232.22 (5000, `NodeLimit`) | 221.81 (5000, `NodeLimit`) | 0.148 | 12906.80 | 12955.46 |
| `t3_cflp_300` | **6.74** (1 / 28) | 20.33 (54 / 34) | 9.64 (116) | 9.80 (118) | 0.179 | 2187.30 | 2081.53 |
| `t3_lotsizing_504` | **82.34** (2 / 206) | 128.31 (376 / 206) | 250.05 (2627, `TimeLimit`) | 250.02 (2755, `TimeLimit`) | 0.780 | 13120.44 | 10518.99 |
| `t3_sched_1000` | **8.06** (31 / 55) | 28.84 (87 / 53) | 250.05 (1672, `TimeLimit`) | 250.05 (1656, `TimeLimit`) | 0.267 | 46818.28 | 46971.09 |
| `t3_mad_g5_i20` | **0.53** (1 / 0) | 3.25 (17 / 0) | 2.85 (17) | 0.53 (1) | 0.679 | 12000.00 | 12000.00 |
| `t3_mad_g6_i30` | **0.85** (1 / 0) | 9.45 (58 / 0) | 8.58 (58) | 14.54 (74) | 1.644 | 16800.00 | 16800.00 |
| `t3_mad_g10_i100` | **7.59** (2 / 0) | 22.40 (25 / 0) | 20.79 (25) | 250.04 (154, `TimeLimit`) | 2.667 | 88000.00 | 88000.00 |
| `t3_mad_g4_i1000` | **30.82** (1 / 0) | 34.74 (2 / 0) | 32.66 (2) | 251.13 (9, `TimeLimit`) | 58.922 | 208000.00 | 208000.00 |
<!-- END GENERATED:FULL_CHECKPOINT_TABLE -->

## 6. Linear Sum Assignment (`goblin/assign` vs. `scipy.optimize.linear_sum_assignment`)

The 22-family synthetic Linear Sum Assignment corpus (`testdata/assign_corpus/manifest.json`; 11 randomized trials per family for Tiers 1-2 and 5 for Tier 3, 200 instances in total) compares pure-Go `assign.LinearSumFlat` against SciPy's C++ `rectangular_lsap` extension in warm state on bit-identical `float64` cost matrices, timing `linear_sum_assignment` without post-solve NumPy array gather overhead.

### 6.1 Aggregate LSAP Tier Summary

<!-- BEGIN GENERATED:ASSIGN_TIER_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `SciPy Solve / goblin` GeoMean [Clustered 95% CI] | Pooled Trial `SciPy Solve / goblin` | Equal-Family `SciPy Total / goblin` | `goblin` Solve Trial (Med) Sum (ms) | SciPy Solve Trial (Med) Sum (ms) | Per-Instance `SciPy Solve / goblin` Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Micro/Small (`N <= 32`) | 6 (66) | **1.51x** [1.17x-1.94x] | 1.51x | 4.53x | 0.213 (0.0190) | 0.310 (0.0286) | 1.53x [0.75x-2.66x] |
| Tier 2: Medium / Target p90 (`64 <= N <= 256`) | 9 (99) | **2.89x** [1.83x-4.58x] | 2.89x | 2.91x | 9.634 (0.835) | 32.588 (2.949) | 2.54x [0.31x-16.96x] |
| Tier 3: Large Tail (`500 <= N <= 2000`) | 7 (35) | **2.69x** [1.75x-4.15x] | 2.69x | 3.52x | 249.923 (50.426) | 992.941 (196.364) | 2.35x [1.35x-5.97x] |
| Square families ($m = n$) | 16 (146) | **2.68x** [1.98x-3.62x] | 2.63x | 3.80x | 254.616 (50.403) | 1014.953 (197.367) | 2.22x [0.31x-16.96x] |
| Rectangular families ($m \neq n$, wide and tall) | 6 (54) | **1.70x** [1.22x-2.36x] | 1.61x | 2.78x | 5.154 (0.877) | 10.887 (1.975) | 1.79x [0.75x-2.56x] |
| Degenerate / structured (ties, rank-1, geometric, sparse) | 7 (65) | **2.26x** [1.14x-4.50x] | 2.41x | 2.83x | 37.282 (6.629) | 64.652 (10.894) | 1.83x [1.13x-16.96x] |
| **All 22 synthetic LSAP families** | 22 (200) | **2.37x** [1.86x-3.01x] | 2.30x | 3.49x | 259.770 (51.280) | 1025.839 (199.341) | 2.04x [0.31x-16.96x] |
<!-- END GENERATED:ASSIGN_TIER_SUMMARY_TABLE -->

### 6.2 Full 22-Family LSAP Pipeline Comparison

<!-- BEGIN GENERATED:ASSIGN_PIPELINE_TABLE -->
| Problem ID | Shape ($m \times n$) | Family | Paired `SciPy Solve / goblin` | GoSolve Med (ms) | SciPySolve Med (ms) | GoTotal Med (ms) | SciPyTotal Med (ms) | Go Solve Mean $\pm$ SD (ms) | SciPy Solve Mean $\pm$ SD (ms) | Trial 0 Obj | Parity |
| :--- | :---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `a1_canon_4x4` | $4 \times 4$ | `canonical` | **2.11x** | 0.0004 | 0.0009 | 0.0005 | 0.0117 | $0.0005 \pm 0.0001$ | $0.0010 \pm 0.0002$ | 275.00 | `OK` |
| `a1_unif_10x10` | $10 \times 10$ | `uniform` | **1.51x** | 0.0015 | 0.0025 | 0.0019 | 0.0104 | $0.0016 \pm 0.0004$ | $0.0024 \pm 0.0005$ | 18107.93 | `OK` |
| `a1_ties_20x20` | $20 \times 20$ | `integer_ties` | **1.72x** | 0.0035 | 0.0061 | 0.0052 | 0.0151 | $0.0035 \pm 0.0007$ | $0.0060 \pm 0.0016$ | 4.00 | `OK` |
| `a1_wide_16x32` | $16 \times 32$ | `wide` | **1.14x** | 0.0035 | 0.0038 | 0.0054 | 0.0140 | $0.0034 \pm 0.0006$ | $0.0038 \pm 0.0007$ | 5044.66 | `OK` |
| `a1_tall_32x16` | $32 \times 16$ | `tall` | **1.14x** | 0.0037 | 0.0043 | 0.0054 | 0.0150 | $0.0040 \pm 0.0013$ | $0.0044 \pm 0.0008$ | 2840.65 | `OK` |
| `a1_sparse_24x24` | $24 \times 24$ | `sparse` | **1.64x** | 0.0063 | 0.0110 | 0.0104 | 0.0322 | $0.0065 \pm 0.0015$ | $0.0106 \pm 0.0019$ | 2261.00 | `OK` |
| `a2_unif_64x64` | $64 \times 64$ | `uniform` | **2.71x** | 0.0283 | 0.0690 | 0.0345 | 0.0951 | $0.0265 \pm 0.0065$ | $0.0703 \pm 0.0115$ | 16825.55 | `OK` |
| `a2_unif_100x100` | $100 \times 100$ | `uniform` | **2.66x** | 0.0524 | 0.175 | 0.0716 | 0.225 | $0.0937 \pm 0.130$ | $0.176 \pm 0.0256$ | 15794.03 | `OK` |
| `a2_ties_100x100` | $100 \times 100$ | `integer_ties` | **2.13x** | 0.0475 | 0.0936 | 0.0697 | 0.143 | $0.0448 \pm 0.0045$ | $0.0959 \pm 0.0144$ | 1.00 | `OK` |
| `a2_geom_100x100` | $100 \times 100$ | `geometric` | **1.61x** | 0.141 | 0.216 | 0.151 | 0.255 | $0.147 \pm 0.0467$ | $0.231 \pm 0.0458$ | 610058.93 | `OK` |
| `a2_rank1_100x100` | $100 \times 100$ | `rank1` | **12.02x** | 0.0627 | 0.698 | 0.0783 | 0.775 | $0.0593 \pm 0.0114$ | $0.701 \pm 0.0309$ | 20173201.47 | `OK` |
| `a2_wide_80x200` | $80 \times 200$ | `wide` | **2.03x** | 0.0350 | 0.0722 | 0.0621 | 0.145 | $0.0370 \pm 0.0101$ | $0.0737 \pm 0.0077$ | 3410.92 | `OK` |
| `a2_tall_200x80` | $200 \times 80$ | `tall` | **1.91x** | 0.0403 | 0.0781 | 0.0669 | 0.150 | $0.0429 \pm 0.0090$ | $0.0810 \pm 0.0093$ | 4329.48 | `OK` |
| `a2_max_128x128` | $128 \times 128$ | `maximize` | **3.31x** | 0.0833 | 0.275 | 0.115 | 0.352 | $0.0856 \pm 0.0118$ | $0.283 \pm 0.0360$ | 1233885.41 | `OK` |
| `a2_unif_256x256` | $256 \times 256$ | `uniform` | **3.71x** | 0.344 | 1.272 | 0.454 | 1.666 | $0.339 \pm 0.0504$ | $1.251 \pm 0.124$ | 14858.73 | `OK` |
| `a3_unif_500x500` | $500 \times 500$ | `uniform` | **4.05x** | 1.278 | 5.181 | 1.980 | 7.920 | $1.313 \pm 0.171$ | $5.298 \pm 0.414$ | 16720.22 | `OK` |
| `a3_ties_500x500` | $500 \times 500$ | `integer_ties` | **1.68x** | 0.875 | 1.478 | 1.472 | 4.324 | $0.888 \pm 0.0662$ | $1.487 \pm 0.0462$ | 0.00 | `OK` |
| `a3_geom_500x500` | $500 \times 500$ | `geometric` | **1.56x** | 5.493 | 8.392 | 6.135 | 10.237 | $5.993 \pm 2.336$ | $9.146 \pm 2.642$ | 1396753.69 | `OK` |
| `a3_wide_250x1000` | $250 \times 1000$ | `wide` | **2.24x** | 0.367 | 0.813 | 0.785 | 3.776 | $0.371 \pm 0.0254$ | $0.831 \pm 0.0613$ | 2515.07 | `OK` |
| `a3_tall_1000x250` | $1000 \times 250$ | `tall` | **2.12x** | 0.427 | 1.003 | 1.005 | 3.976 | $0.468 \pm 0.0651$ | $0.987 \pm 0.0254$ | 2394.37 | `OK` |
| `a3_unif_1000x1000` | $1000 \times 1000$ | `uniform` | **4.64x** | 6.435 | 29.161 | 8.133 | 41.070 | $6.196 \pm 0.490$ | $28.740 \pm 2.385$ | 16203.23 | `OK` |
| `a3_unif_2000x2000` | $2000 \times 2000$ | `uniform` | **4.39x** | 35.551 | 150.337 | 46.469 | 198.431 | $34.755 \pm 3.544$ | $152.099 \pm 7.380$ | 16450.52 | `OK` |
<!-- END GENERATED:ASSIGN_PIPELINE_TABLE -->

### 6.3 LSAP Scalar vs. `GOEXPERIMENT=simd` (`AllAbsLE64`, `MinReducedSkip64`, `InitReducedRow64`, and `Min2ReducedRow64`)

<!-- BEGIN GENERATED:ASSIGN_SIMD_SUMMARY -->
- **Negative controls** (`max(rows, cols) < 32` with no `>= 8x8` tall transpose and either fused square `Minimize` non-sparse path or `rows * cols < 32`, so no AVX2 kernel runs): 2 of 3 have a 95% interval excluding 1.
- **Instances where AVX2 kernels run** (`max(rows, cols) >= 32`, tall `rows > cols` with `>= 8x8`, or fallback `AllAbsLE64`/`ValidateAndNegate64` at `rows * cols >= 32`): 15 faster, 1 slower, 3 with no detectable effect, out of 19.
<!-- END GENERATED:ASSIGN_SIMD_SUMMARY -->

<!-- BEGIN GENERATED:ASSIGN_SIMD_TABLE -->
| Problem ID | Shape ($m \times n$) | `max(m, n)` | AVX2 kernels reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | :---: | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `a1_canon_4x4` | $4 \times 4$ | 4 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.89x [0.83x-0.96x] | 0.0004 | 0.0005 | 11 |
| `a1_unif_10x10` | $10 \times 10$ | 10 | no (control) | identical source | 0.97x [0.92x-1.02x] | 0.0015 | 0.0017 | 11 |
| `a1_ties_20x20` | $20 \times 20$ | 20 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.90x [0.83x-0.97x] | 0.0035 | 0.0039 | 11 |
| `a1_wide_16x32` | $16 \times 32$ | 32 | possible | SIMD faster | 1.06x [1.04x-1.08x] | 0.0035 | 0.0034 | 11 |
| `a1_tall_32x16` | $32 \times 16$ | 32 | possible | no detectable effect | 1.11x [0.99x-1.24x] | 0.0037 | 0.0033 | 11 |
| `a1_sparse_24x24` | $24 \times 24$ | 24 | possible | SIMD slower | 0.93x [0.87x-0.99x] | 0.0063 | 0.0066 | 11 |
| `a2_unif_64x64` | $64 \times 64$ | 64 | possible | SIMD faster | 1.21x [1.17x-1.25x] | 0.0283 | 0.0232 | 11 |
| `a2_unif_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.59x [1.02x-2.47x] | 0.0524 | 0.0432 | 11 |
| `a2_ties_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.49x [1.19x-1.87x] | 0.0475 | 0.0303 | 11 |
| `a2_geom_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.72x [1.66x-1.77x] | 0.141 | 0.0810 | 11 |
| `a2_rank1_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.25x [1.19x-1.32x] | 0.0627 | 0.0494 | 11 |
| `a2_wide_80x200` | $80 \times 200$ | 200 | possible | no detectable effect | 1.14x [0.90x-1.43x] | 0.0350 | 0.0286 | 11 |
| `a2_tall_200x80` | $200 \times 80$ | 200 | possible | SIMD faster | 1.33x [1.12x-1.59x] | 0.0403 | 0.0292 | 11 |
| `a2_max_128x128` | $128 \times 128$ | 128 | possible | SIMD faster | 1.40x [1.23x-1.60x] | 0.0833 | 0.0554 | 11 |
| `a2_unif_256x256` | $256 \times 256$ | 256 | possible | SIMD faster | 1.61x [1.50x-1.73x] | 0.344 | 0.202 | 11 |
| `a3_unif_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 1.73x [1.56x-1.92x] | 1.278 | 0.714 | 5 |
| `a3_ties_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.46x [2.31x-2.61x] | 0.875 | 0.358 | 5 |
| `a3_geom_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.43x [2.16x-2.74x] | 5.493 | 2.047 | 5 |
| `a3_wide_250x1000` | $250 \times 1000$ | 1000 | possible | SIMD faster | 1.80x [1.64x-1.99x] | 0.367 | 0.202 | 5 |
| `a3_tall_1000x250` | $1000 \times 250$ | 1000 | possible | SIMD faster | 1.57x [1.33x-1.84x] | 0.427 | 0.309 | 5 |
| `a3_unif_1000x1000` | $1000 \times 1000$ | 1000 | possible | SIMD faster | 1.54x [1.35x-1.74x] | 6.435 | 4.019 | 5 |
| `a3_unif_2000x2000` | $2000 \times 2000$ | 2000 | possible | no detectable effect | 1.11x [0.95x-1.30x] | 35.551 | 30.601 | 5 |
<!-- END GENERATED:ASSIGN_SIMD_TABLE -->

## 7. Production Binary Footprint and Linker Dead-Code Elimination

Standalone `CGO_ENABLED=0` binaries compiled across the four canonical `goblin/assign` and `goblin` build profiles (`bench/results/goblin_binary_size.json`), verifying that unreferenced `WithCertified`, `WithVIPRTrace`, `encoding/json`, and (in `goblin/assign`) `math/big` symbols are eliminated by the Go linker:

<!-- BEGIN GENERATED:BINARY_SIZE_TABLE -->
| Profile | Default Raw / Stripped (KiB) | `GOEXPERIMENT=simd` Raw / Stripped (KiB) | Stripped Delta vs. Default | `goblin` Text (KiB) | `math/big` Syms | `encoding/json` Syms | `VIPR` Syms | `Certif` Syms |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `assign` default (`LinearSum` + `SolveInto`) | 2822.7 / **1768.2** | 2858.1 / **1832.2** | baseline | 118.7 | `0` | `0` | `0` | `0` |
| `assign` certified (`+ assign.WithCertified(true)`) | 2942.9 / **1844.2** | 2980.7 / **1916.2** | +76.0 KiB (+4.3%) | 177.2 | `0` | `0` | `0` | `17` |
| `goblin` default (`Model.Solve`, `DefaultOptions`) | 5920.8 / **3780.2** | 5804.8 / **3800.2** | baseline | 1170.9 | `130` | `0` | `0` | `0` |
| `goblin` certified + VIPR (`+ WithCertified + WithVIPRTrace`) | 7433.7 / **4808.2** | 7293.7 / **4824.2** | +1028.0 KiB (+27.2%) | 1777.5 | `159` | `0` | `225` | `21` |
<!-- END GENERATED:BINARY_SIZE_TABLE -->

## 8. Combinatorial Group-Item Allocation (Automatic `Model.Solve` Dispatch vs. Pure Branch-and-Cut)

The 13-family combinatorial MAD corpus (`testdata/mad_corpus/manifest.json`; 131 randomized trials across the `pmad_base_g10_i2` base instance with exact Trial-0 optimum `24137`, 8 PMAD families across $G \in \{6, 10, 20\}$, $I \in \{4..12\}$, and $\lambda \in \{0.25, 1.0\}$, plus 4 random-weight controls) evaluates default `Model.Solve` (automatic algebraic MAD detection routed to `internal/mad`, alongside internal `StrategyDP` and `StrategyBruteForce` breakdowns when DFS states are at most `250,000`) against 250 ms-capped pure Branch-and-Cut (`WithCombinatorialSearch(false)` on `BackendGo`, in-process `BackendCBC`, and Python `PuLP + CBC` subprocess execution) with `1e-9` combinatorial parity and `[BestBound, Incumbent]` containment.

### 8.1 Aggregate Combinatorial MAD Summary

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Auto Trial (Med) Sum (ms) | DP Trial (Med) Sum (ms) | DFS Trial (Med) Sum (ms) | MILP Go Trial (Med) Sum (ms) [Opt] | In-Process CBC Trial (Med) Sum (ms) [Opt] | Python PuLP+CBC Trial (Med) Sum (ms) [Opt] | Equal-Family `MILP Go / Auto` [95% CI] | Equal-Family `CBC / Auto` [95% CI] | Equal-Family `Python / Auto` [95% CI] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| PMAD base (`G = 10, I = 2`) | 1 (11) | 0.376 (0.0342) | 0.106 (0.0097) | 1.017 (0.0900) | 913.9 (16.6) [8/11] | 738.0 (67.1) [11/11] | 1782.0 (195.1) [11/11] | **824.9x** | **1784.1x** | **3904.6x** |
| PMAD small & medium (`I <= 10`) | 6 (66) | 114.359 (9.838) | 113.687 (9.261) | 415.658 (37.623) [2/6] | 15738.9 (1500.6) [8/66] | 12993.2 (1184.5) [25/66] | 16161.1 (1466.5) [23/66] | **377.6x** [68.0x-2097.1x] | **280.4x** [71.9x-1094.0x] | **384.4x** [77.9x-1896.7x] |
| PMAD large (`I = 12`) | 2 (10) | 328.354 (65.123) | 332.308 (64.868) | skip (>250k) | 2501.8 (500.3) [0/10] | 2553.1 (510.6) [0/10] | 2765.3 (553.3) [0/10] | **8.1x** [0.1x-808.6x] | **8.3x** [0.1x-697.2x] | **9.0x** [0.1x-566.0x] |
| Random-weight MAD controls (`I <= 12`) | 4 (44) | 5.487 (0.487) | 4.426 (0.400) | 307.904 (27.795) | 2282.6 (271.8) [39/44] | 4008.4 (380.5) [34/44] | 5157.4 (517.1) [34/44] | **112.9x** [19.1x-667.9x] | **559.1x** [266.5x-1172.9x] | **1061.4x** [520.4x-2165.0x] |
| **All 13 combinatorial MAD families** | 13 (131) | 448.577 (75.483) | 450.527 (74.539) | 724.580 (65.508) [7/13] | 21437.2 (2289.4) [55/131] | 20292.7 (2142.6) [70/131] | 25865.8 (2732.0) [68/131] | **153.2x** [49.0x-479.0x] | **232.6x** [78.3x-691.2x] | **352.3x** [102.6x-1209.9x] |
<!-- END GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->

### 8.2 Full 13-Family Combinatorial MAD Pipeline Comparison

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
| Problem ID | $G \times I \times T$ | $\lambda$ | Auto Strategy | Auto Med (ms) | DP Med (ms) | DFS Med (ms) | MILP Go 250 ms | In-Process CBC 250 ms | Python PuLP+CBC 250 ms | Trial 0 Obj | Parity |
| :--- | :---: | ---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `pmad_base_g10_i2` | $10 \times 2 \times 6$ | 1.00 | `DP` | 0.0342 | 0.0097 | 0.0900 | 16.60 (8/11 opt) | 67.08 (`Optimal`) | 195.11 (`Optimal`) | 24137.0 | `OK` |
| `pmad_g6_i6_lam025` | $6 \times 6 \times 6$ | 0.25 | `DP` | 0.119 | 0.0912 | 28.093 | 250.03 (5/11 opt) | 110.27 (`Optimal`) | 188.16 (`Optimal`) | 13259.5 | `OK` |
| `pmad_g6_i10_lam10` | $6 \times 10 \times 6$ | 1.00 | `DP` | 3.423 | 3.117 | skip (>250k) | 250.13 (`TimeLimit`) | 252.70 (`TimeLimit`) | 274.86 (`TimeLimit`) | 14018.0 | `OK` |
| `pmad_g6_i12_lam025` | $6 \times 12 \times 6$ | 0.25 | `DP` | 20.787 | 20.928 | skip (>250k) | 250.08 (`TimeLimit`) | 251.73 (`TimeLimit`) | 266.48 (`TimeLimit`) | 9787.0 | `OK` |
| `pmad_g10_i4_lam025` | $10 \times 4 \times 6$ | 0.25 | `DP` | 0.0777 | 0.0362 | 9.529 | 250.06 (3/11 opt) | 60.82 (`Optimal`) | 150.60 (`Optimal`) | 23954.0 | `OK` |
| `pmad_g10_i8_lam10` | $10 \times 8 \times 6$ | 1.00 | `DP` | 0.803 | 0.772 | skip (>250k) | 250.10 (`TimeLimit`) | 253.53 (2/11 opt) | 282.52 (`TimeLimit`) | 21928.0 | `OK` |
| `pmad_g10_i10_lam025` | $10 \times 10 \times 6$ | 0.25 | `DP` | 5.088 | 4.975 | skip (>250k) | 250.19 (`TimeLimit`) | 252.83 (1/11 opt) | 283.64 (1/11 opt) | 22570.0 | `OK` |
| `pmad_g20_i6_lam10` | $20 \times 6 \times 6$ | 1.00 | `DP` | 0.326 | 0.269 | skip (>250k) | 250.13 (`TimeLimit`) | 254.33 (`TimeLimit`) | 286.74 (`TimeLimit`) | 43530.0 | `OK` |
| `pmad_g20_i12_lam10` | $20 \times 12 \times 6$ | 1.00 | `DP` | 44.336 | 43.940 | skip (>250k) | 250.26 (`TimeLimit`) | 258.86 (`TimeLimit`) | 286.81 (`TimeLimit`) | 38256.0 | `OK` |
| `mad_comb_rand_g2_i4` | $2 \times 4 \times 6$ | 0.00 | `BruteForce` | 0.0192 | 0.0044 | 0.0023 | 0.60 (`Optimal`) | 11.51 (`Optimal`) | 35.44 (`Optimal`) | 4601.0 | `OK` |
| `mad_comb_rand_g2_i8` | $2 \times 8 \times 6$ | 0.00 | `BruteForce` | 0.0405 | 0.0333 | 0.0201 | 3.16 (`Optimal`) | 13.29 (`Optimal`) | 47.39 (`Optimal`) | 5975.0 | `OK` |
| `mad_comb_rand_g3_i9` | $3 \times 9 \times 6$ | 0.00 | `DP` | 0.0710 | 0.0471 | 0.263 | 18.98 (`Optimal`) | 104.32 (`Optimal`) | 169.36 (`Optimal`) | 7720.0 | `OK` |
| `mad_comb_rand_g4_i12` | $4 \times 12 \times 6$ | 0.00 | `DP` | 0.357 | 0.315 | 27.510 | 249.09 (6/11 opt) | 251.34 (1/11 opt) | 264.89 (1/11 opt) | 7905.0 | `OK` |
<!-- END GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
