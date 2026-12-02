package goblin

import (
	"context"
	"errors"
	"math/big"

	"github.com/paulourio/goblin/internal/formalcheck"
	"github.com/paulourio/goblin/internal/mad"
)

// WithProvedChecker enables fail-closed certification and routes every certified
// verdict through the matching proved Lean 4 CLI checker over `--jsonl`
// (`lp-check` for LPs and unboundedness rays, `vipr-check` for Branch-and-Cut
// MILPs and VIPR traces, and `mad-check` for combinatorial MAD solves).
// When binDir is empty, checker binaries are resolved from `GOBLIN_FORMAL_BIN_DIR`
// or `PATH`. Keeps pure-Go checkers as the default when omitted, preserves
// `CGO_ENABLED=0`, and fails closed with ErrCertificationFailed if the matching
// checker is unavailable or rejects the verdict.
func WithProvedChecker(binDir string) Option {
	hooks := &provedCheckerHooks{
		verifyLP: func(ctx context.Context, stop exactStop, p *CompiledProblem, opt Options, res Result, wit *lpCertWitness) error {
			return verifyLPWithProvedChecker(ctx, binDir, stop, p, opt, res, wit)
		},
		verifyMIP: func(ctx context.Context, stop exactStop, p *CompiledProblem, trace *VIPRTrace, wit *lpCertWitness, res Result, opt Options, cw CertifiedWitness) error {
			return verifyMIPWithProvedChecker(ctx, binDir, stop, p, trace, wit, res, opt, cw)
		},
		madOpt: func() mad.Option {
			return mad.WithProvedChecker(binDir)
		},
	}
	return func(cfg *Options) {
		cfg.Certified = true
		cfg.certifyFn = solveCertified
		cfg.provedCheck = hooks
	}
}

func provedCallContext(ctx context.Context, stop exactStop) (context.Context, context.CancelFunc) {
	base := ctx
	if base == nil {
		base = context.Background()
	}
	if !stop.deadline.IsZero() {
		return context.WithDeadline(base, stop.deadline)
	}
	return base, func() {}
}

func provedCallErr(ctx context.Context, stop exactStop, err error) error {
	if ctx != nil && ctx.Err() != nil {
		return errCertStopped
	}
	if stop.canceled() || errors.Is(err, context.DeadlineExceeded) {
		return errCertStopped
	}
	return ErrCertificationFailed
}

func provedMinRatFromUser(p *CompiledProblem, userRat *big.Rat) *big.Rat {
	if userRat == nil {
		return nil
	}
	out := new(big.Rat).Set(userRat)
	if p.sense == Maximize {
		out.Neg(out)
	}
	return out
}

func appendBigRatJSON(buf []byte, r *big.Rat) []byte {
	if r == nil {
		return append(buf, `{"num":"0","den":"1"}`...)
	}
	buf = append(buf, `{"num":"`...)
	buf = r.Num().Append(buf, 10)
	buf = append(buf, `","den":"`...)
	buf = r.Denom().Append(buf, 10)
	buf = append(buf, `"}`...)
	return buf
}

func ratJSONToBigRat(r *formalcheck.RatJSON) (*big.Rat, bool) {
	if r == nil {
		return nil, false
	}
	num, ok := new(big.Int).SetString(r.Num, 10)
	if !ok {
		return nil, false
	}
	den, ok := new(big.Int).SetString(r.Den, 10)
	if !ok || den.Sign() <= 0 {
		return nil, false
	}
	return new(big.Rat).SetFrac(num, den), true
}

func provedSenseStr(s ConstraintSense) string {
	switch s {
	case LessEqual:
		return "le"
	case GreaterEqual:
		return "ge"
	case Equal:
		return "eq"
	default:
		return ""
	}
}

func appendLPBaseJSON(buf []byte, p *CompiledProblem, mode string, zeroObj bool) ([]byte, bool) {
	if p == nil {
		return nil, false
	}
	n := p.numVars
	m := p.numConstraints

	var objConst *big.Rat
	var objMin []*big.Rat
	if zeroObj {
		objConst = new(big.Rat)
		objMin = make([]*big.Rat, n)
	} else {
		var okC, okV bool
		objConst, okC = exactObjConstMinRat(p)
		objMin, okV = exactMinObjVecRat(p)
		if !okC || !okV || len(objMin) != n {
			return nil, false
		}
	}

	buf = append(buf, `{"mode":"`...)
	buf = append(buf, mode...)
	buf = append(buf, `","numVars":`...)
	buf = formalcheck.AppendInt(buf, n)
	buf = append(buf, `,"numRows":`...)
	buf = formalcheck.AppendInt(buf, m)
	buf = append(buf, `,"objConst":`...)
	buf = appendBigRatJSON(buf, objConst)

	buf = append(buf, `,"obj":[`...)
	for j := range n {
		if j > 0 {
			buf = append(buf, ',')
		}
		buf = appendBigRatJSON(buf, objMin[j])
	}
	buf = append(buf, `],"lb":[`...)
	for j := range n {
		if j > 0 {
			buf = append(buf, ',')
		}
		hasLB, lr, okL := exactVarLBRat(p, j)
		if !okL {
			return nil, false
		}
		if hasLB {
			buf = appendBigRatJSON(buf, lr)
		} else {
			buf = append(buf, "null"...)
		}
	}
	buf = append(buf, `],"ub":[`...)
	for j := range n {
		if j > 0 {
			buf = append(buf, ',')
		}
		hasUB, ur, okU := exactVarUBRat(p, j)
		if !okU {
			return nil, false
		}
		if hasUB {
			buf = appendBigRatJSON(buf, ur)
		} else {
			buf = append(buf, "null"...)
		}
	}
	buf = append(buf, `],"rows":[`...)
	for i := range m {
		if i > 0 {
			buf = append(buf, ',')
		}
		sStr := provedSenseStr(p.rowSense[i])
		if sStr == "" {
			return nil, false
		}
		rhsRat, okR := exactRowRHSRat(p, i)
		if !okR {
			return nil, false
		}
		cols, vals, okT := exactCanonicalRowTermsRat(p, i)
		if !okT || len(cols) != len(vals) {
			return nil, false
		}
		buf = append(buf, `{"sense":"`...)
		buf = append(buf, sStr...)
		buf = append(buf, `","rhs":`...)
		buf = appendBigRatJSON(buf, rhsRat)
		buf = append(buf, `,"terms":[`...)
		for k, col := range cols {
			if k > 0 {
				buf = append(buf, ',')
			}
			buf = append(buf, `{"col":`...)
			buf = formalcheck.AppendInt(buf, col)
			buf = append(buf, `,"coeff":`...)
			buf = appendBigRatJSON(buf, vals[k])
			buf = append(buf, '}')
		}
		buf = append(buf, `]}`...)
	}
	buf = append(buf, ']')
	return buf, true
}

func appendRatArrayField(buf []byte, key string, vals []*big.Rat) []byte {
	buf = append(buf, `,"`...)
	buf = append(buf, key...)
	buf = append(buf, `":[`...)
	for i, r := range vals {
		if i > 0 {
			buf = append(buf, ',')
		}
		buf = appendBigRatJSON(buf, r)
	}
	buf = append(buf, ']')
	return buf
}

func provedProjectDualCone(p *CompiledProblem, dualMin []*big.Rat) []*big.Rat {
	m := p.numConstraints
	out := make([]*big.Rat, m)
	for i := range m {
		yi := new(big.Rat)
		if i < len(dualMin) && dualMin[i] != nil {
			yi.Set(dualMin[i])
		}
		if p.rowSense[i] == LessEqual && yi.Sign() > 0 {
			yi.SetInt64(0)
		} else if p.rowSense[i] == GreaterEqual && yi.Sign() < 0 {
			yi.SetInt64(0)
		}
		out[i] = yi
	}
	return out
}

func provedNegatedFarkasForTrack3(w []*big.Rat) []*big.Rat {
	out := make([]*big.Rat, len(w))
	for i, wi := range w {
		if wi == nil {
			out[i] = new(big.Rat)
		} else {
			out[i] = new(big.Rat).Neg(wi)
		}
	}
	return out
}

func verifyPrimalFeasibleViaLPCheck(
	ctx context.Context,
	binPath string,
	stop exactStop,
	p *CompiledProblem,
	x []*big.Rat,
) error {
	buf, ok := appendLPBaseJSON(make([]byte, 0, 512), p, "optimal", true)
	if !ok {
		return ErrCertificationFailed
	}
	buf = appendRatArrayField(buf, "x", x)
	buf = appendRatArrayField(buf, "y", make([]*big.Rat, p.numConstraints))
	buf = append(buf, '}')

	callCtx, cancel := provedCallContext(ctx, stop)
	defer cancel()
	resp, err := formalcheck.CallJSONL(callCtx, binPath, nil, buf)
	if err != nil {
		return provedCallErr(ctx, stop, err)
	}
	if !resp.OK || resp.Mode != "optimal" {
		return ErrCertificationFailed
	}
	return nil
}

func verifyUnboundedViaLPCheck(
	ctx context.Context,
	binPath string,
	stop exactStop,
	p *CompiledProblem,
	u UnboundedCertificate,
) error {
	mode := "unbounded"
	if u.IsMIP {
		mode = "milp-unbounded"
	}
	buf, ok := appendLPBaseJSON(make([]byte, 0, 512), p, mode, false)
	if !ok {
		return ErrCertificationFailed
	}
	buf = appendRatArrayField(buf, "x0", u.X0)
	buf = appendRatArrayField(buf, "d", u.Ray)
	if u.IsMIP {
		buf = append(buf, `,"intCols":[`...)
		for i, col := range p.intCols {
			if i > 0 {
				buf = append(buf, ',')
			}
			buf = formalcheck.AppendInt(buf, col)
		}
		buf = append(buf, ']')
	}
	buf = append(buf, '}')

	callCtx, cancel := provedCallContext(ctx, stop)
	defer cancel()
	resp, err := formalcheck.CallJSONL(callCtx, binPath, nil, buf)
	if err != nil {
		return provedCallErr(ctx, stop, err)
	}
	if !resp.OK || resp.Mode != mode {
		return ErrCertificationFailed
	}
	return nil
}

func verifyLPWithProvedChecker(
	ctx context.Context,
	binDir string,
	stop exactStop,
	p *CompiledProblem,
	opt Options,
	res Result,
	wit *lpCertWitness,
) error {
	if p == nil || wit == nil {
		return ErrCertificationFailed
	}
	lpBin, err := formalcheck.ResolveBinary(binDir, "lp-check")
	if err != nil {
		return ErrCertificationFailed
	}

	callCtx, cancel := provedCallContext(ctx, stop)
	defer cancel()

	switch res.Status {
	case StatusOptimal:
		relTol, absTol := opt.effectiveGapTols()
		yProj := provedProjectDualCone(p, wit.dualMin)
		objUser, okObj := evalExactUserObjRat(p, wit.primal)
		if !okObj {
			return ErrCertificationFailed
		}
		objMin := provedMinRatFromUser(p, objUser)

		mode := "optimal"
		if relTol > 0 || absTol > 0 {
			mode = "safe-bound"
		}
		buf, ok := appendLPBaseJSON(make([]byte, 0, 512), p, mode, false)
		if !ok {
			return ErrCertificationFailed
		}
		buf = appendRatArrayField(buf, "x", wit.primal)
		buf = appendRatArrayField(buf, "y", yProj)
		if mode == "safe-bound" {
			buf = append(buf, `,"primalObj":`...)
			buf = appendBigRatJSON(buf, objMin)
		}
		buf = append(buf, '}')

		resp, callErr := formalcheck.CallJSONL(callCtx, lpBin, nil, buf)
		if callErr != nil {
			return provedCallErr(ctx, stop, callErr)
		}
		if !resp.OK || resp.Mode != mode || resp.Bound == nil {
			return ErrCertificationFailed
		}
		gotBnd, okB := ratJSONToBigRat(resp.Bound)
		if !okB {
			return ErrCertificationFailed
		}
		if mode == "optimal" {
			if gotBnd.Cmp(objMin) != 0 {
				return ErrCertificationFailed
			}
			return nil
		}
		if !exactGapClosedRat(p, wit.primal, gotBnd, relTol, absTol) ||
			!floatBestBoundValidAndClosed(p, wit.primal, gotBnd, res, opt, wit.polished) {
			return ErrCertificationFailed
		}
		return nil

	case StatusInfeasible:
		if wit.hasDirectInfeas {
			for j := range p.numVars {
				hasLB, lr, okL := exactVarLBRat(p, j)
				hasUB, ur, okU := exactVarUBRat(p, j)
				if hasLB && hasUB && okL && okU && lr.Cmp(ur) > 0 {
					buf, ok := appendLPBaseJSON(make([]byte, 0, 512), p, "bound-conflict", false)
					if !ok {
						return ErrCertificationFailed
					}
					buf = append(buf, `,"col":`...)
					buf = formalcheck.AppendInt(buf, j)
					buf = append(buf, '}')
					resp, callErr := formalcheck.CallJSONL(callCtx, lpBin, nil, buf)
					if callErr != nil {
						return provedCallErr(ctx, stop, callErr)
					}
					if !resp.OK || resp.Mode != "bound-conflict" {
						return ErrCertificationFailed
					}
					return nil
				}
			}
			wEmpty, okEmpty := emptyRowFarkas(p)
			if !okEmpty {
				return ErrCertificationFailed
			}
			buf, ok := appendLPBaseJSON(make([]byte, 0, 512), p, "farkas", false)
			if !ok {
				return ErrCertificationFailed
			}
			buf = appendRatArrayField(buf, "w", provedNegatedFarkasForTrack3(wEmpty))
			buf = append(buf, '}')
			resp, callErr := formalcheck.CallJSONL(callCtx, lpBin, nil, buf)
			if callErr != nil {
				return provedCallErr(ctx, stop, callErr)
			}
			if !resp.OK || resp.Mode != "farkas" {
				return ErrCertificationFailed
			}
			return nil
		}
		if len(wit.farkasW) != p.numConstraints {
			return ErrCertificationFailed
		}
		buf, ok := appendLPBaseJSON(make([]byte, 0, 512), p, "farkas", false)
		if !ok {
			return ErrCertificationFailed
		}
		buf = appendRatArrayField(buf, "w", provedNegatedFarkasForTrack3(wit.farkasW))
		buf = append(buf, '}')
		resp, callErr := formalcheck.CallJSONL(callCtx, lpBin, nil, buf)
		if callErr != nil {
			return provedCallErr(ctx, stop, callErr)
		}
		if !resp.OK || resp.Mode != "farkas" {
			return ErrCertificationFailed
		}
		return nil

	case StatusUnbounded:
		if !wit.hasUnbounded {
			return ErrCertificationFailed
		}
		return verifyUnboundedViaLPCheck(ctx, lpBin, stop, p, wit.unbounded)

	case StatusTimeLimit, StatusNodeLimit, StatusIterationLimit:
		if len(wit.dualMin) == p.numConstraints && p.numConstraints > 0 {
			yProj := provedProjectDualCone(p, wit.dualMin)
			buf, ok := appendLPBaseJSON(make([]byte, 0, 512), p, "safe-bound", false)
			if !ok {
				return ErrCertificationFailed
			}
			buf = appendRatArrayField(buf, "y", yProj)
			if len(res.Values) == p.numVars && len(wit.primal) == p.numVars {
				buf = appendRatArrayField(buf, "x", wit.primal)
			}
			buf = append(buf, '}')
			resp, callErr := formalcheck.CallJSONL(callCtx, lpBin, nil, buf)
			if callErr != nil {
				return provedCallErr(ctx, stop, callErr)
			}
			if !resp.OK || resp.Mode != "safe-bound" || resp.Bound == nil {
				return ErrCertificationFailed
			}
			gotBnd, okB := ratJSONToBigRat(resp.Bound)
			if !okB || !verifyLimitBestBoundAgainstCert(p, gotBnd, res.BestBound, wit.polished) {
				return ErrCertificationFailed
			}
			return nil
		}
		if len(res.Values) == p.numVars && len(wit.primal) == p.numVars {
			return verifyPrimalFeasibleViaLPCheck(ctx, lpBin, stop, p, wit.primal)
		}
		return nil

	default:
		return ErrCertificationFailed
	}
}

func verifyMIPWithProvedChecker(
	ctx context.Context,
	binDir string,
	stop exactStop,
	p *CompiledProblem,
	trace *VIPRTrace,
	wit *lpCertWitness,
	res Result,
	opt Options,
	cw CertifiedWitness,
) error {
	if p == nil {
		return ErrCertificationFailed
	}

	if res.Status == StatusUnbounded {
		lpBin, err := formalcheck.ResolveBinary(binDir, "lp-check")
		if err != nil {
			return ErrCertificationFailed
		}
		var u UnboundedCertificate
		switch {
		case wit != nil && wit.hasUnbounded:
			u = wit.unbounded
		case cw.Unbounded != nil:
			u = *cw.Unbounded
		default:
			return ErrCertificationFailed
		}
		return verifyUnboundedViaLPCheck(ctx, lpBin, stop, p, u)
	}

	viprBin, err := formalcheck.ResolveBinary(binDir, "vipr-check")
	if err != nil {
		return ErrCertificationFailed
	}

	if isLimitStatus(res.Status) && (trace == nil || !trace.HasCertificate()) {
		if len(res.Values) == p.numVars && len(cw.Values) == p.numVars {
			for _, col := range p.intCols {
				if col < 0 || col >= len(cw.Values) || cw.Values[col] == nil || !cw.Values[col].IsInt() {
					return ErrCertificationFailed
				}
			}
			lpBin, errLP := formalcheck.ResolveBinary(binDir, "lp-check")
			if errLP != nil {
				return ErrCertificationFailed
			}
			return verifyPrimalFeasibleViaLPCheck(ctx, lpBin, stop, p, cw.Values)
		}
		return nil
	}

	if trace == nil || !trace.HasCertificate() {
		return ErrCertificationFailed
	}
	rawVIPR, err := trace.marshalVIPRJSONPoll(newVIPRPoller(stop))
	if err != nil {
		if errors.Is(err, errCertStopped) || stop.canceled() {
			return errCertStopped
		}
		return ErrCertificationFailed
	}

	callCtx, cancel := provedCallContext(ctx, stop)
	defer cancel()
	resp, callErr := formalcheck.CallJSONL(callCtx, viprBin, nil, rawVIPR)
	if callErr != nil {
		return provedCallErr(ctx, stop, callErr)
	}
	if !resp.OK {
		return ErrCertificationFailed
	}

	switch res.Status {
	case StatusInfeasible:
		if resp.Mode != "infeasible" {
			return ErrCertificationFailed
		}
		return nil

	case StatusOptimal:
		relTol, absTol := opt.effectiveGapTols()
		if relTol == 0 && absTol == 0 {
			if resp.Mode != "optimal" {
				return ErrCertificationFailed
			}
		} else if resp.Mode != "optimal" && resp.Mode != "bound" {
			return ErrCertificationFailed
		}
		if resp.Objective == nil || cw.Objective == nil {
			return ErrCertificationFailed
		}
		gotObjMin, okO := ratJSONToBigRat(resp.Objective)
		if !okO || gotObjMin.Cmp(provedMinRatFromUser(p, cw.Objective)) != 0 {
			return ErrCertificationFailed
		}
		if resp.Mode == "bound" {
			if resp.Bound == nil || cw.BestBound == nil {
				return ErrCertificationFailed
			}
			gotBndMin, okB := ratJSONToBigRat(resp.Bound)
			if !okB || gotBndMin.Cmp(provedMinRatFromUser(p, cw.BestBound)) != 0 {
				return ErrCertificationFailed
			}
		}
		return nil

	case StatusTimeLimit, StatusNodeLimit, StatusIterationLimit:
		if resp.Mode != "bound" && resp.Mode != "optimal" && resp.Mode != "infeasible" {
			return ErrCertificationFailed
		}
		if resp.Mode == "bound" {
			if resp.Bound == nil || cw.BestBound == nil {
				return ErrCertificationFailed
			}
			gotBndMin, okB := ratJSONToBigRat(resp.Bound)
			if !okB || gotBndMin.Cmp(provedMinRatFromUser(p, cw.BestBound)) != 0 {
				return ErrCertificationFailed
			}
		}
		if resp.Objective != nil && cw.Objective != nil {
			gotObjMin, okO := ratJSONToBigRat(resp.Objective)
			if !okO || gotObjMin.Cmp(provedMinRatFromUser(p, cw.Objective)) != 0 {
				return ErrCertificationFailed
			}
		}
		return nil

	default:
		return ErrCertificationFailed
	}
}
