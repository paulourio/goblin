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
- **Unified telemetry source**: fingerprint `a236852f3ae6e83e` (working tree on top of commit `51b27246f40d45e33ed0dfd9d15645fe7688c882`), Go toolchains default `go1.27.3-X:nodwarf5` and SIMD `go1.27.3-X:simd`, Linux kernel `6.18.64-gentoo-r1-x86_64`; the documentation gate rejects any telemetry file whose commit, fingerprint, toolchain SIMD mode, or kernel differs.
- **CPU affinity**: goblin `8`; Python + CBC `8`; Python + SciPy `8`.
- **Python MILP reference**: PuLP `4.2.0`, `CBC devel (git:c1c171ec)` (`cbc`, SHA-256 `0be2af228dd0056d`, `ratioGap=1e-6`, `allowableGap=1e-6`).
- **Python LSAP reference**: SciPy `1.18.1` (`scipy.optimize.linear_sum_assignment`, C++ `rectangular_lsap`), NumPy `2.5.4`.
- **CBC subprocess spawn floor**: 6.46 ms median on a 1-variable MILP and 6.25 ms median on a 1-variable LP (measured separately for provenance; summary tables report unadjusted wall times and paired ratios without floor subtraction).
- **goblin `WithCBC()` backend**: COIN-OR CBC/CLP `devel` (commit `c1c171ec`, vendored in `third_party/Cbc` and built with `-O3 -DNDEBUG`), linked in-process through `cgo` when built with `-tags cbc` (`gb.WithCBC()`). Both Python `PuLP + CBC` and in-process `BackendCBC` run the same `c1c171ec` solver stack at matching `1e-6` relative and absolute MIP gap tolerances; untouched default settings map `MaxCutPasses` to `passC = 30` on `BackendCBC`, neither backend caps nodes by default, and both honor explicit `WithMaxNodes` and `WithMaxCutPasses` overrides.
<!-- END GENERATED:PROVENANCE -->

<!-- BEGIN GENERATED:HOST_TOPOLOGY_BULLET -->
- **Single-threaded, sequential, pinned execution**: every solve runs single-threaded (`threads=1` in CBC, one goroutine in `gb.SolveCompiled`), all harnesses run with `workers=1` on the same Linux kernel, and each harness is pinned with `taskset` to the same core recorded above. Recorded `lscpu -e` telemetry lists 30 online logical CPUs (5.8 GHz on CPUs 8, 10; 5.5 GHz on CPUs 0-7, 12-15; 4.3 GHz on CPUs 16-31) and offline CPUs 9, 11. Active hyperthread sibling pairs are 0/1, 2/3, 4/5, 6/7, 12/13, 14/15, so pinned runs also require an idle sibling; the recorded pinned CPU `8` has sibling status `offline`.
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
| Tier 1: Canonical micro-models (`N <= 26`, spawn-dominated) | 10 (110) | **321.12x** [148.05x-696.53x] | 321.12x | 0.06x | 9.9 (0.9) | 147.4 (13.7) | 1080.8 (101.5) | 399.73x [37.68x-2665.48x] |
| Tier 2: Target p90 MILPs (`30 <= N <= 84`) | 13 (143) | **18.49x** [11.40x-30.00x] | 18.49x | 0.19x | 551.5 (35.5) | 1693.9 (151.0) | 4364.2 (423.3) | 22.83x [1.33x-154.38x] |
| Tier 3: Large tail MILPs (`145 <= N <= 4036`) | 8 (40) | **9.33x** [4.57x-19.03x] | 9.33x | 0.28x | 911.1 (172.1) | 2620.9 (530.6) | 6537.3 (1110.4) | 9.55x [1.08x-60.43x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **12.05x** [7.20x-20.19x] | 13.25x | 0.22x | 1126.3 (157.4) | 2911.2 (383.3) | 6887.8 (1001.2) | 12.59x [1.33x-154.38x] |
| Tier 3 non-MAD MILPs | 4 (20) | **7.21x** [1.28x-40.53x] | 7.21x | 0.30x | 584.4 (122.7) | 1273.3 (237.0) | 2872.6 (609.5) | 5.30x [1.43x-60.43x] |
| Planted-gap MAD family (zero root LP gap by design) | 8 (64) | **24.78x** [11.25x-54.56x] | 32.45x | 0.19x | 337.2 (50.3) | 1415.9 (299.5) | 4122.2 (542.4) | 30.63x [1.08x-132.72x] |
| Random-weight MAD (negative controls) | 3 (33) | **15.31x** [0.89x-263.49x] | 15.31x | 0.20x | 324.2 (21.3) | 950.6 (95.2) | 2276.4 (250.7) | 15.83x [1.33x-103.91x] |
| All non-planted families (Tiers 1-3) | 23 (229) | **45.54x** [19.67x-105.45x] | 55.24x | 0.13x | 1135.3 (158.2) | 3046.4 (396.0) | 7860.0 (1092.7) | 43.79x [1.33x-2665.48x] |
| All 31 synthetic corpus families | 31 (293) | **38.92x** [20.52x-73.82x] | 49.18x | 0.14x | 1472.5 (208.5) | 4462.3 (695.4) | 11982.2 (1635.2) | 36.11x [1.08x-2665.48x] |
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
| `t1_mad_g2_i4` | $2 \times 4$ | 26 | 34 | **114.7x** [92.6x-132.7x] | 0.08 | 9.94 | 0.05 | 9.70 | 0.030 | 0.229 | 2400.0 | `OK` |
| `t1_mad_rand_g2_i4` | $2 \times 4$ | 26 | 34 | **56.7x** [37.7x-103.9x] | 0.64 | 34.41 | 0.60 | 34.14 | 0.037 | 0.249 | 4601.0 | `OK` |
| `t2_mad_g2_i8` | $2 \times 8$ | 34 | 38 | **53.6x** [49.3x-61.5x] | 0.18 | 9.19 | 0.14 | 8.91 | 0.035 | 0.269 | 2400.0 | `OK` |
| `t2_mad_g3_i9` | $3 \times 9$ | 54 | 54 | **37.1x** [27.7x-55.0x] | 0.27 | 9.99 | 0.20 | 9.58 | 0.084 | 0.405 | 4800.0 | `OK` |
| `t2_mad_g4_i12` | $4 \times 12$ | 84 | 72 | **29.4x** [26.9x-32.2x] | 0.42 | 12.43 | 0.33 | 11.81 | 0.081 | 0.638 | 8000.0 | `OK` |
| `t2_mad_rand_g2_i8` | $2 \times 8$ | 34 | 38 | **9.4x** [3.4x-24.7x] | 3.26 | 47.65 | 3.19 | 47.31 | 0.050 | 0.334 | 5975.0 | `OK` |
| `t2_mad_rand_g3_i9` | $3 \times 9$ | 54 | 54 | **6.8x** [1.3x-28.7x] | 17.42 | 168.63 | 17.35 | 168.19 | 0.069 | 0.467 | 7720.0 | `OK` |
| `t3_mad_g5_i20` | $5 \times 20$ | 145 | 95 | **22.6x** [16.8x-28.6x] | 0.81 | 18.49 | 0.57 | 17.32 | 0.250 | 1.101 | 12000.0 | `OK` |
| `t3_mad_g6_i30` | $6 \times 30$ | 234 | 120 | **15.7x** [10.5x-22.8x] | 1.16 | 19.23 | 0.92 | 17.44 | 0.246 | 1.809 | 16800.0 | `OK` |
| `t3_mad_g10_i100` | $10 \times 100$ | 1090 | 250 | **5.8x** [1.1x-14.4x] | 8.88 | 64.54 | 7.85 | 56.16 | 1.267 | 9.049 | 88000.0 | `OK` |
| `t3_mad_g4_i1000` | $4 \times 1000$ | 4036 | 1060 | **10.3x** [4.5x-24.8x] | 38.47 | 398.63 | 31.52 | 359.16 | 4.583 | 38.142 | 208000.0 | `OK` |
<!-- END GENERATED:MAD_PIPELINE_TABLE -->

### MAD Cross-Instance Latency Dispersion Across Randomized Instances (`Mean ± SD [95% CI]`)

<!-- BEGIN GENERATED:MAD_STATS_TABLE -->
| Problem ID | $G \times I$ | Trials | `goblin (Go)` Scalar Total (Mean $\pm$ SD [95% CI], ms) | Python `PuLP + CBC` Total (Mean $\pm$ SD [95% CI], ms) | `goblin (Go)` SIMD Total (Mean $\pm$ SD [95% CI], ms) |
| :--- | :---: | ---: | ---: | ---: | ---: |
| `t1_mad_g2_i4` | $2 \times 4$ | 11 | $0.09 \pm 0.01$ ($\pm 0.01$) | $9.87 \pm 0.51$ ($\pm 0.34$) | $0.07 \pm 0.01$ ($\pm 0.01$) |
| `t1_mad_rand_g2_i4` | $2 \times 4$ | 11 | $0.58 \pm 0.25$ ($\pm 0.17$) | $31.27 \pm 9.53$ ($\pm 6.40$) | $0.54 \pm 0.24$ ($\pm 0.16$) |
| `t2_mad_g2_i8` | $2 \times 8$ | 11 | $0.17 \pm 0.01$ ($\pm 0.00$) | $9.39 \pm 0.56$ ($\pm 0.37$) | $0.18 \pm 0.02$ ($\pm 0.01$) |
| `t2_mad_g3_i9` | $3 \times 9$ | 11 | $0.28 \pm 0.06$ ($\pm 0.04$) | $10.00 \pm 0.32$ ($\pm 0.21$) | $0.27 \pm 0.04$ ($\pm 0.03$) |
| `t2_mad_g4_i12` | $4 \times 12$ | 11 | $0.42 \pm 0.02$ ($\pm 0.01$) | $12.33 \pm 0.52$ ($\pm 0.35$) | $0.40 \pm 0.02$ ($\pm 0.01$) |
| `t2_mad_rand_g2_i8` | $2 \times 8$ | 11 | $4.44 \pm 3.49$ ($\pm 2.34$) | $36.07 \pm 16.95$ ($\pm 11.39$) | $4.43 \pm 3.54$ ($\pm 2.37$) |
| `t2_mad_rand_g3_i9` | $3 \times 9$ | 11 | $24.44 \pm 24.65$ ($\pm 16.56$) | $139.60 \pm 63.67$ ($\pm 42.77$) | $24.22 \pm 24.37$ ($\pm 16.37$) |
| `t3_mad_g5_i20` | $5 \times 20$ | 5 | $0.83 \pm 0.06$ ($\pm 0.08$) | $18.94 \pm 2.57$ ($\pm 3.19$) | $0.75 \pm 0.16$ ($\pm 0.20$) |
| `t3_mad_g6_i30` | $6 \times 30$ | 5 | $1.27 \pm 0.35$ ($\pm 0.43$) | $19.35 \pm 0.45$ ($\pm 0.56$) | $1.39 \pm 0.68$ ($\pm 0.84$) |
| `t3_mad_g10_i100` | $10 \times 100$ | 5 | $18.36 \pm 23.25$ ($\pm 28.86$) | $67.28 \pm 4.15$ ($\pm 5.15$) | $18.19 \pm 22.80$ ($\pm 28.31$) |
| `t3_mad_g4_i1000` | $4 \times 1000$ | 5 | $44.88 \pm 15.81$ ($\pm 19.62$) | $627.36 \pm 662.90$ ($\pm 822.96$) | $42.24 \pm 15.43$ ($\pm 19.16$) |
<!-- END GENERATED:MAD_STATS_TABLE -->

### MAD Solver-Core Checkpoint Progression

Checkpoints `CP4 Base` (branch-and-bound without presolve, cuts, or heuristics), `CP5 +Presolve`, and `CP6 +Cuts` run under a 250 ms time limit and a 5,000-node cap; checkpoints that stop at a limit show the limit status.

<!-- BEGIN GENERATED:MAD_CHECKPOINT_TABLE -->
| Problem ID | CP7 Full (ms / nodes / cuts) | CP6 +Cuts (ms / nodes / cuts) | CP5 +Presolve (ms / nodes) | CP4 Base (ms / nodes) | Root LP (ms) | Trial 0 Obj | Root LP Obj |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `t1_mad_g2_i4` | **0.05** (1 / 0) | 0.05 (1 / 0) | 0.07 (1) | 0.55 (4) | 0.087 | 2400.00 | 2400.00 |
| `t1_mad_rand_g2_i4` | **0.60** (2 / 0) | 0.60 (12 / 0) | 0.57 (12) | 0.81 (109) | 0.116 | 4601.00 | 4257.00 |
| `t2_mad_g2_i8` | **0.14** (1 / 0) | 0.90 (8 / 0) | 0.79 (8) | 0.79 (9) | 0.109 | 2400.00 | 2400.00 |
| `t2_mad_g3_i9` | **0.20** (1 / 0) | 0.14 (2 / 0) | 0.14 (2) | 3.23 (13) | 0.261 | 4800.00 | 4800.00 |
| `t2_mad_g4_i12` | **0.33** (1 / 0) | 3.60 (22 / 0) | 3.29 (22) | 5.93 (23) | 0.378 | 8000.00 | 8000.00 |
| `t2_mad_rand_g2_i8` | **3.19** (43 / 0) | 3.14 (112 / 0) | 3.28 (112) | 4.00 (45) | 0.158 | 5975.00 | 5894.00 |
| `t2_mad_rand_g3_i9` | **17.35** (196 / 0) | 34.35 (188 / 0) | 33.98 (188) | 86.93 (682) | 0.301 | 7720.00 | 6060.00 |
| `t3_mad_g5_i20` | **0.57** (1 / 0) | 3.27 (17 / 0) | 2.91 (17) | 0.56 (1) | 0.676 | 12000.00 | 12000.00 |
| `t3_mad_g6_i30` | **0.92** (1 / 0) | 9.21 (58 / 0) | 8.47 (58) | 14.35 (74) | 1.604 | 16800.00 | 16800.00 |
| `t3_mad_g10_i100` | **7.85** (2 / 0) | 22.59 (25 / 0) | 21.71 (25) | 250.25 (153, `TimeLimit`) | 2.677 | 88000.00 | 88000.00 |
| `t3_mad_g4_i1000` | **31.52** (1 / 0) | 33.31 (2 / 0) | 34.31 (2) | 250.44 (9, `TimeLimit`) | 59.555 | 208000.00 | 208000.00 |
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
| `t1_std_lp` | 3 | 3 | **424.5x** [192.6x-746.8x] | 0.01 | 6.42 | 0.01 | 6.38 | 0.005 | 0.047 | `OK` |
| `t1_std_lp_max` | 3 | 3 | **441.7x** [205.5x-758.6x] | 0.01 | 6.26 | 0.00 | 6.21 | 0.006 | 0.046 | `OK` |
| `t1_std_mip` | 3 | 3 | **379.5x** [105.1x-820.9x] | 0.02 | 7.27 | 0.01 | 7.22 | 0.006 | 0.051 | `OK` |
| `t1_mip_float_obj` | 3 | 3 | **766.1x** [454.4x-912.9x] | 0.01 | 7.32 | 0.00 | 7.26 | 0.004 | 0.049 | `OK` |
| `t1_whiskas` | 6 | 5 | **526.6x** [378.9x-655.9x] | 0.01 | 6.66 | 0.01 | 6.58 | 0.006 | 0.077 | `OK` |
| `t1_furniture` | 2 | 3 | **276.7x** [75.2x-973.5x] | 0.02 | 7.75 | 0.02 | 7.71 | 0.004 | 0.049 | `OK` |
| `t1_knapsack_12` | 12 | 3 | **98.6x** [47.7x-330.7x] | 0.11 | 9.25 | 0.11 | 9.15 | 0.008 | 0.084 | `OK` |
| `t1_infeasible_mip` | 2 | 1 | **2288.3x** [1888.6x-2665.5x] | 0.00 | 6.23 | 0.00 | 6.19 | 0.002 | 0.039 | `OK` |
| `t1_mad_g2_i4` | 26 | 34 | **114.7x** [92.6x-132.7x] | 0.08 | 9.94 | 0.05 | 9.70 | 0.030 | 0.229 | `OK` |
| `t1_mad_rand_g2_i4` | 26 | 34 | **56.7x** [37.7x-103.9x] | 0.64 | 34.41 | 0.60 | 34.14 | 0.037 | 0.249 | `OK` |
| `t2_mkp_30` | 30 | 6 | **10.0x** [5.1x-14.2x] | 2.43 | 28.06 | 2.41 | 27.89 | 0.020 | 0.180 | `OK` |
| `t2_mkp_50` | 50 | 8 | **4.8x** [2.1x-21.0x] | 5.19 | 18.03 | 5.16 | 17.75 | 0.032 | 0.261 | `OK` |
| `t2_cflp_36` | 36 | 11 | **54.6x** [22.4x-154.4x] | 0.18 | 10.31 | 0.15 | 10.11 | 0.020 | 0.185 | `OK` |
| `t2_cflp_49` | 49 | 13 | **33.9x** [20.1x-90.6x] | 0.35 | 10.21 | 0.33 | 10.00 | 0.026 | 0.196 | `OK` |
| `t2_gap_45` | 45 | 13 | **17.0x** [4.0x-50.0x] | 0.92 | 14.83 | 0.89 | 14.61 | 0.033 | 0.192 | `OK` |
| `t2_lotsizing_48` | 48 | 32 | **12.1x** [4.7x-30.4x] | 3.56 | 69.00 | 3.53 | 68.74 | 0.029 | 0.255 | `OK` |
| `t2_binpack_44` | 44 | 14 | **13.3x** [5.3x-26.8x] | 1.02 | 13.77 | 0.99 | 13.55 | 0.023 | 0.205 | `OK` |
| `t2_setcover_50` | 50 | 20 | **33.2x** [5.5x-75.8x] | 0.32 | 11.15 | 0.25 | 10.80 | 0.065 | 0.319 | `OK` |
| `t2_mad_g2_i8` | 34 | 38 | **53.6x** [49.3x-61.5x] | 0.18 | 9.19 | 0.14 | 8.91 | 0.035 | 0.269 | `OK` |
| `t2_mad_g3_i9` | 54 | 54 | **37.1x** [27.7x-55.0x] | 0.27 | 9.99 | 0.20 | 9.58 | 0.084 | 0.405 | `OK` |
| `t2_mad_g4_i12` | 84 | 72 | **29.4x** [26.9x-32.2x] | 0.42 | 12.43 | 0.33 | 11.81 | 0.081 | 0.638 | `OK` |
| `t2_mad_rand_g2_i8` | 34 | 38 | **9.4x** [3.4x-24.7x] | 3.26 | 47.65 | 3.19 | 47.31 | 0.050 | 0.334 | `OK` |
| `t2_mad_rand_g3_i9` | 54 | 54 | **6.8x** [1.3x-28.7x] | 17.42 | 168.63 | 17.35 | 168.19 | 0.069 | 0.467 | `OK` |
| `t3_mkp_200` | 200 | 8 | **4.3x** [3.2x-5.5x] | 24.77 | 116.63 | 24.69 | 115.99 | 0.090 | 0.645 | `OK` |
| `t3_cflp_300` | 300 | 34 | **30.4x** [7.7x-60.4x] | 6.73 | 252.31 | 6.62 | 251.33 | 0.122 | 0.994 | `OK` |
| `t3_lotsizing_504` | 504 | 336 | **2.5x** [1.4x-4.2x] | 82.94 | 158.79 | 82.70 | 156.79 | 0.244 | 1.964 | `OK` |
| `t3_sched_1000` | 1000 | 100 | **8.4x** [3.7x-12.0x] | 8.31 | 81.79 | 7.96 | 78.67 | 0.379 | 2.988 | `OK` |
| `t3_mad_g5_i20` | 145 | 95 | **22.6x** [16.8x-28.6x] | 0.81 | 18.49 | 0.57 | 17.32 | 0.250 | 1.101 | `OK` |
| `t3_mad_g6_i30` | 234 | 120 | **15.7x** [10.5x-22.8x] | 1.16 | 19.23 | 0.92 | 17.44 | 0.246 | 1.809 | `OK` |
| `t3_mad_g10_i100` | 1090 | 250 | **5.8x** [1.1x-14.4x] | 8.88 | 64.54 | 7.85 | 56.16 | 1.267 | 9.049 | `OK` |
| `t3_mad_g4_i1000` | 4036 | 1060 | **10.3x** [4.5x-24.8x] | 38.47 | 398.63 | 31.52 | 359.16 | 4.583 | 38.142 | `OK` |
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
- **Negative controls** (`n + m < 32`, no AVX2 kernel can run): 2 of 8 have a 95% interval excluding 1. Observed shifts on these micro-models reflect binary code layout and run-to-run variance under `GOEXPERIMENT=simd`, not vector execution.
- **Instances where AVX2 can run**: 4 faster, 0 slower, 19 with no detectable effect, out of 23.
<!-- END GENERATED:SIMD_SUMMARY -->

<!-- BEGIN GENERATED:SIMD_EFFECT_TABLE -->
| Problem ID | `n + m` | AVX2 `Dot64`/`Axpy64` reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `t1_std_lp` | 6 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.71x [0.51x-0.99x] | 0.005 | 0.007 | 11 |
| `t1_std_lp_max` | 6 | no (control) | identical source | 0.88x [0.74x-1.05x] | 0.004 | 0.005 | 11 |
| `t1_std_mip` | 6 | no (control) | identical source; interval excludes 1 (build/run effect) | 0.84x [0.73x-0.96x] | 0.006 | 0.007 | 11 |
| `t1_mip_float_obj` | 6 | no (control) | identical source | 0.92x [0.80x-1.07x] | 0.004 | 0.005 | 11 |
| `t1_whiskas` | 11 | no (control) | identical source | 0.93x [0.84x-1.03x] | 0.005 | 0.005 | 11 |
| `t1_furniture` | 5 | no (control) | identical source | 0.92x [0.84x-1.01x] | 0.017 | 0.017 | 11 |
| `t1_knapsack_12` | 15 | no (control) | identical source | 0.99x [0.97x-1.01x] | 0.105 | 0.103 | 11 |
| `t1_infeasible_mip` | 3 | no (control) | identical source | 1.01x [0.97x-1.04x] | 0.000 | 0.000 | 11 |
| `t1_mad_g2_i4` | 60 | possible | SIMD faster | 1.19x [1.11x-1.28x] | 0.054 | 0.045 | 11 |
| `t1_mad_rand_g2_i4` | 60 | possible | SIMD faster | 1.09x [1.05x-1.13x] | 0.600 | 0.573 | 11 |
| `t2_mkp_30` | 36 | possible | no detectable effect | 1.00x [0.99x-1.01x] | 2.414 | 2.435 | 11 |
| `t2_mkp_50` | 58 | possible | no detectable effect | 1.04x [0.97x-1.11x] | 5.158 | 5.078 | 11 |
| `t2_cflp_36` | 47 | possible | no detectable effect | 0.99x [0.98x-1.01x] | 0.153 | 0.153 | 11 |
| `t2_cflp_49` | 62 | possible | no detectable effect | 1.01x [0.99x-1.03x] | 0.329 | 0.315 | 11 |
| `t2_gap_45` | 58 | possible | no detectable effect | 1.01x [0.98x-1.04x] | 0.893 | 0.868 | 11 |
| `t2_lotsizing_48` | 80 | possible | no detectable effect | 0.95x [0.89x-1.02x] | 3.526 | 3.584 | 11 |
| `t2_binpack_44` | 58 | possible | no detectable effect | 0.97x [0.92x-1.02x] | 0.994 | 1.015 | 11 |
| `t2_setcover_50` | 70 | possible | no detectable effect | 1.17x [0.98x-1.40x] | 0.245 | 0.191 | 11 |
| `t2_mad_g2_i8` | 72 | possible | no detectable effect | 0.99x [0.94x-1.04x] | 0.140 | 0.142 | 11 |
| `t2_mad_g3_i9` | 108 | possible | no detectable effect | 0.99x [0.86x-1.14x] | 0.195 | 0.187 | 11 |
| `t2_mad_g4_i12` | 156 | possible | SIMD faster | 1.04x [1.03x-1.06x] | 0.332 | 0.320 | 11 |
| `t2_mad_rand_g2_i8` | 72 | possible | no detectable effect | 1.01x [0.99x-1.04x] | 3.186 | 3.210 | 11 |
| `t2_mad_rand_g3_i9` | 108 | possible | no detectable effect | 1.01x [1.00x-1.02x] | 17.353 | 17.311 | 11 |
| `t3_mkp_200` | 208 | possible | SIMD faster | 1.06x [1.05x-1.07x] | 24.691 | 22.963 | 5 |
| `t3_cflp_300` | 334 | possible | no detectable effect | 1.07x [0.97x-1.18x] | 6.625 | 6.255 | 5 |
| `t3_lotsizing_504` | 840 | possible | no detectable effect | 1.00x [0.97x-1.02x] | 82.695 | 83.860 | 5 |
| `t3_sched_1000` | 1100 | possible | no detectable effect | 1.03x [0.93x-1.15x] | 7.955 | 8.813 | 5 |
| `t3_mad_g5_i20` | 240 | possible | no detectable effect | 1.10x [0.89x-1.36x] | 0.575 | 0.497 | 5 |
| `t3_mad_g6_i30` | 354 | possible | no detectable effect | 0.97x [0.76x-1.23x] | 0.917 | 0.917 | 5 |
| `t3_mad_g10_i100` | 1340 | possible | no detectable effect | 1.00x [0.95x-1.04x] | 7.854 | 7.647 | 5 |
| `t3_mad_g4_i1000` | 5096 | possible | no detectable effect | 1.07x [1.00x-1.15x] | 31.515 | 28.824 | 5 |
<!-- END GENERATED:SIMD_EFFECT_TABLE -->

---

## 6. Full Corpus Solver-Core Checkpoint Progression

<!-- BEGIN GENERATED:FULL_CHECKPOINT_TABLE -->
| Problem ID | CP7 Full (ms / nodes / cuts) | CP6 +Cuts (ms / nodes / cuts) | CP5 +Presolve (ms / nodes) | CP4 Base (ms / nodes) | Root LP (ms) | Trial 0 Obj | Root LP Obj |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `t1_std_lp` | **0.01** (1 / 0) | 0.00 (1 / 0) | 0.00 (1) | 0.00 (1) | 0.003 | 54.00 | 54.00 |
| `t1_std_lp_max` | **0.00** (1 / 0) | 0.00 (1 / 0) | 0.00 (1) | 0.00 (1) | 0.002 | 80.00 | 80.00 |
| `t1_std_mip` | **0.01** (1 / 0) | 0.00 (1 / 0) | 0.00 (1) | 0.01 (3) | 0.002 | 64.00 | 58.00 |
| `t1_mip_float_obj` | **0.00** (1 / 0) | 0.00 (1 / 0) | 0.00 (1) | 0.01 (3) | 0.002 | 64.95 | 58.90 |
| `t1_whiskas` | **0.01** (1 / 0) | 0.00 (1 / 0) | 0.01 (1) | 0.00 (1) | 0.003 | 0.52 | 0.52 |
| `t1_furniture` | **0.02** (1 / 0) | 0.01 (1 / 0) | 0.01 (1) | 0.01 (1) | 0.003 | 1075.00 | 1075.00 |
| `t1_knapsack_12` | **0.11** (1 / 8) | 0.12 (2 / 8) | 0.16 (18) | 0.25 (35) | 0.008 | 513.24 | 578.65 |
| `t1_infeasible_mip` | **0.00** (0 / 0) | 0.00 (0 / 0) | 0.00 (0) | 0.00 (0) | 0.002 | 0.00 | 1.50 |
| `t1_mad_g2_i4` | **0.05** (1 / 0) | 0.05 (1 / 0) | 0.07 (1) | 0.55 (4) | 0.087 | 2400.00 | 2400.00 |
| `t1_mad_rand_g2_i4` | **0.60** (2 / 0) | 0.60 (12 / 0) | 0.57 (12) | 0.81 (109) | 0.116 | 4601.00 | 4257.00 |
| `t2_mkp_30` | **2.41** (5 / 9) | 3.28 (40 / 9) | 1.20 (51) | 1.11 (61) | 0.029 | 1917.24 | 1966.92 |
| `t2_mkp_50` | **5.16** (1 / 4) | 16.11 (2 / 4) | 6.17 (118) | 5.44 (111) | 0.045 | 2620.01 | 2648.37 |
| `t2_cflp_36` | **0.15** (1 / 2) | 0.25 (3 / 2) | 0.18 (7) | 0.19 (7) | 0.029 | 801.17 | 781.97 |
| `t2_cflp_49` | **0.33** (1 / 10) | 0.62 (4 / 10) | 0.32 (9) | 0.30 (9) | 0.035 | 909.02 | 827.30 |
| `t2_gap_45` | **0.89** (1 / 9) | 0.42 (1 / 9) | 1.81 (41) | 2.15 (60) | 0.029 | 195.18 | 178.04 |
| `t2_lotsizing_48` | **3.53** (2 / 37) | 8.13 (25 / 37) | 3.33 (162) | 3.72 (199) | 0.063 | 2245.81 | 2052.34 |
| `t2_binpack_44` | **0.99** (2 / 6) | 1.51 (5 / 6) | 9.25 (772) | 30.07 (1941) | 0.029 | 30.32 | 29.30 |
| `t2_setcover_50` | **0.25** (1 / 6) | 0.39 (2 / 6) | 0.69 (6) | 0.68 (6) | 0.052 | 58.10 | 56.84 |
| `t2_mad_g2_i8` | **0.14** (1 / 0) | 0.90 (8 / 0) | 0.79 (8) | 0.79 (9) | 0.109 | 2400.00 | 2400.00 |
| `t2_mad_g3_i9` | **0.20** (1 / 0) | 0.14 (2 / 0) | 0.14 (2) | 3.23 (13) | 0.261 | 4800.00 | 4800.00 |
| `t2_mad_g4_i12` | **0.33** (1 / 0) | 3.60 (22 / 0) | 3.29 (22) | 5.93 (23) | 0.378 | 8000.00 | 8000.00 |
| `t2_mad_rand_g2_i8` | **3.19** (43 / 0) | 3.14 (112 / 0) | 3.28 (112) | 4.00 (45) | 0.158 | 5975.00 | 5894.00 |
| `t2_mad_rand_g3_i9` | **17.35** (196 / 0) | 34.35 (188 / 0) | 33.98 (188) | 86.93 (682) | 0.301 | 7720.00 | 6060.00 |
| `t3_mkp_200` | **24.69** (250 / 14) | 111.82 (1135 / 16) | 230.15 (5000, `NodeLimit`) | 214.07 (5000, `NodeLimit`) | 0.131 | 12906.80 | 12955.46 |
| `t3_cflp_300` | **6.62** (1 / 28) | 19.46 (54 / 34) | 9.37 (116) | 9.38 (118) | 0.188 | 2187.30 | 2081.53 |
| `t3_lotsizing_504` | **82.70** (2 / 206) | 123.28 (376 / 206) | 250.01 (2753, `TimeLimit`) | 250.06 (2849, `TimeLimit`) | 0.741 | 13120.44 | 10518.99 |
| `t3_sched_1000` | **7.96** (31 / 55) | 28.29 (87 / 53) | 250.05 (1685, `TimeLimit`) | 250.08 (1698, `TimeLimit`) | 0.230 | 46818.28 | 46971.09 |
| `t3_mad_g5_i20` | **0.57** (1 / 0) | 3.27 (17 / 0) | 2.91 (17) | 0.56 (1) | 0.676 | 12000.00 | 12000.00 |
| `t3_mad_g6_i30` | **0.92** (1 / 0) | 9.21 (58 / 0) | 8.47 (58) | 14.35 (74) | 1.604 | 16800.00 | 16800.00 |
| `t3_mad_g10_i100` | **7.85** (2 / 0) | 22.59 (25 / 0) | 21.71 (25) | 250.25 (153, `TimeLimit`) | 2.677 | 88000.00 | 88000.00 |
| `t3_mad_g4_i1000` | **31.52** (1 / 0) | 33.31 (2 / 0) | 34.31 (2) | 250.44 (9, `TimeLimit`) | 59.555 | 208000.00 | 208000.00 |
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
| Tier 1: Micro/Small (`N <= 32`) | 6 (66) | **1.29x** [1.08x-1.54x] | 1.29x | 3.78x | 0.245 (0.0204) | 0.319 (0.0290) | 1.41x [0.33x-2.39x] |
| Tier 2: Medium / Target p90 (`64 <= N <= 256`) | 9 (99) | **2.89x** [1.89x-4.42x] | 2.89x | 2.75x | 9.805 (0.831) | 32.832 (2.975) | 2.54x [1.01x-16.15x] |
| Tier 3: Large Tail (`500 <= N <= 2000`) | 7 (35) | **2.76x** [1.78x-4.28x] | 2.76x | 3.49x | 241.835 (47.322) | 995.538 (195.880) | 2.49x [1.42x-5.65x] |
| Square families ($m = n$) | 16 (146) | **2.57x** [1.88x-3.52x] | 2.49x | 3.46x | 246.781 (47.280) | 1017.706 (196.904) | 2.16x [0.33x-16.15x] |
| Rectangular families ($m \neq n$, wide and tall) | 6 (54) | **1.68x** [1.15x-2.44x] | 1.57x | 2.71x | 5.104 (0.894) | 10.983 (1.980) | 1.89x [0.63x-2.54x] |
| Degenerate / structured (ties, rank-1, geometric, sparse) | 7 (65) | **2.14x** [1.14x-4.02x] | 2.25x | 2.60x | 37.519 (6.520) | 65.349 (11.046) | 1.74x [0.72x-16.15x] |
| **All 22 synthetic LSAP families** | 22 (200) | **2.29x** [1.78x-2.93x] | 2.20x | 3.23x | 251.885 (48.174) | 1028.689 (198.884) | 1.97x [0.33x-16.15x] |
<!-- END GENERATED:ASSIGN_TIER_SUMMARY_TABLE -->

### 7.2 Full 22-Family LSAP Pipeline Comparison

<!-- BEGIN GENERATED:ASSIGN_PIPELINE_TABLE -->
| Problem ID | Shape ($m \times n$) | Family | Paired `SciPy Solve / goblin` | GoSolve Med (ms) | SciPySolve Med (ms) | GoTotal Med (ms) | SciPyTotal Med (ms) | Go Solve Mean $\pm$ SD (ms) | SciPy Solve Mean $\pm$ SD (ms) | Trial 0 Obj | Parity |
| :--- | :---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `a1_canon_4x4` | $4 \times 4$ | `canonical` | **1.31x** | 0.0006 | 0.0010 | 0.0007 | 0.0126 | $0.0010 \pm 0.0011$ | $0.0010 \pm 0.0002$ | 275.00 | `OK` |
| `a1_unif_10x10` | $10 \times 10$ | `uniform` | **1.28x** | 0.0019 | 0.0024 | 0.0021 | 0.0103 | $0.0020 \pm 0.0007$ | $0.0024 \pm 0.0005$ | 18107.93 | `OK` |
| `a1_ties_20x20` | $20 \times 20$ | `integer_ties` | **1.49x** | 0.0037 | 0.0062 | 0.0055 | 0.0152 | $0.0042 \pm 0.0018$ | $0.0061 \pm 0.0016$ | 4.00 | `OK` |
| `a1_wide_16x32` | $16 \times 32$ | `wide` | **1.05x** | 0.0038 | 0.0040 | 0.0055 | 0.0144 | $0.0039 \pm 0.0011$ | $0.0040 \pm 0.0008$ | 5044.66 | `OK` |
| `a1_tall_32x16` | $32 \times 16$ | `tall` | **1.08x** | 0.0039 | 0.0045 | 0.0057 | 0.0151 | $0.0043 \pm 0.0014$ | $0.0045 \pm 0.0008$ | 2840.65 | `OK` |
| `a1_sparse_24x24` | $24 \times 24$ | `sparse` | **1.62x** | 0.0065 | 0.0110 | 0.0117 | 0.0323 | $0.0069 \pm 0.0020$ | $0.0111 \pm 0.0023$ | 2261.00 | `OK` |
| `a2_unif_64x64` | $64 \times 64$ | `uniform` | **2.58x** | 0.0286 | 0.0704 | 0.0406 | 0.0963 | $0.0271 \pm 0.0063$ | $0.0687 \pm 0.0099$ | 16825.55 | `OK` |
| `a2_unif_100x100` | $100 \times 100$ | `uniform` | **3.33x** | 0.0535 | 0.176 | 0.0710 | 0.226 | $0.0530 \pm 0.0057$ | $0.177 \pm 0.0252$ | 15794.03 | `OK` |
| `a2_ties_100x100` | $100 \times 100$ | `integer_ties` | **1.96x** | 0.0493 | 0.0937 | 0.0736 | 0.141 | $0.0498 \pm 0.0108$ | $0.0966 \pm 0.0144$ | 1.00 | `OK` |
| `a2_geom_100x100` | $100 \times 100$ | `geometric` | **1.63x** | 0.143 | 0.222 | 0.153 | 0.271 | $0.148 \pm 0.0480$ | $0.236 \pm 0.0453$ | 610058.93 | `OK` |
| `a2_rank1_100x100` | $100 \times 100$ | `rank1` | **9.92x** | 0.0600 | 0.691 | 0.0797 | 0.767 | $0.115 \pm 0.197$ | $0.687 \pm 0.0179$ | 20173201.47 | `OK` |
| `a2_wide_80x200` | $80 \times 200$ | `wide` | **2.07x** | 0.0353 | 0.0693 | 0.0609 | 0.143 | $0.0348 \pm 0.0028$ | $0.0722 \pm 0.0095$ | 3410.92 | `OK` |
| `a2_tall_200x80` | $200 \times 80$ | `tall` | **1.88x** | 0.0407 | 0.0798 | 0.0801 | 0.153 | $0.0430 \pm 0.0067$ | $0.0804 \pm 0.0071$ | 4329.48 | `OK` |
| `a2_max_128x128` | $128 \times 128$ | `maximize` | **3.49x** | 0.0822 | 0.287 | 0.113 | 0.363 | $0.0839 \pm 0.0110$ | $0.292 \pm 0.0331$ | 1233885.41 | `OK` |
| `a2_unif_256x256` | $256 \times 256$ | `uniform` | **3.81x** | 0.338 | 1.286 | 0.444 | 1.686 | $0.337 \pm 0.0516$ | $1.274 \pm 0.123$ | 14858.73 | `OK` |
| `a3_unif_500x500` | $500 \times 500$ | `uniform` | **4.12x** | 1.223 | 5.251 | 1.799 | 8.004 | $1.302 \pm 0.152$ | $5.353 \pm 0.394$ | 16720.22 | `OK` |
| `a3_ties_500x500` | $500 \times 500$ | `integer_ties` | **1.68x** | 0.911 | 1.512 | 1.472 | 4.102 | $0.895 \pm 0.0417$ | $1.506 \pm 0.0483$ | 0.00 | `OK` |
| `a3_geom_500x500` | $500 \times 500$ | `geometric` | **1.60x** | 5.346 | 8.511 | 5.892 | 9.510 | $5.895 \pm 2.197$ | $9.282 \pm 2.679$ | 1396753.69 | `OK` |
| `a3_wide_250x1000` | $250 \times 1000$ | `wide` | **2.38x** | 0.367 | 0.839 | 0.746 | 3.702 | $0.361 \pm 0.0333$ | $0.857 \pm 0.0601$ | 2515.07 | `OK` |
| `a3_tall_1000x250` | $1000 \times 250$ | `tall` | **2.10x** | 0.443 | 0.984 | 0.859 | 3.741 | $0.471 \pm 0.0515$ | $0.985 \pm 0.0301$ | 2394.37 | `OK` |
| `a3_unif_1000x1000` | $1000 \times 1000$ | `uniform` | **4.75x** | 6.012 | 28.499 | 7.873 | 36.456 | $6.110 \pm 0.384$ | $29.047 \pm 2.164$ | 16203.23 | `OK` |
| `a3_unif_2000x2000` | $2000 \times 2000$ | `uniform` | **4.61x** | 33.021 | 150.284 | 41.798 | 197.840 | $33.332 \pm 5.918$ | $152.077 \pm 10.671$ | 16450.52 | `OK` |
<!-- END GENERATED:ASSIGN_PIPELINE_TABLE -->

### 7.3 LSAP Scalar vs. `GOEXPERIMENT=simd`

In [`assign/solver.go`](../assign/solver.go), [`simd.AllAbsLE64With`](../internal/simd/kernels_amd64.go) and [`simd.ValidateAndNegate64With`](../internal/simd/assign_amd64.go) validate finite cost bounds via AVX2 checks whenever `len(cost) >= 32` (while the fused `colReduceValidateSquare` fast path skips `AllAbsLE64With` on finite square `Minimize` matrices and dispatches `ColReduceValidateRows64With` only for $n \ge 32$), [`simd.Transpose64With`](../internal/simd/assign_amd64.go) handles tall transposes with $\text{rows} \ge 8$ and $\text{cols} \ge 8$, [`simd.MinReducedSkip64With`](../internal/simd/assign_amd64.go) accelerates reduction-transfer slack scans in `preprocessSquareJV` ($n \ge 32$), [`simd.Min2ReducedRow64With`](../internal/simd/kernels_amd64.go) accelerates first/second reduced-minimum scans in `preprocessRectangularBV` and `augmentingRowReduction` at `minAVX2Min2Len = 256` (`minAVX512Min2Len = 128`), and [`simd.InitReducedRow64With`](../internal/simd/kernels_amd64.go) runs on a slice of length $\max(m, n) \ge 32$ at the start of each Dijkstra augmentation. All vector kernels clean upper `YMM` state via `StoreArray` + `ClearAVXUpperBits()` (`VZEROUPPER`) before scalar operations; exact per-family verdicts appear in the generated table below.

<!-- BEGIN GENERATED:ASSIGN_SIMD_SUMMARY -->
- **Negative controls** (`max(rows, cols) < 32` with no `>= 8x8` tall transpose and either fused square `Minimize` non-sparse path or `rows * cols < 32`, so no AVX2 kernel runs): 2 of 3 have a 95% interval excluding 1.
- **Instances where AVX2 kernels run** (`max(rows, cols) >= 32`, tall `rows > cols` with `>= 8x8`, or fallback `AllAbsLE64`/`ValidateAndNegate64` at `rows * cols >= 32`): 17 faster, 0 slower, 2 with no detectable effect, out of 19.
<!-- END GENERATED:ASSIGN_SIMD_SUMMARY -->

<!-- BEGIN GENERATED:ASSIGN_SIMD_TABLE -->
| Problem ID | Shape ($m \times n$) | `max(m, n)` | AVX2 kernels reachable | Verdict | Paired `scalar / SIMD` GeoMean [95% CI] | Scalar Solve (ms) | SIMD Solve (ms) | Trials |
| :--- | :---: | ---: | :---: | :--- | ---: | ---: | ---: | ---: |
| `a1_canon_4x4` | $4 \times 4$ | 4 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.53x [1.01x-2.30x] | 0.0006 | 0.0005 | 11 |
| `a1_unif_10x10` | $10 \times 10$ | 10 | no (control) | identical source; interval excludes 1 (build/run effect) | 1.19x [1.00x-1.42x] | 0.0019 | 0.0016 | 11 |
| `a1_ties_20x20` | $20 \times 20$ | 20 | no (control) | identical source | 1.04x [0.90x-1.21x] | 0.0037 | 0.0038 | 11 |
| `a1_wide_16x32` | $16 \times 32$ | 32 | possible | SIMD faster | 1.19x [1.04x-1.36x] | 0.0038 | 0.0034 | 11 |
| `a1_tall_32x16` | $32 \times 16$ | 32 | possible | SIMD faster | 1.24x [1.10x-1.41x] | 0.0039 | 0.0032 | 11 |
| `a1_sparse_24x24` | $24 \times 24$ | 24 | possible | no detectable effect | 0.98x [0.92x-1.05x] | 0.0065 | 0.0066 | 11 |
| `a2_unif_64x64` | $64 \times 64$ | 64 | possible | SIMD faster | 1.24x [1.15x-1.34x] | 0.0286 | 0.0238 | 11 |
| `a2_unif_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.21x [1.10x-1.34x] | 0.0535 | 0.0436 | 11 |
| `a2_ties_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.68x [1.48x-1.91x] | 0.0493 | 0.0308 | 11 |
| `a2_geom_100x100` | $100 \times 100$ | 100 | possible | SIMD faster | 1.69x [1.63x-1.76x] | 0.143 | 0.0844 | 11 |
| `a2_rank1_100x100` | $100 \times 100$ | 100 | possible | no detectable effect | 1.50x [0.90x-2.49x] | 0.0600 | 0.0485 | 11 |
| `a2_wide_80x200` | $80 \times 200$ | 200 | possible | SIMD faster | 1.24x [1.17x-1.31x] | 0.0353 | 0.0294 | 11 |
| `a2_tall_200x80` | $200 \times 80$ | 200 | possible | SIMD faster | 1.31x [1.07x-1.61x] | 0.0407 | 0.0309 | 11 |
| `a2_max_128x128` | $128 \times 128$ | 128 | possible | SIMD faster | 1.32x [1.18x-1.49x] | 0.0822 | 0.0591 | 11 |
| `a2_unif_256x256` | $256 \times 256$ | 256 | possible | SIMD faster | 1.58x [1.49x-1.67x] | 0.338 | 0.201 | 11 |
| `a3_unif_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 1.65x [1.55x-1.75x] | 1.223 | 0.756 | 5 |
| `a3_ties_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.45x [2.27x-2.64x] | 0.911 | 0.359 | 5 |
| `a3_geom_500x500` | $500 \times 500$ | 500 | possible | SIMD faster | 2.55x [2.38x-2.72x] | 5.346 | 2.058 | 5 |
| `a3_wide_250x1000` | $250 \times 1000$ | 1000 | possible | SIMD faster | 1.79x [1.61x-1.99x] | 0.367 | 0.211 | 5 |
| `a3_tall_1000x250` | $1000 \times 250$ | 1000 | possible | SIMD faster | 1.55x [1.32x-1.83x] | 0.443 | 0.311 | 5 |
| `a3_unif_1000x1000` | $1000 \times 1000$ | 1000 | possible | SIMD faster | 1.62x [1.48x-1.78x] | 6.012 | 3.734 | 5 |
| `a3_unif_2000x2000` | $2000 \times 2000$ | 2000 | possible | SIMD faster | 1.44x [1.36x-1.52x] | 33.021 | 23.276 | 5 |
<!-- END GENERATED:ASSIGN_SIMD_TABLE -->

---

## 8. Production Binary Footprint and Linker Dead-Code Elimination

The `goblin-bench -binary-size` mode compiles four standalone `CGO_ENABLED=0` programs in an isolated temporary module against the live workspace across both default `go build` and `GOEXPERIMENT=simd`, saving compiled artifact sizes and `go tool nm -size` symbol counts to `bench/results/goblin_binary_size.json`. [`ValidateBinarySizeTelemetry`](../bench/docgen.go) rejects the telemetry bundle if `assign_default` links any `math/big`, `encoding/json`, `VIPR`, or `Certif` symbols, if `goblin_default` links any `encoding/json`, `VIPR`, or `Certif` symbols, or if any profile links `encoding/json`:

<!-- BEGIN GENERATED:BINARY_SIZE_TABLE -->
| Profile | Default Raw / Stripped (KiB) | `GOEXPERIMENT=simd` Raw / Stripped (KiB) | Stripped Delta vs. Default | `goblin` Text (KiB) | `math/big` Syms | `encoding/json` Syms | `VIPR` Syms | `Certif` Syms |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `assign` default (`LinearSum` + `SolveInto`) | 2822.7 / **1768.2** | 2858.1 / **1832.2** | baseline | 118.7 | `0` | `0` | `0` | `0` |
| `assign` certified (`+ assign.WithCertified(true)`) | 2943.0 / **1844.2** | 2980.7 / **1916.2** | +76.0 KiB (+4.3%) | 177.2 | `0` | `0` | `0` | `17` |
| `goblin` default (`Model.Solve`, `DefaultOptions`) | 6062.5 / **3868.2** | 5942.4 / **3888.2** | baseline | 1224.6 | `131` | `0` | `0` | `0` |
| `goblin` certified + VIPR (`+ WithCertified + WithVIPRTrace`) | 7626.6 / **4928.2** | 7478.4 / **4948.2** | +1060.0 KiB (+27.4%) | 1861.6 | `151` | `0` | `241` | `21` |
<!-- END GENERATED:BINARY_SIZE_TABLE -->

---

## 9. Pure-Go vs. In-Process C++ CBC Performance Analysis

Comparing isolated unpresolved `Root LP` timings, paired trial ratios, and solver-core checkpoints (`CP5 +Presolve`, `CP6 +Cuts`, `CP7 Full`) between `BackendGo` and in-process `BackendCBC` (`c1c171ec`) removes Python MPS formatting and OS process-spawn overhead across all 31 synthetic families and highlights four structural trade-offs on large degenerate LPs and heavy-tail branch-and-cut models:

<!-- BEGIN GENERATED:CBC_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Equal-Family `BackendCBC / BackendGo` Total [Clustered 95% CI] | Equal-Family `BackendCBC / BackendGo` Solve [Clustered 95% CI] | `BackendGo` Trial (Med) Sum (ms) | `BackendCBC` Trial (Med) Sum (ms) | Per-Instance `CBC / Go` Total Median [Min-Max] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: |
| Tier 1: Micro-models (`N <= 26`) | 10 (110) | **17.47x** [6.79x-44.94x] | **36.79x** [11.18x-121.07x] | 9.9 (0.9) | 147.4 (13.7) | 14.44x [0.99x-133.70x] |
| Tier 2: Medium MILPs (`30 <= N <= 84`) | 13 (143) | **5.27x** [3.94x-7.04x] | **5.87x** [4.17x-8.25x] | 551.5 (35.5) | 1693.9 (151.0) | 5.58x [0.56x-44.34x] |
| Tier 3: Large MILPs (`145 <= N <= 4036`) | 8 (40) | **3.61x** [2.12x-6.14x] | **4.00x** [2.24x-7.12x] | 911.1 (172.1) | 2620.9 (530.6) | 3.59x [0.39x-12.00x] |
| **Tier 2+3 non-planted MILPs (solver-dominated)** | 14 (130) | **4.48x** [3.11x-6.47x] | **4.75x** [3.17x-7.10x] | 1126.3 (157.4) | 2911.2 (383.3) | 5.32x [0.56x-44.34x] |
| All 31 synthetic families | 31 (293) | **7.03x** [4.75x-10.41x] | **9.61x** [5.73x-16.10x] | 1472.5 (208.5) | 4462.3 (695.4) | 6.72x [0.39x-133.70x] |
<!-- END GENERATED:CBC_SUMMARY_TABLE -->

### 9.1 MAD Group-Item Allocation (`BackendGo` vs. `BackendCBC` and `COIN-OR CLP`)

The 11 MAD corpus families ($N = G(I + T + 3)$ variables, $M = G(2T + 3) + I$ constraints) separate solver behavior into three scaling regimes:

<!-- BEGIN GENERATED:MAD_CBC_GAP_TABLE -->
| Problem ID | $G \times I$ ($N \times M$) | Paired `Go / CBC` | Go Total Med (ms) | CBC Total Med (ms) | Root LP (`Go / CBC`) | Go Solve (ms / nodes / iters) | CBC Solve (ms / nodes / iters) | Go Root LP (ms / iters) | CBC Root LP (ms / iters) |
| :--- | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `t1_mad_g2_i4` | $2 \times 4$ ($26 \times 34$) | **0.08x** | 0.08 | 1.09 | 0.61x | 0.05 (1 / 19) | 1.06 (0 / 0) | 0.087 (28) | 0.141 (19) |
| `t1_mad_rand_g2_i4` | $2 \times 4$ ($26 \times 34$) | **0.08x** | 0.64 | 7.12 | 0.78x | 0.60 (2 / 72) | 7.08 (14 / 44) | 0.116 (30) | 0.149 (18) |
| `t2_mad_g2_i8` | $2 \times 8$ ($34 \times 38$) | **0.14x** | 0.18 | 1.21 | 0.74x | 0.14 (1 / 26) | 1.17 (0 / 0) | 0.109 (33) | 0.148 (21) |
| `t2_mad_g3_i9` | $3 \times 9$ ($54 \times 54$) | **0.17x** | 0.27 | 1.60 | 1.00x | 0.20 (1 / 40) | 1.54 (0 / 0) | 0.261 (58) | 0.261 (40) |
| `t2_mad_g4_i12` | $4 \times 12$ ($84 \times 72$) | **0.19x** | 0.42 | 1.97 | 0.93x | 0.33 (1 / 51) | 1.89 (0 / 0) | 0.378 (80) | 0.407 (63) |
| `t2_mad_rand_g2_i8` | $2 \times 8$ ($34 \times 38$) | **0.33x** | 3.26 | 11.06 | 0.90x | 3.19 (43 / 483) | 11.02 (28 / 146) | 0.158 (38) | 0.176 (24) |
| `t2_mad_rand_g3_i9` | $3 \times 9$ ($54 \times 54$) | **0.33x** | 17.42 | 77.07 | 1.04x | 17.35 (196 / 2289) | 77.00 (350 / 1352) | 0.301 (65) | 0.290 (54) |
| `t3_mad_g5_i20` | $5 \times 20$ ($145 \times 95$) | **0.14x** | 0.81 | 5.93 | 1.05x | 0.57 (1 / 75) | 5.79 (0 / 0) | 0.676 (91) | 0.644 (94) |
| `t3_mad_g6_i30` | $6 \times 30$ ($234 \times 120$) | **0.30x** | 1.16 | 3.99 | 1.49x | 0.92 (1 / 98) | 3.75 (0 / 0) | 1.604 (244) | 1.074 (149) |
| `t3_mad_g10_i100` | $10 \times 100$ ($1090 \times 250$) | **0.45x** | 8.88 | 26.12 | 0.71x | 7.85 (2 / 377) | 25.20 (0 / 0) | 2.677 (224) | 3.771 (319) |
| `t3_mad_g4_i1000` | $4 \times 1000$ ($4036 \times 1060$) | **0.22x** | 38.47 | 257.55 | 1.56x | 31.52 (1 / 2439) | 253.01 (0 / 0) | 59.555 (1900) | 38.159 (3128) |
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
| `t3_mkp_200` | $200 \times 8$ | **0.55x** | $24.54 \pm 13.44$ | $41.30 \pm 19.42$ | 24.69 (250 / 2860) | 50.56 (154 / 1145) | 111.82 (1135 / 16) | 230.15 (5000, `NodeLimit`) |
| `t2_mkp_50` | $50 \times 8$ | **0.44x** | $7.34 \pm 7.68$ | $12.68 \pm 9.44$ | 5.16 (1 / 20) | 8.64 (0 / 8) | 16.11 (2 / 4) | 6.17 (118) |
| `t2_binpack_44` | $44 \times 14$ | **0.17x** | $1.31 \pm 0.87$ | $6.60 \pm 2.18$ | 0.99 (2 / 43) | 6.02 (0 / 8) | 1.51 (5 / 6) | 9.25 (772) |
| `t3_cflp_300` | $300 \times 34$ | **0.14x** | $8.75 \pm 5.78$ | $55.98 \pm 11.82$ | 6.62 (1 / 119) | 50.62 (18 / 483) | 19.46 (54 / 34) | 9.37 (116) |
| `t3_lotsizing_504` | $504 \times 336$ | **0.69x** | $72.51 \pm 46.86$ | $94.08 \pm 57.80$ | 82.70 (2 / 1351) | 72.65 (10 / 377) | 123.28 (376 / 206) | 250.01 (2753, `TimeLimit`) |
| `t3_sched_1000` | $1000 \times 100$ | **0.16x** | $11.07 \pm 6.47$ | $63.30 \pm 4.94$ | 7.96 (31 / 917) | 61.57 (0 / 76) | 28.29 (87 / 53) | 250.05 (1685, `TimeLimit`) |
<!-- END GENERATED:NON_MAD_CBC_GAP_TABLE -->

<!-- BEGIN GENERATED:NON_MAD_CBC_NOTES -->
- **Bin-packing tail behavior on `t2_binpack_44`**: pure-Go `BackendGo` ($1.31 \pm 0.87$ ms mean, 1.02 ms median) leads in-process `BackendCBC` ($6.60 \pm 2.18$ ms mean, 6.06 ms median) with a **5.80x** `BackendCBC / BackendGo` geometric-mean speedup (`Go / CBC = 0.17x`), running slower on 0 of 11 trials (peaking at 3.11 ms vs. 12.00 ms), with `CP5 +Presolve` at 9.25 ms vs. `CP6 +Cuts` at 1.51 ms.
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
Automated formal inventory across the workspace covers `26` Lean files (`56,812` LOC: `1,400` authored `theorem` and `lemma` declarations, `6,092` kernel `TheoremInfo` entries, and `237` axiom locks), `6` Go certification files (`22,121` LOC) paired with `33` formal and certified test files (`37,948` LOC), and `50` `Fuzz*` targets (`42` default-build across `./...` plus `8` `-tags=cbc`, matching [`scripts/gcp-fuzz/targets.tsv`](../scripts/gcp-fuzz/targets.tsv)).
<!-- END GENERATED:BENCHMARKS_FORMAL_SUMMARY -->

---

## 11. Combinatorial Group-Item Allocation Benchmarks (`Model.Solve` vs. Pure Branch-and-Cut)

The isolated 13-family combinatorial MAD corpus ([`bench/mad_corpus.go`](../bench/mad_corpus.go), manifest in `testdata/mad_corpus/manifest.json`) evaluates default algebraic `Model.Solve` (automatic structural detection routed to `internal/mad`, alongside internal `StrategyDP` and `StrategyBruteForce` breakdowns when DFS states are at most `MaxDFSStates = 250,000`) against 250 ms-capped pure Branch-and-Cut solves (`Model.Solve` with `WithCombinatorialSearch(false)` and `WithMaxNodes(0)` on `BackendGo`, in-process C++ `BackendCBC`, and end-to-end Python `PuLP + CBC` subprocess execution via [`bench/python_mad_baseline.py`](../bench/python_mad_baseline.py)) across 131 randomized trials. Section 3's 31-family LP/MILP suite explicitly passes `WithCombinatorialSearch(false)` so pure Branch-and-Cut telemetry remains un-obfuscated.

- **Corpus structure**: `pmad_base_g10_i2` defines the canonical 10-group, 2-item, 6-period PMAD base instance on Trial 0 (`Objective = 24137`, `Assignment = [6, 9]`), 8 PMAD families span $G \in \{6, 10, 20\}$, $I \in \{4..12\}$, and $\lambda \in \{0.25, 1.0\}$ (`RoundWeight = 6 * lambda`), and 4 `mad_comb_rand_*` families mirror `BuildMADRandom` weights with `DesignatedItems = [I-G..I-1]` and `RoundWeight = 1.0`.
- **Parity and containment**: `CheckMADParity` requires `1e-9` objective parity across default `Model.Solve`, internal `StrategyDP`, and `StrategyBruteForce`, and `[BestBound, Incumbent]` containment plus `1e-5` `StatusOptimal` parity across the 250 ms-capped MILP baselines (`BackendGo`, in-process `BackendCBC`, and Python `PuLP + CBC`).

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->
| Workload Subset | Families (Trials) | Auto Trial (Med) Sum (ms) | DP Trial (Med) Sum (ms) | DFS Trial (Med) Sum (ms) | MILP Go Trial (Med) Sum (ms) [Opt] | In-Process CBC Trial (Med) Sum (ms) [Opt] | Python PuLP+CBC Trial (Med) Sum (ms) [Opt] | Equal-Family `MILP Go / Auto` [95% CI] | Equal-Family `CBC / Auto` [95% CI] | Equal-Family `Python / Auto` [95% CI] |
| :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| PMAD base (`G = 10, I = 2`) | 1 (11) | 0.447 (0.0349) | 0.104 (0.0094) | 1.015 (0.0904) | 912.4 (16.7) [8/11] | 729.7 (65.8) [11/11] | 1642.5 (183.8) [11/11] | **740.8x** | **1586.0x** | **3246.5x** |
| PMAD small & medium (`I <= 10`) | 6 (66) | 94.394 (8.506) | 92.761 (8.399) | 395.217 (35.781) [2/6] | 15668.9 (1500.7) [9/66] | 12817.3 (1169.3) [27/66] | 16249.4 (1478.0) [23/66] | **439.1x** [81.8x-2356.1x] | **318.8x** [86.9x-1169.5x] | **452.0x** [94.7x-2158.5x] |
| PMAD large (`I = 12`) | 2 (10) | 290.345 (57.860) | 287.475 (57.299) | skip (>250k) | 2502.2 (500.4) [0/10] | 2551.3 (509.6) [0/10] | 2788.9 (557.9) [0/10] | **9.3x** [0.1x-1390.9x] | **9.5x** [0.1x-1242.8x] | **10.4x** [0.1x-934.0x] |
| Random-weight MAD controls (`I <= 12`) | 4 (44) | 4.939 (0.446) | 4.069 (0.370) | 297.694 (26.790) | 2229.7 (259.7) [39/44] | 3933.7 (378.8) [35/44] | 5155.2 (524.6) [34/44] | **121.1x** [20.9x-702.5x] | **595.1x** [270.2x-1310.5x] | **1175.6x** [559.9x-2468.1x] |
| **All 13 combinatorial MAD families** | 13 (131) | 390.124 (66.847) | 384.409 (66.077) | 693.926 (62.662) [7/13] | 21313.3 (2277.4) [56/131] | 20032.0 (2123.4) [73/131] | 25836.0 (2744.3) [68/131] | **169.9x** [55.1x-524.3x] | **254.5x** [88.2x-734.2x] | **394.9x** [118.2x-1319.4x] |
<!-- END GENERATED:MAD_COMBINATORIAL_SUMMARY_TABLE -->

<!-- BEGIN GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->
| Problem ID | $G \times I \times T$ | $\lambda$ | Auto Strategy | Auto Med (ms) | DP Med (ms) | DFS Med (ms) | MILP Go 250 ms | In-Process CBC 250 ms | Python PuLP+CBC 250 ms | Trial 0 Obj | Parity |
| :--- | :---: | ---: | :--- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | :---: |
| `pmad_base_g10_i2` | $10 \times 2 \times 6$ | 1.00 | `DP` | 0.0349 | 0.0094 | 0.0904 | 16.70 (8/11 opt) | 65.84 (`Optimal`) | 183.78 (`Optimal`) | 24137.0 | `OK` |
| `pmad_g6_i6_lam025` | $6 \times 6 \times 6$ | 0.25 | `DP` | 0.113 | 0.0858 | 26.949 | 250.03 (5/11 opt) | 101.28 (`Optimal`) | 180.36 (`Optimal`) | 13259.5 | `OK` |
| `pmad_g6_i10_lam10` | $6 \times 10 \times 6$ | 1.00 | `DP` | 2.654 | 2.703 | skip (>250k) | 250.13 (`TimeLimit`) | 252.38 (1/11 opt) | 275.55 (`TimeLimit`) | 14018.0 | `OK` |
| `pmad_g6_i12_lam025` | $6 \times 12 \times 6$ | 0.25 | `DP` | 17.990 | 17.906 | skip (>250k) | 250.14 (`TimeLimit`) | 252.57 (`TimeLimit`) | 268.34 (`TimeLimit`) | 9787.0 | `OK` |
| `pmad_g10_i4_lam025` | $10 \times 4 \times 6$ | 0.25 | `DP` | 0.0637 | 0.0335 | 8.832 | 250.05 (4/11 opt) | 55.52 (`Optimal`) | 159.11 (`Optimal`) | 23954.0 | `OK` |
| `pmad_g10_i8_lam10` | $10 \times 8 \times 6$ | 1.00 | `DP` | 0.745 | 0.713 | skip (>250k) | 250.14 (`TimeLimit`) | 252.92 (3/11 opt) | 284.65 (`TimeLimit`) | 21928.0 | `OK` |
| `pmad_g10_i10_lam025` | $10 \times 10 \times 6$ | 0.25 | `DP` | 4.626 | 4.603 | skip (>250k) | 250.19 (`TimeLimit`) | 252.48 (1/11 opt) | 289.95 (1/11 opt) | 22570.0 | `OK` |
| `pmad_g20_i6_lam10` | $20 \times 6 \times 6$ | 1.00 | `DP` | 0.304 | 0.261 | skip (>250k) | 250.13 (`TimeLimit`) | 254.68 (`TimeLimit`) | 288.36 (`TimeLimit`) | 43530.0 | `OK` |
| `pmad_g20_i12_lam10` | $20 \times 12 \times 6$ | 1.00 | `DP` | 39.871 | 39.393 | skip (>250k) | 250.26 (`TimeLimit`) | 257.00 (`TimeLimit`) | 289.54 (`TimeLimit`) | 38256.0 | `OK` |
| `mad_comb_rand_g2_i4` | $2 \times 4 \times 6$ | 0.00 | `BruteForce` | 0.0183 | 0.0039 | 0.0021 | 0.59 (`Optimal`) | 11.23 (`Optimal`) | 35.61 (`Optimal`) | 4601.0 | `OK` |
| `mad_comb_rand_g2_i8` | $2 \times 8 \times 6$ | 0.00 | `BruteForce` | 0.0388 | 0.0312 | 0.0184 | 3.14 (`Optimal`) | 12.69 (`Optimal`) | 49.75 (`Optimal`) | 5975.0 | `OK` |
| `mad_comb_rand_g3_i9` | $3 \times 9 \times 6$ | 0.00 | `DP` | 0.0676 | 0.0429 | 0.251 | 17.29 (`Optimal`) | 103.74 (`Optimal`) | 173.82 (`Optimal`) | 7720.0 | `OK` |
| `mad_comb_rand_g4_i12` | $4 \times 12 \times 6$ | 0.00 | `DP` | 0.321 | 0.292 | 26.519 | 238.65 (6/11 opt) | 251.10 (2/11 opt) | 265.45 (1/11 opt) | 7905.0 | `OK` |
<!-- END GENERATED:MAD_COMBINATORIAL_PIPELINE_TABLE -->

---

## 12. Held-Out Public Netlib LP, MIPLIB 3.0, and COIN-OR Timing

To benchmark outside the synthetic corpus, `goblin-bench -public` ([`bench/public_corpus.go`](../bench/public_corpus.go), loaded via `LoadPublicManifest`) times all 21 held-out instances in `testdata/public/manifest.json` (14 `Netlib` LPs, 6 MIPLIB 3.0 MILPs, and COIN-OR `coinor_capplan1`) on one pinned core with `WithWorkers(1)` and a uniform 5,000 ms time limit. Each instance compiles once, runs an untimed Go and CBC warmup pair, and then alternates `BackendGo` and in-process `BackendCBC` (`c1c171ec`) in AB/BA order across repeated `SolveCompiled` trials (11 rounds when the warmup pair completes within 100 ms, 5 rounds otherwise). Every entry records median, IQR, min-max spread, and raw per-trial timings in `bench/results/goblin_public.json` (`PublicBenchResult`), and `CheckPublicParity` checks every trial against the manifest reference objective (`1e-5` relative tolerance at `StatusOptimal`, valid dual bound at `StatusTimeLimit`).

### 12.1 Public Corpus Summary

<!-- BEGIN GENERATED:PUBLIC_SUMMARY_TABLE -->
| Workload Subset | Instances (Trials) | Both Optimal | Equal-Instance `CBC / Go` GeoMean [95% CI] | Per-Instance `CBC / Go` Median [Min-Max] | `BackendGo` Med Sum (ms) | `BackendCBC` Med Sum (ms) |
| :--- | ---: | :---: | ---: | ---: | ---: | ---: |
| Netlib LP (`14` held-out LPs) | 14 (154) | 14/14 | **0.90x** [0.62x-1.31x] | 0.87x [0.30x-2.98x] | 26.8 | 13.7 |
| MIPLIB 3.0 MILP (`6` held-out MIPs) | 6 (48) | 6/6 | **1.33x** [0.51x-3.43x] | 1.20x [0.37x-5.29x] | 602.2 | 554.2 |
| **All 20 optimal public instances (Netlib + MIPLIB 3.0)** | 20 (202) | 20/20 | **1.01x** [0.72x-1.43x] | 0.91x [0.30x-5.29x] | 629.0 | 568.0 |
| COIN-OR `capplan1` (`5 s` cap; Go `TimeLimit` vs. CBC `Optimal`) | 1 (5) | 0/1 | n/a (Go `TimeLimit`) | n/a (Go `TimeLimit`) | 5000.5 | 2090.7 |
<!-- END GENERATED:PUBLIC_SUMMARY_TABLE -->

### 12.2 Per-Instance Public Timing and Spread

<!-- BEGIN GENERATED:PUBLIC_TIMING_TABLE -->
| Instance ID | Collection | Type | $N \times M$ | Trials | `BackendGo` Med (IQR) [Min-Max] (ms) | `BackendCBC` Med (IQR) [Min-Max] (ms) | Paired `CBC / Go` [95% CI] | Go Status (Nodes) | Parity |
| :--- | :--- | :---: | ---: | ---: | ---: | ---: | ---: | :--- | :---: |
| `netlib_afiro` | `Netlib LP` | LP | $32 \times 27$ | 11 | 0.040 (0.018) [0.034-0.056] | 0.13 (0.012) [0.12-0.15] | **2.98x** [2.54x-3.48x] | `Optimal` (LP) | `OK` |
| `netlib_sc50a` | `Netlib LP` | LP | $48 \times 49$ | 11 | 0.18 (0.018) [0.16-0.19] | 0.19 (0.016) [0.17-0.19] | **1.03x** [0.97x-1.10x] | `Optimal` (LP) | `OK` |
| `netlib_sc50b` | `Netlib LP` | LP | $48 \times 48$ | 11 | 0.13 (0.018) [0.12-0.15] | 0.19 (0.022) [0.18-0.21] | **1.43x** [1.32x-1.56x] | `Optimal` (LP) | `OK` |
| `netlib_blend` | `Netlib LP` | LP | $83 \times 74$ | 11 | 0.64 (0.027) [0.62-0.81] | 0.62 (0.024) [0.60-0.65] | **0.95x** [0.89x-1.00x] | `Optimal` (LP) | `OK` |
| `netlib_adlittle` | `Netlib LP` | LP | $97 \times 56$ | 11 | 0.57 (0.019) [0.54-0.58] | 0.59 (0.013) [0.58-0.61] | **1.05x** [1.03x-1.07x] | `Optimal` (LP) | `OK` |
| `netlib_share2b` | `Netlib LP` | LP | $79 \times 96$ | 11 | 0.93 (0.075) [0.86-1.21] | 0.82 (0.062) [0.74-0.90] | **0.87x** [0.81x-0.93x] | `Optimal` (LP) | `OK` |
| `netlib_recipe` | `Netlib LP` | LP | $180 \times 91$ | 11 | 0.17 (0.026) [0.14-0.20] | 0.45 (0.017) [0.43-0.49] | **2.81x** [2.63x-3.00x] | `Optimal` (LP) | `OK` |
| `netlib_sc105` | `Netlib LP` | LP | $103 \times 104$ | 11 | 0.48 (0.023) [0.47-0.64] | 0.33 (0.021) [0.30-0.37] | **0.67x** [0.63x-0.71x] | `Optimal` (LP) | `OK` |
| `netlib_stocfor1` | `Netlib LP` | LP | $111 \times 117$ | 11 | 0.67 (0.028) [0.65-0.71] | 0.52 (0.019) [0.50-0.55] | **0.77x** [0.76x-0.79x] | `Optimal` (LP) | `OK` |
| `netlib_israel` | `Netlib LP` | LP | $142 \times 174$ | 11 | 2.04 (0.019) [2.02-2.17] | 1.79 (0.050) [1.75-1.86] | **0.87x** [0.86x-0.89x] | `Optimal` (LP) | `OK` |
| `netlib_lotfi` | `Netlib LP` | LP | $308 \times 153$ | 11 | 2.36 (0.072) [2.29-2.54] | 1.33 (0.055) [1.29-1.40] | **0.56x** [0.55x-0.57x] | `Optimal` (LP) | `OK` |
| `netlib_beaconfd` | `Netlib LP` | LP | $262 \times 173$ | 11 | 1.16 (0.073) [1.13-1.31] | 0.99 (0.032) [0.97-1.10] | **0.84x** [0.80x-0.88x] | `Optimal` (LP) | `OK` |
| `netlib_e226` | `Netlib LP` | LP | $282 \times 223$ | 11 | 8.71 (0.36) [8.60-9.48] | 3.11 (0.18) [2.98-3.29] | **0.35x** [0.34x-0.36x] | `Optimal` (LP) | `OK` |
| `netlib_brandy` | `Netlib LP` | LP | $249 \times 182$ | 11 | 8.74 (0.038) [8.69-9.08] | 2.69 (0.10) [2.58-2.73] | **0.30x** [0.30x-0.31x] | `Optimal` (LP) | `OK` |
| `miplib_lseu` | `MIPLIB 3.0` | MILP | $89 \times 28$ | 5 | 109.0 (1.89) [108.1-110.9] | 91.8 (4.98) [91.7-99.9] | **0.86x** [0.82x-0.91x] | `Optimal` (522) | `OK` |
| `miplib_egout` | `MIPLIB 3.0` | MILP | $141 \times 98$ | 11 | 3.58 (0.16) [3.49-3.99] | 8.26 (0.29) [7.94-9.37] | **2.28x** [2.22x-2.35x] | `Optimal` (2) | `OK` |
| `miplib_p0033` | `MIPLIB 3.0` | MILP | $33 \times 16$ | 11 | 6.49 (0.22) [6.28-6.83] | 9.16 (0.26) [8.96-9.47] | **1.41x** [1.37x-1.46x] | `Optimal` (3) | `OK` |
| `miplib_flugpl` | `MIPLIB 3.0` | MILP | $18 \times 18$ | 11 | 7.52 (0.29) [7.19-8.22] | 39.3 (0.89) [39.0-42.8] | **5.29x** [5.18x-5.40x] | `Optimal` (308) | `OK` |
| `miplib_p0201` | `MIPLIB 3.0` | MILP | $201 \times 133$ | 5 | 368.4 (2.25) [364.4-373.9] | 365.3 (5.97) [361.8-371.5] | **0.99x** [0.98x-1.01x] | `Optimal` (697) | `OK` |
| `miplib_p0548` | `MIPLIB 3.0` | MILP | $548 \times 176$ | 5 | 107.1 (2.14) [106.3-110.0] | 40.4 (0.67) [39.7-40.7] | **0.37x** [0.36x-0.38x] | `Optimal` (109) | `OK` |
| `coinor_capplan1` | `COIN-OR CglTestData` | MILP | $2172 \times 726$ | 5 | 5000.5 (0.24) [5000.3-5000.9] | 2090.7 (23.4) [2069.7-2116.9] | n/a (Go `TimeLimit`) | `TimeLimit` (235) | `OK` |
<!-- END GENERATED:PUBLIC_TIMING_TABLE -->
