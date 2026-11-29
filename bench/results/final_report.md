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
- **Unified telemetry source**: fingerprint `73dc16e248beb715` (working tree on top of commit `59194c3d0be03ed6b3b2807de40cbdbec5c2d8a8`), Go toolchains default `go1.27.3-X:nodwarf5` and SIMD `go1.27.3-X:simd`, Linux kernel `6.18.64-gentoo-r1-x86_64`; the documentation gate rejects any telemetry file whose commit, fingerprint, toolchain SIMD mode, or kernel differs.
- **CPU affinity**: goblin `12`; Python + CBC `12`; Python + SciPy `12`.
- **Python MILP reference**: PuLP `4.2.0`, `CBC devel (git:c1c171ec)` (`cbc`, SHA-256 `0be2af228dd0056d`, `ratioGap=1e-6`, `allowableGap=1e-6`).
- **Python LSAP reference**: SciPy `1.18.1` (`scipy.optimize.linear_sum_assignment`, C++ `rectangular_lsap`), NumPy `2.5.4`.
- **CBC subprocess spawn floor**: 6.97 ms median on a 1-variable MILP and 6.64 ms median on a 1-variable LP (measured separately for provenance; summary tables report unadjusted wall times and paired ratios without floor subtraction).
- **goblin `WithCBC()` backend**: COIN-OR CBC/CLP `devel` (commit `c1c171ec`, vendored in `third_party/Cbc` and built with `-O3 -DNDEBUG`), linked in-process through `cgo` when built with `-tags cbc` (`gb.WithCBC()`). Both Python `PuLP + CBC` and in-process `BackendCBC` run the same `c1c171ec` solver stack at matching `1e-6` relative and absolute MIP gap tolerances; untouched default settings map `MaxCutPasses` to `passC = 30` on `BackendCBC`, neither backend caps nodes by default, and both honor explicit `WithMaxNodes` and `WithMaxCutPasses` overrides.
<!-- END GENERATED:PROVENANCE -->

## 2. Aggregate Workload Tier Summary

Tier 1 micro-models are dominated by Python subprocess spawn overhead, and the planted-gap MAD family is constructed so that root heuristics close the gap without branching; the bold row isolates solver-dominated Tier 2 and Tier 3 non-planted MILPs across paired trial instances.

<!-- BEGIN GENERATED:TIER_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `Py / Go` GeoMean [Clustered 95% CI] | Pooled Trial `Py / Go` | Equal-Family `Go / CBC` | `Go` Trial (Med) Sum (ms) | `CBC` Trial (Med) Sum (ms) | `Py` Trial (Med) Sum (ms) | Per-Instance `Py / Go` Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Canonical micro-models (`N <= 26`, spawn-dominated) | 10 (110) | **391.49x** [173.86x-881.54x] | 391.49x | 0.05x | 8.9 (0.8) | 148.9 (14.0) | 1113.9 (103.6) | 572.96x [41.85x-2662.99x] |
| Tier 2: Target p90 MILPs (`30 <= N <= 84`) | 13 (143) | **19.71x** [11.92x-32.57x] | 19.71x | 0.18x | 541.8 (35.2) | 1685.6 (149.7) | 4400.3 (423.3) | 23.45x [1.37x-161.73x] |
| Tier 3: Large tail MILPs (`145 <= N <= 4036`) | 8 (40) | **9.89x** [4.54x-21.53x] | 9.89x | 0.26x | 879.4 (163.1) | 2497.3 (504.0) | 6230.1 (1077.2) | 9.53x [1.09x-71.28x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **12.69x** [7.39x-21.79x] | 14.06x | 0.22x | 1104.1 (153.3) | 2864.3 (373.5) | 6842.8 (990.3) | 12.86x [1.37x-161.73x] |
| Tier 3 non-MAD MILPs | 4 (20) | **7.31x** [1.25x-42.70x] | 7.31x | 0.30x | 571.8 (118.9) | 1238.8 (229.0) | 2799.3 (598.8) | 5.03x [1.44x-71.28x] |
| Planted-gap MAD family (zero root LP gap by design) | 8 (64) | **26.64x** [11.91x-59.56x] | 34.49x | 0.17x | 318.1 (45.1) | 1330.9 (281.2) | 3895.9 (520.1) | 38.97x [1.09x-158.27x] |
| Random-weight MAD (negative controls) | 3 (33) | **16.49x** [0.80x-338.52x] | 16.49x | 0.19x | 316.2 (20.7) | 943.5 (93.7) | 2270.6 (248.9) | 15.41x [1.37x-112.43x] |
| All non-planted families (Tiers 1-3) | 23 (229) | **51.20x** [21.26x-123.33x] | 62.79x | 0.12x | 1111.9 (154.0) | 3000.9 (386.4) | 7848.4 (1084.0) | 47.46x [1.37x-2662.99x] |
| All 31 synthetic corpus families | 31 (293) | **43.25x** [22.14x-84.49x] | 55.09x | 0.13x | 1430.1 (199.1) | 4331.8 (667.7) | 11744.3 (1604.1) | 42.77x [1.09x-2662.99x] |
<!-- END GENERATED:TIER_SUMMARY_TABLE -->

### 2.1 Pure-Go vs. In-Process C++ CBC Aggregate Summary

Comparing `BackendGo` directly against in-process `BackendCBC` removes Python MPS formatting and subprocess spawn overhead across the same five workload subsets:

<!-- BEGIN GENERATED:CBC_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `BackendCBC / BackendGo` Total [Clustered 95% CI] | Equal-Family `BackendCBC / BackendGo` Solve [Clustered 95% CI] | `BackendGo` Trial (Med) Sum (ms) | `BackendCBC` Trial (Med) Sum (ms) | Per-Instance `CBC / Go` Total Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Micro-models (`N <= 26`) | 10 (110) | **21.03x** [8.59x-51.50x] | **40.71x** [12.82x-129.29x] | 8.9 (0.8) | 148.9 (14.0) | 16.59x [2.36x-141.19x] |
| Tier 2: Medium MILPs (`30 <= N <= 84`) | 13 (143) | **5.55x** [4.03x-7.64x] | **6.18x** [4.26x-8.98x] | 541.8 (35.2) | 1685.6 (149.7) | 5.63x [0.57x-43.46x] |
| Tier 3: Large MILPs (`145 <= N <= 4036`) | 8 (40) | **3.80x** [2.08x-6.92x] | **4.19x** [2.23x-7.89x] | 879.4 (163.1) | 2497.3 (504.0) | 3.61x [0.39x-14.08x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **4.63x** [3.13x-6.85x] | **4.86x** [3.18x-7.44x] | 1104.1 (153.3) | 2864.3 (373.5) | 5.06x [0.57x-43.46x] |
| All 31 synthetic families | 31 (293) | **7.73x** [5.16x-11.59x] | **10.27x** [6.09x-17.32x] | 1430.1 (199.1) | 4331.8 (667.7) | 7.00x [0.39x-141.19x] |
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
| `t1_std_lp` | 3 | 3 | **702.3x** [481.7x-874.4x] | 0.01 | 7.03 | 0.00 | 6.97 | 0.005 | 0.064 | `OK` |
| `t1_std_lp_max` | 3 | 3 | **635.2x** [311.6x-1026.0x] | 0.01 | 6.68 | 0.00 | 6.62 | 0.005 | 0.057 | `OK` |
| `t1_std_mip` | 3 | 3 | **668.5x** [493.1x-930.8x] | 0.01 | 7.38 | 0.01 | 7.33 | 0.006 | 0.062 | `OK` |
| `t1_mip_float_obj` | 3 | 3 | **1011.2x** [866.2x-1185.1x] | 0.01 | 7.58 | 0.00 | 7.53 | 0.003 | 0.067 | `OK` |
| `t1_whiskas` | 6 | 5 | **564.7x** [435.9x-748.5x] | 0.01 | 6.71 | 0.01 | 6.63 | 0.006 | 0.080 | `OK` |
| `t1_furniture` | 2 | 3 | **303.4x** [79.3x-1151.1x] | 0.02 | 8.60 | 0.02 | 8.53 | 0.004 | 0.064 | `OK` |
| `t1_knapsack_12` | 12 | 3 | **96.0x** [47.5x-269.3x] | 0.11 | 9.02 | 0.10 | 8.93 | 0.009 | 0.089 | `OK` |
| `t1_infeasible_mip` | 2 | 1 | **2220.9x** [1780.6x-2663.0x] | 0.00 | 6.61 | 0.00 | 6.52 | 0.003 | 0.050 | `OK` |
| `t1_mad_g2_i4` | 26 | 34 | **116.0x** [54.3x-158.3x] | 0.08 | 9.87 | 0.05 | 9.65 | 0.028 | 0.228 | `OK` |
| `t1_mad_rand_g2_i4` | 26 | 34 | **66.2x** [41.9x-112.4x] | 0.50 | 34.09 | 0.47 | 33.85 | 0.028 | 0.236 | `OK` |
| `t2_mkp_30` | 30 | 6 | **10.1x** [5.0x-15.3x] | 2.39 | 28.49 | 2.36 | 28.31 | 0.020 | 0.175 | `OK` |
| `t2_mkp_50` | 50 | 8 | **5.4x** [2.7x-32.6x] | 5.13 | 17.82 | 5.09 | 17.55 | 0.031 | 0.267 | `OK` |
| `t2_cflp_36` | 36 | 11 | **56.5x** [23.5x-161.7x] | 0.18 | 10.29 | 0.16 | 10.10 | 0.019 | 0.186 | `OK` |
| `t2_cflp_49` | 49 | 13 | **31.6x** [18.9x-76.2x] | 0.40 | 10.94 | 0.36 | 10.72 | 0.032 | 0.213 | `OK` |
| `t2_gap_45` | 45 | 13 | **18.2x** [4.3x-64.4x] | 0.88 | 14.77 | 0.86 | 14.57 | 0.028 | 0.207 | `OK` |
| `t2_lotsizing_48` | 48 | 32 | **11.7x** [4.9x-29.2x] | 4.05 | 68.20 | 4.00 | 67.96 | 0.035 | 0.240 | `OK` |
| `t2_binpack_44` | 44 | 14 | **13.3x** [5.4x-24.2x] | 1.02 | 13.75 | 1.00 | 13.55 | 0.024 | 0.204 | `OK` |
| `t2_setcover_50` | 50 | 20 | **53.2x** [7.1x-148.7x] | 0.19 | 12.40 | 0.15 | 12.08 | 0.039 | 0.324 | `OK` |
| `t2_mad_g2_i8` | 34 | 38 | **45.3x** [14.8x-62.7x] | 0.19 | 9.76 | 0.15 | 9.47 | 0.039 | 0.293 | `OK` |
| `t2_mad_g3_i9` | 54 | 54 | **53.8x** [41.1x-68.8x] | 0.19 | 10.39 | 0.12 | 9.96 | 0.053 | 0.418 | `OK` |
| `t2_mad_g4_i12` | 84 | 72 | **28.0x** [23.5x-35.3x] | 0.41 | 11.70 | 0.32 | 11.07 | 0.084 | 0.611 | `OK` |
| `t2_mad_rand_g2_i8` | 34 | 38 | **9.8x** [3.6x-26.4x] | 3.02 | 47.40 | 2.98 | 47.10 | 0.040 | 0.307 | `OK` |
| `t2_mad_rand_g3_i9` | 54 | 54 | **6.9x** [1.4x-28.8x] | 17.16 | 167.39 | 17.08 | 166.95 | 0.066 | 0.442 | `OK` |
| `t3_mkp_200` | 200 | 8 | **4.2x** [3.1x-5.3x] | 22.83 | 114.81 | 22.73 | 114.20 | 0.099 | 0.617 | `OK` |
| `t3_cflp_300` | 300 | 34 | **31.7x** [7.2x-71.3x] | 6.47 | 247.52 | 6.33 | 246.59 | 0.122 | 0.923 | `OK` |
| `t3_lotsizing_504` | 504 | 336 | **2.5x** [1.4x-4.4x] | 80.25 | 155.40 | 80.02 | 153.58 | 0.241 | 1.861 | `OK` |
| `t3_sched_1000` | 1000 | 100 | **8.8x** [4.0x-14.4x] | 9.35 | 81.11 | 8.79 | 78.12 | 0.338 | 2.790 | `OK` |
| `t3_mad_g5_i20` | 145 | 95 | **32.9x** [26.6x-38.9x] | 0.56 | 19.12 | 0.44 | 17.96 | 0.129 | 1.121 | `OK` |
| `t3_mad_g6_i30` | 234 | 120 | **16.5x** [11.1x-24.3x] | 1.08 | 19.32 | 0.81 | 17.52 | 0.236 | 1.785 | `OK` |
| `t3_mad_g10_i100` | 1090 | 250 | **5.7x** [1.1x-13.7x] | 8.76 | 63.66 | 7.42 | 55.96 | 1.330 | 8.195 | `OK` |
| `t3_mad_g4_i1000` | 4036 | 1060 | **10.3x** [4.6x-24.6x] | 33.82 | 376.27 | 29.60 | 341.45 | 4.414 | 34.972 | `OK` |
<!-- END GENERATED:FULL_PIPELINE_TABLE -->

## 4. Scalar vs. `GOEXPERIMENT=simd` Build

Ratios are geometric means of per-trial `scalar / SIMD` solve times over the same instances, with 95% t-intervals on the log ratios. "Reachable" is a necessary condition only: the AVX2 `Dot64`/`Axpy64`/`Scale64` paths need a slice of length at least 32, which requires `n + m >= 32`.

<!-- BEGIN GENERATED:SIMD_SUMMARY -->
- **Negative controls** (`n + m < 32`, no AVX2 kernel can run): 0 of 8 have a 95% interval excluding 1. Observed shifts on these micro-models reflect binary code layout and run-to-run variance under `GOEXPERIMENT=simd`, not vector execution.
- **Instances where AVX2 can run**: 3 faster, 0 slower, 20 with no detectable effect, out of 23.
<!-- END GENERATED:SIMD_SUMMARY -->

<!-- BEGIN GENERATED:SIMD_EFFECT_TABLE -->
| Problem ID | `n + m` | AVX2 `Dot64`/`Axpy64` reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `t1_std_lp` | 6 | no (control) | identical source | 1.02x [0.97x-1.08x] | 0.004 | 0.004 | 11 |
| `t1_std_lp_max` | 6 | no (control) | identical source | 1.07x [0.80x-1.43x] | 0.004 | 0.004 | 11 |
| `t1_std_mip` | 6 | no (control) | identical source | 1.01x [0.99x-1.04x] | 0.005 | 0.005 | 11 |
| `t1_mip_float_obj` | 6 | no (control) | identical source | 0.98x [0.93x-1.02x] | 0.004 | 0.004 | 11 |
| `t1_whiskas` | 11 | no (control) | identical source | 0.95x [0.90x-1.00x] | 0.005 | 0.005 | 11 |
| `t1_furniture` | 5 | no (control) | identical source | 1.01x [0.94x-1.09x] | 0.016 | 0.016 | 11 |
| `t1_knapsack_12` | 15 | no (control) | identical source | 1.03x [0.99x-1.06x] | 0.103 | 0.100 | 11 |
| `t1_infeasible_mip` | 3 | no (control) | identical source | 1.02x [0.98x-1.07x] | 0.000 | 0.000 | 11 |
| `t1_mad_g2_i4` | 60 | possible | SIMD faster | 1.10x [1.02x-1.18x] | 0.049 | 0.044 | 11 |
| `t1_mad_rand_g2_i4` | 60 | possible | no detectable effect | 0.99x [0.97x-1.01x] | 0.468 | 0.474 | 11 |
| `t2_mkp_30` | 36 | possible | no detectable effect | 1.02x [0.97x-1.08x] | 2.363 | 2.375 | 11 |
| `t2_mkp_50` | 58 | possible | no detectable effect | 0.99x [0.98x-1.00x] | 5.094 | 5.100 | 11 |
| `t2_cflp_36` | 47 | possible | no detectable effect | 1.01x [0.97x-1.05x] | 0.160 | 0.159 | 11 |
| `t2_cflp_49` | 62 | possible | no detectable effect | 1.00x [0.91x-1.10x] | 0.362 | 0.378 | 11 |
| `t2_gap_45` | 58 | possible | no detectable effect | 1.02x [0.99x-1.04x] | 0.860 | 0.847 | 11 |
| `t2_lotsizing_48` | 80 | possible | no detectable effect | 1.01x [0.99x-1.02x] | 4.003 | 3.923 | 11 |
| `t2_binpack_44` | 58 | possible | no detectable effect | 1.00x [0.99x-1.01x] | 0.995 | 1.010 | 11 |
| `t2_setcover_50` | 70 | possible | no detectable effect | 1.01x [1.00x-1.03x] | 0.147 | 0.149 | 11 |
| `t2_mad_g2_i8` | 72 | possible | no detectable effect | 1.06x [0.80x-1.40x] | 0.150 | 0.155 | 11 |
| `t2_mad_g3_i9` | 108 | possible | no detectable effect | 1.01x [0.97x-1.05x] | 0.123 | 0.123 | 11 |
| `t2_mad_g4_i12` | 156 | possible | no detectable effect | 0.96x [0.91x-1.00x] | 0.322 | 0.336 | 11 |
| `t2_mad_rand_g2_i8` | 72 | possible | no detectable effect | 0.98x [0.95x-1.00x] | 2.981 | 3.203 | 11 |
| `t2_mad_rand_g3_i9` | 108 | possible | no detectable effect | 1.01x [0.99x-1.02x] | 17.078 | 17.037 | 11 |
| `t3_mkp_200` | 208 | possible | SIMD faster | 1.07x [1.02x-1.14x] | 22.735 | 21.680 | 5 |
| `t3_cflp_300` | 334 | possible | no detectable effect | 1.02x [0.98x-1.06x] | 6.329 | 6.175 | 5 |
| `t3_lotsizing_504` | 840 | possible | no detectable effect | 1.01x [1.00x-1.03x] | 80.016 | 80.626 | 5 |
| `t3_sched_1000` | 1100 | possible | no detectable effect | 1.02x [1.00x-1.05x] | 8.795 | 8.520 | 5 |
| `t3_mad_g5_i20` | 240 | possible | no detectable effect | 1.00x [0.95x-1.04x] | 0.437 | 0.442 | 5 |
| `t3_mad_g6_i30` | 354 | possible | no detectable effect | 0.98x [0.85x-1.12x] | 0.815 | 0.858 | 5 |
| `t3_mad_g10_i100` | 1340 | possible | no detectable effect | 1.00x [0.99x-1.02x] | 7.419 | 7.292 | 5 |
| `t3_mad_g4_i1000` | 5096 | possible | SIMD faster | 1.07x [1.02x-1.12x] | 29.598 | 28.295 | 5 |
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
| `t1_knapsack_12` | **0.10** (1 / 8) | 0.12 (2 / 8) | 0.17 (18) | 0.25 (35) | 0.008 | 513.24 | 578.65 |
| `t1_infeasible_mip` | **0.00** (0 / 0) | 0.00 (0 / 0) | 0.00 (0) | 0.00 (0) | 0.001 | 0.00 | 1.50 |
| `t1_mad_g2_i4` | **0.05** (1 / 0) | 0.06 (1 / 0) | 0.08 (1) | 0.62 (4) | 0.089 | 2400.00 | 2400.00 |
| `t1_mad_rand_g2_i4` | **0.47** (2 / 0) | 0.58 (12 / 0) | 0.58 (12) | 0.81 (109) | 0.109 | 4601.00 | 4257.00 |
| `t2_mkp_30` | **2.36** (5 / 9) | 3.19 (40 / 9) | 1.18 (51) | 1.11 (61) | 0.028 | 1917.24 | 1966.92 |
| `t2_mkp_50` | **5.09** (1 / 4) | 14.87 (2 / 4) | 5.74 (118) | 5.30 (111) | 0.043 | 2620.01 | 2648.37 |
| `t2_cflp_36` | **0.16** (1 / 2) | 0.24 (3 / 2) | 0.18 (7) | 0.18 (7) | 0.026 | 801.17 | 781.97 |
| `t2_cflp_49` | **0.36** (1 / 10) | 0.68 (4 / 10) | 0.34 (9) | 0.32 (9) | 0.039 | 909.02 | 827.30 |
| `t2_gap_45` | **0.86** (1 / 9) | 0.45 (1 / 9) | 1.83 (41) | 2.13 (60) | 0.028 | 195.18 | 178.04 |
| `t2_lotsizing_48` | **4.00** (2 / 37) | 7.32 (25 / 37) | 3.47 (162) | 4.07 (199) | 0.069 | 2245.81 | 2052.34 |
| `t2_binpack_44` | **1.00** (2 / 6) | 1.55 (5 / 6) | 9.76 (772) | 29.70 (1941) | 0.029 | 30.32 | 29.30 |
| `t2_setcover_50` | **0.15** (1 / 6) | 0.40 (2 / 6) | 0.74 (6) | 0.67 (6) | 0.032 | 58.10 | 56.84 |
| `t2_mad_g2_i8` | **0.15** (1 / 0) | 0.89 (8 / 0) | 0.77 (8) | 0.76 (9) | 0.106 | 2400.00 | 2400.00 |
| `t2_mad_g3_i9` | **0.12** (1 / 0) | 0.15 (2 / 0) | 0.17 (2) | 2.83 (13) | 0.253 | 4800.00 | 4800.00 |
| `t2_mad_g4_i12` | **0.32** (1 / 0) | 3.45 (22 / 0) | 3.20 (22) | 5.58 (23) | 0.379 | 8000.00 | 8000.00 |
| `t2_mad_rand_g2_i8` | **2.98** (43 / 0) | 3.14 (112 / 0) | 3.05 (112) | 4.30 (45) | 0.164 | 5975.00 | 5894.00 |
| `t2_mad_rand_g3_i9` | **17.08** (196 / 0) | 32.48 (188 / 0) | 32.61 (188) | 84.91 (682) | 0.291 | 7720.00 | 6060.00 |
| `t3_mkp_200` | **22.73** (250 / 14) | 109.11 (1135 / 16) | 223.50 (5000, `NodeLimit`) | 207.08 (5000, `NodeLimit`) | 0.129 | 12906.80 | 12955.46 |
| `t3_cflp_300` | **6.33** (1 / 28) | 20.45 (54 / 34) | 9.29 (116) | 9.45 (118) | 0.179 | 2187.30 | 2081.53 |
| `t3_lotsizing_504` | **80.02** (2 / 206) | 119.52 (376 / 206) | 250.07 (2803, `TimeLimit`) | 250.05 (2920, `TimeLimit`) | 0.738 | 13120.44 | 10518.99 |
| `t3_sched_1000` | **8.79** (31 / 55) | 27.84 (87 / 53) | 250.09 (1733, `TimeLimit`) | 250.13 (1749, `TimeLimit`) | 0.226 | 46818.28 | 46971.09 |
| `t3_mad_g5_i20` | **0.44** (1 / 0) | 3.18 (17 / 0) | 2.81 (17) | 0.50 (1) | 0.638 | 12000.00 | 12000.00 |
| `t3_mad_g6_i30` | **0.81** (1 / 0) | 9.17 (58 / 0) | 8.99 (58) | 14.25 (74) | 1.579 | 16800.00 | 16800.00 |
| `t3_mad_g10_i100` | **7.42** (2 / 0) | 21.73 (25 / 0) | 20.91 (25) | 250.17 (158, `TimeLimit`) | 2.622 | 88000.00 | 88000.00 |
| `t3_mad_g4_i1000` | **29.60** (1 / 0) | 31.85 (2 / 0) | 30.92 (2) | 250.23 (9, `TimeLimit`) | 58.085 | 208000.00 | 208000.00 |
<!-- END GENERATED:FULL_CHECKPOINT_TABLE -->

## 6. Linear Sum Assignment (`goblin/assign` vs. `scipy.optimize.linear_sum_assignment`)

The 22-family synthetic Linear Sum Assignment corpus (`testdata/assign_corpus/manifest.json`; 11 randomized trials per family for Tiers 1-2 and 5 for Tier 3, 200 instances in total) compares pure-Go `assign.LinearSumFlat` against SciPy's C++ `rectangular_lsap` extension in warm state on bit-identical `float64` cost matrices, timing `linear_sum_assignment` without post-solve NumPy array gather overhead.

### 6.1 Aggregate LSAP Tier Summary

<!-- BEGIN GENERATED:ASSIGN_TIER_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `SciPy Solve / goblin` GeoMean [Clustered 95% CI] | Pooled Trial `SciPy Solve / goblin` | Equal-Family `SciPy Total / goblin` | `goblin` Solve Trial (Med) Sum (ms) | SciPy Solve Trial (Med) Sum (ms) | Per-Instance `SciPy Solve / goblin` Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Micro/Small (`N <= 32`) | 6 (66) | **1.52x** [1.26x-1.82x] | 1.52x | 4.75x | 0.206 (0.0183) | 0.310 (0.0285) | 1.49x [0.96x-2.56x] |
| Tier 2: Medium / Target p90 (`64 <= N <= 256`) | 9 (99) | **2.93x** [1.84x-4.67x] | 2.93x | 2.94x | 9.146 (0.794) | 32.285 (2.932) | 2.53x [1.18x-15.46x] |
| Tier 3: Large Tail (`500 <= N <= 2000`) | 7 (35) | **2.78x** [1.79x-4.32x] | 2.78x | 3.63x | 233.661 (45.646) | 937.594 (187.766) | 2.50x [1.44x-6.60x] |
| Square families ($m = n$) | 16 (146) | **2.71x** [1.99x-3.68x] | 2.65x | 3.78x | 238.199 (45.628) | 959.463 (188.804) | 2.21x [0.96x-15.46x] |
| Rectangular families ($m \neq n$, wide and tall) | 6 (54) | **1.77x** [1.30x-2.41x] | 1.66x | 3.11x | 4.814 (0.830) | 10.727 (1.923) | 1.85x [1.09x-2.57x] |
| Degenerate / structured (ties, rank-1, geometric, sparse) | 7 (65) | **2.25x** [1.13x-4.49x] | 2.40x | 2.88x | 36.347 (6.263) | 64.353 (10.848) | 1.82x [0.96x-15.46x] |
| **All 22 synthetic LSAP families** | 22 (200) | **2.41x** [1.89x-3.07x] | 2.34x | 3.58x | 243.013 (46.458) | 970.190 (190.727) | 2.01x [0.96x-15.46x] |
<!-- END GENERATED:ASSIGN_TIER_SUMMARY_TABLE -->

### 6.2 Full 22-Family LSAP Pipeline Comparison

<!-- BEGIN GENERATED:ASSIGN_PIPELINE_TABLE -->
| Problem ID | Shape ($m \times n$) | Family | Paired `SciPy Solve / goblin` | GoSolve Med (ms) | SciPySolve Med (ms) | GoTotal Med (ms) | SciPyTotal Med (ms) | Go Solve Mean $\pm$ SD (ms) | SciPy Solve Mean $\pm$ SD (ms) | Trial 0 Obj | Parity |
| :--- | :---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `a1_canon_4x4` | $4 \times 4$ | `canonical` | **1.86x** | 0.0005 | 0.0009 | 0.0005 | 0.0114 | $0.0005 \pm 0.0001$ | $0.0009 \pm 0.0001$ | 275.00 | `OK` |
| `a1_unif_10x10` | $10 \times 10$ | `uniform` | **1.52x** | 0.0016 | 0.0024 | 0.0019 | 0.0103 | $0.0016 \pm 0.0004$ | $0.0024 \pm 0.0005$ | 18107.93 | `OK` |
| `a1_ties_20x20` | $20 \times 20$ | `integer_ties` | **1.67x** | 0.0035 | 0.0059 | 0.0048 | 0.0146 | $0.0035 \pm 0.0007$ | $0.0059 \pm 0.0016$ | 4.00 | `OK` |
| `a1_wide_16x32` | $16 \times 32$ | `wide` | **1.20x** | 0.0033 | 0.0039 | 0.0044 | 0.0140 | $0.0032 \pm 0.0006$ | $0.0039 \pm 0.0008$ | 5044.66 | `OK` |
| `a1_tall_32x16` | $32 \times 16$ | `tall` | **1.26x** | 0.0034 | 0.0043 | 0.0043 | 0.0144 | $0.0034 \pm 0.0007$ | $0.0043 \pm 0.0008$ | 2840.65 | `OK` |
| `a1_sparse_24x24` | $24 \times 24$ | `sparse` | **1.70x** | 0.0061 | 0.0110 | 0.0110 | 0.0330 | $0.0064 \pm 0.0019$ | $0.0108 \pm 0.0020$ | 2261.00 | `OK` |
| `a2_unif_64x64` | $64 \times 64$ | `uniform` | **2.62x** | 0.0287 | 0.0702 | 0.0349 | 0.0961 | $0.0262 \pm 0.0061$ | $0.0674 \pm 0.0103$ | 16825.55 | `OK` |
| `a2_unif_100x100` | $100 \times 100$ | `uniform` | **3.22x** | 0.0521 | 0.173 | 0.0729 | 0.220 | $0.0543 \pm 0.0110$ | $0.174 \pm 0.0256$ | 15794.03 | `OK` |
| `a2_ties_100x100` | $100 \times 100$ | `integer_ties` | **2.10x** | 0.0478 | 0.0944 | 0.0695 | 0.143 | $0.0451 \pm 0.0039$ | $0.0952 \pm 0.0142$ | 1.00 | `OK` |
| `a2_geom_100x100` | $100 \times 100$ | `geometric` | **1.59x** | 0.140 | 0.221 | 0.161 | 0.267 | $0.152 \pm 0.0517$ | $0.235 \pm 0.0451$ | 610058.93 | `OK` |
| `a2_rank1_100x100` | $100 \times 100$ | `rank1` | **12.02x** | 0.0605 | 0.676 | 0.0753 | 0.751 | $0.0575 \pm 0.0103$ | $0.682 \pm 0.0300$ | 20173201.47 | `OK` |
| `a2_wide_80x200` | $80 \times 200$ | `wide` | **1.96x** | 0.0363 | 0.0684 | 0.0633 | 0.142 | $0.0358 \pm 0.0039$ | $0.0700 \pm 0.0076$ | 3410.92 | `OK` |
| `a2_tall_200x80` | $200 \times 80$ | `tall` | **1.90x** | 0.0407 | 0.0780 | 0.0658 | 0.151 | $0.0423 \pm 0.0084$ | $0.0793 \pm 0.0066$ | 4329.48 | `OK` |
| `a2_max_128x128` | $128 \times 128$ | `maximize` | **3.40x** | 0.0815 | 0.280 | 0.105 | 0.359 | $0.0827 \pm 0.0111$ | $0.281 \pm 0.0302$ | 1233885.41 | `OK` |
| `a2_unif_256x256` | $256 \times 256$ | `uniform` | **3.77x** | 0.307 | 1.271 | 0.462 | 1.667 | $0.335 \pm 0.0613$ | $1.252 \pm 0.115$ | 14858.73 | `OK` |
| `a3_unif_500x500` | $500 \times 500$ | `uniform` | **4.06x** | 1.228 | 5.174 | 1.617 | 7.837 | $1.308 \pm 0.206$ | $5.275 \pm 0.410$ | 16720.22 | `OK` |
| `a3_ties_500x500` | $500 \times 500$ | `integer_ties` | **1.61x** | 0.916 | 1.455 | 1.497 | 4.305 | $0.904 \pm 0.0400$ | $1.455 \pm 0.0518$ | 0.00 | `OK` |
| `a3_geom_500x500` | $500 \times 500$ | `geometric` | **1.62x** | 5.090 | 8.384 | 5.708 | 9.401 | $5.783 \pm 2.205$ | $9.152 \pm 2.653$ | 1396753.69 | `OK` |
| `a3_wide_250x1000` | $250 \times 1000$ | `wide` | **2.33x** | 0.343 | 0.815 | 0.721 | 3.787 | $0.365 \pm 0.0785$ | $0.839 \pm 0.0586$ | 2515.07 | `OK` |
| `a3_tall_1000x250` | $1000 \times 250$ | `tall` | **2.34x** | 0.404 | 0.953 | 0.808 | 3.779 | $0.411 \pm 0.0153$ | $0.960 \pm 0.0294$ | 2394.37 | `OK` |
| `a3_unif_1000x1000` | $1000 \times 1000$ | `uniform` | **5.07x** | 5.783 | 28.055 | 7.668 | 37.770 | $5.684 \pm 0.309$ | $28.885 \pm 2.936$ | 16203.23 | `OK` |
| `a3_unif_2000x2000` | $2000 \times 2000$ | `uniform` | **4.40x** | 31.882 | 142.929 | 43.190 | 185.685 | $32.278 \pm 5.016$ | $140.952 \pm 10.508$ | 16450.52 | `OK` |
<!-- END GENERATED:ASSIGN_PIPELINE_TABLE -->

### 6.3 LSAP Scalar vs. `GOEXPERIMENT=simd` (`AllAbsLE64`, `MinReducedSkip64`, `InitReducedRow64`, and `Min2ReducedRow64`)

<!-- BEGIN GENERATED:ASSIGN_SIMD_SUMMARY -->
- **Negative controls** (`max(rows, cols) < 32` with no `>= 8x8` tall transpose and either fused square `Minimize` non-sparse path or `rows * cols < 32`, so no AVX2 kernel runs): 1 of 3 have a 95% interval excluding 1.
- **Instances where AVX2 kernels run** (`max(rows, cols) >= 32`, tall `rows > cols` with `>= 8x8`, or fallback `AllAbsLE64`/`ValidateAndNegate64` at `rows * cols >= 32`): 17 faster, 1 slower, 1 with no detectable effect, out of 19.
<!-- END GENERATED:ASSIGN_SIMD_SUMMARY -->

<!-- BEGIN GENERATED:ASSIGN_SIMD_TABLE -->
| Problem ID | Shape ($m \times n$) | `max(m, n)` | AVX2 kernels reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | :---: | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `a1_canon_4x4` | $4 \times 4$ | 4 | no (control) | identical source | 1.03x [0.97x-1.09x] | 0.0005 | 0.0005 | 11 |
| `a1_unif_10x10` | $10 \times 10$ | 10 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.03x [1.00x-1.07x] | 0.0016 | 0.0015 | 11 |
| `a1_ties_20x20` | $20 \times 20$ | 20 | no (control) | identical source | 0.96x [0.90x-1.02x] | 0.0035 | 0.0036 | 11 |
| `a1_wide_16x32` | $16 \times 32$ | 32 | possible | SIMD faster | 1.04x [1.00x-1.08x] | 0.0033 | 0.0033 | 11 |
| `a1_tall_32x16` | $32 \times 16$ | 32 | possible | no detectable effect | 1.04x [0.98x-1.11x] | 0.0034 | 0.0032 | 11 |
| `a1_sparse_24x24` | $24 \times 24$ | 24 | possible | SIMD slower | 0.95x [0.92x-0.98x] | 0.0061 | 0.0063 | 11 |
| `a2_unif_64x64` | $64 \times 64$ | 64 | possible | SIMD faster | 1.26x [1.21x-1.30x] | 0.0287 | 0.0233 | 11 |
| `a2_unif_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.27x [1.23x-1.30x] | 0.0521 | 0.0417 | 11 |
| `a2_ties_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.66x [1.58x-1.73x] | 0.0478 | 0.0288 | 11 |
| `a2_geom_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.73x [1.65x-1.82x] | 0.140 | 0.0805 | 11 |
| `a2_rank1_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.24x [1.17x-1.32x] | 0.0605 | 0.0464 | 11 |
| `a2_wide_80x200` | $80 \times 200$ | 200 | possible | SIMD faster | 1.26x [1.14x-1.38x] | 0.0363 | 0.0282 | 11 |
| `a2_tall_200x80` | $200 \times 80$ | 200 | possible | SIMD faster | 1.28x [1.20x-1.36x] | 0.0407 | 0.0315 | 11 |
| `a2_max_128x128` | $128 \times 128$ | 128 | possible | SIMD faster | 1.35x [1.32x-1.39x] | 0.0815 | 0.0579 | 11 |
| `a2_unif_256x256` | $256 \times 256$ | 256 | possible | SIMD faster | 1.55x [1.50x-1.61x] | 0.307 | 0.201 | 11 |
| `a3_unif_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 1.60x [1.49x-1.72x] | 1.228 | 0.742 | 5 |
| `a3_ties_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.40x [2.21x-2.61x] | 0.916 | 0.393 | 5 |
| `a3_geom_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.47x [2.35x-2.59x] | 5.090 | 2.204 | 5 |
| `a3_wide_250x1000` | $250 \times 1000$ | 1000 | possible | SIMD faster | 1.76x [1.42x-2.18x] | 0.343 | 0.208 | 5 |
| `a3_tall_1000x250` | $1000 \times 250$ | 1000 | possible | SIMD faster | 1.48x [1.39x-1.58x] | 0.404 | 0.265 | 5 |
| `a3_unif_1000x1000` | $1000 \times 1000$ | 1000 | possible | SIMD faster | 1.45x [1.37x-1.54x] | 5.783 | 3.819 | 5 |
| `a3_unif_2000x2000` | $2000 \times 2000$ | 2000 | possible | SIMD faster | 1.62x [1.50x-1.76x] | 31.882 | 19.897 | 5 |
<!-- END GENERATED:ASSIGN_SIMD_TABLE -->

## 7. Production Binary Footprint and Linker Dead-Code Elimination

Standalone `CGO_ENABLED=0` binaries compiled across the four canonical `goblin/assign` and `goblin` build profiles (`bench/results/goblin_binary_size.json`), verifying that unreferenced `WithCertified`, `WithVIPRTrace`, `encoding/json`, and (in `goblin/assign`) `math/big` symbols are eliminated by the Go linker:

<!-- BEGIN GENERATED:BINARY_SIZE_TABLE -->
| Profile | Default Raw / Stripped (KiB) | `GOEXPERIMENT=simd` Raw / Stripped (KiB) | Stripped Delta vs. Default | `goblin` Text (KiB) | `math/big` Syms | `encoding/json` Syms | `VIPR` Syms | `Certif` Syms |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `assign` default (`LinearSum` + `SolveInto`) | 2822.8 / **1768.2** | 2858.1 / **1832.2** | baseline | 118.7 | `0` | `0` | `0` | `0` |
| `assign` certified (`+ assign.WithCertified(true)`) | 2942.9 / **1844.2** | 2980.7 / **1916.2** | +76.0 KiB (+4.3%) | 177.2 | `0` | `0` | `0` | `17` |
| `goblin` default (`Model.Solve`, `DefaultOptions`) | 5925.5 / **3784.2** | 5810.7 / **3804.2** | baseline | 1172.3 | `130` | `0` | `0` | `0` |
| `goblin` certified + VIPR (`+ WithCertified + WithVIPRTrace`) | 7479.6 / **4832.2** | 7328.6 / **4848.2** | +1048.0 KiB (+27.7%) | 1789.4 | `162` | `0` | `233` | `21` |
<!-- END GENERATED:BINARY_SIZE_TABLE -->

## 8. Combinatorial Group-Item Allocation (Automatic `Model.Solve` Dispatch vs. Pure Branch-and-Cut)

The 13-family combinatorial MAD corpus (`testdata/mad_corpus/manifest.json`; 131 randomized trials across the `pmad_base_g10_i2` base instance with exact Trial-0 optimum `24137`, 8 PMAD families across $G \in \{6, 10, 20\}$, $I \in \{4..12\}$, and $\lambda \in \{0.25, 1.0\}$, plus 4 random-weight controls) evaluates default `Model.Solve` (automatic algebraic MAD detection routed to `internal/mad`, alongside internal `StrategyDP` and `StrategyBruteForce` breakdowns when DFS states are at most `250,000`) against 250 ms-capped pure Branch-and-Cut (`WithCombinatorialSearch(false)` on `BackendGo`, in-process `BackendCBC`, and Python `PuLP + CBC` subprocess execution) with `1e-9` combinatorial parity and `[BestBound, Incumbent]` containment.

### 8.1 Aggregate Combinatorial MAD Summary

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Auto Trial (Med) Sum (ms) | DP Trial (Med) Sum (ms) | DFS Trial (Med) Sum (ms) | MILP Go Trial (Med) Sum (ms) [Opt] | In-Process CBC Trial (Med) Sum (ms) [Opt] | Python PuLP+CBC Trial (Med) Sum (ms) [Opt] | Equal-Family `MILP Go / Auto` [95% CI] | Equal-Family `CBC / Auto` [95% CI] | Equal-Family `Python / Auto` [95% CI] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| PMAD base (`G = 10, I = 2`) | 1 (11) | 0.360 (0.0322) | 0.103 (0.0092) | 1.004 (0.0914) | 911.5 (16.2) [8/11] | 730.1 (65.0) [11/11] | 1625.2 (182.7) [11/11] | **858.6x** | **1837.6x** | **3718.6x** |
| PMAD small & medium (`I <= 10`) | 6 (66) | 98.609 (8.939) | 96.439 (8.795) | 397.014 (36.467) [2/6] | 15646.6 (1500.7) [9/66] | 12743.6 (1164.4) [27/66] | 16010.5 (1455.7) [23/66] | **418.4x** [79.1x-2212.4x] | **301.8x** [82.8x-1099.8x] | **424.4x** [90.5x-1989.5x] |
| PMAD large (`I = 12`) | 2 (10) | 306.138 (61.142) | 304.549 (60.807) | skip (>250k) | 2501.8 (500.3) [0/10] | 2545.4 (508.8) [0/10] | 2761.1 (552.0) [0/10] | **8.8x** [0.1x-1076.7x] | **8.9x** [0.1x-962.5x] | **9.7x** [0.1x-760.4x] |
| Random-weight MAD controls (`I <= 12`) | 4 (44) | 5.023 (0.455) | 4.229 (0.383) | 296.025 (26.798) | 2224.3 (259.0) [39/44] | 3908.1 (377.1) [35/44] | 5048.1 (510.9) [34/44] | **120.2x** [21.1x-683.0x] | **589.3x** [266.9x-1301.5x] | **1152.7x** [521.6x-2547.4x] |
| **All 13 combinatorial MAD families** | 13 (131) | 410.130 (70.569) | 405.320 (69.995) | 694.043 (63.356) [7/13] | 21284.2 (2276.3) [56/131] | 19927.1 (2115.2) [73/131] | 25444.9 (2701.2) [68/131] | **166.2x** [53.7x-514.8x] | **247.9x** [84.6x-726.1x] | **381.2x** [112.4x-1292.2x] |
<!-- END GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->

### 8.2 Full 13-Family Combinatorial MAD Pipeline Comparison

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
| Problem ID | $G \times I \times T$ | $\lambda$ | Auto Strategy | Auto Med (ms) | DP Med (ms) | DFS Med (ms) | MILP Go 250 ms | In-Process CBC 250 ms | Python PuLP+CBC 250 ms | Trial 0 Obj | Parity |
| :--- | :---: | ---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `pmad_base_g10_i2` | $10 \times 2 \times 6$ | 1.00 | `DP` | 0.0322 | 0.0092 | 0.0914 | 16.25 (8/11 opt) | 64.98 (`Optimal`) | 182.71 (`Optimal`) | 24137.0 | `OK` |
| `pmad_g6_i6_lam025` | $6 \times 6 \times 6$ | 0.25 | `DP` | 0.112 | 0.0874 | 27.612 | 250.04 (5/11 opt) | 99.31 (`Optimal`) | 176.30 (`Optimal`) | 13259.5 | `OK` |
| `pmad_g6_i10_lam10` | $6 \times 10 \times 6$ | 1.00 | `DP` | 2.806 | 2.850 | skip (>250k) | 250.08 (`TimeLimit`) | 252.18 (1/11 opt) | 274.92 (`TimeLimit`) | 14018.0 | `OK` |
| `pmad_g6_i12_lam025` | $6 \times 12 \times 6$ | 0.25 | `DP` | 19.482 | 19.356 | skip (>250k) | 250.11 (`TimeLimit`) | 251.83 (`TimeLimit`) | 266.25 (`TimeLimit`) | 9787.0 | `OK` |
| `pmad_g10_i4_lam025` | $10 \times 4 \times 6$ | 0.25 | `DP` | 0.0657 | 0.0336 | 8.856 | 250.05 (4/11 opt) | 53.39 (`Optimal`) | 151.05 (`Optimal`) | 23954.0 | `OK` |
| `pmad_g10_i8_lam10` | $10 \times 8 \times 6$ | 1.00 | `DP` | 0.764 | 0.738 | skip (>250k) | 250.17 (`TimeLimit`) | 252.96 (3/11 opt) | 282.86 (`TimeLimit`) | 21928.0 | `OK` |
| `pmad_g10_i10_lam025` | $10 \times 10 \times 6$ | 0.25 | `DP` | 4.886 | 4.827 | skip (>250k) | 250.20 (`TimeLimit`) | 252.28 (1/11 opt) | 284.37 (1/11 opt) | 22570.0 | `OK` |
| `pmad_g20_i6_lam10` | $20 \times 6 \times 6$ | 1.00 | `DP` | 0.306 | 0.259 | skip (>250k) | 250.17 (`TimeLimit`) | 254.24 (`TimeLimit`) | 286.21 (`TimeLimit`) | 43530.0 | `OK` |
| `pmad_g20_i12_lam10` | $20 \times 12 \times 6$ | 1.00 | `DP` | 41.659 | 41.451 | skip (>250k) | 250.23 (`TimeLimit`) | 256.93 (`TimeLimit`) | 285.70 (`TimeLimit`) | 38256.0 | `OK` |
| `mad_comb_rand_g2_i4` | $2 \times 4 \times 6$ | 0.00 | `BruteForce` | 0.0169 | 0.0039 | 0.0021 | 0.52 (`Optimal`) | 10.76 (`Optimal`) | 35.47 (`Optimal`) | 4601.0 | `OK` |
| `mad_comb_rand_g2_i8` | $2 \times 8 \times 6$ | 0.00 | `BruteForce` | 0.0382 | 0.0315 | 0.0190 | 3.08 (`Optimal`) | 12.48 (`Optimal`) | 45.70 (`Optimal`) | 5975.0 | `OK` |
| `mad_comb_rand_g3_i9` | $3 \times 9 \times 6$ | 0.00 | `DP` | 0.0669 | 0.0442 | 0.258 | 17.14 (`Optimal`) | 102.43 (`Optimal`) | 165.95 (`Optimal`) | 7720.0 | `OK` |
| `mad_comb_rand_g4_i12` | $4 \times 12 \times 6$ | 0.00 | `DP` | 0.333 | 0.303 | 26.519 | 238.30 (6/11 opt) | 251.38 (2/11 opt) | 263.74 (1/11 opt) | 7905.0 | `OK` |
<!-- END GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
