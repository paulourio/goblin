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
- **Unified telemetry source**: fingerprint `6d84acb56edbcd4c` (working tree on top of commit `089df0bcd7eabe24c5909e9b76726a2e88e020a8`), Go toolchains default `go1.27.3-X:nodwarf5` and SIMD `go1.27.3-X:simd`, Linux kernel `6.18.64-gentoo-r1-x86_64`; the documentation gate rejects any telemetry file whose commit, fingerprint, toolchain SIMD mode, or kernel differs.
- **CPU affinity**: goblin `2`; Python + CBC `2`; Python + SciPy `2`.
- **Python MILP reference**: PuLP `4.2.0`, `CBC devel (git:c1c171ec)` (`cbc`, SHA-256 `0be2af228dd0056d`, `ratioGap=1e-6`, `allowableGap=1e-6`).
- **Python LSAP reference**: SciPy `1.18.1` (`scipy.optimize.linear_sum_assignment`, C++ `rectangular_lsap`), NumPy `2.5.4`.
- **CBC subprocess spawn floor**: 6.41 ms median on a 1-variable MILP and 5.99 ms median on a 1-variable LP (measured separately for provenance; summary tables report unadjusted wall times and paired ratios without floor subtraction).
- **goblin `WithCBC()` backend**: COIN-OR CBC/CLP `devel` (commit `c1c171ec`, vendored in `third_party/Cbc` and built with `-O3 -DNDEBUG`), linked in-process through `cgo` when built with `-tags cbc` (`gb.WithCBC()`). Both Python `PuLP + CBC` and in-process `BackendCBC` run the same `c1c171ec` solver stack at matching `1e-6` relative and absolute MIP gap tolerances; untouched default settings map `MaxCutPasses` to `passC = 30` on `BackendCBC`, neither backend caps nodes by default, and both honor explicit `WithMaxNodes` and `WithMaxCutPasses` overrides.
<!-- END GENERATED:PROVENANCE -->

## 2. Aggregate Workload Tier Summary

Tier 1 micro-models are dominated by Python subprocess spawn overhead, and the planted-gap MAD family is constructed so that root heuristics close the gap without branching; the bold row isolates solver-dominated Tier 2 and Tier 3 non-planted MILPs across paired trial instances.

<!-- BEGIN GENERATED:TIER_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `Py / Go` GeoMean [Clustered 95% CI] | Pooled Trial `Py / Go` | Equal-Family `Go / CBC` | `Go` Trial (Med) Sum (ms) | `CBC` Trial (Med) Sum (ms) | `Py` Trial (Med) Sum (ms) | Per-Instance `Py / Go` Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Canonical micro-models (`N <= 26`, spawn-dominated) | 10 (110) | **381.08x** [167.63x-866.34x] | 381.08x | 0.05x | 8.8 (0.7) | 148.2 (13.9) | 1050.8 (98.9) | 558.40x [39.89x-2718.86x] |
| Tier 2: Target p90 MILPs (`30 <= N <= 84`) | 13 (143) | **19.33x** [11.75x-31.81x] | 19.33x | 0.18x | 535.6 (35.3) | 1702.9 (153.3) | 4285.3 (416.4) | 24.31x [1.32x-154.94x] |
| Tier 3: Large tail MILPs (`145 <= N <= 4036`) | 8 (40) | **9.31x** [4.50x-19.30x] | 9.31x | 0.28x | 875.1 (161.6) | 2476.6 (500.1) | 6132.0 (1053.5) | 9.24x [1.06x-71.24x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **12.43x** [7.30x-21.17x] | 13.72x | 0.21x | 1092.0 (150.2) | 2865.4 (373.8) | 6710.1 (975.6) | 12.67x [1.32x-154.94x] |
| Tier 3 non-MAD MILPs | 4 (20) | **7.27x** [1.23x-42.89x] | 7.27x | 0.30x | 565.2 (115.7) | 1220.9 (225.5) | 2770.0 (590.4) | 5.14x [1.44x-71.24x] |
| Planted-gap MAD family (zero root LP gap by design) | 8 (64) | **25.10x** [11.26x-55.98x] | 33.18x | 0.18x | 319.6 (46.7) | 1326.4 (280.7) | 3811.1 (503.7) | 33.50x [1.06x-137.24x] |
| Random-weight MAD (negative controls) | 3 (33) | **15.95x** [0.80x-318.94x] | 15.95x | 0.19x | 314.8 (20.8) | 970.2 (98.3) | 2223.9 (245.6) | 15.39x [1.32x-111.90x] |
| All non-planted families (Tiers 1-3) | 23 (229) | **50.05x** [20.80x-120.41x] | 61.26x | 0.12x | 1099.9 (150.9) | 3001.2 (386.6) | 7656.9 (1065.0) | 44.09x [1.32x-2718.86x] |
| All 31 synthetic corpus families | 31 (293) | **41.89x** [21.44x-81.81x] | 53.58x | 0.13x | 1419.5 (197.6) | 4327.6 (667.3) | 11468.1 (1568.8) | 40.10x [1.06x-2718.86x] |
<!-- END GENERATED:TIER_SUMMARY_TABLE -->

### 2.1 Pure-Go vs. In-Process C++ CBC Aggregate Summary

Comparing `BackendGo` directly against in-process `BackendCBC` removes Python MPS formatting and subprocess spawn overhead across the same five workload subsets:

<!-- BEGIN GENERATED:CBC_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `BackendCBC / BackendGo` Total [Clustered 95% CI] | Equal-Family `BackendCBC / BackendGo` Solve [Clustered 95% CI] | `BackendGo` Trial (Med) Sum (ms) | `BackendCBC` Trial (Med) Sum (ms) | Per-Instance `CBC / Go` Total Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Micro-models (`N <= 26`) | 10 (110) | **21.62x** [8.60x-54.41x] | **41.22x** [12.83x-132.43x] | 8.8 (0.7) | 148.2 (13.9) | 15.54x [2.53x-138.55x] |
| Tier 2: Medium MILPs (`30 <= N <= 84`) | 13 (143) | **5.62x** [4.10x-7.70x] | **6.25x** [4.33x-9.02x] | 535.6 (35.3) | 1702.9 (153.3) | 5.75x [0.57x-44.29x] |
| Tier 3: Large MILPs (`145 <= N <= 4036`) | 8 (40) | **3.59x** [2.06x-6.28x] | **3.97x** [2.17x-7.29x] | 875.1 (161.6) | 2476.6 (500.1) | 3.61x [0.39x-14.24x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **4.65x** [3.15x-6.88x] | **4.88x** [3.20x-7.44x] | 1092.0 (150.2) | 2865.4 (373.8) | 5.09x [0.57x-44.29x] |
| All 31 synthetic families | 31 (293) | **7.73x** [5.12x-11.68x] | **10.22x** [6.04x-17.30x] | 1419.5 (197.6) | 4327.6 (667.3) | 6.93x [0.39x-138.55x] |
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
| `t1_std_lp` | 3 | 3 | **631.4x** [434.6x-764.4x] | 0.01 | 6.24 | 0.00 | 6.19 | 0.005 | 0.052 | `OK` |
| `t1_std_lp_max` | 3 | 3 | **611.1x** [498.9x-964.1x] | 0.01 | 6.28 | 0.00 | 6.23 | 0.006 | 0.051 | `OK` |
| `t1_std_mip` | 3 | 3 | **804.9x** [510.5x-981.0x] | 0.01 | 7.29 | 0.00 | 7.23 | 0.003 | 0.055 | `OK` |
| `t1_mip_float_obj` | 3 | 3 | **938.2x** [784.9x-1056.6x] | 0.01 | 7.15 | 0.00 | 7.10 | 0.003 | 0.054 | `OK` |
| `t1_whiskas` | 6 | 5 | **558.3x** [455.8x-698.6x] | 0.01 | 6.35 | 0.01 | 6.28 | 0.005 | 0.073 | `OK` |
| `t1_furniture` | 2 | 3 | **268.2x** [78.1x-1032.6x] | 0.02 | 7.68 | 0.02 | 7.62 | 0.003 | 0.050 | `OK` |
| `t1_knapsack_12` | 12 | 3 | **95.6x** [44.9x-300.4x] | 0.11 | 9.04 | 0.10 | 8.95 | 0.008 | 0.086 | `OK` |
| `t1_infeasible_mip` | 2 | 1 | **2207.2x** [1552.0x-2718.9x] | 0.00 | 6.15 | 0.00 | 6.12 | 0.002 | 0.042 | `OK` |
| `t1_mad_g2_i4` | 26 | 34 | **110.9x** [62.7x-137.2x] | 0.07 | 9.48 | 0.05 | 9.26 | 0.029 | 0.218 | `OK` |
| `t1_mad_rand_g2_i4` | 26 | 34 | **63.3x** [39.9x-111.9x] | 0.48 | 33.25 | 0.46 | 33.02 | 0.028 | 0.235 | `OK` |
| `t2_mkp_30` | 30 | 6 | **10.3x** [5.2x-14.8x] | 2.38 | 28.00 | 2.36 | 27.82 | 0.018 | 0.181 | `OK` |
| `t2_mkp_50` | 50 | 8 | **5.0x** [2.5x-28.0x] | 5.06 | 17.19 | 5.03 | 16.93 | 0.029 | 0.253 | `OK` |
| `t2_cflp_36` | 36 | 11 | **54.1x** [21.6x-154.9x] | 0.17 | 10.01 | 0.16 | 9.83 | 0.019 | 0.170 | `OK` |
| `t2_cflp_49` | 49 | 13 | **31.1x** [18.2x-76.1x] | 0.40 | 10.39 | 0.37 | 10.18 | 0.031 | 0.204 | `OK` |
| `t2_gap_45` | 45 | 13 | **18.2x** [4.3x-65.9x] | 0.87 | 14.05 | 0.84 | 13.84 | 0.024 | 0.195 | `OK` |
| `t2_lotsizing_48` | 48 | 32 | **11.8x** [5.1x-29.0x] | 4.08 | 68.31 | 4.02 | 68.08 | 0.035 | 0.242 | `OK` |
| `t2_binpack_44` | 44 | 14 | **13.7x** [5.3x-26.7x] | 1.04 | 13.85 | 1.02 | 13.66 | 0.021 | 0.204 | `OK` |
| `t2_setcover_50` | 50 | 20 | **46.0x** [5.8x-127.7x] | 0.22 | 11.02 | 0.19 | 10.69 | 0.036 | 0.305 | `OK` |
| `t2_mad_g2_i8` | 34 | 38 | **56.7x** [50.1x-68.1x] | 0.17 | 9.81 | 0.13 | 9.51 | 0.039 | 0.289 | `OK` |
| `t2_mad_g3_i9` | 54 | 54 | **39.8x** [32.3x-47.1x] | 0.24 | 9.95 | 0.15 | 9.49 | 0.089 | 0.406 | `OK` |
| `t2_mad_g4_i12` | 84 | 72 | **31.1x** [26.9x-34.2x] | 0.37 | 11.40 | 0.29 | 10.80 | 0.075 | 0.597 | `OK` |
| `t2_mad_rand_g2_i8` | 34 | 38 | **9.5x** [3.2x-26.1x] | 3.34 | 47.24 | 3.19 | 46.95 | 0.043 | 0.304 | `OK` |
| `t2_mad_rand_g3_i9` | 54 | 54 | **6.7x** [1.3x-28.9x] | 16.94 | 165.13 | 16.88 | 164.68 | 0.058 | 0.443 | `OK` |
| `t3_mkp_200` | 200 | 8 | **4.2x** [3.3x-5.3x] | 23.47 | 112.69 | 23.25 | 112.07 | 0.091 | 0.616 | `OK` |
| `t3_cflp_300` | 300 | 34 | **32.2x** [7.9x-71.2x] | 6.25 | 244.75 | 6.13 | 243.83 | 0.100 | 0.918 | `OK` |
| `t3_lotsizing_504` | 504 | 336 | **2.4x** [1.4x-4.4x] | 77.49 | 153.75 | 77.28 | 151.93 | 0.223 | 1.848 | `OK` |
| `t3_sched_1000` | 1000 | 100 | **8.5x** [3.8x-12.7x] | 8.48 | 79.23 | 8.18 | 76.36 | 0.334 | 2.744 | `OK` |
| `t3_mad_g5_i20` | 145 | 95 | **23.1x** [18.2x-29.1x] | 0.79 | 18.55 | 0.55 | 17.43 | 0.256 | 1.063 | `OK` |
| `t3_mad_g6_i30` | 234 | 120 | **15.4x** [10.2x-23.4x] | 1.08 | 18.56 | 0.84 | 16.81 | 0.220 | 1.716 | `OK` |
| `t3_mad_g10_i100` | 1090 | 250 | **5.6x** [1.1x-12.7x] | 8.28 | 60.50 | 7.40 | 52.36 | 1.325 | 8.225 | `OK` |
| `t3_mad_g4_i1000` | 4036 | 1060 | **10.1x** [4.5x-23.5x] | 35.69 | 365.46 | 29.45 | 331.58 | 4.285 | 34.543 | `OK` |
<!-- END GENERATED:FULL_PIPELINE_TABLE -->

## 4. Scalar vs. `GOEXPERIMENT=simd` Build

Ratios are geometric means of per-trial `scalar / SIMD` solve times over the same instances, with 95% t-intervals on the log ratios. "Reachable" is a necessary condition only: the AVX2 `Dot64`/`Axpy64`/`Scale64` paths need a slice of length at least 32, which requires `n + m >= 32`.

<!-- BEGIN GENERATED:SIMD_SUMMARY -->
- **Negative controls** (`n + m < 32`, no AVX2 kernel can run): 3 of 8 have a 95% interval excluding 1. Observed shifts on these micro-models reflect binary code layout and run-to-run variance under `GOEXPERIMENT=simd`, not vector execution.
- **Instances where AVX2 can run**: 5 faster, 2 slower, 16 with no detectable effect, out of 23.
<!-- END GENERATED:SIMD_SUMMARY -->

<!-- BEGIN GENERATED:SIMD_EFFECT_TABLE -->
| Problem ID | `n + m` | AVX2 `Dot64`/`Axpy64` reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `t1_std_lp` | 6 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.10x [1.00x-1.22x] | 0.004 | 0.003 | 11 |
| `t1_std_lp_max` | 6 | no (control) | identical source | 1.24x [0.98x-1.56x] | 0.004 | 0.003 | 11 |
| `t1_std_mip` | 6 | no (control) | identical source | 1.01x [0.92x-1.12x] | 0.005 | 0.004 | 11 |
| `t1_mip_float_obj` | 6 | no (control) | identical source | 1.01x [0.98x-1.04x] | 0.004 | 0.004 | 11 |
| `t1_whiskas` | 11 | no (control) | identical source | 0.91x [0.80x-1.03x] | 0.005 | 0.006 | 11 |
| `t1_furniture` | 5 | no (control) | identical source | 0.98x [0.84x-1.14x] | 0.021 | 0.018 | 11 |
| `t1_knapsack_12` | 15 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.84x [0.79x-0.90x] | 0.102 | 0.128 | 11 |
| `t1_infeasible_mip` | 3 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.67x [0.49x-0.93x] | 0.000 | 0.000 | 11 |
| `t1_mad_g2_i4` | 60 | possible | no detectable effect | 0.87x [0.59x-1.28x] | 0.047 | 0.063 | 11 |
| `t1_mad_rand_g2_i4` | 60 | possible | SIMD faster | 1.03x [1.01x-1.05x] | 0.458 | 0.460 | 11 |
| `t2_mkp_30` | 36 | possible | no detectable effect | 0.99x [0.97x-1.02x] | 2.364 | 2.411 | 11 |
| `t2_mkp_50` | 58 | possible | no detectable effect | 1.01x [1.00x-1.01x] | 5.031 | 4.996 | 11 |
| `t2_cflp_36` | 47 | possible | no detectable effect | 1.00x [0.97x-1.03x] | 0.155 | 0.149 | 11 |
| `t2_cflp_49` | 62 | possible | no detectable effect | 0.98x [0.90x-1.06x] | 0.366 | 0.361 | 11 |
| `t2_gap_45` | 58 | possible | no detectable effect | 1.03x [0.97x-1.09x] | 0.844 | 0.910 | 11 |
| `t2_lotsizing_48` | 80 | possible | no detectable effect | 1.00x [0.96x-1.05x] | 4.020 | 3.562 | 11 |
| `t2_binpack_44` | 58 | possible | SIMD slower | 0.89x [0.85x-0.94x] | 1.015 | 1.049 | 11 |
| `t2_setcover_50` | 70 | possible | no detectable effect | 0.93x [0.82x-1.06x] | 0.187 | 0.169 | 11 |
| `t2_mad_g2_i8` | 72 | possible | no detectable effect | 1.01x [0.98x-1.05x] | 0.134 | 0.131 | 11 |
| `t2_mad_g3_i9` | 108 | possible | SIMD faster | 1.17x [1.13x-1.22x] | 0.148 | 0.127 | 11 |
| `t2_mad_g4_i12` | 156 | possible | SIMD slower | 0.90x [0.87x-0.94x] | 0.294 | 0.327 | 11 |
| `t2_mad_rand_g2_i8` | 72 | possible | no detectable effect | 0.99x [0.97x-1.02x] | 3.195 | 3.038 | 11 |
| `t2_mad_rand_g3_i9` | 108 | possible | no detectable effect | 1.02x [0.99x-1.05x] | 16.881 | 17.141 | 11 |
| `t3_mkp_200` | 208 | possible | SIMD faster | 1.08x [1.01x-1.17x] | 23.246 | 22.732 | 5 |
| `t3_cflp_300` | 334 | possible | no detectable effect | 1.00x [0.92x-1.08x] | 6.132 | 6.818 | 5 |
| `t3_lotsizing_504` | 840 | possible | no detectable effect | 1.03x [0.99x-1.07x] | 77.275 | 78.499 | 5 |
| `t3_sched_1000` | 1100 | possible | no detectable effect | 1.04x [0.91x-1.19x] | 8.181 | 7.454 | 5 |
| `t3_mad_g5_i20` | 240 | possible | SIMD faster | 1.23x [1.08x-1.40x] | 0.546 | 0.414 | 5 |
| `t3_mad_g6_i30` | 354 | possible | no detectable effect | 1.16x [0.76x-1.77x] | 0.842 | 0.844 | 5 |
| `t3_mad_g10_i100` | 1340 | possible | no detectable effect | 1.03x [0.98x-1.10x] | 7.398 | 7.364 | 5 |
| `t3_mad_g4_i1000` | 5096 | possible | SIMD faster | 1.07x [1.01x-1.14x] | 29.453 | 26.943 | 5 |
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
| `t1_knapsack_12` | **0.10** (1 / 8) | 0.13 (2 / 8) | 0.16 (18) | 0.25 (35) | 0.008 | 513.24 | 578.65 |
| `t1_infeasible_mip` | **0.00** (0 / 0) | 0.00 (0 / 0) | 0.00 (0) | 0.00 (0) | 0.001 | 0.00 | 1.50 |
| `t1_mad_g2_i4` | **0.05** (1 / 0) | 0.05 (1 / 0) | 0.08 (1) | 0.60 (4) | 0.088 | 2400.00 | 2400.00 |
| `t1_mad_rand_g2_i4` | **0.46** (2 / 0) | 0.58 (12 / 0) | 0.55 (12) | 0.79 (109) | 0.104 | 4601.00 | 4257.00 |
| `t2_mkp_30` | **2.36** (5 / 9) | 3.23 (40 / 9) | 1.16 (51) | 1.08 (61) | 0.030 | 1917.24 | 1966.92 |
| `t2_mkp_50` | **5.03** (1 / 4) | 14.80 (2 / 4) | 5.74 (118) | 5.27 (111) | 0.043 | 2620.01 | 2648.37 |
| `t2_cflp_36` | **0.16** (1 / 2) | 0.23 (3 / 2) | 0.18 (7) | 0.18 (7) | 0.025 | 801.17 | 781.97 |
| `t2_cflp_49` | **0.37** (1 / 10) | 0.69 (4 / 10) | 0.33 (9) | 0.33 (9) | 0.038 | 909.02 | 827.30 |
| `t2_gap_45` | **0.84** (1 / 9) | 0.41 (1 / 9) | 1.77 (41) | 2.08 (60) | 0.029 | 195.18 | 178.04 |
| `t2_lotsizing_48` | **4.02** (2 / 37) | 7.05 (25 / 37) | 3.26 (162) | 3.60 (199) | 0.062 | 2245.81 | 2052.34 |
| `t2_binpack_44` | **1.02** (2 / 6) | 1.58 (5 / 6) | 9.18 (772) | 29.47 (1941) | 0.028 | 30.32 | 29.30 |
| `t2_setcover_50` | **0.19** (1 / 6) | 0.36 (2 / 6) | 0.67 (6) | 0.65 (6) | 0.032 | 58.10 | 56.84 |
| `t2_mad_g2_i8` | **0.13** (1 / 0) | 0.85 (8 / 0) | 0.74 (8) | 0.75 (9) | 0.105 | 2400.00 | 2400.00 |
| `t2_mad_g3_i9` | **0.15** (1 / 0) | 0.13 (2 / 0) | 0.12 (2) | 2.77 (13) | 0.254 | 4800.00 | 4800.00 |
| `t2_mad_g4_i12` | **0.29** (1 / 0) | 3.36 (22 / 0) | 3.09 (22) | 5.46 (23) | 0.347 | 8000.00 | 8000.00 |
| `t2_mad_rand_g2_i8` | **3.19** (43 / 0) | 3.11 (112 / 0) | 3.00 (112) | 3.77 (45) | 0.156 | 5975.00 | 5894.00 |
| `t2_mad_rand_g3_i9` | **16.88** (196 / 0) | 33.21 (188 / 0) | 32.50 (188) | 82.96 (682) | 0.281 | 7720.00 | 6060.00 |
| `t3_mkp_200` | **23.25** (250 / 14) | 109.29 (1135 / 16) | 224.29 (5000, `NodeLimit`) | 208.30 (5000, `NodeLimit`) | 0.132 | 12906.80 | 12955.46 |
| `t3_cflp_300` | **6.13** (1 / 28) | 19.02 (54 / 34) | 9.66 (116) | 9.51 (118) | 0.172 | 2187.30 | 2081.53 |
| `t3_lotsizing_504` | **77.28** (2 / 206) | 117.09 (376 / 206) | 250.02 (2840, `TimeLimit`) | 250.09 (2933, `TimeLimit`) | 0.717 | 13120.44 | 10518.99 |
| `t3_sched_1000` | **8.18** (31 / 55) | 27.99 (87 / 53) | 250.02 (1734, `TimeLimit`) | 250.02 (1743, `TimeLimit`) | 0.227 | 46818.28 | 46971.09 |
| `t3_mad_g5_i20` | **0.55** (1 / 0) | 3.14 (17 / 0) | 2.79 (17) | 0.51 (1) | 0.655 | 12000.00 | 12000.00 |
| `t3_mad_g6_i30` | **0.84** (1 / 0) | 9.13 (58 / 0) | 8.16 (58) | 13.82 (74) | 1.550 | 16800.00 | 16800.00 |
| `t3_mad_g10_i100` | **7.40** (2 / 0) | 21.69 (25 / 0) | 19.42 (25) | 250.28 (161, `TimeLimit`) | 2.590 | 88000.00 | 88000.00 |
| `t3_mad_g4_i1000` | **29.45** (1 / 0) | 31.95 (2 / 0) | 30.31 (2) | 250.57 (9, `TimeLimit`) | 56.100 | 208000.00 | 208000.00 |
<!-- END GENERATED:FULL_CHECKPOINT_TABLE -->

## 6. Linear Sum Assignment (`goblin/assign` vs. `scipy.optimize.linear_sum_assignment`)

The 22-family synthetic Linear Sum Assignment corpus (`testdata/assign_corpus/manifest.json`; 11 randomized trials per family for Tiers 1-2 and 5 for Tier 3, 200 instances in total) compares pure-Go `assign.LinearSumFlat` against SciPy's C++ `rectangular_lsap` extension in warm state on bit-identical `float64` cost matrices, timing `linear_sum_assignment` without post-solve NumPy array gather overhead.

### 6.1 Aggregate LSAP Tier Summary

<!-- BEGIN GENERATED:ASSIGN_TIER_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `SciPy Solve / goblin` GeoMean [Clustered 95% CI] | Pooled Trial `SciPy Solve / goblin` | Equal-Family `SciPy Total / goblin` | `goblin` Solve Trial (Med) Sum (ms) | SciPy Solve Trial (Med) Sum (ms) | Per-Instance `SciPy Solve / goblin` Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Micro/Small (`N <= 32`) | 6 (66) | **1.47x** [1.17x-1.84x] | 1.47x | 4.45x | 0.215 (0.0188) | 0.303 (0.0280) | 1.51x [0.69x-2.79x] |
| Tier 2: Medium / Target p90 (`64 <= N <= 256`) | 9 (99) | **2.90x** [1.81x-4.67x] | 2.90x | 2.73x | 8.980 (0.793) | 31.914 (2.888) | 2.47x [0.97x-16.32x] |
| Tier 3: Large Tail (`500 <= N <= 2000`) | 7 (35) | **2.80x** [1.82x-4.33x] | 2.80x | 3.61x | 220.406 (43.965) | 913.842 (181.355) | 2.43x [1.43x-5.90x] |
| Square families ($m = n$) | 16 (146) | **2.70x** [1.98x-3.68x] | 2.63x | 3.66x | 224.795 (43.937) | 935.475 (182.364) | 2.17x [0.79x-16.32x] |
| Rectangular families ($m \neq n$, wide and tall) | 6 (54) | **1.71x** [1.21x-2.41x] | 1.60x | 2.81x | 4.806 (0.839) | 10.583 (1.907) | 1.88x [0.69x-2.48x] |
| Degenerate / structured (ties, rank-1, geometric, sparse) | 7 (65) | **2.22x** [1.11x-4.45x] | 2.34x | 2.69x | 35.835 (6.266) | 64.025 (10.826) | 1.79x [0.79x-16.32x] |
| **All 22 synthetic LSAP families** | 22 (200) | **2.38x** [1.86x-3.05x] | 2.30x | 3.41x | 229.601 (44.777) | 946.058 (184.271) | 1.98x [0.69x-16.32x] |
<!-- END GENERATED:ASSIGN_TIER_SUMMARY_TABLE -->

### 6.2 Full 22-Family LSAP Pipeline Comparison

<!-- BEGIN GENERATED:ASSIGN_PIPELINE_TABLE -->
| Problem ID | Shape ($m \times n$) | Family | Paired `SciPy Solve / goblin` | GoSolve Med (ms) | SciPySolve Med (ms) | GoTotal Med (ms) | SciPyTotal Med (ms) | Go Solve Mean $\pm$ SD (ms) | SciPy Solve Mean $\pm$ SD (ms) | Trial 0 Obj | Parity |
| :--- | :---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `a1_canon_4x4` | $4 \times 4$ | `canonical` | **1.97x** | 0.0005 | 0.0009 | 0.0005 | 0.0116 | $0.0005 \pm 0.0001$ | $0.0009 \pm 0.0001$ | 275.00 | `OK` |
| `a1_unif_10x10` | $10 \times 10$ | `uniform` | **1.50x** | 0.0016 | 0.0023 | 0.0018 | 0.0100 | $0.0015 \pm 0.0003$ | $0.0023 \pm 0.0005$ | 18107.93 | `OK` |
| `a1_ties_20x20` | $20 \times 20$ | `integer_ties` | **1.60x** | 0.0035 | 0.0060 | 0.0044 | 0.0149 | $0.0038 \pm 0.0014$ | $0.0060 \pm 0.0016$ | 4.00 | `OK` |
| `a1_wide_16x32` | $16 \times 32$ | `wide` | **1.17x** | 0.0036 | 0.0039 | 0.0052 | 0.0138 | $0.0033 \pm 0.0007$ | $0.0038 \pm 0.0008$ | 5044.66 | `OK` |
| `a1_tall_32x16` | $32 \times 16$ | `tall` | **1.12x** | 0.0036 | 0.0040 | 0.0052 | 0.0143 | $0.0039 \pm 0.0012$ | $0.0042 \pm 0.0008$ | 2840.65 | `OK` |
| `a1_sparse_24x24` | $24 \times 24$ | `sparse` | **1.61x** | 0.0061 | 0.0108 | 0.0108 | 0.0312 | $0.0065 \pm 0.0021$ | $0.0103 \pm 0.0018$ | 2261.00 | `OK` |
| `a2_unif_64x64` | $64 \times 64$ | `uniform` | **2.59x** | 0.0295 | 0.0691 | 0.0423 | 0.0937 | $0.0267 \pm 0.0067$ | $0.0676 \pm 0.0104$ | 16825.55 | `OK` |
| `a2_unif_100x100` | $100 \times 100$ | `uniform` | **3.15x** | 0.0546 | 0.170 | 0.0845 | 0.218 | $0.0542 \pm 0.0059$ | $0.172 \pm 0.0260$ | 15794.03 | `OK` |
| `a2_ties_100x100` | $100 \times 100$ | `integer_ties` | **1.92x** | 0.0475 | 0.0925 | 0.0854 | 0.139 | $0.0502 \pm 0.0154$ | $0.0946 \pm 0.0138$ | 1.00 | `OK` |
| `a2_geom_100x100` | $100 \times 100$ | `geometric` | **1.61x** | 0.134 | 0.214 | 0.166 | 0.258 | $0.145 \pm 0.0459$ | $0.228 \pm 0.0435$ | 610058.93 | `OK` |
| `a2_rank1_100x100` | $100 \times 100$ | `rank1` | **12.13x** | 0.0580 | 0.663 | 0.0788 | 0.740 | $0.0565 \pm 0.0111$ | $0.673 \pm 0.0232$ | 20173201.47 | `OK` |
| `a2_wide_80x200` | $80 \times 200$ | `wide` | **1.88x** | 0.0346 | 0.0684 | 0.0743 | 0.137 | $0.0379 \pm 0.0102$ | $0.0697 \pm 0.0077$ | 3410.92 | `OK` |
| `a2_tall_200x80` | $200 \times 80$ | `tall` | **1.92x** | 0.0387 | 0.0796 | 0.0659 | 0.150 | $0.0422 \pm 0.0093$ | $0.0798 \pm 0.0083$ | 4329.48 | `OK` |
| `a2_max_128x128` | $128 \times 128$ | `maximize` | **3.42x** | 0.0793 | 0.276 | 0.109 | 0.350 | $0.0820 \pm 0.0121$ | $0.279 \pm 0.0313$ | 1233885.41 | `OK` |
| `a2_unif_256x256` | $256 \times 256$ | `uniform` | **3.87x** | 0.317 | 1.256 | 0.422 | 1.643 | $0.321 \pm 0.0487$ | $1.238 \pm 0.116$ | 14858.73 | `OK` |
| `a3_unif_500x500` | $500 \times 500$ | `uniform` | **4.21x** | 1.215 | 5.213 | 1.590 | 7.703 | $1.256 \pm 0.141$ | $5.279 \pm 0.436$ | 16720.22 | `OK` |
| `a3_ties_500x500` | $500 \times 500$ | `integer_ties` | **1.69x** | 0.876 | 1.491 | 1.456 | 4.619 | $0.872 \pm 0.0492$ | $1.476 \pm 0.0481$ | 0.00 | `OK` |
| `a3_geom_500x500` | $500 \times 500$ | `geometric` | **1.63x** | 5.140 | 8.349 | 5.637 | 9.287 | $5.717 \pm 2.179$ | $9.103 \pm 2.642$ | 1396753.69 | `OK` |
| `a3_wide_250x1000` | $250 \times 1000$ | `wide` | **2.37x** | 0.351 | 0.806 | 0.742 | 3.683 | $0.347 \pm 0.0268$ | $0.823 \pm 0.0591$ | 2515.07 | `OK` |
| `a3_tall_1000x250` | $1000 \times 250$ | `tall` | **2.25x** | 0.408 | 0.945 | 0.821 | 3.778 | $0.422 \pm 0.0254$ | $0.947 \pm 0.0338$ | 2394.37 | `OK` |
| `a3_unif_1000x1000` | $1000 \times 1000$ | `uniform` | **4.71x** | 5.961 | 27.358 | 7.667 | 35.980 | $5.926 \pm 0.472$ | $27.926 \pm 2.256$ | 16203.23 | `OK` |
| `a3_unif_2000x2000` | $2000 \times 2000$ | `uniform` | **4.67x** | 30.014 | 137.194 | 38.911 | 182.795 | $29.540 \pm 4.154$ | $137.214 \pm 9.026$ | 16450.52 | `OK` |
<!-- END GENERATED:ASSIGN_PIPELINE_TABLE -->

### 6.3 LSAP Scalar vs. `GOEXPERIMENT=simd` (`AllAbsLE64`, `MinReducedSkip64`, `InitReducedRow64`, and `Min2ReducedRow64`)

<!-- BEGIN GENERATED:ASSIGN_SIMD_SUMMARY -->
- **Negative controls** (`max(rows, cols) < 32` with no `>= 8x8` tall transpose and either fused square `Minimize` non-sparse path or `rows * cols < 32`, so no AVX2 kernel runs): 1 of 3 have a 95% interval excluding 1.
- **Instances where AVX2 kernels run** (`max(rows, cols) >= 32`, tall `rows > cols` with `>= 8x8`, or fallback `AllAbsLE64`/`ValidateAndNegate64` at `rows * cols >= 32`): 18 faster, 1 slower, 0 with no detectable effect, out of 19.
<!-- END GENERATED:ASSIGN_SIMD_SUMMARY -->

<!-- BEGIN GENERATED:ASSIGN_SIMD_TABLE -->
| Problem ID | Shape ($m \times n$) | `max(m, n)` | AVX2 kernels reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | :---: | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `a1_canon_4x4` | $4 \times 4$ | 4 | no (control) | identical source | 0.98x [0.93x-1.04x] | 0.0005 | 0.0004 | 11 |
| `a1_unif_10x10` | $10 \times 10$ | 10 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.06x [1.02x-1.10x] | 0.0016 | 0.0014 | 11 |
| `a1_ties_20x20` | $20 \times 20$ | 20 | no (control) | identical source | 1.03x [0.93x-1.15x] | 0.0035 | 0.0036 | 11 |
| `a1_wide_16x32` | $16 \times 32$ | 32 | possible | SIMD faster | 1.08x [1.05x-1.11x] | 0.0036 | 0.0033 | 11 |
| `a1_tall_32x16` | $32 \times 16$ | 32 | possible | SIMD faster | 1.14x [1.09x-1.19x] | 0.0036 | 0.0031 | 11 |
| `a1_sparse_24x24` | $24 \times 24$ | 24 | possible | SIMD slower | 0.96x [0.92x-1.00x] | 0.0061 | 0.0064 | 11 |
| `a2_unif_64x64` | $64 \times 64$ | 64 | possible | SIMD faster | 1.28x [1.24x-1.33x] | 0.0295 | 0.0221 | 11 |
| `a2_unif_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.31x [1.15x-1.49x] | 0.0546 | 0.0403 | 11 |
| `a2_ties_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.79x [1.51x-2.12x] | 0.0475 | 0.0286 | 11 |
| `a2_geom_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.71x [1.64x-1.79x] | 0.134 | 0.0783 | 11 |
| `a2_rank1_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.21x [1.10x-1.33x] | 0.0580 | 0.0469 | 11 |
| `a2_wide_80x200` | $80 \times 200$ | 200 | possible | SIMD faster | 1.38x [1.20x-1.58x] | 0.0346 | 0.0272 | 11 |
| `a2_tall_200x80` | $200 \times 80$ | 200 | possible | SIMD faster | 1.34x [1.11x-1.62x] | 0.0387 | 0.0298 | 11 |
| `a2_max_128x128` | $128 \times 128$ | 128 | possible | SIMD faster | 1.39x [1.25x-1.55x] | 0.0793 | 0.0562 | 11 |
| `a2_unif_256x256` | $256 \times 256$ | 256 | possible | SIMD faster | 1.58x [1.48x-1.69x] | 0.317 | 0.188 | 11 |
| `a3_unif_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 1.69x [1.58x-1.81x] | 1.215 | 0.701 | 5 |
| `a3_ties_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.52x [2.32x-2.73x] | 0.876 | 0.337 | 5 |
| `a3_geom_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.66x [2.52x-2.82x] | 5.140 | 1.851 | 5 |
| `a3_wide_250x1000` | $250 \times 1000$ | 1000 | possible | SIMD faster | 1.83x [1.75x-1.92x] | 0.351 | 0.197 | 5 |
| `a3_tall_1000x250` | $1000 \times 250$ | 1000 | possible | SIMD faster | 1.58x [1.51x-1.66x] | 0.408 | 0.263 | 5 |
| `a3_unif_1000x1000` | $1000 \times 1000$ | 1000 | possible | SIMD faster | 1.71x [1.55x-1.88x] | 5.961 | 3.465 | 5 |
| `a3_unif_2000x2000` | $2000 \times 2000$ | 2000 | possible | SIMD faster | 1.53x [1.47x-1.60x] | 30.014 | 19.399 | 5 |
<!-- END GENERATED:ASSIGN_SIMD_TABLE -->

## 7. Production Binary Footprint and Linker Dead-Code Elimination

Standalone `CGO_ENABLED=0` binaries compiled across the four canonical `goblin/assign` and `goblin` build profiles (`bench/results/goblin_binary_size.json`), verifying that unreferenced `WithCertified`, `WithVIPRTrace`, `encoding/json`, and (in `goblin/assign`) `math/big` symbols are eliminated by the Go linker:

<!-- BEGIN GENERATED:BINARY_SIZE_TABLE -->
| Profile | Default Raw / Stripped (KiB) | `GOEXPERIMENT=simd` Raw / Stripped (KiB) | Stripped Delta vs. Default | `goblin` Text (KiB) | `math/big` Syms | `encoding/json` Syms | `VIPR` Syms | `Certif` Syms |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `assign` default (`LinearSum` + `SolveInto`) | 2822.7 / **1768.2** | 2858.1 / **1832.2** | baseline | 118.7 | `0` | `0` | `0` | `0` |
| `assign` certified (`+ assign.WithCertified(true)`) | 2942.9 / **1844.2** | 2980.6 / **1916.2** | +76.0 KiB (+4.3%) | 177.2 | `0` | `0` | `0` | `17` |
| `goblin` default (`Model.Solve`, `DefaultOptions`) | 5928.2 / **3784.2** | 5811.6 / **3804.2** | baseline | 1174.0 | `130` | `0` | `0` | `0` |
| `goblin` certified + VIPR (`+ WithCertified + WithVIPRTrace`) | 7488.1 / **4832.2** | 7333.9 / **4852.2** | +1048.0 KiB (+27.7%) | 1791.1 | `162` | `0` | `233` | `21` |
<!-- END GENERATED:BINARY_SIZE_TABLE -->

## 8. Combinatorial Group-Item Allocation (Automatic `Model.Solve` Dispatch vs. Pure Branch-and-Cut)

The 13-family combinatorial MAD corpus (`testdata/mad_corpus/manifest.json`; 131 randomized trials across the `pmad_base_g10_i2` base instance with exact Trial-0 optimum `24137`, 8 PMAD families across $G \in \{6, 10, 20\}$, $I \in \{4..12\}$, and $\lambda \in \{0.25, 1.0\}$, plus 4 random-weight controls) evaluates default `Model.Solve` (automatic algebraic MAD detection routed to `internal/mad`, alongside internal `StrategyDP` and `StrategyBruteForce` breakdowns when DFS states are at most `250,000`) against 250 ms-capped pure Branch-and-Cut (`WithCombinatorialSearch(false)` on `BackendGo`, in-process `BackendCBC`, and Python `PuLP + CBC` subprocess execution) with `1e-9` combinatorial parity and `[BestBound, Incumbent]` containment.

### 8.1 Aggregate Combinatorial MAD Summary

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Auto Trial (Med) Sum (ms) | DP Trial (Med) Sum (ms) | DFS Trial (Med) Sum (ms) | MILP Go Trial (Med) Sum (ms) [Opt] | In-Process CBC Trial (Med) Sum (ms) [Opt] | Python PuLP+CBC Trial (Med) Sum (ms) [Opt] | Equal-Family `MILP Go / Auto` [95% CI] | Equal-Family `CBC / Auto` [95% CI] | Equal-Family `Python / Auto` [95% CI] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| PMAD base (`G = 10, I = 2`) | 1 (11) | 0.361 (0.0322) | 0.101 (0.0091) | 0.993 (0.0900) | 908.7 (15.7) [8/11] | 710.9 (64.2) [11/11] | 1589.4 (178.7) [11/11] | **841.5x** | **1801.2x** | **3659.5x** |
| PMAD small & medium (`I <= 10`) | 6 (66) | 97.439 (8.810) | 95.042 (8.597) | 387.322 (35.085) [2/6] | 15638.2 (1500.6) [9/66] | 12678.4 (1162.5) [28/66] | 15892.1 (1448.8) [23/66] | **433.5x** [79.2x-2373.3x] | **310.9x** [83.4x-1159.1x] | **436.1x** [90.2x-2107.4x] |
| PMAD large (`I = 12`) | 2 (10) | 301.289 (60.327) | 299.869 (59.803) | skip (>250k) | 2502.2 (500.4) [0/10] | 2538.7 (507.1) [0/10] | 2760.6 (551.2) [0/10] | **8.9x** [0.1x-1002.5x] | **9.0x** [0.1x-915.6x] | **9.8x** [0.1x-707.4x] |
| Random-weight MAD controls (`I <= 12`) | 4 (44) | 4.927 (0.447) | 4.176 (0.379) | 291.222 (26.433) | 2201.4 (254.7) [39/44] | 3860.7 (370.7) [35/44] | 4995.5 (506.5) [34/44] | **122.3x** [22.1x-677.8x] | **603.6x** [279.3x-1304.5x] | **1174.6x** [521.0x-2648.2x] |
| **All 13 combinatorial MAD families** | 13 (131) | 404.015 (69.616) | 399.188 (68.788) | 679.537 (61.607) [7/13] | 21250.5 (2271.5) [56/131] | 19788.6 (2104.5) [74/131] | 25237.5 (2685.1) [68/131] | **170.0x** [54.5x-530.3x] | **253.2x** [86.1x-744.2x] | **388.5x** [114.1x-1323.7x] |
<!-- END GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->

### 8.2 Full 13-Family Combinatorial MAD Pipeline Comparison

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
| Problem ID | $G \times I \times T$ | $\lambda$ | Auto Strategy | Auto Med (ms) | DP Med (ms) | DFS Med (ms) | MILP Go 250 ms | In-Process CBC 250 ms | Python PuLP+CBC 250 ms | Trial 0 Obj | Parity |
| :--- | :---: | ---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `pmad_base_g10_i2` | $10 \times 2 \times 6$ | 1.00 | `DP` | 0.0322 | 0.0091 | 0.0900 | 15.75 (8/11 opt) | 64.23 (`Optimal`) | 178.68 (`Optimal`) | 24137.0 | `OK` |
| `pmad_g6_i6_lam025` | $6 \times 6 \times 6$ | 0.25 | `DP` | 0.111 | 0.0869 | 26.384 | 250.02 (5/11 opt) | 98.89 (`Optimal`) | 175.95 (`Optimal`) | 13259.5 | `OK` |
| `pmad_g6_i10_lam10` | $6 \times 10 \times 6$ | 1.00 | `DP` | 2.781 | 2.788 | skip (>250k) | 250.10 (`TimeLimit`) | 251.65 (1/11 opt) | 274.12 (`TimeLimit`) | 14018.0 | `OK` |
| `pmad_g6_i12_lam025` | $6 \times 12 \times 6$ | 0.25 | `DP` | 19.250 | 19.185 | skip (>250k) | 250.10 (`TimeLimit`) | 251.60 (`TimeLimit`) | 265.48 (`TimeLimit`) | 9787.0 | `OK` |
| `pmad_g10_i4_lam025` | $10 \times 4 \times 6$ | 0.25 | `DP` | 0.0617 | 0.0341 | 8.701 | 250.07 (4/11 opt) | 53.10 (`Optimal`) | 147.69 (`Optimal`) | 23954.0 | `OK` |
| `pmad_g10_i8_lam10` | $10 \times 8 \times 6$ | 1.00 | `DP` | 0.746 | 0.712 | skip (>250k) | 250.12 (`TimeLimit`) | 252.50 (3/11 opt) | 282.00 (`TimeLimit`) | 21928.0 | `OK` |
| `pmad_g10_i10_lam025` | $10 \times 10 \times 6$ | 0.25 | `DP` | 4.810 | 4.718 | skip (>250k) | 250.15 (`TimeLimit`) | 252.29 (1/11 opt) | 283.10 (1/11 opt) | 22570.0 | `OK` |
| `pmad_g20_i6_lam10` | $20 \times 6 \times 6$ | 1.00 | `DP` | 0.300 | 0.259 | skip (>250k) | 250.17 (`TimeLimit`) | 254.06 (1/11 opt) | 285.89 (`TimeLimit`) | 43530.0 | `OK` |
| `pmad_g20_i12_lam10` | $20 \times 12 \times 6$ | 1.00 | `DP` | 41.076 | 40.618 | skip (>250k) | 250.30 (`TimeLimit`) | 255.54 (`TimeLimit`) | 285.71 (`TimeLimit`) | 38256.0 | `OK` |
| `mad_comb_rand_g2_i4` | $2 \times 4 \times 6$ | 0.00 | `BruteForce` | 0.0146 | 0.0036 | 0.0022 | 0.52 (`Optimal`) | 10.68 (`Optimal`) | 34.11 (`Optimal`) | 4601.0 | `OK` |
| `mad_comb_rand_g2_i8` | $2 \times 8 \times 6$ | 0.00 | `BruteForce` | 0.0362 | 0.0315 | 0.0189 | 3.31 (`Optimal`) | 12.38 (`Optimal`) | 44.01 (`Optimal`) | 5975.0 | `OK` |
| `mad_comb_rand_g3_i9` | $3 \times 9 \times 6$ | 0.00 | `DP` | 0.0640 | 0.0429 | 0.247 | 17.50 (`Optimal`) | 96.24 (`Optimal`) | 164.92 (`Optimal`) | 7720.0 | `OK` |
| `mad_comb_rand_g4_i12` | $4 \times 12 \times 6$ | 0.00 | `DP` | 0.332 | 0.301 | 26.164 | 233.35 (6/11 opt) | 251.39 (2/11 opt) | 263.41 (1/11 opt) | 7905.0 | `OK` |
<!-- END GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
