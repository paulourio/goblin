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
- **Unified telemetry source**: fingerprint `75179088c01d8110` (commit `c65d21cdf919bc3ba8ab4f5bcd42b17f0f6eeb0d`), Go toolchains default `go1.27.3-X:nodwarf5` and SIMD `go1.27.3-X:simd`, Linux kernel `6.18.64-gentoo-r1-x86_64`; the documentation gate rejects any telemetry file whose commit, fingerprint, toolchain SIMD mode, or kernel differs.
- **CPU affinity**: goblin `6`; Python + CBC `6`; Python + SciPy `6`.
- **Python MILP reference**: PuLP `4.2.0`, `CBC devel (git:c1c171ec)` (`cbc`, SHA-256 `0be2af228dd0056d`, `ratioGap=1e-6`, `allowableGap=1e-6`).
- **Python LSAP reference**: SciPy `1.18.1` (`scipy.optimize.linear_sum_assignment`, C++ `rectangular_lsap`), NumPy `2.5.4`.
- **CBC subprocess spawn floor**: 8.00 ms median on a 1-variable MILP and 7.51 ms median on a 1-variable LP (measured separately for provenance; summary tables report unadjusted wall times and paired ratios without floor subtraction).
- **goblin `WithCBC()` backend**: COIN-OR CBC/CLP `devel` (commit `c1c171ec`, vendored in `third_party/Cbc` and built with `-O3 -DNDEBUG`), linked in-process through `cgo` when built with `-tags cbc` (`gb.WithCBC()`). Both Python `PuLP + CBC` and in-process `BackendCBC` run the same `c1c171ec` solver stack at matching `1e-6` relative and absolute MIP gap tolerances; untouched default settings map `MaxCutPasses` to `passC = 30` on `BackendCBC`, neither backend caps nodes by default, and both honor explicit `WithMaxNodes` and `WithMaxCutPasses` overrides.
<!-- END GENERATED:PROVENANCE -->

## 2. Aggregate Workload Tier Summary

Tier 1 micro-models are dominated by Python subprocess spawn overhead, and the planted-gap MAD family is constructed so that root heuristics close the gap without branching; the bold row isolates solver-dominated Tier 2 and Tier 3 non-planted MILPs across paired trial instances.

<!-- BEGIN GENERATED:TIER_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `Py / Go` GeoMean [Clustered 95% CI] | Pooled Trial `Py / Go` | Equal-Family `Go / CBC` | `Go` Trial (Med) Sum (ms) | `CBC` Trial (Med) Sum (ms) | `Py` Trial (Med) Sum (ms) | Per-Instance `Py / Go` Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Canonical micro-models (`N <= 26`, spawn-dominated) | 10 (110) | **399.74x** [175.63x-909.82x] | 399.74x | 0.05x | 10.5 (0.8) | 154.4 (14.4) | 1223.5 (114.5) | 696.74x [12.51x-1508.93x] |
| Tier 2: Target p90 MILPs (`30 <= N <= 84`) | 13 (143) | **20.07x** [11.97x-33.66x] | 20.07x | 0.19x | 571.3 (38.5) | 1738.0 (155.7) | 4610.5 (445.9) | 24.12x [1.29x-188.26x] |
| Tier 3: Large tail MILPs (`145 <= N <= 4036`) | 8 (40) | **9.80x** [4.55x-21.11x] | 9.80x | 0.27x | 925.4 (174.3) | 2597.6 (525.2) | 6558.1 (1126.9) | 9.40x [1.09x-64.00x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **12.81x** [7.41x-22.14x] | 14.21x | 0.22x | 1160.1 (162.8) | 2961.4 (386.3) | 7160.6 (1039.0) | 13.35x [1.29x-188.26x] |
| Tier 3 non-MAD MILPs | 4 (20) | **7.31x** [1.27x-42.17x] | 7.31x | 0.30x | 599.1 (125.2) | 1283.4 (235.6) | 2949.0 (628.9) | 5.35x [1.45x-64.00x] |
| Planted-gap MAD family (zero root LP gap by design) | 8 (64) | **26.82x** [11.81x-60.89x] | 35.04x | 0.18x | 337.8 (50.1) | 1387.0 (295.7) | 4128.9 (545.0) | 35.52x [1.09x-165.28x] |
| Random-weight MAD (negative controls) | 3 (33) | **16.19x** [0.76x-342.87x] | 16.19x | 0.20x | 336.3 (23.5) | 976.2 (98.0) | 2357.6 (260.3) | 15.55x [1.29x-112.13x] |
| All non-planted families (Tiers 1-3) | 23 (229) | **51.93x** [21.45x-125.73x] | 63.77x | 0.12x | 1169.3 (163.5) | 3102.9 (399.6) | 8263.1 (1142.3) | 45.54x [1.29x-1508.93x] |
| All 31 synthetic corpus families | 31 (293) | **43.79x** [22.32x-85.92x] | 55.96x | 0.13x | 1507.1 (213.6) | 4490.0 (695.3) | 12392.1 (1687.3) | 43.67x [1.09x-1508.93x] |
<!-- END GENERATED:TIER_SUMMARY_TABLE -->

### 2.1 Pure-Go vs. In-Process C++ CBC Aggregate Summary

Comparing `BackendGo` directly against in-process `BackendCBC` removes Python MPS formatting and subprocess spawn overhead across the same five workload subsets:

<!-- BEGIN GENERATED:CBC_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `BackendCBC / BackendGo` Total [Clustered 95% CI] | Equal-Family `BackendCBC / BackendGo` Solve [Clustered 95% CI] | `BackendGo` Trial (Med) Sum (ms) | `BackendCBC` Trial (Med) Sum (ms) | Per-Instance `CBC / Go` Total Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Micro-models (`N <= 26`) | 10 (110) | **20.08x** [9.17x-43.96x] | **40.62x** [13.74x-120.12x] | 10.5 (0.8) | 154.4 (14.4) | 15.39x [3.00x-139.16x] |
| Tier 2: Medium MILPs (`30 <= N <= 84`) | 13 (143) | **5.40x** [3.90x-7.47x] | **6.02x** [4.15x-8.72x] | 571.3 (38.5) | 1738.0 (155.7) | 5.47x [0.54x-43.59x] |
| Tier 3: Large MILPs (`145 <= N <= 4036`) | 8 (40) | **3.72x** [2.08x-6.68x] | **4.11x** [2.20x-7.71x] | 925.4 (174.3) | 2597.6 (525.2) | 3.64x [0.40x-14.01x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **4.58x** [3.09x-6.79x] | **4.79x** [3.14x-7.32x] | 1160.1 (162.8) | 2961.4 (386.3) | 4.90x [0.54x-43.59x] |
| All 31 synthetic families | 31 (293) | **7.49x** [5.11x-10.99x] | **10.10x** [6.05x-16.85x] | 1507.1 (213.6) | 4490.0 (695.3) | 6.94x [0.40x-139.16x] |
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
| `t1_std_lp` | 3 | 3 | **895.3x** [540.0x-1099.4x] | 0.01 | 7.61 | 0.00 | 7.54 | 0.004 | 0.072 | `OK` |
| `t1_std_lp_max` | 3 | 3 | **1031.0x** [659.4x-1508.9x] | 0.01 | 7.42 | 0.00 | 7.35 | 0.004 | 0.070 | `OK` |
| `t1_std_mip` | 3 | 3 | **916.0x** [710.1x-1191.5x] | 0.01 | 8.79 | 0.01 | 8.71 | 0.004 | 0.074 | `OK` |
| `t1_mip_float_obj` | 3 | 3 | **1019.6x** [748.5x-1206.7x] | 0.01 | 8.47 | 0.00 | 8.40 | 0.003 | 0.073 | `OK` |
| `t1_whiskas` | 6 | 5 | **597.5x** [454.6x-728.5x] | 0.01 | 7.41 | 0.01 | 7.31 | 0.006 | 0.097 | `OK` |
| `t1_furniture` | 2 | 3 | **336.9x** [85.4x-1302.8x] | 0.02 | 9.86 | 0.02 | 9.78 | 0.004 | 0.071 | `OK` |
| `t1_knapsack_12` | 12 | 3 | **73.1x** [12.5x-278.5x] | 0.15 | 10.68 | 0.13 | 10.56 | 0.016 | 0.107 | `OK` |
| `t1_infeasible_mip` | 2 | 1 | **1062.0x** [731.0x-1346.2x] | 0.01 | 7.57 | 0.00 | 7.50 | 0.006 | 0.064 | `OK` |
| `t1_mad_g2_i4` | 26 | 34 | **117.4x** [30.1x-165.3x] | 0.08 | 11.22 | 0.05 | 10.99 | 0.031 | 0.240 | `OK` |
| `t1_mad_rand_g2_i4` | 26 | 34 | **65.8x** [40.0x-112.1x] | 0.52 | 35.49 | 0.49 | 35.25 | 0.027 | 0.245 | `OK` |
| `t2_mkp_30` | 30 | 6 | **10.3x** [5.3x-15.1x] | 2.58 | 29.29 | 2.56 | 29.11 | 0.023 | 0.182 | `OK` |
| `t2_mkp_50` | 50 | 8 | **5.3x** [2.6x-30.5x] | 5.33 | 18.68 | 5.30 | 18.41 | 0.033 | 0.275 | `OK` |
| `t2_cflp_36` | 36 | 11 | **60.6x** [25.4x-188.3x] | 0.18 | 11.53 | 0.15 | 11.35 | 0.019 | 0.185 | `OK` |
| `t2_cflp_49` | 49 | 13 | **30.5x** [18.0x-74.2x] | 0.47 | 11.71 | 0.41 | 11.49 | 0.047 | 0.227 | `OK` |
| `t2_gap_45` | 45 | 13 | **20.1x** [4.4x-72.0x] | 0.93 | 16.10 | 0.90 | 15.90 | 0.024 | 0.216 | `OK` |
| `t2_lotsizing_48` | 48 | 32 | **11.7x** [5.1x-31.2x] | 3.89 | 70.09 | 3.83 | 69.85 | 0.033 | 0.245 | `OK` |
| `t2_binpack_44` | 44 | 14 | **13.6x** [5.7x-26.8x] | 1.09 | 15.25 | 1.07 | 14.95 | 0.024 | 0.214 | `OK` |
| `t2_setcover_50` | 50 | 20 | **53.9x** [6.9x-142.7x] | 0.19 | 12.63 | 0.15 | 12.32 | 0.037 | 0.326 | `OK` |
| `t2_mad_g2_i8` | 34 | 38 | **50.3x** [33.5x-74.2x] | 0.22 | 10.78 | 0.16 | 10.47 | 0.048 | 0.311 | `OK` |
| `t2_mad_g3_i9` | 54 | 54 | **56.6x** [41.9x-69.4x] | 0.20 | 11.95 | 0.14 | 11.51 | 0.061 | 0.438 | `OK` |
| `t2_mad_g4_i12` | 84 | 72 | **26.8x** [23.3x-34.0x] | 0.50 | 13.05 | 0.36 | 12.43 | 0.141 | 0.632 | `OK` |
| `t2_mad_rand_g2_i8` | 34 | 38 | **9.7x** [3.5x-25.5x] | 3.33 | 50.59 | 3.26 | 50.28 | 0.050 | 0.312 | `OK` |
| `t2_mad_rand_g3_i9` | 54 | 54 | **6.7x** [1.3x-28.3x] | 19.60 | 174.23 | 19.53 | 173.79 | 0.082 | 0.456 | `OK` |
| `t3_mkp_200` | 200 | 8 | **4.3x** [3.2x-5.5x] | 25.49 | 121.17 | 25.41 | 120.53 | 0.090 | 0.647 | `OK` |
| `t3_cflp_300` | 300 | 34 | **31.6x** [7.2x-64.0x] | 6.62 | 260.49 | 6.52 | 259.53 | 0.113 | 0.966 | `OK` |
| `t3_lotsizing_504` | 504 | 336 | **2.5x** [1.4x-4.2x] | 84.49 | 162.52 | 84.23 | 160.57 | 0.239 | 1.979 | `OK` |
| `t3_sched_1000` | 1000 | 100 | **8.5x** [4.0x-14.5x] | 8.55 | 84.74 | 8.20 | 81.80 | 0.354 | 2.923 | `OK` |
| `t3_mad_g5_i20` | 145 | 95 | **31.1x** [24.9x-36.5x] | 0.63 | 20.20 | 0.47 | 18.99 | 0.159 | 1.142 | `OK` |
| `t3_mad_g6_i30` | 234 | 120 | **16.6x** [11.1x-25.2x] | 1.11 | 20.40 | 0.88 | 18.61 | 0.270 | 1.822 | `OK` |
| `t3_mad_g10_i100` | 1090 | 250 | **5.7x** [1.1x-12.4x] | 9.16 | 65.16 | 8.09 | 56.53 | 1.121 | 8.606 | `OK` |
| `t3_mad_g4_i1000` | 4036 | 1060 | **10.2x** [4.4x-24.2x] | 38.22 | 392.21 | 31.41 | 353.89 | 4.897 | 38.235 | `OK` |
<!-- END GENERATED:FULL_PIPELINE_TABLE -->

## 4. Scalar vs. `GOEXPERIMENT=simd` Build

Ratios are geometric means of per-trial `scalar / SIMD` solve times over the same instances, with 95% t-intervals on the log ratios. "Reachable" is a necessary condition only: the AVX2 `Dot64`/`Axpy64`/`Scale64` paths need a slice of length at least 32, which requires `n + m >= 32`.

<!-- BEGIN GENERATED:SIMD_SUMMARY -->
- **Negative controls** (`n + m < 32`, no AVX2 kernel can run): 2 of 8 have a 95% interval excluding 1. Observed shifts on these micro-models reflect binary code layout and run-to-run variance under `GOEXPERIMENT=simd`, not vector execution.
- **Instances where AVX2 can run**: 6 faster, 0 slower, 17 with no detectable effect, out of 23.
<!-- END GENERATED:SIMD_SUMMARY -->

<!-- BEGIN GENERATED:SIMD_EFFECT_TABLE -->
| Problem ID | `n + m` | AVX2 `Dot64`/`Axpy64` reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `t1_std_lp` | 6 | no (control) | identical source | 0.94x [0.83x-1.07x] | 0.004 | 0.004 | 11 |
| `t1_std_lp_max` | 6 | no (control) | identical source | 0.98x [0.94x-1.02x] | 0.003 | 0.003 | 11 |
| `t1_std_mip` | 6 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.10x [1.00x-1.21x] | 0.005 | 0.005 | 11 |
| `t1_mip_float_obj` | 6 | no (control) | identical source | 1.05x [0.91x-1.22x] | 0.005 | 0.004 | 11 |
| `t1_whiskas` | 11 | no (control) | identical source | 0.94x [0.85x-1.03x] | 0.006 | 0.007 | 11 |
| `t1_furniture` | 5 | no (control) | identical source | 0.98x [0.91x-1.06x] | 0.018 | 0.017 | 11 |
| `t1_knapsack_12` | 15 | no (control) | identical source | 1.43x [0.88x-2.31x] | 0.129 | 0.110 | 11 |
| `t1_infeasible_mip` | 3 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.20x [1.01x-1.42x] | 0.000 | 0.000 | 11 |
| `t1_mad_g2_i4` | 60 | possible | no detectable effect | 1.05x [0.86x-1.29x] | 0.050 | 0.049 | 11 |
| `t1_mad_rand_g2_i4` | 60 | possible | no detectable effect | 1.00x [0.97x-1.02x] | 0.493 | 0.478 | 11 |
| `t2_mkp_30` | 36 | possible | no detectable effect | 1.00x [0.92x-1.08x] | 2.561 | 2.454 | 11 |
| `t2_mkp_50` | 58 | possible | no detectable effect | 1.00x [0.97x-1.02x] | 5.295 | 5.430 | 11 |
| `t2_cflp_36` | 47 | possible | no detectable effect | 0.97x [0.93x-1.00x] | 0.152 | 0.169 | 11 |
| `t2_cflp_49` | 62 | possible | SIMD faster | 1.17x [1.13x-1.21x] | 0.414 | 0.352 | 11 |
| `t2_gap_45` | 58 | possible | no detectable effect | 0.96x [0.87x-1.05x] | 0.899 | 0.910 | 11 |
| `t2_lotsizing_48` | 80 | possible | no detectable effect | 1.00x [0.96x-1.03x] | 3.827 | 3.953 | 11 |
| `t2_binpack_44` | 58 | possible | no detectable effect | 1.03x [0.99x-1.07x] | 1.066 | 1.053 | 11 |
| `t2_setcover_50` | 70 | possible | no detectable effect | 0.92x [0.84x-1.00x] | 0.155 | 0.222 | 11 |
| `t2_mad_g2_i8` | 72 | possible | SIMD faster | 1.20x [1.07x-1.35x] | 0.159 | 0.136 | 11 |
| `t2_mad_g3_i9` | 108 | possible | no detectable effect | 0.95x [0.85x-1.07x] | 0.136 | 0.153 | 11 |
| `t2_mad_g4_i12` | 156 | possible | SIMD faster | 1.19x [1.12x-1.28x] | 0.363 | 0.296 | 11 |
| `t2_mad_rand_g2_i8` | 72 | possible | no detectable effect | 1.01x [0.95x-1.07x] | 3.262 | 3.649 | 11 |
| `t2_mad_rand_g3_i9` | 108 | possible | no detectable effect | 1.02x [0.98x-1.06x] | 19.530 | 17.975 | 11 |
| `t3_mkp_200` | 208 | possible | SIMD faster | 1.06x [1.01x-1.12x] | 25.409 | 22.549 | 5 |
| `t3_cflp_300` | 334 | possible | no detectable effect | 1.03x [0.99x-1.07x] | 6.517 | 6.438 | 5 |
| `t3_lotsizing_504` | 840 | possible | no detectable effect | 0.98x [0.93x-1.04x] | 84.233 | 85.604 | 5 |
| `t3_sched_1000` | 1100 | possible | SIMD faster | 1.03x [1.00x-1.06x] | 8.199 | 7.820 | 5 |
| `t3_mad_g5_i20` | 240 | possible | no detectable effect | 0.97x [0.89x-1.06x] | 0.465 | 0.490 | 5 |
| `t3_mad_g6_i30` | 354 | possible | no detectable effect | 1.01x [0.89x-1.14x] | 0.880 | 0.821 | 5 |
| `t3_mad_g10_i100` | 1340 | possible | no detectable effect | 1.05x [0.95x-1.16x] | 8.092 | 7.688 | 5 |
| `t3_mad_g4_i1000` | 5096 | possible | SIMD faster | 1.09x [1.03x-1.16x] | 31.407 | 28.527 | 5 |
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
| `t1_mip_float_obj` | **0.00** (1 / 0) | 0.00 (1 / 0) | 0.01 (1) | 0.01 (3) | 0.002 | 64.95 | 58.90 |
| `t1_whiskas` | **0.01** (1 / 0) | 0.01 (1 / 0) | 0.01 (1) | 0.00 (1) | 0.004 | 0.52 | 0.52 |
| `t1_furniture` | **0.02** (1 / 0) | 0.01 (1 / 0) | 0.01 (1) | 0.01 (1) | 0.003 | 1075.00 | 1075.00 |
| `t1_knapsack_12` | **0.13** (1 / 8) | 0.13 (2 / 8) | 0.18 (18) | 0.28 (35) | 0.010 | 513.24 | 578.65 |
| `t1_infeasible_mip` | **0.00** (0 / 0) | 0.00 (0 / 0) | 0.00 (0) | 0.00 (0) | 0.002 | 0.00 | 1.50 |
| `t1_mad_g2_i4` | **0.05** (1 / 0) | 0.04 (1 / 0) | 0.05 (1) | 0.56 (4) | 0.088 | 2400.00 | 2400.00 |
| `t1_mad_rand_g2_i4` | **0.49** (2 / 0) | 0.60 (12 / 0) | 0.59 (12) | 0.83 (109) | 0.107 | 4601.00 | 4257.00 |
| `t2_mkp_30` | **2.56** (5 / 9) | 3.51 (40 / 9) | 1.27 (51) | 1.18 (61) | 0.030 | 1917.24 | 1966.92 |
| `t2_mkp_50` | **5.30** (1 / 4) | 15.89 (2 / 4) | 6.05 (118) | 5.55 (111) | 0.047 | 2620.01 | 2648.37 |
| `t2_cflp_36` | **0.15** (1 / 2) | 0.25 (3 / 2) | 0.19 (7) | 0.19 (7) | 0.029 | 801.17 | 781.97 |
| `t2_cflp_49` | **0.41** (1 / 10) | 0.72 (4 / 10) | 0.35 (9) | 0.34 (9) | 0.040 | 909.02 | 827.30 |
| `t2_gap_45` | **0.90** (1 / 9) | 0.51 (1 / 9) | 1.87 (41) | 2.20 (60) | 0.030 | 195.18 | 178.04 |
| `t2_lotsizing_48` | **3.83** (2 / 37) | 7.51 (25 / 37) | 3.46 (162) | 3.83 (199) | 0.065 | 2245.81 | 2052.34 |
| `t2_binpack_44` | **1.07** (2 / 6) | 1.53 (5 / 6) | 9.44 (772) | 30.28 (1941) | 0.033 | 30.32 | 29.30 |
| `t2_setcover_50` | **0.15** (1 / 6) | 0.38 (2 / 6) | 0.69 (6) | 0.67 (6) | 0.032 | 58.10 | 56.84 |
| `t2_mad_g2_i8` | **0.16** (1 / 0) | 0.89 (8 / 0) | 0.83 (8) | 0.84 (9) | 0.121 | 2400.00 | 2400.00 |
| `t2_mad_g3_i9` | **0.14** (1 / 0) | 0.14 (2 / 0) | 0.14 (2) | 2.92 (13) | 0.263 | 4800.00 | 4800.00 |
| `t2_mad_g4_i12` | **0.36** (1 / 0) | 3.59 (22 / 0) | 3.22 (22) | 5.67 (23) | 0.383 | 8000.00 | 8000.00 |
| `t2_mad_rand_g2_i8` | **3.26** (43 / 0) | 3.23 (112 / 0) | 3.22 (112) | 3.95 (45) | 0.162 | 5975.00 | 5894.00 |
| `t2_mad_rand_g3_i9` | **19.53** (196 / 0) | 34.60 (188 / 0) | 34.27 (188) | 90.22 (682) | 0.293 | 7720.00 | 6060.00 |
| `t3_mkp_200` | **25.41** (250 / 14) | 115.30 (1135 / 16) | 238.60 (5000, `NodeLimit`) | 217.98 (5000, `NodeLimit`) | 0.134 | 12906.80 | 12955.46 |
| `t3_cflp_300` | **6.52** (1 / 28) | 20.04 (54 / 34) | 9.65 (116) | 9.73 (118) | 0.186 | 2187.30 | 2081.53 |
| `t3_lotsizing_504` | **84.23** (2 / 206) | 124.97 (376 / 206) | 250.02 (2745, `TimeLimit`) | 250.06 (2819, `TimeLimit`) | 0.798 | 13120.44 | 10518.99 |
| `t3_sched_1000` | **8.20** (31 / 55) | 30.29 (87 / 53) | 250.13 (1655, `TimeLimit`) | 250.13 (1649, `TimeLimit`) | 0.248 | 46818.28 | 46971.09 |
| `t3_mad_g5_i20` | **0.47** (1 / 0) | 3.73 (17 / 0) | 2.95 (17) | 0.52 (1) | 0.686 | 12000.00 | 12000.00 |
| `t3_mad_g6_i30` | **0.88** (1 / 0) | 10.43 (58 / 0) | 8.83 (58) | 14.72 (74) | 1.638 | 16800.00 | 16800.00 |
| `t3_mad_g10_i100` | **8.09** (2 / 0) | 24.23 (25 / 0) | 20.51 (25) | 250.24 (153, `TimeLimit`) | 2.704 | 88000.00 | 88000.00 |
| `t3_mad_g4_i1000` | **31.41** (1 / 0) | 38.29 (2 / 0) | 32.59 (2) | 250.59 (9, `TimeLimit`) | 57.948 | 208000.00 | 208000.00 |
<!-- END GENERATED:FULL_CHECKPOINT_TABLE -->

## 6. Linear Sum Assignment (`goblin/assign` vs. `scipy.optimize.linear_sum_assignment`)

The 22-family synthetic Linear Sum Assignment corpus (`testdata/assign_corpus/manifest.json`; 11 randomized trials per family for Tiers 1-2 and 5 for Tier 3, 200 instances in total) compares pure-Go `assign.LinearSumFlat` against SciPy's C++ `rectangular_lsap` extension in warm state on bit-identical `float64` cost matrices, timing `linear_sum_assignment` without post-solve NumPy array gather overhead.

### 6.1 Aggregate LSAP Tier Summary

<!-- BEGIN GENERATED:ASSIGN_TIER_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `SciPy Solve / goblin` GeoMean [Clustered 95% CI] | Pooled Trial `SciPy Solve / goblin` | Equal-Family `SciPy Total / goblin` | `goblin` Solve Trial (Med) Sum (ms) | SciPy Solve Trial (Med) Sum (ms) | Per-Instance `SciPy Solve / goblin` Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Micro/Small (`N <= 32`) | 6 (66) | **1.52x** [1.21x-1.90x] | 1.52x | 4.50x | 0.219 (0.0198) | 0.325 (0.0301) | 1.51x [0.99x-2.83x] |
| Tier 2: Medium / Target p90 (`64 <= N <= 256`) | 9 (99) | **3.05x** [1.89x-4.90x] | 3.05x | 3.05x | 9.221 (0.817) | 33.720 (3.047) | 2.64x [1.14x-16.45x] |
| Tier 3: Large Tail (`500 <= N <= 2000`) | 7 (35) | **2.81x** [1.82x-4.33x] | 2.81x | 3.59x | 240.719 (50.076) | 988.896 (196.072) | 2.48x [1.48x-6.28x] |
| Square families ($m = n$) | 16 (146) | **2.77x** [2.03x-3.79x] | 2.72x | 3.84x | 245.154 (50.008) | 1011.766 (197.154) | 2.28x [1.02x-16.45x] |
| Rectangular families ($m \neq n$, wide and tall) | 6 (54) | **1.77x** [1.28x-2.45x] | 1.67x | 2.95x | 5.005 (0.905) | 11.175 (1.995) | 1.90x [0.99x-2.59x] |
| Degenerate / structured (ties, rank-1, geometric, sparse) | 7 (65) | **2.30x** [1.14x-4.66x] | 2.45x | 2.86x | 37.207 (6.510) | 66.972 (11.311) | 1.80x [1.02x-16.45x] |
| **All 22 synthetic LSAP families** | 22 (200) | **2.45x** [1.92x-3.14x] | 2.38x | 3.57x | 250.160 (50.913) | 1022.941 (199.149) | 2.10x [0.99x-16.45x] |
<!-- END GENERATED:ASSIGN_TIER_SUMMARY_TABLE -->

### 6.2 Full 22-Family LSAP Pipeline Comparison

<!-- BEGIN GENERATED:ASSIGN_PIPELINE_TABLE -->
| Problem ID | Shape ($m \times n$) | Family | Paired `SciPy Solve / goblin` | GoSolve Med (ms) | SciPySolve Med (ms) | GoTotal Med (ms) | SciPyTotal Med (ms) | Go Solve Mean $\pm$ SD (ms) | SciPy Solve Mean $\pm$ SD (ms) | Trial 0 Obj | Parity |
| :--- | :---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `a1_canon_4x4` | $4 \times 4$ | `canonical` | **2.09x** | 0.0005 | 0.0010 | 0.0005 | 0.0123 | $0.0005 \pm 0.0001$ | $0.0010 \pm 0.0002$ | 275.00 | `OK` |
| `a1_unif_10x10` | $10 \times 10$ | `uniform` | **1.41x** | 0.0017 | 0.0024 | 0.0020 | 0.0103 | $0.0017 \pm 0.0004$ | $0.0024 \pm 0.0005$ | 18107.93 | `OK` |
| `a1_ties_20x20` | $20 \times 20$ | `integer_ties` | **1.70x** | 0.0037 | 0.0064 | 0.0056 | 0.0161 | $0.0036 \pm 0.0008$ | $0.0062 \pm 0.0017$ | 4.00 | `OK` |
| `a1_wide_16x32` | $16 \times 32$ | `wide` | **1.18x** | 0.0037 | 0.0041 | 0.0048 | 0.0146 | $0.0035 \pm 0.0007$ | $0.0041 \pm 0.0008$ | 5044.66 | `OK` |
| `a1_tall_32x16` | $32 \times 16$ | `tall` | **1.23x** | 0.0037 | 0.0047 | 0.0059 | 0.0158 | $0.0039 \pm 0.0009$ | $0.0047 \pm 0.0008$ | 2840.65 | `OK` |
| `a1_sparse_24x24` | $24 \times 24$ | `sparse` | **1.68x** | 0.0065 | 0.0114 | 0.0106 | 0.0343 | $0.0068 \pm 0.0019$ | $0.0111 \pm 0.0019$ | 2261.00 | `OK` |
| `a2_unif_64x64` | $64 \times 64$ | `uniform` | **2.79x** | 0.0280 | 0.0733 | 0.0343 | 0.0993 | $0.0262 \pm 0.0063$ | $0.0720 \pm 0.0114$ | 16825.55 | `OK` |
| `a2_unif_100x100` | $100 \times 100$ | `uniform` | **3.43x** | 0.0531 | 0.182 | 0.0697 | 0.234 | $0.0553 \pm 0.0126$ | $0.188 \pm 0.0247$ | 15794.03 | `OK` |
| `a2_ties_100x100` | $100 \times 100$ | `integer_ties` | **2.10x** | 0.0492 | 0.0961 | 0.0737 | 0.147 | $0.0473 \pm 0.0039$ | $0.0999 \pm 0.0147$ | 1.00 | `OK` |
| `a2_geom_100x100` | $100 \times 100$ | `geometric` | **1.63x** | 0.144 | 0.228 | 0.153 | 0.270 | $0.151 \pm 0.0479$ | $0.240 \pm 0.0438$ | 610058.93 | `OK` |
| `a2_rank1_100x100` | $100 \times 100$ | `rank1` | **12.79x** | 0.0595 | 0.718 | 0.0830 | 0.798 | $0.0562 \pm 0.0083$ | $0.712 \pm 0.0267$ | 20173201.47 | `OK` |
| `a2_wide_80x200` | $80 \times 200$ | `wide` | **2.01x** | 0.0370 | 0.0740 | 0.0630 | 0.152 | $0.0383 \pm 0.0099$ | $0.0756 \pm 0.0086$ | 3410.92 | `OK` |
| `a2_tall_200x80` | $200 \times 80$ | `tall` | **1.96x** | 0.0416 | 0.0844 | 0.0650 | 0.163 | $0.0435 \pm 0.0090$ | $0.0842 \pm 0.0080$ | 4329.48 | `OK` |
| `a2_max_128x128` | $128 \times 128$ | `maximize` | **3.52x** | 0.0830 | 0.297 | 0.107 | 0.381 | $0.0855 \pm 0.0117$ | $0.300 \pm 0.0342$ | 1233885.41 | `OK` |
| `a2_unif_256x256` | $256 \times 256$ | `uniform` | **3.89x** | 0.322 | 1.294 | 0.433 | 1.765 | $0.335 \pm 0.0503$ | $1.294 \pm 0.119$ | 14858.73 | `OK` |
| `a3_unif_500x500` | $500 \times 500$ | `uniform` | **4.02x** | 1.333 | 5.259 | 2.092 | 8.335 | $1.345 \pm 0.189$ | $5.383 \pm 0.377$ | 16720.22 | `OK` |
| `a3_ties_500x500` | $500 \times 500$ | `integer_ties` | **1.72x** | 0.899 | 1.551 | 1.504 | 4.721 | $0.904 \pm 0.0476$ | $1.551 \pm 0.0639$ | 0.00 | `OK` |
| `a3_geom_500x500` | $500 \times 500$ | `geometric` | **1.62x** | 5.348 | 8.699 | 5.987 | 9.748 | $5.954 \pm 2.145$ | $9.491 \pm 2.799$ | 1396753.69 | `OK` |
| `a3_wide_250x1000` | $250 \times 1000$ | `wide` | **2.46x** | 0.349 | 0.845 | 0.753 | 4.126 | $0.353 \pm 0.0201$ | $0.868 \pm 0.0584$ | 2515.07 | `OK` |
| `a3_tall_1000x250` | $1000 \times 250$ | `tall` | **2.21x** | 0.470 | 0.983 | 1.050 | 4.162 | $0.452 \pm 0.0349$ | $0.996 \pm 0.0353$ | 2394.37 | `OK` |
| `a3_unif_1000x1000` | $1000 \times 1000$ | `uniform` | **4.98x** | 5.996 | 28.481 | 7.584 | 37.697 | $5.899 \pm 0.436$ | $29.383 \pm 2.395$ | 16203.23 | `OK` |
| `a3_unif_2000x2000` | $2000 \times 2000$ | `uniform` | **4.55x** | 35.681 | 150.254 | 42.626 | 199.605 | $33.237 \pm 4.634$ | $150.107 \pm 9.723$ | 16450.52 | `OK` |
<!-- END GENERATED:ASSIGN_PIPELINE_TABLE -->

### 6.3 LSAP Scalar vs. `GOEXPERIMENT=simd` (`AllAbsLE64`, `MinReducedSkip64`, `InitReducedRow64`, and `Min2ReducedRow64`)

<!-- BEGIN GENERATED:ASSIGN_SIMD_SUMMARY -->
- **Negative controls** (`max(rows, cols) < 32` with no `>= 8x8` tall transpose and either fused square `Minimize` non-sparse path or `rows * cols < 32`, so no AVX2 kernel runs): 2 of 3 have a 95% interval excluding 1.
- **Instances where AVX2 kernels run** (`max(rows, cols) >= 32`, tall `rows > cols` with `>= 8x8`, or fallback `AllAbsLE64`/`ValidateAndNegate64` at `rows * cols >= 32`): 17 faster, 1 slower, 1 with no detectable effect, out of 19.
<!-- END GENERATED:ASSIGN_SIMD_SUMMARY -->

<!-- BEGIN GENERATED:ASSIGN_SIMD_TABLE -->
| Problem ID | Shape ($m \times n$) | `max(m, n)` | AVX2 kernels reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | :---: | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `a1_canon_4x4` | $4 \times 4$ | 4 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.93x [0.88x-0.99x] | 0.0005 | 0.0005 | 11 |
| `a1_unif_10x10` | $10 \times 10$ | 10 | no (control) | identical source | 1.04x [0.95x-1.14x] | 0.0017 | 0.0016 | 11 |
| `a1_ties_20x20` | $20 \times 20$ | 20 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.87x [0.78x-0.98x] | 0.0037 | 0.0038 | 11 |
| `a1_wide_16x32` | $16 \times 32$ | 32 | possible | SIMD faster | 1.05x [1.02x-1.07x] | 0.0037 | 0.0036 | 11 |
| `a1_tall_32x16` | $32 \times 16$ | 32 | possible | SIMD faster | 1.09x [1.06x-1.13x] | 0.0037 | 0.0034 | 11 |
| `a1_sparse_24x24` | $24 \times 24$ | 24 | possible | SIMD slower | 0.93x [0.90x-0.96x] | 0.0065 | 0.0069 | 11 |
| `a2_unif_64x64` | $64 \times 64$ | 64 | possible | SIMD faster | 1.19x [1.14x-1.23x] | 0.0280 | 0.0250 | 11 |
| `a2_unif_100x100` | $100 \times 100$ | 100 | possible | no detectable effect | 1.04x [0.67x-1.59x] | 0.0531 | 0.0434 | 11 |
| `a2_ties_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.69x [1.57x-1.82x] | 0.0492 | 0.0303 | 11 |
| `a2_geom_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.65x [1.57x-1.74x] | 0.144 | 0.0850 | 11 |
| `a2_rank1_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.13x [1.06x-1.20x] | 0.0595 | 0.0500 | 11 |
| `a2_wide_80x200` | $80 \times 200$ | 200 | possible | SIMD faster | 1.27x [1.04x-1.55x] | 0.0370 | 0.0284 | 11 |
| `a2_tall_200x80` | $200 \times 80$ | 200 | possible | SIMD faster | 1.32x [1.10x-1.58x] | 0.0416 | 0.0305 | 11 |
| `a2_max_128x128` | $128 \times 128$ | 128 | possible | SIMD faster | 1.34x [1.22x-1.47x] | 0.0830 | 0.0605 | 11 |
| `a2_unif_256x256` | $256 \times 256$ | 256 | possible | SIMD faster | 1.53x [1.44x-1.64x] | 0.322 | 0.211 | 11 |
| `a3_unif_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 1.31x [1.04x-1.65x] | 1.333 | 0.902 | 5 |
| `a3_ties_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 1.95x [1.61x-2.36x] | 0.899 | 0.493 | 5 |
| `a3_geom_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.43x [2.15x-2.74x] | 5.348 | 1.970 | 5 |
| `a3_wide_250x1000` | $250 \times 1000$ | 1000 | possible | SIMD faster | 1.80x [1.52x-2.14x] | 0.349 | 0.192 | 5 |
| `a3_tall_1000x250` | $1000 \times 250$ | 1000 | possible | SIMD faster | 1.51x [1.35x-1.69x] | 0.470 | 0.306 | 5 |
| `a3_unif_1000x1000` | $1000 \times 1000$ | 1000 | possible | SIMD faster | 1.46x [1.36x-1.56x] | 5.996 | 4.325 | 5 |
| `a3_unif_2000x2000` | $2000 \times 2000$ | 2000 | possible | SIMD faster | 1.31x [1.15x-1.49x] | 35.681 | 24.044 | 5 |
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
| PMAD base (`G = 10, I = 2`) | 1 (11) | 0.416 (0.0350) | 0.117 (0.0096) | 1.088 (0.0925) | 917.6 (17.0) [8/11] | 749.3 (67.8) [11/11] | 1667.7 (186.1) [11/11] | **773.7x** | **1672.1x** | **3394.2x** |
| PMAD small & medium (`I <= 10`) | 6 (66) | 101.010 (9.164) | 98.459 (8.924) | 400.996 (36.179) [2/6] | 15687.3 (1500.7) [9/66] | 12846.5 (1173.9) [27/66] | 16124.5 (1464.6) [23/66] | **421.6x** [76.0x-2339.1x] | **307.5x** [80.8x-1170.6x] | **429.8x** [87.3x-2114.7x] |
| PMAD large (`I = 12`) | 2 (10) | 313.010 (62.541) | 309.062 (61.698) | skip (>250k) | 2502.8 (500.5) [0/10] | 2546.3 (508.4) [0/10] | 2781.3 (556.1) [0/10] | **8.6x** [0.1x-981.2x] | **8.7x** [0.1x-885.9x] | **9.5x** [0.1x-707.3x] |
| Random-weight MAD controls (`I <= 12`) | 4 (44) | 5.076 (0.462) | 4.276 (0.388) | 299.508 (27.275) | 2236.0 (263.5) [39/44] | 3929.8 (376.8) [35/44] | 5168.0 (520.9) [34/44] | **118.4x** [20.0x-700.3x] | **584.1x** [263.4x-1295.2x] | **1167.3x** [527.7x-2582.1x] |
| **All 13 combinatorial MAD families** | 13 (131) | 419.513 (72.201) | 411.915 (71.020) | 701.593 (63.547) [7/13] | 21343.7 (2281.7) [56/131] | 20072.1 (2127.0) [73/131] | 25741.5 (2727.8) [68/131] | **164.1x** [52.3x-514.9x] | **246.6x** [83.6x-727.1x] | **381.2x** [111.5x-1302.9x] |
<!-- END GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->

### 8.2 Full 13-Family Combinatorial MAD Pipeline Comparison

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
| Problem ID | $G \times I \times T$ | $\lambda$ | Auto Strategy | Auto Med (ms) | DP Med (ms) | DFS Med (ms) | MILP Go 250 ms | In-Process CBC 250 ms | Python PuLP+CBC 250 ms | Trial 0 Obj | Parity |
| :--- | :---: | ---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `pmad_base_g10_i2` | $10 \times 2 \times 6$ | 1.00 | `DP` | 0.0350 | 0.0096 | 0.0925 | 16.95 (8/11 opt) | 67.80 (`Optimal`) | 186.14 (`Optimal`) | 24137.0 | `OK` |
| `pmad_g6_i6_lam025` | $6 \times 6 \times 6$ | 0.25 | `DP` | 0.112 | 0.0892 | 27.154 | 250.03 (5/11 opt) | 105.25 (`Optimal`) | 179.97 (`Optimal`) | 13259.5 | `OK` |
| `pmad_g6_i10_lam10` | $6 \times 10 \times 6$ | 1.00 | `DP` | 2.945 | 2.930 | skip (>250k) | 250.09 (`TimeLimit`) | 252.21 (1/11 opt) | 276.51 (`TimeLimit`) | 14018.0 | `OK` |
| `pmad_g6_i12_lam025` | $6 \times 12 \times 6$ | 0.25 | `DP` | 19.968 | 19.762 | skip (>250k) | 250.16 (`TimeLimit`) | 251.72 (`TimeLimit`) | 268.29 (`TimeLimit`) | 9787.0 | `OK` |
| `pmad_g10_i4_lam025` | $10 \times 4 \times 6$ | 0.25 | `DP` | 0.0646 | 0.0336 | 9.025 | 250.06 (4/11 opt) | 56.25 (`Optimal`) | 154.94 (`Optimal`) | 23954.0 | `OK` |
| `pmad_g10_i8_lam10` | $10 \times 8 \times 6$ | 1.00 | `DP` | 0.785 | 0.742 | skip (>250k) | 250.10 (`TimeLimit`) | 253.21 (3/11 opt) | 282.78 (`TimeLimit`) | 21928.0 | `OK` |
| `pmad_g10_i10_lam025` | $10 \times 10 \times 6$ | 0.25 | `DP` | 4.947 | 4.859 | skip (>250k) | 250.22 (`TimeLimit`) | 252.77 (1/11 opt) | 282.94 (1/11 opt) | 22570.0 | `OK` |
| `pmad_g20_i6_lam10` | $20 \times 6 \times 6$ | 1.00 | `DP` | 0.309 | 0.270 | skip (>250k) | 250.19 (`TimeLimit`) | 254.20 (`TimeLimit`) | 287.47 (`TimeLimit`) | 43530.0 | `OK` |
| `pmad_g20_i12_lam10` | $20 \times 12 \times 6$ | 1.00 | `DP` | 42.572 | 41.936 | skip (>250k) | 250.33 (`TimeLimit`) | 256.71 (`TimeLimit`) | 287.84 (`TimeLimit`) | 38256.0 | `OK` |
| `mad_comb_rand_g2_i4` | $2 \times 4 \times 6$ | 0.00 | `BruteForce` | 0.0175 | 0.0040 | 0.0022 | 0.53 (`Optimal`) | 11.12 (`Optimal`) | 36.37 (`Optimal`) | 4601.0 | `OK` |
| `mad_comb_rand_g2_i8` | $2 \times 8 \times 6$ | 0.00 | `BruteForce` | 0.0398 | 0.0321 | 0.0187 | 3.12 (`Optimal`) | 12.72 (`Optimal`) | 48.02 (`Optimal`) | 5975.0 | `OK` |
| `mad_comb_rand_g3_i9` | $3 \times 9 \times 6$ | 0.00 | `DP` | 0.0665 | 0.0436 | 0.252 | 18.11 (`Optimal`) | 102.02 (`Optimal`) | 172.16 (`Optimal`) | 7720.0 | `OK` |
| `mad_comb_rand_g4_i12` | $4 \times 12 \times 6$ | 0.00 | `DP` | 0.339 | 0.309 | 27.002 | 241.76 (6/11 opt) | 250.97 (2/11 opt) | 264.40 (1/11 opt) | 7905.0 | `OK` |
<!-- END GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
