package assign

import (
	"context"
	"errors"

	"github.com/paulourio/goblin/internal/formalcheck"
)

// WithProvedChecker enables fail-closed exact checks and sends each LSAP verdict
// (optimal matching and Hall unsat witnesses) to the proved Lean 4 `lsap-check`
// CLI binary over `--jsonl`. When binDir is empty, `lsap-check` resolves from
// `GOBLIN_FORMAL_BIN_DIR` or `PATH`. Returns ErrCertificationFailed if
// `lsap-check` is absent or rejects the verdict.
func WithProvedChecker(binDir string) Option {
	hooks := &assignCertHooks{
		cert2D: func(ctx context.Context, rows, cols int, cost [][]float64, sense Sense, res Result, solveErr error) (Result, error) {
			return certifyLinearSumProved(ctx, binDir, rows, cols, func(r, c int) float64 {
				return cost[r][c]
			}, sense, res, solveErr)
		},
		certFlat: func(ctx context.Context, rows, cols int, origCost []float64, sense Sense, res Result, solveErr error) (Result, error) {
			return certifyLinearSumProved(ctx, binDir, rows, cols, func(r, c int) float64 {
				return origCost[r*cols+c]
			}, sense, res, solveErr)
		},
		certInto: func(ctx context.Context, rows, cols int, origCost []float64, sense Sense, rowInd, colInd []int, ws *Workspace, obj float64, solveErr error) (float64, error) {
			return certifySolveIntoProved(ctx, binDir, rows, cols, origCost, sense, rowInd, colInd, ws, obj, solveErr)
		},
	}
	return func(cfg *Options) {
		cfg.Certified = true
		cfg.cert = hooks
	}
}

func dyadicToRatStrings(d dyadic2304) (numStr, denStr string) {
	sgn := d.sign()
	if sgn == 0 {
		return "0", "1"
	}
	neg := sgn < 0
	mag := d
	if neg {
		mag = dyadicSub(dyadic2304{}, d)
	}
	return formalcheck.FormatDyadicLimbsRat(mag.w[:], -1074, neg)
}

func appendLSAPCostMatrixBits(buf []byte, rows, cols int, costAt func(int, int) float64, sense Sense) ([]byte, bool) {
	buf = append(buf, `"cost_encoding":"bits","cost":[`...)
	for r := range rows {
		if r > 0 {
			buf = append(buf, ',')
		}
		buf = append(buf, '[')
		for c := range cols {
			if c > 0 {
				buf = append(buf, ',')
			}
			val := costAt(r, c)
			forb, valid := isForbiddenAssignEntry(val, sense)
			if !valid {
				return nil, false
			}
			if forb {
				buf = append(buf, "null"...)
			} else {
				buf = formalcheck.AppendFloat64Bits(buf, val)
			}
		}
		buf = append(buf, ']')
	}
	buf = append(buf, ']')
	return buf, true
}

func buildLSAPProvedPayload(
	rows, cols int,
	costAt func(int, int) float64,
	sense Sense,
	rowInd, colInd []int,
	wit *assignExactWitness,
	isHall bool,
) ([]byte, bool) {
	senseStr := "min"
	if sense == Maximize {
		senseStr = "max"
	}
	buf := make([]byte, 0, 256+rows*cols*20)
	buf = append(buf, `{"rows":`...)
	buf = formalcheck.AppendInt(buf, rows)
	buf = append(buf, `,"cols":`...)
	buf = formalcheck.AppendInt(buf, cols)
	buf = append(buf, `,"sense":"`...)
	buf = append(buf, senseStr...)
	buf = append(buf, `","mode":"`...)
	if isHall {
		buf = append(buf, `hall",`...)
	} else {
		buf = append(buf, `exact",`...)
	}
	var ok bool
	buf, ok = appendLSAPCostMatrixBits(buf, rows, cols, costAt, sense)
	if !ok {
		return nil, false
	}

	if isHall {
		buf = append(buf, `,"mask":[`...)
		for i, b := range wit.hallMask {
			if i > 0 {
				buf = append(buf, ',')
			}
			buf = formalcheck.AppendBool(buf, b)
		}
		buf = append(buf, "]}"...)
		return buf, true
	}

	buf = append(buf, `,"row_ind":[`...)
	for i, r := range rowInd {
		if i > 0 {
			buf = append(buf, ',')
		}
		buf = formalcheck.AppendInt(buf, r)
	}
	buf = append(buf, `],"col_ind":[`...)
	for i, c := range colInd {
		if i > 0 {
			buf = append(buf, ',')
		}
		buf = formalcheck.AppendInt(buf, c)
	}
	buf = append(buf, `],"u":[`...)
	for i := range rows {
		if i > 0 {
			buf = append(buf, ',')
		}
		var d dyadic2304
		if i < len(wit.uExact) {
			d = wit.uExact[i]
		}
		num, den := dyadicToRatStrings(d)
		buf = formalcheck.AppendRat(buf, num, den)
	}
	buf = append(buf, `],"v":[`...)
	for j := range cols {
		if j > 0 {
			buf = append(buf, ',')
		}
		var d dyadic2304
		if j < len(wit.vExact) {
			d = wit.vExact[j]
		}
		num, den := dyadicToRatStrings(d)
		buf = formalcheck.AppendRat(buf, num, den)
	}
	objNum, objDen := dyadicToRatStrings(wit.sumUser)
	buf = append(buf, `],"objective":`...)
	buf = formalcheck.AppendRat(buf, objNum, objDen)
	buf = append(buf, '}')
	return buf, true
}

func runLSAPProvedCheck(
	ctx context.Context,
	binPath string,
	rows, cols int,
	costAt func(int, int) float64,
	sense Sense,
	rowInd, colInd []int,
	wit *assignExactWitness,
	isHall bool,
) error {
	payload, ok := buildLSAPProvedPayload(rows, cols, costAt, sense, rowInd, colInd, wit, isHall)
	if !ok {
		return ErrCertificationFailed
	}
	resp, err := formalcheck.CallJSONL(ctx, binPath, nil, payload)
	if err != nil {
		if ctx != nil && ctx.Err() != nil {
			return ctx.Err()
		}
		return ErrCertificationFailed
	}
	wantMode := "exact"
	if isHall {
		wantMode = "hall"
	}
	if !resp.OK || resp.Mode != wantMode {
		return ErrCertificationFailed
	}
	return nil
}

func certifyLinearSumProved(
	ctx context.Context,
	binDir string,
	rows, cols int,
	costAt func(int, int) float64,
	sense Sense,
	res Result,
	solveErr error,
) (Result, error) {
	if ctx != nil {
		if solveErr != nil && ctx.Err() != nil && errors.Is(solveErr, ctx.Err()) {
			return Result{}, solveErr
		}
		if fn, ok := ctx.Value(certFaultKey{}).(assignFaultFunc); ok && fn != nil {
			fn(rows, cols, sense, &res, &solveErr)
		}
	}
	binPath, errBin := formalcheck.ResolveBinary(binDir, "lsap-check")
	if errBin != nil {
		if errors.Is(solveErr, ErrInvalidCost) && hasInvalidMatrixEntry(rows, cols, costAt, sense) {
			return Result{}, ErrInvalidCost
		}
		return Result{}, ErrCertificationFailed
	}

	var wit assignExactWitness
	exactObj, err := certifyAssignCore(ctx, certAssignReq{
		rows:          rows,
		cols:          cols,
		costAt:        costAt,
		sense:         sense,
		rowInd:        res.RowInd,
		colInd:        res.ColInd,
		uRaw:          res.U,
		vRaw:          res.V,
		checkDualVecs: true,
		writeDuals:    true,
		claimedObj:    res.Objective,
		solveErr:      solveErr,
		witness:       &wit,
	})
	if err != nil {
		if errors.Is(err, ErrInfeasible) {
			if checkErr := runLSAPProvedCheck(ctx, binPath, rows, cols, costAt, sense, nil, nil, &wit, true); checkErr != nil {
				return Result{}, checkErr
			}
			return Result{}, ErrInfeasible
		}
		return Result{}, err
	}
	if checkErr := runLSAPProvedCheck(ctx, binPath, rows, cols, costAt, sense, res.RowInd, res.ColInd, &wit, false); checkErr != nil {
		return Result{}, checkErr
	}
	res.Objective = exactObj
	return res, nil
}

func certifySolveIntoProved(
	ctx context.Context,
	binDir string,
	rows, cols int,
	origCost []float64,
	sense Sense,
	rowInd, colInd []int,
	ws *Workspace,
	obj float64,
	solveErr error,
) (float64, error) {
	if ctx != nil && solveErr != nil && ctx.Err() != nil && errors.Is(solveErr, ctx.Err()) {
		return 0, solveErr
	}
	var uHint, vHint []float64
	hasDuals := false
	if solveErr == nil && ws != nil && rows > 0 && cols > 0 {
		hasDuals = true
		if rows <= cols {
			if len(ws.u) >= rows && len(ws.v) >= cols {
				uHint = ws.u[:rows]
				vHint = ws.v[:cols]
			} else {
				hasDuals = false
			}
		} else {
			if len(ws.v) >= rows && len(ws.u) >= cols {
				uHint = ws.v[:rows]
				vHint = ws.u[:cols]
			} else {
				hasDuals = false
			}
		}
	} else if solveErr == nil && (rows == 0 || cols == 0) {
		uHint = make([]float64, rows)
		vHint = make([]float64, cols)
		hasDuals = true
	}

	if ctx != nil {
		if fn, ok := ctx.Value(certFaultKey{}).(assignFaultFunc); ok && fn != nil {
			tmpRes := Result{
				RowInd:    rowInd,
				ColInd:    colInd,
				Objective: obj,
				U:         append([]float64(nil), uHint...),
				V:         append([]float64(nil), vHint...),
			}
			fn(rows, cols, sense, &tmpRes, &solveErr)
			rowInd = tmpRes.RowInd
			colInd = tmpRes.ColInd
			obj = tmpRes.Objective
			uHint = tmpRes.U
			vHint = tmpRes.V
		}
	}
	costAt := func(r, c int) float64 {
		return origCost[r*cols+c]
	}
	binPath, errBin := formalcheck.ResolveBinary(binDir, "lsap-check")
	if errBin != nil {
		if errors.Is(solveErr, ErrInvalidCost) && hasInvalidMatrixEntry(rows, cols, costAt, sense) {
			return 0, ErrInvalidCost
		}
		return 0, ErrCertificationFailed
	}

	var wit assignExactWitness
	exactObj, err := certifyAssignCore(ctx, certAssignReq{
		rows:          rows,
		cols:          cols,
		costAt:        costAt,
		sense:         sense,
		rowInd:        rowInd,
		colInd:        colInd,
		uRaw:          uHint,
		vRaw:          vHint,
		checkDualVecs: hasDuals,
		writeDuals:    false,
		claimedObj:    obj,
		solveErr:      solveErr,
		witness:       &wit,
	})
	if err != nil {
		if errors.Is(err, ErrInfeasible) {
			if checkErr := runLSAPProvedCheck(ctx, binPath, rows, cols, costAt, sense, nil, nil, &wit, true); checkErr != nil {
				return 0, checkErr
			}
			return 0, ErrInfeasible
		}
		return 0, err
	}
	k := min(rows, cols)
	if checkErr := runLSAPProvedCheck(ctx, binPath, rows, cols, costAt, sense, rowInd[:k], colInd[:k], &wit, false); checkErr != nil {
		return 0, checkErr
	}
	return exactObj, nil
}
