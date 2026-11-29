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
- **Unified telemetry source**: fingerprint `7e44955e5d9543e9` (working tree on top of commit `6abae6d62ea85e9d5c495454973cba25639b4219`), Go toolchains default `go1.27.3-X:nodwarf5` and SIMD `go1.27.3-X:simd`, Linux kernel `6.18.64-gentoo-r1-x86_64`; the documentation gate rejects any telemetry file whose commit, fingerprint, toolchain SIMD mode, or kernel differs.
- **CPU affinity**: goblin `2`; Python + CBC `2`; Python + SciPy `2`.
- **Python MILP reference**: PuLP `4.2.0`, `CBC devel (git:c1c171ec)` (`cbc`, SHA-256 `0be2af228dd0056d`, `ratioGap=1e-6`, `allowableGap=1e-6`).
- **Python LSAP reference**: SciPy `1.18.1` (`scipy.optimize.linear_sum_assignment`, C++ `rectangular_lsap`), NumPy `2.5.4`.
- **CBC subprocess spawn floor**: 7.52 ms median on a 1-variable MILP and 6.80 ms median on a 1-variable LP (measured separately for provenance; summary tables report unadjusted wall times and paired ratios without floor subtraction).
- **goblin `WithCBC()` backend**: COIN-OR CBC/CLP `devel` (commit `c1c171ec`, vendored in `third_party/Cbc` and built with `-O3 -DNDEBUG`), linked in-process through `cgo` when built with `-tags cbc` (`gb.WithCBC()`). Both Python `PuLP + CBC` and in-process `BackendCBC` run the same `c1c171ec` solver stack at matching `1e-6` relative and absolute MIP gap tolerances; untouched default settings map `MaxCutPasses` to `passC = 30` and `MaxNodes` to unlimited on `BackendCBC`, while honoring explicit `WithMaxNodes` and `WithMaxCutPasses` overrides.
<!-- END GENERATED:PROVENANCE -->

## 2. Aggregate Workload Tier Summary

Tier 1 micro-models are dominated by Python subprocess spawn overhead, and the planted-gap MAD family is constructed so that root heuristics close the gap without branching; the bold row isolates solver-dominated Tier 2 and Tier 3 non-planted MILPs across paired trial instances.

<!-- BEGIN GENERATED:TIER_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `Py / Go` GeoMean [Clustered 95% CI] | Pooled Trial `Py / Go` | Equal-Family `Go / CBC` | `Go` Trial (Med) Sum (ms) | `CBC` Trial (Med) Sum (ms) | `Py` Trial (Med) Sum (ms) | Per-Instance `Py / Go` Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Canonical micro-models (`N <= 26`, spawn-dominated) | 10 (110) | **425.56x** [188.43x-961.09x] | 425.56x | 0.05x | 8.9 (0.8) | 152.7 (14.4) | 1177.1 (110.4) | 606.39x [40.92x-2935.87x] |
| Tier 2: Target p90 MILPs (`30 <= N <= 84`) | 13 (143) | **20.25x** [12.08x-33.95x] | 20.25x | 0.18x | 556.1 (36.1) | 1715.0 (153.3) | 4504.9 (435.6) | 24.61x [1.35x-170.12x] |
| Tier 3: Large tail MILPs (`145 <= N <= 4036`) | 8 (40) | **9.57x** [4.54x-20.14x] | 9.57x | 0.27x | 900.5 (169.2) | 2542.0 (514.0) | 6356.7 (1095.9) | 9.64x [1.05x-71.82x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **12.66x** [7.41x-21.65x] | 14.00x | 0.22x | 1130.2 (157.5) | 2913.3 (381.6) | 6980.6 (1009.2) | 13.19x [1.35x-170.12x] |
| Tier 3 non-MAD MILPs | 4 (20) | **7.35x** [1.25x-43.35x] | 7.35x | 0.30x | 582.9 (122.2) | 1257.6 (233.2) | 2865.6 (609.0) | 5.27x [1.43x-71.82x] |
| Planted-gap MAD family (zero root LP gap by design) | 8 (64) | **27.71x** [11.68x-65.73x] | 37.40x | 0.17x | 327.3 (47.9) | 1356.3 (286.8) | 4002.5 (533.4) | 37.20x [1.05x-184.26x] |
| Random-weight MAD (negative controls) | 3 (33) | **16.15x** [0.78x-333.53x] | 16.15x | 0.19x | 327.1 (21.7) | 962.1 (96.5) | 2295.6 (254.0) | 15.62x [1.35x-109.61x] |
| All non-planted families (Tiers 1-3) | 23 (229) | **52.58x** [21.51x-128.55x] | 64.62x | 0.12x | 1138.2 (158.2) | 3053.3 (394.8) | 8036.3 (1108.6) | 45.05x [1.35x-2935.87x] |
| All 31 synthetic corpus families | 31 (293) | **44.57x** [22.52x-88.21x] | 57.35x | 0.13x | 1465.5 (206.1) | 4409.7 (681.6) | 12038.7 (1642.0) | 41.58x [1.05x-2935.87x] |
<!-- END GENERATED:TIER_SUMMARY_TABLE -->

### 2.1 Pure-Go vs. In-Process C++ CBC Aggregate Summary

Comparing `BackendGo` directly against in-process `BackendCBC` removes Python MPS formatting and subprocess spawn overhead across the same five workload subsets:

<!-- BEGIN GENERATED:CBC_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `BackendCBC / BackendGo` Total [Clustered 95% CI] | Equal-Family `BackendCBC / BackendGo` Solve [Clustered 95% CI] | `BackendGo` Trial (Med) Sum (ms) | `BackendCBC` Trial (Med) Sum (ms) | Per-Instance `CBC / Go` Total Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Micro-models (`N <= 26`) | 10 (110) | **21.66x** [8.56x-54.76x] | **41.76x** [13.00x-134.16x] | 8.9 (0.8) | 152.7 (14.4) | 16.73x [2.79x-139.52x] |
| Tier 2: Medium MILPs (`30 <= N <= 84`) | 13 (143) | **5.53x** [4.06x-7.53x] | **6.19x** [4.29x-8.93x] | 556.1 (36.1) | 1715.0 (153.3) | 5.79x [0.55x-45.11x] |
| Tier 3: Large MILPs (`145 <= N <= 4036`) | 8 (40) | **3.68x** [2.08x-6.51x] | **4.02x** [2.17x-7.45x] | 900.5 (169.2) | 2542.0 (514.0) | 3.60x [0.38x-13.84x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **4.59x** [3.12x-6.74x] | **4.84x** [3.17x-7.37x] | 1130.2 (157.5) | 2913.3 (381.6) | 5.10x [0.55x-45.11x] |
| All 31 synthetic families | 31 (293) | **7.73x** [5.11x-11.68x] | **10.25x** [6.04x-17.39x] | 1465.5 (206.1) | 4409.7 (681.6) | 6.98x [0.38x-139.52x] |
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
| `t1_std_lp` | 3 | 3 | **667.2x** [445.6x-922.4x] | 0.01 | 7.10 | 0.00 | 7.03 | 0.006 | 0.067 | `OK` |
| `t1_std_lp_max` | 3 | 3 | **715.8x** [551.4x-1093.4x] | 0.01 | 7.15 | 0.00 | 7.09 | 0.005 | 0.066 | `OK` |
| `t1_std_mip` | 3 | 3 | **748.0x** [516.0x-1190.7x] | 0.01 | 8.30 | 0.01 | 8.24 | 0.005 | 0.070 | `OK` |
| `t1_mip_float_obj` | 3 | 3 | **1071.5x** [936.4x-1213.8x] | 0.01 | 8.41 | 0.00 | 8.35 | 0.003 | 0.068 | `OK` |
| `t1_whiskas` | 6 | 5 | **615.0x** [455.7x-754.4x] | 0.01 | 7.49 | 0.01 | 7.40 | 0.006 | 0.099 | `OK` |
| `t1_furniture` | 2 | 3 | **318.7x** [97.1x-1244.2x] | 0.02 | 8.75 | 0.02 | 8.69 | 0.003 | 0.067 | `OK` |
| `t1_knapsack_12` | 12 | 3 | **110.8x** [54.1x-320.5x] | 0.11 | 10.28 | 0.10 | 10.15 | 0.008 | 0.106 | `OK` |
| `t1_infeasible_mip` | 2 | 1 | **2572.2x** [2030.3x-2935.9x] | 0.00 | 6.88 | 0.00 | 6.82 | 0.002 | 0.057 | `OK` |
| `t1_mad_g2_i4` | 26 | 34 | **140.1x** [70.6x-184.3x] | 0.07 | 11.10 | 0.05 | 10.85 | 0.028 | 0.245 | `OK` |
| `t1_mad_rand_g2_i4` | 26 | 34 | **65.0x** [40.9x-109.6x] | 0.49 | 34.96 | 0.47 | 34.72 | 0.028 | 0.243 | `OK` |
| `t2_mkp_30` | 30 | 6 | **9.9x** [5.3x-14.8x] | 2.50 | 28.76 | 2.47 | 28.57 | 0.021 | 0.182 | `OK` |
| `t2_mkp_50` | 50 | 8 | **5.2x** [2.6x-31.3x] | 5.20 | 17.85 | 5.16 | 17.58 | 0.033 | 0.270 | `OK` |
| `t2_cflp_36` | 36 | 11 | **58.2x** [23.8x-170.1x] | 0.17 | 10.46 | 0.15 | 10.25 | 0.018 | 0.189 | `OK` |
| `t2_cflp_49` | 49 | 13 | **31.6x** [18.7x-81.2x] | 0.40 | 11.51 | 0.37 | 11.27 | 0.032 | 0.225 | `OK` |
| `t2_gap_45` | 45 | 13 | **20.7x** [4.6x-72.9x] | 0.89 | 15.49 | 0.87 | 15.28 | 0.022 | 0.211 | `OK` |
| `t2_lotsizing_48` | 48 | 32 | **11.9x** [5.1x-33.1x] | 3.65 | 70.00 | 3.62 | 69.75 | 0.029 | 0.251 | `OK` |
| `t2_binpack_44` | 44 | 14 | **14.0x** [5.6x-26.7x] | 1.06 | 14.70 | 1.03 | 14.49 | 0.024 | 0.212 | `OK` |
| `t2_setcover_50` | 50 | 20 | **44.0x** [6.8x-99.7x] | 0.23 | 12.39 | 0.17 | 12.07 | 0.061 | 0.332 | `OK` |
| `t2_mad_g2_i8` | 34 | 38 | **64.0x** [56.7x-68.5x] | 0.16 | 10.80 | 0.13 | 10.48 | 0.034 | 0.313 | `OK` |
| `t2_mad_g3_i9` | 54 | 54 | **46.8x** [31.6x-64.8x] | 0.23 | 11.45 | 0.15 | 10.91 | 0.080 | 0.440 | `OK` |
| `t2_mad_g4_i12` | 84 | 72 | **34.4x** [31.9x-37.2x] | 0.38 | 13.11 | 0.30 | 12.43 | 0.080 | 0.639 | `OK` |
| `t2_mad_rand_g2_i8` | 34 | 38 | **9.6x** [3.2x-27.1x] | 3.28 | 48.53 | 3.23 | 48.22 | 0.043 | 0.307 | `OK` |
| `t2_mad_rand_g3_i9` | 54 | 54 | **6.7x** [1.4x-28.0x] | 17.93 | 170.54 | 17.81 | 170.10 | 0.071 | 0.447 | `OK` |
| `t3_mkp_200` | 200 | 8 | **4.2x** [3.1x-5.5x] | 25.43 | 117.06 | 25.35 | 116.45 | 0.088 | 0.613 | `OK` |
| `t3_cflp_300` | 300 | 34 | **32.3x** [7.1x-71.8x] | 6.43 | 251.47 | 6.32 | 250.55 | 0.111 | 0.925 | `OK` |
| `t3_lotsizing_504` | 504 | 336 | **2.4x** [1.4x-4.3x] | 82.22 | 157.64 | 81.98 | 155.80 | 0.245 | 1.896 | `OK` |
| `t3_sched_1000` | 1000 | 100 | **8.7x** [4.1x-14.5x] | 8.11 | 82.85 | 7.77 | 79.74 | 0.329 | 2.881 | `OK` |
| `t3_mad_g5_i20` | 145 | 95 | **26.8x** [20.8x-35.0x] | 0.60 | 18.79 | 0.47 | 17.67 | 0.160 | 1.032 | `OK` |
| `t3_mad_g6_i30` | 234 | 120 | **15.2x** [10.4x-21.8x] | 1.10 | 19.60 | 0.83 | 17.72 | 0.272 | 1.758 | `OK` |
| `t3_mad_g10_i100` | 1090 | 250 | **5.8x** [1.0x-14.6x] | 8.76 | 63.93 | 7.83 | 56.23 | 1.143 | 8.472 | `OK` |
| `t3_mad_g4_i1000` | 4036 | 1060 | **10.2x** [4.4x-24.1x] | 36.58 | 384.62 | 31.20 | 348.08 | 4.525 | 36.113 | `OK` |
<!-- END GENERATED:FULL_PIPELINE_TABLE -->

## 4. Scalar vs. `GOEXPERIMENT=simd` Build

Ratios are geometric means of per-trial `scalar / SIMD` solve times over the same instances, with 95% t-intervals on the log ratios. "Reachable" is a necessary condition only: the AVX2 `Dot64`/`Axpy64`/`Scale64` paths need a slice of length at least 32, which requires `n + m >= 32`.

<!-- BEGIN GENERATED:SIMD_SUMMARY -->
- **Negative controls** (`n + m < 32`, no AVX2 kernel can run): 2 of 8 have a 95% interval excluding 1. Observed shifts on these micro-models reflect binary code layout and run-to-run variance under `GOEXPERIMENT=simd`, not vector execution.
- **Instances where AVX2 can run**: 3 faster, 2 slower, 18 with no detectable effect, out of 23.
<!-- END GENERATED:SIMD_SUMMARY -->

<!-- BEGIN GENERATED:SIMD_EFFECT_TABLE -->
| Problem ID | `n + m` | AVX2 `Dot64`/`Axpy64` reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `t1_std_lp` | 6 | no (control) | identical source | 1.06x [0.92x-1.23x] | 0.005 | 0.004 | 11 |
| `t1_std_lp_max` | 6 | no (control) | identical source | 1.02x [0.97x-1.08x] | 0.004 | 0.004 | 11 |
| `t1_std_mip` | 6 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.14x [1.01x-1.29x] | 0.006 | 0.005 | 11 |
| `t1_mip_float_obj` | 6 | no (control) | identical source | 0.99x [0.98x-1.01x] | 0.004 | 0.004 | 11 |
| `t1_whiskas` | 11 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.05x [1.03x-1.07x] | 0.006 | 0.005 | 11 |
| `t1_furniture` | 5 | no (control) | identical source | 1.01x [0.98x-1.04x] | 0.016 | 0.016 | 11 |
| `t1_knapsack_12` | 15 | no (control) | identical source | 1.01x [0.99x-1.03x] | 0.104 | 0.104 | 11 |
| `t1_infeasible_mip` | 3 | no (control) | identical source | 0.96x [0.91x-1.01x] | 0.000 | 0.000 | 11 |
| `t1_mad_g2_i4` | 60 | possible | no detectable effect | 0.93x [0.85x-1.01x] | 0.045 | 0.050 | 11 |
| `t1_mad_rand_g2_i4` | 60 | possible | no detectable effect | 1.02x [0.99x-1.04x] | 0.467 | 0.474 | 11 |
| `t2_mkp_30` | 36 | possible | no detectable effect | 1.00x [0.97x-1.03x] | 2.472 | 2.422 | 11 |
| `t2_mkp_50` | 58 | possible | no detectable effect | 1.01x [0.99x-1.04x] | 5.161 | 5.188 | 11 |
| `t2_cflp_36` | 47 | possible | no detectable effect | 0.98x [0.95x-1.02x] | 0.154 | 0.157 | 11 |
| `t2_cflp_49` | 62 | possible | no detectable effect | 0.98x [0.91x-1.05x] | 0.366 | 0.406 | 11 |
| `t2_gap_45` | 58 | possible | no detectable effect | 0.97x [0.93x-1.01x] | 0.866 | 0.868 | 11 |
| `t2_lotsizing_48` | 80 | possible | no detectable effect | 1.01x [0.96x-1.06x] | 3.619 | 3.614 | 11 |
| `t2_binpack_44` | 58 | possible | no detectable effect | 1.01x [0.99x-1.03x] | 1.035 | 1.030 | 11 |
| `t2_setcover_50` | 70 | possible | SIMD faster | 1.07x [1.02x-1.13x] | 0.166 | 0.156 | 11 |
| `t2_mad_g2_i8` | 72 | possible | SIMD slower | 0.83x [0.76x-0.91x] | 0.129 | 0.165 | 11 |
| `t2_mad_g3_i9` | 108 | possible | SIMD faster | 1.19x [1.10x-1.28x] | 0.146 | 0.120 | 11 |
| `t2_mad_g4_i12` | 156 | possible | SIMD slower | 0.88x [0.83x-0.93x] | 0.299 | 0.353 | 11 |
| `t2_mad_rand_g2_i8` | 72 | possible | no detectable effect | 1.00x [0.95x-1.05x] | 3.232 | 3.017 | 11 |
| `t2_mad_rand_g3_i9` | 108 | possible | SIMD faster | 1.03x [1.02x-1.04x] | 17.808 | 17.167 | 11 |
| `t3_mkp_200` | 208 | possible | no detectable effect | 1.06x [1.00x-1.13x] | 25.347 | 22.287 | 5 |
| `t3_cflp_300` | 334 | possible | no detectable effect | 0.96x [0.83x-1.10x] | 6.324 | 6.349 | 5 |
| `t3_lotsizing_504` | 840 | possible | no detectable effect | 1.02x [0.98x-1.07x] | 81.976 | 80.057 | 5 |
| `t3_sched_1000` | 1100 | possible | no detectable effect | 1.02x [0.99x-1.06x] | 7.773 | 7.823 | 5 |
| `t3_mad_g5_i20` | 240 | possible | no detectable effect | 1.13x [0.99x-1.28x] | 0.465 | 0.425 | 5 |
| `t3_mad_g6_i30` | 354 | possible | no detectable effect | 1.11x [0.83x-1.48x] | 0.828 | 0.873 | 5 |
| `t3_mad_g10_i100` | 1340 | possible | no detectable effect | 0.99x [0.91x-1.07x] | 7.826 | 8.697 | 5 |
| `t3_mad_g4_i1000` | 5096 | possible | no detectable effect | 1.08x [1.00x-1.17x] | 31.199 | 28.465 | 5 |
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
| `t1_knapsack_12` | **0.10** (1 / 8) | 0.12 (2 / 8) | 0.16 (18) | 0.25 (35) | 0.008 | 513.24 | 578.65 |
| `t1_infeasible_mip` | **0.00** (0 / 0) | 0.00 (0 / 0) | 0.00 (0) | 0.00 (0) | 0.001 | 0.00 | 1.50 |
| `t1_mad_g2_i4` | **0.05** (1 / 0) | 0.05 (1 / 0) | 0.07 (1) | 0.62 (4) | 0.091 | 2400.00 | 2400.00 |
| `t1_mad_rand_g2_i4` | **0.47** (2 / 0) | 0.61 (12 / 0) | 0.62 (12) | 0.85 (109) | 0.107 | 4601.00 | 4257.00 |
| `t2_mkp_30` | **2.47** (5 / 9) | 3.36 (40 / 9) | 1.25 (51) | 1.10 (61) | 0.028 | 1917.24 | 1966.92 |
| `t2_mkp_50` | **5.16** (1 / 4) | 15.54 (2 / 4) | 5.88 (118) | 5.38 (111) | 0.045 | 2620.01 | 2648.37 |
| `t2_cflp_36` | **0.15** (1 / 2) | 0.25 (3 / 2) | 0.18 (7) | 0.19 (7) | 0.026 | 801.17 | 781.97 |
| `t2_cflp_49` | **0.37** (1 / 10) | 0.62 (4 / 10) | 0.38 (9) | 0.34 (9) | 0.038 | 909.02 | 827.30 |
| `t2_gap_45` | **0.87** (1 / 9) | 0.52 (1 / 9) | 1.88 (41) | 2.13 (60) | 0.028 | 195.18 | 178.04 |
| `t2_lotsizing_48` | **3.62** (2 / 37) | 7.31 (25 / 37) | 3.40 (162) | 3.77 (199) | 0.068 | 2245.81 | 2052.34 |
| `t2_binpack_44` | **1.03** (2 / 6) | 1.51 (5 / 6) | 9.44 (772) | 29.91 (1941) | 0.030 | 30.32 | 29.30 |
| `t2_setcover_50` | **0.17** (1 / 6) | 0.38 (2 / 6) | 0.69 (6) | 0.94 (6) | 0.033 | 58.10 | 56.84 |
| `t2_mad_g2_i8` | **0.13** (1 / 0) | 0.89 (8 / 0) | 0.79 (8) | 0.77 (9) | 0.107 | 2400.00 | 2400.00 |
| `t2_mad_g3_i9` | **0.15** (1 / 0) | 0.14 (2 / 0) | 0.13 (2) | 3.26 (13) | 0.261 | 4800.00 | 4800.00 |
| `t2_mad_g4_i12` | **0.30** (1 / 0) | 3.44 (22 / 0) | 3.20 (22) | 5.56 (23) | 0.371 | 8000.00 | 8000.00 |
| `t2_mad_rand_g2_i8` | **3.23** (43 / 0) | 3.16 (112 / 0) | 3.10 (112) | 3.89 (45) | 0.159 | 5975.00 | 5894.00 |
| `t2_mad_rand_g3_i9` | **17.81** (196 / 0) | 33.22 (188 / 0) | 33.18 (188) | 86.47 (682) | 0.295 | 7720.00 | 6060.00 |
| `t3_mkp_200` | **25.35** (250 / 14) | 111.28 (1135 / 16) | 229.77 (5000, `NodeLimit`) | 212.80 (5000, `NodeLimit`) | 0.137 | 12906.80 | 12955.46 |
| `t3_cflp_300` | **6.32** (1 / 28) | 20.32 (54 / 34) | 9.33 (116) | 9.51 (118) | 0.177 | 2187.30 | 2081.53 |
| `t3_lotsizing_504` | **81.98** (2 / 206) | 122.53 (376 / 206) | 250.11 (2777, `TimeLimit`) | 250.05 (2868, `TimeLimit`) | 0.736 | 13120.44 | 10518.99 |
| `t3_sched_1000` | **7.77** (31 / 55) | 27.84 (87 / 53) | 250.15 (1675, `TimeLimit`) | 250.11 (1701, `TimeLimit`) | 0.236 | 46818.28 | 46971.09 |
| `t3_mad_g5_i20` | **0.47** (1 / 0) | 3.26 (17 / 0) | 2.91 (17) | 0.53 (1) | 0.679 | 12000.00 | 12000.00 |
| `t3_mad_g6_i30` | **0.83** (1 / 0) | 10.20 (58 / 0) | 8.45 (58) | 14.23 (74) | 1.624 | 16800.00 | 16800.00 |
| `t3_mad_g10_i100` | **7.83** (2 / 0) | 23.35 (25 / 0) | 20.98 (25) | 250.25 (153, `TimeLimit`) | 2.824 | 88000.00 | 88000.00 |
| `t3_mad_g4_i1000` | **31.20** (1 / 0) | 32.73 (2 / 0) | 31.28 (2) | 250.79 (9, `TimeLimit`) | 57.682 | 208000.00 | 208000.00 |
<!-- END GENERATED:FULL_CHECKPOINT_TABLE -->

## 6. Linear Sum Assignment (`goblin/assign` vs. `scipy.optimize.linear_sum_assignment`)

The 22-family synthetic Linear Sum Assignment corpus (`testdata/assign_corpus/manifest.json`; 11 randomized trials per family for Tiers 1-2 and 5 for Tier 3, 200 instances in total) compares pure-Go `assign.LinearSumFlat` against SciPy's C++ `rectangular_lsap` extension in warm state on bit-identical `float64` cost matrices, timing `linear_sum_assignment` without post-solve NumPy array gather overhead.

### 6.1 Aggregate LSAP Tier Summary

<!-- BEGIN GENERATED:ASSIGN_TIER_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `SciPy Solve / goblin` GeoMean [Clustered 95% CI] | Pooled Trial `SciPy Solve / goblin` | Equal-Family `SciPy Total / goblin` | `goblin` Solve Trial (Med) Sum (ms) | SciPy Solve Trial (Med) Sum (ms) | Per-Instance `SciPy Solve / goblin` Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Micro/Small (`N <= 32`) | 6 (66) | **1.53x** [1.23x-1.91x] | 1.53x | 4.95x | 0.211 (0.0192) | 0.316 (0.0292) | 1.58x [0.96x-3.10x] |
| Tier 2: Medium / Target p90 (`64 <= N <= 256`) | 9 (99) | **2.95x** [1.84x-4.75x] | 2.95x | 2.99x | 9.132 (0.815) | 32.496 (2.928) | 2.57x [1.10x-15.90x] |
| Tier 3: Large Tail (`500 <= N <= 2000`) | 7 (35) | **2.66x** [1.74x-4.08x] | 2.66x | 3.52x | 247.453 (49.138) | 964.921 (193.883) | 2.37x [1.41x-5.80x] |
| Square families ($m = n$) | 16 (146) | **2.71x** [1.99x-3.68x] | 2.67x | 3.89x | 251.632 (49.020) | 986.896 (194.884) | 2.30x [1.13x-15.90x] |
| Rectangular families ($m \neq n$, wide and tall) | 6 (54) | **1.72x** [1.28x-2.30x] | 1.63x | 2.97x | 5.164 (0.952) | 10.837 (1.956) | 1.88x [0.96x-2.58x] |
| Degenerate / structured (ties, rank-1, geometric, sparse) | 7 (65) | **2.27x** [1.13x-4.57x] | 2.42x | 2.90x | 37.251 (6.879) | 64.744 (10.901) | 1.81x [1.13x-15.90x] |
| **All 22 synthetic LSAP families** | 22 (200) | **2.39x** [1.88x-3.04x] | 2.34x | 3.61x | 256.797 (49.972) | 997.733 (196.840) | 1.96x [0.96x-15.90x] |
<!-- END GENERATED:ASSIGN_TIER_SUMMARY_TABLE -->

### 6.2 Full 22-Family LSAP Pipeline Comparison

<!-- BEGIN GENERATED:ASSIGN_PIPELINE_TABLE -->
| Problem ID | Shape ($m \times n$) | Family | Paired `SciPy Solve / goblin` | GoSolve Med (ms) | SciPySolve Med (ms) | GoTotal Med (ms) | SciPyTotal Med (ms) | Go Solve Mean $\pm$ SD (ms) | SciPy Solve Mean $\pm$ SD (ms) | Trial 0 Obj | Parity |
| :--- | :---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `a1_canon_4x4` | $4 \times 4$ | `canonical` | **2.05x** | 0.0004 | 0.0009 | 0.0005 | 0.0114 | $0.0005 \pm 0.0001$ | $0.0010 \pm 0.0004$ | 275.00 | `OK` |
| `a1_unif_10x10` | $10 \times 10$ | `uniform` | **1.48x** | 0.0016 | 0.0024 | 0.0019 | 0.0103 | $0.0016 \pm 0.0004$ | $0.0023 \pm 0.0005$ | 18107.93 | `OK` |
| `a1_ties_20x20` | $20 \times 20$ | `integer_ties` | **1.73x** | 0.0035 | 0.0061 | 0.0045 | 0.0156 | $0.0035 \pm 0.0007$ | $0.0061 \pm 0.0016$ | 4.00 | `OK` |
| `a1_wide_16x32` | $16 \times 32$ | `wide` | **1.17x** | 0.0037 | 0.0040 | 0.0049 | 0.0144 | $0.0034 \pm 0.0007$ | $0.0040 \pm 0.0008$ | 5044.66 | `OK` |
| `a1_tall_32x16` | $32 \times 16$ | `tall` | **1.26x** | 0.0036 | 0.0048 | 0.0049 | 0.0154 | $0.0038 \pm 0.0009$ | $0.0047 \pm 0.0010$ | 2840.65 | `OK` |
| `a1_sparse_24x24` | $24 \times 24$ | `sparse` | **1.68x** | 0.0063 | 0.0110 | 0.0108 | 0.0323 | $0.0064 \pm 0.0015$ | $0.0107 \pm 0.0018$ | 2261.00 | `OK` |
| `a2_unif_64x64` | $64 \times 64$ | `uniform` | **2.65x** | 0.0284 | 0.0694 | 0.0347 | 0.0938 | $0.0262 \pm 0.0065$ | $0.0680 \pm 0.0106$ | 16825.55 | `OK` |
| `a2_unif_100x100` | $100 \times 100$ | `uniform` | **3.29x** | 0.0530 | 0.176 | 0.0700 | 0.227 | $0.0549 \pm 0.0125$ | $0.179 \pm 0.0252$ | 15794.03 | `OK` |
| `a2_ties_100x100` | $100 \times 100$ | `integer_ties` | **2.10x** | 0.0479 | 0.0939 | 0.0704 | 0.151 | $0.0457 \pm 0.0034$ | $0.0965 \pm 0.0149$ | 1.00 | `OK` |
| `a2_geom_100x100` | $100 \times 100$ | `geometric` | **1.58x** | 0.140 | 0.219 | 0.149 | 0.259 | $0.150 \pm 0.0447$ | $0.232 \pm 0.0449$ | 610058.93 | `OK` |
| `a2_rank1_100x100` | $100 \times 100$ | `rank1` | **12.43x** | 0.0608 | 0.681 | 0.0776 | 0.759 | $0.0559 \pm 0.0089$ | $0.687 \pm 0.0292$ | 20173201.47 | `OK` |
| `a2_wide_80x200` | $80 \times 200$ | `wide` | **1.92x** | 0.0361 | 0.0695 | 0.0617 | 0.143 | $0.0372 \pm 0.0089$ | $0.0703 \pm 0.0077$ | 3410.92 | `OK` |
| `a2_tall_200x80` | $200 \times 80$ | `tall` | **1.90x** | 0.0407 | 0.0792 | 0.0660 | 0.151 | $0.0426 \pm 0.0085$ | $0.0801 \pm 0.0069$ | 4329.48 | `OK` |
| `a2_max_128x128` | $128 \times 128$ | `maximize` | **3.49x** | 0.0810 | 0.279 | 0.105 | 0.355 | $0.0810 \pm 0.0078$ | $0.283 \pm 0.0327$ | 1233885.41 | `OK` |
| `a2_unif_256x256` | $256 \times 256$ | `uniform` | **3.75x** | 0.328 | 1.261 | 0.451 | 1.685 | $0.336 \pm 0.0451$ | $1.258 \pm 0.118$ | 14858.73 | `OK` |
| `a3_unif_500x500` | $500 \times 500$ | `uniform` | **3.94x** | 1.309 | 5.203 | 1.713 | 8.194 | $1.362 \pm 0.206$ | $5.325 \pm 0.346$ | 16720.22 | `OK` |
| `a3_ties_500x500` | $500 \times 500$ | `integer_ties` | **1.65x** | 0.911 | 1.490 | 1.493 | 4.348 | $0.906 \pm 0.0340$ | $1.495 \pm 0.0730$ | 0.00 | `OK` |
| `a3_geom_500x500` | $500 \times 500$ | `geometric` | **1.57x** | 5.710 | 8.401 | 6.322 | 9.385 | $5.968 \pm 2.181$ | $9.181 \pm 2.629$ | 1396753.69 | `OK` |
| `a3_wide_250x1000` | $250 \times 1000$ | `wide` | **2.31x** | 0.387 | 0.838 | 0.819 | 4.066 | $0.369 \pm 0.0327$ | $0.850 \pm 0.0515$ | 2515.07 | `OK` |
| `a3_tall_1000x250` | $1000 \times 250$ | `tall` | **2.05x** | 0.480 | 0.961 | 0.864 | 4.088 | $0.473 \pm 0.0269$ | $0.967 \pm 0.0296$ | 2394.37 | `OK` |
| `a3_unif_1000x1000` | $1000 \times 1000$ | `uniform` | **4.56x** | 6.384 | 28.217 | 7.910 | 37.410 | $6.314 \pm 0.525$ | $28.790 \pm 2.183$ | 16203.23 | `OK` |
| `a3_unif_2000x2000` | $2000 \times 2000$ | `uniform` | **4.34x** | 33.956 | 148.774 | 40.903 | 194.272 | $34.099 \pm 6.065$ | $146.376 \pm 8.981$ | 16450.52 | `OK` |
<!-- END GENERATED:ASSIGN_PIPELINE_TABLE -->

### 6.3 LSAP Scalar vs. `GOEXPERIMENT=simd` (`AllAbsLE64`, `MinReducedSkip64`, `InitReducedRow64`, and `Min2ReducedRow64`)

<!-- BEGIN GENERATED:ASSIGN_SIMD_SUMMARY -->
- **Negative controls** (`max(rows, cols) < 32` with no `>= 8x8` tall transpose and either fused square `Minimize` non-sparse path or `rows * cols < 32`, so no AVX2 kernel runs): 2 of 3 have a 95% interval excluding 1.
- **Instances where AVX2 kernels run** (`max(rows, cols) >= 32`, tall `rows > cols` with `>= 8x8`, or fallback `AllAbsLE64`/`ValidateAndNegate64` at `rows * cols >= 32`): 17 faster, 1 slower, 1 with no detectable effect, out of 19.
<!-- END GENERATED:ASSIGN_SIMD_SUMMARY -->

<!-- BEGIN GENERATED:ASSIGN_SIMD_TABLE -->
| Problem ID | Shape ($m \times n$) | `max(m, n)` | AVX2 kernels reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | :---: | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `a1_canon_4x4` | $4 \times 4$ | 4 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.95x [0.92x-0.99x] | 0.0004 | 0.0005 | 11 |
| `a1_unif_10x10` | $10 \times 10$ | 10 | no (control) | identical source | 1.02x [0.97x-1.07x] | 0.0016 | 0.0015 | 11 |
| `a1_ties_20x20` | $20 \times 20$ | 20 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.96x [0.93x-1.00x] | 0.0035 | 0.0037 | 11 |
| `a1_wide_16x32` | $16 \times 32$ | 32 | possible | SIMD faster | 1.10x [1.08x-1.13x] | 0.0037 | 0.0033 | 11 |
| `a1_tall_32x16` | $32 \times 16$ | 32 | possible | SIMD faster | 1.06x [1.01x-1.13x] | 0.0036 | 0.0033 | 11 |
| `a1_sparse_24x24` | $24 \times 24$ | 24 | possible | SIMD slower | 0.94x [0.91x-0.98x] | 0.0063 | 0.0066 | 11 |
| `a2_unif_64x64` | $64 \times 64$ | 64 | possible | SIMD faster | 1.22x [1.16x-1.28x] | 0.0284 | 0.0231 | 11 |
| `a2_unif_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.27x [1.21x-1.34x] | 0.0530 | 0.0425 | 11 |
| `a2_ties_100x100` | $100 \times 100$ | 100 | possible | no detectable effect | 1.22x [0.70x-2.14x] | 0.0479 | 0.0305 | 11 |
| `a2_geom_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.73x [1.62x-1.85x] | 0.140 | 0.0820 | 11 |
| `a2_rank1_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.17x [1.12x-1.22x] | 0.0608 | 0.0499 | 11 |
| `a2_wide_80x200` | $80 \times 200$ | 200 | possible | SIMD faster | 1.24x [1.18x-1.31x] | 0.0361 | 0.0295 | 11 |
| `a2_tall_200x80` | $200 \times 80$ | 200 | possible | SIMD faster | 1.25x [1.22x-1.29x] | 0.0407 | 0.0321 | 11 |
| `a2_max_128x128` | $128 \times 128$ | 128 | possible | SIMD faster | 1.35x [1.27x-1.44x] | 0.0810 | 0.0597 | 11 |
| `a2_unif_256x256` | $256 \times 256$ | 256 | possible | SIMD faster | 1.52x [1.48x-1.57x] | 0.328 | 0.212 | 11 |
| `a3_unif_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 1.69x [1.59x-1.78x] | 1.309 | 0.811 | 5 |
| `a3_ties_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.18x [1.95x-2.44x] | 0.911 | 0.430 | 5 |
| `a3_geom_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.50x [2.36x-2.65x] | 5.710 | 2.413 | 5 |
| `a3_wide_250x1000` | $250 \times 1000$ | 1000 | possible | SIMD faster | 1.90x [1.65x-2.18x] | 0.387 | 0.188 | 5 |
| `a3_tall_1000x250` | $1000 \times 250$ | 1000 | possible | SIMD faster | 1.62x [1.39x-1.89x] | 0.480 | 0.294 | 5 |
| `a3_unif_1000x1000` | $1000 \times 1000$ | 1000 | possible | SIMD faster | 1.68x [1.61x-1.75x] | 6.384 | 3.732 | 5 |
| `a3_unif_2000x2000` | $2000 \times 2000$ | 2000 | possible | SIMD faster | 1.47x [1.27x-1.71x] | 33.956 | 22.539 | 5 |
<!-- END GENERATED:ASSIGN_SIMD_TABLE -->

## 7. Production Binary Footprint and Linker Dead-Code Elimination

Standalone `CGO_ENABLED=0` binaries compiled across the four canonical `goblin/assign` and `goblin` build profiles (`bench/results/goblin_binary_size.json`), verifying that unreferenced `WithCertified`, `WithVIPRTrace`, `encoding/json`, and (in `goblin/assign`) `math/big` symbols are eliminated by the Go linker:

<!-- BEGIN GENERATED:BINARY_SIZE_TABLE -->
| Profile | Default Raw / Stripped (KiB) | `GOEXPERIMENT=simd` Raw / Stripped (KiB) | Stripped Delta vs. Default | `goblin` Text (KiB) | `math/big` Syms | `encoding/json` Syms | `VIPR` Syms | `Certif` Syms |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `assign` default (`LinearSum` + `SolveInto`) | 2822.8 / **1768.2** | 2858.1 / **1832.2** | baseline | 118.7 | `0` | `0` | `0` | `0` |
| `assign` certified (`+ assign.WithCertified(true)`) | 2942.8 / **1844.2** | 2980.7 / **1916.2** | +76.0 KiB (+4.3%) | 177.2 | `0` | `0` | `0` | `17` |
| `goblin` default (`Model.Solve`, `DefaultOptions`) | 5921.3 / **3780.2** | 5805.2 / **3800.2** | baseline | 1170.8 | `130` | `0` | `0` | `0` |
| `goblin` certified + VIPR (`+ WithCertified + WithVIPRTrace`) | 7424.9 / **4800.2** | 7286.0 / **4820.2** | +1020.0 KiB (+27.0%) | 1775.4 | `159` | `0` | `225` | `21` |
<!-- END GENERATED:BINARY_SIZE_TABLE -->

## 8. Combinatorial Group-Item Allocation (Automatic `Model.Solve` Dispatch vs. Pure Branch-and-Cut)

The 13-family combinatorial MAD corpus (`testdata/mad_corpus/manifest.json`; 131 randomized trials across the `pmad_base_g10_i2` base instance with exact Trial-0 optimum `24137`, 8 PMAD families across $G \in \{6, 10, 20\}$, $I \in \{4..12\}$, and $\lambda \in \{0.25, 1.0\}$, plus 4 random-weight controls) evaluates default `Model.Solve` (automatic algebraic MAD detection routed to `internal/mad`, alongside internal `StrategyDP` and `StrategyBruteForce` breakdowns when DFS states are at most `250,000`) against 250 ms-capped pure Branch-and-Cut (`WithCombinatorialSearch(false)` on `BackendGo`, in-process `BackendCBC`, and Python `PuLP + CBC` subprocess execution) with `1e-9` combinatorial parity and `[BestBound, Incumbent]` containment.

### 8.1 Aggregate Combinatorial MAD Summary

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Auto Trial (Med) Sum (ms) | DP Trial (Med) Sum (ms) | DFS Trial (Med) Sum (ms) | MILP Go Trial (Med) Sum (ms) [Opt] | In-Process CBC Trial (Med) Sum (ms) [Opt] | Python PuLP+CBC Trial (Med) Sum (ms) [Opt] | Equal-Family `MILP Go / Auto` [95% CI] | Equal-Family `CBC / Auto` [95% CI] | Equal-Family `Python / Auto` [95% CI] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| PMAD base (`G = 10, I = 2`) | 1 (11) | 0.373 (0.0328) | 0.107 (0.0095) | 1.026 (0.0929) | 913.8 (16.9) [8/11] | 743.5 (65.8) [11/11] | 1674.9 (184.0) [11/11] | **833.9x** | **1808.6x** | **3703.8x** |
| PMAD small & medium (`I <= 10`) | 6 (66) | 102.164 (9.288) | 99.792 (9.090) | 397.856 (35.772) [2/6] | 15685.5 (1500.7) [9/66] | 12848.8 (1168.3) [27/66] | 16106.7 (1463.3) [23/66] | **417.1x** [75.3x-2311.4x] | **303.7x** [80.1x-1151.5x] | **425.0x** [86.2x-2095.8x] |
| PMAD large (`I = 12`) | 2 (10) | 314.351 (63.281) | 313.083 (62.662) | skip (>250k) | 2502.3 (500.3) [0/10] | 2550.5 (510.5) [0/10] | 2764.4 (553.5) [0/10] | **8.6x** [0.1x-1094.9x] | **8.7x** [0.1x-942.9x] | **9.4x** [0.1x-774.4x] |
| Random-weight MAD controls (`I <= 12`) | 4 (44) | 5.175 (0.473) | 4.364 (0.397) | 304.116 (27.741) | 2265.2 (272.4) [38/44] | 3960.2 (380.2) [34/44] | 5121.4 (517.1) [34/44] | **118.1x** [19.8x-703.8x] | **578.9x** [261.4x-1282.4x] | **1123.1x** [512.7x-2460.1x] |
| **All 13 combinatorial MAD families** | 13 (131) | 422.064 (73.075) | 417.346 (72.159) | 702.998 (63.606) [7/13] | 21366.8 (2290.4) [55/131] | 20103.0 (2124.8) [72/131] | 25667.3 (2717.9) [68/131] | **164.1x** [52.2x-515.9x] | **246.0x** [83.3x-727.1x] | **376.9x** [110.0x-1290.7x] |
<!-- END GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->

### 8.2 Full 13-Family Combinatorial MAD Pipeline Comparison

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
| Problem ID | $G \times I \times T$ | $\lambda$ | Auto Strategy | Auto Med (ms) | DP Med (ms) | DFS Med (ms) | MILP Go 250 ms | In-Process CBC 250 ms | Python PuLP+CBC 250 ms | Trial 0 Obj | Parity |
| :--- | :---: | ---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `pmad_base_g10_i2` | $10 \times 2 \times 6$ | 1.00 | `DP` | 0.0328 | 0.0095 | 0.0929 | 16.94 (8/11 opt) | 65.83 (`Optimal`) | 184.00 (`Optimal`) | 24137.0 | `OK` |
| `pmad_g6_i6_lam025` | $6 \times 6 \times 6$ | 0.25 | `DP` | 0.115 | 0.0876 | 26.812 | 250.03 (5/11 opt) | 101.37 (`Optimal`) | 182.18 (`Optimal`) | 13259.5 | `OK` |
| `pmad_g6_i10_lam10` | $6 \times 10 \times 6$ | 1.00 | `DP` | 2.907 | 2.919 | skip (>250k) | 250.08 (`TimeLimit`) | 251.98 (1/11 opt) | 274.92 (`TimeLimit`) | 14018.0 | `OK` |
| `pmad_g6_i12_lam025` | $6 \times 12 \times 6$ | 0.25 | `DP` | 19.767 | 19.865 | skip (>250k) | 250.12 (`TimeLimit`) | 251.26 (`TimeLimit`) | 266.81 (`TimeLimit`) | 9787.0 | `OK` |
| `pmad_g10_i4_lam025` | $10 \times 4 \times 6$ | 0.25 | `DP` | 0.0627 | 0.0338 | 8.960 | 250.04 (4/11 opt) | 55.56 (`Optimal`) | 152.92 (`Optimal`) | 23954.0 | `OK` |
| `pmad_g10_i8_lam10` | $10 \times 8 \times 6$ | 1.00 | `DP` | 0.808 | 0.742 | skip (>250k) | 250.13 (`TimeLimit`) | 252.90 (3/11 opt) | 282.36 (`TimeLimit`) | 21928.0 | `OK` |
| `pmad_g10_i10_lam025` | $10 \times 10 \times 6$ | 0.25 | `DP` | 5.073 | 5.033 | skip (>250k) | 250.24 (`TimeLimit`) | 252.46 (1/11 opt) | 283.74 (1/11 opt) | 22570.0 | `OK` |
| `pmad_g20_i6_lam10` | $20 \times 6 \times 6$ | 1.00 | `DP` | 0.322 | 0.275 | skip (>250k) | 250.19 (`TimeLimit`) | 254.06 (`TimeLimit`) | 287.18 (`TimeLimit`) | 43530.0 | `OK` |
| `pmad_g20_i12_lam10` | $20 \times 12 \times 6$ | 1.00 | `DP` | 43.514 | 42.798 | skip (>250k) | 250.22 (`TimeLimit`) | 259.23 (`TimeLimit`) | 286.73 (`TimeLimit`) | 38256.0 | `OK` |
| `mad_comb_rand_g2_i4` | $2 \times 4 \times 6$ | 0.00 | `BruteForce` | 0.0187 | 0.0041 | 0.0022 | 0.53 (`Optimal`) | 10.98 (`Optimal`) | 35.98 (`Optimal`) | 4601.0 | `OK` |
| `mad_comb_rand_g2_i8` | $2 \times 8 \times 6$ | 0.00 | `BruteForce` | 0.0408 | 0.0330 | 0.0191 | 3.25 (`Optimal`) | 12.88 (`Optimal`) | 47.22 (`Optimal`) | 5975.0 | `OK` |
| `mad_comb_rand_g3_i9` | $3 \times 9 \times 6$ | 0.00 | `DP` | 0.0691 | 0.0458 | 0.257 | 18.59 (`Optimal`) | 105.17 (`Optimal`) | 170.03 (`Optimal`) | 7720.0 | `OK` |
| `mad_comb_rand_g4_i12` | $4 \times 12 \times 6$ | 0.00 | `DP` | 0.344 | 0.314 | 27.462 | 250.05 (5/11 opt) | 251.13 (1/11 opt) | 263.85 (1/11 opt) | 7905.0 | `OK` |
<!-- END GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
