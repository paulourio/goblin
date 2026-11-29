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
- **Unified telemetry source**: fingerprint `5dfbbb28b591caeb` (working tree on top of commit `4b5242e4e34146fccd8fb55dcfb892855b7a8ef4`), Go toolchains default `go1.27.3-X:nodwarf5` and SIMD `go1.27.3-X:simd`, Linux kernel `6.18.64-gentoo-r1-x86_64`; the documentation gate rejects any telemetry file whose commit, fingerprint, toolchain SIMD mode, or kernel differs.
- **CPU affinity**: goblin `4`; Python + CBC `4`; Python + SciPy `4`.
- **Python MILP reference**: PuLP `4.2.0`, `CBC devel (git:c1c171ec)` (`cbc`, SHA-256 `0be2af228dd0056d`, `ratioGap=1e-6`, `allowableGap=1e-6`).
- **Python LSAP reference**: SciPy `1.18.1` (`scipy.optimize.linear_sum_assignment`, C++ `rectangular_lsap`), NumPy `2.5.4`.
- **CBC subprocess spawn floor**: 8.20 ms median on a 1-variable MILP and 7.64 ms median on a 1-variable LP (measured separately for provenance; summary tables report unadjusted wall times and paired ratios without floor subtraction).
- **goblin `WithCBC()` backend**: COIN-OR CBC/CLP `devel` (commit `c1c171ec`, vendored in `third_party/Cbc` and built with `-O3 -DNDEBUG`), linked in-process through `cgo` when built with `-tags cbc` (`gb.WithCBC()`). Both Python `PuLP + CBC` and in-process `BackendCBC` run the same `c1c171ec` solver stack at matching `1e-6` relative and absolute MIP gap tolerances; untouched default settings map `MaxCutPasses` to `passC = 30` on `BackendCBC`, neither backend caps nodes by default, and both honor explicit `WithMaxNodes` and `WithMaxCutPasses` overrides.
<!-- END GENERATED:PROVENANCE -->

## 2. Aggregate Workload Tier Summary

Tier 1 micro-models are dominated by Python subprocess spawn overhead, and the planted-gap MAD family is constructed so that root heuristics close the gap without branching; the bold row isolates solver-dominated Tier 2 and Tier 3 non-planted MILPs across paired trial instances.

<!-- BEGIN GENERATED:TIER_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `Py / Go` GeoMean [Clustered 95% CI] | Pooled Trial `Py / Go` | Equal-Family `Go / CBC` | `Go` Trial (Med) Sum (ms) | `CBC` Trial (Med) Sum (ms) | `Py` Trial (Med) Sum (ms) | Per-Instance `Py / Go` Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Canonical micro-models (`N <= 26`, spawn-dominated) | 10 (110) | **434.48x** [189.37x-996.82x] | 434.48x | 0.05x | 9.1 (0.8) | 157.5 (14.9) | 1240.2 (116.0) | 647.53x [41.97x-3093.28x] |
| Tier 2: Target p90 MILPs (`30 <= N <= 84`) | 13 (143) | **20.26x** [12.18x-33.70x] | 20.26x | 0.18x | 563.1 (36.7) | 1789.6 (159.6) | 4662.1 (453.6) | 25.17x [1.35x-186.56x] |
| Tier 3: Large tail MILPs (`145 <= N <= 4036`) | 8 (40) | **9.66x** [4.52x-20.65x] | 9.66x | 0.27x | 935.3 (173.0) | 2663.8 (540.6) | 6556.4 (1131.0) | 9.54x [1.05x-58.04x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **12.71x** [7.43x-21.74x] | 14.11x | 0.22x | 1159.4 (159.9) | 3041.6 (396.3) | 7224.7 (1050.9) | 13.58x [1.35x-186.56x] |
| Tier 3 non-MAD MILPs | 4 (20) | **7.22x** [1.26x-41.45x] | 7.22x | 0.30x | 605.8 (124.0) | 1312.7 (241.7) | 2959.8 (632.9) | 5.07x [1.38x-58.04x] |
| Planted-gap MAD family (zero root LP gap by design) | 8 (64) | **27.59x** [11.92x-63.89x] | 36.65x | 0.17x | 339.9 (49.9) | 1424.6 (305.1) | 4115.2 (544.7) | 38.36x [1.05x-169.76x] |
| Random-weight MAD (negative controls) | 3 (33) | **16.52x** [0.78x-350.37x] | 16.52x | 0.19x | 329.5 (21.5) | 998.2 (100.4) | 2382.8 (265.7) | 15.81x [1.35x-115.35x] |
| All non-planted families (Tiers 1-3) | 23 (229) | **53.33x** [21.67x-131.24x] | 65.77x | 0.12x | 1167.6 (160.6) | 3186.3 (410.0) | 8343.6 (1155.9) | 45.24x [1.35x-3093.28x] |
| All 31 synthetic corpus families | 31 (293) | **44.99x** [22.65x-89.37x] | 57.88x | 0.13x | 1507.5 (210.5) | 4610.8 (715.1) | 12458.8 (1700.6) | 42.56x [1.05x-3093.28x] |
<!-- END GENERATED:TIER_SUMMARY_TABLE -->

### 2.1 Pure-Go vs. In-Process C++ CBC Aggregate Summary

Comparing `BackendGo` directly against in-process `BackendCBC` removes Python MPS formatting and subprocess spawn overhead across the same five workload subsets:

<!-- BEGIN GENERATED:CBC_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `BackendCBC / BackendGo` Total [Clustered 95% CI] | Equal-Family `BackendCBC / BackendGo` Solve [Clustered 95% CI] | `BackendGo` Trial (Med) Sum (ms) | `BackendCBC` Trial (Med) Sum (ms) | Per-Instance `CBC / Go` Total Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Micro-models (`N <= 26`) | 10 (110) | **21.45x** [8.72x-52.79x] | **41.71x** [13.44x-129.43x] | 9.1 (0.8) | 157.5 (14.9) | 16.94x [2.54x-142.95x] |
| Tier 2: Medium MILPs (`30 <= N <= 84`) | 13 (143) | **5.59x** [4.13x-7.56x] | **6.22x** [4.36x-8.88x] | 563.1 (36.7) | 1789.6 (159.6) | 5.80x [0.58x-44.44x] |
| Tier 3: Large MILPs (`145 <= N <= 4036`) | 8 (40) | **3.76x** [2.12x-6.66x] | **4.19x** [2.25x-7.82x] | 935.3 (173.0) | 2663.8 (540.6) | 3.83x [0.40x-14.43x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **4.65x** [3.18x-6.80x] | **4.91x** [3.24x-7.44x] | 1159.4 (159.9) | 3041.6 (396.3) | 5.39x [0.58x-44.44x] |
| All 31 synthetic families | 31 (293) | **7.78x** [5.19x-11.67x] | **10.38x** [6.18x-17.43x] | 1507.5 (210.5) | 4610.8 (715.1) | 7.16x [0.40x-142.95x] |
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
| `t1_std_lp` | 3 | 3 | **731.4x** [388.6x-997.5x] | 0.01 | 8.04 | 0.00 | 7.97 | 0.006 | 0.078 | `OK` |
| `t1_std_lp_max` | 3 | 3 | **743.1x** [504.2x-1113.3x] | 0.01 | 7.70 | 0.00 | 7.60 | 0.005 | 0.074 | `OK` |
| `t1_std_mip` | 3 | 3 | **742.9x** [567.1x-1060.7x] | 0.01 | 9.09 | 0.01 | 9.01 | 0.006 | 0.076 | `OK` |
| `t1_mip_float_obj` | 3 | 3 | **1102.2x** [912.5x-1238.4x] | 0.01 | 8.88 | 0.00 | 8.81 | 0.003 | 0.076 | `OK` |
| `t1_whiskas` | 6 | 5 | **645.8x** [490.5x-763.1x] | 0.01 | 7.80 | 0.01 | 7.70 | 0.006 | 0.101 | `OK` |
| `t1_furniture` | 2 | 3 | **320.6x** [87.2x-1254.9x] | 0.02 | 9.12 | 0.02 | 9.05 | 0.004 | 0.069 | `OK` |
| `t1_knapsack_12` | 12 | 3 | **109.3x** [54.1x-320.7x] | 0.11 | 10.58 | 0.11 | 10.47 | 0.009 | 0.108 | `OK` |
| `t1_infeasible_mip` | 2 | 1 | **2705.7x** [2220.3x-3093.3x] | 0.00 | 7.74 | 0.00 | 7.68 | 0.003 | 0.066 | `OK` |
| `t1_mad_g2_i4` | 26 | 34 | **130.4x** [68.8x-169.8x] | 0.08 | 10.98 | 0.05 | 10.73 | 0.029 | 0.246 | `OK` |
| `t1_mad_rand_g2_i4` | 26 | 34 | **67.5x** [42.0x-115.3x] | 0.51 | 36.09 | 0.48 | 35.85 | 0.028 | 0.249 | `OK` |
| `t2_mkp_30` | 30 | 6 | **10.2x** [5.1x-15.4x] | 2.46 | 29.83 | 2.44 | 29.65 | 0.024 | 0.187 | `OK` |
| `t2_mkp_50` | 50 | 8 | **5.2x** [2.6x-30.6x] | 5.42 | 18.71 | 5.38 | 18.42 | 0.034 | 0.277 | `OK` |
| `t2_cflp_36` | 36 | 11 | **59.9x** [25.2x-186.6x] | 0.18 | 11.01 | 0.16 | 10.81 | 0.021 | 0.198 | `OK` |
| `t2_cflp_49` | 49 | 13 | **33.6x** [19.2x-95.9x] | 0.42 | 11.81 | 0.38 | 11.58 | 0.032 | 0.230 | `OK` |
| `t2_gap_45` | 45 | 13 | **19.8x** [4.6x-66.3x] | 0.91 | 15.83 | 0.89 | 15.61 | 0.030 | 0.222 | `OK` |
| `t2_lotsizing_48` | 48 | 32 | **12.1x** [5.3x-28.9x] | 4.09 | 73.04 | 4.04 | 72.79 | 0.038 | 0.257 | `OK` |
| `t2_binpack_44` | 44 | 14 | **14.2x** [5.7x-27.8x] | 1.05 | 15.21 | 1.03 | 15.00 | 0.024 | 0.215 | `OK` |
| `t2_setcover_50` | 50 | 20 | **43.3x** [6.7x-114.5x] | 0.31 | 12.88 | 0.24 | 12.53 | 0.046 | 0.336 | `OK` |
| `t2_mad_g2_i8` | 34 | 38 | **60.9x** [56.8x-68.1x] | 0.17 | 10.68 | 0.13 | 10.35 | 0.038 | 0.316 | `OK` |
| `t2_mad_g3_i9` | 54 | 54 | **43.7x** [17.6x-65.2x] | 0.25 | 11.72 | 0.17 | 11.27 | 0.077 | 0.451 | `OK` |
| `t2_mad_g4_i12` | 84 | 72 | **34.5x** [31.7x-38.5x] | 0.39 | 13.24 | 0.31 | 12.59 | 0.081 | 0.660 | `OK` |
| `t2_mad_rand_g2_i8` | 34 | 38 | **9.6x** [3.6x-26.3x] | 3.12 | 50.65 | 3.08 | 50.33 | 0.050 | 0.324 | `OK` |
| `t2_mad_rand_g3_i9` | 54 | 54 | **6.9x** [1.4x-29.2x] | 17.91 | 178.97 | 17.78 | 178.43 | 0.067 | 0.467 | `OK` |
| `t3_mkp_200` | 200 | 8 | **4.2x** [3.3x-5.3x] | 24.11 | 121.84 | 24.03 | 121.19 | 0.087 | 0.644 | `OK` |
| `t3_cflp_300` | 300 | 34 | **30.8x** [7.7x-58.0x] | 6.52 | 263.83 | 6.40 | 262.90 | 0.119 | 0.949 | `OK` |
| `t3_lotsizing_504` | 504 | 336 | **2.4x** [1.4x-4.3x] | 84.97 | 163.33 | 84.72 | 161.39 | 0.277 | 1.962 | `OK` |
| `t3_sched_1000` | 1000 | 100 | **8.6x** [3.9x-14.5x] | 8.43 | 83.95 | 8.06 | 81.02 | 0.353 | 2.901 | `OK` |
| `t3_mad_g5_i20` | 145 | 95 | **29.5x** [20.3x-38.2x] | 0.62 | 19.47 | 0.46 | 18.30 | 0.134 | 1.077 | `OK` |
| `t3_mad_g6_i30` | 234 | 120 | **16.5x** [9.8x-24.1x] | 1.08 | 20.68 | 0.86 | 18.84 | 0.381 | 1.831 | `OK` |
| `t3_mad_g10_i100` | 1090 | 250 | **5.7x** [1.1x-14.1x] | 9.20 | 65.36 | 8.04 | 56.57 | 1.270 | 8.816 | `OK` |
| `t3_mad_g4_i1000` | 4036 | 1060 | **10.1x** [4.4x-23.9x] | 38.08 | 392.52 | 31.78 | 353.39 | 4.770 | 37.780 | `OK` |
<!-- END GENERATED:FULL_PIPELINE_TABLE -->

## 4. Scalar vs. `GOEXPERIMENT=simd` Build

Ratios are geometric means of per-trial `scalar / SIMD` solve times over the same instances, with 95% t-intervals on the log ratios. "Reachable" is a necessary condition only: the AVX2 `Dot64`/`Axpy64`/`Scale64` paths need a slice of length at least 32, which requires `n + m >= 32`.

<!-- BEGIN GENERATED:SIMD_SUMMARY -->
- **Negative controls** (`n + m < 32`, no AVX2 kernel can run): 5 of 8 have a 95% interval excluding 1. Observed shifts on these micro-models reflect binary code layout and run-to-run variance under `GOEXPERIMENT=simd`, not vector execution.
- **Instances where AVX2 can run**: 3 faster, 8 slower, 12 with no detectable effect, out of 23.
<!-- END GENERATED:SIMD_SUMMARY -->

<!-- BEGIN GENERATED:SIMD_EFFECT_TABLE -->
| Problem ID | `n + m` | AVX2 `Dot64`/`Axpy64` reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `t1_std_lp` | 6 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.97x [0.95x-1.00x] | 0.004 | 0.004 | 11 |
| `t1_std_lp_max` | 6 | no (control) | identical source | 1.02x [0.97x-1.08x] | 0.004 | 0.004 | 11 |
| `t1_std_mip` | 6 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.20x [1.09x-1.32x] | 0.006 | 0.005 | 11 |
| `t1_mip_float_obj` | 6 | no (control) | identical source | 1.00x [0.98x-1.03x] | 0.004 | 0.004 | 11 |
| `t1_whiskas` | 11 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.96x [0.94x-0.99x] | 0.006 | 0.006 | 11 |
| `t1_furniture` | 5 | no (control) | identical source | 0.97x [0.92x-1.03x] | 0.016 | 0.017 | 11 |
| `t1_knapsack_12` | 15 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.98x [0.96x-0.99x] | 0.106 | 0.108 | 11 |
| `t1_infeasible_mip` | 3 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.05x [1.01x-1.10x] | 0.000 | 0.000 | 11 |
| `t1_mad_g2_i4` | 60 | possible | SIMD slower | 0.91x [0.84x-0.98x] | 0.047 | 0.052 | 11 |
| `t1_mad_rand_g2_i4` | 60 | possible | no detectable effect | 1.00x [0.99x-1.02x] | 0.479 | 0.478 | 11 |
| `t2_mkp_30` | 36 | possible | SIMD slower | 0.98x [0.96x-0.99x] | 2.444 | 2.524 | 11 |
| `t2_mkp_50` | 58 | possible | no detectable effect | 1.00x [1.00x-1.01x] | 5.383 | 5.415 | 11 |
| `t2_cflp_36` | 47 | possible | no detectable effect | 0.98x [0.96x-1.01x] | 0.160 | 0.167 | 11 |
| `t2_cflp_49` | 62 | possible | no detectable effect | 1.01x [0.96x-1.06x] | 0.376 | 0.373 | 11 |
| `t2_gap_45` | 58 | possible | SIMD slower | 0.97x [0.94x-1.00x] | 0.886 | 0.903 | 11 |
| `t2_lotsizing_48` | 80 | possible | SIMD slower | 0.97x [0.94x-0.99x] | 4.036 | 4.171 | 11 |
| `t2_binpack_44` | 58 | possible | SIMD slower | 0.97x [0.96x-0.99x] | 1.026 | 1.107 | 11 |
| `t2_setcover_50` | 70 | possible | no detectable effect | 1.05x [0.91x-1.21x] | 0.241 | 0.162 | 11 |
| `t2_mad_g2_i8` | 72 | possible | SIMD slower | 0.89x [0.80x-1.00x] | 0.134 | 0.147 | 11 |
| `t2_mad_g3_i9` | 108 | possible | no detectable effect | 1.32x [0.98x-1.79x] | 0.171 | 0.131 | 11 |
| `t2_mad_g4_i12` | 156 | possible | SIMD slower | 0.92x [0.87x-0.97x] | 0.314 | 0.344 | 11 |
| `t2_mad_rand_g2_i8` | 72 | possible | no detectable effect | 0.98x [0.94x-1.02x] | 3.080 | 3.327 | 11 |
| `t2_mad_rand_g3_i9` | 108 | possible | SIMD slower | 0.99x [0.99x-1.00x] | 17.784 | 18.050 | 11 |
| `t3_mkp_200` | 208 | possible | SIMD faster | 1.05x [1.03x-1.06x] | 24.027 | 23.077 | 5 |
| `t3_cflp_300` | 334 | possible | no detectable effect | 1.02x [0.85x-1.22x] | 6.405 | 6.951 | 5 |
| `t3_lotsizing_504` | 840 | possible | SIMD faster | 1.02x [1.00x-1.04x] | 84.724 | 84.480 | 5 |
| `t3_sched_1000` | 1100 | possible | no detectable effect | 1.02x [0.88x-1.18x] | 8.056 | 9.125 | 5 |
| `t3_mad_g5_i20` | 240 | possible | no detectable effect | 1.01x [0.98x-1.04x] | 0.459 | 0.466 | 5 |
| `t3_mad_g6_i30` | 354 | possible | no detectable effect | 1.03x [0.94x-1.12x] | 0.864 | 0.889 | 5 |
| `t3_mad_g10_i100` | 1340 | possible | no detectable effect | 0.95x [0.85x-1.05x] | 8.036 | 8.472 | 5 |
| `t3_mad_g4_i1000` | 5096 | possible | SIMD faster | 1.07x [1.03x-1.11x] | 31.784 | 28.790 | 5 |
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
| `t1_whiskas` | **0.01** (1 / 0) | 0.00 (1 / 0) | 0.01 (1) | 0.01 (1) | 0.004 | 0.52 | 0.52 |
| `t1_furniture` | **0.02** (1 / 0) | 0.01 (1 / 0) | 0.01 (1) | 0.01 (1) | 0.003 | 1075.00 | 1075.00 |
| `t1_knapsack_12` | **0.11** (1 / 8) | 0.12 (2 / 8) | 0.17 (18) | 0.26 (35) | 0.009 | 513.24 | 578.65 |
| `t1_infeasible_mip` | **0.00** (0 / 0) | 0.00 (0 / 0) | 0.00 (0) | 0.00 (0) | 0.001 | 0.00 | 1.50 |
| `t1_mad_g2_i4` | **0.05** (1 / 0) | 0.04 (1 / 0) | 0.05 (1) | 0.57 (4) | 0.093 | 2400.00 | 2400.00 |
| `t1_mad_rand_g2_i4` | **0.48** (2 / 0) | 0.61 (12 / 0) | 0.57 (12) | 0.83 (109) | 0.110 | 4601.00 | 4257.00 |
| `t2_mkp_30` | **2.44** (5 / 9) | 3.43 (40 / 9) | 1.23 (51) | 1.14 (61) | 0.030 | 1917.24 | 1966.92 |
| `t2_mkp_50` | **5.38** (1 / 4) | 15.62 (2 / 4) | 6.03 (118) | 5.58 (111) | 0.047 | 2620.01 | 2648.37 |
| `t2_cflp_36` | **0.16** (1 / 2) | 0.25 (3 / 2) | 0.19 (7) | 0.19 (7) | 0.028 | 801.17 | 781.97 |
| `t2_cflp_49` | **0.38** (1 / 10) | 0.68 (4 / 10) | 0.35 (9) | 0.33 (9) | 0.039 | 909.02 | 827.30 |
| `t2_gap_45` | **0.89** (1 / 9) | 0.44 (1 / 9) | 1.88 (41) | 2.20 (60) | 0.031 | 195.18 | 178.04 |
| `t2_lotsizing_48` | **4.04** (2 / 37) | 7.47 (25 / 37) | 3.59 (162) | 3.84 (199) | 0.066 | 2245.81 | 2052.34 |
| `t2_binpack_44` | **1.03** (2 / 6) | 1.56 (5 / 6) | 9.27 (772) | 30.99 (1941) | 0.029 | 30.32 | 29.30 |
| `t2_setcover_50` | **0.24** (1 / 6) | 0.44 (2 / 6) | 0.76 (6) | 0.73 (6) | 0.035 | 58.10 | 56.84 |
| `t2_mad_g2_i8` | **0.13** (1 / 0) | 0.94 (8 / 0) | 0.83 (8) | 0.82 (9) | 0.111 | 2400.00 | 2400.00 |
| `t2_mad_g3_i9` | **0.17** (1 / 0) | 0.17 (2 / 0) | 0.16 (2) | 3.00 (13) | 0.270 | 4800.00 | 4800.00 |
| `t2_mad_g4_i12` | **0.31** (1 / 0) | 4.44 (22 / 0) | 3.31 (22) | 5.55 (23) | 0.366 | 8000.00 | 8000.00 |
| `t2_mad_rand_g2_i8` | **3.08** (43 / 0) | 3.24 (112 / 0) | 3.17 (112) | 3.89 (45) | 0.167 | 5975.00 | 5894.00 |
| `t2_mad_rand_g3_i9` | **17.78** (196 / 0) | 34.37 (188 / 0) | 34.26 (188) | 87.95 (682) | 0.310 | 7720.00 | 6060.00 |
| `t3_mkp_200` | **24.03** (250 / 14) | 115.14 (1135 / 16) | 237.29 (5000, `NodeLimit`) | 219.17 (5000, `NodeLimit`) | 0.136 | 12906.80 | 12955.46 |
| `t3_cflp_300` | **6.40** (1 / 28) | 20.34 (54 / 34) | 9.66 (116) | 9.80 (118) | 0.197 | 2187.30 | 2081.53 |
| `t3_lotsizing_504` | **84.72** (2 / 206) | 125.78 (376 / 206) | 250.08 (2688, `TimeLimit`) | 250.01 (2809, `TimeLimit`) | 0.763 | 13120.44 | 10518.99 |
| `t3_sched_1000` | **8.06** (31 / 55) | 29.29 (87 / 53) | 250.07 (1637, `TimeLimit`) | 250.06 (1642, `TimeLimit`) | 0.236 | 46818.28 | 46971.09 |
| `t3_mad_g5_i20` | **0.46** (1 / 0) | 3.37 (17 / 0) | 3.01 (17) | 0.54 (1) | 0.688 | 12000.00 | 12000.00 |
| `t3_mad_g6_i30` | **0.86** (1 / 0) | 10.12 (58 / 0) | 8.76 (58) | 14.87 (74) | 1.692 | 16800.00 | 16800.00 |
| `t3_mad_g10_i100` | **8.04** (2 / 0) | 22.91 (25 / 0) | 20.50 (25) | 250.36 (153, `TimeLimit`) | 2.756 | 88000.00 | 88000.00 |
| `t3_mad_g4_i1000` | **31.78** (1 / 0) | 34.23 (2 / 0) | 32.04 (2) | 250.36 (9, `TimeLimit`) | 59.083 | 208000.00 | 208000.00 |
<!-- END GENERATED:FULL_CHECKPOINT_TABLE -->

## 6. Linear Sum Assignment (`goblin/assign` vs. `scipy.optimize.linear_sum_assignment`)

The 22-family synthetic Linear Sum Assignment corpus (`testdata/assign_corpus/manifest.json`; 11 randomized trials per family for Tiers 1-2 and 5 for Tier 3, 200 instances in total) compares pure-Go `assign.LinearSumFlat` against SciPy's C++ `rectangular_lsap` extension in warm state on bit-identical `float64` cost matrices, timing `linear_sum_assignment` without post-solve NumPy array gather overhead.

### 6.1 Aggregate LSAP Tier Summary

<!-- BEGIN GENERATED:ASSIGN_TIER_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `SciPy Solve / goblin` GeoMean [Clustered 95% CI] | Pooled Trial `SciPy Solve / goblin` | Equal-Family `SciPy Total / goblin` | `goblin` Solve Trial (Med) Sum (ms) | SciPy Solve Trial (Med) Sum (ms) | Per-Instance `SciPy Solve / goblin` Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Micro/Small (`N <= 32`) | 6 (66) | **1.52x** [1.22x-1.90x] | 1.52x | 4.72x | 0.219 (0.0198) | 0.328 (0.0296) | 1.50x [1.03x-2.81x] |
| Tier 2: Medium / Target p90 (`64 <= N <= 256`) | 9 (99) | **2.99x** [1.89x-4.74x] | 2.99x | 2.97x | 9.863 (0.862) | 34.378 (3.131) | 2.56x [1.22x-15.97x] |
| Tier 3: Large Tail (`500 <= N <= 2000`) | 7 (35) | **2.79x** [1.81x-4.30x] | 2.79x | 3.74x | 257.163 (52.203) | 1031.470 (205.832) | 2.54x [1.44x-5.99x] |
| Square families ($m = n$) | 16 (146) | **2.73x** [2.00x-3.71x] | 2.68x | 3.86x | 262.249 (52.188) | 1054.718 (206.935) | 2.24x [1.05x-15.97x] |
| Rectangular families ($m \neq n$, wide and tall) | 6 (54) | **1.80x** [1.30x-2.50x] | 1.69x | 3.08x | 4.997 (0.898) | 11.458 (2.058) | 1.92x [1.03x-2.56x] |
| Degenerate / structured (ties, rank-1, geometric, sparse) | 7 (65) | **2.28x** [1.14x-4.58x] | 2.43x | 2.90x | 37.954 (6.739) | 67.778 (11.420) | 1.82x [1.05x-15.97x] |
| **All 22 synthetic LSAP families** | 22 (200) | **2.43x** [1.91x-3.10x] | 2.37x | 3.63x | 267.246 (53.085) | 1066.176 (208.993) | 2.12x [1.03x-15.97x] |
<!-- END GENERATED:ASSIGN_TIER_SUMMARY_TABLE -->

### 6.2 Full 22-Family LSAP Pipeline Comparison

<!-- BEGIN GENERATED:ASSIGN_PIPELINE_TABLE -->
| Problem ID | Shape ($m \times n$) | Family | Paired `SciPy Solve / goblin` | GoSolve Med (ms) | SciPySolve Med (ms) | GoTotal Med (ms) | SciPyTotal Med (ms) | Go Solve Mean $\pm$ SD (ms) | SciPy Solve Mean $\pm$ SD (ms) | Trial 0 Obj | Parity |
| :--- | :---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `a1_canon_4x4` | $4 \times 4$ | `canonical` | **2.07x** | 0.0004 | 0.0010 | 0.0005 | 0.0128 | $0.0005 \pm 0.0001$ | $0.0010 \pm 0.0002$ | 275.00 | `OK` |
| `a1_unif_10x10` | $10 \times 10$ | `uniform` | **1.43x** | 0.0018 | 0.0025 | 0.0020 | 0.0107 | $0.0017 \pm 0.0004$ | $0.0025 \pm 0.0005$ | 18107.93 | `OK` |
| `a1_ties_20x20` | $20 \times 20$ | `integer_ties` | **1.65x** | 0.0038 | 0.0063 | 0.0058 | 0.0157 | $0.0038 \pm 0.0009$ | $0.0063 \pm 0.0017$ | 4.00 | `OK` |
| `a1_wide_16x32` | $16 \times 32$ | `wide` | **1.19x** | 0.0036 | 0.0041 | 0.0052 | 0.0151 | $0.0035 \pm 0.0007$ | $0.0042 \pm 0.0009$ | 5044.66 | `OK` |
| `a1_tall_32x16` | $32 \times 16$ | `tall` | **1.25x** | 0.0038 | 0.0046 | 0.0051 | 0.0158 | $0.0038 \pm 0.0008$ | $0.0047 \pm 0.0009$ | 2840.65 | `OK` |
| `a1_sparse_24x24` | $24 \times 24$ | `sparse` | **1.71x** | 0.0063 | 0.0112 | 0.0105 | 0.0336 | $0.0067 \pm 0.0018$ | $0.0113 \pm 0.0022$ | 2261.00 | `OK` |
| `a2_unif_64x64` | $64 \times 64$ | `uniform` | **2.68x** | 0.0293 | 0.0744 | 0.0360 | 0.103 | $0.0276 \pm 0.0070$ | $0.0723 \pm 0.0102$ | 16825.55 | `OK` |
| `a2_unif_100x100` | $100 \times 100$ | `uniform` | **3.29x** | 0.0550 | 0.194 | 0.0775 | 0.248 | $0.0573 \pm 0.0113$ | $0.188 \pm 0.0288$ | 15794.03 | `OK` |
| `a2_ties_100x100` | $100 \times 100$ | `integer_ties` | **2.12x** | 0.0495 | 0.0981 | 0.0733 | 0.160 | $0.0475 \pm 0.0038$ | $0.101 \pm 0.0142$ | 1.00 | `OK` |
| `a2_geom_100x100` | $100 \times 100$ | `geometric` | **1.67x** | 0.146 | 0.231 | 0.166 | 0.285 | $0.153 \pm 0.0473$ | $0.250 \pm 0.0447$ | 610058.93 | `OK` |
| `a2_rank1_100x100` | $100 \times 100$ | `rank1` | **12.38x** | 0.0616 | 0.709 | 0.0791 | 0.790 | $0.0586 \pm 0.0095$ | $0.717 \pm 0.0202$ | 20173201.47 | `OK` |
| `a2_wide_80x200` | $80 \times 200$ | `wide` | **2.05x** | 0.0374 | 0.0725 | 0.0665 | 0.151 | $0.0363 \pm 0.0037$ | $0.0743 \pm 0.0087$ | 3410.92 | `OK` |
| `a2_tall_200x80` | $200 \times 80$ | `tall` | **1.98x** | 0.0409 | 0.0849 | 0.0673 | 0.162 | $0.0430 \pm 0.0085$ | $0.0842 \pm 0.0075$ | 4329.48 | `OK` |
| `a2_max_128x128` | $128 \times 128$ | `maximize` | **3.41x** | 0.0838 | 0.292 | 0.110 | 0.374 | $0.0872 \pm 0.0114$ | $0.297 \pm 0.0377$ | 1233885.41 | `OK` |
| `a2_unif_256x256` | $256 \times 256$ | `uniform` | **3.60x** | 0.359 | 1.376 | 0.466 | 1.794 | $0.386 \pm 0.126$ | $1.341 \pm 0.133$ | 14858.73 | `OK` |
| `a3_unif_500x500` | $500 \times 500$ | `uniform` | **4.23x** | 1.266 | 5.499 | 1.706 | 8.848 | $1.340 \pm 0.183$ | $5.651 \pm 0.455$ | 16720.22 | `OK` |
| `a3_ties_500x500` | $500 \times 500$ | `integer_ties` | **1.63x** | 0.952 | 1.543 | 1.572 | 4.959 | $0.956 \pm 0.0587$ | $1.553 \pm 0.0552$ | 0.00 | `OK` |
| `a3_geom_500x500` | $500 \times 500$ | `geometric` | **1.61x** | 5.521 | 8.823 | 5.817 | 9.982 | $6.041 \pm 2.086$ | $9.614 \pm 2.778$ | 1396753.69 | `OK` |
| `a3_wide_250x1000` | $250 \times 1000$ | `wide` | **2.41x** | 0.373 | 0.868 | 0.807 | 4.395 | $0.369 \pm 0.0332$ | $0.886 \pm 0.0610$ | 2515.07 | `OK` |
| `a3_tall_1000x250` | $1000 \times 250$ | `tall` | **2.36x** | 0.439 | 1.024 | 0.867 | 4.799 | $0.440 \pm 0.0183$ | $1.037 \pm 0.0441$ | 2394.37 | `OK` |
| `a3_unif_1000x1000` | $1000 \times 1000$ | `uniform` | **4.76x** | 6.405 | 29.435 | 8.269 | 40.116 | $6.347 \pm 0.402$ | $30.270 \pm 2.568$ | 16203.23 | `OK` |
| `a3_unif_2000x2000` | $2000 \times 2000$ | `uniform` | **4.40x** | 37.247 | 158.640 | 44.477 | 209.644 | $35.939 \pm 4.848$ | $157.282 \pm 10.440$ | 16450.52 | `OK` |
<!-- END GENERATED:ASSIGN_PIPELINE_TABLE -->

### 6.3 LSAP Scalar vs. `GOEXPERIMENT=simd` (`AllAbsLE64`, `MinReducedSkip64`, `InitReducedRow64`, and `Min2ReducedRow64`)

<!-- BEGIN GENERATED:ASSIGN_SIMD_SUMMARY -->
- **Negative controls** (`max(rows, cols) < 32` with no `>= 8x8` tall transpose and either fused square `Minimize` non-sparse path or `rows * cols < 32`, so no AVX2 kernel runs): 1 of 3 have a 95% interval excluding 1.
- **Instances where AVX2 kernels run** (`max(rows, cols) >= 32`, tall `rows > cols` with `>= 8x8`, or fallback `AllAbsLE64`/`ValidateAndNegate64` at `rows * cols >= 32`): 16 faster, 1 slower, 2 with no detectable effect, out of 19.
<!-- END GENERATED:ASSIGN_SIMD_SUMMARY -->

<!-- BEGIN GENERATED:ASSIGN_SIMD_TABLE -->
| Problem ID | Shape ($m \times n$) | `max(m, n)` | AVX2 kernels reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | :---: | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `a1_canon_4x4` | $4 \times 4$ | 4 | no (control) | identical source | 0.93x [0.84x-1.04x] | 0.0004 | 0.0005 | 11 |
| `a1_unif_10x10` | $10 \times 10$ | 10 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.11x [1.07x-1.15x] | 0.0018 | 0.0016 | 11 |
| `a1_ties_20x20` | $20 \times 20$ | 20 | no (control) | identical source | 0.97x [0.91x-1.03x] | 0.0038 | 0.0038 | 11 |
| `a1_wide_16x32` | $16 \times 32$ | 32 | possible | SIMD faster | 1.08x [1.04x-1.13x] | 0.0036 | 0.0034 | 11 |
| `a1_tall_32x16` | $32 \times 16$ | 32 | possible | no detectable effect | 1.06x [0.97x-1.16x] | 0.0038 | 0.0035 | 11 |
| `a1_sparse_24x24` | $24 \times 24$ | 24 | possible | SIMD slower | 0.91x [0.86x-0.97x] | 0.0063 | 0.0067 | 11 |
| `a2_unif_64x64` | $64 \times 64$ | 64 | possible | SIMD faster | 1.23x [1.18x-1.28x] | 0.0293 | 0.0248 | 11 |
| `a2_unif_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.36x [1.18x-1.57x] | 0.0550 | 0.0430 | 11 |
| `a2_ties_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.46x [1.13x-1.87x] | 0.0495 | 0.0320 | 11 |
| `a2_geom_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.64x [1.52x-1.77x] | 0.146 | 0.0881 | 11 |
| `a2_rank1_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.22x [1.15x-1.29x] | 0.0616 | 0.0498 | 11 |
| `a2_wide_80x200` | $80 \times 200$ | 200 | possible | no detectable effect | 1.17x [0.98x-1.40x] | 0.0374 | 0.0285 | 11 |
| `a2_tall_200x80` | $200 \times 80$ | 200 | possible | SIMD faster | 1.30x [1.09x-1.56x] | 0.0409 | 0.0305 | 11 |
| `a2_max_128x128` | $128 \times 128$ | 128 | possible | SIMD faster | 1.39x [1.25x-1.56x] | 0.0838 | 0.0585 | 11 |
| `a2_unif_256x256` | $256 \times 256$ | 256 | possible | SIMD faster | 1.74x [1.47x-2.07x] | 0.359 | 0.202 | 11 |
| `a3_unif_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 1.76x [1.57x-1.96x] | 1.266 | 0.769 | 5 |
| `a3_ties_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.54x [2.12x-3.03x] | 0.952 | 0.362 | 5 |
| `a3_geom_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.69x [2.57x-2.82x] | 5.521 | 1.989 | 5 |
| `a3_wide_250x1000` | $250 \times 1000$ | 1000 | possible | SIMD faster | 1.65x [1.27x-2.15x] | 0.373 | 0.216 | 5 |
| `a3_tall_1000x250` | $1000 \times 250$ | 1000 | possible | SIMD faster | 1.59x [1.51x-1.68x] | 0.439 | 0.264 | 5 |
| `a3_unif_1000x1000` | $1000 \times 1000$ | 1000 | possible | SIMD faster | 1.58x [1.43x-1.75x] | 6.405 | 3.893 | 5 |
| `a3_unif_2000x2000` | $2000 \times 2000$ | 2000 | possible | SIMD faster | 1.40x [1.33x-1.49x] | 37.247 | 24.648 | 5 |
<!-- END GENERATED:ASSIGN_SIMD_TABLE -->

## 7. Production Binary Footprint and Linker Dead-Code Elimination

Standalone `CGO_ENABLED=0` binaries compiled across the four canonical `goblin/assign` and `goblin` build profiles (`bench/results/goblin_binary_size.json`), verifying that unreferenced `WithCertified`, `WithVIPRTrace`, `encoding/json`, and (in `goblin/assign`) `math/big` symbols are eliminated by the Go linker:

<!-- BEGIN GENERATED:BINARY_SIZE_TABLE -->
| Profile | Default Raw / Stripped (KiB) | `GOEXPERIMENT=simd` Raw / Stripped (KiB) | Stripped Delta vs. Default | `goblin` Text (KiB) | `math/big` Syms | `encoding/json` Syms | `VIPR` Syms | `Certif` Syms |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `assign` default (`LinearSum` + `SolveInto`) | 2822.8 / **1768.2** | 2858.1 / **1832.2** | baseline | 118.7 | `0` | `0` | `0` | `0` |
| `assign` certified (`+ assign.WithCertified(true)`) | 2942.9 / **1844.2** | 2980.7 / **1916.2** | +76.0 KiB (+4.3%) | 177.2 | `0` | `0` | `0` | `17` |
| `goblin` default (`Model.Solve`, `DefaultOptions`) | 5926.7 / **3784.2** | 5811.1 / **3804.2** | baseline | 1173.2 | `130` | `0` | `0` | `0` |
| `goblin` certified + VIPR (`+ WithCertified + WithVIPRTrace`) | 7488.6 / **4832.2** | 7333.0 / **4852.2** | +1048.0 KiB (+27.7%) | 1790.4 | `162` | `0` | `233` | `21` |
<!-- END GENERATED:BINARY_SIZE_TABLE -->

## 8. Combinatorial Group-Item Allocation (Automatic `Model.Solve` Dispatch vs. Pure Branch-and-Cut)

The 13-family combinatorial MAD corpus (`testdata/mad_corpus/manifest.json`; 131 randomized trials across the `pmad_base_g10_i2` base instance with exact Trial-0 optimum `24137`, 8 PMAD families across $G \in \{6, 10, 20\}$, $I \in \{4..12\}$, and $\lambda \in \{0.25, 1.0\}$, plus 4 random-weight controls) evaluates default `Model.Solve` (automatic algebraic MAD detection routed to `internal/mad`, alongside internal `StrategyDP` and `StrategyBruteForce` breakdowns when DFS states are at most `250,000`) against 250 ms-capped pure Branch-and-Cut (`WithCombinatorialSearch(false)` on `BackendGo`, in-process `BackendCBC`, and Python `PuLP + CBC` subprocess execution) with `1e-9` combinatorial parity and `[BestBound, Incumbent]` containment.

### 8.1 Aggregate Combinatorial MAD Summary

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Auto Trial (Med) Sum (ms) | DP Trial (Med) Sum (ms) | DFS Trial (Med) Sum (ms) | MILP Go Trial (Med) Sum (ms) [Opt] | In-Process CBC Trial (Med) Sum (ms) [Opt] | Python PuLP+CBC Trial (Med) Sum (ms) [Opt] | Equal-Family `MILP Go / Auto` [95% CI] | Equal-Family `CBC / Auto` [95% CI] | Equal-Family `Python / Auto` [95% CI] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| PMAD base (`G = 10, I = 2`) | 1 (11) | 0.419 (0.0352) | 0.115 (0.0100) | 1.114 (0.0977) | 963.4 (18.3) [8/11] | 846.5 (69.7) [11/11] | 1738.8 (189.1) [10/11] | **833.3x** | **1870.1x** | **3472.7x** |
| PMAD small & medium (`I <= 10`) | 6 (66) | 115.708 (9.565) | 111.085 (9.215) | 521.828 (46.704) [2/6] | 15936.5 (1500.8) [6/66] | 13433.6 (1206.8) [25/66] | 16955.6 (1549.6) [21/66] | **373.0x** [67.4x-2063.4x] | **287.0x** [71.9x-1146.6x] | **399.1x** [76.2x-2089.9x] |
| PMAD large (`I = 12`) | 2 (10) | 331.231 (64.534) | 333.079 (64.420) | skip (>250k) | 2501.4 (500.3) [0/10] | 2549.3 (510.4) [0/10] | 2802.6 (561.5) [0/10] | **8.0x** [0.1x-526.2x] | **8.1x** [0.1x-468.2x] | **8.9x** [0.2x-328.0x] |
| Random-weight MAD controls (`I <= 12`) | 4 (44) | 5.823 (0.479) | 5.118 (0.398) | 365.820 (29.372) | 2322.0 (272.4) [38/44] | 3966.4 (378.3) [34/44] | 5727.0 (568.8) [33/44] | **115.7x** [21.0x-637.7x] | **559.8x** [264.1x-1186.7x] | **1287.7x** [508.1x-3263.1x] |
| **All 13 combinatorial MAD families** | 13 (131) | 453.181 (74.613) | 449.397 (74.043) | 888.762 (76.174) [7/13] | 21723.4 (2291.8) [52/131] | 20795.7 (2165.2) [70/131] | 27224.0 (2868.9) [64/131] | **153.2x** [49.2x-476.7x] | **235.4x** [78.4x-707.0x] | **376.8x** [106.3x-1335.5x] |
<!-- END GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->

### 8.2 Full 13-Family Combinatorial MAD Pipeline Comparison

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
| Problem ID | $G \times I \times T$ | $\lambda$ | Auto Strategy | Auto Med (ms) | DP Med (ms) | DFS Med (ms) | MILP Go 250 ms | In-Process CBC 250 ms | Python PuLP+CBC 250 ms | Trial 0 Obj | Parity |
| :--- | :---: | ---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `pmad_base_g10_i2` | $10 \times 2 \times 6$ | 1.00 | `DP` | 0.0352 | 0.0100 | 0.0977 | 18.34 (8/11 opt) | 69.69 (`Optimal`) | 189.07 (10/11 opt) | 24137.0 | `OK` |
| `pmad_g6_i6_lam025` | $6 \times 6 \times 6$ | 0.25 | `DP` | 0.132 | 0.0974 | 37.375 | 250.09 (3/11 opt) | 138.43 (`Optimal`) | 218.12 (`Optimal`) | 13259.5 | `OK` |
| `pmad_g6_i10_lam10` | $6 \times 10 \times 6$ | 1.00 | `DP` | 3.159 | 3.081 | skip (>250k) | 250.08 (`TimeLimit`) | 252.18 (`TimeLimit`) | 274.80 (`TimeLimit`) | 14018.0 | `OK` |
| `pmad_g6_i12_lam025` | $6 \times 12 \times 6$ | 0.25 | `DP` | 21.033 | 21.144 | skip (>250k) | 250.06 (`TimeLimit`) | 252.13 (`TimeLimit`) | 267.31 (`TimeLimit`) | 9787.0 | `OK` |
| `pmad_g10_i4_lam025` | $10 \times 4 \times 6$ | 0.25 | `DP` | 0.0693 | 0.0353 | 9.329 | 250.09 (3/11 opt) | 56.54 (`Optimal`) | 190.97 (10/11 opt) | 23954.0 | `OK` |
| `pmad_g10_i8_lam10` | $10 \times 8 \times 6$ | 1.00 | `DP` | 0.803 | 0.763 | skip (>250k) | 250.12 (`TimeLimit`) | 252.88 (2/11 opt) | 283.36 (`TimeLimit`) | 21928.0 | `OK` |
| `pmad_g10_i10_lam025` | $10 \times 10 \times 6$ | 0.25 | `DP` | 5.039 | 4.965 | skip (>250k) | 250.18 (`TimeLimit`) | 252.36 (1/11 opt) | 283.18 (`TimeLimit`) | 22570.0 | `OK` |
| `pmad_g20_i6_lam10` | $20 \times 6 \times 6$ | 1.00 | `DP` | 0.363 | 0.273 | skip (>250k) | 250.20 (`TimeLimit`) | 254.41 (`TimeLimit`) | 299.19 (`TimeLimit`) | 43530.0 | `OK` |
| `pmad_g20_i12_lam10` | $20 \times 12 \times 6$ | 1.00 | `DP` | 43.501 | 43.277 | skip (>250k) | 250.21 (`TimeLimit`) | 258.27 (`TimeLimit`) | 294.17 (`TimeLimit`) | 38256.0 | `OK` |
| `mad_comb_rand_g2_i4` | $2 \times 4 \times 6$ | 0.00 | `BruteForce` | 0.0189 | 0.0043 | 0.0023 | 0.55 (`Optimal`) | 11.15 (`Optimal`) | 44.12 (`Optimal`) | 4601.0 | `OK` |
| `mad_comb_rand_g2_i8` | $2 \times 8 \times 6$ | 0.00 | `BruteForce` | 0.0414 | 0.0332 | 0.0196 | 3.26 (`Optimal`) | 13.34 (`Optimal`) | 61.93 (`Optimal`) | 5975.0 | `OK` |
| `mad_comb_rand_g3_i9` | $3 \times 9 \times 6$ | 0.00 | `DP` | 0.0697 | 0.0457 | 0.260 | 18.51 (`Optimal`) | 102.68 (`Optimal`) | 197.26 (10/11 opt) | 7720.0 | `OK` |
| `mad_comb_rand_g4_i12` | $4 \times 12 \times 6$ | 0.00 | `DP` | 0.349 | 0.315 | 29.090 | 250.06 (5/11 opt) | 251.11 (1/11 opt) | 265.44 (1/11 opt) | 7905.0 | `OK` |
<!-- END GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
