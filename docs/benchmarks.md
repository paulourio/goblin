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
- **Unified telemetry source**: fingerprint `5dfbbb28b591caeb` (working tree on top of commit `4b5242e4e34146fccd8fb55dcfb892855b7a8ef4`), Go toolchains default `go1.27.3-X:nodwarf5` and SIMD `go1.27.3-X:simd`, Linux kernel `6.18.64-gentoo-r1-x86_64`; the documentation gate rejects any telemetry file whose commit, fingerprint, toolchain SIMD mode, or kernel differs.
- **CPU affinity**: goblin `4`; Python + CBC `4`; Python + SciPy `4`.
- **Python MILP reference**: PuLP `4.2.0`, `CBC devel (git:c1c171ec)` (`cbc`, SHA-256 `0be2af228dd0056d`, `ratioGap=1e-6`, `allowableGap=1e-6`).
- **Python LSAP reference**: SciPy `1.18.1` (`scipy.optimize.linear_sum_assignment`, C++ `rectangular_lsap`), NumPy `2.5.4`.
- **CBC subprocess spawn floor**: 8.20 ms median on a 1-variable MILP and 7.64 ms median on a 1-variable LP (measured separately for provenance; summary tables report unadjusted wall times and paired ratios without floor subtraction).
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
| Tier 1: Canonical micro-models (`N <= 26`, spawn-dominated) | 10 (110) | **434.48x** [189.37x-996.82x] | 434.48x | 0.05x | 9.1 (0.8) | 157.5 (14.9) | 1240.2 (116.0) | 647.53x [41.97x-3093.28x] |
| Tier 2: Target p90 MILPs (`30 <= N <= 84`) | 13 (143) | **20.26x** [12.18x-33.70x] | 20.26x | 0.18x | 563.1 (36.7) | 1789.6 (159.6) | 4662.1 (453.6) | 25.17x [1.35x-186.56x] |
| Tier 3: Large tail MILPs (`145 <= N <= 4036`) | 8 (40) | **9.66x** [4.52x-20.65x] | 9.66x | 0.27x | 935.3 (173.0) | 2663.8 (540.6) | 6556.4 (1131.0) | 9.54x [1.05x-58.04x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **12.71x** [7.43x-21.74x] | 14.11x | 0.22x | 1159.4 (159.9) | 3041.6 (396.3) | 7224.7 (1050.9) | 13.58x [1.35x-186.56x] |
| Tier 3 non-MAD MILPs | 4 (20) | **7.22x** [1.26x-41.45x] | 7.22x | 0.30x | 605.8 (124.0) | 1312.7 (241.7) | 2959.8 (632.9) | 5.07x [1.38x-58.04x] |
| Planted-gap MAD family (zero root LP gap by design) | 8 (64) | **27.59x** [11.92x-63.89x] | 36.65x | 0.17x | 339.9 (49.9) | 1424.6 (305.1) | 4115.2 (544.7) | 38.36x [1.05x-169.76x] |
| Random-weight MAD (negative controls) | 3 (33) | **16.52x** [0.78x-350.37x] | 16.52x | 0.19x | 329.5 (21.5) | 998.2 (100.4) | 2382.8 (265.7) | 15.81x [1.35x-115.35x] |
| All non-planted families (Tiers 1-3) | 23 (229) | **53.33x** [21.67x-131.24x] | 65.77x | 0.12x | 1167.6 (160.6) | 3186.3 (410.0) | 8343.6 (1155.9) | 45.24x [1.35x-3093.28x] |
| All 31 synthetic corpus families | 31 (293) | **44.99x** [22.65x-89.37x] | 57.88x | 0.13x | 1507.5 (210.5) | 4610.8 (715.1) | 12458.8 (1700.6) | 42.56x [1.05x-3093.28x] |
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
| `t1_mad_g2_i4` | $2 \times 4$ | 26 | 34 | **130.4x** [68.8x-169.8x] | 0.08 | 10.98 | 0.05 | 10.73 | 0.029 | 0.246 | 2400.0 | `OK` |
| `t1_mad_rand_g2_i4` | $2 \times 4$ | 26 | 34 | **67.5x** [42.0x-115.3x] | 0.51 | 36.09 | 0.48 | 35.85 | 0.028 | 0.249 | 4601.0 | `OK` |
| `t2_mad_g2_i8` | $2 \times 8$ | 34 | 38 | **60.9x** [56.8x-68.1x] | 0.17 | 10.68 | 0.13 | 10.35 | 0.038 | 0.316 | 2400.0 | `OK` |
| `t2_mad_g3_i9` | $3 \times 9$ | 54 | 54 | **43.7x** [17.6x-65.2x] | 0.25 | 11.72 | 0.17 | 11.27 | 0.077 | 0.451 | 4800.0 | `OK` |
| `t2_mad_g4_i12` | $4 \times 12$ | 84 | 72 | **34.5x** [31.7x-38.5x] | 0.39 | 13.24 | 0.31 | 12.59 | 0.081 | 0.660 | 8000.0 | `OK` |
| `t2_mad_rand_g2_i8` | $2 \times 8$ | 34 | 38 | **9.6x** [3.6x-26.3x] | 3.12 | 50.65 | 3.08 | 50.33 | 0.050 | 0.324 | 5975.0 | `OK` |
| `t2_mad_rand_g3_i9` | $3 \times 9$ | 54 | 54 | **6.9x** [1.4x-29.2x] | 17.91 | 178.97 | 17.78 | 178.43 | 0.067 | 0.467 | 7720.0 | `OK` |
| `t3_mad_g5_i20` | $5 \times 20$ | 145 | 95 | **29.5x** [20.3x-38.2x] | 0.62 | 19.47 | 0.46 | 18.30 | 0.134 | 1.077 | 12000.0 | `OK` |
| `t3_mad_g6_i30` | $6 \times 30$ | 234 | 120 | **16.5x** [9.8x-24.1x] | 1.08 | 20.68 | 0.86 | 18.84 | 0.381 | 1.831 | 16800.0 | `OK` |
| `t3_mad_g10_i100` | $10 \times 100$ | 1090 | 250 | **5.7x** [1.1x-14.1x] | 9.20 | 65.36 | 8.04 | 56.57 | 1.270 | 8.816 | 88000.0 | `OK` |
| `t3_mad_g4_i1000` | $4 \times 1000$ | 4036 | 1060 | **10.1x** [4.4x-23.9x] | 38.08 | 392.52 | 31.78 | 353.39 | 4.770 | 37.780 | 208000.0 | `OK` |
<!-- END GENERATED:MAD_PIPELINE_TABLE -->

### MAD Cross-Instance Latency Dispersion Across Randomized Instances (`Mean ± SD [95% CI]`)

<!-- BEGIN GENERATED:MAD_STATS_TABLE -->
| Problem ID | $G \times I$ | Trials | `goblin (Go)` Scalar Total (Mean $\pm$ SD [95% CI], ms) | Python `PuLP + CBC` Total (Mean $\pm$ SD [95% CI], ms) | `goblin (Go)` SIMD Total (Mean $\pm$ SD [95% CI], ms) |
| :--- | :---: | ---: | ---: | ---: | ---: |
| `t1_mad_g2_i4` | $2 \times 4$ | 11 | $0.09 \pm 0.03$ ($\pm 0.02$) | $11.03 \pm 0.31$ ($\pm 0.21$) | $0.09 \pm 0.03$ ($\pm 0.02$) |
| `t1_mad_rand_g2_i4` | $2 \times 4$ | 11 | $0.53 \pm 0.25$ ($\pm 0.17$) | $32.93 \pm 9.83$ ($\pm 6.60$) | $0.52 \pm 0.24$ ($\pm 0.16$) |
| `t2_mad_g2_i8` | $2 \times 8$ | 11 | $0.18 \pm 0.01$ ($\pm 0.01$) | $10.68 \pm 0.61$ ($\pm 0.41$) | $0.20 \pm 0.03$ ($\pm 0.02$) |
| `t2_mad_g3_i9` | $3 \times 9$ | 11 | $0.29 \pm 0.14$ ($\pm 0.09$) | $11.79 \pm 0.24$ ($\pm 0.16$) | $0.20 \pm 0.04$ ($\pm 0.02$) |
| `t2_mad_g4_i12` | $4 \times 12$ | 11 | $0.40 \pm 0.01$ ($\pm 0.01$) | $13.64 \pm 0.77$ ($\pm 0.52$) | $0.47 \pm 0.07$ ($\pm 0.04$) |
| `t2_mad_rand_g2_i8` | $2 \times 8$ | 11 | $4.51 \pm 3.44$ ($\pm 2.31$) | $38.00 \pm 17.86$ ($\pm 12.00$) | $4.63 \pm 3.61$ ($\pm 2.43$) |
| `t2_mad_rand_g3_i9` | $3 \times 9$ | 11 | $24.92 \pm 25.50$ ($\pm 17.13$) | $145.69 \pm 66.53$ ($\pm 44.69$) | $25.13 \pm 25.74$ ($\pm 17.29$) |
| `t3_mad_g5_i20` | $5 \times 20$ | 5 | $0.68 \pm 0.16$ ($\pm 0.20$) | $19.81 \pm 2.36$ ($\pm 2.93$) | $0.61 \pm 0.01$ ($\pm 0.02$) |
| `t3_mad_g6_i30` | $6 \times 30$ | 5 | $1.31 \pm 0.47$ ($\pm 0.58$) | $20.61 \pm 0.30$ ($\pm 0.37$) | $1.17 \pm 0.39$ ($\pm 0.48$) |
| `t3_mad_g10_i100` | $10 \times 100$ | 5 | $18.77 \pm 24.01$ ($\pm 29.81$) | $67.46 \pm 3.42$ ($\pm 4.24$) | $19.27 \pm 23.59$ ($\pm 29.29$) |
| `t3_mad_g4_i1000` | $4 \times 1000$ | 5 | $45.14 \pm 15.96$ ($\pm 19.81$) | $611.45 \pm 641.08$ ($\pm 795.88$) | $42.22 \pm 15.55$ ($\pm 19.30$) |
<!-- END GENERATED:MAD_STATS_TABLE -->

### MAD Solver-Core Checkpoint Progression

Checkpoints `CP4 Base` (branch-and-bound without presolve, cuts, or heuristics), `CP5 +Presolve`, and `CP6 +Cuts` run under a 250 ms time limit and a 5,000-node cap; checkpoints that stop at a limit show the limit status.

<!-- BEGIN GENERATED:MAD_CHECKPOINT_TABLE -->
| Problem ID | CP7 Full (ms / nodes / cuts) | CP6 +Cuts (ms / nodes / cuts) | CP5 +Presolve (ms / nodes) | CP4 Base (ms / nodes) | Root LP (ms) | Trial 0 Obj | Root LP Obj |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `t1_mad_g2_i4` | **0.05** (1 / 0) | 0.04 (1 / 0) | 0.05 (1) | 0.57 (4) | 0.093 | 2400.00 | 2400.00 |
| `t1_mad_rand_g2_i4` | **0.48** (2 / 0) | 0.61 (12 / 0) | 0.57 (12) | 0.83 (109) | 0.110 | 4601.00 | 4257.00 |
| `t2_mad_g2_i8` | **0.13** (1 / 0) | 0.94 (8 / 0) | 0.83 (8) | 0.82 (9) | 0.111 | 2400.00 | 2400.00 |
| `t2_mad_g3_i9` | **0.17** (1 / 0) | 0.17 (2 / 0) | 0.16 (2) | 3.00 (13) | 0.270 | 4800.00 | 4800.00 |
| `t2_mad_g4_i12` | **0.31** (1 / 0) | 4.44 (22 / 0) | 3.31 (22) | 5.55 (23) | 0.366 | 8000.00 | 8000.00 |
| `t2_mad_rand_g2_i8` | **3.08** (43 / 0) | 3.24 (112 / 0) | 3.17 (112) | 3.89 (45) | 0.167 | 5975.00 | 5894.00 |
| `t2_mad_rand_g3_i9` | **17.78** (196 / 0) | 34.37 (188 / 0) | 34.26 (188) | 87.95 (682) | 0.310 | 7720.00 | 6060.00 |
| `t3_mad_g5_i20` | **0.46** (1 / 0) | 3.37 (17 / 0) | 3.01 (17) | 0.54 (1) | 0.688 | 12000.00 | 12000.00 |
| `t3_mad_g6_i30` | **0.86** (1 / 0) | 10.12 (58 / 0) | 8.76 (58) | 14.87 (74) | 1.692 | 16800.00 | 16800.00 |
| `t3_mad_g10_i100` | **8.04** (2 / 0) | 22.91 (25 / 0) | 20.50 (25) | 250.36 (153, `TimeLimit`) | 2.756 | 88000.00 | 88000.00 |
| `t3_mad_g4_i1000` | **31.78** (1 / 0) | 34.23 (2 / 0) | 32.04 (2) | 250.36 (9, `TimeLimit`) | 59.083 | 208000.00 | 208000.00 |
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
| `t1_std_lp` | 3 | 3 | **731.4x** [388.6x-997.5x] | 0.01 | 8.04 | 0.00 | 7.97 | 0.006 | 0.078 | `OK` |
| `t1_std_lp_max` | 3 | 3 | **743.1x** [504.2x-1113.3x] | 0.01 | 7.70 | 0.00 | 7.60 | 0.005 | 0.074 | `OK` |
| `t1_std_mip` | 3 | 3 | **742.9x** [567.1x-1060.7x] | 0.01 | 9.09 | 0.01 | 9.01 | 0.006 | 0.076 | `OK` |
| `t1_mip_float_obj` | 3 | 3 | **1102.2x** [912.5x-1238.4x] | 0.01 | 8.88 | 0.00 | 8.81 | 0.003 | 0.076 | `OK` |
| `t1_whiskas` | 6 | 5 | **645.8x** [490.5x-763.1x] | 0.01 | 7.80 | 0.01 | 7.70 | 0.006 | 0.101 | `OK` |
| `t1_furniture` | 2 | 3 | **320.6x** [87.2x-1254.9x] | 0.02 | 9.12 | 0.02 | 9.05 | 0.004 | 0.069 | `OK` |
| `t1_knapsack_12` | 12 | 3 | **109.3x** [54.1x-320.7x] | 0.11 | 10.58 | 0.11 | 10.47 | 0.009 | 0.108 | `OK` |
| `t1_infeasible_mip` | 2 | 1 | **2705.7x** [2220.3x-3093.3x] | 0.00 | 7.74 | 0.00 | 7.68 | 0.003 | 0.066 | `OK` |
| `t1_mad_g2_i4` | 26 | 34 | **130.4x** [68.8x-169.8x] | 0.08 | 10.98 | 0.05 | 10.73 | 0.029 | 0.246 | `OK` |
| `t1_mad_rand_g2_i4` | 26 | 34 | **67.5x** [42.0x-115.3x] | 0.51 | 36.09 | 0.48 | 35.85 | 0.028 | 0.249 | `OK` |
| `t2_mkp_30` | 30 | 6 | **10.2x** [5.1x-15.4x] | 2.46 | 29.83 | 2.44 | 29.65 | 0.024 | 0.187 | `OK` |
| `t2_mkp_50` | 50 | 8 | **5.2x** [2.6x-30.6x] | 5.42 | 18.71 | 5.38 | 18.42 | 0.034 | 0.277 | `OK` |
| `t2_cflp_36` | 36 | 11 | **59.9x** [25.2x-186.6x] | 0.18 | 11.01 | 0.16 | 10.81 | 0.021 | 0.198 | `OK` |
| `t2_cflp_49` | 49 | 13 | **33.6x** [19.2x-95.9x] | 0.42 | 11.81 | 0.38 | 11.58 | 0.032 | 0.230 | `OK` |
| `t2_gap_45` | 45 | 13 | **19.8x** [4.6x-66.3x] | 0.91 | 15.83 | 0.89 | 15.61 | 0.030 | 0.222 | `OK` |
| `t2_lotsizing_48` | 48 | 32 | **12.1x** [5.3x-28.9x] | 4.09 | 73.04 | 4.04 | 72.79 | 0.038 | 0.257 | `OK` |
| `t2_binpack_44` | 44 | 14 | **14.2x** [5.7x-27.8x] | 1.05 | 15.21 | 1.03 | 15.00 | 0.024 | 0.215 | `OK` |
| `t2_setcover_50` | 50 | 20 | **43.3x** [6.7x-114.5x] | 0.31 | 12.88 | 0.24 | 12.53 | 0.046 | 0.336 | `OK` |
| `t2_mad_g2_i8` | 34 | 38 | **60.9x** [56.8x-68.1x] | 0.17 | 10.68 | 0.13 | 10.35 | 0.038 | 0.316 | `OK` |
| `t2_mad_g3_i9` | 54 | 54 | **43.7x** [17.6x-65.2x] | 0.25 | 11.72 | 0.17 | 11.27 | 0.077 | 0.451 | `OK` |
| `t2_mad_g4_i12` | 84 | 72 | **34.5x** [31.7x-38.5x] | 0.39 | 13.24 | 0.31 | 12.59 | 0.081 | 0.660 | `OK` |
| `t2_mad_rand_g2_i8` | 34 | 38 | **9.6x** [3.6x-26.3x] | 3.12 | 50.65 | 3.08 | 50.33 | 0.050 | 0.324 | `OK` |
| `t2_mad_rand_g3_i9` | 54 | 54 | **6.9x** [1.4x-29.2x] | 17.91 | 178.97 | 17.78 | 178.43 | 0.067 | 0.467 | `OK` |
| `t3_mkp_200` | 200 | 8 | **4.2x** [3.3x-5.3x] | 24.11 | 121.84 | 24.03 | 121.19 | 0.087 | 0.644 | `OK` |
| `t3_cflp_300` | 300 | 34 | **30.8x** [7.7x-58.0x] | 6.52 | 263.83 | 6.40 | 262.90 | 0.119 | 0.949 | `OK` |
| `t3_lotsizing_504` | 504 | 336 | **2.4x** [1.4x-4.3x] | 84.97 | 163.33 | 84.72 | 161.39 | 0.277 | 1.962 | `OK` |
| `t3_sched_1000` | 1000 | 100 | **8.6x** [3.9x-14.5x] | 8.43 | 83.95 | 8.06 | 81.02 | 0.353 | 2.901 | `OK` |
| `t3_mad_g5_i20` | 145 | 95 | **29.5x** [20.3x-38.2x] | 0.62 | 19.47 | 0.46 | 18.30 | 0.134 | 1.077 | `OK` |
| `t3_mad_g6_i30` | 234 | 120 | **16.5x** [9.8x-24.1x] | 1.08 | 20.68 | 0.86 | 18.84 | 0.381 | 1.831 | `OK` |
| `t3_mad_g10_i100` | 1090 | 250 | **5.7x** [1.1x-14.1x] | 9.20 | 65.36 | 8.04 | 56.57 | 1.270 | 8.816 | `OK` |
| `t3_mad_g4_i1000` | 4036 | 1060 | **10.1x** [4.4x-23.9x] | 38.08 | 392.52 | 31.78 | 353.39 | 4.770 | 37.780 | `OK` |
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
- **Instances where AVX2 can run**: 3 faster, 8 slower, 12 with no detectable effect, out of 23.
<!-- END GENERATED:SIMD_SUMMARY -->

<!-- BEGIN GENERATED:SIMD_EFFECT_TABLE -->
| Problem ID | `n + m` | AVX2 `Dot64`/`Axpy64` reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `t1_std_lp` | 6 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.97x [0.95x-1.00x] | 0.004 | 0.004 | 11 |
| `t1_std_lp_max` | 6 | no (control) | identical source | 1.02x [0.97x-1.08x] | 0.004 | 0.004 | 11 |
| `t1_std_mip` | 6 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.20x [1.09x-1.32x] | 0.006 | 0.005 | 11 |
| `t1_mip_float_obj` | 6 | no (control) | identical source | 1.00x [0.98x-1.03x] | 0.004 | 0.004 | 11 |
| `t1_whiskas` | 11 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.96x [0.94x-0.99x] | 0.006 | 0.006 | 11 |
| `t1_furniture` | 5 | no (control) | identical source | 0.97x [0.92x-1.03x] | 0.016 | 0.017 | 11 |
| `t1_knapsack_12` | 15 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.98x [0.96x-0.99x] | 0.106 | 0.108 | 11 |
| `t1_infeasible_mip` | 3 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.05x [1.01x-1.10x] | 0.000 | 0.000 | 11 |
| `t1_mad_g2_i4` | 60 | possible | SIMD slower | 0.91x [0.84x-0.98x] | 0.047 | 0.052 | 11 |
| `t1_mad_rand_g2_i4` | 60 | possible | no detectable effect | 1.00x [0.99x-1.02x] | 0.479 | 0.478 | 11 |
| `t2_mkp_30` | 36 | possible | SIMD slower | 0.98x [0.96x-0.99x] | 2.444 | 2.524 | 11 |
| `t2_mkp_50` | 58 | possible | no detectable effect | 1.00x [1.00x-1.01x] | 5.383 | 5.415 | 11 |
| `t2_cflp_36` | 47 | possible | no detectable effect | 0.98x [0.96x-1.01x] | 0.160 | 0.167 | 11 |
| `t2_cflp_49` | 62 | possible | no detectable effect | 1.01x [0.96x-1.06x] | 0.376 | 0.373 | 11 |
| `t2_gap_45` | 58 | possible | SIMD slower | 0.97x [0.94x-1.00x] | 0.886 | 0.903 | 11 |
| `t2_lotsizing_48` | 80 | possible | SIMD slower | 0.97x [0.94x-0.99x] | 4.036 | 4.171 | 11 |
| `t2_binpack_44` | 58 | possible | SIMD slower | 0.97x [0.96x-0.99x] | 1.026 | 1.107 | 11 |
| `t2_setcover_50` | 70 | possible | no detectable effect | 1.05x [0.91x-1.21x] | 0.241 | 0.162 | 11 |
| `t2_mad_g2_i8` | 72 | possible | SIMD slower | 0.89x [0.80x-1.00x] | 0.134 | 0.147 | 11 |
| `t2_mad_g3_i9` | 108 | possible | no detectable effect | 1.32x [0.98x-1.79x] | 0.171 | 0.131 | 11 |
| `t2_mad_g4_i12` | 156 | possible | SIMD slower | 0.92x [0.87x-0.97x] | 0.314 | 0.344 | 11 |
| `t2_mad_rand_g2_i8` | 72 | possible | no detectable effect | 0.98x [0.94x-1.02x] | 3.080 | 3.327 | 11 |
| `t2_mad_rand_g3_i9` | 108 | possible | SIMD slower | 0.99x [0.99x-1.00x] | 17.784 | 18.050 | 11 |
| `t3_mkp_200` | 208 | possible | SIMD faster | 1.05x [1.03x-1.06x] | 24.027 | 23.077 | 5 |
| `t3_cflp_300` | 334 | possible | no detectable effect | 1.02x [0.85x-1.22x] | 6.405 | 6.951 | 5 |
| `t3_lotsizing_504` | 840 | possible | SIMD faster | 1.02x [1.00x-1.04x] | 84.724 | 84.480 | 5 |
| `t3_sched_1000` | 1100 | possible | no detectable effect | 1.02x [0.88x-1.18x] | 8.056 | 9.125 | 5 |
| `t3_mad_g5_i20` | 240 | possible | no detectable effect | 1.01x [0.98x-1.04x] | 0.459 | 0.466 | 5 |
| `t3_mad_g6_i30` | 354 | possible | no detectable effect | 1.03x [0.94x-1.12x] | 0.864 | 0.889 | 5 |
| `t3_mad_g10_i100` | 1340 | possible | no detectable effect | 0.95x [0.85x-1.05x] | 8.036 | 8.472 | 5 |
| `t3_mad_g4_i1000` | 5096 | possible | SIMD faster | 1.07x [1.03x-1.11x] | 31.784 | 28.790 | 5 |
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
| `t1_whiskas` | **0.01** (1 / 0) | 0.00 (1 / 0) | 0.01 (1) | 0.01 (1) | 0.004 | 0.52 | 0.52 |
| `t1_furniture` | **0.02** (1 / 0) | 0.01 (1 / 0) | 0.01 (1) | 0.01 (1) | 0.003 | 1075.00 | 1075.00 |
| `t1_knapsack_12` | **0.11** (1 / 8) | 0.12 (2 / 8) | 0.17 (18) | 0.26 (35) | 0.009 | 513.24 | 578.65 |
| `t1_infeasible_mip` | **0.00** (0 / 0) | 0.00 (0 / 0) | 0.00 (0) | 0.00 (0) | 0.001 | 0.00 | 1.50 |
| `t1_mad_g2_i4` | **0.05** (1 / 0) | 0.04 (1 / 0) | 0.05 (1) | 0.57 (4) | 0.093 | 2400.00 | 2400.00 |
| `t1_mad_rand_g2_i4` | **0.48** (2 / 0) | 0.61 (12 / 0) | 0.57 (12) | 0.83 (109) | 0.110 | 4601.00 | 4257.00 |
| `t2_mkp_30` | **2.44** (5 / 9) | 3.43 (40 / 9) | 1.23 (51) | 1.14 (61) | 0.030 | 1917.24 | 1966.92 |
| `t2_mkp_50` | **5.38** (1 / 4) | 15.62 (2 / 4) | 6.03 (118) | 5.58 (111) | 0.047 | 2620.01 | 2648.37 |
| `t2_cflp_36` | **0.16** (1 / 2) | 0.25 (3 / 2) | 0.19 (7) | 0.19 (7) | 0.028 | 801.17 | 781.97 |
| `t2_cflp_49` | **0.38** (1 / 10) | 0.68 (4 / 10) | 0.35 (9) | 0.33 (9) | 0.039 | 909.02 | 827.30 |
| `t2_gap_45` | **0.89** (1 / 9) | 0.44 (1 / 9) | 1.88 (41) | 2.20 (60) | 0.031 | 195.18 | 178.04 |
| `t2_lotsizing_48` | **4.04** (2 / 37) | 7.47 (25 / 37) | 3.59 (162) | 3.84 (199) | 0.066 | 2245.81 | 2052.34 |
| `t2_binpack_44` | **1.03** (2 / 6) | 1.56 (5 / 6) | 9.27 (772) | 30.99 (1941) | 0.029 | 30.32 | 29.30 |
| `t2_setcover_50` | **0.24** (1 / 6) | 0.44 (2 / 6) | 0.76 (6) | 0.73 (6) | 0.035 | 58.10 | 56.84 |
| `t2_mad_g2_i8` | **0.13** (1 / 0) | 0.94 (8 / 0) | 0.83 (8) | 0.82 (9) | 0.111 | 2400.00 | 2400.00 |
| `t2_mad_g3_i9` | **0.17** (1 / 0) | 0.17 (2 / 0) | 0.16 (2) | 3.00 (13) | 0.270 | 4800.00 | 4800.00 |
| `t2_mad_g4_i12` | **0.31** (1 / 0) | 4.44 (22 / 0) | 3.31 (22) | 5.55 (23) | 0.366 | 8000.00 | 8000.00 |
| `t2_mad_rand_g2_i8` | **3.08** (43 / 0) | 3.24 (112 / 0) | 3.17 (112) | 3.89 (45) | 0.167 | 5975.00 | 5894.00 |
| `t2_mad_rand_g3_i9` | **17.78** (196 / 0) | 34.37 (188 / 0) | 34.26 (188) | 87.95 (682) | 0.310 | 7720.00 | 6060.00 |
| `t3_mkp_200` | **24.03** (250 / 14) | 115.14 (1135 / 16) | 237.29 (5000, `NodeLimit`) | 219.17 (5000, `NodeLimit`) | 0.136 | 12906.80 | 12955.46 |
| `t3_cflp_300` | **6.40** (1 / 28) | 20.34 (54 / 34) | 9.66 (116) | 9.80 (118) | 0.197 | 2187.30 | 2081.53 |
| `t3_lotsizing_504` | **84.72** (2 / 206) | 125.78 (376 / 206) | 250.08 (2688, `TimeLimit`) | 250.01 (2809, `TimeLimit`) | 0.763 | 13120.44 | 10518.99 |
| `t3_sched_1000` | **8.06** (31 / 55) | 29.29 (87 / 53) | 250.07 (1637, `TimeLimit`) | 250.06 (1642, `TimeLimit`) | 0.236 | 46818.28 | 46971.09 |
| `t3_mad_g5_i20` | **0.46** (1 / 0) | 3.37 (17 / 0) | 3.01 (17) | 0.54 (1) | 0.688 | 12000.00 | 12000.00 |
| `t3_mad_g6_i30` | **0.86** (1 / 0) | 10.12 (58 / 0) | 8.76 (58) | 14.87 (74) | 1.692 | 16800.00 | 16800.00 |
| `t3_mad_g10_i100` | **8.04** (2 / 0) | 22.91 (25 / 0) | 20.50 (25) | 250.36 (153, `TimeLimit`) | 2.756 | 88000.00 | 88000.00 |
| `t3_mad_g4_i1000` | **31.78** (1 / 0) | 34.23 (2 / 0) | 32.04 (2) | 250.36 (9, `TimeLimit`) | 59.083 | 208000.00 | 208000.00 |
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
| Tier 1: Micro/Small (`N <= 32`) | 6 (66) | **1.52x** [1.22x-1.90x] | 1.52x | 4.72x | 0.219 (0.0198) | 0.328 (0.0296) | 1.50x [1.03x-2.81x] |
| Tier 2: Medium / Target p90 (`64 <= N <= 256`) | 9 (99) | **2.99x** [1.89x-4.74x] | 2.99x | 2.97x | 9.863 (0.862) | 34.378 (3.131) | 2.56x [1.22x-15.97x] |
| Tier 3: Large Tail (`500 <= N <= 2000`) | 7 (35) | **2.79x** [1.81x-4.30x] | 2.79x | 3.74x | 257.163 (52.203) | 1031.470 (205.832) | 2.54x [1.44x-5.99x] |
| Square families ($m = n$) | 16 (146) | **2.73x** [2.00x-3.71x] | 2.68x | 3.86x | 262.249 (52.188) | 1054.718 (206.935) | 2.24x [1.05x-15.97x] |
| Rectangular families ($m \neq n$, wide and tall) | 6 (54) | **1.80x** [1.30x-2.50x] | 1.69x | 3.08x | 4.997 (0.898) | 11.458 (2.058) | 1.92x [1.03x-2.56x] |
| Degenerate / structured (ties, rank-1, geometric, sparse) | 7 (65) | **2.28x** [1.14x-4.58x] | 2.43x | 2.90x | 37.954 (6.739) | 67.778 (11.420) | 1.82x [1.05x-15.97x] |
| **All 22 synthetic LSAP families** | 22 (200) | **2.43x** [1.91x-3.10x] | 2.37x | 3.63x | 267.246 (53.085) | 1066.176 (208.993) | 2.12x [1.03x-15.97x] |
<!-- END GENERATED:ASSIGN_TIER_SUMMARY_TABLE -->

### 7.2 Full 22-Family LSAP Pipeline Comparison

<!-- BEGIN GENERATED:ASSIGN_PIPELINE_TABLE -->
| Problem ID | Shape ($m \times n$) | Family | Paired `SciPy Solve / goblin` | GoSolve Med (ms) | SciPySolve Med (ms) | GoTotal Med (ms) | SciPyTotal Med (ms) | Go Solve Mean $\pm$ SD (ms) | SciPy Solve Mean $\pm$ SD (ms) | Trial 0 Obj | Parity |
| :--- | :---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `a1_canon_4x4` | $4 \times 4$ | `canonical` | **2.07x** | 0.0004 | 0.0010 | 0.0005 | 0.0128 | $0.0005 \pm 0.0001$ | $0.0010 \pm 0.0002$ | 275.00 | `OK` |
| `a1_unif_10x10` | $10 \times 10$ | `uniform` | **1.43x** | 0.0018 | 0.0025 | 0.0020 | 0.0107 | $0.0017 \pm 0.0004$ | $0.0025 \pm 0.0005$ | 18107.93 | `OK` |
| `a1_ties_20x20` | $20 \times 20$ | `integer_ties` | **1.65x** | 0.0038 | 0.0063 | 0.0058 | 0.0157 | $0.0038 \pm 0.0009$ | $0.0063 \pm 0.0017$ | 4.00 | `OK` |
| `a1_wide_16x32` | $16 \times 32$ | `wide` | **1.19x** | 0.0036 | 0.0041 | 0.0052 | 0.0151 | $0.0035 \pm 0.0007$ | $0.0042 \pm 0.0009$ | 5044.66 | `OK` |
| `a1_tall_32x16` | $32 \times 16$ | `tall` | **1.25x** | 0.0038 | 0.0046 | 0.0051 | 0.0158 | $0.0038 \pm 0.0008$ | $0.0047 \pm 0.0009$ | 2840.65 | `OK` |
| `a1_sparse_24x24` | $24 \times 24$ | `sparse` | **1.71x** | 0.0063 | 0.0112 | 0.0105 | 0.0336 | $0.0067 \pm 0.0018$ | $0.0113 \pm 0.0022$ | 2261.00 | `OK` |
| `a2_unif_64x64` | $64 \times 64$ | `uniform` | **2.68x** | 0.0293 | 0.0744 | 0.0360 | 0.103 | $0.0276 \pm 0.0070$ | $0.0723 \pm 0.0102$ | 16825.55 | `OK` |
| `a2_unif_100x100` | $100 \times 100$ | `uniform` | **3.29x** | 0.0550 | 0.194 | 0.0775 | 0.248 | $0.0573 \pm 0.0113$ | $0.188 \pm 0.0288$ | 15794.03 | `OK` |
| `a2_ties_100x100` | $100 \times 100$ | `integer_ties` | **2.12x** | 0.0495 | 0.0981 | 0.0733 | 0.160 | $0.0475 \pm 0.0038$ | $0.101 \pm 0.0142$ | 1.00 | `OK` |
| `a2_geom_100x100` | $100 \times 100$ | `geometric` | **1.67x** | 0.146 | 0.231 | 0.166 | 0.285 | $0.153 \pm 0.0473$ | $0.250 \pm 0.0447$ | 610058.93 | `OK` |
| `a2_rank1_100x100` | $100 \times 100$ | `rank1` | **12.38x** | 0.0616 | 0.709 | 0.0791 | 0.790 | $0.0586 \pm 0.0095$ | $0.717 \pm 0.0202$ | 20173201.47 | `OK` |
| `a2_wide_80x200` | $80 \times 200$ | `wide` | **2.05x** | 0.0374 | 0.0725 | 0.0665 | 0.151 | $0.0363 \pm 0.0037$ | $0.0743 \pm 0.0087$ | 3410.92 | `OK` |
| `a2_tall_200x80` | $200 \times 80$ | `tall` | **1.98x** | 0.0409 | 0.0849 | 0.0673 | 0.162 | $0.0430 \pm 0.0085$ | $0.0842 \pm 0.0075$ | 4329.48 | `OK` |
| `a2_max_128x128` | $128 \times 128$ | `maximize` | **3.41x** | 0.0838 | 0.292 | 0.110 | 0.374 | $0.0872 \pm 0.0114$ | $0.297 \pm 0.0377$ | 1233885.41 | `OK` |
| `a2_unif_256x256` | $256 \times 256$ | `uniform` | **3.60x** | 0.359 | 1.376 | 0.466 | 1.794 | $0.386 \pm 0.126$ | $1.341 \pm 0.133$ | 14858.73 | `OK` |
| `a3_unif_500x500` | $500 \times 500$ | `uniform` | **4.23x** | 1.266 | 5.499 | 1.706 | 8.848 | $1.340 \pm 0.183$ | $5.651 \pm 0.455$ | 16720.22 | `OK` |
| `a3_ties_500x500` | $500 \times 500$ | `integer_ties` | **1.63x** | 0.952 | 1.543 | 1.572 | 4.959 | $0.956 \pm 0.0587$ | $1.553 \pm 0.0552$ | 0.00 | `OK` |
| `a3_geom_500x500` | $500 \times 500$ | `geometric` | **1.61x** | 5.521 | 8.823 | 5.817 | 9.982 | $6.041 \pm 2.086$ | $9.614 \pm 2.778$ | 1396753.69 | `OK` |
| `a3_wide_250x1000` | $250 \times 1000$ | `wide` | **2.41x** | 0.373 | 0.868 | 0.807 | 4.395 | $0.369 \pm 0.0332$ | $0.886 \pm 0.0610$ | 2515.07 | `OK` |
| `a3_tall_1000x250` | $1000 \times 250$ | `tall` | **2.36x** | 0.439 | 1.024 | 0.867 | 4.799 | $0.440 \pm 0.0183$ | $1.037 \pm 0.0441$ | 2394.37 | `OK` |
| `a3_unif_1000x1000` | $1000 \times 1000$ | `uniform` | **4.76x** | 6.405 | 29.435 | 8.269 | 40.116 | $6.347 \pm 0.402$ | $30.270 \pm 2.568$ | 16203.23 | `OK` |
| `a3_unif_2000x2000` | $2000 \times 2000$ | `uniform` | **4.40x** | 37.247 | 158.640 | 44.477 | 209.644 | $35.939 \pm 4.848$ | $157.282 \pm 10.440$ | 16450.52 | `OK` |
<!-- END GENERATED:ASSIGN_PIPELINE_TABLE -->

### 7.3 LSAP Scalar vs. `GOEXPERIMENT=simd`

In [`assign/solver.go`](../assign/solver.go), [`simd.AllAbsLE64With`](../internal/simd/kernels_amd64.go) and [`simd.ValidateAndNegate64With`](../internal/simd/assign_amd64.go) validate finite cost bounds via AVX2 checks whenever `len(cost) >= 32` (while the fused `colReduceValidateSquare` fast path skips `AllAbsLE64With` on finite square `Minimize` matrices and dispatches `ColReduceValidateRows64With` only for $n \ge 32$), [`simd.Transpose64With`](../internal/simd/assign_amd64.go) handles tall transposes with $\text{rows} \ge 8$ and $\text{cols} \ge 8$, [`simd.MinReducedSkip64With`](../internal/simd/assign_amd64.go) accelerates reduction-transfer slack scans in `preprocessSquareJV` ($n \ge 32$), [`simd.Min2ReducedRow64With`](../internal/simd/kernels_amd64.go) accelerates first/second reduced-minimum scans in `preprocessRectangularBV` and `augmentingRowReduction` at `minAVX2Min2Len = 256` (`minAVX512Min2Len = 128`), and [`simd.InitReducedRow64With`](../internal/simd/kernels_amd64.go) runs on a slice of length $\max(m, n) \ge 32$ at the start of each Dijkstra augmentation. All vector kernels clean upper `YMM` state via `StoreArray` + `ClearAVXUpperBits()` (`VZEROUPPER`) before scalar operations; exact per-family verdicts appear in the generated table below.

<!-- BEGIN GENERATED:ASSIGN_SIMD_SUMMARY -->
- **Negative controls** (`max(rows, cols) < 32` with no `>= 8x8` tall transpose and either fused square `Minimize` non-sparse path or `rows * cols < 32`, so no AVX2 kernel runs): 1 of 3 have a 95% interval excluding 1.
- **Instances where AVX2 kernels run** (`max(rows, cols) >= 32`, tall `rows > cols` with `>= 8x8`, or fallback `AllAbsLE64`/`ValidateAndNegate64` at `rows * cols >= 32`): 16 faster, 1 slower, 2 with no detectable effect, out of 19.
<!-- END GENERATED:ASSIGN_SIMD_SUMMARY -->

<!-- BEGIN GENERATED:ASSIGN_SIMD_TABLE -->
| Problem ID | Shape ($m \times n$) | `max(m, n)` | AVX2 kernels reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | :---: | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `a1_canon_4x4` | $4 \times 4$ | 4 | no (control) | identical source | 0.93x [0.84x-1.04x] | 0.0004 | 0.0005 | 11 |
| `a1_unif_10x10` | $10 \times 10$ | 10 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.11x [1.07x-1.15x] | 0.0018 | 0.0016 | 11 |
| `a1_ties_20x20` | $20 \times 20$ | 20 | no (control) | identical source | 0.97x [0.91x-1.03x] | 0.0038 | 0.0038 | 11 |
| `a1_wide_16x32` | $16 \times 32$ | 32 | possible | SIMD faster | 1.08x [1.04x-1.13x] | 0.0036 | 0.0034 | 11 |
| `a1_tall_32x16` | $32 \times 16$ | 32 | possible | no detectable effect | 1.06x [0.97x-1.16x] | 0.0038 | 0.0035 | 11 |
| `a1_sparse_24x24` | $24 \times 24$ | 24 | possible | SIMD slower | 0.91x [0.86x-0.97x] | 0.0063 | 0.0067 | 11 |
| `a2_unif_64x64` | $64 \times 64$ | 64 | possible | SIMD faster | 1.23x [1.18x-1.28x] | 0.0293 | 0.0248 | 11 |
| `a2_unif_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.36x [1.18x-1.57x] | 0.0550 | 0.0430 | 11 |
| `a2_ties_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.46x [1.13x-1.87x] | 0.0495 | 0.0320 | 11 |
| `a2_geom_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.64x [1.52x-1.77x] | 0.146 | 0.0881 | 11 |
| `a2_rank1_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.22x [1.15x-1.29x] | 0.0616 | 0.0498 | 11 |
| `a2_wide_80x200` | $80 \times 200$ | 200 | possible | no detectable effect | 1.17x [0.98x-1.40x] | 0.0374 | 0.0285 | 11 |
| `a2_tall_200x80` | $200 \times 80$ | 200 | possible | SIMD faster | 1.30x [1.09x-1.56x] | 0.0409 | 0.0305 | 11 |
| `a2_max_128x128` | $128 \times 128$ | 128 | possible | SIMD faster | 1.39x [1.25x-1.56x] | 0.0838 | 0.0585 | 11 |
| `a2_unif_256x256` | $256 \times 256$ | 256 | possible | SIMD faster | 1.74x [1.47x-2.07x] | 0.359 | 0.202 | 11 |
| `a3_unif_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 1.76x [1.57x-1.96x] | 1.266 | 0.769 | 5 |
| `a3_ties_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.54x [2.12x-3.03x] | 0.952 | 0.362 | 5 |
| `a3_geom_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.69x [2.57x-2.82x] | 5.521 | 1.989 | 5 |
| `a3_wide_250x1000` | $250 \times 1000$ | 1000 | possible | SIMD faster | 1.65x [1.27x-2.15x] | 0.373 | 0.216 | 5 |
| `a3_tall_1000x250` | $1000 \times 250$ | 1000 | possible | SIMD faster | 1.59x [1.51x-1.68x] | 0.439 | 0.264 | 5 |
| `a3_unif_1000x1000` | $1000 \times 1000$ | 1000 | possible | SIMD faster | 1.58x [1.43x-1.75x] | 6.405 | 3.893 | 5 |
| `a3_unif_2000x2000` | $2000 \times 2000$ | 2000 | possible | SIMD faster | 1.40x [1.33x-1.49x] | 37.247 | 24.648 | 5 |
<!-- END GENERATED:ASSIGN_SIMD_TABLE -->

---

## 8. Production Binary Footprint and Linker Dead-Code Elimination

The `goblin-bench -binary-size` mode compiles four standalone `CGO_ENABLED=0` programs in an isolated temporary module against the live workspace across both default `go build` and `GOEXPERIMENT=simd`, saving compiled artifact sizes and `go tool nm -size` symbol counts to `bench/results/goblin_binary_size.json`. [`ValidateBinarySizeTelemetry`](../bench/docgen.go) rejects the telemetry bundle if `assign_default` links any `math/big`, `encoding/json`, `VIPR`, or `Certif` symbols, if `goblin_default` links any `encoding/json`, `VIPR`, or `Certif` symbols, or if any profile links `encoding/json`:

<!-- BEGIN GENERATED:BINARY_SIZE_TABLE -->
| Profile | Default Raw / Stripped (KiB) | `GOEXPERIMENT=simd` Raw / Stripped (KiB) | Stripped Delta vs. Default | `goblin` Text (KiB) | `math/big` Syms | `encoding/json` Syms | `VIPR` Syms | `Certif` Syms |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `assign` default (`LinearSum` + `SolveInto`) | 2822.8 / **1768.2** | 2858.1 / **1832.2** | baseline | 118.7 | `0` | `0` | `0` | `0` |
| `assign` certified (`+ assign.WithCertified(true)`) | 2942.9 / **1844.2** | 2980.7 / **1916.2** | +76.0 KiB (+4.3%) | 177.2 | `0` | `0` | `0` | `17` |
| `goblin` default (`Model.Solve`, `DefaultOptions`) | 5926.7 / **3784.2** | 5811.1 / **3804.2** | baseline | 1173.2 | `130` | `0` | `0` | `0` |
| `goblin` certified + VIPR (`+ WithCertified + WithVIPRTrace`) | 7488.6 / **4832.2** | 7333.0 / **4852.2** | +1048.0 KiB (+27.7%) | 1790.4 | `162` | `0` | `233` | `21` |
<!-- END GENERATED:BINARY_SIZE_TABLE -->

---

## 9. Pure-Go vs. In-Process C++ CBC Performance Analysis

Comparing isolated unpresolved `Root LP` timings, paired trial ratios, and solver-core checkpoints (`CP5 +Presolve`, `CP6 +Cuts`, `CP7 Full`) between `BackendGo` and in-process `BackendCBC` (`c1c171ec`) removes Python MPS formatting and OS process-spawn overhead across all 31 synthetic families and highlights four structural trade-offs on large degenerate LPs and heavy-tail branch-and-cut models:

<!-- BEGIN GENERATED:CBC_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `BackendCBC / BackendGo` Total [Clustered 95% CI] | Equal-Family `BackendCBC / BackendGo` Solve [Clustered 95% CI] | `BackendGo` Trial (Med) Sum (ms) | `BackendCBC` Trial (Med) Sum (ms) | Per-Instance `CBC / Go` Total Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Micro-models (`N <= 26`) | 10 (110) | **21.45x** [8.72x-52.79x] | **41.71x** [13.44x-129.43x] | 9.1 (0.8) | 157.5 (14.9) | 16.94x [2.54x-142.95x] |
| Tier 2: Medium MILPs (`30 <= N <= 84`) | 13 (143) | **5.59x** [4.13x-7.56x] | **6.22x** [4.36x-8.88x] | 563.1 (36.7) | 1789.6 (159.6) | 5.80x [0.58x-44.44x] |
| Tier 3: Large MILPs (`145 <= N <= 4036`) | 8 (40) | **3.76x** [2.12x-6.66x] | **4.19x** [2.25x-7.82x] | 935.3 (173.0) | 2663.8 (540.6) | 3.83x [0.40x-14.43x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **4.65x** [3.18x-6.80x] | **4.91x** [3.24x-7.44x] | 1159.4 (159.9) | 3041.6 (396.3) | 5.39x [0.58x-44.44x] |
| All 31 synthetic families | 31 (293) | **7.78x** [5.19x-11.67x] | **10.38x** [6.18x-17.43x] | 1507.5 (210.5) | 4610.8 (715.1) | 7.16x [0.40x-142.95x] |
<!-- END GENERATED:CBC_SUMMARY_TABLE -->

### 9.1 MAD Group-Item Allocation (`BackendGo` vs. `BackendCBC` and `COIN-OR CLP`)

The 11 MAD corpus families ($N = G(I + T + 3)$ variables, $M = G(2T + 3) + I$ constraints) separate solver behavior into three scaling regimes:

<!-- BEGIN GENERATED:MAD_CBC_GAP_TABLE -->
| Problem ID | $G \times I$ ($N \times M$) | Paired `Go / CBC` | Go Total Med (ms) | CBC Total Med (ms) | Root LP (`Go / CBC`) | Go Solve (ms / nodes / iters) | CBC Solve (ms / nodes / iters) | Go Root LP (ms / iters) | CBC Root LP (ms / iters) |
| :--- | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `t1_mad_g2_i4` | $2 \times 4$ ($26 \times 34$) | **0.07x** | 0.08 | 1.17 | 0.63x | 0.05 (1 / 19) | 1.14 (0 / 0) | 0.093 (28) | 0.147 (19) |
| `t1_mad_rand_g2_i4` | $2 \times 4$ ($26 \times 34$) | **0.07x** | 0.51 | 7.68 | 0.74x | 0.48 (2 / 72) | 7.62 (14 / 44) | 0.110 (30) | 0.148 (18) |
| `t2_mad_g2_i8` | $2 \times 8$ ($34 \times 38$) | **0.13x** | 0.17 | 1.30 | 0.73x | 0.13 (1 / 26) | 1.25 (0 / 0) | 0.111 (33) | 0.152 (21) |
| `t2_mad_g3_i9` | $3 \times 9$ ($54 \times 54$) | **0.16x** | 0.25 | 1.72 | 0.98x | 0.17 (1 / 40) | 1.66 (0 / 0) | 0.270 (58) | 0.277 (40) |
| `t2_mad_g4_i12` | $4 \times 12$ ($84 \times 72$) | **0.17x** | 0.39 | 2.07 | 0.84x | 0.31 (1 / 51) | 1.98 (0 / 0) | 0.366 (80) | 0.437 (63) |
| `t2_mad_rand_g2_i8` | $2 \times 8$ ($34 \times 38$) | **0.32x** | 3.12 | 11.46 | 0.99x | 3.08 (43 / 483) | 11.40 (28 / 146) | 0.167 (38) | 0.168 (24) |
| `t2_mad_rand_g3_i9` | $3 \times 9$ ($54 \times 54$) | **0.32x** | 17.91 | 81.22 | 1.02x | 17.78 (196 / 2289) | 81.14 (350 / 1352) | 0.310 (65) | 0.304 (54) |
| `t3_mad_g5_i20` | $5 \times 20$ ($145 \times 95$) | **0.11x** | 0.62 | 6.42 | 1.02x | 0.46 (1 / 75) | 6.26 (0 / 0) | 0.688 (91) | 0.673 (94) |
| `t3_mad_g6_i30` | $6 \times 30$ ($234 \times 120$) | **0.29x** | 1.08 | 4.21 | 1.47x | 0.86 (1 / 98) | 3.98 (0 / 0) | 1.692 (244) | 1.154 (149) |
| `t3_mad_g10_i100` | $10 \times 100$ ($1090 \times 250$) | **0.44x** | 9.20 | 28.29 | 0.72x | 8.04 (2 / 377) | 26.55 (0 / 0) | 2.756 (224) | 3.827 (319) |
| `t3_mad_g4_i1000` | $4 \times 1000$ ($4036 \times 1060$) | **0.22x** | 38.08 | 259.90 | 1.53x | 31.78 (1 / 2439) | 255.27 (0 / 0) | 59.083 (1900) | 38.572 (3128) |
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
| `t3_mkp_200` | $200 \times 8$ | **0.55x** | $25.53 \pm 14.05$ | $42.58 \pm 19.96$ | 24.03 (250 / 2860) | 52.36 (154 / 1145) | 115.14 (1135 / 16) | 237.29 (5000, `NodeLimit`) |
| `t2_mkp_50` | $50 \times 8$ | **0.42x** | $7.58 \pm 8.09$ | $13.33 \pm 9.81$ | 5.38 (1 / 20) | 9.11 (0 / 8) | 15.62 (2 / 4) | 6.03 (118) |
| `t2_binpack_44` | $44 \times 14$ | **0.16x** | $1.34 \pm 0.90$ | $7.06 \pm 2.31$ | 1.03 (2 / 43) | 6.50 (0 / 8) | 1.56 (5 / 6) | 9.27 (772) |
| `t3_cflp_300` | $300 \times 34$ | **0.14x** | $8.84 \pm 5.76$ | $57.70 \pm 12.57$ | 6.40 (1 / 119) | 51.44 (18 / 483) | 20.34 (54 / 34) | 9.66 (116) |
| `t3_lotsizing_504` | $504 \times 336$ | **0.69x** | $75.57 \pm 49.15$ | $97.55 \pm 60.23$ | 84.72 (2 / 1351) | 74.18 (10 / 377) | 125.78 (376 / 206) | 250.08 (2688, `TimeLimit`) |
| `t3_sched_1000` | $1000 \times 100$ | **0.15x** | $11.21 \pm 6.26$ | $64.71 \pm 5.01$ | 8.06 (31 / 917) | 62.96 (0 / 76) | 29.29 (87 / 53) | 250.07 (1637, `TimeLimit`) |
<!-- END GENERATED:NON_MAD_CBC_GAP_TABLE -->

<!-- BEGIN GENERATED:NON_MAD_CBC_NOTES -->
- **Bin-packing tail behavior on `t2_binpack_44`**: pure-Go `BackendGo` ($1.34 \pm 0.90$ ms mean, 1.05 ms median) leads in-process `BackendCBC` ($7.06 \pm 2.31$ ms mean, 6.54 ms median) with a **6.09x** `BackendCBC / BackendGo` geometric-mean speedup (`Go / CBC = 0.16x`), running slower on 0 of 11 trials (peaking at 3.22 ms vs. 12.78 ms), with `CP5 +Presolve` at 9.27 ms vs. `CP6 +Cuts` at 1.56 ms.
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
| PMAD base (`G = 10, I = 2`) | 1 (11) | 0.419 (0.0352) | 0.115 (0.0100) | 1.114 (0.0977) | 963.4 (18.3) [8/11] | 846.5 (69.7) [11/11] | 1738.8 (189.1) [10/11] | **833.3x** | **1870.1x** | **3472.7x** |
| PMAD small & medium (`I <= 10`) | 6 (66) | 115.708 (9.565) | 111.085 (9.215) | 521.828 (46.704) [2/6] | 15936.5 (1500.8) [6/66] | 13433.6 (1206.8) [25/66] | 16955.6 (1549.6) [21/66] | **373.0x** [67.4x-2063.4x] | **287.0x** [71.9x-1146.6x] | **399.1x** [76.2x-2089.9x] |
| PMAD large (`I = 12`) | 2 (10) | 331.231 (64.534) | 333.079 (64.420) | skip (>250k) | 2501.4 (500.3) [0/10] | 2549.3 (510.4) [0/10] | 2802.6 (561.5) [0/10] | **8.0x** [0.1x-526.2x] | **8.1x** [0.1x-468.2x] | **8.9x** [0.2x-328.0x] |
| Random-weight MAD controls (`I <= 12`) | 4 (44) | 5.823 (0.479) | 5.118 (0.398) | 365.820 (29.372) | 2322.0 (272.4) [38/44] | 3966.4 (378.3) [34/44] | 5727.0 (568.8) [33/44] | **115.7x** [21.0x-637.7x] | **559.8x** [264.1x-1186.7x] | **1287.7x** [508.1x-3263.1x] |
| **All 13 combinatorial MAD families** | 13 (131) | 453.181 (74.613) | 449.397 (74.043) | 888.762 (76.174) [7/13] | 21723.4 (2291.8) [52/131] | 20795.7 (2165.2) [70/131] | 27224.0 (2868.9) [64/131] | **153.2x** [49.2x-476.7x] | **235.4x** [78.4x-707.0x] | **376.8x** [106.3x-1335.5x] |
<!-- END GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
| Problem ID | $G \times I \times T$ | $\lambda$ | Auto Strategy | Auto Med (ms) | DP Med (ms) | DFS Med (ms) | MILP Go 250 ms | In-Process CBC 250 ms | Python PuLP+CBC 250 ms | Trial 0 Obj | Parity |
| :--- | :---: | ---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `pmad_base_g10_i2` | $10 \times 2 \times 6$ | 1.00 | `DP` | 0.0352 | 0.0100 | 0.0977 | 18.34 (8/11 opt) | 69.69 (`Optimal`) | 189.07 (10/11 opt) | 24137.0 | `OK` |
| `pmad_g6_i6_lam025` | $6 \times 6 \times 6$ | 0.25 | `DP` | 0.132 | 0.0974 | 37.375 | 250.09 (3/11 opt) | 138.43 (`Optimal`) | 218.12 (`Optimal`) | 13259.5 | `OK` |
| `pmad_g6_i10_lam10` | $6 \times 10 \times 6$ | 1.00 | `DP` | 3.159 | 3.081 | skip (>250k) | 250.08 (`TimeLimit`) | 252.18 (`TimeLimit`) | 274.80 (`TimeLimit`) | 14018.0 | `OK` |
| `pmad_g6_i12_lam025` | $6 \times 12 \times 6$ | 0.25 | `DP` | 21.033 | 21.144 | skip (>250k) | 250.06 (`TimeLimit`) | 252.13 (`TimeLimit`) | 267.31 (`TimeLimit`) | 9787.0 | `OK` |
| `pmad_g10_i4_lam025` | $10 \times 4 \times 6$ | 0.25 | `DP` | 0.0693 | 0.0353 | 9.329 | 250.09 (3/11 opt) | 56.54 (`Optimal`) | 190.97 (10/11 opt) | 23954.0 | `OK` |
| `pmad_g10_i8_lam10` | $10 \times 8 \times 6$ | 1.00 | `DP` | 0.803 | 0.763 | skip (>250k) | 250.12 (`TimeLimit`) | 252.88 (2/11 opt) | 283.36 (`TimeLimit`) | 21928.0 | `OK` |
| `pmad_g10_i10_lam025` | $10 \times 10 \times 6$ | 0.25 | `DP` | 5.039 | 4.965 | skip (>250k) | 250.18 (`TimeLimit`) | 252.36 (1/11 opt) | 283.18 (`TimeLimit`) | 22570.0 | `OK` |
| `pmad_g20_i6_lam10` | $20 \times 6 \times 6$ | 1.00 | `DP` | 0.363 | 0.273 | skip (>250k) | 250.20 (`TimeLimit`) | 254.41 (`TimeLimit`) | 299.19 (`TimeLimit`) | 43530.0 | `OK` |
| `pmad_g20_i12_lam10` | $20 \times 12 \times 6$ | 1.00 | `DP` | 43.501 | 43.277 | skip (>250k) | 250.21 (`TimeLimit`) | 258.27 (`TimeLimit`) | 294.17 (`TimeLimit`) | 38256.0 | `OK` |
| `mad_comb_rand_g2_i4` | $2 \times 4 \times 6$ | 0.00 | `BruteForce` | 0.0189 | 0.0043 | 0.0023 | 0.55 (`Optimal`) | 11.15 (`Optimal`) | 44.12 (`Optimal`) | 4601.0 | `OK` |
| `mad_comb_rand_g2_i8` | $2 \times 8 \times 6$ | 0.00 | `BruteForce` | 0.0414 | 0.0332 | 0.0196 | 3.26 (`Optimal`) | 13.34 (`Optimal`) | 61.93 (`Optimal`) | 5975.0 | `OK` |
| `mad_comb_rand_g3_i9` | $3 \times 9 \times 6$ | 0.00 | `DP` | 0.0697 | 0.0457 | 0.260 | 18.51 (`Optimal`) | 102.68 (`Optimal`) | 197.26 (10/11 opt) | 7720.0 | `OK` |
| `mad_comb_rand_g4_i12` | $4 \times 12 \times 6$ | 0.00 | `DP` | 0.349 | 0.315 | 29.090 | 250.06 (5/11 opt) | 251.11 (1/11 opt) | 265.44 (1/11 opt) | 7905.0 | `OK` |
<!-- END GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
