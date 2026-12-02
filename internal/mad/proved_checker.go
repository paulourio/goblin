package mad

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/paulourio/goblin/internal/formalcheck"
)

// WithProvedChecker enables fail-closed certification and routes every combinatorial
// MAD verdict through the proved Lean 4 `mad-check` CLI executable over `--jsonl`.
// When binDir is empty, `mad-check` is resolved from `GOBLIN_FORMAL_BIN_DIR` or `PATH`.
// Fails closed with ErrCertificationFailed if `mad-check` is unavailable or rejects the verdict.
func WithProvedChecker(binDir string) Option {
	hooks := &madCertHooks{
		certify: func(
			ctx context.Context,
			prob Problem,
			opt Options,
			info validatedProblem,
			start, deadline time.Time,
			hasDeadline, expired bool,
			done <-chan struct{},
		) (Result, error) {
			return certifyMADProved(ctx, binDir, prob, opt, info, start, deadline, hasDeadline, expired, done)
		},
	}
	return func(cfg *Options) {
		cfg.Certified = true
		cfg.cert = hooks
	}
}

func madProvedCallContext(ctx context.Context, hasDeadline bool, deadline time.Time) (context.Context, context.CancelFunc) {
	base := ctx
	if base == nil {
		base = context.Background()
	}
	if hasDeadline && !deadline.IsZero() {
		return context.WithDeadline(base, deadline)
	}
	return base, func() {}
}

type ratPair struct {
	num string
	den string
}

func float64ToRatPair(v float64) (ratPair, bool) {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return ratPair{}, false
	}
	neg, mant, exp, isZero := decomposeFloat64(v)
	if isZero {
		return ratPair{num: "0", den: "1"}, true
	}
	num, den := formalcheck.FormatDyadicLimbsRat([]uint64{mant}, exp, neg)
	return ratPair{num: num, den: den}, true
}

func buildMADProvedPayload(
	prob Problem,
	numGroups, numPeriods int,
	res Result,
	exactLevels []ratPair,
	exactObj ratPair,
	mode string,
) ([]byte, bool) {
	if len(exactLevels) != numGroups {
		return nil, false
	}
	bestBound := ratPair{num: "0", den: "1"}
	if mode == "optimal" {
		bestBound = exactObj
	} else if res.BestBound != 0 {
		var ok bool
		bestBound, ok = float64ToRatPair(res.BestBound)
		if !ok {
			return nil, false
		}
	}

	buf := make([]byte, 0, 512+(numGroups+len(prob.Items))*numPeriods*20)
	buf = append(buf, `{"mode":"`...)
	buf = append(buf, mode...)
	buf = append(buf, `","encoding":"bits","groups":`...)
	buf = formalcheck.AppendInt(buf, numGroups)
	buf = append(buf, `,"periods":`...)
	buf = formalcheck.AppendInt(buf, numPeriods)
	if prob.Baselines != nil {
		buf = append(buf, `,"baselines":[`...)
		for g, row := range prob.Baselines {
			if g > 0 {
				buf = append(buf, ',')
			}
			buf = append(buf, '[')
			for t, v := range row {
				if t > 0 {
					buf = append(buf, ',')
				}
				buf = formalcheck.AppendFloat64Bits(buf, v)
			}
			buf = append(buf, ']')
		}
		buf = append(buf, ']')
	}
	buf = append(buf, `,"items":[`...)
	for i, row := range prob.Items {
		if i > 0 {
			buf = append(buf, ',')
		}
		buf = append(buf, '[')
		for t, v := range row {
			if t > 0 {
				buf = append(buf, ',')
			}
			buf = formalcheck.AppendFloat64Bits(buf, v)
		}
		buf = append(buf, ']')
	}
	buf = append(buf, `],"step":`...)
	buf = formalcheck.AppendFloat64Bits(buf, prob.Step)
	buf = append(buf, `,"roundWeight":`...)
	buf = formalcheck.AppendFloat64Bits(buf, prob.RoundWeight)
	buf = append(buf, `,"allowZeroStep":`...)
	buf = formalcheck.AppendBool(buf, prob.AllowZeroStep)
	if len(prob.DesignatedItems) > 0 {
		buf = append(buf, `,"designated":[`...)
		for i, d := range prob.DesignatedItems {
			if i > 0 {
				buf = append(buf, ',')
			}
			buf = formalcheck.AppendInt(buf, d)
		}
		buf = append(buf, ']')
	}
	buf = append(buf, `,"assignment":[`...)
	for i, g := range res.Assignment {
		if i > 0 {
			buf = append(buf, ',')
		}
		buf = formalcheck.AppendInt(buf, g)
	}
	buf = append(buf, `],"levels":[`...)
	for g, lvl := range exactLevels {
		if g > 0 {
			buf = append(buf, ',')
		}
		buf = formalcheck.AppendRat(buf, lvl.num, lvl.den)
	}
	buf = append(buf, `],"steps":[`...)
	for g, st := range res.Steps {
		if g > 0 {
			buf = append(buf, ',')
		}
		buf = formalcheck.AppendInt64(buf, st)
	}
	buf = append(buf, `],"objective":`...)
	buf = formalcheck.AppendRat(buf, exactObj.num, exactObj.den)
	buf = append(buf, `,"bestBound":`...)
	buf = formalcheck.AppendRat(buf, bestBound.num, bestBound.den)
	buf = append(buf, '}')
	return buf, true
}

func certifyMADProved(
	ctx context.Context,
	binDir string,
	prob Problem,
	opt Options,
	info validatedProblem,
	start, deadline time.Time,
	hasDeadline, expired bool,
	done <-chan struct{},
) (Result, error) {
	if opt.Strategy == StrategyMILP {
		if opt.certFallback == nil {
			return Result{}, fmt.Errorf("%w: certified MILP fallback hook not installed", ErrCertificationFailed)
		}
		return opt.certFallback(ctx, prob, opt)
	}

	binPath, errBin := formalcheck.ResolveBinary(binDir, "mad-check")
	if errBin != nil {
		return Result{}, fmt.Errorf("%w: %w", ErrCertificationFailed, errBin)
	}

	res, err := certifyMAD(ctx, prob, opt, info, start, deadline, hasDeadline, expired, done)
	if err != nil {
		return Result{}, err
	}
	if res.Strategy == StrategyMILP {
		return res, nil
	}

	numGroups := info.numGroups
	numItems := info.numItems
	numPeriods := info.numPeriods
	uMaxF := info.uMaxF
	if numGroups <= 0 || numPeriods <= 0 {
		var valErr error
		numGroups, numItems, numPeriods, uMaxF, valErr = validateProblem(prob)
		if valErr != nil {
			return Result{}, fmt.Errorf("%w: %w", ErrCertificationFailed, valErr)
		}
	}

	if res.Status == StatusTimeLimit && len(res.Assignment) == 0 {
		return res, nil
	}
	mode := "optimal"
	if res.Status == StatusTimeLimit {
		mode = "eval"
	} else if res.Status != StatusOptimal {
		return Result{}, fmt.Errorf("%w: unexpected status %v", ErrCertificationFailed, res.Status)
	}

	spec, err := buildDyadicSpec(prob, numGroups, numPeriods, uMaxF)
	if err != nil {
		return Result{}, fmt.Errorf("%w: %w", ErrCertificationFailed, err)
	}
	objLimbs, _, levelLimbs, _, err := evalAssignmentDyadicBudgetWithLevels(
		prob, spec, numGroups, numItems, numPeriods, res.Assignment, res.Steps,
		true, deadline, hasDeadline, done, ctxErrFn(ctx),
	)
	if err != nil {
		if errors.Is(err, errTimeLimit) {
			return certifyTimeoutResult(
				prob, spec, true, uMaxF, false, numGroups, numItems, numPeriods,
				nil, opt.Strategy, start, deadline, hasDeadline, done, ctxErrFn(ctx),
			)
		}
		if ctx != nil && ctx.Err() != nil && errors.Is(err, ctx.Err()) {
			return Result{}, err
		}
		return Result{}, fmt.Errorf("%w: %w", ErrCertificationFailed, err)
	}

	objNum, objDen := formalcheck.FormatDyadicLimbsRat(objLimbs, spec.eMin, false)
	exactObj := ratPair{num: objNum, den: objDen}
	exactLevels := make([]ratPair, numGroups)
	for g := range numGroups {
		ln, ld := formalcheck.FormatDyadicLimbsRat(levelLimbs[g], spec.eM, false)
		exactLevels[g] = ratPair{num: ln, den: ld}
	}

	payload, ok := buildMADProvedPayload(prob, numGroups, numPeriods, res, exactLevels, exactObj, mode)
	if !ok {
		return Result{}, fmt.Errorf("%w: build mad-check payload", ErrCertificationFailed)
	}

	callCtx, cancel := madProvedCallContext(ctx, hasDeadline, deadline)
	defer cancel()
	resp, err := formalcheck.CallJSONL(callCtx, binPath, nil, payload)
	if err != nil {
		if ctx != nil && ctx.Err() != nil {
			return Result{}, ctx.Err()
		}
		if hasDeadline && errors.Is(err, context.DeadlineExceeded) {
			return certifyTimeoutResult(
				prob, spec, true, uMaxF, false, numGroups, numItems, numPeriods,
				nil, opt.Strategy, start, deadline, hasDeadline, done, ctxErrFn(ctx),
			)
		}
		return Result{}, fmt.Errorf("%w: mad-check transport: %w", ErrCertificationFailed, err)
	}
	if !resp.OK || resp.Mode != mode {
		return Result{}, fmt.Errorf("%w: mad-check rejected verdict: %s", ErrCertificationFailed, resp.Error)
	}
	if mode == "optimal" {
		if resp.Bound == nil || resp.Bound.Num != exactObj.num || resp.Bound.Den != exactObj.den {
			return Result{}, fmt.Errorf("%w: mad-check bound mismatch", ErrCertificationFailed)
		}
	} else {
		if resp.Objective == nil || resp.Objective.Num != exactObj.num || resp.Objective.Den != exactObj.den {
			return Result{}, fmt.Errorf("%w: mad-check objective mismatch", ErrCertificationFailed)
		}
	}
	res.SolveTime = time.Since(start)
	return res, nil
}
