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
- **Unified telemetry source**: fingerprint `b25a374a6bd8e1d2` (working tree on top of commit `2f78a50ab4ee6bc6791fd5d9a1daf415fdaca155`), Go toolchains default `go1.27.3-X:nodwarf5` and SIMD `go1.27.3-X:simd`, Linux kernel `6.18.64-gentoo-r1-x86_64`; the documentation gate rejects any telemetry file whose commit, fingerprint, toolchain SIMD mode, or kernel differs.
- **CPU affinity**: goblin `14`; Python + CBC `14`; Python + SciPy `14`.
- **Python MILP reference**: PuLP `4.2.0`, `CBC devel (git:c1c171ec)` (`cbc`, SHA-256 `0be2af228dd0056d`, `ratioGap=1e-6`, `allowableGap=1e-6`).
- **Python LSAP reference**: SciPy `1.18.1` (`scipy.optimize.linear_sum_assignment`, C++ `rectangular_lsap`), NumPy `2.5.4`.
- **CBC subprocess spawn floor**: 7.60 ms median on a 1-variable MILP and 7.67 ms median on a 1-variable LP (measured separately for provenance; summary tables report unadjusted wall times and paired ratios without floor subtraction).
- **goblin `WithCBC()` backend**: COIN-OR CBC/CLP `devel` (commit `c1c171ec`, vendored in `third_party/Cbc` and built with `-O3 -DNDEBUG`), linked in-process through `cgo` when built with `-tags cbc` (`gb.WithCBC()`). Both Python `PuLP + CBC` and in-process `BackendCBC` run the same `c1c171ec` solver stack at matching `1e-6` relative and absolute MIP gap tolerances; untouched default settings map `MaxCutPasses` to `passC = 30` on `BackendCBC`, neither backend caps nodes by default, and both honor explicit `WithMaxNodes` and `WithMaxCutPasses` overrides.
<!-- END GENERATED:PROVENANCE -->

## 2. Aggregate Workload Tier Summary

Tier 1 micro-models are dominated by Python subprocess spawn overhead, and the planted-gap MAD family is constructed so that root heuristics close the gap without branching; the bold row isolates solver-dominated Tier 2 and Tier 3 non-planted MILPs across paired trial instances.

<!-- BEGIN GENERATED:TIER_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `Py / Go` GeoMean [Clustered 95% CI] | Pooled Trial `Py / Go` | Equal-Family `Go / CBC` | `Go` Trial (Med) Sum (ms) | `CBC` Trial (Med) Sum (ms) | `Py` Trial (Med) Sum (ms) | Per-Instance `Py / Go` Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Canonical micro-models (`N <= 26`, spawn-dominated) | 10 (110) | **470.69x** [202.61x-1093.49x] | 470.69x | 0.05x | 8.8 (0.7) | 151.7 (14.4) | 1250.5 (116.9) | 719.99x [41.90x-3167.25x] |
| Tier 2: Target p90 MILPs (`30 <= N <= 84`) | 13 (143) | **20.59x** [12.60x-33.66x] | 20.59x | 0.18x | 555.8 (35.8) | 1718.3 (153.3) | 4679.1 (443.7) | 25.84x [1.35x-185.21x] |
| Tier 3: Large tail MILPs (`145 <= N <= 4036`) | 8 (40) | **10.10x** [4.57x-22.31x] | 10.10x | 0.27x | 911.7 (170.1) | 2545.2 (518.5) | 6510.0 (1131.9) | 10.09x [1.08x-64.99x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **13.08x** [7.65x-22.38x] | 14.55x | 0.22x | 1132.6 (157.1) | 2923.4 (382.2) | 7174.1 (1033.1) | 13.03x [1.35x-185.21x] |
| Tier 3 non-MAD MILPs | 4 (20) | **7.36x** [1.27x-42.64x] | 7.36x | 0.30x | 586.5 (122.1) | 1263.4 (233.8) | 2901.4 (625.8) | 5.25x [1.47x-64.99x] |
| Planted-gap MAD family (zero root LP gap by design) | 8 (64) | **28.34x** [12.28x-65.39x] | 37.06x | 0.18x | 335.8 (48.9) | 1352.6 (290.8) | 4140.2 (554.1) | 39.17x [1.08x-173.86x] |
| Random-weight MAD (negative controls) | 3 (33) | **16.57x** [0.74x-368.60x] | 16.57x | 0.19x | 325.8 (21.3) | 960.2 (96.6) | 2316.7 (254.3) | 15.70x [1.35x-117.99x] |
| All non-planted families (Tiers 1-3) | 23 (229) | **56.06x** [22.52x-139.54x] | 69.36x | 0.12x | 1140.4 (157.7) | 3062.7 (395.5) | 8299.5 (1138.4) | 44.95x [1.35x-3167.25x] |
| All 31 synthetic corpus families | 31 (293) | **47.01x** [23.47x-94.17x] | 60.49x | 0.13x | 1476.2 (206.7) | 4415.3 (686.3) | 12439.7 (1692.5) | 42.15x [1.08x-3167.25x] |
<!-- END GENERATED:TIER_SUMMARY_TABLE -->

### 2.1 Pure-Go vs. In-Process C++ CBC Aggregate Summary

Comparing `BackendGo` directly against in-process `BackendCBC` removes Python MPS formatting and subprocess spawn overhead across the same five workload subsets:

<!-- BEGIN GENERATED:CBC_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `BackendCBC / BackendGo` Total [Clustered 95% CI] | Equal-Family `BackendCBC / BackendGo` Solve [Clustered 95% CI] | `BackendGo` Trial (Med) Sum (ms) | `BackendCBC` Trial (Med) Sum (ms) | Per-Instance `CBC / Go` Total Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Micro-models (`N <= 26`) | 10 (110) | **21.78x** [8.69x-54.62x] | **41.75x** [13.14x-132.67x] | 8.8 (0.7) | 151.7 (14.4) | 16.60x [2.83x-139.87x] |
| Tier 2: Medium MILPs (`30 <= N <= 84`) | 13 (143) | **5.44x** [3.97x-7.45x] | **6.06x** [4.22x-8.70x] | 555.8 (35.8) | 1718.3 (153.3) | 5.31x [0.54x-46.07x] |
| Tier 3: Large MILPs (`145 <= N <= 4036`) | 8 (40) | **3.74x** [2.06x-6.81x] | **4.10x** [2.17x-7.74x] | 911.7 (170.1) | 2545.2 (518.5) | 3.55x [0.38x-14.14x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **4.64x** [3.13x-6.88x] | **4.87x** [3.18x-7.46x] | 1132.6 (157.1) | 2923.4 (382.2) | 4.99x [0.54x-46.07x] |
| All 31 synthetic families | 31 (293) | **7.73x** [5.11x-11.69x] | **10.21x** [6.03x-17.29x] | 1476.2 (206.7) | 4415.3 (686.3) | 6.72x [0.38x-139.87x] |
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
| `t1_std_lp` | 3 | 3 | **791.5x** [530.0x-1048.2x] | 0.01 | 8.12 | 0.00 | 8.04 | 0.005 | 0.077 | `OK` |
| `t1_std_lp_max` | 3 | 3 | **812.0x** [633.7x-1209.3x] | 0.01 | 8.09 | 0.00 | 8.02 | 0.006 | 0.077 | `OK` |
| `t1_std_mip` | 3 | 3 | **985.1x** [782.5x-1341.8x] | 0.01 | 9.15 | 0.00 | 9.08 | 0.004 | 0.076 | `OK` |
| `t1_mip_float_obj` | 3 | 3 | **1229.2x** [1033.8x-1358.0x] | 0.01 | 9.38 | 0.00 | 9.31 | 0.003 | 0.079 | `OK` |
| `t1_whiskas` | 6 | 5 | **706.3x** [577.3x-844.8x] | 0.01 | 7.85 | 0.01 | 7.74 | 0.005 | 0.103 | `OK` |
| `t1_furniture` | 2 | 3 | **335.7x** [96.5x-1348.0x] | 0.02 | 9.05 | 0.02 | 8.98 | 0.004 | 0.070 | `OK` |
| `t1_knapsack_12` | 12 | 3 | **113.7x** [50.8x-368.4x] | 0.11 | 10.67 | 0.10 | 10.55 | 0.008 | 0.107 | `OK` |
| `t1_infeasible_mip` | 2 | 1 | **2654.5x** [1932.4x-3167.2x] | 0.00 | 7.76 | 0.00 | 7.69 | 0.002 | 0.066 | `OK` |
| `t1_mad_g2_i4` | 26 | 34 | **138.8x** [78.0x-173.9x] | 0.07 | 11.54 | 0.04 | 11.28 | 0.028 | 0.248 | `OK` |
| `t1_mad_rand_g2_i4` | 26 | 34 | **69.1x** [41.9x-118.0x] | 0.49 | 35.27 | 0.47 | 34.99 | 0.026 | 0.248 | `OK` |
| `t2_mkp_30` | 30 | 6 | **11.1x** [5.3x-23.3x] | 2.45 | 28.93 | 2.44 | 28.75 | 0.024 | 0.191 | `OK` |
| `t2_mkp_50` | 50 | 8 | **6.1x** [2.9x-36.0x] | 5.17 | 22.31 | 5.13 | 22.03 | 0.034 | 0.286 | `OK` |
| `t2_cflp_36` | 36 | 11 | **58.2x** [24.8x-185.2x] | 0.18 | 10.57 | 0.16 | 10.38 | 0.019 | 0.189 | `OK` |
| `t2_cflp_49` | 49 | 13 | **31.6x** [18.8x-79.2x] | 0.43 | 11.93 | 0.38 | 11.70 | 0.042 | 0.230 | `OK` |
| `t2_gap_45` | 45 | 13 | **20.9x** [5.1x-75.8x] | 0.91 | 15.79 | 0.88 | 15.57 | 0.022 | 0.220 | `OK` |
| `t2_lotsizing_48` | 48 | 32 | **12.0x** [5.0x-32.1x] | 3.71 | 70.87 | 3.68 | 70.62 | 0.035 | 0.253 | `OK` |
| `t2_binpack_44` | 44 | 14 | **14.0x** [5.8x-26.8x] | 1.06 | 14.79 | 1.04 | 14.59 | 0.025 | 0.214 | `OK` |
| `t2_setcover_50` | 50 | 20 | **51.4x** [6.7x-153.1x] | 0.21 | 13.10 | 0.17 | 12.76 | 0.036 | 0.340 | `OK` |
| `t2_mad_g2_i8` | 34 | 38 | **49.9x** [36.6x-60.9x] | 0.24 | 10.81 | 0.17 | 10.49 | 0.050 | 0.310 | `OK` |
| `t2_mad_g3_i9` | 54 | 54 | **45.2x** [25.8x-59.0x] | 0.24 | 11.98 | 0.15 | 11.52 | 0.086 | 0.453 | `OK` |
| `t2_mad_g4_i12` | 84 | 72 | **36.1x** [33.0x-41.5x] | 0.38 | 13.63 | 0.30 | 12.98 | 0.080 | 0.663 | `OK` |
| `t2_mad_rand_g2_i8` | 34 | 38 | **9.7x** [3.6x-26.4x] | 3.34 | 49.01 | 3.25 | 48.69 | 0.043 | 0.314 | `OK` |
| `t2_mad_rand_g3_i9` | 54 | 54 | **6.8x** [1.3x-29.4x] | 17.47 | 169.98 | 17.40 | 169.53 | 0.068 | 0.450 | `OK` |
| `t3_mkp_200` | 200 | 8 | **4.3x** [3.2x-5.5x] | 24.70 | 117.58 | 24.61 | 116.97 | 0.094 | 0.620 | `OK` |
| `t3_cflp_300` | 300 | 34 | **31.6x** [7.6x-65.0x] | 6.68 | 265.01 | 6.57 | 264.07 | 0.123 | 0.938 | `OK` |
| `t3_lotsizing_504` | 504 | 336 | **2.4x** [1.5x-4.2x] | 82.77 | 159.95 | 82.55 | 158.06 | 0.257 | 1.900 | `OK` |
| `t3_sched_1000` | 1000 | 100 | **8.8x** [4.1x-14.9x] | 7.99 | 83.28 | 7.64 | 80.28 | 0.322 | 2.858 | `OK` |
| `t3_mad_g5_i20` | 145 | 95 | **33.9x** [26.0x-40.7x] | 0.59 | 19.95 | 0.44 | 18.84 | 0.144 | 1.139 | `OK` |
| `t3_mad_g6_i30` | 234 | 120 | **19.2x** [12.0x-26.6x] | 1.10 | 21.08 | 0.85 | 19.14 | 0.217 | 1.845 | `OK` |
| `t3_mad_g10_i100` | 1090 | 250 | **5.6x** [1.1x-15.2x] | 9.59 | 65.92 | 8.24 | 56.37 | 1.254 | 8.915 | `OK` |
| `t3_mad_g4_i1000` | 4036 | 1060 | **10.2x** [4.3x-24.5x] | 36.73 | 399.18 | 31.26 | 359.75 | 4.718 | 39.516 | `OK` |
<!-- END GENERATED:FULL_PIPELINE_TABLE -->

## 4. Scalar vs. `GOEXPERIMENT=simd` Build

Ratios are geometric means of per-trial `scalar / SIMD` solve times over the same instances, with 95% t-intervals on the log ratios. "Reachable" is a necessary condition only: the AVX2 `Dot64`/`Axpy64`/`Scale64` paths need a slice of length at least 32, which requires `n + m >= 32`.

<!-- BEGIN GENERATED:SIMD_SUMMARY -->
- **Negative controls** (`n + m < 32`, no AVX2 kernel can run): 4 of 8 have a 95% interval excluding 1. Observed shifts on these micro-models reflect binary code layout and run-to-run variance under `GOEXPERIMENT=simd`, not vector execution.
- **Instances where AVX2 can run**: 4 faster, 6 slower, 13 with no detectable effect, out of 23.
<!-- END GENERATED:SIMD_SUMMARY -->

<!-- BEGIN GENERATED:SIMD_EFFECT_TABLE -->
| Problem ID | `n + m` | AVX2 `Dot64`/`Axpy64` reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `t1_std_lp` | 6 | no (control) | identical source | 0.98x [0.87x-1.10x] | 0.005 | 0.004 | 11 |
| `t1_std_lp_max` | 6 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.97x [0.95x-0.98x] | 0.004 | 0.004 | 11 |
| `t1_std_mip` | 6 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.85x [0.77x-0.94x] | 0.005 | 0.006 | 11 |
| `t1_mip_float_obj` | 6 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.94x [0.93x-0.95x] | 0.004 | 0.004 | 11 |
| `t1_whiskas` | 11 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.92x [0.90x-0.94x] | 0.005 | 0.006 | 11 |
| `t1_furniture` | 5 | no (control) | identical source | 0.96x [0.89x-1.03x] | 0.016 | 0.017 | 11 |
| `t1_knapsack_12` | 15 | no (control) | identical source | 0.96x [0.93x-1.00x] | 0.102 | 0.108 | 11 |
| `t1_infeasible_mip` | 3 | no (control) | identical source | 1.00x [0.96x-1.04x] | 0.000 | 0.000 | 11 |
| `t1_mad_g2_i4` | 60 | possible | no detectable effect | 1.01x [0.97x-1.07x] | 0.045 | 0.044 | 11 |
| `t1_mad_rand_g2_i4` | 60 | possible | SIMD slower | 0.89x [0.87x-0.92x] | 0.466 | 0.516 | 11 |
| `t2_mkp_30` | 36 | possible | no detectable effect | 1.02x [0.97x-1.08x] | 2.437 | 2.449 | 11 |
| `t2_mkp_50` | 58 | possible | SIMD slower | 0.96x [0.94x-0.97x] | 5.130 | 5.421 | 11 |
| `t2_cflp_36` | 47 | possible | SIMD slower | 0.98x [0.97x-1.00x] | 0.156 | 0.162 | 11 |
| `t2_cflp_49` | 62 | possible | no detectable effect | 0.99x [0.77x-1.27x] | 0.376 | 0.356 | 11 |
| `t2_gap_45` | 58 | possible | no detectable effect | 0.93x [0.80x-1.08x] | 0.881 | 1.096 | 11 |
| `t2_lotsizing_48` | 80 | possible | no detectable effect | 0.99x [0.95x-1.03x] | 3.678 | 3.851 | 11 |
| `t2_binpack_44` | 58 | possible | SIMD slower | 0.89x [0.82x-0.96x] | 1.040 | 1.209 | 11 |
| `t2_setcover_50` | 70 | possible | SIMD slower | 0.89x [0.80x-1.00x] | 0.168 | 0.171 | 11 |
| `t2_mad_g2_i8` | 72 | possible | SIMD faster | 1.29x [1.16x-1.42x] | 0.172 | 0.132 | 11 |
| `t2_mad_g3_i9` | 108 | possible | SIMD faster | 1.16x [1.03x-1.31x] | 0.154 | 0.141 | 11 |
| `t2_mad_g4_i12` | 156 | possible | no detectable effect | 1.01x [0.98x-1.03x] | 0.302 | 0.295 | 11 |
| `t2_mad_rand_g2_i8` | 72 | possible | no detectable effect | 0.97x [0.92x-1.02x] | 3.251 | 3.799 | 11 |
| `t2_mad_rand_g3_i9` | 108 | possible | no detectable effect | 1.01x [1.00x-1.03x] | 17.402 | 17.648 | 11 |
| `t3_mkp_200` | 208 | possible | no detectable effect | 1.01x [0.93x-1.09x] | 24.612 | 23.514 | 5 |
| `t3_cflp_300` | 334 | possible | no detectable effect | 1.03x [0.99x-1.07x] | 6.565 | 6.281 | 5 |
| `t3_lotsizing_504` | 840 | possible | SIMD faster | 1.03x [1.00x-1.06x] | 82.548 | 78.109 | 5 |
| `t3_sched_1000` | 1100 | possible | no detectable effect | 1.01x [0.96x-1.07x] | 7.642 | 7.625 | 5 |
| `t3_mad_g5_i20` | 240 | possible | no detectable effect | 0.83x [0.53x-1.32x] | 0.443 | 0.442 | 5 |
| `t3_mad_g6_i30` | 354 | possible | SIMD slower | 0.93x [0.87x-1.00x] | 0.848 | 0.907 | 5 |
| `t3_mad_g10_i100` | 1340 | possible | no detectable effect | 1.06x [0.94x-1.19x] | 8.242 | 7.568 | 5 |
| `t3_mad_g4_i1000` | 5096 | possible | SIMD faster | 1.08x [1.00x-1.16x] | 31.259 | 28.665 | 5 |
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
| `t1_whiskas` | **0.01** (1 / 0) | 0.01 (1 / 0) | 0.00 (1) | 0.00 (1) | 0.003 | 0.52 | 0.52 |
| `t1_furniture` | **0.02** (1 / 0) | 0.01 (1 / 0) | 0.01 (1) | 0.01 (1) | 0.003 | 1075.00 | 1075.00 |
| `t1_knapsack_12` | **0.10** (1 / 8) | 0.12 (2 / 8) | 0.16 (18) | 0.25 (35) | 0.008 | 513.24 | 578.65 |
| `t1_infeasible_mip` | **0.00** (0 / 0) | 0.00 (0 / 0) | 0.00 (0) | 0.00 (0) | 0.001 | 0.00 | 1.50 |
| `t1_mad_g2_i4` | **0.04** (1 / 0) | 0.07 (1 / 0) | 0.08 (1) | 0.60 (4) | 0.091 | 2400.00 | 2400.00 |
| `t1_mad_rand_g2_i4` | **0.47** (2 / 0) | 0.61 (12 / 0) | 0.56 (12) | 0.79 (109) | 0.108 | 4601.00 | 4257.00 |
| `t2_mkp_30` | **2.44** (5 / 9) | 3.25 (40 / 9) | 1.20 (51) | 1.11 (61) | 0.029 | 1917.24 | 1966.92 |
| `t2_mkp_50` | **5.13** (1 / 4) | 15.36 (2 / 4) | 5.90 (118) | 5.52 (111) | 0.049 | 2620.01 | 2648.37 |
| `t2_cflp_36` | **0.16** (1 / 2) | 0.25 (3 / 2) | 0.19 (7) | 0.19 (7) | 0.027 | 801.17 | 781.97 |
| `t2_cflp_49` | **0.38** (1 / 10) | 0.65 (4 / 10) | 0.42 (9) | 0.32 (9) | 0.040 | 909.02 | 827.30 |
| `t2_gap_45` | **0.88** (1 / 9) | 0.42 (1 / 9) | 1.84 (41) | 2.36 (60) | 0.030 | 195.18 | 178.04 |
| `t2_lotsizing_48` | **3.68** (2 / 37) | 8.10 (25 / 37) | 3.67 (162) | 3.86 (199) | 0.063 | 2245.81 | 2052.34 |
| `t2_binpack_44` | **1.04** (2 / 6) | 1.67 (5 / 6) | 10.08 (772) | 30.00 (1941) | 0.029 | 30.32 | 29.30 |
| `t2_setcover_50` | **0.17** (1 / 6) | 0.39 (2 / 6) | 0.69 (6) | 0.67 (6) | 0.033 | 58.10 | 56.84 |
| `t2_mad_g2_i8` | **0.17** (1 / 0) | 1.06 (8 / 0) | 0.81 (8) | 0.80 (9) | 0.117 | 2400.00 | 2400.00 |
| `t2_mad_g3_i9` | **0.15** (1 / 0) | 0.13 (2 / 0) | 0.13 (2) | 2.82 (13) | 0.269 | 4800.00 | 4800.00 |
| `t2_mad_g4_i12` | **0.30** (1 / 0) | 3.47 (22 / 0) | 3.19 (22) | 5.77 (23) | 0.371 | 8000.00 | 8000.00 |
| `t2_mad_rand_g2_i8` | **3.25** (43 / 0) | 3.16 (112 / 0) | 3.08 (112) | 3.87 (45) | 0.160 | 5975.00 | 5894.00 |
| `t2_mad_rand_g3_i9` | **17.40** (196 / 0) | 33.60 (188 / 0) | 33.32 (188) | 88.14 (682) | 0.292 | 7720.00 | 6060.00 |
| `t3_mkp_200` | **24.61** (250 / 14) | 112.92 (1135 / 16) | 238.34 (5000, `NodeLimit`) | 218.13 (5000, `NodeLimit`) | 0.142 | 12906.80 | 12955.46 |
| `t3_cflp_300` | **6.57** (1 / 28) | 19.53 (54 / 34) | 9.94 (116) | 9.45 (118) | 0.178 | 2187.30 | 2081.53 |
| `t3_lotsizing_504` | **82.55** (2 / 206) | 121.43 (376 / 206) | 250.06 (2741, `TimeLimit`) | 250.05 (2831, `TimeLimit`) | 0.734 | 13120.44 | 10518.99 |
| `t3_sched_1000` | **7.64** (31 / 55) | 29.27 (87 / 53) | 250.03 (1685, `TimeLimit`) | 250.02 (1694, `TimeLimit`) | 0.248 | 46818.28 | 46971.09 |
| `t3_mad_g5_i20` | **0.44** (1 / 0) | 3.51 (17 / 0) | 2.83 (17) | 0.52 (1) | 0.676 | 12000.00 | 12000.00 |
| `t3_mad_g6_i30` | **0.85** (1 / 0) | 9.14 (58 / 0) | 8.50 (58) | 14.36 (74) | 1.603 | 16800.00 | 16800.00 |
| `t3_mad_g10_i100` | **8.24** (2 / 0) | 22.45 (25 / 0) | 20.83 (25) | 250.35 (153, `TimeLimit`) | 2.736 | 88000.00 | 88000.00 |
| `t3_mad_g4_i1000` | **31.26** (1 / 0) | 34.28 (2 / 0) | 31.82 (2) | 250.13 (9, `TimeLimit`) | 59.112 | 208000.00 | 208000.00 |
<!-- END GENERATED:FULL_CHECKPOINT_TABLE -->

## 6. Linear Sum Assignment (`goblin/assign` vs. `scipy.optimize.linear_sum_assignment`)

The 22-family synthetic Linear Sum Assignment corpus (`testdata/assign_corpus/manifest.json`; 11 randomized trials per family for Tiers 1-2 and 5 for Tier 3, 200 instances in total) compares pure-Go `assign.LinearSumFlat` against SciPy's C++ `rectangular_lsap` extension in warm state on bit-identical `float64` cost matrices, timing `linear_sum_assignment` without post-solve NumPy array gather overhead.

### 6.1 Aggregate LSAP Tier Summary

<!-- BEGIN GENERATED:ASSIGN_TIER_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `SciPy Solve / goblin` GeoMean [Clustered 95% CI] | Pooled Trial `SciPy Solve / goblin` | Equal-Family `SciPy Total / goblin` | `goblin` Solve Trial (Med) Sum (ms) | SciPy Solve Trial (Med) Sum (ms) | Per-Instance `SciPy Solve / goblin` Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Micro/Small (`N <= 32`) | 6 (66) | **1.48x** [1.17x-1.87x] | 1.48x | 4.54x | 0.215 (0.0191) | 0.312 (0.0286) | 1.53x [0.83x-2.91x] |
| Tier 2: Medium / Target p90 (`64 <= N <= 256`) | 9 (99) | **3.07x** [1.89x-5.01x] | 3.07x | 3.00x | 9.034 (0.804) | 33.664 (3.034) | 2.74x [1.19x-18.62x] |
| Tier 3: Large Tail (`500 <= N <= 2000`) | 7 (35) | **2.77x** [1.83x-4.20x] | 2.77x | 3.65x | 237.121 (48.089) | 950.695 (188.095) | 2.52x [1.44x-5.61x] |
| Square families ($m = n$) | 16 (146) | **2.74x** [1.99x-3.77x] | 2.70x | 3.83x | 241.611 (48.070) | 973.779 (189.199) | 2.40x [0.93x-18.62x] |
| Rectangular families ($m \neq n$, wide and tall) | 6 (54) | **1.78x** [1.24x-2.55x] | 1.67x | 2.98x | 4.759 (0.842) | 10.892 (1.958) | 1.95x [0.83x-2.78x] |
| Degenerate / structured (ties, rank-1, geometric, sparse) | 7 (65) | **2.35x** [1.12x-4.94x] | 2.51x | 2.99x | 36.246 (6.303) | 65.639 (11.009) | 1.84x [0.93x-18.62x] |
| **All 22 synthetic LSAP families** | 22 (200) | **2.44x** [1.89x-3.13x] | 2.37x | 3.58x | 246.370 (48.912) | 984.671 (191.157) | 2.08x [0.83x-18.62x] |
<!-- END GENERATED:ASSIGN_TIER_SUMMARY_TABLE -->

### 6.2 Full 22-Family LSAP Pipeline Comparison

<!-- BEGIN GENERATED:ASSIGN_PIPELINE_TABLE -->
| Problem ID | Shape ($m \times n$) | Family | Paired `SciPy Solve / goblin` | GoSolve Med (ms) | SciPySolve Med (ms) | GoTotal Med (ms) | SciPyTotal Med (ms) | Go Solve Mean $\pm$ SD (ms) | SciPy Solve Mean $\pm$ SD (ms) | Trial 0 Obj | Parity |
| :--- | :---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `a1_canon_4x4` | $4 \times 4$ | `canonical` | **2.02x** | 0.0005 | 0.0009 | 0.0005 | 0.0116 | $0.0005 \pm 0.0001$ | $0.0010 \pm 0.0002$ | 275.00 | `OK` |
| `a1_unif_10x10` | $10 \times 10$ | `uniform` | **1.41x** | 0.0017 | 0.0023 | 0.0019 | 0.0100 | $0.0016 \pm 0.0004$ | $0.0023 \pm 0.0004$ | 18107.93 | `OK` |
| `a1_ties_20x20` | $20 \times 20$ | `integer_ties` | **1.65x** | 0.0036 | 0.0061 | 0.0045 | 0.0150 | $0.0036 \pm 0.0009$ | $0.0060 \pm 0.0016$ | 4.00 | `OK` |
| `a1_wide_16x32` | $16 \times 32$ | `wide` | **1.11x** | 0.0036 | 0.0039 | 0.0050 | 0.0137 | $0.0035 \pm 0.0007$ | $0.0038 \pm 0.0007$ | 5044.66 | `OK` |
| `a1_tall_32x16` | $32 \times 16$ | `tall` | **1.20x** | 0.0036 | 0.0044 | 0.0052 | 0.0147 | $0.0038 \pm 0.0010$ | $0.0044 \pm 0.0008$ | 2840.65 | `OK` |
| `a1_sparse_24x24` | $24 \times 24$ | `sparse` | **1.66x** | 0.0062 | 0.0110 | 0.0115 | 0.0321 | $0.0066 \pm 0.0020$ | $0.0108 \pm 0.0022$ | 2261.00 | `OK` |
| `a2_unif_64x64` | $64 \times 64$ | `uniform` | **2.57x** | 0.0281 | 0.0688 | 0.0343 | 0.0935 | $0.0268 \pm 0.0072$ | $0.0672 \pm 0.0103$ | 16825.55 | `OK` |
| `a2_unif_100x100` | $100 \times 100$ | `uniform` | **3.20x** | 0.0539 | 0.179 | 0.0815 | 0.230 | $0.0566 \pm 0.0091$ | $0.181 \pm 0.0252$ | 15794.03 | `OK` |
| `a2_ties_100x100` | $100 \times 100$ | `integer_ties` | **2.29x** | 0.0464 | 0.0997 | 0.0678 | 0.148 | $0.0443 \pm 0.0033$ | $0.102 \pm 0.0142$ | 1.00 | `OK` |
| `a2_geom_100x100` | $100 \times 100$ | `geometric` | **1.66x** | 0.140 | 0.221 | 0.158 | 0.259 | $0.147 \pm 0.0463$ | $0.239 \pm 0.0436$ | 610058.93 | `OK` |
| `a2_rank1_100x100` | $100 \times 100$ | `rank1` | **14.18x** | 0.0586 | 0.790 | 0.0740 | 0.867 | $0.0570 \pm 0.0116$ | $0.794 \pm 0.0475$ | 20173201.47 | `OK` |
| `a2_wide_80x200` | $80 \times 200$ | `wide` | **2.13x** | 0.0354 | 0.0714 | 0.0614 | 0.145 | $0.0345 \pm 0.0031$ | $0.0734 \pm 0.0061$ | 3410.92 | `OK` |
| `a2_tall_200x80` | $200 \times 80$ | `tall` | **1.97x** | 0.0394 | 0.0782 | 0.0668 | 0.151 | $0.0414 \pm 0.0082$ | $0.0807 \pm 0.0083$ | 4329.48 | `OK` |
| `a2_max_128x128` | $128 \times 128$ | `maximize` | **3.47x** | 0.0803 | 0.281 | 0.111 | 0.358 | $0.0818 \pm 0.0106$ | $0.284 \pm 0.0351$ | 1233885.41 | `OK` |
| `a2_unif_256x256` | $256 \times 256$ | `uniform` | **3.77x** | 0.322 | 1.245 | 0.439 | 1.652 | $0.331 \pm 0.0603$ | $1.239 \pm 0.121$ | 14858.73 | `OK` |
| `a3_unif_500x500` | $500 \times 500$ | `uniform` | **4.09x** | 1.204 | 5.145 | 1.605 | 7.912 | $1.289 \pm 0.203$ | $5.241 \pm 0.381$ | 16720.22 | `OK` |
| `a3_ties_500x500` | $500 \times 500$ | `integer_ties` | **1.68x** | 0.879 | 1.478 | 1.423 | 4.391 | $0.884 \pm 0.0689$ | $1.484 \pm 0.0513$ | 0.00 | `OK` |
| `a3_geom_500x500` | $500 \times 500$ | `geometric` | **1.60x** | 5.169 | 8.404 | 5.399 | 9.430 | $5.796 \pm 2.127$ | $9.109 \pm 2.635$ | 1396753.69 | `OK` |
| `a3_wide_250x1000` | $250 \times 1000$ | `wide` | **2.45x** | 0.348 | 0.846 | 0.750 | 4.028 | $0.349 \pm 0.0306$ | $0.854 \pm 0.0501$ | 2515.07 | `OK` |
| `a3_tall_1000x250` | $1000 \times 250$ | `tall` | **2.31x** | 0.412 | 0.954 | 0.812 | 3.841 | $0.420 \pm 0.0207$ | $0.967 \pm 0.0323$ | 2394.37 | `OK` |
| `a3_unif_1000x1000` | $1000 \times 1000$ | `uniform` | **4.51x** | 6.218 | 28.142 | 9.126 | 39.415 | $6.364 \pm 0.502$ | $28.693 \pm 2.233$ | 16203.23 | `OK` |
| `a3_unif_2000x2000` | $2000 \times 2000$ | `uniform` | **4.48x** | 33.860 | 143.127 | 42.331 | 200.721 | $32.322 \pm 4.655$ | $143.790 \pm 10.707$ | 16450.52 | `OK` |
<!-- END GENERATED:ASSIGN_PIPELINE_TABLE -->

### 6.3 LSAP Scalar vs. `GOEXPERIMENT=simd` (`AllAbsLE64`, `MinReducedSkip64`, `InitReducedRow64`, and `Min2ReducedRow64`)

<!-- BEGIN GENERATED:ASSIGN_SIMD_SUMMARY -->
- **Negative controls** (`max(rows, cols) < 32` with no `>= 8x8` tall transpose and either fused square `Minimize` non-sparse path or `rows * cols < 32`, so no AVX2 kernel runs): 2 of 3 have a 95% interval excluding 1.
- **Instances where AVX2 kernels run** (`max(rows, cols) >= 32`, tall `rows > cols` with `>= 8x8`, or fallback `AllAbsLE64`/`ValidateAndNegate64` at `rows * cols >= 32`): 18 faster, 1 slower, 0 with no detectable effect, out of 19.
<!-- END GENERATED:ASSIGN_SIMD_SUMMARY -->

<!-- BEGIN GENERATED:ASSIGN_SIMD_TABLE -->
| Problem ID | Shape ($m \times n$) | `max(m, n)` | AVX2 kernels reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | :---: | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `a1_canon_4x4` | $4 \times 4$ | 4 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.91x [0.85x-0.98x] | 0.0005 | 0.0005 | 11 |
| `a1_unif_10x10` | $10 \times 10$ | 10 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.04x [1.02x-1.07x] | 0.0017 | 0.0016 | 11 |
| `a1_ties_20x20` | $20 \times 20$ | 20 | no (control) | identical source | 0.95x [0.86x-1.05x] | 0.0036 | 0.0037 | 11 |
| `a1_wide_16x32` | $16 \times 32$ | 32 | possible | SIMD faster | 1.11x [1.10x-1.13x] | 0.0036 | 0.0033 | 11 |
| `a1_tall_32x16` | $32 \times 16$ | 32 | possible | SIMD faster | 1.12x [1.08x-1.16x] | 0.0036 | 0.0032 | 11 |
| `a1_sparse_24x24` | $24 \times 24$ | 24 | possible | SIMD slower | 0.97x [0.95x-0.99x] | 0.0062 | 0.0063 | 11 |
| `a2_unif_64x64` | $64 \times 64$ | 64 | possible | SIMD faster | 1.27x [1.22x-1.32x] | 0.0281 | 0.0227 | 11 |
| `a2_unif_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.33x [1.24x-1.43x] | 0.0539 | 0.0410 | 11 |
| `a2_ties_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.63x [1.54x-1.73x] | 0.0464 | 0.0291 | 11 |
| `a2_geom_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.68x [1.61x-1.75x] | 0.140 | 0.0809 | 11 |
| `a2_rank1_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.23x [1.13x-1.35x] | 0.0586 | 0.0469 | 11 |
| `a2_wide_80x200` | $80 \times 200$ | 200 | possible | SIMD faster | 1.26x [1.22x-1.30x] | 0.0354 | 0.0277 | 11 |
| `a2_tall_200x80` | $200 \times 80$ | 200 | possible | SIMD faster | 1.25x [1.17x-1.33x] | 0.0394 | 0.0325 | 11 |
| `a2_max_128x128` | $128 \times 128$ | 128 | possible | SIMD faster | 1.35x [1.30x-1.39x] | 0.0803 | 0.0572 | 11 |
| `a2_unif_256x256` | $256 \times 256$ | 256 | possible | SIMD faster | 1.54x [1.49x-1.59x] | 0.322 | 0.202 | 11 |
| `a3_unif_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 1.52x [1.40x-1.65x] | 1.204 | 0.814 | 5 |
| `a3_ties_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.31x [2.18x-2.45x] | 0.879 | 0.390 | 5 |
| `a3_geom_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.42x [2.24x-2.62x] | 5.169 | 2.326 | 5 |
| `a3_wide_250x1000` | $250 \times 1000$ | 1000 | possible | SIMD faster | 1.72x [1.58x-1.87x] | 0.348 | 0.216 | 5 |
| `a3_tall_1000x250` | $1000 \times 250$ | 1000 | possible | SIMD faster | 1.54x [1.47x-1.61x] | 0.412 | 0.264 | 5 |
| `a3_unif_1000x1000` | $1000 \times 1000$ | 1000 | possible | SIMD faster | 1.82x [1.54x-2.16x] | 6.218 | 3.601 | 5 |
| `a3_unif_2000x2000` | $2000 \times 2000$ | 2000 | possible | SIMD faster | 1.45x [1.36x-1.53x] | 33.860 | 22.428 | 5 |
<!-- END GENERATED:ASSIGN_SIMD_TABLE -->

## 7. Production Binary Footprint and Linker Dead-Code Elimination

Standalone `CGO_ENABLED=0` binaries compiled across the four canonical `goblin/assign` and `goblin` build profiles (`bench/results/goblin_binary_size.json`), verifying that unreferenced `WithCertified`, `WithVIPRTrace`, `encoding/json`, and (in `goblin/assign`) `math/big` symbols are eliminated by the Go linker:

<!-- BEGIN GENERATED:BINARY_SIZE_TABLE -->
| Profile | Default Raw / Stripped (KiB) | `GOEXPERIMENT=simd` Raw / Stripped (KiB) | Stripped Delta vs. Default | `goblin` Text (KiB) | `math/big` Syms | `encoding/json` Syms | `VIPR` Syms | `Certif` Syms |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `assign` default (`LinearSum` + `SolveInto`) | 2822.8 / **1768.2** | 2858.1 / **1832.2** | baseline | 118.7 | `0` | `0` | `0` | `0` |
| `assign` certified (`+ assign.WithCertified(true)`) | 2942.9 / **1844.2** | 2980.7 / **1916.2** | +76.0 KiB (+4.3%) | 177.2 | `0` | `0` | `0` | `17` |
| `goblin` default (`Model.Solve`, `DefaultOptions`) | 5933.7 / **3788.2** | 5812.4 / **3804.2** | baseline | 1173.7 | `130` | `0` | `0` | `0` |
| `goblin` certified + VIPR (`+ WithCertified + WithVIPRTrace`) | 7475.7 / **4828.2** | 7330.1 / **4848.2** | +1040.0 KiB (+27.5%) | 1789.9 | `159` | `0` | `236` | `22` |
<!-- END GENERATED:BINARY_SIZE_TABLE -->

## 8. Combinatorial Group-Item Allocation (Automatic `Model.Solve` Dispatch vs. Pure Branch-and-Cut)

The 13-family combinatorial MAD corpus (`testdata/mad_corpus/manifest.json`; 131 randomized trials across the `pmad_base_g10_i2` base instance with exact Trial-0 optimum `24137`, 8 PMAD families across $G \in \{6, 10, 20\}$, $I \in \{4..12\}$, and $\lambda \in \{0.25, 1.0\}$, plus 4 random-weight controls) evaluates default `Model.Solve` (automatic algebraic MAD detection routed to `internal/mad`, alongside internal `StrategyDP` and `StrategyBruteForce` breakdowns when DFS states are at most `250,000`) against 250 ms-capped pure Branch-and-Cut (`WithCombinatorialSearch(false)` on `BackendGo`, in-process `BackendCBC`, and Python `PuLP + CBC` subprocess execution) with `1e-9` combinatorial parity and `[BestBound, Incumbent]` containment.

### 8.1 Aggregate Combinatorial MAD Summary

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Auto Trial (Med) Sum (ms) | DP Trial (Med) Sum (ms) | DFS Trial (Med) Sum (ms) | MILP Go Trial (Med) Sum (ms) [Opt] | In-Process CBC Trial (Med) Sum (ms) [Opt] | Python PuLP+CBC Trial (Med) Sum (ms) [Opt] | Equal-Family `MILP Go / Auto` [95% CI] | Equal-Family `CBC / Auto` [95% CI] | Equal-Family `Python / Auto` [95% CI] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| PMAD base (`G = 10, I = 2`) | 1 (11) | 0.391 (0.0346) | 0.102 (0.0092) | 1.007 (0.0908) | 913.0 (16.5) [8/11] | 730.3 (65.0) [11/11] | 1706.1 (188.2) [11/11] | **795.1x** | **1705.8x** | **3612.9x** |
| PMAD small & medium (`I <= 10`) | 6 (66) | 99.486 (8.999) | 97.251 (8.820) | 396.576 (36.076) [2/6] | 15676.9 (1500.7) [9/66] | 12814.6 (1169.7) [27/66] | 16110.2 (1462.4) [23/66] | **426.7x** [77.5x-2348.7x] | **310.0x** [82.0x-1171.3x] | **435.2x** [88.8x-2134.0x] |
| PMAD large (`I = 12`) | 2 (10) | 310.059 (61.492) | 306.882 (60.964) | skip (>250k) | 2502.8 (500.6) [0/10] | 2544.7 (508.7) [0/10] | 2766.8 (551.4) [0/10] | **8.6x** [0.1x-1003.5x] | **8.8x** [0.1x-898.1x] | **9.6x** [0.1x-700.4x] |
| Random-weight MAD controls (`I <= 12`) | 4 (44) | 5.088 (0.461) | 4.287 (0.390) | 299.343 (27.069) | 2229.8 (263.7) [39/44] | 3937.7 (377.9) [35/44] | 5087.2 (513.7) [34/44] | **117.7x** [19.8x-698.4x] | **587.2x** [270.9x-1273.0x] | **1133.2x** [534.4x-2402.8x] |
| **All 13 combinatorial MAD families** | 13 (131) | 415.024 (70.987) | 408.523 (70.184) | 696.926 (63.236) [7/13] | 21322.6 (2281.4) [56/131] | 20027.2 (2121.3) [73/131] | 25670.3 (2715.7) [68/131] | **165.3x** [52.7x-518.8x] | **248.7x** [84.5x-732.0x] | **382.0x** [112.0x-1303.1x] |
<!-- END GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->

### 8.2 Full 13-Family Combinatorial MAD Pipeline Comparison

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
| Problem ID | $G \times I \times T$ | $\lambda$ | Auto Strategy | Auto Med (ms) | DP Med (ms) | DFS Med (ms) | MILP Go 250 ms | In-Process CBC 250 ms | Python PuLP+CBC 250 ms | Trial 0 Obj | Parity |
| :--- | :---: | ---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `pmad_base_g10_i2` | $10 \times 2 \times 6$ | 1.00 | `DP` | 0.0346 | 0.0092 | 0.0908 | 16.49 (8/11 opt) | 64.99 (`Optimal`) | 188.20 (`Optimal`) | 24137.0 | `OK` |
| `pmad_g6_i6_lam025` | $6 \times 6 \times 6$ | 0.25 | `DP` | 0.112 | 0.0876 | 27.120 | 250.03 (5/11 opt) | 103.07 (`Optimal`) | 179.77 (`Optimal`) | 13259.5 | `OK` |
| `pmad_g6_i10_lam10` | $6 \times 10 \times 6$ | 1.00 | `DP` | 2.847 | 2.865 | skip (>250k) | 250.13 (`TimeLimit`) | 251.81 (1/11 opt) | 274.94 (`TimeLimit`) | 14018.0 | `OK` |
| `pmad_g6_i12_lam025` | $6 \times 12 \times 6$ | 0.25 | `DP` | 19.654 | 19.600 | skip (>250k) | 250.25 (`TimeLimit`) | 251.92 (`TimeLimit`) | 266.04 (`TimeLimit`) | 9787.0 | `OK` |
| `pmad_g10_i4_lam025` | $10 \times 4 \times 6$ | 0.25 | `DP` | 0.0645 | 0.0336 | 8.956 | 250.04 (4/11 opt) | 55.29 (`Optimal`) | 154.16 (`Optimal`) | 23954.0 | `OK` |
| `pmad_g10_i8_lam10` | $10 \times 8 \times 6$ | 1.00 | `DP` | 0.771 | 0.734 | skip (>250k) | 250.10 (`TimeLimit`) | 252.74 (3/11 opt) | 282.84 (`TimeLimit`) | 21928.0 | `OK` |
| `pmad_g10_i10_lam025` | $10 \times 10 \times 6$ | 0.25 | `DP` | 4.895 | 4.837 | skip (>250k) | 250.19 (`TimeLimit`) | 252.21 (1/11 opt) | 283.86 (1/11 opt) | 22570.0 | `OK` |
| `pmad_g20_i6_lam10` | $20 \times 6 \times 6$ | 1.00 | `DP` | 0.309 | 0.262 | skip (>250k) | 250.18 (`TimeLimit`) | 254.57 (`TimeLimit`) | 286.82 (`TimeLimit`) | 43530.0 | `OK` |
| `pmad_g20_i12_lam10` | $20 \times 12 \times 6$ | 1.00 | `DP` | 41.838 | 41.364 | skip (>250k) | 250.31 (`TimeLimit`) | 256.76 (`TimeLimit`) | 285.35 (`TimeLimit`) | 38256.0 | `OK` |
| `mad_comb_rand_g2_i4` | $2 \times 4 \times 6$ | 0.00 | `BruteForce` | 0.0184 | 0.0042 | 0.0024 | 0.53 (`Optimal`) | 11.06 (`Optimal`) | 35.53 (`Optimal`) | 4601.0 | `OK` |
| `mad_comb_rand_g2_i8` | $2 \times 8 \times 6$ | 0.00 | `BruteForce` | 0.0389 | 0.0321 | 0.0190 | 3.22 (`Optimal`) | 12.95 (`Optimal`) | 46.42 (`Optimal`) | 5975.0 | `OK` |
| `mad_comb_rand_g3_i9` | $3 \times 9 \times 6$ | 0.00 | `DP` | 0.0669 | 0.0443 | 0.261 | 17.85 (`Optimal`) | 102.95 (`Optimal`) | 167.90 (`Optimal`) | 7720.0 | `OK` |
| `mad_comb_rand_g4_i12` | $4 \times 12 \times 6$ | 0.00 | `DP` | 0.337 | 0.310 | 26.786 | 242.09 (6/11 opt) | 250.99 (2/11 opt) | 263.85 (1/11 opt) | 7905.0 | `OK` |
<!-- END GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
