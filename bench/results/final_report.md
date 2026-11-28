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
- **Unified telemetry source**: fingerprint `67dfb84f4bd132fc` (commit `271582b0956953eaa9e86bc3940853aca5bbc640`), Go toolchains default `go1.27.3-X:nodwarf5` and SIMD `go1.27.3-X:simd`, Linux kernel `6.18.64-gentoo-r1-x86_64`; the documentation gate rejects any telemetry file whose commit, fingerprint, toolchain SIMD mode, or kernel differs.
- **CPU affinity**: goblin `12`; Python + CBC `12`; Python + SciPy `12`.
- **Python MILP reference**: PuLP `4.2.0`, `CBC devel (git:c1c171ec)` (`cbc`, SHA-256 `0be2af228dd0056d`, `ratioGap=1e-6`, `allowableGap=1e-6`).
- **Python LSAP reference**: SciPy `1.18.1` (`scipy.optimize.linear_sum_assignment`, C++ `rectangular_lsap`), NumPy `2.5.4`.
- **CBC subprocess spawn floor**: 7.43 ms median on a 1-variable MILP and 7.27 ms median on a 1-variable LP (measured separately for provenance; summary tables report unadjusted wall times and paired ratios without floor subtraction).
- **goblin `WithCBC()` backend**: COIN-OR CBC/CLP `devel` (commit `c1c171ec`, vendored in `third_party/Cbc` and built with `-O3 -DNDEBUG`), linked in-process through `cgo` when built with `-tags cbc` (`gb.WithCBC()`). Both Python `PuLP + CBC` and in-process `BackendCBC` run the same `c1c171ec` solver stack at matching `1e-6` relative and absolute MIP gap tolerances; untouched default settings map `MaxCutPasses` to `passC = 30` and `MaxNodes` to unlimited on `BackendCBC`, while honoring explicit `WithMaxNodes` and `WithMaxCutPasses` overrides.
<!-- END GENERATED:PROVENANCE -->

## 2. Aggregate Workload Tier Summary

Tier 1 micro-models are dominated by Python subprocess spawn overhead, and the planted-gap MAD family is constructed so that root heuristics close the gap without branching; the bold row isolates solver-dominated Tier 2 and Tier 3 non-planted MILPs across paired trial instances.

<!-- BEGIN GENERATED:TIER_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `Py / Go` GeoMean [Clustered 95% CI] | Pooled Trial `Py / Go` | Equal-Family `Go / CBC` | `Go` Trial (Med) Sum (ms) | `CBC` Trial (Med) Sum (ms) | `Py` Trial (Med) Sum (ms) | Per-Instance `Py / Go` Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Canonical micro-models (`N <= 26`, spawn-dominated) | 10 (110) | **351.33x** [156.33x-789.55x] | 351.33x | 0.05x | 10.1 (0.9) | 158.5 (14.9) | 1195.1 (111.1) | 527.54x [34.43x-1268.05x] |
| Tier 2: Target p90 MILPs (`30 <= N <= 84`) | 13 (143) | **19.43x** [11.81x-31.96x] | 19.43x | 0.18x | 578.3 (38.0) | 1814.1 (162.7) | 4663.0 (451.8) | 23.85x [1.30x-115.20x] |
| Tier 3: Large tail MILPs (`145 <= N <= 4036`) | 8 (40) | **9.88x** [4.67x-20.88x] | 9.88x | 0.27x | 937.8 (176.1) | 2634.6 (539.1) | 6613.8 (1130.9) | 9.50x [1.09x-58.89x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **12.36x** [7.43x-20.56x] | 13.57x | 0.22x | 1175.5 (162.9) | 3058.1 (399.4) | 7257.9 (1049.8) | 12.95x [1.30x-115.20x] |
| Tier 3 non-MAD MILPs | 4 (20) | **7.44x** [1.36x-40.71x] | 7.44x | 0.30x | 606.5 (125.8) | 1306.8 (242.1) | 2985.0 (632.9) | 6.28x [1.43x-58.89x] |
| Planted-gap MAD family (zero root LP gap by design) | 8 (64) | **26.37x** [12.14x-57.29x] | 34.27x | 0.18x | 341.9 (51.2) | 1403.6 (303.5) | 4132.6 (543.5) | 36.33x [1.09x-159.00x] |
| Random-weight MAD (negative controls) | 3 (33) | **16.33x** [0.73x-363.82x] | 16.33x | 0.19x | 337.9 (22.5) | 1004.2 (101.1) | 2393.9 (264.1) | 13.80x [1.30x-121.90x] |
| All non-planted families (Tiers 1-3) | 23 (229) | **48.61x** [20.61x-114.66x] | 59.18x | 0.12x | 1184.2 (163.7) | 3203.5 (413.1) | 8339.3 (1150.4) | 41.87x [1.30x-1268.05x] |
| All 31 synthetic corpus families | 31 (293) | **41.51x** [21.62x-79.71x] | 52.52x | 0.14x | 1526.1 (214.9) | 4607.2 (716.6) | 12471.9 (1693.8) | 40.53x [1.09x-1268.05x] |
<!-- END GENERATED:TIER_SUMMARY_TABLE -->

### 2.1 Pure-Go vs. In-Process C++ CBC Aggregate Summary

Comparing `BackendGo` directly against in-process `BackendCBC` removes Python MPS formatting and subprocess spawn overhead across the same five workload subsets:

<!-- BEGIN GENERATED:CBC_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `BackendCBC / BackendGo` Total [Clustered 95% CI] | Equal-Family `BackendCBC / BackendGo` Solve [Clustered 95% CI] | `BackendGo` Trial (Med) Sum (ms) | `BackendCBC` Trial (Med) Sum (ms) | Per-Instance `CBC / Go` Total Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Micro-models (`N <= 26`) | 10 (110) | **18.45x** [8.14x-41.81x] | **39.98x** [12.93x-123.63x] | 10.1 (0.9) | 158.5 (14.9) | 14.29x [3.48x-152.66x] |
| Tier 2: Medium MILPs (`30 <= N <= 84`) | 13 (143) | **5.57x** [4.11x-7.56x] | **6.24x** [4.34x-8.98x] | 578.3 (38.0) | 1814.1 (162.7) | 5.77x [0.55x-44.87x] |
| Tier 3: Large MILPs (`145 <= N <= 4036`) | 8 (40) | **3.75x** [2.09x-6.73x] | **4.12x** [2.21x-7.69x] | 937.8 (176.1) | 2634.6 (539.1) | 3.62x [0.40x-13.30x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **4.59x** [3.14x-6.70x] | **4.87x** [3.21x-7.39x] | 1175.5 (162.9) | 3058.1 (399.4) | 5.08x [0.55x-44.87x] |
| All 31 synthetic families | 31 (293) | **7.40x** [5.09x-10.77x] | **10.21x** [6.10x-17.07x] | 1526.1 (214.9) | 4607.2 (716.6) | 7.37x [0.40x-152.66x] |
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
| `t1_std_lp` | 3 | 3 | **894.4x** [661.9x-1075.3x] | 0.01 | 7.62 | 0.00 | 7.55 | 0.005 | 0.074 | `OK` |
| `t1_std_lp_max` | 3 | 3 | **926.5x** [573.8x-1268.1x] | 0.01 | 6.98 | 0.00 | 6.91 | 0.004 | 0.062 | `OK` |
| `t1_std_mip` | 3 | 3 | **973.3x** [796.8x-1160.0x] | 0.01 | 8.44 | 0.00 | 8.37 | 0.003 | 0.074 | `OK` |
| `t1_mip_float_obj` | 3 | 3 | **988.7x** [434.2x-1255.1x] | 0.01 | 8.03 | 0.00 | 7.97 | 0.003 | 0.070 | `OK` |
| `t1_whiskas` | 6 | 5 | **446.4x** [335.2x-562.1x] | 0.02 | 7.66 | 0.01 | 7.56 | 0.009 | 0.103 | `OK` |
| `t1_furniture` | 2 | 3 | **245.3x** [71.3x-595.2x] | 0.03 | 8.88 | 0.02 | 8.81 | 0.006 | 0.070 | `OK` |
| `t1_knapsack_12` | 12 | 3 | **75.6x** [34.4x-187.3x] | 0.15 | 10.00 | 0.14 | 9.89 | 0.018 | 0.108 | `OK` |
| `t1_infeasible_mip` | 2 | 1 | **712.9x** [314.7x-1220.6x] | 0.01 | 6.86 | 0.00 | 6.81 | 0.007 | 0.057 | `OK` |
| `t1_mad_g2_i4` | 26 | 34 | **89.2x** [53.1x-159.0x] | 0.11 | 10.47 | 0.07 | 10.23 | 0.043 | 0.240 | `OK` |
| `t1_mad_rand_g2_i4` | 26 | 34 | **68.2x** [41.9x-121.9x] | 0.53 | 36.12 | 0.50 | 35.85 | 0.029 | 0.256 | `OK` |
| `t2_mkp_30` | 30 | 6 | **10.1x** [5.0x-15.1x] | 2.59 | 29.60 | 2.57 | 29.42 | 0.021 | 0.186 | `OK` |
| `t2_mkp_50` | 50 | 8 | **5.2x** [2.5x-30.9x] | 5.35 | 19.04 | 5.32 | 18.75 | 0.035 | 0.284 | `OK` |
| `t2_cflp_36` | 36 | 11 | **52.5x** [22.7x-115.2x] | 0.19 | 10.96 | 0.17 | 10.76 | 0.022 | 0.196 | `OK` |
| `t2_cflp_49` | 49 | 13 | **32.6x** [18.7x-94.7x] | 0.44 | 11.57 | 0.39 | 11.35 | 0.032 | 0.231 | `OK` |
| `t2_gap_45` | 45 | 13 | **19.5x** [4.5x-71.9x] | 0.91 | 16.22 | 0.89 | 16.00 | 0.027 | 0.226 | `OK` |
| `t2_lotsizing_48` | 48 | 32 | **11.3x** [5.0x-27.0x] | 4.28 | 73.55 | 4.20 | 73.30 | 0.038 | 0.257 | `OK` |
| `t2_binpack_44` | 44 | 14 | **13.5x** [5.6x-24.7x] | 1.13 | 15.36 | 1.10 | 15.13 | 0.024 | 0.224 | `OK` |
| `t2_setcover_50` | 50 | 20 | **36.5x** [5.7x-79.0x] | 0.26 | 12.54 | 0.18 | 12.19 | 0.081 | 0.340 | `OK` |
| `t2_mad_g2_i8` | 34 | 38 | **59.1x** [41.7x-68.1x] | 0.18 | 10.76 | 0.14 | 10.43 | 0.037 | 0.318 | `OK` |
| `t2_mad_g3_i9` | 54 | 54 | **48.4x** [31.4x-68.3x] | 0.25 | 11.66 | 0.16 | 11.20 | 0.057 | 0.456 | `OK` |
| `t2_mad_g4_i12` | 84 | 72 | **31.1x** [28.4x-36.8x] | 0.42 | 12.59 | 0.32 | 11.91 | 0.088 | 0.655 | `OK` |
| `t2_mad_rand_g2_i8` | 34 | 38 | **9.4x** [3.5x-25.0x] | 3.72 | 51.28 | 3.65 | 50.97 | 0.047 | 0.323 | `OK` |
| `t2_mad_rand_g3_i9` | 54 | 54 | **6.8x** [1.3x-28.6x] | 18.25 | 176.72 | 18.17 | 176.24 | 0.071 | 0.469 | `OK` |
| `t3_mkp_200` | 200 | 8 | **4.7x** [3.2x-7.7x] | 24.77 | 120.21 | 24.68 | 119.59 | 0.088 | 0.657 | `OK` |
| `t3_cflp_300` | 300 | 34 | **30.1x** [7.4x-58.9x] | 6.82 | 261.68 | 6.70 | 260.70 | 0.121 | 0.972 | `OK` |
| `t3_lotsizing_504` | 504 | 336 | **2.5x** [1.4x-4.4x] | 85.92 | 166.00 | 85.65 | 163.87 | 0.270 | 2.063 | `OK` |
| `t3_sched_1000` | 1000 | 100 | **8.8x** [4.1x-15.1x] | 8.30 | 85.05 | 7.96 | 82.08 | 0.337 | 2.885 | `OK` |
| `t3_mad_g5_i20` | 145 | 95 | **29.9x** [22.9x-34.6x] | 0.63 | 19.58 | 0.47 | 18.43 | 0.160 | 1.086 | `OK` |
| `t3_mad_g6_i30` | 234 | 120 | **17.5x** [10.9x-22.8x] | 1.12 | 20.01 | 0.87 | 18.13 | 0.238 | 1.806 | `OK` |
| `t3_mad_g10_i100` | 1090 | 250 | **5.7x** [1.1x-15.3x] | 9.35 | 65.55 | 8.08 | 56.58 | 1.176 | 8.719 | `OK` |
| `t3_mad_g4_i1000` | 4036 | 1060 | **10.0x** [4.3x-24.3x] | 39.16 | 392.85 | 31.76 | 355.35 | 5.031 | 37.813 | `OK` |
<!-- END GENERATED:FULL_PIPELINE_TABLE -->

## 4. Scalar vs. `GOEXPERIMENT=simd` Build

Ratios are geometric means of per-trial `scalar / SIMD` solve times over the same instances, with 95% t-intervals on the log ratios. "Reachable" is a necessary condition only: the AVX2 `Dot64`/`Axpy64`/`Scale64` paths need a slice of length at least 32, which requires `n + m >= 32`.

<!-- BEGIN GENERATED:SIMD_SUMMARY -->
- **Negative controls** (`n + m < 32`, no AVX2 kernel can run): 3 of 8 have a 95% interval excluding 1. Observed shifts on these micro-models reflect binary code layout and run-to-run variance under `GOEXPERIMENT=simd`, not vector execution.
- **Instances where AVX2 can run**: 5 faster, 0 slower, 18 with no detectable effect, out of 23.
<!-- END GENERATED:SIMD_SUMMARY -->

<!-- BEGIN GENERATED:SIMD_EFFECT_TABLE -->
| Problem ID | `n + m` | AVX2 `Dot64`/`Axpy64` reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `t1_std_lp` | 6 | no (control) | identical source | 0.98x [0.87x-1.10x] | 0.004 | 0.004 | 11 |
| `t1_std_lp_max` | 6 | no (control) | identical source | 0.89x [0.76x-1.04x] | 0.003 | 0.004 | 11 |
| `t1_std_mip` | 6 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.96x [0.94x-0.98x] | 0.005 | 0.005 | 11 |
| `t1_mip_float_obj` | 6 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.87x [0.78x-0.97x] | 0.004 | 0.004 | 11 |
| `t1_whiskas` | 11 | no (control) | identical source | 1.00x [0.81x-1.23x] | 0.007 | 0.007 | 11 |
| `t1_furniture` | 5 | no (control) | identical source | 1.10x [0.99x-1.23x] | 0.021 | 0.018 | 11 |
| `t1_knapsack_12` | 15 | no (control) | identical source | 1.00x [0.98x-1.02x] | 0.138 | 0.136 | 11 |
| `t1_infeasible_mip` | 3 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.89x [0.84x-0.94x] | 0.000 | 0.000 | 11 |
| `t1_mad_g2_i4` | 60 | possible | no detectable effect | 1.07x [0.85x-1.34x] | 0.070 | 0.064 | 11 |
| `t1_mad_rand_g2_i4` | 60 | possible | no detectable effect | 0.98x [0.96x-1.00x] | 0.496 | 0.490 | 11 |
| `t2_mkp_30` | 36 | possible | no detectable effect | 1.00x [0.97x-1.02x] | 2.570 | 2.566 | 11 |
| `t2_mkp_50` | 58 | possible | no detectable effect | 1.00x [0.99x-1.01x] | 5.315 | 5.466 | 11 |
| `t2_cflp_36` | 47 | possible | no detectable effect | 1.06x [0.97x-1.15x] | 0.167 | 0.161 | 11 |
| `t2_cflp_49` | 62 | possible | no detectable effect | 1.01x [0.99x-1.03x] | 0.393 | 0.368 | 11 |
| `t2_gap_45` | 58 | possible | no detectable effect | 1.01x [0.98x-1.04x] | 0.889 | 0.918 | 11 |
| `t2_lotsizing_48` | 80 | possible | no detectable effect | 1.03x [0.98x-1.08x] | 4.202 | 4.205 | 11 |
| `t2_binpack_44` | 58 | possible | SIMD faster | 1.03x [1.02x-1.05x] | 1.103 | 1.044 | 11 |
| `t2_setcover_50` | 70 | possible | no detectable effect | 1.09x [0.98x-1.21x] | 0.184 | 0.158 | 11 |
| `t2_mad_g2_i8` | 72 | possible | no detectable effect | 1.05x [0.99x-1.11x] | 0.142 | 0.138 | 11 |
| `t2_mad_g3_i9` | 108 | possible | no detectable effect | 1.14x [1.00x-1.31x] | 0.161 | 0.132 | 11 |
| `t2_mad_g4_i12` | 156 | possible | no detectable effect | 1.01x [0.97x-1.05x] | 0.324 | 0.315 | 11 |
| `t2_mad_rand_g2_i8` | 72 | possible | no detectable effect | 1.06x [1.00x-1.12x] | 3.650 | 3.108 | 11 |
| `t2_mad_rand_g3_i9` | 108 | possible | SIMD faster | 1.02x [1.00x-1.03x] | 18.172 | 18.098 | 11 |
| `t3_mkp_200` | 208 | possible | SIMD faster | 1.03x [1.00x-1.06x] | 24.678 | 23.420 | 5 |
| `t3_cflp_300` | 334 | possible | no detectable effect | 1.06x [0.91x-1.23x] | 6.700 | 7.570 | 5 |
| `t3_lotsizing_504` | 840 | possible | SIMD faster | 1.03x [1.01x-1.04x] | 85.652 | 83.913 | 5 |
| `t3_sched_1000` | 1100 | possible | no detectable effect | 0.97x [0.81x-1.17x] | 7.957 | 8.309 | 5 |
| `t3_mad_g5_i20` | 240 | possible | no detectable effect | 1.01x [0.92x-1.10x] | 0.469 | 0.458 | 5 |
| `t3_mad_g6_i30` | 354 | possible | no detectable effect | 0.98x [0.86x-1.12x] | 0.871 | 0.866 | 5 |
| `t3_mad_g10_i100` | 1340 | possible | no detectable effect | 0.99x [0.96x-1.02x] | 8.079 | 7.914 | 5 |
| `t3_mad_g4_i1000` | 5096 | possible | SIMD faster | 1.09x [1.03x-1.15x] | 31.755 | 29.592 | 5 |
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
| `t1_whiskas` | **0.01** (1 / 0) | 0.01 (1 / 0) | 0.01 (1) | 0.01 (1) | 0.004 | 0.52 | 0.52 |
| `t1_furniture` | **0.02** (1 / 0) | 0.01 (1 / 0) | 0.02 (1) | 0.01 (1) | 0.003 | 1075.00 | 1075.00 |
| `t1_knapsack_12` | **0.14** (1 / 8) | 0.14 (2 / 8) | 0.21 (18) | 0.31 (35) | 0.010 | 513.24 | 578.65 |
| `t1_infeasible_mip` | **0.00** (0 / 0) | 0.00 (0 / 0) | 0.00 (0) | 0.00 (0) | 0.002 | 0.00 | 1.50 |
| `t1_mad_g2_i4` | **0.07** (1 / 0) | 0.04 (1 / 0) | 0.05 (1) | 0.57 (4) | 0.089 | 2400.00 | 2400.00 |
| `t1_mad_rand_g2_i4` | **0.50** (2 / 0) | 0.62 (12 / 0) | 0.60 (12) | 0.85 (109) | 0.109 | 4601.00 | 4257.00 |
| `t2_mkp_30` | **2.57** (5 / 9) | 3.52 (40 / 9) | 1.26 (51) | 1.15 (61) | 0.030 | 1917.24 | 1966.92 |
| `t2_mkp_50` | **5.32** (1 / 4) | 15.70 (2 / 4) | 6.09 (118) | 5.54 (111) | 0.051 | 2620.01 | 2648.37 |
| `t2_cflp_36` | **0.17** (1 / 2) | 0.26 (3 / 2) | 0.19 (7) | 0.20 (7) | 0.030 | 801.17 | 781.97 |
| `t2_cflp_49` | **0.39** (1 / 10) | 0.72 (4 / 10) | 0.39 (9) | 0.34 (9) | 0.040 | 909.02 | 827.30 |
| `t2_gap_45` | **0.89** (1 / 9) | 0.43 (1 / 9) | 1.90 (41) | 2.28 (60) | 0.030 | 195.18 | 178.04 |
| `t2_lotsizing_48` | **4.20** (2 / 37) | 7.57 (25 / 37) | 4.33 (162) | 3.95 (199) | 0.066 | 2245.81 | 2052.34 |
| `t2_binpack_44` | **1.10** (2 / 6) | 1.66 (5 / 6) | 9.91 (772) | 31.19 (1941) | 0.029 | 30.32 | 29.30 |
| `t2_setcover_50` | **0.18** (1 / 6) | 0.41 (2 / 6) | 0.74 (6) | 0.71 (6) | 0.034 | 58.10 | 56.84 |
| `t2_mad_g2_i8` | **0.14** (1 / 0) | 0.97 (8 / 0) | 0.82 (8) | 0.82 (9) | 0.114 | 2400.00 | 2400.00 |
| `t2_mad_g3_i9` | **0.16** (1 / 0) | 0.14 (2 / 0) | 0.14 (2) | 3.03 (13) | 0.280 | 4800.00 | 4800.00 |
| `t2_mad_g4_i12` | **0.32** (1 / 0) | 3.66 (22 / 0) | 3.28 (22) | 6.00 (23) | 0.376 | 8000.00 | 8000.00 |
| `t2_mad_rand_g2_i8` | **3.65** (43 / 0) | 3.28 (112 / 0) | 3.21 (112) | 4.30 (45) | 0.170 | 5975.00 | 5894.00 |
| `t2_mad_rand_g3_i9` | **18.17** (196 / 0) | 34.81 (188 / 0) | 34.80 (188) | 91.11 (682) | 0.302 | 7720.00 | 6060.00 |
| `t3_mkp_200` | **24.68** (250 / 14) | 116.53 (1135 / 16) | 237.57 (5000, `NodeLimit`) | 219.70 (5000, `NodeLimit`) | 0.143 | 12906.80 | 12955.46 |
| `t3_cflp_300` | **6.70** (1 / 28) | 20.31 (54 / 34) | 9.68 (116) | 9.92 (118) | 0.190 | 2187.30 | 2081.53 |
| `t3_lotsizing_504` | **85.65** (2 / 206) | 127.67 (376 / 206) | 250.02 (2664, `TimeLimit`) | 250.05 (2716, `TimeLimit`) | 0.772 | 13120.44 | 10518.99 |
| `t3_sched_1000` | **7.96** (31 / 55) | 30.13 (87 / 53) | 250.03 (1619, `TimeLimit`) | 250.02 (1640, `TimeLimit`) | 0.263 | 46818.28 | 46971.09 |
| `t3_mad_g5_i20` | **0.47** (1 / 0) | 3.65 (17 / 0) | 2.98 (17) | 0.55 (1) | 0.697 | 12000.00 | 12000.00 |
| `t3_mad_g6_i30` | **0.87** (1 / 0) | 9.46 (58 / 0) | 8.82 (58) | 14.96 (74) | 1.852 | 16800.00 | 16800.00 |
| `t3_mad_g10_i100` | **8.08** (2 / 0) | 23.43 (25 / 0) | 21.00 (25) | 250.30 (153, `TimeLimit`) | 2.882 | 88000.00 | 88000.00 |
| `t3_mad_g4_i1000` | **31.76** (1 / 0) | 34.62 (2 / 0) | 32.44 (2) | 250.27 (9, `TimeLimit`) | 59.893 | 208000.00 | 208000.00 |
<!-- END GENERATED:FULL_CHECKPOINT_TABLE -->

## 6. Linear Sum Assignment (`goblin/assign` vs. `scipy.optimize.linear_sum_assignment`)

The 22-family synthetic Linear Sum Assignment corpus (`testdata/assign_corpus/manifest.json`; 11 randomized trials per family for Tiers 1-2 and 5 for Tier 3, 200 instances in total) compares pure-Go `assign.LinearSumFlat` against SciPy's C++ `rectangular_lsap` extension in warm state on bit-identical `float64` cost matrices, timing `linear_sum_assignment` without post-solve NumPy array gather overhead.

### 6.1 Aggregate LSAP Tier Summary

<!-- BEGIN GENERATED:ASSIGN_TIER_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `SciPy Solve / goblin` GeoMean [Clustered 95% CI] | Pooled Trial `SciPy Solve / goblin` | Equal-Family `SciPy Total / goblin` | `goblin` Solve Trial (Med) Sum (ms) | SciPy Solve Trial (Med) Sum (ms) | Per-Instance `SciPy Solve / goblin` Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Micro/Small (`N <= 32`) | 6 (66) | **1.53x** [1.24x-1.89x] | 1.53x | 4.62x | 0.222 (0.0198) | 0.333 (0.0304) | 1.54x [0.98x-2.64x] |
| Tier 2: Medium / Target p90 (`64 <= N <= 256`) | 9 (99) | **2.90x** [1.79x-4.68x] | 2.90x | 2.92x | 9.929 (0.852) | 34.104 (3.103) | 2.56x [0.20x-15.94x] |
| Tier 3: Large Tail (`500 <= N <= 2000`) | 7 (35) | **2.87x** [1.88x-4.40x] | 2.87x | 3.65x | 237.992 (45.979) | 997.522 (197.566) | 2.52x [1.56x-6.06x] |
| Square families ($m = n$) | 16 (146) | **2.72x** [1.99x-3.71x] | 2.65x | 3.80x | 243.180 (45.965) | 1020.523 (198.661) | 2.29x [0.20x-15.94x] |
| Rectangular families ($m \neq n$, wide and tall) | 6 (54) | **1.80x** [1.30x-2.50x] | 1.68x | 2.97x | 4.963 (0.885) | 11.437 (2.038) | 1.90x [0.99x-2.65x] |
| Degenerate / structured (ties, rank-1, geometric, sparse) | 7 (65) | **2.27x** [1.14x-4.52x] | 2.40x | 2.86x | 37.092 (6.511) | 68.635 (11.497) | 1.81x [0.98x-15.94x] |
| **All 22 synthetic LSAP families** | 22 (200) | **2.43x** [1.90x-3.10x] | 2.34x | 3.55x | 248.143 (46.851) | 1031.959 (200.699) | 2.06x [0.20x-15.94x] |
<!-- END GENERATED:ASSIGN_TIER_SUMMARY_TABLE -->

### 6.2 Full 22-Family LSAP Pipeline Comparison

<!-- BEGIN GENERATED:ASSIGN_PIPELINE_TABLE -->
| Problem ID | Shape ($m \times n$) | Family | Paired `SciPy Solve / goblin` | GoSolve Med (ms) | SciPySolve Med (ms) | GoTotal Med (ms) | SciPyTotal Med (ms) | Go Solve Mean $\pm$ SD (ms) | SciPy Solve Mean $\pm$ SD (ms) | Trial 0 Obj | Parity |
| :--- | :---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `a1_canon_4x4` | $4 \times 4$ | `canonical` | **2.03x** | 0.0005 | 0.0009 | 0.0006 | 0.0119 | $0.0005 \pm 0.0001$ | $0.0010 \pm 0.0002$ | 275.00 | `OK` |
| `a1_unif_10x10` | $10 \times 10$ | `uniform` | **1.47x** | 0.0016 | 0.0025 | 0.0020 | 0.0109 | $0.0017 \pm 0.0004$ | $0.0025 \pm 0.0005$ | 18107.93 | `OK` |
| `a1_ties_20x20` | $20 \times 20$ | `integer_ties` | **1.69x** | 0.0037 | 0.0065 | 0.0056 | 0.0163 | $0.0039 \pm 0.0012$ | $0.0065 \pm 0.0018$ | 4.00 | `OK` |
| `a1_wide_16x32` | $16 \times 32$ | `wide` | **1.22x** | 0.0036 | 0.0042 | 0.0051 | 0.0150 | $0.0035 \pm 0.0006$ | $0.0042 \pm 0.0008$ | 5044.66 | `OK` |
| `a1_tall_32x16` | $32 \times 16$ | `tall` | **1.23x** | 0.0036 | 0.0046 | 0.0052 | 0.0158 | $0.0039 \pm 0.0009$ | $0.0047 \pm 0.0009$ | 2840.65 | `OK` |
| `a1_sparse_24x24` | $24 \times 24$ | `sparse` | **1.70x** | 0.0068 | 0.0116 | 0.0121 | 0.0340 | $0.0068 \pm 0.0018$ | $0.0114 \pm 0.0019$ | 2261.00 | `OK` |
| `a2_unif_64x64` | $64 \times 64$ | `uniform` | **2.12x** | 0.0307 | 0.0756 | 0.0374 | 0.102 | $0.0665 \pm 0.129$ | $0.0742 \pm 0.0117$ | 16825.55 | `OK` |
| `a2_unif_100x100` | $100 \times 100$ | `uniform` | **3.45x** | 0.0536 | 0.188 | 0.0718 | 0.242 | $0.0554 \pm 0.0124$ | $0.190 \pm 0.0297$ | 15794.03 | `OK` |
| `a2_ties_100x100` | $100 \times 100$ | `integer_ties` | **1.97x** | 0.0500 | 0.0994 | 0.0741 | 0.150 | $0.0516 \pm 0.0113$ | $0.101 \pm 0.0146$ | 1.00 | `OK` |
| `a2_geom_100x100` | $100 \times 100$ | `geometric` | **1.58x** | 0.148 | 0.227 | 0.164 | 0.265 | $0.157 \pm 0.0494$ | $0.242 \pm 0.0466$ | 610058.93 | `OK` |
| `a2_rank1_100x100` | $100 \times 100$ | `rank1` | **12.18x** | 0.0636 | 0.711 | 0.0805 | 0.791 | $0.0596 \pm 0.0104$ | $0.716 \pm 0.0236$ | 20173201.47 | `OK` |
| `a2_wide_80x200` | $80 \times 200$ | `wide` | **1.94x** | 0.0373 | 0.0722 | 0.0645 | 0.149 | $0.0390 \pm 0.0103$ | $0.0743 \pm 0.0083$ | 3410.92 | `OK` |
| `a2_tall_200x80` | $200 \times 80$ | `tall` | **1.98x** | 0.0406 | 0.0823 | 0.0668 | 0.159 | $0.0428 \pm 0.0099$ | $0.0832 \pm 0.0070$ | 4329.48 | `OK` |
| `a2_max_128x128` | $128 \times 128$ | `maximize` | **3.51x** | 0.0840 | 0.298 | 0.109 | 0.377 | $0.0849 \pm 0.0105$ | $0.298 \pm 0.0375$ | 1233885.41 | `OK` |
| `a2_unif_256x256` | $256 \times 256$ | `uniform` | **3.84x** | 0.345 | 1.350 | 0.453 | 1.755 | $0.345 \pm 0.0476$ | $1.321 \pm 0.129$ | 14858.73 | `OK` |
| `a3_unif_500x500` | $500 \times 500$ | `uniform` | **4.22x** | 1.270 | 5.507 | 2.019 | 8.588 | $1.327 \pm 0.135$ | $5.593 \pm 0.399$ | 16720.22 | `OK` |
| `a3_ties_500x500` | $500 \times 500$ | `integer_ties` | **1.71x** | 0.931 | 1.566 | 1.540 | 4.501 | $0.916 \pm 0.0472$ | $1.565 \pm 0.0469$ | 0.00 | `OK` |
| `a3_geom_500x500` | $500 \times 500$ | `geometric` | **1.69x** | 5.309 | 8.875 | 5.926 | 10.662 | $5.888 \pm 2.188$ | $9.791 \pm 3.109$ | 1396753.69 | `OK` |
| `a3_wide_250x1000` | $250 \times 1000$ | `wide` | **2.49x** | 0.357 | 0.854 | 0.754 | 4.059 | $0.358 \pm 0.0291$ | $0.891 \pm 0.0642$ | 2515.07 | `OK` |
| `a3_tall_1000x250` | $1000 \times 250$ | `tall` | **2.35x** | 0.443 | 1.021 | 1.025 | 4.127 | $0.439 \pm 0.0262$ | $1.030 \pm 0.0330$ | 2394.37 | `OK` |
| `a3_unif_1000x1000` | $1000 \times 1000$ | `uniform` | **4.87x** | 6.259 | 29.545 | 7.855 | 38.645 | $6.202 \pm 0.436$ | $30.237 \pm 2.460$ | 16203.23 | `OK` |
| `a3_unif_2000x2000` | $2000 \times 2000$ | `uniform` | **4.66x** | 31.410 | 150.199 | 42.520 | 195.709 | $32.469 \pm 4.939$ | $150.397 \pm 11.308$ | 16450.52 | `OK` |
<!-- END GENERATED:ASSIGN_PIPELINE_TABLE -->

### 6.3 LSAP Scalar vs. `GOEXPERIMENT=simd` (`AllAbsLE64`, `MinReducedSkip64`, `InitReducedRow64`, and `Min2ReducedRow64`)

<!-- BEGIN GENERATED:ASSIGN_SIMD_SUMMARY -->
- **Negative controls** (`max(rows, cols) < 32` with no `>= 8x8` tall transpose and either fused square `Minimize` non-sparse path or `rows * cols < 32`, so no AVX2 kernel runs): 1 of 3 have a 95% interval excluding 1.
- **Instances where AVX2 kernels run** (`max(rows, cols) >= 32`, tall `rows > cols` with `>= 8x8`, or fallback `AllAbsLE64`/`ValidateAndNegate64` at `rows * cols >= 32`): 17 faster, 0 slower, 2 with no detectable effect, out of 19.
<!-- END GENERATED:ASSIGN_SIMD_SUMMARY -->

<!-- BEGIN GENERATED:ASSIGN_SIMD_TABLE -->
| Problem ID | Shape ($m \times n$) | `max(m, n)` | AVX2 kernels reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | :---: | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `a1_canon_4x4` | $4 \times 4$ | 4 | no (control) | identical source | 0.99x [0.95x-1.04x] | 0.0005 | 0.0004 | 11 |
| `a1_unif_10x10` | $10 \times 10$ | 10 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.14x [1.11x-1.17x] | 0.0016 | 0.0015 | 11 |
| `a1_ties_20x20` | $20 \times 20$ | 20 | no (control) | identical source | 1.02x [0.88x-1.18x] | 0.0037 | 0.0037 | 11 |
| `a1_wide_16x32` | $16 \times 32$ | 32 | possible | SIMD faster | 1.16x [1.11x-1.21x] | 0.0036 | 0.0032 | 11 |
| `a1_tall_32x16` | $32 \times 16$ | 32 | possible | SIMD faster | 1.17x [1.12x-1.22x] | 0.0036 | 0.0031 | 11 |
| `a1_sparse_24x24` | $24 \times 24$ | 24 | possible | no detectable effect | 1.02x [1.00x-1.05x] | 0.0068 | 0.0064 | 11 |
| `a2_unif_64x64` | $64 \times 64$ | 64 | possible | no detectable effect | 1.68x [0.93x-3.05x] | 0.0307 | 0.0229 | 11 |
| `a2_unif_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.26x [1.19x-1.34x] | 0.0536 | 0.0435 | 11 |
| `a2_ties_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.81x [1.58x-2.08x] | 0.0500 | 0.0298 | 11 |
| `a2_geom_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.68x [1.64x-1.71x] | 0.148 | 0.0890 | 11 |
| `a2_rank1_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.20x [1.09x-1.32x] | 0.0636 | 0.0495 | 11 |
| `a2_wide_80x200` | $80 \times 200$ | 200 | possible | SIMD faster | 1.29x [1.04x-1.60x] | 0.0373 | 0.0290 | 11 |
| `a2_tall_200x80` | $200 \times 80$ | 200 | possible | SIMD faster | 1.30x [1.10x-1.53x] | 0.0406 | 0.0315 | 11 |
| `a2_max_128x128` | $128 \times 128$ | 128 | possible | SIMD faster | 1.42x [1.34x-1.50x] | 0.0840 | 0.0595 | 11 |
| `a2_unif_256x256` | $256 \times 256$ | 256 | possible | SIMD faster | 1.58x [1.51x-1.65x] | 0.345 | 0.208 | 11 |
| `a3_unif_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 1.67x [1.55x-1.81x] | 1.270 | 0.779 | 5 |
| `a3_ties_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.38x [2.21x-2.57x] | 0.931 | 0.377 | 5 |
| `a3_geom_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.50x [2.41x-2.58x] | 5.309 | 2.072 | 5 |
| `a3_wide_250x1000` | $250 \times 1000$ | 1000 | possible | SIMD faster | 1.70x [1.57x-1.85x] | 0.357 | 0.216 | 5 |
| `a3_tall_1000x250` | $1000 \times 250$ | 1000 | possible | SIMD faster | 1.58x [1.36x-1.82x] | 0.443 | 0.268 | 5 |
| `a3_unif_1000x1000` | $1000 \times 1000$ | 1000 | possible | SIMD faster | 1.68x [1.55x-1.83x] | 6.259 | 3.723 | 5 |
| `a3_unif_2000x2000` | $2000 \times 2000$ | 2000 | possible | SIMD faster | 1.45x [1.39x-1.50x] | 31.410 | 21.821 | 5 |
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
| PMAD base (`G = 10, I = 2`) | 1 (11) | 0.383 (0.0346) | 0.106 (0.0098) | 1.052 (0.0964) | 936.2 (17.1) [8/11] | 765.4 (68.3) [11/11] | 1694.1 (191.0) [11/11] | **845.5x** | **1814.2x** | **3641.6x** |
| PMAD small & medium (`I <= 10`) | 6 (66) | 104.408 (9.451) | 101.794 (9.253) | 413.694 (37.583) [2/6] | 15740.3 (1500.8) [9/66] | 12902.6 (1174.6) [27/66] | 16161.8 (1471.2) [23/66] | **410.5x** [73.4x-2296.5x] | **300.2x** [78.3x-1150.8x] | **418.4x** [83.9x-2086.1x] |
| PMAD large (`I = 12`) | 2 (10) | 321.186 (64.219) | 320.168 (63.849) | skip (>250k) | 2502.4 (500.5) [0/10] | 2547.8 (508.7) [0/10] | 2762.8 (552.3) [0/10] | **8.3x** [0.1x-978.9x] | **8.5x** [0.1x-861.5x] | **9.2x** [0.1x-693.1x] |
| Random-weight MAD controls (`I <= 12`) | 4 (44) | 5.198 (0.472) | 4.380 (0.398) | 309.986 (28.046) | 2263.2 (272.3) [38/44] | 3962.2 (378.0) [34/44] | 5155.1 (522.3) [34/44] | **120.0x** [21.0x-686.8x] | **583.7x** [268.2x-1270.3x] | **1134.7x** [516.7x-2492.1x] |
| **All 13 combinatorial MAD families** | 13 (131) | 431.175 (74.176) | 426.449 (73.510) | 724.733 (65.725) [7/13] | 21442.1 (2290.7) [55/131] | 20178.1 (2129.6) [72/131] | 25773.9 (2736.9) [68/131] | **163.3x** [51.9x-513.9x] | **244.5x** [82.2x-727.2x] | **373.4x** [108.4x-1287.0x] |
<!-- END GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->

### 8.2 Full 13-Family Combinatorial MAD Pipeline Comparison

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
| Problem ID | $G \times I \times T$ | $\lambda$ | Auto Strategy | Auto Med (ms) | DP Med (ms) | DFS Med (ms) | MILP Go 250 ms | In-Process CBC 250 ms | Python PuLP+CBC 250 ms | Trial 0 Obj | Parity |
| :--- | :---: | ---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `pmad_base_g10_i2` | $10 \times 2 \times 6$ | 1.00 | `DP` | 0.0346 | 0.0098 | 0.0964 | 17.11 (8/11 opt) | 68.33 (`Optimal`) | 191.05 (`Optimal`) | 24137.0 | `OK` |
| `pmad_g6_i6_lam025` | $6 \times 6 \times 6$ | 0.25 | `DP` | 0.117 | 0.0920 | 28.436 | 250.02 (5/11 opt) | 105.50 (`Optimal`) | 185.94 (`Optimal`) | 13259.5 | `OK` |
| `pmad_g6_i10_lam10` | $6 \times 10 \times 6$ | 1.00 | `DP` | 3.041 | 3.037 | skip (>250k) | 250.07 (`TimeLimit`) | 252.36 (1/11 opt) | 274.48 (`TimeLimit`) | 14018.0 | `OK` |
| `pmad_g6_i12_lam025` | $6 \times 12 \times 6$ | 0.25 | `DP` | 20.334 | 20.478 | skip (>250k) | 250.13 (`TimeLimit`) | 251.95 (`TimeLimit`) | 266.61 (`TimeLimit`) | 9787.0 | `OK` |
| `pmad_g10_i4_lam025` | $10 \times 4 \times 6$ | 0.25 | `DP` | 0.0663 | 0.0347 | 9.147 | 250.04 (4/11 opt) | 57.46 (`Optimal`) | 157.61 (`Optimal`) | 23954.0 | `OK` |
| `pmad_g10_i8_lam10` | $10 \times 8 \times 6$ | 1.00 | `DP` | 0.794 | 0.755 | skip (>250k) | 250.14 (`TimeLimit`) | 252.55 (3/11 opt) | 282.68 (`TimeLimit`) | 21928.0 | `OK` |
| `pmad_g10_i10_lam025` | $10 \times 10 \times 6$ | 0.25 | `DP` | 5.109 | 5.054 | skip (>250k) | 250.32 (`TimeLimit`) | 252.18 (1/11 opt) | 283.20 (1/11 opt) | 22570.0 | `OK` |
| `pmad_g20_i6_lam10` | $20 \times 6 \times 6$ | 1.00 | `DP` | 0.324 | 0.280 | skip (>250k) | 250.21 (`TimeLimit`) | 254.51 (`TimeLimit`) | 287.34 (`TimeLimit`) | 43530.0 | `OK` |
| `pmad_g20_i12_lam10` | $20 \times 12 \times 6$ | 1.00 | `DP` | 43.885 | 43.371 | skip (>250k) | 250.36 (`TimeLimit`) | 256.76 (`TimeLimit`) | 285.68 (`TimeLimit`) | 38256.0 | `OK` |
| `mad_comb_rand_g2_i4` | $2 \times 4 \times 6$ | 0.00 | `BruteForce` | 0.0173 | 0.0040 | 0.0023 | 0.54 (`Optimal`) | 11.21 (`Optimal`) | 36.43 (`Optimal`) | 4601.0 | `OK` |
| `mad_comb_rand_g2_i8` | $2 \times 8 \times 6$ | 0.00 | `BruteForce` | 0.0390 | 0.0325 | 0.0196 | 3.56 (`Optimal`) | 12.98 (`Optimal`) | 47.59 (`Optimal`) | 5975.0 | `OK` |
| `mad_comb_rand_g3_i9` | $3 \times 9 \times 6$ | 0.00 | `DP` | 0.0684 | 0.0450 | 0.261 | 18.17 (`Optimal`) | 102.69 (`Optimal`) | 174.36 (`Optimal`) | 7720.0 | `OK` |
| `mad_comb_rand_g4_i12` | $4 \times 12 \times 6$ | 0.00 | `DP` | 0.347 | 0.317 | 27.763 | 250.03 (5/11 opt) | 251.12 (1/11 opt) | 263.94 (1/11 opt) | 7905.0 | `OK` |
<!-- END GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
