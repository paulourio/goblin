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
- **Unified telemetry source**: fingerprint `32fd86a3627c23bc` (working tree on top of commit `7c2dea2b6cd0b68e43b091c38a020747c863a7f3`), Go toolchains default `go1.27.3-X:nodwarf5` and SIMD `go1.27.3-X:simd`, Linux kernel `6.18.64-gentoo-r1-x86_64`; the documentation gate rejects any telemetry file whose commit, fingerprint, toolchain SIMD mode, or kernel differs.
- **CPU affinity**: goblin `4`; Python + CBC `4`; Python + SciPy `4`.
- **Python MILP reference**: PuLP `4.2.0`, `CBC devel (git:c1c171ec)` (`cbc`, SHA-256 `0be2af228dd0056d`, `ratioGap=1e-6`, `allowableGap=1e-6`).
- **Python LSAP reference**: SciPy `1.18.1` (`scipy.optimize.linear_sum_assignment`, C++ `rectangular_lsap`), NumPy `2.5.4`.
- **CBC subprocess spawn floor**: 6.48 ms median on a 1-variable MILP and 6.06 ms median on a 1-variable LP (measured separately for provenance; summary tables report unadjusted wall times and paired ratios without floor subtraction).
- **goblin `WithCBC()` backend**: COIN-OR CBC/CLP `devel` (commit `c1c171ec`, vendored in `third_party/Cbc` and built with `-O3 -DNDEBUG`), linked in-process through `cgo` when built with `-tags cbc` (`gb.WithCBC()`). Both Python `PuLP + CBC` and in-process `BackendCBC` run the same `c1c171ec` solver stack at matching `1e-6` relative and absolute MIP gap tolerances; untouched default settings map `MaxCutPasses` to `passC = 30` on `BackendCBC`, neither backend caps nodes by default, and both honor explicit `WithMaxNodes` and `WithMaxCutPasses` overrides.
<!-- END GENERATED:PROVENANCE -->

## 2. Aggregate Workload Tier Summary

Tier 1 micro-models are dominated by Python subprocess spawn overhead, and the planted-gap MAD family is constructed so that root heuristics close the gap without branching; the bold row isolates solver-dominated Tier 2 and Tier 3 non-planted MILPs across paired trial instances.

<!-- BEGIN GENERATED:TIER_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `Py / Go` GeoMean [Clustered 95% CI] | Pooled Trial `Py / Go` | Equal-Family `Go / CBC` | `Go` Trial (Med) Sum (ms) | `CBC` Trial (Med) Sum (ms) | `Py` Trial (Med) Sum (ms) | Per-Instance `Py / Go` Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Canonical micro-models (`N <= 26`, spawn-dominated) | 10 (110) | **383.08x** [168.84x-869.16x] | 383.08x | 0.05x | 8.8 (0.8) | 148.8 (13.7) | 1044.1 (98.0) | 562.15x [40.09x-2729.32x] |
| Tier 2: Target p90 MILPs (`30 <= N <= 84`) | 13 (143) | **18.55x** [11.37x-30.27x] | 18.55x | 0.19x | 537.2 (35.3) | 1658.2 (148.4) | 4240.9 (410.1) | 21.77x [1.26x-146.91x] |
| Tier 3: Large tail MILPs (`145 <= N <= 4036`) | 8 (40) | **9.66x** [4.49x-20.78x] | 9.66x | 0.27x | 874.9 (162.8) | 2464.9 (498.4) | 6127.1 (1050.1) | 9.57x [1.05x-70.25x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **12.25x** [7.21x-20.80x] | 13.49x | 0.22x | 1093.6 (152.7) | 2823.7 (368.7) | 6667.5 (969.2) | 12.72x [1.26x-146.91x] |
| Tier 3 non-MAD MILPs | 4 (20) | **7.27x** [1.24x-42.49x] | 7.27x | 0.30x | 566.2 (118.3) | 1221.8 (225.1) | 2760.3 (588.8) | 5.35x [1.41x-70.25x] |
| Planted-gap MAD family (zero root LP gap by design) | 8 (64) | **24.87x** [11.33x-54.59x] | 31.86x | 0.18x | 319.5 (45.5) | 1311.6 (279.2) | 3801.0 (500.2) | 35.18x [1.05x-128.89x] |
| Random-weight MAD (negative controls) | 3 (33) | **15.77x** [0.80x-312.77x] | 15.77x | 0.19x | 314.6 (20.8) | 931.4 (93.9) | 2215.2 (243.6) | 13.68x [1.26x-111.93x] |
| All non-planted families (Tiers 1-3) | 23 (229) | **49.80x** [20.64x-120.20x] | 60.93x | 0.12x | 1101.4 (153.4) | 2960.3 (381.3) | 7611.1 (1058.1) | 44.86x [1.26x-2729.32x] |
| All 31 synthetic corpus families | 31 (293) | **41.63x** [21.28x-81.44x] | 52.89x | 0.13x | 1420.9 (198.8) | 4271.9 (660.5) | 11412.1 (1558.2) | 40.09x [1.05x-2729.32x] |
<!-- END GENERATED:TIER_SUMMARY_TABLE -->

### 2.1 Pure-Go vs. In-Process C++ CBC Aggregate Summary

Comparing `BackendGo` directly against in-process `BackendCBC` removes Python MPS formatting and subprocess spawn overhead across the same five workload subsets:

<!-- BEGIN GENERATED:CBC_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `BackendCBC / BackendGo` Total [Clustered 95% CI] | Equal-Family `BackendCBC / BackendGo` Solve [Clustered 95% CI] | `BackendGo` Trial (Med) Sum (ms) | `BackendCBC` Trial (Med) Sum (ms) | Per-Instance `CBC / Go` Total Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Micro-models (`N <= 26`) | 10 (110) | **22.01x** [8.73x-55.49x] | **42.75x** [13.32x-137.21x] | 8.8 (0.8) | 148.8 (13.7) | 14.97x [1.46x-145.19x] |
| Tier 2: Medium MILPs (`30 <= N <= 84`) | 13 (143) | **5.39x** [3.91x-7.44x] | **6.07x** [4.18x-8.80x] | 537.2 (35.3) | 1658.2 (148.4) | 5.39x [0.52x-45.22x] |
| Tier 3: Large MILPs (`145 <= N <= 4036`) | 8 (40) | **3.76x** [2.08x-6.81x] | **4.16x** [2.21x-7.84x] | 874.9 (162.8) | 2464.9 (498.4) | 3.72x [0.39x-14.45x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **4.59x** [3.11x-6.79x] | **4.83x** [3.16x-7.38x] | 1093.6 (152.7) | 2823.7 (368.7) | 5.06x [0.52x-45.22x] |
| All 31 synthetic families | 31 (293) | **7.73x** [5.10x-11.73x] | **10.33x** [6.07x-17.58x] | 1420.9 (198.8) | 4271.9 (660.5) | 6.59x [0.39x-145.19x] |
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
| `t1_std_lp` | 3 | 3 | **626.3x** [467.9x-818.6x] | 0.01 | 6.21 | 0.00 | 6.16 | 0.005 | 0.050 | `OK` |
| `t1_std_lp_max` | 3 | 3 | **658.0x** [245.8x-1105.9x] | 0.01 | 6.05 | 0.00 | 6.01 | 0.005 | 0.048 | `OK` |
| `t1_std_mip` | 3 | 3 | **824.4x** [588.8x-1025.7x] | 0.01 | 7.06 | 0.00 | 7.01 | 0.003 | 0.047 | `OK` |
| `t1_mip_float_obj` | 3 | 3 | **929.2x** [768.4x-1060.6x] | 0.01 | 7.14 | 0.00 | 7.09 | 0.003 | 0.052 | `OK` |
| `t1_whiskas` | 6 | 5 | **546.0x** [412.6x-634.3x] | 0.01 | 6.20 | 0.01 | 6.13 | 0.006 | 0.069 | `OK` |
| `t1_furniture` | 2 | 3 | **282.0x** [76.9x-1099.4x] | 0.02 | 7.64 | 0.02 | 7.58 | 0.004 | 0.048 | `OK` |
| `t1_knapsack_12` | 12 | 3 | **98.9x** [50.6x-289.4x] | 0.11 | 9.38 | 0.10 | 9.30 | 0.008 | 0.090 | `OK` |
| `t1_infeasible_mip` | 2 | 1 | **2120.0x** [1445.0x-2729.3x] | 0.00 | 6.03 | 0.00 | 5.99 | 0.002 | 0.038 | `OK` |
| `t1_mad_g2_i4` | 26 | 34 | **107.0x** [59.1x-128.9x] | 0.08 | 9.16 | 0.05 | 8.94 | 0.031 | 0.207 | `OK` |
| `t1_mad_rand_g2_i4` | 26 | 34 | **62.4x** [40.1x-111.9x] | 0.50 | 33.18 | 0.46 | 32.94 | 0.030 | 0.234 | `OK` |
| `t2_mkp_30` | 30 | 6 | **10.1x** [5.2x-14.5x] | 2.41 | 27.77 | 2.39 | 27.60 | 0.021 | 0.176 | `OK` |
| `t2_mkp_50` | 50 | 8 | **4.9x** [2.4x-29.3x] | 5.00 | 16.94 | 4.97 | 16.68 | 0.033 | 0.253 | `OK` |
| `t2_cflp_36` | 36 | 11 | **50.4x** [21.2x-146.9x] | 0.17 | 9.26 | 0.15 | 9.09 | 0.020 | 0.154 | `OK` |
| `t2_cflp_49` | 49 | 13 | **30.6x** [16.0x-80.7x] | 0.43 | 9.99 | 0.38 | 9.79 | 0.032 | 0.207 | `OK` |
| `t2_gap_45` | 45 | 13 | **17.7x** [4.2x-56.6x] | 0.88 | 14.54 | 0.85 | 14.32 | 0.024 | 0.195 | `OK` |
| `t2_lotsizing_48` | 48 | 32 | **11.4x** [5.1x-26.9x] | 4.01 | 66.73 | 3.95 | 66.51 | 0.034 | 0.240 | `OK` |
| `t2_binpack_44` | 44 | 14 | **13.1x** [5.0x-27.4x] | 1.00 | 13.15 | 0.97 | 12.97 | 0.022 | 0.196 | `OK` |
| `t2_setcover_50` | 50 | 20 | **48.0x** [6.2x-116.4x] | 0.20 | 11.48 | 0.15 | 11.14 | 0.039 | 0.318 | `OK` |
| `t2_mad_g2_i8` | 34 | 38 | **40.5x** [35.0x-47.9x] | 0.22 | 9.21 | 0.16 | 8.93 | 0.072 | 0.277 | `OK` |
| `t2_mad_g3_i9` | 54 | 54 | **52.0x** [39.6x-63.1x] | 0.19 | 9.83 | 0.13 | 9.44 | 0.049 | 0.399 | `OK` |
| `t2_mad_g4_i12` | 84 | 72 | **23.9x** [19.6x-27.6x] | 0.46 | 10.75 | 0.33 | 10.19 | 0.126 | 0.581 | `OK` |
| `t2_mad_rand_g2_i8` | 34 | 38 | **9.4x** [3.4x-25.2x] | 3.16 | 46.30 | 3.10 | 46.02 | 0.050 | 0.306 | `OK` |
| `t2_mad_rand_g3_i9` | 54 | 54 | **6.7x** [1.3x-29.3x] | 17.15 | 164.17 | 17.08 | 163.73 | 0.062 | 0.441 | `OK` |
| `t3_mkp_200` | 200 | 8 | **4.3x** [3.2x-5.6x] | 24.05 | 113.79 | 23.97 | 113.20 | 0.105 | 0.629 | `OK` |
| `t3_cflp_300` | 300 | 34 | **32.1x** [7.4x-70.2x] | 6.31 | 243.11 | 6.20 | 242.21 | 0.106 | 0.903 | `OK` |
| `t3_lotsizing_504` | 504 | 336 | **2.4x** [1.4x-4.4x] | 79.74 | 152.31 | 79.51 | 150.49 | 0.254 | 1.840 | `OK` |
| `t3_sched_1000` | 1000 | 100 | **8.3x** [3.9x-13.6x] | 8.18 | 79.63 | 7.67 | 76.76 | 0.356 | 2.749 | `OK` |
| `t3_mad_g5_i20` | 145 | 95 | **30.6x** [24.5x-34.8x] | 0.59 | 18.94 | 0.44 | 17.77 | 0.150 | 1.059 | `OK` |
| `t3_mad_g6_i30` | 234 | 120 | **15.7x** [10.0x-21.3x] | 1.03 | 18.03 | 0.82 | 16.26 | 0.273 | 1.697 | `OK` |
| `t3_mad_g10_i100` | 1090 | 250 | **5.6x** [1.1x-13.8x] | 8.62 | 60.23 | 7.44 | 52.53 | 1.245 | 8.283 | `OK` |
| `t3_mad_g4_i1000` | 4036 | 1060 | **10.0x** [4.4x-23.9x] | 34.29 | 364.02 | 30.10 | 329.90 | 4.389 | 34.423 | `OK` |
<!-- END GENERATED:FULL_PIPELINE_TABLE -->

## 4. Scalar vs. `GOEXPERIMENT=simd` Build

Ratios are geometric means of per-trial `scalar / SIMD` solve times over the same instances, with 95% t-intervals on the log ratios. "Reachable" is a necessary condition only: the AVX2 `Dot64`/`Axpy64`/`Scale64` paths need a slice of length at least 32, which requires `n + m >= 32`.

<!-- BEGIN GENERATED:SIMD_SUMMARY -->
- **Negative controls** (`n + m < 32`, no AVX2 kernel can run): 1 of 8 have a 95% interval excluding 1. Observed shifts on these micro-models reflect binary code layout and run-to-run variance under `GOEXPERIMENT=simd`, not vector execution.
- **Instances where AVX2 can run**: 2 faster, 0 slower, 21 with no detectable effect, out of 23.
<!-- END GENERATED:SIMD_SUMMARY -->

<!-- BEGIN GENERATED:SIMD_EFFECT_TABLE -->
| Problem ID | `n + m` | AVX2 `Dot64`/`Axpy64` reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `t1_std_lp` | 6 | no (control) | identical source | 1.02x [0.97x-1.07x] | 0.004 | 0.004 | 11 |
| `t1_std_lp_max` | 6 | no (control) | identical source | 0.91x [0.79x-1.04x] | 0.003 | 0.004 | 11 |
| `t1_std_mip` | 6 | no (control) | identical source | 0.99x [0.94x-1.03x] | 0.004 | 0.005 | 11 |
| `t1_mip_float_obj` | 6 | no (control) | identical source | 1.01x [1.00x-1.03x] | 0.004 | 0.004 | 11 |
| `t1_whiskas` | 11 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.02x [1.01x-1.04x] | 0.005 | 0.005 | 11 |
| `t1_furniture` | 5 | no (control) | identical source | 0.99x [0.97x-1.01x] | 0.016 | 0.016 | 11 |
| `t1_knapsack_12` | 15 | no (control) | identical source | 1.02x [1.00x-1.04x] | 0.104 | 0.101 | 11 |
| `t1_infeasible_mip` | 3 | no (control) | identical source | 1.02x [0.96x-1.08x] | 0.000 | 0.000 | 11 |
| `t1_mad_g2_i4` | 60 | possible | no detectable effect | 1.05x [0.97x-1.14x] | 0.046 | 0.047 | 11 |
| `t1_mad_rand_g2_i4` | 60 | possible | no detectable effect | 1.01x [0.99x-1.04x] | 0.459 | 0.461 | 11 |
| `t2_mkp_30` | 36 | possible | no detectable effect | 1.00x [0.99x-1.01x] | 2.391 | 2.397 | 11 |
| `t2_mkp_50` | 58 | possible | no detectable effect | 1.00x [0.99x-1.01x] | 4.970 | 4.978 | 11 |
| `t2_cflp_36` | 47 | possible | no detectable effect | 0.97x [0.94x-1.00x] | 0.146 | 0.148 | 11 |
| `t2_cflp_49` | 62 | possible | no detectable effect | 0.98x [0.90x-1.07x] | 0.379 | 0.379 | 11 |
| `t2_gap_45` | 58 | possible | no detectable effect | 1.03x [0.97x-1.10x] | 0.853 | 0.891 | 11 |
| `t2_lotsizing_48` | 80 | possible | no detectable effect | 1.01x [0.96x-1.06x] | 3.954 | 3.727 | 11 |
| `t2_binpack_44` | 58 | possible | no detectable effect | 0.98x [0.94x-1.01x] | 0.974 | 0.995 | 11 |
| `t2_setcover_50` | 70 | possible | SIMD faster | 1.05x [1.01x-1.09x] | 0.153 | 0.144 | 11 |
| `t2_mad_g2_i8` | 72 | possible | no detectable effect | 1.03x [0.98x-1.09x] | 0.156 | 0.155 | 11 |
| `t2_mad_g3_i9` | 108 | possible | no detectable effect | 1.01x [0.97x-1.05x] | 0.125 | 0.121 | 11 |
| `t2_mad_g4_i12` | 156 | possible | no detectable effect | 0.97x [0.91x-1.03x] | 0.330 | 0.359 | 11 |
| `t2_mad_rand_g2_i8` | 72 | possible | no detectable effect | 1.00x [0.95x-1.05x] | 3.095 | 3.224 | 11 |
| `t2_mad_rand_g3_i9` | 108 | possible | no detectable effect | 1.02x [0.99x-1.05x] | 17.076 | 17.201 | 11 |
| `t3_mkp_200` | 208 | possible | no detectable effect | 1.03x [0.98x-1.08x] | 23.973 | 22.450 | 5 |
| `t3_cflp_300` | 334 | possible | no detectable effect | 0.96x [0.83x-1.11x] | 6.200 | 5.988 | 5 |
| `t3_lotsizing_504` | 840 | possible | no detectable effect | 1.03x [0.99x-1.07x] | 79.507 | 78.049 | 5 |
| `t3_sched_1000` | 1100 | possible | no detectable effect | 1.04x [0.95x-1.13x] | 7.667 | 7.579 | 5 |
| `t3_mad_g5_i20` | 240 | possible | no detectable effect | 0.89x [0.74x-1.07x] | 0.438 | 0.499 | 5 |
| `t3_mad_g6_i30` | 354 | possible | no detectable effect | 0.94x [0.82x-1.08x] | 0.816 | 0.833 | 5 |
| `t3_mad_g10_i100` | 1340 | possible | no detectable effect | 1.00x [0.90x-1.11x] | 7.441 | 7.371 | 5 |
| `t3_mad_g4_i1000` | 5096 | possible | SIMD faster | 1.10x [1.04x-1.16x] | 30.097 | 28.145 | 5 |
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
| `t1_whiskas` | **0.01** (1 / 0) | 0.00 (1 / 0) | 0.01 (1) | 0.00 (1) | 0.003 | 0.52 | 0.52 |
| `t1_furniture` | **0.02** (1 / 0) | 0.01 (1 / 0) | 0.02 (1) | 0.01 (1) | 0.003 | 1075.00 | 1075.00 |
| `t1_knapsack_12` | **0.10** (1 / 8) | 0.12 (2 / 8) | 0.17 (18) | 0.25 (35) | 0.008 | 513.24 | 578.65 |
| `t1_infeasible_mip` | **0.00** (0 / 0) | 0.00 (0 / 0) | 0.00 (0) | 0.00 (0) | 0.001 | 0.00 | 1.50 |
| `t1_mad_g2_i4` | **0.05** (1 / 0) | 0.05 (1 / 0) | 0.07 (1) | 0.60 (4) | 0.089 | 2400.00 | 2400.00 |
| `t1_mad_rand_g2_i4` | **0.46** (2 / 0) | 0.57 (12 / 0) | 0.56 (12) | 0.81 (109) | 0.106 | 4601.00 | 4257.00 |
| `t2_mkp_30` | **2.39** (5 / 9) | 3.21 (40 / 9) | 1.18 (51) | 1.07 (61) | 0.032 | 1917.24 | 1966.92 |
| `t2_mkp_50` | **4.97** (1 / 4) | 14.82 (2 / 4) | 5.76 (118) | 5.27 (111) | 0.044 | 2620.01 | 2648.37 |
| `t2_cflp_36` | **0.15** (1 / 2) | 0.24 (3 / 2) | 0.18 (7) | 0.19 (7) | 0.028 | 801.17 | 781.97 |
| `t2_cflp_49` | **0.38** (1 / 10) | 0.72 (4 / 10) | 0.35 (9) | 0.32 (9) | 0.039 | 909.02 | 827.30 |
| `t2_gap_45` | **0.85** (1 / 9) | 0.42 (1 / 9) | 1.78 (41) | 2.10 (60) | 0.029 | 195.18 | 178.04 |
| `t2_lotsizing_48` | **3.95** (2 / 37) | 7.10 (25 / 37) | 3.45 (162) | 3.81 (199) | 0.065 | 2245.81 | 2052.34 |
| `t2_binpack_44` | **0.97** (2 / 6) | 1.50 (5 / 6) | 10.06 (772) | 29.69 (1941) | 0.029 | 30.32 | 29.30 |
| `t2_setcover_50` | **0.15** (1 / 6) | 0.37 (2 / 6) | 0.67 (6) | 0.66 (6) | 0.031 | 58.10 | 56.84 |
| `t2_mad_g2_i8` | **0.16** (1 / 0) | 0.88 (8 / 0) | 0.92 (8) | 0.84 (9) | 0.112 | 2400.00 | 2400.00 |
| `t2_mad_g3_i9` | **0.13** (1 / 0) | 0.13 (2 / 0) | 0.13 (2) | 2.75 (13) | 0.251 | 4800.00 | 4800.00 |
| `t2_mad_g4_i12` | **0.33** (1 / 0) | 3.47 (22 / 0) | 3.14 (22) | 5.37 (23) | 0.366 | 8000.00 | 8000.00 |
| `t2_mad_rand_g2_i8` | **3.10** (43 / 0) | 3.24 (112 / 0) | 3.12 (112) | 3.78 (45) | 0.155 | 5975.00 | 5894.00 |
| `t2_mad_rand_g3_i9` | **17.08** (196 / 0) | 32.92 (188 / 0) | 32.11 (188) | 83.59 (682) | 0.282 | 7720.00 | 6060.00 |
| `t3_mkp_200` | **23.97** (250 / 14) | 108.38 (1135 / 16) | 223.14 (5000, `NodeLimit`) | 204.44 (5000, `NodeLimit`) | 0.131 | 12906.80 | 12955.46 |
| `t3_cflp_300` | **6.20** (1 / 28) | 19.01 (54 / 34) | 9.04 (116) | 9.14 (118) | 0.170 | 2187.30 | 2081.53 |
| `t3_lotsizing_504` | **79.51** (2 / 206) | 116.26 (376 / 206) | 250.06 (2854, `TimeLimit`) | 250.03 (2952, `TimeLimit`) | 0.723 | 13120.44 | 10518.99 |
| `t3_sched_1000` | **7.67** (31 / 55) | 27.84 (87 / 53) | 250.10 (1705, `TimeLimit`) | 250.11 (1770, `TimeLimit`) | 0.229 | 46818.28 | 46971.09 |
| `t3_mad_g5_i20` | **0.44** (1 / 0) | 3.34 (17 / 0) | 2.78 (17) | 0.51 (1) | 0.645 | 12000.00 | 12000.00 |
| `t3_mad_g6_i30` | **0.82** (1 / 0) | 9.64 (58 / 0) | 8.24 (58) | 14.01 (74) | 1.577 | 16800.00 | 16800.00 |
| `t3_mad_g10_i100` | **7.44** (2 / 0) | 22.00 (25 / 0) | 20.57 (25) | 250.34 (161, `TimeLimit`) | 2.594 | 88000.00 | 88000.00 |
| `t3_mad_g4_i1000` | **30.10** (1 / 0) | 32.02 (2 / 0) | 30.88 (2) | 251.32 (9, `TimeLimit`) | 56.802 | 208000.00 | 208000.00 |
<!-- END GENERATED:FULL_CHECKPOINT_TABLE -->

## 6. Linear Sum Assignment (`goblin/assign` vs. `scipy.optimize.linear_sum_assignment`)

The 22-family synthetic Linear Sum Assignment corpus (`testdata/assign_corpus/manifest.json`; 11 randomized trials per family for Tiers 1-2 and 5 for Tier 3, 200 instances in total) compares pure-Go `assign.LinearSumFlat` against SciPy's C++ `rectangular_lsap` extension in warm state on bit-identical `float64` cost matrices, timing `linear_sum_assignment` without post-solve NumPy array gather overhead.

### 6.1 Aggregate LSAP Tier Summary

<!-- BEGIN GENERATED:ASSIGN_TIER_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `SciPy Solve / goblin` GeoMean [Clustered 95% CI] | Pooled Trial `SciPy Solve / goblin` | Equal-Family `SciPy Total / goblin` | `goblin` Solve Trial (Med) Sum (ms) | SciPy Solve Trial (Med) Sum (ms) | Per-Instance `SciPy Solve / goblin` Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Micro/Small (`N <= 32`) | 6 (66) | **1.49x** [1.24x-1.79x] | 1.49x | 4.49x | 0.209 (0.0183) | 0.308 (0.0280) | 1.56x [0.81x-2.59x] |
| Tier 2: Medium / Target p90 (`64 <= N <= 256`) | 9 (99) | **2.91x** [1.79x-4.72x] | 2.91x | 2.74x | 9.048 (0.793) | 32.070 (2.902) | 2.58x [0.97x-15.75x] |
| Tier 3: Large Tail (`500 <= N <= 2000`) | 7 (35) | **2.83x** [1.85x-4.33x] | 2.83x | 3.66x | 217.239 (41.987) | 913.260 (181.461) | 2.59x [1.47x-5.98x] |
| Square families ($m = n$) | 16 (146) | **2.70x** [1.97x-3.69x] | 2.64x | 3.62x | 221.824 (41.983) | 934.938 (182.479) | 2.21x [0.81x-15.75x] |
| Rectangular families ($m \neq n$, wide and tall) | 6 (54) | **1.77x** [1.28x-2.45x] | 1.65x | 2.99x | 4.672 (0.816) | 10.699 (1.911) | 1.79x [0.86x-2.60x] |
| Degenerate / structured (ties, rank-1, geometric, sparse) | 7 (65) | **2.25x** [1.12x-4.51x] | 2.37x | 2.67x | 35.010 (6.050) | 63.190 (10.671) | 1.78x [0.91x-15.75x] |
| **All 22 synthetic LSAP families** | 22 (200) | **2.40x** [1.88x-3.08x] | 2.32x | 3.44x | 226.496 (42.799) | 945.638 (184.391) | 2.00x [0.81x-15.75x] |
<!-- END GENERATED:ASSIGN_TIER_SUMMARY_TABLE -->

### 6.2 Full 22-Family LSAP Pipeline Comparison

<!-- BEGIN GENERATED:ASSIGN_PIPELINE_TABLE -->
| Problem ID | Shape ($m \times n$) | Family | Paired `SciPy Solve / goblin` | GoSolve Med (ms) | SciPySolve Med (ms) | GoTotal Med (ms) | SciPyTotal Med (ms) | Go Solve Mean $\pm$ SD (ms) | SciPy Solve Mean $\pm$ SD (ms) | Trial 0 Obj | Parity |
| :--- | :---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `a1_canon_4x4` | $4 \times 4$ | `canonical` | **1.86x** | 0.0005 | 0.0008 | 0.0006 | 0.0106 | $0.0005 \pm 0.0001$ | $0.0009 \pm 0.0002$ | 275.00 | `OK` |
| `a1_unif_10x10` | $10 \times 10$ | `uniform` | **1.40x** | 0.0016 | 0.0024 | 0.0019 | 0.0100 | $0.0017 \pm 0.0006$ | $0.0023 \pm 0.0004$ | 18107.93 | `OK` |
| `a1_ties_20x20` | $20 \times 20$ | `integer_ties` | **1.64x** | 0.0034 | 0.0060 | 0.0051 | 0.0148 | $0.0036 \pm 0.0012$ | $0.0059 \pm 0.0015$ | 4.00 | `OK` |
| `a1_wide_16x32` | $16 \times 32$ | `wide` | **1.22x** | 0.0034 | 0.0039 | 0.0048 | 0.0138 | $0.0032 \pm 0.0006$ | $0.0039 \pm 0.0008$ | 5044.66 | `OK` |
| `a1_tall_32x16` | $32 \times 16$ | `tall` | **1.24x** | 0.0033 | 0.0042 | 0.0054 | 0.0148 | $0.0036 \pm 0.0010$ | $0.0044 \pm 0.0008$ | 2840.65 | `OK` |
| `a1_sparse_24x24` | $24 \times 24$ | `sparse` | **1.70x** | 0.0060 | 0.0107 | 0.0106 | 0.0316 | $0.0064 \pm 0.0020$ | $0.0106 \pm 0.0017$ | 2261.00 | `OK` |
| `a2_unif_64x64` | $64 \times 64$ | `uniform` | **2.70x** | 0.0287 | 0.0707 | 0.0406 | 0.0964 | $0.0258 \pm 0.0066$ | $0.0683 \pm 0.0105$ | 16825.55 | `OK` |
| `a2_unif_100x100` | $100 \times 100$ | `uniform` | **3.28x** | 0.0522 | 0.171 | 0.0821 | 0.218 | $0.0523 \pm 0.0058$ | $0.172 \pm 0.0259$ | 15794.03 | `OK` |
| `a2_ties_100x100` | $100 \times 100$ | `integer_ties` | **1.93x** | 0.0477 | 0.0920 | 0.0864 | 0.140 | $0.0497 \pm 0.0122$ | $0.0949 \pm 0.0152$ | 1.00 | `OK` |
| `a2_geom_100x100` | $100 \times 100$ | `geometric` | **1.56x** | 0.138 | 0.213 | 0.164 | 0.248 | $0.150 \pm 0.0480$ | $0.228 \pm 0.0414$ | 610058.93 | `OK` |
| `a2_rank1_100x100` | $100 \times 100$ | `rank1` | **12.36x** | 0.0599 | 0.681 | 0.0777 | 0.754 | $0.0560 \pm 0.0080$ | $0.686 \pm 0.0336$ | 20173201.47 | `OK` |
| `a2_wide_80x200` | $80 \times 200$ | `wide` | **1.87x** | 0.0360 | 0.0705 | 0.0633 | 0.145 | $0.0390 \pm 0.0118$ | $0.0710 \pm 0.0078$ | 3410.92 | `OK` |
| `a2_tall_200x80` | $200 \times 80$ | `tall` | **1.84x** | 0.0396 | 0.0778 | 0.0686 | 0.150 | $0.0434 \pm 0.0107$ | $0.0782 \pm 0.0075$ | 4329.48 | `OK` |
| `a2_max_128x128` | $128 \times 128$ | `maximize` | **3.43x** | 0.0811 | 0.276 | 0.110 | 0.352 | $0.0823 \pm 0.0126$ | $0.281 \pm 0.0291$ | 1233885.41 | `OK` |
| `a2_unif_256x256` | $256 \times 256$ | `uniform` | **3.84x** | 0.310 | 1.250 | 0.429 | 1.654 | $0.324 \pm 0.0480$ | $1.236 \pm 0.119$ | 14858.73 | `OK` |
| `a3_unif_500x500` | $500 \times 500$ | `uniform` | **3.81x** | 1.234 | 5.056 | 1.885 | 7.519 | $1.368 \pm 0.249$ | $5.157 \pm 0.378$ | 16720.22 | `OK` |
| `a3_ties_500x500` | $500 \times 500$ | `integer_ties` | **1.70x** | 0.855 | 1.456 | 1.408 | 3.962 | $0.850 \pm 0.0441$ | $1.445 \pm 0.0470$ | 0.00 | `OK` |
| `a3_geom_500x500` | $500 \times 500$ | `geometric` | **1.63x** | 4.940 | 8.212 | 5.452 | 8.968 | $5.567 \pm 2.017$ | $8.938 \pm 2.602$ | 1396753.69 | `OK` |
| `a3_wide_250x1000` | $250 \times 1000$ | `wide` | **2.53x** | 0.333 | 0.809 | 0.710 | 3.804 | $0.329 \pm 0.0247$ | $0.833 \pm 0.0630$ | 2515.07 | `OK` |
| `a3_tall_1000x250` | $1000 \times 250$ | `tall` | **2.35x** | 0.400 | 0.946 | 0.792 | 3.907 | $0.409 \pm 0.0210$ | $0.961 \pm 0.0300$ | 2394.37 | `OK` |
| `a3_unif_1000x1000` | $1000 \times 1000$ | `uniform` | **4.91x** | 5.779 | 27.824 | 7.409 | 36.835 | $5.718 \pm 0.339$ | $28.128 \pm 2.190$ | 16203.23 | `OK` |
| `a3_unif_2000x2000` | $2000 \times 2000$ | `uniform` | **4.73x** | 28.445 | 137.158 | 39.144 | 179.154 | $29.206 \pm 4.462$ | $137.189 \pm 10.033$ | 16450.52 | `OK` |
<!-- END GENERATED:ASSIGN_PIPELINE_TABLE -->

### 6.3 LSAP Scalar vs. `GOEXPERIMENT=simd` (`AllAbsLE64`, `MinReducedSkip64`, `InitReducedRow64`, and `Min2ReducedRow64`)

<!-- BEGIN GENERATED:ASSIGN_SIMD_SUMMARY -->
- **Negative controls** (`max(rows, cols) < 32` with no `>= 8x8` tall transpose and either fused square `Minimize` non-sparse path or `rows * cols < 32`, so no AVX2 kernel runs): 1 of 3 have a 95% interval excluding 1.
- **Instances where AVX2 kernels run** (`max(rows, cols) >= 32`, tall `rows > cols` with `>= 8x8`, or fallback `AllAbsLE64`/`ValidateAndNegate64` at `rows * cols >= 32`): 18 faster, 1 slower, 0 with no detectable effect, out of 19.
<!-- END GENERATED:ASSIGN_SIMD_SUMMARY -->

<!-- BEGIN GENERATED:ASSIGN_SIMD_TABLE -->
| Problem ID | Shape ($m \times n$) | `max(m, n)` | AVX2 kernels reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | :---: | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `a1_canon_4x4` | $4 \times 4$ | 4 | no (control) | identical source | 1.01x [0.95x-1.07x] | 0.0005 | 0.0004 | 11 |
| `a1_unif_10x10` | $10 \times 10$ | 10 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.14x [1.04x-1.25x] | 0.0016 | 0.0015 | 11 |
| `a1_ties_20x20` | $20 \times 20$ | 20 | no (control) | identical source | 0.99x [0.93x-1.04x] | 0.0034 | 0.0035 | 11 |
| `a1_wide_16x32` | $16 \times 32$ | 32 | possible | SIMD faster | 1.05x [1.02x-1.07x] | 0.0034 | 0.0032 | 11 |
| `a1_tall_32x16` | $32 \times 16$ | 32 | possible | SIMD faster | 1.08x [1.04x-1.12x] | 0.0033 | 0.0032 | 11 |
| `a1_sparse_24x24` | $24 \times 24$ | 24 | possible | SIMD slower | 0.94x [0.91x-0.98x] | 0.0060 | 0.0063 | 11 |
| `a2_unif_64x64` | $64 \times 64$ | 64 | possible | SIMD faster | 1.22x [1.16x-1.29x] | 0.0287 | 0.0231 | 11 |
| `a2_unif_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.31x [1.27x-1.35x] | 0.0522 | 0.0409 | 11 |
| `a2_ties_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.57x [1.47x-1.68x] | 0.0477 | 0.0301 | 11 |
| `a2_geom_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.62x [1.36x-1.94x] | 0.138 | 0.0862 | 11 |
| `a2_rank1_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.19x [1.15x-1.22x] | 0.0599 | 0.0489 | 11 |
| `a2_wide_80x200` | $80 \times 200$ | 200 | possible | SIMD faster | 1.42x [1.22x-1.66x] | 0.0360 | 0.0273 | 11 |
| `a2_tall_200x80` | $200 \times 80$ | 200 | possible | SIMD faster | 1.27x [1.02x-1.58x] | 0.0396 | 0.0315 | 11 |
| `a2_max_128x128` | $128 \times 128$ | 128 | possible | SIMD faster | 1.36x [1.18x-1.58x] | 0.0811 | 0.0563 | 11 |
| `a2_unif_256x256` | $256 \times 256$ | 256 | possible | SIMD faster | 1.54x [1.43x-1.65x] | 0.310 | 0.194 | 11 |
| `a3_unif_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 1.76x [1.35x-2.30x] | 1.234 | 0.731 | 5 |
| `a3_ties_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 1.94x [1.12x-3.37x] | 0.855 | 0.387 | 5 |
| `a3_geom_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.61x [2.48x-2.74x] | 4.940 | 1.870 | 5 |
| `a3_wide_250x1000` | $250 \times 1000$ | 1000 | possible | SIMD faster | 1.76x [1.62x-1.91x] | 0.333 | 0.201 | 5 |
| `a3_tall_1000x250` | $1000 \times 250$ | 1000 | possible | SIMD faster | 1.55x [1.47x-1.63x] | 0.400 | 0.250 | 5 |
| `a3_unif_1000x1000` | $1000 \times 1000$ | 1000 | possible | SIMD faster | 1.61x [1.42x-1.82x] | 5.779 | 3.466 | 5 |
| `a3_unif_2000x2000` | $2000 \times 2000$ | 2000 | possible | SIMD faster | 1.50x [1.48x-1.52x] | 28.445 | 19.129 | 5 |
<!-- END GENERATED:ASSIGN_SIMD_TABLE -->

## 7. Production Binary Footprint and Linker Dead-Code Elimination

Standalone `CGO_ENABLED=0` binaries compiled across the four canonical `goblin/assign` and `goblin` build profiles (`bench/results/goblin_binary_size.json`), verifying that unreferenced `WithCertified`, `WithVIPRTrace`, `encoding/json`, and (in `goblin/assign`) `math/big` symbols are eliminated by the Go linker:

<!-- BEGIN GENERATED:BINARY_SIZE_TABLE -->
| Profile | Default Raw / Stripped (KiB) | `GOEXPERIMENT=simd` Raw / Stripped (KiB) | Stripped Delta vs. Default | `goblin` Text (KiB) | `math/big` Syms | `encoding/json` Syms | `VIPR` Syms | `Certif` Syms |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `assign` default (`LinearSum` + `SolveInto`) | 2822.8 / **1768.2** | 2858.1 / **1832.2** | baseline | 118.7 | `0` | `0` | `0` | `0` |
| `assign` certified (`+ assign.WithCertified(true)`) | 2942.9 / **1844.2** | 2980.7 / **1916.2** | +76.0 KiB (+4.3%) | 177.2 | `0` | `0` | `0` | `17` |
| `goblin` default (`Model.Solve`, `DefaultOptions`) | 5926.3 / **3784.2** | 5805.2 / **3800.2** | baseline | 1171.2 | `130` | `0` | `0` | `0` |
| `goblin` certified + VIPR (`+ WithCertified + WithVIPRTrace`) | 7434.4 / **4808.2** | 7298.5 / **4828.2** | +1024.0 KiB (+27.1%) | 1778.4 | `159` | `0` | `227` | `21` |
<!-- END GENERATED:BINARY_SIZE_TABLE -->

## 8. Combinatorial Group-Item Allocation (Automatic `Model.Solve` Dispatch vs. Pure Branch-and-Cut)

The 13-family combinatorial MAD corpus (`testdata/mad_corpus/manifest.json`; 131 randomized trials across the `pmad_base_g10_i2` base instance with exact Trial-0 optimum `24137`, 8 PMAD families across $G \in \{6, 10, 20\}$, $I \in \{4..12\}$, and $\lambda \in \{0.25, 1.0\}$, plus 4 random-weight controls) evaluates default `Model.Solve` (automatic algebraic MAD detection routed to `internal/mad`, alongside internal `StrategyDP` and `StrategyBruteForce` breakdowns when DFS states are at most `250,000`) against 250 ms-capped pure Branch-and-Cut (`WithCombinatorialSearch(false)` on `BackendGo`, in-process `BackendCBC`, and Python `PuLP + CBC` subprocess execution) with `1e-9` combinatorial parity and `[BestBound, Incumbent]` containment.

### 8.1 Aggregate Combinatorial MAD Summary

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Auto Trial (Med) Sum (ms) | DP Trial (Med) Sum (ms) | DFS Trial (Med) Sum (ms) | MILP Go Trial (Med) Sum (ms) [Opt] | In-Process CBC Trial (Med) Sum (ms) [Opt] | Python PuLP+CBC Trial (Med) Sum (ms) [Opt] | Equal-Family `MILP Go / Auto` [95% CI] | Equal-Family `CBC / Auto` [95% CI] | Equal-Family `Python / Auto` [95% CI] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| PMAD base (`G = 10, I = 2`) | 1 (11) | 0.351 (0.0317) | 0.0992 (0.0091) | 0.980 (0.0876) | 908.0 (15.8) [8/11] | 714.1 (63.8) [11/11] | 1588.2 (180.9) [11/11] | **859.7x** | **1843.5x** | **3728.5x** |
| PMAD small & medium (`I <= 10`) | 6 (66) | 96.948 (8.799) | 94.801 (8.586) | 404.611 (37.020) [2/6] | 15716.8 (1500.7) [8/66] | 12770.6 (1174.2) [29/66] | 15923.2 (1451.1) [23/66] | **434.3x** [79.4x-2375.4x] | **313.4x** [83.7x-1172.9x] | **435.3x** [90.6x-2091.8x] |
| PMAD large (`I = 12`) | 2 (10) | 302.971 (60.823) | 300.218 (59.857) | skip (>250k) | 2501.9 (500.4) [0/10] | 2541.0 (508.0) [0/10] | 2754.7 (550.6) [0/10] | **8.8x** [0.1x-1023.9x] | **9.0x** [0.1x-915.3x] | **9.7x** [0.1x-726.9x] |
| Random-weight MAD controls (`I <= 12`) | 4 (44) | 5.016 (0.448) | 4.198 (0.377) | 291.812 (26.302) | 2228.9 (254.7) [39/44] | 3854.2 (369.7) [35/44] | 4984.8 (505.1) [34/44] | **124.2x** [23.4x-659.4x] | **607.8x** [298.9x-1235.8x] | **1180.7x** [528.1x-2640.0x] |
| **All 13 combinatorial MAD families** | 13 (131) | 405.286 (70.101) | 399.317 (68.828) | 697.403 (63.409) [7/13] | 21355.6 (2271.5) [55/131] | 19879.9 (2115.7) [75/131] | 25251.0 (2687.7) [68/131] | **171.1x** [54.9x-533.2x] | **255.0x** [86.6x-751.0x] | **389.0x** [114.0x-1327.5x] |
<!-- END GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->

### 8.2 Full 13-Family Combinatorial MAD Pipeline Comparison

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
| Problem ID | $G \times I \times T$ | $\lambda$ | Auto Strategy | Auto Med (ms) | DP Med (ms) | DFS Med (ms) | MILP Go 250 ms | In-Process CBC 250 ms | Python PuLP+CBC 250 ms | Trial 0 Obj | Parity |
| :--- | :---: | ---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `pmad_base_g10_i2` | $10 \times 2 \times 6$ | 1.00 | `DP` | 0.0317 | 0.0091 | 0.0876 | 15.77 (8/11 opt) | 63.76 (`Optimal`) | 180.94 (`Optimal`) | 24137.0 | `OK` |
| `pmad_g6_i6_lam025` | $6 \times 6 \times 6$ | 0.25 | `DP` | 0.116 | 0.0897 | 28.451 | 250.03 (4/11 opt) | 110.52 (`Optimal`) | 179.13 (`Optimal`) | 13259.5 | `OK` |
| `pmad_g6_i10_lam10` | $6 \times 10 \times 6$ | 1.00 | `DP` | 2.812 | 2.801 | skip (>250k) | 250.08 (`TimeLimit`) | 252.02 (1/11 opt) | 274.01 (`TimeLimit`) | 14018.0 | `OK` |
| `pmad_g6_i12_lam025` | $6 \times 12 \times 6$ | 0.25 | `DP` | 19.547 | 19.255 | skip (>250k) | 250.10 (`TimeLimit`) | 251.58 (`TimeLimit`) | 265.65 (`TimeLimit`) | 9787.0 | `OK` |
| `pmad_g10_i4_lam025` | $10 \times 4 \times 6$ | 0.25 | `DP` | 0.0613 | 0.0333 | 8.569 | 250.08 (4/11 opt) | 52.92 (`Optimal`) | 146.78 (`Optimal`) | 23954.0 | `OK` |
| `pmad_g10_i8_lam10` | $10 \times 8 \times 6$ | 1.00 | `DP` | 0.762 | 0.715 | skip (>250k) | 250.12 (`TimeLimit`) | 252.53 (3/11 opt) | 281.64 (`TimeLimit`) | 21928.0 | `OK` |
| `pmad_g10_i10_lam025` | $10 \times 10 \times 6$ | 0.25 | `DP` | 4.751 | 4.693 | skip (>250k) | 250.20 (`TimeLimit`) | 252.42 (1/11 opt) | 283.67 (1/11 opt) | 22570.0 | `OK` |
| `pmad_g20_i6_lam10` | $20 \times 6 \times 6$ | 1.00 | `DP` | 0.297 | 0.255 | skip (>250k) | 250.19 (`TimeLimit`) | 253.82 (2/11 opt) | 285.82 (`TimeLimit`) | 43530.0 | `OK` |
| `pmad_g20_i12_lam10` | $20 \times 12 \times 6$ | 1.00 | `DP` | 41.276 | 40.602 | skip (>250k) | 250.27 (`TimeLimit`) | 256.41 (`TimeLimit`) | 284.97 (`TimeLimit`) | 38256.0 | `OK` |
| `mad_comb_rand_g2_i4` | $2 \times 4 \times 6$ | 0.00 | `BruteForce` | 0.0148 | 0.0036 | 0.0022 | 0.54 (`Optimal`) | 10.64 (`Optimal`) | 34.06 (`Optimal`) | 4601.0 | `OK` |
| `mad_comb_rand_g2_i8` | $2 \times 8 \times 6$ | 0.00 | `BruteForce` | 0.0343 | 0.0302 | 0.0181 | 3.10 (`Optimal`) | 12.01 (`Optimal`) | 43.93 (`Optimal`) | 5975.0 | `OK` |
| `mad_comb_rand_g3_i9` | $3 \times 9 \times 6$ | 0.00 | `DP` | 0.0653 | 0.0432 | 0.247 | 17.29 (`Optimal`) | 96.18 (`Optimal`) | 163.86 (`Optimal`) | 7720.0 | `OK` |
| `mad_comb_rand_g4_i12` | $4 \times 12 \times 6$ | 0.00 | `DP` | 0.333 | 0.300 | 26.034 | 233.78 (6/11 opt) | 250.88 (2/11 opt) | 263.27 (1/11 opt) | 7905.0 | `OK` |
<!-- END GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
