package goblin

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"
)

// ErrNilProblem indicates that a nil *CompiledProblem was passed to SolveCompiled.
var ErrNilProblem = errors.New("goblin: nil CompiledProblem")

// ErrCertificationFailed indicates that runtime exact rational verification rejected the solver result.
var ErrCertificationFailed = errors.New("goblin: runtime exact rational certification failed")

type viprTraceHook interface {
	reset(p *CompiledProblem)
	hasCertificate() bool
	recordPresolveInfeasible(p *CompiledProblem, disableSIMD bool)
	recordRootInfeasibleEqRow(p *CompiledProblem)
	presolveMIP(
		ctx context.Context,
		p *CompiledProblem,
		backend Backend,
		disableSIMD bool,
		start, deadline time.Time,
		done <-chan struct{},
	) (workProb *CompiledProblem, earlyRes Result, doneEarly bool)
	newBabRecorder(p *CompiledProblem, disableSIMD bool) babVIPRHook
}

// Backend selects the underlying LP and MILP solver engine.
type Backend uint8

const (
	// BackendGo uses goblin's pure-Go Revised Dual/Primal Simplex and Branch-and-Cut solver (default).
	BackendGo Backend = iota
	// BackendCBC uses optional in-process C++ bindings (-tags cbc with cgo enabled) to COIN-OR CBC and CLP.
	BackendCBC
)

// String returns the short backend name ("Go" or "CBC").
func (b Backend) String() string {
	switch b {
	case BackendCBC:
		return "CBC"
	default:
		return "Go"
	}
}

// Options configures the goblin LP and MILP solver.
//
// Callers may configure Solve / SolveCompiled via functional constructors (such as
// WithBackend, WithCBC, WithSIMD, WithTimeLimit) or pass a bulk struct in a single call.
type Options struct {
	// MaxNodes caps the branch-and-bound nodes the search visits, counting the nodes of the
	// root sub-MIP heuristic (0, the default, sets no cap). Reaching it returns
	// StatusNodeLimit with a valid global bound. WithMaxNodes explains how to size it.
	MaxNodes int
	// MaxCutPasses limits the number of root cut rounds (0 disables cutting).
	MaxCutPasses int
	// MaxIter limits the total main-tree and root sub-MIP simplex pivots reported in
	// Result.Iterations (0 = unlimited). Auxiliary primal-heuristic LP probes use bounded
	// local budgets. Exceeding MaxIter returns StatusIterationLimit; once the root LP is
	// solved, BestBound remains a valid global bound.
	MaxIter int
	// RelGapTol is the relative MIP gap threshold measured on the linear objective
	// (|upper - lower| / max(1, |upper|), excluding ObjConstant, matching BackendCBC).
	RelGapTol float64
	// AbsGapTol is the absolute MIP gap at which the search stops.
	AbsGapTol float64
	// TimeLimit bounds the wall-clock solve time (0 = unlimited).
	TimeLimit time.Duration
	// Workers controls parallel Branch-and-Bound node evaluation on BackendGo
	// (<= 1 runs single-threaded; ignored on BackendCBC, which runs single-threaded).
	Workers int

	cutoffMin float64

	// Backend selects the solver engine (BackendGo by default, or BackendCBC).
	Backend Backend
	// DisableSIMD forces the pure-Go scalar kernels even when compiled with GOEXPERIMENT=simd.
	DisableSIMD bool
	// EnablePresolve runs MIP presolve and node-level bound tightening.
	EnablePresolve bool
	// EnableCuts runs root cutting-plane rounds (GMI, lifted covers, flow/VUB, MIR).
	EnableCuts bool
	// EnableHeuristics runs primal heuristics (rounding, diving, root sub-MIP).
	EnableHeuristics bool
	// EnableCombinatorialSearch detects separable combinatorial structures (such as L1/MAD
	// group-item allocation) and solves them via exact DFS or subset bitmask DP before Branch-and-Cut.
	EnableCombinatorialSearch bool
	// Certified enables fail-closed exact rational verification on the original problem.
	// When Certified is true, any gap tolerance not explicitly set defaults to 0.
	// Callers must enable this via WithCertified(true) or WithCertifiedWitness rather than a
	// bare struct literal, which fails closed with ErrCertificationFailed so uncertified binaries
	// dead-code-eliminate the certification engine.
	Certified bool

	hasCutoff            bool
	isSubMIP             bool
	defaultCutPassesUsed bool
	relGapTolSet         bool
	absGapTolSet         bool
	viprTrace            viprTraceHook
	certWitness          any
	certifyFn            func(context.Context, *CompiledProblem, Options, time.Time, <-chan struct{}) (Result, error)
	provedCheck          any
}

const (
	defaultMaxCutPasses    = 12
	defaultRelGapTol       = 1e-6
	defaultAbsGapTol       = 1e-6
	defaultPresolveMaxPass = 6
)

// DefaultOptions returns the default solver settings (pure-Go backend, presolve, cuts,
// and heuristics enabled, with no node, iteration, or time limit and MaxCutPasses = 12 on
// BackendGo). Untouched BackendCBC defaults map MaxCutPasses to 30 unless explicitly
// overridden.
func DefaultOptions() Options {
	return Options{
		Backend:                   BackendGo,
		EnablePresolve:            true,
		EnableCuts:                true,
		EnableHeuristics:          true,
		EnableCombinatorialSearch: true,
		MaxCutPasses:              defaultMaxCutPasses,
		RelGapTol:                 defaultRelGapTol,
		AbsGapTol:                 defaultAbsGapTol,
		defaultCutPassesUsed:      true,
	}
}

// Option mutates a solver settings struct before Solve or SolveCompiled runs.
type Option func(*Options)

// ApplyOptions folds a slice of functional modifiers onto the default solver settings.
func ApplyOptions(opts ...Option) Options {
	if len(opts) == 0 {
		return DefaultOptions()
	}
	return applyRootOptionsSlow(opts)
}

func (o Options) effectiveGapTols() (relTol, absTol float64) {
	relTol = o.RelGapTol
	absTol = o.AbsGapTol
	if o.Certified {
		if !o.relGapTolSet {
			relTol = 0
		}
		if !o.absGapTolSet {
			absTol = 0
		}
	}
	if relTol < 0 || math.IsNaN(relTol) {
		relTol = 0
	}
	if absTol < 0 || math.IsNaN(absTol) {
		absTol = 0
	}
	return relTol, absTol
}

func applyRootOptionsSlow(opts []Option) Options {
	cfg := DefaultOptions()
	for _, fn := range opts {
		if fn != nil {
			fn(&cfg)
		}
	}
	cfg.RelGapTol, cfg.AbsGapTol = cfg.effectiveGapTols()
	if cfg.viprTrace != nil {
		cfg.Workers = 1
	}
	return cfg
}

// WithOptions overwrites the solver settings with the supplied struct.
// Setting Options.Certified to true in a struct literal without calling
// WithCertified(true) intentionally fails closed with ErrCertificationFailed
// so default builds dead-code-eliminate the certification engine.
// WithOptions replaces all fields and resets functional hooks, so pass it before
// WithCertified, WithCertifiedWitness, or WithVIPRTrace.
func WithOptions(o Options) Option {
	return func(cfg *Options) {
		*cfg = o
		cfg.defaultCutPassesUsed = false
		if o.RelGapTol != defaultRelGapTol {
			cfg.relGapTolSet = true
		}
		if o.AbsGapTol != defaultAbsGapTol {
			cfg.absGapTolSet = true
		}
	}
}

// WithBackend selects the solver backend (BackendGo or BackendCBC).
func WithBackend(b Backend) Option {
	return func(cfg *Options) { cfg.Backend = b }
}

// WithCBC selects the optional in-process C++ COIN-OR CBC/CLP backend (shorthand for WithBackend(BackendCBC)).
// Requires building with -tags cbc and cgo enabled; otherwise Solve returns StatusUndefined.
// Access is serialized single-threaded (WithWorkers is ignored). Models with unresolved IEEE-754
// cancellation risk, tiny-pivot risk, or uncertified CBC exits transparently fall back to the
// compensated pure-Go engine while reporting Result.Backend == BackendCBC.
func WithCBC() Option {
	return func(cfg *Options) { cfg.Backend = BackendCBC }
}

// WithPureGo selects the pure-Go solver backend (shorthand for WithBackend(BackendGo)).
func WithPureGo() Option {
	return func(cfg *Options) { cfg.Backend = BackendGo }
}

// WithSIMD enables or disables hardware SIMD vector kernels at runtime when built with GOEXPERIMENT=simd.
func WithSIMD(enabled bool) Option {
	return func(cfg *Options) { cfg.DisableSIMD = !enabled }
}

// WithoutSIMD disables hardware SIMD vector kernels, forcing the pure-Go scalar path.
func WithoutSIMD() Option {
	return func(cfg *Options) { cfg.DisableSIMD = true }
}

// WithPresolve enables or disables MIP presolve and node bound tightening.
func WithPresolve(enabled bool) Option {
	return func(cfg *Options) { cfg.EnablePresolve = enabled }
}

// WithCuts enables or disables root cutting-plane rounds.
func WithCuts(enabled bool) Option {
	return func(cfg *Options) { cfg.EnableCuts = enabled }
}

// WithHeuristics enables or disables primal heuristics.
func WithHeuristics(enabled bool) Option {
	return func(cfg *Options) { cfg.EnableHeuristics = enabled }
}

// WithCombinatorialSearch enables or disables exact combinatorial search (DFS / bitmask DP)
// on detected separable structures such as L1/MAD allocation before Branch-and-Cut.
func WithCombinatorialSearch(enabled bool) Option {
	return func(cfg *Options) { cfg.EnableCombinatorialSearch = enabled }
}

// WithMaxNodes caps the branch-and-bound nodes the search visits (0, the default, sets no
// cap). A node counts once its LP relaxation is solved; nodes pruned by bound when the
// search selects them, and nodes still waiting in the queue, do not count. The cap also
// covers the nodes of the root sub-MIP heuristic. Reaching it returns StatusNodeLimit
// with the best incumbent and a valid global BestBound.
//
// A good cap depends on the model, because the cost of a node varies by orders of
// magnitude. Each visited node re-solves an LP warm-started from its parent, so a model
// with a few variables visits hundreds of thousands of nodes per second, while one with
// thousands of variables may visit only a few. WithTimeLimit bounds wall time directly;
// WithMaxNodes bounds effort identically on every machine, so repeated runs reproduce the
// same search.
//
// Memory follows the open queue in plain solves, which keep only the bound changes of each
// open node; a fast search that opens nodes faster than it closes them grows by a few
// hundred bytes per node and can fill gigabytes within minutes. Under WithCertified(true)
// or WithVIPRTrace, the certificate keeps the exact derivation of every visited node until
// the final check, so memory grows with each node visited and costs far more per node; give
// those solves a node or time limit. To size the cap for a model, solve it once under
// WithTimeLimit, divide Result.Nodes by Result.SolveTime for its node rate, record the peak
// memory of the process, and scale both to the budget. The section "Choosing a Node Limit"
// in docs/modeling-and-formats.md lists measured rates and memory peaks.
func WithMaxNodes(n int) Option {
	return func(cfg *Options) { cfg.MaxNodes = n }
}

// WithMaxCutPasses sets the maximum number of root cutting-plane rounds (0 disables cutting).
func WithMaxCutPasses(n int) Option {
	return func(cfg *Options) {
		cfg.MaxCutPasses = n
		cfg.defaultCutPassesUsed = false
	}
}

// WithWorkers sets the number of parallel Branch-and-Bound worker goroutines on BackendGo
// (<= 1 runs single-threaded; ignored on BackendCBC).
func WithWorkers(n int) Option {
	return func(cfg *Options) { cfg.Workers = n }
}

// WithMaxIter sets the maximum total simplex pivots (0 = unlimited).
func WithMaxIter(n int) Option {
	return func(cfg *Options) { cfg.MaxIter = n }
}

// WithRelGapTol sets the relative MIP gap threshold.
func WithRelGapTol(tol float64) Option {
	return func(cfg *Options) {
		cfg.RelGapTol = tol
		cfg.relGapTolSet = true
	}
}

// WithAbsGapTol sets the absolute MIP gap threshold.
func WithAbsGapTol(tol float64) Option {
	return func(cfg *Options) {
		cfg.AbsGapTol = tol
		cfg.absGapTolSet = true
	}
}

// WithTimeLimit sets the wall-clock time limit for the solve. Under WithCertified(true) the
// limit also covers exact certification: when it expires before certification reaches a
// verdict, the solve returns StatusTimeLimit with the trivial dual bound and the search
// incumbent, kept only when it verifies exactly over the rationals. With WithVIPRTrace but
// without WithCertified, the limit stops the search, but the trace still receives its complete
// certificate, so the solve can return after the limit by the time certificate emission takes.
func WithTimeLimit(d time.Duration) Option {
	return func(cfg *Options) { cfg.TimeLimit = d }
}

func stopRequested(deadline time.Time, done <-chan struct{}) bool {
	if done != nil {
		select {
		case <-done:
			return true
		default:
		}
	}
	return !deadline.IsZero() && time.Now().After(deadline)
}

// Result holds the terminal status, objective value, primal and dual vectors,
// and search counters returned by Solve and SolveCompiled.
type Result struct {
	Values       []float64
	Duals        []float64
	ReducedCosts []float64
	modelID      uint64
	Objective    float64
	BestBound    float64
	RootLPBound  float64
	RootCutBound float64
	Nodes        int
	Iterations   int
	CutsAdded    int
	SolveTime    time.Duration
	Backend      Backend
	Status       Status
	// FellBackToGo reports whether a BackendCBC solve delegated execution to the pure-Go engine.
	FellBackToGo bool
}

// Lookup returns the primal value of variable v in the incumbent vector and reports
// whether v belongs to the solved model and an incumbent vector is present.
func (r *Result) Lookup(v Var) (float64, bool) {
	if r == nil || v == 0 {
		return 0, false
	}
	idx := v.Index()
	if idx < 0 || idx >= len(r.Values) {
		return 0, false
	}
	if r.modelID != 0 && v.modelTag() != modelVarTag(r.modelID) {
		return 0, false
	}
	return r.Values[idx], true
}

// Value returns the primal value of variable v in the incumbent vector, or 0 when absent.
func (r *Result) Value(v Var) float64 {
	val, _ := r.Lookup(v)
	return val
}

// Solve compiles and solves the Model under ctx, applying any supplied functional modifiers to the default settings.
// When ctx is canceled or its deadline expires, Solve aborts and returns (Result{}, ctx.Err()).
// When WithTimeLimit expires, Solve returns (res, nil) with res.Status == StatusTimeLimit and the best incumbent found.
func (m *Model) Solve(ctx context.Context, opts ...Option) (Result, error) {
	if m == nil {
		if ctx != nil {
			if err := ctx.Err(); err != nil {
				return Result{}, err
			}
		}
		opt := ApplyOptions(opts...)
		if rw, ok := opt.certWitness.(interface{ resetWitness() }); ok {
			rw.resetWitness()
		}
		return Result{
			Backend: opt.Backend,
			Status:  StatusUndefined,
		}, ErrNilModel
	}
	p := m.Compile()
	return SolveCompiled(ctx, p, opts...)
}

func trivialDualBound(sense Sense) float64 {
	if sense == Maximize {
		return math.Inf(1)
	}
	return math.Inf(-1)
}

func isLimitStatus(st Status) bool {
	return st == StatusTimeLimit || st == StatusIterationLimit || st == StatusNodeLimit
}

func isOppositeInfBound(sense Sense, b float64) bool {
	if sense == Maximize {
		return math.IsInf(b, -1)
	}
	return math.IsInf(b, 1)
}

// SolveCompiled solves a pre-compiled CompiledProblem under ctx using the selected backend
// (pure-Go Branch-and-Cut by default, or COIN-OR CBC/CLP when WithCBC() / WithBackend(BackendCBC) is passed).
// When ctx is canceled or its deadline expires, SolveCompiled aborts and returns (Result{}, ctx.Err()).
// When WithTimeLimit expires, SolveCompiled returns (res, nil) with res.Status == StatusTimeLimit and the best incumbent found.
func SolveCompiled(ctx context.Context, p *CompiledProblem, opts ...Option) (Result, error) {
	start := time.Now()
	opt := ApplyOptions(opts...)
	if rw, ok := opt.certWitness.(interface{ resetWitness() }); ok {
		rw.resetWitness()
	}
	var done <-chan struct{}
	if ctx != nil {
		done = ctx.Done()
		if err := ctx.Err(); err != nil {
			return Result{}, err
		}
	}
	if opt.viprTrace != nil {
		opt.viprTrace.reset(p)
	}
	if p == nil {
		return Result{
			Backend:   opt.Backend,
			Status:    StatusUndefined,
			SolveTime: time.Since(start),
		}, ErrNilProblem
	}
	if opt.Backend != BackendGo && opt.Backend != BackendCBC {
		return Result{
			modelID:   p.modelID,
			Backend:   opt.Backend,
			Status:    StatusUndefined,
			SolveTime: time.Since(start),
		}, fmt.Errorf("goblin: invalid backend %d", opt.Backend)
	}
	if p.invalidErr != nil {
		return Result{
			modelID:   p.modelID,
			Backend:   opt.Backend,
			Status:    StatusUndefined,
			SolveTime: time.Since(start),
		}, p.invalidErr
	}
	if opt.Certified {
		if opt.certifyFn == nil {
			return Result{
				modelID:   p.modelID,
				Backend:   opt.Backend,
				Status:    StatusNumericalError,
				SolveTime: time.Since(start),
			}, ErrCertificationFailed
		}
		return opt.certifyFn(ctx, p, opt, start, done)
	}
	var deadline time.Time
	expired := opt.TimeLimit < 0
	if opt.TimeLimit > 0 {
		deadline = start.Add(opt.TimeLimit)
		expired = !start.Before(deadline)
	}
	if expired {
		return Result{
			modelID:   p.modelID,
			Backend:   opt.Backend,
			Status:    StatusTimeLimit,
			BestBound: trivialDualBound(p.sense),
			SolveTime: time.Since(start),
		}, nil
	}
	var res Result
	if opt.Backend == BackendCBC {
		res = solveCBC(ctx, p, opt, start, deadline, done)
	} else {
		res = solveCompensatedEngine(ctx, p, opt, BackendGo, start, deadline, done)
	}
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return Result{}, err
		}
	}
	return res, nil
}

func hasEmptyInfeasibleRow(p *CompiledProblem) bool {
	if p == nil || p.invalidErr != nil {
		return false
	}
	eo := p.exactOrig
	for i := range p.numConstraints {
		if p.rowPtr[i+1] != p.rowPtr[i] {
			continue
		}
		if eo != nil && i < len(eo.rows) && eo.rows[i].hasDupLoss {
			continue
		}
		rhsHi, rhsLo := p.rowRHS[i], 0.0
		if eo != nil && i < len(eo.rows) && eo.rows[i].rhsInexact && (!eo.rows[i].intTightened || eo.origProb == nil) {
			rhsHi, rhsLo = twoSumExact(eo.rows[i].rhs, -eo.rows[i].exprConst)
		}
		sgn := 0
		switch {
		case rhsHi > 0:
			sgn = 1
		case rhsHi < 0:
			sgn = -1
		case rhsLo > 0:
			sgn = 1
		case rhsLo < 0:
			sgn = -1
		}
		switch p.rowSense[i] {
		case LessEqual:
			if sgn < 0 {
				return true
			}
		case GreaterEqual:
			if sgn > 0 {
				return true
			}
		case Equal:
			if sgn != 0 {
				return true
			}
		}
	}
	return false
}

func solveCompensatedEngine(ctx context.Context, p *CompiledProblem, opt Options, backend Backend, start, deadline time.Time, done <-chan struct{}) Result {
	res := solveCompensatedEngineCore(ctx, p, opt, backend, start, deadline, done)
	if ctx != nil && ctx.Err() != nil {
		return Result{}
	}
	res.Backend = backend
	if backend == BackendCBC {
		res.FellBackToGo = true
	}
	return res
}

func solveCompensatedEngineCore(ctx context.Context, p *CompiledProblem, opt Options, backend Backend, start, deadline time.Time, done <-chan struct{}) Result {
	exactMode := opt.Certified || opt.viprTrace != nil
	if (exactMode && p.isMIP && p.exactOrig != nil && p.exactOrig.intEqInfeas) || hasEmptyInfeasibleRow(p) {
		if opt.viprTrace != nil {
			opt.viprTrace.recordRootInfeasibleEqRow(p)
		}
		return Result{
			modelID:   p.modelID,
			Backend:   backend,
			Status:    StatusInfeasible,
			SolveTime: time.Since(start),
		}
	}
	if opt.EnableCombinatorialSearch && p.isMIP && opt.viprTrace == nil && !opt.isSubMIP && !opt.hasCutoff && p.exactOrig == nil {
		if combRes, handled := trySolveCombinatorialMAD(ctx, p, backend, start, deadline); handled {
			return combRes
		}
		if ctx != nil && ctx.Err() != nil {
			return Result{}
		}
	}
	baseProb := p
	if exactMode && p.isMIP {
		baseProb = p.exactTightenedProblem()
	}
	workProb := baseProb
	var lpPre lpPresolveResult
	usedLPPresolve := false
	if opt.EnablePresolve && p.isMIP {
		if opt.viprTrace != nil {
			if p.exactOrig == nil {
				var earlyRes Result
				var doneEarly bool
				workProb, earlyRes, doneEarly = opt.viprTrace.presolveMIP(ctx, p, backend, opt.DisableSIMD, start, deadline, done)
				if doneEarly {
					return earlyRes
				}
			}
		} else {
			preRes := presolveWithDeadline(baseProb, defaultPresolveMaxPass, deadline, done)
			if ctx != nil && ctx.Err() != nil {
				return Result{}
			}
			if preRes.TimedOut {
				return Result{
					modelID:   p.modelID,
					Backend:   backend,
					Status:    StatusTimeLimit,
					BestBound: trivialDualBound(p.sense),
					SolveTime: time.Since(start),
				}
			}
			if preRes.Infeasible {
				return Result{
					modelID:   p.modelID,
					Backend:   backend,
					Status:    StatusInfeasible,
					SolveTime: time.Since(start),
				}
			}
			if preRes.Reduced != nil && preRes.Reduced.invalidErr == nil {
				workProb = preRes.Reduced
			}
		}
	} else if opt.EnablePresolve && opt.viprTrace == nil && !p.isMIP && p.numConstraints > 0 && p.numVars > 0 {
		lpPre = presolveLPWithDeadline(p, defaultPresolveMaxPass, deadline, done)
		if ctx != nil && ctx.Err() != nil {
			return Result{}
		}
		if lpPre.TimedOut {
			return Result{
				modelID:   p.modelID,
				Backend:   backend,
				Status:    StatusTimeLimit,
				BestBound: trivialDualBound(p.sense),
				SolveTime: time.Since(start),
			}
		}
		// Trust lpPre.Infeasible directly only when no fixed-column substitution ran;
		// float64 substitution residuals can make a feasible LP look infeasible, so fall
		// through to the original LP whenever FixedSubst > 0.
		if lpPre.Infeasible && lpPre.FixedSubst == 0 {
			return Result{
				modelID:   p.modelID,
				Backend:   backend,
				Status:    StatusInfeasible,
				SolveTime: time.Since(start),
			}
		}
		if !lpPre.Infeasible && lpPre.Reduced != nil && lpPre.Reduced != p && lpPre.Reduced.invalidErr == nil {
			workProb = lpPre.Reduced
			usedLPPresolve = true
		}
	}

	res := solveBranchAndCutWithDone(workProb, opt, start, deadline, done)
	if ctx != nil && ctx.Err() != nil {
		return Result{}
	}
	if workProb != baseProb {
		needFallback := false
		if usedLPPresolve {
			// Substituting a fixed column in float64 can leave a rounding residual in a bound,
			// such as 3.857*x1 <= -1.3e-15 with x1 >= 0, that makes the reduced LP infeasible
			// in exact arithmetic while the original LP is feasible, so infeasibility is retried
			// on the original LP like the other verdicts presolve can corrupt.
			if res.Status == StatusUnbounded || res.Status == StatusNumericalError || res.Status == StatusInfeasible {
				needFallback = true
			} else if res.Status == StatusOptimal && (len(res.Values) != p.numVars || !postsolveLP(p, &lpPre, &res)) {
				needFallback = true
			}
		} else if res.Status == StatusUnbounded || res.Status == StatusNumericalError {
			needFallback = true
		} else if opt.viprTrace != nil && (res.Status == StatusOptimal || res.Status == StatusInfeasible) && !opt.viprTrace.hasCertificate() {
			needFallback = true
		} else if len(res.Values) == baseProb.numVars {
			bV, rV, iV := baseProb.MaxViolation(res.Values, baseProb.isMIP)
			if !(bV <= incumbentTol && rV <= incumbentTol && iV <= incumbentTol) || (baseProb.isMIP && violatesExactIntRows(baseProb, findExactIntRows(baseProb), res.Values)) {
				needFallback = true
			}
		}
		if needFallback {
			if opt.viprTrace != nil {
				opt.viprTrace.reset(p)
			}
			fallbackOpt := opt
			fallbackOpt.EnablePresolve = false
			if fallbackOpt.MaxIter > 0 {
				rem := fallbackOpt.MaxIter - res.Iterations
				if rem <= 0 {
					return Result{
						modelID:    p.modelID,
						Backend:    backend,
						Status:     StatusIterationLimit,
						BestBound:  trivialDualBound(p.sense),
						Nodes:      res.Nodes,
						Iterations: res.Iterations,
						SolveTime:  time.Since(start),
					}
				}
				fallbackOpt.MaxIter = rem
			}
			if fallbackOpt.MaxNodes > 0 {
				remNodes := fallbackOpt.MaxNodes - res.Nodes
				if remNodes <= 0 {
					return Result{
						modelID:    p.modelID,
						Backend:    backend,
						Status:     StatusNodeLimit,
						BestBound:  trivialDualBound(p.sense),
						Nodes:      res.Nodes,
						Iterations: res.Iterations,
						SolveTime:  time.Since(start),
					}
				}
				fallbackOpt.MaxNodes = remNodes
			}
			fbRes := solveBranchAndCutWithDone(baseProb, fallbackOpt, start, deadline, done)
			if ctx != nil && ctx.Err() != nil {
				return Result{}
			}
			fbRes.Nodes += res.Nodes
			fbRes.Iterations += res.Iterations
			fbRes.Backend = backend
			return fbRes
		}
		if len(res.Values) == p.numVars {
			hasCertObj := opt.viprTrace != nil && opt.viprTrace.hasCertificate() && res.Status == StatusOptimal && !isNonFinite(res.Objective)
			if !hasCertObj {
				res.Objective = p.EvaluateObjective(res.Values)
			}
			if res.Status == StatusOptimal && (math.IsNaN(res.Objective) || math.IsInf(res.Objective, 0) || math.IsNaN(res.BestBound) || math.IsInf(res.BestBound, 0)) {
				if opt.viprTrace != nil {
					opt.viprTrace.reset(p)
				}
				return Result{
					modelID:    p.modelID,
					Backend:    backend,
					Status:     StatusNumericalError,
					Nodes:      res.Nodes,
					Iterations: res.Iterations,
					CutsAdded:  res.CutsAdded,
					SolveTime:  time.Since(start),
				}
			}
			if usedLPPresolve && res.Status == StatusOptimal && !hasCertObj {
				res.BestBound = res.Objective
				res.RootLPBound = res.Objective
				res.RootCutBound = res.Objective
			}
		}
	}
	res.Backend = backend
	return res
}
