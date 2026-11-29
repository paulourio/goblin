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
- **Unified telemetry source**: fingerprint `2d1d18590a689103` (working tree on top of commit `b6669bd0a0d6565d9f0665e4c64f468c07d11c5c`), Go toolchains default `go1.27.3-X:nodwarf5` and SIMD `go1.27.3-X:simd`, Linux kernel `6.18.64-gentoo-r1-x86_64`; the documentation gate rejects any telemetry file whose commit, fingerprint, toolchain SIMD mode, or kernel differs.
- **CPU affinity**: goblin `2`; Python + CBC `2`; Python + SciPy `2`.
- **Python MILP reference**: PuLP `4.2.0`, `CBC devel (git:c1c171ec)` (`cbc`, SHA-256 `0be2af228dd0056d`, `ratioGap=1e-6`, `allowableGap=1e-6`).
- **Python LSAP reference**: SciPy `1.18.1` (`scipy.optimize.linear_sum_assignment`, C++ `rectangular_lsap`), NumPy `2.5.4`.
- **CBC subprocess spawn floor**: 6.39 ms median on a 1-variable MILP and 6.02 ms median on a 1-variable LP (measured separately for provenance; summary tables report unadjusted wall times and paired ratios without floor subtraction).
- **goblin `WithCBC()` backend**: COIN-OR CBC/CLP `devel` (commit `c1c171ec`, vendored in `third_party/Cbc` and built with `-O3 -DNDEBUG`), linked in-process through `cgo` when built with `-tags cbc` (`gb.WithCBC()`). Both Python `PuLP + CBC` and in-process `BackendCBC` run the same `c1c171ec` solver stack at matching `1e-6` relative and absolute MIP gap tolerances; untouched default settings map `MaxCutPasses` to `passC = 30` on `BackendCBC`, neither backend caps nodes by default, and both honor explicit `WithMaxNodes` and `WithMaxCutPasses` overrides.
<!-- END GENERATED:PROVENANCE -->

- **Single-threaded, sequential, pinned execution**: every solve runs single-threaded (`threads=1` in CBC, one goroutine in `gb.SolveCompiled`), all harnesses run with `workers=1` in a single session on the same Linux kernel, and every harness is pinned with `taskset` to the same performance core, which the provenance block above records as CPU affinity. On the benchmark host, `lscpu -e` lists the i9-13900K P-core threads on CPUs 0-8, 10, and 12-15 and the 4.3 GHz E-cores on CPUs 16-31; CPUs 9 and 11 are offline, and CPUs 8 and 10 boost to 5.8 GHz against 5.5 GHz on the other P-cores. Unpinned runs migrate between core types and introduce bimodal variance. Hyperthread siblings share one physical core (CPUs 0 and 1, 2 and 3, 4 and 5, 6 and 7, 12 and 13, 14 and 15), so a pinned run also needs an idle sibling.
- **Warm state**: each harness runs an untimed worker warmup (`_init_worker` in [`bench/python_baseline.py`](../bench/python_baseline.py), `warmWorker` in [`cmd/goblin-bench/main.go`](../cmd/goblin-bench/main.go)), then 2 untimed warmup solves per family on Tiers 1-2 and 1 on Tier 3.
- **Synthetic corpus and held-out public benchmarks**: each synthetic family in `testdata/corpus/trials/<id>.jsonl` holds 11 distinct seeded problem instances (Tiers 1-2) or 5 (Tier 3), 293 instances across 31 synthetic families (including 8 planted-gap MAD families and 10 spawn-dominated Tier 1 micro-models, compared against Python `PuLP`+`cbc` subprocess in Sections 2 to 4 and in-process `BackendCBC` in Section 9); `WriteCorpusJSON` rejects duplicate trial payloads. Trial $k$ is the identical problem instance in every harness, enabling paired per-instance ratios rather than repeated runs on a fixed matrix. Complementing the synthetic timing corpus, [`public_benchmarks_test.go`](../public_benchmarks_test.go) verifies optimal status, objective parity, and primal feasibility across 14 held-out Netlib LPs and 6 MIPLIB 3.0 MIPs in `testdata/public/manifest.json`, plus a valid dual lower bound under a 25-node budget with cuts and heuristics disabled (`WithCuts(false)`, `WithHeuristics(false)`, `WithMaxNodes(25)`) on `coinor_capplan1` (`21` public instances total).
- **Metrics**: per randomized instance, `PyPrep` sums JSON parse and PuLP model build (`t_parse + t_build`, while MPS formatting `t_format` is recorded separately and included inside `t_solve`), whereas `GoPrep` sums `FromPuLPJSONBytes` parse/build (`t_parse + t_build`, with `t_build = 0`) and `Model.Compile()` (`t_compile`). Aggregate tables report equal-family geometric means with family-clustered 95% Student-$t_{F-1}$ intervals alongside pooled trial geometric means, both multi-trial and family-median wall-clock sums, and full per-instance `[Min-Max]` ranges without floor clamping.
- **Parity**: the benchmark gate requires both `goblin` pure-Go builds and `goblin (CBC)` to match CBC's canonical and per-trial statuses, objectives, and root LP relaxation objectives across all 293 instances within a relative tolerance of `1e-5` under matching `1e-6` MIP gap tolerances.

---

## 2. Aggregate Workload Summary

<!-- BEGIN GENERATED:TIER_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `Py / Go` GeoMean [Clustered 95% CI] | Pooled Trial `Py / Go` | Equal-Family `Go / CBC` | `Go` Trial (Med) Sum (ms) | `CBC` Trial (Med) Sum (ms) | `Py` Trial (Med) Sum (ms) | Per-Instance `Py / Go` Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Canonical micro-models (`N <= 26`, spawn-dominated) | 10 (110) | **395.45x** [176.34x-886.82x] | 395.45x | 0.05x | 8.7 (0.7) | 143.7 (13.4) | 1049.0 (98.6) | 649.81x [39.66x-2048.91x] |
| Tier 2: Target p90 MILPs (`30 <= N <= 84`) | 13 (143) | **19.28x** [11.63x-31.96x] | 19.28x | 0.18x | 530.4 (34.7) | 1635.5 (147.0) | 4234.7 (409.3) | 23.35x [1.30x-159.83x] |
| Tier 3: Large tail MILPs (`145 <= N <= 4036`) | 8 (40) | **9.75x** [4.56x-20.88x] | 9.75x | 0.26x | 862.9 (161.6) | 2441.8 (497.3) | 6074.2 (1045.6) | 9.93x [1.09x-72.57x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **12.35x** [7.28x-20.93x] | 13.57x | 0.22x | 1078.6 (150.8) | 2792.2 (365.8) | 6641.4 (965.7) | 12.41x [1.30x-159.83x] |
| Tier 3 non-MAD MILPs | 4 (20) | **7.41x** [1.25x-43.74x] | 7.41x | 0.29x | 556.5 (116.8) | 1211.8 (223.4) | 2745.7 (586.7) | 5.32x [1.46x-72.57x] |
| Planted-gap MAD family (zero root LP gap by design) | 8 (64) | **26.30x** [11.87x-58.29x] | 34.41x | 0.17x | 315.7 (45.6) | 1297.0 (279.6) | 3766.2 (498.2) | 36.09x [1.09x-127.78x] |
| Random-weight MAD (negative controls) | 3 (33) | **16.07x** [0.79x-325.29x] | 16.07x | 0.19x | 310.5 (20.3) | 920.5 (93.3) | 2208.7 (243.2) | 15.17x [1.30x-109.14x] |
| All non-planted families (Tiers 1-3) | 23 (229) | **50.78x** [20.98x-122.94x] | 62.14x | 0.12x | 1086.4 (151.5) | 2924.0 (378.1) | 7591.6 (1055.3) | 41.72x [1.30x-2048.91x] |
| All 31 synthetic corpus families | 31 (293) | **42.85x** [21.87x-83.96x] | 54.61x | 0.13x | 1402.1 (197.1) | 4221.0 (657.7) | 11357.8 (1553.5) | 41.56x [1.09x-2048.91x] |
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
| `t1_mad_g2_i4` | $2 \times 4$ | 26 | 34 | **104.8x** [68.7x-127.8x] | 0.08 | 9.03 | 0.05 | 8.82 | 0.030 | 0.199 | 2400.0 | `OK` |
| `t1_mad_rand_g2_i4` | $2 \times 4$ | 26 | 34 | **64.2x** [39.7x-109.1x] | 0.49 | 34.22 | 0.46 | 33.98 | 0.029 | 0.235 | 4601.0 | `OK` |
| `t2_mad_g2_i8` | $2 \times 8$ | 34 | 38 | **57.6x** [50.6x-67.6x] | 0.16 | 9.29 | 0.13 | 9.01 | 0.032 | 0.273 | 2400.0 | `OK` |
| `t2_mad_g3_i9` | $3 \times 9$ | 54 | 54 | **44.2x** [26.5x-56.7x] | 0.22 | 9.75 | 0.15 | 9.35 | 0.065 | 0.393 | 4800.0 | `OK` |
| `t2_mad_g4_i12` | $4 \times 12$ | 84 | 72 | **31.5x** [29.1x-34.0x] | 0.36 | 11.25 | 0.29 | 10.65 | 0.070 | 0.583 | 8000.0 | `OK` |
| `t2_mad_rand_g2_i8` | $2 \times 8$ | 34 | 38 | **9.5x** [3.6x-24.8x] | 3.05 | 46.46 | 3.00 | 46.19 | 0.041 | 0.295 | 5975.0 | `OK` |
| `t2_mad_rand_g3_i9` | $3 \times 9$ | 54 | 54 | **6.8x** [1.3x-28.7x] | 16.74 | 162.53 | 16.65 | 162.11 | 0.058 | 0.427 | 7720.0 | `OK` |
| `t3_mad_g5_i20` | $5 \times 20$ | 145 | 95 | **29.7x** [23.4x-35.2x] | 0.58 | 16.85 | 0.44 | 15.83 | 0.140 | 1.024 | 12000.0 | `OK` |
| `t3_mad_g6_i30` | $6 \times 30$ | 234 | 120 | **16.0x** [10.3x-22.9x] | 1.08 | 17.66 | 0.86 | 15.97 | 0.217 | 1.658 | 16800.0 | `OK` |
| `t3_mad_g10_i100` | $10 \times 100$ | 1090 | 250 | **5.8x** [1.1x-12.2x] | 8.26 | 61.19 | 7.21 | 52.93 | 1.069 | 8.077 | 88000.0 | `OK` |
| `t3_mad_g4_i1000` | $4 \times 1000$ | 4036 | 1060 | **9.9x** [4.4x-23.8x] | 34.88 | 363.16 | 29.69 | 329.82 | 4.774 | 33.585 | 208000.0 | `OK` |
<!-- END GENERATED:MAD_PIPELINE_TABLE -->

### MAD Cross-Instance Latency Dispersion Across Randomized Instances (`Mean ± SD [95% CI]`)

<!-- BEGIN GENERATED:MAD_STATS_TABLE -->
| Problem ID | $G \times I$ | Trials | `goblin (Go)` Scalar Total (Mean $\pm$ SD [95% CI], ms) | Python `PuLP + CBC` Total (Mean $\pm$ SD [95% CI], ms) | `goblin (Go)` SIMD Total (Mean $\pm$ SD [95% CI], ms) |
| :--- | :---: | ---: | ---: | ---: | ---: |
| `t1_mad_g2_i4` | $2 \times 4$ | 11 | $0.09 \pm 0.02$ ($\pm 0.02$) | $8.98 \pm 0.33$ ($\pm 0.22$) | $0.11 \pm 0.03$ ($\pm 0.02$) |
| `t1_mad_rand_g2_i4` | $2 \times 4$ | 11 | $0.52 \pm 0.24$ ($\pm 0.16$) | $30.72 \pm 9.43$ ($\pm 6.34$) | $0.50 \pm 0.23$ ($\pm 0.15$) |
| `t2_mad_g2_i8` | $2 \times 8$ | 11 | $0.16 \pm 0.01$ ($\pm 0.00$) | $9.47 \pm 0.64$ ($\pm 0.43$) | $0.22 \pm 0.04$ ($\pm 0.03$) |
| `t2_mad_g3_i9` | $3 \times 9$ | 11 | $0.23 \pm 0.05$ ($\pm 0.03$) | $9.94 \pm 0.45$ ($\pm 0.31$) | $0.19 \pm 0.03$ ($\pm 0.02$) |
| `t2_mad_g4_i12` | $4 \times 12$ | 11 | $0.36 \pm 0.01$ ($\pm 0.01$) | $11.41 \pm 0.49$ ($\pm 0.33$) | $0.47 \pm 0.24$ ($\pm 0.16$) |
| `t2_mad_rand_g2_i8` | $2 \times 8$ | 11 | $4.25 \pm 3.32$ ($\pm 2.23$) | $34.98 \pm 16.59$ ($\pm 11.15$) | $4.26 \pm 3.39$ ($\pm 2.27$) |
| `t2_mad_rand_g3_i9` | $3 \times 9$ | 11 | $23.46 \pm 23.99$ ($\pm 16.11$) | $135.09 \pm 61.60$ ($\pm 41.38$) | $23.36 \pm 24.00$ ($\pm 16.12$) |
| `t3_mad_g5_i20` | $5 \times 20$ | 5 | $0.58 \pm 0.02$ ($\pm 0.02$) | $17.44 \pm 2.43$ ($\pm 3.02$) | $0.70 \pm 0.09$ ($\pm 0.11$) |
| `t3_mad_g6_i30` | $6 \times 30$ | 5 | $1.16 \pm 0.39$ ($\pm 0.48$) | $17.73 \pm 0.27$ ($\pm 0.34$) | $1.16 \pm 0.33$ ($\pm 0.40$) |
| `t3_mad_g10_i100` | $10 \times 100$ | 5 | $17.05 \pm 21.86$ ($\pm 27.13$) | $62.57 \pm 3.46$ ($\pm 4.29$) | $17.12 \pm 21.39$ ($\pm 26.56$) |
| `t3_mad_g4_i1000` | $4 \times 1000$ | 5 | $42.50 \pm 14.94$ ($\pm 18.54$) | $567.95 \pm 597.42$ ($\pm 741.67$) | $40.67 \pm 14.76$ ($\pm 18.32$) |
<!-- END GENERATED:MAD_STATS_TABLE -->

### MAD Solver-Core Checkpoint Progression

Checkpoints `CP4 Base` (branch-and-bound without presolve, cuts, or heuristics), `CP5 +Presolve`, and `CP6 +Cuts` run under a 250 ms time limit and a 5,000-node cap; checkpoints that stop at a limit show the limit status.

<!-- BEGIN GENERATED:MAD_CHECKPOINT_TABLE -->
| Problem ID | CP7 Full (ms / nodes / cuts) | CP6 +Cuts (ms / nodes / cuts) | CP5 +Presolve (ms / nodes) | CP4 Base (ms / nodes) | Root LP (ms) | Trial 0 Obj | Root LP Obj |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `t1_mad_g2_i4` | **0.05** (1 / 0) | 0.05 (1 / 0) | 0.07 (1) | 0.60 (4) | 0.092 | 2400.00 | 2400.00 |
| `t1_mad_rand_g2_i4` | **0.46** (2 / 0) | 0.57 (12 / 0) | 0.55 (12) | 0.79 (109) | 0.105 | 4601.00 | 4257.00 |
| `t2_mad_g2_i8` | **0.13** (1 / 0) | 0.88 (8 / 0) | 0.75 (8) | 0.75 (9) | 0.104 | 2400.00 | 2400.00 |
| `t2_mad_g3_i9` | **0.15** (1 / 0) | 0.14 (2 / 0) | 0.14 (2) | 2.79 (13) | 0.259 | 4800.00 | 4800.00 |
| `t2_mad_g4_i12` | **0.29** (1 / 0) | 3.35 (22 / 0) | 3.12 (22) | 5.29 (23) | 0.338 | 8000.00 | 8000.00 |
| `t2_mad_rand_g2_i8` | **3.00** (43 / 0) | 3.14 (112 / 0) | 3.01 (112) | 3.82 (45) | 0.160 | 5975.00 | 5894.00 |
| `t2_mad_rand_g3_i9` | **16.65** (196 / 0) | 32.15 (188 / 0) | 31.57 (188) | 82.77 (682) | 0.277 | 7720.00 | 6060.00 |
| `t3_mad_g5_i20` | **0.44** (1 / 0) | 3.38 (17 / 0) | 2.78 (17) | 0.52 (1) | 0.660 | 12000.00 | 12000.00 |
| `t3_mad_g6_i30` | **0.86** (1 / 0) | 8.79 (58 / 0) | 8.11 (58) | 13.91 (74) | 1.535 | 16800.00 | 16800.00 |
| `t3_mad_g10_i100` | **7.21** (2 / 0) | 23.02 (25 / 0) | 19.02 (25) | 250.33 (161, `TimeLimit`) | 2.548 | 88000.00 | 88000.00 |
| `t3_mad_g4_i1000` | **29.69** (1 / 0) | 31.75 (2 / 0) | 30.43 (2) | 250.06 (9, `TimeLimit`) | 56.203 | 208000.00 | 208000.00 |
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
| `t1_std_lp` | 3 | 3 | **850.5x** [538.3x-1011.2x] | 0.01 | 6.17 | 0.00 | 6.13 | 0.003 | 0.048 | `OK` |
| `t1_std_lp_max` | 3 | 3 | **985.9x** [660.8x-1349.0x] | 0.01 | 6.16 | 0.00 | 6.11 | 0.003 | 0.047 | `OK` |
| `t1_std_mip` | 3 | 3 | **848.9x** [512.3x-1023.5x] | 0.01 | 7.09 | 0.00 | 7.04 | 0.003 | 0.049 | `OK` |
| `t1_mip_float_obj` | 3 | 3 | **957.4x** [803.1x-1140.9x] | 0.01 | 7.28 | 0.00 | 7.22 | 0.003 | 0.057 | `OK` |
| `t1_whiskas` | 6 | 5 | **550.5x** [402.3x-679.2x] | 0.01 | 6.19 | 0.01 | 6.12 | 0.006 | 0.069 | `OK` |
| `t1_furniture` | 2 | 3 | **283.1x** [81.6x-1029.8x] | 0.02 | 7.57 | 0.02 | 7.52 | 0.003 | 0.048 | `OK` |
| `t1_knapsack_12` | 12 | 3 | **98.5x** [48.9x-337.6x] | 0.11 | 8.58 | 0.10 | 8.51 | 0.008 | 0.080 | `OK` |
| `t1_infeasible_mip` | 2 | 1 | **1327.7x** [1018.1x-2048.9x] | 0.00 | 6.32 | 0.00 | 6.28 | 0.004 | 0.044 | `OK` |
| `t1_mad_g2_i4` | 26 | 34 | **104.8x** [68.7x-127.8x] | 0.08 | 9.03 | 0.05 | 8.82 | 0.030 | 0.199 | `OK` |
| `t1_mad_rand_g2_i4` | 26 | 34 | **64.2x** [39.7x-109.1x] | 0.49 | 34.22 | 0.46 | 33.98 | 0.029 | 0.235 | `OK` |
| `t2_mkp_30` | 30 | 6 | **10.0x** [5.2x-14.1x] | 2.39 | 28.20 | 2.37 | 28.01 | 0.019 | 0.163 | `OK` |
| `t2_mkp_50` | 50 | 8 | **4.8x** [2.4x-27.7x] | 5.10 | 16.27 | 5.08 | 16.04 | 0.028 | 0.237 | `OK` |
| `t2_cflp_36` | 36 | 11 | **53.7x** [21.7x-159.8x] | 0.18 | 9.31 | 0.16 | 9.14 | 0.018 | 0.170 | `OK` |
| `t2_cflp_49` | 49 | 13 | **31.8x** [18.2x-77.6x] | 0.42 | 10.62 | 0.37 | 10.39 | 0.030 | 0.206 | `OK` |
| `t2_gap_45` | 45 | 13 | **18.1x** [4.2x-66.5x] | 0.88 | 14.21 | 0.86 | 14.02 | 0.025 | 0.194 | `OK` |
| `t2_lotsizing_48` | 48 | 32 | **11.8x** [5.1x-28.9x] | 3.97 | 67.81 | 3.92 | 67.58 | 0.031 | 0.241 | `OK` |
| `t2_binpack_44` | 44 | 14 | **13.0x** [5.2x-24.0x] | 1.04 | 13.20 | 1.01 | 13.01 | 0.021 | 0.190 | `OK` |
| `t2_setcover_50` | 50 | 20 | **42.7x** [5.5x-122.1x] | 0.21 | 10.36 | 0.17 | 10.05 | 0.038 | 0.288 | `OK` |
| `t2_mad_g2_i8` | 34 | 38 | **57.6x** [50.6x-67.6x] | 0.16 | 9.29 | 0.13 | 9.01 | 0.032 | 0.273 | `OK` |
| `t2_mad_g3_i9` | 54 | 54 | **44.2x** [26.5x-56.7x] | 0.22 | 9.75 | 0.15 | 9.35 | 0.065 | 0.393 | `OK` |
| `t2_mad_g4_i12` | 84 | 72 | **31.5x** [29.1x-34.0x] | 0.36 | 11.25 | 0.29 | 10.65 | 0.070 | 0.583 | `OK` |
| `t2_mad_rand_g2_i8` | 34 | 38 | **9.5x** [3.6x-24.8x] | 3.05 | 46.46 | 3.00 | 46.19 | 0.041 | 0.295 | `OK` |
| `t2_mad_rand_g3_i9` | 54 | 54 | **6.8x** [1.3x-28.7x] | 16.74 | 162.53 | 16.65 | 162.11 | 0.058 | 0.427 | `OK` |
| `t3_mkp_200` | 200 | 8 | **4.3x** [3.1x-5.6x] | 23.14 | 113.30 | 23.05 | 112.71 | 0.084 | 0.591 | `OK` |
| `t3_cflp_300` | 300 | 34 | **32.6x** [7.6x-72.6x] | 6.24 | 244.19 | 6.11 | 243.29 | 0.107 | 0.889 | `OK` |
| `t3_lotsizing_504` | 504 | 336 | **2.5x** [1.5x-4.3x] | 79.57 | 152.06 | 79.34 | 150.24 | 0.208 | 1.821 | `OK` |
| `t3_sched_1000` | 1000 | 100 | **8.8x** [3.9x-14.6x] | 7.89 | 77.19 | 7.56 | 74.34 | 0.332 | 2.762 | `OK` |
| `t3_mad_g5_i20` | 145 | 95 | **29.7x** [23.4x-35.2x] | 0.58 | 16.85 | 0.44 | 15.83 | 0.140 | 1.024 | `OK` |
| `t3_mad_g6_i30` | 234 | 120 | **16.0x** [10.3x-22.9x] | 1.08 | 17.66 | 0.86 | 15.97 | 0.217 | 1.658 | `OK` |
| `t3_mad_g10_i100` | 1090 | 250 | **5.8x** [1.1x-12.2x] | 8.26 | 61.19 | 7.21 | 52.93 | 1.069 | 8.077 | `OK` |
| `t3_mad_g4_i1000` | 4036 | 1060 | **9.9x** [4.4x-23.8x] | 34.88 | 363.16 | 29.69 | 329.82 | 4.774 | 33.585 | `OK` |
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
- **Negative controls** (`n + m < 32`, no AVX2 kernel can run): 4 of 8 have a 95% interval excluding 1. Observed shifts on these micro-models reflect binary code layout and run-to-run variance under `GOEXPERIMENT=simd`, not vector execution.
- **Instances where AVX2 can run**: 6 faster, 2 slower, 15 with no detectable effect, out of 23.
<!-- END GENERATED:SIMD_SUMMARY -->

<!-- BEGIN GENERATED:SIMD_EFFECT_TABLE -->
| Problem ID | `n + m` | AVX2 `Dot64`/`Axpy64` reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `t1_std_lp` | 6 | no (control) | identical source | 1.04x [0.96x-1.11x] | 0.003 | 0.003 | 11 |
| `t1_std_lp_max` | 6 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.92x [0.88x-0.97x] | 0.003 | 0.003 | 11 |
| `t1_std_mip` | 6 | no (control) | identical source | 1.04x [0.90x-1.21x] | 0.004 | 0.005 | 11 |
| `t1_mip_float_obj` | 6 | no (control) | identical source | 1.01x [0.99x-1.02x] | 0.004 | 0.004 | 11 |
| `t1_whiskas` | 11 | no (control) | identical source | 0.94x [0.86x-1.04x] | 0.005 | 0.006 | 11 |
| `t1_furniture` | 5 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.85x [0.74x-0.99x] | 0.016 | 0.019 | 11 |
| `t1_knapsack_12` | 15 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.83x [0.78x-0.88x] | 0.102 | 0.127 | 11 |
| `t1_infeasible_mip` | 3 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.77x [0.73x-0.82x] | 0.000 | 0.000 | 11 |
| `t1_mad_g2_i4` | 60 | possible | no detectable effect | 0.84x [0.58x-1.22x] | 0.046 | 0.065 | 11 |
| `t1_mad_rand_g2_i4` | 60 | possible | SIMD faster | 1.02x [1.00x-1.04x] | 0.455 | 0.468 | 11 |
| `t2_mkp_30` | 36 | possible | no detectable effect | 1.01x [0.99x-1.03x] | 2.367 | 2.316 | 11 |
| `t2_mkp_50` | 58 | possible | SIMD faster | 1.02x [1.00x-1.03x] | 5.075 | 4.948 | 11 |
| `t2_cflp_36` | 47 | possible | no detectable effect | 0.98x [0.95x-1.01x] | 0.155 | 0.151 | 11 |
| `t2_cflp_49` | 62 | possible | SIMD faster | 1.11x [1.03x-1.19x] | 0.369 | 0.318 | 11 |
| `t2_gap_45` | 58 | possible | no detectable effect | 0.99x [0.94x-1.05x] | 0.857 | 0.867 | 11 |
| `t2_lotsizing_48` | 80 | possible | no detectable effect | 1.00x [0.97x-1.03x] | 3.917 | 3.740 | 11 |
| `t2_binpack_44` | 58 | possible | SIMD slower | 0.91x [0.84x-0.98x] | 1.013 | 1.102 | 11 |
| `t2_setcover_50` | 70 | possible | no detectable effect | 1.06x [0.98x-1.13x] | 0.175 | 0.153 | 11 |
| `t2_mad_g2_i8` | 72 | possible | SIMD slower | 0.87x [0.81x-0.94x] | 0.131 | 0.150 | 11 |
| `t2_mad_g3_i9` | 108 | possible | SIMD faster | 1.13x [1.06x-1.21x] | 0.146 | 0.122 | 11 |
| `t2_mad_g4_i12` | 156 | possible | no detectable effect | 0.85x [0.66x-1.09x] | 0.287 | 0.295 | 11 |
| `t2_mad_rand_g2_i8` | 72 | possible | no detectable effect | 1.01x [0.99x-1.03x] | 3.002 | 2.953 | 11 |
| `t2_mad_rand_g3_i9` | 108 | possible | no detectable effect | 1.01x [1.00x-1.02x] | 16.653 | 16.558 | 11 |
| `t3_mkp_200` | 208 | possible | SIMD faster | 1.06x [1.02x-1.10x] | 23.052 | 21.106 | 5 |
| `t3_cflp_300` | 334 | possible | no detectable effect | 0.97x [0.84x-1.13x] | 6.114 | 5.970 | 5 |
| `t3_lotsizing_504` | 840 | possible | SIMD faster | 1.01x [1.00x-1.02x] | 79.343 | 78.605 | 5 |
| `t3_sched_1000` | 1100 | possible | no detectable effect | 0.99x [0.85x-1.16x] | 7.563 | 7.767 | 5 |
| `t3_mad_g5_i20` | 240 | possible | no detectable effect | 0.93x [0.85x-1.02x] | 0.438 | 0.476 | 5 |
| `t3_mad_g6_i30` | 354 | possible | no detectable effect | 1.01x [0.91x-1.12x] | 0.859 | 0.859 | 5 |
| `t3_mad_g10_i100` | 1340 | possible | no detectable effect | 1.00x [0.88x-1.13x] | 7.213 | 7.291 | 5 |
| `t3_mad_g4_i1000` | 5096 | possible | no detectable effect | 1.05x [0.96x-1.14x] | 29.689 | 30.069 | 5 |
<!-- END GENERATED:SIMD_EFFECT_TABLE -->

---

## 6. Full Corpus Solver-Core Checkpoint Progression

<!-- BEGIN GENERATED:FULL_CHECKPOINT_TABLE -->
| Problem ID | CP7 Full (ms / nodes / cuts) | CP6 +Cuts (ms / nodes / cuts) | CP5 +Presolve (ms / nodes) | CP4 Base (ms / nodes) | Root LP (ms) | Trial 0 Obj | Root LP Obj |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `t1_std_lp` | **0.00** (1 / 0) | 0.00 (1 / 0) | 0.00 (1) | 0.00 (1) | 0.002 | 54.00 | 54.00 |
| `t1_std_lp_max` | **0.00** (1 / 0) | 0.00 (1 / 0) | 0.00 (1) | 0.00 (1) | 0.002 | 80.00 | 80.00 |
| `t1_std_mip` | **0.00** (1 / 0) | 0.00 (1 / 0) | 0.00 (1) | 0.01 (3) | 0.002 | 64.00 | 58.00 |
| `t1_mip_float_obj` | **0.00** (1 / 0) | 0.00 (1 / 0) | 0.00 (1) | 0.01 (3) | 0.002 | 64.95 | 58.90 |
| `t1_whiskas` | **0.01** (1 / 0) | 0.00 (1 / 0) | 0.01 (1) | 0.00 (1) | 0.003 | 0.52 | 0.52 |
| `t1_furniture` | **0.02** (1 / 0) | 0.01 (1 / 0) | 0.01 (1) | 0.01 (1) | 0.003 | 1075.00 | 1075.00 |
| `t1_knapsack_12` | **0.10** (1 / 8) | 0.12 (2 / 8) | 0.16 (18) | 0.25 (35) | 0.008 | 513.24 | 578.65 |
| `t1_infeasible_mip` | **0.00** (0 / 0) | 0.00 (0 / 0) | 0.00 (0) | 0.00 (0) | 0.001 | 0.00 | 1.50 |
| `t1_mad_g2_i4` | **0.05** (1 / 0) | 0.05 (1 / 0) | 0.07 (1) | 0.60 (4) | 0.092 | 2400.00 | 2400.00 |
| `t1_mad_rand_g2_i4` | **0.46** (2 / 0) | 0.57 (12 / 0) | 0.55 (12) | 0.79 (109) | 0.105 | 4601.00 | 4257.00 |
| `t2_mkp_30` | **2.37** (5 / 9) | 3.21 (40 / 9) | 1.17 (51) | 2.10 (61) | 0.030 | 1917.24 | 1966.92 |
| `t2_mkp_50` | **5.08** (1 / 4) | 14.88 (2 / 4) | 5.70 (118) | 5.36 (111) | 0.044 | 2620.01 | 2648.37 |
| `t2_cflp_36` | **0.16** (1 / 2) | 0.24 (3 / 2) | 0.18 (7) | 0.18 (7) | 0.027 | 801.17 | 781.97 |
| `t2_cflp_49` | **0.37** (1 / 10) | 0.67 (4 / 10) | 0.34 (9) | 0.32 (9) | 0.037 | 909.02 | 827.30 |
| `t2_gap_45` | **0.86** (1 / 9) | 0.41 (1 / 9) | 1.75 (41) | 2.10 (60) | 0.029 | 195.18 | 178.04 |
| `t2_lotsizing_48` | **3.92** (2 / 37) | 7.04 (25 / 37) | 3.20 (162) | 3.56 (199) | 0.060 | 2245.81 | 2052.34 |
| `t2_binpack_44` | **1.01** (2 / 6) | 1.67 (5 / 6) | 8.88 (772) | 28.77 (1941) | 0.027 | 30.32 | 29.30 |
| `t2_setcover_50` | **0.17** (1 / 6) | 0.40 (2 / 6) | 0.68 (6) | 0.65 (6) | 0.032 | 58.10 | 56.84 |
| `t2_mad_g2_i8` | **0.13** (1 / 0) | 0.88 (8 / 0) | 0.75 (8) | 0.75 (9) | 0.104 | 2400.00 | 2400.00 |
| `t2_mad_g3_i9` | **0.15** (1 / 0) | 0.14 (2 / 0) | 0.14 (2) | 2.79 (13) | 0.259 | 4800.00 | 4800.00 |
| `t2_mad_g4_i12` | **0.29** (1 / 0) | 3.35 (22 / 0) | 3.12 (22) | 5.29 (23) | 0.338 | 8000.00 | 8000.00 |
| `t2_mad_rand_g2_i8` | **3.00** (43 / 0) | 3.14 (112 / 0) | 3.01 (112) | 3.82 (45) | 0.160 | 5975.00 | 5894.00 |
| `t2_mad_rand_g3_i9` | **16.65** (196 / 0) | 32.15 (188 / 0) | 31.57 (188) | 82.77 (682) | 0.277 | 7720.00 | 6060.00 |
| `t3_mkp_200` | **23.05** (250 / 14) | 107.84 (1135 / 16) | 224.57 (5000, `NodeLimit`) | 203.66 (5000, `NodeLimit`) | 0.125 | 12906.80 | 12955.46 |
| `t3_cflp_300` | **6.11** (1 / 28) | 18.59 (54 / 34) | 9.00 (116) | 9.09 (118) | 0.165 | 2187.30 | 2081.53 |
| `t3_lotsizing_504` | **79.34** (2 / 206) | 117.54 (376 / 206) | 250.05 (2915, `TimeLimit`) | 250.08 (2982, `TimeLimit`) | 0.699 | 13120.44 | 10518.99 |
| `t3_sched_1000` | **7.56** (31 / 55) | 28.50 (87 / 53) | 250.08 (1732, `TimeLimit`) | 250.14 (1760, `TimeLimit`) | 0.243 | 46818.28 | 46971.09 |
| `t3_mad_g5_i20` | **0.44** (1 / 0) | 3.38 (17 / 0) | 2.78 (17) | 0.52 (1) | 0.660 | 12000.00 | 12000.00 |
| `t3_mad_g6_i30` | **0.86** (1 / 0) | 8.79 (58 / 0) | 8.11 (58) | 13.91 (74) | 1.535 | 16800.00 | 16800.00 |
| `t3_mad_g10_i100` | **7.21** (2 / 0) | 23.02 (25 / 0) | 19.02 (25) | 250.33 (161, `TimeLimit`) | 2.548 | 88000.00 | 88000.00 |
| `t3_mad_g4_i1000` | **29.69** (1 / 0) | 31.75 (2 / 0) | 30.43 (2) | 250.06 (9, `TimeLimit`) | 56.203 | 208000.00 | 208000.00 |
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
| Tier 1: Micro/Small (`N <= 32`) | 6 (66) | **1.46x** [1.17x-1.83x] | 1.46x | 4.38x | 0.213 (0.0186) | 0.299 (0.0278) | 1.49x [0.76x-2.87x] |
| Tier 2: Medium / Target p90 (`64 <= N <= 256`) | 9 (99) | **2.89x** [1.80x-4.64x] | 2.89x | 2.71x | 9.058 (0.817) | 31.432 (2.853) | 2.56x [0.89x-16.12x] |
| Tier 3: Large Tail (`500 <= N <= 2000`) | 7 (35) | **2.88x** [1.87x-4.45x] | 2.88x | 3.63x | 211.487 (41.644) | 908.709 (180.907) | 2.61x [1.49x-5.93x] |
| Square families ($m = n$) | 16 (146) | **2.69x** [1.96x-3.69x] | 2.62x | 3.59x | 216.231 (41.670) | 929.899 (181.888) | 2.24x [0.76x-16.12x] |
| Rectangular families ($m \neq n$, wide and tall) | 6 (54) | **1.76x** [1.23x-2.53x] | 1.64x | 2.91x | 4.527 (0.809) | 10.541 (1.900) | 1.85x [0.85x-2.65x] |
| Degenerate / structured (ties, rank-1, geometric, sparse) | 7 (65) | **2.21x** [1.10x-4.45x] | 2.33x | 2.67x | 34.793 (5.978) | 62.746 (10.535) | 1.78x [0.76x-16.12x] |
| **All 22 synthetic LSAP families** | 22 (200) | **2.40x** [1.87x-3.08x] | 2.31x | 3.39x | 220.758 (42.479) | 940.440 (183.787) | 2.03x [0.76x-16.12x] |
<!-- END GENERATED:ASSIGN_TIER_SUMMARY_TABLE -->

### 7.2 Full 22-Family LSAP Pipeline Comparison

<!-- BEGIN GENERATED:ASSIGN_PIPELINE_TABLE -->
| Problem ID | Shape ($m \times n$) | Family | Paired `SciPy Solve / goblin` | GoSolve Med (ms) | SciPySolve Med (ms) | GoTotal Med (ms) | SciPyTotal Med (ms) | Go Solve Mean $\pm$ SD (ms) | SciPy Solve Mean $\pm$ SD (ms) | Trial 0 Obj | Parity |
| :--- | :---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `a1_canon_4x4` | $4 \times 4$ | `canonical` | **2.00x** | 0.0004 | 0.0009 | 0.0005 | 0.0115 | $0.0005 \pm 0.0001$ | $0.0009 \pm 0.0001$ | 275.00 | `OK` |
| `a1_unif_10x10` | $10 \times 10$ | `uniform` | **1.45x** | 0.0016 | 0.0023 | 0.0018 | 0.0099 | $0.0016 \pm 0.0004$ | $0.0023 \pm 0.0005$ | 18107.93 | `OK` |
| `a1_ties_20x20` | $20 \times 20$ | `integer_ties` | **1.62x** | 0.0035 | 0.0058 | 0.0043 | 0.0145 | $0.0036 \pm 0.0010$ | $0.0058 \pm 0.0015$ | 4.00 | `OK` |
| `a1_wide_16x32` | $16 \times 32$ | `wide` | **1.15x** | 0.0034 | 0.0037 | 0.0044 | 0.0136 | $0.0032 \pm 0.0006$ | $0.0037 \pm 0.0007$ | 5044.66 | `OK` |
| `a1_tall_32x16` | $32 \times 16$ | `tall` | **1.16x** | 0.0035 | 0.0042 | 0.0056 | 0.0144 | $0.0037 \pm 0.0009$ | $0.0042 \pm 0.0008$ | 2840.65 | `OK` |
| `a1_sparse_24x24` | $24 \times 24$ | `sparse` | **1.56x** | 0.0062 | 0.0108 | 0.0110 | 0.0315 | $0.0068 \pm 0.0025$ | $0.0102 \pm 0.0019$ | 2261.00 | `OK` |
| `a2_unif_64x64` | $64 \times 64$ | `uniform` | **2.63x** | 0.0298 | 0.0699 | 0.0426 | 0.0956 | $0.0264 \pm 0.0066$ | $0.0680 \pm 0.0107$ | 16825.55 | `OK` |
| `a2_unif_100x100` | $100 \times 100$ | `uniform` | **3.14x** | 0.0542 | 0.170 | 0.0845 | 0.216 | $0.0532 \pm 0.0057$ | $0.168 \pm 0.0241$ | 15794.03 | `OK` |
| `a2_ties_100x100` | $100 \times 100$ | `integer_ties` | **1.97x** | 0.0476 | 0.0909 | 0.0860 | 0.137 | $0.0494 \pm 0.0151$ | $0.0956 \pm 0.0163$ | 1.00 | `OK` |
| `a2_geom_100x100` | $100 \times 100$ | `geometric` | **1.52x** | 0.139 | 0.213 | 0.155 | 0.247 | $0.154 \pm 0.0539$ | $0.226 \pm 0.0455$ | 610058.93 | `OK` |
| `a2_rank1_100x100` | $100 \times 100$ | `rank1` | **12.15x** | 0.0581 | 0.668 | 0.0767 | 0.741 | $0.0554 \pm 0.0093$ | $0.665 \pm 0.0191$ | 20173201.47 | `OK` |
| `a2_wide_80x200` | $80 \times 200$ | `wide` | **2.00x** | 0.0339 | 0.0668 | 0.0583 | 0.136 | $0.0340 \pm 0.0038$ | $0.0680 \pm 0.0075$ | 3410.92 | `OK` |
| `a2_tall_200x80` | $200 \times 80$ | `tall` | **1.86x** | 0.0393 | 0.0751 | 0.0740 | 0.145 | $0.0415 \pm 0.0071$ | $0.0764 \pm 0.0068$ | 4329.48 | `OK` |
| `a2_max_128x128` | $128 \times 128$ | `maximize` | **3.34x** | 0.0806 | 0.270 | 0.110 | 0.342 | $0.0822 \pm 0.0100$ | $0.275 \pm 0.0340$ | 1233885.41 | `OK` |
| `a2_unif_256x256` | $256 \times 256$ | `uniform` | **3.74x** | 0.334 | 1.229 | 0.436 | 1.619 | $0.328 \pm 0.0544$ | $1.216 \pm 0.120$ | 14858.73 | `OK` |
| `a3_unif_500x500` | $500 \times 500$ | `uniform` | **4.11x** | 1.228 | 5.056 | 1.641 | 7.617 | $1.253 \pm 0.148$ | $5.133 \pm 0.341$ | 16720.22 | `OK` |
| `a3_ties_500x500` | $500 \times 500$ | `integer_ties` | **1.71x** | 0.855 | 1.430 | 1.421 | 4.034 | $0.841 \pm 0.0434$ | $1.440 \pm 0.0516$ | 0.00 | `OK` |
| `a3_geom_500x500` | $500 \times 500$ | `geometric` | **1.64x** | 4.869 | 8.116 | 5.343 | 8.914 | $5.526 \pm 2.002$ | $8.904 \pm 2.594$ | 1396753.69 | `OK` |
| `a3_wide_250x1000` | $250 \times 1000$ | `wide` | **2.51x** | 0.331 | 0.794 | 0.686 | 3.603 | $0.324 \pm 0.0302$ | $0.812 \pm 0.0557$ | 2515.07 | `OK` |
| `a3_tall_1000x250` | $1000 \times 250$ | `tall` | **2.40x** | 0.398 | 0.956 | 0.801 | 3.737 | $0.400 \pm 0.0206$ | $0.961 \pm 0.0294$ | 2394.37 | `OK` |
| `a3_unif_1000x1000` | $1000 \times 1000$ | `uniform` | **4.91x** | 5.648 | 27.366 | 7.451 | 35.821 | $5.702 \pm 0.260$ | $28.040 \pm 2.286$ | 16203.23 | `OK` |
| `a3_unif_2000x2000` | $2000 \times 2000$ | `uniform` | **4.86x** | 28.315 | 137.189 | 35.982 | 178.013 | $28.251 \pm 3.912$ | $136.452 \pm 8.185$ | 16450.52 | `OK` |
<!-- END GENERATED:ASSIGN_PIPELINE_TABLE -->

### 7.3 LSAP Scalar vs. `GOEXPERIMENT=simd`

In [`assign/solver.go`](../assign/solver.go), [`simd.AllAbsLE64With`](../internal/simd/kernels_amd64.go) and [`simd.ValidateAndNegate64With`](../internal/simd/assign_amd64.go) validate finite cost bounds via AVX2 checks whenever `len(cost) >= 32` (while the fused `colReduceValidateSquare` fast path skips `AllAbsLE64With` on finite square `Minimize` matrices and dispatches `ColReduceValidateRows64With` only for $n \ge 32$), [`simd.Transpose64With`](../internal/simd/assign_amd64.go) handles tall transposes with $\text{rows} \ge 8$ and $\text{cols} \ge 8$, [`simd.MinReducedSkip64With`](../internal/simd/assign_amd64.go) accelerates reduction-transfer slack scans in `preprocessSquareJV` ($n \ge 32$), [`simd.Min2ReducedRow64With`](../internal/simd/kernels_amd64.go) accelerates first/second reduced-minimum scans in `preprocessRectangularBV` and `augmentingRowReduction` at `minAVX2Min2Len = 256` (`minAVX512Min2Len = 128`), and [`simd.InitReducedRow64With`](../internal/simd/kernels_amd64.go) runs on a slice of length $\max(m, n) \ge 32$ at the start of each Dijkstra augmentation. All vector kernels clean upper `YMM` state via `StoreArray` + `ClearAVXUpperBits()` (`VZEROUPPER`) before scalar operations; exact per-family verdicts appear in the generated table below.

<!-- BEGIN GENERATED:ASSIGN_SIMD_SUMMARY -->
- **Negative controls** (`max(rows, cols) < 32` with no `>= 8x8` tall transpose and either fused square `Minimize` non-sparse path or `rows * cols < 32`, so no AVX2 kernel runs): 1 of 3 have a 95% interval excluding 1.
- **Instances where AVX2 kernels run** (`max(rows, cols) >= 32`, tall `rows > cols` with `>= 8x8`, or fallback `AllAbsLE64`/`ValidateAndNegate64` at `rows * cols >= 32`): 18 faster, 0 slower, 1 with no detectable effect, out of 19.
<!-- END GENERATED:ASSIGN_SIMD_SUMMARY -->

<!-- BEGIN GENERATED:ASSIGN_SIMD_TABLE -->
| Problem ID | Shape ($m \times n$) | `max(m, n)` | AVX2 kernels reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | :---: | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `a1_canon_4x4` | $4 \times 4$ | 4 | no (control) | identical source | 0.80x [0.55x-1.18x] | 0.0004 | 0.0005 | 11 |
| `a1_unif_10x10` | $10 \times 10$ | 10 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.11x [1.07x-1.14x] | 0.0016 | 0.0014 | 11 |
| `a1_ties_20x20` | $20 \times 20$ | 20 | no (control) | identical source | 0.98x [0.94x-1.02x] | 0.0035 | 0.0035 | 11 |
| `a1_wide_16x32` | $16 \times 32$ | 32 | possible | SIMD faster | 1.09x [1.06x-1.12x] | 0.0034 | 0.0032 | 11 |
| `a1_tall_32x16` | $32 \times 16$ | 32 | possible | SIMD faster | 1.19x [1.11x-1.27x] | 0.0035 | 0.0030 | 11 |
| `a1_sparse_24x24` | $24 \times 24$ | 24 | possible | no detectable effect | 1.00x [0.95x-1.04x] | 0.0062 | 0.0065 | 11 |
| `a2_unif_64x64` | $64 \times 64$ | 64 | possible | SIMD faster | 1.27x [1.23x-1.32x] | 0.0298 | 0.0232 | 11 |
| `a2_unif_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.30x [1.20x-1.41x] | 0.0542 | 0.0412 | 11 |
| `a2_ties_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.81x [1.51x-2.16x] | 0.0476 | 0.0281 | 11 |
| `a2_geom_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.78x [1.57x-2.03x] | 0.139 | 0.0797 | 11 |
| `a2_rank1_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.23x [1.16x-1.30x] | 0.0581 | 0.0459 | 11 |
| `a2_wide_80x200` | $80 \times 200$ | 200 | possible | SIMD faster | 1.25x [1.20x-1.32x] | 0.0339 | 0.0281 | 11 |
| `a2_tall_200x80` | $200 \times 80$ | 200 | possible | SIMD faster | 1.30x [1.05x-1.61x] | 0.0393 | 0.0303 | 11 |
| `a2_max_128x128` | $128 \times 128$ | 128 | possible | SIMD faster | 1.40x [1.29x-1.51x] | 0.0806 | 0.0565 | 11 |
| `a2_unif_256x256` | $256 \times 256$ | 256 | possible | SIMD faster | 1.58x [1.49x-1.67x] | 0.334 | 0.194 | 11 |
| `a3_unif_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 1.64x [1.54x-1.75x] | 1.228 | 0.726 | 5 |
| `a3_ties_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.33x [2.15x-2.53x] | 0.855 | 0.348 | 5 |
| `a3_geom_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.44x [2.33x-2.55x] | 4.869 | 1.974 | 5 |
| `a3_wide_250x1000` | $250 \times 1000$ | 1000 | possible | SIMD faster | 1.68x [1.64x-1.72x] | 0.331 | 0.200 | 5 |
| `a3_tall_1000x250` | $1000 \times 250$ | 1000 | possible | SIMD faster | 1.47x [1.44x-1.51x] | 0.398 | 0.263 | 5 |
| `a3_unif_1000x1000` | $1000 \times 1000$ | 1000 | possible | SIMD faster | 1.48x [1.31x-1.67x] | 5.648 | 4.016 | 5 |
| `a3_unif_2000x2000` | $2000 \times 2000$ | 2000 | possible | SIMD faster | 1.43x [1.37x-1.50x] | 28.315 | 20.495 | 5 |
<!-- END GENERATED:ASSIGN_SIMD_TABLE -->

---

## 8. Production Binary Footprint and Linker Dead-Code Elimination

The `goblin-bench -binary-size` mode compiles four standalone `CGO_ENABLED=0` programs in an isolated temporary module against the live workspace across both default `go build` and `GOEXPERIMENT=simd`, saving compiled artifact sizes and `go tool nm -size` symbol counts to `bench/results/goblin_binary_size.json`. [`ValidateBinarySizeTelemetry`](../bench/docgen.go) rejects the telemetry bundle if `assign_default` links any `math/big`, `encoding/json`, `VIPR`, or `Certif` symbols, if `goblin_default` links any `encoding/json`, `VIPR`, or `Certif` symbols, or if any profile links `encoding/json`:

<!-- BEGIN GENERATED:BINARY_SIZE_TABLE -->
| Profile | Default Raw / Stripped (KiB) | `GOEXPERIMENT=simd` Raw / Stripped (KiB) | Stripped Delta vs. Default | `goblin` Text (KiB) | `math/big` Syms | `encoding/json` Syms | `VIPR` Syms | `Certif` Syms |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `assign` default (`LinearSum` + `SolveInto`) | 2822.8 / **1768.2** | 2858.1 / **1832.2** | baseline | 118.7 | `0` | `0` | `0` | `0` |
| `assign` certified (`+ assign.WithCertified(true)`) | 2942.9 / **1844.2** | 2980.7 / **1916.2** | +76.0 KiB (+4.3%) | 177.2 | `0` | `0` | `0` | `17` |
| `goblin` default (`Model.Solve`, `DefaultOptions`) | 5928.2 / **3784.2** | 5811.6 / **3804.2** | baseline | 1174.0 | `130` | `0` | `0` | `0` |
| `goblin` certified + VIPR (`+ WithCertified + WithVIPRTrace`) | 7487.9 / **4832.2** | 7334.0 / **4852.2** | +1048.0 KiB (+27.7%) | 1791.3 | `162` | `0` | `233` | `21` |
<!-- END GENERATED:BINARY_SIZE_TABLE -->

---

## 9. Pure-Go vs. In-Process C++ CBC Performance Analysis

Comparing isolated unpresolved `Root LP` timings, paired trial ratios, and solver-core checkpoints (`CP5 +Presolve`, `CP6 +Cuts`, `CP7 Full`) between `BackendGo` and in-process `BackendCBC` (`c1c171ec`) removes Python MPS formatting and OS process-spawn overhead across all 31 synthetic families and highlights four structural trade-offs on large degenerate LPs and heavy-tail branch-and-cut models:

<!-- BEGIN GENERATED:CBC_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `BackendCBC / BackendGo` Total [Clustered 95% CI] | Equal-Family `BackendCBC / BackendGo` Solve [Clustered 95% CI] | `BackendGo` Trial (Med) Sum (ms) | `BackendCBC` Trial (Med) Sum (ms) | Per-Instance `CBC / Go` Total Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Micro-models (`N <= 26`) | 10 (110) | **21.91x** [9.64x-49.81x] | **42.13x** [13.56x-130.96x] | 8.7 (0.7) | 143.7 (13.4) | 15.12x [3.79x-140.13x] |
| Tier 2: Medium MILPs (`30 <= N <= 84`) | 13 (143) | **5.52x** [4.03x-7.57x] | **6.11x** [4.24x-8.80x] | 530.4 (34.7) | 1635.5 (147.0) | 5.75x [0.54x-43.94x] |
| Tier 3: Large MILPs (`145 <= N <= 4036`) | 8 (40) | **3.80x** [2.10x-6.88x] | **4.14x** [2.20x-7.79x] | 862.9 (161.6) | 2441.8 (497.3) | 3.72x [0.40x-14.38x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **4.61x** [3.12x-6.80x] | **4.83x** [3.17x-7.35x] | 1078.6 (150.8) | 2792.2 (365.8) | 4.97x [0.54x-43.94x] |
| All 31 synthetic families | 31 (293) | **7.82x** [5.26x-11.62x] | **10.30x** [6.11x-17.39x] | 1402.1 (197.1) | 4221.0 (657.7) | 7.33x [0.40x-140.13x] |
<!-- END GENERATED:CBC_SUMMARY_TABLE -->

### 9.1 MAD Group-Item Allocation (`BackendGo` vs. `BackendCBC` and `COIN-OR CLP`)

The 11 MAD corpus families ($N = G(I + T + 3)$ variables, $M = G(2T + 3) + I$ constraints) separate solver behavior into three scaling regimes:

<!-- BEGIN GENERATED:MAD_CBC_GAP_TABLE -->
| Problem ID | $G \times I$ ($N \times M$) | Paired `Go / CBC` | Go Total Med (ms) | CBC Total Med (ms) | Root LP (`Go / CBC`) | Go Solve (ms / nodes / iters) | CBC Solve (ms / nodes / iters) | Go Root LP (ms / iters) | CBC Root LP (ms / iters) |
| :--- | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `t1_mad_g2_i4` | $2 \times 4$ ($26 \times 34$) | **0.08x** | 0.08 | 1.08 | 0.68x | 0.05 (1 / 19) | 1.05 (0 / 0) | 0.092 (28) | 0.135 (19) |
| `t1_mad_rand_g2_i4` | $2 \times 4$ ($26 \times 34$) | **0.07x** | 0.49 | 6.85 | 0.70x | 0.46 (2 / 72) | 6.81 (14 / 44) | 0.105 (30) | 0.150 (18) |
| `t2_mad_g2_i8` | $2 \times 8$ ($34 \times 38$) | **0.14x** | 0.16 | 1.19 | 0.76x | 0.13 (1 / 26) | 1.15 (0 / 0) | 0.104 (33) | 0.138 (21) |
| `t2_mad_g3_i9` | $3 \times 9$ ($54 \times 54$) | **0.14x** | 0.22 | 1.56 | 1.00x | 0.15 (1 / 40) | 1.50 (0 / 0) | 0.259 (58) | 0.259 (40) |
| `t2_mad_g4_i12` | $4 \times 12$ ($84 \times 72$) | **0.16x** | 0.36 | 1.93 | 0.84x | 0.29 (1 / 51) | 1.84 (0 / 0) | 0.338 (80) | 0.402 (63) |
| `t2_mad_rand_g2_i8` | $2 \times 8$ ($34 \times 38$) | **0.32x** | 3.05 | 10.81 | 1.01x | 3.00 (43 / 483) | 10.76 (28 / 146) | 0.160 (38) | 0.158 (24) |
| `t2_mad_rand_g3_i9` | $3 \times 9$ ($54 \times 54$) | **0.33x** | 16.74 | 75.63 | 1.00x | 16.65 (196 / 2289) | 75.56 (350 / 1352) | 0.277 (65) | 0.278 (54) |
| `t3_mad_g5_i20` | $5 \times 20$ ($145 \times 95$) | **0.10x** | 0.58 | 5.89 | 1.03x | 0.44 (1 / 75) | 5.74 (0 / 0) | 0.660 (91) | 0.643 (94) |
| `t3_mad_g6_i30` | $6 \times 30$ ($234 \times 120$) | **0.29x** | 1.08 | 3.94 | 1.37x | 0.86 (1 / 98) | 3.70 (0 / 0) | 1.535 (244) | 1.117 (149) |
| `t3_mad_g10_i100` | $10 \times 100$ ($1090 \times 250$) | **0.45x** | 8.26 | 25.47 | 0.70x | 7.21 (2 / 377) | 23.84 (0 / 0) | 2.548 (224) | 3.623 (319) |
| `t3_mad_g4_i1000` | $4 \times 1000$ ($4036 \times 1060$) | **0.23x** | 34.88 | 238.51 | 1.57x | 29.69 (1 / 2439) | 233.83 (0 / 0) | 56.203 (1900) | 35.835 (3128) |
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
| `t3_mkp_200` | $200 \times 8$ | **0.57x** | $23.62 \pm 13.12$ | $38.49 \pm 18.25$ | 23.05 (250 / 2860) | 47.13 (154 / 1145) | 107.84 (1135 / 16) | 224.57 (5000, `NodeLimit`) |
| `t2_mkp_50` | $50 \times 8$ | **0.44x** | $7.16 \pm 7.67$ | $11.79 \pm 8.54$ | 5.08 (1 / 20) | 8.46 (0 / 8) | 14.88 (2 / 4) | 5.70 (118) |
| `t2_binpack_44` | $44 \times 14$ | **0.17x** | $1.25 \pm 0.80$ | $6.38 \pm 2.12$ | 1.01 (2 / 43) | 5.80 (0 / 8) | 1.67 (5 / 6) | 8.88 (772) |
| `t3_cflp_300` | $300 \times 34$ | **0.13x** | $8.15 \pm 5.91$ | $53.68 \pm 11.51$ | 6.11 (1 / 119) | 48.54 (18 / 483) | 18.59 (54 / 34) | 9.00 (116) |
| `t3_lotsizing_504` | $504 \times 336$ | **0.69x** | $69.32 \pm 44.55$ | $89.50 \pm 55.60$ | 79.34 (2 / 1351) | 68.06 (10 / 377) | 117.54 (376 / 206) | 250.05 (2915, `TimeLimit`) |
| `t3_sched_1000` | $1000 \times 100$ | **0.15x** | $10.21 \pm 5.87$ | $60.69 \pm 3.80$ | 7.56 (31 / 917) | 58.93 (0 / 76) | 28.50 (87 / 53) | 250.08 (1732, `TimeLimit`) |
<!-- END GENERATED:NON_MAD_CBC_GAP_TABLE -->

<!-- BEGIN GENERATED:NON_MAD_CBC_NOTES -->
- **Bin-packing tail behavior on `t2_binpack_44`**: pure-Go `BackendGo` ($1.25 \pm 0.80$ ms mean, 1.04 ms median) leads in-process `BackendCBC` ($6.38 \pm 2.12$ ms mean, 5.83 ms median) with a **5.79x** `BackendCBC / BackendGo` geometric-mean speedup (`Go / CBC = 0.17x`), running slower on 0 of 11 trials (peaking at 2.88 ms vs. 11.70 ms), with `CP5 +Presolve` at 8.88 ms vs. `CP6 +Cuts` at 1.67 ms.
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

# 3. Keep the code change uncommitted: every telemetry file records the fingerprint of these sources,
#    and the code, telemetry, and synced docs land in one commit once step 8 passes
go run ./cmd/goblin-bench -print-fingerprint

# 4. Pin every harness to one idle P-core whose hyperthread sibling is also idle (CPUs that share
#    a CORE value in `lscpu -e` are siblings), then run the warm-state Python PuLP + COIN-OR CBC
#    (c1c171ec) baseline
CORE="${CORE:?set CORE to an idle P-core whose sibling is idle}"
BIN="$(mktemp -d)"
CBC_BIN=./third_party/Cbc/dist/bin/cbc taskset -c "$CORE" python3 bench/python_baseline.py --corpus-dir testdata/corpus --out-json bench/results/python_baseline.json --workers 1

# 5. Warm-state goblin benchmarks across separate Default, GOEXPERIMENT=simd, and C++ CBC builds, pinned to the same core
go build -o "$BIN/goblin-bench-default" ./cmd/goblin-bench
GOEXPERIMENT=simd go build -o "$BIN/goblin-bench-simd" ./cmd/goblin-bench
go build -tags=cbc -o "$BIN/goblin-bench-cbc" ./cmd/goblin-bench
taskset -c "$CORE" "$BIN/goblin-bench-default" -backend go -workers 1 -out bench/results/goblin_scalar.json
taskset -c "$CORE" "$BIN/goblin-bench-simd" -backend go -workers 1 -out bench/results/goblin_simd.json
taskset -c "$CORE" "$BIN/goblin-bench-cbc" -backend cbc -workers 1 -out bench/results/goblin_cbc.json

# 6. Warm-state SciPy, goblin/assign, binary-size, and isolated combinatorial MAD benchmarks, pinned to the same core
taskset -c "$CORE" python3 bench/scipy_assign_baseline.py --corpus-dir testdata/assign_corpus --out-json bench/results/scipy_assign_baseline.json
taskset -c "$CORE" "$BIN/goblin-bench-default" -assign -out bench/results/goblin_assign_scalar.json
taskset -c "$CORE" "$BIN/goblin-bench-simd" -assign -out bench/results/goblin_assign_simd.json
taskset -c "$CORE" "$BIN/goblin-bench-default" -binary-size -out bench/results/goblin_binary_size.json
taskset -c "$CORE" "$BIN/goblin-bench-cbc" -mad -out bench/results/goblin_mad.json
CBC_BIN=./third_party/Cbc/dist/bin/cbc taskset -c "$CORE" python3 bench/python_mad_baseline.py --corpus-dir testdata/mad_corpus --goblin-bench "$BIN/goblin-bench-default" --out-json bench/results/python_mad_baseline.json
rm -r -- "${BIN:?}"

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

# 11. Lean 4 Prove Lane build, arm64 + amd64 ELF verification, CLI/JSONL checks, and the default-build Fuzz corpora
./scripts/verify_formal.sh
PYTHONDONTWRITEBYTECODE=1 python3 scripts/extract_elf_track5.py --verify
PYTHONDONTWRITEBYTECODE=1 python3 scripts/extract_amd64_track5e.py --verify

# 12. Optional on-demand target-silicon verification (ephemeral GCE n4-standard-4 AVX-512 + linux/arm64)
./scripts/verify_target_silicon.sh --dry-run
./scripts/verify_target_silicon.sh
```

Running `go test ./...` also executes `TestDocumentationAndBenchmarkSync`, which validates corpus dimensions, parity, symbol identifiers, provenance, formal inventory blocks, and every generated table across `README.md`, `docs/index.md`, `docs/benchmarks.md`, `docs/formal-verification.md`, and `bench/results/final_report.md`.

<!-- BEGIN GENERATED:BENCHMARKS_FORMAL_SUMMARY -->
Automated formal inventory across the workspace covers `26` Lean files (`56,480` LOC: `1,391` authored `theorem` and `lemma` declarations, `6,065` kernel `TheoremInfo` entries, and `233` axiom locks), `6` Go certification files (`21,718` LOC) paired with `33` formal and certified test files (`36,615` LOC), and `50` `Fuzz*` targets (`42` default-build across `./...` plus `8` `-tags=cbc`, matching [`scripts/gcp-fuzz/targets.tsv`](../scripts/gcp-fuzz/targets.tsv)).
<!-- END GENERATED:BENCHMARKS_FORMAL_SUMMARY -->

---

## 11. Combinatorial Group-Item Allocation Benchmarks (`Model.Solve` vs. Pure Branch-and-Cut)

The isolated 13-family combinatorial MAD corpus ([`bench/mad_corpus.go`](../bench/mad_corpus.go), manifest in `testdata/mad_corpus/manifest.json`) evaluates default algebraic `Model.Solve` (automatic structural detection routed to `internal/mad`, alongside internal `StrategyDP` and `StrategyBruteForce` breakdowns when DFS states are at most `MaxDFSStates = 250,000`) against 250 ms-capped pure Branch-and-Cut solves (`Model.Solve` with `WithCombinatorialSearch(false)` and `WithMaxNodes(0)` on `BackendGo`, in-process C++ `BackendCBC`, and end-to-end Python `PuLP + CBC` subprocess execution via [`bench/python_mad_baseline.py`](../bench/python_mad_baseline.py)) across 131 randomized trials. Section 3's 31-family LP/MILP suite explicitly passes `WithCombinatorialSearch(false)` so pure Branch-and-Cut telemetry remains un-obfuscated.

- **Corpus structure**: `pmad_base_g10_i2` defines the canonical 10-group, 2-item, 6-period PMAD base instance on Trial 0 (`Objective = 24137`, `Assignment = [6, 9]`), 8 PMAD families span $G \in \{6, 10, 20\}$, $I \in \{4..12\}$, and $\lambda \in \{0.25, 1.0\}$ (`RoundWeight = 6 * lambda`), and 4 `mad_comb_rand_*` families mirror `BuildMADRandom` weights with `DesignatedItems = [I-G..I-1]` and `RoundWeight = 1.0`.
- **Parity and containment**: `CheckMADParity` requires `1e-9` objective parity across default `Model.Solve`, internal `StrategyDP`, and `StrategyBruteForce`, and `[BestBound, Incumbent]` containment plus `1e-5` `StatusOptimal` parity across the 250 ms-capped MILP baselines (`BackendGo`, in-process `BackendCBC`, and Python `PuLP + CBC`).

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Auto Trial (Med) Sum (ms) | DP Trial (Med) Sum (ms) | DFS Trial (Med) Sum (ms) | MILP Go Trial (Med) Sum (ms) [Opt] | In-Process CBC Trial (Med) Sum (ms) [Opt] | Python PuLP+CBC Trial (Med) Sum (ms) [Opt] | Equal-Family `MILP Go / Auto` [95% CI] | Equal-Family `CBC / Auto` [95% CI] | Equal-Family `Python / Auto` [95% CI] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| PMAD base (`G = 10, I = 2`) | 1 (11) | 0.364 (0.0329) | 0.0997 (0.0090) | 0.979 (0.0881) | 909.4 (16.3) [8/11] | 712.0 (63.5) [11/11] | 1584.0 (178.7) [11/11] | **843.0x** | **1777.7x** | **3589.4x** |
| PMAD small & medium (`I <= 10`) | 6 (66) | 97.173 (8.816) | 94.720 (8.609) | 385.996 (35.017) [2/6] | 15630.6 (1500.8) [9/66] | 12690.4 (1162.7) [27/66] | 15898.1 (1443.4) [23/66] | **434.6x** [79.3x-2380.2x] | **311.8x** [83.5x-1163.6x] | **437.4x** [90.8x-2107.8x] |
| PMAD large (`I = 12`) | 2 (10) | 299.641 (60.027) | 297.345 (59.501) | skip (>250k) | 2501.7 (500.3) [0/10] | 2542.5 (507.8) [0/10] | 2758.8 (551.1) [0/10] | **8.9x** [0.1x-1040.4x] | **9.1x** [0.1x-918.9x] | **9.9x** [0.1x-726.7x] |
| Random-weight MAD controls (`I <= 12`) | 4 (44) | 4.843 (0.440) | 4.157 (0.381) | 291.119 (26.266) | 2193.5 (255.4) [39/44] | 3851.7 (371.0) [35/44] | 5083.3 (513.2) [34/44] | **126.5x** [24.3x-658.5x] | **632.7x** [306.8x-1304.6x] | **1247.7x** [538.6x-2890.2x] |
| **All 13 combinatorial MAD families** | 13 (131) | 402.021 (69.316) | 396.322 (68.500) | 678.094 (61.371) [7/13] | 21235.3 (2272.9) [56/131] | 19796.5 (2105.0) [73/131] | 25324.2 (2686.4) [68/131] | **172.1x** [55.4x-534.4x] | **257.2x** [87.4x-757.4x] | **396.1x** [115.7x-1356.2x] |
<!-- END GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
| Problem ID | $G \times I \times T$ | $\lambda$ | Auto Strategy | Auto Med (ms) | DP Med (ms) | DFS Med (ms) | MILP Go 250 ms | In-Process CBC 250 ms | Python PuLP+CBC 250 ms | Trial 0 Obj | Parity |
| :--- | :---: | ---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `pmad_base_g10_i2` | $10 \times 2 \times 6$ | 1.00 | `DP` | 0.0329 | 0.0090 | 0.0881 | 16.30 (8/11 opt) | 63.51 (`Optimal`) | 178.72 (`Optimal`) | 24137.0 | `OK` |
| `pmad_g6_i6_lam025` | $6 \times 6 \times 6$ | 0.25 | `DP` | 0.110 | 0.0878 | 26.473 | 250.03 (5/11 opt) | 100.01 (`Optimal`) | 172.54 (`Optimal`) | 13259.5 | `OK` |
| `pmad_g6_i10_lam10` | $6 \times 10 \times 6$ | 1.00 | `DP` | 2.772 | 2.817 | skip (>250k) | 250.08 (`TimeLimit`) | 251.68 (1/11 opt) | 273.80 (`TimeLimit`) | 14018.0 | `OK` |
| `pmad_g6_i12_lam025` | $6 \times 12 \times 6$ | 0.25 | `DP` | 19.315 | 19.100 | skip (>250k) | 250.15 (`TimeLimit`) | 251.57 (`TimeLimit`) | 265.09 (`TimeLimit`) | 9787.0 | `OK` |
| `pmad_g10_i4_lam025` | $10 \times 4 \times 6$ | 0.25 | `DP` | 0.0598 | 0.0330 | 8.543 | 250.04 (4/11 opt) | 52.31 (`Optimal`) | 145.73 (`Optimal`) | 23954.0 | `OK` |
| `pmad_g10_i8_lam10` | $10 \times 8 \times 6$ | 1.00 | `DP` | 0.757 | 0.716 | skip (>250k) | 250.14 (`TimeLimit`) | 252.85 (3/11 opt) | 282.55 (`TimeLimit`) | 21928.0 | `OK` |
| `pmad_g10_i10_lam025` | $10 \times 10 \times 6$ | 0.25 | `DP` | 4.817 | 4.696 | skip (>250k) | 250.26 (`TimeLimit`) | 252.10 (1/11 opt) | 283.19 (1/11 opt) | 22570.0 | `OK` |
| `pmad_g20_i6_lam10` | $20 \times 6 \times 6$ | 1.00 | `DP` | 0.301 | 0.259 | skip (>250k) | 250.27 (`TimeLimit`) | 253.80 (`TimeLimit`) | 285.62 (`TimeLimit`) | 43530.0 | `OK` |
| `pmad_g20_i12_lam10` | $20 \times 12 \times 6$ | 1.00 | `DP` | 40.712 | 40.401 | skip (>250k) | 250.20 (`TimeLimit`) | 256.21 (`TimeLimit`) | 286.02 (`TimeLimit`) | 38256.0 | `OK` |
| `mad_comb_rand_g2_i4` | $2 \times 4 \times 6$ | 0.00 | `BruteForce` | 0.0133 | 0.0033 | 0.0022 | 0.51 (`Optimal`) | 10.81 (`Optimal`) | 32.77 (`Optimal`) | 4601.0 | `OK` |
| `mad_comb_rand_g2_i8` | $2 \times 8 \times 6$ | 0.00 | `BruteForce` | 0.0337 | 0.0306 | 0.0185 | 2.96 (`Optimal`) | 12.33 (`Optimal`) | 44.26 (`Optimal`) | 5975.0 | `OK` |
| `mad_comb_rand_g3_i9` | $3 \times 9 \times 6$ | 0.00 | `DP` | 0.0637 | 0.0439 | 0.244 | 16.84 (`Optimal`) | 96.91 (`Optimal`) | 172.58 (`Optimal`) | 7720.0 | `OK` |
| `mad_comb_rand_g4_i12` | $4 \times 12 \times 6$ | 0.00 | `DP` | 0.330 | 0.303 | 26.001 | 235.11 (6/11 opt) | 250.91 (2/11 opt) | 263.59 (1/11 opt) | 7905.0 | `OK` |
<!-- END GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
