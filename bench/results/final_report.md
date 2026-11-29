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
- **Unified telemetry source**: fingerprint `a0051bb79ca0c355` (working tree on top of commit `2cd5921cd174e02ce44849f7b8ae90eadf71c320`), Go toolchains default `go1.27.3-X:nodwarf5` and SIMD `go1.27.3-X:simd`, Linux kernel `6.18.64-gentoo-r1-x86_64`; the documentation gate rejects any telemetry file whose commit, fingerprint, toolchain SIMD mode, or kernel differs.
- **CPU affinity**: goblin `12`; Python + CBC `12`; Python + SciPy `12`.
- **Python MILP reference**: PuLP `4.2.0`, `CBC devel (git:c1c171ec)` (`cbc`, SHA-256 `0be2af228dd0056d`, `ratioGap=1e-6`, `allowableGap=1e-6`).
- **Python LSAP reference**: SciPy `1.18.1` (`scipy.optimize.linear_sum_assignment`, C++ `rectangular_lsap`), NumPy `2.5.4`.
- **CBC subprocess spawn floor**: 6.44 ms median on a 1-variable MILP and 5.92 ms median on a 1-variable LP (measured separately for provenance; summary tables report unadjusted wall times and paired ratios without floor subtraction).
- **goblin `WithCBC()` backend**: COIN-OR CBC/CLP `devel` (commit `c1c171ec`, vendored in `third_party/Cbc` and built with `-O3 -DNDEBUG`), linked in-process through `cgo` when built with `-tags cbc` (`gb.WithCBC()`). Both Python `PuLP + CBC` and in-process `BackendCBC` run the same `c1c171ec` solver stack at matching `1e-6` relative and absolute MIP gap tolerances; untouched default settings map `MaxCutPasses` to `passC = 30` on `BackendCBC`, neither backend caps nodes by default, and both honor explicit `WithMaxNodes` and `WithMaxCutPasses` overrides.
<!-- END GENERATED:PROVENANCE -->

## 2. Aggregate Workload Tier Summary

Tier 1 micro-models are dominated by Python subprocess spawn overhead, and the planted-gap MAD family is constructed so that root heuristics close the gap without branching; the bold row isolates solver-dominated Tier 2 and Tier 3 non-planted MILPs across paired trial instances.

<!-- BEGIN GENERATED:TIER_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `Py / Go` GeoMean [Clustered 95% CI] | Pooled Trial `Py / Go` | Equal-Family `Go / CBC` | `Go` Trial (Med) Sum (ms) | `CBC` Trial (Med) Sum (ms) | `Py` Trial (Med) Sum (ms) | Per-Instance `Py / Go` Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Canonical micro-models (`N <= 26`, spawn-dominated) | 10 (110) | **380.48x** [168.91x-857.06x] | 380.48x | 0.05x | 8.9 (0.8) | 146.2 (13.6) | 1052.9 (98.1) | 623.54x [39.16x-1370.58x] |
| Tier 2: Target p90 MILPs (`30 <= N <= 84`) | 13 (143) | **19.12x** [11.59x-31.54x] | 19.12x | 0.18x | 534.6 (35.9) | 1657.7 (149.1) | 4241.4 (409.6) | 24.07x [1.34x-138.85x] |
| Tier 3: Large tail MILPs (`145 <= N <= 4036`) | 8 (40) | **9.71x** [4.50x-20.98x] | 9.71x | 0.27x | 875.3 (164.5) | 2456.8 (501.9) | 6119.1 (1054.3) | 8.94x [1.04x-69.71x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **12.35x** [7.25x-21.02x] | 13.61x | 0.22x | 1090.1 (154.1) | 2825.1 (371.8) | 6659.0 (970.2) | 12.77x [1.34x-138.85x] |
| Tier 3 non-MAD MILPs | 4 (20) | **7.28x** [1.26x-42.02x] | 7.28x | 0.30x | 564.5 (119.0) | 1224.6 (227.6) | 2761.9 (591.7) | 5.03x [1.42x-69.71x] |
| Planted-gap MAD family (zero root LP gap by design) | 8 (64) | **25.79x** [11.69x-56.89x] | 33.39x | 0.18x | 320.7 (46.3) | 1301.4 (280.3) | 3802.6 (503.0) | 37.30x [1.04x-128.07x] |
| Random-weight MAD (negative controls) | 3 (33) | **16.07x** [0.79x-326.10x] | 16.07x | 0.19x | 312.6 (21.5) | 930.0 (93.6) | 2210.1 (241.4) | 15.60x [1.34x-113.92x] |
| All non-planted families (Tiers 1-3) | 23 (229) | **49.96x** [20.76x-120.21x] | 61.13x | 0.12x | 1098.0 (154.8) | 2959.2 (384.3) | 7610.8 (1059.0) | 45.81x [1.34x-1370.58x] |
| All 31 synthetic corpus families | 31 (293) | **42.12x** [21.59x-82.17x] | 53.57x | 0.13x | 1418.7 (201.1) | 4260.6 (664.6) | 11413.4 (1562.0) | 42.35x [1.04x-1370.58x] |
<!-- END GENERATED:TIER_SUMMARY_TABLE -->

### 2.1 Pure-Go vs. In-Process C++ CBC Aggregate Summary

Comparing `BackendGo` directly against in-process `BackendCBC` removes Python MPS formatting and subprocess spawn overhead across the same five workload subsets:

<!-- BEGIN GENERATED:CBC_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `BackendCBC / BackendGo` Total [Clustered 95% CI] | Equal-Family `BackendCBC / BackendGo` Solve [Clustered 95% CI] | `BackendGo` Trial (Med) Sum (ms) | `BackendCBC` Trial (Med) Sum (ms) | Per-Instance `CBC / Go` Total Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Micro-models (`N <= 26`) | 10 (110) | **21.16x** [9.22x-48.57x] | **42.29x** [13.42x-133.28x] | 8.9 (0.8) | 146.2 (13.6) | 14.65x [3.64x-134.01x] |
| Tier 2: Medium MILPs (`30 <= N <= 84`) | 13 (143) | **5.55x** [4.01x-7.68x] | **6.19x** [4.25x-9.01x] | 534.6 (35.9) | 1657.7 (149.1) | 5.68x [0.58x-43.74x] |
| Tier 3: Large MILPs (`145 <= N <= 4036`) | 8 (40) | **3.72x** [2.05x-6.75x] | **4.12x** [2.19x-7.75x] | 875.3 (164.5) | 2456.8 (501.9) | 3.61x [0.39x-14.30x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **4.65x** [3.13x-6.91x] | **4.88x** [3.18x-7.50x] | 1090.1 (154.1) | 2825.1 (371.8) | 5.17x [0.58x-43.74x] |
| All 31 synthetic families | 31 (293) | **7.71x** [5.18x-11.45x] | **10.35x** [6.11x-17.54x] | 1418.7 (201.1) | 4260.6 (664.6) | 6.88x [0.39x-134.01x] |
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
| `t1_std_lp` | 3 | 3 | **834.2x** [468.8x-1224.6x] | 0.01 | 6.65 | 0.00 | 6.60 | 0.004 | 0.059 | `OK` |
| `t1_std_lp_max` | 3 | 3 | **1000.8x** [713.4x-1370.6x] | 0.01 | 6.47 | 0.00 | 6.41 | 0.003 | 0.058 | `OK` |
| `t1_std_mip` | 3 | 3 | **879.0x** [648.2x-1024.5x] | 0.01 | 7.13 | 0.00 | 7.08 | 0.003 | 0.048 | `OK` |
| `t1_mip_float_obj` | 3 | 3 | **931.0x** [767.0x-1023.6x] | 0.01 | 7.35 | 0.00 | 7.30 | 0.003 | 0.056 | `OK` |
| `t1_whiskas` | 6 | 5 | **522.6x** [346.6x-636.0x] | 0.01 | 6.12 | 0.01 | 6.06 | 0.006 | 0.068 | `OK` |
| `t1_furniture` | 2 | 3 | **260.5x** [69.2x-1004.9x] | 0.02 | 7.53 | 0.02 | 7.49 | 0.003 | 0.047 | `OK` |
| `t1_knapsack_12` | 12 | 3 | **87.0x** [43.5x-243.2x] | 0.12 | 8.65 | 0.11 | 8.55 | 0.010 | 0.084 | `OK` |
| `t1_infeasible_mip` | 2 | 1 | **1177.5x** [991.6x-1288.4x] | 0.00 | 5.84 | 0.00 | 5.80 | 0.004 | 0.036 | `OK` |
| `t1_mad_g2_i4` | 26 | 34 | **103.8x** [53.7x-128.1x] | 0.08 | 9.30 | 0.05 | 9.09 | 0.032 | 0.208 | `OK` |
| `t1_mad_rand_g2_i4` | 26 | 34 | **64.3x** [39.2x-113.9x] | 0.49 | 33.03 | 0.46 | 32.79 | 0.027 | 0.233 | `OK` |
| `t2_mkp_30` | 30 | 6 | **10.0x** [5.0x-14.9x] | 2.36 | 28.63 | 2.34 | 28.45 | 0.021 | 0.173 | `OK` |
| `t2_mkp_50` | 50 | 8 | **5.0x** [2.5x-29.2x] | 5.13 | 17.04 | 5.10 | 16.78 | 0.032 | 0.254 | `OK` |
| `t2_cflp_36` | 36 | 11 | **50.2x** [21.3x-138.8x] | 0.17 | 9.64 | 0.16 | 9.46 | 0.021 | 0.151 | `OK` |
| `t2_cflp_49` | 49 | 13 | **35.6x** [20.3x-97.5x] | 0.34 | 10.20 | 0.31 | 10.00 | 0.024 | 0.204 | `OK` |
| `t2_gap_45` | 45 | 13 | **17.8x** [4.2x-60.2x] | 0.88 | 14.13 | 0.86 | 13.94 | 0.030 | 0.196 | `OK` |
| `t2_lotsizing_48` | 48 | 32 | **11.5x** [5.0x-31.4x] | 3.94 | 67.11 | 3.88 | 66.88 | 0.029 | 0.237 | `OK` |
| `t2_binpack_44` | 44 | 14 | **12.4x** [4.9x-24.0x] | 1.04 | 12.91 | 1.02 | 12.73 | 0.023 | 0.186 | `OK` |
| `t2_setcover_50` | 50 | 20 | **46.8x** [6.6x-121.3x] | 0.18 | 10.51 | 0.14 | 10.24 | 0.034 | 0.297 | `OK` |
| `t2_mad_g2_i8` | 34 | 38 | **42.3x** [35.9x-47.9x] | 0.22 | 9.41 | 0.15 | 9.14 | 0.061 | 0.274 | `OK` |
| `t2_mad_g3_i9` | 54 | 54 | **53.3x** [43.6x-60.5x] | 0.18 | 9.90 | 0.12 | 9.51 | 0.049 | 0.395 | `OK` |
| `t2_mad_g4_i12` | 84 | 72 | **29.7x** [21.9x-33.3x] | 0.37 | 11.77 | 0.30 | 11.17 | 0.075 | 0.600 | `OK` |
| `t2_mad_rand_g2_i8` | 34 | 38 | **9.4x** [3.4x-25.8x] | 3.19 | 46.03 | 3.11 | 45.74 | 0.038 | 0.295 | `OK` |
| `t2_mad_rand_g3_i9` | 54 | 54 | **6.8x** [1.3x-28.5x] | 17.86 | 162.34 | 17.79 | 161.91 | 0.064 | 0.436 | `OK` |
| `t3_mkp_200` | 200 | 8 | **4.2x** [3.2x-5.2x] | 23.48 | 112.90 | 23.38 | 112.31 | 0.092 | 0.607 | `OK` |
| `t3_cflp_300` | 300 | 34 | **31.4x** [7.7x-69.7x] | 7.18 | 241.92 | 7.07 | 241.03 | 0.108 | 0.909 | `OK` |
| `t3_lotsizing_504` | 504 | 336 | **2.5x** [1.4x-4.2x] | 79.65 | 158.01 | 79.42 | 156.15 | 0.234 | 1.858 | `OK` |
| `t3_sched_1000` | 1000 | 100 | **8.7x** [3.9x-13.1x] | 8.72 | 78.84 | 8.40 | 75.89 | 0.347 | 2.797 | `OK` |
| `t3_mad_g5_i20` | 145 | 95 | **32.2x** [24.5x-36.2x] | 0.56 | 18.79 | 0.43 | 17.78 | 0.132 | 1.031 | `OK` |
| `t3_mad_g6_i30` | 234 | 120 | **15.7x** [8.8x-22.6x] | 1.04 | 18.21 | 0.83 | 16.42 | 0.230 | 1.683 | `OK` |
| `t3_mad_g10_i100` | 1090 | 250 | **5.6x** [1.0x-14.1x] | 8.59 | 60.25 | 7.39 | 52.57 | 1.232 | 8.081 | `OK` |
| `t3_mad_g4_i1000` | 4036 | 1060 | **9.9x** [4.3x-23.9x] | 35.23 | 365.39 | 30.08 | 331.89 | 4.401 | 33.826 | `OK` |
<!-- END GENERATED:FULL_PIPELINE_TABLE -->

## 4. Scalar vs. `GOEXPERIMENT=simd` Build

Ratios are geometric means of per-trial `scalar / SIMD` solve times over the same instances, with 95% t-intervals on the log ratios. "Reachable" is a necessary condition only: the AVX2 `Dot64`/`Axpy64`/`Scale64` paths need a slice of length at least 32, which requires `n + m >= 32`.

<!-- BEGIN GENERATED:SIMD_SUMMARY -->
- **Negative controls** (`n + m < 32`, no AVX2 kernel can run): 5 of 8 have a 95% interval excluding 1. Observed shifts on these micro-models reflect binary code layout and run-to-run variance under `GOEXPERIMENT=simd`, not vector execution.
- **Instances where AVX2 can run**: 4 faster, 3 slower, 16 with no detectable effect, out of 23.
<!-- END GENERATED:SIMD_SUMMARY -->

<!-- BEGIN GENERATED:SIMD_EFFECT_TABLE -->
| Problem ID | `n + m` | AVX2 `Dot64`/`Axpy64` reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `t1_std_lp` | 6 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.91x [0.84x-0.98x] | 0.003 | 0.004 | 11 |
| `t1_std_lp_max` | 6 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.85x [0.75x-0.96x] | 0.003 | 0.004 | 11 |
| `t1_std_mip` | 6 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.84x [0.76x-0.92x] | 0.005 | 0.005 | 11 |
| `t1_mip_float_obj` | 6 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.02x [1.01x-1.03x] | 0.004 | 0.004 | 11 |
| `t1_whiskas` | 11 | no (control) | identical source | 0.99x [0.97x-1.01x] | 0.005 | 0.005 | 11 |
| `t1_furniture` | 5 | no (control) | identical source | 1.05x [0.98x-1.13x] | 0.016 | 0.016 | 11 |
| `t1_knapsack_12` | 15 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.06x [1.02x-1.10x] | 0.110 | 0.100 | 11 |
| `t1_infeasible_mip` | 3 | no (control) | identical source | 0.99x [0.94x-1.04x] | 0.000 | 0.000 | 11 |
| `t1_mad_g2_i4` | 60 | possible | SIMD faster | 1.12x [1.02x-1.23x] | 0.048 | 0.045 | 11 |
| `t1_mad_rand_g2_i4` | 60 | possible | no detectable effect | 1.01x [1.00x-1.02x] | 0.463 | 0.455 | 11 |
| `t2_mkp_30` | 36 | possible | no detectable effect | 0.99x [0.98x-1.00x] | 2.339 | 2.369 | 11 |
| `t2_mkp_50` | 58 | possible | no detectable effect | 1.00x [0.99x-1.01x] | 5.095 | 5.055 | 11 |
| `t2_cflp_36` | 47 | possible | no detectable effect | 0.99x [0.97x-1.02x] | 0.156 | 0.170 | 11 |
| `t2_cflp_49` | 62 | possible | SIMD slower | 0.87x [0.82x-0.93x] | 0.315 | 0.361 | 11 |
| `t2_gap_45` | 58 | possible | no detectable effect | 1.00x [0.95x-1.06x] | 0.858 | 0.863 | 11 |
| `t2_lotsizing_48` | 80 | possible | no detectable effect | 0.99x [0.96x-1.02x] | 3.878 | 4.132 | 11 |
| `t2_binpack_44` | 58 | possible | no detectable effect | 1.01x [0.98x-1.04x] | 1.022 | 0.995 | 11 |
| `t2_setcover_50` | 70 | possible | no detectable effect | 1.00x [0.94x-1.07x] | 0.143 | 0.148 | 11 |
| `t2_mad_g2_i8` | 72 | possible | no detectable effect | 0.96x [0.86x-1.07x] | 0.155 | 0.166 | 11 |
| `t2_mad_g3_i9` | 108 | possible | no detectable effect | 1.01x [0.97x-1.05x] | 0.121 | 0.121 | 11 |
| `t2_mad_g4_i12` | 156 | possible | SIMD slower | 0.90x [0.83x-0.97x] | 0.296 | 0.329 | 11 |
| `t2_mad_rand_g2_i8` | 72 | possible | SIMD slower | 0.97x [0.96x-0.99x] | 3.113 | 3.164 | 11 |
| `t2_mad_rand_g3_i9` | 108 | possible | no detectable effect | 0.98x [0.95x-1.01x] | 17.789 | 16.905 | 11 |
| `t3_mkp_200` | 208 | possible | SIMD faster | 1.07x [1.02x-1.13x] | 23.383 | 21.591 | 5 |
| `t3_cflp_300` | 334 | possible | SIMD faster | 1.03x [1.01x-1.06x] | 7.072 | 6.672 | 5 |
| `t3_lotsizing_504` | 840 | possible | no detectable effect | 1.02x [0.99x-1.06x] | 79.419 | 78.924 | 5 |
| `t3_sched_1000` | 1100 | possible | no detectable effect | 0.98x [0.88x-1.09x] | 8.405 | 7.722 | 5 |
| `t3_mad_g5_i20` | 240 | possible | no detectable effect | 1.01x [0.99x-1.03x] | 0.427 | 0.417 | 5 |
| `t3_mad_g6_i30` | 354 | possible | no detectable effect | 1.02x [0.80x-1.30x] | 0.828 | 0.807 | 5 |
| `t3_mad_g10_i100` | 1340 | possible | no detectable effect | 1.01x [0.96x-1.06x] | 7.386 | 7.291 | 5 |
| `t3_mad_g4_i1000` | 5096 | possible | SIMD faster | 1.09x [1.00x-1.18x] | 30.085 | 27.380 | 5 |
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
| `t1_whiskas` | **0.01** (1 / 0) | 0.00 (1 / 0) | 0.00 (1) | 0.00 (1) | 0.003 | 0.52 | 0.52 |
| `t1_furniture` | **0.02** (1 / 0) | 0.01 (1 / 0) | 0.02 (1) | 0.01 (1) | 0.003 | 1075.00 | 1075.00 |
| `t1_knapsack_12` | **0.11** (1 / 8) | 0.12 (2 / 8) | 0.17 (18) | 0.26 (35) | 0.008 | 513.24 | 578.65 |
| `t1_infeasible_mip` | **0.00** (0 / 0) | 0.00 (0 / 0) | 0.00 (0) | 0.00 (0) | 0.001 | 0.00 | 1.50 |
| `t1_mad_g2_i4` | **0.05** (1 / 0) | 0.05 (1 / 0) | 0.07 (1) | 0.60 (4) | 0.088 | 2400.00 | 2400.00 |
| `t1_mad_rand_g2_i4` | **0.46** (2 / 0) | 0.58 (12 / 0) | 0.58 (12) | 0.80 (109) | 0.105 | 4601.00 | 4257.00 |
| `t2_mkp_30` | **2.34** (5 / 9) | 3.23 (40 / 9) | 1.20 (51) | 1.10 (61) | 0.030 | 1917.24 | 1966.92 |
| `t2_mkp_50` | **5.10** (1 / 4) | 14.82 (2 / 4) | 5.76 (118) | 5.71 (111) | 0.047 | 2620.01 | 2648.37 |
| `t2_cflp_36` | **0.16** (1 / 2) | 0.24 (3 / 2) | 0.18 (7) | 0.19 (7) | 0.027 | 801.17 | 781.97 |
| `t2_cflp_49` | **0.31** (1 / 10) | 0.69 (4 / 10) | 0.32 (9) | 0.29 (9) | 0.034 | 909.02 | 827.30 |
| `t2_gap_45` | **0.86** (1 / 9) | 0.42 (1 / 9) | 1.80 (41) | 2.16 (60) | 0.028 | 195.18 | 178.04 |
| `t2_lotsizing_48` | **3.88** (2 / 37) | 7.23 (25 / 37) | 3.29 (162) | 3.85 (199) | 0.067 | 2245.81 | 2052.34 |
| `t2_binpack_44` | **1.02** (2 / 6) | 1.50 (5 / 6) | 9.32 (772) | 29.82 (1941) | 0.032 | 30.32 | 29.30 |
| `t2_setcover_50` | **0.14** (1 / 6) | 0.40 (2 / 6) | 0.73 (6) | 0.70 (6) | 0.034 | 58.10 | 56.84 |
| `t2_mad_g2_i8` | **0.15** (1 / 0) | 0.89 (8 / 0) | 0.76 (8) | 0.76 (9) | 0.107 | 2400.00 | 2400.00 |
| `t2_mad_g3_i9` | **0.12** (1 / 0) | 0.13 (2 / 0) | 0.13 (2) | 2.74 (13) | 0.246 | 4800.00 | 4800.00 |
| `t2_mad_g4_i12` | **0.30** (1 / 0) | 3.35 (22 / 0) | 3.11 (22) | 5.33 (23) | 0.373 | 8000.00 | 8000.00 |
| `t2_mad_rand_g2_i8` | **3.11** (43 / 0) | 3.08 (112 / 0) | 3.03 (112) | 3.77 (45) | 0.155 | 5975.00 | 5894.00 |
| `t2_mad_rand_g3_i9` | **17.79** (196 / 0) | 32.24 (188 / 0) | 32.15 (188) | 83.61 (682) | 0.283 | 7720.00 | 6060.00 |
| `t3_mkp_200` | **23.38** (250 / 14) | 108.93 (1135 / 16) | 223.19 (5000, `NodeLimit`) | 206.37 (5000, `NodeLimit`) | 0.139 | 12906.80 | 12955.46 |
| `t3_cflp_300` | **7.07** (1 / 28) | 19.12 (54 / 34) | 9.64 (116) | 9.22 (118) | 0.176 | 2187.30 | 2081.53 |
| `t3_lotsizing_504` | **79.42** (2 / 206) | 117.98 (376 / 206) | 250.07 (2833, `TimeLimit`) | 250.02 (2953, `TimeLimit`) | 0.720 | 13120.44 | 10518.99 |
| `t3_sched_1000` | **8.40** (31 / 55) | 28.20 (87 / 53) | 250.10 (1756, `TimeLimit`) | 250.10 (1788, `TimeLimit`) | 0.220 | 46818.28 | 46971.09 |
| `t3_mad_g5_i20` | **0.43** (1 / 0) | 3.13 (17 / 0) | 2.80 (17) | 0.52 (1) | 0.650 | 12000.00 | 12000.00 |
| `t3_mad_g6_i30` | **0.83** (1 / 0) | 9.37 (58 / 0) | 8.17 (58) | 14.09 (74) | 1.543 | 16800.00 | 16800.00 |
| `t3_mad_g10_i100` | **7.39** (2 / 0) | 21.19 (25 / 0) | 19.91 (25) | 250.08 (161, `TimeLimit`) | 2.575 | 88000.00 | 88000.00 |
| `t3_mad_g4_i1000` | **30.08** (1 / 0) | 32.08 (2 / 0) | 32.24 (2) | 250.02 (9, `TimeLimit`) | 56.948 | 208000.00 | 208000.00 |
<!-- END GENERATED:FULL_CHECKPOINT_TABLE -->

## 6. Linear Sum Assignment (`goblin/assign` vs. `scipy.optimize.linear_sum_assignment`)

The 22-family synthetic Linear Sum Assignment corpus (`testdata/assign_corpus/manifest.json`; 11 randomized trials per family for Tiers 1-2 and 5 for Tier 3, 200 instances in total) compares pure-Go `assign.LinearSumFlat` against SciPy's C++ `rectangular_lsap` extension in warm state on bit-identical `float64` cost matrices, timing `linear_sum_assignment` without post-solve NumPy array gather overhead.

### 6.1 Aggregate LSAP Tier Summary

<!-- BEGIN GENERATED:ASSIGN_TIER_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `SciPy Solve / goblin` GeoMean [Clustered 95% CI] | Pooled Trial `SciPy Solve / goblin` | Equal-Family `SciPy Total / goblin` | `goblin` Solve Trial (Med) Sum (ms) | SciPy Solve Trial (Med) Sum (ms) | Per-Instance `SciPy Solve / goblin` Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Micro/Small (`N <= 32`) | 6 (66) | **1.48x** [1.22x-1.79x] | 1.48x | 4.13x | 0.214 (0.0191) | 0.307 (0.0279) | 1.53x [0.85x-2.49x] |
| Tier 2: Medium / Target p90 (`64 <= N <= 256`) | 9 (99) | **2.91x** [1.83x-4.64x] | 2.91x | 2.75x | 9.150 (0.813) | 32.244 (2.922) | 2.51x [0.94x-15.27x] |
| Tier 3: Large Tail (`500 <= N <= 2000`) | 7 (35) | **2.75x** [1.81x-4.18x] | 2.75x | 3.57x | 238.431 (46.091) | 973.375 (192.920) | 2.36x [1.48x-5.70x] |
| Square families ($m = n$) | 16 (146) | **2.67x** [1.96x-3.63x] | 2.61x | 3.54x | 242.872 (46.047) | 995.094 (193.913) | 2.16x [0.85x-15.27x] |
| Rectangular families ($m \neq n$, wide and tall) | 6 (54) | **1.74x** [1.27x-2.39x] | 1.64x | 2.86x | 4.924 (0.875) | 10.833 (1.957) | 1.86x [0.92x-2.51x] |
| Degenerate / structured (ties, rank-1, geometric, sparse) | 7 (65) | **2.22x** [1.11x-4.41x] | 2.33x | 2.63x | 35.589 (6.282) | 64.324 (10.846) | 1.79x [0.85x-15.27x] |
| **All 22 synthetic LSAP families** | 22 (200) | **2.38x** [1.87x-3.03x] | 2.30x | 3.34x | 247.796 (46.922) | 1005.927 (195.870) | 2.02x [0.85x-15.27x] |
<!-- END GENERATED:ASSIGN_TIER_SUMMARY_TABLE -->

### 6.2 Full 22-Family LSAP Pipeline Comparison

<!-- BEGIN GENERATED:ASSIGN_PIPELINE_TABLE -->
| Problem ID | Shape ($m \times n$) | Family | Paired `SciPy Solve / goblin` | GoSolve Med (ms) | SciPySolve Med (ms) | GoTotal Med (ms) | SciPyTotal Med (ms) | Go Solve Mean $\pm$ SD (ms) | SciPy Solve Mean $\pm$ SD (ms) | Trial 0 Obj | Parity |
| :--- | :---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `a1_canon_4x4` | $4 \times 4$ | `canonical` | **1.93x** | 0.0005 | 0.0009 | 0.0006 | 0.0115 | $0.0005 \pm 0.0001$ | $0.0010 \pm 0.0001$ | 275.00 | `OK` |
| `a1_unif_10x10` | $10 \times 10$ | `uniform` | **1.47x** | 0.0016 | 0.0023 | 0.0019 | 0.0100 | $0.0016 \pm 0.0004$ | $0.0023 \pm 0.0005$ | 18107.93 | `OK` |
| `a1_ties_20x20` | $20 \times 20$ | `integer_ties` | **1.57x** | 0.0036 | 0.0059 | 0.0052 | 0.0146 | $0.0037 \pm 0.0009$ | $0.0058 \pm 0.0016$ | 4.00 | `OK` |
| `a1_wide_16x32` | $16 \times 32$ | `wide` | **1.15x** | 0.0034 | 0.0039 | 0.0050 | 0.0138 | $0.0033 \pm 0.0007$ | $0.0038 \pm 0.0007$ | 5044.66 | `OK` |
| `a1_tall_32x16` | $32 \times 16$ | `tall` | **1.25x** | 0.0035 | 0.0042 | 0.0057 | 0.0144 | $0.0037 \pm 0.0009$ | $0.0046 \pm 0.0013$ | 2840.65 | `OK` |
| `a1_sparse_24x24` | $24 \times 24$ | `sparse` | **1.61x** | 0.0064 | 0.0106 | 0.0113 | 0.0318 | $0.0067 \pm 0.0022$ | $0.0104 \pm 0.0015$ | 2261.00 | `OK` |
| `a2_unif_64x64` | $64 \times 64$ | `uniform` | **2.63x** | 0.0297 | 0.0694 | 0.0414 | 0.0955 | $0.0265 \pm 0.0071$ | $0.0679 \pm 0.0097$ | 16825.55 | `OK` |
| `a2_unif_100x100` | $100 \times 100$ | `uniform` | **3.17x** | 0.0551 | 0.182 | 0.0861 | 0.230 | $0.0562 \pm 0.0108$ | $0.177 \pm 0.0235$ | 15794.03 | `OK` |
| `a2_ties_100x100` | $100 \times 100$ | `integer_ties` | **1.99x** | 0.0478 | 0.0947 | 0.0856 | 0.142 | $0.0487 \pm 0.0137$ | $0.0956 \pm 0.0140$ | 1.00 | `OK` |
| `a2_geom_100x100` | $100 \times 100$ | `geometric` | **1.58x** | 0.140 | 0.210 | 0.167 | 0.256 | $0.150 \pm 0.0536$ | $0.232 \pm 0.0485$ | 610058.93 | `OK` |
| `a2_rank1_100x100` | $100 \times 100$ | `rank1` | **11.84x** | 0.0624 | 0.671 | 0.0802 | 0.747 | $0.0576 \pm 0.0098$ | $0.673 \pm 0.0197$ | 20173201.47 | `OK` |
| `a2_wide_80x200` | $80 \times 200$ | `wide` | **1.92x** | 0.0370 | 0.0703 | 0.0639 | 0.143 | $0.0379 \pm 0.0095$ | $0.0716 \pm 0.0086$ | 3410.92 | `OK` |
| `a2_tall_200x80` | $200 \times 80$ | `tall` | **1.93x** | 0.0400 | 0.0784 | 0.0627 | 0.150 | $0.0417 \pm 0.0076$ | $0.0797 \pm 0.0076$ | 4329.48 | `OK` |
| `a2_max_128x128` | $128 \times 128$ | `maximize` | **3.44x** | 0.0800 | 0.275 | 0.104 | 0.351 | $0.0815 \pm 0.0083$ | $0.281 \pm 0.0317$ | 1233885.41 | `OK` |
| `a2_unif_256x256` | $256 \times 256$ | `uniform` | **3.80x** | 0.320 | 1.271 | 0.420 | 1.641 | $0.331 \pm 0.0466$ | $1.254 \pm 0.126$ | 14858.73 | `OK` |
| `a3_unif_500x500` | $500 \times 500$ | `uniform` | **3.77x** | 1.267 | 5.207 | 1.899 | 7.786 | $1.414 \pm 0.241$ | $5.285 \pm 0.370$ | 16720.22 | `OK` |
| `a3_ties_500x500` | $500 \times 500$ | `integer_ties` | **1.68x** | 0.906 | 1.489 | 1.463 | 4.130 | $0.888 \pm 0.0516$ | $1.492 \pm 0.0550$ | 0.00 | `OK` |
| `a3_geom_500x500` | $500 \times 500$ | `geometric` | **1.65x** | 5.115 | 8.365 | 5.704 | 9.365 | $5.642 \pm 2.073$ | $9.135 \pm 2.638$ | 1396753.69 | `OK` |
| `a3_wide_250x1000` | $250 \times 1000$ | `wide` | **2.37x** | 0.357 | 0.830 | 0.732 | 3.728 | $0.356 \pm 0.0367$ | $0.841 \pm 0.0532$ | 2515.07 | `OK` |
| `a3_tall_1000x250` | $1000 \times 250$ | `tall` | **2.22x** | 0.435 | 0.970 | 0.832 | 3.835 | $0.438 \pm 0.0163$ | $0.974 \pm 0.0361$ | 2394.37 | `OK` |
| `a3_unif_1000x1000` | $1000 \times 1000$ | `uniform` | **4.81x** | 5.932 | 28.826 | 8.312 | 38.157 | $6.014 \pm 0.325$ | $28.947 \pm 2.256$ | 16203.23 | `OK` |
| `a3_unif_2000x2000` | $2000 \times 2000$ | `uniform` | **4.51x** | 32.080 | 147.234 | 43.464 | 194.037 | $32.935 \pm 4.478$ | $148.000 \pm 12.287$ | 16450.52 | `OK` |
<!-- END GENERATED:ASSIGN_PIPELINE_TABLE -->

### 6.3 LSAP Scalar vs. `GOEXPERIMENT=simd` (`AllAbsLE64`, `MinReducedSkip64`, `InitReducedRow64`, and `Min2ReducedRow64`)

<!-- BEGIN GENERATED:ASSIGN_SIMD_SUMMARY -->
- **Negative controls** (`max(rows, cols) < 32` with no `>= 8x8` tall transpose and either fused square `Minimize` non-sparse path or `rows * cols < 32`, so no AVX2 kernel runs): 1 of 3 have a 95% interval excluding 1.
- **Instances where AVX2 kernels run** (`max(rows, cols) >= 32`, tall `rows > cols` with `>= 8x8`, or fallback `AllAbsLE64`/`ValidateAndNegate64` at `rows * cols >= 32`): 16 faster, 0 slower, 3 with no detectable effect, out of 19.
<!-- END GENERATED:ASSIGN_SIMD_SUMMARY -->

<!-- BEGIN GENERATED:ASSIGN_SIMD_TABLE -->
| Problem ID | Shape ($m \times n$) | `max(m, n)` | AVX2 kernels reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | :---: | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `a1_canon_4x4` | $4 \times 4$ | 4 | no (control) | identical source | 1.02x [0.95x-1.09x] | 0.0005 | 0.0005 | 11 |
| `a1_unif_10x10` | $10 \times 10$ | 10 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.05x [1.03x-1.08x] | 0.0016 | 0.0015 | 11 |
| `a1_ties_20x20` | $20 \times 20$ | 20 | no (control) | identical source | 1.01x [0.95x-1.08x] | 0.0036 | 0.0036 | 11 |
| `a1_wide_16x32` | $16 \times 32$ | 32 | possible | SIMD faster | 1.06x [1.04x-1.09x] | 0.0034 | 0.0033 | 11 |
| `a1_tall_32x16` | $32 \times 16$ | 32 | possible | SIMD faster | 1.08x [1.05x-1.10x] | 0.0035 | 0.0033 | 11 |
| `a1_sparse_24x24` | $24 \times 24$ | 24 | possible | no detectable effect | 0.98x [0.94x-1.02x] | 0.0064 | 0.0063 | 11 |
| `a2_unif_64x64` | $64 \times 64$ | 64 | possible | SIMD faster | 1.26x [1.23x-1.28x] | 0.0297 | 0.0230 | 11 |
| `a2_unif_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.41x [1.26x-1.57x] | 0.0551 | 0.0407 | 11 |
| `a2_ties_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.56x [1.18x-2.06x] | 0.0478 | 0.0298 | 11 |
| `a2_geom_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.71x [1.60x-1.82x] | 0.140 | 0.0853 | 11 |
| `a2_rank1_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.21x [1.12x-1.31x] | 0.0624 | 0.0472 | 11 |
| `a2_wide_80x200` | $80 \times 200$ | 200 | possible | no detectable effect | 1.22x [0.98x-1.52x] | 0.0370 | 0.0280 | 11 |
| `a2_tall_200x80` | $200 \times 80$ | 200 | possible | SIMD faster | 1.26x [1.05x-1.52x] | 0.0400 | 0.0316 | 11 |
| `a2_max_128x128` | $128 \times 128$ | 128 | possible | no detectable effect | 1.06x [0.64x-1.76x] | 0.0800 | 0.0619 | 11 |
| `a2_unif_256x256` | $256 \times 256$ | 256 | possible | SIMD faster | 1.57x [1.51x-1.63x] | 0.320 | 0.199 | 11 |
| `a3_unif_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 1.82x [1.34x-2.46x] | 1.267 | 0.777 | 5 |
| `a3_ties_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.41x [2.23x-2.60x] | 0.906 | 0.366 | 5 |
| `a3_geom_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.49x [2.38x-2.60x] | 5.115 | 1.971 | 5 |
| `a3_wide_250x1000` | $250 \times 1000$ | 1000 | possible | SIMD faster | 1.80x [1.61x-2.02x] | 0.357 | 0.204 | 5 |
| `a3_tall_1000x250` | $1000 \times 250$ | 1000 | possible | SIMD faster | 1.48x [1.20x-1.83x] | 0.435 | 0.268 | 5 |
| `a3_unif_1000x1000` | $1000 \times 1000$ | 1000 | possible | SIMD faster | 1.53x [1.42x-1.64x] | 5.932 | 3.947 | 5 |
| `a3_unif_2000x2000` | $2000 \times 2000$ | 2000 | possible | SIMD faster | 1.45x [1.44x-1.47x] | 32.080 | 22.283 | 5 |
<!-- END GENERATED:ASSIGN_SIMD_TABLE -->

## 7. Production Binary Footprint and Linker Dead-Code Elimination

Standalone `CGO_ENABLED=0` binaries compiled across the four canonical `goblin/assign` and `goblin` build profiles (`bench/results/goblin_binary_size.json`), verifying that unreferenced `WithCertified`, `WithVIPRTrace`, `encoding/json`, and (in `goblin/assign`) `math/big` symbols are eliminated by the Go linker:

<!-- BEGIN GENERATED:BINARY_SIZE_TABLE -->
| Profile | Default Raw / Stripped (KiB) | `GOEXPERIMENT=simd` Raw / Stripped (KiB) | Stripped Delta vs. Default | `goblin` Text (KiB) | `math/big` Syms | `encoding/json` Syms | `VIPR` Syms | `Certif` Syms |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `assign` default (`LinearSum` + `SolveInto`) | 2822.8 / **1768.2** | 2858.1 / **1832.2** | baseline | 118.7 | `0` | `0` | `0` | `0` |
| `assign` certified (`+ assign.WithCertified(true)`) | 2942.9 / **1844.2** | 2980.7 / **1916.2** | +76.0 KiB (+4.3%) | 177.2 | `0` | `0` | `0` | `17` |
| `goblin` default (`Model.Solve`, `DefaultOptions`) | 5926.3 / **3784.2** | 5805.2 / **3800.2** | baseline | 1171.2 | `130` | `0` | `0` | `0` |
| `goblin` certified + VIPR (`+ WithCertified + WithVIPRTrace`) | 7435.9 / **4808.2** | 7298.2 / **4828.2** | +1024.0 KiB (+27.1%) | 1778.3 | `159` | `0` | `227` | `21` |
<!-- END GENERATED:BINARY_SIZE_TABLE -->

## 8. Combinatorial Group-Item Allocation (Automatic `Model.Solve` Dispatch vs. Pure Branch-and-Cut)

The 13-family combinatorial MAD corpus (`testdata/mad_corpus/manifest.json`; 131 randomized trials across the `pmad_base_g10_i2` base instance with exact Trial-0 optimum `24137`, 8 PMAD families across $G \in \{6, 10, 20\}$, $I \in \{4..12\}$, and $\lambda \in \{0.25, 1.0\}$, plus 4 random-weight controls) evaluates default `Model.Solve` (automatic algebraic MAD detection routed to `internal/mad`, alongside internal `StrategyDP` and `StrategyBruteForce` breakdowns when DFS states are at most `250,000`) against 250 ms-capped pure Branch-and-Cut (`WithCombinatorialSearch(false)` on `BackendGo`, in-process `BackendCBC`, and Python `PuLP + CBC` subprocess execution) with `1e-9` combinatorial parity and `[BestBound, Incumbent]` containment.

### 8.1 Aggregate Combinatorial MAD Summary

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Auto Trial (Med) Sum (ms) | DP Trial (Med) Sum (ms) | DFS Trial (Med) Sum (ms) | MILP Go Trial (Med) Sum (ms) [Opt] | In-Process CBC Trial (Med) Sum (ms) [Opt] | Python PuLP+CBC Trial (Med) Sum (ms) [Opt] | Equal-Family `MILP Go / Auto` [95% CI] | Equal-Family `CBC / Auto` [95% CI] | Equal-Family `Python / Auto` [95% CI] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| PMAD base (`G = 10, I = 2`) | 1 (11) | 0.354 (0.0325) | 0.103 (0.0095) | 0.998 (0.0911) | 909.3 (15.9) [8/11] | 710.2 (63.2) [11/11] | 1776.4 (214.3) [10/11] | **865.0x** | **1816.8x** | **4066.6x** |
| PMAD small & medium (`I <= 10`) | 6 (66) | 96.936 (8.805) | 94.846 (8.592) | 388.853 (35.291) [2/6] | 15641.7 (1500.8) [9/66] | 12688.3 (1163.4) [30/66] | 15904.0 (1449.3) [23/66] | **429.2x** [79.9x-2304.8x] | **308.1x** [83.8x-1131.8x] | **431.8x** [91.3x-2042.3x] |
| PMAD large (`I = 12`) | 2 (10) | 301.794 (60.419) | 299.852 (59.881) | skip (>250k) | 2502.1 (500.3) [0/10] | 2544.8 (508.7) [0/10] | 2753.5 (550.4) [0/10] | **8.9x** [0.1x-1007.8x] | **9.0x** [0.1x-925.0x] | **9.8x** [0.1x-715.5x] |
| Random-weight MAD controls (`I <= 12`) | 4 (44) | 5.003 (0.442) | 4.200 (0.383) | 294.790 (26.530) | 2211.6 (262.0) [39/44] | 3871.9 (369.9) [35/44] | 4985.8 (503.4) [34/44] | **122.8x** [23.5x-640.8x] | **605.8x** [293.0x-1252.5x] | **1182.1x** [528.8x-2642.5x] |
| **All 13 combinatorial MAD families** | 13 (131) | 404.087 (69.699) | 399.001 (68.865) | 684.641 (61.911) [7/13] | 21264.6 (2279.0) [56/131] | 19815.2 (2105.2) [76/131] | 25419.8 (2717.5) [67/131] | **169.7x** [54.8x-525.6x] | **252.6x** [86.2x-740.0x] | **390.5x** [114.2x-1334.6x] |
<!-- END GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->

### 8.2 Full 13-Family Combinatorial MAD Pipeline Comparison

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
| Problem ID | $G \times I \times T$ | $\lambda$ | Auto Strategy | Auto Med (ms) | DP Med (ms) | DFS Med (ms) | MILP Go 250 ms | In-Process CBC 250 ms | Python PuLP+CBC 250 ms | Trial 0 Obj | Parity |
| :--- | :---: | ---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `pmad_base_g10_i2` | $10 \times 2 \times 6$ | 1.00 | `DP` | 0.0325 | 0.0095 | 0.0911 | 15.92 (8/11 opt) | 63.16 (`Optimal`) | 214.33 (10/11 opt) | 24137.0 | `OK` |
| `pmad_g6_i6_lam025` | $6 \times 6 \times 6$ | 0.25 | `DP` | 0.111 | 0.0870 | 26.619 | 250.04 (5/11 opt) | 100.40 (`Optimal`) | 175.16 (`Optimal`) | 13259.5 | `OK` |
| `pmad_g6_i10_lam10` | $6 \times 10 \times 6$ | 1.00 | `DP` | 2.782 | 2.793 | skip (>250k) | 250.10 (`TimeLimit`) | 251.95 (1/11 opt) | 274.03 (`TimeLimit`) | 14018.0 | `OK` |
| `pmad_g6_i12_lam025` | $6 \times 12 \times 6$ | 0.25 | `DP` | 19.394 | 19.068 | skip (>250k) | 250.09 (`TimeLimit`) | 252.44 (`TimeLimit`) | 265.53 (`TimeLimit`) | 9787.0 | `OK` |
| `pmad_g10_i4_lam025` | $10 \times 4 \times 6$ | 0.25 | `DP` | 0.0627 | 0.0341 | 8.672 | 250.05 (4/11 opt) | 52.60 (`Optimal`) | 148.16 (`Optimal`) | 23954.0 | `OK` |
| `pmad_g10_i8_lam10` | $10 \times 8 \times 6$ | 1.00 | `DP` | 0.751 | 0.714 | skip (>250k) | 250.14 (`TimeLimit`) | 252.51 (4/11 opt) | 282.55 (`TimeLimit`) | 21928.0 | `OK` |
| `pmad_g10_i10_lam025` | $10 \times 10 \times 6$ | 0.25 | `DP` | 4.793 | 4.707 | skip (>250k) | 250.26 (`TimeLimit`) | 252.16 (1/11 opt) | 283.43 (1/11 opt) | 22570.0 | `OK` |
| `pmad_g20_i6_lam10` | $20 \times 6 \times 6$ | 1.00 | `DP` | 0.305 | 0.257 | skip (>250k) | 250.19 (`TimeLimit`) | 253.74 (2/11 opt) | 285.94 (`TimeLimit`) | 43530.0 | `OK` |
| `pmad_g20_i12_lam10` | $20 \times 12 \times 6$ | 1.00 | `DP` | 41.026 | 40.813 | skip (>250k) | 250.25 (`TimeLimit`) | 256.29 (`TimeLimit`) | 284.91 (`TimeLimit`) | 38256.0 | `OK` |
| `mad_comb_rand_g2_i4` | $2 \times 4 \times 6$ | 0.00 | `BruteForce` | 0.0133 | 0.0034 | 0.0022 | 0.49 (`Optimal`) | 10.27 (`Optimal`) | 34.26 (`Optimal`) | 4601.0 | `OK` |
| `mad_comb_rand_g2_i8` | $2 \times 8 \times 6$ | 0.00 | `BruteForce` | 0.0331 | 0.0305 | 0.0182 | 3.28 (`Optimal`) | 12.07 (`Optimal`) | 44.04 (`Optimal`) | 5975.0 | `OK` |
| `mad_comb_rand_g3_i9` | $3 \times 9 \times 6$ | 0.00 | `DP` | 0.0642 | 0.0437 | 0.247 | 16.91 (`Optimal`) | 96.67 (`Optimal`) | 162.00 (`Optimal`) | 7720.0 | `OK` |
| `mad_comb_rand_g4_i12` | $4 \times 12 \times 6$ | 0.00 | `DP` | 0.332 | 0.306 | 26.262 | 241.30 (6/11 opt) | 250.92 (2/11 opt) | 263.12 (1/11 opt) | 7905.0 | `OK` |
<!-- END GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
