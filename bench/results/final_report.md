# `goblin` vs. Python (`PuLP + COIN-OR CBC`) Benchmark Report

## 1. Experimental Setup and Provenance

```bash
go run ./cmd/goblin-bench -check-docs
```

<!-- BEGIN GENERATED:HOST_HARDWARE_BULLET -->
- **CPU**: `13th Gen Intel(R) Core(TM) i9-13900K` (`x86_64`, 30 online logical CPUs exposed by `lscpu`, avx2).
<!-- END GENERATED:HOST_HARDWARE_BULLET -->
- **Default pure-Go backend**: default `go build` (`BackendGo`, scalar kernels). All headline `goblin (Go)` timings use that build.
- **Experimental SIMD build**: `GOEXPERIMENT=simd`, which dispatches AVX2 kernels for slices of length 32 or more; see section 4.
- **Optional C++ backend**: `gb.WithCBC()` (`BackendCBC`, built with `-tags cbc`), driving in-process COIN-OR CBC/CLP (`c1c171ec`) through `cgo`.
- **Python baseline**: Python + `PuLP` + `COIN-OR CBC` (`c1c171ec`, `threads=1`, `ratioGap=1e-6`, `allowableGap=1e-6`) subprocess. Its solve time includes MPS writing, process spawn, and `.sol` parsing.
- **Synthetic corpus and public validation**: 31 synthetic LP and MILP families across 3 tiers (`testdata/corpus/*.json` and `testdata/corpus/trials/*.jsonl`; 11 distinct randomized trial instances per family for Tiers 1-2 and 5 for Tier 3, 293 instances in total), measured in warm state, complemented by 20 held-out public Netlib LP and MIPLIB 3.0 MILP instances solved to optimality plus a 25-node dual-bound check on `coinor_capplan1` with cuts and heuristics disabled (`WithCuts(false)`, `WithHeuristics(false)`, `WithMaxNodes(25)`, `public_benchmarks_test.go`).

<!-- BEGIN GENERATED:PROVENANCE -->
- **Unified telemetry source**: fingerprint `3661bac456019d78` (working tree on top of commit `a37c283a6dcdf33406fafbabc637581eeb86eadc`), Go toolchains default `go1.27.3-X:nodwarf5` and SIMD `go1.27.3-X:simd`, Linux kernel `6.18.64-gentoo-r1-x86_64`; the documentation gate rejects any telemetry file whose commit, fingerprint, toolchain SIMD mode, or kernel differs.
- **CPU affinity**: goblin `10`; Python + CBC `10`; Python + SciPy `10`.
- **Python MILP reference**: PuLP `4.2.0`, `CBC devel (git:c1c171ec)` (`cbc`, SHA-256 `0be2af228dd0056d`, `ratioGap=1e-6`, `allowableGap=1e-6`).
- **Python LSAP reference**: SciPy `1.18.1` (`scipy.optimize.linear_sum_assignment`, C++ `rectangular_lsap`), NumPy `2.5.4`.
- **CBC subprocess spawn floor**: 6.82 ms median on a 1-variable MILP and 6.77 ms median on a 1-variable LP (measured separately for provenance; summary tables report unadjusted wall times and paired ratios without floor subtraction).
- **goblin `WithCBC()` backend**: COIN-OR CBC/CLP `devel` (commit `c1c171ec`, vendored in `third_party/Cbc` and built with `-O3 -DNDEBUG`), linked in-process through `cgo` when built with `-tags cbc` (`gb.WithCBC()`). Both Python `PuLP + CBC` and in-process `BackendCBC` run the same `c1c171ec` solver stack at matching `1e-6` relative and absolute MIP gap tolerances; untouched default settings map `MaxCutPasses` to `passC = 30` on `BackendCBC`, neither backend caps nodes by default, and both honor explicit `WithMaxNodes` and `WithMaxCutPasses` overrides.
<!-- END GENERATED:PROVENANCE -->

## 2. Aggregate Workload Tier Summary

Tier 1 micro-models are dominated by Python subprocess spawn overhead, and the planted-gap MAD family is constructed so that root heuristics close the gap without branching; the bold row isolates solver-dominated Tier 2 and Tier 3 non-planted MILPs across paired trial instances.

<!-- BEGIN GENERATED:TIER_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `Py / Go` GeoMean [Clustered 95% CI] | Pooled Trial `Py / Go` | Equal-Family `Go / CBC` | `Go` Trial (Med) Sum (ms) | `CBC` Trial (Med) Sum (ms) | `Py` Trial (Med) Sum (ms) | Per-Instance `Py / Go` Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Canonical micro-models (`N <= 26`, spawn-dominated) | 10 (110) | **326.29x** [154.78x-687.83x] | 326.29x | 0.06x | 10.2 (0.9) | 149.7 (14.0) | 1117.9 (104.3) | 497.04x [36.92x-1731.83x] |
| Tier 2: Target p90 MILPs (`30 <= N <= 84`) | 13 (143) | **18.70x** [11.49x-30.45x] | 18.70x | 0.19x | 553.2 (36.5) | 1703.8 (152.7) | 4393.5 (423.8) | 22.15x [1.35x-149.04x] |
| Tier 3: Large tail MILPs (`145 <= N <= 4036`) | 8 (40) | **9.36x** [4.54x-19.30x] | 9.36x | 0.28x | 911.1 (169.5) | 2621.8 (533.0) | 6565.8 (1118.7) | 9.13x [1.13x-58.32x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **11.89x** [7.21x-19.59x] | 13.03x | 0.23x | 1130.9 (156.5) | 2921.1 (383.6) | 6913.9 (1008.6) | 12.51x [1.35x-149.04x] |
| Tier 3 non-MAD MILPs | 4 (20) | **7.23x** [1.27x-41.26x] | 7.23x | 0.30x | 586.9 (120.8) | 1275.3 (235.7) | 2888.7 (617.8) | 5.23x [1.43x-58.32x] |
| Planted-gap MAD family (zero root LP gap by design) | 8 (64) | **25.67x** [11.52x-57.22x] | 34.01x | 0.18x | 334.5 (49.6) | 1416.9 (303.2) | 4156.0 (544.0) | 34.26x [1.13x-148.02x] |
| Random-weight MAD (negative controls) | 3 (33) | **15.37x** [0.93x-254.92x] | 15.37x | 0.20x | 322.2 (21.4) | 955.7 (95.8) | 2283.6 (250.7) | 15.61x [1.35x-95.53x] |
| All non-planted families (Tiers 1-3) | 23 (229) | **45.64x** [19.72x-105.65x] | 55.37x | 0.13x | 1140.0 (157.3) | 3058.4 (396.5) | 7921.1 (1102.8) | 40.58x [1.35x-1731.83x] |
| All 31 synthetic corpus families | 31 (293) | **39.34x** [20.75x-74.60x] | 49.78x | 0.14x | 1474.4 (206.9) | 4475.3 (699.7) | 12077.1 (1646.9) | 38.75x [1.13x-1731.83x] |
<!-- END GENERATED:TIER_SUMMARY_TABLE -->

### 2.1 Pure-Go vs. In-Process C++ CBC Aggregate Summary

Comparing `BackendGo` directly against in-process `BackendCBC` removes Python MPS formatting and subprocess spawn overhead across the same five workload subsets:

<!-- BEGIN GENERATED:CBC_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `BackendCBC / BackendGo` Total [Clustered 95% CI] | Equal-Family `BackendCBC / BackendGo` Solve [Clustered 95% CI] | `BackendGo` Trial (Med) Sum (ms) | `BackendCBC` Trial (Med) Sum (ms) | Per-Instance `CBC / Go` Total Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Micro-models (`N <= 26`) | 10 (110) | **17.53x** [7.55x-40.70x] | **37.93x** [11.89x-120.99x] | 10.2 (0.9) | 149.7 (14.0) | 14.99x [2.46x-114.52x] |
| Tier 2: Medium MILPs (`30 <= N <= 84`) | 13 (143) | **5.32x** [3.97x-7.14x] | **5.93x** [4.18x-8.41x] | 553.2 (36.5) | 1703.8 (152.7) | 5.41x [0.57x-38.44x] |
| Tier 3: Large MILPs (`145 <= N <= 4036`) | 8 (40) | **3.58x** [2.05x-6.23x] | **3.95x** [2.18x-7.17x] | 911.1 (169.5) | 2621.8 (533.0) | 3.56x [0.41x-12.80x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **4.44x** [3.07x-6.43x] | **4.70x** [3.13x-7.07x] | 1130.9 (156.5) | 2921.1 (383.6) | 4.81x [0.57x-38.44x] |
| All 31 synthetic families | 31 (293) | **7.05x** [4.85x-10.27x] | **9.72x** [5.80x-16.28x] | 1474.4 (206.9) | 4475.3 (699.7) | 6.58x [0.41x-114.52x] |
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
| `t1_std_lp` | 3 | 3 | **664.4x** [504.8x-930.6x] | 0.01 | 6.59 | 0.00 | 6.53 | 0.005 | 0.058 | `OK` |
| `t1_std_lp_max` | 3 | 3 | **584.1x** [353.2x-859.3x] | 0.01 | 6.42 | 0.00 | 6.38 | 0.006 | 0.047 | `OK` |
| `t1_std_mip` | 3 | 3 | **652.9x** [494.5x-807.2x] | 0.01 | 7.89 | 0.01 | 7.82 | 0.006 | 0.062 | `OK` |
| `t1_mip_float_obj` | 3 | 3 | **712.3x** [522.4x-928.0x] | 0.01 | 7.78 | 0.00 | 7.71 | 0.005 | 0.064 | `OK` |
| `t1_whiskas` | 6 | 5 | **410.4x** [272.2x-620.9x] | 0.02 | 6.58 | 0.01 | 6.50 | 0.009 | 0.075 | `OK` |
| `t1_furniture` | 2 | 3 | **252.9x** [75.6x-745.1x] | 0.03 | 8.43 | 0.02 | 8.37 | 0.005 | 0.060 | `OK` |
| `t1_knapsack_12` | 12 | 3 | **97.5x** [46.7x-256.6x] | 0.12 | 9.59 | 0.10 | 9.50 | 0.012 | 0.099 | `OK` |
| `t1_infeasible_mip` | 2 | 1 | **1279.3x** [870.2x-1731.8x] | 0.01 | 6.52 | 0.00 | 6.48 | 0.005 | 0.055 | `OK` |
| `t1_mad_g2_i4` | 26 | 34 | **104.8x** [52.2x-148.0x] | 0.08 | 10.06 | 0.06 | 9.83 | 0.029 | 0.224 | `OK` |
| `t1_mad_rand_g2_i4` | 26 | 34 | **55.9x** [36.9x-95.5x] | 0.57 | 34.48 | 0.54 | 34.24 | 0.043 | 0.253 | `OK` |
| `t2_mkp_30` | 30 | 6 | **10.4x** [5.2x-14.6x] | 2.44 | 28.75 | 2.42 | 28.56 | 0.019 | 0.190 | `OK` |
| `t2_mkp_50` | 50 | 8 | **5.0x** [2.5x-28.9x] | 5.50 | 17.96 | 5.46 | 17.68 | 0.034 | 0.277 | `OK` |
| `t2_cflp_36` | 36 | 11 | **47.8x** [19.3x-149.0x] | 0.19 | 9.02 | 0.17 | 8.84 | 0.020 | 0.159 | `OK` |
| `t2_cflp_49` | 49 | 13 | **25.2x** [12.1x-74.7x] | 0.46 | 10.20 | 0.41 | 9.99 | 0.051 | 0.203 | `OK` |
| `t2_gap_45` | 45 | 13 | **18.2x** [4.3x-63.1x] | 0.90 | 14.58 | 0.87 | 14.36 | 0.031 | 0.214 | `OK` |
| `t2_lotsizing_48` | 48 | 32 | **11.6x** [5.1x-26.7x] | 4.17 | 69.51 | 4.09 | 69.22 | 0.036 | 0.270 | `OK` |
| `t2_binpack_44` | 44 | 14 | **12.6x** [4.9x-24.6x] | 1.03 | 13.49 | 1.00 | 13.30 | 0.024 | 0.187 | `OK` |
| `t2_setcover_50` | 50 | 20 | **37.8x** [5.6x-88.1x] | 0.27 | 11.04 | 0.21 | 10.73 | 0.057 | 0.309 | `OK` |
| `t2_mad_g2_i8` | 34 | 38 | **58.6x** [47.3x-68.5x] | 0.17 | 10.19 | 0.14 | 9.90 | 0.034 | 0.310 | `OK` |
| `t2_mad_g3_i9` | 54 | 54 | **48.2x** [32.2x-64.8x] | 0.20 | 10.68 | 0.15 | 10.26 | 0.049 | 0.434 | `OK` |
| `t2_mad_g4_i12` | 84 | 72 | **29.4x** [22.4x-34.8x] | 0.39 | 12.14 | 0.32 | 11.51 | 0.074 | 0.635 | `OK` |
| `t2_mad_rand_g2_i8` | 34 | 38 | **9.6x** [3.4x-28.0x] | 3.31 | 47.99 | 3.24 | 47.70 | 0.043 | 0.322 | `OK` |
| `t2_mad_rand_g3_i9` | 54 | 54 | **6.8x** [1.4x-28.9x] | 17.50 | 168.23 | 17.42 | 167.77 | 0.062 | 0.466 | `OK` |
| `t3_mkp_200` | 200 | 8 | **4.1x** [3.2x-5.5x] | 24.43 | 116.84 | 24.35 | 116.21 | 0.084 | 0.671 | `OK` |
| `t3_cflp_300` | 300 | 34 | **30.4x** [7.5x-58.3x] | 6.45 | 255.77 | 6.35 | 254.79 | 0.130 | 0.972 | `OK` |
| `t3_lotsizing_504` | 504 | 336 | **2.4x** [1.4x-4.4x] | 80.94 | 159.58 | 80.69 | 157.60 | 0.230 | 1.998 | `OK` |
| `t3_sched_1000` | 1000 | 100 | **8.9x** [4.0x-13.3x] | 8.94 | 85.60 | 8.63 | 82.44 | 0.313 | 2.962 | `OK` |
| `t3_mad_g5_i20` | 145 | 95 | **24.4x** [20.4x-33.7x] | 0.87 | 19.16 | 0.57 | 17.96 | 0.245 | 1.095 | `OK` |
| `t3_mad_g6_i30` | 234 | 120 | **14.8x** [9.0x-18.3x] | 1.20 | 19.61 | 0.88 | 17.77 | 0.359 | 1.818 | `OK` |
| `t3_mad_g10_i100` | 1090 | 250 | **5.8x** [1.1x-14.9x] | 8.99 | 65.73 | 7.93 | 56.64 | 1.059 | 9.052 | `OK` |
| `t3_mad_g4_i1000` | 4036 | 1060 | **10.4x** [4.5x-25.4x] | 37.70 | 396.44 | 31.27 | 358.18 | 4.512 | 38.493 | `OK` |
<!-- END GENERATED:FULL_PIPELINE_TABLE -->

## 4. Scalar vs. `GOEXPERIMENT=simd` Build

Ratios are geometric means of per-trial `scalar / SIMD` solve times over the same instances, with 95% t-intervals on the log ratios. "Reachable" is a necessary condition only: the AVX2 `Dot64`/`Axpy64`/`Scale64` paths need a slice of length at least 32, which requires `n + m >= 32`.

<!-- BEGIN GENERATED:SIMD_SUMMARY -->
- **Negative controls** (`n + m < 32`, no AVX2 kernel can run): 3 of 8 have a 95% interval excluding 1. Observed shifts on these micro-models reflect binary code layout and run-to-run variance under `GOEXPERIMENT=simd`, not vector execution.
- **Instances where AVX2 can run**: 3 faster, 2 slower, 18 with no detectable effect, out of 23.
<!-- END GENERATED:SIMD_SUMMARY -->

<!-- BEGIN GENERATED:SIMD_EFFECT_TABLE -->
| Problem ID | `n + m` | AVX2 `Dot64`/`Axpy64` reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `t1_std_lp` | 6 | no (control) | identical source | 1.06x [0.97x-1.16x] | 0.005 | 0.004 | 11 |
| `t1_std_lp_max` | 6 | no (control) | identical source | 1.01x [0.99x-1.03x] | 0.004 | 0.004 | 11 |
| `t1_std_mip` | 6 | no (control) | identical source | 1.02x [0.97x-1.08x] | 0.005 | 0.005 | 11 |
| `t1_mip_float_obj` | 6 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.14x [1.01x-1.29x] | 0.005 | 0.004 | 11 |
| `t1_whiskas` | 11 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.12x [1.03x-1.22x] | 0.006 | 0.005 | 11 |
| `t1_furniture` | 5 | no (control) | identical source | 1.04x [0.89x-1.21x] | 0.019 | 0.016 | 11 |
| `t1_knapsack_12` | 15 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.05x [1.02x-1.08x] | 0.105 | 0.105 | 11 |
| `t1_infeasible_mip` | 3 | no (control) | identical source | 1.01x [0.92x-1.10x] | 0.000 | 0.000 | 11 |
| `t1_mad_g2_i4` | 60 | possible | no detectable effect | 0.99x [0.86x-1.15x] | 0.056 | 0.060 | 11 |
| `t1_mad_rand_g2_i4` | 60 | possible | SIMD slower | 0.95x [0.93x-0.97x] | 0.536 | 0.538 | 11 |
| `t2_mkp_30` | 36 | possible | no detectable effect | 1.00x [0.99x-1.01x] | 2.416 | 2.421 | 11 |
| `t2_mkp_50` | 58 | possible | no detectable effect | 1.02x [0.99x-1.05x] | 5.457 | 5.293 | 11 |
| `t2_cflp_36` | 47 | possible | SIMD faster | 1.03x [1.00x-1.05x] | 0.168 | 0.162 | 11 |
| `t2_cflp_49` | 62 | possible | no detectable effect | 1.13x [0.94x-1.37x] | 0.408 | 0.353 | 11 |
| `t2_gap_45` | 58 | possible | SIMD faster | 1.08x [1.01x-1.16x] | 0.870 | 0.864 | 11 |
| `t2_lotsizing_48` | 80 | possible | no detectable effect | 1.02x [0.95x-1.10x] | 4.092 | 3.622 | 11 |
| `t2_binpack_44` | 58 | possible | no detectable effect | 1.00x [0.98x-1.02x] | 1.004 | 1.005 | 11 |
| `t2_setcover_50` | 70 | possible | SIMD faster | 1.13x [1.02x-1.25x] | 0.207 | 0.154 | 11 |
| `t2_mad_g2_i8` | 72 | possible | SIMD slower | 0.84x [0.73x-0.96x] | 0.140 | 0.170 | 11 |
| `t2_mad_g3_i9` | 108 | possible | no detectable effect | 1.06x [0.99x-1.14x] | 0.148 | 0.137 | 11 |
| `t2_mad_g4_i12` | 156 | possible | no detectable effect | 0.92x [0.79x-1.06x] | 0.322 | 0.380 | 11 |
| `t2_mad_rand_g2_i8` | 72 | possible | no detectable effect | 0.99x [0.95x-1.04x] | 3.244 | 3.144 | 11 |
| `t2_mad_rand_g3_i9` | 108 | possible | no detectable effect | 1.00x [0.98x-1.03x] | 17.421 | 17.306 | 11 |
| `t3_mkp_200` | 208 | possible | no detectable effect | 1.10x [0.97x-1.25x] | 24.347 | 22.143 | 5 |
| `t3_cflp_300` | 334 | possible | no detectable effect | 1.02x [0.95x-1.09x] | 6.346 | 6.279 | 5 |
| `t3_lotsizing_504` | 840 | possible | no detectable effect | 1.03x [0.99x-1.06x] | 80.690 | 81.155 | 5 |
| `t3_sched_1000` | 1100 | possible | no detectable effect | 0.99x [0.82x-1.20x] | 8.627 | 7.755 | 5 |
| `t3_mad_g5_i20` | 240 | possible | no detectable effect | 1.07x [0.88x-1.31x] | 0.567 | 0.475 | 5 |
| `t3_mad_g6_i30` | 354 | possible | no detectable effect | 1.05x [0.96x-1.15x] | 0.881 | 0.883 | 5 |
| `t3_mad_g10_i100` | 1340 | possible | no detectable effect | 1.01x [0.91x-1.13x] | 7.929 | 7.877 | 5 |
| `t3_mad_g4_i1000` | 5096 | possible | no detectable effect | 1.06x [0.99x-1.12x] | 31.275 | 28.811 | 5 |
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
| `t1_mip_float_obj` | **0.00** (1 / 0) | 0.01 (1 / 0) | 0.01 (1) | 0.01 (3) | 0.002 | 64.95 | 58.90 |
| `t1_whiskas` | **0.01** (1 / 0) | 0.01 (1 / 0) | 0.01 (1) | 0.01 (1) | 0.004 | 0.52 | 0.52 |
| `t1_furniture` | **0.02** (1 / 0) | 0.01 (1 / 0) | 0.02 (1) | 0.01 (1) | 0.003 | 1075.00 | 1075.00 |
| `t1_knapsack_12` | **0.10** (1 / 8) | 0.12 (2 / 8) | 0.17 (18) | 0.26 (35) | 0.008 | 513.24 | 578.65 |
| `t1_infeasible_mip` | **0.00** (0 / 0) | 0.00 (0 / 0) | 0.00 (0) | 0.00 (0) | 0.002 | 0.00 | 1.50 |
| `t1_mad_g2_i4` | **0.06** (1 / 0) | 0.06 (1 / 0) | 0.07 (1) | 0.59 (4) | 0.091 | 2400.00 | 2400.00 |
| `t1_mad_rand_g2_i4` | **0.54** (2 / 0) | 0.60 (12 / 0) | 0.58 (12) | 0.83 (109) | 0.112 | 4601.00 | 4257.00 |
| `t2_mkp_30` | **2.42** (5 / 9) | 3.31 (40 / 9) | 1.21 (51) | 1.10 (61) | 0.029 | 1917.24 | 1966.92 |
| `t2_mkp_50` | **5.46** (1 / 4) | 15.71 (2 / 4) | 6.08 (118) | 5.62 (111) | 0.045 | 2620.01 | 2648.37 |
| `t2_cflp_36` | **0.17** (1 / 2) | 0.25 (3 / 2) | 0.19 (7) | 0.20 (7) | 0.027 | 801.17 | 781.97 |
| `t2_cflp_49` | **0.41** (1 / 10) | 0.69 (4 / 10) | 0.38 (9) | 0.34 (9) | 0.041 | 909.02 | 827.30 |
| `t2_gap_45` | **0.87** (1 / 9) | 0.44 (1 / 9) | 1.85 (41) | 2.17 (60) | 0.030 | 195.18 | 178.04 |
| `t2_lotsizing_48` | **4.09** (2 / 37) | 7.32 (25 / 37) | 3.57 (162) | 3.73 (199) | 0.068 | 2245.81 | 2052.34 |
| `t2_binpack_44` | **1.00** (2 / 6) | 1.51 (5 / 6) | 9.38 (772) | 30.12 (1941) | 0.030 | 30.32 | 29.30 |
| `t2_setcover_50` | **0.21** (1 / 6) | 0.42 (2 / 6) | 0.72 (6) | 0.70 (6) | 0.035 | 58.10 | 56.84 |
| `t2_mad_g2_i8` | **0.14** (1 / 0) | 0.93 (8 / 0) | 0.78 (8) | 0.77 (9) | 0.106 | 2400.00 | 2400.00 |
| `t2_mad_g3_i9` | **0.15** (1 / 0) | 0.14 (2 / 0) | 0.15 (2) | 2.84 (13) | 0.266 | 4800.00 | 4800.00 |
| `t2_mad_g4_i12` | **0.32** (1 / 0) | 3.49 (22 / 0) | 3.20 (22) | 5.62 (23) | 0.378 | 8000.00 | 8000.00 |
| `t2_mad_rand_g2_i8` | **3.24** (43 / 0) | 3.13 (112 / 0) | 3.07 (112) | 3.87 (45) | 0.157 | 5975.00 | 5894.00 |
| `t2_mad_rand_g3_i9` | **17.42** (196 / 0) | 34.16 (188 / 0) | 34.30 (188) | 86.90 (682) | 0.298 | 7720.00 | 6060.00 |
| `t3_mkp_200` | **24.35** (250 / 14) | 111.34 (1135 / 16) | 232.62 (5000, `NodeLimit`) | 215.02 (5000, `NodeLimit`) | 0.130 | 12906.80 | 12955.46 |
| `t3_cflp_300` | **6.35** (1 / 28) | 19.74 (54 / 34) | 9.32 (116) | 9.42 (118) | 0.184 | 2187.30 | 2081.53 |
| `t3_lotsizing_504` | **80.69** (2 / 206) | 122.54 (376 / 206) | 250.06 (2746, `TimeLimit`) | 250.01 (2863, `TimeLimit`) | 0.740 | 13120.44 | 10518.99 |
| `t3_sched_1000` | **8.63** (31 / 55) | 28.43 (87 / 53) | 250.02 (1681, `TimeLimit`) | 250.07 (1689, `TimeLimit`) | 0.232 | 46818.28 | 46971.09 |
| `t3_mad_g5_i20` | **0.57** (1 / 0) | 3.36 (17 / 0) | 2.90 (17) | 0.55 (1) | 0.664 | 12000.00 | 12000.00 |
| `t3_mad_g6_i30` | **0.88** (1 / 0) | 9.15 (58 / 0) | 8.54 (58) | 14.49 (74) | 1.626 | 16800.00 | 16800.00 |
| `t3_mad_g10_i100` | **7.93** (2 / 0) | 22.50 (25 / 0) | 20.25 (25) | 250.19 (153, `TimeLimit`) | 2.714 | 88000.00 | 88000.00 |
| `t3_mad_g4_i1000` | **31.27** (1 / 0) | 35.81 (2 / 0) | 31.98 (2) | 250.51 (9, `TimeLimit`) | 60.131 | 208000.00 | 208000.00 |
<!-- END GENERATED:FULL_CHECKPOINT_TABLE -->

## 6. Linear Sum Assignment (`goblin/assign` vs. `scipy.optimize.linear_sum_assignment`)

The 22-family synthetic Linear Sum Assignment corpus (`testdata/assign_corpus/manifest.json`; 11 randomized trials per family for Tiers 1-2 and 5 for Tier 3, 200 instances in total) compares pure-Go `assign.LinearSumFlat` against SciPy's C++ `rectangular_lsap` extension in warm state on bit-identical `float64` cost matrices, timing `linear_sum_assignment` without post-solve NumPy array gather overhead.

### 6.1 Aggregate LSAP Tier Summary

<!-- BEGIN GENERATED:ASSIGN_TIER_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `SciPy Solve / goblin` GeoMean [Clustered 95% CI] | Pooled Trial `SciPy Solve / goblin` | Equal-Family `SciPy Total / goblin` | `goblin` Solve Trial (Med) Sum (ms) | SciPy Solve Trial (Med) Sum (ms) | Per-Instance `SciPy Solve / goblin` Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Micro/Small (`N <= 32`) | 6 (66) | **1.51x** [1.21x-1.88x] | 1.51x | 4.86x | 0.218 (0.0195) | 0.318 (0.0292) | 1.53x [0.88x-2.54x] |
| Tier 2: Medium / Target p90 (`64 <= N <= 256`) | 9 (99) | **2.91x** [1.83x-4.63x] | 2.91x | 2.86x | 9.310 (0.843) | 32.753 (2.973) | 2.51x [1.12x-15.33x] |
| Tier 3: Large Tail (`500 <= N <= 2000`) | 7 (35) | **2.77x** [1.79x-4.28x] | 2.77x | 3.54x | 246.555 (49.225) | 1022.145 (203.952) | 2.40x [1.48x-6.05x] |
| Square families ($m = n$) | 16 (146) | **2.70x** [1.99x-3.66x] | 2.64x | 3.77x | 251.076 (49.176) | 1044.219 (204.991) | 2.26x [0.88x-15.33x] |
| Rectangular families ($m \neq n$, wide and tall) | 6 (54) | **1.74x** [1.26x-2.41x] | 1.64x | 2.98x | 5.007 (0.912) | 10.998 (1.964) | 1.87x [0.99x-2.52x] |
| Degenerate / structured (ties, rank-1, geometric, sparse) | 7 (65) | **2.23x** [1.12x-4.45x] | 2.36x | 2.86x | 36.412 (6.449) | 65.753 (11.343) | 1.82x [0.88x-15.33x] |
| **All 22 synthetic LSAP families** | 22 (200) | **2.39x** [1.88x-3.05x] | 2.32x | 3.54x | 256.083 (50.087) | 1055.216 (206.955) | 2.02x [0.88x-15.33x] |
<!-- END GENERATED:ASSIGN_TIER_SUMMARY_TABLE -->

### 6.2 Full 22-Family LSAP Pipeline Comparison

<!-- BEGIN GENERATED:ASSIGN_PIPELINE_TABLE -->
| Problem ID | Shape ($m \times n$) | Family | Paired `SciPy Solve / goblin` | GoSolve Med (ms) | SciPySolve Med (ms) | GoTotal Med (ms) | SciPyTotal Med (ms) | Go Solve Mean $\pm$ SD (ms) | SciPy Solve Mean $\pm$ SD (ms) | Trial 0 Obj | Parity |
| :--- | :---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `a1_canon_4x4` | $4 \times 4$ | `canonical` | **2.03x** | 0.0005 | 0.0010 | 0.0006 | 0.0120 | $0.0005 \pm 0.0001$ | $0.0010 \pm 0.0002$ | 275.00 | `OK` |
| `a1_unif_10x10` | $10 \times 10$ | `uniform` | **1.54x** | 0.0017 | 0.0025 | 0.0019 | 0.0104 | $0.0017 \pm 0.0004$ | $0.0026 \pm 0.0007$ | 18107.93 | `OK` |
| `a1_ties_20x20` | $20 \times 20$ | `integer_ties` | **1.64x** | 0.0036 | 0.0064 | 0.0046 | 0.0154 | $0.0037 \pm 0.0010$ | $0.0061 \pm 0.0016$ | 4.00 | `OK` |
| `a1_wide_16x32` | $16 \times 32$ | `wide` | **1.16x** | 0.0037 | 0.0040 | 0.0045 | 0.0142 | $0.0035 \pm 0.0006$ | $0.0040 \pm 0.0008$ | 5044.66 | `OK` |
| `a1_tall_32x16` | $32 \times 16$ | `tall` | **1.21x** | 0.0036 | 0.0043 | 0.0044 | 0.0150 | $0.0037 \pm 0.0007$ | $0.0044 \pm 0.0008$ | 2840.65 | `OK` |
| `a1_sparse_24x24` | $24 \times 24$ | `sparse` | **1.64x** | 0.0063 | 0.0110 | 0.0108 | 0.0322 | $0.0068 \pm 0.0021$ | $0.0108 \pm 0.0017$ | 2261.00 | `OK` |
| `a2_unif_64x64` | $64 \times 64$ | `uniform` | **2.58x** | 0.0292 | 0.0710 | 0.0365 | 0.0962 | $0.0273 \pm 0.0065$ | $0.0691 \pm 0.0104$ | 16825.55 | `OK` |
| `a2_unif_100x100` | $100 \times 100$ | `uniform` | **3.14x** | 0.0563 | 0.176 | 0.0901 | 0.225 | $0.0571 \pm 0.0111$ | $0.178 \pm 0.0278$ | 15794.03 | `OK` |
| `a2_ties_100x100` | $100 \times 100$ | `integer_ties` | **1.99x** | 0.0486 | 0.0962 | 0.0741 | 0.144 | $0.0482 \pm 0.0039$ | $0.0967 \pm 0.0140$ | 1.00 | `OK` |
| `a2_geom_100x100` | $100 \times 100$ | `geometric` | **1.60x** | 0.140 | 0.220 | 0.161 | 0.263 | $0.151 \pm 0.0490$ | $0.238 \pm 0.0564$ | 610058.93 | `OK` |
| `a2_rank1_100x100` | $100 \times 100$ | `rank1` | **11.99x** | 0.0603 | 0.691 | 0.0760 | 0.767 | $0.0579 \pm 0.0080$ | $0.688 \pm 0.0145$ | 20173201.47 | `OK` |
| `a2_wide_80x200` | $80 \times 200$ | `wide` | **1.99x** | 0.0367 | 0.0699 | 0.0633 | 0.141 | $0.0359 \pm 0.0034$ | $0.0716 \pm 0.0073$ | 3410.92 | `OK` |
| `a2_tall_200x80` | $200 \times 80$ | `tall` | **1.91x** | 0.0402 | 0.0794 | 0.0659 | 0.151 | $0.0426 \pm 0.0095$ | $0.0803 \pm 0.0068$ | 4329.48 | `OK` |
| `a2_max_128x128` | $128 \times 128$ | `maximize` | **3.34x** | 0.0832 | 0.283 | 0.111 | 0.359 | $0.0858 \pm 0.0118$ | $0.286 \pm 0.0334$ | 1233885.41 | `OK` |
| `a2_unif_256x256` | $256 \times 256$ | `uniform` | **3.76x** | 0.349 | 1.287 | 0.449 | 1.701 | $0.340 \pm 0.0570$ | $1.270 \pm 0.121$ | 14858.73 | `OK` |
| `a3_unif_500x500` | $500 \times 500$ | `uniform` | **4.11x** | 1.251 | 5.269 | 1.640 | 7.893 | $1.326 \pm 0.223$ | $5.403 \pm 0.388$ | 16720.22 | `OK` |
| `a3_ties_500x500` | $500 \times 500$ | `integer_ties` | **1.62x** | 0.936 | 1.491 | 1.488 | 4.239 | $0.930 \pm 0.0894$ | $1.504 \pm 0.0410$ | 0.00 | `OK` |
| `a3_geom_500x500` | $500 \times 500$ | `geometric` | **1.65x** | 5.255 | 8.828 | 5.453 | 9.873 | $5.763 \pm 2.045$ | $9.360 \pm 2.641$ | 1396753.69 | `OK` |
| `a3_wide_250x1000` | $250 \times 1000$ | `wide` | **2.40x** | 0.362 | 0.833 | 0.747 | 3.793 | $0.357 \pm 0.0257$ | $0.854 \pm 0.0664$ | 2515.07 | `OK` |
| `a3_tall_1000x250` | $1000 \times 250$ | `tall` | **2.17x** | 0.465 | 0.973 | 0.851 | 3.727 | $0.456 \pm 0.0211$ | $0.992 \pm 0.0511$ | 2394.37 | `OK` |
| `a3_unif_1000x1000` | $1000 \times 1000$ | `uniform` | **4.70x** | 6.330 | 28.858 | 7.911 | 38.071 | $6.232 \pm 0.623$ | $29.249 \pm 2.264$ | 16203.23 | `OK` |
| `a3_unif_2000x2000` | $2000 \times 2000$ | `uniform` | **4.61x** | 34.625 | 157.700 | 43.341 | 210.719 | $34.247 \pm 4.727$ | $157.066 \pm 11.631$ | 16450.52 | `OK` |
<!-- END GENERATED:ASSIGN_PIPELINE_TABLE -->

### 6.3 LSAP Scalar vs. `GOEXPERIMENT=simd` (`AllAbsLE64`, `MinReducedSkip64`, `InitReducedRow64`, and `Min2ReducedRow64`)

<!-- BEGIN GENERATED:ASSIGN_SIMD_SUMMARY -->
- **Negative controls** (`max(rows, cols) < 32` with no `>= 8x8` tall transpose and either fused square `Minimize` non-sparse path or `rows * cols < 32`, so no AVX2 kernel runs): 2 of 3 have a 95% interval excluding 1.
- **Instances where AVX2 kernels run** (`max(rows, cols) >= 32`, tall `rows > cols` with `>= 8x8`, or fallback `AllAbsLE64`/`ValidateAndNegate64` at `rows * cols >= 32`): 18 faster, 0 slower, 1 with no detectable effect, out of 19.
<!-- END GENERATED:ASSIGN_SIMD_SUMMARY -->

<!-- BEGIN GENERATED:ASSIGN_SIMD_TABLE -->
| Problem ID | Shape ($m \times n$) | `max(m, n)` | AVX2 kernels reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | :---: | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `a1_canon_4x4` | $4 \times 4$ | 4 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.06x [1.03x-1.08x] | 0.0005 | 0.0005 | 11 |
| `a1_unif_10x10` | $10 \times 10$ | 10 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.09x [1.06x-1.12x] | 0.0017 | 0.0016 | 11 |
| `a1_ties_20x20` | $20 \times 20$ | 20 | no (control) | identical source | 0.94x [0.81x-1.08x] | 0.0036 | 0.0036 | 11 |
| `a1_wide_16x32` | $16 \times 32$ | 32 | possible | SIMD faster | 1.12x [1.09x-1.15x] | 0.0037 | 0.0033 | 11 |
| `a1_tall_32x16` | $32 \times 16$ | 32 | possible | SIMD faster | 1.17x [1.11x-1.22x] | 0.0036 | 0.0032 | 11 |
| `a1_sparse_24x24` | $24 \times 24$ | 24 | possible | no detectable effect | 0.98x [0.91x-1.06x] | 0.0063 | 0.0068 | 11 |
| `a2_unif_64x64` | $64 \times 64$ | 64 | possible | SIMD faster | 1.27x [1.21x-1.33x] | 0.0292 | 0.0224 | 11 |
| `a2_unif_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.35x [1.23x-1.48x] | 0.0563 | 0.0425 | 11 |
| `a2_ties_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.68x [1.55x-1.82x] | 0.0486 | 0.0296 | 11 |
| `a2_geom_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.70x [1.63x-1.77x] | 0.140 | 0.0829 | 11 |
| `a2_rank1_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.23x [1.14x-1.32x] | 0.0603 | 0.0483 | 11 |
| `a2_wide_80x200` | $80 \times 200$ | 200 | possible | SIMD faster | 1.28x [1.23x-1.33x] | 0.0367 | 0.0281 | 11 |
| `a2_tall_200x80` | $200 \times 80$ | 200 | possible | SIMD faster | 1.26x [1.05x-1.51x] | 0.0402 | 0.0320 | 11 |
| `a2_max_128x128` | $128 \times 128$ | 128 | possible | SIMD faster | 1.39x [1.23x-1.58x] | 0.0832 | 0.0592 | 11 |
| `a2_unif_256x256` | $256 \times 256$ | 256 | possible | SIMD faster | 1.58x [1.49x-1.68x] | 0.349 | 0.201 | 11 |
| `a3_unif_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 1.61x [1.48x-1.74x] | 1.251 | 0.746 | 5 |
| `a3_ties_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.43x [2.07x-2.85x] | 0.936 | 0.387 | 5 |
| `a3_geom_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.48x [2.33x-2.63x] | 5.255 | 2.018 | 5 |
| `a3_wide_250x1000` | $250 \times 1000$ | 1000 | possible | SIMD faster | 1.87x [1.72x-2.03x] | 0.362 | 0.206 | 5 |
| `a3_tall_1000x250` | $1000 \times 250$ | 1000 | possible | SIMD faster | 1.71x [1.60x-1.82x] | 0.465 | 0.263 | 5 |
| `a3_unif_1000x1000` | $1000 \times 1000$ | 1000 | possible | SIMD faster | 1.60x [1.43x-1.79x] | 6.330 | 4.139 | 5 |
| `a3_unif_2000x2000` | $2000 \times 2000$ | 2000 | possible | SIMD faster | 1.54x [1.49x-1.60x] | 34.625 | 22.426 | 5 |
<!-- END GENERATED:ASSIGN_SIMD_TABLE -->

## 7. Production Binary Footprint and Linker Dead-Code Elimination

Standalone `CGO_ENABLED=0` binaries compiled across the four canonical `goblin/assign` and `goblin` build profiles (`bench/results/goblin_binary_size.json`), verifying that unreferenced `WithCertified`, `WithVIPRTrace`, `encoding/json`, and (in `goblin/assign`) `math/big` symbols are eliminated by the Go linker:

<!-- BEGIN GENERATED:BINARY_SIZE_TABLE -->
| Profile | Default Raw / Stripped (KiB) | `GOEXPERIMENT=simd` Raw / Stripped (KiB) | Stripped Delta vs. Default | `goblin` Text (KiB) | `math/big` Syms | `encoding/json` Syms | `VIPR` Syms | `Certif` Syms |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `assign` default (`LinearSum` + `SolveInto`) | 2822.7 / **1768.2** | 2858.1 / **1832.2** | baseline | 118.7 | `0` | `0` | `0` | `0` |
| `assign` certified (`+ assign.WithCertified(true)`) | 2943.0 / **1844.2** | 2980.7 / **1916.2** | +76.0 KiB (+4.3%) | 177.2 | `0` | `0` | `0` | `17` |
| `goblin` default (`Model.Solve`, `DefaultOptions`) | 6062.5 / **3868.2** | 5942.4 / **3888.2** | baseline | 1224.6 | `131` | `0` | `0` | `0` |
| `goblin` certified + VIPR (`+ WithCertified + WithVIPRTrace`) | 7626.6 / **4928.2** | 7478.4 / **4948.2** | +1060.0 KiB (+27.4%) | 1861.6 | `151` | `0` | `241` | `21` |
<!-- END GENERATED:BINARY_SIZE_TABLE -->

## 8. Combinatorial Group-Item Allocation (Automatic `Model.Solve` Dispatch vs. Pure Branch-and-Cut)

The 13-family combinatorial MAD corpus (`testdata/mad_corpus/manifest.json`; 131 randomized trials across the `pmad_base_g10_i2` base instance with exact Trial-0 optimum `24137`, 8 PMAD families across $G \in \{6, 10, 20\}$, $I \in \{4..12\}$, and $\lambda \in \{0.25, 1.0\}$, plus 4 random-weight controls) evaluates default `Model.Solve` (automatic algebraic MAD detection routed to `internal/mad`, alongside internal `StrategyDP` and `StrategyBruteForce` breakdowns when DFS states are at most `250,000`) against 250 ms-capped pure Branch-and-Cut (`WithCombinatorialSearch(false)` on `BackendGo`, in-process `BackendCBC`, and Python `PuLP + CBC` subprocess execution) with `1e-9` combinatorial parity and `[BestBound, Incumbent]` containment.

### 8.1 Aggregate Combinatorial MAD Summary

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Auto Trial (Med) Sum (ms) | DP Trial (Med) Sum (ms) | DFS Trial (Med) Sum (ms) | MILP Go Trial (Med) Sum (ms) [Opt] | In-Process CBC Trial (Med) Sum (ms) [Opt] | Python PuLP+CBC Trial (Med) Sum (ms) [Opt] | Equal-Family `MILP Go / Auto` [95% CI] | Equal-Family `CBC / Auto` [95% CI] | Equal-Family `Python / Auto` [95% CI] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| PMAD base (`G = 10, I = 2`) | 1 (11) | 0.399 (0.0356) | 0.105 (0.0093) | 1.006 (0.0910) | 914.4 (16.7) [8/11] | 737.5 (67.3) [11/11] | 1653.9 (184.2) [11/11] | **783.2x** | **1685.6x** | **3428.4x** |
| PMAD small & medium (`I <= 10`) | 6 (66) | 94.388 (8.528) | 91.905 (8.349) | 396.603 (36.173) [2/6] | 15669.2 (1500.5) [9/66] | 12836.6 (1180.6) [27/66] | 16155.4 (1468.9) [23/66] | **435.1x** [81.9x-2312.2x] | **317.0x** [86.7x-1160.0x] | **444.8x** [94.2x-2100.5x] |
| PMAD large (`I = 12`) | 2 (10) | 290.634 (58.155) | 287.774 (57.453) | skip (>250k) | 2501.6 (500.3) [0/10] | 2545.2 (508.5) [0/10] | 2778.8 (555.5) [0/10] | **9.3x** [0.1x-1375.8x] | **9.4x** [0.1x-1205.2x] | **10.3x** [0.1x-945.0x] |
| Random-weight MAD controls (`I <= 12`) | 4 (44) | 5.027 (0.444) | 4.114 (0.376) | 297.575 (26.908) | 2223.9 (260.5) [39/44] | 3915.2 (375.4) [35/44] | 5092.1 (515.1) [34/44] | **120.0x** [20.0x-721.4x] | **591.6x** [274.5x-1275.2x] | **1157.8x** [556.5x-2408.7x] |
| **All 13 combinatorial MAD families** | 13 (131) | 390.447 (67.162) | 383.898 (66.188) | 695.184 (63.172) [7/13] | 21309.1 (2278.0) [56/131] | 20034.4 (2131.8) [73/131] | 25680.2 (2723.7) [68/131] | **169.5x** [54.8x-523.6x] | **254.4x** [88.0x-735.6x] | **391.5x** [117.2x-1307.6x] |
<!-- END GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->

### 8.2 Full 13-Family Combinatorial MAD Pipeline Comparison

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
| Problem ID | $G \times I \times T$ | $\lambda$ | Auto Strategy | Auto Med (ms) | DP Med (ms) | DFS Med (ms) | MILP Go 250 ms | In-Process CBC 250 ms | Python PuLP+CBC 250 ms | Trial 0 Obj | Parity |
| :--- | :---: | ---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `pmad_base_g10_i2` | $10 \times 2 \times 6$ | 1.00 | `DP` | 0.0356 | 0.0093 | 0.0910 | 16.73 (8/11 opt) | 67.32 (`Optimal`) | 184.21 (`Optimal`) | 24137.0 | `OK` |
| `pmad_g6_i6_lam025` | $6 \times 6 \times 6$ | 0.25 | `DP` | 0.112 | 0.0865 | 27.310 | 250.03 (5/11 opt) | 112.74 (`Optimal`) | 181.23 (`Optimal`) | 13259.5 | `OK` |
| `pmad_g6_i10_lam10` | $6 \times 10 \times 6$ | 1.00 | `DP` | 2.672 | 2.710 | skip (>250k) | 250.09 (`TimeLimit`) | 252.05 (1/11 opt) | 275.97 (`TimeLimit`) | 14018.0 | `OK` |
| `pmad_g6_i12_lam025` | $6 \times 12 \times 6$ | 0.25 | `DP` | 18.053 | 17.846 | skip (>250k) | 250.12 (`TimeLimit`) | 251.31 (`TimeLimit`) | 267.63 (`TimeLimit`) | 9787.0 | `OK` |
| `pmad_g10_i4_lam025` | $10 \times 4 \times 6$ | 0.25 | `DP` | 0.0640 | 0.0334 | 8.863 | 250.03 (4/11 opt) | 55.27 (`Optimal`) | 154.36 (`Optimal`) | 23954.0 | `OK` |
| `pmad_g10_i8_lam10` | $10 \times 8 \times 6$ | 1.00 | `DP` | 0.761 | 0.709 | skip (>250k) | 250.12 (`TimeLimit`) | 253.42 (3/11 opt) | 284.46 (`TimeLimit`) | 21928.0 | `OK` |
| `pmad_g10_i10_lam025` | $10 \times 10 \times 6$ | 0.25 | `DP` | 4.615 | 4.553 | skip (>250k) | 250.10 (`TimeLimit`) | 252.37 (1/11 opt) | 284.90 (1/11 opt) | 22570.0 | `OK` |
| `pmad_g20_i6_lam10` | $20 \times 6 \times 6$ | 1.00 | `DP` | 0.304 | 0.257 | skip (>250k) | 250.11 (`TimeLimit`) | 254.76 (`TimeLimit`) | 287.99 (`TimeLimit`) | 43530.0 | `OK` |
| `pmad_g20_i12_lam10` | $20 \times 12 \times 6$ | 1.00 | `DP` | 40.102 | 39.608 | skip (>250k) | 250.19 (`TimeLimit`) | 257.16 (`TimeLimit`) | 287.87 (`TimeLimit`) | 38256.0 | `OK` |
| `mad_comb_rand_g2_i4` | $2 \times 4 \times 6$ | 0.00 | `BruteForce` | 0.0151 | 0.0038 | 0.0022 | 0.52 (`Optimal`) | 10.78 (`Optimal`) | 35.45 (`Optimal`) | 4601.0 | `OK` |
| `mad_comb_rand_g2_i8` | $2 \times 8 \times 6$ | 0.00 | `BruteForce` | 0.0369 | 0.0307 | 0.0186 | 3.13 (`Optimal`) | 12.55 (`Optimal`) | 46.20 (`Optimal`) | 5975.0 | `OK` |
| `mad_comb_rand_g3_i9` | $3 \times 9 \times 6$ | 0.00 | `DP` | 0.0656 | 0.0430 | 0.251 | 17.75 (`Optimal`) | 100.96 (`Optimal`) | 168.50 (`Optimal`) | 7720.0 | `OK` |
| `mad_comb_rand_g4_i12` | $4 \times 12 \times 6$ | 0.00 | `DP` | 0.327 | 0.299 | 26.636 | 239.07 (6/11 opt) | 251.07 (2/11 opt) | 264.94 (1/11 opt) | 7905.0 | `OK` |
<!-- END GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
