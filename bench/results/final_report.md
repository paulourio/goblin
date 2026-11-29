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
- **Unified telemetry source**: fingerprint `7929382df4667f51` (working tree on top of commit `c8178e34a00fa53701e7f974fd64cbe47ec01e43`), Go toolchains default `go1.27.3-X:nodwarf5` and SIMD `go1.27.3-X:simd`, Linux kernel `6.18.64-gentoo-r1-x86_64`; the documentation gate rejects any telemetry file whose commit, fingerprint, toolchain SIMD mode, or kernel differs.
- **CPU affinity**: goblin `4`; Python + CBC `4`; Python + SciPy `4`.
- **Python MILP reference**: PuLP `4.2.0`, `CBC devel (git:c1c171ec)` (`cbc`, SHA-256 `0be2af228dd0056d`, `ratioGap=1e-6`, `allowableGap=1e-6`).
- **Python LSAP reference**: SciPy `1.18.1` (`scipy.optimize.linear_sum_assignment`, C++ `rectangular_lsap`), NumPy `2.5.4`.
- **CBC subprocess spawn floor**: 7.12 ms median on a 1-variable MILP and 6.90 ms median on a 1-variable LP (measured separately for provenance; summary tables report unadjusted wall times and paired ratios without floor subtraction).
- **goblin `WithCBC()` backend**: COIN-OR CBC/CLP `devel` (commit `c1c171ec`, vendored in `third_party/Cbc` and built with `-O3 -DNDEBUG`), linked in-process through `cgo` when built with `-tags cbc` (`gb.WithCBC()`). Both Python `PuLP + CBC` and in-process `BackendCBC` run the same `c1c171ec` solver stack at matching `1e-6` relative and absolute MIP gap tolerances; untouched default settings map `MaxCutPasses` to `passC = 30` on `BackendCBC`, neither backend caps nodes by default, and both honor explicit `WithMaxNodes` and `WithMaxCutPasses` overrides.
<!-- END GENERATED:PROVENANCE -->

## 2. Aggregate Workload Tier Summary

Tier 1 micro-models are dominated by Python subprocess spawn overhead, and the planted-gap MAD family is constructed so that root heuristics close the gap without branching; the bold row isolates solver-dominated Tier 2 and Tier 3 non-planted MILPs across paired trial instances.

<!-- BEGIN GENERATED:TIER_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `Py / Go` GeoMean [Clustered 95% CI] | Pooled Trial `Py / Go` | Equal-Family `Go / CBC` | `Go` Trial (Med) Sum (ms) | `CBC` Trial (Med) Sum (ms) | `Py` Trial (Med) Sum (ms) | Per-Instance `Py / Go` Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Canonical micro-models (`N <= 26`, spawn-dominated) | 10 (110) | **414.54x** [183.44x-936.79x] | 414.54x | 0.05x | 8.8 (0.7) | 145.3 (13.5) | 1150.6 (107.4) | 600.94x [40.72x-2943.33x] |
| Tier 2: Target p90 MILPs (`30 <= N <= 84`) | 13 (143) | **20.24x** [12.21x-33.55x] | 20.24x | 0.18x | 554.4 (35.8) | 1703.8 (151.5) | 4557.5 (437.4) | 24.44x [1.37x-165.99x] |
| Tier 3: Large tail MILPs (`145 <= N <= 4036`) | 8 (40) | **9.78x** [4.60x-20.80x] | 9.78x | 0.27x | 907.4 (169.7) | 2573.9 (526.0) | 6423.7 (1110.2) | 9.62x [1.08x-63.41x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **12.75x** [7.49x-21.70x] | 14.14x | 0.22x | 1131.4 (155.9) | 2922.0 (384.2) | 7063.6 (1023.4) | 13.12x [1.37x-165.99x] |
| Tier 3 non-MAD MILPs | 4 (20) | **7.27x** [1.31x-40.44x] | 7.27x | 0.30x | 586.1 (120.9) | 1275.7 (237.5) | 2893.3 (620.9) | 5.25x [1.44x-63.41x] |
| Planted-gap MAD family (zero root LP gap by design) | 8 (64) | **27.70x** [12.06x-63.64x] | 36.61x | 0.18x | 331.3 (49.6) | 1367.7 (294.4) | 4032.9 (534.8) | 35.64x [1.08x-176.81x] |
| Random-weight MAD (negative controls) | 3 (33) | **16.26x** [0.78x-337.81x] | 16.26x | 0.19x | 326.2 (21.4) | 958.2 (95.6) | 2315.9 (251.9) | 16.16x [1.37x-114.40x] |
| All non-planted families (Tiers 1-3) | 23 (229) | **52.39x** [21.57x-127.24x] | 64.43x | 0.12x | 1139.3 (156.6) | 3055.3 (396.6) | 8098.8 (1120.2) | 46.58x [1.37x-2943.33x] |
| All 31 synthetic corpus families | 31 (293) | **44.44x** [22.60x-87.40x] | 56.95x | 0.13x | 1470.6 (206.2) | 4423.0 (691.0) | 12131.8 (1655.0) | 40.49x [1.08x-2943.33x] |
<!-- END GENERATED:TIER_SUMMARY_TABLE -->

### 2.1 Pure-Go vs. In-Process C++ CBC Aggregate Summary

Comparing `BackendGo` directly against in-process `BackendCBC` removes Python MPS formatting and subprocess spawn overhead across the same five workload subsets:

<!-- BEGIN GENERATED:CBC_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `BackendCBC / BackendGo` Total [Clustered 95% CI] | Equal-Family `BackendCBC / BackendGo` Solve [Clustered 95% CI] | `BackendGo` Trial (Med) Sum (ms) | `BackendCBC` Trial (Med) Sum (ms) | Per-Instance `CBC / Go` Total Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Micro-models (`N <= 26`) | 10 (110) | **20.08x** [7.98x-50.54x] | **38.53x** [11.94x-124.38x] | 8.8 (0.7) | 145.3 (13.5) | 15.97x [2.38x-132.91x] |
| Tier 2: Medium MILPs (`30 <= N <= 84`) | 13 (143) | **5.41x** [3.96x-7.39x] | **6.04x** [4.21x-8.67x] | 554.4 (35.8) | 1703.8 (151.5) | 5.50x [0.58x-40.66x] |
| Tier 3: Large MILPs (`145 <= N <= 4036`) | 8 (40) | **3.75x** [2.10x-6.71x] | **4.10x** [2.21x-7.62x] | 907.4 (169.7) | 2573.9 (526.0) | 3.69x [0.39x-13.57x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **4.55x** [3.10x-6.67x] | **4.75x** [3.14x-7.19x] | 1131.4 (155.9) | 2922.0 (384.2) | 4.83x [0.58x-40.66x] |
| All 31 synthetic families | 31 (293) | **7.52x** [5.02x-11.26x] | **9.94x** [5.91x-16.70x] | 1470.6 (206.2) | 4423.0 (691.0) | 6.73x [0.39x-132.91x] |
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
| `t1_std_lp` | 3 | 3 | **679.9x** [474.6x-876.8x] | 0.01 | 6.85 | 0.00 | 6.78 | 0.005 | 0.065 | `OK` |
| `t1_std_lp_max` | 3 | 3 | **719.8x** [551.5x-978.4x] | 0.01 | 6.77 | 0.00 | 6.72 | 0.005 | 0.065 | `OK` |
| `t1_std_mip` | 3 | 3 | **720.7x** [460.6x-1136.6x] | 0.01 | 8.18 | 0.01 | 8.11 | 0.005 | 0.067 | `OK` |
| `t1_mip_float_obj` | 3 | 3 | **1033.2x** [883.5x-1273.0x] | 0.01 | 8.15 | 0.00 | 8.08 | 0.003 | 0.069 | `OK` |
| `t1_whiskas` | 6 | 5 | **592.7x** [305.1x-789.0x] | 0.01 | 7.47 | 0.01 | 7.37 | 0.006 | 0.099 | `OK` |
| `t1_furniture` | 2 | 3 | **297.8x** [82.4x-1089.4x] | 0.02 | 8.27 | 0.02 | 8.21 | 0.003 | 0.058 | `OK` |
| `t1_knapsack_12` | 12 | 3 | **109.6x** [52.7x-353.4x] | 0.11 | 10.08 | 0.10 | 9.97 | 0.008 | 0.103 | `OK` |
| `t1_infeasible_mip` | 2 | 1 | **2508.0x** [1992.9x-2943.3x] | 0.00 | 6.76 | 0.00 | 6.71 | 0.002 | 0.051 | `OK` |
| `t1_mad_g2_i4` | 26 | 34 | **129.0x** [64.7x-176.8x] | 0.07 | 10.58 | 0.05 | 10.35 | 0.028 | 0.233 | `OK` |
| `t1_mad_rand_g2_i4` | 26 | 34 | **65.7x** [40.7x-114.4x] | 0.49 | 34.29 | 0.46 | 34.05 | 0.027 | 0.235 | `OK` |
| `t2_mkp_30` | 30 | 6 | **10.4x** [5.1x-15.6x] | 2.49 | 30.09 | 2.47 | 29.90 | 0.022 | 0.191 | `OK` |
| `t2_mkp_50` | 50 | 8 | **5.6x** [2.8x-34.1x] | 5.18 | 19.11 | 5.15 | 18.83 | 0.032 | 0.277 | `OK` |
| `t2_cflp_36` | 36 | 11 | **54.4x** [23.4x-155.4x] | 0.19 | 10.33 | 0.16 | 10.12 | 0.021 | 0.183 | `OK` |
| `t2_cflp_49` | 49 | 13 | **29.1x** [19.0x-76.1x] | 0.44 | 11.21 | 0.40 | 10.99 | 0.036 | 0.219 | `OK` |
| `t2_gap_45` | 45 | 13 | **19.2x** [4.4x-65.5x] | 0.90 | 15.27 | 0.87 | 15.05 | 0.022 | 0.214 | `OK` |
| `t2_lotsizing_48` | 48 | 32 | **11.9x** [5.1x-31.1x] | 3.60 | 70.05 | 3.57 | 69.79 | 0.031 | 0.252 | `OK` |
| `t2_binpack_44` | 44 | 14 | **14.2x** [5.8x-27.6x] | 1.03 | 14.84 | 1.01 | 14.63 | 0.022 | 0.209 | `OK` |
| `t2_setcover_50` | 50 | 20 | **54.6x** [7.2x-166.0x] | 0.25 | 14.03 | 0.17 | 13.68 | 0.034 | 0.339 | `OK` |
| `t2_mad_g2_i8` | 34 | 38 | **60.7x** [53.5x-66.6x] | 0.17 | 10.44 | 0.13 | 10.13 | 0.035 | 0.303 | `OK` |
| `t2_mad_g3_i9` | 54 | 54 | **42.6x** [33.7x-56.6x] | 0.26 | 11.42 | 0.15 | 10.98 | 0.095 | 0.433 | `OK` |
| `t2_mad_g4_i12` | 84 | 72 | **34.5x** [32.6x-38.0x] | 0.38 | 13.04 | 0.30 | 12.39 | 0.079 | 0.636 | `OK` |
| `t2_mad_rand_g2_i8` | 34 | 38 | **9.6x** [3.4x-27.4x] | 3.36 | 48.82 | 3.27 | 48.51 | 0.040 | 0.306 | `OK` |
| `t2_mad_rand_g3_i9` | 54 | 54 | **6.8x** [1.4x-28.6x] | 17.58 | 168.75 | 17.51 | 168.31 | 0.064 | 0.450 | `OK` |
| `t3_mkp_200` | 200 | 8 | **4.3x** [3.2x-5.5x] | 25.06 | 119.01 | 24.98 | 118.37 | 0.088 | 0.635 | `OK` |
| `t3_cflp_300` | 300 | 34 | **30.4x** [7.3x-63.4x] | 6.52 | 256.07 | 6.42 | 255.15 | 0.111 | 0.938 | `OK` |
| `t3_lotsizing_504` | 504 | 336 | **2.5x** [1.4x-4.4x] | 81.07 | 163.80 | 80.83 | 161.83 | 0.231 | 1.937 | `OK` |
| `t3_sched_1000` | 1000 | 100 | **8.6x** [3.6x-12.9x] | 8.26 | 82.02 | 7.95 | 79.07 | 0.353 | 2.906 | `OK` |
| `t3_mad_g5_i20` | 145 | 95 | **30.9x** [23.9x-35.7x] | 0.60 | 19.09 | 0.47 | 17.90 | 0.140 | 1.072 | `OK` |
| `t3_mad_g6_i30` | 234 | 120 | **16.5x** [10.8x-24.4x] | 1.06 | 19.76 | 0.83 | 17.97 | 0.254 | 1.803 | `OK` |
| `t3_mad_g10_i100` | 1090 | 250 | **5.9x** [1.1x-15.1x] | 8.58 | 63.58 | 7.68 | 55.64 | 1.071 | 8.486 | `OK` |
| `t3_mad_g4_i1000` | 4036 | 1060 | **10.0x** [4.1x-24.2x] | 38.51 | 386.90 | 33.43 | 351.47 | 4.979 | 36.020 | `OK` |
<!-- END GENERATED:FULL_PIPELINE_TABLE -->

## 4. Scalar vs. `GOEXPERIMENT=simd` Build

Ratios are geometric means of per-trial `scalar / SIMD` solve times over the same instances, with 95% t-intervals on the log ratios. "Reachable" is a necessary condition only: the AVX2 `Dot64`/`Axpy64`/`Scale64` paths need a slice of length at least 32, which requires `n + m >= 32`.

<!-- BEGIN GENERATED:SIMD_SUMMARY -->
- **Negative controls** (`n + m < 32`, no AVX2 kernel can run): 3 of 8 have a 95% interval excluding 1. Observed shifts on these micro-models reflect binary code layout and run-to-run variance under `GOEXPERIMENT=simd`, not vector execution.
- **Instances where AVX2 can run**: 4 faster, 3 slower, 16 with no detectable effect, out of 23.
<!-- END GENERATED:SIMD_SUMMARY -->

<!-- BEGIN GENERATED:SIMD_EFFECT_TABLE -->
| Problem ID | `n + m` | AVX2 `Dot64`/`Axpy64` reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `t1_std_lp` | 6 | no (control) | identical source | 1.14x [0.99x-1.33x] | 0.004 | 0.004 | 11 |
| `t1_std_lp_max` | 6 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.19x [1.06x-1.34x] | 0.004 | 0.003 | 11 |
| `t1_std_mip` | 6 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.24x [1.10x-1.39x] | 0.006 | 0.005 | 11 |
| `t1_mip_float_obj` | 6 | no (control) | identical source | 0.91x [0.80x-1.02x] | 0.004 | 0.004 | 11 |
| `t1_whiskas` | 11 | no (control) | identical source | 0.97x [0.89x-1.06x] | 0.005 | 0.006 | 11 |
| `t1_furniture` | 5 | no (control) | identical source | 0.94x [0.87x-1.02x] | 0.016 | 0.018 | 11 |
| `t1_knapsack_12` | 15 | no (control) | identical source | 0.74x [0.51x-1.08x] | 0.102 | 0.105 | 11 |
| `t1_infeasible_mip` | 3 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.93x [0.87x-0.99x] | 0.000 | 0.000 | 11 |
| `t1_mad_g2_i4` | 60 | possible | no detectable effect | 1.23x [0.95x-1.59x] | 0.046 | 0.042 | 11 |
| `t1_mad_rand_g2_i4` | 60 | possible | no detectable effect | 1.02x [1.00x-1.04x] | 0.462 | 0.466 | 11 |
| `t2_mkp_30` | 36 | possible | no detectable effect | 1.01x [0.93x-1.10x] | 2.468 | 2.413 | 11 |
| `t2_mkp_50` | 58 | possible | no detectable effect | 0.97x [0.95x-1.00x] | 5.148 | 5.483 | 11 |
| `t2_cflp_36` | 47 | possible | no detectable effect | 0.98x [0.89x-1.06x] | 0.161 | 0.210 | 11 |
| `t2_cflp_49` | 62 | possible | SIMD faster | 1.27x [1.19x-1.35x] | 0.396 | 0.316 | 11 |
| `t2_gap_45` | 58 | possible | no detectable effect | 1.03x [0.95x-1.12x] | 0.874 | 0.870 | 11 |
| `t2_lotsizing_48` | 80 | possible | no detectable effect | 0.99x [0.94x-1.05x] | 3.568 | 3.539 | 11 |
| `t2_binpack_44` | 58 | possible | SIMD slower | 0.93x [0.89x-0.98x] | 1.007 | 1.029 | 11 |
| `t2_setcover_50` | 70 | possible | no detectable effect | 1.05x [0.99x-1.12x] | 0.174 | 0.159 | 11 |
| `t2_mad_g2_i8` | 72 | possible | SIMD slower | 0.78x [0.75x-0.81x] | 0.134 | 0.172 | 11 |
| `t2_mad_g3_i9` | 108 | possible | SIMD faster | 1.17x [1.10x-1.25x] | 0.153 | 0.126 | 11 |
| `t2_mad_g4_i12` | 156 | possible | SIMD slower | 0.92x [0.87x-0.97x] | 0.300 | 0.333 | 11 |
| `t2_mad_rand_g2_i8` | 72 | possible | no detectable effect | 1.00x [0.96x-1.04x] | 3.271 | 3.123 | 11 |
| `t2_mad_rand_g3_i9` | 108 | possible | no detectable effect | 1.00x [0.97x-1.03x] | 17.512 | 17.989 | 11 |
| `t3_mkp_200` | 208 | possible | SIMD faster | 1.07x [1.01x-1.13x] | 24.979 | 22.115 | 5 |
| `t3_cflp_300` | 334 | possible | no detectable effect | 1.03x [0.97x-1.08x] | 6.422 | 6.230 | 5 |
| `t3_lotsizing_504` | 840 | possible | no detectable effect | 1.02x [0.99x-1.05x] | 80.828 | 81.397 | 5 |
| `t3_sched_1000` | 1100 | possible | no detectable effect | 1.03x [0.86x-1.24x] | 7.951 | 7.581 | 5 |
| `t3_mad_g5_i20` | 240 | possible | no detectable effect | 1.04x [1.00x-1.09x] | 0.467 | 0.442 | 5 |
| `t3_mad_g6_i30` | 354 | possible | no detectable effect | 1.06x [0.95x-1.19x] | 0.834 | 0.833 | 5 |
| `t3_mad_g10_i100` | 1340 | possible | no detectable effect | 0.98x [0.87x-1.10x] | 7.685 | 7.999 | 5 |
| `t3_mad_g4_i1000` | 5096 | possible | SIMD faster | 1.10x [1.01x-1.19x] | 33.427 | 28.103 | 5 |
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
| `t1_whiskas` | **0.01** (1 / 0) | 0.01 (1 / 0) | 0.01 (1) | 0.01 (1) | 0.004 | 0.52 | 0.52 |
| `t1_furniture` | **0.02** (1 / 0) | 0.01 (1 / 0) | 0.01 (1) | 0.01 (1) | 0.003 | 1075.00 | 1075.00 |
| `t1_knapsack_12` | **0.10** (1 / 8) | 0.12 (2 / 8) | 0.17 (18) | 0.25 (35) | 0.008 | 513.24 | 578.65 |
| `t1_infeasible_mip` | **0.00** (0 / 0) | 0.00 (0 / 0) | 0.00 (0) | 0.00 (0) | 0.001 | 0.00 | 1.50 |
| `t1_mad_g2_i4` | **0.05** (1 / 0) | 0.06 (1 / 0) | 0.08 (1) | 0.62 (4) | 0.091 | 2400.00 | 2400.00 |
| `t1_mad_rand_g2_i4` | **0.46** (2 / 0) | 0.59 (12 / 0) | 0.57 (12) | 0.81 (109) | 0.109 | 4601.00 | 4257.00 |
| `t2_mkp_30` | **2.47** (5 / 9) | 3.31 (40 / 9) | 1.22 (51) | 1.11 (61) | 0.029 | 1917.24 | 1966.92 |
| `t2_mkp_50` | **5.15** (1 / 4) | 15.61 (2 / 4) | 6.04 (118) | 5.50 (111) | 0.049 | 2620.01 | 2648.37 |
| `t2_cflp_36` | **0.16** (1 / 2) | 0.26 (3 / 2) | 0.20 (7) | 0.20 (7) | 0.028 | 801.17 | 781.97 |
| `t2_cflp_49` | **0.40** (1 / 10) | 0.66 (4 / 10) | 0.32 (9) | 0.31 (9) | 0.041 | 909.02 | 827.30 |
| `t2_gap_45` | **0.87** (1 / 9) | 0.46 (1 / 9) | 1.85 (41) | 2.47 (60) | 0.032 | 195.18 | 178.04 |
| `t2_lotsizing_48` | **3.57** (2 / 37) | 7.93 (25 / 37) | 3.53 (162) | 3.73 (199) | 0.068 | 2245.81 | 2052.34 |
| `t2_binpack_44` | **1.01** (2 / 6) | 1.63 (5 / 6) | 9.19 (772) | 29.86 (1941) | 0.028 | 30.32 | 29.30 |
| `t2_setcover_50` | **0.17** (1 / 6) | 0.38 (2 / 6) | 0.68 (6) | 0.67 (6) | 0.032 | 58.10 | 56.84 |
| `t2_mad_g2_i8` | **0.13** (1 / 0) | 0.88 (8 / 0) | 0.76 (8) | 0.76 (9) | 0.107 | 2400.00 | 2400.00 |
| `t2_mad_g3_i9` | **0.15** (1 / 0) | 0.13 (2 / 0) | 0.12 (2) | 2.83 (13) | 0.249 | 4800.00 | 4800.00 |
| `t2_mad_g4_i12` | **0.30** (1 / 0) | 3.48 (22 / 0) | 3.17 (22) | 5.63 (23) | 0.368 | 8000.00 | 8000.00 |
| `t2_mad_rand_g2_i8` | **3.27** (43 / 0) | 3.22 (112 / 0) | 3.17 (112) | 3.91 (45) | 0.158 | 5975.00 | 5894.00 |
| `t2_mad_rand_g3_i9` | **17.51** (196 / 0) | 33.30 (188 / 0) | 33.48 (188) | 86.95 (682) | 0.300 | 7720.00 | 6060.00 |
| `t3_mkp_200` | **24.98** (250 / 14) | 113.29 (1135 / 16) | 235.22 (5000, `NodeLimit`) | 215.96 (5000, `NodeLimit`) | 0.138 | 12906.80 | 12955.46 |
| `t3_cflp_300` | **6.42** (1 / 28) | 20.77 (54 / 34) | 9.45 (116) | 9.45 (118) | 0.176 | 2187.30 | 2081.53 |
| `t3_lotsizing_504` | **80.83** (2 / 206) | 120.22 (376 / 206) | 250.06 (2772, `TimeLimit`) | 250.05 (2892, `TimeLimit`) | 0.751 | 13120.44 | 10518.99 |
| `t3_sched_1000` | **7.95** (31 / 55) | 29.34 (87 / 53) | 250.05 (1695, `TimeLimit`) | 250.09 (1684, `TimeLimit`) | 0.228 | 46818.28 | 46971.09 |
| `t3_mad_g5_i20` | **0.47** (1 / 0) | 3.53 (17 / 0) | 2.90 (17) | 0.55 (1) | 0.679 | 12000.00 | 12000.00 |
| `t3_mad_g6_i30` | **0.83** (1 / 0) | 9.08 (58 / 0) | 8.47 (58) | 14.41 (74) | 1.603 | 16800.00 | 16800.00 |
| `t3_mad_g10_i100` | **7.68** (2 / 0) | 22.64 (25 / 0) | 21.25 (25) | 250.46 (153, `TimeLimit`) | 2.729 | 88000.00 | 88000.00 |
| `t3_mad_g4_i1000` | **33.43** (1 / 0) | 32.99 (2 / 0) | 31.48 (2) | 250.85 (9, `TimeLimit`) | 57.223 | 208000.00 | 208000.00 |
<!-- END GENERATED:FULL_CHECKPOINT_TABLE -->

## 6. Linear Sum Assignment (`goblin/assign` vs. `scipy.optimize.linear_sum_assignment`)

The 22-family synthetic Linear Sum Assignment corpus (`testdata/assign_corpus/manifest.json`; 11 randomized trials per family for Tiers 1-2 and 5 for Tier 3, 200 instances in total) compares pure-Go `assign.LinearSumFlat` against SciPy's C++ `rectangular_lsap` extension in warm state on bit-identical `float64` cost matrices, timing `linear_sum_assignment` without post-solve NumPy array gather overhead.

### 6.1 Aggregate LSAP Tier Summary

<!-- BEGIN GENERATED:ASSIGN_TIER_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `SciPy Solve / goblin` GeoMean [Clustered 95% CI] | Pooled Trial `SciPy Solve / goblin` | Equal-Family `SciPy Total / goblin` | `goblin` Solve Trial (Med) Sum (ms) | SciPy Solve Trial (Med) Sum (ms) | Per-Instance `SciPy Solve / goblin` Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Micro/Small (`N <= 32`) | 6 (66) | **1.54x** [1.25x-1.91x] | 1.54x | 4.47x | 0.219 (0.0192) | 0.327 (0.0302) | 1.57x [0.87x-2.81x] |
| Tier 2: Medium / Target p90 (`64 <= N <= 256`) | 9 (99) | **2.86x** [1.76x-4.66x] | 2.86x | 2.64x | 10.125 (0.821) | 33.071 (2.977) | 2.62x [0.08x-17.29x] |
| Tier 3: Large Tail (`500 <= N <= 2000`) | 7 (35) | **2.72x** [1.76x-4.19x] | 2.72x | 3.62x | 234.849 (45.630) | 964.974 (192.927) | 2.38x [1.45x-5.43x] |
| Square families ($m = n$) | 16 (146) | **2.72x** [2.01x-3.68x] | 2.68x | 3.63x | 239.240 (45.553) | 987.370 (193.948) | 2.24x [0.89x-17.29x] |
| Rectangular families ($m \neq n$, wide and tall) | 6 (54) | **1.67x** [1.24x-2.24x] | 1.56x | 2.76x | 5.953 (0.918) | 11.001 (1.987) | 1.88x [0.08x-2.50x] |
| Degenerate / structured (ties, rank-1, geometric, sparse) | 7 (65) | **2.24x** [1.14x-4.43x] | 2.38x | 2.63x | 37.021 (6.647) | 65.229 (11.122) | 1.87x [0.89x-17.29x] |
| **All 22 synthetic LSAP families** | 22 (200) | **2.38x** [1.87x-3.03x] | 2.31x | 3.37x | 245.192 (46.471) | 998.372 (195.934) | 2.08x [0.08x-17.29x] |
<!-- END GENERATED:ASSIGN_TIER_SUMMARY_TABLE -->

### 6.2 Full 22-Family LSAP Pipeline Comparison

<!-- BEGIN GENERATED:ASSIGN_PIPELINE_TABLE -->
| Problem ID | Shape ($m \times n$) | Family | Paired `SciPy Solve / goblin` | GoSolve Med (ms) | SciPySolve Med (ms) | GoTotal Med (ms) | SciPyTotal Med (ms) | Go Solve Mean $\pm$ SD (ms) | SciPy Solve Mean $\pm$ SD (ms) | Trial 0 Obj | Parity |
| :--- | :---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `a1_canon_4x4` | $4 \times 4$ | `canonical` | **2.12x** | 0.0004 | 0.0010 | 0.0005 | 0.0126 | $0.0005 \pm 0.0001$ | $0.0010 \pm 0.0002$ | 275.00 | `OK` |
| `a1_unif_10x10` | $10 \times 10$ | `uniform` | **1.47x** | 0.0017 | 0.0025 | 0.0019 | 0.0106 | $0.0017 \pm 0.0004$ | $0.0024 \pm 0.0005$ | 18107.93 | `OK` |
| `a1_ties_20x20` | $20 \times 20$ | `integer_ties` | **1.65x** | 0.0036 | 0.0063 | 0.0052 | 0.0157 | $0.0039 \pm 0.0013$ | $0.0063 \pm 0.0017$ | 4.00 | `OK` |
| `a1_wide_16x32` | $16 \times 32$ | `wide` | **1.22x** | 0.0036 | 0.0041 | 0.0052 | 0.0147 | $0.0034 \pm 0.0007$ | $0.0041 \pm 0.0008$ | 5044.66 | `OK` |
| `a1_tall_32x16` | $32 \times 16$ | `tall` | **1.30x** | 0.0036 | 0.0049 | 0.0053 | 0.0156 | $0.0038 \pm 0.0010$ | $0.0049 \pm 0.0013$ | 2840.65 | `OK` |
| `a1_sparse_24x24` | $24 \times 24$ | `sparse` | **1.67x** | 0.0063 | 0.0114 | 0.0112 | 0.0338 | $0.0067 \pm 0.0021$ | $0.0110 \pm 0.0020$ | 2261.00 | `OK` |
| `a2_unif_64x64` | $64 \times 64$ | `uniform` | **2.74x** | 0.0297 | 0.0736 | 0.0417 | 0.100 | $0.0268 \pm 0.0067$ | $0.0719 \pm 0.0109$ | 16825.55 | `OK` |
| `a2_unif_100x100` | $100 \times 100$ | `uniform` | **3.37x** | 0.0535 | 0.184 | 0.0860 | 0.236 | $0.0542 \pm 0.0068$ | $0.183 \pm 0.0283$ | 15794.03 | `OK` |
| `a2_ties_100x100` | $100 \times 100$ | `integer_ties` | **2.02x** | 0.0492 | 0.0977 | 0.0883 | 0.148 | $0.0494 \pm 0.0114$ | $0.0990 \pm 0.0145$ | 1.00 | `OK` |
| `a2_geom_100x100` | $100 \times 100$ | `geometric` | **1.66x** | 0.140 | 0.229 | 0.165 | 0.269 | $0.149 \pm 0.0471$ | $0.241 \pm 0.0468$ | 610058.93 | `OK` |
| `a2_rank1_100x100` | $100 \times 100$ | `rank1` | **11.78x** | 0.0641 | 0.692 | 0.0859 | 0.769 | $0.0606 \pm 0.0105$ | $0.703 \pm 0.0296$ | 20173201.47 | `OK` |
| `a2_wide_80x200` | $80 \times 200$ | `wide` | **1.39x** | 0.0392 | 0.0711 | 0.0762 | 0.150 | $0.119 \pm 0.259$ | $0.0729 \pm 0.0080$ | 3410.92 | `OK` |
| `a2_tall_200x80` | $200 \times 80$ | `tall` | **1.94x** | 0.0412 | 0.0801 | 0.0704 | 0.159 | $0.0432 \pm 0.0096$ | $0.0826 \pm 0.0075$ | 4329.48 | `OK` |
| `a2_max_128x128` | $128 \times 128$ | `maximize` | **3.43x** | 0.0812 | 0.281 | 0.106 | 0.361 | $0.0844 \pm 0.0131$ | $0.288 \pm 0.0356$ | 1233885.41 | `OK` |
| `a2_unif_256x256` | $256 \times 256$ | `uniform` | **3.80x** | 0.323 | 1.268 | 0.438 | 1.735 | $0.335 \pm 0.0516$ | $1.264 \pm 0.121$ | 14858.73 | `OK` |
| `a3_unif_500x500` | $500 \times 500$ | `uniform` | **3.91x** | 1.328 | 5.177 | 1.703 | 8.046 | $1.358 \pm 0.133$ | $5.296 \pm 0.381$ | 16720.22 | `OK` |
| `a3_ties_500x500` | $500 \times 500$ | `integer_ties` | **1.64x** | 0.932 | 1.473 | 1.493 | 4.206 | $0.905 \pm 0.0574$ | $1.482 \pm 0.0567$ | 0.00 | `OK` |
| `a3_geom_500x500` | $500 \times 500$ | `geometric` | **1.59x** | 5.452 | 8.612 | 6.052 | 9.697 | $5.907 \pm 2.114$ | $9.230 \pm 2.700$ | 1396753.69 | `OK` |
| `a3_wide_250x1000` | $250 \times 1000$ | `wide` | **2.31x** | 0.378 | 0.822 | 0.773 | 3.851 | $0.366 \pm 0.0279$ | $0.845 \pm 0.0633$ | 2515.07 | `OK` |
| `a3_tall_1000x250` | $1000 \times 250$ | `tall` | **2.19x** | 0.452 | 1.004 | 0.857 | 4.112 | $0.453 \pm 0.0216$ | $0.994 \pm 0.0305$ | 2394.37 | `OK` |
| `a3_unif_1000x1000` | $1000 \times 1000$ | `uniform` | **4.62x** | 6.277 | 29.402 | 8.802 | 42.369 | $6.358 \pm 0.494$ | $29.410 \pm 2.348$ | 16203.23 | `OK` |
| `a3_unif_2000x2000` | $2000 \times 2000$ | `uniform` | **4.62x** | 30.811 | 146.437 | 41.129 | 202.943 | $31.623 \pm 3.319$ | $145.739 \pm 11.019$ | 16450.52 | `OK` |
<!-- END GENERATED:ASSIGN_PIPELINE_TABLE -->

### 6.3 LSAP Scalar vs. `GOEXPERIMENT=simd` (`AllAbsLE64`, `MinReducedSkip64`, `InitReducedRow64`, and `Min2ReducedRow64`)

<!-- BEGIN GENERATED:ASSIGN_SIMD_SUMMARY -->
- **Negative controls** (`max(rows, cols) < 32` with no `>= 8x8` tall transpose and either fused square `Minimize` non-sparse path or `rows * cols < 32`, so no AVX2 kernel runs): 2 of 3 have a 95% interval excluding 1.
- **Instances where AVX2 kernels run** (`max(rows, cols) >= 32`, tall `rows > cols` with `>= 8x8`, or fallback `AllAbsLE64`/`ValidateAndNegate64` at `rows * cols >= 32`): 17 faster, 1 slower, 1 with no detectable effect, out of 19.
<!-- END GENERATED:ASSIGN_SIMD_SUMMARY -->

<!-- BEGIN GENERATED:ASSIGN_SIMD_TABLE -->
| Problem ID | Shape ($m \times n$) | `max(m, n)` | AVX2 kernels reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | :---: | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `a1_canon_4x4` | $4 \times 4$ | 4 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.93x [0.89x-0.98x] | 0.0004 | 0.0005 | 11 |
| `a1_unif_10x10` | $10 \times 10$ | 10 | no (control) | identical source | 1.04x [1.00x-1.08x] | 0.0017 | 0.0015 | 11 |
| `a1_ties_20x20` | $20 \times 20$ | 20 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.97x [0.95x-0.99x] | 0.0036 | 0.0038 | 11 |
| `a1_wide_16x32` | $16 \times 32$ | 32 | possible | SIMD faster | 1.08x [1.05x-1.11x] | 0.0036 | 0.0034 | 11 |
| `a1_tall_32x16` | $32 \times 16$ | 32 | possible | SIMD faster | 1.17x [1.07x-1.27x] | 0.0036 | 0.0031 | 11 |
| `a1_sparse_24x24` | $24 \times 24$ | 24 | possible | SIMD slower | 0.98x [0.97x-1.00x] | 0.0063 | 0.0064 | 11 |
| `a2_unif_64x64` | $64 \times 64$ | 64 | possible | SIMD faster | 1.27x [1.24x-1.31x] | 0.0297 | 0.0230 | 11 |
| `a2_unif_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.22x [1.07x-1.39x] | 0.0535 | 0.0439 | 11 |
| `a2_ties_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.76x [1.59x-1.95x] | 0.0492 | 0.0292 | 11 |
| `a2_geom_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.65x [1.59x-1.71x] | 0.140 | 0.0833 | 11 |
| `a2_rank1_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.29x [1.21x-1.37x] | 0.0641 | 0.0495 | 11 |
| `a2_wide_80x200` | $80 \times 200$ | 200 | possible | no detectable effect | 1.79x [0.95x-3.36x] | 0.0392 | 0.0297 | 11 |
| `a2_tall_200x80` | $200 \times 80$ | 200 | possible | SIMD faster | 1.29x [1.08x-1.54x] | 0.0412 | 0.0316 | 11 |
| `a2_max_128x128` | $128 \times 128$ | 128 | possible | SIMD faster | 1.39x [1.24x-1.55x] | 0.0812 | 0.0575 | 11 |
| `a2_unif_256x256` | $256 \times 256$ | 256 | possible | SIMD faster | 1.56x [1.48x-1.66x] | 0.323 | 0.202 | 11 |
| `a3_unif_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 1.63x [1.49x-1.79x] | 1.328 | 0.792 | 5 |
| `a3_ties_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.48x [2.40x-2.55x] | 0.932 | 0.373 | 5 |
| `a3_geom_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.68x [2.57x-2.80x] | 5.452 | 1.927 | 5 |
| `a3_wide_250x1000` | $250 \times 1000$ | 1000 | possible | SIMD faster | 1.94x [1.82x-2.07x] | 0.378 | 0.201 | 5 |
| `a3_tall_1000x250` | $1000 \times 250$ | 1000 | possible | SIMD faster | 1.68x [1.57x-1.80x] | 0.452 | 0.267 | 5 |
| `a3_unif_1000x1000` | $1000 \times 1000$ | 1000 | possible | SIMD faster | 1.71x [1.56x-1.87x] | 6.277 | 3.635 | 5 |
| `a3_unif_2000x2000` | $2000 \times 2000$ | 2000 | possible | SIMD faster | 1.46x [1.36x-1.57x] | 30.811 | 21.883 | 5 |
<!-- END GENERATED:ASSIGN_SIMD_TABLE -->

## 7. Production Binary Footprint and Linker Dead-Code Elimination

Standalone `CGO_ENABLED=0` binaries compiled across the four canonical `goblin/assign` and `goblin` build profiles (`bench/results/goblin_binary_size.json`), verifying that unreferenced `WithCertified`, `WithVIPRTrace`, `encoding/json`, and (in `goblin/assign`) `math/big` symbols are eliminated by the Go linker:

<!-- BEGIN GENERATED:BINARY_SIZE_TABLE -->
| Profile | Default Raw / Stripped (KiB) | `GOEXPERIMENT=simd` Raw / Stripped (KiB) | Stripped Delta vs. Default | `goblin` Text (KiB) | `math/big` Syms | `encoding/json` Syms | `VIPR` Syms | `Certif` Syms |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `assign` default (`LinearSum` + `SolveInto`) | 2822.8 / **1768.2** | 2858.1 / **1832.2** | baseline | 118.7 | `0` | `0` | `0` | `0` |
| `assign` certified (`+ assign.WithCertified(true)`) | 2942.9 / **1844.2** | 2980.7 / **1916.2** | +76.0 KiB (+4.3%) | 177.2 | `0` | `0` | `0` | `17` |
| `goblin` default (`Model.Solve`, `DefaultOptions`) | 5925.5 / **3784.2** | 5810.4 / **3804.2** | baseline | 1172.3 | `130` | `0` | `0` | `0` |
| `goblin` certified + VIPR (`+ WithCertified + WithVIPRTrace`) | 7480.4 / **4832.2** | 7328.7 / **4848.2** | +1048.0 KiB (+27.7%) | 1789.5 | `162` | `0` | `233` | `21` |
<!-- END GENERATED:BINARY_SIZE_TABLE -->

## 8. Combinatorial Group-Item Allocation (Automatic `Model.Solve` Dispatch vs. Pure Branch-and-Cut)

The 13-family combinatorial MAD corpus (`testdata/mad_corpus/manifest.json`; 131 randomized trials across the `pmad_base_g10_i2` base instance with exact Trial-0 optimum `24137`, 8 PMAD families across $G \in \{6, 10, 20\}$, $I \in \{4..12\}$, and $\lambda \in \{0.25, 1.0\}$, plus 4 random-weight controls) evaluates default `Model.Solve` (automatic algebraic MAD detection routed to `internal/mad`, alongside internal `StrategyDP` and `StrategyBruteForce` breakdowns when DFS states are at most `250,000`) against 250 ms-capped pure Branch-and-Cut (`WithCombinatorialSearch(false)` on `BackendGo`, in-process `BackendCBC`, and Python `PuLP + CBC` subprocess execution) with `1e-9` combinatorial parity and `[BestBound, Incumbent]` containment.

### 8.1 Aggregate Combinatorial MAD Summary

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Auto Trial (Med) Sum (ms) | DP Trial (Med) Sum (ms) | DFS Trial (Med) Sum (ms) | MILP Go Trial (Med) Sum (ms) [Opt] | In-Process CBC Trial (Med) Sum (ms) [Opt] | Python PuLP+CBC Trial (Med) Sum (ms) [Opt] | Equal-Family `MILP Go / Auto` [95% CI] | Equal-Family `CBC / Auto` [95% CI] | Equal-Family `Python / Auto` [95% CI] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| PMAD base (`G = 10, I = 2`) | 1 (11) | 0.406 (0.0333) | 0.105 (0.0095) | 1.016 (0.0925) | 912.7 (16.3) [8/11] | 734.5 (64.6) [11/11] | 1652.9 (193.1) [11/11] | **780.6x** | **1686.4x** | **3444.8x** |
| PMAD small & medium (`I <= 10`) | 6 (66) | 100.166 (9.087) | 97.469 (8.866) | 397.242 (36.560) [2/6] | 15667.6 (1500.7) [9/66] | 12774.3 (1165.8) [27/66] | 16022.5 (1457.2) [23/66] | **425.7x** [76.7x-2363.4x] | **307.9x** [81.2x-1168.1x] | **431.4x** [87.8x-2119.2x] |
| PMAD large (`I = 12`) | 2 (10) | 310.120 (61.940) | 307.047 (61.284) | skip (>250k) | 2501.9 (500.3) [0/10] | 2545.1 (508.2) [0/10] | 2758.4 (551.0) [0/10] | **8.6x** [0.1x-1018.8x] | **8.8x** [0.1x-911.5x] | **9.5x** [0.1x-720.6x] |
| Random-weight MAD controls (`I <= 12`) | 4 (44) | 5.110 (0.459) | 4.240 (0.388) | 296.294 (26.838) | 2220.3 (260.0) [39/44] | 3896.1 (373.5) [35/44] | 5045.5 (511.2) [34/44] | **119.6x** [21.2x-675.6x] | **586.0x** [275.3x-1247.5x] | **1136.3x** [526.6x-2452.1x] |
| **All 13 combinatorial MAD families** | 13 (131) | 415.802 (71.519) | 408.861 (70.547) | 694.552 (63.490) [7/13] | 21302.5 (2277.3) [56/131] | 19950.0 (2112.1) [73/131] | 25479.3 (2712.5) [68/131] | **165.7x** [52.9x-518.7x] | **247.6x** [84.2x-728.0x] | **379.3x** [111.3x-1292.0x] |
<!-- END GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->

### 8.2 Full 13-Family Combinatorial MAD Pipeline Comparison

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
| Problem ID | $G \times I \times T$ | $\lambda$ | Auto Strategy | Auto Med (ms) | DP Med (ms) | DFS Med (ms) | MILP Go 250 ms | In-Process CBC 250 ms | Python PuLP+CBC 250 ms | Trial 0 Obj | Parity |
| :--- | :---: | ---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `pmad_base_g10_i2` | $10 \times 2 \times 6$ | 1.00 | `DP` | 0.0333 | 0.0095 | 0.0925 | 16.26 (8/11 opt) | 64.58 (`Optimal`) | 193.15 (`Optimal`) | 24137.0 | `OK` |
| `pmad_g6_i6_lam025` | $6 \times 6 \times 6$ | 0.25 | `DP` | 0.113 | 0.0881 | 27.776 | 250.02 (5/11 opt) | 101.23 (`Optimal`) | 176.87 (`Optimal`) | 13259.5 | `OK` |
| `pmad_g6_i10_lam10` | $6 \times 10 \times 6$ | 1.00 | `DP` | 2.907 | 2.878 | skip (>250k) | 250.08 (`TimeLimit`) | 251.97 (1/11 opt) | 274.40 (`TimeLimit`) | 14018.0 | `OK` |
| `pmad_g6_i12_lam025` | $6 \times 12 \times 6$ | 0.25 | `DP` | 19.834 | 19.471 | skip (>250k) | 250.12 (`TimeLimit`) | 251.86 (`TimeLimit`) | 265.77 (`TimeLimit`) | 9787.0 | `OK` |
| `pmad_g10_i4_lam025` | $10 \times 4 \times 6$ | 0.25 | `DP` | 0.0613 | 0.0340 | 8.784 | 250.06 (4/11 opt) | 53.93 (`Optimal`) | 151.76 (`Optimal`) | 23954.0 | `OK` |
| `pmad_g10_i8_lam10` | $10 \times 8 \times 6$ | 1.00 | `DP` | 0.783 | 0.739 | skip (>250k) | 250.10 (`TimeLimit`) | 252.66 (3/11 opt) | 282.51 (`TimeLimit`) | 21928.0 | `OK` |
| `pmad_g10_i10_lam025` | $10 \times 10 \times 6$ | 0.25 | `DP` | 4.914 | 4.866 | skip (>250k) | 250.21 (`TimeLimit`) | 252.34 (1/11 opt) | 283.57 (1/11 opt) | 22570.0 | `OK` |
| `pmad_g20_i6_lam10` | $20 \times 6 \times 6$ | 1.00 | `DP` | 0.308 | 0.261 | skip (>250k) | 250.24 (`TimeLimit`) | 253.70 (`TimeLimit`) | 288.06 (`TimeLimit`) | 43530.0 | `OK` |
| `pmad_g20_i12_lam10` | $20 \times 12 \times 6$ | 1.00 | `DP` | 42.105 | 41.813 | skip (>250k) | 250.19 (`TimeLimit`) | 256.30 (`TimeLimit`) | 285.22 (`TimeLimit`) | 38256.0 | `OK` |
| `mad_comb_rand_g2_i4` | $2 \times 4 \times 6$ | 0.00 | `BruteForce` | 0.0170 | 0.0041 | 0.0022 | 0.52 (`Optimal`) | 10.71 (`Optimal`) | 34.74 (`Optimal`) | 4601.0 | `OK` |
| `mad_comb_rand_g2_i8` | $2 \times 8 \times 6$ | 0.00 | `BruteForce` | 0.0375 | 0.0318 | 0.0187 | 3.14 (`Optimal`) | 12.57 (`Optimal`) | 45.42 (`Optimal`) | 5975.0 | `OK` |
| `mad_comb_rand_g3_i9` | $3 \times 9 \times 6$ | 0.00 | `DP` | 0.0676 | 0.0441 | 0.254 | 17.91 (`Optimal`) | 98.95 (`Optimal`) | 167.38 (`Optimal`) | 7720.0 | `OK` |
| `mad_comb_rand_g4_i12` | $4 \times 12 \times 6$ | 0.00 | `DP` | 0.337 | 0.308 | 26.563 | 238.39 (6/11 opt) | 251.31 (2/11 opt) | 263.67 (1/11 opt) | 7905.0 | `OK` |
<!-- END GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
