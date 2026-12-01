# Roadmap: Open Work

Each entry below names open work, the evidence behind it, the next step, and what closes it. Entries marked P1 block the next merge to `master`. Entries marked P2 change solver or tooling behavior and need their own design, while entries marked P3 are cleanups that each need a separate benchmarked commit. Delete an entry in the commit that resolves it, and cite its ID in that commit message.

| ID | Priority | Open item | Area |
| :--- | :--- | :--- | :--- |
| R5 | P2 | Prove integer infeasibility of equality systems with free integer columns | Presolve and cuts |
| R11 | P2 | Decide whether each cut family derives float and exact cuts from one derivation | Cuts |
| R13 | P3 | Time public instances with repeated, interleaved trials | Benchmarks |
| R15 | P3 | Route certified verdicts through the proved checkers on request | Formal verification |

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

## P3: Cleanups

Every code change in this section touches sources that the telemetry fingerprint covers, so each one needs a full telemetry refresh in its own commit, and the changes on hot paths also need the appendix procedure. Batch these changes so that they share refreshes.

### R13. Public-Instance Timing

Every speed claim in `docs/benchmarks.md` comes from synthetic families of at most 4,036 variables. Each instance is timed once per harness, the harnesses run one after another, and no timing table in the guide uses the public Netlib and MIPLIB models under `testdata/public`.

- **Next step**: add a public-instance suite to `cmd/goblin-bench` that repeats each instance and interleaves goblin and CBC trials on one pinned core, and generate its table into `docs/benchmarks.md` from the telemetry.
- **Done when**: the benchmark guide reports public-instance timings with per-instance spread.

### R15. Proved Checkers on Request

Certified solves run the unproved Go checkers in `certified.go`, `vipr_trace.go`, `exact_polish.go`, `assign/certified.go`, and `internal/mad/certified.go`. The proved Lean checkers run only in tests under `GOBLIN_FORMAL=1`, and the differential tests between the two narrow the translation gap without closing it. Linking the Lean-compiled C into the Go binary would need the Lean runtime and would break `CGO_ENABLED=0` builds. Calling the proved command-line checkers avoids both, and the line-delimited JSON protocol in `formal_oracle_pool_test.go` already does so for tests.

- **Next step**: move that protocol out of the test files and add an opt-in option that sends each certified verdict to the matching checker (`lsap-check`, `mad-check`, `lp-check`, or `vipr-check`), keeping the Go checkers as the default. Certificate size dominates the cost of each call; sparse base rows cut the `t3_mad_g4_i1000` certificate check to about 1 s.
- **Done when**: an option exists under which every certified verdict comes from a proved checker.

## Rejected Changes

Review rejected the following changes. Reopen one only with new evidence.

- **Splitting `exploreTree` by phase**: the function already delegates to helpers with request structs, such as `selectBranchVar`, `createChildNodesWithOrbit`, `solveNodeLP`, and `shouldPruneNode`. Cutting the remaining loop by execution order would be temporal decomposition; its real costs were the scattered limit exits, which `recordLimit` now decides, and the certificate branches that changed the search without saying why, which now say so.
- **Line-count limits such as `funlen`**: length alone does not make a function hard to read, so R19 targets the entanglement instead.
- **A nil recorder that accepts the record-only calls in `exploreTree`**: the search reaches the VIPR recorder through the `babVIPRHook` interface so that Go's linker drops `vipr_trace.go` from binaries that never trace, and a nil interface cannot take a call. A concrete pointer type would let the nil calls through but link the recorder into every binary, and wrappers would only move the five nil checks. The checks that change the search say why instead.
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
