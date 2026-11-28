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
- **Unified telemetry source**: fingerprint `67dfb84f4bd132fc` (working tree on top of commit `aa138641fd4b6fb135bbd7f88c1f7cb028a54a20`), Go toolchains default `go1.27.3-X:nodwarf5` and SIMD `go1.27.3-X:simd`, Linux kernel `6.18.64-gentoo-r1-x86_64`; the documentation gate rejects any telemetry file whose commit, fingerprint, toolchain SIMD mode, or kernel differs.
- **CPU affinity**: goblin `12`; Python + CBC `12`; Python + SciPy `12`.
- **Python MILP reference**: PuLP `4.2.0`, `CBC devel (git:c1c171ec)` (`cbc`, SHA-256 `0be2af228dd0056d`, `ratioGap=1e-6`, `allowableGap=1e-6`).
- **Python LSAP reference**: SciPy `1.18.1` (`scipy.optimize.linear_sum_assignment`, C++ `rectangular_lsap`), NumPy `2.5.4`.
- **CBC subprocess spawn floor**: 7.96 ms median on a 1-variable MILP and 7.36 ms median on a 1-variable LP (measured separately for provenance; summary tables report unadjusted wall times and paired ratios without floor subtraction).
- **goblin `WithCBC()` backend**: COIN-OR CBC/CLP `devel` (commit `c1c171ec`, vendored in `third_party/Cbc` and built with `-O3 -DNDEBUG`), linked in-process through `cgo` when built with `-tags cbc` (`gb.WithCBC()`). Both Python `PuLP + CBC` and in-process `BackendCBC` run the same `c1c171ec` solver stack at matching `1e-6` relative and absolute MIP gap tolerances; untouched default settings map `MaxCutPasses` to `passC = 30` and `MaxNodes` to unlimited on `BackendCBC`, while honoring explicit `WithMaxNodes` and `WithMaxCutPasses` overrides.
<!-- END GENERATED:PROVENANCE -->

## 2. Aggregate Workload Tier Summary

Tier 1 micro-models are dominated by Python subprocess spawn overhead, and the planted-gap MAD family is constructed so that root heuristics close the gap without branching; the bold row isolates solver-dominated Tier 2 and Tier 3 non-planted MILPs across paired trial instances.

<!-- BEGIN GENERATED:TIER_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `Py / Go` GeoMean [Clustered 95% CI] | Pooled Trial `Py / Go` | Equal-Family `Go / CBC` | `Go` Trial (Med) Sum (ms) | `CBC` Trial (Med) Sum (ms) | `Py` Trial (Med) Sum (ms) | Per-Instance `Py / Go` Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Canonical micro-models (`N <= 26`, spawn-dominated) | 10 (110) | **356.61x** [160.50x-792.35x] | 356.61x | 0.05x | 10.3 (0.9) | 157.6 (14.6) | 1216.0 (113.6) | 615.65x [33.84x-1440.27x] |
| Tier 2: Target p90 MILPs (`30 <= N <= 84`) | 13 (143) | **19.66x** [11.78x-32.81x] | 19.66x | 0.18x | 581.1 (38.1) | 1819.5 (160.8) | 4686.0 (453.7) | 23.69x [1.36x-154.41x] |
| Tier 3: Large tail MILPs (`145 <= N <= 4036`) | 8 (40) | **9.60x** [4.54x-20.26x] | 9.60x | 0.27x | 939.7 (174.2) | 2667.1 (542.1) | 6638.3 (1138.8) | 9.58x [1.07x-63.66x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **12.40x** [7.32x-21.01x] | 13.66x | 0.22x | 1179.7 (161.6) | 3075.6 (399.4) | 7282.6 (1055.4) | 12.87x [1.36x-154.41x] |
| Tier 3 non-MAD MILPs | 4 (20) | **7.34x** [1.28x-42.16x] | 7.34x | 0.30x | 607.8 (124.3) | 1317.6 (243.7) | 2990.1 (636.8) | 5.24x [1.42x-63.66x] |
| Planted-gap MAD family (zero root LP gap by design) | 8 (64) | **26.13x** [11.80x-57.87x] | 34.40x | 0.18x | 342.5 (50.8) | 1424.2 (304.7) | 4164.8 (548.5) | 36.01x [1.07x-144.21x] |
| Random-weight MAD (negative controls) | 3 (33) | **15.93x** [0.78x-325.69x] | 15.93x | 0.19x | 338.7 (22.4) | 1026.9 (101.0) | 2403.2 (265.0) | 15.62x [1.36x-116.06x] |
| All non-planted families (Tiers 1-3) | 23 (229) | **48.91x** [20.65x-115.83x] | 59.67x | 0.12x | 1188.6 (162.4) | 3220.1 (412.9) | 8375.5 (1157.6) | 43.40x [1.36x-1440.27x] |
| All 31 synthetic corpus families | 31 (293) | **41.61x** [21.58x-80.22x] | 52.91x | 0.14x | 1531.2 (213.2) | 4644.2 (717.6) | 12540.2 (1706.1) | 40.43x [1.07x-1440.27x] |
<!-- END GENERATED:TIER_SUMMARY_TABLE -->

### 2.1 Pure-Go vs. In-Process C++ CBC Aggregate Summary

Comparing `BackendGo` directly against in-process `BackendCBC` removes Python MPS formatting and subprocess spawn overhead across the same five workload subsets:

<!-- BEGIN GENERATED:CBC_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `BackendCBC / BackendGo` Total [Clustered 95% CI] | Equal-Family `BackendCBC / BackendGo` Solve [Clustered 95% CI] | `BackendGo` Trial (Med) Sum (ms) | `BackendCBC` Trial (Med) Sum (ms) | Per-Instance `CBC / Go` Total Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Micro-models (`N <= 26`) | 10 (110) | **18.20x** [8.26x-40.10x] | **39.50x** [13.20x-118.22x] | 10.3 (0.9) | 157.6 (14.6) | 12.13x [3.46x-134.62x] |
| Tier 2: Medium MILPs (`30 <= N <= 84`) | 13 (143) | **5.48x** [4.05x-7.41x] | **6.11x** [4.27x-8.75x] | 581.1 (38.1) | 1819.5 (160.8) | 5.62x [0.57x-42.03x] |
| Tier 3: Large MILPs (`145 <= N <= 4036`) | 8 (40) | **3.69x** [2.08x-6.54x] | **4.05x** [2.19x-7.49x] | 939.7 (174.2) | 2667.1 (542.1) | 3.60x [0.40x-14.24x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **4.55x** [3.13x-6.63x] | **4.80x** [3.18x-7.25x] | 1179.7 (161.6) | 3075.6 (399.4) | 4.98x [0.57x-42.03x] |
| All 31 synthetic families | 31 (293) | **7.28x** [5.03x-10.54x] | **10.03x** [6.03x-16.69x] | 1531.2 (213.2) | 4644.2 (717.6) | 7.20x [0.40x-134.62x] |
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
| `t1_std_lp` | 3 | 3 | **883.3x** [607.8x-1088.3x] | 0.01 | 7.34 | 0.00 | 7.27 | 0.004 | 0.070 | `OK` |
| `t1_std_lp_max` | 3 | 3 | **936.4x** [651.3x-1440.3x] | 0.01 | 7.31 | 0.00 | 7.25 | 0.004 | 0.068 | `OK` |
| `t1_std_mip` | 3 | 3 | **932.9x** [824.6x-1058.2x] | 0.01 | 8.24 | 0.00 | 8.18 | 0.004 | 0.069 | `OK` |
| `t1_mip_float_obj` | 3 | 3 | **984.8x** [783.7x-1121.7x] | 0.01 | 8.68 | 0.00 | 8.60 | 0.004 | 0.072 | `OK` |
| `t1_whiskas` | 6 | 5 | **576.2x** [448.6x-671.6x] | 0.01 | 7.44 | 0.01 | 7.35 | 0.006 | 0.097 | `OK` |
| `t1_furniture` | 2 | 3 | **321.8x** [93.1x-1064.7x] | 0.02 | 9.37 | 0.02 | 9.29 | 0.004 | 0.070 | `OK` |
| `t1_knapsack_12` | 12 | 3 | **76.1x** [33.8x-161.1x] | 0.15 | 10.44 | 0.14 | 10.34 | 0.017 | 0.108 | `OK` |
| `t1_infeasible_mip` | 2 | 1 | **516.6x** [232.1x-1268.8x] | 0.01 | 7.50 | 0.00 | 7.44 | 0.011 | 0.063 | `OK` |
| `t1_mad_g2_i4` | 26 | 34 | **94.1x** [64.9x-144.2x] | 0.12 | 11.31 | 0.07 | 11.06 | 0.057 | 0.249 | `OK` |
| `t1_mad_rand_g2_i4` | 26 | 34 | **63.8x** [40.4x-116.1x] | 0.53 | 35.94 | 0.50 | 35.68 | 0.029 | 0.255 | `OK` |
| `t2_mkp_30` | 30 | 6 | **10.1x** [5.0x-14.7x] | 2.58 | 30.15 | 2.56 | 29.95 | 0.021 | 0.191 | `OK` |
| `t2_mkp_50` | 50 | 8 | **5.0x** [2.5x-29.2x] | 5.52 | 18.55 | 5.48 | 18.27 | 0.036 | 0.281 | `OK` |
| `t2_cflp_36` | 36 | 11 | **55.4x** [23.6x-154.4x] | 0.21 | 10.97 | 0.19 | 10.78 | 0.022 | 0.192 | `OK` |
| `t2_cflp_49` | 49 | 13 | **33.4x** [20.4x-94.0x] | 0.43 | 11.86 | 0.38 | 11.64 | 0.032 | 0.230 | `OK` |
| `t2_gap_45` | 45 | 13 | **18.1x** [4.6x-70.6x] | 0.94 | 15.87 | 0.91 | 15.64 | 0.029 | 0.223 | `OK` |
| `t2_lotsizing_48` | 48 | 32 | **11.8x** [4.9x-30.3x] | 4.34 | 74.28 | 4.27 | 74.03 | 0.035 | 0.261 | `OK` |
| `t2_binpack_44` | 44 | 14 | **13.4x** [5.2x-25.3x] | 1.10 | 15.25 | 1.07 | 15.03 | 0.026 | 0.219 | `OK` |
| `t2_setcover_50` | 50 | 20 | **40.9x** [5.6x-121.2x] | 0.28 | 12.60 | 0.19 | 12.24 | 0.065 | 0.332 | `OK` |
| `t2_mad_g2_i8` | 34 | 38 | **63.2x** [52.6x-68.9x] | 0.18 | 11.13 | 0.14 | 10.81 | 0.037 | 0.325 | `OK` |
| `t2_mad_g3_i9` | 54 | 54 | **46.0x** [35.2x-62.4x] | 0.25 | 11.40 | 0.17 | 10.96 | 0.082 | 0.456 | `OK` |
| `t2_mad_g4_i12` | 84 | 72 | **32.0x** [29.8x-34.6x] | 0.41 | 12.62 | 0.32 | 11.94 | 0.088 | 0.661 | `OK` |
| `t2_mad_rand_g2_i8` | 34 | 38 | **9.5x** [3.4x-26.7x] | 3.49 | 51.54 | 3.39 | 51.22 | 0.045 | 0.326 | `OK` |
| `t2_mad_rand_g3_i9` | 54 | 54 | **6.7x** [1.4x-26.0x] | 18.42 | 177.52 | 18.35 | 177.05 | 0.076 | 0.468 | `OK` |
| `t3_mkp_200` | 200 | 8 | **4.3x** [3.2x-5.5x] | 24.75 | 122.20 | 24.67 | 121.56 | 0.092 | 0.653 | `OK` |
| `t3_cflp_300` | 300 | 34 | **31.2x** [7.4x-63.7x] | 6.77 | 264.14 | 6.65 | 263.17 | 0.118 | 0.971 | `OK` |
| `t3_lotsizing_504` | 504 | 336 | **2.4x** [1.4x-4.3x] | 84.44 | 165.60 | 84.19 | 163.64 | 0.254 | 1.977 | `OK` |
| `t3_sched_1000` | 1000 | 100 | **8.8x** [4.0x-15.0x] | 8.33 | 84.82 | 8.00 | 81.84 | 0.331 | 2.958 | `OK` |
| `t3_mad_g5_i20` | 145 | 95 | **27.9x** [19.7x-31.9x] | 0.73 | 19.28 | 0.54 | 18.14 | 0.156 | 1.160 | `OK` |
| `t3_mad_g6_i30` | 234 | 120 | **15.8x** [10.4x-23.8x] | 1.14 | 20.35 | 0.90 | 18.53 | 0.307 | 1.837 | `OK` |
| `t3_mad_g10_i100` | 1090 | 250 | **5.6x** [1.1x-14.6x] | 9.49 | 64.36 | 8.16 | 56.21 | 1.211 | 8.904 | `OK` |
| `t3_mad_g4_i1000` | 4036 | 1060 | **10.1x** [4.3x-24.2x] | 38.54 | 398.04 | 32.61 | 360.70 | 5.048 | 37.777 | `OK` |
<!-- END GENERATED:FULL_PIPELINE_TABLE -->

## 4. Scalar vs. `GOEXPERIMENT=simd` Build

Ratios are geometric means of per-trial `scalar / SIMD` solve times over the same instances, with 95% t-intervals on the log ratios. "Reachable" is a necessary condition only: the AVX2 `Dot64`/`Axpy64`/`Scale64` paths need a slice of length at least 32, which requires `n + m >= 32`.

<!-- BEGIN GENERATED:SIMD_SUMMARY -->
- **Negative controls** (`n + m < 32`, no AVX2 kernel can run): 0 of 8 have a 95% interval excluding 1. Observed shifts on these micro-models reflect binary code layout and run-to-run variance under `GOEXPERIMENT=simd`, not vector execution.
- **Instances where AVX2 can run**: 3 faster, 1 slower, 19 with no detectable effect, out of 23.
<!-- END GENERATED:SIMD_SUMMARY -->

<!-- BEGIN GENERATED:SIMD_EFFECT_TABLE -->
| Problem ID | `n + m` | AVX2 `Dot64`/`Axpy64` reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `t1_std_lp` | 6 | no (control) | identical source | 0.97x [0.84x-1.12x] | 0.004 | 0.004 | 11 |
| `t1_std_lp_max` | 6 | no (control) | identical source | 0.99x [0.97x-1.01x] | 0.003 | 0.003 | 11 |
| `t1_std_mip` | 6 | no (control) | identical source | 1.00x [0.98x-1.03x] | 0.005 | 0.005 | 11 |
| `t1_mip_float_obj` | 6 | no (control) | identical source | 0.90x [0.71x-1.14x] | 0.004 | 0.004 | 11 |
| `t1_whiskas` | 11 | no (control) | identical source | 0.91x [0.82x-1.01x] | 0.006 | 0.007 | 11 |
| `t1_furniture` | 5 | no (control) | identical source | 0.90x [0.79x-1.01x] | 0.017 | 0.022 | 11 |
| `t1_knapsack_12` | 15 | no (control) | identical source | 0.99x [0.95x-1.04x] | 0.141 | 0.139 | 11 |
| `t1_infeasible_mip` | 3 | no (control) | identical source | 1.03x [0.89x-1.19x] | 0.000 | 0.000 | 11 |
| `t1_mad_g2_i4` | 60 | possible | no detectable effect | 0.97x [0.89x-1.06x] | 0.068 | 0.071 | 11 |
| `t1_mad_rand_g2_i4` | 60 | possible | no detectable effect | 1.05x [1.00x-1.10x] | 0.498 | 0.494 | 11 |
| `t2_mkp_30` | 36 | possible | SIMD slower | 0.98x [0.97x-0.99x] | 2.563 | 2.578 | 11 |
| `t2_mkp_50` | 58 | possible | no detectable effect | 1.01x [0.99x-1.03x] | 5.482 | 5.519 | 11 |
| `t2_cflp_36` | 47 | possible | no detectable effect | 0.99x [0.96x-1.03x] | 0.185 | 0.169 | 11 |
| `t2_cflp_49` | 62 | possible | no detectable effect | 0.99x [0.96x-1.01x] | 0.377 | 0.372 | 11 |
| `t2_gap_45` | 58 | possible | no detectable effect | 1.04x [0.89x-1.21x] | 0.910 | 0.925 | 11 |
| `t2_lotsizing_48` | 80 | possible | no detectable effect | 1.01x [0.99x-1.03x] | 4.275 | 3.963 | 11 |
| `t2_binpack_44` | 58 | possible | no detectable effect | 0.99x [0.96x-1.03x] | 1.074 | 1.101 | 11 |
| `t2_setcover_50` | 70 | possible | no detectable effect | 1.01x [0.93x-1.09x] | 0.188 | 0.216 | 11 |
| `t2_mad_g2_i8` | 72 | possible | no detectable effect | 1.01x [0.94x-1.09x] | 0.138 | 0.139 | 11 |
| `t2_mad_g3_i9` | 108 | possible | no detectable effect | 1.02x [0.92x-1.13x] | 0.165 | 0.157 | 11 |
| `t2_mad_g4_i12` | 156 | possible | SIMD faster | 1.04x [1.01x-1.06x] | 0.317 | 0.307 | 11 |
| `t2_mad_rand_g2_i8` | 72 | possible | no detectable effect | 1.01x [0.96x-1.06x] | 3.394 | 3.152 | 11 |
| `t2_mad_rand_g3_i9` | 108 | possible | no detectable effect | 1.02x [0.98x-1.07x] | 18.351 | 19.532 | 11 |
| `t3_mkp_200` | 208 | possible | SIMD faster | 1.04x [1.01x-1.06x] | 24.671 | 23.672 | 5 |
| `t3_cflp_300` | 334 | possible | no detectable effect | 0.99x [0.88x-1.10x] | 6.654 | 6.590 | 5 |
| `t3_lotsizing_504` | 840 | possible | no detectable effect | 1.02x [0.99x-1.06x] | 84.190 | 84.298 | 5 |
| `t3_sched_1000` | 1100 | possible | no detectable effect | 0.97x [0.83x-1.13x] | 8.002 | 8.140 | 5 |
| `t3_mad_g5_i20` | 240 | possible | no detectable effect | 1.03x [0.94x-1.14x] | 0.543 | 0.470 | 5 |
| `t3_mad_g6_i30` | 354 | possible | no detectable effect | 1.05x [0.77x-1.43x] | 0.897 | 0.939 | 5 |
| `t3_mad_g10_i100` | 1340 | possible | no detectable effect | 1.02x [0.92x-1.12x] | 8.161 | 8.539 | 5 |
| `t3_mad_g4_i1000` | 5096 | possible | SIMD faster | 1.08x [1.01x-1.15x] | 32.614 | 30.084 | 5 |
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
| `t1_whiskas` | **0.01** (1 / 0) | 0.01 (1 / 0) | 0.01 (1) | 0.01 (1) | 0.004 | 0.52 | 0.52 |
| `t1_furniture` | **0.02** (1 / 0) | 0.01 (1 / 0) | 0.02 (1) | 0.01 (1) | 0.003 | 1075.00 | 1075.00 |
| `t1_knapsack_12` | **0.14** (1 / 8) | 0.16 (2 / 8) | 0.22 (18) | 0.32 (35) | 0.010 | 513.24 | 578.65 |
| `t1_infeasible_mip` | **0.00** (0 / 0) | 0.00 (0 / 0) | 0.00 (0) | 0.00 (0) | 0.002 | 0.00 | 1.50 |
| `t1_mad_g2_i4` | **0.07** (1 / 0) | 0.04 (1 / 0) | 0.05 (1) | 0.56 (4) | 0.090 | 2400.00 | 2400.00 |
| `t1_mad_rand_g2_i4` | **0.50** (2 / 0) | 0.62 (12 / 0) | 0.59 (12) | 0.86 (109) | 0.116 | 4601.00 | 4257.00 |
| `t2_mkp_30` | **2.56** (5 / 9) | 3.51 (40 / 9) | 1.28 (51) | 1.14 (61) | 0.030 | 1917.24 | 1966.92 |
| `t2_mkp_50` | **5.48** (1 / 4) | 15.88 (2 / 4) | 6.18 (118) | 5.69 (111) | 0.047 | 2620.01 | 2648.37 |
| `t2_cflp_36` | **0.19** (1 / 2) | 0.25 (3 / 2) | 0.19 (7) | 0.20 (7) | 0.028 | 801.17 | 781.97 |
| `t2_cflp_49` | **0.38** (1 / 10) | 0.72 (4 / 10) | 0.37 (9) | 0.35 (9) | 0.042 | 909.02 | 827.30 |
| `t2_gap_45` | **0.91** (1 / 9) | 0.44 (1 / 9) | 1.91 (41) | 2.29 (60) | 0.031 | 195.18 | 178.04 |
| `t2_lotsizing_48` | **4.27** (2 / 37) | 7.99 (25 / 37) | 3.77 (162) | 4.18 (199) | 0.066 | 2245.81 | 2052.34 |
| `t2_binpack_44` | **1.07** (2 / 6) | 1.60 (5 / 6) | 9.89 (772) | 31.44 (1941) | 0.030 | 30.32 | 29.30 |
| `t2_setcover_50` | **0.19** (1 / 6) | 0.40 (2 / 6) | 0.75 (6) | 0.71 (6) | 0.034 | 58.10 | 56.84 |
| `t2_mad_g2_i8` | **0.14** (1 / 0) | 0.95 (8 / 0) | 0.84 (8) | 0.83 (9) | 0.113 | 2400.00 | 2400.00 |
| `t2_mad_g3_i9` | **0.17** (1 / 0) | 0.13 (2 / 0) | 0.14 (2) | 3.65 (13) | 0.286 | 4800.00 | 4800.00 |
| `t2_mad_g4_i12` | **0.32** (1 / 0) | 3.64 (22 / 0) | 3.33 (22) | 6.09 (23) | 0.379 | 8000.00 | 8000.00 |
| `t2_mad_rand_g2_i8` | **3.39** (43 / 0) | 3.32 (112 / 0) | 3.30 (112) | 4.10 (45) | 0.170 | 5975.00 | 5894.00 |
| `t2_mad_rand_g3_i9` | **18.35** (196 / 0) | 34.87 (188 / 0) | 35.02 (188) | 90.39 (682) | 0.309 | 7720.00 | 6060.00 |
| `t3_mkp_200` | **24.67** (250 / 14) | 117.26 (1135 / 16) | 241.10 (5000, `NodeLimit`) | 221.92 (5000, `NodeLimit`) | 0.140 | 12906.80 | 12955.46 |
| `t3_cflp_300` | **6.65** (1 / 28) | 20.31 (54 / 34) | 10.24 (116) | 10.01 (118) | 0.185 | 2187.30 | 2081.53 |
| `t3_lotsizing_504` | **84.19** (2 / 206) | 126.40 (376 / 206) | 250.08 (2632, `TimeLimit`) | 250.03 (2751, `TimeLimit`) | 0.844 | 13120.44 | 10518.99 |
| `t3_sched_1000` | **8.00** (31 / 55) | 29.12 (87 / 53) | 250.13 (1628, `TimeLimit`) | 250.11 (1641, `TimeLimit`) | 0.254 | 46818.28 | 46971.09 |
| `t3_mad_g5_i20` | **0.54** (1 / 0) | 3.37 (17 / 0) | 3.26 (17) | 0.54 (1) | 0.697 | 12000.00 | 12000.00 |
| `t3_mad_g6_i30` | **0.90** (1 / 0) | 9.49 (58 / 0) | 8.77 (58) | 15.40 (74) | 1.694 | 16800.00 | 16800.00 |
| `t3_mad_g10_i100` | **8.16** (2 / 0) | 23.51 (25 / 0) | 21.18 (25) | 250.31 (153, `TimeLimit`) | 2.952 | 88000.00 | 88000.00 |
| `t3_mad_g4_i1000` | **32.61** (1 / 0) | 34.75 (2 / 0) | 32.81 (2) | 250.26 (9, `TimeLimit`) | 60.830 | 208000.00 | 208000.00 |
<!-- END GENERATED:FULL_CHECKPOINT_TABLE -->

## 6. Linear Sum Assignment (`goblin/assign` vs. `scipy.optimize.linear_sum_assignment`)

The 22-family synthetic Linear Sum Assignment corpus (`testdata/assign_corpus/manifest.json`; 11 randomized trials per family for Tiers 1-2 and 5 for Tier 3, 200 instances in total) compares pure-Go `assign.LinearSumFlat` against SciPy's C++ `rectangular_lsap` extension in warm state on bit-identical `float64` cost matrices, timing `linear_sum_assignment` without post-solve NumPy array gather overhead.

### 6.1 Aggregate LSAP Tier Summary

<!-- BEGIN GENERATED:ASSIGN_TIER_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `SciPy Solve / goblin` GeoMean [Clustered 95% CI] | Pooled Trial `SciPy Solve / goblin` | Equal-Family `SciPy Total / goblin` | `goblin` Solve Trial (Med) Sum (ms) | SciPy Solve Trial (Med) Sum (ms) | Per-Instance `SciPy Solve / goblin` Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Micro/Small (`N <= 32`) | 6 (66) | **1.59x** [1.27x-1.99x] | 1.59x | 4.80x | 0.219 (0.0197) | 0.338 (0.0309) | 1.62x [1.02x-2.74x] |
| Tier 2: Medium / Target p90 (`64 <= N <= 256`) | 9 (99) | **3.06x** [1.93x-4.86x] | 3.06x | 3.10x | 9.368 (0.838) | 34.707 (3.135) | 2.63x [1.18x-15.91x] |
| Tier 3: Large Tail (`500 <= N <= 2000`) | 7 (35) | **2.81x** [1.83x-4.32x] | 2.81x | 3.55x | 248.992 (50.141) | 1017.957 (201.238) | 2.53x [1.30x-6.10x] |
| Square families ($m = n$) | 16 (146) | **2.81x** [2.08x-3.80x] | 2.77x | 3.91x | 253.558 (50.097) | 1041.544 (202.353) | 2.44x [1.03x-15.91x] |
| Rectangular families ($m \neq n$, wide and tall) | 6 (54) | **1.81x** [1.31x-2.49x] | 1.70x | 3.03x | 5.021 (0.902) | 11.458 (2.051) | 1.98x [1.02x-2.64x] |
| Degenerate / structured (ties, rank-1, geometric, sparse) | 7 (65) | **2.32x** [1.16x-4.61x] | 2.47x | 2.86x | 38.263 (6.796) | 69.159 (11.629) | 1.85x [1.03x-15.91x] |
| **All 22 synthetic LSAP families** | 22 (200) | **2.49x** [1.96x-3.17x] | 2.43x | 3.65x | 258.579 (50.999) | 1053.002 (204.404) | 2.13x [1.02x-15.91x] |
<!-- END GENERATED:ASSIGN_TIER_SUMMARY_TABLE -->

### 6.2 Full 22-Family LSAP Pipeline Comparison

<!-- BEGIN GENERATED:ASSIGN_PIPELINE_TABLE -->
| Problem ID | Shape ($m \times n$) | Family | Paired `SciPy Solve / goblin` | GoSolve Med (ms) | SciPySolve Med (ms) | GoTotal Med (ms) | SciPyTotal Med (ms) | Go Solve Mean $\pm$ SD (ms) | SciPy Solve Mean $\pm$ SD (ms) | Trial 0 Obj | Parity |
| :--- | :---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `a1_canon_4x4` | $4 \times 4$ | `canonical` | **2.15x** | 0.0005 | 0.0011 | 0.0006 | 0.0146 | $0.0005 \pm 0.0001$ | $0.0011 \pm 0.0002$ | 275.00 | `OK` |
| `a1_unif_10x10` | $10 \times 10$ | `uniform` | **1.66x** | 0.0016 | 0.0025 | 0.0018 | 0.0109 | $0.0016 \pm 0.0004$ | $0.0027 \pm 0.0008$ | 18107.93 | `OK` |
| `a1_ties_20x20` | $20 \times 20$ | `integer_ties` | **1.75x** | 0.0035 | 0.0065 | 0.0053 | 0.0161 | $0.0036 \pm 0.0007$ | $0.0064 \pm 0.0017$ | 4.00 | `OK` |
| `a1_wide_16x32` | $16 \times 32$ | `wide` | **1.23x** | 0.0036 | 0.0042 | 0.0049 | 0.0151 | $0.0034 \pm 0.0007$ | $0.0042 \pm 0.0009$ | 5044.66 | `OK` |
| `a1_tall_32x16` | $32 \times 16$ | `tall` | **1.25x** | 0.0038 | 0.0048 | 0.0051 | 0.0162 | $0.0039 \pm 0.0009$ | $0.0048 \pm 0.0009$ | 2840.65 | `OK` |
| `a1_sparse_24x24` | $24 \times 24$ | `sparse` | **1.70x** | 0.0067 | 0.0117 | 0.0110 | 0.0346 | $0.0069 \pm 0.0018$ | $0.0116 \pm 0.0023$ | 2261.00 | `OK` |
| `a2_unif_64x64` | $64 \times 64$ | `uniform` | **2.87x** | 0.0278 | 0.0746 | 0.0339 | 0.102 | $0.0262 \pm 0.0064$ | $0.0736 \pm 0.0119$ | 16825.55 | `OK` |
| `a2_unif_100x100` | $100 \times 100$ | `uniform` | **3.31x** | 0.0540 | 0.184 | 0.0716 | 0.237 | $0.0577 \pm 0.0125$ | $0.190 \pm 0.0288$ | 15794.03 | `OK` |
| `a2_ties_100x100` | $100 \times 100$ | `integer_ties` | **2.13x** | 0.0485 | 0.102 | 0.0743 | 0.153 | $0.0474 \pm 0.0044$ | $0.102 \pm 0.0160$ | 1.00 | `OK` |
| `a2_geom_100x100` | $100 \times 100$ | `geometric` | **1.69x** | 0.143 | 0.233 | 0.149 | 0.276 | $0.152 \pm 0.0472$ | $0.251 \pm 0.0525$ | 610058.93 | `OK` |
| `a2_rank1_100x100` | $100 \times 100$ | `rank1` | **12.37x** | 0.0639 | 0.720 | 0.0833 | 0.809 | $0.0604 \pm 0.0106$ | $0.737 \pm 0.0421$ | 20173201.47 | `OK` |
| `a2_wide_80x200` | $80 \times 200$ | `wide` | **2.01x** | 0.0365 | 0.0741 | 0.0617 | 0.154 | $0.0384 \pm 0.0090$ | $0.0762 \pm 0.0090$ | 3410.92 | `OK` |
| `a2_tall_200x80` | $200 \times 80$ | `tall` | **2.03x** | 0.0405 | 0.0847 | 0.0646 | 0.165 | $0.0426 \pm 0.0088$ | $0.0852 \pm 0.0074$ | 4329.48 | `OK` |
| `a2_max_128x128` | $128 \times 128$ | `maximize` | **3.48x** | 0.0860 | 0.296 | 0.117 | 0.378 | $0.0862 \pm 0.0103$ | $0.300 \pm 0.0341$ | 1233885.41 | `OK` |
| `a2_unif_256x256` | $256 \times 256$ | `uniform` | **3.96x** | 0.339 | 1.368 | 0.444 | 1.799 | $0.341 \pm 0.0564$ | $1.340 \pm 0.126$ | 14858.73 | `OK` |
| `a3_unif_500x500` | $500 \times 500$ | `uniform` | **4.13x** | 1.314 | 5.449 | 1.717 | 8.420 | $1.365 \pm 0.207$ | $5.605 \pm 0.412$ | 16720.22 | `OK` |
| `a3_ties_500x500` | $500 \times 500$ | `integer_ties` | **1.65x** | 0.926 | 1.594 | 1.541 | 4.488 | $0.968 \pm 0.140$ | $1.589 \pm 0.0484$ | 0.00 | `OK` |
| `a3_geom_500x500` | $500 \times 500$ | `geometric` | **1.64x** | 5.605 | 8.963 | 5.826 | 10.075 | $6.090 \pm 2.142$ | $9.805 \pm 2.850$ | 1396753.69 | `OK` |
| `a3_wide_250x1000` | $250 \times 1000$ | `wide` | **2.46x** | 0.363 | 0.858 | 0.777 | 4.012 | $0.360 \pm 0.0293$ | $0.884 \pm 0.0544$ | 2515.07 | `OK` |
| `a3_tall_1000x250` | $1000 \times 250$ | `tall` | **2.29x** | 0.455 | 1.025 | 0.864 | 4.041 | $0.451 \pm 0.0285$ | $1.032 \pm 0.0401$ | 2394.37 | `OK` |
| `a3_unif_1000x1000` | $1000 \times 1000$ | `uniform` | **4.83x** | 6.448 | 29.851 | 8.325 | 39.083 | $6.350 \pm 0.442$ | $30.658 \pm 2.372$ | 16203.23 | `OK` |
| `a3_unif_2000x2000` | $2000 \times 2000$ | `uniform` | **4.54x** | 35.030 | 153.499 | 43.617 | 203.071 | $34.215 \pm 5.510$ | $154.018 \pm 10.729$ | 16450.52 | `OK` |
<!-- END GENERATED:ASSIGN_PIPELINE_TABLE -->

### 6.3 LSAP Scalar vs. `GOEXPERIMENT=simd` (`AllAbsLE64`, `MinReducedSkip64`, `InitReducedRow64`, and `Min2ReducedRow64`)

<!-- BEGIN GENERATED:ASSIGN_SIMD_SUMMARY -->
- **Negative controls** (`max(rows, cols) < 32` with no `>= 8x8` tall transpose and either fused square `Minimize` non-sparse path or `rows * cols < 32`, so no AVX2 kernel runs): 0 of 3 have a 95% interval excluding 1.
- **Instances where AVX2 kernels run** (`max(rows, cols) >= 32`, tall `rows > cols` with `>= 8x8`, or fallback `AllAbsLE64`/`ValidateAndNegate64` at `rows * cols >= 32`): 18 faster, 1 slower, 0 with no detectable effect, out of 19.
<!-- END GENERATED:ASSIGN_SIMD_SUMMARY -->

<!-- BEGIN GENERATED:ASSIGN_SIMD_TABLE -->
| Problem ID | Shape ($m \times n$) | `max(m, n)` | AVX2 kernels reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | :---: | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `a1_canon_4x4` | $4 \times 4$ | 4 | no (control) | identical source | 0.84x [0.55x-1.28x] | 0.0005 | 0.0005 | 11 |
| `a1_unif_10x10` | $10 \times 10$ | 10 | no (control) | identical source | 1.02x [0.98x-1.06x] | 0.0016 | 0.0015 | 11 |
| `a1_ties_20x20` | $20 \times 20$ | 20 | no (control) | identical source | 0.97x [0.94x-1.00x] | 0.0035 | 0.0037 | 11 |
| `a1_wide_16x32` | $16 \times 32$ | 32 | possible | SIMD faster | 1.07x [1.04x-1.10x] | 0.0036 | 0.0034 | 11 |
| `a1_tall_32x16` | $32 \times 16$ | 32 | possible | SIMD faster | 1.13x [1.08x-1.17x] | 0.0038 | 0.0033 | 11 |
| `a1_sparse_24x24` | $24 \times 24$ | 24 | possible | SIMD slower | 0.97x [0.94x-0.99x] | 0.0067 | 0.0068 | 11 |
| `a2_unif_64x64` | $64 \times 64$ | 64 | possible | SIMD faster | 1.22x [1.20x-1.24x] | 0.0278 | 0.0227 | 11 |
| `a2_unif_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.32x [1.25x-1.40x] | 0.0540 | 0.0420 | 11 |
| `a2_ties_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.61x [1.54x-1.68x] | 0.0485 | 0.0312 | 11 |
| `a2_geom_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.68x [1.62x-1.74x] | 0.143 | 0.0881 | 11 |
| `a2_rank1_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.22x [1.12x-1.32x] | 0.0639 | 0.0501 | 11 |
| `a2_wide_80x200` | $80 \times 200$ | 200 | possible | SIMD faster | 1.26x [1.21x-1.31x] | 0.0365 | 0.0291 | 11 |
| `a2_tall_200x80` | $200 \times 80$ | 200 | possible | SIMD faster | 1.26x [1.20x-1.33x] | 0.0405 | 0.0316 | 11 |
| `a2_max_128x128` | $128 \times 128$ | 128 | possible | SIMD faster | 1.37x [1.28x-1.46x] | 0.0860 | 0.0618 | 11 |
| `a2_unif_256x256` | $256 \times 256$ | 256 | possible | SIMD faster | 1.57x [1.51x-1.64x] | 0.339 | 0.202 | 11 |
| `a3_unif_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 1.68x [1.54x-1.82x] | 1.314 | 0.858 | 5 |
| `a3_ties_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.50x [2.17x-2.88x] | 0.926 | 0.387 | 5 |
| `a3_geom_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.62x [2.51x-2.74x] | 5.605 | 2.062 | 5 |
| `a3_wide_250x1000` | $250 \times 1000$ | 1000 | possible | SIMD faster | 1.71x [1.59x-1.84x] | 0.363 | 0.228 | 5 |
| `a3_tall_1000x250` | $1000 \times 250$ | 1000 | possible | SIMD faster | 1.62x [1.52x-1.72x] | 0.455 | 0.265 | 5 |
| `a3_unif_1000x1000` | $1000 \times 1000$ | 1000 | possible | SIMD faster | 1.60x [1.47x-1.74x] | 6.448 | 3.923 | 5 |
| `a3_unif_2000x2000` | $2000 \times 2000$ | 2000 | possible | SIMD faster | 1.51x [1.44x-1.58x] | 35.030 | 22.403 | 5 |
<!-- END GENERATED:ASSIGN_SIMD_TABLE -->

## 7. Production Binary Footprint and Linker Dead-Code Elimination

Standalone `CGO_ENABLED=0` binaries compiled across the four canonical `goblin/assign` and `goblin` build profiles (`bench/results/goblin_binary_size.json`), verifying that unreferenced `WithCertified`, `WithVIPRTrace`, `encoding/json`, and (in `goblin/assign`) `math/big` symbols are eliminated by the Go linker:

<!-- BEGIN GENERATED:BINARY_SIZE_TABLE -->
| Profile | Default Raw / Stripped (KiB) | `GOEXPERIMENT=simd` Raw / Stripped (KiB) | Stripped Delta vs. Default | `goblin` Text (KiB) | `math/big` Syms | `encoding/json` Syms | `VIPR` Syms | `Certif` Syms |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `assign` default (`LinearSum` + `SolveInto`) | 2822.8 / **1768.2** | 2858.1 / **1832.2** | baseline | 118.7 | `0` | `0` | `0` | `0` |
| `assign` certified (`+ assign.WithCertified(true)`) | 2942.9 / **1844.2** | 2980.7 / **1916.2** | +76.0 KiB (+4.3%) | 177.2 | `0` | `0` | `0` | `17` |
| `goblin` default (`Model.Solve`, `DefaultOptions`) | 5921.1 / **3780.2** | 5805.2 / **3800.2** | baseline | 1170.7 | `130` | `0` | `0` | `0` |
| `goblin` certified + VIPR (`+ WithCertified + WithVIPRTrace`) | 7424.8 / **4800.2** | 7286.0 / **4820.2** | +1020.0 KiB (+27.0%) | 1775.3 | `159` | `0` | `225` | `21` |
<!-- END GENERATED:BINARY_SIZE_TABLE -->

## 8. Combinatorial Group-Item Allocation (Automatic `Model.Solve` Dispatch vs. Pure Branch-and-Cut)

The 13-family combinatorial MAD corpus (`testdata/mad_corpus/manifest.json`; 131 randomized trials across the `pmad_base_g10_i2` base instance with exact Trial-0 optimum `24137`, 8 PMAD families across $G \in \{6, 10, 20\}$, $I \in \{4..12\}$, and $\lambda \in \{0.25, 1.0\}$, plus 4 random-weight controls) evaluates default `Model.Solve` (automatic algebraic MAD detection routed to `internal/mad`, alongside internal `StrategyDP` and `StrategyBruteForce` breakdowns when DFS states are at most `250,000`) against 250 ms-capped pure Branch-and-Cut (`WithCombinatorialSearch(false)` on `BackendGo`, in-process `BackendCBC`, and Python `PuLP + CBC` subprocess execution) with `1e-9` combinatorial parity and `[BestBound, Incumbent]` containment.

### 8.1 Aggregate Combinatorial MAD Summary

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Auto Trial (Med) Sum (ms) | DP Trial (Med) Sum (ms) | DFS Trial (Med) Sum (ms) | MILP Go Trial (Med) Sum (ms) [Opt] | In-Process CBC Trial (Med) Sum (ms) [Opt] | Python PuLP+CBC Trial (Med) Sum (ms) [Opt] | Equal-Family `MILP Go / Auto` [95% CI] | Equal-Family `CBC / Auto` [95% CI] | Equal-Family `Python / Auto` [95% CI] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| PMAD base (`G = 10, I = 2`) | 1 (11) | 0.391 (0.0351) | 0.106 (0.0097) | 1.081 (0.0956) | 922.9 (17.8) [8/11] | 779.0 (69.4) [11/11] | 1719.5 (193.5) [11/11] | **828.5x** | **1810.3x** | **3632.8x** |
| PMAD small & medium (`I <= 10`) | 6 (66) | 105.074 (9.527) | 102.165 (9.263) | 416.724 (37.763) [2/6] | 15749.2 (1500.6) [9/66] | 12928.8 (1175.6) [25/66] | 16455.4 (1497.6) [21/66] | **394.1x** [74.1x-2097.3x] | **289.2x** [78.3x-1068.2x] | **410.9x** [84.5x-1998.3x] |
| PMAD large (`I = 12`) | 2 (10) | 324.492 (64.806) | 323.842 (64.689) | skip (>250k) | 2502.0 (500.3) [0/10] | 2542.4 (508.1) [0/10] | 2780.0 (556.0) [0/10] | **8.2x** [0.1x-909.5x] | **8.4x** [0.1x-809.0x] | **9.2x** [0.1x-645.8x] |
| Random-weight MAD controls (`I <= 12`) | 4 (44) | 5.385 (0.480) | 4.440 (0.403) | 314.727 (28.285) | 2275.2 (272.5) [38/44] | 3974.4 (379.1) [34/44] | 5325.9 (541.6) [33/44] | **118.6x** [20.5x-687.4x] | **580.3x** [274.7x-1225.9x] | **1180.2x** [516.8x-2695.3x] |
| **All 13 combinatorial MAD families** | 13 (131) | 435.342 (74.848) | 430.553 (74.364) | 732.533 (66.144) [7/13] | 21449.4 (2291.1) [55/131] | 20224.6 (2132.2) [70/131] | 26280.8 (2788.7) [65/131] | **159.1x** [51.3x-493.7x] | **239.3x** [81.0x-707.3x] | **374.4x** [108.5x-1292.3x] |
<!-- END GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->

### 8.2 Full 13-Family Combinatorial MAD Pipeline Comparison

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
| Problem ID | $G \times I \times T$ | $\lambda$ | Auto Strategy | Auto Med (ms) | DP Med (ms) | DFS Med (ms) | MILP Go 250 ms | In-Process CBC 250 ms | Python PuLP+CBC 250 ms | Trial 0 Obj | Parity |
| :--- | :---: | ---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `pmad_base_g10_i2` | $10 \times 2 \times 6$ | 1.00 | `DP` | 0.0351 | 0.0097 | 0.0956 | 17.75 (8/11 opt) | 69.38 (`Optimal`) | 193.48 (`Optimal`) | 24137.0 | `OK` |
| `pmad_g6_i6_lam025` | $6 \times 6 \times 6$ | 0.25 | `DP` | 0.118 | 0.0925 | 28.554 | 250.03 (5/11 opt) | 106.88 (`Optimal`) | 203.02 (10/11 opt) | 13259.5 | `OK` |
| `pmad_g6_i10_lam10` | $6 \times 10 \times 6$ | 1.00 | `DP` | 3.049 | 3.033 | skip (>250k) | 250.09 (`TimeLimit`) | 252.08 (`TimeLimit`) | 274.34 (`TimeLimit`) | 14018.0 | `OK` |
| `pmad_g6_i12_lam025` | $6 \times 12 \times 6$ | 0.25 | `DP` | 20.749 | 20.927 | skip (>250k) | 250.10 (`TimeLimit`) | 251.30 (`TimeLimit`) | 267.75 (`TimeLimit`) | 9787.0 | `OK` |
| `pmad_g10_i4_lam025` | $10 \times 4 \times 6$ | 0.25 | `DP` | 0.0676 | 0.0356 | 9.209 | 250.04 (4/11 opt) | 56.96 (`Optimal`) | 165.27 (`Optimal`) | 23954.0 | `OK` |
| `pmad_g10_i8_lam10` | $10 \times 8 \times 6$ | 1.00 | `DP` | 0.812 | 0.777 | skip (>250k) | 250.16 (`TimeLimit`) | 252.76 (2/11 opt) | 282.92 (`TimeLimit`) | 21928.0 | `OK` |
| `pmad_g10_i10_lam025` | $10 \times 10 \times 6$ | 0.25 | `DP` | 5.162 | 5.052 | skip (>250k) | 250.15 (`TimeLimit`) | 252.79 (1/11 opt) | 283.84 (`TimeLimit`) | 22570.0 | `OK` |
| `pmad_g20_i6_lam10` | $20 \times 6 \times 6$ | 1.00 | `DP` | 0.318 | 0.273 | skip (>250k) | 250.16 (`TimeLimit`) | 254.16 (`TimeLimit`) | 288.21 (`TimeLimit`) | 43530.0 | `OK` |
| `pmad_g20_i12_lam10` | $20 \times 12 \times 6$ | 1.00 | `DP` | 44.057 | 43.761 | skip (>250k) | 250.16 (`TimeLimit`) | 256.80 (`TimeLimit`) | 288.29 (`TimeLimit`) | 38256.0 | `OK` |
| `mad_comb_rand_g2_i4` | $2 \times 4 \times 6$ | 0.00 | `BruteForce` | 0.0175 | 0.0040 | 0.0024 | 0.59 (`Optimal`) | 11.24 (`Optimal`) | 38.67 (`Optimal`) | 4601.0 | `OK` |
| `mad_comb_rand_g2_i8` | $2 \times 8 \times 6$ | 0.00 | `BruteForce` | 0.0385 | 0.0329 | 0.0195 | 3.32 (`Optimal`) | 13.26 (`Optimal`) | 51.07 (`Optimal`) | 5975.0 | `OK` |
| `mad_comb_rand_g3_i9` | $3 \times 9 \times 6$ | 0.00 | `DP` | 0.0698 | 0.0467 | 0.264 | 18.53 (`Optimal`) | 103.22 (`Optimal`) | 186.68 (10/11 opt) | 7720.0 | `OK` |
| `mad_comb_rand_g4_i12` | $4 \times 12 \times 6$ | 0.00 | `DP` | 0.354 | 0.320 | 28.000 | 250.05 (5/11 opt) | 251.39 (1/11 opt) | 265.19 (1/11 opt) | 7905.0 | `OK` |
<!-- END GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
