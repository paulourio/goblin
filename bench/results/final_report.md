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
- **Unified telemetry source**: fingerprint `a4e310fcedee818b` (working tree on top of commit `a378907c6d542efc0cfc2fc5dac2f3a3d94d8c86`), Go toolchains default `go1.27.3-X:nodwarf5` and SIMD `go1.27.3-X:simd`, Linux kernel `6.18.64-gentoo-r1-x86_64`; the documentation gate rejects any telemetry file whose commit, fingerprint, toolchain SIMD mode, or kernel differs.
- **CPU affinity**: goblin `4`; Python + CBC `4`; Python + SciPy `4`.
- **Python MILP reference**: PuLP `4.2.0`, `CBC devel (git:c1c171ec)` (`cbc`, SHA-256 `0be2af228dd0056d`, `ratioGap=1e-6`, `allowableGap=1e-6`).
- **Python LSAP reference**: SciPy `1.18.1` (`scipy.optimize.linear_sum_assignment`, C++ `rectangular_lsap`), NumPy `2.5.4`.
- **CBC subprocess spawn floor**: 7.01 ms median on a 1-variable MILP and 6.39 ms median on a 1-variable LP (measured separately for provenance; summary tables report unadjusted wall times and paired ratios without floor subtraction).
- **goblin `WithCBC()` backend**: COIN-OR CBC/CLP `devel` (commit `c1c171ec`, vendored in `third_party/Cbc` and built with `-O3 -DNDEBUG`), linked in-process through `cgo` when built with `-tags cbc` (`gb.WithCBC()`). Both Python `PuLP + CBC` and in-process `BackendCBC` run the same `c1c171ec` solver stack at matching `1e-6` relative and absolute MIP gap tolerances; untouched default settings map `MaxCutPasses` to `passC = 30` on `BackendCBC`, neither backend caps nodes by default, and both honor explicit `WithMaxNodes` and `WithMaxCutPasses` overrides.
<!-- END GENERATED:PROVENANCE -->

## 2. Aggregate Workload Tier Summary

Tier 1 micro-models are dominated by Python subprocess spawn overhead, and the planted-gap MAD family is constructed so that root heuristics close the gap without branching; the bold row isolates solver-dominated Tier 2 and Tier 3 non-planted MILPs across paired trial instances.

<!-- BEGIN GENERATED:TIER_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `Py / Go` GeoMean [Clustered 95% CI] | Pooled Trial `Py / Go` | Equal-Family `Go / CBC` | `Go` Trial (Med) Sum (ms) | `CBC` Trial (Med) Sum (ms) | `Py` Trial (Med) Sum (ms) | Per-Instance `Py / Go` Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Canonical micro-models (`N <= 26`, spawn-dominated) | 10 (110) | **349.56x** [159.23x-767.41x] | 349.56x | 0.05x | 9.5 (0.8) | 148.1 (13.9) | 1124.0 (105.4) | 494.42x [35.55x-1317.51x] |
| Tier 2: Target p90 MILPs (`30 <= N <= 84`) | 13 (143) | **19.70x** [11.87x-32.69x] | 19.70x | 0.17x | 540.5 (36.5) | 1706.4 (153.3) | 4366.3 (426.2) | 24.13x [1.31x-180.49x] |
| Tier 3: Large tail MILPs (`145 <= N <= 4036`) | 8 (40) | **9.89x** [4.56x-21.45x] | 9.89x | 0.26x | 878.4 (162.6) | 2498.8 (509.5) | 6213.7 (1072.3) | 9.86x [1.08x-64.29x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **12.78x** [7.39x-22.08x] | 14.17x | 0.21x | 1098.2 (152.6) | 2881.0 (377.3) | 6812.7 (992.3) | 12.67x [1.31x-180.49x] |
| Tier 3 non-MAD MILPs | 4 (20) | **7.29x** [1.27x-41.76x] | 7.29x | 0.30x | 567.3 (117.0) | 1234.4 (229.1) | 2802.8 (598.3) | 5.17x [1.45x-64.29x] |
| Planted-gap MAD family (zero root LP gap by design) | 8 (64) | **25.86x** [11.96x-55.94x] | 33.07x | 0.18x | 322.0 (46.6) | 1336.7 (286.5) | 3882.0 (516.5) | 38.19x [1.08x-162.19x] |
| Random-weight MAD (negative controls) | 3 (33) | **16.18x** [0.76x-342.60x] | 16.18x | 0.19x | 317.0 (21.9) | 945.0 (95.1) | 2253.7 (251.2) | 14.25x [1.31x-115.75x] |
| All non-planted families (Tiers 1-3) | 23 (229) | **49.25x** [20.95x-115.77x] | 60.16x | 0.12x | 1106.5 (153.3) | 3016.6 (390.0) | 7822.1 (1087.4) | 44.63x [1.31x-1317.51x] |
| All 31 synthetic corpus families | 31 (293) | **41.71x** [21.76x-79.94x] | 52.79x | 0.13x | 1428.4 (199.9) | 4353.3 (676.6) | 11704.0 (1603.9) | 41.05x [1.08x-1317.51x] |
<!-- END GENERATED:TIER_SUMMARY_TABLE -->

### 2.1 Pure-Go vs. In-Process C++ CBC Aggregate Summary

Comparing `BackendGo` directly against in-process `BackendCBC` removes Python MPS formatting and subprocess spawn overhead across the same five workload subsets:

<!-- BEGIN GENERATED:CBC_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `BackendCBC / BackendGo` Total [Clustered 95% CI] | Equal-Family `BackendCBC / BackendGo` Solve [Clustered 95% CI] | `BackendGo` Trial (Med) Sum (ms) | `BackendCBC` Trial (Med) Sum (ms) | Per-Instance `CBC / Go` Total Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Micro-models (`N <= 26`) | 10 (110) | **18.40x** [8.13x-41.67x] | **39.76x** [12.93x-122.25x] | 9.5 (0.8) | 148.1 (13.9) | 14.19x [3.33x-141.94x] |
| Tier 2: Medium MILPs (`30 <= N <= 84`) | 13 (143) | **5.73x** [4.06x-8.09x] | **6.41x** [4.34x-9.48x] | 540.5 (36.5) | 1706.4 (153.3) | 5.87x [0.56x-48.62x] |
| Tier 3: Large MILPs (`145 <= N <= 4036`) | 8 (40) | **3.84x** [2.13x-6.93x] | **4.19x** [2.24x-7.84x] | 878.4 (162.6) | 2498.8 (509.5) | 3.86x [0.39x-14.47x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **4.79x** [3.18x-7.24x] | **5.01x** [3.22x-7.80x] | 1098.2 (152.6) | 2881.0 (377.3) | 5.44x [0.56x-48.62x] |
| All 31 synthetic families | 31 (293) | **7.53x** [5.17x-10.98x] | **10.35x** [6.20x-17.30x] | 1428.4 (199.9) | 4353.3 (676.6) | 7.09x [0.39x-141.94x] |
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
| `t1_std_lp` | 3 | 3 | **847.2x** [678.8x-1113.2x] | 0.01 | 6.64 | 0.00 | 6.58 | 0.004 | 0.056 | `OK` |
| `t1_std_lp_max` | 3 | 3 | **938.4x** [646.2x-1317.5x] | 0.01 | 6.62 | 0.00 | 6.56 | 0.004 | 0.055 | `OK` |
| `t1_std_mip` | 3 | 3 | **882.1x** [594.9x-1138.6x] | 0.01 | 7.76 | 0.00 | 7.70 | 0.004 | 0.059 | `OK` |
| `t1_mip_float_obj` | 3 | 3 | **967.9x** [708.4x-1086.5x] | 0.01 | 7.73 | 0.00 | 7.67 | 0.003 | 0.061 | `OK` |
| `t1_whiskas` | 6 | 5 | **433.7x** [347.1x-548.4x] | 0.02 | 6.75 | 0.01 | 6.66 | 0.009 | 0.085 | `OK` |
| `t1_furniture` | 2 | 3 | **260.9x** [89.1x-546.7x] | 0.03 | 8.52 | 0.02 | 8.46 | 0.006 | 0.060 | `OK` |
| `t1_knapsack_12` | 12 | 3 | **77.4x** [35.5x-171.5x] | 0.14 | 9.84 | 0.13 | 9.74 | 0.017 | 0.101 | `OK` |
| `t1_infeasible_mip` | 2 | 1 | **694.6x** [284.1x-1219.9x] | 0.01 | 6.72 | 0.00 | 6.67 | 0.007 | 0.051 | `OK` |
| `t1_mad_g2_i4` | 26 | 34 | **100.0x** [55.1x-162.2x] | 0.11 | 10.32 | 0.06 | 10.09 | 0.042 | 0.236 | `OK` |
| `t1_mad_rand_g2_i4` | 26 | 34 | **66.0x** [41.6x-115.8x] | 0.50 | 34.45 | 0.47 | 34.21 | 0.026 | 0.242 | `OK` |
| `t2_mkp_30` | 30 | 6 | **10.0x** [4.7x-14.9x] | 2.40 | 28.71 | 2.39 | 28.53 | 0.018 | 0.176 | `OK` |
| `t2_mkp_50` | 50 | 8 | **5.2x** [2.6x-31.2x] | 5.21 | 18.02 | 5.16 | 17.76 | 0.033 | 0.265 | `OK` |
| `t2_cflp_36` | 36 | 11 | **56.6x** [23.1x-180.5x] | 0.18 | 10.07 | 0.16 | 9.88 | 0.019 | 0.180 | `OK` |
| `t2_cflp_49` | 49 | 13 | **36.2x** [21.2x-92.1x] | 0.35 | 10.97 | 0.32 | 10.74 | 0.024 | 0.217 | `OK` |
| `t2_gap_45` | 45 | 13 | **18.8x** [4.4x-70.3x] | 0.87 | 14.93 | 0.85 | 14.72 | 0.023 | 0.208 | `OK` |
| `t2_lotsizing_48` | 48 | 32 | **11.8x** [5.0x-29.5x] | 3.94 | 68.85 | 3.86 | 68.61 | 0.030 | 0.242 | `OK` |
| `t2_binpack_44` | 44 | 14 | **13.6x** [5.5x-25.9x] | 1.04 | 14.14 | 1.02 | 13.93 | 0.023 | 0.211 | `OK` |
| `t2_setcover_50` | 50 | 20 | **52.5x** [7.1x-135.8x] | 0.18 | 11.57 | 0.14 | 11.24 | 0.032 | 0.312 | `OK` |
| `t2_mad_g2_i8` | 34 | 38 | **44.6x** [38.3x-51.1x] | 0.22 | 9.43 | 0.16 | 9.14 | 0.058 | 0.289 | `OK` |
| `t2_mad_g3_i9` | 54 | 54 | **51.4x** [38.1x-65.1x] | 0.19 | 10.59 | 0.13 | 10.14 | 0.058 | 0.431 | `OK` |
| `t2_mad_g4_i12` | 84 | 72 | **26.9x** [23.0x-32.6x] | 0.46 | 12.16 | 0.33 | 11.54 | 0.118 | 0.625 | `OK` |
| `t2_mad_rand_g2_i8` | 34 | 38 | **9.5x** [3.5x-24.8x] | 3.20 | 48.56 | 3.13 | 48.24 | 0.040 | 0.309 | `OK` |
| `t2_mad_rand_g3_i9` | 54 | 54 | **6.8x** [1.3x-28.4x] | 18.21 | 168.23 | 18.14 | 167.79 | 0.065 | 0.443 | `OK` |
| `t3_mkp_200` | 200 | 8 | **4.3x** [3.2x-5.2x] | 23.05 | 114.48 | 22.96 | 113.87 | 0.083 | 0.606 | `OK` |
| `t3_cflp_300` | 300 | 34 | **31.5x** [7.3x-64.3x] | 6.44 | 245.43 | 6.33 | 244.52 | 0.113 | 0.916 | `OK` |
| `t3_lotsizing_504` | 504 | 336 | **2.5x** [1.5x-4.3x] | 79.46 | 157.00 | 79.25 | 155.17 | 0.229 | 1.838 | `OK` |
| `t3_sched_1000` | 1000 | 100 | **8.4x** [3.9x-12.5x] | 8.06 | 81.38 | 7.73 | 78.43 | 0.377 | 2.765 | `OK` |
| `t3_mad_g5_i20` | 145 | 95 | **32.1x** [26.9x-37.6x] | 0.56 | 18.23 | 0.43 | 17.14 | 0.131 | 1.035 | `OK` |
| `t3_mad_g6_i30` | 234 | 120 | **17.6x** [11.0x-25.3x] | 1.07 | 18.97 | 0.85 | 17.24 | 0.223 | 1.729 | `OK` |
| `t3_mad_g10_i100` | 1090 | 250 | **5.7x** [1.1x-14.0x] | 8.59 | 61.91 | 7.50 | 53.39 | 1.231 | 8.266 | `OK` |
| `t3_mad_g4_i1000` | 4036 | 1060 | **10.1x** [4.4x-24.2x] | 35.39 | 374.93 | 30.87 | 340.34 | 4.562 | 35.595 | `OK` |
<!-- END GENERATED:FULL_PIPELINE_TABLE -->

## 4. Scalar vs. `GOEXPERIMENT=simd` Build

Ratios are geometric means of per-trial `scalar / SIMD` solve times over the same instances, with 95% t-intervals on the log ratios. "Reachable" is a necessary condition only: the AVX2 `Dot64`/`Axpy64`/`Scale64` paths need a slice of length at least 32, which requires `n + m >= 32`.

<!-- BEGIN GENERATED:SIMD_SUMMARY -->
- **Negative controls** (`n + m < 32`, no AVX2 kernel can run): 4 of 8 have a 95% interval excluding 1. Observed shifts on these micro-models reflect binary code layout and run-to-run variance under `GOEXPERIMENT=simd`, not vector execution.
- **Instances where AVX2 can run**: 2 faster, 0 slower, 21 with no detectable effect, out of 23.
<!-- END GENERATED:SIMD_SUMMARY -->

<!-- BEGIN GENERATED:SIMD_EFFECT_TABLE -->
| Problem ID | `n + m` | AVX2 `Dot64`/`Axpy64` reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `t1_std_lp` | 6 | no (control) | identical source | 1.12x [0.96x-1.30x] | 0.004 | 0.003 | 11 |
| `t1_std_lp_max` | 6 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.96x [0.93x-0.99x] | 0.003 | 0.003 | 11 |
| `t1_std_mip` | 6 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.93x [0.86x-1.00x] | 0.004 | 0.005 | 11 |
| `t1_mip_float_obj` | 6 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.94x [0.90x-0.98x] | 0.004 | 0.004 | 11 |
| `t1_whiskas` | 11 | no (control) | identical source | 0.95x [0.88x-1.02x] | 0.006 | 0.007 | 11 |
| `t1_furniture` | 5 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.95x [0.90x-1.00x] | 0.018 | 0.019 | 11 |
| `t1_knapsack_12` | 15 | no (control) | identical source | 0.98x [0.95x-1.01x] | 0.125 | 0.131 | 11 |
| `t1_infeasible_mip` | 3 | no (control) | identical source | 0.96x [0.84x-1.10x] | 0.000 | 0.000 | 11 |
| `t1_mad_g2_i4` | 60 | possible | no detectable effect | 1.00x [0.84x-1.21x] | 0.058 | 0.068 | 11 |
| `t1_mad_rand_g2_i4` | 60 | possible | no detectable effect | 1.02x [0.98x-1.06x] | 0.473 | 0.464 | 11 |
| `t2_mkp_30` | 36 | possible | no detectable effect | 0.97x [0.93x-1.02x] | 2.388 | 2.416 | 11 |
| `t2_mkp_50` | 58 | possible | no detectable effect | 1.01x [1.00x-1.01x] | 5.164 | 5.105 | 11 |
| `t2_cflp_36` | 47 | possible | no detectable effect | 0.97x [0.95x-1.00x] | 0.156 | 0.152 | 11 |
| `t2_cflp_49` | 62 | possible | no detectable effect | 1.00x [0.98x-1.02x] | 0.325 | 0.334 | 11 |
| `t2_gap_45` | 58 | possible | no detectable effect | 0.99x [0.93x-1.05x] | 0.848 | 0.863 | 11 |
| `t2_lotsizing_48` | 80 | possible | no detectable effect | 1.03x [0.98x-1.07x] | 3.861 | 3.539 | 11 |
| `t2_binpack_44` | 58 | possible | no detectable effect | 0.93x [0.86x-1.01x] | 1.023 | 1.030 | 11 |
| `t2_setcover_50` | 70 | possible | no detectable effect | 0.99x [0.93x-1.06x] | 0.144 | 0.147 | 11 |
| `t2_mad_g2_i8` | 72 | possible | no detectable effect | 0.95x [0.87x-1.04x] | 0.156 | 0.166 | 11 |
| `t2_mad_g3_i9` | 108 | possible | SIMD faster | 1.06x [1.04x-1.09x] | 0.133 | 0.125 | 11 |
| `t2_mad_g4_i12` | 156 | possible | no detectable effect | 1.00x [0.92x-1.09x] | 0.333 | 0.343 | 11 |
| `t2_mad_rand_g2_i8` | 72 | possible | no detectable effect | 1.01x [0.98x-1.04x] | 3.133 | 3.030 | 11 |
| `t2_mad_rand_g3_i9` | 108 | possible | no detectable effect | 1.01x [0.99x-1.02x] | 18.144 | 17.826 | 11 |
| `t3_mkp_200` | 208 | possible | no detectable effect | 1.04x [0.99x-1.08x] | 22.962 | 23.141 | 5 |
| `t3_cflp_300` | 334 | possible | no detectable effect | 1.00x [0.90x-1.11x] | 6.326 | 6.827 | 5 |
| `t3_lotsizing_504` | 840 | possible | no detectable effect | 0.99x [0.94x-1.05x] | 79.251 | 81.695 | 5 |
| `t3_sched_1000` | 1100 | possible | no detectable effect | 1.03x [0.94x-1.14x] | 7.734 | 7.416 | 5 |
| `t3_mad_g5_i20` | 240 | possible | no detectable effect | 0.97x [0.94x-1.02x] | 0.435 | 0.441 | 5 |
| `t3_mad_g6_i30` | 354 | possible | no detectable effect | 1.00x [0.88x-1.13x] | 0.846 | 0.813 | 5 |
| `t3_mad_g10_i100` | 1340 | possible | no detectable effect | 0.97x [0.94x-1.00x] | 7.497 | 7.536 | 5 |
| `t3_mad_g4_i1000` | 5096 | possible | SIMD faster | 1.07x [1.02x-1.12x] | 30.867 | 27.404 | 5 |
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
| `t1_mip_float_obj` | **0.00** (1 / 0) | 0.01 (1 / 0) | 0.01 (1) | 0.01 (3) | 0.002 | 64.95 | 58.90 |
| `t1_whiskas` | **0.01** (1 / 0) | 0.01 (1 / 0) | 0.01 (1) | 0.00 (1) | 0.003 | 0.52 | 0.52 |
| `t1_furniture` | **0.02** (1 / 0) | 0.01 (1 / 0) | 0.02 (1) | 0.01 (1) | 0.003 | 1075.00 | 1075.00 |
| `t1_knapsack_12` | **0.13** (1 / 8) | 0.15 (2 / 8) | 0.20 (18) | 0.29 (35) | 0.009 | 513.24 | 578.65 |
| `t1_infeasible_mip` | **0.00** (0 / 0) | 0.00 (0 / 0) | 0.00 (0) | 0.00 (0) | 0.003 | 0.00 | 1.50 |
| `t1_mad_g2_i4` | **0.06** (1 / 0) | 0.06 (1 / 0) | 0.05 (1) | 0.53 (4) | 0.083 | 2400.00 | 2400.00 |
| `t1_mad_rand_g2_i4` | **0.47** (2 / 0) | 0.57 (12 / 0) | 0.55 (12) | 0.79 (109) | 0.105 | 4601.00 | 4257.00 |
| `t2_mkp_30` | **2.39** (5 / 9) | 3.24 (40 / 9) | 1.21 (51) | 1.09 (61) | 0.030 | 1917.24 | 1966.92 |
| `t2_mkp_50` | **5.16** (1 / 4) | 14.79 (2 / 4) | 5.75 (118) | 5.98 (111) | 0.045 | 2620.01 | 2648.37 |
| `t2_cflp_36` | **0.16** (1 / 2) | 0.25 (3 / 2) | 0.18 (7) | 0.19 (7) | 0.027 | 801.17 | 781.97 |
| `t2_cflp_49` | **0.32** (1 / 10) | 0.65 (4 / 10) | 0.33 (9) | 0.31 (9) | 0.039 | 909.02 | 827.30 |
| `t2_gap_45` | **0.85** (1 / 9) | 0.43 (1 / 9) | 1.80 (41) | 2.15 (60) | 0.029 | 195.18 | 178.04 |
| `t2_lotsizing_48` | **3.86** (2 / 37) | 7.16 (25 / 37) | 3.30 (162) | 3.86 (199) | 0.061 | 2245.81 | 2052.34 |
| `t2_binpack_44` | **1.02** (2 / 6) | 1.50 (5 / 6) | 9.07 (772) | 29.60 (1941) | 0.031 | 30.32 | 29.30 |
| `t2_setcover_50` | **0.14** (1 / 6) | 0.40 (2 / 6) | 0.71 (6) | 0.68 (6) | 0.033 | 58.10 | 56.84 |
| `t2_mad_g2_i8` | **0.16** (1 / 0) | 0.87 (8 / 0) | 0.77 (8) | 0.76 (9) | 0.114 | 2400.00 | 2400.00 |
| `t2_mad_g3_i9` | **0.13** (1 / 0) | 0.13 (2 / 0) | 0.14 (2) | 2.81 (13) | 0.250 | 4800.00 | 4800.00 |
| `t2_mad_g4_i12` | **0.33** (1 / 0) | 3.46 (22 / 0) | 3.17 (22) | 5.44 (23) | 0.370 | 8000.00 | 8000.00 |
| `t2_mad_rand_g2_i8` | **3.13** (43 / 0) | 3.08 (112 / 0) | 3.06 (112) | 3.90 (45) | 0.155 | 5975.00 | 5894.00 |
| `t2_mad_rand_g3_i9` | **18.14** (196 / 0) | 32.20 (188 / 0) | 32.26 (188) | 84.77 (682) | 0.289 | 7720.00 | 6060.00 |
| `t3_mkp_200` | **22.96** (250 / 14) | 112.37 (1135 / 16) | 227.82 (5000, `NodeLimit`) | 212.58 (5000, `NodeLimit`) | 0.132 | 12906.80 | 12955.46 |
| `t3_cflp_300` | **6.33** (1 / 28) | 19.83 (54 / 34) | 9.64 (116) | 9.22 (118) | 0.177 | 2187.30 | 2081.53 |
| `t3_lotsizing_504` | **79.25** (2 / 206) | 117.42 (376 / 206) | 250.09 (2805, `TimeLimit`) | 250.03 (2921, `TimeLimit`) | 0.734 | 13120.44 | 10518.99 |
| `t3_sched_1000` | **7.73** (31 / 55) | 28.33 (87 / 53) | 250.12 (1703, `TimeLimit`) | 250.05 (1710, `TimeLimit`) | 0.231 | 46818.28 | 46971.09 |
| `t3_mad_g5_i20` | **0.43** (1 / 0) | 3.17 (17 / 0) | 3.03 (17) | 0.50 (1) | 0.647 | 12000.00 | 12000.00 |
| `t3_mad_g6_i30` | **0.85** (1 / 0) | 9.63 (58 / 0) | 8.28 (58) | 14.15 (74) | 1.657 | 16800.00 | 16800.00 |
| `t3_mad_g10_i100` | **7.50** (2 / 0) | 22.68 (25 / 0) | 19.55 (25) | 250.03 (159, `TimeLimit`) | 2.630 | 88000.00 | 88000.00 |
| `t3_mad_g4_i1000` | **30.87** (1 / 0) | 32.57 (2 / 0) | 31.31 (2) | 250.48 (9, `TimeLimit`) | 56.528 | 208000.00 | 208000.00 |
<!-- END GENERATED:FULL_CHECKPOINT_TABLE -->

## 6. Linear Sum Assignment (`goblin/assign` vs. `scipy.optimize.linear_sum_assignment`)

The 22-family synthetic Linear Sum Assignment corpus (`testdata/assign_corpus/manifest.json`; 11 randomized trials per family for Tiers 1-2 and 5 for Tier 3, 200 instances in total) compares pure-Go `assign.LinearSumFlat` against SciPy's C++ `rectangular_lsap` extension in warm state on bit-identical `float64` cost matrices, timing `linear_sum_assignment` without post-solve NumPy array gather overhead.

### 6.1 Aggregate LSAP Tier Summary

<!-- BEGIN GENERATED:ASSIGN_TIER_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `SciPy Solve / goblin` GeoMean [Clustered 95% CI] | Pooled Trial `SciPy Solve / goblin` | Equal-Family `SciPy Total / goblin` | `goblin` Solve Trial (Med) Sum (ms) | SciPy Solve Trial (Med) Sum (ms) | Per-Instance `SciPy Solve / goblin` Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Micro/Small (`N <= 32`) | 6 (66) | **1.48x** [1.20x-1.83x] | 1.48x | 4.15x | 0.213 (0.0190) | 0.306 (0.0281) | 1.54x [0.84x-2.57x] |
| Tier 2: Medium / Target p90 (`64 <= N <= 256`) | 9 (99) | **2.98x** [1.81x-4.90x] | 2.98x | 2.81x | 9.157 (0.802) | 33.498 (3.029) | 2.60x [1.05x-17.61x] |
| Tier 3: Large Tail (`500 <= N <= 2000`) | 7 (35) | **2.70x** [1.76x-4.15x] | 2.70x | 3.56x | 235.069 (45.819) | 942.746 (187.128) | 2.42x [1.40x-6.12x] |
| Square families ($m = n$) | 16 (146) | **2.72x** [1.98x-3.74x] | 2.68x | 3.62x | 239.365 (45.736) | 965.920 (188.284) | 2.24x [0.88x-17.61x] |
| Rectangular families ($m \neq n$, wide and tall) | 6 (54) | **1.68x** [1.24x-2.28x] | 1.59x | 2.78x | 5.074 (0.903) | 10.630 (1.902) | 1.81x [0.84x-2.44x] |
| Degenerate / structured (ties, rank-1, geometric, sparse) | 7 (65) | **2.31x** [1.10x-4.82x] | 2.46x | 2.74x | 35.917 (6.301) | 64.875 (10.816) | 1.80x [0.88x-17.61x] |
| **All 22 synthetic LSAP families** | 22 (200) | **2.39x** [1.86x-3.07x] | 2.33x | 3.37x | 244.439 (46.640) | 976.550 (190.185) | 2.00x [0.84x-17.61x] |
<!-- END GENERATED:ASSIGN_TIER_SUMMARY_TABLE -->

### 6.2 Full 22-Family LSAP Pipeline Comparison

<!-- BEGIN GENERATED:ASSIGN_PIPELINE_TABLE -->
| Problem ID | Shape ($m \times n$) | Family | Paired `SciPy Solve / goblin` | GoSolve Med (ms) | SciPySolve Med (ms) | GoTotal Med (ms) | SciPyTotal Med (ms) | Go Solve Mean $\pm$ SD (ms) | SciPy Solve Mean $\pm$ SD (ms) | Trial 0 Obj | Parity |
| :--- | :---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `a1_canon_4x4` | $4 \times 4$ | `canonical` | **1.97x** | 0.0005 | 0.0009 | 0.0006 | 0.0114 | $0.0005 \pm 0.0001$ | $0.0009 \pm 0.0001$ | 275.00 | `OK` |
| `a1_unif_10x10` | $10 \times 10$ | `uniform` | **1.47x** | 0.0016 | 0.0023 | 0.0019 | 0.0099 | $0.0016 \pm 0.0004$ | $0.0023 \pm 0.0005$ | 18107.93 | `OK` |
| `a1_ties_20x20` | $20 \times 20$ | `integer_ties` | **1.65x** | 0.0035 | 0.0060 | 0.0053 | 0.0150 | $0.0036 \pm 0.0009$ | $0.0060 \pm 0.0017$ | 4.00 | `OK` |
| `a1_wide_16x32` | $16 \times 32$ | `wide` | **1.17x** | 0.0035 | 0.0039 | 0.0052 | 0.0139 | $0.0033 \pm 0.0006$ | $0.0038 \pm 0.0008$ | 5044.66 | `OK` |
| `a1_tall_32x16` | $32 \times 16$ | `tall` | **1.19x** | 0.0034 | 0.0042 | 0.0054 | 0.0145 | $0.0037 \pm 0.0010$ | $0.0043 \pm 0.0008$ | 2840.65 | `OK` |
| `a1_sparse_24x24` | $24 \times 24$ | `sparse` | **1.61x** | 0.0065 | 0.0108 | 0.0114 | 0.0324 | $0.0067 \pm 0.0021$ | $0.0105 \pm 0.0018$ | 2261.00 | `OK` |
| `a2_unif_64x64` | $64 \times 64$ | `uniform` | **2.67x** | 0.0292 | 0.0728 | 0.0411 | 0.0993 | $0.0265 \pm 0.0067$ | $0.0692 \pm 0.0102$ | 16825.55 | `OK` |
| `a2_unif_100x100` | $100 \times 100$ | `uniform` | **3.22x** | 0.0541 | 0.178 | 0.0843 | 0.226 | $0.0552 \pm 0.0081$ | $0.178 \pm 0.0259$ | 15794.03 | `OK` |
| `a2_ties_100x100` | $100 \times 100$ | `integer_ties` | **2.10x** | 0.0481 | 0.101 | 0.0870 | 0.148 | $0.0490 \pm 0.0104$ | $0.102 \pm 0.0138$ | 1.00 | `OK` |
| `a2_geom_100x100` | $100 \times 100$ | `geometric` | **1.68x** | 0.139 | 0.229 | 0.169 | 0.272 | $0.148 \pm 0.0468$ | $0.243 \pm 0.0439$ | 610058.93 | `OK` |
| `a2_rank1_100x100` | $100 \times 100$ | `rank1` | **13.89x** | 0.0605 | 0.768 | 0.0798 | 0.844 | $0.0566 \pm 0.0088$ | $0.778 \pm 0.0290$ | 20173201.47 | `OK` |
| `a2_wide_80x200` | $80 \times 200$ | `wide` | **1.83x** | 0.0357 | 0.0698 | 0.0647 | 0.141 | $0.0394 \pm 0.0110$ | $0.0703 \pm 0.0077$ | 3410.92 | `OK` |
| `a2_tall_200x80` | $200 \times 80$ | `tall` | **1.86x** | 0.0398 | 0.0763 | 0.0659 | 0.148 | $0.0427 \pm 0.0098$ | $0.0780 \pm 0.0068$ | 4329.48 | `OK` |
| `a2_max_128x128` | $128 \times 128$ | `maximize` | **3.40x** | 0.0808 | 0.274 | 0.104 | 0.353 | $0.0820 \pm 0.0092$ | $0.279 \pm 0.0312$ | 1233885.41 | `OK` |
| `a2_unif_256x256` | $256 \times 256$ | `uniform` | **3.77x** | 0.315 | 1.260 | 0.427 | 1.648 | $0.333 \pm 0.0512$ | $1.248 \pm 0.126$ | 14858.73 | `OK` |
| `a3_unif_500x500` | $500 \times 500$ | `uniform` | **3.79x** | 1.241 | 5.137 | 1.954 | 7.775 | $1.399 \pm 0.264$ | $5.236 \pm 0.380$ | 16720.22 | `OK` |
| `a3_ties_500x500` | $500 \times 500$ | `integer_ties` | **1.66x** | 0.864 | 1.475 | 1.449 | 4.074 | $0.884 \pm 0.0433$ | $1.466 \pm 0.0559$ | 0.00 | `OK` |
| `a3_geom_500x500` | $500 \times 500$ | `geometric` | **1.61x** | 5.180 | 8.226 | 5.776 | 9.097 | $5.718 \pm 2.214$ | $9.003 \pm 2.614$ | 1396753.69 | `OK` |
| `a3_wide_250x1000` | $250 \times 1000$ | `wide` | **2.31x** | 0.364 | 0.788 | 0.728 | 3.676 | $0.352 \pm 0.0296$ | $0.811 \pm 0.0604$ | 2515.07 | `OK` |
| `a3_tall_1000x250` | $1000 \times 250$ | `tall` | **2.08x** | 0.457 | 0.959 | 0.838 | 3.958 | $0.467 \pm 0.0481$ | $0.971 \pm 0.0288$ | 2394.37 | `OK` |
| `a3_unif_1000x1000` | $1000 \times 1000$ | `uniform` | **4.78x** | 5.927 | 28.218 | 7.500 | 36.593 | $5.902 \pm 0.194$ | $28.269 \pm 2.212$ | 16203.23 | `OK` |
| `a3_unif_2000x2000` | $2000 \times 2000$ | `uniform` | **4.48x** | 31.786 | 142.324 | 38.697 | 185.635 | $32.291 \pm 6.663$ | $142.792 \pm 11.900$ | 16450.52 | `OK` |
<!-- END GENERATED:ASSIGN_PIPELINE_TABLE -->

### 6.3 LSAP Scalar vs. `GOEXPERIMENT=simd` (`AllAbsLE64`, `MinReducedSkip64`, `InitReducedRow64`, and `Min2ReducedRow64`)

<!-- BEGIN GENERATED:ASSIGN_SIMD_SUMMARY -->
- **Negative controls** (`max(rows, cols) < 32` with no `>= 8x8` tall transpose and either fused square `Minimize` non-sparse path or `rows * cols < 32`, so no AVX2 kernel runs): 0 of 3 have a 95% interval excluding 1.
- **Instances where AVX2 kernels run** (`max(rows, cols) >= 32`, tall `rows > cols` with `>= 8x8`, or fallback `AllAbsLE64`/`ValidateAndNegate64` at `rows * cols >= 32`): 17 faster, 0 slower, 2 with no detectable effect, out of 19.
<!-- END GENERATED:ASSIGN_SIMD_SUMMARY -->

<!-- BEGIN GENERATED:ASSIGN_SIMD_TABLE -->
| Problem ID | Shape ($m \times n$) | `max(m, n)` | AVX2 kernels reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | :---: | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `a1_canon_4x4` | $4 \times 4$ | 4 | no (control) | identical source | 0.95x [0.87x-1.04x] | 0.0005 | 0.0005 | 11 |
| `a1_unif_10x10` | $10 \times 10$ | 10 | no (control) | identical source | 1.01x [0.98x-1.04x] | 0.0016 | 0.0016 | 11 |
| `a1_ties_20x20` | $20 \times 20$ | 20 | no (control) | identical source | 0.96x [0.91x-1.03x] | 0.0035 | 0.0036 | 11 |
| `a1_wide_16x32` | $16 \times 32$ | 32 | possible | SIMD faster | 1.10x [1.08x-1.12x] | 0.0035 | 0.0032 | 11 |
| `a1_tall_32x16` | $32 \times 16$ | 32 | possible | SIMD faster | 1.15x [1.06x-1.24x] | 0.0034 | 0.0031 | 11 |
| `a1_sparse_24x24` | $24 \times 24$ | 24 | possible | no detectable effect | 0.98x [0.96x-1.01x] | 0.0065 | 0.0064 | 11 |
| `a2_unif_64x64` | $64 \times 64$ | 64 | possible | SIMD faster | 1.16x [1.02x-1.33x] | 0.0292 | 0.0237 | 11 |
| `a2_unif_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.29x [1.09x-1.53x] | 0.0541 | 0.0422 | 11 |
| `a2_ties_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.75x [1.52x-2.03x] | 0.0481 | 0.0294 | 11 |
| `a2_geom_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.70x [1.65x-1.76x] | 0.139 | 0.0805 | 11 |
| `a2_rank1_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.23x [1.18x-1.28x] | 0.0605 | 0.0467 | 11 |
| `a2_wide_80x200` | $80 \times 200$ | 200 | possible | SIMD faster | 1.40x [1.22x-1.60x] | 0.0357 | 0.0281 | 11 |
| `a2_tall_200x80` | $200 \times 80$ | 200 | possible | SIMD faster | 1.27x [1.05x-1.53x] | 0.0398 | 0.0314 | 11 |
| `a2_max_128x128` | $128 \times 128$ | 128 | possible | SIMD faster | 1.35x [1.22x-1.50x] | 0.0808 | 0.0573 | 11 |
| `a2_unif_256x256` | $256 \times 256$ | 256 | possible | SIMD faster | 1.56x [1.45x-1.69x] | 0.315 | 0.201 | 11 |
| `a3_unif_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 1.74x [1.28x-2.36x] | 1.241 | 0.747 | 5 |
| `a3_ties_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.36x [2.21x-2.51x] | 0.864 | 0.377 | 5 |
| `a3_geom_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.57x [2.46x-2.69x] | 5.180 | 1.901 | 5 |
| `a3_wide_250x1000` | $250 \times 1000$ | 1000 | possible | SIMD faster | 1.85x [1.72x-2.00x] | 0.364 | 0.198 | 5 |
| `a3_tall_1000x250` | $1000 \times 250$ | 1000 | possible | no detectable effect | 1.35x [0.88x-2.07x] | 0.457 | 0.302 | 5 |
| `a3_unif_1000x1000` | $1000 \times 1000$ | 1000 | possible | SIMD faster | 1.69x [1.48x-1.92x] | 5.927 | 3.514 | 5 |
| `a3_unif_2000x2000` | $2000 \times 2000$ | 2000 | possible | SIMD faster | 1.51x [1.38x-1.66x] | 31.786 | 22.056 | 5 |
<!-- END GENERATED:ASSIGN_SIMD_TABLE -->

## 7. Production Binary Footprint and Linker Dead-Code Elimination

Standalone `CGO_ENABLED=0` binaries compiled across the four canonical `goblin/assign` and `goblin` build profiles (`bench/results/goblin_binary_size.json`), verifying that unreferenced `WithCertified`, `WithVIPRTrace`, `encoding/json`, and (in `goblin/assign`) `math/big` symbols are eliminated by the Go linker:

<!-- BEGIN GENERATED:BINARY_SIZE_TABLE -->
| Profile | Default Raw / Stripped (KiB) | `GOEXPERIMENT=simd` Raw / Stripped (KiB) | Stripped Delta vs. Default | `goblin` Text (KiB) | `math/big` Syms | `encoding/json` Syms | `VIPR` Syms | `Certif` Syms |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `assign` default (`LinearSum` + `SolveInto`) | 2822.8 / **1768.2** | 2858.1 / **1832.2** | baseline | 118.7 | `0` | `0` | `0` | `0` |
| `assign` certified (`+ assign.WithCertified(true)`) | 2942.9 / **1844.2** | 2980.7 / **1916.2** | +76.0 KiB (+4.3%) | 177.2 | `0` | `0` | `0` | `17` |
| `goblin` default (`Model.Solve`, `DefaultOptions`) | 5928.0 / **3784.2** | 5811.6 / **3804.2** | baseline | 1174.0 | `130` | `0` | `0` | `0` |
| `goblin` certified + VIPR (`+ WithCertified + WithVIPRTrace`) | 7488.3 / **4832.2** | 7333.8 / **4852.2** | +1048.0 KiB (+27.7%) | 1791.1 | `162` | `0` | `233` | `21` |
<!-- END GENERATED:BINARY_SIZE_TABLE -->

## 8. Combinatorial Group-Item Allocation (Automatic `Model.Solve` Dispatch vs. Pure Branch-and-Cut)

The 13-family combinatorial MAD corpus (`testdata/mad_corpus/manifest.json`; 131 randomized trials across the `pmad_base_g10_i2` base instance with exact Trial-0 optimum `24137`, 8 PMAD families across $G \in \{6, 10, 20\}$, $I \in \{4..12\}$, and $\lambda \in \{0.25, 1.0\}$, plus 4 random-weight controls) evaluates default `Model.Solve` (automatic algebraic MAD detection routed to `internal/mad`, alongside internal `StrategyDP` and `StrategyBruteForce` breakdowns when DFS states are at most `250,000`) against 250 ms-capped pure Branch-and-Cut (`WithCombinatorialSearch(false)` on `BackendGo`, in-process `BackendCBC`, and Python `PuLP + CBC` subprocess execution) with `1e-9` combinatorial parity and `[BestBound, Incumbent]` containment.

### 8.1 Aggregate Combinatorial MAD Summary

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Auto Trial (Med) Sum (ms) | DP Trial (Med) Sum (ms) | DFS Trial (Med) Sum (ms) | MILP Go Trial (Med) Sum (ms) [Opt] | In-Process CBC Trial (Med) Sum (ms) [Opt] | Python PuLP+CBC Trial (Med) Sum (ms) [Opt] | Equal-Family `MILP Go / Auto` [95% CI] | Equal-Family `CBC / Auto` [95% CI] | Equal-Family `Python / Auto` [95% CI] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| PMAD base (`G = 10, I = 2`) | 1 (11) | 0.406 (0.0338) | 0.106 (0.0093) | 0.991 (0.0892) | 910.5 (16.2) [8/11] | 722.6 (64.6) [11/11] | 1603.2 (181.0) [11/11] | **784.3x** | **1670.6x** | **3369.5x** |
| PMAD small & medium (`I <= 10`) | 6 (66) | 97.940 (8.859) | 95.706 (8.689) | 389.339 (35.111) [2/6] | 15642.6 (1500.7) [9/66] | 12729.5 (1163.9) [28/66] | 15965.0 (1452.6) [23/66] | **432.6x** [78.3x-2388.8x] | **311.8x** [82.9x-1172.6x] | **437.1x** [89.7x-2129.2x] |
| PMAD large (`I = 12`) | 2 (10) | 304.132 (60.851) | 302.880 (60.745) | skip (>250k) | 2501.9 (500.4) [0/10] | 2538.6 (507.5) [0/10] | 2760.9 (551.1) [0/10] | **8.8x** [0.1x-1017.5x] | **8.9x** [0.1x-918.1x] | **9.7x** [0.1x-714.8x] |
| Random-weight MAD controls (`I <= 12`) | 4 (44) | 4.964 (0.447) | 4.176 (0.380) | 292.993 (26.630) | 2205.2 (255.6) [39/44] | 3869.9 (370.5) [35/44] | 5037.3 (509.5) [34/44] | **123.7x** [23.3x-656.4x] | **613.1x** [294.0x-1278.4x] | **1207.3x** [536.2x-2718.2x] |
| **All 13 combinatorial MAD families** | 13 (131) | 407.442 (70.192) | 402.868 (69.824) | 683.323 (61.831) [7/13] | 21260.2 (2272.9) [56/131] | 19860.5 (2106.4) [74/131] | 25366.3 (2694.1) [68/131] | **169.3x** [54.4x-526.6x] | **252.9x** [86.1x-743.3x] | **389.3x** [114.1x-1328.2x] |
<!-- END GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->

### 8.2 Full 13-Family Combinatorial MAD Pipeline Comparison

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
| Problem ID | $G \times I \times T$ | $\lambda$ | Auto Strategy | Auto Med (ms) | DP Med (ms) | DFS Med (ms) | MILP Go 250 ms | In-Process CBC 250 ms | Python PuLP+CBC 250 ms | Trial 0 Obj | Parity |
| :--- | :---: | ---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `pmad_base_g10_i2` | $10 \times 2 \times 6$ | 1.00 | `DP` | 0.0338 | 0.0093 | 0.0892 | 16.16 (8/11 opt) | 64.60 (`Optimal`) | 181.00 (`Optimal`) | 24137.0 | `OK` |
| `pmad_g6_i6_lam025` | $6 \times 6 \times 6$ | 0.25 | `DP` | 0.111 | 0.0871 | 26.510 | 250.03 (5/11 opt) | 99.66 (`Optimal`) | 176.24 (`Optimal`) | 13259.5 | `OK` |
| `pmad_g6_i10_lam10` | $6 \times 10 \times 6$ | 1.00 | `DP` | 2.811 | 2.847 | skip (>250k) | 250.10 (`TimeLimit`) | 251.87 (1/11 opt) | 274.72 (`TimeLimit`) | 14018.0 | `OK` |
| `pmad_g6_i12_lam025` | $6 \times 12 \times 6$ | 0.25 | `DP` | 19.383 | 19.605 | skip (>250k) | 250.14 (`TimeLimit`) | 251.20 (`TimeLimit`) | 265.64 (`TimeLimit`) | 9787.0 | `OK` |
| `pmad_g10_i4_lam025` | $10 \times 4 \times 6$ | 0.25 | `DP` | 0.0622 | 0.0326 | 8.602 | 250.05 (4/11 opt) | 53.35 (`Optimal`) | 148.00 (`Optimal`) | 23954.0 | `OK` |
| `pmad_g10_i8_lam10` | $10 \times 8 \times 6$ | 1.00 | `DP` | 0.760 | 0.721 | skip (>250k) | 250.12 (`TimeLimit`) | 252.75 (3/11 opt) | 282.69 (`TimeLimit`) | 21928.0 | `OK` |
| `pmad_g10_i10_lam025` | $10 \times 10 \times 6$ | 0.25 | `DP` | 4.817 | 4.741 | skip (>250k) | 250.21 (`TimeLimit`) | 252.14 (1/11 opt) | 284.05 (1/11 opt) | 22570.0 | `OK` |
| `pmad_g20_i6_lam10` | $20 \times 6 \times 6$ | 1.00 | `DP` | 0.298 | 0.261 | skip (>250k) | 250.19 (`TimeLimit`) | 254.12 (1/11 opt) | 286.88 (`TimeLimit`) | 43530.0 | `OK` |
| `pmad_g20_i12_lam10` | $20 \times 12 \times 6$ | 1.00 | `DP` | 41.468 | 41.140 | skip (>250k) | 250.30 (`TimeLimit`) | 256.28 (`TimeLimit`) | 285.43 (`TimeLimit`) | 38256.0 | `OK` |
| `mad_comb_rand_g2_i4` | $2 \times 4 \times 6$ | 0.00 | `BruteForce` | 0.0146 | 0.0038 | 0.0022 | 0.52 (`Optimal`) | 10.67 (`Optimal`) | 34.38 (`Optimal`) | 4601.0 | `OK` |
| `mad_comb_rand_g2_i8` | $2 \times 8 \times 6$ | 0.00 | `BruteForce` | 0.0357 | 0.0313 | 0.0183 | 3.08 (`Optimal`) | 12.18 (`Optimal`) | 45.71 (`Optimal`) | 5975.0 | `OK` |
| `mad_comb_rand_g3_i9` | $3 \times 9 \times 6$ | 0.00 | `DP` | 0.0656 | 0.0435 | 0.249 | 17.19 (`Optimal`) | 96.70 (`Optimal`) | 165.84 (`Optimal`) | 7720.0 | `OK` |
| `mad_comb_rand_g4_i12` | $4 \times 12 \times 6$ | 0.00 | `DP` | 0.331 | 0.302 | 26.361 | 234.80 (6/11 opt) | 250.91 (2/11 opt) | 263.54 (1/11 opt) | 7905.0 | `OK` |
<!-- END GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
