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
- **Unified telemetry source**: fingerprint `3bc98d0668cbe0f6` (working tree on top of commit `d4c2e3e264e939c3b0b421e1bb5f51904d82b08a`), Go toolchains default `go1.27.3-X:nodwarf5` and SIMD `go1.27.3-X:simd`, Linux kernel `6.18.64-gentoo-r1-x86_64`; the documentation gate rejects any telemetry file whose commit, fingerprint, toolchain SIMD mode, or kernel differs.
- **CPU affinity**: goblin `4`; Python + CBC `4`; Python + SciPy `4`.
- **Python MILP reference**: PuLP `4.2.0`, `CBC devel (git:c1c171ec)` (`cbc`, SHA-256 `0be2af228dd0056d`, `ratioGap=1e-6`, `allowableGap=1e-6`).
- **Python LSAP reference**: SciPy `1.18.1` (`scipy.optimize.linear_sum_assignment`, C++ `rectangular_lsap`), NumPy `2.5.4`.
- **CBC subprocess spawn floor**: 6.67 ms median on a 1-variable MILP and 6.24 ms median on a 1-variable LP (measured separately for provenance; summary tables report unadjusted wall times and paired ratios without floor subtraction).
- **goblin `WithCBC()` backend**: COIN-OR CBC/CLP `devel` (commit `c1c171ec`, vendored in `third_party/Cbc` and built with `-O3 -DNDEBUG`), linked in-process through `cgo` when built with `-tags cbc` (`gb.WithCBC()`). Both Python `PuLP + CBC` and in-process `BackendCBC` run the same `c1c171ec` solver stack at matching `1e-6` relative and absolute MIP gap tolerances; untouched default settings map `MaxCutPasses` to `passC = 30` on `BackendCBC`, neither backend caps nodes by default, and both honor explicit `WithMaxNodes` and `WithMaxCutPasses` overrides.
<!-- END GENERATED:PROVENANCE -->

## 2. Aggregate Workload Tier Summary

Tier 1 micro-models are dominated by Python subprocess spawn overhead, and the planted-gap MAD family is constructed so that root heuristics close the gap without branching; the bold row isolates solver-dominated Tier 2 and Tier 3 non-planted MILPs across paired trial instances.

<!-- BEGIN GENERATED:TIER_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `Py / Go` GeoMean [Clustered 95% CI] | Pooled Trial `Py / Go` | Equal-Family `Go / CBC` | `Go` Trial (Med) Sum (ms) | `CBC` Trial (Med) Sum (ms) | `Py` Trial (Med) Sum (ms) | Per-Instance `Py / Go` Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Canonical micro-models (`N <= 26`, spawn-dominated) | 10 (110) | **390.91x** [174.68x-874.82x] | 390.91x | 0.05x | 8.8 (0.7) | 148.4 (14.0) | 1093.9 (102.5) | 572.85x [41.59x-2681.82x] |
| Tier 2: Target p90 MILPs (`30 <= N <= 84`) | 13 (143) | **18.90x** [11.50x-31.05x] | 18.90x | 0.19x | 540.5 (36.4) | 1697.9 (150.0) | 4324.4 (418.6) | 22.65x [1.32x-136.29x] |
| Tier 3: Large tail MILPs (`145 <= N <= 4036`) | 8 (40) | **9.51x** [4.57x-19.80x] | 9.51x | 0.27x | 880.4 (164.7) | 2500.1 (508.7) | 6188.8 (1065.2) | 9.40x [1.06x-61.56x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **12.44x** [7.29x-21.20x] | 13.71x | 0.22x | 1098.0 (154.2) | 2879.2 (375.2) | 6771.2 (982.6) | 12.93x [1.32x-136.29x] |
| Tier 3 non-MAD MILPs | 4 (20) | **7.32x** [1.28x-41.84x] | 7.32x | 0.30x | 567.5 (118.7) | 1238.6 (230.0) | 2794.5 (594.9) | 5.17x [1.44x-61.56x] |
| Planted-gap MAD family (zero root LP gap by design) | 8 (64) | **24.84x** [11.15x-55.33x] | 32.28x | 0.18x | 323.8 (47.0) | 1331.0 (284.6) | 3846.8 (510.8) | 38.93x [1.06x-147.85x] |
| Random-weight MAD (negative controls) | 3 (33) | **16.07x** [0.78x-332.24x] | 16.07x | 0.19x | 316.6 (21.9) | 965.6 (94.8) | 2251.1 (246.8) | 14.32x [1.32x-113.14x] |
| All non-planted families (Tiers 1-3) | 23 (229) | **50.51x** [20.94x-121.83x] | 61.85x | 0.12x | 1105.8 (154.9) | 3015.4 (388.1) | 7760.3 (1075.5) | 46.35x [1.32x-2681.82x] |
| All 31 synthetic corpus families | 31 (293) | **42.06x** [21.49x-82.33x] | 53.66x | 0.13x | 1429.6 (201.9) | 4346.4 (672.7) | 11607.2 (1586.3) | 41.59x [1.06x-2681.82x] |
<!-- END GENERATED:TIER_SUMMARY_TABLE -->

### 2.1 Pure-Go vs. In-Process C++ CBC Aggregate Summary

Comparing `BackendGo` directly against in-process `BackendCBC` removes Python MPS formatting and subprocess spawn overhead across the same five workload subsets:

<!-- BEGIN GENERATED:CBC_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `BackendCBC / BackendGo` Total [Clustered 95% CI] | Equal-Family `BackendCBC / BackendGo` Solve [Clustered 95% CI] | `BackendGo` Trial (Med) Sum (ms) | `BackendCBC` Trial (Med) Sum (ms) | Per-Instance `CBC / Go` Total Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Micro-models (`N <= 26`) | 10 (110) | **21.48x** [8.76x-52.68x] | **42.12x** [13.45x-131.92x] | 8.8 (0.7) | 148.4 (14.0) | 16.61x [2.71x-142.33x] |
| Tier 2: Medium MILPs (`30 <= N <= 84`) | 13 (143) | **5.38x** [3.92x-7.38x] | **6.06x** [4.20x-8.73x] | 540.5 (36.4) | 1697.9 (150.0) | 5.32x [0.57x-42.56x] |
| Tier 3: Large MILPs (`145 <= N <= 4036`) | 8 (40) | **3.68x** [2.11x-6.40x] | **4.09x** [2.26x-7.43x] | 880.4 (164.7) | 2500.1 (508.7) | 3.67x [0.40x-13.92x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **4.61x** [3.13x-6.79x] | **4.85x** [3.19x-7.37x] | 1098.0 (154.2) | 2879.2 (375.2) | 5.04x [0.57x-42.56x] |
| All 31 synthetic families | 31 (293) | **7.62x** [5.07x-11.46x] | **10.23x** [6.06x-17.28x] | 1429.6 (201.9) | 4346.4 (672.7) | 6.76x [0.40x-142.33x] |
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
| `t1_std_lp` | 3 | 3 | **640.4x** [436.8x-816.0x] | 0.01 | 6.25 | 0.00 | 6.20 | 0.005 | 0.049 | `OK` |
| `t1_std_lp_max` | 3 | 3 | **630.1x** [495.8x-863.1x] | 0.01 | 6.27 | 0.00 | 6.22 | 0.005 | 0.049 | `OK` |
| `t1_std_mip` | 3 | 3 | **682.7x** [501.1x-993.9x] | 0.01 | 7.62 | 0.01 | 7.55 | 0.006 | 0.059 | `OK` |
| `t1_mip_float_obj` | 3 | 3 | **1010.5x** [896.2x-1138.8x] | 0.01 | 7.77 | 0.00 | 7.71 | 0.003 | 0.063 | `OK` |
| `t1_whiskas` | 6 | 5 | **542.9x** [296.0x-641.6x] | 0.01 | 6.66 | 0.01 | 6.56 | 0.006 | 0.084 | `OK` |
| `t1_furniture` | 2 | 3 | **316.2x** [94.7x-1163.8x] | 0.02 | 8.93 | 0.02 | 8.79 | 0.004 | 0.065 | `OK` |
| `t1_knapsack_12` | 12 | 3 | **101.6x** [50.5x-311.2x] | 0.11 | 9.27 | 0.10 | 9.17 | 0.008 | 0.091 | `OK` |
| `t1_infeasible_mip` | 2 | 1 | **2261.4x** [1821.1x-2681.8x] | 0.00 | 6.22 | 0.00 | 6.18 | 0.002 | 0.044 | `OK` |
| `t1_mad_g2_i4` | 26 | 34 | **116.9x** [69.1x-147.8x] | 0.07 | 9.59 | 0.05 | 9.37 | 0.028 | 0.219 | `OK` |
| `t1_mad_rand_g2_i4` | 26 | 34 | **64.9x** [41.6x-113.1x] | 0.49 | 33.92 | 0.47 | 33.67 | 0.028 | 0.242 | `OK` |
| `t2_mkp_30` | 30 | 6 | **10.1x** [5.1x-14.9x] | 2.41 | 28.37 | 2.39 | 28.19 | 0.022 | 0.173 | `OK` |
| `t2_mkp_50` | 50 | 8 | **5.0x** [2.5x-26.9x] | 5.04 | 17.40 | 5.01 | 17.13 | 0.031 | 0.258 | `OK` |
| `t2_cflp_36` | 36 | 11 | **54.9x** [21.9x-136.3x] | 0.17 | 10.22 | 0.15 | 10.02 | 0.020 | 0.184 | `OK` |
| `t2_cflp_49` | 49 | 13 | **31.1x** [16.4x-82.7x] | 0.43 | 10.86 | 0.38 | 10.63 | 0.038 | 0.220 | `OK` |
| `t2_gap_45` | 45 | 13 | **18.3x** [4.2x-64.1x] | 0.88 | 14.73 | 0.85 | 14.52 | 0.026 | 0.204 | `OK` |
| `t2_lotsizing_48` | 48 | 32 | **11.7x** [5.1x-27.4x] | 3.98 | 68.42 | 3.92 | 68.17 | 0.034 | 0.244 | `OK` |
| `t2_binpack_44` | 44 | 14 | **12.8x** [5.2x-24.0x] | 1.03 | 13.45 | 1.00 | 13.26 | 0.024 | 0.197 | `OK` |
| `t2_setcover_50` | 50 | 20 | **49.0x** [6.5x-130.5x] | 0.19 | 11.38 | 0.15 | 11.09 | 0.039 | 0.309 | `OK` |
| `t2_mad_g2_i8` | 34 | 38 | **43.0x** [38.9x-45.8x] | 0.22 | 9.44 | 0.16 | 9.16 | 0.059 | 0.286 | `OK` |
| `t2_mad_g3_i9` | 54 | 54 | **51.2x** [39.0x-62.7x] | 0.19 | 10.11 | 0.13 | 9.70 | 0.056 | 0.415 | `OK` |
| `t2_mad_g4_i12` | 84 | 72 | **24.2x** [19.2x-29.3x] | 0.48 | 11.37 | 0.34 | 10.75 | 0.142 | 0.599 | `OK` |
| `t2_mad_rand_g2_i8` | 34 | 38 | **9.4x** [3.5x-25.0x] | 3.29 | 46.71 | 3.21 | 46.42 | 0.048 | 0.307 | `OK` |
| `t2_mad_rand_g3_i9` | 54 | 54 | **6.8x** [1.3x-28.8x] | 18.12 | 166.20 | 18.05 | 165.76 | 0.064 | 0.440 | `OK` |
| `t3_mkp_200` | 200 | 8 | **4.3x** [3.3x-5.3x] | 23.01 | 113.87 | 22.89 | 113.26 | 0.083 | 0.607 | `OK` |
| `t3_cflp_300` | 300 | 34 | **31.2x** [7.9x-61.6x] | 6.73 | 245.47 | 6.51 | 244.55 | 0.110 | 0.917 | `OK` |
| `t3_lotsizing_504` | 504 | 336 | **2.5x** [1.4x-4.2x] | 81.01 | 155.06 | 80.78 | 153.11 | 0.242 | 1.905 | `OK` |
| `t3_sched_1000` | 1000 | 100 | **8.7x** [4.1x-14.8x] | 7.93 | 80.49 | 7.60 | 77.54 | 0.340 | 2.757 | `OK` |
| `t3_mad_g5_i20` | 145 | 95 | **25.2x** [15.7x-31.9x] | 0.78 | 17.88 | 0.55 | 16.77 | 0.158 | 1.085 | `OK` |
| `t3_mad_g6_i30` | 234 | 120 | **16.3x** [9.4x-23.5x] | 1.04 | 19.33 | 0.83 | 17.50 | 0.357 | 1.761 | `OK` |
| `t3_mad_g10_i100` | 1090 | 250 | **5.7x** [1.1x-13.9x] | 8.20 | 60.86 | 7.29 | 52.61 | 1.342 | 8.109 | `OK` |
| `t3_mad_g4_i1000` | 4036 | 1060 | **10.0x** [4.4x-23.9x] | 36.02 | 372.24 | 30.30 | 337.35 | 4.506 | 34.448 | `OK` |
<!-- END GENERATED:FULL_PIPELINE_TABLE -->

## 4. Scalar vs. `GOEXPERIMENT=simd` Build

Ratios are geometric means of per-trial `scalar / SIMD` solve times over the same instances, with 95% t-intervals on the log ratios. "Reachable" is a necessary condition only: the AVX2 `Dot64`/`Axpy64`/`Scale64` paths need a slice of length at least 32, which requires `n + m >= 32`.

<!-- BEGIN GENERATED:SIMD_SUMMARY -->
- **Negative controls** (`n + m < 32`, no AVX2 kernel can run): 3 of 8 have a 95% interval excluding 1. Observed shifts on these micro-models reflect binary code layout and run-to-run variance under `GOEXPERIMENT=simd`, not vector execution.
- **Instances where AVX2 can run**: 2 faster, 0 slower, 21 with no detectable effect, out of 23.
<!-- END GENERATED:SIMD_SUMMARY -->

<!-- BEGIN GENERATED:SIMD_EFFECT_TABLE -->
| Problem ID | `n + m` | AVX2 `Dot64`/`Axpy64` reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `t1_std_lp` | 6 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.95x [0.89x-1.00x] | 0.004 | 0.005 | 11 |
| `t1_std_lp_max` | 6 | no (control) | identical source | 1.02x [0.96x-1.09x] | 0.004 | 0.004 | 11 |
| `t1_std_mip` | 6 | no (control) | identical source | 0.99x [0.95x-1.02x] | 0.005 | 0.005 | 11 |
| `t1_mip_float_obj` | 6 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.98x [0.96x-0.99x] | 0.004 | 0.004 | 11 |
| `t1_whiskas` | 11 | no (control) | identical source | 1.00x [0.99x-1.01x] | 0.005 | 0.005 | 11 |
| `t1_furniture` | 5 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.06x [1.03x-1.09x] | 0.016 | 0.015 | 11 |
| `t1_knapsack_12` | 15 | no (control) | identical source | 1.01x [0.99x-1.03x] | 0.100 | 0.101 | 11 |
| `t1_infeasible_mip` | 3 | no (control) | identical source | 1.02x [0.94x-1.10x] | 0.000 | 0.000 | 11 |
| `t1_mad_g2_i4` | 60 | possible | SIMD faster | 1.04x [1.01x-1.06x] | 0.047 | 0.043 | 11 |
| `t1_mad_rand_g2_i4` | 60 | possible | no detectable effect | 1.02x [0.97x-1.07x] | 0.467 | 0.467 | 11 |
| `t2_mkp_30` | 36 | possible | no detectable effect | 0.99x [0.98x-1.00x] | 2.385 | 2.440 | 11 |
| `t2_mkp_50` | 58 | possible | no detectable effect | 1.00x [0.98x-1.02x] | 5.010 | 5.079 | 11 |
| `t2_cflp_36` | 47 | possible | no detectable effect | 1.01x [0.97x-1.05x] | 0.152 | 0.165 | 11 |
| `t2_cflp_49` | 62 | possible | no detectable effect | 1.02x [1.00x-1.05x] | 0.378 | 0.369 | 11 |
| `t2_gap_45` | 58 | possible | no detectable effect | 1.01x [0.99x-1.03x] | 0.849 | 0.846 | 11 |
| `t2_lotsizing_48` | 80 | possible | no detectable effect | 0.99x [0.98x-1.00x] | 3.923 | 4.048 | 11 |
| `t2_binpack_44` | 58 | possible | no detectable effect | 1.01x [1.00x-1.02x] | 1.001 | 0.985 | 11 |
| `t2_setcover_50` | 70 | possible | no detectable effect | 1.01x [0.99x-1.02x] | 0.150 | 0.148 | 11 |
| `t2_mad_g2_i8` | 72 | possible | no detectable effect | 0.99x [0.93x-1.05x] | 0.161 | 0.159 | 11 |
| `t2_mad_g3_i9` | 108 | possible | no detectable effect | 1.05x [0.99x-1.10x] | 0.131 | 0.127 | 11 |
| `t2_mad_g4_i12` | 156 | possible | no detectable effect | 1.02x [0.98x-1.07x] | 0.338 | 0.335 | 11 |
| `t2_mad_rand_g2_i8` | 72 | possible | no detectable effect | 1.00x [0.94x-1.05x] | 3.205 | 3.011 | 11 |
| `t2_mad_rand_g3_i9` | 108 | possible | no detectable effect | 1.01x [0.99x-1.03x] | 18.051 | 16.901 | 11 |
| `t3_mkp_200` | 208 | possible | no detectable effect | 1.03x [0.99x-1.08x] | 22.888 | 21.744 | 5 |
| `t3_cflp_300` | 334 | possible | no detectable effect | 1.01x [0.96x-1.05x] | 6.507 | 6.229 | 5 |
| `t3_lotsizing_504` | 840 | possible | no detectable effect | 1.00x [0.96x-1.04x] | 80.783 | 79.720 | 5 |
| `t3_sched_1000` | 1100 | possible | no detectable effect | 1.01x [0.98x-1.03x] | 7.595 | 7.372 | 5 |
| `t3_mad_g5_i20` | 240 | possible | no detectable effect | 1.07x [0.89x-1.27x] | 0.546 | 0.433 | 5 |
| `t3_mad_g6_i30` | 354 | possible | no detectable effect | 0.96x [0.88x-1.05x] | 0.826 | 0.870 | 5 |
| `t3_mad_g10_i100` | 1340 | possible | no detectable effect | 0.99x [0.90x-1.09x] | 7.292 | 7.875 | 5 |
| `t3_mad_g4_i1000` | 5096 | possible | SIMD faster | 1.10x [1.04x-1.15x] | 30.300 | 27.519 | 5 |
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
| `t1_whiskas` | **0.01** (1 / 0) | 0.00 (1 / 0) | 0.01 (1) | 0.00 (1) | 0.004 | 0.52 | 0.52 |
| `t1_furniture` | **0.02** (1 / 0) | 0.01 (1 / 0) | 0.01 (1) | 0.01 (1) | 0.003 | 1075.00 | 1075.00 |
| `t1_knapsack_12` | **0.10** (1 / 8) | 0.12 (2 / 8) | 0.16 (18) | 0.25 (35) | 0.008 | 513.24 | 578.65 |
| `t1_infeasible_mip` | **0.00** (0 / 0) | 0.00 (0 / 0) | 0.00 (0) | 0.00 (0) | 0.001 | 0.00 | 1.50 |
| `t1_mad_g2_i4` | **0.05** (1 / 0) | 0.05 (1 / 0) | 0.06 (1) | 0.59 (4) | 0.089 | 2400.00 | 2400.00 |
| `t1_mad_rand_g2_i4` | **0.47** (2 / 0) | 0.57 (12 / 0) | 0.56 (12) | 0.80 (109) | 0.103 | 4601.00 | 4257.00 |
| `t2_mkp_30` | **2.39** (5 / 9) | 3.24 (40 / 9) | 1.17 (51) | 1.07 (61) | 0.030 | 1917.24 | 1966.92 |
| `t2_mkp_50` | **5.01** (1 / 4) | 14.82 (2 / 4) | 5.74 (118) | 5.29 (111) | 0.044 | 2620.01 | 2648.37 |
| `t2_cflp_36` | **0.15** (1 / 2) | 0.24 (3 / 2) | 0.18 (7) | 0.18 (7) | 0.026 | 801.17 | 781.97 |
| `t2_cflp_49` | **0.38** (1 / 10) | 0.70 (4 / 10) | 0.36 (9) | 0.32 (9) | 0.040 | 909.02 | 827.30 |
| `t2_gap_45` | **0.85** (1 / 9) | 0.41 (1 / 9) | 1.78 (41) | 2.16 (60) | 0.030 | 195.18 | 178.04 |
| `t2_lotsizing_48` | **3.92** (2 / 37) | 7.30 (25 / 37) | 3.48 (162) | 3.69 (199) | 0.062 | 2245.81 | 2052.34 |
| `t2_binpack_44` | **1.00** (2 / 6) | 1.53 (5 / 6) | 9.94 (772) | 29.53 (1941) | 0.029 | 30.32 | 29.30 |
| `t2_setcover_50` | **0.15** (1 / 6) | 0.40 (2 / 6) | 0.69 (6) | 0.66 (6) | 0.031 | 58.10 | 56.84 |
| `t2_mad_g2_i8` | **0.16** (1 / 0) | 0.86 (8 / 0) | 0.80 (8) | 0.76 (9) | 0.115 | 2400.00 | 2400.00 |
| `t2_mad_g3_i9` | **0.13** (1 / 0) | 0.13 (2 / 0) | 0.12 (2) | 2.76 (13) | 0.249 | 4800.00 | 4800.00 |
| `t2_mad_g4_i12` | **0.34** (1 / 0) | 3.47 (22 / 0) | 3.13 (22) | 5.45 (23) | 0.359 | 8000.00 | 8000.00 |
| `t2_mad_rand_g2_i8` | **3.21** (43 / 0) | 4.07 (112 / 0) | 3.03 (112) | 3.82 (45) | 0.157 | 5975.00 | 5894.00 |
| `t2_mad_rand_g3_i9` | **18.05** (196 / 0) | 32.61 (188 / 0) | 33.06 (188) | 84.52 (682) | 0.286 | 7720.00 | 6060.00 |
| `t3_mkp_200` | **22.89** (250 / 14) | 108.50 (1135 / 16) | 224.49 (5000, `NodeLimit`) | 206.66 (5000, `NodeLimit`) | 0.129 | 12906.80 | 12955.46 |
| `t3_cflp_300` | **6.51** (1 / 28) | 19.41 (54 / 34) | 9.39 (116) | 9.24 (118) | 0.181 | 2187.30 | 2081.53 |
| `t3_lotsizing_504` | **80.78** (2 / 206) | 119.16 (376 / 206) | 250.03 (2799, `TimeLimit`) | 250.06 (2907, `TimeLimit`) | 0.733 | 13120.44 | 10518.99 |
| `t3_sched_1000` | **7.60** (31 / 55) | 27.42 (87 / 53) | 250.11 (1738, `TimeLimit`) | 250.09 (1744, `TimeLimit`) | 0.237 | 46818.28 | 46971.09 |
| `t3_mad_g5_i20` | **0.55** (1 / 0) | 3.28 (17 / 0) | 2.79 (17) | 0.51 (1) | 0.648 | 12000.00 | 12000.00 |
| `t3_mad_g6_i30` | **0.83** (1 / 0) | 8.97 (58 / 0) | 8.42 (58) | 14.00 (74) | 1.597 | 16800.00 | 16800.00 |
| `t3_mad_g10_i100` | **7.29** (2 / 0) | 21.78 (25 / 0) | 20.64 (25) | 250.05 (156, `TimeLimit`) | 2.617 | 88000.00 | 88000.00 |
| `t3_mad_g4_i1000` | **30.30** (1 / 0) | 31.98 (2 / 0) | 30.56 (2) | 250.22 (9, `TimeLimit`) | 57.172 | 208000.00 | 208000.00 |
<!-- END GENERATED:FULL_CHECKPOINT_TABLE -->

## 6. Linear Sum Assignment (`goblin/assign` vs. `scipy.optimize.linear_sum_assignment`)

The 22-family synthetic Linear Sum Assignment corpus (`testdata/assign_corpus/manifest.json`; 11 randomized trials per family for Tiers 1-2 and 5 for Tier 3, 200 instances in total) compares pure-Go `assign.LinearSumFlat` against SciPy's C++ `rectangular_lsap` extension in warm state on bit-identical `float64` cost matrices, timing `linear_sum_assignment` without post-solve NumPy array gather overhead.

### 6.1 Aggregate LSAP Tier Summary

<!-- BEGIN GENERATED:ASSIGN_TIER_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `SciPy Solve / goblin` GeoMean [Clustered 95% CI] | Pooled Trial `SciPy Solve / goblin` | Equal-Family `SciPy Total / goblin` | `goblin` Solve Trial (Med) Sum (ms) | SciPy Solve Trial (Med) Sum (ms) | Per-Instance `SciPy Solve / goblin` Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Micro/Small (`N <= 32`) | 6 (66) | **1.46x** [1.19x-1.78x] | 1.46x | 4.49x | 0.216 (0.0197) | 0.310 (0.0287) | 1.50x [0.68x-2.72x] |
| Tier 2: Medium / Target p90 (`64 <= N <= 256`) | 9 (99) | **2.91x** [1.81x-4.68x] | 2.91x | 2.72x | 9.629 (0.821) | 32.202 (2.917) | 2.56x [1.06x-15.40x] |
| Tier 3: Large Tail (`500 <= N <= 2000`) | 7 (35) | **2.70x** [1.76x-4.15x] | 2.70x | 3.47x | 234.204 (47.178) | 925.617 (185.300) | 2.34x [1.45x-5.89x] |
| Square families ($m = n$) | 16 (146) | **2.66x** [1.95x-3.63x] | 2.61x | 3.60x | 238.916 (47.112) | 947.334 (186.318) | 2.18x [0.87x-15.40x] |
| Rectangular families ($m \neq n$, wide and tall) | 6 (54) | **1.70x** [1.23x-2.33x] | 1.60x | 2.83x | 5.133 (0.906) | 10.794 (1.928) | 1.79x [0.68x-2.62x] |
| Degenerate / structured (ties, rank-1, geometric, sparse) | 7 (65) | **2.23x** [1.11x-4.48x] | 2.35x | 2.63x | 36.042 (6.328) | 63.609 (10.834) | 1.80x [0.87x-15.40x] |
| **All 22 synthetic LSAP families** | 22 (200) | **2.35x** [1.84x-3.01x] | 2.29x | 3.37x | 244.049 (48.018) | 958.128 (188.245) | 1.99x [0.68x-15.40x] |
<!-- END GENERATED:ASSIGN_TIER_SUMMARY_TABLE -->

### 6.2 Full 22-Family LSAP Pipeline Comparison

<!-- BEGIN GENERATED:ASSIGN_PIPELINE_TABLE -->
| Problem ID | Shape ($m \times n$) | Family | Paired `SciPy Solve / goblin` | GoSolve Med (ms) | SciPySolve Med (ms) | GoTotal Med (ms) | SciPyTotal Med (ms) | Go Solve Mean $\pm$ SD (ms) | SciPy Solve Mean $\pm$ SD (ms) | Trial 0 Obj | Parity |
| :--- | :---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `a1_canon_4x4` | $4 \times 4$ | `canonical` | **1.81x** | 0.0005 | 0.0009 | 0.0006 | 0.0105 | $0.0005 \pm 0.0001$ | $0.0009 \pm 0.0003$ | 275.00 | `OK` |
| `a1_unif_10x10` | $10 \times 10$ | `uniform` | **1.46x** | 0.0016 | 0.0023 | 0.0019 | 0.0101 | $0.0016 \pm 0.0004$ | $0.0023 \pm 0.0004$ | 18107.93 | `OK` |
| `a1_ties_20x20` | $20 \times 20$ | `integer_ties` | **1.63x** | 0.0035 | 0.0060 | 0.0053 | 0.0148 | $0.0036 \pm 0.0008$ | $0.0059 \pm 0.0016$ | 4.00 | `OK` |
| `a1_wide_16x32` | $16 \times 32$ | `wide` | **1.17x** | 0.0034 | 0.0040 | 0.0051 | 0.0139 | $0.0033 \pm 0.0006$ | $0.0039 \pm 0.0008$ | 5044.66 | `OK` |
| `a1_tall_32x16` | $32 \times 16$ | `tall` | **1.14x** | 0.0040 | 0.0044 | 0.0056 | 0.0149 | $0.0039 \pm 0.0011$ | $0.0044 \pm 0.0008$ | 2840.65 | `OK` |
| `a1_sparse_24x24` | $24 \times 24$ | `sparse` | **1.65x** | 0.0067 | 0.0111 | 0.0117 | 0.0332 | $0.0067 \pm 0.0021$ | $0.0108 \pm 0.0017$ | 2261.00 | `OK` |
| `a2_unif_64x64` | $64 \times 64$ | `uniform` | **2.66x** | 0.0292 | 0.0710 | 0.0418 | 0.0965 | $0.0266 \pm 0.0064$ | $0.0693 \pm 0.0101$ | 16825.55 | `OK` |
| `a2_unif_100x100` | $100 \times 100$ | `uniform` | **3.37x** | 0.0521 | 0.175 | 0.0832 | 0.228 | $0.0518 \pm 0.0049$ | $0.176 \pm 0.0263$ | 15794.03 | `OK` |
| `a2_ties_100x100` | $100 \times 100$ | `integer_ties` | **1.97x** | 0.0478 | 0.0938 | 0.0855 | 0.142 | $0.0491 \pm 0.0129$ | $0.0957 \pm 0.0152$ | 1.00 | `OK` |
| `a2_geom_100x100` | $100 \times 100$ | `geometric` | **1.55x** | 0.141 | 0.215 | 0.164 | 0.253 | $0.151 \pm 0.0441$ | $0.229 \pm 0.0432$ | 610058.93 | `OK` |
| `a2_rank1_100x100` | $100 \times 100$ | `rank1` | **12.26x** | 0.0588 | 0.673 | 0.0786 | 0.745 | $0.0558 \pm 0.0088$ | $0.677 \pm 0.0257$ | 20173201.47 | `OK` |
| `a2_wide_80x200` | $80 \times 200$ | `wide` | **1.91x** | 0.0367 | 0.0747 | 0.0763 | 0.147 | $0.0400 \pm 0.0114$ | $0.0742 \pm 0.0072$ | 3410.92 | `OK` |
| `a2_tall_200x80` | $200 \times 80$ | `tall` | **1.96x** | 0.0410 | 0.0818 | 0.0670 | 0.154 | $0.0431 \pm 0.0091$ | $0.0836 \pm 0.0090$ | 4329.48 | `OK` |
| `a2_max_128x128` | $128 \times 128$ | `maximize` | **3.46x** | 0.0796 | 0.275 | 0.109 | 0.350 | $0.0815 \pm 0.0115$ | $0.281 \pm 0.0296$ | 1233885.41 | `OK` |
| `a2_unif_256x256` | $256 \times 256$ | `uniform` | **3.47x** | 0.335 | 1.258 | 0.448 | 1.680 | $0.377 \pm 0.158$ | $1.243 \pm 0.117$ | 14858.73 | `OK` |
| `a3_unif_500x500` | $500 \times 500$ | `uniform` | **4.10x** | 1.198 | 5.079 | 1.614 | 7.612 | $1.270 \pm 0.144$ | $5.192 \pm 0.381$ | 16720.22 | `OK` |
| `a3_ties_500x500` | $500 \times 500$ | `integer_ties` | **1.69x** | 0.868 | 1.472 | 1.439 | 4.145 | $0.873 \pm 0.0625$ | $1.470 \pm 0.0567$ | 0.00 | `OK` |
| `a3_geom_500x500` | $500 \times 500$ | `geometric` | **1.60x** | 5.203 | 8.363 | 5.493 | 9.262 | $5.750 \pm 2.070$ | $9.013 \pm 2.597$ | 1396753.69 | `OK` |
| `a3_wide_250x1000` | $250 \times 1000$ | `wide` | **2.28x** | 0.356 | 0.814 | 0.753 | 3.694 | $0.368 \pm 0.0401$ | $0.835 \pm 0.0628$ | 2515.07 | `OK` |
| `a3_tall_1000x250` | $1000 \times 250$ | `tall` | **2.09x** | 0.466 | 0.949 | 0.851 | 3.786 | $0.460 \pm 0.0242$ | $0.958 \pm 0.0249$ | 2394.37 | `OK` |
| `a3_unif_1000x1000` | $1000 \times 1000$ | `uniform` | **4.57x** | 6.255 | 27.363 | 9.279 | 36.099 | $6.140 \pm 0.370$ | $28.073 \pm 2.239$ | 16203.23 | `OK` |
| `a3_unif_2000x2000` | $2000 \times 2000$ | `uniform` | **4.42x** | 32.833 | 141.261 | 39.554 | 184.934 | $31.981 \pm 5.899$ | $139.582 \pm 9.515$ | 16450.52 | `OK` |
<!-- END GENERATED:ASSIGN_PIPELINE_TABLE -->

### 6.3 LSAP Scalar vs. `GOEXPERIMENT=simd` (`AllAbsLE64`, `MinReducedSkip64`, `InitReducedRow64`, and `Min2ReducedRow64`)

<!-- BEGIN GENERATED:ASSIGN_SIMD_SUMMARY -->
- **Negative controls** (`max(rows, cols) < 32` with no `>= 8x8` tall transpose and either fused square `Minimize` non-sparse path or `rows * cols < 32`, so no AVX2 kernel runs): 0 of 3 have a 95% interval excluding 1.
- **Instances where AVX2 kernels run** (`max(rows, cols) >= 32`, tall `rows > cols` with `>= 8x8`, or fallback `AllAbsLE64`/`ValidateAndNegate64` at `rows * cols >= 32`): 18 faster, 0 slower, 1 with no detectable effect, out of 19.
<!-- END GENERATED:ASSIGN_SIMD_SUMMARY -->

<!-- BEGIN GENERATED:ASSIGN_SIMD_TABLE -->
| Problem ID | Shape ($m \times n$) | `max(m, n)` | AVX2 kernels reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | :---: | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `a1_canon_4x4` | $4 \times 4$ | 4 | no (control) | identical source | 0.98x [0.93x-1.04x] | 0.0005 | 0.0005 | 11 |
| `a1_unif_10x10` | $10 \times 10$ | 10 | no (control) | identical source | 1.02x [1.00x-1.05x] | 0.0016 | 0.0016 | 11 |
| `a1_ties_20x20` | $20 \times 20$ | 20 | no (control) | identical source | 0.96x [0.87x-1.05x] | 0.0035 | 0.0035 | 11 |
| `a1_wide_16x32` | $16 \times 32$ | 32 | possible | SIMD faster | 1.11x [1.09x-1.14x] | 0.0034 | 0.0032 | 11 |
| `a1_tall_32x16` | $32 \times 16$ | 32 | possible | SIMD faster | 1.18x [1.06x-1.31x] | 0.0040 | 0.0031 | 11 |
| `a1_sparse_24x24` | $24 \times 24$ | 24 | possible | no detectable effect | 1.00x [0.97x-1.04x] | 0.0067 | 0.0063 | 11 |
| `a2_unif_64x64` | $64 \times 64$ | 64 | possible | SIMD faster | 1.26x [1.21x-1.31x] | 0.0292 | 0.0226 | 11 |
| `a2_unif_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.30x [1.24x-1.36x] | 0.0521 | 0.0414 | 11 |
| `a2_ties_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.52x [1.16x-1.99x] | 0.0478 | 0.0308 | 11 |
| `a2_geom_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.76x [1.62x-1.90x] | 0.141 | 0.0816 | 11 |
| `a2_rank1_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.21x [1.12x-1.30x] | 0.0588 | 0.0463 | 11 |
| `a2_wide_80x200` | $80 \times 200$ | 200 | possible | SIMD faster | 1.37x [1.10x-1.70x] | 0.0367 | 0.0273 | 11 |
| `a2_tall_200x80` | $200 \times 80$ | 200 | possible | SIMD faster | 1.34x [1.10x-1.62x] | 0.0410 | 0.0302 | 11 |
| `a2_max_128x128` | $128 \times 128$ | 128 | possible | SIMD faster | 1.36x [1.25x-1.48x] | 0.0796 | 0.0572 | 11 |
| `a2_unif_256x256` | $256 \times 256$ | 256 | possible | SIMD faster | 1.72x [1.40x-2.11x] | 0.335 | 0.198 | 11 |
| `a3_unif_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 1.66x [1.55x-1.79x] | 1.198 | 0.765 | 5 |
| `a3_ties_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.39x [2.08x-2.75x] | 0.868 | 0.352 | 5 |
| `a3_geom_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.54x [2.40x-2.68x] | 5.203 | 1.956 | 5 |
| `a3_wide_250x1000` | $250 \times 1000$ | 1000 | possible | SIMD faster | 1.88x [1.70x-2.08x] | 0.356 | 0.208 | 5 |
| `a3_tall_1000x250` | $1000 \times 250$ | 1000 | possible | SIMD faster | 1.66x [1.53x-1.79x] | 0.466 | 0.266 | 5 |
| `a3_unif_1000x1000` | $1000 \times 1000$ | 1000 | possible | SIMD faster | 1.59x [1.46x-1.72x] | 6.255 | 3.734 | 5 |
| `a3_unif_2000x2000` | $2000 \times 2000$ | 2000 | possible | SIMD faster | 1.40x [1.30x-1.51x] | 32.833 | 22.877 | 5 |
<!-- END GENERATED:ASSIGN_SIMD_TABLE -->

## 7. Production Binary Footprint and Linker Dead-Code Elimination

Standalone `CGO_ENABLED=0` binaries compiled across the four canonical `goblin/assign` and `goblin` build profiles (`bench/results/goblin_binary_size.json`), verifying that unreferenced `WithCertified`, `WithVIPRTrace`, `encoding/json`, and (in `goblin/assign`) `math/big` symbols are eliminated by the Go linker:

<!-- BEGIN GENERATED:BINARY_SIZE_TABLE -->
| Profile | Default Raw / Stripped (KiB) | `GOEXPERIMENT=simd` Raw / Stripped (KiB) | Stripped Delta vs. Default | `goblin` Text (KiB) | `math/big` Syms | `encoding/json` Syms | `VIPR` Syms | `Certif` Syms |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `assign` default (`LinearSum` + `SolveInto`) | 2822.8 / **1768.2** | 2858.1 / **1832.2** | baseline | 118.7 | `0` | `0` | `0` | `0` |
| `assign` certified (`+ assign.WithCertified(true)`) | 2942.9 / **1844.2** | 2980.7 / **1916.2** | +76.0 KiB (+4.3%) | 177.2 | `0` | `0` | `0` | `17` |
| `goblin` default (`Model.Solve`, `DefaultOptions`) | 5925.1 / **3784.2** | 5810.5 / **3804.2** | baseline | 1172.3 | `130` | `0` | `0` | `0` |
| `goblin` certified + VIPR (`+ WithCertified + WithVIPRTrace`) | 7445.1 / **4816.2** | 7303.5 / **4832.2** | +1032.0 KiB (+27.3%) | 1782.5 | `159` | `0` | `228` | `21` |
<!-- END GENERATED:BINARY_SIZE_TABLE -->

## 8. Combinatorial Group-Item Allocation (Automatic `Model.Solve` Dispatch vs. Pure Branch-and-Cut)

The 13-family combinatorial MAD corpus (`testdata/mad_corpus/manifest.json`; 131 randomized trials across the `pmad_base_g10_i2` base instance with exact Trial-0 optimum `24137`, 8 PMAD families across $G \in \{6, 10, 20\}$, $I \in \{4..12\}$, and $\lambda \in \{0.25, 1.0\}$, plus 4 random-weight controls) evaluates default `Model.Solve` (automatic algebraic MAD detection routed to `internal/mad`, alongside internal `StrategyDP` and `StrategyBruteForce` breakdowns when DFS states are at most `250,000`) against 250 ms-capped pure Branch-and-Cut (`WithCombinatorialSearch(false)` on `BackendGo`, in-process `BackendCBC`, and Python `PuLP + CBC` subprocess execution) with `1e-9` combinatorial parity and `[BestBound, Incumbent]` containment.

### 8.1 Aggregate Combinatorial MAD Summary

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Auto Trial (Med) Sum (ms) | DP Trial (Med) Sum (ms) | DFS Trial (Med) Sum (ms) | MILP Go Trial (Med) Sum (ms) [Opt] | In-Process CBC Trial (Med) Sum (ms) [Opt] | Python PuLP+CBC Trial (Med) Sum (ms) [Opt] | Equal-Family `MILP Go / Auto` [95% CI] | Equal-Family `CBC / Auto` [95% CI] | Equal-Family `Python / Auto` [95% CI] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| PMAD base (`G = 10, I = 2`) | 1 (11) | 0.372 (0.0334) | 0.103 (0.0094) | 0.992 (0.0909) | 910.0 (16.3) [8/11] | 718.8 (64.4) [11/11] | 1609.2 (185.1) [11/11] | **817.8x** | **1757.9x** | **3580.6x** |
| PMAD small & medium (`I <= 10`) | 6 (66) | 98.339 (8.893) | 95.682 (8.641) | 390.327 (35.743) [2/6] | 15642.1 (1500.6) [9/66] | 12708.9 (1161.3) [29/66] | 15962.8 (1451.5) [23/66] | **433.6x** [78.5x-2394.8x] | **311.9x** [82.7x-1175.6x] | **438.2x** [89.8x-2137.7x] |
| PMAD large (`I = 12`) | 2 (10) | 303.710 (60.436) | 302.233 (60.386) | skip (>250k) | 2502.0 (500.4) [0/10] | 2543.6 (508.7) [0/10] | 2764.3 (551.6) [0/10] | **8.8x** [0.1x-1030.8x] | **9.0x** [0.1x-941.8x] | **9.7x** [0.1x-721.5x] |
| Random-weight MAD controls (`I <= 12`) | 4 (44) | 4.938 (0.448) | 4.209 (0.378) | 292.307 (26.419) | 2204.3 (257.0) [39/44] | 3866.9 (370.4) [35/44] | 5023.3 (507.4) [34/44] | **123.8x** [22.9x-669.4x] | **612.1x** [292.0x-1283.5x] | **1199.9x** [538.0x-2676.0x] |
| **All 13 combinatorial MAD families** | 13 (131) | 407.359 (69.810) | 402.228 (69.414) | 683.626 (62.253) [7/13] | 21258.5 (2274.3) [56/131] | 19838.1 (2104.8) [75/131] | 25359.8 (2695.6) [68/131] | **170.0x** [54.5x-530.6x] | **254.0x** [86.2x-748.2x] | **391.0x** [114.3x-1337.0x] |
<!-- END GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->

### 8.2 Full 13-Family Combinatorial MAD Pipeline Comparison

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
| Problem ID | $G \times I \times T$ | $\lambda$ | Auto Strategy | Auto Med (ms) | DP Med (ms) | DFS Med (ms) | MILP Go 250 ms | In-Process CBC 250 ms | Python PuLP+CBC 250 ms | Trial 0 Obj | Parity |
| :--- | :---: | ---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `pmad_base_g10_i2` | $10 \times 2 \times 6$ | 1.00 | `DP` | 0.0334 | 0.0094 | 0.0909 | 16.32 (8/11 opt) | 64.39 (`Optimal`) | 185.08 (`Optimal`) | 24137.0 | `OK` |
| `pmad_g6_i6_lam025` | $6 \times 6 \times 6$ | 0.25 | `DP` | 0.110 | 0.0868 | 27.024 | 250.03 (5/11 opt) | 96.45 (`Optimal`) | 175.54 (`Optimal`) | 13259.5 | `OK` |
| `pmad_g6_i10_lam10` | $6 \times 10 \times 6$ | 1.00 | `DP` | 2.829 | 2.815 | skip (>250k) | 250.06 (`TimeLimit`) | 252.09 (1/11 opt) | 274.37 (`TimeLimit`) | 14018.0 | `OK` |
| `pmad_g6_i12_lam025` | $6 \times 12 \times 6$ | 0.25 | `DP` | 19.259 | 19.044 | skip (>250k) | 250.09 (`TimeLimit`) | 252.25 (`TimeLimit`) | 265.35 (`TimeLimit`) | 9787.0 | `OK` |
| `pmad_g10_i4_lam025` | $10 \times 4 \times 6$ | 0.25 | `DP` | 0.0621 | 0.0337 | 8.720 | 250.04 (4/11 opt) | 53.35 (`Optimal`) | 148.15 (`Optimal`) | 23954.0 | `OK` |
| `pmad_g10_i8_lam10` | $10 \times 8 \times 6$ | 1.00 | `DP` | 0.748 | 0.712 | skip (>250k) | 250.15 (`TimeLimit`) | 252.98 (3/11 opt) | 282.56 (`TimeLimit`) | 21928.0 | `OK` |
| `pmad_g10_i10_lam025` | $10 \times 10 \times 6$ | 0.25 | `DP` | 4.844 | 4.736 | skip (>250k) | 250.16 (`TimeLimit`) | 252.67 (1/11 opt) | 283.91 (1/11 opt) | 22570.0 | `OK` |
| `pmad_g20_i6_lam10` | $20 \times 6 \times 6$ | 1.00 | `DP` | 0.301 | 0.257 | skip (>250k) | 250.13 (`TimeLimit`) | 253.72 (2/11 opt) | 286.99 (`TimeLimit`) | 43530.0 | `OK` |
| `pmad_g20_i12_lam10` | $20 \times 12 \times 6$ | 1.00 | `DP` | 41.177 | 41.342 | skip (>250k) | 250.30 (`TimeLimit`) | 256.47 (`TimeLimit`) | 286.29 (`TimeLimit`) | 38256.0 | `OK` |
| `mad_comb_rand_g2_i4` | $2 \times 4 \times 6$ | 0.00 | `BruteForce` | 0.0149 | 0.0037 | 0.0022 | 0.52 (`Optimal`) | 10.52 (`Optimal`) | 34.59 (`Optimal`) | 4601.0 | `OK` |
| `mad_comb_rand_g2_i8` | $2 \times 8 \times 6$ | 0.00 | `BruteForce` | 0.0357 | 0.0308 | 0.0184 | 3.12 (`Optimal`) | 12.32 (`Optimal`) | 45.02 (`Optimal`) | 5975.0 | `OK` |
| `mad_comb_rand_g3_i9` | $3 \times 9 \times 6$ | 0.00 | `DP` | 0.0653 | 0.0433 | 0.250 | 17.34 (`Optimal`) | 96.56 (`Optimal`) | 164.28 (`Optimal`) | 7720.0 | `OK` |
| `mad_comb_rand_g4_i12` | $4 \times 12 \times 6$ | 0.00 | `DP` | 0.332 | 0.300 | 26.148 | 236.00 (6/11 opt) | 250.97 (2/11 opt) | 263.46 (1/11 opt) | 7905.0 | `OK` |
<!-- END GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
