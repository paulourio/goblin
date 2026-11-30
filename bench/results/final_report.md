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
- **Unified telemetry source**: fingerprint `f81ecce80e9820b2` (working tree on top of commit `4d96a784b85d32c69c5c996353bab6935b8cd547`), Go toolchains default `go1.27.3-X:nodwarf5` and SIMD `go1.27.3-X:simd`, Linux kernel `6.18.64-gentoo-r1-x86_64`; the documentation gate rejects any telemetry file whose commit, fingerprint, toolchain SIMD mode, or kernel differs.
- **CPU affinity**: goblin `12`; Python + CBC `12`; Python + SciPy `12`.
- **Python MILP reference**: PuLP `4.2.0`, `CBC devel (git:c1c171ec)` (`cbc`, SHA-256 `0be2af228dd0056d`, `ratioGap=1e-6`, `allowableGap=1e-6`).
- **Python LSAP reference**: SciPy `1.18.1` (`scipy.optimize.linear_sum_assignment`, C++ `rectangular_lsap`), NumPy `2.5.4`.
- **CBC subprocess spawn floor**: 6.49 ms median on a 1-variable MILP and 5.99 ms median on a 1-variable LP (measured separately for provenance; summary tables report unadjusted wall times and paired ratios without floor subtraction).
- **goblin `WithCBC()` backend**: COIN-OR CBC/CLP `devel` (commit `c1c171ec`, vendored in `third_party/Cbc` and built with `-O3 -DNDEBUG`), linked in-process through `cgo` when built with `-tags cbc` (`gb.WithCBC()`). Both Python `PuLP + CBC` and in-process `BackendCBC` run the same `c1c171ec` solver stack at matching `1e-6` relative and absolute MIP gap tolerances; untouched default settings map `MaxCutPasses` to `passC = 30` on `BackendCBC`, neither backend caps nodes by default, and both honor explicit `WithMaxNodes` and `WithMaxCutPasses` overrides.
<!-- END GENERATED:PROVENANCE -->

## 2. Aggregate Workload Tier Summary

Tier 1 micro-models are dominated by Python subprocess spawn overhead, and the planted-gap MAD family is constructed so that root heuristics close the gap without branching; the bold row isolates solver-dominated Tier 2 and Tier 3 non-planted MILPs across paired trial instances.

<!-- BEGIN GENERATED:TIER_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `Py / Go` GeoMean [Clustered 95% CI] | Pooled Trial `Py / Go` | Equal-Family `Go / CBC` | `Go` Trial (Med) Sum (ms) | `CBC` Trial (Med) Sum (ms) | `Py` Trial (Med) Sum (ms) | Per-Instance `Py / Go` Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Canonical micro-models (`N <= 26`, spawn-dominated) | 10 (110) | **376.88x** [168.23x-844.33x] | 376.88x | 0.05x | 9.3 (0.7) | 146.2 (13.6) | 1045.9 (98.4) | 543.66x [28.34x-2963.43x] |
| Tier 2: Target p90 MILPs (`30 <= N <= 84`) | 13 (143) | **18.71x** [11.25x-31.12x] | 18.71x | 0.18x | 533.5 (35.9) | 1657.4 (147.1) | 4164.0 (401.5) | 22.59x [1.30x-154.56x] |
| Tier 3: Large tail MILPs (`145 <= N <= 4036`) | 8 (40) | **9.94x** [4.58x-21.57x] | 9.94x | 0.26x | 860.6 (161.3) | 2440.4 (497.6) | 6121.8 (1053.9) | 9.54x [1.08x-68.99x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **12.09x** [7.13x-20.49x] | 13.27x | 0.21x | 1081.1 (151.6) | 2805.5 (367.3) | 6562.8 (959.4) | 12.46x [1.30x-154.56x] |
| Tier 3 non-MAD MILPs | 4 (20) | **7.31x** [1.28x-41.86x] | 7.31x | 0.30x | 556.8 (116.5) | 1204.9 (225.1) | 2745.6 (588.9) | 5.10x [1.43x-68.99x] |
| Planted-gap MAD family (zero root LP gap by design) | 8 (64) | **26.78x** [11.99x-59.79x] | 34.61x | 0.17x | 313.9 (45.7) | 1304.3 (278.5) | 3822.7 (505.1) | 37.86x [1.08x-149.42x] |
| Random-weight MAD (negative controls) | 3 (33) | **15.26x** [0.81x-287.38x] | 15.26x | 0.20x | 313.2 (21.6) | 922.6 (91.5) | 2165.4 (237.2) | 15.38x [1.30x-112.99x] |
| All non-planted families (Tiers 1-3) | 23 (229) | **48.90x** [20.33x-117.63x] | 59.69x | 0.12x | 1089.5 (152.3) | 2939.7 (379.8) | 7509.0 (1048.7) | 42.51x [1.30x-2963.43x] |
| All 31 synthetic corpus families | 31 (293) | **41.86x** [21.48x-81.58x] | 52.99x | 0.13x | 1403.4 (198.0) | 4244.0 (658.3) | 11331.7 (1553.8) | 41.02x [1.08x-2963.43x] |
<!-- END GENERATED:TIER_SUMMARY_TABLE -->

### 2.1 Pure-Go vs. In-Process C++ CBC Aggregate Summary

Comparing `BackendGo` directly against in-process `BackendCBC` removes Python MPS formatting and subprocess spawn overhead across the same five workload subsets:

<!-- BEGIN GENERATED:CBC_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `BackendCBC / BackendGo` Total [Clustered 95% CI] | Equal-Family `BackendCBC / BackendGo` Solve [Clustered 95% CI] | `BackendGo` Trial (Med) Sum (ms) | `BackendCBC` Trial (Med) Sum (ms) | Per-Instance `CBC / Go` Total Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Micro-models (`N <= 26`) | 10 (110) | **21.03x** [8.55x-51.70x] | **40.83x** [12.83x-129.91x] | 9.3 (0.7) | 146.2 (13.6) | 16.82x [2.70x-142.09x] |
| Tier 2: Medium MILPs (`30 <= N <= 84`) | 13 (143) | **5.58x** [4.00x-7.79x] | **6.24x** [4.24x-9.17x] | 533.5 (35.9) | 1657.4 (147.1) | 5.68x [0.55x-46.20x] |
| Tier 3: Large MILPs (`145 <= N <= 4036`) | 8 (40) | **3.78x** [2.08x-6.86x] | **4.11x** [2.19x-7.71x] | 860.6 (161.3) | 2440.4 (497.6) | 3.69x [0.38x-13.88x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **4.67x** [3.12x-6.97x] | **4.91x** [3.17x-7.59x] | 1081.1 (151.6) | 2805.5 (367.3) | 5.10x [0.55x-46.20x] |
| All 31 synthetic families | 31 (293) | **7.74x** [5.15x-11.63x] | **10.27x** [6.07x-17.35x] | 1403.4 (198.0) | 4244.0 (658.3) | 7.16x [0.38x-142.09x] |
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
| `t1_std_lp` | 3 | 3 | **605.9x** [405.7x-751.7x] | 0.01 | 6.08 | 0.00 | 6.03 | 0.005 | 0.048 | `OK` |
| `t1_std_lp_max` | 3 | 3 | **682.5x** [518.5x-971.1x] | 0.01 | 6.54 | 0.00 | 6.48 | 0.005 | 0.058 | `OK` |
| `t1_std_mip` | 3 | 3 | **601.7x** [466.1x-874.7x] | 0.01 | 7.06 | 0.01 | 7.01 | 0.006 | 0.046 | `OK` |
| `t1_mip_float_obj` | 3 | 3 | **942.0x** [846.7x-1123.8x] | 0.01 | 7.12 | 0.00 | 7.06 | 0.003 | 0.059 | `OK` |
| `t1_whiskas` | 6 | 5 | **527.5x** [407.3x-608.5x] | 0.01 | 5.99 | 0.01 | 5.92 | 0.005 | 0.067 | `OK` |
| `t1_furniture` | 2 | 3 | **317.6x** [86.3x-1156.0x] | 0.02 | 7.97 | 0.02 | 7.91 | 0.003 | 0.060 | `OK` |
| `t1_knapsack_12` | 12 | 3 | **100.2x** [49.5x-282.8x] | 0.11 | 9.17 | 0.10 | 9.09 | 0.008 | 0.089 | `OK` |
| `t1_infeasible_mip` | 2 | 1 | **2168.1x** [804.8x-2963.4x] | 0.00 | 6.23 | 0.00 | 6.18 | 0.002 | 0.045 | `OK` |
| `t1_mad_g2_i4` | 26 | 34 | **114.8x** [60.8x-149.4x] | 0.07 | 9.13 | 0.05 | 8.91 | 0.025 | 0.206 | `OK` |
| `t1_mad_rand_g2_i4` | 26 | 34 | **59.0x** [28.3x-113.0x] | 0.49 | 33.09 | 0.47 | 32.85 | 0.026 | 0.226 | `OK` |
| `t2_mkp_30` | 30 | 6 | **9.5x** [4.8x-13.7x] | 2.39 | 27.46 | 2.37 | 27.28 | 0.020 | 0.164 | `OK` |
| `t2_mkp_50` | 50 | 8 | **4.8x** [2.4x-31.3x] | 5.04 | 15.57 | 5.01 | 15.35 | 0.031 | 0.245 | `OK` |
| `t2_cflp_36` | 36 | 11 | **51.6x** [21.9x-154.6x] | 0.17 | 9.19 | 0.15 | 9.02 | 0.020 | 0.163 | `OK` |
| `t2_cflp_49` | 49 | 13 | **29.6x** [17.9x-77.1x] | 0.40 | 9.88 | 0.35 | 9.69 | 0.033 | 0.187 | `OK` |
| `t2_gap_45` | 45 | 13 | **18.8x** [4.6x-63.4x] | 0.87 | 14.38 | 0.85 | 14.17 | 0.026 | 0.208 | `OK` |
| `t2_lotsizing_48` | 48 | 32 | **11.4x** [4.8x-27.5x] | 3.95 | 66.78 | 3.88 | 66.55 | 0.033 | 0.236 | `OK` |
| `t2_binpack_44` | 44 | 14 | **12.0x** [4.6x-22.7x] | 1.04 | 12.34 | 1.02 | 12.18 | 0.022 | 0.172 | `OK` |
| `t2_setcover_50` | 50 | 20 | **46.1x** [6.0x-113.5x] | 0.18 | 10.89 | 0.14 | 10.59 | 0.041 | 0.298 | `OK` |
| `t2_mad_g2_i8` | 34 | 38 | **46.8x** [33.1x-64.3x] | 0.21 | 9.69 | 0.15 | 9.41 | 0.050 | 0.286 | `OK` |
| `t2_mad_g3_i9` | 54 | 54 | **54.6x** [41.6x-62.9x] | 0.17 | 9.83 | 0.12 | 9.44 | 0.046 | 0.396 | `OK` |
| `t2_mad_g4_i12` | 84 | 72 | **27.0x** [22.2x-31.8x] | 0.45 | 11.44 | 0.32 | 10.84 | 0.120 | 0.598 | `OK` |
| `t2_mad_rand_g2_i8` | 34 | 38 | **9.1x** [3.1x-25.4x] | 3.89 | 44.84 | 3.81 | 44.59 | 0.038 | 0.278 | `OK` |
| `t2_mad_rand_g3_i9` | 54 | 54 | **6.6x** [1.3x-27.3x] | 17.18 | 159.23 | 17.11 | 158.80 | 0.059 | 0.426 | `OK` |
| `t3_mkp_200` | 200 | 8 | **4.1x** [3.1x-5.3x] | 23.66 | 110.78 | 23.51 | 110.20 | 0.084 | 0.591 | `OK` |
| `t3_cflp_300` | 300 | 34 | **31.4x** [7.2x-69.0x] | 6.39 | 244.45 | 6.27 | 243.58 | 0.113 | 0.883 | `OK` |
| `t3_lotsizing_504` | 504 | 336 | **2.5x** [1.4x-4.5x] | 78.76 | 156.36 | 78.54 | 154.50 | 0.220 | 1.864 | `OK` |
| `t3_sched_1000` | 1000 | 100 | **8.7x** [4.1x-14.6x] | 7.73 | 77.28 | 7.41 | 74.65 | 0.299 | 2.714 | `OK` |
| `t3_mad_g5_i20` | 145 | 95 | **32.8x** [25.6x-38.3x] | 0.54 | 18.37 | 0.42 | 17.22 | 0.123 | 1.044 | `OK` |
| `t3_mad_g6_i30` | 234 | 120 | **17.2x** [11.6x-23.5x] | 1.05 | 18.76 | 0.84 | 17.02 | 0.213 | 1.711 | `OK` |
| `t3_mad_g10_i100` | 1090 | 250 | **5.8x** [1.1x-13.9x] | 8.35 | 60.88 | 7.17 | 52.63 | 1.168 | 8.124 | `OK` |
| `t3_mad_g4_i1000` | 4036 | 1060 | **10.3x** [4.6x-24.1x] | 34.85 | 367.04 | 29.71 | 333.30 | 4.234 | 34.624 | `OK` |
<!-- END GENERATED:FULL_PIPELINE_TABLE -->

## 4. Scalar vs. `GOEXPERIMENT=simd` Build

Ratios are geometric means of per-trial `scalar / SIMD` solve times over the same instances, with 95% t-intervals on the log ratios. "Reachable" is a necessary condition only: the AVX2 `Dot64`/`Axpy64`/`Scale64` paths need a slice of length at least 32, which requires `n + m >= 32`.

<!-- BEGIN GENERATED:SIMD_SUMMARY -->
- **Negative controls** (`n + m < 32`, no AVX2 kernel can run): 5 of 8 have a 95% interval excluding 1. Observed shifts on these micro-models reflect binary code layout and run-to-run variance under `GOEXPERIMENT=simd`, not vector execution.
- **Instances where AVX2 can run**: 3 faster, 2 slower, 18 with no detectable effect, out of 23.
<!-- END GENERATED:SIMD_SUMMARY -->

<!-- BEGIN GENERATED:SIMD_EFFECT_TABLE -->
| Problem ID | `n + m` | AVX2 `Dot64`/`Axpy64` reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `t1_std_lp` | 6 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.98x [0.97x-1.00x] | 0.004 | 0.004 | 11 |
| `t1_std_lp_max` | 6 | no (control) | identical source | 0.98x [0.95x-1.00x] | 0.004 | 0.004 | 11 |
| `t1_std_mip` | 6 | no (control) | identical source | 0.99x [0.94x-1.05x] | 0.005 | 0.006 | 11 |
| `t1_mip_float_obj` | 6 | no (control) | identical source | 0.96x [0.87x-1.07x] | 0.004 | 0.004 | 11 |
| `t1_whiskas` | 11 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.96x [0.95x-0.97x] | 0.005 | 0.005 | 11 |
| `t1_furniture` | 5 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.96x [0.93x-0.99x] | 0.015 | 0.016 | 11 |
| `t1_knapsack_12` | 15 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.96x [0.94x-0.99x] | 0.100 | 0.102 | 11 |
| `t1_infeasible_mip` | 3 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.91x [0.85x-0.98x] | 0.000 | 0.000 | 11 |
| `t1_mad_g2_i4` | 60 | possible | no detectable effect | 1.01x [0.97x-1.06x] | 0.045 | 0.044 | 11 |
| `t1_mad_rand_g2_i4` | 60 | possible | no detectable effect | 1.07x [0.89x-1.30x] | 0.466 | 0.454 | 11 |
| `t2_mkp_30` | 36 | possible | no detectable effect | 1.01x [1.00x-1.03x] | 2.368 | 2.315 | 11 |
| `t2_mkp_50` | 58 | possible | no detectable effect | 1.01x [0.99x-1.02x] | 5.010 | 4.942 | 11 |
| `t2_cflp_36` | 47 | possible | no detectable effect | 1.00x [0.97x-1.02x] | 0.149 | 0.161 | 11 |
| `t2_cflp_49` | 62 | possible | no detectable effect | 1.02x [0.98x-1.06x] | 0.354 | 0.343 | 11 |
| `t2_gap_45` | 58 | possible | SIMD slower | 0.96x [0.94x-0.99x] | 0.849 | 0.880 | 11 |
| `t2_lotsizing_48` | 80 | possible | SIMD slower | 0.98x [0.96x-0.99x] | 3.883 | 4.099 | 11 |
| `t2_binpack_44` | 58 | possible | no detectable effect | 0.98x [0.95x-1.02x] | 1.017 | 1.002 | 11 |
| `t2_setcover_50` | 70 | possible | no detectable effect | 0.99x [0.96x-1.02x] | 0.144 | 0.150 | 11 |
| `t2_mad_g2_i8` | 72 | possible | SIMD faster | 1.18x [1.09x-1.28x] | 0.151 | 0.131 | 11 |
| `t2_mad_g3_i9` | 108 | possible | no detectable effect | 0.95x [0.88x-1.03x] | 0.121 | 0.135 | 11 |
| `t2_mad_g4_i12` | 156 | possible | SIMD faster | 1.13x [1.08x-1.19x] | 0.324 | 0.286 | 11 |
| `t2_mad_rand_g2_i8` | 72 | possible | no detectable effect | 1.02x [0.97x-1.07x] | 3.812 | 2.990 | 11 |
| `t2_mad_rand_g3_i9` | 108 | possible | no detectable effect | 1.01x [0.99x-1.03x] | 17.113 | 16.914 | 11 |
| `t3_mkp_200` | 208 | possible | SIMD faster | 1.06x [1.01x-1.12x] | 23.508 | 22.861 | 5 |
| `t3_cflp_300` | 334 | possible | no detectable effect | 0.97x [0.85x-1.11x] | 6.275 | 6.360 | 5 |
| `t3_lotsizing_504` | 840 | possible | no detectable effect | 0.99x [0.96x-1.02x] | 78.538 | 82.188 | 5 |
| `t3_sched_1000` | 1100 | possible | no detectable effect | 0.98x [0.95x-1.01x] | 7.408 | 7.585 | 5 |
| `t3_mad_g5_i20` | 240 | possible | no detectable effect | 0.86x [0.72x-1.02x] | 0.419 | 0.501 | 5 |
| `t3_mad_g6_i30` | 354 | possible | no detectable effect | 0.94x [0.79x-1.13x] | 0.835 | 0.850 | 5 |
| `t3_mad_g10_i100` | 1340 | possible | no detectable effect | 1.00x [0.89x-1.13x] | 7.169 | 7.546 | 5 |
| `t3_mad_g4_i1000` | 5096 | possible | no detectable effect | 1.04x [1.00x-1.08x] | 29.712 | 27.712 | 5 |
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
| `t1_std_mip` | **0.01** (1 / 0) | 0.01 (1 / 0) | 0.00 (1) | 0.01 (3) | 0.002 | 64.00 | 58.00 |
| `t1_mip_float_obj` | **0.00** (1 / 0) | 0.00 (1 / 0) | 0.00 (1) | 0.01 (3) | 0.002 | 64.95 | 58.90 |
| `t1_whiskas` | **0.01** (1 / 0) | 0.00 (1 / 0) | 0.00 (1) | 0.00 (1) | 0.003 | 0.52 | 0.52 |
| `t1_furniture` | **0.02** (1 / 0) | 0.01 (1 / 0) | 0.01 (1) | 0.01 (1) | 0.002 | 1075.00 | 1075.00 |
| `t1_knapsack_12` | **0.10** (1 / 8) | 0.12 (2 / 8) | 0.17 (18) | 0.25 (35) | 0.008 | 513.24 | 578.65 |
| `t1_infeasible_mip` | **0.00** (0 / 0) | 0.00 (0 / 0) | 0.00 (0) | 0.00 (0) | 0.001 | 0.00 | 1.50 |
| `t1_mad_g2_i4` | **0.05** (1 / 0) | 0.06 (1 / 0) | 0.08 (1) | 0.58 (4) | 0.088 | 2400.00 | 2400.00 |
| `t1_mad_rand_g2_i4` | **0.47** (2 / 0) | 0.57 (12 / 0) | 0.55 (12) | 0.79 (109) | 0.103 | 4601.00 | 4257.00 |
| `t2_mkp_30` | **2.37** (5 / 9) | 3.24 (40 / 9) | 1.21 (51) | 2.20 (61) | 0.031 | 1917.24 | 1966.92 |
| `t2_mkp_50` | **5.01** (1 / 4) | 15.03 (2 / 4) | 5.85 (118) | 5.44 (111) | 0.046 | 2620.01 | 2648.37 |
| `t2_cflp_36` | **0.15** (1 / 2) | 0.23 (3 / 2) | 0.18 (7) | 0.18 (7) | 0.026 | 801.17 | 781.97 |
| `t2_cflp_49` | **0.35** (1 / 10) | 0.71 (4 / 10) | 0.35 (9) | 0.33 (9) | 0.037 | 909.02 | 827.30 |
| `t2_gap_45` | **0.85** (1 / 9) | 0.42 (1 / 9) | 1.78 (41) | 2.10 (60) | 0.028 | 195.18 | 178.04 |
| `t2_lotsizing_48` | **3.88** (2 / 37) | 7.09 (25 / 37) | 3.39 (162) | 3.67 (199) | 0.062 | 2245.81 | 2052.34 |
| `t2_binpack_44` | **1.02** (2 / 6) | 1.45 (5 / 6) | 9.56 (772) | 28.64 (1941) | 0.028 | 30.32 | 29.30 |
| `t2_setcover_50` | **0.14** (1 / 6) | 0.35 (2 / 6) | 0.68 (6) | 0.64 (6) | 0.031 | 58.10 | 56.84 |
| `t2_mad_g2_i8` | **0.15** (1 / 0) | 0.90 (8 / 0) | 0.77 (8) | 0.82 (9) | 0.109 | 2400.00 | 2400.00 |
| `t2_mad_g3_i9` | **0.12** (1 / 0) | 0.14 (2 / 0) | 0.13 (2) | 2.75 (13) | 0.241 | 4800.00 | 4800.00 |
| `t2_mad_g4_i12` | **0.32** (1 / 0) | 3.34 (22 / 0) | 3.13 (22) | 5.68 (23) | 0.368 | 8000.00 | 8000.00 |
| `t2_mad_rand_g2_i8` | **3.81** (43 / 0) | 3.07 (112 / 0) | 3.00 (112) | 4.05 (45) | 0.156 | 5975.00 | 5894.00 |
| `t2_mad_rand_g3_i9` | **17.11** (196 / 0) | 32.63 (188 / 0) | 33.43 (188) | 84.15 (682) | 0.296 | 7720.00 | 6060.00 |
| `t3_mkp_200` | **23.51** (250 / 14) | 107.45 (1135 / 16) | 220.33 (5000, `NodeLimit`) | 204.68 (5000, `NodeLimit`) | 0.132 | 12906.80 | 12955.46 |
| `t3_cflp_300` | **6.27** (1 / 28) | 18.66 (54 / 34) | 9.22 (116) | 9.22 (118) | 0.174 | 2187.30 | 2081.53 |
| `t3_lotsizing_504` | **78.54** (2 / 206) | 117.87 (376 / 206) | 250.02 (2875, `TimeLimit`) | 250.08 (2963, `TimeLimit`) | 0.715 | 13120.44 | 10518.99 |
| `t3_sched_1000` | **7.41** (31 / 55) | 27.31 (87 / 53) | 250.11 (1751, `TimeLimit`) | 250.04 (1762, `TimeLimit`) | 0.232 | 46818.28 | 46971.09 |
| `t3_mad_g5_i20` | **0.42** (1 / 0) | 3.06 (17 / 0) | 3.61 (17) | 0.50 (1) | 0.635 | 12000.00 | 12000.00 |
| `t3_mad_g6_i30` | **0.84** (1 / 0) | 9.65 (58 / 0) | 8.16 (58) | 13.77 (74) | 1.540 | 16800.00 | 16800.00 |
| `t3_mad_g10_i100` | **7.17** (2 / 0) | 21.37 (25 / 0) | 19.91 (25) | 250.32 (161, `TimeLimit`) | 2.557 | 88000.00 | 88000.00 |
| `t3_mad_g4_i1000` | **29.71** (1 / 0) | 32.12 (2 / 0) | 30.65 (2) | 250.07 (9, `TimeLimit`) | 57.484 | 208000.00 | 208000.00 |
<!-- END GENERATED:FULL_CHECKPOINT_TABLE -->

## 6. Linear Sum Assignment (`goblin/assign` vs. `scipy.optimize.linear_sum_assignment`)

The 22-family synthetic Linear Sum Assignment corpus (`testdata/assign_corpus/manifest.json`; 11 randomized trials per family for Tiers 1-2 and 5 for Tier 3, 200 instances in total) compares pure-Go `assign.LinearSumFlat` against SciPy's C++ `rectangular_lsap` extension in warm state on bit-identical `float64` cost matrices, timing `linear_sum_assignment` without post-solve NumPy array gather overhead.

### 6.1 Aggregate LSAP Tier Summary

<!-- BEGIN GENERATED:ASSIGN_TIER_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `SciPy Solve / goblin` GeoMean [Clustered 95% CI] | Pooled Trial `SciPy Solve / goblin` | Equal-Family `SciPy Total / goblin` | `goblin` Solve Trial (Med) Sum (ms) | SciPy Solve Trial (Med) Sum (ms) | Per-Instance `SciPy Solve / goblin` Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Micro/Small (`N <= 32`) | 6 (66) | **1.51x** [1.16x-1.97x] | 1.51x | 4.46x | 0.211 (0.0193) | 0.309 (0.0280) | 1.48x [1.01x-10.53x] |
| Tier 2: Medium / Target p90 (`64 <= N <= 256`) | 9 (99) | **2.92x** [1.83x-4.66x] | 2.92x | 2.92x | 9.025 (0.790) | 31.567 (2.853) | 2.54x [1.07x-15.56x] |
| Tier 3: Large Tail (`500 <= N <= 2000`) | 7 (35) | **2.76x** [1.81x-4.22x] | 2.76x | 3.49x | 218.336 (44.846) | 894.100 (180.287) | 2.46x [1.40x-6.09x] |
| Square families ($m = n$) | 16 (146) | **2.70x** [1.99x-3.67x] | 2.66x | 3.71x | 222.891 (44.817) | 915.500 (181.291) | 2.16x [1.05x-15.56x] |
| Rectangular families ($m \neq n$, wide and tall) | 6 (54) | **1.74x** [1.23x-2.45x] | 1.63x | 2.90x | 4.681 (0.838) | 10.476 (1.877) | 1.87x [1.01x-2.54x] |
| Degenerate / structured (ties, rank-1, geometric, sparse) | 7 (65) | **2.24x** [1.12x-4.46x] | 2.37x | 2.79x | 35.255 (6.129) | 62.536 (10.466) | 1.81x [1.05x-15.56x] |
| **All 22 synthetic LSAP families** | 22 (200) | **2.40x** [1.88x-3.06x] | 2.33x | 3.47x | 227.572 (45.655) | 925.975 (183.168) | 1.98x [1.01x-15.56x] |
<!-- END GENERATED:ASSIGN_TIER_SUMMARY_TABLE -->

### 6.2 Full 22-Family LSAP Pipeline Comparison

<!-- BEGIN GENERATED:ASSIGN_PIPELINE_TABLE -->
| Problem ID | Shape ($m \times n$) | Family | Paired `SciPy Solve / goblin` | GoSolve Med (ms) | SciPySolve Med (ms) | GoTotal Med (ms) | SciPyTotal Med (ms) | Go Solve Mean $\pm$ SD (ms) | SciPy Solve Mean $\pm$ SD (ms) | Trial 0 Obj | Parity |
| :--- | :---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `a1_canon_4x4` | $4 \times 4$ | `canonical` | **2.25x** | 0.0004 | 0.0009 | 0.0005 | 0.0122 | $0.0005 \pm 0.0001$ | $0.0011 \pm 0.0007$ | 275.00 | `OK` |
| `a1_unif_10x10` | $10 \times 10$ | `uniform` | **1.46x** | 0.0016 | 0.0023 | 0.0018 | 0.0100 | $0.0016 \pm 0.0003$ | $0.0023 \pm 0.0005$ | 18107.93 | `OK` |
| `a1_ties_20x20` | $20 \times 20$ | `integer_ties` | **1.69x** | 0.0036 | 0.0061 | 0.0045 | 0.0149 | $0.0035 \pm 0.0008$ | $0.0061 \pm 0.0016$ | 4.00 | `OK` |
| `a1_wide_16x32` | $16 \times 32$ | `wide` | **1.14x** | 0.0036 | 0.0039 | 0.0048 | 0.0137 | $0.0034 \pm 0.0006$ | $0.0038 \pm 0.0008$ | 5044.66 | `OK` |
| `a1_tall_32x16` | $32 \times 16$ | `tall` | **1.18x** | 0.0037 | 0.0042 | 0.0052 | 0.0143 | $0.0037 \pm 0.0008$ | $0.0043 \pm 0.0008$ | 2840.65 | `OK` |
| `a1_sparse_24x24` | $24 \times 24$ | `sparse` | **1.61x** | 0.0064 | 0.0106 | 0.0113 | 0.0313 | $0.0065 \pm 0.0017$ | $0.0104 \pm 0.0019$ | 2261.00 | `OK` |
| `a2_unif_64x64` | $64 \times 64$ | `uniform` | **2.64x** | 0.0278 | 0.0674 | 0.0339 | 0.0934 | $0.0261 \pm 0.0066$ | $0.0672 \pm 0.0104$ | 16825.55 | `OK` |
| `a2_unif_100x100` | $100 \times 100$ | `uniform` | **3.19x** | 0.0530 | 0.174 | 0.0733 | 0.222 | $0.0544 \pm 0.0100$ | $0.173 \pm 0.0254$ | 15794.03 | `OK` |
| `a2_ties_100x100` | $100 \times 100$ | `integer_ties` | **2.03x** | 0.0470 | 0.0894 | 0.0686 | 0.138 | $0.0451 \pm 0.0034$ | $0.0921 \pm 0.0134$ | 1.00 | `OK` |
| `a2_geom_100x100` | $100 \times 100$ | `geometric` | **1.57x** | 0.139 | 0.214 | 0.157 | 0.249 | $0.149 \pm 0.0473$ | $0.228 \pm 0.0453$ | 610058.93 | `OK` |
| `a2_rank1_100x100` | $100 \times 100$ | `rank1` | **12.04x** | 0.0591 | 0.652 | 0.0745 | 0.724 | $0.0556 \pm 0.0091$ | $0.662 \pm 0.0217$ | 20173201.47 | `OK` |
| `a2_wide_80x200` | $80 \times 200$ | `wide` | **2.03x** | 0.0353 | 0.0676 | 0.0612 | 0.144 | $0.0344 \pm 0.0031$ | $0.0698 \pm 0.0074$ | 3410.92 | `OK` |
| `a2_tall_200x80` | $200 \times 80$ | `tall` | **1.86x** | 0.0400 | 0.0756 | 0.0644 | 0.149 | $0.0423 \pm 0.0098$ | $0.0772 \pm 0.0062$ | 4329.48 | `OK` |
| `a2_max_128x128` | $128 \times 128$ | `maximize` | **3.41x** | 0.0796 | 0.274 | 0.108 | 0.351 | $0.0818 \pm 0.0112$ | $0.279 \pm 0.0350$ | 1233885.41 | `OK` |
| `a2_unif_256x256` | $256 \times 256$ | `uniform` | **3.71x** | 0.309 | 1.238 | 0.442 | 1.624 | $0.332 \pm 0.0581$ | $1.222 \pm 0.118$ | 14858.73 | `OK` |
| `a3_unif_500x500` | $500 \times 500$ | `uniform` | **3.76x** | 1.313 | 4.952 | 1.704 | 7.573 | $1.359 \pm 0.206$ | $5.082 \pm 0.351$ | 16720.22 | `OK` |
| `a3_ties_500x500` | $500 \times 500$ | `integer_ties` | **1.65x** | 0.883 | 1.431 | 1.449 | 4.009 | $0.876 \pm 0.0575$ | $1.447 \pm 0.0492$ | 0.00 | `OK` |
| `a3_geom_500x500` | $500 \times 500$ | `geometric` | **1.62x** | 4.991 | 8.063 | 5.259 | 8.893 | $5.604 \pm 2.212$ | $8.864 \pm 2.583$ | 1396753.69 | `OK` |
| `a3_wide_250x1000` | $250 \times 1000$ | `wide` | **2.41x** | 0.349 | 0.777 | 0.712 | 3.639 | $0.336 \pm 0.0250$ | $0.809 \pm 0.0572$ | 2515.07 | `OK` |
| `a3_tall_1000x250` | $1000 \times 250$ | `tall` | **2.27x** | 0.406 | 0.949 | 0.809 | 3.706 | $0.416 \pm 0.0200$ | $0.945 \pm 0.0345$ | 2394.37 | `OK` |
| `a3_unif_1000x1000` | $1000 \times 1000$ | `uniform` | **4.76x** | 5.616 | 26.937 | 7.525 | 35.373 | $5.747 \pm 0.408$ | $27.361 \pm 2.094$ | 16203.23 | `OK` |
| `a3_unif_2000x2000` | $2000 \times 2000$ | `uniform` | **4.63x** | 31.288 | 137.178 | 37.885 | 179.253 | $29.329 \pm 4.951$ | $134.312 \pm 7.888$ | 16450.52 | `OK` |
<!-- END GENERATED:ASSIGN_PIPELINE_TABLE -->

### 6.3 LSAP Scalar vs. `GOEXPERIMENT=simd` (`AllAbsLE64`, `MinReducedSkip64`, `InitReducedRow64`, and `Min2ReducedRow64`)

<!-- BEGIN GENERATED:ASSIGN_SIMD_SUMMARY -->
- **Negative controls** (`max(rows, cols) < 32` with no `>= 8x8` tall transpose and either fused square `Minimize` non-sparse path or `rows * cols < 32`, so no AVX2 kernel runs): 1 of 3 have a 95% interval excluding 1.
- **Instances where AVX2 kernels run** (`max(rows, cols) >= 32`, tall `rows > cols` with `>= 8x8`, or fallback `AllAbsLE64`/`ValidateAndNegate64` at `rows * cols >= 32`): 17 faster, 0 slower, 2 with no detectable effect, out of 19.
<!-- END GENERATED:ASSIGN_SIMD_SUMMARY -->

<!-- BEGIN GENERATED:ASSIGN_SIMD_TABLE -->
| Problem ID | Shape ($m \times n$) | `max(m, n)` | AVX2 kernels reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | :---: | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `a1_canon_4x4` | $4 \times 4$ | 4 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.96x [0.93x-0.99x] | 0.0004 | 0.0005 | 11 |
| `a1_unif_10x10` | $10 \times 10$ | 10 | no (control) | identical source | 1.03x [0.98x-1.08x] | 0.0016 | 0.0016 | 11 |
| `a1_ties_20x20` | $20 \times 20$ | 20 | no (control) | identical source | 0.98x [0.94x-1.02x] | 0.0036 | 0.0037 | 11 |
| `a1_wide_16x32` | $16 \times 32$ | 32 | possible | SIMD faster | 1.08x [1.06x-1.09x] | 0.0036 | 0.0033 | 11 |
| `a1_tall_32x16` | $32 \times 16$ | 32 | possible | SIMD faster | 1.17x [1.13x-1.21x] | 0.0037 | 0.0031 | 11 |
| `a1_sparse_24x24` | $24 \times 24$ | 24 | possible | no detectable effect | 0.97x [0.93x-1.01x] | 0.0064 | 0.0067 | 11 |
| `a2_unif_64x64` | $64 \times 64$ | 64 | possible | no detectable effect | 1.14x [0.90x-1.45x] | 0.0278 | 0.0221 | 11 |
| `a2_unif_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.37x [1.25x-1.50x] | 0.0530 | 0.0406 | 11 |
| `a2_ties_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.55x [1.31x-1.82x] | 0.0470 | 0.0287 | 11 |
| `a2_geom_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.68x [1.56x-1.82x] | 0.139 | 0.0804 | 11 |
| `a2_rank1_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.23x [1.18x-1.28x] | 0.0591 | 0.0468 | 11 |
| `a2_wide_80x200` | $80 \times 200$ | 200 | possible | SIMD faster | 1.28x [1.25x-1.31x] | 0.0353 | 0.0270 | 11 |
| `a2_tall_200x80` | $200 \times 80$ | 200 | possible | SIMD faster | 1.39x [1.24x-1.56x] | 0.0400 | 0.0298 | 11 |
| `a2_max_128x128` | $128 \times 128$ | 128 | possible | SIMD faster | 1.37x [1.20x-1.56x] | 0.0796 | 0.0558 | 11 |
| `a2_unif_256x256` | $256 \times 256$ | 256 | possible | SIMD faster | 1.55x [1.48x-1.63x] | 0.309 | 0.203 | 11 |
| `a3_unif_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 1.76x [1.50x-2.06x] | 1.313 | 0.757 | 5 |
| `a3_ties_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.34x [2.13x-2.56x] | 0.883 | 0.384 | 5 |
| `a3_geom_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.55x [2.40x-2.71x] | 4.991 | 1.966 | 5 |
| `a3_wide_250x1000` | $250 \times 1000$ | 1000 | possible | SIMD faster | 1.73x [1.45x-2.05x] | 0.349 | 0.201 | 5 |
| `a3_tall_1000x250` | $1000 \times 250$ | 1000 | possible | SIMD faster | 1.61x [1.54x-1.68x] | 0.406 | 0.249 | 5 |
| `a3_unif_1000x1000` | $1000 \times 1000$ | 1000 | possible | SIMD faster | 1.68x [1.53x-1.85x] | 5.616 | 3.415 | 5 |
| `a3_unif_2000x2000` | $2000 \times 2000$ | 2000 | possible | SIMD faster | 1.55x [1.43x-1.68x] | 31.288 | 18.843 | 5 |
<!-- END GENERATED:ASSIGN_SIMD_TABLE -->

## 7. Production Binary Footprint and Linker Dead-Code Elimination

Standalone `CGO_ENABLED=0` binaries compiled across the four canonical `goblin/assign` and `goblin` build profiles (`bench/results/goblin_binary_size.json`), verifying that unreferenced `WithCertified`, `WithVIPRTrace`, `encoding/json`, and (in `goblin/assign`) `math/big` symbols are eliminated by the Go linker:

<!-- BEGIN GENERATED:BINARY_SIZE_TABLE -->
| Profile | Default Raw / Stripped (KiB) | `GOEXPERIMENT=simd` Raw / Stripped (KiB) | Stripped Delta vs. Default | `goblin` Text (KiB) | `math/big` Syms | `encoding/json` Syms | `VIPR` Syms | `Certif` Syms |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `assign` default (`LinearSum` + `SolveInto`) | 2822.8 / **1768.2** | 2858.1 / **1832.2** | baseline | 118.7 | `0` | `0` | `0` | `0` |
| `assign` certified (`+ assign.WithCertified(true)`) | 2942.9 / **1844.2** | 2980.7 / **1916.2** | +76.0 KiB (+4.3%) | 177.2 | `0` | `0` | `0` | `17` |
| `goblin` default (`Model.Solve`, `DefaultOptions`) | 5934.0 / **3788.2** | 5812.2 / **3804.2** | baseline | 1173.7 | `130` | `0` | `0` | `0` |
| `goblin` certified + VIPR (`+ WithCertified + WithVIPRTrace`) | 7475.8 / **4828.2** | 7330.4 / **4848.2** | +1040.0 KiB (+27.5%) | 1789.9 | `159` | `0` | `236` | `22` |
<!-- END GENERATED:BINARY_SIZE_TABLE -->

## 8. Combinatorial Group-Item Allocation (Automatic `Model.Solve` Dispatch vs. Pure Branch-and-Cut)

The 13-family combinatorial MAD corpus (`testdata/mad_corpus/manifest.json`; 131 randomized trials across the `pmad_base_g10_i2` base instance with exact Trial-0 optimum `24137`, 8 PMAD families across $G \in \{6, 10, 20\}$, $I \in \{4..12\}$, and $\lambda \in \{0.25, 1.0\}$, plus 4 random-weight controls) evaluates default `Model.Solve` (automatic algebraic MAD detection routed to `internal/mad`, alongside internal `StrategyDP` and `StrategyBruteForce` breakdowns when DFS states are at most `250,000`) against 250 ms-capped pure Branch-and-Cut (`WithCombinatorialSearch(false)` on `BackendGo`, in-process `BackendCBC`, and Python `PuLP + CBC` subprocess execution) with `1e-9` combinatorial parity and `[BestBound, Incumbent]` containment.

### 8.1 Aggregate Combinatorial MAD Summary

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Auto Trial (Med) Sum (ms) | DP Trial (Med) Sum (ms) | DFS Trial (Med) Sum (ms) | MILP Go Trial (Med) Sum (ms) [Opt] | In-Process CBC Trial (Med) Sum (ms) [Opt] | Python PuLP+CBC Trial (Med) Sum (ms) [Opt] | Equal-Family `MILP Go / Auto` [95% CI] | Equal-Family `CBC / Auto` [95% CI] | Equal-Family `Python / Auto` [95% CI] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| PMAD base (`G = 10, I = 2`) | 1 (11) | 0.372 (0.0334) | 0.102 (0.0092) | 1.012 (0.0901) | 910.9 (16.2) [8/11] | 717.8 (64.2) [11/11] | 1594.8 (178.0) [11/11] | **820.5x** | **1753.5x** | **3537.7x** |
| PMAD small & medium (`I <= 10`) | 6 (66) | 96.505 (8.765) | 94.337 (8.584) | 384.318 (35.057) [2/6] | 15638.1 (1500.6) [9/66] | 12672.4 (1162.4) [29/66] | 15966.4 (1454.4) [23/66] | **439.5x** [79.6x-2426.6x] | **315.0x** [83.9x-1182.2x] | **444.8x** [90.8x-2178.8x] |
| PMAD large (`I = 12`) | 2 (10) | 301.325 (60.324) | 300.040 (59.617) | skip (>250k) | 2502.1 (500.4) [0/10] | 2542.7 (508.4) [0/10] | 2755.0 (551.4) [0/10] | **8.9x** [0.1x-1083.9x] | **9.0x** [0.1x-979.8x] | **9.8x** [0.1x-769.1x] |
| Random-weight MAD controls (`I <= 12`) | 4 (44) | 4.871 (0.443) | 4.184 (0.377) | 290.600 (26.149) | 2199.1 (257.4) [39/44] | 3847.8 (369.1) [35/44] | 4964.8 (502.5) [34/44] | **123.0x** [22.3x-678.7x] | **606.4x** [289.4x-1270.7x] | **1177.5x** [539.5x-2569.8x] |
| **All 13 combinatorial MAD families** | 13 (131) | 403.073 (69.565) | 398.663 (68.587) | 675.930 (61.296) [7/13] | 21250.1 (2274.6) [56/131] | 19780.7 (2104.1) [75/131] | 25281.1 (2686.3) [68/131] | **171.1x** [54.7x-534.9x] | **254.7x** [86.7x-748.0x] | **391.4x** [114.8x-1334.1x] |
<!-- END GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->

### 8.2 Full 13-Family Combinatorial MAD Pipeline Comparison

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
| Problem ID | $G \times I \times T$ | $\lambda$ | Auto Strategy | Auto Med (ms) | DP Med (ms) | DFS Med (ms) | MILP Go 250 ms | In-Process CBC 250 ms | Python PuLP+CBC 250 ms | Trial 0 Obj | Parity |
| :--- | :---: | ---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `pmad_base_g10_i2` | $10 \times 2 \times 6$ | 1.00 | `DP` | 0.0334 | 0.0092 | 0.0901 | 16.20 (8/11 opt) | 64.19 (`Optimal`) | 177.97 (`Optimal`) | 24137.0 | `OK` |
| `pmad_g6_i6_lam025` | $6 \times 6 \times 6$ | 0.25 | `DP` | 0.109 | 0.0854 | 26.534 | 250.03 (5/11 opt) | 98.56 (`Optimal`) | 175.61 (`Optimal`) | 13259.5 | `OK` |
| `pmad_g6_i10_lam10` | $6 \times 10 \times 6$ | 1.00 | `DP` | 2.824 | 2.799 | skip (>250k) | 250.08 (`TimeLimit`) | 252.04 (1/11 opt) | 274.02 (`TimeLimit`) | 14018.0 | `OK` |
| `pmad_g6_i12_lam025` | $6 \times 12 \times 6$ | 0.25 | `DP` | 19.264 | 19.045 | skip (>250k) | 250.06 (`TimeLimit`) | 251.50 (`TimeLimit`) | 266.10 (`TimeLimit`) | 9787.0 | `OK` |
| `pmad_g10_i4_lam025` | $10 \times 4 \times 6$ | 0.25 | `DP` | 0.0624 | 0.0329 | 8.523 | 250.05 (4/11 opt) | 52.65 (`Optimal`) | 152.42 (`Optimal`) | 23954.0 | `OK` |
| `pmad_g10_i8_lam10` | $10 \times 8 \times 6$ | 1.00 | `DP` | 0.749 | 0.707 | skip (>250k) | 250.11 (`TimeLimit`) | 252.75 (4/11 opt) | 281.78 (`TimeLimit`) | 21928.0 | `OK` |
| `pmad_g10_i10_lam025` | $10 \times 10 \times 6$ | 0.25 | `DP` | 4.721 | 4.700 | skip (>250k) | 250.19 (`TimeLimit`) | 252.30 (1/11 opt) | 283.90 (1/11 opt) | 22570.0 | `OK` |
| `pmad_g20_i6_lam10` | $20 \times 6 \times 6$ | 1.00 | `DP` | 0.299 | 0.259 | skip (>250k) | 250.16 (`TimeLimit`) | 254.11 (1/11 opt) | 286.62 (`TimeLimit`) | 43530.0 | `OK` |
| `pmad_g20_i12_lam10` | $20 \times 12 \times 6$ | 1.00 | `DP` | 41.060 | 40.572 | skip (>250k) | 250.32 (`TimeLimit`) | 256.88 (`TimeLimit`) | 285.35 (`TimeLimit`) | 38256.0 | `OK` |
| `mad_comb_rand_g2_i4` | $2 \times 4 \times 6$ | 0.00 | `BruteForce` | 0.0149 | 0.0037 | 0.0022 | 0.50 (`Optimal`) | 10.49 (`Optimal`) | 33.59 (`Optimal`) | 4601.0 | `OK` |
| `mad_comb_rand_g2_i8` | $2 \times 8 \times 6$ | 0.00 | `BruteForce` | 0.0354 | 0.0305 | 0.0184 | 3.05 (`Optimal`) | 12.23 (`Optimal`) | 43.97 (`Optimal`) | 5975.0 | `OK` |
| `mad_comb_rand_g3_i9` | $3 \times 9 \times 6$ | 0.00 | `DP` | 0.0654 | 0.0431 | 0.247 | 16.81 (`Optimal`) | 95.42 (`Optimal`) | 161.72 (`Optimal`) | 7720.0 | `OK` |
| `mad_comb_rand_g4_i12` | $4 \times 12 \times 6$ | 0.00 | `DP` | 0.327 | 0.300 | 25.881 | 237.08 (6/11 opt) | 250.99 (2/11 opt) | 263.26 (1/11 opt) | 7905.0 | `OK` |
<!-- END GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
