# Benchmark Methodology and Corpus Results

The benchmark protocol below evaluates pure-Go `goblin` (`BackendGo`, zero `cgo` by default), Python `PuLP` driving the `COIN-OR CBC` (`c1c171ec`) command-line binary, and `goblin (CBC)` (`BackendCBC`, built with `-tags cbc`), which calls the same `c1c171ec` CBC/CLP stack in-process through `cgo`. Every timing and binary-size measurement in this document comes from a generated block rendered by [`bench/docgen.go`](../bench/docgen.go) from the JSON telemetry in `bench/results/`; the prose contains no hardcoded timings. The test [`doc_sync_test.go`](../doc_sync_test.go) fails `go test ./...` when a block drifts from the telemetry, when a parity check fails, or when any of the eleven telemetry files lacks uniform git, source-fingerprint, and host-kernel provenance.

---

## 1. Environment, Provenance, and Protocol

```bash
go run ./cmd/goblin-bench -check-docs
```

<!-- BEGIN GENERATED:HOST_HARDWARE_BULLET -->
- **CPU**: `13th Gen Intel(R) Core(TM) i9-13900K` (`x86_64`, 30 online logical CPUs exposed by `lscpu`, avx2).
<!-- END GENERATED:HOST_HARDWARE_BULLET -->
- **Default build**: `go build` with the pure-Go kernels (`BackendGo`). All headline timings use that build.
- **Experimental build**: `GOEXPERIMENT=simd`, compared to the default build only in section 5.

<!-- BEGIN GENERATED:PROVENANCE -->
- **Unified telemetry source**: fingerprint `f899b059f5dd3fad` (working tree on top of commit `96f4cc76d6da6e52673fe36633efdc71cbbca65e`), Go toolchains default `go1.27.3-X:nodwarf5` and SIMD `go1.27.3-X:simd`, Linux kernel `6.18.64-gentoo-r1-x86_64`; the documentation gate rejects any telemetry file whose commit, fingerprint, toolchain SIMD mode, or kernel differs.
- **CPU affinity**: goblin `10`; Python + CBC `16-31`; Python + SciPy `10`.
- **Python MILP reference**: PuLP `4.2.0`, `CBC devel (git:c1c171ec)` (`cbc`, SHA-256 `0be2af228dd0056d`, `ratioGap=1e-6`, `allowableGap=1e-6`).
- **Python LSAP reference**: SciPy `1.18.1` (`scipy.optimize.linear_sum_assignment`, C++ `rectangular_lsap`), NumPy `2.5.4`.
- **CBC subprocess spawn floor**: 6.89 ms median on a 1-variable MILP and 6.43 ms median on a 1-variable LP (measured separately for provenance; summary tables report unadjusted wall times and paired ratios without floor subtraction).
- **goblin `WithCBC()` backend**: COIN-OR CBC/CLP `devel` (commit `c1c171ec`, vendored in `third_party/Cbc` and built with `-O3 -DNDEBUG`), linked in-process through `cgo` when built with `-tags cbc` (`gb.WithCBC()`). Both Python `PuLP + CBC` and in-process `BackendCBC` run the same `c1c171ec` solver stack at matching `1e-6` relative and absolute MIP gap tolerances; untouched default settings map `MaxCutPasses` to `passC = 30` on `BackendCBC`, neither backend caps nodes by default, and both honor explicit `WithMaxNodes` and `WithMaxCutPasses` overrides.
<!-- END GENERATED:PROVENANCE -->

<!-- BEGIN GENERATED:HOST_TOPOLOGY_BULLET -->
- **Single-threaded, sequential, pinned execution**: every solve runs single-threaded (`threads=1` in CBC, one goroutine in `gb.SolveCompiled`), all harnesses run with `workers=1` on the same Linux kernel, and each harness is pinned with `taskset` to the same core recorded above. Recorded `lscpu -e` telemetry lists 30 online logical CPUs (5.8 GHz on CPUs 8, 10; 5.5 GHz on CPUs 0-7, 12-15; 4.3 GHz on CPUs 16-31) and offline CPUs 9, 11. Active hyperthread sibling pairs are 0/1, 2/3, 4/5, 6/7, 12/13, 14/15, so pinned runs also require an idle sibling; the recorded pinned CPU `10` has sibling status `offline`.
<!-- END GENERATED:HOST_TOPOLOGY_BULLET -->
- **Warm state**: each harness runs an untimed worker warmup (`_init_worker` in [`bench/python_baseline.py`](../bench/python_baseline.py), `warmWorker` in [`cmd/goblin-bench/main.go`](../cmd/goblin-bench/main.go)), then 2 untimed warmup solves per family on Tiers 1-2 and 1 on Tier 3.
- **Synthetic corpus and held-out public benchmarks**: each synthetic family in `testdata/corpus/trials/<id>.jsonl` holds 11 distinct seeded problem instances (Tiers 1-2) or 5 (Tier 3), 293 instances across 31 synthetic families (including 8 planted-gap MAD families and 10 spawn-dominated Tier 1 micro-models, compared against Python `PuLP`+`cbc` subprocess in Sections 2 to 4 and in-process `BackendCBC` in Section 9); `WriteCorpusJSON` rejects duplicate trial payloads. Trial $k$ is the identical problem instance in every harness, enabling paired per-instance ratios rather than repeated runs on a fixed matrix. Complementing the synthetic timing corpus, [`public_benchmarks_test.go`](../public_benchmarks_test.go) verifies optimal status, objective parity, and primal feasibility across 14 held-out Netlib LPs and 6 MIPLIB 3.0 MIPs in `testdata/public/manifest.json`, plus a valid dual lower bound under a 25-node budget with cuts and heuristics disabled (`WithCuts(false)`, `WithHeuristics(false)`, `WithMaxNodes(25)`) on `coinor_capplan1` (`21` public instances total).
- **Metrics**: per randomized instance, `PyPrep` sums JSON parse and PuLP model build (`t_parse + t_build`, while MPS formatting `t_format` is recorded separately and included inside `t_solve`), whereas `GoPrep` sums `FromPuLPJSONBytes` parse/build (`t_parse + t_build`, with `t_build = 0`) and `Model.Compile()` (`t_compile`). Aggregate tables report equal-family geometric means with family-clustered 95% Student-$t_{F-1}$ intervals alongside pooled trial geometric means, both multi-trial and family-median wall-clock sums, and full per-instance `[Min-Max]` ranges without floor clamping.
- **Parity**: the benchmark gate requires both `goblin` pure-Go builds and `goblin (CBC)` to match CBC's canonical and per-trial statuses, objectives, and root LP relaxation objectives across all 293 instances within a relative tolerance of `1e-5` under matching `1e-6` MIP gap tolerances.

---

## 2. Aggregate Workload Summary

<!-- BEGIN GENERATED:TIER_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `Py / Go` GeoMean [Clustered 95% CI] | Pooled Trial `Py / Go` | Equal-Family `Go / CBC` | `Go` Trial (Med) Sum (ms) | `CBC` Trial (Med) Sum (ms) | `Py` Trial (Med) Sum (ms) | Per-Instance `Py / Go` Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Canonical micro-models (`N <= 26`, spawn-dominated) | 10 (110) | **376.80x** [165.21x-859.36x] | 376.80x | 0.05x | 9.2 (0.8) | 145.9 (13.6) | 1136.1 (107.0) | 498.71x [38.92x-2651.19x] |
| Tier 2: Target p90 MILPs (`30 <= N <= 84`) | 13 (143) | **28.57x** [17.41x-46.89x] | 28.57x | 0.19x | 550.0 (36.9) | 1681.0 (151.4) | 6974.0 (679.9) | 26.12x [2.12x-244.37x] |
| Tier 3: Large tail MILPs (`145 <= N <= 4036`) | 8 (40) | **14.75x** [7.27x-29.94x] | 14.75x | 0.27x | 908.6 (169.9) | 3237.5 (671.4) | 10277.7 (1759.6) | 14.85x [1.67x-91.57x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **18.37x** [11.19x-30.17x] | 19.95x | 0.22x | 1121.6 (156.6) | 2895.1 (381.5) | 10935.8 (1584.7) | 18.34x [2.12x-244.37x] |
| Tier 3 non-MAD MILPs | 4 (20) | **11.75x** [2.05x-67.52x] | 11.75x | 0.30x | 581.0 (120.5) | 1270.1 (234.8) | 4573.6 (960.1) | 8.33x [2.14x-91.57x] |
| Planted-gap MAD family (zero root LP gap by design) | 8 (64) | **38.97x** [17.96x-84.59x] | 51.53x | 0.18x | 337.8 (50.3) | 2035.3 (442.4) | 6428.0 (865.1) | 57.27x [1.67x-161.86x] |
| Random-weight MAD (negative controls) | 3 (33) | **22.97x** [2.25x-234.15x] | 22.97x | 0.19x | 321.0 (22.4) | 947.5 (95.3) | 3528.0 (382.8) | 27.03x [2.12x-117.51x] |
| All non-planted families (Tiers 1-3) | 23 (229) | **62.54x** [28.27x-138.35x] | 74.52x | 0.12x | 1130.0 (157.3) | 3029.0 (394.0) | 11959.8 (1681.3) | 53.93x [2.12x-2651.19x] |
| All 31 synthetic corpus families | 31 (293) | **55.36x** [30.24x-101.33x] | 68.75x | 0.14x | 1467.8 (207.6) | 5064.3 (836.4) | 18387.7 (2546.5) | 56.42x [1.67x-2651.19x] |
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
| `t1_mad_g2_i4` | $2 \times 4$ | 26 | 34 | **140.3x** [117.5x-161.9x] | 0.07 | 10.37 | 0.05 | 10.15 | 0.023 | 0.232 | 2400.0 | `OK` |
| `t1_mad_rand_g2_i4` | $2 \times 4$ | 26 | 34 | **65.7x** [38.9x-117.5x] | 0.49 | 33.99 | 0.47 | 33.75 | 0.027 | 0.235 | 4601.0 | `OK` |
| `t2_mad_g2_i8` | $2 \times 8$ | 34 | 38 | **96.3x** [83.9x-105.7x] | 0.18 | 17.13 | 0.14 | 16.52 | 0.037 | 0.588 | 2400.0 | `OK` |
| `t2_mad_g3_i9` | $3 \times 9$ | 54 | 54 | **66.4x** [54.2x-110.4x] | 0.29 | 18.04 | 0.18 | 17.22 | 0.084 | 0.835 | 4800.0 | `OK` |
| `t2_mad_g4_i12` | $4 \times 12$ | 84 | 72 | **50.5x** [44.6x-57.0x] | 0.39 | 20.12 | 0.32 | 18.89 | 0.076 | 1.217 | 8000.0 | `OK` |
| `t2_mad_rand_g2_i8` | $2 \times 8$ | 34 | 38 | **16.8x** [6.3x-43.9x] | 3.08 | 83.12 | 3.04 | 82.52 | 0.039 | 0.586 | 5975.0 | `OK` |
| `t2_mad_rand_g3_i9` | $3 \times 9$ | 54 | 54 | **11.0x** [2.1x-46.0x] | 18.83 | 265.73 | 18.57 | 264.80 | 0.068 | 0.854 | 7720.0 | `OK` |
| `t3_mad_g5_i20` | $5 \times 20$ | 145 | 95 | **36.0x** [27.7x-57.5x] | 0.84 | 29.69 | 0.61 | 27.66 | 0.272 | 1.934 | 12000.0 | `OK` |
| `t3_mad_g6_i30` | $6 \times 30$ | 234 | 120 | **22.0x** [14.1x-28.0x] | 1.26 | 30.32 | 0.89 | 26.93 | 0.378 | 3.319 | 16800.0 | `OK` |
| `t3_mad_g10_i100` | $10 \times 100$ | 1090 | 250 | **9.2x** [1.7x-19.0x] | 8.94 | 108.86 | 7.93 | 94.11 | 1.289 | 15.301 | 88000.0 | `OK` |
| `t3_mad_g4_i1000` | $4 \times 1000$ | 4036 | 1060 | **16.1x** [6.9x-38.1x] | 38.30 | 630.61 | 31.17 | 561.40 | 4.738 | 67.460 | 208000.0 | `OK` |
<!-- END GENERATED:MAD_PIPELINE_TABLE -->

### MAD Cross-Instance Latency Dispersion Across Randomized Instances (`Mean ± SD [95% CI]`)

<!-- BEGIN GENERATED:MAD_STATS_TABLE -->
| Problem ID | $G \times I$ | Trials | `goblin (Go)` Scalar Total (Mean $\pm$ SD [95% CI], ms) | Python `PuLP + CBC` Total (Mean $\pm$ SD [95% CI], ms) | `goblin (Go)` SIMD Total (Mean $\pm$ SD [95% CI], ms) |
| :--- | :---: | ---: | ---: | ---: | ---: |
| `t1_mad_g2_i4` | $2 \times 4$ | 11 | $0.07 \pm 0.01$ ($\pm 0.00$) | $10.19 \pm 0.44$ ($\pm 0.30$) | $0.07 \pm 0.01$ ($\pm 0.01$) |
| `t1_mad_rand_g2_i4` | $2 \times 4$ | 11 | $0.52 \pm 0.24$ ($\pm 0.16$) | $31.34 \pm 9.46$ ($\pm 6.36$) | $0.57 \pm 0.25$ ($\pm 0.17$) |
| `t2_mad_g2_i8` | $2 \times 8$ | 11 | $0.18 \pm 0.01$ ($\pm 0.01$) | $17.30 \pm 1.01$ ($\pm 0.68$) | $0.44 \pm 0.05$ ($\pm 0.03$) |
| `t2_mad_g3_i9` | $3 \times 9$ | 11 | $0.28 \pm 0.05$ ($\pm 0.03$) | $18.29 \pm 1.05$ ($\pm 0.70$) | $0.35 \pm 0.05$ ($\pm 0.04$) |
| `t2_mad_g4_i12` | $4 \times 12$ | 11 | $0.40 \pm 0.01$ ($\pm 0.01$) | $20.03 \pm 1.40$ ($\pm 0.94$) | $0.86 \pm 0.08$ ($\pm 0.05$) |
| `t2_mad_rand_g2_i8` | $2 \times 8$ | 11 | $4.39 \pm 3.40$ ($\pm 2.28$) | $63.53 \pm 30.08$ ($\pm 20.21$) | $8.43 \pm 6.54$ ($\pm 4.40$) |
| `t2_mad_rand_g3_i9` | $3 \times 9$ | 11 | $24.28 \pm 24.71$ ($\pm 16.60$) | $225.86 \pm 104.10$ ($\pm 69.93$) | $44.31 \pm 46.37$ ($\pm 31.15$) |
| `t3_mad_g5_i20` | $5 \times 20$ | 5 | $0.85 \pm 0.16$ ($\pm 0.20$) | $30.20 \pm 4.43$ ($\pm 5.50$) | $1.00 \pm 0.02$ ($\pm 0.03$) |
| `t3_mad_g6_i30` | $6 \times 30$ | 5 | $1.41 \pm 0.41$ ($\pm 0.51$) | $30.21 \pm 0.37$ ($\pm 0.45$) | $2.14 \pm 0.93$ ($\pm 1.15$) |
| `t3_mad_g10_i100` | $10 \times 100$ | 5 | $18.38 \pm 22.91$ ($\pm 28.44$) | $110.07 \pm 8.48$ ($\pm 10.53$) | $39.64 \pm 53.05$ ($\pm 65.86$) |
| `t3_mad_g4_i1000` | $4 \times 1000$ | 5 | $44.89 \pm 15.50$ ($\pm 19.24$) | $970.32 \pm 1003.70$ ($\pm 1246.06$) | $77.76 \pm 32.09$ ($\pm 39.84$) |
<!-- END GENERATED:MAD_STATS_TABLE -->

### MAD Solver-Core Checkpoint Progression

Checkpoints `CP4 Base` (branch-and-bound without presolve, cuts, or heuristics), `CP5 +Presolve`, and `CP6 +Cuts` run under a 250 ms time limit and a 5,000-node cap; checkpoints that stop at a limit show the limit status.

<!-- BEGIN GENERATED:MAD_CHECKPOINT_TABLE -->
| Problem ID | CP7 Full (ms / nodes / cuts) | CP6 +Cuts (ms / nodes / cuts) | CP5 +Presolve (ms / nodes) | CP4 Base (ms / nodes) | Root LP (ms) | Trial 0 Obj | Root LP Obj |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `t1_mad_g2_i4` | **0.05** (1 / 0) | 0.04 (1 / 0) | 0.05 (1) | 0.53 (4) | 0.086 | 2400.00 | 2400.00 |
| `t1_mad_rand_g2_i4` | **0.47** (2 / 0) | 0.60 (12 / 0) | 0.58 (12) | 0.83 (109) | 0.109 | 4601.00 | 4257.00 |
| `t2_mad_g2_i8` | **0.14** (1 / 0) | 0.95 (8 / 0) | 0.79 (8) | 0.78 (9) | 0.107 | 2400.00 | 2400.00 |
| `t2_mad_g3_i9` | **0.18** (1 / 0) | 0.15 (2 / 0) | 0.14 (2) | 2.86 (13) | 0.254 | 4800.00 | 4800.00 |
| `t2_mad_g4_i12` | **0.32** (1 / 0) | 3.52 (22 / 0) | 3.24 (22) | 5.55 (23) | 0.379 | 8000.00 | 8000.00 |
| `t2_mad_rand_g2_i8` | **3.04** (43 / 0) | 3.17 (112 / 0) | 3.12 (112) | 4.10 (45) | 0.166 | 5975.00 | 5894.00 |
| `t2_mad_rand_g3_i9` | **18.57** (196 / 0) | 33.12 (188 / 0) | 34.17 (188) | 87.05 (682) | 0.291 | 7720.00 | 6060.00 |
| `t3_mad_g5_i20` | **0.61** (1 / 0) | 3.30 (17 / 0) | 2.89 (17) | 0.55 (1) | 0.666 | 12000.00 | 12000.00 |
| `t3_mad_g6_i30` | **0.89** (1 / 0) | 9.58 (58 / 0) | 8.56 (58) | 14.39 (74) | 1.622 | 16800.00 | 16800.00 |
| `t3_mad_g10_i100` | **7.93** (2 / 0) | 24.39 (25 / 0) | 20.29 (25) | 250.32 (153, `TimeLimit`) | 2.677 | 88000.00 | 88000.00 |
| `t3_mad_g4_i1000` | **31.17** (1 / 0) | 33.57 (2 / 0) | 32.06 (2) | 250.59 (9, `TimeLimit`) | 59.310 | 208000.00 | 208000.00 |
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
| `t1_std_lp` | 3 | 3 | **883.0x** [604.0x-1108.3x] | 0.01 | 7.04 | 0.00 | 6.97 | 0.004 | 0.064 | `OK` |
| `t1_std_lp_max` | 3 | 3 | **958.8x** [663.3x-1407.5x] | 0.01 | 6.91 | 0.00 | 6.84 | 0.003 | 0.065 | `OK` |
| `t1_std_mip` | 3 | 3 | **1038.9x** [777.2x-1170.4x] | 0.01 | 8.72 | 0.00 | 8.65 | 0.003 | 0.071 | `OK` |
| `t1_mip_float_obj` | 3 | 3 | **459.3x** [124.5x-846.4x] | 0.01 | 7.74 | 0.01 | 7.67 | 0.006 | 0.063 | `OK` |
| `t1_whiskas` | 6 | 5 | **445.9x** [190.4x-563.2x] | 0.02 | 7.59 | 0.01 | 7.50 | 0.008 | 0.095 | `OK` |
| `t1_furniture` | 2 | 3 | **206.9x** [71.2x-762.1x] | 0.03 | 8.64 | 0.03 | 8.57 | 0.006 | 0.060 | `OK` |
| `t1_knapsack_12` | 12 | 3 | **86.1x** [42.6x-262.2x] | 0.14 | 9.60 | 0.12 | 9.50 | 0.011 | 0.095 | `OK` |
| `t1_infeasible_mip` | 2 | 1 | **1948.6x** [1157.0x-2651.2x] | 0.00 | 6.42 | 0.00 | 6.37 | 0.002 | 0.048 | `OK` |
| `t1_mad_g2_i4` | 26 | 34 | **140.3x** [117.5x-161.9x] | 0.07 | 10.37 | 0.05 | 10.15 | 0.023 | 0.232 | `OK` |
| `t1_mad_rand_g2_i4` | 26 | 34 | **65.7x** [38.9x-117.5x] | 0.49 | 33.99 | 0.47 | 33.75 | 0.027 | 0.235 | `OK` |
| `t2_mkp_30` | 30 | 6 | **17.7x** [9.1x-25.5x] | 2.43 | 51.84 | 2.40 | 51.49 | 0.020 | 0.341 | `OK` |
| `t2_mkp_50` | 50 | 8 | **9.2x** [4.9x-53.5x] | 5.32 | 33.12 | 5.27 | 32.62 | 0.031 | 0.503 | `OK` |
| `t2_cflp_36` | 36 | 11 | **59.2x** [23.2x-177.0x] | 0.17 | 10.64 | 0.15 | 10.46 | 0.019 | 0.183 | `OK` |
| `t2_cflp_49` | 49 | 13 | **29.5x** [9.0x-88.7x] | 0.41 | 10.97 | 0.36 | 10.75 | 0.027 | 0.215 | `OK` |
| `t2_gap_45` | 45 | 13 | **22.5x** [4.4x-68.3x] | 0.91 | 21.50 | 0.88 | 21.29 | 0.022 | 0.209 | `OK` |
| `t2_lotsizing_48` | 48 | 32 | **19.1x** [7.9x-49.1x] | 3.61 | 111.15 | 3.58 | 110.69 | 0.029 | 0.480 | `OK` |
| `t2_binpack_44` | 44 | 14 | **12.4x** [5.5x-23.9x] | 1.08 | 14.87 | 1.06 | 14.67 | 0.024 | 0.210 | `OK` |
| `t2_setcover_50` | 50 | 20 | **93.2x** [12.0x-244.4x] | 0.18 | 21.64 | 0.15 | 21.00 | 0.034 | 0.645 | `OK` |
| `t2_mad_g2_i8` | 34 | 38 | **96.3x** [83.9x-105.7x] | 0.18 | 17.13 | 0.14 | 16.52 | 0.037 | 0.588 | `OK` |
| `t2_mad_g3_i9` | 54 | 54 | **66.4x** [54.2x-110.4x] | 0.29 | 18.04 | 0.18 | 17.22 | 0.084 | 0.835 | `OK` |
| `t2_mad_g4_i12` | 84 | 72 | **50.5x** [44.6x-57.0x] | 0.39 | 20.12 | 0.32 | 18.89 | 0.076 | 1.217 | `OK` |
| `t2_mad_rand_g2_i8` | 34 | 38 | **16.8x** [6.3x-43.9x] | 3.08 | 83.12 | 3.04 | 82.52 | 0.039 | 0.586 | `OK` |
| `t2_mad_rand_g3_i9` | 54 | 54 | **11.0x** [2.1x-46.0x] | 18.83 | 265.73 | 18.57 | 264.80 | 0.068 | 0.854 | `OK` |
| `t3_mkp_200` | 200 | 8 | **7.0x** [5.4x-8.4x] | 23.05 | 185.42 | 22.97 | 184.24 | 0.083 | 1.248 | `OK` |
| `t3_cflp_300` | 300 | 34 | **48.2x** [12.7x-91.6x] | 6.69 | 392.33 | 6.48 | 390.43 | 0.121 | 1.903 | `OK` |
| `t3_lotsizing_504` | 504 | 336 | **3.8x** [2.1x-6.8x] | 82.57 | 238.31 | 82.35 | 234.39 | 0.242 | 3.954 | `OK` |
| `t3_sched_1000` | 1000 | 100 | **15.0x** [6.7x-23.8x] | 8.24 | 144.04 | 7.93 | 137.17 | 0.337 | 5.788 | `OK` |
| `t3_mad_g5_i20` | 145 | 95 | **36.0x** [27.7x-57.5x] | 0.84 | 29.69 | 0.61 | 27.66 | 0.272 | 1.934 | `OK` |
| `t3_mad_g6_i30` | 234 | 120 | **22.0x** [14.1x-28.0x] | 1.26 | 30.32 | 0.89 | 26.93 | 0.378 | 3.319 | `OK` |
| `t3_mad_g10_i100` | 1090 | 250 | **9.2x** [1.7x-19.0x] | 8.94 | 108.86 | 7.93 | 94.11 | 1.289 | 15.301 | `OK` |
| `t3_mad_g4_i1000` | 4036 | 1060 | **16.1x** [6.9x-38.1x] | 38.30 | 630.61 | 31.17 | 561.40 | 4.738 | 67.460 | `OK` |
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
- **Negative controls** (`n + m < 32`, no AVX2 kernel can run): 6 of 8 have a 95% interval excluding 1. Observed shifts on these micro-models reflect binary code layout and run-to-run variance under `GOEXPERIMENT=simd`, not vector execution.
- **Instances where AVX2 can run**: 0 faster, 15 slower, 8 with no detectable effect, out of 23.
<!-- END GENERATED:SIMD_SUMMARY -->

<!-- BEGIN GENERATED:SIMD_EFFECT_TABLE -->
| Problem ID | `n + m` | AVX2 `Dot64`/`Axpy64` reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `t1_std_lp` | 6 | no (control) | identical source | 0.74x [0.53x-1.05x] | 0.004 | 0.005 | 11 |
| `t1_std_lp_max` | 6 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.63x [0.44x-0.91x] | 0.003 | 0.004 | 11 |
| `t1_std_mip` | 6 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.71x [0.65x-0.77x] | 0.005 | 0.006 | 11 |
| `t1_mip_float_obj` | 6 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.56x [1.17x-2.08x] | 0.007 | 0.004 | 11 |
| `t1_whiskas` | 11 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.16x [1.03x-1.31x] | 0.007 | 0.006 | 11 |
| `t1_furniture` | 5 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.25x [1.15x-1.35x] | 0.026 | 0.018 | 11 |
| `t1_knapsack_12` | 15 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.12x [1.07x-1.17x] | 0.115 | 0.103 | 11 |
| `t1_infeasible_mip` | 3 | no (control) | identical source | 1.59x [0.88x-2.88x] | 0.000 | 0.000 | 11 |
| `t1_mad_g2_i4` | 60 | possible | no detectable effect | 1.04x [0.97x-1.10x] | 0.048 | 0.045 | 11 |
| `t1_mad_rand_g2_i4` | 60 | possible | SIMD slower | 0.90x [0.85x-0.96x] | 0.467 | 0.598 | 11 |
| `t2_mkp_30` | 36 | possible | no detectable effect | 1.03x [0.95x-1.11x] | 2.400 | 2.423 | 11 |
| `t2_mkp_50` | 58 | possible | no detectable effect | 1.02x [0.95x-1.10x] | 5.267 | 5.116 | 11 |
| `t2_cflp_36` | 47 | possible | no detectable effect | 1.01x [0.99x-1.02x] | 0.154 | 0.157 | 11 |
| `t2_cflp_49` | 62 | possible | no detectable effect | 1.19x [0.95x-1.49x] | 0.360 | 0.327 | 11 |
| `t2_gap_45` | 58 | possible | no detectable effect | 0.95x [0.89x-1.01x] | 0.879 | 0.984 | 11 |
| `t2_lotsizing_48` | 80 | possible | no detectable effect | 0.98x [0.94x-1.02x] | 3.584 | 3.520 | 11 |
| `t2_binpack_44` | 58 | possible | no detectable effect | 1.02x [0.89x-1.16x] | 1.063 | 1.168 | 11 |
| `t2_setcover_50` | 70 | possible | SIMD slower | 0.51x [0.47x-0.55x] | 0.146 | 0.303 | 11 |
| `t2_mad_g2_i8` | 72 | possible | SIMD slower | 0.46x [0.43x-0.48x] | 0.142 | 0.307 | 11 |
| `t2_mad_g3_i9` | 108 | possible | SIMD slower | 0.72x [0.65x-0.80x] | 0.179 | 0.233 | 11 |
| `t2_mad_g4_i12` | 156 | possible | SIMD slower | 0.50x [0.47x-0.53x] | 0.316 | 0.631 | 11 |
| `t2_mad_rand_g2_i8` | 72 | possible | SIMD slower | 0.52x [0.51x-0.53x] | 3.044 | 5.936 | 11 |
| `t2_mad_rand_g3_i9` | 108 | possible | SIMD slower | 0.55x [0.54x-0.56x] | 18.570 | 32.851 | 11 |
| `t3_mkp_200` | 208 | possible | SIMD slower | 0.59x [0.55x-0.63x] | 22.966 | 39.435 | 5 |
| `t3_cflp_300` | 334 | possible | SIMD slower | 0.39x [0.34x-0.45x] | 6.478 | 16.824 | 5 |
| `t3_lotsizing_504` | 840 | possible | SIMD slower | 0.49x [0.46x-0.52x] | 82.348 | 183.547 | 5 |
| `t3_sched_1000` | 1100 | possible | SIMD slower | 0.52x [0.47x-0.58x] | 7.931 | 16.431 | 5 |
| `t3_mad_g5_i20` | 240 | possible | SIMD slower | 0.75x [0.60x-0.93x] | 0.610 | 0.773 | 5 |
| `t3_mad_g6_i30` | 354 | possible | SIMD slower | 0.60x [0.51x-0.69x] | 0.888 | 1.466 | 5 |
| `t3_mad_g10_i100` | 1340 | possible | SIMD slower | 0.50x [0.39x-0.63x] | 7.929 | 17.654 | 5 |
| `t3_mad_g4_i1000` | 5096 | possible | SIMD slower | 0.58x [0.54x-0.61x] | 31.173 | 51.949 | 5 |
<!-- END GENERATED:SIMD_EFFECT_TABLE -->

---

## 6. Full Corpus Solver-Core Checkpoint Progression

<!-- BEGIN GENERATED:FULL_CHECKPOINT_TABLE -->
| Problem ID | CP7 Full (ms / nodes / cuts) | CP6 +Cuts (ms / nodes / cuts) | CP5 +Presolve (ms / nodes) | CP4 Base (ms / nodes) | Root LP (ms) | Trial 0 Obj | Root LP Obj |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `t1_std_lp` | **0.00** (1 / 0) | 0.00 (1 / 0) | 0.00 (1) | 0.00 (1) | 0.002 | 54.00 | 54.00 |
| `t1_std_lp_max` | **0.00** (1 / 0) | 0.00 (1 / 0) | 0.00 (1) | 0.00 (1) | 0.002 | 80.00 | 80.00 |
| `t1_std_mip` | **0.00** (1 / 0) | 0.00 (1 / 0) | 0.00 (1) | 0.01 (3) | 0.002 | 64.00 | 58.00 |
| `t1_mip_float_obj` | **0.01** (1 / 0) | 0.01 (1 / 0) | 0.01 (1) | 0.01 (3) | 0.003 | 64.95 | 58.90 |
| `t1_whiskas` | **0.01** (1 / 0) | 0.01 (1 / 0) | 0.01 (1) | 0.01 (1) | 0.005 | 0.52 | 0.52 |
| `t1_furniture` | **0.03** (1 / 0) | 0.01 (1 / 0) | 0.02 (1) | 0.02 (1) | 0.003 | 1075.00 | 1075.00 |
| `t1_knapsack_12` | **0.12** (1 / 8) | 0.12 (2 / 8) | 0.19 (18) | 0.27 (35) | 0.010 | 513.24 | 578.65 |
| `t1_infeasible_mip` | **0.00** (0 / 0) | 0.00 (0 / 0) | 0.00 (0) | 0.00 (0) | 0.001 | 0.00 | 1.50 |
| `t1_mad_g2_i4` | **0.05** (1 / 0) | 0.04 (1 / 0) | 0.05 (1) | 0.53 (4) | 0.086 | 2400.00 | 2400.00 |
| `t1_mad_rand_g2_i4` | **0.47** (2 / 0) | 0.60 (12 / 0) | 0.58 (12) | 0.83 (109) | 0.109 | 4601.00 | 4257.00 |
| `t2_mkp_30` | **2.40** (5 / 9) | 3.30 (40 / 9) | 1.20 (51) | 1.09 (61) | 0.029 | 1917.24 | 1966.92 |
| `t2_mkp_50` | **5.27** (1 / 4) | 15.17 (2 / 4) | 5.87 (118) | 5.42 (111) | 0.045 | 2620.01 | 2648.37 |
| `t2_cflp_36` | **0.15** (1 / 2) | 0.24 (3 / 2) | 0.18 (7) | 0.18 (7) | 0.027 | 801.17 | 781.97 |
| `t2_cflp_49` | **0.36** (1 / 10) | 0.63 (4 / 10) | 0.32 (9) | 0.30 (9) | 0.036 | 909.02 | 827.30 |
| `t2_gap_45` | **0.88** (1 / 9) | 0.44 (1 / 9) | 1.81 (41) | 2.40 (60) | 0.030 | 195.18 | 178.04 |
| `t2_lotsizing_48` | **3.58** (2 / 37) | 7.32 (25 / 37) | 3.36 (162) | 3.76 (199) | 0.064 | 2245.81 | 2052.34 |
| `t2_binpack_44` | **1.06** (2 / 6) | 1.58 (5 / 6) | 10.01 (772) | 29.91 (1941) | 0.029 | 30.32 | 29.30 |
| `t2_setcover_50` | **0.15** (1 / 6) | 0.39 (2 / 6) | 0.69 (6) | 0.66 (6) | 0.032 | 58.10 | 56.84 |
| `t2_mad_g2_i8` | **0.14** (1 / 0) | 0.95 (8 / 0) | 0.79 (8) | 0.78 (9) | 0.107 | 2400.00 | 2400.00 |
| `t2_mad_g3_i9` | **0.18** (1 / 0) | 0.15 (2 / 0) | 0.14 (2) | 2.86 (13) | 0.254 | 4800.00 | 4800.00 |
| `t2_mad_g4_i12` | **0.32** (1 / 0) | 3.52 (22 / 0) | 3.24 (22) | 5.55 (23) | 0.379 | 8000.00 | 8000.00 |
| `t2_mad_rand_g2_i8` | **3.04** (43 / 0) | 3.17 (112 / 0) | 3.12 (112) | 4.10 (45) | 0.166 | 5975.00 | 5894.00 |
| `t2_mad_rand_g3_i9` | **18.57** (196 / 0) | 33.12 (188 / 0) | 34.17 (188) | 87.05 (682) | 0.291 | 7720.00 | 6060.00 |
| `t3_mkp_200` | **22.97** (250 / 14) | 110.87 (1135 / 16) | 227.83 (5000, `NodeLimit`) | 212.30 (5000, `NodeLimit`) | 0.132 | 12906.80 | 12955.46 |
| `t3_cflp_300` | **6.48** (1 / 28) | 19.58 (54 / 34) | 9.40 (116) | 9.36 (118) | 0.191 | 2187.30 | 2081.53 |
| `t3_lotsizing_504` | **82.35** (2 / 206) | 122.44 (376 / 206) | 250.08 (2760, `TimeLimit`) | 250.04 (2858, `TimeLimit`) | 0.759 | 13120.44 | 10518.99 |
| `t3_sched_1000` | **7.93** (31 / 55) | 28.05 (87 / 53) | 250.03 (1695, `TimeLimit`) | 250.05 (1708, `TimeLimit`) | 0.231 | 46818.28 | 46971.09 |
| `t3_mad_g5_i20` | **0.61** (1 / 0) | 3.30 (17 / 0) | 2.89 (17) | 0.55 (1) | 0.666 | 12000.00 | 12000.00 |
| `t3_mad_g6_i30` | **0.89** (1 / 0) | 9.58 (58 / 0) | 8.56 (58) | 14.39 (74) | 1.622 | 16800.00 | 16800.00 |
| `t3_mad_g10_i100` | **7.93** (2 / 0) | 24.39 (25 / 0) | 20.29 (25) | 250.32 (153, `TimeLimit`) | 2.677 | 88000.00 | 88000.00 |
| `t3_mad_g4_i1000` | **31.17** (1 / 0) | 33.57 (2 / 0) | 32.06 (2) | 250.59 (9, `TimeLimit`) | 59.310 | 208000.00 | 208000.00 |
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
| Tier 1: Micro/Small (`N <= 32`) | 6 (66) | **1.55x** [1.27x-1.89x] | 1.55x | 5.01x | 0.212 (0.0189) | 0.320 (0.0296) | 1.60x [0.84x-2.79x] |
| Tier 2: Medium / Target p90 (`64 <= N <= 256`) | 9 (99) | **2.88x** [1.81x-4.56x] | 2.88x | 2.86x | 9.320 (0.822) | 32.590 (2.948) | 2.50x [0.99x-15.94x] |
| Tier 3: Large Tail (`500 <= N <= 2000`) | 7 (35) | **2.66x** [1.75x-4.04x] | 2.66x | 3.66x | 252.896 (49.820) | 940.394 (188.859) | 2.46x [1.33x-5.67x] |
| Square families ($m = n$) | 16 (146) | **2.67x** [1.99x-3.59x] | 2.63x | 3.89x | 257.333 (49.749) | 962.490 (189.898) | 2.23x [0.84x-15.94x] |
| Rectangular families ($m \neq n$, wide and tall) | 6 (54) | **1.72x** [1.30x-2.28x] | 1.63x | 2.94x | 5.096 (0.913) | 10.814 (1.938) | 1.83x [0.99x-2.50x] |
| Degenerate / structured (ties, rank-1, geometric, sparse) | 7 (65) | **2.24x** [1.14x-4.39x] | 2.38x | 2.86x | 36.725 (6.392) | 64.736 (10.960) | 1.84x [0.84x-15.94x] |
| **All 22 synthetic LSAP families** | 22 (200) | **2.37x** [1.88x-2.99x] | 2.31x | 3.60x | 262.429 (50.661) | 973.304 (191.836) | 1.97x [0.84x-15.94x] |
<!-- END GENERATED:ASSIGN_TIER_SUMMARY_TABLE -->

### 7.2 Full 22-Family LSAP Pipeline Comparison

<!-- BEGIN GENERATED:ASSIGN_PIPELINE_TABLE -->
| Problem ID | Shape ($m \times n$) | Family | Paired `SciPy Solve / goblin` | GoSolve Med (ms) | SciPySolve Med (ms) | GoTotal Med (ms) | SciPyTotal Med (ms) | Go Solve Mean $\pm$ SD (ms) | SciPy Solve Mean $\pm$ SD (ms) | Trial 0 Obj | Parity |
| :--- | :---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `a1_canon_4x4` | $4 \times 4$ | `canonical` | **2.03x** | 0.0004 | 0.0009 | 0.0005 | 0.0111 | $0.0005 \pm 0.0001$ | $0.0010 \pm 0.0002$ | 275.00 | `OK` |
| `a1_unif_10x10` | $10 \times 10$ | `uniform` | **1.54x** | 0.0016 | 0.0024 | 0.0018 | 0.0105 | $0.0016 \pm 0.0003$ | $0.0024 \pm 0.0005$ | 18107.93 | `OK` |
| `a1_ties_20x20` | $20 \times 20$ | `integer_ties` | **1.67x** | 0.0035 | 0.0064 | 0.0045 | 0.0154 | $0.0038 \pm 0.0014$ | $0.0062 \pm 0.0016$ | 4.00 | `OK` |
| `a1_wide_16x32` | $16 \times 32$ | `wide` | **1.21x** | 0.0036 | 0.0041 | 0.0045 | 0.0143 | $0.0033 \pm 0.0006$ | $0.0040 \pm 0.0009$ | 5044.66 | `OK` |
| `a1_tall_32x16` | $32 \times 16$ | `tall` | **1.29x** | 0.0035 | 0.0045 | 0.0045 | 0.0152 | $0.0036 \pm 0.0007$ | $0.0046 \pm 0.0008$ | 2840.65 | `OK` |
| `a1_sparse_24x24` | $24 \times 24$ | `sparse` | **1.69x** | 0.0062 | 0.0112 | 0.0102 | 0.0330 | $0.0065 \pm 0.0018$ | $0.0109 \pm 0.0018$ | 2261.00 | `OK` |
| `a2_unif_64x64` | $64 \times 64$ | `uniform` | **2.65x** | 0.0290 | 0.0693 | 0.0357 | 0.0956 | $0.0266 \pm 0.0066$ | $0.0687 \pm 0.0105$ | 16825.55 | `OK` |
| `a2_unif_100x100` | $100 \times 100$ | `uniform` | **2.96x** | 0.0553 | 0.172 | 0.0848 | 0.221 | $0.0605 \pm 0.0158$ | $0.176 \pm 0.0257$ | 15794.03 | `OK` |
| `a2_ties_100x100` | $100 \times 100$ | `integer_ties` | **2.10x** | 0.0479 | 0.0934 | 0.0704 | 0.142 | $0.0457 \pm 0.0043$ | $0.0966 \pm 0.0142$ | 1.00 | `OK` |
| `a2_geom_100x100` | $100 \times 100$ | `geometric` | **1.61x** | 0.142 | 0.218 | 0.173 | 0.257 | $0.148 \pm 0.0475$ | $0.233 \pm 0.0436$ | 610058.93 | `OK` |
| `a2_rank1_100x100` | $100 \times 100$ | `rank1` | **11.51x** | 0.0607 | 0.684 | 0.0810 | 0.759 | $0.0602 \pm 0.0084$ | $0.686 \pm 0.0232$ | 20173201.47 | `OK` |
| `a2_wide_80x200` | $80 \times 200$ | `wide` | **1.78x** | 0.0370 | 0.0692 | 0.0713 | 0.143 | $0.0403 \pm 0.0081$ | $0.0713 \pm 0.0082$ | 3410.92 | `OK` |
| `a2_tall_200x80` | $200 \times 80$ | `tall` | **1.90x** | 0.0397 | 0.0794 | 0.0707 | 0.154 | $0.0430 \pm 0.0100$ | $0.0806 \pm 0.0087$ | 4329.48 | `OK` |
| `a2_max_128x128` | $128 \times 128$ | `maximize` | **3.47x** | 0.0813 | 0.292 | 0.107 | 0.371 | $0.0840 \pm 0.0135$ | $0.290 \pm 0.0306$ | 1233885.41 | `OK` |
| `a2_unif_256x256` | $256 \times 256$ | `uniform` | **3.75x** | 0.330 | 1.270 | 0.456 | 1.681 | $0.339 \pm 0.0583$ | $1.261 \pm 0.120$ | 14858.73 | `OK` |
| `a3_unif_500x500` | $500 \times 500$ | `uniform` | **4.02x** | 1.240 | 5.182 | 1.611 | 8.018 | $1.324 \pm 0.197$ | $5.293 \pm 0.395$ | 16720.22 | `OK` |
| `a3_ties_500x500` | $500 \times 500$ | `integer_ties` | **1.62x** | 0.888 | 1.483 | 1.477 | 4.245 | $0.921 \pm 0.0982$ | $1.484 \pm 0.0533$ | 0.00 | `OK` |
| `a3_geom_500x500` | $500 \times 500$ | `geometric` | **1.60x** | 5.244 | 8.465 | 5.467 | 9.425 | $5.842 \pm 2.088$ | $9.192 \pm 2.668$ | 1396753.69 | `OK` |
| `a3_wide_250x1000` | $250 \times 1000$ | `wide` | **2.35x** | 0.372 | 0.820 | 0.754 | 3.782 | $0.357 \pm 0.0318$ | $0.838 \pm 0.0578$ | 2515.07 | `OK` |
| `a3_tall_1000x250` | $1000 \times 250$ | `tall` | **2.10x** | 0.457 | 0.961 | 0.869 | 3.918 | $0.464 \pm 0.0251$ | $0.972 \pm 0.0314$ | 2394.37 | `OK` |
| `a3_unif_1000x1000` | $1000 \times 1000$ | `uniform` | **4.61x** | 6.116 | 28.038 | 7.893 | 38.799 | $6.180 \pm 0.405$ | $28.499 \pm 2.292$ | 16203.23 | `OK` |
| `a3_unif_2000x2000` | $2000 \times 2000$ | `uniform` | **4.02x** | 35.503 | 143.910 | 44.676 | 193.767 | $35.491 \pm 4.561$ | $141.801 \pm 8.385$ | 16450.52 | `OK` |
<!-- END GENERATED:ASSIGN_PIPELINE_TABLE -->

### 7.3 LSAP Scalar vs. `GOEXPERIMENT=simd`

In [`assign/solver.go`](../assign/solver.go), [`simd.AllAbsLE64With`](../internal/simd/kernels_amd64.go) and [`simd.ValidateAndNegate64With`](../internal/simd/assign_amd64.go) validate finite cost bounds via AVX2 checks whenever `len(cost) >= 32` (while the fused `colReduceValidateSquare` fast path skips `AllAbsLE64With` on finite square `Minimize` matrices and dispatches `ColReduceValidateRows64With` only for $n \ge 32$), [`simd.Transpose64With`](../internal/simd/assign_amd64.go) handles tall transposes with $\text{rows} \ge 8$ and $\text{cols} \ge 8$, [`simd.MinReducedSkip64With`](../internal/simd/assign_amd64.go) accelerates reduction-transfer slack scans in `preprocessSquareJV` ($n \ge 32$), [`simd.Min2ReducedRow64With`](../internal/simd/kernels_amd64.go) accelerates first/second reduced-minimum scans in `preprocessRectangularBV` and `augmentingRowReduction` at `minAVX2Min2Len = 256` (`minAVX512Min2Len = 128`), and [`simd.InitReducedRow64With`](../internal/simd/kernels_amd64.go) runs on a slice of length $\max(m, n) \ge 32$ at the start of each Dijkstra augmentation. All vector kernels clean upper `YMM` state via `StoreArray` + `ClearAVXUpperBits()` (`VZEROUPPER`) before scalar operations; exact per-family verdicts appear in the generated table below.

<!-- BEGIN GENERATED:ASSIGN_SIMD_SUMMARY -->
- **Negative controls** (`max(rows, cols) < 32` with no `>= 8x8` tall transpose and either fused square `Minimize` non-sparse path or `rows * cols < 32`, so no AVX2 kernel runs): 2 of 3 have a 95% interval excluding 1.
- **Instances where AVX2 kernels run** (`max(rows, cols) >= 32`, tall `rows > cols` with `>= 8x8`, or fallback `AllAbsLE64`/`ValidateAndNegate64` at `rows * cols >= 32`): 18 faster, 1 slower, 0 with no detectable effect, out of 19.
<!-- END GENERATED:ASSIGN_SIMD_SUMMARY -->

<!-- BEGIN GENERATED:ASSIGN_SIMD_TABLE -->
| Problem ID | Shape ($m \times n$) | `max(m, n)` | AVX2 kernels reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | :---: | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `a1_canon_4x4` | $4 \times 4$ | 4 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.94x [0.90x-0.99x] | 0.0004 | 0.0005 | 11 |
| `a1_unif_10x10` | $10 \times 10$ | 10 | no (control) | identical source | 0.99x [0.96x-1.02x] | 0.0016 | 0.0016 | 11 |
| `a1_ties_20x20` | $20 \times 20$ | 20 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.94x [0.92x-0.96x] | 0.0035 | 0.0038 | 11 |
| `a1_wide_16x32` | $16 \times 32$ | 32 | possible | SIMD faster | 1.03x [1.00x-1.07x] | 0.0036 | 0.0033 | 11 |
| `a1_tall_32x16` | $32 \times 16$ | 32 | possible | SIMD faster | 1.10x [1.04x-1.16x] | 0.0035 | 0.0035 | 11 |
| `a1_sparse_24x24` | $24 \times 24$ | 24 | possible | SIMD slower | 0.92x [0.89x-0.95x] | 0.0062 | 0.0065 | 11 |
| `a2_unif_64x64` | $64 \times 64$ | 64 | possible | SIMD faster | 1.24x [1.20x-1.29x] | 0.0290 | 0.0229 | 11 |
| `a2_unif_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.28x [1.19x-1.37x] | 0.0553 | 0.0424 | 11 |
| `a2_ties_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.59x [1.54x-1.64x] | 0.0479 | 0.0307 | 11 |
| `a2_geom_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.62x [1.57x-1.68x] | 0.142 | 0.0886 | 11 |
| `a2_rank1_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.25x [1.16x-1.34x] | 0.0607 | 0.0494 | 11 |
| `a2_wide_80x200` | $80 \times 200$ | 200 | possible | SIMD faster | 1.31x [1.29x-1.34x] | 0.0370 | 0.0278 | 11 |
| `a2_tall_200x80` | $200 \times 80$ | 200 | possible | SIMD faster | 1.32x [1.26x-1.38x] | 0.0397 | 0.0305 | 11 |
| `a2_max_128x128` | $128 \times 128$ | 128 | possible | SIMD faster | 1.37x [1.31x-1.43x] | 0.0813 | 0.0585 | 11 |
| `a2_unif_256x256` | $256 \times 256$ | 256 | possible | SIMD faster | 1.50x [1.37x-1.65x] | 0.330 | 0.226 | 11 |
| `a3_unif_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 1.67x [1.60x-1.75x] | 1.240 | 0.753 | 5 |
| `a3_ties_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.48x [2.42x-2.55x] | 0.888 | 0.366 | 5 |
| `a3_geom_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.52x [2.37x-2.68x] | 5.244 | 2.021 | 5 |
| `a3_wide_250x1000` | $250 \times 1000$ | 1000 | possible | SIMD faster | 1.81x [1.71x-1.91x] | 0.372 | 0.206 | 5 |
| `a3_tall_1000x250` | $1000 \times 250$ | 1000 | possible | SIMD faster | 1.51x [1.16x-1.95x] | 0.457 | 0.297 | 5 |
| `a3_unif_1000x1000` | $1000 \times 1000$ | 1000 | possible | SIMD faster | 1.61x [1.46x-1.78x] | 6.116 | 3.785 | 5 |
| `a3_unif_2000x2000` | $2000 \times 2000$ | 2000 | possible | SIMD faster | 1.41x [1.36x-1.45x] | 35.503 | 24.956 | 5 |
<!-- END GENERATED:ASSIGN_SIMD_TABLE -->

---

## 8. Production Binary Footprint and Linker Dead-Code Elimination

The `goblin-bench -binary-size` mode compiles four standalone `CGO_ENABLED=0` programs in an isolated temporary module against the live workspace across both default `go build` and `GOEXPERIMENT=simd`, saving compiled artifact sizes and `go tool nm -size` symbol counts to `bench/results/goblin_binary_size.json`. [`ValidateBinarySizeTelemetry`](../bench/docgen.go) rejects the telemetry bundle if `assign_default` links any `math/big`, `encoding/json`, `VIPR`, or `Certif` symbols, if `goblin_default` links any `encoding/json`, `VIPR`, or `Certif` symbols, or if any profile links `encoding/json`:

<!-- BEGIN GENERATED:BINARY_SIZE_TABLE -->
| Profile | Default Raw / Stripped (KiB) | `GOEXPERIMENT=simd` Raw / Stripped (KiB) | Stripped Delta vs. Default | `goblin` Text (KiB) | `math/big` Syms | `encoding/json` Syms | `VIPR` Syms | `Certif` Syms |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `assign` default (`LinearSum` + `SolveInto`) | 2922.7 / **1836.2** | 2951.8 / **1896.2** | baseline | 118.7 | `0` | `0` | `0` | `0` |
| `assign` certified (`+ assign.WithCertified(true)`) | 3052.3 / **1920.2** | 3075.3 / **1980.2** | +84.0 KiB (+4.6%) | 178.1 | `0` | `0` | `0` | `17` |
| `goblin` default (`Model.Solve`, `DefaultOptions`) | 6060.5 / **3868.2** | 5936.6 / **3888.2** | baseline | 1224.9 | `131` | `0` | `0` | `0` |
| `goblin` certified + VIPR (`+ WithCertified + WithVIPRTrace`) | 7656.5 / **4940.2** | 7488.5 / **4960.2** | +1072.0 KiB (+27.7%) | 1870.0 | `151` | `0` | `241` | `21` |
<!-- END GENERATED:BINARY_SIZE_TABLE -->

---

## 9. Pure-Go vs. In-Process C++ CBC Performance Analysis

Comparing isolated unpresolved `Root LP` timings, paired trial ratios, and solver-core checkpoints (`CP5 +Presolve`, `CP6 +Cuts`, `CP7 Full`) between `BackendGo` and in-process `BackendCBC` (`c1c171ec`) removes Python MPS formatting and OS process-spawn overhead across all 31 synthetic families and highlights four structural trade-offs on large degenerate LPs and heavy-tail branch-and-cut models:

<!-- BEGIN GENERATED:CBC_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `BackendCBC / BackendGo` Total [Clustered 95% CI] | Equal-Family `BackendCBC / BackendGo` Solve [Clustered 95% CI] | `BackendGo` Trial (Med) Sum (ms) | `BackendCBC` Trial (Med) Sum (ms) | Per-Instance `CBC / Go` Total Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Micro-models (`N <= 26`) | 10 (110) | **19.21x** [8.50x-43.39x] | **36.12x** [12.60x-103.50x] | 9.2 (0.8) | 145.9 (13.6) | 15.90x [2.03x-127.40x] |
| Tier 2: Medium MILPs (`30 <= N <= 84`) | 13 (143) | **5.31x** [3.87x-7.28x] | **5.87x** [4.09x-8.44x] | 550.0 (36.9) | 1681.0 (151.4) | 5.51x [0.55x-42.82x] |
| Tier 3: Large MILPs (`145 <= N <= 4036`) | 8 (40) | **3.71x** [2.09x-6.60x] | **4.16x** [2.25x-7.69x] | 908.6 (169.9) | 3237.5 (671.4) | 3.48x [0.39x-16.12x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **4.53x** [3.07x-6.67x] | **4.74x** [3.12x-7.21x] | 1121.6 (156.6) | 2895.1 (381.5) | 5.00x [0.55x-42.82x] |
| All 31 synthetic families | 31 (293) | **7.33x** [5.00x-10.74x] | **9.66x** [5.91x-15.78x] | 1467.8 (207.6) | 5064.3 (836.4) | 6.74x [0.39x-127.40x] |
<!-- END GENERATED:CBC_SUMMARY_TABLE -->

### 9.1 MAD Group-Item Allocation (`BackendGo` vs. `BackendCBC` and `COIN-OR CLP`)

The 11 MAD corpus families ($N = G(I + T + 3)$ variables, $M = G(2T + 3) + I$ constraints) separate solver behavior into three scaling regimes:

<!-- BEGIN GENERATED:MAD_CBC_GAP_TABLE -->
| Problem ID | $G \times I$ ($N \times M$) | Paired `Go / CBC` | Go Total Med (ms) | CBC Total Med (ms) | Root LP (`Go / CBC`) | Go Solve (ms / nodes / iters) | CBC Solve (ms / nodes / iters) | Go Root LP (ms / iters) | CBC Root LP (ms / iters) |
| :--- | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `t1_mad_g2_i4` | $2 \times 4$ ($26 \times 34$) | **0.07x** | 0.07 | 1.08 | 0.61x | 0.05 (1 / 19) | 1.04 (0 / 0) | 0.086 (28) | 0.141 (19) |
| `t1_mad_rand_g2_i4` | $2 \times 4$ ($26 \times 34$) | **0.07x** | 0.49 | 7.08 | 0.73x | 0.47 (2 / 72) | 7.05 (14 / 44) | 0.109 (30) | 0.150 (18) |
| `t2_mad_g2_i8` | $2 \times 8$ ($34 \times 38$) | **0.15x** | 0.18 | 1.21 | 0.71x | 0.14 (1 / 26) | 1.17 (0 / 0) | 0.107 (33) | 0.150 (21) |
| `t2_mad_g3_i9` | $3 \times 9$ ($54 \times 54$) | **0.17x** | 0.29 | 1.59 | 0.96x | 0.18 (1 / 40) | 1.53 (0 / 0) | 0.254 (58) | 0.263 (40) |
| `t2_mad_g4_i12` | $4 \times 12$ ($84 \times 72$) | **0.18x** | 0.39 | 1.94 | 0.92x | 0.32 (1 / 51) | 1.85 (0 / 0) | 0.379 (80) | 0.411 (63) |
| `t2_mad_rand_g2_i8` | $2 \times 8$ ($34 \times 38$) | **0.32x** | 3.08 | 10.93 | 1.04x | 3.04 (43 / 483) | 10.88 (28 / 146) | 0.166 (38) | 0.161 (24) |
| `t2_mad_rand_g3_i9` | $3 \times 9$ ($54 \times 54$) | **0.33x** | 18.83 | 77.27 | 0.98x | 18.57 (196 / 2289) | 77.20 (350 / 1352) | 0.291 (65) | 0.296 (54) |
| `t3_mad_g5_i20` | $5 \times 20$ ($145 \times 95$) | **0.15x** | 0.84 | 6.08 | 1.02x | 0.61 (1 / 75) | 5.94 (0 / 0) | 0.666 (91) | 0.653 (94) |
| `t3_mad_g6_i30` | $6 \times 30$ ($234 \times 120$) | **0.36x** | 1.26 | 3.88 | 1.45x | 0.89 (1 / 98) | 3.66 (0 / 0) | 1.622 (244) | 1.122 (149) |
| `t3_mad_g10_i100` | $10 \times 100$ ($1090 \times 250$) | **0.46x** | 8.94 | 26.18 | 0.70x | 7.93 (2 / 377) | 24.95 (0 / 0) | 2.677 (224) | 3.808 (319) |
| `t3_mad_g4_i1000` | $4 \times 1000$ ($4036 \times 1060$) | **0.15x** | 38.30 | 400.40 | 0.97x | 31.17 (1 / 2439) | 393.05 (0 / 0) | 59.310 (1900) | 61.086 (3128) |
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
| `t3_mkp_200` | $200 \times 8$ | **0.56x** | $24.28 \pm 13.26$ | $40.16 \pm 18.99$ | 22.97 (250 / 2860) | 48.95 (154 / 1145) | 110.87 (1135 / 16) | 227.83 (5000, `NodeLimit`) |
| `t2_mkp_50` | $50 \times 8$ | **0.45x** | $7.36 \pm 7.72$ | $12.37 \pm 9.02$ | 5.27 (1 / 20) | 9.80 (0 / 8) | 15.17 (2 / 4) | 5.87 (118) |
| `t2_binpack_44` | $44 \times 14$ | **0.20x** | $1.40 \pm 0.80$ | $6.51 \pm 2.12$ | 1.06 (2 / 43) | 5.98 (0 / 8) | 1.58 (5 / 6) | 10.01 (772) |
| `t3_cflp_300` | $300 \times 34$ | **0.14x** | $8.62 \pm 5.50$ | $56.07 \pm 11.82$ | 6.48 (1 / 119) | 50.52 (18 / 483) | 19.58 (54 / 34) | 9.40 (116) |
| `t3_lotsizing_504` | $504 \times 336$ | **0.68x** | $72.50 \pm 47.14$ | $94.43 \pm 57.83$ | 82.35 (2 / 1351) | 73.08 (10 / 377) | 122.44 (376 / 206) | 250.08 (2760, `TimeLimit`) |
| `t3_sched_1000` | $1000 \times 100$ | **0.15x** | $10.79 \pm 6.31$ | $63.37 \pm 5.15$ | 7.93 (31 / 917) | 61.53 (0 / 76) | 28.05 (87 / 53) | 250.03 (1695, `TimeLimit`) |
<!-- END GENERATED:NON_MAD_CBC_GAP_TABLE -->

<!-- BEGIN GENERATED:NON_MAD_CBC_NOTES -->
- **Bin-packing tail behavior on `t2_binpack_44`**: pure-Go `BackendGo` ($1.40 \pm 0.80$ ms mean, 1.08 ms median) leads in-process `BackendCBC` ($6.51 \pm 2.12$ ms mean, 6.00 ms median) with a **5.11x** `BackendCBC / BackendGo` geometric-mean speedup (`Go / CBC = 0.20x`), running slower on 0 of 11 trials (peaking at 3.06 ms vs. 11.78 ms), with `CP5 +Presolve` at 10.01 ms vs. `CP6 +Cuts` at 1.58 ms.
<!-- END GENERATED:NON_MAD_CBC_NOTES -->
- **Bounded node budget on `coinor_capplan1`**: on the largest held-out public MILP in `testdata/public/manifest.json` (`coinor_capplan1`, 2,172 variables and 726 constraints), [`public_benchmarks_test.go`](../public_benchmarks_test.go) runs `BackendGo` under a bounded 25-node budget with cuts and heuristics disabled (`WithCuts(false)`, `WithHeuristics(false)`, `WithMaxNodes(25)`) to verify a valid global dual lower bound at `StatusNodeLimit`, whereas in-process `BackendCBC` solves the same instance to `StatusOptimal` without node, cut, or heuristic caps.

---

## 10. Reproducing Benchmarks and Syncing Documentation

Run all commands from the `goblin/` repository root on a quiet host so that all eleven telemetry files record uniform `git_commit`, `source_fingerprint`, and `uname_release`:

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

# 6. Warm-state SciPy, goblin/assign, binary-size, combinatorial MAD, and held-out public benchmarks, pinned to the same core
taskset -c "$CORE" python3 bench/scipy_assign_baseline.py --corpus-dir testdata/assign_corpus --out-json bench/results/scipy_assign_baseline.json
taskset -c "$CORE" "$BIN/goblin-bench-default" -assign -out bench/results/goblin_assign_scalar.json
taskset -c "$CORE" "$BIN/goblin-bench-simd" -assign -out bench/results/goblin_assign_simd.json
taskset -c "$CORE" "$BIN/goblin-bench-default" -binary-size -out bench/results/goblin_binary_size.json
taskset -c "$CORE" "$BIN/goblin-bench-cbc" -mad -out bench/results/goblin_mad.json
CBC_BIN=./third_party/Cbc/dist/bin/cbc taskset -c "$CORE" python3 bench/python_mad_baseline.py --corpus-dir testdata/mad_corpus --goblin-bench "$BIN/goblin-bench-default" --out-json bench/results/python_mad_baseline.json
taskset -c "$CORE" "$BIN/goblin-bench-cbc" -public -out bench/results/goblin_public.json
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
Automated formal inventory across the workspace covers `26` Lean files (`56,812` LOC: `1,400` authored `theorem` and `lemma` declarations, `6,092` kernel `TheoremInfo` entries, and `237` axiom locks), `6` Go certification files (`22,262` LOC) paired with `34` formal and certified test files (`38,042` LOC), and `50` `Fuzz*` targets (`42` default-build across `./...` plus `8` `-tags=cbc`, matching [`scripts/gcp-fuzz/targets.tsv`](../scripts/gcp-fuzz/targets.tsv)).
<!-- END GENERATED:BENCHMARKS_FORMAL_SUMMARY -->

---

## 11. Combinatorial Group-Item Allocation Benchmarks (`Model.Solve` vs. Pure Branch-and-Cut)

The isolated 13-family combinatorial MAD corpus ([`bench/mad_corpus.go`](../bench/mad_corpus.go), manifest in `testdata/mad_corpus/manifest.json`) evaluates default algebraic `Model.Solve` (automatic structural detection routed to `internal/mad`, alongside internal `StrategyDP` and `StrategyBruteForce` breakdowns when DFS states are at most `MaxDFSStates = 250,000`) against 250 ms-capped pure Branch-and-Cut solves (`Model.Solve` with `WithCombinatorialSearch(false)` and `WithMaxNodes(0)` on `BackendGo`, in-process C++ `BackendCBC`, and end-to-end Python `PuLP + CBC` subprocess execution via [`bench/python_mad_baseline.py`](../bench/python_mad_baseline.py)) across 131 randomized trials. Section 3's 31-family LP/MILP suite explicitly passes `WithCombinatorialSearch(false)` so pure Branch-and-Cut telemetry remains un-obfuscated.

- **Corpus structure**: `pmad_base_g10_i2` defines the canonical 10-group, 2-item, 6-period PMAD base instance on Trial 0 (`Objective = 24137`, `Assignment = [6, 9]`), 8 PMAD families span $G \in \{6, 10, 20\}$, $I \in \{4..12\}$, and $\lambda \in \{0.25, 1.0\}$ (`RoundWeight = 6 * lambda`), and 4 `mad_comb_rand_*` families mirror `BuildMADRandom` weights with `DesignatedItems = [I-G..I-1]` and `RoundWeight = 1.0`.
- **Parity and containment**: `CheckMADParity` requires `1e-9` objective parity across default `Model.Solve`, internal `StrategyDP`, and `StrategyBruteForce`, and `[BestBound, Incumbent]` containment plus `1e-5` `StatusOptimal` parity across the 250 ms-capped MILP baselines (`BackendGo`, in-process `BackendCBC`, and Python `PuLP + CBC`).

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Auto Trial (Med) Sum (ms) | DP Trial (Med) Sum (ms) | DFS Trial (Med) Sum (ms) | MILP Go Trial (Med) Sum (ms) [Opt] | In-Process CBC Trial (Med) Sum (ms) [Opt] | Python PuLP+CBC Trial (Med) Sum (ms) [Opt] | Equal-Family `MILP Go / Auto` [95% CI] | Equal-Family `CBC / Auto` [95% CI] | Equal-Family `Python / Auto` [95% CI] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| PMAD base (`G = 10, I = 2`) | 1 (11) | 0.612 (0.0526) | 0.174 (0.0156) | 1.952 (0.175) | 1057.2 (30.6) [8/11] | 1169.7 (102.2) [11/11] | 1727.6 (189.8) [10/11] | **813.8x** | **1749.0x** | **2295.7x** |
| PMAD small & medium (`I <= 10`) | 6 (66) | 168.615 (15.239) | 164.257 (14.811) | 772.487 (70.228) [2/6] | 16223.5 (1501.1) [2/66] | 13980.9 (1261.1) [22/66] | 18522.0 (1718.4) [10/66] | **259.5x** [45.1x-1493.9x] | **209.0x** [48.8x-894.6x] | **298.1x** [52.5x-1692.1x] |
| PMAD large (`I = 12`) | 2 (10) | 542.028 (107.085) | 539.972 (106.635) | skip (>250k) | 2503.3 (500.7) [0/10] | 2551.3 (509.8) [0/10] | 2876.1 (575.7) [0/10] | **5.0x** [0.0x-788.9x] | **5.1x** [0.0x-704.3x] | **5.7x** [0.1x-515.5x] |
| Random-weight MAD controls (`I <= 12`) | 4 (44) | 8.991 (0.775) | 7.398 (0.661) | 561.314 (50.812) | 2785.9 (289.8) [37/44] | 4760.2 (450.6) [33/44] | 6564.7 (682.7) [28/44] | **117.8x** [25.6x-541.8x] | **505.2x** [252.8x-1009.6x] | **980.2x** [355.9x-2699.6x] |
| **All 13 combinatorial MAD families** | 13 (131) | 720.246 (123.151) | 711.800 (122.123) | 1335.753 (121.215) [7/13] | 22570.0 (2322.1) [47/131] | 22462.1 (2323.8) [66/131] | 29690.4 (3166.6) [48/131] | **121.0x** [37.8x-387.1x] | **182.3x** [56.2x-591.1x] | **273.9x** [74.1x-1012.0x] |
<!-- END GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
| Problem ID | $G \times I \times T$ | $\lambda$ | Auto Strategy | Auto Med (ms) | DP Med (ms) | DFS Med (ms) | MILP Go 250 ms | In-Process CBC 250 ms | Python PuLP+CBC 250 ms | Trial 0 Obj | Parity |
| :--- | :---: | ---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `pmad_base_g10_i2` | $10 \times 2 \times 6$ | 1.00 | `DP` | 0.0526 | 0.0156 | 0.175 | 30.58 (8/11 opt) | 102.24 (`Optimal`) | 189.77 (10/11 opt) | 24137.0 | `OK` |
| `pmad_g6_i6_lam025` | $6 \times 6 \times 6$ | 0.25 | `DP` | 0.194 | 0.157 | 52.539 | 250.10 (`TimeLimit`) | 158.95 (`Optimal`) | 277.45 (4/11 opt) | 13259.5 | `OK` |
| `pmad_g6_i10_lam10` | $6 \times 10 \times 6$ | 1.00 | `DP` | 4.868 | 4.763 | skip (>250k) | 250.15 (`TimeLimit`) | 252.61 (`TimeLimit`) | 282.16 (`TimeLimit`) | 14018.0 | `OK` |
| `pmad_g6_i12_lam025` | $6 \times 12 \times 6$ | 0.25 | `DP` | 33.390 | 33.456 | skip (>250k) | 250.17 (`TimeLimit`) | 252.08 (`TimeLimit`) | 275.08 (`TimeLimit`) | 9787.0 | `OK` |
| `pmad_g10_i4_lam025` | $10 \times 4 \times 6$ | 0.25 | `DP` | 0.106 | 0.0571 | 17.689 | 250.12 (2/11 opt) | 84.21 (`Optimal`) | 266.66 (6/11 opt) | 23954.0 | `OK` |
| `pmad_g10_i8_lam10` | $10 \times 8 \times 6$ | 1.00 | `DP` | 1.293 | 1.230 | skip (>250k) | 250.21 (`TimeLimit`) | 254.70 (`TimeLimit`) | 296.41 (`TimeLimit`) | 21928.0 | `OK` |
| `pmad_g10_i10_lam025` | $10 \times 10 \times 6$ | 0.25 | `DP` | 8.260 | 8.153 | skip (>250k) | 250.21 (`TimeLimit`) | 253.25 (`TimeLimit`) | 296.93 (`TimeLimit`) | 22570.0 | `OK` |
| `pmad_g20_i6_lam10` | $20 \times 6 \times 6$ | 1.00 | `DP` | 0.518 | 0.451 | skip (>250k) | 250.29 (`TimeLimit`) | 257.40 (`TimeLimit`) | 298.81 (`TimeLimit`) | 43530.0 | `OK` |
| `pmad_g20_i12_lam10` | $20 \times 12 \times 6$ | 1.00 | `DP` | 73.694 | 73.179 | skip (>250k) | 250.52 (`TimeLimit`) | 257.74 (`TimeLimit`) | 300.59 (`TimeLimit`) | 38256.0 | `OK` |
| `mad_comb_rand_g2_i4` | $2 \times 4 \times 6$ | 0.00 | `BruteForce` | 0.0291 | 0.0064 | 0.0039 | 1.15 (`Optimal`) | 18.95 (`Optimal`) | 59.51 (`Optimal`) | 4601.0 | `OK` |
| `mad_comb_rand_g2_i8` | $2 \times 8 \times 6$ | 0.00 | `BruteForce` | 0.0636 | 0.0534 | 0.0334 | 6.29 (`Optimal`) | 22.61 (`Optimal`) | 78.94 (`Optimal`) | 5975.0 | `OK` |
| `mad_comb_rand_g3_i9` | $3 \times 9 \times 6$ | 0.00 | `DP` | 0.106 | 0.0749 | 0.454 | 32.23 (`Optimal`) | 157.20 (`Optimal`) | 268.51 (5/11 opt) | 7720.0 | `OK` |
| `mad_comb_rand_g4_i12` | $4 \times 12 \times 6$ | 0.00 | `DP` | 0.577 | 0.527 | 50.320 | 250.09 (4/11 opt) | 251.84 (`TimeLimit`) | 275.74 (1/11 opt) | 7905.0 | `OK` |
<!-- END GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->

---

## 12. Held-Out Public Netlib LP, MIPLIB 3.0, and COIN-OR Timing

To benchmark outside the synthetic corpus, `goblin-bench -public` ([`bench/public_corpus.go`](../bench/public_corpus.go), loaded via `LoadPublicManifest`) times all 21 held-out instances in `testdata/public/manifest.json` (14 `Netlib` LPs, 6 MIPLIB 3.0 MILPs, and COIN-OR `coinor_capplan1`) on one pinned core with `WithWorkers(1)` and a uniform 5,000 ms time limit. Each instance compiles once, runs an untimed Go and CBC warmup pair, and then alternates `BackendGo` and in-process `BackendCBC` (`c1c171ec`) in AB/BA order across repeated `SolveCompiled` trials (11 rounds when the warmup pair completes within 100 ms, 5 rounds otherwise). Every entry records median, IQR, min-max spread, and raw per-trial timings in `bench/results/goblin_public.json` (`PublicBenchResult`), and `CheckPublicParity` checks every trial against the manifest reference objective (`1e-5` relative tolerance at `StatusOptimal`, valid dual bound at `StatusTimeLimit`).

### 12.1 Public Corpus Summary

<!-- BEGIN GENERATED:PUBLIC_SUMMARY_TABLE -->
| Workload Subset | Instances (Trials) | Both Optimal | Equal-Instance `CBC / Go` GeoMean [95% CI] | Per-Instance `CBC / Go` Median [Min-Max] | `BackendGo` Med Sum (ms) | `BackendCBC` Med Sum (ms) |
| :--- | ---: | :---: | ---: | ---: | ---: | ---: |
| Netlib LP (`14` held-out LPs) | 14 (154) | 14/14 | **0.90x** [0.62x-1.30x] | 0.87x [0.31x-2.99x] | 26.7 | 13.7 |
| MIPLIB 3.0 MILP (`6` held-out MIPs) | 6 (48) | 6/6 | **1.32x** [0.50x-3.48x] | 1.23x [0.35x-5.28x] | 668.0 | 570.1 |
| **All 20 optimal public instances (Netlib + MIPLIB 3.0)** | 20 (202) | 20/20 | **1.01x** [0.72x-1.42x] | 0.93x [0.31x-5.28x] | 694.7 | 583.8 |
| COIN-OR `capplan1` (`5 s` cap; Go `TimeLimit` vs. CBC `Optimal`) | 1 (5) | 0/1 | n/a (Go `TimeLimit`) | n/a (Go `TimeLimit`) | 5000.6 | 3118.2 |
<!-- END GENERATED:PUBLIC_SUMMARY_TABLE -->

### 12.2 Per-Instance Public Timing and Spread

<!-- BEGIN GENERATED:PUBLIC_TIMING_TABLE -->
| Instance ID | Collection | Type | $N \times M$ | Trials | `BackendGo` Med (IQR) [Min-Max] (ms) | `BackendCBC` Med (IQR) [Min-Max] (ms) | Paired `CBC / Go` [95% CI] | Go Status (Nodes) | Parity |
| :--- | :--- | :---: | ---: | ---: | ---: | ---: | ---: | :--- | :---: |
| `netlib_afiro` | `Netlib LP` | LP | $32 \times 27$ | 11 | 0.041 (0.015) [0.036-0.064] | 0.13 (0.010) [0.13-0.15] | **2.99x** [2.63x-3.40x] | `Optimal` (LP) | `OK` |
| `netlib_sc50a` | `Netlib LP` | LP | $48 \times 49$ | 11 | 0.17 (0.019) [0.15-0.18] | 0.18 (0.015) [0.17-0.20] | **1.10x** [1.02x-1.19x] | `Optimal` (LP) | `OK` |
| `netlib_sc50b` | `Netlib LP` | LP | $48 \times 48$ | 11 | 0.14 (0.017) [0.13-0.33] | 0.20 (0.018) [0.18-0.23] | **1.32x** [1.12x-1.55x] | `Optimal` (LP) | `OK` |
| `netlib_blend` | `Netlib LP` | LP | $83 \times 74$ | 11 | 0.64 (0.011) [0.63-0.65] | 0.62 (0.017) [0.60-0.66] | **0.97x** [0.95x-0.99x] | `Optimal` (LP) | `OK` |
| `netlib_adlittle` | `Netlib LP` | LP | $97 \times 56$ | 11 | 0.56 (0.012) [0.55-0.73] | 0.59 (0.036) [0.58-0.86] | **1.07x** [1.03x-1.11x] | `Optimal` (LP) | `OK` |
| `netlib_share2b` | `Netlib LP` | LP | $79 \times 96$ | 11 | 0.84 (0.006) [0.83-1.06] | 0.74 (0.022) [0.72-0.78] | **0.86x** [0.83x-0.90x] | `Optimal` (LP) | `OK` |
| `netlib_recipe` | `Netlib LP` | LP | $180 \times 91$ | 11 | 0.17 (0.013) [0.14-0.23] | 0.44 (0.015) [0.43-0.46] | **2.62x** [2.36x-2.91x] | `Optimal` (LP) | `OK` |
| `netlib_sc105` | `Netlib LP` | LP | $103 \times 104$ | 11 | 0.48 (0.018) [0.46-0.62] | 0.32 (0.008) [0.31-0.36] | **0.65x** [0.62x-0.69x] | `Optimal` (LP) | `OK` |
| `netlib_stocfor1` | `Netlib LP` | LP | $111 \times 117$ | 11 | 0.67 (0.010) [0.66-0.69] | 0.52 (0.013) [0.51-0.53] | **0.77x** [0.76x-0.78x] | `Optimal` (LP) | `OK` |
| `netlib_israel` | `Netlib LP` | LP | $142 \times 174$ | 11 | 2.09 (0.053) [2.03-2.16] | 1.82 (0.079) [1.77-2.04] | **0.89x** [0.86x-0.91x] | `Optimal` (LP) | `OK` |
| `netlib_lotfi` | `Netlib LP` | LP | $308 \times 153$ | 11 | 2.34 (0.039) [2.32-2.50] | 1.32 (0.049) [1.29-1.37] | **0.56x** [0.55x-0.57x] | `Optimal` (LP) | `OK` |
| `netlib_beaconfd` | `Netlib LP` | LP | $262 \times 173$ | 11 | 1.18 (0.076) [1.15-1.29] | 1.01 (0.055) [0.97-1.19] | **0.85x** [0.81x-0.89x] | `Optimal` (LP) | `OK` |
| `netlib_e226` | `Netlib LP` | LP | $282 \times 223$ | 11 | 8.68 (0.072) [8.64-8.89] | 3.10 (0.13) [2.98-3.15] | **0.35x** [0.34x-0.36x] | `Optimal` (LP) | `OK` |
| `netlib_brandy` | `Netlib LP` | LP | $249 \times 182$ | 11 | 8.73 (0.054) [8.66-8.96] | 2.70 (0.12) [2.59-2.76] | **0.31x** [0.30x-0.31x] | `Optimal` (LP) | `OK` |
| `miplib_lseu` | `MIPLIB 3.0` | MILP | $89 \times 28$ | 5 | 107.5 (0.99) [106.7-108.0] | 91.4 (0.51) [90.8-91.9] | **0.85x** [0.84x-0.86x] | `Optimal` (522) | `OK` |
| `miplib_egout` | `MIPLIB 3.0` | MILP | $141 \times 98$ | 11 | 3.55 (0.052) [3.50-3.88] | 8.16 (0.25) [7.91-8.38] | **2.28x** [2.21x-2.34x] | `Optimal` (2) | `OK` |
| `miplib_p0033` | `MIPLIB 3.0` | MILP | $33 \times 16$ | 11 | 6.49 (0.27) [6.23-6.79] | 9.25 (0.24) [8.95-9.68] | **1.43x** [1.39x-1.48x] | `Optimal` (3) | `OK` |
| `miplib_flugpl` | `MIPLIB 3.0` | MILP | $18 \times 18$ | 11 | 7.49 (0.32) [7.17-7.55] | 39.0 (0.15) [38.9-39.5] | **5.28x** [5.20x-5.37x] | `Optimal` (308) | `OK` |
| `miplib_p0201` | `MIPLIB 3.0` | MILP | $201 \times 133$ | 5 | 364.5 (3.53) [361.3-464.9] | 360.4 (5.50) [358.3-547.7] | **1.03x** [0.93x-1.13x] | `Optimal` (697) | `OK` |
| `miplib_p0548` | `MIPLIB 3.0` | MILP | $548 \times 176$ | 5 | 178.5 (2.77) [177.0-182.1] | 61.9 (2.36) [59.8-63.5] | **0.35x** [0.33x-0.36x] | `Optimal` (109) | `OK` |
| `coinor_capplan1` | `COIN-OR CglTestData` | MILP | $2172 \times 726$ | 5 | 5000.6 (0.21) [5000.5-5001.0] | 3118.2 (18.6) [3103.5-3186.7] | n/a (Go `TimeLimit`) | `TimeLimit` (161) | `OK` |
<!-- END GENERATED:PUBLIC_TIMING_TABLE -->
