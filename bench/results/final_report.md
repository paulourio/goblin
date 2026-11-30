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
- **Unified telemetry source**: fingerprint `0e875c786ecc80c1` (working tree on top of commit `a5544d22cf7b671797601a665cef5d38f53549bc`), Go toolchains default `go1.27.3-X:nodwarf5` and SIMD `go1.27.3-X:simd`, Linux kernel `6.18.64-gentoo-r1-x86_64`; the documentation gate rejects any telemetry file whose commit, fingerprint, toolchain SIMD mode, or kernel differs.
- **CPU affinity**: goblin `12`; Python + CBC `12`; Python + SciPy `12`.
- **Python MILP reference**: PuLP `4.2.0`, `CBC devel (git:c1c171ec)` (`cbc`, SHA-256 `0be2af228dd0056d`, `ratioGap=1e-6`, `allowableGap=1e-6`).
- **Python LSAP reference**: SciPy `1.18.1` (`scipy.optimize.linear_sum_assignment`, C++ `rectangular_lsap`), NumPy `2.5.4`.
- **CBC subprocess spawn floor**: 7.71 ms median on a 1-variable MILP and 7.65 ms median on a 1-variable LP (measured separately for provenance; summary tables report unadjusted wall times and paired ratios without floor subtraction).
- **goblin `WithCBC()` backend**: COIN-OR CBC/CLP `devel` (commit `c1c171ec`, vendored in `third_party/Cbc` and built with `-O3 -DNDEBUG`), linked in-process through `cgo` when built with `-tags cbc` (`gb.WithCBC()`). Both Python `PuLP + CBC` and in-process `BackendCBC` run the same `c1c171ec` solver stack at matching `1e-6` relative and absolute MIP gap tolerances; untouched default settings map `MaxCutPasses` to `passC = 30` on `BackendCBC`, neither backend caps nodes by default, and both honor explicit `WithMaxNodes` and `WithMaxCutPasses` overrides.
<!-- END GENERATED:PROVENANCE -->

## 2. Aggregate Workload Tier Summary

Tier 1 micro-models are dominated by Python subprocess spawn overhead, and the planted-gap MAD family is constructed so that root heuristics close the gap without branching; the bold row isolates solver-dominated Tier 2 and Tier 3 non-planted MILPs across paired trial instances.

<!-- BEGIN GENERATED:TIER_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `Py / Go` GeoMean [Clustered 95% CI] | Pooled Trial `Py / Go` | Equal-Family `Go / CBC` | `Go` Trial (Med) Sum (ms) | `CBC` Trial (Med) Sum (ms) | `Py` Trial (Med) Sum (ms) | Per-Instance `Py / Go` Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Canonical micro-models (`N <= 26`, spawn-dominated) | 10 (110) | **439.67x** [195.08x-990.94x] | 439.67x | 0.05x | 8.7 (0.7) | 151.1 (14.3) | 1220.6 (114.1) | 644.94x [42.52x-3142.72x] |
| Tier 2: Target p90 MILPs (`30 <= N <= 84`) | 13 (143) | **20.63x** [12.25x-34.74x] | 20.63x | 0.18x | 552.3 (35.9) | 1759.5 (157.5) | 4546.3 (437.4) | 25.94x [1.45x-167.74x] |
| Tier 3: Large tail MILPs (`145 <= N <= 4036`) | 8 (40) | **9.60x** [4.62x-19.98x] | 9.60x | 0.27x | 894.8 (167.1) | 2556.6 (516.3) | 6374.3 (1098.7) | 9.55x [1.02x-58.86x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **12.86x** [7.48x-22.10x] | 14.27x | 0.22x | 1120.7 (155.7) | 2965.9 (385.0) | 7007.0 (1012.1) | 12.84x [1.43x-167.74x] |
| Tier 3 non-MAD MILPs | 4 (20) | **7.30x** [1.30x-41.06x] | 7.30x | 0.30x | 577.3 (120.7) | 1264.3 (232.4) | 2862.5 (611.0) | 5.31x [1.43x-58.86x] |
| Planted-gap MAD family (zero root LP gap by design) | 8 (64) | **27.97x** [11.85x-66.01x] | 37.66x | 0.18x | 327.3 (47.3) | 1362.6 (290.0) | 4036.6 (535.3) | 38.25x [1.02x-188.63x] |
| Random-weight MAD (negative controls) | 3 (33) | **16.75x** [0.78x-360.84x] | 16.75x | 0.18x | 322.7 (21.6) | 1006.7 (100.9) | 2322.3 (253.4) | 16.18x [1.45x-118.10x] |
| All non-planted families (Tiers 1-3) | 23 (229) | **53.79x** [21.91x-132.07x] | 66.31x | 0.12x | 1128.5 (156.4) | 3104.6 (398.1) | 8104.5 (1114.9) | 51.24x [1.43x-3142.72x] |
| All 31 synthetic corpus families | 31 (293) | **45.43x** [22.89x-90.20x] | 58.61x | 0.13x | 1455.8 (203.7) | 4467.1 (688.1) | 12141.1 (1650.2) | 42.52x [1.02x-3142.72x] |
<!-- END GENERATED:TIER_SUMMARY_TABLE -->

### 2.1 Pure-Go vs. In-Process C++ CBC Aggregate Summary

Comparing `BackendGo` directly against in-process `BackendCBC` removes Python MPS formatting and subprocess spawn overhead across the same five workload subsets:

<!-- BEGIN GENERATED:CBC_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `BackendCBC / BackendGo` Total [Clustered 95% CI] | Equal-Family `BackendCBC / BackendGo` Solve [Clustered 95% CI] | `BackendGo` Trial (Med) Sum (ms) | `BackendCBC` Trial (Med) Sum (ms) | Per-Instance `CBC / Go` Total Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Micro-models (`N <= 26`) | 10 (110) | **21.30x** [8.59x-52.85x] | **41.15x** [13.13x-129.01x] | 8.7 (0.7) | 151.1 (14.3) | 17.51x [2.25x-151.80x] |
| Tier 2: Medium MILPs (`30 <= N <= 84`) | 13 (143) | **5.56x** [4.07x-7.58x] | **6.17x** [4.31x-8.84x] | 552.3 (35.9) | 1759.5 (157.5) | 5.75x [0.60x-44.98x] |
| Tier 3: Large MILPs (`145 <= N <= 4036`) | 8 (40) | **3.65x** [2.12x-6.28x] | **4.05x** [2.24x-7.31x] | 894.8 (167.1) | 2556.6 (516.3) | 3.66x [0.37x-12.45x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **4.65x** [3.17x-6.83x] | **4.86x** [3.21x-7.35x] | 1120.7 (155.7) | 2965.9 (385.0) | 5.27x [0.60x-44.98x] |
| All 31 synthetic families | 31 (293) | **7.69x** [5.12x-11.55x] | **10.21x** [6.07x-17.17x] | 1455.8 (203.7) | 4467.1 (688.1) | 6.89x [0.37x-151.80x] |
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
| `t1_std_lp` | 3 | 3 | **665.3x** [341.9x-948.1x] | 0.01 | 7.65 | 0.01 | 7.58 | 0.006 | 0.073 | `OK` |
| `t1_std_lp_max` | 3 | 3 | **754.7x** [633.6x-1101.5x] | 0.01 | 7.68 | 0.00 | 7.61 | 0.006 | 0.072 | `OK` |
| `t1_std_mip` | 3 | 3 | **755.6x** [513.1x-1102.1x] | 0.01 | 8.94 | 0.01 | 8.86 | 0.006 | 0.074 | `OK` |
| `t1_mip_float_obj` | 3 | 3 | **1065.3x** [780.3x-1230.7x] | 0.01 | 8.74 | 0.00 | 8.66 | 0.004 | 0.075 | `OK` |
| `t1_whiskas` | 6 | 5 | **661.0x** [486.0x-823.8x] | 0.01 | 7.64 | 0.01 | 7.53 | 0.006 | 0.101 | `OK` |
| `t1_furniture` | 2 | 3 | **338.5x** [96.0x-1300.7x] | 0.02 | 9.15 | 0.02 | 9.09 | 0.003 | 0.070 | `OK` |
| `t1_knapsack_12` | 12 | 3 | **113.4x** [55.6x-350.9x] | 0.11 | 10.58 | 0.10 | 10.47 | 0.008 | 0.108 | `OK` |
| `t1_infeasible_mip` | 2 | 1 | **2693.7x** [1618.8x-3142.7x] | 0.00 | 7.51 | 0.00 | 7.45 | 0.002 | 0.064 | `OK` |
| `t1_mad_g2_i4` | 26 | 34 | **142.2x** [69.5x-188.6x] | 0.07 | 11.27 | 0.04 | 11.03 | 0.026 | 0.241 | `OK` |
| `t1_mad_rand_g2_i4` | 26 | 34 | **68.7x** [42.5x-118.1x] | 0.49 | 34.91 | 0.46 | 34.67 | 0.027 | 0.248 | `OK` |
| `t2_mkp_30` | 30 | 6 | **10.2x** [5.2x-15.7x] | 2.42 | 28.91 | 2.40 | 28.73 | 0.023 | 0.184 | `OK` |
| `t2_mkp_50` | 50 | 8 | **5.2x** [2.6x-29.3x] | 5.21 | 17.98 | 5.17 | 17.69 | 0.033 | 0.271 | `OK` |
| `t2_cflp_36` | 36 | 11 | **57.6x** [24.0x-167.7x] | 0.18 | 10.74 | 0.16 | 10.55 | 0.020 | 0.189 | `OK` |
| `t2_cflp_49` | 49 | 13 | **32.3x** [10.8x-93.1x] | 0.42 | 11.62 | 0.38 | 11.40 | 0.026 | 0.223 | `OK` |
| `t2_gap_45` | 45 | 13 | **20.5x** [4.5x-70.4x] | 0.91 | 15.67 | 0.88 | 15.44 | 0.022 | 0.216 | `OK` |
| `t2_lotsizing_48` | 48 | 32 | **11.9x** [5.1x-32.1x] | 3.55 | 70.28 | 3.52 | 70.03 | 0.030 | 0.249 | `OK` |
| `t2_binpack_44` | 44 | 14 | **14.0x** [5.8x-26.0x] | 1.05 | 14.89 | 1.03 | 14.67 | 0.024 | 0.212 | `OK` |
| `t2_setcover_50` | 50 | 20 | **52.1x** [6.7x-153.1x] | 0.22 | 12.54 | 0.17 | 12.21 | 0.037 | 0.322 | `OK` |
| `t2_mad_g2_i8` | 34 | 38 | **65.0x** [55.8x-76.5x] | 0.17 | 11.26 | 0.13 | 10.95 | 0.036 | 0.311 | `OK` |
| `t2_mad_g3_i9` | 54 | 54 | **44.5x** [36.7x-53.7x] | 0.26 | 11.77 | 0.16 | 11.31 | 0.089 | 0.446 | `OK` |
| `t2_mad_g4_i12` | 84 | 72 | **35.6x** [33.4x-38.3x] | 0.38 | 13.21 | 0.30 | 12.56 | 0.078 | 0.644 | `OK` |
| `t2_mad_rand_g2_i8` | 34 | 38 | **9.9x** [3.8x-26.6x] | 3.44 | 49.53 | 3.29 | 49.23 | 0.042 | 0.314 | `OK` |
| `t2_mad_rand_g3_i9` | 54 | 54 | **6.9x** [1.4x-29.5x] | 17.68 | 168.96 | 17.61 | 168.53 | 0.065 | 0.447 | `OK` |
| `t3_mkp_200` | 200 | 8 | **4.3x** [3.2x-5.6x] | 24.31 | 117.13 | 24.23 | 116.52 | 0.083 | 0.623 | `OK` |
| `t3_cflp_300` | 300 | 34 | **30.7x** [7.7x-58.9x] | 6.52 | 252.02 | 6.41 | 251.09 | 0.113 | 0.936 | `OK` |
| `t3_lotsizing_504` | 504 | 336 | **2.5x** [1.4x-4.4x] | 81.68 | 160.06 | 81.46 | 158.21 | 0.275 | 1.867 | `OK` |
| `t3_sched_1000` | 1000 | 100 | **8.6x** [3.9x-14.9x] | 8.14 | 81.78 | 7.81 | 78.71 | 0.326 | 2.825 | `OK` |
| `t3_mad_g5_i20` | 145 | 95 | **25.1x** [14.6x-32.4x] | 0.83 | 19.34 | 0.51 | 18.24 | 0.171 | 1.053 | `OK` |
| `t3_mad_g6_i30` | 234 | 120 | **17.3x** [9.5x-24.8x] | 1.08 | 20.03 | 0.83 | 18.20 | 0.245 | 1.789 | `OK` |
| `t3_mad_g10_i100` | 1090 | 250 | **5.8x** [1.0x-14.9x] | 8.76 | 63.57 | 7.74 | 55.66 | 1.059 | 8.327 | `OK` |
| `t3_mad_g4_i1000` | 4036 | 1060 | **10.2x** [4.4x-24.8x] | 35.77 | 384.80 | 30.95 | 349.36 | 4.743 | 35.959 | `OK` |
<!-- END GENERATED:FULL_PIPELINE_TABLE -->

## 4. Scalar vs. `GOEXPERIMENT=simd` Build

Ratios are geometric means of per-trial `scalar / SIMD` solve times over the same instances, with 95% t-intervals on the log ratios. "Reachable" is a necessary condition only: the AVX2 `Dot64`/`Axpy64`/`Scale64` paths need a slice of length at least 32, which requires `n + m >= 32`.

<!-- BEGIN GENERATED:SIMD_SUMMARY -->
- **Negative controls** (`n + m < 32`, no AVX2 kernel can run): 1 of 8 have a 95% interval excluding 1. Observed shifts on these micro-models reflect binary code layout and run-to-run variance under `GOEXPERIMENT=simd`, not vector execution.
- **Instances where AVX2 can run**: 2 faster, 4 slower, 17 with no detectable effect, out of 23.
<!-- END GENERATED:SIMD_SUMMARY -->

<!-- BEGIN GENERATED:SIMD_EFFECT_TABLE -->
| Problem ID | `n + m` | AVX2 `Dot64`/`Axpy64` reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `t1_std_lp` | 6 | no (control) | identical source | 1.10x [0.94x-1.28x] | 0.005 | 0.004 | 11 |
| `t1_std_lp_max` | 6 | no (control) | identical source | 0.95x [0.90x-1.01x] | 0.004 | 0.004 | 11 |
| `t1_std_mip` | 6 | no (control) | identical source | 0.99x [0.93x-1.04x] | 0.005 | 0.006 | 11 |
| `t1_mip_float_obj` | 6 | no (control) | identical source | 1.05x [0.94x-1.19x] | 0.004 | 0.004 | 11 |
| `t1_whiskas` | 11 | no (control) | identical source | 1.00x [0.99x-1.02x] | 0.005 | 0.006 | 11 |
| `t1_furniture` | 5 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.96x [0.94x-0.98x] | 0.016 | 0.016 | 11 |
| `t1_knapsack_12` | 15 | no (control) | identical source | 0.99x [0.97x-1.02x] | 0.104 | 0.108 | 11 |
| `t1_infeasible_mip` | 3 | no (control) | identical source | 0.98x [0.88x-1.10x] | 0.000 | 0.000 | 11 |
| `t1_mad_g2_i4` | 60 | possible | SIMD slower | 0.93x [0.90x-0.95x] | 0.045 | 0.049 | 11 |
| `t1_mad_rand_g2_i4` | 60 | possible | SIMD slower | 0.88x [0.85x-0.90x] | 0.460 | 0.516 | 11 |
| `t2_mkp_30` | 36 | possible | no detectable effect | 1.01x [0.96x-1.07x] | 2.401 | 2.535 | 11 |
| `t2_mkp_50` | 58 | possible | no detectable effect | 1.01x [0.99x-1.04x] | 5.171 | 5.282 | 11 |
| `t2_cflp_36` | 47 | possible | no detectable effect | 1.02x [0.97x-1.07x] | 0.159 | 0.161 | 11 |
| `t2_cflp_49` | 62 | possible | no detectable effect | 1.00x [0.76x-1.32x] | 0.378 | 0.362 | 11 |
| `t2_gap_45` | 58 | possible | no detectable effect | 1.02x [1.00x-1.04x] | 0.885 | 0.873 | 11 |
| `t2_lotsizing_48` | 80 | possible | no detectable effect | 1.01x [0.97x-1.07x] | 3.523 | 3.581 | 11 |
| `t2_binpack_44` | 58 | possible | no detectable effect | 1.00x [0.99x-1.02x] | 1.031 | 1.021 | 11 |
| `t2_setcover_50` | 70 | possible | no detectable effect | 0.98x [0.87x-1.10x] | 0.170 | 0.157 | 11 |
| `t2_mad_g2_i8` | 72 | possible | SIMD slower | 0.84x [0.76x-0.94x] | 0.134 | 0.163 | 11 |
| `t2_mad_g3_i9` | 108 | possible | SIMD faster | 1.23x [1.19x-1.27x] | 0.159 | 0.121 | 11 |
| `t2_mad_g4_i12` | 156 | possible | SIMD slower | 0.88x [0.84x-0.93x] | 0.299 | 0.337 | 11 |
| `t2_mad_rand_g2_i8` | 72 | possible | no detectable effect | 0.99x [0.94x-1.05x] | 3.289 | 3.030 | 11 |
| `t2_mad_rand_g3_i9` | 108 | possible | no detectable effect | 1.01x [0.99x-1.03x] | 17.612 | 17.235 | 11 |
| `t3_mkp_200` | 208 | possible | no detectable effect | 1.05x [0.99x-1.10x] | 24.234 | 21.956 | 5 |
| `t3_cflp_300` | 334 | possible | no detectable effect | 1.05x [0.92x-1.19x] | 6.413 | 6.369 | 5 |
| `t3_lotsizing_504` | 840 | possible | no detectable effect | 0.99x [0.97x-1.02x] | 81.462 | 79.849 | 5 |
| `t3_sched_1000` | 1100 | possible | no detectable effect | 1.01x [0.94x-1.09x] | 7.813 | 7.635 | 5 |
| `t3_mad_g5_i20` | 240 | possible | no detectable effect | 1.10x [0.93x-1.29x] | 0.508 | 0.483 | 5 |
| `t3_mad_g6_i30` | 354 | possible | no detectable effect | 1.03x [0.93x-1.13x] | 0.832 | 0.822 | 5 |
| `t3_mad_g10_i100` | 1340 | possible | no detectable effect | 1.00x [0.96x-1.04x] | 7.742 | 7.746 | 5 |
| `t3_mad_g4_i1000` | 5096 | possible | SIMD faster | 1.09x [1.03x-1.16x] | 30.953 | 27.339 | 5 |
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
| `t1_std_lp` | **0.01** (1 / 0) | 0.00 (1 / 0) | 0.00 (1) | 0.00 (1) | 0.002 | 54.00 | 54.00 |
| `t1_std_lp_max` | **0.00** (1 / 0) | 0.00 (1 / 0) | 0.00 (1) | 0.00 (1) | 0.002 | 80.00 | 80.00 |
| `t1_std_mip` | **0.01** (1 / 0) | 0.00 (1 / 0) | 0.00 (1) | 0.01 (3) | 0.002 | 64.00 | 58.00 |
| `t1_mip_float_obj` | **0.00** (1 / 0) | 0.00 (1 / 0) | 0.00 (1) | 0.01 (3) | 0.002 | 64.95 | 58.90 |
| `t1_whiskas` | **0.01** (1 / 0) | 0.00 (1 / 0) | 0.00 (1) | 0.00 (1) | 0.004 | 0.52 | 0.52 |
| `t1_furniture` | **0.02** (1 / 0) | 0.01 (1 / 0) | 0.02 (1) | 0.02 (1) | 0.003 | 1075.00 | 1075.00 |
| `t1_knapsack_12` | **0.10** (1 / 8) | 0.12 (2 / 8) | 0.17 (18) | 0.25 (35) | 0.008 | 513.24 | 578.65 |
| `t1_infeasible_mip` | **0.00** (0 / 0) | 0.00 (0 / 0) | 0.00 (0) | 0.00 (0) | 0.001 | 0.00 | 1.50 |
| `t1_mad_g2_i4` | **0.04** (1 / 0) | 0.04 (1 / 0) | 0.05 (1) | 0.66 (4) | 0.088 | 2400.00 | 2400.00 |
| `t1_mad_rand_g2_i4` | **0.46** (2 / 0) | 0.61 (12 / 0) | 0.57 (12) | 0.80 (109) | 0.107 | 4601.00 | 4257.00 |
| `t2_mkp_30` | **2.40** (5 / 9) | 3.44 (40 / 9) | 1.25 (51) | 1.12 (61) | 0.030 | 1917.24 | 1966.92 |
| `t2_mkp_50` | **5.17** (1 / 4) | 15.23 (2 / 4) | 5.92 (118) | 5.62 (111) | 0.047 | 2620.01 | 2648.37 |
| `t2_cflp_36` | **0.16** (1 / 2) | 0.25 (3 / 2) | 0.20 (7) | 0.19 (7) | 0.027 | 801.17 | 781.97 |
| `t2_cflp_49` | **0.38** (1 / 10) | 0.64 (4 / 10) | 0.33 (9) | 0.30 (9) | 0.036 | 909.02 | 827.30 |
| `t2_gap_45` | **0.88** (1 / 9) | 0.50 (1 / 9) | 2.00 (41) | 2.13 (60) | 0.029 | 195.18 | 178.04 |
| `t2_lotsizing_48` | **3.52** (2 / 37) | 7.32 (25 / 37) | 3.41 (162) | 3.68 (199) | 0.062 | 2245.81 | 2052.34 |
| `t2_binpack_44` | **1.03** (2 / 6) | 1.62 (5 / 6) | 9.30 (772) | 29.87 (1941) | 0.029 | 30.32 | 29.30 |
| `t2_setcover_50` | **0.17** (1 / 6) | 0.36 (2 / 6) | 0.68 (6) | 0.66 (6) | 0.032 | 58.10 | 56.84 |
| `t2_mad_g2_i8` | **0.13** (1 / 0) | 0.93 (8 / 0) | 0.77 (8) | 0.77 (9) | 0.110 | 2400.00 | 2400.00 |
| `t2_mad_g3_i9` | **0.16** (1 / 0) | 0.13 (2 / 0) | 0.13 (2) | 2.82 (13) | 0.263 | 4800.00 | 4800.00 |
| `t2_mad_g4_i12` | **0.30** (1 / 0) | 3.40 (22 / 0) | 3.19 (22) | 5.49 (23) | 0.365 | 8000.00 | 8000.00 |
| `t2_mad_rand_g2_i8` | **3.29** (43 / 0) | 3.82 (112 / 0) | 3.07 (112) | 3.85 (45) | 0.156 | 5975.00 | 5894.00 |
| `t2_mad_rand_g3_i9` | **17.61** (196 / 0) | 33.07 (188 / 0) | 32.99 (188) | 87.40 (682) | 0.286 | 7720.00 | 6060.00 |
| `t3_mkp_200` | **24.23** (250 / 14) | 111.24 (1135 / 16) | 229.90 (5000, `NodeLimit`) | 212.98 (5000, `NodeLimit`) | 0.133 | 12906.80 | 12955.46 |
| `t3_cflp_300` | **6.41** (1 / 28) | 19.31 (54 / 34) | 9.28 (116) | 9.36 (118) | 0.185 | 2187.30 | 2081.53 |
| `t3_lotsizing_504` | **81.46** (2 / 206) | 121.64 (376 / 206) | 250.09 (2760, `TimeLimit`) | 250.11 (2870, `TimeLimit`) | 0.771 | 13120.44 | 10518.99 |
| `t3_sched_1000` | **7.81** (31 / 55) | 28.29 (87 / 53) | 250.06 (1685, `TimeLimit`) | 250.02 (1694, `TimeLimit`) | 0.248 | 46818.28 | 46971.09 |
| `t3_mad_g5_i20` | **0.51** (1 / 0) | 3.23 (17 / 0) | 2.83 (17) | 0.52 (1) | 0.689 | 12000.00 | 12000.00 |
| `t3_mad_g6_i30` | **0.83** (1 / 0) | 9.56 (58 / 0) | 8.49 (58) | 14.26 (74) | 1.586 | 16800.00 | 16800.00 |
| `t3_mad_g10_i100` | **7.74** (2 / 0) | 22.40 (25 / 0) | 20.06 (25) | 250.44 (153, `TimeLimit`) | 2.658 | 88000.00 | 88000.00 |
| `t3_mad_g4_i1000` | **30.95** (1 / 0) | 33.11 (2 / 0) | 33.08 (2) | 250.02 (9, `TimeLimit`) | 57.588 | 208000.00 | 208000.00 |
<!-- END GENERATED:FULL_CHECKPOINT_TABLE -->

## 6. Linear Sum Assignment (`goblin/assign` vs. `scipy.optimize.linear_sum_assignment`)

The 22-family synthetic Linear Sum Assignment corpus (`testdata/assign_corpus/manifest.json`; 11 randomized trials per family for Tiers 1-2 and 5 for Tier 3, 200 instances in total) compares pure-Go `assign.LinearSumFlat` against SciPy's C++ `rectangular_lsap` extension in warm state on bit-identical `float64` cost matrices, timing `linear_sum_assignment` without post-solve NumPy array gather overhead.

### 6.1 Aggregate LSAP Tier Summary

<!-- BEGIN GENERATED:ASSIGN_TIER_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `SciPy Solve / goblin` GeoMean [Clustered 95% CI] | Pooled Trial `SciPy Solve / goblin` | Equal-Family `SciPy Total / goblin` | `goblin` Solve Trial (Med) Sum (ms) | SciPy Solve Trial (Med) Sum (ms) | Per-Instance `SciPy Solve / goblin` Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Micro/Small (`N <= 32`) | 6 (66) | **1.52x** [1.22x-1.89x] | 1.52x | 4.89x | 0.211 (0.0188) | 0.315 (0.0289) | 1.54x [0.72x-2.78x] |
| Tier 2: Medium / Target p90 (`64 <= N <= 256`) | 9 (99) | **2.95x** [1.91x-4.56x] | 2.95x | 2.94x | 9.502 (0.802) | 33.141 (2.996) | 2.53x [1.14x-16.74x] |
| Tier 3: Large Tail (`500 <= N <= 2000`) | 7 (35) | **2.77x** [1.83x-4.22x] | 2.77x | 3.71x | 247.919 (47.792) | 970.241 (195.679) | 2.44x [1.51x-5.86x] |
| Square families ($m = n$) | 16 (146) | **2.71x** [2.03x-3.63x] | 2.66x | 3.87x | 252.781 (47.741) | 992.770 (196.725) | 2.21x [1.05x-16.74x] |
| Rectangular families ($m \neq n$, wide and tall) | 6 (54) | **1.77x** [1.27x-2.47x] | 1.66x | 3.08x | 4.852 (0.872) | 10.927 (1.978) | 1.93x [0.72x-2.66x] |
| Degenerate / structured (ties, rank-1, geometric, sparse) | 7 (65) | **2.24x** [1.18x-4.24x] | 2.37x | 2.89x | 37.063 (6.624) | 65.352 (10.999) | 1.78x [1.05x-16.74x] |
| **All 22 synthetic LSAP families** | 22 (200) | **2.41x** [1.91x-3.05x] | 2.34x | 3.64x | 257.632 (48.612) | 1003.696 (198.703) | 2.09x [0.72x-16.74x] |
<!-- END GENERATED:ASSIGN_TIER_SUMMARY_TABLE -->

### 6.2 Full 22-Family LSAP Pipeline Comparison

<!-- BEGIN GENERATED:ASSIGN_PIPELINE_TABLE -->
| Problem ID | Shape ($m \times n$) | Family | Paired `SciPy Solve / goblin` | GoSolve Med (ms) | SciPySolve Med (ms) | GoTotal Med (ms) | SciPyTotal Med (ms) | Go Solve Mean $\pm$ SD (ms) | SciPy Solve Mean $\pm$ SD (ms) | Trial 0 Obj | Parity |
| :--- | :---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `a1_canon_4x4` | $4 \times 4$ | `canonical` | **1.98x** | 0.0005 | 0.0009 | 0.0005 | 0.0117 | $0.0005 \pm 0.0001$ | $0.0010 \pm 0.0002$ | 275.00 | `OK` |
| `a1_unif_10x10` | $10 \times 10$ | `uniform` | **1.52x** | 0.0016 | 0.0023 | 0.0018 | 0.0102 | $0.0016 \pm 0.0004$ | $0.0023 \pm 0.0004$ | 18107.93 | `OK` |
| `a1_ties_20x20` | $20 \times 20$ | `integer_ties` | **1.68x** | 0.0035 | 0.0061 | 0.0044 | 0.0151 | $0.0036 \pm 0.0010$ | $0.0060 \pm 0.0016$ | 4.00 | `OK` |
| `a1_wide_16x32` | $16 \times 32$ | `wide` | **1.19x** | 0.0035 | 0.0039 | 0.0045 | 0.0140 | $0.0033 \pm 0.0006$ | $0.0039 \pm 0.0008$ | 5044.66 | `OK` |
| `a1_tall_32x16` | $32 \times 16$ | `tall` | **1.19x** | 0.0035 | 0.0044 | 0.0052 | 0.0149 | $0.0039 \pm 0.0012$ | $0.0045 \pm 0.0008$ | 2840.65 | `OK` |
| `a1_sparse_24x24` | $24 \times 24$ | `sparse` | **1.72x** | 0.0062 | 0.0113 | 0.0102 | 0.0342 | $0.0064 \pm 0.0018$ | $0.0109 \pm 0.0021$ | 2261.00 | `OK` |
| `a2_unif_64x64` | $64 \times 64$ | `uniform` | **2.62x** | 0.0281 | 0.0706 | 0.0348 | 0.0975 | $0.0278 \pm 0.0093$ | $0.0700 \pm 0.0099$ | 16825.55 | `OK` |
| `a2_unif_100x100` | $100 \times 100$ | `uniform` | **3.23x** | 0.0546 | 0.180 | 0.0742 | 0.235 | $0.0569 \pm 0.0124$ | $0.182 \pm 0.0278$ | 15794.03 | `OK` |
| `a2_ties_100x100` | $100 \times 100$ | `integer_ties` | **2.10x** | 0.0476 | 0.0961 | 0.0756 | 0.147 | $0.0469 \pm 0.0036$ | $0.0993 \pm 0.0150$ | 1.00 | `OK` |
| `a2_geom_100x100` | $100 \times 100$ | `geometric` | **1.60x** | 0.140 | 0.222 | 0.163 | 0.264 | $0.153 \pm 0.0470$ | $0.240 \pm 0.0445$ | 610058.93 | `OK` |
| `a2_rank1_100x100` | $100 \times 100$ | `rank1` | **10.56x** | 0.0594 | 0.698 | 0.0769 | 0.777 | $0.0931 \pm 0.128$ | $0.696 \pm 0.0192$ | 20173201.47 | `OK` |
| `a2_wide_80x200` | $80 \times 200$ | `wide` | **1.98x** | 0.0353 | 0.0688 | 0.0642 | 0.145 | $0.0369 \pm 0.0091$ | $0.0718 \pm 0.0073$ | 3410.92 | `OK` |
| `a2_tall_200x80` | $200 \times 80$ | `tall` | **2.01x** | 0.0392 | 0.0802 | 0.0664 | 0.155 | $0.0413 \pm 0.0085$ | $0.0818 \pm 0.0070$ | 4329.48 | `OK` |
| `a2_max_128x128` | $128 \times 128$ | `maximize` | **3.61x** | 0.0810 | 0.285 | 0.104 | 0.362 | $0.0808 \pm 0.0088$ | $0.292 \pm 0.0332$ | 1233885.41 | `OK` |
| `a2_unif_256x256` | $256 \times 256$ | `uniform` | **3.93x** | 0.317 | 1.296 | 0.435 | 1.703 | $0.327 \pm 0.0429$ | $1.279 \pm 0.126$ | 14858.73 | `OK` |
| `a3_unif_500x500` | $500 \times 500$ | `uniform` | **4.06x** | 1.319 | 5.271 | 1.708 | 8.209 | $1.331 \pm 0.183$ | $5.382 \pm 0.393$ | 16720.22 | `OK` |
| `a3_ties_500x500` | $500 \times 500$ | `integer_ties` | **1.73x** | 0.878 | 1.519 | 1.488 | 4.636 | $0.869 \pm 0.0316$ | $1.502 \pm 0.0620$ | 0.00 | `OK` |
| `a3_geom_500x500` | $500 \times 500$ | `geometric` | **1.59x** | 5.490 | 8.447 | 5.714 | 9.456 | $5.877 \pm 1.994$ | $9.253 \pm 2.727$ | 1396753.69 | `OK` |
| `a3_wide_250x1000` | $250 \times 1000$ | `wide` | **2.39x** | 0.356 | 0.817 | 0.792 | 3.986 | $0.351 \pm 0.0221$ | $0.839 \pm 0.0621$ | 2515.07 | `OK` |
| `a3_tall_1000x250` | $1000 \times 250$ | `tall` | **2.30x** | 0.434 | 1.004 | 0.811 | 4.267 | $0.431 \pm 0.0361$ | $0.990 \pm 0.0381$ | 2394.37 | `OK` |
| `a3_unif_1000x1000` | $1000 \times 1000$ | `uniform` | **4.83x** | 5.967 | 28.887 | 7.683 | 39.388 | $6.033 \pm 0.351$ | $29.200 \pm 2.318$ | 16203.23 | `OK` |
| `a3_unif_2000x2000` | $2000 \times 2000$ | `uniform` | **4.26x** | 33.348 | 149.734 | 43.690 | 196.303 | $34.691 \pm 4.967$ | $146.882 \pm 9.727$ | 16450.52 | `OK` |
<!-- END GENERATED:ASSIGN_PIPELINE_TABLE -->

### 6.3 LSAP Scalar vs. `GOEXPERIMENT=simd` (`AllAbsLE64`, `MinReducedSkip64`, `InitReducedRow64`, and `Min2ReducedRow64`)

<!-- BEGIN GENERATED:ASSIGN_SIMD_SUMMARY -->
- **Negative controls** (`max(rows, cols) < 32` with no `>= 8x8` tall transpose and either fused square `Minimize` non-sparse path or `rows * cols < 32`, so no AVX2 kernel runs): 0 of 3 have a 95% interval excluding 1.
- **Instances where AVX2 kernels run** (`max(rows, cols) >= 32`, tall `rows > cols` with `>= 8x8`, or fallback `AllAbsLE64`/`ValidateAndNegate64` at `rows * cols >= 32`): 17 faster, 1 slower, 1 with no detectable effect, out of 19.
<!-- END GENERATED:ASSIGN_SIMD_SUMMARY -->

<!-- BEGIN GENERATED:ASSIGN_SIMD_TABLE -->
| Problem ID | Shape ($m \times n$) | `max(m, n)` | AVX2 kernels reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | :---: | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `a1_canon_4x4` | $4 \times 4$ | 4 | no (control) | identical source | 0.96x [0.88x-1.04x] | 0.0005 | 0.0005 | 11 |
| `a1_unif_10x10` | $10 \times 10$ | 10 | no (control) | identical source | 1.00x [0.98x-1.02x] | 0.0016 | 0.0016 | 11 |
| `a1_ties_20x20` | $20 \times 20$ | 20 | no (control) | identical source | 1.01x [0.92x-1.11x] | 0.0035 | 0.0037 | 11 |
| `a1_wide_16x32` | $16 \times 32$ | 32 | possible | SIMD faster | 1.09x [1.05x-1.13x] | 0.0035 | 0.0033 | 11 |
| `a1_tall_32x16` | $32 \times 16$ | 32 | possible | SIMD faster | 1.13x [1.10x-1.16x] | 0.0035 | 0.0032 | 11 |
| `a1_sparse_24x24` | $24 \times 24$ | 24 | possible | SIMD slower | 0.94x [0.90x-0.99x] | 0.0062 | 0.0064 | 11 |
| `a2_unif_64x64` | $64 \times 64$ | 64 | possible | SIMD faster | 1.29x [1.21x-1.38x] | 0.0281 | 0.0227 | 11 |
| `a2_unif_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.37x [1.27x-1.48x] | 0.0546 | 0.0428 | 11 |
| `a2_ties_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.51x [1.19x-1.92x] | 0.0476 | 0.0305 | 11 |
| `a2_geom_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.69x [1.55x-1.85x] | 0.140 | 0.0886 | 11 |
| `a2_rank1_100x100` | $100 \times 100$ | 100 | possible | no detectable effect | 1.40x [0.93x-2.10x] | 0.0594 | 0.0495 | 11 |
| `a2_wide_80x200` | $80 \times 200$ | 200 | possible | SIMD faster | 1.19x [1.02x-1.39x] | 0.0353 | 0.0284 | 11 |
| `a2_tall_200x80` | $200 \times 80$ | 200 | possible | SIMD faster | 1.26x [1.05x-1.50x] | 0.0392 | 0.0315 | 11 |
| `a2_max_128x128` | $128 \times 128$ | 128 | possible | SIMD faster | 1.32x [1.22x-1.44x] | 0.0810 | 0.0582 | 11 |
| `a2_unif_256x256` | $256 \times 256$ | 256 | possible | SIMD faster | 1.39x [1.08x-1.78x] | 0.317 | 0.198 | 11 |
| `a3_unif_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 1.71x [1.64x-1.77x] | 1.319 | 0.795 | 5 |
| `a3_ties_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.30x [2.14x-2.47x] | 0.878 | 0.377 | 5 |
| `a3_geom_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.56x [2.41x-2.71x] | 5.490 | 2.063 | 5 |
| `a3_wide_250x1000` | $250 \times 1000$ | 1000 | possible | SIMD faster | 1.84x [1.49x-2.29x] | 0.356 | 0.203 | 5 |
| `a3_tall_1000x250` | $1000 \times 250$ | 1000 | possible | SIMD faster | 1.55x [1.24x-1.92x] | 0.434 | 0.264 | 5 |
| `a3_unif_1000x1000` | $1000 \times 1000$ | 1000 | possible | SIMD faster | 1.71x [1.58x-1.84x] | 5.967 | 3.744 | 5 |
| `a3_unif_2000x2000` | $2000 \times 2000$ | 2000 | possible | SIMD faster | 1.47x [1.40x-1.54x] | 33.348 | 23.263 | 5 |
<!-- END GENERATED:ASSIGN_SIMD_TABLE -->

## 7. Production Binary Footprint and Linker Dead-Code Elimination

Standalone `CGO_ENABLED=0` binaries compiled across the four canonical `goblin/assign` and `goblin` build profiles (`bench/results/goblin_binary_size.json`), verifying that unreferenced `WithCertified`, `WithVIPRTrace`, `encoding/json`, and (in `goblin/assign`) `math/big` symbols are eliminated by the Go linker:

<!-- BEGIN GENERATED:BINARY_SIZE_TABLE -->
| Profile | Default Raw / Stripped (KiB) | `GOEXPERIMENT=simd` Raw / Stripped (KiB) | Stripped Delta vs. Default | `goblin` Text (KiB) | `math/big` Syms | `encoding/json` Syms | `VIPR` Syms | `Certif` Syms |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `assign` default (`LinearSum` + `SolveInto`) | 2822.8 / **1768.2** | 2858.1 / **1832.2** | baseline | 118.7 | `0` | `0` | `0` | `0` |
| `assign` certified (`+ assign.WithCertified(true)`) | 2942.9 / **1844.2** | 2980.7 / **1916.2** | +76.0 KiB (+4.3%) | 177.2 | `0` | `0` | `0` | `17` |
| `goblin` default (`Model.Solve`, `DefaultOptions`) | 5928.0 / **3784.2** | 5811.6 / **3804.2** | baseline | 1174.0 | `130` | `0` | `0` | `0` |
| `goblin` certified + VIPR (`+ WithCertified + WithVIPRTrace`) | 7463.6 / **4828.2** | 7327.5 / **4848.2** | +1044.0 KiB (+27.6%) | 1790.2 | `159` | `0` | `232` | `21` |
<!-- END GENERATED:BINARY_SIZE_TABLE -->

## 8. Combinatorial Group-Item Allocation (Automatic `Model.Solve` Dispatch vs. Pure Branch-and-Cut)

The 13-family combinatorial MAD corpus (`testdata/mad_corpus/manifest.json`; 131 randomized trials across the `pmad_base_g10_i2` base instance with exact Trial-0 optimum `24137`, 8 PMAD families across $G \in \{6, 10, 20\}$, $I \in \{4..12\}$, and $\lambda \in \{0.25, 1.0\}$, plus 4 random-weight controls) evaluates default `Model.Solve` (automatic algebraic MAD detection routed to `internal/mad`, alongside internal `StrategyDP` and `StrategyBruteForce` breakdowns when DFS states are at most `250,000`) against 250 ms-capped pure Branch-and-Cut (`WithCombinatorialSearch(false)` on `BackendGo`, in-process `BackendCBC`, and Python `PuLP + CBC` subprocess execution) with `1e-9` combinatorial parity and `[BestBound, Incumbent]` containment.

### 8.1 Aggregate Combinatorial MAD Summary

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Auto Trial (Med) Sum (ms) | DP Trial (Med) Sum (ms) | DFS Trial (Med) Sum (ms) | MILP Go Trial (Med) Sum (ms) [Opt] | In-Process CBC Trial (Med) Sum (ms) [Opt] | Python PuLP+CBC Trial (Med) Sum (ms) [Opt] | Equal-Family `MILP Go / Auto` [95% CI] | Equal-Family `CBC / Auto` [95% CI] | Equal-Family `Python / Auto` [95% CI] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| PMAD base (`G = 10, I = 2`) | 1 (11) | 0.369 (0.0332) | 0.108 (0.0093) | 1.037 (0.0921) | 913.2 (16.6) [8/11] | 734.2 (66.1) [11/11] | 1641.1 (185.1) [11/11] | **840.2x** | **1810.9x** | **3680.8x** |
| PMAD small & medium (`I <= 10`) | 6 (66) | 99.354 (8.982) | 97.285 (8.767) | 395.844 (35.816) [2/6] | 15679.7 (1500.6) [9/66] | 12806.5 (1167.8) [27/66] | 16057.0 (1460.7) [23/66] | **423.7x** [77.3x-2322.2x] | **307.3x** [82.0x-1151.7x] | **430.0x** [88.8x-2083.6x] |
| PMAD large (`I = 12`) | 2 (10) | 309.809 (61.998) | 306.535 (61.250) | skip (>250k) | 2501.8 (500.3) [0/10] | 2545.6 (509.3) [0/10] | 2761.7 (551.7) [0/10] | **8.6x** [0.1x-984.1x] | **8.8x** [0.1x-898.2x] | **9.5x** [0.1x-694.6x] |
| Random-weight MAD controls (`I <= 12`) | 4 (44) | 5.091 (0.460) | 4.264 (0.386) | 298.858 (26.986) | 2222.6 (261.4) [39/44] | 3902.6 (373.6) [35/44] | 5074.5 (512.5) [34/44] | **117.5x** [19.9x-694.7x] | **579.9x** [270.9x-1241.5x] | **1137.4x** [540.3x-2394.4x] |
| **All 13 combinatorial MAD families** | 13 (131) | 414.623 (71.474) | 408.192 (70.412) | 695.738 (62.894) [7/13] | 21317.2 (2278.9) [56/131] | 19988.9 (2116.8) [73/131] | 25534.3 (2710.0) [68/131] | **165.4x** [52.7x-519.2x] | **247.9x** [84.2x-729.6x] | **380.8x** [111.7x-1298.0x] |
<!-- END GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->

### 8.2 Full 13-Family Combinatorial MAD Pipeline Comparison

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
| Problem ID | $G \times I \times T$ | $\lambda$ | Auto Strategy | Auto Med (ms) | DP Med (ms) | DFS Med (ms) | MILP Go 250 ms | In-Process CBC 250 ms | Python PuLP+CBC 250 ms | Trial 0 Obj | Parity |
| :--- | :---: | ---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `pmad_base_g10_i2` | $10 \times 2 \times 6$ | 1.00 | `DP` | 0.0332 | 0.0093 | 0.0921 | 16.60 (8/11 opt) | 66.11 (`Optimal`) | 185.09 (`Optimal`) | 24137.0 | `OK` |
| `pmad_g6_i6_lam025` | $6 \times 6 \times 6$ | 0.25 | `DP` | 0.113 | 0.0885 | 26.991 | 250.03 (5/11 opt) | 101.82 (`Optimal`) | 180.14 (`Optimal`) | 13259.5 | `OK` |
| `pmad_g6_i10_lam10` | $6 \times 10 \times 6$ | 1.00 | `DP` | 2.856 | 2.881 | skip (>250k) | 250.06 (`TimeLimit`) | 252.12 (1/11 opt) | 275.06 (`TimeLimit`) | 14018.0 | `OK` |
| `pmad_g6_i12_lam025` | $6 \times 12 \times 6$ | 0.25 | `DP` | 19.869 | 19.501 | skip (>250k) | 250.11 (`TimeLimit`) | 252.45 (`TimeLimit`) | 265.91 (`TimeLimit`) | 9787.0 | `OK` |
| `pmad_g10_i4_lam025` | $10 \times 4 \times 6$ | 0.25 | `DP` | 0.0636 | 0.0333 | 8.825 | 250.03 (4/11 opt) | 54.40 (`Optimal`) | 152.45 (`Optimal`) | 23954.0 | `OK` |
| `pmad_g10_i8_lam10` | $10 \times 8 \times 6$ | 1.00 | `DP` | 0.784 | 0.731 | skip (>250k) | 250.11 (`TimeLimit`) | 252.68 (3/11 opt) | 282.58 (`TimeLimit`) | 21928.0 | `OK` |
| `pmad_g10_i10_lam025` | $10 \times 10 \times 6$ | 0.25 | `DP` | 4.850 | 4.770 | skip (>250k) | 250.20 (`TimeLimit`) | 252.57 (1/11 opt) | 283.77 (1/11 opt) | 22570.0 | `OK` |
| `pmad_g20_i6_lam10` | $20 \times 6 \times 6$ | 1.00 | `DP` | 0.315 | 0.265 | skip (>250k) | 250.18 (`TimeLimit`) | 254.22 (`TimeLimit`) | 286.70 (`TimeLimit`) | 43530.0 | `OK` |
| `pmad_g20_i12_lam10` | $20 \times 12 \times 6$ | 1.00 | `DP` | 42.129 | 41.748 | skip (>250k) | 250.20 (`TimeLimit`) | 256.81 (`TimeLimit`) | 285.77 (`TimeLimit`) | 38256.0 | `OK` |
| `mad_comb_rand_g2_i4` | $2 \times 4 \times 6$ | 0.00 | `BruteForce` | 0.0174 | 0.0039 | 0.0022 | 0.51 (`Optimal`) | 10.77 (`Optimal`) | 35.38 (`Optimal`) | 4601.0 | `OK` |
| `mad_comb_rand_g2_i8` | $2 \times 8 \times 6$ | 0.00 | `BruteForce` | 0.0376 | 0.0316 | 0.0189 | 3.08 (`Optimal`) | 12.74 (`Optimal`) | 46.52 (`Optimal`) | 5975.0 | `OK` |
| `mad_comb_rand_g3_i9` | $3 \times 9 \times 6$ | 0.00 | `DP` | 0.0669 | 0.0439 | 0.255 | 17.72 (`Optimal`) | 98.88 (`Optimal`) | 166.88 (`Optimal`) | 7720.0 | `OK` |
| `mad_comb_rand_g4_i12` | $4 \times 12 \times 6$ | 0.00 | `DP` | 0.338 | 0.307 | 26.709 | 240.09 (6/11 opt) | 251.26 (2/11 opt) | 263.77 (1/11 opt) | 7905.0 | `OK` |
<!-- END GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
