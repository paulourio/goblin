# Benchmark Methodology and Corpus Results

The benchmark protocol below evaluates pure-Go `goblin` (`BackendGo`, zero `cgo` by default), Python `PuLP` driving the `COIN-OR CBC` (`c1c171ec`) command-line binary, and `goblin (CBC)` (`BackendCBC`, built with `-tags cbc`), which calls the same `c1c171ec` CBC/CLP stack in-process through `cgo`. Every timing and binary-size measurement in this document comes from a generated block rendered by [`bench/docgen.go`](../bench/docgen.go) from the JSON telemetry in `bench/results/`; the prose contains no hardcoded timings. The test [`doc_sync_test.go`](../doc_sync_test.go) fails `go test ./...` when a block drifts from the telemetry, when a parity check fails, or when any of the ten telemetry files lacks uniform git, source-fingerprint, and host-kernel provenance.

---

## 1. Environment, Provenance, and Protocol

```bash
go run ./cmd/goblin-bench -check-docs
```

- **CPU**: `13th Gen Intel(R) Core(TM) i9-13900K` (`x86_64`, 30 logical CPUs exposed by `lscpu`, AVX2 + FMA).
- **Default build**: `go build` with the pure-Go kernels (`BackendGo`). All headline timings use that build.
- **Experimental build**: `GOEXPERIMENT=simd`, compared to the default build only in section 5.

<!-- BEGIN GENERATED:PROVENANCE -->
- **Unified telemetry source**: fingerprint `441e40da3b2ac021` (commit `ef1e048b98832c97d2512d079248e4830d5e9e07`), Go toolchains default `go1.27.3-X:nodwarf5` and SIMD `go1.27.3-X:simd`, Linux kernel `6.18.64-gentoo-r1-x86_64`; the documentation gate rejects any telemetry file whose commit, fingerprint, toolchain SIMD mode, or kernel differs.
- **CPU affinity**: goblin `6`; Python + CBC `6`; Python + SciPy `6`.
- **Python MILP reference**: PuLP `4.2.0`, `CBC devel (git:c1c171ec)` (`cbc`, SHA-256 `0be2af228dd0056d`, `ratioGap=1e-6`, `allowableGap=1e-6`).
- **Python LSAP reference**: SciPy `1.18.1` (`scipy.optimize.linear_sum_assignment`, C++ `rectangular_lsap`), NumPy `2.5.4`.
- **CBC subprocess spawn floor**: 8.05 ms median on a 1-variable MILP and 7.26 ms median on a 1-variable LP (measured separately for provenance; summary tables report unadjusted wall times and paired ratios without floor subtraction).
- **goblin `WithCBC()` backend**: COIN-OR CBC/CLP `devel` (commit `c1c171ec`, vendored in `third_party/Cbc` and built with `-O3 -DNDEBUG`), linked in-process through `cgo` when built with `-tags cbc` (`gb.WithCBC()`). Both Python `PuLP + CBC` and in-process `BackendCBC` run the same `c1c171ec` solver stack at matching `1e-6` relative and absolute MIP gap tolerances; untouched default settings map `MaxCutPasses` to `passC = 30` and `MaxNodes` to unlimited on `BackendCBC`, while honoring explicit `WithMaxNodes` and `WithMaxCutPasses` overrides.
<!-- END GENERATED:PROVENANCE -->

- **Single-threaded, sequential, pinned execution**: every solve runs single-threaded (`threads=1` in CBC, one goroutine in `gb.SolveCompiled`), all harnesses run with `workers=1` in a single session on the same Linux kernel, and each harness is pinned with `taskset` to one performance core. The i9-13900K mixes 5.5 GHz P-cores (CPUs 0-13) with 4.3 GHz E-cores (CPUs 14-29); unpinned runs migrate between them and introduce bimodal variance.
- **Warm state**: each harness runs an untimed worker warmup (`_init_worker` in [`bench/python_baseline.py`](../bench/python_baseline.py), `warmWorker` in [`cmd/goblin-bench/main.go`](../cmd/goblin-bench/main.go)), then 2 untimed warmup solves per family on Tiers 1-2 and 1 on Tier 3.
- **Synthetic corpus and held-out public benchmarks**: each synthetic family in `testdata/corpus/trials/<id>.jsonl` holds 11 distinct seeded problem instances (Tiers 1-2) or 5 (Tier 3), 293 instances across 31 synthetic families (including 8 planted-gap MAD families and 10 spawn-dominated Tier 1 micro-models, compared against Python `PuLP`+`cbc` subprocess in Sections 2 to 4 and in-process `BackendCBC` in Section 9); `WriteCorpusJSON` rejects duplicate trial payloads. Trial $k$ is the identical problem instance in every harness, enabling paired per-instance ratios rather than repeated runs on a fixed matrix. Complementing the synthetic timing corpus, [`public_benchmarks_test.go`](../public_benchmarks_test.go) verifies optimal status, objective parity, and primal feasibility across 14 held-out Netlib LPs and 6 MIPLIB 3.0 MIPs in `testdata/public/manifest.json`, plus a valid dual lower bound under a 25-node budget with cuts and heuristics disabled (`WithCuts(false)`, `WithHeuristics(false)`, `WithMaxNodes(25)`) on `coinor_capplan1` (`21` public instances total).
- **Metrics**: per randomized instance, `PyPrep` sums JSON parse and PuLP model build (`t_parse + t_build`, while MPS formatting `t_format` is recorded separately and included inside `t_solve`), whereas `GoPrep` sums `FromPuLPJSONBytes` parse/build (`t_parse + t_build`, with `t_build = 0`) and `Model.Compile()` (`t_compile`). Aggregate tables report equal-family geometric means with family-clustered 95% Student-$t_{F-1}$ intervals alongside pooled trial geometric means, both multi-trial and family-median wall-clock sums, and full per-instance `[Min-Max]` ranges without floor clamping.
- **Parity**: the benchmark gate requires both `goblin` pure-Go builds and `goblin (CBC)` to match CBC's canonical and per-trial statuses, objectives, and root LP relaxation objectives across all 293 instances within a relative tolerance of `1e-5` under matching `1e-6` MIP gap tolerances.

---

## 2. Aggregate Workload Summary

<!-- BEGIN GENERATED:TIER_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `Py / Go` GeoMean [Clustered 95% CI] | Pooled Trial `Py / Go` | Equal-Family `Go / CBC` | `Go` Trial (Med) Sum (ms) | `CBC` Trial (Med) Sum (ms) | `Py` Trial (Med) Sum (ms) | Per-Instance `Py / Go` Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Canonical micro-models (`N <= 26`, spawn-dominated) | 10 (110) | **384.07x** [177.39x-831.58x] | 384.07x | 0.05x | 9.5 (0.8) | 156.4 (14.7) | 1290.1 (120.1) | 589.32x [42.86x-2652.05x] |
| Tier 2: Target p90 MILPs (`30 <= N <= 84`) | 13 (143) | **20.44x** [12.24x-34.15x] | 20.44x | 0.18x | 570.6 (38.7) | 1780.7 (159.1) | 4728.4 (456.1) | 26.28x [1.40x-174.01x] |
| Tier 3: Large tail MILPs (`145 <= N <= 4036`) | 8 (40) | **9.67x** [4.55x-20.58x] | 9.67x | 0.26x | 938.4 (175.3) | 2768.3 (544.0) | 6565.6 (1123.2) | 9.70x [1.04x-64.02x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **12.89x** [7.48x-22.21x] | 14.34x | 0.21x | 1165.3 (164.0) | 3060.3 (400.8) | 7291.7 (1045.0) | 12.98x [1.40x-174.01x] |
| Tier 3 non-MAD MILPs | 4 (20) | **7.24x** [1.28x-40.90x] | 7.24x | 0.29x | 604.4 (126.2) | 1339.8 (246.9) | 2966.7 (625.3) | 5.14x [1.45x-64.02x] |
| Planted-gap MAD family (zero root LP gap by design) | 8 (64) | **26.78x** [11.90x-60.30x] | 35.21x | 0.18x | 344.6 (50.0) | 1502.5 (303.5) | 4118.7 (545.1) | 35.26x [1.04x-150.53x] |
| Random-weight MAD (negative controls) | 3 (33) | **16.61x** [0.74x-371.56x] | 16.61x | 0.19x | 334.9 (23.4) | 1006.6 (101.1) | 2448.9 (270.5) | 15.15x [1.40x-116.57x] |
| All non-planted families (Tiers 1-3) | 23 (229) | **51.35x** [21.55x-122.34x] | 63.05x | 0.12x | 1173.8 (164.8) | 3202.9 (414.3) | 8465.4 (1154.4) | 48.60x [1.40x-2652.05x] |
| All 31 synthetic corpus families | 31 (293) | **43.41x** [22.38x-84.18x] | 55.51x | 0.14x | 1518.4 (214.8) | 4705.5 (717.8) | 12584.1 (1699.4) | 41.25x [1.04x-2652.05x] |
<!-- END GENERATED:TIER_SUMMARY_TABLE -->

How to read the aggregate table:
1. **Tier 1 micro-models are dominated by subprocess cost.** On 2-to-26-variable models, Python is bounded by the CBC subprocess spawn and `.sol` parsing floor reported in the provenance block above, whereas pure-Go executes in microseconds in memory.
2. **The planted-gap MAD family is zero-gap by construction.** Its instances have `RootLPBound == OptimalObj` by design and close at the root without branching via presolve orbit fixing and root heuristics. The bold row (`Tier 2+3 non-planted MILPs`) excludes both Tier-1 subprocess micro-models and planted-gap MAD to isolate solver-dominated MILP performance.
3. **Heavy-tail dispersion is visible in wall-clock sums and `[Min-Max]` ranges.** Reporting `Go` Trial (Med) Sum, `CBC` Trial (Med) Sum, `Py` Trial (Med) Sum, and per-instance `[Min-Max]` alongside paired geometric means exposes outlier seed variance (for example, in the non-MAD checkpoint table below).
4. **Large degenerate LPs and Forrest-Tomlin updates.** Pure-Go factors the basis with a three-stage singleton and sparse Markowitz LU, `FTRANSparseHint`/`BTRANSparseHint`, `BTRANExact`, `presolveLPWithDeadline` LP presolve, dual cost perturbation, dual bound flipping (`selectDualBFRT`), conditional power-of-two Ruiz equilibration, and in-place mutated-$U$ Forrest-Tomlin updates; see [`solver-internals.md`](solver-internals.md#known-limits-of-the-pure-go-engine).

---

## 3. MAD Group-Item Allocation Formulation

The synthetic `MAD` group-item allocation family ([`BuildMADFromWeights`](../bench/corpus.go)) models multi-period balanced assignment across $G$ groups, $I$ items, and $T = 6$ time periods with central-level roundness penalties.

### Decision Variables
- Binary assignment variables $x_{g,i} \in \{0, 1\}$ for $g \in \{0, \dots, G-1\}$ and $i \in \{0, \dots, I-1\}$, equal to $1$ if item $i$ is assigned to group $g$.
- Continuous L1 residual variables $z_{g,t} \ge 0$ for $g \in \{0, \dots, G-1\}$ and $t \in \{0, \dots, T-1\}$, tracking the absolute distance of group $g$'s aggregate weight in period $t$ from its central level $m_g$.
- Continuous level variables $m_g \ge 0$ for $g \in \{0, \dots, G-1\}$, representing the central weight level for group $g$.
- General integer multiple variables $n_g \in \mathbb{Z}_{\ge 1}$ for $g \in \{0, \dots, G-1\}$, representing the positive integer multiple of the rounding base $B = 100$.
- Continuous roundness penalty variables $r_g \ge 0$ for $g \in \{0, \dots, G-1\}$, tracking $|m_g - 100 n_g|$.

Total variables: $N = G \cdot I + G \cdot T + 3G = G(I + T + 3)$.

### Objective and Constraints
$$\min \sum_{g=0}^{G-1} \sum_{t=0}^{T-1} z_{g,t} + \sum_{g=0}^{G-1} r_g$$

subject to:
1. **Linearized L1 Residual** ($2 \cdot G \cdot T$ rows):
   $$z_{g,t} - \sum_{i=0}^{I-1} W_{t,i} x_{g,i} + m_g \ge 0 \quad \forall g, t$$
   $$z_{g,t} + \sum_{i=0}^{I-1} W_{t,i} x_{g,i} - m_g \ge 0 \quad \forall g, t$$
2. **Linearized Roundness Penalty** ($2 \cdot G$ rows, with $B = 100$):
   $$r_g - m_g + 100 n_g \ge 0 \quad \forall g$$
   $$r_g + m_g - 100 n_g \ge 0 \quad \forall g$$
3. **Item Partitioning** ($I$ equality rows):
   $$\sum_{g=0}^{G-1} x_{g,i} = 1 \quad \forall i \in \{0, \dots, I-1\}$$
4. **Designated Subset Assignment** ($G$ equality rows over $D = \{I-G, \dots, I-1\}$):
   $$\sum_{i \in D} x_{g,i} = 1 \quad \forall g \in \{0, \dots, G-1\}$$

Total constraints: $M = G(2T + 3) + I$.

### Structural Disclosure: Planted-Gap Instances vs. Random-Weight Negative Controls

In the planted-gap generator ([`bench/corpus.go`](../bench/corpus.go)), regular items $i \in \{0, \dots, I-G-1\}$ carry group signatures along a 4D polynomial curve in the subspace orthogonal to both the constant vector and $\operatorname{sign}(\eta)$, while designated items $i \in D = \{I-G, \dots, I-1\}$ carry the complementary hedge plus a co-monotonic macro trajectory $(g+1)\eta_t$ with period sums aligned to multiples of $B = 100$. Consequently:
- Every structured instance `t*_mad_g*` has a **zero root LP gap** (`RootLPBound == OptimalObj` with $r_g = 0$), which the root heuristics (`tryPropagatedRounding`, `tryRootSubMIP`, and `tryFractionalDiving`) close at the root without branching (1 explored node, or 2 when `tryRootSubMIP` also explores 1 sub-MIP root node on `t3_mad_g10_i100`).
- [`BuildMADRandom`](../bench/corpus.go) (`t1_mad_rand_g2_i4`, `t2_mad_rand_g2_i8`, `t2_mad_rand_g3_i9`, and `TestRandomMADNegativeControls` in [`solver_test.go`](../solver_test.go)) uses the same `BuildMADFromWeights` constraint matrix and assigns dense pseudorandom weights $W_{t,i} \in [100, 2000)$ to every item. Those negative controls have a strict LP-to-MIP gap, the root heuristic does not close it, and the solver must branch.

### MAD Results (`G` Groups $\times$ `I` Items, $T = 6$)

<!-- BEGIN GENERATED:MAD_PIPELINE_TABLE -->
| Problem ID | $G \times I$ | Vars | Rows | Paired `Py / Go` [Min-Max] | GoTotal Med (ms) | PyTotal Med (ms) | GoSolve Med (ms) | PySolve Med (ms) | GoPrep (ms) | PyPrep (ms) | Trial 0 Obj | Parity |
| :--- | :---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `t1_mad_g2_i4` | $2 \times 4$ | 26 | 34 | **111.0x** [72.7x-150.5x] | 0.09 | 10.78 | 0.05 | 10.53 | 0.031 | 0.243 | 2400.0 | `OK` |
| `t1_mad_rand_g2_i4` | $2 \times 4$ | 26 | 34 | **69.6x** [42.9x-116.6x] | 0.51 | 38.71 | 0.48 | 38.46 | 0.030 | 0.254 | 4601.0 | `OK` |
| `t2_mad_g2_i8` | $2 \times 8$ | 34 | 38 | **63.8x** [57.7x-71.9x] | 0.18 | 11.42 | 0.14 | 11.09 | 0.040 | 0.332 | 2400.0 | `OK` |
| `t2_mad_g3_i9` | $3 \times 9$ | 54 | 54 | **39.5x** [32.6x-48.1x] | 0.29 | 11.46 | 0.17 | 10.99 | 0.111 | 0.453 | 4800.0 | `OK` |
| `t2_mad_g4_i12` | $4 \times 12$ | 84 | 72 | **33.9x** [31.2x-35.9x] | 0.40 | 13.48 | 0.31 | 12.80 | 0.085 | 0.676 | 8000.0 | `OK` |
| `t2_mad_rand_g2_i8` | $2 \times 8$ | 34 | 38 | **9.5x** [3.5x-25.8x] | 3.74 | 51.31 | 3.65 | 50.97 | 0.054 | 0.333 | 5975.0 | `OK` |
| `t2_mad_rand_g3_i9` | $3 \times 9$ | 54 | 54 | **6.9x** [1.4x-28.5x] | 19.12 | 180.49 | 19.05 | 180.02 | 0.071 | 0.477 | 7720.0 | `OK` |
| `t3_mad_g5_i20` | $5 \times 20$ | 145 | 95 | **28.9x** [23.2x-34.4x] | 0.65 | 18.85 | 0.48 | 17.67 | 0.162 | 1.113 | 12000.0 | `OK` |
| `t3_mad_g6_i30` | $6 \times 30$ | 234 | 120 | **17.2x** [10.5x-22.7x] | 1.20 | 20.24 | 0.92 | 18.34 | 0.253 | 1.827 | 16800.0 | `OK` |
| `t3_mad_g10_i100` | $10 \times 100$ | 1090 | 250 | **5.7x** [1.0x-14.0x] | 9.43 | 64.86 | 8.16 | 56.36 | 1.286 | 8.761 | 88000.0 | `OK` |
| `t3_mad_g4_i1000` | $4 \times 1000$ | 4036 | 1060 | **9.9x** [4.2x-23.5x] | 37.82 | 393.97 | 32.55 | 356.35 | 5.113 | 37.518 | 208000.0 | `OK` |
<!-- END GENERATED:MAD_PIPELINE_TABLE -->

### MAD Cross-Instance Latency Dispersion Across Randomized Instances (`Mean ± SD [95% CI]`)

<!-- BEGIN GENERATED:MAD_STATS_TABLE -->
| Problem ID | $G \times I$ | Trials | `goblin (Go)` Scalar Total (Mean $\pm$ SD [95% CI], ms) | Python `PuLP + CBC` Total (Mean $\pm$ SD [95% CI], ms) | `goblin (Go)` SIMD Total (Mean $\pm$ SD [95% CI], ms) |
| :--- | :---: | ---: | ---: | ---: | ---: |
| `t1_mad_g2_i4` | $2 \times 4$ | 11 | $0.10 \pm 0.03$ ($\pm 0.02$) | $10.59 \pm 0.75$ ($\pm 0.51$) | $0.10 \pm 0.03$ ($\pm 0.02$) |
| `t1_mad_rand_g2_i4` | $2 \times 4$ | 11 | $0.53 \pm 0.24$ ($\pm 0.16$) | $35.15 \pm 12.22$ ($\pm 8.21$) | $0.55 \pm 0.26$ ($\pm 0.17$) |
| `t2_mad_g2_i8` | $2 \times 8$ | 11 | $0.18 \pm 0.01$ ($\pm 0.01$) | $11.47 \pm 0.71$ ($\pm 0.48$) | $0.18 \pm 0.01$ ($\pm 0.01$) |
| `t2_mad_g3_i9` | $3 \times 9$ | 11 | $0.29 \pm 0.03$ ($\pm 0.02$) | $11.60 \pm 0.41$ ($\pm 0.28$) | $0.24 \pm 0.07$ ($\pm 0.05$) |
| `t2_mad_g4_i12` | $4 \times 12$ | 11 | $0.40 \pm 0.01$ ($\pm 0.01$) | $13.60 \pm 0.64$ ($\pm 0.43$) | $0.39 \pm 0.02$ ($\pm 0.01$) |
| `t2_mad_rand_g2_i8` | $2 \times 8$ | 11 | $4.69 \pm 3.60$ ($\pm 2.42$) | $39.07 \pm 18.10$ ($\pm 12.16$) | $4.60 \pm 3.45$ ($\pm 2.32$) |
| `t2_mad_rand_g3_i9` | $3 \times 9$ | 11 | $25.22 \pm 25.45$ ($\pm 17.09$) | $148.42 \pm 67.62$ ($\pm 45.42$) | $25.87 \pm 26.46$ ($\pm 17.78$) |
| `t3_mad_g5_i20` | $5 \times 20$ | 5 | $0.65 \pm 0.02$ ($\pm 0.02$) | $18.87 \pm 2.51$ ($\pm 3.12$) | $0.80 \pm 0.12$ ($\pm 0.15$) |
| `t3_mad_g6_i30` | $6 \times 30$ | 5 | $1.25 \pm 0.40$ ($\pm 0.50$) | $20.70 \pm 1.07$ ($\pm 1.33$) | $1.39 \pm 0.43$ ($\pm 0.53$) |
| `t3_mad_g10_i100` | $10 \times 100$ | 5 | $18.89 \pm 23.99$ ($\pm 29.79$) | $67.68 \pm 4.31$ ($\pm 5.35$) | $18.92 \pm 23.16$ ($\pm 28.76$) |
| `t3_mad_g4_i1000` | $4 \times 1000$ | 5 | $46.00 \pm 16.25$ ($\pm 20.18$) | $612.55 \pm 644.28$ ($\pm 799.85$) | $45.54 \pm 20.33$ ($\pm 25.24$) |
<!-- END GENERATED:MAD_STATS_TABLE -->

### MAD Solver-Core Checkpoint Progression

Checkpoints `CP4 Base` (branch-and-bound without presolve, cuts, or heuristics), `CP5 +Presolve`, and `CP6 +Cuts` run under a 250 ms time limit and a 5,000-node cap; checkpoints that stop at a limit show the limit status.

<!-- BEGIN GENERATED:MAD_CHECKPOINT_TABLE -->
| Problem ID | CP7 Full (ms / nodes / cuts) | CP6 +Cuts (ms / nodes / cuts) | CP5 +Presolve (ms / nodes) | CP4 Base (ms / nodes) | Root LP (ms) | Trial 0 Obj | Root LP Obj |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `t1_mad_g2_i4` | **0.05** (1 / 0) | 0.04 (1 / 0) | 0.05 (1) | 0.68 (4) | 0.097 | 2400.00 | 2400.00 |
| `t1_mad_rand_g2_i4` | **0.48** (2 / 0) | 0.61 (12 / 0) | 0.59 (12) | 0.88 (109) | 0.112 | 4601.00 | 4257.00 |
| `t2_mad_g2_i8` | **0.14** (1 / 0) | 0.95 (8 / 0) | 0.80 (8) | 0.76 (9) | 0.107 | 2400.00 | 2400.00 |
| `t2_mad_g3_i9` | **0.17** (1 / 0) | 0.17 (2 / 0) | 0.14 (2) | 3.01 (13) | 0.281 | 4800.00 | 4800.00 |
| `t2_mad_g4_i12` | **0.31** (1 / 0) | 3.59 (22 / 0) | 3.36 (22) | 5.74 (23) | 0.381 | 8000.00 | 8000.00 |
| `t2_mad_rand_g2_i8` | **3.65** (43 / 0) | 3.20 (112 / 0) | 3.19 (112) | 4.07 (45) | 0.167 | 5975.00 | 5894.00 |
| `t2_mad_rand_g3_i9` | **19.05** (196 / 0) | 36.22 (188 / 0) | 36.15 (188) | 88.30 (682) | 0.302 | 7720.00 | 6060.00 |
| `t3_mad_g5_i20` | **0.48** (1 / 0) | 3.50 (17 / 0) | 3.73 (17) | 0.56 (1) | 0.690 | 12000.00 | 12000.00 |
| `t3_mad_g6_i30` | **0.92** (1 / 0) | 9.36 (58 / 0) | 9.49 (58) | 15.22 (74) | 1.728 | 16800.00 | 16800.00 |
| `t3_mad_g10_i100` | **8.16** (2 / 0) | 23.87 (25 / 0) | 21.49 (25) | 250.25 (153, `TimeLimit`) | 2.757 | 88000.00 | 88000.00 |
| `t3_mad_g4_i1000` | **32.55** (1 / 0) | 35.30 (2 / 0) | 32.99 (2) | 251.35 (9, `TimeLimit`) | 61.238 | 208000.00 | 208000.00 |
<!-- END GENERATED:MAD_CHECKPOINT_TABLE -->

---

## 4. Full Synthetic Corpus End-to-End Comparison

The synthetic corpus spans 31 families in three tiers:
- **Tier 1 (10 families)**: canonical `PuLP` unit models (`t1_std_lp`, `t1_std_lp_max`, `t1_std_mip`, `t1_mip_float_obj`, `t1_whiskas`, `t1_furniture`, `t1_knapsack_12`, `t1_infeasible_mip`), `t1_mad_g2_i4`, and `t1_mad_rand_g2_i4`.
- **Tier 2 (13 families)**: 30 to 84 variables: multidimensional knapsack, capacitated depot siting, generalized assignment, multi-item lot sizing, bin packing, set cover, three planted-gap MAD and two random-weight MAD families.
- **Tier 3 (8 families)**: 145 to 4,036 variables: `t3_mkp_200`, `t3_cflp_300`, `t3_lotsizing_504`, `t3_sched_1000`, and four planted-gap MAD families.

<!-- BEGIN GENERATED:FULL_PIPELINE_TABLE -->
| Problem ID | Vars | Rows | Paired `Py / Go` [Min-Max] | GoTotal Med (ms) | PyTotal Med (ms) | GoSolve Med (ms) | PySolve Med (ms) | GoPrep (ms) | PyPrep (ms) | Parity |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `t1_std_lp` | 3 | 3 | **773.8x** [593.5x-876.8x] | 0.01 | 8.02 | 0.00 | 7.94 | 0.006 | 0.075 | `OK` |
| `t1_std_lp_max` | 3 | 3 | **813.8x** [554.0x-1171.8x] | 0.01 | 8.35 | 0.00 | 8.27 | 0.006 | 0.080 | `OK` |
| `t1_std_mip` | 3 | 3 | **745.0x** [537.2x-1022.0x] | 0.01 | 9.00 | 0.01 | 8.92 | 0.006 | 0.075 | `OK` |
| `t1_mip_float_obj` | 3 | 3 | **811.7x** [601.6x-1017.0x] | 0.01 | 9.33 | 0.01 | 9.25 | 0.006 | 0.081 | `OK` |
| `t1_whiskas` | 6 | 5 | **501.0x** [419.3x-648.2x] | 0.02 | 7.80 | 0.01 | 7.69 | 0.008 | 0.108 | `OK` |
| `t1_furniture` | 2 | 3 | **277.6x** [82.2x-715.1x] | 0.03 | 9.52 | 0.02 | 9.44 | 0.006 | 0.074 | `OK` |
| `t1_knapsack_12` | 12 | 3 | **104.1x** [48.8x-304.7x] | 0.13 | 11.06 | 0.11 | 10.95 | 0.012 | 0.113 | `OK` |
| `t1_infeasible_mip` | 2 | 1 | **1639.1x** [851.6x-2652.1x] | 0.00 | 7.56 | 0.00 | 7.49 | 0.004 | 0.067 | `OK` |
| `t1_mad_g2_i4` | 26 | 34 | **111.0x** [72.7x-150.5x] | 0.09 | 10.78 | 0.05 | 10.53 | 0.031 | 0.243 | `OK` |
| `t1_mad_rand_g2_i4` | 26 | 34 | **69.6x** [42.9x-116.6x] | 0.51 | 38.71 | 0.48 | 38.46 | 0.030 | 0.254 | `OK` |
| `t2_mkp_30` | 30 | 6 | **10.1x** [5.3x-15.0x] | 2.46 | 29.25 | 2.44 | 29.07 | 0.024 | 0.188 | `OK` |
| `t2_mkp_50` | 50 | 8 | **5.3x** [2.5x-30.4x] | 5.35 | 19.04 | 5.32 | 18.76 | 0.033 | 0.282 | `OK` |
| `t2_cflp_36` | 36 | 11 | **55.5x** [22.4x-174.0x] | 0.21 | 10.97 | 0.18 | 10.78 | 0.020 | 0.195 | `OK` |
| `t2_cflp_49` | 49 | 13 | **38.6x** [23.1x-98.9x] | 0.37 | 12.21 | 0.34 | 11.96 | 0.025 | 0.239 | `OK` |
| `t2_gap_45` | 45 | 13 | **20.3x** [4.1x-74.2x] | 0.92 | 15.37 | 0.90 | 15.16 | 0.025 | 0.226 | `OK` |
| `t2_lotsizing_48` | 48 | 32 | **12.1x** [5.2x-27.5x] | 4.40 | 73.42 | 4.37 | 73.15 | 0.033 | 0.265 | `OK` |
| `t2_binpack_44` | 44 | 14 | **14.0x** [5.6x-27.2x] | 1.05 | 14.79 | 1.02 | 14.57 | 0.024 | 0.227 | `OK` |
| `t2_setcover_50` | 50 | 20 | **49.0x** [6.2x-141.1x] | 0.25 | 12.89 | 0.18 | 12.56 | 0.039 | 0.334 | `OK` |
| `t2_mad_g2_i8` | 34 | 38 | **63.8x** [57.7x-71.9x] | 0.18 | 11.42 | 0.14 | 11.09 | 0.040 | 0.332 | `OK` |
| `t2_mad_g3_i9` | 54 | 54 | **39.5x** [32.6x-48.1x] | 0.29 | 11.46 | 0.17 | 10.99 | 0.111 | 0.453 | `OK` |
| `t2_mad_g4_i12` | 84 | 72 | **33.9x** [31.2x-35.9x] | 0.40 | 13.48 | 0.31 | 12.80 | 0.085 | 0.676 | `OK` |
| `t2_mad_rand_g2_i8` | 34 | 38 | **9.5x** [3.5x-25.8x] | 3.74 | 51.31 | 3.65 | 50.97 | 0.054 | 0.333 | `OK` |
| `t2_mad_rand_g3_i9` | 54 | 54 | **6.9x** [1.4x-28.5x] | 19.12 | 180.49 | 19.05 | 180.02 | 0.071 | 0.477 | `OK` |
| `t3_mkp_200` | 200 | 8 | **4.2x** [3.2x-5.3x] | 25.97 | 118.53 | 25.88 | 117.87 | 0.093 | 0.632 | `OK` |
| `t3_cflp_300` | 300 | 34 | **30.7x** [7.4x-64.0x] | 6.77 | 257.00 | 6.66 | 256.05 | 0.121 | 0.983 | `OK` |
| `t3_lotsizing_504` | 504 | 336 | **2.5x** [1.4x-4.4x] | 84.83 | 165.54 | 84.57 | 163.58 | 0.262 | 1.956 | `OK` |
| `t3_sched_1000` | 1000 | 100 | **8.6x** [4.0x-14.5x] | 8.59 | 84.23 | 8.21 | 81.16 | 0.387 | 2.942 | `OK` |
| `t3_mad_g5_i20` | 145 | 95 | **28.9x** [23.2x-34.4x] | 0.65 | 18.85 | 0.48 | 17.67 | 0.162 | 1.113 | `OK` |
| `t3_mad_g6_i30` | 234 | 120 | **17.2x** [10.5x-22.7x] | 1.20 | 20.24 | 0.92 | 18.34 | 0.253 | 1.827 | `OK` |
| `t3_mad_g10_i100` | 1090 | 250 | **5.7x** [1.0x-14.0x] | 9.43 | 64.86 | 8.16 | 56.36 | 1.286 | 8.761 | `OK` |
| `t3_mad_g4_i1000` | 4036 | 1060 | **9.9x** [4.2x-23.5x] | 37.82 | 393.97 | 32.55 | 356.35 | 5.113 | 37.518 | `OK` |
<!-- END GENERATED:FULL_PIPELINE_TABLE -->

---

## 5. Default Build vs. `GOEXPERIMENT=simd`

In [`internal/simd/kernels_amd64.go`](../internal/simd/kernels_amd64.go) and [`internal/simd/kernels_avx512_amd64.go`](../internal/simd/kernels_avx512_amd64.go), runtime CPUID dispatch selects AVX-512, AVX2, or 4-way scalar loops from a single portable `CGO_ENABLED=0` binary (`GOAMD64=v3` FMA-safe). Each vector kernel spills accumulators via `StoreArray` and executes `archsimd.ClearAVXUpperBits()` (`VZEROUPPER`) before scalar tail or caller operations, eliminating AVX-to-SSE transition stalls while preserving IEEE-754 `NaN` propagation parity. AVX2 activates at `minAVX2Len = 32` (`Dot64`, `Axpy64`, `Scale64`, `AbsMax64`, `RowActivityBoundsFinite`, `SelectDualLeaveRow64With`, `MinReducedSkip64With`, `InitReducedRow64`, `AllAbsLE64With`, `ValidateAndNegate64With`), `rows >= 8 && cols >= 8` for `Transpose64With`, `minDualRatioSIMDChunks = 4` (256 cols for `ScanDualRatioCand64With`), and `minAVX2Min2Len = 256` (`Min2ReducedRow64`); on AVX-512 hosts, dense LSAP loops dispatch AVX-512 at `minAVX512Len = 64` and `minAVX512Min2Len = 128` while sparse LP kernels gate AVX-512 at `minAVX512LPLen = 2048` / `minLeaveRowAVX512 = 2048` / `minDualRatioAVX512Chunks = 128` (8,192 cols) to avoid Intel Emerald Rapids License-2 clock down-binning across surrounding scalar LU code.

At the full-solver level, each ratio below is the geometric mean of per-trial `scalar / SIMD` solve times over the same instances on the local AVX2 host (`i9-13900K`), with a 95% $t$-interval on the log ratios; "no detectable effect" means the interval contains 1. "Reachable" is a necessary condition: the AVX2 LP kernels require `n + m >= 32`. Below that size no vector kernel can run, so those small models serve as negative controls where intervals excluding 1 reflect binary code-layout or run-to-run variance rather than SIMD execution. Per-family paired speedups and 95% intervals for larger models appear in the generated table below.

### 5.1 Target-Silicon Runtime Verification (AVX-512 and `linux/arm64`)

Primary CBC and SciPy differential comparison tables in Sections 2 to 4 and 6 to 9 run locally on the AVX2 `13th Gen Intel(R) Core(TM) i9-13900K` host (`x86_64`, Linux). Supplementary point-in-time target-silicon verification ([`scripts/verify_target_silicon.sh`](../scripts/verify_target_silicon.sh)) cross-compiles static `CGO_ENABLED=0` binaries and executes the test matrix, 6-round interleaved AB/BA vector kernel crossover benchmarks, and full 31-family LP/MILP plus 22-family LSAP suites on ephemeral Compute Engine instances (`n4-standard-4` Intel Xeon Emerald Rapids AVX-512 and `c4a-standard-4` or `t2a-standard-4` `linux/arm64`), rendering directly from `bench/results/target_silicon/{amd64_avx512,linux_arm64}.json` without coupling routine `go test` runs to cloud access:

<!-- BEGIN GENERATED:TARGET_SILICON_SUMMARY -->
- **Native `linux/amd64` AVX-512 host (`bench/results/target_silicon/amd64_avx512.json`)**: GCE `n4-standard-4` (`debian-12`, `hyperdisk-balanced`, `INTEL(R) XEON(R) PLATINUM 8581C CPU @ 2.10GHz`, `4` vCPUs, `Linux 6.1.0-56-cloud-amd64 x86_64`, pinned CPU `1`, pre-benchmark host load `0.12%`), `13` `avx512*` ISA flags (`avx512f`, `avx512dq`, `avx512bw`, `avx512vl`, `avx512_vbmi2`, `avx512_vpopcntdq`), `simd.HardwareSIMDTier() == "avx512"`, `simd.ActiveSIMDTier() == "avx512"`, fingerprint `379bd473ec8716c8` (commit `e8e555d`), Go `go1.27.3-X:nodwarf5` / `go1.27.3-X:simd`. Passed `10/10` test configurations (`0` failures across `.`, `./internal/simd`, `./assign`, and `./format` for default `GOAMD64=v1` and `GOEXPERIMENT=simd` `GOAMD64=v1`, `v3`, `v4` across `GOBLIN_SIMD_MAX_TIER={scalar,avx2,avx512}`, including explicit `TestFormalTrack5D_SIMDParityAndEdgeAudit`, `TestFormalTrack5E_LiveSIMDDifferential`, `TestFormalTrack5E_ZeroAllocContracts`, `TestFormalTrack5E_HardwareNaNParity`, and `TestTwoSumTwoProdFMASafety`).
- **Native `linux/arm64` host (`bench/results/target_silicon/linux_arm64.json`)**: GCE `c4a-standard-4` (`debian-12-arm64`, `hyperdisk-balanced`, `ARM Neoverse-V2`, `4` vCPUs, `Linux 6.1.0-56-cloud-arm64 aarch64`, `GOARM64=v8.0`, pinned CPU `1`, pre-benchmark host load `0.00%`), fingerprint `379bd473ec8716c8` (commit `e8e555d`), `2/2` test configurations passed (`0` failures across `.`, `./internal/simd`, `./assign`, and `./format`, including hardware FMA non-contraction in `TestTwoSumTwoProdFMASafety` and Track 5D/5E IEEE-754 parity; both default (`go1.27.3-X:nodwarf5`) and `GOEXPERIMENT=simd` (`go1.27.3-X:simd`) compile and pass all suites cleanly on `linux/arm64`, dispatching `!amd64` 4-way unrolled scalar kernels (`HardwareSIMDTier() == "scalar"`, `ActiveSIMDTier() == "scalar"`)).

#### Emerald Rapids 6-Round Interleaved AB/BA Vector Kernel Crossover (`simd.test`, CPU 1)

| Kernel | $N$ | Scalar Med (ns/op) | AVX2 Med (ns/op) | AVX-512 Med (ns/op) | Paired `Scalar / AVX2` [95% CI] | Paired `Scalar / AVX-512` [95% CI] | Paired `AVX2 / AVX-512` [95% CI] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `AllAbsLE64` | 64 | 45.4 | 12.0 | 9.58 | 3.76x [3.67x-3.85x] | **4.75x** [4.68x-4.83x] | 1.26x [1.23x-1.30x] |
| `AllAbsLE64` | 1024 | 719 | 103 | 76.1 | 6.99x [6.96x-7.02x] | **9.44x** [9.38x-9.50x] | 1.35x [1.34x-1.36x] |
| `MinNoNaN64` | 64 | 27.9 | 18.1 | 16.4 | 1.54x [1.53x-1.56x] | **1.71x** [1.67x-1.74x] | 1.11x [1.09x-1.13x] |
| `MinNoNaN64` | 1024 | 419 | 206 | 91.6 | 2.03x [2.02x-2.03x] | **4.55x** [4.48x-4.62x] | 2.24x [2.21x-2.28x] |
| `InitReducedRow64` | 64 | 58.7 | 20.7 | 18.0 | 2.85x [2.82x-2.88x] | **3.28x** [3.24x-3.32x] | 1.15x [1.15x-1.15x] |
| `InitReducedRow64` | 1024 | 1111 | 234 | 131 | 4.75x [4.74x-4.77x] | **8.49x** [8.47x-8.52x] | 1.79x [1.78x-1.79x] |
| `Min2ReducedRow64` | 128 | 67.4 | 68.3 | 50.8 | 0.99x [0.98x-0.99x] | **1.32x** [1.31x-1.33x] | 1.34x [1.33x-1.36x] |
| `Min2ReducedRow64` | 1024 | 435 | 180 | 118 | 2.41x [2.39x-2.44x] | **3.68x** [3.66x-3.69x] | 1.52x [1.51x-1.54x] |
| `RelaxRow64` | 64 | 39.9 | 37.2 | 17.5 | 1.07x [1.06x-1.08x] | **2.28x** [2.27x-2.29x] | 2.13x [2.11x-2.15x] |
| `RelaxRow64` | 1024 | 550 | 515 | 191 | 1.07x [1.06x-1.08x] | **2.89x** [2.86x-2.91x] | 2.70x [2.68x-2.72x] |
| `Dot64` | 256 | 74.2 | 34.8 | 35.2 | 2.13x [2.12x-2.14x] | **2.10x** [2.10x-2.11x] | 0.99x [0.99x-0.99x] |
| `Dot64` | 2048 | 582 | 249 | 138 | 2.33x [2.32x-2.35x] | **4.20x** [4.14x-4.27x] | 1.80x [1.78x-1.82x] |
| `Axpy64` | 256 | 92.1 | 37.8 | 38.8 | 2.36x [2.20x-2.53x] | **2.36x** [2.23x-2.49x] | 1.00x [0.92x-1.09x] |
| `Axpy64` | 2048 | 714 | 259 | 152 | 2.75x [2.75x-2.76x] | **4.71x** [4.64x-4.79x] | 1.71x [1.68x-1.74x] |
| `SelectDualLeaveRow64` | 256 | 551 | 92.1 | 92.0 | 5.99x [5.93x-6.04x] | **5.98x** [5.92x-6.03x] | 1.00x [0.99x-1.01x] |
| `SelectDualLeaveRow64` | 2048 | 4118 | 780 | 515 | 5.24x [5.15x-5.33x] | **7.96x** [7.81x-8.11x] | 1.52x [1.51x-1.53x] |
| `ScanDualRatioCand64` | 1024 | 1158 | 589 | 589 | 1.97x [1.94x-1.99x] | **1.97x** [1.94x-2.00x] | 1.00x [0.99x-1.01x] |
| `ScanDualRatioCand64` | 8192 | 9120 | 5093 | 3948 | 1.79x [1.77x-1.81x] | **2.31x** [2.28x-2.34x] | 1.29x [1.28x-1.29x] |

#### Target-Silicon End-to-End LP/MILP and LSAP Corpus Summary (`goblin-bench`, CPU 1)

| Workload Subset | Families (Trials) | `n4` Scalar Solve Sum (ms) | `n4` AVX2 Solve Sum (ms) | `n4` AVX-512 Solve Sum (ms) | `n4` Equal-Family `Scalar / AVX-512` [95% CI] | `n4` Equal-Family `AVX2 / AVX-512` [95% CI] | `arm64` Default Solve Sum (ms) | Parity |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| LP/MILP Tier 2+3 non-planted (solver-dominated) | 14 (130) | 1900.6 | 1901.8 | 1903.5 | **1.00x** [0.98x-1.03x] | 1.00x [0.97x-1.04x] | 1168.7 | `OK` |
| LP/MILP All 31 synthetic families | 31 (293) | 2403.4 | 2405.2 | 2405.5 | **1.01x** [0.98x-1.04x] | 1.04x [1.01x-1.08x] | 1432.4 | `OK` |
| LSAP Tier 1: Micro/Small (`N <= 32`) | 6 (66) | 0.373 | 0.383 | 0.355 | **1.07x** [0.96x-1.20x] | 1.08x [0.99x-1.18x] | 0.230 | `OK` |
| LSAP Tier 2: Medium (`64 <= N <= 256`) | 9 (99) | 15.577 | 11.024 | 10.373 | **1.42x** [1.29x-1.56x] | 1.03x [0.97x-1.10x] | 10.784 | `OK` |
| LSAP Tier 3: Large (`500 <= N <= 2000`) | 7 (35) | 361.436 | 224.782 | 172.349 | **2.05x** [1.77x-2.37x] | 1.16x [1.06x-1.27x] | 299.944 | `OK` |
| **LSAP All 22 synthetic families** | 22 (200) | 377.386 | 236.189 | 183.077 | **1.48x** [1.30x-1.68x] | 1.08x [1.04x-1.13x] | 310.957 | `OK` |
<!-- END GENERATED:TARGET_SILICON_SUMMARY -->

### 5.2 Local AVX2 Host (`i9-13900K`) Scalar vs. `GOEXPERIMENT=simd`

<!-- BEGIN GENERATED:SIMD_SUMMARY -->
- **Negative controls** (`n + m < 32`, no AVX2 kernel can run): 5 of 8 have a 95% interval excluding 1. Observed shifts on these micro-models reflect binary code layout and run-to-run variance under `GOEXPERIMENT=simd`, not vector execution.
- **Instances where AVX2 can run**: 0 faster, 6 slower, 17 with no detectable effect, out of 23.
<!-- END GENERATED:SIMD_SUMMARY -->

<!-- BEGIN GENERATED:SIMD_EFFECT_TABLE -->
| Problem ID | `n + m` | AVX2 `Dot64`/`Axpy64` reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `t1_std_lp` | 6 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.10x [1.01x-1.19x] | 0.004 | 0.004 | 11 |
| `t1_std_lp_max` | 6 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.18x [1.03x-1.35x] | 0.004 | 0.003 | 11 |
| `t1_std_mip` | 6 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.22x [1.10x-1.35x] | 0.006 | 0.005 | 11 |
| `t1_mip_float_obj` | 6 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.14x [1.01x-1.27x] | 0.005 | 0.005 | 11 |
| `t1_whiskas` | 11 | no (control) | identical source | 0.98x [0.97x-1.00x] | 0.007 | 0.007 | 11 |
| `t1_furniture` | 5 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.95x [0.93x-0.98x] | 0.017 | 0.018 | 11 |
| `t1_knapsack_12` | 15 | no (control) | identical source | 0.98x [0.96x-1.01x] | 0.114 | 0.120 | 11 |
| `t1_infeasible_mip` | 3 | no (control) | identical source | 0.96x [0.91x-1.02x] | 0.000 | 0.000 | 11 |
| `t1_mad_g2_i4` | 60 | possible | no detectable effect | 1.01x [0.96x-1.06x] | 0.053 | 0.051 | 11 |
| `t1_mad_rand_g2_i4` | 60 | possible | SIMD slower | 0.96x [0.93x-0.98x] | 0.483 | 0.508 | 11 |
| `t2_mkp_30` | 36 | possible | SIMD slower | 0.96x [0.95x-0.97x] | 2.440 | 2.612 | 11 |
| `t2_mkp_50` | 58 | possible | SIMD slower | 0.97x [0.96x-0.99x] | 5.322 | 5.475 | 11 |
| `t2_cflp_36` | 47 | possible | no detectable effect | 1.02x [0.99x-1.04x] | 0.182 | 0.173 | 11 |
| `t2_cflp_49` | 62 | possible | no detectable effect | 0.99x [0.96x-1.01x] | 0.343 | 0.342 | 11 |
| `t2_gap_45` | 58 | possible | no detectable effect | 1.00x [0.98x-1.01x] | 0.896 | 0.939 | 11 |
| `t2_lotsizing_48` | 80 | possible | no detectable effect | 0.98x [0.94x-1.02x] | 4.373 | 4.565 | 11 |
| `t2_binpack_44` | 58 | possible | SIMD slower | 0.95x [0.93x-0.98x] | 1.022 | 1.132 | 11 |
| `t2_setcover_50` | 70 | possible | no detectable effect | 0.97x [0.90x-1.04x] | 0.179 | 0.158 | 11 |
| `t2_mad_g2_i8` | 72 | possible | no detectable effect | 1.01x [0.99x-1.04x] | 0.140 | 0.137 | 11 |
| `t2_mad_g3_i9` | 108 | possible | no detectable effect | 1.10x [0.99x-1.24x] | 0.166 | 0.153 | 11 |
| `t2_mad_g4_i12` | 156 | possible | no detectable effect | 1.01x [0.97x-1.05x] | 0.310 | 0.310 | 11 |
| `t2_mad_rand_g2_i8` | 72 | possible | no detectable effect | 1.02x [0.95x-1.10x] | 3.648 | 3.250 | 11 |
| `t2_mad_rand_g3_i9` | 108 | possible | SIMD slower | 0.98x [0.97x-1.00x] | 19.047 | 18.242 | 11 |
| `t3_mkp_200` | 208 | possible | no detectable effect | 1.03x [0.97x-1.09x] | 25.880 | 23.472 | 5 |
| `t3_cflp_300` | 334 | possible | no detectable effect | 1.02x [0.93x-1.12x] | 6.659 | 7.387 | 5 |
| `t3_lotsizing_504` | 840 | possible | no detectable effect | 0.99x [0.97x-1.01x] | 84.565 | 84.059 | 5 |
| `t3_sched_1000` | 1100 | possible | no detectable effect | 0.97x [0.88x-1.08x] | 8.208 | 8.396 | 5 |
| `t3_mad_g5_i20` | 240 | possible | SIMD slower | 0.90x [0.81x-0.99x] | 0.478 | 0.548 | 5 |
| `t3_mad_g6_i30` | 354 | possible | no detectable effect | 1.02x [0.99x-1.05x] | 0.920 | 0.912 | 5 |
| `t3_mad_g10_i100` | 1340 | possible | no detectable effect | 0.97x [0.83x-1.12x] | 8.157 | 8.117 | 5 |
| `t3_mad_g4_i1000` | 5096 | possible | no detectable effect | 1.04x [0.94x-1.15x] | 32.549 | 29.795 | 5 |
<!-- END GENERATED:SIMD_EFFECT_TABLE -->

---

## 6. Full Corpus Solver-Core Checkpoint Progression

<!-- BEGIN GENERATED:FULL_CHECKPOINT_TABLE -->
| Problem ID | CP7 Full (ms / nodes / cuts) | CP6 +Cuts (ms / nodes / cuts) | CP5 +Presolve (ms / nodes) | CP4 Base (ms / nodes) | Root LP (ms) | Trial 0 Obj | Root LP Obj |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `t1_std_lp` | **0.00** (1 / 0) | 0.00 (1 / 0) | 0.00 (1) | 0.00 (1) | 0.002 | 54.00 | 54.00 |
| `t1_std_lp_max` | **0.00** (1 / 0) | 0.00 (1 / 0) | 0.00 (1) | 0.00 (1) | 0.002 | 80.00 | 80.00 |
| `t1_std_mip` | **0.01** (1 / 0) | 0.01 (1 / 0) | 0.01 (1) | 0.01 (3) | 0.002 | 64.00 | 58.00 |
| `t1_mip_float_obj` | **0.01** (1 / 0) | 0.01 (1 / 0) | 0.01 (1) | 0.01 (3) | 0.002 | 64.95 | 58.90 |
| `t1_whiskas` | **0.01** (1 / 0) | 0.01 (1 / 0) | 0.01 (1) | 0.01 (1) | 0.004 | 0.52 | 0.52 |
| `t1_furniture` | **0.02** (1 / 0) | 0.01 (1 / 0) | 0.02 (1) | 0.02 (1) | 0.003 | 1075.00 | 1075.00 |
| `t1_knapsack_12` | **0.11** (1 / 8) | 0.13 (2 / 8) | 0.18 (18) | 0.27 (35) | 0.009 | 513.24 | 578.65 |
| `t1_infeasible_mip` | **0.00** (0 / 0) | 0.00 (0 / 0) | 0.00 (0) | 0.00 (0) | 0.001 | 0.00 | 1.50 |
| `t1_mad_g2_i4` | **0.05** (1 / 0) | 0.04 (1 / 0) | 0.05 (1) | 0.68 (4) | 0.097 | 2400.00 | 2400.00 |
| `t1_mad_rand_g2_i4` | **0.48** (2 / 0) | 0.61 (12 / 0) | 0.59 (12) | 0.88 (109) | 0.112 | 4601.00 | 4257.00 |
| `t2_mkp_30` | **2.44** (5 / 9) | 3.44 (40 / 9) | 1.26 (51) | 1.14 (61) | 0.031 | 1917.24 | 1966.92 |
| `t2_mkp_50` | **5.32** (1 / 4) | 16.24 (2 / 4) | 6.58 (118) | 5.67 (111) | 0.047 | 2620.01 | 2648.37 |
| `t2_cflp_36` | **0.18** (1 / 2) | 0.25 (3 / 2) | 0.19 (7) | 0.20 (7) | 0.029 | 801.17 | 781.97 |
| `t2_cflp_49` | **0.34** (1 / 10) | 0.64 (4 / 10) | 0.34 (9) | 0.32 (9) | 0.037 | 909.02 | 827.30 |
| `t2_gap_45` | **0.90** (1 / 9) | 0.46 (1 / 9) | 1.91 (41) | 2.21 (60) | 0.030 | 195.18 | 178.04 |
| `t2_lotsizing_48` | **4.37** (2 / 37) | 7.73 (25 / 37) | 3.74 (162) | 3.91 (199) | 0.066 | 2245.81 | 2052.34 |
| `t2_binpack_44` | **1.02** (2 / 6) | 1.80 (5 / 6) | 9.50 (772) | 31.57 (1941) | 0.030 | 30.32 | 29.30 |
| `t2_setcover_50` | **0.18** (1 / 6) | 0.38 (2 / 6) | 0.71 (6) | 0.66 (6) | 0.034 | 58.10 | 56.84 |
| `t2_mad_g2_i8` | **0.14** (1 / 0) | 0.95 (8 / 0) | 0.80 (8) | 0.76 (9) | 0.107 | 2400.00 | 2400.00 |
| `t2_mad_g3_i9` | **0.17** (1 / 0) | 0.17 (2 / 0) | 0.14 (2) | 3.01 (13) | 0.281 | 4800.00 | 4800.00 |
| `t2_mad_g4_i12` | **0.31** (1 / 0) | 3.59 (22 / 0) | 3.36 (22) | 5.74 (23) | 0.381 | 8000.00 | 8000.00 |
| `t2_mad_rand_g2_i8` | **3.65** (43 / 0) | 3.20 (112 / 0) | 3.19 (112) | 4.07 (45) | 0.167 | 5975.00 | 5894.00 |
| `t2_mad_rand_g3_i9` | **19.05** (196 / 0) | 36.22 (188 / 0) | 36.15 (188) | 88.30 (682) | 0.302 | 7720.00 | 6060.00 |
| `t3_mkp_200` | **25.88** (250 / 14) | 115.66 (1135 / 16) | 239.51 (5000, `NodeLimit`) | 218.40 (5000, `NodeLimit`) | 0.141 | 12906.80 | 12955.46 |
| `t3_cflp_300` | **6.66** (1 / 28) | 20.26 (54 / 34) | 9.76 (116) | 9.83 (118) | 0.186 | 2187.30 | 2081.53 |
| `t3_lotsizing_504` | **84.57** (2 / 206) | 128.92 (376 / 206) | 250.05 (2625, `TimeLimit`) | 250.02 (2781, `TimeLimit`) | 0.786 | 13120.44 | 10518.99 |
| `t3_sched_1000` | **8.21** (31 / 55) | 30.47 (87 / 53) | 250.10 (1602, `TimeLimit`) | 250.11 (1615, `TimeLimit`) | 0.254 | 46818.28 | 46971.09 |
| `t3_mad_g5_i20` | **0.48** (1 / 0) | 3.50 (17 / 0) | 3.73 (17) | 0.56 (1) | 0.690 | 12000.00 | 12000.00 |
| `t3_mad_g6_i30` | **0.92** (1 / 0) | 9.36 (58 / 0) | 9.49 (58) | 15.22 (74) | 1.728 | 16800.00 | 16800.00 |
| `t3_mad_g10_i100` | **8.16** (2 / 0) | 23.87 (25 / 0) | 21.49 (25) | 250.25 (153, `TimeLimit`) | 2.757 | 88000.00 | 88000.00 |
| `t3_mad_g4_i1000` | **32.55** (1 / 0) | 35.30 (2 / 0) | 32.99 (2) | 251.35 (9, `TimeLimit`) | 61.238 | 208000.00 | 208000.00 |
<!-- END GENERATED:FULL_CHECKPOINT_TABLE -->

---

## 7. Linear Sum Assignment Benchmarks (`goblin/assign` vs. `scipy.optimize.linear_sum_assignment`)

The 22-family synthetic Linear Sum Assignment corpus ([`bench/assign_corpus.go`](../bench/assign_corpus.go), manifest in `testdata/assign_corpus/manifest.json`) evaluates pure-Go [`assign.LinearSumFlat`](../assign/assign.go) against SciPy's compiled C++ `rectangular_lsap` extension (`scipy.optimize.linear_sum_assignment`) across 200 randomized instances in warm state:
- **Bit-identical matrices**: every entry is generated from a 64-bit `SplitMix64` stream (`splitMix64At`) scaled by exact dyadic rationals ($2^{-k}$), and [`bench/scipy_assign_baseline.py`](../bench/scipy_assign_baseline.py) verifies the IEEE-754 SHA-256 digest of every family's canonical matrix against `manifest.json` before timing.
- **Pure in-process solver timing**: `scipy.optimize.linear_sum_assignment` calls its C++ extension in-process on a contiguous `float64` NumPy array, and [`bench/scipy_assign_baseline.py`](../bench/scipy_assign_baseline.py) stops the solve timer immediately upon return before computing the NumPy objective sum, so `SciPy Solve / goblin` compares in-memory solver execution directly.

### 7.1 Aggregate LSAP Workload Summary

<!-- BEGIN GENERATED:ASSIGN_TIER_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `SciPy Solve / goblin` GeoMean [Clustered 95% CI] | Pooled Trial `SciPy Solve / goblin` | Equal-Family `SciPy Total / goblin` | `goblin` Solve Trial (Med) Sum (ms) | SciPy Solve Trial (Med) Sum (ms) | Per-Instance `SciPy Solve / goblin` Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Micro/Small (`N <= 32`) | 6 (66) | **1.46x** [1.20x-1.78x] | 1.46x | 4.46x | 0.237 (0.0207) | 0.332 (0.0304) | 1.48x [0.76x-3.46x] |
| Tier 2: Medium / Target p90 (`64 <= N <= 256`) | 9 (99) | **2.99x** [1.89x-4.73x] | 2.99x | 2.75x | 9.745 (0.862) | 35.033 (3.168) | 2.61x [1.09x-16.94x] |
| Tier 3: Large Tail (`500 <= N <= 2000`) | 7 (35) | **2.77x** [1.80x-4.27x] | 2.77x | 3.62x | 246.241 (48.816) | 1023.063 (201.797) | 2.47x [1.43x-5.91x] |
| Square families ($m = n$) | 16 (146) | **2.70x** [1.98x-3.68x] | 2.64x | 3.66x | 250.893 (48.774) | 1046.688 (202.890) | 2.36x [0.76x-16.94x] |
| Rectangular families ($m \neq n$, wide and tall) | 6 (54) | **1.75x** [1.26x-2.44x] | 1.65x | 2.86x | 5.330 (0.925) | 11.740 (2.105) | 1.86x [0.90x-2.77x] |
| Degenerate / structured (ties, rank-1, geometric, sparse) | 7 (65) | **2.22x** [1.12x-4.41x] | 2.35x | 2.70x | 38.820 (6.778) | 68.973 (11.694) | 1.80x [0.76x-16.94x] |
| **All 22 synthetic LSAP families** | 22 (200) | **2.40x** [1.88x-3.06x] | 2.33x | 3.43x | 256.223 (49.699) | 1058.428 (204.995) | 2.06x [0.76x-16.94x] |
<!-- END GENERATED:ASSIGN_TIER_SUMMARY_TABLE -->

### 7.2 Full 22-Family LSAP Pipeline Comparison

<!-- BEGIN GENERATED:ASSIGN_PIPELINE_TABLE -->
| Problem ID | Shape ($m \times n$) | Family | Paired `SciPy Solve / goblin` | GoSolve Med (ms) | SciPySolve Med (ms) | GoTotal Med (ms) | SciPyTotal Med (ms) | Go Solve Mean $\pm$ SD (ms) | SciPy Solve Mean $\pm$ SD (ms) | Trial 0 Obj | Parity |
| :--- | :---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `a1_canon_4x4` | $4 \times 4$ | `canonical` | **1.90x** | 0.0005 | 0.0009 | 0.0006 | 0.0117 | $0.0005 \pm 0.0001$ | $0.0010 \pm 0.0004$ | 275.00 | `OK` |
| `a1_unif_10x10` | $10 \times 10$ | `uniform` | **1.46x** | 0.0018 | 0.0025 | 0.0020 | 0.0109 | $0.0018 \pm 0.0004$ | $0.0025 \pm 0.0005$ | 18107.93 | `OK` |
| `a1_ties_20x20` | $20 \times 20$ | `integer_ties` | **1.64x** | 0.0038 | 0.0066 | 0.0056 | 0.0163 | $0.0040 \pm 0.0015$ | $0.0065 \pm 0.0017$ | 4.00 | `OK` |
| `a1_wide_16x32` | $16 \times 32$ | `wide` | **1.18x** | 0.0037 | 0.0042 | 0.0056 | 0.0152 | $0.0036 \pm 0.0007$ | $0.0042 \pm 0.0008$ | 5044.66 | `OK` |
| `a1_tall_32x16` | $32 \times 16$ | `tall` | **1.18x** | 0.0037 | 0.0046 | 0.0056 | 0.0161 | $0.0041 \pm 0.0010$ | $0.0047 \pm 0.0009$ | 2840.65 | `OK` |
| `a1_sparse_24x24` | $24 \times 24$ | `sparse` | **1.54x** | 0.0071 | 0.0116 | 0.0120 | 0.0348 | $0.0075 \pm 0.0029$ | $0.0112 \pm 0.0020$ | 2261.00 | `OK` |
| `a2_unif_64x64` | $64 \times 64$ | `uniform` | **2.71x** | 0.0310 | 0.0762 | 0.0450 | 0.104 | $0.0282 \pm 0.0071$ | $0.0745 \pm 0.0106$ | 16825.55 | `OK` |
| `a2_unif_100x100` | $100 \times 100$ | `uniform` | **3.27x** | 0.0578 | 0.186 | 0.0901 | 0.242 | $0.0585 \pm 0.0089$ | $0.191 \pm 0.0286$ | 15794.03 | `OK` |
| `a2_ties_100x100` | $100 \times 100$ | `integer_ties` | **2.11x** | 0.0512 | 0.100 | 0.0904 | 0.153 | $0.0490 \pm 0.0045$ | $0.104 \pm 0.0152$ | 1.00 | `OK` |
| `a2_geom_100x100` | $100 \times 100$ | `geometric` | **1.58x** | 0.152 | 0.234 | 0.178 | 0.284 | $0.164 \pm 0.0478$ | $0.255 \pm 0.0489$ | 610058.93 | `OK` |
| `a2_rank1_100x100` | $100 \times 100$ | `rank1` | **11.72x** | 0.0663 | 0.736 | 0.0861 | 0.820 | $0.0635 \pm 0.0120$ | $0.732 \pm 0.0190$ | 20173201.47 | `OK` |
| `a2_wide_80x200` | $80 \times 200$ | `wide` | **1.94x** | 0.0383 | 0.0756 | 0.0733 | 0.153 | $0.0402 \pm 0.0064$ | $0.0778 \pm 0.0097$ | 3410.92 | `OK` |
| `a2_tall_200x80` | $200 \times 80$ | `tall` | **2.04x** | 0.0413 | 0.0853 | 0.0703 | 0.164 | $0.0435 \pm 0.0109$ | $0.0874 \pm 0.0090$ | 4329.48 | `OK` |
| `a2_max_128x128` | $128 \times 128$ | `maximize` | **3.56x** | 0.0851 | 0.306 | 0.116 | 0.396 | $0.0882 \pm 0.0151$ | $0.312 \pm 0.0332$ | 1233885.41 | `OK` |
| `a2_unif_256x256` | $256 \times 256$ | `uniform` | **3.90x** | 0.339 | 1.368 | 0.451 | 1.812 | $0.350 \pm 0.0642$ | $1.352 \pm 0.130$ | 14858.73 | `OK` |
| `a3_unif_500x500` | $500 \times 500$ | `uniform` | **3.75x** | 1.333 | 5.570 | 2.107 | 8.429 | $1.520 \pm 0.291$ | $5.635 \pm 0.415$ | 16720.22 | `OK` |
| `a3_ties_500x500` | $500 \times 500$ | `integer_ties` | **1.69x** | 0.935 | 1.584 | 1.539 | 4.406 | $0.931 \pm 0.0523$ | $1.574 \pm 0.0618$ | 0.00 | `OK` |
| `a3_geom_500x500` | $500 \times 500$ | `geometric` | **1.61x** | 5.563 | 9.021 | 5.868 | 11.039 | $6.198 \pm 2.326$ | $9.782 \pm 2.817$ | 1396753.69 | `OK` |
| `a3_wide_250x1000` | $250 \times 1000$ | `wide` | **2.44x** | 0.369 | 0.892 | 0.792 | 4.121 | $0.372 \pm 0.0285$ | $0.906 \pm 0.0624$ | 2515.07 | `OK` |
| `a3_tall_1000x250` | $1000 \times 250$ | `tall` | **2.16x** | 0.469 | 1.044 | 0.911 | 4.400 | $0.493 \pm 0.0678$ | $1.059 \pm 0.0434$ | 2394.37 | `OK` |
| `a3_unif_1000x1000` | $1000 \times 1000$ | `uniform` | **4.98x** | 6.192 | 30.434 | 8.584 | 41.208 | $6.149 \pm 0.250$ | $30.689 \pm 2.505$ | 16203.23 | `OK` |
| `a3_unif_2000x2000` | $2000 \times 2000$ | `uniform` | **4.64x** | 33.956 | 153.253 | 42.793 | 213.504 | $33.586 \pm 4.253$ | $154.967 \pm 9.523$ | 16450.52 | `OK` |
<!-- END GENERATED:ASSIGN_PIPELINE_TABLE -->

### 7.3 LSAP Scalar vs. `GOEXPERIMENT=simd`

In [`assign/solver.go`](../assign/solver.go), [`simd.AllAbsLE64With`](../internal/simd/kernels_amd64.go) and [`simd.ValidateAndNegate64With`](../internal/simd/assign_amd64.go) validate finite cost bounds via AVX2 checks whenever `len(cost) >= 32` (while the fused `colReduceValidateSquare` fast path skips `AllAbsLE64With` on finite square `Minimize` matrices and dispatches `ColReduceValidateRows64With` only for $n \ge 32$), [`simd.Transpose64With`](../internal/simd/assign_amd64.go) handles tall transposes with $\text{rows} \ge 8$ and $\text{cols} \ge 8$, [`simd.MinReducedSkip64With`](../internal/simd/assign_amd64.go) accelerates reduction-transfer slack scans in `preprocessSquareJV` ($n \ge 32$), [`simd.Min2ReducedRow64With`](../internal/simd/kernels_amd64.go) accelerates first/second reduced-minimum scans in `preprocessRectangularBV` and `augmentingRowReduction` at `minAVX2Min2Len = 256` (`minAVX512Min2Len = 128`), and [`simd.InitReducedRow64With`](../internal/simd/kernels_amd64.go) runs on a slice of length $\max(m, n) \ge 32$ at the start of each Dijkstra augmentation. All vector kernels clean upper `YMM` state via `StoreArray` + `ClearAVXUpperBits()` (`VZEROUPPER`) before scalar operations; exact per-family verdicts appear in the generated table below.

<!-- BEGIN GENERATED:ASSIGN_SIMD_SUMMARY -->
- **Negative controls** (`max(rows, cols) < 32` with no `>= 8x8` tall transpose and either fused square `Minimize` non-sparse path or `rows * cols < 32`, so no AVX2 kernel runs): 2 of 3 have a 95% interval excluding 1.
- **Instances where AVX2 kernels run** (`max(rows, cols) >= 32`, tall `rows > cols` with `>= 8x8`, or fallback `AllAbsLE64`/`ValidateAndNegate64` at `rows * cols >= 32`): 15 faster, 0 slower, 4 with no detectable effect, out of 19.
<!-- END GENERATED:ASSIGN_SIMD_SUMMARY -->

<!-- BEGIN GENERATED:ASSIGN_SIMD_TABLE -->
| Problem ID | Shape ($m \times n$) | `max(m, n)` | AVX2 kernels reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | :---: | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `a1_canon_4x4` | $4 \times 4$ | 4 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.93x [0.88x-0.98x] | 0.0005 | 0.0005 | 11 |
| `a1_unif_10x10` | $10 \times 10$ | 10 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.04x [1.00x-1.08x] | 0.0018 | 0.0017 | 11 |
| `a1_ties_20x20` | $20 \times 20$ | 20 | no (control) | identical source | 0.98x [0.94x-1.01x] | 0.0038 | 0.0040 | 11 |
| `a1_wide_16x32` | $16 \times 32$ | 32 | possible | no detectable effect | 0.99x [0.84x-1.18x] | 0.0037 | 0.0036 | 11 |
| `a1_tall_32x16` | $32 \times 16$ | 32 | possible | SIMD faster | 1.13x [1.09x-1.17x] | 0.0037 | 0.0035 | 11 |
| `a1_sparse_24x24` | $24 \times 24$ | 24 | possible | no detectable effect | 1.02x [0.95x-1.10x] | 0.0071 | 0.0069 | 11 |
| `a2_unif_64x64` | $64 \times 64$ | 64 | possible | SIMD faster | 1.23x [1.20x-1.26x] | 0.0310 | 0.0249 | 11 |
| `a2_unif_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.33x [1.23x-1.44x] | 0.0578 | 0.0449 | 11 |
| `a2_ties_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.47x [1.20x-1.81x] | 0.0512 | 0.0323 | 11 |
| `a2_geom_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.72x [1.55x-1.92x] | 0.152 | 0.0862 | 11 |
| `a2_rank1_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.27x [1.16x-1.40x] | 0.0663 | 0.0499 | 11 |
| `a2_wide_80x200` | $80 \times 200$ | 200 | possible | no detectable effect | 1.24x [0.94x-1.64x] | 0.0383 | 0.0304 | 11 |
| `a2_tall_200x80` | $200 \times 80$ | 200 | possible | no detectable effect | 0.95x [0.55x-1.65x] | 0.0413 | 0.0320 | 11 |
| `a2_max_128x128` | $128 \times 128$ | 128 | possible | SIMD faster | 1.34x [1.20x-1.49x] | 0.0851 | 0.0623 | 11 |
| `a2_unif_256x256` | $256 \times 256$ | 256 | possible | SIMD faster | 1.60x [1.54x-1.66x] | 0.339 | 0.208 | 11 |
| `a3_unif_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 1.93x [1.61x-2.32x] | 1.333 | 0.775 | 5 |
| `a3_ties_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.49x [2.32x-2.67x] | 0.935 | 0.363 | 5 |
| `a3_geom_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.70x [2.61x-2.80x] | 5.563 | 2.022 | 5 |
| `a3_wide_250x1000` | $250 \times 1000$ | 1000 | possible | SIMD faster | 1.55x [1.13x-2.13x] | 0.369 | 0.231 | 5 |
| `a3_tall_1000x250` | $1000 \times 250$ | 1000 | possible | SIMD faster | 1.68x [1.38x-2.03x] | 0.469 | 0.285 | 5 |
| `a3_unif_1000x1000` | $1000 \times 1000$ | 1000 | possible | SIMD faster | 1.52x [1.46x-1.58x] | 6.192 | 4.120 | 5 |
| `a3_unif_2000x2000` | $2000 \times 2000$ | 2000 | possible | SIMD faster | 1.39x [1.24x-1.57x] | 33.956 | 25.679 | 5 |
<!-- END GENERATED:ASSIGN_SIMD_TABLE -->

---

## 8. Production Binary Footprint and Linker Dead-Code Elimination

The `goblin-bench -binary-size` mode compiles four standalone `CGO_ENABLED=0` programs in an isolated temporary module against the live workspace across both default `go build` and `GOEXPERIMENT=simd`, saving compiled artifact sizes and `go tool nm -size` symbol counts to `bench/results/goblin_binary_size.json`. [`ValidateBinarySizeTelemetry`](../bench/docgen.go) rejects the telemetry bundle if `assign_default` links any `math/big`, `encoding/json`, `VIPR`, or `Certif` symbols, if `goblin_default` links any `encoding/json`, `VIPR`, or `Certif` symbols, or if any profile links `encoding/json`:

<!-- BEGIN GENERATED:BINARY_SIZE_TABLE -->
| Profile | Default Raw / Stripped (KiB) | `GOEXPERIMENT=simd` Raw / Stripped (KiB) | Stripped Delta vs. Default | `goblin` Text (KiB) | `math/big` Syms | `encoding/json` Syms | `VIPR` Syms | `Certif` Syms |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `assign` default (`LinearSum` + `SolveInto`) | 2822.8 / **1768.2** | 2858.1 / **1832.2** | baseline | 118.7 | `0` | `0` | `0` | `0` |
| `assign` certified (`+ assign.WithCertified(true)`) | 2942.9 / **1844.2** | 2980.6 / **1916.2** | +76.0 KiB (+4.3%) | 177.2 | `0` | `0` | `0` | `17` |
| `goblin` default (`Model.Solve`, `DefaultOptions`) | 5920.9 / **3780.2** | 5805.0 / **3800.2** | baseline | 1170.7 | `130` | `0` | `0` | `0` |
| `goblin` certified + VIPR (`+ WithCertified + WithVIPRTrace`) | 7405.8 / **4788.2** | 7264.0 / **4804.2** | +1008.0 KiB (+26.7%) | 1765.0 | `159` | `0` | `220` | `20` |
<!-- END GENERATED:BINARY_SIZE_TABLE -->

---

## 9. Pure-Go vs. In-Process C++ CBC Performance Analysis

Comparing isolated unpresolved `Root LP` timings, paired trial ratios, and solver-core checkpoints (`CP5 +Presolve`, `CP6 +Cuts`, `CP7 Full`) between `BackendGo` and in-process `BackendCBC` (`c1c171ec`) removes Python MPS formatting and OS process-spawn overhead across all 31 synthetic families and highlights four structural trade-offs on large degenerate LPs and heavy-tail branch-and-cut models:

<!-- BEGIN GENERATED:CBC_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `BackendCBC / BackendGo` Total [Clustered 95% CI] | Equal-Family `BackendCBC / BackendGo` Solve [Clustered 95% CI] | `BackendGo` Trial (Med) Sum (ms) | `BackendCBC` Trial (Med) Sum (ms) | Per-Instance `CBC / Go` Total Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Micro-models (`N <= 26`) | 10 (110) | **18.35x** [8.02x-42.00x] | **39.54x** [12.58x-124.32x] | 9.5 (0.8) | 156.4 (14.7) | 15.01x [2.91x-107.34x] |
| Tier 2: Medium MILPs (`30 <= N <= 84`) | 13 (143) | **5.52x** [4.03x-7.56x] | **6.17x** [4.29x-8.88x] | 570.6 (38.7) | 1780.7 (159.1) | 5.81x [0.59x-41.55x] |
| Tier 3: Large MILPs (`145 <= N <= 4036`) | 8 (40) | **3.80x** [2.13x-6.78x] | **4.18x** [2.25x-7.75x] | 938.4 (175.3) | 2768.3 (544.0) | 3.76x [0.39x-13.10x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **4.66x** [3.17x-6.86x] | **4.88x** [3.22x-7.41x] | 1165.3 (164.0) | 3060.3 (400.8) | 5.16x [0.59x-41.55x] |
| All 31 synthetic families | 31 (293) | **7.39x** [5.07x-10.76x] | **10.16x** [6.07x-17.01x] | 1518.4 (214.8) | 4705.5 (717.8) | 6.78x [0.39x-107.34x] |
<!-- END GENERATED:CBC_SUMMARY_TABLE -->

### 9.1 MAD Group-Item Allocation (`BackendGo` vs. `BackendCBC` and `COIN-OR CLP`)

The 11 MAD corpus families ($N = G(I + T + 3)$ variables, $M = G(2T + 3) + I$ constraints) separate solver behavior into three scaling regimes:

<!-- BEGIN GENERATED:MAD_CBC_GAP_TABLE -->
| Problem ID | $G \times I$ ($N \times M$) | Paired `Go / CBC` | Go Total Med (ms) | CBC Total Med (ms) | Root LP (`Go / CBC`) | Go Solve (ms / nodes / iters) | CBC Solve (ms / nodes / iters) | Go Root LP (ms / iters) | CBC Root LP (ms / iters) |
| :--- | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `t1_mad_g2_i4` | $2 \times 4$ ($26 \times 34$) | **0.08x** | 0.09 | 1.16 | 0.68x | 0.05 (1 / 19) | 1.12 (0 / 0) | 0.097 (28) | 0.142 (19) |
| `t1_mad_rand_g2_i4` | $2 \times 4$ ($26 \times 34$) | **0.07x** | 0.51 | 7.66 | 0.71x | 0.48 (2 / 72) | 7.61 (14 / 44) | 0.112 (30) | 0.158 (18) |
| `t2_mad_g2_i8` | $2 \times 8$ ($34 \times 38$) | **0.13x** | 0.18 | 1.34 | 0.69x | 0.14 (1 / 26) | 1.28 (0 / 0) | 0.107 (33) | 0.155 (21) |
| `t2_mad_g3_i9` | $3 \times 9$ ($54 \times 54$) | **0.17x** | 0.29 | 1.74 | 1.04x | 0.17 (1 / 40) | 1.68 (0 / 0) | 0.281 (58) | 0.270 (40) |
| `t2_mad_g4_i12` | $4 \times 12$ ($84 \times 72$) | **0.17x** | 0.40 | 2.12 | 0.89x | 0.31 (1 / 51) | 2.02 (0 / 0) | 0.381 (80) | 0.429 (63) |
| `t2_mad_rand_g2_i8` | $2 \times 8$ ($34 \times 38$) | **0.33x** | 3.74 | 11.54 | 1.04x | 3.65 (43 / 483) | 11.49 (28 / 146) | 0.167 (38) | 0.160 (24) |
| `t2_mad_rand_g3_i9` | $3 \times 9$ ($54 \times 54$) | **0.32x** | 19.12 | 81.92 | 0.99x | 19.05 (196 / 2289) | 81.85 (216 / 1352) | 0.302 (65) | 0.305 (54) |
| `t3_mad_g5_i20` | $5 \times 20$ ($145 \times 95$) | **0.11x** | 0.65 | 6.36 | 0.98x | 0.48 (1 / 75) | 6.21 (0 / 0) | 0.690 (91) | 0.708 (94) |
| `t3_mad_g6_i30` | $6 \times 30$ ($234 \times 120$) | **0.30x** | 1.20 | 4.06 | 1.51x | 0.92 (1 / 98) | 3.82 (0 / 0) | 1.728 (244) | 1.147 (149) |
| `t3_mad_g10_i100` | $10 \times 100$ ($1090 \times 250$) | **0.45x** | 9.43 | 28.19 | 0.71x | 8.16 (2 / 377) | 26.20 (0 / 0) | 2.757 (224) | 3.878 (319) |
| `t3_mad_g4_i1000` | $4 \times 1000$ ($4036 \times 1060$) | **0.22x** | 37.82 | 258.51 | 1.40x | 32.55 (1 / 2439) | 253.93 (0 / 0) | 61.238 (1900) | 43.846 (3128) |
<!-- END GENERATED:MAD_CBC_GAP_TABLE -->

1. **Small-to-Medium Planted-Gap MAD (`t1_mad_g2_i4` through `t3_mad_g5_i20`)**: Every structured `t*_mad_g*` instance has a zero root LP gap by design (`RootLPBound == OptimalObj`). Pure-Go closes those models at node 1 through presolve orbit fixing and root heuristics (`tryPropagatedRounding`, `tryRootSubMIP`, and `tryFractionalDiving` in [`heuristics.go`](../heuristics.go)) without C++ `CbcModel` and `CglPreProcess` setup costs.
2. **Large Planted-Gap MAD (`t3_mad_g6_i30`, `t3_mad_g10_i100`, `t3_mad_g4_i1000`)**: Pure-Go `Go Solve` closes these models at the root (exact node counts and solve times appear in the generated table above) because [`Presolve`](../presolve.go) verifies the $S_G$ group-permutation automorphism (`applyOrbitSymmetryBreaking`), fixes the $G \times G$ designated-item bijection to $I_G$, and eliminates $G^2$ binary variables and $2G$ assignment equations before the root LP runs, while [`FTRANSparseHint`](../lu.go) and [`BTRANSparseHint`](../lu.go) restrict basis triangular sweeps to active index windows. On the unpresolved `Root LP` column:
   - **Equality Crash Basis (`t3_mad_g10_i100`)**: [`crashEqualityBasis`](../simplex.go) builds a lower-triangular, dual-feasible equality basis with analytical DSE weights.
   - **Dense-Row Coupling and Forrest-Tomlin Updates (`t3_mad_g4_i1000`)**: On 1,000-row bases, [`crashEqualityBasis`](../simplex.go) skips columns incident to coupling rows wider than 128 nonzeros so BFRT bound flips retain sparse unit slacks, while [`lu.go`](../lu.go) performs in-place mutated-$U$ Forrest-Tomlin updates (`PushEtaSparse`) inside pre-allocated headroom arenas up to `maxEtaUpdates = 56`.
3. **Symmetric Random-Weight MAD (`t1_mad_rand_g2_i4`, `t2_mad_rand_g2_i8`, `t2_mad_rand_g3_i9`)**: Assigning dense random weights (`BuildMADRandom`) removes the zero-gap structure and forces Branch-and-Cut to prove optimality. In these models, [`Presolve`](../presolve.go) verifies exact $S_G$ group symmetry and fixes the $G \times G$ designated-item bijection to $I_G$, [`bab.go`](../bab.go) exits after round 1 when root cuts yield zero bound gain and purges slack root cuts via [`PurgeSlackCuts`](../simplex.go), and [`tryRootSubMIP`](../heuristics.go) enforces a 50% RINS integer-fixing gate on zero-cut roots. Comparing `CP7 Full` against `CP5 +Presolve` (`Presolve=on, Cuts=off, Heuristics=off`) in [Section 3](#mad-solver-core-checkpoint-progression) isolates the effect of cutting planes and primal heuristics on random-weight MAD search.

### 9.2 Non-MAD Corpus Comparison, Dispersion, and Checkpoint Trade-Offs

Across the non-MAD families, multi-row MIR cut aggregation (`separateAggregatedMIRCuts`), bound-cutoff strong-branching domain reductions (`selectBranchVar`), and globally valid in-tree cuts (`generateInTreeCutRound`) accelerate Branch-and-Cut convergence, while the generated `Go Total Mean +- SD` and `CBC Total Mean +- SD` columns capture seed-to-seed variance (for example outlier seeds in `t2_binpack_44`):

<!-- BEGIN GENERATED:NON_MAD_CBC_GAP_TABLE -->
| Problem ID | $N \times M$ | Paired `Go / CBC` | Go Total Mean $\pm$ SD (ms) | CBC Total Mean $\pm$ SD (ms) | Go CP7 Solve (ms / nodes / iters) | CBC Solve (ms / nodes / iters) | Go CP6 +Cuts (ms / nodes / cuts) | Go CP5 +Presolve (ms / nodes) |
| :--- | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `t3_mkp_200` | $200 \times 8$ | **0.56x** | $25.76 \pm 14.10$ | $42.79 \pm 20.23$ | 25.88 (250 / 2860) | 52.98 (154 / 1145) | 115.66 (1135 / 16) | 239.51 (5000, `NodeLimit`) |
| `t2_mkp_50` | $50 \times 8$ | **0.44x** | $7.55 \pm 8.06$ | $12.74 \pm 9.49$ | 5.32 (1 / 20) | 9.06 (0 / 8) | 16.24 (2 / 4) | 6.58 (118) |
| `t2_binpack_44` | $44 \times 14$ | **0.17x** | $1.35 \pm 0.90$ | $6.86 \pm 2.16$ | 1.02 (2 / 43) | 6.24 (0 / 8) | 1.80 (5 / 6) | 9.50 (772) |
| `t3_cflp_300` | $300 \times 34$ | **0.13x** | $9.02 \pm 6.11$ | $59.49 \pm 12.87$ | 6.66 (1 / 119) | 52.60 (18 / 483) | 20.26 (54 / 34) | 9.76 (116) |
| `t3_lotsizing_504` | $504 \times 336$ | **0.66x** | $74.95 \pm 49.26$ | $100.15 \pm 62.46$ | 84.57 (2 / 1351) | 75.91 (10 / 377) | 128.92 (376 / 206) | 250.05 (2625, `TimeLimit`) |
| `t3_sched_1000` | $1000 \times 100$ | **0.15x** | $11.16 \pm 6.17$ | $65.52 \pm 5.36$ | 8.21 (31 / 917) | 64.17 (0 / 76) | 30.47 (87 / 53) | 250.10 (1602, `TimeLimit`) |
<!-- END GENERATED:NON_MAD_CBC_GAP_TABLE -->

<!-- BEGIN GENERATED:NON_MAD_CBC_NOTES -->
- **Bin-packing tail behavior on `t2_binpack_44`**: pure-Go `BackendGo` ($1.35 \pm 0.90$ ms mean, 1.05 ms median) leads in-process `BackendCBC` ($6.86 \pm 2.16$ ms mean, 6.27 ms median) with a **5.87x** `BackendCBC / BackendGo` geometric-mean speedup (`Go / CBC = 0.17x`), running slower on 0 of 11 trials (peaking at 3.24 ms vs. 12.17 ms), with `CP5 +Presolve` at 9.50 ms vs. `CP6 +Cuts` at 1.80 ms.
<!-- END GENERATED:NON_MAD_CBC_NOTES -->
- **Bounded node budget on `coinor_capplan1`**: on the largest held-out public MILP in `testdata/public/manifest.json` (`coinor_capplan1`, 2,172 variables and 726 constraints), [`public_benchmarks_test.go`](../public_benchmarks_test.go) runs `BackendGo` under a bounded 25-node budget with cuts and heuristics disabled (`WithCuts(false)`, `WithHeuristics(false)`, `WithMaxNodes(25)`) to verify a valid global dual lower bound at `StatusNodeLimit`, whereas in-process `BackendCBC` solves the same instance to `StatusOptimal` without node, cut, or heuristic caps.

---

## 10. Reproducing Benchmarks and Syncing Documentation

Run all commands from the `goblin/` repository root on a quiet host so that all ten telemetry files record uniform `git_commit`, `source_fingerprint`, and `uname_release`:

```bash
# 0. Build the vendored COIN-OR CBC/CLP C++ stack with -DNDEBUG into third_party/Cbc/dist (once per checkout)
./scripts/build_cbc.sh

# 1. Unit, regression, 293-trial CBC parity, 21-instance public suite, and documentation gates
go test ./...
GOEXPERIMENT=simd go test ./...
go test -tags=cbc ./...

# 2. Regenerate the deduplicated 31-family PuLP JSON and multi-trial JSONL corpus in testdata/corpus/
go run ./cmd/goblin-bench -generate-corpus

# 3. Commit code changes first so every telemetry file records clean git provenance.
git status --short   # must be empty for git_dirty=false provenance

# 4. Warm-state Python PuLP + COIN-OR CBC (c1c171ec) baseline, pinned to one performance core
CBC_BIN=./third_party/Cbc/dist/bin/cbc taskset -c 2 python3 bench/python_baseline.py --corpus-dir testdata/corpus --out-json bench/results/python_baseline.json --workers 1

# 5. Warm-state goblin benchmarks across separate Default, GOEXPERIMENT=simd, and C++ CBC builds, pinned to CPU 2
go build -o /tmp/goblin-bench-default ./cmd/goblin-bench
GOEXPERIMENT=simd go build -o /tmp/goblin-bench-simd ./cmd/goblin-bench
go build -tags=cbc -o /tmp/goblin-bench-cbc ./cmd/goblin-bench
taskset -c 2 /tmp/goblin-bench-default -backend go -workers 1 -out bench/results/goblin_scalar.json
taskset -c 2 /tmp/goblin-bench-simd -backend go -workers 1 -out bench/results/goblin_simd.json
taskset -c 2 /tmp/goblin-bench-cbc -backend cbc -workers 1 -out bench/results/goblin_cbc.json

# 6. Warm-state SciPy, goblin/assign, binary-size, and isolated combinatorial MAD benchmarks, pinned to CPU 2
taskset -c 2 python3 bench/scipy_assign_baseline.py --corpus-dir testdata/assign_corpus --out-json bench/results/scipy_assign_baseline.json
taskset -c 2 /tmp/goblin-bench-default -assign -out bench/results/goblin_assign_scalar.json
taskset -c 2 /tmp/goblin-bench-simd -assign -out bench/results/goblin_assign_simd.json
taskset -c 2 /tmp/goblin-bench-default -binary-size -out bench/results/goblin_binary_size.json
taskset -c 2 /tmp/goblin-bench-cbc -mad -out bench/results/goblin_mad.json
CBC_BIN=./third_party/Cbc/dist/bin/cbc taskset -c 2 python3 bench/python_mad_baseline.py --corpus-dir testdata/mad_corpus --goblin-bench /tmp/goblin-bench-default --out-json bench/results/python_mad_baseline.json
rm -f /tmp/goblin-bench-default /tmp/goblin-bench-simd /tmp/goblin-bench-cbc

# 7. Render README.md, docs/benchmarks.md, and bench/results/final_report.md from the telemetry
go run ./cmd/goblin-bench -sync-docs

# 8. Verify documentation, parity, symbol identifiers, and provenance (exits non-zero on any failure)
go run ./cmd/goblin-bench -check-docs

# 9. Differential tests against CBC and SciPy on freshly generated random instances
python3 bench/difftest_cbc.py --instances 400 --seed 1
python3 bench/difftest_assign.py --instances 500 --seed 1

# 10. Hot-path compiler, disassembly, and Amdahl's Law profile audit (scalar and SIMD)
go run ./cmd/goblin-optcheck -benchtime=200ms
go run ./cmd/goblin-optcheck -simd -benchtime=200ms

# 11. Lean 4 Prove Lane build (78 jobs), arm64 + amd64 ELF verification, CLI/JSONL checks, and 42 default-build Fuzz corpora
./scripts/verify_formal.sh
PYTHONDONTWRITEBYTECODE=1 python3 scripts/extract_elf_track5.py --verify
PYTHONDONTWRITEBYTECODE=1 python3 scripts/extract_amd64_track5e.py --verify

# 12. Optional on-demand target-silicon verification (ephemeral GCE n4-standard-4 AVX-512 + linux/arm64)
./scripts/verify_target_silicon.sh --dry-run
./scripts/verify_target_silicon.sh
```

Running `go test ./...` also executes `TestDocumentationAndBenchmarkSync`, which validates corpus dimensions, parity, symbol identifiers, provenance, formal inventory blocks, and every generated table across `README.md`, `docs/index.md`, `docs/benchmarks.md`, `docs/formal-verification.md`, and `bench/results/final_report.md`.

<!-- BEGIN GENERATED:BENCHMARKS_FORMAL_SUMMARY -->
Automated formal inventory across the workspace covers `24` Lean files (`53,912` LOC: `1,325` authored `theorem` and `lemma` declarations, `5,876` kernel `TheoremInfo` entries, and `220` axiom locks), `6` Go certification files (`21,306` LOC) paired with `31` formal and certified test files (`35,373` LOC), and `50` `Fuzz*` targets (`42` default-build across `./...` plus `8` `-tags=cbc`, matching [`scripts/gcp-fuzz/targets.tsv`](../scripts/gcp-fuzz/targets.tsv)).
<!-- END GENERATED:BENCHMARKS_FORMAL_SUMMARY -->

---

## 11. Combinatorial Group-Item Allocation Benchmarks (`Model.Solve` vs. Pure Branch-and-Cut)

The isolated 13-family combinatorial MAD corpus ([`bench/mad_corpus.go`](../bench/mad_corpus.go), manifest in `testdata/mad_corpus/manifest.json`) evaluates default algebraic `Model.Solve` (automatic structural detection routed to `internal/mad`, alongside internal `StrategyDP` and `StrategyBruteForce` breakdowns when DFS states are at most `MaxDFSStates = 250,000`) against 250 ms-capped pure Branch-and-Cut solves (`Model.Solve` with `WithCombinatorialSearch(false)` and `WithMaxNodes(0)` on `BackendGo`, in-process C++ `BackendCBC`, and end-to-end Python `PuLP + CBC` subprocess execution via [`bench/python_mad_baseline.py`](../bench/python_mad_baseline.py)) across 131 randomized trials. Section 3's 31-family LP/MILP suite explicitly passes `WithCombinatorialSearch(false)` so pure Branch-and-Cut telemetry remains un-obfuscated.

- **Corpus structure**: `pmad_base_g10_i2` defines the canonical 10-group, 2-item, 6-period PMAD base instance on Trial 0 (`Objective = 24137`, `Assignment = [6, 9]`), 8 PMAD families span $G \in \{6, 10, 20\}$, $I \in \{4..12\}$, and $\lambda \in \{0.25, 1.0\}$ (`RoundWeight = 6 * lambda`), and 4 `mad_comb_rand_*` families mirror `BuildMADRandom` weights with `DesignatedItems = [I-G..I-1]` and `RoundWeight = 1.0`.
- **Parity and containment**: `CheckMADParity` requires `1e-9` objective parity across default `Model.Solve`, internal `StrategyDP`, and `StrategyBruteForce`, and `[BestBound, Incumbent]` containment plus `1e-5` `StatusOptimal` parity across the 250 ms-capped MILP baselines (`BackendGo`, in-process `BackendCBC`, and Python `PuLP + CBC`).

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Auto Trial (Med) Sum (ms) | DP Trial (Med) Sum (ms) | DFS Trial (Med) Sum (ms) | MILP Go Trial (Med) Sum (ms) [Opt] | In-Process CBC Trial (Med) Sum (ms) [Opt] | Python PuLP+CBC Trial (Med) Sum (ms) [Opt] | Equal-Family `MILP Go / Auto` [95% CI] | Equal-Family `CBC / Auto` [95% CI] | Equal-Family `Python / Auto` [95% CI] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| PMAD base (`G = 10, I = 2`) | 1 (11) | 0.377 (0.0343) | 0.108 (0.0099) | 1.068 (0.0969) | 922.4 (17.5) [8/11] | 771.7 (68.3) [11/11] | 1820.2 (207.0) [11/11] | **857.1x** | **1856.3x** | **3980.1x** |
| PMAD small & medium (`I <= 10`) | 6 (66) | 106.680 (9.649) | 103.198 (9.383) | 418.104 (37.711) [2/6] | 15759.9 (1500.6) [9/66] | 12972.6 (1177.9) [25/66] | 16311.3 (1483.0) [23/66] | **398.8x** [71.8x-2215.7x] | **293.8x** [76.8x-1123.1x] | **411.2x** [82.1x-2059.6x] |
| PMAD large (`I = 12`) | 2 (10) | 337.454 (68.262) | 333.845 (66.463) | skip (>250k) | 2502.3 (500.3) [0/10] | 2547.2 (508.8) [0/10] | 2771.1 (555.0) [0/10] | **7.9x** [0.1x-806.6x] | **8.1x** [0.1x-739.7x] | **8.8x** [0.1x-556.3x] |
| Random-weight MAD controls (`I <= 12`) | 4 (44) | 5.334 (0.483) | 4.555 (0.408) | 311.825 (28.270) | 2281.9 (273.1) [38/44] | 4023.3 (385.1) [34/44] | 5178.5 (525.7) [34/44] | **116.6x** [19.3x-705.9x] | **585.6x** [267.3x-1282.8x] | **1095.7x** [494.0x-2430.3x] |
| **All 13 combinatorial MAD families** | 13 (131) | 449.844 (78.428) | 441.706 (76.265) | 730.997 (66.078) [7/13] | 21466.5 (2291.6) [55/131] | 20314.9 (2140.1) [70/131] | 26081.1 (2770.7) [68/131] | **158.5x** [50.0x-502.7x] | **240.7x** [80.1x-723.5x] | **366.2x** [105.1x-1275.9x] |
<!-- END GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
| Problem ID | $G \times I \times T$ | $\lambda$ | Auto Strategy | Auto Med (ms) | DP Med (ms) | DFS Med (ms) | MILP Go 250 ms | In-Process CBC 250 ms | Python PuLP+CBC 250 ms | Trial 0 Obj | Parity |
| :--- | :---: | ---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `pmad_base_g10_i2` | $10 \times 2 \times 6$ | 1.00 | `DP` | 0.0343 | 0.0099 | 0.0969 | 17.51 (8/11 opt) | 68.32 (`Optimal`) | 206.98 (`Optimal`) | 24137.0 | `OK` |
| `pmad_g6_i6_lam025` | $6 \times 6 \times 6$ | 0.25 | `DP` | 0.119 | 0.0933 | 28.356 | 250.04 (5/11 opt) | 108.79 (`Optimal`) | 199.39 (`Optimal`) | 13259.5 | `OK` |
| `pmad_g6_i10_lam10` | $6 \times 10 \times 6$ | 1.00 | `DP` | 3.048 | 3.080 | skip (>250k) | 250.12 (`TimeLimit`) | 251.83 (`TimeLimit`) | 274.51 (`TimeLimit`) | 14018.0 | `OK` |
| `pmad_g6_i12_lam025` | $6 \times 12 \times 6$ | 0.25 | `DP` | 22.189 | 21.767 | skip (>250k) | 250.06 (`TimeLimit`) | 251.86 (`TimeLimit`) | 267.12 (`TimeLimit`) | 9787.0 | `OK` |
| `pmad_g10_i4_lam025` | $10 \times 4 \times 6$ | 0.25 | `DP` | 0.0695 | 0.0360 | 9.355 | 250.04 (4/11 opt) | 57.49 (`Optimal`) | 157.10 (`Optimal`) | 23954.0 | `OK` |
| `pmad_g10_i8_lam10` | $10 \times 8 \times 6$ | 1.00 | `DP` | 0.837 | 0.782 | skip (>250k) | 250.12 (`TimeLimit`) | 253.16 (2/11 opt) | 282.48 (`TimeLimit`) | 21928.0 | `OK` |
| `pmad_g10_i10_lam025` | $10 \times 10 \times 6$ | 0.25 | `DP` | 5.240 | 5.111 | skip (>250k) | 250.16 (`TimeLimit`) | 252.23 (1/11 opt) | 283.05 (1/11 opt) | 22570.0 | `OK` |
| `pmad_g20_i6_lam10` | $20 \times 6 \times 6$ | 1.00 | `DP` | 0.335 | 0.281 | skip (>250k) | 250.16 (`TimeLimit`) | 254.36 (`TimeLimit`) | 286.47 (`TimeLimit`) | 43530.0 | `OK` |
| `pmad_g20_i12_lam10` | $20 \times 12 \times 6$ | 1.00 | `DP` | 46.074 | 44.696 | skip (>250k) | 250.29 (`TimeLimit`) | 256.94 (`TimeLimit`) | 287.84 (`TimeLimit`) | 38256.0 | `OK` |
| `mad_comb_rand_g2_i4` | $2 \times 4 \times 6$ | 0.00 | `BruteForce` | 0.0185 | 0.0042 | 0.0023 | 0.58 (`Optimal`) | 12.10 (`Optimal`) | 37.29 (`Optimal`) | 4601.0 | `OK` |
| `mad_comb_rand_g2_i8` | $2 \times 8 \times 6$ | 0.00 | `BruteForce` | 0.0407 | 0.0340 | 0.0202 | 3.40 (`Optimal`) | 14.77 (`Optimal`) | 47.94 (`Optimal`) | 5975.0 | `OK` |
| `mad_comb_rand_g3_i9` | $3 \times 9 \times 6$ | 0.00 | `DP` | 0.0699 | 0.0473 | 0.273 | 19.08 (`Optimal`) | 106.98 (`Optimal`) | 175.90 (`Optimal`) | 7720.0 | `OK` |
| `mad_comb_rand_g4_i12` | $4 \times 12 \times 6$ | 0.00 | `DP` | 0.353 | 0.323 | 27.974 | 250.06 (5/11 opt) | 251.23 (1/11 opt) | 264.62 (1/11 opt) | 7905.0 | `OK` |
<!-- END GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
