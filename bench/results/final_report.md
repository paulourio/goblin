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
- **Unified telemetry source**: fingerprint `75179088c01d8110` (working tree on top of commit `9824655d4446b26cd06f5db7cf4eda5399b34b60`), Go toolchains default `go1.27.3-X:nodwarf5` and SIMD `go1.27.3-X:simd`, Linux kernel `6.18.64-gentoo-r1-x86_64`; the documentation gate rejects any telemetry file whose commit, fingerprint, toolchain SIMD mode, or kernel differs.
- **CPU affinity**: goblin `14`; Python + CBC `14`; Python + SciPy `14`.
- **Python MILP reference**: PuLP `4.2.0`, `CBC devel (git:c1c171ec)` (`cbc`, SHA-256 `0be2af228dd0056d`, `ratioGap=1e-6`, `allowableGap=1e-6`).
- **Python LSAP reference**: SciPy `1.18.1` (`scipy.optimize.linear_sum_assignment`, C++ `rectangular_lsap`), NumPy `2.5.4`.
- **CBC subprocess spawn floor**: 7.79 ms median on a 1-variable MILP and 7.33 ms median on a 1-variable LP (measured separately for provenance; summary tables report unadjusted wall times and paired ratios without floor subtraction).
- **goblin `WithCBC()` backend**: COIN-OR CBC/CLP `devel` (commit `c1c171ec`, vendored in `third_party/Cbc` and built with `-O3 -DNDEBUG`), linked in-process through `cgo` when built with `-tags cbc` (`gb.WithCBC()`). Both Python `PuLP + CBC` and in-process `BackendCBC` run the same `c1c171ec` solver stack at matching `1e-6` relative and absolute MIP gap tolerances; untouched default settings map `MaxCutPasses` to `passC = 30` on `BackendCBC`, neither backend caps nodes by default, and both honor explicit `WithMaxNodes` and `WithMaxCutPasses` overrides.
<!-- END GENERATED:PROVENANCE -->

## 2. Aggregate Workload Tier Summary

Tier 1 micro-models are dominated by Python subprocess spawn overhead, and the planted-gap MAD family is constructed so that root heuristics close the gap without branching; the bold row isolates solver-dominated Tier 2 and Tier 3 non-planted MILPs across paired trial instances.

<!-- BEGIN GENERATED:TIER_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `Py / Go` GeoMean [Clustered 95% CI] | Pooled Trial `Py / Go` | Equal-Family `Go / CBC` | `Go` Trial (Med) Sum (ms) | `CBC` Trial (Med) Sum (ms) | `Py` Trial (Med) Sum (ms) | Per-Instance `Py / Go` Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Canonical micro-models (`N <= 26`, spawn-dominated) | 10 (110) | **411.15x** [181.47x-931.50x] | 411.15x | 0.05x | 9.7 (0.8) | 153.0 (14.5) | 1159.0 (108.7) | 601.78x [36.94x-2807.73x] |
| Tier 2: Target p90 MILPs (`30 <= N <= 84`) | 13 (143) | **19.28x** [11.78x-31.55x] | 19.28x | 0.19x | 556.4 (37.7) | 1735.8 (154.3) | 4493.9 (433.9) | 23.84x [1.38x-170.64x] |
| Tier 3: Large tail MILPs (`145 <= N <= 4036`) | 8 (40) | **9.67x** [4.54x-20.59x] | 9.67x | 0.27x | 904.6 (170.6) | 2573.8 (519.8) | 6413.8 (1103.2) | 9.52x [1.08x-71.57x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **12.39x** [7.37x-20.85x] | 13.63x | 0.22x | 1132.3 (159.6) | 2959.2 (385.1) | 6996.5 (1016.2) | 13.27x [1.38x-170.64x] |
| Tier 3 non-MAD MILPs | 4 (20) | **7.40x** [1.27x-43.22x] | 7.40x | 0.29x | 585.5 (122.7) | 1281.1 (235.7) | 2886.4 (616.8) | 5.22x [1.44x-71.57x] |
| Planted-gap MAD family (zero root LP gap by design) | 8 (64) | **27.06x** [11.43x-64.07x] | 36.00x | 0.18x | 329.5 (48.7) | 1362.5 (290.1) | 4028.8 (532.0) | 35.83x [1.08x-180.77x] |
| Random-weight MAD (negative controls) | 3 (33) | **15.42x** [0.89x-267.37x] | 15.42x | 0.20x | 324.0 (22.4) | 978.0 (97.5) | 2307.5 (253.0) | 15.55x [1.38x-90.52x] |
| All non-planted families (Tiers 1-3) | 23 (229) | **50.99x** [20.98x-123.92x] | 62.43x | 0.12x | 1141.2 (160.4) | 3100.1 (398.5) | 8037.9 (1113.8) | 43.90x [1.38x-2807.73x] |
| All 31 synthetic corpus families | 31 (293) | **43.30x** [21.97x-85.32x] | 55.35x | 0.13x | 1470.7 (209.1) | 4462.6 (688.5) | 12066.7 (1645.8) | 38.13x [1.08x-2807.73x] |
<!-- END GENERATED:TIER_SUMMARY_TABLE -->

### 2.1 Pure-Go vs. In-Process C++ CBC Aggregate Summary

Comparing `BackendGo` directly against in-process `BackendCBC` removes Python MPS formatting and subprocess spawn overhead across the same five workload subsets:

<!-- BEGIN GENERATED:CBC_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `BackendCBC / BackendGo` Total [Clustered 95% CI] | Equal-Family `BackendCBC / BackendGo` Solve [Clustered 95% CI] | `BackendGo` Trial (Med) Sum (ms) | `BackendCBC` Trial (Med) Sum (ms) | Per-Instance `CBC / Go` Total Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Micro-models (`N <= 26`) | 10 (110) | **20.90x** [8.51x-51.37x] | **40.13x** [12.66x-127.18x] | 9.7 (0.8) | 153.0 (14.5) | 17.05x [3.12x-133.40x] |
| Tier 2: Medium MILPs (`30 <= N <= 84`) | 13 (143) | **5.35x** [3.98x-7.19x] | **5.99x** [4.23x-8.50x] | 556.4 (37.7) | 1735.8 (154.3) | 5.59x [0.58x-43.62x] |
| Tier 3: Large MILPs (`145 <= N <= 4036`) | 8 (40) | **3.71x** [2.06x-6.67x] | **4.09x** [2.20x-7.61x] | 904.6 (170.6) | 2573.8 (519.8) | 3.50x [0.40x-14.42x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **4.56x** [3.14x-6.64x] | **4.82x** [3.19x-7.27x] | 1132.3 (159.6) | 2959.2 (385.1) | 5.09x [0.58x-43.62x] |
| All 31 synthetic families | 31 (293) | **7.56x** [5.04x-11.32x] | **10.03x** [5.96x-16.88x] | 1470.7 (209.1) | 4462.6 (688.5) | 6.97x [0.40x-133.40x] |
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
| `t1_std_lp` | 3 | 3 | **692.5x** [471.1x-937.9x] | 0.01 | 7.08 | 0.00 | 7.01 | 0.005 | 0.063 | `OK` |
| `t1_std_lp_max` | 3 | 3 | **687.7x** [539.9x-999.4x] | 0.01 | 6.38 | 0.00 | 6.33 | 0.005 | 0.054 | `OK` |
| `t1_std_mip` | 3 | 3 | **778.3x** [508.1x-1204.4x] | 0.01 | 8.31 | 0.01 | 8.25 | 0.004 | 0.068 | `OK` |
| `t1_mip_float_obj` | 3 | 3 | **970.6x** [672.4x-1233.7x] | 0.01 | 8.12 | 0.00 | 8.04 | 0.003 | 0.067 | `OK` |
| `t1_whiskas` | 6 | 5 | **574.6x** [400.1x-673.0x] | 0.01 | 7.01 | 0.01 | 6.92 | 0.006 | 0.090 | `OK` |
| `t1_furniture` | 2 | 3 | **309.4x** [85.3x-1163.3x] | 0.02 | 8.67 | 0.02 | 8.61 | 0.004 | 0.065 | `OK` |
| `t1_knapsack_12` | 12 | 3 | **105.4x** [50.8x-302.9x] | 0.11 | 10.18 | 0.11 | 10.08 | 0.008 | 0.104 | `OK` |
| `t1_infeasible_mip` | 2 | 1 | **2406.3x** [1931.4x-2807.7x] | 0.00 | 6.65 | 0.00 | 6.60 | 0.002 | 0.052 | `OK` |
| `t1_mad_g2_i4` | 26 | 34 | **148.2x** [77.6x-180.8x] | 0.07 | 11.04 | 0.04 | 10.79 | 0.023 | 0.237 | `OK` |
| `t1_mad_rand_g2_i4` | 26 | 34 | **57.4x** [36.9x-90.5x] | 0.58 | 35.24 | 0.54 | 34.98 | 0.038 | 0.245 | `OK` |
| `t2_mkp_30` | 30 | 6 | **10.6x** [5.3x-14.7x] | 2.49 | 29.98 | 2.47 | 29.78 | 0.020 | 0.189 | `OK` |
| `t2_mkp_50` | 50 | 8 | **5.0x** [2.7x-31.6x] | 5.65 | 17.99 | 5.60 | 17.70 | 0.040 | 0.278 | `OK` |
| `t2_cflp_36` | 36 | 11 | **52.0x** [22.8x-170.6x] | 0.23 | 10.52 | 0.21 | 10.33 | 0.019 | 0.189 | `OK` |
| `t2_cflp_49` | 49 | 13 | **32.4x** [19.5x-80.3x] | 0.39 | 11.35 | 0.36 | 11.13 | 0.033 | 0.228 | `OK` |
| `t2_gap_45` | 45 | 13 | **19.6x** [4.6x-70.9x] | 0.89 | 15.34 | 0.86 | 15.13 | 0.024 | 0.212 | `OK` |
| `t2_lotsizing_48` | 48 | 32 | **11.5x** [5.0x-28.8x] | 4.11 | 69.68 | 4.06 | 69.44 | 0.037 | 0.245 | `OK` |
| `t2_binpack_44` | 44 | 14 | **13.2x** [5.5x-23.8x] | 1.09 | 14.45 | 1.07 | 14.25 | 0.025 | 0.212 | `OK` |
| `t2_setcover_50` | 50 | 20 | **39.4x** [5.7x-87.8x] | 0.24 | 12.29 | 0.18 | 11.96 | 0.066 | 0.316 | `OK` |
| `t2_mad_g2_i8` | 34 | 38 | **59.1x** [49.4x-65.4x] | 0.18 | 10.28 | 0.14 | 9.98 | 0.035 | 0.303 | `OK` |
| `t2_mad_g3_i9` | 54 | 54 | **38.8x** [26.3x-60.8x] | 0.28 | 11.32 | 0.20 | 10.87 | 0.109 | 0.440 | `OK` |
| `t2_mad_g4_i12` | 84 | 72 | **33.1x** [31.6x-35.6x] | 0.39 | 12.96 | 0.31 | 12.32 | 0.079 | 0.637 | `OK` |
| `t2_mad_rand_g2_i8` | 34 | 38 | **9.3x** [3.4x-24.5x] | 3.22 | 49.10 | 3.18 | 48.77 | 0.046 | 0.312 | `OK` |
| `t2_mad_rand_g3_i9` | 54 | 54 | **6.9x** [1.4x-28.9x] | 18.58 | 168.66 | 18.42 | 168.22 | 0.067 | 0.454 | `OK` |
| `t3_mkp_200` | 200 | 8 | **4.3x** [3.2x-5.3x] | 23.90 | 118.62 | 23.81 | 117.99 | 0.085 | 0.636 | `OK` |
| `t3_cflp_300` | 300 | 34 | **31.9x** [8.0x-71.6x] | 7.28 | 252.51 | 7.18 | 251.53 | 0.135 | 0.962 | `OK` |
| `t3_lotsizing_504` | 504 | 336 | **2.4x** [1.4x-4.3x] | 83.23 | 161.77 | 83.01 | 159.77 | 0.228 | 1.967 | `OK` |
| `t3_sched_1000` | 1000 | 100 | **8.9x** [4.1x-15.0x] | 8.32 | 83.90 | 7.99 | 80.83 | 0.312 | 2.908 | `OK` |
| `t3_mad_g5_i20` | 145 | 95 | **29.7x** [23.4x-37.1x] | 0.60 | 19.35 | 0.47 | 18.16 | 0.140 | 1.166 | `OK` |
| `t3_mad_g6_i30` | 234 | 120 | **14.9x** [8.9x-17.8x] | 1.13 | 19.59 | 0.89 | 17.75 | 0.379 | 1.770 | `OK` |
| `t3_mad_g10_i100` | 1090 | 250 | **5.7x** [1.1x-15.1x] | 9.28 | 64.16 | 8.11 | 56.11 | 1.138 | 8.502 | `OK` |
| `t3_mad_g4_i1000` | 4036 | 1060 | **10.2x** [4.4x-23.9x] | 36.82 | 383.31 | 31.29 | 347.36 | 4.438 | 36.850 | `OK` |
<!-- END GENERATED:FULL_PIPELINE_TABLE -->

## 4. Scalar vs. `GOEXPERIMENT=simd` Build

Ratios are geometric means of per-trial `scalar / SIMD` solve times over the same instances, with 95% t-intervals on the log ratios. "Reachable" is a necessary condition only: the AVX2 `Dot64`/`Axpy64`/`Scale64` paths need a slice of length at least 32, which requires `n + m >= 32`.

<!-- BEGIN GENERATED:SIMD_SUMMARY -->
- **Negative controls** (`n + m < 32`, no AVX2 kernel can run): 3 of 8 have a 95% interval excluding 1. Observed shifts on these micro-models reflect binary code layout and run-to-run variance under `GOEXPERIMENT=simd`, not vector execution.
- **Instances where AVX2 can run**: 8 faster, 1 slower, 14 with no detectable effect, out of 23.
<!-- END GENERATED:SIMD_SUMMARY -->

<!-- BEGIN GENERATED:SIMD_EFFECT_TABLE -->
| Problem ID | `n + m` | AVX2 `Dot64`/`Axpy64` reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `t1_std_lp` | 6 | no (control) | identical source | 1.07x [0.94x-1.21x] | 0.004 | 0.004 | 11 |
| `t1_std_lp_max` | 6 | no (control) | identical source | 1.09x [0.98x-1.22x] | 0.004 | 0.003 | 11 |
| `t1_std_mip` | 6 | no (control) | identical source | 1.05x [0.97x-1.13x] | 0.005 | 0.005 | 11 |
| `t1_mip_float_obj` | 6 | no (control) | identical source | 0.99x [0.83x-1.17x] | 0.004 | 0.004 | 11 |
| `t1_whiskas` | 11 | no (control) | identical source | 0.94x [0.86x-1.02x] | 0.005 | 0.006 | 11 |
| `t1_furniture` | 5 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.94x [0.90x-0.99x] | 0.017 | 0.017 | 11 |
| `t1_knapsack_12` | 15 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.82x [0.79x-0.86x] | 0.107 | 0.136 | 11 |
| `t1_infeasible_mip` | 3 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.69x [0.65x-0.72x] | 0.000 | 0.000 | 11 |
| `t1_mad_g2_i4` | 60 | possible | SIMD slower | 0.65x [0.52x-0.81x] | 0.043 | 0.069 | 11 |
| `t1_mad_rand_g2_i4` | 60 | possible | SIMD faster | 1.14x [1.09x-1.19x] | 0.538 | 0.486 | 11 |
| `t2_mkp_30` | 36 | possible | no detectable effect | 0.99x [0.95x-1.02x] | 2.468 | 2.451 | 11 |
| `t2_mkp_50` | 58 | possible | SIMD faster | 1.04x [1.01x-1.08x] | 5.598 | 5.068 | 11 |
| `t2_cflp_36` | 47 | possible | no detectable effect | 1.08x [0.87x-1.34x] | 0.213 | 0.181 | 11 |
| `t2_cflp_49` | 62 | possible | no detectable effect | 0.98x [0.91x-1.05x] | 0.357 | 0.400 | 11 |
| `t2_gap_45` | 58 | possible | no detectable effect | 1.01x [0.98x-1.04x] | 0.864 | 0.868 | 11 |
| `t2_lotsizing_48` | 80 | possible | no detectable effect | 1.02x [1.00x-1.05x] | 4.059 | 4.135 | 11 |
| `t2_binpack_44` | 58 | possible | SIMD faster | 1.03x [1.02x-1.04x] | 1.071 | 1.028 | 11 |
| `t2_setcover_50` | 70 | possible | no detectable effect | 1.06x [0.94x-1.20x] | 0.178 | 0.177 | 11 |
| `t2_mad_g2_i8` | 72 | possible | SIMD faster | 1.05x [1.00x-1.10x] | 0.139 | 0.133 | 11 |
| `t2_mad_g3_i9` | 108 | possible | SIMD faster | 1.22x [1.07x-1.40x] | 0.198 | 0.151 | 11 |
| `t2_mad_g4_i12` | 156 | possible | SIMD faster | 1.05x [1.03x-1.07x] | 0.313 | 0.303 | 11 |
| `t2_mad_rand_g2_i8` | 72 | possible | no detectable effect | 1.01x [0.93x-1.09x] | 3.178 | 3.027 | 11 |
| `t2_mad_rand_g3_i9` | 108 | possible | no detectable effect | 1.01x [0.99x-1.02x] | 18.419 | 17.231 | 11 |
| `t3_mkp_200` | 208 | possible | SIMD faster | 1.04x [1.02x-1.05x] | 23.811 | 22.852 | 5 |
| `t3_cflp_300` | 334 | possible | no detectable effect | 1.00x [0.93x-1.08x] | 7.179 | 6.450 | 5 |
| `t3_lotsizing_504` | 840 | possible | no detectable effect | 1.01x [1.00x-1.02x] | 83.006 | 82.463 | 5 |
| `t3_sched_1000` | 1100 | possible | no detectable effect | 0.99x [0.85x-1.16x] | 7.986 | 8.465 | 5 |
| `t3_mad_g5_i20` | 240 | possible | no detectable effect | 0.90x [0.80x-1.01x] | 0.469 | 0.516 | 5 |
| `t3_mad_g6_i30` | 354 | possible | no detectable effect | 1.03x [0.91x-1.16x] | 0.886 | 0.902 | 5 |
| `t3_mad_g10_i100` | 1340 | possible | no detectable effect | 1.00x [0.94x-1.07x] | 8.107 | 8.586 | 5 |
| `t3_mad_g4_i1000` | 5096 | possible | SIMD faster | 1.08x [1.02x-1.15x] | 31.293 | 29.545 | 5 |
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
| `t1_whiskas` | **0.01** (1 / 0) | 0.01 (1 / 0) | 0.01 (1) | 0.00 (1) | 0.004 | 0.52 | 0.52 |
| `t1_furniture` | **0.02** (1 / 0) | 0.01 (1 / 0) | 0.02 (1) | 0.01 (1) | 0.003 | 1075.00 | 1075.00 |
| `t1_knapsack_12` | **0.11** (1 / 8) | 0.12 (2 / 8) | 0.18 (18) | 0.26 (35) | 0.008 | 513.24 | 578.65 |
| `t1_infeasible_mip` | **0.00** (0 / 0) | 0.00 (0 / 0) | 0.00 (0) | 0.00 (0) | 0.001 | 0.00 | 1.50 |
| `t1_mad_g2_i4` | **0.04** (1 / 0) | 0.05 (1 / 0) | 0.06 (1) | 0.60 (4) | 0.092 | 2400.00 | 2400.00 |
| `t1_mad_rand_g2_i4` | **0.54** (2 / 0) | 0.60 (12 / 0) | 0.59 (12) | 0.82 (109) | 0.116 | 4601.00 | 4257.00 |
| `t2_mkp_30` | **2.47** (5 / 9) | 3.34 (40 / 9) | 1.24 (51) | 1.10 (61) | 0.030 | 1917.24 | 1966.92 |
| `t2_mkp_50` | **5.60** (1 / 4) | 15.64 (2 / 4) | 6.04 (118) | 5.58 (111) | 0.047 | 2620.01 | 2648.37 |
| `t2_cflp_36` | **0.21** (1 / 2) | 0.24 (3 / 2) | 0.18 (7) | 0.19 (7) | 0.027 | 801.17 | 781.97 |
| `t2_cflp_49` | **0.36** (1 / 10) | 0.68 (4 / 10) | 0.36 (9) | 0.34 (9) | 0.039 | 909.02 | 827.30 |
| `t2_gap_45` | **0.86** (1 / 9) | 0.43 (1 / 9) | 1.84 (41) | 2.15 (60) | 0.029 | 195.18 | 178.04 |
| `t2_lotsizing_48` | **4.06** (2 / 37) | 7.62 (25 / 37) | 3.42 (162) | 3.80 (199) | 0.066 | 2245.81 | 2052.34 |
| `t2_binpack_44` | **1.07** (2 / 6) | 1.61 (5 / 6) | 9.63 (772) | 30.84 (1941) | 0.031 | 30.32 | 29.30 |
| `t2_setcover_50` | **0.18** (1 / 6) | 0.41 (2 / 6) | 0.72 (6) | 0.73 (6) | 0.036 | 58.10 | 56.84 |
| `t2_mad_g2_i8` | **0.14** (1 / 0) | 0.91 (8 / 0) | 0.82 (8) | 0.79 (9) | 0.109 | 2400.00 | 2400.00 |
| `t2_mad_g3_i9` | **0.20** (1 / 0) | 0.14 (2 / 0) | 0.13 (2) | 3.31 (13) | 0.273 | 4800.00 | 4800.00 |
| `t2_mad_g4_i12` | **0.31** (1 / 0) | 3.95 (22 / 0) | 3.44 (22) | 5.71 (23) | 0.379 | 8000.00 | 8000.00 |
| `t2_mad_rand_g2_i8` | **3.18** (43 / 0) | 3.20 (112 / 0) | 3.14 (112) | 4.04 (45) | 0.165 | 5975.00 | 5894.00 |
| `t2_mad_rand_g3_i9` | **18.42** (196 / 0) | 33.73 (188 / 0) | 33.22 (188) | 86.56 (682) | 0.288 | 7720.00 | 6060.00 |
| `t3_mkp_200` | **23.81** (250 / 14) | 112.23 (1135 / 16) | 232.13 (5000, `NodeLimit`) | 214.78 (5000, `NodeLimit`) | 0.136 | 12906.80 | 12955.46 |
| `t3_cflp_300` | **7.18** (1 / 28) | 19.77 (54 / 34) | 9.60 (116) | 10.51 (118) | 0.177 | 2187.30 | 2081.53 |
| `t3_lotsizing_504` | **83.01** (2 / 206) | 121.27 (376 / 206) | 250.08 (2749, `TimeLimit`) | 250.02 (2849, `TimeLimit`) | 0.766 | 13120.44 | 10518.99 |
| `t3_sched_1000` | **7.99** (31 / 55) | 28.65 (87 / 53) | 250.12 (1675, `TimeLimit`) | 250.07 (1684, `TimeLimit`) | 0.251 | 46818.28 | 46971.09 |
| `t3_mad_g5_i20` | **0.47** (1 / 0) | 3.38 (17 / 0) | 2.86 (17) | 0.53 (1) | 0.666 | 12000.00 | 12000.00 |
| `t3_mad_g6_i30` | **0.89** (1 / 0) | 9.09 (58 / 0) | 8.51 (58) | 14.32 (74) | 1.648 | 16800.00 | 16800.00 |
| `t3_mad_g10_i100` | **8.11** (2 / 0) | 22.99 (25 / 0) | 22.17 (25) | 250.29 (153, `TimeLimit`) | 2.763 | 88000.00 | 88000.00 |
| `t3_mad_g4_i1000` | **31.29** (1 / 0) | 33.04 (2 / 0) | 31.57 (2) | 250.37 (9, `TimeLimit`) | 58.191 | 208000.00 | 208000.00 |
<!-- END GENERATED:FULL_CHECKPOINT_TABLE -->

## 6. Linear Sum Assignment (`goblin/assign` vs. `scipy.optimize.linear_sum_assignment`)

The 22-family synthetic Linear Sum Assignment corpus (`testdata/assign_corpus/manifest.json`; 11 randomized trials per family for Tiers 1-2 and 5 for Tier 3, 200 instances in total) compares pure-Go `assign.LinearSumFlat` against SciPy's C++ `rectangular_lsap` extension in warm state on bit-identical `float64` cost matrices, timing `linear_sum_assignment` without post-solve NumPy array gather overhead.

### 6.1 Aggregate LSAP Tier Summary

<!-- BEGIN GENERATED:ASSIGN_TIER_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `SciPy Solve / goblin` GeoMean [Clustered 95% CI] | Pooled Trial `SciPy Solve / goblin` | Equal-Family `SciPy Total / goblin` | `goblin` Solve Trial (Med) Sum (ms) | SciPy Solve Trial (Med) Sum (ms) | Per-Instance `SciPy Solve / goblin` Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Micro/Small (`N <= 32`) | 6 (66) | **1.54x** [1.19x-2.00x] | 1.54x | 4.71x | 0.210 (0.0194) | 0.319 (0.0287) | 1.56x [1.01x-3.02x] |
| Tier 2: Medium / Target p90 (`64 <= N <= 256`) | 9 (99) | **2.95x** [1.85x-4.69x] | 2.95x | 2.99x | 9.262 (0.814) | 32.943 (2.980) | 2.57x [1.11x-15.90x] |
| Tier 3: Large Tail (`500 <= N <= 2000`) | 7 (35) | **2.80x** [1.81x-4.33x] | 2.80x | 3.68x | 234.201 (45.504) | 972.086 (190.348) | 2.51x [1.46x-6.08x] |
| Square families ($m = n$) | 16 (146) | **2.74x** [2.02x-3.72x] | 2.69x | 3.88x | 238.715 (45.485) | 994.330 (191.349) | 2.26x [1.10x-15.90x] |
| Rectangular families ($m \neq n$, wide and tall) | 6 (54) | **1.76x** [1.26x-2.45x] | 1.65x | 2.99x | 4.958 (0.853) | 11.017 (2.008) | 1.88x [1.01x-2.69x] |
| Degenerate / structured (ties, rank-1, geometric, sparse) | 7 (65) | **2.29x** [1.15x-4.54x] | 2.43x | 2.88x | 36.672 (6.499) | 65.592 (11.060) | 1.80x [1.10x-15.90x] |
| **All 22 synthetic LSAP families** | 22 (200) | **2.43x** [1.91x-3.10x] | 2.36x | 3.61x | 243.673 (46.338) | 1005.347 (193.357) | 2.08x [1.01x-15.90x] |
<!-- END GENERATED:ASSIGN_TIER_SUMMARY_TABLE -->

### 6.2 Full 22-Family LSAP Pipeline Comparison

<!-- BEGIN GENERATED:ASSIGN_PIPELINE_TABLE -->
| Problem ID | Shape ($m \times n$) | Family | Paired `SciPy Solve / goblin` | GoSolve Med (ms) | SciPySolve Med (ms) | GoTotal Med (ms) | SciPyTotal Med (ms) | Go Solve Mean $\pm$ SD (ms) | SciPy Solve Mean $\pm$ SD (ms) | Trial 0 Obj | Parity |
| :--- | :---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `a1_canon_4x4` | $4 \times 4$ | `canonical` | **2.21x** | 0.0004 | 0.0009 | 0.0005 | 0.0119 | $0.0004 \pm 0.0001$ | $0.0010 \pm 0.0002$ | 275.00 | `OK` |
| `a1_unif_10x10` | $10 \times 10$ | `uniform` | **1.46x** | 0.0016 | 0.0023 | 0.0018 | 0.0103 | $0.0016 \pm 0.0004$ | $0.0023 \pm 0.0004$ | 18107.93 | `OK` |
| `a1_ties_20x20` | $20 \times 20$ | `integer_ties` | **1.73x** | 0.0036 | 0.0062 | 0.0045 | 0.0151 | $0.0034 \pm 0.0007$ | $0.0060 \pm 0.0016$ | 4.00 | `OK` |
| `a1_wide_16x32` | $16 \times 32$ | `wide` | **1.17x** | 0.0036 | 0.0040 | 0.0049 | 0.0142 | $0.0034 \pm 0.0007$ | $0.0039 \pm 0.0008$ | 5044.66 | `OK` |
| `a1_tall_32x16` | $32 \times 16$ | `tall` | **1.19x** | 0.0037 | 0.0044 | 0.0054 | 0.0150 | $0.0037 \pm 0.0008$ | $0.0044 \pm 0.0008$ | 2840.65 | `OK` |
| `a1_sparse_24x24` | $24 \times 24$ | `sparse` | **1.73x** | 0.0066 | 0.0109 | 0.0115 | 0.0316 | $0.0065 \pm 0.0016$ | $0.0113 \pm 0.0031$ | 2261.00 | `OK` |
| `a2_unif_64x64` | $64 \times 64$ | `uniform` | **2.58x** | 0.0283 | 0.0693 | 0.0343 | 0.0942 | $0.0272 \pm 0.0078$ | $0.0682 \pm 0.0108$ | 16825.55 | `OK` |
| `a2_unif_100x100` | $100 \times 100$ | `uniform` | **3.10x** | 0.0540 | 0.176 | 0.0706 | 0.227 | $0.0581 \pm 0.0136$ | $0.178 \pm 0.0268$ | 15794.03 | `OK` |
| `a2_ties_100x100` | $100 \times 100$ | `integer_ties` | **2.06x** | 0.0482 | 0.0938 | 0.0724 | 0.141 | $0.0468 \pm 0.0053$ | $0.0970 \pm 0.0144$ | 1.00 | `OK` |
| `a2_geom_100x100` | $100 \times 100$ | `geometric` | **1.61x** | 0.139 | 0.220 | 0.151 | 0.265 | $0.149 \pm 0.0464$ | $0.234 \pm 0.0456$ | 610058.93 | `OK` |
| `a2_rank1_100x100` | $100 \times 100$ | `rank1` | **12.14x** | 0.0587 | 0.700 | 0.0806 | 0.784 | $0.0587 \pm 0.0105$ | $0.702 \pm 0.0259$ | 20173201.47 | `OK` |
| `a2_wide_80x200` | $80 \times 200$ | `wide` | **2.01x** | 0.0352 | 0.0707 | 0.0700 | 0.146 | $0.0366 \pm 0.0085$ | $0.0725 \pm 0.0084$ | 3410.92 | `OK` |
| `a2_tall_200x80` | $200 \times 80$ | `tall` | **1.96x** | 0.0399 | 0.0812 | 0.0653 | 0.157 | $0.0420 \pm 0.0089$ | $0.0812 \pm 0.0076$ | 4329.48 | `OK` |
| `a2_max_128x128` | $128 \times 128$ | `maximize` | **3.52x** | 0.0801 | 0.289 | 0.104 | 0.369 | $0.0818 \pm 0.0071$ | $0.289 \pm 0.0342$ | 1233885.41 | `OK` |
| `a2_unif_256x256` | $256 \times 256$ | `uniform` | **3.74x** | 0.331 | 1.281 | 0.445 | 1.685 | $0.342 \pm 0.0516$ | $1.273 \pm 0.123$ | 14858.73 | `OK` |
| `a3_unif_500x500` | $500 \times 500$ | `uniform` | **4.09x** | 1.296 | 5.304 | 1.680 | 8.025 | $1.322 \pm 0.180$ | $5.378 \pm 0.387$ | 16720.22 | `OK` |
| `a3_ties_500x500` | $500 \times 500$ | `integer_ties` | **1.69x** | 0.895 | 1.512 | 1.481 | 4.265 | $0.897 \pm 0.0509$ | $1.516 \pm 0.0332$ | 0.00 | `OK` |
| `a3_geom_500x500` | $500 \times 500$ | `geometric` | **1.62x** | 5.348 | 8.517 | 5.964 | 10.561 | $5.857 \pm 2.165$ | $9.292 \pm 2.697$ | 1396753.69 | `OK` |
| `a3_wide_250x1000` | $250 \times 1000$ | `wide` | **2.30x** | 0.352 | 0.851 | 0.751 | 3.970 | $0.382 \pm 0.0875$ | $0.864 \pm 0.0488$ | 2515.07 | `OK` |
| `a3_tall_1000x250` | $1000 \times 250$ | `tall` | **2.33x** | 0.418 | 0.997 | 0.818 | 3.930 | $0.421 \pm 0.0194$ | $0.983 \pm 0.0306$ | 2394.37 | `OK` |
| `a3_unif_1000x1000` | $1000 \times 1000$ | `uniform` | **4.89x** | 5.967 | 28.210 | 7.496 | 38.084 | $5.925 \pm 0.415$ | $29.008 \pm 2.326$ | 16203.23 | `OK` |
| `a3_unif_2000x2000` | $2000 \times 2000$ | `uniform` | **4.62x** | 31.227 | 144.957 | 40.704 | 205.066 | $32.037 \pm 3.818$ | $147.376 \pm 10.724$ | 16450.52 | `OK` |
<!-- END GENERATED:ASSIGN_PIPELINE_TABLE -->

### 6.3 LSAP Scalar vs. `GOEXPERIMENT=simd` (`AllAbsLE64`, `MinReducedSkip64`, `InitReducedRow64`, and `Min2ReducedRow64`)

<!-- BEGIN GENERATED:ASSIGN_SIMD_SUMMARY -->
- **Negative controls** (`max(rows, cols) < 32` with no `>= 8x8` tall transpose and either fused square `Minimize` non-sparse path or `rows * cols < 32`, so no AVX2 kernel runs): 1 of 3 have a 95% interval excluding 1.
- **Instances where AVX2 kernels run** (`max(rows, cols) >= 32`, tall `rows > cols` with `>= 8x8`, or fallback `AllAbsLE64`/`ValidateAndNegate64` at `rows * cols >= 32`): 16 faster, 0 slower, 3 with no detectable effect, out of 19.
<!-- END GENERATED:ASSIGN_SIMD_SUMMARY -->

<!-- BEGIN GENERATED:ASSIGN_SIMD_TABLE -->
| Problem ID | Shape ($m \times n$) | `max(m, n)` | AVX2 kernels reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | :---: | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `a1_canon_4x4` | $4 \times 4$ | 4 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.85x [0.78x-0.92x] | 0.0004 | 0.0005 | 11 |
| `a1_unif_10x10` | $10 \times 10$ | 10 | no (control) | identical source | 1.01x [0.99x-1.03x] | 0.0016 | 0.0016 | 11 |
| `a1_ties_20x20` | $20 \times 20$ | 20 | no (control) | identical source | 0.91x [0.79x-1.05x] | 0.0036 | 0.0037 | 11 |
| `a1_wide_16x32` | $16 \times 32$ | 32 | possible | no detectable effect | 0.89x [0.65x-1.22x] | 0.0036 | 0.0033 | 11 |
| `a1_tall_32x16` | $32 \times 16$ | 32 | possible | SIMD faster | 1.10x [1.04x-1.17x] | 0.0037 | 0.0033 | 11 |
| `a1_sparse_24x24` | $24 \times 24$ | 24 | possible | no detectable effect | 0.94x [0.86x-1.02x] | 0.0066 | 0.0065 | 11 |
| `a2_unif_64x64` | $64 \times 64$ | 64 | possible | SIMD faster | 1.26x [1.16x-1.36x] | 0.0283 | 0.0233 | 11 |
| `a2_unif_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.36x [1.24x-1.48x] | 0.0540 | 0.0437 | 11 |
| `a2_ties_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.46x [1.14x-1.87x] | 0.0482 | 0.0321 | 11 |
| `a2_geom_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.65x [1.55x-1.75x] | 0.139 | 0.0869 | 11 |
| `a2_rank1_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.17x [1.11x-1.22x] | 0.0587 | 0.0499 | 11 |
| `a2_wide_80x200` | $80 \times 200$ | 200 | possible | no detectable effect | 1.05x [0.82x-1.35x] | 0.0352 | 0.0320 | 11 |
| `a2_tall_200x80` | $200 \times 80$ | 200 | possible | SIMD faster | 1.26x [1.20x-1.33x] | 0.0399 | 0.0316 | 11 |
| `a2_max_128x128` | $128 \times 128$ | 128 | possible | SIMD faster | 1.37x [1.31x-1.43x] | 0.0801 | 0.0579 | 11 |
| `a2_unif_256x256` | $256 \times 256$ | 256 | possible | SIMD faster | 1.55x [1.51x-1.58x] | 0.331 | 0.223 | 11 |
| `a3_unif_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 1.64x [1.58x-1.70x] | 1.296 | 0.817 | 5 |
| `a3_ties_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.13x [1.78x-2.55x] | 0.895 | 0.418 | 5 |
| `a3_geom_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.60x [2.52x-2.68x] | 5.348 | 1.993 | 5 |
| `a3_wide_250x1000` | $250 \times 1000$ | 1000 | possible | SIMD faster | 2.03x [1.64x-2.52x] | 0.352 | 0.185 | 5 |
| `a3_tall_1000x250` | $1000 \times 250$ | 1000 | possible | SIMD faster | 1.49x [1.39x-1.60x] | 0.418 | 0.281 | 5 |
| `a3_unif_1000x1000` | $1000 \times 1000$ | 1000 | possible | SIMD faster | 1.52x [1.40x-1.65x] | 5.967 | 3.818 | 5 |
| `a3_unif_2000x2000` | $2000 \times 2000$ | 2000 | possible | SIMD faster | 1.33x [1.27x-1.40x] | 31.227 | 24.455 | 5 |
<!-- END GENERATED:ASSIGN_SIMD_TABLE -->

## 7. Production Binary Footprint and Linker Dead-Code Elimination

Standalone `CGO_ENABLED=0` binaries compiled across the four canonical `goblin/assign` and `goblin` build profiles (`bench/results/goblin_binary_size.json`), verifying that unreferenced `WithCertified`, `WithVIPRTrace`, `encoding/json`, and (in `goblin/assign`) `math/big` symbols are eliminated by the Go linker:

<!-- BEGIN GENERATED:BINARY_SIZE_TABLE -->
| Profile | Default Raw / Stripped (KiB) | `GOEXPERIMENT=simd` Raw / Stripped (KiB) | Stripped Delta vs. Default | `goblin` Text (KiB) | `math/big` Syms | `encoding/json` Syms | `VIPR` Syms | `Certif` Syms |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `assign` default (`LinearSum` + `SolveInto`) | 2822.8 / **1768.2** | 2858.1 / **1832.2** | baseline | 118.7 | `0` | `0` | `0` | `0` |
| `assign` certified (`+ assign.WithCertified(true)`) | 2942.9 / **1844.2** | 2980.7 / **1916.2** | +76.0 KiB (+4.3%) | 177.2 | `0` | `0` | `0` | `17` |
| `goblin` default (`Model.Solve`, `DefaultOptions`) | 5914.3 / **3784.2** | 5809.7 / **3804.2** | baseline | 1172.1 | `130` | `0` | `0` | `0` |
| `goblin` certified + VIPR (`+ WithCertified + WithVIPRTrace`) | 7435.9 / **4808.2** | 7299.0 / **4828.2** | +1024.0 KiB (+27.1%) | 1779.3 | `159` | `0` | `227` | `21` |
<!-- END GENERATED:BINARY_SIZE_TABLE -->

## 8. Combinatorial Group-Item Allocation (Automatic `Model.Solve` Dispatch vs. Pure Branch-and-Cut)

The 13-family combinatorial MAD corpus (`testdata/mad_corpus/manifest.json`; 131 randomized trials across the `pmad_base_g10_i2` base instance with exact Trial-0 optimum `24137`, 8 PMAD families across $G \in \{6, 10, 20\}$, $I \in \{4..12\}$, and $\lambda \in \{0.25, 1.0\}$, plus 4 random-weight controls) evaluates default `Model.Solve` (automatic algebraic MAD detection routed to `internal/mad`, alongside internal `StrategyDP` and `StrategyBruteForce` breakdowns when DFS states are at most `250,000`) against 250 ms-capped pure Branch-and-Cut (`WithCombinatorialSearch(false)` on `BackendGo`, in-process `BackendCBC`, and Python `PuLP + CBC` subprocess execution) with `1e-9` combinatorial parity and `[BestBound, Incumbent]` containment.

### 8.1 Aggregate Combinatorial MAD Summary

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Auto Trial (Med) Sum (ms) | DP Trial (Med) Sum (ms) | DFS Trial (Med) Sum (ms) | MILP Go Trial (Med) Sum (ms) [Opt] | In-Process CBC Trial (Med) Sum (ms) [Opt] | Python PuLP+CBC Trial (Med) Sum (ms) [Opt] | Equal-Family `MILP Go / Auto` [95% CI] | Equal-Family `CBC / Auto` [95% CI] | Equal-Family `Python / Auto` [95% CI] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| PMAD base (`G = 10, I = 2`) | 1 (11) | 0.416 (0.0340) | 0.118 (0.0097) | 1.130 (0.0951) | 919.6 (18.5) [8/11] | 828.0 (71.8) [11/11] | 1652.1 (190.3) [11/11] | **803.9x** | **1799.5x** | **3328.6x** |
| PMAD small & medium (`I <= 10`) | 6 (66) | 101.516 (9.140) | 99.208 (9.046) | 401.153 (36.207) [2/6] | 15699.5 (1500.8) [9/66] | 12866.3 (1173.4) [27/66] | 16087.1 (1460.1) [23/66] | **419.9x** [75.9x-2322.7x] | **306.9x** [80.4x-1172.1x] | **426.0x** [87.3x-2078.6x] |
| PMAD large (`I = 12`) | 2 (10) | 313.453 (62.570) | 310.680 (61.983) | skip (>250k) | 2502.3 (500.4) [0/10] | 2550.6 (511.0) [0/10] | 2759.3 (552.3) [0/10] | **8.5x** [0.1x-803.5x] | **8.7x** [0.1x-704.8x] | **9.4x** [0.2x-584.3x] |
| Random-weight MAD controls (`I <= 12`) | 4 (44) | 5.143 (0.464) | 4.305 (0.392) | 298.245 (27.020) | 2230.2 (263.9) [39/44] | 3928.5 (375.9) [35/44] | 5082.8 (513.3) [34/44] | **117.7x** [20.4x-680.0x] | **580.8x** [262.1x-1286.7x] | **1126.1x** [515.6x-2459.0x] |
| **All 13 combinatorial MAD families** | 13 (131) | 420.528 (72.208) | 414.312 (71.431) | 700.527 (63.322) [7/13] | 21351.6 (2283.6) [56/131] | 20173.4 (2132.1) [73/131] | 25581.3 (2716.0) [68/131] | **163.8x** [52.2x-514.1x] | **247.2x** [83.5x-732.1x] | **374.1x** [110.0x-1272.7x] |
<!-- END GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->

### 8.2 Full 13-Family Combinatorial MAD Pipeline Comparison

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
| Problem ID | $G \times I \times T$ | $\lambda$ | Auto Strategy | Auto Med (ms) | DP Med (ms) | DFS Med (ms) | MILP Go 250 ms | In-Process CBC 250 ms | Python PuLP+CBC 250 ms | Trial 0 Obj | Parity |
| :--- | :---: | ---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `pmad_base_g10_i2` | $10 \times 2 \times 6$ | 1.00 | `DP` | 0.0340 | 0.0097 | 0.0951 | 18.46 (8/11 opt) | 71.81 (`Optimal`) | 190.26 (`Optimal`) | 24137.0 | `OK` |
| `pmad_g6_i6_lam025` | $6 \times 6 \times 6$ | 0.25 | `DP` | 0.113 | 0.0879 | 27.046 | 250.04 (5/11 opt) | 103.03 (`Optimal`) | 178.56 (`Optimal`) | 13259.5 | `OK` |
| `pmad_g6_i10_lam10` | $6 \times 10 \times 6$ | 1.00 | `DP` | 2.867 | 2.962 | skip (>250k) | 250.07 (`TimeLimit`) | 252.00 (1/11 opt) | 275.03 (`TimeLimit`) | 14018.0 | `OK` |
| `pmad_g6_i12_lam025` | $6 \times 12 \times 6$ | 0.25 | `DP` | 20.638 | 20.243 | skip (>250k) | 250.16 (`TimeLimit`) | 252.02 (`TimeLimit`) | 267.41 (`TimeLimit`) | 9787.0 | `OK` |
| `pmad_g10_i4_lam025` | $10 \times 4 \times 6$ | 0.25 | `DP` | 0.0676 | 0.0350 | 9.161 | 250.04 (4/11 opt) | 58.25 (`Optimal`) | 152.48 (`Optimal`) | 23954.0 | `OK` |
| `pmad_g10_i8_lam10` | $10 \times 8 \times 6$ | 1.00 | `DP` | 0.806 | 0.757 | skip (>250k) | 250.18 (`TimeLimit`) | 253.35 (3/11 opt) | 282.65 (`TimeLimit`) | 21928.0 | `OK` |
| `pmad_g10_i10_lam025` | $10 \times 10 \times 6$ | 0.25 | `DP` | 4.983 | 4.944 | skip (>250k) | 250.25 (`TimeLimit`) | 252.56 (1/11 opt) | 284.64 (1/11 opt) | 22570.0 | `OK` |
| `pmad_g20_i6_lam10` | $20 \times 6 \times 6$ | 1.00 | `DP` | 0.304 | 0.260 | skip (>250k) | 250.19 (`TimeLimit`) | 254.21 (`TimeLimit`) | 286.76 (`TimeLimit`) | 43530.0 | `OK` |
| `pmad_g20_i12_lam10` | $20 \times 12 \times 6$ | 1.00 | `DP` | 41.932 | 41.740 | skip (>250k) | 250.24 (`TimeLimit`) | 259.01 (`TimeLimit`) | 284.86 (`TimeLimit`) | 38256.0 | `OK` |
| `mad_comb_rand_g2_i4` | $2 \times 4 \times 6$ | 0.00 | `BruteForce` | 0.0181 | 0.0039 | 0.0022 | 0.53 (`Optimal`) | 10.83 (`Optimal`) | 35.49 (`Optimal`) | 4601.0 | `OK` |
| `mad_comb_rand_g2_i8` | $2 \times 8 \times 6$ | 0.00 | `BruteForce` | 0.0396 | 0.0318 | 0.0188 | 3.12 (`Optimal`) | 12.68 (`Optimal`) | 46.55 (`Optimal`) | 5975.0 | `OK` |
| `mad_comb_rand_g3_i9` | $3 \times 9 \times 6$ | 0.00 | `DP` | 0.0667 | 0.0439 | 0.254 | 17.50 (`Optimal`) | 101.00 (`Optimal`) | 167.43 (`Optimal`) | 7720.0 | `OK` |
| `mad_comb_rand_g4_i12` | $4 \times 12 \times 6$ | 0.00 | `DP` | 0.340 | 0.312 | 26.745 | 242.77 (6/11 opt) | 251.40 (2/11 opt) | 263.86 (1/11 opt) | 7905.0 | `OK` |
<!-- END GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
