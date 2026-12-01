# Benchmark Methodology and Corpus Results

The benchmark protocol below evaluates pure-Go `goblin` (`BackendGo`, zero `cgo` by default), Python `PuLP` driving the `COIN-OR CBC` (`c1c171ec`) command-line binary, and `goblin (CBC)` (`BackendCBC`, built with `-tags cbc`), which calls the same `c1c171ec` CBC/CLP stack in-process through `cgo`. Every timing and binary-size measurement in this document comes from a generated block rendered by [`bench/docgen.go`](../bench/docgen.go) from the JSON telemetry in `bench/results/`; the prose contains no hardcoded timings. The test [`doc_sync_test.go`](../doc_sync_test.go) fails `go test ./...` when a block drifts from the telemetry, when a parity check fails, or when any of the ten telemetry files lacks uniform git, source-fingerprint, and host-kernel provenance.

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
- **Unified telemetry source**: fingerprint `b8af2fbb2059466c` (working tree on top of commit `403d901ba08c7802738bd5299d16fa9f67faa783`), Go toolchains default `go1.27.3-X:nodwarf5` and SIMD `go1.27.3-X:simd`, Linux kernel `6.18.64-gentoo-r1-x86_64`; the documentation gate rejects any telemetry file whose commit, fingerprint, toolchain SIMD mode, or kernel differs.
- **CPU affinity**: goblin `10`; Python + CBC `10`; Python + SciPy `10`.
- **Python MILP reference**: PuLP `4.2.0`, `CBC devel (git:c1c171ec)` (`cbc`, SHA-256 `0be2af228dd0056d`, `ratioGap=1e-6`, `allowableGap=1e-6`).
- **Python LSAP reference**: SciPy `1.18.1` (`scipy.optimize.linear_sum_assignment`, C++ `rectangular_lsap`), NumPy `2.5.4`.
- **CBC subprocess spawn floor**: 8.29 ms median on a 1-variable MILP and 7.31 ms median on a 1-variable LP (measured separately for provenance; summary tables report unadjusted wall times and paired ratios without floor subtraction).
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
| Tier 1: Canonical micro-models (`N <= 26`, spawn-dominated) | 10 (110) | **339.56x** [163.97x-703.18x] | 339.56x | 0.06x | 9.6 (0.8) | 151.4 (14.2) | 1173.8 (109.2) | 480.09x [41.73x-1809.26x] |
| Tier 2: Target p90 MILPs (`30 <= N <= 84`) | 13 (143) | **19.96x** [12.02x-33.16x] | 19.96x | 0.19x | 553.0 (35.7) | 1721.0 (154.5) | 4538.1 (437.7) | 24.38x [1.39x-172.40x] |
| Tier 3: Large tail MILPs (`145 <= N <= 4036`) | 8 (40) | **9.20x** [4.55x-18.60x] | 9.20x | 0.28x | 929.1 (174.1) | 2674.6 (543.4) | 6679.1 (1138.5) | 9.35x [1.08x-57.87x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **12.62x** [7.42x-21.47x] | 13.98x | 0.22x | 1138.6 (159.0) | 2965.3 (389.4) | 7113.2 (1033.1) | 13.01x [1.39x-172.40x] |
| Tier 3 non-MAD MILPs | 4 (20) | **7.28x** [1.28x-41.22x] | 7.28x | 0.30x | 595.1 (124.2) | 1301.4 (239.8) | 2957.9 (629.6) | 5.09x [1.42x-57.87x] |
| Planted-gap MAD family (zero root LP gap by design) | 8 (64) | **25.36x** [11.18x-57.51x] | 33.97x | 0.19x | 344.6 (50.8) | 1442.8 (309.6) | 4221.2 (553.6) | 42.31x [1.08x-150.68x] |
| Random-weight MAD (negative controls) | 3 (33) | **16.24x** [0.83x-317.01x] | 16.24x | 0.19x | 321.8 (21.1) | 968.0 (98.1) | 2322.0 (254.3) | 16.11x [1.39x-107.24x] |
| All non-planted families (Tiers 1-3) | 23 (229) | **48.10x** [20.78x-111.34x] | 58.62x | 0.13x | 1147.1 (159.8) | 3104.3 (402.4) | 8169.7 (1131.8) | 49.22x [1.39x-1809.26x] |
| All 31 synthetic corpus families | 31 (293) | **40.77x** [21.44x-77.52x] | 52.04x | 0.14x | 1491.7 (210.6) | 4547.1 (712.0) | 12391.0 (1685.4) | 43.24x [1.08x-1809.26x] |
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
| `t1_mad_g2_i4` | $2 \times 4$ | 26 | 34 | **109.0x** [59.9x-150.7x] | 0.09 | 10.51 | 0.06 | 10.24 | 0.035 | 0.252 | 2400.0 | `OK` |
| `t1_mad_rand_g2_i4` | $2 \times 4$ | 26 | 34 | **63.8x** [41.7x-107.2x] | 0.52 | 35.11 | 0.49 | 34.86 | 0.028 | 0.244 | 4601.0 | `OK` |
| `t2_mad_g2_i8` | $2 \times 8$ | 34 | 38 | **56.6x** [49.9x-63.3x] | 0.18 | 10.53 | 0.15 | 10.22 | 0.037 | 0.301 | 2400.0 | `OK` |
| `t2_mad_g3_i9` | $3 \times 9$ | 54 | 54 | **52.6x** [41.6x-65.0x] | 0.20 | 11.19 | 0.15 | 10.73 | 0.052 | 0.449 | 4800.0 | `OK` |
| `t2_mad_g4_i12` | $4 \times 12$ | 84 | 72 | **28.9x** [22.6x-36.5x] | 0.44 | 12.52 | 0.35 | 11.86 | 0.080 | 0.656 | 8000.0 | `OK` |
| `t2_mad_rand_g2_i8` | $2 \times 8$ | 34 | 38 | **9.7x** [3.5x-25.6x] | 3.13 | 49.08 | 3.09 | 48.72 | 0.041 | 0.325 | 5975.0 | `OK` |
| `t2_mad_rand_g3_i9` | $3 \times 9$ | 54 | 54 | **7.0x** [1.4x-29.0x] | 17.47 | 170.08 | 17.36 | 169.62 | 0.063 | 0.459 | 7720.0 | `OK` |
| `t3_mad_g5_i20` | $5 \times 20$ | 145 | 95 | **22.2x** [14.5x-35.2x] | 0.91 | 19.74 | 0.64 | 18.51 | 0.265 | 1.135 | 12000.0 | `OK` |
| `t3_mad_g6_i30` | $6 \times 30$ | 234 | 120 | **14.0x** [8.8x-17.4x] | 1.35 | 20.31 | 0.92 | 18.47 | 0.393 | 1.927 | 16800.0 | `OK` |
| `t3_mad_g10_i100` | $10 \times 100$ | 1090 | 250 | **5.8x** [1.1x-12.0x] | 8.87 | 65.46 | 7.92 | 57.06 | 1.176 | 9.295 | 88000.0 | `OK` |
| `t3_mad_g4_i1000` | $4 \times 1000$ | 4036 | 1060 | **10.2x** [4.5x-25.2x] | 38.76 | 403.35 | 31.72 | 363.87 | 5.075 | 40.018 | 208000.0 | `OK` |
<!-- END GENERATED:MAD_PIPELINE_TABLE -->

### MAD Cross-Instance Latency Dispersion Across Randomized Instances (`Mean ± SD [95% CI]`)

<!-- BEGIN GENERATED:MAD_STATS_TABLE -->
| Problem ID | $G \times I$ | Trials | `goblin (Go)` Scalar Total (Mean $\pm$ SD [95% CI], ms) | Python `PuLP + CBC` Total (Mean $\pm$ SD [95% CI], ms) | `goblin (Go)` SIMD Total (Mean $\pm$ SD [95% CI], ms) |
| :--- | :---: | ---: | ---: | ---: | ---: |
| `t1_mad_g2_i4` | $2 \times 4$ | 11 | $0.10 \pm 0.03$ ($\pm 0.02$) | $10.66 \pm 0.71$ ($\pm 0.47$) | $0.11 \pm 0.03$ ($\pm 0.02$) |
| `t1_mad_rand_g2_i4` | $2 \times 4$ | 11 | $0.53 \pm 0.24$ ($\pm 0.16$) | $31.94 \pm 9.59$ ($\pm 6.44$) | $0.66 \pm 0.29$ ($\pm 0.20$) |
| `t2_mad_g2_i8` | $2 \times 8$ | 11 | $0.19 \pm 0.01$ ($\pm 0.01$) | $10.62 \pm 0.73$ ($\pm 0.49$) | $0.18 \pm 0.02$ ($\pm 0.01$) |
| `t2_mad_g3_i9` | $3 \times 9$ | 11 | $0.21 \pm 0.03$ ($\pm 0.02$) | $11.14 \pm 0.35$ ($\pm 0.24$) | $0.24 \pm 0.08$ ($\pm 0.05$) |
| `t2_mad_g4_i12` | $4 \times 12$ | 11 | $0.45 \pm 0.06$ ($\pm 0.04$) | $13.04 \pm 1.01$ ($\pm 0.68$) | $0.44 \pm 0.09$ ($\pm 0.06$) |
| `t2_mad_rand_g2_i8` | $2 \times 8$ | 11 | $4.41 \pm 3.46$ ($\pm 2.33$) | $36.98 \pm 17.37$ ($\pm 11.67$) | $4.48 \pm 3.28$ ($\pm 2.21$) |
| `t2_mad_rand_g3_i9` | $3 \times 9$ | 11 | $24.31 \pm 24.87$ ($\pm 16.71$) | $142.17 \pm 64.97$ ($\pm 43.64$) | $24.53 \pm 24.80$ ($\pm 16.66$) |
| `t3_mad_g5_i20` | $5 \times 20$ | 5 | $0.90 \pm 0.19$ ($\pm 0.23$) | $19.68 \pm 2.32$ ($\pm 2.88$) | $0.63 \pm 0.02$ ($\pm 0.02$) |
| `t3_mad_g6_i30` | $6 \times 30$ | 5 | $1.51 \pm 0.46$ ($\pm 0.58$) | $20.35 \pm 0.15$ ($\pm 0.19$) | $1.29 \pm 0.43$ ($\pm 0.54$) |
| `t3_mad_g10_i100` | $10 \times 100$ | 5 | $18.50 \pm 23.61$ ($\pm 29.31$) | $68.43 \pm 4.26$ ($\pm 5.29$) | $19.17 \pm 23.39$ ($\pm 29.04$) |
| `t3_mad_g4_i1000` | $4 \times 1000$ | 5 | $45.90 \pm 15.25$ ($\pm 18.93$) | $635.79 \pm 675.34$ ($\pm 838.41$) | $42.70 \pm 16.65$ ($\pm 20.67$) |
<!-- END GENERATED:MAD_STATS_TABLE -->

### MAD Solver-Core Checkpoint Progression

Checkpoints `CP4 Base` (branch-and-bound without presolve, cuts, or heuristics), `CP5 +Presolve`, and `CP6 +Cuts` run under a 250 ms time limit and a 5,000-node cap; checkpoints that stop at a limit show the limit status.

<!-- BEGIN GENERATED:MAD_CHECKPOINT_TABLE -->
| Problem ID | CP7 Full (ms / nodes / cuts) | CP6 +Cuts (ms / nodes / cuts) | CP5 +Presolve (ms / nodes) | CP4 Base (ms / nodes) | Root LP (ms) | Trial 0 Obj | Root LP Obj |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `t1_mad_g2_i4` | **0.06** (1 / 0) | 0.04 (1 / 0) | 0.05 (1) | 0.55 (4) | 0.089 | 2400.00 | 2400.00 |
| `t1_mad_rand_g2_i4` | **0.49** (2 / 0) | 0.62 (12 / 0) | 0.59 (12) | 0.84 (109) | 0.111 | 4601.00 | 4257.00 |
| `t2_mad_g2_i8` | **0.15** (1 / 0) | 0.94 (8 / 0) | 0.84 (8) | 0.80 (9) | 0.110 | 2400.00 | 2400.00 |
| `t2_mad_g3_i9` | **0.15** (1 / 0) | 0.17 (2 / 0) | 0.17 (2) | 3.20 (13) | 0.255 | 4800.00 | 4800.00 |
| `t2_mad_g4_i12` | **0.35** (1 / 0) | 3.47 (22 / 0) | 3.29 (22) | 5.56 (23) | 0.361 | 8000.00 | 8000.00 |
| `t2_mad_rand_g2_i8` | **3.09** (43 / 0) | 3.17 (112 / 0) | 3.07 (112) | 3.88 (45) | 0.171 | 5975.00 | 5894.00 |
| `t2_mad_rand_g3_i9` | **17.36** (196 / 0) | 33.60 (188 / 0) | 33.49 (188) | 87.23 (682) | 0.296 | 7720.00 | 6060.00 |
| `t3_mad_g5_i20` | **0.64** (1 / 0) | 3.36 (17 / 0) | 3.02 (17) | 0.56 (1) | 0.693 | 12000.00 | 12000.00 |
| `t3_mad_g6_i30` | **0.92** (1 / 0) | 9.53 (58 / 0) | 8.68 (58) | 14.62 (74) | 1.695 | 16800.00 | 16800.00 |
| `t3_mad_g10_i100` | **7.92** (2 / 0) | 24.10 (25 / 0) | 20.61 (25) | 250.40 (153, `TimeLimit`) | 2.874 | 88000.00 | 88000.00 |
| `t3_mad_g4_i1000` | **31.72** (1 / 0) | 34.68 (2 / 0) | 37.52 (2) | 250.12 (9, `TimeLimit`) | 60.324 | 208000.00 | 208000.00 |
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
| `t1_std_lp` | 3 | 3 | **688.7x** [538.7x-851.2x] | 0.01 | 7.05 | 0.00 | 6.98 | 0.005 | 0.063 | `OK` |
| `t1_std_lp_max` | 3 | 3 | **593.6x** [364.8x-828.0x] | 0.01 | 6.84 | 0.00 | 6.78 | 0.007 | 0.060 | `OK` |
| `t1_std_mip` | 3 | 3 | **642.2x** [477.9x-758.9x] | 0.01 | 8.02 | 0.01 | 7.96 | 0.006 | 0.064 | `OK` |
| `t1_mip_float_obj` | 3 | 3 | **724.6x** [532.0x-909.8x] | 0.01 | 7.91 | 0.00 | 7.84 | 0.006 | 0.068 | `OK` |
| `t1_whiskas` | 6 | 5 | **434.9x** [253.6x-767.1x] | 0.02 | 7.07 | 0.01 | 7.00 | 0.009 | 0.093 | `OK` |
| `t1_furniture` | 2 | 3 | **260.7x** [81.0x-808.0x] | 0.03 | 9.25 | 0.02 | 9.18 | 0.006 | 0.070 | `OK` |
| `t1_knapsack_12` | 12 | 3 | **102.1x** [51.8x-254.6x] | 0.12 | 10.52 | 0.11 | 10.41 | 0.013 | 0.111 | `OK` |
| `t1_infeasible_mip` | 2 | 1 | **1331.1x** [1002.0x-1809.3x] | 0.01 | 6.94 | 0.00 | 6.88 | 0.005 | 0.057 | `OK` |
| `t1_mad_g2_i4` | 26 | 34 | **109.0x** [59.9x-150.7x] | 0.09 | 10.51 | 0.06 | 10.24 | 0.035 | 0.252 | `OK` |
| `t1_mad_rand_g2_i4` | 26 | 34 | **63.8x** [41.7x-107.2x] | 0.52 | 35.11 | 0.49 | 34.86 | 0.028 | 0.244 | `OK` |
| `t2_mkp_30` | 30 | 6 | **10.1x** [5.0x-15.0x] | 2.69 | 28.90 | 2.67 | 28.72 | 0.023 | 0.187 | `OK` |
| `t2_mkp_50` | 50 | 8 | **5.2x** [2.5x-31.1x] | 5.25 | 18.33 | 5.19 | 18.05 | 0.032 | 0.280 | `OK` |
| `t2_cflp_36` | 36 | 11 | **56.8x** [23.5x-172.4x] | 0.19 | 10.66 | 0.16 | 10.45 | 0.021 | 0.190 | `OK` |
| `t2_cflp_49` | 49 | 13 | **36.7x** [21.9x-91.3x] | 0.35 | 11.47 | 0.32 | 11.24 | 0.024 | 0.230 | `OK` |
| `t2_gap_45` | 45 | 13 | **18.4x** [4.5x-64.9x] | 0.91 | 15.41 | 0.88 | 15.18 | 0.024 | 0.223 | `OK` |
| `t2_lotsizing_48` | 48 | 32 | **11.9x** [5.2x-31.6x] | 3.56 | 71.43 | 3.53 | 71.09 | 0.034 | 0.257 | `OK` |
| `t2_binpack_44` | 44 | 14 | **13.8x** [5.5x-28.3x] | 1.08 | 15.11 | 1.06 | 14.88 | 0.023 | 0.229 | `OK` |
| `t2_setcover_50` | 50 | 20 | **41.5x** [6.6x-94.3x] | 0.23 | 12.99 | 0.17 | 12.64 | 0.070 | 0.338 | `OK` |
| `t2_mad_g2_i8` | 34 | 38 | **56.6x** [49.9x-63.3x] | 0.18 | 10.53 | 0.15 | 10.22 | 0.037 | 0.301 | `OK` |
| `t2_mad_g3_i9` | 54 | 54 | **52.6x** [41.6x-65.0x] | 0.20 | 11.19 | 0.15 | 10.73 | 0.052 | 0.449 | `OK` |
| `t2_mad_g4_i12` | 84 | 72 | **28.9x** [22.6x-36.5x] | 0.44 | 12.52 | 0.35 | 11.86 | 0.080 | 0.656 | `OK` |
| `t2_mad_rand_g2_i8` | 34 | 38 | **9.7x** [3.5x-25.6x] | 3.13 | 49.08 | 3.09 | 48.72 | 0.041 | 0.325 | `OK` |
| `t2_mad_rand_g3_i9` | 54 | 54 | **7.0x** [1.4x-29.0x] | 17.47 | 170.08 | 17.36 | 169.62 | 0.063 | 0.459 | `OK` |
| `t3_mkp_200` | 200 | 8 | **4.3x** [3.2x-5.2x] | 23.74 | 118.38 | 23.66 | 117.71 | 0.080 | 0.660 | `OK` |
| `t3_cflp_300` | 300 | 34 | **30.7x** [8.3x-57.9x] | 6.86 | 263.90 | 6.63 | 262.91 | 0.109 | 0.962 | `OK` |
| `t3_lotsizing_504` | 504 | 336 | **2.5x** [1.4x-4.4x] | 85.07 | 162.73 | 84.81 | 160.73 | 0.229 | 2.018 | `OK` |
| `t3_sched_1000` | 1000 | 100 | **8.7x** [4.1x-15.0x] | 8.53 | 84.60 | 8.15 | 81.35 | 0.351 | 3.042 | `OK` |
| `t3_mad_g5_i20` | 145 | 95 | **22.2x** [14.5x-35.2x] | 0.91 | 19.74 | 0.64 | 18.51 | 0.265 | 1.135 | `OK` |
| `t3_mad_g6_i30` | 234 | 120 | **14.0x** [8.8x-17.4x] | 1.35 | 20.31 | 0.92 | 18.47 | 0.393 | 1.927 | `OK` |
| `t3_mad_g10_i100` | 1090 | 250 | **5.8x** [1.1x-12.0x] | 8.87 | 65.46 | 7.92 | 57.06 | 1.176 | 9.295 | `OK` |
| `t3_mad_g4_i1000` | 4036 | 1060 | **10.2x** [4.5x-25.2x] | 38.76 | 403.35 | 31.72 | 363.87 | 5.075 | 40.018 | `OK` |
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
- **Instances where AVX2 can run**: 3 faster, 2 slower, 18 with no detectable effect, out of 23.
<!-- END GENERATED:SIMD_SUMMARY -->

<!-- BEGIN GENERATED:SIMD_EFFECT_TABLE -->
| Problem ID | `n + m` | AVX2 `Dot64`/`Axpy64` reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `t1_std_lp` | 6 | no (control) | identical source | 1.00x [0.93x-1.07x] | 0.005 | 0.005 | 11 |
| `t1_std_lp_max` | 6 | no (control) | identical source | 1.02x [0.99x-1.05x] | 0.004 | 0.004 | 11 |
| `t1_std_mip` | 6 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.22x [1.09x-1.38x] | 0.005 | 0.005 | 11 |
| `t1_mip_float_obj` | 6 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.23x [1.07x-1.41x] | 0.005 | 0.004 | 11 |
| `t1_whiskas` | 11 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.10x [1.02x-1.20x] | 0.007 | 0.006 | 11 |
| `t1_furniture` | 5 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.14x [1.03x-1.25x] | 0.020 | 0.017 | 11 |
| `t1_knapsack_12` | 15 | no (control) | identical source | 1.02x [0.99x-1.05x] | 0.109 | 0.109 | 11 |
| `t1_infeasible_mip` | 3 | no (control) | identical source | 1.03x [0.93x-1.14x] | 0.000 | 0.000 | 11 |
| `t1_mad_g2_i4` | 60 | possible | no detectable effect | 0.93x [0.79x-1.10x] | 0.057 | 0.056 | 11 |
| `t1_mad_rand_g2_i4` | 60 | possible | SIMD slower | 0.83x [0.80x-0.88x] | 0.492 | 0.557 | 11 |
| `t2_mkp_30` | 36 | possible | no detectable effect | 1.03x [0.98x-1.08x] | 2.667 | 2.565 | 11 |
| `t2_mkp_50` | 58 | possible | no detectable effect | 0.99x [0.97x-1.01x] | 5.191 | 5.367 | 11 |
| `t2_cflp_36` | 47 | possible | no detectable effect | 1.00x [0.96x-1.04x] | 0.164 | 0.173 | 11 |
| `t2_cflp_49` | 62 | possible | SIMD slower | 0.91x [0.87x-0.96x] | 0.324 | 0.364 | 11 |
| `t2_gap_45` | 58 | possible | no detectable effect | 1.00x [0.98x-1.02x] | 0.882 | 0.871 | 11 |
| `t2_lotsizing_48` | 80 | possible | no detectable effect | 0.98x [0.91x-1.05x] | 3.528 | 4.223 | 11 |
| `t2_binpack_44` | 58 | possible | no detectable effect | 1.02x [0.95x-1.09x] | 1.056 | 1.014 | 11 |
| `t2_setcover_50` | 70 | possible | no detectable effect | 0.95x [0.87x-1.04x] | 0.171 | 0.194 | 11 |
| `t2_mad_g2_i8` | 72 | possible | no detectable effect | 1.04x [0.98x-1.11x] | 0.147 | 0.141 | 11 |
| `t2_mad_g3_i9` | 108 | possible | no detectable effect | 0.99x [0.89x-1.09x] | 0.149 | 0.135 | 11 |
| `t2_mad_g4_i12` | 156 | possible | no detectable effect | 1.05x [0.97x-1.15x] | 0.348 | 0.318 | 11 |
| `t2_mad_rand_g2_i8` | 72 | possible | no detectable effect | 0.96x [0.88x-1.05x] | 3.087 | 3.801 | 11 |
| `t2_mad_rand_g3_i9` | 108 | possible | no detectable effect | 0.99x [0.97x-1.01x] | 17.362 | 17.492 | 11 |
| `t3_mkp_200` | 208 | possible | SIMD faster | 1.06x [1.00x-1.12x] | 23.662 | 23.751 | 5 |
| `t3_cflp_300` | 334 | possible | no detectable effect | 1.00x [0.97x-1.04x] | 6.633 | 6.344 | 5 |
| `t3_lotsizing_504` | 840 | possible | SIMD faster | 1.03x [1.01x-1.05x] | 84.812 | 82.225 | 5 |
| `t3_sched_1000` | 1100 | possible | no detectable effect | 1.04x [0.93x-1.17x] | 8.147 | 8.523 | 5 |
| `t3_mad_g5_i20` | 240 | possible | no detectable effect | 1.28x [1.00x-1.64x] | 0.639 | 0.488 | 5 |
| `t3_mad_g6_i30` | 354 | possible | no detectable effect | 1.14x [0.91x-1.43x] | 0.923 | 0.901 | 5 |
| `t3_mad_g10_i100` | 1340 | possible | no detectable effect | 0.97x [0.87x-1.08x] | 7.917 | 8.102 | 5 |
| `t3_mad_g4_i1000` | 5096 | possible | SIMD faster | 1.09x [1.03x-1.15x] | 31.722 | 29.526 | 5 |
<!-- END GENERATED:SIMD_EFFECT_TABLE -->

---

## 6. Full Corpus Solver-Core Checkpoint Progression

<!-- BEGIN GENERATED:FULL_CHECKPOINT_TABLE -->
| Problem ID | CP7 Full (ms / nodes / cuts) | CP6 +Cuts (ms / nodes / cuts) | CP5 +Presolve (ms / nodes) | CP4 Base (ms / nodes) | Root LP (ms) | Trial 0 Obj | Root LP Obj |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `t1_std_lp` | **0.00** (1 / 0) | 0.00 (1 / 0) | 0.00 (1) | 0.00 (1) | 0.002 | 54.00 | 54.00 |
| `t1_std_lp_max` | **0.00** (1 / 0) | 0.00 (1 / 0) | 0.00 (1) | 0.00 (1) | 0.002 | 80.00 | 80.00 |
| `t1_std_mip` | **0.01** (1 / 0) | 0.01 (1 / 0) | 0.00 (1) | 0.01 (3) | 0.002 | 64.00 | 58.00 |
| `t1_mip_float_obj` | **0.00** (1 / 0) | 0.01 (1 / 0) | 0.01 (1) | 0.01 (3) | 0.002 | 64.95 | 58.90 |
| `t1_whiskas` | **0.01** (1 / 0) | 0.01 (1 / 0) | 0.01 (1) | 0.00 (1) | 0.003 | 0.52 | 0.52 |
| `t1_furniture` | **0.02** (1 / 0) | 0.01 (1 / 0) | 0.02 (1) | 0.01 (1) | 0.003 | 1075.00 | 1075.00 |
| `t1_knapsack_12` | **0.11** (1 / 8) | 0.13 (2 / 8) | 0.18 (18) | 0.25 (35) | 0.009 | 513.24 | 578.65 |
| `t1_infeasible_mip` | **0.00** (0 / 0) | 0.00 (0 / 0) | 0.00 (0) | 0.00 (0) | 0.002 | 0.00 | 1.50 |
| `t1_mad_g2_i4` | **0.06** (1 / 0) | 0.04 (1 / 0) | 0.05 (1) | 0.55 (4) | 0.089 | 2400.00 | 2400.00 |
| `t1_mad_rand_g2_i4` | **0.49** (2 / 0) | 0.62 (12 / 0) | 0.59 (12) | 0.84 (109) | 0.111 | 4601.00 | 4257.00 |
| `t2_mkp_30` | **2.67** (5 / 9) | 3.36 (40 / 9) | 1.21 (51) | 1.14 (61) | 0.029 | 1917.24 | 1966.92 |
| `t2_mkp_50` | **5.19** (1 / 4) | 15.81 (2 / 4) | 6.17 (118) | 5.48 (111) | 0.047 | 2620.01 | 2648.37 |
| `t2_cflp_36` | **0.16** (1 / 2) | 0.27 (3 / 2) | 0.19 (7) | 0.18 (7) | 0.029 | 801.17 | 781.97 |
| `t2_cflp_49` | **0.32** (1 / 10) | 0.63 (4 / 10) | 0.32 (9) | 0.30 (9) | 0.036 | 909.02 | 827.30 |
| `t2_gap_45` | **0.88** (1 / 9) | 0.43 (1 / 9) | 1.87 (41) | 2.24 (60) | 0.029 | 195.18 | 178.04 |
| `t2_lotsizing_48` | **3.53** (2 / 37) | 7.44 (25 / 37) | 3.39 (162) | 3.83 (199) | 0.064 | 2245.81 | 2052.34 |
| `t2_binpack_44` | **1.06** (2 / 6) | 1.54 (5 / 6) | 9.43 (772) | 30.67 (1941) | 0.031 | 30.32 | 29.30 |
| `t2_setcover_50` | **0.17** (1 / 6) | 0.42 (2 / 6) | 0.72 (6) | 0.72 (6) | 0.046 | 58.10 | 56.84 |
| `t2_mad_g2_i8` | **0.15** (1 / 0) | 0.94 (8 / 0) | 0.84 (8) | 0.80 (9) | 0.110 | 2400.00 | 2400.00 |
| `t2_mad_g3_i9` | **0.15** (1 / 0) | 0.17 (2 / 0) | 0.17 (2) | 3.20 (13) | 0.255 | 4800.00 | 4800.00 |
| `t2_mad_g4_i12` | **0.35** (1 / 0) | 3.47 (22 / 0) | 3.29 (22) | 5.56 (23) | 0.361 | 8000.00 | 8000.00 |
| `t2_mad_rand_g2_i8` | **3.09** (43 / 0) | 3.17 (112 / 0) | 3.07 (112) | 3.88 (45) | 0.171 | 5975.00 | 5894.00 |
| `t2_mad_rand_g3_i9` | **17.36** (196 / 0) | 33.60 (188 / 0) | 33.49 (188) | 87.23 (682) | 0.296 | 7720.00 | 6060.00 |
| `t3_mkp_200` | **23.66** (250 / 14) | 113.22 (1135 / 16) | 234.63 (5000, `NodeLimit`) | 215.68 (5000, `NodeLimit`) | 0.132 | 12906.80 | 12955.46 |
| `t3_cflp_300` | **6.63** (1 / 28) | 19.79 (54 / 34) | 9.35 (116) | 9.84 (118) | 0.188 | 2187.30 | 2081.53 |
| `t3_lotsizing_504` | **84.81** (2 / 206) | 126.53 (376 / 206) | 250.02 (2697, `TimeLimit`) | 250.04 (2797, `TimeLimit`) | 0.774 | 13120.44 | 10518.99 |
| `t3_sched_1000` | **8.15** (31 / 55) | 28.94 (87 / 53) | 250.12 (1643, `TimeLimit`) | 250.15 (1642, `TimeLimit`) | 0.240 | 46818.28 | 46971.09 |
| `t3_mad_g5_i20` | **0.64** (1 / 0) | 3.36 (17 / 0) | 3.02 (17) | 0.56 (1) | 0.693 | 12000.00 | 12000.00 |
| `t3_mad_g6_i30` | **0.92** (1 / 0) | 9.53 (58 / 0) | 8.68 (58) | 14.62 (74) | 1.695 | 16800.00 | 16800.00 |
| `t3_mad_g10_i100` | **7.92** (2 / 0) | 24.10 (25 / 0) | 20.61 (25) | 250.40 (153, `TimeLimit`) | 2.874 | 88000.00 | 88000.00 |
| `t3_mad_g4_i1000` | **31.72** (1 / 0) | 34.68 (2 / 0) | 37.52 (2) | 250.12 (9, `TimeLimit`) | 60.324 | 208000.00 | 208000.00 |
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
| Tier 1: Micro/Small (`N <= 32`) | 6 (66) | **1.53x** [1.18x-1.98x] | 1.53x | 4.65x | 0.219 (0.0190) | 0.318 (0.0290) | 1.54x [0.65x-2.79x] |
| Tier 2: Medium / Target p90 (`64 <= N <= 256`) | 9 (99) | **3.05x** [1.87x-4.96x] | 3.05x | 2.99x | 9.296 (0.802) | 34.489 (3.126) | 2.66x [1.22x-18.53x] |
| Tier 3: Large Tail (`500 <= N <= 2000`) | 7 (35) | **2.73x** [1.77x-4.19x] | 2.73x | 3.62x | 260.106 (52.563) | 1049.362 (212.722) | 2.41x [1.42x-5.81x] |
| Square families ($m = n$) | 16 (146) | **2.77x** [2.02x-3.79x] | 2.73x | 3.86x | 264.531 (52.468) | 1073.086 (213.872) | 2.36x [1.04x-18.53x] |
| Rectangular families ($m \neq n$, wide and tall) | 6 (54) | **1.73x** [1.25x-2.41x] | 1.63x | 2.94x | 5.090 (0.915) | 11.083 (2.005) | 1.87x [0.65x-2.56x] |
| Degenerate / structured (ties, rank-1, geometric, sparse) | 7 (65) | **2.35x** [1.13x-4.92x] | 2.52x | 2.98x | 37.341 (6.602) | 67.390 (11.338) | 1.86x [1.04x-18.53x] |
| **All 22 synthetic LSAP families** | 22 (200) | **2.44x** [1.90x-3.13x] | 2.38x | 3.58x | 269.621 (53.384) | 1084.168 (215.877) | 2.05x [0.65x-18.53x] |
<!-- END GENERATED:ASSIGN_TIER_SUMMARY_TABLE -->

### 7.2 Full 22-Family LSAP Pipeline Comparison

<!-- BEGIN GENERATED:ASSIGN_PIPELINE_TABLE -->
| Problem ID | Shape ($m \times n$) | Family | Paired `SciPy Solve / goblin` | GoSolve Med (ms) | SciPySolve Med (ms) | GoTotal Med (ms) | SciPyTotal Med (ms) | Go Solve Mean $\pm$ SD (ms) | SciPy Solve Mean $\pm$ SD (ms) | Trial 0 Obj | Parity |
| :--- | :---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `a1_canon_4x4` | $4 \times 4$ | `canonical` | **2.23x** | 0.0004 | 0.0010 | 0.0005 | 0.0123 | $0.0005 \pm 0.0001$ | $0.0011 \pm 0.0002$ | 275.00 | `OK` |
| `a1_unif_10x10` | $10 \times 10$ | `uniform` | **1.51x** | 0.0016 | 0.0024 | 0.0018 | 0.0104 | $0.0016 \pm 0.0004$ | $0.0024 \pm 0.0005$ | 18107.93 | `OK` |
| `a1_ties_20x20` | $20 \times 20$ | `integer_ties` | **1.66x** | 0.0035 | 0.0061 | 0.0045 | 0.0156 | $0.0040 \pm 0.0016$ | $0.0063 \pm 0.0014$ | 4.00 | `OK` |
| `a1_wide_16x32` | $16 \times 32$ | `wide` | **1.12x** | 0.0037 | 0.0041 | 0.0050 | 0.0144 | $0.0036 \pm 0.0010$ | $0.0040 \pm 0.0008$ | 5044.66 | `OK` |
| `a1_tall_32x16` | $32 \times 16$ | `tall` | **1.21x** | 0.0037 | 0.0044 | 0.0051 | 0.0152 | $0.0037 \pm 0.0009$ | $0.0045 \pm 0.0008$ | 2840.65 | `OK` |
| `a1_sparse_24x24` | $24 \times 24$ | `sparse` | **1.66x** | 0.0062 | 0.0109 | 0.0104 | 0.0323 | $0.0064 \pm 0.0016$ | $0.0106 \pm 0.0018$ | 2261.00 | `OK` |
| `a2_unif_64x64` | $64 \times 64$ | `uniform` | **2.48x** | 0.0293 | 0.0737 | 0.0378 | 0.103 | $0.0309 \pm 0.0136$ | $0.0719 \pm 0.0108$ | 16825.55 | `OK` |
| `a2_unif_100x100` | $100 \times 100$ | `uniform` | **3.28x** | 0.0570 | 0.185 | 0.0764 | 0.238 | $0.0562 \pm 0.0062$ | $0.185 \pm 0.0269$ | 15794.03 | `OK` |
| `a2_ties_100x100` | $100 \times 100$ | `integer_ties` | **2.27x** | 0.0478 | 0.103 | 0.0721 | 0.152 | $0.0460 \pm 0.0035$ | $0.105 \pm 0.0149$ | 1.00 | `OK` |
| `a2_geom_100x100` | $100 \times 100$ | `geometric` | **1.73x** | 0.138 | 0.237 | 0.178 | 0.295 | $0.150 \pm 0.0452$ | $0.257 \pm 0.0639$ | 610058.93 | `OK` |
| `a2_rank1_100x100` | $100 \times 100$ | `rank1` | **14.03x** | 0.0603 | 0.786 | 0.0756 | 0.868 | $0.0567 \pm 0.0079$ | $0.789 \pm 0.0311$ | 20173201.47 | `OK` |
| `a2_wide_80x200` | $80 \times 200$ | `wide` | **2.00x** | 0.0365 | 0.0697 | 0.0630 | 0.142 | $0.0355 \pm 0.0032$ | $0.0713 \pm 0.0079$ | 3410.92 | `OK` |
| `a2_tall_200x80` | $200 \times 80$ | `tall` | **1.95x** | 0.0404 | 0.0813 | 0.0674 | 0.153 | $0.0423 \pm 0.0084$ | $0.0814 \pm 0.0073$ | 4329.48 | `OK` |
| `a2_max_128x128` | $128 \times 128$ | `maximize` | **3.38x** | 0.0838 | 0.281 | 0.110 | 0.363 | $0.0855 \pm 0.0122$ | $0.287 \pm 0.0309$ | 1233885.41 | `OK` |
| `a2_unif_256x256` | $256 \times 256$ | `uniform` | **3.81x** | 0.309 | 1.309 | 0.455 | 1.725 | $0.342 \pm 0.0622$ | $1.287 \pm 0.119$ | 14858.73 | `OK` |
| `a3_unif_500x500` | $500 \times 500$ | `uniform` | **4.11x** | 1.242 | 5.397 | 1.672 | 8.245 | $1.336 \pm 0.202$ | $5.456 \pm 0.413$ | 16720.22 | `OK` |
| `a3_ties_500x500` | $500 \times 500$ | `integer_ties` | **1.64x** | 0.941 | 1.511 | 1.496 | 4.339 | $0.926 \pm 0.0421$ | $1.517 \pm 0.0456$ | 0.00 | `OK` |
| `a3_geom_500x500` | $500 \times 500$ | `geometric` | **1.61x** | 5.406 | 8.684 | 5.650 | 10.837 | $5.963 \pm 2.209$ | $9.391 \pm 2.699$ | 1396753.69 | `OK` |
| `a3_wide_250x1000` | $250 \times 1000$ | `wide` | **2.35x** | 0.374 | 0.835 | 0.758 | 4.270 | $0.370 \pm 0.0382$ | $0.868 \pm 0.0741$ | 2515.07 | `OK` |
| `a3_tall_1000x250` | $1000 \times 250$ | `tall` | **2.16x** | 0.457 | 1.010 | 0.886 | 4.313 | $0.460 \pm 0.0254$ | $0.993 \pm 0.0322$ | 2394.37 | `OK` |
| `a3_unif_1000x1000` | $1000 \times 1000$ | `uniform` | **4.57x** | 6.714 | 29.753 | 8.697 | 39.159 | $6.606 \pm 0.530$ | $30.216 \pm 2.525$ | 16203.23 | `OK` |
| `a3_unif_2000x2000` | $2000 \times 2000$ | `uniform` | **4.47x** | 37.430 | 165.532 | 44.861 | 214.565 | $36.361 \pm 5.225$ | $161.431 \pm 9.853$ | 16450.52 | `OK` |
<!-- END GENERATED:ASSIGN_PIPELINE_TABLE -->

### 7.3 LSAP Scalar vs. `GOEXPERIMENT=simd`

In [`assign/solver.go`](../assign/solver.go), [`simd.AllAbsLE64With`](../internal/simd/kernels_amd64.go) and [`simd.ValidateAndNegate64With`](../internal/simd/assign_amd64.go) validate finite cost bounds via AVX2 checks whenever `len(cost) >= 32` (while the fused `colReduceValidateSquare` fast path skips `AllAbsLE64With` on finite square `Minimize` matrices and dispatches `ColReduceValidateRows64With` only for $n \ge 32$), [`simd.Transpose64With`](../internal/simd/assign_amd64.go) handles tall transposes with $\text{rows} \ge 8$ and $\text{cols} \ge 8$, [`simd.MinReducedSkip64With`](../internal/simd/assign_amd64.go) accelerates reduction-transfer slack scans in `preprocessSquareJV` ($n \ge 32$), [`simd.Min2ReducedRow64With`](../internal/simd/kernels_amd64.go) accelerates first/second reduced-minimum scans in `preprocessRectangularBV` and `augmentingRowReduction` at `minAVX2Min2Len = 256` (`minAVX512Min2Len = 128`), and [`simd.InitReducedRow64With`](../internal/simd/kernels_amd64.go) runs on a slice of length $\max(m, n) \ge 32$ at the start of each Dijkstra augmentation. All vector kernels clean upper `YMM` state via `StoreArray` + `ClearAVXUpperBits()` (`VZEROUPPER`) before scalar operations; exact per-family verdicts appear in the generated table below.

<!-- BEGIN GENERATED:ASSIGN_SIMD_SUMMARY -->
- **Negative controls** (`max(rows, cols) < 32` with no `>= 8x8` tall transpose and either fused square `Minimize` non-sparse path or `rows * cols < 32`, so no AVX2 kernel runs): 0 of 3 have a 95% interval excluding 1.
- **Instances where AVX2 kernels run** (`max(rows, cols) >= 32`, tall `rows > cols` with `>= 8x8`, or fallback `AllAbsLE64`/`ValidateAndNegate64` at `rows * cols >= 32`): 16 faster, 1 slower, 2 with no detectable effect, out of 19.
<!-- END GENERATED:ASSIGN_SIMD_SUMMARY -->

<!-- BEGIN GENERATED:ASSIGN_SIMD_TABLE -->
| Problem ID | Shape ($m \times n$) | `max(m, n)` | AVX2 kernels reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | :---: | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `a1_canon_4x4` | $4 \times 4$ | 4 | no (control) | identical source | 0.95x [0.90x-1.00x] | 0.0004 | 0.0005 | 11 |
| `a1_unif_10x10` | $10 \times 10$ | 10 | no (control) | identical source | 0.99x [0.94x-1.03x] | 0.0016 | 0.0016 | 11 |
| `a1_ties_20x20` | $20 \times 20$ | 20 | no (control) | identical source | 0.93x [0.72x-1.22x] | 0.0035 | 0.0037 | 11 |
| `a1_wide_16x32` | $16 \times 32$ | 32 | possible | no detectable effect | 1.13x [1.00x-1.28x] | 0.0037 | 0.0034 | 11 |
| `a1_tall_32x16` | $32 \times 16$ | 32 | possible | SIMD faster | 1.14x [1.09x-1.19x] | 0.0037 | 0.0032 | 11 |
| `a1_sparse_24x24` | $24 \times 24$ | 24 | possible | SIMD slower | 0.93x [0.90x-0.96x] | 0.0062 | 0.0066 | 11 |
| `a2_unif_64x64` | $64 \times 64$ | 64 | possible | SIMD faster | 1.36x [1.18x-1.57x] | 0.0293 | 0.0233 | 11 |
| `a2_unif_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.26x [1.10x-1.43x] | 0.0570 | 0.0434 | 11 |
| `a2_ties_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.60x [1.50x-1.72x] | 0.0478 | 0.0305 | 11 |
| `a2_geom_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.68x [1.61x-1.75x] | 0.138 | 0.0883 | 11 |
| `a2_rank1_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.21x [1.15x-1.29x] | 0.0603 | 0.0478 | 11 |
| `a2_wide_80x200` | $80 \times 200$ | 200 | possible | no detectable effect | 1.13x [0.97x-1.31x] | 0.0365 | 0.0304 | 11 |
| `a2_tall_200x80` | $200 \times 80$ | 200 | possible | SIMD faster | 1.25x [1.05x-1.48x] | 0.0404 | 0.0321 | 11 |
| `a2_max_128x128` | $128 \times 128$ | 128 | possible | SIMD faster | 1.30x [1.09x-1.55x] | 0.0838 | 0.0577 | 11 |
| `a2_unif_256x256` | $256 \times 256$ | 256 | possible | SIMD faster | 1.55x [1.44x-1.66x] | 0.309 | 0.218 | 11 |
| `a3_unif_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 1.63x [1.54x-1.74x] | 1.242 | 0.752 | 5 |
| `a3_ties_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.44x [2.14x-2.77x] | 0.941 | 0.380 | 5 |
| `a3_geom_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.53x [2.34x-2.72x] | 5.406 | 2.058 | 5 |
| `a3_wide_250x1000` | $250 \times 1000$ | 1000 | possible | SIMD faster | 1.87x [1.69x-2.07x] | 0.374 | 0.210 | 5 |
| `a3_tall_1000x250` | $1000 \times 250$ | 1000 | possible | SIMD faster | 1.59x [1.40x-1.79x] | 0.457 | 0.295 | 5 |
| `a3_unif_1000x1000` | $1000 \times 1000$ | 1000 | possible | SIMD faster | 1.63x [1.43x-1.84x] | 6.714 | 3.927 | 5 |
| `a3_unif_2000x2000` | $2000 \times 2000$ | 2000 | possible | SIMD faster | 1.41x [1.26x-1.57x] | 37.430 | 24.262 | 5 |
<!-- END GENERATED:ASSIGN_SIMD_TABLE -->

---

## 8. Production Binary Footprint and Linker Dead-Code Elimination

The `goblin-bench -binary-size` mode compiles four standalone `CGO_ENABLED=0` programs in an isolated temporary module against the live workspace across both default `go build` and `GOEXPERIMENT=simd`, saving compiled artifact sizes and `go tool nm -size` symbol counts to `bench/results/goblin_binary_size.json`. [`ValidateBinarySizeTelemetry`](../bench/docgen.go) rejects the telemetry bundle if `assign_default` links any `math/big`, `encoding/json`, `VIPR`, or `Certif` symbols, if `goblin_default` links any `encoding/json`, `VIPR`, or `Certif` symbols, or if any profile links `encoding/json`:

<!-- BEGIN GENERATED:BINARY_SIZE_TABLE -->
| Profile | Default Raw / Stripped (KiB) | `GOEXPERIMENT=simd` Raw / Stripped (KiB) | Stripped Delta vs. Default | `goblin` Text (KiB) | `math/big` Syms | `encoding/json` Syms | `VIPR` Syms | `Certif` Syms |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `assign` default (`LinearSum` + `SolveInto`) | 2822.7 / **1768.2** | 2858.1 / **1832.2** | baseline | 118.7 | `0` | `0` | `0` | `0` |
| `assign` certified (`+ assign.WithCertified(true)`) | 2942.9 / **1844.2** | 2980.7 / **1916.2** | +76.0 KiB (+4.3%) | 177.2 | `0` | `0` | `0` | `17` |
| `goblin` default (`Model.Solve`, `DefaultOptions`) | 6060.7 / **3868.2** | 5941.2 / **3888.2** | baseline | 1223.4 | `131` | `0` | `0` | `0` |
| `goblin` certified + VIPR (`+ WithCertified + WithVIPRTrace`) | 7650.5 / **4944.2** | 7501.6 / **4964.2** | +1076.0 KiB (+27.8%) | 1861.0 | `160` | `0` | `242` | `21` |
<!-- END GENERATED:BINARY_SIZE_TABLE -->

---

## 9. Pure-Go vs. In-Process C++ CBC Performance Analysis

Comparing isolated unpresolved `Root LP` timings, paired trial ratios, and solver-core checkpoints (`CP5 +Presolve`, `CP6 +Cuts`, `CP7 Full`) between `BackendGo` and in-process `BackendCBC` (`c1c171ec`) removes Python MPS formatting and OS process-spawn overhead across all 31 synthetic families and highlights four structural trade-offs on large degenerate LPs and heavy-tail branch-and-cut models:

<!-- BEGIN GENERATED:CBC_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `BackendCBC / BackendGo` Total [Clustered 95% CI] | Equal-Family `BackendCBC / BackendGo` Solve [Clustered 95% CI] | `BackendGo` Trial (Med) Sum (ms) | `BackendCBC` Trial (Med) Sum (ms) | Per-Instance `CBC / Go` Total Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Micro-models (`N <= 26`) | 10 (110) | **17.34x** [7.51x-40.05x] | **37.77x** [12.08x-118.08x] | 9.6 (0.8) | 151.4 (14.2) | 15.01x [2.27x-113.89x] |
| Tier 2: Medium MILPs (`30 <= N <= 84`) | 13 (143) | **5.39x** [3.99x-7.29x] | **5.99x** [4.20x-8.56x] | 553.0 (35.7) | 1721.0 (154.5) | 5.96x [0.57x-42.95x] |
| Tier 3: Large MILPs (`145 <= N <= 4036`) | 8 (40) | **3.51x** [2.07x-5.96x] | **3.88x** [2.20x-6.83x] | 929.1 (174.1) | 2674.6 (543.4) | 3.58x [0.40x-11.59x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **4.54x** [3.13x-6.59x] | **4.80x** [3.18x-7.25x] | 1138.6 (159.0) | 2965.3 (389.4) | 5.21x [0.57x-42.95x] |
| All 31 synthetic families | 31 (293) | **7.04x** [4.85x-10.22x] | **9.70x** [5.81x-16.19x] | 1491.7 (210.6) | 4547.1 (712.0) | 6.76x [0.40x-113.89x] |
<!-- END GENERATED:CBC_SUMMARY_TABLE -->

### 9.1 MAD Group-Item Allocation (`BackendGo` vs. `BackendCBC` and `COIN-OR CLP`)

The 11 MAD corpus families ($N = G(I + T + 3)$ variables, $M = G(2T + 3) + I$ constraints) separate solver behavior into three scaling regimes:

<!-- BEGIN GENERATED:MAD_CBC_GAP_TABLE -->
| Problem ID | $G \times I$ ($N \times M$) | Paired `Go / CBC` | Go Total Med (ms) | CBC Total Med (ms) | Root LP (`Go / CBC`) | Go Solve (ms / nodes / iters) | CBC Solve (ms / nodes / iters) | Go Root LP (ms / iters) | CBC Root LP (ms / iters) |
| :--- | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `t1_mad_g2_i4` | $2 \times 4$ ($26 \times 34$) | **0.09x** | 0.09 | 1.14 | 0.60x | 0.06 (1 / 19) | 1.10 (0 / 0) | 0.089 (28) | 0.148 (19) |
| `t1_mad_rand_g2_i4` | $2 \times 4$ ($26 \times 34$) | **0.07x** | 0.52 | 7.31 | 0.72x | 0.49 (2 / 72) | 7.26 (14 / 44) | 0.111 (30) | 0.154 (18) |
| `t2_mad_g2_i8` | $2 \times 8$ ($34 \times 38$) | **0.15x** | 0.18 | 1.24 | 0.72x | 0.15 (1 / 26) | 1.18 (0 / 0) | 0.110 (33) | 0.154 (21) |
| `t2_mad_g3_i9` | $3 \times 9$ ($54 \times 54$) | **0.13x** | 0.20 | 1.60 | 1.01x | 0.15 (1 / 40) | 1.54 (0 / 0) | 0.255 (58) | 0.254 (40) |
| `t2_mad_g4_i12` | $4 \times 12$ ($84 \times 72$) | **0.20x** | 0.44 | 2.03 | 0.87x | 0.35 (1 / 51) | 1.93 (0 / 0) | 0.361 (80) | 0.415 (63) |
| `t2_mad_rand_g2_i8` | $2 \times 8$ ($34 \times 38$) | **0.32x** | 3.13 | 11.13 | 1.03x | 3.09 (43 / 483) | 11.08 (28 / 146) | 0.171 (38) | 0.166 (24) |
| `t2_mad_rand_g3_i9` | $3 \times 9$ ($54 \times 54$) | **0.32x** | 17.47 | 79.64 | 1.03x | 17.36 (196 / 2289) | 79.56 (350 / 1352) | 0.296 (65) | 0.289 (54) |
| `t3_mad_g5_i20` | $5 \times 20$ ($145 \times 95$) | **0.15x** | 0.91 | 6.00 | 1.03x | 0.64 (1 / 75) | 5.85 (0 / 0) | 0.693 (91) | 0.673 (94) |
| `t3_mad_g6_i30` | $6 \times 30$ ($234 \times 120$) | **0.37x** | 1.35 | 4.04 | 1.58x | 0.92 (1 / 98) | 3.75 (0 / 0) | 1.695 (244) | 1.072 (149) |
| `t3_mad_g10_i100` | $10 \times 100$ ($1090 \times 250$) | **0.43x** | 8.87 | 27.79 | 0.74x | 7.92 (2 / 377) | 26.75 (0 / 0) | 2.874 (224) | 3.860 (319) |
| `t3_mad_g4_i1000` | $4 \times 1000$ ($4036 \times 1060$) | **0.22x** | 38.76 | 265.78 | 1.56x | 31.72 (1 / 2439) | 259.49 (0 / 0) | 60.324 (1900) | 38.748 (3128) |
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
| `t3_mkp_200` | $200 \times 8$ | **0.56x** | $24.94 \pm 13.53$ | $41.24 \pm 19.46$ | 23.66 (250 / 2860) | 50.14 (154 / 1145) | 113.22 (1135 / 16) | 234.63 (5000, `NodeLimit`) |
| `t2_mkp_50` | $50 \times 8$ | **0.44x** | $7.38 \pm 7.82$ | $12.43 \pm 9.11$ | 5.19 (1 / 20) | 8.62 (0 / 8) | 15.81 (2 / 4) | 6.17 (118) |
| `t2_binpack_44` | $44 \times 14$ | **0.18x** | $1.36 \pm 0.88$ | $6.64 \pm 2.23$ | 1.06 (2 / 43) | 6.06 (0 / 8) | 1.54 (5 / 6) | 9.43 (772) |
| `t3_cflp_300` | $300 \times 34$ | **0.14x** | $8.80 \pm 5.40$ | $56.90 \pm 12.25$ | 6.63 (1 / 119) | 51.07 (18 / 483) | 19.79 (54 / 34) | 9.35 (116) |
| `t3_lotsizing_504` | $504 \times 336$ | **0.68x** | $74.16 \pm 47.97$ | $97.24 \pm 59.17$ | 84.81 (2 / 1351) | 74.14 (10 / 377) | 126.53 (376 / 206) | 250.02 (2697, `TimeLimit`) |
| `t3_sched_1000` | $1000 \times 100$ | **0.15x** | $11.11 \pm 6.08$ | $64.91 \pm 4.37$ | 8.15 (31 / 917) | 63.26 (0 / 76) | 28.94 (87 / 53) | 250.12 (1643, `TimeLimit`) |
<!-- END GENERATED:NON_MAD_CBC_GAP_TABLE -->

<!-- BEGIN GENERATED:NON_MAD_CBC_NOTES -->
- **Bin-packing tail behavior on `t2_binpack_44`**: pure-Go `BackendGo` ($1.36 \pm 0.88$ ms mean, 1.08 ms median) leads in-process `BackendCBC` ($6.64 \pm 2.23$ ms mean, 6.09 ms median) with a **5.57x** `BackendCBC / BackendGo` geometric-mean speedup (`Go / CBC = 0.18x`), running slower on 0 of 11 trials (peaking at 3.19 ms vs. 12.22 ms), with `CP5 +Presolve` at 9.43 ms vs. `CP6 +Cuts` at 1.54 ms.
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
Automated formal inventory across the workspace covers `26` Lean files (`56,812` LOC: `1,400` authored `theorem` and `lemma` declarations, `6,092` kernel `TheoremInfo` entries, and `237` axiom locks), `6` Go certification files (`22,125` LOC) paired with `33` formal and certified test files (`37,877` LOC), and `50` `Fuzz*` targets (`42` default-build across `./...` plus `8` `-tags=cbc`, matching [`scripts/gcp-fuzz/targets.tsv`](../scripts/gcp-fuzz/targets.tsv)).
<!-- END GENERATED:BENCHMARKS_FORMAL_SUMMARY -->

---

## 11. Combinatorial Group-Item Allocation Benchmarks (`Model.Solve` vs. Pure Branch-and-Cut)

The isolated 13-family combinatorial MAD corpus ([`bench/mad_corpus.go`](../bench/mad_corpus.go), manifest in `testdata/mad_corpus/manifest.json`) evaluates default algebraic `Model.Solve` (automatic structural detection routed to `internal/mad`, alongside internal `StrategyDP` and `StrategyBruteForce` breakdowns when DFS states are at most `MaxDFSStates = 250,000`) against 250 ms-capped pure Branch-and-Cut solves (`Model.Solve` with `WithCombinatorialSearch(false)` and `WithMaxNodes(0)` on `BackendGo`, in-process C++ `BackendCBC`, and end-to-end Python `PuLP + CBC` subprocess execution via [`bench/python_mad_baseline.py`](../bench/python_mad_baseline.py)) across 131 randomized trials. Section 3's 31-family LP/MILP suite explicitly passes `WithCombinatorialSearch(false)` so pure Branch-and-Cut telemetry remains un-obfuscated.

- **Corpus structure**: `pmad_base_g10_i2` defines the canonical 10-group, 2-item, 6-period PMAD base instance on Trial 0 (`Objective = 24137`, `Assignment = [6, 9]`), 8 PMAD families span $G \in \{6, 10, 20\}$, $I \in \{4..12\}$, and $\lambda \in \{0.25, 1.0\}$ (`RoundWeight = 6 * lambda`), and 4 `mad_comb_rand_*` families mirror `BuildMADRandom` weights with `DesignatedItems = [I-G..I-1]` and `RoundWeight = 1.0`.
- **Parity and containment**: `CheckMADParity` requires `1e-9` objective parity across default `Model.Solve`, internal `StrategyDP`, and `StrategyBruteForce`, and `[BestBound, Incumbent]` containment plus `1e-5` `StatusOptimal` parity across the 250 ms-capped MILP baselines (`BackendGo`, in-process `BackendCBC`, and Python `PuLP + CBC`).

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Auto Trial (Med) Sum (ms) | DP Trial (Med) Sum (ms) | DFS Trial (Med) Sum (ms) | MILP Go Trial (Med) Sum (ms) [Opt] | In-Process CBC Trial (Med) Sum (ms) [Opt] | Python PuLP+CBC Trial (Med) Sum (ms) [Opt] | Equal-Family `MILP Go / Auto` [95% CI] | Equal-Family `CBC / Auto` [95% CI] | Equal-Family `Python / Auto` [95% CI] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| PMAD base (`G = 10, I = 2`) | 1 (11) | 0.382 (0.0340) | 0.111 (0.0093) | 1.019 (0.0925) | 915.3 (17.0) [8/11] | 744.1 (66.6) [11/11] | 1663.4 (186.7) [11/11] | **818.2x** | **1776.5x** | **3610.8x** |
| PMAD small & medium (`I <= 10`) | 6 (66) | 94.449 (8.579) | 92.485 (8.399) | 398.412 (35.930) [2/6] | 15677.7 (1500.7) [9/66] | 12847.3 (1171.8) [27/66] | 16192.9 (1470.2) [23/66] | **435.0x** [81.6x-2318.8x] | **316.8x** [86.7x-1158.1x] | **445.7x** [94.0x-2114.0x] |
| PMAD large (`I = 12`) | 2 (10) | 292.151 (58.039) | 290.279 (57.767) | skip (>250k) | 2501.5 (500.3) [0/10] | 2552.3 (509.3) [0/10] | 2779.3 (556.0) [0/10] | **9.2x** [0.1x-1314.2x] | **9.4x** [0.1x-1156.1x] | **10.2x** [0.1x-907.6x] |
| Random-weight MAD controls (`I <= 12`) | 4 (44) | 4.858 (0.439) | 4.202 (0.372) | 298.478 (26.987) | 2227.3 (261.1) [39/44] | 3920.6 (374.5) [35/44] | 5104.7 (516.4) [34/44] | **124.2x** [22.3x-690.9x] | **610.6x** [273.2x-1364.5x] | **1197.8x** [529.8x-2708.1x] |
| **All 13 combinatorial MAD families** | 13 (131) | 391.839 (67.091) | 387.077 (66.547) | 697.909 (63.009) [7/13] | 21321.9 (2279.1) [56/131] | 20064.3 (2122.2) [73/131] | 25740.4 (2729.4) [68/131] | **171.6x** [55.7x-529.1x] | **257.7x** [88.5x-750.6x] | **397.1x** [117.7x-1340.4x] |
<!-- END GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
| Problem ID | $G \times I \times T$ | $\lambda$ | Auto Strategy | Auto Med (ms) | DP Med (ms) | DFS Med (ms) | MILP Go 250 ms | In-Process CBC 250 ms | Python PuLP+CBC 250 ms | Trial 0 Obj | Parity |
| :--- | :---: | ---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `pmad_base_g10_i2` | $10 \times 2 \times 6$ | 1.00 | `DP` | 0.0340 | 0.0093 | 0.0925 | 17.02 (8/11 opt) | 66.58 (`Optimal`) | 186.74 (`Optimal`) | 24137.0 | `OK` |
| `pmad_g6_i6_lam025` | $6 \times 6 \times 6$ | 0.25 | `DP` | 0.113 | 0.0857 | 26.995 | 250.03 (5/11 opt) | 103.02 (`Optimal`) | 183.17 (`Optimal`) | 13259.5 | `OK` |
| `pmad_g6_i10_lam10` | $6 \times 10 \times 6$ | 1.00 | `DP` | 2.679 | 2.716 | skip (>250k) | 250.10 (`TimeLimit`) | 252.44 (1/11 opt) | 275.38 (`TimeLimit`) | 14018.0 | `OK` |
| `pmad_g6_i12_lam025` | $6 \times 12 \times 6$ | 0.25 | `DP` | 18.314 | 18.237 | skip (>250k) | 250.09 (`TimeLimit`) | 252.06 (`TimeLimit`) | 267.79 (`TimeLimit`) | 9787.0 | `OK` |
| `pmad_g10_i4_lam025` | $10 \times 4 \times 6$ | 0.25 | `DP` | 0.0634 | 0.0334 | 8.935 | 250.07 (4/11 opt) | 55.50 (`Optimal`) | 153.60 (`Optimal`) | 23954.0 | `OK` |
| `pmad_g10_i8_lam10` | $10 \times 8 \times 6$ | 1.00 | `DP` | 0.765 | 0.717 | skip (>250k) | 250.17 (`TimeLimit`) | 253.20 (3/11 opt) | 283.95 (`TimeLimit`) | 21928.0 | `OK` |
| `pmad_g10_i10_lam025` | $10 \times 10 \times 6$ | 0.25 | `DP` | 4.650 | 4.585 | skip (>250k) | 250.21 (`TimeLimit`) | 252.91 (1/11 opt) | 285.29 (1/11 opt) | 22570.0 | `OK` |
| `pmad_g20_i6_lam10` | $20 \times 6 \times 6$ | 1.00 | `DP` | 0.308 | 0.262 | skip (>250k) | 250.15 (`TimeLimit`) | 254.77 (`TimeLimit`) | 288.83 (`TimeLimit`) | 43530.0 | `OK` |
| `pmad_g20_i12_lam10` | $20 \times 12 \times 6$ | 1.00 | `DP` | 39.725 | 39.529 | skip (>250k) | 250.19 (`TimeLimit`) | 257.21 (`TimeLimit`) | 288.22 (`TimeLimit`) | 38256.0 | `OK` |
| `mad_comb_rand_g2_i4` | $2 \times 4 \times 6$ | 0.00 | `BruteForce` | 0.0148 | 0.0039 | 0.0022 | 0.56 (`Optimal`) | 10.64 (`Optimal`) | 35.58 (`Optimal`) | 4601.0 | `OK` |
| `mad_comb_rand_g2_i8` | $2 \times 8 \times 6$ | 0.00 | `BruteForce` | 0.0399 | 0.0314 | 0.0184 | 3.19 (`Optimal`) | 12.61 (`Optimal`) | 46.03 (`Optimal`) | 5975.0 | `OK` |
| `mad_comb_rand_g3_i9` | $3 \times 9 \times 6$ | 0.00 | `DP` | 0.0664 | 0.0436 | 0.256 | 17.42 (`Optimal`) | 99.85 (`Optimal`) | 170.07 (`Optimal`) | 7720.0 | `OK` |
| `mad_comb_rand_g4_i12` | $4 \times 12 \times 6$ | 0.00 | `DP` | 0.318 | 0.293 | 26.710 | 239.88 (6/11 opt) | 251.43 (2/11 opt) | 264.70 (1/11 opt) | 7905.0 | `OK` |
<!-- END GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
