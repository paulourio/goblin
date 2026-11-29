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
- **Unified telemetry source**: fingerprint `7def0c93112670e3` (working tree on top of commit `20cb852d089edbae649ac5dd5ecbd193afc24b70`), Go toolchains default `go1.27.3-X:nodwarf5` and SIMD `go1.27.3-X:simd`, Linux kernel `6.18.64-gentoo-r1-x86_64`; the documentation gate rejects any telemetry file whose commit, fingerprint, toolchain SIMD mode, or kernel differs.
- **CPU affinity**: goblin `14`; Python + CBC `14`; Python + SciPy `14`.
- **Python MILP reference**: PuLP `4.2.0`, `CBC devel (git:c1c171ec)` (`cbc`, SHA-256 `0be2af228dd0056d`, `ratioGap=1e-6`, `allowableGap=1e-6`).
- **Python LSAP reference**: SciPy `1.18.1` (`scipy.optimize.linear_sum_assignment`, C++ `rectangular_lsap`), NumPy `2.5.4`.
- **CBC subprocess spawn floor**: 8.86 ms median on a 1-variable MILP and 7.65 ms median on a 1-variable LP (measured separately for provenance; summary tables report unadjusted wall times and paired ratios without floor subtraction).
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
| Tier 1: Canonical micro-models (`N <= 26`, spawn-dominated) | 10 (110) | **466.42x** [206.66x-1052.65x] | 466.42x | 0.05x | 8.8 (0.7) | 149.1 (13.9) | 1354.2 (120.1) | 644.59x [43.59x-3349.49x] |
| Tier 2: Target p90 MILPs (`30 <= N <= 84`) | 13 (143) | **21.73x** [12.54x-37.67x] | 21.73x | 0.18x | 563.2 (35.1) | 1690.8 (150.6) | 4683.7 (449.1) | 27.96x [1.20x-187.05x] |
| Tier 3: Large tail MILPs (`145 <= N <= 4036`) | 8 (40) | **9.44x** [4.32x-20.61x] | 9.44x | 0.28x | 907.3 (167.8) | 2503.3 (510.2) | 6252.6 (1079.3) | 9.40x [1.06x-69.86x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **13.33x** [7.39x-24.05x] | 15.02x | 0.22x | 1146.6 (156.3) | 2873.9 (375.5) | 7132.9 (1022.2) | 14.98x [1.20x-187.05x] |
| Tier 3 non-MAD MILPs | 4 (20) | **7.00x** [1.15x-42.61x] | 7.00x | 0.31x | 591.9 (122.0) | 1241.0 (229.8) | 2824.5 (607.1) | 4.56x [1.42x-69.86x] |
| Planted-gap MAD family (zero root LP gap by design) | 8 (64) | **27.94x** [11.71x-66.70x] | 37.52x | 0.17x | 324.9 (46.7) | 1332.6 (286.4) | 3931.3 (517.9) | 39.55x [1.06x-194.60x] |
| Random-weight MAD (negative controls) | 3 (33) | **17.46x** [0.55x-555.42x] | 17.46x | 0.20x | 338.7 (21.0) | 946.3 (94.5) | 2380.1 (255.6) | 15.62x [1.20x-143.53x] |
| All non-planted families (Tiers 1-3) | 23 (229) | **56.52x** [22.67x-140.91x] | 70.35x | 0.12x | 1154.5 (157.0) | 3010.5 (388.2) | 8359.2 (1130.6) | 59.46x [1.20x-3349.49x] |
| All 31 synthetic corpus families | 31 (293) | **47.12x** [23.44x-94.73x] | 61.32x | 0.13x | 1479.4 (203.7) | 4343.2 (674.6) | 12290.5 (1648.5) | 50.76x [1.06x-3349.49x] |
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
| `t1_mad_g2_i4` | $2 \times 4$ | 26 | 34 | **137.0x** [67.7x-194.6x] | 0.08 | 11.77 | 0.05 | 11.49 | 0.028 | 0.250 | 2400.0 | `OK` |
| `t1_mad_rand_g2_i4` | $2 \times 4$ | 26 | 34 | **86.0x** [43.6x-143.5x] | 0.49 | 39.19 | 0.46 | 38.94 | 0.028 | 0.265 | 4601.0 | `OK` |
| `t2_mad_g2_i8` | $2 \times 8$ | 34 | 38 | **64.2x** [56.3x-69.3x] | 0.16 | 10.59 | 0.13 | 10.29 | 0.034 | 0.303 | 2400.0 | `OK` |
| `t2_mad_g3_i9` | $3 \times 9$ | 54 | 54 | **50.1x** [36.2x-67.7x] | 0.25 | 11.30 | 0.15 | 10.88 | 0.054 | 0.435 | 4800.0 | `OK` |
| `t2_mad_g4_i12` | $4 \times 12$ | 84 | 72 | **32.1x** [28.4x-36.5x] | 0.38 | 11.99 | 0.30 | 11.37 | 0.080 | 0.613 | 8000.0 | `OK` |
| `t2_mad_rand_g2_i8` | $2 \times 8$ | 34 | 38 | **9.4x** [3.5x-27.4x] | 3.07 | 49.24 | 3.03 | 48.93 | 0.044 | 0.311 | 5975.0 | `OK` |
| `t2_mad_rand_g3_i9` | $3 \times 9$ | 54 | 54 | **6.6x** [1.2x-28.3x] | 17.42 | 167.21 | 17.35 | 166.77 | 0.070 | 0.441 | 7720.0 | `OK` |
| `t3_mad_g5_i20` | $5 \times 20$ | 145 | 95 | **29.9x** [23.3x-33.9x] | 0.63 | 19.48 | 0.46 | 18.36 | 0.165 | 1.033 | 12000.0 | `OK` |
| `t3_mad_g6_i30` | $6 \times 30$ | 234 | 120 | **15.8x** [10.0x-21.3x] | 1.12 | 19.29 | 0.88 | 17.57 | 0.245 | 1.754 | 16800.0 | `OK` |
| `t3_mad_g10_i100` | $10 \times 100$ | 1090 | 250 | **5.5x** [1.1x-13.8x] | 9.28 | 62.05 | 7.61 | 54.40 | 1.179 | 8.271 | 88000.0 | `OK` |
| `t3_mad_g4_i1000` | $4 \times 1000$ | 4036 | 1060 | **10.0x** [4.5x-24.2x] | 34.81 | 371.41 | 30.25 | 336.38 | 4.678 | 35.291 | 208000.0 | `OK` |
<!-- END GENERATED:MAD_PIPELINE_TABLE -->

### MAD Cross-Instance Latency Dispersion Across Randomized Instances (`Mean ± SD [95% CI]`)

<!-- BEGIN GENERATED:MAD_STATS_TABLE -->
| Problem ID | $G \times I$ | Trials | `goblin (Go)` Scalar Total (Mean $\pm$ SD [95% CI], ms) | Python `PuLP + CBC` Total (Mean $\pm$ SD [95% CI], ms) | `goblin (Go)` SIMD Total (Mean $\pm$ SD [95% CI], ms) |
| :--- | :---: | ---: | ---: | ---: | ---: |
| `t1_mad_g2_i4` | $2 \times 4$ | 11 | $0.09 \pm 0.03$ ($\pm 0.02$) | $11.63 \pm 1.49$ ($\pm 1.00$) | $0.09 \pm 0.03$ ($\pm 0.02$) |
| `t1_mad_rand_g2_i4` | $2 \times 4$ | 11 | $0.51 \pm 0.23$ ($\pm 0.16$) | $41.09 \pm 13.26$ ($\pm 8.91$) | $0.53 \pm 0.25$ ($\pm 0.17$) |
| `t2_mad_g2_i8` | $2 \times 8$ | 11 | $0.17 \pm 0.01$ ($\pm 0.00$) | $10.61 \pm 0.37$ ($\pm 0.25$) | $0.18 \pm 0.01$ ($\pm 0.01$) |
| `t2_mad_g3_i9` | $3 \times 9$ | 11 | $0.23 \pm 0.05$ ($\pm 0.03$) | $11.34 \pm 0.16$ ($\pm 0.11$) | $0.28 \pm 0.08$ ($\pm 0.06$) |
| `t2_mad_g4_i12` | $4 \times 12$ | 11 | $0.38 \pm 0.01$ ($\pm 0.01$) | $12.16 \pm 0.83$ ($\pm 0.56$) | $0.38 \pm 0.02$ ($\pm 0.01$) |
| `t2_mad_rand_g2_i8` | $2 \times 8$ | 11 | $4.55 \pm 3.54$ ($\pm 2.38$) | $36.80 \pm 17.18$ ($\pm 11.54$) | $4.41 \pm 3.30$ ($\pm 2.21$) |
| `t2_mad_rand_g3_i9` | $3 \times 9$ | 11 | $25.73 \pm 27.76$ ($\pm 18.65$) | $138.48 \pm 62.92$ ($\pm 42.27$) | $24.41 \pm 24.40$ ($\pm 16.39$) |
| `t3_mad_g5_i20` | $5 \times 20$ | 5 | $0.63 \pm 0.02$ ($\pm 0.02$) | $18.93 \pm 2.55$ ($\pm 3.17$) | $0.78 \pm 0.05$ ($\pm 0.06$) |
| `t3_mad_g6_i30` | $6 \times 30$ | 5 | $1.26 \pm 0.39$ ($\pm 0.49$) | $19.32 \pm 0.21$ ($\pm 0.26$) | $1.25 \pm 0.37$ ($\pm 0.46$) |
| `t3_mad_g10_i100` | $10 \times 100$ | 5 | $18.10 \pm 22.55$ ($\pm 27.99$) | $64.28 \pm 3.31$ ($\pm 4.12$) | $17.67 \pm 22.17$ ($\pm 27.52$) |
| `t3_mad_g4_i1000` | $4 \times 1000$ | 5 | $43.09 \pm 14.94$ ($\pm 18.55$) | $583.10 \pm 613.51$ ($\pm 761.65$) | $40.55 \pm 15.22$ ($\pm 18.90$) |
<!-- END GENERATED:MAD_STATS_TABLE -->

### MAD Solver-Core Checkpoint Progression

Checkpoints `CP4 Base` (branch-and-bound without presolve, cuts, or heuristics), `CP5 +Presolve`, and `CP6 +Cuts` run under a 250 ms time limit and a 5,000-node cap; checkpoints that stop at a limit show the limit status.

<!-- BEGIN GENERATED:MAD_CHECKPOINT_TABLE -->
| Problem ID | CP7 Full (ms / nodes / cuts) | CP6 +Cuts (ms / nodes / cuts) | CP5 +Presolve (ms / nodes) | CP4 Base (ms / nodes) | Root LP (ms) | Trial 0 Obj | Root LP Obj |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `t1_mad_g2_i4` | **0.05** (1 / 0) | 0.06 (1 / 0) | 0.07 (1) | 0.60 (4) | 0.088 | 2400.00 | 2400.00 |
| `t1_mad_rand_g2_i4` | **0.46** (2 / 0) | 0.58 (12 / 0) | 0.57 (12) | 0.80 (109) | 0.109 | 4601.00 | 4257.00 |
| `t2_mad_g2_i8` | **0.13** (1 / 0) | 0.98 (8 / 0) | 0.84 (8) | 0.85 (9) | 0.108 | 2400.00 | 2400.00 |
| `t2_mad_g3_i9` | **0.15** (1 / 0) | 0.12 (2 / 0) | 0.13 (2) | 2.76 (13) | 0.246 | 4800.00 | 4800.00 |
| `t2_mad_g4_i12` | **0.30** (1 / 0) | 3.49 (22 / 0) | 3.37 (22) | 5.39 (23) | 0.353 | 8000.00 | 8000.00 |
| `t2_mad_rand_g2_i8` | **3.03** (43 / 0) | 3.38 (112 / 0) | 3.91 (112) | 4.79 (45) | 0.227 | 5975.00 | 5894.00 |
| `t2_mad_rand_g3_i9` | **17.35** (196 / 0) | 33.49 (188 / 0) | 34.99 (188) | 107.78 (682) | 0.307 | 7720.00 | 6060.00 |
| `t3_mad_g5_i20` | **0.46** (1 / 0) | 3.64 (17 / 0) | 2.98 (17) | 0.53 (1) | 0.682 | 12000.00 | 12000.00 |
| `t3_mad_g6_i30` | **0.88** (1 / 0) | 9.98 (58 / 0) | 8.68 (58) | 14.90 (74) | 1.674 | 16800.00 | 16800.00 |
| `t3_mad_g10_i100` | **7.61** (2 / 0) | 22.25 (25 / 0) | 20.16 (25) | 250.37 (155, `TimeLimit`) | 2.717 | 88000.00 | 88000.00 |
| `t3_mad_g4_i1000` | **30.25** (1 / 0) | 33.31 (2 / 0) | 31.36 (2) | 250.19 (9, `TimeLimit`) | 57.648 | 208000.00 | 208000.00 |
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
| `t1_std_lp` | 3 | 3 | **806.8x** [485.8x-1428.0x] | 0.01 | 7.62 | 0.00 | 7.55 | 0.005 | 0.070 | `OK` |
| `t1_std_lp_max` | 3 | 3 | **868.9x** [499.2x-1327.5x] | 0.01 | 8.23 | 0.00 | 8.15 | 0.005 | 0.076 | `OK` |
| `t1_std_mip` | 3 | 3 | **772.3x** [541.7x-1135.6x] | 0.01 | 8.80 | 0.01 | 8.73 | 0.005 | 0.074 | `OK` |
| `t1_mip_float_obj` | 3 | 3 | **1054.5x** [467.0x-1339.8x] | 0.01 | 9.03 | 0.00 | 8.94 | 0.003 | 0.077 | `OK` |
| `t1_whiskas` | 6 | 5 | **683.5x** [471.7x-1089.4x] | 0.01 | 7.97 | 0.01 | 7.87 | 0.006 | 0.101 | `OK` |
| `t1_furniture` | 2 | 3 | **333.2x** [93.2x-1145.3x] | 0.02 | 8.88 | 0.02 | 8.81 | 0.003 | 0.067 | `OK` |
| `t1_knapsack_12` | 12 | 3 | **109.7x** [49.3x-358.7x] | 0.11 | 10.34 | 0.10 | 10.23 | 0.009 | 0.106 | `OK` |
| `t1_infeasible_mip` | 2 | 1 | **2896.9x** [2456.8x-3349.5x] | 0.00 | 8.32 | 0.00 | 8.26 | 0.003 | 0.066 | `OK` |
| `t1_mad_g2_i4` | 26 | 34 | **137.0x** [67.7x-194.6x] | 0.08 | 11.77 | 0.05 | 11.49 | 0.028 | 0.250 | `OK` |
| `t1_mad_rand_g2_i4` | 26 | 34 | **86.0x** [43.6x-143.5x] | 0.49 | 39.19 | 0.46 | 38.94 | 0.028 | 0.265 | `OK` |
| `t2_mkp_30` | 30 | 6 | **9.7x** [4.9x-14.8x] | 2.46 | 28.29 | 2.44 | 28.12 | 0.023 | 0.176 | `OK` |
| `t2_mkp_50` | 50 | 8 | **5.2x** [2.6x-27.1x] | 5.19 | 17.46 | 5.15 | 17.19 | 0.033 | 0.262 | `OK` |
| `t2_cflp_36` | 36 | 11 | **72.6x** [35.7x-187.0x] | 0.18 | 15.06 | 0.16 | 14.86 | 0.021 | 0.200 | `OK` |
| `t2_cflp_49` | 49 | 13 | **45.5x** [19.8x-138.9x] | 0.34 | 12.52 | 0.32 | 12.28 | 0.024 | 0.236 | `OK` |
| `t2_gap_45` | 45 | 13 | **22.2x** [4.7x-76.0x] | 0.88 | 22.00 | 0.86 | 21.78 | 0.023 | 0.227 | `OK` |
| `t2_lotsizing_48` | 48 | 32 | **13.6x** [5.4x-33.8x] | 3.56 | 75.60 | 3.53 | 75.27 | 0.031 | 0.261 | `OK` |
| `t2_binpack_44` | 44 | 14 | **15.0x** [6.3x-31.7x] | 1.05 | 16.02 | 1.03 | 15.81 | 0.024 | 0.220 | `OK` |
| `t2_setcover_50` | 50 | 20 | **50.3x** [7.2x-126.6x] | 0.19 | 11.77 | 0.15 | 11.44 | 0.037 | 0.308 | `OK` |
| `t2_mad_g2_i8` | 34 | 38 | **64.2x** [56.3x-69.3x] | 0.16 | 10.59 | 0.13 | 10.29 | 0.034 | 0.303 | `OK` |
| `t2_mad_g3_i9` | 54 | 54 | **50.1x** [36.2x-67.7x] | 0.25 | 11.30 | 0.15 | 10.88 | 0.054 | 0.435 | `OK` |
| `t2_mad_g4_i12` | 84 | 72 | **32.1x** [28.4x-36.5x] | 0.38 | 11.99 | 0.30 | 11.37 | 0.080 | 0.613 | `OK` |
| `t2_mad_rand_g2_i8` | 34 | 38 | **9.4x** [3.5x-27.4x] | 3.07 | 49.24 | 3.03 | 48.93 | 0.044 | 0.311 | `OK` |
| `t2_mad_rand_g3_i9` | 54 | 54 | **6.6x** [1.2x-28.3x] | 17.42 | 167.21 | 17.35 | 166.77 | 0.070 | 0.441 | `OK` |
| `t3_mkp_200` | 200 | 8 | **3.6x** [3.0x-5.0x] | 23.80 | 115.04 | 23.70 | 114.43 | 0.101 | 0.611 | `OK` |
| `t3_cflp_300` | 300 | 34 | **31.6x** [7.8x-69.9x] | 6.90 | 249.97 | 6.79 | 249.06 | 0.112 | 0.920 | `OK` |
| `t3_lotsizing_504` | 504 | 336 | **2.4x** [1.4x-4.2x] | 82.51 | 161.32 | 82.27 | 159.47 | 0.272 | 1.865 | `OK` |
| `t3_sched_1000` | 1000 | 100 | **8.6x** [3.7x-13.2x] | 8.75 | 80.72 | 8.39 | 77.85 | 0.359 | 2.783 | `OK` |
| `t3_mad_g5_i20` | 145 | 95 | **29.9x** [23.3x-33.9x] | 0.63 | 19.48 | 0.46 | 18.36 | 0.165 | 1.033 | `OK` |
| `t3_mad_g6_i30` | 234 | 120 | **15.8x** [10.0x-21.3x] | 1.12 | 19.29 | 0.88 | 17.57 | 0.245 | 1.754 | `OK` |
| `t3_mad_g10_i100` | 1090 | 250 | **5.5x** [1.1x-13.8x] | 9.28 | 62.05 | 7.61 | 54.40 | 1.179 | 8.271 | `OK` |
| `t3_mad_g4_i1000` | 4036 | 1060 | **10.0x** [4.5x-24.2x] | 34.81 | 371.41 | 30.25 | 336.38 | 4.678 | 35.291 | `OK` |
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
- **Negative controls** (`n + m < 32`, no AVX2 kernel can run): 3 of 8 have a 95% interval excluding 1. Observed shifts on these micro-models reflect binary code layout and run-to-run variance under `GOEXPERIMENT=simd`, not vector execution.
- **Instances where AVX2 can run**: 2 faster, 3 slower, 18 with no detectable effect, out of 23.
<!-- END GENERATED:SIMD_SUMMARY -->

<!-- BEGIN GENERATED:SIMD_EFFECT_TABLE -->
| Problem ID | `n + m` | AVX2 `Dot64`/`Axpy64` reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `t1_std_lp` | 6 | no (control) | identical source | 0.96x [0.92x-1.01x] | 0.004 | 0.005 | 11 |
| `t1_std_lp_max` | 6 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.94x [0.89x-0.98x] | 0.004 | 0.004 | 11 |
| `t1_std_mip` | 6 | no (control) | identical source | 0.99x [0.94x-1.03x] | 0.006 | 0.006 | 11 |
| `t1_mip_float_obj` | 6 | no (control) | identical source | 1.06x [0.82x-1.36x] | 0.004 | 0.004 | 11 |
| `t1_whiskas` | 11 | no (control) | identical source | 0.87x [0.70x-1.09x] | 0.005 | 0.007 | 11 |
| `t1_furniture` | 5 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.93x [0.90x-0.97x] | 0.016 | 0.017 | 11 |
| `t1_knapsack_12` | 15 | no (control) | identical source | 0.98x [0.94x-1.01x] | 0.101 | 0.107 | 11 |
| `t1_infeasible_mip` | 3 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.92x [0.90x-0.93x] | 0.000 | 0.000 | 11 |
| `t1_mad_g2_i4` | 60 | possible | no detectable effect | 0.97x [0.93x-1.01x] | 0.047 | 0.047 | 11 |
| `t1_mad_rand_g2_i4` | 60 | possible | SIMD slower | 0.97x [0.95x-0.99x] | 0.463 | 0.477 | 11 |
| `t2_mkp_30` | 36 | possible | no detectable effect | 0.99x [0.97x-1.01x] | 2.445 | 2.421 | 11 |
| `t2_mkp_50` | 58 | possible | SIMD slower | 0.99x [0.99x-1.00x] | 5.154 | 5.159 | 11 |
| `t2_cflp_36` | 47 | possible | no detectable effect | 1.01x [0.99x-1.04x] | 0.162 | 0.155 | 11 |
| `t2_cflp_49` | 62 | possible | no detectable effect | 0.98x [0.92x-1.03x] | 0.316 | 0.321 | 11 |
| `t2_gap_45` | 58 | possible | no detectable effect | 1.00x [0.96x-1.04x] | 0.858 | 0.858 | 11 |
| `t2_lotsizing_48` | 80 | possible | no detectable effect | 1.01x [0.95x-1.07x] | 3.533 | 3.565 | 11 |
| `t2_binpack_44` | 58 | possible | no detectable effect | 0.99x [0.94x-1.04x] | 1.031 | 1.030 | 11 |
| `t2_setcover_50` | 70 | possible | no detectable effect | 0.95x [0.90x-1.01x] | 0.145 | 0.177 | 11 |
| `t2_mad_g2_i8` | 72 | possible | SIMD slower | 0.94x [0.91x-0.96x] | 0.130 | 0.139 | 11 |
| `t2_mad_g3_i9` | 108 | possible | no detectable effect | 0.91x [0.82x-1.00x] | 0.147 | 0.150 | 11 |
| `t2_mad_g4_i12` | 156 | possible | no detectable effect | 0.99x [0.98x-1.01x] | 0.296 | 0.294 | 11 |
| `t2_mad_rand_g2_i8` | 72 | possible | no detectable effect | 1.01x [0.94x-1.09x] | 3.029 | 3.504 | 11 |
| `t2_mad_rand_g3_i9` | 108 | possible | no detectable effect | 1.02x [0.99x-1.05x] | 17.348 | 17.524 | 11 |
| `t3_mkp_200` | 208 | possible | no detectable effect | 1.21x [0.93x-1.57x] | 23.698 | 22.157 | 5 |
| `t3_cflp_300` | 334 | possible | no detectable effect | 1.02x [0.95x-1.10x] | 6.792 | 6.193 | 5 |
| `t3_lotsizing_504` | 840 | possible | SIMD faster | 1.02x [1.00x-1.04x] | 82.275 | 79.502 | 5 |
| `t3_sched_1000` | 1100 | possible | no detectable effect | 1.03x [0.92x-1.14x] | 8.395 | 7.771 | 5 |
| `t3_mad_g5_i20` | 240 | possible | no detectable effect | 0.88x [0.77x-1.01x] | 0.461 | 0.530 | 5 |
| `t3_mad_g6_i30` | 354 | possible | no detectable effect | 0.99x [0.71x-1.38x] | 0.880 | 0.851 | 5 |
| `t3_mad_g10_i100` | 1340 | possible | no detectable effect | 1.00x [0.86x-1.16x] | 7.610 | 7.665 | 5 |
| `t3_mad_g4_i1000` | 5096 | possible | SIMD faster | 1.09x [1.03x-1.15x] | 30.248 | 28.183 | 5 |
<!-- END GENERATED:SIMD_EFFECT_TABLE -->

---

## 6. Full Corpus Solver-Core Checkpoint Progression

<!-- BEGIN GENERATED:FULL_CHECKPOINT_TABLE -->
| Problem ID | CP7 Full (ms / nodes / cuts) | CP6 +Cuts (ms / nodes / cuts) | CP5 +Presolve (ms / nodes) | CP4 Base (ms / nodes) | Root LP (ms) | Trial 0 Obj | Root LP Obj |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `t1_std_lp` | **0.00** (1 / 0) | 0.00 (1 / 0) | 0.00 (1) | 0.00 (1) | 0.002 | 54.00 | 54.00 |
| `t1_std_lp_max` | **0.00** (1 / 0) | 0.00 (1 / 0) | 0.00 (1) | 0.00 (1) | 0.002 | 80.00 | 80.00 |
| `t1_std_mip` | **0.01** (1 / 0) | 0.00 (1 / 0) | 0.00 (1) | 0.01 (3) | 0.002 | 64.00 | 58.00 |
| `t1_mip_float_obj` | **0.00** (1 / 0) | 0.00 (1 / 0) | 0.00 (1) | 0.01 (3) | 0.002 | 64.95 | 58.90 |
| `t1_whiskas` | **0.01** (1 / 0) | 0.01 (1 / 0) | 0.00 (1) | 0.00 (1) | 0.004 | 0.52 | 0.52 |
| `t1_furniture` | **0.02** (1 / 0) | 0.01 (1 / 0) | 0.02 (1) | 0.01 (1) | 0.003 | 1075.00 | 1075.00 |
| `t1_knapsack_12` | **0.10** (1 / 8) | 0.12 (2 / 8) | 0.17 (18) | 0.25 (35) | 0.008 | 513.24 | 578.65 |
| `t1_infeasible_mip` | **0.00** (0 / 0) | 0.00 (0 / 0) | 0.00 (0) | 0.00 (0) | 0.001 | 0.00 | 1.50 |
| `t1_mad_g2_i4` | **0.05** (1 / 0) | 0.06 (1 / 0) | 0.07 (1) | 0.60 (4) | 0.088 | 2400.00 | 2400.00 |
| `t1_mad_rand_g2_i4` | **0.46** (2 / 0) | 0.58 (12 / 0) | 0.57 (12) | 0.80 (109) | 0.109 | 4601.00 | 4257.00 |
| `t2_mkp_30` | **2.44** (5 / 9) | 3.28 (40 / 9) | 1.21 (51) | 1.10 (61) | 0.028 | 1917.24 | 1966.92 |
| `t2_mkp_50` | **5.15** (1 / 4) | 15.00 (2 / 4) | 5.83 (118) | 5.35 (111) | 0.045 | 2620.01 | 2648.37 |
| `t2_cflp_36` | **0.16** (1 / 2) | 0.25 (3 / 2) | 0.18 (7) | 0.19 (7) | 0.027 | 801.17 | 781.97 |
| `t2_cflp_49` | **0.32** (1 / 10) | 0.67 (4 / 10) | 0.35 (9) | 0.31 (9) | 0.039 | 909.02 | 827.30 |
| `t2_gap_45` | **0.86** (1 / 9) | 0.43 (1 / 9) | 1.82 (41) | 2.09 (60) | 0.029 | 195.18 | 178.04 |
| `t2_lotsizing_48` | **3.53** (2 / 37) | 7.32 (25 / 37) | 3.36 (162) | 3.79 (199) | 0.065 | 2245.81 | 2052.34 |
| `t2_binpack_44` | **1.03** (2 / 6) | 1.51 (5 / 6) | 9.64 (772) | 30.12 (1941) | 0.029 | 30.32 | 29.30 |
| `t2_setcover_50` | **0.15** (1 / 6) | 0.40 (2 / 6) | 0.70 (6) | 0.67 (6) | 0.032 | 58.10 | 56.84 |
| `t2_mad_g2_i8` | **0.13** (1 / 0) | 0.98 (8 / 0) | 0.84 (8) | 0.85 (9) | 0.108 | 2400.00 | 2400.00 |
| `t2_mad_g3_i9` | **0.15** (1 / 0) | 0.12 (2 / 0) | 0.13 (2) | 2.76 (13) | 0.246 | 4800.00 | 4800.00 |
| `t2_mad_g4_i12` | **0.30** (1 / 0) | 3.49 (22 / 0) | 3.37 (22) | 5.39 (23) | 0.353 | 8000.00 | 8000.00 |
| `t2_mad_rand_g2_i8` | **3.03** (43 / 0) | 3.38 (112 / 0) | 3.91 (112) | 4.79 (45) | 0.227 | 5975.00 | 5894.00 |
| `t2_mad_rand_g3_i9` | **17.35** (196 / 0) | 33.49 (188 / 0) | 34.99 (188) | 107.78 (682) | 0.307 | 7720.00 | 6060.00 |
| `t3_mkp_200` | **23.70** (250 / 14) | 111.59 (1135 / 16) | 229.07 (5000, `NodeLimit`) | 218.05 (5000, `NodeLimit`) | 0.198 | 12906.80 | 12955.46 |
| `t3_cflp_300` | **6.79** (1 / 28) | 19.70 (54 / 34) | 9.31 (116) | 9.62 (118) | 0.184 | 2187.30 | 2081.53 |
| `t3_lotsizing_504` | **82.27** (2 / 206) | 124.57 (376 / 206) | 250.04 (2712, `TimeLimit`) | 250.11 (2870, `TimeLimit`) | 0.754 | 13120.44 | 10518.99 |
| `t3_sched_1000` | **8.39** (31 / 55) | 28.46 (87 / 53) | 250.08 (1700, `TimeLimit`) | 250.03 (1711, `TimeLimit`) | 0.226 | 46818.28 | 46971.09 |
| `t3_mad_g5_i20` | **0.46** (1 / 0) | 3.64 (17 / 0) | 2.98 (17) | 0.53 (1) | 0.682 | 12000.00 | 12000.00 |
| `t3_mad_g6_i30` | **0.88** (1 / 0) | 9.98 (58 / 0) | 8.68 (58) | 14.90 (74) | 1.674 | 16800.00 | 16800.00 |
| `t3_mad_g10_i100` | **7.61** (2 / 0) | 22.25 (25 / 0) | 20.16 (25) | 250.37 (155, `TimeLimit`) | 2.717 | 88000.00 | 88000.00 |
| `t3_mad_g4_i1000` | **30.25** (1 / 0) | 33.31 (2 / 0) | 31.36 (2) | 250.19 (9, `TimeLimit`) | 57.648 | 208000.00 | 208000.00 |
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
| Tier 1: Micro/Small (`N <= 32`) | 6 (66) | **1.52x** [1.20x-1.94x] | 1.52x | 4.60x | 0.214 (0.0190) | 0.311 (0.0283) | 1.54x [0.78x-4.80x] |
| Tier 2: Medium / Target p90 (`64 <= N <= 256`) | 9 (99) | **2.97x** [1.86x-4.75x] | 2.97x | 2.96x | 9.050 (0.799) | 32.334 (2.939) | 2.60x [1.17x-16.19x] |
| Tier 3: Large Tail (`500 <= N <= 2000`) | 7 (35) | **2.81x** [1.83x-4.34x] | 2.81x | 3.64x | 229.585 (45.955) | 947.416 (189.206) | 2.48x [1.41x-6.25x] |
| Square families ($m = n$) | 16 (146) | **2.75x** [2.02x-3.74x] | 2.69x | 3.83x | 233.997 (45.904) | 969.193 (190.214) | 2.33x [0.78x-16.19x] |
| Rectangular families ($m \neq n$, wide and tall) | 6 (54) | **1.76x** [1.27x-2.45x] | 1.66x | 2.95x | 4.852 (0.869) | 10.868 (1.960) | 1.89x [1.03x-2.59x] |
| Degenerate / structured (ties, rank-1, geometric, sparse) | 7 (65) | **2.26x** [1.12x-4.54x] | 2.39x | 2.86x | 36.282 (6.536) | 64.300 (10.905) | 1.80x [0.78x-16.19x] |
| **All 22 synthetic LSAP families** | 22 (200) | **2.43x** [1.91x-3.11x] | 2.36x | 3.57x | 238.849 (46.773) | 980.061 (192.173) | 2.01x [0.78x-16.19x] |
<!-- END GENERATED:ASSIGN_TIER_SUMMARY_TABLE -->

### 7.2 Full 22-Family LSAP Pipeline Comparison

<!-- BEGIN GENERATED:ASSIGN_PIPELINE_TABLE -->
| Problem ID | Shape ($m \times n$) | Family | Paired `SciPy Solve / goblin` | GoSolve Med (ms) | SciPySolve Med (ms) | GoTotal Med (ms) | SciPyTotal Med (ms) | Go Solve Mean $\pm$ SD (ms) | SciPy Solve Mean $\pm$ SD (ms) | Trial 0 Obj | Parity |
| :--- | :---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `a1_canon_4x4` | $4 \times 4$ | `canonical` | **2.20x** | 0.0004 | 0.0009 | 0.0005 | 0.0115 | $0.0005 \pm 0.0001$ | $0.0011 \pm 0.0006$ | 275.00 | `OK` |
| `a1_unif_10x10` | $10 \times 10$ | `uniform` | **1.53x** | 0.0016 | 0.0024 | 0.0018 | 0.0103 | $0.0015 \pm 0.0004$ | $0.0023 \pm 0.0005$ | 18107.93 | `OK` |
| `a1_ties_20x20` | $20 \times 20$ | `integer_ties` | **1.62x** | 0.0035 | 0.0060 | 0.0055 | 0.0152 | $0.0036 \pm 0.0009$ | $0.0060 \pm 0.0017$ | 4.00 | `OK` |
| `a1_wide_16x32` | $16 \times 32$ | `wide` | **1.18x** | 0.0035 | 0.0040 | 0.0045 | 0.0143 | $0.0033 \pm 0.0006$ | $0.0039 \pm 0.0008$ | 5044.66 | `OK` |
| `a1_tall_32x16` | $32 \times 16$ | `tall` | **1.20x** | 0.0035 | 0.0042 | 0.0044 | 0.0146 | $0.0036 \pm 0.0007$ | $0.0043 \pm 0.0008$ | 2840.65 | `OK` |
| `a1_sparse_24x24` | $24 \times 24$ | `sparse` | **1.61x** | 0.0064 | 0.0107 | 0.0115 | 0.0324 | $0.0068 \pm 0.0025$ | $0.0106 \pm 0.0017$ | 2261.00 | `OK` |
| `a2_unif_64x64` | $64 \times 64$ | `uniform` | **2.70x** | 0.0287 | 0.0706 | 0.0349 | 0.0955 | $0.0261 \pm 0.0062$ | $0.0693 \pm 0.0113$ | 16825.55 | `OK` |
| `a2_unif_100x100` | $100 \times 100$ | `uniform` | **3.24x** | 0.0539 | 0.176 | 0.0751 | 0.226 | $0.0550 \pm 0.0110$ | $0.177 \pm 0.0255$ | 15794.03 | `OK` |
| `a2_ties_100x100` | $100 \times 100$ | `integer_ties` | **2.12x** | 0.0474 | 0.0937 | 0.0692 | 0.141 | $0.0446 \pm 0.0039$ | $0.0952 \pm 0.0144$ | 1.00 | `OK` |
| `a2_geom_100x100` | $100 \times 100$ | `geometric` | **1.57x** | 0.143 | 0.217 | 0.158 | 0.268 | $0.149 \pm 0.0454$ | $0.229 \pm 0.0422$ | 610058.93 | `OK` |
| `a2_rank1_100x100` | $100 \times 100$ | `rank1` | **12.32x** | 0.0592 | 0.672 | 0.0746 | 0.752 | $0.0555 \pm 0.0081$ | $0.678 \pm 0.0263$ | 20173201.47 | `OK` |
| `a2_wide_80x200` | $80 \times 200$ | `wide` | **1.97x** | 0.0354 | 0.0697 | 0.0618 | 0.140 | $0.0358 \pm 0.0024$ | $0.0707 \pm 0.0080$ | 3410.92 | `OK` |
| `a2_tall_200x80` | $200 \times 80$ | `tall` | **1.97x** | 0.0396 | 0.0794 | 0.0650 | 0.150 | $0.0414 \pm 0.0086$ | $0.0804 \pm 0.0082$ | 4329.48 | `OK` |
| `a2_max_128x128` | $128 \times 128$ | `maximize` | **3.40x** | 0.0819 | 0.279 | 0.112 | 0.353 | $0.0826 \pm 0.0110$ | $0.281 \pm 0.0330$ | 1233885.41 | `OK` |
| `a2_unif_256x256` | $256 \times 256$ | `uniform` | **3.82x** | 0.310 | 1.282 | 0.449 | 1.657 | $0.333 \pm 0.0626$ | $1.259 \pm 0.121$ | 14858.73 | `OK` |
| `a3_unif_500x500` | $500 \times 500$ | `uniform` | **4.14x** | 1.221 | 5.206 | 1.636 | 8.126 | $1.293 \pm 0.167$ | $5.330 \pm 0.406$ | 16720.22 | `OK` |
| `a3_ties_500x500` | $500 \times 500$ | `integer_ties` | **1.73x** | 0.871 | 1.498 | 1.445 | 4.312 | $0.870 \pm 0.0492$ | $1.504 \pm 0.0553$ | 0.00 | `OK` |
| `a3_geom_500x500` | $500 \times 500$ | `geometric` | **1.61x** | 5.405 | 8.407 | 6.017 | 9.373 | $5.816 \pm 2.228$ | $9.115 \pm 2.612$ | 1396753.69 | `OK` |
| `a3_wide_250x1000` | $250 \times 1000$ | `wide` | **2.44x** | 0.355 | 0.832 | 0.742 | 3.770 | $0.348 \pm 0.0237$ | $0.850 \pm 0.0610$ | 2515.07 | `OK` |
| `a3_tall_1000x250` | $1000 \times 250$ | `tall` | **2.23x** | 0.432 | 0.970 | 0.850 | 3.839 | $0.438 \pm 0.0333$ | $0.973 \pm 0.0368$ | 2394.37 | `OK` |
| `a3_unif_1000x1000` | $1000 \times 1000$ | `uniform` | **4.84x** | 6.138 | 28.454 | 7.634 | 37.692 | $5.929 \pm 0.553$ | $28.684 \pm 2.336$ | 16203.23 | `OK` |
| `a3_unif_2000x2000` | $2000 \times 2000$ | `uniform` | **4.62x** | 31.534 | 143.837 | 42.782 | 187.481 | $31.224 \pm 4.829$ | $143.026 \pm 10.230$ | 16450.52 | `OK` |
<!-- END GENERATED:ASSIGN_PIPELINE_TABLE -->

### 7.3 LSAP Scalar vs. `GOEXPERIMENT=simd`

In [`assign/solver.go`](../assign/solver.go), [`simd.AllAbsLE64With`](../internal/simd/kernels_amd64.go) and [`simd.ValidateAndNegate64With`](../internal/simd/assign_amd64.go) validate finite cost bounds via AVX2 checks whenever `len(cost) >= 32` (while the fused `colReduceValidateSquare` fast path skips `AllAbsLE64With` on finite square `Minimize` matrices and dispatches `ColReduceValidateRows64With` only for $n \ge 32$), [`simd.Transpose64With`](../internal/simd/assign_amd64.go) handles tall transposes with $\text{rows} \ge 8$ and $\text{cols} \ge 8$, [`simd.MinReducedSkip64With`](../internal/simd/assign_amd64.go) accelerates reduction-transfer slack scans in `preprocessSquareJV` ($n \ge 32$), [`simd.Min2ReducedRow64With`](../internal/simd/kernels_amd64.go) accelerates first/second reduced-minimum scans in `preprocessRectangularBV` and `augmentingRowReduction` at `minAVX2Min2Len = 256` (`minAVX512Min2Len = 128`), and [`simd.InitReducedRow64With`](../internal/simd/kernels_amd64.go) runs on a slice of length $\max(m, n) \ge 32$ at the start of each Dijkstra augmentation. All vector kernels clean upper `YMM` state via `StoreArray` + `ClearAVXUpperBits()` (`VZEROUPPER`) before scalar operations; exact per-family verdicts appear in the generated table below.

<!-- BEGIN GENERATED:ASSIGN_SIMD_SUMMARY -->
- **Negative controls** (`max(rows, cols) < 32` with no `>= 8x8` tall transpose and either fused square `Minimize` non-sparse path or `rows * cols < 32`, so no AVX2 kernel runs): 0 of 3 have a 95% interval excluding 1.
- **Instances where AVX2 kernels run** (`max(rows, cols) >= 32`, tall `rows > cols` with `>= 8x8`, or fallback `AllAbsLE64`/`ValidateAndNegate64` at `rows * cols >= 32`): 18 faster, 0 slower, 1 with no detectable effect, out of 19.
<!-- END GENERATED:ASSIGN_SIMD_SUMMARY -->

<!-- BEGIN GENERATED:ASSIGN_SIMD_TABLE -->
| Problem ID | Shape ($m \times n$) | `max(m, n)` | AVX2 kernels reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | :---: | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `a1_canon_4x4` | $4 \times 4$ | 4 | no (control) | identical source | 0.96x [0.91x-1.01x] | 0.0004 | 0.0005 | 11 |
| `a1_unif_10x10` | $10 \times 10$ | 10 | no (control) | identical source | 0.99x [0.96x-1.02x] | 0.0016 | 0.0016 | 11 |
| `a1_ties_20x20` | $20 \times 20$ | 20 | no (control) | identical source | 0.97x [0.92x-1.03x] | 0.0035 | 0.0035 | 11 |
| `a1_wide_16x32` | $16 \times 32$ | 32 | possible | SIMD faster | 1.11x [1.10x-1.13x] | 0.0035 | 0.0032 | 11 |
| `a1_tall_32x16` | $32 \times 16$ | 32 | possible | SIMD faster | 1.17x [1.12x-1.21x] | 0.0035 | 0.0032 | 11 |
| `a1_sparse_24x24` | $24 \times 24$ | 24 | possible | no detectable effect | 0.99x [0.95x-1.02x] | 0.0064 | 0.0062 | 11 |
| `a2_unif_64x64` | $64 \times 64$ | 64 | possible | SIMD faster | 1.24x [1.22x-1.27x] | 0.0287 | 0.0227 | 11 |
| `a2_unif_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.29x [1.25x-1.33x] | 0.0539 | 0.0416 | 11 |
| `a2_ties_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.65x [1.57x-1.73x] | 0.0474 | 0.0287 | 11 |
| `a2_geom_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.72x [1.68x-1.77x] | 0.143 | 0.0812 | 11 |
| `a2_rank1_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.20x [1.14x-1.26x] | 0.0592 | 0.0474 | 11 |
| `a2_wide_80x200` | $80 \times 200$ | 200 | possible | SIMD faster | 1.30x [1.19x-1.41x] | 0.0354 | 0.0282 | 11 |
| `a2_tall_200x80` | $200 \times 80$ | 200 | possible | SIMD faster | 1.27x [1.21x-1.34x] | 0.0396 | 0.0316 | 11 |
| `a2_max_128x128` | $128 \times 128$ | 128 | possible | SIMD faster | 1.35x [1.29x-1.42x] | 0.0819 | 0.0576 | 11 |
| `a2_unif_256x256` | $256 \times 256$ | 256 | possible | SIMD faster | 1.56x [1.52x-1.62x] | 0.310 | 0.198 | 11 |
| `a3_unif_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 1.59x [1.39x-1.81x] | 1.221 | 0.748 | 5 |
| `a3_ties_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.36x [2.24x-2.48x] | 0.871 | 0.358 | 5 |
| `a3_geom_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.55x [2.43x-2.68x] | 5.405 | 1.997 | 5 |
| `a3_wide_250x1000` | $250 \times 1000$ | 1000 | possible | SIMD faster | 1.75x [1.58x-1.94x] | 0.355 | 0.212 | 5 |
| `a3_tall_1000x250` | $1000 \times 250$ | 1000 | possible | SIMD faster | 1.55x [1.40x-1.72x] | 0.432 | 0.266 | 5 |
| `a3_unif_1000x1000` | $1000 \times 1000$ | 1000 | possible | SIMD faster | 1.56x [1.46x-1.67x] | 6.138 | 3.912 | 5 |
| `a3_unif_2000x2000` | $2000 \times 2000$ | 2000 | possible | SIMD faster | 1.46x [1.34x-1.60x] | 31.534 | 22.164 | 5 |
<!-- END GENERATED:ASSIGN_SIMD_TABLE -->

---

## 8. Production Binary Footprint and Linker Dead-Code Elimination

The `goblin-bench -binary-size` mode compiles four standalone `CGO_ENABLED=0` programs in an isolated temporary module against the live workspace across both default `go build` and `GOEXPERIMENT=simd`, saving compiled artifact sizes and `go tool nm -size` symbol counts to `bench/results/goblin_binary_size.json`. [`ValidateBinarySizeTelemetry`](../bench/docgen.go) rejects the telemetry bundle if `assign_default` links any `math/big`, `encoding/json`, `VIPR`, or `Certif` symbols, if `goblin_default` links any `encoding/json`, `VIPR`, or `Certif` symbols, or if any profile links `encoding/json`:

<!-- BEGIN GENERATED:BINARY_SIZE_TABLE -->
| Profile | Default Raw / Stripped (KiB) | `GOEXPERIMENT=simd` Raw / Stripped (KiB) | Stripped Delta vs. Default | `goblin` Text (KiB) | `math/big` Syms | `encoding/json` Syms | `VIPR` Syms | `Certif` Syms |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `assign` default (`LinearSum` + `SolveInto`) | 2822.8 / **1768.2** | 2858.1 / **1832.2** | baseline | 118.7 | `0` | `0` | `0` | `0` |
| `assign` certified (`+ assign.WithCertified(true)`) | 2942.9 / **1844.2** | 2980.7 / **1916.2** | +76.0 KiB (+4.3%) | 177.2 | `0` | `0` | `0` | `17` |
| `goblin` default (`Model.Solve`, `DefaultOptions`) | 5925.5 / **3784.2** | 5810.7 / **3804.2** | baseline | 1172.3 | `130` | `0` | `0` | `0` |
| `goblin` certified + VIPR (`+ WithCertified + WithVIPRTrace`) | 7469.5 / **4820.2** | 7316.2 / **4840.2** | +1036.0 KiB (+27.4%) | 1786.6 | `159` | `0` | `230` | `21` |
<!-- END GENERATED:BINARY_SIZE_TABLE -->

---

## 9. Pure-Go vs. In-Process C++ CBC Performance Analysis

Comparing isolated unpresolved `Root LP` timings, paired trial ratios, and solver-core checkpoints (`CP5 +Presolve`, `CP6 +Cuts`, `CP7 Full`) between `BackendGo` and in-process `BackendCBC` (`c1c171ec`) removes Python MPS formatting and OS process-spawn overhead across all 31 synthetic families and highlights four structural trade-offs on large degenerate LPs and heavy-tail branch-and-cut models:

<!-- BEGIN GENERATED:CBC_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `BackendCBC / BackendGo` Total [Clustered 95% CI] | Equal-Family `BackendCBC / BackendGo` Solve [Clustered 95% CI] | `BackendGo` Trial (Med) Sum (ms) | `BackendCBC` Trial (Med) Sum (ms) | Per-Instance `CBC / Go` Total Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Micro-models (`N <= 26`) | 10 (110) | **21.04x** [8.67x-51.08x] | **41.28x** [13.21x-128.98x] | 8.8 (0.7) | 149.1 (13.9) | 15.85x [2.19x-132.26x] |
| Tier 2: Medium MILPs (`30 <= N <= 84`) | 13 (143) | **5.59x** [4.01x-7.80x] | **6.24x** [4.25x-9.16x] | 563.2 (35.1) | 1690.8 (150.6) | 6.16x [0.48x-42.53x] |
| Tier 3: Large MILPs (`145 <= N <= 4036`) | 8 (40) | **3.59x** [1.97x-6.57x] | **3.97x** [2.09x-7.54x] | 907.3 (167.8) | 2503.3 (510.2) | 3.58x [0.39x-13.77x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **4.56x** [3.02x-6.87x] | **4.80x** [3.08x-7.47x] | 1146.6 (156.3) | 2873.9 (375.5) | 5.21x [0.48x-42.53x] |
| All 31 synthetic families | 31 (293) | **7.65x** [5.09x-11.51x] | **10.21x** [6.04x-17.28x] | 1479.4 (203.7) | 4343.2 (674.6) | 7.04x [0.39x-132.26x] |
<!-- END GENERATED:CBC_SUMMARY_TABLE -->

### 9.1 MAD Group-Item Allocation (`BackendGo` vs. `BackendCBC` and `COIN-OR CLP`)

The 11 MAD corpus families ($N = G(I + T + 3)$ variables, $M = G(2T + 3) + I$ constraints) separate solver behavior into three scaling regimes:

<!-- BEGIN GENERATED:MAD_CBC_GAP_TABLE -->
| Problem ID | $G \times I$ ($N \times M$) | Paired `Go / CBC` | Go Total Med (ms) | CBC Total Med (ms) | Root LP (`Go / CBC`) | Go Solve (ms / nodes / iters) | CBC Solve (ms / nodes / iters) | Go Root LP (ms / iters) | CBC Root LP (ms / iters) |
| :--- | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `t1_mad_g2_i4` | $2 \times 4$ ($26 \times 34$) | **0.07x** | 0.08 | 1.13 | 0.56x | 0.05 (1 / 19) | 1.10 (0 / 0) | 0.088 (28) | 0.157 (19) |
| `t1_mad_rand_g2_i4` | $2 \times 4$ ($26 \times 34$) | **0.07x** | 0.49 | 7.10 | 0.75x | 0.46 (2 / 72) | 7.06 (14 / 44) | 0.109 (30) | 0.147 (18) |
| `t2_mad_g2_i8` | $2 \times 8$ ($34 \times 38$) | **0.13x** | 0.16 | 1.24 | 0.72x | 0.13 (1 / 26) | 1.19 (0 / 0) | 0.108 (33) | 0.149 (21) |
| `t2_mad_g3_i9` | $3 \times 9$ ($54 \times 54$) | **0.14x** | 0.25 | 1.64 | 0.96x | 0.15 (1 / 40) | 1.58 (0 / 0) | 0.246 (58) | 0.256 (40) |
| `t2_mad_g4_i12` | $4 \times 12$ ($84 \times 72$) | **0.17x** | 0.38 | 1.99 | 0.84x | 0.30 (1 / 51) | 1.89 (0 / 0) | 0.353 (80) | 0.420 (63) |
| `t2_mad_rand_g2_i8` | $2 \times 8$ ($34 \times 38$) | **0.33x** | 3.07 | 10.90 | 1.45x | 3.03 (43 / 483) | 10.86 (28 / 146) | 0.227 (38) | 0.156 (24) |
| `t2_mad_rand_g3_i9` | $3 \times 9$ ($54 \times 54$) | **0.34x** | 17.42 | 76.54 | 1.06x | 17.35 (196 / 2289) | 76.47 (350 / 1352) | 0.307 (65) | 0.290 (54) |
| `t3_mad_g5_i20` | $5 \times 20$ ($145 \times 95$) | **0.11x** | 0.63 | 5.80 | 1.07x | 0.46 (1 / 75) | 5.67 (0 / 0) | 0.682 (91) | 0.637 (94) |
| `t3_mad_g6_i30` | $6 \times 30$ ($234 \times 120$) | **0.32x** | 1.12 | 3.86 | 1.59x | 0.88 (1 / 98) | 3.64 (0 / 0) | 1.674 (244) | 1.055 (149) |
| `t3_mad_g10_i100` | $10 \times 100$ ($1090 \times 250$) | **0.46x** | 9.28 | 26.60 | 0.74x | 7.61 (2 / 377) | 25.01 (0 / 0) | 2.717 (224) | 3.663 (319) |
| `t3_mad_g4_i1000` | $4 \times 1000$ ($4036 \times 1060$) | **0.23x** | 34.81 | 244.13 | 1.60x | 30.25 (1 / 2439) | 239.76 (0 / 0) | 57.648 (1900) | 36.079 (3128) |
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
| `t3_mkp_200` | $200 \times 8$ | **0.66x** | $26.58 \pm 13.81$ | $39.87 \pm 18.83$ | 23.70 (250 / 2860) | 48.47 (154 / 1145) | 111.59 (1135 / 16) | 229.07 (5000, `NodeLimit`) |
| `t2_mkp_50` | $50 \times 8$ | **0.44x** | $7.15 \pm 7.55$ | $12.19 \pm 8.96$ | 5.15 (1 / 20) | 8.49 (0 / 8) | 15.00 (2 / 4) | 5.83 (118) |
| `t2_binpack_44` | $44 \times 14$ | **0.18x** | $1.39 \pm 1.01$ | $6.61 \pm 2.12$ | 1.03 (2 / 43) | 6.09 (0 / 8) | 1.51 (5 / 6) | 9.64 (772) |
| `t3_cflp_300` | $300 \times 34$ | **0.13x** | $8.43 \pm 5.73$ | $54.75 \pm 11.47$ | 6.79 (1 / 119) | 50.05 (18 / 483) | 19.70 (54 / 34) | 9.31 (116) |
| `t3_lotsizing_504` | $504 \times 336$ | **0.71x** | $72.55 \pm 46.62$ | $91.85 \pm 56.34$ | 82.27 (2 / 1351) | 70.80 (10 / 377) | 124.57 (376 / 206) | 250.04 (2712, `TimeLimit`) |
| `t3_sched_1000` | $1000 \times 100$ | **0.16x** | $10.82 \pm 6.57$ | $61.73 \pm 4.64$ | 8.39 (31 / 917) | 59.75 (0 / 76) | 28.46 (87 / 53) | 250.08 (1700, `TimeLimit`) |
<!-- END GENERATED:NON_MAD_CBC_GAP_TABLE -->

<!-- BEGIN GENERATED:NON_MAD_CBC_NOTES -->
- **Bin-packing tail behavior on `t2_binpack_44`**: pure-Go `BackendGo` ($1.39 \pm 1.01$ ms mean, 1.05 ms median) leads in-process `BackendCBC` ($6.61 \pm 2.12$ ms mean, 6.12 ms median) with a **5.62x** `BackendCBC / BackendGo` geometric-mean speedup (`Go / CBC = 0.18x`), running slower on 0 of 11 trials (peaking at 3.68 ms vs. 11.87 ms), with `CP5 +Presolve` at 9.64 ms vs. `CP6 +Cuts` at 1.51 ms.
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
Automated formal inventory across the workspace covers `26` Lean files (`56,480` LOC: `1,391` authored `theorem` and `lemma` declarations, `6,065` kernel `TheoremInfo` entries, and `233` axiom locks), `6` Go certification files (`21,610` LOC) paired with `33` formal and certified test files (`36,532` LOC), and `50` `Fuzz*` targets (`42` default-build across `./...` plus `8` `-tags=cbc`, matching [`scripts/gcp-fuzz/targets.tsv`](../scripts/gcp-fuzz/targets.tsv)).
<!-- END GENERATED:BENCHMARKS_FORMAL_SUMMARY -->

---

## 11. Combinatorial Group-Item Allocation Benchmarks (`Model.Solve` vs. Pure Branch-and-Cut)

The isolated 13-family combinatorial MAD corpus ([`bench/mad_corpus.go`](../bench/mad_corpus.go), manifest in `testdata/mad_corpus/manifest.json`) evaluates default algebraic `Model.Solve` (automatic structural detection routed to `internal/mad`, alongside internal `StrategyDP` and `StrategyBruteForce` breakdowns when DFS states are at most `MaxDFSStates = 250,000`) against 250 ms-capped pure Branch-and-Cut solves (`Model.Solve` with `WithCombinatorialSearch(false)` and `WithMaxNodes(0)` on `BackendGo`, in-process C++ `BackendCBC`, and end-to-end Python `PuLP + CBC` subprocess execution via [`bench/python_mad_baseline.py`](../bench/python_mad_baseline.py)) across 131 randomized trials. Section 3's 31-family LP/MILP suite explicitly passes `WithCombinatorialSearch(false)` so pure Branch-and-Cut telemetry remains un-obfuscated.

- **Corpus structure**: `pmad_base_g10_i2` defines the canonical 10-group, 2-item, 6-period PMAD base instance on Trial 0 (`Objective = 24137`, `Assignment = [6, 9]`), 8 PMAD families span $G \in \{6, 10, 20\}$, $I \in \{4..12\}$, and $\lambda \in \{0.25, 1.0\}$ (`RoundWeight = 6 * lambda`), and 4 `mad_comb_rand_*` families mirror `BuildMADRandom` weights with `DesignatedItems = [I-G..I-1]` and `RoundWeight = 1.0`.
- **Parity and containment**: `CheckMADParity` requires `1e-9` objective parity across default `Model.Solve`, internal `StrategyDP`, and `StrategyBruteForce`, and `[BestBound, Incumbent]` containment plus `1e-5` `StatusOptimal` parity across the 250 ms-capped MILP baselines (`BackendGo`, in-process `BackendCBC`, and Python `PuLP + CBC`).

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Auto Trial (Med) Sum (ms) | DP Trial (Med) Sum (ms) | DFS Trial (Med) Sum (ms) | MILP Go Trial (Med) Sum (ms) [Opt] | In-Process CBC Trial (Med) Sum (ms) [Opt] | Python PuLP+CBC Trial (Med) Sum (ms) [Opt] | Equal-Family `MILP Go / Auto` [95% CI] | Equal-Family `CBC / Auto` [95% CI] | Equal-Family `Python / Auto` [95% CI] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| PMAD base (`G = 10, I = 2`) | 1 (11) | 0.372 (0.0338) | 0.103 (0.0094) | 1.012 (0.0934) | 912.1 (16.7) [8/11] | 728.0 (65.1) [11/11] | 1635.6 (183.4) [11/11] | **830.1x** | **1780.8x** | **3631.2x** |
| PMAD small & medium (`I <= 10`) | 6 (66) | 99.372 (8.983) | 97.079 (8.804) | 393.083 (35.520) [2/6] | 15657.7 (1500.5) [9/66] | 12753.4 (1169.8) [28/66] | 16048.7 (1460.4) [23/66] | **430.2x** [77.6x-2385.4x] | **310.6x** [81.9x-1177.7x] | **436.9x** [89.0x-2145.9x] |
| PMAD large (`I = 12`) | 2 (10) | 306.982 (61.571) | 305.220 (60.884) | skip (>250k) | 2501.9 (500.3) [0/10] | 2545.3 (508.1) [0/10] | 2759.2 (551.4) [0/10] | **8.7x** [0.1x-1072.1x] | **8.9x** [0.1x-944.7x] | **9.6x** [0.1x-755.2x] |
| Random-weight MAD controls (`I <= 12`) | 4 (44) | 5.087 (0.461) | 4.306 (0.388) | 297.385 (26.747) | 2216.7 (260.6) [39/44] | 3896.8 (373.2) [35/44] | 5047.8 (510.2) [34/44] | **116.2x** [19.7x-687.5x] | **574.9x** [265.4x-1245.6x] | **1118.6x** [533.8x-2344.3x] |
| **All 13 combinatorial MAD families** | 13 (131) | 411.813 (71.049) | 406.708 (70.085) | 691.480 (62.360) [7/13] | 21288.4 (2278.1) [56/131] | 19923.5 (2116.2) [74/131] | 25491.3 (2705.4) [68/131] | **166.1x** [52.8x-523.0x] | **248.5x** [84.5x-730.7x] | **381.9x** [112.2x-1299.3x] |
<!-- END GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
| Problem ID | $G \times I \times T$ | $\lambda$ | Auto Strategy | Auto Med (ms) | DP Med (ms) | DFS Med (ms) | MILP Go 250 ms | In-Process CBC 250 ms | Python PuLP+CBC 250 ms | Trial 0 Obj | Parity |
| :--- | :---: | ---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `pmad_base_g10_i2` | $10 \times 2 \times 6$ | 1.00 | `DP` | 0.0338 | 0.0094 | 0.0934 | 16.67 (8/11 opt) | 65.12 (`Optimal`) | 183.36 (`Optimal`) | 24137.0 | `OK` |
| `pmad_g6_i6_lam025` | $6 \times 6 \times 6$ | 0.25 | `DP` | 0.112 | 0.0874 | 26.649 | 250.04 (5/11 opt) | 103.90 (`Optimal`) | 179.29 (`Optimal`) | 13259.5 | `OK` |
| `pmad_g6_i10_lam10` | $6 \times 10 \times 6$ | 1.00 | `DP` | 2.834 | 2.883 | skip (>250k) | 250.09 (`TimeLimit`) | 252.26 (1/11 opt) | 274.61 (`TimeLimit`) | 14018.0 | `OK` |
| `pmad_g6_i12_lam025` | $6 \times 12 \times 6$ | 0.25 | `DP` | 19.677 | 19.295 | skip (>250k) | 250.11 (`TimeLimit`) | 251.23 (`TimeLimit`) | 265.49 (`TimeLimit`) | 9787.0 | `OK` |
| `pmad_g10_i4_lam025` | $10 \times 4 \times 6$ | 0.25 | `DP` | 0.0634 | 0.0335 | 8.871 | 250.03 (4/11 opt) | 54.18 (`Optimal`) | 150.56 (`Optimal`) | 23954.0 | `OK` |
| `pmad_g10_i8_lam10` | $10 \times 8 \times 6$ | 1.00 | `DP` | 0.769 | 0.731 | skip (>250k) | 250.09 (`TimeLimit`) | 252.84 (3/11 opt) | 284.07 (`TimeLimit`) | 21928.0 | `OK` |
| `pmad_g10_i10_lam025` | $10 \times 10 \times 6$ | 0.25 | `DP` | 4.901 | 4.808 | skip (>250k) | 250.15 (`TimeLimit`) | 252.34 (1/11 opt) | 284.64 (1/11 opt) | 22570.0 | `OK` |
| `pmad_g20_i6_lam10` | $20 \times 6 \times 6$ | 1.00 | `DP` | 0.304 | 0.261 | skip (>250k) | 250.15 (`TimeLimit`) | 254.29 (1/11 opt) | 287.23 (`TimeLimit`) | 43530.0 | `OK` |
| `pmad_g20_i12_lam10` | $20 \times 12 \times 6$ | 1.00 | `DP` | 41.894 | 41.589 | skip (>250k) | 250.21 (`TimeLimit`) | 256.84 (`TimeLimit`) | 285.93 (`TimeLimit`) | 38256.0 | `OK` |
| `mad_comb_rand_g2_i4` | $2 \times 4 \times 6$ | 0.00 | `BruteForce` | 0.0170 | 0.0042 | 0.0023 | 0.52 (`Optimal`) | 10.58 (`Optimal`) | 34.81 (`Optimal`) | 4601.0 | `OK` |
| `mad_comb_rand_g2_i8` | $2 \times 8 \times 6$ | 0.00 | `BruteForce` | 0.0391 | 0.0318 | 0.0189 | 3.10 (`Optimal`) | 12.47 (`Optimal`) | 45.93 (`Optimal`) | 5975.0 | `OK` |
| `mad_comb_rand_g3_i9` | $3 \times 9 \times 6$ | 0.00 | `DP` | 0.0666 | 0.0444 | 0.253 | 17.48 (`Optimal`) | 99.18 (`Optimal`) | 165.95 (`Optimal`) | 7720.0 | `OK` |
| `mad_comb_rand_g4_i12` | $4 \times 12 \times 6$ | 0.00 | `DP` | 0.338 | 0.308 | 26.472 | 239.51 (6/11 opt) | 250.98 (2/11 opt) | 263.52 (1/11 opt) | 7905.0 | `OK` |
<!-- END GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
