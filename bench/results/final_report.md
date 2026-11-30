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
- **Unified telemetry source**: fingerprint `e94cf725ca8ac23e` (working tree on top of commit `29a66140e2f9ef191ad084c9309fd1bd66b032a9`), Go toolchains default `go1.27.3-X:nodwarf5` and SIMD `go1.27.3-X:simd`, Linux kernel `6.18.64-gentoo-r1-x86_64`; the documentation gate rejects any telemetry file whose commit, fingerprint, toolchain SIMD mode, or kernel differs.
- **CPU affinity**: goblin `2`; Python + CBC `2`; Python + SciPy `2`.
- **Python MILP reference**: PuLP `4.2.0`, `CBC devel (git:c1c171ec)` (`cbc`, SHA-256 `0be2af228dd0056d`, `ratioGap=1e-6`, `allowableGap=1e-6`).
- **Python LSAP reference**: SciPy `1.18.1` (`scipy.optimize.linear_sum_assignment`, C++ `rectangular_lsap`), NumPy `2.5.4`.
- **CBC subprocess spawn floor**: 6.41 ms median on a 1-variable MILP and 5.95 ms median on a 1-variable LP (measured separately for provenance; summary tables report unadjusted wall times and paired ratios without floor subtraction).
- **goblin `WithCBC()` backend**: COIN-OR CBC/CLP `devel` (commit `c1c171ec`, vendored in `third_party/Cbc` and built with `-O3 -DNDEBUG`), linked in-process through `cgo` when built with `-tags cbc` (`gb.WithCBC()`). Both Python `PuLP + CBC` and in-process `BackendCBC` run the same `c1c171ec` solver stack at matching `1e-6` relative and absolute MIP gap tolerances; untouched default settings map `MaxCutPasses` to `passC = 30` on `BackendCBC`, neither backend caps nodes by default, and both honor explicit `WithMaxNodes` and `WithMaxCutPasses` overrides.
<!-- END GENERATED:PROVENANCE -->

## 2. Aggregate Workload Tier Summary

Tier 1 micro-models are dominated by Python subprocess spawn overhead, and the planted-gap MAD family is constructed so that root heuristics close the gap without branching; the bold row isolates solver-dominated Tier 2 and Tier 3 non-planted MILPs across paired trial instances.

<!-- BEGIN GENERATED:TIER_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `Py / Go` GeoMean [Clustered 95% CI] | Pooled Trial `Py / Go` | Equal-Family `Go / CBC` | `Go` Trial (Med) Sum (ms) | `CBC` Trial (Med) Sum (ms) | `Py` Trial (Med) Sum (ms) | Per-Instance `Py / Go` Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Canonical micro-models (`N <= 26`, spawn-dominated) | 10 (110) | **325.20x** [146.04x-724.14x] | 325.20x | 0.05x | 9.4 (0.8) | 145.0 (13.6) | 1027.8 (96.6) | 451.45x [27.20x-1760.24x] |
| Tier 2: Target p90 MILPs (`30 <= N <= 84`) | 13 (143) | **19.80x** [11.95x-32.81x] | 19.80x | 0.19x | 536.7 (34.9) | 1667.8 (147.2) | 4499.2 (433.2) | 25.47x [1.32x-156.85x] |
| Tier 3: Large tail MILPs (`145 <= N <= 4036`) | 8 (40) | **9.78x** [4.55x-21.02x] | 9.78x | 0.27x | 872.9 (162.1) | 2473.1 (504.1) | 6161.6 (1052.6) | 10.07x [1.06x-60.74x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **12.33x** [7.38x-20.61x] | 13.58x | 0.22x | 1093.7 (150.9) | 2835.0 (370.7) | 6871.2 (984.3) | 12.95x [1.32x-156.85x] |
| Tier 3 non-MAD MILPs | 4 (20) | **7.32x** [1.27x-42.29x] | 7.32x | 0.30x | 565.8 (116.7) | 1224.5 (228.3) | 2766.9 (586.3) | 5.09x [1.41x-60.74x] |
| Planted-gap MAD family (zero root LP gap by design) | 8 (64) | **27.00x** [12.27x-59.39x] | 35.42x | 0.18x | 317.1 (46.3) | 1317.9 (281.7) | 3891.2 (510.6) | 37.57x [1.06x-173.94x] |
| Random-weight MAD (negative controls) | 3 (33) | **16.73x** [0.87x-321.10x] | 16.73x | 0.19x | 314.0 (20.7) | 941.7 (92.7) | 2350.0 (257.3) | 16.80x [1.32x-117.81x] |
| All non-planted families (Tiers 1-3) | 23 (229) | **46.97x** [20.21x-109.16x] | 57.07x | 0.12x | 1101.9 (151.6) | 2968.0 (383.2) | 7797.4 (1071.8) | 40.56x [1.32x-1760.24x] |
| All 31 synthetic corpus families | 31 (293) | **40.71x** [21.44x-77.32x] | 51.43x | 0.14x | 1419.0 (197.9) | 4286.0 (664.9) | 11688.6 (1582.4) | 40.08x [1.06x-1760.24x] |
<!-- END GENERATED:TIER_SUMMARY_TABLE -->

### 2.1 Pure-Go vs. In-Process C++ CBC Aggregate Summary

Comparing `BackendGo` directly against in-process `BackendCBC` removes Python MPS formatting and subprocess spawn overhead across the same five workload subsets:

<!-- BEGIN GENERATED:CBC_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `BackendCBC / BackendGo` Total [Clustered 95% CI] | Equal-Family `BackendCBC / BackendGo` Solve [Clustered 95% CI] | `BackendGo` Trial (Med) Sum (ms) | `BackendCBC` Trial (Med) Sum (ms) | Per-Instance `CBC / Go` Total Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Micro-models (`N <= 26`) | 10 (110) | **18.66x** [8.32x-41.86x] | **39.29x** [12.89x-119.82x] | 9.4 (0.8) | 145.0 (13.6) | 13.43x [3.20x-147.46x] |
| Tier 2: Medium MILPs (`30 <= N <= 84`) | 13 (143) | **5.40x** [4.01x-7.29x] | **6.03x** [4.24x-8.57x] | 536.7 (34.9) | 1667.8 (147.2) | 5.70x [0.54x-42.46x] |
| Tier 3: Large MILPs (`145 <= N <= 4036`) | 8 (40) | **3.75x** [2.09x-6.72x] | **4.11x** [2.22x-7.62x] | 872.9 (162.1) | 2473.1 (504.1) | 3.67x [0.39x-13.47x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **4.52x** [3.11x-6.57x] | **4.76x** [3.18x-7.14x] | 1093.7 (150.9) | 2835.0 (370.7) | 5.13x [0.54x-42.46x] |
| All 31 synthetic families | 31 (293) | **7.33x** [5.04x-10.67x] | **10.00x** [6.00x-16.66x] | 1419.0 (197.9) | 4286.0 (664.9) | 7.23x [0.39x-147.46x] |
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
| `t1_std_lp` | 3 | 3 | **751.7x** [405.4x-1036.4x] | 0.01 | 6.03 | 0.00 | 5.99 | 0.003 | 0.046 | `OK` |
| `t1_std_lp_max` | 3 | 3 | **841.7x** [545.5x-1156.8x] | 0.01 | 6.06 | 0.00 | 6.01 | 0.004 | 0.048 | `OK` |
| `t1_std_mip` | 3 | 3 | **782.4x** [578.5x-1064.4x] | 0.01 | 7.18 | 0.00 | 7.13 | 0.004 | 0.053 | `OK` |
| `t1_mip_float_obj` | 3 | 3 | **919.4x** [589.3x-1075.5x] | 0.01 | 7.06 | 0.00 | 7.01 | 0.003 | 0.052 | `OK` |
| `t1_whiskas` | 6 | 5 | **444.5x** [361.5x-577.1x] | 0.01 | 5.92 | 0.01 | 5.85 | 0.006 | 0.066 | `OK` |
| `t1_furniture` | 2 | 3 | **212.1x** [76.4x-415.8x] | 0.03 | 7.45 | 0.02 | 7.40 | 0.007 | 0.051 | `OK` |
| `t1_knapsack_12` | 12 | 3 | **68.1x** [27.2x-153.3x] | 0.14 | 8.49 | 0.12 | 8.41 | 0.018 | 0.077 | `OK` |
| `t1_infeasible_mip` | 2 | 1 | **791.5x** [255.4x-1760.2x] | 0.01 | 5.78 | 0.00 | 5.74 | 0.006 | 0.037 | `OK` |
| `t1_mad_g2_i4` | 26 | 34 | **87.7x** [49.9x-173.9x] | 0.10 | 9.16 | 0.06 | 8.96 | 0.043 | 0.205 | `OK` |
| `t1_mad_rand_g2_i4` | 26 | 34 | **65.2x** [40.6x-117.8x] | 0.49 | 33.51 | 0.46 | 33.27 | 0.025 | 0.234 | `OK` |
| `t2_mkp_30` | 30 | 6 | **10.3x** [5.0x-14.9x] | 2.35 | 28.35 | 2.33 | 28.17 | 0.017 | 0.179 | `OK` |
| `t2_mkp_50` | 50 | 8 | **5.3x** [2.6x-28.9x] | 5.04 | 17.18 | 5.01 | 16.92 | 0.031 | 0.266 | `OK` |
| `t2_cflp_36` | 36 | 11 | **51.6x** [21.0x-156.9x] | 0.18 | 9.23 | 0.16 | 9.06 | 0.019 | 0.164 | `OK` |
| `t2_cflp_49` | 49 | 13 | **37.1x** [23.4x-98.8x] | 0.34 | 10.94 | 0.31 | 10.72 | 0.022 | 0.218 | `OK` |
| `t2_gap_45` | 45 | 13 | **19.7x** [4.5x-62.3x] | 0.86 | 15.51 | 0.83 | 15.30 | 0.027 | 0.219 | `OK` |
| `t2_lotsizing_48` | 48 | 32 | **11.8x** [5.2x-27.4x] | 3.80 | 68.77 | 3.74 | 68.52 | 0.034 | 0.252 | `OK` |
| `t2_binpack_44` | 44 | 14 | **11.3x** [5.2x-22.4x] | 1.09 | 12.65 | 1.07 | 12.47 | 0.024 | 0.181 | `OK` |
| `t2_setcover_50` | 50 | 20 | **33.3x** [5.3x-70.1x] | 0.29 | 11.51 | 0.23 | 11.21 | 0.054 | 0.311 | `OK` |
| `t2_mad_g2_i8` | 34 | 38 | **66.7x** [55.0x-80.6x] | 0.16 | 10.93 | 0.13 | 10.63 | 0.032 | 0.308 | `OK` |
| `t2_mad_g3_i9` | 54 | 54 | **47.5x** [33.6x-67.8x] | 0.24 | 11.51 | 0.14 | 11.08 | 0.080 | 0.448 | `OK` |
| `t2_mad_g4_i12` | 84 | 72 | **34.7x** [31.5x-37.5x] | 0.38 | 12.73 | 0.30 | 12.09 | 0.079 | 0.639 | `OK` |
| `t2_mad_rand_g2_i8` | 34 | 38 | **10.0x** [3.5x-25.8x] | 3.32 | 50.20 | 3.22 | 49.90 | 0.043 | 0.315 | `OK` |
| `t2_mad_rand_g3_i9` | 54 | 54 | **7.2x** [1.3x-28.1x] | 16.89 | 173.63 | 16.84 | 173.18 | 0.061 | 0.444 | `OK` |
| `t3_mkp_200` | 200 | 8 | **4.2x** [3.2x-5.2x] | 22.45 | 111.87 | 22.37 | 111.28 | 0.076 | 0.615 | `OK` |
| `t3_cflp_300` | 300 | 34 | **31.1x** [7.8x-60.7x] | 6.23 | 242.60 | 6.14 | 241.70 | 0.106 | 0.923 | `OK` |
| `t3_lotsizing_504` | 504 | 336 | **2.4x** [1.4x-4.3x] | 80.33 | 151.97 | 80.12 | 150.10 | 0.254 | 1.853 | `OK` |
| `t3_sched_1000` | 1000 | 100 | **9.0x** [3.9x-14.2x] | 7.69 | 79.86 | 7.40 | 76.95 | 0.294 | 2.815 | `OK` |
| `t3_mad_g5_i20` | 145 | 95 | **30.2x** [23.9x-37.2x] | 0.58 | 18.08 | 0.45 | 16.99 | 0.127 | 1.083 | `OK` |
| `t3_mad_g6_i30` | 234 | 120 | **16.8x** [10.9x-24.4x] | 1.06 | 19.30 | 0.79 | 17.48 | 0.229 | 1.762 | `OK` |
| `t3_mad_g10_i100` | 1090 | 250 | **5.6x** [1.1x-13.8x] | 8.87 | 60.54 | 7.37 | 52.33 | 1.223 | 8.403 | `OK` |
| `t3_mad_g4_i1000` | 4036 | 1060 | **10.2x** [4.4x-24.2x] | 34.92 | 368.36 | 30.42 | 332.93 | 4.305 | 35.426 | `OK` |
<!-- END GENERATED:FULL_PIPELINE_TABLE -->

## 4. Scalar vs. `GOEXPERIMENT=simd` Build

Ratios are geometric means of per-trial `scalar / SIMD` solve times over the same instances, with 95% t-intervals on the log ratios. "Reachable" is a necessary condition only: the AVX2 `Dot64`/`Axpy64`/`Scale64` paths need a slice of length at least 32, which requires `n + m >= 32`.

<!-- BEGIN GENERATED:SIMD_SUMMARY -->
- **Negative controls** (`n + m < 32`, no AVX2 kernel can run): 0 of 8 have a 95% interval excluding 1. Observed shifts on these micro-models reflect binary code layout and run-to-run variance under `GOEXPERIMENT=simd`, not vector execution.
- **Instances where AVX2 can run**: 5 faster, 3 slower, 15 with no detectable effect, out of 23.
<!-- END GENERATED:SIMD_SUMMARY -->

<!-- BEGIN GENERATED:SIMD_EFFECT_TABLE -->
| Problem ID | `n + m` | AVX2 `Dot64`/`Axpy64` reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `t1_std_lp` | 6 | no (control) | identical source | 1.04x [0.87x-1.25x] | 0.003 | 0.003 | 11 |
| `t1_std_lp_max` | 6 | no (control) | identical source | 1.02x [0.95x-1.09x] | 0.003 | 0.003 | 11 |
| `t1_std_mip` | 6 | no (control) | identical source | 0.96x [0.86x-1.07x] | 0.005 | 0.005 | 11 |
| `t1_mip_float_obj` | 6 | no (control) | identical source | 0.84x [0.68x-1.04x] | 0.004 | 0.004 | 11 |
| `t1_whiskas` | 11 | no (control) | identical source | 0.99x [0.96x-1.02x] | 0.006 | 0.006 | 11 |
| `t1_furniture` | 5 | no (control) | identical source | 1.03x [0.96x-1.10x] | 0.022 | 0.018 | 11 |
| `t1_knapsack_12` | 15 | no (control) | identical source | 1.00x [0.98x-1.02x] | 0.125 | 0.129 | 11 |
| `t1_infeasible_mip` | 3 | no (control) | identical source | 0.99x [0.94x-1.03x] | 0.000 | 0.000 | 11 |
| `t1_mad_g2_i4` | 60 | possible | no detectable effect | 0.97x [0.88x-1.07x] | 0.064 | 0.068 | 11 |
| `t1_mad_rand_g2_i4` | 60 | possible | no detectable effect | 1.00x [0.99x-1.00x] | 0.464 | 0.463 | 11 |
| `t2_mkp_30` | 36 | possible | SIMD slower | 0.99x [0.98x-1.00x] | 2.331 | 2.374 | 11 |
| `t2_mkp_50` | 58 | possible | SIMD faster | 1.02x [1.00x-1.03x] | 5.005 | 5.004 | 11 |
| `t2_cflp_36` | 47 | possible | no detectable effect | 1.00x [0.97x-1.02x] | 0.155 | 0.152 | 11 |
| `t2_cflp_49` | 62 | possible | no detectable effect | 0.99x [0.97x-1.01x] | 0.310 | 0.321 | 11 |
| `t2_gap_45` | 58 | possible | no detectable effect | 0.99x [0.97x-1.01x] | 0.834 | 0.843 | 11 |
| `t2_lotsizing_48` | 80 | possible | no detectable effect | 0.99x [0.96x-1.02x] | 3.737 | 3.990 | 11 |
| `t2_binpack_44` | 58 | possible | no detectable effect | 1.09x [0.94x-1.27x] | 1.068 | 0.999 | 11 |
| `t2_setcover_50` | 70 | possible | no detectable effect | 1.35x [0.85x-2.13x] | 0.229 | 0.149 | 11 |
| `t2_mad_g2_i8` | 72 | possible | SIMD slower | 0.80x [0.74x-0.86x] | 0.126 | 0.160 | 11 |
| `t2_mad_g3_i9` | 108 | possible | SIMD faster | 1.20x [1.10x-1.32x] | 0.137 | 0.124 | 11 |
| `t2_mad_g4_i12` | 156 | possible | SIMD slower | 0.93x [0.89x-0.97x] | 0.297 | 0.326 | 11 |
| `t2_mad_rand_g2_i8` | 72 | possible | no detectable effect | 0.99x [0.97x-1.02x] | 3.217 | 3.139 | 11 |
| `t2_mad_rand_g3_i9` | 108 | possible | no detectable effect | 1.01x [0.97x-1.04x] | 16.836 | 16.805 | 11 |
| `t3_mkp_200` | 208 | possible | SIMD faster | 1.05x [1.01x-1.10x] | 22.375 | 22.110 | 5 |
| `t3_cflp_300` | 334 | possible | no detectable effect | 1.05x [0.93x-1.18x] | 6.138 | 6.697 | 5 |
| `t3_lotsizing_504` | 840 | possible | SIMD faster | 1.02x [1.01x-1.04x] | 80.123 | 78.572 | 5 |
| `t3_sched_1000` | 1100 | possible | no detectable effect | 1.00x [0.94x-1.06x] | 7.404 | 7.757 | 5 |
| `t3_mad_g5_i20` | 240 | possible | no detectable effect | 0.99x [0.92x-1.06x] | 0.447 | 0.466 | 5 |
| `t3_mad_g6_i30` | 354 | possible | no detectable effect | 0.99x [0.83x-1.20x] | 0.790 | 0.820 | 5 |
| `t3_mad_g10_i100` | 1340 | possible | SIMD faster | 1.04x [1.00x-1.07x] | 7.374 | 7.151 | 5 |
| `t3_mad_g4_i1000` | 5096 | possible | no detectable effect | 1.05x [0.94x-1.16x] | 30.423 | 28.236 | 5 |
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
| `t1_whiskas` | **0.01** (1 / 0) | 0.01 (1 / 0) | 0.01 (1) | 0.00 (1) | 0.003 | 0.52 | 0.52 |
| `t1_furniture` | **0.02** (1 / 0) | 0.01 (1 / 0) | 0.01 (1) | 0.01 (1) | 0.003 | 1075.00 | 1075.00 |
| `t1_knapsack_12` | **0.12** (1 / 8) | 0.14 (2 / 8) | 0.20 (18) | 0.28 (35) | 0.009 | 513.24 | 578.65 |
| `t1_infeasible_mip` | **0.00** (0 / 0) | 0.00 (0 / 0) | 0.00 (0) | 0.00 (0) | 0.002 | 0.00 | 1.50 |
| `t1_mad_g2_i4` | **0.06** (1 / 0) | 0.04 (1 / 0) | 0.05 (1) | 0.53 (4) | 0.084 | 2400.00 | 2400.00 |
| `t1_mad_rand_g2_i4` | **0.46** (2 / 0) | 0.56 (12 / 0) | 0.55 (12) | 0.78 (109) | 0.105 | 4601.00 | 4257.00 |
| `t2_mkp_30` | **2.33** (5 / 9) | 3.22 (40 / 9) | 1.18 (51) | 1.08 (61) | 0.029 | 1917.24 | 1966.92 |
| `t2_mkp_50` | **5.01** (1 / 4) | 14.90 (2 / 4) | 5.69 (118) | 5.97 (111) | 0.044 | 2620.01 | 2648.37 |
| `t2_cflp_36` | **0.16** (1 / 2) | 0.25 (3 / 2) | 0.18 (7) | 0.19 (7) | 0.027 | 801.17 | 781.97 |
| `t2_cflp_49` | **0.31** (1 / 10) | 0.66 (4 / 10) | 0.31 (9) | 0.29 (9) | 0.034 | 909.02 | 827.30 |
| `t2_gap_45` | **0.83** (1 / 9) | 0.42 (1 / 9) | 1.72 (41) | 2.03 (60) | 0.027 | 195.18 | 178.04 |
| `t2_lotsizing_48` | **3.74** (2 / 37) | 7.31 (25 / 37) | 3.25 (162) | 3.70 (199) | 0.065 | 2245.81 | 2052.34 |
| `t2_binpack_44` | **1.07** (2 / 6) | 1.48 (5 / 6) | 9.32 (772) | 29.11 (1941) | 0.030 | 30.32 | 29.30 |
| `t2_setcover_50` | **0.23** (1 / 6) | 0.35 (2 / 6) | 0.68 (6) | 0.65 (6) | 0.032 | 58.10 | 56.84 |
| `t2_mad_g2_i8` | **0.13** (1 / 0) | 0.90 (8 / 0) | 0.77 (8) | 0.77 (9) | 0.108 | 2400.00 | 2400.00 |
| `t2_mad_g3_i9` | **0.14** (1 / 0) | 0.13 (2 / 0) | 0.13 (2) | 3.04 (13) | 0.260 | 4800.00 | 4800.00 |
| `t2_mad_g4_i12` | **0.30** (1 / 0) | 3.38 (22 / 0) | 3.93 (22) | 5.37 (23) | 0.367 | 8000.00 | 8000.00 |
| `t2_mad_rand_g2_i8` | **3.22** (43 / 0) | 3.07 (112 / 0) | 3.01 (112) | 3.94 (45) | 0.158 | 5975.00 | 5894.00 |
| `t2_mad_rand_g3_i9` | **16.84** (196 / 0) | 32.43 (188 / 0) | 32.11 (188) | 83.27 (682) | 0.278 | 7720.00 | 6060.00 |
| `t3_mkp_200` | **22.37** (250 / 14) | 108.64 (1135 / 16) | 228.78 (5000, `NodeLimit`) | 208.96 (5000, `NodeLimit`) | 0.132 | 12906.80 | 12955.46 |
| `t3_cflp_300` | **6.14** (1 / 28) | 19.36 (54 / 34) | 9.05 (116) | 9.08 (118) | 0.181 | 2187.30 | 2081.53 |
| `t3_lotsizing_504` | **80.12** (2 / 206) | 117.41 (376 / 206) | 250.02 (2812, `TimeLimit`) | 250.08 (2930, `TimeLimit`) | 0.730 | 13120.44 | 10518.99 |
| `t3_sched_1000` | **7.40** (31 / 55) | 27.73 (87 / 53) | 250.02 (1728, `TimeLimit`) | 250.07 (1774, `TimeLimit`) | 0.219 | 46818.28 | 46971.09 |
| `t3_mad_g5_i20` | **0.45** (1 / 0) | 3.11 (17 / 0) | 2.84 (17) | 0.51 (1) | 0.663 | 12000.00 | 12000.00 |
| `t3_mad_g6_i30` | **0.79** (1 / 0) | 9.71 (58 / 0) | 8.28 (58) | 14.02 (74) | 1.535 | 16800.00 | 16800.00 |
| `t3_mad_g10_i100` | **7.37** (2 / 0) | 21.85 (25 / 0) | 19.35 (25) | 250.35 (160, `TimeLimit`) | 2.521 | 88000.00 | 88000.00 |
| `t3_mad_g4_i1000` | **30.42** (1 / 0) | 32.22 (2 / 0) | 32.27 (2) | 250.04 (9, `TimeLimit`) | 57.507 | 208000.00 | 208000.00 |
<!-- END GENERATED:FULL_CHECKPOINT_TABLE -->

## 6. Linear Sum Assignment (`goblin/assign` vs. `scipy.optimize.linear_sum_assignment`)

The 22-family synthetic Linear Sum Assignment corpus (`testdata/assign_corpus/manifest.json`; 11 randomized trials per family for Tiers 1-2 and 5 for Tier 3, 200 instances in total) compares pure-Go `assign.LinearSumFlat` against SciPy's C++ `rectangular_lsap` extension in warm state on bit-identical `float64` cost matrices, timing `linear_sum_assignment` without post-solve NumPy array gather overhead.

### 6.1 Aggregate LSAP Tier Summary

<!-- BEGIN GENERATED:ASSIGN_TIER_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `SciPy Solve / goblin` GeoMean [Clustered 95% CI] | Pooled Trial `SciPy Solve / goblin` | Equal-Family `SciPy Total / goblin` | `goblin` Solve Trial (Med) Sum (ms) | SciPy Solve Trial (Med) Sum (ms) | Per-Instance `SciPy Solve / goblin` Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Micro/Small (`N <= 32`) | 6 (66) | **1.54x** [1.24x-1.91x] | 1.54x | 4.53x | 0.216 (0.0193) | 0.319 (0.0289) | 1.56x [0.74x-2.85x] |
| Tier 2: Medium / Target p90 (`64 <= N <= 256`) | 9 (99) | **2.86x** [1.75x-4.67x] | 2.86x | 2.92x | 9.332 (0.798) | 32.066 (2.896) | 2.62x [0.18x-16.02x] |
| Tier 3: Large Tail (`500 <= N <= 2000`) | 7 (35) | **2.82x** [1.83x-4.36x] | 2.82x | 3.64x | 219.864 (42.873) | 915.796 (183.112) | 2.49x [1.49x-5.78x] |
| Square families ($m = n$) | 16 (146) | **2.73x** [2.00x-3.71x] | 2.67x | 3.80x | 224.300 (42.853) | 937.442 (184.119) | 2.26x [1.00x-16.02x] |
| Rectangular families ($m \neq n$, wide and tall) | 6 (54) | **1.72x** [1.25x-2.37x] | 1.60x | 2.90x | 5.112 (0.837) | 10.739 (1.917) | 1.89x [0.18x-2.75x] |
| Degenerate / structured (ties, rank-1, geometric, sparse) | 7 (65) | **2.26x** [1.13x-4.53x] | 2.40x | 2.85x | 35.338 (6.431) | 63.379 (10.689) | 1.79x [1.00x-16.02x] |
| **All 22 synthetic LSAP families** | 22 (200) | **2.40x** [1.88x-3.07x] | 2.32x | 3.53x | 229.412 (43.690) | 948.181 (186.036) | 2.03x [0.18x-16.02x] |
<!-- END GENERATED:ASSIGN_TIER_SUMMARY_TABLE -->

### 6.2 Full 22-Family LSAP Pipeline Comparison

<!-- BEGIN GENERATED:ASSIGN_PIPELINE_TABLE -->
| Problem ID | Shape ($m \times n$) | Family | Paired `SciPy Solve / goblin` | GoSolve Med (ms) | SciPySolve Med (ms) | GoTotal Med (ms) | SciPyTotal Med (ms) | Go Solve Mean $\pm$ SD (ms) | SciPy Solve Mean $\pm$ SD (ms) | Trial 0 Obj | Parity |
| :--- | :---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `a1_canon_4x4` | $4 \times 4$ | `canonical` | **2.10x** | 0.0005 | 0.0009 | 0.0005 | 0.0114 | $0.0005 \pm 0.0001$ | $0.0010 \pm 0.0001$ | 275.00 | `OK` |
| `a1_unif_10x10` | $10 \times 10$ | `uniform` | **1.48x** | 0.0016 | 0.0024 | 0.0018 | 0.0101 | $0.0016 \pm 0.0004$ | $0.0023 \pm 0.0005$ | 18107.93 | `OK` |
| `a1_ties_20x20` | $20 \times 20$ | `integer_ties` | **1.68x** | 0.0034 | 0.0060 | 0.0043 | 0.0148 | $0.0035 \pm 0.0008$ | $0.0059 \pm 0.0016$ | 4.00 | `OK` |
| `a1_wide_16x32` | $16 \times 32$ | `wide` | **1.23x** | 0.0036 | 0.0042 | 0.0052 | 0.0143 | $0.0035 \pm 0.0010$ | $0.0042 \pm 0.0008$ | 5044.66 | `OK` |
| `a1_tall_32x16` | $32 \times 16$ | `tall` | **1.23x** | 0.0035 | 0.0046 | 0.0056 | 0.0149 | $0.0040 \pm 0.0014$ | $0.0047 \pm 0.0008$ | 2840.65 | `OK` |
| `a1_sparse_24x24` | $24 \times 24$ | `sparse` | **1.67x** | 0.0068 | 0.0108 | 0.0118 | 0.0319 | $0.0066 \pm 0.0018$ | $0.0109 \pm 0.0021$ | 2261.00 | `OK` |
| `a2_unif_64x64` | $64 \times 64$ | `uniform` | **2.55x** | 0.0287 | 0.0688 | 0.0348 | 0.0936 | $0.0272 \pm 0.0070$ | $0.0677 \pm 0.0105$ | 16825.55 | `OK` |
| `a2_unif_100x100` | $100 \times 100$ | `uniform` | **3.14x** | 0.0543 | 0.172 | 0.0711 | 0.222 | $0.0558 \pm 0.0107$ | $0.174 \pm 0.0235$ | 15794.03 | `OK` |
| `a2_ties_100x100` | $100 \times 100$ | `integer_ties` | **2.04x** | 0.0463 | 0.0917 | 0.0699 | 0.138 | $0.0453 \pm 0.0035$ | $0.0933 \pm 0.0136$ | 1.00 | `OK` |
| `a2_geom_100x100` | $100 \times 100$ | `geometric` | **1.58x** | 0.139 | 0.215 | 0.152 | 0.250 | $0.147 \pm 0.0446$ | $0.227 \pm 0.0438$ | 610058.93 | `OK` |
| `a2_rank1_100x100` | $100 \times 100$ | `rank1` | **12.25x** | 0.0600 | 0.678 | 0.0766 | 0.753 | $0.0563 \pm 0.0087$ | $0.682 \pm 0.0251$ | 20173201.47 | `OK` |
| `a2_wide_80x200` | $80 \times 200$ | `wide` | **1.53x** | 0.0354 | 0.0679 | 0.0673 | 0.143 | $0.0716 \pm 0.114$ | $0.0702 \pm 0.0078$ | 3410.92 | `OK` |
| `a2_tall_200x80` | $200 \times 80$ | `tall` | **1.98x** | 0.0387 | 0.0796 | 0.0626 | 0.152 | $0.0407 \pm 0.0088$ | $0.0798 \pm 0.0084$ | 4329.48 | `OK` |
| `a2_max_128x128` | $128 \times 128$ | `maximize` | **3.43x** | 0.0802 | 0.272 | 0.107 | 0.344 | $0.0814 \pm 0.0107$ | $0.279 \pm 0.0332$ | 1233885.41 | `OK` |
| `a2_unif_256x256` | $256 \times 256$ | `uniform` | **3.86x** | 0.316 | 1.252 | 0.430 | 1.662 | $0.323 \pm 0.0437$ | $1.241 \pm 0.124$ | 14858.73 | `OK` |
| `a3_unif_500x500` | $500 \times 500$ | `uniform` | **4.11x** | 1.245 | 5.129 | 1.867 | 7.784 | $1.281 \pm 0.141$ | $5.246 \pm 0.380$ | 16720.22 | `OK` |
| `a3_ties_500x500` | $500 \times 500$ | `integer_ties` | **1.70x** | 0.849 | 1.447 | 1.401 | 4.076 | $0.850 \pm 0.0480$ | $1.442 \pm 0.0504$ | 0.00 | `OK` |
| `a3_geom_500x500` | $500 \times 500$ | `geometric` | **1.61x** | 5.327 | 8.241 | 5.615 | 9.115 | $5.648 \pm 1.972$ | $8.991 \pm 2.637$ | 1396753.69 | `OK` |
| `a3_wide_250x1000` | $250 \times 1000$ | `wide` | **2.44x** | 0.351 | 0.808 | 0.718 | 3.695 | $0.343 \pm 0.0306$ | $0.837 \pm 0.0664$ | 2515.07 | `OK` |
| `a3_tall_1000x250` | $1000 \times 250$ | `tall` | **2.32x** | 0.405 | 0.953 | 0.805 | 3.842 | $0.415 \pm 0.0227$ | $0.961 \pm 0.0319$ | 2394.37 | `OK` |
| `a3_unif_1000x1000` | $1000 \times 1000$ | `uniform` | **4.83x** | 5.625 | 27.100 | 7.396 | 35.631 | $5.752 \pm 0.388$ | $27.769 \pm 1.957$ | 16203.23 | `OK` |
| `a3_unif_2000x2000` | $2000 \times 2000$ | `uniform` | **4.68x** | 29.071 | 139.434 | 38.741 | 182.041 | $29.683 \pm 4.365$ | $137.913 \pm 8.089$ | 16450.52 | `OK` |
<!-- END GENERATED:ASSIGN_PIPELINE_TABLE -->

### 6.3 LSAP Scalar vs. `GOEXPERIMENT=simd` (`AllAbsLE64`, `MinReducedSkip64`, `InitReducedRow64`, and `Min2ReducedRow64`)

<!-- BEGIN GENERATED:ASSIGN_SIMD_SUMMARY -->
- **Negative controls** (`max(rows, cols) < 32` with no `>= 8x8` tall transpose and either fused square `Minimize` non-sparse path or `rows * cols < 32`, so no AVX2 kernel runs): 2 of 3 have a 95% interval excluding 1.
- **Instances where AVX2 kernels run** (`max(rows, cols) >= 32`, tall `rows > cols` with `>= 8x8`, or fallback `AllAbsLE64`/`ValidateAndNegate64` at `rows * cols >= 32`): 17 faster, 0 slower, 2 with no detectable effect, out of 19.
<!-- END GENERATED:ASSIGN_SIMD_SUMMARY -->

<!-- BEGIN GENERATED:ASSIGN_SIMD_TABLE -->
| Problem ID | Shape ($m \times n$) | `max(m, n)` | AVX2 kernels reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | :---: | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `a1_canon_4x4` | $4 \times 4$ | 4 | no (control) | identical source | 0.96x [0.92x-1.00x] | 0.0005 | 0.0005 | 11 |
| `a1_unif_10x10` | $10 \times 10$ | 10 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.05x [1.01x-1.09x] | 0.0016 | 0.0015 | 11 |
| `a1_ties_20x20` | $20 \times 20$ | 20 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.95x [0.92x-0.99x] | 0.0034 | 0.0037 | 11 |
| `a1_wide_16x32` | $16 \times 32$ | 32 | possible | SIMD faster | 1.13x [1.04x-1.23x] | 0.0036 | 0.0032 | 11 |
| `a1_tall_32x16` | $32 \times 16$ | 32 | possible | SIMD faster | 1.21x [1.06x-1.37x] | 0.0035 | 0.0033 | 11 |
| `a1_sparse_24x24` | $24 \times 24$ | 24 | possible | no detectable effect | 0.99x [0.91x-1.06x] | 0.0068 | 0.0062 | 11 |
| `a2_unif_64x64` | $64 \times 64$ | 64 | possible | no detectable effect | 1.13x [0.89x-1.44x] | 0.0287 | 0.0231 | 11 |
| `a2_unif_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.34x [1.25x-1.44x] | 0.0543 | 0.0424 | 11 |
| `a2_ties_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.56x [1.32x-1.86x] | 0.0463 | 0.0293 | 11 |
| `a2_geom_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.72x [1.65x-1.80x] | 0.139 | 0.0797 | 11 |
| `a2_rank1_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.24x [1.17x-1.31x] | 0.0600 | 0.0473 | 11 |
| `a2_wide_80x200` | $80 \times 200$ | 200 | possible | SIMD faster | 1.71x [1.04x-2.80x] | 0.0354 | 0.0277 | 11 |
| `a2_tall_200x80` | $200 \times 80$ | 200 | possible | SIMD faster | 1.28x [1.07x-1.52x] | 0.0387 | 0.0310 | 11 |
| `a2_max_128x128` | $128 \times 128$ | 128 | possible | SIMD faster | 1.35x [1.21x-1.51x] | 0.0802 | 0.0576 | 11 |
| `a2_unif_256x256` | $256 \times 256$ | 256 | possible | SIMD faster | 1.54x [1.44x-1.66x] | 0.316 | 0.197 | 11 |
| `a3_unif_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 1.75x [1.57x-1.96x] | 1.245 | 0.740 | 5 |
| `a3_ties_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.43x [2.30x-2.57x] | 0.849 | 0.356 | 5 |
| `a3_geom_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.66x [2.49x-2.84x] | 5.327 | 1.916 | 5 |
| `a3_wide_250x1000` | $250 \times 1000$ | 1000 | possible | SIMD faster | 1.79x [1.64x-1.96x] | 0.351 | 0.199 | 5 |
| `a3_tall_1000x250` | $1000 \times 250$ | 1000 | possible | SIMD faster | 1.56x [1.48x-1.65x] | 0.405 | 0.269 | 5 |
| `a3_unif_1000x1000` | $1000 \times 1000$ | 1000 | possible | SIMD faster | 1.65x [1.50x-1.82x] | 5.625 | 3.436 | 5 |
| `a3_unif_2000x2000` | $2000 \times 2000$ | 2000 | possible | SIMD faster | 1.47x [1.31x-1.65x] | 29.071 | 19.484 | 5 |
<!-- END GENERATED:ASSIGN_SIMD_TABLE -->

## 7. Production Binary Footprint and Linker Dead-Code Elimination

Standalone `CGO_ENABLED=0` binaries compiled across the four canonical `goblin/assign` and `goblin` build profiles (`bench/results/goblin_binary_size.json`), verifying that unreferenced `WithCertified`, `WithVIPRTrace`, `encoding/json`, and (in `goblin/assign`) `math/big` symbols are eliminated by the Go linker:

<!-- BEGIN GENERATED:BINARY_SIZE_TABLE -->
| Profile | Default Raw / Stripped (KiB) | `GOEXPERIMENT=simd` Raw / Stripped (KiB) | Stripped Delta vs. Default | `goblin` Text (KiB) | `math/big` Syms | `encoding/json` Syms | `VIPR` Syms | `Certif` Syms |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `assign` default (`LinearSum` + `SolveInto`) | 2822.7 / **1768.2** | 2858.1 / **1832.2** | baseline | 118.7 | `0` | `0` | `0` | `0` |
| `assign` certified (`+ assign.WithCertified(true)`) | 2942.9 / **1844.2** | 2980.6 / **1916.2** | +76.0 KiB (+4.3%) | 177.2 | `0` | `0` | `0` | `17` |
| `goblin` default (`Model.Solve`, `DefaultOptions`) | 5928.1 / **3784.2** | 5811.6 / **3804.2** | baseline | 1174.0 | `130` | `0` | `0` | `0` |
| `goblin` certified + VIPR (`+ WithCertified + WithVIPRTrace`) | 7482.5 / **4836.2** | 7335.4 / **4852.2** | +1052.0 KiB (+27.8%) | 1792.0 | `162` | `0` | `233` | `21` |
<!-- END GENERATED:BINARY_SIZE_TABLE -->

## 8. Combinatorial Group-Item Allocation (Automatic `Model.Solve` Dispatch vs. Pure Branch-and-Cut)

The 13-family combinatorial MAD corpus (`testdata/mad_corpus/manifest.json`; 131 randomized trials across the `pmad_base_g10_i2` base instance with exact Trial-0 optimum `24137`, 8 PMAD families across $G \in \{6, 10, 20\}$, $I \in \{4..12\}$, and $\lambda \in \{0.25, 1.0\}$, plus 4 random-weight controls) evaluates default `Model.Solve` (automatic algebraic MAD detection routed to `internal/mad`, alongside internal `StrategyDP` and `StrategyBruteForce` breakdowns when DFS states are at most `250,000`) against 250 ms-capped pure Branch-and-Cut (`WithCombinatorialSearch(false)` on `BackendGo`, in-process `BackendCBC`, and Python `PuLP + CBC` subprocess execution) with `1e-9` combinatorial parity and `[BestBound, Incumbent]` containment.

### 8.1 Aggregate Combinatorial MAD Summary

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Auto Trial (Med) Sum (ms) | DP Trial (Med) Sum (ms) | DFS Trial (Med) Sum (ms) | MILP Go Trial (Med) Sum (ms) [Opt] | In-Process CBC Trial (Med) Sum (ms) [Opt] | Python PuLP+CBC Trial (Med) Sum (ms) [Opt] | Equal-Family `MILP Go / Auto` [95% CI] | Equal-Family `CBC / Auto` [95% CI] | Equal-Family `Python / Auto` [95% CI] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| PMAD base (`G = 10, I = 2`) | 1 (11) | 0.387 (0.0338) | 0.108 (0.0093) | 1.008 (0.0894) | 910.0 (16.5) [8/11] | 714.1 (62.7) [11/11] | 1580.5 (179.5) [11/11] | **801.7x** | **1699.6x** | **3402.7x** |
| PMAD small & medium (`I <= 10`) | 6 (66) | 97.317 (8.774) | 94.999 (8.661) | 386.509 (35.104) [2/6] | 15626.3 (1500.7) [9/66] | 12664.4 (1162.7) [29/66] | 15873.1 (1446.6) [23/66] | **438.3x** [79.0x-2430.7x] | **313.8x** [83.4x-1181.4x] | **440.5x** [90.2x-2152.1x] |
| PMAD large (`I = 12`) | 2 (10) | 301.907 (60.254) | 300.805 (60.034) | skip (>250k) | 2501.6 (500.2) [0/10] | 2542.1 (508.3) [0/10] | 2765.6 (551.4) [0/10] | **8.9x** [0.1x-985.1x] | **9.0x** [0.1x-890.2x] | **9.8x** [0.1x-667.8x] |
| Random-weight MAD controls (`I <= 12`) | 4 (44) | 4.914 (0.441) | 4.102 (0.371) | 291.197 (26.328) | 2200.2 (252.8) [39/44] | 3846.1 (368.9) [35/44] | 4981.8 (505.5) [34/44] | **124.5x** [23.7x-655.0x] | **614.6x** [292.7x-1290.8x] | **1194.1x** [513.9x-2774.5x] |
| **All 13 combinatorial MAD families** | 13 (131) | 404.525 (69.502) | 400.014 (69.075) | 678.714 (61.522) [7/13] | 21238.1 (2270.1) [56/131] | 19766.7 (2102.5) [75/131] | 25201.0 (2682.9) [68/131] | **171.1x** [54.9x-533.4x] | **254.5x** [86.6x-748.1x] | **390.1x** [114.4x-1330.0x] |
<!-- END GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->

### 8.2 Full 13-Family Combinatorial MAD Pipeline Comparison

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
| Problem ID | $G \times I \times T$ | $\lambda$ | Auto Strategy | Auto Med (ms) | DP Med (ms) | DFS Med (ms) | MILP Go 250 ms | In-Process CBC 250 ms | Python PuLP+CBC 250 ms | Trial 0 Obj | Parity |
| :--- | :---: | ---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `pmad_base_g10_i2` | $10 \times 2 \times 6$ | 1.00 | `DP` | 0.0338 | 0.0093 | 0.0894 | 16.46 (8/11 opt) | 62.67 (`Optimal`) | 179.49 (`Optimal`) | 24137.0 | `OK` |
| `pmad_g6_i6_lam025` | $6 \times 6 \times 6$ | 0.25 | `DP` | 0.109 | 0.0863 | 26.464 | 250.05 (5/11 opt) | 98.92 (`Optimal`) | 173.43 (`Optimal`) | 13259.5 | `OK` |
| `pmad_g6_i10_lam10` | $6 \times 10 \times 6$ | 1.00 | `DP` | 2.816 | 2.860 | skip (>250k) | 250.09 (`TimeLimit`) | 251.50 (1/11 opt) | 274.04 (`TimeLimit`) | 14018.0 | `OK` |
| `pmad_g6_i12_lam025` | $6 \times 12 \times 6$ | 0.25 | `DP` | 19.508 | 19.055 | skip (>250k) | 250.07 (`TimeLimit`) | 251.70 (`TimeLimit`) | 265.18 (`TimeLimit`) | 9787.0 | `OK` |
| `pmad_g10_i4_lam025` | $10 \times 4 \times 6$ | 0.25 | `DP` | 0.0601 | 0.0328 | 8.640 | 250.04 (4/11 opt) | 52.76 (`Optimal`) | 147.29 (`Optimal`) | 23954.0 | `OK` |
| `pmad_g10_i8_lam10` | $10 \times 8 \times 6$ | 1.00 | `DP` | 0.748 | 0.727 | skip (>250k) | 250.14 (`TimeLimit`) | 253.08 (3/11 opt) | 281.77 (`TimeLimit`) | 21928.0 | `OK` |
| `pmad_g10_i10_lam025` | $10 \times 10 \times 6$ | 0.25 | `DP` | 4.739 | 4.699 | skip (>250k) | 250.15 (`TimeLimit`) | 252.22 (1/11 opt) | 283.35 (1/11 opt) | 22570.0 | `OK` |
| `pmad_g20_i6_lam10` | $20 \times 6 \times 6$ | 1.00 | `DP` | 0.301 | 0.256 | skip (>250k) | 250.17 (`TimeLimit`) | 254.18 (2/11 opt) | 286.71 (`TimeLimit`) | 43530.0 | `OK` |
| `pmad_g20_i12_lam10` | $20 \times 12 \times 6$ | 1.00 | `DP` | 40.746 | 40.978 | skip (>250k) | 250.15 (`TimeLimit`) | 256.59 (`TimeLimit`) | 286.23 (`TimeLimit`) | 38256.0 | `OK` |
| `mad_comb_rand_g2_i4` | $2 \times 4 \times 6$ | 0.00 | `BruteForce` | 0.0131 | 0.0032 | 0.0022 | 0.56 (`Optimal`) | 10.32 (`Optimal`) | 33.93 (`Optimal`) | 4601.0 | `OK` |
| `mad_comb_rand_g2_i8` | $2 \times 8 \times 6$ | 0.00 | `BruteForce` | 0.0353 | 0.0307 | 0.0183 | 3.06 (`Optimal`) | 11.91 (`Optimal`) | 44.29 (`Optimal`) | 5975.0 | `OK` |
| `mad_comb_rand_g3_i9` | $3 \times 9 \times 6$ | 0.00 | `DP` | 0.0646 | 0.0429 | 0.247 | 17.27 (`Optimal`) | 95.65 (`Optimal`) | 163.97 (`Optimal`) | 7720.0 | `OK` |
| `mad_comb_rand_g4_i12` | $4 \times 12 \times 6$ | 0.00 | `DP` | 0.328 | 0.294 | 26.061 | 231.87 (6/11 opt) | 251.02 (2/11 opt) | 263.27 (1/11 opt) | 7905.0 | `OK` |
<!-- END GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
