# Roadmap: Open Work

Each entry below names open work, the evidence behind it, the next step, and what closes it. Entries marked P1 block the next merge to `master`. Entries marked P2 change solver or tooling behavior and need their own design, while entries marked P3 are cleanups that each need a separate benchmarked commit. Delete an entry in the commit that resolves it, and cite its ID in that commit message.

| ID | Priority | Open item | Area |
| :--- | :--- | :--- | :--- |
| R5 | P2 | Prove integer infeasibility of equality systems with free integer columns | Presolve and cuts |
| R11 | P2 | Decide whether each cut family derives float and exact cuts from one derivation | Cuts |
| R24 | P2 | Take traced optima's objective and root bounds from the certificate | Certified B&B |
| R25 | P2 | Certify LP optima whose float duality gap looks open | Certified LP |
| R9 | P3 | Give tolerances that must agree one definition | Numerics |
| R10 | P3 | Decide and record branch-and-bound limit exits in one place | Code structure |
| R12 | P3 | Rewrite the guarantees in the formal guide as tables | Docs |
| R13 | P3 | Time public instances with repeated, interleaved trials | Benchmarks |
| R15 | P3 | Route certified verdicts through the proved checkers on request | Formal verification |
| R18 | P3 | Generate the benchmark host topology from the telemetry | Benchmark docs |
| R19 | P3 | Split LP presolve by reduction rule | Code structure |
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

### R11. One Derivation per Cut Family

The default and certified cut pipelines overlap in two families. Cover cuts exist as `separateKnapsackCoverCuts` in `cuts.go` and as `separateCertifiedCoverCuts` in `vipr_trace.go`, and VUB cuts as `separateFlowAndVUBCuts` and `separateCertifiedVUBCuts`. Chvátal-Gomory cuts exist only in the certified pipeline, while GMI, MIR, and aggregated cuts exist only in the default one, and each certified family is a second implementation written to emit exact derivations. A separator that computes each derivation once, as aggregation multipliers plus a rounding rule, would let the default path build a float cut and certified mode an exact cut from the same result.

- **Next step**: design it twice on cover cuts: keep the two pipelines, or derive both cuts from one derivation. Measure what carrying the derivation costs the default path before choosing.
- **Done when**: the choice is recorded with its measurements, and under the shared design each family has one separator.

### R24. Traced Optima With a Float Objective That Disagrees With the Certificate

Two `FuzzStructLPAndMILP` inputs found on 29 November 2026 fail under `GOBLIN_FORMAL=1`, at `v1.3.0` and at the current tree alike. Their corpus files read:

```text
go test fuzz v1
[]byte("20c00200000000000817010217111121000")
```

```text
go test fuzz v1
[]byte("21AX91711010001070107210107102A1100")
```

The first, `8865695cbb8baba9`, decodes to a MILP that minimizes $10^{12}(x_0 + x_1 + x_2 + x_3) - 0.1$ with $x_0$ binary and $x_1$ to $x_3$ free, subject to $10^{-8} x_1 \le -10^{12}$ and $-10^{12}(x_1 + x_2 + x_3) = 10^{12}$. The equality forces $x_1 + x_2 + x_3 = -1$, so the optimum is $-10^{12} - 0.1$ at $x_0 = 0$. With `WithVIPRTrace` the solve returns `StatusOptimal` with `BestBound` $-1.0000000000001 \times 10^{12}$, which equals that optimum, but with `Objective` and `RootLPBound` both $-0.1$. The reported point $x_1 = -10^{20}$, $x_2 = 10^{20}$ misses the equality by 1, less than the spacing of float64 values near $10^{20}$, and the same cancellation drops the $-10^{12}$ term from the float objective. The emitted certificate carries the exact incumbent, yet `VerifyVIPRTrace` rejects the trace, so this `StatusOptimal` breaks the rule that an uncertified traced optimum carries a valid certificate; default mode ends at `StatusNumericalError`.

The second, `9260dfcf9f2d2467`, maximizes $10^{12}(x_1 - x_0) - 10^{12} x_4 + 10^{-8}(x_2 + x_3 + x_5) - 2.5$ subject to $10^{12} x_0 - 10^{12} x_1 + x_2 \ge 0$, with $x_0$ integer in $[0, 2]$ and $x_4$ binary; its exact optimum is 2.000000135. The traced solve reports `BestBound` 2.000000135 but `Objective` and `RootLPBound` 1.99995610, so the root bound lies below the optimum that it should bound from above, and `VerifyVIPRTrace` rejects that trace as well. In both cases the bound is right and the float objective is wrong, so raising the bound toward the objective would make it unsound.

- **Next step**: in traced solves, take `Objective`, `RootLPBound`, and `RootCutBound` from the exact certificate, or fail closed when the float values disagree with it beyond the gap tolerances; never move `BestBound` toward the float objective.
- **Done when**: both inputs pass `FuzzStructLPAndMILP` under `GOBLIN_FORMAL=1` and are kept as seeds.

### R25. Certified LP Optima Whose Float Duality Gap Looks Open

The witness builder `buildCertifiedLPOptimalWitness` in `certified.go` returns no witness when the reported LP optimum fails `approxLPPrimalDualValid`, before it tries the exact re-solve through `exactPolishBasisSolutionStop`, so certified mode fails closed with `ErrCertificationFailed`. On LPs with nearly repeated rows, the float64 dual bound of correct duals can miss the primal objective by more than that check allows. In `TestPhase1NearDuplicateRowVerdicts`, `near_dup_big` evaluates its dual bound to 0 against the optimum 0.0016, with $10^{-4}$ allowed, and `scaled_copy` evaluates it to $-10736$ against $-10749.86$, with 2.15 allowed. The LP `near_dup_big` fails this way at `v1.3.0`, and `scaled_copy` fails since the default solve reaches its exact optimum. When the float optimum was wrong instead, as at `9034dd1`, certified mode returned the exact optimum of both LPs.

- **Next step**: let a failed float check skip only the direct witness built from the reported values, and run the exact re-solve either way, since `verifyCertifiedLP` re-checks every witness in exact arithmetic.
- **Done when**: both LPs certify, and `TestPhase1NearDuplicateRowVerdicts` asserts it instead of accepting a fail-closed result.

## P3: Cleanups

Every code change in this section touches sources that the telemetry fingerprint covers, so each one needs a full telemetry refresh in its own commit, and the changes on hot paths also need the appendix procedure. Batch these changes so that they share refreshes.

### R9. Tolerance Pairs That Must Agree

The solver names its tolerances by role next to the code that uses them, such as `primalTol` in `simplex.go` and `presolveIntTol` in `presolve.go`, and writes power-of-two error bounds as self-describing literals such as `0x1p-53`. A central table or a test that bans bare literals would move these decisions away from their code without removing any of them. The risk worth removing is narrower: two checks that must agree but read different constants. Most entries in the soundness bug ledger of `docs/formal-verification.md` trace to tolerance or rounding defects. The integrality family (`intFeasTol`, `heurIntBoundTol`, `presolveIntTol`, and `intSnapTol`) uses different values for different roles, which looks deliberate.

- **Next step**: for each tolerance fix in the bug ledger, find every check that must agree with the fixed one, and give each such group one definition, or a comment at each site that says why the values differ.
- **Done when**: every tolerance group named in a ledger fix has one definition or a stated reason for differing.

### R10. Branch-and-Bound Limit Bookkeeping

The decision that records which limit stopped the search is written out at 37 sites in `bab.go`, counted as the assignments that set `hitTimeLimit`, `hitIterLimit`, or `hitNodeLimit` to true: 17 in `exploreTree`, for example at lines 1936, 2077, 2132, and 2466, and 20 more in 11 other functions, among them the cut loops, the LP re-solves, the heuristics, and `stopRootAtTimeLimit`. The sites disagree on precedence. The root check tests time, then iterations, then nodes; the node loop tests nodes, then time, then iterations; the leaf path looks at the LP status first. The helpers `iterLeft`, `nodesLeft`, and `timeExpired` exist, yet some sites repeat their tests inline, as at lines 2082 and 2131. When two limits trip together, the reported status depends on which site noticed.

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

### R15. Proved Checkers on Request

Certified solves run the unproved Go checkers in `certified.go`, `vipr_trace.go`, `exact_polish.go`, `assign/certified.go`, and `internal/mad/certified.go`. The proved Lean checkers run only in tests under `GOBLIN_FORMAL=1`, and the differential tests between the two narrow the translation gap without closing it. Linking the Lean-compiled C into the Go binary would need the Lean runtime and would break `CGO_ENABLED=0` builds. Calling the proved command-line checkers avoids both, and the line-delimited JSON protocol in `formal_oracle_pool_test.go` already does so for tests.

- **Next step**: move that protocol out of the test files and add an opt-in option that sends each certified verdict to the matching checker (`lsap-check`, `mad-check`, `lp-check`, or `vipr-check`), keeping the Go checkers as the default. Certificate size dominates the cost of each call; sparse base rows cut the `t3_mad_g4_i1000` certificate check to about 1 s.
- **Done when**: an option exists under which every certified verdict comes from a proved checker.

### R18. Benchmark Host Topology From the Telemetry

The pinned-execution bullet in `docs/benchmarks.md` copies the `lscpu -e` topology of the benchmark host by hand, and the reproduction commands read the pinned core from a `CORE` variable. Nothing ties either one to the machine that produced the telemetry, so a refresh on another host or after onlining CPUs 9 and 11 leaves the bullet stale without any gate failing.

- **Next step**: record the `lscpu -e` topology and the sibling of the pinned core in each telemetry file during the refresh, and render the hardware bullet from it as a generated block. The change touches `cmd/goblin-bench`, so land it with the next telemetry refresh.
- **Done when**: `-check-docs` rejects a hardware bullet that disagrees with the telemetry.

### R19. LP Presolve by Reduction Rule

The function `presolveLPWithObserver` (`presolve.go:3616`, 538 lines) runs three reductions inside one pass loop: fixed-variable substitution at line 3703, singleton-row absorption with redundant-row removal at line 3796, and dominated-column fixing at line 3991. All 114 locals share one scope, and statements around line 3839 sit nine indentation levels deep. Each rule is a self-contained transformation of the presolve state, and the observer hook `obs.onLPStep` already exports its reductions to the Lean checks.

- **Next step**: turn each rule into a method on a presolve state struct and keep the pass loop as the coordinator, splitting along these rule boundaries and never by line count. Run the appendix procedure on the change.
- **Done when**: each rule reads as one method with its own locals, and the Lean differential tests pass unchanged.

### R21. Record-Only Certificate Branches in `exploreTree`

The search loop in `exploreTree` (`bab.go:1807`) checks `b.vipr` against nil 19 times, weaving certificate recording into the general search. Some branches only record a step for the VIPR certificate. Others change the search, such as turning off parallel workers and the unbounded-column tightening under tracing.

- **Next step**: let a nil recorder accept the record-only calls so the loop reads without those branches, and keep each branch that changes the search with a comment that says why. This entry is optional, and it touches the hot loop, so it needs the appendix procedure.
- **Done when**: every remaining `b.vipr` check in `exploreTree` changes the search.

## Rejected Changes

Review rejected the following changes. Reopen one only with new evidence.

- **Splitting `exploreTree` by phase**: the function already delegates to helpers with request structs, such as `selectBranchVar`, `createChildNodesWithOrbit`, `solveNodeLP`, and `shouldPruneNode`. Cutting the remaining loop by execution order would be temporal decomposition; R10 and R21 target its real costs.
- **Line-count limits such as `funlen`**: length alone does not make a function hard to read, so R10, R19, and R21 target the entanglement instead.
- **Restructuring the simplex loops and LU kernels**: they run on the hottest paths under the codegen invariants in `AGENTS.md`, and their length follows from the algorithms.
- **Editing `hasPotentialCancellation`**: Track 5 proves properties of its compiled ARM64 code (`assign/solver.go:658`), so any edit forces re-extraction.
- **Merging `solveDP` and `certifyDP`**: the two share control flow over different arithmetic, and a generic layer over float and exact dyadic arithmetic would be shallow and slow the float path. The reference DP and the Lean checker stay independent by design.
- **A central tolerance table or a test that bans literals**: R9 explains why.
- **Splitting `Model.compile`**: its flags accumulate in one linear pass.
- **A second parser for the sparse rows that the certificate writer emits**: a byte-level fast path for `{"terms":[{"col":j,"coeff":{...}},...]}` beside the full decoder. Ported onto `c2debb2`, it removed 6.9% of the instructions and 1.0% of the allocations of `CertifiedMILPDeadline/t3_mad_g4_i1000/no_limit` and nothing measurable on `t2_mkp_30`, too little to give the certificate checker a second parser of one format again after `0fceeee` reduced it to one.
- **Comparing integer rationals by their numerators in the certificate checker**: helpers that skip `big.Rat.Cmp`, which allocates even when both denominators are 1. On top of `96bde74` they removed 2.8% of the allocations and about 1.8% of the instructions of `CertifiedMILPDeadline/t3_mad_g4_i1000/no_limit`, yet no benchmark changed its time significantly, so they would add code to the checker without a measured speedup.
- **One helper for the duplicate-key check of the two JSON object scanners**: a helper that kept the first two keys in place and allocated the rest lazily slowed `CertifiedMILPDeadline/t2_mkp_30` by up to 4.4% with 14% more bytes allocated, and one that kept the original array on the stack executed about the same instructions in 1% to 2.5% more cycles, since it does not fit the inlining budget. The test `TestVIPRJSONObjectDuplicateKeysMatchJSONText` guards both copies of the check instead.
- **An inlined poller counter**: it made `viprPoller.poll` inlinable, yet no certified benchmark changed its time significantly against `5a5339d`, the `time_limit` variants that poll during verification included.
- **Two smaller checker patches from the same review**: skipping the copy in `certHasNonNullJSON` and the second validation scan before composite decoders, each estimated below 0.5% of a certified solve, which the AB/BA cannot resolve; the integer compare fast path, estimated larger, measured no time change.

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
