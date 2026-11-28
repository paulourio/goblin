# Roadmap: Open Work

Each entry below names open work, the evidence behind it, the next step, and what closes it. Entries marked P1 block the next merge to `master`. Entries marked P2 change solver or tooling behavior and need their own design, while entries marked P3 are cleanups that each need a separate benchmarked commit. Delete an entry in the commit that resolves it, and cite its ID in that commit message.

| ID | Priority | Open item | Area |
| :--- | :--- | :--- | :--- |
| R2 | P1 | Match the benchmark hardware and pinning text to `lscpu` and the telemetry | Benchmark docs |
| R4 | P1 | Time five hot-path commits with interleaved AB/BA runs | Latency |
| R5 | P2 | Prove integer infeasibility of equality systems with free integer columns | Presolve and cuts |
| R6 | P2 | Certify fast enough to return certified bounds within `WithTimeLimit` | Certified mode |
| R7 | P2 | Stop the certificate build in `finishVIPR` at the deadline | Certified B&B |
| R8 | P2 | Bind telemetry to the source fingerprint instead of a clean commit | Tooling |
| R17 | P2 | Bound default `WithCBC` searches and report the node count the limit uses | CBC backend |
| R9 | P3 | Replace tolerance literals with named constants | Numerics |
| R10 | P3 | Split functions longer than 200 lines | Code structure |
| R11 | P3 | Merge algorithm copies that gain nothing from independence | Code structure |
| R12 | P3 | Rewrite long-sentence docs as tables and short claims | Docs |
| R13 | P3 | Time public instances with repeated, interleaved trials | Benchmarks |
| R14 | P3 | Certify optima that beat a rival only below `float64` resolution | Certified mode |
| R15 | P3 | Run a proved checker inside certified solves | Formal verification |
| R16 | P3 | Prove the converse of `mad_milp_epigraph_sound` and model the direct-step form | Formal verification |

## P1: Before the Next Merge

### R2. Benchmark Hardware and Pinning Text

The pinned-execution bullet in `docs/benchmarks.md` puts the i9-13900K P-cores on CPUs 0 to 13 and the E-cores on CPUs 14 to 29. On the benchmark host, `lscpu -e` reports P-core threads on CPUs 0 to 8, 10, and 12 to 15, with CPUs 9 and 11 offline, and E-cores on CPUs 16 to 31. CPUs 8 and 10 also boost to 5.8 GHz, against 5.5 GHz on the other P-cores. The reproduction commands in the same guide pin every harness to CPU 2, while the generated provenance block reads affinity `12` from the committed telemetry. CPU 2 shares a physical core with CPU 3, and one telemetry refresh on the review branch ran 18% to 54% slow because another job held CPU 3.

- **Next step**: generate the topology sentence from `lscpu -e` during each telemetry refresh, and record the pinned CPU and its sibling in the telemetry. Replace the literal `taskset -c 2` with a `<core>` placeholder and the selection rule: one idle P-core whose sibling thread is idle, used by every harness in the refresh.
- **Done when**: the benchmark guide names no CPU number that disagrees with `lscpu -e` or with the telemetry.

### R4. AB/BA Timing Owed Under `AGENTS.md`

The rules in `AGENTS.md` require interleaved AB/BA latency runs for every change to solver or serialization hot paths. Five commits on the review branch have deterministic evidence only, so none of them may be cited as a speedup or a slowdown yet.

| Commit | Change | Measured so far | Existing benchmark | Benchmark to add |
| :--- | :--- | :--- | :--- | :--- |
| `d27e25c` | Exact dual simplex pivots polish certified LP witnesses | Fail-closed results on 30,000 small random instances drop from 18 to 1 | None | Certified LP solves, including the rounding-hidden infeasible LPs from the `d27e25c` tests |
| `90a90a8` | `referenceOptimumDyadic` recomputes certified MAD optima | Roughly twice the allocations per certified DP solve (37 to 73 and 70 to 124 in the extreme cases) | `BenchmarkPMAD24137` and the `CertifiedDP` cases of `BenchmarkCombScaling` in `internal/mad` | None |
| `6c62df1` | c-MIR cuts on free and one-sided unbounded integer columns | Node, iteration, and cut counts unchanged on all 31 corpus families | `BenchmarkSolveCorpus` (10 families) | The R5 free-integer models as an adversarial family |
| `9a91cce` | `createChildNodes` clamps its branching value | No behavior change | `BenchmarkSolveCorpus` | None |
| `90dc3be` | VIPR marshal, decode, and verify poll the solve deadline | Default-mode telemetry unchanged; no poller exists when a solve has no deadline | None | Certified MILP solves with and without `WithTimeLimit` on a small B&B family and on `t3_mad_g4_i1000` |

- **Next step**: add the missing certified benchmarks, then compare each commit with its parent, one commit at a time, with the procedure in the appendix. Cover the hot kernel and the end-to-end solve on typical and adversarial inputs, and report every regime that regresses.
- **Done when**: each table row carries a measured latency delta with its spread and p-value, or a recorded regression with a decision.

## P2: Major Changes

### R5. Integer-Infeasible Equality Systems

A random differential run over 15,000 small integer models with free or one-sided unbounded columns still ended at a limit on 5 instances after `6c62df1`, in default mode and in certified mode alike. Two known cases, rerun at `4955a31`, have no integer solution, and `TestCBCInfeasibleFreeIntegerModelsNeverClaimUnbounded` in `cbc_cgo_bugfix_test.go` builds both. The first model:

```text
-2 x0 + 2 x1 + 3 x2  =  2
 2 x0 + 3 x1 +   x2 <= -2
-2 x0 + 2 x1 +   x2  =  4
x0 and x2 free integers, x1 <= -1 integer
```

The second model:

```text
         3 x1 + 3 x2  =  3
-3 x0 + 2 x1 -   x2  =  3
-2 x0 + 2 x1        >= -1
x0 and x2 free integers, x1 <= 4 integer
```

In the first model, subtracting the third row from the first gives $2 x_2 = -2$, so $x_2 = -1$, and the third row then reads $2(x_1 - x_0) = 5$. In the second model, the first row gives $x_2 = 1 - x_1$, which turns the second row into $3(x_1 - x_0) = 4$. Each row alone passes the single-row GCD test in `hasInfeasibleIntegerEqRow` (`bab.go`), and branch-and-bound cannot exhaust the unbounded integer domain. Default mode stops at the node limit without an incumbent; certified mode with a 5 s limit stops at `TimeLimit`. Standalone CBC calls the first model unbounded because its LP relaxation is unbounded. The guard in `solveCBCMIP` (`cbc_cgo.go`) re-solves the relaxation and a zero-objective copy before it accepts that verdict, so `WithCBC` stops at a node or time limit instead, and the test fails once the guard is disabled. The random generator lives outside the repository, so the other three limit exits cannot be reproduced from the tree.

- **Next step**: commit the free-integer generator as a differential test, so every limit exit reproduces from the tree. Then compute a Hermite normal form of the equality rows over integer columns during presolve and declare the model infeasible when the system has no integer solution. Extend Track 2A with a soundness proof for this multi-row test, and in certified mode emit the argument as Chvátal-Gomory steps that `vipr-check` replays.
- **Done when**: both models return `StatusInfeasible` in default and certified mode.

### R6. Certification Speed Within `WithTimeLimit`

Since `90dc3be`, a certified solve returns `StatusTimeLimit` with the trivial bound when certification cannot finish before `WithTimeLimit` expires. A search that runs until the limit therefore never yields a certified bound. On `t3_mad_g4_i1000`, an unlimited certified solve took 27.2 s in a single run at `90dc3be`, and a CPU profile put about 11 s in each of two verification passes. Three costs dominate:

- **Dense base rows**: the encoder, `appendVIPRBaseRows`, writes all n coefficients of every row for both the original and the presolved instance, so certificate size and check time grow with rows times columns. The instance has about 4,000 columns. Sparse rows change the JSON that `vipr-check` parses, so the Go encoder and decoder, the Lean parser, and the Go-versus-Lean cross-check tests change together.
- **Repeated check**: with presolve on, `solveCertified` verifies the certificate to decide whether to retry without presolve, and `finalizeCertifiedSolve` verifies the same certificate again. Passing the first verdict forward when neither the trace nor the result changed removes one pass.
- **Decoder overhead**: the JSON scanner validates nested values again at each enclosing level, and the decoder allocates a dense slice for every sparse row.

With these costs cut, reserve part of `WithTimeLimit` for certification, so the search stops early enough for the certificate of the open tree to verify before the deadline.

- **Next step**: land the three cost cuts one at a time, each with an AB/BA run on `t3_mad_g4_i1000` and on a small B&B family, then add the time reserve.
- **Done when**: a certified `t3_mad_g4_i1000` solve with a 10 s limit returns a certified finite bound.

### R7. Certificate Build After a Short Limit

In a single sweep at `90dc3be`, certified `t3_mad_g4_i1000` solves with limits of 200 ms and 350 ms returned 262 ms and 139 ms late. Limits from 0.5 s to 20 s overran by 16 to 48 ms. The late returns come from `(*babEngine).finishVIPR` in `bab.go`, which builds the dense certificate after the search stops and never checks the deadline.

- **Next step**: poll the deadline inside `finishVIPR` and return the trivial-bound result once it expires. The change touches the B&B engine, so it needs the appendix procedure.
- **Done when**: overruns stay under 50 ms at every limit from 200 ms to 20 s.

### R8. Telemetry Provenance

The docs gate, `go run ./cmd/goblin-bench -check-docs`, rejects telemetry whose source fingerprint differs from the tree. The fingerprint in `bench/fingerprint.go` covers the non-test Go sources of the solver and benchmark packages, apart from the doc generator, plus the benchmark corpus files. The rules in `AGENTS.md` also require committing code before any telemetry refresh, so that every file records `git_dirty=false`. Satisfying both takes four steps per code change: refresh on the dirty tree, commit the code while the refreshed files stay uncommitted, commit the dirty telemetry, then refresh on the clean tree and commit again. The code commit passes the pre-commit hook only because the hook tests the working tree; checked out alone, the commit fails the docs gate and misleads `git bisect`. Each change also costs two full refreshes on a quiet host.

- **Next step**: treat a matching source fingerprint as complete provenance. Allow a code change and its refreshed telemetry in one commit, keep `git_dirty` as an informational field, and rewrite the `AGENTS.md` rule to match. The fingerprint already binds each telemetry file to the exact sources it measured.
- **Done when**: one commit carries a code change with its telemetry, and every commit passes the docs gate on its own.

### R17. CBC Node Limit and Node Counts

With untouched defaults, the CBC backend searches without a node limit. The provenance notes in `docs/benchmarks.md` say so, while the option reference in `docs/modeling-and-formats.md` gives `DefaultOptions().MaxNodes = 50000` with no backend exception and the `WithCBC` godoc stays silent. Neither R5 model returns under `WithCBC()` with default options: both were still searching when a 30 s context deadline cancelled them. At node-limit exits, `Result.Nodes` under `WithCBC` also stays far below the limit. Limits of 500, 2,000, 10,000, and 50,000 nodes report 133, 258, 925, and 4,259 nodes on both R5 models, while the Go engine reports the limit itself.

- **Next step**: state the CBC default in the `WithCBC` godoc and the option reference, or apply the 50,000-node default to CBC once the corpus shows that no family needs more nodes. Then trace which CBC node counter the C bridge reports and which counter the limit applies to, and report the limited one.
- **Done when**: the API docs state the CBC node default, and `Result.Nodes` at a CBC node-limit exit reaches the limit.

## P3: Cleanups

### R9. Tolerance Literals

At `cb11c79`, the solver used 39 distinct tolerance literals at 375 sites, next to 82 named tolerance constants. Most entries in the soundness bug ledger of `docs/formal-verification.md` trace to tolerance or rounding defects, and scattered literals hide which checks must agree.

- **Next step**: collect the tolerances into one table of named constants grouped by the check that uses them, replace the literals, and add a test that rejects new bare tolerance literals. A merged constant can change results, so run the differential and fuzz suites and the appendix procedure on the change.
- **Done when**: no tolerance literal remains outside the table.

### R10. Oversized Functions

At `cb11c79`, 63 functions exceeded 200 lines, and `exploreTree` in `bab.go` spanned 667.

- **Next step**: split one function per commit into named steps, and run `go run ./cmd/goblin-optcheck -check-invariants` and the appendix procedure on each split, because a split can change inlining and stack frames.
- **Done when**: the `funlen` linter passes with a 200-line limit on the solver packages.

### R11. Duplicate Algorithm Copies

Three algorithms exist in copies that must agree:

- the subset DP: `solveDP` in `internal/mad/solver.go`, `certifyDP` in `internal/mad/certified.go`, `referenceOptimumDyadic` from `90a90a8`, and `runSubsetDP` in `formal/GoblinFormal/Track1B.lean`;
- the cut pipelines: `generateCutRound` in `cuts.go` for default solves, and the certified separators in `vipr_trace.go`, which also separate Chvátal-Gomory cuts;
- the VIPR checker: the Go verifier in `certified.go` and the Lean Track 4 checker.

The reference DP and the Lean checkers stay independent by design, since each exists to catch mistakes in another copy. The remaining copies gain nothing from independence: `solveDP` and `certifyDP` can share one recurrence, and one cut separator with an exact-arithmetic mode can replace the two pipelines.

- **Next step**: merge `solveDP` with `certifyDP`, then the two cut pipelines, each behind the differential tests that already compare the copies.
- **Done when**: each algorithm has one production copy plus its deliberate independent checker.

### R12. Long Sentences in the Docs

At `cb11c79`, median sentence lengths across the guides ran from 29 to 53 words, and `docs/formal-verification.md` held 33 sentences over 60 words, the longest at 235. Compound claims of that length hide where each proof boundary sits.

- **Next step**: rewrite the guarantee and scope sections as tables with one claim per row, each row naming its theorem or test.
- **Done when**: no sentence in `docs/formal-verification.md` exceeds 60 words.

### R13. Public-Instance Timing

Every speed claim in `docs/benchmarks.md` comes from synthetic families of at most 4,036 variables. Each instance is timed once per harness, the harnesses run one after another, and no timing table in the guide uses the public Netlib and MIPLIB models under `testdata/public`.

- **Next step**: add a public-instance suite to `cmd/goblin-bench` that repeats each instance and interleaves goblin and CBC trials on one pinned core, and generate its table into `docs/benchmarks.md` from the telemetry.
- **Done when**: the benchmark guide reports public-instance timings with per-instance spread.

### R14. Sub-Resolution Ties in Certified Mode

One of 30,000 small random instances still fails closed after `d27e25c`:

```text
minimize    -x0 + 2 x1 + c x2      with c = float64(1/3)
subject to  3 x0 - x2 <= 1.5
            0 <= x0 <= 1 and -2 <= x1 <= 3 continuous, x2 binary
```

The exact optimum sets $x_2 = 1$ and beats the $x_2 = 0$ candidate by $1/(3 \cdot 2^{54})$, about $1.9 \times 10^{-17}$. The `float64` spacing near 4.5 is $8.9 \times 10^{-16}$, so both candidates evaluate to $-4.5$ in floating point, and certified mode fails closed with `ErrCertificationFailed`. The soundness bullet in `README.md` documents this limit.

- **Next step**: when the exact bound undercuts the incumbent by less than one `float64` spacing, re-solve in exact arithmetic the leaves that the float search pruned within its gap tolerance, and certify the best exact candidate.
- **Done when**: this model certifies `StatusOptimal` at the exact objective.

### R15. Proved Checker at Run Time

Certified solves run the unproved Go checkers in `certified.go`, `vipr_trace.go`, `exact_polish.go`, `assign/certified.go`, and `internal/mad/certified.go`. The proved Lean checkers run only in tests under `GOBLIN_FORMAL=1`, and the differential tests between the two narrow the translation gap without closing it.

- **Next step**: link the compiled Lean checkers behind an optional build tag and route certified verdicts through them, keeping the Go checkers in the default build.
- **Done when**: a build tag exists under which every certified verdict comes from a proved checker.

### R16. Converse of the MILP Epigraph Bound

The theorem `mad_milp_epigraph_sound` in `formal/GoblinFormal/Track1B.lean` proves one inequality: every feasible point of the standard epigraph MILP has objective at least the optimum that `checkMADOptimal` certifies. Nothing proves that a feasible point attains that optimum. The Lean model also has no case for the direct-step formulation, which substitutes $m_g = B n_g$ and drops $r_g$, although `mad_detect.go` recognizes it.

- **Next step**: build the feasible MILP point from the certified assignment and levels to prove the reverse inequality, then add a direct-step case to `MADInstance` and `MADMILPFeasible`.
- **Done when**: a Lean theorem equates the certified optimum with the MILP optimum for both formulations.

## Appendix: AB/BA Procedure

Run the host quiescence checks from `AGENTS.md` first, and pick one P-core whose sibling thread is idle. In `lscpu -e` output, CPUs that share a `CORE` value are siblings. Discard any round during which the sibling rises above 50% busy.

```bash
# Freeze parent and commit test binaries outside the repository (example: 6c62df1).
AB="$(mktemp -d)"
git worktree add --detach "$AB/base" 6c62df1~1
git worktree add --detach "$AB/head" 6c62df1
for v in base head; do (cd "$AB/$v" && go test -c -o "$AB/$v.test" .); done

# Run six rounds pinned to one core, alternating the order each round (ABBA).
CORE="${CORE:?set CORE to an idle P-core whose sibling is idle}"
for r in 1 2 3 4 5 6; do
  if [ $((r % 2)) -eq 1 ]; then order="base head"; else order="head base"; fi
  for v in $order; do
    (cd "$AB/$v" && taskset -c "$CORE" "$AB/$v.test" -test.run='^$' \
      -test.bench='^BenchmarkSolveCorpus$' -test.benchtime=500ms -test.count=1 \
      -test.cpu=1 -test.benchmem) >> "$AB/$v.txt"
  done
done

# Compare the two sides.
benchstat "$AB/base.txt" "$AB/head.txt"
# Expected output: one row per corpus family with sec/op, B/op, and allocs/op deltas and p-values.

git worktree remove "$AB/base" && git worktree remove "$AB/head"
```

For the `internal/mad` benchmarks, build with `go test -c -o "$AB/$v-mad.test" ./internal/mad` and run each binary from `$AB/$v/internal/mad`. Install `benchstat` from `golang.org/x/perf/cmd/benchstat` if the host lacks it, and report a latency change only when `benchstat` marks it significant.
