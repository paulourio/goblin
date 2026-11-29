# Roadmap: Open Work

Each entry below names open work, the evidence behind it, the next step, and what closes it. Entries marked P1 block the next merge to `master`. Entries marked P2 change solver or tooling behavior and need their own design, while entries marked P3 are cleanups that each need a separate benchmarked commit. Delete an entry in the commit that resolves it, and cite its ID in that commit message.

| ID | Priority | Open item | Area |
| :--- | :--- | :--- | :--- |
| R5 | P2 | Prove integer infeasibility of equality systems with free integer columns | Presolve and cuts |
| R6 | P2 | Certify fast enough to return certified bounds within `WithTimeLimit` | Certified mode |
| R7 | P2 | Stop the certificate build in `finishVIPR` at the deadline | Certified B&B |
| R11 | P2 | Decide whether each cut family derives float and exact cuts from one derivation | Cuts |
| R17 | P2 | Report the CBC node count that its node limit applies to | CBC backend |
| R22 | P2 | Certify MILPs whose float search accepts a tolerance-infeasible incumbent | Certified B&B |
| R23 | P2 | Solve equality systems whose unique solution reaches $10^{13}$ | Numerics |
| R9 | P3 | Give tolerances that must agree one definition | Numerics |
| R10 | P3 | Decide and record branch-and-bound limit exits in one place | Code structure |
| R12 | P3 | Rewrite the guarantees in the formal guide as tables | Docs |
| R13 | P3 | Time public instances with repeated, interleaved trials | Benchmarks |
| R14 | P3 | Certify models whose float answer differs from the exact one below tolerance | Certified mode |
| R15 | P3 | Route certified verdicts through the proved checkers on request | Formal verification |
| R18 | P3 | Generate the benchmark host topology from the telemetry | Benchmark docs |
| R19 | P3 | Split LP presolve by reduction rule | Code structure |
| R20 | P3 | Remove test-only wrappers from production code | Code structure |
| R21 | P3 | Separate record-only certificate branches in `exploreTree` (optional) | Code structure |

## P1: Before the Next Merge

No entries are open.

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

In the first model, subtracting the third row from the first gives $2 x_2 = -2$, so $x_2 = -1$, and the third row then reads $2(x_1 - x_0) = 5$. In the second model, the first row gives $x_2 = 1 - x_1$, which turns the second row into $3(x_1 - x_0) = 4$. Each row alone passes the single-row GCD test in `hasInfeasibleIntegerEqRow` (`bab.go`), and branch-and-bound cannot exhaust the unbounded integer domain. Under a node limit the Go engine stops at that limit without an incumbent, and with default options it searches until the caller's time limit; certified mode with a 5 s limit stops at `TimeLimit`. Standalone CBC calls the first model unbounded because its LP relaxation is unbounded. The guard in `solveCBCMIP` (`cbc_cgo.go`) re-solves the relaxation and a zero-objective copy before it accepts that verdict, so `WithCBC` stops at a node or time limit instead, and the test fails once the guard is disabled. The random generator lives outside the repository, so the other three limit exits cannot be reproduced from the tree.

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

### R11. One Derivation per Cut Family

The default and certified cut pipelines overlap in two families. Cover cuts exist as `separateKnapsackCoverCuts` in `cuts.go` and as `separateCertifiedCoverCuts` in `vipr_trace.go`, and VUB cuts as `separateFlowAndVUBCuts` and `separateCertifiedVUBCuts`. Chvátal-Gomory cuts exist only in the certified pipeline, while GMI, MIR, and aggregated cuts exist only in the default one, and each certified family is a second implementation written to emit exact derivations. A separator that computes each derivation once, as aggregation multipliers plus a rounding rule, would let the default path build a float cut and certified mode an exact cut from the same result.

- **Next step**: design it twice on cover cuts: keep the two pipelines, or derive both cuts from one derivation. Measure what carrying the derivation costs the default path before choosing.
- **Done when**: the choice is recorded with its measurements, and under the shared design each family has one separator.

### R17. CBC Node Counts at Node-Limit Exits

At node-limit exits, `Result.Nodes` under `WithCBC` stays far below the limit. Limits of 500, 2,000, 10,000, and 50,000 nodes report 133, 258, 925, and 4,259 nodes on both R5 models, while the Go engine reports the limit itself. The checkpoint telemetry shows the same gap: CBC stops `t3_mkp_200` at its 5,000-node cap after reporting at most 682 nodes.

- **Next step**: trace which CBC node counter the C bridge reports and which counter the limit applies to, and report the limited one.
- **Done when**: `Result.Nodes` at a CBC node-limit exit reaches the limit.

### R22. Tolerance-Infeasible Incumbents in Certified Search

The `FuzzStructLPAndMILP` inputs `515469ba029f483c` and `860c6ad158f961cd` from the same soak decode to one 6-column MILP:

```text
minimize    -x0 + 2 x1 - x2 - x3 - 5e-6 x4 - x5 - 0.1
subject to  -1e-6 x0 - x1 - 1e-6 x4 - x5 >= -4.0000025
            2 x0 - x5 <= 0
            0.5 <= x0, x1, x2 <= 4.5 and 1.2 <= x5 <= 1.8 continuous,
            x3 binary, x4 free integer
```

Default mode solves it at the root in one node and reports $-17.90000995$ with $x_4 = 2{,}300{,}002$ and $x_0 = 0.59999995$, which break the first row by about $10^{-7}$. The exact optimum is about $-17.900005$, at $x_4 = 2{,}300{,}001$ and $x_0 = 0.6$. Certified mode explores 1,456 nodes in 1 s and 5,676 in 10 s without an incumbent and returns `StatusTimeLimit` with the trivial bound, so the certified search loses its way where the float search finishes at once.

- **Next step**: trace the certified search on this model to find why no node yields an exactly feasible incumbent, and fix that step.
- **Done when**: certified mode returns `StatusOptimal` at the exact optimum within one second.

### R23. Equality Systems With Large Unique Solutions

The `FuzzGeneralLPAndMILPCBC` input `a632df66227e0aa4` from the same soak decodes to four equality rows over two free integer and two free continuous columns:

```text
minimize    240.9375 (x0 + x1 + x2 + x3) + 1.5
subject to  -268.0546875 (x0 + x1) + 1e8 x3 = 49999463.890625
            -268.0546875 (x1 + x2) + 1e8 x3 = 49999463.890625
            1.5 x2 - 2 x3 = 5e7
            -2 x0 + 1.5 x3 = 5e7
            x0 <= 0
```

The rows fix one point: $x_0 = x_2 = x_3 = -10^8$ and $x_1 \approx -3.73 \times 10^{13}$, a feasible point with objective $-822404413075455773121/91496$, about $-8.99 \times 10^{15}$. Both default and certified mode return `StatusNumericalError`, and certified mode adds `ErrCertificationFailed`.

- **Next step**: find which step gives up, whether the LP solve at the root or a later feasibility check, and decide whether an exact solve of square equality systems belongs in presolve or in the certified fallback.
- **Done when**: certified mode returns `StatusOptimal` at the exact objective, and default mode returns `StatusOptimal` or keeps `StatusNumericalError` for a stated reason.

## P3: Cleanups

Every code change in this section touches sources that the telemetry fingerprint covers, so each one needs a full telemetry refresh in its own commit, and the changes on hot paths also need the appendix procedure. Batch these changes so that they share refreshes.

### R9. Tolerance Pairs That Must Agree

The solver names its tolerances by role next to the code that uses them, such as `primalTol` in `simplex.go` and `presolveIntTol` in `presolve.go`, and writes power-of-two error bounds as self-describing literals such as `0x1p-53`. A central table or a test that bans bare literals would move these decisions away from their code without removing any of them. The risk worth removing is narrower: two checks that must agree but read different constants. Most entries in the soundness bug ledger of `docs/formal-verification.md` trace to tolerance or rounding defects. The integrality family (`intFeasTol`, `heurIntBoundTol`, `presolveIntTol`, and `intSnapTol`) uses different values for different roles, which looks deliberate.

- **Next step**: for each tolerance fix in the bug ledger, find every check that must agree with the fixed one, and give each such group one definition, or a comment at each site that says why the values differ.
- **Done when**: every tolerance group named in a ledger fix has one definition or a stated reason for differing.

### R10. Branch-and-Bound Limit Bookkeeping

The decision that records which limit stopped the search is written out at 37 sites in `bab.go`: 18 in `exploreTree`, for example at lines 1903, 2046, 2102, and 2434, and 19 more in the cut loops, LP re-solves, heuristics, and the parallel coordinator. The sites disagree on precedence. The root check tests time, then iterations, then nodes; the node loop tests nodes, then time, then iterations; the leaf path looks at the LP status first. The helpers `iterLeft`, `nodesLeft`, and `timeExpired` exist, yet some sites repeat their tests inline, as at lines 2049 and 2102. When two limits trip together, the reported status depends on which site noticed.

- **Next step**: add one function that checks the limits in a single documented order and records the result, and call it from every site while each site keeps its own control flow. The change touches the branch-and-bound engine, so it needs the appendix procedure.
- **Done when**: a single function in `bab.go` decides and records limit exits for both the sequential engine and the parallel coordinator.

### R12. Guarantees in the Formal Guide as Tables

At `7992f02`, `docs/formal-verification.md` has a median sentence length of 29 words, 24 sentences over 60 words, and a longest sentence of 147 words, counting each code span as one word; `docs/solver-internals.md` has a median of 27. Length did not hide the overclaims corrected in `453082f` and `7b6ef73`, though: they sat in sentences of 21 to 58 words. A claim shows that it outruns its proof only when it stands next to the exact statement of that proof, which a table row with theorem and assumption columns forces.

- **Next step**: rewrite the guarantee and scope sections of `docs/formal-verification.md` as tables with one claim per row, naming the theorem, the checker, the Go code it covers, and its assumptions.
- **Done when**: every guarantee in `docs/formal-verification.md` sits in such a table row.

### R13. Public-Instance Timing

Every speed claim in `docs/benchmarks.md` comes from synthetic families of at most 4,036 variables. Each instance is timed once per harness, the harnesses run one after another, and no timing table in the guide uses the public Netlib and MIPLIB models under `testdata/public`.

- **Next step**: add a public-instance suite to `cmd/goblin-bench` that repeats each instance and interleaves goblin and CBC trials on one pinned core, and generate its table into `docs/benchmarks.md` from the telemetry. The suite changes `cmd/goblin-bench`, so land it with R18 at the next telemetry refresh.
- **Done when**: the benchmark guide reports public-instance timings with per-instance spread.

### R14. Sub-Tolerance Answers in Certified Mode

Two small models fail closed with `ErrCertificationFailed`, because the float solve returns an answer that lies within tolerance of the exact one and the certificate built from it does not verify. The first is one of 30,000 random instances that still failed after `d27e25c`:

```text
minimize    -x0 + 2 x1 + c x2      with c = float64(1/3)
subject to  3 x0 - x2 <= 1.5
            0 <= x0 <= 1 and -2 <= x1 <= 3 continuous, x2 binary
```

The exact optimum sets $x_2 = 1$ and beats the $x_2 = 0$ candidate by $1/(3 \cdot 2^{54})$, about $1.9 \times 10^{-17}$. The `float64` spacing near 4.5 is $8.9 \times 10^{-16}$, so both candidates evaluate to $-4.5$ in floating point.

The second, the `FuzzGeneralLPAndMILPCBC` input `763849b3a6cb8f85` from the fuzz soak of 28 November 2026, is an LP:

```text
minimize    -47.4375 (x0 + x1) + 144.5625 (x2 + x3 + x4)
subject to  1e-8 x0 + x1 <= 0
            0 <= xj <= 10
```

The row and the bounds force $x_0 = x_1 = 0$, so the exact optimum is 0. The float solve accepts $x_0 = 10$, which breaks the row by $10^{-7}$, and default mode returns $-474.375$. Certified mode rejects that basis, retries without presolve, and fails closed instead of returning 0. The soundness bullet in `README.md` documents this limit.

- **Next step**: find which certificate step rejects each model, then choose between an exact re-solve from the rejected float basis and a narrower fix at that step.
- **Done when**: the MILP certifies `StatusOptimal` at its exact objective and the LP certifies `StatusOptimal` at 0.

### R15. Proved Checkers on Request

Certified solves run the unproved Go checkers in `certified.go`, `vipr_trace.go`, `exact_polish.go`, `assign/certified.go`, and `internal/mad/certified.go`. The proved Lean checkers run only in tests under `GOBLIN_FORMAL=1`, and the differential tests between the two narrow the translation gap without closing it. Linking the Lean-compiled C into the Go binary would need the Lean runtime and would break `CGO_ENABLED=0` builds. Calling the proved command-line checkers avoids both, and the line-delimited JSON protocol in `formal_oracle_pool_test.go` already does so for tests.

- **Next step**: move that protocol out of the test files and add an opt-in option that sends each certified verdict to the matching checker (`lsap-check`, `mad-check`, `lp-check`, or `vipr-check`), keeping the Go checkers as the default. Certificate size, the subject of R6, dominates the cost of each call.
- **Done when**: an option exists under which every certified verdict comes from a proved checker.

### R18. Benchmark Host Topology From the Telemetry

The pinned-execution bullet in `docs/benchmarks.md` copies the `lscpu -e` topology of the benchmark host by hand, and the reproduction commands read the pinned core from a `CORE` variable. Nothing ties either one to the machine that produced the telemetry, so a refresh on another host or after onlining CPUs 9 and 11 leaves the bullet stale without any gate failing.

- **Next step**: record the `lscpu -e` topology and the sibling of the pinned core in each telemetry file during the refresh, and render the hardware bullet from it as a generated block. The change touches `cmd/goblin-bench`, so land it with the next telemetry refresh.
- **Done when**: `-check-docs` rejects a hardware bullet that disagrees with the telemetry.

### R19. LP Presolve by Reduction Rule

The function `presolveLPWithObserver` (`presolve.go:3616`, 538 lines) runs three reductions inside one pass loop: fixed-variable substitution at line 3703, singleton-row absorption with redundant-row removal at line 3796, and dominated-column fixing at line 3991. All 114 locals share one scope, and statements around line 3839 sit nine indentation levels deep. Each rule is a self-contained transformation of the presolve state, and the observer hook `obs.onLPStep` already exports its reductions to the Lean checks.

- **Next step**: turn each rule into a method on a presolve state struct and keep the pass loop as the coordinator, splitting along these rule boundaries and never by line count. Run the appendix procedure on the change.
- **Done when**: each rule reads as one method with its own locals, and the Lean differential tests pass unchanged.

### R20. Test-Only Wrappers in Production Code

Four production functions have no production callers and only forward to another function: `verifyMiniVIPRBytes` (`certified.go:4418`), `verifyMiniVIPRProblem` (`certified.go:4601`), `unmarshalCertVIPRDoc` (`vipr_json.go:912`), and `findExactMIPFeasibleAnchor` (`exact_polish.go:3659`). The first three came with the time-limit fix in `90dc3be`. That fix also splits the deadline poller into the pairs `poll` and `tick` and `pollNow` and `check`, only to stay inside the inlining budget.

Interleaved AB/BA timing of `90dc3be` against its parent found no significant change on certified `t1_knapsack_12` and `t2_mkp_30` solves except +3.7% (p = 0.043) on `t1_knapsack_12` under a time limit, and +4.4% (p = 0.007) without a limit and +2.0% (p = 0.021) with one on the 25 s certified `t3_mad_g4_i1000` solve. The slowdown without a limit, where no poller exists, points at the verify path rather than at polling, and the timing covers the whole commit, not the split alone.

- **Next step**: call the forwarded functions from the tests directly, with a nil poller where one is needed, and delete the wrappers. Then time one folded poller function against the pairs with `BenchmarkCertifiedMILPDeadline` and keep the faster form.
- **Done when**: no production function exists only for tests, and the poller form is chosen by that timing.

### R21. Record-Only Certificate Branches in `exploreTree`

The search loop in `exploreTree` (`bab.go:1807`) checks `b.vipr` against nil 19 times, weaving certificate recording into the general search. Some branches only record a step for the VIPR certificate. Others change the search, such as turning off parallel workers and the unbounded-column tightening under tracing.

- **Next step**: let a nil recorder accept the record-only calls so the loop reads without those branches, and keep each branch that changes the search with a comment that says why. This entry is optional, and it touches the hot loop, so it needs the appendix procedure.
- **Done when**: every remaining `b.vipr` check in `exploreTree` changes the search.

## Rejected Changes

Review rejected the following refactors. Reopen one only with new evidence.

- **Splitting `exploreTree` by phase**: the function already delegates to helpers with request structs, such as `selectBranchVar`, `createChildNodesWithOrbit`, `solveNodeLP`, and `shouldPruneNode`. Cutting the remaining loop by execution order would be temporal decomposition; R10 and R21 target its real costs.
- **Line-count limits such as `funlen`**: length alone does not make a function hard to read, so R10, R19, and R21 target the entanglement instead.
- **Restructuring the simplex loops and LU kernels**: they run on the hottest paths under the codegen invariants in `AGENTS.md`, and their length follows from the algorithms.
- **Editing `hasPotentialCancellation`**: Track 5 proves properties of its compiled ARM64 code (`assign/solver.go:658`), so any edit forces re-extraction.
- **Merging `solveDP` and `certifyDP`**: the two share control flow over different arithmetic, and a generic layer over float and exact dyadic arithmetic would be shallow and slow the float path. The reference DP and the Lean checker stay independent by design.
- **A central tolerance table or a test that bans literals**: R9 explains why.
- **Splitting `Model.compile`**: its flags accumulate in one linear pass.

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
